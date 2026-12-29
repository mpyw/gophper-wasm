//go:build !arm64 && !amd64

package p33

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p32"
	"unsafe"
)

func Fn1754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, jL, d, jM, jN, jO, eF, eG, jP, jQ, a7, eH, eI, jR, jS, jT int32
	var b4, a8, eJ, jU, a9, eK, jV, h, eL, b5, b6, eM, eN, eO, eP, eQ int32
	var eR, eS, jW, eT, b7, b8, b9, eU, eV, eW, eX, eY, eZ, e0, e1, e2 int32
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, G, ca int32
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, cu, cv, Q, R, D, fh, fi, cw, fj, ba, jX, jY, jZ int32
	var j0, fk, fl, j1, j2, j3, j4, j5, j6, j7, fm, fn, fo, cx, at, cy int32
	var aK, fp, cz, fq, fr, bb, bc, fs, ft, j8, fu, fv, cA, au, cB, aL int32
	var fw, cC, fx, fy, bd, be, fz, fA, j9, fB, fC, fD, ka, kb, fE, K int32
	var fF, kc, kd, ke, kf, cD, fG, kg, kh, fH, ki, av, bf, cE, bg, L int32
	var fI, fJ, fK, kj, cF, cG, fL, fM, kk, kl, fN, fO, km, kn, fP, S int32
	var fQ, ko, kp, kq, kr, cH, ks, kt, fR, ku, aw, bh, cI, fS, cJ, ae int32
	var kv, aM, fT, fU, fV, fW, cK, N, cL, y, T, af, fX, cM, bi, kw int32
	var fY, fZ, f0, cN, f1, f2, f3, ax, ag, ah, ai, cO, cP, cQ, kx, ky int32
	var f4, f5, f6, kz, kA, f7, r, f8, kB, kC, kD, kE, cR, kF, kG, f9 int32
	var kH, ay, bj, cS, ga, aj, gb, gc, cT, kI, cU, bk, bl, cV, cW, ak int32
	var bm, bn, gd, ge, gf, cX, bo, gg, bp, gh, gi, gj, cY, bq, br, gk int32
	var gl, gm, gn, kJ, kK, gp, aN, al, gq, kL, kM, kN, kO, cZ, kP, kQ int32
	var gr, kR, az, bs, c0, kS, b, c1, kT, kU, kV, c2, kW, s, kX, q int32
	var kY, bt, gs, kZ, c3, U, c4, k0, k1, gt, gu, gv, k2, aO, k3, k4 int32
	var gw, k5, k6, k7, k8, k9, la, lb, bu, z, V, O, gx, am, o, aA int32
	var aB, an, lc, ld, le, lf, ao, gy, gz, lg, lh, gA, bv, gB, c5, li int32
	var gC, bw, c6, c7, gD, lj, gE, c8, gF, lk, W, c9, ll, lm, gG, gH int32
	var gI, ln, aP, lo, lp, lq, gJ, gK, bx, X, lr, by, ls, lt, gL, da int32
	var db, gM, gN, dc, gO, lu, Y, dd, lv, lw, gP, gQ, gR, lx, aQ, ly int32
	var lz, lA, de, aR, gS, df, lB, gT, lC, gU, dg, gV, lD, Z, dh, lE int32
	var lF, gW, gX, gY, lG, aS, lH, lI, lJ, gZ, g0, g1, bz, di, lK, g2 int32
	var aT, lL, lM, lN, lO, aU, bA, dj, dk, aa, dl, bB, aV, lP, dm, dn int32
	var g3, lQ, g4, bC, aC, do, lR, g5, bD, bE, lS, g6, lT, g7, dp, g8 int32
	var lU, ab, dq, lV, lW, g9, ha, hb, lX, aW, lY, lZ, l5, l6, hc, hd int32
	var l7, l8, he, hf, l9, ma, bF, dr, aD, bG, ds, hg, bH, mb, dt, du int32
	var hh, mc, hi, bI, ap, aX, dv, dw, md, hj, aE, me, hk, bJ, dx, hl int32
	var hm, dy, hn, mf, ac, dz, mg, mh, ho, hp, hq, mi, aY, mj, mk, ml int32
	var mm, mn, mo, j, dA, hr, mp, n, hs, mq, ht, mr, hu, ms, hv, mt int32
	var hw, mu, hx, mv, hy, hz, hA, mw, hB, mx, hC, my, hD, mz, hE, hF int32
	var mA, mB, hG, mC, mD, mE, aZ, bK, bL, hH, dB, dC, mF, dD, dE, mG int32
	var hI, dF, mH, dG, hJ, mI, mJ, mK, mL, hK, hL, mM, mN, mO, mP, dH int32
	var hM, mQ, mR, hN, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3 int32
	var m4, m5, m6, m7, hO, m8, aF, dI, m9, dJ, hP, na, H, nb, hQ, dK int32
	var dL, hR, hS, hT, hU, hV, hW, dM, dN, hX, hY, hZ, h0, h1, h2, dO int32
	var dP, h3, h4, h5, h6, h7, h8, h9, dQ, dR, ia, ib, ic, id, ie, ig int32
	var dS, dT, ih, ii, ij, ik, il, im, dU, dV, in, io, ip, iq, ir, is int32
	var dW, dX, it, iu, iv, iw, ix, iy, dY, dZ, iz, iA, iB, iC, iD, iE int32
	var d0, d1, iF, iG, iH, iI, iJ, iK, iL, nc, I, iM, nd, ne, nf, ng int32
	var nh, ni, a0, a1, nj, nk, iN, nl, nm, d2, nn, no, np, nq, iO, nr int32
	var ns, iP, nt, nu, nv, nw, nx, A, iQ, ny, nz, nA, nB, d3, nC, nD int32
	var iR, nE, c, aG, bM, d4, d5, B, bN, nF, iS, nG, nH, nI, nJ, d6 int32
	var nK, nL, iT, nM, d7, d8, iU, iV, t, nN, k, d9, bO, nO, bP, nP int32
	var iW, iX, iY, bQ, iZ, nQ, nR, i0, aH, nS, i1, nT, E, ea, i2, a2 int32
	var nU, eb, nV, i3, i4, i5, bR, ec, v, nW, nX, aI, p, ad, i6, C int32
	var nY, nZ, n0, n1, ed, n2, n3, n4, ee, n5, n6, ef, n7, n8, eg, n9 int32
	var oa, eh, ob, oc, ei, i7, od, oe, ej, of, ek, og, i8, el, i, l int32
	var em, i9, ja, a3, aq, jb, en, eo, bS, jc, jd, ep, eq, je, er, jf int32
	var ar, jg, es, et, eu, jh, ji, oh, bT, jj, jk, ev, ew, ex, jl, jm int32
	var jn, jo, jp, ey, as, a4, a5, bU, jq, oi, jr, oj, ok, ol, om, on int32
	var js, oo, op, oq, or, os, ot, bV, ou, ov, ow, ox, oy, oz, oA, oB int32
	var jt, a6, ju, oC, oD, oE, oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO int32
	var oP, oQ, oR, oS, oT, oU, oV, oW, oX, oY, oZ, f, g, jv, jw, o0 int32
	var aJ, bW, o1, o2, o3, o4, o5, o6, J, ez, eA, P, bX, jx, o7, o8 int32
	var jy, o9, pa, jz, jA, pb, pc, jB, pd, pe, jC, eB, w, x, F, u int32
	var eC, jD, jE, pf, pg, jF, ph, pi, jG, jH, pj, pk, pl, jI, eD, pm int32
	var pn, jJ int32
	var po, eE, pp, bY, pq, pr, ps, pt, pu, pv, pw, px, py, pz, bZ, pA int64
	var b0, pB, b1, pC, b2, pD, b3, pE, pF, pG, pH, pI, pJ, pK, pL, pM int64
	var pN, pO, pP, jK, pQ, pR, pS int64
	_, _, _, _, _, _, _ = kd, kp, kC, kM, nz, nH, o5
	e = 0
	jL = m.G0
	d = jL - 352
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+348)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = 8400119
	*(*int32)(unsafe.Add(a, uint32(d)+340)) = e
	if l1 != 0 {
		goto aU
	}
	eG = -1
aV:
	Fn1737(m, d+160, eG, l2, l3, l4)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(d)+192))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = jQ
	switch l4 {
	case 0:
		J = l0
		ez = 8392109
		eA = l4
		P = d
		goto E
	case 1:
		goto aW
	default:
	}
	a7 = 0
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if eH&2097152 == a7 {
		goto aX
	}
	b4 = eH
	a8 = e
aY:
	if b4&8192 != 0 {
		goto aZ
	}
	eJ = d + 160
	jU = m.G0
	a9 = jU - 16
	m.G0 = a9
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if eK&16779264 != 0 {
		K = e
		goto k
	}
	jV = *(*int32)(unsafe.Add(a, uint32(eJ)+156))
	if uint32(jV) < 512 {
		K = e
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(eJ)+152))
	eL = 0
	b5 = Fn28008(m, h, eL, 100)
	a = m.M
	if b5 == eL {
		goto F
	}
	if uint32(b5) < uint32(h+8) {
		goto F
	}
	po = *(*int64)(unsafe.Add(a, uint32(b5-7)))
	if po != 13842196066232111 {
		goto F
	}
	K = 0
k:
	m.G0 = a9 + 16
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if fF&1 != 0 {
		goto a0
	}
	cD = fF
a1:
	if K == 0 {
		goto a2
	}
	if cD&32 == 0 {
		w = l0
		x = a7
		F = K
		u = d
		goto d
	}
	fG = 0
	kg = Fn1750(m, l0, 9299369, fG)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	if kg == -1 {
		goto a3
	}
	fH = fG
a4:
	ki = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	av = fH
	bf = ki
	cE = K
ae:
	if bf&4194304 != 0 {
		aw = av
		bh = bf
		cI = cE
		goto af
	}
	bg = m.G0
	L = bg + -64
	m.G0 = L
	fI = d + 160
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+152))
	*(*int32)(unsafe.Add(a, uint32(L)+60)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if fK&16779264 != 0 {
		goto a5
	}
	kj = *(*int32)(unsafe.Add(a, uint32(fI)+156))
	eE = 0
	*(*int64)(unsafe.Add(a, uint32(L)+48)) = eE
	*(*int64)(unsafe.Add(a, uint32(L)+40)) = eE
	*(*int64)(unsafe.Add(a, uint32(L)+32)) = eE
	cF = 0
	cG = Fn1764(m, bg+-4, fJ+kj, bg+-32, cF)
	a = m.M
	if cG == cF {
		S = cF
		goto r
	}
	fL = fK & 1040
	if fL != 0 {
		goto a6
	}
	if cG == 1 {
		goto a7
	}
	fO = 9294770
a8:
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = fO
	km = Fn1750(m, l0, 8997906, bg+-48)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	if km == -1 {
		goto a9
	}
	fP = 1
ba:
	S = fP
r:
	m.G0 = L - -64
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if fQ&1 != 0 {
		goto bb
	}
	cH = fQ
bc:
	if S == 0 {
		goto bd
	}
	if cH&32 == 0 {
		w = l0
		x = av
		F = S
		u = d
		goto d
	}
	ks = Fn1750(m, l0, 9299369, 0)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	if ks == -1 {
		goto be
	}
	fR = av
bf:
	ku = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aw = fR
	bh = ku
	cI = S
af:
	if bh&524288 != 0 {
		ay = aw
		bj = bh
		cS = cI
		goto ag
	}
	fS = d + 160
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+348))
	ae = 0
	kv = m.G0
	aM = kv - 16
	m.G0 = aM
	if a8 == ae {
		r = ae
		goto c
	}
	fT = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if fT&16779264 != 0 {
		r = ae
		goto c
	}
	fU = *(*int32)(unsafe.Add(a, uint32(fS)+156))
	if fU == 0 {
		r = ae
		goto c
	}
	fV = fT & 1040
	fW = *(*int32)(unsafe.Add(a, uint32(fS)+152))
	cK = fW + fU
	N = ae
	cL = fW
	y = ae
	T = ae
bg:
	af = cL + 1
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	switch fX - 34 {
	case 0:
		goto bh
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		ax = N
		ag = af
		ah = y
		ai = T
		goto l
	case 10:
		goto bi
	default:
	}
	if fX == 10 {
		goto bj
	}
	ax = N
	ag = af
	ah = y
	ai = T
l:
	if uint32(ag) < uint32(cK) {
		N = ax
		cL = ag
		y = ah
		T = ai
		goto bg
	}
	cO = ah
	cP = ai
ah:
	cQ = 0
	if cO == cQ {
		r = cQ
		goto c
	}
	if uint32(cP) < 2 {
		r = cQ
		goto c
	}
bk:
	if fV != 0 {
		goto bl
	}
	if cJ != 0 {
		goto bm
	}
	f5 = 9357320
bn:
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = f5
	if cJ != 0 {
		goto bo
	}
	f6 = 9357320
bp:
	*(*int32)(unsafe.Add(a, uint32(aM))) = f6
	kz = Fn1750(m, l0, 8433475, aM)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	if kz == -1 {
		goto bq
	}
	f7 = 1
br:
	r = f7
c:
	m.G0 = aM + 16
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f8&1 != 0 {
		goto bs
	}
	cR = f8
bt:
	if r == 0 {
		goto bu
	}
	if cR&32 == 0 {
		w = l0
		x = aw
		F = r
		u = d
		goto d
	}
	kF = Fn1750(m, l0, 9299369, 0)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	if kF == -1 {
		goto bv
	}
	f9 = aw
bw:
	kH = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ay = f9
	bj = kH
	cS = r
ag:
	if bj&8388608 != 0 {
		az = ay
		bs = bj
		c0 = cS
		goto ai
	}
	ga = d + 160
	aj = 0
	gb = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if gb&16779264 != 0 {
		al = aj
		goto G
	}
	gc = gb & 1040
	cT = *(*int32)(unsafe.Add(a, uint32(ga)+152))
	kI = *(*int32)(unsafe.Add(a, uint32(ga)+156))
	cU = cT + kI
	bk = cT
	bl = aj
	cV = aj
bx:
	if cU-bk < 4 {
		bq = bk
		br = cV
		goto H
	}
	cW = bk
	ak = cV
by:
	bm = cW + 4
	bn = *(*int32)(unsafe.Add(a, uint32(cW)))
	if bn != -1 {
		goto bz
	}
	if bl|ak != 0 {
		bq = bm
		br = ak
		goto H
	}
	cX = -1
bA:
	bo = cX + bm
	if cU-bo < 4 {
		bq = bo
		br = ak
		goto H
	}
	gg = -1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if bp == gg {
		goto bB
	}
	gh = bp&16777215 + bp&1
	gi = base.B2i32(bp&251658240 == 0)
bC:
	if gi == 0 {
		aN = aj
		goto s
	}
	if cX != gh {
		aN = aj
		goto s
	}
	gj = ak + 1
	cY = bo + 4
	if 3 < cU-cY {
		cW = cY
		ak = gj
		goto by
	}
	bq = cY
	br = gj
H:
	gk = bl
	gl = bq
	gm = br
bD:
	if gl-cT == gk<<2 {
		aN = aj
		goto s
	}
	if gm == 0 {
		aN = aj
		goto s
	}
	if gc == 1024 {
		al = 1
		goto G
	}
	if gc != 0 {
		goto bE
	}
	gn = 8998869
bF:
	kJ = Fn1750(m, l0, gn, 0)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	if kJ == -1 {
		goto bG
	}
	gp = 1
bH:
	aN = gp
s:
	al = aN
G:
	gq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if gq&1 != 0 {
		goto bI
	}
	cZ = gq
bJ:
	if al == 0 {
		goto bK
	}
	if cZ&32 == 0 {
		w = l0
		x = ay
		F = al
		u = d
		goto d
	}
	kP = Fn1750(m, l0, 9299369, 0)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	if kP == -1 {
		goto bL
	}
	gr = ay
bM:
	kR = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	az = gr
	bs = kR
	c0 = al
ai:
	if bs&262144 != 0 {
		c = l0
		aG = az
		bM = bs
		d4 = c0
		d5 = l4
		B = d
		goto aj
	}
	kS = m.G0
	b = kS - 608
	m.G0 = b
	c1 = d + 160
	kT = *(*int32)(unsafe.Add(a, uint32(c1)))
	kU = *(*int32)(unsafe.Add(a, uint32(c1)+152))
	kV = *(*int32)(unsafe.Add(a, uint32(c1)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = kV
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = kU
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = kT
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c2
	kW = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if kW&16779264 != 0 {
		A = c2
		goto g
	}
	s = b + 80
	kX = m.G0
	q = kX - 512
	m.G0 = q
	kY = 1
	*(*uint8)(unsafe.Add(a, _consts[0])) = uint8(kY)
	bt = b + 596
	gs = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if gs == 0 {
		goto ak
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if uint32(kZ) < 512 {
		goto ak
	}
	base.MemoryCopy(m, q, gs, int32(512))
bN:
	pq = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(s))) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = ps
	k6 = int32(*(*uint16)(unsafe.Add(a, uint32(q)+24)))
	*(*uint16)(unsafe.Add(a, uint32(s)+24)) = uint16(k6)
	pt = *(*int64)(unsafe.Add(a, uint32(q)+26))
	*(*int64)(unsafe.Add(a, uint32(s)+26)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(q)+34))
	*(*int64)(unsafe.Add(a, uint32(s)+34)) = pu
	k7 = int32(*(*uint16)(unsafe.Add(a, uint32(q)+42)))
	*(*uint16)(unsafe.Add(a, uint32(s)+42)) = uint16(k7)
	pv = *(*int64)(unsafe.Add(a, uint32(q)+44))
	*(*int64)(unsafe.Add(a, uint32(s)+44)) = pv
	k8 = *(*int32)(unsafe.Add(a, uint32(q)+52))
	*(*int32)(unsafe.Add(a, uint32(s)+52)) = k8
	k9 = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(s)+56)) = k9
	pw = *(*int64)(unsafe.Add(a, uint32(q)+60))
	*(*int64)(unsafe.Add(a, uint32(s)+60)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(q)+68))
	*(*int64)(unsafe.Add(a, uint32(s)+68)) = px
	base.MemoryCopy(m, b+156, q+76, int32(436))
	py = *(*int64)(unsafe.Add(a, uint32(s)))
	if py != -2226271756974174256 {
		goto I
	}
	la = int32(*(*uint16)(unsafe.Add(a, uint32(s)+30)))
	if 20 < uint32(la) {
		goto I
	}
	lb = int32(*(*uint16)(unsafe.Add(a, uint32(s)+32)))
	if uint32(lb) < 21 {
		bu = 0
		goto J
	}
I:
	*(*int32)(unsafe.Add(a, _consts[1])) = 28
	bu = -1
J:
	m.G0 = q + 512
	if bu == -1 {
		A = c2
		goto g
	}
	z = b + 596
	V = b + 72
	O = b + 80
	gx = 1
	am = int32(*(*uint16)(unsafe.Add(a, uint32(O)+30)))
	o = gx << (uint(am) % 32)
	aA = int32(uint32(o)>>2) - gx
	aB = b + 168
	an = 3
bO:
	lc = *(*int32)(unsafe.Add(a, uint32(aB-12)))
	if lc != -1 {
		goto bP
	}
	ao = an - 3
t:
	if aA != 0 {
		goto bQ
	}
	if uint32(int32(base.Ui32(int32(67108863))>>(uint(am)%32))) < uint32(ao) {
		goto K
	}
	lh = *(*int32)(unsafe.Add(a, uint32(O)+72))
	gA = lh
bR:
	bv = gA*aA + ao
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = bv
	if uint32(int32(base.Ui32(int32(16777216))>>(uint(am)%32))) < uint32(bv) {
		goto bS
	}
	gB = 0
	c5 = Fn9504(m, bv, o, gB)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	if c5 == 0 {
		goto bT
	}
	gC = bv << (uint(am) % 32)
	if gC != 0 {
		goto bU
	}
bV:
	*(*int32)(unsafe.Add(a, uint32(V))) = c5
	bw = gB
	c6 = b + 156
bW:
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if c7 < 0 {
		goto bX
	}
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(O)+30)))
	if uint32(int32(base.Ui32(int32(-1))>>(uint(gD)%32))) < uint32(c7) {
		goto m
	}
	lj = *(*int32)(unsafe.Add(a, uint32(V)))
	gE = int32(int64(lj) + int64(bw<<(uint(am)%32)))
	c8 = (c7 + 1) << (uint(gD) % 32)
	gF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if gF == 0 {
		goto al
	}
	lk = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(lk) < uint32(int32(int64(c8)+int64(o))) {
		goto al
	}
	if o == 0 {
		goto am
	}
	base.MemoryCopy(m, gE, int32(int64(c8)+int64(gF)), o)
am:
	gJ = 109
	gK = bw + 1
	if gK != gJ {
		bw = gK
		c6 = c6 + 4
		goto bW
	}
	bx = gJ
bY:
	X = Fn9504(m, 1, o, 0)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	if X == 0 {
		goto m
	}
	by = 0
	ls = base.B2i32(o == by)
	if ls == by {
		goto bZ
	}
b0:
	lt = *(*int32)(unsafe.Add(a, uint32(O)+72))
	if lt == 0 {
		aT = bx
		goto n
	}
	gL = *(*int32)(unsafe.Add(a, uint32(O)+68))
	if gL < 0 {
		aT = bx
		goto n
	}
	da = gL
	db = bx
	gM = 0
b1:
	gN = int32(*(*uint16)(unsafe.Add(a, uint32(O)+30)))
	if uint32(int32(base.Ui32(int32(-1))>>(uint(gN)%32))) < uint32(da) {
		goto i
	}
	dc = (da + 1) << (uint(gN) % 32)
	gO = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if gO == 0 {
		goto an
	}
	lu = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(lu) < uint32(int32(int64(dc)+int64(o))) {
		goto an
	}
	if o == by {
		goto ao
	}
	base.MemoryCopy(m, X, int32(int64(dc)+int64(gO)), o)
ao:
	if aA != 0 {
		goto b2
	}
	bz = db
b3:
	di = gM + 1
	lK = *(*int32)(unsafe.Add(a, uint32(O)+72))
	if uint32(lK) <= uint32(di) {
		aT = bz
		goto n
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(X+aA<<2)))
	if g2 < 0 {
		aT = bz
		goto n
	}
	if di != 10000 {
		da = g2
		db = bz
		gM = di
		goto b1
	}
L:
	*(*int32)(unsafe.Add(a, _consts[1])) = 28
i:
	Fn9443(m, X)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
m:
	lN = *(*int32)(unsafe.Add(a, uint32(V)))
	Fn9443(m, lN)
	a = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	aU = -1
u:
	if aU == -1 {
		goto b4
	}
	bA = b + 596
	dj = b + 72
	dk = 0
	aa = b - -64
	*(*int32)(unsafe.Add(a, uint32(aa))) = dk
	dl = b + 80
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(dl)+30)))
	aV = *(*int32)(unsafe.Add(a, uint32(dl)+60))
	if aV != -2 {
		goto b5
	}
	bC = dk
b6:
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = bC
	aC = int32(1) << (uint(bB) % 32)
	do = Fn9504(m, bC, aC, 0)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	if do == 0 {
		goto b7
	}
	g5 = bC << (uint(bB) % 32)
	if g5 != 0 {
		goto b8
	}
b9:
	*(*int32)(unsafe.Add(a, uint32(aa))) = do
	if aV < 0 {
		he = 0
		goto ap
	}
	bD = aV
	bE = 0
ca:
	lS = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if uint32(lS) <= uint32(bE) {
		goto M
	}
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(dl)+30)))
	if uint32(int32(base.Ui32(int32(-1))>>(uint(g6)%32))) < uint32(bD) {
		goto j
	}
	lT = *(*int32)(unsafe.Add(a, uint32(aa)))
	g7 = int32(int64(lT) + int64(bE<<(uint(bB)%32)))
	dp = (bD + 1) << (uint(g6) % 32)
	g8 = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if g8 == 0 {
		goto aq
	}
	lU = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if uint32(lU) < uint32(int32(int64(aC)+int64(dp))) {
		goto aq
	}
	if aC == 0 {
		goto ar
	}
	base.MemoryCopy(m, g7, int32(int64(dp)+int64(g8)), aC)
ar:
	l6 = *(*int32)(unsafe.Add(a, uint32(dj)))
	hc = *(*int32)(unsafe.Add(a, uint32(l6+bD<<2)))
	if 0 <= hc {
		goto cb
	}
	hf = 0
cc:
	if hf == -1 {
		goto cd
	}
	bF = b + 596
	dr = b + 72
	aD = b + 24
	bG = 0
	ds = b + 80
	hg = int32(*(*uint16)(unsafe.Add(a, uint32(ds)+30)))
	bH = *(*int32)(unsafe.Add(a, uint32(ds)+48))
	if bH != -2 {
		goto ce
	}
	bI = bG
cf:
	ap = int32(1) << (uint(hg) % 32)
	aX = int32(uint32(ap) >> 7)
	dv = bI * aX
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = dv
	dw = Fn9504(m, dv, 136, 0)
	a = m.M
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	if dw == 0 {
		goto cg
	}
	hj = dv * 136
	if hj != 0 {
		goto ch
	}
ci:
	*(*int32)(unsafe.Add(a, uint32(aD))) = dw
	aE = Fn9502(m, ap)
	a = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	if aE != 0 {
		goto cj
	}
	mD = *(*int32)(unsafe.Add(a, uint32(aD)))
	Fn9443(m, mD)
	a = m.M
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	aZ = -1
v:
	if aZ == -1 {
		goto ck
	}
	bK = b + 48
	bL = 0
	hH = b + 16
	*(*int32)(unsafe.Add(a, uint32(hH))) = bL
	dB = b + 24
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	if dC == bL {
		dF = bL
		goto as
	}
	mF = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = mF + 66
	dE = bL
cl:
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	if mG == 5 {
		dF = dE
		goto as
	}
	hI = dE + 1
	if dC != hI {
		dD = dD + 136
		dE = hI
		goto cl
	}
at:
	jK = 0
	*(*int64)(unsafe.Add(a, uint32(bK)+8)) = jK
	*(*int64)(unsafe.Add(a, uint32(bK))) = jK
	Fn9443(m, 0)
	a = m.M
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	hK = 0
	*(*int32)(unsafe.Add(a, uint32(bK))) = hK
	hL = hK
cm:
	if hL == -1 {
		goto cn
	}
	mM = Fn1744(m, b+596, b+80, b+72, b - -64, b+48, b+24, 8617467, b+32)
	a = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	if mM != -1 {
		goto co
	}
cp:
	mV = Fn1744(m, b+596, b+80, b+72, b - -64, b+48, b+24, 8661838, b+32)
	a = m.M
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	if mV == -1 {
		goto cq
	}
	mY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	mZ = Fn1777(m, l0, b+596, b+80, b+72, b - -64, b+48, b+24, b+32, mY, b+20)
	a = m.M
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	Fn1741(m, b+32)
	a = m.M
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	if 0 < mZ {
		goto au
	}
av:
	m2 = Fn1744(m, b+596, b+80, b+72, b - -64, b+48, b+24, 8661810, b+32)
	a = m.M
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	if m2 == -1 {
		goto cr
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m6 = Fn1777(m, l0, b+596, b+80, b+72, b - -64, b+48, b+24, b+32, m5, b+20)
	a = m.M
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	if m6 <= 0 {
		goto N
	}
au:
	a1 = 1
w:
	Fn1741(m, b+32)
	a = m.M
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	Fn1741(m, b+48)
	a = m.M
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	iN = a1
cs:
	nl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9443(m, nl)
	a = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	d2 = iN
ct:
	nn = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9443(m, nn)
	a = m.M
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	np = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn9443(m, np)
	a = m.M
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	if d2 != -1 {
		A = d2
		goto g
	}
aw:
	iO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if iO&1040 == 0 {
		goto cu
	}
	if iO&16 == 0 {
		goto O
	}
	nw = Fn1750(m, l0, 8849811, 0)
	a = m.M
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	if nw == -1 {
		A = -1
		goto g
	}
O:
	A = 1
g:
	m.G0 = b + 608
	iQ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if iQ&1 != 0 {
		goto cv
	}
	d3 = iQ
cw:
	if A == 0 {
		goto cx
	}
	if d3&32 == 0 {
		w = l0
		x = az
		F = A
		u = d
		goto d
	}
	nC = Fn1750(m, l0, 9299369, 0)
	a = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	if nC == -1 {
		goto cy
	}
	iR = az
cz:
	nE = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = l0
	aG = iR
	bM = nE
	d4 = A
	d5 = l4
	B = d
aj:
	if bM&16384 != 0 {
		goto cA
	}
	bN = Fn1779(m, c, B+160, 32, a8)
	a = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	iS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if iS&1 != 0 {
		goto cB
	}
	d6 = iS
cC:
	if bN == 0 {
		goto cD
	}
	if d6&32 == 0 {
		w = c
		x = aG
		F = bN
		u = B
		goto d
	}
	nK = Fn1750(m, c, 9299369, 0)
	a = m.M
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	if nK == -1 {
		goto cE
	}
	iT = aG
cF:
	nM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d7 = iT
	d8 = bN
	iU = nM
cG:
	if iU&131072 == 0 {
		iV = d7
		goto ax
	}
	if d8 == 0 {
		goto P
	}
	w = c
	x = d7
	F = d8
	u = B
d:
	eC = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if eC == 0 {
		goto Q
	}
	jD = Fn28022(m, eC)
	a = m.M
	if uint32(jD) < 4 {
		goto Q
	}
	jE = jD + eC - 3
	pf = Fn28015(m, jE, 9299369)
	a = m.M
	if pf != 0 {
		goto Q
	}
	pg = 0
	*(*uint8)(unsafe.Add(a, uint32(jE))) = uint8(pg)
Q:
	jF = *(*int32)(unsafe.Add(a, uint32(w)+40))
	if jF&1024 != 0 {
		goto cH
	}
	eD = x
cI:
	Fn9443(m, 0)
	a = m.M
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	Fn1738(m, u+160)
	a = m.M
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	m.G0 = u + 352
	if eD != 0 {
		goto cJ
	}
	jJ = F
cK:
	return jJ
aU:
	jM = Fn9143(m, l1, 1, d+160, 0)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	jO = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if jM != 0 {
		goto cL
	}
	eF = jO
cM:
	eG = eF
	goto aV
a:
	return 0
cL:
	eF = -1
	goto cM
E:
	bX = *(*int32)(unsafe.Add(a, uint32(J)+40))
	if bX&1040 != 0 {
		goto cN
	}
	if bX&2048 != 0 {
		goto cO
	}
	if bX&16777216 != 0 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = ez
	pd = Fn1750(m, J, 8580673, P+16)
	a = m.M
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	if pd == -1 {
		goto cQ
	}
	jC = 0
cR:
	eB = jC
ay:
	w = J
	x = eB
	F = 1
	u = P
	goto d
aW:
	J = l0
	ez = 9244732
	eA = l4
	P = d
	goto E
aX:
	eI = 0
	jR = Fn1745(m, l0, d+160, eI, eI, d+348, d+344, d+340)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	jT = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b4 = jT
	a8 = jR
	goto aY
aZ:
	av = a7
	bf = b4
	cE = 0
	goto ae
F:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+148)))
	if uint32(b6-9) < 5 {
		goto az
	}
	if b6 == 32 {
		goto az
	}
	b7 = h + 148
	b8 = e
	b9 = 0
aA:
	eU = b7
	eV = b9
	eW = b8
	eX = 0
cS:
	eY = eU
	eZ = eV
	e0 = eX
	e1 = eW
	e2 = 0
cT:
	e3 = eY
	e4 = eZ
	e5 = e0
	e6 = e2
	e7 = e1
	e8 = 0
cU:
	e9 = e3
	fa = e4
	fb = e5
	fc = e6
	fd = e7
	fe = e8
	ff = 0
cV:
	G = e9
	ca = fa
	cb = fb
	cc = fc
	cd = fd
	ce = e
	cf = fe
	cg = ff
aB:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ch&248 != 48 {
		Q = 0
		R = ch
		goto h
	}
	ci = (ch - 48) & 255
	if ca != 0 {
		goto cW
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if cj&248 != 48 {
		Q = ci
		R = cj
		goto h
	}
	ck = (cj-48)&255 | ci<<3
	if cb != 0 {
		goto cX
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	if cl&248 != 48 {
		Q = ck
		R = cl
		goto h
	}
	cm = (cl-48)&255 | ck<<3
	if cc != 0 {
		goto cY
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(G)+3)))
	if cn&248 != 48 {
		Q = cm
		R = cn
		goto h
	}
	co = (cn-48)&255 | cm<<3
	if cf != 0 {
		goto cZ
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if cp&248 != 48 {
		Q = co
		R = cp
		goto h
	}
	cq = (cp-48)&255 | co<<3
	if cg != 0 {
		goto c0
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(G)+5)))
	if cr&248 != 48 {
		Q = cq
		R = cr
		goto h
	}
	cs = (cr-48)&255 | cq<<3
	if ce != 0 {
		goto c1
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(G)+6)))
	if ct&248 != 48 {
		Q = cs
		R = ct
		goto h
	}
	cu = (ct-48)&255 | cs<<3
	if cd != 0 {
		goto c2
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(G)+7)))
	if cv&248 != 48 {
		Q = cu
		R = cv
		goto h
	}
	D = (cv-48)&255 | cu<<3
e:
	fh = eK & 1040
	fi = 0
	cw = fi
	fj = fi
c3:
	ba = h + cw
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(ba+1))))
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(ba+2))))
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(ba+3))))
	fk = fj + jX + jY + jZ + j0
	fl = cw + 4
	if fl != 512 {
		cw = fl
		fj = fk
		goto c3
	}
	j1 = int32(*(*int8)(unsafe.Add(a, uint32(h)+155)))
	j2 = int32(*(*int8)(unsafe.Add(a, uint32(h)+154)))
	j3 = int32(*(*int8)(unsafe.Add(a, uint32(h)+153)))
	j4 = int32(*(*int8)(unsafe.Add(a, uint32(h)+152)))
	j5 = int32(*(*int8)(unsafe.Add(a, uint32(h)+151)))
	j6 = int32(*(*int8)(unsafe.Add(a, uint32(h)+150)))
	j7 = int32(*(*int8)(unsafe.Add(a, uint32(h)+149)))
	if D != fk-(j1+(j2+(j3+(j4+(j5+(j6+(base.I32_extend8_s(b6)+j7)))))))+256 {
		goto c4
	}
	fm = h + 257
	fn = 9299930
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(fm))))
	if fo == 0 {
		goto c5
	}
	cx = h + 258
	at = fn
	cy = 7
	aK = fo
c6:
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if aK != fp {
		bb = at
		bc = aK
		goto R
	}
	if fp == 0 {
		bb = at
		bc = aK
		goto R
	}
	if cy == 0 {
		bb = at
		bc = aK
		goto R
	}
	cz = 1
	fq = at + cz
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	if fr != 0 {
		cx = cx + cz
		at = fq
		cy = cy - cz
		aK = fr
		goto c6
	}
	bb = fq
	bc = 0
R:
	fs = bb
	ft = bc
c7:
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(fs))))
	if ft-j8 != 0 {
		goto c8
	}
	fC = 3
c9:
	if fh == 1024 {
		goto da
	}
	if fh != 0 {
		goto db
	}
	fD = fC<<5 + 20735984
dc:
	*(*int32)(unsafe.Add(a, uint32(a9))) = fD
	ka = Fn1750(m, l0, 8580673, a9)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	if ka == -1 {
		goto dd
	}
	fE = 1
de:
	K = fE
	goto k
df:
	fg = 1
	if int32(base.Ui32(int32(8388639))>>(uint(eT)%32))&fg == 0 {
		G = eS
		ca = fg
		cb = e
		cc = e
		cd = e
		ce = e
		cf = e
		cg = e
		goto aB
	}
	D = -1
	goto e
az:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(h)+149)))
	if uint32(eM-9) < 5 {
		goto dg
	}
	if eM != 32 {
		b7 = h + 149
		b8 = 1
		b9 = 0
		goto aA
	}
dg:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+150)))
	if uint32(eN-9) < 5 {
		goto dh
	}
	if eN != 32 {
		G = h + 150
		ca = e
		cb = e
		cc = e
		cd = e
		ce = 1
		cf = e
		cg = e
		goto aB
	}
dh:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(h)+151)))
	if uint32(eO-9) < 5 {
		goto di
	}
	if eO != 32 {
		e9 = h + 151
		fa = e
		fb = e
		fc = e
		fd = e
		fe = e
		ff = 1
		goto cV
	}
di:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(h)+152)))
	if uint32(eP-9) < 5 {
		goto dj
	}
	if eP != 32 {
		e3 = h + 152
		e4 = e
		e5 = e
		e6 = e
		e7 = e
		e8 = 1
		goto cU
	}
dj:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+153)))
	if uint32(eQ-9) < 5 {
		goto dk
	}
	if eQ != 32 {
		eY = h + 153
		eZ = e
		e0 = e
		e1 = e
		e2 = 1
		goto cT
	}
dk:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+154)))
	if uint32(eR-9) < 5 {
		goto dl
	}
	if eR != 32 {
		eU = h + 154
		eV = e
		eW = e
		eX = 1
		goto cS
	}
dl:
	eS = h + 155
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+155)))
	eT = (jW - 9) & 255
	if uint32(eT) < 24 {
		goto df
	}
	b7 = eS
	b8 = e
	b9 = 1
	goto aA
h:
	switch R {
	case 0, 9, 10, 11, 12, 13, 32:
		goto dm
	default:
		D = -1
		goto e
	}
cW:
	D = ci
	goto e
cX:
	D = ck
	goto e
cY:
	D = cm
	goto e
cZ:
	D = co
	goto e
c0:
	D = cq
	goto e
c1:
	D = cs
	goto e
c2:
	D = cu
	goto e
dm:
	D = Q
	goto e
c4:
	K = 0
	goto k
c5:
	fs = fn
	ft = 0
	goto c7
c8:
	fu = 8620513
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(fm))))
	if fv == 0 {
		goto dn
	}
	cA = h + 258
	au = fu
	cB = 7
	aL = fv
do:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if aL != fw {
		bd = au
		be = aL
		goto S
	}
	if fw == 0 {
		bd = au
		be = aL
		goto S
	}
	if cB == 0 {
		bd = au
		be = aL
		goto S
	}
	cC = 1
	fx = au + cC
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	if fy != 0 {
		cA = cA + cC
		au = fx
		cB = cB - cC
		aL = fy
		goto do
	}
	bd = fx
	be = 0
S:
	fz = bd
	fA = be
dp:
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(fz))))
	if fA-j9 != 0 {
		goto dq
	}
	fB = 2
dr:
	fC = fB
	goto c9
dn:
	fz = fu
	fA = 0
	goto dp
dq:
	fB = 1
	goto dr
da:
	K = 1
	goto k
db:
	fD = 8620634
	goto dc
dd:
	fE = -1
	goto de
a0:
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = K
	kc = *(*int32)(unsafe.Add(a, _consts[2]))
	kd = Fn27967(m, kc, 9328018, d+144)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	kf = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cD = kf
	goto a1
a2:
	av = a7
	bf = cD
	cE = 0
	goto ae
a3:
	fH = -1
	goto a4
a5:
	S = 0
	goto r
a6:
	if fL == 1024 {
		goto ds
	}
	if cG == 1 {
		goto dt
	}
	fM = 8643937
du:
	*(*int32)(unsafe.Add(a, uint32(L))) = fM
	kk = Fn1750(m, l0, 8562074, L)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	if kk == -1 {
		goto dv
	}
	fN = 1
dw:
	S = fN
	goto r
ds:
	S = 1
	goto r
dt:
	fM = 8644156
	goto du
dv:
	fN = -1
	goto dw
a7:
	fO = 9357320
	goto a8
a9:
	fP = -1
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = S
	ko = *(*int32)(unsafe.Add(a, _consts[2]))
	kp = Fn27967(m, ko, 9328032, d+128)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	kr = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cH = kr
	goto bc
bd:
	aw = av
	bh = cH
	cI = 0
	goto af
be:
	fR = -1
	goto bf
bj:
	cN = T + 1
	if cN == 10 {
		goto dx
	}
	if y == 0 {
		goto dy
	}
	f3 = 0
	if N != y {
		r = f3
		goto c
	}
	ax = f3
	ag = af
	ah = y
	ai = cN
	goto l
bi:
	ax = N + 1
	ag = af
	ah = y
	ai = T
	goto l
bh:
	if uint32(cK) <= uint32(af) {
		cO = y
		cP = T
		goto ah
	}
	cM = 0
	bi = af
dz:
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if kw != 34 {
		goto dA
	}
	fZ = base.B2i32(cM == 0)
dB:
	f0 = bi + 1
	if f0 != cK {
		cM = fZ
		bi = f0
		goto dz
	}
	cO = y
	cP = T
	goto ah
dA:
	fY = 0
	if cM == fY {
		fZ = fY
		goto dB
	}
	ax = N
	ag = bi
	ah = y
	ai = T
	goto l
dx:
	f1 = 0
	if uint32(y) < 2 {
		r = f1
		goto c
	}
	if N == y {
		goto bk
	}
	r = f1
	goto c
dy:
	f2 = 0
	if N != 0 {
		ax = f2
		ag = af
		ah = N
		ai = cN
		goto l
	}
	r = f2
	goto c
bl:
	if fV == 1024 {
		r = 1
		goto c
	}
	kx = Fn1750(m, l0, 8426039, 0)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	if kx == -1 {
		goto dC
	}
	f4 = 1
dD:
	r = f4
	goto c
dC:
	f4 = -1
	goto dD
bm:
	f5 = 9300121
	goto bn
bo:
	f6 = cJ
	goto bp
bq:
	f7 = -1
	goto br
bs:
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = r
	kB = *(*int32)(unsafe.Add(a, _consts[2]))
	kC = Fn27967(m, kB, 9328004, d+112)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	kE = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cR = kE
	goto bt
bu:
	ay = aw
	bj = cR
	cS = 0
	goto ag
bv:
	f9 = -1
	goto bw
dE:
	gd = bn&16777215 + bn&1
	if gd != 0 {
		cX = gd
		goto bA
	}
	ge = 10
	gf = bl + 1
	if gf != ge {
		bk = bm
		bl = gf
		cV = ak
		goto bx
	}
	gk = ge
	gl = bm
	gm = ak
	goto bD
bz:
	if bn&251658240 == 0 {
		goto dE
	}
	al = 0
	goto G
bB:
	gh = gg
	gi = 1
	goto bC
bE:
	gn = 8997557
	goto bF
bG:
	gp = -1
	goto bH
bI:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = al
	kL = *(*int32)(unsafe.Add(a, _consts[2]))
	kM = Fn27967(m, kL, 9328047, d+96)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	kO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cZ = kO
	goto bJ
bK:
	az = ay
	bs = cZ
	c0 = 0
	goto ai
bL:
	gr = -1
	goto bM
ak:
	c3 = -1
	U = *(*int32)(unsafe.Add(a, uint32(bt)))
	if U == c3 {
		goto I
	}
	c4 = 0
	k0 = base.B2i32(U < c4)
	if U < c4 {
		goto aC
	}
	k1 = *(*int32)(unsafe.Add(a, _consts[3]))
	if k1 <= U {
		goto aC
	}
	gt = *(*int32)(unsafe.Add(a, _consts[4]))
	if gt == 0 {
		goto dF
	}
	gu = gt + U*20
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 0 <= gv {
		aO = gv
		goto x
	}
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(gu)+8)))
	if k2 != 1 {
		aO = U
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8
	bY = -1
T:
	if bY == -1 {
		bu = c3
		goto J
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(bt)))
	gw = 512
	k5 = Fn12026(m, k4, q, gw)
	a = m.M
	if k5 != gw {
		bu = c3
		goto J
	}
	goto bN
x:
	k3 = Fn12009(m, aO)
	a = m.M
	if k3 != 0 {
		goto dG
	}
	pp = Fn27777(m, aO, 0, c4)
	a = m.M
	bY = pp
	goto T
aC:
	if k0 == 0 {
		aO = U
		goto x
	}
	bY = -1
	goto T
dF:
	aO = U
	goto x
dG:
	*(*int32)(unsafe.Add(a, _consts[1])) = 70
	bY = -1
	goto T
dH:
	ao = an - 1
	goto t
dI:
	ao = an - 2
	goto t
bP:
	if an == 111 {
		goto dJ
	}
	ld = *(*int32)(unsafe.Add(a, uint32(aB-8)))
	if ld == -1 {
		goto dI
	}
	le = *(*int32)(unsafe.Add(a, uint32(aB-4)))
	if le == -1 {
		goto dH
	}
	lf = *(*int32)(unsafe.Add(a, uint32(aB)))
	if lf == -1 {
		ao = an
		goto t
	}
	aB = aB + 16
	an = an + 4
	goto bO
dJ:
	ao = 109
	goto t
K:
	*(*int32)(unsafe.Add(a, _consts[1])) = 28
	aU = -1
	goto u
bQ:
	gy = *(*int32)(unsafe.Add(a, uint32(O)+72))
	gz = int32(base.Ui32(int32(67108863)) >> (uint(am) % 32))
	lg = base.I32_div_u_s(gz, aA)
	if uint32(lg) < uint32(gy) {
		goto K
	}
	if uint32(ao) <= uint32(gz) {
		gA = gy
		goto bR
	}
	goto K
bS:
	*(*int32)(unsafe.Add(a, _consts[1])) = 28
	aU = -1
	goto u
bT:
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	aU = -1
	goto u
bU:
	base.MemoryFill(m, c5, int32(0), gC)
	goto bV
dK:
	*(*int32)(unsafe.Add(a, _consts[1])) = 28
	goto m
bX:
	bx = bw
	goto bY
al:
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	if W == -1 {
		goto dK
	}
	c9 = 0
	ll = base.B2i32(W < c9)
	if W < c9 {
		goto aD
	}
	lm = *(*int32)(unsafe.Add(a, _consts[3]))
	if lm <= W {
		goto aD
	}
	gG = *(*int32)(unsafe.Add(a, _consts[4]))
	if gG == 0 {
		goto dL
	}
	gH = gG + W*20
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 0 <= gI {
		aP = gI
		goto y
	}
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(gH)+8)))
	if ln != 1 {
		aP = W
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8
	bZ = -1
U:
	if bZ == -1 {
		goto m
	}
	lp = *(*int32)(unsafe.Add(a, uint32(z)))
	lq = Fn12026(m, lp, gE, o)
	a = m.M
	if lq != o {
		goto m
	}
	goto am
y:
	lo = Fn12009(m, aP)
	a = m.M
	if lo != 0 {
		goto dM
	}
	pz = Fn27777(m, aP, base.I64_extend_i32_s(c8), c9)
	a = m.M
	bZ = pz
	goto U
aD:
	if ll == 0 {
		aP = W
		goto y
	}
	bZ = -1
	goto U
dL:
	aP = W
	goto y
dM:
	*(*int32)(unsafe.Add(a, _consts[1])) = 70
	bZ = -1
	goto U
bZ:
	base.MemoryFill(m, X, int32(0), o)
	goto b0
n:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aT
	Fn9443(m, X)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	aU = 0
	goto u
an:
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	if Y == -1 {
		goto L
	}
	dd = 0
	lv = base.B2i32(Y < dd)
	if Y < dd {
		goto aE
	}
	lw = *(*int32)(unsafe.Add(a, _consts[3]))
	if lw <= Y {
		goto aE
	}
	gP = *(*int32)(unsafe.Add(a, _consts[4]))
	if gP == 0 {
		goto dN
	}
	gQ = gP + Y*20
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 0 <= gR {
		aQ = gR
		goto z
	}
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(gQ)+8)))
	if lx != 1 {
		aQ = Y
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8
	b0 = -1
V:
	if b0 == -1 {
		goto i
	}
	lz = *(*int32)(unsafe.Add(a, uint32(z)))
	lA = Fn12026(m, lz, X, o)
	a = m.M
	if lA != o {
		goto i
	}
	goto ao
z:
	ly = Fn12009(m, aQ)
	a = m.M
	if ly != 0 {
		goto dO
	}
	pA = Fn27777(m, aQ, base.I64_extend_i32_s(dc), dd)
	a = m.M
	b0 = pA
	goto V
aE:
	if lv == 0 {
		aQ = Y
		goto z
	}
	b0 = -1
	goto V
dN:
	aQ = Y
	goto z
dO:
	*(*int32)(unsafe.Add(a, _consts[1])) = 70
	b0 = -1
	goto V
b2:
	de = X
	aR = db
	gS = aA
dP:
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	if df < 0 {
		aT = aR
		goto n
	}
	lB = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if uint32(lB) <= uint32(aR) {
		goto L
	}
	gT = int32(*(*uint16)(unsafe.Add(a, uint32(O)+30)))
	if uint32(int32(base.Ui32(int32(-1))>>(uint(gT)%32))) < uint32(df) {
		goto i
	}
	lC = *(*int32)(unsafe.Add(a, uint32(V)))
	gU = int32(int64(lC) + int64(aR<<(uint(am)%32)))
	dg = (df + 1) << (uint(gT) % 32)
	gV = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if gV == 0 {
		goto aF
	}
	lD = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(lD) < uint32(int32(int64(o)+int64(dg))) {
		goto aF
	}
	if o == by {
		goto aG
	}
	base.MemoryCopy(m, gU, int32(int64(dg)+int64(gV)), o)
aG:
	gZ = 1
	g0 = aR + gZ
	g1 = gS - gZ
	if g1 != 0 {
		de = de + 4
		aR = g0
		gS = g1
		goto dP
	}
	bz = g0
	goto b3
aF:
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	if Z == -1 {
		goto L
	}
	dh = 0
	lE = base.B2i32(Z < dh)
	if Z < dh {
		goto aH
	}
	lF = *(*int32)(unsafe.Add(a, _consts[3]))
	if lF <= Z {
		goto aH
	}
	gW = *(*int32)(unsafe.Add(a, _consts[4]))
	if gW == 0 {
		goto dQ
	}
	gX = gW + Z*20
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 0 <= gY {
		aS = gY
		goto A
	}
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(gX)+8)))
	if lG != 1 {
		aS = Z
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8
	b1 = -1
W:
	if b1 == -1 {
		goto i
	}
	lI = *(*int32)(unsafe.Add(a, uint32(z)))
	lJ = Fn12026(m, lI, gU, o)
	a = m.M
	if lJ != o {
		goto i
	}
	goto aG
A:
	lH = Fn12009(m, aS)
	a = m.M
	if lH != 0 {
		goto dR
	}
	pB = Fn27777(m, aS, base.I64_extend_i32_s(dg), dh)
	a = m.M
	b1 = pB
	goto W
aH:
	if lE == 0 {
		aS = Z
		goto A
	}
	b1 = -1
	goto W
dQ:
	aS = Z
	goto A
dR:
	*(*int32)(unsafe.Add(a, _consts[1])) = 70
	b1 = -1
	goto W
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9030859
	goto aw
ap:
	hf = he
	goto cc
j:
	l7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	Fn9443(m, l7)
	a = m.M
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	he = -1
	goto ap
dS:
	*(*int32)(unsafe.Add(a, _consts[1])) = 28
	goto j
M:
	*(*int32)(unsafe.Add(a, _consts[1])) = 28
	goto j
X:
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = -1
	*(*int32)(unsafe.Add(a, _consts[1])) = 28
	goto M
b5:
	if aV < 0 {
		goto X
	}
	lP = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	dm = aV
	dn = dk
dT:
	if 9999 < uint32(dn) {
		goto X
	}
	if uint32(int32(uint32(lP<<(uint(bB)%32))>>2)) <= uint32(dm) {
		goto X
	}
	g3 = dn + 1
	lQ = *(*int32)(unsafe.Add(a, uint32(dj)))
	g4 = *(*int32)(unsafe.Add(a, uint32(lQ+dm<<2)))
	if 0 <= g4 {
		dm = g4
		dn = g3
		goto dT
	}
	bC = g3
	goto b6
b7:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	goto j
b8:
	base.MemoryFill(m, do, int32(0), g5)
	goto b9
aq:
	ab = *(*int32)(unsafe.Add(a, uint32(bA)))
	if ab == -1 {
		goto dS
	}
	dq = 0
	lV = base.B2i32(ab < dq)
	if ab < dq {
		goto aI
	}
	lW = *(*int32)(unsafe.Add(a, _consts[3]))
	if lW <= ab {
		goto aI
	}
	g9 = *(*int32)(unsafe.Add(a, _consts[4]))
	if g9 == 0 {
		goto dU
	}
	ha = g9 + ab*20
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 0 <= hb {
		aW = hb
		goto B
	}
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(ha)+8)))
	if lX != 1 {
		aW = ab
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8
	b2 = -1
Y:
	if b2 == -1 {
		goto j
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(bA)))
	l5 = Fn12026(m, lZ, g7, aC)
	a = m.M
	if l5 != aC {
		goto j
	}
	goto ar
B:
	lY = Fn12009(m, aW)
	a = m.M
	if lY != 0 {
		goto dV
	}
	pC = Fn27777(m, aW, base.I64_extend_i32_s(dp), dq)
	a = m.M
	b2 = pC
	goto Y
aI:
	if lV == 0 {
		aW = ab
		goto B
	}
	b2 = -1
	goto Y
dU:
	aW = ab
	goto B
dV:
	*(*int32)(unsafe.Add(a, _consts[1])) = 70
	b2 = -1
	goto Y
cb:
	hd = bE + 1
	if hd == 10000 {
		goto M
	}
	bD = hc
	bE = hd
	goto ca
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9030843
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn9443(m, l9)
	a = m.M
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	goto aw
Z:
	*(*int32)(unsafe.Add(a, _consts[1])) = 28
	aZ = -1
	goto v
ce:
	if bH < 0 {
		goto Z
	}
	mb = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	dt = bH
	du = bG
dW:
	if 9999 < uint32(du) {
		goto Z
	}
	if uint32(int32(uint32(mb<<(uint(hg)%32))>>2)) <= uint32(dt) {
		goto Z
	}
	hh = du + 1
	mc = *(*int32)(unsafe.Add(a, uint32(dr)))
	hi = *(*int32)(unsafe.Add(a, uint32(mc+dt<<2)))
	if 0 <= hi {
		dt = hi
		du = hh
		goto dW
	}
	bI = hh
	goto cf
cg:
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	aZ = -1
	goto v
ch:
	base.MemoryFill(m, dw, int32(0), hj)
	goto ci
cj:
	if bI != 0 {
		goto dX
	}
dY:
	Fn9443(m, aE)
	a = m.M
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	aZ = 0
	goto v
dX:
	hk = 0
	bJ = bH
	dx = bG
	hl = bG
dZ:
	if 9999 < uint32(hk) {
		goto o
	}
	hm = int32(*(*uint16)(unsafe.Add(a, uint32(ds)+30)))
	if uint32(int32(base.Ui32(int32(-1))>>(uint(hm)%32))) < uint32(bJ) {
		goto o
	}
	dy = (bJ + 1) << (uint(hm) % 32)
	hn = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	if hn == 0 {
		goto aJ
	}
	mf = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	if uint32(mf) < uint32(int32(int64(dy)+int64(ap))) {
		goto aJ
	}
	if ap == 0 {
		goto aK
	}
	base.MemoryCopy(m, aE, int32(int64(dy)+int64(hn)), ap)
aK:
	if aX != 0 {
		goto d0
	}
	hF = 1
d1:
	mA = *(*int32)(unsafe.Add(a, uint32(dr)))
	mB = *(*int32)(unsafe.Add(a, uint32(mA+bJ<<2)))
	hG = hl + 1
	if hG != bI {
		hk = hF
		bJ = mB
		dx = dx + aX*136
		hl = hG
		goto dZ
	}
	goto dY
o:
	mm = *(*int32)(unsafe.Add(a, uint32(aD)))
	Fn9443(m, mm)
	a = m.M
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	Fn9443(m, aE)
	a = m.M
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 28
	aZ = -1
	goto v
aJ:
	ac = *(*int32)(unsafe.Add(a, uint32(bF)))
	if ac == -1 {
		*(*int32)(unsafe.Add(a, _consts[1])) = 28
		goto o
	}
	dz = 0
	mg = base.B2i32(ac < dz)
	if ac < dz {
		goto aL
	}
	mh = *(*int32)(unsafe.Add(a, _consts[3]))
	if mh <= ac {
		goto aL
	}
	ho = *(*int32)(unsafe.Add(a, _consts[4]))
	if ho == 0 {
		goto d2
	}
	hp = ho + ac*20
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 0 <= hq {
		aY = hq
		goto C
	}
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(hp)+8)))
	if mi != 1 {
		aY = ac
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8
	b3 = -1
aa:
	if b3 == -1 {
		goto o
	}
	mk = *(*int32)(unsafe.Add(a, uint32(bF)))
	ml = Fn12026(m, mk, aE, ap)
	a = m.M
	if ml == ap {
		goto aK
	}
	goto o
C:
	mj = Fn12009(m, aY)
	a = m.M
	if mj != 0 {
		goto d3
	}
	pD = Fn27777(m, aY, base.I64_extend_i32_s(dy), dz)
	a = m.M
	b3 = pD
	goto aa
aL:
	if mg == 0 {
		aY = ac
		goto C
	}
	b3 = -1
	goto aa
d2:
	aY = ac
	goto C
d3:
	*(*int32)(unsafe.Add(a, _consts[1])) = 70
	b3 = -1
	goto aa
d0:
	j = aE
	dA = dx
	hr = aX
d4:
	mp = *(*int32)(unsafe.Add(a, uint32(aD)))
	n = mp + dA
	pE = *(*int64)(unsafe.Add(a, uint32(j)+56))
	*(*int64)(unsafe.Add(a, uint32(n)+56)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(j)+48))
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(n))) = pL
	hs = -64
	mq = int32(*(*uint16)(unsafe.Add(a, uint32(j-hs))))
	*(*uint16)(unsafe.Add(a, uint32(n-hs))) = uint16(mq)
	ht = 66
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(j+ht))))
	*(*uint8)(unsafe.Add(a, uint32(n+ht))) = uint8(mr)
	hu = 67
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(j+hu))))
	*(*uint8)(unsafe.Add(a, uint32(n+hu))) = uint8(ms)
	hv = 68
	mt = *(*int32)(unsafe.Add(a, uint32(j+hv)))
	*(*int32)(unsafe.Add(a, uint32(n+hv))) = mt
	hw = 72
	mu = *(*int32)(unsafe.Add(a, uint32(j+hw)))
	*(*int32)(unsafe.Add(a, uint32(n+hw))) = mu
	hx = 76
	mv = *(*int32)(unsafe.Add(a, uint32(j+hx)))
	*(*int32)(unsafe.Add(a, uint32(n+hx))) = mv
	hy = 80
	pM = *(*int64)(unsafe.Add(a, uint32(j+hy)))
	*(*int64)(unsafe.Add(a, uint32(n+hy))) = pM
	hz = 88
	pN = *(*int64)(unsafe.Add(a, uint32(j+hz)))
	*(*int64)(unsafe.Add(a, uint32(n+hz))) = pN
	hA = 96
	mw = *(*int32)(unsafe.Add(a, uint32(j+hA)))
	*(*int32)(unsafe.Add(a, uint32(n+hA))) = mw
	pO = *(*int64)(unsafe.Add(a, uint32(j+100)))
	*(*int64)(unsafe.Add(a, uint32(n+104))) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(j+108)))
	*(*int64)(unsafe.Add(a, uint32(n+112))) = pP
	hB = 120
	mx = *(*int32)(unsafe.Add(a, uint32(j+116)))
	*(*int32)(unsafe.Add(a, uint32(n+hB))) = mx
	hC = 124
	my = *(*int32)(unsafe.Add(a, uint32(j+hB)))
	*(*int32)(unsafe.Add(a, uint32(n+hC))) = my
	hD = 128
	mz = *(*int32)(unsafe.Add(a, uint32(j+hC)))
	*(*int32)(unsafe.Add(a, uint32(n+hD))) = mz
	hE = hr - 1
	if hE != 0 {
		j = j + hD
		dA = dA + 136
		hr = hE
		goto d4
	}
	hF = aX + 1
	goto d1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8396148
	d2 = -1
	goto ct
as:
	if dF == dC {
		goto at
	}
	mH = *(*int32)(unsafe.Add(a, uint32(dB)))
	dG = mH + dF*136
	*(*int32)(unsafe.Add(a, uint32(hH))) = dG
	hJ = *(*int32)(unsafe.Add(a, uint32(dG)+120))
	if hJ < 0 {
		goto at
	}
	mI = *(*int32)(unsafe.Add(a, uint32(dG)+124))
	mJ = Fn1742(m, b+596, b+80, b+72, hJ, mI, bK)
	a = m.M
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	hL = mJ
	goto cm
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8701221
	iN = -1
	goto cs
N:
	hO = 0
	m8 = m.G0
	aF = m8 - 32
	m.G0 = aF
	dI = b + 24
	m9 = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	if m9 != 0 {
		goto d5
	}
d6:
	a0 = -1
ab:
	m.G0 = aF + 32
	if 0 <= a0 {
		a1 = a0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8636734
	a1 = -1
	goto w
co:
	mO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	mP = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(mO*mP) < 17 {
		goto aM
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	pQ = *(*int64)(unsafe.Add(a, uint32(dH)))
	pR = *(*int64)(unsafe.Add(a, uint32(dH+8)))
	pS = int64(*(*uint8)(unsafe.Add(a, uint32(dH+16))))
	if pQ^8458726863522518856|(pR^7811852133857125741)|(pS^101) != 0 {
		goto aM
	}
	hM = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if hM&1040 == 0 {
		goto d7
	}
	hN = 1
	if hM&16 == 0 {
		a1 = hN
		goto w
	}
	mS = Fn1750(m, l0, 8624326, 0)
	a = m.M
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	if mS != -1 {
		a1 = hN
		goto w
	}
	A = -1
	goto g
aM:
	Fn1741(m, b+32)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	goto cp
d7:
	mQ = Fn1750(m, l0, 9211893, 0)
	a = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	if mQ != -1 {
		goto au
	}
	A = -1
	goto g
cq:
	mX = *(*int32)(unsafe.Add(a, _consts[1]))
	if mX == 71 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8636709
	goto av
cr:
	m4 = *(*int32)(unsafe.Add(a, _consts[1]))
	if m4 == 71 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8636709
	goto N
f:
	iM = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if iM&1040 == 0 {
		goto d8
	}
	if iM&16 == 0 {
		goto aN
	}
	ng = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = ng
	nh = Fn1750(m, l0, 8562074, aF+16)
	a = m.M
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	if nh == -1 {
		a0 = -1
		goto ab
	}
aN:
	a0 = 1
	goto ab
d5:
	dJ = hO
	hP = hO
d9:
	na = *(*int32)(unsafe.Add(a, uint32(dI)))
	H = na + dJ
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(H+66))))
	switch nb - 1 {
	case 0:
		goto ea
	case 1:
		goto eb
	default:
	}
aO:
	iL = hP + 1
	nc = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	if uint32(iL) < uint32(nc) {
		dJ = dJ + 136
		hP = iL
		goto d9
	}
	goto d6
ea:
	d0 = 9211243
	d1 = H
	iF = 29
ec:
	iG = int32(*(*int8)(unsafe.Add(a, uint32(d0))))
	iH = int32(*(*uint16)(unsafe.Add(a, uint32(d1))))
	if iG != iH {
		goto ed
	}
	iI = 1
	iJ = iF - iI
	if iJ != 0 {
		d0 = d0 + iI
		d1 = d1 + 2
		iF = iJ
		goto ec
	}
	iK = 0
ee:
	if iK != 0 {
		goto aO
	}
	I = 20736720
	goto f
eb:
	hQ = 20736480
	dK = 8850702
	dL = H
	hR = 17
ef:
	hS = int32(*(*int8)(unsafe.Add(a, uint32(dK))))
	hT = int32(*(*uint16)(unsafe.Add(a, uint32(dL))))
	if hS != hT {
		goto eg
	}
	hU = 1
	hV = hR - hU
	if hV != 0 {
		dK = dK + hU
		dL = dL + 2
		hR = hV
		goto ef
	}
	hW = 0
eh:
	if hW == 0 {
		I = hQ
		goto f
	}
	dM = 8400173
	dN = H
	hX = 17
ei:
	hY = int32(*(*int8)(unsafe.Add(a, uint32(dM))))
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(dN))))
	if hY != hZ {
		goto ej
	}
	h0 = 1
	h1 = hX - h0
	if h1 != 0 {
		dM = dM + h0
		dN = dN + 2
		hX = h1
		goto ei
	}
	h2 = 0
ek:
	if h2 == 0 {
		I = hQ
		goto f
	}
	dO = 8616293
	dP = H
	h3 = 12
el:
	h4 = int32(*(*int8)(unsafe.Add(a, uint32(dO))))
	h5 = int32(*(*uint16)(unsafe.Add(a, uint32(dP))))
	if h4 != h5 {
		goto em
	}
	h6 = 1
	h7 = h3 - h6
	if h7 != 0 {
		dO = dO + h6
		dP = dP + 2
		h3 = h7
		goto el
	}
	h8 = 0
en:
	if h8 == 0 {
		goto eo
	}
	h9 = 20736576
	dQ = 8721485
	dR = H
	ia = 5
ep:
	ib = int32(*(*int8)(unsafe.Add(a, uint32(dQ))))
	ic = int32(*(*uint16)(unsafe.Add(a, uint32(dR))))
	if ib != ic {
		goto eq
	}
	id = 1
	ie = ia - id
	if ie != 0 {
		dQ = dQ + id
		dR = dR + 2
		ia = ie
		goto ep
	}
	ig = 0
er:
	if ig == 0 {
		I = h9
		goto f
	}
	dS = 8721400
	dT = H
	ih = 9
es:
	ii = int32(*(*int8)(unsafe.Add(a, uint32(dS))))
	ij = int32(*(*uint16)(unsafe.Add(a, uint32(dT))))
	if ii != ij {
		goto et
	}
	ik = 1
	il = ih - ik
	if il != 0 {
		dS = dS + ik
		dT = dT + 2
		ih = il
		goto es
	}
	im = 0
eu:
	if im == 0 {
		I = h9
		goto f
	}
	dU = 8465303
	dV = H
	in = 13
ev:
	io = int32(*(*int8)(unsafe.Add(a, uint32(dU))))
	ip = int32(*(*uint16)(unsafe.Add(a, uint32(dV))))
	if io != ip {
		goto ew
	}
	iq = 1
	ir = in - iq
	if ir != 0 {
		dU = dU + iq
		dV = dV + 2
		in = ir
		goto ev
	}
	is = 0
ex:
	if is == 0 {
		goto ey
	}
	dW = 8465405
	dX = H
	it = 20
ez:
	iu = int32(*(*int8)(unsafe.Add(a, uint32(dW))))
	iv = int32(*(*uint16)(unsafe.Add(a, uint32(dX))))
	if iu != iv {
		goto eA
	}
	iw = 1
	ix = it - iw
	if ix != 0 {
		dW = dW + iw
		dX = dX + 2
		it = ix
		goto ez
	}
	iy = 0
eB:
	if iy == 0 {
		goto eC
	}
	dY = 9211981
	dZ = H
	iz = 24
eD:
	iA = int32(*(*int8)(unsafe.Add(a, uint32(dY))))
	iB = int32(*(*uint16)(unsafe.Add(a, uint32(dZ))))
	if iA != iB {
		goto eE
	}
	iC = 1
	iD = iz - iC
	if iD != 0 {
		dY = dY + iC
		dZ = dZ + 2
		iz = iD
		goto eD
	}
	iE = 0
eF:
	if iE != 0 {
		goto aO
	}
	I = 20736720
	goto f
eg:
	hW = hS&255 - hT
	goto eh
ej:
	h2 = hY&255 - hZ
	goto ek
em:
	h8 = h4&255 - h5
	goto en
eo:
	I = 20736528
	goto f
eq:
	ig = ib&255 - ic
	goto er
et:
	im = ii&255 - ij
	goto eu
ew:
	is = io&255 - ip
	goto ex
ey:
	I = 20736624
	goto f
eA:
	iy = iu&255 - iv
	goto eB
eC:
	I = 20736672
	goto f
eE:
	iE = iA&255 - iB
	goto eF
ed:
	iK = iG&255 - iH
	goto ee
d8:
	nd = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = nd
	ne = Fn1750(m, l0, 8579147, aF)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	if ne != -1 {
		goto aN
	}
	a0 = -1
	goto ab
cu:
	nr = Fn1750(m, l0, 8465469, 0)
	a = m.M
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	if nr == -1 {
		A = -1
		goto g
	}
	iP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(iP))))
	if nt == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = iP
	nu = Fn1750(m, l0, 8580152, b)
	a = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	if nu != -1 {
		goto O
	}
	A = -1
	goto g
cv:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = A
	ny = *(*int32)(unsafe.Add(a, _consts[2]))
	nz = Fn27967(m, ny, 9328062, d+80)
	a = m.M
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	nB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d3 = nB
	goto cw
cx:
	c = l0
	aG = az
	bM = d3
	d4 = 0
	d5 = l4
	B = d
	goto aj
cy:
	iR = -1
	goto cz
P:
	J = c
	ez = 8999763
	eA = d5
	P = B
	goto E
ax:
	t = 0
	nN = m.G0
	k = nN - 208
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+204)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+200)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = t
	d9 = B + 160
	base.MemoryCopy(m, k+24, d9, int32(176))
	bO = *(*int32)(unsafe.Add(a, uint32(d9)+156))
	if uint32(bO) < 2 {
		bQ = bO
		goto aP
	}
	nO = *(*int32)(unsafe.Add(a, uint32(d9)+152))
	bP = bO
eG:
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(nO-1+bP))))
	if nP != 0 {
		bQ = bP
		goto aP
	}
	iW = 1
	iX = bP - iW
	if uint32(iW) < uint32(iX) {
		bP = iX
		goto eG
	}
	iY = 1
	*(*int32)(unsafe.Add(a, uint32(k)+180)) = iY
	iZ = iY
eH:
	if bO&1 != 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(k)+180)) = iZ + 1
aQ:
	nQ = Fn1745(m, c, k+24, k+204, k+200, k+20, k+16, k+12)
	a = m.M
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	if nQ != 0 {
		goto eI
	}
	bW = 0
eJ:
	o1 = *(*int32)(unsafe.Add(a, uint32(k)+204))
	Fn9443(m, o1)
	a = m.M
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	m.G0 = k + 208
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if o3&1 != 0 {
		goto eK
	}
eL:
	if bW != 0 {
		w = c
		x = iV
		F = bW
		u = B
		goto d
	}
	goto P
cD:
	if d6&131072 != 0 {
		goto P
	}
	iV = aG
	goto ax
cA:
	d7 = aG
	d8 = d4
	iU = bM
	goto cG
cB:
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = bN
	nG = *(*int32)(unsafe.Add(a, _consts[2]))
	nH = Fn27967(m, nG, 9328076, B - -64)
	a = m.M
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d6 = nJ
	goto cC
cE:
	iT = -1
	goto cF
aP:
	*(*int32)(unsafe.Add(a, uint32(k)+180)) = bQ
	if bQ&1 == 0 {
		goto aQ
	}
	iZ = bQ
	goto eH
eI:
	i0 = *(*int32)(unsafe.Add(a, uint32(k)+204))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+200))
	nS = *(*int32)(unsafe.Add(a, uint32(k)+20))
	i1 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	nT = m.G0
	E = nT - 224
	m.G0 = E
	ea = k + 24
	i2 = *(*int32)(unsafe.Add(a, uint32(ea)+156))
	if uint32(i2) < 2 {
		aJ = t
		goto p
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	nU = *(*int32)(unsafe.Add(a, uint32(ea)+152))
	eb = i2
eM:
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(eb+(nU-1)))))
	if nV == 0 {
		goto eN
	}
	i5 = 1
	bR = -1
	if aH == 0 {
		goto eO
	}
	if a2&16384 != 0 {
		el = a2
		i = t
		l = bR
		em = i5
		goto aR
	}
	if 715827882 < uint32(aH) {
		aJ = bR
		goto p
	}
	ec = aH * 6
	v = Fn9490(m, ec)
	a = m.M
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	if v == 0 {
		goto eP
	}
	aI = ec + v
	p = v
	ad = i0
	i6 = aH
eQ:
	C = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(C) <= 127 {
		goto eR
	}
	if uint32(C) <= 2047 {
		goto eS
	}
	if uint32(C) <= 65535 {
		goto eT
	}
	if uint32(C) <= 2097151 {
		goto eU
	}
	if uint32(C) <= 67108863 {
		goto eV
	}
	ed = 0
	if C < ed {
		f = v
		g = ed
		goto b
	}
	if aI-p < 6 {
		f = v
		g = ed
		goto b
	}
	n2 = int32(uint32(C)>>30) | 252
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(n2)
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+3)))
	n4 = n3&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(n4)
	ee = p + 2
eW:
	n5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	n6 = int32(uint32(n5)>>18)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(ee))) = uint8(n6)
	ef = ee
eX:
	n7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	n8 = int32(uint32(n7)>>12)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(ef)+1)) = uint8(n8)
	eg = ef + 2
eY:
	n9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	oa = int32(uint32(n9)>>6)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(eg))) = uint8(oa)
	eh = eg
eZ:
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	oc = ob&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(eh)+1)) = uint8(oc)
	ei = eh + 2
e0:
	i7 = i6 - 1
	if i7 != 0 {
		p = ei
		ad = ad + 4
		i6 = i7
		goto eQ
	}
	od = *(*int32)(unsafe.Add(a, uint32(ea)))
	Fn1737(m, E+48, od, k+32, v, ei-v)
	a = m.M
	oe = m.ExcPending
	if oe != 0 {
		goto a
	}
	ej = Fn1779(m, c, E+48, 64, a8)
	a = m.M
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	if ej != 0 {
		goto e1
	}
	ek = -1
e2:
	Fn1738(m, E+48)
	a = m.M
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if i8&16779264 != 0 {
		goto e3
	}
	el = i8
	i = v
	l = ek
	em = base.B2i32(ej == 0)
aR:
	if el&16779264 != 0 {
		goto e4
	}
	if aH == 0 {
		goto e5
	}
	a3 = 0
	aq = a3
	jb = -1
	en = i0
	eo = a3
	bS = a3
	jc = a3
	jd = t
	ep = t
	eq = t
	je = a3
	er = e
e6:
	jf = eo & 1
	ar = *(*int32)(unsafe.Add(a, uint32(en)))
	if ar == 10 {
		goto e7
	}
	jg = jb
	es = ep
	et = eq
	eu = jf + er
e8:
	jh = base.B2i32(ar == 13)
	if ar == 13 {
		goto e9
	}
	ji = jg
fa:
	oh = base.B2i32(ar == 133)
	if ar == 133 {
		goto fb
	}
	bT = ji
fc:
	jj = aq - bT
	if uint32(bS) < uint32(jj) {
		goto fd
	}
	jk = bS
fe:
	if uint32(bT+300) < uint32(aq) {
		goto ff
	}
	ev = bS
fg:
	if ar == 8 {
		goto fh
	}
	ew = je
fi:
	if ar == 27 {
		goto fj
	}
	ex = jc
fk:
	jl = jd + oh
	jm = aq + 1
	if aH != jm {
		aq = jm
		jb = bT
		en = en + 4
		eo = jh
		bS = ev
		jc = ex
		jd = jl
		ep = es
		eq = et
		je = ew
		er = eu
		goto e6
	}
	jn = 0
	jo = base.B2i32(ex == jn)
	jp = jh
	ey = ev
	as = jl
	a4 = es
	a5 = et
	bU = eu
	jq = base.B2i32(ew == jn)
fl:
	oi = Fn28015(m, i1, 8400119)
	a = m.M
	if oi == 0 {
		goto fm
	}
	jr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if a2&1040 != 0 {
		goto fn
	}
	js = 1
	if jr == 0 {
		bV = js
		goto ac
	}
	oo = Fn1758(m, c, 9273848)
	a = m.M
	op = m.ExcPending
	if op != 0 {
		goto a
	}
	switch oo + 1 {
	case 0:
		f = i
		g = l
		goto b
	case 1:
		goto fo
	default:
		bV = js
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = nS
	ou = Fn1750(m, c, 8580673, E+32)
	a = m.M
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	if ou == -1 {
		f = i
		g = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = i1
	ow = Fn1750(m, c, 8580447, E+16)
	a = m.M
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	if ow == -1 {
		f = i
		g = l
		goto b
	}
	if bV == 0 {
		goto fp
	}
fq:
	if ey != 0 {
		goto fr
	}
fs:
	if a4|bU != 0 {
		goto ft
	}
	jt = 1
fu:
	if jp != 0 {
		goto fv
	}
	a6 = bU
fw:
	ju = a4 | a6 | as | a5
	if ju == 0 {
		goto ad
	}
	if a4 != 0 {
		goto ad
	}
	if a6 != 0 {
		goto ad
	}
	if as == 0 {
		goto fx
	}
ad:
	oC = Fn1750(m, c, 8735462, 0)
	a = m.M
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	if oC == -1 {
		f = i
		g = l
		goto b
	}
	if ju == 0 {
		goto fy
	}
	if a4 != 0 {
		goto fz
	}
fA:
	if a6 != 0 {
		goto fB
	}
fC:
	if a5 != 0 {
		goto fD
	}
	if as == 0 {
		goto q
	}
fE:
	oS = Fn1750(m, c, 9084079, 0)
	a = m.M
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	if oS == -1 {
		f = i
		g = l
		goto b
	}
q:
	oU = Fn1750(m, c, 8515150, 0)
	a = m.M
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	if oU == -1 {
		f = i
		g = l
		goto b
	}
fx:
	if jo == 0 {
		goto fF
	}
fG:
	if jq != 0 {
		goto D
	}
	oY = Fn1750(m, c, 8761308, 0)
	a = m.M
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	if oY == -1 {
		f = i
		g = l
		goto b
	}
D:
	f = i
	g = 1
b:
	if f == 0 {
		aJ = g
		goto p
	}
	jv = f
	jw = g
fH:
	Fn9443(m, jv)
	a = m.M
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	aJ = jw
p:
	m.G0 = E + 224
	bW = aJ
	goto eJ
eN:
	i3 = 1
	i4 = eb - i3
	if uint32(i3) < uint32(i4) {
		eb = i4
		goto eM
	}
	aJ = t
	goto p
e3:
	jv = v
	jw = base.B2i32(ek != -1)
	goto fH
eO:
	el = a2
	i = t
	l = bR
	em = i5
	goto aR
eP:
	Fn1752(m, c, ec)
	a = m.M
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	aJ = bR
	goto p
eR:
	if !(aI-p <= 0) {
		*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(C)
		ei = p + 1
		goto e0
	}
	f = v
	g = 0
	goto b
eS:
	if !(aI-p < 2) {
		nY = int32(uint32(C)>>6) | 192
		*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(nY)
		eh = p
		goto eZ
	}
	f = v
	g = 0
	goto b
eT:
	if !(aI-p < 3) {
		nZ = int32(uint32(C)>>12) | 224
		*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(nZ)
		eg = p + 1
		goto eY
	}
	f = v
	g = 0
	goto b
eU:
	if !(aI-p < 4) {
		n0 = int32(uint32(C)>>18) | 240
		*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(n0)
		ef = p
		goto eX
	}
	f = v
	g = 0
	goto b
eV:
	if !(aI-p < 5) {
		n1 = int32(uint32(C)>>24) | 248
		*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(n1)
		ee = p + 1
		goto eW
	}
	f = v
	g = 0
	goto b
e1:
	ek = ej
	goto e2
e4:
	f = i
	g = 0
	goto b
e5:
	i9 = 1
	ja = 0
	jo = i9
	jp = ja
	ey = ja
	as = t
	a4 = t
	a5 = t
	bU = e
	jq = i9
	goto fl
e7:
	jg = aq
	es = ep + jf
	et = eq + (eo^-1)&1
	eu = er
	goto e8
e9:
	ji = aq
	goto fa
fb:
	bT = aq
	goto fc
fd:
	jk = jj
	goto fe
ff:
	ev = jk
	goto fg
fh:
	ew = 1
	goto fi
fj:
	ex = 1
	goto fk
fm:
	f = i
	g = 0
	goto b
fn:
	if a2&16 == 0 {
		goto D
	}
	if jr == 0 {
		goto aS
	}
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if oj&32 == 0 {
		goto D
	}
	if em != 0 {
		goto aS
	}
	ok = Fn1753(m, c)
	a = m.M
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	if ok == -1 {
		f = i
		g = l
		goto b
	}
aS:
	om = Fn1750(m, c, 8676287, 0)
	a = m.M
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	if om != -1 {
		goto D
	}
	f = i
	g = l
	goto b
fo:
	oq = Fn1758(m, c, 9273865)
	a = m.M
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	switch oq + 1 {
	case 0:
		f = i
		g = l
		goto b
	case 1:
	default:
		bV = 0
		goto ac
	}
	os = Fn1750(m, c, 9299655, 0)
	a = m.M
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	if os == -1 {
		f = i
		g = l
		goto b
	}
	bV = 1
	goto ac
fp:
	oy = Fn1750(m, c, 8837270, 0)
	a = m.M
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	if oy == -1 {
		f = i
		g = l
		goto b
	}
	goto fq
fr:
	*(*int32)(unsafe.Add(a, uint32(E))) = ey
	oA = Fn1750(m, c, 9229460, E)
	a = m.M
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	if oA == -1 {
		f = i
		g = l
		goto b
	}
	goto fs
ft:
	jt = bU
	goto fu
fv:
	a6 = jt
	goto fw
fy:
	oE = Fn1750(m, c, 8634368, 0)
	a = m.M
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	if oE != -1 {
		goto q
	}
	f = i
	g = l
	goto b
fz:
	oG = Fn1750(m, c, 9100929, 0)
	a = m.M
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	if oG == -1 {
		f = i
		g = l
		goto b
	}
	if a6 != 0 {
		goto aT
	}
	if a5 != 0 {
		goto aT
	}
	if as == 0 {
		goto q
	}
aT:
	oI = Fn1750(m, c, 9227519, 0)
	a = m.M
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	if oI == -1 {
		f = i
		g = l
		goto b
	}
	goto fA
fB:
	oK = Fn1750(m, c, 9063349, 0)
	a = m.M
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	if oK == -1 {
		f = i
		g = l
		goto b
	}
	if as|a5 == 0 {
		goto q
	}
	oM = Fn1750(m, c, 9227519, 0)
	a = m.M
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	if oM == -1 {
		f = i
		g = l
		goto b
	}
	goto fC
fD:
	oO = Fn1750(m, c, 9100973, 0)
	a = m.M
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
	if oO == -1 {
		f = i
		g = l
		goto b
	}
	if as == 0 {
		goto q
	}
	oQ = Fn1750(m, c, 9227519, 0)
	a = m.M
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	if oQ != -1 {
		goto fE
	}
	f = i
	g = l
	goto b
fF:
	oW = Fn1750(m, c, 8552210, 0)
	a = m.M
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	if oW == -1 {
		f = i
		g = l
		goto b
	}
	goto fG
eK:
	*(*int32)(unsafe.Add(a, uint32(B)+48)) = bW
	o4 = *(*int32)(unsafe.Add(a, _consts[2]))
	o5 = Fn27967(m, o4, 9328096, B+48)
	a = m.M
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
	goto eL
cN:
	if bX&16 != 0 {
		goto fI
	}
fJ:
	eB = 1
	goto ay
fI:
	if eA != 0 {
		goto fK
	}
	jx = 8391041
fL:
	*(*int32)(unsafe.Add(a, uint32(P)+32)) = jx
	o7 = Fn1750(m, J, 8562074, P+32)
	a = m.M
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	if o7 == -1 {
		eB = -1
		goto ay
	}
	goto fJ
fK:
	jx = 8701147
	goto fL
cO:
	jy = 1
	o9 = Fn1750(m, J, 9074210, 0)
	a = m.M
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	if o9 == -1 {
		goto fM
	}
	jz = jy
fN:
	w = J
	x = jz
	F = jy
	u = P
	goto d
fM:
	jz = -1
	goto fN
cP:
	jA = 1
	pb = Fn1750(m, J, 9139163, 0)
	a = m.M
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
	if pb == -1 {
		goto fO
	}
	jB = jA
fP:
	w = J
	x = jB
	F = jA
	u = P
	goto d
fO:
	jB = -1
	goto fP
cQ:
	jC = -1
	goto cR
cH:
	if jF&16 != 0 {
		goto fQ
	}
	jH = x
fR:
	pj = *(*int32)(unsafe.Add(a, uint32(u)+344))
	*(*int32)(unsafe.Add(a, uint32(u))) = pj
	pk = Fn1750(m, w, 8580673, u)
	a = m.M
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	if pk == -1 {
		goto fS
	}
	jI = jH
fT:
	eD = jI
	goto cI
fQ:
	ph = Fn1750(m, w, 9156500, 0)
	a = m.M
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
	if ph == -1 {
		goto fU
	}
	jG = x
fV:
	jH = jG
	goto fR
fU:
	jG = -1
	goto fV
fS:
	jI = -1
	goto fT
cJ:
	jJ = eD
	goto cK
}
func Fn9883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i3, b, dG, i4, I, bg, v, t, l, W, dH, bh, dI, dJ, bi, C int32
	var i5, c, i6, dK, i7, dL, dM, dN, i8, i9, ja, bj, X, jb, jc, jd int32
	var dO, D, je, ay, jf, jg, d, jh, j, ji, dP, jj, dQ, dR, bk, bl int32
	var dS, jk, dT, jl, dU, bm, dV, bn, jm, bo, jn, jo, bp, jp, jq, dW int32
	var bq, jr, js, jt, ju, jv, jw, jx, f, jy, jz, jA, jB, jC, jD, jE int32
	var dX, jF, dY, jG, dZ, jH, d0, jI, jJ, jK, jL, jM, jN, jO, jP, jQ int32
	var jR, jS, jT, jU, jV, jW, jX, d1, br, bs, d2, bt, jY, d3, d4, jZ int32
	var j0, J, j1, j2, j3, j4, j5, K, j6, j7, j8, j9, ka, w, kb, d5 int32
	var bu, Y, kc, bv, d6, d7, kd, ke, x, bw, d8, kf, kg, kh, ki, kj int32
	var kk, kl, bx, az, km, kn, ko, kp, kq, kr, ks, d9, kt, ku, ea, kv int32
	var kw, kx, ky, kz, Z, aa, ab, ac, eb, kA, n, ad, h, kB, ec, by int32
	var kC, E, kD, ed, ee, ef, bz, bA, eg, kE, eh, kF, ei, bB, ej, bC int32
	var kG, ek, el, em, bD, bE, en, kH, eo, kI, ep, bF, eq, bG, kJ, bH int32
	var er, es, bI, bJ, et, kK, eu, kL, ev, bK, ew, bL, kM, bM, ex, ey int32
	var bN, bO, ez, kN, eA, kO, eB, bP, eC, bQ, kP, kQ, eD, eE, eF, bR int32
	var bS, eG, kR, eH, kS, eI, bT, eJ, bU, kT, kU, eK, kV, kW, bV, bW int32
	var kX, eL, bX, eM, aA, aB, kY, eN, kZ, k0, eO, bY, eP, bZ, ae, k1 int32
	var k2, k3, aC, aD, eQ, k4, eR, k5, y, af, L, k6, k7, k8, eS, k9 int32
	var eT, u, la, eU, eV, eW, lb, lc, ld, eX, le, eY, N, lf, eZ, lg int32
	var ag, ah, b0, e0, e1, e2, b1, lh, e3, li, lj, lk, ll, e4, lm, e5 int32
	var ln, lo, b2, e6, lp, b3, lq, lr, ls, lt, lu, b4, e7, lv, lw, lx int32
	var ly, lz, e8, lA, lB, lC, lD, lE, e9, lF, aE, fa, lG, lH, fb, lI int32
	var lJ, lK, lL, fc, b5, lM, lN, lO, lP, fd, fe, lQ, lR, lS, lT, lU int32
	var b6, ff, O, lV, lW, k, lX, lY, lZ, l5, b7, l6, b8, l7, fg, b9 int32
	var ca, cb, fh, fi, fj, cc, fk, cd, fl, fm, l8, l9, ce, cf, ma, fn int32
	var cg, fo, aF, aG, mb, fp, mc, md, fq, ch, fr, ci, aH, aI, me, mf int32
	var mg, mh, mi, mj, mk, fs, ml, mm, ft, mn, fu, cj, mo, mp, mq, mr int32
	var ms, mt, fv, mu, i, mv, mw, mx, my, mz, mA, fw, fx, mB, mC, ck int32
	var fy, fz, fA, fB, fC, mD, cl, fD, fE, mE, aJ, fF, mF, cm, mG, fG int32
	var mH, mI, fH, fI, fJ, mJ, cn, fK, fL, mK, aK, fM, mL, co, mM, fN int32
	var mN, mO, fO, fP, fQ, mP, mQ, mR, mS, mT, mU, mV, fR, fS, fT, mW int32
	var mX, fU, fV, mY, fW, fX, q, fY, mZ, F, m0, m1, fZ, f0, f1, m2 int32
	var cp, f2, f3, P, Q, m3, m4, f4, m5, f5, m6, f6, m7, m8, g, o int32
	var aL, aM, aN, cq, f7, f8, m9, f9, na, cr, ga, nb, gb, nc, aO, cs int32
	var ct, cu, gc, nd, gd, ne, ge, aP, gf, cv, z, A, p, aQ, aR, R int32
	var cw, nf, ng, e, nh, ni, nj, nk, aS, gg, gh, nl, nm, cx, cy, nn int32
	var gi, cz, gj, aT, aU, no, gk, np, nq, gl, cA, gm, cB, aV, aW, nr int32
	var ns, nt, nu, nv, nw, gn, nx, ny, cC, aX, nz, gp, cD, cE, cF, gq int32
	var gr, gs, cG, gt, cH, nA, gu, gv, aY, cI, gw, nB, nC, nD, nE, gx int32
	var gy, nF, nG, ai, aj, r, nH, nI, cJ, ak, nJ, nK, cK, gz, gA, nL int32
	var gB, nM, nN, nO, aZ, gC, nP, nQ, S, nR, nS, gD, nT, gE, nU, a0 int32
	var gF, nV, nW, nX, T, nY, nZ, n0, n1, n2, gG, n3, gH, n4, n5, n6 int32
	var al, gI, a1, n7, cL, n8, n9, gJ, gK, gL, cM, s, gM, oa, gN, gO int32
	var cN, cO, gP, ob, gQ, oc, gR, cP, gS, cQ, od, oe, gT, gU, of, og int32
	var cR, cS, oh, gV, cT, gW, a2, a3, oi, gX, oj, ok, gY, cU, gZ, cV int32
	var cW, ol, om, am, cX, on, oo, op, oq, or, os, ot, ou, ov, ow, ox int32
	var oy, oz, oA, oB, oC, oD, oE, oF, a4, an, oG, oH, ao, oI, oJ, oK int32
	var g0, oL, cY, g1, cZ, c0, g2, c1, g3, oM, g4, g5, c2, c3, g6, oN int32
	var g7, oO, g8, c4, g9, c5, oP, oQ, oR, ha, oS, hb, oT, hc, oU, oV int32
	var oW, c6, oX, oY, c7, oZ, U, o0, c8, hd, he, o1, a5, hf, o2, c9 int32
	var o3, hg, o4, o5, hh, hi, hj, o6, hk, a6, o7, hl, hm, ap, a7, hn int32
	var G, ho, hp, hq, a8, a9, hr, o8, hs, ht, hu, o9, hv, da, db, hw int32
	var dc, pa, H, hx, aq, hy, hz, hA, dd, hB, hC, hD, hE, hF, hG, de int32
	var df, hH, V, hI, hJ, hK, hL, hM, hN, hO, dg, hP, ba, hQ, pb, pc int32
	var pd, ar, pe, pf, pg, hR, ph, pi, pj, hS, pk, pl, hT, hU, hV, pm int32
	var pn, po, dh, hW, hX, pp, pq, di, hY, hZ, h0, dj, dk, h1, pr, h2 int32
	var ps, h3, dl, h4, dm, pt, h5, pu, h6, h7, h8, h9, dn, do, ia, pv int32
	var ib, pw, ic, dp, id, dq, ie, px, py, as, dr, ds, pz, pA, ig, pB int32
	var ih, bb, pC, pD, ii, pE, bc, ij, pF, pG, pH, ik, il, pI, pJ, im int32
	var dt, bd, at, in, pK, io, du, dv, dw, pL, dx, dy, dz, ip, iq, ir int32
	var dA, is, dB, it, pM, iu, pN, pO, iv, pP, iw, pQ, pR, pS, pT, pU int32
	var pV, pW, pX, ix, pY, au, iy, pZ, p0, iz, p1, p2, p3, p4, av, p5 int32
	var iA, p6, iB, p7, iC, p8, p9, qa, qb, qc, qd, qe, qf, aw, dC, dD int32
	var qg, qh, iD, qi, iE, be, qj, qk, ql, qm, iF, qn, iG, qo, qp, qq int32
	var qr, qs, qt, qu, qv, qw, ax, dE, dF, qx, qy, iH, qz, iI, bf, qA int32
	var qB, qC, qD, iJ, qE, iK, qF, qG, qH, qI, qJ, qK, qL, iL, qM, qN int32
	var qO, iM, qP, qQ, iN, qR, qS, qT int32
	var qU, qV, qW, qX, qY, qZ, q0, q1, q2, q3, q4, q5, q6, q7, q8, q9 int64
	var ra, rb, rc, rd, re, rf, rg, rh, ri, rj, rk, rl, rm, iO, B, iP int64
	var iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, rn, ro, rp, rq, i0, i1 int64
	var i2, rr, rs, rt, ru, rv, rw, rx, ry, rz, rA, rB, rC, rD, rE, rF int64
	var rG, rH int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kU, kV, k2, ly, l8, mv, mw, my, mz, mA, mB, mC, mT, nl, nE, of
	_, _, _ = pm, qr, qI
	i3 = m.G0
	b = i3 - 640
	m.G0 = b
	dG = *(*int32)(unsafe.Add(a, _consts[5]))
	i4 = *(*int32)(unsafe.Add(a, _consts[6]))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	W = *(*int32)(unsafe.Add(a, _consts[7]))
	dH = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(W)))
	if 160 <= uint32(dH-bh) {
		goto aF
	}
	dI = 176
	dJ = dH - W
	if uint32(dJ) <= uint32(dI) {
		goto aG
	}
	bi = dJ
aH:
	C = Fn9490(m, bi)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = W
	*(*int32)(unsafe.Add(a, _consts[7])) = C
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = C + bi
	*(*int32)(unsafe.Add(a, uint32(C))) = C + 176
	c = C + 16
aI:
	Fn11618(m, c, 2, 64)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i7 = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if i7&128 != 0 {
		goto aJ
	}
	dM = dK
aK:
	dN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = dN
	i8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ja = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	bj = i9 | (dM | ja&-2147483648)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bj
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if X != 0 {
		goto aL
	}
aM:
	jd = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch jd - 69 {
	case 0, 3:
		goto aN
	default:
		D = bj
	}
aO:
	if I == 73 {
		goto aP
	}
	if I == 70 {
		goto aQ
	}
	if D&4194304 != 0 {
		goto aR
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bw = *(*int32)(unsafe.Add(a, _consts[9]))
	if bw != 0 {
		goto aS
	}
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if kj&64 == 0 {
		goto aT
	}
aU:
	n = x
	ad = x
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	h = Fn11712(m, ad, 0)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, _consts[10]))
	if ec == 0 {
		goto F
	}
	by = Fn11259(m, ec, n)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	if by == 0 {
		goto F
	}
	E = *(*int32)(unsafe.Add(a, uint32(by)+12))
	kD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if E != kD {
		goto G
	}
	ed = 16
	ee = h + ed
	ef = by + ed
	if ee == ef {
		goto aV
	}
	if E == 0 {
		goto H
	}
	bz = ee
	bA = ef
	eg = E
aW:
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(kE)+uint32(_consts[11]))))
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(kF)+uint32(_consts[11]))))
	if eh == ei {
		goto aX
	}
	bC = eh - ei
I:
	if bC != 0 {
		goto G
	}
F:
	kG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if kG == 10 {
		goto aY
	}
aZ:
	ek = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ek == 8 {
		goto a0
	}
	bH = ek
a1:
	if bH == 3 {
		goto a2
	}
	bM = bH
a3:
	if bM != 2 {
		eD = bM
		goto a4
	}
	ex = n + 16
	ey = 8535093
	if ex == ey {
		goto a5
	}
	bN = ex
	bO = ey
	ez = 2
a6:
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(kN)+uint32(_consts[11]))))
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(kO)+uint32(_consts[11]))))
	if eA == eB {
		goto a7
	}
	bQ = eA - eB
J:
	if bQ != 0 {
		goto a8
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = n
	Fn11872(m, 8192, 9175436, b+400)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
a8:
	kQ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	eD = kQ
a4:
	if eD != 6 {
		goto L
	}
	eE = n + 16
	eF = 8449039
	if eE == eF {
		goto a9
	}
	bR = eE
	bS = eF
	eG = 6
ba:
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(kR)+uint32(_consts[11]))))
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(kS)+uint32(_consts[11]))))
	if eH == eI {
		goto bb
	}
	bU = eH - eI
M:
	if bU != 0 {
		goto L
	}
	Fn11872(m, 64, 8554665, 0)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
L:
	kU = 25637796
	eK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if eK == 0 {
		goto bc
	}
	bV = eK
bd:
	bW = *(*int32)(unsafe.Add(a, _consts[12]))
	kX = *(*int32)(unsafe.Add(a, _consts[13]))
	eL = *(*int32)(unsafe.Add(a, uint32(bW+(kX|bV)<<2)))
	if eL == -1 {
		goto be
	}
	bX = eL + bW
	eM = *(*int32)(unsafe.Add(a, uint32(bX)+20))
	if eM == h {
		bZ = bX
		goto N
	}
	aA = bX
	aB = eM
bf:
	kY = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	if kY != bV {
		goto n
	}
	if aB == 0 {
		goto n
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	kZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if eN != kZ {
		goto n
	}
	k0 = Fn28009(m, aB+16, h+16, eN)
	a = m.M
	if k0 == 0 {
		bZ = aA
		goto N
	}
n:
	eO = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if eO == -1 {
		goto bg
	}
	bY = eO + bW
	eP = *(*int32)(unsafe.Add(a, uint32(bY)+20))
	if eP != h {
		aA = bY
		aB = eP
		goto bf
	}
	bZ = bY
N:
	ae = bZ
O:
	if ae != 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 2
	k2 = Fn11292(m, 25637796, h, b+504)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
bi:
	if l2 != 1 {
		goto P
	}
	aC = *(*int32)(unsafe.Add(a, _consts[5]))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+120))
	eQ = aD + 1
	*(*int32)(unsafe.Add(a, uint32(aC)+120)) = eQ
	k4 = *(*int32)(unsafe.Add(a, uint32(aC)+128))
	eR = Fn9491(m, k4, eQ<<2)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(eR+aD<<2))) = c
	*(*int32)(unsafe.Add(a, uint32(aC)+128)) = eR
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	af = *(*int32)(unsafe.Add(a, uint32(y)+64))
	*(*int32)(unsafe.Add(a, uint32(y)+64)) = af + 1
	L = *(*int32)(unsafe.Add(a, _consts[14]))
	k6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k6&4194304 != 0 {
		goto bj
	}
	if uint32(af) < uint32(L) {
		goto bk
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = L << 2
	ld = *(*int32)(unsafe.Add(a, uint32(y)+68))
	eX = Fn9491(m, ld, L*112)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+68)) = eX
	eY = eX
bl:
	N = eY + af*28
	*(*int64)(unsafe.Add(a, uint32(N)+12)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = 397
	*(*int64)(unsafe.Add(a, uint32(N)+4)) = -1
	lf = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = lf
	eZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if eZ&64 == 0 {
		goto bm
	}
bn:
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+116))
	*(*int32)(unsafe.Add(a, uint32(ag)+116)) = ah + 1
	b0 = *(*int32)(unsafe.Add(a, _consts[16]))
	if uint32(ah) < uint32(b0) {
		goto bo
	}
	e0 = b0
	e1 = b0 << 4
bp:
	e2 = e1 + 256
	b1 = e0 + 16
	if uint32(b1) <= uint32(ah) {
		e0 = b1
		e1 = e2
		goto bp
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = b1
	lh = *(*int32)(unsafe.Add(a, uint32(ag)+124))
	e3 = Fn9491(m, lh, e2)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+124)) = e3
	e4 = e3
bq:
	lm = *(*int32)(unsafe.Add(a, _consts[17]))
	e5 = m.T0[lm].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	lo = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	b2 = e4 + ah<<4
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b2))) = e5
	if (lo|eZ)&64 != 0 {
		goto br
	}
	e6 = 262
bs:
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = e6
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ah
P:
	lp = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if lp == 72 {
		goto bt
	}
	if t == 0 {
		i = h
		goto c
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if lQ == 0 {
		i = h
		goto c
	}
	lR = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if lR == 0 {
		goto bu
	}
bv:
	b6 = t + 12
	ff = 0
bw:
	O = *(*int32)(unsafe.Add(a, uint32(b6)))
	lV = *(*int32)(unsafe.Add(a, uint32(O)+8))
	lW = *(*int32)(unsafe.Add(a, _consts[17]))
	k = m.T0[lW].(func(*base.Module, int32) int32)(m, lV)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = k
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if lY&64 != 0 {
		goto bx
	}
by:
	l5 = *(*int32)(unsafe.Add(a, _consts[18]))
	b7 = *(*int32)(unsafe.Add(a, uint32(l5)+88))
	if k == b7 {
		goto Q
	}
	l6 = int32(*(*uint16)(unsafe.Add(a, uint32(O)+2)))
	b8 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l7 = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	if b8 == l7 {
		goto bz
	}
bA:
	fl = *(*int32)(unsafe.Add(a, _consts[19]))
	fm = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fm == 0 {
		goto bB
	}
	ce = fm
bC:
	cf = *(*int32)(unsafe.Add(a, uint32(fl)+16))
	ma = *(*int32)(unsafe.Add(a, uint32(fl)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(cf+(ma|ce)<<2)))
	if fn == -1 {
		goto bD
	}
	cg = fn + cf
	fo = *(*int32)(unsafe.Add(a, uint32(cg)+20))
	if fo == k {
		ci = cg
		goto R
	}
	aF = cg
	aG = fo
bE:
	mb = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	if mb != ce {
		goto o
	}
	if aG == 0 {
		goto o
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	mc = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if fp != mc {
		goto o
	}
	md = Fn28009(m, aG+16, k+16, fp)
	a = m.M
	if md == 0 {
		ci = aF
		goto R
	}
o:
	fq = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if fq == -1 {
		goto bF
	}
	ch = fq + cf
	fr = *(*int32)(unsafe.Add(a, uint32(ch)+20))
	if fr != k {
		aF = ch
		aG = fr
		goto bE
	}
	ci = ch
R:
	aH = ci
S:
	if aH != 0 {
		goto bG
	}
	mk = *(*int32)(unsafe.Add(a, uint32(c)+76))
	fs = Fn11291(m, mk, k, 25638056)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	if fs == 0 {
		goto bH
	}
	mm = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if mm&65534 == 64 {
		goto bI
	}
	ft = 4
bJ:
	mn = *(*int32)(unsafe.Add(a, uint32(O+ft)))
	*(*int32)(unsafe.Add(a, _consts[15])) = mn
	fu = 0
	cj = Fn9866(m, fu, 182, l0, fu)
	a = m.M
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	mp = 8
	*(*uint8)(unsafe.Add(a, uint32(cj)+26)) = uint8(mp)
	mq = Fn9901(m, k)
	a = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = mq
	ms = *(*int32)(unsafe.Add(a, uint32(c)+76))
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+16))
	*(*int32)(unsafe.Add(a, uint32(cj)+16)) = fs - mt | l6
	fv = ff + 1
	mu = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(fv) < uint32(mu) {
		b6 = b6 + 4
		ff = fv
		goto bw
	}
	i = h
c:
	*(*int32)(unsafe.Add(a, _consts[5])) = c
	mv = 25637716
	rg = *(*int64)(unsafe.Add(a, _consts[20]))
	mw = 25637720
	mx = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = c
	my = 25637724
	rh = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, _consts[14])) = 64
	mz = 25637732
	ri = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, _consts[16])) = -4294967296
	mA = 25637740
	rj = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, _consts[22])) = -1
	rk = *(*int64)(unsafe.Add(a, _consts[23]))
	fw = 0
	*(*uint8)(unsafe.Add(a, _consts[24])) = uint8(fw)
	if mx != 0 {
		goto bK
	}
	fx = fw
bL:
	*(*int32)(unsafe.Add(a, _consts[20])) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = rg
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = rh
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ri
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = rj
	mB = 25637748
	rl = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = rl
	mC = 25637756
	rm = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = rm
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = rk
	ck = 0
	*(*uint16)(unsafe.Add(a, _consts[27])) = uint16(ck)
	*(*int32)(unsafe.Add(a, _consts[26])) = ck
	*(*int64)(unsafe.Add(a, _consts[25])) = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = l4
	*(*int32)(unsafe.Add(a, _consts[28])) = l3
	fy = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if fy == ck {
		goto T
	}
	fz = c + 32
	fA = 4
	if I == 73 {
		goto bM
	}
	fB = 2
bN:
	if I == 70 {
		goto bO
	}
	fC = fB
bP:
	Fn9889(m, fz, fy, 0, fC, 0)
	a = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fD = 8
	if cl == 0 {
		goto U
	}
	fE = *(*int32)(unsafe.Add(a, uint32(cl)+20))
	if fE == 0 {
		goto U
	}
	mE = *(*int32)(unsafe.Add(a, uint32(cl)+16))
	aJ = mE
	fF = fE << 4
bQ:
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+8))))
	if mF == 0 {
		goto p
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aJ)))
	mG = *(*int32)(unsafe.Add(a, uint32(cm)+20))
	if mG != 0 {
		goto p
	}
	fG = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	mH = *(*int32)(unsafe.Add(a, uint32(fG)+12))
	if mH != fD {
		goto p
	}
	mI = Fn28009(m, fG+16, 8868765, fD)
	a = m.M
	if mI == 0 {
		fJ = cm
		goto bR
	}
p:
	fH = 16
	fI = fF - fH
	if fI != 0 {
		aJ = aJ + fH
		fF = fI
		goto bQ
	}
U:
	fJ = 0
bR:
	if fJ != 0 {
		goto bS
	}
bT:
	cn = *(*int32)(unsafe.Add(a, uint32(fz)))
	fK = 10
	if cn == 0 {
		goto V
	}
	fL = *(*int32)(unsafe.Add(a, uint32(cn)+20))
	if fL == 0 {
		goto V
	}
	mK = *(*int32)(unsafe.Add(a, uint32(cn)+16))
	aK = mK
	fM = fL << 4
bU:
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(aK+8))))
	if mL == 0 {
		goto q
	}
	co = *(*int32)(unsafe.Add(a, uint32(aK)))
	mM = *(*int32)(unsafe.Add(a, uint32(co)+20))
	if mM != 0 {
		goto q
	}
	fN = *(*int32)(unsafe.Add(a, uint32(co)+4))
	mN = *(*int32)(unsafe.Add(a, uint32(fN)+12))
	if mN != fK {
		goto q
	}
	mO = Fn28009(m, fN+16, 8914330, fK)
	a = m.M
	if mO == 0 {
		fQ = co
		goto bV
	}
q:
	fO = 16
	fP = fM - fO
	if fP != 0 {
		aK = aK + fO
		fM = fP
		goto bU
	}
V:
	fQ = 0
bV:
	if fQ == 0 {
		goto T
	}
	mP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = mP | 2048
T:
	mQ = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if mQ == 68 {
		goto bW
	}
bX:
	if l2 == 0 {
		goto bY
	}
bZ:
	mS = 62
	*(*uint8)(unsafe.Add(a, uint32(b)+600)) = uint8(mS)
	mT = Fn11755(m, 25637616, b+600)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	if I != 70 {
		goto r
	}
	mV = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if mV != 10 {
		goto r
	}
	iO = 6872339578417869417
	B = *(*int64)(unsafe.Add(a, uint32(i)+16))
	iP = 56
	iQ = 65280
	iR = 40
	iS = 16711680
	iT = 24
	iU = 4278190080
	iV = 8
	iW = B<<(uint(iP)%64) | B&iQ<<(uint(iR)%64) | (B&iS<<(uint(iT)%64) | B&iU<<(uint(iV)%64)) | (int64(uint64(B)>>(uint(iV)%64))&iU | int64(uint64(B)>>(uint(iT)%64))&iS | (int64(uint64(B)>>(uint(iR)%64))&iQ | int64(uint64(B)>>(uint(iP)%64))))
	if iW != iO {
		iX = iW
		iY = iO
		goto b0
	}
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(i+24))))
	fS = 8
	fT = fR<<(uint(fS)%32) | int32(uint32(fR)>>(uint(fS)%32))
	if fT&65535 == 28263 {
		fV = 0
		goto b1
	}
	iX = base.I64_extend_i32_u(fT) & 65535
	iY = 28263
b0:
	if uint64(iX) < uint64(iY) {
		goto b2
	}
	fU = 1
b3:
	fV = fU
b1:
	if fV != 0 {
		goto r
	}
	mY = *(*int32)(unsafe.Add(a, _consts[5]))
	fX = 6
	q = mY
	fY = base.B2i32(bg != 0)
b4:
	mZ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	F = Fn9493(m, 20, mZ+1, 0)
	a = m.M
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	if fY != 0 {
		goto b5
	}
	f1 = int32(1) << (uint(fX) % 32)
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = f1
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 0
	m2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cp = m2
	f2 = f1
b6:
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = f3
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = cp | 8192
	P = F + 20
	if f2&16384 == f3 {
		g = q
		o = P
		goto d
	}
	if cp&4096 == 0 {
		g = q
		o = P
		goto d
	}
	Q = Fn10027(m, q)
	a = m.M
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Q
	Fn11872(m, 8192, 8911643, b+224)
	a = m.M
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if f4&64 != 0 {
		g = q
		o = P
		goto d
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	f5 = m5 - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = f5
	if f5 != 0 {
		g = q
		o = P
		goto d
	}
	if f4&128 != 0 {
		goto b7
	}
	Fn9443(m, Q)
	a = m.M
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	g = q
	o = P
d:
	aL = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aL == 0 {
		goto b8
	}
	if aL == 1 {
		goto b9
	}
	aM = 0
	aN = l + 16
	cq = -1
ca:
	f7 = 4
	f8 = *(*int32)(unsafe.Add(a, uint32(aN-f7)))
	m9 = int32(*(*uint16)(unsafe.Add(a, uint32(f8)+2)))
	if int32(uint32(m9&16)>>(uint(f7)%32)) != 0 {
		goto cb
	}
	f9 = aM
cc:
	na = *(*int32)(unsafe.Add(a, uint32(f8)+16))
	if na != 0 {
		goto cd
	}
	cr = f9
ce:
	ga = *(*int32)(unsafe.Add(a, uint32(aN)))
	nb = int32(*(*uint16)(unsafe.Add(a, uint32(ga)+2)))
	if int32(uint32(nb&16)>>4) != 0 {
		goto cf
	}
	gb = aM + 1
cg:
	nc = *(*int32)(unsafe.Add(a, uint32(ga)+16))
	if nc != 0 {
		goto ch
	}
	aO = gb
ci:
	cs = aM + 2
	if cs != aL&-2 {
		aM = cs
		aN = aN + 8
		cq = aO
		goto ca
	}
	if aL&1 == 0 {
		aP = aO
		goto cj
	}
	ct = cs
	cu = aO
ck:
	gc = *(*int32)(unsafe.Add(a, uint32(l+12+ct<<2)))
	nd = int32(*(*uint16)(unsafe.Add(a, uint32(gc)+2)))
	if int32(uint32(nd&16)>>4) != 0 {
		goto cl
	}
	gd = ct
cm:
	ne = *(*int32)(unsafe.Add(a, uint32(gc)+16))
	if ne != 0 {
		goto cn
	}
	ge = gd
co:
	aP = ge
cj:
	gf = l + 12
	cv = b + 608
	z = 0
cp:
	A = *(*int32)(unsafe.Add(a, uint32(gf+z<<2)))
	p = *(*int32)(unsafe.Add(a, uint32(A)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(A)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(A)+20))
	R = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(A)+12))
	nf = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	ng = *(*int32)(unsafe.Add(a, _consts[17]))
	e = m.T0[ng].(func(*base.Module, int32) int32)(m, nf)
	a = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = e
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ni&64 != 0 {
		goto cq
	}
cr:
	nk = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, _consts[15])) = nk
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(A)+2)))
	gg = *(*int32)(unsafe.Add(a, _consts[19]))
	gh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gh == 0 {
		goto cs
	}
	cx = gh
ct:
	cy = *(*int32)(unsafe.Add(a, uint32(gg)+16))
	nn = *(*int32)(unsafe.Add(a, uint32(gg)+12))
	gi = *(*int32)(unsafe.Add(a, uint32(cy+(nn|cx)<<2)))
	if gi == -1 {
		goto cu
	}
	cz = gi + cy
	gj = *(*int32)(unsafe.Add(a, uint32(cz)+20))
	if gj == e {
		cB = cz
		goto W
	}
	aT = cz
	aU = gj
cv:
	no = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	if no != cx {
		goto s
	}
	if aU == 0 {
		goto s
	}
	gk = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	np = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if gk != np {
		goto s
	}
	nq = Fn28009(m, aU+16, e+16, gk)
	a = m.M
	if nq == 0 {
		cB = aT
		goto W
	}
s:
	gl = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	if gl == -1 {
		goto cw
	}
	cA = gl + cy
	gm = *(*int32)(unsafe.Add(a, uint32(cA)+20))
	if gm != e {
		aT = cA
		aU = gm
		goto cv
	}
	cB = cA
W:
	aV = cB
X:
	if aV != 0 {
		goto cx
	}
	gn = Fn9901(m, e)
	a = m.M
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	if z == int32(uint32(gn)>>4)-3 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e
	Fn11874(m, 64, 9033713, b+192)
	a = m.M
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(W))) = bh + 160
	c = bh
	goto aI
aG:
	bi = dI
	goto aH
a:
	return 0
aJ:
	dL = dK | 1024
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dL
	dM = dL
	goto aK
aL:
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if jb&64 == 0 {
		goto cz
	}
cA:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = X
	goto aM
cz:
	jc = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = jc + 1
	goto cA
aN:
	dO = bj | 4194304
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dO
	D = dO
	goto aO
t:
	hX = *(*int32)(unsafe.Add(a, _consts[5]))
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(hX)+7)))
	if pp&1 != 0 {
		goto cB
	}
cC:
	pD = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if pD == 72 {
		goto cD
	}
	if t == 0 {
		au = v
		goto g
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if pJ == 0 {
		goto Y
	}
	im = *(*int32)(unsafe.Add(a, _consts[5]))
	dt = 0
cE:
	bd = *(*int32)(unsafe.Add(a, uint32(t+12+dt<<2)))
	at = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = 1
	in = *(*int32)(unsafe.Add(a, uint32(im)+60))
	if 0 < in {
		goto cF
	}
cG:
	pM = int32(*(*uint16)(unsafe.Add(a, uint32(bd))))
	if pM&65534 == 64 {
		goto cH
	}
	iu = 4
cI:
	pN = *(*int32)(unsafe.Add(a, uint32(bd+iu)))
	*(*int32)(unsafe.Add(a, _consts[15])) = pN
	pO = int32(*(*uint16)(unsafe.Add(a, uint32(bd)+2)))
	if pO != 0 {
		goto cJ
	}
	iv = 4
cK:
	Fn9905(m, at, b+600, iv)
	a = m.M
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	iw = dt + 1
	pQ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(iw) < uint32(pQ) {
		dt = iw
		goto cE
	}
Y:
	pR = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if pR != 72 {
		au = v
		goto g
	}
	pS = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	pT = int32(*(*uint16)(unsafe.Add(a, uint32(pS))))
	if pT == 278 {
		au = v
		goto g
	}
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if pU&32 != 0 {
		goto cL
	}
cM:
	ix = Fn9672(m, 278, v)
	a = m.M
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = ix
	au = ix
g:
	iy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if iy&536870912 == 0 {
		goto Z
	}
	if iy&8192 == 0 {
		goto Z
	}
	pZ = *(*int32)(unsafe.Add(a, _consts[5]))
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)+28))
	iz = *(*int32)(unsafe.Add(a, uint32(p0-12)))
	if iz&16384 != 0 {
		goto cN
	}
	if iz&131072 != 0 {
		goto cO
	}
Z:
	Fn9888(m, au)
	a = m.M
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	p2 = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch p2 - 69 {
	case 0, 3:
		goto cP
	default:
	}
e:
	if I == 70 {
		goto cQ
	}
	if l2 != 0 {
		goto cR
	}
	qb = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = c
	qc = Fn11291(m, qb, i, b+600)
	a = m.M
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	if qc == 0 {
		goto cS
	}
cT:
	qe = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, _consts[15])) = qe
	qf = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if qf&1 != 0 {
		goto cU
	}
cV:
	Fn9865(m, 0)
	a = m.M
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	ql = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn11633(m, ql)
	a = m.M
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	iF = *(*int32)(unsafe.Add(a, _consts[31]))
	if iF != 0 {
		goto cW
	}
cX:
	iG = *(*int32)(unsafe.Add(a, _consts[26]))
	if iG != 0 {
		goto cY
	}
cZ:
	ru = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, _consts[23])) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, _consts[26])) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, _consts[25])) = rw
	rx = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, _consts[22])) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, _consts[16])) = ry
	rz = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, _consts[14])) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, _consts[20])) = rA
	qr = 25637616
	qs = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = qs - 1
	if l2 != 0 {
		goto u
	}
	qt = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if qt&1 == 0 {
		goto u
	}
	Fn11615(m, c, i)
	a = m.M
	qu = m.ExcPending
	if qu != 0 {
		goto a
	}
u:
	if i == 0 {
		goto v
	}
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if qK&64 != 0 {
		goto v
	}
	qL = *(*int32)(unsafe.Add(a, uint32(i)))
	iL = qL - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = iL
	if iL != 0 {
		goto v
	}
	Fn9443(m, i)
	a = m.M
	qM = m.ExcPending
	if qM != 0 {
		goto a
	}
v:
	*(*int32)(unsafe.Add(a, _consts[6])) = i4
	*(*int32)(unsafe.Add(a, _consts[5])) = dG
	m.G0 = b + 640
	return c
c0:
	f6 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if f6 == 0 {
		goto t
	}
	m7 = Fn9493(m, 20, f6, 0)
	a = m.M
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	g = fW
	o = m7
	goto d
r:
	fW = *(*int32)(unsafe.Add(a, _consts[5]))
	if bg == 0 {
		goto c0
	}
	fX = 0
	q = fW
	fY = 1
	goto b4
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = k
	Fn11874(m, 64, 8873332, b+384)
	a = m.M
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn11874(m, 64, 8841032, 0)
	a = m.M
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	je = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = je
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+4)))
	if jf&64 == 0 {
		goto c1
	}
c2:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ay
	i = 0
	goto c
c1:
	jg = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = jg + 1
	goto c2
f:
	*(*int32)(unsafe.Add(a, uint32(b+448))) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = ac
	eb = Fn11854(m, 0, 8388794, b+432)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	n = eb
	ad = eb
	goto E
aa:
	Z = w
	aa = kb
	ab = d5
	ac = w
	goto f
c3:
	ky = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ky
	Fn11874(m, 64, 9257716, b+256)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	kw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = kw
	Fn11874(m, 64, 8411707, b+240)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	ku = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ku
	if bp != 0 {
		goto c6
	}
	ea = 8493709
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ea
	Fn11874(m, 64, 8411756, b+272)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c8:
	ks = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ks
	if bp != 0 {
		goto c9
	}
	d9 = 8493709
da:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d9
	Fn11874(m, 64, 8789080, b+288)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
db:
	kq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = kq
	Fn11874(m, 64, 8718456, b+320)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dc:
	ko = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ko
	Fn11874(m, 64, 8970406, b+304)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bx&2 != 0 {
		goto de
	}
	if bx&1 != 0 {
		goto df
	}
	if bx&268435456 != 0 {
		goto dg
	}
	az = 8514493
w:
	km = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = km
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = az
	Fn11874(m, 64, 8493459, b+352)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = j
	Fn11874(m, 64, 8493501, b+368)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	d = *(*int32)(unsafe.Add(a, _consts[6]))
	jh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if D&128 != 0 {
		goto di
	}
dj:
	dP = 36
	if D&dP != dP {
		goto ab
	}
	jj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if jj == 11 {
		goto dk
	}
dl:
	Fn11872(m, 128, 8544030, 0)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
ab:
	if D&64 == 0 {
		goto ac
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bo&66 != 0 {
		goto ac
	}
	if bo&4 != 0 {
		goto dh
	}
	if bo&268435457 != 0 {
		goto dd
	}
	jn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = jn
	Fn11874(m, 64, 8493599, b+336)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
di:
	Fn11872(m, 64, 8607196, 0)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	goto dj
dk:
	dQ = j + 16
	dR = 8487986
	if dQ == dR {
		goto dm
	}
	bk = dQ
	bl = dR
	dS = 11
dn:
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(jk)+uint32(_consts[11]))))
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(jl)+uint32(_consts[11]))))
	if dT == dU {
		goto do
	}
	bn = dT - dU
ad:
	if bn == 0 {
		goto ab
	}
	goto dl
dm:
	bn = 0
	goto ad
dp:
	bn = 0
	goto ad
do:
	bm = 1
	dV = dS - bm
	if dV != 0 {
		bk = bk + bm
		bl = bl + bm
		dS = dV
		goto dn
	}
	goto dp
ac:
	bp = jh & 1
	if bp == 0 {
		goto dq
	}
	if D&1 == 0 {
		goto dc
	}
	if D&32 != 0 {
		goto db
	}
	jq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dW = jq | 64
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dW
	bq = dW
dr:
	if bq&64 != 0 {
		goto ds
	}
	if v == 0 {
		goto c4
	}
dt:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if jt&64 == 0 {
		goto du
	}
dv:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	jv = Fn11712(m, j, 0)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	jx = *(*int32)(unsafe.Add(a, _consts[17]))
	f = m.T0[jx].(func(*base.Module, int32) int32)(m, jv)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = c
	jz = Fn11291(m, d+44, f, b+504)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	if jz == 0 {
		goto c3
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if jB != 95 {
		goto b
	}
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if jC != 95 {
		goto b
	}
	jD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	switch jD - 5 {
	case 0:
		goto dw
	case 1:
		goto dx
	case 2:
		goto dy
	default:
	case 5:
		goto dz
	case 6:
		goto dA
	case 7:
		goto dB
	case 8:
		goto dC
	}
b:
	jW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if jW != 10 {
		i = f
		goto c
	}
	q8 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	q9 = int64(*(*uint16)(unsafe.Add(a, uint32(f+24))))
	if q8^7598263560467406687|(q9^26478) != 0 {
		i = f
		goto c
	}
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if jX&2 != 0 {
		i = f
		goto c
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+288))
	br = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if br != 0 {
		goto dD
	}
dE:
	d4 = br + 1
	*(*int32)(unsafe.Add(a, uint32(d)+272)) = d4
	jZ = Fn9491(m, d1, d4<<3)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = jZ
	J = Fn9465(m)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(J))) = 94489280513
	j2 = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+26)) = uint8(j2)
	j3 = int32(*(*uint16)(unsafe.Add(a, _consts[34])))
	*(*uint16)(unsafe.Add(a, uint32(J)+24)) = uint16(j3)
	rc = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = rc
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 42949672960
	j4 = *(*int32)(unsafe.Add(a, uint32(d)+288))
	j5 = *(*int32)(unsafe.Add(a, uint32(d)+272))
	*(*int32)(unsafe.Add(a, uint32(j4+j5<<3-8))) = J
	K = Fn9465(m)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(K))) = 94489280513
	j7 = 0
	*(*uint8)(unsafe.Add(a, uint32(K)+26)) = uint8(j7)
	j8 = int32(*(*uint16)(unsafe.Add(a, _consts[36])))
	*(*uint16)(unsafe.Add(a, uint32(K)+24)) = uint16(j8)
	rd = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = rd
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 42949672960
	j9 = *(*int32)(unsafe.Add(a, uint32(d)+288))
	ka = *(*int32)(unsafe.Add(a, uint32(d)+272))
	*(*int32)(unsafe.Add(a, uint32(j9+ka<<3-4))) = K
	i = f
	goto c
dq:
	jp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = jp
	goto dr
ds:
	if bq&4 != 0 {
		goto dF
	}
dG:
	if v != 0 {
		goto c5
	}
	js = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = js | 16
	goto dt
dF:
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if jr&2 == 0 {
		goto c8
	}
	goto dG
du:
	ju = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ju + 1
	goto dv
dC:
	q6 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	q7 = *(*int64)(unsafe.Add(a, uint32(f+21)))
	if q6^7598247067776278367|(q7^7312272859201106533) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+236)) = c
	goto b
dH:
	q2 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	q3 = *(*int64)(unsafe.Add(a, uint32(dY)))
	if q2^7595168362051952479|(q3^8027224784820855397) == 0 {
		goto dI
	}
	q4 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	q5 = *(*int64)(unsafe.Add(a, uint32(f+19)))
	if q4^7809639168886398815|(q5^7312272859201106533) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = c
	goto b
dJ:
	q0 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	q1 = int64(*(*uint16)(unsafe.Add(a, uint32(dZ))))
	if q0^7598263560467406687|(q1^26478) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = c
	goto b
dB:
	qY = *(*int64)(unsafe.Add(a, uint32(f)+16))
	qZ = int64(*(*uint32)(unsafe.Add(a, uint32(f+24))))
	if qY^8391169743467536223|(qZ^1667855457) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = c
	goto b
dK:
	jP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	jQ = *(*int32)(unsafe.Add(a, uint32(dX)))
	if jP^1853185887|(jQ^1952805742) == 0 {
		goto dL
	}
	jS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	jT = *(*int32)(unsafe.Add(a, uint32(f+19)))
	if jS^1936285535|(jT^1952805747) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = c
	jU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = jU | 1073741824
	goto b
dx:
	jN = *(*int32)(unsafe.Add(a, uint32(f)+16))
	jO = int32(*(*uint16)(unsafe.Add(a, uint32(f+20))))
	if jN^1633902431|(jO^27756) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = c
	goto b
dw:
	jH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	d0 = f + 20
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	if jH^1701273439|(jI^116) == 0 {
		goto dM
	}
	jK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	if jK^1702059871|(jL^116) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = c
	jM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = jM | 1073741824
	goto b
dz:
	qW = *(*int64)(unsafe.Add(a, uint32(f)+16))
	dZ = f + 24
	qX = int64(*(*uint16)(unsafe.Add(a, uint32(dZ))))
	if qW^8462954688753721183|(qX^29795) != 0 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = c
	goto b
dA:
	qU = *(*int64)(unsafe.Add(a, uint32(f)+16))
	dY = f + 19
	qV = *(*int64)(unsafe.Add(a, uint32(dY)))
	if qU^8247343735774601055|(qV^8386676065534439023) != 0 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = c
	jG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = jG | 2097152
	goto b
dy:
	jE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dX = f + 19
	jF = *(*int32)(unsafe.Add(a, uint32(dX)))
	if jE^1818451807|(jF^1701736300) != 0 {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = c
	goto b
dM:
	*(*int32)(unsafe.Add(a, uint32(d)+200)) = c
	jJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = jJ | 1073741824
	goto b
dL:
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = c
	jR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = jR | 1073741824
	goto b
dI:
	*(*int32)(unsafe.Add(a, uint32(d)+228)) = c
	jV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = jV | 1073741824
	goto b
dD:
	bs = d1 + 4
	d2 = br
dN:
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	jY = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	if jY == 10 {
		goto dO
	}
dP:
	d3 = d2 - 1
	if d3 != 0 {
		bs = bs + 8
		d2 = d3
		goto dN
	}
	goto dE
dO:
	ra = *(*int64)(unsafe.Add(a, uint32(bt)+16))
	rb = int64(*(*uint16)(unsafe.Add(a, uint32(bt+24))))
	if ra^7089061012371043443|(rb^25964) == 0 {
		i = f
		goto c
	}
	goto dP
aR:
	w = *(*int32)(unsafe.Add(a, _consts[38]))
	kb = *(*int32)(unsafe.Add(a, uint32(c)+104))
	d5 = 9357320
	bu = *(*int32)(unsafe.Add(a, _consts[5]))
	if bu == 0 {
		goto aa
	}
	Y = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	if Y == 0 {
		goto aa
	}
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+6)))
	if kc&64 != 0 {
		goto dQ
	}
	bv = 9258070
	d6 = *(*int32)(unsafe.Add(a, _consts[6]))
	if d6 == 0 {
		goto dR
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	if d7 == 0 {
		goto dS
	}
	kd = *(*int32)(unsafe.Add(a, _consts[18]))
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+28))
	Z = ke
	aa = Y
	ab = bv
	ac = d7
	goto f
dQ:
	Z = w
	aa = Y
	ab = d5
	ac = w
	goto f
dR:
	Z = w
	aa = Y
	ab = bv
	ac = w
	goto f
dS:
	Z = w
	aa = Y
	ab = bv
	ac = w
	goto f
aS:
	d8 = 16
	kf = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	kg = *(*int32)(unsafe.Add(a, uint32(x)+12))
	kh = Fn11788(m, bw+d8, kf, 9007777, 1, x+d8, kg)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	n = x
	ad = kh
	goto E
aT:
	kk = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = kk + 1
	goto aU
de:
	az = 8477682
	goto w
df:
	az = 8876335
	goto w
dg:
	az = 8693426
	goto w
c9:
	d9 = 8876335
	goto da
c6:
	ea = 8876335
	goto c7
bo:
	ll = *(*int32)(unsafe.Add(a, uint32(ag)+124))
	e4 = ll
	goto bq
dT:
	Fn11874(m, 64, 8947078, 0)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ad
	Fn11874(m, 64, 9230892, b+416)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	bC = 0
	goto I
H:
	bC = base.B2i32(uint32(E) < uint32(E)) - base.B2i32(uint32(E) < uint32(E))
	goto I
aX:
	bB = 1
	ej = eg - bB
	if ej != 0 {
		bz = bz + bB
		bA = bA + bB
		eg = ej
		goto aW
	}
	goto H
aY:
	re = *(*int64)(unsafe.Add(a, uint32(h)+16))
	rf = int64(*(*uint16)(unsafe.Add(a, uint32(h+24))))
	if re^8028914781670956895|(rf^25697) == 0 {
		goto dT
	}
	goto aZ
a0:
	el = n + 16
	em = 8401880
	if el == em {
		goto dU
	}
	bD = el
	bE = em
	en = 8
dV:
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(kH)+uint32(_consts[11]))))
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(kI)+uint32(_consts[11]))))
	if eo == ep {
		goto dW
	}
	bG = eo - ep
ae:
	if bG == 0 {
		goto K
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bH = kJ
	goto a1
dU:
	bG = 0
	goto ae
dX:
	bG = 0
	goto ae
dW:
	bF = 1
	eq = en - bF
	if eq != 0 {
		bD = bD + bF
		bE = bE + bF
		en = eq
		goto dV
	}
	goto dX
a2:
	er = n + 16
	es = 8483915
	if er == es {
		goto dY
	}
	bI = er
	bJ = es
	et = 3
dZ:
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(kK)+uint32(_consts[11]))))
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(kL)+uint32(_consts[11]))))
	if eu == ev {
		goto d0
	}
	bL = eu - ev
af:
	if bL == 0 {
		goto K
	}
	kM = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bM = kM
	goto a3
dY:
	bL = 0
	goto af
d1:
	bL = 0
	goto af
d0:
	bK = 1
	ew = et - bK
	if ew != 0 {
		bI = bI + bK
		bJ = bJ + bK
		et = ew
		goto dZ
	}
	goto d1
a5:
	bQ = 0
	goto J
d2:
	bQ = 0
	goto J
a7:
	bP = 1
	eC = ez - bP
	if eC != 0 {
		bN = bN + bP
		bO = bO + bP
		ez = eC
		goto a6
	}
	goto d2
a9:
	bU = 0
	goto M
d3:
	bU = 0
	goto M
bb:
	bT = 1
	eJ = eG - bT
	if eJ != 0 {
		bR = bR + bT
		bS = bS + bT
		eG = eJ
		goto ba
	}
	goto d3
bc:
	kV = Fn11774(m, h)
	a = m.M
	kW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bV = kW
	goto bd
be:
	ae = 0
	goto O
bg:
	ae = 0
	goto O
bh:
	k1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = k1 | 2
	goto bi
bj:
	if uint32(af) < uint32(L) {
		goto d4
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = L << 2
	k8 = *(*int32)(unsafe.Add(a, uint32(y)+68))
	eS = Fn9491(m, k8, L*112)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+68)) = eS
	eT = eS
d5:
	u = eT + af*28
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 142
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = -1
	la = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = la
	if l0 != 0 {
		goto d6
	}
d7:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aD
	goto P
d4:
	k7 = *(*int32)(unsafe.Add(a, uint32(y)+68))
	eT = k7
	goto d5
d6:
	eU = *(*int32)(unsafe.Add(a, _consts[5]))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+44))
	*(*int32)(unsafe.Add(a, uint32(eU)+44)) = eV + 1
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = eV
	eW = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(eW)
	*(*uint8)(unsafe.Add(a, uint32(u)+27)) = uint8(eW)
	lb = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = lb
	goto d7
bk:
	lc = *(*int32)(unsafe.Add(a, uint32(y)+68))
	eY = lc
	goto bl
bm:
	lg = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = lg + 1
	goto bn
br:
	e6 = 6
	goto bs
bt:
	b3 = 0
	lq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Fn11260(m, b+456, lq, b3, b3)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	ls = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+500)) = uint8(ls)
	Fn9900(m, b+456, v)
	a = m.M
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	lu = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if lu != 0 {
		goto d8
	}
d9:
	lB = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if lB == 0 {
		i = h
		goto c
	}
	lC = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if lC == 0 {
		goto ea
	}
eb:
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+476))
	if e9 == 0 {
		i = h
		goto c
	}
	lF = *(*int32)(unsafe.Add(a, uint32(b)+472))
	aE = lF + 20
	fa = e9 * 24
ec:
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(aE-12))))
	if lG != 0 {
		goto ed
	}
ee:
	fd = 24
	fe = fa - fd
	if fe != 0 {
		aE = aE + fd
		fa = fe
		goto ec
	}
	i = h
	goto c
d8:
	b4 = l + 12
	e7 = b3
ef:
	lv = *(*int32)(unsafe.Add(a, uint32(b4)))
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+12))
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+8))
	ly = Fn11316(m, b+456, lx)
	a = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	e8 = e7 + 1
	lA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(e8) < uint32(lA) {
		b4 = b4 + 4
		e7 = e8
		goto ef
	}
	goto d9
ea:
	lD = Fn11261(m)
	a = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = lD
	goto eb
ed:
	lH = *(*int32)(unsafe.Add(a, uint32(c)+76))
	fb = *(*int32)(unsafe.Add(a, uint32(aE)))
	lI = Fn11291(m, lH, fb, 25638056)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	lK = *(*int32)(unsafe.Add(a, uint32(c)+76))
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+16))
	fc = 0
	b5 = Fn9866(m, fc, 182, l0, fc)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	lN = 8
	*(*uint8)(unsafe.Add(a, uint32(b5)+26)) = uint8(lN)
	lO = Fn9901(m, fb)
	a = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b5)+16)) = lI - lL | 2
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = lO
	goto ee
bu:
	lS = Fn11261(m)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = lS
	lU = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if lU == 0 {
		i = h
		goto c
	}
	goto bv
bx:
	lZ = 0
	*(*uint8)(unsafe.Add(a, uint32(O)+17)) = uint8(lZ)
	goto by
bz:
	fg = 16
	b9 = 0
	if b8 == b9 {
		cd = b9
		goto ag
	}
	ca = k + fg
	cb = b7 + fg
	fh = b8
eg:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if fi == fj {
		goto eh
	}
	cd = fi - fj
ag:
	if cd == 0 {
		goto Q
	}
	goto bA
eh:
	cc = 1
	fk = fh - cc
	if fk != 0 {
		ca = ca + cc
		cb = cb + cc
		fh = fk
		goto eg
	}
	cd = b9
	goto ag
bB:
	l8 = Fn11774(m, k)
	a = m.M
	l9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ce = l9
	goto bC
bD:
	aH = 0
	goto S
bF:
	aH = 0
	goto S
bG:
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	me = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+9)))
	if me == 1 {
		goto ei
	}
ej:
	Fn11874(m, 64, 8841069, 0)
	a = m.M
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ei:
	mf = *(*int32)(unsafe.Add(a, uint32(aI)))
	mg = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	mh = m.T0[mg].(func(*base.Module, int32) int32)(m, mf)
	a = m.M
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(aI)+9)) = uint8(mh)
	goto ej
bI:
	ft = 20
	goto bJ
bK:
	fx = b + 504
	goto bL
bM:
	fB = fA
	goto bN
bO:
	fC = fA
	goto bP
bS:
	mJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = mJ | 268435456
	goto bT
bW:
	*(*int32)(unsafe.Add(a, _consts[6])) = 0
	goto bX
bY:
	mR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = mR | 512
	goto bZ
b2:
	fU = -1
	goto b3
b5:
	Fn9890(m, b+600, bg, 0, b+560)
	a = m.M
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(F)+4)) = iZ
	fZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f0 = base.I32_wrap_i64(int64(uint64(iZ)>>32)) | fZ<<13&33554432
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = f0
	cp = fZ
	f2 = f0
	goto b6
b7:
	Fn28045(m, Q)
	a = m.M
	g = q
	o = P
	goto d
ah:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = a6
	o7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hl = o7 & 16384
	if hl != 0 {
		goto ek
	}
	ap = a6
el:
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(a7)
	*(*uint16)(unsafe.Add(a, uint32(g)+1)) = uint16(a7)
	if o == a7 {
		goto h
	}
	hn = 12
	if uint32(hn) <= uint32(ap) {
		goto em
	}
	G = ap
en:
	if ap == 0 {
		H = a7
		goto ai
	}
	ho = *(*int32)(unsafe.Add(a, uint32(g)))
	hp = 0
	if ap != 1 {
		goto eo
	}
	hw = ho
	dc = hp
ep:
	pa = *(*int32)(unsafe.Add(a, uint32(o+dc*20)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = int32(int64(int32(uint32(pa)>>19)&192<<(uint(dc<<1+2)%32)) | int64(hw))
	H = G
ai:
	if hl == 0 {
		goto h
	}
	hx = *(*int32)(unsafe.Add(a, uint32(o+H*20)+8))
	if hx&100663296 == 0 {
		goto h
	}
	if 11 < uint32(H) {
		goto h
	}
	aq = int32(uint32(hx)>>19) & 192
	hy = *(*int32)(unsafe.Add(a, uint32(g)))
	hz = (0 - G) & 3
	if hz != 0 {
		goto eq
	}
	de = hy
	df = H
er:
	if 3 <= uint32(G-9) {
		goto es
	}
	hM = de
et:
	*(*int32)(unsafe.Add(a, uint32(g))) = hM
h:
	hN = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hN == 0 {
		goto t
	}
	hO = hN
	dg = l + 12
	hP = 0
eu:
	ba = *(*int32)(unsafe.Add(a, uint32(dg)))
	hQ = int32(*(*uint16)(unsafe.Add(a, uint32(ba)+2)))
	if hQ&7335 == 0 {
		goto ev
	}
ew:
	pc = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	*(*int32)(unsafe.Add(a, _consts[15])) = pc
	pd = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(pd)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ar
	pe = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+600)) = uint8(pe)
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+4)))
	if pf&64 != 0 {
		goto ex
	}
	pg = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = pg + 1
	hR = 262
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = hR
	ph = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+560)) = uint8(ph)
	pi = Fn9901(m, ar)
	a = m.M
	pj = m.ExcPending
	if pj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = pi
	hS = 0
	pk = Fn9866(m, hS, hQ&8+24, hS, b+600)
	a = m.M
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	hT = *(*int32)(unsafe.Add(a, _consts[5]))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+56))
	*(*int32)(unsafe.Add(a, uint32(pk)+16)) = hU
	*(*int32)(unsafe.Add(a, uint32(hT)+56)) = hU + 12
	hV = 0
	pm = Fn9866(m, hV, 137, b+560, hV)
	a = m.M
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	po = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dh = po
ez:
	hW = hP + 1
	if uint32(hW) < uint32(dh) {
		hO = dh
		dg = dg + 4
		hP = hW
		goto eu
	}
	goto t
b8:
	a6 = 0
	goto ah
b9:
	ct = 0
	cu = -1
	goto ck
cb:
	f9 = cq
	goto cc
cd:
	cr = cq
	goto ce
cf:
	gb = cr
	goto cg
ch:
	aO = cr
	goto ci
cl:
	gd = cu
	goto cm
cn:
	ge = cu
	goto co
eA:
	a6 = hk
	goto ah
cq:
	nj = 0
	*(*uint8)(unsafe.Add(a, uint32(cw)+17)) = uint8(nj)
	goto cr
cs:
	nl = Fn11774(m, e)
	a = m.M
	nm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cx = nm
	goto ct
cu:
	aV = 0
	goto X
cw:
	aV = 0
	goto X
cx:
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+9)))
	if nr == 1 {
		goto eB
	}
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	Fn11874(m, 64, 9037474, b+208)
	a = m.M
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eB:
	ns = *(*int32)(unsafe.Add(a, uint32(aW)))
	nt = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	nu = m.T0[nt].(func(*base.Module, int32) int32)(m, ns)
	a = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(aW)+9)) = uint8(nu)
	goto eC
i:
	hk = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(cL) < uint32(hk) {
		z = cL
		goto cp
	}
	goto eA
x:
	if aR == 0 {
		goto i
	}
	Fn9889(m, U+16, aR, 0, 8, 32)
	a = m.M
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(U)+16))
	hd = 8
	if c8 == 0 {
		goto aj
	}
	he = *(*int32)(unsafe.Add(a, uint32(c8)+20))
	if he == 0 {
		goto aj
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(c8)+16))
	a5 = o1
	hf = he << 4
eD:
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(a5+8))))
	if o2 == 0 {
		goto y
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(a5)))
	o3 = *(*int32)(unsafe.Add(a, uint32(c9)+20))
	if o3 != 0 {
		goto y
	}
	hg = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	o4 = *(*int32)(unsafe.Add(a, uint32(hg)+12))
	if o4 != hd {
		goto y
	}
	o5 = Fn28009(m, hg+16, 8868765, hd)
	a = m.M
	if o5 == 0 {
		hj = c9
		goto eE
	}
y:
	hh = 16
	hi = hf - hh
	if hi != 0 {
		a5 = a5 + hh
		hf = hi
		goto eD
	}
aj:
	hj = 0
eE:
	if hj == 0 {
		goto i
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = o6 | 268435456
	goto i
ak:
	Fn9903(m, c7, e, R, p)
	a = m.M
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	U = c7
	goto x
z:
	rt = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = rt
	oX = Fn9635(m, s, e, b+560, c6|am, ao, b+48)
	a = m.M
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	c7 = oX
	goto ak
al:
	c6 = 256
	goto z
eF:
	oV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = oV
	Fn11874(m, 64, 8812833, b - -64)
	a = m.M
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = a4
	if aQ == 0 {
		goto eG
	}
	an = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(an)+4)))
	if oG&64 != 0 {
		ao = an
		goto am
	}
	oH = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = oH + 1
	ao = an
am:
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if oI&1 == 0 {
		goto eH
	}
	rs = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = rs
	hc = Fn9635(m, s, e, b+560, am|768, ao, b+56)
	a = m.M
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	if p != 0 {
		c7 = hc
		goto ak
	}
	U = hc
	goto x
an:
	if am&128 != 0 {
		goto eF
	}
	a4 = 1
	goto j
eI:
	i2 = *(*int64)(unsafe.Add(a, uint32(r)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = i2
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i2
	oC = Fn9853(m, b+104, 0)
	a = m.M
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	oE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = oC
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = oE
	Fn11874(m, 64, 9037316, b+80)
	a = m.M
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eJ:
	oA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = oA
	Fn11874(m, 64, 9033656, b+112)
	a = m.M
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eK:
	Fn11874(m, 64, 8390739, 0)
	a = m.M
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn11874(m, 64, 8583550, 0)
	a = m.M
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn11874(m, 64, 8584645, 0)
	a = m.M
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	i1 = *(*int64)(unsafe.Add(a, uint32(r)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = i1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i1
	ot = Fn9853(m, b+168, 0)
	a = m.M
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	ov = *(*int32)(unsafe.Add(a, uint32(aZ<<2)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ot
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ov
	Fn11874(m, 64, 9037209, b+144)
	a = m.M
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eL:
	Fn11874(m, 64, 8811663, 0)
	a = m.M
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eM:
	Fn11874(m, 64, 8811704, 0)
	a = m.M
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eN:
	Fn11874(m, 64, 8971411, 0)
	a = m.M
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn11874(m, 64, 8601195, 0)
	a = m.M
	op = m.ExcPending
	if op != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	ny = *(*int32)(unsafe.Add(a, _consts[18]))
	cC = *(*int32)(unsafe.Add(a, uint32(ny)+88))
	if e == cC {
		goto aq
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	nz = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	if aX == nz {
		goto eO
	}
eP:
	if aX != 20 {
		goto ar
	}
	rn = *(*int64)(unsafe.Add(a, uint32(e)+16))
	ro = *(*int64)(unsafe.Add(a, uint32(e+24)))
	rp = int64(*(*uint32)(unsafe.Add(a, uint32(e+32))))
	if rn^8315178041243628648|(ro^7307195284741582704)|(rp^1919247457) != 0 {
		goto ar
	}
	nA = 1
	*(*uint8)(unsafe.Add(a, _consts[24])) = uint8(nA)
ar:
	gu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if gu&16384 != 0 {
		goto eN
	}
	gv = 16
	aY = A + gv
	cI = aS & gv
	if cI != 0 {
		goto eQ
	}
	nD = *(*int32)(unsafe.Add(a, uint32(aY)))
	if nD != 0 {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = z + 1
	nG = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+600)) = uint8(nG)
	ai = 63
as:
	aj = aS & 7335
	r = o + z*20
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if nH&64 == 0 {
		goto eS
	}
eT:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = cJ
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	if aQ == cJ {
		cK = cJ
		goto at
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+4)))
	if nJ&64 != 0 {
		cK = ak
		goto at
	}
	nK = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = nK + 1
	cK = ak
at:
	gz = base.B2i32(p|aj != 0)
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = cK
	if aR != 0 {
		goto eU
	}
eV:
	gB = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+599)) = uint8(gB)
	if R == gB {
		goto k
	}
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+616)))
	nN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = nN | 256
	nO = *(*int32)(unsafe.Add(a, uint32(aY)))
	if nO != 0 {
		goto eW
	}
	aZ = 0
eX:
	gC = (gz ^ 1) & base.B2i32(aZ == 1)
	Fn9890(m, b+560, R, gC, b+599)
	a = m.M
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	rq = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = rq
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+599)))
	if nQ != 1 {
		goto l
	}
	S = Fn10027(m, g)
	a = m.M
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = S
	Fn11872(m, 8192, 8942749, b+176)
	a = m.M
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	gD = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if gD&64 != 0 {
		goto l
	}
	nT = *(*int32)(unsafe.Add(a, uint32(S)))
	gE = nT - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = gE
	if gE != 0 {
		goto l
	}
	if gD&128 != 0 {
		goto eY
	}
	Fn9443(m, S)
	a = m.M
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
l:
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if a0&16384 != 0 {
		goto eM
	}
	if a0&131072 != 0 {
		goto eL
	}
	if gC != 0 {
		goto k
	}
	switch aZ {
	case 0, 11:
		goto k
	default:
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+616)))
	if int32(uint32(a0)>>(uint(gF)%32))&1 != 0 {
		goto k
	}
	if a0&32 == 0 {
		goto ap
	}
	if gF != 4 {
		goto ap
	}
	Fn11643(m, cv)
	a = m.M
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
k:
	if aP == -1 {
		al = ai
		goto B
	}
	if uint32(aP) <= uint32(z) {
		al = ai
		goto B
	}
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+600)))
	if nW != 1 {
		al = ai
		goto B
	}
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+599)))
	if nX != 0 {
		goto m
	}
	T = Fn10027(m, g)
	a = m.M
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(gf+aP<<2)))
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)+12))
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = n1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = T
	Fn11872(m, 8192, 8601450, b+128)
	a = m.M
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if gG&64 != 0 {
		goto m
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(T)))
	gH = n3 - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = gH
	if gH != 0 {
		goto m
	}
	if gG&128 != 0 {
		goto eZ
	}
	Fn9443(m, T)
	a = m.M
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
m:
	n5 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+600)) = uint8(n5)
	Fn11805(m, cv)
	a = m.M
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	al = 63
B:
	gI = 0
	a1 = Fn9866(m, gI, al, gI, b+600)
	a = m.M
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = gn
	cL = z + 1
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = cL
	n8 = 8
	*(*uint8)(unsafe.Add(a, uint32(a1)+27)) = uint8(n8)
	n9 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if p|aj != 0 {
		goto e0
	}
	gJ = 0
e1:
	gK = n9 | (aS<<22&33554432 | cI<<23 | gJ)
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = gK
	if al == 63 {
		goto e2
	}
e3:
	if gz == 0 {
		goto i
	}
	cM = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	if s == 0 {
		goto A
	}
	gM = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	oa = *(*int32)(unsafe.Add(a, uint32(gM)+12))
	if oa != 11 {
		goto A
	}
	gN = gM + 16
	gO = 8487986
	if gN == gO {
		goto e4
	}
	cN = gN
	cO = gO
	gP = 11
e5:
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(ob)+uint32(_consts[11]))))
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(oc)+uint32(_consts[11]))))
	if gQ == gR {
		goto e6
	}
	cQ = gQ - gR
au:
	if cQ != 0 {
		goto A
	}
	od = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+4)))
	if od&64 != 0 {
		goto ao
	}
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if oe&1 != 0 {
		goto ao
	}
	if cI != 0 {
		goto eK
	}
	gT = s + 88
	gU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gU == 0 {
		goto e7
	}
	cR = gU
e8:
	cS = *(*int32)(unsafe.Add(a, uint32(gT)+16))
	oh = *(*int32)(unsafe.Add(a, uint32(gT)+12))
	gV = *(*int32)(unsafe.Add(a, uint32(cS+(oh|cR)<<2)))
	if gV == -1 {
		goto e9
	}
	cT = gV + cS
	gW = *(*int32)(unsafe.Add(a, uint32(cT)+20))
	if gW == e {
		cV = cT
		goto av
	}
	a2 = cT
	a3 = gW
fa:
	oi = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	if oi != cR {
		goto C
	}
	if a3 == 0 {
		goto C
	}
	gX = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	oj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if gX != oj {
		goto C
	}
	ok = Fn28009(m, a3+16, e+16, gX)
	a = m.M
	if ok == 0 {
		cV = a2
		goto av
	}
C:
	gY = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	if gY == -1 {
		goto fb
	}
	cU = gY + cS
	gZ = *(*int32)(unsafe.Add(a, uint32(cU)+20))
	if gZ != e {
		a2 = cU
		a3 = gZ
		goto fa
	}
	cV = cU
av:
	cW = cV
aw:
	if cW != 0 {
		goto eJ
	}
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if ol&16 != 0 {
		goto eI
	}
	if aS&128 == 0 {
		goto fc
	}
	am = aj
fd:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 0
	if R != 0 {
		goto fe
	}
	if p == 0 {
		goto an
	}
	a4 = 0
	goto j
eO:
	gp = 16
	cD = 0
	if aX == cD {
		cH = cD
		goto ax
	}
	cE = e + gp
	cF = cC + gp
	gq = aX
ff:
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	if gr == gs {
		goto fg
	}
	cH = gr - gs
ax:
	if cH == 0 {
		goto aq
	}
	goto eP
fg:
	cG = 1
	gt = gq - cG
	if gt != 0 {
		cE = cE + cG
		cF = cF + cG
		gq = gt
		goto ff
	}
	cH = cD
	goto ax
eQ:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = gu | 16384
	gw = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+600)) = uint8(gw)
	nB = *(*int32)(unsafe.Add(a, uint32(aY)))
	if nB == gw {
		ai = 164
		goto as
	}
	Fn11874(m, 64, 8781805, 0)
	a = m.M
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eR:
	nE = 25637712
	gx = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = gx | 320
	gy = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+600)) = uint8(gy)
	Fn9871(m, cv, aY, gy)
	a = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = gx
	ai = 64
	goto as
eS:
	nI = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = nI + 1
	goto eT
eU:
	if p|aj != 0 {
		goto fh
	}
	gA = 0
fi:
	Fn9889(m, g+32, aR, z+1, 32, gA)
	a = m.M
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	goto eV
fh:
	gA = 8
	goto fi
eW:
	aZ = nM
	goto eX
eY:
	Fn28045(m, S)
	a = m.M
	goto l
eZ:
	Fn28045(m, T)
	a = m.M
	goto m
e0:
	gJ = 268435456
	goto e1
e2:
	if R != 0 {
		goto fj
	}
	gL = 1022
fk:
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = gL
	goto e3
fj:
	gL = gK
	goto fk
e4:
	cQ = 0
	goto au
fl:
	cQ = 0
	goto au
e6:
	cP = 1
	gS = gP - cP
	if gS != 0 {
		cN = cN + cP
		cO = cO + cP
		gP = gS
		goto e5
	}
	goto fl
e7:
	of = Fn11774(m, e)
	a = m.M
	og = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cR = og
	goto e8
e9:
	cW = 0
	goto aw
fb:
	cW = 0
	goto aw
fc:
	om = *(*int32)(unsafe.Add(a, uint32(s)+16))
	am = int32(uint32(om)>>9)&128 | aj
	goto fd
fe:
	cX = 0
	Fn9890(m, b+560, R, cX, b+628)
	a = m.M
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = i0
	if i0&144115183780888576 != 0 {
		a4 = cX
		goto j
	}
	if p != 0 {
		a4 = cX
		goto j
	}
	goto an
eG:
	ao = 0
	goto am
eH:
	if p == 0 {
		goto fm
	}
	g0 = 768
	oL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if oL == 0 {
		c6 = g0
		goto z
	}
	cY = 0
	g1 = 1
fn:
	cZ = p + 12 + cY<<2
	c0 = cY
fo:
	g2 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(g2)+32))
	if c1 != 0 {
		goto fp
	}
fq:
	ha = c0 + 1
	oS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(ha) < uint32(oS) {
		cZ = cZ + 4
		c0 = ha
		goto fo
	}
	if g1&1 != 0 {
		c6 = g0
		goto z
	}
	goto al
fm:
	rr = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = rr
	oJ = Fn9635(m, s, e, b+560, am|256, ao, b+40)
	a = m.M
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	U = oJ
	goto x
ay:
	hb = c0 + 1
	oT = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(hb) < uint32(oT) {
		cY = hb
		g1 = 0
		goto fn
	}
	goto al
fp:
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = c1
	oM = *(*int32)(unsafe.Add(a, uint32(g3)+12))
	if oM != 3 {
		goto az
	}
	g4 = g3 + 16
	g5 = 8483396
	if g4 == g5 {
		goto fr
	}
	c2 = g4
	c3 = g5
	g6 = 3
fs:
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(oN)+uint32(_consts[11]))))
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(oO)+uint32(_consts[11]))))
	if g7 == g8 {
		goto ft
	}
	c5 = g7 - g8
aA:
	if c5 != 0 {
		goto az
	}
	oP = int32(*(*uint16)(unsafe.Add(a, uint32(c1))))
	if oP == 287 {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = e
	Fn9902(m, b+636, b+628)
	a = m.M
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+632)))
	if oR != 0 {
		goto ay
	}
	goto fq
fr:
	c5 = 0
	goto aA
fu:
	c5 = 0
	goto aA
ft:
	c4 = 1
	g9 = g6 - c4
	if g9 != 0 {
		c2 = c2 + c4
		c3 = c3 + c4
		g6 = g9
		goto fs
	}
	goto fu
ek:
	hm = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = hm
	ap = hm
	goto el
em:
	G = hn
	goto en
eo:
	hq = ho
	a8 = o + 28
	a9 = 2
	hr = hp
fv:
	o8 = *(*int32)(unsafe.Add(a, uint32(a8-20)))
	hs = 19
	ht = 192
	hu = int32(int64(int32(uint32(o8)>>(uint(hs)%32))&ht<<(uint(a9)%32)) | int64(hq))
	*(*int32)(unsafe.Add(a, uint32(g))) = hu
	o9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	hv = 2
	da = int32(int64(int32(uint32(o9)>>(uint(hs)%32))&ht<<(uint(a9+hv)%32)) | int64(hu))
	*(*int32)(unsafe.Add(a, uint32(g))) = da
	db = hr + hv
	if G&14 != db {
		hq = da
		a8 = a8 + 40
		a9 = a9 + 4
		hr = db
		goto fv
	}
	if G&1 == 0 {
		H = G
		goto ai
	}
	hw = da
	dc = db
	goto ep
eq:
	hA = hy
	dd = H<<1 + 2
	hB = H
	hC = hz
fw:
	hD = 1
	hE = hB + hD
	hF = int32(int64(aq<<(uint(dd)%32)) | int64(hA))
	hG = hC - hD
	if hG != 0 {
		hA = hF
		dd = dd + 2
		hB = hE
		hC = hG
		goto fw
	}
	de = hF
	df = hE
	goto er
es:
	hH = de
	V = df<<1 + 8
	hI = df - 12
fx:
	hJ = 4
	hK = int32(int64(int32(int64(int32(int64(int32(int64(aq<<(uint(V-6)%32))|int64(hH)))|int64(aq<<(uint(V-hJ)%32))))|int64(aq<<(uint(V-2)%32)))) | int64(aq<<(uint(V)%32)))
	hL = hI + hJ
	if hL != 0 {
		hH = hK
		V = V + 8
		hI = hL
		goto fx
	}
	hM = hK
	goto et
ev:
	pb = *(*int32)(unsafe.Add(a, uint32(ba)+28))
	if pb == 0 {
		dh = hO
		goto ez
	}
	goto ew
ex:
	hR = 6
	goto ey
cB:
	pq = *(*int32)(unsafe.Add(a, _consts[6]))
	if pq == 0 {
		goto D
	}
	di = *(*int32)(unsafe.Add(a, uint32(hX)+8))
	hY = *(*int32)(unsafe.Add(a, uint32(di)+12))
	if hY == 11 {
		goto fy
	}
	h6 = di
	h7 = hY
fz:
	if h7 != 10 {
		goto D
	}
	h8 = h6 + 16
	h9 = 8487998
	if h8 == h9 {
		goto fA
	}
	dn = h8
	do = h9
	ia = 10
fB:
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(pv)+uint32(_consts[11]))))
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(pw)+uint32(_consts[11]))))
	if ib == ic {
		goto fC
	}
	dq = ib - ic
aB:
	if dq != 0 {
		goto D
	}
	ie = 8911469
fD:
	Fn11872(m, 8192, ie, 0)
	a = m.M
	px = m.ExcPending
	if px != 0 {
		goto a
	}
D:
	Fn9904(m)
	a = m.M
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[5]))
	dr = *(*int32)(unsafe.Add(a, uint32(as)+64))
	*(*int32)(unsafe.Add(a, uint32(as)+64)) = dr + 1
	ds = *(*int32)(unsafe.Add(a, _consts[14]))
	if uint32(dr) < uint32(ds) {
		goto fE
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = ds << 2
	pA = *(*int32)(unsafe.Add(a, uint32(as)+68))
	ig = Fn9491(m, pA, ds*112)
	a = m.M
	pB = m.ExcPending
	if pB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(as)+68)) = ig
	ih = ig
fF:
	bb = ih + dr*28
	*(*int32)(unsafe.Add(a, uint32(bb)+24)) = 139
	*(*int64)(unsafe.Add(a, uint32(bb)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(bb)+12)) = 4294967295
	pC = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(bb)+20)) = pC
	goto cC
fy:
	hZ = di + 16
	h0 = 8487986
	if hZ == h0 {
		goto fG
	}
	dj = hZ
	dk = h0
	h1 = 11
fH:
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(pr)+uint32(_consts[11]))))
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(ps)+uint32(_consts[11]))))
	if h2 == h3 {
		goto fI
	}
	dm = h2 - h3
aC:
	if dm == 0 {
		ie = 8911422
		goto fD
	}
	pt = *(*int32)(unsafe.Add(a, _consts[5]))
	h5 = *(*int32)(unsafe.Add(a, uint32(pt)+8))
	pu = *(*int32)(unsafe.Add(a, uint32(h5)+12))
	h6 = h5
	h7 = pu
	goto fz
fG:
	dm = 0
	goto aC
fJ:
	dm = 0
	goto aC
fI:
	dl = 1
	h4 = h1 - dl
	if h4 != 0 {
		dj = dj + dl
		dk = dk + dl
		h1 = h4
		goto fH
	}
	goto fJ
fA:
	dq = 0
	goto aB
fK:
	dq = 0
	goto aB
fC:
	dp = 1
	id = ia - dp
	if id != 0 {
		dn = dn + dp
		do = do + dp
		ia = id
		goto fB
	}
	goto fK
fE:
	pz = *(*int32)(unsafe.Add(a, uint32(as)+68))
	ih = pz
	goto fF
cS:
	qS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, _consts[15])) = qS
	Fn9851(m, i, c, 1)
	a = m.M
	qT = m.ExcPending
	if qT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	qQ = *(*int32)(unsafe.Add(a, _consts[6]))
	if qQ != 0 {
		goto fL
	}
	iN = 8653374
fM:
	*(*int32)(unsafe.Add(a, uint32(b))) = iN
	Fn11874(m, 64, 8782480, b)
	a = m.M
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	qO = *(*int32)(unsafe.Add(a, _consts[6]))
	if qO != 0 {
		goto fN
	}
	iM = 8653374
fO:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = iM
	Fn11874(m, 64, 8782568, b+16)
	a = m.M
	qP = m.ExcPending
	if qP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at
	Fn11874(m, 64, 8826814, b+32)
	a = m.M
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	ii = *(*int32)(unsafe.Add(a, uint32(b)+476))
	if ii != 0 {
		goto fP
	}
fQ:
	Fn11320(m, b+456)
	a = m.M
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	goto Y
fP:
	pE = *(*int32)(unsafe.Add(a, uint32(b)+472))
	bc = pE + 20
	ij = ii * 24
fR:
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(bc-12))))
	if pF != 0 {
		goto fS
	}
fT:
	ik = 24
	il = ij - ik
	if il != 0 {
		bc = bc + ik
		ij = il
		goto fR
	}
	goto fQ
fS:
	pG = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = 1
	Fn9905(m, pG, b+600, 2)
	a = m.M
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
	goto fT
cF:
	pK = *(*int32)(unsafe.Add(a, uint32(im)+80))
	io = in
	du = pK
fU:
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	if dv == at {
		goto aD
	}
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	pL = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if dw == pL {
		goto fV
	}
fW:
	it = io - 1
	if it != 0 {
		io = it
		du = du + 4
		goto fU
	}
	goto cG
fV:
	dx = 0
	if dw == dx {
		dB = dx
		goto aE
	}
	dy = dv + 16
	dz = at + 16
	ip = dw
fX:
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	if iq == ir {
		goto fY
	}
	dB = iq - ir
aE:
	if dB == 0 {
		goto aD
	}
	goto fW
fY:
	dA = 1
	is = ip - dA
	if is != 0 {
		dy = dy + dA
		dz = dz + dA
		ip = is
		goto fX
	}
	dB = dx
	goto aE
cH:
	iu = 20
	goto cI
cJ:
	iv = 5
	goto cK
cL:
	pV = *(*int32)(unsafe.Add(a, _consts[5]))
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+28))
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(pW-10))))
	if pX&2 != 0 {
		au = v
		goto g
	}
	goto cM
cP:
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if p3&16 == 0 {
		goto e
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if p4 != 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+508))
	p5 = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if p5 == 0 {
		goto e
	}
	iA = *(*int32)(unsafe.Add(a, uint32(av)+64))
	if iA == 0 {
		goto e
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(av)+68))
	iB = p6 + iA*28
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(iB-4))))
	if p7 != 142 {
		goto e
	}
	iC = *(*int32)(unsafe.Add(a, uint32(av)+56))
	*(*int32)(unsafe.Add(a, uint32(iB-12))) = iC
	*(*int32)(unsafe.Add(a, uint32(av)+56)) = iC + 8
	goto e
cR:
	qv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, _consts[15])) = qv
	qw = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if qw&1 != 0 {
		goto fZ
	}
f0:
	Fn9865(m, 0)
	a = m.M
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	qC = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn11633(m, qC)
	a = m.M
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	iJ = *(*int32)(unsafe.Add(a, _consts[31]))
	if iJ != 0 {
		goto f1
	}
f2:
	iK = *(*int32)(unsafe.Add(a, _consts[26]))
	if iK != 0 {
		goto f3
	}
f4:
	rB = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, _consts[23])) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, _consts[26])) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, _consts[25])) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, _consts[22])) = rE
	rF = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, _consts[16])) = rF
	rG = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, _consts[14])) = rG
	rH = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, _consts[20])) = rH
	qI = 25637616
	qJ = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = qJ - 1
	goto u
cQ:
	p8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, _consts[15])) = p8
	p9 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn9612(m, p9, c, i, 64)
	a = m.M
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	goto cT
cU:
	aw = *(*int32)(unsafe.Add(a, _consts[5]))
	dC = *(*int32)(unsafe.Add(a, uint32(aw)+64))
	*(*int32)(unsafe.Add(a, uint32(aw)+64)) = dC + 1
	dD = *(*int32)(unsafe.Add(a, _consts[14]))
	if uint32(dC) < uint32(dD) {
		goto f5
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = dD << 2
	qh = *(*int32)(unsafe.Add(a, uint32(aw)+68))
	iD = Fn9491(m, qh, dD*112)
	a = m.M
	qi = m.ExcPending
	if qi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+68)) = iD
	iE = iD
f6:
	be = iE + dC*28
	*(*int32)(unsafe.Add(a, uint32(be)+24)) = 101
	*(*int64)(unsafe.Add(a, uint32(be)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(be)+12)) = 4294967295
	qj = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(be)+20)) = qj
	goto cV
f5:
	qg = *(*int32)(unsafe.Add(a, uint32(aw)+68))
	iE = qg
	goto f6
cW:
	Fn9443(m, iF)
	a = m.M
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = 0
	goto cX
cY:
	Fn11320(m, iG)
	a = m.M
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	qp = *(*int32)(unsafe.Add(a, _consts[26]))
	Fn9487(m, qp)
	a = m.M
	qq = m.ExcPending
	if qq != 0 {
		goto a
	}
	goto cZ
fZ:
	ax = *(*int32)(unsafe.Add(a, _consts[5]))
	dE = *(*int32)(unsafe.Add(a, uint32(ax)+64))
	*(*int32)(unsafe.Add(a, uint32(ax)+64)) = dE + 1
	dF = *(*int32)(unsafe.Add(a, _consts[14]))
	if uint32(dE) < uint32(dF) {
		goto f7
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = dF << 2
	qy = *(*int32)(unsafe.Add(a, uint32(ax)+68))
	iH = Fn9491(m, qy, dF*112)
	a = m.M
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+68)) = iH
	iI = iH
f8:
	bf = iI + dE*28
	*(*int32)(unsafe.Add(a, uint32(bf)+24)) = 101
	*(*int64)(unsafe.Add(a, uint32(bf)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(bf)+12)) = 4294967295
	qA = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(bf)+20)) = qA
	goto f0
f7:
	qx = *(*int32)(unsafe.Add(a, uint32(ax)+68))
	iI = qx
	goto f8
f1:
	Fn9443(m, iJ)
	a = m.M
	qE = m.ExcPending
	if qE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = 0
	goto f2
f3:
	Fn11320(m, iK)
	a = m.M
	qF = m.ExcPending
	if qF != 0 {
		goto a
	}
	qG = *(*int32)(unsafe.Add(a, _consts[26]))
	Fn9487(m, qG)
	a = m.M
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	goto f4
fN:
	iM = 8880734
	goto fO
fL:
	iN = 8880734
	goto fM
}
func Fn19920(m *base.Module, l0 int32, l1 int32) {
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
	Fn20387(m, l0, y, 1)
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
	Fn20133(m, l0, J)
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
	T = Fn20167(m, R+24, S, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
s:
	Fn20326(m, l0, j)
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
	aa = Fn20167(m, Y+56, Z, k)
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
	Fn20356(m, l0, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn20356(m, l0, ag)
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
	ap = *(*int32)(unsafe.Add(a, _consts[40]))
	if ap != 0 {
		goto ad
	}
ae:
	ax = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn19923(m, l0, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto j
ad:
	aq = *(*int32)(unsafe.Add(a, _consts[42]))
	ar = m.T0[aq].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = 25704416
	au = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = au - ar
	av = 25704452
	aw = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = aw - 1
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
	aL = *(*int32)(unsafe.Add(a, _consts[40]))
	if aL != 0 {
		goto ah
	}
ai:
	aT = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn19923(m, l0, d)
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
	aM = *(*int32)(unsafe.Add(a, _consts[42]))
	aN = m.T0[aM].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = 25704416
	aQ = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = aQ - aN
	aR = 25704452
	aS = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = aS - 1
	goto ai
u:
	a3 = *(*int32)(unsafe.Add(a, _consts[40]))
	if a3 != 0 {
		goto aj
	}
ak:
	bb = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn19923(m, l0, e)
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
	a4 = *(*int32)(unsafe.Add(a, _consts[42]))
	a5 = m.T0[a4].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = 25704416
	a8 = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = a8 - a5
	a9 = 25704452
	ba = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = ba - 1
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
	bl = *(*int32)(unsafe.Add(a, _consts[40]))
	if bl != 0 {
		goto an
	}
ao:
	bt = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn19923(m, l0, f)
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
	bm = *(*int32)(unsafe.Add(a, _consts[42]))
	bn = m.T0[bm].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = 25704416
	bq = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = bq - bn
	br = 25704452
	bs = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = bs - 1
	goto ao
k:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if bC != 0 {
		goto ap
	}
	if c == 0 {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, _consts[40]))
	if bE != 0 {
		goto aq
	}
ar:
	bM = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn19923(m, l0, c)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto d
aq:
	bF = *(*int32)(unsafe.Add(a, _consts[42]))
	bG = m.T0[bF].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = 25704416
	bJ = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = bJ - bG
	bK = 25704452
	bL = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = bL - 1
	goto ar
m:
	bZ = *(*int32)(unsafe.Add(a, _consts[40]))
	if bZ != 0 {
		goto as
	}
at:
	b7 = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn19923(m, l0, g)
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
	b0 = *(*int32)(unsafe.Add(a, _consts[42]))
	b1 = m.T0[b0].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = 25704416
	b4 = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = b4 - b1
	b5 = 25704452
	b6 = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = b6 - 1
	goto at
o:
	cg = *(*int32)(unsafe.Add(a, _consts[40]))
	if cg != 0 {
		goto au
	}
av:
	co = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn19923(m, l0, h)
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
	ch = *(*int32)(unsafe.Add(a, _consts[42]))
	ci = m.T0[ch].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = 25704416
	cl = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = cl - ci
	cm = 25704452
	cn = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = cn - 1
	goto av
M:
	Fn20133(m, l0, L)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto N
q:
	cy = *(*int32)(unsafe.Add(a, _consts[40]))
	if cy != 0 {
		goto aw
	}
ax:
	cG = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn19923(m, l0, l1)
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
	cz = *(*int32)(unsafe.Add(a, _consts[42]))
	cA = m.T0[cz].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = 25704416
	cD = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = cD - cA
	cE = 25704452
	cF = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = cF - 1
	goto ax
}
func Fn19924(m *base.Module, l0 int32, l1 int32) {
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
	Fn20388(m, l0, t)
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
	Fn19924(m, l0, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = b
	goto b
j:
	Fn19924(m, l0, i)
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
	Fn20387(m, l0, e, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
l:
	Fn20133(m, l0, e)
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
	F = *(*int32)(unsafe.Add(a, _consts[40]))
	if F != 0 {
		goto t
	}
u:
	O = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn19923(m, l0, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto e
t:
	G = *(*int32)(unsafe.Add(a, _consts[42]))
	H = m.T0[G].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 25704416
	K = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = K - H
	L = 25704452
	N = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = N - 1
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
	Z = *(*int32)(unsafe.Add(a, _consts[40]))
	if Z != 0 {
		goto y
	}
z:
	ah = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn19923(m, l0, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
y:
	aa = *(*int32)(unsafe.Add(a, _consts[42]))
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = 25704416
	ae = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = ae - ab
	af = 25704452
	ag = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = ag - 1
	goto z
}
func Fn20133(m *base.Module, l0 int32, l1 int32) {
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
	Fn19924(m, l0, e)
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
	t = *(*int32)(unsafe.Add(a, _consts[40]))
	if t != 0 {
		goto m
	}
n:
	B = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn19923(m, l0, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
m:
	u = *(*int32)(unsafe.Add(a, _consts[42]))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 25704416
	y = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = y - v
	z = 25704452
	A = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = A - 1
	goto n
e:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if I != 0 {
		goto o
	}
	K = *(*int32)(unsafe.Add(a, _consts[40]))
	if K != 0 {
		goto p
	}
q:
	T = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn19923(m, l0, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
p:
	L = *(*int32)(unsafe.Add(a, _consts[42]))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 25704416
	Q = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = Q - N
	R = 25704452
	S = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = S - 1
	goto q
}
func Fn20326(m *base.Module, l0 int32, l1 int32) {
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
	Fn19924(m, l0, d)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto l
	}
a:
	return
m:
	Fn20133(m, l0, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto n
e:
	p = *(*int32)(unsafe.Add(a, _consts[40]))
	if p != 0 {
		goto r
	}
s:
	x = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn19923(m, l0, b)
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
	q = *(*int32)(unsafe.Add(a, _consts[42]))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 25704416
	u = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = u - r
	v = 25704452
	w = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = w - 1
	goto s
j:
	Z = *(*int32)(unsafe.Add(a, _consts[40]))
	if Z != 0 {
		goto t
	}
u:
	ah = *(*int32)(unsafe.Add(a, _consts[41]))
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
	H = *(*int32)(unsafe.Add(a, _consts[40]))
	if H != 0 {
		goto v
	}
w:
	Q = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn19923(m, l0, c)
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
	I = *(*int32)(unsafe.Add(a, _consts[42]))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 25704416
	N = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = N - J
	O = 25704452
	P = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = P - 1
	goto w
i:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if X == 0 {
		goto j
	}
	Fn19923(m, l0, l1)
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
	aa = *(*int32)(unsafe.Add(a, _consts[42]))
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = 25704416
	ae = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = ae - ab
	af = 25704452
	ag = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = ag - 1
	goto u
}
func Fn20356(m *base.Module, l0 int32, l1 int32) {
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
	Fn20386(m, l0, g)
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
	Fn19924(m, l0, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto g
h:
	Fn20133(m, l0, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto i
j:
	Fn20387(m, l0, e, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto k
l:
	Fn19924(m, l0, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto m
b:
	u = *(*int32)(unsafe.Add(a, _consts[40]))
	if u != 0 {
		goto o
	}
p:
	C = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn19923(m, l0, l1)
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
	v = *(*int32)(unsafe.Add(a, _consts[42]))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 25704416
	z = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = z - w
	A = 25704452
	B = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = B - 1
	goto p
}
func Fn20386(m *base.Module, l0 int32, l1 int32) {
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
	Fn20133(m, l0, o)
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
	Fn19920(m, l0, i)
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
	Fn19924(m, l0, k)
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
	z = *(*int32)(unsafe.Add(a, _consts[40]))
	if z != 0 {
		goto F
	}
G:
	H = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn19923(m, l0, b)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto d
	}
a:
	return
F:
	A = *(*int32)(unsafe.Add(a, _consts[42]))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 25704416
	E = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = E - B
	F = 25704452
	G = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = G - 1
	goto G
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if P != 0 {
		goto H
	}
	R = *(*int32)(unsafe.Add(a, _consts[40]))
	if R != 0 {
		goto I
	}
J:
	Z = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn19923(m, l0, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto e
I:
	S = *(*int32)(unsafe.Add(a, _consts[42]))
	T = m.T0[S].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = 25704416
	W = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = W - T
	X = 25704452
	Y = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = Y - 1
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
	Fn20387(m, l0, n, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto L
o:
	ak = *(*int32)(unsafe.Add(a, _consts[40]))
	if ak != 0 {
		goto N
	}
O:
	as = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn19923(m, l0, d)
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
	al = *(*int32)(unsafe.Add(a, _consts[42]))
	am = m.T0[al].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = 25704416
	ap = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = ap - am
	aq = 25704452
	ar = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = ar - 1
	goto O
i:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if aA != 0 {
		goto P
	}
	aC = *(*int32)(unsafe.Add(a, _consts[40]))
	if aC != 0 {
		goto Q
	}
R:
	aK = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn19923(m, l0, e)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
Q:
	aD = *(*int32)(unsafe.Add(a, _consts[42]))
	aE = m.T0[aD].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = 25704416
	aH = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = aH - aE
	aI = 25704452
	aJ = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = aJ - 1
	goto R
j:
	aU = *(*int32)(unsafe.Add(a, _consts[40]))
	if aU != 0 {
		goto S
	}
T:
	a2 = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn19923(m, l0, f)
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
	aV = *(*int32)(unsafe.Add(a, _consts[42]))
	aW = m.T0[aV].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = 25704416
	aZ = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = aZ - aW
	a0 = 25704452
	a1 = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = a1 - 1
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
	Fn19925(m, l0, k)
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
	bk = *(*int32)(unsafe.Add(a, _consts[40]))
	if bk != 0 {
		goto V
	}
W:
	bs = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn19923(m, l0, l1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	return
V:
	bl = *(*int32)(unsafe.Add(a, _consts[42]))
	bm = m.T0[bl].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = 25704416
	bp = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = bp - bm
	bq = 25704452
	br = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = br - 1
	goto W
}
func Fn20387(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn20386(m, l0, A)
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
	Fn20133(m, l0, l)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto l
	}
a:
	return
m:
	Fn19924(m, l0, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto n
o:
	Fn20133(m, l0, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto p
q:
	Fn19924(m, l0, p)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto r
s:
	Fn20133(m, l0, q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto t
u:
	Fn19924(m, l0, r)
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
	Fn20389(m, l0, e)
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
	S = *(*int32)(unsafe.Add(a, _consts[40]))
	if S != 0 {
		goto F
	}
G:
	aa = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn19923(m, l0, c)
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
	T = *(*int32)(unsafe.Add(a, _consts[42]))
	U = m.T0[T].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 25704416
	X = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = X - U
	Y = 25704452
	Z = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = Z - 1
	goto G
z:
	f = u
H:
	v = *(*int32)(unsafe.Add(a, uint32(f)+36))
	Fn20388(m, l0, f)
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
	al = *(*int32)(unsafe.Add(a, _consts[40]))
	if al != 0 {
		goto O
	}
P:
	at = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn19923(m, l0, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
O:
	am = *(*int32)(unsafe.Add(a, _consts[42]))
	an = m.T0[am].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = 25704416
	aq = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = aq - an
	ar = 25704452
	as = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = as - 1
	goto P
}
func Fn20388(m *base.Module, l0 int32, l1 int32) {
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
	Fn19924(m, l0, f)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto o
	}
a:
	return
p:
	Fn20133(m, l0, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto q
r:
	Fn20133(m, l0, h)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto s
t:
	Fn19924(m, l0, i)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto u
v:
	Fn19924(m, l0, j)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto w
d:
	x = *(*int32)(unsafe.Add(a, _consts[40]))
	if x != 0 {
		goto D
	}
E:
	F = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn19923(m, l0, b)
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
	y = *(*int32)(unsafe.Add(a, _consts[42]))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 25704416
	C = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = C - z
	D = 25704452
	E = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = E - 1
	goto E
f:
	ag = *(*int32)(unsafe.Add(a, _consts[40]))
	if ag != 0 {
		goto F
	}
G:
	ao = *(*int32)(unsafe.Add(a, _consts[41]))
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
	P = *(*int32)(unsafe.Add(a, _consts[40]))
	if P != 0 {
		goto I
	}
J:
	X = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn19923(m, l0, c)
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
	Q = *(*int32)(unsafe.Add(a, _consts[42]))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 25704416
	U = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = U - R
	V = 25704452
	W = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = W - 1
	goto J
g:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if ae == 0 {
		goto f
	}
	Fn19923(m, l0, l1)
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
	ah = *(*int32)(unsafe.Add(a, _consts[42]))
	ai = m.T0[ah].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = 25704416
	al = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = al - ai
	am = 25704452
	an = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = an - 1
	goto G
}
func Fn20389(m *base.Module, l0 int32, l1 int32) {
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
	Fn20133(m, l0, c)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto e
	}
a:
	return
f:
	Fn20387(m, l0, d, 1)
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
	o = *(*int32)(unsafe.Add(a, _consts[40]))
	if o != 0 {
		goto k
	}
l:
	w = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn19923(m, l0, b)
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
	p = *(*int32)(unsafe.Add(a, _consts[42]))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 25704416
	t = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = t - q
	u = 25704452
	v = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = v - 1
	goto l
}
func Fn20660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) {
	a := m.M
	var e, i2, l, eJ, eK, bp, i3, i4, bq, eL, c, L, eM, eN, eO, br int32
	var aF, aG, ao, eP, w, cY, x, y, bs, aH, i5, cZ, i6, i7, eQ, eR int32
	var eS, i8, eT, c0, i9, aI, bt, ja, bu, ap, eU, eV, jb, bv, bw, bx int32
	var jc, jd, je, c1, c2, eW, eX, c3, eY, eZ, jf, e0, e1, e2, by, jg int32
	var jh, bz, ab, bA, ji, e3, jj, jk, jl, bB, e4, c4, jm, c5, jn, jo int32
	var c6, e5, e6, e7, jp, jq, bC, aJ, jr, js, jt, ju, jv, jw, jx, e8 int32
	var e9, c7, jy, jz, jA, jB, u, jC, c8, jD, jE, jF, jG, bD, F, jH int32
	var jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX int32
	var jY, jZ, j0, fa, j1, fb, j2, j3, c9, j4, j5, j6, j7, aK, fc, z int32
	var A, fd, fe, aL, aq, da, bE, j8, j9, aM, bF, ka, kb, ff, bG, aN int32
	var fg, db, bH, kc, kd, ke, dc, fh, kf, fi, fj, fk, kg, kh, bI, ki int32
	var kj, kk, dd, kl, fl, km, kn, ko, bJ, fm, ar, kp, fn, kq, kr, ks int32
	var kt, ku, kv, kw, v, fo, de, kx, ky, bK, kz, kA, kB, kC, bL, fp int32
	var df, kD, kE, kF, kG, fq, kH, fr, kI, kJ, bM, fs, ft, bN, kK, kL int32
	var kM, kN, kO, fu, dg, fv, kP, fw, bO, aO, dh, kQ, fx, fy, fz, di int32
	var fA, fB, fC, fD, bP, fE, fF, fG, kR, kS, kT, kU, P, fH, as, bQ int32
	var kV, dj, bR, aP, fI, fJ, dk, aQ, bS, aR, fK, kW, fL, fM, bT, fN int32
	var fO, fP, bU, dl, bV, kX, fQ, fR, fS, ac, aS, G, at, aT, kY, kZ int32
	var k0, fT, k1, k2, fU, fV, k3, fW, k4, k5, bW, dm, fX, fY, fZ, dn int32
	var f0, f1, do, f2, k6, k7, f3, f4, f5, f6, f7, f8, f9, bX, k8, k9 int32
	var dp, dq, dr, ga, la, lb, gb, gc, ds, lc, ld, gd, ge, gf, le, bY int32
	var dt, lf, gg, lg, lh, li, bZ, gh, lj, gi, ad, au, aU, gj, gk, aV int32
	var gl, gm, du, av, lk, ll, gn, lm, gp, b0, aW, b1, ln, dv, lo, lp int32
	var lq, b2, lr, aw, Q, R, ls, dw, lt, dx, lu, lv, gq, lw, b3, lx int32
	var H, b4, ly, lz, lA, lB, aX, b5, lC, lD, aY, lE, lF, lG, lH, aZ int32
	var gr, lI, gs, gt, gu, dy, lJ, dz, lK, lL, lM, gv, lN, b6, lO, gw int32
	var gx, lP, lQ, lR, dA, lS, gy, lT, lU, lV, b7, gz, S, T, gA, gB int32
	var b8, lW, lX, lY, lZ, ma, b9, mb, dB, mc, md, me, ca, mf, cb, mg int32
	var dC, mh, mi, mj, cc, mk, gC, ml, mm, mn, mo, gD, gE, ax, ae, af int32
	var ag, ah, ay, ai, mp, mq, dD, dE, a0, gF, dF, d, h, dG, U, dH int32
	var cd, aj, gG, gH, gI, ce, cf, b, g, dI, k, a1, az, cg, gJ, n int32
	var gK, I, gL, mr, gM, gN, gO, gP, o, p, B, dJ, gQ, gR, ms, gS int32
	var gT, mt, mu, mv, ch, mw, aA, mx, my, gU, aB, mz, mA, mB, gV, mC int32
	var i, a2, ak, mD, C, mE, gW, dK, mF, gX, mG, mH, mI, ci, gY, dL int32
	var gZ, g0, mJ, mK, cj, mL, mM, mN, ck, J, mO, al, mP, N, dM, mQ int32
	var g1, g2, mR, mS, cl, mT, mU, mV, mW, g3, dN, mX, mY, mZ, m0, a3 int32
	var g4, cm, m1, dO, cn, aC, g5, g6, m2, co, cp, cq, m3, m4, m5, dP int32
	var dQ, g7, g8, dR, g9, ha, m6, hb, hc, hd, cr, m7, m8, cs, he, hf int32
	var dS, m9, na, nb, nc, a4, hg, hh, hi, nd, dT, dU, dV, ne, nf, ng int32
	var nh, a5, ni, hj, hk, ct, nj, nk, nl, nm, nn, dW, hl, hm, cu, no int32
	var np, nq, nr, ns, nt, hn, ho, hp, a6, nu, nv, nw, nx, hq, ny, nz int32
	var hr, nA, nB, nC, dX, hs, ht, dY, hu, hv, hw, dZ, cv, hx, nD, nE int32
	var hy, hz, hA, hB, hC, hD, hE, cw, nF, nG, d0, d1, d2, hF, nH, nI int32
	var hG, hH, d3, nJ, hI, hJ, cx, nK, nL, nM, nN, nO, O, hK, cy, nP int32
	var nQ, nR, nS, a7, d4, hL, hM, nT, hN, hO, nU, hP, hQ, hR, j, nV int32
	var d5, nW, nX, nY, nZ, a8, hS, d6, n0, n1, n2, n3, a9, hT, n4, n5 int32
	var n6, cz, hU, hV, n7, n8, n9, d7, d8, oa, hW, cA, hX, d9, ob, oc int32
	var od, oe, ba, hY, of, hZ, og, h0, oh, V, h1, h2, ea, h3, oi, h4 int32
	var h5, bb, oj, ok, ol, om, eb, ec, on, ed, ee, oo, K, op, ef, cB int32
	var aD, h6, h7, oq, cC, cD, cE, or, os, ot, eg, eh, h8, h9, ei, ia int32
	var ib, ou, ic, id, ie, cF, ov, ow, cG, ox, oy, ig, oz, oA, ih, oB int32
	var oC, oD, ej, oE, ii, oF, oG, oH, cH, ij, cI, ik, il, im, ek, oI int32
	var in, oJ, oK, oL, cJ, oM, el, oN, io, oO, oP, oQ, cK, oR, ip, em int32
	var oS, oT, oU, oV, cL, cM, oW, en, oX, oY, oZ, cN, o0, iq, ir, cO int32
	var o1, o2, o3, o4, o5, is, o6, bc, o7, eo, o8, o9, pa, pb, bd, it int32
	var ep, iu, pc, pd, pe, W, eq, pf, pg, ph, pi, iv, pj, pk, pl, pm int32
	var pn, iw, po, ix, iy, pp, pq, pr, ps, pt, iz, X, Y, Z, iA, iB int32
	var cP, pu, pv, pw, px, py, er, pz, pA, iC, be, pB, pC, pD, es, pE int32
	var iD, pF, pG, pH, cQ, iE, pI, pJ, pK, pL, iF, D, q, r, E, s int32
	var t, cR, iG, pM, pN, iH, iI, et, iJ, eu, ev, aE, ew, cS, am, bf int32
	var ex, f, ey, ez, cT, eA, eB, eC, aa, bg, eD, bh, eE, eF, pO, iK int32
	var pP, pQ, pR, cU, iL, pS, pT, pU, pV, iM, eG, pW, pX, pY, pZ, bi int32
	var iN, an, p0, p1, p2, p3, bj, cV, p4, p5, bk, p6, p7, p8, p9, bl int32
	var qa, qb, iO, qc, qd, qe, cW, iP, iQ, cX, qf, qg, qh, qi, qj, qk int32
	var iR, iS, iT, eH, ql, qm, qn, qo, bm, qp, iU int32
	var eI, iV, iW, qq, iX, iY, iZ, i0, bn, qr, bo, i1 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jE, jT, jV, j5, kc, km, lg, lz, lF, lL, lT, mG, mY, na, nf, nX
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = n1, oc, on, ox, oF, oJ, oO, oT, o9, pm, pF, pP, pX, p1, p7, qc
	_ = qm
	e = 0
	i2 = m.G0
	l = i2 - 48
	m.G0 = l
	eJ = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if eJ&128 == e {
		goto ao
	}
	eK = l1 + 8
ap:
	bp = *(*int32)(unsafe.Add(a, uint32(eK)))
	i3 = int32(*(*uint16)(unsafe.Add(a, uint32(bp)+55)))
	if i3&3 != 2 {
		eK = bp + 20
		goto ap
	}
	i4 = int32(*(*uint16)(unsafe.Add(a, uint32(bp)+50)))
	bq = bp
	eL = i4
aq:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eJ&2048 == 0 {
		goto E
	}
	eM = int32(*(*int16)(unsafe.Add(a, uint32(l1)+34)))
	eN = 1
	eO = l5 + eN
	br = eN
	aF = e
	aG = e
	ao = e
p:
	if 0 < eM {
		goto ar
	}
	aL = aF
	aq = aG
as:
	if (ao|base.B2i32(aL|aq == 0))&1 != 0 {
		goto E
	}
	da = 1
	bE = 0
	if aq <= bE {
		br = bE
		aF = aL
		aG = aq
		ao = da
		goto p
	}
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if j8&96 == 0 {
		br = bE
		aF = aL
		aG = aq
		ao = da
		goto p
	}
	Fn20658(m, l0, eO, l1)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	br = bE
	aF = aL
	aG = aq
	ao = da
	goto p
ao:
	bq = e
	eL = 1
	goto aq
E:
	aM = 0
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bF == aM {
		bO = aM
		goto F
	}
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(L)+33)))
	if ka&2 != 0 {
		bO = aM
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l5 ^ -1
	kb = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 0 < kb {
		goto at
	}
	fw = aM
au:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	bO = fw
F:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dh = 1
	if l12 == 0 {
		goto av
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(l12)))
	if kQ == 0 {
		goto aw
	}
	if aO == 0 {
		ac = l8
		aS = aO
		G = l12
		at = e
		aT = dh
		goto q
	}
	di = 0
	fA = aO
	fB = di
	fC = di
	fD = di
ax:
	bP = fB + 10
	fE = fC + 8
	fF = fD + 1
	fG = *(*int32)(unsafe.Add(a, uint32(fA)+20))
	if fG != 0 {
		fA = fG
		fB = bP
		fC = fE
		fD = fF
		goto ax
	}
	iV = base.I64_extend_i32_u(bP)
	if L != 0 {
		goto ay
	}
	kT = Fn19930(m, iV)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	P = kT
az:
	if P == 0 {
		iU = l
		goto G
	}
	if bP != 0 {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(l12)+24)) = P
	fH = fE + P
	as = 0
	bQ = l12
aC:
	kV = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if kV != 0 {
		goto aD
	}
	fO = as
aE:
	fP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if fP != 0 {
		goto aF
	}
aG:
	ac = l8
	aS = fF
	G = l12
	at = P
	aT = 0
q:
	iW = *(*int64)(unsafe.Add(a, uint32(L)+32))
	if iW&24576 == 0 {
		goto aH
	}
	if iW&8192 == 0 {
		goto j
	}
	kY = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if kY == 0 {
		goto aI
	}
aJ:
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if k2&1 != 0 {
		goto j
	}
	fU = 0
	fV = Fn20640(m, l0, l1, 129, fU, fU)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	if fV != 0 {
		gf = fV
		goto H
	}
j:
	fW = 0
	k4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	qq = *(*int64)(unsafe.Add(a, uint32(k4)+32))
	if qq&16384 == 0 {
		goto r
	}
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if k5 != 0 {
		goto r
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	dm = *(*int32)(unsafe.Add(a, uint32(l1)))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	if fX == 0 {
		goto aK
	}
	fY = fX
	fZ = 0
	dn = dm + 1
aL:
	f0 = (fZ + fY&223) * -1640531535
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	if f1 != 0 {
		fY = f1
		fZ = f0
		dn = dn + 1
		goto aL
	}
	do = f0
aM:
	f2 = *(*int32)(unsafe.Add(a, uint32(bW)+68))
	if f2 != 0 {
		goto aN
	}
	f4 = bW + 60
	f5 = bW - -64
aO:
	f6 = 25704900
	f7 = *(*int32)(unsafe.Add(a, uint32(f4)))
	if f7 == 0 {
		ds = f6
		goto s
	}
	f8 = f5
	f9 = f7
aP:
	bX = *(*int32)(unsafe.Add(a, uint32(f8)))
	k8 = *(*int32)(unsafe.Add(a, uint32(bX)+16))
	if do != k8 {
		goto I
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	dp = k9
	dq = dm
aQ:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	if dr == ga {
		goto aR
	}
	la = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+uint32(_consts[45]))))
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(ga)+uint32(_consts[45]))))
	if la != lb {
		goto I
	}
aS:
	gb = 1
	dp = dp + gb
	dq = dq + gb
	goto aQ
ar:
	eP = 0
	w = eP
	cY = eP
	x = aF
	y = aG
aT:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = bs + w*12
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+4)))
	cZ = i5 & 15
	if cZ == 0 {
		z = x
		A = y
		goto c
	}
	i6 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+32)))
	if w == i6 {
		z = x
		A = y
		goto c
	}
	i7 = int32(*(*uint16)(unsafe.Add(a, uint32(aH)+10)))
	eQ = i7 & 96
	eR = 0
	eS = base.B2i32(eQ == eR)
	if (ao|eS)&1 == eR {
		goto aU
	}
	if l11 == 0 {
		goto J
	}
	if eQ != 0 {
		goto J
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(l11+w<<2)))
	if i8 < 0 {
		z = x
		A = y
		goto c
	}
J:
	if cZ == 11 {
		goto aV
	}
	eT = cZ
aW:
	if l8 == 11 {
		goto aX
	}
	c0 = l8
aY:
	if c0 == 5 {
		goto aZ
	}
	if eS&(br^-1) != 0 {
		z = x
		A = y
		goto c
	}
	aI = c0
K:
	bt = base.I32_extend16_s(w)
	if bt < 0 {
		bz = bt
		goto t
	}
	ja = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if ja&32 == 0 {
		bz = bt
		goto t
	}
	if w&65535 == 0 {
		goto a0
	}
	bu = 0
	if 3 <= uint32(w-1) {
		goto a1
	}
	eW = bu
	eX = bu
a2:
	c3 = bs + eX*12 + 10
	eY = eW
	eZ = cY & 3
a3:
	jf = int32(*(*uint16)(unsafe.Add(a, uint32(c3))))
	e0 = 1
	e1 = int32(uint32(jf^-1)>>5)&e0 + eY
	e2 = eZ - e0
	if e2 != 0 {
		c3 = c3 + 12
		eY = e1
		eZ = e2
		goto a3
	}
	by = e1
L:
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(bs+bt*12)+10)))
	if jg&32 == 0 {
		goto a4
	}
	jh = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+36)))
	bz = jh + (w - by)
t:
	ab = eO + base.I32_extend16_s(bz)
	switch aI - 1 {
	case 0, 2:
		goto M
	case 1:
		goto a5
	default:
	case 4:
		goto a6
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	j4 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if j4 <= c9 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = c9 + 1
	j7 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aK = j7 + c9*20
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = fc
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = fc
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = l9
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(aK))) = 51
	z = x
	A = y
c:
	fd = 1
	fe = w + fd
	if fe != eM {
		w = fe
		cY = cY + fd
		x = z
		y = A
		goto aT
	}
	aL = z
	aq = A
	goto as
aU:
	z = x + 1
	A = y
	goto c
aV:
	eT = 2
	goto aW
aX:
	c0 = eT
	goto aY
aZ:
	if ao&1 == 0 {
		goto a8
	}
a9:
	aI = 2
	goto K
a8:
	i9 = int32(*(*uint16)(unsafe.Add(a, uint32(aH)+8)))
	if i9 != 0 {
		aI = 5
		goto K
	}
	goto a9
a0:
	by = 0
	goto L
a1:
	ap = bs + 46
	eU = bu
	eV = bu
ba:
	jb = int32(*(*uint16)(unsafe.Add(a, uint32(ap-36))))
	bv = -1
	bw = 5
	bx = 1
	jc = int32(*(*uint16)(unsafe.Add(a, uint32(ap-24))))
	jd = int32(*(*uint16)(unsafe.Add(a, uint32(ap-12))))
	je = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	c1 = int32(uint32(jb^bv)>>(uint(bw)%32))&bx + eU + int32(uint32(jc^bv)>>(uint(bw)%32))&bx + int32(uint32(jd^bv)>>(uint(bw)%32))&bx + int32(uint32(je^bv)>>(uint(bw)%32))&bx
	c2 = eV + 4
	if w&2147450876 != c2 {
		ap = ap + 48
		eU = c1
		eV = c2
		goto ba
	}
	if w&3 == 0 {
		by = c1
		goto L
	}
	eW = c1
	eX = c2
	goto a2
a4:
	bz = by
	goto t
M:
	jA = *(*int32)(unsafe.Add(a, uint32(l1)))
	jB = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = jB
	*(*int32)(unsafe.Add(a, uint32(l))) = jA
	u = Fn20114(m, L, 8562526, l)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	jD = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if jD <= c8 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = c8 + 1
	jG = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bD = jG + c8*20
	*(*int32)(unsafe.Add(a, uint32(bD)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(bD))) = 5579162517575
bc:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(F)+87)))
	if jH != 0 {
		goto bd
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	fa = jZ + j0*20
	*(*int32)(unsafe.Add(a, uint32(fa-4))) = u
	j1 = 249
	*(*uint8)(unsafe.Add(a, uint32(fa-19))) = uint8(j1)
f:
	fb = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if fb <= 0 {
		z = x
		A = y
		goto c
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	j3 = 1
	*(*uint16)(unsafe.Add(a, uint32(j2+fb*20-18))) = uint16(j3)
	z = x
	A = y
	goto c
a5:
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if e9 != 0 {
		goto be
	}
	c7 = l0
bf:
	jy = int32(*(*uint16)(unsafe.Add(a, uint32(c7)+27)))
	jz = jy | 2
	*(*uint16)(unsafe.Add(a, uint32(c7)+27)) = uint16(jz)
	goto M
a6:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ji = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if ji <= bA {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bA + 1
	jl = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bB = jl + bA*20
	*(*int32)(unsafe.Add(a, uint32(bB)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(bB))) = 52
	e4 = bA
bh:
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(aH)+8)))
	if c4 == 0 {
		goto u
	}
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if jm != 0 {
		goto u
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if c5 == 0 {
		goto u
	}
	jn = *(*int32)(unsafe.Add(a, uint32(c5)))
	if c4 <= jn {
		goto bi
	}
u:
	jo = *(*int32)(unsafe.Add(a, uint32(l0)))
	bC = jo
	aJ = 0
N:
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+87)))
	if jr == 0 {
		goto bj
	}
bk:
	if aJ != 0 {
		goto bl
	}
bm:
	ju = *(*int32)(unsafe.Add(a, uint32(c)+108))
	jv = *(*int32)(unsafe.Add(a, uint32(c)))
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(jv)+87)))
	if jw != 0 {
		goto bn
	}
	jx = *(*int32)(unsafe.Add(a, uint32(c)+104))
	e8 = jx + e4*20
bo:
	*(*int32)(unsafe.Add(a, uint32(e8)+8)) = ju
	z = x
	A = y + 1
	goto c
bg:
	e3 = 0
	jj = Fn20127(m, c, 52, ab, e3, e3)
	a = m.M
	jk = m.ExcPending
	if jk == 0 {
		e4 = jj
		goto bh
	}
a:
	return
bi:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	e5 = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(c5+c4<<4-8)))
	if e6 == e5 {
		bC = c6
		aJ = e5
		goto N
	}
	e7 = 0
	jp = Fn20565(m, c6, e6, e7, e7)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	bC = c6
	aJ = jp
	goto N
bj:
	Fn20546(m, l0, aJ, ab)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	goto bk
bl:
	Fn19924(m, bC, aJ)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	goto bm
bn:
	e8 = 25704920
	goto bo
be:
	c7 = e9
	goto bf
bb:
	jE = Fn20127(m, c, 71, 1299, aI, ab)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	goto bc
bd:
	if u == 0 {
		goto f
	}
	jI = *(*int32)(unsafe.Add(a, uint32(F)+356))
	if uint32(jI) <= uint32(u) {
		goto bp
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(F)+348))
	if uint32(jJ) <= uint32(u) {
		goto bq
	}
	jL = *(*int32)(unsafe.Add(a, uint32(F)+352))
	if !(uint32(u) < uint32(jL)) {
		jM = *(*int32)(unsafe.Add(a, uint32(F)+336))
		*(*int32)(unsafe.Add(a, uint32(u))) = jM
		*(*int32)(unsafe.Add(a, uint32(F)+336)) = u
		goto f
	}
bp:
	jN = *(*int32)(unsafe.Add(a, uint32(F)+528))
	if jN != 0 {
		goto br
	}
	jP = *(*int32)(unsafe.Add(a, _consts[40]))
	if jP != 0 {
		goto bs
	}
bt:
	jX = *(*int32)(unsafe.Add(a, _consts[41]))
	m.T0[jX].(func(*base.Module, int32))(m, u)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	goto f
bq:
	jK = *(*int32)(unsafe.Add(a, uint32(F)+344))
	*(*int32)(unsafe.Add(a, uint32(u))) = jK
	*(*int32)(unsafe.Add(a, uint32(F)+344)) = u
	goto f
br:
	Fn19923(m, F, u)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	goto f
bs:
	jQ = *(*int32)(unsafe.Add(a, _consts[42]))
	jR = m.T0[jQ].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	jT = 25704416
	jU = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = jU - jR
	jV = 25704452
	jW = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = jW - 1
	goto bt
a7:
	j5 = Fn20127(m, c, 51, ab, l9, 0)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	z = x
	A = y
	goto c
at:
	if l8 == 11 {
		goto bu
	}
	ff = l8
bv:
	bG = bF + 12
	aN = ff
	fg = 0
	db = aM
bw:
	bH = *(*int32)(unsafe.Add(a, uint32(bG-4)))
	if l11 != 0 {
		goto bx
	}
by:
	if db&255 == 0 {
		goto bz
	}
bA:
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	fj = fi - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = fj
	if bH != 0 {
		goto bB
	}
	bI = 0
bC:
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(L)+87)))
	if ki == 0 {
		goto bD
	}
bE:
	if bI != 0 {
		goto bF
	}
bG:
	if aN == 4 {
		goto bH
	}
	if aN == 5 {
		goto bI
	}
	ar = aN
bJ:
	kp = *(*int32)(unsafe.Add(a, uint32(bG)))
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if fn == 0 {
		goto bK
	}
	v = fn
bL:
	if ar == 2 {
		goto bM
	}
bN:
	bK = *(*int32)(unsafe.Add(a, uint32(v)+108))
	kz = *(*int32)(unsafe.Add(a, uint32(v)+112))
	if kz <= bK {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(v)+108)) = bK + 1
	kC = *(*int32)(unsafe.Add(a, uint32(v)+104))
	bL = kC + bK*20
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(bL)+16)) = fp
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = fp
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(bL))) = 1181116006472
	df = bK
bP:
	kD = *(*int32)(unsafe.Add(a, uint32(v)))
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(kD)+87)))
	if kE == 0 {
		goto bQ
	}
bR:
	fr = *(*int32)(unsafe.Add(a, uint32(v)+108))
	if fr <= 0 {
		bM = ar
		goto v
	}
	kI = *(*int32)(unsafe.Add(a, uint32(v)+104))
	kJ = 3
	*(*uint16)(unsafe.Add(a, uint32(kI+fr*20-18))) = uint16(kJ)
	bM = ar
v:
	fs = 0
	ft = fs - fi
	bN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	kK = *(*int32)(unsafe.Add(a, uint32(bN)+64))
	kL = *(*int32)(unsafe.Add(a, uint32(bN)+68))
	if kK+kL < fs {
		goto bS
	}
	kN = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	kO = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(kN+ft<<2))) = kO
bT:
	fu = bM
	dg = 1
bU:
	fv = fg + 1
	kP = *(*int32)(unsafe.Add(a, uint32(bF)))
	if fv < kP {
		bG = bG + 16
		aN = fu
		fg = fv
		db = dg
		goto bw
	}
	fw = dg
	goto au
bu:
	ff = 2
	goto bv
bx:
	eI = 0
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = eI
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = eI
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = eI
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = l11
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = 14128
	if bH != 0 {
		goto bV
	}
	dc = 0
bW:
	if l7 != 0 {
		goto bX
	}
	fh = dc & 65533
bY:
	if fh&65535 == 0 {
		fu = aN
		dg = db
		goto bU
	}
	goto by
bV:
	kc = Fn20528(m, l+16, bH)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	ke = int32(*(*uint16)(unsafe.Add(a, uint32(l)+36)))
	dc = ke
	goto bW
bX:
	fh = dc
	goto bY
bz:
	Fn20560(m, c, l1, l5+1)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	goto bA
bB:
	fk = 0
	kg = Fn20565(m, L, bH, fk, fk)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	bI = kg
	goto bC
bD:
	Fn20685(m, l0, bI, fj, 16)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	goto bE
bF:
	Fn19924(m, L, bI)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	goto bG
bH:
	dd = *(*int32)(unsafe.Add(a, uint32(c)+108))
	kl = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if !(kl <= dd) {
		*(*int32)(unsafe.Add(a, uint32(c)+108)) = dd + 1
		ko = *(*int32)(unsafe.Add(a, uint32(c)+104))
		bJ = ko + dd*20
		fm = 0
		*(*int32)(unsafe.Add(a, uint32(bJ)+16)) = fm
		*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = fm
		*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = l9
		*(*int64)(unsafe.Add(a, uint32(bJ))) = 9
		bM = 4
		goto v
	}
	fl = 0
	km = Fn20127(m, c, 9, fl, l9, fl)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	bM = 4
	goto v
bI:
	ar = 2
	goto bJ
bK:
	kq = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if kq != 0 {
		goto O
	}
	kr = *(*int32)(unsafe.Add(a, uint32(l0)))
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(kr)+80)))
	if ks&8 != 0 {
		goto O
	}
	kt = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	ku = kt | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(ku)
O:
	kv = Fn20115(m, l0)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	v = kv
	goto bL
bM:
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if fo != 0 {
		goto bZ
	}
	de = l0
b0:
	kx = int32(*(*uint16)(unsafe.Add(a, uint32(de)+27)))
	ky = kx | 2
	*(*uint16)(unsafe.Add(a, uint32(de)+27)) = uint16(ky)
	goto bN
bZ:
	de = fo
	goto b0
bO:
	kA = Fn20127(m, v, 72, 275, ar, 0)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	df = kA
	goto bP
bQ:
	kF = *(*int32)(unsafe.Add(a, uint32(v)+104))
	if df < 0 {
		goto b1
	}
	fq = df
b2:
	Fn20118(m, v, kF+fq*20, kp, 0)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	goto bR
b1:
	kG = *(*int32)(unsafe.Add(a, uint32(v)+108))
	fq = kG - 1
	goto b2
bS:
	Fn20684(m, bN, c, ft)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	goto bT
G:
	m.G0 = iU + 48
	return
av:
	ac = l8
	aS = aO
	G = 0
	at = e
	aT = dh
	goto q
aw:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(l12)+20)))
	if fx != 0 {
		goto b3
	}
	fy = 4
b4:
	if fx != 0 {
		goto b5
	}
	fz = 0
b6:
	ac = fy
	aS = aO
	G = fz
	at = e
	aT = dh
	goto q
b3:
	fy = 6
	goto b4
b5:
	fz = l12
	goto b6
ay:
	kR = Fn19943(m, L, iV)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	P = kR
	goto az
aA:
	base.MemoryFill(m, P, int32(0), bP)
	goto aB
aD:
	dj = *(*int32)(unsafe.Add(a, uint32(bQ)+28))
	if dj == 0 {
		bT = as
		goto P
	}
	bR = 0
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aP == bR {
		bS = aP
		aR = bR
		goto w
	}
	if aP == dj {
		bS = aP
		aR = bR
		goto w
	}
	fI = aP
	fJ = bR
b7:
	dk = fJ + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(fI)+20))
	if aQ == 0 {
		bS = aQ
		aR = dk
		goto w
	}
	if aQ != dj {
		fI = aQ
		fJ = dk
		goto b7
	}
	bS = aQ
	aR = dk
w:
	fK = aR + fH
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(fK))))
	if kW != 0 {
		bT = as
		goto P
	}
	fL = 1
	*(*uint8)(unsafe.Add(a, uint32(fK))) = uint8(fL)
	fM = P + as<<3
	*(*int32)(unsafe.Add(a, uint32(fM)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(fM))) = bS
	bT = as + fL
P:
	fN = *(*int32)(unsafe.Add(a, uint32(bQ)+16))
	if fN != 0 {
		as = bT
		bQ = fN
		goto aC
	}
	fO = bT
	goto aE
aF:
	bU = 0
	dl = fP
	bV = fO
b8:
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(bU+fH))))
	if kX == 0 {
		goto b9
	}
	fR = bV
ca:
	fS = *(*int32)(unsafe.Add(a, uint32(dl)+20))
	if fS != 0 {
		bU = bU + 1
		dl = fS
		bV = fR
		goto b8
	}
	goto aG
b9:
	fQ = P + bV<<3
	*(*int32)(unsafe.Add(a, uint32(fQ)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(fQ))) = dl
	fR = bV + 1
	goto ca
x:
	if l7 == 0 {
		goto cb
	}
	gj = 0
	if bq != 0 {
		ax = gj
		ae = e
		af = e
		ag = e
		ah = e
		ay = e
		ai = e
		goto g
	}
	gk = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aV = gk - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aV
	if ac == 11 {
		goto cc
	}
	du = ac
cd:
	if G == 0 {
		goto ce
	}
	av = G
cf:
	lk = *(*int32)(unsafe.Add(a, uint32(av)))
	if lk == 0 {
		goto Q
	}
	ll = *(*int32)(unsafe.Add(a, uint32(av)+28))
	if ll == 0 {
		goto Q
	}
	gn = *(*int32)(unsafe.Add(a, uint32(av)+16))
	if gn != 0 {
		av = gn
		goto cf
	}
	b0 = du
	aW = 0
cg:
	if G == aW {
		goto ch
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ln = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if ln <= b1 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = b1 + 1
	lq = *(*int32)(unsafe.Add(a, uint32(c)+104))
	b2 = lq + b1*20
	iX = 0
	*(*int64)(unsafe.Add(a, uint32(b2)+1)) = iX
	lr = 9
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(lr)
	*(*int64)(unsafe.Add(a, uint32(b2)+9)) = iX
	*(*int32)(unsafe.Add(a, uint32(b2)+16)) = 0
	aw = b0
	Q = aW
	R = b1
y:
	if aw != 5 {
		H = e
		goto h
	}
	if ac == 5 {
		H = e
		goto h
	}
	ls = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ls == 0 {
		H = e
		goto h
	}
	if R != 0 {
		H = e
		goto h
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c)+108))
	lt = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if lt <= dw {
		goto cj
	}
	gq = dw + 1
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = gq
	lw = *(*int32)(unsafe.Add(a, uint32(c)+104))
	b3 = lw + dw*20
	iY = 0
	*(*int64)(unsafe.Add(a, uint32(b3)+1)) = iY
	lx = 9
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(lx)
	*(*int64)(unsafe.Add(a, uint32(b3)+9)) = iY
	*(*int32)(unsafe.Add(a, uint32(b3)+16)) = 0
	H = gq
h:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if l6 == 0 {
		aY = b4
		goto R
	}
	ly = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if ly <= b4 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = b4 + 1
	lB = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aX = lB + b4*20
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(aX))) = 54
cl:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if b5 <= 0 {
		aY = b5
		goto R
	}
	lC = *(*int32)(unsafe.Add(a, uint32(c)+104))
	lD = 144
	*(*uint16)(unsafe.Add(a, uint32(lC+b5*20-18))) = uint16(lD)
	aY = b5
R:
	lE = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if lE <= aY {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aY + 1
	lH = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aZ = lH + aY*20
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 31
cn:
	switch aw - 1 {
	case 0, 1, 2:
		gr = aw
		goto co
	case 3:
		goto S
	case 4:
		goto cp
	case 5:
		goto cq
	default:
	}
	gr = 2
co:
	Fn20847(m, l0, gr, l1)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
T:
	S = e
	T = e
k:
	gA = 0
	gB = gA - gk
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	lW = *(*int32)(unsafe.Add(a, uint32(b8)+64))
	lX = *(*int32)(unsafe.Add(a, uint32(b8)+68))
	if lW+lX < gA {
		goto cr
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	ma = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(lZ+gB<<2))) = ma
cs:
	if G == 0 {
		goto U
	}
	if G == Q {
		goto U
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	mb = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if mb <= b9 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = b9 + 1
	me = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ca = me + b9*20
	iZ = 0
	*(*int64)(unsafe.Add(a, uint32(ca)+1)) = iZ
	mf = 9
	*(*uint8)(unsafe.Add(a, uint32(ca))) = uint8(mf)
	*(*int64)(unsafe.Add(a, uint32(ca)+9)) = iZ
	*(*int32)(unsafe.Add(a, uint32(ca)+16)) = 0
	ax = Q
	ae = S
	af = R
	ag = H
	ah = e
	ay = b9
	ai = T
g:
	if aT == 0 {
		goto cu
	}
	dD = 0
	dE = aS
cv:
	if dE == 0 {
		goto cw
	}
	a0 = 0
	gF = base.B2i32(l6 != a0)
	dF = 1
	d = l0
	h = l1
	dG = l2
	U = l3
	dH = l4
	cd = l5
	aj = l6
	gG = ac
	gH = l9
	gI = l10
	ce = aS
	cf = G
	b = c
	g = dE
	dI = ax
	k = bq
	a1 = dD
	az = ad
	cg = bO
	gJ = l
	n = ae
	gK = af
	I = eL
	gL = L
	mr = at
	gM = au
	gN = ag
	gO = l5 ^ -1
	gP = ah
	o = ay
	p = au
	B = ai
	dJ = a0
	gQ = aU
	gR = l5 + dF
	ms = aT
	gS = af + dF
	gT = l0 + 136
	mt = gF & base.B2i32(aU != a0)
	mu = l6 + dF
	mv = base.B2i32(base.B2i32(l7 == a0)&gF == a0)
cx:
	ch = dG + a1<<2
	mw = *(*int32)(unsafe.Add(a, uint32(ch)))
	if mw == 0 {
		D = dI
		q = cg
		r = n
		E = o
		s = p
		t = B
		goto b
	}
	if cf == 0 {
		i = dI
		goto z
	}
	aA = cf
cy:
	mx = *(*int32)(unsafe.Add(a, uint32(aA)))
	if mx == 0 {
		aB = aA
		goto V
	}
	my = *(*int32)(unsafe.Add(a, uint32(aA)+28))
	if my == g {
		aB = aA
		goto V
	}
	gU = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	if gU != 0 {
		aA = gU
		goto cy
	}
	aB = 0
V:
	if gK == 0 {
		i = aB
		goto z
	}
	if cf != aB {
		i = aB
		goto z
	}
	mz = *(*int32)(unsafe.Add(a, uint32(b)))
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(mz)+87)))
	if mA != 0 {
		goto cz
	}
	mB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gV = mB + gK*20
cA:
	mC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(gV)+8)) = mC
	i = aB
z:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	ak = a2 - 1
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ak
	if cg&255 == 0 {
		goto cB
	}
	C = cg
cC:
	mE = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if mE != 0 {
		goto cD
	}
cE:
	ck = *(*int32)(unsafe.Add(a, uint32(ch)))
	J = ck + 1
	mO = int32(*(*uint16)(unsafe.Add(a, uint32(g)+52)))
	if mO == 0 {
		goto cF
	}
	al = 0
cG:
	mP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(mP+al<<1))))
	switch N - 65534 {
	case 0:
		goto cH
	case 1:
		goto cI
	default:
	}
	mW = int32(*(*uint16)(unsafe.Add(a, uint32(h)+32)))
	if N != mW {
		goto cJ
	}
cI:
	g3 = al + J
	dN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if mX <= dN {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dN + 1
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a3 = m0 + dN*20
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(a3)+16)) = g4
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = g4
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = g3
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(a3))) = 84
l:
	hh = al + 1
	hi = int32(*(*uint16)(unsafe.Add(a, uint32(g)+52)))
	if uint32(hh) < uint32(hi) {
		al = hh
		goto cG
	}
	nd = *(*int32)(unsafe.Add(a, uint32(ch)))
	dT = hi
	dU = nd
cL:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ne = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ne <= dV {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dV + 1
	nh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a5 = nh + dV*20
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = dU
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = dT
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(a5))) = 99
cN:
	ni = base.B2i32(g != k)
	if ni|mv == 0 {
		goto cO
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+54)))
	if dW == 0 {
		goto cP
	}
	if i != 0 {
		goto cQ
	}
	if dW == 11 {
		goto cR
	}
	ho = dW
cS:
	if gG == 11 {
		goto cT
	}
	hp = gG
cU:
	a6 = hp
cV:
	if a1 != 0 {
		goto d
	}
	nu = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if nu != 0 {
		goto d
	}
	if g != k {
		goto d
	}
	if a6 != 5 {
		goto d
	}
	bn = *(*int64)(unsafe.Add(a, uint32(gL)+32))
	if bn&8192 == 0 {
		bo = bn
		goto m
	}
	nv = *(*int32)(unsafe.Add(a, uint32(h)+56))
	if nv == 0 {
		goto cW
	}
cX:
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+27)))
	if nz&1 != 0 {
		bo = bn
		goto m
	}
	hr = 0
	nA = Fn20640(m, d, h, 129, hr, hr)
	a = m.M
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	if nA != 0 {
		goto d
	}
	qr = *(*int64)(unsafe.Add(a, uint32(gL)+32))
	bo = qr
m:
	if bo&16384 != 0 {
		goto cY
	}
cZ:
	hI = 0
	hJ = hI - a2
	cx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	nK = *(*int32)(unsafe.Add(a, uint32(cx)+64))
	nL = *(*int32)(unsafe.Add(a, uint32(cx)+68))
	if nK+nL < hI {
		goto c0
	}
	nN = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	nO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(nN+hJ<<2))) = nO
	D = i
	q = C
	r = n
	E = o
	s = p
	t = B
b:
	if ms == 0 {
		goto c1
	}
	iH = *(*int32)(unsafe.Add(a, uint32(ce)+20))
	iI = iH
	et = iH
	iJ = dJ
	eu = a1 + 1
c2:
	if et != 0 {
		ce = iI
		g = et
		dI = D
		a1 = eu
		cg = q
		n = r
		o = E
		p = s
		B = t
		dJ = iJ
		goto cx
	}
	ev = d
	aE = h
	ew = dG
	cS = U
	am = cd
	bf = aj
	ex = gI
	f = b
	ey = k
	ez = eu
	cT = az
	eA = q
	eB = gJ
	eC = r
	aa = gM
	bg = gN
	eD = gP
	bh = s
	eE = t
W:
	if bg != 0 {
		goto c3
	}
c4:
	if eC == 0 {
		goto X
	}
	eG = *(*int32)(unsafe.Add(a, uint32(f)+108))
	pW = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if pW <= eG {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = eG + 1
	pZ = *(*int32)(unsafe.Add(a, uint32(f)+104))
	bi = pZ + eG*20
	iN = 0
	*(*int32)(unsafe.Add(a, uint32(bi)+16)) = iN
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = iN
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(bi))) = 17
c6:
	an = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if ey == 0 {
		goto c7
	}
	qb = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if qb <= an {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = an + 1
	qe = *(*int32)(unsafe.Add(a, uint32(f)+104))
	cW = qe + an*20
	iP = 0
	*(*int32)(unsafe.Add(a, uint32(cW)+16)) = iP
	*(*int32)(unsafe.Add(a, uint32(cW)+12)) = iP
	*(*int32)(unsafe.Add(a, uint32(cW)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(cW))) = 9
Y:
	iQ = bh ^ -1
	cX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	qf = *(*int32)(unsafe.Add(a, uint32(cX)+64))
	qg = *(*int32)(unsafe.Add(a, uint32(cX)+68))
	if qf+qg < 0 {
		goto c9
	}
	qi = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	qj = *(*int32)(unsafe.Add(a, uint32(f)+108))
	*(*int32)(unsafe.Add(a, uint32(qi+iQ<<2))) = qj
X:
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+28)))
	if qk&128 != 0 {
		goto Z
	}
	iR = am + 1
	iS = *(*int32)(unsafe.Add(a, uint32(ew+ez<<2)))
	iT = int32(*(*int16)(unsafe.Add(a, uint32(aE)+36)))
	eH = *(*int32)(unsafe.Add(a, uint32(f)+108))
	ql = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if ql <= eH {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = eH + 1
	qo = *(*int32)(unsafe.Add(a, uint32(f)+104))
	bm = qo + eH*20
	*(*int32)(unsafe.Add(a, uint32(bm)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = iS
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = iT
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = iR
	*(*int32)(unsafe.Add(a, uint32(bm))) = 99
aa:
	if eA&255 != 0 {
		goto Z
	}
	Fn20560(m, f, aE, 0)
	a = m.M
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(ex))) = eE
	iU = eB
	goto G
aH:
	ad = e
	au = e
	aU = e
	goto x
H:
	le = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bY = le + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bY
	dt = *(*int32)(unsafe.Add(a, uint32(c)+108))
	lf = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if lf <= dt {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = dt + 1
	li = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bZ = li + dt*20
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(bZ)+16)) = gh
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = gh
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = bY
	*(*int64)(unsafe.Add(a, uint32(bZ))) = 73
dc:
	lj = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	gi = lj - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = gi
	ad = bY
	au = gi
	aU = gf
	goto x
aI:
	kZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+16))
	fT = *(*int32)(unsafe.Add(a, uint32(k0)+28))
	if fT == 0 {
		goto j
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(fT)+48))
	if k1 == 0 {
		goto j
	}
	goto aJ
ab:
	if ge == 0 {
		ad = e
		au = e
		aU = fW
		goto x
	}
	gf = fW
	goto H
ac:
	ge = gd
	goto ab
r:
	gd = 0
	goto ac
dd:
	if ld != 0 {
		gd = 1
		goto ac
	}
	goto r
aK:
	do = 0
	goto aM
aN:
	k6 = *(*int32)(unsafe.Add(a, uint32(bW)+56))
	k7 = base.I32_rem_u_s(do, k6)
	f3 = f2 + k7<<3
	f4 = f3
	f5 = f3 + 4
	goto aO
s:
	lc = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	if lc != 0 {
		goto de
	}
	ld = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	goto dd
df:
	ds = f6
	goto s
I:
	gc = f9 - 1
	if gc != 0 {
		f8 = bX
		f9 = gc
		goto aP
	}
	goto df
aR:
	if dr != 0 {
		goto aS
	}
	ds = bX
	goto s
de:
	ge = 1
	goto ab
db:
	gg = 0
	lg = Fn20127(m, c, 73, gg, bY, gg)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	goto dc
cb:
	ax = 0
	ae = e
	af = e
	ag = e
	ah = e
	ay = e
	ai = e
	goto g
cc:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+42)))
	if gl == 11 {
		goto dg
	}
	gm = gl
dh:
	du = gm
	goto cd
dg:
	gm = 2
	goto dh
ce:
	aw = du
	Q = gj
	R = e
	goto y
Q:
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(av)+20)))
	if lm != 0 {
		goto di
	}
	gp = 4
dj:
	b0 = gp
	aW = av
	goto cg
di:
	gp = 6
	goto dj
ch:
	aw = b0
	Q = aW
	R = e
	goto y
ci:
	dv = 0
	lo = Fn20127(m, c, 9, dv, dv, dv)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	aw = b0
	Q = aW
	R = lo
	goto y
cj:
	dx = 0
	lu = Fn20127(m, c, 9, dx, dx, dx)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	H = lu + 1
	goto h
ck:
	lz = Fn20127(m, c, 54, l5, aV, l6)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	goto cl
cm:
	lF = Fn20127(m, c, 31, l3, aV, l5)
	a = m.M
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	goto cn
S:
	dA = *(*int32)(unsafe.Add(a, uint32(c)+108))
	lS = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if lS <= dA {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = dA + 1
	lV = *(*int32)(unsafe.Add(a, uint32(c)+104))
	b7 = lV + dA*20
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(b7)+16)) = gz
	*(*int32)(unsafe.Add(a, uint32(b7)+12)) = gz
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = l9
	*(*int64)(unsafe.Add(a, uint32(b7))) = 9
	goto T
cq:
	Fn20848(m, l0, G, l1, 0, l3)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	goto S
cp:
	if ad != 0 {
		goto dl
	}
	lO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if lO == 0 {
		goto dm
	}
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if gw != 0 {
		goto dn
	}
	gx = l0
do:
	lP = 1
	*(*uint8)(unsafe.Add(a, uint32(gx)+20)) = uint8(lP)
	Fn20662(m, l0, l1, l3, l4, 0, -1)
	a = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	S = e
	T = 1
	goto k
dl:
	gs = 1
	gt = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if gt != 0 {
		goto dp
	}
	gu = l0
dq:
	dy = 1
	*(*uint8)(unsafe.Add(a, uint32(gu)+20)) = uint8(dy)
	Fn20649(m, l0, l1, aU, l3, l4, l5, dy, 0, 5, dy, -1)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c)+108))
	lK = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if lK <= dz {
		goto dr
	}
	gv = 1
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = dz + gv
	lN = *(*int32)(unsafe.Add(a, uint32(c)+104))
	b6 = lN + dz*20
	*(*int32)(unsafe.Add(a, uint32(b6)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b6)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(b6))) = 88
	S = gs
	T = gv
	goto k
dp:
	gu = gt
	goto dq
dr:
	lL = Fn20127(m, c, 88, ad, 1, 0)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	S = gs
	T = 1
	goto k
dm:
	S = e
	T = 1
	goto k
dn:
	gx = gw
	goto do
dk:
	gy = 0
	lT = Fn20127(m, c, 9, gy, l9, gy)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	goto T
cr:
	Fn20684(m, b8, c, gB)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	goto cs
U:
	if H == 0 {
		goto ds
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+108))
	mg = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if mg <= cb {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cb + 1
	mj = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cc = mj + cb*20
	i0 = 0
	*(*int64)(unsafe.Add(a, uint32(cc)+1)) = i0
	mk = 9
	*(*uint8)(unsafe.Add(a, uint32(cc))) = uint8(mk)
	*(*int64)(unsafe.Add(a, uint32(cc)+9)) = i0
	*(*int32)(unsafe.Add(a, uint32(cc)+16)) = 0
	gC = cb
du:
	ml = *(*int32)(unsafe.Add(a, uint32(c)+108))
	mm = *(*int32)(unsafe.Add(a, uint32(c)))
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(mm)+87)))
	if mn != 0 {
		goto dv
	}
	mo = *(*int32)(unsafe.Add(a, uint32(c)+104))
	gD = 20
	gE = mo + H*gD - gD
dw:
	*(*int32)(unsafe.Add(a, uint32(gE)+8)) = ml
	ax = Q
	ae = S
	af = R
	ag = H
	ah = gC
	ay = e
	ai = T
	goto g
ct:
	dB = 0
	mc = Fn20127(m, c, 9, dB, dB, dB)
	a = m.M
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	ax = Q
	ae = S
	af = R
	ag = H
	ah = e
	ay = mc
	ai = T
	goto g
ds:
	ax = Q
	ae = S
	af = R
	ag = 0
	ah = e
	ay = e
	ai = T
	goto g
dt:
	dC = 0
	mh = Fn20127(m, c, 9, dC, dC, dC)
	a = m.M
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	gC = mh
	goto du
dv:
	gE = 25704920
	goto dw
cu:
	mp = *(*int32)(unsafe.Add(a, uint32(at)+4))
	mq = *(*int32)(unsafe.Add(a, uint32(at)))
	dD = mp
	dE = mq
	goto cv
cw:
	ev = l0
	aE = l1
	ew = l2
	cS = l3
	am = l5
	bf = l6
	ex = l10
	f = c
	ey = bq
	ez = dD
	cT = ad
	eA = bO
	eB = l
	eC = ae
	aa = au
	bg = ag
	eD = ah
	bh = au
	eE = ai
	goto W
cz:
	gV = 25704920
	goto cA
cB:
	Fn20560(m, b, h, gR)
	a = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	C = 1
	goto cC
cD:
	gW = *(*int32)(unsafe.Add(a, uint32(ch)))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if mF <= dK {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dK + 1
	mI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ci = mI + dK*20
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(ci)+16)) = gY
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = gY
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = gW
	*(*int64)(unsafe.Add(a, uint32(ci))) = 77
dy:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = gO
	dL = *(*int32)(unsafe.Add(a, uint32(d)))
	gZ = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if gZ != 0 {
		goto dz
	}
	cj = 0
dA:
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(dL)+87)))
	if mL == 0 {
		goto dB
	}
dC:
	if cj != 0 {
		goto dD
	}
dE:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 0
	goto cE
dx:
	gX = 0
	mG = Fn20127(m, b, 77, gX, gW, gX)
	a = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	goto dy
dz:
	g0 = 0
	mJ = Fn20565(m, dL, gZ, g0, g0)
	a = m.M
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	cj = mJ
	goto dA
dB:
	Fn20621(m, d, cj, ak, 16)
	a = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	goto dC
dD:
	Fn19924(m, dL, cj)
	a = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	goto dE
cF:
	dT = 0
	dU = ck
	goto cL
cJ:
	cm = base.I32_extend16_s(N)
	if cm < 0 {
		cs = N
		goto A
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if m1&32 == 0 {
		cs = N
		goto A
	}
	dO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if N == 0 {
		goto dF
	}
	cn = 0
	if 4 <= uint32(N) {
		goto dG
	}
	g7 = cn
	g8 = cn
dH:
	dR = dO + g8*12 + 10
	g9 = g7
	ha = cm & 3
dI:
	m6 = int32(*(*uint16)(unsafe.Add(a, uint32(dR))))
	hb = 1
	hc = int32(uint32(m6^-1)>>5)&hb + g9
	hd = ha - hb
	if hd != 0 {
		dR = dR + 12
		g9 = hc
		ha = hd
		goto dI
	}
	cr = hc
ad:
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(dO+cm*12)+10)))
	if m7&32 == 0 {
		goto dJ
	}
	m8 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+36)))
	cs = m8 + (N - cr)
A:
	he = al + J
	hf = gR + base.I32_extend16_s(cs)
	dS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if m9 <= dS {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dS + 1
	nc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a4 = nc + dS*20
	hg = 0
	*(*int32)(unsafe.Add(a, uint32(a4)+16)) = hg
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = hg
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = he
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = hf
	*(*int32)(unsafe.Add(a, uint32(a4))) = 83
	goto l
cH:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = gO
	dM = *(*int32)(unsafe.Add(a, uint32(d)))
	mQ = *(*int32)(unsafe.Add(a, uint32(g)+40))
	g1 = *(*int32)(unsafe.Add(a, uint32(mQ+al<<4)+8))
	if g1 != 0 {
		goto dL
	}
	cl = 0
dM:
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(dM)+87)))
	if mT == 0 {
		goto dN
	}
dO:
	if cl != 0 {
		goto dP
	}
dQ:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 0
	goto l
dL:
	g2 = 0
	mR = Fn20565(m, dM, g1, g2, g2)
	a = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	cl = mR
	goto dM
dN:
	Fn20546(m, d, cl, al+J)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	goto dO
dP:
	Fn19924(m, dM, cl)
	a = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	goto dQ
cK:
	mY = Fn20127(m, b, 84, cd, g3, 0)
	a = m.M
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	goto l
dF:
	cr = 0
	goto ad
dG:
	aC = dO + 46
	g5 = cn
	g6 = cn
dR:
	m2 = int32(*(*uint16)(unsafe.Add(a, uint32(aC-36))))
	co = -1
	cp = 5
	cq = 1
	m3 = int32(*(*uint16)(unsafe.Add(a, uint32(aC-24))))
	m4 = int32(*(*uint16)(unsafe.Add(a, uint32(aC-12))))
	m5 = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	dP = int32(uint32(m2^co)>>(uint(cp)%32))&cq + g5 + int32(uint32(m3^co)>>(uint(cp)%32))&cq + int32(uint32(m4^co)>>(uint(cp)%32))&cq + int32(uint32(m5^co)>>(uint(cp)%32))&cq
	dQ = g6 + 4
	if cm&32764 != dQ {
		aC = aC + 48
		g5 = dP
		g6 = dQ
		goto dR
	}
	if N&3 == 0 {
		cr = dP
		goto ad
	}
	g7 = dP
	g8 = dQ
	goto dH
dJ:
	cs = cr
	goto A
dK:
	na = Fn20127(m, b, 83, hf, he, 0)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	goto l
cM:
	nf = Fn20127(m, b, 99, J, dT, dU)
	a = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	goto cN
cO:
	hj = 0
	hk = hj - a2
	ct = *(*int32)(unsafe.Add(a, uint32(b)+12))
	nj = *(*int32)(unsafe.Add(a, uint32(ct)+64))
	nk = *(*int32)(unsafe.Add(a, uint32(ct)+68))
	if !(nj+nk < hj) {
		nm = *(*int32)(unsafe.Add(a, uint32(ct)+72))
		nn = *(*int32)(unsafe.Add(a, uint32(b)+108))
		*(*int32)(unsafe.Add(a, uint32(nm+hk<<2))) = nn
		D = i
		q = C
		r = n
		E = o
		s = p
		t = B
		goto b
	}
	Fn20684(m, ct, b, hk)
	a = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	D = i
	q = C
	r = n
	E = o
	s = p
	t = B
	goto b
cP:
	hl = 0
	hm = hl - a2
	cu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	no = *(*int32)(unsafe.Add(a, uint32(cu)+64))
	np = *(*int32)(unsafe.Add(a, uint32(cu)+68))
	if !(no+np < hl) {
		nr = *(*int32)(unsafe.Add(a, uint32(cu)+72))
		ns = *(*int32)(unsafe.Add(a, uint32(b)+108))
		*(*int32)(unsafe.Add(a, uint32(nr+hm<<2))) = ns
		D = i
		q = C
		r = n
		E = o
		s = p
		t = B
		goto b
	}
	Fn20684(m, cu, b, hm)
	a = m.M
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	D = i
	q = C
	r = n
	E = o
	s = p
	t = B
	goto b
cQ:
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(i)+20)))
	if nt != 0 {
		goto dS
	}
	hn = 4
dT:
	a6 = hn
	goto cV
dS:
	hn = 6
	goto dT
cR:
	ho = 2
	goto cS
cT:
	hp = ho
	goto cU
d:
	O = dH + a1
	hK = int32(*(*uint16)(unsafe.Add(a, uint32(g)+50)))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+108))
	nP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if nP <= cy {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cy + 1
	nS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a7 = nS + cy*20
	*(*int32)(unsafe.Add(a, uint32(a7)+16)) = hK
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(a7))) = 64795
	d4 = cy
dV:
	hL = base.B2i32(g == k)
	if g == k {
		j = J
		goto n
	}
	if I == 1 {
		goto dW
	}
	hP = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if I <= hP {
		goto dX
	}
	hR = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hR + I
	j = hR + 1
n:
	if base.B2i32(aj == 0)&base.B2i32(a6 != 5) != 0 {
		goto e
	}
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(h)+28)))
	if nV&128 == 0 {
		goto dY
	}
	if g == k {
		goto ae
	}
	n6 = int32(*(*uint16)(unsafe.Add(a, uint32(k)+50)))
	if n6 == 0 {
		goto ae
	}
	cz = 0
dZ:
	hU = -1
	hV = int32(*(*uint16)(unsafe.Add(a, uint32(g)+52)))
	if hV == 0 {
		cA = hU
		goto af
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	n8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	n9 = int32(*(*uint16)(unsafe.Add(a, uint32(n8+cz<<1))))
	d7 = n7
	d8 = 0
d0:
	oa = int32(*(*uint16)(unsafe.Add(a, uint32(d7))))
	if oa == n9 {
		goto d1
	}
	hW = d8 + 1
	if hV != hW {
		d7 = d7 + 2
		d8 = hW
		goto d0
	}
	cA = hU
af:
	hX = cz + j
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ob = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ob <= d9 {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d9 + 1
	oe = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ba = oe + d9*20
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = hX
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = cA
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(ba))) = 96
d3:
	hY = cz + 1
	of = int32(*(*uint16)(unsafe.Add(a, uint32(k)+50)))
	if uint32(hY) < uint32(of) {
		cz = hY
		goto dZ
	}
ae:
	if aj == 0 {
		goto e
	}
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(k)+50)))
	if hZ == 0 {
		goto e
	}
	og = int32(*(*uint16)(unsafe.Add(a, uint32(g)+55)))
	if og&3 == 2 {
		goto d4
	}
	h0 = j
d5:
	oh = *(*int32)(unsafe.Add(a, uint32(b)+108))
	V = 0
	h1 = 53
	h2 = oh + hZ
d6:
	ea = *(*int32)(unsafe.Add(a, uint32(d)))
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(ea)+84)))
	oi = *(*int32)(unsafe.Add(a, uint32(k)+32))
	h4 = *(*int32)(unsafe.Add(a, uint32(oi+V<<2)))
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(ea)+181)))
	bb = Fn20180(m, ea, h3, h4, h5)
	a = m.M
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	if h5 != 0 {
		eb = bb
		goto ag
	}
	if bb != 0 {
		goto d7
	}
d8:
	ol = Fn20480(m, d, h3, bb, h4)
	a = m.M
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	eb = ol
ag:
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(k)+50)))
	on = base.B2i32(V == ec-1)
	if V == ec-1 {
		goto d9
	}
	ed = h1
ea:
	if V == ec-1 {
		goto eb
	}
	ee = h2
ec:
	oo = *(*int32)(unsafe.Add(a, uint32(k)+4))
	K = int32(*(*int16)(unsafe.Add(a, uint32(oo+V<<1))))
	if K < 0 {
		cG = K
		goto B
	}
	op = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if op&32 == 0 {
		cG = K
		goto B
	}
	ef = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if K == 0 {
		goto ed
	}
	cB = 0
	if 4 <= uint32(K) {
		goto ee
	}
	h8 = cB
	h9 = cB
ef:
	ei = ef + h9*12 + 10
	ia = h8
	ib = K & 3
eg:
	ou = int32(*(*uint16)(unsafe.Add(a, uint32(ei))))
	ic = 1
	id = int32(uint32(ou^-1)>>5)&ic + ia
	ie = ib - ic
	if ie != 0 {
		ei = ei + 12
		ia = id
		ib = ie
		goto eg
	}
	cF = id
ah:
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(ef+K*12)+10)))
	if ov&32 == 0 {
		goto eh
	}
	ow = int32(*(*uint16)(unsafe.Add(a, uint32(h)+36)))
	cG = ow + (K - cF)
B:
	ox = Fn20544(m, b, ed, mu+base.I32_extend16_s(cG), ee, V+h0, eb, -2)
	a = m.M
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	ig = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < ig {
		goto ei
	}
ej:
	ih = V + 1
	oB = int32(*(*uint16)(unsafe.Add(a, uint32(k)+50)))
	if uint32(ih) < uint32(oB) {
		V = ih
		h1 = ed
		h2 = ee
		goto d6
	}
e:
	switch a6 - 1 {
	case 0, 1, 2:
		goto ek
	case 3:
		goto ai
	default:
	case 5:
		goto el
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if az != 0 {
		goto em
	}
	ek = n
en:
	if mt != 0 {
		goto eo
	}
	Fn20649(m, d, h, gQ, U, dH, j, base.I32_extend16_s(I), 0, 5, hL, O)
	a = m.M
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
aj:
	ip = 1
	if az == 0 {
		X = ek
		Y = p
		Z = ip
		goto o
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+108))
	oS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if oS <= em {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = em + 1
	oV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cL = oV + em*20
	*(*int32)(unsafe.Add(a, uint32(cL)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(cL)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(cL))) = 88
eq:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	oW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if oW <= cM {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cM + 1
	oZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cN = oZ + cM*20
	i1 = 0
	*(*int64)(unsafe.Add(a, uint32(cN)+1)) = i1
	o0 = 9
	*(*uint8)(unsafe.Add(a, uint32(cN))) = uint8(o0)
	*(*int64)(unsafe.Add(a, uint32(cN)+9)) = i1
	*(*int32)(unsafe.Add(a, uint32(cN)+16)) = 0
	iq = cM
es:
	ir = p ^ -1
	cO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o1 = *(*int32)(unsafe.Add(a, uint32(cO)+64))
	o2 = *(*int32)(unsafe.Add(a, uint32(cO)+68))
	if o1+o2 < 0 {
		goto et
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	o5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(o4+ir<<2))) = o5
eu:
	is = cI - d4
	o6 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	bc = o6 - 1
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = bc
	o7 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if o7 == 0 {
		goto ak
	}
	eo = *(*int32)(unsafe.Add(a, uint32(b)+108))
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if o8 <= eo {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eo + 1
	pb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bd = pb + eo*20
	it = 0
	*(*int32)(unsafe.Add(a, uint32(bd)+16)) = it
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = it
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = ck
	*(*int32)(unsafe.Add(a, uint32(bd))) = 51
ak:
	if 0 < is {
		goto ew
	}
ex:
	Fn20766(m, d, 2, g)
	a = m.M
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	pq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	pr = *(*int32)(unsafe.Add(a, uint32(b)))
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(pr)+87)))
	if ps != 0 {
		goto ey
	}
	pt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	iz = pt + iq*20
ez:
	*(*int32)(unsafe.Add(a, uint32(iz)+8)) = pq
	X = ek
	Y = bc
	Z = ip
o:
	iA = 0
	iB = iA - a2
	cP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	pu = *(*int32)(unsafe.Add(a, uint32(cP)+64))
	pv = *(*int32)(unsafe.Add(a, uint32(cP)+68))
	if pu+pv < iA {
		goto eA
	}
	px = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	py = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(px+iB<<2))) = py
eB:
	if J == j {
		goto i
	}
	if I == 1 {
		goto eC
	}
	pA = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if I <= pA {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = I
i:
	if i == 0 {
		D = i
		q = C
		r = X
		E = o
		s = Y
		t = Z
		goto b
	}
	if o == 0 {
		D = i
		q = C
		r = X
		E = o
		s = Y
		t = Z
		goto b
	}
	iC = i
eD:
	be = *(*int32)(unsafe.Add(a, uint32(iC)+16))
	if be == 0 {
		goto C
	}
	pB = *(*int32)(unsafe.Add(a, uint32(be)))
	if pB == 0 {
		goto C
	}
	pC = *(*int32)(unsafe.Add(a, uint32(be)+28))
	if pC == 0 {
		goto C
	}
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(be)+21)))
	if pD != 0 {
		iC = be
		goto eD
	}
	D = i
	q = C
	r = X
	E = o
	s = Y
	t = Z
	goto b
cW:
	nw = *(*int32)(unsafe.Add(a, uint32(d)))
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+16))
	hq = *(*int32)(unsafe.Add(a, uint32(nx)+28))
	if hq == 0 {
		bo = bn
		goto m
	}
	ny = *(*int32)(unsafe.Add(a, uint32(hq)+48))
	if ny == 0 {
		bo = bn
		goto m
	}
	goto cX
cY:
	nC = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if nC != 0 {
		goto d
	}
	dX = *(*int32)(unsafe.Add(a, uint32(h)))
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	if hs == 0 {
		goto eE
	}
	ht = hs
	dY = dX + 1
	hu = 0
eF:
	hv = (hu + ht&223) * -1640531535
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	if hw != 0 {
		ht = hw
		dY = dY + 1
		hu = hv
		goto eF
	}
	dZ = hv
eG:
	cv = *(*int32)(unsafe.Add(a, uint32(h)+60))
	hx = *(*int32)(unsafe.Add(a, uint32(cv)+68))
	if hx != 0 {
		goto eH
	}
	hz = cv + 60
	hA = cv - -64
eI:
	hB = 25704900
	hC = *(*int32)(unsafe.Add(a, uint32(hz)))
	if hC == 0 {
		d3 = hB
		goto D
	}
	hD = hA
	hE = hC
eJ:
	cw = *(*int32)(unsafe.Add(a, uint32(hD)))
	nF = *(*int32)(unsafe.Add(a, uint32(cw)+16))
	if dZ != nF {
		goto al
	}
	nG = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	d0 = nG
	d1 = dX
eK:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	if d2 == hF {
		goto eL
	}
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+uint32(_consts[45]))))
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(hF)+uint32(_consts[45]))))
	if nH != nI {
		goto al
	}
eM:
	hG = 1
	d0 = d0 + hG
	d1 = d1 + hG
	goto eK
eE:
	dZ = 0
	goto eG
eH:
	nD = *(*int32)(unsafe.Add(a, uint32(cv)+56))
	nE = base.I32_rem_u_s(dZ, nD)
	hy = hx + nE<<3
	hz = hy
	hA = hy + 4
	goto eI
D:
	nJ = *(*int32)(unsafe.Add(a, uint32(d3)+8))
	if nJ != 0 {
		goto d
	}
	goto cZ
eN:
	d3 = hB
	goto D
al:
	hH = hE - 1
	if hH != 0 {
		hD = cw
		hE = hH
		goto eJ
	}
	goto eN
eL:
	if d2 != 0 {
		goto eM
	}
	d3 = cw
	goto D
c0:
	Fn20684(m, cx, b, hJ)
	a = m.M
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	D = i
	q = C
	r = n
	E = o
	s = p
	t = B
	goto b
dU:
	nQ = Fn20116(m, b, 27, O, ak, J, hK)
	a = m.M
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	d4 = nQ
	goto dV
dW:
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if hM != 0 {
		hO = hM - 1
		*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(hO)
		nU = *(*int32)(unsafe.Add(a, uint32(gT+hO&255<<2)))
		j = nU
		goto n
	}
	nT = *(*int32)(unsafe.Add(a, uint32(d)+48))
	hN = nT + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hN
	j = hN
	goto n
dX:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = hP - I
	hQ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = hQ + I
	j = hQ
	goto n
dY:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	nW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if nW <= d5 {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d5 + 1
	nZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a8 = nZ + d5*20
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = hS
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = hS
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(a8))) = 144
eP:
	if aj == 0 {
		goto e
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if n0 <= d6 {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d6 + 1
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a9 = n3 + d6*20
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(a9))) = 54
eR:
	hT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if hT <= 0 {
		goto e
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	n5 = 144
	*(*uint16)(unsafe.Add(a, uint32(n4+hT*20-18))) = uint16(n5)
	goto e
eO:
	nX = Fn20127(m, b, 144, O, j, 0)
	a = m.M
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	goto eP
eQ:
	n1 = Fn20127(m, b, 54, j, ak, aj)
	a = m.M
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	goto eR
d1:
	cA = d8
	goto af
d2:
	oc = Fn20127(m, b, 96, O, cA, hX)
	a = m.M
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	goto d3
d4:
	h0 = J
	goto d5
d7:
	ok = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	if ok != 0 {
		eb = bb
		goto ag
	}
	goto d8
d9:
	ed = 54
	goto ea
eb:
	ee = ak
	goto ec
ed:
	cF = 0
	goto ah
ee:
	aD = ef + 46
	h6 = cB
	h7 = cB
eS:
	oq = int32(*(*uint16)(unsafe.Add(a, uint32(aD-36))))
	cC = -1
	cD = 5
	cE = 1
	or = int32(*(*uint16)(unsafe.Add(a, uint32(aD-24))))
	os = int32(*(*uint16)(unsafe.Add(a, uint32(aD-12))))
	ot = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	eg = int32(uint32(oq^cC)>>(uint(cD)%32))&cE + h6 + int32(uint32(or^cC)>>(uint(cD)%32))&cE + int32(uint32(os^cC)>>(uint(cD)%32))&cE + int32(uint32(ot^cC)>>(uint(cD)%32))&cE
	eh = h7 + 4
	if K&32764 != eh {
		aD = aD + 48
		h6 = eg
		h7 = eh
		goto eS
	}
	if K&3 == 0 {
		cF = eg
		goto ah
	}
	h8 = eg
	h9 = eh
	goto ef
eh:
	cG = cF
	goto B
ei:
	oz = *(*int32)(unsafe.Add(a, uint32(b)+104))
	oA = 144
	*(*uint16)(unsafe.Add(a, uint32(oz+ig*20-18))) = uint16(oA)
	goto ej
ai:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+108))
	oE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if oE <= ej {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ej + 1
	oH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cH = oH + ej*20
	ij = 0
	*(*int32)(unsafe.Add(a, uint32(cH)+16)) = ij
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = ij
	*(*int32)(unsafe.Add(a, uint32(cH)+8)) = gH
	*(*int64)(unsafe.Add(a, uint32(cH))) = 9
	X = n
	Y = p
	Z = B
	goto o
el:
	Fn20848(m, d, cf, h, g, O)
	a = m.M
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	goto ai
ek:
	Fn20766(m, d, a6, g)
	a = m.M
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	X = n
	Y = p
	Z = B
	goto o
eT:
	ii = 0
	oF = Fn20127(m, b, 9, ii, gH, ii)
	a = m.M
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	X = n
	Y = p
	Z = B
	goto o
em:
	ik = *(*int32)(unsafe.Add(a, uint32(d)+120))
	if ik != 0 {
		goto eU
	}
	il = d
eV:
	im = 1
	*(*uint8)(unsafe.Add(a, uint32(il)+20)) = uint8(im)
	ek = n + im
	goto en
eU:
	il = ik
	goto eV
eo:
	oI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if oI <= cI {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cI + 1
	oL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cJ = oL + cI*20
	*(*int32)(unsafe.Add(a, uint32(cJ)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(cJ)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 169
eX:
	Fn20649(m, d, h, gQ, U, dH, j, base.I32_extend16_s(I), 0, 5, hL, O)
	a = m.M
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(b)+108))
	oN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if oN <= el {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = el + 1
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cK = oQ + el*20
	*(*int32)(unsafe.Add(a, uint32(cK)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(cK)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(cK))) = 170
	goto aj
eW:
	in = 0
	oJ = Fn20127(m, b, 169, U, in, in)
	a = m.M
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	goto eX
eY:
	io = 0
	oO = Fn20127(m, b, 170, U, io, io)
	a = m.M
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
	goto aj
ep:
	oT = Fn20127(m, b, 88, az, 1, 0)
	a = m.M
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	goto eq
er:
	en = 0
	oX = Fn20127(m, b, 9, en, en, en)
	a = m.M
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	iq = oX
	goto es
et:
	Fn20684(m, cO, b, ir)
	a = m.M
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	goto eu
ev:
	o9 = Fn20127(m, b, 51, ck, bc, 0)
	a = m.M
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	goto ak
ew:
	ep = d4 * 20
	iu = is + 1
eZ:
	pc = *(*int32)(unsafe.Add(a, uint32(b)))
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(pc)+87)))
	if pd == 0 {
		goto e0
	}
	W = 25704920
e1:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if eq == 144 {
		goto am
	}
	pf = int32(*(*uint16)(unsafe.Add(a, uint32(W)+2)))
	pg = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ph = *(*int32)(unsafe.Add(a, uint32(W)+8))
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(eq)+uint32(_consts[46]))))
	if pi&1 != 0 {
		goto e2
	}
	iv = ph
e3:
	pj = *(*int32)(unsafe.Add(a, uint32(W)+12))
	pk = *(*int32)(unsafe.Add(a, uint32(W)+16))
	pl = int32(*(*int8)(unsafe.Add(a, uint32(W)+1)))
	pm = Fn20544(m, b, eq, pg, iv, pj, pk, pl)
	a = m.M
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	iw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if iw <= 0 {
		goto am
	}
	po = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*uint16)(unsafe.Add(a, uint32(po+iw*20-18))) = uint16(pf)
am:
	ix = 1
	iy = iu - ix
	if ix < iy {
		ep = ep + 20
		iu = iy
		goto eZ
	}
	goto ex
e0:
	pe = *(*int32)(unsafe.Add(a, uint32(b)+104))
	W = pe + ep
	goto e1
e2:
	iv = bc
	goto e3
ey:
	iz = 25704920
	goto ez
eA:
	Fn20684(m, cP, b, iB)
	a = m.M
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	goto eB
eC:
	if j == 0 {
		goto i
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(er) {
		goto i
	}
	pz = er + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(pz)
	*(*int32)(unsafe.Add(a, uint32(gT+er<<2))) = j
	goto i
e4:
	es = *(*int32)(unsafe.Add(a, uint32(b)+108))
	pE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if pE <= es {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = es + 1
	pH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cQ = pH + es*20
	iE = 0
	*(*int32)(unsafe.Add(a, uint32(cQ)+16)) = iE
	*(*int32)(unsafe.Add(a, uint32(cQ)+12)) = iE
	*(*int32)(unsafe.Add(a, uint32(cQ)+8)) = gS
	*(*int64)(unsafe.Add(a, uint32(cQ))) = 9
e6:
	pI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	pJ = *(*int32)(unsafe.Add(a, uint32(b)))
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(pJ)+87)))
	if pK != 0 {
		goto e7
	}
	pL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	iF = pL + o*20
e8:
	*(*int32)(unsafe.Add(a, uint32(iF)+8)) = pI
	D = i
	q = C
	r = X
	E = 0
	s = Y
	t = Z
	goto b
C:
	goto e4
e5:
	iD = 0
	pF = Fn20127(m, b, 9, iD, gS, iD)
	a = m.M
	pG = m.ExcPending
	if pG != 0 {
		goto a
	}
	goto e6
e7:
	iF = 25704920
	goto e8
c1:
	cR = dJ + 1
	if !(ce <= cR) {
		iG = mr + cR<<3
		pM = *(*int32)(unsafe.Add(a, uint32(iG)))
		pN = *(*int32)(unsafe.Add(a, uint32(iG)+4))
		iI = ce
		et = pM
		iJ = cR
		eu = pN
		goto c2
	}
	ev = d
	aE = h
	ew = dG
	cS = U
	am = cd
	bf = aj
	ex = gI
	f = b
	ey = k
	ez = cR
	cT = az
	eA = q
	eB = gJ
	eC = r
	aa = gM
	bg = gN
	eD = gP
	bh = s
	eE = t
	goto W
c3:
	eF = *(*int32)(unsafe.Add(a, uint32(f)+108))
	pO = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if pO <= eF {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = eF + 1
	pR = *(*int32)(unsafe.Add(a, uint32(f)+104))
	cU = pR + eF*20
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(cU)+16)) = iL
	*(*int32)(unsafe.Add(a, uint32(cU)+12)) = iL
	*(*int32)(unsafe.Add(a, uint32(cU)+8)) = bg
	*(*int64)(unsafe.Add(a, uint32(cU))) = 9
fa:
	pS = *(*int32)(unsafe.Add(a, uint32(f)+108))
	pT = *(*int32)(unsafe.Add(a, uint32(f)))
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(pT)+87)))
	if pU != 0 {
		goto fb
	}
	pV = *(*int32)(unsafe.Add(a, uint32(f)+104))
	iM = pV + eD*20
fc:
	*(*int32)(unsafe.Add(a, uint32(iM)+8)) = pS
	goto c4
e9:
	iK = 0
	pP = Fn20127(m, f, 9, iK, bg, iK)
	a = m.M
	pQ = m.ExcPending
	if pQ != 0 {
		goto a
	}
	goto fa
fb:
	iM = 25704920
	goto fc
c5:
	pX = Fn20127(m, f, 17, cT, bh, 0)
	a = m.M
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	goto c6
c7:
	if bf == 0 {
		bk = an
		goto an
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if p0 <= an {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = an + 1
	p3 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	bj = p3 + an*20
	*(*int32)(unsafe.Add(a, uint32(bj)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(bj))) = 54
fe:
	cV = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if cV <= 0 {
		bk = cV
		goto an
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	p5 = 144
	*(*uint16)(unsafe.Add(a, uint32(p4+cV*20-18))) = uint16(p5)
	bk = cV
an:
	p6 = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if p6 <= bk {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = bk + 1
	p9 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	bl = p9 + bk*20
	*(*int32)(unsafe.Add(a, uint32(bl)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(bl))) = 31
fg:
	Fn20847(m, ev, 2, aE)
	a = m.M
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	goto Y
fd:
	p1 = Fn20127(m, f, 54, am, aa, bf)
	a = m.M
	p2 = m.ExcPending
	if p2 != 0 {
		goto a
	}
	goto fe
ff:
	p7 = Fn20127(m, f, 31, cS, aa, am)
	a = m.M
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	goto fg
c8:
	iO = 0
	qc = Fn20127(m, f, 9, iO, aa, iO)
	a = m.M
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	goto Y
c9:
	Fn20684(m, cX, f, iQ)
	a = m.M
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
	goto X
da:
	qm = Fn20127(m, f, 99, iR, iT, iS)
	a = m.M
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	goto aa
	goto aa
}
func Fn21598(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a3, oK, b, oL, cw, cx, oM, oN, oO, oP, a4, oQ, fr, oR, aB, X int32
	var fs, oS, ft, oT, oU, oV, oW, oX, oY, oZ, o0, o1, fu, Y, fv, cy int32
	var o2, fw, fx, o3, cz, fy, o4, o5, o6, aC, o7, fz, o8, o9, fA, pa int32
	var cA, pb, pc, fB, fC, A, K, fD, fE, fF, pd, fG, fH, fI, pe, pf int32
	var cB, fJ, fK, pg, cC, cD, fL, ph, fM, cE, fN, fO, fP, fQ, pi, fR int32
	var fS, fT, pj, pk, cF, fU, fV, pl, cG, cH, fW, pm, fX, cI, fY, pn int32
	var fZ, po, aD, pp, pq, pr, ps, pt, pu, pv, a5, a6, a7, pw, px, py int32
	var a8, f0, f1, f2, a9, pz, pA, f3, pB, f4, L, f5, pC, N, f6, pD int32
	var pE, pF, f7, f8, f9, pG, cJ, ga, gb, pH, cK, gc, pI, pJ, gd, cL int32
	var cM, ge, pK, pL, pM, gf, gg, gh, gi, pN, cN, gj, pO, pP, pQ, cO int32
	var gk, cP, pR, pS, pT, ba, pU, pV, cQ, pW, pX, pY, bb, gl, gm, gn int32
	var pZ, p0, gp, p1, cR, p2, bc, p3, p4, p5, p6, gq, p7, p8, gr, p9 int32
	var qa, qb, qc, qd, qe, qf, qg, cS, qh, qi, gs, qj, cT, qk, aE, ql int32
	var gt, qm, qn, j, qo, bd, qp, cU, gu, qq, qr, cV, qs, qt, qu, qv int32
	var qw, cW, cX, qx, qy, qz, gv, cY, gw, aF, u, qA, qB, gx, qC, gy int32
	var gz, qD, qE, cZ, gA, qF, qG, c0, qH, qI, qJ, qK, qL, c1, be, c2 int32
	var qM, qN, qO, qP, qQ, qR, c3, qS, qT, qU, qV, gB, gC, qW, qX, gD int32
	var qY, qZ, q0, q1, gE, q2, q3, aG, c4, gF, q4, q5, q6, q7, Z, gG int32
	var gH, B, q8, c5, q9, ra, rb, rc, c6, gI, gJ, gK, bf, rd, re, gL int32
	var rf, gM, c7, bg, rg, gN, c8, rh, ri, gO, gP, rj, rk, rl, rm, gQ int32
	var rn, ro, rp, rq, s, rr, ah, gR, rs, gS, c9, rt, gT, ru, gU, rv int32
	var rw, rx, ry, gV, rz, rA, gW, rB, ai, rC, rD, gX, aH, rE, rF, rG int32
	var rH, rI, rJ, gY, da, rK, rL, rM, rN, rO, gZ, rP, rQ, rR, rS, rT int32
	var rU, bh, bi, rV, rW, g0, rX, rY, db, g1, g2, g3, bj, rZ, r0, aI int32
	var r1, y, r2, r3, r4, g4, aJ, r5, r6, r7, r8, r9, sa, g5, sb, sc int32
	var sd, se, sf, g6, sg, sh, si, g7, O, sj, g8, sk, sl, sm, sn, aj int32
	var g9, ha, bk, so, sp, hb, sq, hc, bl, hd, bm, P, sr, n, ss, st int32
	var he, hf, dc, bn, su, sv, sw, sx, hg, sy, hh, hi, hj, Q, sz, sA int32
	var sB, sC, ak, sD, hk, hl, aK, sE, hm, sF, sG, sH, sI, bo, sJ, sK int32
	var hn, ho, bp, sL, sM, hp, sN, hq, hr, sO, sP, sQ, sR, hs, sS, ht int32
	var hu, bq, sT, sU, hv, sV, hw, hx, sW, sX, sY, sZ, s0, s1, s2, s3 int32
	var s4, s5, s6, s7, s8, br, s9, hy, ta, tb, hz, hA, tc, td, hB, o int32
	var te, hC, hD, d, dd, aa, hE, tf, tg, th, ti, hF, hG, hH, tj, hI int32
	var hJ, hK, tk, tl, de, hL, hM, tm, df, dg, hN, tn, hO, dh, hP, di int32
	var hQ, hR, to, hS, hT, hU, tp, tq, dj, hV, hW, tr, dk, dl, hX, ts int32
	var hY, dm, hZ, dn, bs, tt, al, tu, r, tv, do, tw, h0, tx, ty, tz int32
	var h1, tA, tB, tC, tD, tE, h2, tF, tG, tH, h3, tI, tJ, tK, dp, tL int32
	var tM, h4, tN, tO, tP, h5, tQ, h6, tR, h7, h8, tS, h9, tT, tU, tV int32
	var ia, ib, ic, tW, id, ie, ig, tX, tY, dq, ih, ii, tZ, dr, ds, ij int32
	var t0, ik, dt, il, im, in, io, t1, ip, iq, ir, t2, t3, du, is, it int32
	var t4, dv, dw, iu, t5, iv, dx, iw, t6, ix, iy, t7, t8, t9, ua, ub int32
	var uc, ud, iz, iA, iB, ue, uf, ug, uh, iC, ui, iD, iE, uj, iF, uk int32
	var ul, um, z, iG, un, iH, uo, up, iI, iJ, uq, ur, us, iK, ut, uu int32
	var iL, uv, uw, ux, iM, uy, uz, iN, iO, iP, uA, iQ, iR, iS, uB, uC int32
	var dy, iT, iU, uD, dz, dA, iV, uE, iW, dB, bt, uF, iX, iY, bu, uG int32
	var uH, iZ, uI, i0, i1, uJ, uK, i2, i3, bv, uL, uM, i4, uN, i5, i6 int32
	var uO, uP, i7, i8, bw, uQ, uR, i9, uS, ja, jb, uT, uU, uV, uW, jc int32
	var jd, je, uX, jf, jg, jh, uY, uZ, dC, ji, jj, u0, dD, dE, jk, u1 int32
	var jl, dF, dG, jm, jn, bx, u2, u3, jo, u4, jp, jq, u5, u6, u7, jr int32
	var js, by, u8, u9, jt, va, ju, jv, vb, vc, vd, ve, jw, jx, bz, vf int32
	var vg, jy, vh, jz, jA, vi, jB, vj, vk, jC, jD, bA, vl, vm, jE, vn int32
	var jF, jG, vo, vp, jH, jI, bB, vq, vr, jJ, vs, jK, bC, jL, bD, R int32
	var vt, p, vu, vv, jM, jN, dH, bE, vw, vx, vy, vz, jO, vA, jP, jQ int32
	var jR, I, vB, dI, jS, vC, vD, jT, vE, vF, vG, dJ, vH, vI, vJ, vK int32
	var vL, vM, vN, vO, vP, vQ, jU, jV, bF, vR, vS, jW, vT, jX, jY, jZ int32
	var vU, vV, vW, vX, dK, j0, j1, dL, vY, dM, dN, j2, aL, vZ, j3, v0 int32
	var v1, v2, v3, k, j4, v4, j5, v5, aM, v6, v7, v8, dO, v9, wa, wb int32
	var wc, wd, we, bG, dP, dQ, j6, j7, bH, wf, wg, j8, wh, j9, ka, wi int32
	var wj, wk, dR, wl, wm, kb, wn, bI, aN, kc, kd, wo, ke, kf, kg, wp int32
	var wq, dS, kh, ki, wr, dT, dU, kj, ws, kk, dV, kl, km, kn, bJ, wt int32
	var wu, ko, wv, kp, kq, ww, wx, wy, wz, kr, ks, kt, ku, wA, kv, kw int32
	var kx, wB, wC, dW, ky, kz, wD, dX, dY, kA, wE, kB, dZ, kC, am, kD int32
	var d0, C, wF, kE, wG, wH, i, wI, kF, g, aO, wJ, d1, bK, bL, wK int32
	var d2, wL, kG, aP, wM, bM, kH, kI, kJ, bN, bO, d3, d4, kK, wN, wO int32
	var kL, kM, wP, d5, kN, kO, wQ, wR, wS, wT, kP, wU, kQ, d6, d7, kR int32
	var wV, wW, wX, kS, kT, kU, kV, wY, d8, wZ, w0, bP, d9, kW, ea, kX int32
	var w1, w2, kY, eb, S, ab, kZ, k0, an, k1, T, ec, ao, bQ, ed, ee int32
	var ef, k2, w3, w4, w5, k3, eg, eh, bR, k4, bS, bT, bU, w6, w7, w8 int32
	var k5, bV, w9, xa, k6, k7, bW, k8, ei, ej, k9, xb, xc, xd, la, lb int32
	var lc, ld, xe, ek, bX, ap, xf, aQ, le, lf, lg, el, aq, em, aR, lh int32
	var en, li, lj, bY, bZ, lk, ll, xg, lm, xh, v, ln, b0, eo, lo, xi int32
	var lp, xj, ac, xk, lq, xl, xm, J, lr, ad, xn, aS, xo, ls, ep, eq int32
	var xp, lt, xq, xr, er, lu, lv, w, lw, b1, es, lx, xs, ly, xt, lz int32
	var xu, xv, xw, xx, ar, xy, lA, et, D, b2, eu, lB, lC, xz, lD, xA int32
	var ev, ew, xB, xC, lE, b3, ex, xD, lF, xE, xF, lG, lH, xG, lI, ey int32
	var lJ, lK, lL, lM, as, at, au, xH, ez, eA, eB, xI, av, eC, ae, lN int32
	var xJ, lO, xK, xL, aw, b4, xM, xN, lP, xO, l, xP, xQ, lQ, b5, xR int32
	var eD, xS, xT, eE, lR, lS, lT, b6, xU, xV, lU, xW, lV, lW, xX, xY int32
	var xZ, x0, x1, lX, lY, x2, x3, x4, x5, x6, aT, eF, lZ, x7, c, x8 int32
	var l2, x9, ya, yb, yc, eG, eH, l3, eI, b7, eJ, eK, eL, yd, aU, l4 int32
	var l5, l6, l7, ye, l8, l9, ma, mb, yf, mc, md, me, yg, mf, yh, yi int32
	var yj, eM, eN, yk, aV, mg, mh, mi, mj, yl, mk, ml, mm, mn, ym, mo int32
	var eO, eP, yn, aW, mp, mq, mr, ms, yo, ax, mt, yp, b8, eQ, mu, mv int32
	var mw, mx, yq, b9, my, mz, yr, mA, ay, mB, ys, ca, eR, mC, mD, mE int32
	var mF, yt, cb, mG, mH, yu, mI, mJ, mK, yv, yw, yx, mL, mM, mN, mO int32
	var mP, yy, yz, yA, mQ, yB, mR, mS, mT, mU, yC, yD, yE, mV, yF, mW int32
	var mX, mY, yG, yH, yI, mZ, m0, m1, m2, yJ, yK, yL, m3, m4, m5, m6 int32
	var yM, yN, yO, m7, m8, m9, na, yP, yQ, yR, nb, nc, nd, ne, yS, yT int32
	var yU, nf, yV, yW, yX, yY, ng, yZ, y0, nh, y1, y2, y3, y4, y5, eS int32
	var ni, nj, eT, y6, y7, az, nk, y8, y9, za, zb, cc, nl, zc, zd, ze int32
	var zf, zg, zh, zi, zj, nm, nn, cd, zk, zl, no, zm, np, nq, nr, zn int32
	var ns, nt, eU, zo, nu, zp, nv, nw, nx, ce, zq, zr, ny, zs, nz, nA int32
	var nB, zt, zu, nC, nD, cf, zv, zw, nE, zx, nF, cg, zy, nG, aX, zz int32
	var nH, zA, zB, zC, nI, zD, zE, zF, zG, zH, zI, zJ, zK, zL, nJ, ch int32
	var U, zM, q, zN, zO, nK, nL, eV, ci, zP, zQ, zR, zS, nM, zT, nN int32
	var nO, nP, V, zU, zV, zW, zX, nQ, zY, zZ, nR, z0, z1, z2, eW, nS int32
	var z3, z4, nT, nU, aY, cj, eX, nV, eY, eZ, e0, e1, nW, z5, z6, z7 int32
	var nX, e2, e3, ck, nY, e4, e5, e6, z8, z9, Aa, cl, nZ, Ab, Ac, E int32
	var n0, Ad, Ae, Af, n1, Ag, Ah, e7, Ai, n2, Aj, n3, n4, Ak, Al, Am int32
	var n5, cm, n6, n7, An, Ao, e8, e9, n8, Ap, Aq, n9, oa, ob, Ar, As int32
	var oc, At, od, aZ, a0, cn, fa, oe, fb, fc, fd, fe, of, Au, Av, Aw int32
	var og, ff, fg, co, oh, fh, fi, fj, Ax, Ay, Az, cp, oi, AA, AB, F int32
	var oj, AC, AD, AE, ok, AF, AG, cq, AH, ol, AI, cr, om, AJ, AK, h int32
	var on, oo, AL, op, AM, aA, oq, AN, cs, af, ag, fk, AO, AP, or, AQ int32
	var AR, AS, AT, os, AU, ot, ou, AV, AW, ct, fl, ov, AX, AY, AZ, A0 int32
	var cu, fm, A1, ow, ox, A2, A3, a1, fn, A4, oy, A5, oz, G, oA, A6 int32
	var e, f, A7, x, t, A8 int32
	var oB, A9, Ba, W, Bb, Bc, a2, oC, Bd, Be, Bf, Bg, oD, oE, oF, fo int64
	var Bh, cv, Bi, oG, Bj, fp, oH, Bk, Bl, Bm, Bn, Bo, Bp, H, oI, Bq int64
	var fq, oJ, Br int64
	_, _, _, _, _, _ = rk, rp, te, x3, Ag, AF
	a3 = 0
	oK = m.G0
	b = oK - 464
	m.G0 = b
	oL = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(oL)
	cw = b + 428
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = 1048576
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = a3
	*(*int64)(unsafe.Add(a, uint32(cw))) = 0
	cx = l0 + 1560
	oM = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	if oM != 0 {
		goto bp
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = 0
	oP = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = oP & -4194305
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+440)))
	if oQ&8 != 0 {
		goto s
	}
	fr = 8422056
	oR = m.G0
	aB = oR - 16
	m.G0 = aB
	X = *(*int32)(unsafe.Add(a, uint32(a4)+192))
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = fs
	if l0 == fs {
		goto t
	}
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if oS&8 == 0 {
		goto t
	}
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if ft != 0 {
		goto br
	}
	if X != 0 {
		goto aq
	}
	Y = a3
ar:
	m.G0 = aB + 16
	if Y == 0 {
		aC = fr
		goto n
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if fv == 104 {
		goto bs
	}
	cz = 104 - fv
as:
	if cz != 0 {
		aC = fr
		goto n
	}
	fy = 9196281
	o4 = Fn21388(m, l0, a4)
	a = m.M
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	if o4 == 20 {
		aC = fy
		goto n
	}
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+440)))
	if o6&2 == 0 {
		aC = fy
		goto n
	}
	x = 1
	t = b
e:
	Fn21972(m, t+428)
	a = m.M
	A8 = m.ExcPending
	if A8 != 0 {
		goto a
	}
	m.G0 = t + 464
	return x
bp:
	oN = *(*int32)(unsafe.Add(a, uint32(cx)))
	oO = 0
	*(*uint8)(unsafe.Add(a, uint32(oN))) = uint8(oO)
	goto bq
s:
	fA = Fn21565(m, l0)
	a = m.M
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	if fA != 0 {
		e = fA
		f = b
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = cA & -3670017
	pb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	pc = *(*int32)(unsafe.Add(a, uint32(pb)+36))
	oB = *(*int64)(unsafe.Add(a, uint32(pc)+8))
	if oB&3221225472 != 0 {
		A = 0
		goto at
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2075)))
	if oB&7 == 0 {
		A = fB
		goto at
	}
	if cA&65536 != 0 {
		goto bt
	}
	fC = fB
bu:
	A = fC
at:
	if cA&262144 != 0 {
		goto au
	}
	K = l0 + 780
	fD = 28
	fE = 0
	fF = *(*int32)(unsafe.Add(a, uint32(K)))
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(K)+62)))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(pd)+uint32(_consts[47]))))
	fH = fG & fD
	fI = *(*int32)(unsafe.Add(a, uint32(fF+fH<<2)))
	if fI == fE {
		goto bv
	}
	pe = *(*int32)(unsafe.Add(a, uint32(K)+4))
	pf = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cB = fH
	fJ = fI
	fK = fE
bw:
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(cB+pe))))
	if pg == fD {
		cE = fJ
		goto av
	}
	cC = 0
	cD = (cB + 1) & fG
	fL = *(*int32)(unsafe.Add(a, uint32(fF+cD<<2)))
	if fL == cC {
		cE = cC
		goto av
	}
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(cD+pf))))
	fM = fK + 1
	if uint32(fM&255) <= uint32(ph) {
		cB = cD
		fJ = fL
		fK = fM
		goto bw
	}
	cE = cC
av:
	fN = cE
bx:
	if fN == 0 {
		goto au
	}
	fO = 28
	fP = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(K)))
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(K)+62)))
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(pi)+uint32(_consts[47]))))
	fS = fR & fO
	fT = *(*int32)(unsafe.Add(a, uint32(fQ+fS<<2)))
	if fT == fP {
		goto by
	}
	pj = *(*int32)(unsafe.Add(a, uint32(K)+4))
	pk = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cF = fS
	fU = fT
	fV = fP
bz:
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(cF+pj))))
	if pl == fO {
		cI = fU
		goto aw
	}
	cG = 0
	cH = (cF + 1) & fR
	fW = *(*int32)(unsafe.Add(a, uint32(fQ+cH<<2)))
	if fW == cG {
		cI = cG
		goto aw
	}
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(cH+pk))))
	fX = fV + 1
	if uint32(fX&255) <= uint32(pm) {
		cF = cH
		fU = fW
		fV = fX
		goto bz
	}
	cI = cG
aw:
	fY = cI
bA:
	aD = fY
I:
	pp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	pq = *(*int32)(unsafe.Add(a, uint32(l0)+2060))
	pr = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[pr].(func(*base.Module, int32))(m, pq)
	a = m.M
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2060)) = 0
	pt = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	pu = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[pu].(func(*base.Module, int32))(m, pt)
	a = m.M
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+1536))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+1540))
	if a6 == a7 {
		goto bB
	}
	if a6 == 0 {
		a8 = a5
		goto J
	}
	if a7 == 0 {
		a8 = a5
		goto J
	}
	pw = *(*int32)(unsafe.Add(a, uint32(a6)))
	px = *(*int32)(unsafe.Add(a, uint32(a7)))
	if pw != px {
		a8 = a5
		goto J
	}
	py = Fn21757(m, a6, a7)
	a = m.M
	a8 = py
J:
	f0 = a8
bC:
	if f0 == 0 {
		goto ax
	}
	f1 = 4
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if f2 != 0 {
		goto bD
	}
bE:
	L = 0
bF:
	if L == 0 {
		goto ax
	}
	f5 = Fn21599(m, L, b+448)
	a = m.M
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	if f5 != 0 {
		x = f5
		t = b
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+448))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if f6 != 91 {
		goto bG
	}
	pF = Fn28022(m, N)
	a = m.M
	f7 = pF - 1
	if f7 != 0 {
		goto bH
	}
bI:
	f8 = 93
	f9 = Fn28014(m, N, f8)
	a = m.M
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(f9))))
	if pG == f8 {
		goto bJ
	}
	cJ = 0
bK:
	if cJ != 0 {
		gc = cJ
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = N
bL:
	pJ = 9158350
	if L == 0 {
		goto bM
	}
	gd = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if gd != 0 {
		goto bN
	}
	gi = L
bO:
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	cN = base.B2i32(pN == 0)
aA:
	if cN != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = L + 5
	gj = Fn21687(m, 8560657, b+400)
	a = m.M
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2060)) = gj
	if gj != 0 {
		goto K
	}
	x = 27
	t = b
	goto e
L:
	oX = *(*int32)(unsafe.Add(a, uint32(X)))
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+52))
	oZ = m.T0[oY].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, X, l0, 15, 0, aB+12)
	a = m.M
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if oZ != 0 {
		goto bP
	}
	fu = o1
bQ:
	Y = fu
	goto ar
aq:
	oU = *(*int32)(unsafe.Add(a, uint32(X)))
	oV = *(*int32)(unsafe.Add(a, uint32(oU)+8))
	if oV <= 0 {
		goto L
	}
	Fn21519(m, l0, X, 9070233, 0)
	a = m.M
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	goto L
t:
	if X == 0 {
		Y = a3
		goto ar
	}
	goto L
br:
	if X == 0 {
		goto t
	}
	oT = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	if oT <= 0 {
		goto t
	}
	goto aq
a:
	return 0
bP:
	fu = 0
	goto bQ
n:
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if o7&8 == 0 {
		goto s
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if fz != 0 {
		goto bR
	}
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = aC
	Fn21517(m, l0, 8567418, b+416)
	a = m.M
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	goto s
bT:
	fx = 50
	if cy != fx {
		cz = fx - cy
		goto as
	}
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+2)))
	cz = o3
	goto as
bs:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	if cy != 51 {
		goto bT
	}
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+2)))
	if o2 != 0 {
		goto bU
	}
	fw = 9188781
bV:
	aC = fw
	goto n
bU:
	fw = 8422056
	goto bV
bR:
	o8 = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	if o8 <= 0 {
		goto s
	}
	goto bS
c:
	if e != 100 {
		x = e
		t = f
		goto e
	}
	Fn21514(m, l0, 8844501, 0)
	a = m.M
	A7 = m.ExcPending
	if A7 != 0 {
		goto a
	}
	x = 100
	t = f
	goto e
bt:
	fC = 4
	goto bu
au:
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if pn&1 != 0 {
		aD = 9126666
		goto I
	}
	fZ = (A - 1) & 255
	if 4 < uint32(fZ) {
		aD = 9029883
		goto I
	}
	po = *(*int32)(unsafe.Add(a, uint32(fZ<<2)+uint32(_consts[50])))
	aD = po
	goto I
bv:
	fN = 0
	goto bx
by:
	fY = 0
	goto bA
K:
	p6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gq = A & 255
	p7 = *(*int32)(unsafe.Add(a, uint32(l0)+1912))
	p8 = *(*int32)(unsafe.Add(a, uint32(l0)+1916))
	gr = Fn21589(m, l0, p6, aD, gq, p7, p8, 0)
	a = m.M
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	if gr != 0 {
		e = gr
		f = b
		goto c
	}
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if qa&2 != 0 {
		goto u
	}
	W = *(*int64)(unsafe.Add(a, uint32(l0)+1888))
	switch A&255 - 1 {
	case 0:
		goto bW
	case 1:
		goto bX
	case 2:
		goto bY
	case 3:
		goto bZ
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+1888)) = 0
u:
	sB = Fn21903(m, l0)
	a = m.M
	sC = m.ExcPending
	if sC != 0 {
		goto a
	}
	ak = sB
v:
	if ak != 0 {
		e = ak
		f = b
		goto c
	}
	switch A&255 - 1 {
	case 0, 3:
		goto b0
	default:
	}
w:
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2077)))
	if sK&2 == 0 {
		goto o
	}
	switch A & 255 {
	case 0, 5:
		goto b1
	case 1, 4:
		goto aB
	default:
	}
o:
	s9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hy = Fn21388(m, l0, s9)
	a = m.M
	ta = m.ExcPending
	if ta != 0 {
		goto a
	}
	if hy != 0 {
		o = hy
		goto x
	}
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2064)))
	if tb == 10 {
		goto y
	}
	hz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if hz != 0 {
		goto b2
	}
	td = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2068)))
	if td&8 != 0 {
		goto y
	}
	o = 11
x:
	te = base.B2i32(19 < uint32(o))
	if 19 < uint32(o) {
		goto b3
	}
	hC = -32768
b4:
	hD = l0 + 1932
	d = l0 + 780
	dd = 0
b5:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch dd - 1 {
	case 0:
		goto b6
	case 1:
		goto b7
	case 2:
		goto b8
	case 3:
		goto b9
	case 4:
		goto ca
	case 5:
		goto cb
	case 6:
		goto cc
	case 7:
		goto cd
	case 8:
		goto ce
	case 9:
		goto cf
	case 10:
		goto cg
	case 11:
		goto ch
	case 12:
		goto ci
	case 13:
		goto cj
	case 14:
		goto ck
	case 15:
		goto cl
	case 16:
		goto cm
	case 17:
		goto cn
	case 18:
		goto co
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD
	hE = Fn22171(m, b+428, 9292837, b+48)
	a = m.M
	tf = m.ExcPending
	if tf != 0 {
		goto a
	}
	if hE != 0 {
		e = hE
		f = b
		goto c
	}
	tg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	th = *(*int32)(unsafe.Add(a, uint32(l0)+1916))
	ti = *(*int32)(unsafe.Add(a, uint32(l0)+1912))
	hF = 53
	hG = 0
	hH = *(*int32)(unsafe.Add(a, uint32(d)))
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+62)))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(tj)+uint32(_consts[47]))))
	hJ = hI & hF
	hK = *(*int32)(unsafe.Add(a, uint32(hH+hJ<<2)))
	if hK == hG {
		goto cp
	}
	tk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	tl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	de = hJ
	hL = hK
	hM = hG
cq:
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(de+tk))))
	if tm == hF {
		dh = hL
		goto aC
	}
	df = 0
	dg = (de + 1) & hI
	hN = *(*int32)(unsafe.Add(a, uint32(hH+dg<<2)))
	if hN == df {
		dh = df
		goto aC
	}
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(dg+tl))))
	hO = hM + 1
	if uint32(hO&255) <= uint32(tn) {
		de = dg
		hL = hN
		hM = hO
		goto cq
	}
	dh = df
aC:
	hP = dh
cr:
	if hP != 0 {
		goto cs
	}
	dn = th
	bs = ti
ct:
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(tg)+440)))
	if tt&2 != 0 {
		goto cu
	}
	iF = Fn22170(m, b+428, bs)
	a = m.M
	uk = m.ExcPending
	if uk != 0 {
		goto a
	}
	if iF != 0 {
		e = iF
		f = b
		goto c
	}
	if dn == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dn
	ul = Fn22171(m, b+428, 8560024, b+16)
	a = m.M
	um = m.ExcPending
	if um != 0 {
		goto a
	}
	z = ul
h:
	if z != 0 {
		e = z
		f = b
		goto c
	}
p:
	iG = (o - 11) & 255
	if uint32(iG) <= 19 {
		goto cv
	}
	iH = 9212236
cw:
	*(*int32)(unsafe.Add(a, uint32(b))) = iH
	uo = Fn22171(m, b+428, 9351227, b)
	a = m.M
	up = m.ExcPending
	if up != 0 {
		goto a
	}
	h = uo
d:
	if h != 0 {
		e = h
		f = b
		goto c
	}
b:
	on = dd + 1
	if on != 20 {
		dd = on
		goto b5
	}
	oo = 0
	Fn21963(m, l0, oo, oo, -1)
	a = m.M
	AL = m.ExcPending
	if AL != 0 {
		goto a
	}
	op = b + 428
	AM = m.G0
	aA = AM - 16
	m.G0 = aA
	oq = 2
	if l0 == 0 {
		G = oq
		goto i
	}
	AN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if AN == 0 {
		G = oq
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(o)
	cs = *(*int32)(unsafe.Add(a, uint32(op)))
	af = *(*int32)(unsafe.Add(a, uint32(op)+4))
	ag = l0 + 212
	fk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if fk == 0 {
		goto cx
	}
	AO = *(*int32)(unsafe.Add(a, uint32(fk)+8))
	AP = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	or = base.B2i32(uint32(AP) <= uint32(AO))
cy:
	if or == 0 {
		goto aD
	}
	Br = Fn21904(m, l0)
	a = m.M
	AQ = m.ExcPending
	if AQ != 0 {
		goto a
	}
	if Br != 0 {
		goto aD
	}
	AR = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if uint32(AR) < uint32(af) {
		ct = af
		fl = cs
		goto M
	}
	AS = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	AT = AS | 32
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(AT)
	os = Fn21848(m, l0, cs, af, af, aA+4)
	a = m.M
	AU = m.ExcPending
	if AU != 0 {
		goto a
	}
	if os != 0 {
		G = os
		goto i
	}
	ot = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	ou = af - ot
	if ou != 0 {
		goto cz
	}
	AV = Fn21849(m, l0)
	a = m.M
	AW = m.ExcPending
	if AW != 0 {
		goto a
	}
	G = AV
i:
	m.G0 = aA + 16
	if uint32(o) < 20 {
		e = G
		f = b
		goto c
	}
	oA = int32(*(*int16)(unsafe.Add(a, uint32(l0)+277)))
	if 0 <= oA {
		e = G
		f = b
		goto c
	}
	A6 = oA & 32767
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(A6)
	e = G
	f = b
	goto c
ax:
	pP = *(*int32)(unsafe.Add(a, uint32(l0)+1540))
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(pP)+22)))
	cO = b + 448
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = 1048576
	*(*int32)(unsafe.Add(a, uint32(cO)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(cO))) = 0
	gk = pQ & 4
	cP = Fn22169(m, b+448, 9297040, 6)
	a = m.M
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	if cP != 0 {
		ba = cP
		goto aE
	}
	if gk == 0 {
		ba = cP
		goto aE
	}
	pS = Fn22169(m, b+448, 9007856, 1)
	a = m.M
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
	ba = pS
aE:
	if ba != 0 {
		cR = ba
		goto aF
	}
	pU = *(*int32)(unsafe.Add(a, uint32(l0)+1540))
	pV = *(*int32)(unsafe.Add(a, uint32(pU)+4))
	cQ = Fn22170(m, b+448, pV)
	a = m.M
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	if cQ != 0 {
		bb = cQ
		goto aG
	}
	if gk == 0 {
		bb = cQ
		goto aG
	}
	pX = Fn22169(m, b+448, 9007719, 1)
	a = m.M
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	bb = pX
aG:
	if bb != 0 {
		cR = bb
		goto aF
	}
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+1540))
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(gl)+20)))
	gn = *(*int32)(unsafe.Add(a, uint32(gl)))
	pZ = int32(*(*uint16)(unsafe.Add(a, uint32(gn)+28)))
	if gm == pZ {
		goto cA
	}
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = gm
	gp = Fn22171(m, b+448, 8431268, b+384)
	a = m.M
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	if gp == 0 {
		goto aH
	}
	cR = gp
aF:
	*(*int32)(unsafe.Add(a, uint32(l0)+2060)) = 0
	Fn21972(m, b+448)
	a = m.M
	p2 = m.ExcPending
	if p2 != 0 {
		goto a
	}
	e = cR
	f = b
	goto c
bB:
	f0 = 1
	goto bC
bD:
	a9 = f2
cC:
	pz = *(*int32)(unsafe.Add(a, uint32(a9)))
	pA = Fn21954(m, pz, 8439475, f1)
	a = m.M
	if pA != 0 {
		goto cD
	}
cE:
	f4 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if f4 != 0 {
		a9 = f4
		goto cC
	}
	goto bE
cD:
	f3 = *(*int32)(unsafe.Add(a, uint32(a9)))
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(f3+f1))))
	if pB&254 == 58 {
		L = f3
		goto bF
	}
	goto cE
ay:
	pI = 0
	*(*uint8)(unsafe.Add(a, uint32(gc))) = uint8(pI)
	goto az
cF:
	ga = 58
	gb = Fn28014(m, N, ga)
	a = m.M
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(gb))))
	if pH == ga {
		goto cG
	}
	cK = 0
cH:
	if cK == 0 {
		goto az
	}
	gc = cK
	goto ay
bG:
	if f6 != 0 {
		goto cF
	}
	pD = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[pD].(func(*base.Module, int32))(m, N)
	a = m.M
	pE = m.ExcPending
	if pE != 0 {
		goto a
	}
	goto bL
bH:
	base.MemoryCopy(m, N, N+1, f7)
	goto bI
bJ:
	cJ = f9
	goto bK
cG:
	cK = gb
	goto cH
bM:
	cN = base.B2i32(pJ|L == 0)
	goto aA
bN:
	cL = 9158351
	cM = L
	ge = gd
cI:
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(ge)+uint32(_consts[51]))))
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(pL)+uint32(_consts[51]))))
	if pK != pM {
		goto cJ
	}
	gf = 1
	gg = cM + gf
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	if gh != 0 {
		cL = cL + gf
		cM = gg
		ge = gh
		goto cI
	}
	gi = gg
	goto bO
cJ:
	cN = 0
	goto aA
aH:
	bc = b + 448
	p3 = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	*(*int32)(unsafe.Add(a, uint32(b+444))) = p3
	p4 = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	*(*int64)(unsafe.Add(a, uint32(bc)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2060)) = p4
	Fn21972(m, b+448)
	a = m.M
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	goto K
cA:
	A9 = *(*int64)(unsafe.Add(a, uint32(gn)+16))
	p0 = *(*int32)(unsafe.Add(a, uint32(pp)+36))
	Ba = *(*int64)(unsafe.Add(a, uint32(p0)+16))
	if A9 == Ba {
		goto aH
	}
	goto cB
bW:
	if W == 0 {
		goto u
	}
	rY = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if rY != 0 {
		goto cK
	}
	g9 = 17
	ha = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if ha != 0 {
		goto cL
	}
cM:
	bl = 0
cN:
	if bl != 0 {
		goto cO
	}
	oF = W
cP:
	sz = Fn21899(m, l0, oF)
	a = m.M
	sA = m.ExcPending
	if sA != 0 {
		goto a
	}
	ak = sz
	goto v
aI:
	if gI != 0 {
		goto cQ
	}
	rV = Fn21903(m, l0)
	a = m.M
	rW = m.ExcPending
	if rW != 0 {
		goto a
	}
	g0 = rV
cR:
	Bf = Fn21904(m, l0)
	a = m.M
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+1888)) = Bf
	ak = g0
	goto v
aJ:
	*(*int32)(unsafe.Add(a, uint32(l0)+1948)) = c6
	gI = c6
	goto aI
bX:
	qe = *(*int32)(unsafe.Add(a, uint32(l0)+1952))
	if qe != 0 {
		goto cS
	}
	qg = *(*int32)(unsafe.Add(a, _consts[52]))
	cS = m.T0[qg].(func(*base.Module, int32, int32) int32)(m, 1, 368)
	a = m.M
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1952)) = cS
	if cS == 0 {
		goto cT
	}
	Fn21638(m, cS)
	a = m.M
	qi = m.ExcPending
	if qi != 0 {
		goto a
	}
	gs = *(*int32)(unsafe.Add(a, uint32(l0)+492))
	qj = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+1952))
	Fn21638(m, cT)
	a = m.M
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	if gs != 0 {
		goto cU
	}
cV:
	c5 = 0
cW:
	if c5 != 0 {
		goto cX
	}
	rc = *(*int32)(unsafe.Add(a, uint32(l0)+1952))
	c6 = rc
	goto aJ
bY:
	qd = *(*int32)(unsafe.Add(a, uint32(l0)+496))
	c6 = qd
	goto aJ
bZ:
	if W == 0 {
		goto u
	}
	qb = Fn21899(m, l0, W)
	a = m.M
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
	ak = qb
	goto v
cS:
	qf = *(*int32)(unsafe.Add(a, uint32(l0)+1948))
	gI = qf
	goto aI
cT:
	x = 27
	t = b
	goto e
f:
	Fn21638(m, cT)
	a = m.M
	q8 = m.ExcPending
	if q8 != 0 {
		goto a
	}
	c5 = B
	goto cW
z:
	B = 27
	goto f
cU:
	aE = Fn21653(m, l0)
	a = m.M
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	if aE == 0 {
		goto z
	}
	gt = Fn21654(m, cT, aE)
	a = m.M
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	if gt != 0 {
		B = gt
		goto f
	}
	qn = *(*int32)(unsafe.Add(a, _consts[53]))
	j = gs
cY:
	qo = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if qo != 0 {
		goto cZ
	}
	gw = aE
c0:
	aF = j
c1:
	u = Fn21655(m, gw)
	a = m.M
	qA = m.ExcPending
	if qA != 0 {
		goto a
	}
	if u == 0 {
		goto c2
	}
	qB = *(*int32)(unsafe.Add(a, uint32(aF)+32))
	gx = Fn21656(m, u, qB)
	a = m.M
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	if gx != 0 {
		B = gx
		goto f
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aF)+28))
	if gy != 0 {
		goto c3
	}
c4:
	qE = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if qE == 0 {
		goto c5
	}
c6:
	be = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if be&128 == 0 {
		goto c7
	}
	Bc = *(*int64)(unsafe.Add(a, uint32(j)+56))
	a2 = Bc
c8:
	if be&3 != 0 {
		goto c9
	}
	if be&16 != 0 {
		goto da
	}
	if be&64 != 0 {
		goto db
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if a2 == 0 {
		goto dc
	}
	gE = base.I32_wrap_i64(a2)
dd:
	q2 = Fn21643(m, u, q1, gE)
	a = m.M
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	aG = q2
N:
	if aG != 0 {
		B = aG
		goto f
	}
de:
	c4 = 0
	gF = *(*int32)(unsafe.Add(a, uint32(j)+44))
	if gF == c4 {
		Z = c4
		goto O
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if q4 == 0 {
		goto df
	}
dg:
	q6 = Fn21659(m, u, gF)
	a = m.M
	q7 = m.ExcPending
	if q7 != 0 {
		goto a
	}
	Z = q6
O:
	if Z == 0 {
		goto dh
	}
di:
	if Z == 0 {
		goto dj
	}
dk:
	if Z != 0 {
		B = Z
		goto f
	}
	goto cV
cZ:
	bd = Fn21655(m, aE)
	a = m.M
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	if bd != 0 {
		goto dl
	}
	gv = aE
	cY = 27
dm:
	if cY != 0 {
		B = cY
		goto f
	}
	gw = gv
	goto c0
dl:
	cU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if cU != 0 {
		goto dn
	}
do:
	qq = Fn21658(m, bd, cU)
	a = m.M
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	cW = qq
dp:
	if cW != 0 {
		B = cW
		goto f
	}
	cX = Fn21653(m, l0)
	a = m.M
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	if cX == 0 {
		goto z
	}
	qy = Fn21654(m, bd, cX)
	a = m.M
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	gv = cX
	cY = qy
	goto dm
dq:
	cV = Fn22180(m, cU, gu)
	a = m.M
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	if cV == 0 {
		goto z
	}
	qt = Fn21658(m, bd, cV)
	a = m.M
	qu = m.ExcPending
	if qu != 0 {
		goto a
	}
	qv = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[qv].(func(*base.Module, int32))(m, cV)
	a = m.M
	qw = m.ExcPending
	if qw != 0 {
		goto a
	}
	cW = qt
	goto dp
dn:
	gu = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if gu != 0 {
		goto dq
	}
	goto do
c2:
	Z = 27
	goto O
c3:
	gz = Fn21657(m, u, gy)
	a = m.M
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	if gz != 0 {
		B = gz
		goto f
	}
	goto c4
c5:
	cZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if cZ != 0 {
		goto dr
	}
ds:
	qF = Fn21658(m, u, cZ)
	a = m.M
	qG = m.ExcPending
	if qG != 0 {
		goto a
	}
	c1 = qF
dt:
	if c1 != 0 {
		B = c1
		goto f
	}
	goto c6
du:
	c0 = Fn22180(m, cZ, gA)
	a = m.M
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	if c0 == 0 {
		goto z
	}
	qI = Fn21658(m, u, c0)
	a = m.M
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	qK = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[qK].(func(*base.Module, int32))(m, c0)
	a = m.M
	qL = m.ExcPending
	if qL != 0 {
		goto a
	}
	c1 = qI
	goto dt
dr:
	gA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if gA != 0 {
		goto du
	}
	goto ds
c7:
	Bb = int64(*(*int32)(unsafe.Add(a, uint32(j)+16)))
	a2 = Bb
	goto c8
c9:
	c2 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	qM = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if qM != 45 {
		goto aK
	}
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+1)))
	if qN != 0 {
		goto aK
	}
	qO = Fn21652(m, u, -1, 14646, 14647, 0, qn)
	a = m.M
	qP = m.ExcPending
	if qP != 0 {
		goto a
	}
	c3 = qO
dv:
	if c3 != 0 {
		B = c3
		goto f
	}
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(j)+40)))
	if qS&2 == 0 {
		goto de
	}
	qT = Fn21659(m, u, 0)
	a = m.M
	qU = m.ExcPending
	if qU != 0 {
		goto a
	}
	aG = qT
	goto N
aK:
	qQ = Fn21644(m, u, c2)
	a = m.M
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	c3 = qQ
	goto dv
da:
	qV = *(*int32)(unsafe.Add(a, uint32(j)+20))
	gB = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if gB != 0 {
		goto dw
	}
	gC = -1
dx:
	qW = Fn21643(m, u, qV, gC)
	a = m.M
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	aG = qW
	goto N
dw:
	gC = gB
	goto dx
db:
	if a2 == 0 {
		goto dy
	}
	oC = a2
dz:
	gD = 0
	qY = *(*int32)(unsafe.Add(a, uint32(j)+48))
	qZ = Fn21652(m, u, oC, qj, gD, gD, qY)
	a = m.M
	q0 = m.ExcPending
	if q0 != 0 {
		goto a
	}
	aG = qZ
	goto N
dy:
	oC = -1
	goto dz
dc:
	gE = -1
	goto dd
df:
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+40)))
	if q5&81 == 0 {
		Z = c4
		goto O
	}
	goto dg
dh:
	gG = *(*int32)(unsafe.Add(a, uint32(aF)+36))
	if gG != 0 {
		aF = gG
		goto c1
	}
	goto di
dj:
	gH = *(*int32)(unsafe.Add(a, uint32(j)))
	if gH != 0 {
		j = gH
		goto cY
	}
	goto dk
cX:
	q9 = *(*int32)(unsafe.Add(a, uint32(l0)+1952))
	ra = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[ra].(func(*base.Module, int32))(m, q9)
	a = m.M
	rb = m.ExcPending
	if rb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1952)) = 0
	e = c5
	f = b
	goto c
cQ:
	gJ = 12
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if gK != 0 {
		goto dA
	}
dB:
	c7 = 0
dC:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+1948))
	rg = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = rg | 2
	if c7 != 0 {
		goto dD
	}
	ri = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if ri == 4 {
		goto dE
	}
	gO = 0
dF:
	gP = gO
dG:
	rj = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	rk = Fn21656(m, bg, rj)
	a = m.M
	rl = m.ExcPending
	if rl != 0 {
		goto a
	}
	rm = *(*int32)(unsafe.Add(a, uint32(l0)+1948))
	gQ = Fn21666(m, l0, rm, gP, 0, 1)
	a = m.M
	rn = m.ExcPending
	if rn != 0 {
		goto a
	}
	if gQ != 0 {
		e = gQ
		f = b
		goto c
	}
	ro = *(*int32)(unsafe.Add(a, uint32(l0)+1948))
	rp = Fn21656(m, ro, 0)
	a = m.M
	rq = m.ExcPending
	if rq != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+1948))
	rr = m.G0
	ah = rr - 16
	m.G0 = ah
	gR = Fn21897(m, ah+12, l0, 23805104, 4)
	a = m.M
	rs = m.ExcPending
	if rs != 0 {
		goto a
	}
	if gR != 0 {
		bi = gR
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(s)+100)) = 0
	*(*int64)(unsafe.Add(a, uint32(s)+92)) = 0
	gS = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(gS)+8))
	*(*int32)(unsafe.Add(a, uint32(c9)+16)) = s
	rt = *(*int32)(unsafe.Add(a, uint32(s)+12))
	gT = rt << 1 & 4
	ru = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if uint32(gT) < uint32(ru) {
		goto dH
	}
	gW = s
dI:
	*(*int32)(unsafe.Add(a, uint32(s)+360)) = 1
	*(*int64)(unsafe.Add(a, uint32(s)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+72)) = gT
	Bd = Fn21669(m, gW)
	a = m.M
	rB = m.ExcPending
	if rB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c9)+24)) = Bd
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	rD = rC & 223
	*(*uint8)(unsafe.Add(a, uint32(l0)+279)) = uint8(rD)
	gX = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if gX != 0 {
		goto dJ
	}
dK:
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = ai
	da = 0
	rK = *(*int32)(unsafe.Add(a, uint32(ai)))
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+20))
	Be = m.T0[rL].(func(*base.Module, int32, int32) int64)(m, l0, ai)
	a = m.M
	rM = m.ExcPending
	if rM != 0 {
		goto a
	}
	if Be == 0 {
		bh = da
		goto P
	}
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1029)))
	if rN&64 == 0 {
		goto dL
	}
dM:
	gZ = Fn21900(m, l0)
	a = m.M
	rP = m.ExcPending
	if rP != 0 {
		goto a
	}
	if gZ == 0 {
		bh = da
		goto P
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+12))
	m.T0[rR].(func(*base.Module, int32, int32))(m, l0, ai)
	a = m.M
	rS = m.ExcPending
	if rS != 0 {
		goto a
	}
	rT = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[rT].(func(*base.Module, int32))(m, ai)
	a = m.M
	rU = m.ExcPending
	if rU != 0 {
		goto a
	}
	bh = gZ
P:
	bi = bh
aL:
	m.G0 = ah + 16
	if bi == 0 {
		g0 = a3
		goto cR
	}
	e = bi
	f = b
	goto c
dA:
	bf = gK
dN:
	rd = *(*int32)(unsafe.Add(a, uint32(bf)))
	re = Fn21954(m, rd, 8816243, gJ)
	a = m.M
	if re != 0 {
		goto dO
	}
dP:
	gM = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if gM != 0 {
		bf = gM
		goto dN
	}
	goto dB
dO:
	gL = *(*int32)(unsafe.Add(a, uint32(bf)))
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(gL+gJ))))
	if rf&254 == 58 {
		c7 = gL
		goto dC
	}
	goto dP
dD:
	gN = c7 + 12
dQ:
	c8 = gN + 1
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	if rh == 32 {
		gN = c8
		goto dQ
	}
	gP = c8
	goto dG
dE:
	gO = 8997500
	goto dF
dH:
	gU = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if gU != 0 {
		goto dR
	}
	gV = gS
dS:
	*(*int32)(unsafe.Add(a, uint32(s)+360)) = 1
	Fn21898(m, l0, gV)
	a = m.M
	rz = m.ExcPending
	if rz != 0 {
		goto a
	}
	bi = 65
	goto aL
dT:
	rA = *(*int32)(unsafe.Add(a, uint32(c9)+16))
	gW = rA
	goto dI
dR:
	rv = *(*int32)(unsafe.Add(a, uint32(s)+32))
	rw = m.T0[gU].(func(*base.Module, int32, int64, int32) int32)(m, rv, 0, 0)
	a = m.M
	rx = m.ExcPending
	if rx != 0 {
		goto a
	}
	if rw == 0 {
		goto dT
	}
	ry = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	gV = ry
	goto dS
dJ:
	aH = gX
dU:
	rE = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = rE
	rF = *(*int32)(unsafe.Add(a, uint32(aH)))
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+12))
	m.T0[rG].(func(*base.Module, int32, int32))(m, l0, aH)
	a = m.M
	rH = m.ExcPending
	if rH != 0 {
		goto a
	}
	rI = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[rI].(func(*base.Module, int32))(m, aH)
	a = m.M
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	gY = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if gY != 0 {
		aH = gY
		goto dU
	}
	goto dK
dL:
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2077)))
	if rO&32 == 0 {
		bh = da
		goto P
	}
	goto dM
cK:
	db = -1
	if 0 <= W {
		goto dV
	}
	g3 = 0
dW:
	bj = g3
dX:
	switch bj + 1 {
	case 0:
		x = 27
		t = b
		goto e
	case 1:
		goto u
	default:
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	r0 = m.G0
	aI = r0 - 16
	m.G0 = aI
	r1 = *(*int32)(unsafe.Add(a, _consts[52]))
	y = m.T0[r1].(func(*base.Module, int32, int32) int32)(m, 1, 28)
	a = m.M
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	if y != 0 {
		goto dY
	}
	sh = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[sh].(func(*base.Module, int32))(m, 0)
	a = m.M
	si = m.ExcPending
	if si != 0 {
		goto a
	}
	g7 = 27
	if l0 == 0 {
		aj = g7
		goto q
	}
	O = g7
aM:
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if sj&8 == 0 {
		aj = O
		goto q
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if g8 != 0 {
		goto dZ
	}
	sm = *(*int32)(unsafe.Add(a, _consts[54]))
	if sm <= 0 {
		aj = O
		goto q
	}
d0:
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(aI))) = bj
	Fn21523(m, l0, 8960375, aI)
	a = m.M
	sn = m.ExcPending
	if sn != 0 {
		goto a
	}
	aj = O
q:
	m.G0 = aI + 16
	ak = aj
	goto v
dV:
	if 4294967295 < uint64(W) {
		goto d1
	}
	g1 = base.I32_wrap_i64(W)
	if uint32(g1) < uint32(db) {
		goto d2
	}
	g2 = db
d3:
	g3 = g2
	goto dW
d1:
	bj = db
	goto dX
d2:
	g2 = g1
	goto d3
dY:
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = bj
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = rZ
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(y))) = 23807832
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = y
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	r4 = r3 & 223
	*(*uint8)(unsafe.Add(a, uint32(l0)+279)) = uint8(r4)
	g4 = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if g4 != 0 {
		goto d4
	}
d5:
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = y
	sb = *(*int32)(unsafe.Add(a, uint32(y)))
	sc = *(*int32)(unsafe.Add(a, uint32(sb)+20))
	Bg = m.T0[sc].(func(*base.Module, int32, int32) int64)(m, l0, y)
	a = m.M
	sd = m.ExcPending
	if sd != 0 {
		goto a
	}
	if Bg == 0 {
		goto aN
	}
	se = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1029)))
	if se&64 == 0 {
		goto d6
	}
d7:
	g6 = Fn21900(m, l0)
	a = m.M
	sg = m.ExcPending
	if sg != 0 {
		goto a
	}
	if g6 != 0 {
		O = g6
		goto aM
	}
aN:
	O = 0
	goto aM
d4:
	aJ = g4
d8:
	r5 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = r5
	r6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)+12))
	m.T0[r7].(func(*base.Module, int32, int32))(m, l0, aJ)
	a = m.M
	r8 = m.ExcPending
	if r8 != 0 {
		goto a
	}
	r9 = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[r9].(func(*base.Module, int32))(m, aJ)
	a = m.M
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if g5 != 0 {
		aJ = g5
		goto d8
	}
	goto d5
d6:
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2077)))
	if sf&32 == 0 {
		goto aN
	}
	goto d7
dZ:
	sk = *(*int32)(unsafe.Add(a, uint32(g8)+4))
	if sk <= 0 {
		aj = O
		goto q
	}
	sl = *(*int32)(unsafe.Add(a, _consts[54]))
	if 0 < sl {
		goto d0
	}
	aj = O
	goto q
cL:
	bk = ha
d9:
	so = *(*int32)(unsafe.Add(a, uint32(bk)))
	sp = Fn21954(m, so, 8764088, g9)
	a = m.M
	if sp != 0 {
		goto ea
	}
eb:
	hc = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if hc != 0 {
		bk = hc
		goto d9
	}
	goto cM
ea:
	hb = *(*int32)(unsafe.Add(a, uint32(bk)))
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(hb+g9))))
	if sq&254 == 58 {
		bl = hb
		goto cN
	}
	goto eb
cO:
	hd = 18
	bm = 7
	P = 0
	sr = m.G0
	n = sr - 32
	m.G0 = n
	ss = Fn21954(m, bl, 9159072, hd)
	a = m.M
	if ss == P {
		Q = P
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = bl + hd
	st = Fn22198(m, n+28, n+20, 9352412)
	a = m.M
	if st != 0 {
		Q = P
		goto j
	}
	Fn22199(m, n+20)
	a = m.M
	he = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if uint32(he) < uint32(bm) {
		Q = P
		goto j
	}
	hf = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = hf
	dc = hf
	bn = he
ec:
	su = Fn21954(m, dc, 8930517, bm)
	a = m.M
	if su == 0 {
		goto Q
	}
	sv = *(*int32)(unsafe.Add(a, uint32(n)+28))
	oD = int64(*(*uint8)(unsafe.Add(a, uint32(sv+bm))))
	if 44 < uint64(oD) {
		goto Q
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(17596481021441))>>(uint(oD)%64)))&1 == 0 {
		goto Q
	}
	Q = 1
j:
	m.G0 = n + 32
	if Q != 0 {
		goto ed
	}
	oE = W
ee:
	oF = oE
	goto cP
ef:
	Q = P
	goto j
Q:
	sw = Fn22184(m, n+28, n+12, bn, 44)
	a = m.M
	if sw != 0 {
		Q = P
		goto j
	}
	sx = Fn22188(m, n+28, 44)
	a = m.M
	if sx != 0 {
		Q = P
		goto j
	}
eg:
	hg = n + 28
	Fn22194(m, hg)
	a = m.M
	sy = Fn22188(m, hg, 44)
	a = m.M
	if sy == 0 {
		goto eg
	}
	hh = *(*int32)(unsafe.Add(a, uint32(n)+28))
	hi = hh - dc
	if uint32(bn) < uint32(hi) {
		Q = P
		goto j
	}
	hj = bn - hi
	if uint32(bm) <= uint32(hj) {
		dc = hh
		bn = hj
		goto ec
	}
	goto ef
ed:
	oE = -1
	goto ee
b0:
	fo = *(*int64)(unsafe.Add(a, uint32(l0)+1880))
	if fo == 0 {
		goto w
	}
	if fo < 0 {
		goto eh
	}
	sD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if sD&2 != 0 {
		goto w
	}
	hk = 26
	hl = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if hl == 0 {
		bo = hk
		goto aO
	}
	aK = hl
ei:
	sE = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	if sE != 4 {
		goto ej
	}
	sF = *(*int32)(unsafe.Add(a, uint32(aK)))
	sG = *(*int32)(unsafe.Add(a, uint32(sF)+24))
	sH = m.T0[sG].(func(*base.Module, int32, int32, int64) int32)(m, l0, aK, fo)
	a = m.M
	sI = m.ExcPending
	if sI != 0 {
		goto a
	}
	bo = sH
aO:
	if bo == 0 {
		goto w
	}
	Bh = *(*int64)(unsafe.Add(a, uint32(l0)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Bh
	Fn21514(m, l0, 8886932, b+368)
	a = m.M
	sJ = m.ExcPending
	if sJ != 0 {
		goto a
	}
	e = bo
	f = b
	goto c
eh:
	*(*int64)(unsafe.Add(a, uint32(l0)+1880)) = 0
	goto w
ej:
	hm = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if hm != 0 {
		aK = hm
		goto ei
	}
	bo = hk
	goto aO
aB:
	ht = 13
	hu = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if hu != 0 {
		goto ek
	}
el:
	hx = 0
em:
	if hx != 0 {
		goto o
	}
	cv = Fn21904(m, l0)
	a = m.M
	sW = m.ExcPending
	if sW != 0 {
		goto a
	}
	sX = *(*int32)(unsafe.Add(a, uint32(l0)+2056))
	sY = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[sY].(func(*base.Module, int32))(m, sX)
	a = m.M
	sZ = m.ExcPending
	if sZ != 0 {
		goto a
	}
	Bi = *(*int64)(unsafe.Add(a, uint32(l0)+480))
	if Bi < 0 {
		goto en
	}
	oG = *(*int64)(unsafe.Add(a, uint32(l0)+1880))
	if oG != 0 {
		goto eo
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(l0)+1876))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = s6
	s7 = Fn21687(m, 9351525, b+320)
	a = m.M
	s8 = m.ExcPending
	if s8 != 0 {
		goto a
	}
	br = s7
aP:
	*(*int32)(unsafe.Add(a, uint32(l0)+2056)) = br
	if br != 0 {
		goto o
	}
	x = 27
	t = b
	goto e
b1:
	hn = 5
	ho = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if ho != 0 {
		goto ep
	}
eq:
	hr = 0
er:
	if hr == 0 {
		goto es
	}
	switch A&255 - 1 {
	case 0, 3:
		goto aB
	default:
		goto o
	}
ep:
	bp = ho
et:
	sL = *(*int32)(unsafe.Add(a, uint32(bp)))
	sM = Fn21954(m, sL, 8847694, hn)
	a = m.M
	if sM != 0 {
		goto eu
	}
ev:
	hq = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if hq != 0 {
		bp = hq
		goto et
	}
	goto eq
eu:
	hp = *(*int32)(unsafe.Add(a, uint32(bp)))
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(hp+hn))))
	if sN&254 == 58 {
		hr = hp
		goto er
	}
	goto ev
es:
	sO = *(*int32)(unsafe.Add(a, uint32(l0)+2056))
	sP = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[sP].(func(*base.Module, int32))(m, sO)
	a = m.M
	sQ = m.ExcPending
	if sQ != 0 {
		goto a
	}
	sR = *(*int32)(unsafe.Add(a, uint32(l0)+1876))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = sR
	hs = Fn21687(m, 9351209, b+288)
	a = m.M
	sS = m.ExcPending
	if sS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2056)) = hs
	if hs != 0 {
		goto o
	}
	x = 27
	t = b
	goto e
ek:
	bq = hu
ew:
	sT = *(*int32)(unsafe.Add(a, uint32(bq)))
	sU = Fn21954(m, sT, 8847686, ht)
	a = m.M
	if sU != 0 {
		goto ex
	}
ey:
	hw = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if hw != 0 {
		bq = hw
		goto ew
	}
	goto el
ex:
	hv = *(*int32)(unsafe.Add(a, uint32(bq)))
	sV = int32(*(*uint8)(unsafe.Add(a, uint32(hv+ht))))
	if sV&254 == 58 {
		hx = hv
		goto em
	}
	goto ey
en:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cv - 1
	s0 = Fn21687(m, 9351591, b+304)
	a = m.M
	s1 = m.ExcPending
	if s1 != 0 {
		goto a
	}
	br = s0
	goto aP
eo:
	s2 = *(*int32)(unsafe.Add(a, uint32(l0)+1876))
	s3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if s3&2 != 0 {
		goto ez
	}
	fp = cv + oG
eA:
	*(*int64)(unsafe.Add(a, uint32(b+352))) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fp - 1
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = s2
	s4 = Fn21687(m, 9351556, b+336)
	a = m.M
	s5 = m.ExcPending
	if s5 != 0 {
		goto a
	}
	br = s4
	goto aP
ez:
	Bj = *(*int64)(unsafe.Add(a, uint32(l0)+1888))
	fp = Bj
	goto eA
y:
	o = 10
	goto x
eB:
	hB = 10
	if uint32(hB) < uint32(hA) {
		o = hB
		goto x
	}
	goto y
b2:
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(hz)+456)))
	if hA == 10 {
		goto y
	}
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2068)))
	if tc&8 != 0 {
		goto eB
	}
	o = 11
	goto x
b3:
	hC = 0
	goto b4
co:
	AJ = Fn22169(m, b+428, 9352412, 2)
	a = m.M
	AK = m.ExcPending
	if AK != 0 {
		goto a
	}
	h = AJ
	goto d
cn:
	z4 = *(*int32)(unsafe.Add(a, uint32(b+428)+4))
	nT = 9297845
	nU = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if nU == 0 {
		cm = nT
		goto R
	}
	aY = nU
eC:
	cj = *(*int32)(unsafe.Add(a, uint32(aY)))
	eX = 8655220
	nV = 10
	if cj == 0 {
		goto eD
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if eY == 0 {
		goto eE
	}
	eZ = cj + 1
	e0 = eX
	e1 = nV
	nW = eY
eF:
	z5 = int32(*(*uint8)(unsafe.Add(a, uint32(nW)+uint32(_consts[51]))))
	z6 = int32(*(*uint8)(unsafe.Add(a, uint32(e0))))
	z7 = int32(*(*uint8)(unsafe.Add(a, uint32(z6)+uint32(_consts[51]))))
	if z5 != z7 {
		goto eG
	}
	nX = 1
	e2 = e0 + nX
	e3 = e1 - nX
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(eZ))))
	if ck == 0 {
		e4 = e2
		e5 = ck
		e6 = e3
		goto aQ
	}
	nY = 1
	if e1 != nY {
		eZ = eZ + nY
		e0 = e2
		e1 = e3
		nW = ck
		goto eF
	}
	e4 = e2
	e5 = ck
	e6 = e3
aQ:
	if e6 == 0 {
		goto eH
	}
	z8 = int32(*(*uint8)(unsafe.Add(a, uint32(e5)+uint32(_consts[51]))))
	z9 = int32(*(*uint8)(unsafe.Add(a, uint32(e4))))
	Aa = int32(*(*uint8)(unsafe.Add(a, uint32(z9)+uint32(_consts[51]))))
	cl = base.B2i32(z8 == Aa)
S:
	if cl == 0 {
		goto T
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	Ab = int32(*(*uint8)(unsafe.Add(a, uint32(nZ)+10)))
	if Ab&254 != 58 {
		goto T
	}
	Ac = m.G0
	E = Ac - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = nZ
	n0 = 1
	Ad = Fn22198(m, E+12, E+4, 9159633)
	a = m.M
	if Ad != 0 {
		e7 = n0
		goto aR
	}
	Ae = Fn22188(m, E+12, 58)
	a = m.M
	if Ae != 0 {
		goto eI
	}
eJ:
	n1 = E + 4
	Ag = Fn22198(m, E+12, n1, 9352412)
	a = m.M
	Fn22199(m, n1)
	a = m.M
	Ah = *(*int32)(unsafe.Add(a, uint32(E)+8))
	e7 = base.B2i32(Ah == 0)
aR:
	m.G0 = E + 16
	if e7 != 0 {
		goto T
	}
	Ai = *(*int32)(unsafe.Add(a, uint32(aY)))
	n2 = Fn21599(m, Ai, b+448)
	a = m.M
	Aj = m.ExcPending
	if Aj != 0 {
		goto a
	}
	if n2 != 0 {
		x = n2
		t = b
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 9297845
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+448))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = n3
	n4 = Fn22171(m, b+428, 8559703, b+272)
	a = m.M
	Ak = m.ExcPending
	if Ak != 0 {
		goto a
	}
	Al = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[Al].(func(*base.Module, int32))(m, n3)
	a = m.M
	Am = m.ExcPending
	if Am != 0 {
		goto a
	}
	if n4 == 0 {
		cm = 9299655
		goto R
	}
	e = n4
	f = b
	goto c
cm:
	y6 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+277)))
	if y6 < 0 {
		goto eK
	}
eL:
	H = Fn21904(m, l0)
	a = m.M
	zd = m.ExcPending
	if zd != 0 {
		goto a
	}
	if base.B2i32(uint32((A-1)&255) < 4) == 0 {
		goto eM
	}
	if H < 0 {
		goto U
	}
	zi = int32(*(*int16)(unsafe.Add(a, uint32(l0)+277)))
	if zi < 0 {
		goto U
	}
	zj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if zj&2 == 0 {
		goto eN
	}
eO:
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	nr = Fn22171(m, b+428, 9351626, b+192)
	a = m.M
	zn = m.ExcPending
	if zn != 0 {
		goto a
	}
	if nr != 0 {
		e = nr
		f = b
		goto c
	}
U:
	if gq&6 != 2 {
		goto aS
	}
	ns = *(*int32)(unsafe.Add(a, uint32(l0)+1948))
	if ns == 0 {
		goto aS
	}
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+40))
	if nt == 0 {
		goto V
	}
	eU = nt
eP:
	zo = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = zo
	nu = Fn22171(m, b+428, 9351435, b+176)
	a = m.M
	zp = m.ExcPending
	if zp != 0 {
		goto a
	}
	if nu != 0 {
		e = nu
		f = b
		goto c
	}
	nv = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	if nv != 0 {
		eU = nv
		goto eP
	}
aS:
	if A&255 != 1 {
		goto V
	}
	nw = 12
	nx = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if nx != 0 {
		goto eQ
	}
eR:
	nA = 0
eS:
	if nA != 0 {
		goto V
	}
	nB = Fn22169(m, b+428, 9351678, 49)
	a = m.M
	zt = m.ExcPending
	if zt != 0 {
		goto a
	}
	if nB != 0 {
		e = nB
		f = b
		goto c
	}
V:
	zu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+198)))
	if zu != 0 {
		goto A
	}
	nC = 6
	nD = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if nD != 0 {
		goto eT
	}
eU:
	cg = 0
eV:
	if cg != 0 {
		goto eW
	}
	if o != 11 {
		goto A
	}
	zy = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	if zy&256 != 0 {
		goto A
	}
	oI = -1
	nG = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if nG == 0 {
		fq = oI
		goto aT
	}
	aX = nG
eX:
	zz = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	if zz != 4 {
		goto eY
	}
	zA = *(*int32)(unsafe.Add(a, uint32(aX)))
	zB = *(*int32)(unsafe.Add(a, uint32(zA)+20))
	Bq = m.T0[zB].(func(*base.Module, int32, int32) int64)(m, l0, aX)
	a = m.M
	zC = m.ExcPending
	if zC != 0 {
		goto a
	}
	fq = Bq
aT:
	if uint64(fq) < 1048577 {
		goto A
	}
	nI = Fn22169(m, b+428, 9351482, 22)
	a = m.M
	zD = m.ExcPending
	if zD != 0 {
		goto a
	}
	if nI != 0 {
		e = nI
		f = b
		goto c
	}
	if 0 <= H {
		goto eZ
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+1088)) = 0
	zG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	zH = zG & -3
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(zH)
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = 0
	nQ = Fn21897(m, b+448, l0, 23804708, 2)
	a = m.M
	zY = m.ExcPending
	if zY != 0 {
		goto a
	}
	if nQ != 0 {
		eW = nQ
		goto aV
	}
	zZ = *(*int32)(unsafe.Add(a, uint32(b)+448))
	nR = Fn21901(m, l0, zZ)
	a = m.M
	z0 = m.ExcPending
	if z0 != 0 {
		goto a
	}
	if nR != 0 {
		eW = nR
		goto aV
	}
	z1 = *(*int32)(unsafe.Add(a, uint32(b)+448))
	z2 = *(*int32)(unsafe.Add(a, uint32(z1)+8))
	*(*int32)(unsafe.Add(a, uint32(z2)+32)) = 2
	h = 0
	goto d
cl:
	eF = b + 428
	lZ = 0
	x7 = m.G0
	c = x7 - 32
	m.G0 = c
	x8 = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = x8
	l2 = 1
	x9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ya = *(*int32)(unsafe.Add(a, uint32(x9)+440))
	if ya&2 == lZ {
		eG = l2
		goto aW
	}
	yb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1029)))
	if yb&16 == 0 {
		eG = l2
		goto aW
	}
	yc = *(*int32)(unsafe.Add(a, uint32(l0)+712))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = yc
	eG = 2
aW:
	eH = lZ
e0:
	l3 = *(*int32)(unsafe.Add(a, uint32(c+24+eH<<2)))
	if l3 != 0 {
		goto e1
	}
e2:
	nj = eH + 1
	if nj != eG {
		eH = nj
		goto e0
	}
	eT = 0
aX:
	m.G0 = c + 32
	h = eT
	goto d
ck:
	lP = 0
	xO = m.G0
	l = xO - 160
	m.G0 = l
	xP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1023)))
	if xP == lP {
		aT = lP
		goto B
	}
	Bo = *(*int64)(unsafe.Add(a, uint32(l0)+512))
	xQ = m.G0
	lQ = 16
	b5 = xQ - lQ
	m.G0 = b5
	*(*int64)(unsafe.Add(a, uint32(b5)+8)) = Bo
	xR = Fn27850(m, b5+8, l+112)
	a = m.M
	m.G0 = b5 + lQ
	if xR != 0 {
		goto e3
	}
	eD = 43
e4:
	if eD != 0 {
		goto e5
	}
	xT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1023)))
	eE = (xT - 1) & 255
	if 2 < uint32(eE) {
		aT = 43
		goto B
	}
	lR = *(*int32)(unsafe.Add(a, uint32(eE<<2)+uint32(_consts[55])))
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+uint32(_consts[56]))))
	lT = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if lT != 0 {
		goto e6
	}
e7:
	lW = 0
e8:
	if lW != 0 {
		aT = 0
		goto B
	}
	xX = *(*int32)(unsafe.Add(a, uint32(l)+132))
	*(*int32)(unsafe.Add(a, uint32(l+16))) = xX + 1900
	xY = *(*int32)(unsafe.Add(a, uint32(l)+120))
	*(*int32)(unsafe.Add(a, uint32(l+20))) = xY
	Bp = *(*int64)(unsafe.Add(a, uint32(l)+112))
	*(*int64)(unsafe.Add(a, uint32(l+24))) = base.I64_rotl(Bp, int64(32))
	*(*int32)(unsafe.Add(a, uint32(l))) = lR
	xZ = *(*int32)(unsafe.Add(a, uint32(l)+124))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = xZ
	x0 = *(*int32)(unsafe.Add(a, uint32(l)+128))
	x1 = *(*int32)(unsafe.Add(a, uint32(x0<<2)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = x1
	lX = *(*int32)(unsafe.Add(a, uint32(l)+136))
	if lX != 0 {
		goto e9
	}
	lY = 6
fa:
	x2 = *(*int32)(unsafe.Add(a, uint32(lY<<2)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = x2
	x3 = Fn21683(m, l+32, 80, 9351818, l)
	a = m.M
	x4 = m.ExcPending
	if x4 != 0 {
		goto a
	}
	x5 = Fn22170(m, b+428, l+32)
	a = m.M
	x6 = m.ExcPending
	if x6 != 0 {
		goto a
	}
	aT = x5
B:
	m.G0 = l + 160
	h = aT
	goto d
cj:
	aN = 0
	kc = 26
	kd = *(*int32)(unsafe.Add(a, uint32(d)))
	wo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+62)))
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(wo)+uint32(_consts[47]))))
	kf = ke & kc
	kg = *(*int32)(unsafe.Add(a, uint32(kd+kf<<2)))
	if kg == aN {
		goto fb
	}
	wp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	wq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dS = kf
	kh = kg
	ki = aN
fc:
	wr = int32(*(*uint8)(unsafe.Add(a, uint32(dS+wp))))
	if wr == kc {
		dV = kh
		goto aY
	}
	dT = 0
	dU = (dS + 1) & ke
	kj = *(*int32)(unsafe.Add(a, uint32(kd+dU<<2)))
	if kj == dT {
		dV = dT
		goto aY
	}
	ws = int32(*(*uint8)(unsafe.Add(a, uint32(dU+wq))))
	kk = ki + 1
	if uint32(kk&255) <= uint32(ws) {
		dS = dU
		kh = kj
		ki = kk
		goto fc
	}
	dV = dT
aY:
	kl = dV
fd:
	if kl == 0 {
		am = aN
		goto W
	}
	km = 6
	kn = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if kn != 0 {
		goto fe
	}
ff:
	kq = 0
fg:
	if kq != 0 {
		am = aN
		goto W
	}
	ww = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1031)))
	if ww&64 != 0 {
		goto fh
	}
	wx = *(*int32)(unsafe.Add(a, uint32(l0)+1536))
	wy = *(*int32)(unsafe.Add(a, uint32(l0)+1540))
	wz = Fn21756(m, wx, wy)
	a = m.M
	kr = wz
fi:
	if kr == 0 {
		am = aN
		goto W
	}
	ks = 26
	kt = 0
	ku = *(*int32)(unsafe.Add(a, uint32(d)))
	wA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+62)))
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(wA)+uint32(_consts[47]))))
	kw = kv & ks
	kx = *(*int32)(unsafe.Add(a, uint32(ku+kw<<2)))
	if kx == kt {
		goto fj
	}
	wB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	wC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dW = kw
	ky = kx
	kz = kt
fk:
	wD = int32(*(*uint8)(unsafe.Add(a, uint32(dW+wB))))
	if wD == ks {
		dZ = ky
		goto aZ
	}
	dX = 0
	dY = (dW + 1) & kv
	kA = *(*int32)(unsafe.Add(a, uint32(ku+dY<<2)))
	if kA == dX {
		dZ = dX
		goto aZ
	}
	wE = int32(*(*uint8)(unsafe.Add(a, uint32(dY+wC))))
	kB = kz + 1
	if uint32(kB&255) <= uint32(wE) {
		dW = dY
		ky = kA
		kz = kB
		goto fk
	}
	dZ = dX
aZ:
	kC = dZ
fl:
	am = kC
W:
	kD = *(*int32)(unsafe.Add(a, uint32(l0)+1040))
	if kD|am == 0 {
		goto b
	}
	if kD == 0 {
		goto fm
	}
	C = 0
	wF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2077)))
	if wF&16 == C {
		av = C
		eC = C
		ae = C
		goto a0
	}
	kE = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if kE == 0 {
		goto fn
	}
	i = kE
fo:
	Fn21498(m, l0, 2)
	a = m.M
	wI = m.ExcPending
	if wI != 0 {
		goto a
	}
	kF = b + 444
	g = b + 448
	aO = 0
	wJ = m.G0
	d1 = 16
	bK = wJ - d1
	m.G0 = bK
	bL = 1
	wK = m.G0
	d2 = wK - d1
	m.G0 = d2
	wL = Fn22176(m, bL, i, d2+12)
	a = m.M
	m.G0 = d2 + d1
	kG = base.B2i32(aO < wL)
	aP = 0
	if i == aP {
		d5 = aP
		goto a1
	}
	wM = Fn21429(m, i)
	a = m.M
	if wM != 0 {
		d5 = aP
		goto a1
	}
	bM = Fn28022(m, i)
	a = m.M
	kH = Fn21480(m, i, 46, bM)
	a = m.M
	if kH == 0 {
		bN = bM
		bO = aP
		goto a2
	}
	kI = Fn21480(m, i, 46, kH-i)
	a = m.M
	if kI == 0 {
		bN = bM
		bO = aP
		goto a2
	}
	kJ = kI + 1
	bN = i + bM - kJ
	bO = kJ
a2:
	if bN == 0 {
		goto fp
	}
	if bO != 0 {
		goto fq
	}
	d3 = i
fr:
	d4 = d3
	kK = 5381
fs:
	wN = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	wO = int32(*(*int8)(unsafe.Add(a, uint32(wN)+uint32(_consts[51]))))
	kL = wO ^ kK*33
	kM = d4 + 1
	if uint32(kM) < uint32(d3+bN) {
		d4 = kM
		kK = kL
		goto fs
	}
	wP = base.I32_rem_u_s(kL, int32(63))
	d5 = wP
a1:
	kN = d5
ft:
	kO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if kO != 0 {
		goto fu
	}
fv:
	wR = *(*int32)(unsafe.Add(a, uint32(l0)+1540))
	wS = *(*int32)(unsafe.Add(a, uint32(wR)))
	wT = *(*int32)(unsafe.Add(a, uint32(wS)+24))
	kP = wT
fw:
	if kP&1 != 0 {
		bP = bL
		goto X
	}
	wU = 8438768
	if i == 0 {
		goto fx
	}
	kQ = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if kQ != 0 {
		goto fy
	}
	kV = i
fz:
	wY = int32(*(*uint8)(unsafe.Add(a, uint32(kV))))
	d8 = base.B2i32(wY == 0)
a3:
	if d8 != 0 {
		bP = bL
		goto X
	}
	wZ = Fn28015(m, i, 9206823)
	a = m.M
	if wZ == 0 {
		bP = bL
		goto X
	}
	w0 = Fn28015(m, i, 9204177)
	a = m.M
	bP = base.B2i32(w0 == 0)
X:
	d9 = 0
	*(*uint8)(unsafe.Add(a, uint32(kF))) = uint8(d9)
	kW = *(*int32)(unsafe.Add(a, uint32(l0)+1912))
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+1040))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d9
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d9
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	if ea == 0 {
		ar = aO
		goto Y
	}
	kX = ea + kN<<4
	w1 = *(*int32)(unsafe.Add(a, uint32(kX)+12))
	if w1 == 0 {
		ar = aO
		goto Y
	}
	Fn21484(m, ea)
	a = m.M
	w2 = m.ExcPending
	if w2 != 0 {
		goto a
	}
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	if kY == 0 {
		goto a4
	}
	eb = kY
	S = aO
fA:
	ab = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+60)))
	k0 = 0
	if bP|base.B2i32(kZ&2 == k0) == k0 {
		J = S
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(ab)+44))
	if an == 0 {
		goto Z
	}
	k1 = 1
	if (base.B2i32(kZ&k1 == 0)|kG)&k1 != 0 {
		goto aa
	}
	T = Fn28022(m, an)
	a = m.M
	ec = Fn28022(m, i)
	a = m.M
	if uint32(ec) < uint32(T) {
		goto aa
	}
	ao = i + ec - T
	if an == 0 {
		goto a5
	}
	if ao == 0 {
		goto a5
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if T == 0 {
		goto fB
	}
	if bQ == 0 {
		goto fC
	}
	ed = an + 1
	ee = ao
	ef = T
	k2 = bQ
fD:
	w3 = int32(*(*uint8)(unsafe.Add(a, uint32(k2)+uint32(_consts[51]))))
	w4 = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	w5 = int32(*(*uint8)(unsafe.Add(a, uint32(w4)+uint32(_consts[51]))))
	if w3 != w5 {
		goto fE
	}
	k3 = 1
	eg = ee + k3
	eh = ef - k3
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	if bR == 0 {
		bS = eg
		bT = bR
		bU = eh
		goto ab
	}
	k4 = 1
	if ef != k4 {
		ed = ed + k4
		ee = eg
		ef = eh
		k2 = bR
		goto fD
	}
	bS = eg
	bT = bR
	bU = eh
ab:
	if bU == 0 {
		goto fF
	}
	w6 = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+uint32(_consts[51]))))
	w7 = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	w8 = int32(*(*uint8)(unsafe.Add(a, uint32(w7)+uint32(_consts[51]))))
	bV = base.B2i32(w6 == w8)
ac:
	if bV == 0 {
		goto aa
	}
	if T == ec {
		goto Z
	}
	w9 = int32(*(*uint8)(unsafe.Add(a, uint32(ao-1))))
	if w9 == 46 {
		goto Z
	}
aa:
	xa = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+60)))
	k6 = 1
	k7 = 0
	if (base.B2i32(xa&k6 == k7)|kG)&k6 == k7 {
		J = S
		goto k
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ab)+44))
	if i == 0 {
		goto a6
	}
	if bW == 0 {
		goto a6
	}
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if k8 != 0 {
		goto fG
	}
	ld = bW
fH:
	xe = int32(*(*uint8)(unsafe.Add(a, uint32(ld))))
	ek = base.B2i32(xe == 0)
a7:
	if ek == 0 {
		J = S
		goto k
	}
Z:
	bX = *(*int32)(unsafe.Add(a, uint32(ab)+40))
	if bX == 0 {
		goto ad
	}
	ap = Fn28022(m, bX)
	a = m.M
	if ap == 1 {
		goto ad
	}
	xf = int32(*(*uint8)(unsafe.Add(a, uint32(kW))))
	if xf != 47 {
		goto fI
	}
	aQ = kW
fJ:
	le = Fn28022(m, aQ)
	a = m.M
	if uint32(le) < uint32(ap) {
		J = S
		goto k
	}
	if ap == 0 {
		goto fK
	}
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if lf == 0 {
		goto fL
	}
	lg = 1
	el = bX + lg
	aq = aQ
	em = ap - lg
	aR = lf
fM:
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if aR != lh {
		bY = aq
		bZ = aR
		goto ae
	}
	if lh == 0 {
		bY = aq
		bZ = aR
		goto ae
	}
	if em == 0 {
		bY = aq
		bZ = aR
		goto ae
	}
	en = 1
	li = aq + en
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	if lj != 0 {
		el = el + en
		aq = li
		em = em - en
		aR = lj
		goto fM
	}
	bY = li
	bZ = 0
ae:
	lk = bY
	ll = bZ
fN:
	xg = int32(*(*uint8)(unsafe.Add(a, uint32(lk))))
	lm = ll - xg
fO:
	if lm != 0 {
		J = S
		goto k
	}
	if ap == le {
		goto ad
	}
	xh = int32(*(*uint8)(unsafe.Add(a, uint32(ap+aQ))))
	if xh != 47 {
		J = S
		goto k
	}
ad:
	v = ab + 16
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	ln = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ln == 0 {
		goto fP
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eo = b0 + 12
	if b0 != 0 {
		goto fQ
	}
	lo = g
fR:
	xi = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = xi
	if b0 != 0 {
		goto fS
	}
	xj = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(xj)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(g))) = v
a8:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ln + 1
	ac = S + 1
	if uint32(ac) < 150 {
		J = ac
		goto k
	}
	if l0 == 0 {
		ad = ac
		goto C
	}
	xk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if xk&8 == 0 {
		ad = ac
		goto C
	}
	lq = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if lq != 0 {
		goto fT
	}
fU:
	*(*int32)(unsafe.Add(a, uint32(bK))) = ac
	Fn21517(m, l0, 9288073, bK)
	a = m.M
	xm = m.ExcPending
	if xm != 0 {
		goto a
	}
	ad = ac
C:
	xn = *(*int32)(unsafe.Add(a, _consts[60]))
	aS = m.T0[xn].(func(*base.Module, int32) int32)(m, ad<<2)
	a = m.M
	xo = m.ExcPending
	if xo != 0 {
		goto a
	}
	if aS == 0 {
		goto fV
	}
	ls = *(*int32)(unsafe.Add(a, uint32(g)))
	if ls != 0 {
		goto fW
	}
fX:
	Fn27998(m, aS, ad, 4, 14628)
	a = m.M
	xq = m.ExcPending
	if xq != 0 {
		goto a
	}
	Fn21637(m, g)
	a = m.M
	xr = m.ExcPending
	if xr != 0 {
		goto a
	}
	er = aS
	lu = ad
fY:
	lv = *(*int32)(unsafe.Add(a, uint32(er)))
	w = lv + 16
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = lv
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	lw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if lw == 0 {
		goto fZ
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	es = b1 + 12
	if b1 != 0 {
		goto f0
	}
	lx = g
f1:
	xs = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = xs
	if b1 != 0 {
		goto f2
	}
	xt = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(xt)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(g))) = w
a9:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = lw + 1
	lz = lu - 1
	if lz != 0 {
		er = er + 4
		lu = lz
		goto fY
	}
	xu = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[xu].(func(*base.Module, int32))(m, aS)
	a = m.M
	xv = m.ExcPending
	if xv != 0 {
		goto a
	}
a4:
	xw = 1
	*(*uint8)(unsafe.Add(a, uint32(kF))) = uint8(xw)
	ar = aO
Y:
	m.G0 = bK + 16
	if ar != 0 {
		ez = ar
		eA = C
		eB = C
		goto ba
	}
	xy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+444)))
	if xy&1 == 0 {
		ez = ar
		eA = C
		eB = C
		goto ba
	}
	lA = *(*int32)(unsafe.Add(a, uint32(b+448)))
	if lA != 0 {
		goto f3
	}
	lL = C
	lM = 0
f4:
	as = 0
	at = lM
	au = lL
r:
	Fn21637(m, b+448)
	a = m.M
	xH = m.ExcPending
	if xH != 0 {
		goto a
	}
	ez = as
	eA = at
	eB = au
ba:
	Fn21500(m, l0, 2)
	a = m.M
	xI = m.ExcPending
	if xI != 0 {
		goto a
	}
	av = ez
	eC = eA
	ae = eB
a0:
	if eC != 0 {
		aw = av
		b4 = ae
		goto af
	}
	if am == 0 {
		aw = av
		b4 = ae
		goto af
	}
	if av != 0 {
		aw = av
		b4 = ae
		goto af
	}
	if ae != 0 {
		goto f5
	}
	lN = Fn22169(m, b+428, 9298457, 8)
	a = m.M
	xJ = m.ExcPending
	if xJ != 0 {
		goto a
	}
	if lN != 0 {
		h = lN
		goto d
	}
	lO = 9357320
f6:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = lO
	xK = Fn22171(m, b+428, 8559703, b+128)
	a = m.M
	xL = m.ExcPending
	if xL != 0 {
		goto a
	}
	aw = xK
	b4 = ae + 1
af:
	if b4 == 0 {
		h = aw
		goto d
	}
	if aw != 0 {
		h = aw
		goto d
	}
	xM = Fn22169(m, b+428, 9352412, 2)
	a = m.M
	xN = m.ExcPending
	if xN != 0 {
		goto a
	}
	h = xM
	goto d
ci:
	dK = 0
	if aa == dK {
		aL = dK
		goto D
	}
	j0 = 0
	j1 = *(*int32)(unsafe.Add(a, uint32(aa+j0)+192))
	if j1 == j0 {
		aL = dK
		goto D
	}
	dL = j1
f7:
	vY = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(vY)+4))
	dN = base.B2i32(dM&10 == 2)
	if dM&10 == 2 {
		aL = dN
		goto D
	}
	if dM&1 != 0 {
		aL = dN
		goto D
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	if j2 != 0 {
		dL = j2
		goto f7
	}
	aL = dN
D:
	if 19 < uint32(o) {
		goto ag
	}
	if aL != 0 {
		goto ag
	}
	vZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2065)))
	if vZ&2 == 0 {
		goto ag
	}
	j3 = 1
	v0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2068)))
	if v0&j3 != 0 {
		x = j3
		t = b
		goto e
	}
ag:
	v1 = *(*int32)(unsafe.Add(a, uint32(aa)+36))
	v2 = int32(*(*uint8)(unsafe.Add(a, uint32(v1)+11)))
	if v2&192 == 0 {
		goto b
	}
	v3 = m.G0
	k = v3 - 112
	m.G0 = k
	Bl = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = Bl
	Bm = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = Bm
	Bn = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = Bn
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = k + 48
	j4 = Fn21834(m, l0, k+96, 16)
	a = m.M
	v4 = m.ExcPending
	if v4 != 0 {
		goto a
	}
	if j4 != 0 {
		bI = j4
		goto ah
	}
	j5 = Fn22165(m, k+96, 16, k+92, k+88)
	a = m.M
	v5 = m.ExcPending
	if v5 != 0 {
		goto a
	}
	if j5 != 0 {
		bI = j5
		goto ah
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)+88))
	if 40 <= uint32(aM) {
		goto f8
	}
	dO = k + 48
	v9 = *(*int32)(unsafe.Add(a, uint32(k)+92))
	if uint32(aM) < 40 {
		goto f9
	}
	wb = 0
	*(*uint8)(unsafe.Add(a, uint32(dO))) = uint8(wb)
ga:
	wc = *(*int32)(unsafe.Add(a, uint32(k)+92))
	wd = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[wd].(func(*base.Module, int32))(m, wc)
	a = m.M
	we = m.ExcPending
	if we != 0 {
		goto a
	}
	bG = k + 16
	dP = 0
gb:
	dQ = *(*int32)(unsafe.Add(a, uint32(bG)))
	j6 = Fn28022(m, dQ)
	a = m.M
	j7 = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if j7 != 0 {
		goto gc
	}
gd:
	ka = 0
ge:
	if ka == 0 {
		goto gf
	}
	dR = 0
gg:
	if dR == 0 {
		goto gh
	}
gi:
	wl = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+198)) = uint8(wl)
	wm = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = wm | 1048576
	kb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	wn = *(*int32)(unsafe.Add(a, uint32(kb)+440))
	*(*int32)(unsafe.Add(a, uint32(kb)+440)) = wn | 8192
	bI = dR
ah:
	m.G0 = k + 112
	h = bI
	goto d
ch:
	vP = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+440)))
	if vP&16 == 0 {
		goto b
	}
	vQ = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if vQ == 0 {
		goto b
	}
	jU = 8
	jV = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if jV != 0 {
		goto gj
	}
gk:
	jY = 0
gl:
	if jY != 0 {
		goto b
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	vU = *(*int32)(unsafe.Add(a, uint32(jZ)+4))
	vV = int32(*(*uint16)(unsafe.Add(a, uint32(jZ)+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = vV
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = vU
	vW = Fn22171(m, b+428, 9351144, b+112)
	a = m.M
	vX = m.ExcPending
	if vX != 0 {
		goto a
	}
	h = vW
	goto d
cg:
	jH = 17
	jI = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if jI != 0 {
		goto gm
	}
gn:
	bC = 0
gp:
	if bC != 0 {
		goto gq
	}
	Bk = Fn21904(m, l0)
	a = m.M
	vH = m.ExcPending
	if vH != 0 {
		goto a
	}
	if Bk < 0 {
		goto gr
	}
	vJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	vK = vJ & 32767
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(vK)
	goto b
cf:
	ve = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+440)))
	if ve&2 == 0 {
		goto b
	}
	jw = 16
	jx = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if jx != 0 {
		goto gs
	}
gt:
	jA = 0
gu:
	if jA != 0 {
		goto b
	}
	vi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jB = 16
	vj = *(*int32)(unsafe.Add(a, uint32(vi)+180))
	if vj != 0 {
		goto gv
	}
gw:
	jC = 488
gx:
	jD = *(*int32)(unsafe.Add(a, uint32(jC+l0)))
	if jD != 0 {
		goto gy
	}
gz:
	jG = 0
gA:
	if jG != 0 {
		goto b
	}
	vo = Fn22170(m, b+428, 9351451)
	a = m.M
	vp = m.ExcPending
	if vp != 0 {
		goto a
	}
	h = vo
	goto d
ce:
	u7 = *(*int32)(unsafe.Add(a, uint32(hD)+4))
	if u7 == 0 {
		goto b
	}
	jr = 7
	js = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if js != 0 {
		goto gB
	}
gC:
	jv = 0
gD:
	if jv != 0 {
		goto b
	}
	vb = *(*int32)(unsafe.Add(a, uint32(hD)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = vb
	vc = Fn22171(m, b+428, 9351404, b+96)
	a = m.M
	vd = m.ExcPending
	if vd != 0 {
		goto a
	}
	h = vc
	goto d
cd:
	jc = 33
	jd = 0
	je = *(*int32)(unsafe.Add(a, uint32(d)))
	uX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+62)))
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(uX)+uint32(_consts[47]))))
	jg = jf & jc
	jh = *(*int32)(unsafe.Add(a, uint32(je+jg<<2)))
	if jh == jd {
		goto gE
	}
	uY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	uZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dC = jg
	ji = jh
	jj = jd
gF:
	u0 = int32(*(*uint8)(unsafe.Add(a, uint32(dC+uY))))
	if u0 == jc {
		dF = ji
		goto bb
	}
	dD = 0
	dE = (dC + 1) & jf
	jk = *(*int32)(unsafe.Add(a, uint32(je+dE<<2)))
	if jk == dD {
		dF = dD
		goto bb
	}
	u1 = int32(*(*uint8)(unsafe.Add(a, uint32(dE+uZ))))
	jl = jj + 1
	if uint32(jl&255) <= uint32(u1) {
		dC = dE
		ji = jk
		jj = jl
		goto gF
	}
	dF = dD
bb:
	dG = dF
gG:
	if dG == 0 {
		goto b
	}
	jm = 15
	jn = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if jn != 0 {
		goto gH
	}
gI:
	jq = 0
gJ:
	if jq != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dG
	u5 = Fn22171(m, b+428, 9351418, b+80)
	a = m.M
	u6 = m.ExcPending
	if u6 != 0 {
		goto a
	}
	h = u5
	goto d
cc:
	i7 = 2
	i8 = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if i8 != 0 {
		goto gK
	}
gL:
	jb = 0
gM:
	if jb != 0 {
		goto b
	}
	uT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1031)))
	if uT&32 == 0 {
		goto b
	}
	uU = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = uU | 524288
	uV = Fn22170(m, b+428, 9351440)
	a = m.M
	uW = m.ExcPending
	if uW != 0 {
		goto a
	}
	h = uV
	goto d
cb:
	i2 = 6
	i3 = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if i3 != 0 {
		goto gN
	}
gO:
	i6 = 0
gP:
	if i6 != 0 {
		goto b
	}
	uO = Fn22170(m, b+428, 9352361)
	a = m.M
	uP = m.ExcPending
	if uP != 0 {
		goto a
	}
	h = uO
	goto d
ca:
	iN = 43
	iO = 0
	iP = *(*int32)(unsafe.Add(a, uint32(d)))
	uA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+62)))
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(uA)+uint32(_consts[47]))))
	iR = iQ & iN
	iS = *(*int32)(unsafe.Add(a, uint32(iP+iR<<2)))
	if iS == iO {
		goto gQ
	}
	uB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	uC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dy = iR
	iT = iS
	iU = iO
gR:
	uD = int32(*(*uint8)(unsafe.Add(a, uint32(dy+uB))))
	if uD == iN {
		dB = iT
		goto bc
	}
	dz = 0
	dA = (dy + 1) & iQ
	iV = *(*int32)(unsafe.Add(a, uint32(iP+dA<<2)))
	if iV == dz {
		dB = dz
		goto bc
	}
	uE = int32(*(*uint8)(unsafe.Add(a, uint32(dA+uC))))
	iW = iU + 1
	if uint32(iW&255) <= uint32(uE) {
		dy = dA
		iT = iV
		iU = iW
		goto gR
	}
	dB = dz
bc:
	bt = dB
gS:
	if bt == 0 {
		goto b
	}
	uF = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if uF == 0 {
		goto b
	}
	iX = 10
	iY = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if iY != 0 {
		goto gT
	}
gU:
	i1 = 0
gV:
	if i1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bt
	uJ = Fn22171(m, b+428, 9351378, b - -64)
	a = m.M
	uK = m.ExcPending
	if uK != 0 {
		goto a
	}
	h = uJ
	goto d
b9:
	ux = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2077)))
	if ux&2 == 0 {
		goto b
	}
	iM = *(*int32)(unsafe.Add(a, uint32(l0)+2056))
	if iM == 0 {
		goto b
	}
	uy = Fn22170(m, b+428, iM)
	a = m.M
	uz = m.ExcPending
	if uz != 0 {
		goto a
	}
	h = uy
	goto d
b8:
	iL = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	if iL == 0 {
		goto b
	}
	uv = Fn22170(m, b+428, iL)
	a = m.M
	uw = m.ExcPending
	if uw != 0 {
		goto a
	}
	h = uv
	goto d
b7:
	iK = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if iK == 0 {
		goto b
	}
	ut = Fn22170(m, b+428, iK)
	a = m.M
	uu = m.ExcPending
	if uu != 0 {
		goto a
	}
	h = ut
	goto d
b6:
	iI = *(*int32)(unsafe.Add(a, uint32(l0)+2060))
	if iI == 0 {
		goto b
	}
	iJ = Fn22170(m, b+428, iI)
	a = m.M
	uq = m.ExcPending
	if uq != 0 {
		goto a
	}
	if iJ != 0 {
		e = iJ
		f = b
		goto c
	}
	ur = Fn22169(m, b+428, 9352412, 2)
	a = m.M
	us = m.ExcPending
	if us != 0 {
		goto a
	}
	h = ur
	goto d
cp:
	hP = 0
	goto cr
cs:
	di = 0
	hQ = 53
	hR = *(*int32)(unsafe.Add(a, uint32(d)))
	to = int32(*(*uint8)(unsafe.Add(a, uint32(d)+62)))
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(to)+uint32(_consts[47]))))
	hT = hS & hQ
	hU = *(*int32)(unsafe.Add(a, uint32(hR+hT<<2)))
	if hU == di {
		goto gW
	}
	tp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	tq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dj = hT
	hV = hU
	hW = di
gX:
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(dj+tp))))
	if tr == hQ {
		dm = hV
		goto bd
	}
	dk = 0
	dl = (dj + 1) & hS
	hX = *(*int32)(unsafe.Add(a, uint32(hR+dl<<2)))
	if hX == dk {
		dm = dk
		goto bd
	}
	ts = int32(*(*uint8)(unsafe.Add(a, uint32(dl+tq))))
	hY = hW + 1
	if uint32(hY&255) <= uint32(ts) {
		dj = dl
		hV = hX
		hW = hY
		goto gX
	}
	dm = dk
bd:
	hZ = dm
gY:
	dn = di
	bs = hZ
	goto ct
gW:
	hZ = 0
	goto gY
cu:
	al = 27
	tu = *(*int32)(unsafe.Add(a, uint32(l0)+1904))
	r = Fn22016(m, tu)
	a = m.M
	tv = m.ExcPending
	if tv != 0 {
		goto a
	}
	if r == 0 {
		z = al
		goto h
	}
	do = *(*int32)(unsafe.Add(a, uint32(l0)+1540))
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(do)+22)))
	if tw&4 != 0 {
		goto ai
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(do)+4))
	if do+23 == h0 {
		goto ai
	}
	tx = Fn22019(m, r, 5, h0, 0)
	a = m.M
	ty = m.ExcPending
	if ty != 0 {
		goto a
	}
	if tx == 0 {
		goto ai
	}
	Fn22015(m, r)
	a = m.M
	tz = m.ExcPending
	if tz != 0 {
		goto a
	}
	z = al
	goto h
ai:
	h1 = 0
	tA = Fn22019(m, r, 9, h1, h1)
	a = m.M
	tB = m.ExcPending
	if tB != 0 {
		goto a
	}
	if tA != 0 {
		goto gZ
	}
	tD = *(*int32)(unsafe.Add(a, uint32(l0)+1540))
	tE = *(*int32)(unsafe.Add(a, uint32(tD)))
	if tE == 23806752 {
		goto g0
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+2052))
	if dp == 0 {
		goto E
	}
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+24)))
	if tL == 1 {
		goto E
	}
	tM = *(*int32)(unsafe.Add(a, uint32(dp)))
	h4 = Fn22019(m, r, 2, tM, 128)
	a = m.M
	tN = m.ExcPending
	if tN != 0 {
		goto a
	}
	if h4 == 0 {
		goto g1
	}
	h6 = h4
g2:
	Fn22015(m, r)
	a = m.M
	tR = m.ExcPending
	if tR != 0 {
		goto a
	}
	h7 = 3
	h8 = h6 - 5
	if uint32(h8) <= uint32(h7) {
		goto g3
	}
	h9 = h7
g4:
	z = h9
	goto h
gZ:
	Fn22015(m, r)
	a = m.M
	tC = m.ExcPending
	if tC != 0 {
		goto a
	}
	z = al
	goto h
E:
	tT = Fn22017(m, r, 0, b+448, 2)
	a = m.M
	tU = m.ExcPending
	if tU != 0 {
		goto a
	}
	Fn22015(m, r)
	a = m.M
	tV = m.ExcPending
	if tV != 0 {
		goto a
	}
	if tT != 0 {
		z = al
		goto h
	}
	ia = 53
	ib = 0
	ic = *(*int32)(unsafe.Add(a, uint32(d)))
	tW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+62)))
	id = int32(*(*uint8)(unsafe.Add(a, uint32(tW)+uint32(_consts[47]))))
	ie = id & ia
	ig = *(*int32)(unsafe.Add(a, uint32(ic+ie<<2)))
	if ig == ib {
		goto g5
	}
	tX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	tY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dq = ie
	ih = ig
	ii = ib
g6:
	tZ = int32(*(*uint8)(unsafe.Add(a, uint32(dq+tX))))
	if tZ == ia {
		dt = ih
		goto be
	}
	dr = 0
	ds = (dq + 1) & id
	ij = *(*int32)(unsafe.Add(a, uint32(ic+ds<<2)))
	if ij == dr {
		dt = dr
		goto be
	}
	t0 = int32(*(*uint8)(unsafe.Add(a, uint32(ds+tY))))
	ik = ii + 1
	if uint32(ik&255) <= uint32(t0) {
		dq = ds
		ih = ij
		ii = ik
		goto g6
	}
	dt = dr
be:
	il = dt
g7:
	if il != 0 {
		goto g8
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(b)+448))
	ix = t6
g9:
	iy = Fn22170(m, b+428, ix)
	a = m.M
	t7 = m.ExcPending
	if t7 != 0 {
		goto a
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(b)+448))
	t9 = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[t9].(func(*base.Module, int32))(m, t8)
	a = m.M
	ua = m.ExcPending
	if ua != 0 {
		goto a
	}
	if iy != 0 {
		z = iy
		goto h
	}
	ub = *(*int32)(unsafe.Add(a, uint32(l0)+1540))
	uc = *(*int32)(unsafe.Add(a, uint32(ub)))
	if uc != 23806624 {
		goto p
	}
	ud = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1033)))
	if ud&8 == 0 {
		goto p
	}
	iz = Fn28022(m, bs)
	a = m.M
	if uint32(iz) < 7 {
		goto aj
	}
	iA = iz + bs
	iB = iA - 7
	ue = *(*int32)(unsafe.Add(a, uint32(iB)))
	uf = int32(*(*uint16)(unsafe.Add(a, uint32(iB+4))))
	if ue^1887007803|(uf^15717) != 0 {
		goto aj
	}
	ug = int32(*(*uint8)(unsafe.Add(a, uint32(iA-1))))
	uh = int32(*(*uint8)(unsafe.Add(a, uint32(ug)+uint32(_consts[51]))))
	iC = uh - 65
	if 8 < uint32(iC) {
		goto aj
	}
	if int32(1)<<(uint(iC)%32)&265 != 0 {
		goto p
	}
aj:
	ui = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	if ui&8192 != 0 {
		goto ha
	}
	iD = 105
hb:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iD
	iE = Fn22171(m, b+428, 8990571, b+32)
	a = m.M
	uj = m.ExcPending
	if uj != 0 {
		goto a
	}
	if iE != 0 {
		z = iE
		goto h
	}
	goto p
g0:
	h2 = 0
	tF = Fn22019(m, r, 2, h2, h2)
	a = m.M
	tG = m.ExcPending
	if tG != 0 {
		goto a
	}
	if tF != 0 {
		goto hc
	}
	h3 = 0
	tI = Fn22019(m, r, 3, h3, h3)
	a = m.M
	tJ = m.ExcPending
	if tJ != 0 {
		goto a
	}
	if tI == 0 {
		goto E
	}
	Fn22015(m, r)
	a = m.M
	tK = m.ExcPending
	if tK != 0 {
		goto a
	}
	z = al
	goto h
hc:
	Fn22015(m, r)
	a = m.M
	tH = m.ExcPending
	if tH != 0 {
		goto a
	}
	z = al
	goto h
g1:
	tO = *(*int32)(unsafe.Add(a, uint32(l0)+2052))
	tP = *(*int32)(unsafe.Add(a, uint32(tO)+4))
	h5 = Fn22019(m, r, 3, tP, 128)
	a = m.M
	tQ = m.ExcPending
	if tQ != 0 {
		goto a
	}
	if h5 == 0 {
		goto E
	}
	h6 = h5
	goto g2
g3:
	tS = int32(*(*uint8)(unsafe.Add(a, uint32(h8)+uint32(_consts[64]))))
	h9 = tS
	goto g4
g5:
	il = 0
	goto g7
g8:
	im = 53
	in = 0
	io = *(*int32)(unsafe.Add(a, uint32(d)))
	t1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+62)))
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(t1)+uint32(_consts[47]))))
	iq = ip & im
	ir = *(*int32)(unsafe.Add(a, uint32(io+iq<<2)))
	if ir == in {
		goto hd
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	du = iq
	is = ir
	it = in
he:
	t4 = int32(*(*uint8)(unsafe.Add(a, uint32(du+t2))))
	if t4 == im {
		dx = is
		goto bf
	}
	dv = 0
	dw = (du + 1) & ip
	iu = *(*int32)(unsafe.Add(a, uint32(io+dw<<2)))
	if iu == dv {
		dx = dv
		goto bf
	}
	t5 = int32(*(*uint8)(unsafe.Add(a, uint32(dw+t3))))
	iv = it + 1
	if uint32(iv&255) <= uint32(t5) {
		du = dw
		is = iu
		it = iv
		goto he
	}
	dx = dv
bf:
	iw = dx
hf:
	ix = iw
	goto g9
hd:
	iw = 0
	goto hf
ha:
	iD = 97
	goto hb
cv:
	un = *(*int32)(unsafe.Add(a, uint32(iG<<2)+uint32(_consts[65])))
	iH = un
	goto cw
gQ:
	bt = 0
	goto gS
gT:
	bu = iY
hg:
	uG = *(*int32)(unsafe.Add(a, uint32(bu)))
	uH = Fn21954(m, uG, 8469810, iX)
	a = m.M
	if uH != 0 {
		goto hh
	}
hi:
	i0 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if i0 != 0 {
		bu = i0
		goto hg
	}
	goto gU
hh:
	iZ = *(*int32)(unsafe.Add(a, uint32(bu)))
	uI = int32(*(*uint8)(unsafe.Add(a, uint32(iZ+iX))))
	if uI&254 == 58 {
		i1 = iZ
		goto gV
	}
	goto hi
gN:
	bv = i3
hj:
	uL = *(*int32)(unsafe.Add(a, uint32(bv)))
	uM = Fn21954(m, uL, 8454050, i2)
	a = m.M
	if uM != 0 {
		goto hk
	}
hl:
	i5 = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if i5 != 0 {
		bv = i5
		goto hj
	}
	goto gO
hk:
	i4 = *(*int32)(unsafe.Add(a, uint32(bv)))
	uN = int32(*(*uint8)(unsafe.Add(a, uint32(i4+i2))))
	if uN&254 == 58 {
		i6 = i4
		goto gP
	}
	goto hl
gK:
	bw = i8
hm:
	uQ = *(*int32)(unsafe.Add(a, uint32(bw)))
	uR = Fn21954(m, uQ, 9106764, i7)
	a = m.M
	if uR != 0 {
		goto hn
	}
ho:
	ja = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if ja != 0 {
		bw = ja
		goto hm
	}
	goto gL
hn:
	i9 = *(*int32)(unsafe.Add(a, uint32(bw)))
	uS = int32(*(*uint8)(unsafe.Add(a, uint32(i9+i7))))
	if uS&254 == 58 {
		jb = i9
		goto gM
	}
	goto ho
gE:
	dG = 0
	goto gG
gH:
	bx = jn
hp:
	u2 = *(*int32)(unsafe.Add(a, uint32(bx)))
	u3 = Fn21954(m, u2, 8763924, jm)
	a = m.M
	if u3 != 0 {
		goto hq
	}
hr:
	jp = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if jp != 0 {
		bx = jp
		goto hp
	}
	goto gI
hq:
	jo = *(*int32)(unsafe.Add(a, uint32(bx)))
	u4 = int32(*(*uint8)(unsafe.Add(a, uint32(jo+jm))))
	if u4&254 == 58 {
		jq = jo
		goto gJ
	}
	goto hr
gB:
	by = js
hs:
	u8 = *(*int32)(unsafe.Add(a, uint32(by)))
	u9 = Fn21954(m, u8, 8602966, jr)
	a = m.M
	if u9 != 0 {
		goto ht
	}
hu:
	ju = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if ju != 0 {
		by = ju
		goto hs
	}
	goto gC
ht:
	jt = *(*int32)(unsafe.Add(a, uint32(by)))
	va = int32(*(*uint8)(unsafe.Add(a, uint32(jt+jr))))
	if va&254 == 58 {
		jv = jt
		goto gD
	}
	goto hu
gs:
	bz = jx
hv:
	vf = *(*int32)(unsafe.Add(a, uint32(bz)))
	vg = Fn21954(m, vf, 8655214, jw)
	a = m.M
	if vg != 0 {
		goto hw
	}
hx:
	jz = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if jz != 0 {
		bz = jz
		goto hv
	}
	goto gt
hw:
	jy = *(*int32)(unsafe.Add(a, uint32(bz)))
	vh = int32(*(*uint8)(unsafe.Add(a, uint32(jy+jw))))
	if vh&254 == 58 {
		jA = jy
		goto gu
	}
	goto hx
gv:
	vk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1029)))
	if vk&16 != 0 {
		jC = 712
		goto gx
	}
	goto gw
gy:
	bA = jD
hy:
	vl = *(*int32)(unsafe.Add(a, uint32(bA)))
	vm = Fn21954(m, vl, 8655214, jB)
	a = m.M
	if vm != 0 {
		goto hz
	}
hA:
	jF = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if jF != 0 {
		bA = jF
		goto hy
	}
	goto gz
hz:
	jE = *(*int32)(unsafe.Add(a, uint32(bA)))
	vn = int32(*(*uint8)(unsafe.Add(a, uint32(jE+jB))))
	if vn&254 == 58 {
		jG = jE
		goto gA
	}
	goto hA
gm:
	bB = jI
hB:
	vq = *(*int32)(unsafe.Add(a, uint32(bB)))
	vr = Fn21954(m, vq, 8764088, jH)
	a = m.M
	if vr != 0 {
		goto hC
	}
hD:
	jK = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if jK != 0 {
		bB = jK
		goto hB
	}
	goto gn
hC:
	jJ = *(*int32)(unsafe.Add(a, uint32(bB)))
	vs = int32(*(*uint8)(unsafe.Add(a, uint32(jJ+jH))))
	if vs&254 == 58 {
		bC = jJ
		goto gp
	}
	goto hD
gq:
	jL = 18
	bD = 7
	R = 0
	vt = m.G0
	p = vt - 32
	m.G0 = p
	vu = Fn21954(m, bC, 9159072, jL)
	a = m.M
	if vu == R {
		I = R
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = bC + jL
	vv = Fn22198(m, p+28, p+20, 9352412)
	a = m.M
	if vv != 0 {
		I = R
		goto l
	}
	Fn22199(m, p+20)
	a = m.M
	jM = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if uint32(jM) < uint32(bD) {
		I = R
		goto l
	}
	jN = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = jN
	dH = jN
	bE = jM
hE:
	vw = Fn21954(m, dH, 8930517, bD)
	a = m.M
	if vw == 0 {
		goto ak
	}
	vx = *(*int32)(unsafe.Add(a, uint32(p)+28))
	oH = int64(*(*uint8)(unsafe.Add(a, uint32(vx+bD))))
	if 44 < uint64(oH) {
		goto ak
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(17596481021441))>>(uint(oH)%64)))&1 == 0 {
		goto ak
	}
	I = 1
l:
	m.G0 = p + 32
	vB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	dI = vB & 32767
	if I != 0 {
		goto hF
	}
	jS = 0
hG:
	vC = dI | jS
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(vC)
	if uint32(o) < 20 {
		goto b
	}
	if I == 0 {
		goto b
	}
	vD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if vD&8 == 0 {
		dJ = dI
		goto bg
	}
	jT = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if jT != 0 {
		goto hH
	}
hI:
	Fn21517(m, l0, 8608100, 0)
	a = m.M
	vF = m.ExcPending
	if vF != 0 {
		goto a
	}
	vG = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	dJ = vG & 32767
bg:
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(dJ)
	goto b
hJ:
	I = R
	goto l
ak:
	vy = Fn22184(m, p+28, p+12, bE, 44)
	a = m.M
	if vy != 0 {
		I = R
		goto l
	}
	vz = Fn22188(m, p+28, 44)
	a = m.M
	if vz != 0 {
		I = R
		goto l
	}
hK:
	jO = p + 28
	Fn22194(m, jO)
	a = m.M
	vA = Fn22188(m, jO, 44)
	a = m.M
	if vA == 0 {
		goto hK
	}
	jP = *(*int32)(unsafe.Add(a, uint32(p)+28))
	jQ = jP - dH
	if uint32(bE) < uint32(jQ) {
		I = R
		goto l
	}
	jR = bE - jQ
	if uint32(bD) <= uint32(jR) {
		dH = jP
		bE = jR
		goto hE
	}
	goto hJ
hF:
	jS = -32768
	goto hG
hH:
	vE = *(*int32)(unsafe.Add(a, uint32(jT)+4))
	if vE <= 0 {
		dJ = dI
		goto bg
	}
	goto hI
hL:
	vL = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	vM = vL&32767 | hC
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(vM)
	if 19 < uint32(o) {
		goto b
	}
	vN = Fn22170(m, b+428, 9351649)
	a = m.M
	vO = m.ExcPending
	if vO != 0 {
		goto a
	}
	h = vN
	goto d
gr:
	if 10 < uint32(o) {
		goto hL
	}
	Fn21514(m, l0, 9212179, 0)
	a = m.M
	vI = m.ExcPending
	if vI != 0 {
		goto a
	}
	x = 25
	t = b
	goto e
gj:
	bF = jV
hM:
	vR = *(*int32)(unsafe.Add(a, uint32(bF)))
	vS = Fn21954(m, vR, 8917179, jU)
	a = m.M
	if vS != 0 {
		goto hN
	}
hO:
	jX = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	if jX != 0 {
		bF = jX
		goto hM
	}
	goto gk
hN:
	jW = *(*int32)(unsafe.Add(a, uint32(bF)))
	vT = int32(*(*uint8)(unsafe.Add(a, uint32(jW+jU))))
	if vT&254 == 58 {
		jY = jW
		goto gl
	}
	goto hO
f8:
	v6 = *(*int32)(unsafe.Add(a, uint32(k)+92))
	v7 = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[v7].(func(*base.Module, int32))(m, v6)
	a = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		goto a
	}
	bI = 2
	goto ah
f9:
	if aM != 0 {
		goto hP
	}
hQ:
	wa = 0
	*(*uint8)(unsafe.Add(a, uint32(dO+aM))) = uint8(wa)
	goto ga
hP:
	base.MemoryCopy(m, dO, v9, aM)
	goto hQ
gc:
	bH = j7
hR:
	wf = *(*int32)(unsafe.Add(a, uint32(bH)))
	wg = Fn21954(m, wf, dQ, j6)
	a = m.M
	if wg != 0 {
		goto hS
	}
hT:
	j9 = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	if j9 != 0 {
		bH = j9
		goto hR
	}
	goto gd
hS:
	j8 = *(*int32)(unsafe.Add(a, uint32(bH)))
	wh = int32(*(*uint8)(unsafe.Add(a, uint32(j8+j6))))
	if wh&254 == 58 {
		ka = j8
		goto ge
	}
	goto hT
gf:
	wi = *(*int32)(unsafe.Add(a, uint32(bG+4)))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = wi
	*(*int32)(unsafe.Add(a, uint32(k))) = dQ
	wj = Fn22171(m, b+428, 9351395, k)
	a = m.M
	wk = m.ExcPending
	if wk != 0 {
		goto a
	}
	dR = wj
	goto gg
gh:
	if uint32(dP) < 2 {
		bG = bG + 8
		dP = dP + 1
		goto gb
	}
	goto gi
fb:
	kl = 0
	goto fd
fe:
	bJ = kn
hU:
	wt = *(*int32)(unsafe.Add(a, uint32(bJ)))
	wu = Fn21954(m, wt, 8843329, km)
	a = m.M
	if wu != 0 {
		goto hV
	}
hW:
	kp = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	if kp != 0 {
		bJ = kp
		goto hU
	}
	goto ff
hV:
	ko = *(*int32)(unsafe.Add(a, uint32(bJ)))
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(ko+km))))
	if wv&254 == 58 {
		kq = ko
		goto fg
	}
	goto hW
fh:
	kr = 1
	goto fi
fj:
	kC = 0
	goto fl
fm:
	d0 = 0
	av = d0
	eC = d0
	ae = d0
	goto a0
fn:
	wG = *(*int32)(unsafe.Add(a, uint32(l0)+1540))
	wH = *(*int32)(unsafe.Add(a, uint32(wG)+4))
	i = wH
	goto fo
fp:
	kN = 26
	goto ft
fq:
	d3 = bO
	goto fr
fu:
	wQ = int32(*(*uint8)(unsafe.Add(a, uint32(kO)+440)))
	if wQ&2 != 0 {
		kP = 0
		goto fw
	}
	goto fv
fx:
	d8 = base.B2i32(wU|i == 0)
	goto a3
fy:
	d6 = 8438769
	d7 = i
	kR = kQ
hX:
	wV = int32(*(*uint8)(unsafe.Add(a, uint32(kR)+uint32(_consts[51]))))
	wW = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	wX = int32(*(*uint8)(unsafe.Add(a, uint32(wW)+uint32(_consts[51]))))
	if wV != wX {
		goto hY
	}
	kS = 1
	kT = d7 + kS
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(d6))))
	if kU != 0 {
		d6 = d6 + kS
		d7 = kT
		kR = kU
		goto hX
	}
	kV = kT
	goto fz
hY:
	d8 = 0
	goto a3
fV:
	Fn21637(m, g)
	a = m.M
	xx = m.ExcPending
	if xx != 0 {
		goto a
	}
	ar = 27
	goto Y
hZ:
	if J == 0 {
		goto a4
	}
	ad = J
	goto C
k:
	lr = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	if lr != 0 {
		eb = lr
		S = J
		goto fA
	}
	goto hZ
a5:
	k5 = 0
	bV = base.B2i32(an|ao == k5) & base.B2i32(T != k5)
	goto ac
fB:
	bS = ao
	bT = bQ
	bU = T
	goto ab
fC:
	bS = ao
	bT = bQ
	bU = T
	goto ab
fE:
	bV = 0
	goto ac
fF:
	bV = 1
	goto ac
a6:
	ek = base.B2i32(i|bW == 0)
	goto a7
fG:
	ei = i + 1
	ej = bW
	k9 = k8
h0:
	xb = int32(*(*uint8)(unsafe.Add(a, uint32(k9)+uint32(_consts[51]))))
	xc = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	xd = int32(*(*uint8)(unsafe.Add(a, uint32(xc)+uint32(_consts[51]))))
	if xb != xd {
		goto h1
	}
	la = 1
	lb = ej + la
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	if lc != 0 {
		ei = ei + la
		ej = lb
		k9 = lc
		goto h0
	}
	ld = lb
	goto fH
h1:
	ek = 0
	goto a7
fI:
	aQ = 9216739
	goto fJ
fK:
	lm = 0
	goto fO
fL:
	lk = aQ
	ll = 0
	goto fN
fP:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	goto a8
fQ:
	lo = eo
	goto fR
bh:
	*(*int32)(unsafe.Add(a, uint32(eo))) = v
	goto a8
h2:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	goto bh
fS:
	lp = *(*int32)(unsafe.Add(a, uint32(eo)))
	if lp == 0 {
		goto h2
	}
	*(*int32)(unsafe.Add(a, uint32(lp)+8)) = v
	goto bh
fT:
	xl = *(*int32)(unsafe.Add(a, uint32(lq)+4))
	if xl <= 0 {
		ad = ac
		goto C
	}
	goto fU
fW:
	ep = ls
	eq = aS
h3:
	xp = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	*(*int32)(unsafe.Add(a, uint32(eq))) = xp
	lt = *(*int32)(unsafe.Add(a, uint32(ep)+12))
	if lt != 0 {
		ep = lt
		eq = eq + 4
		goto h3
	}
	goto fX
fZ:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	goto a9
f0:
	lx = es
	goto f1
bi:
	*(*int32)(unsafe.Add(a, uint32(es))) = w
	goto a9
h4:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	goto bi
f2:
	ly = *(*int32)(unsafe.Add(a, uint32(es)))
	if ly == 0 {
		goto h4
	}
	*(*int32)(unsafe.Add(a, uint32(ly)+8)) = w
	goto bi
f3:
	et = lA
	D = C
	b2 = 8
h5:
	eu = *(*int32)(unsafe.Add(a, uint32(et)+4))
	lB = *(*int32)(unsafe.Add(a, uint32(eu)+36))
	if lB != 0 {
		goto h6
	}
	ey = D
	lJ = b2
h7:
	lK = *(*int32)(unsafe.Add(a, uint32(et)+12))
	if lK != 0 {
		et = lK
		D = ey
		b2 = lJ
		goto h5
	}
	lL = ey
	lM = 0
	goto f4
h6:
	if D == 0 {
		goto h8
	}
	ev = lB
h9:
	ew = *(*int32)(unsafe.Add(a, uint32(eu)+32))
	xB = Fn28022(m, ew)
	a = m.M
	xC = Fn28022(m, ev)
	a = m.M
	lE = xB + xC + 1
	if 8190 <= uint32(lE+b2) {
		goto ia
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ew
	if D != 0 {
		goto ib
	}
	lG = 9357320
ic:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = lG
	lH = Fn22171(m, b+428, 8560214, b+160)
	a = m.M
	xG = m.ExcPending
	if xG != 0 {
		goto a
	}
	if lH != 0 {
		goto id
	}
	if D != 0 {
		goto ie
	}
	lI = 0
ig:
	ey = D + 1
	lJ = lI + b2 + lE
	goto h7
h8:
	lC = Fn22169(m, b+428, 9298457, 8)
	a = m.M
	xz = m.ExcPending
	if xz != 0 {
		goto a
	}
	if lC == 0 {
		xA = *(*int32)(unsafe.Add(a, uint32(eu)+36))
		ev = xA
		goto h9
	}
	lD = 0
	as = lC
	at = lD
	au = lD
	goto r
ia:
	b3 = 0
	ex = 1
	xD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if xD&8 == b3 {
		as = b3
		at = ex
		au = D
		goto r
	}
	lF = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if lF == 0 {
		goto ih
	}
	xE = *(*int32)(unsafe.Add(a, uint32(lF)+4))
	if !(0 < xE) {
		as = b3
		at = ex
		au = D
		goto r
	}
ih:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ew
	Fn21517(m, l0, 8461714, b+144)
	a = m.M
	xF = m.ExcPending
	if xF != 0 {
		goto a
	}
	as = b3
	at = ex
	au = D
	goto r
ib:
	lG = 9296934
	goto ic
id:
	as = lH
	at = 0
	au = D
	goto r
ie:
	lI = 2
	goto ig
f5:
	lO = 9296934
	goto f6
e3:
	eD = 0
	goto e4
e5:
	Fn21514(m, l0, 9104840, 0)
	a = m.M
	xS = m.ExcPending
	if xS != 0 {
		goto a
	}
	aT = eD
	goto B
e6:
	b6 = lT
ii:
	xU = *(*int32)(unsafe.Add(a, uint32(b6)))
	xV = Fn21954(m, xU, lR, lS)
	a = m.M
	if xV != 0 {
		goto ij
	}
ik:
	lV = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if lV != 0 {
		b6 = lV
		goto ii
	}
	goto e7
ij:
	lU = *(*int32)(unsafe.Add(a, uint32(b6)))
	xW = int32(*(*uint8)(unsafe.Add(a, uint32(lU+lS))))
	if xW&254 == 58 {
		lW = lU
		goto e8
	}
	goto ik
e9:
	lY = lX - 1
	goto fa
e1:
	eI = l3
il:
	b7 = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b7
	eJ = c + 12
	eK = c + 16
	eL = Fn28022(m, b7)
	a = m.M
	yd = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int64)(unsafe.Add(a, uint32(eK))) = 0
	aU = 0
im:
	l4 = aU + yd
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if l5 == 0 {
		goto bj
	}
	if l5 == 59 {
		goto bj
	}
	l6 = 1
	l7 = aU + l6
	if uint32(l7) <= uint32(eL) {
		aU = l7
		goto im
	}
	l8 = l6
in:
	l9 = l8
io:
	if l9 != 0 {
		goto F
	}
	ma = c + 12
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	yf = int32(*(*uint8)(unsafe.Add(a, uint32(mb))))
	if yf == 59 {
		goto ip
	}
	mc = 5
iq:
	if mc != 0 {
		goto F
	}
	md = c + 12
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	yg = int32(*(*uint8)(unsafe.Add(a, uint32(me))))
	if yg == 0 {
		goto ir
	}
	mf = 5
is:
	if mf != 0 {
		goto F
	}
	yh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	yi = *(*int32)(unsafe.Add(a, uint32(c)+20))
	yj = Fn28008(m, yh, 58, yi)
	a = m.M
	if yj != 0 {
		goto F
	}
	mA = 1
it:
	ay = c + 16
	mB = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if mB == 0 {
		goto al
	}
	ys = *(*int32)(unsafe.Add(a, uint32(ay)))
	ca = mB - 1
	eR = ys
iu:
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(eR))))
	if base.B2i32(mC != 32)&base.B2i32(mC != 9) == 0 {
		goto iv
	}
	yt = *(*int32)(unsafe.Add(a, uint32(ay)))
	cb = ca
iw:
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(cb+yt))))
	if base.B2i32(mG != 32)&base.B2i32(mG != 9) != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = cb
	mH = cb - 1
	if mH != -1 {
		cb = mH
		goto iw
	}
al:
	yu = *(*int32)(unsafe.Add(a, uint32(l0)+2060))
	if yu != 0 {
		goto ix
	}
iy:
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2075)))
	if mM == 2 {
		goto iz
	}
	mR = mM
iA:
	if mR&255 == 3 {
		goto iB
	}
iC:
	yF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if yF&2 != 0 {
		goto iD
	}
iE:
	m0 = c + 16
	m1 = 8655220
	m2 = Fn28022(m, m1)
	a = m.M
	yJ = *(*int32)(unsafe.Add(a, uint32(m0)+4))
	if m2 == yJ {
		goto iF
	}
	m3 = 0
iG:
	if m3 != 0 {
		goto g
	}
	if base.B2i32(o < 20) == 0 {
		goto iH
	}
iI:
	m8 = c + 16
	m9 = 8656443
	na = Fn28022(m, m9)
	a = m.M
	yP = *(*int32)(unsafe.Add(a, uint32(m8)+4))
	if na == yP {
		goto iJ
	}
	nb = 0
iK:
	if nb == 0 {
		goto iL
	}
iM:
	yV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1031)))
	if yV&64 != 0 {
		goto iN
	}
	yW = *(*int32)(unsafe.Add(a, uint32(l0)+1536))
	yX = *(*int32)(unsafe.Add(a, uint32(l0)+1540))
	yY = Fn21756(m, yW, yX)
	a = m.M
	ng = yY
iO:
	if ng == 0 {
		goto g
	}
iP:
	if mA != 0 {
		goto iQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b7
	y4 = Fn22171(m, eF, 9351435, c)
	a = m.M
	y5 = m.ExcPending
	if y5 != 0 {
		goto a
	}
	eS = y4
iR:
	if eS != 0 {
		eT = eS
		goto aX
	}
g:
	ni = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	if ni != 0 {
		eI = ni
		goto il
	}
	goto e2
F:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b7
	eM = c + 12
	eN = c + 16
	yk = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int64)(unsafe.Add(a, uint32(eN))) = 0
	aV = 0
iS:
	mg = aV + yk
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(mg))))
	if mh == 0 {
		goto bk
	}
	if mh == 58 {
		goto bk
	}
	mi = 1
	mj = aV + mi
	if uint32(mj) <= uint32(eL) {
		aV = mj
		goto iS
	}
	mk = mi
iT:
	ml = mk
iU:
	if ml != 0 {
		goto g
	}
	mm = c + 12
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	ym = int32(*(*uint8)(unsafe.Add(a, uint32(mn))))
	if ym == 58 {
		goto iV
	}
	mo = 5
iW:
	if mo != 0 {
		goto g
	}
	eO = c + 12
	eP = c + 4
	yn = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int64)(unsafe.Add(a, uint32(eP))) = 0
	aW = 0
iX:
	mp = aW + yn
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(mp))))
	if int32(1)<<(uint(mq)%32)&9217 != 0 {
		goto iY
	}
	mr = 0
iZ:
	if mr == 0 {
		goto i0
	}
	if aW == 0 {
		goto bl
	}
	yo = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = yo
	*(*int32)(unsafe.Add(a, uint32(eP)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(eO))) = mp
bl:
	ax = c + 4
	mt = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if mt == 0 {
		goto am
	}
	yp = *(*int32)(unsafe.Add(a, uint32(ax)))
	b8 = mt - 1
	eQ = yp
i1:
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	if base.B2i32(mu != 32)&base.B2i32(mu != 9) == 0 {
		goto i2
	}
	yq = *(*int32)(unsafe.Add(a, uint32(ax)))
	b9 = b8
i3:
	my = int32(*(*uint8)(unsafe.Add(a, uint32(b9+yq))))
	if base.B2i32(my != 32)&base.B2i32(my != 9) != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = b9
	mz = b9 - 1
	if mz != -1 {
		b9 = mz
		goto i3
	}
am:
	yr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if yr == 0 {
		goto g
	}
	mA = 0
	goto it
i4:
	if aU == 0 {
		goto i5
	}
	ye = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = ye
	*(*int32)(unsafe.Add(a, uint32(eK)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(eJ))) = l4
	l8 = 0
	goto in
bj:
	goto i4
i5:
	l9 = 2
	goto io
ip:
	*(*int32)(unsafe.Add(a, uint32(ma))) = mb + 1
	mc = 0
	goto iq
ir:
	*(*int32)(unsafe.Add(a, uint32(md))) = me + 1
	mf = 0
	goto is
i6:
	if aV == 0 {
		goto i7
	}
	yl = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = yl
	*(*int32)(unsafe.Add(a, uint32(eN)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(eM))) = mg
	mk = 0
	goto iT
bk:
	goto i6
i7:
	ml = 2
	goto iU
iV:
	*(*int32)(unsafe.Add(a, uint32(mm))) = mn + 1
	mo = 0
	goto iW
iY:
	mr = base.B2i32(uint32(mq) <= 13)
	goto iZ
i0:
	ms = aW + 1
	if uint32(ms) <= uint32(eL) {
		aW = ms
		goto iX
	}
	goto bl
i2:
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = b8
	mv = 1
	mw = eQ + mv
	*(*int32)(unsafe.Add(a, uint32(ax))) = mw
	mx = b8 - mv
	if mx != -1 {
		b8 = mx
		eQ = mw
		goto i1
	}
	goto am
iv:
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = ca
	mD = 1
	mE = eR + mD
	*(*int32)(unsafe.Add(a, uint32(ay))) = mE
	mF = ca - mD
	if mF != -1 {
		ca = mF
		eR = mE
		goto iu
	}
	goto al
ix:
	mI = c + 16
	mJ = 8439475
	mK = Fn28022(m, mJ)
	a = m.M
	yv = *(*int32)(unsafe.Add(a, uint32(mI)+4))
	if mK == yv {
		goto i8
	}
	mL = 0
i9:
	if mL != 0 {
		goto g
	}
	goto iy
i8:
	yw = *(*int32)(unsafe.Add(a, uint32(mI)))
	yx = Fn21954(m, yw, mJ, mK)
	a = m.M
	mL = base.B2i32(yx != 0)
	goto i9
iz:
	mN = c + 16
	mO = 8816243
	mP = Fn28022(m, mO)
	a = m.M
	yy = *(*int32)(unsafe.Add(a, uint32(mN)+4))
	if mP == yy {
		goto ja
	}
	mQ = 0
jb:
	if mQ != 0 {
		goto g
	}
	yB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2075)))
	mR = yB
	goto iA
ja:
	yz = *(*int32)(unsafe.Add(a, uint32(mN)))
	yA = Fn21954(m, yz, mO, mP)
	a = m.M
	mQ = base.B2i32(yA != 0)
	goto jb
iB:
	mS = c + 16
	mT = 8816243
	mU = Fn28022(m, mT)
	a = m.M
	yC = *(*int32)(unsafe.Add(a, uint32(mS)+4))
	if mU == yC {
		goto jc
	}
	mV = 0
jd:
	if mV != 0 {
		goto g
	}
	goto iC
jc:
	yD = *(*int32)(unsafe.Add(a, uint32(mS)))
	yE = Fn21954(m, yD, mT, mU)
	a = m.M
	mV = base.B2i32(yE != 0)
	goto jd
iD:
	mW = c + 16
	mX = 8738228
	mY = Fn28022(m, mX)
	a = m.M
	yG = *(*int32)(unsafe.Add(a, uint32(mW)+4))
	if mY == yG {
		goto je
	}
	mZ = 0
jf:
	if mZ != 0 {
		goto g
	}
	goto iE
je:
	yH = *(*int32)(unsafe.Add(a, uint32(mW)))
	yI = Fn21954(m, yH, mX, mY)
	a = m.M
	mZ = base.B2i32(yI != 0)
	goto jf
iF:
	yK = *(*int32)(unsafe.Add(a, uint32(m0)))
	yL = Fn21954(m, yK, m1, m2)
	a = m.M
	m3 = base.B2i32(yL != 0)
	goto iG
iH:
	m4 = c + 16
	m5 = 8764088
	m6 = Fn28022(m, m5)
	a = m.M
	yM = *(*int32)(unsafe.Add(a, uint32(m4)+4))
	if m6 == yM {
		goto jg
	}
	m7 = 0
jh:
	if m7 != 0 {
		goto g
	}
	goto iI
jg:
	yN = *(*int32)(unsafe.Add(a, uint32(m4)))
	yO = Fn21954(m, yN, m5, m6)
	a = m.M
	m7 = base.B2i32(yO != 0)
	goto jh
iJ:
	yQ = *(*int32)(unsafe.Add(a, uint32(m8)))
	yR = Fn21954(m, yQ, m9, na)
	a = m.M
	nb = base.B2i32(yR != 0)
	goto iK
iL:
	nc = c + 16
	nd = 8843329
	ne = Fn28022(m, nd)
	a = m.M
	yS = *(*int32)(unsafe.Add(a, uint32(nc)+4))
	if ne == yS {
		goto ji
	}
	nf = 0
jj:
	if nf == 0 {
		goto iP
	}
	goto iM
ji:
	yT = *(*int32)(unsafe.Add(a, uint32(nc)))
	yU = Fn21954(m, yT, nd, ne)
	a = m.M
	nf = base.B2i32(yU != 0)
	goto jj
iN:
	ng = 1
	goto iO
iQ:
	yZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	nh = Fn22169(m, eF, yZ, y0)
	a = m.M
	y1 = m.ExcPending
	if y1 != 0 {
		goto a
	}
	if nh != 0 {
		eT = nh
		goto aX
	}
	y2 = Fn22169(m, eF, 9352199, 3)
	a = m.M
	y3 = m.ExcPending
	if y3 != 0 {
		goto a
	}
	eS = y2
	goto iR
eK:
	y7 = m.G0
	az = y7 - 16
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = 0
	nk = Fn21897(m, az+12, l0, 23804904, 1)
	a = m.M
	y8 = m.ExcPending
	if y8 != 0 {
		goto a
	}
	if nk == 0 {
		goto jk
	}
	cc = nk
jl:
	if cc == 0 {
		goto bm
	}
	nl = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if nl == 0 {
		goto bm
	}
	Fn21898(m, l0, nl)
	a = m.M
	zc = m.ExcPending
	if zc != 0 {
		goto a
	}
bm:
	m.G0 = az + 16
	if cc != 0 {
		e = cc
		f = b
		goto c
	}
	goto eL
jk:
	y9 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	za = Fn21901(m, l0, y9)
	a = m.M
	zb = m.ExcPending
	if zb != 0 {
		goto a
	}
	cc = za
	goto jl
eM:
	if 0 <= H {
		goto jm
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+1088)) = 0
	zg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	zh = zg & -3
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(zh)
jn:
	goto b
jm:
	*(*int64)(unsafe.Add(a, uint32(l0)+1088)) = H
	ze = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	zf = ze | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(zf)
	goto jn
eN:
	nm = 14
	nn = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if nn != 0 {
		goto jo
	}
jp:
	nq = 0
jq:
	if nq != 0 {
		goto U
	}
	goto eO
jo:
	cd = nn
jr:
	zk = *(*int32)(unsafe.Add(a, uint32(cd)))
	zl = Fn21954(m, zk, 8738228, nm)
	a = m.M
	if zl != 0 {
		goto js
	}
jt:
	np = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	if np != 0 {
		cd = np
		goto jr
	}
	goto jp
js:
	no = *(*int32)(unsafe.Add(a, uint32(cd)))
	zm = int32(*(*uint8)(unsafe.Add(a, uint32(no+nm))))
	if zm&254 == 58 {
		nq = no
		goto jq
	}
	goto jt
eQ:
	ce = nx
ju:
	zq = *(*int32)(unsafe.Add(a, uint32(ce)))
	zr = Fn21954(m, zq, 8816243, nw)
	a = m.M
	if zr != 0 {
		goto jv
	}
jw:
	nz = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	if nz != 0 {
		ce = nz
		goto ju
	}
	goto eR
jv:
	ny = *(*int32)(unsafe.Add(a, uint32(ce)))
	zs = int32(*(*uint8)(unsafe.Add(a, uint32(ny+nw))))
	if zs&254 == 58 {
		nA = ny
		goto eS
	}
	goto jw
eW:
	nJ = 7
	ch = 12
	U = 0
	zM = m.G0
	q = zM - 32
	m.G0 = q
	zN = Fn21954(m, cg, 9158424, nJ)
	a = m.M
	if zN == U {
		V = U
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = cg + nJ
	zO = Fn22198(m, q+28, q+20, 9352412)
	a = m.M
	if zO != 0 {
		V = U
		goto m
	}
	Fn22199(m, q+20)
	a = m.M
	nK = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if uint32(nK) < uint32(ch) {
		V = U
		goto m
	}
	nL = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = nL
	eV = nL
	ci = nK
jx:
	zP = Fn21954(m, eV, 8780859, ch)
	a = m.M
	if zP == 0 {
		goto an
	}
	zQ = *(*int32)(unsafe.Add(a, uint32(q)+28))
	oJ = int64(*(*uint8)(unsafe.Add(a, uint32(zQ+ch))))
	if 44 < uint64(oJ) {
		goto an
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(17596481021441))>>(uint(oJ)%64)))&1 == 0 {
		goto an
	}
	V = 1
m:
	m.G0 = q + 32
	if 0 <= H {
		goto jy
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+1088)) = 0
	zW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	zX = zW & -3
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(zX)
jz:
	if V == 0 {
		goto b
	}
	goto aU
A:
	if 0 <= H {
		goto jA
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+1088)) = 0
	zK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	zL = zK & -3
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(zL)
jB:
	goto b
eT:
	cf = nD
jC:
	zv = *(*int32)(unsafe.Add(a, uint32(cf)))
	zw = Fn21954(m, zv, 8488952, nC)
	a = m.M
	if zw != 0 {
		goto jD
	}
jE:
	nF = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if nF != 0 {
		cf = nF
		goto jC
	}
	goto eU
jD:
	nE = *(*int32)(unsafe.Add(a, uint32(cf)))
	zx = int32(*(*uint8)(unsafe.Add(a, uint32(nE+nC))))
	if zx&254 == 58 {
		cg = nE
		goto eV
	}
	goto jE
eY:
	nH = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if nH != 0 {
		aX = nH
		goto eX
	}
	fq = oI
	goto aT
eZ:
	*(*int64)(unsafe.Add(a, uint32(l0)+1088)) = H
	zE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	zF = zE | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(zF)
	goto aU
jA:
	*(*int64)(unsafe.Add(a, uint32(l0)+1088)) = H
	zI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	zJ = zI | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(zJ)
	goto jB
jF:
	V = U
	goto m
an:
	zR = Fn22184(m, q+28, q+12, ci, 44)
	a = m.M
	if zR != 0 {
		V = U
		goto m
	}
	zS = Fn22188(m, q+28, 44)
	a = m.M
	if zS != 0 {
		V = U
		goto m
	}
jG:
	nM = q + 28
	Fn22194(m, nM)
	a = m.M
	zT = Fn22188(m, nM, 44)
	a = m.M
	if zT == 0 {
		goto jG
	}
	nN = *(*int32)(unsafe.Add(a, uint32(q)+28))
	nO = nN - eV
	if uint32(ci) < uint32(nO) {
		V = U
		goto m
	}
	nP = ci - nO
	if uint32(ch) <= uint32(nP) {
		eV = nN
		ci = nP
		goto jx
	}
	goto jF
jy:
	*(*int64)(unsafe.Add(a, uint32(l0)+1088)) = H
	zU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	zV = zU | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(zV)
	goto jz
aV:
	nS = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if nS == 0 {
		h = eW
		goto d
	}
	Fn21898(m, l0, nS)
	a = m.M
	z3 = m.ExcPending
	if z3 != 0 {
		goto a
	}
	h = eW
	goto d
R:
	n6 = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	if n6&524288 != 0 {
		goto jH
	}
	e8 = n6
	e9 = cm
jI:
	if e8&1048576 != 0 {
		goto jJ
	}
	n9 = e9
	oa = e8
jK:
	if oa&2097152 != 0 {
		goto jL
	}
jM:
	As = *(*int32)(unsafe.Add(a, uint32(b+428)+4))
	if uint32(z4) < uint32(As) {
		goto jN
	}
jO:
	od = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if od == 0 {
		goto b
	}
	aZ = od
	a0 = 1
jP:
	cn = *(*int32)(unsafe.Add(a, uint32(aZ)))
	fa = 8655220
	oe = 10
	if cn == 0 {
		goto jQ
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if fb == 0 {
		goto jR
	}
	fc = cn + 1
	fd = fa
	fe = oe
	of = fb
jS:
	Au = int32(*(*uint8)(unsafe.Add(a, uint32(of)+uint32(_consts[51]))))
	Av = int32(*(*uint8)(unsafe.Add(a, uint32(fd))))
	Aw = int32(*(*uint8)(unsafe.Add(a, uint32(Av)+uint32(_consts[51]))))
	if Au != Aw {
		goto jT
	}
	og = 1
	ff = fd + og
	fg = fe - og
	co = int32(*(*uint8)(unsafe.Add(a, uint32(fc))))
	if co == 0 {
		fh = ff
		fi = co
		fj = fg
		goto bn
	}
	oh = 1
	if fe != oh {
		fc = fc + oh
		fd = ff
		fe = fg
		of = co
		goto jS
	}
	fh = ff
	fi = co
	fj = fg
bn:
	if fj == 0 {
		goto jU
	}
	Ax = int32(*(*uint8)(unsafe.Add(a, uint32(fi)+uint32(_consts[51]))))
	Ay = int32(*(*uint8)(unsafe.Add(a, uint32(fh))))
	Az = int32(*(*uint8)(unsafe.Add(a, uint32(Ay)+uint32(_consts[51]))))
	cp = base.B2i32(Ax == Az)
ao:
	if cp == 0 {
		cr = a0
		goto ap
	}
	oi = *(*int32)(unsafe.Add(a, uint32(aZ)))
	AA = int32(*(*uint8)(unsafe.Add(a, uint32(oi)+10)))
	if AA&254 != 58 {
		cr = a0
		goto ap
	}
	AB = m.G0
	F = AB - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = oi
	oj = 1
	AC = Fn22198(m, F+12, F+4, 9159633)
	a = m.M
	if AC != 0 {
		cq = oj
		goto bo
	}
	AD = Fn22188(m, F+12, 58)
	a = m.M
	if AD != 0 {
		goto jV
	}
jW:
	ok = F + 4
	AF = Fn22198(m, F+12, ok, 9352412)
	a = m.M
	Fn22199(m, ok)
	a = m.M
	AG = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cq = base.B2i32(AG == 0)
bo:
	m.G0 = F + 16
	if (cq|a0)&1 != 0 {
		goto jX
	}
	AH = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = AH
	ol = Fn22171(m, b+428, 9351435, b+208)
	a = m.M
	AI = m.ExcPending
	if AI != 0 {
		goto a
	}
	if ol != 0 {
		e = ol
		f = b
		goto c
	}
	cr = 0
ap:
	om = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if om != 0 {
		aZ = om
		a0 = cr
		goto jP
	}
	goto b
jY:
	cm = nT
	goto R
T:
	n5 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if n5 != 0 {
		aY = n5
		goto eC
	}
	goto jY
eD:
	cl = base.B2i32(cj|eX == 0) & 1
	goto S
eE:
	e4 = eX
	e5 = eY
	e6 = nV
	goto aQ
eG:
	cl = 0
	goto S
eH:
	cl = 1
	goto S
eI:
	Af = Fn22188(m, E+12, 59)
	a = m.M
	if Af != 0 {
		e7 = n0
		goto aR
	}
	goto eJ
jH:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 9106764
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cm
	n7 = Fn22171(m, b+428, 8559703, b+256)
	a = m.M
	An = m.ExcPending
	if An != 0 {
		goto a
	}
	if n7 != 0 {
		e = n7
		f = b
		goto c
	}
	Ao = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	e8 = Ao
	e9 = 9299655
	goto jI
jJ:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 8868891
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = e9
	n8 = Fn22171(m, b+428, 8559703, b+240)
	a = m.M
	Ap = m.ExcPending
	if Ap != 0 {
		goto a
	}
	if n8 != 0 {
		e = n8
		f = b
		goto c
	}
	Aq = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	n9 = 9299655
	oa = Aq
	goto jK
jL:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 8535949
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = n9
	ob = Fn22171(m, b+428, 8559703, b+224)
	a = m.M
	Ar = m.ExcPending
	if Ar != 0 {
		goto a
	}
	if ob != 0 {
		e = ob
		f = b
		goto c
	}
	goto jM
jN:
	oc = Fn22169(m, b+428, 9352412, 2)
	a = m.M
	At = m.ExcPending
	if At != 0 {
		goto a
	}
	if oc != 0 {
		e = oc
		f = b
		goto c
	}
	goto jO
jQ:
	cp = base.B2i32(cn|fa == 0) & 1
	goto ao
jR:
	fh = fa
	fi = fb
	fj = oe
	goto bn
jT:
	cp = 0
	goto ao
jU:
	cp = 1
	goto ao
jV:
	AE = Fn22188(m, F+12, 59)
	a = m.M
	if AE != 0 {
		cq = oj
		goto bo
	}
	goto jW
jX:
	cr = cq & a0
	goto ap
M:
	ov = Fn21344(m, ag, fl, ct, aA+8)
	a = m.M
	AX = m.ExcPending
	if AX != 0 {
		goto a
	}
	if ov != 0 {
		G = ov
		goto i
	}
	AY = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = AY + ct
	AZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	if AZ&544 != 0 {
		goto G
	}
	A0 = Fn21839(m, l0+1112)
	a = m.M
	if A0 != 0 {
		goto G
	}
	cu = 0
	fm = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if fm == cu {
		a1 = cu
		goto H
	}
	A1 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if A1 != 0 {
		a1 = cu
		goto H
	}
	ow = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	ox = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	if uint32(ow) < uint32(ox) {
		a1 = cu
		goto H
	}
	if uint32(ox) < uint32(ow) {
		a1 = 1
		goto H
	}
	A2 = *(*int32)(unsafe.Add(a, uint32(fm)+12))
	A3 = *(*int32)(unsafe.Add(a, uint32(fm)+4))
	a1 = base.B2i32(uint32(A3) <= uint32(A2))
H:
	if a1 != 0 {
		goto G
	}
	fn = Fn21351(m, ag, 0, 14751, l0, aA+12)
	a = m.M
	A4 = m.ExcPending
	if A4 != 0 {
		goto a
	}
	if fn == 81 {
		goto G
	}
	if fn != 0 {
		G = fn
		goto i
	}
G:
	oy = Fn21847(m, l0)
	a = m.M
	A5 = m.ExcPending
	if A5 != 0 {
		goto a
	}
	if oy != 81 {
		goto jZ
	}
	oz = 0
j0:
	G = oz
	goto i
aD:
	if af != 0 {
		ct = af
		fl = cs
		goto M
	}
	G = 0
	goto i
cx:
	or = 1
	goto cy
cz:
	ct = ou
	fl = ot + cs
	goto M
jZ:
	oz = oy
	goto j0
}
func Fn24399(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var mQ, Bh, Bi, Bj, mR, Bk, gs, gt, b, gu, d, gv, mS, mT, Bl, mU int32
	var Bm, mV, af, gw, Bn, gx, mW, Bo, mX, Bp, Q, Bq, mY, gy, cx, Br int32
	var gz, gA, gB, cy, gC, mZ, m0, Bs, m1, Bt, aq, gD, Bu, gE, m2, aI int32
	var gF, Bv, gG, gH, ar, j, as, m3, Bw, gI, cz, m4, m5, gJ, m6, aJ int32
	var Bx, m7, By, gK, gL, m8, m9, gM, na, gN, nb, nc, nd, ne, nf, aK int32
	var at, Z, gO, Bz, gP, gQ, BA, ng, BB, au, gR, BC, gS, nh, aL, gT int32
	var ni, cA, nj, gU, gV, nk, cB, gW, nl, BD, nm, BE, av, gX, BF, gY int32
	var nn, ag, no, BG, gZ, np, cC, nq, g0, T, cD, aw, g1, g2, g3, cE int32
	var BH, g4, nr, BI, cF, g5, BJ, g6, g7, cG, g8, ns, g9, nt, BK, nu int32
	var BL, nv, BM, ha, hb, BN, hc, hd, he, BO, s, k, R, nw, nx, ny int32
	var BP, BQ, BR, cH, cI, aM, aN, cJ, BS, hf, nz, BT, nA, BU, nB, cK int32
	var nC, nD, nE, nF, nG, aO, BV, hg, hh, hi, nH, nI, BW, nJ, BX, nK int32
	var cL, nL, nM, BY, BZ, B0, hj, nN, B1, nO, B2, nP, B3, f, B4, B5 int32
	var cM, B6, cN, B7, hk, nQ, B8, nR, B9, Ca, hl, hm, hn, Cb, ho, Cc int32
	var nS, Cd, Ce, Cf, nT, Cg, nU, hp, Ch, hq, nV, Ci, Cj, nW, Ck, nX int32
	var Cl, Cm, nY, Cn, Co, Cp, nZ, hr, t, Cq, hs, Cr, cO, n0, n1, n2 int32
	var n3, Cs, n4, Ct, n5, ht, Cu, hu, n6, Cv, n7, Cw, cP, Cx, Cy, Cz int32
	var CA, CB, CC, CD, CE, hv, u, n8, hw, CF, cQ, n9, oa, ob, oc, CG int32
	var od, CH, oe, hx, CI, hy, of, CJ, og, CK, cR, CL, CM, CN, CO, CP int32
	var CQ, CR, CS, CT, CU, CV, cS, cT, aP, aQ, cU, CW, hz, oh, CX, oi int32
	var CY, oj, cV, ok, ol, om, on, oo, aR, CZ, hA, hB, hC, op, oq, C0 int32
	var or, C1, os, cW, ot, ou, C2, C3, C4, C5, C6, C7, C8, cX, C9, Da int32
	var ov, Db, Dc, ow, ox, Dd, De, Df, Dg, Dh, cY, cZ, aS, aT, c0, Di int32
	var hD, oy, Dj, oz, Dk, oA, c1, oB, oC, oD, oE, oF, aU, Dl, hE, hF int32
	var hG, oG, oH, Dm, oI, Dn, oJ, c2, oK, oL, Do, Dp, Dq, Dr, ah, Ds int32
	var Dt, aV, aW, c3, c4, Du, hH, ai, Dv, oM, oN, Dw, hI, c5, hJ, c6 int32
	var oO, oP, oQ, aX, Dx, Dy, Dz, aY, DA, g, hK, hL, ax, DB, DC, c7 int32
	var DD, hM, hN, DE, oR, oS, DF, DG, aZ, DH, DI, c8, DJ, hO, hP, DK int32
	var oT, DL, hQ, oU, DM, DN, c9, DO, hR, oV, DP, hS, hT, DQ, hU, aj int32
	var oW, a0, oX, da, oY, DR, hV, hW, DS, hX, ak, oZ, a1, o0, o1, DT int32
	var DU, DV, DW, o2, DX, DY, DZ, D0, D1, D2, D3, db, dc, a2, a3, dd int32
	var D4, hY, o3, D5, o4, D6, o5, de, o6, o7, o8, o9, pa, a4, D7, hZ int32
	var h0, h1, pb, pc, D8, pd, D9, pe, df, pf, pg, Ea, Eb, ph, Ec, Ed int32
	var Ee, Ef, Eg, dg, dh, a5, a6, di, Eh, h2, pi, Ei, pj, Ej, pk, dj int32
	var pl, pm, pn, po, pp, a7, Ek, h3, h4, h5, pq, pr, El, ps, Em, pt int32
	var dk, pu, pv, En, Eo, Ep, Eq, Er, Es, Et, Eu, Ev, e, pw, px, h6 int32
	var Ew, h7, h8, h9, dl, py, pz, ia, Ex, pA, Ey, ay, ib, Ez, ic, pB int32
	var id, ie, EA, ig, ih, ii, EB, EC, ED, pC, pD, ij, pE, U, EE, pF int32
	var pG, az, dm, EF, ik, il, EG, im, pH, V, pI, pJ, pK, al, W, pL int32
	var EH, EI, EJ, EK, EL, EM, EN, dn, do, a8, a9, dp, EO, in, pM, EP int32
	var pN, EQ, pO, dq, pP, pQ, pR, pS, pT, ba, ER, io, ip, iq, pU, pV int32
	var ES, pW, ET, pX, dr, pY, pZ, EU, EV, p0, EW, EX, p1, p2, p3, EY int32
	var EZ, E0, E1, E2, E3, E4, ds, dt, bb, bc, du, E5, ir, p4, E6, p5 int32
	var E7, p6, dv, p7, p8, p9, qa, qb, bd, E8, is, it, iu, qc, qd, E9 int32
	var qe, Fa, qf, dw, qg, qh, Fb, Fc, qi, qj, Fd, qk, ql, be, dx, Fe int32
	var iv, iw, Ff, qm, Fg, Fh, Fi, Fj, dy, dz, bf, bg, dA, Fk, ix, qn int32
	var Fl, qo, Fm, qp, dB, qq, qr, qs, qt, qu, bh, Fn, iy, iz, iA, qv int32
	var qw, Fo, qx, Fp, qy, dC, qz, qA, Fq, Fr, Fs, Ft, Fu, Fv, Fw, Fx int32
	var dD, dE, bi, bj, dF, Fy, iB, qB, Fz, qC, FA, qD, dG, qE, qF, qG int32
	var qH, qI, bk, FB, iC, iD, iE, qJ, qK, FC, qL, FD, qM, dH, qN, qO int32
	var FE, FF, dI, qP, FG, iF, iG, FH, iH, am, qQ, bl, bm, FI, FJ, FK int32
	var dJ, dK, bn, bo, dL, FL, iI, qR, FM, qS, FN, qT, dM, qU, qV, qW int32
	var qX, qY, bp, FO, iJ, iK, iL, qZ, q0, FP, q1, FQ, q2, dN, q3, q4 int32
	var FR, FS, FT, iM, FU, iN, iO, dO, iP, q5, iQ, q6, FV, q7, FW, q8 int32
	var FX, iR, iS, FY, iT, iU, iV, iW, q9, bq, FZ, F0, F1, F2, F3, F4 int32
	var F5, F6, F7, F8, F9, Ga, ra, Gb, rb, rc, Gc, rd, re, Gd, Ge, Gf int32
	var Gg, Gh, dP, dQ, br, bs, dR, Gi, iX, rf, Gj, rg, Gk, rh, dS, ri int32
	var rj, rk, rl, rm, bt, Gl, iY, iZ, i0, rn, ro, Gm, rp, Gn, rq, dT int32
	var rr, rs, Go, Gp, Gq, Gr, rt, Gs, Gt, Gu, Gv, Gw, dU, dV, bu, bv int32
	var dW, Gx, i1, ru, Gy, rv, Gz, rw, dX, rx, ry, rz, rA, rB, bw, GA int32
	var i2, i3, i4, rC, rD, GB, rE, GC, rF, dY, rG, rH, GD, GE, GF, GG int32
	var GH, GI, rI, GJ, i5, GK, GL, GM, GN, dZ, d0, bx, by, d1, GO, i6 int32
	var rJ, GP, rK, GQ, rL, d2, rM, rN, rO, rP, rQ, bz, GR, i7, i8, i9 int32
	var rR, rS, GS, rT, GT, rU, d3, rV, rW, GU, GV, rX, ja, d4, GW, jb int32
	var bA, rY, jc, d5, GX, rZ, d6, r0, r1, r2, GY, GZ, G1, d7, d8, bB int32
	var bC, d9, G2, jd, r3, G3, r4, G4, r5, ea, r6, r7, r8, r9, sa, bD int32
	var G5, je, jf, jg, sb, sc, G6, sd, G7, se, eb, sf, sg, G8, G9, Ha int32
	var aA, sh, si, Hb, Hc, Hd, sj, He, Hf, c, Hg, Hh, Hi, sk, v, Hj int32
	var Hk, Hl, Hm, Hn, ec, ed, bE, bF, ee, Ho, jh, sl, Hp, sm, Hq, sn int32
	var ef, so, sp, sq, sr, ss, bG, Hr, ji, jj, jk, st, su, Hs, sv, Ht int32
	var sw, eg, sx, sy, Hu, Hv, eh, Hw, jl, sz, Hx, sA, Hy, l, Hz, jm int32
	var HA, ei, sB, sC, jn, P, HB, sD, sE, jo, jp, HC, jq, aa, HD, jr int32
	var sF, js, sG, HE, jt, ej, ju, sH, sI, sJ, bH, HF, sK, jv, HG, sL int32
	var sM, sN, sO, HH, jw, ek, HI, jx, jy, HJ, sP, HK, HL, HM, HN, HO int32
	var HP, HQ, O, HR, i, HS, HT, sQ, sR, jz, sS, S, HU, HV, sT, el int32
	var HW, sU, jA, sV, bI, bJ, jB, HX, sW, jC, HY, sX, em, sY, sZ, jD int32
	var s0, HZ, jE, s1, s2, s3, jF, s4, en, H0, s5, s6, eo, jG, H1, s7 int32
	var s8, jH, jI, H2, jJ, H3, aB, H4, s9, jK, ep, ta, tb, jL, tc, td int32
	var te, jM, tf, jN, jO, H5, H6, H7, H8, H9, Ia, Ib, h, tg, th, jP int32
	var jQ, bK, eq, ti, tj, tk, tl, tm, tn, to, tp, tq, tr, jR, ts, tt int32
	var jS, jT, bL, er, tu, tv, tw, tx, ty, tz, tA, tB, tC, tD, jU, tE int32
	var tF, jV, jW, bM, es, tG, tH, tI, tJ, tK, tL, tM, tN, tO, tP, jX int32
	var tQ, tR, jY, jZ, bN, et, tS, tT, tU, tV, tW, tX, tY, tZ, t0, t1 int32
	var j0, t2, t3, j1, j2, bO, eu, t4, t5, t6, t7, t8, t9, ua, ub, uc int32
	var ud, j3, ue, Ic, uf, ug, j4, j5, bP, ev, uh, ui, uj, uk, ul, um int32
	var un, uo, up, uq, j6, ur, us, an, Id, Ie, If, ew, ex, bQ, bR, ey int32
	var Ig, j7, ut, Ih, uu, Ii, uv, ez, uw, ux, uy, uz, uA, bS, Ij, j8 int32
	var j9, ka, uB, uC, Ik, uD, Il, uE, eA, uF, uG, Im, In, eB, Io, Ip int32
	var Iq, Ir, uH, Is, It, Iu, Iv, Iw, Ix, Iy, Iz, IA, IB, IC, ID, IE int32
	var IF, IG, IH, n, II, uI, IJ, bT, X, IK, kb, bU, eC, bV, eD, IL int32
	var uJ, IM, uK, eE, uL, eF, IN, aC, IO, uM, kc, eG, uN, uO, kd, uP int32
	var uQ, uR, ke, uS, kf, kg, IP, IQ, IR, bW, IS, IT, IU, IV, IW, eH int32
	var eI, bX, bY, eJ, IX, kh, uT, IY, uU, IZ, uV, eK, uW, uX, uY, uZ int32
	var u0, bZ, I0, ki, kj, kk, u1, u2, I1, u3, I2, u4, eL, u5, u6, I3 int32
	var I4, eM, u7, eN, u8, kl, eO, u9, km, va, kn, I5, vb, I6, aD, ko int32
	var I7, kp, vc, ao, vd, I8, kq, ve, eP, vf, kr, ab, eQ, eR, ks, kt int32
	var vg, I9, vh, Ja, Jb, Jc, Jd, eS, eT, b0, b1, eU, Je, ku, vi, Jf int32
	var vj, Jg, vk, eV, vl, vm, vn, vo, vp, b2, Jh, kv, kw, kx, vq, vr int32
	var Ji, vs, Jj, vt, eW, vu, vv, Jk, Jl, eX, Jm, Jn, Jo, eY, eZ, b3 int32
	var b4, e0, Jp, ky, vw, Jq, vx, Jr, vy, e1, vz, vA, vB, vC, vD, b5 int32
	var Js, kz, kA, kB, vE, vF, Jt, vG, Ju, vH, e2, vI, vJ, Jv, Jw, Y int32
	var Jx, o, Jy, kC, Jz, e3, vK, vL, vM, JA, vN, JB, vO, kD, JC, kE int32
	var vP, vQ, JD, vR, JE, JF, vS, JG, vT, JH, JI, JJ, vU, JK, JL, JM int32
	var JN, JO, JP, JQ, kF, w, JR, kG, JS, e4, vV, vW, vX, vY, JT, vZ int32
	var JU, v0, kH, JV, kI, v1, JW, v2, JX, e5, JY, JZ, J0, v3, J1, J2 int32
	var J3, J4, J5, e6, e7, b6, b7, e8, J6, kJ, v4, J7, v5, J8, v6, e9 int32
	var v7, v8, v9, wa, wb, b8, J9, kK, kL, kM, wc, wd, Ka, we, Kb, wf int32
	var fa, wg, wh, Kc, Kd, Ke, Kf, Kg, Kh, Ki, Kj, Kk, p, Kl, kN, Km int32
	var fb, wi, wj, wk, Kn, wl, Ko, wm, kO, Kp, kP, wn, wo, Kq, wp, Kr int32
	var Ks, wq, Kt, wr, Ku, Kv, Kw, aE, ws, wt, Kx, Ky, Kz, wu, KA, KB int32
	var KC, KD, kQ, kR, KE, wv, fc, ww, KF, kS, kT, KG, fd, kU, wx, wy int32
	var wz, wA, wB, wC, ac, wD, KH, KI, wE, KJ, wF, wG, wH, KK, wI, fe int32
	var kV, KL, KM, b9, wJ, KN, KO, KP, wK, KQ, KR, q, KS, kW, KT, ff int32
	var wL, wM, wN, KU, wO, KV, wP, kX, KW, kY, wQ, wR, KX, wS, KY, KZ int32
	var wT, K0, K1, wU, K2, K3, K4, wV, K5, kZ, wW, K6, wX, k0, wY, k1 int32
	var k2, K7, K8, wZ, K9, La, Lb, r, Lc, k3, Ld, fg, w0, w1, w2, Le int32
	var w3, Lf, w4, k4, Lg, k5, w5, w6, Lh, w7, Li, Lj, w8, Lk, w9, Ll int32
	var Lm, Ln, k6, x, Lo, k7, Lp, fh, xa, xb, xc, xd, Lq, xe, Lr, xf int32
	var k8, Ls, k9, xg, Lt, xh, Lu, fi, Lv, Lw, Lx, la, y, Ly, lb, Lz int32
	var fj, xi, xj, xk, xl, LA, xm, LB, xn, lc, LC, ld, xo, LD, xp, LE int32
	var fk, LF, LG, LH, xq, fl, LI, LJ, le, LK, LL, LM, lf, z, LN, lg int32
	var LO, fm, xr, xs, xt, xu, LP, xv, LQ, xw, lh, LR, li, xx, LS, xy int32
	var LT, fn, LU, LV, LW, lj, A, LX, lk, LY, fo, xz, xA, xB, xC, LZ int32
	var xD, L0, xE, ll, L2, lm, xF, L3, xG, L4, fp, L6, L8, Ma, ln, B int32
	var Mb, lo, Mc, fq, xH, xI, xJ, xK, Md, xL, Me, xM, lp, Mf, lq, xN int32
	var Mg, xO, Mh, fr, Mi, Mj, Mk, lr, C, Ml, ls, Mm, fs, xP, xQ, xR int32
	var xS, Mn, xT, Mo, xU, lt, Mp, lu, xV, Mq, xW, Mr, ft, Ms, Mt, Mu int32
	var lv, D, Mv, lw, Mw, fu, xX, xY, xZ, x0, Mx, x1, My, x2, lx, Mz int32
	var ly, x3, MA, x4, MB, fv, MC, MD, ME, ap, lz, MF, MG, x5, fw, ca int32
	var fx, x6, MH, MI, x7, x8, x9, MJ, ya, MK, fy, ML, lA, E, MM, lB int32
	var MN, fz, yb, yc, yd, ye, MO, yf, MP, yg, lC, MQ, lD, yh, MR, yi int32
	var MS, fA, MT, MU, MV, lE, F, MW, lF, MX, fB, yj, yk, yl, ym, MY int32
	var yn, MZ, yo, lG, M0, lH, yp, M1, yq, M2, fC, M3, M4, M5, lI, G int32
	var M6, lJ, M7, fD, yr, ys, yt, yu, M8, yv, M9, yw, lK, Na, lL, yx int32
	var Nb, yy, Nc, fE, Nd, Ne, Nf, lM, H, Ng, lN, Nh, fF, yz, yA, yB int32
	var yC, Ni, yD, Nj, yE, lO, Nk, lP, yF, Nl, yG, Nm, fG, Nn, No, Np int32
	var lQ, cb, Nq, yH, lR, lS, I, Nr, lT, Ns, fH, yI, yJ, yK, yL, Nt int32
	var yM, Nu, yN, lU, Nv, lV, yO, Nw, yP, Nx, fI, Ny, Nz, NA, yQ, NB int32
	var aF, yR, yS, NC, ND, NE, yT, lW, J, NF, lX, NG, fJ, yU, yV, yW int32
	var yX, NH, yY, NI, yZ, lY, NJ, lZ, y0, NK, y1, NL, fK, NM, NN, NO int32
	var y2, NP, aG, y3, y4, NQ, NR, NS, y5, l3, K, NT, l4, NU, fL, y6 int32
	var y7, y8, y9, NV, za, NW, zb, l5, NX, l6, zc, NY, zd, NZ, fM, N0 int32
	var N1, N2, ze, N3, aH, zf, zg, N4, N5, N6, zh, l7, L, N7, l8, N8 int32
	var fN, zi, zj, zk, zl, N9, zm, Oa, zn, l9, Ob, ma, zo, Oc, zp, Od int32
	var fO, Oe, Of, Og, Oh, Oi, Oj, Ok, Ol, fP, fQ, cc, cd, fR, Om, mb int32
	var zq, On, zr, Oo, zs, fS, zt, zu, zv, zw, zx, ce, Op, mc, md, me int32
	var zy, zz, Oq, zA, Or, zB, fT, zC, zD, Os, Ot, mf, N, Ou, mg, Ov int32
	var fU, zE, zF, zG, zH, Ow, zI, Ox, zJ, mh, Oy, mi, zK, Oz, zL, OA int32
	var fV, OB, OC, OD, zM, OE, OF, OG, OH, OI, OJ, OK, OL, OM, ON, fW int32
	var fX, cf, cg, fY, OO, mj, zN, OP, zO, OQ, zP, fZ, zQ, zR, zS, zT int32
	var zU, ch, OR, mk, ml, mm, zV, zW, OS, zX, OT, zY, f0, zZ, z0, OU int32
	var OV, OW, OX, OY, OZ, O0, O1, f1, f2, ci, cj, f3, O2, mn, z1, O3 int32
	var z2, O4, z3, f4, z4, z5, z6, z7, z8, ck, O5, mo, mp, mq, z9, Aa int32
	var O6, Ab, O7, Ac, f5, Ad, Ae, O8, O9, Pa, mr, Af, Pb, Pc, Ag, Pd int32
	var Pe, Pf, Pg, Ah, Ph, Pi, f6, Ai, Pj, Pk, Pl, Pm, Pn, Po, Pp, Pq int32
	var Pr, f7, f8, cl, cm, f9, Ps, ms, Aj, Pt, Ak, Pu, Al, ga, Am, An int32
	var Ao, Ap, Aq, cn, Pv, mt, mu, mv, Ar, As, Pw, At, Px, Au, gb, Av int32
	var Aw, Py, Pz, mw, PA, PB, gc, gd, co, cp, ge, PC, mx, Ax, PD, Ay int32
	var PE, Az, gf, AA, AB, AC, AD, AE, cq, PF, my, mz, mA, AF, AG, PG int32
	var AH, PH, AI, gg, AJ, AK, PI, PJ, PK, PL, PM, PN, AL, mB, PO, PP int32
	var PQ, PR, PS, PT, gh, gi, cr, cs, gj, PU, mC, AM, PV, AN, PW, AO int32
	var gk, AP, AQ, AR, AS, AT, ct, PX, mD, mE, mF, AU, AV, PY, AW, PZ int32
	var AX, gl, AY, AZ, P0, P1, P2, P3, P4, P5, A0, P6, P7, P8, P9, Qa int32
	var Qb, Qc, Qd, Qe, Qf, Qg, Qh, Qi, Qj, Qk, Ql, Qm, Qn, Qo, Qp, Qq int32
	var gm, gn, cu, cv, gp, Qr, mG, A1, Qs, A2, Qt, A3, gq, A4, A5, A6 int32
	var A7, A8, cw, Qu, mH, mI, mJ, A9, Ba, Qv, Bb, Qw, Bc, gr, Bd, Be int32
	var Qx, Qy, Qz, QA, ad, ae, QB, QC, mK, Bf, mL, mM, QD, mN, mO, QE int32
	var mP, QF, QG, Bg, QH int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Ce, Ci, Co, Cx, CD, CL, CR, C7, C9, Dq, DF, Ep, Er, Et, E1, Gq
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Gs, GF, GH, HL, HO, H5, H7, H9, ID, IF, IP, IS, JH, JO, JY, Ke
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Kg, Ki, Ku, KA, KL, K2, K9, Ll, Lv, LF, LK, LU, L6, Mi, Ms, MC
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = MT, M3, Nd, Nn, Ny, NM, N0, Oe, OB, OE, Pd, Pl, P6, Qk, Qm, Qz
	mQ = 0
	Bh = m.G0
	m.G0 = Bh - 32
	Bi = m.G0
	if Bi < mQ {
		goto b4
	}
	Bj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < Bj {
		goto l
	}
	mR = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = mR
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	Bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gs = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if gs < mR {
		goto b5
	}
	gt = gs >> 5
b6:
	if gt <= 0 {
		goto l
	}
	b = l0
	gu = l1
	d = l2
	gv = mQ
	mS = gt
	mT = gs
b7:
	if uint32(gv) < uint32(mS) {
		goto b8
	}
	mV = 65535
b9:
	af = mV & 65535
	gw = 0
	if af < gw {
		gx = gw
		goto at
	}
	if uint32(af) <= 255 {
		goto ca
	}
	if 27 < uint32(af-8206) {
		gx = gw
		goto at
	}
	gx = base.B2i32(uint32(af-8232) < 4294967272)
at:
	mW = gx
cb:
	if mW != 0 {
		goto cc
	}
	switch af - 33 {
	case 0:
		goto cd
	case 1, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30:
		goto ce
	case 2:
		goto cf
	case 5:
		goto cg
	case 31:
		goto ch
	default:
	}
	if af == 91 {
		goto ci
	}
ce:
	GY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < GY {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8465997
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	GZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if GZ == 0 {
		goto l
	}
	G1 = m.G0
	d7 = G1 - 16
	m.G0 = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d8 != 0 {
		goto cj
	}
ck:
	m.G0 = d7 + 16
	ad = b
	ae = d
i:
	QB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 0 < QB {
		goto l
	}
	QC = *(*int32)(unsafe.Add(a, uint32(ad)+36))
	mK = ad
	Bf = ae
	mL = QC
cl:
	mM = *(*int32)(unsafe.Add(a, uint32(mK)+8))
	QD = *(*int32)(unsafe.Add(a, uint32(mM)+8))
	mN = int32(*(*int16)(unsafe.Add(a, uint32(mM)+4)))
	if mN < 0 {
		goto cm
	}
	mO = mN >> 5
cn:
	if mL < mO {
		b = mK
		gu = mM
		d = Bf
		gv = mL
		mS = mO
		mT = mN
		goto b7
	}
l:
	QE = m.G0
	m.G0 = QE + 32
	return
b4:
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	gt = Bk
	goto b6
b8:
	Bl = *(*int32)(unsafe.Add(a, uint32(gu)+16))
	if mT&2 != 0 {
		goto co
	}
	mU = Bl
cp:
	Bm = int32(*(*uint16)(unsafe.Add(a, uint32(gv<<1+mU))))
	mV = Bm
	goto b9
co:
	mU = gu + 6
	goto cp
ca:
	Bn = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[66]))))
	mW = int32(uint32(Bn)>>2) & 1
	goto cb
cc:
	Bo = *(*int32)(unsafe.Add(a, uint32(b)+36))
	mX = Bo + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mX
	mK = b
	Bf = d
	mL = mX
	goto cl
ci:
	Hf = m.G0
	c = Hf - 768
	m.G0 = c
	Hg = *(*int32)(unsafe.Add(a, uint32(d)))
	if Hg <= 0 {
		goto cq
	}
cr:
	m.G0 = c + 768
	ad = b
	ae = d
	goto i
ch:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	sh = 2048
	si = 0
	Hb = *(*int32)(unsafe.Add(a, uint32(d)))
	if Hb <= si {
		goto cs
	}
s:
	He = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = He + 1
	ad = b
	ae = d
	goto i
cd:
	Ha = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Ha + 1
	ad = b
	ae = d
	goto i
cf:
	rX = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ja = rX + 1
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	GW = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	jb = int32(*(*int16)(unsafe.Add(a, uint32(d4)+4)))
	if jb < 0 {
		goto ct
	}
	bA = jb >> 5
cu:
	if ja < bA {
		goto cv
	}
	r2 = ja
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r2
	ad = b
	ae = d
	goto i
cg:
	Bp = m.G0
	Q = Bp + -64
	m.G0 = Q
	Bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < Bq {
		goto cx
	}
	mY = *(*int32)(unsafe.Add(a, uint32(b)+36))
	gy = mY + 1
	cx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Br = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	gz = int32(*(*int16)(unsafe.Add(a, uint32(cx)+4)))
	if gz < 0 {
		goto cy
	}
	gA = gz >> 5
cz:
	if gA <= gy {
		ar = cx
		j = gy
		goto au
	}
	gB = cx
	cy = gy
	gC = mY<<1 + 2
	mZ = gA
	m0 = gz
cA:
	if uint32(cy) < uint32(mZ) {
		goto cB
	}
	aq = 65535
cC:
	gD = 0
	if aq < gD {
		gE = gD
		goto av
	}
	if uint32(aq) <= 255 {
		goto cD
	}
	if 27 < uint32(aq-8206) {
		gE = gD
		goto av
	}
	gE = base.B2i32(uint32(aq-8232) < 4294967272)
av:
	m2 = gE
cE:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if m2 == 0 {
		ar = aI
		j = cy
		goto au
	}
	gF = cy + 1
	Bv = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	gG = int32(*(*int16)(unsafe.Add(a, uint32(aI)+4)))
	if gG < 0 {
		goto cF
	}
	gH = gG >> 5
cG:
	if gF < gH {
		gB = aI
		cy = gF
		gC = gC + 2
		mZ = gH
		m0 = gG
		goto cA
	}
	ar = aI
	j = gF
au:
	as = 7
	m3 = int32(*(*uint16)(unsafe.Add(a, uint32(ar)+4)))
	if m3&1 != 0 {
		aK = 255
		goto t
	}
	Bw = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	gI = base.I32_extend16_s(m3)
	if gI < 0 {
		goto cH
	}
	cz = gI >> 5
cI:
	if j < cz {
		goto cJ
	}
	m4 = cz
cK:
	m5 = 0
	if m5 <= j {
		goto cL
	}
	gJ = m5
cM:
	m6 = cz - gJ
	if as < m6 {
		goto cN
	}
	aJ = m6
cO:
	Bx = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	m7 = 23933776
	By = base.B2i32(aJ < as)
	gK = base.B2i32(as < aJ) - By
	if aJ < as {
		goto cP
	}
	gL = as
cQ:
	if gL <= 0 {
		aK = gK
		goto t
	}
	if gI&2 != 0 {
		goto cR
	}
	m8 = Bx
cS:
	m9 = gJ<<1 + m8
	if m9 == m7 {
		aK = gK
		goto t
	}
	gM = m9
	na = gL + 1
	gN = m7
cT:
	nb = int32(*(*uint16)(unsafe.Add(a, uint32(gM))))
	nc = int32(*(*uint16)(unsafe.Add(a, uint32(gN))))
	if nb == nc {
		goto cU
	}
	aK = int32(uint32(nb-nc)>>15) | 1
t:
	at = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Z = 15
	if base.I32_extend8_s(aK) != 0 {
		s = at
		k = j
		R = Z
		goto e
	}
	gO = j + 7
	Bz = *(*int32)(unsafe.Add(a, uint32(at)+8))
	gP = int32(*(*int16)(unsafe.Add(a, uint32(at)+4)))
	if gP < 0 {
		goto cV
	}
	gQ = gP >> 5
cW:
	if gQ <= gO {
		s = at
		k = j
		R = Z
		goto e
	}
	if uint32(gO) < uint32(gQ) {
		goto cX
	}
	au = 65535
cY:
	gR = 0
	if au < gR {
		gS = gR
		goto aw
	}
	if uint32(au) <= 255 {
		goto cZ
	}
	if 27 < uint32(au-8206) {
		gS = gR
		goto aw
	}
	gS = base.B2i32(uint32(au-8232) < 4294967272)
aw:
	nh = gS
c0:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if nh == 0 {
		s = aL
		k = j
		R = Z
		goto e
	}
	gT = j + 8
	ni = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	cA = int32(*(*int16)(unsafe.Add(a, uint32(aL)+4)))
	nj = cA >> 5
	if cA < 0 {
		goto c1
	}
	gU = nj
c2:
	if gU <= gT {
		T = aL
		cD = cA
		aw = gT
		g1 = ni
		g2 = nj
		goto ax
	}
	gV = aL
	nk = cA
	cB = gT
	gW = j<<1 + 16
	nl = gU
c3:
	if uint32(cB) < uint32(nl) {
		goto c4
	}
	av = 65535
c5:
	gX = 0
	if av < gX {
		gY = gX
		goto ay
	}
	if uint32(av) <= 255 {
		goto c6
	}
	if 27 < uint32(av-8206) {
		gY = gX
		goto ay
	}
	gY = base.B2i32(uint32(av-8232) < 4294967272)
ay:
	nn = gY
c7:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if nn == 0 {
		goto c8
	}
	gZ = cB + 1
	np = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	cC = int32(*(*int16)(unsafe.Add(a, uint32(ag)+4)))
	nq = cC >> 5
	if cC < 0 {
		goto c9
	}
	g0 = nq
da:
	if gZ < g0 {
		gV = ag
		nk = cC
		cB = gZ
		gW = gW + 2
		nl = g0
		goto c3
	}
	T = ag
	cD = cC
	aw = gZ
	g1 = np
	g2 = nq
ax:
	g3 = aw + 1
	if cD < 0 {
		goto db
	}
	cE = g2
dc:
	if cE <= g3 {
		s = T
		k = j
		R = Z
		goto e
	}
	if uint32(cE) <= uint32(aw) {
		s = T
		k = j
		R = Z
		goto e
	}
	if uint32(cE) <= uint32(g3) {
		s = T
		k = j
		R = Z
		goto e
	}
	BH = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if cD&2 != 0 {
		goto dd
	}
	g4 = BH
de:
	nr = int32(*(*uint16)(unsafe.Add(a, uint32(g4+aw<<1))))
	if 2 < uint32((nr-49)&65535) {
		s = T
		k = j
		R = Z
		goto e
	}
	BI = int32(*(*uint16)(unsafe.Add(a, uint32(g4+g3<<1))))
	if BI != 93 {
		s = T
		k = j
		R = Z
		goto e
	}
	cF = aw + 2
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	BJ = *(*int32)(unsafe.Add(a, uint32(g5)+8))
	g6 = int32(*(*int16)(unsafe.Add(a, uint32(g5)+4)))
	if g6 < 0 {
		goto df
	}
	g7 = g6 >> 5
dg:
	if g7 <= cF {
		he = cF
		goto az
	}
	cG = cF
	g8 = g5
	ns = g6
	g9 = cF << 1
	nt = g7
dh:
	if uint32(cG) < uint32(nt) {
		goto di
	}
	nv = 65535
dj:
	BM = Fn25773(m, nv)
	a = m.M
	if BM == 0 {
		he = cG
		goto az
	}
	ha = cG + 1
	hb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	BN = *(*int32)(unsafe.Add(a, uint32(hb)+8))
	hc = int32(*(*int16)(unsafe.Add(a, uint32(hb)+4)))
	if hc < 0 {
		goto dk
	}
	hd = hc >> 5
dl:
	if ha < hd {
		cG = ha
		g8 = hb
		ns = hc
		g9 = g9 + 2
		nt = hd
		goto dh
	}
	he = ha
az:
	BO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = BO
	k = he
	R = nr - 49
e:
	nw = *(*int32)(unsafe.Add(a, uint32(s)+8))
	nx = int32(*(*int16)(unsafe.Add(a, uint32(s)+4)))
	if nx < 0 {
		goto dm
	}
	ny = nx >> 5
dn:
	if ny <= k {
		goto do
	}
	B0 = 2
	*(*uint16)(unsafe.Add(a, uint32(Q)+4)) = uint16(B0)
	*(*int32)(unsafe.Add(a, uint32(Q))) = 24309316
	hj = int32(*(*int16)(unsafe.Add(a, uint32(s)+4)))
	if hj < 0 {
		goto dp
	}
	nN = hj >> 5
dq:
	if uint32(nN) <= uint32(k) {
		goto aA
	}
	B1 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if hj&2 != 0 {
		goto dr
	}
	nO = B1
ds:
	B2 = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1+nO))))
	if B2 != 91 {
		goto aA
	}
	nP = 0
	B3 = m.G0
	f = B3 - 144
	m.G0 = f
	B4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if B4 <= nP {
		goto dt
	}
	ov = nP
du:
	m.G0 = f + 144
	ow = ov
dv:
	ox = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Dd = *(*int32)(unsafe.Add(a, uint32(ox)))
	De = *(*int32)(unsafe.Add(a, uint32(Dd)+12))
	m.T0[De].(func(*base.Module, int32, int32, int32, int32, int32))(m, ox, R, Q, b+24, d)
	a = m.M
	Df = m.ExcPending
	if Df != 0 {
		goto a
	}
	Dg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < Dg {
		goto dw
	}
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ow
	Dq = Fn26714(m, Q)
	a = m.M
	Dr = m.ExcPending
	if Dr != 0 {
		goto a
	}
	ah = R
u:
	m.G0 = Q - -64
	Ds = Fn24401(m, b, d)
	a = m.M
	Dt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < Dt {
		goto g
	}
	aV = Ds
	aW = 1
dy:
	if aV < 0 {
		goto dz
	}
	aX = aV & 15
	if 14 < ah {
		goto G
	}
	if aW != 0 {
		goto dA
	}
	if ah <= aX {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8662838
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	Dy = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Dy != 0 {
		goto H
	}
g:
	ad = b
	ae = d
	goto i
cx:
	ah = -1
	goto u
cy:
	gA = Br
	goto cz
cB:
	Bs = *(*int32)(unsafe.Add(a, uint32(gB)+16))
	if m0&2 != 0 {
		goto dB
	}
	m1 = Bs
dC:
	Bt = int32(*(*uint16)(unsafe.Add(a, uint32(m1+gC))))
	aq = Bt
	goto cC
dB:
	m1 = gB + 6
	goto dC
cD:
	Bu = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[66]))))
	m2 = int32(uint32(Bu)>>2) & 1
	goto cE
cF:
	gH = Bv
	goto cG
cH:
	cz = Bw
	goto cI
cJ:
	m4 = j
	goto cK
cL:
	gJ = m4
	goto cM
cN:
	aJ = as
	goto cO
cP:
	gL = aJ
	goto cQ
cR:
	m8 = ar + 6
	goto cS
cU:
	nd = 2
	ne = 1
	nf = na - ne
	if ne < nf {
		gM = gM + nd
		na = nf
		gN = gN + nd
		goto cT
	}
	aK = gK
	goto t
cV:
	gQ = Bz
	goto cW
cX:
	BA = *(*int32)(unsafe.Add(a, uint32(at)+16))
	if gP&2 != 0 {
		goto dD
	}
	ng = BA
dE:
	BB = int32(*(*uint16)(unsafe.Add(a, uint32(gO<<1+ng))))
	au = BB
	goto cY
dD:
	ng = at + 6
	goto dE
cZ:
	BC = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[66]))))
	nh = int32(uint32(BC)>>2) & 1
	goto c0
c1:
	gU = ni
	goto c2
c4:
	BD = *(*int32)(unsafe.Add(a, uint32(gV)+16))
	if nk&2 != 0 {
		goto dF
	}
	nm = BD
dG:
	BE = int32(*(*uint16)(unsafe.Add(a, uint32(nm+gW))))
	av = BE
	goto c5
dF:
	nm = gV + 6
	goto dG
c6:
	BF = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[66]))))
	nn = int32(uint32(BF)>>2) & 1
	goto c7
c8:
	no = int32(*(*int16)(unsafe.Add(a, uint32(ag)+4)))
	BG = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	T = ag
	cD = no
	aw = cB
	g1 = BG
	g2 = no >> 5
	goto ax
c9:
	g0 = np
	goto da
db:
	cE = g1
	goto dc
dd:
	g4 = T + 6
	goto de
df:
	g7 = BJ
	goto dg
di:
	BK = *(*int32)(unsafe.Add(a, uint32(g8)+16))
	if ns&2 != 0 {
		goto dH
	}
	nu = BK
dI:
	BL = int32(*(*uint16)(unsafe.Add(a, uint32(nu+g9))))
	nv = BL
	goto dj
dH:
	nu = g8 + 6
	goto dI
dk:
	hd = BN
	goto dl
dm:
	ny = nw
	goto dn
do:
	BP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < BP {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8649182
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	BQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if BQ == 0 {
		goto dK
	}
	BR = m.G0
	cH = BR - 16
	m.G0 = cH
	cI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cI != 0 {
		goto dL
	}
dM:
	m.G0 = cH + 16
	ah = -1
	goto u
dJ:
	ah = -1
	goto u
dK:
	ah = -1
	goto u
dL:
	*(*int32)(unsafe.Add(a, uint32(cI))) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aM < 16 {
		cK = 0
		goto aB
	}
	cJ = aM - 15
	BS = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	hf = int32(*(*int16)(unsafe.Add(a, uint32(aN)+4)))
	if hf < 0 {
		goto dN
	}
	nz = hf >> 5
dO:
	if uint32(nz) <= uint32(cJ) {
		cK = cJ
		goto aB
	}
	BT = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	if hf&2 != 0 {
		goto dP
	}
	nA = BT
dQ:
	BU = int32(*(*uint16)(unsafe.Add(a, uint32(cJ<<1+nA))))
	if BU&64512 == 56320 {
		goto dR
	}
	nB = cJ
dS:
	cK = nB
aB:
	nC = aM - cK
	nD = 8
	nE = cI + nD
	Fn26735(m, aN, cK, nC, nE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = nE
	nF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	nG = 0
	*(*uint16)(unsafe.Add(a, uint32(nF+nC<<1+nD))) = uint16(nG)
	aO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	BV = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	hg = int32(*(*int16)(unsafe.Add(a, uint32(aO)+4)))
	if hg < nG {
		goto dT
	}
	hh = hg >> 5
dU:
	hi = *(*int32)(unsafe.Add(a, uint32(b)+36))
	nH = hh - hi
	if nH < 16 {
		cL = nH
		goto aC
	}
	nI = hi + 14
	if uint32(hh) <= uint32(nI) {
		cL = 15
		goto aC
	}
	BW = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	if hg&2 != 0 {
		goto dV
	}
	nJ = BW
dW:
	BX = int32(*(*uint16)(unsafe.Add(a, uint32(nI<<1+nJ))))
	if BX&64512 == 55296 {
		goto dX
	}
	nK = 15
dY:
	cL = nK
aC:
	nL = 40
	nM = nF + nL
	Fn26735(m, aO, hi, cL, nM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cH)+8)) = nM
	BY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	BZ = 0
	*(*uint16)(unsafe.Add(a, uint32(BY+cL<<1+nL))) = uint16(BZ)
	goto dM
dN:
	nz = BS
	goto dO
dP:
	nA = aN + 6
	goto dQ
dR:
	nB = aM - 14
	goto dS
dT:
	hh = BV
	goto dU
dV:
	nJ = aO + 6
	goto dW
dX:
	nK = 14
	goto dY
aA:
	Db = Fn24405(m, b, k, Q, d)
	a = m.M
	Dc = m.ExcPending
	if Dc != 0 {
		goto a
	}
	ow = Db
	goto dv
dp:
	nN = nw
	goto dq
dr:
	nO = s + 6
	goto ds
dt:
	B5 = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+84)) = uint16(B5)
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = 24309316
	cM = Fn24402(m, b, k+1, f+80)
	a = m.M
	B6 = m.ExcPending
	if B6 != 0 {
		goto a
	}
	if cM <= k {
		goto m
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B7 = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	hk = int32(*(*int16)(unsafe.Add(a, uint32(cN)+4)))
	if hk < 0 {
		goto dZ
	}
	nQ = hk >> 5
d0:
	if uint32(nQ) <= uint32(cM) {
		goto m
	}
	B8 = *(*int32)(unsafe.Add(a, uint32(cN)+16))
	if hk&2 != 0 {
		goto d1
	}
	nR = B8
d2:
	B9 = int32(*(*uint16)(unsafe.Add(a, uint32(cM<<1+nR))))
	if B9 != 93 {
		goto m
	}
	Ca = int32(*(*uint16)(unsafe.Add(a, uint32(f)+84)))
	if uint32(Ca) < 32 {
		goto m
	}
	hl = cM + 1
	hm = 23933792
	hn = 0
d3:
	Cb = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = Fn26705(m, f+16, Cb, -1)
	a = m.M
	Cc = m.ExcPending
	if Cc != 0 {
		goto a
	}
	nS = int32(*(*uint16)(unsafe.Add(a, uint32(f)+84)))
	if nS&1 != 0 {
		goto d4
	}
	nT = int32(*(*uint16)(unsafe.Add(a, uint32(f)+20)))
	if nT&1 == 0 {
		goto d5
	}
d6:
	Ci = Fn26714(m, ho)
	a = m.M
	Cj = m.ExcPending
	if Cj != 0 {
		goto a
	}
aD:
	nZ = hn + 1
	if nZ != 14 {
		hm = hm + 4
		hn = nZ
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 23933848
	hr = f + 80
	t = f + 16
	Cq = 8
	*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(Cq)
	*(*int32)(unsafe.Add(a, uint32(t))) = 24309316
	hs = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if hs == 0 {
		goto d7
	}
	cO = Fn26959(m, hs)
	a = m.M
	n0 = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	if cO <= 1023 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = cO
	n1 = n0 | -32
d9:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = hs
	*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(n1)
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = cO + 1
ea:
	n2 = 0
	n3 = int32(*(*uint16)(unsafe.Add(a, uint32(hr)+4)))
	if n3&1 != 0 {
		goto eb
	}
	n4 = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	if n4&1 != 0 {
		cP = n2
		goto I
	}
	Ct = *(*int32)(unsafe.Add(a, uint32(hr)+8))
	n5 = base.I32_extend16_s(n3)
	if n5 < 0 {
		goto ec
	}
	ht = n5 >> 5
ed:
	Cu = *(*int32)(unsafe.Add(a, uint32(t)+8))
	hu = base.I32_extend16_s(n4)
	if hu < 0 {
		goto ee
	}
	n6 = hu >> 5
ef:
	if ht != n6 {
		cP = n2
		goto I
	}
	Cv = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if hu&2 != 0 {
		goto eg
	}
	n7 = Cv
eh:
	Cw = Fn26726(m, hr, n7, ht)
	a = m.M
	cP = base.B2i32(Cw != 0)
I:
	Cx = Fn26714(m, t)
	a = m.M
	Cy = m.ExcPending
	if Cy != 0 {
		goto a
	}
	Cz = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Cz
	if cP&1 != 0 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 23933856
	hv = f + 80
	u = f + 16
	n8 = 8
	*(*uint16)(unsafe.Add(a, uint32(u)+4)) = uint16(n8)
	*(*int32)(unsafe.Add(a, uint32(u))) = 24309316
	hw = *(*int32)(unsafe.Add(a, uint32(f+n8)))
	if hw == 0 {
		goto ej
	}
	cQ = Fn26959(m, hw)
	a = m.M
	n9 = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	if cQ <= 1023 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = cQ
	oa = n9 | -32
el:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = hw
	*(*uint16)(unsafe.Add(a, uint32(u)+4)) = uint16(oa)
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = cQ + 1
em:
	ob = 0
	oc = int32(*(*uint16)(unsafe.Add(a, uint32(hv)+4)))
	if oc&1 != 0 {
		goto en
	}
	od = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	if od&1 != 0 {
		cR = ob
		goto J
	}
	CH = *(*int32)(unsafe.Add(a, uint32(hv)+8))
	oe = base.I32_extend16_s(oc)
	if oe < 0 {
		goto eo
	}
	hx = oe >> 5
ep:
	CI = *(*int32)(unsafe.Add(a, uint32(u)+8))
	hy = base.I32_extend16_s(od)
	if hy < 0 {
		goto eq
	}
	of = hy >> 5
er:
	if hx != of {
		cR = ob
		goto J
	}
	CJ = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if hy&2 != 0 {
		goto es
	}
	og = CJ
et:
	CK = Fn26726(m, hv, og, hx)
	a = m.M
	cR = base.B2i32(CK != 0)
J:
	CL = Fn26714(m, u)
	a = m.M
	CM = m.ExcPending
	if CM != 0 {
		goto a
	}
	CN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = CN
	if cR&1 == 0 {
		goto m
	}
	CO = Fn24407(m, Q, 65534)
	a = m.M
	CP = m.ExcPending
	if CP != 0 {
		goto a
	}
	CQ = 10247
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(CQ)
	CR = Fn26695(m, CO, f+16, 0, 1)
	a = m.M
	CS = m.ExcPending
	if CS != 0 {
		goto a
	}
	cX = hl
K:
	C9 = Fn26714(m, f+80)
	a = m.M
	Da = m.ExcPending
	if Da != 0 {
		goto a
	}
	ov = cX
	goto du
aE:
	C4 = Fn24407(m, Q, 65534)
	a = m.M
	C5 = m.ExcPending
	if C5 != 0 {
		goto a
	}
	C6 = hn | 10240
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(C6)
	C7 = Fn26695(m, C4, f+16, 0, 1)
	a = m.M
	C8 = m.ExcPending
	if C8 != 0 {
		goto a
	}
	cX = hl
	goto K
m:
	CT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < CT {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8649257
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	CU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if CU == 0 {
		goto aF
	}
	CV = m.G0
	cS = CV - 16
	m.G0 = cS
	cT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cT != 0 {
		goto eu
	}
ev:
	m.G0 = cS + 16
aF:
	cX = k
	goto K
a:
	return
dZ:
	nQ = B7
	goto d0
d1:
	nR = cN + 6
	goto d2
d4:
	Cd = int32(*(*uint16)(unsafe.Add(a, uint32(f)+20)))
	Ce = Fn26714(m, ho)
	a = m.M
	Cf = m.ExcPending
	if Cf != 0 {
		goto a
	}
	if Cd&1 == 0 {
		goto aD
	}
	goto aE
ew:
	nW = f + 80
	Ck = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if hq&2 != 0 {
		goto ex
	}
	nX = Ck
ey:
	Cl = *(*int32)(unsafe.Add(a, uint32(nW)+16))
	Cm = int32(*(*uint16)(unsafe.Add(a, uint32(nW)+4)))
	if Cm&2 != 0 {
		goto ez
	}
	nY = Cl
eA:
	Cn = Fn28009(m, nY, nX, hp<<1)
	a = m.M
	Co = Fn26714(m, ho)
	a = m.M
	Cp = m.ExcPending
	if Cp != 0 {
		goto a
	}
	if Cn == 0 {
		goto aE
	}
	goto aD
d5:
	Cg = *(*int32)(unsafe.Add(a, uint32(f)+88))
	nU = base.I32_extend16_s(nS)
	if nU < 0 {
		goto eB
	}
	hp = nU >> 5
eC:
	Ch = *(*int32)(unsafe.Add(a, uint32(f)+24))
	hq = base.I32_extend16_s(nT)
	if hq < 0 {
		goto eD
	}
	nV = hq >> 5
eE:
	if hp == nV {
		goto ew
	}
	goto d6
eB:
	hp = Cg
	goto eC
eD:
	nV = Ch
	goto eE
ex:
	nX = f + 22
	goto ey
ez:
	nY = f + 86
	goto eA
d7:
	Cr = 2
	*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(Cr)
	goto ea
d8:
	n1 = n0&31 | cO<<5
	goto d9
eb:
	Cs = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	cP = Cs
	goto I
ec:
	ht = Ct
	goto ed
ee:
	n6 = Cu
	goto ef
eg:
	n7 = f + 22
	goto eh
ei:
	CA = Fn24407(m, Q, 65534)
	a = m.M
	CB = m.ExcPending
	if CB != 0 {
		goto a
	}
	CC = 10249
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(CC)
	CD = Fn26695(m, CA, f+16, 0, 1)
	a = m.M
	CE = m.ExcPending
	if CE != 0 {
		goto a
	}
	cX = hl
	goto K
ej:
	CF = 2
	*(*uint16)(unsafe.Add(a, uint32(u)+4)) = uint16(CF)
	goto em
ek:
	oa = n9&31 | cQ<<5
	goto el
en:
	CG = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	cR = CG
	goto J
eo:
	hx = CH
	goto ep
eq:
	of = CI
	goto er
es:
	og = f + 22
	goto et
eu:
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aP < 16 {
		cV = 0
		goto aG
	}
	cU = aP - 15
	CW = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	hz = int32(*(*int16)(unsafe.Add(a, uint32(aQ)+4)))
	if hz < 0 {
		goto eF
	}
	oh = hz >> 5
eG:
	if uint32(oh) <= uint32(cU) {
		cV = cU
		goto aG
	}
	CX = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	if hz&2 != 0 {
		goto eH
	}
	oi = CX
eI:
	CY = int32(*(*uint16)(unsafe.Add(a, uint32(cU<<1+oi))))
	if CY&64512 == 56320 {
		goto eJ
	}
	oj = cU
eK:
	cV = oj
aG:
	ok = aP - cV
	ol = 8
	om = cT + ol
	Fn26735(m, aQ, cV, ok, om)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cS)+12)) = om
	on = *(*int32)(unsafe.Add(a, uint32(b)+20))
	oo = 0
	*(*uint16)(unsafe.Add(a, uint32(on+ok<<1+ol))) = uint16(oo)
	aR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	CZ = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	hA = int32(*(*int16)(unsafe.Add(a, uint32(aR)+4)))
	if hA < oo {
		goto eL
	}
	hB = hA >> 5
eM:
	hC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	op = hB - hC
	if op < 16 {
		cW = op
		goto aH
	}
	oq = hC + 14
	if uint32(hB) <= uint32(oq) {
		cW = 15
		goto aH
	}
	C0 = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	if hA&2 != 0 {
		goto eN
	}
	or = C0
eO:
	C1 = int32(*(*uint16)(unsafe.Add(a, uint32(oq<<1+or))))
	if C1&64512 == 55296 {
		goto eP
	}
	os = 15
eQ:
	cW = os
aH:
	ot = 40
	ou = on + ot
	Fn26735(m, aR, hC, cW, ou)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cS)+8)) = ou
	C2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	C3 = 0
	*(*uint16)(unsafe.Add(a, uint32(C2+cW<<1+ot))) = uint16(C3)
	goto ev
eF:
	oh = CW
	goto eG
eH:
	oi = aQ + 6
	goto eI
eJ:
	oj = aP - 14
	goto eK
eL:
	hB = CZ
	goto eM
eN:
	or = aR + 6
	goto eO
eP:
	os = 14
	goto eQ
dw:
	Dh = m.G0
	cY = Dh - 16
	m.G0 = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cZ != 0 {
		goto eR
	}
eS:
	m.G0 = cY + 16
	goto dx
eR:
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aS < 16 {
		c1 = 0
		goto aI
	}
	c0 = aS - 15
	Di = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	hD = int32(*(*int16)(unsafe.Add(a, uint32(aT)+4)))
	if hD < 0 {
		goto eT
	}
	oy = hD >> 5
eU:
	if uint32(oy) <= uint32(c0) {
		c1 = c0
		goto aI
	}
	Dj = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	if hD&2 != 0 {
		goto eV
	}
	oz = Dj
eW:
	Dk = int32(*(*uint16)(unsafe.Add(a, uint32(c0<<1+oz))))
	if Dk&64512 == 56320 {
		goto eX
	}
	oA = c0
eY:
	c1 = oA
aI:
	oB = aS - c1
	oC = 8
	oD = cZ + oC
	Fn26735(m, aT, c1, oB, oD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cY)+12)) = oD
	oE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	oF = 0
	*(*uint16)(unsafe.Add(a, uint32(oE+oB<<1+oC))) = uint16(oF)
	aU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Dl = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	hE = int32(*(*int16)(unsafe.Add(a, uint32(aU)+4)))
	if hE < oF {
		goto eZ
	}
	hF = hE >> 5
e0:
	hG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	oG = hF - hG
	if oG < 16 {
		c2 = oG
		goto aJ
	}
	oH = hG + 14
	if uint32(hF) <= uint32(oH) {
		c2 = 15
		goto aJ
	}
	Dm = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	if hE&2 != 0 {
		goto e1
	}
	oI = Dm
e2:
	Dn = int32(*(*uint16)(unsafe.Add(a, uint32(oH<<1+oI))))
	if Dn&64512 == 55296 {
		goto e3
	}
	oJ = 15
e4:
	c2 = oJ
aJ:
	oK = 40
	oL = oE + oK
	Fn26735(m, aU, hG, c2, oL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cY)+8)) = oL
	Do = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Dp = 0
	*(*uint16)(unsafe.Add(a, uint32(Do+c2<<1+oK))) = uint16(Dp)
	goto eS
eT:
	oy = Di
	goto eU
eV:
	oz = aT + 6
	goto eW
eX:
	oA = aS - 14
	goto eY
eZ:
	hF = Dl
	goto e0
e1:
	oI = aU + 6
	goto e2
e3:
	oJ = 14
	goto e4
H:
	GN = m.G0
	dZ = GN - 16
	m.G0 = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d0 != 0 {
		goto e5
	}
e6:
	m.G0 = dZ + 16
	goto g
e7:
	if aW == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8662892
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	GM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if GM == 0 {
		goto g
	}
	goto H
aK:
	goto e7
L:
	GK = Fn24401(m, b, d)
	a = m.M
	GL = *(*int32)(unsafe.Add(a, uint32(d)))
	if GL <= 0 {
		aV = GK
		aW = i5
		goto dy
	}
	goto g
dz:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Du = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	hH = int32(*(*int16)(unsafe.Add(a, uint32(c4)+4)))
	if hH < 0 {
		goto e8
	}
	ai = hH >> 5
e9:
	if base.B2i32(ai <= c3)|base.B2i32(uint32(ai) <= uint32(c3)) != 0 {
		goto aK
	}
	Dv = *(*int32)(unsafe.Add(a, uint32(c4)+16))
	if hH&2 != 0 {
		goto fa
	}
	oM = Dv
fb:
	oN = c3<<1 + oM
	Dw = int32(*(*uint16)(unsafe.Add(a, uint32(oN))))
	if Dw != 35 {
		goto aK
	}
	hI = c3 + 1
	if hI < ai {
		goto fc
	}
	oQ = hI
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = oQ
	i5 = aW
	goto L
e8:
	ai = Du
	goto e9
fa:
	oM = c4 + 6
	goto fb
fc:
	c5 = hI
	hJ = oN + 2
fe:
	if uint32(c5) < uint32(ai) {
		goto ff
	}
fg:
	oP = c5 + 1
	if ai != oP {
		c5 = oP
		hJ = hJ + 2
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai
	i5 = aW
	goto L
M:
	oQ = c5 + 1
	goto fd
ff:
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(hJ))))
	if int32(1)<<(uint(c6)%32)&13312 != 0 {
		goto fh
	}
	oO = 0
fi:
	if oO != 0 {
		goto M
	}
	if uint32(c6-8232) < 2 {
		goto M
	}
	if c6 == 133 {
		goto M
	}
	goto fg
fh:
	oO = base.B2i32(uint32(c6) <= 13)
	goto fi
G:
	Dz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aY = Dz + int32(uint32(aV)>>8)
	if aV&16 == 0 {
		goto fj
	}
	Ev = m.G0
	e = Ev - 192
	m.G0 = e
	pw = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+132)) = uint16(pw)
	px = 24309316
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = px
	*(*uint16)(unsafe.Add(a, uint32(e)+68)) = uint16(pw)
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = px
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Ew = *(*int32)(unsafe.Add(a, uint32(h6)+8))
	h7 = int32(*(*int16)(unsafe.Add(a, uint32(h6)+4)))
	if h7 < 0 {
		goto fk
	}
	h8 = h7 >> 5
fl:
	if h8 <= aY {
		ii = aY
		goto aL
	}
	h9 = h6
	dl = aY
	py = h7
	pz = h8
	ia = aY << 1
fm:
	if uint32(dl) < uint32(pz) {
		goto fn
	}
	ay = 65535
fo:
	ib = 0
	if ay < ib {
		ic = ib
		goto aM
	}
	if uint32(ay) <= 255 {
		goto fp
	}
	if 27 < uint32(ay-8206) {
		ic = ib
		goto aM
	}
	ic = base.B2i32(uint32(ay-8232) < 4294967272)
aM:
	pB = ic
fq:
	if pB == 0 {
		ii = dl
		goto aL
	}
	id = dl + 1
	ie = *(*int32)(unsafe.Add(a, uint32(b)+8))
	EA = *(*int32)(unsafe.Add(a, uint32(ie)+8))
	ig = int32(*(*int16)(unsafe.Add(a, uint32(ie)+4)))
	if ig < 0 {
		goto fr
	}
	ih = ig >> 5
fs:
	if id < ih {
		h9 = ie
		dl = id
		py = ig
		pz = ih
		ia = ia + 2
		goto fm
	}
	ii = id
aL:
	EB = Fn24406(m, b, ii, e - -64, d)
	a = m.M
	EC = m.ExcPending
	if EC != 0 {
		goto a
	}
	ED = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < ED {
		goto b
	}
	pC = int32(*(*uint16)(unsafe.Add(a, uint32(e)+68)))
	if 32 <= uint32(pC) {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8756738
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	Gv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Gv == 0 {
		goto b
	}
	Gw = m.G0
	dU = Gw - 16
	m.G0 = dU
	dV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if dV != 0 {
		goto fu
	}
fv:
	m.G0 = dU + 16
b:
	GF = Fn26714(m, e - -64)
	a = m.M
	GG = m.ExcPending
	if GG != 0 {
		goto a
	}
	GH = Fn26714(m, e+128)
	a = m.M
	GI = m.ExcPending
	if GI != 0 {
		goto a
	}
	m.G0 = e + 192
fw:
	rI = 0
	GJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if rI < GJ {
		goto g
	}
	i5 = rI
	goto L
dA:
	if aX == ah {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8662784
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	Dx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Dx == 0 {
		goto g
	}
	goto H
fj:
	DA = m.G0
	g = DA - 192
	m.G0 = g
	hK = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+132)) = uint16(hK)
	hL = 24309316
	*(*int32)(unsafe.Add(a, uint32(g)+128)) = hL
	*(*uint16)(unsafe.Add(a, uint32(g)+68)) = uint16(hK)
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = hL
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(hK)
	*(*int32)(unsafe.Add(a, uint32(g))) = hL
	ax = Fn24405(m, b, aY, g - -64, d)
	a = m.M
	DB = m.ExcPending
	if DB != 0 {
		goto a
	}
	DC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < DC {
		goto n
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	DD = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	hM = int32(*(*int16)(unsafe.Add(a, uint32(c7)+4)))
	if hM < 0 {
		goto fx
	}
	hN = hM >> 5
fy:
	if base.B2i32(hN <= ax)|base.B2i32(uint32(hN) <= uint32(ax)) != 0 {
		c9 = ax
		goto N
	}
	DE = *(*int32)(unsafe.Add(a, uint32(c7)+16))
	if hM&2 != 0 {
		goto fz
	}
	oR = DE
fA:
	oS = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<1+oR))))
	if oS == 124 {
		goto fB
	}
	hQ = ax
	oU = oS
fC:
	if oU&65535 != 47 {
		c9 = hQ
		goto N
	}
	DM = Fn24405(m, b, hQ+1, g, d)
	a = m.M
	DN = m.ExcPending
	if DN != 0 {
		goto a
	}
	c9 = DM
N:
	DO = int32(*(*uint16)(unsafe.Add(a, uint32(g)+132)))
	if uint32(DO) < 32 {
		goto aN
	}
	hR = g + 128
	oV = 0
	DP = *(*int32)(unsafe.Add(a, uint32(hR)+8))
	hS = int32(*(*int16)(unsafe.Add(a, uint32(hR)+4)))
	if hS < oV {
		goto fD
	}
	hT = hS >> 5
fE:
	if uint32(hT) <= uint32(oV) {
		a0 = 65535
		goto v
	}
	DQ = *(*int32)(unsafe.Add(a, uint32(hR)+16))
	if hS&2 != 0 {
		goto fF
	}
	hU = DQ
fG:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(hU+0))))
	if aj&63488 != 55296 {
		a0 = aj
		goto v
	}
	if aj&1024 == 0 {
		goto fH
	}
	a0 = aj
v:
	oX = a0
fI:
	da = g - -64
	oY = 0
	DR = *(*int32)(unsafe.Add(a, uint32(da)+8))
	hV = int32(*(*int16)(unsafe.Add(a, uint32(da)+4)))
	if hV < oY {
		goto fJ
	}
	hW = hV >> 5
fK:
	if uint32(hW) <= uint32(oY) {
		a1 = 65535
		goto w
	}
	DS = *(*int32)(unsafe.Add(a, uint32(da)+16))
	if hV&2 != 0 {
		goto fL
	}
	hX = DS
fM:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(hX+0))))
	if ak&63488 != 55296 {
		a1 = ak
		goto w
	}
	if ak&1024 == 0 {
		goto fN
	}
	a1 = ak
w:
	o0 = a1
fO:
	o1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	DT = *(*int32)(unsafe.Add(a, uint32(o1)))
	DU = *(*int32)(unsafe.Add(a, uint32(DT)+60))
	DV = m.T0[DU].(func(*base.Module, int32, int32) int32)(m, o1, oX)
	a = m.M
	DW = m.ExcPending
	if DW != 0 {
		goto a
	}
	if DV != 0 {
		goto fP
	}
fQ:
	D1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < D1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8400262
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	D2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if D2 == 0 {
		goto n
	}
	D3 = m.G0
	db = D3 - 16
	m.G0 = db
	dc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if dc != 0 {
		goto fR
	}
fS:
	m.G0 = db + 16
n:
	Ep = Fn26714(m, g)
	a = m.M
	Eq = m.ExcPending
	if Eq != 0 {
		goto a
	}
	Er = Fn26714(m, g - -64)
	a = m.M
	Es = m.ExcPending
	if Es != 0 {
		goto a
	}
	Et = Fn26714(m, g+128)
	a = m.M
	Eu = m.ExcPending
	if Eu != 0 {
		goto a
	}
	m.G0 = g + 192
	goto fw
fx:
	hN = DD
	goto fy
fz:
	oR = c7 + 6
	goto fA
fB:
	DF = Fn26720(m, g+128, g - -64)
	a = m.M
	DG = m.ExcPending
	if DG != 0 {
		goto a
	}
	aZ = Fn24405(m, b, ax+1, g - -64, d)
	a = m.M
	DH = m.ExcPending
	if DH != 0 {
		goto a
	}
	DI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < DI {
		goto n
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	DJ = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	hO = int32(*(*int16)(unsafe.Add(a, uint32(c8)+4)))
	if hO < 0 {
		goto fT
	}
	hP = hO >> 5
fU:
	if base.B2i32(hP <= aZ)|base.B2i32(uint32(hP) <= uint32(aZ)) != 0 {
		c9 = aZ
		goto N
	}
	DK = *(*int32)(unsafe.Add(a, uint32(c8)+16))
	if hO&2 != 0 {
		goto fV
	}
	oT = DK
fW:
	DL = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<1+oT))))
	hQ = aZ
	oU = DL
	goto fC
fT:
	hP = DJ
	goto fU
fV:
	oT = c8 + 6
	goto fW
aN:
	ph = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Ec = *(*int32)(unsafe.Add(a, uint32(ph)))
	Ed = *(*int32)(unsafe.Add(a, uint32(Ec)+16))
	m.T0[Ed].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, ph, aX, g+128, g - -64, g, b+24, d)
	a = m.M
	Ee = m.ExcPending
	if Ee != 0 {
		goto a
	}
	Ef = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < Ef {
		goto fX
	}
fY:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c9
	goto n
fD:
	hT = DP
	goto fE
fF:
	hU = g + 134
	goto fG
fH:
	if 1 == hT {
		a0 = aj
		goto v
	}
	oW = int32(*(*uint16)(unsafe.Add(a, uint32(hU+2))))
	if oW&64512 != 56320 {
		a0 = aj
		goto v
	}
	oX = aj<<10 + oW - 56613888
	goto fI
fJ:
	hW = DR
	goto fK
fL:
	hX = da + 6
	goto fM
fN:
	if 1 == hW {
		a1 = ak
		goto w
	}
	oZ = int32(*(*uint16)(unsafe.Add(a, uint32(hX+2))))
	if oZ&64512 != 56320 {
		a1 = ak
		goto w
	}
	o0 = ak<<10 + oZ - 56613888
	goto fO
fP:
	o2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	DX = *(*int32)(unsafe.Add(a, uint32(o2)))
	DY = *(*int32)(unsafe.Add(a, uint32(DX)+60))
	DZ = m.T0[DY].(func(*base.Module, int32, int32) int32)(m, o2, o0)
	a = m.M
	D0 = m.ExcPending
	if D0 != 0 {
		goto a
	}
	if DZ != 0 {
		goto aN
	}
	goto fQ
fR:
	*(*int32)(unsafe.Add(a, uint32(dc))) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a2 < 16 {
		de = 0
		goto aO
	}
	dd = a2 - 15
	D4 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	hY = int32(*(*int16)(unsafe.Add(a, uint32(a3)+4)))
	if hY < 0 {
		goto fZ
	}
	o3 = hY >> 5
f0:
	if uint32(o3) <= uint32(dd) {
		de = dd
		goto aO
	}
	D5 = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	if hY&2 != 0 {
		goto f1
	}
	o4 = D5
f2:
	D6 = int32(*(*uint16)(unsafe.Add(a, uint32(dd<<1+o4))))
	if D6&64512 == 56320 {
		goto f3
	}
	o5 = dd
f4:
	de = o5
aO:
	o6 = a2 - de
	o7 = 8
	o8 = dc + o7
	Fn26735(m, a3, de, o6, o8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(db)+12)) = o8
	o9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	pa = 0
	*(*uint16)(unsafe.Add(a, uint32(o9+o6<<1+o7))) = uint16(pa)
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D7 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	hZ = int32(*(*int16)(unsafe.Add(a, uint32(a4)+4)))
	if hZ < pa {
		goto f5
	}
	h0 = hZ >> 5
f6:
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	pb = h0 - h1
	if pb < 16 {
		df = pb
		goto aP
	}
	pc = h1 + 14
	if uint32(h0) <= uint32(pc) {
		df = 15
		goto aP
	}
	D8 = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	if hZ&2 != 0 {
		goto f7
	}
	pd = D8
f8:
	D9 = int32(*(*uint16)(unsafe.Add(a, uint32(pc<<1+pd))))
	if D9&64512 == 55296 {
		goto f9
	}
	pe = 15
ga:
	df = pe
aP:
	pf = 40
	pg = o9 + pf
	Fn26735(m, a4, h1, df, pg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(db)+8)) = pg
	Ea = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Eb = 0
	*(*uint16)(unsafe.Add(a, uint32(Ea+df<<1+pf))) = uint16(Eb)
	goto fS
fZ:
	o3 = D4
	goto f0
f1:
	o4 = a3 + 6
	goto f2
f3:
	o5 = a2 - 14
	goto f4
f5:
	h0 = D7
	goto f6
f7:
	pd = a4 + 6
	goto f8
f9:
	pe = 14
	goto ga
fX:
	Eg = m.G0
	dg = Eg - 16
	m.G0 = dg
	dh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if dh != 0 {
		goto gb
	}
gc:
	m.G0 = dg + 16
	goto fY
gb:
	*(*int32)(unsafe.Add(a, uint32(dh))) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a5 < 16 {
		dj = 0
		goto aQ
	}
	di = a5 - 15
	Eh = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	h2 = int32(*(*int16)(unsafe.Add(a, uint32(a6)+4)))
	if h2 < 0 {
		goto gd
	}
	pi = h2 >> 5
ge:
	if uint32(pi) <= uint32(di) {
		dj = di
		goto aQ
	}
	Ei = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	if h2&2 != 0 {
		goto gf
	}
	pj = Ei
gg:
	Ej = int32(*(*uint16)(unsafe.Add(a, uint32(di<<1+pj))))
	if Ej&64512 == 56320 {
		goto gh
	}
	pk = di
gi:
	dj = pk
aQ:
	pl = a5 - dj
	pm = 8
	pn = dh + pm
	Fn26735(m, a6, dj, pl, pn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dg)+12)) = pn
	po = *(*int32)(unsafe.Add(a, uint32(b)+20))
	pp = 0
	*(*uint16)(unsafe.Add(a, uint32(po+pl<<1+pm))) = uint16(pp)
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Ek = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	h3 = int32(*(*int16)(unsafe.Add(a, uint32(a7)+4)))
	if h3 < pp {
		goto gj
	}
	h4 = h3 >> 5
gk:
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	pq = h4 - h5
	if pq < 16 {
		dk = pq
		goto aR
	}
	pr = h5 + 14
	if uint32(h4) <= uint32(pr) {
		dk = 15
		goto aR
	}
	El = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	if h3&2 != 0 {
		goto gl
	}
	ps = El
gm:
	Em = int32(*(*uint16)(unsafe.Add(a, uint32(pr<<1+ps))))
	if Em&64512 == 55296 {
		goto gn
	}
	pt = 15
gp:
	dk = pt
aR:
	pu = 40
	pv = po + pu
	Fn26735(m, a7, h5, dk, pv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dg)+8)) = pv
	En = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Eo = 0
	*(*uint16)(unsafe.Add(a, uint32(En+dk<<1+pu))) = uint16(Eo)
	goto gc
gd:
	pi = Eh
	goto ge
gf:
	pj = a6 + 6
	goto gg
gh:
	pk = a5 - 14
	goto gi
gj:
	h4 = Ek
	goto gk
gl:
	ps = a7 + 6
	goto gm
gn:
	pt = 14
	goto gp
fk:
	h8 = Ew
	goto fl
fn:
	Ex = *(*int32)(unsafe.Add(a, uint32(h9)+16))
	if py&2 != 0 {
		goto gq
	}
	pA = Ex
gr:
	Ey = int32(*(*uint16)(unsafe.Add(a, uint32(pA+ia))))
	ay = Ey
	goto fo
gq:
	pA = h9 + 6
	goto gr
fp:
	Ez = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[66]))))
	pB = int32(uint32(Ez)>>2) & 1
	goto fq
fr:
	ih = EA
	goto fs
ft:
	pD = b + 24
	ij = 0
	pE = pC
	U = EB
gs:
	EE = *(*int32)(unsafe.Add(a, uint32(e)+72))
	pF = base.I32_extend16_s(pE)
	if pF < 0 {
		goto gt
	}
	pG = pF >> 5
gu:
	if ij < pG {
		goto gv
	}
	be = -1
gw:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fe = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	iv = int32(*(*int16)(unsafe.Add(a, uint32(dx)+4)))
	if iv < 0 {
		goto gx
	}
	iw = iv >> 5
gy:
	if base.B2i32(iw <= U)|base.B2i32(uint32(iw) <= uint32(U)) != 0 {
		goto aS
	}
	Ff = *(*int32)(unsafe.Add(a, uint32(dx)+16))
	if iv&2 != 0 {
		goto gz
	}
	qm = Ff
gA:
	Fg = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1+qm))))
	if Fg != 45 {
		goto aS
	}
	if be < 0 {
		goto gB
	}
	Fs = Fn24406(m, b, U+1, e - -64, d)
	a = m.M
	Ft = m.ExcPending
	if Ft != 0 {
		goto a
	}
	Fu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < Fu {
		goto b
	}
	Fv = int32(*(*uint16)(unsafe.Add(a, uint32(e)+68)))
	if uint32(Fv) <= 31 {
		goto gC
	}
	dI = e - -64
	qP = 0
	FG = *(*int32)(unsafe.Add(a, uint32(dI)+8))
	iF = int32(*(*int16)(unsafe.Add(a, uint32(dI)+4)))
	if iF < qP {
		goto gD
	}
	iG = iF >> 5
gE:
	if uint32(iG) <= uint32(qP) {
		bl = 65535
		goto x
	}
	FH = *(*int32)(unsafe.Add(a, uint32(dI)+16))
	if iF&2 != 0 {
		goto gF
	}
	iH = FH
gG:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(iH+0))))
	if am&63488 != 55296 {
		bl = am
		goto x
	}
	if am&1024 == 0 {
		goto gH
	}
	bl = am
x:
	bm = bl
gI:
	if bm < be {
		goto gJ
	}
	FT = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(FT)
	*(*int32)(unsafe.Add(a, uint32(e))) = 24309316
	if be != bm {
		goto gK
	}
gL:
	if uint32(bm) < 65536 {
		goto gM
	}
	rt = 2
gN:
	Gs = Fn26714(m, e)
	a = m.M
	Gt = m.ExcPending
	if Gt != 0 {
		goto a
	}
	Gu = int32(*(*uint16)(unsafe.Add(a, uint32(e)+68)))
	ij = rt
	pE = Gu
	U = Fs
	goto gs
gt:
	pG = EE
	goto gu
gv:
	az = ij
gO:
	dm = e - -64
	EF = *(*int32)(unsafe.Add(a, uint32(dm)+8))
	ik = int32(*(*int16)(unsafe.Add(a, uint32(dm)+4)))
	if ik < 0 {
		goto gP
	}
	il = ik >> 5
gQ:
	if uint32(il) <= uint32(az) {
		al = 65535
		goto j
	}
	EG = *(*int32)(unsafe.Add(a, uint32(dm)+16))
	if ik&2 != 0 {
		goto gR
	}
	im = EG
gS:
	pH = im + az<<1
	V = int32(*(*uint16)(unsafe.Add(a, uint32(pH))))
	if V&63488 != 55296 {
		al = V
		goto j
	}
	if V&1024 == 0 {
		goto gT
	}
	if az <= 0 {
		al = V
		goto j
	}
	pK = int32(*(*uint16)(unsafe.Add(a, uint32(pH-2))))
	if pK&64512 != 55296 {
		al = V
		goto j
	}
	al = V + pK<<10 - 56613888
j:
	W = al
gU:
	pL = *(*int32)(unsafe.Add(a, uint32(b)))
	EH = *(*int32)(unsafe.Add(a, uint32(pL)))
	EI = *(*int32)(unsafe.Add(a, uint32(EH)+68))
	EJ = m.T0[EI].(func(*base.Module, int32, int32) int32)(m, pL, W)
	a = m.M
	EK = m.ExcPending
	if EK != 0 {
		goto a
	}
	if EJ == 0 {
		goto gV
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	EW = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(EW)
	*(*int32)(unsafe.Add(a, uint32(e))) = 24309316
	if uint32(W) <= 65535 {
		goto gW
	}
	if 1114111 < uint32(W) {
		goto gX
	}
	EX = int32(uint32(W)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(EX)
	p1 = W&1023 | -9216
	p2 = 8
	p3 = 66
gY:
	*(*uint16)(unsafe.Add(a, uint32(e+p2))) = uint16(p1)
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(p3)
gX:
	EY = *(*int32)(unsafe.Add(a, uint32(p0)))
	EZ = *(*int32)(unsafe.Add(a, uint32(EY)+16))
	m.T0[EZ].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, p0, aX, e+128, e, e+128, pD, d)
	a = m.M
	E0 = m.ExcPending
	if E0 != 0 {
		goto a
	}
	E1 = Fn26714(m, e)
	a = m.M
	E2 = m.ExcPending
	if E2 != 0 {
		goto a
	}
	E3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < E3 {
		goto gZ
	}
	if uint32(W) < 65536 {
		goto g0
	}
	qi = 2
g1:
	qj = qi + az
	Fd = *(*int32)(unsafe.Add(a, uint32(e)+72))
	qk = int32(*(*int16)(unsafe.Add(a, uint32(e)+68)))
	if qk < 0 {
		goto g2
	}
	ql = qk >> 5
g3:
	if qj < ql {
		az = qj
		goto gO
	}
	be = W
	goto gw
gP:
	il = EF
	goto gQ
gR:
	im = dm + 6
	goto gS
gT:
	pI = az + 1
	if pI == il {
		al = V
		goto j
	}
	pJ = int32(*(*uint16)(unsafe.Add(a, uint32(im+pI<<1))))
	if pJ&64512 != 56320 {
		al = V
		goto j
	}
	W = V<<10 + pJ - 56613888
	goto gU
gV:
	EL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < EL {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8449194
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	EM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if EM == 0 {
		goto b
	}
	EN = m.G0
	dn = EN - 16
	m.G0 = dn
	do = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if do != 0 {
		goto g4
	}
g5:
	m.G0 = dn + 16
	goto b
g4:
	*(*int32)(unsafe.Add(a, uint32(do))) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a8 < 16 {
		dq = 0
		goto aT
	}
	dp = a8 - 15
	EO = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	in = int32(*(*int16)(unsafe.Add(a, uint32(a9)+4)))
	if in < 0 {
		goto g6
	}
	pM = in >> 5
g7:
	if uint32(pM) <= uint32(dp) {
		dq = dp
		goto aT
	}
	EP = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	if in&2 != 0 {
		goto g8
	}
	pN = EP
g9:
	EQ = int32(*(*uint16)(unsafe.Add(a, uint32(dp<<1+pN))))
	if EQ&64512 == 56320 {
		goto ha
	}
	pO = dp
hb:
	dq = pO
aT:
	pP = a8 - dq
	pQ = 8
	pR = do + pQ
	Fn26735(m, a9, dq, pP, pR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dn)+12)) = pR
	pS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	pT = 0
	*(*uint16)(unsafe.Add(a, uint32(pS+pP<<1+pQ))) = uint16(pT)
	ba = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ER = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	io = int32(*(*int16)(unsafe.Add(a, uint32(ba)+4)))
	if io < pT {
		goto hc
	}
	ip = io >> 5
hd:
	iq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	pU = ip - iq
	if pU < 16 {
		dr = pU
		goto aU
	}
	pV = iq + 14
	if uint32(ip) <= uint32(pV) {
		dr = 15
		goto aU
	}
	ES = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	if io&2 != 0 {
		goto he
	}
	pW = ES
hf:
	ET = int32(*(*uint16)(unsafe.Add(a, uint32(pV<<1+pW))))
	if ET&64512 == 55296 {
		goto hg
	}
	pX = 15
hh:
	dr = pX
aU:
	pY = 40
	pZ = pS + pY
	Fn26735(m, ba, iq, dr, pZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dn)+8)) = pZ
	EU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	EV = 0
	*(*uint16)(unsafe.Add(a, uint32(EU+dr<<1+pY))) = uint16(EV)
	goto g5
g6:
	pM = EO
	goto g7
g8:
	pN = a9 + 6
	goto g9
ha:
	pO = a8 - 14
	goto hb
hc:
	ip = ER
	goto hd
he:
	pW = ba + 6
	goto hf
hg:
	pX = 14
	goto hh
gW:
	p1 = W
	p2 = 6
	p3 = 34
	goto gY
gZ:
	E4 = m.G0
	ds = E4 - 16
	m.G0 = ds
	dt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if dt != 0 {
		goto hi
	}
hj:
	m.G0 = ds + 16
	goto b
hi:
	*(*int32)(unsafe.Add(a, uint32(dt))) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bb < 16 {
		dv = 0
		goto aV
	}
	du = bb - 15
	E5 = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	ir = int32(*(*int16)(unsafe.Add(a, uint32(bc)+4)))
	if ir < 0 {
		goto hk
	}
	p4 = ir >> 5
hl:
	if uint32(p4) <= uint32(du) {
		dv = du
		goto aV
	}
	E6 = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	if ir&2 != 0 {
		goto hm
	}
	p5 = E6
hn:
	E7 = int32(*(*uint16)(unsafe.Add(a, uint32(du<<1+p5))))
	if E7&64512 == 56320 {
		goto ho
	}
	p6 = du
hp:
	dv = p6
aV:
	p7 = bb - dv
	p8 = 8
	p9 = dt + p8
	Fn26735(m, bc, dv, p7, p9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ds)+12)) = p9
	qa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	qb = 0
	*(*uint16)(unsafe.Add(a, uint32(qa+p7<<1+p8))) = uint16(qb)
	bd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E8 = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	is = int32(*(*int16)(unsafe.Add(a, uint32(bd)+4)))
	if is < qb {
		goto hq
	}
	it = is >> 5
hr:
	iu = *(*int32)(unsafe.Add(a, uint32(b)+36))
	qc = it - iu
	if qc < 16 {
		dw = qc
		goto aW
	}
	qd = iu + 14
	if uint32(it) <= uint32(qd) {
		dw = 15
		goto aW
	}
	E9 = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	if is&2 != 0 {
		goto hs
	}
	qe = E9
ht:
	Fa = int32(*(*uint16)(unsafe.Add(a, uint32(qd<<1+qe))))
	if Fa&64512 == 55296 {
		goto hu
	}
	qf = 15
hv:
	dw = qf
aW:
	qg = 40
	qh = qa + qg
	Fn26735(m, bd, iu, dw, qh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ds)+8)) = qh
	Fb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fc = 0
	*(*uint16)(unsafe.Add(a, uint32(Fb+dw<<1+qg))) = uint16(Fc)
	goto hj
hk:
	p4 = E5
	goto hl
hm:
	p5 = bc + 6
	goto hn
ho:
	p6 = bb - 14
	goto hp
hq:
	it = E8
	goto hr
hs:
	qe = bd + 6
	goto ht
hu:
	qf = 14
	goto hv
g0:
	qi = 1
	goto g1
g2:
	ql = Fd
	goto g3
gK:
	iW = be
hw:
	q9 = *(*int32)(unsafe.Add(a, uint32(b)))
	bq = iW + 1
	FZ = *(*int32)(unsafe.Add(a, uint32(q9)))
	F0 = *(*int32)(unsafe.Add(a, uint32(FZ)+68))
	F1 = m.T0[F0].(func(*base.Module, int32, int32) int32)(m, q9, bq)
	a = m.M
	F2 = m.ExcPending
	if F2 != 0 {
		goto a
	}
	if F1 == 0 {
		goto hx
	}
	if bq&2147481600 == 55296 {
		goto hy
	}
	if uint32(iW-65532) <= 2 {
		goto hz
	}
	F9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if F9&1 != 0 {
		goto hA
	}
hB:
	ra = 0
	Gb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	rb = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if rb < ra {
		goto hC
	}
	rc = rb >> 5
hD:
	Fn26750(m, e, ra, rc, bq)
	a = m.M
	Gc = m.ExcPending
	if Gc != 0 {
		goto a
	}
	rd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	re = e + 128
	Gd = *(*int32)(unsafe.Add(a, uint32(rd)))
	Ge = *(*int32)(unsafe.Add(a, uint32(Gd)+16))
	m.T0[Ge].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, rd, aX, re, e, re, pD, d)
	a = m.M
	Gf = m.ExcPending
	if Gf != 0 {
		goto a
	}
	Gg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < Gg {
		goto y
	}
	if bm != bq {
		iW = bq
		goto hw
	}
	goto gL
aS:
	iM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	FU = *(*int32)(unsafe.Add(a, uint32(iM)+8))
	iN = int32(*(*int16)(unsafe.Add(a, uint32(iM)+4)))
	if iN < 0 {
		goto hE
	}
	iO = iN >> 5
hF:
	if iO <= U {
		iV = U
		goto aX
	}
	dO = U
	iP = iM
	q5 = iN
	iQ = U << 1
	q6 = iO
hG:
	if uint32(dO) < uint32(q6) {
		goto hH
	}
	q8 = 65535
hI:
	FX = Fn25773(m, q8)
	a = m.M
	if FX == 0 {
		iV = dO
		goto aX
	}
	iR = dO + 1
	iS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	FY = *(*int32)(unsafe.Add(a, uint32(iS)+8))
	iT = int32(*(*int16)(unsafe.Add(a, uint32(iS)+4)))
	if iT < 0 {
		goto hJ
	}
	iU = iT >> 5
hK:
	if iR < iU {
		dO = iR
		iP = iS
		q5 = iT
		iQ = iQ + 2
		q6 = iU
		goto hG
	}
	iV = iR
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iV
	goto b
gx:
	iw = Fe
	goto gy
gz:
	qm = dx + 6
	goto gA
gB:
	Fh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < Fh {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8756590
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	Fi = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Fi == 0 {
		goto b
	}
	Fj = m.G0
	dy = Fj - 16
	m.G0 = dy
	dz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if dz != 0 {
		goto hL
	}
hM:
	m.G0 = dy + 16
	goto b
hL:
	*(*int32)(unsafe.Add(a, uint32(dz))) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bf < 16 {
		dB = 0
		goto aY
	}
	dA = bf - 15
	Fk = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	ix = int32(*(*int16)(unsafe.Add(a, uint32(bg)+4)))
	if ix < 0 {
		goto hN
	}
	qn = ix >> 5
hO:
	if uint32(qn) <= uint32(dA) {
		dB = dA
		goto aY
	}
	Fl = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	if ix&2 != 0 {
		goto hP
	}
	qo = Fl
hQ:
	Fm = int32(*(*uint16)(unsafe.Add(a, uint32(dA<<1+qo))))
	if Fm&64512 == 56320 {
		goto hR
	}
	qp = dA
hS:
	dB = qp
aY:
	qq = bf - dB
	qr = 8
	qs = dz + qr
	Fn26735(m, bg, dB, qq, qs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dy)+12)) = qs
	qt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	qu = 0
	*(*uint16)(unsafe.Add(a, uint32(qt+qq<<1+qr))) = uint16(qu)
	bh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	iy = int32(*(*int16)(unsafe.Add(a, uint32(bh)+4)))
	if iy < qu {
		goto hT
	}
	iz = iy >> 5
hU:
	iA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	qv = iz - iA
	if qv < 16 {
		dC = qv
		goto aZ
	}
	qw = iA + 14
	if uint32(iz) <= uint32(qw) {
		dC = 15
		goto aZ
	}
	Fo = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	if iy&2 != 0 {
		goto hV
	}
	qx = Fo
hW:
	Fp = int32(*(*uint16)(unsafe.Add(a, uint32(qw<<1+qx))))
	if Fp&64512 == 55296 {
		goto hX
	}
	qy = 15
hY:
	dC = qy
aZ:
	qz = 40
	qA = qt + qz
	Fn26735(m, bh, iA, dC, qA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dy)+8)) = qA
	Fq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fr = 0
	*(*uint16)(unsafe.Add(a, uint32(Fq+dC<<1+qz))) = uint16(Fr)
	goto hM
hN:
	qn = Fk
	goto hO
hP:
	qo = bg + 6
	goto hQ
hR:
	qp = bf - 14
	goto hS
hT:
	iz = Fn
	goto hU
hV:
	qx = bh + 6
	goto hW
hX:
	qy = 14
	goto hY
gC:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8756637
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	Fw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Fw == 0 {
		goto b
	}
	Fx = m.G0
	dD = Fx - 16
	m.G0 = dD
	dE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if dE != 0 {
		goto hZ
	}
h0:
	m.G0 = dD + 16
	goto b
hZ:
	*(*int32)(unsafe.Add(a, uint32(dE))) = 0
	bi = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(dE)+4)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bi < 16 {
		dG = 0
		goto a0
	}
	dF = bi - 15
	Fy = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	iB = int32(*(*int16)(unsafe.Add(a, uint32(bj)+4)))
	if iB < 0 {
		goto h1
	}
	qB = iB >> 5
h2:
	if uint32(qB) <= uint32(dF) {
		dG = dF
		goto a0
	}
	Fz = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	if iB&2 != 0 {
		goto h3
	}
	qC = Fz
h4:
	FA = int32(*(*uint16)(unsafe.Add(a, uint32(dF<<1+qC))))
	if FA&64512 == 56320 {
		goto h5
	}
	qD = dF
h6:
	dG = qD
a0:
	qE = bi - dG
	qF = 8
	qG = dE + qF
	Fn26735(m, bj, dG, qE, qG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dD)+12)) = qG
	qH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	qI = 0
	*(*uint16)(unsafe.Add(a, uint32(qH+qE<<1+qF))) = uint16(qI)
	bk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	FB = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	iC = int32(*(*int16)(unsafe.Add(a, uint32(bk)+4)))
	if iC < qI {
		goto h7
	}
	iD = iC >> 5
h8:
	iE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	qJ = iD - iE
	if qJ < 16 {
		dH = qJ
		goto a1
	}
	qK = iE + 14
	if uint32(iD) <= uint32(qK) {
		dH = 15
		goto a1
	}
	FC = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	if iC&2 != 0 {
		goto h9
	}
	qL = FC
ia:
	FD = int32(*(*uint16)(unsafe.Add(a, uint32(qK<<1+qL))))
	if FD&64512 == 55296 {
		goto ib
	}
	qM = 15
ic:
	dH = qM
a1:
	qN = 40
	qO = qH + qN
	Fn26735(m, bk, iE, dH, qO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dD)+8)) = qO
	FE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	FF = 0
	*(*uint16)(unsafe.Add(a, uint32(FE+dH<<1+qN))) = uint16(FF)
	goto h0
h1:
	qB = Fy
	goto h2
h3:
	qC = bj + 6
	goto h4
h5:
	qD = bi - 14
	goto h6
h7:
	iD = FB
	goto h8
h9:
	qL = bk + 6
	goto ia
ib:
	qM = 14
	goto ic
gD:
	iG = FG
	goto gE
gF:
	iH = dI + 6
	goto gG
gH:
	if 1 == iG {
		bl = am
		goto x
	}
	qQ = int32(*(*uint16)(unsafe.Add(a, uint32(iH+2))))
	if qQ&64512 != 56320 {
		bl = am
		goto x
	}
	bm = am<<10 + qQ - 56613888
	goto gI
gJ:
	FI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < FI {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8756682
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	FJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if FJ == 0 {
		goto b
	}
	FK = m.G0
	dJ = FK - 16
	m.G0 = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if dK != 0 {
		goto id
	}
ie:
	m.G0 = dJ + 16
	goto b
id:
	*(*int32)(unsafe.Add(a, uint32(dK))) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(dK)+4)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bn < 16 {
		dM = 0
		goto a2
	}
	dL = bn - 15
	FL = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	iI = int32(*(*int16)(unsafe.Add(a, uint32(bo)+4)))
	if iI < 0 {
		goto ig
	}
	qR = iI >> 5
ih:
	if uint32(qR) <= uint32(dL) {
		dM = dL
		goto a2
	}
	FM = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	if iI&2 != 0 {
		goto ii
	}
	qS = FM
ij:
	FN = int32(*(*uint16)(unsafe.Add(a, uint32(dL<<1+qS))))
	if FN&64512 == 56320 {
		goto ik
	}
	qT = dL
il:
	dM = qT
a2:
	qU = bn - dM
	qV = 8
	qW = dK + qV
	Fn26735(m, bo, dM, qU, qW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dJ)+12)) = qW
	qX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	qY = 0
	*(*uint16)(unsafe.Add(a, uint32(qX+qU<<1+qV))) = uint16(qY)
	bp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	FO = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	iJ = int32(*(*int16)(unsafe.Add(a, uint32(bp)+4)))
	if iJ < qY {
		goto im
	}
	iK = iJ >> 5
in:
	iL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	qZ = iK - iL
	if qZ < 16 {
		dN = qZ
		goto a3
	}
	q0 = iL + 14
	if uint32(iK) <= uint32(q0) {
		dN = 15
		goto a3
	}
	FP = *(*int32)(unsafe.Add(a, uint32(bp)+16))
	if iJ&2 != 0 {
		goto io
	}
	q1 = FP
ip:
	FQ = int32(*(*uint16)(unsafe.Add(a, uint32(q0<<1+q1))))
	if FQ&64512 == 55296 {
		goto iq
	}
	q2 = 15
ir:
	dN = q2
a3:
	q3 = 40
	q4 = qX + q3
	Fn26735(m, bp, iL, dN, q4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dJ)+8)) = q4
	FR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	FS = 0
	*(*uint16)(unsafe.Add(a, uint32(FR+dN<<1+q3))) = uint16(FS)
	goto ie
ig:
	qR = FL
	goto ih
ii:
	qS = bo + 6
	goto ij
ik:
	qT = bn - 14
	goto il
im:
	iK = FO
	goto in
io:
	q1 = bp + 6
	goto ip
iq:
	q2 = 14
	goto ir
hE:
	iO = FU
	goto hF
hH:
	FV = *(*int32)(unsafe.Add(a, uint32(iP)+16))
	if q5&2 != 0 {
		goto is
	}
	q7 = FV
it:
	FW = int32(*(*uint16)(unsafe.Add(a, uint32(q7+iQ))))
	q8 = FW
	goto hI
is:
	q7 = iP + 6
	goto it
hJ:
	iU = FY
	goto hK
h:
	Gq = Fn26714(m, e)
	a = m.M
	Gr = m.ExcPending
	if Gr != 0 {
		goto a
	}
	goto b
iu:
	Gh = m.G0
	dP = Gh - 16
	m.G0 = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if dQ != 0 {
		goto iv
	}
iw:
	m.G0 = dP + 16
	goto h
y:
	goto iu
hx:
	F3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < F3 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8449239
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	F4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if F4 != 0 {
		goto y
	}
	goto h
hy:
	F5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < F5 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8792052
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	F6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if F6 != 0 {
		goto y
	}
	goto h
hz:
	F7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < F7 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9101166
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	F8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if F8 != 0 {
		goto y
	}
	goto h
hA:
	Ga = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(Ga)
	goto hB
hC:
	rc = Gb
	goto hD
iv:
	*(*int32)(unsafe.Add(a, uint32(dQ))) = 0
	br = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(dQ)+4)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if br < 16 {
		dS = 0
		goto a4
	}
	dR = br - 15
	Gi = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	iX = int32(*(*int16)(unsafe.Add(a, uint32(bs)+4)))
	if iX < 0 {
		goto ix
	}
	rf = iX >> 5
iy:
	if uint32(rf) <= uint32(dR) {
		dS = dR
		goto a4
	}
	Gj = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	if iX&2 != 0 {
		goto iz
	}
	rg = Gj
iA:
	Gk = int32(*(*uint16)(unsafe.Add(a, uint32(dR<<1+rg))))
	if Gk&64512 == 56320 {
		goto iB
	}
	rh = dR
iC:
	dS = rh
a4:
	ri = br - dS
	rj = 8
	rk = dQ + rj
	Fn26735(m, bs, dS, ri, rk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP)+12)) = rk
	rl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	rm = 0
	*(*uint16)(unsafe.Add(a, uint32(rl+ri<<1+rj))) = uint16(rm)
	bt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Gl = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	iY = int32(*(*int16)(unsafe.Add(a, uint32(bt)+4)))
	if iY < rm {
		goto iD
	}
	iZ = iY >> 5
iE:
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	rn = iZ - i0
	if rn < 16 {
		dT = rn
		goto a5
	}
	ro = i0 + 14
	if uint32(iZ) <= uint32(ro) {
		dT = 15
		goto a5
	}
	Gm = *(*int32)(unsafe.Add(a, uint32(bt)+16))
	if iY&2 != 0 {
		goto iF
	}
	rp = Gm
iG:
	Gn = int32(*(*uint16)(unsafe.Add(a, uint32(ro<<1+rp))))
	if Gn&64512 == 55296 {
		goto iH
	}
	rq = 15
iI:
	dT = rq
a5:
	rr = 40
	rs = rl + rr
	Fn26735(m, bt, i0, dT, rs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP)+8)) = rs
	Go = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Gp = 0
	*(*uint16)(unsafe.Add(a, uint32(Go+dT<<1+rr))) = uint16(Gp)
	goto iw
ix:
	rf = Gi
	goto iy
iz:
	rg = bs + 6
	goto iA
iB:
	rh = br - 14
	goto iC
iD:
	iZ = Gl
	goto iE
iF:
	rp = bt + 6
	goto iG
iH:
	rq = 14
	goto iI
gM:
	rt = 1
	goto gN
fu:
	*(*int32)(unsafe.Add(a, uint32(dV))) = 0
	bu = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(dV)+4)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bu < 16 {
		dX = 0
		goto a6
	}
	dW = bu - 15
	Gx = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	i1 = int32(*(*int16)(unsafe.Add(a, uint32(bv)+4)))
	if i1 < 0 {
		goto iJ
	}
	ru = i1 >> 5
iK:
	if uint32(ru) <= uint32(dW) {
		dX = dW
		goto a6
	}
	Gy = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	if i1&2 != 0 {
		goto iL
	}
	rv = Gy
iM:
	Gz = int32(*(*uint16)(unsafe.Add(a, uint32(dW<<1+rv))))
	if Gz&64512 == 56320 {
		goto iN
	}
	rw = dW
iO:
	dX = rw
a6:
	rx = bu - dX
	ry = 8
	rz = dV + ry
	Fn26735(m, bv, dX, rx, rz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dU)+12)) = rz
	rA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	rB = 0
	*(*uint16)(unsafe.Add(a, uint32(rA+rx<<1+ry))) = uint16(rB)
	bw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	GA = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	i2 = int32(*(*int16)(unsafe.Add(a, uint32(bw)+4)))
	if i2 < rB {
		goto iP
	}
	i3 = i2 >> 5
iQ:
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	rC = i3 - i4
	if rC < 16 {
		dY = rC
		goto a7
	}
	rD = i4 + 14
	if uint32(i3) <= uint32(rD) {
		dY = 15
		goto a7
	}
	GB = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	if i2&2 != 0 {
		goto iR
	}
	rE = GB
iS:
	GC = int32(*(*uint16)(unsafe.Add(a, uint32(rD<<1+rE))))
	if GC&64512 == 55296 {
		goto iT
	}
	rF = 15
iU:
	dY = rF
a7:
	rG = 40
	rH = rA + rG
	Fn26735(m, bw, i4, dY, rH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dU)+8)) = rH
	GD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	GE = 0
	*(*uint16)(unsafe.Add(a, uint32(GD+dY<<1+rG))) = uint16(GE)
	goto fv
iJ:
	ru = Gx
	goto iK
iL:
	rv = bv + 6
	goto iM
iN:
	rw = bu - 14
	goto iO
iP:
	i3 = GA
	goto iQ
iR:
	rE = bw + 6
	goto iS
iT:
	rF = 14
	goto iU
e5:
	*(*int32)(unsafe.Add(a, uint32(d0))) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(d0)+4)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bx < 16 {
		d2 = 0
		goto a8
	}
	d1 = bx - 15
	GO = *(*int32)(unsafe.Add(a, uint32(by)+8))
	i6 = int32(*(*int16)(unsafe.Add(a, uint32(by)+4)))
	if i6 < 0 {
		goto iV
	}
	rJ = i6 >> 5
iW:
	if uint32(rJ) <= uint32(d1) {
		d2 = d1
		goto a8
	}
	GP = *(*int32)(unsafe.Add(a, uint32(by)+16))
	if i6&2 != 0 {
		goto iX
	}
	rK = GP
iY:
	GQ = int32(*(*uint16)(unsafe.Add(a, uint32(d1<<1+rK))))
	if GQ&64512 == 56320 {
		goto iZ
	}
	rL = d1
i0:
	d2 = rL
a8:
	rM = bx - d2
	rN = 8
	rO = d0 + rN
	Fn26735(m, by, d2, rM, rO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dZ)+12)) = rO
	rP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	rQ = 0
	*(*uint16)(unsafe.Add(a, uint32(rP+rM<<1+rN))) = uint16(rQ)
	bz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	GR = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	i7 = int32(*(*int16)(unsafe.Add(a, uint32(bz)+4)))
	if i7 < rQ {
		goto i1
	}
	i8 = i7 >> 5
i2:
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	rR = i8 - i9
	if rR < 16 {
		d3 = rR
		goto a9
	}
	rS = i9 + 14
	if uint32(i8) <= uint32(rS) {
		d3 = 15
		goto a9
	}
	GS = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	if i7&2 != 0 {
		goto i3
	}
	rT = GS
i4:
	GT = int32(*(*uint16)(unsafe.Add(a, uint32(rS<<1+rT))))
	if GT&64512 == 55296 {
		goto i5
	}
	rU = 15
i6:
	d3 = rU
a9:
	rV = 40
	rW = rP + rV
	Fn26735(m, bz, i9, d3, rW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dZ)+8)) = rW
	GU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	GV = 0
	*(*uint16)(unsafe.Add(a, uint32(GU+d3<<1+rV))) = uint16(GV)
	goto e6
iV:
	rJ = GO
	goto iW
iX:
	rK = by + 6
	goto iY
iZ:
	rL = bx - 14
	goto i0
i1:
	i8 = GR
	goto i2
i3:
	rT = bz + 6
	goto i4
i5:
	rU = 14
	goto i6
ct:
	bA = GW
	goto cu
cv:
	rY = 2
	jc = rX<<1 + rY
	d5 = ja
i7:
	if uint32(d5) < uint32(bA) {
		goto i8
	}
i9:
	r1 = d5 + 1
	if bA != r1 {
		jc = jc + 2
		d5 = r1
		goto i7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bA
	ad = b
	ae = d
	goto i
O:
	r2 = d5 + 1
	goto cw
i8:
	GX = *(*int32)(unsafe.Add(a, uint32(d4)+16))
	if jb&rY != 0 {
		goto ja
	}
	rZ = GX
jb:
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(rZ+jc))))
	if int32(1)<<(uint(d6)%32)&13312 != 0 {
		goto jc
	}
	r0 = 0
jd:
	if r0 != 0 {
		goto O
	}
	if uint32(d6-8232) < 2 {
		goto O
	}
	if d6 == 133 {
		goto O
	}
	goto i9
ja:
	rZ = d4 + 6
	goto jb
jc:
	r0 = base.B2i32(uint32(d6) <= 13)
	goto jd
cj:
	*(*int32)(unsafe.Add(a, uint32(d8))) = 0
	bB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(d8)+4)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bB < 16 {
		ea = 0
		goto ba
	}
	d9 = bB - 15
	G2 = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	jd = int32(*(*int16)(unsafe.Add(a, uint32(bC)+4)))
	if jd < 0 {
		goto je
	}
	r3 = jd >> 5
jf:
	if uint32(r3) <= uint32(d9) {
		ea = d9
		goto ba
	}
	G3 = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	if jd&2 != 0 {
		goto jg
	}
	r4 = G3
jh:
	G4 = int32(*(*uint16)(unsafe.Add(a, uint32(d9<<1+r4))))
	if G4&64512 == 56320 {
		goto ji
	}
	r5 = d9
jj:
	ea = r5
ba:
	r6 = bB - ea
	r7 = 8
	r8 = d8 + r7
	Fn26735(m, bC, ea, r6, r8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d7)+12)) = r8
	r9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	sa = 0
	*(*uint16)(unsafe.Add(a, uint32(r9+r6<<1+r7))) = uint16(sa)
	bD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G5 = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	je = int32(*(*int16)(unsafe.Add(a, uint32(bD)+4)))
	if je < sa {
		goto jk
	}
	jf = je >> 5
jl:
	jg = *(*int32)(unsafe.Add(a, uint32(b)+36))
	sb = jf - jg
	if sb < 16 {
		eb = sb
		goto bb
	}
	sc = jg + 14
	if uint32(jf) <= uint32(sc) {
		eb = 15
		goto bb
	}
	G6 = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	if je&2 != 0 {
		goto jm
	}
	sd = G6
jn:
	G7 = int32(*(*uint16)(unsafe.Add(a, uint32(sc<<1+sd))))
	if G7&64512 == 55296 {
		goto jo
	}
	se = 15
jp:
	eb = se
bb:
	sf = 40
	sg = r9 + sf
	Fn26735(m, bD, jg, eb, sg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d7)+8)) = sg
	G8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G9 = 0
	*(*uint16)(unsafe.Add(a, uint32(G8+eb<<1+sf))) = uint16(G9)
	goto ck
je:
	r3 = G2
	goto jf
jg:
	r4 = bC + 6
	goto jh
ji:
	r5 = bB - 14
	goto jj
jk:
	jf = G5
	goto jl
jm:
	sd = bD + 6
	goto jn
jo:
	se = 14
	goto jp
cs:
	switch int32(18) {
	case 0:
		goto jq
	default:
	case 17:
		goto jr
	case 18:
		goto js
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto s
jq:
	sj = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = (si^sj)&sh ^ sj
	goto s
jr:
	Hd = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = Hd & -2049
	goto s
js:
	Hc = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = Hc | sh
	goto s
cq:
	Hh = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+708)) = uint16(Hh)
	*(*int32)(unsafe.Add(a, uint32(c)+704)) = 24309316
	Hi = *(*int32)(unsafe.Add(a, uint32(b)+36))
	sk = Hi + 1
	v = Fn24402(m, b, sk, c+704)
	a = m.M
	Hj = m.ExcPending
	if Hj != 0 {
		goto a
	}
	if sk < v {
		goto jt
	}
ju:
	Hl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < Hl {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9269291
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	Hm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Hm == 0 {
		goto P
	}
	Hn = m.G0
	ec = Hn - 16
	m.G0 = ec
	ed = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ed != 0 {
		goto jv
	}
jw:
	m.G0 = ec + 16
P:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Hw = *(*int32)(unsafe.Add(a, uint32(eh)+8))
	jl = int32(*(*int16)(unsafe.Add(a, uint32(eh)+4)))
	if jl < 0 {
		goto jx
	}
	sz = jl >> 5
jy:
	if uint32(sz) <= uint32(v) {
		goto Q
	}
	Hx = *(*int32)(unsafe.Add(a, uint32(eh)+16))
	if jl&2 != 0 {
		goto jz
	}
	sA = Hx
jA:
	Hy = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1+sA))))
	switch Hy - 91 {
	case 0:
		goto jB
	default:
	case 2:
		goto jC
	}
Q:
	Qo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < Qo {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8646536
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	Qp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Qp == 0 {
		goto k
	}
	Qq = m.G0
	gm = Qq - 16
	m.G0 = gm
	gn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if gn != 0 {
		goto jD
	}
jE:
	m.G0 = gm + 16
k:
	Qz = Fn26714(m, c+704)
	a = m.M
	QA = m.ExcPending
	if QA != 0 {
		goto a
	}
	goto cr
jt:
	Hk = int32(*(*uint16)(unsafe.Add(a, uint32(c)+708)))
	if 31 < uint32(Hk) {
		goto P
	}
	goto ju
jv:
	*(*int32)(unsafe.Add(a, uint32(ed))) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(ed)+4)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bE < 16 {
		ef = 0
		goto bc
	}
	ee = bE - 15
	Ho = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	jh = int32(*(*int16)(unsafe.Add(a, uint32(bF)+4)))
	if jh < 0 {
		goto jF
	}
	sl = jh >> 5
jG:
	if uint32(sl) <= uint32(ee) {
		ef = ee
		goto bc
	}
	Hp = *(*int32)(unsafe.Add(a, uint32(bF)+16))
	if jh&2 != 0 {
		goto jH
	}
	sm = Hp
jI:
	Hq = int32(*(*uint16)(unsafe.Add(a, uint32(ee<<1+sm))))
	if Hq&64512 == 56320 {
		goto jJ
	}
	sn = ee
jK:
	ef = sn
bc:
	so = bE - ef
	sp = 8
	sq = ed + sp
	Fn26735(m, bF, ef, so, sq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ec)+12)) = sq
	sr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ss = 0
	*(*uint16)(unsafe.Add(a, uint32(sr+so<<1+sp))) = uint16(ss)
	bG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Hr = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	ji = int32(*(*int16)(unsafe.Add(a, uint32(bG)+4)))
	if ji < ss {
		goto jL
	}
	jj = ji >> 5
jM:
	jk = *(*int32)(unsafe.Add(a, uint32(b)+36))
	st = jj - jk
	if st < 16 {
		eg = st
		goto bd
	}
	su = jk + 14
	if uint32(jj) <= uint32(su) {
		eg = 15
		goto bd
	}
	Hs = *(*int32)(unsafe.Add(a, uint32(bG)+16))
	if ji&2 != 0 {
		goto jN
	}
	sv = Hs
jO:
	Ht = int32(*(*uint16)(unsafe.Add(a, uint32(su<<1+sv))))
	if Ht&64512 == 55296 {
		goto jP
	}
	sw = 15
jQ:
	eg = sw
bd:
	sx = 40
	sy = sr + sx
	Fn26735(m, bG, jk, eg, sy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ec)+8)) = sy
	Hu = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Hv = 0
	*(*uint16)(unsafe.Add(a, uint32(Hu+eg<<1+sx))) = uint16(Hv)
	goto jw
jF:
	sl = Ho
	goto jG
jH:
	sm = bF + 6
	goto jI
jJ:
	sn = bE - 14
	goto jK
jL:
	jj = Hr
	goto jM
jN:
	sv = bG + 6
	goto jO
jP:
	sw = 14
	goto jQ
jx:
	sz = Hw
	goto jy
R:
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = 23933898
	p = c + 156
	Kl = 8
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(Kl)
	*(*int32)(unsafe.Add(a, uint32(p))) = 24309316
	kN = *(*int32)(unsafe.Add(a, uint32(c+696)))
	if kN == 0 {
		goto jR
	}
	fb = Fn26959(m, kN)
	a = m.M
	wi = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	if fb <= 1023 {
		goto jS
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = fb
	wj = wi | -32
jT:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = kN
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(wj)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = fb + 1
jU:
	wk = int32(*(*uint16)(unsafe.Add(a, uint32(c)+708)))
	if wk&1 != 0 {
		goto jV
	}
	wl = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	if wl&1 != 0 {
		goto be
	}
	Ko = *(*int32)(unsafe.Add(a, uint32(c)+712))
	wm = base.I32_extend16_s(wk)
	if wm < 0 {
		goto jW
	}
	kO = wm >> 5
jX:
	Kp = *(*int32)(unsafe.Add(a, uint32(p)+8))
	kP = base.I32_extend16_s(wl)
	if kP < 0 {
		goto jY
	}
	wn = kP >> 5
jZ:
	if kO != wn {
		goto be
	}
	wo = c + 704
	Kq = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if kP&2 != 0 {
		goto j0
	}
	wp = Kq
j1:
	Kr = *(*int32)(unsafe.Add(a, uint32(wo)+16))
	Ks = int32(*(*uint16)(unsafe.Add(a, uint32(wo)+4)))
	if Ks&2 != 0 {
		goto j2
	}
	wq = Kr
j3:
	Kt = Fn28009(m, wq, wp, kO<<1)
	a = m.M
	wr = base.B2i32(base.B2i32(Kt == 0) != 0)
j4:
	Ku = Fn26714(m, p)
	a = m.M
	Kv = m.ExcPending
	if Kv != 0 {
		goto a
	}
	Kw = *(*int32)(unsafe.Add(a, uint32(c)+696))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = Kw
	if wr&1 == 0 {
		goto bf
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ws = 2048
	wt = 0
	Kx = *(*int32)(unsafe.Add(a, uint32(d)))
	if Kx <= wt {
		goto j5
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	goto k
S:
	Ki = Fn26714(m, l)
	a = m.M
	Kj = m.ExcPending
	if Kj != 0 {
		goto a
	}
	Kk = *(*int32)(unsafe.Add(a, uint32(c)+700))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = Kk
	goto R
jB:
	n = c + 156
	mP = 0
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = mP
	II = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+20)) = uint8(II)
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = mP
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = mP
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = c + 208
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(n))) = 24309032
	uI = 0
	IJ = m.G0
	bT = IJ + -64
	m.G0 = bT
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	IK = *(*int32)(unsafe.Add(a, uint32(X)+8))
	kb = int32(*(*int16)(unsafe.Add(a, uint32(X)+4)))
	if kb < uI {
		goto j6
	}
	bU = kb >> 5
j7:
	if v == bU {
		eX = v
		goto j8
	}
	eC = uI
	bV = 0
	eD = v << 1
j9:
	if uint32(bU) <= uint32(v+eC) {
		eE = bV
		goto T
	}
	IL = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if kb&2 != 0 {
		goto ka
	}
	uJ = IL
kb:
	IM = int32(*(*uint16)(unsafe.Add(a, uint32(uJ+eD))))
	switch IM - 91 {
	case 0:
		goto kc
	default:
		eE = bV
	case 2:
		goto kd
	}
T:
	uL = eC + 1
	if v-bU+uL != 0 {
		eC = uL
		bV = eE
		eD = eD + 2
		goto j9
	}
	eX = bU
j8:
	Jm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < Jm {
		Y = eX
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8508509
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	Jn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Jn == 0 {
		Y = eX
		goto f
	}
	Jo = m.G0
	eY = Jo - 16
	m.G0 = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if eZ != 0 {
		goto ke
	}
kf:
	m.G0 = eY + 16
	Y = eX
f:
	m.G0 = bT - -64
	Jx = *(*int32)(unsafe.Add(a, uint32(d)))
	if Jx <= 0 {
		goto kg
	}
kh:
	Kg = Fn26607(m, n)
	a = m.M
	Kh = m.ExcPending
	if Kh != 0 {
		goto a
	}
	goto k
jC:
	*(*int32)(unsafe.Add(a, uint32(c)+700)) = 23933882
	l = c + 156
	Hz = 8
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(Hz)
	*(*int32)(unsafe.Add(a, uint32(l))) = 24309316
	jm = *(*int32)(unsafe.Add(a, uint32(c+700)))
	if jm == 0 {
		goto ki
	}
	ei = Fn26959(m, jm)
	a = m.M
	sB = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if ei <= 1023 {
		goto kj
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ei
	sC = sB | -32
kk:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = jm
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(sC)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ei + 1
kl:
	jn = 1
	P = v + jn
	HB = int32(*(*uint16)(unsafe.Add(a, uint32(c)+708)))
	sD = HB & jn
	sE = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if sE&jn != 0 {
		goto km
	}
	if sD != 0 {
		goto S
	}
	jo = c + 704
	jp = 0
	HC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	jq = base.I32_extend16_s(sE)
	if jq < jp {
		goto kn
	}
	aa = jq >> 5
ko:
	HD = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if jq&2 != 0 {
		goto kp
	}
	jr = HD
kq:
	sF = 0
	if sF < aa {
		goto kr
	}
	js = sF
ks:
	sG = int32(*(*uint16)(unsafe.Add(a, uint32(jo)+4)))
	if sG&1 != 0 {
		goto kt
	}
	HE = *(*int32)(unsafe.Add(a, uint32(jo)+8))
	jt = base.I32_extend16_s(sG)
	if jt < 0 {
		goto ku
	}
	ej = jt >> 5
kv:
	if jp < ej {
		goto kw
	}
	ju = ej
kx:
	sH = ej - ju
	if aa < sH {
		goto ky
	}
	sI = sH
kz:
	sJ = 0
	if sJ <= aa {
		goto kA
	}
	bH = sJ
kB:
	if jr == 0 {
		goto kC
	}
	HF = *(*int32)(unsafe.Add(a, uint32(jo)+16))
	sK = aa & (aa >> 31) << 1
	jv = jr + sK
	if js < 0 {
		goto kD
	}
	sL = js
kE:
	if sL != bH {
		goto kF
	}
	sM = 1
	if bH == 0 {
		jw = sM
		goto bg
	}
	if jt&2 != 0 {
		goto kG
	}
	sN = HF
kH:
	sO = ju<<1 + sN
	if sO == jv {
		jw = sM
		goto bg
	}
	HH = Fn26970(m, sO, jv, bH)
	a = m.M
	jw = base.B2i32(HH == 0)
bg:
	ek = jw
U:
	if ek == 0 {
		goto S
	}
kI:
	HI = *(*int32)(unsafe.Add(a, uint32(c)+712))
	jx = int32(*(*int16)(unsafe.Add(a, uint32(c)+708)))
	if jx < 0 {
		goto kJ
	}
	jy = jx >> 5
kK:
	if jy != 7 {
		goto kL
	}
	HO = Fn26714(m, l)
	a = m.M
	HP = m.ExcPending
	if HP != 0 {
		goto a
	}
	HQ = *(*int32)(unsafe.Add(a, uint32(c)+700))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = HQ
kM:
	O = c + 704
	HR = m.G0
	i = HR - 144
	m.G0 = i
	HS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < HS {
		goto bh
	}
	HT = *(*int32)(unsafe.Add(a, uint32(O)+8))
	sQ = int32(*(*int16)(unsafe.Add(a, uint32(O)+4)))
	if sQ < 0 {
		goto kN
	}
	sR = sQ >> 5
kO:
	if sR == 7 {
		goto kP
	}
	S = Fn27087(m, i+124, d)
	a = m.M
	HU = m.ExcPending
	if HU != 0 {
		goto a
	}
	HV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < HV {
		goto bi
	}
	sT = 0
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = sT
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = 40
	*(*uint16)(unsafe.Add(a, uint32(i)+76)) = uint16(sT)
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = i + 77
	el = 7
kQ:
	HW = *(*int32)(unsafe.Add(a, uint32(O)+8))
	sU = int32(*(*int16)(unsafe.Add(a, uint32(O)+4)))
	if sU < 0 {
		goto kR
	}
	jA = sU >> 5
kS:
	if el < jA {
		goto kT
	}
	Iv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Iw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Ix = *(*int32)(unsafe.Add(a, uint32(S)+16))
	Iy = *(*int32)(unsafe.Add(a, uint32(S)+4))
	Fn24352(m, Iv, Iw, Ix, Iy, d)
	a = m.M
	Iz = m.ExcPending
	if Iz != 0 {
		goto a
	}
o:
	IA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+76)))
	if IA == 0 {
		goto bi
	}
	IB = *(*int32)(unsafe.Add(a, uint32(i)+68))
	Fn25474(m, IB)
	a = m.M
	IC = m.ExcPending
	if IC != 0 {
		goto a
	}
bi:
	ID = Fn27089(m, S)
	a = m.M
	IE = m.ExcPending
	if IE != 0 {
		goto a
	}
bh:
	m.G0 = i + 144
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	goto k
jz:
	sA = eh + 6
	goto jA
ki:
	HA = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(HA)
	goto kl
kj:
	sC = sB&31 | ei<<5
	goto kk
km:
	if sD != 0 {
		goto kI
	}
	goto S
kn:
	aa = HC
	goto ko
kp:
	jr = c + 162
	goto kq
kr:
	js = aa
	goto ks
kt:
	ek = 0
	goto U
ku:
	ej = HE
	goto kv
kw:
	ju = jp
	goto kx
ky:
	sI = aa
	goto kz
kA:
	bH = sI
	goto kB
kC:
	ek = base.B2i32(bH == 0)
	goto U
kD:
	HG = Fn26959(m, jv+sK)
	a = m.M
	sL = HG
	goto kE
kF:
	ek = 0
	goto U
kG:
	sN = c + 710
	goto kH
kU:
	IF = Fn26714(m, l)
	a = m.M
	IG = m.ExcPending
	if IG != 0 {
		goto a
	}
	IH = *(*int32)(unsafe.Add(a, uint32(c)+700))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = IH
	goto R
kJ:
	jy = HI
	goto kK
kL:
	if uint32(jy) < 8 {
		goto kU
	}
	HJ = *(*int32)(unsafe.Add(a, uint32(c)+720))
	if jx&2 != 0 {
		goto kV
	}
	sP = HJ + 14
kW:
	HK = int32(*(*uint16)(unsafe.Add(a, uint32(sP))))
	HL = Fn26714(m, l)
	a = m.M
	HM = m.ExcPending
	if HM != 0 {
		goto a
	}
	HN = *(*int32)(unsafe.Add(a, uint32(c)+700))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = HN
	if HK == 32 {
		goto kM
	}
	goto R
kV:
	sP = c + 724
	goto kW
kN:
	sR = HT
	goto kO
kP:
	jz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	sS = 0
	*(*int32)(unsafe.Add(a, uint32(jz)+44)) = sS
	*(*int32)(unsafe.Add(a, uint32(jz)+36)) = sS
	*(*int64)(unsafe.Add(a, uint32(jz)+24)) = 0
	goto bh
kR:
	jA = HW
	goto kS
kT:
	sV = 32
	bI = el + 1
	if -1 <= el {
		goto kX
	}
	bJ = 0
kY:
	jB = jA - bJ
	HX = *(*int32)(unsafe.Add(a, uint32(O)+16))
	sW = int32(*(*uint16)(unsafe.Add(a, uint32(O)+4)))
	if sW&2 != 0 {
		goto kZ
	}
	jC = HX
k0:
	HY = *(*int32)(unsafe.Add(a, uint32(O)+8))
	sX = base.I32_extend16_s(sW)
	if sX < 0 {
		goto k1
	}
	em = sX >> 5
k2:
	if bJ < em {
		goto k3
	}
	sY = em
k4:
	sZ = 0
	if sZ <= bJ {
		goto k5
	}
	jD = sZ
k6:
	s0 = 0
	HZ = m.G0
	jE = HZ - 16
	m.G0 = jE
	*(*uint16)(unsafe.Add(a, uint32(jE)+14)) = uint16(sV)
	s1 = em - jD
	if jB < s1 {
		goto k7
	}
	s2 = s1
k8:
	s3 = 0
	if s3 <= jB {
		goto k9
	}
	jF = s3
la:
	if jF <= 0 {
		eo = s0
		goto bj
	}
	s4 = jF << 1
	en = jC + jD<<1
lb:
	H0 = int32(*(*uint16)(unsafe.Add(a, uint32(en))))
	if sV == H0 {
		goto lc
	}
	s5 = 2
	s6 = s4 - s5
	if s6 != 0 {
		s4 = s6
		en = en + s5
		goto lb
	}
	eo = s0
bj:
	m.G0 = jE + 16
	if eo != 0 {
		goto ld
	}
	jG = -1
le:
	if jG < 0 {
		goto lf
	}
	jH = jG
lg:
	jI = 0
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = jI
	H2 = *(*int32)(unsafe.Add(a, uint32(i)+68))
	*(*uint8)(unsafe.Add(a, uint32(H2))) = uint8(jI)
	jJ = jH - bI
	H3 = m.G0
	aB = H3 - 16
	m.G0 = aB
	H4 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	s9 = int32(*(*uint16)(unsafe.Add(a, uint32(O)+4)))
	jK = base.I32_extend16_s(s9)
	if jK < jI {
		goto lh
	}
	ep = jK >> 5
li:
	if bI < ep {
		goto lj
	}
	ta = ep
lk:
	tb = 0
	if tb <= bI {
		goto ll
	}
	jL = tb
lm:
	if s9&17 == 0 {
		goto ln
	}
lo:
	jN = -2
	jO = c + 710
bk:
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = jO + jL<<1
	H5 = Fn26703(m, i+4, 0, aB+12, jN)
	a = m.M
	H6 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = H6
	m.G0 = aB + 16
	H7 = Fn25470(m, i+68, i+4, d)
	a = m.M
	H8 = m.ExcPending
	if H8 != 0 {
		goto a
	}
	H9 = Fn26714(m, i+4)
	a = m.M
	Ia = m.ExcPending
	if Ia != 0 {
		goto a
	}
	Ib = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < Ib {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if h == 0 {
		goto lp
	}
	tg = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	th = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if th != 0 {
		goto lq
	}
	tp = tg
lr:
	if tp&255 != 0 {
		goto ls
	}
	tq = 0
lt:
	tr = tq
lu:
	jR = tr
bl:
	if jR == 0 {
		an = 4096
		goto p
	}
	if h == 0 {
		goto lv
	}
	ts = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if tt != 0 {
		goto lw
	}
	tB = ts
lx:
	if tB&255 != 0 {
		goto ly
	}
	tC = 0
lz:
	tD = tC
lA:
	jU = tD
bm:
	if jU == 0 {
		an = 4097
		goto p
	}
	if h == 0 {
		goto lB
	}
	tE = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if tF != 0 {
		goto lC
	}
	tN = tE
lD:
	if tN&255 != 0 {
		goto lE
	}
	tO = 0
lF:
	tP = tO
lG:
	jX = tP
bn:
	if jX == 0 {
		an = 4098
		goto p
	}
	if h == 0 {
		goto lH
	}
	tQ = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if tR != 0 {
		goto lI
	}
	tZ = tQ
lJ:
	if tZ&255 != 0 {
		goto lK
	}
	t0 = 0
lL:
	t1 = t0
lM:
	j0 = t1
bo:
	if j0 == 0 {
		an = 4099
		goto p
	}
	if h == 0 {
		goto lN
	}
	t2 = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	t3 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if t3 != 0 {
		goto lO
	}
	ub = t2
lP:
	if ub&255 != 0 {
		goto lQ
	}
	uc = 0
lR:
	ud = uc
lS:
	j3 = ud
bp:
	if j3 == 0 {
		an = 4100
		goto p
	}
	ue = Fn25781(m, 4106, h)
	a = m.M
	Ic = m.ExcPending
	if Ic != 0 {
		goto a
	}
	if ue < 0 {
		goto lT
	}
	us = ue
lU:
	an = us
p:
	if an < 0 {
		goto lV
	}
	eB = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if -1 <= eB {
		goto lW
	}
lX:
	Ip = Fn27095(m, S, eB+1, d)
	a = m.M
	Iq = m.ExcPending
	if Iq != 0 {
		goto a
	}
	if Ip == 0 {
		goto lY
	}
	Ir = *(*int32)(unsafe.Add(a, uint32(S)+4))
	uH = Ir
lZ:
	Is = *(*int32)(unsafe.Add(a, uint32(S)+16))
	*(*int32)(unsafe.Add(a, uint32(Is+uH<<2))) = an
	It = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = It + 1
lY:
	Iu = *(*int32)(unsafe.Add(a, uint32(d)))
	if Iu <= 0 {
		el = jH
		goto kQ
	}
	goto o
kX:
	bJ = bI
	goto kY
kZ:
	jC = c + 710
	goto k0
k1:
	em = HY
	goto k2
k3:
	sY = bJ
	goto k4
k5:
	jD = sY
	goto k6
k7:
	s2 = jB
	goto k8
k9:
	jF = s2
	goto la
lc:
	eo = en
	goto bj
ld:
	jG = (eo - jC) >> 1
	goto le
lf:
	H1 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	s7 = int32(*(*int16)(unsafe.Add(a, uint32(O)+4)))
	if s7 < 0 {
		goto l0
	}
	s8 = s7 >> 5
l1:
	jH = s8
	goto lg
l0:
	s8 = H1
	goto l1
lh:
	ep = H4
	goto li
lj:
	ta = bI
	goto lk
ll:
	jL = ta
	goto lm
ln:
	tc = ep - jL
	if jJ < tc {
		goto l2
	}
	td = tc
l3:
	te = 0
	if te <= jJ {
		goto l4
	}
	jM = te
l5:
	if jK&2 != 0 {
		goto l6
	}
	tf = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if tf != 0 {
		jN = jM
		jO = tf
		goto bk
	}
	goto lo
l2:
	td = jJ
	goto l3
l4:
	jM = td
	goto l5
l6:
	jN = jM
	jO = c + 710
	goto bk
lp:
	jR = -1
	goto bl
lq:
	jP = h + 1
	jQ = 8875623
	bK = tg
	eq = th
l7:
	if bK&255 == 0 {
		goto l8
	}
	if uint32((eq-65)&255) < 26 {
		goto l9
	}
	ti = eq
ma:
	tj = 255
	if uint32((bK-65)&tj) < 26 {
		goto mb
	}
	tk = bK
mc:
	tl = ti&tj - tk&255
	if tl != 0 {
		tr = tl
		goto lu
	}
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(jQ))))
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(jP))))
	to = 1
	if tn != 0 {
		jP = jP + to
		jQ = jQ + to
		bK = tm
		eq = tn
		goto l7
	}
	tp = tm
	goto lr
l8:
	jR = 1
	goto bl
l9:
	ti = eq | 32
	goto ma
mb:
	tk = bK | 32
	goto mc
ls:
	tq = -1
	goto lt
lv:
	jU = -1
	goto bm
lw:
	jS = h + 1
	jT = 8488276
	bL = ts
	er = tt
md:
	if bL&255 == 0 {
		goto me
	}
	if uint32((er-65)&255) < 26 {
		goto mf
	}
	tu = er
mg:
	tv = 255
	if uint32((bL-65)&tv) < 26 {
		goto mh
	}
	tw = bL
mi:
	tx = tu&tv - tw&255
	if tx != 0 {
		tD = tx
		goto lA
	}
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(jT))))
	tz = int32(*(*uint8)(unsafe.Add(a, uint32(jS))))
	tA = 1
	if tz != 0 {
		jS = jS + tA
		jT = jT + tA
		bL = ty
		er = tz
		goto md
	}
	tB = ty
	goto lx
me:
	jU = 1
	goto bm
mf:
	tu = er | 32
	goto mg
mh:
	tw = bL | 32
	goto mi
ly:
	tC = -1
	goto lz
lB:
	jX = -1
	goto bn
lC:
	jV = h + 1
	jW = 8705797
	bM = tE
	es = tF
mj:
	if bM&255 == 0 {
		goto mk
	}
	if uint32((es-65)&255) < 26 {
		goto ml
	}
	tG = es
mm:
	tH = 255
	if uint32((bM-65)&tH) < 26 {
		goto mn
	}
	tI = bM
mo:
	tJ = tG&tH - tI&255
	if tJ != 0 {
		tP = tJ
		goto lG
	}
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(jW))))
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(jV))))
	tM = 1
	if tL != 0 {
		jV = jV + tM
		jW = jW + tM
		bM = tK
		es = tL
		goto mj
	}
	tN = tK
	goto lD
mk:
	jX = 1
	goto bn
ml:
	tG = es | 32
	goto mm
mn:
	tI = bM | 32
	goto mo
lE:
	tO = -1
	goto lF
lH:
	j0 = -1
	goto bo
lI:
	jY = h + 1
	jZ = 8412209
	bN = tQ
	et = tR
mp:
	if bN&255 == 0 {
		goto mq
	}
	if uint32((et-65)&255) < 26 {
		goto mr
	}
	tS = et
ms:
	tT = 255
	if uint32((bN-65)&tT) < 26 {
		goto mt
	}
	tU = bN
mu:
	tV = tS&tT - tU&255
	if tV != 0 {
		t1 = tV
		goto lM
	}
	tW = int32(*(*uint8)(unsafe.Add(a, uint32(jZ))))
	tX = int32(*(*uint8)(unsafe.Add(a, uint32(jY))))
	tY = 1
	if tX != 0 {
		jY = jY + tY
		jZ = jZ + tY
		bN = tW
		et = tX
		goto mp
	}
	tZ = tW
	goto lJ
mq:
	j0 = 1
	goto bo
mr:
	tS = et | 32
	goto ms
mt:
	tU = bN | 32
	goto mu
lK:
	t0 = -1
	goto lL
lN:
	j3 = -1
	goto bp
lO:
	j1 = h + 1
	j2 = 8476334
	bO = t2
	eu = t3
mv:
	if bO&255 == 0 {
		goto mw
	}
	if uint32((eu-65)&255) < 26 {
		goto mx
	}
	t4 = eu
my:
	t5 = 255
	if uint32((bO-65)&t5) < 26 {
		goto mz
	}
	t6 = bO
mA:
	t7 = t4&t5 - t6&255
	if t7 != 0 {
		ud = t7
		goto lS
	}
	t8 = int32(*(*uint8)(unsafe.Add(a, uint32(j2))))
	t9 = int32(*(*uint8)(unsafe.Add(a, uint32(j1))))
	ua = 1
	if t9 != 0 {
		j1 = j1 + ua
		j2 = j2 + ua
		bO = t8
		eu = t9
		goto mv
	}
	ub = t8
	goto lP
mw:
	j3 = 1
	goto bp
mx:
	t4 = eu | 32
	goto my
mz:
	t6 = bO | 32
	goto mA
lQ:
	uc = -1
	goto lR
lT:
	if h == 0 {
		goto mB
	}
	uf = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	ug = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ug != 0 {
		goto mC
	}
	uo = uf
mD:
	if uo&255 != 0 {
		goto mE
	}
	up = 0
mF:
	uq = up
mG:
	j6 = uq
bq:
	if j6 != 0 {
		goto mH
	}
	ur = 103
mI:
	us = ur
	goto lU
mB:
	j6 = -1
	goto bq
mC:
	j4 = h + 1
	j5 = 8519930
	bP = uf
	ev = ug
mJ:
	if bP&255 == 0 {
		goto mK
	}
	if uint32((ev-65)&255) < 26 {
		goto mL
	}
	uh = ev
mM:
	ui = 255
	if uint32((bP-65)&ui) < 26 {
		goto mN
	}
	uj = bP
mO:
	uk = uh&ui - uj&255
	if uk != 0 {
		uq = uk
		goto mG
	}
	ul = int32(*(*uint8)(unsafe.Add(a, uint32(j5))))
	um = int32(*(*uint8)(unsafe.Add(a, uint32(j4))))
	un = 1
	if um != 0 {
		j4 = j4 + un
		j5 = j5 + un
		bP = ul
		ev = um
		goto mJ
	}
	uo = ul
	goto mD
mK:
	j6 = 1
	goto bq
mL:
	uh = ev | 32
	goto mM
mN:
	uj = bP | 32
	goto mO
mE:
	up = -1
	goto mF
mH:
	ur = -1
	goto mI
lV:
	Id = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < Id {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8866857
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	Ie = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Ie == 0 {
		goto o
	}
	If = m.G0
	ew = If - 16
	m.G0 = ew
	ex = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ex != 0 {
		goto mP
	}
mQ:
	m.G0 = ew + 16
	goto o
mP:
	*(*int32)(unsafe.Add(a, uint32(ex))) = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(ex)+4)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bQ < 16 {
		ez = 0
		goto br
	}
	ey = bQ - 15
	Ig = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	j7 = int32(*(*int16)(unsafe.Add(a, uint32(bR)+4)))
	if j7 < 0 {
		goto mR
	}
	ut = j7 >> 5
mS:
	if uint32(ut) <= uint32(ey) {
		ez = ey
		goto br
	}
	Ih = *(*int32)(unsafe.Add(a, uint32(bR)+16))
	if j7&2 != 0 {
		goto mT
	}
	uu = Ih
mU:
	Ii = int32(*(*uint16)(unsafe.Add(a, uint32(ey<<1+uu))))
	if Ii&64512 == 56320 {
		goto mV
	}
	uv = ey
mW:
	ez = uv
br:
	uw = bQ - ez
	ux = 8
	uy = ex + ux
	Fn26735(m, bR, ez, uw, uy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ew)+12)) = uy
	uz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	uA = 0
	*(*uint16)(unsafe.Add(a, uint32(uz+uw<<1+ux))) = uint16(uA)
	bS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Ij = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	j8 = int32(*(*int16)(unsafe.Add(a, uint32(bS)+4)))
	if j8 < uA {
		goto mX
	}
	j9 = j8 >> 5
mY:
	ka = *(*int32)(unsafe.Add(a, uint32(b)+36))
	uB = j9 - ka
	if uB < 16 {
		eA = uB
		goto bs
	}
	uC = ka + 14
	if uint32(j9) <= uint32(uC) {
		eA = 15
		goto bs
	}
	Ik = *(*int32)(unsafe.Add(a, uint32(bS)+16))
	if j8&2 != 0 {
		goto mZ
	}
	uD = Ik
m0:
	Il = int32(*(*uint16)(unsafe.Add(a, uint32(uC<<1+uD))))
	if Il&64512 == 55296 {
		goto m1
	}
	uE = 15
m2:
	eA = uE
bs:
	uF = 40
	uG = uz + uF
	Fn26735(m, bS, ka, eA, uG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ew)+8)) = uG
	Im = *(*int32)(unsafe.Add(a, uint32(b)+20))
	In = 0
	*(*uint16)(unsafe.Add(a, uint32(Im+eA<<1+uF))) = uint16(In)
	goto mQ
mR:
	ut = Ig
	goto mS
mT:
	uu = bR + 6
	goto mU
mV:
	uv = bQ - 14
	goto mW
mX:
	j9 = Ij
	goto mY
mZ:
	uD = bS + 6
	goto m0
m1:
	uE = 14
	goto m2
lW:
	Io = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if eB < Io {
		uH = eB
		goto lZ
	}
	goto lX
j6:
	bU = IK
	goto j7
m3:
	eF = eC + 1
	IN = m.G0
	aC = IN - 16
	m.G0 = aC
	IO = *(*int32)(unsafe.Add(a, uint32(X)+8))
	uM = int32(*(*uint16)(unsafe.Add(a, uint32(X)+4)))
	kc = base.I32_extend16_s(uM)
	if kc < 0 {
		goto m4
	}
	eG = kc >> 5
m5:
	if v < eG {
		goto m6
	}
	uN = eG
m7:
	uO = 0
	if uO <= v {
		goto m8
	}
	kd = uO
m9:
	if uM&17 == 0 {
		goto na
	}
nb:
	kf = -2
	kg = X + 6
bt:
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = kg + kd<<1
	IP = Fn26703(m, bT, 0, aC+12, kf)
	a = m.M
	IQ = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = IQ
	m.G0 = aC + 16
	Fn26676(m, n, bT, d)
	a = m.M
	IR = m.ExcPending
	if IR != 0 {
		goto a
	}
	bW = v + eF
	IS = Fn26714(m, bT)
	a = m.M
	IT = m.ExcPending
	if IT != 0 {
		goto a
	}
	IU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < IU {
		goto nc
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u7 = *(*int32)(unsafe.Add(a, uint32(eM)+8))
	eN = int32(*(*int16)(unsafe.Add(a, uint32(eM)+4)))
	u8 = eN >> 5
	if eN < 0 {
		goto nd
	}
	kl = u8
ne:
	if kl <= bW {
		ab = bW
		eQ = eN
		eR = eM
		ks = u7
		kt = u8
		goto bu
	}
	eO = bW
	u9 = eN
	km = eM
	va = kl
	kn = eD + 2
nf:
	if uint32(eO) < uint32(va) {
		goto ng
	}
	aD = 65535
nh:
	ko = 0
	if aD < ko {
		kp = ko
		goto bv
	}
	if uint32(aD) <= 255 {
		goto ni
	}
	if 27 < uint32(aD-8206) {
		kp = ko
		goto bv
	}
	kp = base.B2i32(uint32(aD-8232) < 4294967272)
bv:
	vc = kp
nj:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if vc == 0 {
		goto nk
	}
	kq = eO + 1
	ve = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	eP = int32(*(*int16)(unsafe.Add(a, uint32(ao)+4)))
	vf = eP >> 5
	if eP < 0 {
		goto nl
	}
	kr = vf
nm:
	if kq < kr {
		eO = kq
		u9 = eP
		km = ao
		va = kr
		kn = kn + 2
		goto nf
	}
	ab = kq
	eQ = eP
	eR = ao
	ks = ve
	kt = vf
bu:
	if eQ < 0 {
		goto nn
	}
	vg = kt
no:
	if uint32(ab) < uint32(vg) {
		goto np
	}
nq:
	Jb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < Jb {
		Y = ab
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8642671
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	Jc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Jc == 0 {
		Y = ab
		goto f
	}
	Jd = m.G0
	eS = Jd - 16
	m.G0 = eS
	eT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if eT != 0 {
		goto nr
	}
ns:
	m.G0 = eS + 16
	Y = ab
	goto f
kd:
	uK = bV - 1
	if uK == 0 {
		goto m3
	}
	eE = uK
	goto T
kc:
	eE = bV + 1
	goto T
ka:
	uJ = X + 6
	goto kb
m4:
	eG = IO
	goto m5
m6:
	uN = v
	goto m7
m8:
	kd = uN
	goto m9
na:
	uP = eG - kd
	if eF < uP {
		goto nt
	}
	uQ = uP
nu:
	uR = 0
	if uR <= eF {
		goto nv
	}
	ke = uR
nw:
	if kc&2 != 0 {
		goto nx
	}
	uS = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if uS != 0 {
		kf = ke
		kg = uS
		goto bt
	}
	goto nb
nt:
	uQ = eF
	goto nu
nv:
	ke = uQ
	goto nw
nx:
	kf = ke
	kg = X + 6
	goto bt
nc:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8642727
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	IV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if IV == 0 {
		Y = bW
		goto f
	}
	IW = m.G0
	eH = IW - 16
	m.G0 = eH
	eI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if eI != 0 {
		goto ny
	}
nz:
	m.G0 = eH + 16
	Y = bW
	goto f
ny:
	*(*int32)(unsafe.Add(a, uint32(eI))) = 0
	bX = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(eI)+4)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bX < 16 {
		eK = 0
		goto bw
	}
	eJ = bX - 15
	IX = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	kh = int32(*(*int16)(unsafe.Add(a, uint32(bY)+4)))
	if kh < 0 {
		goto nA
	}
	uT = kh >> 5
nB:
	if uint32(uT) <= uint32(eJ) {
		eK = eJ
		goto bw
	}
	IY = *(*int32)(unsafe.Add(a, uint32(bY)+16))
	if kh&2 != 0 {
		goto nC
	}
	uU = IY
nD:
	IZ = int32(*(*uint16)(unsafe.Add(a, uint32(eJ<<1+uU))))
	if IZ&64512 == 56320 {
		goto nE
	}
	uV = eJ
nF:
	eK = uV
bw:
	uW = bX - eK
	uX = 8
	uY = eI + uX
	Fn26735(m, bY, eK, uW, uY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eH)+12)) = uY
	uZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u0 = 0
	*(*uint16)(unsafe.Add(a, uint32(uZ+uW<<1+uX))) = uint16(u0)
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I0 = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	ki = int32(*(*int16)(unsafe.Add(a, uint32(bZ)+4)))
	if ki < u0 {
		goto nG
	}
	kj = ki >> 5
nH:
	kk = *(*int32)(unsafe.Add(a, uint32(b)+36))
	u1 = kj - kk
	if u1 < 16 {
		eL = u1
		goto bx
	}
	u2 = kk + 14
	if uint32(kj) <= uint32(u2) {
		eL = 15
		goto bx
	}
	I1 = *(*int32)(unsafe.Add(a, uint32(bZ)+16))
	if ki&2 != 0 {
		goto nI
	}
	u3 = I1
nJ:
	I2 = int32(*(*uint16)(unsafe.Add(a, uint32(u2<<1+u3))))
	if I2&64512 == 55296 {
		goto nK
	}
	u4 = 15
nL:
	eL = u4
bx:
	u5 = 40
	u6 = uZ + u5
	Fn26735(m, bZ, kk, eL, u6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eH)+8)) = u6
	I3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	I4 = 0
	*(*uint16)(unsafe.Add(a, uint32(I3+eL<<1+u5))) = uint16(I4)
	goto nz
nA:
	uT = IX
	goto nB
nC:
	uU = bY + 6
	goto nD
nE:
	uV = bX - 14
	goto nF
nG:
	kj = I0
	goto nH
nI:
	u3 = bZ + 6
	goto nJ
nK:
	u4 = 14
	goto nL
nd:
	kl = u7
	goto ne
ng:
	I5 = *(*int32)(unsafe.Add(a, uint32(km)+16))
	if u9&2 != 0 {
		goto nM
	}
	vb = I5
nN:
	I6 = int32(*(*uint16)(unsafe.Add(a, uint32(vb+kn))))
	aD = I6
	goto nh
nM:
	vb = km + 6
	goto nN
ni:
	I7 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[66]))))
	vc = int32(uint32(I7)>>2) & 1
	goto nj
nk:
	vd = int32(*(*int16)(unsafe.Add(a, uint32(ao)+4)))
	I8 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	ab = eO
	eQ = vd
	eR = ao
	ks = I8
	kt = vd >> 5
	goto bu
nl:
	kr = ve
	goto nm
nO:
	Y = ab + 1
	goto f
nn:
	vg = ks
	goto no
np:
	I9 = *(*int32)(unsafe.Add(a, uint32(eR)+16))
	if eQ&2 != 0 {
		goto nP
	}
	vh = I9
nQ:
	Ja = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1+vh))))
	if Ja == 93 {
		goto nO
	}
	goto nq
nP:
	vh = eR + 6
	goto nQ
nr:
	*(*int32)(unsafe.Add(a, uint32(eT))) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(eT)+4)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if b0 < 16 {
		eV = 0
		goto by
	}
	eU = b0 - 15
	Je = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	ku = int32(*(*int16)(unsafe.Add(a, uint32(b1)+4)))
	if ku < 0 {
		goto nR
	}
	vi = ku >> 5
nS:
	if uint32(vi) <= uint32(eU) {
		eV = eU
		goto by
	}
	Jf = *(*int32)(unsafe.Add(a, uint32(b1)+16))
	if ku&2 != 0 {
		goto nT
	}
	vj = Jf
nU:
	Jg = int32(*(*uint16)(unsafe.Add(a, uint32(eU<<1+vj))))
	if Jg&64512 == 56320 {
		goto nV
	}
	vk = eU
nW:
	eV = vk
by:
	vl = b0 - eV
	vm = 8
	vn = eT + vm
	Fn26735(m, b1, eV, vl, vn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eS)+12)) = vn
	vo = *(*int32)(unsafe.Add(a, uint32(b)+20))
	vp = 0
	*(*uint16)(unsafe.Add(a, uint32(vo+vl<<1+vm))) = uint16(vp)
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Jh = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	kv = int32(*(*int16)(unsafe.Add(a, uint32(b2)+4)))
	if kv < vp {
		goto nX
	}
	kw = kv >> 5
nY:
	kx = *(*int32)(unsafe.Add(a, uint32(b)+36))
	vq = kw - kx
	if vq < 16 {
		eW = vq
		goto bz
	}
	vr = kx + 14
	if uint32(kw) <= uint32(vr) {
		eW = 15
		goto bz
	}
	Ji = *(*int32)(unsafe.Add(a, uint32(b2)+16))
	if kv&2 != 0 {
		goto nZ
	}
	vs = Ji
n0:
	Jj = int32(*(*uint16)(unsafe.Add(a, uint32(vr<<1+vs))))
	if Jj&64512 == 55296 {
		goto n1
	}
	vt = 15
n2:
	eW = vt
bz:
	vu = 40
	vv = vo + vu
	Fn26735(m, b2, kx, eW, vv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eS)+8)) = vv
	Jk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Jl = 0
	*(*uint16)(unsafe.Add(a, uint32(Jk+eW<<1+vu))) = uint16(Jl)
	goto ns
nR:
	vi = Je
	goto nS
nT:
	vj = b1 + 6
	goto nU
nV:
	vk = b0 - 14
	goto nW
nX:
	kw = Jh
	goto nY
nZ:
	vs = b2 + 6
	goto n0
n1:
	vt = 14
	goto n2
ke:
	*(*int32)(unsafe.Add(a, uint32(eZ))) = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(eZ)+4)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if b3 < 16 {
		e1 = 0
		goto bA
	}
	e0 = b3 - 15
	Jp = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	ky = int32(*(*int16)(unsafe.Add(a, uint32(b4)+4)))
	if ky < 0 {
		goto n3
	}
	vw = ky >> 5
n4:
	if uint32(vw) <= uint32(e0) {
		e1 = e0
		goto bA
	}
	Jq = *(*int32)(unsafe.Add(a, uint32(b4)+16))
	if ky&2 != 0 {
		goto n5
	}
	vx = Jq
n6:
	Jr = int32(*(*uint16)(unsafe.Add(a, uint32(e0<<1+vx))))
	if Jr&64512 == 56320 {
		goto n7
	}
	vy = e0
n8:
	e1 = vy
bA:
	vz = b3 - e1
	vA = 8
	vB = eZ + vA
	Fn26735(m, b4, e1, vz, vB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eY)+12)) = vB
	vC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	vD = 0
	*(*uint16)(unsafe.Add(a, uint32(vC+vz<<1+vA))) = uint16(vD)
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Js = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	kz = int32(*(*int16)(unsafe.Add(a, uint32(b5)+4)))
	if kz < vD {
		goto n9
	}
	kA = kz >> 5
oa:
	kB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	vE = kA - kB
	if vE < 16 {
		e2 = vE
		goto bB
	}
	vF = kB + 14
	if uint32(kA) <= uint32(vF) {
		e2 = 15
		goto bB
	}
	Jt = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	if kz&2 != 0 {
		goto ob
	}
	vG = Jt
oc:
	Ju = int32(*(*uint16)(unsafe.Add(a, uint32(vF<<1+vG))))
	if Ju&64512 == 55296 {
		goto od
	}
	vH = 15
oe:
	e2 = vH
bB:
	vI = 40
	vJ = vC + vI
	Fn26735(m, b5, kB, e2, vJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eY)+8)) = vJ
	Jv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Jw = 0
	*(*uint16)(unsafe.Add(a, uint32(Jv+e2<<1+vI))) = uint16(Jw)
	goto kf
n3:
	vw = Jp
	goto n4
n5:
	vx = b4 + 6
	goto n6
n7:
	vy = b3 - 14
	goto n8
n9:
	kA = Js
	goto oa
ob:
	vG = b5 + 6
	goto oc
od:
	vH = 14
	goto oe
kg:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 23934250
	o = c + 632
	Jy = 8
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(Jy)
	*(*int32)(unsafe.Add(a, uint32(o))) = 24309316
	kC = *(*int32)(unsafe.Add(a, uint32(c+152)))
	if kC == 0 {
		goto of
	}
	e3 = Fn26959(m, kC)
	a = m.M
	vK = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if e3 <= 1023 {
		goto og
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = e3
	vL = vK | -32
oh:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = kC
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(vL)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = e3 + 1
oi:
	vM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+708)))
	if vM&1 != 0 {
		goto oj
	}
	vN = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if vN&1 != 0 {
		goto bC
	}
	JB = *(*int32)(unsafe.Add(a, uint32(c)+712))
	vO = base.I32_extend16_s(vM)
	if vO < 0 {
		goto ok
	}
	kD = vO >> 5
ol:
	JC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	kE = base.I32_extend16_s(vN)
	if kE < 0 {
		goto om
	}
	vP = kE >> 5
on:
	if kD != vP {
		goto bC
	}
	vQ = c + 704
	JD = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if kE&2 != 0 {
		goto oo
	}
	vR = JD
op:
	JE = *(*int32)(unsafe.Add(a, uint32(vQ)+16))
	JF = int32(*(*uint16)(unsafe.Add(a, uint32(vQ)+4)))
	if JF&2 != 0 {
		goto oq
	}
	vS = JE
or:
	JG = Fn28009(m, vS, vR, kD<<1)
	a = m.M
	vT = base.B2i32(base.B2i32(JG == 0) != 0)
os:
	JH = Fn26714(m, o)
	a = m.M
	JI = m.ExcPending
	if JI != 0 {
		goto a
	}
	JJ = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = JJ
	if vT&1 == 0 {
		goto bD
	}
	vU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	JK = *(*int32)(unsafe.Add(a, uint32(vU)))
	JL = *(*int32)(unsafe.Add(a, uint32(JK)+24))
	m.T0[JL].(func(*base.Module, int32, int32, int32, int32))(m, vU, n, b+24, d)
	a = m.M
	JM = m.ExcPending
	if JM != 0 {
		goto a
	}
	JN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < JN {
		goto bE
	}
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	goto kh
of:
	Jz = 2
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(Jz)
	goto oi
og:
	vL = vK&31 | e3<<5
	goto oh
ot:
	Ke = Fn26607(m, n)
	a = m.M
	Kf = m.ExcPending
	if Kf != 0 {
		goto a
	}
	goto Q
bE:
	J5 = m.G0
	e6 = J5 - 16
	m.G0 = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if e7 != 0 {
		goto ou
	}
ov:
	m.G0 = e6 + 16
	goto bF
bD:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 23934268
	kF = c + 704
	w = c + 632
	JR = 8
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(JR)
	*(*int32)(unsafe.Add(a, uint32(w))) = 24309316
	kG = *(*int32)(unsafe.Add(a, uint32(c+148)))
	if kG == 0 {
		goto ow
	}
	e4 = Fn26959(m, kG)
	a = m.M
	vV = int32(*(*uint16)(unsafe.Add(a, uint32(w)+4)))
	if e4 <= 1023 {
		goto ox
	}
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = e4
	vW = vV | -32
oy:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = kG
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(vW)
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = e4 + 1
oz:
	vX = 0
	vY = int32(*(*uint16)(unsafe.Add(a, uint32(kF)+4)))
	if vY&1 != 0 {
		goto oA
	}
	vZ = int32(*(*uint16)(unsafe.Add(a, uint32(w)+4)))
	if vZ&1 != 0 {
		e5 = vX
		goto V
	}
	JU = *(*int32)(unsafe.Add(a, uint32(kF)+8))
	v0 = base.I32_extend16_s(vY)
	if v0 < 0 {
		goto oB
	}
	kH = v0 >> 5
oC:
	JV = *(*int32)(unsafe.Add(a, uint32(w)+8))
	kI = base.I32_extend16_s(vZ)
	if kI < 0 {
		goto oD
	}
	v1 = kI >> 5
oE:
	if kH != v1 {
		e5 = vX
		goto V
	}
	JW = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if kI&2 != 0 {
		goto oF
	}
	v2 = JW
oG:
	JX = Fn26726(m, kF, v2, kH)
	a = m.M
	e5 = base.B2i32(JX != 0)
V:
	JY = Fn26714(m, w)
	a = m.M
	JZ = m.ExcPending
	if JZ != 0 {
		goto a
	}
	J0 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = J0
	if e5&1 == 0 {
		goto ot
	}
	v3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	J1 = *(*int32)(unsafe.Add(a, uint32(v3)))
	J2 = *(*int32)(unsafe.Add(a, uint32(J1)+20))
	m.T0[J2].(func(*base.Module, int32, int32, int32, int32))(m, v3, n, b+24, d)
	a = m.M
	J3 = m.ExcPending
	if J3 != 0 {
		goto a
	}
	J4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if J4 <= 0 {
		goto bF
	}
	goto bE
bC:
	JO = Fn26714(m, o)
	a = m.M
	JP = m.ExcPending
	if JP != 0 {
		goto a
	}
	JQ = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = JQ
	goto bD
oj:
	JA = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	vT = JA
	goto os
ok:
	kD = JB
	goto ol
om:
	vP = JC
	goto on
oo:
	vR = c + 638
	goto op
oq:
	vS = c + 710
	goto or
ow:
	JS = 2
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(JS)
	goto oz
ox:
	vW = vV&31 | e4<<5
	goto oy
oA:
	JT = int32(*(*uint16)(unsafe.Add(a, uint32(w)+4)))
	e5 = JT
	goto V
oB:
	kH = JU
	goto oC
oD:
	v1 = JV
	goto oE
oF:
	v2 = c + 638
	goto oG
ou:
	*(*int32)(unsafe.Add(a, uint32(e7))) = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(e7)+4)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if b6 < 16 {
		e9 = 0
		goto bG
	}
	e8 = b6 - 15
	J6 = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	kJ = int32(*(*int16)(unsafe.Add(a, uint32(b7)+4)))
	if kJ < 0 {
		goto oH
	}
	v4 = kJ >> 5
oI:
	if uint32(v4) <= uint32(e8) {
		e9 = e8
		goto bG
	}
	J7 = *(*int32)(unsafe.Add(a, uint32(b7)+16))
	if kJ&2 != 0 {
		goto oJ
	}
	v5 = J7
oK:
	J8 = int32(*(*uint16)(unsafe.Add(a, uint32(e8<<1+v5))))
	if J8&64512 == 56320 {
		goto oL
	}
	v6 = e8
oM:
	e9 = v6
bG:
	v7 = b6 - e9
	v8 = 8
	v9 = e7 + v8
	Fn26735(m, b7, e9, v7, v9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e6)+12)) = v9
	wa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	wb = 0
	*(*uint16)(unsafe.Add(a, uint32(wa+v7<<1+v8))) = uint16(wb)
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J9 = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	kK = int32(*(*int16)(unsafe.Add(a, uint32(b8)+4)))
	if kK < wb {
		goto oN
	}
	kL = kK >> 5
oO:
	kM = *(*int32)(unsafe.Add(a, uint32(b)+36))
	wc = kL - kM
	if wc < 16 {
		fa = wc
		goto bH
	}
	wd = kM + 14
	if uint32(kL) <= uint32(wd) {
		fa = 15
		goto bH
	}
	Ka = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	if kK&2 != 0 {
		goto oP
	}
	we = Ka
oQ:
	Kb = int32(*(*uint16)(unsafe.Add(a, uint32(wd<<1+we))))
	if Kb&64512 == 55296 {
		goto oR
	}
	wf = 15
oS:
	fa = wf
bH:
	wg = 40
	wh = wa + wg
	Fn26735(m, b8, kM, fa, wh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e6)+8)) = wh
	Kc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Kd = 0
	*(*uint16)(unsafe.Add(a, uint32(Kc+fa<<1+wg))) = uint16(Kd)
	goto ov
oH:
	v4 = J6
	goto oI
oJ:
	v5 = b7 + 6
	goto oK
oL:
	v6 = b6 - 14
	goto oM
oN:
	kL = J9
	goto oO
oP:
	we = b8 + 6
	goto oQ
oR:
	wf = 14
	goto oS
jR:
	Km = 2
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(Km)
	goto jU
jS:
	wj = wi&31 | fb<<5
	goto jT
bf:
	KD = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+160)) = uint16(KD)
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = 24309316
	kQ = c + 704
	kR = 0
	KE = *(*int32)(unsafe.Add(a, uint32(c)+712))
	wv = int32(*(*int16)(unsafe.Add(a, uint32(c)+708)))
	if wv < kR {
		goto oT
	}
	fc = wv >> 5
oU:
	ww = int32(*(*uint16)(unsafe.Add(a, uint32(kQ)+4)))
	if ww&1 != 0 {
		goto oV
	}
	KF = *(*int32)(unsafe.Add(a, uint32(kQ)+16))
	kS = base.I32_extend16_s(ww)
	if kS&2 != 0 {
		goto oW
	}
	kT = KF
oX:
	KG = *(*int32)(unsafe.Add(a, uint32(kQ)+8))
	if kS < 0 {
		goto oY
	}
	fd = kS >> 5
oZ:
	if kR < fd {
		goto o0
	}
	kU = fd
o1:
	wx = fd - kU
	if fc < wx {
		goto o2
	}
	wy = wx
o3:
	wz = 0
	if wz <= fc {
		goto o4
	}
	wA = wz
o5:
	wB = Fn26962(m, kT+kU<<1, 32, wA)
	a = m.M
	if wB != 0 {
		goto o6
	}
	wC = -1
o7:
	ac = wC
o8:
	if ac < 0 {
		goto q
	}
	wD = c + 156
	KH = int32(*(*uint8)(unsafe.Add(a, uint32(wD)+4)))
	if KH&1 != 0 {
		goto o9
	}
pa:
	wE = 0
	KJ = *(*int32)(unsafe.Add(a, uint32(c)+164))
	wF = int32(*(*int16)(unsafe.Add(a, uint32(c)+160)))
	if wF < wE {
		goto pb
	}
	wG = wF >> 5
pc:
	wH = ac + 1
	KK = *(*int32)(unsafe.Add(a, uint32(c)+712))
	wI = int32(*(*int16)(unsafe.Add(a, uint32(c)+708)))
	if wI < 0 {
		goto pd
	}
	fe = wI >> 5
pe:
	if wH < fe {
		goto pf
	}
	kV = fe
pg:
	KL = Fn26751(m, c+156, wE, wG, c+704, kV, fe-kV)
	a = m.M
	KM = m.ExcPending
	if KM != 0 {
		goto a
	}
	b9 = int32(*(*int16)(unsafe.Add(a, uint32(c)+708)))
	if ac != 0 {
		goto bI
	}
	if b9&1 == 0 {
		goto bI
	}
	wJ = c + 704
	KN = int32(*(*uint8)(unsafe.Add(a, uint32(wJ)+4)))
	if KN&1 != 0 {
		goto ph
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+628)) = 23933922
	q = c + 632
	KS = 8
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(KS)
	*(*int32)(unsafe.Add(a, uint32(q))) = 24309316
	kW = *(*int32)(unsafe.Add(a, uint32(c+628)))
	if kW == 0 {
		goto pi
	}
	ff = Fn26959(m, kW)
	a = m.M
	wL = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if ff <= 1023 {
		goto pj
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ff
	wM = wL | -32
pk:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = kW
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(wM)
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ff + 1
pl:
	wN = int32(*(*uint16)(unsafe.Add(a, uint32(c)+708)))
	if wN&1 != 0 {
		goto pm
	}
	wO = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if wO&1 != 0 {
		goto A
	}
	KV = *(*int32)(unsafe.Add(a, uint32(c)+712))
	wP = base.I32_extend16_s(wN)
	if wP < 0 {
		goto pn
	}
	kX = wP >> 5
po:
	KW = *(*int32)(unsafe.Add(a, uint32(q)+8))
	kY = base.I32_extend16_s(wO)
	if kY < 0 {
		goto pp
	}
	wQ = kY >> 5
pq:
	if kX != wQ {
		goto A
	}
	wR = c + 704
	KX = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if kY&2 != 0 {
		goto pr
	}
	wS = KX
ps:
	KY = *(*int32)(unsafe.Add(a, uint32(wR)+16))
	KZ = int32(*(*uint16)(unsafe.Add(a, uint32(wR)+4)))
	if KZ&2 != 0 {
		goto pt
	}
	wT = KY
pu:
	K0 = Fn28009(m, wT, wS, kX<<1)
	a = m.M
	if base.B2i32(K0 == 0) == 0 {
		goto A
	}
pv:
	K1 = *(*int32)(unsafe.Add(a, uint32(c)+164))
	wU = int32(*(*int16)(unsafe.Add(a, uint32(c)+160)))
	K2 = Fn26714(m, q)
	a = m.M
	K3 = m.ExcPending
	if K3 != 0 {
		goto a
	}
	K4 = *(*int32)(unsafe.Add(a, uint32(c)+628))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = K4
	if wU < 0 {
		goto pw
	}
	wV = wU >> 5
px:
	if wV != 1 {
		goto bJ
	}
	K5 = *(*int32)(unsafe.Add(a, uint32(c)+164))
	kZ = int32(*(*int16)(unsafe.Add(a, uint32(c)+160)))
	if kZ < 0 {
		goto py
	}
	wW = kZ >> 5
pz:
	if wW == 0 {
		goto c
	}
	K6 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if kZ&2 != 0 {
		goto pA
	}
	wX = K6
pB:
	k0 = int32(*(*uint16)(unsafe.Add(a, uint32(wX))))
	if k0 != 73 {
		goto pC
	}
	k1 = 15
pD:
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	K7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if K7 <= 0 {
		goto pE
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
d:
	Qk = Fn26714(m, c+156)
	a = m.M
	Ql = m.ExcPending
	if Ql != 0 {
		goto a
	}
	goto k
be:
	KA = Fn26714(m, p)
	a = m.M
	KB = m.ExcPending
	if KB != 0 {
		goto a
	}
	KC = *(*int32)(unsafe.Add(a, uint32(c)+696))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = KC
	goto bf
jV:
	Kn = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	wr = Kn
	goto j4
jW:
	kO = Ko
	goto jX
jY:
	wn = Kp
	goto jZ
j0:
	wp = c + 162
	goto j1
j2:
	wq = c + 710
	goto j3
j5:
	switch int32(18) {
	case 0:
		goto pF
	default:
	case 17:
		goto pG
	case 18:
		goto pH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto z
pF:
	wu = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = (wt^wu)&ws ^ wu
	goto z
pG:
	Kz = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = Kz & -2049
	goto z
pH:
	Ky = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = Ky | ws
	goto z
oT:
	fc = KE
	goto oU
oV:
	ac = -1
	goto o8
oW:
	kT = c + 710
	goto oX
oY:
	fd = KG
	goto oZ
o0:
	kU = kR
	goto o1
o2:
	wy = fc
	goto o3
o4:
	wA = wy
	goto o5
o6:
	wC = (wB - kT) >> 1
	goto o7
o9:
	KI = 2
	*(*uint16)(unsafe.Add(a, uint32(wD)+4)) = uint16(KI)
	goto pa
pb:
	wG = KJ
	goto pc
pd:
	fe = KK
	goto pe
pf:
	kV = wH
	goto pg
bI:
	KP = *(*int32)(unsafe.Add(a, uint32(c)+712))
	if b9 < 0 {
		goto pI
	}
	wK = b9 >> 5
pJ:
	if uint32(wK) <= uint32(ac) {
		goto q
	}
	if uint32(ac) <= 1023 {
		goto pK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = ac
	KR = b9 | 65504
	*(*uint16)(unsafe.Add(a, uint32(c)+708)) = uint16(KR)
	goto q
ph:
	KO = 2
	*(*uint16)(unsafe.Add(a, uint32(wJ)+4)) = uint16(KO)
	goto q
pI:
	wK = KP
	goto pJ
pK:
	KQ = b9&31 | ac<<5
	*(*uint16)(unsafe.Add(a, uint32(c)+708)) = uint16(KQ)
	goto q
pi:
	KT = 2
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(KT)
	goto pl
pj:
	wM = wL&31 | ff<<5
	goto pk
c:
	Qm = Fn26714(m, c+156)
	a = m.M
	Qn = m.ExcPending
	if Qn != 0 {
		goto a
	}
	goto Q
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+624)) = 23933940
	r = c + 632
	Lc = 8
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(Lc)
	*(*int32)(unsafe.Add(a, uint32(r))) = 24309316
	k3 = *(*int32)(unsafe.Add(a, uint32(c+624)))
	if k3 == 0 {
		goto pL
	}
	fg = Fn26959(m, k3)
	a = m.M
	w0 = int32(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	if fg <= 1023 {
		goto pM
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = fg
	w1 = w0 | -32
pN:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = k3
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(w1)
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = fg + 1
pO:
	w2 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+708)))
	if w2&1 != 0 {
		goto pP
	}
	w3 = int32(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	if w3&1 != 0 {
		goto bK
	}
	Lf = *(*int32)(unsafe.Add(a, uint32(c)+712))
	w4 = base.I32_extend16_s(w2)
	if w4 < 0 {
		goto pQ
	}
	k4 = w4 >> 5
pR:
	Lg = *(*int32)(unsafe.Add(a, uint32(r)+8))
	k5 = base.I32_extend16_s(w3)
	if k5 < 0 {
		goto pS
	}
	w5 = k5 >> 5
pT:
	if k4 != w5 {
		goto bK
	}
	w6 = c + 704
	Lh = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if k5&2 != 0 {
		goto pU
	}
	w7 = Lh
pV:
	Li = *(*int32)(unsafe.Add(a, uint32(w6)+16))
	Lj = int32(*(*uint16)(unsafe.Add(a, uint32(w6)+4)))
	if Lj&2 != 0 {
		goto pW
	}
	w8 = Li
pX:
	Lk = Fn28009(m, w8, w7, k4<<1)
	a = m.M
	w9 = base.B2i32(base.B2i32(Lk == 0) != 0)
pY:
	Ll = Fn26714(m, r)
	a = m.M
	Lm = m.ExcPending
	if Lm != 0 {
		goto a
	}
	Ln = *(*int32)(unsafe.Add(a, uint32(c)+624))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = Ln
	if w9&1 == 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(c)+620)) = 23933960
	k6 = c + 156
	x = c + 632
	Lo = 8
	*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(Lo)
	*(*int32)(unsafe.Add(a, uint32(x))) = 24309316
	k7 = *(*int32)(unsafe.Add(a, uint32(c+620)))
	if k7 == 0 {
		goto pZ
	}
	fh = Fn26959(m, k7)
	a = m.M
	xa = int32(*(*uint16)(unsafe.Add(a, uint32(x)+4)))
	if fh <= 1023 {
		goto p0
	}
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = fh
	xb = xa | -32
p1:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = k7
	*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(xb)
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = fh + 1
p2:
	xc = 0
	xd = int32(*(*uint16)(unsafe.Add(a, uint32(k6)+4)))
	if xd&1 != 0 {
		goto p3
	}
	xe = int32(*(*uint16)(unsafe.Add(a, uint32(x)+4)))
	if xe&1 != 0 {
		fi = xc
		goto X
	}
	Lr = *(*int32)(unsafe.Add(a, uint32(k6)+8))
	xf = base.I32_extend16_s(xd)
	if xf < 0 {
		goto p4
	}
	k8 = xf >> 5
p5:
	Ls = *(*int32)(unsafe.Add(a, uint32(x)+8))
	k9 = base.I32_extend16_s(xe)
	if k9 < 0 {
		goto p6
	}
	xg = k9 >> 5
p7:
	if k8 != xg {
		fi = xc
		goto X
	}
	Lt = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if k9&2 != 0 {
		goto p8
	}
	xh = Lt
p9:
	Lu = Fn26726(m, k6, xh, k8)
	a = m.M
	fi = base.B2i32(Lu != 0)
X:
	Lv = Fn26714(m, x)
	a = m.M
	Lw = m.ExcPending
	if Lw != 0 {
		goto a
	}
	Lx = *(*int32)(unsafe.Add(a, uint32(c)+620))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Lx
	if fi&1 != 0 {
		goto qa
	}
	*(*int32)(unsafe.Add(a, uint32(c)+616)) = 23933988
	la = c + 156
	y = c + 632
	Ly = 8
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(Ly)
	*(*int32)(unsafe.Add(a, uint32(y))) = 24309316
	lb = *(*int32)(unsafe.Add(a, uint32(c+616)))
	if lb == 0 {
		goto qb
	}
	fj = Fn26959(m, lb)
	a = m.M
	xi = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	if fj <= 1023 {
		goto qc
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = fj
	xj = xi | -32
qd:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = lb
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(xj)
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = fj + 1
qe:
	xk = 0
	xl = int32(*(*uint16)(unsafe.Add(a, uint32(la)+4)))
	if xl&1 != 0 {
		goto qf
	}
	xm = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	if xm&1 != 0 {
		fk = xk
		goto Y
	}
	LB = *(*int32)(unsafe.Add(a, uint32(la)+8))
	xn = base.I32_extend16_s(xl)
	if xn < 0 {
		goto qg
	}
	lc = xn >> 5
qh:
	LC = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ld = base.I32_extend16_s(xm)
	if ld < 0 {
		goto qi
	}
	xo = ld >> 5
qj:
	if lc != xo {
		fk = xk
		goto Y
	}
	LD = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if ld&2 != 0 {
		goto qk
	}
	xp = LD
ql:
	LE = Fn26726(m, la, xp, lc)
	a = m.M
	fk = base.B2i32(LE != 0)
Y:
	LF = Fn26714(m, y)
	a = m.M
	LG = m.ExcPending
	if LG != 0 {
		goto a
	}
	LH = *(*int32)(unsafe.Add(a, uint32(c)+616))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = LH
	if fk&1 == 0 {
		goto c
	}
	xq = 20
qm:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	LI = *(*int32)(unsafe.Add(a, uint32(d)))
	if LI <= 0 {
		goto qn
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	goto d
A:
	K9 = Fn26714(m, q)
	a = m.M
	La = m.ExcPending
	if La != 0 {
		goto a
	}
	Lb = *(*int32)(unsafe.Add(a, uint32(c)+628))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = Lb
	goto bJ
pm:
	KU = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if KU&1 != 0 {
		goto pv
	}
	goto A
pn:
	kX = KV
	goto po
pp:
	wQ = KW
	goto pq
pr:
	wS = c + 638
	goto ps
pt:
	wT = c + 710
	goto pu
pw:
	wV = K1
	goto px
py:
	wW = K5
	goto pz
pA:
	wX = c + 162
	goto pB
pC:
	if uint32((k0-53)&65535) < 65532 {
		goto c
	}
	wY = k0&65535 - 49
	if wY == -1 {
		goto c
	}
	k1 = wY
	goto pD
pE:
	K8 = *(*int32)(unsafe.Add(a, uint32(k2)+16))
	wZ = K8 & -61441
	switch k1 + 1 {
	case 0:
		goto qo
	case 1, 2, 3, 4, 16:
		goto qp
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto W
qo:
	*(*int32)(unsafe.Add(a, uint32(k2)+16)) = wZ | 0
	goto W
qp:
	*(*int32)(unsafe.Add(a, uint32(k2)+16)) = wZ | k1<<12
	goto W
pL:
	Ld = 2
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(Ld)
	goto pO
pM:
	w1 = w0&31 | fg<<5
	goto pN
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+612)) = 23934004
	lf = c + 704
	z = c + 632
	LN = 8
	*(*uint16)(unsafe.Add(a, uint32(z)+4)) = uint16(LN)
	*(*int32)(unsafe.Add(a, uint32(z))) = 24309316
	lg = *(*int32)(unsafe.Add(a, uint32(c+612)))
	if lg == 0 {
		goto qq
	}
	fm = Fn26959(m, lg)
	a = m.M
	xr = int32(*(*uint16)(unsafe.Add(a, uint32(z)+4)))
	if fm <= 1023 {
		goto qr
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = fm
	xs = xr | -32
qs:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = lg
	*(*uint16)(unsafe.Add(a, uint32(z)+4)) = uint16(xs)
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = fm + 1
qt:
	xt = 0
	xu = int32(*(*uint16)(unsafe.Add(a, uint32(lf)+4)))
	if xu&1 != 0 {
		goto qu
	}
	xv = int32(*(*uint16)(unsafe.Add(a, uint32(z)+4)))
	if xv&1 != 0 {
		fn = xt
		goto Z
	}
	LQ = *(*int32)(unsafe.Add(a, uint32(lf)+8))
	xw = base.I32_extend16_s(xu)
	if xw < 0 {
		goto qv
	}
	lh = xw >> 5
qw:
	LR = *(*int32)(unsafe.Add(a, uint32(z)+8))
	li = base.I32_extend16_s(xv)
	if li < 0 {
		goto qx
	}
	xx = li >> 5
qy:
	if lh != xx {
		fn = xt
		goto Z
	}
	LS = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if li&2 != 0 {
		goto qz
	}
	xy = LS
qA:
	LT = Fn26726(m, lf, xy, lh)
	a = m.M
	fn = base.B2i32(LT != 0)
Z:
	LU = Fn26714(m, z)
	a = m.M
	LV = m.ExcPending
	if LV != 0 {
		goto a
	}
	LW = *(*int32)(unsafe.Add(a, uint32(c)+612))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = LW
	if fn&1 != 0 {
		goto qB
	}
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = 23934084
	lA = c + 704
	E = c + 632
	MM = 8
	*(*uint16)(unsafe.Add(a, uint32(E)+4)) = uint16(MM)
	*(*int32)(unsafe.Add(a, uint32(E))) = 24309316
	lB = *(*int32)(unsafe.Add(a, uint32(c+592)))
	if lB == 0 {
		goto qC
	}
	fz = Fn26959(m, lB)
	a = m.M
	yb = int32(*(*uint16)(unsafe.Add(a, uint32(E)+4)))
	if fz <= 1023 {
		goto qD
	}
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = fz
	yc = yb | -32
qE:
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = lB
	*(*uint16)(unsafe.Add(a, uint32(E)+4)) = uint16(yc)
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = fz + 1
qF:
	yd = 0
	ye = int32(*(*uint16)(unsafe.Add(a, uint32(lA)+4)))
	if ye&1 != 0 {
		goto qG
	}
	yf = int32(*(*uint16)(unsafe.Add(a, uint32(E)+4)))
	if yf&1 != 0 {
		fA = yd
		goto aa
	}
	MP = *(*int32)(unsafe.Add(a, uint32(lA)+8))
	yg = base.I32_extend16_s(ye)
	if yg < 0 {
		goto qH
	}
	lC = yg >> 5
qI:
	MQ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	lD = base.I32_extend16_s(yf)
	if lD < 0 {
		goto qJ
	}
	yh = lD >> 5
qK:
	if lC != yh {
		fA = yd
		goto aa
	}
	MR = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if lD&2 != 0 {
		goto qL
	}
	yi = MR
qM:
	MS = Fn26726(m, lA, yi, lC)
	a = m.M
	fA = base.B2i32(MS != 0)
aa:
	MT = Fn26714(m, E)
	a = m.M
	MU = m.ExcPending
	if MU != 0 {
		goto a
	}
	MV = *(*int32)(unsafe.Add(a, uint32(c)+592))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = MV
	if fA&1 != 0 {
		goto qN
	}
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = 23934136
	lS = c + 704
	I = c + 632
	Nr = 8
	*(*uint16)(unsafe.Add(a, uint32(I)+4)) = uint16(Nr)
	*(*int32)(unsafe.Add(a, uint32(I))) = 24309316
	lT = *(*int32)(unsafe.Add(a, uint32(c+576)))
	if lT == 0 {
		goto qO
	}
	fH = Fn26959(m, lT)
	a = m.M
	yI = int32(*(*uint16)(unsafe.Add(a, uint32(I)+4)))
	if fH <= 1023 {
		goto qP
	}
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = fH
	yJ = yI | -32
qQ:
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = lT
	*(*uint16)(unsafe.Add(a, uint32(I)+4)) = uint16(yJ)
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = fH + 1
qR:
	yK = 0
	yL = int32(*(*uint16)(unsafe.Add(a, uint32(lS)+4)))
	if yL&1 != 0 {
		goto qS
	}
	yM = int32(*(*uint16)(unsafe.Add(a, uint32(I)+4)))
	if yM&1 != 0 {
		fI = yK
		goto ab
	}
	Nu = *(*int32)(unsafe.Add(a, uint32(lS)+8))
	yN = base.I32_extend16_s(yL)
	if yN < 0 {
		goto qT
	}
	lU = yN >> 5
qU:
	Nv = *(*int32)(unsafe.Add(a, uint32(I)+8))
	lV = base.I32_extend16_s(yM)
	if lV < 0 {
		goto qV
	}
	yO = lV >> 5
qW:
	if lU != yO {
		fI = yK
		goto ab
	}
	Nw = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if lV&2 != 0 {
		goto qX
	}
	yP = Nw
qY:
	Nx = Fn26726(m, lS, yP, lU)
	a = m.M
	fI = base.B2i32(Nx != 0)
ab:
	Ny = Fn26714(m, I)
	a = m.M
	Nz = m.ExcPending
	if Nz != 0 {
		goto a
	}
	NA = *(*int32)(unsafe.Add(a, uint32(c)+576))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = NA
	if fI&1 != 0 {
		goto qZ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = 23934156
	lW = c + 704
	J = c + 632
	NF = 8
	*(*uint16)(unsafe.Add(a, uint32(J)+4)) = uint16(NF)
	*(*int32)(unsafe.Add(a, uint32(J))) = 24309316
	lX = *(*int32)(unsafe.Add(a, uint32(c+572)))
	if lX == 0 {
		goto q0
	}
	fJ = Fn26959(m, lX)
	a = m.M
	yU = int32(*(*uint16)(unsafe.Add(a, uint32(J)+4)))
	if fJ <= 1023 {
		goto q1
	}
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = fJ
	yV = yU | -32
q2:
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = lX
	*(*uint16)(unsafe.Add(a, uint32(J)+4)) = uint16(yV)
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = fJ + 1
q3:
	yW = 0
	yX = int32(*(*uint16)(unsafe.Add(a, uint32(lW)+4)))
	if yX&1 != 0 {
		goto q4
	}
	yY = int32(*(*uint16)(unsafe.Add(a, uint32(J)+4)))
	if yY&1 != 0 {
		fK = yW
		goto ac
	}
	NI = *(*int32)(unsafe.Add(a, uint32(lW)+8))
	yZ = base.I32_extend16_s(yX)
	if yZ < 0 {
		goto q5
	}
	lY = yZ >> 5
q6:
	NJ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	lZ = base.I32_extend16_s(yY)
	if lZ < 0 {
		goto q7
	}
	y0 = lZ >> 5
q8:
	if lY != y0 {
		fK = yW
		goto ac
	}
	NK = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if lZ&2 != 0 {
		goto q9
	}
	y1 = NK
ra:
	NL = Fn26726(m, lW, y1, lY)
	a = m.M
	fK = base.B2i32(NL != 0)
ac:
	NM = Fn26714(m, J)
	a = m.M
	NN = m.ExcPending
	if NN != 0 {
		goto a
	}
	NO = *(*int32)(unsafe.Add(a, uint32(c)+572))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = NO
	if fK&1 != 0 {
		goto rb
	}
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = 23934184
	l3 = c + 704
	K = c + 632
	NT = 8
	*(*uint16)(unsafe.Add(a, uint32(K)+4)) = uint16(NT)
	*(*int32)(unsafe.Add(a, uint32(K))) = 24309316
	l4 = *(*int32)(unsafe.Add(a, uint32(c+568)))
	if l4 == 0 {
		goto rc
	}
	fL = Fn26959(m, l4)
	a = m.M
	y6 = int32(*(*uint16)(unsafe.Add(a, uint32(K)+4)))
	if fL <= 1023 {
		goto rd
	}
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = fL
	y7 = y6 | -32
re:
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = l4
	*(*uint16)(unsafe.Add(a, uint32(K)+4)) = uint16(y7)
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = fL + 1
rf:
	y8 = 0
	y9 = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	if y9&1 != 0 {
		goto rg
	}
	za = int32(*(*uint16)(unsafe.Add(a, uint32(K)+4)))
	if za&1 != 0 {
		fM = y8
		goto ad
	}
	NW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	zb = base.I32_extend16_s(y9)
	if zb < 0 {
		goto rh
	}
	l5 = zb >> 5
ri:
	NX = *(*int32)(unsafe.Add(a, uint32(K)+8))
	l6 = base.I32_extend16_s(za)
	if l6 < 0 {
		goto rj
	}
	zc = l6 >> 5
rk:
	if l5 != zc {
		fM = y8
		goto ad
	}
	NY = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if l6&2 != 0 {
		goto rl
	}
	zd = NY
rm:
	NZ = Fn26726(m, l3, zd, l5)
	a = m.M
	fM = base.B2i32(NZ != 0)
ad:
	N0 = Fn26714(m, K)
	a = m.M
	N1 = m.ExcPending
	if N1 != 0 {
		goto a
	}
	N2 = *(*int32)(unsafe.Add(a, uint32(c)+568))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = N2
	if fM&1 != 0 {
		goto rn
	}
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = 23934216
	l7 = c + 704
	L = c + 632
	N7 = 8
	*(*uint16)(unsafe.Add(a, uint32(L)+4)) = uint16(N7)
	*(*int32)(unsafe.Add(a, uint32(L))) = 24309316
	l8 = *(*int32)(unsafe.Add(a, uint32(c+564)))
	if l8 == 0 {
		goto ro
	}
	fN = Fn26959(m, l8)
	a = m.M
	zi = int32(*(*uint16)(unsafe.Add(a, uint32(L)+4)))
	if fN <= 1023 {
		goto rp
	}
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = fN
	zj = zi | -32
rq:
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = l8
	*(*uint16)(unsafe.Add(a, uint32(L)+4)) = uint16(zj)
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = fN + 1
rr:
	zk = 0
	zl = int32(*(*uint16)(unsafe.Add(a, uint32(l7)+4)))
	if zl&1 != 0 {
		goto rs
	}
	zm = int32(*(*uint16)(unsafe.Add(a, uint32(L)+4)))
	if zm&1 != 0 {
		fO = zk
		goto ae
	}
	Oa = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	zn = base.I32_extend16_s(zl)
	if zn < 0 {
		goto rt
	}
	l9 = zn >> 5
ru:
	Ob = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ma = base.I32_extend16_s(zm)
	if ma < 0 {
		goto rv
	}
	zo = ma >> 5
rw:
	if l9 != zo {
		fO = zk
		goto ae
	}
	Oc = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if ma&2 != 0 {
		goto rx
	}
	zp = Oc
ry:
	Od = Fn26726(m, l7, zp, l9)
	a = m.M
	fO = base.B2i32(Od != 0)
ae:
	Oe = Fn26714(m, L)
	a = m.M
	Of = m.ExcPending
	if Of != 0 {
		goto a
	}
	Og = *(*int32)(unsafe.Add(a, uint32(c)+564))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = Og
	if fO&1 != 0 {
		goto rz
	}
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = 23934236
	mf = c + 704
	N = c + 632
	Ou = 8
	*(*uint16)(unsafe.Add(a, uint32(N)+4)) = uint16(Ou)
	*(*int32)(unsafe.Add(a, uint32(N))) = 24309316
	mg = *(*int32)(unsafe.Add(a, uint32(c+560)))
	if mg == 0 {
		goto rA
	}
	fU = Fn26959(m, mg)
	a = m.M
	zE = int32(*(*uint16)(unsafe.Add(a, uint32(N)+4)))
	if fU <= 1023 {
		goto rB
	}
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = fU
	zF = zE | -32
rC:
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = mg
	*(*uint16)(unsafe.Add(a, uint32(N)+4)) = uint16(zF)
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = fU + 1
rD:
	zG = 0
	zH = int32(*(*uint16)(unsafe.Add(a, uint32(mf)+4)))
	if zH&1 != 0 {
		goto rE
	}
	zI = int32(*(*uint16)(unsafe.Add(a, uint32(N)+4)))
	if zI&1 != 0 {
		fV = zG
		goto af
	}
	Ox = *(*int32)(unsafe.Add(a, uint32(mf)+8))
	zJ = base.I32_extend16_s(zH)
	if zJ < 0 {
		goto rF
	}
	mh = zJ >> 5
rG:
	Oy = *(*int32)(unsafe.Add(a, uint32(N)+8))
	mi = base.I32_extend16_s(zI)
	if mi < 0 {
		goto rH
	}
	zK = mi >> 5
rI:
	if mh != zK {
		fV = zG
		goto af
	}
	Oz = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if mi&2 != 0 {
		goto rJ
	}
	zL = Oz
rK:
	OA = Fn26726(m, mf, zL, mh)
	a = m.M
	fV = base.B2i32(OA != 0)
af:
	OB = Fn26714(m, N)
	a = m.M
	OC = m.ExcPending
	if OC != 0 {
		goto a
	}
	OD = *(*int32)(unsafe.Add(a, uint32(c)+560))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = OD
	if fV&1 == 0 {
		goto c
	}
	zM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+556)) = zM
	*(*int32)(unsafe.Add(a, uint32(c)+508)) = 40
	*(*uint16)(unsafe.Add(a, uint32(c)+512)) = uint16(zM)
	*(*int32)(unsafe.Add(a, uint32(c)+504)) = c + 513
	OE = Fn25470(m, c+504, c+156, d)
	a = m.M
	OF = m.ExcPending
	if OF != 0 {
		goto a
	}
	OG = *(*int32)(unsafe.Add(a, uint32(d)))
	if OG == 7 {
		goto bM
	}
	OH = *(*int32)(unsafe.Add(a, uint32(c)+504))
	Fn26541(m, c+444, OH, -1, c+500, d)
	a = m.M
	OI = m.ExcPending
	if OI != 0 {
		goto a
	}
	OJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if OJ <= 0 {
		goto rL
	}
rM:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9007164
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	OM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if OM == 0 {
		goto ag
	}
	ON = m.G0
	fW = ON - 16
	m.G0 = fW
	fX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if fX != 0 {
		goto rN
	}
rO:
	m.G0 = fW + 16
ag:
	Qe = int32(*(*uint8)(unsafe.Add(a, uint32(c)+452)))
	if Qe == 0 {
		goto bM
	}
	Qf = *(*int32)(unsafe.Add(a, uint32(c)+444))
	Fn25474(m, Qf)
	a = m.M
	Qg = m.ExcPending
	if Qg != 0 {
		goto a
	}
bM:
	Qh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+512)))
	if Qh == 0 {
		goto d
	}
	Qi = *(*int32)(unsafe.Add(a, uint32(c)+504))
	Fn25474(m, Qi)
	a = m.M
	Qj = m.ExcPending
	if Qj != 0 {
		goto a
	}
	goto d
bK:
	LK = Fn26714(m, r)
	a = m.M
	LL = m.ExcPending
	if LL != 0 {
		goto a
	}
	LM = *(*int32)(unsafe.Add(a, uint32(c)+624))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = LM
	goto bL
pP:
	Le = int32(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	w9 = Le
	goto pY
pQ:
	k4 = Lf
	goto pR
pS:
	w5 = Lg
	goto pT
pU:
	w7 = c + 638
	goto pV
pW:
	w8 = c + 710
	goto pX
pZ:
	Lp = 2
	*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(Lp)
	goto p2
p0:
	xb = xa&31 | fh<<5
	goto p1
p3:
	Lq = int32(*(*uint16)(unsafe.Add(a, uint32(x)+4)))
	fi = Lq
	goto X
p4:
	k8 = Lr
	goto p5
p6:
	xg = Ls
	goto p7
p8:
	xh = c + 638
	goto p9
qa:
	xq = 21
	goto qm
qb:
	Lz = 2
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(Lz)
	goto qe
qc:
	xj = xi&31 | fj<<5
	goto qd
qf:
	LA = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	fk = LA
	goto Y
qg:
	lc = LB
	goto qh
qi:
	xo = LC
	goto qj
qk:
	xp = c + 638
	goto ql
qn:
	LJ = *(*int32)(unsafe.Add(a, uint32(fl)+16))
	le = LJ & -13
	switch xq + 1 {
	case 0:
		goto rP
	default:
	case 21:
		goto rQ
	case 22:
		goto rR
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto B
rP:
	*(*int32)(unsafe.Add(a, uint32(fl)+16)) = le | 0
	goto B
rQ:
	*(*int32)(unsafe.Add(a, uint32(fl)+16)) = le | 4
	goto B
rR:
	*(*int32)(unsafe.Add(a, uint32(fl)+16)) = le
	goto B
qq:
	LO = 2
	*(*uint16)(unsafe.Add(a, uint32(z)+4)) = uint16(LO)
	goto qt
qr:
	xs = xr&31 | fm<<5
	goto qs
qu:
	LP = int32(*(*uint16)(unsafe.Add(a, uint32(z)+4)))
	fn = LP
	goto Z
qv:
	lh = LQ
	goto qw
qx:
	xx = LR
	goto qy
qz:
	xy = c + 638
	goto qA
qB:
	*(*int32)(unsafe.Add(a, uint32(c)+608)) = 23934028
	lj = c + 156
	A = c + 632
	LX = 8
	*(*uint16)(unsafe.Add(a, uint32(A)+4)) = uint16(LX)
	*(*int32)(unsafe.Add(a, uint32(A))) = 24309316
	lk = *(*int32)(unsafe.Add(a, uint32(c+608)))
	if lk == 0 {
		goto rS
	}
	fo = Fn26959(m, lk)
	a = m.M
	xz = int32(*(*uint16)(unsafe.Add(a, uint32(A)+4)))
	if fo <= 1023 {
		goto rT
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = fo
	xA = xz | -32
rU:
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = lk
	*(*uint16)(unsafe.Add(a, uint32(A)+4)) = uint16(xA)
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = fo + 1
rV:
	xB = 0
	xC = int32(*(*uint16)(unsafe.Add(a, uint32(lj)+4)))
	if xC&1 != 0 {
		goto rW
	}
	xD = int32(*(*uint16)(unsafe.Add(a, uint32(A)+4)))
	if xD&1 != 0 {
		fp = xB
		goto ah
	}
	L0 = *(*int32)(unsafe.Add(a, uint32(lj)+8))
	xE = base.I32_extend16_s(xC)
	if xE < 0 {
		goto rX
	}
	ll = xE >> 5
rY:
	L2 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	lm = base.I32_extend16_s(xD)
	if lm < 0 {
		goto rZ
	}
	xF = lm >> 5
r0:
	if ll != xF {
		fp = xB
		goto ah
	}
	L3 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if lm&2 != 0 {
		goto r1
	}
	xG = L3
r2:
	L4 = Fn26726(m, lj, xG, ll)
	a = m.M
	fp = base.B2i32(L4 != 0)
ah:
	L6 = Fn26714(m, A)
	a = m.M
	L8 = m.ExcPending
	if L8 != 0 {
		goto a
	}
	Ma = *(*int32)(unsafe.Add(a, uint32(c)+608))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Ma
	if fp&1 != 0 {
		ap = 0
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c)+604)) = 23934040
	ln = c + 156
	B = c + 632
	Mb = 8
	*(*uint16)(unsafe.Add(a, uint32(B)+4)) = uint16(Mb)
	*(*int32)(unsafe.Add(a, uint32(B))) = 24309316
	lo = *(*int32)(unsafe.Add(a, uint32(c+604)))
	if lo == 0 {
		goto r3
	}
	fq = Fn26959(m, lo)
	a = m.M
	xH = int32(*(*uint16)(unsafe.Add(a, uint32(B)+4)))
	if fq <= 1023 {
		goto r4
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = fq
	xI = xH | -32
r5:
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = lo
	*(*uint16)(unsafe.Add(a, uint32(B)+4)) = uint16(xI)
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = fq + 1
r6:
	xJ = 0
	xK = int32(*(*uint16)(unsafe.Add(a, uint32(ln)+4)))
	if xK&1 != 0 {
		goto r7
	}
	xL = int32(*(*uint16)(unsafe.Add(a, uint32(B)+4)))
	if xL&1 != 0 {
		fr = xJ
		goto aj
	}
	Me = *(*int32)(unsafe.Add(a, uint32(ln)+8))
	xM = base.I32_extend16_s(xK)
	if xM < 0 {
		goto r8
	}
	lp = xM >> 5
r9:
	Mf = *(*int32)(unsafe.Add(a, uint32(B)+8))
	lq = base.I32_extend16_s(xL)
	if lq < 0 {
		goto sa
	}
	xN = lq >> 5
sb:
	if lp != xN {
		fr = xJ
		goto aj
	}
	Mg = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if lq&2 != 0 {
		goto sc
	}
	xO = Mg
sd:
	Mh = Fn26726(m, ln, xO, lp)
	a = m.M
	fr = base.B2i32(Mh != 0)
aj:
	Mi = Fn26714(m, B)
	a = m.M
	Mj = m.ExcPending
	if Mj != 0 {
		goto a
	}
	Mk = *(*int32)(unsafe.Add(a, uint32(c)+604))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Mk
	if fr&1 != 0 {
		ap = 1
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = 23934052
	lr = c + 156
	C = c + 632
	Ml = 8
	*(*uint16)(unsafe.Add(a, uint32(C)+4)) = uint16(Ml)
	*(*int32)(unsafe.Add(a, uint32(C))) = 24309316
	ls = *(*int32)(unsafe.Add(a, uint32(c+600)))
	if ls == 0 {
		goto se
	}
	fs = Fn26959(m, ls)
	a = m.M
	xP = int32(*(*uint16)(unsafe.Add(a, uint32(C)+4)))
	if fs <= 1023 {
		goto sf
	}
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = fs
	xQ = xP | -32
sg:
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = ls
	*(*uint16)(unsafe.Add(a, uint32(C)+4)) = uint16(xQ)
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = fs + 1
sh:
	xR = 0
	xS = int32(*(*uint16)(unsafe.Add(a, uint32(lr)+4)))
	if xS&1 != 0 {
		goto si
	}
	xT = int32(*(*uint16)(unsafe.Add(a, uint32(C)+4)))
	if xT&1 != 0 {
		ft = xR
		goto ak
	}
	Mo = *(*int32)(unsafe.Add(a, uint32(lr)+8))
	xU = base.I32_extend16_s(xS)
	if xU < 0 {
		goto sj
	}
	lt = xU >> 5
sk:
	Mp = *(*int32)(unsafe.Add(a, uint32(C)+8))
	lu = base.I32_extend16_s(xT)
	if lu < 0 {
		goto sl
	}
	xV = lu >> 5
sm:
	if lt != xV {
		ft = xR
		goto ak
	}
	Mq = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if lu&2 != 0 {
		goto sn
	}
	xW = Mq
so:
	Mr = Fn26726(m, lr, xW, lt)
	a = m.M
	ft = base.B2i32(Mr != 0)
ak:
	Ms = Fn26714(m, C)
	a = m.M
	Mt = m.ExcPending
	if Mt != 0 {
		goto a
	}
	Mu = *(*int32)(unsafe.Add(a, uint32(c)+600))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Mu
	if ft&1 != 0 {
		goto sp
	}
	*(*int32)(unsafe.Add(a, uint32(c)+596)) = 23934066
	lv = c + 156
	D = c + 632
	Mv = 8
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(Mv)
	*(*int32)(unsafe.Add(a, uint32(D))) = 24309316
	lw = *(*int32)(unsafe.Add(a, uint32(c+596)))
	if lw == 0 {
		goto sq
	}
	fu = Fn26959(m, lw)
	a = m.M
	xX = int32(*(*uint16)(unsafe.Add(a, uint32(D)+4)))
	if fu <= 1023 {
		goto sr
	}
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = fu
	xY = xX | -32
ss:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = lw
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(xY)
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = fu + 1
st:
	xZ = 0
	x0 = int32(*(*uint16)(unsafe.Add(a, uint32(lv)+4)))
	if x0&1 != 0 {
		goto su
	}
	x1 = int32(*(*uint16)(unsafe.Add(a, uint32(D)+4)))
	if x1&1 != 0 {
		fv = xZ
		goto al
	}
	My = *(*int32)(unsafe.Add(a, uint32(lv)+8))
	x2 = base.I32_extend16_s(x0)
	if x2 < 0 {
		goto sv
	}
	lx = x2 >> 5
sw:
	Mz = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ly = base.I32_extend16_s(x1)
	if ly < 0 {
		goto sx
	}
	x3 = ly >> 5
sy:
	if lx != x3 {
		fv = xZ
		goto al
	}
	MA = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if ly&2 != 0 {
		goto sz
	}
	x4 = MA
sA:
	MB = Fn26726(m, lv, x4, lx)
	a = m.M
	fv = base.B2i32(MB != 0)
al:
	MC = Fn26714(m, D)
	a = m.M
	MD = m.ExcPending
	if MD != 0 {
		goto a
	}
	ME = *(*int32)(unsafe.Add(a, uint32(c)+596))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ME
	if fv&1 == 0 {
		goto c
	}
	ap = 3
ai:
	lz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	MF = *(*int32)(unsafe.Add(a, uint32(d)))
	if MF <= 0 {
		goto sB
	}
am:
	fw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ca = ap | 4096
	fx = 0
	if ca < fx {
		fy = fx
		goto an
	}
	x6 = *(*int32)(unsafe.Add(a, uint32(fw)+60))
	if ca < x6 {
		goto sC
	}
	if ca&2147483640 != 4096 {
		fy = fx
		goto an
	}
	MI = *(*int32)(unsafe.Add(a, uint32(fw)+64))
	x7 = 1
	x8 = MI + x6<<(uint(x7)%32) + ca<<(uint(x7)%32) + -8192
sD:
	x9 = int32(*(*uint16)(unsafe.Add(a, uint32(x8))))
	if x9 == 0 {
		fy = fx
		goto an
	}
	MJ = *(*int32)(unsafe.Add(a, uint32(fw)+68))
	ya = 1
	MK = int32(*(*uint16)(unsafe.Add(a, uint32(MJ+x9<<(uint(ya)%32))+2)))
	fy = MK<<16 - ya
an:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	ML = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(ML)+20)) = fy
	goto d
rS:
	LY = 2
	*(*uint16)(unsafe.Add(a, uint32(A)+4)) = uint16(LY)
	goto rV
rT:
	xA = xz&31 | fo<<5
	goto rU
rW:
	LZ = int32(*(*uint16)(unsafe.Add(a, uint32(A)+4)))
	fp = LZ
	goto ah
rX:
	ll = L0
	goto rY
rZ:
	xF = L2
	goto r0
r1:
	xG = c + 638
	goto r2
r3:
	Mc = 2
	*(*uint16)(unsafe.Add(a, uint32(B)+4)) = uint16(Mc)
	goto r6
r4:
	xI = xH&31 | fq<<5
	goto r5
r7:
	Md = int32(*(*uint16)(unsafe.Add(a, uint32(B)+4)))
	fr = Md
	goto aj
r8:
	lp = Me
	goto r9
sa:
	xN = Mf
	goto sb
sc:
	xO = c + 638
	goto sd
se:
	Mm = 2
	*(*uint16)(unsafe.Add(a, uint32(C)+4)) = uint16(Mm)
	goto sh
sf:
	xQ = xP&31 | fs<<5
	goto sg
si:
	Mn = int32(*(*uint16)(unsafe.Add(a, uint32(C)+4)))
	ft = Mn
	goto ak
sj:
	lt = Mo
	goto sk
sl:
	xV = Mp
	goto sm
sn:
	xW = c + 638
	goto so
sp:
	ap = 2
	goto ai
sq:
	Mw = 2
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(Mw)
	goto st
sr:
	xY = xX&31 | fu<<5
	goto ss
su:
	Mx = int32(*(*uint16)(unsafe.Add(a, uint32(D)+4)))
	fv = Mx
	goto al
sv:
	lx = My
	goto sw
sx:
	x3 = Mz
	goto sy
sz:
	x4 = c + 638
	goto sA
sE:
	*(*int32)(unsafe.Add(a, uint32(lz)+16)) = x5 | ap<<4
	goto am
sB:
	MG = *(*int32)(unsafe.Add(a, uint32(lz)+16))
	x5 = MG & -113
	if uint32(ap) < 4 {
		goto sE
	}
	if ap != -1 {
		*(*int32)(unsafe.Add(a, uint32(d))) = 1
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(lz)+16)) = x5 | 0
	goto am
sC:
	MH = *(*int32)(unsafe.Add(a, uint32(fw)+64))
	x8 = MH + ca<<1
	goto sD
qC:
	MN = 2
	*(*uint16)(unsafe.Add(a, uint32(E)+4)) = uint16(MN)
	goto qF
qD:
	yc = yb&31 | fz<<5
	goto qE
qG:
	MO = int32(*(*uint16)(unsafe.Add(a, uint32(E)+4)))
	fA = MO
	goto aa
qH:
	lC = MP
	goto qI
qJ:
	yh = MQ
	goto qK
qL:
	yi = c + 638
	goto qM
qN:
	*(*int32)(unsafe.Add(a, uint32(c)+588)) = 23934104
	lE = c + 156
	F = c + 632
	MW = 8
	*(*uint16)(unsafe.Add(a, uint32(F)+4)) = uint16(MW)
	*(*int32)(unsafe.Add(a, uint32(F))) = 24309316
	lF = *(*int32)(unsafe.Add(a, uint32(c+588)))
	if lF == 0 {
		goto sF
	}
	fB = Fn26959(m, lF)
	a = m.M
	yj = int32(*(*uint16)(unsafe.Add(a, uint32(F)+4)))
	if fB <= 1023 {
		goto sG
	}
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = fB
	yk = yj | -32
sH:
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = lF
	*(*uint16)(unsafe.Add(a, uint32(F)+4)) = uint16(yk)
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = fB + 1
sI:
	yl = 0
	ym = int32(*(*uint16)(unsafe.Add(a, uint32(lE)+4)))
	if ym&1 != 0 {
		goto sJ
	}
	yn = int32(*(*uint16)(unsafe.Add(a, uint32(F)+4)))
	if yn&1 != 0 {
		fC = yl
		goto ao
	}
	MZ = *(*int32)(unsafe.Add(a, uint32(lE)+8))
	yo = base.I32_extend16_s(ym)
	if yo < 0 {
		goto sK
	}
	lG = yo >> 5
sL:
	M0 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	lH = base.I32_extend16_s(yn)
	if lH < 0 {
		goto sM
	}
	yp = lH >> 5
sN:
	if lG != yp {
		fC = yl
		goto ao
	}
	M1 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if lH&2 != 0 {
		goto sO
	}
	yq = M1
sP:
	M2 = Fn26726(m, lE, yq, lG)
	a = m.M
	fC = base.B2i32(M2 != 0)
ao:
	M3 = Fn26714(m, F)
	a = m.M
	M4 = m.ExcPending
	if M4 != 0 {
		goto a
	}
	M5 = *(*int32)(unsafe.Add(a, uint32(c)+588))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = M5
	if fC&1 != 0 {
		lQ = 16
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = 23934112
	lI = c + 156
	G = c + 632
	M6 = 8
	*(*uint16)(unsafe.Add(a, uint32(G)+4)) = uint16(M6)
	*(*int32)(unsafe.Add(a, uint32(G))) = 24309316
	lJ = *(*int32)(unsafe.Add(a, uint32(c+584)))
	if lJ == 0 {
		goto sQ
	}
	fD = Fn26959(m, lJ)
	a = m.M
	yr = int32(*(*uint16)(unsafe.Add(a, uint32(G)+4)))
	if fD <= 1023 {
		goto sR
	}
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = fD
	ys = yr | -32
sS:
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = lJ
	*(*uint16)(unsafe.Add(a, uint32(G)+4)) = uint16(ys)
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = fD + 1
sT:
	yt = 0
	yu = int32(*(*uint16)(unsafe.Add(a, uint32(lI)+4)))
	if yu&1 != 0 {
		goto sU
	}
	yv = int32(*(*uint16)(unsafe.Add(a, uint32(G)+4)))
	if yv&1 != 0 {
		fE = yt
		goto ap
	}
	M9 = *(*int32)(unsafe.Add(a, uint32(lI)+8))
	yw = base.I32_extend16_s(yu)
	if yw < 0 {
		goto sV
	}
	lK = yw >> 5
sW:
	Na = *(*int32)(unsafe.Add(a, uint32(G)+8))
	lL = base.I32_extend16_s(yv)
	if lL < 0 {
		goto sX
	}
	yx = lL >> 5
sY:
	if lK != yx {
		fE = yt
		goto ap
	}
	Nb = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if lL&2 != 0 {
		goto sZ
	}
	yy = Nb
s0:
	Nc = Fn26726(m, lI, yy, lK)
	a = m.M
	fE = base.B2i32(Nc != 0)
ap:
	Nd = Fn26714(m, G)
	a = m.M
	Ne = m.ExcPending
	if Ne != 0 {
		goto a
	}
	Nf = *(*int32)(unsafe.Add(a, uint32(c)+584))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Nf
	if fE&1 != 0 {
		lQ = 24
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = 23934124
	lM = c + 156
	H = c + 632
	Ng = 8
	*(*uint16)(unsafe.Add(a, uint32(H)+4)) = uint16(Ng)
	*(*int32)(unsafe.Add(a, uint32(H))) = 24309316
	lN = *(*int32)(unsafe.Add(a, uint32(c+580)))
	if lN == 0 {
		goto s1
	}
	fF = Fn26959(m, lN)
	a = m.M
	yz = int32(*(*uint16)(unsafe.Add(a, uint32(H)+4)))
	if fF <= 1023 {
		goto s2
	}
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = fF
	yA = yz | -32
s3:
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = lN
	*(*uint16)(unsafe.Add(a, uint32(H)+4)) = uint16(yA)
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = fF + 1
s4:
	yB = 0
	yC = int32(*(*uint16)(unsafe.Add(a, uint32(lM)+4)))
	if yC&1 != 0 {
		goto s5
	}
	yD = int32(*(*uint16)(unsafe.Add(a, uint32(H)+4)))
	if yD&1 != 0 {
		fG = yB
		goto aq
	}
	Nj = *(*int32)(unsafe.Add(a, uint32(lM)+8))
	yE = base.I32_extend16_s(yC)
	if yE < 0 {
		goto s6
	}
	lO = yE >> 5
s7:
	Nk = *(*int32)(unsafe.Add(a, uint32(H)+8))
	lP = base.I32_extend16_s(yD)
	if lP < 0 {
		goto s8
	}
	yF = lP >> 5
s9:
	if lO != yF {
		fG = yB
		goto aq
	}
	Nl = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if lP&2 != 0 {
		goto ta
	}
	yG = Nl
tb:
	Nm = Fn26726(m, lM, yG, lO)
	a = m.M
	fG = base.B2i32(Nm != 0)
aq:
	Nn = Fn26714(m, H)
	a = m.M
	No = m.ExcPending
	if No != 0 {
		goto a
	}
	Np = *(*int32)(unsafe.Add(a, uint32(c)+580))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Np
	if fG&1 == 0 {
		goto c
	}
	lQ = 25
bN:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Nq = *(*int32)(unsafe.Add(a, uint32(d)))
	if Nq <= 0 {
		goto tc
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	goto d
sF:
	MX = 2
	*(*uint16)(unsafe.Add(a, uint32(F)+4)) = uint16(MX)
	goto sI
sG:
	yk = yj&31 | fB<<5
	goto sH
sJ:
	MY = int32(*(*uint16)(unsafe.Add(a, uint32(F)+4)))
	fC = MY
	goto ao
sK:
	lG = MZ
	goto sL
sM:
	yp = M0
	goto sN
sO:
	yq = c + 638
	goto sP
sQ:
	M7 = 2
	*(*uint16)(unsafe.Add(a, uint32(G)+4)) = uint16(M7)
	goto sT
sR:
	ys = yr&31 | fD<<5
	goto sS
sU:
	M8 = int32(*(*uint16)(unsafe.Add(a, uint32(G)+4)))
	fE = M8
	goto ap
sV:
	lK = M9
	goto sW
sX:
	yx = Na
	goto sY
sZ:
	yy = c + 638
	goto s0
s1:
	Nh = 2
	*(*uint16)(unsafe.Add(a, uint32(H)+4)) = uint16(Nh)
	goto s4
s2:
	yA = yz&31 | fF<<5
	goto s3
s5:
	Ni = int32(*(*uint16)(unsafe.Add(a, uint32(H)+4)))
	fG = Ni
	goto aq
s6:
	lO = Nj
	goto s7
s8:
	yF = Nk
	goto s9
ta:
	yG = c + 638
	goto tb
tc:
	yH = *(*int32)(unsafe.Add(a, uint32(cb)+16))
	lR = yH & -769
	switch lQ + 1 {
	case 0:
		goto td
	default:
	case 17:
		goto te
	case 25:
		goto tf
	case 26:
		goto tg
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto r
td:
	*(*int32)(unsafe.Add(a, uint32(cb)+16)) = lR | 0
	goto r
tg:
	*(*int32)(unsafe.Add(a, uint32(cb)+16)) = yH | 768
	goto r
tf:
	*(*int32)(unsafe.Add(a, uint32(cb)+16)) = lR | 512
	goto r
te:
	*(*int32)(unsafe.Add(a, uint32(cb)+16)) = lR
	goto r
qO:
	Ns = 2
	*(*uint16)(unsafe.Add(a, uint32(I)+4)) = uint16(Ns)
	goto qR
qP:
	yJ = yI&31 | fH<<5
	goto qQ
qS:
	Nt = int32(*(*uint16)(unsafe.Add(a, uint32(I)+4)))
	fI = Nt
	goto ab
qT:
	lU = Nu
	goto qU
qV:
	yO = Nv
	goto qW
qX:
	yP = c + 638
	goto qY
qZ:
	yQ = Fn24403(m, c+156)
	a = m.M
	NB = m.ExcPending
	if NB != 0 {
		goto a
	}
	if yQ == -1 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	yR = 1024
	yS = 0
	NC = *(*int32)(unsafe.Add(a, uint32(d)))
	if NC <= yS {
		goto th
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	goto d
th:
	switch yQ + 1 {
	case 0:
		goto ti
	default:
	case 17:
		goto tj
	case 18:
		goto tk
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto C
ti:
	yT = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = (yS^yT)&yR ^ yT
	goto C
tj:
	NE = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = NE & -1025
	goto C
tk:
	ND = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = ND | yR
	goto C
q0:
	NG = 2
	*(*uint16)(unsafe.Add(a, uint32(J)+4)) = uint16(NG)
	goto q3
q1:
	yV = yU&31 | fJ<<5
	goto q2
q4:
	NH = int32(*(*uint16)(unsafe.Add(a, uint32(J)+4)))
	fK = NH
	goto ac
q5:
	lY = NI
	goto q6
q7:
	y0 = NJ
	goto q8
q9:
	y1 = c + 638
	goto ra
rb:
	y2 = Fn24403(m, c+156)
	a = m.M
	NP = m.ExcPending
	if NP != 0 {
		goto a
	}
	if y2 == -1 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y3 = 1
	y4 = 0
	NQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if NQ <= y4 {
		goto tl
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	goto d
tl:
	switch y2 + 1 {
	case 0:
		goto tm
	default:
	case 17:
		goto tn
	case 18:
		goto to
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto D
tm:
	y5 = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = (y4^y5)&y3 ^ y5
	goto D
tn:
	NS = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = NS & -2
	goto D
to:
	NR = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = NR | y3
	goto D
rc:
	NU = 2
	*(*uint16)(unsafe.Add(a, uint32(K)+4)) = uint16(NU)
	goto rf
rd:
	y7 = y6&31 | fL<<5
	goto re
rg:
	NV = int32(*(*uint16)(unsafe.Add(a, uint32(K)+4)))
	fM = NV
	goto ad
rh:
	l5 = NW
	goto ri
rj:
	zc = NX
	goto rk
rl:
	zd = c + 638
	goto rm
rn:
	ze = Fn24403(m, c+156)
	a = m.M
	N3 = m.ExcPending
	if N3 != 0 {
		goto a
	}
	if ze == -1 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	zf = 2
	zg = 0
	N4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if N4 <= zg {
		goto tp
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	goto d
tp:
	switch ze + 1 {
	case 0:
		goto tq
	default:
	case 17:
		goto tr
	case 18:
		goto ts
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto E
tq:
	zh = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = (zg^zh)&zf ^ zh
	goto E
tr:
	N6 = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = N6 & -3
	goto E
ts:
	N5 = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = N5 | zf
	goto E
ro:
	N8 = 2
	*(*uint16)(unsafe.Add(a, uint32(L)+4)) = uint16(N8)
	goto rr
rp:
	zj = zi&31 | fN<<5
	goto rq
rs:
	N9 = int32(*(*uint16)(unsafe.Add(a, uint32(L)+4)))
	fO = N9
	goto ae
rt:
	l9 = Oa
	goto ru
rv:
	zo = Ob
	goto rw
rx:
	zp = c + 638
	goto ry
rz:
	Oh = Fn24403(m, c+156)
	a = m.M
	Oi = m.ExcPending
	if Oi != 0 {
		goto a
	}
	switch Oh + 1 {
	case 0:
		goto c
	default:
	case 18:
		goto tt
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	goto d
tt:
	Oj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < Oj {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8901083
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	Ok = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Ok == 0 {
		goto ar
	}
	Ol = m.G0
	fP = Ol - 16
	m.G0 = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if fQ != 0 {
		goto tu
	}
tv:
	m.G0 = fP + 16
	goto ar
tu:
	*(*int32)(unsafe.Add(a, uint32(fQ))) = 0
	cc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(fQ)+4)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cc < 16 {
		fS = 0
		goto bO
	}
	fR = cc - 15
	Om = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	mb = int32(*(*int16)(unsafe.Add(a, uint32(cd)+4)))
	if mb < 0 {
		goto tw
	}
	zq = mb >> 5
tx:
	if uint32(zq) <= uint32(fR) {
		fS = fR
		goto bO
	}
	On = *(*int32)(unsafe.Add(a, uint32(cd)+16))
	if mb&2 != 0 {
		goto ty
	}
	zr = On
tz:
	Oo = int32(*(*uint16)(unsafe.Add(a, uint32(fR<<1+zr))))
	if Oo&64512 == 56320 {
		goto tA
	}
	zs = fR
tB:
	fS = zs
bO:
	zt = cc - fS
	zu = 8
	zv = fQ + zu
	Fn26735(m, cd, fS, zt, zv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fP)+12)) = zv
	zw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	zx = 0
	*(*uint16)(unsafe.Add(a, uint32(zw+zt<<1+zu))) = uint16(zx)
	ce = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Op = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	mc = int32(*(*int16)(unsafe.Add(a, uint32(ce)+4)))
	if mc < zx {
		goto tC
	}
	md = mc >> 5
tD:
	me = *(*int32)(unsafe.Add(a, uint32(b)+36))
	zy = md - me
	if zy < 16 {
		fT = zy
		goto bP
	}
	zz = me + 14
	if uint32(md) <= uint32(zz) {
		fT = 15
		goto bP
	}
	Oq = *(*int32)(unsafe.Add(a, uint32(ce)+16))
	if mc&2 != 0 {
		goto tE
	}
	zA = Oq
tF:
	Or = int32(*(*uint16)(unsafe.Add(a, uint32(zz<<1+zA))))
	if Or&64512 == 55296 {
		goto tG
	}
	zB = 15
tH:
	fT = zB
bP:
	zC = 40
	zD = zw + zC
	Fn26735(m, ce, me, fT, zD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fP)+8)) = zD
	Os = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Ot = 0
	*(*uint16)(unsafe.Add(a, uint32(Os+fT<<1+zC))) = uint16(Ot)
	goto tv
tw:
	zq = Om
	goto tx
ty:
	zr = cd + 6
	goto tz
tA:
	zs = cc - 14
	goto tB
tC:
	md = Op
	goto tD
tE:
	zA = ce + 6
	goto tF
tG:
	zB = 14
	goto tH
rA:
	Ov = 2
	*(*uint16)(unsafe.Add(a, uint32(N)+4)) = uint16(Ov)
	goto rD
rB:
	zF = zE&31 | fU<<5
	goto rC
rE:
	Ow = int32(*(*uint16)(unsafe.Add(a, uint32(N)+4)))
	fV = Ow
	goto af
rF:
	mh = Ox
	goto rG
rH:
	zK = Oy
	goto rI
rJ:
	zL = c + 638
	goto rK
tI:
	OW = *(*int32)(unsafe.Add(a, uint32(c)+496))
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = OW
	OX = *(*int32)(unsafe.Add(a, uint32(c)+444))
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = OX
	QF = *(*int64)(unsafe.Add(a, uint32(c)+380))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = QF
	Fn26510(m, c+388, c+56, d)
	a = m.M
	OY = m.ExcPending
	if OY != 0 {
		goto a
	}
	OZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < OZ {
		goto tJ
	}
	Pa = *(*int32)(unsafe.Add(a, uint32(c)+440))
	if Pa == 0 {
		goto tK
	}
	Pf = *(*int32)(unsafe.Add(a, uint32(c)+388))
	Pg = int32(*(*uint8)(unsafe.Add(a, uint32(Pf))))
	if Pg != 95 {
		goto bQ
	}
	Ah = 3
	Ph = Fn25469(m, c+388, Ah, Ah, c+632, d)
	a = m.M
	Pi = m.ExcPending
	if Pi != 0 {
		goto a
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+388))
	Ai = *(*int32)(unsafe.Add(a, uint32(c)+440))
	if Ai != 0 {
		goto tL
	}
tM:
	Pj = 100
	*(*uint8)(unsafe.Add(a, uint32(f6+2))) = uint8(Pj)
	Pk = 28277
	*(*uint16)(unsafe.Add(a, uint32(f6))) = uint16(Pk)
	Pl = Fn25464(m, c+388, Ph, 3, d)
	a = m.M
	Pm = m.ExcPending
	if Pm != 0 {
		goto a
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = 9
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = 8662724
	QH = *(*int64)(unsafe.Add(a, uint32(c)+308))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = QH
	Pn = *(*int32)(unsafe.Add(a, uint32(c)+444))
	Fn26494(m, c+316, Pn, c+40, d)
	a = m.M
	Po = m.ExcPending
	if Po != 0 {
		goto a
	}
	Pp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < Pp {
		goto tN
	}
	mw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if mw == 0 {
		goto tO
	}
	*(*int32)(unsafe.Add(a, uint32(c)+632)) = 24309316
	PK = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+636)) = uint16(PK)
	PL = *(*int32)(unsafe.Add(a, uint32(c)+388))
	PM = *(*int32)(unsafe.Add(a, uint32(c)+316))
	PN = *(*int32)(unsafe.Add(a, uint32(c)+368))
	if PN != 0 {
		goto tP
	}
	AL = 8879073
tQ:
	mB = b + 24
	PO = *(*int32)(unsafe.Add(a, uint32(mw)))
	PP = *(*int32)(unsafe.Add(a, uint32(PO)+12))
	m.T0[PP].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, mw, PL, AL, c+632, mB, d)
	a = m.M
	PQ = m.ExcPending
	if PQ != 0 {
		goto a
	}
	PR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < PR {
		goto tR
	}
	P2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	P3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn24399(m, b, c+632, d)
	a = m.M
	P4 = m.ExcPending
	if P4 != 0 {
		goto a
	}
	P5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if P5 <= 0 {
		goto bR
	}
	A0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if A0 == 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(A0)+4)) = P2
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P3
tS:
	P6 = Fn26714(m, c+632)
	a = m.M
	P7 = m.ExcPending
	if P7 != 0 {
		goto a
	}
F:
	P8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+324)))
	if P8 == 0 {
		goto as
	}
	P9 = *(*int32)(unsafe.Add(a, uint32(c)+316))
	Fn25474(m, P9)
	a = m.M
	Qa = m.ExcPending
	if Qa != 0 {
		goto a
	}
as:
	Qb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+396)))
	if Qb == 0 {
		goto ag
	}
	Qc = *(*int32)(unsafe.Add(a, uint32(c)+388))
	Fn25474(m, Qc)
	a = m.M
	Qd = m.ExcPending
	if Qd != 0 {
		goto a
	}
	goto ag
rL:
	OK = *(*int32)(unsafe.Add(a, uint32(c)+500))
	OL = *(*int32)(unsafe.Add(a, uint32(c)+556))
	if OK == OL {
		goto tI
	}
	goto rM
rN:
	*(*int32)(unsafe.Add(a, uint32(fX))) = 0
	cf = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(fX)+4)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cf < 16 {
		fZ = 0
		goto bS
	}
	fY = cf - 15
	OO = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	mj = int32(*(*int16)(unsafe.Add(a, uint32(cg)+4)))
	if mj < 0 {
		goto tT
	}
	zN = mj >> 5
tU:
	if uint32(zN) <= uint32(fY) {
		fZ = fY
		goto bS
	}
	OP = *(*int32)(unsafe.Add(a, uint32(cg)+16))
	if mj&2 != 0 {
		goto tV
	}
	zO = OP
tW:
	OQ = int32(*(*uint16)(unsafe.Add(a, uint32(fY<<1+zO))))
	if OQ&64512 == 56320 {
		goto tX
	}
	zP = fY
tY:
	fZ = zP
bS:
	zQ = cf - fZ
	zR = 8
	zS = fX + zR
	Fn26735(m, cg, fZ, zQ, zS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fW)+12)) = zS
	zT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	zU = 0
	*(*uint16)(unsafe.Add(a, uint32(zT+zQ<<1+zR))) = uint16(zU)
	ch = *(*int32)(unsafe.Add(a, uint32(b)+8))
	OR = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	mk = int32(*(*int16)(unsafe.Add(a, uint32(ch)+4)))
	if mk < zU {
		goto tZ
	}
	ml = mk >> 5
t0:
	mm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	zV = ml - mm
	if zV < 16 {
		f0 = zV
		goto bT
	}
	zW = mm + 14
	if uint32(ml) <= uint32(zW) {
		f0 = 15
		goto bT
	}
	OS = *(*int32)(unsafe.Add(a, uint32(ch)+16))
	if mk&2 != 0 {
		goto t1
	}
	zX = OS
t2:
	OT = int32(*(*uint16)(unsafe.Add(a, uint32(zW<<1+zX))))
	if OT&64512 == 55296 {
		goto t3
	}
	zY = 15
t4:
	f0 = zY
bT:
	zZ = 40
	z0 = zT + zZ
	Fn26735(m, ch, mm, f0, z0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fW)+8)) = z0
	OU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	OV = 0
	*(*uint16)(unsafe.Add(a, uint32(OU+f0<<1+zZ))) = uint16(OV)
	goto rO
tT:
	zN = OO
	goto tU
tV:
	zO = cg + 6
	goto tW
tX:
	zP = cf - 14
	goto tY
tZ:
	ml = OR
	goto t0
t1:
	zX = ch + 6
	goto t2
t3:
	zY = 14
	goto t4
tJ:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9007164
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	O0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if O0 == 0 {
		goto as
	}
	O1 = m.G0
	f1 = O1 - 16
	m.G0 = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if f2 != 0 {
		goto t5
	}
t6:
	m.G0 = f1 + 16
	goto as
t5:
	*(*int32)(unsafe.Add(a, uint32(f2))) = 0
	ci = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(f2)+4)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ci < 16 {
		f4 = 0
		goto bU
	}
	f3 = ci - 15
	O2 = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	mn = int32(*(*int16)(unsafe.Add(a, uint32(cj)+4)))
	if mn < 0 {
		goto t7
	}
	z1 = mn >> 5
t8:
	if uint32(z1) <= uint32(f3) {
		f4 = f3
		goto bU
	}
	O3 = *(*int32)(unsafe.Add(a, uint32(cj)+16))
	if mn&2 != 0 {
		goto t9
	}
	z2 = O3
ua:
	O4 = int32(*(*uint16)(unsafe.Add(a, uint32(f3<<1+z2))))
	if O4&64512 == 56320 {
		goto ub
	}
	z3 = f3
uc:
	f4 = z3
bU:
	z4 = ci - f4
	z5 = 8
	z6 = f2 + z5
	Fn26735(m, cj, f4, z4, z6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f1)+12)) = z6
	z7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z8 = 0
	*(*uint16)(unsafe.Add(a, uint32(z7+z4<<1+z5))) = uint16(z8)
	ck = *(*int32)(unsafe.Add(a, uint32(b)+8))
	O5 = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	mo = int32(*(*int16)(unsafe.Add(a, uint32(ck)+4)))
	if mo < z8 {
		goto ud
	}
	mp = mo >> 5
ue:
	mq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	z9 = mp - mq
	if z9 < 16 {
		f5 = z9
		goto bV
	}
	Aa = mq + 14
	if uint32(mp) <= uint32(Aa) {
		f5 = 15
		goto bV
	}
	O6 = *(*int32)(unsafe.Add(a, uint32(ck)+16))
	if mo&2 != 0 {
		goto uf
	}
	Ab = O6
ug:
	O7 = int32(*(*uint16)(unsafe.Add(a, uint32(Aa<<1+Ab))))
	if O7&64512 == 55296 {
		goto uh
	}
	Ac = 15
ui:
	f5 = Ac
bV:
	Ad = 40
	Ae = z7 + Ad
	Fn26735(m, ck, mq, f5, Ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f1)+8)) = Ae
	O8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O9 = 0
	*(*uint16)(unsafe.Add(a, uint32(O8+f5<<1+Ad))) = uint16(O9)
	goto t6
t7:
	z1 = O2
	goto t8
t9:
	z2 = cj + 6
	goto ua
ub:
	z3 = ci - 14
	goto uc
ud:
	mp = O5
	goto ue
uf:
	Ab = ck + 6
	goto ug
uh:
	Ac = 14
	goto ui
tK:
	mr = c + 372
	Af = 8454427
	*(*int32)(unsafe.Add(a, uint32(mr))) = Af
	Pb = Fn28022(m, Af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mr)+4)) = Pb
	QG = *(*int64)(unsafe.Add(a, uint32(mr)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = QG
	Pc = *(*int32)(unsafe.Add(a, uint32(d)))
	if Pc <= 0 {
		goto uj
	}
uk:
	goto bQ
uj:
	Ag = c + 388
	*(*int32)(unsafe.Add(a, uint32(Ag)+52)) = 0
	Bg = *(*int64)(unsafe.Add(a, uint32(c+48)))
	Pd = Fn25464(m, Ag, base.I32_wrap_i64(Bg), base.I32_wrap_i64(int64(uint64(Bg)>>32)), d)
	a = m.M
	Pe = m.ExcPending
	if Pe != 0 {
		goto a
	}
	goto uk
tL:
	base.MemoryCopy(m, f6+3, f6, Ai)
	goto tM
tN:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9007164
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	Pq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Pq == 0 {
		goto F
	}
	Pr = m.G0
	f7 = Pr - 16
	m.G0 = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if f8 != 0 {
		goto ul
	}
um:
	m.G0 = f7 + 16
	goto F
ul:
	*(*int32)(unsafe.Add(a, uint32(f8))) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(f8)+4)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cl < 16 {
		ga = 0
		goto bW
	}
	f9 = cl - 15
	Ps = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	ms = int32(*(*int16)(unsafe.Add(a, uint32(cm)+4)))
	if ms < 0 {
		goto un
	}
	Aj = ms >> 5
uo:
	if uint32(Aj) <= uint32(f9) {
		ga = f9
		goto bW
	}
	Pt = *(*int32)(unsafe.Add(a, uint32(cm)+16))
	if ms&2 != 0 {
		goto up
	}
	Ak = Pt
uq:
	Pu = int32(*(*uint16)(unsafe.Add(a, uint32(f9<<1+Ak))))
	if Pu&64512 == 56320 {
		goto ur
	}
	Al = f9
us:
	ga = Al
bW:
	Am = cl - ga
	An = 8
	Ao = f8 + An
	Fn26735(m, cm, ga, Am, Ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f7)+12)) = Ao
	Ap = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Aq = 0
	*(*uint16)(unsafe.Add(a, uint32(Ap+Am<<1+An))) = uint16(Aq)
	cn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Pv = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	mt = int32(*(*int16)(unsafe.Add(a, uint32(cn)+4)))
	if mt < Aq {
		goto ut
	}
	mu = mt >> 5
uu:
	mv = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Ar = mu - mv
	if Ar < 16 {
		gb = Ar
		goto bX
	}
	As = mv + 14
	if uint32(mu) <= uint32(As) {
		gb = 15
		goto bX
	}
	Pw = *(*int32)(unsafe.Add(a, uint32(cn)+16))
	if mt&2 != 0 {
		goto uv
	}
	At = Pw
uw:
	Px = int32(*(*uint16)(unsafe.Add(a, uint32(As<<1+At))))
	if Px&64512 == 55296 {
		goto ux
	}
	Au = 15
uy:
	gb = Au
bX:
	Av = 40
	Aw = Ap + Av
	Fn26735(m, cn, mv, gb, Aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f7)+8)) = Aw
	Py = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Pz = 0
	*(*uint16)(unsafe.Add(a, uint32(Py+gb<<1+Av))) = uint16(Pz)
	goto um
un:
	Aj = Ps
	goto uo
up:
	Ak = cm + 6
	goto uq
ur:
	Al = cl - 14
	goto us
ut:
	mu = Pv
	goto uu
uv:
	At = cn + 6
	goto uw
ux:
	Au = 14
	goto uy
tO:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8901115
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	PA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if PA == 0 {
		goto F
	}
	PB = m.G0
	gc = PB - 16
	m.G0 = gc
	gd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if gd != 0 {
		goto uz
	}
uA:
	m.G0 = gc + 16
	goto F
uz:
	*(*int32)(unsafe.Add(a, uint32(gd))) = 0
	co = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(gd)+4)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if co < 16 {
		gf = 0
		goto bY
	}
	ge = co - 15
	PC = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	mx = int32(*(*int16)(unsafe.Add(a, uint32(cp)+4)))
	if mx < 0 {
		goto uB
	}
	Ax = mx >> 5
uC:
	if uint32(Ax) <= uint32(ge) {
		gf = ge
		goto bY
	}
	PD = *(*int32)(unsafe.Add(a, uint32(cp)+16))
	if mx&2 != 0 {
		goto uD
	}
	Ay = PD
uE:
	PE = int32(*(*uint16)(unsafe.Add(a, uint32(ge<<1+Ay))))
	if PE&64512 == 56320 {
		goto uF
	}
	Az = ge
uG:
	gf = Az
bY:
	AA = co - gf
	AB = 8
	AC = gd + AB
	Fn26735(m, cp, gf, AA, AC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gc)+12)) = AC
	AD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	AE = 0
	*(*uint16)(unsafe.Add(a, uint32(AD+AA<<1+AB))) = uint16(AE)
	cq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	PF = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	my = int32(*(*int16)(unsafe.Add(a, uint32(cq)+4)))
	if my < AE {
		goto uH
	}
	mz = my >> 5
uI:
	mA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	AF = mz - mA
	if AF < 16 {
		gg = AF
		goto bZ
	}
	AG = mA + 14
	if uint32(mz) <= uint32(AG) {
		gg = 15
		goto bZ
	}
	PG = *(*int32)(unsafe.Add(a, uint32(cq)+16))
	if my&2 != 0 {
		goto uJ
	}
	AH = PG
uK:
	PH = int32(*(*uint16)(unsafe.Add(a, uint32(AG<<1+AH))))
	if PH&64512 == 55296 {
		goto uL
	}
	AI = 15
uM:
	gg = AI
bZ:
	AJ = 40
	AK = AD + AJ
	Fn26735(m, cq, mA, gg, AK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gc)+8)) = AK
	PI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	PJ = 0
	*(*uint16)(unsafe.Add(a, uint32(PI+gg<<1+AJ))) = uint16(PJ)
	goto uA
uB:
	Ax = PC
	goto uC
uD:
	Ay = cp + 6
	goto uE
uF:
	Az = co - 14
	goto uG
uH:
	mz = PF
	goto uI
uJ:
	AH = cq + 6
	goto uK
uL:
	AI = 14
	goto uM
tP:
	AL = PM
	goto tQ
tR:
	PS = *(*int32)(unsafe.Add(a, uint32(mB)))
	if PS == 0 {
		goto uN
	}
uO:
	PT = m.G0
	gh = PT - 16
	m.G0 = gh
	gi = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if gi != 0 {
		goto uP
	}
uQ:
	m.G0 = gh + 16
	goto tS
uN:
	*(*int32)(unsafe.Add(a, uint32(mB))) = 8927599
	goto uO
uP:
	*(*int32)(unsafe.Add(a, uint32(gi))) = 0
	cr = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(gi)+4)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cr < 16 {
		gk = 0
		goto b0
	}
	gj = cr - 15
	PU = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	mC = int32(*(*int16)(unsafe.Add(a, uint32(cs)+4)))
	if mC < 0 {
		goto uR
	}
	AM = mC >> 5
uS:
	if uint32(AM) <= uint32(gj) {
		gk = gj
		goto b0
	}
	PV = *(*int32)(unsafe.Add(a, uint32(cs)+16))
	if mC&2 != 0 {
		goto uT
	}
	AN = PV
uU:
	PW = int32(*(*uint16)(unsafe.Add(a, uint32(gj<<1+AN))))
	if PW&64512 == 56320 {
		goto uV
	}
	AO = gj
uW:
	gk = AO
b0:
	AP = cr - gk
	AQ = 8
	AR = gi + AQ
	Fn26735(m, cs, gk, AP, AR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gh)+12)) = AR
	AS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	AT = 0
	*(*uint16)(unsafe.Add(a, uint32(AS+AP<<1+AQ))) = uint16(AT)
	ct = *(*int32)(unsafe.Add(a, uint32(b)+8))
	PX = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	mD = int32(*(*int16)(unsafe.Add(a, uint32(ct)+4)))
	if mD < AT {
		goto uX
	}
	mE = mD >> 5
uY:
	mF = *(*int32)(unsafe.Add(a, uint32(b)+36))
	AU = mE - mF
	if AU < 16 {
		gl = AU
		goto b1
	}
	AV = mF + 14
	if uint32(mE) <= uint32(AV) {
		gl = 15
		goto b1
	}
	PY = *(*int32)(unsafe.Add(a, uint32(ct)+16))
	if mD&2 != 0 {
		goto uZ
	}
	AW = PY
u0:
	PZ = int32(*(*uint16)(unsafe.Add(a, uint32(AV<<1+AW))))
	if PZ&64512 == 55296 {
		goto u1
	}
	AX = 15
u2:
	gl = AX
b1:
	AY = 40
	AZ = AS + AY
	Fn26735(m, ct, mF, gl, AZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gh)+8)) = AZ
	P0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	P1 = 0
	*(*uint16)(unsafe.Add(a, uint32(P0+gl<<1+AY))) = uint16(P1)
	goto uQ
uR:
	AM = PU
	goto uS
uT:
	AN = cs + 6
	goto uU
uV:
	AO = cr - 14
	goto uW
uX:
	mE = PX
	goto uY
uZ:
	AW = ct + 6
	goto u0
u1:
	AX = 14
	goto u2
jD:
	*(*int32)(unsafe.Add(a, uint32(gn))) = 0
	cu = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(gn)+4)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cu < 16 {
		gq = 0
		goto b2
	}
	gp = cu - 15
	Qr = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	mG = int32(*(*int16)(unsafe.Add(a, uint32(cv)+4)))
	if mG < 0 {
		goto u3
	}
	A1 = mG >> 5
u4:
	if uint32(A1) <= uint32(gp) {
		gq = gp
		goto b2
	}
	Qs = *(*int32)(unsafe.Add(a, uint32(cv)+16))
	if mG&2 != 0 {
		goto u5
	}
	A2 = Qs
u6:
	Qt = int32(*(*uint16)(unsafe.Add(a, uint32(gp<<1+A2))))
	if Qt&64512 == 56320 {
		goto u7
	}
	A3 = gp
u8:
	gq = A3
b2:
	A4 = cu - gq
	A5 = 8
	A6 = gn + A5
	Fn26735(m, cv, gq, A4, A6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gm)+12)) = A6
	A7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A8 = 0
	*(*uint16)(unsafe.Add(a, uint32(A7+A4<<1+A5))) = uint16(A8)
	cw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Qu = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	mH = int32(*(*int16)(unsafe.Add(a, uint32(cw)+4)))
	if mH < A8 {
		goto u9
	}
	mI = mH >> 5
va:
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	A9 = mI - mJ
	if A9 < 16 {
		gr = A9
		goto b3
	}
	Ba = mJ + 14
	if uint32(mI) <= uint32(Ba) {
		gr = 15
		goto b3
	}
	Qv = *(*int32)(unsafe.Add(a, uint32(cw)+16))
	if mH&2 != 0 {
		goto vb
	}
	Bb = Qv
vc:
	Qw = int32(*(*uint16)(unsafe.Add(a, uint32(Ba<<1+Bb))))
	if Qw&64512 == 55296 {
		goto vd
	}
	Bc = 15
ve:
	gr = Bc
b3:
	Bd = 40
	Be = A7 + Bd
	Fn26735(m, cw, mJ, gr, Be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gm)+8)) = Be
	Qx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Qy = 0
	*(*uint16)(unsafe.Add(a, uint32(Qx+gr<<1+Bd))) = uint16(Qy)
	goto jE
u3:
	A1 = Qr
	goto u4
u5:
	A2 = cv + 6
	goto u6
u7:
	A3 = cu - 14
	goto u8
u9:
	mI = Qu
	goto va
vb:
	Bb = cw + 6
	goto vc
vd:
	Bc = 14
	goto ve
cm:
	mO = QD
	goto cn
}
func Fn24561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var v, h0, b, h1, w, d5, h2, F, h3, ai, o, aO, d6, bw, h4, d7 int32
	var d8, d9, ea, eb, ec, bx, ed, d, l, e, p, ee, n, x, y, h5 int32
	var h6, ef, h7, aP, eg, G, eh, h8, h9, ei, ej, by, aj, aQ, ia, ek int32
	var bz, bA, ib, ic, id, ie, ig, ih, bB, el, ii, ij, bC, em, H, en int32
	var ik, il, eo, ep, bD, ak, aR, im, eq, bE, bF, in, io, ip, iq, ir int32
	var is, bG, er, it, iu, q, es, et, eu, iv, iw, bH, ev, ew, j, I int32
	var ex, ix, iy, ey, ez, bI, al, aS, iz, eA, bJ, bK, iA, iB, iC, iD int32
	var iE, iF, bL, eB, iG, iH, eC, eD, eE, aT, J, iI, iJ, eF, eG, eH int32
	var bM, am, aU, iK, eI, bN, bO, iL, iM, iN, iO, iP, iQ, bP, eJ, iR int32
	var eK, iS, iT, eL, iU, iV, eM, iW, iX, iY, aV, eN, g, h, eO, iZ int32
	var eP, eQ, i0, i1, bQ, eR, eS, f, eT, eU, eV, eW, eX, eY, bR, i2 int32
	var i3, i4, i5, i6, eZ, e0, bS, i7, i8, i9, ja, jb, e1, jc, bT, bU int32
	var jd, je, jf, aW, bV, jg, jh, ji, jj, jk, jl, e2, jm, jn, e3, bW int32
	var jo, jp, e4, e5, jq, jr, js, jt, ju, jv, jw, z, an, c, ao, e6 int32
	var e7, K, e8, jx, jy, e9, fa, bX, ap, aX, jz, fb, bY, bZ, jA, jB int32
	var jC, jD, jE, jF, b0, fc, jG, jH, b1, b2, L, fd, jI, jJ, fe, ff int32
	var b3, aq, aY, jK, fg, b4, b5, jL, jM, jN, jO, jP, jQ, b6, fh, fi int32
	var jR, fj, aZ, N, fk, jS, jT, fl, fm, b7, ar, a0, jU, fn, b8, b9 int32
	var jV, jW, jX, jY, jZ, j0, ca, fo, fp, j1, fq, fr, O, fs, j2, j3 int32
	var ft, fu, cb, as, a1, j4, fv, cc, cd, j5, j6, j7, j8, j9, ka, ce int32
	var fw, kb, kc, fx, cf, a2, cg, fy, a3, a4, kd, ch, fz, ke, fA, kf int32
	var A, fB, kg, kh, fC, fD, ci, at, a5, ki, fE, cj, ck, kj, kk, kl int32
	var km, kn, ko, fF, cl, cm, fG, fH, P, fI, cn, kp, fJ, fK, fL, co int32
	var au, cp, kq, fM, cq, cr, kr, ks, kt, ku, kv, kw, a6, fN, kx, ky int32
	var kz, kA, kB, kC, kD, kE, fO, Q, fP, cs, kF, kG, fQ, fR, fS, ct int32
	var av, a7, kH, fT, cu, cv, kI, kJ, kK, kL, kM, kN, cw, fU, cx, fV int32
	var kO, fW, r, s, t, u, fX, fY, fZ, R, f0, kP, kQ, f1, f2, cy int32
	var aw, a8, kR, f3, cz, cA, kS, kT, kU, kV, kW, kX, cB, f4, kY, kZ int32
	var cC, k0, cD, B, f5, k1, k2, f6, f7, cE, ax, a9, k3, f8, cF, cG int32
	var k4, k5, k6, k7, k8, k9, cH, f9, ga, gb, la, lb, gc, S, gd, lc int32
	var ld, ge, gf, cI, ay, ba, le, gg, cJ, cK, lf, lg, lh, li, lj, lk int32
	var cL, gh, ll, lm, cM, gi, T, gj, ln, lo, gk, gl, cN, az, bb, lp int32
	var gm, cO, cP, lq, lr, ls, lt, lu, lv, cQ, gn, lw, lx, bc, ly, gp int32
	var bd, C, gq, lz, lA, gr, gs, cR, aA, be, lB, gt, cS, cT, lC, lD int32
	var lE, lF, lG, lH, cU, gu, lI, D, i, gv, U, gw, lJ, lK, gx, gy int32
	var cV, aB, bf, lL, gz, cW, cX, lM, lN, lO, lP, lQ, lR, cY, gA, lS int32
	var lT, cZ, c0, V, gB, lU, lV, gC, gD, c1, aC, bg, lW, gE, c2, c3 int32
	var lX, lY, lZ, l8, l9, ma, c4, gF, gG, mb, gH, W, gI, mc, md, gJ int32
	var gK, c5, aD, bh, me, gL, c6, c7, mf, mg, mh, mi, mj, mk, c8, gM int32
	var ml, mm, c9, da, X, gN, mn, mo, gO, gP, db, aE, bi, mp, gQ, dc int32
	var dd, mq, mr, ms, mt, mu, mv, de, gR, gS, mw, df, gT, Y, gU, Z int32
	var gV, mx, my, gW, gX, dg, aF, bj, mz, gY, dh, di, mA, mB, mC, mD int32
	var mE, mF, dj, gZ, mG, mH, dk, dl, aa, g0, mI, mJ, g1, g2, dm, aG int32
	var bk, mK, g3, dn, do, mL, mM, mN, mO, mP, mQ, dp, g4, g5, mR, g6 int32
	var ab, g7, dq, mS, mT, g8, g9, ha, dr, aH, bl, mU, hb, ds, dt, mV int32
	var mW, mX, mY, mZ, m0, du, hc, m1, dv, hd, m2, he, ac, bm, hf, dw int32
	var m3, m4, hg, hh, hi, dx, aI, bn, m5, hj, dy, dz, m6, m7, m8, m9 int32
	var na, nb, dA, hk, nc, dB, hl, nd, hm, ad, bo, hn, dC, ne, nf, ho int32
	var hp, hq, dD, aJ, bp, ng, hr, dE, dF, nh, ni, nj, nk, nl, nm, dG int32
	var hs, nn, dH, ht, no, hu, k, bq, np, nq, nr, ns, dI, nt, nu, nv int32
	var nw, nx, ny, hv, dJ, hw, hx, ae, hy, nz, nA, hz, hA, dK, aK, br int32
	var nB, hB, dL, dM, nC, nD, nE, nF, nG, nH, dN, hC, nI, nJ, dO, dP int32
	var af, hD, nK, nL, hE, hF, dQ, aL, bs, nM, hG, dR, dS, nN, nO, nP int32
	var nQ, nR, nS, dT, hH, hI, nT, nU, ag, hJ, nV, nW, hK, hL, dU, aM int32
	var bt, nX, hM, dV, dW, nY, nZ, n0, n1, n2, n3, hN, dX, hO, hP, hQ int32
	var E, n4, n5, n6, n7, n8, n9, oa, ob, oc, od, oe, of, dY, og, oh int32
	var oi, oj, ok, ol, dZ, hR, hS, d0, d1, om, hT, hU, d2, on, oo, op int32
	var oq, or, os, hV, ot, ou, ov, d3, hW, hX, ow, aN, ox, oy, oz, oA int32
	var oB, oC, oD, oE, oF, oG, oH, d4, oI, oJ, oK, oL, oM, oN, oO, oP int32
	var oQ, oR, oS, hY, oT, oU, oV, oW, oX, oY, oZ, o0, o1, o2, o3, o4 int32
	var o5 int32
	var bu, bv, hZ, ah, o6 int64
	v = 0
	h0 = m.G0
	b = h0 - 256
	m.G0 = b
	h1 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if v < h1 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	d5 = w >> 12
	h2 = *(*int32)(unsafe.Add(a, uint32(d5<<2)+uint32(_consts[73])))
	F = (int32(uint32(w)>>7)&8 | h2) & (int32(-1) << (uint(l4) % 32))
	if F == 0 {
		goto m
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+252)) = uint8(ai)
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+204)) = uint8(o)
	aO = 40
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b + 205
	*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+144)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 145
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 85
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 25
	d6 = w & 12
	if d6 != 0 {
		goto az
	}
	bw = o
aA:
	h4 = base.B2i32(w&1536 == 512)
	if w&1536 == 512 {
		goto aB
	}
	d7 = 16191
aC:
	d8 = F & 16
	d9 = w & 256
	ea = F & 8
	eb = w & 2048
	ec = F & 4
	bx = F & 32
	ed = 0
	d = v
	l = v
	e = v
	p = v
	ee = v
	n = v
aD:
	x = ed
	y = ee
aE:
	h5 = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	h6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h5 == h6 {
		goto aF
	}
aG:
	bu = Fn24266(m, l0, l7)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	aP = base.I32_wrap_i64(int64(uint64(bu) >> 32))
	if uint64(bu) < 144115192370823168 {
		g = x
		h = aP
		ah = bu
		goto n
	}
	if uint32(bw) <= uint32(aP) {
		g = x
		h = aP
		ah = bu
		goto n
	}
	if x == 0 {
		goto o
	}
	if x < 114 {
		goto aH
	}
	eg = x + 112
aI:
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if G < eh {
		goto aJ
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if h9 == 0 {
		goto z
	}
	ei = eh << 1
	ej = G + 2
	if ej < ei {
		goto aK
	}
	by = ej
aL:
	if by <= 200 {
		goto aM
	}
	aj = by
aN:
	aQ = Fn25472(m, aj)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	if aQ == 0 {
		goto aO
	}
	if G <= 0 {
		goto A
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if G < ek {
		goto aP
	}
	bz = ek
aQ:
	if bz < aj {
		goto aR
	}
	bA = aj
aS:
	if bA == 0 {
		goto A
	}
	ib = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, aQ, ib, bA)
A:
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if ic != 0 {
		goto aT
	}
aU:
	ig = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(ig)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aQ
	ih = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bB = ih
	el = aQ
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB + 1
	ii = 140
	*(*uint8)(unsafe.Add(a, uint32(bB+el))) = uint8(ii)
z:
	bC = eg - 113
	if 225 < bC {
		eg = bC
		goto aI
	}
	em = bC - 113
aW:
	H = *(*int32)(unsafe.Add(a, uint32(b)+68))
	en = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if H < en {
		goto aX
	}
	il = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if il == 0 {
		goto o
	}
	eo = en << 1
	ep = H + 2
	if ep < eo {
		goto aY
	}
	bD = ep
aZ:
	if bD <= 200 {
		goto a0
	}
	ak = bD
a1:
	aR = Fn25472(m, ak)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	if aR == 0 {
		goto a2
	}
	if H <= 0 {
		goto B
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if H < eq {
		goto a3
	}
	bE = eq
a4:
	if bE < ak {
		goto a5
	}
	bF = ak
a6:
	if bF == 0 {
		goto B
	}
	in = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, aR, in, bF)
B:
	io = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if io != 0 {
		goto a7
	}
a8:
	ir = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(ir)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	is = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bG = is
	er = aR
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bG + 1
	it = em + 28
	*(*uint8)(unsafe.Add(a, uint32(bG+er))) = uint8(it)
o:
	q = aP
ba:
	if bx == 0 {
		goto e
	}
	es = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if es == 0 {
		j = q
		goto C
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(es+int32(uint32(q)>>24)))))
	eu = 0
	if base.B2i32(et == eu)&base.B2i32(2 <= uint32(q)) == eu {
		goto bb
	}
	iv = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if uint32(q) < uint32(iv) {
		goto bc
	}
	ew = q
bd:
	j = ew
C:
	if uint32(j) < 452984832 {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if I < ex {
		goto be
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if iy == 0 {
		goto p
	}
	ey = ex << 1
	ez = I + 2
	if ez < ey {
		goto bf
	}
	bI = ez
bg:
	if bI <= 200 {
		goto bh
	}
	al = bI
bi:
	aS = Fn25472(m, al)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	if aS == 0 {
		goto bj
	}
	if I <= 0 {
		goto D
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if I < eA {
		goto bk
	}
	bJ = eA
bl:
	if bJ < al {
		goto bm
	}
	bK = al
bn:
	if bK == 0 {
		goto D
	}
	iA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, aS, iA, bK)
D:
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if iB != 0 {
		goto bo
	}
bp:
	iE = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(iE)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aS
	iF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bL = iF
	eB = aS
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bL + 1
	iG = 27
	*(*uint8)(unsafe.Add(a, uint32(bL+eB))) = uint8(iG)
p:
	eC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eD = j & 16711680
	if eD == 0 {
		aT = 1
		goto E
	}
	if j&65280 == 0 {
		aT = 2
		goto E
	}
	if j&255 != 0 {
		goto br
	}
	eE = 3
bs:
	aT = eE
E:
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aT+J <= eC {
		goto bt
	}
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if iJ == 0 {
		goto e
	}
	eF = 1
	eG = eC << (uint(eF) % 32)
	eH = J + aT<<(uint(eF)%32)
	if eH < eG {
		goto bu
	}
	bM = eH
bv:
	if bM <= 200 {
		goto bw
	}
	am = bM
bx:
	aU = Fn25472(m, am)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	if aU == 0 {
		goto by
	}
	if J <= 0 {
		goto F
	}
	eI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if J < eI {
		goto bz
	}
	bN = eI
bA:
	if bN < am {
		goto bB
	}
	bO = am
bC:
	if bO == 0 {
		goto F
	}
	iL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, aU, iL, bO)
F:
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if iM != 0 {
		goto bD
	}
bE:
	iP = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(iP)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aU
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bP = iQ
	eJ = aU
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bP + 1
	iR = int32(uint32(j) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bP+eJ))) = uint8(iR)
	if eD == 0 {
		goto e
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eK + 1
	iS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	iT = int32(uint32(j) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(eK+iS))) = uint8(iT)
	if j&65280 == 0 {
		goto e
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eL + 1
	iU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	iV = int32(uint32(j) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(eL+iU))) = uint8(iV)
	if j&255 == 0 {
		goto e
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eM + 1
	iW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(eM+iW))) = uint8(j)
e:
	bv = Fn24266(m, l0, l7)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	hZ = int64(uint64(bv) >> 32)
	if hZ == 0 {
		goto e
	}
	aV = base.I32_wrap_i64(hZ)
	eN = 0
	if uint64(bv) < 144115192370823168 {
		g = eN
		h = aV
		ah = bv
		goto n
	}
	if uint32(aV) < uint32(bw) {
		q = aV
		goto ba
	}
	g = eN
	h = aV
	ah = bv
n:
	if F&2 == 0 {
		z = h
		an = y
		goto h
	}
	if uint32(h) < 2 {
		z = h
		an = y
		goto h
	}
	eO = int32(uint32(h) >> 24)
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+eO))))
	eP = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if eP == 0 {
		f = h
		goto G
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(eO+eP))))
	if eQ != 0 {
		goto bG
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if uint32(h) < uint32(i0) {
		goto bH
	}
	eS = h
bI:
	f = eS
G:
	eT = iZ & 255
	eU = 24
	eV = int32(uint32(f) >> (uint(eU) % 32))
	if eV == int32(uint32(y)>>(uint(eU)%32)) {
		goto bJ
	}
	eW = 0
bK:
	if eW == 0 {
		goto bL
	}
	bW = y
bM:
	if f&16711680 != 0 {
		goto bN
	}
bO:
	if l6 != 0 {
		z = f
		an = bW
		goto h
	}
	jt = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ju = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if jt <= ju {
		z = f
		an = bW
		goto h
	}
	jv = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < jv {
		goto c
	}
	jw = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if jw != 0 {
		goto c
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 7
c:
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if oU != 0 {
		goto bP
	}
bQ:
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if oX != 0 {
		goto bR
	}
bS:
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	if o0 != 0 {
		goto bT
	}
I:
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+204)))
	if o3 == 0 {
		goto m
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn25474(m, o4)
	a = m.M
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
m:
	m.G0 = b + 256
	return
az:
	bw = h3 + ai
	goto aA
aB:
	d7 = 65343
	goto aC
bU:
	n4 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < n4 {
		goto c
	}
	if ec != 0 {
		goto bV
	}
	dY = 1
bW:
	if ea == 0 {
		aN = dY
		goto q
	}
	og = *(*int32)(unsafe.Add(a, uint32(l5)))
	oh = *(*int32)(unsafe.Add(a, uint32(og)+8))
	oi = m.T0[oh].(func(*base.Module, int32, int32) int32)(m, l5, 3)
	a = m.M
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	if oi == 0 {
		goto c
	}
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(b)+252)))
	Fn24562(m, l3, 1)
	a = m.M
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	dZ = ok & dY
	hR = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if hR < 2 {
		aN = dZ
		goto q
	}
	hS = 0
	d0 = hS
	d1 = hS
bX:
	om = *(*int32)(unsafe.Add(a, uint32(b)+196))
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(om+d0))))
	if d1&255 != 0 {
		goto bY
	}
	d3 = hT
bZ:
	hW = d0 + 1
	if hR-1 != hW {
		d0 = hW
		d1 = d3
		goto bX
	}
	hX = d3 & 255
	if hX == 0 {
		aN = dZ
		goto q
	}
	Fn24562(m, l3, hX)
	a = m.M
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	aN = dZ
q:
	if d8 != 0 {
		goto b0
	}
	d4 = aN
b1:
	if bx != 0 {
		goto b2
	}
	hY = d4
b3:
	if hY == 0 {
		goto H
	}
	oT = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if oT != 0 {
		goto c
	}
	goto H
b4:
	if ec == 0 {
		goto b5
	}
	ao = int32(uint32(c) >> 16)
	if ao == 0 {
		goto b6
	}
	if ao == 1280 {
		goto b7
	}
	if eb != 0 {
		goto J
	}
	if l == 0 {
		goto r
	}
	if l < 34 {
		goto b8
	}
	e7 = l + 32
b9:
	K = *(*int32)(unsafe.Add(a, uint32(b)+188))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if K < e8 {
		goto ca
	}
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+192)))
	if jy == 0 {
		goto K
	}
	e9 = e8 << 1
	fa = K + 2
	if fa < e9 {
		goto cb
	}
	bX = fa
cc:
	if bX <= 200 {
		goto cd
	}
	ap = bX
ce:
	aX = Fn25472(m, ap)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	if aX == 0 {
		goto cf
	}
	if K <= 0 {
		goto L
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if K < fb {
		goto cg
	}
	bY = fb
ch:
	if bY < ap {
		goto ci
	}
	bZ = ap
cj:
	if bZ == 0 {
		goto L
	}
	jA = *(*int32)(unsafe.Add(a, uint32(b)+136))
	base.MemoryCopy(m, aX, jA, bZ)
L:
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	if jB != 0 {
		goto ck
	}
cl:
	jE = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+144)) = uint8(jE)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aX
	jF = *(*int32)(unsafe.Add(a, uint32(b)+188))
	b0 = jF
	fc = aX
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b0 + 1
	jG = 37
	*(*uint8)(unsafe.Add(a, uint32(b0+fc))) = uint8(jG)
K:
	b1 = e7 - 33
	if 65 < b1 {
		e7 = b1
		goto b9
	}
	b2 = b1 - 33
cn:
	L = *(*int32)(unsafe.Add(a, uint32(b)+188))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if L < fd {
		goto co
	}
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+192)))
	if jJ == 0 {
		goto r
	}
	fe = fd << 1
	ff = L + 2
	if ff < fe {
		goto cp
	}
	b3 = ff
cq:
	if b3 <= 200 {
		goto cr
	}
	aq = b3
cs:
	aY = Fn25472(m, aq)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	if aY == 0 {
		goto ct
	}
	if L <= 0 {
		goto M
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if L < fg {
		goto cu
	}
	b4 = fg
cv:
	if b4 < aq {
		goto cw
	}
	b5 = aq
cx:
	if b5 == 0 {
		goto M
	}
	jL = *(*int32)(unsafe.Add(a, uint32(b)+136))
	base.MemoryCopy(m, aY, jL, b5)
M:
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	if jM != 0 {
		goto cy
	}
cz:
	jP = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+144)) = uint8(jP)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aY
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	b6 = jQ
	fh = aY
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b6 + 1
	if uint32(c) < 83886080 {
		goto cB
	}
	fi = 69 - b2
cC:
	*(*uint8)(unsafe.Add(a, uint32(b6+fh))) = uint8(fi)
r:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+188))
	fP = c & 16711680
	if fP != 0 {
		goto cD
	}
	cs = 1
cE:
	if Q+cs <= fO {
		goto cF
	}
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+192)))
	if kG == 0 {
		goto cG
	}
	fQ = 1
	fR = fO << (uint(fQ) % 32)
	fS = Q + cs<<(uint(fQ)%32)
	if fS < fR {
		goto cH
	}
	ct = fS
cI:
	if ct <= 200 {
		goto cJ
	}
	av = ct
cK:
	a7 = Fn25472(m, av)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	if a7 == 0 {
		goto cL
	}
	if Q <= 0 {
		goto N
	}
	fT = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if Q < fT {
		goto cM
	}
	cu = fT
cN:
	if cu < av {
		goto cO
	}
	cv = av
cP:
	if cv == 0 {
		goto N
	}
	kI = *(*int32)(unsafe.Add(a, uint32(b)+136))
	base.MemoryCopy(m, a7, kI, cv)
N:
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	if kJ != 0 {
		goto cQ
	}
cR:
	kM = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+144)) = uint8(kM)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a7
	kN = *(*int32)(unsafe.Add(a, uint32(b)+188))
	cw = kN
	fU = a7
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cw + 1
	o6 = int64(uint64(ah) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(cw+fU))) = uint8(o6)
	cx = 0
	if fP == cx {
		r = cx
		s = p
		t = n
		goto d
	}
	fV = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fV + 1
	kO = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*uint8)(unsafe.Add(a, uint32(fV+kO))) = uint8(ao)
	r = cx
	s = p
	t = n
d:
	if ea == 0 {
		D = e
		goto f
	}
	if d5 == 0 {
		goto cT
	}
	if uint32(c) < 65536 {
		D = e
		goto f
	}
cU:
	u = int32(uint32(c)>>8) & 255
	if c&49152 != 0 {
		goto O
	}
	if uint32(u) < 2 {
		goto O
	}
	D = e + 1
f:
	if d8 == 0 {
		k = d
		goto b
	}
	i = c & d7
	if i == 1280 {
		goto cV
	}
	if h4 == 0 {
		goto cW
	}
	if d9 == 0 {
		goto cX
	}
	if uint32(i) < 257 {
		Y = i
		goto P
	}
	if 65536 <= uint32(c) {
		goto cY
	}
	Y = i + 16384
P:
	if d == 0 {
		goto s
	}
	if d < 34 {
		goto cZ
	}
	gU = d + 32
c0:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+128))
	gV = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Z < gV {
		goto c1
	}
	my = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	if my == 0 {
		goto Q
	}
	gW = gV << 1
	gX = Z + 2
	if gX < gW {
		goto c2
	}
	dg = gX
c3:
	if dg <= 200 {
		goto c4
	}
	aF = dg
c5:
	bj = Fn25472(m, aF)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	if bj == 0 {
		goto c6
	}
	if Z <= 0 {
		goto R
	}
	gY = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Z < gY {
		goto c7
	}
	dh = gY
c8:
	if dh < aF {
		goto c9
	}
	di = aF
da:
	if di == 0 {
		goto R
	}
	mA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	base.MemoryCopy(m, bj, mA, di)
R:
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if mB != 0 {
		goto db
	}
dc:
	mE = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(mE)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bj
	mF = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dj = mF
	gZ = bj
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dj + 1
	mG = 165
	*(*uint8)(unsafe.Add(a, uint32(dj+gZ))) = uint8(mG)
Q:
	dk = gU - 33
	if 65 < dk {
		gU = dk
		goto c0
	}
	dl = dk - 33
de:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+128))
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aa < g0 {
		goto df
	}
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	if mJ == 0 {
		goto s
	}
	g1 = g0 << 1
	g2 = aa + 2
	if g2 < g1 {
		goto dg
	}
	dm = g2
dh:
	if dm <= 200 {
		goto di
	}
	aG = dm
dj:
	bk = Fn25472(m, aG)
	a = m.M
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	if bk == 0 {
		goto dk
	}
	if aa <= 0 {
		goto S
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aa < g3 {
		goto dl
	}
	dn = g3
dm:
	if dn < aG {
		goto dn
	}
	do = aG
do:
	if do == 0 {
		goto S
	}
	mL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	base.MemoryCopy(m, bk, mL, do)
S:
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if mM != 0 {
		goto dp
	}
dq:
	mP = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(mP)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dp = mQ
	g4 = bk
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dp + 1
	if uint32(Y) < 34048 {
		goto ds
	}
	g5 = 197 - dl
dt:
	*(*uint8)(unsafe.Add(a, uint32(dp+g4))) = uint8(g5)
s:
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+128))
	g7 = Y & 255
	if g7 != 0 {
		goto du
	}
	dq = 1
dv:
	if ab+dq <= g6 {
		goto dw
	}
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	if mT == 0 {
		goto dx
	}
	g8 = 1
	g9 = g6 << (uint(g8) % 32)
	ha = ab + dq<<(uint(g8)%32)
	if ha < g9 {
		goto dy
	}
	dr = ha
dz:
	if dr <= 200 {
		goto dA
	}
	aH = dr
dB:
	bl = Fn25472(m, aH)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	if bl == 0 {
		goto t
	}
	if ab <= 0 {
		goto T
	}
	hb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ab < hb {
		goto dC
	}
	ds = hb
dD:
	if ds < aH {
		goto dE
	}
	dt = aH
dF:
	if dt == 0 {
		goto T
	}
	mV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	base.MemoryCopy(m, bl, mV, dt)
T:
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if mW != 0 {
		goto dG
	}
dH:
	mZ = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(mZ)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bl
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	du = m0
	hc = bl
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = du + 1
	m1 = int32(uint32(Y) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(du+hc))) = uint8(m1)
	dv = 0
	if g7 == dv {
		k = dv
		goto b
	}
	hd = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hd + 1
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*uint8)(unsafe.Add(a, uint32(hd+m2))) = uint8(Y)
	k = dv
b:
	if bx == 0 {
		E = g
		goto g
	}
	bq = c & 65535
	if c&192 != 0 {
		goto U
	}
	if uint32(bq) < 257 {
		goto U
	}
	E = g + 1
g:
	if c&-16777216 != 16777216 {
		ed = E
		d = k
		l = r
		e = D
		p = s
		ee = an
		n = t
		goto aD
	}
	goto bU
aF:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = ef
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ef
	goto aG
a:
	return
aH:
	em = x - 1
	goto aW
aO:
	ij = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(ij)
	goto z
aJ:
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bB = G
	el = h8
	goto aV
aK:
	by = ei
	goto aL
aM:
	aj = 200
	goto aN
aP:
	bz = G
	goto aQ
aR:
	bA = bz
	goto aS
aT:
	id = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn25474(m, id)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	goto aU
a2:
	iu = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(iu)
	goto o
aX:
	ik = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bG = H
	er = ik
	goto a9
aY:
	bD = eo
	goto aZ
a0:
	ak = 200
	goto a1
a3:
	bE = H
	goto a4
a5:
	bF = bE
	goto a6
a7:
	ip = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn25474(m, ip)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	goto a8
bb:
	j = q&16777215 | et<<24
	goto C
bc:
	iw = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	bH = iw
dJ:
	ev = *(*int32)(unsafe.Add(a, uint32(bH)))
	if uint32(ev) <= uint32(q|65535) {
		bH = bH + 4
		goto dJ
	}
	ew = ev<<24 + q
	goto bd
bj:
	iH = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(iH)
	goto p
be:
	ix = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bL = I
	eB = ix
	goto bq
bf:
	bI = ey
	goto bg
bh:
	al = 200
	goto bi
bk:
	bJ = I
	goto bl
bm:
	bK = bJ
	goto bn
bo:
	iC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn25474(m, iC)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	goto bp
by:
	iX = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(iX)
	goto e
br:
	eE = 4
	goto bs
bt:
	iI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bP = J
	eJ = iI
	goto bF
bu:
	bM = eG
	goto bv
bw:
	am = 200
	goto bx
bz:
	bN = J
	goto bA
bB:
	bO = bN
	goto bC
bD:
	iN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn25474(m, iN)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	goto bE
h:
	c = base.I32_wrap_i64(ah)
	if c == 0 {
		x = g
		y = an
		goto aE
	}
	goto b4
bG:
	f = h&16777215 | eQ<<24
	goto G
bH:
	i1 = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	bQ = i1
dK:
	eR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if uint32(eR) <= uint32(h|65535) {
		bQ = bQ + 4
		goto dK
	}
	eS = eR<<24 + h
	goto bI
bJ:
	eW = eT
	goto bK
bL:
	if y == 0 {
		goto V
	}
	if uint32(f) < uint32(y) {
		goto dL
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if 0 < eZ {
		goto dM
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	i7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bS < i7 {
		goto dN
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+24))
	ja = m.T0[i9].(func(*base.Module, int32, int32, int32) int32)(m, l3, 1, bS)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	if ja == 0 {
		goto W
	}
	e1 = 255
dO:
	jc = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	bT = jc
	bU = e1
X:
	jd = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*uint8)(unsafe.Add(a, uint32(jd+bT))) = uint8(bU)
W:
	je = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = je + 1
V:
	jf = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	aW = jf
Y:
	if 0 < aW {
		goto dP
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	jg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if jg <= bV {
		goto dQ
	}
	e2 = bV
dR:
	jm = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*uint8)(unsafe.Add(a, uint32(e2+jm))) = uint8(eV)
dS:
	jn = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = jn + 1
dT:
	if eT != 0 {
		goto dU
	}
	e3 = 0
dV:
	bW = e3
	goto bM
dL:
	if uint32(f) < 50331648 {
		goto V
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if 0 < eX {
		goto dW
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	i2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bR < i2 {
		goto dX
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(l3)))
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+24))
	i5 = m.T0[i4].(func(*base.Module, int32, int32, int32) int32)(m, l3, 1, bR)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	if i5 == 0 {
		goto W
	}
	e1 = 3
	goto dO
dW:
	eY = eX - 1
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = eY
	aW = eY
	goto Y
dX:
	bT = bR
	bU = 3
	goto X
dM:
	e0 = eZ - 1
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = e0
	aW = e0
	goto Y
dN:
	bT = bS
	bU = 255
	goto X
dP:
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = aW - 1
	goto dT
dQ:
	jh = *(*int32)(unsafe.Add(a, uint32(l3)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+24))
	jj = m.T0[ji].(func(*base.Module, int32, int32, int32) int32)(m, l3, 1, bV)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	if jj == 0 {
		goto dS
	}
	jl = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e2 = jl
	goto dR
dU:
	e3 = f
	goto dV
bN:
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(f)
	jo = int32(uint32(f) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(jo)
	jp = int32(uint32(f) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(jp)
	if f&255 != 0 {
		goto dY
	}
	e4 = 2
dZ:
	if f&65280 != 0 {
		goto d0
	}
	e5 = 1
d1:
	jq = *(*int32)(unsafe.Add(a, uint32(l3)))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+8))
	m.T0[jr].(func(*base.Module, int32, int32, int32))(m, l3, b+13, e5)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	goto bO
dY:
	e4 = 3
	goto dZ
d0:
	e5 = e4
	goto d1
b5:
	r = l
	s = p
	t = n
	goto d
b6:
	r = l
	s = p
	t = n
	goto d
J:
	if l == 0 {
		goto d2
	}
	fj = l - 1
	aZ = base.I32_rem_s(fj, int32(33))
	N = *(*int32)(unsafe.Add(a, uint32(b)+188))
	fk = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if N < fk {
		goto d3
	}
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+192)))
	if jT == 0 {
		goto Z
	}
	fl = fk << 1
	fm = N + 2
	if fm < fl {
		goto d4
	}
	b7 = fm
d5:
	if b7 <= 200 {
		goto d6
	}
	ar = b7
d7:
	a0 = Fn25472(m, ar)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	if a0 == 0 {
		goto d8
	}
	if N <= 0 {
		goto aa
	}
	fn = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if N < fn {
		goto d9
	}
	b8 = fn
ea:
	if b8 < ar {
		goto eb
	}
	b9 = ar
ec:
	if b9 == 0 {
		goto aa
	}
	jV = *(*int32)(unsafe.Add(a, uint32(b)+136))
	base.MemoryCopy(m, a0, jV, b9)
aa:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	if jW != 0 {
		goto ed
	}
ee:
	jZ = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+144)) = uint8(jZ)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a0
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ca = j0
	fo = a0
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ca + 1
	if uint32(p) < 1280 {
		goto eg
	}
	fp = 69 - aZ
eh:
	*(*uint8)(unsafe.Add(a, uint32(ca+fo))) = uint8(fp)
Z:
	fq = fj - aZ
	if fq <= 0 {
		a2 = fq
		goto ab
	}
	fr = l - aZ + 32
ei:
	O = *(*int32)(unsafe.Add(a, uint32(b)+188))
	fs = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if O < fs {
		goto ej
	}
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+192)))
	if j3 == 0 {
		goto ac
	}
	ft = fs << 1
	fu = O + 2
	if fu < ft {
		goto ek
	}
	cb = fu
el:
	if cb <= 200 {
		goto em
	}
	as = cb
en:
	a1 = Fn25472(m, as)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	if a1 == 0 {
		goto eo
	}
	if O <= 0 {
		goto ad
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if O < fv {
		goto ep
	}
	cc = fv
eq:
	if cc < as {
		goto er
	}
	cd = as
es:
	if cd == 0 {
		goto ad
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	base.MemoryCopy(m, a1, j5, cd)
ad:
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	if j6 != 0 {
		goto et
	}
eu:
	j9 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+144)) = uint8(j9)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a1
	ka = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ce = ka
	fw = a1
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ce + 1
	kb = 37
	*(*uint8)(unsafe.Add(a, uint32(ce+fw))) = uint8(kb)
ac:
	fx = 33
	cf = fr - fx
	if fx < cf {
		fr = cf
		goto ei
	}
	a2 = cf - 33
ab:
	if uint32(z-1) <= 33554431 {
		goto ew
	}
	fH = *(*int32)(unsafe.Add(a, uint32(b)+140))
	P = *(*int32)(unsafe.Add(a, uint32(b)+188))
	fI = c & 16711680
	if fI != 0 {
		goto ex
	}
	cn = 1
ey:
	if fH < P+cn {
		goto ez
	}
	a6 = P
eA:
	fN = base.I32_wrap_i64(int64(uint64(ah) >> 24))
	if fI == 0 {
		goto eB
	}
	ky = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*uint8)(unsafe.Add(a, uint32(ky+a6))) = uint8(ao)
	kz = *(*int32)(unsafe.Add(a, uint32(b)+136))
	kA = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*uint8)(unsafe.Add(a, uint32(kz+kA+1))) = uint8(fN)
	kB = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = kB + 2
u:
	r = a2
	s = ao
	t = n
	goto d
b7:
	if z == 33554432 {
		goto eC
	}
	e6 = 0
eD:
	if e6 != 0 {
		goto J
	}
	r = l + 1
	s = p
	t = n
	goto d
eC:
	e6 = eb
	goto eD
b8:
	b2 = l - 1
	goto cn
cf:
	jH = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(jH)
	goto K
ca:
	jx = *(*int32)(unsafe.Add(a, uint32(b)+136))
	b0 = K
	fc = jx
	goto cm
cb:
	bX = e9
	goto cc
cd:
	ap = 200
	goto ce
cg:
	bY = K
	goto ch
ci:
	bZ = bY
	goto cj
ck:
	jC = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn25474(m, jC)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	goto cl
ct:
	jR = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(jR)
	goto r
co:
	jI = *(*int32)(unsafe.Add(a, uint32(b)+136))
	b6 = L
	fh = jI
	goto cA
cp:
	b3 = fe
	goto cq
cr:
	aq = 200
	goto cs
cu:
	b4 = L
	goto cv
cw:
	b5 = b4
	goto cx
cy:
	jN = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn25474(m, jN)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	goto cz
cB:
	fi = b2 + 5
	goto cC
d2:
	a2 = 0
	goto ab
d8:
	j1 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(j1)
	goto Z
d3:
	jS = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ca = N
	fo = jS
	goto ef
d4:
	b7 = fl
	goto d5
d6:
	ar = 200
	goto d7
d9:
	b8 = N
	goto ea
eb:
	b9 = b8
	goto ec
ed:
	jX = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn25474(m, jX)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	goto ee
eg:
	fp = aZ + 5
	goto eh
eo:
	kc = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(kc)
	goto ac
ej:
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ce = O
	fw = j2
	goto ev
ek:
	cb = ft
	goto el
em:
	as = 200
	goto en
ep:
	cc = O
	goto eq
er:
	cd = cc
	goto es
et:
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn25474(m, j7)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	goto eu
v:
	kE = *(*int32)(unsafe.Add(a, uint32(b)+188))
	r = a2
	s = 0
	t = kE
	goto d
eE:
	kD = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(kD)
	goto u
eF:
	kC = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(kC)
	goto v
ew:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if n < cg-1 {
		goto eG
	}
	A = cg
eH:
	fB = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if A < fB {
		goto eI
	}
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+192)))
	if kh == 0 {
		goto v
	}
	fC = fB << 1
	fD = A + 2
	if fD < fC {
		goto eJ
	}
	ci = fD
eK:
	if ci <= 200 {
		goto eL
	}
	at = ci
eM:
	a5 = Fn25472(m, at)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	if a5 == 0 {
		goto eF
	}
	if A <= 0 {
		goto ae
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if A < fE {
		goto eN
	}
	cj = fE
eO:
	if cj < at {
		goto eP
	}
	ck = at
eQ:
	if ck == 0 {
		goto ae
	}
	kj = *(*int32)(unsafe.Add(a, uint32(b)+136))
	base.MemoryCopy(m, a5, kj, ck)
ae:
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	if kk != 0 {
		goto eR
	}
eS:
	kn = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+144)) = uint8(kn)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a5
	ko = *(*int32)(unsafe.Add(a, uint32(b)+188))
	fF = a5
	cl = ko
eT:
	cm = 1
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cl + cm
	if z == cm {
		goto eU
	}
	fG = 2
eV:
	*(*uint8)(unsafe.Add(a, uint32(fF+cl))) = uint8(fG)
	goto v
eG:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+136))
	a3 = fy + n
	a4 = cg + fy - 2
eW:
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	ch = 1
	fz = a4 + ch
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(fz))))
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(ke)
	*(*uint8)(unsafe.Add(a, uint32(fz))) = uint8(kd)
	fA = a3 + ch
	if uint32(fA) < uint32(a4) {
		a3 = fA
		a4 = a4 - ch
		goto eW
	}
	kf = *(*int32)(unsafe.Add(a, uint32(b)+188))
	A = kf
	goto eH
eI:
	kg = *(*int32)(unsafe.Add(a, uint32(b)+136))
	fF = kg
	cl = A
	goto eT
eJ:
	ci = fC
	goto eK
eL:
	at = 200
	goto eM
eN:
	cj = A
	goto eO
eP:
	ck = cj
	goto eQ
eR:
	kl = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn25474(m, kl)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	goto eS
eU:
	fG = cm
	goto eV
ex:
	cn = 2
	goto ey
ez:
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+192)))
	if kp == 0 {
		goto u
	}
	fJ = 1
	fK = fH << (uint(fJ) % 32)
	fL = P + cn<<(uint(fJ)%32)
	if fL < fK {
		goto eX
	}
	co = fL
eY:
	if co <= 200 {
		goto eZ
	}
	au = co
e0:
	cp = Fn25472(m, au)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	if cp == 0 {
		goto eE
	}
	if P <= 0 {
		goto af
	}
	fM = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if P < fM {
		goto e1
	}
	cq = fM
e2:
	if cq < au {
		goto e3
	}
	cr = au
e4:
	if cr == 0 {
		goto af
	}
	kr = *(*int32)(unsafe.Add(a, uint32(b)+136))
	base.MemoryCopy(m, cp, kr, cr)
af:
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	if ks != 0 {
		goto e5
	}
e6:
	kv = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+144)) = uint8(kv)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cp
	kw = *(*int32)(unsafe.Add(a, uint32(b)+188))
	a6 = kw
	goto eA
eX:
	co = fK
	goto eY
eZ:
	au = 200
	goto e0
e1:
	cq = P
	goto e2
e3:
	cr = cq
	goto e4
e5:
	kt = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn25474(m, kt)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	goto e6
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a6 + 1
	kx = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*uint8)(unsafe.Add(a, uint32(kx+a6))) = uint8(fN)
	goto u
cL:
	fW = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(fW)
	r = fW
	s = p
	t = n
	goto d
cD:
	cs = 2
	goto cE
cF:
	kF = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cw = Q
	fU = kF
	goto cS
cG:
	r = 0
	s = p
	t = n
	goto d
cH:
	ct = fR
	goto cI
cJ:
	av = 200
	goto cK
cM:
	cu = Q
	goto cN
cO:
	cv = cu
	goto cP
cQ:
	kK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn25474(m, kK)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	goto cR
cT:
	if z != 0 {
		goto cU
	}
	D = e
	goto f
O:
	if d9 == 0 {
		goto e7
	}
	if e == 0 {
		goto w
	}
	if e < 14 {
		goto e8
	}
	gc = e + 12
e9:
	S = *(*int32)(unsafe.Add(a, uint32(b)+248))
	gd = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if S < gd {
		goto fa
	}
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(b)+252)))
	if ld == 0 {
		goto ag
	}
	ge = gd << 1
	gf = S + 2
	if gf < ge {
		goto fb
	}
	cI = gf
fc:
	if cI <= 200 {
		goto fd
	}
	ay = cI
fe:
	ba = Fn25472(m, ay)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	if ba == 0 {
		goto ff
	}
	if S <= 0 {
		goto ah
	}
	gg = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if S < gg {
		goto fg
	}
	cJ = gg
fh:
	if cJ < ay {
		goto fi
	}
	cK = ay
fj:
	if cK == 0 {
		goto ah
	}
	lf = *(*int32)(unsafe.Add(a, uint32(b)+196))
	base.MemoryCopy(m, ba, lf, cK)
ah:
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+204)))
	if lg != 0 {
		goto fk
	}
fl:
	lj = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+204)) = uint8(lj)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ba
	lk = *(*int32)(unsafe.Add(a, uint32(b)+248))
	cL = lk
	gh = ba
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cL + 1
	ll = 48
	*(*uint8)(unsafe.Add(a, uint32(cL+gh))) = uint8(ll)
ag:
	cM = gc - 13
	if 25 < cM {
		gc = cM
		goto e9
	}
	gi = cM - 13
fn:
	T = *(*int32)(unsafe.Add(a, uint32(b)+248))
	gj = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if T < gj {
		goto fo
	}
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+252)))
	if lo == 0 {
		goto w
	}
	gk = gj << 1
	gl = T + 2
	if gl < gk {
		goto fp
	}
	cN = gl
fq:
	if cN <= 200 {
		goto fr
	}
	az = cN
fs:
	bb = Fn25472(m, az)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	if bb == 0 {
		goto ft
	}
	if T <= 0 {
		goto ai
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if T < gm {
		goto fu
	}
	cO = gm
fv:
	if cO < az {
		goto fw
	}
	cP = az
fx:
	if cP == 0 {
		goto ai
	}
	lq = *(*int32)(unsafe.Add(a, uint32(b)+196))
	base.MemoryCopy(m, bb, lq, cP)
ai:
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+204)))
	if lr != 0 {
		goto fy
	}
fz:
	lu = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+204)) = uint8(lu)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bb
	lv = *(*int32)(unsafe.Add(a, uint32(b)+248))
	cQ = lv
	gn = bb
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cQ + 1
	lw = gi<<4 + 48
	*(*uint8)(unsafe.Add(a, uint32(cQ+gn))) = uint8(lw)
w:
	if uint32(u) < 2 {
		bc = u
		goto x
	}
	bc = int32(uint32(c^-1)>>10) & 48
x:
	ly = *(*int32)(unsafe.Add(a, uint32(b)+248))
	gp = bc
	bd = 0
	C = ly
fB:
	gq = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if C < gq {
		goto fC
	}
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+252)))
	if lA == 0 {
		D = bd
		goto f
	}
	gr = gq << 1
	gs = C + 2
	if gs < gr {
		goto fD
	}
	cR = gs
fE:
	if cR <= 200 {
		goto fF
	}
	aA = cR
fG:
	be = Fn25472(m, aA)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	if be == 0 {
		goto fH
	}
	if C <= 0 {
		goto aj
	}
	gt = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if C < gt {
		goto fI
	}
	cS = gt
fJ:
	if cS < aA {
		goto fK
	}
	cT = aA
fL:
	if cT == 0 {
		goto aj
	}
	lC = *(*int32)(unsafe.Add(a, uint32(b)+196))
	base.MemoryCopy(m, be, lC, cT)
aj:
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+204)))
	if lD != 0 {
		goto fM
	}
fN:
	lG = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+204)) = uint8(lG)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = be
	lH = *(*int32)(unsafe.Add(a, uint32(b)+248))
	cU = lH
	gu = be
fO:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cU + 1
	*(*uint8)(unsafe.Add(a, uint32(cU+gu))) = uint8(gp)
	D = bd
	goto f
fH:
	lI = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+252)) = uint8(lI)
	D = bd
	goto f
i:
	if uint32(u) < 2 {
		bc = u
		goto x
	}
	bc = int32(uint32(c)>>10)&48 + 208
	goto x
e7:
	if e == 0 {
		goto i
	}
	fX = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if uint32(u) <= 1 {
		goto fP
	}
fQ:
	if e < 8 {
		goto fR
	}
	fZ = e + 6
fS:
	R = *(*int32)(unsafe.Add(a, uint32(b)+248))
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if R < f0 {
		goto fT
	}
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+252)))
	if kQ == 0 {
		goto ak
	}
	f1 = f0 << 1
	f2 = R + 2
	if f2 < f1 {
		goto fU
	}
	cy = f2
fV:
	if cy <= 200 {
		goto fW
	}
	aw = cy
fX:
	a8 = Fn25472(m, aw)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	if a8 == 0 {
		goto fY
	}
	if R <= 0 {
		goto al
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if R < f3 {
		goto fZ
	}
	cz = f3
f0:
	if cz < aw {
		goto f1
	}
	cA = aw
f2:
	if cA == 0 {
		goto al
	}
	kS = *(*int32)(unsafe.Add(a, uint32(b)+196))
	base.MemoryCopy(m, a8, kS, cA)
al:
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+204)))
	if kT != 0 {
		goto f3
	}
f4:
	kW = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+204)) = uint8(kW)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a8
	kX = *(*int32)(unsafe.Add(a, uint32(b)+248))
	cB = kX
	f4 = a8
f5:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cB + 1
	kY = 112
	*(*uint8)(unsafe.Add(a, uint32(cB+f4))) = uint8(kY)
ak:
	cC = fZ - 7
	if 13 < cC {
		fZ = cC
		goto fS
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	cD = cC - 7
	B = k0
f6:
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if B < f5 {
		goto f7
	}
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+252)))
	if k2 == 0 {
		goto i
	}
	f6 = f5 << 1
	f7 = B + 2
	if f7 < f6 {
		goto f8
	}
	cE = f7
f9:
	if cE <= 200 {
		goto ga
	}
	ax = cE
gb:
	a9 = Fn25472(m, ax)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	if a9 == 0 {
		goto gc
	}
	if B <= 0 {
		goto am
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if B < f8 {
		goto gd
	}
	cF = f8
ge:
	if cF < ax {
		goto gf
	}
	cG = ax
gg:
	if cG == 0 {
		goto am
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	base.MemoryCopy(m, a9, k4, cG)
am:
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+204)))
	if k5 != 0 {
		goto gh
	}
gi:
	k8 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+204)) = uint8(k8)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a9
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	cH = k9
	f9 = a9
gj:
	ga = 1
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cH + ga
	if uint32(u) < 2 {
		goto gk
	}
	gb = 13 - cD
gl:
	la = gb << 4
	*(*uint8)(unsafe.Add(a, uint32(cH+f9))) = uint8(la)
	goto i
fP:
	fY = 0
	if fX == fY {
		gp = u
		bd = e
		C = fY
		goto fB
	}
	goto fQ
fR:
	cD = e - 1
	B = fX
	goto f6
fY:
	kZ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+252)) = uint8(kZ)
	goto ak
fT:
	kP = *(*int32)(unsafe.Add(a, uint32(b)+196))
	cB = R
	f4 = kP
	goto f5
fU:
	cy = f1
	goto fV
fW:
	aw = 200
	goto fX
fZ:
	cz = R
	goto f0
f1:
	cA = cz
	goto f2
f3:
	kU = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn25474(m, kU)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	goto f4
gc:
	lb = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+252)) = uint8(lb)
	goto i
f7:
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	cH = B
	f9 = k1
	goto gj
f8:
	cE = f6
	goto f9
ga:
	ax = 200
	goto gb
gd:
	cF = B
	goto ge
gf:
	cG = cF
	goto gg
gh:
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn25474(m, k6)
	a = m.M
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	goto gi
gk:
	gb = cD + ga
	goto gl
e8:
	gi = e - 1
	goto fn
ff:
	lm = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+252)) = uint8(lm)
	goto ag
fa:
	lc = *(*int32)(unsafe.Add(a, uint32(b)+196))
	cL = S
	gh = lc
	goto fm
fb:
	cI = ge
	goto fc
fd:
	ay = 200
	goto fe
fg:
	cJ = S
	goto fh
fi:
	cK = cJ
	goto fj
fk:
	lh = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn25474(m, lh)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	goto fl
ft:
	lx = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+252)) = uint8(lx)
	goto w
fo:
	ln = *(*int32)(unsafe.Add(a, uint32(b)+196))
	cQ = T
	gn = ln
	goto fA
fp:
	cN = gk
	goto fq
fr:
	az = 200
	goto fs
fu:
	cO = T
	goto fv
fw:
	cP = cO
	goto fx
fy:
	ls = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn25474(m, ls)
	a = m.M
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	goto fz
fC:
	lz = *(*int32)(unsafe.Add(a, uint32(b)+196))
	cU = C
	gu = lz
	goto fO
fD:
	cR = gr
	goto fE
fF:
	aA = 200
	goto fG
fI:
	cS = C
	goto fJ
fK:
	cT = cS
	goto fL
fM:
	lE = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn25474(m, lE)
	a = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	goto fN
cV:
	k = d + 1
	goto b
t:
	hu = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(hu)
	k = hu
	goto b
j:
	hm = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if 1280 < uint32(i) {
		goto gm
	}
	bo = i
gn:
	hn = bo & 63
	if hn != 0 {
		goto gp
	}
	dC = 1
gq:
	if ad+dC <= hm {
		goto gr
	}
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	if nf == 0 {
		goto gs
	}
	ho = 1
	hp = hm << (uint(ho) % 32)
	hq = ad + dC<<(uint(ho)%32)
	if hq < hp {
		goto gt
	}
	dD = hq
gu:
	if dD <= 200 {
		goto gv
	}
	aJ = dD
gw:
	bp = Fn25472(m, aJ)
	a = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	if bp == 0 {
		goto t
	}
	if ad <= 0 {
		goto an
	}
	hr = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ad < hr {
		goto gx
	}
	dE = hr
gy:
	if dE < aJ {
		goto gz
	}
	dF = aJ
gA:
	if dF == 0 {
		goto an
	}
	nh = *(*int32)(unsafe.Add(a, uint32(b)+76))
	base.MemoryCopy(m, bp, nh, dF)
an:
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if ni != 0 {
		goto gB
	}
gC:
	nl = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(nl)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bp
	nm = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dG = nm
	hs = bp
gD:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dG + 1
	nn = int32(uint32(bo) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(dG+hs))) = uint8(nn)
	dH = 0
	if hn == dH {
		k = dH
		goto b
	}
	ht = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ht + 1
	no = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*uint8)(unsafe.Add(a, uint32(ht+no))) = uint8(bo)
	k = dH
	goto b
cW:
	if d == 0 {
		goto j
	}
	if d < 98 {
		goto gE
	}
	gv = d + 96
gF:
	U = *(*int32)(unsafe.Add(a, uint32(b)+128))
	gw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if U < gw {
		goto gG
	}
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	if lK == 0 {
		goto ao
	}
	gx = gw << 1
	gy = U + 2
	if gy < gx {
		goto gH
	}
	cV = gy
gI:
	if cV <= 200 {
		goto gJ
	}
	aB = cV
gK:
	bf = Fn25472(m, aB)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	if bf == 0 {
		goto gL
	}
	if U <= 0 {
		goto ap
	}
	gz = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if U < gz {
		goto gM
	}
	cW = gz
gN:
	if cW < aB {
		goto gO
	}
	cX = aB
gP:
	if cX == 0 {
		goto ap
	}
	lM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	base.MemoryCopy(m, bf, lM, cX)
ap:
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if lN != 0 {
		goto gQ
	}
gR:
	lQ = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(lQ)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bf
	lR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cY = lR
	gA = bf
gS:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cY + 1
	lS = 101
	*(*uint8)(unsafe.Add(a, uint32(cY+gA))) = uint8(lS)
ao:
	cZ = gv - 97
	if 193 < cZ {
		gv = cZ
		goto gF
	}
	c0 = cZ - 97
gT:
	V = *(*int32)(unsafe.Add(a, uint32(b)+128))
	gB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if V < gB {
		goto gU
	}
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	if lV == 0 {
		goto j
	}
	gC = gB << 1
	gD = V + 2
	if gD < gC {
		goto gV
	}
	c1 = gD
gW:
	if c1 <= 200 {
		goto gX
	}
	aC = c1
gY:
	bg = Fn25472(m, aC)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	if bg == 0 {
		goto gZ
	}
	if V <= 0 {
		goto aq
	}
	gE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if V < gE {
		goto g0
	}
	c2 = gE
g1:
	if c2 < aC {
		goto g2
	}
	c3 = aC
g3:
	if c3 == 0 {
		goto aq
	}
	lX = *(*int32)(unsafe.Add(a, uint32(b)+76))
	base.MemoryCopy(m, bg, lX, c3)
aq:
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if lY != 0 {
		goto g4
	}
g5:
	l9 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(l9)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bg
	ma = *(*int32)(unsafe.Add(a, uint32(b)+128))
	c4 = ma
	gF = bg
g6:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c4 + 1
	if uint32(i) < 1280 {
		goto g7
	}
	gG = 197 - c0
g8:
	*(*uint8)(unsafe.Add(a, uint32(c4+gF))) = uint8(gG)
	goto j
gE:
	c0 = d - 1
	goto gT
gL:
	lT = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(lT)
	goto ao
gG:
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cY = U
	gA = lJ
	goto gS
gH:
	cV = gx
	goto gI
gJ:
	aB = 200
	goto gK
gM:
	cW = U
	goto gN
gO:
	cX = cW
	goto gP
gQ:
	lO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn25474(m, lO)
	a = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	goto gR
gZ:
	mb = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(mb)
	goto j
gU:
	lU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c4 = V
	gF = lU
	goto g6
gV:
	c1 = gC
	goto gW
gX:
	aC = 200
	goto gY
g0:
	c2 = V
	goto g1
g2:
	c3 = c2
	goto g3
g4:
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn25474(m, lZ)
	a = m.M
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	goto g5
g7:
	gG = c0 + 5
	goto g8
k:
	he = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if 1280 < uint32(i) {
		goto g9
	}
	bm = i
ha:
	hf = bm & 63
	if hf != 0 {
		goto hb
	}
	dw = 1
hc:
	if ac+dw <= he {
		goto hd
	}
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	if m4 == 0 {
		goto he
	}
	hg = 1
	hh = he << (uint(hg) % 32)
	hi = ac + dw<<(uint(hg)%32)
	if hi < hh {
		goto hf
	}
	dx = hi
hg:
	if dx <= 200 {
		goto hh
	}
	aI = dx
hi:
	bn = Fn25472(m, aI)
	a = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	if bn == 0 {
		goto t
	}
	if ac <= 0 {
		goto ar
	}
	hj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ac < hj {
		goto hj
	}
	dy = hj
hk:
	if dy < aI {
		goto hl
	}
	dz = aI
hm:
	if dz == 0 {
		goto ar
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	base.MemoryCopy(m, bn, m6, dz)
ar:
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if m7 != 0 {
		goto hn
	}
ho:
	na = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(na)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bn
	nb = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dA = nb
	hk = bn
hp:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dA + 1
	nc = int32(uint32(bm) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(dA+hk))) = uint8(nc)
	dB = 0
	if hf == dB {
		k = dB
		goto b
	}
	hl = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hl + 1
	nd = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*uint8)(unsafe.Add(a, uint32(hl+nd))) = uint8(bm)
	k = dB
	goto b
cX:
	if d == 0 {
		goto k
	}
	if d < 34 {
		goto hq
	}
	gH = d + 32
hr:
	W = *(*int32)(unsafe.Add(a, uint32(b)+128))
	gI = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if W < gI {
		goto hs
	}
	md = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	if md == 0 {
		goto as
	}
	gJ = gI << 1
	gK = W + 2
	if gK < gJ {
		goto ht
	}
	c5 = gK
hu:
	if c5 <= 200 {
		goto hv
	}
	aD = c5
hw:
	bh = Fn25472(m, aD)
	a = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	if bh == 0 {
		goto hx
	}
	if W <= 0 {
		goto at
	}
	gL = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if W < gL {
		goto hy
	}
	c6 = gL
hz:
	if c6 < aD {
		goto hA
	}
	c7 = aD
hB:
	if c7 == 0 {
		goto at
	}
	mf = *(*int32)(unsafe.Add(a, uint32(b)+76))
	base.MemoryCopy(m, bh, mf, c7)
at:
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if mg != 0 {
		goto hC
	}
hD:
	mj = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(mj)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bh
	mk = *(*int32)(unsafe.Add(a, uint32(b)+128))
	c8 = mk
	gM = bh
hE:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c8 + 1
	ml = 37
	*(*uint8)(unsafe.Add(a, uint32(c8+gM))) = uint8(ml)
as:
	c9 = gH - 33
	if 65 < c9 {
		gH = c9
		goto hr
	}
	da = c9 - 33
hF:
	X = *(*int32)(unsafe.Add(a, uint32(b)+128))
	gN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if X < gN {
		goto hG
	}
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	if mo == 0 {
		goto k
	}
	gO = gN << 1
	gP = X + 2
	if gP < gO {
		goto hH
	}
	db = gP
hI:
	if db <= 200 {
		goto hJ
	}
	aE = db
hK:
	bi = Fn25472(m, aE)
	a = m.M
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	if bi == 0 {
		goto hL
	}
	if X <= 0 {
		goto au
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if X < gQ {
		goto hM
	}
	dc = gQ
hN:
	if dc < aE {
		goto hO
	}
	dd = aE
hP:
	if dd == 0 {
		goto au
	}
	mq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	base.MemoryCopy(m, bi, mq, dd)
au:
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if mr != 0 {
		goto hQ
	}
hR:
	mu = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(mu)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bi
	mv = *(*int32)(unsafe.Add(a, uint32(b)+128))
	de = mv
	gR = bi
hS:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = de + 1
	if uint32(i) < 1280 {
		goto hT
	}
	gS = 69 - da
hU:
	*(*uint8)(unsafe.Add(a, uint32(de+gR))) = uint8(gS)
	goto k
hq:
	da = d - 1
	goto hF
hx:
	mm = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(mm)
	goto as
hs:
	mc = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c8 = W
	gM = mc
	goto hE
ht:
	c5 = gJ
	goto hu
hv:
	aD = 200
	goto hw
hy:
	c6 = W
	goto hz
hA:
	c7 = c6
	goto hB
hC:
	mh = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn25474(m, mh)
	a = m.M
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	goto hD
hL:
	mw = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(mw)
	goto k
hG:
	mn = *(*int32)(unsafe.Add(a, uint32(b)+76))
	de = X
	gR = mn
	goto hS
hH:
	db = gO
	goto hI
hJ:
	aE = 200
	goto hK
hM:
	dc = X
	goto hN
hO:
	dd = dc
	goto hP
hQ:
	ms = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn25474(m, ms)
	a = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	goto hR
hT:
	gS = da + 5
	goto hU
cY:
	df = i ^ 49152
	if uint32(df) < 50432 {
		goto hV
	}
	gT = df
hW:
	Y = gT
	goto P
hV:
	gT = df - 16384
	goto hW
cZ:
	dl = d - 1
	goto de
c6:
	mH = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(mH)
	goto Q
c1:
	mx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dj = Z
	gZ = mx
	goto dd
c2:
	dg = gW
	goto c3
c4:
	aF = 200
	goto c5
c7:
	dh = Z
	goto c8
c9:
	di = dh
	goto da
db:
	mC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn25474(m, mC)
	a = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	goto dc
dk:
	mR = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(mR)
	goto s
df:
	mI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dp = aa
	g4 = mI
	goto dr
dg:
	dm = g1
	goto dh
di:
	aG = 200
	goto dj
dl:
	dn = aa
	goto dm
dn:
	do = dn
	goto do
dp:
	mN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn25474(m, mN)
	a = m.M
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	goto dq
ds:
	g5 = dl + 133
	goto dt
du:
	dq = 2
	goto dv
dw:
	mS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	du = ab
	hc = mS
	goto dI
dx:
	k = 0
	goto b
dy:
	dr = g9
	goto dz
dA:
	aH = 200
	goto dB
dC:
	ds = ab
	goto dD
dE:
	dt = ds
	goto dF
dG:
	mX = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn25474(m, mX)
	a = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	goto dH
g9:
	bm = i + 16384
	goto ha
hb:
	dw = 2
	goto hc
hd:
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dA = ac
	hk = m3
	goto hp
he:
	k = 0
	goto b
hf:
	dx = hh
	goto hg
hh:
	aI = 200
	goto hi
hj:
	dy = ac
	goto hk
hl:
	dz = dy
	goto hm
hn:
	m8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn25474(m, m8)
	a = m.M
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	goto ho
gm:
	bo = i + 49152
	goto gn
gp:
	dC = 2
	goto gq
gr:
	ne = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dG = ad
	hs = ne
	goto gD
gs:
	k = 0
	goto b
gt:
	dD = hp
	goto gu
gv:
	aJ = 200
	goto gw
gx:
	dE = ad
	goto gy
gz:
	dF = dE
	goto gA
gB:
	nj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn25474(m, nj)
	a = m.M
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	goto gC
U:
	if d6 != 0 {
		goto y
	}
	if bq != 256 {
		goto y
	}
	np = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if np != 0 {
		goto y
	}
	nq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 0 < nq {
		goto hX
	}
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if ns == 0 {
		E = g
		goto g
	}
	dI = Fn25472(m, 200)
	a = m.M
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	if dI == 0 {
		goto hY
	}
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if nu != 0 {
		goto hZ
	}
h0:
	nx = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(nx)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 200
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dI
	ny = *(*int32)(unsafe.Add(a, uint32(b)+68))
	hv = dI
	dJ = ny
h1:
	hw = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dJ + hw
	*(*uint8)(unsafe.Add(a, uint32(dJ+hv))) = uint8(hw)
	E = g
	goto g
l:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+68))
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ag < hJ {
		goto h2
	}
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if nW == 0 {
		goto h3
	}
	hK = hJ << 1
	hL = ag + 2
	if hL < hK {
		goto h4
	}
	dU = hL
h5:
	if dU <= 200 {
		goto h6
	}
	aM = dU
h7:
	bt = Fn25472(m, aM)
	a = m.M
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	if bt == 0 {
		goto h8
	}
	if ag <= 0 {
		goto av
	}
	hM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ag < hM {
		goto h9
	}
	dV = hM
ia:
	if dV < aM {
		goto ib
	}
	dW = aM
ic:
	if dW == 0 {
		goto av
	}
	nY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, bt, nY, dW)
av:
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if nZ != 0 {
		goto id
	}
ie:
	n2 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(n2)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bt
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	hN = bt
	dX = n3
ig:
	hO = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dX + hO
	if bq == 256 {
		goto ih
	}
	hP = int32(uint32(c)>>6) | 252
ii:
	*(*uint8)(unsafe.Add(a, uint32(hN+dX))) = uint8(hP)
h3:
	E = 0
	goto g
hY:
	nU = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(nU)
	E = g
	goto g
y:
	if g == 0 {
		goto l
	}
	if g < 114 {
		goto ij
	}
	hx = g + 112
ik:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	hy = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ae < hy {
		goto il
	}
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if nA == 0 {
		goto aw
	}
	hz = hy << 1
	hA = ae + 2
	if hA < hz {
		goto im
	}
	dK = hA
in:
	if dK <= 200 {
		goto io
	}
	aK = dK
ip:
	br = Fn25472(m, aK)
	a = m.M
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	if br == 0 {
		goto iq
	}
	if ae <= 0 {
		goto ax
	}
	hB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ae < hB {
		goto ir
	}
	dL = hB
is:
	if dL < aK {
		goto it
	}
	dM = aK
iu:
	if dM == 0 {
		goto ax
	}
	nC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, br, nC, dM)
ax:
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if nD != 0 {
		goto iv
	}
iw:
	nG = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(nG)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = br
	nH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dN = nH
	hC = br
ix:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dN + 1
	nI = 140
	*(*uint8)(unsafe.Add(a, uint32(dN+hC))) = uint8(nI)
aw:
	dO = hx - 113
	if 225 < dO {
		hx = dO
		goto ik
	}
	dP = dO - 113
iy:
	af = *(*int32)(unsafe.Add(a, uint32(b)+68))
	hD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if af < hD {
		goto iz
	}
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if nL == 0 {
		goto l
	}
	hE = hD << 1
	hF = af + 2
	if hF < hE {
		goto iA
	}
	dQ = hF
iB:
	if dQ <= 200 {
		goto iC
	}
	aL = dQ
iD:
	bs = Fn25472(m, aL)
	a = m.M
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	if bs == 0 {
		goto iE
	}
	if af <= 0 {
		goto ay
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if af < hG {
		goto iF
	}
	dR = hG
iG:
	if dR < aL {
		goto iH
	}
	dS = aL
iI:
	if dS == 0 {
		goto ay
	}
	nN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, bs, nN, dS)
ay:
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if nO != 0 {
		goto iJ
	}
iK:
	nR = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(nR)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bs
	nS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dT = nS
	hH = bs
iL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dT + 1
	if bq == 256 {
		goto iM
	}
	hI = 252 - dP
iN:
	*(*uint8)(unsafe.Add(a, uint32(dT+hH))) = uint8(hI)
	goto l
hX:
	nr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hv = nr
	dJ = 0
	goto h1
hZ:
	nv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn25474(m, nv)
	a = m.M
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	goto h0
ij:
	dP = g - 1
	goto iy
iq:
	nJ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(nJ)
	goto aw
il:
	nz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dN = ae
	hC = nz
	goto ix
im:
	dK = hz
	goto in
io:
	aK = 200
	goto ip
ir:
	dL = ae
	goto is
it:
	dM = dL
	goto iu
iv:
	nE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn25474(m, nE)
	a = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	goto iw
iE:
	nT = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(nT)
	goto l
iz:
	nK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dT = af
	hH = nK
	goto iL
iA:
	dQ = hE
	goto iB
iC:
	aL = 200
	goto iD
iF:
	dR = af
	goto iG
iH:
	dS = dR
	goto iI
iJ:
	nP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn25474(m, nP)
	a = m.M
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	goto iK
iM:
	hI = dP + 28
	goto iN
h8:
	hQ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(hQ)
	E = hQ
	goto g
h2:
	nV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hN = nV
	dX = ag
	goto ig
h4:
	dU = hK
	goto h5
h6:
	aM = 200
	goto h7
h9:
	dV = ag
	goto ia
ib:
	dW = dV
	goto ic
id:
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn25474(m, n0)
	a = m.M
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	goto ie
ih:
	hP = hO
	goto ii
bV:
	n5 = *(*int32)(unsafe.Add(a, uint32(l5)))
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)+8))
	n7 = m.T0[n6].(func(*base.Module, int32, int32) int32)(m, l5, 2)
	a = m.M
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	if n7 == 0 {
		goto c
	}
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+192)))
	Fn24562(m, l3, 1)
	a = m.M
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	ob = *(*int32)(unsafe.Add(a, uint32(b)+136))
	oc = *(*int32)(unsafe.Add(a, uint32(b)+188))
	od = *(*int32)(unsafe.Add(a, uint32(l3)))
	oe = *(*int32)(unsafe.Add(a, uint32(od)+8))
	m.T0[oe].(func(*base.Module, int32, int32, int32))(m, l3, ob, oc-1)
	a = m.M
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	dY = n9 & 1
	goto bW
bY:
	hU = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if 0 < hU {
		goto iO
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	on = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if on <= d2 {
		goto iP
	}
	hV = d2
iQ:
	ot = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ou = int32(uint32(hT&240)>>4) | d1
	*(*uint8)(unsafe.Add(a, uint32(hV+ot))) = uint8(ou)
iR:
	ov = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = ov + 1
iS:
	d3 = 0
	goto bZ
iO:
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = hU - 1
	goto iS
iP:
	oo = *(*int32)(unsafe.Add(a, uint32(l3)))
	op = *(*int32)(unsafe.Add(a, uint32(oo)+24))
	oq = m.T0[op].(func(*base.Module, int32, int32, int32) int32)(m, l3, 1, d2)
	a = m.M
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	if oq == 0 {
		goto iR
	}
	os = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	hV = os
	goto iQ
b0:
	ox = *(*int32)(unsafe.Add(a, uint32(l5)))
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+8))
	oz = m.T0[oy].(func(*base.Module, int32, int32) int32)(m, l5, 4)
	a = m.M
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
	if oz == 0 {
		goto c
	}
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	Fn24562(m, l3, 1)
	a = m.M
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	oD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	oE = *(*int32)(unsafe.Add(a, uint32(b)+128))
	oF = *(*int32)(unsafe.Add(a, uint32(l3)))
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+8))
	m.T0[oG].(func(*base.Module, int32, int32, int32))(m, l3, oD, oE-1)
	a = m.M
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	d4 = oB & aN
	goto b1
b2:
	oI = *(*int32)(unsafe.Add(a, uint32(l5)))
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+8))
	oK = m.T0[oJ].(func(*base.Module, int32, int32) int32)(m, l5, 5)
	a = m.M
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	if oK == 0 {
		goto c
	}
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	Fn24562(m, l3, 1)
	a = m.M
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	oO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	oP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	oQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)+8))
	m.T0[oR].(func(*base.Module, int32, int32, int32))(m, l3, oO, oP-1)
	a = m.M
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	hY = oM & d4
	goto b3
bP:
	oV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn25474(m, oV)
	a = m.M
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	goto bQ
bR:
	oY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn25474(m, oY)
	a = m.M
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	goto bS
bT:
	o1 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn25474(m, o1)
	a = m.M
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	goto I
	goto I
}
func Fn28028(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var g, d, b, a, h, e, c int32
	g = Fn28022(m, l0)
	f = m.M
	d = g + 1
	b = 0
	if d == b {
		c = b
		goto a
	}
	a = d
b:
	h = int32(*(*uint8)(unsafe.Add(f, uint32(a+(l0-1)))))
	if l1&255 != h {
		goto c
	}
	c = l0 + a - 1
a:
	return c
c:
	e = a - 1
	if e != 0 {
		a = e
		goto b
	}
	c = b
	goto a
}
