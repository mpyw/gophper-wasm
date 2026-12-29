//go:build !arm64 && !amd64

package p46

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p45"
	"math"
	"unsafe"
)

func Fn472(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d1, c, d2, d3, d4, bj, d5, d6, ab, d7, d8, aG, d9, ea, a6 int32
	var eb, U, ec, ed, bk, ee, ck, ef, eg, eh, aH, ei, bl, ej, cl, ek int32
	var el, em, aI, bm, en, bn, eo, cm, ep, eq, er, aJ, es, bo, et, cn int32
	var eu, ev, ew, aK, bp, ex, bq, ey, co, ez, eA, eB, aL, eC, br, eD int32
	var cp, eE, eF, eG, aM, bs, eH, bt, eI, cq, eJ, eK, eL, aN, eM, bu int32
	var eN, cr, eO, eP, eQ, aO, ar, eR, eS, eT, eU, eV, eW, eX, eY, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, bv, e7, e8, e9, fa, fb, as, fc, fd int32
	var fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, cs, fo, fp, fq, ct, fr int32
	var fs, ft, ak, fu, cu, bw, fv, O, cv, fw, fx, K, fy, ag, fz, fA int32
	var bx, fB, cw, fC, fD, fE, aP, fF, by, fG, cx, fH, fI, fJ, aQ, bz int32
	var fK, bA, fL, cy, fM, fN, fO, aR, fP, bB, fQ, cz, fR, fS, fT, at int32
	var bC, fU, bD, fV, cA, fW, fX, fY, au, cB, fZ, f0, f1, f2, f3, f4 int32
	var f5, f6, f7, f8, al, f9, ga, gb, gc, gd, cC, ge, gf, gg, gh, gi int32
	var gj, gk, a7, gl, gm, gn, gp, gq, V, W, gr, gs, gt, gu, gv, gw int32
	var gx, gy, gz, gA, gB, cD, gC, gD, gE, gF, cE, gG, gH, am, gI, cF int32
	var bE, gJ, P, cG, gK, gL, L, gM, ah, gN, gO, bF, gP, cH, gQ, gR int32
	var gS, av, gT, bG, gU, cI, gV, gW, gX, aS, bH, gY, bI, gZ, cJ, g0 int32
	var g1, g2, aw, g3, bJ, g4, cK, g5, g6, g7, ae, bK, g8, bL, g9, cL int32
	var ha, hb, hc, ac, cM, hd, he, hf, hg, hh, hi, hj, hk, ax, hl, ai int32
	var hm, hn, bM, ho, hp, hq, hr, hs, cN, ht, hu, hv, hw, cO, hx, hy int32
	var hz, bN, cP, cQ, a8, hA, hB, aT, cR, an, hC, hD, hE, hF, hG, cS int32
	var hH, hI, hJ, hK, cT, hL, hM, hN, a9, hO, hP, hQ, hR, hS, X, Y int32
	var Z, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, cU, h4, h5, h6 int32
	var h7, cV, h8, h9, I, ia, bO, ib, f, ba, ic, id, d, ie, ad, ig int32
	var G, ih, cW, ii, aU, ij, cX, ik, bP, il, im, in, io, bQ, ip, cY int32
	var iq, ir, is, cZ, bR, it, bS, iu, c0, iv, iw, ix, Q, iy, bT, iz int32
	var c1, iA, iB, iC, R, bU, iD, bV, iE, c2, iF, iG, iH, S, iI, bW int32
	var iJ, c3, iK, iL, iM, T, bX, iN, bY, iO, ay, iP, iQ, iR, iS, iT int32
	var iU, iV, iW, iX, iY, J, iZ, aa, i0, i1, bb, i2, c4, c5, i3, i4 int32
	var bc, c6, i5, i6, i7, aV, i8, bZ, i9, c7, ja, jb, jc, af, jd, b0 int32
	var je, c8, jf, aj, jg, bd, c9, jh, ji, jj, da, jk, jl, jm, jn, aW int32
	var aX, jo, be, jp, db, dc, jq, jr, dd, js, jt, ju, jv, b1, jw, de int32
	var jx, bf, jy, jz, jA, az, jB, jC, b2, jD, jE, y, df, z, e, A int32
	var B, C, D, E, F, aY, jF, b3, jG, dg, jH, jI, jJ, H, jK, b4 int32
	var jL, dh, jM, jN, jO, w, jP, b5, jQ, di, jR, jS, jT, x, aZ, jU int32
	var dj, a0, jV, jW, jX, jY, b6, bg, jZ, dk, j0, j1, dl, dm, j2, dn int32
	var bh, do, j3, dp, dq, dr, ds, dt, du, dv, dw, dx, bi, b7, ao, dy int32
	var j4, j5, j6, j7, b8, j8, b9, ca, cb, dz, aA, a1, j9, ka, kb, kc int32
	var kd, ke, dA, kf, cc, aB, ap, aC, N, aD, aE, kg, dB, kh, dC, dD int32
	var dE, ki, kj, dF, kk, dG, kl, dH, km, dI, dJ, dK, kn, ko, dL, kp int32
	var dM, dN, kq, kr, ks, kt, ku, kv, kw, kx, ky, a2, a3, a4, dO, cd int32
	var ce, dP, dQ, dR, dS, dT, cf, aF, dU, dV, dW, dX, a5, g, h, i int32
	var j, k, l, n, o, p, q, r, s, t, u, v, kz, kA, kB, kC int32
	var kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS int32
	var kT, kU, kV, kW, dY, kX, kY, kZ, k0, dZ, k1, k2, cg, k3, k4, k5 int32
	var k6, ch, k7, k8, k9, la, ci, lb, lc, ld, le, cj, lf, lg, lh, li int32
	var lj, lk, ll, lm, ln, lo, lp, d0, lq, lr int32
	var ls, lt, aq int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eR, eT, eV, eX, eZ, e1, e3, e5, fa, fp, fZ, f1, f3, f5, f7, gp
	_, _, _, _, _, _, _, _, _, _, _ = gE, hd, hf, hh, hj, hA, hR, h6, kx, kZ, lo
	b = 0
	d1 = m.G0
	c = d1 - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	d3 = Fn9565(m, d2, 9291056, c)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if d3 == -1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	bj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bj == 0 {
		goto j
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+8)))
	if d5 != 7 {
		goto j
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(bj)))
	ab = Fn11258(m, d6, 9001441, 3)
	a = m.M
	if ab == 0 {
		goto v
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+8)))
	if d7 != 7 {
		goto v
	}
	d8 = m.G0
	aG = d8 - 16
	m.G0 = aG
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = 0
	d9 = *(*int32)(unsafe.Add(a, _consts[0]))
	ea = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = Fn15710(m, d9, 9134332, ea)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	U = Fn15956(m)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ab)))
	bk = Fn11258(m, ed, 8690963, 1)
	a = m.M
	if bk == 0 {
		aH = b
		goto w
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+8)))
	if ee != 6 {
		aH = b
		goto w
	}
	ck = *(*int32)(unsafe.Add(a, uint32(bk)))
	ef = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	eg = Fn14416(m, ck+16, ef, 0)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	aH = eg
w:
	ei = *(*int32)(unsafe.Add(a, uint32(ab)))
	bl = Fn11258(m, ei, 8876762, 1)
	a = m.M
	if bl == 0 {
		aI = b
		goto x
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+8)))
	if ej != 6 {
		aI = b
		goto x
	}
	cl = *(*int32)(unsafe.Add(a, uint32(bl)))
	ek = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	el = Fn14416(m, cl+16, ek, 0)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	aI = el
x:
	bm = 0
	en = *(*int32)(unsafe.Add(a, uint32(ab)))
	bn = Fn11258(m, en, 8963286, 1)
	a = m.M
	if bn == bm {
		aJ = bm
		goto y
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+8)))
	if eo != 6 {
		aJ = bm
		goto y
	}
	cm = *(*int32)(unsafe.Add(a, uint32(bn)))
	ep = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	eq = Fn14416(m, cm+16, ep, 0)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	aJ = eq
y:
	es = *(*int32)(unsafe.Add(a, uint32(ab)))
	bo = Fn11258(m, es, 8632053, 1)
	a = m.M
	if bo == 0 {
		aK = b
		goto z
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+8)))
	if et != 6 {
		aK = b
		goto z
	}
	cn = *(*int32)(unsafe.Add(a, uint32(bo)))
	eu = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	ev = Fn14416(m, cn+16, eu, 0)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	aK = ev
z:
	bp = 0
	ex = *(*int32)(unsafe.Add(a, uint32(ab)))
	bq = Fn11258(m, ex, 8624217, 1)
	a = m.M
	if bq == bp {
		aL = bp
		goto A
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+8)))
	if ey != 6 {
		aL = bp
		goto A
	}
	co = *(*int32)(unsafe.Add(a, uint32(bq)))
	ez = *(*int32)(unsafe.Add(a, uint32(co)+12))
	eA = Fn14416(m, co+16, ez, 0)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	aL = eA
A:
	eC = *(*int32)(unsafe.Add(a, uint32(ab)))
	br = Fn11258(m, eC, 9201712, 4)
	a = m.M
	if br == 0 {
		aM = b
		goto B
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(br)+8)))
	if eD != 6 {
		aM = b
		goto B
	}
	cp = *(*int32)(unsafe.Add(a, uint32(br)))
	eE = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	eF = Fn14416(m, cp+16, eE, 0)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	aM = eF
B:
	bs = 0
	eH = *(*int32)(unsafe.Add(a, uint32(ab)))
	bt = Fn11258(m, eH, 9201702, 4)
	a = m.M
	if bt == bs {
		aN = bs
		goto C
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+8)))
	if eI != 6 {
		aN = bs
		goto C
	}
	cq = *(*int32)(unsafe.Add(a, uint32(bt)))
	eJ = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	eK = Fn14416(m, cq+16, eJ, 0)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	aN = eK
C:
	eM = *(*int32)(unsafe.Add(a, uint32(ab)))
	bu = Fn11258(m, eM, 8627374, 4)
	a = m.M
	if bu == 0 {
		aO = b
		goto D
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+8)))
	if eN != 6 {
		aO = b
		goto D
	}
	cr = *(*int32)(unsafe.Add(a, uint32(bu)))
	eO = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	eP = Fn14416(m, cr+16, eO, 0)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	aO = eP
D:
	ar = 0
	if a6 == ar {
		as = ar
		goto h
	}
	if U == 0 {
		as = ar
		goto h
	}
	if aH == 0 {
		as = ar
		goto h
	}
	if aJ == 0 {
		as = ar
		goto h
	}
	eR = Fn15961(m, U, 8690963, aH)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	eT = Fn15961(m, U, 8963286, aJ)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	if aI != 0 {
		goto ao
	}
ap:
	if aK != 0 {
		goto aq
	}
ar:
	if aL != 0 {
		goto as
	}
at:
	if aM != 0 {
		goto au
	}
av:
	if aN != 0 {
		goto aw
	}
ax:
	if aO != 0 {
		goto ay
	}
az:
	bv = Fn15966(m, U)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	if bv == 0 {
		as = ar
		goto h
	}
	e8 = Fn15706(m, a6)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	if 0 < e8 {
		goto aA
	}
aB:
	as = bv
h:
	Fn446(m)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	Fn15712(m, a6)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	Fn16014(m, as)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	Fn15957(m, U)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	Fn14406(m, aH)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	Fn14406(m, aI)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	Fn14406(m, aJ)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	Fn14406(m, aK)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	Fn14406(m, aL)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	Fn14406(m, aM)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	Fn14406(m, aN)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	Fn14406(m, aO)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	m.G0 = aG + 16
	if cs == 0 {
		goto aC
	}
	fo = *(*int32)(unsafe.Add(a, _consts[2]))
	fp = Fn9574(m, l1, fo)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l1)))
	fr = 1
	*(*uint8)(unsafe.Add(a, uint32(ct-4))) = uint8(fr)
	*(*int32)(unsafe.Add(a, uint32(ct-8))) = cs
c:
	m.G0 = c + 80
	return
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aq
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aq
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aq
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aq
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aq
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aq
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	lh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	li = Fn518(m, c+16, lh)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	if li != 0 {
		goto E
	}
	lk = Fn534(m, c+16)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	if lk == 0 {
		goto E
	}
	lm = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ln = *(*int32)(unsafe.Add(a, _consts[2]))
	lo = Fn9574(m, l1, ln)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	lq = 1
	*(*uint8)(unsafe.Add(a, uint32(d0-4))) = uint8(lq)
	*(*int32)(unsafe.Add(a, uint32(d0-8))) = lm
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
E:
	Fn519(m, c+16)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	goto c
v:
	fs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	ak = Fn11258(m, ft, 9001984, 3)
	a = m.M
	if ak == 0 {
		goto F
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+8)))
	if fu != 7 {
		goto F
	}
	cu = 16
	bw = c + cu
	fv = m.G0
	O = fv - cu
	m.G0 = O
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = cv
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = cv
	fw = *(*int32)(unsafe.Add(a, _consts[0]))
	fx = *(*int32)(unsafe.Add(a, _consts[1]))
	K = Fn15710(m, fw, 9134417, fx)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	ag = Fn15956(m)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, uint32(ak)))
	bx = Fn11258(m, fA, 8632053, 1)
	a = m.M
	if bx == 0 {
		aP = b
		goto G
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+8)))
	if fB != 6 {
		aP = b
		goto G
	}
	cw = *(*int32)(unsafe.Add(a, uint32(bx)))
	fC = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	fD = Fn14416(m, cw+16, fC, 0)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	aP = fD
G:
	fF = *(*int32)(unsafe.Add(a, uint32(ak)))
	by = Fn11258(m, fF, 8624217, 1)
	a = m.M
	if by == 0 {
		aQ = b
		goto H
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(by)+8)))
	if fG != 6 {
		aQ = b
		goto H
	}
	cx = *(*int32)(unsafe.Add(a, uint32(by)))
	fH = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	fI = Fn14416(m, cx+16, fH, 0)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	aQ = fI
H:
	bz = 0
	fK = *(*int32)(unsafe.Add(a, uint32(ak)))
	bA = Fn11258(m, fK, 8768509, 1)
	a = m.M
	if bA == bz {
		aR = bz
		goto I
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+8)))
	if fL != 6 {
		aR = bz
		goto I
	}
	cy = *(*int32)(unsafe.Add(a, uint32(bA)))
	fM = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	fN = Fn14416(m, cy+16, fM, 0)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	aR = fN
I:
	fP = *(*int32)(unsafe.Add(a, uint32(ak)))
	bB = Fn11258(m, fP, 8406815, 8)
	a = m.M
	if bB == 0 {
		at = b
		goto J
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+8)))
	if fQ != 6 {
		at = b
		goto J
	}
	cz = *(*int32)(unsafe.Add(a, uint32(bB)))
	fR = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	fS = Fn14416(m, cz+16, fR, 0)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	at = fS
J:
	bC = 0
	fU = *(*int32)(unsafe.Add(a, uint32(ak)))
	bD = Fn11258(m, fU, 8407657, 7)
	a = m.M
	if bD == bC {
		au = bC
		goto K
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+8)))
	if fV != 6 {
		au = bC
		goto K
	}
	cA = *(*int32)(unsafe.Add(a, uint32(bD)))
	fW = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	fX = Fn14416(m, cA+16, fW, 0)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	au = fX
K:
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(cB)
	if K == cB {
		goto aD
	}
	if ag == 0 {
		goto aE
	}
	if aP == 0 {
		goto aF
	}
	if aQ == 0 {
		goto aG
	}
	if aR == 0 {
		goto aH
	}
	fZ = Fn15961(m, ag, 8632053, aP)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	f1 = Fn15961(m, ag, 8624217, aQ)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	f3 = Fn15961(m, ag, 8768509, aR)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	if au == 0 {
		goto L
	}
	f5 = Fn15961(m, ag, 8991905, au)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	if at == 0 {
		goto L
	}
	f7 = Fn15961(m, ag, 8426841, at)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
L:
	al = Fn15966(m, ag)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	if al == 0 {
		goto aI
	}
	ga = Fn15706(m, K)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	if ga <= 0 {
		V = al
		W = K
		goto d
	}
	gc = Fn15707(m, K, O+12, 135, al)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	if gc <= 0 {
		V = al
		W = K
		goto d
	}
	if au != 0 {
		goto aJ
	}
	gg = 1
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(gg)
	Fn15712(m, K)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	gi = *(*int32)(unsafe.Add(a, _consts[0]))
	gj = *(*int32)(unsafe.Add(a, uint32(O)+12))
	gk = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = Fn15713(m, gi, gj, gk)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	gm = Fn15701(m, a7)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	if gm <= 0 {
		V = al
		W = a7
		goto d
	}
	gp = Fn15705(m, a7, O+8)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	V = al
	W = a7
d:
	Fn446(m)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	gs = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Fn15665(m, gs)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	Fn15712(m, W)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	Fn16014(m, V)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	Fn15957(m, ag)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	Fn14406(m, aP)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	Fn14406(m, aQ)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	Fn14406(m, aR)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	Fn14406(m, at)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	Fn14406(m, au)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(O)+8))
	m.G0 = O + 16
	if cD == 0 {
		goto aK
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	gD = *(*int32)(unsafe.Add(a, _consts[2]))
	gE = Fn9574(m, l1, gD)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(cE-4))) = uint8(gC)
	*(*int32)(unsafe.Add(a, uint32(cE-8))) = cD
	goto c
ao:
	eV = Fn15961(m, U, 8876762, aI)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto ap
aq:
	eX = Fn15961(m, U, 9201379, aK)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	goto ar
as:
	eZ = Fn15961(m, U, 9190490, aL)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	goto at
au:
	e1 = Fn15961(m, U, 9197548, aM)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	goto av
aw:
	e3 = Fn15961(m, U, 9190114, aN)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	goto ax
ay:
	e5 = Fn15961(m, U, 9197562, aO)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	goto az
aA:
	fa = Fn15707(m, a6, aG+12, 135, bv)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
F:
	gG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	am = Fn11258(m, gH, 8742070, 2)
	a = m.M
	if am == 0 {
		goto M
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(am)+8)))
	if gI != 7 {
		goto M
	}
	cF = 16
	bE = c + cF
	gJ = m.G0
	P = gJ - cF
	m.G0 = P
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = cG
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = cG
	gK = *(*int32)(unsafe.Add(a, _consts[0]))
	gL = *(*int32)(unsafe.Add(a, _consts[1]))
	L = Fn15710(m, gK, 9093927, gL)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	ah = Fn15956(m)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	gO = *(*int32)(unsafe.Add(a, uint32(am)))
	bF = Fn11258(m, gO, 8632053, 1)
	a = m.M
	if bF == 0 {
		av = b
		goto N
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+8)))
	if gP != 6 {
		av = b
		goto N
	}
	cH = *(*int32)(unsafe.Add(a, uint32(bF)))
	gQ = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	gR = Fn14416(m, cH+16, gQ, 0)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	av = gR
N:
	gT = *(*int32)(unsafe.Add(a, uint32(am)))
	bG = Fn11258(m, gT, 8624217, 1)
	a = m.M
	if bG == 0 {
		aS = b
		goto O
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+8)))
	if gU != 6 {
		aS = b
		goto O
	}
	cI = *(*int32)(unsafe.Add(a, uint32(bG)))
	gV = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	gW = Fn14416(m, cI+16, gV, 0)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	aS = gW
O:
	bH = 0
	gY = *(*int32)(unsafe.Add(a, uint32(am)))
	bI = Fn11258(m, gY, 8768509, 1)
	a = m.M
	if bI == bH {
		aw = bH
		goto P
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+8)))
	if gZ != 6 {
		aw = bH
		goto P
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	g0 = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	g1 = Fn14416(m, cJ+16, g0, 0)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	aw = g1
P:
	g3 = *(*int32)(unsafe.Add(a, uint32(am)))
	bJ = Fn11258(m, g3, 8406815, 8)
	a = m.M
	if bJ == 0 {
		ae = b
		goto Q
	}
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+8)))
	if g4 != 6 {
		ae = b
		goto Q
	}
	cK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	g5 = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	g6 = Fn14416(m, cK+16, g5, 0)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	ae = g6
Q:
	bK = 0
	g8 = *(*int32)(unsafe.Add(a, uint32(am)))
	bL = Fn11258(m, g8, 8407657, 7)
	a = m.M
	if bL == bK {
		ac = bK
		goto R
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+8)))
	if g9 != 6 {
		ac = bK
		goto R
	}
	cL = *(*int32)(unsafe.Add(a, uint32(bL)))
	ha = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	hb = Fn14416(m, cL+16, ha, 0)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	ac = hb
R:
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(cM)
	if L == cM {
		goto aL
	}
	if ah == 0 {
		goto aM
	}
	if av == 0 {
		goto aN
	}
	if aw == 0 {
		goto aO
	}
	hd = Fn15961(m, ah, 8632053, av)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	hf = Fn15961(m, ah, 8768509, aw)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	if aS != 0 {
		goto aP
	}
aQ:
	if ae != 0 {
		goto aR
	}
	if ac != 0 {
		a8 = ac
		goto l
	}
	cQ = 0
	aT = cQ
	cR = cQ
aS:
	an = Fn15966(m, ah)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	if an == 0 {
		goto aT
	}
	hD = Fn15706(m, L)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	if hD <= 0 {
		X = an
		Y = aT
		Z = L
		goto e
	}
	hF = Fn15707(m, L, P+12, 135, an)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	if hF <= 0 {
		X = an
		Y = aT
		Z = L
		goto e
	}
	if cR != 0 {
		goto aU
	}
	hJ = 1
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(hJ)
	Fn15712(m, L)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	cT = 0
	hL = *(*int32)(unsafe.Add(a, _consts[0]))
	hM = *(*int32)(unsafe.Add(a, uint32(P)+12))
	hN = *(*int32)(unsafe.Add(a, _consts[1]))
	a9 = Fn15713(m, hL, hM, hN)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	hP = Fn15701(m, a9)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	if hP <= 0 {
		X = an
		Y = cT
		Z = a9
		goto e
	}
	hR = Fn15705(m, a9, P+8)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	X = an
	Y = cT
	Z = a9
e:
	Fn446(m)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	hU = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Fn15665(m, hU)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	Fn15712(m, Z)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	Fn16014(m, X)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	Fn15957(m, ah)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	Fn14406(m, av)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	Fn14406(m, aS)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	Fn14406(m, aw)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	Fn14406(m, ae)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	Fn14406(m, Y)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(P)+8))
	m.G0 = P + 16
	if cU == 0 {
		goto aV
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	h5 = *(*int32)(unsafe.Add(a, _consts[2]))
	h6 = Fn9574(m, l1, h5)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(cV-4))) = uint8(h4)
	*(*int32)(unsafe.Add(a, uint32(cV-8))) = cU
	goto c
aD:
	V = 0
	W = K
	goto d
aE:
	V = 0
	W = K
	goto d
aF:
	V = 0
	W = K
	goto d
aG:
	V = 0
	W = K
	goto d
aH:
	V = 0
	W = K
	goto d
aI:
	V = 0
	W = K
	goto d
aJ:
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(base.B2i32(at != 0))
	cC = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ge = *(*int32)(unsafe.Add(a, uint32(cC)+20))
	*(*int32)(unsafe.Add(a, uint32(cC)+20)) = ge + 1
	gf = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = gf
	V = al
	W = K
	goto d
aK:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
M:
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	I = Fn11258(m, h9, 8972514, 2)
	a = m.M
	if I == 0 {
		goto S
	}
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if ia != 7 {
		goto S
	}
	bO = c + 16
	ib = m.G0
	f = ib - 32
	m.G0 = f
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ba
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ba
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ba
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ba
	ic = *(*int32)(unsafe.Add(a, _consts[0]))
	id = *(*int32)(unsafe.Add(a, _consts[1]))
	d = Fn15710(m, ic, 9129200, id)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	ad = Fn14380(m)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	G = Fn15956(m)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	cW = 0
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(cW)
	if d == cW {
		aF = b
		goto f
	}
	if G == 0 {
		aF = b
		goto f
	}
	if ad == 0 {
		aF = b
		goto f
	}
	ii = *(*int32)(unsafe.Add(a, uint32(I)))
	aU = Fn11258(m, ii, 8825274, 10)
	a = m.M
	if aU == 0 {
		goto m
	}
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+8)))
	if ij != 6 {
		goto m
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aU)))
	ik = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	if ik == 0 {
		goto m
	}
	bP = Fn16139(m, cX+16)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	if bP == 0 {
		goto aW
	}
	io = *(*int32)(unsafe.Add(a, _consts[0]))
	bQ = Fn14733(m, io, bP)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	if bQ == 0 {
		aF = b
		goto f
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aU)))
	iq = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	ir = Fn15964(m, G, 8624902, cY+16, iq)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	if ir != 0 {
		y = b
		df = bP
		z = b
		e = bQ
		A = 0
		B = b
		C = b
		D = b
		E = b
		F = b
		goto T
	}
	cZ = 0
	dV = cZ
	dW = bQ
	dX = cZ
aX:
	a5 = 0
	g = a5
	h = dV
	i = b
	j = dX
	k = a5
	l = dW
	n = a5
	o = d
	p = b
	q = a5
	r = b
	s = b
	t = a5
	u = b
	v = b
b:
	Fn446(m)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	kA = *(*int32)(unsafe.Add(a, uint32(f)+20))
	Fn15665(m, kA)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	Fn15712(m, o)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	Fn14383(m, ad)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	Fn16014(m, h)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	Fn15957(m, G)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	Fn14853(m, l)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	Fn14854(m, u)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	Fn14854(m, j)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	Fn15908(m, kJ, 8989826, 483)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	kL = *(*int32)(unsafe.Add(a, uint32(f)+24))
	Fn15908(m, kL, 8989826, 484)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	Fn14406(m, n)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	Fn14406(m, t)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	Fn14406(m, k)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	Fn14406(m, q)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	Fn14406(m, r)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	Fn14406(m, s)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	Fn14406(m, i)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	Fn14406(m, g)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	Fn14406(m, p)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	Fn14406(m, v)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.G0 = f + 32
	if dY == 0 {
		goto aY
	}
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	kY = *(*int32)(unsafe.Add(a, _consts[2]))
	kZ = Fn9574(m, l1, kY)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(dZ-4))) = uint8(kX)
	*(*int32)(unsafe.Add(a, uint32(dZ-8))) = dY
	goto c
aL:
	X = 0
	Y = ac
	Z = L
	goto e
aM:
	X = 0
	Y = ac
	Z = L
	goto e
aN:
	X = 0
	Y = ac
	Z = L
	goto e
aO:
	X = 0
	Y = ac
	Z = L
	goto e
aP:
	hh = Fn15961(m, ah, 8624217, aS)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	goto aQ
l:
	hA = Fn15961(m, ah, 8991905, a8)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	aT = a8
	cR = 1
	goto aS
aR:
	hj = Fn15961(m, ah, 8426841, ae)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	if ac != 0 {
		a8 = ac
		goto l
	}
	ax = Fn14407(m)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	if ax == 0 {
		goto n
	}
	ai = Fn14407(m)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	if ai == 0 {
		goto aZ
	}
	bM = Fn14380(m)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	if bM == 0 {
		goto a0
	}
	ls = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(ai))) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = lt
	hr = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	hs = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = hr&-4 | (hs&1 | 4) | 2
	cN = 0
	ht = Fn14398(m, ax, aw, ai, av, bM, cN)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	if ht != 0 {
		goto a1
	}
	Fn14406(m, ax)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	Fn446(m)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	cO = cN
a2:
	Fn14406(m, ai)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	Fn14383(m, bM)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	bN = cO
a3:
	if bN != 0 {
		a8 = bN
		goto l
	}
	cP = 0
	X = cP
	Y = cP
	Z = L
	goto e
n:
	Fn446(m)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	bN = 0
	goto a3
aZ:
	Fn14406(m, ax)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	goto n
a0:
	Fn14406(m, ax)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	Fn14406(m, ai)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	goto n
a1:
	cO = ax
	goto a2
aT:
	X = 0
	Y = aT
	Z = L
	goto e
aU:
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(base.B2i32(ae != 0))
	cS = *(*int32)(unsafe.Add(a, uint32(P)+12))
	hH = *(*int32)(unsafe.Add(a, uint32(cS)+20))
	*(*int32)(unsafe.Add(a, uint32(cS)+20)) = hH + 1
	hI = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = hI
	X = an
	Y = aT
	Z = L
	goto e
aV:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
S:
	k1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	cg = Fn11258(m, k2, 9160523, 6)
	a = m.M
	if cg == 0 {
		goto U
	}
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+8)))
	if k3 != 7 {
		goto U
	}
	Fn542(m, l1, 9160650, cg)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	goto c
f:
	dU = 0
	dV = aF
	dW = dU
	dX = dU
	goto aX
V:
	cf = 0
	g = cf
	h = dQ
	i = b
	j = dT
	k = S
	l = dR
	n = Q
	o = d
	p = b
	q = T
	r = cf
	s = cf
	t = R
	u = dS
	v = b
	goto b
o:
	dP = 0
	dQ = cd
	dR = ce
	dS = dP
	dT = dP
	goto V
g:
	cd = ay
	ce = 0
	goto o
i:
	dO = 0
	g = dO
	h = ay
	i = b
	j = a2
	k = S
	l = J
	n = Q
	o = d
	p = dO
	q = T
	r = a3
	s = a4
	t = R
	u = aa
	v = b
	goto b
W:
	a2 = 0
	a3 = aW
	a4 = aX
	goto i
p:
	kg = *(*int32)(unsafe.Add(a, uint32(N)+64))
	if kg == 0 {
		goto a4
	}
	dB = Fn15698(m, N, 3, 0)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	if dB != -1 {
		dG = dB
		goto a5
	}
	dC = 150
	dD = 146
	dE = -2
a6:
	Fn15026(m)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	Fn15027(m, 8983163, dD, 8724402)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	dF = 0
	Fn15028(m, 6, dC, dF, dF)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	dG = dE
a5:
	if dG == 0 {
		goto a7
	}
a8:
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(cc)
	dN = *(*int32)(unsafe.Add(a, uint32(f)+20))
	kq = *(*int32)(unsafe.Add(a, uint32(dN)+20))
	*(*int32)(unsafe.Add(a, uint32(dN)+20)) = kq + 1
	kr = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = kr
	g = aB
	h = ap
	i = y
	j = aC
	k = z
	l = e
	n = A
	o = N
	p = aD
	q = B
	r = C
	s = D
	t = E
	u = F
	v = aE
	goto b
X:
	cc = cb
	aB = 0
	ap = b9
	aC = ca
	N = d
	aD = w
	aE = x
	goto p
Y:
	j9 = Fn15706(m, d)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	if j9 <= 0 {
		g = H
		h = aA
		i = y
		j = a1
		k = z
		l = e
		n = A
		o = d
		p = w
		q = B
		r = C
		s = D
		t = E
		u = F
		v = x
		goto b
	}
	kb = Fn15707(m, d, f+20, 135, aA)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	if kb <= 0 {
		g = H
		h = aA
		i = y
		j = a1
		k = z
		l = e
		n = A
		o = d
		p = w
		q = B
		r = C
		s = D
		t = E
		u = F
		v = x
		goto b
	}
	Fn15712(m, d)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	ke = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dA = Fn15715(m, ke)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	if dA != 0 {
		cc = dz
		aB = H
		ap = aA
		aC = a1
		N = dA
		aD = w
		aE = x
		goto p
	}
	g = H
	h = aA
	i = y
	j = a1
	k = z
	l = e
	n = A
	o = 0
	p = w
	q = B
	r = C
	s = D
	t = E
	u = F
	v = x
	goto b
Z:
	cb = 0
	if w == cb {
		goto X
	}
	if x == 0 {
		goto X
	}
	dz = cb
	aA = b9
	a1 = ca
	goto Y
aa:
	dy = Fn14893(m, e, ao, 2, f+24, ad)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	if dy == 0 {
		g = H
		h = b7
		i = y
		j = ao
		k = z
		l = e
		n = A
		o = d
		p = w
		q = B
		r = C
		s = D
		t = E
		u = F
		v = x
		goto b
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	j6 = Fn15965(m, G, 8991905, j5, dy)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	if j6 == 0 {
		g = H
		h = b7
		i = y
		j = ao
		k = z
		l = e
		n = A
		o = d
		p = w
		q = B
		r = C
		s = D
		t = E
		u = F
		v = x
		goto b
	}
	b8 = Fn15966(m, G)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	if b8 == 0 {
		goto a9
	}
	if H != 0 {
		dz = 1
		aA = b8
		a1 = ao
		goto Y
	}
	b9 = b8
	ca = ao
	goto Z
ab:
	bi = 0
	g = bi
	h = bi
	i = dp
	j = bi
	k = dq
	l = dr
	n = ds
	o = d
	p = bi
	q = dt
	r = du
	s = dv
	t = dw
	u = dx
	v = b
	goto b
T:
	if df != 1172 {
		goto ba
	}
	bh = 0
	do = Fn15966(m, G)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	if do != 0 {
		cc = bh
		aB = bh
		ap = do
		aC = bh
		N = d
		aD = bh
		aE = b
		goto p
	}
	dp = y
	dq = z
	dr = e
	ds = A
	dt = B
	du = C
	dv = D
	dw = E
	dx = F
	goto ab
m:
	bR = 0
	it = *(*int32)(unsafe.Add(a, uint32(I)))
	bS = Fn11258(m, it, 8632053, 1)
	a = m.M
	if bS == bR {
		Q = bR
		goto ac
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+8)))
	if iu != 6 {
		Q = bR
		goto ac
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(bS)))
	iv = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	iw = Fn14416(m, c0+16, iv, 0)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	Q = iw
ac:
	iy = *(*int32)(unsafe.Add(a, uint32(I)))
	bT = Fn11258(m, iy, 9005980, 1)
	a = m.M
	if bT == 0 {
		R = b
		goto ad
	}
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+8)))
	if iz != 6 {
		R = b
		goto ad
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bT)))
	iA = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	iB = Fn14416(m, c1+16, iA, 0)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	R = iB
ad:
	bU = 0
	iD = *(*int32)(unsafe.Add(a, uint32(I)))
	bV = Fn11258(m, iD, 8994907, 1)
	a = m.M
	if bV == bU {
		S = bU
		goto ae
	}
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+8)))
	if iE != 6 {
		S = bU
		goto ae
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(bV)))
	iF = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	iG = Fn14416(m, c2+16, iF, 0)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	S = iG
ae:
	iI = *(*int32)(unsafe.Add(a, uint32(I)))
	bW = Fn11258(m, iI, 8610918, 5)
	a = m.M
	if bW == 0 {
		T = b
		goto af
	}
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+8)))
	if iJ != 6 {
		T = b
		goto af
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(bW)))
	iK = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	iL = Fn14416(m, c3+16, iK, 0)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	T = iL
af:
	if Q == 0 {
		goto q
	}
	if R == 0 {
		goto q
	}
	if S == 0 {
		goto q
	}
	if T != 0 {
		goto bb
	}
q:
	if Q != 0 {
		goto k
	}
	if R != 0 {
		goto k
	}
	if S != 0 {
		goto k
	}
	if T != 0 {
		goto k
	}
	bX = 0
	Fn8929(m, bX, 2, 8825258, bX)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	aF = bX
	goto f
aW:
	im = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(f))) = im + 16
	Fn8929(m, 0, 2, 8568095, f)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	aF = b
	goto f
bb:
	ay = 0
	iP = Fn15961(m, G, 8632053, Q)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	if iP == 0 {
		goto g
	}
	iR = Fn15961(m, G, 9005980, R)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	if iR == 0 {
		goto g
	}
	iT = Fn15961(m, G, 8994907, S)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	if iT == 0 {
		goto g
	}
	iV = Fn15961(m, G, 8610918, T)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	if iV == 0 {
		goto g
	}
	iX = Fn15964(m, G, 8809681, 8887901, 0)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	if iX == 0 {
		goto g
	}
	J = Fn14789(m, Q, R, S, ad)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	if J == 0 {
		goto g
	}
	aa = Fn14857(m, J)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	if aa == 0 {
		cd = ay
		ce = J
		goto o
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(I)))
	bb = Fn11258(m, i1, 8587616, 9)
	a = m.M
	if bb == 0 {
		goto r
	}
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+8)))
	if i2 != 6 {
		goto r
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(bb)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	if c5 == 0 {
		goto r
	}
	i3 = Fn14892(m, J, aa, c4+16, c5, ad)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	if i3 == 0 {
		dQ = ay
		dR = J
		dS = aa
		dT = 0
		goto V
	}
	bc = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(bb)))
	i5 = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	i6 = Fn15965(m, G, 8587616, c6+16, i5)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	if i6 != 0 {
		aW = bc
		aX = bc
		goto ag
	}
	g = 0
	h = ay
	i = b
	j = b
	k = S
	l = J
	n = Q
	o = d
	p = b
	q = T
	r = bc
	s = bc
	t = R
	u = aa
	v = b
	goto b
k:
	bY = 0
	Fn8929(m, bY, 2, 8610879, bY)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	cd = bY
	ce = b
	goto o
ag:
	jo = *(*int32)(unsafe.Add(a, uint32(I)))
	be = Fn11258(m, jo, 8934631, 4)
	a = m.M
	if be == 0 {
		goto s
	}
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(be)+8)))
	if jp != 6 {
		goto s
	}
	db = *(*int32)(unsafe.Add(a, uint32(be)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+12))
	if dc == 0 {
		goto s
	}
	jq = Fn14865(m, J, db+16, dc)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	if jq == 0 {
		goto W
	}
	dd = *(*int32)(unsafe.Add(a, uint32(be)))
	js = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	jt = Fn15965(m, G, 8934631, dd+16, js)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	if jt == 0 {
		goto W
	}
s:
	jv = *(*int32)(unsafe.Add(a, uint32(I)))
	b1 = Fn11258(m, jv, 8585337, 8)
	a = m.M
	if b1 == 0 {
		az = b
		goto t
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+8)))
	if jw != 6 {
		az = b
		goto t
	}
	de = *(*int32)(unsafe.Add(a, uint32(b1)))
	jx = *(*int32)(unsafe.Add(a, uint32(de)+12))
	bf = Fn14416(m, de+16, jx, 0)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	if bf == 0 {
		az = b
		goto t
	}
	jz = Fn15961(m, G, 8585337, bf)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	if jz == 0 {
		dp = bf
		dq = S
		dr = J
		ds = Q
		dt = T
		du = aW
		dv = aX
		dw = R
		dx = aa
		goto ab
	}
	az = bf
t:
	jB = Fn14860(m, J, aa, T, az)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	if jB == 0 {
		goto bc
	}
	jD = Fn14731(m, J, 0, ad)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	y = az
	df = jD
	z = S
	e = J
	A = Q
	B = T
	C = aW
	D = aX
	E = R
	F = aa
	goto T
r:
	aV = 0
	i8 = *(*int32)(unsafe.Add(a, uint32(I)))
	bZ = Fn11258(m, i8, 8421434, 3)
	a = m.M
	if bZ == aV {
		af = aV
		goto ah
	}
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+8)))
	if i9 != 6 {
		af = aV
		goto ah
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	ja = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	jb = Fn14416(m, c7+16, ja, 0)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	af = jb
ah:
	jd = *(*int32)(unsafe.Add(a, uint32(I)))
	b0 = Fn11258(m, jd, 8415544, 3)
	a = m.M
	if b0 == 0 {
		bd = aV
		goto u
	}
	je = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+8)))
	if je != 6 {
		bd = aV
		goto u
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b0)))
	jf = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	aj = Fn14416(m, c8+16, jf, 0)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	if af == 0 {
		bd = aj
		goto u
	}
	if aj != 0 {
		goto bd
	}
	bd = aj
u:
	c9 = 0
	Fn8929(m, c9, 2, 8415507, c9)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	a2 = b
	a3 = af
	a4 = bd
	goto i
bd:
	ji = Fn14872(m, J, aa, af, aj, ad)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	if ji == 0 {
		a2 = b
		a3 = af
		a4 = aj
		goto i
	}
	da = Fn14893(m, J, aa, 2, f+28, ad)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	if da == 0 {
		a2 = b
		a3 = af
		a4 = aj
		goto i
	}
	jl = *(*int32)(unsafe.Add(a, uint32(f)+28))
	jm = Fn15965(m, G, 8587616, jl, da)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	if jm == 0 {
		a2 = b
		a3 = af
		a4 = aj
		goto i
	}
	aW = af
	aX = aj
	goto ag
bc:
	b2 = 0
	g = b2
	h = ay
	i = az
	j = b2
	k = S
	l = J
	n = Q
	o = d
	p = b2
	q = T
	r = aW
	s = aX
	t = R
	u = aa
	v = b
	goto b
ba:
	aY = 0
	jF = *(*int32)(unsafe.Add(a, uint32(I)))
	b3 = Fn11258(m, jF, 8963286, 1)
	a = m.M
	if b3 == aY {
		H = aY
		goto ai
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+8)))
	if jG != 6 {
		H = aY
		goto ai
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b3)))
	jH = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	jI = Fn14416(m, dg+16, jH, 0)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	H = jI
ai:
	jK = *(*int32)(unsafe.Add(a, uint32(I)))
	b4 = Fn11258(m, jK, 8422406, 1)
	a = m.M
	if b4 == 0 {
		w = aY
		goto aj
	}
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+8)))
	if jL != 6 {
		w = aY
		goto aj
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b4)))
	jM = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	jN = Fn14416(m, dh+16, jM, 0)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	w = jN
aj:
	jP = *(*int32)(unsafe.Add(a, uint32(I)))
	b5 = Fn11258(m, jP, 8415655, 1)
	a = m.M
	if b5 == 0 {
		x = b
		goto ak
	}
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+8)))
	if jQ != 6 {
		x = b
		goto ak
	}
	di = *(*int32)(unsafe.Add(a, uint32(b5)))
	jR = *(*int32)(unsafe.Add(a, uint32(di)+12))
	jS = Fn14416(m, di+16, jR, 0)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	x = jS
ak:
	if H != 0 {
		goto be
	}
	if w == 0 {
		goto al
	}
	if x == 0 {
		goto al
	}
	b6 = 0
	bg = Fn14857(m, e)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	if bg == 0 {
		goto bf
	}
	j0 = Fn14872(m, e, bg, w, x, ad)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	if j0 != 0 {
		b7 = b6
		ao = bg
		goto aa
	}
	g = 0
	h = b6
	i = y
	j = bg
	k = z
	l = e
	n = A
	o = d
	p = w
	q = B
	r = C
	s = D
	t = E
	u = F
	v = x
	goto b
be:
	aZ = Fn14857(m, e)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	if aZ == 0 {
		goto bg
	}
	a0 = 0
	jV = Fn14879(m, e, aZ, H, a0, a0, ad)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	if jV == 0 {
		g = H
		h = a0
		i = y
		j = aZ
		k = z
		l = e
		n = A
		o = d
		p = w
		q = B
		r = C
		s = D
		t = E
		u = F
		v = x
		goto b
	}
	jX = Fn15961(m, G, 8426841, H)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	if jX == 0 {
		g = H
		h = a0
		i = y
		j = aZ
		k = z
		l = e
		n = A
		o = d
		p = w
		q = B
		r = C
		s = D
		t = E
		u = F
		v = x
		goto b
	}
	b7 = a0
	ao = aZ
	goto aa
bg:
	dj = 0
	g = H
	h = dj
	i = y
	j = dj
	k = z
	l = e
	n = A
	o = d
	p = w
	q = B
	r = C
	s = D
	t = E
	u = F
	v = x
	goto b
al:
	dl = 0
	dm = Fn15966(m, G)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	if dm != 0 {
		b9 = dm
		ca = dl
		goto Z
	}
	dn = 0
	g = dn
	h = dn
	i = y
	j = dl
	k = z
	l = e
	n = A
	o = d
	p = w
	q = B
	r = C
	s = D
	t = E
	u = F
	v = x
	goto b
bf:
	dk = 0
	g = dk
	h = b6
	i = y
	j = dk
	k = z
	l = e
	n = A
	o = d
	p = w
	q = B
	r = C
	s = D
	t = E
	u = F
	v = x
	goto b
a9:
	g = H
	h = 0
	i = y
	j = ao
	k = z
	l = e
	n = A
	o = d
	p = w
	q = B
	r = C
	s = D
	t = E
	u = F
	v = x
	goto b
a4:
	dC = 154
	dD = 137
	dE = 0
	goto a6
bh:
	ks = 1
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(ks)
	kt = Fn15701(m, N)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	if kt != 1 {
		g = aB
		h = ap
		i = y
		j = aC
		k = z
		l = e
		n = A
		o = N
		p = aD
		q = B
		r = C
		s = D
		t = E
		u = F
		v = aE
		goto b
	}
	kv = Fn15718(m, N, ap)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	if kv != 1 {
		g = aB
		h = ap
		i = y
		j = aC
		k = z
		l = e
		n = A
		o = N
		p = aD
		q = B
		r = C
		s = D
		t = E
		u = F
		v = aE
		goto b
	}
	kx = Fn15702(m, N, f+16)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	g = aB
	h = ap
	i = y
	j = aC
	k = z
	l = e
	n = A
	o = N
	p = aD
	q = B
	r = C
	s = D
	t = E
	u = F
	v = aE
	goto b
a7:
	kl = *(*int32)(unsafe.Add(a, uint32(N)+64))
	if kl == 0 {
		goto bi
	}
	dH = Fn15698(m, N, 2, 1)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	if dH != -1 {
		dM = dH
		goto bj
	}
	dI = 150
	dJ = 62
	dK = -2
bk:
	Fn15026(m)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	Fn15027(m, 8983163, dJ, 8922584)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	dL = 0
	Fn15028(m, 6, dI, dL, dL)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	dM = dK
bj:
	if dM == 0 {
		goto bh
	}
	goto a8
bi:
	dI = 154
	dJ = 53
	dK = 0
	goto bk
aY:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
U:
	k5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	ch = Fn11258(m, k6, 9160618, 7)
	a = m.M
	if ch == 0 {
		goto am
	}
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+8)))
	if k7 != 7 {
		goto am
	}
	Fn542(m, l1, 9160673, ch)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	goto c
am:
	k9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	ci = Fn11258(m, la, 9163792, 4)
	a = m.M
	if ci == 0 {
		goto an
	}
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+8)))
	if lb != 7 {
		goto an
	}
	Fn542(m, l1, 9163828, ci)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	goto c
an:
	ld = *(*int32)(unsafe.Add(a, uint32(c)+12))
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	cj = Fn11258(m, le, 9163797, 5)
	a = m.M
	if cj == 0 {
		goto j
	}
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+8)))
	if lf != 7 {
		goto j
	}
	Fn542(m, l1, 9163849, cj)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1689(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, dA, b, l, bs, dB, Y, bt, bu, bv, dC, dD, n, Z, bw, bx int32
	var by, bz, bA, dE, e, bB, bC, bD, bE, bF, dF, bG, bH, bI, aa, ab int32
	var ac, ad, dG, f, g, bJ, dH, dI, dJ, o, bK, ae, af, bL, dK, dL int32
	var dM, bM, dN, bN, bO, bP, dO, dP, p, c, h, ag, dQ, dR, dS, dT int32
	var bQ, dU, dV, dW, dX, dY, bR, bS, dZ, bT, d0, d1, bU, ah, d2, ai int32
	var d3, d4, d5, d6, d7, aj, d8, bV, i, d9, bW, ak, al, q, ea, eb int32
	var ec, ed, r, bX, ee, ef, bY, eg, bZ, eh, ei, ej, b0, s, ek, el int32
	var em, b1, am, b2, en, eo, an, b3, ao, ep, eq, er, es, et, eu, t int32
	var ev, ew, ex, b4, ap, b5, ey, ez, aq, b6, ar, eA, eB, eC, eD, u int32
	var eE, eF, eG, b7, as, b8, eH, eI, at, b9, au, eJ, eK, eL, eM, v int32
	var eN, eO, eP, ca, av, cb, eQ, eR, aw, cc, ax, eS, eT, eU, cd, w int32
	var ce, eV, eW, eX, x, y, eY, eZ, e0, cf, ay, cg, e1, e2, az, ch int32
	var aA, e3, e4, e5, e6, e7, ci, cj, z, e8, e9, fa, ck, aB, cl, fb int32
	var fc, aC, cm, aD, fd, fe, ff, fg, fh, cn, co, fi, fj, A, fk, fl int32
	var fm, cp, aE, cq, fn, fo, aF, cr, aG, fp, fq, fr, fs, B, ft, fu int32
	var fv, cs, aH, ct, fw, fx, aI, cu, aJ, fy, fz, fA, fB, C, fC, fD int32
	var fE, cv, aK, cw, fF, fG, aL, cx, aM, fH, fI, fJ, cy, D, fK, fL int32
	var fM, cz, aN, cA, fN, fO, aO, cB, aP, fP, fQ, fR, fS, fT, fU, fV int32
	var fW, fX, E, fY, fZ, f0, cC, aQ, cD, f1, f2, aR, cE, aS, f3, f4 int32
	var f5, f6, f7, f8, cF, j, F, f9, ga, gb, cG, aT, cH, gc, gd, aU int32
	var cI, G, ge, gf, cJ, aV, gg, cK, gh, aW, gi, H, gj, gk, gl, cL int32
	var aX, cM, gm, gn, aY, cN, aZ, gp, gq, gr, gs, gt, cO, I, gu, gv int32
	var gw, cP, a0, cQ, gx, gy, a1, cR, a2, gz, gA, gB, gC, gD, cS, J int32
	var gE, gF, gG, cT, a3, cU, gH, gI, a4, cV, a5, gJ, gK, gL, gM, gN int32
	var cW, K, gO, gP, gQ, cX, a6, cY, gR, gS, a7, cZ, a8, gT, gU, gV int32
	var gW, gX, gY, c0, L, c1, gZ, N, k, g0, c2, g1, g2, g3, c3, g4 int32
	var c4, g5, c5, c6, O, g6, g7, c7, a9, P, g8, ba, g9, c8, c9, Q int32
	var ha, hb, hc, da, bb, db, hd, he, bc, dc, bd, hf, hg, hh, hi, hj int32
	var dd, hk, be, hl, hm, hn, ho, hp, hq, hr, R, hs, ht, hu, de, bf int32
	var df, hv, hw, bg, dg, bh, hx, hy, hz, S, dh, hA, hB, hC, T, U int32
	var hD, hE, hF, di, bi, dj, hG, hH, bj, dk, bk, hI, hJ, hK, hL, hM int32
	var hN, dl, V, hO, hP, hQ, dm, bl, dn, hR, hS, bm, do, bn, hT, hU int32
	var hV, hW, W, hX, hY, hZ, dp, bo, dq, h0, h1, bp, dr, bq, h2, h3 int32
	var h4, ds, h5, h6, h7, dt, h8, h9, ia, ib, ic, id, ie, ig, ih, ii int32
	var ij, ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy int32
	var iz int32
	var du, dv, iA, dw, X, dx, dy, br float32
	var dz float64
	_, _, _, _, _ = dH, dL, d6, eb, hp
	d = 0
	dA = m.G0
	b = dA - 640
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l-5) <= 4294967291 {
		goto y
	}
	if l == 1 {
		goto z
	}
	Y = l0 - -64
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bt != 6 {
		goto A
	}
	dD = *(*int32)(unsafe.Add(a, uint32(Y)))
	n = dD
h:
	Z = 0
	if uint32(l) < 3 {
		f = d
		g = Z
		goto d
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bw == 3 {
		e = 1
		goto i
	}
	bx = 2
	if bw != bx {
		goto B
	}
	e = 0
i:
	if l != 4 {
		goto j
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if bB == 3 {
		f = e
		g = 1
		goto d
	}
	bC = 2
	if bB == bC {
		goto j
	}
	bD = 4
	bE = l0 + 96
	bF = Fn9550(m, bE, bD)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if bF != 2 {
		goto C
	}
	bG = bE
	bH = bD
	bI = bC
D:
	aa = 9
	ab = bG
	ac = bH
	ad = bI
k:
	Fn9530(m, aa, ac, 0, ad, ab)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
c:
	m.G0 = b + 640
	return
e:
	ag = l0 + 48
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch dQ - 6 {
	case 0:
		goto E
	default:
	case 3:
		goto F
	}
	dX = Fn11649(m, ag)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if dX == 0 {
		goto c
	}
E:
	bR = *(*int32)(unsafe.Add(a, uint32(ag)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	if bS == 0 {
		goto G
	}
	bT = bR + 16
	d0 = Fn28022(m, bT)
	a = m.M
	if d0 != bS {
		goto H
	}
	bU = 0
	ah = Fn9269(m, bT, 8992232, 16, bU, bU)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if ah == 0 {
		goto I
	}
	d4 = Fn1690(m, b+256, ah, h)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d6 = Fn9235(m, ah, 3)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	aj = d4
l:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	bV = 1
	i = Fn9493(m, 108, bV, bV)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	bW = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(bW)
	ak = 0
	al = 9936368
	q = bW
J:
	if int32(uint32(d8)>>(uint(ak)%32))&1 != 0 {
		goto K
	}
	r = q
L:
	bX = ak + 1
	if bX != 14 {
		ak = bX
		al = al + 4
		q = r
		goto J
	}
	if 3 <= r {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = i
	ef = *(*int32)(unsafe.Add(a, uint32(b)+432))
	bY = ef | 3
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = bY
	if aj != 0 {
		goto O
	}
P:
	Fn1692(m, b+256)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if bZ != 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
d:
	bJ = 0
	base.MemoryFill(m, b+256, bJ, int32(384))
	if n == bJ {
		p = Z
		c = f
		h = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = n + 16
	dH = Fn11852(m, b+252, 0, 9227333, b+160)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	o = dJ + 1
S:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if bK != 32 {
		goto T
	}
	dP = 44
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(dP)
U:
	o = o + 1
	goto S
C:
	f = e
	g = base.B2i32(bF != 0)
	goto d
j:
	f = e
	g = 0
	goto d
y:
	bs = 1
	Fn9529(m, bs, 4)
	a = m.M
	dB = m.ExcPending
	if dB == 0 {
		aa = bs
		ab = d
		ac = d
		ad = d
		goto k
	}
a:
	return
z:
	base.MemoryFill(m, b+256, int32(0), int32(384))
	p = d
	c = d
	h = d
	goto e
A:
	if bt == 1 {
		n = d
		goto h
	}
	bu = 2
	bv = Fn9547(m, Y, bu)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if bv != 0 {
		n = bv
		goto h
	}
	aa = 9
	ab = Y
	ac = bu
	ad = 5
	goto k
B:
	by = 3
	bz = l0 + 80
	bA = Fn9550(m, bz, by)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if bA == 2 {
		bG = bz
		bH = by
		bI = bx
		goto D
	}
	e = base.B2i32(bA != 0)
	goto i
T:
	if bK != 0 {
		goto U
	}
	ae = 9936368
	af = 0
	bL = Z
V:
	dK = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dK
	dL = Fn9116(m, b+176, 64, 9227333, b+144)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+252))
	dN = Fn28030(m, bM, b+176)
	a = m.M
	if dN != 0 {
		goto W
	}
	bN = 0
X:
	bO = bN | bL
	bP = af + 1
	if bP != 14 {
		ae = ae + 4
		af = bP
		bL = bO
		goto V
	}
	Fn9443(m, bM)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	p = bO
	c = f
	h = g
	goto e
W:
	bN = int32(1) << (uint(af) % 32)
	goto X
F:
	dR = *(*int32)(unsafe.Add(a, uint32(ag)))
	dS = *(*int32)(unsafe.Add(a, _consts[3]))
	dT = *(*int32)(unsafe.Add(a, _consts[4]))
	bQ = Fn11509(m, dR, 8702188, dS, dT)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if bQ == 0 {
		goto c
	}
	dV = Fn1690(m, b+256, bQ, h)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	aj = dV
	goto l
G:
	Fn9543(m, 1)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto c
H:
	Fn9538(m, 1, 8540610, 0)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto c
I:
	ai = 0
	Fn1691(m, ai, ai, 2, 8833052, ai)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	aj = d
	goto l
K:
	ea = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ea
	eb = Fn9116(m, i+q, 108-q, 9299389, b+128)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = Fn28022(m, i)
	a = m.M
	r = ed
	goto L
M:
	ee = 0
	*(*uint8)(unsafe.Add(a, uint32(i+r-2))) = uint8(ee)
	goto N
m:
	ei = Fn11261(m)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ei
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if b0 != 0 {
		goto Y
	}
Z:
	eu = *(*int32)(unsafe.Add(a, uint32(b)+264))
	t = *(*int32)(unsafe.Add(a, uint32(b)+436))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if t != ev {
		goto aa
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b)+444))
	b4 = 1
	if t != 0 {
		goto ab
	}
	ap = b4
ac:
	b5 = Fn9495(m, ex, ap, 24, 0)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = b5
	ez = *(*int32)(unsafe.Add(a, uint32(b)+436))
	aq = ez
	b6 = b5
ad:
	ar = b6 + aq*24
	*(*int64)(unsafe.Add(a, uint32(ar))) = 4295622655
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = aq + 1
	eA = Fn9499(m, 8822080)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = eu
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = eA
	eC = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = eC | 1
	eD = *(*int32)(unsafe.Add(a, uint32(b)+272))
	u = *(*int32)(unsafe.Add(a, uint32(b)+436))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if u != eE {
		goto ae
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+444))
	b7 = 1
	if u != 0 {
		goto af
	}
	as = b7
ag:
	b8 = Fn9495(m, eG, as, 24, 0)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = b8
	eI = *(*int32)(unsafe.Add(a, uint32(b)+436))
	at = eI
	b9 = b8
ah:
	au = b9 + at*24
	*(*int64)(unsafe.Add(a, uint32(au))) = 4295622655
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = at + 1
	eJ = Fn9499(m, 8775119)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = eD
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = eJ
	eL = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = eL | 1
	eM = *(*int32)(unsafe.Add(a, uint32(b)+276))
	v = *(*int32)(unsafe.Add(a, uint32(b)+436))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if v != eN {
		goto ai
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b)+444))
	ca = 1
	if v != 0 {
		goto aj
	}
	av = ca
ak:
	cb = Fn9495(m, eP, av, 24, 0)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = cb
	eR = *(*int32)(unsafe.Add(a, uint32(b)+436))
	aw = eR
	cc = cb
al:
	ax = cc + aw*24
	*(*int64)(unsafe.Add(a, uint32(ax))) = 4295622655
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = aw + 1
	eS = Fn9499(m, 8816126)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = eM
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = eS
	eU = *(*int32)(unsafe.Add(a, uint32(b)+432))
	cd = 1
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = eU | cd
	w = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if int32(base.Ui32(int32(2091007))>>(uint(w)%32))&cd&base.B2i32(uint32(w) <= 20) == 0 {
		goto am
	}
	eX = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[5])))
	x = eX
n:
	if x != 0 {
		goto an
	}
ao:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ci != 0 {
		goto ap
	}
	cj = 9110303
aq:
	z = *(*int32)(unsafe.Add(a, uint32(b)+436))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if z != e8 {
		goto ar
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+444))
	ck = 1
	if z != 0 {
		goto as
	}
	aB = ck
at:
	cl = Fn9495(m, fa, aB, 24, 0)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = cl
	fc = *(*int32)(unsafe.Add(a, uint32(b)+436))
	aC = fc
	cm = cl
au:
	aD = cm + aC*24
	*(*int64)(unsafe.Add(a, uint32(aD))) = 4295163903
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = aC + 1
	fd = Fn9499(m, 8884000)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = fd
	ff = Fn9499(m, cj)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = ff
	fh = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = fh | 1
	cn = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if cn <= 0 {
		goto o
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if co <= 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cn
	Fn1693(m, b+256, 8709582, 9284078, b+112)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	fj = *(*int32)(unsafe.Add(a, uint32(b)+280))
	A = *(*int32)(unsafe.Add(a, uint32(b)+448))
	fk = *(*int32)(unsafe.Add(a, uint32(b)+452))
	if A != fk {
		goto av
	}
	fm = *(*int32)(unsafe.Add(a, uint32(b)+456))
	cp = 1
	if A != 0 {
		goto aw
	}
	aE = cp
ax:
	cq = Fn9495(m, fm, aE, 24, 0)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = cq
	fo = *(*int32)(unsafe.Add(a, uint32(b)+448))
	aF = fo
	cr = cq
ay:
	aG = cr + aF*24
	*(*int64)(unsafe.Add(a, uint32(aG))) = 4295622655
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = aF + 1
	fp = Fn9499(m, 8478944)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = fj
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = fp
	fr = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = fr | 2
	fs = *(*int32)(unsafe.Add(a, uint32(b)+284))
	B = *(*int32)(unsafe.Add(a, uint32(b)+448))
	ft = *(*int32)(unsafe.Add(a, uint32(b)+452))
	if B != ft {
		goto az
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b)+456))
	cs = 1
	if B != 0 {
		goto aA
	}
	aH = cs
aB:
	ct = Fn9495(m, fv, aH, 24, 0)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = ct
	fx = *(*int32)(unsafe.Add(a, uint32(b)+448))
	aI = fx
	cu = ct
aC:
	aJ = cu + aI*24
	*(*int64)(unsafe.Add(a, uint32(aJ))) = 4295622655
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = aI + 1
	fy = Fn9499(m, 8738543)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = fs
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = fy
	fA = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = fA | 2
o:
	fB = *(*int32)(unsafe.Add(a, uint32(b)+288))
	C = *(*int32)(unsafe.Add(a, uint32(b)+448))
	fC = *(*int32)(unsafe.Add(a, uint32(b)+452))
	if C != fC {
		goto aD
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b)+456))
	cv = 1
	if C != 0 {
		goto aE
	}
	aK = cv
aF:
	cw = Fn9495(m, fE, aK, 24, 0)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = cw
	fG = *(*int32)(unsafe.Add(a, uint32(b)+448))
	aL = fG
	cx = cw
aG:
	aM = cx + aL*24
	*(*int64)(unsafe.Add(a, uint32(aM))) = 4295622655
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = aL + 1
	fH = Fn9499(m, 8594108)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = fB
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = fH
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = fJ | 2
	cy = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if cy != -1 {
		goto aH
	}
aI:
	du = *(*float32)(unsafe.Add(a, uint32(b)+340))
	if base.F32_eq(du, float32(0)) != 0 {
		goto p
	}
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_promote_f32(du)
	Fn1693(m, b+256, 8738157, 8695721, b+96)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	dv = *(*float32)(unsafe.Add(a, uint32(b)+320))
	if base.F32_eq(dv, float32(0)) != 0 {
		goto p
	}
	iA = *(*float32)(unsafe.Add(a, uint32(b)+340))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_promote_f32(base.F32_mul(base.F32_div(iA, dv), float32(35))), float64(0.5)))
	Fn1693(m, b+256, 8738153, 8695709, b+80)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
p:
	dw = *(*float32)(unsafe.Add(a, uint32(b)+320))
	if base.F32_ne(dw, float32(0)) != 0 {
		goto aJ
	}
aK:
	X = *(*float32)(unsafe.Add(a, uint32(b)+304))
	if base.F32_gt(X, float32(0)) == 0 {
		goto q
	}
	dz = base.F64_promote_f32(X)
	if base.F32_le(X, float32(0.5)) == 0 {
		goto r
	}
	dx = base.F32_add(base.F32_div(float32(1), X), float32(0.5))
	if base.F32_lt(dx, float32(2.1474836e+09)) == 0 {
		goto r
	}
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = base.I32_trunc_sat_f32_s(dx)
	Fn1693(m, b+256, 8822093, 9242175, b+32)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
q:
	dy = *(*float32)(unsafe.Add(a, uint32(b)+300))
	if base.F32_ne(dy, float32(0)) != 0 {
		goto aL
	}
aM:
	br = *(*float32)(unsafe.Add(a, uint32(b)+344))
	if base.F32_eq(br, float32(0)) != 0 {
		goto s
	}
	if base.F32_lt(br, float32(0)) != 0 {
		goto aN
	}
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_promote_f32(br)
	Fn1693(m, b+256, 8872998, 8702366, b)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
s:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if cF == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+356))
	F = *(*int32)(unsafe.Add(a, uint32(b)+448))
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+452))
	if F != f9 {
		goto aO
	}
	gb = *(*int32)(unsafe.Add(a, uint32(b)+456))
	cG = 1
	if F != 0 {
		goto aP
	}
	aT = cG
aQ:
	cH = Fn9495(m, gb, aT, 24, 0)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = cH
	gd = *(*int32)(unsafe.Add(a, uint32(b)+448))
	aU = gd
	cI = cH
aR:
	G = cI + aU*24
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(G))) = 524287
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = aU + 1
	ge = Fn9499(m, 8466204)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ge
	cJ = 1
	aV = Fn9493(m, j, cJ, cJ)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aV
	if j != 0 {
		goto aS
	}
aT:
	cK = 0
	*(*uint8)(unsafe.Add(a, uint32(j+aV))) = uint8(cK)
	gh = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = gh | 2
	aW = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if aW == cK {
		goto f
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if gi == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+448))
	gj = *(*int32)(unsafe.Add(a, uint32(b)+452))
	if H != gj {
		goto aU
	}
	gl = *(*int32)(unsafe.Add(a, uint32(b)+456))
	cL = 1
	if H != 0 {
		goto aV
	}
	aX = cL
aW:
	cM = Fn9495(m, gl, aX, 24, 0)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = cM
	gn = *(*int32)(unsafe.Add(a, uint32(b)+448))
	aY = gn
	cN = cM
aX:
	aZ = cN + aY*24
	*(*int64)(unsafe.Add(a, uint32(aZ))) = 4295163903
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = aY + 1
	gp = Fn9499(m, 8763748)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = gp
	gr = Fn9499(m, aW)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = gr
	gt = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = gt | 2
f:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if cO != 0 {
		goto aY
	}
aZ:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if cS != 0 {
		goto a0
	}
a1:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+396))
	if cW != 0 {
		goto a2
	}
a3:
	gY = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if 0 < gY {
		goto a4
	}
a5:
	be = *(*int32)(unsafe.Add(a, uint32(b)+420))
	if be == 0 {
		goto t
	}
	if h != 0 {
		goto a6
	}
a7:
	hn = *(*int32)(unsafe.Add(a, uint32(b)+412))
	if hn != 0 {
		goto a8
	}
a9:
	hp = Fn1695(m, b+256)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
ba:
	hr = *(*int32)(unsafe.Add(a, uint32(b)+408))
	R = *(*int32)(unsafe.Add(a, uint32(b)+448))
	hs = *(*int32)(unsafe.Add(a, uint32(b)+452))
	if R != hs {
		goto bb
	}
	hu = *(*int32)(unsafe.Add(a, uint32(b)+456))
	de = 1
	if R != 0 {
		goto bc
	}
	bf = de
bd:
	df = Fn9495(m, hu, bf, 24, 0)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = df
	hw = *(*int32)(unsafe.Add(a, uint32(b)+448))
	bg = hw
	dg = df
be:
	bh = dg + bg*24
	*(*int64)(unsafe.Add(a, uint32(bh))) = 4295622655
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = bg + 1
	hx = Fn9499(m, 8816116)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = hr
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = hx
	hz = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = hz | 2
	S = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if int32(base.Ui32(int32(2091007))>>(uint(S)%32))&1&base.B2i32(uint32(S) <= 20) == 0 {
		goto bf
	}
	hC = *(*int32)(unsafe.Add(a, uint32(S<<2)+uint32(_consts[5])))
	T = hC
u:
	if T == 0 {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+448))
	hD = *(*int32)(unsafe.Add(a, uint32(b)+452))
	if U != hD {
		goto bg
	}
	hF = *(*int32)(unsafe.Add(a, uint32(b)+456))
	di = 1
	if U != 0 {
		goto bh
	}
	bi = di
bi:
	dj = Fn9495(m, hF, bi, 24, 0)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = dj
	hH = *(*int32)(unsafe.Add(a, uint32(b)+448))
	bj = hH
	dk = dj
bj:
	bk = dk + bj*24
	*(*int64)(unsafe.Add(a, uint32(bk))) = 4295163903
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = bj + 1
	hI = Fn9499(m, 8816010)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = hI
	hK = Fn9499(m, T)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = hK
	hM = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = hM | 2
t:
	hN = *(*int32)(unsafe.Add(a, uint32(b)+412))
	if hN == 0 {
		goto v
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if dl == 0 {
		goto v
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+448))
	hO = *(*int32)(unsafe.Add(a, uint32(b)+452))
	if V != hO {
		goto bk
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+456))
	dm = 1
	if V != 0 {
		goto bl
	}
	bl = dm
bm:
	dn = Fn9495(m, hQ, bl, 24, 0)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = dn
	hS = *(*int32)(unsafe.Add(a, uint32(b)+448))
	bm = hS
	do = dn
bn:
	bn = do + bm*24
	*(*int64)(unsafe.Add(a, uint32(bn))) = 4295622655
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = bm + 1
	hT = Fn9499(m, 8478934)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = dl
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = hT
	hV = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = hV | 2
	hW = *(*int32)(unsafe.Add(a, uint32(b)+412))
	W = *(*int32)(unsafe.Add(a, uint32(b)+448))
	hX = *(*int32)(unsafe.Add(a, uint32(b)+452))
	if W != hX {
		goto bo
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+456))
	dp = 1
	if W != 0 {
		goto bp
	}
	bo = dp
bq:
	dq = Fn9495(m, hZ, bo, 24, 0)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = dq
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+448))
	bp = h1
	dr = dq
br:
	bq = dr + bp*24
	*(*int64)(unsafe.Add(a, uint32(bq))) = 4295622655
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = bp + 1
	h2 = Fn9499(m, 8738533)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bq)+16)) = hW
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = h2
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = h4 | 2
v:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ds != 0 {
		goto bs
	}
bt:
	h6 = Fn1696(m, l1, c, b+256, 0)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	if h6 == -1 {
		goto b
	}
	dt = 1
	h8 = Fn1696(m, l1, dt, b+256, dt)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	if h8 == -1 {
		goto b
	}
	ia = Fn1696(m, l1, c, b+256, 2)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	if ia == -1 {
		goto b
	}
	ic = Fn1696(m, l1, c, b+256, 3)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	if ic == -1 {
		goto b
	}
	ie = Fn1696(m, l1, 1, b+256, 4)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	if ie == -1 {
		goto b
	}
	ih = Fn1696(m, l1, 1, b+256, 5)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	if ih == -1 {
		goto b
	}
	ij = Fn1696(m, l1, c, b+256, 7)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	if ij == -1 {
		goto b
	}
	il = Fn1696(m, l1, c, b+256, 9)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	if il == -1 {
		goto b
	}
	in = Fn1696(m, l1, c, b+256, 10)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	if in == -1 {
		goto b
	}
	ip = Fn1696(m, l1, c, b+256, 8)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	if ip == -1 {
		goto b
	}
	ir = Fn1696(m, l1, c, b+256, 11)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	if ir == -1 {
		goto b
	}
	it = Fn1696(m, l1, c, b+256, 12)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	if it == -1 {
		goto b
	}
	iv = Fn1696(m, l1, c, b+256, 13)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	if iv == -1 {
		goto b
	}
	Fn1692(m, b+256)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	goto c
O:
	if p == 0 {
		goto m
	}
	if bY&p != 0 {
		goto m
	}
	goto P
Q:
	Fn9443(m, bZ)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto R
Y:
	s = *(*int32)(unsafe.Add(a, uint32(b)+436))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if s != ek {
		goto bu
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+444))
	b1 = 1
	if s != 0 {
		goto bv
	}
	am = b1
bw:
	b2 = Fn9495(m, em, am, 24, 0)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = b2
	eo = *(*int32)(unsafe.Add(a, uint32(b)+436))
	an = eo
	b3 = b2
bx:
	ao = b3 + an*24
	*(*int64)(unsafe.Add(a, uint32(ao))) = 4295163903
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = an + 1
	ep = Fn9499(m, 8828876)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = ep
	er = Fn9499(m, b0)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = er
	et = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = et | 1
	goto Z
bu:
	el = *(*int32)(unsafe.Add(a, uint32(b)+444))
	an = s
	b3 = el
	goto bx
bv:
	am = s << (uint(b1) % 32)
	goto bw
aa:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+444))
	aq = t
	b6 = ew
	goto ad
ab:
	ap = t << (uint(b4) % 32)
	goto ac
ae:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+444))
	at = u
	b9 = eF
	goto ah
af:
	as = u << (uint(b7) % 32)
	goto ag
ai:
	eO = *(*int32)(unsafe.Add(a, uint32(b)+444))
	aw = v
	cc = eO
	goto al
aj:
	av = v << (uint(ca) % 32)
	goto ak
am:
	ce = Fn11333(m, 25563512, w)
	a = m.M
	if ce != 0 {
		eV = *(*int32)(unsafe.Add(a, uint32(ce)))
		eW = *(*int32)(unsafe.Add(a, uint32(eV)))
		x = eW
		goto n
	}
	x = 8701135
	goto n
an:
	y = *(*int32)(unsafe.Add(a, uint32(b)+436))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if y != eY {
		goto by
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+444))
	cf = 1
	if y != 0 {
		goto bz
	}
	ay = cf
bA:
	cg = Fn9495(m, e0, ay, 24, 0)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = cg
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+436))
	az = e2
	ch = cg
bB:
	aA = ch + az*24
	*(*int64)(unsafe.Add(a, uint32(aA))) = 4295163903
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = az + 1
	e3 = Fn9499(m, 8816020)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = e3
	e5 = Fn9499(m, x)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = e5
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = e7 | 1
	goto ao
by:
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+444))
	az = y
	ch = eZ
	goto bB
bz:
	ay = y << (uint(cf) % 32)
	goto bA
ap:
	cj = ci
	goto aq
ar:
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+444))
	aC = z
	cm = e9
	goto au
as:
	aB = z << (uint(ck) % 32)
	goto at
av:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+456))
	aF = A
	cr = fl
	goto ay
aw:
	aE = A << (uint(cp) % 32)
	goto ax
az:
	fu = *(*int32)(unsafe.Add(a, uint32(b)+456))
	aI = B
	cu = fu
	goto aC
aA:
	aH = B << (uint(cs) % 32)
	goto aB
aD:
	fD = *(*int32)(unsafe.Add(a, uint32(b)+456))
	aL = C
	cx = fD
	goto aG
aE:
	aK = C << (uint(cv) % 32)
	goto aF
aH:
	D = *(*int32)(unsafe.Add(a, uint32(b)+448))
	fK = *(*int32)(unsafe.Add(a, uint32(b)+452))
	if D != fK {
		goto bC
	}
	fM = *(*int32)(unsafe.Add(a, uint32(b)+456))
	cz = 1
	if D != 0 {
		goto bD
	}
	aN = cz
bE:
	cA = Fn9495(m, fM, aN, 24, 0)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = cA
	fO = *(*int32)(unsafe.Add(a, uint32(b)+448))
	aO = fO
	cB = cA
bF:
	aP = cB + aO*24
	*(*int64)(unsafe.Add(a, uint32(aP))) = 4295622655
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = aO + 1
	fP = Fn9499(m, 9003694)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = cy
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = fP
	fR = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = fR | 2
	goto aI
bC:
	fL = *(*int32)(unsafe.Add(a, uint32(b)+456))
	aO = D
	cB = fL
	goto bF
bD:
	aN = D << (uint(cz) % 32)
	goto bE
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = base.I32_trunc_sat_f32_s(dw)
	Fn1693(m, b+256, 8738524, 8695709, b - -64)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	goto aK
r:
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = dz
	Fn1693(m, b+256, 8822093, 8580695, b+48)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	goto q
aL:
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_promote_f32(dy)
	Fn1693(m, b+256, 8618979, 9101999, b+16)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	goto aM
aN:
	E = *(*int32)(unsafe.Add(a, uint32(b)+448))
	fY = *(*int32)(unsafe.Add(a, uint32(b)+452))
	if E != fY {
		goto bG
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+456))
	cC = 1
	if E != 0 {
		goto bH
	}
	aQ = cC
bI:
	cD = Fn9495(m, f0, aQ, 24, 0)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = cD
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+448))
	aR = f2
	cE = cD
bJ:
	aS = cE + aR*24
	*(*int64)(unsafe.Add(a, uint32(aS))) = 4295163903
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = aR + 1
	f3 = Fn9499(m, 8872998)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = f3
	f5 = Fn9499(m, 8788083)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = f5
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = f7 | 2
	goto s
bG:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+456))
	aR = E
	cE = fZ
	goto bJ
bH:
	aQ = E << (uint(cC) % 32)
	goto bI
aO:
	ga = *(*int32)(unsafe.Add(a, uint32(b)+456))
	aU = F
	cI = ga
	goto aR
aP:
	aT = F << (uint(cG) % 32)
	goto aQ
aS:
	base.MemoryCopy(m, aV, cF, j)
	goto aT
aU:
	gk = *(*int32)(unsafe.Add(a, uint32(b)+456))
	aY = H
	cN = gk
	goto aX
aV:
	aX = H << (uint(cL) % 32)
	goto aW
aY:
	I = *(*int32)(unsafe.Add(a, uint32(b)+448))
	gu = *(*int32)(unsafe.Add(a, uint32(b)+452))
	if I != gu {
		goto bK
	}
	gw = *(*int32)(unsafe.Add(a, uint32(b)+456))
	cP = 1
	if I != 0 {
		goto bL
	}
	a0 = cP
bM:
	cQ = Fn9495(m, gw, a0, 24, 0)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = cQ
	gy = *(*int32)(unsafe.Add(a, uint32(b)+448))
	a1 = gy
	cR = cQ
bN:
	a2 = cR + a1*24
	*(*int64)(unsafe.Add(a, uint32(a2))) = 4295163903
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = a1 + 1
	gz = Fn9499(m, 8478417)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = gz
	gB = Fn9499(m, cO)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+16)) = gB
	gD = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = gD | 2
	goto aZ
bK:
	gv = *(*int32)(unsafe.Add(a, uint32(b)+456))
	a1 = I
	cR = gv
	goto bN
bL:
	a0 = I << (uint(cP) % 32)
	goto bM
a0:
	J = *(*int32)(unsafe.Add(a, uint32(b)+448))
	gE = *(*int32)(unsafe.Add(a, uint32(b)+452))
	if J != gE {
		goto bO
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b)+456))
	cT = 1
	if J != 0 {
		goto bP
	}
	a3 = cT
bQ:
	cU = Fn9495(m, gG, a3, 24, 0)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = cU
	gI = *(*int32)(unsafe.Add(a, uint32(b)+448))
	a4 = gI
	cV = cU
bR:
	a5 = cV + a4*24
	*(*int64)(unsafe.Add(a, uint32(a5))) = 4295163903
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = a4 + 1
	gJ = Fn9499(m, 8608077)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = gJ
	gL = Fn9499(m, cS)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = gL
	gN = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = gN | 2
	goto a1
bO:
	gF = *(*int32)(unsafe.Add(a, uint32(b)+456))
	a4 = J
	cV = gF
	goto bR
bP:
	a3 = J << (uint(cT) % 32)
	goto bQ
a2:
	K = *(*int32)(unsafe.Add(a, uint32(b)+448))
	gO = *(*int32)(unsafe.Add(a, uint32(b)+452))
	if K != gO {
		goto bS
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+456))
	cX = 1
	if K != 0 {
		goto bT
	}
	a6 = cX
bU:
	cY = Fn9495(m, gQ, a6, 24, 0)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = cY
	gS = *(*int32)(unsafe.Add(a, uint32(b)+448))
	a7 = gS
	cZ = cY
bV:
	a8 = cZ + a7*24
	*(*int64)(unsafe.Add(a, uint32(a8))) = 4295163903
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = a7 + 1
	gT = Fn9499(m, 8583533)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = gT
	gV = Fn9499(m, cW)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = gV
	gX = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = gX | 2
	goto a3
bS:
	gP = *(*int32)(unsafe.Add(a, uint32(b)+456))
	a7 = K
	cZ = gP
	goto bV
bT:
	a6 = K << (uint(cX) % 32)
	goto bU
a4:
	c0 = 0
	L = c0
	c1 = c0
bW:
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+404))
	N = *(*int32)(unsafe.Add(a, uint32(gZ+L+8)))
	k = Fn1688(m, 9929680)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	c2 = 0
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if g1&4 != 0 {
		goto bX
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	g5 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4+(g5|N)<<2)))
	if c5 == -1 {
		a9 = c2
		goto g
	}
	c6 = c5
bY:
	O = c6 + c4
	g6 = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if g6 != N {
		goto w
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if g7 != 0 {
		goto w
	}
	P = O
x:
	if P != 0 {
		goto bZ
	}
	ba = 0
b0:
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+404))
	c8 = *(*int32)(unsafe.Add(a, uint32(g9+L)))
	if c8 != 0 {
		goto b1
	}
b2:
	dd = c1 + 1
	hk = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if dd < hk {
		L = L + 12
		c1 = dd
		goto bW
	}
	goto a5
g:
	P = a9
	goto x
bX:
	g2 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(N) < uint32(g2) {
		goto b3
	}
b4:
	P = 0
	goto x
b3:
	g3 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	c3 = g3 + N<<4
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+8)))
	if g4 != 0 {
		a9 = c3
		goto g
	}
	goto b4
b5:
	a9 = c2
	goto g
w:
	c7 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if c7 != -1 {
		c6 = c7
		goto bY
	}
	goto b5
bZ:
	g8 = *(*int32)(unsafe.Add(a, uint32(P)))
	ba = g8
	goto b0
b1:
	if ba != 0 {
		goto b6
	}
	c9 = 8768318
b7:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+580))
	ha = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if Q != ha {
		goto b8
	}
	hc = *(*int32)(unsafe.Add(a, uint32(b)+588))
	da = 1
	if Q != 0 {
		goto b9
	}
	bb = da
ca:
	db = Fn9495(m, hc, bb, 24, 0)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = db
	he = *(*int32)(unsafe.Add(a, uint32(b)+580))
	bc = he
	dc = db
cb:
	bd = dc + bc*24
	*(*int64)(unsafe.Add(a, uint32(bd))) = 4295163903
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = bc + 1
	hf = Fn9499(m, c9)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = hf
	hh = Fn9499(m, c8)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bd)+16)) = hh
	hj = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = hj | 4096
	goto b2
b6:
	c9 = ba
	goto b7
b8:
	hb = *(*int32)(unsafe.Add(a, uint32(b)+588))
	bc = Q
	dc = hb
	goto cb
b9:
	bb = Q << (uint(da) % 32)
	goto ca
a6:
	hl = *(*int32)(unsafe.Add(a, uint32(b)+428))
	Fn1694(m, b+256, 4, 9083758, -1, 7, be, hl, be)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	goto a7
a8:
	ho = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if ho != 0 {
		goto ba
	}
	goto a9
bb:
	ht = *(*int32)(unsafe.Add(a, uint32(b)+456))
	bg = R
	dg = ht
	goto be
bc:
	bf = R << (uint(de) % 32)
	goto bd
bf:
	dh = Fn11333(m, 25563512, S)
	a = m.M
	if dh != 0 {
		hA = *(*int32)(unsafe.Add(a, uint32(dh)))
		hB = *(*int32)(unsafe.Add(a, uint32(hA)))
		T = hB
		goto u
	}
	T = 8701135
	goto u
bg:
	hE = *(*int32)(unsafe.Add(a, uint32(b)+456))
	bj = U
	dk = hE
	goto bj
bh:
	bi = U << (uint(di) % 32)
	goto bi
bk:
	hP = *(*int32)(unsafe.Add(a, uint32(b)+456))
	bm = V
	do = hP
	goto bn
bl:
	bl = V << (uint(dm) % 32)
	goto bm
bo:
	hY = *(*int32)(unsafe.Add(a, uint32(b)+456))
	bp = W
	dr = hY
	goto br
bp:
	bo = W << (uint(dp) % 32)
	goto bq
bs:
	Fn9443(m, ds)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	goto bt
b:
	Fn1692(m, b+256)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	Fn11805(m, l1)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto c
}
func Fn7774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, eV, b, cE, eW, c, aW, l, cF, t, eX, eY, aX, bs, cG, cH int32
	var bt, aa, K, z, T, bu, aY, bv, bw, aZ, bx, cI, ab, eZ, by, e0 int32
	var cJ, cK, cL, bz, cM, cN, a0, a1, ac, a2, U, bA, a3, cO, e1, e2 int32
	var bB, cP, e3, bC, ap, cQ, cR, cS, bD, L, bE, cT, cU, a4, cV, cW int32
	var e4, aq, cX, cY, e5, cZ, c0, bF, e6, a5, c1, c2, bG, c3, e7, e8 int32
	var N, E, e9, fa, fb, ar, c4, a6, as, c5, fc, c6, fd, a7, c7, bH int32
	var bI, c8, fe, ff, fg, a8, c9, da, db, a9, dc, dd, de, ad, ba, df int32
	var bJ, dg, dh, fh, di, fi, dj, O, dk, dl, dm, fj, bK, fk, fl, fm int32
	var fn, dn, do, fo, fp, fq, dp, dq, dr, ds, at, dt, au, n, P, u int32
	var F, v, bL, du, bb, dv, bM, bc, dw, dx, fr, fs, bN, ft, dy, bd int32
	var bO, w, d, dz, fu, fv, dA, dB, fw, be, av, Q, dC, dD, fx, bP int32
	var ae, dE, bf, dF, dG, bQ, aw, fy, fz, fA, fB, dH, fC, dI, dJ, bR int32
	var bg, dK, dL, dM, ax, ay, az, dN, bh, G, af, V, q, k, dO, o int32
	var bS, fD, dP, bT, fE, W, A, bU, r, bV, dQ, dR, bi, bW, dS, bX int32
	var R, S, bY, bZ, dT, bj, aA, aB, x, b0, fF, dU, C, H, dV, aC int32
	var fG, fH, fI, fJ, b1, aD, fK, fL, fM, aE, aF, fN, dW, fO, fP, fQ int32
	var b2, aG, fR, fS, fT, fU, fV, dX, b3, fW, ag, b4, s, ah, ai, b5 int32
	var b6, aH, bk, dY, dZ, d0, I, J, D, d1, b7, fX, d2, d3, b8, X int32
	var aI, d4, fY, fZ, aJ, f0, f1, f2, f3, d5, f4, d6, f5, B, b9, aj int32
	var d7, ak, al, ca, cb, d8, f6, d9, aK, f7, f8, cc, aL, f9, ga, gb int32
	var gc, aM, aN, gd, ea, ge, gf, gg, gh, y, cd, eb, ce, cf, ec, j int32
	var ed, ee, gi, bl, Y, ef, aO, gj, cg, eg, ch, ci, cj, ck, eh, cl int32
	var aP, cm, ei, gk, gl, ej, gm, gn, ek, el, aQ, em, en, gp, gq, eo int32
	var cn, co, ep, bm, am, an, bn, eq, er, gr, gs, es, gt, gu, et, cp int32
	var gv, eu, ev, ew, gw, cq, gx, cr, ex, cs, ey, ez, ct, gy, gz, eA int32
	var gA, eB, aR, eC, bo, cu, eD, gB, eE, eF, bp, eG, gC, eH, gD, eI int32
	var cv, cw, eJ, eK, eL, Z, eM, gE, gF, eN, gG, gH, cx, aS, gI, gJ int32
	var gK, aT, aU, gL, eO, gM, gN, bq, gO, e, f, g, h, i, eP, cy int32
	var cz, cA, cB, br, cC, eQ, eR, eS, eT, ao, gP, gQ, aV int32
	var gR, gS, gT, gU, gV, gW, gX, gY, eU int64
	var cD float64
	_, _, _, _ = e1, fl, fH, gj
	p = 0
	eV = m.G0
	b = eV - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = -1
	cE = b + 104
	eW = m.G0
	c = eW - 144
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = l1
	if l2 < p {
		goto ac
	}
	aW = p
ad:
	l = l2 - aW
	cF = 0
	if cF < l {
		goto ae
	}
	t = cF
af:
	if t < 17 {
		goto ag
	}
	eX = Fn9493(m, 4, t, 0)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	aX = eX
	bs = t
ah:
	cG = bs << 2
	if cG != 0 {
		goto ai
	}
aj:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if cH == 0 {
		goto ak
	}
	bt = cH
	aa = l1
	K = bs
	z = aX
	T = p
	bu = p
	aY = p
	bv = p
q:
	bw = aa + 1
	if bt&255 != 37 {
		goto al
	}
	aZ = aa + 2
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	if bx == 37 {
		goto am
	}
	if bx == 42 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = aZ
	if 9 < uint32((bx-48)&255) {
		goto r
	}
	ab = Fn28006(m, bw, c+136, 10)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+136))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if e0 != 36 {
		goto r
	}
	cJ = by + 2
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = cJ
	if bv != 0 {
		goto s
	}
	if ab <= 0 {
		goto n
	}
	if base.B2i32(t != 0)&base.B2i32(t < ab) != 0 {
		goto n
	}
	if t == 0 {
		goto ao
	}
	cL = T
ap:
	bz = 1
	cM = 0
	a0 = by + bz
	a1 = cJ
	ac = cL
	a2 = bz
	U = ab - bz
	bA = cM
	a3 = cM
t:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if uint32((cO-48)&255) <= 9 {
		goto aq
	}
	bC = a0
	ap = a1
	cQ = cO
ar:
	cR = cQ & 255
	switch cR - 104 {
	case 0, 4:
		goto u
	case 1, 2, 3:
		bD = bC
		L = ap
		goto v
	default:
	}
	if cR == 76 {
		goto u
	}
	bD = bC
	L = ap
v:
	bE = 0
	if base.B2i32(base.B2i32(t == bE)|a3 == bE)&base.B2i32(t <= U) == bE {
		goto as
	}
	if a2 == 0 {
		goto at
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8845795
	Fn11882(m, 8580673, c+16)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	O = z
e:
	dk = -2
	if O == c - -64 {
		bK = dk
		goto w
	}
	dl = dk
	dm = O
au:
	Fn9443(m, dm)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	bK = dl
w:
	m.G0 = c + 144
	if bK != 0 {
		goto av
	}
	fl = base.B2i32(l <= 0)
	if l <= 0 {
		goto aw
	}
	dq = aW - 1
ax:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if dr == 0 {
		ao = p
		goto g
	}
	if l <= 0 {
		goto ay
	}
	ds = aW
az:
	at = l1
	dt = dr
	au = ds
	n = l0
	P = p
	u = p
	F = p
	v = p
aA:
	bL = at + 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bL
	du = dt & 255
	switch du - 9 {
	case 0, 1, 2, 3, 4, 23:
		goto aB
	default:
	case 28:
		goto aC
	}
aD:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if eP == 0 {
		goto c
	}
	if eP != du {
		ao = F
		goto g
	}
	cy = au
	cz = n + 1
	cA = P
	cB = u
	br = F
	cC = v
x:
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	if eR != 0 {
		at = eQ
		dt = eR
		au = cy
		n = cz
		P = cA
		u = cB
		F = br
		v = cC
		goto aA
	}
	ao = br
g:
	if l <= 0 {
		aV = p
		goto j
	}
	Fn11805(m, l4)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l4))) = ao
	aV = p
j:
	m.G0 = b + 112
	return aV
ac:
	aW = 256
	goto ad
ae:
	t = l
	goto af
ag:
	aX = c - -64
	bs = 16
	goto ah
a:
	return 0
ai:
	base.MemoryFill(m, aX, int32(0), cG)
	goto aj
y:
	if cE != 0 {
		goto aE
	}
aF:
	if ba <= 0 {
		goto z
	}
	bJ = ad
	dg = ba
aG:
	dh = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 2 <= dh {
		goto aH
	}
	if dh|df != 0 {
		goto aI
	}
	Fn11882(m, 8519594, 0)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	O = ad
	goto e
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = l1
	ad = aX
	ba = t
	df = p
	goto y
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = da
	if a9 != 0 {
		goto aK
	}
	dd = dc
aL:
	if t != 0 {
		goto aM
	}
	de = dd
aN:
	ad = db
	ba = de
	df = a9
	goto y
A:
	goto aJ
B:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if c9 != 0 {
		bt = c9
		aa = a8
		goto q
	}
	da = a8
	db = z
	a9 = T
	dc = aY
	goto A
al:
	a8 = bw
	goto B
am:
	a8 = aZ
	goto B
s:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8519709
	Fn11882(m, 8580673, c+48)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	O = z
	goto e
at:
	Fn11882(m, 8519813, 0)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	O = z
	goto e
an:
	cI = aa + 3
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = cI
	a0 = aZ
	a1 = cI
	ac = T
	a2 = bu
	U = aY
	bA = bv
	a3 = 1
	goto t
r:
	if bu != 0 {
		goto s
	}
	cN = 0
	a0 = bw
	a1 = aZ
	ac = T
	a2 = cN
	U = aY
	bA = 1
	a3 = cN
	goto t
ao:
	if 255 < uint32(ab) {
		goto n
	}
	if ab < T {
		goto aO
	}
	cK = ab
aP:
	cL = cK
	goto ap
aO:
	cK = T
	goto aP
aq:
	e1 = Fn28006(m, a1-1, c+140, 10)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+140))
	cP = bB + 1
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = cP
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	bC = bB
	ap = cP
	cQ = e3
	goto ar
u:
	cS = ap + 1
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = cS
	bD = ap
	L = cS
	goto v
as:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	switch cT - 68 {
	case 0, 1, 20, 31, 32, 33, 34, 35, 37, 42, 43, 47, 49, 52:
		c3 = L
		goto C
	default:
	case 23:
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = base.I32_extend8_s(cT)
	Fn11882(m, 9284267, c+32)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	O = z
	goto e
D:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if c8 == 0 {
		da = a7
		db = bH
		a9 = ac
		dc = bI
		goto A
	}
	bt = c8
	aa = a7
	K = c7
	z = bH
	T = ac
	bu = a2
	aY = bI
	bv = bA
	goto q
aR:
	if U < K {
		goto aS
	}
	if ac != 0 {
		goto aT
	}
	N = K + 16
aU:
	if c - -64 == z {
		goto aV
	}
	fa = Fn9491(m, z, N<<2)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	ar = fa
aW:
	if N <= K {
		a6 = N
		as = ar
		goto o
	}
	c4 = (N - K) << 2
	if c4 == 0 {
		a6 = N
		as = ar
		goto o
	}
	base.MemoryFill(m, ar+K<<2, int32(0), c4)
	a6 = N
	as = ar
o:
	c5 = as + U<<2
	fc = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = 1
	*(*int32)(unsafe.Add(a, uint32(c5))) = fc + c6
	fd = *(*int32)(unsafe.Add(a, uint32(c)+140))
	a7 = fd
	c7 = a6
	bH = as
	bI = U + c6
	goto D
k:
	Fn11882(m, 8756259, 0)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	O = z
	goto e
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = a5
	goto k
C:
	if a3 == 0 {
		goto aR
	}
	a7 = c3
	c7 = K
	bH = z
	bI = U
	goto D
aQ:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cU == 0 {
		goto k
	}
	a4 = L + 1
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = a4
	if cU == 94 {
		goto aY
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aq = a4
	cX = e4
	cY = L
aZ:
	if cX&255 != 93 {
		goto a0
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if e5 == 0 {
		goto k
	}
	cZ = aq + 1
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = cZ
	c0 = aq
	bF = cZ
a1:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if e6 != 93 {
		goto a2
	}
	bG = bF
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = bG
	c3 = bG
	goto C
aY:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if cV == 0 {
		goto k
	}
	cW = L + 2
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = cW
	aq = cW
	cX = cV
	cY = a4
	goto aZ
a0:
	c0 = cY
	bF = aq
	goto a1
a2:
	a5 = bF
a4:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if c1 == 0 {
		goto aX
	}
	c2 = a5 + 1
	if c1 != 93 {
		a5 = c2
		goto a4
	}
	bG = c2
	goto a3
aS:
	a6 = K
	as = z
	goto o
aT:
	N = ac
	goto aU
aV:
	E = Fn9493(m, N, 4, 0)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(E)+56)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(E)+48)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(E)+40)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(E))) = gY
	ar = E
	goto aW
aK:
	dd = a9
	goto aL
aM:
	de = t
	goto aN
aE:
	*(*int32)(unsafe.Add(a, uint32(cE))) = ba
	goto aF
z:
	dj = 0
	if ad != c - -64 {
		dl = dj
		dm = ad
		goto au
	}
	bK = dj
	goto w
aH:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8519648
	Fn11882(m, 8580673, c)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	O = ad
	goto e
aI:
	di = dg - 1
	if di == 0 {
		goto z
	}
	bJ = bJ + 4
	dg = di
	goto aG
E:
	aV = -2
	goto j
av:
	if 0 < l {
		goto a5
	}
	Fn11644(m, l4)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto E
a5:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	goto E
F:
	Fn11644(m, l4)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	aV = -1
	goto j
aw:
	fm = Fn11261(m)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l4))) = fm
	dn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if 0 < dn {
		goto a6
	}
a7:
	dq = -1
	goto ax
a6:
	do = dn
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	fo = *(*int32)(unsafe.Add(a, uint32(l4)))
	fp = Fn11308(m, fo, b+32)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	if fp == 0 {
		goto F
	}
	dp = do - 1
	if dp != 0 {
		do = dp
		goto a8
	}
	goto a7
ay:
	ds = 0
	goto az
G:
	if eS == 0 {
		ao = F
		goto g
	}
	if F != 0 {
		ao = F
		goto g
	}
	if l <= 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 4
	eT = -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = eT
	aV = eT
	goto j
a9:
	eS = 1
	goto G
c:
	goto a9
aC:
	bM = at + 2
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bM
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(at)+1)))
	if bc == 37 {
		goto aD
	}
	if bc == 42 {
		goto ba
	}
	dx = 0
	if 9 < uint32((bc-48)&255) {
		goto H
	}
	fr = Fn28006(m, bL, b+100, 10)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if ft != 36 {
		goto H
	}
	dy = bN + 2
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dy
	bd = dy
	bO = bN + 1
	w = dx
	d = fr + dq
I:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if uint32((dz-48)&255) <= 9 {
		goto bb
	}
	be = dz
	av = bd
	Q = 0
bc:
	dC = be & 255
	switch dC - 104 {
	case 0, 4:
		goto bd
	case 1, 2, 3:
		bP = be
		ae = av
		goto J
	default:
	}
	if dC != 76 {
		bP = be
		ae = av
		goto J
	}
bd:
	dD = av + 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dD
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	bP = fx
	ae = dD
J:
	dE = 10
	bf = 6335
	switch bP&255 - 68 {
	case 0, 32:
		ax = dE
		ay = bf
		az = w
		goto h
	case 1, 33, 34, 35:
		goto be
	default:
	case 20, 52:
		goto bf
	case 23:
		goto bg
	case 31:
		goto bh
	case 37:
		goto bi
	case 42:
		goto bj
	case 43:
		goto bk
	case 47:
		bR = Q
		bg = w
		goto K
	case 49:
		goto bl
	}
bm:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if dH != 0 {
		bh = dH
		G = Q
		af = P
		V = w
		q = u
		k = v
		goto l
	}
	goto c
aB:
	bb = n
bn:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if base.B2i32(5 <= uint32(dv-9))&base.B2i32(dv != 32) != 0 {
		cy = au
		cz = bb
		cA = P
		cB = u
		br = F
		cC = v
		goto x
	}
	bb = bb + 1
	goto bn
ba:
	dw = at + 3
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dw
	bd = dw
	bO = bM
	w = 2
	d = au
	goto I
H:
	bd = bM
	bO = bL
	w = dx
	d = au
	goto I
bb:
	fu = Fn28006(m, bd-1, b+108, 10)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dB = dA + 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dB
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	be = fw
	av = dB
	Q = fu
	goto bc
b:
	cy = e
	cz = f
	cA = g
	cB = h
	br = F + 1
	cC = i
	goto x
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	ec = 0
	j = b + 12
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ec
	eU = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = eU
	*(*int64)(unsafe.Add(a, uint32(j))) = eU
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if ed != 94 {
		goto bo
	}
	ee = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ee
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	bl = gi
	Y = ae + ee
bp:
	ef = Y + 2
	aO = Y + 1
	gj = base.B2i32(bl&255 == 93)
	if bl&255 == 93 {
		goto bq
	}
	cg = aO
br:
	if bl&255 == 93 {
		goto bs
	}
	eg = Y
bt:
	ci = cg
	ck = cg + (Y ^ -1)
	cl = eg
	cm = ec
	ch = ci
	cj = ck
	eh = cl
	aP = cm
bu:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	if ei != 45 {
		goto bv
	}
	em = aP + 1
bw:
	en = 1
	ci = ch + en
	ck = cj + en
	cl = ch
	cm = em
	ch = ci
	cj = ck
	eh = cl
	aP = cm
	goto bu
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	if b9 != 0 {
		goto bx
	}
	ca = -1
by:
	cb = 0
bz:
	d8 = cb + B
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	switch f6 {
	case 0, 9, 10, 11, 12, 13, 32:
		aK = d8
		goto bA
	default:
	}
	d9 = cb + 1
	if ca != d9 {
		cb = d9
		goto bz
	}
	aK = B + ca
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aK
	if d7&2 != 0 {
		goto bB
	}
	f8 = base.B2i32(l <= 0)
	if l <= 0 {
		goto N
	}
	if d < l2 {
		goto N
	}
	e = d
	f = B
	g = aj
	h = ak
	i = al
	goto b
l:
	dO = bh
	o = n
bC:
	bS = dO & 255
	if uint32(bS-9) < 5 {
		goto O
	}
	if bS == 32 {
		goto O
	}
	if bS == 0 {
		goto c
	}
	switch af&255 - 91 {
	case 0:
		y = o
		cd = G
		eb = V
		ce = q
		cf = k
		goto L
	default:
	case 8, 24:
		B = o
		b9 = G
		aj = af
		d7 = V
		ak = q
		al = k
		goto M
	case 11:
		goto bD
	case 14:
		goto bE
	}
	e = d
	f = o
	g = af
	h = q
	i = k
	goto b
h:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if dN == 0 {
		goto c
	}
	bh = dN
	G = Q
	af = 105
	V = az
	q = ax
	k = ay
	goto l
bi:
	ax = 0
	ay = bf
	az = w
	goto h
be:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if dM == 0 {
		goto c
	}
	bh = dM
	G = Q
	af = 102
	V = w
	q = u
	k = v
	goto l
K:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if dK == 0 {
		goto c
	}
	dL = 115
	if bg&1 == 0 {
		bh = dK
		G = bR
		af = dL
		V = bg
		q = u
		k = v
		goto l
	}
	B = n
	b9 = bR
	aj = dL
	d7 = bg
	ak = u
	al = v
	goto M
bh:
	dI = 1
	if uint32(Q) <= uint32(dI) {
		goto bF
	}
	dJ = Q
bG:
	bR = dJ
	bg = w | 1
	goto K
bg:
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if fC == 0 {
		goto c
	}
	y = n
	cd = Q
	eb = w | 1
	ce = u
	cf = v
	goto L
bl:
	ax = dE
	ay = 6336
	az = w | 4
	goto h
bf:
	ax = 16
	ay = bf
	az = w
	goto h
bk:
	ax = 8
	ay = bf
	az = w
	goto h
bj:
	if bc == 42 {
		goto bH
	}
	dF = 0
	dG = base.B2i32(l <= dF)
	if base.B2i32(dG == dF)&base.B2i32(l2 <= d) != 0 {
		goto bm
	}
	bQ = d + 1
	if dG == 0 {
		goto bI
	}
	Fn9585(m, l4, d, n-l0)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	e = bQ
	f = n
	g = P
	h = u
	i = v
	goto b
bH:
	e = d
	f = n
	g = P
	h = u
	i = v
	goto b
bI:
	aw = *(*int32)(unsafe.Add(a, uint32(l3+d<<4)))
	fy = *(*int32)(unsafe.Add(a, uint32(aw)+24))
	if fy != 0 {
		goto bJ
	}
	Fn11806(m, aw+8)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = n - l0
	e = bQ
	f = n
	g = P
	h = u
	i = v
	goto b
bJ:
	Fn9640(m, aw, n-l0)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	e = bQ
	f = n
	g = P
	h = u
	i = v
	goto b
bF:
	dJ = dI
	goto bG
bK:
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(d6))))
	eS = base.B2i32(f5 == 0)
	goto G
P:
	goto bK
O:
	d5 = o + 1
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	dO = f4
	o = d5
	goto bC
bD:
	fV = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(fV)
	dX = V | 816
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 32
	if uint32(G+-64) < 4294967233 {
		goto bL
	}
	b3 = G
bM:
	if b3 == 0 {
		goto bN
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ag = 0
	b4 = fW
	s = dX
	ah = b + 32
	ai = o
bO:
	b5 = b + 32 + ag
	b6 = b4 & 255
	if 10 <= uint32(b6-48) {
		goto bP
	}
	aH = s & -49
p:
	*(*uint8)(unsafe.Add(a, uint32(b5))) = uint8(b4)
	bk = 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b5 + bk
	dY = ag + bk
	dZ = ah + bk
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(ag+o+bk))))
	if d0 != 0 {
		goto bQ
	}
bR:
	I = aH
	J = dZ
	D = o + dY
f:
	if I&32 == 0 {
		goto bS
	}
	if I&512 != 0 {
		d6 = D
		goto P
	}
	d1 = 1
	b7 = J - d1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b7
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if fX|32 == 101 {
		b8 = b7
		X = D - d1
		goto Q
	}
	d2 = 2
	d3 = J - d2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d3
	b8 = d3
	X = D - d2
Q:
	aI = 102
	if I&2 != 0 {
		goto bT
	}
	d4 = 0
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(d4)
	cD = Fn11789(m, b+32, d4)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	fZ = base.B2i32(l <= 0)
	if l <= 0 {
		goto R
	}
	if d < l2 {
		goto R
	}
	e = d
	f = X
	g = aI
	h = q
	i = k
	goto b
bE:
	fD = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(fD)
	dP = V | 112
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 32
	if uint32(G+-64) < 4294967233 {
		goto bU
	}
	bT = G
bV:
	if bT == 0 {
		goto bW
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	W = 0
	A = dP
	bU = fE
	r = q
bX:
	bV = b + 32 + W
	switch bU&255 - 43 {
	case 0, 2:
		goto bY
	default:
	case 5:
		goto bZ
	case 6, 7, 8, 9, 10, 11, 12:
		goto b0
	case 13, 14:
		goto b1
	case 22, 23, 24, 25, 26, 27, 54, 55, 56, 57, 58, 59:
		goto b2
	case 45, 77:
		goto b3
	}
i:
	bj = bV
	aA = A
	aB = W + o
	x = r
S:
	if aA&32 != 0 {
		goto b4
	}
	b0 = bj - 1
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if fF|32 != 120 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b0
	dU = b0
	C = aB - 1
b6:
	H = 105
	if aA&2 != 0 {
		goto b7
	}
	dV = 0
	*(*uint8)(unsafe.Add(a, uint32(dU))) = uint8(dV)
	aC = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, b+32, dV, x)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	if aA&4 == 0 {
		goto T
	}
	if 0 <= aC {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	fH = Fn9116(m, b+32, 64, 8433263, b)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	fJ = base.B2i32(l <= 0)
	if l <= 0 {
		goto U
	}
	if d < l2 {
		goto U
	}
	e = d
	f = C
	g = H
	h = x
	i = k
	goto b
bU:
	bT = 63
	goto bV
bW:
	bj = b + 32
	aA = dP
	aB = o
	x = q
	goto S
b8:
	bj = b + 32 + bZ
	aA = S
	aB = bZ + o
	x = R
	goto S
d:
	*(*uint8)(unsafe.Add(a, uint32(bV))) = uint8(bU)
	bY = 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bV + bY
	bZ = W + bY
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(W+o+bY))))
	if dT != 0 {
		goto b9
	}
ca:
	goto b8
b3:
	if A&128 == 0 {
		goto i
	}
	if W != 1 {
		goto i
	}
	R = 16
	S = A & -129
	goto d
bY:
	if A&16 == 0 {
		goto i
	}
	R = r
	S = A & -17
	goto d
b2:
	if r < 11 {
		goto i
	}
	R = r
	S = A & -177
	goto d
b1:
	if r != 0 {
		goto cb
	}
	bX = 10
cc:
	if bX < 9 {
		goto i
	}
	R = bX
	S = A & -177
	goto d
b0:
	if r != 0 {
		goto cd
	}
	dS = 10
ce:
	R = dS
	S = A & -177
	goto d
bZ:
	dQ = A | 128
	if r == 16 {
		goto cf
	}
	dR = A
cg:
	if r != 0 {
		goto ch
	}
	bi = dQ
ci:
	if r != 0 {
		goto cj
	}
	bW = 8
ck:
	if bi&64 != 0 {
		R = bW
		S = bi & -113
		goto d
	}
	R = bW
	S = bi & -241
	goto d
cf:
	dR = dQ
	goto cg
ch:
	bi = dR
	goto ci
cj:
	bW = r
	goto ck
cd:
	dS = r
	goto ce
cb:
	bX = r
	goto cc
b9:
	if base.B2i32(W == bT-1) == 0 {
		W = bZ
		A = S
		bU = dT
		r = R
		goto bX
	}
	goto ca
b4:
	d6 = aB
	goto P
b5:
	dU = bj
	C = aB
	goto b6
b7:
	e = d
	f = C
	g = H
	h = x
	i = k
	goto b
T:
	fQ = base.B2i32(l <= 0)
	if l <= 0 {
		goto V
	}
	if d < l2 {
		goto V
	}
	e = d
	f = C
	g = H
	h = x
	i = k
	goto b
U:
	b1 = d + 1
	if fJ == 0 {
		goto cl
	}
	Fn9589(m, l4, d, b+32)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	e = b1
	f = C
	g = H
	h = x
	i = k
	goto b
cl:
	aD = *(*int32)(unsafe.Add(a, uint32(l3+d<<4)))
	fK = *(*int32)(unsafe.Add(a, uint32(aD)+24))
	if fK != 0 {
		goto cm
	}
	Fn11806(m, aD+8)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	aE = Fn28022(m, b+32)
	a = m.M
	aF = Fn9490(m, aE&-8+24)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aF))) = 94489280513
	dW = aF + 16
	if aE != 0 {
		goto cn
	}
co:
	fO = 0
	*(*uint8)(unsafe.Add(a, uint32(aE+dW))) = uint8(fO)
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aF
	e = b1
	f = C
	g = H
	h = x
	i = k
	goto b
cm:
	Fn9644(m, aD, b+32)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	e = b1
	f = C
	g = H
	h = x
	i = k
	goto b
cn:
	base.MemoryCopy(m, dW, b+32, aE)
	goto co
V:
	b2 = d + 1
	if fQ == 0 {
		goto cp
	}
	Fn9585(m, l4, d, aC)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	e = b2
	f = C
	g = H
	h = x
	i = k
	goto b
cp:
	aG = *(*int32)(unsafe.Add(a, uint32(l3+d<<4)))
	fR = *(*int32)(unsafe.Add(a, uint32(aG)+24))
	if fR != 0 {
		goto cq
	}
	Fn11806(m, aG+8)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = aC
	e = b2
	f = C
	g = H
	h = x
	i = k
	goto b
cq:
	Fn9640(m, aG, aC)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	e = b2
	f = C
	g = H
	h = x
	i = k
	goto b
bL:
	b3 = 63
	goto bM
bN:
	I = dX
	J = b + 32
	D = o
	goto f
cr:
	I = s
	J = b5
	D = ag + o
	goto f
W:
	if s&544 != 512 {
		goto cr
	}
	aH = s&-817 | 48
	goto p
cs:
	if b6 != 101 {
		I = s
		J = ah
		D = ai
		goto f
	}
	goto W
ct:
	if s&256 == 0 {
		I = s
		J = ah
		D = ai
		goto f
	}
	aH = s & -273
	goto p
cu:
	if s&16 == 0 {
		I = s
		J = ah
		D = ai
		goto f
	}
	aH = s & -17
	goto p
bP:
	switch b6 - 43 {
	case 0, 2:
		goto cu
	case 1, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		I = s
		J = ah
		D = ai
		goto f
	case 3:
		goto ct
	case 26:
		goto W
	default:
		goto cs
	}
bQ:
	if ag != b3-1 {
		ag = dY
		b4 = d0
		s = aH
		ah = dZ
		ai = ai + 1
		goto bO
	}
	goto bR
bS:
	b8 = J
	X = D
	goto Q
bT:
	e = d
	f = X
	g = aI
	h = q
	i = k
	goto b
R:
	if fZ == 0 {
		goto cv
	}
	Fn9588(m, l4, d, cD)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	e = d + 1
	f = X
	g = aI
	h = q
	i = k
	goto b
cv:
	aJ = *(*int32)(unsafe.Add(a, uint32(l3+d<<4)))
	f0 = *(*int32)(unsafe.Add(a, uint32(aJ)+24))
	if f0 != 0 {
		goto cw
	}
	Fn11806(m, aJ+8)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = 5
	*(*float64)(unsafe.Add(a, uint32(aJ)+8)) = cD
	e = d + 1
	f = X
	g = aI
	h = q
	i = k
	goto b
cw:
	Fn9641(m, aJ, cD)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	e = d + 1
	f = X
	g = aI
	h = q
	i = k
	goto b
bx:
	ca = b9
	goto by
bB:
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e = d
	f = f7
	g = aj
	h = ak
	i = al
	goto b
N:
	cc = d + 1
	if f8 == 0 {
		goto cx
	}
	Fn9590(m, l4, d, B, aK-B)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e = cc
	f = gh
	g = aj
	h = ak
	i = al
	goto b
cx:
	aL = *(*int32)(unsafe.Add(a, uint32(l3+d<<4)))
	f9 = *(*int32)(unsafe.Add(a, uint32(aL)+24))
	if f9 != 0 {
		goto cy
	}
	Fn11806(m, aL+8)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	aM = aK - B
	aN = Fn9490(m, aM&-8+24)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aN))) = 94489280513
	ea = aN + 16
	if aM != 0 {
		goto cz
	}
cA:
	ge = 0
	*(*uint8)(unsafe.Add(a, uint32(aM+ea))) = uint8(ge)
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = aN
	gf = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e = cc
	f = gf
	g = aj
	h = ak
	i = al
	goto b
cy:
	Fn9645(m, aL, B, aK-B)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	gb = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e = cc
	f = gb
	g = aj
	h = ak
	i = al
	goto b
cz:
	base.MemoryCopy(m, ea, B, aM)
	goto cA
bo:
	bl = ed
	Y = ae
	goto bp
bq:
	cg = ef
	goto br
bs:
	eg = aO
	goto bt
X:
	if co&255 != 93 {
		goto cB
	}
	ez = cn
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ez
	if cd != 0 {
		goto cD
	}
	ct = -1
cE:
	gy = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	gA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aR = y
	eC = ct
cF:
	bo = int32(*(*int8)(unsafe.Add(a, uint32(aR))))
	if bo == 0 {
		Z = aR
		goto Y
	}
	if 0 < eB {
		goto cG
	}
cH:
	if 0 < eA {
		goto cI
	}
cJ:
	cv = 0
	cw = 1
Z:
	if gy != 0 {
		goto cK
	}
	eJ = cv
cL:
	if eJ == 0 {
		Z = aR
		goto Y
	}
	eK = 1
	eL = eC - eK
	if eL != 0 {
		aR = aR + eK
		eC = eL
		goto cF
	}
	Z = y + ct
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	eM = b + 12
	gE = *(*int32)(unsafe.Add(a, uint32(eM)+8))
	Fn9443(m, gE)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+16))
	if eN != 0 {
		goto cM
	}
cN:
	if y == Z {
		ao = F
		goto g
	}
	if eb&2 != 0 {
		goto cO
	}
	gH = base.B2i32(l <= 0)
	if l <= 0 {
		goto aa
	}
	if d < l2 {
		goto aa
	}
	e = d
	f = y
	g = 91
	h = ce
	i = cf
	goto b
cP:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 1
	gp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*uint8)(unsafe.Add(a, uint32(gp))) = uint8(aQ)
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	eo = aO
	cn = ef
	co = gq
	goto X
ab:
	goto cP
bv:
	if ei != 93 {
		em = aP
		goto bw
	}
	gk = Fn9493(m, 1, cj, 0)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = gk
	ej = 0
	if ej < aP {
		goto cQ
	}
	ek = ej
cR:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = el
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ek
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = el
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aQ == 93 {
		goto ab
	}
	if aQ == 45 {
		goto ab
	}
	eo = Y
	cn = aO
	co = aQ
	goto X
cQ:
	gm = Fn9493(m, 2, aP, 0)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	ek = gm
	goto cR
cB:
	ep = eo
	bm = co
	am = aQ
	an = cn
cS:
	bn = int32(*(*int8)(unsafe.Add(a, uint32(an))))
	if bn == 45 {
		goto cT
	}
	if bm&255 == 45 {
		goto cU
	}
	ew = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ew + 1
	gw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*uint8)(unsafe.Add(a, uint32(ew+gw))) = uint8(bm)
cV:
	cq = an
cW:
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	cr = cq
	ex = am
	cs = gx
cX:
	ey = cr + 1
	if cs&255 != 93 {
		ep = cr
		bm = cs
		am = ex
		an = ey
		goto cS
	}
	ez = ey
	goto cC
cT:
	cr = an
	ex = bm
	cs = 45
	goto cX
cU:
	if bn == 93 {
		goto cY
	}
	gu = *(*int32)(unsafe.Add(a, uint32(j)+16))
	et = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cp = gu + et<<1
	if base.I32_extend8_s(am) < bn {
		goto cZ
	}
	*(*uint8)(unsafe.Add(a, uint32(cp))) = uint8(bn)
	eu = am
c0:
	*(*uint8)(unsafe.Add(a, uint32(cp)+1)) = uint8(eu)
	ev = 1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = et + ev
	cq = an + ev
	goto cW
cY:
	eq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	er = 1
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = eq + er
	gr = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*uint8)(unsafe.Add(a, uint32(eq+gr))) = uint8(am)
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	es = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = es + er
	gt = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*uint8)(unsafe.Add(a, uint32(es+gt))) = uint8(gs)
	goto cV
cZ:
	*(*uint8)(unsafe.Add(a, uint32(cp))) = uint8(am)
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	eu = gv
	goto c0
cD:
	ct = cd
	goto cE
cG:
	cu = gA
	eD = eB
c1:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	if gB == bo&255 {
		goto c2
	}
	eE = 1
	eF = eD - eE
	if eF != 0 {
		cu = cu + eE
		eD = eF
		goto c1
	}
	goto cH
c2:
	cv = 1
	cw = 0
	goto Z
cI:
	bp = gz
	eG = eA
c3:
	gC = int32(*(*int8)(unsafe.Add(a, uint32(bp))))
	if bo < gC {
		goto c4
	}
	eH = 1
	gD = int32(*(*int8)(unsafe.Add(a, uint32(bp+eH))))
	if !(gD < bo) {
		cv = eH
		cw = 0
		goto Z
	}
c4:
	eI = eG - 1
	if eI != 0 {
		bp = bp + 2
		eG = eI
		goto c3
	}
	goto cJ
cK:
	eJ = cw
	goto cL
cM:
	Fn9443(m, eN)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	goto cN
m:
	gO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e = bq
	f = gO
	g = 91
	h = ce
	i = cf
	goto b
cO:
	bq = d
	goto m
aa:
	cx = d + 1
	if gH == 0 {
		goto c5
	}
	Fn9590(m, l4, d, y, Z-y)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	bq = cx
	goto m
c5:
	aS = *(*int32)(unsafe.Add(a, uint32(l3+d<<4)))
	gI = *(*int32)(unsafe.Add(a, uint32(aS)+24))
	if gI != 0 {
		goto c6
	}
	Fn11806(m, aS+8)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	aT = Z - y
	aU = Fn9490(m, aT&-8+24)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aU))) = 94489280513
	eO = aU + 16
	if aT != 0 {
		goto c7
	}
c8:
	gM = 0
	*(*uint8)(unsafe.Add(a, uint32(aT+eO))) = uint8(gM)
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aU
	bq = cx
	goto m
c6:
	Fn9645(m, aS, y, Z-y)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	bq = cx
	goto m
c7:
	base.MemoryCopy(m, eO, y, aT)
	goto c8
}
func Fn7976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var i, F, cS, gC, gD, n, a0, cT, a1, cU, gE, a2, cV, gF, gG, cW int32
	var gH, cX, ap, cY, d, cZ, a3, aq, f, S, o, gI, ar, a4, T, a5 int32
	var a6, q, a7, c0, a8, c1, gJ, a9, gK, gL, c2, gM, c3, as, c4, c5 int32
	var c6, at, c7, gN, gO, gP, c8, gQ, c9, da, db, gR, gS, U, gT, gU int32
	var gV, dc, gW, dd, de, V, gX, gY, df, gZ, dg, g0, g1, x, y, z int32
	var b, r, g, ba, au, g2, dh, di, bb, bc, bd, A, g3, s, W, be int32
	var g4, dj, dk, av, bf, dl, bg, g5, bh, g6, g7, dm, g8, bi, dn, do int32
	var dp, dq, g9, dr, bj, ha, ds, dt, bk, bl, bm, hb, du, bn, dv, hc int32
	var hd, dw, he, hf, dx, dy, dz, dA, dB, hg, dC, bo, dD, hh, dE, dF int32
	var aw, bp, dG, dH, bq, dI, hi, br, hj, hk, dJ, hl, hm, dK, dL, dM int32
	var dN, hn, B, ho, hp, dO, bs, dP, bt, hq, bu, hr, hs, dQ, ht, dR int32
	var X, dS, bv, dT, bw, dU, bx, dV, dW, by, dX, dY, dZ, hu, d0, d1 int32
	var hv, bz, hw, d2, d3, bA, G, bB, H, bC, hx, hy, bD, d4, d5, d6 int32
	var ax, ay, hz, hA, hB, hC, hD, d7, az, d8, d9, Y, bE, h, Z, c int32
	var aa, I, hE, ab, t, ea, hF, hG, eb, bF, bG, ec, bH, hH, bI, hI int32
	var hJ, ed, hK, ee, ef, eg, hL, eh, hM, bJ, aA, bK, ei, bL, hN, bM int32
	var hO, hP, ej, hQ, ek, el, em, hR, en, l, aB, bN, eo, bO, hS, bP int32
	var hT, hU, ep, hV, eq, er, es, hW, hX, hY, bQ, hZ, et, eu, bR, J int32
	var bS, K, bT, h0, h1, bU, ev, ew, ex, aC, aD, h2, h3, h4, ey, ez int32
	var bV, eA, eB, eC, u, h5, bW, aE, eD, eE, eF, bX, bY, eG, h6, eH int32
	var h7, eI, bZ, eJ, b0, eK, h8, eL, eM, eN, eO, b1, b2, eP, h9, eQ int32
	var ia, eR, b3, eS, b4, ib, eT, eU, ic, id, ie, C, eV, ig, ih, b5 int32
	var b6, ii, eW, b7, eX, aF, aG, ij, eY, ik, il, eZ, b8, e0, b9, ac int32
	var im, in, ca, io, e1, e2, ad, v, ip, ae, e3, e4, e5, iq, aH, ir int32
	var cb, e6, cc, af, ag, cd, is, it, e7, e8, e9, aI, aJ, iu, iv, iw int32
	var ix, D, fa, iy, iz, ce, cf, iA, fb, cg, fc, aK, aL, iB, fd, iC int32
	var iD, fe, ch, ff, ci, cj, iE, iF, ck, ah, cl, fg, cm, iG, cn, iH int32
	var iI, fh, iJ, fi, fj, fk, iK, fl, fm, fn, aM, fo, fp, aN, fq, aO int32
	var ai, iL, fr, fs, co, ft, cp, aP, cq, fu, cr, fv, iM, cs, iN, iO int32
	var fw, iP, fx, fy, fz, iQ, aj, iR, iS, fA, iT, fB, fC, fD, fE, L int32
	var ct, fF, iU, iV, N, cu, fG, iW, O, cv, fH, aQ, aR, cw, fI, cx int32
	var fJ, iX, cy, iY, iZ, fK, i0, fL, fM, fN, i1, i2, j, k, aS, fO int32
	var fP, fQ, fR, aT, cz, fS, fT, cA, fU, i3, cB, i4, i5, fV, i6, i7 int32
	var fW, fX, fY, fZ, i8, w, f0, E, i9, ja, f1, jb, cC, f2, cD, jc int32
	var cE, f3, jd, je, f4, jf, f5, P, f6, cF, f7, jg, f8, f9, cG, Q int32
	var cH, R, cI, jh, ji, cJ, ga, gb, gc, aU, aV, jj, jk, jl, gd, ge int32
	var e, gf, ak, jm, gg, gh, cK, p, cL, jn, cM, jo, jp, gi, aW, gj int32
	var jq, aX, gk, aY, gl, cN, gm, jr, cO, js, jt, gn, ju, gp, gq, gr int32
	var gs, jv, al, jw, jx, jy, gt, jz, aZ, gu, cP, am, jA, jB, gv, jC int32
	var gw, cQ, an, jD, jE, gx, jF, gy, jG, gz, cR, jH, jI, jJ, ao, jK int32
	var jL, gA, jM, gB int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gF, gK, gO, g6, hc, hj, hr, hI, hO, hT, id, ig, iy, iH, iN, iY
	_, _, _, _ = i4, jd, jo, js
	i = 0
	F = l5 & 1
	if F != 0 {
		goto P
	}
	cS = 960
Q:
	gC = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[6])))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+12))
	if gD != 0 {
		goto R
	}
	if F != 0 {
		goto S
	}
	ar = 936
T:
	a4 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[6])))
	if a4 == 0 {
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	if T == 0 {
		goto s
	}
	a5 = l5 & 1
	if a5 != 0 {
		goto U
	}
	a6 = 25554872
V:
	if a5 != 0 {
		goto W
	}
	q = 944
X:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[6])))
	if a7 != 0 {
		goto Y
	}
	a9 = T
Z:
	gK = Fn11745(m, a6, a9, 0)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[6])))
	gM = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	c3 = c2
	as = a9
	c4 = gM
aa:
	if T != 0 {
		goto ab
	}
ac:
	c6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(c6)+12)) = as
	at = l1 + as
	if l5&1 != 0 {
		goto ad
	}
	c7 = 948
ae:
	gN = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[6])))
	if uint32(gN) <= uint32(at) {
		goto af
	}
	c9 = c6
	da = as
ag:
	if l1 != 0 {
		goto ah
	}
ai:
	db = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(db)+12)) = at
	gR = Fn9500(m, db+16, at)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = gR
	U = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[6])))
	gT = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = gT + l1
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if gU&64 != 0 {
		goto t
	}
	gV = *(*int32)(unsafe.Add(a, uint32(U)))
	dc = gV - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = dc
	if dc != 0 {
		goto t
	}
	Fn9443(m, U)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
t:
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[6]))) = 0
	dd = l5 & 1
	if dd != 0 {
		goto aj
	}
	de = 25554868
ak:
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	V = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[6])))
	if V != 0 {
		goto al
	}
am:
	if dd != 0 {
		goto an
	}
	dg = 25554876
ao:
	*(*int32)(unsafe.Add(a, uint32(dg))) = 0
	return
e:
	b = aq
	r = z
	g = x
	ba = y
f:
	switch r {
	case 0:
		goto ap
	case 1:
		goto aq
	case 2:
		goto ar
	case 3:
		goto as
	case 4:
		goto at
	case 5:
		goto au
	default:
	}
	if f-b < 2 {
		goto av
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if fl == 61 {
		aN = b
		goto j
	}
	if fl != 32 {
		w = b
		goto d
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if fm == 61 {
		goto aw
	}
	if fm != 32 {
		w = b
		goto d
	}
	fn = b + 2
	if uint32(f) <= uint32(fn) {
		goto ax
	}
	aM = fn
ay:
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if fo != 32 {
		goto az
	}
	fp = aM + 1
	if uint32(fp) < uint32(f) {
		aM = fp
		goto ay
	}
	e = b
b:
	gf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[6])))
	if uint32(e) <= uint32(f) {
		goto aA
	}
	ak = 0
aB:
	if ak != 0 {
		goto aC
	}
	gg = gf
aD:
	*(*int32)(unsafe.Add(a, uint32(gg)+12)) = ak
	gh = l5 & 1
	if gh != 0 {
		goto aE
	}
	cK = 25554872
aF:
	if gh != 0 {
		goto aG
	}
	p = 944
aH:
	cL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6])))
	if cL != 0 {
		goto aI
	}
	cM = 0
	jo = Fn11745(m, cK, cM, cM)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	gi = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(gi)+12)) = 0
	aW = cM
	gj = gi
aJ:
	jq = 0
	*(*uint8)(unsafe.Add(a, uint32(aW+gj)+16)) = uint8(jq)
	aX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6])))
	if l4&12 != 0 {
		goto aK
	}
	gz = aW
	cR = aX
aL:
	jH = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	jI = Fn9500(m, cR+16, jH)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6])))
	if ao != 0 {
		goto aM
	}
aN:
	if l5&1 != 0 {
		goto aO
	}
	gB = 25554876
aP:
	*(*int32)(unsafe.Add(a, uint32(gB))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = jI
	*(*int32)(unsafe.Add(a, uint32(l3))) = gz
	return
aQ:
	x = i
	y = i
	z = 6
	goto e
aR:
	x = i
	y = i
	z = 5
	goto e
aS:
	x = i
	y = i
	z = 4
	goto e
aT:
	x = i
	y = i
	z = 3
	goto e
aU:
	x = i
	y = i
	z = 2
	goto e
aV:
	x = i
	y = i
	z = 1
	goto e
P:
	cS = 824
	goto Q
R:
	if F != 0 {
		goto aW
	}
	n = 936
aX:
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[6])))
	if a0 != 0 {
		goto aY
	}
	a2 = l1
aZ:
	if F != 0 {
		goto a0
	}
	cV = 25554864
a1:
	gF = Fn11745(m, cV, a2, 0)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[6])))
	gH = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	cX = cW
	ap = a2
	cY = gH
a2:
	if l1 != 0 {
		goto a3
	}
a4:
	if F != 0 {
		goto a5
	}
	d = 25554840
a6:
	if F != 0 {
		goto a7
	}
	cZ = 912
a8:
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = ap
	aq = a3 + 16
	f = aq + ap
	S = l5 & 1
	if S != 0 {
		goto a9
	}
	o = 976
ba:
	gI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6])))
	switch gI {
	case 0:
		goto aU
	case 1:
		goto aT
	case 2:
		goto aS
	case 3:
		goto aR
	case 4:
		goto aQ
	case 5:
		goto bb
	default:
		goto aV
	}
aW:
	n = 800
	goto aX
aY:
	cT = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	a1 = cT + l1
	if l5&1 != 0 {
		goto bc
	}
	cU = 940
bd:
	gE = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[6])))
	if uint32(a1) < uint32(gE) {
		cX = a0
		ap = a1
		cY = cT
		goto a2
	}
	a2 = a1
	goto aZ
bc:
	cU = 804
	goto bd
a0:
	cV = 25554728
	goto a1
a:
	return
a3:
	base.MemoryCopy(m, cX+cY+16, l0, l1)
	goto a4
a5:
	d = 25554704
	goto a6
a7:
	cZ = 776
	goto a8
bb:
	x = aq
	y = aq
	z = 0
	goto e
a9:
	o = 840
	goto ba
s:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	g0 = Fn9500(m, l0, l1)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g0
	return
S:
	ar = 800
	goto T
U:
	a6 = 25554736
	goto V
W:
	q = 808
	goto X
Y:
	c0 = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	a8 = c0 + T
	if a5 != 0 {
		goto be
	}
	c1 = 948
bf:
	gJ = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[6])))
	if uint32(a8) < uint32(gJ) {
		c3 = a7
		as = a8
		c4 = c0
		goto aa
	}
	a9 = a8
	goto Z
be:
	c1 = 812
	goto bf
ab:
	c5 = 16
	base.MemoryCopy(m, c3+c4+c5, a4+c5, T)
	goto ac
ad:
	c7 = 812
	goto ae
af:
	gO = Fn11745(m, a6, at, 0)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[6])))
	gQ = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	c9 = c8
	da = gQ
	goto ag
ah:
	base.MemoryCopy(m, c9+da+16, l0, l1)
	goto ai
aj:
	de = 25554732
	goto ak
al:
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if gX&64 != 0 {
		goto u
	}
	gY = *(*int32)(unsafe.Add(a, uint32(V)))
	df = gY - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = df
	if df != 0 {
		goto u
	}
	Fn9443(m, V)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
u:
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[6]))) = 0
	goto am
an:
	dg = 25554740
	goto ao
bg:
	E = fO
bh:
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ja = int32(*(*int8)(unsafe.Add(a, uint32(i9)+uint32(_consts[7]))))
	if 0 <= ja {
		goto bi
	}
	f1 = E + 1
	if uint32(f1) < uint32(f) {
		E = f1
		goto bh
	}
	e = b
	goto b
v:
	b = f0
	r = 4
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6]))) = 2
	f0 = w
	goto v
au:
	if uint32(f) <= uint32(b) {
		goto bj
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(aS) < 65 {
		goto w
	}
	if 91 <= uint32(aS) {
		goto bk
	}
bl:
	fO = b + 1
	if uint32(fO) < uint32(f) {
		goto bg
	}
	e = b
	goto b
c:
	b = j
	r = 1
	g = k
	goto f
bm:
	r = 0
	g = aO
	ba = ai
	goto f
bn:
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	Fn7978(m, d, g, N, 1, 39)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	w = N
	goto d
g:
	cv = l5 & 1
	if cv != 0 {
		goto bp
	}
	fH = 25554872
bq:
	aQ = O - ba
	if cv != 0 {
		goto br
	}
	aR = 944
bs:
	cw = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[6])))
	if cw != 0 {
		goto bt
	}
	cy = aQ
bu:
	iY = Fn11745(m, fH, cy, 0)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[6])))
	i0 = *(*int32)(unsafe.Add(a, uint32(fK)+12))
	fL = cy
	fM = fK
	fN = i0
bv:
	if aQ != 0 {
		goto bw
	}
bx:
	i1 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(i1)+12)) = fL
	w = O
	goto d
by:
	N = g + 2
	cu = fE
bz:
	fG = cu & 255
	if fG == 39 {
		goto x
	}
	if fG == 62 {
		goto x
	}
	if uint32(f) <= uint32(N) {
		e = g
		goto b
	}
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	N = N + 1
	cu = iW
	goto bz
bA:
	L = g + 2
	ct = fC
bB:
	fF = ct & 255
	if fF == 34 {
		goto y
	}
	if fF == 62 {
		goto y
	}
	if uint32(f) <= uint32(L) {
		e = g
		goto b
	}
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	L = L + 1
	ct = iU
	goto bB
bC:
	fD = g + 1
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if fE == 62 {
		O = fD
		goto g
	}
	goto by
bD:
	fB = g + 1
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if fC == 62 {
		O = fB
		goto g
	}
	goto bA
bE:
	aj = dh
bF:
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(iR)+uint32(_consts[8]))))
	if iS&32 != 0 {
		goto bG
	}
	Fn7978(m, d, g, aj, 0, 32)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	w = aj
	goto d
bH:
	if 33 <= uint32(au) {
		goto bI
	}
bJ:
	O = g + 1
	goto g
at:
	if f-b < 2 {
		goto bK
	}
	if S != 0 {
		goto bL
	}
	Y = 25554872
bM:
	if S != 0 {
		goto bN
	}
	bE = 952
bO:
	if S != 0 {
		goto bP
	}
	h = 944
bQ:
	if S != 0 {
		goto bR
	}
	Z = 948
bS:
	c = b
	aa = b
bT:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	hE = int32(*(*int8)(unsafe.Add(a, uint32(I)+uint32(_consts[9]))))
	if hE < 0 {
		goto bU
	}
	if uint32(I) <= 62 {
		goto bV
	}
	if uint32(I) <= 90 {
		goto bW
	}
	if 26 <= uint32((I-97)&255) {
		goto k
	}
bX:
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6]))) = 3
	b = c
	r = 5
	g = c
	goto f
z:
	b = d9
	r = 2
	goto f
as:
	if uint32(f) <= uint32(b) {
		goto bY
	}
	dC = 1
	bo = b + dC
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	hh = int32(*(*int8)(unsafe.Add(a, uint32(dD)+uint32(_consts[10]))))
	if hh < 0 {
		goto bZ
	}
	dE = l5 & 1
	if dE != 0 {
		goto b0
	}
	dF = 25554872
b1:
	if dE != 0 {
		goto b2
	}
	aw = 944
b3:
	bp = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[6])))
	if bp != 0 {
		goto b4
	}
	br = dC
b5:
	hj = Fn11745(m, dF, br, 0)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[6])))
	hl = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	dK = br
	dL = dJ
	dM = hl
	dN = hm
b6:
	*(*uint8)(unsafe.Add(a, uint32(dL+dM)+16)) = uint8(dN)
	hn = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(hn)+12)) = dK
	az = bo
	d8 = 9
b7:
	switch d8 - 4 {
	case 0, 2, 3, 4:
		goto bn
	case 1:
		f0 = az
		goto v
	case 5:
		j = az
		k = g
		goto c
	default:
		d9 = az
		goto z
	}
ar:
	if uint32(f) <= uint32(b) {
		goto b8
	}
	di = 1
	bb = l5 & di
	if bb != 0 {
		goto b9
	}
	bc = 25554872
ca:
	if bb != 0 {
		goto cb
	}
	bd = 948
cc:
	if bb != 0 {
		goto cd
	}
	A = 944
ce:
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if g3 != 60 {
		goto cf
	}
	dr = b + 1
	bj = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[6])))
	if bj == 0 {
		du = b
		bn = di
		dv = dr
		goto cg
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	ds = b
	dt = bj
	bk = ha
	bl = dr
ch:
	bm = bk + 1
	hb = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[6])))
	if uint32(bm) < uint32(hb) {
		dx = dt
		dy = bm
		dz = bk
		dA = bl
		dB = 60
		goto ci
	}
	du = ds
	bn = bm
	dv = bl
cg:
	hc = Fn11745(m, bc, bn, 0)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[6])))
	he = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	dx = dw
	dy = bn
	dz = he
	dA = dv
	dB = hf
ci:
	*(*uint8)(unsafe.Add(a, uint32(dx+dz)+16)) = uint8(dB)
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6]))) = 1
	hg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(hg)+12)) = dy
	b = dA
	r = 3
	goto f
aq:
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6]))) = 0
	d9 = b
	goto z
ap:
	if f-ba < 2 {
		e = g
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[8]))))
	if g2&32 == 0 {
		goto bH
	}
	dh = g + 1
	if uint32(f) <= uint32(dh) {
		e = g
		goto b
	}
	goto bE
b8:
	e = b
	goto b
b9:
	bc = 25554736
	goto ca
cb:
	bd = 812
	goto cc
cd:
	A = 808
	goto ce
cf:
	s = b
cj:
	if uint32(f) <= uint32(s+1) {
		goto ck
	}
	W = 0
cl:
	be = s + W
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(be+1))))
	if g4 == 60 {
		goto cm
	}
	dj = 1
	dk = W + dj
	if uint32(s+dk+dj) < uint32(f) {
		W = dk
		goto cl
	}
	e = s
	goto b
cn:
	ds = be + 1
	dt = dq
	bk = bi
	bl = be + 2
	goto ch
ck:
	e = s
	goto b
cm:
	av = W + 1
	bf = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[6])))
	if bf != 0 {
		goto co
	}
	bh = av
cp:
	g6 = Fn11745(m, bc, bh, 0)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[6])))
	g8 = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	bi = bh
	dn = dm
	do = g8
cq:
	dp = s + av
	if av != 0 {
		goto cr
	}
cs:
	dq = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(dq)+12)) = bi
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	if g9 != 60 {
		s = dp
		goto cj
	}
	goto cn
co:
	dl = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	bg = dl + W + 1
	g5 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[6])))
	if uint32(bg) < uint32(g5) {
		bi = bg
		dn = bf
		do = dl
		goto cq
	}
	bh = bg
	goto cp
cr:
	base.MemoryCopy(m, dn+do+16, s, av)
	goto cs
bY:
	e = b
	goto b
ct:
	B = bo
cu:
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	hp = int32(*(*int8)(unsafe.Add(a, uint32(ho)+uint32(_consts[10]))))
	if 0 <= hp {
		goto cv
	}
	dO = B + 1
	if uint32(dO) < uint32(f) {
		B = dO
		goto cu
	}
	e = b
	goto b
bZ:
	if uint32(bo) < uint32(f) {
		goto ct
	}
	e = b
	goto b
b0:
	dF = 25554736
	goto b1
b2:
	aw = 808
	goto b3
b4:
	dG = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	dH = 1
	bq = dG + dH
	if l5&dH != 0 {
		goto cw
	}
	dI = 948
cx:
	hi = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[6])))
	if uint32(bq) < uint32(hi) {
		dK = bq
		dL = bp
		dM = dG
		dN = dD
		goto b6
	}
	br = bq
	goto b5
cw:
	dI = 812
	goto cx
cv:
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if bs == 0 {
		goto cy
	}
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = dP
	bt = B - b
	hq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(bt) < uint32(hq) {
		dR = bs
		X = bt
		dS = dP
		goto cz
	}
	bu = bt
cA:
	hr = Fn11745(m, d, bu, 0)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(d)))
	ht = *(*int32)(unsafe.Add(a, uint32(dQ)+12))
	dR = dQ
	X = bu
	dS = ht
cz:
	if X != 0 {
		goto cB
	}
cC:
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = X
	if X == 0 {
		goto cD
	}
	dT = bv
	bw = 0
cE:
	dU = dT + bw + 16
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	if uint32(bx-65) < 26 {
		goto cF
	}
	dV = bx
cG:
	*(*uint8)(unsafe.Add(a, uint32(dU))) = uint8(dV)
	dW = bw + 1
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	dX = *(*int32)(unsafe.Add(a, uint32(by)+12))
	if uint32(dW) < uint32(dX) {
		dT = by
		bw = dW
		goto cE
	}
	dY = dX
	dZ = by
cH:
	hu = *(*int32)(unsafe.Add(a, uint32(d)+88))
	d0 = Fn11258(m, hu, dZ+16, dY)
	a = m.M
	if d0 == 0 {
		goto cI
	}
	hv = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = hv
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	hw = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	if hw != 4 {
		goto A
	}
	d2 = 8694636
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(bz+16))))
	if d3 != 0 {
		goto cJ
	}
	d6 = d2
cK:
	ax = d6
	ay = 0
l:
	hz = Fn27873(m, ay)
	a = m.M
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	hB = Fn27873(m, hA)
	a = m.M
	if hz-hB != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 1
cL:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 2
cM:
	Fn7977(m, d, b, B)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	hD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6])))
	if hD != 0 {
		goto cN
	}
	d7 = 3
cO:
	az = B
	d8 = d7
	goto b7
cy:
	bu = B - b
	goto cA
cB:
	base.MemoryCopy(m, dR+dS+16, b, X)
	goto cC
cD:
	dY = 0
	dZ = bv
	goto cH
cF:
	dV = bx | 32
	goto cG
cI:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = d1
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = d1
	goto cM
A:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 0
	goto cL
cJ:
	bA = bz + 17
	G = d2
	bB = 3
	H = d3
cP:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bC == 0 {
		ax = G
		ay = H
		goto l
	}
	if bB == 0 {
		ax = G
		ay = H
		goto l
	}
	if H != bC {
		goto cQ
	}
cR:
	bD = 1
	d4 = G + bD
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if d5 != 0 {
		bA = bA + bD
		G = d4
		bB = bB - bD
		H = d5
		goto cP
	}
	d6 = d4
	goto cK
cQ:
	hx = Fn27873(m, H)
	a = m.M
	hy = Fn27873(m, bC)
	a = m.M
	if hx != hy {
		ax = G
		ay = H
		goto l
	}
	goto cR
cN:
	d7 = 5
	goto cO
bK:
	e = b
	goto b
bL:
	Y = 25554736
	goto bM
bN:
	bE = 816
	goto bO
bP:
	h = 808
	goto bQ
bR:
	Z = 812
	goto bS
B:
	l = en + 1
	aB = l - aa
	bN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	if bN != 0 {
		goto cS
	}
	bP = aB
cT:
	hT = Fn11745(m, Y, bP, 0)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	hV = *(*int32)(unsafe.Add(a, uint32(ep)+12))
	eq = bP
	er = ep
	es = hV
cU:
	if aB != 0 {
		goto cV
	}
cW:
	hW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(hW)+12)) = eq
	hX = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[6])))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+12))
	if hY == 0 {
		j = l
		k = c
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[6])))
	hZ = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	if hZ != 4 {
		j = l
		k = c
		goto c
	}
	et = 8694636
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+16))))
	if eu != 0 {
		goto cX
	}
	ex = et
cY:
	aC = ex
	aD = 0
m:
	h2 = Fn27873(m, aD)
	a = m.M
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	h4 = Fn27873(m, h3)
	a = m.M
	if h2-h4 != 0 {
		j = l
		k = c
		goto c
	}
	ey = l5 & 1
	if ey != 0 {
		goto cZ
	}
	ez = 25554912
c0:
	bV = *(*int32)(unsafe.Add(a, uint32(ez)))
	if bV == 0 {
		goto i
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	if eA == 0 {
		goto i
	}
	if ey != 0 {
		goto c1
	}
	eB = 25554908
c2:
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	u = Fn7987(m, bV+16, eA)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	if u == 0 {
		j = l
		k = c
		goto c
	}
	if eC != 0 {
		goto c3
	}
	bW = 25554932
c4:
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if aE == 0 {
		goto n
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if eD == 4 {
		goto c5
	}
	eL = aE
	eM = eD
c6:
	if eM == 5 {
		goto c7
	}
c8:
	Fn7985(m, u)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	j = l
	k = c
	goto c
C:
	aA = bJ - aa
	bK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	if bK != 0 {
		goto c9
	}
	bM = aA
da:
	hO = Fn11745(m, Y, bM, 0)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	hQ = *(*int32)(unsafe.Add(a, uint32(ej)+12))
	ek = bM
	el = ej
	em = hQ
db:
	if aA != 0 {
		goto dc
	}
dd:
	hR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(hR)+12)) = ek
	j = bJ
	k = c
	goto c
de:
	eh = c + 1
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if hM == 62 {
		en = eh
		goto B
	}
	bJ = eh
	goto C
df:
	e = t + c + 1
	goto b
dg:
	t = 0
dh:
	ea = t + ab
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(ea))))
	hG = int32(*(*int8)(unsafe.Add(a, uint32(hF)+uint32(_consts[9]))))
	if hG < 0 {
		goto di
	}
	bF = ab - aa + t
	bG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	if bG != 0 {
		goto dj
	}
	bI = bF
dk:
	hI = Fn11745(m, Y, bI, 0)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	hK = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	ee = hK
	ef = bI
	eg = ed
dl:
	if bF != 0 {
		goto dm
	}
dn:
	hL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(hL)+12)) = ef
	if 1 < ap+a3+15-c-t {
		c = ea
		aa = t + ab
		goto bT
	}
	goto df
bU:
	ab = c + 1
	if uint32(f) <= uint32(ab) {
		e = c
		goto b
	}
	goto dg
k:
	bJ = c + 1
	goto C
bV:
	switch I - 47 {
	case 0:
		goto de
	default:
		goto k
	case 15:
		en = c
		goto B
	}
bW:
	if uint32(I) <= 64 {
		goto k
	}
	goto bX
di:
	eb = t + 1
	if uint32(ab+eb) < uint32(f) {
		t = eb
		goto dh
	}
	e = c
	goto b
dj:
	ec = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	bH = c - aa + ec + t + 1
	hH = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[6])))
	if uint32(bH) < uint32(hH) {
		ee = ec
		ef = bH
		eg = bG
		goto dl
	}
	bI = bH
	goto dk
dm:
	base.MemoryCopy(m, ee+eg+16, c, bF)
	goto dn
c9:
	ei = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	bL = ei + aA
	hN = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[6])))
	if uint32(bL) < uint32(hN) {
		ek = bL
		el = bK
		em = ei
		goto db
	}
	bM = bL
	goto da
dc:
	base.MemoryCopy(m, el+em+16, c, aA)
	goto dd
cS:
	eo = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	bO = eo + aB
	hS = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[6])))
	if uint32(bO) < uint32(hS) {
		eq = bO
		er = bN
		es = eo
		goto cU
	}
	bP = bO
	goto cT
cV:
	base.MemoryCopy(m, er+es+16, c, aB)
	goto cW
cX:
	bR = bQ + 17
	J = et
	bS = 3
	K = eu
do:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bT == 0 {
		aC = J
		aD = K
		goto m
	}
	if bS == 0 {
		aC = J
		aD = K
		goto m
	}
	if K != bT {
		goto dp
	}
dq:
	bU = 1
	ev = J + bU
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if ew != 0 {
		bR = bR + bU
		J = ev
		bS = bS - bU
		K = ew
		goto do
	}
	ex = ev
	goto cY
dp:
	h0 = Fn27873(m, K)
	a = m.M
	h1 = Fn27873(m, bT)
	a = m.M
	if h0 != h1 {
		aC = J
		aD = K
		goto m
	}
	goto dq
i:
	ck = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[6])))
	if ck == 0 {
		j = l
		k = c
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	if ah == 0 {
		j = l
		k = c
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	if cl != 0 {
		goto dr
	}
	cn = ah
ds:
	iH = Fn11745(m, Y, cn, 0)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	iJ = *(*int32)(unsafe.Add(a, uint32(fh)+12))
	fi = cn
	fj = fh
	fk = iJ
dt:
	if ah != 0 {
		goto du
	}
dv:
	iK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(iK)+12)) = fi
	j = l
	k = c
	goto c
cZ:
	ez = 25554776
	goto c0
c1:
	eB = 25554772
	goto c2
c3:
	bW = 25554796
	goto c4
n:
	eT = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if eT == 0 {
		goto D
	}
	if eC != 0 {
		goto dw
	}
	eU = 1028
dx:
	ic = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[6])))
	if ic != 0 {
		goto h
	}
	id = 25638224
	ie = *(*int32)(unsafe.Add(a, _consts[11]))
	C = *(*int32)(unsafe.Add(a, uint32(ie)+292))
	eV = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if eV == 0 {
		goto dy
	}
	b5 = eV
dz:
	b6 = *(*int32)(unsafe.Add(a, _consts[12]))
	ii = *(*int32)(unsafe.Add(a, _consts[13]))
	eW = *(*int32)(unsafe.Add(a, uint32(b6+(ii|b5)<<2)))
	if eW == -1 {
		goto dA
	}
	b7 = eW + b6
	eX = *(*int32)(unsafe.Add(a, uint32(b7)+20))
	if eX == C {
		b9 = b7
		goto E
	}
	aF = b7
	aG = eX
dB:
	ij = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	if ij != b5 {
		goto o
	}
	if aG == 0 {
		goto o
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	ik = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if eY != ik {
		goto o
	}
	il = Fn28009(m, aG+16, C+16, eY)
	a = m.M
	if il == 0 {
		b9 = aF
		goto E
	}
o:
	eZ = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if eZ == -1 {
		goto dC
	}
	b8 = eZ + b6
	e0 = *(*int32)(unsafe.Add(a, uint32(b8)+20))
	if e0 != C {
		aF = b8
		aG = e0
		goto dB
	}
	b9 = b8
E:
	ac = b9
F:
	if ac == 0 {
		goto h
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+8)))
	if im != 7 {
		goto h
	}
	in = *(*int32)(unsafe.Add(a, uint32(ac)))
	ca = Fn11258(m, in, 9020550, 9)
	a = m.M
	if ca == 0 {
		goto h
	}
	io = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+8)))
	if io != 6 {
		goto h
	}
	e1 = eT + 16
	e2 = *(*int32)(unsafe.Add(a, uint32(ca)))
	ad = *(*int32)(unsafe.Add(a, uint32(e2)+12))
	v = Fn9490(m, ad&-8+24)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = 94489280513
	ae = v + 16
	if ad != 0 {
		goto dD
	}
dE:
	e3 = 0
	*(*uint8)(unsafe.Add(a, uint32(ae+ad))) = uint8(e3)
	e4 = 58
	e5 = Fn28014(m, ae, e4)
	a = m.M
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(e5))))
	if iq == e4 {
		goto dF
	}
	aH = e3
dG:
	if aH != 0 {
		goto dH
	}
dI:
	cb = 0
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if e6 == cb {
		aI = e1
		aJ = cb
		goto p
	}
	cc = v + 17
	af = e1
	ag = e6
dJ:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if cd == 0 {
		goto dK
	}
	if ag == cd {
		goto G
	}
	is = Fn27873(m, ag)
	a = m.M
	it = Fn27873(m, cd)
	a = m.M
	if is == it {
		goto G
	}
	aI = af
	aJ = ag
p:
	iu = Fn27873(m, aJ)
	a = m.M
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	iw = Fn27873(m, iv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	Fn9443(m, v)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	if iu-iw == 0 {
		goto D
	}
h:
	D = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if fa == 0 {
		goto dL
	}
	ce = fa
dM:
	cf = *(*int32)(unsafe.Add(a, uint32(bW)+16))
	iA = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(cf+(iA|ce)<<2)))
	if fb == -1 {
		goto dN
	}
	cg = fb + cf
	fc = *(*int32)(unsafe.Add(a, uint32(cg)+20))
	if fc == D {
		ci = cg
		goto H
	}
	aK = cg
	aL = fc
dO:
	iB = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	if iB != ce {
		goto q
	}
	if aL == 0 {
		goto q
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	iC = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if fd != iC {
		goto q
	}
	iD = Fn28009(m, aL+16, D+16, fd)
	a = m.M
	if iD == 0 {
		ci = aK
		goto H
	}
q:
	fe = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	if fe == -1 {
		goto dP
	}
	ch = fe + cf
	ff = *(*int32)(unsafe.Add(a, uint32(ch)+20))
	if ff != D {
		aK = ch
		aL = ff
		goto dO
	}
	ci = ch
H:
	cj = ci
I:
	Fn7985(m, u)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	if cj == 0 {
		j = l
		k = c
		goto c
	}
	goto i
c5:
	eE = aE + 16
	eF = 8625734
	if eE == eF {
		goto dQ
	}
	bX = eE
	bY = eF
	eG = 4
dR:
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(h6)+uint32(_consts[14]))))
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(h7)+uint32(_consts[14]))))
	if eH == eI {
		goto dS
	}
	b0 = eH - eI
J:
	if b0 == 0 {
		goto n
	}
	eK = *(*int32)(unsafe.Add(a, uint32(u)))
	h8 = *(*int32)(unsafe.Add(a, uint32(eK)+12))
	eL = eK
	eM = h8
	goto c6
dQ:
	b0 = 0
	goto J
dT:
	b0 = 0
	goto J
dS:
	bZ = 1
	eJ = eG - bZ
	if eJ != 0 {
		bX = bX + bZ
		bY = bY + bZ
		eG = eJ
		goto dR
	}
	goto dT
c7:
	eN = eL + 16
	eO = 8522850
	if eN == eO {
		goto dU
	}
	b1 = eN
	b2 = eO
	eP = 5
dV:
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(h9)+uint32(_consts[14]))))
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(ia)+uint32(_consts[14]))))
	if eQ == eR {
		goto dW
	}
	b4 = eQ - eR
K:
	if b4 == 0 {
		goto n
	}
	goto c8
dU:
	b4 = 0
	goto K
dX:
	b4 = 0
	goto K
dW:
	b3 = 1
	eS = eP - b3
	if eS != 0 {
		b1 = b1 + b3
		b2 = b2 + b3
		eP = eS
		goto dV
	}
	goto dX
D:
	Fn7985(m, u)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	goto i
dw:
	eU = 892
	goto dx
dy:
	ig = Fn11774(m, C)
	a = m.M
	ih = *(*int32)(unsafe.Add(a, uint32(C)+8))
	b5 = ih
	goto dz
dA:
	ac = 0
	goto F
dC:
	ac = 0
	goto F
dD:
	base.MemoryCopy(m, ae, e2+16, ad)
	goto dE
dF:
	aH = e5
	goto dG
dH:
	ir = 0
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(ir)
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aH - ae
	goto dI
dY:
	aI = e8
	aJ = cb
	goto p
dK:
	aI = af
	aJ = ag
	goto p
G:
	e7 = 1
	e8 = af + e7
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if e9 != 0 {
		cc = cc + e7
		af = e8
		ag = e9
		goto dJ
	}
	goto dY
dL:
	iy = Fn11774(m, D)
	a = m.M
	iz = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ce = iz
	goto dM
dN:
	cj = 0
	goto I
dP:
	cj = 0
	goto I
dr:
	fg = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	cm = fg + ah
	iG = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[6])))
	if uint32(cm) < uint32(iG) {
		fi = cm
		fj = cl
		fk = fg
		goto dt
	}
	cn = cm
	goto ds
du:
	base.MemoryCopy(m, fj+fk+16, ck+16, ah)
	goto dv
av:
	e = b
	goto b
j:
	fq = aN + 1
	if uint32(f) <= uint32(fq) {
		goto dZ
	}
	aO = fq
	ai = aN + 1
d0:
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if iL != 32 {
		goto d1
	}
	fr = 1
	fs = aO + fr
	if uint32(fs) < uint32(f) {
		aO = fs
		ai = ai + fr
		goto d0
	}
	e = b
	goto b
aw:
	aN = b + 1
	goto j
ax:
	e = b
	goto b
az:
	if fo != 61 {
		w = b
		goto d
	}
	aN = aM
	goto j
dZ:
	e = b
	goto b
d1:
	co = l5 & 1
	if co != 0 {
		goto d2
	}
	ft = 25554872
d3:
	cp = ai - b
	if co != 0 {
		goto d4
	}
	aP = 944
d5:
	cq = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[6])))
	if cq != 0 {
		goto d6
	}
	cs = cp
d7:
	iN = Fn11745(m, ft, cs, 0)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[6])))
	iP = *(*int32)(unsafe.Add(a, uint32(fw)+12))
	fx = cs
	fy = fw
	fz = iP
d8:
	if cp != 0 {
		goto d9
	}
ea:
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6]))) = 5
	iQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(iQ)+12)) = fx
	goto bm
d2:
	ft = 25554736
	goto d3
d4:
	aP = 808
	goto d5
d6:
	fu = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	cr = fu - b + ai
	if co != 0 {
		goto eb
	}
	fv = 948
ec:
	iM = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[6])))
	if uint32(cr) < uint32(iM) {
		fx = cr
		fy = cq
		fz = fu
		goto d8
	}
	cs = cr
	goto d7
eb:
	fv = 812
	goto ec
d9:
	base.MemoryCopy(m, fy+fz+16, b, cp)
	goto ea
bI:
	if uint32(au) < 35 {
		goto bD
	}
	if uint32(au) < 40 {
		goto bC
	}
	goto bJ
bG:
	fA = aj + 1
	if uint32(fA) < uint32(f) {
		aj = fA
		goto bF
	}
	e = g
	goto b
ed:
	if 34 < uint32(ct&255) {
		O = fB
		goto g
	}
	Fn7978(m, d, g, L, 1, 34)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	w = L
	goto d
y:
	goto ed
ee:
	if uint32(cu&255) <= 39 {
		goto bo
	}
	O = fD
	goto g
x:
	goto ee
bp:
	fH = 25554736
	goto bq
br:
	aR = 808
	goto bs
bt:
	fI = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	cx = fI + aQ
	if cv != 0 {
		goto ef
	}
	fJ = 948
eg:
	iX = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[6])))
	if uint32(cx) < uint32(iX) {
		fL = cx
		fM = cw
		fN = fI
		goto bv
	}
	cy = cx
	goto bu
ef:
	fJ = 812
	goto eg
bw:
	base.MemoryCopy(m, fM+fN+16, g, aQ)
	goto bx
bj:
	e = b
	goto b
w:
	fP = 1
	fQ = l5 & fP
	if fQ != 0 {
		goto eh
	}
	fR = 25554872
ei:
	if fQ != 0 {
		goto ej
	}
	aT = 944
ek:
	cz = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[6])))
	if cz != 0 {
		goto el
	}
	cB = fP
em:
	i4 = Fn11745(m, fR, cB, 0)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[6])))
	i6 = *(*int32)(unsafe.Add(a, uint32(fV)+12))
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	fW = i7
	fX = cB
	fY = fV
	fZ = i6
en:
	*(*uint8)(unsafe.Add(a, uint32(fY+fZ)+16)) = uint8(fW)
	i8 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(i8)+12)) = fX
	w = b + 1
	goto d
bk:
	if 25 < uint32((aS-97)&255) {
		goto w
	}
	goto bl
eh:
	fR = 25554736
	goto ei
ej:
	aT = 808
	goto ek
el:
	fS = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	fT = 1
	cA = fS + fT
	if l5&fT != 0 {
		goto eo
	}
	fU = 948
ep:
	i3 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[6])))
	if uint32(cA) < uint32(i3) {
		fW = aS
		fX = cA
		fY = cz
		fZ = fS
		goto en
	}
	cB = cA
	goto em
eo:
	fU = 812
	goto ep
bi:
	Fn7977(m, d, b, E)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cC == 0 {
		goto eq
	}
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(cC)+12)) = f2
	cD = E - b
	jc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(cD) < uint32(jc) {
		f5 = cC
		P = cD
		f6 = f2
		goto er
	}
	cE = cD
es:
	f3 = d + 8
	jd = Fn11745(m, f3, cE, 0)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	jf = *(*int32)(unsafe.Add(a, uint32(f4)+12))
	f5 = f4
	P = cE
	f6 = jf
er:
	if P != 0 {
		goto et
	}
eu:
	cF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(cF)+12)) = P
	f7 = 1
	jg = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if jg == f7 {
		goto ev
	}
ew:
	ge = 0
ex:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = ge
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6]))) = 4
	b = E
	r = 6
	goto f
eq:
	cE = E - b
	goto es
et:
	base.MemoryCopy(m, f5+f6+16, b, P)
	goto eu
ev:
	f8 = 8656338
	if P == 0 {
		goto ey
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(cF+16))))
	if f9 != 0 {
		goto ez
	}
	gc = f8
eA:
	aU = gc
	aV = 0
r:
	jj = Fn27873(m, aV)
	a = m.M
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	jl = Fn27873(m, jk)
	a = m.M
	gd = jj - jl
eB:
	if gd == 0 {
		ge = f7
		goto ex
	}
	goto ew
ey:
	gd = 0
	goto eB
ez:
	cG = cF + 17
	Q = f8
	cH = P - 1
	R = f9
eC:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if cI == 0 {
		aU = Q
		aV = R
		goto r
	}
	if cH == 0 {
		aU = Q
		aV = R
		goto r
	}
	if R != cI {
		goto eD
	}
eE:
	cJ = 1
	ga = Q + cJ
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	if gb != 0 {
		cG = cG + cJ
		Q = ga
		cH = cH - cJ
		R = gb
		goto eC
	}
	gc = ga
	goto eA
eD:
	jh = Fn27873(m, R)
	a = m.M
	ji = Fn27873(m, cI)
	a = m.M
	if jh != ji {
		aU = Q
		aV = R
		goto r
	}
	goto eE
aA:
	ak = f - e
	goto aB
aC:
	if ak != 0 {
		goto eF
	}
eG:
	jm = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[6])))
	gg = jm
	goto aD
eF:
	base.MemoryCopy(m, gf+16, e, ak)
	goto eG
aE:
	cK = 25554736
	goto aF
aG:
	p = 808
	goto aH
aI:
	jn = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	aW = jn
	gj = cL
	goto aJ
aK:
	gk = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[6])))
	aY = *(*int32)(unsafe.Add(a, uint32(gk)+12))
	if aX != 0 {
		goto eH
	}
	cO = aY
eI:
	js = Fn11745(m, cK, cO, 0)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	gn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6])))
	ju = *(*int32)(unsafe.Add(a, uint32(gn)+12))
	gp = gn
	gq = ju
	gr = cO
eJ:
	if aY != 0 {
		goto eK
	}
eL:
	jv = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(jv)+12)) = gr
	al = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[6])))
	jw = *(*int32)(unsafe.Add(a, uint32(al)+12))
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	if jx&64 != 0 {
		goto L
	}
	jy = *(*int32)(unsafe.Add(a, uint32(al)))
	gt = jy - 1
	*(*int32)(unsafe.Add(a, uint32(al))) = gt
	if gt != 0 {
		goto L
	}
	Fn9443(m, al)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
L:
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[6]))) = 0
	aZ = l5 & 1
	if aZ != 0 {
		goto eM
	}
	gu = 25554868
eN:
	*(*int32)(unsafe.Add(a, uint32(gu))) = 0
	if aZ != 0 {
		goto eO
	}
	cP = 928
eP:
	am = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[6])))
	if am != 0 {
		goto eQ
	}
eR:
	if aZ != 0 {
		goto eS
	}
	gw = 25554860
eT:
	*(*int32)(unsafe.Add(a, uint32(gw))) = 0
	if aZ != 0 {
		goto eU
	}
	cQ = 984
eV:
	an = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[6])))
	if an != 0 {
		goto eW
	}
eX:
	if l5&1 != 0 {
		goto eY
	}
	gy = 25554916
eZ:
	*(*int32)(unsafe.Add(a, uint32(gy))) = 0
	jG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6])))
	gz = aW + jw
	cR = jG
	goto aL
eH:
	gl = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	cN = gl + aY
	if l5&1 != 0 {
		goto e0
	}
	gm = 948
e1:
	jr = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[6])))
	if uint32(cN) < uint32(jr) {
		gp = aX
		gq = gl
		gr = cN
		goto eJ
	}
	cO = cN
	goto eI
e0:
	gm = 812
	goto e1
eK:
	gs = 16
	base.MemoryCopy(m, gp+gq+gs, gk+gs, aY)
	goto eL
eM:
	gu = 25554732
	goto eN
eO:
	cP = 792
	goto eP
eQ:
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(am)+4)))
	if jA&64 != 0 {
		goto M
	}
	jB = *(*int32)(unsafe.Add(a, uint32(am)))
	gv = jB - 1
	*(*int32)(unsafe.Add(a, uint32(am))) = gv
	if gv != 0 {
		goto M
	}
	Fn9443(m, am)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
M:
	*(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[6]))) = 0
	goto eR
eS:
	gw = 25554724
	goto eT
eU:
	cQ = 848
	goto eV
eW:
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(an)+4)))
	if jD&64 != 0 {
		goto N
	}
	jE = *(*int32)(unsafe.Add(a, uint32(an)))
	gx = jE - 1
	*(*int32)(unsafe.Add(a, uint32(an))) = gx
	if gx != 0 {
		goto N
	}
	Fn9443(m, an)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
N:
	*(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[6]))) = 0
	goto eX
eY:
	gy = 25554780
	goto eZ
aM:
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+4)))
	if jK&64 != 0 {
		goto O
	}
	jL = *(*int32)(unsafe.Add(a, uint32(ao)))
	gA = jL - 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gA
	if gA != 0 {
		goto O
	}
	Fn9443(m, ao)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
O:
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6]))) = 0
	goto aN
aO:
	gB = 25554740
	goto aP
}
func Fn9317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, ki, b, x, kj, bN, bO, dD, aJ, kk, kl, dE, km, kn, dF, ko int32
	var bP, bQ, kp, aK, dG, kq, kr, ks, kt, W, bR, bS, ku, kv, dH, kw int32
	var kx, ky, kz, kA, kB, kC, aL, X, kD, kE, kF, kG, dI, dJ, dK, dL int32
	var kH, kI, dM, kJ, kK, kL, aM, kM, kN, dN, kO, kP, kQ, dO, kR, kS int32
	var kT, kU, T, aN, kV, dP, dQ, dR, dS, kW, kX, dT, kY, kZ, k0, bT int32
	var k1, k2, dU, y, bU, dV, dW, dX, dY, k3, k4, dZ, k5, k6, k7, bV int32
	var k8, k9, d0, s, bW, d1, d2, d3, d4, la, lb, d5, lc, ld, le, Y int32
	var lf, lg, lh, li, lj, d6, bX, d7, d8, d9, ea, lk, ll, eb, lm, ln int32
	var lo, bY, lp, lq, ec, E, bZ, ed, ee, ef, eg, lr, ls, eh, lt, lu int32
	var lv, Z, lw, lx, ly, lz, lA, ei, ej, ek, el, em, lB, lC, en, lD int32
	var lE, lF, aa, lG, lH, lI, lJ, lK, eo, ep, eq, er, es, lL, lM, et int32
	var lN, lO, lP, ab, lQ, eu, lR, lS, lT, lU, ev, aO, lV, b0, lW, aP int32
	var lX, ac, b1, lY, t, lZ, c, l4, l5, b2, l6, ad, l7, l8, ew, b3 int32
	var ex, ey, ez, b4, eA, h, i, b5, z, J, eB, eC, eD, l9, eE, eF int32
	var ma, eG, mb, b6, eH, eI, mc, eJ, md, me, f, aQ, g, mf, mg, j int32
	var mh, A, eK, b7, eL, mi, eM, aR, ae, eN, mj, b8, eO, eP, eQ, aS int32
	var mk, eR, eS, b9, eT, ml, eU, aT, af, eV, mm, ca, eW, eX, eY, aU int32
	var mn, eZ, e0, cb, e1, mo, e2, aV, ag, e3, mp, cc, e4, e5, e6, aW int32
	var mq, e7, e8, cd, e9, mr, fa, aX, ah, fb, ms, ce, fc, fd, fe, mt int32
	var ff, mu, fg, u, F, cf, K, fh, fi, fj, fk, cg, fl, fm, fn, ch int32
	var fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, aY int32
	var aZ, ci, a0, cj, fD, fE, mv, ck, fF, fG, ai, a1, a2, cl, fH, cm int32
	var fI, fJ, fK, fL, fM, L, a3, fN, k, mw, fO, mx, fP, my, fQ, mz int32
	var fR, mA, fS, mB, fT, mC, fU, mD, mE, fV, fW, fX, o, fY, cn, fZ int32
	var mF, f0, a4, aj, f1, mG, co, f2, f3, f4, a5, mH, f5, f6, cp, f7 int32
	var mI, f8, a6, ak, f9, mJ, cq, ga, gb, gc, a7, mK, gd, ge, cr, gf int32
	var mL, gg, a8, al, gh, mM, cs, gi, gj, gk, a9, mN, gl, gm, ct, gn int32
	var mO, gp, ba, am, gq, mP, cu, gr, gs, gt, mQ, d, N, p, mR, B int32
	var gu, cv, gv, mS, gw, bb, an, gx, mT, cw, gy, gz, gA, bc, mU, gB int32
	var gC, cx, gD, mV, gE, bd, ao, gF, mW, cy, gG, gH, gI, be, mX, gJ int32
	var gK, cz, gL, mY, gM, bf, ap, gN, mZ, cA, gO, gP, gQ, bg, m0, gR int32
	var gS, cB, gT, m1, gU, bh, aq, gV, m2, cC, gW, gX, gY, m3, gZ, m4 int32
	var g0, v, G, cD, O, g1, g2, g3, g4, cE, g5, g6, g7, cF, g8, g9 int32
	var ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, bi, bj, cG int32
	var bk, cH, hn, ho, m5, cI, hp, hq, ar, bl, bm, cJ, hr, cK, hs, ht int32
	var hu, hv, hw, P, bn, hx, l, m6, hy, m7, hz, m8, hA, m9, hB, na int32
	var hC, nb, hD, nc, hE, nd, ne, hF, hG, hH, q, hI, cL, hJ, nf, hK int32
	var bo, as, hL, ng, cM, hM, hN, hO, bp, nh, hP, hQ, cN, hR, ni, hS int32
	var bq, at, hT, nj, cO, hU, hV, hW, br, nk, hX, hY, cP, hZ, nl, h0 int32
	var bs, au, h1, nm, cQ, h2, h3, h4, bt, nn, h5, h6, cR, h7, no, h8 int32
	var bu, av, h9, np, cS, ia, ib, ic, nq, e, Q, id, nr, ie, ns, nt int32
	var nu, nv, ig, ih, ii, ij, ik, nw, nx, ny, nz, il, nA, nB, aw, nC int32
	var nD, im, nE, nF, nG, nH, in, bv, nI, io, ip, iq, nJ, nK, cT, ir int32
	var nL, nM, cU, nN, nO, cV, is, nP, nQ, cW, nR, nS, it, nT, nU, nV int32
	var cX, nW, ax, nX, nY, nZ, bw, iu, n0, cY, bx, iv, cZ, iw, n1, ix int32
	var n2, by, n3, n4, iy, c0, n5, U, n6, n7, H, c1, iz, bz, n8, c2 int32
	var n9, oa, ob, oc, od, iA, oe, of, iB, og, c3, c4, oh, bA, iC, oi int32
	var oj, ok, ol, ay, c5, c6, iD, om, on, oo, op, oq, or, os, ot, ou int32
	var ov, iE, bB, ow, ox, oy, oz, iF, c7, iG, iH, iI, oA, oB, iJ, oC int32
	var oD, oE, bC, oF, oG, oH, iK, I, iL, iM, iN, iO, oI, oJ, iP, oK int32
	var oL, oM, c8, oN, oO, az, R, oP, iQ, iR, iS, iT, oQ, oR, iU, oS int32
	var oT, oU, c9, oV, oW, iV, C, da, iW, iX, iY, iZ, oX, oY, i0, oZ int32
	var o0, o1, aA, o2, o3, o4, o5, o6, i1, db, i2, i3, i4, i5, o7, o8 int32
	var i6, o9, pa, pb, dc, pc, pd, i7, D, dd, i8, i9, ja, jb, pe, pf int32
	var jc, pg, ph, pi, aB, pj, pk, pl, pm, pn, jd, je, jf, jg, jh, po int32
	var pp, ji, pq, pr, ps, aC, pt, pu, pv, pw, px, jj, jk, jl, jm, jn int32
	var py, pz, jo, pA, pB, pC, aD, pD, jp, pE, pF, pG, pH, jq, pI, pJ int32
	var de, pK, w, pL, df, jr, pM, n, pN, pO, aE, js, dg, jt, bD, dh int32
	var di, ju, jv, jw, pP, r, pQ, pR, pS, pT, pU, pV, jx, bE, pW, jy int32
	var jz, jA, pX, pY, dj, jB, pZ, p0, dk, p1, p2, dl, jC, p3, p4, dm int32
	var p5, p6, jD, p7, p8, p9, qa, qb, bF, jE, dn, jF, do, dp, jG, qc int32
	var jH, jI, dq, aF, aG, qd, jJ, qe, dr, jK, jL, ds, qf, jM, qg, jN int32
	var qh, jO, qi, jP, S, jQ, jR, jS, jT, jU, jV, qj, qk, jW, ql, qm int32
	var qn, dt, qo, qp, du, jX, qq, jY, jZ, j0, qr, qs, j1, qt, qu, qv int32
	var aH, qw, qx, qy, qz, j2, qA, dv, j3, j4, qB, j5, qC, qD, j6, V int32
	var qE, qF, dw, qG, bG, qH, dx, qI, qJ, bH int32
	var bI, qK, qL, j7, j8, j9, qM, qN, ka, qO, qP, dy, bJ, kb, kc, kd int64
	var dz, dA, ke, kf, qQ, qR, kg, kh, bK, dB, dC, bL, bM, qS, qT, qU int64
	var qV int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = l7, mj, mm, mp, ms, mG, mJ, mM, mP, mT, mW, mZ, m2, ng, nj, nm
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = np, nt, nA, nF, nG, nH, nJ, nL, nN, nP, nR, nT, nX, nZ, n0, pR
	_, _, _, _, _, _, _, _, _, _, _ = pS, pT, pU, pV, pX, pZ, p1, p3, p5, p7, qb
	aI = 0
	ki = m.G0
	b = ki - 464
	m.G0 = b
	if l1 != 7 {
		goto ah
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kj = *(*int32)(unsafe.Add(a, uint32(l3)))
	switch kj {
	case 0:
		goto ai
	case 1, 4:
		goto aj
	default:
	case 3:
		goto ak
	}
ah:
	qI = Fn9316(m, l0, l1, l2, l3)
	a = m.M
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	bH = qI
w:
	m.G0 = b + 464
	return bH
ak:
	jQ = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+44)) = jQ
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	jR = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if jR == jQ {
		goto x
	}
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+16))
	if jS == 0 {
		goto x
	}
	jT = 2
	jU = 8484688
	jV = 8415057
	qj = *(*int32)(unsafe.Add(a, uint32(jS)+8))
	qk = Fn28022(m, jU)
	a = m.M
	jW = Fn11258(m, qj, jU, qk)
	a = m.M
	if jW == 0 {
		goto al
	}
	ql = *(*int32)(unsafe.Add(a, uint32(jW)))
	qm = Fn28022(m, jV)
	a = m.M
	qn = Fn11258(m, ql, jV, qm)
	a = m.M
	dt = qn
am:
	if dt == 0 {
		du = jT
		goto C
	}
	qo = Fn11668(m, dt)
	a = m.M
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	if qo == 0 {
		du = jT
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4294967297
	du = 3
C:
	jX = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if jX != 0 {
		goto an
	}
	jY = 0
ao:
	jZ = 8484688
	j0 = 8835953
	qr = *(*int32)(unsafe.Add(a, uint32(jY)+8))
	qs = Fn28022(m, jZ)
	a = m.M
	j1 = Fn11258(m, qr, jZ, qs)
	a = m.M
	if j1 == 0 {
		goto ap
	}
	qt = *(*int32)(unsafe.Add(a, uint32(j1)))
	qu = Fn28022(m, j0)
	a = m.M
	qv = Fn11258(m, qt, j0, qu)
	a = m.M
	aH = qv
aq:
	if aH == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = du
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+8)))
	if qw == 4 {
		goto ar
	}
	qy = Fn11642(m, aH, 0)
	a = m.M
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	j2 = qy
as:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j2
x:
	qA = *(*int32)(unsafe.Add(a, uint32(x)))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	j3 = 31
	j4 = 0 - dv&1
	qB = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	j5 = Fn8976(m, qA, (l3+56)&(dv<<30>>(uint(j3)%32)), j4&(l3+48), j4&(l3+52), qB, (l3+60)&(dv<<29>>(uint(j3)%32)), l3+68, b - -64)
	a = m.M
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	if j5 == -1 {
		goto at
	}
	V = Fn9465(m)
	a = m.M
	qE = m.ExcPending
	if qE != 0 {
		goto a
	}
	qS = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(V))) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = qV
	*(*int32)(unsafe.Add(a, uint32(V))) = j5
	qF = *(*int32)(unsafe.Add(a, uint32(l0)))
	dw = Fn9233(m, qF, V, 0, 9227529)
	a = m.M
	qG = m.ExcPending
	if qG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+44)) = dw
	if dw == 0 {
		dx = -1
		goto D
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(dw)+100)) = bG
	if bG != 0 {
		goto au
	}
av:
	dx = 0
D:
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = dx
	bH = 0
	goto w
ai:
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bL
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(c1 != 23128436)&base.B2i32(c1 != 23128400) == 0 {
		goto aw
	}
	ot = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ou = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	iE = l3 + 60
	bB = Fn9318(m, ot, ou, b - -64, int32(uint32(ov)>>2)&1, iE)
	a = m.M
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	if bB == 0 {
		goto ax
	}
	ox = Fn9319(m, l0, l3, b+432)
	a = m.M
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	if ox == -1 {
		goto ay
	}
	iF = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if iF == 0 {
		goto az
	}
	c7 = 1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+16))
	if iG == 0 {
		I = c7
		goto y
	}
	iH = 8484688
	iI = 8402060
	oA = *(*int32)(unsafe.Add(a, uint32(iG)+8))
	oB = Fn28022(m, iH)
	a = m.M
	iJ = Fn11258(m, oA, iH, oB)
	a = m.M
	if iJ == 0 {
		goto aA
	}
	oC = *(*int32)(unsafe.Add(a, uint32(iJ)))
	oD = Fn28022(m, iI)
	a = m.M
	oE = Fn11258(m, oC, iI, oD)
	a = m.M
	bC = oE
aB:
	if bC == 0 {
		I = c7
		goto y
	}
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+8)))
	if oF == 1 {
		I = c7
		goto y
	}
	oG = Fn11668(m, bC)
	a = m.M
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	if oG != 0 {
		goto aC
	}
	iK = 9
aD:
	I = iK
y:
	iL = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if iL == 0 {
		az = I
		goto o
	}
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+16))
	if iM == 0 {
		az = I
		goto o
	}
	iN = 8484688
	iO = 8619744
	oI = *(*int32)(unsafe.Add(a, uint32(iM)+8))
	oJ = Fn28022(m, iN)
	a = m.M
	iP = Fn11258(m, oI, iN, oJ)
	a = m.M
	if iP == 0 {
		goto aE
	}
	oK = *(*int32)(unsafe.Add(a, uint32(iP)))
	oL = Fn28022(m, iO)
	a = m.M
	oM = Fn11258(m, oK, iO, oL)
	a = m.M
	c8 = oM
aF:
	if c8 == 0 {
		az = I
		goto o
	}
	oN = Fn11668(m, c8)
	a = m.M
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	if oN == 0 {
		R = I
		goto aG
	}
	az = I
o:
	R = az | 64
aG:
	oP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if oP != 23128364 {
		C = R
		goto p
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if iQ == 0 {
		C = R
		goto p
	}
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+16))
	if iR == 0 {
		C = R
		goto p
	}
	iS = 8484688
	iT = 8446333
	oQ = *(*int32)(unsafe.Add(a, uint32(iR)+8))
	oR = Fn28022(m, iS)
	a = m.M
	iU = Fn11258(m, oQ, iS, oR)
	a = m.M
	if iU == 0 {
		goto aH
	}
	oS = *(*int32)(unsafe.Add(a, uint32(iU)))
	oT = Fn28022(m, iT)
	a = m.M
	oU = Fn11258(m, oS, iT, oT)
	a = m.M
	c9 = oU
aI:
	if c9 == 0 {
		C = R
		goto p
	}
	oV = Fn11668(m, c9)
	a = m.M
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	if oV != 0 {
		goto aJ
	}
	iV = R
aK:
	C = iV
p:
	da = *(*int32)(unsafe.Add(a, uint32(l0)))
	if da == 23128364 {
		goto g
	}
	if da == 23128436 {
		goto g
	}
	if da == 23128400 {
		goto g
	}
	iW = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if iW == 0 {
		goto g
	}
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+16))
	if iX == 0 {
		goto g
	}
	iY = 8484688
	iZ = 8608444
	oX = *(*int32)(unsafe.Add(a, uint32(iX)+8))
	oY = Fn28022(m, iY)
	a = m.M
	i0 = Fn11258(m, oX, iY, oY)
	a = m.M
	if i0 == 0 {
		goto aL
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(i0)))
	o0 = Fn28022(m, iZ)
	a = m.M
	o1 = Fn11258(m, oZ, iZ, o0)
	a = m.M
	aA = o1
aM:
	if aA == 0 {
		goto g
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = o2 | 16
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+8)))
	if o3 == 4 {
		goto aN
	}
	o5 = Fn11642(m, aA, 0)
	a = m.M
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
	i1 = o5
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = i1
g:
	db = *(*int32)(unsafe.Add(a, uint32(l0)))
	if db == 23128364 {
		D = C
		goto h
	}
	if db == 23128436 {
		D = C
		goto h
	}
	if db == 23128400 {
		D = C
		goto h
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if i2 == 0 {
		D = C
		goto h
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+16))
	if i3 == 0 {
		D = C
		goto h
	}
	i4 = 8484688
	i5 = 8779070
	o7 = *(*int32)(unsafe.Add(a, uint32(i3)+8))
	o8 = Fn28022(m, i4)
	a = m.M
	i6 = Fn11258(m, o7, i4, o8)
	a = m.M
	if i6 == 0 {
		goto aP
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(i6)))
	pa = Fn28022(m, i5)
	a = m.M
	pb = Fn11258(m, o9, i5, pa)
	a = m.M
	dc = pb
aQ:
	if dc == 0 {
		D = C
		goto h
	}
	pc = Fn11668(m, dc)
	a = m.M
	pd = m.ExcPending
	if pd != 0 {
		goto a
	}
	if pc != 0 {
		goto aR
	}
	i7 = C
aS:
	D = i7
h:
	dd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dd == 23128364 {
		goto d
	}
	if dd == 23128436 {
		goto d
	}
	if dd == 23128400 {
		goto d
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if i8 == 0 {
		goto d
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+16))
	if i9 == 0 {
		goto E
	}
	ja = 8484688
	jb = 8835953
	pe = *(*int32)(unsafe.Add(a, uint32(i9)+8))
	pf = Fn28022(m, ja)
	a = m.M
	jc = Fn11258(m, pe, ja, pf)
	a = m.M
	if jc == 0 {
		goto aT
	}
	pg = *(*int32)(unsafe.Add(a, uint32(jc)))
	ph = Fn28022(m, jb)
	a = m.M
	pi = Fn11258(m, pg, jb, ph)
	a = m.M
	aB = pi
aU:
	if aB == 0 {
		goto E
	}
	pj = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = pj | 2
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+8)))
	if pk == 4 {
		goto aV
	}
	pm = Fn11642(m, aB, 0)
	a = m.M
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	jd = pm
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = jd
E:
	je = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if je == 0 {
		goto d
	}
	jf = *(*int32)(unsafe.Add(a, uint32(je)+16))
	if jf == 0 {
		goto F
	}
	jg = 8484688
	jh = 8702673
	po = *(*int32)(unsafe.Add(a, uint32(jf)+8))
	pp = Fn28022(m, jg)
	a = m.M
	ji = Fn11258(m, po, jg, pp)
	a = m.M
	if ji == 0 {
		goto aX
	}
	pq = *(*int32)(unsafe.Add(a, uint32(ji)))
	pr = Fn28022(m, jh)
	a = m.M
	ps = Fn11258(m, pq, jh, pr)
	a = m.M
	aC = ps
aY:
	if aC == 0 {
		goto F
	}
	pt = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = pt | 8
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+8)))
	if pu == 4 {
		goto aZ
	}
	pw = Fn11642(m, aC, 0)
	a = m.M
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	jj = pw
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = jj
F:
	jk = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if jk == 0 {
		goto d
	}
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+16))
	if jl == 0 {
		goto d
	}
	jm = 8484688
	jn = 8469990
	py = *(*int32)(unsafe.Add(a, uint32(jl)+8))
	pz = Fn28022(m, jm)
	a = m.M
	jo = Fn11258(m, py, jm, pz)
	a = m.M
	if jo == 0 {
		goto a1
	}
	pA = *(*int32)(unsafe.Add(a, uint32(jo)))
	pB = Fn28022(m, jn)
	a = m.M
	pC = Fn11258(m, pA, jn, pB)
	a = m.M
	aD = pC
a2:
	if aD == 0 {
		goto d
	}
	pD = *(*int32)(unsafe.Add(a, uint32(b)+432))
	jp = 4
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = pD | jp
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+8)))
	if pE == jp {
		goto a3
	}
	pG = Fn11642(m, aD, 0)
	a = m.M
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
	jq = pG
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = jq
d:
	pI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	pJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if pJ == 23128364 {
		goto a5
	}
	de = 6
a6:
	pK = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if pK != 0 {
		goto a7
	}
	w = 0
a8:
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	df = pL << 29 >> 31 & iE
	jr = b + 320
	pM = m.G0
	n = pM - 1040
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1
	pN = Fn8972(m, bB, de, n+12, df)
	a = m.M
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	if pN == 0 {
		goto a9
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	js = *(*int32)(unsafe.Add(a, uint32(aE)))
	if js == 0 {
		goto ba
	}
	dg = 4
	jt = pI & 65535
	bD = js
	dh = 0
	di = aE + dg
bb:
	ju = int32(*(*uint16)(unsafe.Add(a, uint32(bD))))
	switch ju - 1 {
	case 0:
		goto bc
	case 1:
		jv = 32
		goto G
	default:
		bF = dh
	}
H:
	jE = *(*int32)(unsafe.Add(a, uint32(di)))
	if jE != 0 {
		bD = jE
		dh = bF
		di = di + 4
		goto bb
	}
	dn = bF
bd:
	if jr != 0 {
		goto be
	}
bf:
	jF = -1
	if df == 0 {
		dr = jF
		goto I
	}
	do = n + 16
	dp = Fn27826(m, dn)
	a = m.M
	jG = Fn28022(m, dp)
	a = m.M
	if 1024 <= uint32(jG) {
		goto bg
	}
	jH = jG + 1
	if jH != 0 {
		goto bh
	}
bi:
	jI = 0
bj:
	if jI != 0 {
		goto bk
	}
	dq = do
bl:
	aF = Fn28022(m, dq)
	a = m.M
	aG = Fn9490(m, aF&-8+24)
	a = m.M
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aG))) = 94489280513
	jJ = aG + 16
	if aF != 0 {
		goto bm
	}
bn:
	qe = 0
	*(*uint8)(unsafe.Add(a, uint32(jJ+aF))) = uint8(qe)
	*(*int32)(unsafe.Add(a, uint32(df))) = aG
	dr = jF
I:
	jK = *(*int32)(unsafe.Add(a, uint32(aE)))
	if jK != 0 {
		goto bo
	}
bp:
	Fn9443(m, aE)
	a = m.M
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
	jN = dr
bq:
	m.G0 = n + 1040
	*(*int32)(unsafe.Add(a, uint32(x))) = jN
	Fn9443(m, bB)
	a = m.M
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
	jO = -1
	qi = *(*int32)(unsafe.Add(a, uint32(x)))
	if qi == jO {
		goto br
	}
	jP = 0
bs:
	S = jP
i:
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = S
	bH = 0
	goto w
aj:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bN
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bI
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(bO != 23128436)&base.B2i32(bO != 23128400) == bN {
		goto bt
	}
	kA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	kB = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	aL = l3 + 60
	X = Fn9318(m, kA, kB, b - -64, int32(uint32(kC)>>2)&1, aL)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	if X == 0 {
		goto bu
	}
	kE = Fn9319(m, l0, l3, b+320)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	if kE == -1 {
		goto bv
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if dI == 0 {
		T = aI
		goto z
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+16))
	if dJ == 0 {
		T = aI
		goto z
	}
	dK = 8484688
	dL = 8632740
	kH = *(*int32)(unsafe.Add(a, uint32(dJ)+8))
	kI = Fn28022(m, dK)
	a = m.M
	dM = Fn11258(m, kH, dK, kI)
	a = m.M
	if dM == 0 {
		goto bw
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(dM)))
	kK = Fn28022(m, dL)
	a = m.M
	kL = Fn11258(m, kJ, dL, kK)
	a = m.M
	aM = kL
bx:
	if aM == 0 {
		T = aI
		goto z
	}
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+8)))
	if kM != 6 {
		goto by
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aM)))
	kR = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	kT = Fn9318(m, dO+16, kR, b+432, int32(uint32(kS)>>2)&1, aL)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	T = kT
z:
	aN = 1
	kV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if kV != 23128364 {
		y = aN
		goto q
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if dP == 0 {
		y = aN
		goto q
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+16))
	if dQ == 0 {
		y = aN
		goto q
	}
	dR = 8484688
	dS = 8446333
	kW = *(*int32)(unsafe.Add(a, uint32(dQ)+8))
	kX = Fn28022(m, dR)
	a = m.M
	dT = Fn11258(m, kW, dR, kX)
	a = m.M
	if dT == 0 {
		goto bz
	}
	kY = *(*int32)(unsafe.Add(a, uint32(dT)))
	kZ = Fn28022(m, dS)
	a = m.M
	k0 = Fn11258(m, kY, dS, kZ)
	a = m.M
	bT = k0
bA:
	if bT == 0 {
		y = aN
		goto q
	}
	k1 = Fn11668(m, bT)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	if k1 != 0 {
		goto bB
	}
	dU = 1
bC:
	y = dU
q:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bU == 23128364 {
		s = y
		goto j
	}
	if bU == 23128436 {
		s = y
		goto j
	}
	if bU == 23128400 {
		s = y
		goto j
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if dV == 0 {
		s = y
		goto j
	}
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+16))
	if dW == 0 {
		s = y
		goto j
	}
	dX = 8484688
	dY = 8415057
	k3 = *(*int32)(unsafe.Add(a, uint32(dW)+8))
	k4 = Fn28022(m, dX)
	a = m.M
	dZ = Fn11258(m, k3, dX, k4)
	a = m.M
	if dZ == 0 {
		goto bD
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	k6 = Fn28022(m, dY)
	a = m.M
	k7 = Fn11258(m, k5, dY, k6)
	a = m.M
	bV = k7
bE:
	if bV == 0 {
		s = y
		goto j
	}
	k8 = Fn11668(m, bV)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	if k8 != 0 {
		goto bF
	}
	d0 = y
bG:
	s = d0
j:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bW == 23128364 {
		goto k
	}
	if bW == 23128436 {
		goto k
	}
	if bW == 23128400 {
		goto k
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if d1 == 0 {
		goto k
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+16))
	if d2 == 0 {
		goto k
	}
	d3 = 8484688
	d4 = 8608444
	la = *(*int32)(unsafe.Add(a, uint32(d2)+8))
	lb = Fn28022(m, d3)
	a = m.M
	d5 = Fn11258(m, la, d3, lb)
	a = m.M
	if d5 == 0 {
		goto bH
	}
	lc = *(*int32)(unsafe.Add(a, uint32(d5)))
	ld = Fn28022(m, d4)
	a = m.M
	le = Fn11258(m, lc, d4, ld)
	a = m.M
	Y = le
bI:
	if Y == 0 {
		goto k
	}
	lf = *(*int32)(unsafe.Add(a, uint32(b)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = lf | 16
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if lg == 4 {
		goto bJ
	}
	li = Fn11642(m, Y, 0)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	d6 = li
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = d6
k:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bX == 23128364 {
		E = s
		goto l
	}
	if bX == 23128436 {
		E = s
		goto l
	}
	if bX == 23128400 {
		E = s
		goto l
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if d7 == 0 {
		E = s
		goto l
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+16))
	if d8 == 0 {
		E = s
		goto l
	}
	d9 = 8484688
	ea = 8779070
	lk = *(*int32)(unsafe.Add(a, uint32(d8)+8))
	ll = Fn28022(m, d9)
	a = m.M
	eb = Fn11258(m, lk, d9, ll)
	a = m.M
	if eb == 0 {
		goto bL
	}
	lm = *(*int32)(unsafe.Add(a, uint32(eb)))
	ln = Fn28022(m, ea)
	a = m.M
	lo = Fn11258(m, lm, ea, ln)
	a = m.M
	bY = lo
bM:
	if bY == 0 {
		E = s
		goto l
	}
	lp = Fn11668(m, bY)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	if lp != 0 {
		goto bN
	}
	ec = s
bO:
	E = ec
l:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bZ == 23128364 {
		goto e
	}
	if bZ == 23128436 {
		goto e
	}
	if bZ == 23128400 {
		goto e
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if ed == 0 {
		goto e
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+16))
	if ee == 0 {
		goto J
	}
	ef = 8484688
	eg = 8835953
	lr = *(*int32)(unsafe.Add(a, uint32(ee)+8))
	ls = Fn28022(m, ef)
	a = m.M
	eh = Fn11258(m, lr, ef, ls)
	a = m.M
	if eh == 0 {
		goto bP
	}
	lt = *(*int32)(unsafe.Add(a, uint32(eh)))
	lu = Fn28022(m, eg)
	a = m.M
	lv = Fn11258(m, lt, eg, lu)
	a = m.M
	Z = lv
bQ:
	if Z == 0 {
		goto J
	}
	lw = *(*int32)(unsafe.Add(a, uint32(b)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = lw | 2
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if lx == 4 {
		goto bR
	}
	lz = Fn11642(m, Z, 0)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	ei = lz
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ei
J:
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if ej == 0 {
		goto e
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+16))
	if ek == 0 {
		goto K
	}
	el = 8484688
	em = 8702673
	lB = *(*int32)(unsafe.Add(a, uint32(ek)+8))
	lC = Fn28022(m, el)
	a = m.M
	en = Fn11258(m, lB, el, lC)
	a = m.M
	if en == 0 {
		goto bT
	}
	lD = *(*int32)(unsafe.Add(a, uint32(en)))
	lE = Fn28022(m, em)
	a = m.M
	lF = Fn11258(m, lD, em, lE)
	a = m.M
	aa = lF
bU:
	if aa == 0 {
		goto K
	}
	lG = *(*int32)(unsafe.Add(a, uint32(b)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = lG | 8
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if lH == 4 {
		goto bV
	}
	lJ = Fn11642(m, aa, 0)
	a = m.M
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	eo = lJ
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = eo
K:
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if ep == 0 {
		goto e
	}
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+16))
	if eq == 0 {
		goto e
	}
	er = 8484688
	es = 8469990
	lL = *(*int32)(unsafe.Add(a, uint32(eq)+8))
	lM = Fn28022(m, er)
	a = m.M
	et = Fn11258(m, lL, er, lM)
	a = m.M
	if et == 0 {
		goto bX
	}
	lN = *(*int32)(unsafe.Add(a, uint32(et)))
	lO = Fn28022(m, es)
	a = m.M
	lP = Fn11258(m, lN, es, lO)
	a = m.M
	ab = lP
bY:
	if ab == 0 {
		goto e
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+320))
	eu = 4
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = lQ | eu
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+8)))
	if lR == eu {
		goto bZ
	}
	lT = Fn11642(m, ab, 0)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	ev = lT
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = ev
e:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(b)+64)))
	lV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if lV == 23128364 {
		goto b1
	}
	b0 = 6
b2:
	lW = *(*int32)(unsafe.Add(a, uint32(l3)))
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	ac = lX << 29 >> 31 & aL
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+432)))
	lY = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if lY != 0 {
		goto b3
	}
	t = 0
b4:
	lZ = m.G0
	c = lZ - 128
	m.G0 = c
	l4 = Fn8972(m, X, b0, c+124, ac)
	a = m.M
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	if l4 == 0 {
		goto b5
	}
	if aP == 0 {
		b3 = aI
		goto L
	}
	qK = *(*int64)(unsafe.Add(a, uint32(aP)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = qL
	b2 = c + 88
	l6 = m.G0
	ad = l6 - 16
	m.G0 = ad
	if b2 != 0 {
		goto b6
	}
b7:
	m.G0 = ad + 16
	qM = *(*int64)(unsafe.Add(a, uint32(c)+104))
	qN = *(*int64)(unsafe.Add(a, uint32(c)+88))
	ka = qM + qN
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = ka
	qO = *(*int64)(unsafe.Add(a, uint32(c)+96))
	qP = *(*int64)(unsafe.Add(a, uint32(c)+112))
	dy = qO + qP
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = dy
	ew = c + 104
	if dy < 1000000 {
		b3 = ew
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = ka + 1
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = dy - 1000000
	b3 = ew
L:
	ex = *(*int32)(unsafe.Add(a, uint32(c)+124))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	if ey == 0 {
		goto M
	}
	ez = 32
	b4 = 4
	eA = c + ez
	h = eA | b4
	i = eA | 8
	b5 = ex + b4
	z = T
	J = ey
b8:
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	switch eB - 1 {
	case 0:
		goto b9
	case 1:
		goto ca
	default:
		bw = z
	}
A:
	iu = *(*int32)(unsafe.Add(a, uint32(b5)))
	if iu != 0 {
		b5 = b5 + 4
		z = bw
		J = iu
		goto b8
	}
M:
	cY = -1
cb:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if bx == 0 {
		by = cY
		goto N
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bx)))
	if iv != 0 {
		goto cc
	}
cd:
	Fn9443(m, bx)
	a = m.M
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	by = cY
N:
	m.G0 = c + 128
	*(*int32)(unsafe.Add(a, uint32(x))) = by
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l3)+68)) = n3
	Fn9443(m, X)
	a = m.M
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	iy = -1
	if by == iy {
		goto ce
	}
	c0 = 0
cf:
	if T == 0 {
		U = c0
		goto O
	}
	Fn9443(m, T)
	a = m.M
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	U = c0
O:
	if U < 0 {
		H = U
		goto f
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if n6 != 4 {
		H = U
		goto f
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if n7 != 26 {
		H = U
		goto f
	}
	H = 1
f:
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = H
	bH = 0
	goto w
bt:
	if bO == 23128400 {
		goto cg
	}
	dD = 5
ch:
	aJ = Fn12011(m, 3, dD)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ == -1 {
		goto ci
	}
	dF = 0
	base.MemoryFill(m, b - -64, dF, int32(112))
	ko = 3
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(ko)
	bP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if bQ == dF {
		goto cj
	}
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if kp != 0 {
		goto ck
	}
	aK = 108
cl:
	if uint32(bQ) <= uint32(aK) {
		W = bQ
		bR = aJ
		bS = bP
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	dG = 0
	Fn9221(m, l0, dG, 8, dG, 19, 8909862, b)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	kr = *(*int32)(unsafe.Add(a, uint32(x)))
	ks = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	kt = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	W = ks
	bR = kr
	bS = kt
P:
	if W != 0 {
		goto cm
	}
cn:
	ku = *(*int32)(unsafe.Add(a, uint32(l3)))
	kv = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	dH = 60
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	kx = Fn8973(m, bR, b - -64, W+2, base.B2i32(ku == 4), kv, (l3+dH)&(kw<<29>>31), b+dH)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	kz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l3)+68)) = kz
	U = kx
	goto O
cg:
	dD = 6
	goto ch
a:
	return 0
ci:
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if kl&4 != 0 {
		goto co
	}
cp:
	H = -1
	goto f
co:
	dE = 0
	km = Fn11854(m, dE, 8484202, dE)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+60)) = km
	goto cp
cj:
	W = 0
	bR = aJ
	bS = bP
	goto P
ck:
	aK = 107
	goto cl
cm:
	base.MemoryCopy(m, b - -64 | 2, bS, W)
	goto cn
bu:
	H = -1
	goto f
bv:
	Fn9443(m, X)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	H = -1
	goto f
bw:
	aM = 0
	goto bx
by:
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if kN&4 != 0 {
		goto cq
	}
cr:
	Fn9443(m, X)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	H = -1
	goto f
cq:
	dN = 0
	kO = Fn11854(m, dN, 9221445, dN)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = kO
	goto cr
bz:
	bT = 0
	goto bA
bB:
	dU = 5
	goto bC
bD:
	bV = 0
	goto bE
bF:
	d0 = y | 32
	goto bG
bH:
	Y = 0
	goto bI
bJ:
	lh = *(*int32)(unsafe.Add(a, uint32(Y)))
	d6 = lh
	goto bK
bL:
	bY = 0
	goto bM
bN:
	ec = s | 128
	goto bO
bP:
	Z = 0
	goto bQ
bR:
	ly = *(*int32)(unsafe.Add(a, uint32(Z)))
	ei = ly
	goto bS
bT:
	aa = 0
	goto bU
bV:
	lI = *(*int32)(unsafe.Add(a, uint32(aa)))
	eo = lI
	goto bW
bX:
	ab = 0
	goto bY
bZ:
	lS = *(*int32)(unsafe.Add(a, uint32(ab)))
	ev = lS
	goto b0
b1:
	b0 = 5
	goto b2
b3:
	t = b + 320
	goto b4
b5:
	by = -1
	goto N
b6:
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 0
	l7 = Fn27780(m, 0, 1000, ad+8)
	a = m.M
	j7 = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	j8 = 1000000000
	j9 = base.I64_div_u_s(j7, j8)
	*(*int64)(unsafe.Add(a, uint32(b2))) = j9
	l8 = base.I32_div_u_s(base.I32_wrap_i64(j7-j9*j8), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(b2)+8)) = base.I64_extend_i32_u(l8)
	goto b7
cs:
	n0 = Fn12030(m, g)
	a = m.M
	goto M
Q:
	goto cs
r:
	g = Fn12011(m, eB, b0)
	a = m.M
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	if g == -1 {
		bw = f
		goto A
	}
	if f == 0 {
		goto B
	}
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bJ
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bJ
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bJ
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bJ
	mg = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if mg == 1 {
		goto ct
	}
	p = 0
	mR = m.G0
	B = mR - 16
	switch int32(1) {
	case 0:
		goto cu
	case 1:
		goto cv
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = 5
	Q = -1
m:
	if Q != 1 {
		goto R
	}
	id = 32
cw:
	nr = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(nr)
	ie = 8
	ns = (b1<<(uint(ie)%32) | int32(uint32(b1)>>(uint(ie)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+34)) = uint16(ns)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1
	nt = Fn12023(m, g, 0, 24, c+28, 4)
	a = m.M
	nu = Fn12015(m, g, c+32, id)
	a = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	if nu == 0 {
		goto B
	}
	ig = *(*int32)(unsafe.Add(a, _consts[15]))
	ih = *(*int32)(unsafe.Add(a, _consts[16]))
	if ih == 0 {
		goto cx
	}
	ij = ih
cy:
	if uint32(ig) <= 76 {
		goto cz
	}
	ik = 0
cA:
	nw = int32(*(*uint16)(unsafe.Add(a, uint32(ik<<1)+uint32(_consts[17]))))
	nx = *(*int32)(unsafe.Add(a, uint32(ij)+20))
	ny = Fn27883(m, nw+24459168, nx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ny
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	Fn8929(m, 0, 2, 8575651, c)
	a = m.M
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
B:
	if ac == 0 {
		goto S
	}
	aw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aw == 0 {
		goto S
	}
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+4)))
	if nC&64 != 0 {
		goto T
	}
	nD = *(*int32)(unsafe.Add(a, uint32(aw)))
	im = nD - 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = im
	if im != 0 {
		goto T
	}
	Fn9443(m, aw)
	a = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
T:
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
S:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 1
	if E&b4 != 0 {
		goto cB
	}
cC:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 1
	if E&ez != 0 {
		goto cD
	}
cE:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 1
	if E&128 != 0 {
		goto cF
	}
cG:
	if t == 0 {
		goto U
	}
	in = *(*int32)(unsafe.Add(a, uint32(t)))
	if in&16 != 0 {
		goto cH
	}
	cT = in
cI:
	if cT&2 != 0 {
		goto cJ
	}
	cU = cT
cK:
	if cU&8 != 0 {
		goto cL
	}
	cV = cU
cM:
	if cV&4 != 0 {
		goto cN
	}
	cW = cV
cO:
	if cW&32 != 0 {
		goto cP
	}
	it = cW
cQ:
	if it&64 == 0 {
		goto U
	}
	nT = Fn12023(m, g, 2147483647, 7, t+16, 4)
	a = m.M
U:
	nU = Fn8973(m, g, J, aQ, base.B2i32(lW == 4), b3, ac, b+60)
	a = m.M
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	if nU != -1 {
		cY = g
		goto cb
	}
	if aP == 0 {
		goto V
	}
	cX = c + 72
	nW = m.G0
	ax = nW - 16
	m.G0 = ax
	if cX != 0 {
		goto cR
	}
cS:
	m.G0 = ax + 16
	dz = *(*int64)(unsafe.Add(a, uint32(c)+72))
	dA = *(*int64)(unsafe.Add(a, uint32(c)+88))
	if dz == dA {
		goto cT
	}
	if dA <= dz {
		goto Q
	}
	qQ = *(*int64)(unsafe.Add(a, uint32(c)+96))
	qR = *(*int64)(unsafe.Add(a, uint32(c)+80))
	kg = qR
	kh = qQ
cU:
	bK = kh - kg
	if bK < 0 {
		goto cV
	}
	dB = bK
cW:
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = dB
	dC = dA + bK>>63 - dz
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = dC
	if 0 <= dC {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = dB - 1000000
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = dC + 1
V:
	nZ = Fn12030(m, g)
	a = m.M
	bw = f
	goto A
b9:
	eG = 8
	mb = (aO<<(uint(eG)%32) | int32(uint32(aO)>>(uint(eG)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(J)+2)) = uint16(mb)
	b6 = 16
	if z == 0 {
		goto W
	}
	eH = 58
	eI = Fn28014(m, z, eH)
	a = m.M
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	if mc == eH {
		goto cX
	}
	eJ = 0
cY:
	if eJ != 0 {
		goto W
	}
	md = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if md != 48 {
		f = z
		aQ = b6
		goto r
	}
	me = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if me != 0 {
		f = z
		aQ = b6
		goto r
	}
W:
	f = 0
	aQ = b6
	goto r
ca:
	if z != 0 {
		goto cZ
	}
c0:
	eF = 8
	ma = (aO<<(uint(eF)%32) | int32(uint32(aO)>>(uint(eF)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(J)+2)) = uint16(ma)
	f = z
	aQ = 32
	goto r
cZ:
	eC = 58
	eD = Fn28014(m, z, eC)
	a = m.M
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	if l9 == eC {
		goto c1
	}
	eE = 0
c2:
	if eE == 0 {
		bw = z
		goto A
	}
	goto c0
c1:
	eE = eD
	goto c2
cX:
	eJ = eI
	goto cY
R:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1
	il = 0
	nA = Fn12023(m, g, il, 24, c+28, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	Fn8929(m, il, 2, 8570979, c+16)
	a = m.M
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	goto B
ct:
	j = 0
	mh = m.G0
	A = mh - 16
	switch j {
	case 0:
		goto c3
	case 1:
		goto c4
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = 5
	N = -1
n:
	if N != 1 {
		goto R
	}
	id = 16
	goto cw
b:
	N = d
	goto n
c4:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ff == 58 {
		goto c5
	}
	fg = f
c6:
	u = 0
	F = fg
	cf = ff
	K = -1
c7:
	fh = 0
	if base.B2i32(cf&255 == 58)&base.B2i32(K < fh) == fh {
		goto c8
	}
	ch = 1
	fo = 0
	*(*uint16)(unsafe.Add(a, uint32(A|u&7<<(uint(ch)%32)))) = uint16(fo)
	fp = F + ch
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if fq == fo {
		goto c9
	}
	if u != 7 {
		fV = fq
		fW = fp
		fX = u
		goto X
	}
da:
	N = 0
	goto n
c3:
	eK = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	b7 = eK - 48
	if 9 < uint32(b7) {
		d = j
		goto b
	}
	eL = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if 9 < uint32(eL-48) {
		goto db
	}
	if eK == 48 {
		d = j
		goto b
	}
	mi = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	eM = 48
	aR = mi - eM
	ae = 10
	eN = b7*ae + eL - eM
	mj = base.B2i32(uint32(aR) < uint32(ae))
	if uint32(aR) < uint32(ae) {
		goto dc
	}
	b8 = eN
dd:
	if 255 < uint32(b8) {
		d = j
		goto b
	}
	if uint32(aR) < uint32(ae) {
		goto de
	}
	eO = 2
df:
	eP = b8
	eQ = eO
dg:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(eP)
	aS = f + eQ
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if mk != 46 {
		d = j
		goto b
	}
	eR = aS + 1
	eS = int32(*(*int8)(unsafe.Add(a, uint32(eR))))
	b9 = eS - 48
	if 9 < uint32(b9) {
		d = j
		goto b
	}
	eT = int32(*(*int8)(unsafe.Add(a, uint32(aS)+2)))
	if 9 < uint32(eT-48) {
		goto dh
	}
	if eS == 48 {
		d = j
		goto b
	}
	ml = int32(*(*int8)(unsafe.Add(a, uint32(aS)+3)))
	eU = 48
	aT = ml - eU
	af = 10
	eV = b9*af + eT - eU
	mm = base.B2i32(uint32(aT) < uint32(af))
	if uint32(aT) < uint32(af) {
		goto di
	}
	ca = eV
dj:
	if 255 < uint32(ca) {
		d = j
		goto b
	}
	if uint32(aT) < uint32(af) {
		goto dk
	}
	eW = 2
dl:
	eX = ca
	eY = eW
dm:
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(eX)
	aU = eY + eR
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if mn != 46 {
		d = j
		goto b
	}
	eZ = aU + 1
	e0 = int32(*(*int8)(unsafe.Add(a, uint32(eZ))))
	cb = e0 - 48
	if 9 < uint32(cb) {
		d = j
		goto b
	}
	e1 = int32(*(*int8)(unsafe.Add(a, uint32(aU)+2)))
	if 9 < uint32(e1-48) {
		goto dn
	}
	if e0 == 48 {
		d = j
		goto b
	}
	mo = int32(*(*int8)(unsafe.Add(a, uint32(aU)+3)))
	e2 = 48
	aV = mo - e2
	ag = 10
	e3 = cb*ag + e1 - e2
	mp = base.B2i32(uint32(aV) < uint32(ag))
	if uint32(aV) < uint32(ag) {
		goto do
	}
	cc = e3
dp:
	if 255 < uint32(cc) {
		d = j
		goto b
	}
	if uint32(aV) < uint32(ag) {
		goto dq
	}
	e4 = 2
dr:
	e5 = cc
	e6 = e4
ds:
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(e5)
	aW = e6 + eZ
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if mq != 46 {
		d = j
		goto b
	}
	e7 = aW + 1
	e8 = int32(*(*int8)(unsafe.Add(a, uint32(e7))))
	cd = e8 - 48
	if 9 < uint32(cd) {
		d = j
		goto b
	}
	e9 = int32(*(*int8)(unsafe.Add(a, uint32(aW)+2)))
	if uint32(e9-48) <= 9 {
		goto dt
	}
	fd = cd
	fe = 1
du:
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(fd)
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(e7+fe))))
	N = base.B2i32(mt == 0)
	goto n
db:
	eP = b7
	eQ = 1
	goto dg
dc:
	b8 = aR + eN*ae
	goto dd
de:
	eO = 3
	goto df
dh:
	eX = b9
	eY = 1
	goto dm
di:
	ca = aT + eV*af
	goto dj
dk:
	eW = 3
	goto dl
dn:
	e5 = cb
	e6 = 1
	goto ds
do:
	cc = aV + e3*ag
	goto dp
dq:
	e4 = 3
	goto dr
dt:
	if e8 == 48 {
		d = j
		goto b
	}
	mr = int32(*(*int8)(unsafe.Add(a, uint32(aW)+3)))
	fa = 48
	aX = mr - fa
	ah = 10
	fb = cd*ah + e9 - fa
	ms = base.B2i32(uint32(aX) < uint32(ah))
	if uint32(aX) < uint32(ah) {
		goto dv
	}
	ce = fb
dw:
	if 255 < uint32(ce) {
		d = j
		goto b
	}
	if uint32(aX) < uint32(ah) {
		goto dx
	}
	fc = 2
dy:
	fd = ce
	fe = fc
	goto du
dv:
	ce = aX + fb*ah
	goto dw
dx:
	fc = 3
	goto dy
c5:
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if mu == 58 {
		fg = f + 1
		goto c6
	}
	N = 0
	goto n
dz:
	o = 0
	fY = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	cn = fY - 48
	if 9 < uint32(cn) {
		d = o
		goto b
	}
	fZ = int32(*(*int8)(unsafe.Add(a, uint32(L)+1)))
	if 9 < uint32(fZ-48) {
		goto dA
	}
	if fY == 48 {
		d = o
		goto b
	}
	mF = int32(*(*int8)(unsafe.Add(a, uint32(L)+2)))
	f0 = 48
	a4 = mF - f0
	aj = 10
	f1 = cn*aj + fZ - f0
	mG = base.B2i32(uint32(a4) < uint32(aj))
	if uint32(a4) < uint32(aj) {
		goto dB
	}
	co = f1
dC:
	if 255 < uint32(co) {
		d = o
		goto b
	}
	if uint32(a4) < uint32(aj) {
		goto dD
	}
	f2 = 2
dE:
	f3 = co
	f4 = f2
dF:
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(f3)
	a5 = L + f4
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if mH != 46 {
		d = o
		goto b
	}
	f5 = a5 + 1
	f6 = int32(*(*int8)(unsafe.Add(a, uint32(f5))))
	cp = f6 - 48
	if 9 < uint32(cp) {
		d = o
		goto b
	}
	f7 = int32(*(*int8)(unsafe.Add(a, uint32(a5)+2)))
	if 9 < uint32(f7-48) {
		goto dG
	}
	if f6 == 48 {
		d = o
		goto b
	}
	mI = int32(*(*int8)(unsafe.Add(a, uint32(a5)+3)))
	f8 = 48
	a6 = mI - f8
	ak = 10
	f9 = cp*ak + f7 - f8
	mJ = base.B2i32(uint32(a6) < uint32(ak))
	if uint32(a6) < uint32(ak) {
		goto dH
	}
	cq = f9
dI:
	if 255 < uint32(cq) {
		d = o
		goto b
	}
	if uint32(a6) < uint32(ak) {
		goto dJ
	}
	ga = 2
dK:
	gb = cq
	gc = ga
dL:
	*(*uint8)(unsafe.Add(a, uint32(h)+13)) = uint8(gb)
	a7 = gc + f5
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if mK != 46 {
		d = o
		goto b
	}
	gd = a7 + 1
	ge = int32(*(*int8)(unsafe.Add(a, uint32(gd))))
	cr = ge - 48
	if 9 < uint32(cr) {
		d = o
		goto b
	}
	gf = int32(*(*int8)(unsafe.Add(a, uint32(a7)+2)))
	if 9 < uint32(gf-48) {
		goto dM
	}
	if ge == 48 {
		d = o
		goto b
	}
	mL = int32(*(*int8)(unsafe.Add(a, uint32(a7)+3)))
	gg = 48
	a8 = mL - gg
	al = 10
	gh = cr*al + gf - gg
	mM = base.B2i32(uint32(a8) < uint32(al))
	if uint32(a8) < uint32(al) {
		goto dN
	}
	cs = gh
dO:
	if 255 < uint32(cs) {
		d = o
		goto b
	}
	if uint32(a8) < uint32(al) {
		goto dP
	}
	gi = 2
dQ:
	gj = cs
	gk = gi
dR:
	*(*uint8)(unsafe.Add(a, uint32(h)+14)) = uint8(gj)
	a9 = gk + gd
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if mN != 46 {
		d = o
		goto b
	}
	gl = a9 + 1
	gm = int32(*(*int8)(unsafe.Add(a, uint32(gl))))
	ct = gm - 48
	if 9 < uint32(ct) {
		d = o
		goto b
	}
	gn = int32(*(*int8)(unsafe.Add(a, uint32(a9)+2)))
	if uint32(gn-48) <= 9 {
		goto dS
	}
	gs = ct
	gt = 1
dT:
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(gs)
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(gl+gt))))
	d = base.B2i32(mQ == 0)
	goto b
X:
	u = u + 1
	F = fW
	cf = fV
	K = fX
	goto c7
dU:
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+1)))
	fV = mE
	fW = ci + 1
	fX = K
	goto X
s:
	fN = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	k = 8
	mw = fN<<(uint(k)%32) | int32(uint32(fN)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(mw)
	fO = int32(*(*uint16)(unsafe.Add(a, uint32(A)+2)))
	mx = fO<<(uint(k)%32) | int32(uint32(fO)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(mx)
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(A)+4)))
	my = fP<<(uint(k)%32) | int32(uint32(fP)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(my)
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(A)+6)))
	mz = fQ<<(uint(k)%32) | int32(uint32(fQ)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(mz)
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(A)+8)))
	mA = fR<<(uint(k)%32) | int32(uint32(fR)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(mA)
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(A)+10)))
	mB = fS<<(uint(k)%32) | int32(uint32(fS)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(h)+10)) = uint16(mB)
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(A)+12)))
	mC = fT<<(uint(k)%32) | int32(uint32(fT)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(mC)
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(A)+14)))
	mD = fU<<(uint(k)%32) | int32(uint32(fU)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(h)+14)) = uint16(mD)
	if a3 == 0 {
		goto dz
	}
	N = 1
	goto n
Y:
	fH = 1
	cm = A + cl<<(uint(fH)%32)
	fI = (ai-cl)<<(uint(fH)%32) + 2
	if fI != 0 {
		goto dV
	}
dW:
	if 6 < ai {
		L = a1
		a3 = a2
		goto s
	}
	fJ = 1
	fK = 7 - ai
	if fK <= fJ {
		goto dX
	}
	fL = fK
dY:
	fM = fL << 1
	if fM == 0 {
		L = a1
		a3 = a2
		goto s
	}
	base.MemoryFill(m, cm, int32(0), fM)
	L = a1
	a3 = a2
	goto s
t:
	*(*uint16)(unsafe.Add(a, uint32(A|u&7<<1))) = uint16(aY)
	ci = F + aZ
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if a0 == 0 {
		goto dZ
	}
	cj = 0
	if u == 7 {
		d = cj
		goto b
	}
	if a0 == 58 {
		goto dU
	}
	if a0 != 46 {
		d = cj
		goto b
	}
	if base.B2i32(K < 0)&base.B2i32(uint32(u) <= 5) != 0 {
		d = cj
		goto b
	}
	fD = 1
	fE = u + fD
	mv = 0
	*(*uint16)(unsafe.Add(a, uint32(A|fE&7<<(uint(fD)%32)))) = uint16(mv)
	ck = fE
Z:
	fF = 0
	fG = base.B2i32(a0 == fF)
	if K < fF {
		L = F
		a3 = fG
		goto s
	}
	ai = ck
	a1 = F
	a2 = fG
	cl = K
	goto Y
aa:
	fs = 4
	ft = fr + cg<<(uint(fs)%32)
	fu = int32(*(*int8)(unsafe.Add(a, uint32(F)+2)))
	fv = fu - 48
	if 10 <= uint32(fv) {
		goto d0
	}
	fx = fv
d1:
	fy = ft<<(uint(fs)%32) + fx
	fz = int32(*(*int8)(unsafe.Add(a, uint32(F)+3)))
	fA = fz - 48
	if 10 <= uint32(fA) {
		goto d2
	}
	fC = fA
d3:
	aY = fy<<4 + fC
	aZ = 4
	goto t
d4:
	fr = fn - 87
	goto aa
c8:
	fi = base.I32_extend8_s(cf)
	fj = fi - 48
	if 10 <= uint32(fj) {
		goto d5
	}
	cg = fj
d6:
	fl = int32(*(*int8)(unsafe.Add(a, uint32(F)+1)))
	fm = fl - 48
	if uint32(fm) < 10 {
		fr = fm
		goto aa
	}
	fn = fl | 32
	if uint32(fn-97) <= 5 {
		goto d4
	}
	aY = cg
	aZ = 1
	goto t
d5:
	fk = fi | 32
	if 5 < uint32(fk-97) {
		goto da
	}
	cg = fk - 87
	goto d6
c9:
	ai = u
	a1 = fp
	a2 = ch
	cl = u
	goto Y
d7:
	aY = fy
	aZ = 3
	goto t
d8:
	aY = ft
	aZ = 2
	goto t
d0:
	fw = fu | 32
	if 5 < uint32(fw-97) {
		goto d8
	}
	fx = fw - 87
	goto d1
d2:
	fB = fz | 32
	if 5 < uint32(fB-97) {
		goto d7
	}
	fC = fB - 87
	goto d3
dZ:
	if 0 <= K {
		ck = u
		goto Z
	}
	if u == 7 {
		ck = u
		goto Z
	}
	N = 0
	goto n
dV:
	base.MemoryCopy(m, cm-ai<<1+14, cm, fI)
	goto dW
dX:
	fL = fJ
	goto dY
dA:
	f3 = cn
	f4 = 1
	goto dF
dB:
	co = a4 + f1*aj
	goto dC
dD:
	f2 = 3
	goto dE
dG:
	gb = cp
	gc = 1
	goto dL
dH:
	cq = a6 + f9*ak
	goto dI
dJ:
	ga = 3
	goto dK
dM:
	gj = cr
	gk = 1
	goto dR
dN:
	cs = a8 + gh*al
	goto dO
dP:
	gi = 3
	goto dQ
dS:
	if gm == 48 {
		d = o
		goto b
	}
	mO = int32(*(*int8)(unsafe.Add(a, uint32(a9)+3)))
	gp = 48
	ba = mO - gp
	am = 10
	gq = ct*am + gn - gp
	mP = base.B2i32(uint32(ba) < uint32(am))
	if uint32(ba) < uint32(am) {
		goto d9
	}
	cu = gq
ea:
	if 255 < uint32(cu) {
		d = o
		goto b
	}
	if uint32(ba) < uint32(am) {
		goto eb
	}
	gr = 2
ec:
	gs = cu
	gt = gr
	goto dT
d9:
	cu = ba + gq*am
	goto ea
eb:
	gr = 3
	goto ec
c:
	Q = e
	goto m
cv:
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if gZ == 58 {
		goto ed
	}
	g0 = f
ee:
	v = 0
	G = g0
	cD = gZ
	O = -1
ef:
	g1 = 0
	if base.B2i32(cD&255 == 58)&base.B2i32(O < g1) == g1 {
		goto eg
	}
	cF = 1
	g8 = 0
	*(*uint16)(unsafe.Add(a, uint32(B|v&7<<(uint(cF)%32)))) = uint16(g8)
	g9 = G + cF
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if ha == g8 {
		goto eh
	}
	if v != 7 {
		hF = ha
		hG = g9
		hH = v
		goto ab
	}
ei:
	Q = 0
	goto m
cu:
	gu = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	cv = gu - 48
	if 9 < uint32(cv) {
		e = p
		goto c
	}
	gv = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if 9 < uint32(gv-48) {
		goto ej
	}
	if gu == 48 {
		e = p
		goto c
	}
	mS = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	gw = 48
	bb = mS - gw
	an = 10
	gx = cv*an + gv - gw
	mT = base.B2i32(uint32(bb) < uint32(an))
	if uint32(bb) < uint32(an) {
		goto ek
	}
	cw = gx
el:
	if 255 < uint32(cw) {
		e = p
		goto c
	}
	if uint32(bb) < uint32(an) {
		goto em
	}
	gy = 2
en:
	gz = cw
	gA = gy
eo:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(gz)
	bc = f + gA
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if mU != 46 {
		e = p
		goto c
	}
	gB = bc + 1
	gC = int32(*(*int8)(unsafe.Add(a, uint32(gB))))
	cx = gC - 48
	if 9 < uint32(cx) {
		e = p
		goto c
	}
	gD = int32(*(*int8)(unsafe.Add(a, uint32(bc)+2)))
	if 9 < uint32(gD-48) {
		goto ep
	}
	if gC == 48 {
		e = p
		goto c
	}
	mV = int32(*(*int8)(unsafe.Add(a, uint32(bc)+3)))
	gE = 48
	bd = mV - gE
	ao = 10
	gF = cx*ao + gD - gE
	mW = base.B2i32(uint32(bd) < uint32(ao))
	if uint32(bd) < uint32(ao) {
		goto eq
	}
	cy = gF
er:
	if 255 < uint32(cy) {
		e = p
		goto c
	}
	if uint32(bd) < uint32(ao) {
		goto es
	}
	gG = 2
et:
	gH = cy
	gI = gG
eu:
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(gH)
	be = gI + gB
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if mX != 46 {
		e = p
		goto c
	}
	gJ = be + 1
	gK = int32(*(*int8)(unsafe.Add(a, uint32(gJ))))
	cz = gK - 48
	if 9 < uint32(cz) {
		e = p
		goto c
	}
	gL = int32(*(*int8)(unsafe.Add(a, uint32(be)+2)))
	if 9 < uint32(gL-48) {
		goto ev
	}
	if gK == 48 {
		e = p
		goto c
	}
	mY = int32(*(*int8)(unsafe.Add(a, uint32(be)+3)))
	gM = 48
	bf = mY - gM
	ap = 10
	gN = cz*ap + gL - gM
	mZ = base.B2i32(uint32(bf) < uint32(ap))
	if uint32(bf) < uint32(ap) {
		goto ew
	}
	cA = gN
ex:
	if 255 < uint32(cA) {
		e = p
		goto c
	}
	if uint32(bf) < uint32(ap) {
		goto ey
	}
	gO = 2
ez:
	gP = cA
	gQ = gO
eA:
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(gP)
	bg = gQ + gJ
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if m0 != 46 {
		e = p
		goto c
	}
	gR = bg + 1
	gS = int32(*(*int8)(unsafe.Add(a, uint32(gR))))
	cB = gS - 48
	if 9 < uint32(cB) {
		e = p
		goto c
	}
	gT = int32(*(*int8)(unsafe.Add(a, uint32(bg)+2)))
	if uint32(gT-48) <= 9 {
		goto eB
	}
	gX = cB
	gY = 1
eC:
	*(*uint8)(unsafe.Add(a, uint32(i)+3)) = uint8(gX)
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(gR+gY))))
	Q = base.B2i32(m3 == 0)
	goto m
ej:
	gz = cv
	gA = 1
	goto eo
ek:
	cw = bb + gx*an
	goto el
em:
	gy = 3
	goto en
ep:
	gH = cx
	gI = 1
	goto eu
eq:
	cy = bd + gF*ao
	goto er
es:
	gG = 3
	goto et
ev:
	gP = cz
	gQ = 1
	goto eA
ew:
	cA = bf + gN*ap
	goto ex
ey:
	gO = 3
	goto ez
eB:
	if gS == 48 {
		e = p
		goto c
	}
	m1 = int32(*(*int8)(unsafe.Add(a, uint32(bg)+3)))
	gU = 48
	bh = m1 - gU
	aq = 10
	gV = cB*aq + gT - gU
	m2 = base.B2i32(uint32(bh) < uint32(aq))
	if uint32(bh) < uint32(aq) {
		goto eD
	}
	cC = gV
eE:
	if 255 < uint32(cC) {
		e = p
		goto c
	}
	if uint32(bh) < uint32(aq) {
		goto eF
	}
	gW = 2
eG:
	gX = cC
	gY = gW
	goto eC
eD:
	cC = bh + gV*aq
	goto eE
eF:
	gW = 3
	goto eG
ed:
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if m4 == 58 {
		g0 = f + 1
		goto ee
	}
	Q = 0
	goto m
eH:
	q = 0
	hI = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	cL = hI - 48
	if 9 < uint32(cL) {
		e = q
		goto c
	}
	hJ = int32(*(*int8)(unsafe.Add(a, uint32(P)+1)))
	if 9 < uint32(hJ-48) {
		goto eI
	}
	if hI == 48 {
		e = q
		goto c
	}
	nf = int32(*(*int8)(unsafe.Add(a, uint32(P)+2)))
	hK = 48
	bo = nf - hK
	as = 10
	hL = cL*as + hJ - hK
	ng = base.B2i32(uint32(bo) < uint32(as))
	if uint32(bo) < uint32(as) {
		goto eJ
	}
	cM = hL
eK:
	if 255 < uint32(cM) {
		e = q
		goto c
	}
	if uint32(bo) < uint32(as) {
		goto eL
	}
	hM = 2
eM:
	hN = cM
	hO = hM
eN:
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(hN)
	bp = P + hO
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if nh != 46 {
		e = q
		goto c
	}
	hP = bp + 1
	hQ = int32(*(*int8)(unsafe.Add(a, uint32(hP))))
	cN = hQ - 48
	if 9 < uint32(cN) {
		e = q
		goto c
	}
	hR = int32(*(*int8)(unsafe.Add(a, uint32(bp)+2)))
	if 9 < uint32(hR-48) {
		goto eO
	}
	if hQ == 48 {
		e = q
		goto c
	}
	ni = int32(*(*int8)(unsafe.Add(a, uint32(bp)+3)))
	hS = 48
	bq = ni - hS
	at = 10
	hT = cN*at + hR - hS
	nj = base.B2i32(uint32(bq) < uint32(at))
	if uint32(bq) < uint32(at) {
		goto eP
	}
	cO = hT
eQ:
	if 255 < uint32(cO) {
		e = q
		goto c
	}
	if uint32(bq) < uint32(at) {
		goto eR
	}
	hU = 2
eS:
	hV = cO
	hW = hU
eT:
	*(*uint8)(unsafe.Add(a, uint32(i)+13)) = uint8(hV)
	br = hW + hP
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if nk != 46 {
		e = q
		goto c
	}
	hX = br + 1
	hY = int32(*(*int8)(unsafe.Add(a, uint32(hX))))
	cP = hY - 48
	if 9 < uint32(cP) {
		e = q
		goto c
	}
	hZ = int32(*(*int8)(unsafe.Add(a, uint32(br)+2)))
	if 9 < uint32(hZ-48) {
		goto eU
	}
	if hY == 48 {
		e = q
		goto c
	}
	nl = int32(*(*int8)(unsafe.Add(a, uint32(br)+3)))
	h0 = 48
	bs = nl - h0
	au = 10
	h1 = cP*au + hZ - h0
	nm = base.B2i32(uint32(bs) < uint32(au))
	if uint32(bs) < uint32(au) {
		goto eV
	}
	cQ = h1
eW:
	if 255 < uint32(cQ) {
		e = q
		goto c
	}
	if uint32(bs) < uint32(au) {
		goto eX
	}
	h2 = 2
eY:
	h3 = cQ
	h4 = h2
eZ:
	*(*uint8)(unsafe.Add(a, uint32(i)+14)) = uint8(h3)
	bt = h4 + hX
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if nn != 46 {
		e = q
		goto c
	}
	h5 = bt + 1
	h6 = int32(*(*int8)(unsafe.Add(a, uint32(h5))))
	cR = h6 - 48
	if 9 < uint32(cR) {
		e = q
		goto c
	}
	h7 = int32(*(*int8)(unsafe.Add(a, uint32(bt)+2)))
	if uint32(h7-48) <= 9 {
		goto e0
	}
	ib = cR
	ic = 1
e1:
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(ib)
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(h5+ic))))
	e = base.B2i32(nq == 0)
	goto c
ab:
	v = v + 1
	G = hG
	cD = hF
	O = hH
	goto ef
e2:
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+1)))
	hF = ne
	hG = cG + 1
	hH = O
	goto ab
u:
	hx = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	l = 8
	m6 = hx<<(uint(l)%32) | int32(uint32(hx)>>(uint(l)%32))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(m6)
	hy = int32(*(*uint16)(unsafe.Add(a, uint32(B)+2)))
	m7 = hy<<(uint(l)%32) | int32(uint32(hy)>>(uint(l)%32))
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(m7)
	hz = int32(*(*uint16)(unsafe.Add(a, uint32(B)+4)))
	m8 = hz<<(uint(l)%32) | int32(uint32(hz)>>(uint(l)%32))
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(m8)
	hA = int32(*(*uint16)(unsafe.Add(a, uint32(B)+6)))
	m9 = hA<<(uint(l)%32) | int32(uint32(hA)>>(uint(l)%32))
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(m9)
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(B)+8)))
	na = hB<<(uint(l)%32) | int32(uint32(hB)>>(uint(l)%32))
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(na)
	hC = int32(*(*uint16)(unsafe.Add(a, uint32(B)+10)))
	nb = hC<<(uint(l)%32) | int32(uint32(hC)>>(uint(l)%32))
	*(*uint16)(unsafe.Add(a, uint32(i)+10)) = uint16(nb)
	hD = int32(*(*uint16)(unsafe.Add(a, uint32(B)+12)))
	nc = hD<<(uint(l)%32) | int32(uint32(hD)>>(uint(l)%32))
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(nc)
	hE = int32(*(*uint16)(unsafe.Add(a, uint32(B)+14)))
	nd = hE<<(uint(l)%32) | int32(uint32(hE)>>(uint(l)%32))
	*(*uint16)(unsafe.Add(a, uint32(i)+14)) = uint16(nd)
	if bn == 0 {
		goto eH
	}
	Q = 1
	goto m
ac:
	hr = 1
	cK = B + cJ<<(uint(hr)%32)
	hs = (ar-cJ)<<(uint(hr)%32) + 2
	if hs != 0 {
		goto e3
	}
e4:
	if 6 < ar {
		P = bl
		bn = bm
		goto u
	}
	ht = 1
	hu = 7 - ar
	if hu <= ht {
		goto e5
	}
	hv = hu
e6:
	hw = hv << 1
	if hw == 0 {
		P = bl
		bn = bm
		goto u
	}
	base.MemoryFill(m, cK, int32(0), hw)
	P = bl
	bn = bm
	goto u
v:
	*(*uint16)(unsafe.Add(a, uint32(B|v&7<<1))) = uint16(bi)
	cG = G + bj
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	if bk == 0 {
		goto e7
	}
	cH = 0
	if v == 7 {
		e = cH
		goto c
	}
	if bk == 58 {
		goto e2
	}
	if bk != 46 {
		e = cH
		goto c
	}
	if base.B2i32(O < 0)&base.B2i32(uint32(v) <= 5) != 0 {
		e = cH
		goto c
	}
	hn = 1
	ho = v + hn
	m5 = 0
	*(*uint16)(unsafe.Add(a, uint32(B|ho&7<<(uint(hn)%32)))) = uint16(m5)
	cI = ho
ad:
	hp = 0
	hq = base.B2i32(bk == hp)
	if O < hp {
		P = G
		bn = hq
		goto u
	}
	ar = cI
	bl = G
	bm = hq
	cJ = O
	goto ac
ae:
	hc = 4
	hd = hb + cE<<(uint(hc)%32)
	he = int32(*(*int8)(unsafe.Add(a, uint32(G)+2)))
	hf = he - 48
	if 10 <= uint32(hf) {
		goto e8
	}
	hh = hf
e9:
	hi = hd<<(uint(hc)%32) + hh
	hj = int32(*(*int8)(unsafe.Add(a, uint32(G)+3)))
	hk = hj - 48
	if 10 <= uint32(hk) {
		goto fa
	}
	hm = hk
fb:
	bi = hi<<4 + hm
	bj = 4
	goto v
fc:
	hb = g7 - 87
	goto ae
eg:
	g2 = base.I32_extend8_s(cD)
	g3 = g2 - 48
	if 10 <= uint32(g3) {
		goto fd
	}
	cE = g3
fe:
	g5 = int32(*(*int8)(unsafe.Add(a, uint32(G)+1)))
	g6 = g5 - 48
	if uint32(g6) < 10 {
		hb = g6
		goto ae
	}
	g7 = g5 | 32
	if uint32(g7-97) <= 5 {
		goto fc
	}
	bi = cE
	bj = 1
	goto v
fd:
	g4 = g2 | 32
	if 5 < uint32(g4-97) {
		goto ei
	}
	cE = g4 - 87
	goto fe
eh:
	ar = v
	bl = g9
	bm = cF
	cJ = v
	goto ac
ff:
	bi = hi
	bj = 3
	goto v
fg:
	bi = hd
	bj = 2
	goto v
e8:
	hg = he | 32
	if 5 < uint32(hg-97) {
		goto fg
	}
	hh = hg - 87
	goto e9
fa:
	hl = hj | 32
	if 5 < uint32(hl-97) {
		goto ff
	}
	hm = hl - 87
	goto fb
e7:
	if 0 <= O {
		cI = v
		goto ad
	}
	if v == 7 {
		cI = v
		goto ad
	}
	Q = 0
	goto m
e3:
	base.MemoryCopy(m, cK-ar<<1+14, cK, hs)
	goto e4
e5:
	hv = ht
	goto e6
eI:
	hN = cL
	hO = 1
	goto eN
eJ:
	cM = bo + hL*as
	goto eK
eL:
	hM = 3
	goto eM
eO:
	hV = cN
	hW = 1
	goto eT
eP:
	cO = bq + hT*at
	goto eQ
eR:
	hU = 3
	goto eS
eU:
	h3 = cP
	h4 = 1
	goto eZ
eV:
	cQ = bs + h1*au
	goto eW
eX:
	h2 = 3
	goto eY
e0:
	if h6 == 48 {
		e = q
		goto c
	}
	no = int32(*(*int8)(unsafe.Add(a, uint32(bt)+3)))
	h8 = 48
	bu = no - h8
	av = 10
	h9 = cR*av + h7 - h8
	np = base.B2i32(uint32(bu) < uint32(av))
	if uint32(bu) < uint32(av) {
		goto fh
	}
	cS = h9
fi:
	if 255 < uint32(cS) {
		e = q
		goto c
	}
	if uint32(bu) < uint32(av) {
		goto fj
	}
	ia = 2
fk:
	ib = cS
	ic = ia
	goto e1
fh:
	cS = bu + h9*av
	goto fi
fj:
	ia = 3
	goto fk
cx:
	ii = 25711880
	*(*int32)(unsafe.Add(a, _consts[16])) = ii
	ij = ii
	goto cy
cz:
	ik = ig
	goto cA
cB:
	nF = Fn12023(m, g, 2147483647, 6, c+32, 4)
	a = m.M
	goto cC
cD:
	nG = Fn12023(m, g, 6, 1, c+32, 4)
	a = m.M
	goto cE
cF:
	nH = Fn12023(m, g, 2147483647, 9, c+32, 4)
	a = m.M
	goto cG
cH:
	bv = *(*int32)(unsafe.Add(a, uint32(t)+8))
	nI = base.B2i32(0 < bv)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = nI
	io = 65535
	if io <= bv {
		goto fl
	}
	ip = bv
fm:
	if 0 < bv {
		goto fn
	}
	iq = 0
fo:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = iq
	nJ = Fn12023(m, g, 2147483647, 13, c+32, 8)
	a = m.M
	nK = *(*int32)(unsafe.Add(a, uint32(t)))
	cT = nK
	goto cI
fl:
	ip = io
	goto fm
fn:
	iq = ip & 65535
	goto fo
cJ:
	ir = 4
	nL = Fn12023(m, g, 6, ir, t+20, ir)
	a = m.M
	nM = *(*int32)(unsafe.Add(a, uint32(t)))
	cU = nM
	goto cK
cL:
	nN = Fn12023(m, g, 6, 5, t+28, 4)
	a = m.M
	nO = *(*int32)(unsafe.Add(a, uint32(t)))
	cV = nO
	goto cM
cN:
	is = 6
	nP = Fn12023(m, g, is, is, t+24, 4)
	a = m.M
	nQ = *(*int32)(unsafe.Add(a, uint32(t)))
	cW = nQ
	goto cO
cP:
	nR = Fn12023(m, g, 2147483647, 8, t+12, 4)
	a = m.M
	nS = *(*int32)(unsafe.Add(a, uint32(t)))
	it = nS
	goto cQ
cR:
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 0
	nX = Fn27780(m, 0, 1000, ax+8)
	a = m.M
	kb = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	kc = 1000000000
	kd = base.I64_div_u_s(kb, kc)
	*(*int64)(unsafe.Add(a, uint32(cX))) = kd
	nY = base.I32_div_u_s(base.I32_wrap_i64(kb-kd*kc), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(cX)+8)) = base.I64_extend_i32_u(nY)
	goto cS
cT:
	ke = *(*int64)(unsafe.Add(a, uint32(c)+80))
	kf = *(*int64)(unsafe.Add(a, uint32(c)+96))
	if ke < kf {
		kg = ke
		kh = kf
		goto cU
	}
	goto Q
cV:
	dB = bK + 1000000
	goto cW
cc:
	cZ = bx + 4
	iw = iv
fp:
	Fn9443(m, iw)
	a = m.M
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	ix = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if ix != 0 {
		cZ = cZ + 4
		iw = ix
		goto fp
	}
	goto cd
ce:
	c0 = iy
	goto cf
aw:
	if c1 == 23128400 {
		goto fq
	}
	iz = 5
fr:
	bz = Fn12011(m, 3, iz)
	a = m.M
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bz
	c2 = -1
	if bz == c2 {
		goto fs
	}
	iB = 0
	base.MemoryFill(m, b+320, iB, int32(112))
	og = 3
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(og)
	c3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if c4 == iB {
		goto ft
	}
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	if oh != 0 {
		goto fu
	}
	bA = 108
fv:
	if uint32(c4) <= uint32(bA) {
		ay = c4
		c5 = bz
		c6 = c3
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bA
	iC = 0
	Fn9221(m, l0, iC, 8, iC, 19, 8909862, b+48)
	a = m.M
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	oj = *(*int32)(unsafe.Add(a, uint32(x)))
	ok = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ol = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ay = ok
	c5 = oj
	c6 = ol
af:
	if ay != 0 {
		goto fw
	}
fx:
	iD = Fn12015(m, c5, b+320, ay+2)
	a = m.M
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	if iD != -1 {
		S = iD
		goto i
	}
	on = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if on&4 != 0 {
		goto fy
	}
fz:
	S = -1
	goto i
fq:
	iz = 6
	goto fr
fs:
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if n9&4 == 0 {
		S = c2
		goto i
	}
	oa = *(*int32)(unsafe.Add(a, uint32(l0)))
	ob = *(*int32)(unsafe.Add(a, _consts[15]))
	oc = Fn8977(m, ob, b - -64, 256)
	a = m.M
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = oc
	if oa == 23128400 {
		goto fA
	}
	iA = 8700333
fB:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = iA
	oe = Fn11854(m, 0, 8563723, b+16)
	a = m.M
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+60)) = oe
	S = c2
	goto i
fA:
	iA = 9357320
	goto fB
ft:
	ay = 0
	c5 = bz
	c6 = c3
	goto af
fu:
	bA = 107
	goto fv
fw:
	base.MemoryCopy(m, b+320|2, c6, ay)
	goto fx
fy:
	oo = *(*int32)(unsafe.Add(a, _consts[15]))
	op = Fn8977(m, oo, b - -64, 256)
	a = m.M
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = op
	or = Fn11854(m, 0, 8580673, b+32)
	a = m.M
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+60)) = or
	goto fz
ax:
	S = -1
	goto i
ay:
	Fn9443(m, bB)
	a = m.M
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	S = -1
	goto i
az:
	az = 1
	goto o
aA:
	bC = 0
	goto aB
aC:
	iK = 25
	goto aD
aE:
	c8 = 0
	goto aF
aH:
	c9 = 0
	goto aI
aJ:
	iV = R | 4
	goto aK
aL:
	aA = 0
	goto aM
aN:
	o4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	i1 = o4
	goto aO
aP:
	dc = 0
	goto aQ
aR:
	i7 = C | 128
	goto aS
aT:
	aB = 0
	goto aU
aV:
	pl = *(*int32)(unsafe.Add(a, uint32(aB)))
	jd = pl
	goto aW
aX:
	aC = 0
	goto aY
aZ:
	pv = *(*int32)(unsafe.Add(a, uint32(aC)))
	jj = pv
	goto a0
a1:
	aD = 0
	goto a2
a3:
	pF = *(*int32)(unsafe.Add(a, uint32(aD)))
	jq = pF
	goto a4
a5:
	de = 5
	goto a6
a7:
	w = b + 432
	goto a8
a9:
	jN = -1
	goto bq
ba:
	dn = 0
	goto bd
G:
	jw = 8
	pP = (jt<<(uint(jw)%32) | int32(uint32(jt)>>(uint(jw)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(bD)+2)) = uint16(pP)
	r = Fn12011(m, ju, de)
	a = m.M
	pQ = m.ExcPending
	if pQ != 0 {
		goto a
	}
	if r == -1 {
		bF = dh
		goto H
	}
	if D&64 != 0 {
		goto fC
	}
fD:
	if D&8 != 0 {
		goto fE
	}
fF:
	if D&dg != 0 {
		goto fG
	}
fH:
	if D&32 != 0 {
		goto fI
	}
fJ:
	if D&128 != 0 {
		goto fK
	}
fL:
	if w == 0 {
		goto ag
	}
	jx = *(*int32)(unsafe.Add(a, uint32(w)))
	if jx&16 != 0 {
		goto fM
	}
	dj = jx
fN:
	if dj&2 != 0 {
		goto fO
	}
	dk = dj
fP:
	if dk&8 != 0 {
		goto fQ
	}
	dl = dk
fR:
	if dl&4 != 0 {
		goto fS
	}
	dm = dl
fT:
	if dm&32 != 0 {
		goto fU
	}
	jD = dm
fV:
	if jD&64 == 0 {
		goto ag
	}
	p7 = Fn12023(m, r, 2147483647, 7, w+16, 4)
	a = m.M
ag:
	p8 = Fn12015(m, r, bD, jv)
	a = m.M
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	if p8 != -1 {
		dr = r
		goto I
	}
	qa = *(*int32)(unsafe.Add(a, _consts[15]))
	qb = Fn12030(m, r)
	a = m.M
	bF = qa
	goto H
bc:
	jv = 16
	goto G
fC:
	pR = Fn12023(m, r, 2147483647, 2, n+8, 4)
	a = m.M
	goto fD
fE:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = int32(uint32(D)>>(uint(dg)%32)) & 1
	pS = Fn12023(m, r, 41, 26, n+16, 4)
	a = m.M
	goto fF
fG:
	pT = Fn12023(m, r, 2147483647, 6, n+8, 4)
	a = m.M
	goto fH
fI:
	pU = Fn12023(m, r, 6, 1, n+8, 4)
	a = m.M
	goto fJ
fK:
	pV = Fn12023(m, r, 2147483647, 9, n+8, 4)
	a = m.M
	goto fL
fM:
	bE = *(*int32)(unsafe.Add(a, uint32(w)+8))
	pW = base.B2i32(0 < bE)
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = pW
	jy = 65535
	if jy <= bE {
		goto fW
	}
	jz = bE
fX:
	if 0 < bE {
		goto fY
	}
	jA = 0
fZ:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = jA
	pX = Fn12023(m, r, 2147483647, 13, n+16, 8)
	a = m.M
	pY = *(*int32)(unsafe.Add(a, uint32(w)))
	dj = pY
	goto fN
fW:
	jz = jy
	goto fX
fY:
	jA = jz & 65535
	goto fZ
fO:
	jB = 4
	pZ = Fn12023(m, r, 6, jB, w+20, jB)
	a = m.M
	p0 = *(*int32)(unsafe.Add(a, uint32(w)))
	dk = p0
	goto fP
fQ:
	p1 = Fn12023(m, r, 6, 5, w+28, 4)
	a = m.M
	p2 = *(*int32)(unsafe.Add(a, uint32(w)))
	dl = p2
	goto fR
fS:
	jC = 6
	p3 = Fn12023(m, r, jC, jC, w+24, 4)
	a = m.M
	p4 = *(*int32)(unsafe.Add(a, uint32(w)))
	dm = p4
	goto fT
fU:
	p5 = Fn12023(m, r, 2147483647, 8, w+12, 4)
	a = m.M
	p6 = *(*int32)(unsafe.Add(a, uint32(w)))
	jD = p6
	goto fV
be:
	*(*int32)(unsafe.Add(a, uint32(jr))) = dn
	goto bf
bg:
	base.MemoryCopy(m, do, dp, int32(1023))
	qc = 0
	*(*uint8)(unsafe.Add(a, uint32(n+1039))) = uint8(qc)
	jI = 68
	goto bj
bh:
	base.MemoryCopy(m, do, dp, jH)
	goto bi
bk:
	dq = 8590163
	goto bl
bm:
	base.MemoryCopy(m, jJ, dq, aF)
	goto bn
bo:
	jL = jK
	ds = aE + 4
f0:
	Fn9443(m, jL)
	a = m.M
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
	jM = *(*int32)(unsafe.Add(a, uint32(ds)))
	if jM != 0 {
		jL = jM
		ds = ds + 4
		goto f0
	}
	goto bp
br:
	jP = jO
	goto bs
al:
	dt = 0
	goto am
an:
	qq = *(*int32)(unsafe.Add(a, uint32(jX)+16))
	jY = qq
	goto ao
ap:
	aH = 0
	goto aq
ar:
	qx = *(*int32)(unsafe.Add(a, uint32(aH)))
	j2 = qx
	goto as
at:
	qD = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	if qD != 0 {
		goto f1
	}
	j6 = -1
f2:
	dx = j6
	goto D
f1:
	j6 = 0
	goto f2
au:
	qH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = qH + 1
	goto av
}
func Fn9634(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, c, o, h, p, i, q, d, r, s, t, u, v, e, w int32
	var x, y, j, k, z, A, B, f, C, D, l, E, F, G, g, H int32
	var I int32
	_, _, _ = t, z, F
	n = m.G0
	b = n - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if p != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if H&64 != 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
a:
	m.G0 = b + 16
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto a
d:
	i = Fn11261(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d != 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if w&64 == 0 {
		goto g
	}
	j = i
	k = 6
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	z = Fn11308(m, j, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if C&64 != 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = D + 1
	l = 262
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = Fn11308(m, E, b)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto a
	}
b:
	return
f:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = Fn11308(m, s, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto i
g:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = x + 1
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = y
	k = 262
	goto h
j:
	l = 6
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
}
func Fn11390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, c2, b, bn, bo, bp, h, v, bq, E, d, br, f, l, e, g int32
	var i, n, az, bs, bt, c3, c4, c5, c6, bu, c7, c8, c9, da, bv, bw int32
	var bx, by, bz, db, dc, aA, aB, dd, bA, aC, bB, ad, ae, de, bC, df int32
	var dg, bD, aD, bE, aE, aF, dh, di, bF, dj, dk, dl, dm, dn, bG, aG int32
	var do, dp, bH, bI, dq, bJ, K, L, F, dr, bK, ds, dt, du, dv, dw int32
	var bL, bM, dx, dy, aH, aI, dz, bN, aJ, bO, af, ag, dA, bP, dB, dC int32
	var bQ, aK, bR, aL, aM, dD, dE, dF, dG, dH, dI, dJ, o, j, dK, bS int32
	var bT, bU, bV, S, B, P, dL, bW, T, U, aN, bX, dM, bY, aO, bZ int32
	var ah, ai, dN, b0, dO, dP, b1, aP, b2, aQ, aj, Q, ak, aR, aS, b3 int32
	var dQ, dR, b4, aT, dS, b5, b6, R, dT, N, O, b7, G, b8, b9, ca int32
	var V, dU, W, dV, dW, X, cb, aU, cc, dX, cd, aV, ce, al, am, dY int32
	var cf, dZ, d0, cg, aW, ch, aX, an, ci, d1, d2, aY, d3, d4, aZ, cj int32
	var ck, d5, cl, cm, cn, Y, d6, ao, d7, d8, Z, co, a0, cp, d9, cq int32
	var a1, cr, ap, aq, ea, cs, eb, ec, ct, a2, cu, a3, ar, a4, ed, ee int32
	var ef, cv, eg, cw, aa, ab, as, a5, C, D, cx, eh, cy, ei, ej, at int32
	var ek, el, H, I, x, cz, em, en, eo, ep, eq, er, es, cA, cB, cC int32
	var et, eu, a6, a7, ev, cD, a8, cE, au, av, ew, cF, ex, ey, cG, a9 int32
	var cH, ba, bb, ez, eA, eB, eC, eD, eE, cI, eF, eG, cJ, eH, eI, eJ int32
	var cK, cL, c, p, q, k, cM, s, t, r, u, ac, bc, eK, w, cN int32
	var eL, y, eM, eN, eO, eP, eQ, eR, eS, eT, aw, cO, eU, bd, eV, cP int32
	var be, cQ, eW, cR, bf, cS, ax, ay, eX, cT, eY, eZ, cU, bg, cV, bh int32
	var bi, bj, e0, e1, J, e2, e3, e4, e5, e6, e7, cW, e8, e9, fa, bk int32
	var fb, fc, fd, fe, ff, fg, cX, fh, fi, fj, fk, cY, cZ, bl, c0, c1 int32
	var fl, bm, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, z int32
	var fx, fy, fz int64
	_, _, _, _, _, _ = db, dx, dK, et, eF, eH
	A = 0
	c2 = m.G0
	b = c2 - 336
	m.G0 = b
	bn = l0 + 132
	bo = l0 + 88
	bp = l0 + 44
	h = A
	v = A
	bq = -1
	E = A
	d = A
	br = A
	f = A
	l = A
	e = A
	g = A
	i = A
	n = A
N:
	if bq == 1 {
		goto O
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if az&8 != 0 {
		goto P
	}
	bG = az & 128
	aG = 1
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if do == 2 {
		goto Q
	}
	bH = bG
R:
	if bH == 0 {
		goto S
	}
	bI = *(*int32)(unsafe.Add(a, _consts[18]))
	if bI == 0 {
		goto T
	}
	dq = *(*int32)(unsafe.Add(a, _consts[19]))
	if dq == 0 {
		o = l0
		j = aG
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = v
	bJ = 1
	K = n & bJ
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(K)
	L = E & bJ
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(L)
	F = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, 0)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if F == 0 {
		goto U
	}
	if l3 != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(L)
	dF = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = F
	dG = Fn11291(m, dF, l2, b+232)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if dG != 0 {
		goto h
	}
	z = 0
b:
	m.G0 = b + 336
	return z
W:
	z = l0
	goto b
a:
	fk = int32(m.ExcTag)
	fz = int64(m.ExcVals[0])
	m.ExcPending = 0
	if fk == 0 {
		goto X
	}
	m.ExcPending = 1
Y:
	return 0
i:
	fg = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if fg != 1 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = v
	cX = 1
	fh = n & cX
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(fh)
	fi = E & cX
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(fi)
	Fn11616(m, l0, l2)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	goto W
t:
	if cM == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = k
	bk = bc & 1
	if bk == 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(bk)
	fe = ac & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(fe)
	Fn11862(m)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	c = h
	p = v
	q = i
	k = d
	cM = br
	s = f
	t = l
	r = e
	u = g
	ac = E
	bc = n
	goto t
P:
	if l3 != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = v
	bF = 1
	dj = n & bF
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(dj)
	dk = E & bF
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(dk)
	dl = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l0
	dm = Fn11291(m, dl, l2, b+200)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if dm != 0 {
		goto i
	}
	z = 0
	goto b
ad:
	bs = *(*int32)(unsafe.Add(a, _consts[23]))
	if az&1024 == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = v
	bu = 1
	c7 = n & bu
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(c7)
	c8 = E & bu
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(c8)
	c9 = Fn11291(m, bs, l2, b+216)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if c9 != 0 {
		goto i
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = v
	bv = 1
	bw = n & bv
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(bw)
	bx = E & bv
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(bx)
	by = *(*int32)(unsafe.Add(a, _consts[23]))
	bz = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bz == 0 {
		goto ag
	}
	aA = bz
ah:
	aB = *(*int32)(unsafe.Add(a, uint32(by)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(by)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(aB+(dd|aA)<<2)))
	if bA == -1 {
		goto ai
	}
	aC = bA + aB
	bB = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	if bB == l2 {
		aE = aC
		goto u
	}
	ad = aC
	ae = bB
aj:
	de = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if de != aA {
		goto j
	}
	if ae == 0 {
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	df = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if bC != df {
		goto j
	}
	dg = Fn28009(m, ae+16, l2+16, bC)
	a = m.M
	if dg == 0 {
		aE = ad
		goto u
	}
j:
	bD = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if bD == -1 {
		goto ak
	}
	aD = bD + aB
	bE = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	if bE != l2 {
		ad = aD
		ae = bE
		goto aj
	}
	aE = aD
u:
	aF = aE
v:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(bw)
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(bx)
	dh = *(*int32)(unsafe.Add(a, uint32(aF)))
	Fn9545(m, 64, dh)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	z = 0
	goto b
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = v
	bt = 1
	c3 = n & bt
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(c3)
	c4 = E & bt
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(c4)
	c5 = Fn11313(m, bs, l3, l2)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if c5 == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l0
	goto i
ag:
	db = Fn11774(m, l2)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aA = dc
	goto ah
ai:
	aF = 0
	goto v
ak:
	aF = 0
	goto v
f:
	dK = 25637960
	bS = *(*int32)(unsafe.Add(a, _consts[24]))
	bT = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if bU == bT {
		goto al
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	S = bV
	B = l
	P = 2
am:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if dL == 0 {
		N = B
		O = P
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(j)
	bW = n & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(bW)
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(S)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(bp)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(aN+(bX|dM)<<2)))
	if bY == -1 {
		goto an
	}
	aO = bY + aN
	bZ = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	if bZ == U {
		aQ = aO
		goto w
	}
	ah = aO
	ai = bZ
ao:
	dN = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	if dN != bX {
		goto k
	}
	if ai == 0 {
		goto k
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if b0 != dO {
		goto k
	}
	dP = Fn28009(m, ai+16, U+16, b0)
	a = m.M
	if dP == 0 {
		aQ = ah
		goto w
	}
k:
	b1 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if b1 == -1 {
		goto ap
	}
	aP = b1 + aN
	b2 = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	if b2 != U {
		ah = aP
		ai = b2
		goto ao
	}
	aQ = aP
w:
	aj = aQ
x:
	if aj == 0 {
		N = B
		O = P
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if Q&2097220 == 4 {
		N = B
		O = P
		goto c
	}
	ak = 0
	if Q&32 != 0 {
		aa = ak
		ab = B
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aj)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if (aS^Q)&16 != 0 {
		aa = ak
		ab = B
		goto g
	}
	b3 = 64
	if uint32(Q&b3) < uint32(aS&b3) {
		aa = ak
		ab = B
		goto g
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(T)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if Q&2097152 != 0 {
		goto aq
	}
	b5 = T
ar:
	b6 = 7
	if uint32(Q&b6) < uint32(aS&b6) {
		aa = ak
		ab = B
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(bW)
	R = Fn11388(m, aR, dR, b5, dQ)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if R == 2 {
		N = R
		O = P
		goto c
	}
	if R != 1 {
		goto as
	}
	N = R
	O = 1
c:
	b7 = S + 24
	if b7 != bV+bU*24 {
		S = b7
		B = N
		P = O
		goto am
	}
	G = N
	b8 = O
at:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	if b9 != 0 {
		goto au
	}
av:
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	if cm != 0 {
		goto aw
	}
ax:
	aa = b8
	ab = G
g:
	*(*int32)(unsafe.Add(a, _consts[24])) = bS
	C = aa
	D = ab
ay:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cx&128 != 0 {
		goto az
	}
	if cx&134217728 == 0 {
		H = f
		I = g
		x = l0
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(j)
	ej = n & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(ej)
	at = Fn11386(m, l0)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(at)+16))
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = el & -134217729
	H = at
	I = g
	x = at
y:
	if l3 != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(j)
	eB = n & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(eB)
	eC = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = x
	eD = Fn11291(m, eC, l2, b+264)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if eD != 0 {
		goto l
	}
	z = 0
	goto b
Q:
	dp = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bH = dp & bG
	goto R
S:
	o = 0
	j = aG
	goto f
T:
	o = l0
	j = aG
	goto f
U:
	o = l0
	j = 0
	goto f
h:
	dI = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if dI != 1 {
		z = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(L)
	Fn11616(m, F, l2)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	z = F
	goto b
V:
	bK = *(*int32)(unsafe.Add(a, _consts[23]))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(F)+17)))
	if ds&4 == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(L)
	dv = Fn11291(m, bK, l2, b+248)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if dv != 0 {
		goto h
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(L)
	bL = *(*int32)(unsafe.Add(a, _consts[23]))
	bM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bM == 0 {
		goto aD
	}
	aH = bM
aE:
	aI = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(aI+(dz|aH)<<2)))
	if bN == -1 {
		goto aF
	}
	aJ = bN + aI
	bO = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	if bO == l2 {
		aL = aJ
		goto z
	}
	af = aJ
	ag = bO
aG:
	dA = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if dA != aH {
		goto m
	}
	if ag == 0 {
		goto m
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if bP != dB {
		goto m
	}
	dC = Fn28009(m, ag+16, l2+16, bP)
	a = m.M
	if dC == 0 {
		aL = af
		goto z
	}
m:
	bQ = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if bQ == -1 {
		goto aH
	}
	aK = bQ + aI
	bR = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	if bR != l2 {
		af = aK
		ag = bR
		goto aG
	}
	aL = aK
z:
	aM = aL
A:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(L)
	dD = *(*int32)(unsafe.Add(a, uint32(aM)))
	Fn9545(m, 64, dD)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	z = 0
	goto b
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(L)
	dt = Fn11313(m, bK, l3, l2)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if dt == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = F
	goto h
aD:
	dx = Fn11774(m, l2)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aH = dy
	goto aE
aF:
	aM = 0
	goto A
aH:
	aM = 0
	goto A
n:
	*(*int32)(unsafe.Add(a, _consts[24])) = bS
	if as != -1 {
		C = as
		D = a5
		goto ay
	}
	z = 0
	goto b
as:
	as = R
	a5 = R
	goto n
al:
	G = l
	b8 = 2
	goto at
an:
	aj = 0
	goto x
ap:
	aj = 0
	goto x
aq:
	b4 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if b4 != 0 {
		goto aI
	}
	aT = T
aJ:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+4)))
	if dS&64 == 0 {
		N = B
		O = P
		goto c
	}
	b5 = aT
	goto ar
aI:
	aT = b4
	goto aJ
au:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	V = ca
aK:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if dU == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if dV&4 != 0 {
		goto d
	}
	dW = *(*int32)(unsafe.Add(a, uint32(W)+28))
	if dW&33554431 == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(V)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(j)
	cb = n & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(cb)
	aU = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(aU+(cc|dX)<<2)))
	if cd == -1 {
		goto aL
	}
	aV = cd + aU
	ce = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	if ce == X {
		aX = aV
		goto B
	}
	al = aV
	am = ce
aM:
	dY = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if dY != cc {
		goto o
	}
	if am == 0 {
		goto o
	}
	cf = *(*int32)(unsafe.Add(a, uint32(am)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if cf != dZ {
		goto o
	}
	d0 = Fn28009(m, am+16, X+16, cf)
	a = m.M
	if d0 == 0 {
		aX = al
		goto B
	}
o:
	cg = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if cg == -1 {
		goto aN
	}
	aW = cg + aU
	ch = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	if ch != X {
		al = aW
		am = ch
		goto aM
	}
	aX = aW
B:
	an = aX
C:
	if an == 0 {
		goto d
	}
	ci = *(*int32)(unsafe.Add(a, uint32(an)))
	d1 = *(*int32)(unsafe.Add(a, uint32(ci)+28))
	if d1&33554431 == 0 {
		goto d
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+5)))
	if d2&2 == 0 {
		goto p
	}
	aY = *(*int32)(unsafe.Add(a, uint32(W)+36))
	if aY == 0 {
		goto p
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if d3 == 0 {
		aZ = 1
		goto D
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if d4 != 0 {
		goto p
	}
	aZ = 2
D:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(cb)
	cj = 0
	ck = Fn11372(m, W, ci, aZ, cj, cj)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if ck != 2 {
		as = ck
		a5 = G
		goto n
	}
d:
	cl = V + 24
	if cl != ca+b9*24 {
		V = cl
		goto aK
	}
	goto av
aL:
	an = 0
	goto C
aN:
	an = 0
	goto C
p:
	aZ = 0
	goto D
aw:
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	Y = cn
aO:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if d6 == 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(Y)))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+12)))
	if d7&4 != 0 {
		goto e
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ao)+32))
	if d8&33554431 == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(j)
	co = n & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(co)
	a0 = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(a0+(cp|d9)<<2)))
	if cq == -1 {
		goto aP
	}
	a1 = cq + a0
	cr = *(*int32)(unsafe.Add(a, uint32(a1)+20))
	if cr == Z {
		a3 = a1
		goto E
	}
	ap = a1
	aq = cr
aQ:
	ea = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	if ea != cp {
		goto q
	}
	if aq == 0 {
		goto q
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if cs != eb {
		goto q
	}
	ec = Fn28009(m, aq+16, Z+16, cs)
	a = m.M
	if ec == 0 {
		a3 = ap
		goto E
	}
q:
	ct = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if ct == -1 {
		goto aR
	}
	a2 = ct + a0
	cu = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	if cu != Z {
		ap = a2
		aq = cu
		goto aQ
	}
	a3 = a2
E:
	ar = a3
F:
	if ar == 0 {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ar)))
	ed = *(*int32)(unsafe.Add(a, uint32(a4)+32))
	if ed&33554431 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(co)
	ee = *(*int32)(unsafe.Add(a, uint32(ao)+24))
	ef = *(*int32)(unsafe.Add(a, uint32(a4)+24))
	fx = *(*int64)(unsafe.Add(a, uint32(a4)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(ao)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fy
	cv = Fn11360(m, ef, b+16, ee, b+8)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if cv != 2 {
		as = cv
		a5 = G
		goto n
	}
e:
	cw = Y + 24
	if cw != cn+cm*24 {
		Y = cw
		goto aO
	}
	goto ax
aP:
	ar = 0
	goto F
aR:
	ar = 0
	goto F
az:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(j)
	eh = n & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(eh)
	cy = Fn11386(m, l0)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	H = f
	I = cy
	x = cy
	goto y
l:
	cI = 0
	eF = 25637960
	eG = *(*int32)(unsafe.Add(a, _consts[24]))
	if j != 0 {
		goto aS
	}
	cJ = x
aT:
	*(*int32)(unsafe.Add(a, _consts[24])) = cJ
	eH = 25638312
	eI = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = b + 32
	eJ = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	cK = b + 32
	cL = b + 28
	if cL == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(cK))) = cL
	c = x
	p = o
	q = C
	k = eI
	cM = cI
	s = H
	t = D
	r = eG
	u = I
	ac = j
	bc = eJ
	goto t
aA:
	cz = *(*int32)(unsafe.Add(a, _consts[23]))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if em&4 == 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(j)
	eq = n & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(eq)
	er = Fn11291(m, cz, l2, b+280)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if er != 0 {
		goto l
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(j)
	cA = n & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(cA)
	cB = *(*int32)(unsafe.Add(a, _consts[23]))
	cC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cC == 0 {
		goto aX
	}
	a6 = cC
aY:
	a7 = *(*int32)(unsafe.Add(a, uint32(cB)+16))
	ev = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(a7+(ev|a6)<<2)))
	if cD == -1 {
		goto aZ
	}
	a8 = cD + a7
	cE = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	if cE == l2 {
		ba = a8
		goto G
	}
	au = a8
	av = cE
a0:
	ew = *(*int32)(unsafe.Add(a, uint32(au)+16))
	if ew != a6 {
		goto r
	}
	if av == 0 {
		goto r
	}
	cF = *(*int32)(unsafe.Add(a, uint32(av)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if cF != ex {
		goto r
	}
	ey = Fn28009(m, av+16, l2+16, cF)
	a = m.M
	if ey == 0 {
		ba = au
		goto G
	}
r:
	cG = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if cG == -1 {
		goto a1
	}
	a9 = cG + a7
	cH = *(*int32)(unsafe.Add(a, uint32(a9)+20))
	if cH != l2 {
		au = a9
		av = cH
		goto a0
	}
	ba = a9
G:
	bb = ba
H:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(cA)
	ez = *(*int32)(unsafe.Add(a, uint32(bb)))
	Fn9545(m, 64, ez)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	z = 0
	goto b
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(j)
	en = n & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(en)
	eo = Fn11313(m, cz, l3, l2)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if eo == 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = x
	goto l
aX:
	et = Fn11774(m, l2)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	a6 = eu
	goto aY
aZ:
	bb = 0
	goto H
a1:
	bb = 0
	goto H
aS:
	cJ = cI
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	eK = *(*int32)(unsafe.Add(a, uint32(c)+324))
	*(*int32)(unsafe.Add(a, _consts[26])) = eK
	w = bc & 1
	if w == 0 {
		goto a2
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(w)
	y = ac & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = q
	Fn11366(m, c, l1, base.B2i32(q == 2))
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if eN != 0 {
		goto a4
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(y)
	Fn11356(m, c)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if eQ&83 == 16 {
		goto a6
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(y)
	Fn11379(m, c)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = r
	*(*int32)(unsafe.Add(a, _consts[22])) = k
	eT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eT | 8
	if y != 0 {
		J = c
		goto I
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+180))
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(y)
	eU = *(*int32)(unsafe.Add(a, _consts[19]))
	bd = m.T0[eU].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c, p, l1, cO, aw)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	if bd != 0 {
		goto a8
	}
	bj = c
a9:
	if aw == 0 {
		J = bj
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(y)
	Fn11320(m, aw)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(y)
	Fn9487(m, aw)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	J = bj
I:
	if w == 0 {
		goto ba
	}
bb:
	e4 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(e4)+4)))
	if e5&32 == 0 {
		goto J
	}
	e6 = *(*int32)(unsafe.Add(a, _consts[27]))
	e7 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(e7)))
	if uint32(e6) <= uint32(int32(uint32(cW-1)>>2)) {
		goto J
	}
	e8 = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(e8+cW))) = J
J:
	e9 = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if e9 != 1 {
		z = J
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(y)
	Fn11616(m, J, l2)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	z = J
	goto b
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(w)
	cN = 1
	eL = ac & cN
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(eL)
	*(*int32)(unsafe.Add(a, _consts[29])) = 0
	*(*uint8)(unsafe.Add(a, _consts[25])) = uint8(cN)
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(y)
	Fn11370(m, c, l1)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(y)
	Fn11384(m, c)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(y)
	cP = *(*int32)(unsafe.Add(a, _consts[20]))
	be = *(*int32)(unsafe.Add(a, uint32(cP)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(be+(cQ|eW)<<2)))
	if cR == -1 {
		goto bc
	}
	bf = cR + be
	cS = *(*int32)(unsafe.Add(a, uint32(bf)+20))
	if cS == l2 {
		bh = bf
		goto K
	}
	ax = bf
	ay = cS
bd:
	eX = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	if eX != cQ {
		goto s
	}
	if ay == 0 {
		goto s
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if cT != eY {
		goto s
	}
	eZ = Fn28009(m, ay+16, l2+16, cT)
	a = m.M
	if eZ == 0 {
		bh = ax
		goto K
	}
s:
	cU = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	if cU == -1 {
		goto be
	}
	bg = cU + be
	cV = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	if cV != l2 {
		ax = bg
		ay = cV
		goto bd
	}
	bh = bg
K:
	bi = bh
L:
	*(*int32)(unsafe.Add(a, uint32(bi))) = bd
	bj = bd
	goto a9
bc:
	bi = 0
	goto L
be:
	bi = 0
	goto L
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(y)
	Fn11876(m)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(y)
	Fn11877(m)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	goto bb
ab:
	fb = 0
	*(*uint8)(unsafe.Add(a, _consts[25])) = uint8(fb)
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(bk)
	fc = ac & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(fc)
	Fn11877(m)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	goto ac
Z:
	z = l0
	goto b
X:
	cY = int32(fz)
	m.G0 = b
	cZ = *(*int32)(unsafe.Add(a, uint32(cY+4)))
	bl = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = b + 28
	c1 = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if c1 == 0 {
		goto M
	}
	if c0 == 0 {
		goto M
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bl)))
	if fl == c0 {
		goto bf
	}
	bm = 0
bg:
	if bm != 0 {
		goto bh
	}
	Fn12165(m, bl, cZ)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	bm = c1
	goto bg
bh:
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+335)))
	fn = *(*int32)(unsafe.Add(a, uint32(b)+328))
	fo = *(*int32)(unsafe.Add(a, uint32(b)+324))
	fp = *(*int32)(unsafe.Add(a, uint32(b)+320))
	fq = *(*int32)(unsafe.Add(a, uint32(b)+316))
	fr = *(*int32)(unsafe.Add(a, uint32(b)+312))
	fs = *(*int32)(unsafe.Add(a, uint32(b)+308))
	ft = *(*int32)(unsafe.Add(a, uint32(b)+304))
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+303)))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+296))
	h = fs
	v = fn
	bq = bm
	E = fm
	d = fv
	br = cZ
	f = fr
	l = fo
	e = ft
	g = fq
	i = fp
	n = fu
	goto N
}
func Fn20048(m *base.Module, l0 int32) int32 {
	a := m.M
	var dk, dl, b, dm, bh, ar, bi, dn, do, bj, bk, dp, bl, U, bm, as int32
	var bn, bo, dq, bp, dr, at, bq, br, ds, dt, du, bs, g, dv, bt, bu int32
	var bv, au, bw, bx, by, dw, dx, dy, av, bz, dz, bA, dA, dB, dC, dD int32
	var dE, o, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS int32
	var dT, dU, dV, bB, dW, dX, dY, dZ, V, bC, G, aw, ax, d0, d1, bD int32
	var W, X, bE, ay, d2, d3, az, d4, d5, bF, bG, aA, aB, d6, d7, bH int32
	var aC, bI, H, bJ, bK, bL, d8, d9, ea, bM, eb, aD, ec, ed, w, I int32
	var x, ee, ef, eg, eh, ei, bN, ej, bO, ek, el, em, en, c, aE, aF int32
	var bP, bQ, eo, aG, ep, Y, eq, bR, er, es, et, Z, aH, r, aa, J int32
	var eu, bS, ev, bT, ab, ew, bU, ex, k, ey, ez, eA, eB, u, bV, ac int32
	var eC, bW, eD, bX, eE, eF, aI, eG, eH, eI, eJ, eK, eL, bY, eM, eN int32
	var eO, bZ, eP, eQ, eR, K, b0, eS, b1, aJ, eT, aK, b2, b3, eU, aL int32
	var eV, aM, eW, eX, eY, ad, aN, b4, b5, eZ, aO, e0, aP, e1, e2, e3 int32
	var ae, e4, h, e5, b6, b7, aQ, e6, b8, b9, ca, d, e7, e8, cb, j int32
	var e9, fa, fb, aR, fc, fd, fe, ff, cc, fg, fh, fi, aS, fj, fk, cd int32
	var fl, ce, fm, fn, fo, aT, fp, fq, cf, fr, cg, fs, ft, v, aU, aV int32
	var y, fu, fv, ch, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, af int32
	var i, ci, aW, ag, cj, fH, aX, fI, fJ, fK, ah, fL, fM, fN, L, fO int32
	var fP, fQ, N, ck, fR, fS, fT, fU, O, fV, fW, fX, fY, fZ, f0, f1 int32
	var f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, cl, gc, gd, ge, gf, gg int32
	var gh, gi, gj, gk, gl, gm, gn, gp, cm, gq, gr, gs, gt, gu, gv, gw int32
	var gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, cn, gL int32
	var gM, co, gN, gO, gP, aY, cp, cq, gQ, gR, cr, gS, gT, aZ, gU, gV int32
	var gW, cs, gX, ct, gY, gZ, cu, g0, cv, cw, a0, cx, g1, cy, g2, g3 int32
	var g4, a1, cz, cA, g5, g6, ai, aj, ak, a2, a3, e, cB, g7, cC, cD int32
	var cE, g8, g9, cF, z, ha, hb, hc, hd, cG, he, cH, hf, hg, s, hh int32
	var hi, hj, a4, A, B, f, cI, hk, cJ, a5, al, hl, P, cK, hm, hn int32
	var t, ho, p, cL, hp, a6, cM, hq, hr, hs, cN, ht, hu, am, hv, cO int32
	var cP, hw, cQ, hx, hy, hz, hA, hB, hC, hD, a7, cR, cS, hE, hF, cT int32
	var Q, hG, cU, a8, an, cV, hH, hI, a9, cW, cX, hJ, R, hK, C, cY int32
	var hL, cZ, hM, hN, c0, hO, hP, hQ, ba, hR, ao, hS, bb, c1, c2, hT int32
	var S, hU, D, c3, hV, c4, hW, hX, c5, hY, hZ, h0, bc, h1, ap, E int32
	var c6, c7, l, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie int32
	var ig, ih, ii, ij, ik, il, im, in, bd, c8, io, ip, iq, ir, c9, T int32
	var be, da, q, n, is, db, it, iu, dc, iv, iw, ix, dd, iy, de, bf int32
	var df, iz int32
	var iA, iB, iC, dg, F, aq, dh, iD, iE, iF, di, iG, dj, iH, iI, iJ int64
	var iK, bg, iL int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dn, dQ, dS, ec, ek, fm, fs, fB, fD, f6, f8, gd, gj, gl, gq, gD
	_, _, _, _, _ = gF, gN, g2, id, ig
	dk = m.G0
	m.G0 = dk - 32
	dl = m.G0
	if dl < 0 {
		goto ac
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if dm != 0 {
		goto ad
	}
ae:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if bh != 0 {
		goto af
	}
ag:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if 0 < bk {
		goto ah
	}
ai:
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn19926(m, ds, dt)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if bs != 0 {
		goto aj
	}
ak:
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if dW != 0 {
		goto al
	}
am:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	if dZ&128 == 0 {
		q = l0
		n = b
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if V == 0 {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(bC)+20))
	if G <= 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	if V&1 == 0 {
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if ax == 0 {
		goto x
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(d0)+4)) = d1
x:
	if uint32(G) < 3 {
		goto c
	}
	bD = 2
	if G != 3 {
		goto an
	}
	aA = bD
ao:
	if int32(uint32(V)>>(uint(aA)%32))&1 == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aw+aA<<4)+4))
	if aB == 0 {
		goto c
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(d6)+4)) = d7
c:
	bH = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aC == bH {
		aD = bH
		goto n
	}
	bI = aC & 255
	if 13 < uint32(bI) {
		goto y
	}
	H = 1
	if H<<(uint(bI)%32)&9856 == 0 {
		goto y
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+152)))
	bK = 0
	bL = aC & 255
	if bL != 9 {
		goto z
	}
	if bJ&64 == 0 {
		goto z
	}
	w = 1
	I = H
	x = bK
h:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if 0 < ee {
		goto ap
	}
aq:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if eg == 0 {
		goto o
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b)+196))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	if eh != base.B2i32(ei&64 == 0) {
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bN != 0 {
		goto ar
	}
as:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	iB = *(*int64)(unsafe.Add(a, uint32(bO)+512))
	iC = *(*int64)(unsafe.Add(a, uint32(bO)+520))
	if iB != 0-iC {
		goto at
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if dg&8589934592 != 0 {
		goto au
	}
	en = m.G0
	c = en - 112
	m.G0 = c
	aE = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = 0
	aF = aE
	bP = -1
av:
	bQ = bP + 1
	eo = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if eo <= bQ {
		goto aw
	}
	aG = 0
	ep = *(*int32)(unsafe.Add(a, uint32(aF)))
	Y = *(*int32)(unsafe.Add(a, uint32(ep)+8))
	if Y == aG {
		Z = aG
		goto A
	}
	eq = *(*int32)(unsafe.Add(a, uint32(Y)))
	bR = *(*int32)(unsafe.Add(a, uint32(eq)+60))
	if bR == 0 {
		Z = aG
		goto A
	}
	er = m.T0[bR].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	Fn20295(m, l0, Y)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	Z = er
A:
	if Z == 0 {
		aF = aF + 4
		bP = bQ
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aE
	e = Z
b:
	m.G0 = c + 112
	switch e {
	case 0:
		goto ax
	default:
	case 5:
		goto ay
	}
	if e == 3082 {
		z = e
		goto e
	}
	if e&251 != 10 {
		z = e
		goto e
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+68))
	if cD != 0 {
		goto az
	}
	cF = 0
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cF
	z = e
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = z
	Fn20042(m, b, 0)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
p:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = cG
	if w == cG {
		s = x
		goto f
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	if he&16 != 0 {
		bd = l0
		c8 = b
		goto B
	}
	q = l0
	n = b
g:
	is = *(*int32)(unsafe.Add(a, uint32(n)+188))
	*(*int32)(unsafe.Add(a, uint32(n)+188)) = is - 1
	db = int32(*(*uint16)(unsafe.Add(a, uint32(q)+152)))
	if db&64 != 0 {
		goto aB
	}
	it = *(*int32)(unsafe.Add(a, uint32(n)+196))
	*(*int32)(unsafe.Add(a, uint32(n)+196)) = it - 1
	iu = int32(*(*uint16)(unsafe.Add(a, uint32(q)+152)))
	dc = iu
aC:
	if dc&128 != 0 {
		goto aD
	}
aE:
	iw = 3
	*(*uint8)(unsafe.Add(a, uint32(q)+151)) = uint8(iw)
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if ix == 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = 7
	bf = 0
C:
	df = bf
aG:
	iz = m.G0
	m.G0 = iz + 32
	return df
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 7
	goto ae
af:
	ar = bh
aH:
	bi = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if bi != 0 {
		ar = bi
		goto aH
	}
	dn = Fn20291(m, ar)
	a = m.M
	do = m.ExcPending
	if do == 0 {
		bj = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+216)) = bj
		*(*int32)(unsafe.Add(a, uint32(l0)+208)) = bj
		goto ag
	}
a:
	return 0
ah:
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	bl = 0
	U = bl
	bm = bk
	as = dp
	bn = bl
aI:
	bo = *(*int32)(unsafe.Add(a, uint32(U+as)))
	if bo != 0 {
		goto aJ
	}
	at = bm
	bq = as
aK:
	br = bn + 1
	if br < at {
		U = U + 4
		bm = at
		as = bq
		bn = br
		goto aI
	}
	goto ai
aJ:
	Fn20292(m, l0, bo)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(bp+U))) = 0
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	at = dr
	bq = bp
	goto aK
aj:
	g = bs
aL:
	dv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = dv
	bt = *(*int32)(unsafe.Add(a, uint32(g)+60))
	bu = g + 88
	bv = *(*int32)(unsafe.Add(a, uint32(g)+64))
	if 0 < bv {
		goto aM
	}
	bA = bt
aN:
	Fn19926(m, bu, bA)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(g)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	Fn20293(m, dC, g+40, -1, 0)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(g)))
	o = *(*int32)(unsafe.Add(a, uint32(dE)))
	if o == 0 {
		goto D
	}
	dF = *(*int32)(unsafe.Add(a, uint32(o)+356))
	if uint32(dF) <= uint32(g) {
		goto E
	}
	dG = *(*int32)(unsafe.Add(a, uint32(o)+348))
	if uint32(dG) <= uint32(g) {
		goto aO
	}
	dI = *(*int32)(unsafe.Add(a, uint32(o)+352))
	if uint32(g) < uint32(dI) {
		goto E
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(o)+336))
	*(*int32)(unsafe.Add(a, uint32(g))) = dJ
	*(*int32)(unsafe.Add(a, uint32(o)+336)) = g
q:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if bB != 0 {
		g = bB
		goto aL
	}
	goto ak
aM:
	au = bu + bt*40
	bw = bv
	bx = 0
aP:
	by = *(*int32)(unsafe.Add(a, uint32(au)))
	if by != 0 {
		goto aQ
	}
	av = bw
aR:
	bz = bx + 1
	if bz < av {
		au = au + 4
		bw = av
		bx = bz
		goto aP
	}
	dz = *(*int32)(unsafe.Add(a, uint32(g)+60))
	bA = dz
	goto aN
aQ:
	dw = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn20292(m, dw, by)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(g)+64))
	av = dy
	goto aR
D:
	dM = *(*int32)(unsafe.Add(a, _consts[30]))
	if dM != 0 {
		goto aS
	}
aT:
	dU = *(*int32)(unsafe.Add(a, _consts[31]))
	m.T0[dU].(func(*base.Module, int32))(m, g)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto q
E:
	dK = *(*int32)(unsafe.Add(a, uint32(o)+528))
	if dK == 0 {
		goto D
	}
	Fn19923(m, o, g)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto q
aO:
	dH = *(*int32)(unsafe.Add(a, uint32(o)+344))
	*(*int32)(unsafe.Add(a, uint32(g))) = dH
	*(*int32)(unsafe.Add(a, uint32(o)+344)) = g
	goto q
aS:
	dN = *(*int32)(unsafe.Add(a, _consts[32]))
	dO = m.T0[dN].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	dQ = 25704416
	dR = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = dR - dO
	dS = 25704452
	dT = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = dT - 1
	goto aT
al:
	dX = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn20293(m, dX, l0+228, -1, 0)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto am
an:
	W = aw + 52
	X = bD
aU:
	bE = int32(uint32(V) >> (uint(X) % 32))
	if bE&1 == 0 {
		goto F
	}
	ay = *(*int32)(unsafe.Add(a, uint32(W-16)))
	if ay == 0 {
		goto F
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(d2)+4)) = d3
F:
	if bE&2 == 0 {
		goto G
	}
	az = *(*int32)(unsafe.Add(a, uint32(W)))
	if az == 0 {
		goto G
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(d4)+4)) = d5
G:
	bF = 2
	bG = X + bF
	if X-bF != G&2147483646-4 {
		W = W + 32
		X = bG
		goto aU
	}
	if G&1 == 0 {
		goto c
	}
	aA = bG
	goto ao
n:
	iA = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	if iA != 0 {
		goto aV
	}
aW:
	w = 1
	I = aD
	x = 0
	goto h
H:
	Fn20042(m, b, 516)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	Fn20043(m, b)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	bM = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+85)) = uint8(bM)
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if eb != 0 {
		w = bM
		I = H
		x = bK
		goto h
	}
	aD = H
	goto n
y:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+148)))
	if d8 == 3 {
		goto aX
	}
	w = 1
	I = 0
	x = 0
	goto h
z:
	switch bL - 7 {
	case 0, 6:
	default:
		goto H
	}
	if bJ&32 == 0 {
		goto H
	}
	w = 0
	I = H
	x = 2
	goto h
aX:
	aD = 0
	goto n
aV:
	ec = Fn20294(m, l0)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto aW
I:
	*(*int64)(unsafe.Add(a, uint32(be)+40)) = 0
	q = be
	n = da
	goto g
J:
	*(*int64)(unsafe.Add(a, uint32(T)+104)) = bg
	iL = *(*int64)(unsafe.Add(a, uint32(T)+112))
	*(*int64)(unsafe.Add(a, uint32(T)+112)) = iL + bg
	be = c9
	da = T
	goto I
aY:
	Fn20042(m, b, 516)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	Fn20043(m, b)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	iq = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+85)) = uint8(iq)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	if ir&16 == 0 {
		q = l0
		n = b
		goto g
	}
	c9 = l0
	T = b
	bg = 0
	goto J
aZ:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	be = l0
	da = b
	goto I
B:
	iK = *(*int64)(unsafe.Add(a, uint32(bd)+40))
	c9 = bd
	T = c8
	bg = iK
	goto J
f:
	hh = *(*int32)(unsafe.Add(a, uint32(l0)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+508))
	if hi == 0 {
		goto r
	}
	hj = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if hj == 0 {
		goto r
	}
	a4 = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	B = A - 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	cI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if cI <= a4 {
		goto a0
	}
	cJ = cI
	a5 = a4
	al = a4
a1:
	hl = *(*int32)(unsafe.Add(a, uint32(f)+16))
	P = *(*int32)(unsafe.Add(a, uint32(hl+a5<<4)+4))
	if P != 0 {
		goto a2
	}
	a8 = cJ
	an = al
a3:
	cV = a5 + 1
	if cV < a8 {
		cJ = a8
		a5 = cV
		al = an
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	hH = *(*int32)(unsafe.Add(a, uint32(f)+508))
	*(*int32)(unsafe.Add(a, uint32(f)+508)) = hH - 1
	if an != 0 {
		E = an
		goto i
	}
a4:
	if s != 2 {
		goto s
	}
	hI = *(*int32)(unsafe.Add(a, uint32(f)+408))
	if hI == 0 {
		goto s
	}
	a9 = 0
	cW = -1
a5:
	cX = cW + 1
	hJ = *(*int32)(unsafe.Add(a, uint32(f)+384))
	if hJ <= cX {
		goto s
	}
	R = 0
	hK = *(*int32)(unsafe.Add(a, uint32(f)+408))
	C = *(*int32)(unsafe.Add(a, uint32(hK+a9)))
	cY = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if cY == R {
		ao = R
		goto K
	}
	hL = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(hL)))
	hM = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if hM < 2 {
		ao = R
		goto K
	}
	hN = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = hN + 1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+88))
	if c0 == 0 {
		ba = R
		goto L
	}
	hO = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if hO < A {
		ba = R
		goto L
	}
	di = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = di & -268435457
	hP = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, cY, B)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	iG = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = iG | di&268435456
	ba = hP
L:
	Fn20021(m, C)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	ao = ba
K:
	if ao == 0 {
		a9 = a9 + 4
		cW = cX
		goto a5
	}
	E = ao
i:
	if s == 2 {
		goto a6
	}
a7:
	if E == 0 {
		goto r
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if c6&255 != 19 {
		goto a8
	}
	c7 = 0
a9:
	if c7 == 0 {
		goto ba
	}
bb:
	Fn20042(m, b, 516)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	Fn20043(m, b)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	im = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+85)) = uint8(im)
r:
	in = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	if in&16 == 0 {
		q = l0
		n = b
		goto g
	}
	if s == 2 {
		goto aZ
	}
	bd = l0
	c8 = b
	goto B
o:
	if w == 0 {
		s = x
		goto f
	}
	cH = 1
	hf = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if hf == 0 {
		s = cH
		goto f
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+148)))
	switch hg - 2 {
	case 0:
		goto bc
	case 1:
		s = cH
		goto f
	default:
		goto aY
	}
ap:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if ef == 0 {
		goto o
	}
	goto aq
bd:
	if bN != 17 {
		goto M
	}
	hc = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if hc < 2 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	goto p
ar:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+148)))
	if I|base.B2i32(ej != 3) != 0 {
		goto bd
	}
	goto as
ax:
	dh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dh
	iD = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iD & -524289
	hb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hb & -2
	goto p
at:
	ek = Fn20294(m, l0)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	if em&64 == 0 {
		z = 787
		goto e
	}
	bf = 1
	goto C
au:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dg & -8589934593
	z = 11
	goto e
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aE
	aH = 0
	r = aH
	aa = aH
	J = aH
be:
	eu = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aa < eu {
		goto bf
	}
	if J == 0 {
		goto t
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if bY == 0 {
		goto t
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)+232))
	eN = m.T0[bY].(func(*base.Module, int32) int32)(m, eM)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	if eN == 0 {
		goto t
	}
	e = 531
	goto b
bg:
	e = ak
	goto b
u:
	if ak == 0 {
		r = a2
		aa = aa + 1
		J = a3
		goto be
	}
	goto bg
j:
	ak = 0
	a2 = ai
	a3 = aj
	goto u
bf:
	bS = 0
	ev = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bT = ev + aa<<4
	ab = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if ab == bS {
		ai = r
		aj = J
		goto j
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+8)))
	if ew != 2 {
		ak = bS
		a2 = r
		a3 = J
		goto u
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = ex
	k = *(*int32)(unsafe.Add(a, uint32(bU)))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+8)))
	if ey == 1 {
		u = r
		goto v
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	if int32(1)<<(uint(ez)%32)&52 != 0 {
		u = r
		goto v
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	if eA != 0 {
		u = r
		goto v
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	u = r + base.B2i32(eB == 0)
v:
	bV = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if bV != 0 {
		e = bV
		goto b
	}
	ac = 1
	eC = *(*int32)(unsafe.Add(a, uint32(k)+232))
	if eC != 0 {
		ai = u
		aj = ac
		goto j
	}
bh:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	if base.B2i32(4 <= uint32(bW))&base.B2i32(bW != 5) != 0 {
		ai = u
		aj = ac
		goto j
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(k)+13)))
	if eD == 0 {
		goto bi
	}
bj:
	eH = 4
	*(*uint8)(unsafe.Add(a, uint32(k)+18)) = uint8(eH)
	ai = u
	aj = ac
	goto j
bk:
	e = 5
	goto b
bl:
	eI = *(*int32)(unsafe.Add(a, uint32(k)+196))
	eJ = *(*int32)(unsafe.Add(a, uint32(k)+192))
	eK = m.T0[eJ].(func(*base.Module, int32) int32)(m, eI)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	if eK != 0 {
		goto bh
	}
	goto bk
bi:
	bX = *(*int32)(unsafe.Add(a, uint32(k)+64))
	eE = *(*int32)(unsafe.Add(a, uint32(bX)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+28))
	aI = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, bX, 4)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if aI == 5 {
		goto bl
	}
	if aI != 0 {
		ak = aI
		a2 = u
		a3 = ac
		goto u
	}
	goto bj
t:
	bZ = 23768686
	eP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	K = *(*int32)(unsafe.Add(a, uint32(eR)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+15)))
	if b0 != 0 {
		aJ = bZ
		goto N
	}
	eS = *(*int32)(unsafe.Add(a, uint32(K)))
	if eS == 25512936 {
		aJ = bZ
		goto N
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(K)+184))
	if b1 == 0 {
		goto O
	}
	aJ = b1
N:
	eT = Fn28022(m, aJ)
	a = m.M
	if eT&1073741823 == 0 {
		goto O
	}
	if 1 < r {
		goto bm
	}
O:
	if J == 0 {
		goto P
	}
	aK = 4
	b2 = -1
bn:
	b3 = b2 + 1
	eU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if eU <= b3 {
		goto P
	}
	aL = 0
	eV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(eV+aK)))
	if aM == aL {
		ad = aL
		goto Q
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+8)))
	if uint32(eW) < 2 {
		ad = aL
		goto Q
	}
	eX = Fn20019(m, aM, 0)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	ad = eX
Q:
	if ad == 0 {
		aK = aK + 16
		b2 = b3
		goto bn
	}
	e = ad
	goto b
bm:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if b0 == 0 {
		goto bo
	}
bp:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 0
	aQ = 23768686
bq:
	e6 = Fn28022(m, aQ)
	a = m.M
	b8 = aQ
	b9 = e6 & 1073741823
br:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ca
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = b8
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ca
	d = Fn20114(m, b, 8973948, c+80)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	if d == 0 {
		goto bs
	}
	Fn19950(m, 4, c+100)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = int32(uint32(cb) >> 8)
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cb & 255
	j = d + 4
	e9 = Fn19949(m, 13, j+b9, 9016317, c - -64)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(h)+32))
	aR = m.T0[fb].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, j, 0, c+104)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	if aR != 0 {
		v = aR
		goto d
	}
	fd = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if fd == 0 {
		v = aR
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
	Fn19918(m, 13, 8575383, c+48)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	Fn19950(m, 4, c+100)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = int32(uint32(cc) >> 8)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cc & 255
	fg = Fn19949(m, 13, e9, 9016317, c+32)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	fi = *(*int32)(unsafe.Add(a, uint32(h)+32))
	aS = m.T0[fi].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, j, 0, c+104)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	if aS != 0 {
		v = aS
		goto d
	}
	fk = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if fk == 0 {
		v = aS
		goto d
	}
	cd = 1
bt:
	Fn19950(m, 4, c+100)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = int32(uint32(ce) >> 8)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ce & 255
	fm = Fn19949(m, 13, fg, 9016317, c+16)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	fo = *(*int32)(unsafe.Add(a, uint32(h)+32))
	aT = m.T0[fo].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, j, 0, c+104)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	if aT != 0 {
		v = aT
		goto d
	}
	fq = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if fq == 0 {
		v = aT
		goto d
	}
	cf = cd + 1
	if uint32(cf) < 100 {
		cd = cf
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	Fn19918(m, 13, 8573903, c)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if cg == 0 {
		goto R
	}
	fs = m.T0[cg].(func(*base.Module, int32, int32, int32) int32)(m, h, j, 0)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
R:
	aU = c + 108
	aV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	y = Fn19930(m, base.I64_extend_i32_s(aV))
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	if y == 0 {
		goto bu
	}
	if aV != 0 {
		goto bv
	}
bw:
	fv = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ch = m.T0[fv].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, h, j, y, 16406, 0)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	if ch == 0 {
		goto bx
	}
	fx = *(*int32)(unsafe.Add(a, _consts[30]))
	if fx != 0 {
		goto by
	}
bz:
	fF = *(*int32)(unsafe.Add(a, _consts[31]))
	m.T0[fF].(func(*base.Module, int32))(m, y)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	af = ch
S:
	if af != 0 {
		O = af
		goto T
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 0 < ci {
		goto bA
	}
bB:
	fR = *(*int32)(unsafe.Add(a, uint32(i)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+48))
	fT = m.T0[fS].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	if fT&1024 == 0 {
		goto bC
	}
bD:
	aY = 4
	cp = -1
bE:
	cq = cp + 1
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if gQ <= cq {
		goto bF
	}
	gR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(gR+aY)))
	if cr != 0 {
		goto bG
	}
	aZ = 0
bH:
	if aZ == 0 {
		aY = aY + 16
		cp = cq
		goto bE
	}
	Fn20296(m, i)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	Fn19945(m, b, d)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	e = aZ
	goto b
P:
	aN = 4
	b4 = -1
bI:
	b5 = b4 + 1
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if b5 < eZ {
		goto bJ
	}
	Fn20158(m, b, 64)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	e = 0
	goto b
bJ:
	aO = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(e0+aN)))
	if aP == aO {
		ae = aO
		goto U
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+8)))
	if e1 == 0 {
		ae = aO
		goto U
	}
	e2 = Fn20018(m, aP, 0)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	ae = e2
U:
	if ae == 0 {
		aN = aN + 16
		b4 = b5
		goto bI
	}
	e = ae
	goto b
bK:
	b6 = *(*int32)(unsafe.Add(a, uint32(K)+184))
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = b7
	if b6 != 0 {
		aQ = b6
		goto bq
	}
	b8 = 0
	b9 = b7
	goto br
bo:
	e5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if e5 != 25512936 {
		goto bK
	}
	goto bp
bs:
	e = 7
	goto b
bC:
	gJ = *(*int32)(unsafe.Add(a, uint32(i)))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+20))
	cn = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, i, 2)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	if cn == 0 {
		goto bD
	}
	Fn20296(m, i)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if co != 0 {
		goto bL
	}
bM:
	Fn19945(m, b, d)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	e = cn
	goto b
bN:
	cl = *(*int32)(unsafe.Add(a, uint32(i)))
	if cl != 0 {
		goto bO
	}
bP:
	gf = *(*int32)(unsafe.Add(a, _consts[30]))
	if gf != 0 {
		goto bQ
	}
bR:
	gn = *(*int32)(unsafe.Add(a, _consts[31]))
	m.T0[gn].(func(*base.Module, int32))(m, i)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if cm != 0 {
		goto bS
	}
bT:
	gs = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(gs) <= uint32(d) {
		goto V
	}
	gt = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(gt) <= uint32(d) {
		goto bU
	}
	gv = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(d) < uint32(gv) {
		goto V
	}
	gw = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(d))) = gw
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = d
	e = L
	goto b
T:
	if b == 0 {
		goto W
	}
	fV = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(fV) <= uint32(d) {
		goto X
	}
	fW = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(fW) <= uint32(d) {
		goto bV
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(d) < uint32(fY) {
		goto X
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(d))) = fZ
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = d
	e = O
	goto b
d:
	if v != 0 {
		O = v
		goto T
	}
	goto R
bu:
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	af = 7
	goto S
bv:
	base.MemoryFill(m, y, int32(0), aV)
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint32(aU))) = y
	af = 0
	goto S
by:
	fy = *(*int32)(unsafe.Add(a, _consts[32]))
	fz = m.T0[fy].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	fB = 25704416
	fC = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = fC - fz
	fD = 25704452
	fE = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = fE - 1
	goto bz
bA:
	aW = 4
	ag = ci
	cj = 0
	F = 0
bW:
	fH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(fH+aW)))
	if aX == 0 {
		N = ag
		aq = F
		goto w
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+8)))
	if fI != 2 {
		N = ag
		aq = F
		goto w
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	ah = *(*int32)(unsafe.Add(a, uint32(fK)+188))
	if ah == 0 {
		N = ag
		aq = F
		goto w
	}
	fL = Fn28022(m, ah)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(i)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+12))
	L = m.T0[fN].(func(*base.Module, int32, int32, int32, int64) int32)(m, i, ah, fL&1073741823+1, F)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	if L != 0 {
		goto bN
	}
	fP = Fn28022(m, ah)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	N = fQ
	aq = F + base.I64_extend_i32_u(fP&1073741823+1)
w:
	ck = cj + 1
	if ck < N {
		aW = aW + 16
		ag = N
		cj = ck
		F = aq
		goto bW
	}
	goto bB
W:
	f2 = *(*int32)(unsafe.Add(a, _consts[30]))
	if f2 != 0 {
		goto bX
	}
bY:
	ga = *(*int32)(unsafe.Add(a, _consts[31]))
	m.T0[ga].(func(*base.Module, int32))(m, d)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	e = O
	goto b
X:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if f0 == 0 {
		goto W
	}
	Fn19923(m, b, d)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	e = O
	goto b
bV:
	fX = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = fX
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = d
	e = O
	goto b
bX:
	f3 = *(*int32)(unsafe.Add(a, _consts[32]))
	f4 = m.T0[f3].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	f6 = 25704416
	f7 = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = f7 - f4
	f8 = 25704452
	f9 = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = f9 - 1
	goto bY
bO:
	gc = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	gd = m.T0[gc].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto bP
bQ:
	gg = *(*int32)(unsafe.Add(a, _consts[32]))
	gh = m.T0[gg].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	gj = 25704416
	gk = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = gk - gh
	gl = 25704452
	gm = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = gm - 1
	goto bR
bS:
	gq = m.T0[cm].(func(*base.Module, int32, int32, int32) int32)(m, h, j, 0)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	goto bT
V:
	gx = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if gx != 0 {
		goto bZ
	}
	gz = *(*int32)(unsafe.Add(a, _consts[30]))
	if gz != 0 {
		goto b0
	}
b1:
	gH = *(*int32)(unsafe.Add(a, _consts[31]))
	m.T0[gH].(func(*base.Module, int32))(m, d)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	e = L
	goto b
bU:
	gu = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = gu
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = d
	e = L
	goto b
bZ:
	Fn19923(m, b, d)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	e = L
	goto b
b0:
	gA = *(*int32)(unsafe.Add(a, _consts[32]))
	gB = m.T0[gA].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	gD = 25704416
	gE = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = gE - gB
	gF = 25704452
	gG = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = gG - 1
	goto b1
bL:
	gN = m.T0[co].(func(*base.Module, int32, int32, int32) int32)(m, h, j, 0)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	goto bM
bF:
	Fn20296(m, i)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if cs == 0 {
		goto b2
	}
	ct = m.T0[cs].(func(*base.Module, int32, int32, int32) int32)(m, h, j, 1)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	Fn19945(m, b, d)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	if ct != 0 {
		e = ct
		goto b
	}
b3:
	cu = *(*int32)(unsafe.Add(a, _consts[35]))
	if cu != 0 {
		goto b4
	}
b5:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 0 < cv {
		goto b6
	}
b7:
	cA = *(*int32)(unsafe.Add(a, _consts[36]))
	if cA != 0 {
		goto b8
	}
b9:
	Fn20158(m, b, 64)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	e = 0
	goto b
bG:
	gS = Fn20019(m, cr, j)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	aZ = gS
	goto bH
b2:
	Fn19945(m, b, d)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	goto b3
b4:
	m.T0[cu].(func(*base.Module))(m)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	goto b5
b6:
	cw = 0
	a0 = 4
	cx = cv
ca:
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(g1+a0)))
	if cy != 0 {
		goto cb
	}
	a1 = cx
cc:
	cz = cw + 1
	if cz < a1 {
		cw = cz
		a0 = a0 + 16
		cx = a1
		goto ca
	}
	goto b7
cb:
	g2 = Fn20018(m, cy, 1)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a1 = g4
	goto cc
b8:
	m.T0[cA].(func(*base.Module))(m)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	goto b9
ay:
	cB = 5
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	if g7&64 == 0 {
		z = cB
		goto e
	}
	bf = cB
	goto C
az:
	cE = 0
	g8 = m.T0[cD].(func(*base.Module, int32, int32, int32) int32)(m, cC, cE, cE)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	cF = g8
	goto aA
M:
	Fn20042(m, b, 0)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	goto p
bc:
	s = 2
	goto f
a0:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	hk = *(*int32)(unsafe.Add(a, uint32(f)+508))
	*(*int32)(unsafe.Add(a, uint32(f)+508)) = hk - 1
	goto a4
a2:
	if base.B2i32(s != 2) == 0 {
		goto cd
	}
ce:
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if hn != 2 {
		Q = 0
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ho
	p = *(*int32)(unsafe.Add(a, uint32(t)))
	cL = *(*int32)(unsafe.Add(a, uint32(p)+44))
	if cL != 0 {
		Q = cL
		goto k
	}
	hp = *(*int32)(unsafe.Add(a, uint32(p)+104))
	if hp < A {
		goto l
	}
	a6 = A*48 - 32
	cM = B
cf:
	hq = *(*int32)(unsafe.Add(a, uint32(p)+100))
	hr = *(*int32)(unsafe.Add(a, uint32(hq+a6)))
	Fn20033(m, hr)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	cN = cM + 1
	ht = *(*int32)(unsafe.Add(a, uint32(p)+104))
	if cN < ht {
		a6 = a6 + 48
		cM = cN
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(p)+104)) = B
	hu = *(*int32)(unsafe.Add(a, uint32(p)+100))
	am = hu + B*48
	hv = *(*int32)(unsafe.Add(a, uint32(am)+28))
	if hv == 0 {
		goto l
	}
	cO = *(*int32)(unsafe.Add(a, uint32(p)+72))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	if cP == 0 {
		goto l
	}
	if cP != 23767432 {
		goto cg
	}
	iE = int64(*(*uint32)(unsafe.Add(a, uint32(am)+24)))
	iF = *(*int64)(unsafe.Add(a, uint32(p)+168))
	cQ = Fn20251(m, cO, iE*(iF+4))
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	hy = *(*int32)(unsafe.Add(a, uint32(am)+24))
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = hy
	if cQ != 0 {
		Q = cQ
		goto k
	}
l:
	if 0 < A {
		goto Y
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(t)+24)))
	if hz&16 == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = 0
Y:
	hA = Fn20009(m, t)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	hC = *(*int32)(unsafe.Add(a, uint32(t)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(hD)+28))
	cR = 8
	cS = int32(uint32((a7^base.I32_rotr(a7, int32(16)))&-16711936)>>(uint(cR)%32)) ^ base.I32_rotr(a7, cR)
	if cS != 0 {
		goto ch
	}
	hE = *(*int32)(unsafe.Add(a, uint32(t)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+28))
	cT = hF
ci:
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = cT
	Q = hA
k:
	hG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if al != 0 {
		goto cj
	}
	cU = Q
ck:
	a8 = hG
	an = cU
	goto a3
cd:
	cK = Fn20301(m, P, 2, B)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	if cK != 0 {
		Q = cK
		goto k
	}
	goto ce
cg:
	hw = *(*int32)(unsafe.Add(a, uint32(am)+24))
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = hw
	goto l
ch:
	cT = cS
	goto ci
cj:
	cU = al
	goto ck
s:
	hS = *(*int32)(unsafe.Add(a, uint32(f)+408))
	if hS == 0 {
		goto cl
	}
	bb = 0
	c1 = -1
cm:
	c2 = c1 + 1
	hT = *(*int32)(unsafe.Add(a, uint32(f)+384))
	if hT <= c2 {
		goto cn
	}
	S = 0
	hU = *(*int32)(unsafe.Add(a, uint32(f)+408))
	D = *(*int32)(unsafe.Add(a, uint32(hU+bb)))
	c3 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if c3 == S {
		ap = S
		goto Z
	}
	hV = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(hV)))
	hW = *(*int32)(unsafe.Add(a, uint32(c4)))
	if hW < 2 {
		ap = S
		goto Z
	}
	hX = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = hX + 1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+84))
	if c5 == 0 {
		bc = S
		goto aa
	}
	hY = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if hY < A {
		bc = S
		goto aa
	}
	dj = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = dj & -268435457
	hZ = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, c3, B)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	iH = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = iH | dj&268435456
	bc = hZ
aa:
	Fn20021(m, D)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	ap = bc
Z:
	if ap == 0 {
		bb = bb + 4
		c1 = c2
		goto cm
	}
	E = ap
	goto i
cl:
	E = 0
	goto i
cn:
	E = 0
	goto i
a6:
	iI = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(f)+512)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(f)+520)) = iJ
	goto a7
a8:
	c7 = c6
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = E
	l = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if l == 0 {
		goto m
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(h2) <= uint32(l) {
		goto ab
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(h3) <= uint32(l) {
		goto co
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(l) < uint32(h5) {
		goto ab
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(l))) = h6
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	goto bb
ab:
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if h7 != 0 {
		goto cp
	}
	h9 = *(*int32)(unsafe.Add(a, _consts[30]))
	if h9 != 0 {
		goto cq
	}
cr:
	ii = *(*int32)(unsafe.Add(a, _consts[31]))
	m.T0[ii].(func(*base.Module, int32))(m, l)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	goto m
co:
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(l))) = h4
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = l
	goto m
cp:
	Fn19923(m, b, l)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	goto m
cq:
	ia = *(*int32)(unsafe.Add(a, _consts[32]))
	ib = m.T0[ia].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	id = 25704416
	ie = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = ie - ib
	ig = 25704452
	ih = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = ih - 1
	goto cr
aB:
	dc = db
	goto aC
aD:
	iv = *(*int32)(unsafe.Add(a, uint32(n)+192))
	*(*int32)(unsafe.Add(a, uint32(n)+192)) = iv - 1
	goto aE
aF:
	dd = 5
	iy = *(*int32)(unsafe.Add(a, uint32(q)+36))
	if iy == dd {
		goto cs
	}
	de = 0
ct:
	df = de
	goto aG
cs:
	de = dd
	goto ct
}
func Fn21193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	a := m.M
	var lo, b, aQ, lp, aR, lq, lr, ls, lt, eY, eZ, lu, e0, lv, lw, lx int32
	var ly, lz, lA, lB, lC, lD, lE, lF, e1, lG, lH, lI, lJ, lK, lL, e2 int32
	var lM, lN, x, lO, lP, lQ, lR, lS, lT, e3, lU, lV, lW, e4, cB, cC int32
	var cD, k, A, c, lX, bq, lY, lZ, l5, l6, br, l7, e5, l, l8, d int32
	var e6, l9, ma, mb, mc, aD, e7, md, me, mf, mg, mh, mi, mj, mk, ml int32
	var mm, mn, mo, D, E, cE, e8, e9, fa, cF, fb, aS, fc, bs, fd, cG int32
	var fe, ff, cH, bt, fg, fh, fi, fj, fk, fl, mp, fm, F, aT, fn, cI int32
	var mq, cJ, fo, mr, cK, G, H, cL, fp, fq, fr, cM, fs, aU, ft, bu int32
	var fu, cN, fv, fw, cO, bv, fx, fy, fz, fA, fB, fC, ms, fD, I, cP int32
	var aV, cQ, fE, mt, aW, mu, n, fF, cR, fG, fH, fI, J, cS, fJ, fK int32
	var fL, cT, fM, aX, fN, bw, fO, cU, fP, fQ, cV, bx, fR, fS, fT, fU int32
	var fV, fW, mv, fX, K, mw, by, bz, cW, fY, fZ, f0, cX, L, N, cY int32
	var f1, f2, f3, cZ, f4, aY, f5, bA, f6, c0, f7, f8, c1, bB, f9, ga int32
	var gb, gc, gd, ge, mx, gf, O, gg, o, gh, c2, gi, gj, gk, P, c3 int32
	var gl, gm, gn, c4, gp, aZ, gq, bC, gr, c5, gs, gt, c6, bD, gu, gv int32
	var gw, gx, gy, gz, my, gA, Q, mz, bE, bF, c7, gB, gC, mA, bG, p int32
	var mB, gD, mC, gE, aB, i, mD, a0, mE, gF, mF, mG, gG, B, gH, mH int32
	var mI, mJ, q, gI, gJ, gK, r, gL, c8, gM, gN, gO, R, c9, gP, gQ int32
	var gR, da, gS, a1, gT, bH, gU, db, gV, gW, dc, bI, gX, gY, gZ, g0 int32
	var g1, mK, g2, mL, a2, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV, mW int32
	var mX, dd, aE, g3, mY, mZ, g4, g5, s, g6, de, g7, g8, g9, S, df int32
	var ha, hb, hc, dg, hd, a3, he, bJ, hf, dh, hg, hh, di, bK, hi, hj int32
	var hk, hl, hm, hn, m0, ho, T, m1, a4, bL, hp, m2, m3, m4, m5, m6 int32
	var dj, e, m7, bM, aF, m8, m9, na, a5, a6, dk, bN, nb, dl, dm, nc int32
	var nd, hq, hr, aG, dn, bO, hs, ne, ht, hu, nf, ng, nh, hv, bP, hw int32
	var hx, do, dp, hy, ni, dq, hz, dr, aw, nj, nk, nl, nm, nn, no, np int32
	var nq, hA, a7, hB, hC, nr, aH, aI, ns, aJ, hD, hE, nt, nu, nv, nw int32
	var hF, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, hG, nJ, nK int32
	var nL, nM, nN, nO, nP, ds, nQ, nR, a8, f, bQ, nS, nT, hH, dt, hI int32
	var hJ, t, hK, du, hL, hM, hN, U, dv, hO, hP, hQ, dw, hR, a9, hS int32
	var bR, hT, dx, hU, hV, dy, bS, hW, hX, hY, hZ, h0, h1, nU, h2, V int32
	var nV, bT, bU, h3, dz, h4, bV, nW, nX, h5, nY, g, h6, nZ, n0, n1 int32
	var ba, bb, dA, bW, n2, dB, dC, n3, n4, h7, h8, aK, dD, bX, h9, n5 int32
	var ia, ib, n6, n7, n8, ic, bY, id, ie, dE, dF, ig, n9, dG, ih, dH int32
	var ax, oa, ob, oc, od, oe, of, og, oh, ii, dI, ij, ik, il, W, X int32
	var dJ, im, in, io, dK, ip, bc, iq, bZ, ir, dL, is, it, dM, b0, iu int32
	var iv, iw, ix, iy, iz, oi, iA, Y, b1, iB, oj, ok, ol, dN, dO, om int32
	var on, iC, dP, dQ, dR, dS, u, iD, dT, iE, iF, iG, Z, dU, iH, iI int32
	var iJ, dV, iK, bd, iL, b2, iM, dW, iN, iO, dX, b3, iP, iQ, iR, iS int32
	var iT, iU, oo, iV, aa, op, b4, b5, dY, iW, iX, iY, iZ, C, dZ, ab int32
	var ac, d0, i0, i1, i2, d1, i3, be, i4, b6, i5, d2, i6, i7, d3, b7 int32
	var i8, i9, ja, jb, jc, jd, oq, je, ad, jf, ae, af, d4, jg, jh, ji int32
	var d5, jj, bf, jk, b8, jl, d6, jm, jn, d7, b9, jo, jp, jq, jr, js int32
	var jt, or, ju, ag, ah, ai, d8, jv, jw, jx, d9, jy, bg, jz, ca, jA int32
	var ea, jB, jC, eb, cb, jD, jE, jF, jG, jH, jI, os, jJ, aj, ec, cc int32
	var ak, al, ed, jK, jL, jM, ee, jN, bh, jO, cd, jP, ef, jQ, jR, eg int32
	var ce, jS, jT, jU, jV, jW, jX, ot, jY, am, jZ, ou, ov, cf, j0, ow int32
	var ox, oy, eh, ei, cg, j1, oz, oA, oB, ej, ch, j2, oC, oD, ek, oE int32
	var ci, cj, el, em, an, oF, en, oG, j3, oH, oI, j4, eo, j5, oJ, oK int32
	var oL, oM, oN, oO, oP, oQ, oR, oS, oT, oU, oV, oW, oX, oY, oZ, o0 int32
	var o1, o2, o3, o4, j6, o5, o6, bi, ay, o7, j7, o8, j8, o9, pa, j9 int32
	var ep, ka, pb, pc, pd, pe, pf, pg, ph, pi, pj, pk, pl, pm, ao, ck int32
	var pn, po, kb, kc, aC, v, kd, eq, ke, kf, kg, ap, er, kh, ki, kj int32
	var es, kk, bj, kl, cl, km, et, kn, ko, eu, cm, kp, kq, kr, ks, kt int32
	var ku, pp, kv, aq, pq, cn, co, kw, kx, pr, ps, cp, pt, ky, pu, pv int32
	var pw, px, py, pz, y, z, ar, pA, kz, ev, aL, kA, pB, ew, kB, ex int32
	var cq, ey, w, kC, ez, kD, kE, kF, as, eA, kG, kH, kI, eB, kJ, bk int32
	var kK, cr, kL, eC, kM, kN, eD, cs, kO, kP, kQ, kR, kS, kT, pC, kU int32
	var at, pD, ct, cu, kV, cv, h, kW, kX, aM, pE, pF, pG, bl, bm, eE int32
	var cw, pH, eF, eG, pI, pJ, kY, kZ, aN, eH, cx, k0, pK, k1, k2, pL int32
	var pM, pN, k3, cy, k4, k5, eI, eJ, k6, pO, eK, k7, eL, az, pP, pQ int32
	var pR, pS, pT, pU, pV, pW, k8, eM, cz, k9, eN, la, pX, pY, eO, eP int32
	var pZ, p0, p1, p2, p3, p4, p5, p6, p7, p8, p9, qa, qb, qc int32
	var qd, qe, lb, qf, lc, ld, le, aO, qg, eQ, lf, eR, au, eS, lg, j int64
	var eT, lh, qh, qi, bn, qj, cA, li, bo, aA, lj, eU, aP, qk, lk, bp int64
	var ql, ll, eV, lm, eW, av, eX, ln int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lz, lB, lG, mj, ml, mR, mT, nB, nD, nM, nO, oP, oR, oZ, o1, ph
	_, _, _ = pj, p4, p6
	lo = m.G0
	b = lo - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	lp = *(*int32)(unsafe.Add(a, uint32(aQ)+112))
	if lp == 5 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	qd = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 5
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = qd
	aR = Fn19948(m, 9244629, b+128)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	lr = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if lr == 0 {
		goto ac
	}
	if aR == 0 {
		goto u
	}
ad:
	lv = *(*int32)(unsafe.Add(a, _consts[30]))
	if lv != 0 {
		goto ae
	}
af:
	lD = *(*int32)(unsafe.Add(a, _consts[31]))
	m.T0[lD].(func(*base.Module, int32))(m, aR)
	a = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	lF = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if lF != 0 {
		goto u
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	lG = Fn19972(m, e1)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	lI = Fn19978(m, e1)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	lK = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if lK == 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(aQ)+112)) = 5
	lL = *(*int32)(unsafe.Add(a, uint32(aQ)+116))
	*(*int32)(unsafe.Add(a, uint32(aQ)+116)) = lL + 1
u:
	e2 = 0
	Fn21173(m, l0, l1, 64, e2, l2, l3, -1, e2, b+148)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	lN = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if lN != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+148))
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if lO != 0 {
		goto b
	}
	lP = *(*int32)(unsafe.Add(a, uint32(x)+72))
	lQ = int32(*(*uint16)(unsafe.Add(a, uint32(lP)+4)))
	qe = *(*int64)(unsafe.Add(a, uint32(x+lQ*104)+168))
	if l4 <= qe {
		goto I
	}
J:
	Fn21144(m, l0, x, 1, l4)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	lS = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if lS != 0 {
		goto b
	}
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if lT != 0 {
		goto b
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(x)+56))
	lU = *(*int32)(unsafe.Add(a, uint32(x)+72))
	lV = int32(*(*uint16)(unsafe.Add(a, uint32(lU)+4)))
	lb = *(*int64)(unsafe.Add(a, uint32(x+lV*104)+168))
	if base.B2i32(e3 == 0)&base.B2i32(l4 <= lb) != 0 {
		goto I
	}
	if e3 == 0 {
		goto J
	}
	if l4 < lb {
		goto J
	}
I:
	lW = *(*int32)(unsafe.Add(a, uint32(x)+72))
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(lW)+4)))
	qf = *(*int64)(unsafe.Add(a, uint32(x+e4*104)+168))
	if l4 != qf {
		goto b
	}
	cB = x + e4*104
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+92))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	k = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	A = cD - k
	c = *(*int32)(unsafe.Add(a, uint32(cC)))
	lX = *(*int32)(unsafe.Add(a, uint32(cB)+80))
	bq = *(*int32)(unsafe.Add(a, uint32(lX)))
	lY = *(*int32)(unsafe.Add(a, uint32(l0)))
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+68))
	l5 = Fn19928(m)
	a = m.M
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	if l5 == 0 {
		goto ai
	}
aj:
	if A < -15 {
		l = 0
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
b:
	qa = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn21127(m, qa)
	a = m.M
	qb = m.ExcPending
	if qb == 0 {
		qc = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		m.G0 = b + 192
		return qc
	}
a:
	return 0
ac:
	if aR == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
		goto u
	}
	ls = *(*int32)(unsafe.Add(a, uint32(l0)))
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	eY = 0
	eZ = Fn19971(m, lt, aR, -1, 133, eY, b+184, eY)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	if eZ == 1 {
		goto ak
	}
	e0 = eZ
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = e0
	goto ad
ak:
	e0 = 11
	goto al
ae:
	lw = *(*int32)(unsafe.Add(a, _consts[32]))
	lx = m.T0[lw].(func(*base.Module, int32) int32)(m, aR)
	a = m.M
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	lz = 25704416
	lA = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = lA - lx
	lB = 25704452
	lC = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = lC - 1
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = lI
	goto ah
x:
	l8 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if l8 != 0 {
		goto b
	}
	if A != 0 {
		goto am
	}
an:
	d = cB + 80
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l9 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if e6 == l9 {
		goto ao
	}
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aD = mb | mc<<8
ap:
	if cD < aD {
		goto aq
	}
	D = aD + c
	E = b + 176
	cE = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	if 0 <= cE {
		goto ar
	}
	e8 = 255
	e9 = cE & e8
	fa = int32(*(*int8)(unsafe.Add(a, uint32(D)+1)))
	cF = fa & e8
	if 0 <= fa {
		goto as
	}
	fb = int32(*(*int8)(unsafe.Add(a, uint32(D)+2)))
	aS = (fb&127 | e9<<14) & 2080895
	if 0 <= fb {
		goto at
	}
	fc = int32(*(*int8)(unsafe.Add(a, uint32(D)+3)))
	bs = (cF<<14 | fc&127) & 2080895
	if 0 <= fc {
		goto au
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	cG = fd | aS<<14
	fe = base.I32_extend8_s(fd)
	if 0 <= fe {
		goto av
	}
	ff = int32(*(*int8)(unsafe.Add(a, uint32(D)+5)))
	cH = ff&255 | bs<<14
	bt = bs | aS<<7
	if 0 <= ff {
		goto aw
	}
	fg = int32(*(*int8)(unsafe.Add(a, uint32(D)+6)))
	fh = fg&255 | cG<<14
	if 0 <= fg {
		goto ax
	}
	fj = int32(*(*int8)(unsafe.Add(a, uint32(D)+7)))
	fk = fj&255 | cH<<14
	fl = fh & 2080895
	if 0 <= fj {
		goto ay
	}
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	fm = 15
	*(*int64)(unsafe.Add(a, uint32(E))) = base.I64_extend_i32_u(fk<<8&532709120|(mp|fl<<(uint(fm)%32))) | base.I64_extend_i32_u(int32(uint32(fe)>>3)&fm|bt<<4)<<32
	F = 9
c:
	aT = F + aD
	fn = 1
	if lZ == fn {
		goto az
	}
	n = aT + c
	fF = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	cR = fF & 255
	if 0 <= fF {
		by = cR
		bz = fn
		goto y
	}
	fG = int32(*(*int8)(unsafe.Add(a, uint32(n)+1)))
	fH = fG & 255
	if 0 <= fG {
		goto aA
	}
	fI = int32(*(*int8)(unsafe.Add(a, uint32(n)+2)))
	if 0 <= fI {
		goto aB
	}
	J = b + 184
	cS = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if 0 <= cS {
		goto aC
	}
	fJ = 255
	fK = cS & fJ
	fL = int32(*(*int8)(unsafe.Add(a, uint32(n)+1)))
	cT = fL & fJ
	if 0 <= fL {
		goto aD
	}
	fM = int32(*(*int8)(unsafe.Add(a, uint32(n)+2)))
	aX = (fM&127 | fK<<14) & 2080895
	if 0 <= fM {
		goto aE
	}
	fN = int32(*(*int8)(unsafe.Add(a, uint32(n)+3)))
	bw = (cT<<14 | fN&127) & 2080895
	if 0 <= fN {
		goto aF
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	cU = fO | aX<<14
	fP = base.I32_extend8_s(fO)
	if 0 <= fP {
		goto aG
	}
	fQ = int32(*(*int8)(unsafe.Add(a, uint32(n)+5)))
	cV = fQ&255 | bw<<14
	bx = bw | aX<<7
	if 0 <= fQ {
		goto aH
	}
	fR = int32(*(*int8)(unsafe.Add(a, uint32(n)+6)))
	fS = fR&255 | cU<<14
	if 0 <= fR {
		goto aI
	}
	fU = int32(*(*int8)(unsafe.Add(a, uint32(n)+7)))
	fV = fU&255 | cV<<14
	fW = fS & 2080895
	if 0 <= fU {
		goto aJ
	}
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	fX = 15
	*(*int64)(unsafe.Add(a, uint32(J))) = base.I64_extend_i32_u(fV<<8&532709120|(mv|fW<<(uint(fX)%32))) | base.I64_extend_i32_u(int32(uint32(fP)>>3)&fX|bx<<4)<<32
	K = 9
d:
	mw = *(*int32)(unsafe.Add(a, uint32(b)+184))
	by = mw & 2147483647
	bz = K
y:
	le = *(*int64)(unsafe.Add(a, uint32(d)+24))
	cW = aT + bz
	if base.I64_extend_i32_s(cW) < le {
		goto aK
	}
	gB = aD
	gC = cW
aL:
	mA = *(*int32)(unsafe.Add(a, uint32(d)+96))
	bG = mA + gC
	p = gB
K:
	if bG < k {
		goto aM
	}
	mB = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if mB != 0 {
		goto aN
	}
	gD = *(*int32)(unsafe.Add(a, uint32(d)))
	mC = *(*int32)(unsafe.Add(a, uint32(l0)))
	gE = *(*int32)(unsafe.Add(a, uint32(mC)+68))
	aB = 1
	aO = base.I64_extend_i32_s(e6 + aB)
aO:
	qg = int64(*(*int32)(unsafe.Add(a, uint32(gD)+8)))
	if qg < aO {
		a8 = aB
		goto v
	}
	eQ = int64(*(*uint32)(unsafe.Add(a, uint32(gD))))
	lf = aO + eQ<<37
	i = Fn21160(m, l0, lf)
	a = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	if i == 0 {
		a8 = aB
		goto v
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if a0 <= 3 {
		goto aP
	}
	gF = *(*int32)(unsafe.Add(a, uint32(i)))
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(gF)+2)))
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(gF)+3)))
	gG = mF<<8 | mG
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = gG
	B = gG
aQ:
	if base.B2i32(B <= a0)&base.B2i32(4 <= B) == 0 {
		goto aR
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	gI = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	gJ = 8
	gK = gI<<(uint(gJ)%32) | int32(uint32(gI)>>(uint(gJ)%32))
	if gK&65535 != 0 {
		goto aS
	}
	if a0 <= B {
		goto L
	}
	r = B + q
	gL = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	c8 = gL & 255
	if 0 <= gL {
		a2 = c8
		goto z
	}
	gM = int32(*(*int8)(unsafe.Add(a, uint32(r)+1)))
	gN = gM & 255
	if 0 <= gM {
		goto aT
	}
	gO = int32(*(*int8)(unsafe.Add(a, uint32(r)+2)))
	if 0 <= gO {
		goto aU
	}
	R = b + 184
	c9 = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	if 0 <= c9 {
		goto aV
	}
	gP = 255
	gQ = c9 & gP
	gR = int32(*(*int8)(unsafe.Add(a, uint32(r)+1)))
	da = gR & gP
	if 0 <= gR {
		goto aW
	}
	gS = int32(*(*int8)(unsafe.Add(a, uint32(r)+2)))
	a1 = (gS&127 | gQ<<14) & 2080895
	if 0 <= gS {
		goto aX
	}
	gT = int32(*(*int8)(unsafe.Add(a, uint32(r)+3)))
	bH = (da<<14 | gT&127) & 2080895
	if 0 <= gT {
		goto aY
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	db = gU | a1<<14
	gV = base.I32_extend8_s(gU)
	if 0 <= gV {
		goto aZ
	}
	gW = int32(*(*int8)(unsafe.Add(a, uint32(r)+5)))
	dc = gW&255 | bH<<14
	bI = bH | a1<<7
	if 0 <= gW {
		goto a0
	}
	gX = int32(*(*int8)(unsafe.Add(a, uint32(r)+6)))
	gY = gX&255 | db<<14
	if 0 <= gX {
		goto a1
	}
	gZ = int32(*(*int8)(unsafe.Add(a, uint32(r)+7)))
	g0 = gZ&255 | dc<<14
	g1 = gY & 2080895
	if 0 <= gZ {
		goto a2
	}
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	g2 = 15
	*(*int64)(unsafe.Add(a, uint32(R))) = base.I64_extend_i32_u(g0<<8&532709120|(mK|g1<<(uint(g2)%32))) | base.I64_extend_i32_u(int32(uint32(gV)>>3)&g2|bI<<4)<<32
e:
	mL = *(*int32)(unsafe.Add(a, uint32(b)+184))
	a2 = mL & 2147483647
z:
	if a2 == 0 {
		goto L
	}
	dd = aB
	aE = a2
a3:
	if gE == 1 {
		goto t
	}
	eR = eQ<<37 + aO
	if base.B2i32(uint32(aE) < uint32(B))&base.B2i32(3 < uint32(aE)) == 0 {
		goto a4
	}
	g4 = aE - 4
	g5 = 0
	if uint32(a0) <= uint32(B) {
		aH = g5
		aI = g5
		goto A
	}
	s = B + q
	g6 = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	de = g6 & 255
	if 0 <= g6 {
		a4 = de
		bL = 1
		goto B
	}
	g7 = int32(*(*int8)(unsafe.Add(a, uint32(s)+1)))
	g8 = g7 & 255
	if 0 <= g7 {
		goto a5
	}
	g9 = int32(*(*int8)(unsafe.Add(a, uint32(s)+2)))
	if 0 <= g9 {
		goto a6
	}
	S = b + 184
	df = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if 0 <= df {
		goto a7
	}
	ha = 255
	hb = df & ha
	hc = int32(*(*int8)(unsafe.Add(a, uint32(s)+1)))
	dg = hc & ha
	if 0 <= hc {
		goto a8
	}
	hd = int32(*(*int8)(unsafe.Add(a, uint32(s)+2)))
	a3 = (hd&127 | hb<<14) & 2080895
	if 0 <= hd {
		goto a9
	}
	he = int32(*(*int8)(unsafe.Add(a, uint32(s)+3)))
	bJ = (dg<<14 | he&127) & 2080895
	if 0 <= he {
		goto ba
	}
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	dh = hf | a3<<14
	hg = base.I32_extend8_s(hf)
	if 0 <= hg {
		goto bb
	}
	hh = int32(*(*int8)(unsafe.Add(a, uint32(s)+5)))
	di = hh&255 | bJ<<14
	bK = bJ | a3<<7
	if 0 <= hh {
		goto bc
	}
	hi = int32(*(*int8)(unsafe.Add(a, uint32(s)+6)))
	hj = hi&255 | dh<<14
	if 0 <= hi {
		goto bd
	}
	hl = int32(*(*int8)(unsafe.Add(a, uint32(s)+7)))
	hm = hl&255 | di<<14
	hn = hj & 2080895
	if 0 <= hl {
		goto be
	}
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	ho = 15
	*(*int64)(unsafe.Add(a, uint32(S))) = base.I64_extend_i32_u(hm<<8&532709120|(m0|hn<<(uint(ho)%32))) | base.I64_extend_i32_u(int32(uint32(hg)>>3)&ho|bK<<4)<<32
	T = 9
f:
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	a4 = m1 & 2147483647
	bL = T
B:
	if uint32(a4) < uint32(aE) {
		goto bf
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if m4 != 0 {
		goto t
	}
	m5 = Fn19928(m)
	a = m.M
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	if m5 == 0 {
		goto bg
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
t:
	nI = *(*int32)(unsafe.Add(a, _consts[30]))
	if nI == 0 {
		ds = dd
		goto M
	}
	hG = dd
bi:
	nJ = *(*int32)(unsafe.Add(a, _consts[32]))
	nK = m.T0[nJ].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	nM = 25704416
	nN = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = nN - nK
	nO = 25704452
	nP = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = nP - 1
	ds = hG
M:
	nQ = *(*int32)(unsafe.Add(a, _consts[31]))
	m.T0[nQ].(func(*base.Module, int32))(m, i)
	a = m.M
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	a8 = ds
v:
	f = k
	bQ = a8
bj:
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+100)))
	if nS == 0 {
		goto bk
	}
bl:
	g = p + c
	j = *(*int64)(unsafe.Add(a, uint32(b)+176))
	if uint64(j) <= 127 {
		goto bm
	}
	if uint64(j) <= 16383 {
		goto bn
	}
	if uint64(j) <= 72057594037927935 {
		goto bo
	}
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(j)
	dH = base.I32_wrap_i64(j)
	ax = 128
	oa = int32(uint32(dH)>>8) | ax
	*(*uint8)(unsafe.Add(a, uint32(g)+7)) = uint8(oa)
	ob = int32(uint32(dH)>>15) | ax
	*(*uint8)(unsafe.Add(a, uint32(g)+6)) = uint8(ob)
	oc = int32(uint32(dH)>>22) | ax
	*(*uint8)(unsafe.Add(a, uint32(g)+5)) = uint8(oc)
	od = base.I32_wrap_i64(int64(uint64(j)>>29)) | ax
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(od)
	oe = base.I32_wrap_i64(int64(uint64(j)>>36)) | ax
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(oe)
	of = base.I32_wrap_i64(int64(uint64(j)>>43)) | ax
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(of)
	og = base.I32_wrap_i64(int64(uint64(j)>>50)) | ax
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(og)
	oh = base.I32_wrap_i64(int64(uint64(j)>>57)) | ax
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(oh)
	ii = 9
bp:
	dI = ii
N:
	ij = dI + p
	ik = 1
	*(*uint8)(unsafe.Add(a, uint32(c+ij))) = uint8(ik)
	y = f
	z = ij + ik
	ar = 0
g:
	pA = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if pA == 0 {
		goto bq
	}
br:
	if l == 0 {
		goto b
	}
	p0 = *(*int32)(unsafe.Add(a, _consts[30]))
	if p0 != 0 {
		goto bs
	}
bt:
	p8 = *(*int32)(unsafe.Add(a, _consts[31]))
	m.T0[p8].(func(*base.Module, int32))(m, l)
	a = m.M
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	goto b
bu:
	e5 = base.I32_wrap_i64(lc)
	if e5 == 0 {
		l = br
		goto x
	}
	base.MemoryFill(m, br, int32(0), e5)
	l = br
	goto x
ai:
	lc = base.I64_extend_i32_s(A) + 16
	br = Fn19930(m, lc)
	a = m.M
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	if br != 0 {
		goto bu
	}
	goto aj
am:
	base.MemoryCopy(m, l, c+k, A)
	goto an
ao:
	ma = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aD = ma
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 267
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	md = *(*int32)(unsafe.Add(a, uint32(e7)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = md
	Fn21098(m, e7, 9282192, b)
	a = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	mf = *(*int32)(unsafe.Add(a, _consts[30]))
	if mf != 0 {
		goto bv
	}
bw:
	mn = *(*int32)(unsafe.Add(a, _consts[31]))
	m.T0[mn].(func(*base.Module, int32))(m, l)
	a = m.M
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	goto b
bv:
	mg = *(*int32)(unsafe.Add(a, _consts[32]))
	mh = m.T0[mg].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	mj = 25704416
	mk = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = mk - mh
	ml = 25704452
	mm = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = mm - 1
	goto bw
ar:
	*(*int64)(unsafe.Add(a, uint32(E))) = base.I64_extend_i32_u(cE) & 255
	F = 1
	goto c
as:
	*(*int64)(unsafe.Add(a, uint32(E))) = base.I64_extend_i32_u(e9<<7&16256 | cF)
	F = 2
	goto c
at:
	*(*int64)(unsafe.Add(a, uint32(E))) = base.I64_extend_i32_u(aS | cF<<7&16256)
	F = 3
	goto c
au:
	*(*int64)(unsafe.Add(a, uint32(E))) = base.I64_extend_i32_u(bs | aS<<7)
	F = 4
	goto c
av:
	*(*int64)(unsafe.Add(a, uint32(E))) = base.I64_extend_i32_u(cG|bs<<7) | base.I64_extend_i32_u(int32(uint32(aS)>>18))<<32
	F = 5
	goto c
aw:
	*(*int64)(unsafe.Add(a, uint32(E))) = base.I64_extend_i32_u(cH|cG<<7&266354560) | base.I64_extend_i32_u(int32(uint32(bt)>>18))<<32
	F = 6
	goto c
ax:
	fi = 7
	*(*int64)(unsafe.Add(a, uint32(E))) = base.I64_extend_i32_u(fh&-266354561|cH<<(uint(fi)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(bt)>>11))<<32
	F = fi
	goto c
ay:
	*(*int64)(unsafe.Add(a, uint32(E))) = base.I64_extend_i32_u(fk&-266354561|fl<<7) | base.I64_extend_i32_u(int32(uint32(bt)>>4))<<32
	F = 8
	goto c
az:
	ld = *(*int64)(unsafe.Add(a, uint32(d)+24))
	if base.I64_extend_i32_s(aT) < ld {
		goto bx
	}
	aV = aT
	cQ = aD
by:
	fE = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if aV < fE {
		goto bz
	}
	aW = aV
bA:
	if fE <= aW {
		bG = aW
		p = cQ
		goto K
	}
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(aW+c))))
	bG = aW + base.B2i32(mu == 0)
	p = cQ
	goto K
bx:
	cI = aT
bB:
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(cI+c))))
	cJ = 0
	fo = cI + base.B2i32(mq == cJ)
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(fo+c))))
	cK = fo + base.B2i32(mr == cJ)
	G = c + cK
	H = b + 176
	cL = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	if cJ <= cL {
		goto bC
	}
	fp = 255
	fq = cL & fp
	fr = int32(*(*int8)(unsafe.Add(a, uint32(G)+1)))
	cM = fr & fp
	if 0 <= fr {
		goto bD
	}
	fs = int32(*(*int8)(unsafe.Add(a, uint32(G)+2)))
	aU = (fs&127 | fq<<14) & 2080895
	if 0 <= fs {
		goto bE
	}
	ft = int32(*(*int8)(unsafe.Add(a, uint32(G)+3)))
	bu = (cM<<14 | ft&127) & 2080895
	if 0 <= ft {
		goto bF
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	cN = fu | aU<<14
	fv = base.I32_extend8_s(fu)
	if 0 <= fv {
		goto bG
	}
	fw = int32(*(*int8)(unsafe.Add(a, uint32(G)+5)))
	cO = fw&255 | bu<<14
	bv = bu | aU<<7
	if 0 <= fw {
		goto bH
	}
	fx = int32(*(*int8)(unsafe.Add(a, uint32(G)+6)))
	fy = fx&255 | cN<<14
	if 0 <= fx {
		goto bI
	}
	fA = int32(*(*int8)(unsafe.Add(a, uint32(G)+7)))
	fB = fA&255 | cO<<14
	fC = fy & 2080895
	if 0 <= fA {
		goto bJ
	}
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	fD = 15
	*(*int64)(unsafe.Add(a, uint32(H))) = base.I64_extend_i32_u(fB<<8&532709120|(ms|fC<<(uint(fD)%32))) | base.I64_extend_i32_u(int32(uint32(fv)>>3)&fD|bv<<4)<<32
	I = 9
h:
	cP = I + cK
	if base.I64_extend_i32_s(cP) < ld {
		cI = cP
		goto bB
	}
	aV = cP
	cQ = cK
	goto by
bC:
	*(*int64)(unsafe.Add(a, uint32(H))) = base.I64_extend_i32_u(cL) & 255
	I = 1
	goto h
bD:
	*(*int64)(unsafe.Add(a, uint32(H))) = base.I64_extend_i32_u(fq<<7&16256 | cM)
	I = 2
	goto h
bE:
	*(*int64)(unsafe.Add(a, uint32(H))) = base.I64_extend_i32_u(aU | cM<<7&16256)
	I = 3
	goto h
bF:
	*(*int64)(unsafe.Add(a, uint32(H))) = base.I64_extend_i32_u(bu | aU<<7)
	I = 4
	goto h
bG:
	*(*int64)(unsafe.Add(a, uint32(H))) = base.I64_extend_i32_u(cN|bu<<7) | base.I64_extend_i32_u(int32(uint32(aU)>>18))<<32
	I = 5
	goto h
bH:
	*(*int64)(unsafe.Add(a, uint32(H))) = base.I64_extend_i32_u(cO|cN<<7&266354560) | base.I64_extend_i32_u(int32(uint32(bv)>>18))<<32
	I = 6
	goto h
bI:
	fz = 7
	*(*int64)(unsafe.Add(a, uint32(H))) = base.I64_extend_i32_u(fy&-266354561|cO<<(uint(fz)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(bv)>>11))<<32
	I = fz
	goto h
bJ:
	*(*int64)(unsafe.Add(a, uint32(H))) = base.I64_extend_i32_u(fB&-266354561|fC<<7) | base.I64_extend_i32_u(int32(uint32(bv)>>4))<<32
	I = 8
	goto h
bz:
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(aV+c))))
	aW = aV + base.B2i32(mt == 0)
	goto bA
aA:
	by = cR<<7&16256 | fH
	bz = 2
	goto y
aB:
	by = fH<<7&16256 | cR<<14&2080768 | fI
	bz = 3
	goto y
aC:
	*(*int64)(unsafe.Add(a, uint32(J))) = base.I64_extend_i32_u(cS) & 255
	K = 1
	goto d
aD:
	*(*int64)(unsafe.Add(a, uint32(J))) = base.I64_extend_i32_u(fK<<7&16256 | cT)
	K = 2
	goto d
aE:
	*(*int64)(unsafe.Add(a, uint32(J))) = base.I64_extend_i32_u(aX | cT<<7&16256)
	K = 3
	goto d
aF:
	*(*int64)(unsafe.Add(a, uint32(J))) = base.I64_extend_i32_u(bw | aX<<7)
	K = 4
	goto d
aG:
	*(*int64)(unsafe.Add(a, uint32(J))) = base.I64_extend_i32_u(cU|bw<<7) | base.I64_extend_i32_u(int32(uint32(aX)>>18))<<32
	K = 5
	goto d
aH:
	*(*int64)(unsafe.Add(a, uint32(J))) = base.I64_extend_i32_u(cV|cU<<7&266354560) | base.I64_extend_i32_u(int32(uint32(bx)>>18))<<32
	K = 6
	goto d
aI:
	fT = 7
	*(*int64)(unsafe.Add(a, uint32(J))) = base.I64_extend_i32_u(fS&-266354561|cV<<(uint(fT)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(bx)>>11))<<32
	K = fT
	goto d
aJ:
	*(*int64)(unsafe.Add(a, uint32(J))) = base.I64_extend_i32_u(fV&-266354561|fW<<7) | base.I64_extend_i32_u(int32(uint32(bx)>>4))<<32
	K = 8
	goto d
aK:
	fY = by
	fZ = cW
bK:
	f0 = 1
	cX = int32(uint32(fY)>>(uint(f0)%32)) + fZ
	L = c + cX
	N = b + 176
	cY = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	if 0 <= cY {
		goto bL
	}
	f1 = 255
	f2 = cY & f1
	f3 = int32(*(*int8)(unsafe.Add(a, uint32(L)+1)))
	cZ = f3 & f1
	if 0 <= f3 {
		goto bM
	}
	f4 = int32(*(*int8)(unsafe.Add(a, uint32(L)+2)))
	aY = (f4&127 | f2<<14) & 2080895
	if 0 <= f4 {
		goto bN
	}
	f5 = int32(*(*int8)(unsafe.Add(a, uint32(L)+3)))
	bA = (cZ<<14 | f5&127) & 2080895
	if 0 <= f5 {
		goto bO
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	c0 = f6 | aY<<14
	f7 = base.I32_extend8_s(f6)
	if 0 <= f7 {
		goto bP
	}
	f8 = int32(*(*int8)(unsafe.Add(a, uint32(L)+5)))
	c1 = f8&255 | bA<<14
	bB = bA | aY<<7
	if 0 <= f8 {
		goto bQ
	}
	f9 = int32(*(*int8)(unsafe.Add(a, uint32(L)+6)))
	ga = f9&255 | c0<<14
	if 0 <= f9 {
		goto bR
	}
	gc = int32(*(*int8)(unsafe.Add(a, uint32(L)+7)))
	gd = gc&255 | c1<<14
	ge = ga & 2080895
	if 0 <= gc {
		goto bS
	}
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	gf = 15
	*(*int64)(unsafe.Add(a, uint32(N))) = base.I64_extend_i32_u(gd<<8&532709120|(mx|ge<<(uint(gf)%32))) | base.I64_extend_i32_u(int32(uint32(f7)>>3)&gf|bB<<4)<<32
	O = 9
i:
	gg = O + cX
	o = c + gg
	gh = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	c2 = gh & 255
	if 0 <= gh {
		bE = f0
		bF = c2
		goto C
	}
	gi = int32(*(*int8)(unsafe.Add(a, uint32(o)+1)))
	gj = gi & 255
	if 0 <= gi {
		goto bT
	}
	gk = int32(*(*int8)(unsafe.Add(a, uint32(o)+2)))
	if 0 <= gk {
		goto bU
	}
	P = b + 184
	c3 = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if 0 <= c3 {
		goto bV
	}
	gl = 255
	gm = c3 & gl
	gn = int32(*(*int8)(unsafe.Add(a, uint32(o)+1)))
	c4 = gn & gl
	if 0 <= gn {
		goto bW
	}
	gp = int32(*(*int8)(unsafe.Add(a, uint32(o)+2)))
	aZ = (gp&127 | gm<<14) & 2080895
	if 0 <= gp {
		goto bX
	}
	gq = int32(*(*int8)(unsafe.Add(a, uint32(o)+3)))
	bC = (c4<<14 | gq&127) & 2080895
	if 0 <= gq {
		goto bY
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	c5 = gr | aZ<<14
	gs = base.I32_extend8_s(gr)
	if 0 <= gs {
		goto bZ
	}
	gt = int32(*(*int8)(unsafe.Add(a, uint32(o)+5)))
	c6 = gt&255 | bC<<14
	bD = bC | aZ<<7
	if 0 <= gt {
		goto b0
	}
	gu = int32(*(*int8)(unsafe.Add(a, uint32(o)+6)))
	gv = gu&255 | c5<<14
	if 0 <= gu {
		goto b1
	}
	gx = int32(*(*int8)(unsafe.Add(a, uint32(o)+7)))
	gy = gx&255 | c6<<14
	gz = gv & 2080895
	if 0 <= gx {
		goto b2
	}
	my = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	gA = 15
	*(*int64)(unsafe.Add(a, uint32(P))) = base.I64_extend_i32_u(gy<<8&532709120|(my|gz<<(uint(gA)%32))) | base.I64_extend_i32_u(int32(uint32(gs)>>3)&gA|bD<<4)<<32
	Q = 9
j:
	mz = *(*int32)(unsafe.Add(a, uint32(b)+184))
	bE = Q
	bF = mz & 2147483647
C:
	c7 = bE + gg
	if base.I64_extend_i32_s(c7) < le {
		fY = bF
		fZ = c7
		goto bK
	}
	gB = cX
	gC = c7
	goto aL
bL:
	*(*int64)(unsafe.Add(a, uint32(N))) = base.I64_extend_i32_u(cY) & 255
	O = 1
	goto i
bM:
	*(*int64)(unsafe.Add(a, uint32(N))) = base.I64_extend_i32_u(f2<<7&16256 | cZ)
	O = 2
	goto i
bN:
	*(*int64)(unsafe.Add(a, uint32(N))) = base.I64_extend_i32_u(aY | cZ<<7&16256)
	O = 3
	goto i
bO:
	*(*int64)(unsafe.Add(a, uint32(N))) = base.I64_extend_i32_u(bA | aY<<7)
	O = 4
	goto i
bP:
	*(*int64)(unsafe.Add(a, uint32(N))) = base.I64_extend_i32_u(c0|bA<<7) | base.I64_extend_i32_u(int32(uint32(aY)>>18))<<32
	O = 5
	goto i
bQ:
	*(*int64)(unsafe.Add(a, uint32(N))) = base.I64_extend_i32_u(c1|c0<<7&266354560) | base.I64_extend_i32_u(int32(uint32(bB)>>18))<<32
	O = 6
	goto i
bR:
	gb = 7
	*(*int64)(unsafe.Add(a, uint32(N))) = base.I64_extend_i32_u(ga&-266354561|c1<<(uint(gb)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(bB)>>11))<<32
	O = gb
	goto i
bS:
	*(*int64)(unsafe.Add(a, uint32(N))) = base.I64_extend_i32_u(gd&-266354561|ge<<7) | base.I64_extend_i32_u(int32(uint32(bB)>>4))<<32
	O = 8
	goto i
bT:
	bE = 2
	bF = c2<<7&16256 | gj
	goto C
bU:
	bE = 3
	bF = gj<<7&16256 | c2<<14&2080768 | gk
	goto C
bV:
	*(*int64)(unsafe.Add(a, uint32(P))) = base.I64_extend_i32_u(c3) & 255
	Q = 1
	goto j
bW:
	*(*int64)(unsafe.Add(a, uint32(P))) = base.I64_extend_i32_u(gm<<7&16256 | c4)
	Q = 2
	goto j
bX:
	*(*int64)(unsafe.Add(a, uint32(P))) = base.I64_extend_i32_u(aZ | c4<<7&16256)
	Q = 3
	goto j
bY:
	*(*int64)(unsafe.Add(a, uint32(P))) = base.I64_extend_i32_u(bC | aZ<<7)
	Q = 4
	goto j
bZ:
	*(*int64)(unsafe.Add(a, uint32(P))) = base.I64_extend_i32_u(c5|bC<<7) | base.I64_extend_i32_u(int32(uint32(aZ)>>18))<<32
	Q = 5
	goto j
b0:
	*(*int64)(unsafe.Add(a, uint32(P))) = base.I64_extend_i32_u(c6|c5<<7&266354560) | base.I64_extend_i32_u(int32(uint32(bD)>>18))<<32
	Q = 6
	goto j
b1:
	gw = 7
	*(*int64)(unsafe.Add(a, uint32(P))) = base.I64_extend_i32_u(gv&-266354561|c6<<(uint(gw)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(bD)>>11))<<32
	Q = gw
	goto j
b2:
	*(*int64)(unsafe.Add(a, uint32(P))) = base.I64_extend_i32_u(gy&-266354561|gz<<7) | base.I64_extend_i32_u(int32(uint32(bD)>>4))<<32
	Q = 8
	goto j
aM:
	f = bG
	bQ = 0
	goto bj
aN:
	a8 = 1
	goto v
aP:
	mE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	B = mE
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 267
	gH = *(*int32)(unsafe.Add(a, uint32(l0)))
	mH = *(*int32)(unsafe.Add(a, uint32(gH)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mH
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eQ<<37 + aO
	Fn21098(m, gH, 9282223, b+80)
	a = m.M
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	mJ = *(*int32)(unsafe.Add(a, _consts[30]))
	if mJ != 0 {
		hG = aB
		goto bi
	}
	ds = aB
	goto M
aS:
	dd = 0
	aE = gK & 65535
	goto a3
L:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 67108864
	if gE != 1 {
		goto b3
	}
b4:
	mN = *(*int32)(unsafe.Add(a, _consts[30]))
	if mN != 0 {
		goto b5
	}
b6:
	mV = *(*int32)(unsafe.Add(a, _consts[31]))
	m.T0[mV].(func(*base.Module, int32))(m, i)
	a = m.M
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	mX = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if mX == 0 {
		aO = aO + 1
		goto aO
	}
	a8 = aB
	goto v
aT:
	a2 = c8<<7&16256 | gN
	goto z
aU:
	a2 = gN<<7&16256 | c8<<14&2080768 | gO
	goto z
aV:
	*(*int64)(unsafe.Add(a, uint32(R))) = base.I64_extend_i32_u(c9) & 255
	goto e
aW:
	*(*int64)(unsafe.Add(a, uint32(R))) = base.I64_extend_i32_u(gQ<<7&16256 | da)
	goto e
aX:
	*(*int64)(unsafe.Add(a, uint32(R))) = base.I64_extend_i32_u(a1 | da<<7&16256)
	goto e
aY:
	*(*int64)(unsafe.Add(a, uint32(R))) = base.I64_extend_i32_u(bH | a1<<7)
	goto e
aZ:
	*(*int64)(unsafe.Add(a, uint32(R))) = base.I64_extend_i32_u(db|bH<<7) | base.I64_extend_i32_u(int32(uint32(a1)>>18))<<32
	goto e
a0:
	*(*int64)(unsafe.Add(a, uint32(R))) = base.I64_extend_i32_u(dc|db<<7&266354560) | base.I64_extend_i32_u(int32(uint32(bI)>>18))<<32
	goto e
a1:
	*(*int64)(unsafe.Add(a, uint32(R))) = base.I64_extend_i32_u(gY&-266354561|dc<<7&266354560) | base.I64_extend_i32_u(int32(uint32(bI)>>11))<<32
	goto e
a2:
	*(*int64)(unsafe.Add(a, uint32(R))) = base.I64_extend_i32_u(g0&-266354561|g1<<7) | base.I64_extend_i32_u(int32(uint32(bI)>>4))<<32
	goto e
b3:
	Fn21122(m, l0, lf, b+184, 4)
	a = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	goto b4
b5:
	mO = *(*int32)(unsafe.Add(a, _consts[32]))
	mP = m.T0[mO].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	mR = 25704416
	mS = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = mS - mP
	mT = 25704452
	mU = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = mU - 1
	goto b6
a4:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 267
	g3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	mY = *(*int32)(unsafe.Add(a, uint32(g3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = mY
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eR
	Fn21098(m, g3, 9282223, b+96)
	a = m.M
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	goto t
A:
	ns = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aJ = ns - g4
	hD = aJ - 4
	if hD != 0 {
		goto b7
	}
b8:
	hE = 8
	nt = aJ<<(uint(hE)%32) | int32(uint32(aJ&65280)>>(uint(hE)%32))
	*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(nt)
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if nu|nv != 0 {
		goto b9
	}
ca:
	if 0 < aH {
		goto cb
	}
	hF = aJ
cc:
	if aI != 0 {
		goto cd
	}
ce:
	Fn21122(m, l0, eR, q, hF)
	a = m.M
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	goto t
a5:
	a4 = de<<7&16256 | g8
	bL = 2
	goto B
a6:
	a4 = g8<<7&16256 | de<<14&2080768 | g9
	bL = 3
	goto B
a7:
	*(*int64)(unsafe.Add(a, uint32(S))) = base.I64_extend_i32_u(df) & 255
	T = 1
	goto f
a8:
	*(*int64)(unsafe.Add(a, uint32(S))) = base.I64_extend_i32_u(hb<<7&16256 | dg)
	T = 2
	goto f
a9:
	*(*int64)(unsafe.Add(a, uint32(S))) = base.I64_extend_i32_u(a3 | dg<<7&16256)
	T = 3
	goto f
ba:
	*(*int64)(unsafe.Add(a, uint32(S))) = base.I64_extend_i32_u(bJ | a3<<7)
	T = 4
	goto f
bb:
	*(*int64)(unsafe.Add(a, uint32(S))) = base.I64_extend_i32_u(dh|bJ<<7) | base.I64_extend_i32_u(int32(uint32(a3)>>18))<<32
	T = 5
	goto f
bc:
	*(*int64)(unsafe.Add(a, uint32(S))) = base.I64_extend_i32_u(di|dh<<7&266354560) | base.I64_extend_i32_u(int32(uint32(bK)>>18))<<32
	T = 6
	goto f
bd:
	hk = 7
	*(*int64)(unsafe.Add(a, uint32(S))) = base.I64_extend_i32_u(hj&-266354561|di<<(uint(hk)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(bK)>>11))<<32
	T = hk
	goto f
be:
	*(*int64)(unsafe.Add(a, uint32(S))) = base.I64_extend_i32_u(hm&-266354561|hn<<7) | base.I64_extend_i32_u(int32(uint32(bK)>>4))<<32
	T = 8
	goto f
bf:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 267
	hp = *(*int32)(unsafe.Add(a, uint32(l0)))
	m2 = *(*int32)(unsafe.Add(a, uint32(hp)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = m2
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eR
	Fn21098(m, hp, 9282223, b+112)
	a = m.M
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	goto t
cf:
	if dj != 0 {
		goto cg
	}
ch:
	bM = B + bL
	aF = a4 - g4
	if uint32(aF) <= 127 {
		goto ci
	}
	if uint32(aF) <= 16383 {
		goto cj
	}
	au = base.I64_extend_i32_s(aF)
	if uint64(au) <= 72057594037927935 {
		goto ck
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(au)
	dr = base.I32_wrap_i64(au)
	aw = 128
	nj = int32(uint32(dr)>>8) | aw
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(nj)
	nk = int32(uint32(dr)>>15) | aw
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(nk)
	nl = int32(uint32(dr)>>22) | aw
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(nl)
	nm = base.I32_wrap_i64(int64(uint64(au)>>29)) | aw
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(nm)
	nn = base.I32_wrap_i64(int64(uint64(au)>>36)) | aw
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(nn)
	no = base.I32_wrap_i64(int64(uint64(au)>>43)) | aw
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(no)
	np = base.I32_wrap_i64(int64(uint64(au)>>50)) | aw
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(np)
	nq = base.I32_wrap_i64(int64(uint64(au)>>57)) | aw
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(nq)
	hA = 9
cl:
	a7 = hA
O:
	hB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if hB <= bM {
		aH = a7
		aI = e
		goto A
	}
	hC = hB - bM
	if hC != 0 {
		goto cm
	}
cn:
	nr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aH = nr + (a7 - bM)
	aI = e
	goto A
bg:
	dj = a0 - B + 2
	e = Fn19930(m, base.I64_extend_i32_s(dj))
	a = m.M
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	if e != 0 {
		goto cf
	}
	goto bh
cg:
	base.MemoryFill(m, e, int32(0), dj)
	goto ch
ci:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aF)
	a7 = 1
	goto O
cj:
	m8 = aF & 127
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(m8)
	m9 = int32(uint32(aF)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(m9)
	a7 = 2
	goto O
ck:
	na = m.G0
	a5 = na - 16
	eS = au
	a6 = 1
	dk = a5 + 3
	bN = 0
co:
	nb = base.I32_wrap_i64(eS) | 128
	*(*uint8)(unsafe.Add(a, uint32(bN+(a5+6)))) = uint8(nb)
	dl = 1
	dm = bN + dl
	lg = int64(uint64(eS) >> 7)
	if lg != 0 {
		eS = lg
		a6 = a6 + dl
		dk = dk + dl
		bN = dm
		goto co
	}
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+6)))
	nd = nc & 127
	*(*uint8)(unsafe.Add(a, uint32(a5)+6)) = uint8(nd)
	hq = a6 & 3
	hr = 0
	if 4 <= uint32(a6) {
		goto cp
	}
	hw = bN
	hx = hr
cq:
	do = e + hx
	dp = a5 + 6 + hw
	hy = hq
cr:
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	*(*uint8)(unsafe.Add(a, uint32(do))) = uint8(ni)
	dq = 1
	hz = hy - dq
	if hz != 0 {
		do = do + dq
		dp = dp - dq
		hy = hz
		goto cr
	}
cs:
	hA = dm
	goto cl
cp:
	aG = dk
	dn = hr
ct:
	bO = e + dn
	hs = 3
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(aG+hs))))
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(ne)
	ht = 1
	hu = 2
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(aG+hu))))
	*(*uint8)(unsafe.Add(a, uint32(bO+ht))) = uint8(nf)
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(aG+ht))))
	*(*uint8)(unsafe.Add(a, uint32(bO+hu))) = uint8(ng)
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	*(*uint8)(unsafe.Add(a, uint32(bO+hs))) = uint8(nh)
	hv = 4
	bP = dn + hv
	if a6&-4 != bP {
		aG = aG - hv
		dn = bP
		goto ct
	}
	if hq == 0 {
		goto cs
	}
	hw = bP ^ -1 + dm
	hx = bP
	goto cq
cm:
	base.MemoryCopy(m, a7+e, bM+q, hC)
	goto cn
b7:
	base.MemoryCopy(m, q+4, aE+q, hD)
	goto b8
b9:
	nw = 1024
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(nw)
	goto ca
cb:
	if aH != 0 {
		goto cu
	}
cv:
	hF = aJ + aH
	goto cc
cu:
	base.MemoryCopy(m, aJ+q, aI, aH)
	goto cv
cd:
	nx = *(*int32)(unsafe.Add(a, _consts[30]))
	if nx != 0 {
		goto cw
	}
cx:
	nF = *(*int32)(unsafe.Add(a, _consts[31]))
	m.T0[nF].(func(*base.Module, int32))(m, aI)
	a = m.M
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	goto ce
cw:
	ny = *(*int32)(unsafe.Add(a, _consts[32]))
	nz = m.T0[ny].(func(*base.Module, int32) int32)(m, aI)
	a = m.M
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	nB = 25704416
	nC = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = nC - nz
	nD = 25704452
	nE = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = nE - 1
	goto cx
cy:
	dO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	om = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if dO != om {
		goto P
	}
	on = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if p != on {
		goto P
	}
	if A <= 0 {
		goto cz
	}
	dP = 0
	dQ = dP
	dR = dP
	dS = dP
cA:
	u = dQ + l
	iD = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	dT = iD & 255
	if 0 <= iD {
		b4 = dT
		b5 = 1
		goto D
	}
	iE = int32(*(*int8)(unsafe.Add(a, uint32(u)+1)))
	iF = iE & 255
	if 0 <= iE {
		goto cB
	}
	iG = int32(*(*int8)(unsafe.Add(a, uint32(u)+2)))
	if 0 <= iG {
		goto cC
	}
	Z = b + 184
	dU = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if 0 <= dU {
		goto cD
	}
	iH = 255
	iI = dU & iH
	iJ = int32(*(*int8)(unsafe.Add(a, uint32(u)+1)))
	dV = iJ & iH
	if 0 <= iJ {
		goto cE
	}
	iK = int32(*(*int8)(unsafe.Add(a, uint32(u)+2)))
	bd = (iK&127 | iI<<14) & 2080895
	if 0 <= iK {
		goto cF
	}
	iL = int32(*(*int8)(unsafe.Add(a, uint32(u)+3)))
	b2 = (dV<<14 | iL&127) & 2080895
	if 0 <= iL {
		goto cG
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	dW = iM | bd<<14
	iN = base.I32_extend8_s(iM)
	if 0 <= iN {
		goto cH
	}
	iO = int32(*(*int8)(unsafe.Add(a, uint32(u)+5)))
	dX = iO&255 | b2<<14
	b3 = b2 | bd<<7
	if 0 <= iO {
		goto cI
	}
	iP = int32(*(*int8)(unsafe.Add(a, uint32(u)+6)))
	iQ = iP&255 | dW<<14
	if 0 <= iP {
		goto cJ
	}
	iS = int32(*(*int8)(unsafe.Add(a, uint32(u)+7)))
	iT = iS&255 | dX<<14
	iU = iQ & 2080895
	if 0 <= iS {
		goto cK
	}
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	iV = 15
	*(*int64)(unsafe.Add(a, uint32(Z))) = base.I64_extend_i32_u(iT<<8&532709120|(oo|iU<<(uint(iV)%32))) | base.I64_extend_i32_u(int32(uint32(iN)>>3)&iV|b3<<4)<<32
	aa = 9
k:
	op = *(*int32)(unsafe.Add(a, uint32(b)+184))
	b4 = op & 2147483647
	b5 = aa
D:
	dY = b4 + dR
	if uint32(p) < uint32(dY) {
		goto cL
	}
	iW = dS + 1
	iX = dQ + b5
	if iX < A {
		dQ = iX
		dR = dY
		dS = iW
		goto cA
	}
	iY = dY
	iZ = iW
cM:
	C = iY
	dZ = base.B2i32(iZ == 1)
cN:
	if f == k {
		goto cO
	}
	ab = f + c
	ac = b + 160
	d0 = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	if 0 <= d0 {
		goto cP
	}
	i0 = 255
	i1 = d0 & i0
	i2 = int32(*(*int8)(unsafe.Add(a, uint32(ab)+1)))
	d1 = i2 & i0
	if 0 <= i2 {
		goto cQ
	}
	i3 = int32(*(*int8)(unsafe.Add(a, uint32(ab)+2)))
	be = (i3&127 | i1<<14) & 2080895
	if 0 <= i3 {
		goto cR
	}
	i4 = int32(*(*int8)(unsafe.Add(a, uint32(ab)+3)))
	b6 = (d1<<14 | i4&127) & 2080895
	if 0 <= i4 {
		goto cS
	}
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	d2 = i5 | be<<14
	i6 = base.I32_extend8_s(i5)
	if 0 <= i6 {
		goto cT
	}
	i7 = int32(*(*int8)(unsafe.Add(a, uint32(ab)+5)))
	d3 = i7&255 | b6<<14
	b7 = b6 | be<<7
	if 0 <= i7 {
		goto cU
	}
	i8 = int32(*(*int8)(unsafe.Add(a, uint32(ab)+6)))
	i9 = i8&255 | d2<<14
	if 0 <= i8 {
		goto cV
	}
	jb = int32(*(*int8)(unsafe.Add(a, uint32(ab)+7)))
	jc = jb&255 | d3<<14
	jd = i9 & 2080895
	if 0 <= jb {
		goto cW
	}
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+8)))
	je = 15
	*(*int64)(unsafe.Add(a, uint32(ac))) = base.I64_extend_i32_u(jc<<8&532709120|(oq|jd<<(uint(je)%32))) | base.I64_extend_i32_u(int32(uint32(i6)>>3)&je|b7<<4)<<32
	ad = 9
l:
	jf = ad + f
	ae = c + jf
	af = b + 152
	d4 = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	if 0 <= d4 {
		goto cX
	}
	jg = 255
	jh = d4 & jg
	ji = int32(*(*int8)(unsafe.Add(a, uint32(ae)+1)))
	d5 = ji & jg
	if 0 <= ji {
		goto cY
	}
	jj = int32(*(*int8)(unsafe.Add(a, uint32(ae)+2)))
	bf = (jj&127 | jh<<14) & 2080895
	if 0 <= jj {
		goto cZ
	}
	jk = int32(*(*int8)(unsafe.Add(a, uint32(ae)+3)))
	b8 = (d5<<14 | jk&127) & 2080895
	if 0 <= jk {
		goto c0
	}
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	d6 = jl | bf<<14
	jm = base.I32_extend8_s(jl)
	if 0 <= jm {
		goto c1
	}
	jn = int32(*(*int8)(unsafe.Add(a, uint32(ae)+5)))
	d7 = jn&255 | b8<<14
	b9 = b8 | bf<<7
	if 0 <= jn {
		goto c2
	}
	jo = int32(*(*int8)(unsafe.Add(a, uint32(ae)+6)))
	jp = jo&255 | d6<<14
	if 0 <= jo {
		goto c3
	}
	jr = int32(*(*int8)(unsafe.Add(a, uint32(ae)+7)))
	js = jr&255 | d7<<14
	jt = jp & 2080895
	if 0 <= jr {
		goto c4
	}
	or = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+8)))
	ju = 15
	*(*int64)(unsafe.Add(a, uint32(af))) = base.I64_extend_i32_u(js<<8&532709120|(or|jt<<(uint(ju)%32))) | base.I64_extend_i32_u(int32(uint32(jm)>>3)&ju|b9<<4)<<32
	ag = 9
m:
	if dZ == 0 {
		goto c5
	}
	ec = C
	cA = 0
c6:
	cc = jf + ag
	ak = ec + c
	al = b + 168
	ed = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	if 0 <= ed {
		goto c7
	}
	jK = 255
	jL = ed & jK
	jM = int32(*(*int8)(unsafe.Add(a, uint32(ak)+1)))
	ee = jM & jK
	if 0 <= jM {
		goto c8
	}
	jN = int32(*(*int8)(unsafe.Add(a, uint32(ak)+2)))
	bh = (jN&127 | jL<<14) & 2080895
	if 0 <= jN {
		goto c9
	}
	jO = int32(*(*int8)(unsafe.Add(a, uint32(ak)+3)))
	cd = (ee<<14 | jO&127) & 2080895
	if 0 <= jO {
		goto da
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+4)))
	ef = jP | bh<<14
	jQ = base.I32_extend8_s(jP)
	if 0 <= jQ {
		goto db
	}
	jR = int32(*(*int8)(unsafe.Add(a, uint32(ak)+5)))
	eg = jR&255 | cd<<14
	ce = cd | bh<<7
	if 0 <= jR {
		goto dc
	}
	jS = int32(*(*int8)(unsafe.Add(a, uint32(ak)+6)))
	jT = jS&255 | ef<<14
	if 0 <= jS {
		goto dd
	}
	jV = int32(*(*int8)(unsafe.Add(a, uint32(ak)+7)))
	jW = jV&255 | eg<<14
	jX = jT & 2080895
	if 0 <= jV {
		goto de
	}
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+8)))
	jY = 15
	*(*int64)(unsafe.Add(a, uint32(al))) = base.I64_extend_i32_u(jW<<8&532709120|(ot|jX<<(uint(jY)%32))) | base.I64_extend_i32_u(int32(uint32(jQ)>>3)&jY|ce<<4)<<32
	am = 9
n:
	li = base.I64_extend_i32_s(k)
	bo = *(*int64)(unsafe.Add(a, uint32(b)+160))
	if uint64(cA) < uint64(bo) {
		goto df
	}
	aA = bo
dg:
	lj = bo - aA
	eU = *(*int64)(unsafe.Add(a, uint32(b)+152))
	aP = lj + eU
	if base.B2i32(uint64(aP+base.I64_extend_i32_s(ec+am)) <= uint64(li))&base.B2i32(uint64(eU+base.I64_extend_i32_s(cc)) <= uint64(li)) == 0 {
		goto dh
	}
	if dZ == 0 {
		goto di
	}
	ei = C
dj:
	cg = c + ei
	if uint64(aP) <= 127 {
		goto dk
	}
	if uint64(aP) <= 16383 {
		goto dl
	}
	oB = Fn20347(m, cg, aP)
	a = m.M
	ej = oB
Q:
	ch = ej + ei
	qk = int64(*(*int32)(unsafe.Add(a, uint32(d)+76)))
	if uint64(qk) < uint64(bo) {
		goto dm
	}
	if uint64(bo) <= uint64(cA) {
		ci = ch
		goto R
	}
	ek = base.I32_wrap_i64(lj)
	if ek != 0 {
		goto dn
	}
do:
	ci = ek + ch
R:
	cj = base.I32_wrap_i64(eU)
	if cj != 0 {
		goto dp
	}
dq:
	y = cj + cc
	z = cj + ci
	ar = f
	goto g
S:
	il = 0
	if f == k {
		goto dr
	}
	W = f + c
	X = b + 184
	dJ = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	if 0 <= dJ {
		goto ds
	}
	im = 255
	in = dJ & im
	io = int32(*(*int8)(unsafe.Add(a, uint32(W)+1)))
	dK = io & im
	if 0 <= io {
		goto dt
	}
	ip = int32(*(*int8)(unsafe.Add(a, uint32(W)+2)))
	bc = (ip&127 | in<<14) & 2080895
	if 0 <= ip {
		goto du
	}
	iq = int32(*(*int8)(unsafe.Add(a, uint32(W)+3)))
	bZ = (dK<<14 | iq&127) & 2080895
	if 0 <= iq {
		goto dv
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	dL = ir | bc<<14
	is = base.I32_extend8_s(ir)
	if 0 <= is {
		goto dw
	}
	it = int32(*(*int8)(unsafe.Add(a, uint32(W)+5)))
	dM = it&255 | bZ<<14
	b0 = bZ | bc<<7
	if 0 <= it {
		goto dx
	}
	iu = int32(*(*int8)(unsafe.Add(a, uint32(W)+6)))
	iv = iu&255 | dL<<14
	if 0 <= iu {
		goto dy
	}
	ix = int32(*(*int8)(unsafe.Add(a, uint32(W)+7)))
	iy = ix&255 | dM<<14
	iz = iv & 2080895
	if 0 <= ix {
		goto dz
	}
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	iA = 15
	*(*int64)(unsafe.Add(a, uint32(X))) = base.I64_extend_i32_u(iy<<8&532709120|(oi|iz<<(uint(iA)%32))) | base.I64_extend_i32_u(int32(uint32(is)>>3)&iA|b0<<4)<<32
	Y = 9
o:
	b1 = p + c
	qh = *(*int64)(unsafe.Add(a, uint32(b)+184))
	qi = *(*int64)(unsafe.Add(a, uint32(b)+176))
	bn = qh + qi
	if uint64(bn) <= 127 {
		goto dA
	}
	if uint64(bn) <= 16383 {
		goto dB
	}
	ol = Fn20347(m, b1, bn)
	a = m.M
	dN = ol
T:
	y = f + Y
	z = dN + p
	ar = il
	goto g
U:
	if bV != 0 {
		goto cy
	}
	goto S
bk:
	nT = base.B2i32(f == k)
	if f == k {
		bV = bQ
		goto V
	}
	if A <= 0 {
		bV = bQ
		goto V
	}
	hH = 0
	dt = hH
	hI = bQ
	hJ = hH
dC:
	t = dt + l
	hK = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	du = hK & 255
	if 0 <= hK {
		bT = du
		bU = 1
		goto E
	}
	hL = int32(*(*int8)(unsafe.Add(a, uint32(t)+1)))
	hM = hL & 255
	if 0 <= hL {
		goto dD
	}
	hN = int32(*(*int8)(unsafe.Add(a, uint32(t)+2)))
	if 0 <= hN {
		goto dE
	}
	U = b + 184
	dv = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if 0 <= dv {
		goto dF
	}
	hO = 255
	hP = dv & hO
	hQ = int32(*(*int8)(unsafe.Add(a, uint32(t)+1)))
	dw = hQ & hO
	if 0 <= hQ {
		goto dG
	}
	hR = int32(*(*int8)(unsafe.Add(a, uint32(t)+2)))
	a9 = (hR&127 | hP<<14) & 2080895
	if 0 <= hR {
		goto dH
	}
	hS = int32(*(*int8)(unsafe.Add(a, uint32(t)+3)))
	bR = (dw<<14 | hS&127) & 2080895
	if 0 <= hS {
		goto dI
	}
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	dx = hT | a9<<14
	hU = base.I32_extend8_s(hT)
	if 0 <= hU {
		goto dJ
	}
	hV = int32(*(*int8)(unsafe.Add(a, uint32(t)+5)))
	dy = hV&255 | bR<<14
	bS = bR | a9<<7
	if 0 <= hV {
		goto dK
	}
	hW = int32(*(*int8)(unsafe.Add(a, uint32(t)+6)))
	hX = hW&255 | dx<<14
	if 0 <= hW {
		goto dL
	}
	hZ = int32(*(*int8)(unsafe.Add(a, uint32(t)+7)))
	h0 = hZ&255 | dy<<14
	h1 = hX & 2080895
	if 0 <= hZ {
		goto dM
	}
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	h2 = 15
	*(*int64)(unsafe.Add(a, uint32(U))) = base.I64_extend_i32_u(h0<<8&532709120|(nU|h1<<(uint(h2)%32))) | base.I64_extend_i32_u(int32(uint32(hU)>>3)&h2|bS<<4)<<32
	V = 9
p:
	nV = *(*int32)(unsafe.Add(a, uint32(b)+184))
	bT = nV & 2147483647
	bU = V
E:
	h3 = bT + hJ
	if h3 == f {
		goto dN
	}
	dz = hI
dO:
	h4 = dt + bU
	if h4 < A {
		dt = h4
		hI = dz
		hJ = h3
		goto dC
	}
	bV = dz
V:
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if p != nW|nX<<8 {
		goto U
	}
	if bV|nT == 0 {
		goto S
	}
	h5 = 0
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(h5)
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+100)))
	if nY == h5 {
		goto U
	}
	goto bl
dD:
	bT = du<<7&16256 | hM
	bU = 2
	goto E
dE:
	bT = hM<<7&16256 | du<<14&2080768 | hN
	bU = 3
	goto E
dF:
	*(*int64)(unsafe.Add(a, uint32(U))) = base.I64_extend_i32_u(dv) & 255
	V = 1
	goto p
dG:
	*(*int64)(unsafe.Add(a, uint32(U))) = base.I64_extend_i32_u(hP<<7&16256 | dw)
	V = 2
	goto p
dH:
	*(*int64)(unsafe.Add(a, uint32(U))) = base.I64_extend_i32_u(a9 | dw<<7&16256)
	V = 3
	goto p
dI:
	*(*int64)(unsafe.Add(a, uint32(U))) = base.I64_extend_i32_u(bR | a9<<7)
	V = 4
	goto p
dJ:
	*(*int64)(unsafe.Add(a, uint32(U))) = base.I64_extend_i32_u(dx|bR<<7) | base.I64_extend_i32_u(int32(uint32(a9)>>18))<<32
	V = 5
	goto p
dK:
	*(*int64)(unsafe.Add(a, uint32(U))) = base.I64_extend_i32_u(dy|dx<<7&266354560) | base.I64_extend_i32_u(int32(uint32(bS)>>18))<<32
	V = 6
	goto p
dL:
	hY = 7
	*(*int64)(unsafe.Add(a, uint32(U))) = base.I64_extend_i32_u(hX&-266354561|dy<<(uint(hY)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(bS)>>11))<<32
	V = hY
	goto p
dM:
	*(*int64)(unsafe.Add(a, uint32(U))) = base.I64_extend_i32_u(h0&-266354561|h1<<7) | base.I64_extend_i32_u(int32(uint32(bS)>>4))<<32
	V = 8
	goto p
dN:
	dz = 1
	goto dO
bm:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(j)
	dI = 1
	goto N
bn:
	h6 = base.I32_wrap_i64(j)
	nZ = h6 & 127
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(nZ)
	n0 = int32(uint32(h6)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(n0)
	dI = 2
	goto N
bo:
	n1 = m.G0
	ba = n1 - 16
	eT = j
	bb = 1
	dA = ba + 3
	bW = 0
dP:
	n2 = base.I32_wrap_i64(eT) | 128
	*(*uint8)(unsafe.Add(a, uint32(bW+(ba+6)))) = uint8(n2)
	dB = 1
	dC = bW + dB
	lh = int64(uint64(eT) >> 7)
	if lh != 0 {
		eT = lh
		bb = bb + dB
		dA = dA + dB
		bW = dC
		goto dP
	}
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+6)))
	n4 = n3 & 127
	*(*uint8)(unsafe.Add(a, uint32(ba)+6)) = uint8(n4)
	h7 = bb & 3
	h8 = 0
	if 4 <= uint32(bb) {
		goto dQ
	}
	id = bW
	ie = h8
dR:
	dE = g + ie
	dF = ba + 6 + id
	ig = h7
dS:
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	*(*uint8)(unsafe.Add(a, uint32(dE))) = uint8(n9)
	dG = 1
	ih = ig - dG
	if ih != 0 {
		dE = dE + dG
		dF = dF - dG
		ig = ih
		goto dS
	}
dT:
	ii = dC
	goto bp
dQ:
	aK = dA
	dD = h8
dU:
	bX = g + dD
	h9 = 3
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(aK+h9))))
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(n5)
	ia = 1
	ib = 2
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(aK+ib))))
	*(*uint8)(unsafe.Add(a, uint32(bX+ia))) = uint8(n6)
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(aK+ia))))
	*(*uint8)(unsafe.Add(a, uint32(bX+ib))) = uint8(n7)
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	*(*uint8)(unsafe.Add(a, uint32(bX+h9))) = uint8(n8)
	ic = 4
	bY = dD + ic
	if bb&-4 != bY {
		aK = aK - ic
		dD = bY
		goto dU
	}
	if h7 == 0 {
		goto dT
	}
	id = bY ^ -1 + dC
	ie = bY
	goto dR
dr:
	y = k
	z = p
	ar = il
	goto g
ds:
	*(*int64)(unsafe.Add(a, uint32(X))) = base.I64_extend_i32_u(dJ) & 255
	Y = 1
	goto o
dt:
	*(*int64)(unsafe.Add(a, uint32(X))) = base.I64_extend_i32_u(in<<7&16256 | dK)
	Y = 2
	goto o
du:
	*(*int64)(unsafe.Add(a, uint32(X))) = base.I64_extend_i32_u(bc | dK<<7&16256)
	Y = 3
	goto o
dv:
	*(*int64)(unsafe.Add(a, uint32(X))) = base.I64_extend_i32_u(bZ | bc<<7)
	Y = 4
	goto o
dw:
	*(*int64)(unsafe.Add(a, uint32(X))) = base.I64_extend_i32_u(dL|bZ<<7) | base.I64_extend_i32_u(int32(uint32(bc)>>18))<<32
	Y = 5
	goto o
dx:
	*(*int64)(unsafe.Add(a, uint32(X))) = base.I64_extend_i32_u(dM|dL<<7&266354560) | base.I64_extend_i32_u(int32(uint32(b0)>>18))<<32
	Y = 6
	goto o
dy:
	iw = 7
	*(*int64)(unsafe.Add(a, uint32(X))) = base.I64_extend_i32_u(iv&-266354561|dM<<(uint(iw)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(b0)>>11))<<32
	Y = iw
	goto o
dz:
	*(*int64)(unsafe.Add(a, uint32(X))) = base.I64_extend_i32_u(iy&-266354561|iz<<7) | base.I64_extend_i32_u(int32(uint32(b0)>>4))<<32
	Y = 8
	goto o
dA:
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(bn)
	dN = 1
	goto T
dB:
	iB = base.I32_wrap_i64(bn)
	oj = iB & 127
	*(*uint8)(unsafe.Add(a, uint32(b1)+1)) = uint8(oj)
	ok = int32(uint32(iB)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(ok)
	dN = 2
	goto T
P:
	el = 0
	if p != 4 {
		goto dV
	}
	lk = base.I64_extend_i32_u(bq) << 37
	em = dO - 1
	bp = base.I64_extend_i32_s(dO) - 1
dW:
	ql = int64(*(*int32)(unsafe.Add(a, uint32(d)+40)))
	if bp <= ql {
		goto F
	}
	ll = bp + lk
	an = Fn21160(m, l0, ll)
	a = m.M
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	if an == 0 {
		goto F
	}
	en = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if en <= 3 {
		goto dX
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(an)))
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(j3)+2)))
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(j3)+3)))
	j4 = oH<<8 | oI
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = j4
	eo = j4
dY:
	if base.B2i32(eo <= en)&base.B2i32(4 <= eo) == 0 {
		goto dZ
	}
	oV = *(*int32)(unsafe.Add(a, _consts[30]))
	if oV != 0 {
		goto d0
	}
d1:
	o3 = *(*int32)(unsafe.Add(a, _consts[31]))
	m.T0[o3].(func(*base.Module, int32))(m, an)
	a = m.M
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	if en == 4 {
		em = em - 1
		bp = bp - 1
		goto dW
	}
F:
	j6 = 4
	o5 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if o5 != em {
		y = f
		z = j6
		ar = el
		goto g
	}
	o6 = m.G0
	bi = o6 - 16
	m.G0 = bi
	eV = bp + lk
	ay = Fn21160(m, l0, eV)
	a = m.M
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	if ay == 0 {
		goto d2
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if j7 <= 3 {
		goto d3
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(j8)+2)))
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(j8)+3)))
	j9 = o9<<8 | pa
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = j9
	ep = j9
d4:
	if ep < 4 {
		goto W
	}
	if j7 < ep {
		goto W
	}
	ao = ay
X:
	m.G0 = bi + 16
	if ao == 0 {
		goto w
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	pn = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if ck != pn {
		goto w
	}
	po = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	kb = *(*int32)(unsafe.Add(a, uint32(ao)))
	kc = kb + ck
	aC = 0
	lm = 0
d5:
	v = kc + aC
	kd = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	eq = kd & 255
	if 0 <= kd {
		cn = eq
		co = 1
		goto G
	}
	ke = int32(*(*int8)(unsafe.Add(a, uint32(v)+1)))
	kf = ke & 255
	if 0 <= ke {
		goto d6
	}
	kg = int32(*(*int8)(unsafe.Add(a, uint32(v)+2)))
	if 0 <= kg {
		goto d7
	}
	ap = b + 184
	er = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if 0 <= er {
		goto d8
	}
	kh = 255
	ki = er & kh
	kj = int32(*(*int8)(unsafe.Add(a, uint32(v)+1)))
	es = kj & kh
	if 0 <= kj {
		goto d9
	}
	kk = int32(*(*int8)(unsafe.Add(a, uint32(v)+2)))
	bj = (kk&127 | ki<<14) & 2080895
	if 0 <= kk {
		goto ea
	}
	kl = int32(*(*int8)(unsafe.Add(a, uint32(v)+3)))
	cl = (es<<14 | kl&127) & 2080895
	if 0 <= kl {
		goto eb
	}
	km = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	et = km | bj<<14
	kn = base.I32_extend8_s(km)
	if 0 <= kn {
		goto ec
	}
	ko = int32(*(*int8)(unsafe.Add(a, uint32(v)+5)))
	eu = ko&255 | cl<<14
	cm = cl | bj<<7
	if 0 <= ko {
		goto ed
	}
	kp = int32(*(*int8)(unsafe.Add(a, uint32(v)+6)))
	kq = kp&255 | et<<14
	if 0 <= kp {
		goto ee
	}
	ks = int32(*(*int8)(unsafe.Add(a, uint32(v)+7)))
	kt = ks&255 | eu<<14
	ku = kq & 2080895
	if 0 <= ks {
		goto ef
	}
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	kv = 15
	*(*int64)(unsafe.Add(a, uint32(ap))) = base.I64_extend_i32_u(kt<<8&532709120|(pp|ku<<(uint(kv)%32))) | base.I64_extend_i32_u(int32(uint32(kn)>>3)&kv|cm<<4)<<32
	aq = 9
q:
	pq = *(*int32)(unsafe.Add(a, uint32(b)+184))
	cn = pq & 2147483647
	co = aq
G:
	eW = lm + base.I64_extend_i32_u(cn)
	kw = co + aC
	if kw < po-ck {
		aC = kw
		lm = eW
		goto d5
	}
	if base.I64_extend_i32_s(ck) < eW {
		goto eg
	}
	cp = base.I32_wrap_i64(eW)
	if aC != 0 {
		goto eh
	}
ei:
	pt = *(*int32)(unsafe.Add(a, uint32(ao)))
	ky = 8
	pu = cp<<(uint(ky)%32) | int32(uint32(cp&65280)>>(uint(ky)%32))
	*(*uint16)(unsafe.Add(a, uint32(pt)+2)) = uint16(pu)
	pv = *(*int32)(unsafe.Add(a, uint32(ao)))
	Fn21122(m, l0, eV, pv, cp+aC)
	a = m.M
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	if aC != 0 {
		goto w
	}
	px = *(*int32)(unsafe.Add(a, uint32(d)+40))
	Fn21200(m, l0, bq, px)
	a = m.M
	py = m.ExcPending
	if py != 0 {
		goto a
	}
w:
	Fn19931(m, ao)
	a = m.M
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	y = f
	z = j6
	ar = el
	goto g
cz:
	iC = 0
	C = iC
	dZ = iC
	goto cN
cB:
	b4 = dT<<7&16256 | iF
	b5 = 2
	goto D
cC:
	b4 = iF<<7&16256 | dT<<14&2080768 | iG
	b5 = 3
	goto D
cD:
	*(*int64)(unsafe.Add(a, uint32(Z))) = base.I64_extend_i32_u(dU) & 255
	aa = 1
	goto k
cE:
	*(*int64)(unsafe.Add(a, uint32(Z))) = base.I64_extend_i32_u(iI<<7&16256 | dV)
	aa = 2
	goto k
cF:
	*(*int64)(unsafe.Add(a, uint32(Z))) = base.I64_extend_i32_u(bd | dV<<7&16256)
	aa = 3
	goto k
cG:
	*(*int64)(unsafe.Add(a, uint32(Z))) = base.I64_extend_i32_u(b2 | bd<<7)
	aa = 4
	goto k
cH:
	*(*int64)(unsafe.Add(a, uint32(Z))) = base.I64_extend_i32_u(dW|b2<<7) | base.I64_extend_i32_u(int32(uint32(bd)>>18))<<32
	aa = 5
	goto k
cI:
	*(*int64)(unsafe.Add(a, uint32(Z))) = base.I64_extend_i32_u(dX|dW<<7&266354560) | base.I64_extend_i32_u(int32(uint32(b3)>>18))<<32
	aa = 6
	goto k
cJ:
	iR = 7
	*(*int64)(unsafe.Add(a, uint32(Z))) = base.I64_extend_i32_u(iQ&-266354561|dX<<(uint(iR)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(b3)>>11))<<32
	aa = iR
	goto k
cK:
	*(*int64)(unsafe.Add(a, uint32(Z))) = base.I64_extend_i32_u(iT&-266354561|iU<<7) | base.I64_extend_i32_u(int32(uint32(b3)>>4))<<32
	aa = 8
	goto k
cL:
	iY = dR
	iZ = dS
	goto cM
cO:
	y = k
	z = C
	ar = C
	goto g
cP:
	*(*int64)(unsafe.Add(a, uint32(ac))) = base.I64_extend_i32_u(d0) & 255
	ad = 1
	goto l
cQ:
	*(*int64)(unsafe.Add(a, uint32(ac))) = base.I64_extend_i32_u(i1<<7&16256 | d1)
	ad = 2
	goto l
cR:
	*(*int64)(unsafe.Add(a, uint32(ac))) = base.I64_extend_i32_u(be | d1<<7&16256)
	ad = 3
	goto l
cS:
	*(*int64)(unsafe.Add(a, uint32(ac))) = base.I64_extend_i32_u(b6 | be<<7)
	ad = 4
	goto l
cT:
	*(*int64)(unsafe.Add(a, uint32(ac))) = base.I64_extend_i32_u(d2|b6<<7) | base.I64_extend_i32_u(int32(uint32(be)>>18))<<32
	ad = 5
	goto l
cU:
	*(*int64)(unsafe.Add(a, uint32(ac))) = base.I64_extend_i32_u(d3|d2<<7&266354560) | base.I64_extend_i32_u(int32(uint32(b7)>>18))<<32
	ad = 6
	goto l
cV:
	ja = 7
	*(*int64)(unsafe.Add(a, uint32(ac))) = base.I64_extend_i32_u(i9&-266354561|d3<<(uint(ja)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(b7)>>11))<<32
	ad = ja
	goto l
cW:
	*(*int64)(unsafe.Add(a, uint32(ac))) = base.I64_extend_i32_u(jc&-266354561|jd<<7) | base.I64_extend_i32_u(int32(uint32(b7)>>4))<<32
	ad = 8
	goto l
cX:
	*(*int64)(unsafe.Add(a, uint32(af))) = base.I64_extend_i32_u(d4) & 255
	ag = 1
	goto m
cY:
	*(*int64)(unsafe.Add(a, uint32(af))) = base.I64_extend_i32_u(jh<<7&16256 | d5)
	ag = 2
	goto m
cZ:
	*(*int64)(unsafe.Add(a, uint32(af))) = base.I64_extend_i32_u(bf | d5<<7&16256)
	ag = 3
	goto m
c0:
	*(*int64)(unsafe.Add(a, uint32(af))) = base.I64_extend_i32_u(b8 | bf<<7)
	ag = 4
	goto m
c1:
	*(*int64)(unsafe.Add(a, uint32(af))) = base.I64_extend_i32_u(d6|b8<<7) | base.I64_extend_i32_u(int32(uint32(bf)>>18))<<32
	ag = 5
	goto m
c2:
	*(*int64)(unsafe.Add(a, uint32(af))) = base.I64_extend_i32_u(d7|d6<<7&266354560) | base.I64_extend_i32_u(int32(uint32(b9)>>18))<<32
	ag = 6
	goto m
c3:
	jq = 7
	*(*int64)(unsafe.Add(a, uint32(af))) = base.I64_extend_i32_u(jp&-266354561|d7<<(uint(jq)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(b9)>>11))<<32
	ag = jq
	goto m
c4:
	*(*int64)(unsafe.Add(a, uint32(af))) = base.I64_extend_i32_u(js&-266354561|jt<<7) | base.I64_extend_i32_u(int32(uint32(b9)>>4))<<32
	ag = 8
	goto m
c5:
	ah = C + c
	ai = b + 184
	d8 = int32(*(*int8)(unsafe.Add(a, uint32(ah))))
	if 0 <= d8 {
		goto ej
	}
	jv = 255
	jw = d8 & jv
	jx = int32(*(*int8)(unsafe.Add(a, uint32(ah)+1)))
	d9 = jx & jv
	if 0 <= jx {
		goto ek
	}
	jy = int32(*(*int8)(unsafe.Add(a, uint32(ah)+2)))
	bg = (jy&127 | jw<<14) & 2080895
	if 0 <= jy {
		goto el
	}
	jz = int32(*(*int8)(unsafe.Add(a, uint32(ah)+3)))
	ca = (d9<<14 | jz&127) & 2080895
	if 0 <= jz {
		goto em
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	ea = jA | bg<<14
	jB = base.I32_extend8_s(jA)
	if 0 <= jB {
		goto en
	}
	jC = int32(*(*int8)(unsafe.Add(a, uint32(ah)+5)))
	eb = jC&255 | ca<<14
	cb = ca | bg<<7
	if 0 <= jC {
		goto eo
	}
	jD = int32(*(*int8)(unsafe.Add(a, uint32(ah)+6)))
	jE = jD&255 | ea<<14
	if 0 <= jD {
		goto ep
	}
	jG = int32(*(*int8)(unsafe.Add(a, uint32(ah)+7)))
	jH = jG&255 | eb<<14
	jI = jE & 2080895
	if 0 <= jG {
		goto eq
	}
	os = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+8)))
	jJ = 15
	*(*int64)(unsafe.Add(a, uint32(ai))) = base.I64_extend_i32_u(jH<<8&532709120|(os|jI<<(uint(jJ)%32))) | base.I64_extend_i32_u(int32(uint32(jB)>>3)&jJ|cb<<4)<<32
	aj = 9
r:
	qj = *(*int64)(unsafe.Add(a, uint32(b)+184))
	ec = aj + C
	cA = qj
	goto c6
ej:
	*(*int64)(unsafe.Add(a, uint32(ai))) = base.I64_extend_i32_u(d8) & 255
	aj = 1
	goto r
ek:
	*(*int64)(unsafe.Add(a, uint32(ai))) = base.I64_extend_i32_u(jw<<7&16256 | d9)
	aj = 2
	goto r
el:
	*(*int64)(unsafe.Add(a, uint32(ai))) = base.I64_extend_i32_u(bg | d9<<7&16256)
	aj = 3
	goto r
em:
	*(*int64)(unsafe.Add(a, uint32(ai))) = base.I64_extend_i32_u(ca | bg<<7)
	aj = 4
	goto r
en:
	*(*int64)(unsafe.Add(a, uint32(ai))) = base.I64_extend_i32_u(ea|ca<<7) | base.I64_extend_i32_u(int32(uint32(bg)>>18))<<32
	aj = 5
	goto r
eo:
	*(*int64)(unsafe.Add(a, uint32(ai))) = base.I64_extend_i32_u(eb|ea<<7&266354560) | base.I64_extend_i32_u(int32(uint32(cb)>>18))<<32
	aj = 6
	goto r
ep:
	jF = 7
	*(*int64)(unsafe.Add(a, uint32(ai))) = base.I64_extend_i32_u(jE&-266354561|eb<<(uint(jF)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(cb)>>11))<<32
	aj = jF
	goto r
eq:
	*(*int64)(unsafe.Add(a, uint32(ai))) = base.I64_extend_i32_u(jH&-266354561|jI<<7) | base.I64_extend_i32_u(int32(uint32(cb)>>4))<<32
	aj = 8
	goto r
c7:
	*(*int64)(unsafe.Add(a, uint32(al))) = base.I64_extend_i32_u(ed) & 255
	am = 1
	goto n
c8:
	*(*int64)(unsafe.Add(a, uint32(al))) = base.I64_extend_i32_u(jL<<7&16256 | ee)
	am = 2
	goto n
c9:
	*(*int64)(unsafe.Add(a, uint32(al))) = base.I64_extend_i32_u(bh | ee<<7&16256)
	am = 3
	goto n
da:
	*(*int64)(unsafe.Add(a, uint32(al))) = base.I64_extend_i32_u(cd | bh<<7)
	am = 4
	goto n
db:
	*(*int64)(unsafe.Add(a, uint32(al))) = base.I64_extend_i32_u(ef|cd<<7) | base.I64_extend_i32_u(int32(uint32(bh)>>18))<<32
	am = 5
	goto n
dc:
	*(*int64)(unsafe.Add(a, uint32(al))) = base.I64_extend_i32_u(eg|ef<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ce)>>18))<<32
	am = 6
	goto n
dd:
	jU = 7
	*(*int64)(unsafe.Add(a, uint32(al))) = base.I64_extend_i32_u(jT&-266354561|eg<<(uint(jU)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(ce)>>11))<<32
	am = jU
	goto n
de:
	*(*int64)(unsafe.Add(a, uint32(al))) = base.I64_extend_i32_u(jW&-266354561|jX<<7) | base.I64_extend_i32_u(int32(uint32(ce)>>4))<<32
	am = 8
	goto n
df:
	aA = cA
	goto dg
dh:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 267
	jZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	ou = *(*int32)(unsafe.Add(a, uint32(jZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ou
	Fn21098(m, jZ, 9282192, b+16)
	a = m.M
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	y = cc
	z = C
	ar = f
	goto g
di:
	cf = c + C
	if uint64(aA) <= 127 {
		goto er
	}
	if uint64(aA) <= 16383 {
		goto es
	}
	oy = Fn20347(m, cf, aA)
	a = m.M
	eh = oy
Y:
	ei = eh + C
	goto dj
er:
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(aA)
	eh = 1
	goto Y
es:
	j0 = base.I32_wrap_i64(aA)
	ow = j0 & 127
	*(*uint8)(unsafe.Add(a, uint32(cf)+1)) = uint8(ow)
	ox = int32(uint32(j0)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(ox)
	eh = 2
	goto Y
dk:
	*(*uint8)(unsafe.Add(a, uint32(cg))) = uint8(aP)
	ej = 1
	goto Q
dl:
	j1 = base.I32_wrap_i64(aP)
	oz = j1 & 127
	*(*uint8)(unsafe.Add(a, uint32(cg)+1)) = uint8(oz)
	oA = int32(uint32(j1)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(cg))) = uint8(oA)
	ej = 2
	goto Q
dm:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 267
	j2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	oC = *(*int32)(unsafe.Add(a, uint32(j2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = oC
	Fn21098(m, j2, 9282192, b+32)
	a = m.M
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	ci = ch
	goto R
dn:
	oE = *(*int32)(unsafe.Add(a, uint32(d)+72))
	base.MemoryCopy(m, c+ch, oE+base.I32_wrap_i64(aA), ek)
	goto do
dp:
	base.MemoryCopy(m, c+ci, c+cc, cj)
	goto dq
dV:
	y = f
	z = p
	ar = el
	goto g
dX:
	oG = *(*int32)(unsafe.Add(a, uint32(an)+8))
	eo = oG
	goto dY
dZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 267
	j5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	oJ = *(*int32)(unsafe.Add(a, uint32(j5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = oJ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ll
	Fn21098(m, j5, 9282223, b - -64)
	a = m.M
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	oL = *(*int32)(unsafe.Add(a, _consts[30]))
	if oL != 0 {
		goto et
	}
eu:
	oT = *(*int32)(unsafe.Add(a, _consts[31]))
	m.T0[oT].(func(*base.Module, int32))(m, an)
	a = m.M
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	goto F
et:
	oM = *(*int32)(unsafe.Add(a, _consts[32]))
	oN = m.T0[oM].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	oP = 25704416
	oQ = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = oQ - oN
	oR = 25704452
	oS = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = oS - 1
	goto eu
d0:
	oW = *(*int32)(unsafe.Add(a, _consts[32]))
	oX = m.T0[oW].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	oZ = 25704416
	o0 = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = o0 - oX
	o1 = 25704452
	o2 = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = o2 - 1
	goto d1
d2:
	ao = 0
	goto X
d3:
	o8 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	ep = o8
	goto d4
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 267
	ka = *(*int32)(unsafe.Add(a, uint32(l0)))
	pb = *(*int32)(unsafe.Add(a, uint32(ka)+12))
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = pb
	*(*int64)(unsafe.Add(a, uint32(bi))) = eV
	Fn21098(m, ka, 9282223, bi)
	a = m.M
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
	pd = *(*int32)(unsafe.Add(a, _consts[30]))
	if pd != 0 {
		goto ev
	}
ew:
	pl = *(*int32)(unsafe.Add(a, _consts[31]))
	m.T0[pl].(func(*base.Module, int32))(m, ay)
	a = m.M
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	ao = 0
	goto X
ev:
	pe = *(*int32)(unsafe.Add(a, _consts[32]))
	pf = m.T0[pe].(func(*base.Module, int32) int32)(m, ay)
	a = m.M
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	ph = 25704416
	pi = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = pi - pf
	pj = 25704452
	pk = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = pk - 1
	goto ew
d6:
	cn = eq<<7&16256 | kf
	co = 2
	goto G
d7:
	cn = kf<<7&16256 | eq<<14&2080768 | kg
	co = 3
	goto G
d8:
	*(*int64)(unsafe.Add(a, uint32(ap))) = base.I64_extend_i32_u(er) & 255
	aq = 1
	goto q
d9:
	*(*int64)(unsafe.Add(a, uint32(ap))) = base.I64_extend_i32_u(ki<<7&16256 | es)
	aq = 2
	goto q
ea:
	*(*int64)(unsafe.Add(a, uint32(ap))) = base.I64_extend_i32_u(bj | es<<7&16256)
	aq = 3
	goto q
eb:
	*(*int64)(unsafe.Add(a, uint32(ap))) = base.I64_extend_i32_u(cl | bj<<7)
	aq = 4
	goto q
ec:
	*(*int64)(unsafe.Add(a, uint32(ap))) = base.I64_extend_i32_u(et|cl<<7) | base.I64_extend_i32_u(int32(uint32(bj)>>18))<<32
	aq = 5
	goto q
ed:
	*(*int64)(unsafe.Add(a, uint32(ap))) = base.I64_extend_i32_u(eu|et<<7&266354560) | base.I64_extend_i32_u(int32(uint32(cm)>>18))<<32
	aq = 6
	goto q
ee:
	kr = 7
	*(*int64)(unsafe.Add(a, uint32(ap))) = base.I64_extend_i32_u(kq&-266354561|eu<<(uint(kr)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(cm)>>11))<<32
	aq = kr
	goto q
ef:
	*(*int64)(unsafe.Add(a, uint32(ap))) = base.I64_extend_i32_u(kt&-266354561|ku<<7) | base.I64_extend_i32_u(int32(uint32(cm)>>4))<<32
	aq = 8
	goto q
eg:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 267
	kx = *(*int32)(unsafe.Add(a, uint32(l0)))
	pr = *(*int32)(unsafe.Add(a, uint32(kx)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pr
	Fn21098(m, kx, 9282192, b+48)
	a = m.M
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	goto w
eh:
	base.MemoryCopy(m, cp+kb, kc, aC)
	goto ei
bq:
	kz = y - z
	ev = cD - y
	if ev <= 0 {
		goto Z
	}
	if ev == 0 {
		goto Z
	}
	base.MemoryCopy(m, c+z, y+c, ev)
Z:
	aL = k - kz
	kA = 8
	pB = aL<<(uint(kA)%32) | int32(uint32(aL&65280)>>(uint(kA)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(pB)
	if 0 < A {
		goto ex
	}
ey:
	pY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eO = aL
	eP = pY
aa:
	Fn21122(m, l0, base.I64_extend_i32_s(eP)+base.I64_extend_i32_u(bq)<<37, c, eO)
	a = m.M
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
	goto br
ex:
	ew = 0
	kB = ew
	ex = ew
	cq = aL
	ey = ew
ez:
	w = ex + l
	kC = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	ez = kC & 255
	if 0 <= kC {
		ct = ez
		cu = 1
		goto H
	}
	kD = int32(*(*int8)(unsafe.Add(a, uint32(w)+1)))
	kE = kD & 255
	if 0 <= kD {
		goto eA
	}
	kF = int32(*(*int8)(unsafe.Add(a, uint32(w)+2)))
	if 0 <= kF {
		goto eB
	}
	as = b + 184
	eA = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	if 0 <= eA {
		goto eC
	}
	kG = 255
	kH = eA & kG
	kI = int32(*(*int8)(unsafe.Add(a, uint32(w)+1)))
	eB = kI & kG
	if 0 <= kI {
		goto eD
	}
	kJ = int32(*(*int8)(unsafe.Add(a, uint32(w)+2)))
	bk = (kJ&127 | kH<<14) & 2080895
	if 0 <= kJ {
		goto eE
	}
	kK = int32(*(*int8)(unsafe.Add(a, uint32(w)+3)))
	cr = (eB<<14 | kK&127) & 2080895
	if 0 <= kK {
		goto eF
	}
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	eC = kL | bk<<14
	kM = base.I32_extend8_s(kL)
	if 0 <= kM {
		goto eG
	}
	kN = int32(*(*int8)(unsafe.Add(a, uint32(w)+5)))
	eD = kN&255 | cr<<14
	cs = cr | bk<<7
	if 0 <= kN {
		goto eH
	}
	kO = int32(*(*int8)(unsafe.Add(a, uint32(w)+6)))
	kP = kO&255 | eC<<14
	if 0 <= kO {
		goto eI
	}
	kR = int32(*(*int8)(unsafe.Add(a, uint32(w)+7)))
	kS = kR&255 | eD<<14
	kT = kP & 2080895
	if 0 <= kR {
		goto eJ
	}
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	kU = 15
	*(*int64)(unsafe.Add(a, uint32(as))) = base.I64_extend_i32_u(kS<<8&532709120|(pC|kT<<(uint(kU)%32))) | base.I64_extend_i32_u(int32(uint32(kM)>>3)&kU|cs<<4)<<32
	at = 9
s:
	pD = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ct = pD & 2147483647
	cu = at
H:
	kV = ex + cu
	cv = kB + ct
	if ar != cv {
		goto eK
	}
	cz = cq
	k9 = ey
eL:
	if kV < A {
		kB = cv
		ex = kV
		cq = cz
		ey = k9
		goto ez
	}
	eN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cz != aL {
		goto eM
	}
	la = 1
	if eN == la {
		eO = aL
		eP = la
		goto aa
	}
	Fn21200(m, l0, bq, eN)
	a = m.M
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	goto ey
eA:
	ct = ez<<7&16256 | kE
	cu = 2
	goto H
eB:
	ct = kE<<7&16256 | ez<<14&2080768 | kF
	cu = 3
	goto H
eC:
	*(*int64)(unsafe.Add(a, uint32(as))) = base.I64_extend_i32_u(eA) & 255
	at = 1
	goto s
eD:
	*(*int64)(unsafe.Add(a, uint32(as))) = base.I64_extend_i32_u(kH<<7&16256 | eB)
	at = 2
	goto s
eE:
	*(*int64)(unsafe.Add(a, uint32(as))) = base.I64_extend_i32_u(bk | eB<<7&16256)
	at = 3
	goto s
eF:
	*(*int64)(unsafe.Add(a, uint32(as))) = base.I64_extend_i32_u(cr | bk<<7)
	at = 4
	goto s
eG:
	*(*int64)(unsafe.Add(a, uint32(as))) = base.I64_extend_i32_u(eC|cr<<7) | base.I64_extend_i32_u(int32(uint32(bk)>>18))<<32
	at = 5
	goto s
eH:
	*(*int64)(unsafe.Add(a, uint32(as))) = base.I64_extend_i32_u(eD|eC<<7&266354560) | base.I64_extend_i32_u(int32(uint32(cs)>>18))<<32
	at = 6
	goto s
eI:
	kQ = 7
	*(*int64)(unsafe.Add(a, uint32(as))) = base.I64_extend_i32_u(kP&-266354561|eD<<(uint(kQ)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(cs)>>11))<<32
	at = kQ
	goto s
eJ:
	*(*int64)(unsafe.Add(a, uint32(as))) = base.I64_extend_i32_u(kS&-266354561|kT<<7) | base.I64_extend_i32_u(int32(uint32(cs)>>4))<<32
	at = 8
	goto s
eK:
	h = c + cq
	if z < cv {
		goto eN
	}
	kW = 0
eO:
	kX = cv - kW
	aM = kX - ey
	if uint32(aM) <= 127 {
		goto eP
	}
	if uint32(aM) <= 16383 {
		goto eQ
	}
	av = base.I64_extend_i32_s(aM)
	if uint64(av) <= 72057594037927935 {
		goto eR
	}
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(av)
	eL = base.I32_wrap_i64(av)
	az = 128
	pP = int32(uint32(eL)>>8) | az
	*(*uint8)(unsafe.Add(a, uint32(h)+7)) = uint8(pP)
	pQ = int32(uint32(eL)>>15) | az
	*(*uint8)(unsafe.Add(a, uint32(h)+6)) = uint8(pQ)
	pR = int32(uint32(eL)>>22) | az
	*(*uint8)(unsafe.Add(a, uint32(h)+5)) = uint8(pR)
	pS = base.I32_wrap_i64(int64(uint64(av)>>29)) | az
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(pS)
	pT = base.I32_wrap_i64(int64(uint64(av)>>36)) | az
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(pT)
	pU = base.I32_wrap_i64(int64(uint64(av)>>43)) | az
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(pU)
	pV = base.I32_wrap_i64(int64(uint64(av)>>50)) | az
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(pV)
	pW = base.I32_wrap_i64(int64(uint64(av)>>57)) | az
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(pW)
	k8 = 9
eS:
	eM = k8
ab:
	cz = eM + cq
	k9 = kX
	goto eL
eN:
	kW = kz
	goto eO
eP:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aM)
	eM = 1
	goto ab
eQ:
	pE = aM & 127
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(pE)
	pF = int32(uint32(aM)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(pF)
	eM = 2
	goto ab
eR:
	pG = m.G0
	bl = pG - 16
	eX = av
	bm = 1
	eE = bl + 3
	cw = 0
eT:
	pH = base.I32_wrap_i64(eX) | 128
	*(*uint8)(unsafe.Add(a, uint32(cw+(bl+6)))) = uint8(pH)
	eF = 1
	eG = cw + eF
	ln = int64(uint64(eX) >> 7)
	if ln != 0 {
		eX = ln
		bm = bm + eF
		eE = eE + eF
		cw = eG
		goto eT
	}
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+6)))
	pJ = pI & 127
	*(*uint8)(unsafe.Add(a, uint32(bl)+6)) = uint8(pJ)
	kY = bm & 3
	kZ = 0
	if 4 <= uint32(bm) {
		goto eU
	}
	k4 = cw
	k5 = kZ
eV:
	eI = h + k5
	eJ = bl + 6 + k4
	k6 = kY
eW:
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	*(*uint8)(unsafe.Add(a, uint32(eI))) = uint8(pO)
	eK = 1
	k7 = k6 - eK
	if k7 != 0 {
		eI = eI + eK
		eJ = eJ - eK
		k6 = k7
		goto eW
	}
eX:
	k8 = eG
	goto eS
eU:
	aN = eE
	eH = kZ
eY:
	cx = h + eH
	k0 = 3
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(aN+k0))))
	*(*uint8)(unsafe.Add(a, uint32(cx))) = uint8(pK)
	k1 = 1
	k2 = 2
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(aN+k2))))
	*(*uint8)(unsafe.Add(a, uint32(cx+k1))) = uint8(pL)
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(aN+k1))))
	*(*uint8)(unsafe.Add(a, uint32(cx+k2))) = uint8(pM)
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	*(*uint8)(unsafe.Add(a, uint32(cx+k0))) = uint8(pN)
	k3 = 4
	cy = eH + k3
	if bm&-4 != cy {
		aN = aN - k3
		eH = cy
		goto eY
	}
	if kY == 0 {
		goto eX
	}
	k4 = cy ^ -1 + eG
	k5 = cy
	goto eV
eM:
	eO = cz
	eP = eN
	goto aa
bs:
	p1 = *(*int32)(unsafe.Add(a, _consts[32]))
	p2 = m.T0[p1].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	p4 = 25704416
	p5 = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = p5 - p2
	p6 = 25704452
	p7 = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = p7 - 1
	goto bt
}
func Fn21308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, iX, b, iY, cN, ah, cO, iZ, i0, i1, i2, bs, i3, i4, aG, i5 int32
	var cP, cQ, cR, i6, bt, bu, cS, bv, cT, cU, cV, i7, i8, cW, cX, cY int32
	var i9, cZ, ja, jb, ai, jc, jd, q, v, c, je, bw, aH, bx, jf, jg int32
	var w, aI, aJ, c0, c1, by, c2, c3, Q, bz, c4, jh, c5, ji, c6, jj int32
	var R, jk, jl, jm, H, jn, jo, c7, jp, c8, jq, bA, jr, js, jt, I int32
	var ju, jv, c9, jw, da, jx, bB, db, jy, bC, jz, dc, jA, jB, aK, jC int32
	var jD, J, jE, jF, dd, jG, jH, bD, jI, e, d, aj, de, jJ, df, jK int32
	var jL, jM, jN, bE, r, jO, dg, dh, bF, aL, bG, di, K, aM, dj, bH int32
	var bI, S, dk, s, t, dl, dm, bJ, bK, bL, bM, dn, do, dp, jP, jQ int32
	var ak, bN, dq, bO, dr, ds, jR, T, U, dt, bP, du, dv, dw, dx, dy int32
	var dz, dA, bQ, dB, dC, dD, dE, jS, jT, jU, jV, aN, aO, jW, dF, al int32
	var aP, jX, jY, dG, bR, jZ, dH, dI, dJ, dK, dL, aQ, am, dM, dN, dO int32
	var aR, bS, j0, dP, V, z, dQ, j1, W, dR, L, X, bT, bU, aS, bV int32
	var aT, an, aU, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, ao int32
	var aV, d4, d5, d6, d7, d8, ap, aW, d9, ea, eb, ec, ed, ee, ef, eg int32
	var eh, ei, ej, ek, aq, aX, el, em, en, eo, ep, ar, eq, er, Y, es int32
	var j2, j3, et, Z, eu, j4, j5, ev, ew, aa, ex, aY, aZ, ey, ez, eA int32
	var eB, j6, j7, eC, j8, eD, j9, ka, eE, a0, eF, bW, bX, bY, eG, ab int32
	var bZ, eH, eI, eJ, kb, eK, ac, kc, ad, eL, N, kd, a1, ke, kf, b0 int32
	var eM, b1, kg, kh, b2, ki, eN, kj, eO, kk, b3, b4, eP, b5, eQ, eR int32
	var eS, kl, km, eT, eU, eV, kn, b6, eW, ko, as, a2, eX, eY, eZ, e0 int32
	var e1, e2, e3, e4, e5, e6, e7, at, a3, e8, e9, fa, fb, fc, n, kp int32
	var kq, kr, ks, kt, ku, kv, kw, kx, ky, fd, kz, fe, kA, au, ff, fg int32
	var kB, fh, b7, kC, kD, fi, kE, u, b8, fj, fk, b9, kF, kG, kH, fl int32
	var fm, kI, fn, ca, cb, cc, fo, fp, fq, kJ, kK, cd, fr, fs, a4, a5 int32
	var ft, ce, av, cf, cg, ch, ci, kL, kM, fu, kN, o, fv, fw, fx, O int32
	var fy, a6, fz, fA, ae, fB, fC, cj, ck, fD, cl, fE, fF, a7, a8, fG int32
	var fH, kO, kP, kQ, kR, fI, fJ, a9, ba, fK, fL, fM, fN, bb, aw, fO int32
	var fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, bc, ax, fZ, f0, f1, f2 int32
	var f3, kS, bd, f4, f5, cm, f6, f7, kT, f8, cn, f9, kU, ga, kV, co int32
	var kW, kX, gb, cp, gc, gd, cq, kY, A, cr, kZ, ge, be, gf, af, cs int32
	var gg, k0, k1, k2, k3, gh, k4, ct, gi, cu, k5, k6, gj, gk, k7, k8 int32
	var cv, k9, la, B, gl, lb, gm, gn, lc, ld, le, lf, lg, cw, gp, gq int32
	var bf, bg, gr, cx, ay, cy, cz, cA, cB, lh, li, gs, lj, p, gt, gu int32
	var gv, P, gw, bh, gx, gy, ag, gz, gA, cC, cD, gB, cE, gC, gD, bi int32
	var bj, gE, gF, lk, ll, lm, ln, gG, gH, bk, bl, gI, gJ, gK, gL, bm int32
	var az, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, bn, aA, gX, gY int32
	var gZ, g0, g1, lo, bo, g2, g3, cF, g4, g5, lp, g6, cG, lq, lr, ls int32
	var lt, i, f, g, h, j, k, lu, lv, lw, lx, ly, lz, lA, lB, lC int32
	var lD, lE, lF, lG, lH, aB, aC int32
	var g7, lI, C, g8, g9, ha, hb, hc, hd, he, lJ, lK, lL, lM, lN, lO int64
	var lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l4, l5, l6, l7, l8 int64
	var l9, ma, mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo int64
	var mp, mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB, mC, mD, mE int64
	var mF, mG, mH, mI, mJ, D, hf, hg, hh, hi, hj, hk, hl, hm, mK, hn int64
	var mL, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV, E, ho, hp, hq, hr int64
	var hs, ht, hu, x, mW, mX, mY, mZ, m0, m1, m2, m3, hv, hw, hx, hy int64
	var hz, hA, hB, m4, m5, m6, m7, m8, m9, na, nb, bp, nc, nd, ne, nf int64
	var ng, nh, ni, nj, nk, nl, nm, nn, no, np, y, nq, nr, ns, nt, nu int64
	var nv, nw, nx, hC, hD, hE, hF, hG, hH, hI, hJ, hK int64
	var ny, nz, nA, nB, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW float32
	var nC, nD, nE, nF, nG, nH, nI, hX, hY, nJ, nK, nL, nM, nN, nO, nP float32
	var nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ, n0, n1, n2, hZ, h0, h1 float32
	var h2, h3, h4, n3, n4, n5, n6, h5, h6, h7, h8, h9, ia, n7, n8, n9 float32
	var oa, ib, ic, id, ie, ig, ih float32
	var cH, ii, ij, cI, cJ, ik, il, im, aD, bq, in, io, ip, iq, ir, is float64
	var it, iu, iv, iw, ix, iy, iz, aE, aF, iA, iB, br, F, iC, iD, iE float64
	var iF, G, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT float64
	var iU, cK, cL, iV, cM, iW float64
	_, _, _, _, _, _, _, _, _ = i0, kd, kt, kv, k1, lu, lw, lC, lE
	l = 0
	iX = m.G0
	b = iX - 112
	m.G0 = b
	if l3 <= l {
		goto h
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	iY = base.I32_rem_u_s(base.I32_wrap_i64(g7), int32(97))
	cN = *(*int32)(unsafe.Add(a, uint32(l0+iY<<2)+112))
	if cN == 0 {
		goto h
	}
	ah = cN
P:
	lI = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	if g7 != lI {
		goto Q
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	i0 = Fn21298(m, l0, iZ)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	if l1 != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(ah))) = l1
h:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+2)))
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+3)))
	aG = i3<<8 | i4
	i5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	cQ = base.I32_div_s(i5-4, cP)
	if aG < cQ {
		goto T
	}
U:
	if aG == cQ {
		goto V
	}
	lg = m.G0
	cw = lg - 48
	gp = *(*int32)(unsafe.Add(a, uint32(l1)))
	if gp == 0 {
		goto l
	}
	gq = 12
	bf = l2 + gq
	bg = cw + gq
	cx = l1
	cy = gp
	cA = 1
	gr = cx
	ay = cy
	cz = cA
W:
	cB = *(*int32)(unsafe.Add(a, uint32(ay)+24))
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+2)))
	li = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+3)))
	gs = lh<<8 | li
	if gs == 0 {
		goto m
	}
	y = *(*int64)(unsafe.Add(a, uint32(gr)+8))
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	p = cB
	gt = gs
X:
	nq = int64(*(*uint8)(unsafe.Add(a, uint32(p+11))))
	nr = int64(*(*uint8)(unsafe.Add(a, uint32(p+5))))
	gu = p + 4
	ns = int64(*(*uint8)(unsafe.Add(a, uint32(gu))))
	nt = int64(*(*uint8)(unsafe.Add(a, uint32(p+6))))
	nu = int64(*(*uint8)(unsafe.Add(a, uint32(p+7))))
	nv = int64(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	nw = int64(*(*uint8)(unsafe.Add(a, uint32(p+9))))
	nx = int64(*(*uint8)(unsafe.Add(a, uint32(p+10))))
	if y != nq+(nr<<48|ns<<56|nt<<40|nu<<32|nv<<24|nw<<16|nx<<8) {
		goto Y
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	gw = 0
	bh = gw
	gx = gw
Z:
	gy = bh + cw
	ag = 8
	gz = p + bh
	gA = 12
	cC = *(*int32)(unsafe.Add(a, uint32(gz+gA)))
	cD = 16
	gB = -16711936
	*(*int32)(unsafe.Add(a, uint32(gy+ag))) = int32(uint32((cC^base.I32_rotr(cC, cD))&gB)>>(uint(ag)%32)) ^ base.I32_rotr(cC, ag)
	cE = *(*int32)(unsafe.Add(a, uint32(gz+cD)))
	*(*int32)(unsafe.Add(a, uint32(gy+gA))) = int32(uint32((cE^base.I32_rotr(cE, cD))&gB)>>(uint(ag)%32)) ^ base.I32_rotr(cE, ag)
	gC = gx + 2
	if uint32(gC) < uint32(P) {
		bh = bh + ag
		gx = gC
		goto Z
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if gD != 1 {
		goto aa
	}
	if P == 0 {
		goto c
	}
	bi = bf
	bj = bg
	gE = 0
ab:
	gF = 4
	lk = *(*int32)(unsafe.Add(a, uint32(bi-gF)))
	ll = *(*int32)(unsafe.Add(a, uint32(bj-gF)))
	if lk < ll {
		goto d
	}
	lm = *(*int32)(unsafe.Add(a, uint32(bi)))
	ln = *(*int32)(unsafe.Add(a, uint32(bj)))
	if ln < lm {
		goto d
	}
	gG = 8
	gH = gE + 2
	if uint32(gH) < uint32(P) {
		bi = bi + gG
		bj = bj + gG
		gE = gH
		goto ab
	}
c:
	g6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if g6 == 0 {
		goto l
	}
	if base.B2i32(cz == 100) == 0 {
		cx = ay
		cy = g6
		cA = cz + 1
		gr = cx
		ay = cy
		cz = cA
		goto W
	}
m:
	cG = 267
ac:
	if cG != 0 {
		aB = b
		aC = cG
		goto e
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	hK = *(*int64)(unsafe.Add(a, uint32(l2)))
	if l3 == 0 {
		goto ad
	}
	ls = Fn21322(m, l0, hK, hJ)
	a = m.M
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	aB = b
	aC = ls
e:
	m.G0 = aB + 112
	return aC
Q:
	cO = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	if cO != 0 {
		ah = cO
		goto P
	}
	goto h
a:
	return 0
R:
	i2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = i2 + 1
	goto S
b:
	lu = Fn21298(m, l0, j)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	lw = Fn21298(m, l0, k)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	if i != 0 {
		aB = f
		aC = g
		goto e
	}
	ly = *(*int32)(unsafe.Add(a, _consts[30]))
	if ly != 0 {
		goto ae
	}
af:
	lG = *(*int32)(unsafe.Add(a, _consts[31]))
	m.T0[lG].(func(*base.Module, int32))(m, h)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	aB = f
	aC = g
	goto e
n:
	i = 1
	f = b
	g = ai
	h = 0
	j = l
	k = l
	goto b
T:
	cR = bs + cP*aG
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	g8 = 56
	g9 = 65280
	ha = 40
	hb = 16711680
	hc = 24
	hd = 4278190080
	he = 8
	*(*int64)(unsafe.Add(a, uint32(cR+4))) = C<<(uint(g8)%64) | C&g9<<(uint(ha)%64) | (C&hb<<(uint(hc)%64) | C&hd<<(uint(he)%64)) | (int64(uint64(C)>>(uint(he)%64))&hd | int64(uint64(C)>>(uint(hc)%64))&hb | (int64(uint64(C)>>(uint(ha)%64))&g9 | int64(uint64(C)>>(uint(g8)%64))))
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if i6 != 0 {
		goto ag
	}
ah:
	i8 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cW = 1
	cX = aG + cW
	cY = 8
	i9 = cX<<(uint(cY)%32) | int32(uint32(cX&65280)>>(uint(cY)%32))
	*(*uint16)(unsafe.Add(a, uint32(i8)+2)) = uint16(i9)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = cW
	goto U
ag:
	bt = cR + 12
	bu = l2 + 8
	cS = 0
ai:
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	cT = 8
	*(*int32)(unsafe.Add(a, uint32(bt))) = int32(uint32((bv^base.I32_rotr(bv, int32(16)))&-16711936)>>(uint(cT)%32)) ^ base.I32_rotr(bv, cT)
	cU = 4
	cV = cS + 1
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if uint32(cV) < uint32(i7) {
		bt = bt + cU
		bu = bu + cU
		cS = cV
		goto ai
	}
	goto ah
V:
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+2)))
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+3)))
	ai = 7
	jc = Fn19928(m)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	if jc != 0 {
		goto n
	}
	q = ja<<8 | jb
	v = q + 1
	c = Fn19930(m, base.I64_extend_i32_u(v*52))
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	if c == 0 {
		goto n
	}
	bw = v << 2
	if bw != 0 {
		goto aj
	}
ak:
	if q != 0 {
		goto al
	}
am:
	ji = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c6 = ji - 2
	if c6 != 0 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 1
	R = c + q*48
	lR = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	*(*int64)(unsafe.Add(a, uint32(R)+40)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	*(*int64)(unsafe.Add(a, uint32(R)+32)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(R))) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if lX == 1 {
		goto ap
	}
	jB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	jC = Fn19928(m)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	if jC != 0 {
		bD = l
		goto o
	}
	J = Fn19930(m, base.I64_extend_i32_u(jB+32))
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	if J == 0 {
		bD = l
		goto o
	}
	jF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dd = jF + 32
	if dd != 0 {
		goto aq
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = J + 32
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(J))) = aK
	jG = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = jG + 1
	if aK != 0 {
		goto as
	}
at:
	bD = J
o:
	jI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = jI + 1
	e = bD
	d = l1
au:
	aj = 0
	if d == aj {
		i = aj
		f = b
		g = ai
		h = c
		j = e
		k = d
		goto b
	}
	if e == 0 {
		i = aj
		f = b
		g = ai
		h = c
		j = e
		k = d
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if de != 0 {
		goto av
	}
aw:
	df = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if df != 0 {
		goto ax
	}
ay:
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	jM = Fn19928(m)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	if jM != 0 {
		i = aj
		f = b
		g = ai
		h = c
		j = e
		k = d
		goto b
	}
	bE = (jL + 1) * (bw + 4)
	r = Fn19930(m, base.I64_extend_i32_u(bE))
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	if r == 0 {
		i = aj
		f = b
		g = ai
		h = c
		j = e
		k = d
		goto b
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if bE != 0 {
		goto az
	}
aA:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if dh == 0 {
		ab = l
		bZ = l
		goto p
	}
	bF = 2
	aL = r + dg<<(uint(bF)%32) + dg*v<<(uint(bF)%32)
	bG = q + 1
	di = bG & 7
	K = 0
	aM = r
	dj = dh
aB:
	bH = 2
	bI = dj << (uint(bH) % 32)
	S = r + bI + K*v<<(uint(bH)%32)
	*(*int32)(unsafe.Add(a, uint32(r+K<<(uint(bH)%32)))) = S
	dk = 0
	if 7 <= uint32(q) {
		goto aC
	}
	bK = dk
aD:
	bL = bK
	bM = aM + (bI + bK<<2)
	dn = di
aE:
	*(*int32)(unsafe.Add(a, uint32(bM))) = bL
	do = 1
	dp = dn - do
	if dp != 0 {
		bL = bL + do
		bM = bM + 4
		dn = dp
		goto aE
	}
aF:
	jP = m.G0
	m.G0 = jP - 32
	jQ = m.G0
	if jQ < 0 {
		goto aG
	}
	if 2 <= v {
		goto aH
	}
aI:
	jW = m.G0
	m.G0 = jW + 32
	dF = K + 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if uint32(dF) < uint32(al) {
		K = dF
		aM = aM + bG<<(uint(bF)%32)
		dj = al
		goto aB
	}
	if al == 0 {
		ab = l
		bZ = l
		goto p
	}
	aP = c + 12
	jX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	dG = base.I32_div_s(jX-4, jY)
	bR = base.I32_div_s(dG, int32(3))
	jZ = base.I32_div_s(dG, int32(-3))
	dH = jZ + v
	dI = b + 76
	dJ = b + 28
	dK = b + 72
	dL = b + 24
	aQ = al - 2
	am = l
	dM = l
	dN = l
	cJ = float64(0)
aJ:
	ik = float64(0)
	dO = 0
	if bR <= dH {
		goto aK
	}
	cM = ik
	eF = dO
aL:
	bW = base.B2i32(am == 0) | base.F64_lt(cM, cJ)
	if bW != 0 {
		goto aM
	}
	bX = dN
aN:
	if bW != 0 {
		goto aO
	}
	bY = dM
aP:
	if bW != 0 {
		goto aQ
	}
	iW = cJ
aR:
	eG = am + 1
	if eG != al {
		am = eG
		dM = bY
		dN = bX
		cJ = iW
		goto aJ
	}
	ab = bY
	bZ = bX
p:
	eH = 2
	eI = r + bZ<<(uint(eH)%32)
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	kb = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = 48
	ac = c + kb*eK
	my = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(ac)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(ac)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(ac)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mD
	kc = *(*int32)(unsafe.Add(a, uint32(eJ+ab<<(uint(eH)%32))))
	ad = c + kc*eK
	mE = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(ad)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(ad)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(ad)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(ad)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = mJ
	eL = c + 12
	N = 0
aS:
	kd = base.B2i32(N < ab)
	if N < ab {
		goto aT
	}
	a1 = e
aU:
	ke = *(*int32)(unsafe.Add(a, uint32(eI)))
	kf = *(*int32)(unsafe.Add(a, uint32(ke+N<<2)))
	b0 = kf * 48
	eM = c + b0
	b1 = *(*int32)(unsafe.Add(a, uint32(a1)+24))
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+2)))
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+3)))
	b2 = kg<<8 | kh
	ki = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	kj = base.I32_div_s(ki-4, eN)
	if b2 < kj {
		goto aV
	}
aW:
	if N < ab {
		goto aX
	}
	b6 = b + 16
aY:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if ko != 0 {
		goto aZ
	}
	at = b6 + 12
	a3 = b0 + eL
	e8 = 0
a0:
	hZ = *(*float32)(unsafe.Add(a, uint32(at)))
	h0 = *(*float32)(unsafe.Add(a, uint32(a3)))
	if base.F32_gt(hZ, h0) != 0 {
		goto a1
	}
	h1 = h0
a2:
	*(*float32)(unsafe.Add(a, uint32(at))) = h1
	e9 = 4
	fa = at - e9
	h2 = *(*float32)(unsafe.Add(a, uint32(fa)))
	h3 = *(*float32)(unsafe.Add(a, uint32(a3-e9)))
	if base.F32_lt(h2, h3) != 0 {
		goto a3
	}
	h4 = h3
a4:
	*(*float32)(unsafe.Add(a, uint32(fa))) = h4
	fb = 8
	fc = e8 + 2
	if uint32(fc) < uint32(eW) {
		at = at + fb
		a3 = a3 + fb
		e8 = fc
		goto a0
	}
a5:
	if N != q {
		N = N + 1
		goto aS
	}
	n = 0
	kp = *(*int32)(unsafe.Add(a, _consts[30]))
	if kp != 0 {
		goto a6
	}
a7:
	kx = *(*int32)(unsafe.Add(a, _consts[31]))
	m.T0[kx].(func(*base.Module, int32))(m, r)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	fd = Fn21315(m, l0, e)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	if fd != 0 {
		i = n
		f = b
		g = fd
		h = c
		j = e
		k = d
		goto b
	}
	hm = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if hm == 0 {
		goto a8
	}
	hn = hm
a9:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hn
	mL = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = mL
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	mM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if mM == 1 {
		goto ba
	}
	fh = *(*int32)(unsafe.Add(a, uint32(d)))
	if fh == 0 {
		goto bb
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(fh)+24))
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+2)))
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+3)))
	fi = kC<<8 | kD
	if fi != 0 {
		goto bc
	}
bd:
	b9 = 267
be:
	if b9 != 0 {
		i = n
		f = b
		g = b9
		h = c
		j = e
		k = d
		goto b
	}
	kF = *(*int32)(unsafe.Add(a, uint32(au)+24))
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	kH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fl = kF + kG*kH
	fm = b - -64
	E = *(*int64)(unsafe.Add(a, uint32(fm)))
	ho = 56
	hp = 65280
	hq = 40
	hr = 16711680
	hs = 24
	ht = 4278190080
	hu = 8
	*(*int64)(unsafe.Add(a, uint32(fl+4))) = E<<(uint(ho)%64) | E&hp<<(uint(hq)%64) | (E&hr<<(uint(hs)%64) | E&ht<<(uint(hu)%64)) | (int64(uint64(E)>>(uint(hu)%64))&ht | int64(uint64(E)>>(uint(hs)%64))&hr | (int64(uint64(E)>>(uint(hq)%64))&hp | int64(uint64(E)>>(uint(ho)%64))))
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if kI != 0 {
		goto bf
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(au)+20)) = 1
	kK = m.G0
	cd = kK - 48
	fr = *(*int32)(unsafe.Add(a, uint32(au)))
	if fr == 0 {
		goto q
	}
	fs = 12
	a4 = b - -64 + fs
	a5 = cd + fs
	ce = au
	cf = fr
	ch = 1
	ft = ce
	av = cf
	cg = ch
bh:
	ci = *(*int32)(unsafe.Add(a, uint32(av)+24))
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+2)))
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+3)))
	fu = kL<<8 | kM
	if fu == 0 {
		goto r
	}
	x = *(*int64)(unsafe.Add(a, uint32(ft)+8))
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	o = ci
	fv = fu
bi:
	mW = int64(*(*uint8)(unsafe.Add(a, uint32(o+11))))
	mX = int64(*(*uint8)(unsafe.Add(a, uint32(o+5))))
	fw = o + 4
	mY = int64(*(*uint8)(unsafe.Add(a, uint32(fw))))
	mZ = int64(*(*uint8)(unsafe.Add(a, uint32(o+6))))
	m0 = int64(*(*uint8)(unsafe.Add(a, uint32(o+7))))
	m1 = int64(*(*uint8)(unsafe.Add(a, uint32(o+8))))
	m2 = int64(*(*uint8)(unsafe.Add(a, uint32(o+9))))
	m3 = int64(*(*uint8)(unsafe.Add(a, uint32(o+10))))
	if x != mW+(mX<<48|mY<<56|mZ<<40|m0<<32|m1<<24|m2<<16|m3<<8) {
		goto bj
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	fy = 0
	a6 = fy
	fz = fy
bk:
	fA = a6 + cd
	ae = 8
	fB = o + a6
	fC = 12
	cj = *(*int32)(unsafe.Add(a, uint32(fB+fC)))
	ck = 16
	fD = -16711936
	*(*int32)(unsafe.Add(a, uint32(fA+ae))) = int32(uint32((cj^base.I32_rotr(cj, ck))&fD)>>(uint(ae)%32)) ^ base.I32_rotr(cj, ae)
	cl = *(*int32)(unsafe.Add(a, uint32(fB+ck)))
	*(*int32)(unsafe.Add(a, uint32(fA+fC))) = int32(uint32((cl^base.I32_rotr(cl, ck))&fD)>>(uint(ae)%32)) ^ base.I32_rotr(cl, ae)
	fE = fz + 2
	if uint32(fE) < uint32(O) {
		a6 = a6 + ae
		fz = fE
		goto bk
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if fF != 1 {
		goto bl
	}
	if O == 0 {
		goto f
	}
	a7 = a4
	a8 = a5
	fG = 0
bm:
	fH = 4
	kO = *(*int32)(unsafe.Add(a, uint32(a7-fH)))
	kP = *(*int32)(unsafe.Add(a, uint32(a8-fH)))
	if kO < kP {
		goto g
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(a7)))
	kR = *(*int32)(unsafe.Add(a, uint32(a8)))
	if kR < kQ {
		goto g
	}
	fI = 8
	fJ = fG + 2
	if uint32(fJ) < uint32(O) {
		a7 = a7 + fI
		a8 = a8 + fI
		fG = fJ
		goto bm
	}
f:
	f8 = *(*int32)(unsafe.Add(a, uint32(av)))
	if f8 == 0 {
		goto q
	}
	if base.B2i32(cg == 100) == 0 {
		ce = av
		cf = f8
		ch = cg + 1
		ft = ce
		av = cf
		cg = ch
		goto bh
	}
r:
	cn = 267
bn:
	if cn != 0 {
		i = n
		f = b
		g = cn
		h = c
		j = e
		k = d
		goto b
	}
	f9 = l3 + 1
bo:
	kU = *(*int32)(unsafe.Add(a, uint32(e)))
	ga = Fn21308(m, l0, kU, b+16, f9)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	if ga != 0 {
		i = n
		f = b
		g = ga
		h = c
		j = e
		k = d
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(e)+24))
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(co)+2)))
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(co)+3)))
	if kW<<8|kX != 0 {
		goto bp
	}
	ng = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ng != 1 {
		goto s
	}
bq:
	gk = *(*int32)(unsafe.Add(a, uint32(d)+24))
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(gk)+2)))
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(gk)+3)))
	if k7<<8|k8 == 0 {
		goto br
	}
	cv = 0
bs:
	k9 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	la = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	B = k9 + cv*la
	nh = int64(*(*uint8)(unsafe.Add(a, uint32(B+5))))
	ni = int64(*(*uint8)(unsafe.Add(a, uint32(B+4))))
	nj = int64(*(*uint8)(unsafe.Add(a, uint32(B+6))))
	nk = int64(*(*uint8)(unsafe.Add(a, uint32(B+7))))
	nl = int64(*(*uint8)(unsafe.Add(a, uint32(B+8))))
	nm = int64(*(*uint8)(unsafe.Add(a, uint32(B+9))))
	nn = int64(*(*uint8)(unsafe.Add(a, uint32(B+10))))
	no = int64(*(*uint8)(unsafe.Add(a, uint32(B+11))))
	gl = Fn21324(m, l0, nh<<48|ni<<56|nj<<40|nk<<32|nl<<24|nm<<16|nn<<8+no, d, l3)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	if gl != 0 {
		i = n
		f = b
		g = gl
		h = c
		j = e
		k = d
		goto b
	}
	gm = cv + 1
	gn = *(*int32)(unsafe.Add(a, uint32(d)+24))
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(gn)+2)))
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(gn)+3)))
	if uint32(gm) < uint32(lc<<8|ld) {
		cv = gm
		goto bs
	}
	i = n
	f = b
	g = 0
	h = c
	j = e
	k = d
	goto b
aj:
	base.MemoryFill(m, c+v*48, int32(0), bw)
	goto ak
al:
	aH = l
	bx = c + 12
bt:
	jf = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	w = jf + aH*jg
	lJ = int64(*(*uint8)(unsafe.Add(a, uint32(w+5))))
	lK = int64(*(*uint8)(unsafe.Add(a, uint32(w+4))))
	lL = int64(*(*uint8)(unsafe.Add(a, uint32(w+6))))
	lM = int64(*(*uint8)(unsafe.Add(a, uint32(w+7))))
	lN = int64(*(*uint8)(unsafe.Add(a, uint32(w+8))))
	lO = int64(*(*uint8)(unsafe.Add(a, uint32(w+9))))
	lP = int64(*(*uint8)(unsafe.Add(a, uint32(w+10))))
	lQ = int64(*(*uint8)(unsafe.Add(a, uint32(w+11))))
	*(*int64)(unsafe.Add(a, uint32(c+aH*48))) = lJ<<48 | lK<<56 | lL<<40 | lM<<32 | lN<<24 | lO<<16 | lP<<8 + lQ
	aI = w + 12
	aJ = bx
	c0 = 0
bu:
	c1 = 4
	by = *(*int32)(unsafe.Add(a, uint32(aI)))
	c2 = 16
	c3 = -16711936
	Q = 8
	*(*int32)(unsafe.Add(a, uint32(aJ-c1))) = int32(uint32((by^base.I32_rotr(by, c2))&c3)>>(uint(Q)%32)) ^ base.I32_rotr(by, Q)
	bz = *(*int32)(unsafe.Add(a, uint32(aI+c1)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = int32(uint32((bz^base.I32_rotr(bz, c2))&c3)>>(uint(Q)%32)) ^ base.I32_rotr(bz, Q)
	c4 = c0 + 2
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if uint32(c4) < uint32(jh) {
		aI = aI + Q
		aJ = aJ + Q
		c0 = c4
		goto bu
	}
	c5 = aH + 1
	if c5 != q {
		aH = c5
		bx = bx + 48
		goto bt
	}
	goto am
an:
	jj = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	base.MemoryFill(m, jj+2, int32(0), c6)
	goto ao
ap:
	jk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jl = Fn19928(m)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	if jl != 0 {
		bA = l
		goto t
	}
	H = Fn19930(m, base.I64_extend_i32_u(jk+32))
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	if H == 0 {
		bA = l
		goto t
	}
	jo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c7 = jo + 32
	if c7 != 0 {
		goto bv
	}
bw:
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = H + 32
	*(*int32)(unsafe.Add(a, uint32(H))) = l1
	jp = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	c8 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = jp + c8
	jq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = jq + c8
	bA = H
t:
	jr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	js = Fn19928(m)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	if js != 0 {
		bB = l
		goto u
	}
	I = Fn19930(m, base.I64_extend_i32_u(jr+32))
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	if I == 0 {
		bB = l
		goto u
	}
	jv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c9 = jv + 32
	if c9 != 0 {
		goto bx
	}
by:
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = I + 32
	*(*int32)(unsafe.Add(a, uint32(I))) = l1
	jw = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	da = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = jw + da
	jx = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = jx + da
	bB = I
u:
	db = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = db
	jy = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bC = jy + db
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bC
	jz = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	dc = 8
	jA = bC<<(uint(dc)%32) | int32(uint32(bC&65280)>>(uint(dc)%32))
	*(*uint16)(unsafe.Add(a, uint32(jz))) = uint16(jA)
	e = bA
	d = bB
	goto au
bv:
	base.MemoryFill(m, H, int32(0), c7)
	goto bw
bx:
	base.MemoryFill(m, I, int32(0), c9)
	goto by
aq:
	base.MemoryFill(m, J, int32(0), dd)
	goto ar
as:
	jH = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = jH + 1
	goto at
av:
	jJ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	base.MemoryFill(m, jJ, int32(0), de)
	goto aw
ax:
	jK = *(*int32)(unsafe.Add(a, uint32(e)+24))
	base.MemoryFill(m, jK, int32(0), df)
	goto ay
az:
	base.MemoryFill(m, r, int32(0), bE)
	goto aA
aC:
	s = dk
	t = bI + aM
bz:
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	*(*int32)(unsafe.Add(a, uint32(t+28))) = s + 7
	*(*int32)(unsafe.Add(a, uint32(t+24))) = s + 6
	*(*int32)(unsafe.Add(a, uint32(t+20))) = s + 5
	dl = 4
	*(*int32)(unsafe.Add(a, uint32(t+16))) = s + dl
	*(*int32)(unsafe.Add(a, uint32(t+12))) = s + 3
	dm = 8
	*(*int32)(unsafe.Add(a, uint32(t+dm))) = s + 2
	*(*int32)(unsafe.Add(a, uint32(t+dl))) = s + 1
	bJ = s + dm
	if bJ != bG&131064 {
		s = bJ
		t = t + 32
		goto bz
	}
	if di == 0 {
		goto aF
	}
	bK = bJ
	goto aD
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	ak = int32(uint32(v) >> 1)
	Fn21320(m, l0, S, ak, K, c, aL)
	a = m.M
	bN = ak << 2
	dq = S + bN
	bO = v - ak
	Fn21320(m, l0, dq, bO, K, c, aL)
	a = m.M
	if bN != 0 {
		goto bA
	}
bB:
	dr = K << 3
	ds = 0
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	T = ds
	U = ds
v:
	dt = 2
	bP = U << (uint(dt) % 32)
	du = *(*int32)(unsafe.Add(a, uint32(dq+bP)))
	dv = 48
	dw = c + du*dv + dr
	dx = 12
	dy = dw + dx
	dz = 8
	dA = dw + dz
	bQ = T << (uint(dt) % 32)
	dB = *(*int32)(unsafe.Add(a, uint32(aL+bQ)))
	dC = c + dB*dv + dr
	dD = dC + dx
	dE = dC + dz
	if jR == 0 {
		goto bC
	}
	jS = *(*int32)(unsafe.Add(a, uint32(dy)))
	jT = *(*int32)(unsafe.Add(a, uint32(dD)))
	jU = *(*int32)(unsafe.Add(a, uint32(dE)))
	jV = *(*int32)(unsafe.Add(a, uint32(dA)))
	cH = base.F64_convert_i32_s(jU)
	ii = base.F64_convert_i32_s(jS)
	ij = base.F64_convert_i32_s(jT)
	cI = base.F64_convert_i32_s(jV)
bD:
	if T == ak {
		goto i
	}
	if U == bO {
		goto w
	}
	if base.F64_lt(cH, cI) != 0 {
		goto w
	}
	if base.F64_ne(cH, cI) != 0 {
		goto i
	}
	if base.F64_gt(ii, ij) == 0 {
		goto i
	}
w:
	*(*int32)(unsafe.Add(a, uint32(S+bQ+bP))) = dB
	aN = T + 1
	aO = U
bE:
	if aN < ak {
		T = aN
		U = aO
		goto v
	}
	if aO < bO {
		T = aN
		U = aO
		goto v
	}
	goto aI
bA:
	base.MemoryCopy(m, aL, S, bN)
	goto bB
bC:
	ny = *(*float32)(unsafe.Add(a, uint32(dy)))
	nz = *(*float32)(unsafe.Add(a, uint32(dD)))
	nA = *(*float32)(unsafe.Add(a, uint32(dE)))
	nB = *(*float32)(unsafe.Add(a, uint32(dA)))
	cH = base.F64_promote_f32(nA)
	ii = base.F64_promote_f32(ny)
	ij = base.F64_promote_f32(nz)
	cI = base.F64_promote_f32(nB)
	goto bD
i:
	*(*int32)(unsafe.Add(a, uint32(S+bQ+bP))) = du
	aN = T
	aO = U + 1
	goto bE
aK:
	aR = 2
	bS = *(*int32)(unsafe.Add(a, uint32(r+am<<(uint(aR)%32))))
	j0 = *(*int32)(unsafe.Add(a, uint32(bS+q<<(uint(aR)%32))))
	dP = 48
	V = c + j0*dP
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	dQ = z + aR
	j1 = *(*int32)(unsafe.Add(a, uint32(bS)))
	W = c + j1*dP
	dR = z << (uint(aR) % 32)
	il = float64(0)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	X = bR
	bT = L
	im = ik
	aD = il
	bU = dO
	bq = il
bF:
	lY = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = lZ
	l4 = *(*int64)(unsafe.Add(a, uint32(W)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l4
	l5 = *(*int64)(unsafe.Add(a, uint32(W)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(W)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(W)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(V)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(V)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(V)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(V)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = md
	if 2 <= uint32(q) {
		goto bG
	}
	er = bT
bH:
	Y = b - -64 + dR
	es = dQ
	in = float64(0)
bI:
	if L == 0 {
		goto bJ
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	j3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	io = base.F64_convert_i32_s(j2)
	ip = base.F64_convert_i32_s(j3)
bK:
	iq = base.F64_add(in, base.F64_sub(io, ip))
	et = es - 2
	if 3 < uint32(et) {
		Y = Y - 8
		es = et
		in = iq
		goto bI
	}
	Z = dR + (b + 16)
	eu = dQ
	ir = float64(0)
bL:
	if L == 0 {
		goto bM
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	j5 = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	is = base.F64_convert_i32_s(j4)
	it = base.F64_convert_i32_s(j5)
bN:
	iu = base.F64_add(ir, base.F64_sub(it, is))
	ev = eu - 2
	if 3 < uint32(ev) {
		Z = Z - 8
		eu = ev
		ir = iu
		goto bL
	}
	if z != 0 {
		goto bO
	}
	br = float64(1)
bP:
	if L == 0 {
		goto bQ
	}
	G = float64(1)
	switch aQ {
	case 0:
		iI = G
		goto x
	case 1:
		iH = G
		goto y
	case 2:
		iG = G
		goto z
	case 3:
		goto bR
	default:
		iJ = G
	}
bS:
	mm = int64(*(*int32)(unsafe.Add(a, uint32(b)+76)))
	mn = int64(*(*int32)(unsafe.Add(a, uint32(b)+72)))
	switch aQ {
	case 0:
		iQ = G
		goto A
	case 1:
		iP = G
		goto B
	case 2:
		iO = G
		goto C
	case 3:
		goto bT
	default:
		iR = G
	}
bU:
	mw = int64(*(*int32)(unsafe.Add(a, uint32(b)+28)))
	mx = int64(*(*int32)(unsafe.Add(a, uint32(b)+24)))
	iS = base.F64_mul(iJ, base.F64_convert_i64_s(mm-mn))
	iT = base.F64_mul(iR, base.F64_convert_i64_s(mw-mx))
bV:
	iU = base.F64_add(iS, iT)
	if X == bR {
		goto D
	}
	if base.F64_lt(br, aD) != 0 {
		goto D
	}
	if base.F64_ne(br, aD) != 0 {
		cK = aD
		a0 = bU
		cL = bq
		goto E
	}
	if base.F64_lt(iU, bq) == 0 {
		cK = aD
		a0 = bU
		cL = bq
		goto E
	}
D:
	cK = br
	a0 = X
	cL = iU
E:
	iV = base.F64_add(base.F64_add(im, iq), iu)
	if X != dH {
		X = X + 1
		bT = er
		im = iV
		aD = cK
		bU = a0
		bq = cL
		goto bF
	}
	cM = iV
	eF = a0
	goto aL
bG:
	aS = 1
	bV = bT
bW:
	aT = *(*int32)(unsafe.Add(a, uint32(bS+aS<<2)))
	if aS < X {
		goto bX
	}
	if bV&255 != 0 {
		goto bY
	}
	ek = 0
	aq = dJ
	aX = aP + aT*48
	el = ek
bZ:
	hR = *(*float32)(unsafe.Add(a, uint32(aq)))
	hS = *(*float32)(unsafe.Add(a, uint32(aX)))
	if base.F32_gt(hR, hS) != 0 {
		goto b0
	}
	hT = hS
b1:
	*(*float32)(unsafe.Add(a, uint32(aq))) = hT
	em = 4
	en = aq - em
	hU = *(*float32)(unsafe.Add(a, uint32(en)))
	hV = *(*float32)(unsafe.Add(a, uint32(aX-em)))
	if base.F32_lt(hU, hV) != 0 {
		goto b2
	}
	hW = hV
b3:
	*(*float32)(unsafe.Add(a, uint32(en))) = hW
	eo = 8
	ep = el + 2
	if uint32(ep) < uint32(z) {
		aq = aq + eo
		aX = aX + eo
		el = ep
		goto bZ
	}
	ar = ek
j:
	eq = aS + 1
	if eq != q {
		aS = eq
		bV = ar
		goto bW
	}
	er = ar
	goto bH
bX:
	if L != 0 {
		goto b4
	}
	d3 = 0
	ao = dI
	aV = aP + aT*48
	d4 = d3
b5:
	hL = *(*float32)(unsafe.Add(a, uint32(ao)))
	hM = *(*float32)(unsafe.Add(a, uint32(aV)))
	if base.F32_gt(hL, hM) != 0 {
		goto b6
	}
	hN = hM
b7:
	*(*float32)(unsafe.Add(a, uint32(ao))) = hN
	d5 = 4
	d6 = ao - d5
	hO = *(*float32)(unsafe.Add(a, uint32(d6)))
	hP = *(*float32)(unsafe.Add(a, uint32(aV-d5)))
	if base.F32_lt(hO, hP) != 0 {
		goto b8
	}
	hQ = hP
b9:
	*(*float32)(unsafe.Add(a, uint32(d6))) = hQ
	d7 = 8
	d8 = d4 + 2
	if uint32(d8) < uint32(z) {
		ao = ao + d7
		aV = aV + d7
		d4 = d8
		goto b5
	}
	ar = d3
	goto j
b4:
	an = dI
	aU = aP + aT*48
	dS = 0
ca:
	dT = *(*int32)(unsafe.Add(a, uint32(an)))
	dU = *(*int32)(unsafe.Add(a, uint32(aU)))
	if dU < dT {
		goto cb
	}
	dV = dU
cc:
	*(*int32)(unsafe.Add(a, uint32(an))) = dV
	dW = 4
	dX = an - dW
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(aU-dW)))
	if dY < dZ {
		goto cd
	}
	d0 = dZ
ce:
	*(*int32)(unsafe.Add(a, uint32(dX))) = d0
	d1 = 8
	d2 = dS + 2
	if uint32(d2) < uint32(z) {
		an = an + d1
		aU = aU + d1
		dS = d2
		goto ca
	}
	ar = L
	goto j
cb:
	dV = dT
	goto cc
cd:
	d0 = dY
	goto ce
b6:
	hN = hL
	goto b7
b8:
	hQ = hO
	goto b9
bY:
	ap = dJ
	aW = aP + aT*48
	d9 = 0
cf:
	ea = *(*int32)(unsafe.Add(a, uint32(ap)))
	eb = *(*int32)(unsafe.Add(a, uint32(aW)))
	if eb < ea {
		goto cg
	}
	ec = eb
ch:
	*(*int32)(unsafe.Add(a, uint32(ap))) = ec
	ed = 4
	ee = ap - ed
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(aW-ed)))
	if ef < eg {
		goto ci
	}
	eh = eg
cj:
	*(*int32)(unsafe.Add(a, uint32(ee))) = eh
	ei = 8
	ej = d9 + 2
	if uint32(ej) < uint32(z) {
		ap = ap + ei
		aW = aW + ei
		d9 = ej
		goto cf
	}
	ar = bV
	goto j
cg:
	ec = ea
	goto ch
ci:
	eh = ef
	goto cj
b0:
	hT = hR
	goto b1
b2:
	hW = hU
	goto b3
bJ:
	nC = *(*float32)(unsafe.Add(a, uint32(Y+4)))
	nD = *(*float32)(unsafe.Add(a, uint32(Y)))
	io = base.F64_promote_f32(nC)
	ip = base.F64_promote_f32(nD)
	goto bK
bM:
	nE = *(*float32)(unsafe.Add(a, uint32(Z)))
	nF = *(*float32)(unsafe.Add(a, uint32(Z+4)))
	is = base.F64_promote_f32(nE)
	it = base.F64_promote_f32(nF)
	goto bN
bO:
	ew = 0
	aa = ew
	ex = ew
	iv = float64(1)
ck:
	aY = b - -64 + aa
	aZ = b + 16 + aa
	if L == 0 {
		goto cl
	}
	eB = 8
	j6 = *(*int32)(unsafe.Add(a, uint32(aY+eB)))
	j7 = *(*int32)(unsafe.Add(a, uint32(aZ+eB)))
	if j7 < j6 {
		goto cm
	}
	eC = dL
cn:
	j8 = *(*int32)(unsafe.Add(a, uint32(eC+aa)))
	ix = base.F64_convert_i32_s(j8)
	eD = 12
	j9 = *(*int32)(unsafe.Add(a, uint32(aY+eD)))
	iy = base.F64_convert_i32_s(j9)
	ka = *(*int32)(unsafe.Add(a, uint32(aZ+eD)))
	iz = base.F64_convert_i32_s(ka)
	if base.F64_lt(iy, iz) == 0 {
		aE = iz
		aF = ix
		goto k
	}
	aE = iy
	aF = ix
k:
	if base.F64_lt(aE, aF) != 0 {
		goto co
	}
	iA = base.F64_mul(iv, base.F64_sub(aE, aF))
	eE = ex + 2
	if uint32(eE) < uint32(z) {
		aa = aa + 8
		ex = eE
		iv = iA
		goto ck
	}
	iB = iA
cp:
	br = base.F64_add(iB, float64(0))
	goto bP
cq:
	aE = base.F64_promote_f32(hY)
	aF = iw
	goto k
cl:
	ey = 8
	nG = *(*float32)(unsafe.Add(a, uint32(aY+ey)))
	nH = *(*float32)(unsafe.Add(a, uint32(aZ+ey)))
	if base.F32_gt(nG, nH) != 0 {
		goto cr
	}
	ez = dL
cs:
	nI = *(*float32)(unsafe.Add(a, uint32(ez+aa)))
	iw = base.F64_promote_f32(nI)
	eA = 12
	hX = *(*float32)(unsafe.Add(a, uint32(aY+eA)))
	hY = *(*float32)(unsafe.Add(a, uint32(aZ+eA)))
	if base.F32_lt(hX, hY) == 0 {
		goto cq
	}
	aE = base.F64_promote_f32(hX)
	aF = iw
	goto k
cr:
	ez = dK
	goto cs
cm:
	eC = dK
	goto cn
co:
	iB = float64(0)
	goto cp
A:
	mu = int64(*(*int32)(unsafe.Add(a, uint32(b)+36)))
	mv = int64(*(*int32)(unsafe.Add(a, uint32(b)+32)))
	iR = base.F64_mul(iQ, base.F64_convert_i64_s(mu-mv))
	goto bU
B:
	ms = int64(*(*int32)(unsafe.Add(a, uint32(b)+44)))
	mt = int64(*(*int32)(unsafe.Add(a, uint32(b)+40)))
	iQ = base.F64_mul(iP, base.F64_convert_i64_s(ms-mt))
	goto A
C:
	mq = int64(*(*int32)(unsafe.Add(a, uint32(b)+52)))
	mr = int64(*(*int32)(unsafe.Add(a, uint32(b)+48)))
	iP = base.F64_mul(iO, base.F64_convert_i64_s(mq-mr))
	goto B
bT:
	mo = int64(*(*int32)(unsafe.Add(a, uint32(b)+60)))
	mp = int64(*(*int32)(unsafe.Add(a, uint32(b)+56)))
	iO = base.F64_convert_i64_s(mo - mp)
	goto C
F:
	n1 = *(*float32)(unsafe.Add(a, uint32(b)+28))
	n2 = *(*float32)(unsafe.Add(a, uint32(b)+24))
	iS = base.F64_mul(iF, base.F64_promote_f32(base.F32_sub(nR, nS)))
	iT = base.F64_mul(iN, base.F64_promote_f32(base.F32_sub(n1, n2)))
	goto bV
G:
	nZ = *(*float32)(unsafe.Add(a, uint32(b)+36))
	n0 = *(*float32)(unsafe.Add(a, uint32(b)+32))
	iN = base.F64_mul(iM, base.F64_promote_f32(base.F32_sub(nZ, n0)))
	goto F
H:
	nX = *(*float32)(unsafe.Add(a, uint32(b)+44))
	nY = *(*float32)(unsafe.Add(a, uint32(b)+40))
	iM = base.F64_mul(iL, base.F64_promote_f32(base.F32_sub(nX, nY)))
	goto G
I:
	nV = *(*float32)(unsafe.Add(a, uint32(b)+52))
	nW = *(*float32)(unsafe.Add(a, uint32(b)+48))
	iL = base.F64_mul(iK, base.F64_promote_f32(base.F32_sub(nV, nW)))
	goto H
ct:
	nT = *(*float32)(unsafe.Add(a, uint32(b)+60))
	nU = *(*float32)(unsafe.Add(a, uint32(b)+56))
	iK = base.F64_promote_f32(base.F32_sub(nT, nU))
	goto I
bQ:
	F = float64(1)
	switch aQ {
	case 0:
		iE = F
		goto J
	case 1:
		iD = F
		goto K
	case 2:
		iC = F
		goto L
	case 3:
		goto cu
	default:
		iF = F
	}
cv:
	nR = *(*float32)(unsafe.Add(a, uint32(b)+76))
	nS = *(*float32)(unsafe.Add(a, uint32(b)+72))
	switch aQ {
	case 0:
		iM = F
		goto G
	case 1:
		iL = F
		goto H
	case 2:
		iK = F
		goto I
	case 3:
		goto ct
	default:
		iN = F
		goto F
	}
J:
	nP = *(*float32)(unsafe.Add(a, uint32(b)+84))
	nQ = *(*float32)(unsafe.Add(a, uint32(b)+80))
	iF = base.F64_mul(iE, base.F64_promote_f32(base.F32_sub(nP, nQ)))
	goto cv
K:
	nN = *(*float32)(unsafe.Add(a, uint32(b)+92))
	nO = *(*float32)(unsafe.Add(a, uint32(b)+88))
	iE = base.F64_mul(iD, base.F64_promote_f32(base.F32_sub(nN, nO)))
	goto J
L:
	nL = *(*float32)(unsafe.Add(a, uint32(b)+100))
	nM = *(*float32)(unsafe.Add(a, uint32(b)+96))
	iD = base.F64_mul(iC, base.F64_promote_f32(base.F32_sub(nL, nM)))
	goto K
cu:
	nJ = *(*float32)(unsafe.Add(a, uint32(b)+108))
	nK = *(*float32)(unsafe.Add(a, uint32(b)+104))
	iC = base.F64_promote_f32(base.F32_sub(nJ, nK))
	goto L
x:
	mk = int64(*(*int32)(unsafe.Add(a, uint32(b)+84)))
	ml = int64(*(*int32)(unsafe.Add(a, uint32(b)+80)))
	iJ = base.F64_mul(iI, base.F64_convert_i64_s(mk-ml))
	goto bS
y:
	mi = int64(*(*int32)(unsafe.Add(a, uint32(b)+92)))
	mj = int64(*(*int32)(unsafe.Add(a, uint32(b)+88)))
	iI = base.F64_mul(iH, base.F64_convert_i64_s(mi-mj))
	goto x
z:
	mg = int64(*(*int32)(unsafe.Add(a, uint32(b)+100)))
	mh = int64(*(*int32)(unsafe.Add(a, uint32(b)+96)))
	iH = base.F64_mul(iG, base.F64_convert_i64_s(mg-mh))
	goto y
bR:
	me = int64(*(*int32)(unsafe.Add(a, uint32(b)+108)))
	mf = int64(*(*int32)(unsafe.Add(a, uint32(b)+104)))
	iG = base.F64_convert_i64_s(me - mf)
	goto z
aM:
	bX = am
	goto aN
aO:
	bY = eF
	goto aP
aQ:
	iW = cM
	goto aR
aT:
	a1 = d
	goto aU
aV:
	eO = b1 + eN*b2
	D = *(*int64)(unsafe.Add(a, uint32(eM)))
	hf = 56
	hg = 65280
	hh = 40
	hi = 16711680
	hj = 24
	hk = 4278190080
	hl = 8
	*(*int64)(unsafe.Add(a, uint32(eO+4))) = D<<(uint(hf)%64) | D&hg<<(uint(hh)%64) | (D&hi<<(uint(hj)%64) | D&hk<<(uint(hl)%64)) | (int64(uint64(D)>>(uint(hl)%64))&hk | int64(uint64(D)>>(uint(hj)%64))&hi | (int64(uint64(D)>>(uint(hh)%64))&hg | int64(uint64(D)>>(uint(hf)%64))))
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if kk != 0 {
		goto cw
	}
cx:
	km = *(*int32)(unsafe.Add(a, uint32(a1)+24))
	eT = 1
	eU = b2 + eT
	eV = 8
	kn = eU<<(uint(eV)%32) | int32(uint32(eU&65280)>>(uint(eV)%32))
	*(*uint16)(unsafe.Add(a, uint32(km)+2)) = uint16(kn)
	*(*int32)(unsafe.Add(a, uint32(a1)+20)) = eT
	goto aW
cw:
	b3 = eO + 12
	b4 = eM + 8
	eP = 0
cy:
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	eQ = 8
	*(*int32)(unsafe.Add(a, uint32(b3))) = int32(uint32((b5^base.I32_rotr(b5, int32(16)))&-16711936)>>(uint(eQ)%32)) ^ base.I32_rotr(b5, eQ)
	eR = 4
	eS = eP + 1
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if uint32(eS) < uint32(kl) {
		b3 = b3 + eR
		b4 = b4 + eR
		eP = eS
		goto cy
	}
	goto cx
aX:
	b6 = b - -64
	goto aY
aZ:
	as = b6 + 12
	a2 = b0 + eL
	eX = 0
cz:
	eY = *(*int32)(unsafe.Add(a, uint32(as)))
	eZ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if eZ < eY {
		goto cA
	}
	e0 = eZ
cB:
	*(*int32)(unsafe.Add(a, uint32(as))) = e0
	e1 = 4
	e2 = as - e1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(a2-e1)))
	if e3 < e4 {
		goto cC
	}
	e5 = e4
cD:
	*(*int32)(unsafe.Add(a, uint32(e2))) = e5
	e6 = 8
	e7 = eX + 2
	if uint32(e7) < uint32(eW) {
		as = as + e6
		a2 = a2 + e6
		eX = e7
		goto cz
	}
	goto a5
cA:
	e0 = eY
	goto cB
cC:
	e5 = e3
	goto cD
a1:
	h1 = hZ
	goto a2
a3:
	h4 = h2
	goto a4
a6:
	kq = *(*int32)(unsafe.Add(a, _consts[32]))
	kr = m.T0[kq].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	kt = 25704416
	ku = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = ku - kr
	kv = 25704452
	kw = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = kw - 1
	goto a7
a8:
	fe = Fn21315(m, l0, d)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	if fe != 0 {
		i = n
		f = b
		g = fe
		h = c
		j = e
		k = d
		goto b
	}
	mK = *(*int64)(unsafe.Add(a, uint32(d)+8))
	hn = mK
	goto a9
ba:
	ff = l3 + 1
	fg = Fn21308(m, l0, au, b - -64, ff)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	if fg == 0 {
		f9 = ff
		goto bo
	}
	i = n
	f = b
	g = fg
	h = c
	j = e
	k = d
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = fk
	b9 = 0
	goto be
bb:
	fk = -1
	goto M
bc:
	mN = *(*int64)(unsafe.Add(a, uint32(d)+8))
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	u = b7
	b8 = 0
cE:
	mO = int64(*(*uint8)(unsafe.Add(a, uint32(u+11))))
	mP = int64(*(*uint8)(unsafe.Add(a, uint32(u+5))))
	mQ = int64(*(*uint8)(unsafe.Add(a, uint32(u+4))))
	mR = int64(*(*uint8)(unsafe.Add(a, uint32(u+6))))
	mS = int64(*(*uint8)(unsafe.Add(a, uint32(u+7))))
	mT = int64(*(*uint8)(unsafe.Add(a, uint32(u+8))))
	mU = int64(*(*uint8)(unsafe.Add(a, uint32(u+9))))
	mV = int64(*(*uint8)(unsafe.Add(a, uint32(u+10))))
	if mO+(mP<<48|mQ<<56|mR<<40|mS<<32|mT<<24|mU<<16|mV<<8) == mN {
		fk = b8
		goto M
	}
	fj = b8 + 1
	if fi != fj {
		u = u + kE
		b8 = fj
		goto cE
	}
	goto bd
bf:
	fn = 0
	ca = fl + 12
	cb = fm + 8
cF:
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	fo = 8
	*(*int32)(unsafe.Add(a, uint32(ca))) = int32(uint32((cc^base.I32_rotr(cc, int32(16)))&-16711936)>>(uint(fo)%32)) ^ base.I32_rotr(cc, fo)
	fp = 4
	fq = fn + 1
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if uint32(fq) < uint32(kJ) {
		fn = fq
		ca = ca + fp
		cb = cb + fp
		goto cF
	}
	goto bg
q:
	cn = 0
	goto bn
bj:
	fx = fv - 1
	if fx != 0 {
		o = kN + o
		fv = fx
		goto bi
	}
	goto r
g:
	if fF != 0 {
		goto cG
	}
	bc = a4
	ax = a5
	fZ = 0
cH:
	h5 = *(*float32)(unsafe.Add(a, uint32(ax)))
	h6 = *(*float32)(unsafe.Add(a, uint32(bc)))
	if base.F32_gt(h5, h6) != 0 {
		goto cI
	}
	h7 = h6
cJ:
	*(*float32)(unsafe.Add(a, uint32(ax))) = h7
	f0 = 4
	f1 = ax - f0
	h8 = *(*float32)(unsafe.Add(a, uint32(f1)))
	h9 = *(*float32)(unsafe.Add(a, uint32(bc-f0)))
	if base.F32_lt(h8, h9) != 0 {
		goto cK
	}
	ia = h9
cL:
	*(*float32)(unsafe.Add(a, uint32(f1))) = ia
	f2 = 8
	f3 = fZ + 2
	if uint32(f3) < uint32(O) {
		bc = bc + f2
		ax = ax + f2
		fZ = f3
		goto cH
	}
cM:
	hv = 56
	hw = 65280
	hx = 40
	hy = 16711680
	hz = 24
	hA = 4278190080
	hB = 8
	*(*int64)(unsafe.Add(a, uint32(fw))) = x<<(uint(hv)%64) | x&hw<<(uint(hx)%64) | (x&hy<<(uint(hz)%64) | x&hA<<(uint(hB)%64)) | (int64(uint64(x)>>(uint(hB)%64))&hA | int64(uint64(x)>>(uint(hz)%64))&hy | (int64(uint64(x)>>(uint(hx)%64))&hw | int64(uint64(x)>>(uint(hv)%64))))
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if kS != 0 {
		goto cN
	}
cO:
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = 1
	goto f
cP:
	a9 = a4
	ba = a5
	fK = 0
cQ:
	fL = 4
	n3 = *(*float32)(unsafe.Add(a, uint32(a9-fL)))
	n4 = *(*float32)(unsafe.Add(a, uint32(ba-fL)))
	if base.F32_lt(n3, n4) != 0 {
		goto g
	}
	n5 = *(*float32)(unsafe.Add(a, uint32(a9)))
	n6 = *(*float32)(unsafe.Add(a, uint32(ba)))
	if base.F32_gt(n5, n6) != 0 {
		goto g
	}
	fM = 8
	fN = fK + 2
	if uint32(fN) < uint32(O) {
		a9 = a9 + fM
		ba = ba + fM
		fK = fN
		goto cQ
	}
	goto f
bl:
	if O == 0 {
		goto f
	}
	goto cP
cG:
	bb = a4
	aw = a5
	fO = 0
cR:
	fP = *(*int32)(unsafe.Add(a, uint32(aw)))
	fQ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if fQ < fP {
		goto cS
	}
	fR = fQ
cT:
	*(*int32)(unsafe.Add(a, uint32(aw))) = fR
	fS = 4
	fT = aw - fS
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(bb-fS)))
	if fU < fV {
		goto cU
	}
	fW = fV
cV:
	*(*int32)(unsafe.Add(a, uint32(fT))) = fW
	fX = 8
	fY = fO + 2
	if uint32(fY) < uint32(O) {
		bb = bb + fX
		aw = aw + fX
		fO = fY
		goto cR
	}
	goto cM
cS:
	fR = fP
	goto cT
cU:
	fW = fU
	goto cV
cI:
	h7 = h5
	goto cJ
cK:
	ia = h8
	goto cL
cN:
	bd = 8
	f4 = 0
cW:
	f5 = 4
	cm = *(*int32)(unsafe.Add(a, uint32(bd+cd)))
	f6 = 8
	*(*int32)(unsafe.Add(a, uint32(o+bd+f5))) = int32(uint32((cm^base.I32_rotr(cm, int32(16)))&-16711936)>>(uint(f6)%32)) ^ base.I32_rotr(cm, f6)
	f7 = f4 + 1
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if uint32(f7) < uint32(kT) {
		bd = bd + f5
		f4 = f7
		goto cW
	}
	goto cO
s:
	np = *(*int64)(unsafe.Add(a, uint32(l2)))
	le = Fn21324(m, l0, np, d, l3)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	i = n
	f = b
	g = le
	h = c
	j = e
	k = d
	goto b
bp:
	if l3 != 0 {
		goto cX
	}
	gb = 14214
cY:
	cp = 0
	gc = co
	gd = cp
	cq = cp
cZ:
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	A = gc + cq*kY
	m4 = int64(*(*uint8)(unsafe.Add(a, uint32(A+5))))
	m5 = int64(*(*uint8)(unsafe.Add(a, uint32(A+4))))
	m6 = int64(*(*uint8)(unsafe.Add(a, uint32(A+6))))
	m7 = int64(*(*uint8)(unsafe.Add(a, uint32(A+7))))
	m8 = int64(*(*uint8)(unsafe.Add(a, uint32(A+8))))
	m9 = int64(*(*uint8)(unsafe.Add(a, uint32(A+9))))
	na = int64(*(*uint8)(unsafe.Add(a, uint32(A+10))))
	nb = int64(*(*uint8)(unsafe.Add(a, uint32(A+11))))
	bp = m4<<48 | m5<<56 | m6<<40 | m7<<32 | m8<<24 | m9<<16 | na<<8 + nb
	if l3 <= cp {
		goto N
	}
	cr = 0
	kZ = base.I32_rem_u_s(base.I32_wrap_i64(bp), int32(97))
	ge = *(*int32)(unsafe.Add(a, uint32(l0+112+kZ<<2)))
	if ge == cr {
		af = cr
		goto O
	}
	be = ge
c0:
	nc = *(*int64)(unsafe.Add(a, uint32(be)+8))
	if bp == nc {
		goto c1
	}
	gf = *(*int32)(unsafe.Add(a, uint32(be)+28))
	if gf != 0 {
		be = gf
		goto c0
	}
	af = cr
O:
	cs = e
c2:
	if cs == af {
		goto c3
	}
	gg = *(*int32)(unsafe.Add(a, uint32(cs)))
	if gg != 0 {
		cs = gg
		goto c2
	}
	if af == 0 {
		goto N
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(af)))
	k1 = Fn21298(m, l0, k0)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = e
	k3 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k3 + 1
N:
	nd = *(*int64)(unsafe.Add(a, uint32(e)+8))
	gh = m.T0[gb].(func(*base.Module, int32, int64, int64) int32)(m, l0, bp, nd)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	if gh != 0 {
		i = n
		f = b
		g = gh
		h = c
		j = e
		k = d
		goto b
	}
	ne = *(*int64)(unsafe.Add(a, uint32(l2)))
	if bp == ne {
		goto c4
	}
	ct = gd
c5:
	gi = cq + 1
	cu = *(*int32)(unsafe.Add(a, uint32(e)+24))
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+2)))
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+3)))
	if uint32(gi) < uint32(k5<<8|k6) {
		gc = cu
		gd = ct
		cq = gi
		goto cZ
	}
	nf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if nf == 1 {
		goto bq
	}
	gj = 0
	if ct == gj {
		goto s
	}
	i = n
	f = b
	g = gj
	h = c
	j = e
	k = d
	goto b
cX:
	gb = 14213
	goto cY
c1:
	af = be
	goto O
c3:
	i = n
	f = b
	g = 267
	h = c
	j = e
	k = d
	goto b
c4:
	ct = 1
	goto c5
br:
	i = n
	f = b
	g = 0
	h = c
	j = e
	k = d
	goto b
l:
	cG = 0
	goto ac
Y:
	gv = gt - 1
	if gv != 0 {
		p = lj + p
		gt = gv
		goto X
	}
	goto m
d:
	if gD != 0 {
		goto c6
	}
	bn = bf
	aA = bg
	gX = 0
c7:
	ib = *(*float32)(unsafe.Add(a, uint32(aA)))
	ic = *(*float32)(unsafe.Add(a, uint32(bn)))
	if base.F32_gt(ib, ic) != 0 {
		goto c8
	}
	id = ic
c9:
	*(*float32)(unsafe.Add(a, uint32(aA))) = id
	gY = 4
	gZ = aA - gY
	ie = *(*float32)(unsafe.Add(a, uint32(gZ)))
	ig = *(*float32)(unsafe.Add(a, uint32(bn-gY)))
	if base.F32_lt(ie, ig) != 0 {
		goto da
	}
	ih = ig
db:
	*(*float32)(unsafe.Add(a, uint32(gZ))) = ih
	g0 = 8
	g1 = gX + 2
	if uint32(g1) < uint32(P) {
		bn = bn + g0
		aA = aA + g0
		gX = g1
		goto c7
	}
dc:
	hC = 56
	hD = 65280
	hE = 40
	hF = 16711680
	hG = 24
	hH = 4278190080
	hI = 8
	*(*int64)(unsafe.Add(a, uint32(gu))) = y<<(uint(hC)%64) | y&hD<<(uint(hE)%64) | (y&hF<<(uint(hG)%64) | y&hH<<(uint(hI)%64)) | (int64(uint64(y)>>(uint(hI)%64))&hH | int64(uint64(y)>>(uint(hG)%64))&hF | (int64(uint64(y)>>(uint(hE)%64))&hD | int64(uint64(y)>>(uint(hC)%64))))
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if lo != 0 {
		goto dd
	}
de:
	*(*int32)(unsafe.Add(a, uint32(ay)+20)) = 1
	goto c
df:
	bk = bf
	bl = bg
	gI = 0
dg:
	gJ = 4
	n7 = *(*float32)(unsafe.Add(a, uint32(bk-gJ)))
	n8 = *(*float32)(unsafe.Add(a, uint32(bl-gJ)))
	if base.F32_lt(n7, n8) != 0 {
		goto d
	}
	n9 = *(*float32)(unsafe.Add(a, uint32(bk)))
	oa = *(*float32)(unsafe.Add(a, uint32(bl)))
	if base.F32_gt(n9, oa) != 0 {
		goto d
	}
	gK = 8
	gL = gI + 2
	if uint32(gL) < uint32(P) {
		bk = bk + gK
		bl = bl + gK
		gI = gL
		goto dg
	}
	goto c
aa:
	if P == 0 {
		goto c
	}
	goto df
c6:
	bm = bf
	az = bg
	gM = 0
dh:
	gN = *(*int32)(unsafe.Add(a, uint32(az)))
	gO = *(*int32)(unsafe.Add(a, uint32(bm)))
	if gO < gN {
		goto di
	}
	gP = gO
dj:
	*(*int32)(unsafe.Add(a, uint32(az))) = gP
	gQ = 4
	gR = az - gQ
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = *(*int32)(unsafe.Add(a, uint32(bm-gQ)))
	if gS < gT {
		goto dk
	}
	gU = gT
dl:
	*(*int32)(unsafe.Add(a, uint32(gR))) = gU
	gV = 8
	gW = gM + 2
	if uint32(gW) < uint32(P) {
		bm = bm + gV
		az = az + gV
		gM = gW
		goto dh
	}
	goto dc
di:
	gP = gN
	goto dj
dk:
	gU = gS
	goto dl
c8:
	id = ib
	goto c9
da:
	ih = ie
	goto db
dd:
	bo = 8
	g2 = 0
dm:
	g3 = 4
	cF = *(*int32)(unsafe.Add(a, uint32(bo+cw)))
	g4 = 8
	*(*int32)(unsafe.Add(a, uint32(p+bo+g3))) = int32(uint32((cF^base.I32_rotr(cF, int32(16)))&-16711936)>>(uint(g4)%32)) ^ base.I32_rotr(cF, g4)
	g5 = g2 + 1
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if uint32(g5) < uint32(lp) {
		bo = bo + g3
		g2 = g5
		goto dm
	}
	goto de
ad:
	lq = Fn21323(m, l0, hK, hJ)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	aB = b
	aC = lq
	goto e
ae:
	lz = *(*int32)(unsafe.Add(a, _consts[32]))
	lA = m.T0[lz].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	lC = 25704416
	lD = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = lD - lA
	lE = 25704452
	lF = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = lF - 1
	goto af
}
func Fn24703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var I, a3, h, A, dV, dW, a4, hb, dX, hc, hd, dY, he, hf, hg, v int32
	var hh, hi, a5, hj, dZ, d0, hk, hl, bN, hm, hn, ho, hp, hq, J, X int32
	var d1, hr, hs, d2, ht, hu, hv, d3, hw, hx, Y, d4, k, hy, bO, bP int32
	var ay, d5, S, B, ah, Z, aa, hz, bQ, d6, K, hA, bR, az, hB, a6 int32
	var bS, d7, d8, d9, ea, hC, u, T, ab, eb, bT, hD, bU, bV, hE, ec int32
	var hF, ed, bW, ee, ef, a7, hG, eg, eh, ei, ej, ek, bX, bY, hH, el int32
	var hI, em, en, eo, a8, bZ, hJ, b0, a9, aA, ba, bb, ep, eq, b1, er int32
	var es, hK, b2, bc, hL, hM, b3, hN, hO, hP, hQ, hR, hS, hT, hU, hV int32
	var et, hW, l, hX, b4, eu, b5, b6, bd, b7, ev, be, U, hY, b8, aB int32
	var hZ, aC, ew, h0, bf, bg, h1, h2, h3, h4, b9, ca, ex, bh, ey, cb int32
	var aD, aE, L, ez, h5, cc, bi, h6, aF, y, eA, bj, ai, eB, o, bk int32
	var eC, h7, eD, h8, h9, ia, bl, ib, cd, eE, ce, ic, eF, cf, eG, id int32
	var cg, ie, ch, aG, eH, aH, aI, eI, ci, p, eJ, ig, eK, ih, ii, ij int32
	var bm, ik, cj, eL, bn, ck, bo, il, im, in, cl, cm, eM, cn, bp, eN int32
	var io, eO, ip, q, eP, iq, eQ, ir, is, it, bq, iu, co, eR, cp, iv int32
	var cq, cr, aJ, aK, iw, cs, ct, cu, eS, N, ac, eT, ix, eU, eV, iy int32
	var eW, iz, aj, cv, iA, cw, eX, cx, iB, cy, cz, eY, br, cA, eZ, iC int32
	var e0, iD, ak, cB, iE, cC, e1, cD, iF, cE, cF, aL, iG, cG, cH, bs int32
	var e2, e3, cI, iH, e4, iI, r, iJ, e5, iK, iL, iM, bt, e6, iN, iO int32
	var cJ, iP, cK, e7, cL, iQ, cM, cN, aM, iR, e8, e9, z, ad, bu, ae int32
	var bv, bw, iS, cO, fa, iT, fb, iU, fc, iV, fd, iW, fe, iX, iY, ff int32
	var iZ, bx, cP, fg, i0, cQ, fh, i1, fi, i2, cR, fj, i3, fk, fl, fm int32
	var fn, cS, cT, i4, fo, i5, fp, fq, fr, i6, fs, ft, fu, i7, aN, by int32
	var bz, fv, i8, fw, i9, al, cU, ja, cV, fx, cW, aO, fy, jb, cX, cY int32
	var aP, aQ, fz, jc, cZ, fA, jd, fB, je, fC, fD, fE, fF, bA, bB, jf int32
	var V, jg, jh, ji, jj, n, jk, bC, jl, s, fG, jm, C, jn, c0, jo int32
	var jp, jq, jr, js, jt, ju, jv, jw, fH, jx, D, jy, c1, jz, jA, jB int32
	var jC, jD, jE, jF, jG, jH, fI, jI, E, jJ, c2, jK, jL, jM, jN, jO int32
	var jP, jQ, jR, jS, c3, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3 int32
	var j4, j5, fJ, j6, j7, j8, fK, j9, ka, kb, kc, fL, fM, kd, ke, kf int32
	var kg, c4, fN, kh, ki, kj, am, c5, aR, kk, c6, c7, fO, c8, bD, fP int32
	var kl, fQ, km, fR, kn, ko, c9, kp, da, db, aS, fS, bE, kq, kr, ks int32
	var aT, aU, aV, dc, kt, fT, bF, ku, dd, de, kv, fU, kw, an, df, kx int32
	var dg, fV, bG, dh, di, ky, dj, dk, kz, fW, kA, ao, dl, kB, dm, fX int32
	var dn, fY, fZ, aW, aX, aY, aZ, do, kC, dp, dq, kD, j, af, W, i int32
	var ap, aq, ar, as, kE, dr, f0, kF, f1, kG, kH, kI, kJ, kK, kL, f2 int32
	var a0, ds, f3, kM, dt, f4, kN, f5, kO, du, f6, kP, f7, f8, f9, ga int32
	var dv, dw, kQ, gb, kR, gc, gd, ge, kS, gf, gg, gh, a1, b, c, kT int32
	var kU, kV, gi, kW, kX, gj, at, kY, kZ, gk, gl, k0, k1, k2, k3, k4 int32
	var k5, k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk int32
	var ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA int32
	var lB, lC, lD, lE, lF, lG, dx, lH, dy, dz, d, lI, gm, gn, lJ, lK int32
	var lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l4 int32
	var l5, l6, l7, l8, l9, ma, mb, mc, md, me, mf, mg, mh, mi, mj, mk int32
	var ml, mm, mn, mo, mp, mq, mr, ms, mt, dA, mu, dB, dC, e, mv, mw int32
	var mx, gp, my, mz, mA, gq, mB, mC, gr, mD, gs, au, gt, mE, mF, mG int32
	var av, mH, mI, gu, gv, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS, mT int32
	var mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, m8, m9 int32
	var na, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np int32
	var dD, nq, dE, dF, f, nr, gw, gx, ns, nt, nu, nv, nw, nx, ny, nz int32
	var nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO, nP int32
	var nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3, n4, n5 int32
	var n6, n7, n8, dG, n9, dH, dI, g, oa, ob, gy, oc, od, gz, gA, oe int32
	var of, bH, og, oh, oi, oj, ok, ol, om, on, oo, gB, op, oq, aw, or int32
	var O, os, ot, ou, ov, gC, ow, ox, oy, oz, w, oA, oB, oC, oD, gD int32
	var oE, oF, oG, oH, oI, oJ, oK, gE, oL, F, oM, oN, oO, oP, oQ, gF int32
	var oR, oS, oT, oU, oV, gG, oW, oX, oY, oZ, dJ, o0, o1, o2, o3, o4 int32
	var o5, dK, gH, dL, o6, o7, o8, o9, pa, pb, t, P, x, G, H, Q int32
	var R, pc, pd, pe, pf, bI, pg, gI, gJ, ph, pi, dM, pj, pk, pl, pm int32
	var pn, gK, gL, dN, gM, po, pp, pq, gN, bJ, gO, pr, dO, dP, gP, ps int32
	var dQ, pt int32
	var bK, gQ, gR, dR, gS, gT, dS, ag, gU, gV, dT, a2, gW, pu, pv, bL float64
	var ax, gX, gY, gZ, g0, g1, pw, g2, bM, g3, g4, dU float64
	var g5, g6, g7, g8, g9, ha int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = h1, il, ju, jF, jQ, jV, jY, j1, kq, lH, mu, nq, n9, o0
	I = 0
	a3 = m.G0
	h = a3 + -64
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = I
	A = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = A
	if A < I {
		goto aF
	}
	dV = -1
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = dV
	dW = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+51)) = uint8(dW)
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = dV
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = dW
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if a4 == l2 {
		goto aG
	}
	if a4 == 0 {
		goto aH
	}
	hb = *(*int32)(unsafe.Add(a, uint32(l2)))
	dX = 4
	hc = *(*int32)(unsafe.Add(a, uint32(hb-dX)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(a4)))
	he = *(*int32)(unsafe.Add(a, uint32(dY-dX)))
	hf = *(*int32)(unsafe.Add(a, uint32(he)+4))
	if hd == hf {
		J = l2
		X = I
		goto G
	}
	hg = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	v = m.T0[hg].(func(*base.Module, int32) int32)(m, a4)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	if v == 0 {
		dO = l3
		dP = h
		gP = A
		goto aI
	}
	bK = Fn22885(m, l2, a3+-4)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	a5 = a3 + -4
	hj = *(*int32)(unsafe.Add(a, uint32(a5)))
	if hj <= 0 {
		goto aJ
	}
k:
	ho = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if 0 < ho {
		goto aK
	}
	hp = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	Fn22882(m, v, hp)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	J = v
	X = v
G:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	hr = *(*int32)(unsafe.Add(a, uint32(d1)+276))
	if hr == 0 {
		Y = I
		goto H
	}
	hs = *(*int32)(unsafe.Add(a, uint32(d1)+280))
	if hs < 7 {
		Y = I
		goto H
	}
	d2 = Fn25472(m, 284)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	if d2 == 0 {
		goto aL
	}
	hu = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+276))
	d3 = Fn23515(m, d2, hv+384, l0+284, a3+-4)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	hx = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if 0 < hx {
		t = l2
		P = l3
		x = h
		G = J
		H = d3
		Q = X
		R = A
		goto f
	}
	Y = d3
H:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d4
	k = l0 + 92
	hy = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	bO = int32(*(*int16)(unsafe.Add(a, uint32(l0)+96)))
	if bO < d4 {
		goto aM
	}
	bP = bO >> 5
aN:
	if 0 < bP {
		goto aO
	}
	j = l2
	af = l3
	W = A
	i = h
	ap = J
	aq = Y
	ar = X
	as = A
aP:
	kE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dr = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if dr < 0 {
		goto aQ
	}
	f0 = dr >> 5
aR:
	if uint32(f0) <= uint32(W) {
		a1 = W
		goto l
	}
	kF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if dr&2 != 0 {
		goto aS
	}
	f1 = kF
aT:
	kG = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1+f1))))
	if kG != 46 {
		a1 = W
		goto l
	}
	kH = *(*int32)(unsafe.Add(a, uint32(l0)))
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+112))
	kJ = m.T0[kI].(func(*base.Module, int32, int32, int32) int32)(m, l0, 0, i+60)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	if kJ == 0 {
		a1 = W
		goto l
	}
	kL = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	f2 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+96)))
	if f2 < 0 {
		goto aU
	}
	a0 = f2 >> 5
aV:
	ds = 0
	if a0 <= ds {
		goto aW
	}
	f3 = a0 - 1
	kM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dt = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	if dt < 0 {
		goto aX
	}
	f4 = dt >> 5
aY:
	if uint32(f3) < uint32(f4) {
		goto aZ
	}
	du = 65535
a0:
	f6 = Fn24661(m, du)
	a = m.M
	if f6 != 38 {
		goto a1
	}
	gf = ds
a2:
	gg = gf
a3:
	if gg == 0 {
		a1 = W
		goto l
	}
	gh = W + 1
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = gh
	a1 = gh
l:
	b = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if b < 0 {
		goto g
	}
	c = Fn24678(m, l0+284, i+60)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(j)+140)))
	if kU&8 != 0 {
		gi = 1
		goto a4
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(j+10)+100)))
	gi = base.B2i32(kV != 0)
a4:
	if gi != 0 {
		goto I
	}
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+140)))
	if kW&8 != 0 {
		gj = 1
		goto a5
	}
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(j+11)+100)))
	gj = base.B2i32(kX != 0)
a5:
	if gj != 0 {
		goto I
	}
	at = i + 60
	gS = float64(-1)
	kY = *(*int32)(unsafe.Add(a, uint32(at)))
	if 0 < kY {
		ag = gS
		goto m
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if kZ <= 0 {
		goto a6
	}
a7:
	dz = -1
J:
	d = dz
b:
	lI = *(*int32)(unsafe.Add(a, uint32(at)))
	if lI <= 0 {
		goto a8
	}
a9:
	dC = -1
K:
	e = dC
c:
	mv = *(*int32)(unsafe.Add(a, uint32(at)))
	if 0 < mv {
		ag = gS
		goto m
	}
	gT = base.F64_mul(base.F64_convert_i32_s(e+d), float64(0.5))
	if d <= e {
		ag = gT
		goto m
	}
	dS = base.F64_add(gT, float64(12))
	if base.F64_ge(dS, float64(24)) == 0 {
		ag = dS
		goto m
	}
	ag = base.F64_add(dS, float64(-24))
m:
	mw = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if 0 < mw {
		goto g
	}
	Fn22892(m, j, 11, base.I32_trunc_sat_f64_s(ag))
	a = m.M
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	if base.F64_gt(ag, base.F64_trunc(ag)) != 0 {
		goto ba
	}
	gp = 0
bb:
	Fn22892(m, j, 12, gp)
	a = m.M
	my = m.ExcPending
	if my != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = a1
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(i)+51)))
	gA = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if gz|gA == 0 {
		t = j
		P = af
		x = i
		G = ap
		H = aq
		Q = ar
		R = as
		goto f
	}
	if gz != 0 {
		goto bc
	}
	gB = gA
bd:
	if gB == 0 {
		t = j
		P = af
		x = i
		G = ap
		H = aq
		Q = ar
		R = as
		goto f
	}
	op = *(*int32)(unsafe.Add(a, uint32(j)))
	oq = *(*int32)(unsafe.Add(a, uint32(op)+12))
	aw = m.T0[oq].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	if aw == 0 {
		goto be
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)+136))
	os = Fn12170(m, O, 23940660, 23921916, 0)
	a = m.M
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	if os != 0 {
		goto t
	}
	ou = Fn12170(m, O, 23940660, 23937440, 0)
	a = m.M
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	if ou != 0 {
		goto t
	}
	gC = 0
	ow = Fn12170(m, O, 23940660, 23935552, gC)
	a = m.M
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	if ow != 0 {
		goto t
	}
	oy = Fn12170(m, O, 23940660, 23949936, 0)
	a = m.M
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	if oy == 0 {
		w = gC
		goto bf
	}
t:
	w = O
bf:
	Fn22892(m, aw, 15, 0)
	a = m.M
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
	Fn22892(m, aw, 16, 0)
	a = m.M
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	bL = Fn22885(m, aw, i+60)
	a = m.M
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	if w != 0 {
		goto bg
	}
	oH = *(*int32)(unsafe.Add(a, uint32(O)))
	oI = *(*int32)(unsafe.Add(a, uint32(oH)+24))
	m.T0[oI].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, O, bL, 1, i+36, i+32, i+60)
	a = m.M
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
L:
	oK = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if oK == 1 {
		dL = 0
		goto M
	}
	gE = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if gE != 0 {
		dL = gE
		goto M
	}
	if w != 0 {
		goto bh
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(O)))
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)+52))
	o4 = m.T0[o3].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	dK = o4
bi:
	if dK != 0 {
		goto bj
	}
	gH = 3600000
bk:
	dL = gH
M:
	o6 = *(*int32)(unsafe.Add(a, uint32(i)+36))
	Fn22892(m, j, 15, o6)
	a = m.M
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	Fn22892(m, j, 16, dL)
	a = m.M
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(aw)))
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+4))
	m.T0[pa].(func(*base.Module, int32))(m, aw)
	a = m.M
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	t = j
	P = af
	x = i
	G = ap
	H = aq
	Q = ar
	R = as
f:
	if t == G {
		goto h
	}
	pc = *(*int32)(unsafe.Add(a, uint32(x)+60))
	if 0 < pc {
		goto h
	}
	pd = *(*int32)(unsafe.Add(a, uint32(G)+136))
	Fn22882(m, t, pd)
	a = m.M
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	bM = Fn22885(m, G, x+60)
	a = m.M
	pf = m.ExcPending
	if pf != 0 {
		goto a
	}
	bI = x + 60
	pg = *(*int32)(unsafe.Add(a, uint32(bI)))
	if pg <= 0 {
		goto bl
	}
h:
	if H != 0 {
		goto bm
	}
N:
	if Q == 0 {
		gN = P
		bJ = x
		gO = R
		goto bn
	}
	gK = P
	gL = x
	dN = Q
	gM = R
bo:
	po = *(*int32)(unsafe.Add(a, uint32(dN)))
	pp = *(*int32)(unsafe.Add(a, uint32(po)+4))
	m.T0[pp].(func(*base.Module, int32))(m, dN)
	a = m.M
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
	gN = gK
	bJ = gL
	gO = gM
bn:
	pr = *(*int32)(unsafe.Add(a, uint32(bJ)+60))
	if pr <= 0 {
		dQ = bJ
		goto O
	}
	dO = gN
	dP = bJ
	gP = gO
aI:
	ps = *(*int32)(unsafe.Add(a, uint32(dP)+56))
	*(*int32)(unsafe.Add(a, uint32(dO)+8)) = ps
	*(*int32)(unsafe.Add(a, uint32(dO)+4)) = gP
	dQ = dP
O:
	m.G0 = dQ - -64
	return
aH:
	Fn24676(m)
	a = m.M
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	dQ = h
	goto O
aG:
	J = l2
	X = I
	goto G
a:
	return
bp:
	*(*int32)(unsafe.Add(a, uint32(a5))) = 1
	goto k
aJ:
	gQ = float64(1.838821689216e+17)
	if base.F64_gt(bK, gQ) != 0 {
		goto bq
	}
	gR = float64(-1.84303902528e+17)
	if base.F64_lt(bK, gR) != 0 {
		goto br
	}
	hk = Fn25785(m, bK)
	a = m.M
	if hk != 0 {
		goto bp
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(v)+140)))
	dR = bK
	bN = hl
P:
	*(*float64)(unsafe.Add(a, uint32(v)+128)) = dR
	hm = bN&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(v)+140)) = uint8(hm)
	base.MemoryFill(m, v+4, int32(0), int32(120))
	hn = 2
	*(*uint8)(unsafe.Add(a, uint32(v)+124)) = uint8(hn)
	goto k
bq:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+140)))
	if dZ&16 != 0 {
		dR = gQ
		bN = dZ
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = 1
	goto k
br:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+140)))
	if d0&16 != 0 {
		dR = gR
		bN = d0
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = 1
	goto k
aK:
	gK = l3
	gL = h
	dN = v
	gM = A
	goto bo
aL:
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = 7
	t = l2
	P = l3
	x = h
	G = J
	H = I
	Q = X
	R = A
	goto f
aM:
	bP = hy
	goto aN
aO:
	ay = l0 + 98
	d5 = bO
	S = bP
	B = 0
	ah = -1
	Z = I
	aa = I
bs:
	if uint32(S) <= uint32(B) {
		goto u
	}
	hz = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if d5&2 != 0 {
		goto bt
	}
	bQ = hz
bu:
	d6 = bQ + B<<1
	K = int32(*(*uint16)(unsafe.Add(a, uint32(d6))))
	if 127 < uint32(K) {
		goto u
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[37]))))
	if hA == 0 {
		goto u
	}
	bR = 1
	az = B + bR
	if base.B2i32(S <= az)|base.B2i32(uint32(S) <= uint32(az)) != 0 {
		goto bv
	}
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(bQ+az<<1))))
	if hB != K {
		u = B
		T = az
		ab = bR
		goto v
	}
	a6 = B
	bS = d6 + 4
	d7 = -1
bw:
	if a6 != S-2 {
		goto bx
	}
	u = S - 1
	T = S
	ab = S - B
v:
	eb = 0
	if 127 < uint32(K) {
		bT = eb
		goto Q
	}
	g5 = int64(*(*int8)(unsafe.Add(a, uint32(K)+uint32(_consts[38]))))
	if g5 == -1 {
		bT = eb
		goto Q
	}
	g6 = int64(1) << (uint(g5) % 64)
	g7 = 0
	bT = base.B2i32(g6&17187585530 != g7) | base.B2i32(ab < 3)&base.B2i32(g6&503840772 != g7)
Q:
	if bT == 0 {
		goto by
	}
	if ah < 0 {
		goto bz
	}
	aA = ah
	ba = Z
	bb = aa
bA:
	if B == aA {
		goto bB
	}
	eq = ab
	b1 = ba
bC:
	er = 0
	es = Fn24704(m, l0, l1, h+56, K, eq, 1, er, h+51, h+44, J, u, Y, h+40, er)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = es
	if 0 <= es {
		aW = u
		aX = aA
		aY = b1
		aZ = bb
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = bb
	aW = aA - 1
	aX = aA
	aY = b1
	aZ = bb
n:
	do = aW + 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = do
	kC = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	dp = int32(*(*int16)(unsafe.Add(a, uint32(l0)+96)))
	if dp < 0 {
		goto bD
	}
	dq = dp >> 5
bE:
	if do < dq {
		d5 = dp
		S = dq
		B = do
		ah = aX
		Z = aY
		aa = aZ
		goto bs
	}
	kD = *(*int32)(unsafe.Add(a, uint32(h)+56))
	j = l2
	af = l3
	W = kD
	i = h
	ap = J
	aq = Y
	ar = X
	as = A
	goto aP
R:
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = fZ
	aW = fY
	aX = aT
	aY = aU
	aZ = aV
	goto n
w:
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = 9
	t = l2
	P = l3
	x = h
	G = J
	H = Y
	Q = X
	R = A
	goto f
o:
	if K == 108 {
		aW = u
		aX = aT
		aY = aU
		aZ = aV
		goto n
	}
	dc = Fn24704(m, l0, l1, h+56, K, ab, 0, 1, h+51, h+44, J, u, Y, h+40, h+52)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(h)+56))
	if dc^fT == -1 {
		goto bF
	}
	if 0 < dc {
		fY = u
		fZ = dc
		goto R
	}
	goto w
u:
	b2 = h + 8
	bc = h + 56
	hL = *(*int32)(unsafe.Add(a, uint32(l0)))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+112))
	b3 = m.T0[hM].(func(*base.Module, int32, int32, int32) int32)(m, l0, 0, h+60)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	hO = *(*int32)(unsafe.Add(a, uint32(l0)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+112))
	hQ = m.T0[hP].(func(*base.Module, int32, int32, int32) int32)(m, l0, 2, h+60)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	hS = *(*int32)(unsafe.Add(a, uint32(l0)))
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+48))
	hU = m.T0[hT].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	et = 0
	hW = m.G0
	l = hW - 80
	m.G0 = l
	hX = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(hX)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 24309316
	b4 = *(*int32)(unsafe.Add(a, uint32(b2)))
	eu = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b5 = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	if b5 < et {
		goto bG
	}
	b6 = b5 >> 5
bH:
	if b6 <= b4 {
		aD = b4
		goto S
	}
	bd = b6
	b7 = b5
	ev = eu
	be = et
	U = b4
bI:
	if uint32(bd) <= uint32(U) {
		bf = 65535
		bg = U
		goto p
	}
	hY = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if b7&2 != 0 {
		goto bJ
	}
	b8 = hY
bK:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(b8+U<<1))))
	if be&255 == 0 {
		goto bL
	}
bM:
	if aB != 39 {
		bf = aB
		bg = U
		goto p
	}
	aC = U + 1
	if base.B2i32(bd <= aC)|base.B2i32(uint32(bd) <= uint32(aC)) == 0 {
		goto bN
	}
bO:
	b9 = b7
	ca = ev
	ex = be ^ 1
	bh = aC
bP:
	ey = base.I32_extend16_s(b9)
	if ey < 0 {
		goto bQ
	}
	cb = ey >> 5
bR:
	if bh < cb {
		bd = cb
		b7 = b9
		ev = ca
		be = ex
		U = bh
		goto bI
	}
	aD = bh
S:
	aE = *(*int32)(unsafe.Add(a, uint32(bc)))
	if b3 == 0 {
		aJ = aE
		goto x
	}
	L = l + 12
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(L)+4)))
	if ez&1 != 0 {
		goto q
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cc = base.I32_extend16_s(ez)
	if cc < 0 {
		goto bS
	}
	bi = cc >> 5
bT:
	if bi <= 0 {
		goto q
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if cc&2 != 0 {
		goto bU
	}
	aF = h6
bV:
	y = bi
bW:
	eA = 1
	bj = y - eA
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(aF+bj<<(uint(eA)%32)))))
	if ai&64512 == 56320 {
		goto bX
	}
	if ai == 32 {
		ce = bj
		goto bY
	}
	o = ai
	bk = bj
y:
	eC = 1
	if uint32(o) <= 55295 {
		goto bZ
	}
	if uint32(o) <= 65535 {
		goto b0
	}
	if 1114111 < uint32(o) {
		bl = 4756
		goto z
	}
	h9 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(o)>>10)&4194302)+uint32(_consts[39]))))
	ia = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(o)>>4)&126+h9<<1)+uint32(_consts[40]))))
	bl = o&31 + ia<<2
z:
	ib = int32(*(*uint16)(unsafe.Add(a, uint32(bl<<1)+uint32(_consts[40]))))
	if eC<<(uint(ib)%32)&28672 != 0 {
		goto b1
	}
	if 22 < uint32(o-9) {
		cd = 0
		goto T
	}
	cd = base.B2i32(uint32(o-28) < 4294967282)
T:
	eE = cd
b2:
	if eE == 0 {
		goto b3
	}
	ce = bk
bY:
	if 0 < ce {
		y = ce
		goto bW
	}
	ic = int32(*(*uint16)(unsafe.Add(a, uint32(L)+4)))
	cf = 0
	eG = ic
b4:
	id = eG&31 | cf<<5
	*(*uint16)(unsafe.Add(a, uint32(L)+4)) = uint16(id)
	cg = cf
b5:
	if cg <= 0 {
		goto q
	}
	ch = cg
b6:
	aG = 0
b7:
	eH = 1
	aH = aG + eH
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aF+aG<<(uint(eH)%32)))))
	if aI&64512 != 55296 {
		goto U
	}
	if ch == aH {
		goto U
	}
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(aF+aH<<1))))
	if eI&64512 != 56320 {
		ci = aH
		p = aI
		goto V
	}
	ci = aG + 2
	p = aI<<10 + eI - 56613888
V:
	eJ = 1
	if uint32(p) <= 55295 {
		goto b8
	}
	if uint32(p) <= 65535 {
		goto b9
	}
	if 1114111 < uint32(p) {
		bm = 4756
		goto A
	}
	ii = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(p)>>10)&4194302)+uint32(_consts[39]))))
	ij = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(p)>>4)&126+ii<<1)+uint32(_consts[40]))))
	bm = p&31 + ij<<2
A:
	ik = int32(*(*uint16)(unsafe.Add(a, uint32(bm<<1)+uint32(_consts[40]))))
	if eJ<<(uint(ik)%32)&28672 != 0 {
		goto ca
	}
	if 22 < uint32(p-9) {
		cj = 0
		goto W
	}
	cj = base.B2i32(uint32(p-28) < 4294967282)
W:
	eL = cj
cb:
	if eL == 0 {
		ck = aG
		goto cc
	}
	bn = ci
cd:
	if bn < ch {
		aG = bn
		goto b7
	}
	ck = bn
cc:
	if ck <= 0 {
		goto q
	}
	bo = 0
	il = Fn26711(m, L, bo, ck, bo, bo, bo)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
q:
	in = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cl = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if cl < 0 {
		goto ce
	}
	cm = cl >> 5
cf:
	if cm <= aE {
		aJ = aE
		goto x
	}
	eM = cl
	cn = aE << 1
	bp = aE
	eN = cm
cg:
	if uint32(bp) < uint32(eN) {
		goto ch
	}
	q = 65535
ci:
	eP = 1
	if uint32(q) <= 55295 {
		goto cj
	}
	if uint32(q) <= 65535 {
		goto ck
	}
	if 1114111 < uint32(q) {
		bq = 4756
		goto B
	}
	is = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(q)>>10)&4194302)+uint32(_consts[39]))))
	it = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(q)>>4)&126+is<<1)+uint32(_consts[40]))))
	bq = q&31 + it<<2
B:
	iu = int32(*(*uint16)(unsafe.Add(a, uint32(bq<<1)+uint32(_consts[40]))))
	if eP<<(uint(iu)%32)&28672 != 0 {
		goto cl
	}
	if 22 < uint32(q-9) {
		co = 0
		goto X
	}
	co = base.B2i32(uint32(q-28) < 4294967282)
X:
	eR = co
cm:
	if eR == 0 {
		aJ = bp
		goto x
	}
	cp = bp + 1
	iv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cq = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if cq < 0 {
		goto cn
	}
	cr = cq >> 5
co:
	if cp < cr {
		eM = cq
		cn = cn + 2
		bp = cp
		eN = cr
		goto cg
	}
	aJ = cp
x:
	aK = l1 + 6
	iw = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cs = int32(*(*int16)(unsafe.Add(a, uint32(l)+16)))
	if cs < 0 {
		goto cp
	}
	ct = cs >> 5
cq:
	if ct <= 0 {
		goto cr
	}
	cu = l + 18
	eS = cs
	N = aJ
	ac = 0
	eT = ct
cs:
	ix = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eU = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if eU < 0 {
		goto ct
	}
	eV = eU >> 5
cu:
	if eV <= N {
		aP = N
		aQ = ac
		goto i
	}
	if uint32(ac) < uint32(eT) {
		goto cv
	}
	aj = 65535
cw:
	cv = 0
	if aj < cv {
		cw = cv
		goto Y
	}
	if uint32(aj) <= 255 {
		goto cx
	}
	if 27 < uint32(aj-8206) {
		cw = cv
		goto Y
	}
	cw = base.B2i32(uint32(aj-8232) < 4294967272)
Y:
	eX = cw
cy:
	if eX == 0 {
		goto cz
	}
	cx = ac + 1
	iB = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cy = int32(*(*int16)(unsafe.Add(a, uint32(l)+16)))
	if cy < 0 {
		goto cA
	}
	cz = cy >> 5
cB:
	if cz <= cx {
		goto cC
	}
	eY = cy
	br = cx
	cA = ac<<1 + 2
	eZ = cz
cD:
	if uint32(br) < uint32(eZ) {
		goto cE
	}
	ak = 65535
cF:
	cB = 0
	if ak < cB {
		cC = cB
		goto Z
	}
	if uint32(ak) <= 255 {
		goto cG
	}
	if 27 < uint32(ak-8206) {
		cC = cB
		goto Z
	}
	cC = base.B2i32(uint32(ak-8232) < 4294967272)
Z:
	e1 = cC
cH:
	if e1 == 0 {
		aL = br
		goto aa
	}
	cD = br + 1
	iF = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cE = int32(*(*int16)(unsafe.Add(a, uint32(l)+16)))
	if cE < 0 {
		goto cI
	}
	cF = cE >> 5
cJ:
	if cD < cF {
		eY = cE
		br = cD
		cA = cA + 2
		eZ = cF
		goto cD
	}
	aL = cD
aa:
	iG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cG = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if cG < 0 {
		goto cK
	}
	cH = cG >> 5
cL:
	if cH <= N {
		aM = N
		goto ab
	}
	bs = N
	e2 = cG
	e3 = cH
	cI = N << 1
cM:
	if uint32(bs) < uint32(e3) {
		goto cN
	}
	r = 65535
cO:
	if uint32(r) <= 55295 {
		goto cP
	}
	if uint32(r) <= 65535 {
		goto cQ
	}
	if 1114111 < uint32(r) {
		bt = 6052
		goto C
	}
	iL = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(r)>>10)&4194302)+uint32(_consts[41]))))
	iM = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(r)>>4)&126+iL<<1)+uint32(_consts[42]))))
	bt = r&31 + iM<<2
C:
	e6 = 1
	iN = int32(*(*uint16)(unsafe.Add(a, uint32(bt<<(uint(e6)%32))+uint32(_consts[42]))))
	iO = *(*int32)(unsafe.Add(a, uint32(iN<<2)+uint32(_consts[43])))
	if iO&e6 == 0 {
		goto cR
	}
cS:
	cL = bs + 1
	iQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cM = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if cM < 0 {
		goto cT
	}
	cN = cM >> 5
cU:
	if cL < cN {
		bs = cL
		e2 = cM
		e3 = cN
		cI = cI + 2
		goto cM
	}
	aM = cL
ab:
	if b3 != 0 {
		goto ac
	}
	if aM != N {
		goto ac
	}
	bE = 0
D:
	kq = Fn26714(m, l+12)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	m.G0 = l + 80
	if bE == 0 {
		goto w
	}
	ks = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aW = ks
	aX = -1
	aY = Z
	aZ = aa
	goto n
bt:
	bQ = ay
	goto bu
bv:
	u = B
	T = az
	ab = bR
	goto v
cV:
	u = d9
	T = a6 + 2
	ab = 0 - ea
	goto v
bx:
	d8 = 1
	d9 = a6 + d8
	ea = d7 - d8
	hC = int32(*(*uint16)(unsafe.Add(a, uint32(bS))))
	if hC == K {
		a6 = d9
		bS = bS + 2
		d7 = ea
		goto bw
	}
	goto cV
by:
	aT = -1
	aU = Z
	aV = aa
	goto o
bz:
	hD = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	bU = int32(*(*int16)(unsafe.Add(a, uint32(l0)+96)))
	if bU < 0 {
		goto cW
	}
	bV = bU >> 5
cX:
	if bV <= T {
		aT = ah
		aU = Z
		aV = aa
		goto o
	}
	if uint32(T) < uint32(bV) {
		goto cY
	}
	ed = 65535
cZ:
	bW = ed & 65535
	if uint32(bW) <= 127 {
		goto c0
	}
	a7 = 38
c1:
	if a7 == 38 {
		aT = ah
		aU = Z
		aV = aa
		goto o
	}
	hG = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+96)))
	eh = base.I32_extend16_s(eg)
	if eh < 0 {
		goto c2
	}
	ei = eh >> 5
c3:
	ej = 1
	ek = 2
	bX = T - ej
	bY = T<<(uint(ej)%32) + ek
c4:
	if uint32(bX+2) < uint32(ei) {
		goto c5
	}
	em = 65535
c6:
	en = bX + 1
	if em&65535 == bW {
		bX = en
		bY = bY + 2
		goto c4
	}
	eo = 0
	if a7 != 38 {
		goto c7
	}
	a8 = eo
c8:
	if a8 != 0 {
		goto c9
	}
	bZ = Z
da:
	hJ = *(*int32)(unsafe.Add(a, uint32(h)+56))
	if a8 != 0 {
		goto db
	}
	b0 = aa
dc:
	if a8 != 0 {
		goto dd
	}
	a9 = ah
de:
	if a9 < 0 {
		aT = a9
		aU = bZ
		aV = b0
		goto o
	}
	aA = a9
	ba = bZ
	bb = b0
	goto bA
cW:
	bV = hD
	goto cX
cY:
	hE = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if bU&2 != 0 {
		goto df
	}
	ec = hE
dg:
	hF = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1+ec))))
	ed = hF
	goto cZ
df:
	ec = ay
	goto dg
c0:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+uint32(_consts[38]))))
	if ee == 255 {
		goto dh
	}
	ef = ee
di:
	a7 = base.I32_extend8_s(ef)
	goto c1
dh:
	ef = 38
	goto di
c2:
	ei = hG
	goto c3
c5:
	hH = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if eg&ek != 0 {
		goto dj
	}
	el = hH
dk:
	hI = int32(*(*uint16)(unsafe.Add(a, uint32(el+bY))))
	em = hI
	goto c6
dj:
	el = ay
	goto dk
c7:
	g8 = int64(1) << (uint(base.I64_extend_i32_u(a7)) % 64)
	g9 = 0
	a8 = base.B2i32(g8&17187585530 != g9) | base.B2i32(en-u < 3)&base.B2i32(g8&503840772 != g9)
	goto c8
c9:
	bZ = eo
	goto da
db:
	b0 = hJ
	goto dc
dd:
	a9 = B
	goto de
bB:
	ep = ab - ba
	if ep == 0 {
		goto w
	}
	eq = ep
	b1 = ba + 1
	goto bC
bG:
	b6 = eu
	goto bH
p:
	*(*uint16)(unsafe.Add(a, uint32(l)+78)) = uint16(bf)
	h1 = Fn26695(m, l+12, l+78, 0, 1)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	h4 = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	b9 = h4
	ca = h3
	ex = be
	bh = bg + 1
	goto bP
bJ:
	b8 = k + 6
	goto bK
bL:
	if 127 < uint32(aB) {
		bf = aB
		bg = U
		goto p
	}
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[37]))))
	if hZ != 0 {
		aD = U
		goto S
	}
	goto bM
bN:
	ew = 39
	h0 = int32(*(*uint16)(unsafe.Add(a, uint32(b8+aC<<1))))
	if h0 == ew {
		bf = ew
		bg = aC
		goto p
	}
	goto bO
bQ:
	cb = ca
	goto bR
bS:
	bi = h5
	goto bT
bU:
	aF = l + 18
	goto bV
dl:
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = y
	ie = eF | 65504
	*(*uint16)(unsafe.Add(a, uint32(L)+4)) = uint16(ie)
	ch = y
	goto b6
b3:
	if bi <= y {
		cg = y
		goto b5
	}
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(L)+4)))
	if 1023 < uint32(y) {
		goto dl
	}
	cf = y
	eG = eF
	goto b4
bX:
	if y == 1 {
		goto dm
	}
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(aF+y<<1-4))))
	if eB&64512 != 55296 {
		o = ai
		bk = bj
		goto y
	}
	o = ai + eB<<10 - 56613888
	bk = y - 2
	goto y
dm:
	o = ai
	bk = 0
	goto y
bZ:
	h7 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(o)>>4)&268435454)+uint32(_consts[40]))))
	bl = o&31 + h7<<2
	goto z
b0:
	if uint32(o) < 56320 {
		goto dn
	}
	eD = 0
do:
	h8 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(o)>>4)&268435454+eD)+uint32(_consts[40]))))
	bl = o&31 + h8<<2
	goto z
dn:
	eD = 640
	goto do
b1:
	if o == 160 {
		goto ad
	}
	if o == 8239 {
		goto ad
	}
	if o != 8199 {
		cd = eC
		goto T
	}
ad:
	eE = 0
	goto b2
U:
	if aI == 32 {
		bn = aH
		goto cd
	}
	ci = aH
	p = aI
	goto V
b8:
	ig = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(p)>>4)&268435454)+uint32(_consts[40]))))
	bm = p&31 + ig<<2
	goto A
b9:
	if uint32(p) < 56320 {
		goto dp
	}
	eK = 0
dq:
	ih = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(p)>>4)&268435454+eK)+uint32(_consts[40]))))
	bm = p&31 + ih<<2
	goto A
dp:
	eK = 640
	goto dq
ca:
	if p == 160 {
		goto ae
	}
	if p == 8239 {
		goto ae
	}
	if p != 8199 {
		cj = eJ
		goto W
	}
ae:
	eL = 0
	goto cb
ce:
	cm = in
	goto cf
ch:
	io = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if eM&2 != 0 {
		goto dr
	}
	eO = io
ds:
	ip = int32(*(*uint16)(unsafe.Add(a, uint32(eO+cn))))
	q = ip
	goto ci
dr:
	eO = l1 + 6
	goto ds
cj:
	iq = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(q)>>4)&268435454)+uint32(_consts[40]))))
	bq = q&31 + iq<<2
	goto B
ck:
	if uint32(q) < 56320 {
		goto dt
	}
	eQ = 0
du:
	ir = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(q)>>4)&268435454+eQ)+uint32(_consts[40]))))
	bq = q&31 + ir<<2
	goto B
dt:
	eQ = 640
	goto du
cl:
	if q == 160 {
		goto af
	}
	if q == 8239 {
		goto af
	}
	if q != 8199 {
		co = eP
		goto X
	}
af:
	eR = 0
	goto cm
cn:
	cr = iv
	goto co
i:
	if 0 < aQ {
		aS = aP
		goto r
	}
	fz = 0
	jc = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cZ = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	if cZ < fz {
		goto dv
	}
	fA = cZ >> 5
dw:
	if uint32(aD) < uint32(fA) {
		goto dx
	}
	fC = 65535
dy:
	fD = fC & 65535
	if uint32(fD) <= 127 {
		goto dz
	}
	bA = 38
dA:
	if bA != 38 {
		goto dB
	}
	c5 = fz
dC:
	aR = *(*int32)(unsafe.Add(a, uint32(bc)))
	kk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c6 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if c6 < 0 {
		goto dD
	}
	c7 = c6 >> 5
dE:
	if c7 <= aR {
		goto dF
	}
	fO = c6
	c8 = aR << 1
	bD = aR
	fP = c7
dG:
	if uint32(bD) < uint32(fP) {
		goto dH
	}
	fR = 65535
dI:
	if c5 == 0 {
		goto dJ
	}
	kn = Fn26618(m, c5, fR)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	if kn == 0 {
		aS = bD
		goto r
	}
	c9 = bD + 1
	kp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	da = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if da < 0 {
		goto dK
	}
	db = da >> 5
dL:
	if c9 < db {
		fO = da
		c8 = c8 + 2
		bD = c9
		fP = db
		goto dG
	}
	aS = c9
r:
	fS = 1
	*(*int32)(unsafe.Add(a, uint32(b2))) = aD - fS
	*(*int32)(unsafe.Add(a, uint32(bc))) = aS
	bE = fS
	goto D
cp:
	ct = iw
	goto cq
cr:
	aP = aJ
	aQ = 0
	goto i
dM:
	aP = fy
	aQ = aO
	goto i
ct:
	eV = ix
	goto cu
ag:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	bv = ae >> 5
	if ae < 0 {
		goto dN
	}
	bw = bv
dO:
	if z < bw {
		goto dP
	}
dQ:
	if b3 != 0 {
		goto dR
	}
dS:
	cW = 0
	if hQ == cW {
		bE = cW
		goto D
	}
	if hU != 0 {
		aP = z
		aQ = ad
		goto i
	}
	bE = cW
	goto D
cv:
	iy = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if eS&2 != 0 {
		goto dT
	}
	eW = iy
dU:
	iz = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<1+eW))))
	aj = iz
	goto cw
dT:
	eW = cu
	goto dU
cx:
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[44]))))
	eX = int32(uint32(iA)>>2) & 1
	goto cy
cz:
	z = N
	ad = ac
	goto ag
cA:
	cz = iB
	goto cB
cC:
	aL = cx
	goto aa
cE:
	iC = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if eY&2 != 0 {
		goto dV
	}
	e0 = iC
dW:
	iD = int32(*(*uint16)(unsafe.Add(a, uint32(e0+cA))))
	ak = iD
	goto cF
dV:
	e0 = cu
	goto dW
cG:
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[44]))))
	e1 = int32(uint32(iE)>>2) & 1
	goto cH
cI:
	cF = iF
	goto cJ
cK:
	cH = iG
	goto cL
cN:
	iH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e2&2 != 0 {
		goto dX
	}
	e4 = iH
dY:
	iI = int32(*(*uint16)(unsafe.Add(a, uint32(e4+cI))))
	r = iI
	goto cO
dX:
	e4 = aK
	goto dY
cP:
	iJ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(r)>>4)&268435454)+uint32(_consts[42]))))
	bt = r&31 + iJ<<2
	goto C
cQ:
	if uint32(r) < 56320 {
		goto dZ
	}
	e5 = 0
d0:
	iK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(r)>>4)&268435454+e5)+uint32(_consts[42]))))
	bt = r&31 + iK<<2
	goto C
dZ:
	e5 = 640
	goto d0
cR:
	cJ = 0
	if r < cJ {
		cK = cJ
		goto ah
	}
	if uint32(r) <= 255 {
		goto d1
	}
	if 27 < uint32(r-8206) {
		cK = cJ
		goto ah
	}
	cK = base.B2i32(uint32(r-8232) < 4294967272)
ah:
	e7 = cK
d2:
	if e7 == 0 {
		aM = bs
		goto ab
	}
	goto cS
d1:
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[44]))))
	e7 = int32(uint32(iP)>>2) & 1
	goto d2
cT:
	cN = iQ
	goto cU
ac:
	iR = *(*int32)(unsafe.Add(a, uint32(l)+20))
	e8 = int32(*(*int16)(unsafe.Add(a, uint32(l)+16)))
	if e8 < 0 {
		goto d3
	}
	e9 = e8 >> 5
d4:
	if e9 <= aL {
		aP = aM
		aQ = aL
		goto i
	}
	z = aM
	ad = aL
	goto ag
d3:
	e9 = iR
	goto d4
E:
	fy = z + 1
	jb = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cX = int32(*(*int16)(unsafe.Add(a, uint32(l)+16)))
	if cX < 0 {
		goto d5
	}
	cY = cX >> 5
d6:
	if aO < cY {
		eS = cX
		N = fy
		ac = aO
		eT = cY
		goto cs
	}
	goto dM
d7:
	aO = ad + 1
	goto E
dN:
	bw = bu
	goto dO
dP:
	iS = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cO = int32(*(*int16)(unsafe.Add(a, uint32(l)+16)))
	if cO < 0 {
		goto d8
	}
	fa = cO >> 5
d9:
	if uint32(ad) < uint32(fa) {
		goto ea
	}
	fc = 65535
eb:
	if uint32(z) < uint32(bw) {
		goto ec
	}
	fe = 65535
ed:
	if fc == fe&65535 {
		goto d7
	}
	goto dQ
d8:
	fa = iS
	goto d9
ea:
	iT = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if cO&2 != 0 {
		goto ee
	}
	fb = iT
ef:
	iU = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<1+fb))))
	fc = iU
	goto eb
ee:
	fb = cu
	goto ef
ec:
	iV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ae&2 != 0 {
		goto eg
	}
	fd = iV
eh:
	iW = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1+fd))))
	fe = iW
	goto ed
eg:
	fd = aK
	goto eh
dR:
	if uint32(bw) <= uint32(z) {
		aN = ae
		by = bv
		bz = bu
		goto F
	}
	iX = *(*int32)(unsafe.Add(a, uint32(bc)))
	if z != iX {
		aN = ae
		by = bv
		bz = bu
		goto F
	}
	iY = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ae&2 != 0 {
		goto ei
	}
	ff = iY
ej:
	iZ = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1+ff))))
	if iZ != 46 {
		aN = ae
		by = bv
		bz = bu
		goto F
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b2)))
	cP = 0
	if bx <= cP {
		goto ek
	}
	fg = bx - 1
	i0 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cQ = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	if cQ < 0 {
		goto el
	}
	fh = cQ >> 5
em:
	if uint32(fg) < uint32(fh) {
		goto en
	}
	cR = 65535
eo:
	fj = Fn24661(m, cR)
	a = m.M
	if fj != 38 {
		goto ep
	}
	fs = cP
eq:
	ft = fs
er:
	if ft != 0 {
		aO = ad
		goto E
	}
	fu = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	i7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aN = fu
	by = fu >> 5
	bz = i7
F:
	if aN < 0 {
		goto es
	}
	fv = by
et:
	if uint32(z) < uint32(fv) {
		goto eu
	}
	al = 65535
ev:
	cU = 0
	if al < cU {
		cV = cU
		goto ai
	}
	if uint32(al) <= 255 {
		goto ew
	}
	if 27 < uint32(al-8206) {
		cV = cU
		goto ai
	}
	cV = base.B2i32(uint32(al-8232) < 4294967272)
ai:
	fx = cV
ex:
	if fx != 0 {
		aO = ad
		goto E
	}
	goto dS
ei:
	ff = aK
	goto ej
ek:
	ft = 0
	goto er
el:
	fh = i0
	goto em
en:
	i1 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if cQ&2 != 0 {
		goto ey
	}
	fi = i1
ez:
	i2 = int32(*(*uint16)(unsafe.Add(a, uint32(fg<<1+fi))))
	cR = i2
	goto eo
ey:
	fi = k + 6
	goto ez
ep:
	i3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	fl = base.I32_extend16_s(fk)
	if fl < 0 {
		goto eA
	}
	fm = fl >> 5
eB:
	fn = 2
	cS = bx<<1 - 4
	cT = cP
eC:
	if uint32(cT+(bx-fn)) < uint32(fm) {
		goto eD
	}
	fp = 65535
eE:
	fq = cT - 1
	if fp&65535 == cR {
		cS = cS - 2
		cT = fq
		goto eC
	}
	fr = 0
	i6 = Fn24662(m, fj, fr-fq)
	a = m.M
	fs = base.B2i32(i6 == fr)
	goto eq
eA:
	fm = i3
	goto eB
eD:
	i4 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if fk&fn != 0 {
		goto eF
	}
	fo = i4
eG:
	i5 = int32(*(*uint16)(unsafe.Add(a, uint32(fo+cS))))
	fp = i5
	goto eE
eF:
	fo = k + 6
	goto eG
es:
	fv = bz
	goto et
eu:
	i8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aN&2 != 0 {
		goto eH
	}
	fw = i8
eI:
	i9 = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1+fw))))
	al = i9
	goto ev
eH:
	fw = aK
	goto eI
ew:
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[44]))))
	fx = int32(uint32(ja)>>2) & 1
	goto ex
d5:
	cY = jb
	goto d6
dv:
	fA = jc
	goto dw
dx:
	jd = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if cZ&2 != 0 {
		goto eJ
	}
	fB = jd
eK:
	je = int32(*(*uint16)(unsafe.Add(a, uint32(aD<<1+fB))))
	fC = je
	goto dy
eJ:
	fB = k + 6
	goto eK
dz:
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(fD)+uint32(_consts[38]))))
	if fE == 255 {
		goto eL
	}
	fF = fE
eM:
	bA = base.I32_extend8_s(fF)
	goto dA
eL:
	fF = 38
	goto eM
dB:
	bB = 0
	jf = m.G0
	V = jf - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bB
	jg = *(*int32)(unsafe.Add(a, _consts[45]))
	if jg == 2 {
		goto aj
	}
	jh = Fn26563(m, 25706880)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	if jh == 0 {
		goto aj
	}
	Fn24990(m, 26, 16935)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	n = Fn25472(m, 12)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	if n != 0 {
		goto eN
	}
	fL = 7
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = fL
	fM = fL
eO:
	*(*int32)(unsafe.Add(a, _consts[46])) = fM
	*(*int32)(unsafe.Add(a, _consts[47])) = n
	Fn26564(m, 25706880)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	ke = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if ke <= 0 {
		goto ak
	}
	am = bB
j:
	m.G0 = V + 16
	c5 = am
	goto dC
ak:
	c4 = *(*int32)(unsafe.Add(a, _consts[47]))
	if 26 < uint32(bA) {
		goto al
	}
	fN = int32(1) << (uint(bA) % 32)
	if fN&98544 == 0 {
		goto eP
	}
	ki = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	am = ki
	goto j
aj:
	kf = *(*int32)(unsafe.Add(a, _consts[46]))
	if 0 < kf {
		am = bB
		goto j
	}
	kg = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if 0 < kg {
		am = bB
		goto j
	}
	goto ak
eN:
	bC = V + 12
	jl = m.G0
	s = jl - 96
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	fG = Fn25472(m, 152)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	if fG == 0 {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = 23939988
	C = s + 32
	jn = 8
	*(*uint16)(unsafe.Add(a, uint32(C)+4)) = uint16(jn)
	*(*int32)(unsafe.Add(a, uint32(C))) = 24309316
	c0 = *(*int32)(unsafe.Add(a, uint32(s+28)))
	if c0 == 0 {
		goto eR
	}
	jp = int32(*(*uint16)(unsafe.Add(a, uint32(c0+40))))
	if jp != 0 {
		goto eS
	}
	jr = 648
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = c0
	*(*uint16)(unsafe.Add(a, uint32(C)+4)) = uint16(jr)
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 21
am:
	js = Fn26674(m, fG, C, bC)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = js
	ju = Fn26714(m, C)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	jw = *(*int32)(unsafe.Add(a, uint32(s)+28))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = jw
eT:
	fH = Fn25472(m, 152)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	if fH == 0 {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 23940030
	D = s + 32
	jy = 8
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(jy)
	*(*int32)(unsafe.Add(a, uint32(D))) = 24309316
	c1 = *(*int32)(unsafe.Add(a, uint32(s+24)))
	if c1 == 0 {
		goto eV
	}
	jA = int32(*(*uint16)(unsafe.Add(a, uint32(c1+38))))
	if jA != 0 {
		goto eW
	}
	jC = 616
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = c1
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(jC)
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 20
an:
	jD = Fn26674(m, fH, D, bC)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = jD
	jF = Fn26714(m, D)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	jH = *(*int32)(unsafe.Add(a, uint32(s)+24))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = jH
eX:
	fI = Fn25472(m, 152)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	if fI == 0 {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = 23940070
	E = s + 32
	jJ = 8
	*(*uint16)(unsafe.Add(a, uint32(E)+4)) = uint16(jJ)
	*(*int32)(unsafe.Add(a, uint32(E))) = 24309316
	c2 = *(*int32)(unsafe.Add(a, uint32(s+20)))
	if c2 == 0 {
		goto eZ
	}
	jL = int32(*(*uint16)(unsafe.Add(a, uint32(c2+28))))
	if jL != 0 {
		goto e0
	}
	jN = 456
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = c2
	*(*uint16)(unsafe.Add(a, uint32(E)+4)) = uint16(jN)
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 15
ao:
	jO = Fn26674(m, fI, E, bC)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = jO
	jQ = Fn26714(m, E)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	jS = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = jS
e1:
	c3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if c3 != 0 {
		goto e2
	}
e3:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	fJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if fJ != 0 {
		goto e4
	}
e5:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	fK = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fK != 0 {
		goto e6
	}
e7:
	*(*int32)(unsafe.Add(a, uint32(bC))) = 7
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
e8:
	m.G0 = s + 96
	kc = *(*int32)(unsafe.Add(a, uint32(V)+12))
	fM = kc
	goto eO
eQ:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	goto eT
eR:
	jo = 2
	*(*uint16)(unsafe.Add(a, uint32(C)+4)) = uint16(jo)
	goto am
eS:
	jq = 1
	*(*uint16)(unsafe.Add(a, uint32(C)+4)) = uint16(jq)
	*(*int64)(unsafe.Add(a, uint32(C)+12)) = 0
	goto am
eU:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	goto eX
eV:
	jz = 2
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(jz)
	goto an
eW:
	jB = 1
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(jB)
	*(*int64)(unsafe.Add(a, uint32(D)+12)) = 0
	goto an
eY:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	goto e1
eZ:
	jK = 2
	*(*uint16)(unsafe.Add(a, uint32(E)+4)) = uint16(jK)
	goto ao
e0:
	jM = 1
	*(*uint16)(unsafe.Add(a, uint32(E)+4)) = uint16(jM)
	*(*int64)(unsafe.Add(a, uint32(E)+12)) = 0
	goto ao
e2:
	jT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if jT == 0 {
		goto ap
	}
	jU = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if jU == 0 {
		goto ap
	}
	jV = Fn26648(m, c3)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	jX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jY = Fn26648(m, jX)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	j1 = Fn26648(m, j0)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	goto e8
ap:
	j3 = Fn26607(m, c3)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	Fn24939(m, j3)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	goto e3
e4:
	j6 = Fn26607(m, fJ)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	Fn24939(m, j6)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	goto e5
e6:
	j9 = Fn26607(m, fK)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	Fn24939(m, j9)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	goto e7
al:
	kj = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	am = kj
	goto j
eP:
	if fN&100663310 == 0 {
		goto al
	}
	kh = *(*int32)(unsafe.Add(a, uint32(c4)))
	am = kh
	goto j
dD:
	c7 = kk
	goto dE
dF:
	aS = aR
	goto r
dH:
	kl = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if fO&2 != 0 {
		goto e9
	}
	fQ = kl
fa:
	km = int32(*(*uint16)(unsafe.Add(a, uint32(fQ+c8))))
	fR = km
	goto dI
e9:
	fQ = aK
	goto fa
dJ:
	aS = aR
	goto r
dK:
	db = kp
	goto dL
bF:
	bF = u + 1
	ku = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	dd = int32(*(*int16)(unsafe.Add(a, uint32(l0)+96)))
	if dd < 0 {
		goto fb
	}
	de = dd >> 5
fc:
	if de <= bF {
		dn = u
		goto aq
	}
	if uint32(bF) < uint32(de) {
		goto fd
	}
	an = 65535
fe:
	df = 0
	if an < df {
		dg = df
		goto ar
	}
	if uint32(an) <= 255 {
		goto ff
	}
	if 27 < uint32(an-8206) {
		dg = df
		goto ar
	}
	dg = base.B2i32(uint32(an-8232) < 4294967272)
ar:
	fV = dg
fg:
	if fV == 0 {
		dn = u
		goto aq
	}
	bG = bF
	dh = u<<1 + 4
fh:
	di = bG + 1
	ky = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	dj = int32(*(*int16)(unsafe.Add(a, uint32(l0)+96)))
	if dj < 0 {
		goto fi
	}
	dk = dj >> 5
fj:
	if di < dk {
		goto fk
	}
fl:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bG
	dn = bG
aq:
	fY = dn
	fZ = fT
	goto R
fb:
	de = ku
	goto fc
fd:
	kv = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if dd&2 != 0 {
		goto fm
	}
	fU = kv
fn:
	kw = int32(*(*uint16)(unsafe.Add(a, uint32(bF<<1+fU))))
	an = kw
	goto fe
fm:
	fU = ay
	goto fn
ff:
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[44]))))
	fV = int32(uint32(kx)>>2) & 1
	goto fg
fi:
	dk = ky
	goto fj
fk:
	if uint32(di) < uint32(dk) {
		goto fo
	}
	ao = 65535
fp:
	dl = 0
	if ao < dl {
		dm = dl
		goto as
	}
	if uint32(ao) <= 255 {
		goto fq
	}
	if 27 < uint32(ao-8206) {
		dm = dl
		goto as
	}
	dm = base.B2i32(uint32(ao-8232) < 4294967272)
as:
	fX = dm
fr:
	if fX != 0 {
		bG = di
		dh = dh + 2
		goto fh
	}
	goto fl
fo:
	kz = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if dj&2 != 0 {
		goto fs
	}
	fW = kz
ft:
	kA = int32(*(*uint16)(unsafe.Add(a, uint32(fW+dh))))
	ao = kA
	goto fp
fs:
	fW = ay
	goto ft
fq:
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[44]))))
	fX = int32(uint32(kB)>>2) & 1
	goto fr
bD:
	dq = kC
	goto bE
aQ:
	f0 = kE
	goto aR
aS:
	f1 = l1 + 6
	goto aT
aU:
	a0 = kL
	goto aV
aW:
	gg = 0
	goto a3
aX:
	f4 = kM
	goto aY
aZ:
	kN = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if dt&2 != 0 {
		goto fu
	}
	f5 = kN
fv:
	kO = int32(*(*uint16)(unsafe.Add(a, uint32(f3<<1+f5))))
	du = kO
	goto a0
fu:
	f5 = k + 6
	goto fv
a1:
	kP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	f8 = base.I32_extend16_s(f7)
	if f8 < 0 {
		goto fw
	}
	f9 = f8 >> 5
fx:
	ga = 2
	dv = a0<<1 - 4
	dw = ds
fy:
	if uint32(dw+(a0-ga)) < uint32(f9) {
		goto fz
	}
	gc = 65535
fA:
	gd = dw - 1
	if gc&65535 == du {
		dv = dv - 2
		dw = gd
		goto fy
	}
	ge = 0
	kS = Fn24662(m, f6, ge-gd)
	a = m.M
	gf = base.B2i32(kS == ge)
	goto a2
fw:
	f9 = kP
	goto fx
fz:
	kQ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if f7&ga != 0 {
		goto fB
	}
	gb = kQ
fC:
	kR = int32(*(*uint16)(unsafe.Add(a, uint32(gb+dv))))
	gc = kR
	goto fA
fB:
	gb = k + 6
	goto fC
I:
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(j)+140)))
	if mz&8 != 0 {
		gq = 1
		goto fD
	}
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(j+11)+100)))
	gq = base.B2i32(mA != 0)
fD:
	if gq != 0 {
		goto fE
	}
	gr = Fn22890(m, j, 10, i+60)
	a = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	if gr != 0 {
		goto fF
	}
	gs = 12
fG:
	au = gs
fH:
	if 10 < uint32(au-13) {
		goto fI
	}
	gt = 0
fJ:
	if gt == 0 {
		goto fK
	}
	mF = Fn22890(m, j, 12, i+60)
	a = m.M
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	av = i + 60
	gU = float64(-1)
	mH = *(*int32)(unsafe.Add(a, uint32(av)))
	if 0 < mH {
		a2 = gU
		goto s
	}
	mI = *(*int32)(unsafe.Add(a, uint32(av)))
	if mI <= 0 {
		goto fL
	}
fM:
	dF = -1
at:
	f = dF
d:
	nr = *(*int32)(unsafe.Add(a, uint32(av)))
	if nr <= 0 {
		goto fN
	}
fO:
	dI = -1
au:
	g = dI
e:
	oa = *(*int32)(unsafe.Add(a, uint32(av)))
	if 0 < oa {
		a2 = gU
		goto s
	}
	gV = base.F64_mul(base.F64_convert_i32_s(g+f), float64(0.5))
	if f <= g {
		a2 = gV
		goto s
	}
	dT = base.F64_add(gV, float64(12))
	if base.F64_ge(dT, float64(24)) == 0 {
		a2 = dT
		goto s
	}
	a2 = base.F64_add(dT, float64(-24))
s:
	ob = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if 0 < ob {
		goto g
	}
	if au != 12 {
		goto fP
	}
	gy = 0
fQ:
	gW = base.F64_sub(base.F64_add(base.F64_div(base.F64_convert_i32_s(mF), float64(60)), base.F64_convert_i32_s(gy)), a2)
	if base.F64_ge(gW, float64(-6)) == 0 {
		goto av
	}
	if base.F64_lt(gW, float64(6)) == 0 {
		goto av
	}
	Fn22892(m, j, 9, 0)
	a = m.M
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	goto g
a6:
	switch b {
	case 0:
		dz = b
		goto J
	case 1:
		goto fR
	default:
	}
	gk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if base.B2i32(b == gk)&base.B2i32(gl == b) == 0 {
		goto fS
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if b != k0 {
		d = 23
		goto b
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if b != k1 {
		d = 22
		goto b
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if b != k2 {
		d = 21
		goto b
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if b != k3 {
		d = 20
		goto b
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if b != k4 {
		d = 19
		goto b
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if b != k5 {
		d = 18
		goto b
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if b != k6 {
		d = 17
		goto b
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if b != k7 {
		d = 16
		goto b
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if b != k8 {
		d = 15
		goto b
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if b != k9 {
		d = 14
		goto b
	}
	la = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if b != la {
		d = 13
		goto b
	}
	lb = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if b != lb {
		d = 12
		goto b
	}
	lc = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if b != lc {
		d = 11
		goto b
	}
	ld = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if b != ld {
		d = 10
		goto b
	}
	le = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if b != le {
		d = 9
		goto b
	}
	lf = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if b != lf {
		d = 8
		goto b
	}
	lg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if b != lg {
		d = 7
		goto b
	}
	lh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if b != lh {
		d = 6
		goto b
	}
	li = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if b != li {
		d = 5
		goto b
	}
	lj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if b != lj {
		d = 4
		goto b
	}
	lk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b != lk {
		d = 3
		goto b
	}
	ll = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ll == b {
		goto aw
	}
	d = 2
	goto b
fR:
	d = 12
	goto b
aw:
	*(*int32)(unsafe.Add(a, uint32(at))) = 1
	goto a7
fT:
	lm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b == lm {
		d = 1
		goto b
	}
	ln = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b == ln {
		d = 2
		goto b
	}
	lo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if b == lo {
		d = 3
		goto b
	}
	lp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if b == lp {
		d = 4
		goto b
	}
	lq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if b == lq {
		d = 5
		goto b
	}
	lr = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if b == lr {
		d = 6
		goto b
	}
	ls = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if b == ls {
		d = 7
		goto b
	}
	lt = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if b == lt {
		d = 8
		goto b
	}
	lu = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if b == lu {
		d = 9
		goto b
	}
	lv = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if b == lv {
		d = 10
		goto b
	}
	lw = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if b == lw {
		d = 11
		goto b
	}
	lx = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if b == lx {
		d = 12
		goto b
	}
	ly = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if b == ly {
		d = 13
		goto b
	}
	lz = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if b == lz {
		d = 14
		goto b
	}
	lA = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if b == lA {
		d = 15
		goto b
	}
	lB = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if b == lB {
		d = 16
		goto b
	}
	lC = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if b == lC {
		d = 17
		goto b
	}
	lD = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if b == lD {
		d = 18
		goto b
	}
	lE = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if b == lE {
		d = 19
		goto b
	}
	lF = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if b == lF {
		d = 20
		goto b
	}
	lG = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if b == lG {
		d = 21
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)+92))
	lH = base.B2i32(dx == b)
	if dx == b {
		goto fU
	}
	dy = 23
fV:
	if dx == b {
		d = dy
		goto b
	}
	if b == gl {
		dz = dy
		goto J
	}
	goto aw
fS:
	if b != gk {
		goto fT
	}
	d = 0
	goto b
fU:
	dy = 22
	goto fV
a8:
	switch b {
	case 0:
		dC = b
		goto K
	case 1:
		goto fW
	default:
	}
	gm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if base.B2i32(b == gm)&base.B2i32(gn == b) == 0 {
		goto fX
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b != lJ {
		e = 1
		goto c
	}
	lK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b != lK {
		e = 2
		goto c
	}
	lL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if b != lL {
		e = 3
		goto c
	}
	lM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if b != lM {
		e = 4
		goto c
	}
	lN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if b != lN {
		e = 5
		goto c
	}
	lO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if b != lO {
		e = 6
		goto c
	}
	lP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if b != lP {
		e = 7
		goto c
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if b != lQ {
		e = 8
		goto c
	}
	lR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if b != lR {
		e = 9
		goto c
	}
	lS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if b != lS {
		e = 10
		goto c
	}
	lT = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if b != lT {
		e = 11
		goto c
	}
	lU = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if b != lU {
		e = 12
		goto c
	}
	lV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if b != lV {
		e = 13
		goto c
	}
	lW = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if b != lW {
		e = 14
		goto c
	}
	lX = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if b != lX {
		e = 15
		goto c
	}
	lY = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if b != lY {
		e = 16
		goto c
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if b != lZ {
		e = 17
		goto c
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if b != l4 {
		e = 18
		goto c
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if b != l5 {
		e = 19
		goto c
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if b != l6 {
		e = 20
		goto c
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if b != l7 {
		e = 21
		goto c
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if l8 == b {
		goto ax
	}
	e = 22
	goto c
fW:
	e = 12
	goto c
ax:
	*(*int32)(unsafe.Add(a, uint32(at))) = 1
	goto a9
fY:
	l9 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if b == l9 {
		e = 23
		goto c
	}
	ma = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if b == ma {
		e = 22
		goto c
	}
	mb = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if b == mb {
		e = 21
		goto c
	}
	mc = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if b == mc {
		e = 20
		goto c
	}
	md = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if b == md {
		e = 19
		goto c
	}
	me = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if b == me {
		e = 18
		goto c
	}
	mf = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if b == mf {
		e = 17
		goto c
	}
	mg = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if b == mg {
		e = 16
		goto c
	}
	mh = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if b == mh {
		e = 15
		goto c
	}
	mi = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if b == mi {
		e = 14
		goto c
	}
	mj = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if b == mj {
		e = 13
		goto c
	}
	mk = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if b == mk {
		e = 12
		goto c
	}
	ml = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if b == ml {
		e = 11
		goto c
	}
	mm = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if b == mm {
		e = 10
		goto c
	}
	mn = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if b == mn {
		e = 9
		goto c
	}
	mo = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if b == mo {
		e = 8
		goto c
	}
	mp = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if b == mp {
		e = 7
		goto c
	}
	mq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if b == mq {
		e = 6
		goto c
	}
	mr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if b == mr {
		e = 5
		goto c
	}
	ms = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if b == ms {
		e = 4
		goto c
	}
	mt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b == mt {
		e = 3
		goto c
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mu = base.B2i32(dA == b)
	if dA == b {
		goto fZ
	}
	dB = 1
f0:
	if dA == b {
		e = dB
		goto c
	}
	if b == gm {
		dC = dB
		goto K
	}
	goto ax
fX:
	if b != gn {
		goto fY
	}
	e = 24
	goto c
fZ:
	dB = 2
	goto f0
ba:
	gp = 30
	goto bb
fE:
	mB = Fn22890(m, j, 11, i+60)
	a = m.M
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	au = mB
	goto fH
fF:
	gs = gr
	goto fG
fI:
	gt = au
	goto fJ
fK:
	Fn22892(m, j, 11, au)
	a = m.M
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	goto g
fL:
	switch b {
	case 0:
		dF = b
		goto at
	case 1:
		goto f1
	default:
	}
	gu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if base.B2i32(b == gu)&base.B2i32(gv == b) == 0 {
		goto f2
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if b != mJ {
		f = 23
		goto d
	}
	mK = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if b != mK {
		f = 22
		goto d
	}
	mL = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if b != mL {
		f = 21
		goto d
	}
	mM = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if b != mM {
		f = 20
		goto d
	}
	mN = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if b != mN {
		f = 19
		goto d
	}
	mO = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if b != mO {
		f = 18
		goto d
	}
	mP = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if b != mP {
		f = 17
		goto d
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if b != mQ {
		f = 16
		goto d
	}
	mR = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if b != mR {
		f = 15
		goto d
	}
	mS = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if b != mS {
		f = 14
		goto d
	}
	mT = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if b != mT {
		f = 13
		goto d
	}
	mU = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if b != mU {
		f = 12
		goto d
	}
	mV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if b != mV {
		f = 11
		goto d
	}
	mW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if b != mW {
		f = 10
		goto d
	}
	mX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if b != mX {
		f = 9
		goto d
	}
	mY = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if b != mY {
		f = 8
		goto d
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if b != mZ {
		f = 7
		goto d
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if b != m0 {
		f = 6
		goto d
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if b != m1 {
		f = 5
		goto d
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if b != m2 {
		f = 4
		goto d
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b != m3 {
		f = 3
		goto d
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if m4 == b {
		goto ay
	}
	f = 2
	goto d
f1:
	f = 12
	goto d
ay:
	*(*int32)(unsafe.Add(a, uint32(av))) = 1
	goto fM
f3:
	m5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b == m5 {
		f = 1
		goto d
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b == m6 {
		f = 2
		goto d
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if b == m7 {
		f = 3
		goto d
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if b == m8 {
		f = 4
		goto d
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if b == m9 {
		f = 5
		goto d
	}
	na = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if b == na {
		f = 6
		goto d
	}
	nb = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if b == nb {
		f = 7
		goto d
	}
	nc = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if b == nc {
		f = 8
		goto d
	}
	nd = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if b == nd {
		f = 9
		goto d
	}
	ne = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if b == ne {
		f = 10
		goto d
	}
	nf = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if b == nf {
		f = 11
		goto d
	}
	ng = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if b == ng {
		f = 12
		goto d
	}
	nh = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if b == nh {
		f = 13
		goto d
	}
	ni = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if b == ni {
		f = 14
		goto d
	}
	nj = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if b == nj {
		f = 15
		goto d
	}
	nk = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if b == nk {
		f = 16
		goto d
	}
	nl = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if b == nl {
		f = 17
		goto d
	}
	nm = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if b == nm {
		f = 18
		goto d
	}
	nn = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if b == nn {
		f = 19
		goto d
	}
	no = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if b == no {
		f = 20
		goto d
	}
	np = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if b == np {
		f = 21
		goto d
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)+92))
	nq = base.B2i32(dD == b)
	if dD == b {
		goto f4
	}
	dE = 23
f5:
	if dD == b {
		f = dE
		goto d
	}
	if b == gv {
		dF = dE
		goto at
	}
	goto ay
f2:
	if b != gu {
		goto f3
	}
	f = 0
	goto d
f4:
	dE = 22
	goto f5
fN:
	switch b {
	case 0:
		dI = b
		goto au
	case 1:
		goto f6
	default:
	}
	gw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if base.B2i32(b == gw)&base.B2i32(gx == b) == 0 {
		goto f7
	}
	ns = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b != ns {
		g = 1
		goto e
	}
	nt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b != nt {
		g = 2
		goto e
	}
	nu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if b != nu {
		g = 3
		goto e
	}
	nv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if b != nv {
		g = 4
		goto e
	}
	nw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if b != nw {
		g = 5
		goto e
	}
	nx = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if b != nx {
		g = 6
		goto e
	}
	ny = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if b != ny {
		g = 7
		goto e
	}
	nz = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if b != nz {
		g = 8
		goto e
	}
	nA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if b != nA {
		g = 9
		goto e
	}
	nB = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if b != nB {
		g = 10
		goto e
	}
	nC = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if b != nC {
		g = 11
		goto e
	}
	nD = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if b != nD {
		g = 12
		goto e
	}
	nE = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if b != nE {
		g = 13
		goto e
	}
	nF = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if b != nF {
		g = 14
		goto e
	}
	nG = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if b != nG {
		g = 15
		goto e
	}
	nH = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if b != nH {
		g = 16
		goto e
	}
	nI = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if b != nI {
		g = 17
		goto e
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if b != nJ {
		g = 18
		goto e
	}
	nK = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if b != nK {
		g = 19
		goto e
	}
	nL = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if b != nL {
		g = 20
		goto e
	}
	nM = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if b != nM {
		g = 21
		goto e
	}
	nN = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if nN == b {
		goto az
	}
	g = 22
	goto e
f6:
	g = 12
	goto e
az:
	*(*int32)(unsafe.Add(a, uint32(av))) = 1
	goto fO
f8:
	nO = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if b == nO {
		g = 23
		goto e
	}
	nP = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if b == nP {
		g = 22
		goto e
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if b == nQ {
		g = 21
		goto e
	}
	nR = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if b == nR {
		g = 20
		goto e
	}
	nS = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if b == nS {
		g = 19
		goto e
	}
	nT = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if b == nT {
		g = 18
		goto e
	}
	nU = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if b == nU {
		g = 17
		goto e
	}
	nV = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if b == nV {
		g = 16
		goto e
	}
	nW = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if b == nW {
		g = 15
		goto e
	}
	nX = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if b == nX {
		g = 14
		goto e
	}
	nY = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if b == nY {
		g = 13
		goto e
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if b == nZ {
		g = 12
		goto e
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if b == n0 {
		g = 11
		goto e
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if b == n1 {
		g = 10
		goto e
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if b == n2 {
		g = 9
		goto e
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if b == n3 {
		g = 8
		goto e
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if b == n4 {
		g = 7
		goto e
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if b == n5 {
		g = 6
		goto e
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if b == n6 {
		g = 5
		goto e
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if b == n7 {
		g = 4
		goto e
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b == n8 {
		g = 3
		goto e
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n9 = base.B2i32(dG == b)
	if dG == b {
		goto f9
	}
	dH = 1
ga:
	if dG == b {
		g = dH
		goto e
	}
	if b == gw {
		dI = dH
		goto au
	}
	goto az
f7:
	if b != gx {
		goto f8
	}
	g = 24
	goto e
f9:
	dH = 2
	goto ga
av:
	Fn22892(m, j, 9, 1)
	a = m.M
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	goto g
fP:
	gy = au
	goto fQ
bc:
	oe = *(*int32)(unsafe.Add(a, uint32(j)))
	of = *(*int32)(unsafe.Add(a, uint32(oe)+12))
	bH = m.T0[of].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	if bH == 0 {
		goto gb
	}
	pu = Fn22885(m, bH, i+60)
	a = m.M
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+352)))
	if oi == 0 {
		goto aA
	}
	pv = *(*float64)(unsafe.Add(a, uint32(l0)+328))
	if base.F64_lt(pu, pv) == 0 {
		goto aA
	}
	oj = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	Fn22892(m, j, 1, oj+100)
	a = m.M
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
aA:
	ol = *(*int32)(unsafe.Add(a, uint32(bH)))
	om = *(*int32)(unsafe.Add(a, uint32(ol)+4))
	m.T0[om].(func(*base.Module, int32))(m, bH)
	a = m.M
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	oo = *(*int32)(unsafe.Add(a, uint32(i)+40))
	gB = oo
	goto bd
gb:
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = 7
	t = j
	P = af
	x = i
	G = ap
	H = aq
	Q = ar
	R = as
	goto f
be:
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = 7
	t = j
	P = af
	x = i
	G = ap
	H = aq
	Q = ar
	R = as
	goto f
bg:
	oD = *(*int32)(unsafe.Add(a, uint32(w)))
	gD = *(*int32)(unsafe.Add(a, uint32(oD)+80))
	oE = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if oE == 1 {
		goto gc
	}
	m.T0[gD].(func(*base.Module, int32, float64, int32, int32, int32, int32, int32))(m, w, bL, 7, 15, i+36, i+32, i+60)
	a = m.M
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	goto L
gc:
	m.T0[gD].(func(*base.Module, int32, float64, int32, int32, int32, int32, int32))(m, w, bL, 5, 13, i+36, i+32, i+60)
	a = m.M
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	goto L
bh:
	oL = *(*int32)(unsafe.Add(a, uint32(i)+36))
	F = i + 8
	ha = 0
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = ha
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = ha
	*(*int32)(unsafe.Add(a, uint32(F))) = 23943252
	ax = base.F64_add(bL, base.F64_convert_i32_s(oL))
	gX = base.F64_add(ax, float64(9.4608e+11))
	if base.F64_lt(ax, gX) == 0 {
		goto aB
	}
	gY = ax
gd:
	oM = *(*int32)(unsafe.Add(a, uint32(w)))
	oN = *(*int32)(unsafe.Add(a, uint32(oM)+56))
	oO = m.T0[oN].(func(*base.Module, int32, float64, int32, int32) int32)(m, w, gY, 0, F)
	a = m.M
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
	if oO == 0 {
		goto aB
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(F)+20))
	gF = *(*int32)(unsafe.Add(a, uint32(oQ)+72))
	if gF != 0 {
		dJ = gF
		goto aC
	}
	gZ = *(*float64)(unsafe.Add(a, uint32(F)+8))
	if base.F64_lt(gZ, gX) != 0 {
		gY = gZ
		goto gd
	}
aB:
	g0 = base.F64_add(ax, float64(-9.4608e+11))
	if base.F64_gt(ax, g0) == 0 {
		goto aD
	}
	g1 = ax
ge:
	oR = *(*int32)(unsafe.Add(a, uint32(w)))
	oS = *(*int32)(unsafe.Add(a, uint32(oR)+60))
	oT = m.T0[oS].(func(*base.Module, int32, float64, int32, int32) int32)(m, w, g1, 1, F)
	a = m.M
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	if oT == 0 {
		goto aD
	}
	oV = *(*int32)(unsafe.Add(a, uint32(F)+16))
	gG = *(*int32)(unsafe.Add(a, uint32(oV)+72))
	if gG != 0 {
		dJ = gG
		goto aC
	}
	pw = *(*float64)(unsafe.Add(a, uint32(F)+8))
	g2 = base.F64_add(pw, float64(-1))
	if base.F64_gt(g2, g0) != 0 {
		g1 = g2
		goto ge
	}
aD:
	oW = *(*int32)(unsafe.Add(a, uint32(w)))
	oX = *(*int32)(unsafe.Add(a, uint32(oW)+52))
	oY = m.T0[oX].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	dJ = oY
aC:
	o0 = Fn24982(m, F)
	a = m.M
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	dK = dJ
	goto bi
bj:
	gH = dK
	goto bk
gf:
	*(*int32)(unsafe.Add(a, uint32(bI))) = 1
	goto h
bl:
	g3 = float64(1.838821689216e+17)
	if base.F64_gt(bM, g3) != 0 {
		goto gg
	}
	g4 = float64(-1.84303902528e+17)
	if base.F64_lt(bM, g4) != 0 {
		goto gh
	}
	ph = Fn25785(m, bM)
	a = m.M
	if ph != 0 {
		goto gf
	}
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(t)+140)))
	dU = bM
	dM = pi
aE:
	*(*float64)(unsafe.Add(a, uint32(t)+128)) = dU
	pj = dM&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(t)+140)) = uint8(pj)
	base.MemoryFill(m, t+4, int32(0), int32(120))
	pk = 2
	*(*uint8)(unsafe.Add(a, uint32(t)+124)) = uint8(pk)
	goto h
gg:
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(t)+140)))
	if gI&16 != 0 {
		dU = g3
		dM = gI
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = 1
	goto h
gh:
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+140)))
	if gJ&16 != 0 {
		dU = g4
		dM = gJ
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = 1
	goto h
bm:
	pl = *(*int32)(unsafe.Add(a, uint32(H)))
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+4))
	m.T0[pm].(func(*base.Module, int32))(m, H)
	a = m.M
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	goto N
	goto N
}
func Fn26677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var z, hy, b, hz, bK, bL, dK, dL, hA, hB, hC, hD, hE, dM, hF, dN int32
	var dO, dP, n, dQ, dR, am, aU, aV, bM, aW, aX, X, E, dS, O, hG int32
	var hH, hI, bN, hJ, hK, hL, hM, an, hN, hO, hP, hQ, hR, aY, hS, hT int32
	var bO, hU, hV, hW, hX, dT, ao, ap, aq, ar, hY, hZ, h0, bP, h1, h2 int32
	var h3, h4, bQ, h5, h6, h7, h8, dU, h9, ia, bR, ib, ic, id, ie, ig int32
	var ih, ii, bS, aZ, ij, bT, ik, il, im, in, dV, as, at, au, av, P int32
	var aw, q, k, A, v, t, Y, g, B, Z, d, F, io, ip, dW, iq int32
	var ir, is, r, it, s, iu, h, ax, iv, iw, aa, ix, iy, iz, dX, bU int32
	var iA, dY, dZ, iB, a0, iC, bV, a1, iD, d0, iE, d1, d2, d3, bW, iF int32
	var d4, bX, d5, iG, d6, bY, iH, i, iI, iJ, ab, d7, d8, iK, d9, ea int32
	var iL, iM, iN, eb, iO, ec, ed, iP, iQ, iR, iS, iT, f, ee, iU, e int32
	var iV, iW, bZ, ac, G, b0, iX, ay, iY, ef, b1, iZ, eg, eh, ei, b2 int32
	var i0, a2, ej, i1, ek, i2, Q, i3, b3, ad, i4, el, i5, em, az, b4 int32
	var en, eo, aA, b5, a3, i6, b6, i7, a4, ep, eq, b7, er, es, et, eu int32
	var ev, ew, ex, ey, ez, eA, eB, i8, b8, eC, b9, i9, a5, eD, ja, eE int32
	var jb, aB, jc, ca, ae, cb, jd, eF, je, eG, eH, aC, cc, jf, eI, cd int32
	var jg, eJ, a6, eK, eL, ce, eM, jh, cf, eN, eO, eP, cg, eQ, a7, ji int32
	var eR, eS, a8, eT, ch, eU, eV, af, ci, eW, eX, cj, jj, eY, ck, eZ int32
	var e0, aD, e1, cl, jk, e2, cm, jl, e3, a9, e4, e5, cn, e6, jm, co int32
	var e7, e8, e9, cp, fa, ba, jn, fb, fc, bb, bc, fd, fe, jo, ff, fg int32
	var jp, jq, jr, js, jt, ju, jv, fh, jw, jx, jy, fi, fj, jz, bd, ag int32
	var jA, c, jB, jC, jD, fk, cq, jE, cr, jF, fl, be, aE, fm, jG, fn int32
	var bf, jH, cs, fo, ct, jI, cu, jJ, fp, bg, aF, fq, jK, fr, bh, jL int32
	var cv, bi, fs, jM, jN, jO, jP, jQ, ft, jR, fu, fv, H, jS, ah, jT int32
	var fw, jU, fx, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, fy int32
	var I, fz, fA, aG, cw, fB, j7, cx, fC, fD, fE, bj, cy, j8, fF, fG int32
	var fH, j9, fI, ka, fJ, kb, kc, kd, ke, kf, kg, kh, ki, fK, J, fL int32
	var fM, aH, cz, fN, kj, cA, fO, fP, fQ, bk, cB, kk, fR, fS, fT, kl int32
	var fU, km, fV, cC, kn, x, ai, ko, kp, cD, fW, kq, fX, kr, ks, cE int32
	var fY, kt, fZ, ku, kv, cF, f0, kw, f1, kx, ky, kz, C, f2, kA, kB int32
	var kC, kD, f3, kE, f4, kF, f5, kG, f6, f7, kH, f8, kI, f9, kJ, kK int32
	var ga, kL, kM, cG, cH, cI, bl, cJ, cK, kN, aI, bm, cL, cM, cN, kO int32
	var aJ, gb, gc, gd, ge, kP, kQ, kR, cO, cP, cQ, bn, cR, cS, kS, aK int32
	var bo, cT, cU, cV, kT, aL, gf, gg, gh, gi, kU, kV, kW, cW, cX, cY int32
	var bp, cZ, c0, kX, aM, bq, c1, c2, c3, kY, aN, gj, gk, gl, gm, kZ int32
	var k0, k1, k2, k3, R, S, k4, k5, k6, k7, k8, k9, la, lb, lc, ld int32
	var le, lf, lg, lh, li, lj, lk, ll, lm, br, c4, ln, gn, lo, gp, gq int32
	var c5, lp, gr, gs, lq, gt, c6, lr, ls, lt, lu, lv, lw, lx, ly, lz int32
	var lA, lB, K, u, y, c7, lC, lD, lE, lF, bs, bt, lG, gu, lH, lI int32
	var lJ, lK, gv, lL, gw, gx, gy, gz, lM, lN, lO, lP, lQ, lR, lS, lT int32
	var gA, lU, gB, gC, gD, lV, lW, lX, gE, lY, lZ, l8, l9, ma, mb, mc int32
	var md, gF, me, mf, mg, mh, mi, mj, gG, mk, ml, gH, aO, bu, mm, mn int32
	var mo, gI, mp, gJ, gK, gL, bv, mq, mr, c8, ms, mt, mu, mv, aj, mw int32
	var mx, my, c9, mz, mA, mB, mC, mD, mE, bw, mF, mG, da, db, dc, gM int32
	var o, p, dd, mH, mI, mJ, mK, mL, mM, mN, mO, gN, mP, mQ, mR, mS int32
	var mT, mU, gO, mV, mW, mX, mY, mZ, de, m0, m1, m2, m3, bx, by, m4 int32
	var m5, gP, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, gQ, ng, nh, T int32
	var ni, gR, gS, ak, nj, df, dg, nk, dh, gT, D, gU, gV, gW, U, di int32
	var nl, gX, gY, nm, gZ, g0, nn, no, np, g1, g2, aP, L, N, aQ, V int32
	var w, nq, nr, ns, g3, nt, g4, g5, g6, W, g7, nu, nv, dj, nw, nx int32
	var ny, nz, aR, nA, nB, nC, dk, nD, nE, nF, nG, g8, nH, nI, bz, nJ int32
	var g9, nK, bA, bB, bC, bD, dl, dm, dn, do, dp, dq, dr, ds, dt, du int32
	var dv, aS, ha, hb, bE, hc, nL, al, nM, nN, nO, hd, dw, nP, he, hf int32
	var nQ, bF, nR, dx, bG, nS, hg, nT, hh, hi, hj, dy, nU, hk, dz, hl int32
	var nV, hm, dA, hn, ho, nW, nX, hp, nY, nZ, n0, n1, n2, hq, n3, hr int32
	var hs, n4, n5, n6, n7, n8, n9, dB, dC, dD, dE, dF, dG, bH, dH, ht int32
	var oa, ob, oc, hu, od, hv, hw, hx, bI, bJ, j, l, oe, of, og, oh int32
	var oi, oj, ok, dI int32
	var dJ, ol, om int64
	var aT, on float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hA, hZ, h9, io, ir, iM, iS, ju, jM, jO, ke, kg, kP, kU, k4, li
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lk, lr, lt, lw, lD, lP, lV, lY, l9, mc, me, mk, mP, mS, mV, mY
	_, _, _, _, _, _, _, _, _, _ = m4, m8, nb, ng, no, nY, n4, n6, oh, oj
	z = 0
	hy = m.G0
	b = hy - 176
	m.G0 = b
	hz = *(*int32)(unsafe.Add(a, uint32(l7)))
	if z < hz {
		dI = b
		goto z
	}
	if 101 <= l6 {
		goto ay
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(l5)))
	dK = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+116)) = uint16(dK)
	dL = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dL
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(dK)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dL
	hA = Fn26631(m, l0)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	hC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if hC != 0 {
		goto az
	}
	hD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(l1)))
	hF = *(*int32)(unsafe.Add(a, uint32(dM)+8))
	dN = int32(*(*int16)(unsafe.Add(a, uint32(dM)+4)))
	if dN < 0 {
		goto aA
	}
	dO = dN >> 5
aB:
	dP = base.B2i32(hE == dO)
aC:
	if dP != 0 {
		bI = b
		bJ = z
		goto m
	}
	if l4&1 != 0 {
		goto aD
	}
	n = 3
aE:
	dQ = 1
	dR = 0
	am = dR
	aU = dR
	aV = z
	bM = z
	aW = z
	aX = z
	X = z
	E = z
	dS = dQ
	O = z
aF:
	hG = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(hG)
	hH = Fn26678(m, l1, n)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	if hH != 0 {
		goto aG
	}
	bN = b + 36
	hJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(bN))) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+4))
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = hM
	an = Fn26654(m, l1, n, b+35, l7)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	hO = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < hO {
		j = b
		l = E
		goto c
	}
	if an == 91 {
		goto aH
	}
aI:
	if l2 == 0 {
		dV = aW
		goto A
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+12))
	aY = m.T0[hR].(func(*base.Module, int32, int32) int32)(m, l2, an)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	if aY == 0 {
		dV = aY
		goto A
	}
	hT = *(*int32)(unsafe.Add(a, uint32(aY)))
	if hT != 24309032 {
		aS = E
		goto n
	}
	ao = an
	ap = aY
	aq = X
	ar = 3
B:
	if aV != 1 {
		goto aJ
	}
	if am&65535 == 0 {
		goto aK
	}
	aS = E
n:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65538
	j = b
	l = aS
c:
	if l != 0 {
		goto aL
	}
C:
	oh = Fn26714(m, j+48)
	a = m.M
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	oj = Fn26714(m, j+112)
	a = m.M
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	dI = j
z:
	m.G0 = dI + 176
	return
ay:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
	dI = b
	goto z
a:
	return
m:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65538
	j = bI
	l = bJ
	goto c
az:
	dP = 0
	goto aC
aA:
	dO = hF
	goto aB
aD:
	n = 7
	goto aE
aM:
	bI = b
	bJ = bH
	goto m
s:
	ht = 0
	oa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if oa != 0 {
		goto aN
	}
	ob = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	oc = *(*int32)(unsafe.Add(a, uint32(ob)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(l1)))
	od = *(*int32)(unsafe.Add(a, uint32(hu)+8))
	hv = int32(*(*int16)(unsafe.Add(a, uint32(hu)+4)))
	if hv < 0 {
		goto aO
	}
	hw = hv >> 5
aP:
	hx = base.B2i32(oc == hw)
aQ:
	if hx == 0 {
		am = dB
		aU = dC
		aV = dD
		bM = dE
		aW = dF
		aX = dG
		X = 1
		E = bH
		dS = ht
		O = dH
		goto aF
	}
	goto aM
D:
	if n&4 == 0 {
		goto E
	}
	nL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = nL
o:
	if al != 0 {
		goto aR
	}
	nO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(nO)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(l1)))
	nP = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	he = int32(*(*int16)(unsafe.Add(a, uint32(dw)+4)))
	if he < 0 {
		goto aS
	}
	hf = he >> 5
aT:
	if hf <= hd {
		bF = -1
		goto F
	}
	nQ = Fn26731(m, dw, hd)
	a = m.M
	bF = nQ
F:
	nR = Fn25773(m, bF)
	a = m.M
	if nR == 0 {
		goto E
	}
	if uint32(bF) < 65536 {
		goto aU
	}
	dx = 2
aV:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bG != 0 {
		goto aW
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nU = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	hk = nU + dx
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = hk
	dz = 0
	hl = *(*int32)(unsafe.Add(a, uint32(l1)))
	nV = *(*int32)(unsafe.Add(a, uint32(hl)+8))
	hm = int32(*(*int16)(unsafe.Add(a, uint32(hl)+4)))
	if hm < dz {
		goto aX
	}
	dA = hm >> 5
aY:
	if hk <= dA {
		al = dz
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = dA
	al = dz
	goto o
G:
	bE = hb
	hc = base.B2i32(ha == 0)
	goto D
h:
	q = am
	k = as
	A = aV
	v = bM
	t = at
	Y = aw
	g = aU
	B = au
	Z = av
	d = E
	F = dS
i:
	switch Y {
	case 0:
		goto aZ
	case 1:
		goto a0
	case 2:
		goto a1
	case 3:
		goto a2
	default:
	}
	by = 1
	switch A - by {
	case 0:
		goto a3
	case 1:
		goto a4
	default:
		dB = q
		dC = k
		dD = by
		dE = v
		dF = t
		dG = B
		bH = d
		dH = P
		goto s
	}
a5:
	as = 45
	at = aW
	au = aX
	av = X
	P = aZ
	aw = 4
	goto h
A:
	as = an
	at = dV
	au = aX
	av = X
	P = O
	aw = 3
	goto h
a6:
	as = ao
	at = ap
	au = ar
	av = aq
	P = O
	aw = 2
	goto h
a7:
	as = ao
	at = ap
	au = ar
	av = aq
	P = O
	aw = 1
	goto h
aK:
	as = ao
	at = ap
	au = ar
	av = aq
	P = O
	aw = 0
	goto h
a8:
	bT = b + 36
	ik = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	im = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	*(*int32)(unsafe.Add(a, uint32(il)+4)) = im
	in = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = in
	dB = am
	dC = aU
	dD = aV
	dE = bM
	dF = aW
	dG = aX
	bH = E
	dH = aZ
	goto s
aJ:
	switch am&65535 - 38 {
	case 0, 7:
		goto a7
	default:
		goto a6
	}
a9:
	hY = 91
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(hY)
	hZ = Fn26695(m, b+112, b+24, 0, 1)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	bP = b + 36
	h1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(bP))) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(bP)+8)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+4))
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = h4
	bQ = Fn26654(m, l1, n, b+35, l7)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < h6 {
		j = b
		l = E
		goto c
	}
	if bQ != 94 {
		bS = bQ
		aZ = O
		goto H
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	if h7 != 0 {
		bS = bQ
		aZ = O
		goto H
	}
	h8 = 94
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(h8)
	dU = 1
	h9 = Fn26695(m, b+112, b+24, 0, dU)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	bR = b + 36
	ib = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(bR))) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(id)+4))
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = ie
	ig = Fn26654(m, l1, n, b+35, l7)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	ii = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < ii {
		j = b
		l = E
		goto c
	}
	bS = ig
	aZ = dU
H:
	if bS != 45 {
		goto a8
	}
	ij = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(ij)
	goto a5
aG:
	ao = aU
	ap = 0
	aq = X
	ar = 2
	goto B
ba:
	if X == 0 {
		goto a9
	}
	bO = b + 36
	hU = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	*(*int32)(unsafe.Add(a, uint32(hV)+4)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = hX
	dT = 1
	ao = an
	ap = 0
	aq = dT
	ar = dT
	goto B
aH:
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	if hP == 0 {
		goto ba
	}
	goto aI
t:
	q = dm
	k = dn
	A = do
	v = dp
	t = dq
	Y = 2
	g = dr
	B = ds
	Z = dt
	d = du
	F = dv
	goto i
j:
	if aQ&1 != 0 {
		ha = N
		hb = w
		goto G
	}
	nq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if nq != 0 {
		goto bb
	}
	nr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	nt = *(*int32)(unsafe.Add(a, uint32(g3)+8))
	g4 = int32(*(*int16)(unsafe.Add(a, uint32(g3)+4)))
	if g4 < 0 {
		goto bc
	}
	g5 = g4 >> 5
bd:
	g6 = base.B2i32(ns == g5)
be:
	if g6 != 0 {
		bI = b
		bJ = w
		goto m
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(W)
	g7 = 2
	nu = Fn26678(m, l1, n)
	a = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	if nu != 0 {
		bA = aP
		bB = W
		bC = g7
		bD = F
		goto I
	}
	dj = b + 36
	nw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(dj))) = nw
	nx = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(dj)+8)) = nx
	ny = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+4))
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = nz
	aR = Fn26654(m, l1, n, b+35, l7)
	a = m.M
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	nB = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < nB {
		j = b
		l = w
		goto c
	}
	if aR != 91 {
		goto J
	}
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	if nC != 0 {
		goto J
	}
	dk = b + 36
	nD = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = nD
	nE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nF = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	*(*int32)(unsafe.Add(a, uint32(nE)+4)) = nF
	nG = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = nG
	bA = aR
	bB = W
	bC = 1
	bD = F
I:
	dl = 1
	if L != dl {
		dm = W
		dn = bA
		do = L
		dp = N
		dq = bB
		dr = V
		ds = bC
		dt = dl
		du = w
		dv = bD
		goto t
	}
	q = W
	k = bA
	A = L
	v = N
	t = bB
	Y = 0
	g = V
	B = bC
	Z = dl
	d = w
	F = bD
	goto i
K:
	aP = g1
	L = 0
	N = v
	aQ = g2
	V = g
	w = d
	goto j
bf:
	Fn26633(m, l0, b+48)
	a = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	nf = 123
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(nf)
	gQ = 0
	ng = Fn26695(m, b+112, b+24, gQ, 1)
	a = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	T = b + 48
	ni = *(*int32)(unsafe.Add(a, uint32(T)+8))
	gR = int32(*(*int16)(unsafe.Add(a, uint32(T)+4)))
	if gR < 0 {
		goto bg
	}
	gS = gR >> 5
bh:
	if 0 < gS {
		goto bi
	}
bj:
	nn = 125
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(nn)
	no = Fn26695(m, b+112, b+24, 0, 1)
	a = m.M
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	g1 = u
	g2 = gQ
	goto K
p:
	q = K
	k = bx
	A = y
	t = c7
	Y = 4
	goto i
bk:
	dd = b + 36
	mH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(dd))) = mH
	mI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(dd)+8)) = mI
	mJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+4))
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = mK
	mL = Fn26654(m, l1, n, b+35, l7)
	a = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	mN = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < mN {
		j = b
		l = d
		goto c
	}
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	gN = base.B2i32(mO == 0) & base.B2i32(mL == 93)
	if l2|gN != 0 {
		goto bl
	}
	de = b + 36
	m0 = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = m0
	m1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m2 = *(*int32)(unsafe.Add(a, uint32(de)+4))
	*(*int32)(unsafe.Add(a, uint32(m1)+4)) = m2
	m3 = *(*int32)(unsafe.Add(a, uint32(de)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = m3
	bx = 36
	goto p
d:
	*(*int32)(unsafe.Add(a, uint32(l7))) = o
	j = b
	l = p
	goto c
bm:
	K = q
	u = k
	y = A
	c7 = t
L:
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	if lC != 0 {
		bx = u
		goto p
	}
	switch u - 36 {
	case 0:
		goto bk
	case 1, 3, 4, 5, 6, 7, 8:
		bx = u
		goto p
	case 2:
		goto bn
	case 9:
		goto bo
	default:
	}
	switch u - 93 {
	case 0:
		goto bp
	case 1:
		o = s
		p = d
		goto d
	default:
	}
	if u != 123 {
		bx = u
		goto p
	}
	if K&65535 != 0 {
		o = s
		p = d
		goto d
	}
	if y == 1 {
		goto bq
	}
br:
	bs = b + 48
	bt = int32(*(*int16)(unsafe.Add(a, uint32(bs)+4)))
	if bt&1 == 0 {
		goto bs
	}
	Fn26746(m, bs)
	a = m.M
bt:
	lI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if lI != 0 {
		goto bu
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(l1)))
	lL = *(*int32)(unsafe.Add(a, uint32(gv)+8))
	gw = int32(*(*int16)(unsafe.Add(a, uint32(gv)+4)))
	if gw < 0 {
		goto bv
	}
	gx = gw >> 5
bw:
	gy = base.B2i32(lK == gx)
bx:
	if gy != 0 {
		o = s
		p = d
		goto d
	}
by:
	gz = Fn26654(m, l1, n, b+35, l7)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	lN = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < lN {
		j = b
		l = d
		goto c
	}
	if gz == 125 {
		goto bz
	}
bA:
	lP = Fn26725(m, b+48, gz)
	a = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	lR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if lR != 0 {
		goto bB
	}
	lS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(l1)))
	lU = *(*int32)(unsafe.Add(a, uint32(gA)+8))
	gB = int32(*(*int16)(unsafe.Add(a, uint32(gA)+4)))
	if gB < 0 {
		goto bC
	}
	gC = gB >> 5
bD:
	gD = base.B2i32(lT == gC)
bE:
	if gD == 0 {
		goto by
	}
	o = s
	p = d
	goto d
u:
	switch B - 2 {
	case 0:
		goto bF
	case 1:
		goto bG
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bL
	ol = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ol
	Fn26677(m, h, l1, l2, b+112, l4, b+8, l6+dQ, l7)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
M:
	if Z == 0 {
		goto bH
	}
	switch q&65535 - 38 {
	case 0:
		goto bI
	case 1, 2, 3, 4, 5, 6:
		goto bJ
	case 7:
		goto bK
	default:
	}
	Fn26627(m, l0, h)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
N:
	aP = k
	L = 2
	N = 1
	aQ = 0
	V = g
	w = ax
	goto j
bL:
	dJ = 0
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = dJ
	iu = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+20)) = uint8(iu)
	*(*int64)(unsafe.Add(a, uint32(r)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = dJ
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = dJ
	*(*int64)(unsafe.Add(a, uint32(r)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = r + 52
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(r))) = 24309032
	h = r
	ax = r
	goto u
a2:
	s = 65538
	if F != 0 {
		o = s
		p = d
		goto d
	}
	goto bm
a1:
	if t != 0 {
		h = t
		ax = d
		goto u
	}
	if d != 0 {
		h = d
		ax = d
		goto u
	}
	r = Fn25472(m, 152)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	if r != 0 {
		goto bL
	}
	o = 7
	p = 0
	goto d
a0:
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(q)
	ir = Fn26695(m, b+112, b+24, 0, 1)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	dm = q
	dn = k
	do = A
	dp = v
	dq = t
	dr = g
	ds = B
	dt = Z
	du = d
	dv = F
	goto t
aZ:
	io = Fn26597(m, l0, g, g)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	dW = 0
	Fn26643(m, b+112, g, dW)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	dm = dW
	dn = k
	do = A
	dp = v
	dq = t
	dr = g
	ds = B
	dt = Z
	du = d
	dv = F
	goto t
bG:
	lw = Fn26644(m, h, b+112, 0)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	goto M
bF:
	if n&4 == 0 {
		goto O
	}
	iw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = iw
q:
	if aa != 0 {
		goto bM
	}
	iz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(iz)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	iA = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	dY = int32(*(*int16)(unsafe.Add(a, uint32(bU)+4)))
	if dY < 0 {
		goto bN
	}
	dZ = dY >> 5
bO:
	if dZ <= dX {
		a0 = -1
		goto P
	}
	iB = Fn26731(m, bU, dX)
	a = m.M
	a0 = iB
P:
	iC = Fn25773(m, a0)
	a = m.M
	if iC == 0 {
		goto O
	}
	if uint32(a0) < 65536 {
		goto bP
	}
	bV = 2
bQ:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if a1 != 0 {
		goto bR
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	d4 = iF + bV
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = d4
	bX = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	iG = *(*int32)(unsafe.Add(a, uint32(d5)+8))
	d6 = int32(*(*int16)(unsafe.Add(a, uint32(d5)+4)))
	if d6 < bX {
		goto bS
	}
	bY = d6 >> 5
bT:
	if d4 <= bY {
		aa = bX
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = bY
	aa = bX
	goto q
bU:
	iH = m.G0
	i = iH - 80
	m.G0 = i
	iI = *(*int32)(unsafe.Add(a, uint32(l7)))
	if iI <= 0 {
		goto bV
	}
bW:
	m.G0 = i + 80
	lv = *(*int32)(unsafe.Add(a, uint32(l7)))
	if lv <= 0 {
		goto M
	}
	j = b
	l = ax
	goto c
O:
	goto bU
bM:
	ix = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	iy = Fn26731(m, aa, ix)
	a = m.M
	a0 = iy
	goto P
bN:
	dZ = iA
	goto bO
bP:
	bV = 1
	goto bQ
bR:
	iD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d0 = iD + bV
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = d0
	iE = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	d1 = int32(*(*int16)(unsafe.Add(a, uint32(a1)+4)))
	if d1 < 0 {
		goto bX
	}
	d2 = d1 >> 5
bY:
	if d0 != d2 {
		aa = a1
		goto q
	}
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d3
	aa = d3
	goto q
bX:
	d2 = iE
	goto bY
bS:
	bY = iG
	goto bT
bV:
	iJ = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+20)) = uint16(iJ)
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 24309316
	ab = i + 16
	d7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d7 != 0 {
		goto bZ
	}
	eb = 0
	iO = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ec = int32(*(*int16)(unsafe.Add(a, uint32(ab)+4)))
	if ec < eb {
		goto b0
	}
	ed = ec >> 5
b1:
	iP = *(*int32)(unsafe.Add(a, uint32(l1)))
	iQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+4))
	iS = Fn26751(m, ab, eb, ed, iP, iR, 2147483647)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
b2:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 23990908
	f = i + 16
	ee = i + 4
	iU = m.G0
	e = iU - 160
	m.G0 = e
	iV = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < iV {
		goto k
	}
	iW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bZ = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if bZ < 0 {
		goto b3
	}
	ac = bZ >> 5
b4:
	G = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	if ac < G+5 {
		goto b5
	}
	if uint32(ac) <= uint32(G) {
		goto l
	}
	b0 = i + 22
	iX = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bZ&2 != 0 {
		goto b6
	}
	ay = iX
b7:
	iY = int32(*(*uint16)(unsafe.Add(a, uint32(ay+G<<1))))
	switch iY - 91 {
	case 0:
		goto b8
	case 1:
		goto b9
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
k:
	m.G0 = e + 160
	lm = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < lm {
		goto Q
	}
	br = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if br == 0 {
		goto ca
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c4 != 0 {
		goto cb
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lp = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	gr = lp + br
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(l1)))
	lq = *(*int32)(unsafe.Add(a, uint32(gs)+8))
	gt = int32(*(*int16)(unsafe.Add(a, uint32(gs)+4)))
	if gt < 0 {
		goto cc
	}
	c6 = gt >> 5
cd:
	if gr <= c6 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = c6
v:
	lr = Fn26753(m, b+112, i+16, 0, br)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
Q:
	lt = Fn26714(m, i+16)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	goto bW
bZ:
	d8 = 0
	iK = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	d9 = int32(*(*int16)(unsafe.Add(a, uint32(ab)+4)))
	if d9 < d8 {
		goto ce
	}
	ea = d9 >> 5
cf:
	iL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	iM = Fn26751(m, ab, d8, ea, d7, iL, 2147483647)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	goto b2
ce:
	ea = iK
	goto cf
b0:
	ed = iO
	goto b1
b3:
	ac = iW
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
	goto k
R:
	if af < 0 {
		goto cg
	}
	ci = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	eW = ci >> 5
	eX = 61
	cj = *(*int32)(unsafe.Add(a, uint32(e)+148))
	if cj < 0 {
		goto ch
	}
	eY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ci < 0 {
		goto ci
	}
	ck = eW
cj:
	if cj < ck {
		goto ck
	}
	eZ = ck
cl:
	e0 = eY
	aD = eZ
cm:
	if ci < 0 {
		goto cn
	}
	e1 = eW
co:
	cl = e1 - aD
	jk = *(*int32)(unsafe.Add(a, uint32(f)+16))
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if e2&2 != 0 {
		goto cp
	}
	cm = jk
cq:
	jl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	e3 = base.I32_extend16_s(e2)
	if e3 < 0 {
		goto cr
	}
	a9 = e3 >> 5
cs:
	if aD < a9 {
		goto ct
	}
	e4 = a9
cu:
	e5 = 0
	if e5 <= aD {
		goto cv
	}
	cn = e5
cw:
	e6 = 0
	jm = m.G0
	co = jm - 16
	m.G0 = co
	*(*uint16)(unsafe.Add(a, uint32(co)+14)) = uint16(eX)
	e7 = a9 - cn
	if cl < e7 {
		goto cx
	}
	e8 = e7
cy:
	e9 = 0
	if e9 <= cl {
		goto cz
	}
	cp = e9
cA:
	if cp <= 0 {
		bb = e6
		goto S
	}
	fa = cp << 1
	ba = cm + cn<<1
cB:
	jn = int32(*(*uint16)(unsafe.Add(a, uint32(ba))))
	if eX == jn {
		goto cC
	}
	fb = 2
	fc = fa - fb
	if fc != 0 {
		fa = fc
		ba = ba + fb
		goto cB
	}
	bb = e6
S:
	m.G0 = co + 16
	if bb != 0 {
		goto cD
	}
	bc = -1
cE:
	fd = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+88)) = uint16(fd)
	fe = 24309316
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = fe
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(fd)
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = fe
	jo = *(*int32)(unsafe.Add(a, uint32(f)))
	ff = *(*int32)(unsafe.Add(a, uint32(jo)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(e)+148))
	if ch|base.B2i32(uint32(af) <= uint32(bc)) == 0 {
		goto cF
	}
	m.T0[ff].(func(*base.Module, int32, int32, int32, int32))(m, f, fg, af, e+84)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	if ch == 0 {
		goto T
	}
	ju = Fn26720(m, e+20, e+84)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	fh = e + 84
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(fh)+4)))
	if jw&1 != 0 {
		goto cG
	}
cH:
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = 24309246
	om = *(*int64)(unsafe.Add(a, uint32(e)+152))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = om
	jy = *(*int32)(unsafe.Add(a, uint32(e)+92))
	fi = int32(*(*int16)(unsafe.Add(a, uint32(e)+88)))
	if fi < 0 {
		goto cI
	}
	fj = fi >> 5
cJ:
	Fn26752(m, e+84, fj, e+8)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
T:
	bd = e + 84
	ag = e + 20
	jA = m.G0
	c = jA - 256
	m.G0 = c
	jB = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < jB {
		goto r
	}
	jC = *(*int32)(unsafe.Add(a, uint32(h)+24))
	jD = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if jC|jD != 0 {
		goto r
	}
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(bd)+4)))
	cq = base.I32_extend16_s(fk)
	if fk&17 != 0 {
		cr = 0
		goto U
	}
	if cq&2 != 0 {
		cr = e + 90
		goto U
	}
	jE = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	cr = jE
U:
	jF = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if cq < 0 {
		goto cK
	}
	fl = cq >> 5
cL:
	be = cr
	aE = fl
cM:
	if aE < 0 {
		goto cN
	}
	if aE == 0 {
		goto cO
	}
	jG = int32(*(*uint16)(unsafe.Add(a, uint32(be))))
	fn = aE - 1
	bf = jG
cP:
	if uint32(bf) <= 127 {
		goto cQ
	}
cR:
	cs = 0
V:
	if cs != 0 {
		goto cS
	}
cT:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
r:
	m.G0 = c + 256
	le = *(*int32)(unsafe.Add(a, uint32(l7)))
	if le <= 0 {
		goto cU
	}
cV:
	li = Fn26714(m, e+20)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	lk = Fn26714(m, e+84)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	goto k
cW:
	eG = 125
	if cb < ae {
		goto cX
	}
	eH = ae
cY:
	if -1 <= aB {
		goto cZ
	}
	aC = 0
c0:
	cc = ae - aC
	jf = *(*int32)(unsafe.Add(a, uint32(f)+16))
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if eI&2 != 0 {
		goto c1
	}
	cd = jf
c2:
	jg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eJ = base.I32_extend16_s(eI)
	if eJ < 0 {
		goto c3
	}
	a6 = eJ >> 5
c4:
	if aC < a6 {
		goto c5
	}
	eK = a6
c6:
	eL = 0
	if eL <= aC {
		goto c7
	}
	ce = eL
c8:
	eM = 0
	jh = m.G0
	cf = jh - 16
	m.G0 = cf
	*(*uint16)(unsafe.Add(a, uint32(cf)+14)) = uint16(eG)
	eN = a6 - ce
	if cc < eN {
		goto c9
	}
	eO = eN
da:
	eP = 0
	if eP <= cc {
		goto db
	}
	cg = eP
dc:
	if cg <= 0 {
		a8 = eM
		goto W
	}
	eQ = cg << 1
	a7 = cd + ce<<1
dd:
	ji = int32(*(*uint16)(unsafe.Add(a, uint32(a7))))
	if eG == ji {
		goto de
	}
	eR = 2
	eS = eQ - eR
	if eS != 0 {
		eQ = eS
		a7 = a7 + eR
		goto dd
	}
	a8 = eM
W:
	m.G0 = cf + 16
	if a8 != 0 {
		goto df
	}
	eT = -1
dg:
	ch = base.B2i32(b8 == 78)
	eU = 1
	eV = base.B2i32(b8 != 80)
	af = eT
	goto R
b9:
	ey = G + 1
	if uint32(ey) < uint32(ac) {
		goto dh
	}
di:
	eA = G + 1
	if uint32(ac) <= uint32(eA) {
		goto l
	}
	eB = 78
	i8 = int32(*(*uint16)(unsafe.Add(a, uint32(ay+eA<<1))))
	if i8 != eB {
		goto l
	}
	b8 = eB
dj:
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = G + 2
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	b9 = base.I32_extend16_s(eC)
	if eC&17 != 0 {
		a5 = 0
		goto X
	}
	if b9&2 != 0 {
		a5 = i + 22
		goto X
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a5 = i9
X:
	eD = *(*int32)(unsafe.Add(a, uint32(e+148)))
	ja = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b9 < 0 {
		goto dk
	}
	eE = b9 >> 5
dl:
	jb = Fn25774(m, a5+eD<<1, eE-eD)
	a = m.M
	aB = (jb - a5) >> 1
	jc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ca = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if ca < 0 {
		goto dm
	}
	ae = ca >> 5
dn:
	if aB == ae {
		goto Y
	}
	cb = aB + 1
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = cb
	if uint32(ae) <= uint32(aB) {
		goto Y
	}
	jd = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ca&2 != 0 {
		goto do
	}
	eF = jd
dp:
	je = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<1+eF))))
	if je == 123 {
		goto cW
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
	goto k
b8:
	ef = G + 1
	if uint32(ac) <= uint32(ef) {
		goto l
	}
	b1 = 1
	iZ = int32(*(*uint16)(unsafe.Add(a, uint32(ay+ef<<(uint(b1)%32)))))
	if iZ != 58 {
		goto l
	}
	eg = 2
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = G + eg
	eh = 0
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	b2 = base.I32_extend16_s(ei)
	if ei&17 != 0 {
		a2 = eh
		goto Z
	}
	if b2&2 != 0 {
		a2 = i + 22
		goto Z
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a2 = i0
Z:
	ej = *(*int32)(unsafe.Add(a, uint32(e+148)))
	i1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b2 < 0 {
		goto dq
	}
	ek = b2 >> 5
dr:
	i2 = Fn25774(m, a2+ej<<1, ek-ej)
	a = m.M
	Q = (i2 - a2) >> 1
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = Q
	i3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b3 = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if b3 < 0 {
		goto ds
	}
	ad = b3 >> 5
dt:
	if base.B2i32(ad <= Q)|base.B2i32(uint32(ad) <= uint32(Q)) != 0 {
		az = Q
		b4 = b1
		goto aa
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if b3&2 != 0 {
		goto du
	}
	el = i4
dv:
	i5 = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1+el))))
	if i5 != 94 {
		az = Q
		b4 = b1
		goto aa
	}
	em = Q + 1
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = em
	az = em
	b4 = 0
aa:
	if az < ad {
		goto dw
	}
	en = ad
dx:
	eo = 0
	if eo <= az {
		goto dy
	}
	aA = eo
dz:
	b5 = ad - aA
	a3 = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if a3&1 != 0 {
		ex = -1
		goto dA
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if a3&2 != 0 {
		goto dB
	}
	b6 = i6
dC:
	i7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a3 < 0 {
		goto dD
	}
	a4 = a3 >> 5
dE:
	if aA < a4 {
		goto dF
	}
	ep = a4
dG:
	eq = 0
	if eq <= aA {
		goto dH
	}
	b7 = eq
dI:
	er = a4 - b7
	if b5 < er {
		goto dJ
	}
	es = er
dK:
	et = 0
	if et <= b5 {
		goto dL
	}
	eu = et
dM:
	ev = Fn26957(m, b6+b7<<1, eu, 24309240, 2)
	a = m.M
	if ev != 0 {
		goto dN
	}
	ew = -1
dO:
	ex = ew
dA:
	ch = eh
	eU = eg
	eV = b4
	af = ex
	goto R
b6:
	ay = b0
	goto b7
dq:
	ek = i1
	goto dr
ds:
	ad = i3
	goto dt
du:
	el = b0
	goto dv
dw:
	en = az
	goto dx
dy:
	aA = en
	goto dz
dB:
	b6 = i + 22
	goto dC
dD:
	a4 = i7
	goto dE
dF:
	ep = aA
	goto dG
dH:
	b7 = ep
	goto dI
dJ:
	es = b5
	goto dK
dL:
	eu = es
	goto dM
dN:
	ew = (ev - b6) >> 1
	goto dO
dh:
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(ay+ey<<1))))
	if ez&65503 == 80 {
		b8 = ez
		goto dj
	}
	goto di
dk:
	eE = ja
	goto dl
dm:
	ae = jc
	goto dn
do:
	eF = b0
	goto dp
cX:
	eH = cb
	goto cY
cZ:
	aC = eH
	goto c0
c1:
	cd = i + 22
	goto c2
c3:
	a6 = jg
	goto c4
c5:
	eK = aC
	goto c6
c7:
	ce = eK
	goto c8
c9:
	eO = cc
	goto da
db:
	cg = eO
	goto dc
de:
	a8 = a7
	goto W
df:
	eT = (a8 - cd) >> 1
	goto dg
cg:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
	goto k
ch:
	jj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	e0 = jj
	aD = 0
	goto cm
ci:
	ck = eY
	goto cj
ck:
	eZ = cj
	goto cl
cn:
	e1 = e0
	goto co
cp:
	cm = i + 22
	goto cq
cr:
	a9 = jl
	goto cs
ct:
	e4 = aD
	goto cu
cv:
	cn = e4
	goto cw
cx:
	e8 = cl
	goto cy
cz:
	cp = e8
	goto cA
cC:
	bb = ba
	goto S
cD:
	bc = (bb - cm) >> 1
	goto cE
cF:
	m.T0[ff].(func(*base.Module, int32, int32, int32, int32))(m, f, fg, bc, e+84)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	jq = *(*int32)(unsafe.Add(a, uint32(f)))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+12))
	m.T0[jr].(func(*base.Module, int32, int32, int32, int32))(m, f, bc+1, af, e+20)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	goto T
cG:
	jx = 2
	*(*uint16)(unsafe.Add(a, uint32(fh)+4)) = uint16(jx)
	goto cH
cI:
	fj = jy
	goto cJ
dP:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = bi
	fs = 40
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = fs
	*(*uint16)(unsafe.Add(a, uint32(c)+208)) = uint16(bi)
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = c + 209
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = bi
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = fs
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = c + 153
	*(*uint16)(unsafe.Add(a, uint32(c)+152)) = uint16(bi)
	jM = Fn25470(m, c+200, bd, l7)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	jO = Fn25470(m, c+144, ag, l7)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < jQ {
		goto b
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c)+200))
	jR = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	fu = int32(*(*int16)(unsafe.Add(a, uint32(ag)+4)))
	if fu < 0 {
		goto dQ
	}
	fv = fu >> 5
dR:
	if 0 < fv {
		goto dS
	}
	f6 = 8192
	f7 = Fn25781(m, f6, ft)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	if f7 != -1 {
		R = f6
		S = f7
		goto e
	}
	f8 = 4106
	kI = *(*int32)(unsafe.Add(a, uint32(c)+200))
	f9 = Fn25781(m, f8, kI)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	if f9 != -1 {
		R = f8
		S = f9
		goto e
	}
	kK = *(*int32)(unsafe.Add(a, uint32(c)+200))
	ga = Fn25780(m, kK)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	if uint32(ga) < 76 {
		goto dT
	}
	kM = *(*int32)(unsafe.Add(a, uint32(c)+200))
	cG = 24309220
	cH = kM
dU:
	cI = cG
	bl = 256
dV:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	cK = base.I32_extend8_s(cJ)
	switch cJ - 32 {
	case 0, 13:
		goto ab
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto dW
	default:
	}
	if cJ == 95 {
		goto ab
	}
dW:
	if 4 < uint32((cK-9)&255) {
		goto dX
	}
ab:
	cI = cI + 1
	bl = bl + 256
	goto dV
cK:
	fl = jF
	goto cL
cN:
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(be))))
	if fm != 0 {
		fn = aE
		bf = fm
		goto cP
	}
	cs = 1
	goto V
cO:
	cs = 1
	goto V
cQ:
	jH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bf)>>3)&8188)+uint32(_consts[48])))
	if int32(uint32(jH)>>(uint(bf)%32))&1 != 0 {
		be = be + 2
		aE = fn
		goto cM
	}
	goto cR
cS:
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+4)))
	ct = base.I32_extend16_s(fo)
	if fo&17 != 0 {
		cu = 0
		goto ac
	}
	if ct&2 != 0 {
		cu = e + 26
		goto ac
	}
	jI = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	cu = jI
ac:
	jJ = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if ct < 0 {
		goto dY
	}
	fp = ct >> 5
dZ:
	bg = cu
	aF = fp
d0:
	if aF < 0 {
		goto d1
	}
	if aF == 0 {
		goto d2
	}
	jK = int32(*(*uint16)(unsafe.Add(a, uint32(bg))))
	fr = aF - 1
	bh = jK
d3:
	if uint32(bh) <= 127 {
		goto d4
	}
d5:
	cv = 0
ad:
	if cv != 0 {
		goto dP
	}
	goto cT
dY:
	fp = jJ
	goto dZ
d1:
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(bg))))
	if fq != 0 {
		fr = aF
		bh = fq
		goto d3
	}
	cv = 1
	goto ad
d2:
	cv = 1
	goto ad
d4:
	jL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bh)>>3)&8188)+uint32(_consts[48])))
	if int32(uint32(jL)>>(uint(bh)%32))&1 != 0 {
		bg = bg + 2
		aF = fr
		goto d0
	}
	goto d5
b:
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+152)))
	if k8 != 0 {
		goto d6
	}
d7:
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	if lb == 0 {
		goto r
	}
	lc = *(*int32)(unsafe.Add(a, uint32(c)+200))
	Fn25474(m, lc)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	goto r
ae:
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+20)))
	if k6&1 == 0 {
		goto b
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < k7 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 7
	goto b
e:
	k4 = Fn26681(m, h, R, S, l7)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	goto ae
d8:
	R = H
	S = base.I32_trunc_sat_f64_s(aT)
	goto e
dQ:
	fv = jR
	goto dR
dS:
	H = Fn25780(m, ft)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	if H == -1 {
		goto d9
	}
	if H == 4101 {
		goto ea
	}
	ah = H
eb:
	if ah == 8192 {
		goto af
	}
	if uint32(ah) < 76 {
		goto af
	}
	if 26 < uint32(ah-4096) {
		goto ec
	}
af:
	jT = *(*int32)(unsafe.Add(a, uint32(c)+144))
	fw = Fn25781(m, ah, jT)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	if fw != -1 {
		R = ah
		S = fw
		goto e
	}
	fx = H - 4098
	if 15 < uint32(fx) {
		goto ag
	}
	if int32(1)<<(uint(fx)%32)&49153 == 0 {
		goto ag
	}
	jV = *(*int32)(unsafe.Add(a, uint32(c)+144))
	aT = Fn28041(m, jV, c)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	jX = *(*int32)(unsafe.Add(a, uint32(c)))
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(jX))))
	if jY != 0 {
		goto w
	}
	if base.F64_ge(aT, float64(0)) == 0 {
		goto w
	}
	if base.F64_le(aT, float64(255)) == 0 {
		goto w
	}
	if base.F64_eq(aT, base.F64_trunc(aT)) != 0 {
		goto d8
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
	goto b
d9:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
	goto b
ec:
	switch H - 16384 {
	case 0:
		goto ed
	case 1, 2, 3, 4, 6, 7, 8, 9, 10:
		goto ah
	case 5:
		goto ee
	case 11:
		goto ef
	default:
	}
	switch H - 28672 {
	case 0:
		goto eg
	case 1:
		goto eh
	default:
	}
	if H != 12288 {
		goto ah
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(c)+144))
	on = Fn28041(m, jZ, c+140)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(c))) = on
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(j1))))
	if j2 != 0 {
		goto ei
	}
	j3 = Fn26661(m, 12288, l7)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	Fn26680(m, h, 18109, c, j3, l7)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	goto b
ea:
	ah = 8192
	goto eb
ag:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
	goto b
ah:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
	goto b
eh:
	f4 = 28673
	kF = *(*int32)(unsafe.Add(a, uint32(c)+144))
	f5 = Fn25781(m, f4, kF)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	if f5 != -1 {
		R = f4
		S = f5
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
	goto b
eg:
	kD = *(*int32)(unsafe.Add(a, uint32(c)+144))
	f3 = Fn25781(m, 4106, kD)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	if f3 != -1 {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
	goto b
ed:
	ki = *(*int32)(unsafe.Add(a, uint32(c)+144))
	fK = ki
	J = 0
ek:
	fL = c + J
	fM = fL - 1
	aH = fK
ai:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if cz != 32 {
		goto el
	}
	fN = aH + 1
	if J == 0 {
		aH = fN
		goto ai
	}
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(fM))))
	if kj == 32 {
		aH = fN
		goto ai
	}
em:
	*(*uint8)(unsafe.Add(a, uint32(fL))) = uint8(cz)
	cA = 1
	fO = J | cA
	fP = c + fO
	fQ = fP - cA
	bk = aH + cA
en:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if cB != 32 {
		goto eo
	}
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(fQ))))
	if kk == 32 {
		bk = bk + 1
		goto en
	}
ep:
	if J == 126 {
		goto eq
	}
	*(*uint8)(unsafe.Add(a, uint32(fP))) = uint8(cB)
	fK = bk + 1
	J = J + 2
	goto ek
ef:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
	goto b
ee:
	j6 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	fy = j6
	I = 0
er:
	fz = c + I
	fA = fz - 1
	aG = fy
aj:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if cw != 32 {
		goto es
	}
	fB = aG + 1
	if I == 0 {
		aG = fB
		goto aj
	}
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(fA))))
	if j7 == 32 {
		aG = fB
		goto aj
	}
et:
	*(*uint8)(unsafe.Add(a, uint32(fz))) = uint8(cw)
	cx = 1
	fC = I | cx
	fD = c + fC
	fE = fD - cx
	bj = aG + cx
eu:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if cy != 32 {
		goto ev
	}
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(fE))))
	if j8 == 32 {
		bj = bj + 1
		goto eu
	}
ew:
	if I == 126 {
		goto ex
	}
	*(*uint8)(unsafe.Add(a, uint32(fD))) = uint8(cy)
	fy = bj + 1
	I = I + 2
	goto er
ei:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
	goto b
ak:
	if fJ == 0 {
		goto ey
	}
	kb = Fn26574(m, 2, c, l7)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	kd = *(*int32)(unsafe.Add(a, uint32(l7)))
	if kd <= 0 {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
	goto b
eA:
	if fH != 0 {
		goto eB
	}
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(fG))))
	fI = fF - base.B2i32(j9 == 32)
eC:
	ka = 0
	*(*uint8)(unsafe.Add(a, uint32(fI+c))) = uint8(ka)
	fJ = 1
	goto ak
al:
	goto eA
es:
	if cw != 0 {
		goto et
	}
	fF = I
	fG = fA
	fH = base.B2i32(I == 0)
	goto al
ev:
	if cy != 0 {
		goto ew
	}
	fF = fC
	fG = fE
	fH = 0
	goto al
ex:
	fJ = 0
	goto ak
eB:
	fI = 0
	goto eC
ey:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
	goto b
ez:
	ke = Fn26631(m, h)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	kg = Fn26600(m, h, kb)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	goto b
am:
	if fV == 0 {
		goto eD
	}
	cC = 0
	kn = m.G0
	x = kn - 16
	m.G0 = x
	ai = c + 140
	if ai == cC {
		goto x
	}
	if c == 0 {
		C = cC
		goto f
	}
	ko = Fn28006(m, c, x+12, 10)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(ko)
	cD = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if cD == c {
		C = cC
		goto f
	}
	fW = 1
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	if kq != 46 {
		C = fW
		goto f
	}
	fX = cD + 1
	kr = Fn28006(m, fX, x+12, 10)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(ai)+1)) = uint8(kr)
	cE = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if fX == cE {
		C = fW
		goto f
	}
	fY = 2
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if kt != 46 {
		C = fY
		goto f
	}
	fZ = cE + 1
	ku = Fn28006(m, fZ, x+12, 10)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(ai)+2)) = uint8(ku)
	cF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if fZ == cF {
		C = fY
		goto f
	}
	f0 = 3
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	if kw != 46 {
		C = f0
		goto f
	}
	f1 = cF + 1
	kx = Fn28006(m, f1, x+12, 10)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(ai)+3)) = uint8(kx)
	kz = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if kz != f1 {
		goto x
	}
	C = f0
f:
	f2 = 4 - C
	if f2 == 0 {
		goto x
	}
	base.MemoryFill(m, C+ai, int32(0), f2)
x:
	m.G0 = x + 16
	kA = Fn26661(m, 16384, l7)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	Fn26680(m, h, 18110, c+140, kA, l7)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	goto b
eE:
	if fT != 0 {
		goto eF
	}
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(fS))))
	fU = fR - base.B2i32(kl == 32)
eG:
	km = 0
	*(*uint8)(unsafe.Add(a, uint32(fU+c))) = uint8(km)
	fV = 1
	goto am
an:
	goto eE
el:
	if cz != 0 {
		goto em
	}
	fR = J
	fS = fM
	fT = base.B2i32(J == 0)
	goto an
eo:
	if cB != 0 {
		goto ep
	}
	fR = fO
	fS = fQ
	fT = 0
	goto an
eq:
	fV = 0
	goto am
eF:
	fU = 0
	goto eG
eD:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
	goto b
ej:
	R = 28672
	S = f3
	goto e
dT:
	R = ga
	S = 1
	goto e
eH:
	if ge == 0 {
		goto eI
	}
	kR = *(*int32)(unsafe.Add(a, uint32(c)+200))
	cO = 24309224
	cP = kR
eJ:
	cQ = cO
	bn = 256
eK:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	cS = base.I32_extend8_s(cR)
	switch cR - 32 {
	case 0, 13:
		goto ao
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto eL
	default:
	}
	if cR == 95 {
		goto ao
	}
eL:
	if 4 < uint32((cS-9)&255) {
		goto eM
	}
ao:
	cQ = cQ + 1
	bn = bn + 256
	goto eK
dX:
	if cK != 0 {
		goto eN
	}
	aI = bl
eO:
	bm = 256
	cL = cH
eP:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	cN = base.I32_extend8_s(cM)
	switch cM - 32 {
	case 0, 13:
		goto ap
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto eQ
	default:
	}
	if cM == 95 {
		goto ap
	}
eQ:
	if 4 < uint32((cN-9)&255) {
		goto eR
	}
ap:
	bm = bm + 256
	cL = cL + 1
	goto eP
eN:
	kN = Fn25477(m, cK)
	a = m.M
	aI = kN&255 + bl
	goto eO
eR:
	if cN != 0 {
		goto eS
	}
	aJ = bm
eT:
	if (aJ|aI)&255 == 0 {
		goto eU
	}
	if aJ != aI {
		goto eV
	}
eW:
	gd = 8
	cG = cG + aI>>(uint(gd)%32)
	cH = cH + aJ>>(uint(gd)%32)
	goto dU
eS:
	kO = Fn25477(m, cN)
	a = m.M
	aJ = kO&255 + bm
	goto eT
aq:
	goto eH
eU:
	ge = 0
	goto aq
eV:
	gb = 255
	gc = aI&gb - aJ&gb
	if gc != 0 {
		ge = gc
		goto aq
	}
	goto eW
eI:
	kP = Fn26630(m, h, 0, 1114111)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	goto b
eX:
	if gi == 0 {
		goto eY
	}
	kW = *(*int32)(unsafe.Add(a, uint32(c)+200))
	cW = 24309230
	cX = kW
eZ:
	cY = cW
	bp = 256
e0:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	c0 = base.I32_extend8_s(cZ)
	switch cZ - 32 {
	case 0, 13:
		goto ar
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto e1
	default:
	}
	if cZ == 95 {
		goto ar
	}
e1:
	if 4 < uint32((c0-9)&255) {
		goto e2
	}
ar:
	cY = cY + 1
	bp = bp + 256
	goto e0
eM:
	if cS != 0 {
		goto e3
	}
	aK = bn
e4:
	bo = 256
	cT = cP
e5:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	cV = base.I32_extend8_s(cU)
	switch cU - 32 {
	case 0, 13:
		goto as
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto e6
	default:
	}
	if cU == 95 {
		goto as
	}
e6:
	if 4 < uint32((cV-9)&255) {
		goto e7
	}
as:
	bo = bo + 256
	cT = cT + 1
	goto e5
e3:
	kS = Fn25477(m, cS)
	a = m.M
	aK = kS&255 + bn
	goto e4
e7:
	if cV != 0 {
		goto e8
	}
	aL = bo
e9:
	if (aL|aK)&255 == 0 {
		goto fa
	}
	if aL != aK {
		goto fb
	}
fc:
	gh = 8
	cO = cO + aK>>(uint(gh)%32)
	cP = cP + aL>>(uint(gh)%32)
	goto eJ
e8:
	kT = Fn25477(m, cV)
	a = m.M
	aL = kT&255 + bo
	goto e9
at:
	goto eX
fa:
	gi = 0
	goto at
fb:
	gf = 255
	gg = aK&gf - aL&gf
	if gg != 0 {
		gi = gg
		goto at
	}
	goto fc
eY:
	kU = Fn26630(m, h, 0, 127)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	goto b
fd:
	if gm != 0 {
		goto fe
	}
	kZ = Fn26681(m, h, 8192, 1, l7)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	k1 = Fn26641(m, kZ)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	Fn26638(m, k1)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	goto ae
e2:
	if c0 != 0 {
		goto ff
	}
	aM = bp
fg:
	bq = 256
	c1 = cX
fh:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	c3 = base.I32_extend8_s(c2)
	switch c2 - 32 {
	case 0, 13:
		goto au
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto fi
	default:
	}
	if c2 == 95 {
		goto au
	}
fi:
	if 4 < uint32((c3-9)&255) {
		goto fj
	}
au:
	bq = bq + 256
	c1 = c1 + 1
	goto fh
ff:
	kX = Fn25477(m, c0)
	a = m.M
	aM = kX&255 + bp
	goto fg
fj:
	if c3 != 0 {
		goto fk
	}
	aN = bq
fl:
	if (aN|aM)&255 == 0 {
		goto fm
	}
	if aN != aM {
		goto fn
	}
fo:
	gl = 8
	cW = cW + aM>>(uint(gl)%32)
	cX = cX + aN>>(uint(gl)%32)
	goto eZ
fk:
	kY = Fn25477(m, c3)
	a = m.M
	aN = kY&255 + bq
	goto fl
av:
	goto fd
fm:
	gm = 0
	goto av
fn:
	gj = 255
	gk = aM&gj - aN&gj
	if gk != 0 {
		gm = gk
		goto av
	}
	goto fo
fe:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
	goto b
d6:
	k9 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	Fn25474(m, k9)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	goto d7
cU:
	if eV == 0 {
		goto fp
	}
fq:
	*(*int32)(unsafe.Add(a, uint32(ee)+4)) = af + eU
	goto cV
fp:
	lf = Fn26641(m, h)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	Fn26638(m, lf)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	goto fq
ca:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65538
	goto Q
cb:
	ln = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	gn = ln + br
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = gn
	lo = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	gp = int32(*(*int16)(unsafe.Add(a, uint32(c4)+4)))
	if gp < 0 {
		goto fr
	}
	gq = gp >> 5
fs:
	if gn != gq {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
	goto v
fr:
	gq = lo
	goto fs
cc:
	c6 = lq
	goto cd
bH:
	Fn26603(m, l0, h)
	a = m.M
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	bE = ax
	hc = 0
	goto D
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	Fn26636(m, l0, h)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	goto N
bK:
	Fn26637(m, l0, h)
	a = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	goto N
y:
	gM = 1
	if aO == gM {
		o = s
		p = d
		goto d
	}
	q = bu
	k = da
	A = aO
	t = db
	Y = 1
	B = dc
	Z = gM
	goto i
ft:
	mG = *(*int32)(unsafe.Add(a, uint32(bw)))
	if mG != 24309032 {
		o = s
		p = d
		goto d
	}
	da = aj
	db = bw
	dc = 3
	goto y
aw:
	mm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if mm != 0 {
		goto fu
	}
	mn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(l1)))
	mp = *(*int32)(unsafe.Add(a, uint32(gI)+8))
	gJ = int32(*(*int16)(unsafe.Add(a, uint32(gI)+4)))
	if gJ < 0 {
		goto fv
	}
	gK = gJ >> 5
fw:
	gL = base.B2i32(mo == gK)
fx:
	if gL != 0 {
		bI = b
		bJ = d
		goto m
	}
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(bv)
	mq = Fn26678(m, l1, n)
	a = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	if mq != 0 {
		goto fy
	}
	c8 = b + 36
	ms = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c8))) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(c8)+8)) = mt
	mu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+4))
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = mv
	aj = Fn26654(m, l1, n, b+35, l7)
	a = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	mx = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < mx {
		j = b
		l = d
		goto c
	}
	if aj != 91 {
		goto ax
	}
	my = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	if my != 0 {
		goto ax
	}
	c9 = b + 36
	mz = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = mz
	mA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	mB = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	*(*int32)(unsafe.Add(a, uint32(mA)+4)) = mB
	mC = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = mC
	da = aj
	db = bv
	dc = 1
	goto y
bn:
	gH = 2
	if y != gH {
		o = s
		p = d
		goto d
	}
	if K&65535 != 0 {
		o = s
		p = d
		goto d
	}
	aO = gH
	bu = 38
	goto aw
bo:
	if K&65535 != 0 {
		o = s
		p = d
		goto d
	}
	if y != 0 {
		aO = y
		bu = 45
		goto aw
	}
	gF = 45
	me = Fn26597(m, l0, gF, gF)
	a = m.M
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	mg = Fn26654(m, l1, n, b+35, l7)
	a = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	mi = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < mi {
		j = b
		l = d
		goto c
	}
	if mg != 93 {
		o = s
		p = d
		goto d
	}
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	if mj != 0 {
		o = s
		p = d
		goto d
	}
	gG = 0
	mk = Fn26695(m, b+112, 24309214, gG, 2)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 24309214
	aP = u
	L = gG
	N = v
	aQ = 1
	V = g
	w = d
	goto j
bp:
	if y == 1 {
		goto fz
	}
fA:
	switch K&65535 - 38 {
	case 0:
		o = s
		p = d
		goto d
	default:
	case 7:
		goto fB
	}
fC:
	mb = 93
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(mb)
	mc = Fn26695(m, b+112, b+24, 0, 1)
	a = m.M
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	ha = v
	hb = d
	goto G
bq:
	lD = Fn26597(m, l0, g, g)
	a = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	Fn26643(m, b+112, g, 0)
	a = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	goto br
bs:
	lG = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	if bt < 0 {
		goto fD
	}
	gu = bt >> 5
fE:
	if 0 < uint32(gu) {
		goto fF
	}
fG:
	goto bt
fD:
	gu = lG
	goto fE
fF:
	lH = bt&31 | 0
	*(*uint16)(unsafe.Add(a, uint32(bs)+4)) = uint16(lH)
	goto fG
bu:
	gy = 0
	goto bx
bv:
	gx = lL
	goto bw
bz:
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	if lO == 0 {
		goto bf
	}
	goto bA
bB:
	gD = 0
	goto bE
bC:
	gC = lU
	goto bD
fz:
	lV = Fn26597(m, l0, g, g)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	Fn26643(m, b+112, g, 0)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	goto fA
fB:
	gE = 45
	lY = Fn26597(m, l0, gE, gE)
	a = m.M
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	l8 = 45
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(l8)
	l9 = Fn26695(m, b+112, b+24, 0, 1)
	a = m.M
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	goto fC
fu:
	gL = 0
	goto fx
fv:
	gK = mp
	goto fw
fy:
	da = u
	db = bv
	dc = 2
	goto y
ax:
	if l2 == 0 {
		K = bu
		u = aj
		y = aO
		c7 = bv
		goto L
	}
	mD = *(*int32)(unsafe.Add(a, uint32(l2)))
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+12))
	bw = m.T0[mE].(func(*base.Module, int32, int32) int32)(m, l2, aj)
	a = m.M
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	if bw == 0 {
		K = bu
		u = aj
		y = aO
		c7 = bw
		goto L
	}
	goto ft
bl:
	if base.B2i32(K&65535 == 0)&gN == 0 {
		*(*int32)(unsafe.Add(a, uint32(l7))) = 65538
		j = b
		l = d
		goto c
	}
	if y == 1 {
		goto fH
	}
fI:
	mS = Fn26600(m, l0, 65535)
	a = m.M
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	mU = 36
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(mU)
	gO = 1
	mV = Fn26695(m, b+112, b+24, 0, gO)
	a = m.M
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	mX = 93
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(mX)
	mY = Fn26695(m, b+112, b+24, 0, 1)
	a = m.M
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	aP = u
	L = y
	N = 1
	aQ = gO
	V = g
	w = d
	goto j
fH:
	mP = Fn26597(m, l0, g, g)
	a = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	Fn26643(m, b+112, g, 0)
	a = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	goto fI
a4:
	if q&65535 != 0 {
		aS = d
		goto n
	}
	aP = k
	L = by
	N = v
	aQ = 0
	V = k
	w = d
	goto j
a3:
	if q&65535 == 45 {
		goto fJ
	}
	nb = Fn26597(m, l0, g, g)
	a = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	Fn26643(m, b+112, g, 0)
	a = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	dB = q
	dC = k
	dD = by
	dE = v
	dF = t
	dG = B
	bH = d
	dH = P
	goto s
fJ:
	if k <= g {
		aS = d
		goto n
	}
	m4 = Fn26597(m, l0, g, k)
	a = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	gP = 0
	Fn26643(m, b+112, g, gP)
	a = m.M
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	m7 = 45
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(m7)
	m8 = Fn26695(m, b+112, b+24, 0, 1)
	a = m.M
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	Fn26643(m, b+112, k, 0)
	a = m.M
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	g1 = k
	g2 = gP
	goto K
bg:
	gS = ni
	goto bh
bi:
	ak = 0
fK:
	nj = *(*int32)(unsafe.Add(a, uint32(T)+8))
	df = int32(*(*int16)(unsafe.Add(a, uint32(T)+4)))
	if df < 0 {
		goto fL
	}
	dg = df >> 5
fM:
	if uint32(dg) <= uint32(ak) {
		U = 65535
		goto g
	}
	nk = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if df&2 != 0 {
		goto fN
	}
	dh = nk
fO:
	gT = dh + ak<<1
	D = int32(*(*uint16)(unsafe.Add(a, uint32(gT))))
	if D&63488 != 55296 {
		U = D
		goto g
	}
	if D&1024 == 0 {
		goto fP
	}
	if ak <= 0 {
		U = D
		goto g
	}
	gW = int32(*(*uint16)(unsafe.Add(a, uint32(gT-2))))
	if gW&64512 != 55296 {
		U = D
		goto g
	}
	U = D + gW<<10 - 56613888
g:
	di = U
fQ:
	Fn26643(m, b+112, di, 0)
	a = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	if uint32(di) < 65536 {
		goto fR
	}
	gX = 2
fS:
	gY = gX + ak
	nm = *(*int32)(unsafe.Add(a, uint32(T)+8))
	gZ = int32(*(*int16)(unsafe.Add(a, uint32(T)+4)))
	if gZ < 0 {
		goto fT
	}
	g0 = gZ >> 5
fU:
	if gY < g0 {
		ak = gY
		goto fK
	}
	goto bj
fL:
	dg = nj
	goto fM
fN:
	dh = b + 54
	goto fO
fP:
	gU = ak + 1
	if gU == dg {
		U = D
		goto g
	}
	gV = int32(*(*uint16)(unsafe.Add(a, uint32(dh+gU<<1))))
	if gV&64512 != 56320 {
		U = D
		goto g
	}
	di = D<<10 + gV - 56613888
	goto fQ
fR:
	gX = 1
	goto fS
fT:
	g0 = nm
	goto fU
bb:
	g6 = 0
	goto be
bc:
	g5 = nt
	goto bd
J:
	g8 = 0
	if l2 != 0 {
		goto fV
	}
	g9 = W
fW:
	q = W
	k = aR
	A = L
	v = N
	t = g9
	Y = 3
	g = V
	B = g7
	d = w
	F = g8
	goto i
fX:
	nK = *(*int32)(unsafe.Add(a, uint32(bz)))
	if nK != 24309032 {
		aS = w
		goto n
	}
	bA = aR
	bB = bz
	bC = 3
	bD = g8
	goto I
fV:
	nH = *(*int32)(unsafe.Add(a, uint32(l2)))
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+12))
	bz = m.T0[nI].(func(*base.Module, int32, int32) int32)(m, l2, aR)
	a = m.M
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	if bz != 0 {
		goto fX
	}
	g9 = bz
	goto fW
fY:
	if l4&6 != 0 {
		goto fZ
	}
f0:
	if P != 0 {
		goto f1
	}
f2:
	if hc == 0 {
		goto f3
	}
	n6 = Fn26645(m, l0, l3, 0)
	a = m.M
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
f4:
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if n8&1 == 0 {
		j = b
		l = bE
		goto c
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < n9 {
		j = b
		l = bE
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 7
	j = b
	l = bE
	goto c
E:
	goto fY
aR:
	nM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	nN = Fn26731(m, al, nM)
	a = m.M
	bF = nN
	goto F
aS:
	hf = nP
	goto aT
aU:
	dx = 1
	goto aV
aW:
	nS = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	hg = nS + dx
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = hg
	nT = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	hh = int32(*(*int16)(unsafe.Add(a, uint32(bG)+4)))
	if hh < 0 {
		goto f5
	}
	hi = hh >> 5
f6:
	if hg != hi {
		al = bG
		goto o
	}
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = hj
	al = hj
	goto o
f5:
	hi = nT
	goto f6
aX:
	dA = nV
	goto aY
fZ:
	hn = 1
	ho = l0 + bK>>(uint(hn)%32)
	if bK&hn != 0 {
		goto f7
	}
	hp = bL
f8:
	nY = m.T0[hp].(func(*base.Module, int32, int32) int32)(m, ho, l4)
	a = m.M
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	goto f0
f7:
	nW = *(*int32)(unsafe.Add(a, uint32(ho)))
	nX = *(*int32)(unsafe.Add(a, uint32(nW+bL)))
	hp = nX
	goto f8
f1:
	n0 = Fn26641(m, l0)
	a = m.M
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	Fn26638(m, n0)
	a = m.M
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	goto f2
f3:
	hq = 0
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hr = int32(*(*int16)(unsafe.Add(a, uint32(b)+116)))
	if hr < hq {
		goto f9
	}
	hs = hr >> 5
ga:
	n4 = Fn26753(m, l3, b+112, hq, hs)
	a = m.M
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	goto f4
f9:
	hs = n3
	goto ga
aN:
	hx = ht
	goto aQ
aO:
	hw = od
	goto aP
aL:
	oe = Fn26607(m, l)
	a = m.M
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	Fn24939(m, oe)
	a = m.M
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	goto C
	goto C
}
func Fn28039(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var f, gW, b, dn, o, z, bq, gX, gY, gZ, g0, am, br, bs, g1, g2 int32
	var g3, g4, N, d, do, bt, g5, g6, g7, g8, dp, bu, g9, ha, hb, hc int32
	var dq, bv, hd, he, hf, hg, dr, ds, bw, hh, hi, hj, hk, dt, bx, hl int32
	var hm, hn, ho, du, by, hp, hq, hr, hs, dv, bz, ht, hu, hv, hw, dw int32
	var aN, dx, hx, hy, bA, hz, hA, hB, hC, dy, bB, hD, hE, hF, hG, dz int32
	var bC, hH, hI, hJ, hK, dA, hL, aO, bD, hM, hN, hO, hP, O, hQ, hR int32
	var hS, hT, hU, hV, hW, hX, hY, bE, hZ, h0, h1, h2, dB, bF, h3, h4 int32
	var h5, h6, bG, bH, h7, h8, h9, ia, dC, an, bI, ib, ic, id, ie, dD int32
	var bJ, ig, ih, ii, ij, bK, bL, ik, il, im, in, bM, dE, aP, aQ, aR int32
	var q, aS, E, r, P, dF, dG, dH, aT, dI, dJ, dK, bN, bO, bP, bQ int32
	var bR, bS, bT, io, ip, iq, ir, bU, is, it, iu, dL, dM, dN, Q, iv int32
	var iw, ix, iy, iz, dO, dP, dQ, dR, bV, dS, dT, dU, aU, i, dV, dW int32
	var dX, dY, ao, dZ, j, d0, d1, d2, d3, ap, d4, d5, aV, bW, iA, iB int32
	var bX, d6, iC, iD, d7, d8, aq, bY, iE, iF, iG, iH, bZ, d9, b0, b1 int32
	var iI, iJ, iK, iL, b2, b3, iM, iN, iO, iP, b4, ea, A, ar, aW, as int32
	var at, eb, iQ, au, b5, b6, R, B, s, S, T, ec, ed, iR, ee, ef int32
	var b7, iS, eg, iT, U, V, W, X, Y, b8, iU, iV, iW, iX, F, b9 int32
	var eh, ca, ei, aX, aY, aZ, cb, iY, iZ, ej, ek, cc, cd, ce, cf, i0 int32
	var cg, ch, ci, cj, i1, i2, i3, i4, i5, i6, G, a0, ck, cl, el, em int32
	var en, eo, ep, eq, er, es, et, eu, cm, ev, ew, ex, ey, ez, eA, cn int32
	var C, i7, i8, i9, eB, eC, eD, ja, co, eE, Z, eF, jb, eG, cp, cq int32
	var eH, a1, cr, jc, a2, cs, a3, eI, ct, eJ, eK, eL, eM, a4, a5, cu int32
	var eN, cv, cw, cx, eO, eP, eQ, aa, eR, av, eS, a6, cy, jd, t, eT int32
	var eU, ab, eV, a7, eW, cz, eX, eY, eZ, cA, e0, e1, je, jf, e2, e3 int32
	var e, e4, e5, cB, cC, e6, e7, cD, p, u, H, e8, cE, e9, jg, I int32
	var cF, fa, a8, fb, a9, cG, fc, fd, fe, ff, ac, aw, cH, fg, fh, ba int32
	var cI, jh, fi, fj, fk, fl, fm, ji, bb, ax, D, ad, fn, fo, fp, bc int32
	var jj, fq, ay, fr, fs, jk, ae, jl, k, ft, fu, fv, fw, az, l, fx int32
	var fy, fz, fA, aA, fB, cJ, fC, fD, fE, fF, cK, bd, fG, fH, fI, cL int32
	var be, fJ, fK, cM, fL, fM, bf, fN, cN, cO, cP, g, fO, fP, fQ, fR int32
	var aB int32
	var J, fS, v, K, fT, fU, cQ, cR, cS, cT, fV, aC, fW, fX, cU, cV float64
	var fY, fZ, aD, f0, cW, cX, f1, f2, bg, f3, f4, aE, f5, af, f6, f7 float64
	var aF, w, cY, f8, f9, aG, ga, cZ, gb, gc, aH, bh, gd, ge, ag, L float64
	var gf, gg, x, gh, gi, c0, bi, c1, aI, gj, gk, aJ, c float64
	var n, jm, jn, gl, jo, gm, gn, bj, h, bk, c2, c3, jp, gp, gq, gr int64
	var gs, gt, gu, gv, gw, gx, gy, gz, jq, gA, jr, c4, gB, bl, gC, gD int64
	var c5, gE, js, gF, gG, aK, ah, ai, bm, aj, ak, gH, aL, bn, gI, c6 int64
	var jt, c7, c8, c9, ju, da, db, y, dc, jv, bo, gJ, gK, dd, aM, de int64
	var al, gL, gM, gN, gO, df, gP, gQ, gR, dg, dh, di, gS, gT, dj, dk int64
	var bp, dl, gU, dm, gV int64
	f = 0
	J = float64(0)
	n = 0
	gW = m.G0
	b = gW - 512
	m.G0 = b
	switch l1 {
	case 0:
		dn = f
		o = 24
		z = -149
		goto e
	case 1, 2:
		goto aa
	default:
		c = J
	}
b:
	m.G0 = b + 512
	return c
e:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bq != gX {
		goto ab
	}
	gZ = Fn28002(m, l0)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	am = gZ
ac:
	if uint32(am-9) < 5 {
		goto e
	}
	switch am - 32 {
	case 0:
		goto e
	default:
	case 11, 13:
		goto ad
	}
	N = am
	d = 1
z:
	do = N & -33
	if do == 73 {
		goto ae
	}
	if do != 78 {
		goto af
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bA != hz {
		goto ag
	}
	hB = Fn28002(m, l0)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	dy = hB
ah:
	if dy&-33 != 65 {
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bB != hD {
		goto ai
	}
	hF = Fn28002(m, l0)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	dz = hF
aj:
	if dz&-33 != 78 {
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bC != hH {
		goto ak
	}
	hJ = Fn28002(m, l0)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	dA = hJ
al:
	if dA == 40 {
		goto am
	}
	fS = math.Float64frombits(uint64(0x7ff8000000000000))
	jn = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if jn < 0 {
		c = fS
		goto b
	}
	hL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hL - 1
	c = fS
	goto b
aa:
	dn = 1
	o = 53
	z = -1074
	goto e
ad:
	if am == 45 {
		goto an
	}
	br = 1
ao:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bs != g1 {
		goto ap
	}
	g3 = Fn28002(m, l0)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	N = g3
	d = br
	goto z
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bq + 1
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	am = gY
	goto ac
a:
	return float64(0)
an:
	br = -1
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bs + 1
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	N = g2
	d = br
	goto z
af:
	if N == 48 {
		goto aq
	}
	bX = 0 - z
	d6 = bX - o
	if N == 46 {
		bZ = bX
		d9 = f
		b0 = d6
		goto A
	}
	A = N
	aK = n
	ar = f
	aW = bX
	as = f
	at = d6
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	eb = A - 48
	iQ = base.B2i32(A == 46)
	if A == 46 {
		goto B
	}
	if uint32(eb) <= 9 {
		goto B
	}
	ca = A
	gH = aK
	ei = ar
	aX = f
	aY = f
	aL = n
	aZ = f
	cb = as
ar:
	if ei != 0 {
		goto as
	}
	bn = aL
at:
	if cb == 0 {
		goto C
	}
	if ca&-33 != 69 {
		goto C
	}
	gI = Fn28040(m, l0, l2)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	if gI != int64(-9223372036854775807-1) {
		c7 = gI
		goto D
	}
	if l2 == 0 {
		goto au
	}
	c6 = 0
	jt = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if jt < c6 {
		c7 = c6
		goto D
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = iZ - 1
	c7 = c6
D:
	y = bn + c7
	G = aX
	a0 = aY
	dc = aL
	ck = aZ
av:
	cl = *(*int32)(unsafe.Add(a, uint32(b)))
	if cl == 0 {
		goto aw
	}
	if 9 < dc {
		goto s
	}
	if y != dc {
		goto s
	}
	if dn|base.B2i32(int32(uint32(cl)>>(uint(o)%32)) == 0) != 1 {
		goto s
	}
	c = base.F64_mul(base.F64_convert_i32_s(d), base.F64_convert_i32_u(cl))
	goto b
d:
	jo = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if 0 <= jo {
		goto ax
	}
ay:
	*(*int32)(unsafe.Add(a, _consts[15])) = 28
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = 0
	hW = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	hX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = base.I64_extend_i32_s(hW - hX)
	hY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = hY
	c = J
	goto b
ae:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bt != g5 {
		goto az
	}
	g7 = Fn28002(m, l0)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	dp = g7
aA:
	if dp&-33 != 78 {
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bu != g9 {
		goto aB
	}
	hb = Fn28002(m, l0)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	dq = hb
aC:
	if dq&-33 != 70 {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bv != hd {
		goto aD
	}
	hf = Fn28002(m, l0)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	dr = hf
aE:
	ds = dr & -33
	if ds == 73 {
		goto aF
	}
	dx = -3
aG:
	jm = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if jm < 0 {
		goto f
	}
	hx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hx - 1
	if l2 == 0 {
		goto f
	}
	if ds != 73 {
		goto f
	}
	hy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hy + dx + 3
f:
	c = base.F64_promote_f32(base.F32_mul(base.F32_convert_i32_s(d), math.Float32frombits(uint32(0x7f800000))))
	goto b
az:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bt + 1
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	dp = g6
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bu + 1
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	dq = ha
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bv + 1
	he = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	dr = he
	goto aE
aF:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bw != hh {
		goto aH
	}
	hj = Fn28002(m, l0)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	dt = hj
aI:
	if dt&-33 != 78 {
		aN = -4
		goto t
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bx != hl {
		goto aJ
	}
	hn = Fn28002(m, l0)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	du = hn
aK:
	if du&-33 != 73 {
		aN = -5
		goto t
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if by != hp {
		goto aL
	}
	hr = Fn28002(m, l0)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	dv = hr
aM:
	if dv&-33 != 84 {
		aN = -6
		goto t
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bz != ht {
		goto aN
	}
	hv = Fn28002(m, l0)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	dw = hv
aO:
	if dw&-33 == 89 {
		goto f
	}
	aN = -7
t:
	if l2 == 0 {
		goto d
	}
	dx = aN
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bw + 1
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	dt = hi
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bx + 1
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	du = hm
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = by + 1
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	dv = hq
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bz + 1
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	dw = hu
	goto aO
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bA + 1
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	dy = hA
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bB + 1
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	dz = hE
	goto aj
am:
	aO = 1
aP:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bD != hM {
		goto aQ
	}
	hO = Fn28002(m, l0)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	O = hO
aR:
	if uint32(O-48) < 10 {
		goto u
	}
	if uint32(O-65) < 26 {
		goto u
	}
	if O == 95 {
		goto u
	}
	if 26 <= uint32(O-97) {
		goto aS
	}
u:
	aO = aO + 1
	goto aP
ak:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bC + 1
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	dA = hI
	goto al
aS:
	if O == 41 {
		goto aT
	}
	gl = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if 0 <= gl {
		goto aU
	}
aV:
	if l2 != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = 28
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = 0
	hS = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = base.I64_extend_i32_s(hS - hT)
	hU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = hU
	c = J
	goto b
aQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bD + 1
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	O = hN
	goto aR
aT:
	c = math.Float64frombits(uint64(0x7ff8000000000000))
	goto b
aU:
	hQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hQ - 1
	goto aV
aW:
	if aO == 0 {
		goto aX
	}
	if gl < 0 {
		goto aY
	}
	hR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hR - aO
	c = math.Float64frombits(uint64(0x7ff8000000000000))
	goto b
aX:
	c = math.Float64frombits(uint64(0x7ff8000000000000))
	goto b
aY:
	c = math.Float64frombits(uint64(0x7ff8000000000000))
	goto b
ax:
	hV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hV - 1
	goto ay
A:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if b1 != iI {
		goto aZ
	}
	iK = Fn28002(m, l0)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	b2 = iK
a0:
	if b2 != 48 {
		goto a1
	}
	gF = n
a2:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if b3 != iM {
		goto a3
	}
	iO = Fn28002(m, l0)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	b4 = iO
a4:
	gG = gF - 1
	if b4 == 48 {
		gF = gG
		goto a2
	}
	ea = 1
	A = b4
	aK = gG
	ar = ea
	aW = bZ
	as = ea
	at = b0
	goto r
E:
	d8 = bW - o
	aq = d7
F:
	if aq != 48 {
		goto a5
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iE = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bY != iE {
		goto a6
	}
	iG = Fn28002(m, l0)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	aq = iG
	goto F
a7:
	iC = Fn28002(m, l0)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	d7 = iC
	goto E
aq:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hZ = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bE != hZ {
		goto a8
	}
	h1 = Fn28002(m, l0)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	dB = h1
a9:
	if dB&-33 == 88 {
		goto ba
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	js = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if 0 <= js {
		goto bb
	}
	aV = d4
bc:
	bW = 0 - z
	iA = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if aV == iA {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aV + 1
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	d7 = iB
	goto E
a8:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bE + 1
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	dB = h0
	goto a9
ba:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h3 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bF != h3 {
		goto bd
	}
	h5 = Fn28002(m, l0)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	bG = h5
be:
	switch bG - 46 {
	case 0:
		dD = 0
		goto G
	default:
		aP = bG
		aQ = f
		aR = f
		bj = n
	case 2:
		goto bf
	}
v:
	q = aP
	aS = aQ
	v = J
	h = n
	E = f
	r = f
	K = float64(1)
	P = aR
	bk = bj
H:
	dF = q - 48
	if uint32(dF) < 10 {
		dH = q
		goto I
	}
	dG = q | 32
	if base.B2i32(q != 46)&base.B2i32(5 < uint32(dG-97)) != 0 {
		goto J
	}
	if q != 46 {
		dH = dG
		goto I
	}
	if P != 0 {
		goto J
	}
	bP = aS
	cS = v
	c2 = h
	bQ = E
	bR = r
	cT = K
	bS = 1
	c3 = h
bg:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	io = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bT != io {
		goto bh
	}
	iq = Fn28002(m, l0)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	q = iq
	aS = bP
	v = cS
	h = c2
	E = bQ
	r = bR
	K = cT
	P = bS
	bk = c3
	goto H
c:
	c = af
	goto b
G:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bJ != ig {
		goto bi
	}
	ii = Fn28002(m, l0)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	bK = ii
bj:
	if bK != 48 {
		goto bk
	}
	gm = n
bl:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bL != ik {
		goto bm
	}
	im = Fn28002(m, l0)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	bM = im
bn:
	gn = gm - 1
	if bM == 48 {
		gm = gn
		goto bl
	}
	dE = 1
	aP = bM
	aQ = dE
	aR = dE
	bj = gn
	goto v
bf:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bH != h7 {
		goto bo
	}
	h9 = Fn28002(m, l0)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	dC = h9
bp:
	an = dC
K:
	if an != 48 {
		goto bq
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bI != ib {
		goto br
	}
	id = Fn28002(m, l0)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	an = id
	goto K
bd:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bF + 1
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	bG = h4
	goto be
bo:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bH + 1
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	dC = h8
	goto bp
bs:
	aP = an
	aQ = 1
	aR = f
	bj = n
	goto v
bq:
	if an != 46 {
		goto bs
	}
	dD = 1
	goto G
br:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bI + 1
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	an = ic
	goto K
bi:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bJ + 1
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	bK = ih
	goto bj
bk:
	aP = bK
	aQ = dD
	aR = 1
	bj = n
	goto v
bm:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bL + 1
	il = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	bM = il
	goto bn
bt:
	if aS == 0 {
		goto bu
	}
	if 7 < h {
		Q = r
		goto L
	}
	gp = 0
	gq = (gp - h) & 7
	if gq == gp {
		goto bv
	}
	dL = r
	gr = h
	gs = gq
bw:
	gt = 1
	gu = gr + gt
	dM = dL << 4
	gv = gs - gt
	if gv != 0 {
		dL = dM
		gr = gu
		gs = gv
		goto bw
	}
	dN = dM
	gw = gu
bx:
	if uint64(h-1) < 7 {
		Q = dN
		goto L
	}
	gx = gw - 8
by:
	gy = gx + 8
	if gy != 0 {
		gx = gy
		goto by
	}
	Q = 0
L:
	if q&-33 == 80 {
		goto bz
	}
	gA = 0
	jr = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if jr < gA {
		c4 = gA
		goto M
	}
bA:
	iz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = iz - 1
bB:
	c4 = 0
M:
	if Q == 0 {
		af = base.F64_copysign(float64(0), base.F64_convert_i32_s(d))
		goto c
	}
	if P != 0 {
		goto bC
	}
	gB = h
bD:
	bl = gB<<2 + c4 - 32
	if base.I64_extend_i32_u(0-z) < bl {
		goto bE
	}
	if base.I64_extend_i32_s(z-106) <= bl {
		goto bF
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = 68
	f5 = float64(2.2250738585072014e-308)
	af = base.F64_mul(base.F64_mul(base.F64_convert_i32_s(d), f5), f5)
	goto c
J:
	goto bt
I:
	if 57 < q {
		goto bG
	}
	aT = dF
bH:
	if h <= 7 {
		goto bI
	}
	if uint64(h) <= 13 {
		goto bJ
	}
	dI = 0
	dJ = base.B2i32(aT == dI) | base.B2i32(E != dI)
	if dJ != 0 {
		goto bK
	}
	fU = base.F64_add(base.F64_mul(K, float64(0.5)), v)
bL:
	if dJ != 0 {
		goto bM
	}
	dK = 1
bN:
	cQ = fU
	bN = dK
	bO = r
	cR = K
N:
	bP = 1
	cS = cQ
	c2 = h + 1
	bQ = bN
	bR = bO
	cT = cR
	bS = P
	c3 = bk
	goto bg
bG:
	aT = dH - 87
	goto bH
bI:
	cQ = v
	bN = E
	bO = aT + r<<4
	cR = K
	goto N
bJ:
	fT = base.F64_mul(K, float64(0.0625))
	cQ = base.F64_add(base.F64_mul(base.F64_convert_i32_s(aT), fT), v)
	bN = E
	bO = r
	cR = fT
	goto N
bK:
	fU = v
	goto bL
bM:
	dK = E
	goto bN
bh:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bT + 1
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	q = ip
	aS = bP
	v = cS
	h = c2
	E = bQ
	r = bR
	K = cT
	P = bS
	bk = c3
	goto H
bu:
	jp = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if 0 <= jp {
		goto bO
	}
	if l2 != 0 {
		goto w
	}
bP:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = 0
	is = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	it = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = base.I64_extend_i32_s(is - it)
	iu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = iu
w:
	af = base.F64_copysign(float64(0), base.F64_convert_i32_s(d))
	goto c
bO:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bU - 1
	if l2 == 0 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bU - 2
	if P == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bU - 3
	goto w
bv:
	dN = r
	gw = h
	goto bx
bz:
	gz = Fn28040(m, l0, l2)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	if gz != int64(-9223372036854775807-1) {
		c4 = gz
		goto M
	}
	if l2 == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+96)) = 0
		iw = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		ix = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int64)(unsafe.Add(a, uint32(l0)+104)) = base.I64_extend_i32_s(iw - ix)
		iy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+92)) = iy
		af = float64(0)
		goto c
	}
	jq = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if 0 <= jq {
		goto bA
	}
	goto bB
bC:
	gB = bk
	goto bD
bE:
	*(*int32)(unsafe.Add(a, _consts[15])) = 68
	fV = float64(1.7976931348623157e+308)
	af = base.F64_mul(base.F64_mul(base.F64_convert_i32_s(d), fV), fV)
	goto c
bF:
	if 0 <= Q {
		goto bQ
	}
	cU = v
	c5 = bl
	bV = Q
bR:
	gE = c5 + base.I64_extend_i32_u(32-z)
	dS = base.I32_wrap_i64(gE)
	dT = 0
	if dT < dS {
		goto bS
	}
	dU = dT
bT:
	if gE < base.I64_extend_i32_u(o) {
		goto bU
	}
	aU = o
bV:
	if 53 <= uint32(aU) {
		goto bW
	}
	cV = float64(1)
	i = 84 - aU
	if 1024 <= i {
		goto bX
	}
	if -1023 < i {
		aD = cV
		ao = i
		goto g
	}
	fZ = base.F64_mul(cV, float64(2.004168360008973e-292))
	if 4294965304 < uint32(i) {
		goto bY
	}
	dX = -2960
	if uint32(i) <= uint32(dX) {
		goto bZ
	}
	dY = i
b0:
	aD = base.F64_mul(fZ, float64(2.004168360008973e-292))
	ao = dY + 1938
g:
	f0 = base.F64_convert_i32_s(d)
	cW = f0
	cX = base.F64_copysign(base.F64_mul(aD, base.F64_reinterpret_i64(base.I64_extend_i32_u(ao+1023)<<52)), f0)
b1:
	f1 = float64(0)
	dZ = base.B2i32(bV&1 == 0) & (base.B2i32(uint32(aU) < 32) & base.F64_ne(cU, f1))
	if dZ != 0 {
		goto b2
	}
	f2 = cU
b3:
	bg = base.F64_sub(base.F64_add(base.F64_mul(cW, f2), base.F64_add(base.F64_mul(cW, base.F64_convert_i32_u(dZ|bV)), cX)), cX)
	if base.F64_eq(bg, float64(0)) != 0 {
		goto b4
	}
b5:
	j = base.I32_wrap_i64(c5)
	if 1024 <= j {
		goto b6
	}
	if -1023 < j {
		aE = bg
		ap = j
		goto h
	}
	f4 = base.F64_mul(bg, float64(2.004168360008973e-292))
	if 4294965304 < uint32(j) {
		goto b7
	}
	d2 = -2960
	if uint32(j) <= uint32(d2) {
		goto b8
	}
	d3 = j
b9:
	aE = base.F64_mul(f4, float64(2.004168360008973e-292))
	ap = d3 + 1938
h:
	af = base.F64_mul(aE, base.F64_reinterpret_i64(base.I64_extend_i32_u(ap+1023)<<52))
	goto c
bQ:
	aC = v
	gC = bl
	dO = Q
ca:
	dP = dO << 1
	dQ = base.F64_ge(aC, float64(0.5))
	dR = dP | dQ
	if dQ != 0 {
		goto cb
	}
	fW = aC
cc:
	fX = base.F64_add(aC, fW)
	gD = gC - 1
	if 0 <= dP {
		aC = fX
		gC = gD
		dO = dR
		goto ca
	}
	cU = fX
	c5 = gD
	bV = dR
	goto bR
cb:
	fW = base.F64_add(aC, float64(-1))
	goto cc
bS:
	dU = dS
	goto bT
bU:
	aU = dU
	goto bV
bW:
	cW = base.F64_convert_i32_s(d)
	cX = float64(0)
	goto b1
bX:
	fY = base.F64_mul(cV, float64(8.98846567431158e+307))
	if uint32(i) < 2047 {
		goto cd
	}
	dV = 3069
	if uint32(dV) <= uint32(i) {
		goto ce
	}
	dW = i
cf:
	aD = base.F64_mul(fY, float64(8.98846567431158e+307))
	ao = dW - 2046
	goto g
cd:
	aD = fY
	ao = i - 1023
	goto g
ce:
	dW = dV
	goto cf
bY:
	aD = fZ
	ao = i + 969
	goto g
bZ:
	dY = dX
	goto b0
b2:
	f2 = f1
	goto b3
b4:
	*(*int32)(unsafe.Add(a, _consts[15])) = 68
	goto b5
b6:
	f3 = base.F64_mul(bg, float64(8.98846567431158e+307))
	if uint32(j) < 2047 {
		goto cg
	}
	d0 = 3069
	if uint32(d0) <= uint32(j) {
		goto ch
	}
	d1 = j
ci:
	aE = base.F64_mul(f3, float64(8.98846567431158e+307))
	ap = d1 - 2046
	goto h
cg:
	aE = f3
	ap = j - 1023
	goto h
ch:
	d1 = d0
	goto ci
b7:
	aE = f4
	ap = j + 969
	goto h
b8:
	d3 = d2
	goto b9
bb:
	d5 = d4 - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d5
	aV = d5
	goto bc
cj:
	A = aq
	aK = n
	ar = f
	aW = bW
	as = 1
	at = d8
	goto r
a5:
	if aq != 46 {
		goto cj
	}
	bZ = bW
	d9 = 1
	b0 = d8
	goto A
a6:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bY + 1
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	aq = iF
	goto F
aZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b1 + 1
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	b2 = iJ
	goto a0
a1:
	A = b2
	aK = n
	ar = 1
	aW = bZ
	as = d9
	at = b0
	goto r
a3:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b3 + 1
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	b4 = iN
	goto a4
au:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = 0
	i4 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	i5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = base.I64_extend_i32_s(i4 - i5)
	i6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = i6
	c = J
	goto b
x:
	if cg == 0 {
		y = da
		G = ch
		a0 = ci
		dc = db
		ck = cj
		goto av
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = 28
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = 0
	i1 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	i2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = base.I64_extend_i32_s(i1 - i2)
	i3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = i3
	c = J
	goto b
O:
	ju = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if ju < 0 {
		cg = cc
		da = c8
		ch = cd
		ci = ce
		db = c9
		cj = cf
		goto x
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i0 - 1
	cg = cc
	da = c8
	ch = cd
	ci = ce
	db = c9
	cj = cf
	goto x
B:
	au = A
	b5 = iQ
	b6 = eb
	ah = aK
	R = ar
	B = f
	s = f
	ai = n
	S = f
	T = as
P:
	if b5&1 != 0 {
		goto ck
	}
	bm = ai + 1
	if s <= 124 {
		goto cl
	}
	if au == 48 {
		aj = ah
		U = R
		V = B
		W = s
		ak = bm
		X = S
		Y = T
		goto y
	}
	iT = *(*int32)(unsafe.Add(a, uint32(b)+496))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = iT | 1
	aj = ah
	U = R
	V = B
	W = s
	ak = bm
	X = 1116
	Y = T
y:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iU = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if b8 != iU {
		goto cm
	}
	iW = Fn28002(m, l0)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	F = iW
cn:
	b9 = F - 48
	eh = base.B2i32(F == 46)
	if F == 46 {
		au = F
		b5 = eh
		b6 = b9
		ah = aj
		R = U
		B = V
		s = W
		ai = ak
		S = X
		T = Y
		goto P
	}
	if uint32(b9) < 10 {
		au = F
		b5 = eh
		b6 = b9
		ah = aj
		R = U
		B = V
		s = W
		ai = ak
		S = X
		T = Y
		goto P
	}
	ca = F
	gH = aj
	ei = U
	aX = V
	aY = W
	aL = ak
	aZ = X
	cb = Y
	goto ar
ck:
	if R != 0 {
		cc = base.B2i32(T == 0)
		c8 = ah
		cd = B
		ce = s
		c9 = ai
		cf = S
		goto O
	}
	aj = ai
	U = 1
	V = B
	W = s
	ak = ai
	X = S
	Y = T
	goto y
cl:
	if au == 48 {
		goto co
	}
	ec = base.I32_wrap_i64(bm)
cp:
	ed = b + s<<2
	if B != 0 {
		goto cq
	}
	ee = b6
cr:
	*(*int32)(unsafe.Add(a, uint32(ed))) = ee
	ef = 1
	b7 = B + ef
	iS = base.B2i32(b7 == 9)
	if b7 == 9 {
		goto cs
	}
	eg = b7
ct:
	aj = ah
	U = R
	V = eg
	W = iS + s
	ak = bm
	X = ec
	Y = ef
	goto y
co:
	ec = S
	goto cp
cq:
	iR = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = au + iR*10 - 48
	goto cr
cs:
	eg = 0
	goto ct
cm:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b8 + 1
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	F = iV
	goto cn
as:
	bn = gH
	goto at
C:
	ej = 0
	ek = base.B2i32(cb == ej)
	if ca < ej {
		cg = ek
		da = bn
		ch = aX
		ci = aY
		db = aL
		cj = aZ
		goto x
	}
	cc = ek
	c8 = bn
	cd = aX
	ce = aY
	c9 = aL
	cf = aZ
	goto O
aw:
	c = base.F64_copysign(float64(0), base.F64_convert_i32_s(d))
	goto b
s:
	if base.I64_extend_i32_u(int32(uint32(aW)>>1)) < y {
		goto cu
	}
	if y < base.I64_extend_i32_s(z-106) {
		goto cv
	}
	if G != 0 {
		goto cw
	}
	cn = a0
cx:
	C = base.I32_wrap_i64(y)
	if 9 <= ck {
		goto i
	}
	if 17 < y {
		goto i
	}
	if C < ck {
		goto i
	}
	if y == 9 {
		goto cy
	}
	if y <= 8 {
		goto cz
	}
	eB = o + C*-3 + 27
	eC = *(*int32)(unsafe.Add(a, uint32(b)))
	if int32(uint32(eC)>>(uint(eB)%32)) != 0 {
		goto cA
	}
	eD = 0
cB:
	if eD != 0 {
		goto i
	}
	ja = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[49])))
	c = base.F64_mul(base.F64_mul(base.F64_convert_i32_s(d), base.F64_convert_i32_u(eC)), base.F64_convert_i32_s(ja))
	goto b
cu:
	*(*int32)(unsafe.Add(a, _consts[15])) = 68
	f6 = float64(1.7976931348623157e+308)
	c = base.F64_mul(base.F64_mul(base.F64_convert_i32_s(d), f6), f6)
	goto b
cv:
	*(*int32)(unsafe.Add(a, _consts[15])) = 68
	f7 = float64(2.2250738585072014e-308)
	c = base.F64_mul(base.F64_mul(base.F64_convert_i32_s(d), f7), f7)
	goto b
cw:
	if G <= 8 {
		goto cC
	}
cD:
	cn = a0 + 1
	goto cx
cC:
	el = b + a0<<2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = (1 - G) & 7
	if en == 0 {
		goto cE
	}
	eo = em
	ep = G
	eq = en
cF:
	er = 1
	es = ep + er
	et = eo * 10
	eu = eq - er
	if eu != 0 {
		eo = et
		ep = es
		eq = eu
		goto cF
	}
	cm = et
	ev = es
cG:
	if 7 <= uint32(G-2) {
		goto cH
	}
	eA = cm
cI:
	*(*int32)(unsafe.Add(a, uint32(el))) = eA
	goto cD
cE:
	cm = em
	ev = G
	goto cG
cH:
	ew = cm
	ex = ev - 9
cJ:
	ey = ew * 100000000
	ez = ex + 8
	if ez != 0 {
		ew = ey
		ex = ez
		goto cJ
	}
	eA = ey
	goto cI
i:
	co = cn<<2 + b + 4
	eE = cn + 1
cK:
	Z = eE - 1
	eF = co - 4
	jb = *(*int32)(unsafe.Add(a, uint32(co-8)))
	if jb == 0 {
		co = eF
		eE = Z
		goto cK
	}
	eG = 0
	cp = base.I32_rem_s(C, int32(9))
	if cp == eG {
		goto cL
	}
	if y < 0 {
		goto cM
	}
	cq = cp
cN:
	if Z == 0 {
		goto cO
	}
	a1 = 0
	cr = *(*int32)(unsafe.Add(a, uint32((a1-cq)<<2)+uint32(_consts[50])))
	jc = base.I32_div_s(int32(1000000000), cr)
	a2 = b
	cs = a1
	a3 = a1
	eI = a1
	ct = C
cP:
	eJ = *(*int32)(unsafe.Add(a, uint32(a2)))
	eK = base.I32_div_u_s(eJ, cr)
	eL = eK + eI
	*(*int32)(unsafe.Add(a, uint32(a2))) = eL
	eM = base.B2i32(eL == 0) & base.B2i32(cs == a3)
	if eM != 0 {
		goto cQ
	}
	a4 = a3
cR:
	if eM != 0 {
		goto cS
	}
	a5 = ct
cT:
	cu = (eJ - cr*eK) * jc
	eN = cs + 1
	if Z != eN {
		a2 = a2 + 4
		cs = eN
		a3 = a4
		eI = cu
		ct = a5
		goto cP
	}
	if cu == 0 {
		cv = a4
		cw = Z
		cx = a5
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = cu
	cv = a4
	cw = Z + 1
	cx = a5
Q:
	eO = cv
	eP = cw
	eQ = cx - cq + 9
cU:
	aa = eO
	eR = eP
	av = eQ
	eS = eG
cV:
	a6 = eR
	cy = eS
cW:
	if base.B2i32(av < 18) == 0 {
		goto cX
	}
cY:
	t = a6
	eT = a6 + 127
	eU = 0
cZ:
	ab = eT & 127
	eV = b + ab<<2
	jv = int64(*(*uint32)(unsafe.Add(a, uint32(eV))))
	bo = base.I64_extend_i32_u(eU) + jv<<29
	if uint64(bo) < 1000000001 {
		goto c0
	}
	gJ = 1000000000
	gK = base.I64_div_u_s(bo, gJ)
	dd = bo - gK*gJ
	a7 = base.I32_wrap_i64(gK)
c1:
	*(*uint32)(unsafe.Add(a, uint32(eV))) = uint32(dd)
	if dd != 0 {
		goto c2
	}
	eW = ab
c3:
	cz = (t - 1) & 127
	if ab != cz {
		goto c4
	}
	eX = eW
c5:
	if ab == aa {
		goto c6
	}
	eY = eX
c7:
	if ab != aa {
		t = eY
		eT = ab - 1
		eU = a7
		goto cZ
	}
	eZ = cy - 29
	if a7 == 0 {
		a6 = t
		cy = eZ
		goto cW
	}
	cA = (aa - 1) & 127
	if t != cA {
		goto c8
	}
	e0 = 2
	e1 = b + (t+126)&127<<(uint(e0)%32)
	je = *(*int32)(unsafe.Add(a, uint32(e1)))
	jf = *(*int32)(unsafe.Add(a, uint32(b+cz<<(uint(e0)%32))))
	*(*int32)(unsafe.Add(a, uint32(e1))) = je | jf
	e2 = cz
c9:
	*(*int32)(unsafe.Add(a, uint32(b+cA<<2))) = a7
	aa = cA
	eR = e2
	av = av + 9
	eS = eZ
	goto cV
cy:
	i7 = *(*int32)(unsafe.Add(a, uint32(b)))
	c = base.F64_mul(base.F64_convert_i32_s(d), base.F64_convert_i32_u(i7))
	goto b
cz:
	i8 = *(*int32)(unsafe.Add(a, uint32(b)))
	i9 = *(*int32)(unsafe.Add(a, uint32((8-C)<<2)+uint32(_consts[51])))
	c = base.F64_div(base.F64_mul(base.F64_convert_i32_s(d), base.F64_convert_i32_u(i8)), base.F64_convert_i32_s(i9))
	goto b
cA:
	eD = base.B2i32(eB <= 30)
	goto cB
cL:
	eO = 0
	eP = Z
	eQ = C
	goto cU
cM:
	cq = cp + 9
	goto cN
cO:
	eH = 0
	cv = eH
	cw = eH
	cx = C
	goto Q
cQ:
	a4 = (a3 + 1) & 127
	goto cR
cS:
	a5 = ct - 9
	goto cT
da:
	e3 = aa
	e = a6
	e4 = av
	e5 = cy
db:
	cB = 127
	cC = 2
	e6 = 1
	e7 = b + (e-e6)&cB<<(uint(cC)%32)
	cD = (e + e6) & cB
	p = e3
	u = e4
	H = e5
R:
	e8 = p & 127
	if e != e8 {
		goto dc
	}
	if u == 18 {
		fj = p
		fk = H
		goto S
	}
j:
	if 27 < u {
		goto dd
	}
	I = 1
de:
	if p != e {
		goto df
	}
	fh = base.B2i32(u == 18)
	ba = I + H
dg:
	if base.B2i32(uint32(e) < 128) == 0 {
		goto dh
	}
	if u == 18 {
		goto di
	}
k:
	ba = I + ba
	goto dg
T:
	goto da
cX:
	if av != 18 {
		goto T
	}
	jd = *(*int32)(unsafe.Add(a, uint32(b+aa<<2)))
	if 9007198 < uint32(jd) {
		goto T
	}
	goto cY
c0:
	dd = bo
	a7 = 0
	goto c1
c2:
	eW = t
	goto c3
c4:
	eX = t
	goto c5
c6:
	eY = t
	goto c7
c8:
	e2 = t
	goto c9
U:
	fN = (D + 2) & 127
	if bc != fN {
		goto dj
	}
	c0 = L
dk:
	bi = base.F64_sub(base.F64_add(gf, c0), gg)
	if fq&2147483647 <= at-2 {
		aI = bi
		g = ad
		goto V
	}
	cO = base.F64_ge(base.F64_abs(bi), float64(9.007199254740992e+15))
	if cO != 0 {
		goto dl
	}
	c1 = bi
dm:
	cP = cO + ad
	if cP+50 <= at {
		goto dn
	}
do:
	*(*int32)(unsafe.Add(a, _consts[15])) = 68
	aI = c1
	g = cP
V:
	if 1024 <= g {
		goto dp
	}
	if -1023 < g {
		aJ = aI
		aB = g
		goto l
	}
	gk = base.F64_mul(aI, float64(2.004168360008973e-292))
	if 4294965304 < uint32(g) {
		goto dq
	}
	fQ = -2960
	if uint32(g) <= uint32(fQ) {
		goto dr
	}
	fR = g
ds:
	aJ = base.F64_mul(gk, float64(2.004168360008973e-292))
	aB = fR + 1938
l:
	c = base.F64_mul(aJ, base.F64_reinterpret_i64(base.I64_extend_i32_u(aB+1023)<<52))
	goto b
dt:
	cY = float64(1)
	k = 105 - ae
	if 1024 <= k {
		goto du
	}
	if -1023 < k {
		aG = cY
		az = k
		goto m
	}
	f9 = base.F64_mul(cY, float64(2.004168360008973e-292))
	if 4294965304 < uint32(k) {
		goto dv
	}
	fv = -2960
	if uint32(k) <= uint32(fv) {
		goto dw
	}
	fw = k
dx:
	aG = base.F64_mul(f9, float64(2.004168360008973e-292))
	az = fw + 1938
m:
	ga = base.F64_copysign(base.F64_mul(aG, base.F64_reinterpret_i64(base.I64_extend_i32_u(az+1023)<<52)), w)
	cZ = float64(1)
	l = 53 - ae
	if 1024 <= l {
		goto dy
	}
	if -1023 < l {
		aH = cZ
		aA = l
		goto n
	}
	gc = base.F64_mul(cZ, float64(2.004168360008973e-292))
	if 4294965304 < uint32(l) {
		goto dz
	}
	fz = -2960
	if uint32(l) <= uint32(fz) {
		goto dA
	}
	fA = l
dB:
	aH = base.F64_mul(gc, float64(2.004168360008973e-292))
	aA = fA + 1938
n:
	bh = base.F64_mul(aH, base.F64_reinterpret_i64(base.I64_extend_i32_u(aA+1023)<<52))
	aM = base.I64_reinterpret_f64(bh)
	de = aM << 1
	if de == 0 {
		goto W
	}
	if base.F64_ne(bh, bh) != 0 {
		goto W
	}
	al = base.I64_reinterpret_f64(w)
	fB = 2047
	cJ = base.I32_wrap_i64(int64(uint64(al)>>52)) & fB
	if cJ != fB {
		goto dC
	}
W:
	gd = base.F64_mul(w, bh)
	ag = base.F64_div(gd, gd)
o:
	L = ag
	gf = base.F64_add(ga, base.F64_sub(w, ag))
	gg = ga
	goto U
dD:
	if ac != cD {
		goto dE
	}
	jl = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = jl | 1
	p = ac
	u = aw
	H = cF
	goto R
p:
	fn = (D + 1) & 127
	if ax == fn {
		goto dF
	}
	bc = ax
dG:
	jj = *(*int32)(unsafe.Add(a, uint32(b+fn<<2)))
	aF = base.F64_convert_i32_s(d)
	w = base.F64_mul(base.F64_add(base.F64_mul(base.F64_convert_i32_u(bb), float64(1e+09)), base.F64_convert_i32_u(jj)), aF)
	fq = ad + 53
	ay = fq - z
	fr = 0
	if fr < ay {
		goto dH
	}
	fs = fr
dI:
	jk = base.B2i32(ay < o)
	if ay < o {
		goto dJ
	}
	ae = o
dK:
	if uint32(ae) <= 52 {
		goto dt
	}
	L = float64(0)
	gf = w
	gg = J
	goto U
S:
	fl = (e + 1) & 127
	fm = 2
	*(*int32)(unsafe.Add(a, uint32(b+fl<<(uint(fm)%32)-4))) = 0
	ji = *(*int32)(unsafe.Add(a, uint32(b+e<<(uint(fm)%32))))
	bb = ji
	ax = fl
	D = fj
	ad = fk
	goto p
dc:
	cE = *(*int32)(unsafe.Add(a, uint32(b+e8<<2)))
	if uint32(cE) < 9007199 {
		goto X
	}
	if cE != 9007199 {
		goto j
	}
	e9 = (p + 1) & 127
	if e9 == e {
		goto X
	}
	jg = *(*int32)(unsafe.Add(a, uint32(b+e9<<2)))
	if 254740991 < uint32(jg) {
		goto j
	}
	if u != 18 {
		goto j
	}
	bb = 9007199
	ax = e
	D = p
	ad = H
	goto p
X:
	if u != 18 {
		goto j
	}
	bb = cE
	ax = e
	D = p
	ad = H
	goto p
dd:
	I = 9
	goto de
df:
	cF = I + H
	fa = -1
	a8 = p
	fb = 0
	a9 = p
	cG = u
dL:
	fc = b + a8<<2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = int32(uint32(fd)>>(uint(I)%32)) + fb
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe
	ff = base.B2i32(fe == 0) & base.B2i32(a8 == a9)
	if ff != 0 {
		goto dM
	}
	ac = a9
dN:
	if ff != 0 {
		goto dO
	}
	aw = cG
dP:
	cH = int32(int64(fa<<(uint(I)%32))^int64(fa)) & fd * int32(base.Ui32(int32(1000000000))>>(uint(I)%32))
	fg = (a8 + 1) & 127
	if fg != e {
		a8 = fg
		fb = cH
		a9 = ac
		cG = aw
		goto dL
	}
	if cH != 0 {
		goto dD
	}
	p = ac
	u = aw
	H = cF
	goto R
dM:
	ac = (a9 + 1) & 127
	goto dN
dO:
	aw = cG - 9
	goto dP
di:
	fj = e
	fk = ba
	goto S
dh:
	cI = *(*int32)(unsafe.Add(a, uint32(b+e&cB<<(uint(cC)%32))))
	if 9007199 <= uint32(cI) {
		goto dQ
	}
	if fh == 0 {
		goto k
	}
	fi = cI
dR:
	bb = fi
	ax = e
	D = e
	ad = ba
	goto p
dQ:
	if cI != 9007199 {
		goto k
	}
	jh = *(*int32)(unsafe.Add(a, uint32(b+cD<<(uint(cC)%32))))
	if 254740991 < uint32(jh) {
		goto k
	}
	if fh == 0 {
		goto k
	}
	fi = 9007199
	goto dR
dF:
	fo = 2
	fp = (D + fo) & 127
	*(*int32)(unsafe.Add(a, uint32(b+fp<<(uint(fo)%32)-4))) = 0
	bc = fp
	goto dG
dH:
	fs = ay
	goto dI
dJ:
	ae = fs
	goto dK
dE:
	*(*int32)(unsafe.Add(a, uint32(b+e<<2))) = cH
	e3 = ac
	e = cD
	e4 = aw
	e5 = cF
	goto db
du:
	f8 = base.F64_mul(cY, float64(8.98846567431158e+307))
	if uint32(k) < 2047 {
		goto dS
	}
	ft = 3069
	if uint32(ft) <= uint32(k) {
		goto dT
	}
	fu = k
dU:
	aG = base.F64_mul(f8, float64(8.98846567431158e+307))
	az = fu - 2046
	goto m
dS:
	aG = f8
	az = k - 1023
	goto m
dT:
	fu = ft
	goto dU
dv:
	aG = f9
	az = k + 969
	goto m
dw:
	fw = fv
	goto dx
dy:
	gb = base.F64_mul(cZ, float64(8.98846567431158e+307))
	if uint32(l) < 2047 {
		goto dV
	}
	fx = 3069
	if uint32(fx) <= uint32(l) {
		goto dW
	}
	fy = l
dX:
	aH = base.F64_mul(gb, float64(8.98846567431158e+307))
	aA = fy - 2046
	goto n
dV:
	aH = gb
	aA = l - 1023
	goto n
dW:
	fy = fx
	goto dX
dz:
	aH = gc
	aA = l + 969
	goto n
dA:
	fA = fz
	goto dB
dC:
	gL = al << 1
	if uint64(gL) <= uint64(de) {
		goto dY
	}
	fC = base.I32_wrap_i64(int64(uint64(aM)>>52)) & 2047
	if cJ == 0 {
		goto dZ
	}
	bd = cJ
	df = al&4503599627370495 | 4503599627370496
d0:
	if fC == 0 {
		goto d1
	}
	be = fC
	dg = aM&4503599627370495 | 4503599627370496
d2:
	if be < bd {
		goto d3
	}
	dj = df
	cM = bd
d4:
	dk = dj - dg
	if dk < 0 {
		bp = dj
		goto Y
	}
	if dk != 0 {
		bp = dk
		goto Y
	}
	ag = base.F64_mul(w, float64(0))
	goto o
dY:
	if de == gL {
		goto d5
	}
	ge = w
d6:
	ag = ge
	goto o
d5:
	ge = base.F64_mul(w, float64(0))
	goto d6
dZ:
	fD = 0
	gM = al << 12
	if 0 <= gM {
		goto d7
	}
	cK = fD
d8:
	bd = cK
	df = al << (uint(base.I64_extend_i32_u(1-cK)) % 64)
	goto d0
d7:
	gN = gM
	fE = fD
d9:
	fF = fE - 1
	gO = gN << 1
	if 0 <= gO {
		gN = gO
		fE = fF
		goto d9
	}
	cK = fF
	goto d8
d1:
	fG = 0
	gP = aM << 12
	if 0 <= gP {
		goto ea
	}
	cL = fG
eb:
	be = cL
	dg = aM << (uint(base.I64_extend_i32_u(1-cL)) % 64)
	goto d2
ea:
	gQ = gP
	fH = fG
ec:
	fI = fH - 1
	gR = gQ << 1
	if 0 <= gR {
		gQ = gR
		fH = fI
		goto ec
	}
	cL = fI
	goto eb
d3:
	dh = df
	fJ = bd
ed:
	di = dh - dg
	if di < 0 {
		gS = dh
		goto Z
	}
	if di != 0 {
		gS = di
		goto Z
	}
	ag = base.F64_mul(w, float64(0))
	goto o
ee:
	dj = gT
	cM = be
	goto d4
Z:
	gT = gS << 1
	fK = fJ - 1
	if be < fK {
		dh = gT
		fJ = fK
		goto ed
	}
	goto ee
Y:
	if uint64(bp) <= 4503599627370495 {
		goto ef
	}
	dm = bp
	bf = cM
eg:
	if 0 < bf {
		goto eh
	}
	gV = int64(uint64(dm) >> (uint(base.I64_extend_i32_u(1-bf)) % 64))
ei:
	ag = base.F64_reinterpret_i64(gV | al&int64(-9223372036854775807-1))
	goto o
ef:
	dl = bp
	fL = cM
ej:
	fM = fL - 1
	gU = dl << 1
	if uint64(dl) < 2251799813685248 {
		dl = gU
		fL = fM
		goto ej
	}
	dm = gU
	bf = fM
	goto eg
eh:
	gV = dm - 4503599627370496 | base.I64_extend_i32_u(bf)<<52
	goto ei
dj:
	cN = *(*int32)(unsafe.Add(a, uint32(b+fN<<2)))
	if uint32(cN) <= 499999999 {
		goto ek
	}
	if cN != 500000000 {
		goto el
	}
	if bc == (D+3)&127 {
		goto em
	}
	x = base.F64_add(base.F64_mul(aF, float64(0.75)), L)
q:
	if base.F64_ne(base.F64_sub(x, base.F64_trunc(x)), float64(0)) != 0 {
		goto en
	}
	gh = base.F64_add(x, float64(1))
eo:
	if 51 < uint32(ae) {
		goto ep
	}
	gi = gh
eq:
	c0 = gi
	goto dk
ek:
	if cN == 0 {
		goto er
	}
es:
	x = base.F64_add(base.F64_mul(aF, float64(0.25)), L)
	goto q
er:
	if (D+3)&127 == bc {
		x = L
		goto q
	}
	goto es
el:
	x = base.F64_add(base.F64_mul(aF, float64(0.75)), L)
	goto q
em:
	x = base.F64_add(base.F64_mul(aF, float64(0.5)), L)
	goto q
en:
	gh = x
	goto eo
ep:
	gi = x
	goto eq
dl:
	c1 = base.F64_mul(bi, float64(0.5))
	goto dm
dn:
	if jk&(cO^-1|base.B2i32(ay != ae))&base.F64_ne(c0, float64(0)) == 0 {
		aI = c1
		g = cP
		goto V
	}
	goto do
dp:
	gj = base.F64_mul(aI, float64(8.98846567431158e+307))
	if uint32(g) < 2047 {
		goto et
	}
	fO = 3069
	if uint32(fO) <= uint32(g) {
		goto eu
	}
	fP = g
ev:
	aJ = base.F64_mul(gj, float64(8.98846567431158e+307))
	aB = fP - 2046
	goto l
et:
	aJ = gj
	aB = g - 1023
	goto l
eu:
	fP = fO
	goto ev
dq:
	aJ = gk
	aB = g + 969
	goto l
dr:
	fR = fQ
	goto ds
}
