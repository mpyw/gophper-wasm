//go:build !arm64 && !amd64

package p28

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p27"
	"unsafe"
)

func Fn7183(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Z, od, b, dg, gb, oe, gc, dh, of, og, aj, oh, di, oi, oj, gd int32
	var ok, ol, dj, om, on, ge, gf, oo, bE, bF, bG, bH, op, g, oq, gg int32
	var bn, or, os, ot, ou, ov, bI, ow, gh, ox, oy, bJ, gi, oz, gj, gk int32
	var bK, gl, gm, oA, gn, oB, gp, gq, gr, oC, oD, oE, aQ, oF, oG, oH int32
	var gs, oI, gt, oJ, c, oK, p, oL, dk, oM, gu, gv, aa, R, oN, S int32
	var dl, gw, oO, gx, dm, gy, bL, bM, oP, gz, oQ, oR, gA, dn, gB, do int32
	var aY, oS, gC, oT, bN, aC, gD, oU, dp, gE, gF, bO, gG, gH, oV, gI int32
	var oW, gJ, gK, gL, oX, oY, oZ, o0, dq, o1, dr, ds, dt, gM, gN, gO int32
	var du, gP, dv, o2, gQ, o3, bo, o4, o5, o6, o7, T, gR, gS, o8, dw int32
	var o9, gT, gU, ak, v, pa, D, aR, gV, pb, dx, gW, gX, bP, gY, gZ int32
	var pc, g0, pd, g1, g2, g3, pe, pf, dy, pg, dz, dA, dB, g4, g5, g6 int32
	var dC, g7, dD, dE, g8, ph, g9, dF, ha, bQ, bR, pi, hb, pj, pk, hc int32
	var dG, hd, dH, aZ, pl, pm, a0, pn, po, pp, pq, he, pr, ps, a1, pt int32
	var pu, hf, pv, pw, px, py, pz, hg, pA, bp, pB, pC, pD, pE, al, hh int32
	var hi, pF, dI, pG, hj, hk, s, ab, pH, aD, dJ, hl, pI, hm, dK, hn int32
	var bS, bT, pJ, ho, pK, pL, hp, dL, hq, dM, bq, pM, dN, pN, pO, hr int32
	var pP, pQ, a2, pR, pS, hs, pT, pU, x, pV, bU, ht, pW, hu, hv, bV int32
	var hw, hx, pX, hy, pY, hz, hA, hB, pZ, p0, hC, p1, br, p2, p3, hD int32
	var p4, p5, dO, dP, p6, hE, dQ, hF, bW, bX, p7, hG, p8, p9, hH, dR int32
	var hI, dS, a3, qa, qb, bY, qc, qd, qe, qf, aE, qg, qh, hJ, qi, aF int32
	var hK, dT, qj, hL, hM, h, y, qk, B, ql, dU, hN, qm, hO, dV, hP int32
	var bZ, b0, qn, hQ, qo, qp, hR, dW, hS, dX, bs, qq, dY, qr, qs, hT int32
	var qt, qu, a4, qv, qw, hU, aS, hV, qx, hW, hX, hY, b1, hZ, h0, qy int32
	var h1, qz, h2, h3, h4, qA, qB, dZ, qC, d0, d1, d2, h5, h6, h7, d3 int32
	var h8, d4, qD, h9, qE, bt, qF, qG, qH, qI, qJ, qK, z, qL, b2, ia int32
	var qM, ib, ic, b3, id, ie, qN, ig, qO, ih, ii, ij, qP, qQ, ik, qR int32
	var bu, qS, qT, il, qU, qV, d5, d6, qW, im, d7, in, b4, b5, qX, io int32
	var qY, qZ, ip, d8, iq, d9, a5, q0, q1, b6, q2, q3, q4, q5, aG, q6 int32
	var q7, ir, q8, K, is, q9, i, ra, it, rb, rc, ea, rd, iu, iv, U int32
	var aT, re, V, eb, iw, rf, ix, ec, iy, b7, b8, rg, iz, rh, ri, iA int32
	var ed, iB, ee, a6, iC, iD, iE, iF, b9, aH, iG, rj, ef, iH, iI, ca int32
	var iJ, iK, rk, iL, rl, iM, iN, iO, rm, rn, ro, rp, eg, rq, eh, ei int32
	var ej, iP, iQ, iR, ek, iS, el, iT, rr, rs, rt, a7, ru, iU, rv, rw int32
	var iV, em, rx, cb, ry, rz, rA, rB, W, iW, en, rC, iX, iY, ac, L int32
	var rD, X, aU, iZ, rE, i0, i1, i2, cc, i3, i4, rF, i5, rG, i6, i7 int32
	var i8, rH, rI, eo, rJ, ep, eq, er, i9, ja, jb, es, jc, et, eu, jd int32
	var rK, je, ev, jf, cd, ce, rL, jg, rM, rN, jh, ew, ji, ex, bv, rO int32
	var ey, rP, jj, jk, jl, rQ, ez, jm, rR, cf, rS, rT, rU, cg, rV, jn int32
	var rW, rX, rY, N, jo, jp, jq, rZ, jr, js, ap, jt, aq, ch, r0, r1 int32
	var r2, ju, E, jv, jw, r3, aI, jx, r4, jy, jz, jA, ci, jB, jC, r5 int32
	var jD, r6, jE, jF, jG, r7, r8, eA, r9, eB, eC, eD, jH, jI, jJ, eE int32
	var jK, eF, sa, ad, sb, cj, jL, sc, jM, jN, ck, jO, jP, sd, jQ, se int32
	var jR, jS, jT, sf, sg, sh, jU, si, sj, a8, sk, sl, sm, ae, sn, so int32
	var sp, jV, sq, cl, jW, sr, jX, jY, cm, jZ, j0, ss, j1, st, j2, j3 int32
	var j4, su, sv, sw, j5, j, sx, sy, ar, j6, sz, sA, eG, eH, sB, j7 int32
	var eI, j8, cn, co, sC, j9, sD, sE, ka, eJ, kb, eK, a9, sF, sG, cp int32
	var sH, kc, sI, sJ, eL, sK, cq, sL, sM, sN, kd, sO, sP, sQ, sR, sS int32
	var sT, ke, sU, kf, sV, eM, sW, sX, kg, eN, eO, sY, as, kh, ki, kj int32
	var sZ, at, kk, kl, au, cr, s0, s1, s2, km, bw, kn, ko, s3, kp, s4 int32
	var s5, s6, ba, s7, s8, s9, eP, ta, tb, tc, kq, td, k, cs, kr, te int32
	var ks, kt, ct, ku, kv, tf, kw, tg, kx, ky, kz, th, ti, tj, av, kA int32
	var tk, tl, eQ, eR, tm, kB, eS, kC, cu, cv, tn, kD, to, tp, kE, eT int32
	var kF, eU, bb, tq, tr, cw, ts, kG, tt, tu, eV, tv, cx, tw, tx, ty int32
	var kH, tz, tA, tB, tC, tD, tE, kI, tF, kJ, tG, aJ, tH, tI, kK, tJ int32
	var bc, kL, eW, tK, kM, kN, F, A, tL, C, tM, eX, kO, tN, kP, eY int32
	var kQ, cy, cz, tO, kR, tP, tQ, kS, eZ, kT, e0, bx, tR, e1, tS, kU int32
	var kV, kW, tT, e2, kX, tU, cA, tV, aV, kY, tW, kZ, k0, k1, cB, k2 int32
	var k3, tX, k4, tY, k5, k6, k7, tZ, t0, e3, t1, e4, e5, e6, k8, k9 int32
	var la, e7, lb, e8, t2, t3, cC, t4, lc, t5, t6, t7, t8, t9, q, ua int32
	var cD, ld, ub, le, lf, cE, lg, lh, uc, li, ud, lj, lk, ll, ue, uf int32
	var ug, aw, lm, uh, ui, e9, fa, uj, ln, fb, lo, cF, cG, uk, lp, ul int32
	var um, lq, fc, lr, fd, bd, un, uo, cH, up, ls, uq, ur, fe, us, cI int32
	var ut, uu, uv, lt, uw, ux, uy, uz, uA, uB, lu, uC, lv, uD, aK, uE int32
	var uF, lw, uG, O, lx, ff, uH, ly, lz, af, ag, uI, aL, fg, lA, uJ int32
	var lB, fh, lC, cJ, cK, uK, lD, uL, uM, lE, fi, lF, fj, by, uN, fk int32
	var uO, lG, lH, lI, uP, fl, lJ, uQ, cL, uR, uS, uT, r, uU, cM, lK int32
	var uV, lL, lM, cN, lN, lO, uW, lP, uX, lQ, lR, lS, uY, uZ, u0, ax int32
	var lT, u1, u2, fm, fn, u3, lU, fo, lV, cO, cP, u4, lW, u5, u6, lX int32
	var fp, lY, fq, be, u7, u8, cQ, u9, lZ, va, vb, fr, vc, cR, vd, ve int32
	var vf, l2, vg, vh, vi, vj, vk, vl, l3, vm, l4, vn, aM, vo, vp, l5 int32
	var vq, aN, l6, fs, vr, l7, l8, am, an, vs, G, aW, l9, vt, ft, ma int32
	var mb, cS, mc, md, vu, me, vv, mf, mg, mh, vw, vx, fu, vy, fv, fw int32
	var fx, mi, mj, mk, fy, ml, fz, mm, vz, fA, mn, vA, mo, fB, mp, cT int32
	var cU, vB, mq, vC, vD, mr, fC, ms, fD, bf, vE, vF, cV, vG, vH, vI int32
	var vJ, vK, bg, vL, mt, vM, vN, fE, vO, cW, vP, vQ, vR, vS, cX, vT int32
	var mu, vU, vV, vW, vX, vY, ao, mv, e, f, d, vZ, fF, v0, mw, mx int32
	var w, P, v1, Y, aX, my, v2, mz, mA, mB, cY, mC, mD, v3, mE, v4 int32
	var mF, mG, mH, v5, v6, fG, v7, fH, fI, fJ, mI, mJ, mK, fK, mL, fL int32
	var fM, mM, v8, mN, fN, mO, cZ, c0, v9, mP, wa, wb, mQ, fO, mR, fP int32
	var bz, wc, fQ, wd, we, mS, wf, wg, bh, wh, wi, mT, wj, mU, wk, bA int32
	var wl, wm, wn, wo, Q, mV, mW, mX, wp, mY, mZ, ay, m0, H, c1, wq int32
	var wr, ws, m1, I, m2, m3, wt, aO, m4, wu, m5, m6, m7, c2, m8, m9 int32
	var wv, na, ww, nb, nc, nd, wx, wy, fR, wz, fS, fT, fU, ne, nf, ng int32
	var fV, nh, fW, wA, ah, wB, c3, ni, wC, nj, nk, c4, nl, nm, wD, nn int32
	var wE, no, np, nq, wF, wG, wH, nr, wI, wJ, bi, wK, wL, wM, ai, wN int32
	var wO, wP, ns, wQ, c5, nt, wR, nu, nv, c6, nw, nx, wS, ny, wT, nz int32
	var nA, nB, wU, wV, wW, nC, t, wX, nD, wY, bB, wZ, w0, nE, w1, w2 int32
	var fX, fY, w3, nF, fZ, nG, c7, c8, w4, nH, w5, w6, nI, f0, nJ, f1 int32
	var bj, w7, w8, c9, w9, xa, xb, xc, f2, xd, xe, nK, f3, f4, xf, az int32
	var nL, nM, nN, xg, nO, aA, nP, J, da, xh, xi, xj, nQ, bC, nR, nS int32
	var xk, nT, xl, xm, xn, bk, xo, xp, xq, f5, xr, xs, xt, nU, xu, u int32
	var db, nV, xv, nW, nX, dc, nY, nZ, xw, n0, xx, n1, n2, n3, xy, xz int32
	var n4, xA, bD, xB, xC, n5, xD, xE, f6, f7, xF, n6, f8, n7, dd, de int32
	var xG, n8, xH, xI, n9, f9, oa, ga, bl, xJ, xK, df, xL, xM, xN, xO int32
	var aP, xP, xQ, ob, xR, bm, oc, l, n, o, aB int32
	var xS, xT, xU, xV, xW, xX, xY, xZ, x0, x1, x2, x3, x4, x5, x6, x7 int64
	var x8, x9, ya, yb, yc int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pD, p4, qe, qH, qU, q4, rX, sz, sP, tk, tA, t6, uh, ux, u1, vh
	_, _, _, _, _, _ = vV, wn, w1, xb, xD, xN
	Z = 0
	od = m.G0
	b = od - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(dg-4) <= 4294967292 {
		goto bD
	}
	gc = l0 + 48
	dh = 9
	of = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if of == 10 {
		goto bE
	}
	aj = gc
bF:
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if oh != 7 {
		goto bG
	}
	if dg == 1 {
		g = Z
		goto A
	}
	di = l0 - -64
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if oi == 4 {
		goto bH
	}
	gd = 2
	ok = Fn9548(m, di, b+12, gd)
	a = m.M
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	if ok != 0 {
		goto aj
	}
	bE = di
	bF = gd
	bG = dh
	bH = 0
L:
	Fn9525(m, bG, bF, 0, bH, bE)
	a = m.M
	op = m.ExcPending
	if op != 0 {
		goto a
	}
	aB = b
k:
	m.G0 = aB + 32
	return
A:
	oq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gg = oq & 256
	if gg == 0 {
		goto M
	}
	bn = *(*int32)(unsafe.Add(a, uint32(aj)))
	or = *(*int32)(unsafe.Add(a, uint32(bn)))
	if uint32(or) < 2 {
		goto M
	}
	os = Fn11278(m, bn)
	a = m.M
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(aj))) = os
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+4)))
	if ou&64 != 0 {
		goto M
	}
	ov = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = ov - 1
M:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bI
	if 7 <= uint32(bI) {
		goto bI
	}
	if int32(1)<<(uint(bI)%32)&67 != 0 {
		goto bJ
	}
	gh = 0
bK:
	if gh != 0 {
		goto ak
	}
	ox = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 < uint32(ox) {
		goto ak
	}
	Fn9533(m, 3, 8810490, 0)
	a = m.M
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	aB = b
	goto k
bD:
	gb = 1
	Fn9524(m, gb, 3)
	a = m.M
	oe = m.ExcPending
	if oe == 0 {
		bE = Z
		bF = Z
		bG = gb
		bH = 0
		goto L
	}
a:
	return
bE:
	og = *(*int32)(unsafe.Add(a, uint32(gc)))
	aj = og + 8
	goto bF
bG:
	bE = aj
	bF = 1
	bG = dh
	bH = 6
	goto L
aj:
	if dg != 3 {
		g = Z
		goto A
	}
	dj = l0 + 80
	om = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if om == 6 {
		goto bL
	}
	ge = 3
	gf = Fn9542(m, dj, ge)
	a = m.M
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	if gf != 0 {
		g = gf
		goto A
	}
	bE = dj
	bF = ge
	bG = dh
	bH = 4
	goto L
bH:
	oj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = oj
	goto aj
bL:
	on = *(*int32)(unsafe.Add(a, uint32(dj)))
	g = on
	goto A
bI:
	Fn9533(m, 2, 8810531, 0)
	a = m.M
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	aB = b
	goto k
ak:
	if g == 0 {
		goto B
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bJ == 0 {
		goto B
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	oz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gi)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(oz)>>(uint(gi)%32))&1 == 0 {
		goto C
	}
	if bJ == 1 {
		goto B
	}
	if bJ != 2 {
		goto bM
	}
	gq = 1
bN:
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(gq+(g+16)))))
	oC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gr)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(oC)>>(uint(gr)%32))&1 == 0 {
		goto C
	}
B:
	oD = *(*int32)(unsafe.Add(a, _consts[2]))
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(oD)+27)))
	if oE&2 != 0 {
		goto bO
	}
	c = Fn10050(m)
	a = m.M
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	if gg == 0 {
		goto bP
	}
	p = *(*int32)(unsafe.Add(a, uint32(aj)))
	oL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch oL {
	case 0:
		goto bQ
	default:
	case 2:
		goto bR
	case 3:
		goto bS
	case 4:
		goto bT
	case 5:
		goto bU
	case 6:
		goto bV
	}
	fF = 0
	v0 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if v0&4 != 0 {
		l = l1
		n = fF
		o = b
		goto c
	}
	mw = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if mw == 0 {
		l = l1
		n = fF
		o = b
		goto c
	}
	mx = *(*int32)(unsafe.Add(a, uint32(p)+16))
	w = mx
	P = fF
bW:
	v1 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if v1 == 0 {
		Q = P
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if Y == 0 {
		Q = P
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if aX == 0 {
		Q = P
		goto d
	}
	my = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	v2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(my)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(v2)>>(uint(my)%32))&1 == 0 {
		Q = P
		goto d
	}
	mz = Y + 16
	if aX == 1 {
		goto al
	}
	if aX != 2 {
		goto bX
	}
	mG = 1
bY:
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(mG+mz))))
	v5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(mH)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(v5)>>(uint(mH)%32))&1 == 0 {
		Q = P
		goto d
	}
al:
	v6 = *(*int32)(unsafe.Add(a, _consts[3]))
	fG = *(*int32)(unsafe.Add(a, uint32(v6)+88))
	if Y == fG {
		Q = P
		goto d
	}
	v7 = *(*int32)(unsafe.Add(a, uint32(fG)+12))
	if v7 == aX {
		goto bZ
	}
b0:
	fM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mM = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	v8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	mN = *(*int32)(unsafe.Add(a, uint32(fM+(mM|v8)<<2)))
	if mN == -1 {
		goto b1
	}
	fN = mN + fM
	mO = *(*int32)(unsafe.Add(a, uint32(fN)+20))
	if mO == Y {
		fP = fN
		goto am
	}
	cZ = fN
	c0 = mO
b2:
	v9 = *(*int32)(unsafe.Add(a, uint32(cZ)+16))
	if v9 != mM {
		goto N
	}
	if c0 == 0 {
		goto N
	}
	mP = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	wa = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if mP != wa {
		goto N
	}
	wb = Fn27942(m, c0+16, Y+16, mP)
	a = m.M
	if wb == 0 {
		fP = cZ
		goto am
	}
N:
	mQ = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	if mQ == -1 {
		goto b3
	}
	fO = mQ + fM
	mR = *(*int32)(unsafe.Add(a, uint32(fO)+20))
	if mR != Y {
		cZ = fO
		c0 = mR
		goto b2
	}
	fP = fO
am:
	bz = fP
an:
	if bz != 0 {
		goto b4
	}
	wj = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if wj == 10 {
		goto b5
	}
	bA = Fn9460(m)
	a = m.M
	wl = m.ExcPending
	if wl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bA))) = 111669149698
	ya = *(*int64)(unsafe.Add(a, uint32(w)))
	wm = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(bA)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(bA)+16)) = wm
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = ya
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(w))) = bA
b6:
	wn = Fn11284(m, c, Y, w)
	a = m.M
	wo = m.ExcPending
	if wo != 0 {
		goto a
	}
b7:
	Q = P + 1
d:
	mV = w + 24
	if mV != mx+mw*24 {
		w = mV
		P = Q
		goto bW
	}
	l = l1
	n = Q
	o = b
c:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	aB = o
	goto k
bJ:
	gh = base.B2i32(uint32(bI) <= 6)
	goto bK
bS:
	nM = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if nM == 0 {
		goto b8
	}
	nN = g + 16
	xg = *(*int32)(unsafe.Add(a, uint32(p)+16))
	nO = Z
	aA = 0
	nP = nM
	J = xg
	da = Z
b9:
	xh = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if xh&4 != 0 {
		goto ca
	}
	xi = *(*int32)(unsafe.Add(a, uint32(J)+20))
	xj = *(*int32)(unsafe.Add(a, uint32(J)+16))
	nQ = xj
	bC = xi
	nR = da
	nS = J + 24
cb:
	xk = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if xk == 0 {
		bm = aA
		goto D
	}
	if bC != 0 {
		goto cc
	}
	bk = Fn11639(m, nQ)
	a = m.M
	xo = m.ExcPending
	if xo != 0 {
		goto a
	}
	xp = *(*int32)(unsafe.Add(a, uint32(g)+12))
	xq = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	f5 = Fn11779(m, nN, xp, 9005075, 1, bk+16, xq)
	a = m.M
	xr = m.ExcPending
	if xr != 0 {
		goto a
	}
	xs = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+4)))
	if xs&64 != 0 {
		u = f5
		goto O
	}
	xt = *(*int32)(unsafe.Add(a, uint32(bk)))
	nU = xt - 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = nU
	if nU != 0 {
		u = f5
		goto O
	}
	Fn9438(m, bk)
	a = m.M
	xu = m.ExcPending
	if xu != 0 {
		goto a
	}
	u = f5
O:
	db = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if db == 0 {
		aP = aA
		goto u
	}
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	xv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(nV)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(xv)>>(uint(nV)%32))&1 == 0 {
		aP = aA
		goto u
	}
	if db == 1 {
		goto ao
	}
	if db != 2 {
		goto cd
	}
	n2 = 1
ce:
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(n2+(u+16)))))
	xy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(n3)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(xy)>>(uint(n3)%32))&1 == 0 {
		aP = aA
		goto u
	}
ao:
	xz = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if xz == 10 {
		goto cf
	}
	bD = Fn9460(m)
	a = m.M
	xB = m.ExcPending
	if xB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bD))) = 111669149698
	yc = *(*int64)(unsafe.Add(a, uint32(J)))
	xC = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(bD)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(bD)+16)) = xC
	*(*int64)(unsafe.Add(a, uint32(bD)+8)) = yc
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(J))) = bD
cg:
	n5 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if n5 == 0 {
		goto ch
	}
	f6 = n5
ci:
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	xF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n6 = *(*int32)(unsafe.Add(a, uint32(f7+(xF|f6)<<2)))
	if n6 == -1 {
		goto cj
	}
	f8 = n6 + f7
	n7 = *(*int32)(unsafe.Add(a, uint32(f8)+20))
	if n7 == u {
		ga = f8
		goto ap
	}
	dd = f8
	de = n7
ck:
	xG = *(*int32)(unsafe.Add(a, uint32(dd)+16))
	if xG != f6 {
		goto P
	}
	if de == 0 {
		goto P
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(de)+12))
	xH = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if n8 != xH {
		goto P
	}
	xI = Fn27942(m, de+16, u+16, n8)
	a = m.M
	if xI == 0 {
		ga = dd
		goto ap
	}
P:
	n9 = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	if n9 == -1 {
		goto cl
	}
	f9 = n9 + f7
	oa = *(*int32)(unsafe.Add(a, uint32(f9)+20))
	if oa != u {
		dd = f9
		de = oa
		goto ck
	}
	ga = f9
ap:
	bl = ga
aq:
	if bl != 0 {
		goto cm
	}
	xN = Fn11284(m, c, u, J)
	a = m.M
	xO = m.ExcPending
	if xO != 0 {
		goto a
	}
cn:
	aP = aA + 1
u:
	xP = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if xP&64 != 0 {
		bm = aP
		goto D
	}
	xQ = *(*int32)(unsafe.Add(a, uint32(u)))
	ob = xQ - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = ob
	if ob != 0 {
		bm = aP
		goto D
	}
	Fn9438(m, u)
	a = m.M
	xR = m.ExcPending
	if xR != 0 {
		goto a
	}
	bm = aP
D:
	oc = nP - 1
	if oc != 0 {
		nO = bC
		aA = bm
		nP = oc
		J = nS
		da = nR
		goto b9
	}
	l = l1
	n = bm
	o = b
	goto c
bT:
	mW = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if mW == 0 {
		goto co
	}
	mX = g + 16
	wp = *(*int32)(unsafe.Add(a, uint32(p)+16))
	mY = 0
	mZ = mY
	ay = mY
	m0 = mW
	H = wp
	c1 = Z
cp:
	wq = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if wq&4 != 0 {
		goto cq
	}
	wr = *(*int32)(unsafe.Add(a, uint32(H)+20))
	ws = *(*int32)(unsafe.Add(a, uint32(H)+16))
	m1 = ws
	I = wr
	m2 = c1
	m3 = H + 24
cr:
	wt = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if wt == 0 {
		az = ay
		goto o
	}
	if I != 0 {
		goto cs
	}
	bi = Fn11639(m, m1)
	a = m.M
	wK = m.ExcPending
	if wK != 0 {
		goto a
	}
	wL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	wM = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	ai = Fn11779(m, mX, wL, 9005075, 1, bi+16, wM)
	a = m.M
	wN = m.ExcPending
	if wN != 0 {
		goto a
	}
	wO = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+4)))
	if wO&64 != 0 {
		goto ar
	}
	wP = *(*int32)(unsafe.Add(a, uint32(bi)))
	ns = wP - 1
	*(*int32)(unsafe.Add(a, uint32(bi))) = ns
	if ns != 0 {
		goto ar
	}
	Fn9438(m, bi)
	a = m.M
	wQ = m.ExcPending
	if wQ != 0 {
		goto a
	}
ar:
	c5 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if c5 == 0 {
		goto E
	}
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+16)))
	wR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(nt)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(wR)>>(uint(nt)%32))&1 == 0 {
		goto E
	}
	if c5 == 1 {
		t = ai
		goto l
	}
	if c5 != 2 {
		goto ct
	}
	nA = 1
cu:
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(nA+(ai+16)))))
	wU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(nB)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(wU)>>(uint(nB)%32))&1 != 0 {
		t = ai
		goto l
	}
E:
	wV = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	if wV&64 != 0 {
		az = ay
		goto o
	}
	wW = *(*int32)(unsafe.Add(a, uint32(ai)))
	nC = wW - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = nC
	if nC == 0 {
		f3 = ai
		f4 = ay
		goto Q
	}
	az = ay
o:
	nL = m0 - 1
	if nL != 0 {
		mZ = I
		ay = az
		m0 = nL
		H = m3
		c1 = m2
		goto cp
	}
	l = l1
	n = az
	o = b
	goto c
bP:
	i = *(*int32)(unsafe.Add(a, uint32(aj)))
	ra = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	it = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = it
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ra
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if it&65280 != 0 {
		goto cv
	}
cw:
	rc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch rc {
	case 0:
		goto cx
	default:
	case 2:
		goto cy
	case 3:
		goto cz
	case 4:
		goto cA
	case 5:
		goto cB
	case 6:
		goto cC
	}
	en = 0
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if rC&4 != 0 {
		e = l1
		f = en
		d = b
		goto b
	}
	iX = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if iX == 0 {
		e = l1
		f = en
		d = b
		goto b
	}
	iY = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ac = iY
	L = en
cD:
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+8)))
	if rD == 0 {
		N = L
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	if X == 0 {
		N = L
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if aU == 0 {
		N = L
		goto e
	}
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	rE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(iZ)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(rE)>>(uint(iZ)%32))&1 == 0 {
		N = L
		goto e
	}
	i0 = X + 16
	if aU == 1 {
		goto as
	}
	if aU != 2 {
		goto cE
	}
	i7 = 1
cF:
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(i7+i0))))
	rH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i8)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(rH)>>(uint(i8)%32))&1 == 0 {
		N = L
		goto e
	}
as:
	rI = *(*int32)(unsafe.Add(a, _consts[3]))
	eo = *(*int32)(unsafe.Add(a, uint32(rI)+88))
	if X == eo {
		N = L
		goto e
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(eo)+12))
	if rJ == aU {
		goto cG
	}
cH:
	eu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jd = *(*int32)(unsafe.Add(a, uint32(X)+8))
	rK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	je = *(*int32)(unsafe.Add(a, uint32(eu+(jd|rK)<<2)))
	if je == -1 {
		goto cI
	}
	ev = je + eu
	jf = *(*int32)(unsafe.Add(a, uint32(ev)+20))
	if jf == X {
		ex = ev
		goto at
	}
	cd = ev
	ce = jf
cJ:
	rL = *(*int32)(unsafe.Add(a, uint32(cd)+16))
	if rL != jd {
		goto R
	}
	if ce == 0 {
		goto R
	}
	jg = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	rM = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if jg != rM {
		goto R
	}
	rN = Fn27942(m, ce+16, X+16, jg)
	a = m.M
	if rN == 0 {
		ex = cd
		goto at
	}
R:
	jh = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	if jh == -1 {
		goto cK
	}
	ew = jh + eu
	ji = *(*int32)(unsafe.Add(a, uint32(ew)+20))
	if ji != X {
		cd = ew
		ce = ji
		goto cJ
	}
	ex = ew
at:
	bv = ex
au:
	if bv != 0 {
		goto cL
	}
	rT = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+8)))
	if rT == 10 {
		goto cM
	}
	cg = ac
cN:
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+9)))
	if rV != 0 {
		goto cO
	}
cP:
	rX = Fn11284(m, c, X, cg)
	a = m.M
	rY = m.ExcPending
	if rY != 0 {
		goto a
	}
cQ:
	N = L + 1
e:
	jo = ac + 24
	if jo != iY+iX*24 {
		ac = jo
		L = N
		goto cD
	}
	e = l1
	f = N
	d = b
b:
	Fn11796(m, d+16)
	a = m.M
	vZ = m.ExcPending
	if vZ != 0 {
		goto a
	}
	l = e
	n = f
	o = d
	goto c
C:
	Fn9533(m, 3, 8605470, 0)
	a = m.M
	q9 = m.ExcPending
	if q9 != 0 {
		goto a
	}
	aB = b
	goto k
bM:
	gj = 1
	gk = bJ - gj
	bK = 0
cR:
	gl = bK + g
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(gl+17))))
	oA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gm)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(oA)>>(uint(gm)%32))&1 == 0 {
		goto C
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(gl+18))))
	oB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gn)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(oB)>>(uint(gn)%32))&1 == 0 {
		goto C
	}
	gp = bK + 2
	if gk&-2 != gp {
		bK = gp
		goto cR
	}
	if gk&gj == 0 {
		goto B
	}
	gq = bK + 3
	goto bN
bO:
	aQ = Fn10019(m)
	a = m.M
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	oG = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = oG
	Fn11869(m, 0, 8403319, b)
	a = m.M
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if gs&64 != 0 {
		aB = b
		goto k
	}
	oI = *(*int32)(unsafe.Add(a, uint32(aQ)))
	gt = oI - 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gt
	if gt != 0 {
		aB = b
		goto k
	}
	if gs&128 != 0 {
		goto cS
	}
	Fn9438(m, aQ)
	a = m.M
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	aB = b
	goto k
cS:
	Fn27978(m, aQ)
	a = m.M
	aB = b
	goto k
bR:
	dT = 0
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if qj&4 != 0 {
		l = l1
		n = dT
		o = b
		goto c
	}
	hL = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if hL == 0 {
		l = l1
		n = dT
		o = b
		goto c
	}
	hM = *(*int32)(unsafe.Add(a, uint32(p)+16))
	h = hM
	y = dT
cT:
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if qk == 0 {
		K = y
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if B == 0 {
		K = y
		goto f
	}
	ql = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if ql == 0 {
		K = y
		goto f
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hN = *(*int32)(unsafe.Add(a, uint32(B)+8))
	qm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hO = *(*int32)(unsafe.Add(a, uint32(dU+(hN|qm)<<2)))
	if hO == -1 {
		goto cU
	}
	dV = hO + dU
	hP = *(*int32)(unsafe.Add(a, uint32(dV)+20))
	if hP == B {
		dX = dV
		goto av
	}
	bZ = dV
	b0 = hP
cV:
	qn = *(*int32)(unsafe.Add(a, uint32(bZ)+16))
	if qn != hN {
		goto S
	}
	if b0 == 0 {
		goto S
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	qo = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if hQ != qo {
		goto S
	}
	qp = Fn27942(m, b0+16, B+16, hQ)
	a = m.M
	if qp == 0 {
		dX = bZ
		goto av
	}
S:
	hR = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	if hR == -1 {
		goto cW
	}
	dW = hR + dU
	hS = *(*int32)(unsafe.Add(a, uint32(dW)+20))
	if hS != B {
		bZ = dW
		b0 = hS
		goto cV
	}
	dX = dW
av:
	bs = dX
aw:
	if bs != 0 {
		goto cX
	}
	aS = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if aS == 0 {
		K = y
		goto f
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	qx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hV)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(qx)>>(uint(hV)%32))&1 == 0 {
		K = y
		goto f
	}
	hW = B + 16
	if aS == 1 {
		goto ax
	}
	if aS != 2 {
		goto cY
	}
	h3 = 1
cZ:
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(h3+hW))))
	qA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(h4)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(qA)>>(uint(h4)%32))&1 == 0 {
		K = y
		goto f
	}
ax:
	qB = *(*int32)(unsafe.Add(a, _consts[3]))
	dZ = *(*int32)(unsafe.Add(a, uint32(qB)+88))
	if B == dZ {
		goto F
	}
	qC = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	if qC == aS {
		goto c0
	}
c1:
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if qD == 10 {
		goto c2
	}
	bt = Fn9460(m)
	a = m.M
	qF = m.ExcPending
	if qF != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bt))) = 111669149698
	xY = *(*int64)(unsafe.Add(a, uint32(h)))
	qG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(bt)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(bt)+16)) = qG
	*(*int64)(unsafe.Add(a, uint32(bt)+8)) = xY
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
c3:
	qH = Fn11284(m, c, B, h)
	a = m.M
	qI = m.ExcPending
	if qI != 0 {
		goto a
	}
c4:
	K = y + 1
f:
	is = h + 24
	if is != hM+hL*24 {
		h = is
		y = K
		goto cT
	}
	l = l1
	n = K
	o = b
	goto c
bU:
	dI = 0
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if pG&4 != 0 {
		l = l1
		n = dI
		o = b
		goto c
	}
	hj = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if hj == 0 {
		l = l1
		n = dI
		o = b
		goto c
	}
	hk = *(*int32)(unsafe.Add(a, uint32(p)+16))
	s = hk
	ab = dI
c5:
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if pH == 0 {
		aF = ab
		goto q
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if aD == 0 {
		aF = ab
		goto q
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hl = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	pI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hm = *(*int32)(unsafe.Add(a, uint32(dJ+(hl|pI)<<2)))
	if hm == -1 {
		goto c6
	}
	dK = hm + dJ
	hn = *(*int32)(unsafe.Add(a, uint32(dK)+20))
	if hn == aD {
		dM = dK
		goto ay
	}
	bS = dK
	bT = hn
c7:
	pJ = *(*int32)(unsafe.Add(a, uint32(bS)+16))
	if pJ != hl {
		goto T
	}
	if bT == 0 {
		goto T
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	pK = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if ho != pK {
		goto T
	}
	pL = Fn27942(m, bT+16, aD+16, ho)
	a = m.M
	if pL == 0 {
		dM = bS
		goto ay
	}
T:
	hp = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	if hp == -1 {
		goto c8
	}
	dL = hp + dJ
	hq = *(*int32)(unsafe.Add(a, uint32(dL)+20))
	if hq != aD {
		bS = dL
		bT = hq
		goto c7
	}
	dM = dL
ay:
	bq = dM
az:
	if bq == 0 {
		aF = ab
		goto q
	}
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+8)))
	if pM != 12 {
		goto aA
	}
	dN = *(*int32)(unsafe.Add(a, uint32(bq)))
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(dN)+8)))
	if pN != 0 {
		goto aA
	}
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if pO == 10 {
		goto c9
	}
	a2 = Fn9460(m)
	a = m.M
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(a2))) = 111669149698
	xV = *(*int64)(unsafe.Add(a, uint32(s)))
	pS = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(a2)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(a2)+16)) = pS
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = xV
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	hs = a2
da:
	*(*int32)(unsafe.Add(a, uint32(dN)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(dN))) = hs
	aF = ab + 1
q:
	hK = s + 24
	if hK != hk+hj*24 {
		s = hK
		ab = aF
		goto c5
	}
	l = l1
	n = aF
	o = b
	goto c
bQ:
	dw = 0
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if o9&4 != 0 {
		l = l1
		n = dw
		o = b
		goto c
	}
	gT = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if gT == 0 {
		l = l1
		n = dw
		o = b
		goto c
	}
	gU = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ak = dw
	v = gU
db:
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if pa == 0 {
		al = ak
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if D == 0 {
		al = ak
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if aR == 0 {
		al = ak
		goto m
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	pb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gV)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(pb)>>(uint(gV)%32))&1 == 0 {
		al = ak
		goto m
	}
	dx = D + 16
	if aR == 1 {
		goto aB
	}
	if aR != 2 {
		goto dc
	}
	g2 = 1
dd:
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(g2+dx))))
	pe = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g3)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(pe)>>(uint(g3)%32))&1 == 0 {
		al = ak
		goto m
	}
aB:
	pf = *(*int32)(unsafe.Add(a, _consts[3]))
	dy = *(*int32)(unsafe.Add(a, uint32(pf)+88))
	if D == dy {
		goto aC
	}
	pg = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	if pg == aR {
		goto de
	}
df:
	dE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g8 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ph = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g9 = *(*int32)(unsafe.Add(a, uint32(dE+(g8|ph)<<2)))
	if g9 == -1 {
		goto dg
	}
	dF = g9 + dE
	ha = *(*int32)(unsafe.Add(a, uint32(dF)+20))
	if ha == D {
		dH = dF
		goto aD
	}
	bQ = dF
	bR = ha
dh:
	pi = *(*int32)(unsafe.Add(a, uint32(bQ)+16))
	if pi != g8 {
		goto U
	}
	if bR == 0 {
		goto U
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	pj = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if hb != pj {
		goto U
	}
	pk = Fn27942(m, bR+16, D+16, hb)
	a = m.M
	if pk == 0 {
		dH = bQ
		goto aD
	}
U:
	hc = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	if hc == -1 {
		goto di
	}
	dG = hc + dE
	hd = *(*int32)(unsafe.Add(a, uint32(dG)+20))
	if hd != D {
		bQ = dG
		bR = hd
		goto dh
	}
	dH = dG
aD:
	aZ = dH
aE:
	if aZ != 0 {
		goto dj
	}
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if pz == 10 {
		goto dk
	}
	bp = Fn9460(m)
	a = m.M
	pB = m.ExcPending
	if pB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bp))) = 111669149698
	xU = *(*int64)(unsafe.Add(a, uint32(v)))
	pC = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(bp)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(bp)+16)) = pC
	*(*int64)(unsafe.Add(a, uint32(bp)+8)) = xU
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(v))) = bp
dl:
	pD = Fn11284(m, c, D, v)
	a = m.M
	pE = m.ExcPending
	if pE != 0 {
		goto a
	}
dm:
	al = ak + 1
m:
	hh = v + 24
	if hh != gU+gT*24 {
		ak = al
		v = hh
		goto db
	}
	l = l1
	n = al
	o = b
	goto c
bV:
	dk = 0
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if oM&4 != 0 {
		l = l1
		n = dk
		o = b
		goto c
	}
	gu = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if gu == 0 {
		l = l1
		n = dk
		o = b
		goto c
	}
	gv = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aa = gv
	R = dk
dn:
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if oN == 0 {
		T = R
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if S == 0 {
		T = R
		goto i
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gw = *(*int32)(unsafe.Add(a, uint32(S)+8))
	oO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gx = *(*int32)(unsafe.Add(a, uint32(dl+(gw|oO)<<2)))
	if gx == -1 {
		goto do
	}
	dm = gx + dl
	gy = *(*int32)(unsafe.Add(a, uint32(dm)+20))
	if gy == S {
		do = dm
		goto aF
	}
	bL = dm
	bM = gy
dp:
	oP = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	if oP != gw {
		goto V
	}
	if bM == 0 {
		goto V
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	oQ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if gz != oQ {
		goto V
	}
	oR = Fn27942(m, bM+16, S+16, gz)
	a = m.M
	if oR == 0 {
		do = bL
		goto aF
	}
V:
	gA = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	if gA == -1 {
		goto dq
	}
	dn = gA + dl
	gB = *(*int32)(unsafe.Add(a, uint32(dn)+20))
	if gB != S {
		bL = dn
		bM = gB
		goto dp
	}
	do = dn
aF:
	aY = do
aG:
	if aY == 0 {
		T = R
		goto i
	}
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+8)))
	if oS == 12 {
		goto dr
	}
	bN = aY
ds:
	aC = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if aC == 0 {
		T = R
		goto i
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(S)+16)))
	oU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gD)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(oU)>>(uint(gD)%32))&1 == 0 {
		T = R
		goto i
	}
	dp = S + 16
	if aC == 1 {
		goto aH
	}
	if aC != 2 {
		goto dt
	}
	gK = 1
du:
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(gK+dp))))
	oX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gL)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(oX)>>(uint(gL)%32))&1 == 0 {
		T = R
		goto i
	}
dv:
	if aC != 7 {
		goto aH
	}
	oY = *(*int32)(unsafe.Add(a, uint32(dp)))
	oZ = *(*int32)(unsafe.Add(a, uint32(S+19)))
	if oY^1112493127|(oZ^1397506370) == 0 {
		T = R
		goto i
	}
aH:
	o0 = *(*int32)(unsafe.Add(a, _consts[3]))
	dq = *(*int32)(unsafe.Add(a, uint32(o0)+88))
	if S == dq {
		goto aI
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	if o1 == aC {
		goto dw
	}
dx:
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if o2 == 10 {
		goto dy
	}
	bo = Fn9460(m)
	a = m.M
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bo))) = 111669149698
	xS = *(*int64)(unsafe.Add(a, uint32(aa)))
	o5 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*int32)(unsafe.Add(a, uint32(bo)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(bo)+16)) = o5
	*(*int64)(unsafe.Add(a, uint32(bo)+8)) = xS
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(aa))) = bo
dz:
	Fn11796(m, bN)
	a = m.M
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(bN))) = o7
	T = R + 1
i:
	gR = aa + 24
	if gR != gv+gu*24 {
		aa = gR
		R = T
		goto dn
	}
	l = l1
	n = T
	o = b
	goto c
dA:
	gS = 0
	Fn11869(m, gS, 8534630, gS)
	a = m.M
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	l = l1
	n = -1
	o = b
	goto c
aI:
	goto dA
do:
	aY = 0
	goto aG
dq:
	aY = 0
	goto aG
dr:
	gC = *(*int32)(unsafe.Add(a, uint32(aY)))
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(gC)+8)))
	if oT == 0 {
		T = R
		goto i
	}
	bN = gC
	goto ds
dt:
	gE = 1
	gF = aC - gE
	bO = 0
dB:
	gG = bO + S
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(gG+17))))
	oV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gH)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(oV)>>(uint(gH)%32))&1 == 0 {
		T = R
		goto i
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(gG+18))))
	oW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gI)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(oW)>>(uint(gI)%32))&1 == 0 {
		T = R
		goto i
	}
	gJ = bO + 2
	if gF&-2 != gJ {
		bO = gJ
		goto dB
	}
	if gF&gE == 0 {
		goto dv
	}
	gK = bO + 3
	goto du
dw:
	dr = 0
	if aC == dr {
		dv = dr
		goto aJ
	}
	ds = dp
	dt = dq + 16
	gM = aC
dC:
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	if gN == gO {
		goto dD
	}
	dv = gN - gO
aJ:
	if dv == 0 {
		goto aI
	}
	goto dx
dD:
	du = 1
	gP = gM - du
	if gP != 0 {
		ds = ds + du
		dt = dt + du
		gM = gP
		goto dC
	}
	dv = dr
	goto aJ
dy:
	gQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	o3 = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = o3 + 1
	goto dz
dE:
	hi = 0
	Fn11869(m, hi, 8534630, hi)
	a = m.M
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	l = l1
	n = -1
	o = b
	goto c
aC:
	goto dE
dc:
	gW = 1
	gX = aR - gW
	bP = 0
dF:
	gY = bP + D
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(gY+17))))
	pc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gZ)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(pc)>>(uint(gZ)%32))&1 == 0 {
		al = ak
		goto m
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(gY+18))))
	pd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g0)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(pd)>>(uint(g0)%32))&1 == 0 {
		al = ak
		goto m
	}
	g1 = bP + 2
	if gX&-2 != g1 {
		bP = g1
		goto dF
	}
	if gX&gW == 0 {
		goto aB
	}
	g2 = bP + 3
	goto dd
de:
	dz = 0
	if aR == dz {
		dD = dz
		goto aK
	}
	dA = dx
	dB = dy + 16
	g4 = aR
dG:
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	if g5 == g6 {
		goto dH
	}
	dD = g5 - g6
aK:
	if dD == 0 {
		goto aC
	}
	goto df
dH:
	dC = 1
	g7 = g4 - dC
	if g7 != 0 {
		dA = dA + dC
		dB = dB + dC
		g4 = g7
		goto dG
	}
	dD = dz
	goto aK
dg:
	aZ = 0
	goto aE
di:
	aZ = 0
	goto aE
dj:
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+8)))
	if pl == 12 {
		goto dI
	}
	a0 = aZ
dJ:
	pn = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if pn == 7 {
		goto dK
	}
dL:
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if pq == 10 {
		goto dM
	}
	a1 = Fn9460(m)
	a = m.M
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(a1))) = 111669149698
	xT = *(*int64)(unsafe.Add(a, uint32(v)))
	pu = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(a1)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(a1)+16)) = pu
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = xT
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(v))) = a1
	hf = a1
dN:
	pv = *(*int32)(unsafe.Add(a, uint32(a0)))
	pw = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	px = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = px
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = pw
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = pv
	*(*int32)(unsafe.Add(a, uint32(a0))) = hf
	Fn11796(m, b+16)
	a = m.M
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	goto dm
dI:
	pm = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = pm
	goto dJ
dK:
	po = *(*int32)(unsafe.Add(a, uint32(dx)))
	pp = *(*int32)(unsafe.Add(a, uint32(D+19)))
	if po^1112493127|(pp^1397506370) == 0 {
		al = ak
		goto m
	}
	goto dL
dM:
	he = *(*int32)(unsafe.Add(a, uint32(v)))
	pr = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(he))) = pr + 1
	ps = *(*int32)(unsafe.Add(a, uint32(v)))
	hf = ps
	goto dN
dk:
	hg = *(*int32)(unsafe.Add(a, uint32(v)))
	pA = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = pA + 1
	goto dl
c6:
	bq = 0
	goto az
c8:
	bq = 0
	goto az
aA:
	pT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	pU = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	x = Fn11779(m, g+16, pT, 9005075, 1, aD+16, pU)
	a = m.M
	pV = m.ExcPending
	if pV != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if bU == 0 {
		aE = ab
		goto v
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	pW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ht)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(pW)>>(uint(ht)%32))&1 == 0 {
		aE = ab
		goto v
	}
	if bU == 1 {
		goto aL
	}
	if bU != 2 {
		goto dO
	}
	hA = 1
dP:
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(hA+(x+16)))))
	pZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hB)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(pZ)>>(uint(hB)%32))&1 == 0 {
		aE = ab
		goto v
	}
aL:
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if p0 == 10 {
		goto dQ
	}
	br = Fn9460(m)
	a = m.M
	p2 = m.ExcPending
	if p2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(br))) = 111669149698
	xW = *(*int64)(unsafe.Add(a, uint32(s)))
	p3 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(br)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(br)+16)) = p3
	*(*int64)(unsafe.Add(a, uint32(br)+8)) = xW
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(s))) = br
dR:
	hD = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if hD == 0 {
		goto dS
	}
	dO = hD
dT:
	dP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hE = *(*int32)(unsafe.Add(a, uint32(dP+(p6|dO)<<2)))
	if hE == -1 {
		goto dU
	}
	dQ = hE + dP
	hF = *(*int32)(unsafe.Add(a, uint32(dQ)+20))
	if hF == x {
		dS = dQ
		goto aM
	}
	bW = dQ
	bX = hF
dV:
	p7 = *(*int32)(unsafe.Add(a, uint32(bW)+16))
	if p7 != dO {
		goto W
	}
	if bX == 0 {
		goto W
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	p8 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if hG != p8 {
		goto W
	}
	p9 = Fn27942(m, bX+16, x+16, hG)
	a = m.M
	if p9 == 0 {
		dS = bW
		goto aM
	}
W:
	hH = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	if hH == -1 {
		goto dW
	}
	dR = hH + dP
	hI = *(*int32)(unsafe.Add(a, uint32(dR)+20))
	if hI != x {
		bW = dR
		bX = hI
		goto dV
	}
	dS = dR
aM:
	a3 = dS
aN:
	if a3 != 0 {
		goto dX
	}
	qe = Fn11284(m, c, x, s)
	a = m.M
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
dY:
	aE = ab + 1
v:
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if qg&64 != 0 {
		aF = aE
		goto q
	}
	qh = *(*int32)(unsafe.Add(a, uint32(x)))
	hJ = qh - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = hJ
	if hJ != 0 {
		aF = aE
		goto q
	}
	Fn9438(m, x)
	a = m.M
	qi = m.ExcPending
	if qi != 0 {
		goto a
	}
	aF = aE
	goto q
c9:
	hr = *(*int32)(unsafe.Add(a, uint32(s)))
	pP = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = pP + 1
	pQ = *(*int32)(unsafe.Add(a, uint32(s)))
	hs = pQ
	goto da
dO:
	hu = 1
	hv = bU - hu
	bV = 0
dZ:
	hw = bV + x
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(hw+17))))
	pX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hx)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(pX)>>(uint(hx)%32))&1 == 0 {
		aE = ab
		goto v
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(hw+18))))
	pY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hy)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(pY)>>(uint(hy)%32))&1 == 0 {
		aE = ab
		goto v
	}
	hz = bV + 2
	if hv&-2 != hz {
		bV = hz
		goto dZ
	}
	if hv&hu == 0 {
		goto aL
	}
	hA = bV + 3
	goto dP
dQ:
	hC = *(*int32)(unsafe.Add(a, uint32(s)))
	p1 = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = p1 + 1
	goto dR
dS:
	p4 = Fn11765(m, x)
	a = m.M
	p5 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dO = p5
	goto dT
dU:
	a3 = 0
	goto aN
dW:
	a3 = 0
	goto aN
dX:
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+8)))
	if qa == 12 {
		goto d0
	}
	bY = a3
d1:
	Fn11796(m, bY)
	a = m.M
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
	qd = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(bY))) = qd
	goto dY
d0:
	qb = *(*int32)(unsafe.Add(a, uint32(a3)))
	bY = qb
	goto d1
F:
	qJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	qK = *(*int32)(unsafe.Add(a, uint32(B)+12))
	z = Fn11779(m, g+16, qJ, 9005075, 1, B+16, qK)
	a = m.M
	qL = m.ExcPending
	if qL != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if b2 == 0 {
		aG = y
		goto w
	}
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	qM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ia)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(qM)>>(uint(ia)%32))&1 == 0 {
		aG = y
		goto w
	}
	if b2 == 1 {
		goto aO
	}
	if b2 != 2 {
		goto d2
	}
	ii = 1
d3:
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(ii+(z+16)))))
	qP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ij)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(qP)>>(uint(ij)%32))&1 == 0 {
		aG = y
		goto w
	}
aO:
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if qQ == 10 {
		goto d4
	}
	bu = Fn9460(m)
	a = m.M
	qS = m.ExcPending
	if qS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bu))) = 111669149698
	xZ = *(*int64)(unsafe.Add(a, uint32(h)))
	qT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(bu)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(bu)+16)) = qT
	*(*int64)(unsafe.Add(a, uint32(bu)+8)) = xZ
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
d5:
	il = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if il == 0 {
		goto d6
	}
	d5 = il
d7:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	qW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	im = *(*int32)(unsafe.Add(a, uint32(d6+(qW|d5)<<2)))
	if im == -1 {
		goto d8
	}
	d7 = im + d6
	in = *(*int32)(unsafe.Add(a, uint32(d7)+20))
	if in == z {
		d9 = d7
		goto aP
	}
	b4 = d7
	b5 = in
d9:
	qX = *(*int32)(unsafe.Add(a, uint32(b4)+16))
	if qX != d5 {
		goto X
	}
	if b5 == 0 {
		goto X
	}
	io = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	qY = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if io != qY {
		goto X
	}
	qZ = Fn27942(m, b5+16, z+16, io)
	a = m.M
	if qZ == 0 {
		d9 = b4
		goto aP
	}
X:
	ip = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	if ip == -1 {
		goto ea
	}
	d8 = ip + d6
	iq = *(*int32)(unsafe.Add(a, uint32(d8)+20))
	if iq != z {
		b4 = d8
		b5 = iq
		goto d9
	}
	d9 = d8
aP:
	a5 = d9
aQ:
	if a5 != 0 {
		goto eb
	}
	q4 = Fn11284(m, c, z, h)
	a = m.M
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
ec:
	aG = y + 1
w:
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if q6&64 != 0 {
		K = aG
		goto f
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(z)))
	ir = q7 - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = ir
	if ir != 0 {
		K = aG
		goto f
	}
	Fn9438(m, z)
	a = m.M
	q8 = m.ExcPending
	if q8 != 0 {
		goto a
	}
	K = aG
	goto f
cU:
	bs = 0
	goto aw
cW:
	bs = 0
	goto aw
cX:
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+8)))
	if qq != 12 {
		goto F
	}
	dY = *(*int32)(unsafe.Add(a, uint32(bs)))
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(dY)+8)))
	if qr != 0 {
		goto F
	}
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if qs == 10 {
		goto ed
	}
	a4 = Fn9460(m)
	a = m.M
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(a4))) = 111669149698
	xX = *(*int64)(unsafe.Add(a, uint32(h)))
	qw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(a4)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(a4)+16)) = qw
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = xX
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	hU = a4
ee:
	*(*int32)(unsafe.Add(a, uint32(dY)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(dY))) = hU
	goto c4
ed:
	hT = *(*int32)(unsafe.Add(a, uint32(h)))
	qt = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = qt + 1
	qu = *(*int32)(unsafe.Add(a, uint32(h)))
	hU = qu
	goto ee
cY:
	hX = 1
	hY = aS - hX
	b1 = 0
ef:
	hZ = B + b1
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(hZ+17))))
	qy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(h0)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(qy)>>(uint(h0)%32))&1 == 0 {
		K = y
		goto f
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(hZ+18))))
	qz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(h1)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(qz)>>(uint(h1)%32))&1 == 0 {
		K = y
		goto f
	}
	h2 = b1 + 2
	if hY&-2 != h2 {
		b1 = h2
		goto ef
	}
	if hY&hX == 0 {
		goto ax
	}
	h3 = b1 + 3
	goto cZ
c0:
	d0 = 0
	if aS == d0 {
		d4 = d0
		goto aR
	}
	d1 = hW
	d2 = dZ + 16
	h5 = aS
eg:
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	if h6 == h7 {
		goto eh
	}
	d4 = h6 - h7
aR:
	if d4 == 0 {
		goto F
	}
	goto c1
eh:
	d3 = 1
	h8 = h5 - d3
	if h8 != 0 {
		d1 = d1 + d3
		d2 = d2 + d3
		h5 = h8
		goto eg
	}
	d4 = d0
	goto aR
c2:
	h9 = *(*int32)(unsafe.Add(a, uint32(h)))
	qE = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = qE + 1
	goto c3
d2:
	ib = 1
	ic = b2 - ib
	b3 = 0
ei:
	id = b3 + z
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(id+17))))
	qN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ie)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(qN)>>(uint(ie)%32))&1 == 0 {
		aG = y
		goto w
	}
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(id+18))))
	qO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ig)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(qO)>>(uint(ig)%32))&1 == 0 {
		aG = y
		goto w
	}
	ih = b3 + 2
	if ic&-2 != ih {
		b3 = ih
		goto ei
	}
	if ic&ib == 0 {
		goto aO
	}
	ii = b3 + 3
	goto d3
d4:
	ik = *(*int32)(unsafe.Add(a, uint32(h)))
	qR = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = qR + 1
	goto d5
d6:
	qU = Fn11765(m, z)
	a = m.M
	qV = *(*int32)(unsafe.Add(a, uint32(z)+8))
	d5 = qV
	goto d7
d8:
	a5 = 0
	goto aQ
ea:
	a5 = 0
	goto aQ
eb:
	q0 = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+8)))
	if q0 == 12 {
		goto ej
	}
	b6 = a5
ek:
	Fn11796(m, b6)
	a = m.M
	q2 = m.ExcPending
	if q2 != 0 {
		goto a
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b6))) = q3
	goto ec
ej:
	q1 = *(*int32)(unsafe.Add(a, uint32(a5)))
	b6 = q1
	goto ek
cv:
	rb = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = rb + 1
	goto cw
cx:
	fs = 0
	vr = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if vr&4 != 0 {
		e = l1
		f = fs
		d = b
		goto b
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if l7 == 0 {
		e = l1
		f = fs
		d = b
		goto b
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	am = fs
	an = l8
el:
	vs = int32(*(*uint8)(unsafe.Add(a, uint32(an)+8)))
	if vs == 0 {
		ao = am
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if G == 0 {
		ao = am
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if aW == 0 {
		ao = am
		goto j
	}
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	vt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(l9)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(vt)>>(uint(l9)%32))&1 == 0 {
		ao = am
		goto j
	}
	ft = G + 16
	if aW == 1 {
		goto aS
	}
	if aW != 2 {
		goto em
	}
	mg = 1
en:
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(mg+ft))))
	vw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(mh)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(vw)>>(uint(mh)%32))&1 == 0 {
		ao = am
		goto j
	}
aS:
	vx = *(*int32)(unsafe.Add(a, _consts[3]))
	fu = *(*int32)(unsafe.Add(a, uint32(vx)+88))
	if fu != G {
		goto eo
	}
ep:
	mm = 0
	Fn11869(m, mm, 8534630, mm)
	a = m.M
	vz = m.ExcPending
	if vz != 0 {
		goto a
	}
	e = l1
	f = -1
	d = b
	goto b
cB:
	ff = 0
	uH = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if uH&4 != 0 {
		e = l1
		f = ff
		d = b
		goto b
	}
	ly = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if ly == 0 {
		e = l1
		f = ff
		d = b
		goto b
	}
	lz = *(*int32)(unsafe.Add(a, uint32(i)+16))
	af = lz
	ag = ff
eq:
	uI = int32(*(*uint8)(unsafe.Add(a, uint32(af)+8)))
	if uI == 0 {
		aN = ag
		goto r
	}
	aL = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if aL == 0 {
		aN = ag
		goto r
	}
	fg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	lA = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	uJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	lB = *(*int32)(unsafe.Add(a, uint32(fg+(lA|uJ)<<2)))
	if lB == -1 {
		goto er
	}
	fh = lB + fg
	lC = *(*int32)(unsafe.Add(a, uint32(fh)+20))
	if lC == aL {
		fj = fh
		goto aT
	}
	cJ = fh
	cK = lC
es:
	uK = *(*int32)(unsafe.Add(a, uint32(cJ)+16))
	if uK != lA {
		goto Y
	}
	if cK == 0 {
		goto Y
	}
	lD = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	uL = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	if lD != uL {
		goto Y
	}
	uM = Fn27942(m, cK+16, aL+16, lD)
	a = m.M
	if uM == 0 {
		fj = cJ
		goto aT
	}
Y:
	lE = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	if lE == -1 {
		goto et
	}
	fi = lE + fg
	lF = *(*int32)(unsafe.Add(a, uint32(fi)+20))
	if lF != aL {
		cJ = fi
		cK = lF
		goto es
	}
	fj = fi
aT:
	by = fj
aU:
	if by == 0 {
		aN = ag
		goto r
	}
	uN = int32(*(*uint8)(unsafe.Add(a, uint32(by)+8)))
	if uN != 12 {
		goto aV
	}
	fk = *(*int32)(unsafe.Add(a, uint32(by)))
	uO = int32(*(*uint8)(unsafe.Add(a, uint32(fk)+8)))
	if uO != 0 {
		goto aV
	}
	lG = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if lG&65280 == 0 {
		cL = af
		goto aW
	}
	if lG&255 == 10 {
		goto eu
	}
	fl = af
ev:
	lJ = *(*int32)(unsafe.Add(a, uint32(fl)))
	uQ = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = uQ + 1
	cL = fl
aW:
	x6 = *(*int64)(unsafe.Add(a, uint32(cL)))
	uR = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	*(*int32)(unsafe.Add(a, uint32(fk)+8)) = uR
	*(*int64)(unsafe.Add(a, uint32(fk))) = x6
	aN = ag + 1
r:
	l6 = af + 24
	if l6 != lz+ly*24 {
		af = l6
		ag = aN
		goto eq
	}
	e = l1
	f = aN
	d = b
	goto b
cy:
	eW = 0
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if tK&4 != 0 {
		e = l1
		f = eW
		d = b
		goto b
	}
	kM = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if kM == 0 {
		e = l1
		f = eW
		d = b
		goto b
	}
	kN = *(*int32)(unsafe.Add(a, uint32(i)+16))
	F = kN
	A = eW
ew:
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if tL == 0 {
		O = A
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if C == 0 {
		O = A
		goto g
	}
	tM = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if tM == 0 {
		O = A
		goto g
	}
	eX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kO = *(*int32)(unsafe.Add(a, uint32(C)+8))
	tN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	kP = *(*int32)(unsafe.Add(a, uint32(eX+(kO|tN)<<2)))
	if kP == -1 {
		goto ex
	}
	eY = kP + eX
	kQ = *(*int32)(unsafe.Add(a, uint32(eY)+20))
	if kQ == C {
		e0 = eY
		goto aX
	}
	cy = eY
	cz = kQ
ey:
	tO = *(*int32)(unsafe.Add(a, uint32(cy)+16))
	if tO != kO {
		goto Z
	}
	if cz == 0 {
		goto Z
	}
	kR = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	tP = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if kR != tP {
		goto Z
	}
	tQ = Fn27942(m, cz+16, C+16, kR)
	a = m.M
	if tQ == 0 {
		e0 = cy
		goto aX
	}
Z:
	kS = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	if kS == -1 {
		goto ez
	}
	eZ = kS + eX
	kT = *(*int32)(unsafe.Add(a, uint32(eZ)+20))
	if kT != C {
		cy = eZ
		cz = kT
		goto ey
	}
	e0 = eZ
aX:
	bx = e0
aY:
	if bx != 0 {
		goto eA
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if aV == 0 {
		O = A
		goto g
	}
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	tW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kY)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(tW)>>(uint(kY)%32))&1 == 0 {
		O = A
		goto g
	}
	kZ = C + 16
	if aV == 1 {
		goto aZ
	}
	if aV != 2 {
		goto eB
	}
	k6 = 1
eC:
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(k6+kZ))))
	tZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k7)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(tZ)>>(uint(k7)%32))&1 == 0 {
		O = A
		goto g
	}
aZ:
	t0 = *(*int32)(unsafe.Add(a, _consts[3]))
	e3 = *(*int32)(unsafe.Add(a, uint32(t0)+88))
	if C == e3 {
		goto G
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(e3)+12))
	if t1 == aV {
		goto eD
	}
eE:
	t2 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if t2 == 10 {
		goto eF
	}
	cC = F
eG:
	t4 = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+9)))
	if t4 != 0 {
		goto eH
	}
eI:
	t6 = Fn11284(m, c, C, cC)
	a = m.M
	t7 = m.ExcPending
	if t7 != 0 {
		goto a
	}
eJ:
	O = A + 1
g:
	lx = F + 24
	if lx != kN+kM*24 {
		F = lx
		A = O
		goto ew
	}
	e = l1
	f = O
	d = b
	goto b
cz:
	ki = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if ki == 0 {
		goto eK
	}
	kj = g + 16
	sZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	at = 0
	kk = Z
	kl = ki
	au = sZ
	cr = Z
eL:
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if s0&4 != 0 {
		goto eM
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(au)+20))
	s2 = *(*int32)(unsafe.Add(a, uint32(au)+16))
	km = s2
	bw = s1
	kn = cr
	ko = au + 24
eN:
	s3 = int32(*(*uint8)(unsafe.Add(a, uint32(au)+8)))
	if s3 == 0 {
		bc = at
		goto H
	}
	if bw != 0 {
		goto eO
	}
	ba = Fn11639(m, km)
	a = m.M
	s7 = m.ExcPending
	if s7 != 0 {
		goto a
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	s9 = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	eP = Fn11779(m, kj, s8, 9005075, 1, ba+16, s9)
	a = m.M
	ta = m.ExcPending
	if ta != 0 {
		goto a
	}
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+4)))
	if tb&64 != 0 {
		k = eP
		goto aa
	}
	tc = *(*int32)(unsafe.Add(a, uint32(ba)))
	kq = tc - 1
	*(*int32)(unsafe.Add(a, uint32(ba))) = kq
	if kq != 0 {
		k = eP
		goto aa
	}
	Fn9438(m, ba)
	a = m.M
	td = m.ExcPending
	if td != 0 {
		goto a
	}
	k = eP
aa:
	cs = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if cs == 0 {
		aJ = at
		goto x
	}
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	te = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kr)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(te)>>(uint(kr)%32))&1 == 0 {
		aJ = at
		goto x
	}
	if cs == 1 {
		goto a0
	}
	if cs != 2 {
		goto eP
	}
	ky = 1
eQ:
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(ky+(k+16)))))
	th = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kz)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(th)>>(uint(kz)%32))&1 == 0 {
		aJ = at
		goto x
	}
a0:
	ti = int32(*(*uint8)(unsafe.Add(a, uint32(au)+8)))
	if ti == 10 {
		goto eR
	}
	av = au
eS:
	kA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if kA == 0 {
		goto eT
	}
	eQ = kA
eU:
	eR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	tm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	kB = *(*int32)(unsafe.Add(a, uint32(eR+(tm|eQ)<<2)))
	if kB == -1 {
		goto eV
	}
	eS = kB + eR
	kC = *(*int32)(unsafe.Add(a, uint32(eS)+20))
	if kC == k {
		eU = eS
		goto a1
	}
	cu = eS
	cv = kC
eW:
	tn = *(*int32)(unsafe.Add(a, uint32(cu)+16))
	if tn != eQ {
		goto ab
	}
	if cv == 0 {
		goto ab
	}
	kD = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	to = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if kD != to {
		goto ab
	}
	tp = Fn27942(m, cv+16, k+16, kD)
	a = m.M
	if tp == 0 {
		eU = cu
		goto a1
	}
ab:
	kE = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	if kE == -1 {
		goto eX
	}
	eT = kE + eR
	kF = *(*int32)(unsafe.Add(a, uint32(eT)+20))
	if kF != k {
		cu = eT
		cv = kF
		goto eW
	}
	eU = eT
a1:
	bb = eU
a2:
	if bb != 0 {
		goto eY
	}
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(av)+9)))
	if ty != 0 {
		goto eZ
	}
e0:
	tA = Fn11284(m, c, k, av)
	a = m.M
	tB = m.ExcPending
	if tB != 0 {
		goto a
	}
e1:
	aJ = at + 1
x:
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if tH&64 != 0 {
		bc = aJ
		goto H
	}
	tI = *(*int32)(unsafe.Add(a, uint32(k)))
	kK = tI - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = kK
	if kK != 0 {
		bc = aJ
		goto H
	}
	Fn9438(m, k)
	a = m.M
	tJ = m.ExcPending
	if tJ != 0 {
		goto a
	}
	bc = aJ
H:
	kL = kl - 1
	if kL != 0 {
		at = bc
		kk = bw
		kl = kL
		au = ko
		cr = kn
		goto eL
	}
	e = l1
	f = bc
	d = b
	goto b
cA:
	jp = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if jp == 0 {
		goto e2
	}
	jq = g + 16
	rZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	jr = 0
	js = jr
	ap = jr
	jt = jp
	aq = rZ
	ch = Z
e3:
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if r0&4 != 0 {
		goto e4
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	r2 = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	ju = r2
	E = r1
	jv = ch
	jw = aq + 24
e5:
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+8)))
	if r3 == 0 {
		as = ap
		goto p
	}
	if E != 0 {
		goto e6
	}
	a8 = Fn11639(m, ju)
	a = m.M
	sk = m.ExcPending
	if sk != 0 {
		goto a
	}
	sl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	sm = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ae = Fn11779(m, jq, sl, 9005075, 1, a8+16, sm)
	a = m.M
	sn = m.ExcPending
	if sn != 0 {
		goto a
	}
	so = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+4)))
	if so&64 != 0 {
		goto a3
	}
	sp = *(*int32)(unsafe.Add(a, uint32(a8)))
	jV = sp - 1
	*(*int32)(unsafe.Add(a, uint32(a8))) = jV
	if jV != 0 {
		goto a3
	}
	Fn9438(m, a8)
	a = m.M
	sq = m.ExcPending
	if sq != 0 {
		goto a
	}
a3:
	cl = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if cl == 0 {
		goto I
	}
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	sr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jW)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(sr)>>(uint(jW)%32))&1 == 0 {
		goto I
	}
	if cl == 1 {
		j = ae
		goto n
	}
	if cl != 2 {
		goto e7
	}
	j3 = 1
e8:
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(j3+(ae+16)))))
	su = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j4)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(su)>>(uint(j4)%32))&1 != 0 {
		j = ae
		goto n
	}
I:
	sv = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	if sv&64 != 0 {
		as = ap
		goto p
	}
	sw = *(*int32)(unsafe.Add(a, uint32(ae)))
	j5 = sw - 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = j5
	if j5 == 0 {
		eN = ae
		eO = ap
		goto ac
	}
	as = ap
p:
	kh = jt - 1
	if kh != 0 {
		js = E
		ap = as
		jt = kh
		aq = jw
		ch = jv
		goto e3
	}
	e = l1
	f = as
	d = b
	goto b
cC:
	ea = 0
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if rd&4 != 0 {
		e = l1
		f = ea
		d = b
		goto b
	}
	iu = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if iu == 0 {
		e = l1
		f = ea
		d = b
		goto b
	}
	iv = *(*int32)(unsafe.Add(a, uint32(i)+16))
	U = ea
	aT = iv
e9:
	re = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+8)))
	if re == 0 {
		W = U
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	if V == 0 {
		W = U
		goto h
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iw = *(*int32)(unsafe.Add(a, uint32(V)+8))
	rf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ix = *(*int32)(unsafe.Add(a, uint32(eb+(iw|rf)<<2)))
	if ix == -1 {
		goto fa
	}
	ec = ix + eb
	iy = *(*int32)(unsafe.Add(a, uint32(ec)+20))
	if iy == V {
		ee = ec
		goto a4
	}
	b7 = ec
	b8 = iy
fb:
	rg = *(*int32)(unsafe.Add(a, uint32(b7)+16))
	if rg != iw {
		goto ad
	}
	if b8 == 0 {
		goto ad
	}
	iz = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	rh = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if iz != rh {
		goto ad
	}
	ri = Fn27942(m, b8+16, V+16, iz)
	a = m.M
	if ri == 0 {
		ee = b7
		goto a4
	}
ad:
	iA = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	if iA == -1 {
		goto fc
	}
	ed = iA + eb
	iB = *(*int32)(unsafe.Add(a, uint32(ed)+20))
	if iB != V {
		b7 = ed
		b8 = iB
		goto fb
	}
	ee = ed
a4:
	a6 = ee
a5:
	if a6 == 0 {
		W = U
		goto h
	}
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+8)))
	if iC == 12 {
		goto fd
	}
	iF = iC
	b9 = a6
fe:
	aH = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if aH == 0 {
		W = U
		goto h
	}
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	rj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(iG)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(rj)>>(uint(iG)%32))&1 == 0 {
		W = U
		goto h
	}
	ef = V + 16
	if aH == 1 {
		goto a6
	}
	if aH != 2 {
		goto ff
	}
	iN = 1
fg:
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(iN+ef))))
	rm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(iO)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(rm)>>(uint(iO)%32))&1 == 0 {
		W = U
		goto h
	}
fh:
	if aH != 7 {
		goto a6
	}
	rn = *(*int32)(unsafe.Add(a, uint32(ef)))
	ro = *(*int32)(unsafe.Add(a, uint32(V+19)))
	if rn^1112493127|(ro^1397506370) == 0 {
		W = U
		goto h
	}
a6:
	rp = *(*int32)(unsafe.Add(a, _consts[3]))
	eg = *(*int32)(unsafe.Add(a, uint32(rp)+88))
	if eg != V {
		goto fi
	}
fj:
	iT = 0
	Fn11869(m, iT, 8534630, iT)
	a = m.M
	rr = m.ExcPending
	if rr != 0 {
		goto a
	}
	e = l1
	f = -1
	d = b
	goto b
fk:
	e = l1
	f = -1
	d = b
	goto b
h:
	iW = aT + 24
	if iW != iv+iu*24 {
		U = W
		aT = iW
		goto e9
	}
	e = l1
	f = W
	d = b
	goto b
fa:
	a6 = 0
	goto a5
fc:
	a6 = 0
	goto a5
fd:
	iD = *(*int32)(unsafe.Add(a, uint32(a6)))
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(iD)+8)))
	if iE == 0 {
		W = U
		goto h
	}
	iF = iE
	b9 = iD
	goto fe
ff:
	iH = 1
	iI = aH - iH
	ca = 0
fl:
	iJ = ca + V
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(iJ+17))))
	rk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(iK)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(rk)>>(uint(iK)%32))&1 == 0 {
		W = U
		goto h
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(iJ+18))))
	rl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(iL)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(rl)>>(uint(iL)%32))&1 == 0 {
		W = U
		goto h
	}
	iM = ca + 2
	if iI&-2 != iM {
		ca = iM
		goto fl
	}
	if iI&iH == 0 {
		goto fh
	}
	iN = ca + 3
	goto fg
a7:
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+8)))
	if rs == 10 {
		goto fm
	}
	a7 = aT
fn:
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+9)))
	if ru != 0 {
		goto fo
	}
	iV = iF
fp:
	if iV&255 == 10 {
		goto fq
	}
	cb = b9
fr:
	Fn11797(m, cb)
	a = m.M
	ry = m.ExcPending
	if ry != 0 {
		goto a
	}
	x0 = *(*int64)(unsafe.Add(a, uint32(a7)))
	rz = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = rz
	*(*int64)(unsafe.Add(a, uint32(cb))) = x0
fs:
	rB = *(*int32)(unsafe.Add(a, _consts[4]))
	if rB != 0 {
		goto fk
	}
	W = U + 1
	goto h
fi:
	rq = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	if aH != rq {
		goto a7
	}
	eh = 0
	if aH == eh {
		el = eh
		goto a8
	}
	ei = ef
	ej = eg + 16
	iP = aH
ft:
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	if iQ == iR {
		goto fu
	}
	el = iQ - iR
a8:
	if el != 0 {
		goto a7
	}
	goto fj
fu:
	ek = 1
	iS = iP - ek
	if iS != 0 {
		ei = ei + ek
		ej = ej + ek
		iP = iS
		goto ft
	}
	el = eh
	goto a8
fm:
	rt = *(*int32)(unsafe.Add(a, uint32(aT)))
	a7 = rt + 8
	goto fn
fv:
	Fn9641(m, em, a7)
	a = m.M
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	goto fs
fo:
	iU = *(*int32)(unsafe.Add(a, uint32(a7)))
	rv = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = rv + 1
	rw = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+8)))
	iV = rw
	goto fp
fq:
	em = *(*int32)(unsafe.Add(a, uint32(b9)))
	rx = *(*int32)(unsafe.Add(a, uint32(em)+24))
	if rx != 0 {
		goto fv
	}
	cb = em + 8
	goto fr
cE:
	i1 = 1
	i2 = aU - i1
	cc = 0
fw:
	i3 = cc + X
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(i3+17))))
	rF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i4)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(rF)>>(uint(i4)%32))&1 == 0 {
		N = L
		goto e
	}
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(i3+18))))
	rG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i5)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(rG)>>(uint(i5)%32))&1 == 0 {
		N = L
		goto e
	}
	i6 = cc + 2
	if i2&-2 != i6 {
		cc = i6
		goto fw
	}
	if i2&i1 == 0 {
		goto as
	}
	i7 = cc + 3
	goto cF
cG:
	ep = 0
	if aU == ep {
		et = ep
		goto a9
	}
	eq = i0
	er = eo + 16
	i9 = aU
fx:
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	if ja == jb {
		goto fy
	}
	et = ja - jb
a9:
	if et == 0 {
		N = L
		goto e
	}
	goto cH
fy:
	es = 1
	jc = i9 - es
	if jc != 0 {
		eq = eq + es
		er = er + es
		i9 = jc
		goto fx
	}
	et = ep
	goto a9
cI:
	bv = 0
	goto au
cK:
	bv = 0
	goto au
cL:
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+8)))
	if rO != 12 {
		N = L
		goto e
	}
	ey = *(*int32)(unsafe.Add(a, uint32(bv)))
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(ey)+8)))
	if rP != 0 {
		N = L
		goto e
	}
	jj = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if jj&65280 == 0 {
		cf = ac
		goto ba
	}
	if jj&255 == 10 {
		goto fz
	}
	ez = ac
fA:
	jm = *(*int32)(unsafe.Add(a, uint32(ez)))
	rR = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = rR + 1
	cf = ez
ba:
	x1 = *(*int64)(unsafe.Add(a, uint32(cf)))
	rS = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	*(*int32)(unsafe.Add(a, uint32(ey)+8)) = rS
	*(*int64)(unsafe.Add(a, uint32(ey))) = x1
	goto cQ
fz:
	jk = *(*int32)(unsafe.Add(a, uint32(ac)))
	jl = jk + 8
	rQ = int32(*(*uint8)(unsafe.Add(a, uint32(jk)+17)))
	if rQ == 0 {
		cf = jl
		goto ba
	}
	ez = jl
	goto fA
cM:
	rU = *(*int32)(unsafe.Add(a, uint32(ac)))
	cg = rU + 8
	goto cN
cO:
	jn = *(*int32)(unsafe.Add(a, uint32(cg)))
	rW = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = rW + 1
	goto cP
e2:
	e = l1
	f = 0
	d = b
	goto b
e4:
	ju = ch
	E = js
	jv = ch + 1
	jw = aq + 16
	goto e5
ac:
	Fn9438(m, eN)
	a = m.M
	sY = m.ExcPending
	if sY != 0 {
		goto a
	}
	as = eO
	goto p
n:
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+8)))
	if sx == 10 {
		goto fB
	}
	ar = aq
fC:
	j6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if j6 == 0 {
		goto fD
	}
	eG = j6
fE:
	eH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	sB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j7 = *(*int32)(unsafe.Add(a, uint32(eH+(sB|eG)<<2)))
	if j7 == -1 {
		goto fF
	}
	eI = j7 + eH
	j8 = *(*int32)(unsafe.Add(a, uint32(eI)+20))
	if j8 == j {
		eK = eI
		goto bb
	}
	cn = eI
	co = j8
fG:
	sC = *(*int32)(unsafe.Add(a, uint32(cn)+16))
	if sC != eG {
		goto ae
	}
	if co == 0 {
		goto ae
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(co)+12))
	sD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if j9 != sD {
		goto ae
	}
	sE = Fn27942(m, co+16, j+16, j9)
	a = m.M
	if sE == 0 {
		eK = cn
		goto bb
	}
ae:
	ka = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	if ka == -1 {
		goto fH
	}
	eJ = ka + eH
	kb = *(*int32)(unsafe.Add(a, uint32(eJ)+20))
	if kb != j {
		cn = eJ
		co = kb
		goto fG
	}
	eK = eJ
bb:
	a9 = eK
bc:
	if a9 != 0 {
		goto fI
	}
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+9)))
	if sN != 0 {
		goto fJ
	}
fK:
	sP = Fn11284(m, c, j, ar)
	a = m.M
	sQ = m.ExcPending
	if sQ != 0 {
		goto a
	}
fL:
	eM = ap + 1
	sW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if sW&64 != 0 {
		as = eM
		goto p
	}
	sX = *(*int32)(unsafe.Add(a, uint32(j)))
	kg = sX - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = kg
	if kg != 0 {
		as = eM
		goto p
	}
	eN = j
	eO = eM
	goto ac
e6:
	aI = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if aI == 0 {
		goto s
	}
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	r4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jx)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(r4)>>(uint(jx)%32))&1 == 0 {
		goto s
	}
	jy = E + 16
	if aI == 1 {
		goto bd
	}
	if aI != 2 {
		goto fM
	}
	jF = 1
fN:
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(jF+jy))))
	r7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jG)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(r7)>>(uint(jG)%32))&1 == 0 {
		goto s
	}
bd:
	r8 = *(*int32)(unsafe.Add(a, _consts[3]))
	eA = *(*int32)(unsafe.Add(a, uint32(r8)+88))
	if E == eA {
		goto s
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	if aI != r9 {
		goto be
	}
	eB = 0
	if aI == eB {
		eF = eB
		goto bf
	}
	eC = jy
	eD = eA + 16
	jH = aI
fO:
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(eC))))
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	if jI == jJ {
		goto fP
	}
	eF = jI - jJ
bf:
	if eF != 0 {
		goto be
	}
s:
	sa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ad = Fn11779(m, jq, sa, 9005075, 1, E+16, aI)
	a = m.M
	sb = m.ExcPending
	if sb != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if cj == 0 {
		goto J
	}
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+16)))
	sc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jL)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(sc)>>(uint(jL)%32))&1 == 0 {
		goto J
	}
	if cj == 1 {
		j = ad
		goto n
	}
	if cj != 2 {
		goto fQ
	}
	jS = 1
fR:
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(jS+(ad+16)))))
	sf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jT)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(sf)>>(uint(jT)%32))&1 != 0 {
		j = ad
		goto n
	}
J:
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	if sg&64 != 0 {
		as = ap
		goto p
	}
	sh = *(*int32)(unsafe.Add(a, uint32(ad)))
	jU = sh - 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jU
	if jU == 0 {
		eN = ad
		eO = ap
		goto ac
	}
	as = ap
	goto p
be:
	si = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if si&64 != 0 {
		j = E
		goto n
	}
	sj = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = sj + 1
	j = E
	goto n
fM:
	jz = 1
	jA = aI - jz
	ci = 0
fS:
	jB = ci + E
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(jB+17))))
	r5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jC)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(r5)>>(uint(jC)%32))&1 == 0 {
		goto s
	}
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(jB+18))))
	r6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jD)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(r6)>>(uint(jD)%32))&1 == 0 {
		goto s
	}
	jE = ci + 2
	if jA&-2 != jE {
		ci = jE
		goto fS
	}
	if jA&jz == 0 {
		goto bd
	}
	jF = ci + 3
	goto fN
fP:
	eE = 1
	jK = jH - eE
	if jK != 0 {
		eC = eC + eE
		eD = eD + eE
		jH = jK
		goto fO
	}
	eF = eB
	goto bf
fQ:
	jM = 1
	jN = cj - jM
	ck = 0
fT:
	jO = ad + ck
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(jO+17))))
	sd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jP)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(sd)>>(uint(jP)%32))&1 == 0 {
		goto J
	}
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(jO+18))))
	se = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jQ)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(se)>>(uint(jQ)%32))&1 == 0 {
		goto J
	}
	jR = ck + 2
	if jN&-2 != jR {
		ck = jR
		goto fT
	}
	if jN&jM == 0 {
		j = ad
		goto n
	}
	jS = ck + 3
	goto fR
e7:
	jX = 1
	jY = cl - jX
	cm = 0
fU:
	jZ = ae + cm
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(jZ+17))))
	ss = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j0)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(ss)>>(uint(j0)%32))&1 == 0 {
		goto I
	}
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(jZ+18))))
	st = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j1)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(st)>>(uint(j1)%32))&1 == 0 {
		goto I
	}
	j2 = cm + 2
	if jY&-2 != j2 {
		cm = j2
		goto fU
	}
	if jY&jX == 0 {
		j = ae
		goto n
	}
	j3 = cm + 3
	goto e8
fB:
	sy = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = sy + 8
	goto fC
bg:
	sS = *(*int32)(unsafe.Add(a, _consts[4]))
	if sS == 0 {
		goto fL
	}
	sT = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if sT&64 != 0 {
		goto fV
	}
	ke = -1
	sU = *(*int32)(unsafe.Add(a, uint32(j)))
	kf = sU - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = kf
	if kf != 0 {
		e = l1
		f = ke
		d = b
		goto b
	}
	Fn9438(m, j)
	a = m.M
	sV = m.ExcPending
	if sV != 0 {
		goto a
	}
	e = l1
	f = ke
	d = b
	goto b
fW:
	Fn9641(m, eL, ar)
	a = m.M
	sR = m.ExcPending
	if sR != 0 {
		goto a
	}
	goto bg
fD:
	sz = Fn11765(m, j)
	a = m.M
	sA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	eG = sA
	goto fE
fF:
	a9 = 0
	goto bc
fH:
	a9 = 0
	goto bc
fI:
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+8)))
	if sF == 12 {
		goto fX
	}
	cp = a9
fY:
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+9)))
	if sH != 0 {
		goto fZ
	}
f0:
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+8)))
	if sJ == 10 {
		goto f1
	}
	cq = cp
f2:
	Fn11797(m, cq)
	a = m.M
	sL = m.ExcPending
	if sL != 0 {
		goto a
	}
	x2 = *(*int64)(unsafe.Add(a, uint32(ar)))
	sM = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	*(*int32)(unsafe.Add(a, uint32(cq)+8)) = sM
	*(*int64)(unsafe.Add(a, uint32(cq))) = x2
	goto bg
fX:
	sG = *(*int32)(unsafe.Add(a, uint32(a9)))
	cp = sG
	goto fY
fZ:
	kc = *(*int32)(unsafe.Add(a, uint32(ar)))
	sI = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = sI + 1
	goto f0
f1:
	eL = *(*int32)(unsafe.Add(a, uint32(cp)))
	sK = *(*int32)(unsafe.Add(a, uint32(eL)+24))
	if sK != 0 {
		goto fW
	}
	cq = eL + 8
	goto f2
fJ:
	kd = *(*int32)(unsafe.Add(a, uint32(ar)))
	sO = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = sO + 1
	goto fK
fV:
	e = l1
	f = -1
	d = b
	goto b
eK:
	e = l1
	f = 0
	d = b
	goto b
eM:
	km = cr
	bw = kk
	kn = cr + 1
	ko = au + 16
	goto eN
eO:
	kp = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	if kp == 0 {
		bc = at
		goto H
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	s5 = Fn11779(m, kj, s4, 9005075, 1, bw+16, kp)
	a = m.M
	s6 = m.ExcPending
	if s6 != 0 {
		goto a
	}
	k = s5
	goto aa
eP:
	ks = 1
	kt = cs - ks
	ct = 0
f3:
	ku = ct + k
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(ku+17))))
	tf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kv)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(tf)>>(uint(kv)%32))&1 == 0 {
		aJ = at
		goto x
	}
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(ku+18))))
	tg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kw)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(tg)>>(uint(kw)%32))&1 == 0 {
		aJ = at
		goto x
	}
	kx = ct + 2
	if kt&-2 != kx {
		ct = kx
		goto f3
	}
	if kt&ks == 0 {
		goto a0
	}
	ky = ct + 3
	goto eQ
eR:
	tj = *(*int32)(unsafe.Add(a, uint32(au)))
	av = tj + 8
	goto eS
bh:
	tD = *(*int32)(unsafe.Add(a, _consts[4]))
	if tD == 0 {
		goto e1
	}
	tE = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if tE&64 != 0 {
		goto f4
	}
	kI = -1
	tF = *(*int32)(unsafe.Add(a, uint32(k)))
	kJ = tF - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = kJ
	if kJ != 0 {
		e = l1
		f = kI
		d = b
		goto b
	}
	Fn9438(m, k)
	a = m.M
	tG = m.ExcPending
	if tG != 0 {
		goto a
	}
	e = l1
	f = kI
	d = b
	goto b
f5:
	Fn9641(m, eV, av)
	a = m.M
	tC = m.ExcPending
	if tC != 0 {
		goto a
	}
	goto bh
eT:
	tk = Fn11765(m, k)
	a = m.M
	tl = *(*int32)(unsafe.Add(a, uint32(k)+8))
	eQ = tl
	goto eU
eV:
	bb = 0
	goto a2
eX:
	bb = 0
	goto a2
eY:
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+8)))
	if tq == 12 {
		goto f6
	}
	cw = bb
f7:
	ts = int32(*(*uint8)(unsafe.Add(a, uint32(av)+9)))
	if ts != 0 {
		goto f8
	}
f9:
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+8)))
	if tu == 10 {
		goto ga
	}
	cx = cw
gb:
	Fn11797(m, cx)
	a = m.M
	tw = m.ExcPending
	if tw != 0 {
		goto a
	}
	x3 = *(*int64)(unsafe.Add(a, uint32(av)))
	tx = *(*int32)(unsafe.Add(a, uint32(av)+8))
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = tx
	*(*int64)(unsafe.Add(a, uint32(cx))) = x3
	goto bh
f6:
	tr = *(*int32)(unsafe.Add(a, uint32(bb)))
	cw = tr
	goto f7
f8:
	kG = *(*int32)(unsafe.Add(a, uint32(av)))
	tt = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = tt + 1
	goto f9
ga:
	eV = *(*int32)(unsafe.Add(a, uint32(cw)))
	tv = *(*int32)(unsafe.Add(a, uint32(eV)+24))
	if tv != 0 {
		goto f5
	}
	cx = eV + 8
	goto gb
eZ:
	kH = *(*int32)(unsafe.Add(a, uint32(av)))
	tz = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = tz + 1
	goto e0
f4:
	e = l1
	f = -1
	d = b
	goto b
G:
	t8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	t9 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	q = Fn11779(m, g+16, t8, 9005075, 1, C+16, t9)
	a = m.M
	ua = m.ExcPending
	if ua != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if cD == 0 {
		aK = A
		goto y
	}
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	ub = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ld)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(ub)>>(uint(ld)%32))&1 == 0 {
		aK = A
		goto y
	}
	if cD == 1 {
		goto bi
	}
	if cD != 2 {
		goto gc
	}
	lk = 1
gd:
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(lk+(q+16)))))
	ue = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ll)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(ue)>>(uint(ll)%32))&1 == 0 {
		aK = A
		goto y
	}
bi:
	uf = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if uf == 10 {
		goto ge
	}
	aw = F
gf:
	lm = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if lm == 0 {
		goto gg
	}
	e9 = lm
gh:
	fa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	uj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ln = *(*int32)(unsafe.Add(a, uint32(fa+(uj|e9)<<2)))
	if ln == -1 {
		goto gi
	}
	fb = ln + fa
	lo = *(*int32)(unsafe.Add(a, uint32(fb)+20))
	if lo == q {
		fd = fb
		goto bj
	}
	cF = fb
	cG = lo
gj:
	uk = *(*int32)(unsafe.Add(a, uint32(cF)+16))
	if uk != e9 {
		goto af
	}
	if cG == 0 {
		goto af
	}
	lp = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	ul = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if lp != ul {
		goto af
	}
	um = Fn27942(m, cG+16, q+16, lp)
	a = m.M
	if um == 0 {
		fd = cF
		goto bj
	}
af:
	lq = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	if lq == -1 {
		goto gk
	}
	fc = lq + fa
	lr = *(*int32)(unsafe.Add(a, uint32(fc)+20))
	if lr != q {
		cF = fc
		cG = lr
		goto gj
	}
	fd = fc
bj:
	bd = fd
bk:
	if bd != 0 {
		goto gl
	}
	uv = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+9)))
	if uv != 0 {
		goto gm
	}
gn:
	ux = Fn11284(m, c, q, aw)
	a = m.M
	uy = m.ExcPending
	if uy != 0 {
		goto a
	}
gp:
	aK = A + 1
y:
	uE = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if uE&64 != 0 {
		O = aK
		goto g
	}
	uF = *(*int32)(unsafe.Add(a, uint32(q)))
	lw = uF - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = lw
	if lw != 0 {
		O = aK
		goto g
	}
	Fn9438(m, q)
	a = m.M
	uG = m.ExcPending
	if uG != 0 {
		goto a
	}
	O = aK
	goto g
ex:
	bx = 0
	goto aY
ez:
	bx = 0
	goto aY
eA:
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+8)))
	if tR != 12 {
		goto G
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bx)))
	tS = int32(*(*uint8)(unsafe.Add(a, uint32(e1)+8)))
	if tS != 0 {
		goto G
	}
	kU = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if kU&65280 == 0 {
		cA = F
		goto bl
	}
	if kU&255 == 10 {
		goto gq
	}
	e2 = F
gr:
	kX = *(*int32)(unsafe.Add(a, uint32(e2)))
	tU = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = tU + 1
	cA = e2
bl:
	x4 = *(*int64)(unsafe.Add(a, uint32(cA)))
	tV = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	*(*int32)(unsafe.Add(a, uint32(e1)+8)) = tV
	*(*int64)(unsafe.Add(a, uint32(e1))) = x4
	goto eJ
gq:
	kV = *(*int32)(unsafe.Add(a, uint32(F)))
	kW = kV + 8
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(kV)+17)))
	if tT == 0 {
		cA = kW
		goto bl
	}
	e2 = kW
	goto gr
eB:
	k0 = 1
	k1 = aV - k0
	cB = 0
gs:
	k2 = C + cB
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(k2+17))))
	tX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k3)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(tX)>>(uint(k3)%32))&1 == 0 {
		O = A
		goto g
	}
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(k2+18))))
	tY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k4)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(tY)>>(uint(k4)%32))&1 == 0 {
		O = A
		goto g
	}
	k5 = cB + 2
	if k1&-2 != k5 {
		cB = k5
		goto gs
	}
	if k1&k0 == 0 {
		goto aZ
	}
	k6 = cB + 3
	goto eC
eD:
	e4 = 0
	if aV == e4 {
		e8 = e4
		goto bm
	}
	e5 = kZ
	e6 = e3 + 16
	k8 = aV
gt:
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(e5))))
	la = int32(*(*uint8)(unsafe.Add(a, uint32(e6))))
	if k9 == la {
		goto gu
	}
	e8 = k9 - la
bm:
	if e8 == 0 {
		goto G
	}
	goto eE
gu:
	e7 = 1
	lb = k8 - e7
	if lb != 0 {
		e5 = e5 + e7
		e6 = e6 + e7
		k8 = lb
		goto gt
	}
	e8 = e4
	goto bm
eF:
	t3 = *(*int32)(unsafe.Add(a, uint32(F)))
	cC = t3 + 8
	goto eG
eH:
	lc = *(*int32)(unsafe.Add(a, uint32(cC)))
	t5 = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = t5 + 1
	goto eI
gc:
	le = 1
	lf = cD - le
	cE = 0
gv:
	lg = cE + q
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(lg+17))))
	uc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lh)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(uc)>>(uint(lh)%32))&1 == 0 {
		aK = A
		goto y
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(lg+18))))
	ud = *(*int32)(unsafe.Add(a, uint32(int32(uint32(li)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(ud)>>(uint(li)%32))&1 == 0 {
		aK = A
		goto y
	}
	lj = cE + 2
	if lf&-2 != lj {
		cE = lj
		goto gv
	}
	if lf&le == 0 {
		goto bi
	}
	lk = cE + 3
	goto gd
ge:
	ug = *(*int32)(unsafe.Add(a, uint32(F)))
	aw = ug + 8
	goto gf
bn:
	uA = *(*int32)(unsafe.Add(a, _consts[4]))
	if uA == 0 {
		goto gp
	}
	uB = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if uB&64 != 0 {
		goto gw
	}
	lu = -1
	uC = *(*int32)(unsafe.Add(a, uint32(q)))
	lv = uC - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = lv
	if lv != 0 {
		e = l1
		f = lu
		d = b
		goto b
	}
	Fn9438(m, q)
	a = m.M
	uD = m.ExcPending
	if uD != 0 {
		goto a
	}
	e = l1
	f = lu
	d = b
	goto b
gx:
	Fn9641(m, fe, aw)
	a = m.M
	uz = m.ExcPending
	if uz != 0 {
		goto a
	}
	goto bn
gg:
	uh = Fn11765(m, q)
	a = m.M
	ui = *(*int32)(unsafe.Add(a, uint32(q)+8))
	e9 = ui
	goto gh
gi:
	bd = 0
	goto bk
gk:
	bd = 0
	goto bk
gl:
	un = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+8)))
	if un == 12 {
		goto gy
	}
	cH = bd
gz:
	up = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+9)))
	if up != 0 {
		goto gA
	}
gB:
	ur = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+8)))
	if ur == 10 {
		goto gC
	}
	cI = cH
gD:
	Fn11797(m, cI)
	a = m.M
	ut = m.ExcPending
	if ut != 0 {
		goto a
	}
	x5 = *(*int64)(unsafe.Add(a, uint32(aw)))
	uu = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	*(*int32)(unsafe.Add(a, uint32(cI)+8)) = uu
	*(*int64)(unsafe.Add(a, uint32(cI))) = x5
	goto bn
gy:
	uo = *(*int32)(unsafe.Add(a, uint32(bd)))
	cH = uo
	goto gz
gA:
	ls = *(*int32)(unsafe.Add(a, uint32(aw)))
	uq = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = uq + 1
	goto gB
gC:
	fe = *(*int32)(unsafe.Add(a, uint32(cH)))
	us = *(*int32)(unsafe.Add(a, uint32(fe)+24))
	if us != 0 {
		goto gx
	}
	cI = fe + 8
	goto gD
gm:
	lt = *(*int32)(unsafe.Add(a, uint32(aw)))
	uw = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = uw + 1
	goto gn
gw:
	e = l1
	f = -1
	d = b
	goto b
er:
	by = 0
	goto aU
et:
	by = 0
	goto aU
aV:
	uS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	uT = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	r = Fn11779(m, g+16, uS, 9005075, 1, aL+16, uT)
	a = m.M
	uU = m.ExcPending
	if uU != 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if cM == 0 {
		aM = ag
		goto z
	}
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	uV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lK)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(uV)>>(uint(lK)%32))&1 == 0 {
		aM = ag
		goto z
	}
	if cM == 1 {
		goto bo
	}
	if cM != 2 {
		goto gE
	}
	lR = 1
gF:
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(lR+(r+16)))))
	uY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lS)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(uY)>>(uint(lS)%32))&1 == 0 {
		aM = ag
		goto z
	}
bo:
	uZ = int32(*(*uint8)(unsafe.Add(a, uint32(af)+8)))
	if uZ == 10 {
		goto gG
	}
	ax = af
gH:
	lT = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if lT == 0 {
		goto gI
	}
	fm = lT
gJ:
	fn = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	lU = *(*int32)(unsafe.Add(a, uint32(fn+(u3|fm)<<2)))
	if lU == -1 {
		goto gK
	}
	fo = lU + fn
	lV = *(*int32)(unsafe.Add(a, uint32(fo)+20))
	if lV == r {
		fq = fo
		goto bp
	}
	cO = fo
	cP = lV
gL:
	u4 = *(*int32)(unsafe.Add(a, uint32(cO)+16))
	if u4 != fm {
		goto ag
	}
	if cP == 0 {
		goto ag
	}
	lW = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	u5 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if lW != u5 {
		goto ag
	}
	u6 = Fn27942(m, cP+16, r+16, lW)
	a = m.M
	if u6 == 0 {
		fq = cO
		goto bp
	}
ag:
	lX = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	if lX == -1 {
		goto gM
	}
	fp = lX + fn
	lY = *(*int32)(unsafe.Add(a, uint32(fp)+20))
	if lY != r {
		cO = fp
		cP = lY
		goto gL
	}
	fq = fp
bp:
	be = fq
bq:
	if be != 0 {
		goto gN
	}
	vf = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+9)))
	if vf != 0 {
		goto gO
	}
gP:
	vh = Fn11284(m, c, r, ax)
	a = m.M
	vi = m.ExcPending
	if vi != 0 {
		goto a
	}
gQ:
	aM = ag + 1
z:
	vo = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if vo&64 != 0 {
		aN = aM
		goto r
	}
	vp = *(*int32)(unsafe.Add(a, uint32(r)))
	l5 = vp - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = l5
	if l5 != 0 {
		aN = aM
		goto r
	}
	Fn9438(m, r)
	a = m.M
	vq = m.ExcPending
	if vq != 0 {
		goto a
	}
	aN = aM
	goto r
eu:
	lH = *(*int32)(unsafe.Add(a, uint32(af)))
	lI = lH + 8
	uP = int32(*(*uint8)(unsafe.Add(a, uint32(lH)+17)))
	if uP == 0 {
		cL = lI
		goto aW
	}
	fl = lI
	goto ev
gE:
	lL = 1
	lM = cM - lL
	cN = 0
gR:
	lN = cN + r
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(lN+17))))
	uW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lO)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(uW)>>(uint(lO)%32))&1 == 0 {
		aM = ag
		goto z
	}
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(lN+18))))
	uX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lP)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(uX)>>(uint(lP)%32))&1 == 0 {
		aM = ag
		goto z
	}
	lQ = cN + 2
	if lM&-2 != lQ {
		cN = lQ
		goto gR
	}
	if lM&lL == 0 {
		goto bo
	}
	lR = cN + 3
	goto gF
gG:
	u0 = *(*int32)(unsafe.Add(a, uint32(af)))
	ax = u0 + 8
	goto gH
br:
	vk = *(*int32)(unsafe.Add(a, _consts[4]))
	if vk == 0 {
		goto gQ
	}
	vl = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if vl&64 != 0 {
		goto gS
	}
	l3 = -1
	vm = *(*int32)(unsafe.Add(a, uint32(r)))
	l4 = vm - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = l4
	if l4 != 0 {
		e = l1
		f = l3
		d = b
		goto b
	}
	Fn9438(m, r)
	a = m.M
	vn = m.ExcPending
	if vn != 0 {
		goto a
	}
	e = l1
	f = l3
	d = b
	goto b
gT:
	Fn9641(m, fr, ax)
	a = m.M
	vj = m.ExcPending
	if vj != 0 {
		goto a
	}
	goto br
gI:
	u1 = Fn11765(m, r)
	a = m.M
	u2 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	fm = u2
	goto gJ
gK:
	be = 0
	goto bq
gM:
	be = 0
	goto bq
gN:
	u7 = int32(*(*uint8)(unsafe.Add(a, uint32(be)+8)))
	if u7 == 12 {
		goto gU
	}
	cQ = be
gV:
	u9 = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+9)))
	if u9 != 0 {
		goto gW
	}
gX:
	vb = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+8)))
	if vb == 10 {
		goto gY
	}
	cR = cQ
gZ:
	Fn11797(m, cR)
	a = m.M
	vd = m.ExcPending
	if vd != 0 {
		goto a
	}
	x7 = *(*int64)(unsafe.Add(a, uint32(ax)))
	ve = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	*(*int32)(unsafe.Add(a, uint32(cR)+8)) = ve
	*(*int64)(unsafe.Add(a, uint32(cR))) = x7
	goto br
gU:
	u8 = *(*int32)(unsafe.Add(a, uint32(be)))
	cQ = u8
	goto gV
gW:
	lZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	va = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = va + 1
	goto gX
gY:
	fr = *(*int32)(unsafe.Add(a, uint32(cQ)))
	vc = *(*int32)(unsafe.Add(a, uint32(fr)+24))
	if vc != 0 {
		goto gT
	}
	cR = fr + 8
	goto gZ
gO:
	l2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	vg = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = vg + 1
	goto gP
gS:
	e = l1
	f = -1
	d = b
	goto b
g0:
	e = l1
	f = ao
	d = b
	goto b
j:
	mv = an + 24
	if mv != l8+l7*24 {
		am = ao
		an = mv
		goto el
	}
	goto g0
em:
	ma = 1
	mb = aW - ma
	cS = 0
g1:
	mc = cS + G
	md = int32(*(*uint8)(unsafe.Add(a, uint32(mc+17))))
	vu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(md)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(vu)>>(uint(md)%32))&1 == 0 {
		ao = am
		goto j
	}
	me = int32(*(*uint8)(unsafe.Add(a, uint32(mc+18))))
	vv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(me)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(vv)>>(uint(me)%32))&1 == 0 {
		ao = am
		goto j
	}
	mf = cS + 2
	if mb&-2 != mf {
		cS = mf
		goto g1
	}
	if mb&ma == 0 {
		goto aS
	}
	mg = cS + 3
	goto en
bs:
	fA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mn = *(*int32)(unsafe.Add(a, uint32(G)+8))
	vA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	mo = *(*int32)(unsafe.Add(a, uint32(fA+(mn|vA)<<2)))
	if mo == -1 {
		goto g2
	}
	fB = mo + fA
	mp = *(*int32)(unsafe.Add(a, uint32(fB)+20))
	if mp == G {
		fD = fB
		goto bt
	}
	cT = fB
	cU = mp
g3:
	vB = *(*int32)(unsafe.Add(a, uint32(cT)+16))
	if vB != mn {
		goto ah
	}
	if cU == 0 {
		goto ah
	}
	mq = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	vC = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if mq != vC {
		goto ah
	}
	vD = Fn27942(m, cU+16, G+16, mq)
	a = m.M
	if vD == 0 {
		fD = cT
		goto bt
	}
ah:
	mr = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	if mr == -1 {
		goto g4
	}
	fC = mr + fA
	ms = *(*int32)(unsafe.Add(a, uint32(fC)+20))
	if ms != G {
		cT = fC
		cU = ms
		goto g3
	}
	fD = fC
bt:
	bf = fD
bu:
	if bf != 0 {
		goto g5
	}
	vR = int32(*(*uint8)(unsafe.Add(a, uint32(an)+8)))
	if vR == 10 {
		goto g6
	}
	cX = an
g7:
	vT = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+9)))
	if vT != 0 {
		goto g8
	}
g9:
	vV = Fn11284(m, c, G, cX)
	a = m.M
	vW = m.ExcPending
	if vW != 0 {
		goto a
	}
ha:
	ao = am + 1
	goto j
eo:
	vy = *(*int32)(unsafe.Add(a, uint32(fu)+12))
	if aW != vy {
		goto bs
	}
	fv = 0
	if aW == fv {
		fz = fv
		goto bv
	}
	fw = ft
	fx = fu + 16
	mi = aW
hb:
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(fw))))
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(fx))))
	if mj == mk {
		goto hc
	}
	fz = mj - mk
bv:
	if fz != 0 {
		goto bs
	}
	goto ep
hc:
	fy = 1
	ml = mi - fy
	if ml != 0 {
		fw = fw + fy
		fx = fx + fy
		mi = ml
		goto hb
	}
	fz = fv
	goto bv
bw:
	vY = *(*int32)(unsafe.Add(a, _consts[4]))
	if vY == 0 {
		goto ha
	}
	e = l1
	f = -1
	d = b
	goto b
hd:
	Fn9641(m, fE, bg)
	a = m.M
	vX = m.ExcPending
	if vX != 0 {
		goto a
	}
	goto bw
g2:
	bf = 0
	goto bu
g4:
	bf = 0
	goto bu
g5:
	vE = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+8)))
	if vE == 12 {
		goto he
	}
	cV = bf
hf:
	vG = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if vG == 7 {
		goto hg
	}
hh:
	vJ = int32(*(*uint8)(unsafe.Add(a, uint32(an)+8)))
	if vJ == 10 {
		goto hi
	}
	bg = an
hj:
	vL = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+9)))
	if vL != 0 {
		goto hk
	}
hl:
	vN = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+8)))
	if vN == 10 {
		goto hm
	}
	cW = cV
hn:
	Fn11797(m, cW)
	a = m.M
	vP = m.ExcPending
	if vP != 0 {
		goto a
	}
	x8 = *(*int64)(unsafe.Add(a, uint32(bg)))
	vQ = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	*(*int32)(unsafe.Add(a, uint32(cW)+8)) = vQ
	*(*int64)(unsafe.Add(a, uint32(cW))) = x8
	goto bw
he:
	vF = *(*int32)(unsafe.Add(a, uint32(bf)))
	cV = vF
	goto hf
hg:
	vH = *(*int32)(unsafe.Add(a, uint32(ft)))
	vI = *(*int32)(unsafe.Add(a, uint32(G+19)))
	if vH^1112493127|(vI^1397506370) == 0 {
		ao = am
		goto j
	}
	goto hh
hi:
	vK = *(*int32)(unsafe.Add(a, uint32(an)))
	bg = vK + 8
	goto hj
hk:
	mt = *(*int32)(unsafe.Add(a, uint32(bg)))
	vM = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = vM + 1
	goto hl
hm:
	fE = *(*int32)(unsafe.Add(a, uint32(cV)))
	vO = *(*int32)(unsafe.Add(a, uint32(fE)+24))
	if vO != 0 {
		goto hd
	}
	cW = fE + 8
	goto hn
g6:
	vS = *(*int32)(unsafe.Add(a, uint32(an)))
	cX = vS + 8
	goto g7
g8:
	mu = *(*int32)(unsafe.Add(a, uint32(cX)))
	vU = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = vU + 1
	goto g9
bX:
	mA = 1
	mB = aX - mA
	cY = 0
ho:
	mC = cY + Y
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(mC+17))))
	v3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(mD)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(v3)>>(uint(mD)%32))&1 == 0 {
		Q = P
		goto d
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(mC+18))))
	v4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(mE)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(v4)>>(uint(mE)%32))&1 == 0 {
		Q = P
		goto d
	}
	mF = cY + 2
	if mB&-2 != mF {
		cY = mF
		goto ho
	}
	if mB&mA == 0 {
		goto al
	}
	mG = cY + 3
	goto bY
bZ:
	fH = 0
	if aX == fH {
		fL = fH
		goto bx
	}
	fI = mz
	fJ = fG + 16
	mI = aX
hp:
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(fI))))
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(fJ))))
	if mJ == mK {
		goto hq
	}
	fL = mJ - mK
bx:
	if fL == 0 {
		Q = P
		goto d
	}
	goto b0
hq:
	fK = 1
	mL = mI - fK
	if mL != 0 {
		fI = fI + fK
		fJ = fJ + fK
		mI = mL
		goto hp
	}
	fL = fH
	goto bx
b1:
	bz = 0
	goto an
b3:
	bz = 0
	goto an
b4:
	wc = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+8)))
	if wc != 12 {
		Q = P
		goto d
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bz)))
	wd = int32(*(*uint8)(unsafe.Add(a, uint32(fQ)+8)))
	if wd != 0 {
		Q = P
		goto d
	}
	we = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if we == 10 {
		goto hr
	}
	bh = Fn9460(m)
	a = m.M
	wh = m.ExcPending
	if wh != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bh))) = 111669149698
	x9 = *(*int64)(unsafe.Add(a, uint32(w)))
	wi = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(bh)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = wi
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = x9
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(w))) = bh
	mT = bh
hs:
	*(*int32)(unsafe.Add(a, uint32(fQ)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(fQ))) = mT
	goto b7
hr:
	mS = *(*int32)(unsafe.Add(a, uint32(w)))
	wf = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = wf + 1
	wg = *(*int32)(unsafe.Add(a, uint32(w)))
	mT = wg
	goto hs
b5:
	mU = *(*int32)(unsafe.Add(a, uint32(w)))
	wk = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = wk + 1
	goto b6
co:
	l = l1
	n = 0
	o = b
	goto c
cq:
	m1 = c1
	I = mZ
	m2 = c1 + 1
	m3 = H + 16
	goto cr
Q:
	Fn9438(m, f3)
	a = m.M
	xf = m.ExcPending
	if xf != 0 {
		goto a
	}
	az = f4
	goto o
l:
	wX = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if wX == 10 {
		goto ht
	}
	bB = Fn9460(m)
	a = m.M
	wZ = m.ExcPending
	if wZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bB))) = 111669149698
	yb = *(*int64)(unsafe.Add(a, uint32(H)))
	w0 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(bB)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(bB)+16)) = w0
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = yb
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(H))) = bB
hu:
	nE = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if nE == 0 {
		goto hv
	}
	fX = nE
hw:
	fY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	nF = *(*int32)(unsafe.Add(a, uint32(fY+(w3|fX)<<2)))
	if nF == -1 {
		goto hx
	}
	fZ = nF + fY
	nG = *(*int32)(unsafe.Add(a, uint32(fZ)+20))
	if nG == t {
		f1 = fZ
		goto by
	}
	c7 = fZ
	c8 = nG
hy:
	w4 = *(*int32)(unsafe.Add(a, uint32(c7)+16))
	if w4 != fX {
		goto ai
	}
	if c8 == 0 {
		goto ai
	}
	nH = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	w5 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if nH != w5 {
		goto ai
	}
	w6 = Fn27942(m, c8+16, t+16, nH)
	a = m.M
	if w6 == 0 {
		f1 = c7
		goto by
	}
ai:
	nI = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	if nI == -1 {
		goto hz
	}
	f0 = nI + fY
	nJ = *(*int32)(unsafe.Add(a, uint32(f0)+20))
	if nJ != t {
		c7 = f0
		c8 = nJ
		goto hy
	}
	f1 = f0
by:
	bj = f1
bz:
	if bj != 0 {
		goto hA
	}
	xb = Fn11284(m, c, t, H)
	a = m.M
	xc = m.ExcPending
	if xc != 0 {
		goto a
	}
hB:
	f2 = ay + 1
	xd = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if xd&64 != 0 {
		az = f2
		goto o
	}
	xe = *(*int32)(unsafe.Add(a, uint32(t)))
	nK = xe - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = nK
	if nK != 0 {
		az = f2
		goto o
	}
	f3 = t
	f4 = f2
	goto Q
cs:
	aO = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if aO == 0 {
		goto t
	}
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	wu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(m4)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(wu)>>(uint(m4)%32))&1 == 0 {
		goto t
	}
	m5 = I + 16
	if aO == 1 {
		goto bA
	}
	if aO != 2 {
		goto hC
	}
	nc = 1
hD:
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(nc+m5))))
	wx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(nd)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(wx)>>(uint(nd)%32))&1 == 0 {
		goto t
	}
bA:
	wy = *(*int32)(unsafe.Add(a, _consts[3]))
	fR = *(*int32)(unsafe.Add(a, uint32(wy)+88))
	if I == fR {
		goto t
	}
	wz = *(*int32)(unsafe.Add(a, uint32(fR)+12))
	if aO != wz {
		goto bB
	}
	fS = 0
	if aO == fS {
		fW = fS
		goto bC
	}
	fT = m5
	fU = fR + 16
	ne = aO
hE:
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(fT))))
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(fU))))
	if nf == ng {
		goto hF
	}
	fW = nf - ng
bC:
	if fW != 0 {
		goto bB
	}
t:
	wA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ah = Fn11779(m, mX, wA, 9005075, 1, I+16, aO)
	a = m.M
	wB = m.ExcPending
	if wB != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if c3 == 0 {
		goto K
	}
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+16)))
	wC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ni)>>3)&28)+uint32(_consts[0])))
	if int32(uint32(wC)>>(uint(ni)%32))&1 == 0 {
		goto K
	}
	if c3 == 1 {
		t = ah
		goto l
	}
	if c3 != 2 {
		goto hG
	}
	np = 1
hH:
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(np+(ah+16)))))
	wF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(nq)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(wF)>>(uint(nq)%32))&1 != 0 {
		t = ah
		goto l
	}
K:
	wG = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	if wG&64 != 0 {
		az = ay
		goto o
	}
	wH = *(*int32)(unsafe.Add(a, uint32(ah)))
	nr = wH - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = nr
	if nr == 0 {
		f3 = ah
		f4 = ay
		goto Q
	}
	az = ay
	goto o
bB:
	wI = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if wI&64 != 0 {
		t = I
		goto l
	}
	wJ = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = wJ + 1
	t = I
	goto l
hC:
	m6 = 1
	m7 = aO - m6
	c2 = 0
hI:
	m8 = c2 + I
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(m8+17))))
	wv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(m9)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(wv)>>(uint(m9)%32))&1 == 0 {
		goto t
	}
	na = int32(*(*uint8)(unsafe.Add(a, uint32(m8+18))))
	ww = *(*int32)(unsafe.Add(a, uint32(int32(uint32(na)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(ww)>>(uint(na)%32))&1 == 0 {
		goto t
	}
	nb = c2 + 2
	if m7&-2 != nb {
		c2 = nb
		goto hI
	}
	if m7&m6 == 0 {
		goto bA
	}
	nc = c2 + 3
	goto hD
hF:
	fV = 1
	nh = ne - fV
	if nh != 0 {
		fT = fT + fV
		fU = fU + fV
		ne = nh
		goto hE
	}
	fW = fS
	goto bC
hG:
	nj = 1
	nk = c3 - nj
	c4 = 0
hJ:
	nl = ah + c4
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(nl+17))))
	wD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(nm)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(wD)>>(uint(nm)%32))&1 == 0 {
		goto K
	}
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(nl+18))))
	wE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(nn)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(wE)>>(uint(nn)%32))&1 == 0 {
		goto K
	}
	no = c4 + 2
	if nk&-2 != no {
		c4 = no
		goto hJ
	}
	if nk&nj == 0 {
		t = ah
		goto l
	}
	np = c4 + 3
	goto hH
ct:
	nu = 1
	nv = c5 - nu
	c6 = 0
hK:
	nw = ai + c6
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(nw+17))))
	wS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(nx)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(wS)>>(uint(nx)%32))&1 == 0 {
		goto E
	}
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(nw+18))))
	wT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ny)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(wT)>>(uint(ny)%32))&1 == 0 {
		goto E
	}
	nz = c6 + 2
	if nv&-2 != nz {
		c6 = nz
		goto hK
	}
	if nv&nu == 0 {
		t = ai
		goto l
	}
	nA = c6 + 3
	goto cu
ht:
	nD = *(*int32)(unsafe.Add(a, uint32(H)))
	wY = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nD))) = wY + 1
	goto hu
hv:
	w1 = Fn11765(m, t)
	a = m.M
	w2 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	fX = w2
	goto hw
hx:
	bj = 0
	goto bz
hz:
	bj = 0
	goto bz
hA:
	w7 = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+8)))
	if w7 == 12 {
		goto hL
	}
	c9 = bj
hM:
	Fn11796(m, c9)
	a = m.M
	w9 = m.ExcPending
	if w9 != 0 {
		goto a
	}
	xa = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(c9)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c9))) = xa
	goto hB
hL:
	w8 = *(*int32)(unsafe.Add(a, uint32(bj)))
	c9 = w8
	goto hM
b8:
	l = l1
	n = 0
	o = b
	goto c
ca:
	nQ = da
	bC = nO
	nR = da + 1
	nS = J + 16
	goto cb
cc:
	nT = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	if nT == 0 {
		bm = aA
		goto D
	}
	xl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	xm = Fn11779(m, nN, xl, 9005075, 1, bC+16, nT)
	a = m.M
	xn = m.ExcPending
	if xn != 0 {
		goto a
	}
	u = xm
	goto O
cd:
	nW = 1
	nX = db - nW
	dc = 0
hN:
	nY = dc + u
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(nY+17))))
	xw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(nZ)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(xw)>>(uint(nZ)%32))&1 == 0 {
		aP = aA
		goto u
	}
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(nY+18))))
	xx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(n0)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(xx)>>(uint(n0)%32))&1 == 0 {
		aP = aA
		goto u
	}
	n1 = dc + 2
	if nX&-2 != n1 {
		dc = n1
		goto hN
	}
	if nX&nW == 0 {
		goto ao
	}
	n2 = dc + 3
	goto ce
cf:
	n4 = *(*int32)(unsafe.Add(a, uint32(J)))
	xA = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = xA + 1
	goto cg
ch:
	xD = Fn11765(m, u)
	a = m.M
	xE = *(*int32)(unsafe.Add(a, uint32(u)+8))
	f6 = xE
	goto ci
cj:
	bl = 0
	goto aq
cl:
	bl = 0
	goto aq
cm:
	xJ = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+8)))
	if xJ == 12 {
		goto hO
	}
	df = bl
hP:
	Fn11796(m, df)
	a = m.M
	xL = m.ExcPending
	if xL != 0 {
		goto a
	}
	xM = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(df)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(df))) = xM
	goto cn
hO:
	xK = *(*int32)(unsafe.Add(a, uint32(bl)))
	df = xK
	goto hP
}
func Fn8031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, lO, b, lP, lQ, lR, z, lS, bE, en, bF, lT, bG, lU, lV, eo int32
	var lW, ep, eq, er, lX, lY, lZ, bH, es, bI, l5, bJ, l6, l7, et, l8 int32
	var eu, ao, ev, l9, ew, ex, ey, bK, ap, ez, eA, ma, bL, mb, mc, eB int32
	var aq, bM, eC, eD, md, bN, bO, ar, me, mf, mg, eE, mh, eF, eG, eH int32
	var as, mi, mj, mk, ml, eI, mm, mn, bP, eJ, bQ, mo, bR, mp, mq, eK int32
	var mr, eL, at, eM, ms, eN, eO, eP, bS, au, eQ, eR, mt, bT, mu, mv int32
	var eS, av, bU, eT, eU, mw, bV, bW, aw, mx, my, mz, eV, mA, eW, eX int32
	var eY, ax, mB, mC, mD, mE, eZ, mF, mG, e, e0, mH, bX, e1, bY, mI int32
	var bZ, mJ, mK, e2, mL, e3, e4, e5, mM, b0, e6, b1, mN, b2, mO, mP int32
	var e7, mQ, e8, e9, fa, mR, b3, fb, b4, mS, b5, mT, mU, fc, mV, fd int32
	var fe, ff, mW, mX, fg, b6, fh, ay, b7, fi, fj, mY, b8, mZ, m0, az int32
	var fk, b9, fl, fm, m1, ca, aA, fn, cb, fo, cc, m2, cd, m3, m4, fp int32
	var m5, ce, fq, fr, fs, m6, ft, m7, m8, m9, na, aB, fu, cf, fv, cg int32
	var nb, ch, nc, nd, fw, ne, ci, fx, fy, fz, nf, fA, ng, fB, fC, A int32
	var fD, aC, cj, fE, fF, nh, ck, ni, nj, aD, fG, cl, fH, fI, nk, cm int32
	var aE, fJ, cn, fK, co, nl, cp, nm, nn, fL, no, cq, fM, fN, fO, np int32
	var fP, fQ, nq, fR, nr, ns, B, nt, nu, nv, s, nw, cr, aF, nx, ny int32
	var aG, fS, cs, nz, Q, nA, nB, h, ct, fT, cu, nC, cv, nD, nE, fU int32
	var nF, fV, fW, aH, nG, fX, nH, fY, aI, fZ, f0, f1, cw, f2, f3, nI int32
	var aJ, R, nJ, nK, nL, f4, nM, f5, f6, f7, S, nN, nO, nP, f8, nQ int32
	var f9, ga, nR, gb, cx, T, nS, nT, nU, gc, nV, gd, ge, gf, gg, U int32
	var nW, nX, nY, gh, nZ, gi, gj, n0, gk, n1, n2, gl, aK, cy, gm, gn int32
	var n3, aL, gp, V, n4, n5, n6, gq, n7, gr, gs, gt, W, n8, n9, oa int32
	var gu, ob, gv, gw, oc, gx, gy, cz, aM, od, oe, of, gz, og, gA, gB int32
	var gC, gD, aN, aO, oh, oi, oj, ok, gE, ol, om, on, oo, gF, aP, op int32
	var oq, aQ, gG, cA, or, X, os, ot, i, cB, gH, cC, ou, cD, ov, ow int32
	var gI, ox, gJ, gK, aR, oy, gL, oz, oA, oB, gM, aS, gN, gO, gP, cE int32
	var gQ, gR, oC, aT, Y, oD, oE, oF, gS, oG, gT, gU, gV, Z, oH, oI int32
	var oJ, gW, oK, gX, gY, oL, gZ, cF, aU, oM, oN, oO, g0, oP, g1, g2 int32
	var g3, g4, J, oQ, oR, oS, oT, g5, oU, g6, g7, cG, aa, oV, oW, oX int32
	var g8, oY, g9, ha, hb, hc, cH, oZ, o0, o1, hd, o2, he, hf, o3, o4 int32
	var cI, o5, o6, hg, hh, hi, o7, p, hj, o8, hk, o9, pa, aV, hl, pb int32
	var aW, hm, cJ, pc, ab, pd, pe, K, C, pf, pg, ac, ph, pi, q, cK int32
	var hn, cL, pj, cM, pk, pl, ho, pm, hp, hq, aX, pn, hr, po, pp, pq int32
	var hs, aY, ht, hu, hv, cN, hw, hx, pr, aZ, ad, ps, pt, pu, hy, pv int32
	var hz, hA, hB, ae, pw, px, py, hC, pz, hD, hE, pA, hF, cO, a0, pB int32
	var pC, pD, hG, pE, hH, hI, hJ, hK, L, pF, pG, pH, pI, hL, pJ, hM int32
	var hN, cP, af, pK, pL, pM, hO, pN, hP, hQ, hR, hS, cQ, pO, pP, pQ int32
	var hT, pR, hU, hV, pS, pT, pU, pV, hW, pW, pX, cR, pY, hX, ag, pZ int32
	var hY, a1, p0, p1, hZ, h0, h1, p2, a2, p3, p4, p5, p6, p7, p8, p9 int32
	var qa, qb, qc, qd, h2, h3, qe, cS, h4, cT, qf, cU, qg, qh, h5, qi int32
	var h6, h7, h8, qj, qk, ql, qm, qn, qo, qp, h9, a3, cV, ia, ib, qq int32
	var a4, ic, cW, cX, id, cY, qr, cZ, qs, qt, ie, qu, ig, a5, ih, ii int32
	var c0, qv, qw, qx, ij, qy, ik, il, qz, im, c1, in, io, a6, qA, a7 int32
	var r, ip, iq, qB, qC, qD, a8, ir, ah, is, qE, it, a9, c2, iu, iv int32
	var qF, c3, qG, qH, ba, iw, c4, ix, iy, qI, c5, bb, iz, c6, iA, c7 int32
	var qJ, c8, qK, qL, iB, qM, c9, iC, iD, iE, qN, iF, qO, D, iG, bc int32
	var da, iH, iI, qP, db, qQ, qR, bd, iJ, dc, iK, iL, qS, dd, be, iM int32
	var de, iN, df, qT, dg, qU, qV, iO, qW, dh, iP, iQ, iR, qX, iS, iT int32
	var qY, iU, qZ, q0, iV, q1, iW, iX, q2, q3, q4, iY, iZ, di, q5, dj int32
	var q6, dk, q7, q8, q9, i0, dl, ra, rb, rc, i1, i2, rd, i3, re, rf int32
	var i4, rg, rh, ri, bf, i5, dm, bg, i6, i7, rj, dn, rk, rl, i8, bh int32
	var do, i9, ja, rm, dp, bi, jb, bj, jc, dq, bk, jd, je, rn, dr, ro int32
	var rp, jf, bl, ds, jg, jh, rq, dt, bm, ji, du, jj, dv, rr, dw, rs int32
	var rt, jk, ru, jl, dx, jm, jn, rv, jo, jp, rw, jq, rx, ry, jr, dy int32
	var js, rz, jt, ju, rA, jv, jw, rB, rC, rD, bn, jx, rE, rF, rG, jy int32
	var rH, jz, rI, jA, jB, bo, rJ, rK, jC, dz, ai, dA, jD, dB, rL, dC int32
	var rM, rN, jE, rO, jF, jG, jH, rP, rQ, jI, rR, rS, jJ, rT, aj, dD int32
	var jK, rU, jL, dE, jM, bp, bq, rV, jN, rW, rX, jO, dF, jP, dG, br int32
	var k, rY, jQ, rZ, N, r0, t, r1, r2, r3, r4, r5, r6, jR, r7, r8 int32
	var r9, sa, sb, sc, sd, l, se, dH, jS, dI, sf, dJ, sg, sh, jT, si int32
	var jU, jV, jW, sj, sk, sl, jX, sm, sn, so, u, E, x, sp, bs, v int32
	var sq, sr, ss, jY, st, F, jZ, su, j0, sv, sw, dK, ak, j1, j2, sx int32
	var bt, j3, sy, sz, sA, g, sB, sC, sD, sE, sF, j4, sG, dL, sH, sI int32
	var j5, sJ, d, G, j6, j7, sK, j8, sL, sM, n, sN, sO, sP, sQ, sR int32
	var j9, sS, ka, sT, kb, sU, sV, kc, sW, kd, sX, ke, sY, sZ, s0, s1 int32
	var kf, kg, kh, s2, s3, o, s4, s5, s6, s7, s8, ki, s9, kj, ta, kk int32
	var tb, kl, tc, km, td, te, tf, tg, kn, ko, th, ti, tj, kp, kq, tk int32
	var kr, dM, tl, O, tm, tn, ks, to, tp, tq, tr, ts, tt, tu, tv, tw int32
	var kt, tx, al, ty, ku, tz, tA, tB, kv, tC, y, tD, kw, tE, tF, tG int32
	var am, H, kx, ky, bu, kz, kA, tH, tI, kB, kC, kD, tJ, tK, kE, kF int32
	var dN, dO, kG, kH, kI, tL, tM, kJ, kK, bv, kL, bw, dP, kM, kN, tN int32
	var bx, kO, dQ, dR, kP, dS, tO, dT, tP, tQ, kQ, tR, kR, by, kS, kT int32
	var dU, tS, tT, tU, kU, tV, kV, kW, tW, kX, kY, kZ, dV, k0, dW, tX int32
	var dX, tY, an, tZ, k1, I, t0, P, k2, k3, bz, dY, k4, k5, t1, dZ int32
	var t2, t3, bA, k6, d0, k7, k8, t4, d1, bB, k9, d2, la, d3, t5, d4 int32
	var t6, t7, lb, t8, d5, lc, ld, le, t9, lf, lg, ua, lh, ub, uc, li int32
	var ud, lj, lk, ll, ue, uf, bC, lm, ln, d6, ug, d7, uh, d8, ui, uj int32
	var uk, lo, d9, ul, um, ea, lp, eb, un, ec, uo, up, lq, uq, lr, ls int32
	var lt, ur, j, us, lu, ed, ut, lv, uu, uv, lw, bD, uw, ux, uy, uz int32
	var lx, uA, ee, ly, ef, uB, eg, uC, uD, lz, uE, lA, lB, lC, uF, uG int32
	var lD, f, uH, eh, uI, uJ, lE, ei, uK, lF, uL, uM, lG, ej, uN, lH int32
	var uO, lI, uP, uQ, ek, lJ, el, uR, em, uS, uT, lK, uU, lL, lM, lN int32
	var uV, c int32
	var uW float64
	var uX, uY, uZ int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lU, l6, mf, mj, mp, my, mC, mJ, mO, mT, m3, m9, nc, nm, nD, nK
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nO, nT, nX, n5, n9, oe, oi, ov, oE, oI, oN, oR, oW, o0, o9, pk
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pt, px, pC, pG, pL, pP, p0, p4, qg, qm, qs, qw, qK, qU, q7, rs
	_, _, _, _, _, _, _, _, _, _, _, _ = rM, r1, r5, sg, tp, tP, tT, t6, ui, uo, uC, uS
	w = 0
	lO = m.G0
	b = lO - 1168
	m.G0 = b
	lP = *(*int32)(unsafe.Add(a, _consts[4]))
	if lP != 0 {
		c = b
		goto b
	}
	lQ = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(b) <= uint32(lQ) {
		goto O
	}
	if l2 == 0 {
		goto t
	}
	z = Fn8032(m, l2, l1, l3)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	switch z + 1 {
	case 0:
		goto P
	case 1:
		goto t
	default:
	}
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch lZ - 8 {
	case 0:
		goto Q
	default:
	case 2:
		goto R
	}
t:
	e = l1
S:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if e0 == 10 {
		goto T
	}
	switch e0 - 1 {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto X
	case 4:
		goto Y
	case 5:
		goto Z
	case 6:
		goto aa
	case 7:
		goto ab
	default:
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ek == 0 {
		goto ac
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(ek)+12))
	el = lJ + 4
	uR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(el) < uint32(uR) {
		lL = ek
		lM = lJ
		lN = el
		goto ad
	}
	em = el
ae:
	uS = Fn11736(m, l0, em, 0)
	a = m.M
	uT = m.ExcPending
	if uT != 0 {
		goto a
	}
	lK = *(*int32)(unsafe.Add(a, uint32(l0)))
	uU = *(*int32)(unsafe.Add(a, uint32(lK)+12))
	lL = lK
	lM = uU
	lN = em
ad:
	*(*int32)(unsafe.Add(a, uint32(lL+lM)+16)) = 993016425
	uV = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(uV)+12)) = lN
	c = b
b:
	m.G0 = c + 1168
	return
O:
	Fn10088(m)
	a = m.M
	lR = m.ExcPending
	if lR == 0 {
		c = b
		goto b
	}
a:
	return
P:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bE == 0 {
		goto af
	}
	en = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	bF = en + 2
	lT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bF) < uint32(lT) {
		ep = bE
		eq = en
		er = bF
		goto ag
	}
	bG = bF
ah:
	lU = Fn11736(m, l0, bG, 0)
	a = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l0)))
	lW = *(*int32)(unsafe.Add(a, uint32(eo)+12))
	ep = eo
	eq = lW
	er = bG
ag:
	lX = 15182
	*(*uint16)(unsafe.Add(a, uint32(ep+eq)+16)) = uint16(lX)
	lY = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(lY)+12)) = er
	c = b
	goto b
af:
	bG = 2
	goto ah
Q:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bP == 0 {
		goto ai
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	bQ = eJ + 2
	mo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bQ) < uint32(mo) {
		eL = bP
		at = bQ
		eM = eJ
		goto aj
	}
	bR = bQ
ak:
	mp = Fn11736(m, l0, bR, 0)
	a = m.M
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l0)))
	mr = *(*int32)(unsafe.Add(a, uint32(eK)+12))
	eL = eK
	at = bR
	eM = mr
aj:
	ms = 14962
	*(*uint16)(unsafe.Add(a, uint32(eL+eM)+16)) = uint16(ms)
	eN = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eN)+12)) = at
	eO = b + 111
	if z < 0 {
		goto al
	}
	mv = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+111)) = uint8(mv)
	eS = eO
	av = z
am:
	bU = eS - 1
	eT = 10
	eU = base.I32_div_u_s(av, eT)
	mw = av - eU*eT | 48
	*(*uint8)(unsafe.Add(a, uint32(bU))) = uint8(mw)
	if 9 < uint32(av) {
		eS = bU
		av = eU
		goto am
	}
	bV = bU
an:
	bW = eO - bV
	aw = bW + at
	mx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(mx) <= uint32(aw) {
		goto ao
	}
	eW = at
	eX = eN
ap:
	if bW != 0 {
		goto aq
	}
ar:
	eY = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eY)+12)) = aw
	ax = aw + 1
	mB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(mB) <= uint32(ax) {
		goto as
	}
	eZ = eY
at:
	mF = 59
	*(*uint8)(unsafe.Add(a, uint32(ax+eZ+15))) = uint8(mF)
	mG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(mG)+12)) = ax
	c = b
	goto b
R:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bH == 0 {
		goto au
	}
	es = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	bI = es + 2
	l5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bI) < uint32(l5) {
		eu = bH
		ao = bI
		ev = es
		goto av
	}
	bJ = bI
aw:
	l6 = Fn11736(m, l0, bJ, 0)
	a = m.M
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(l0)))
	l8 = *(*int32)(unsafe.Add(a, uint32(et)+12))
	eu = et
	ao = bJ
	ev = l8
av:
	l9 = 14930
	*(*uint16)(unsafe.Add(a, uint32(eu+ev)+16)) = uint16(l9)
	ew = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ew)+12)) = ao
	ex = b + 111
	if z < 0 {
		goto ax
	}
	mc = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+111)) = uint8(mc)
	eB = ex
	aq = z
ay:
	bM = eB - 1
	eC = 10
	eD = base.I32_div_u_s(aq, eC)
	md = aq - eD*eC | 48
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(md)
	if 9 < uint32(aq) {
		eB = bM
		aq = eD
		goto ay
	}
	bN = bM
az:
	bO = ex - bN
	ar = bO + ao
	me = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(me) <= uint32(ar) {
		goto aA
	}
	eF = ao
	eG = ew
aB:
	if bO != 0 {
		goto aC
	}
aD:
	eH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eH)+12)) = ar
	as = ar + 1
	mi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(mi) <= uint32(as) {
		goto aE
	}
	eI = eH
aF:
	mm = 59
	*(*uint8)(unsafe.Add(a, uint32(as+eI+15))) = uint8(mm)
	mn = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(mn)+12)) = as
	c = b
	goto b
au:
	bJ = 2
	goto aw
ax:
	ey = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+111)) = uint8(ey)
	bK = b + 110
	ap = ey - z
aG:
	ez = 10
	eA = base.I32_div_u_s(ap, ez)
	ma = ap - eA*ez | 48
	*(*uint8)(unsafe.Add(a, uint32(bK))) = uint8(ma)
	bL = bK - 1
	if 9 < uint32(ap) {
		bK = bL
		ap = eA
		goto aG
	}
	mb = 45
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(mb)
	bN = bL
	goto az
aA:
	mf = Fn11736(m, l0, ar, 0)
	a = m.M
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(l0)))
	mh = *(*int32)(unsafe.Add(a, uint32(eE)+12))
	eF = mh
	eG = eE
	goto aB
aC:
	base.MemoryCopy(m, eF+eG+16, bN, bO)
	goto aD
aE:
	mj = Fn11736(m, l0, as, 0)
	a = m.M
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	ml = *(*int32)(unsafe.Add(a, uint32(l0)))
	eI = ml
	goto aF
ai:
	bR = 2
	goto ak
al:
	eP = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+111)) = uint8(eP)
	bS = b + 110
	au = eP - z
aH:
	eQ = 10
	eR = base.I32_div_u_s(au, eQ)
	mt = au - eR*eQ | 48
	*(*uint8)(unsafe.Add(a, uint32(bS))) = uint8(mt)
	bT = bS - 1
	if 9 < uint32(au) {
		bS = bT
		au = eR
		goto aH
	}
	mu = 45
	*(*uint8)(unsafe.Add(a, uint32(bT))) = uint8(mu)
	bV = bT
	goto an
ao:
	my = Fn11736(m, l0, aw, 0)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l0)))
	mA = *(*int32)(unsafe.Add(a, uint32(eV)+12))
	eW = mA
	eX = eV
	goto ap
aq:
	base.MemoryCopy(m, eW+eX+16, bV, bW)
	goto ar
as:
	mC = Fn11736(m, l0, ax, 0)
	a = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	mE = *(*int32)(unsafe.Add(a, uint32(l0)))
	eZ = mE
	goto at
T:
	mH = *(*int32)(unsafe.Add(a, uint32(e)))
	e = mH + 8
	goto S
aa:
	ee = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ee == 0 {
		goto aI
	}
	ly = *(*int32)(unsafe.Add(a, uint32(ee)+12))
	ef = ly + 2
	uB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ef) < uint32(uB) {
		lA = ee
		lB = ly
		lC = ef
		goto aJ
	}
	eg = ef
aK:
	uC = Fn11736(m, l0, eg, 0)
	a = m.M
	uD = m.ExcPending
	if uD != 0 {
		goto a
	}
	lz = *(*int32)(unsafe.Add(a, uint32(l0)))
	uE = *(*int32)(unsafe.Add(a, uint32(lz)+12))
	lA = lz
	lB = uE
	lC = eg
aJ:
	uF = 14945
	*(*uint16)(unsafe.Add(a, uint32(lA+lB)+16)) = uint16(uF)
	uG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(uG)+12)) = lC
	lD = l4 ^ 1
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if l3 != 0 {
		eh = lD
		goto u
	}
	if l4 != 0 {
		eh = lD
		goto u
	}
	uH = *(*int32)(unsafe.Add(a, uint32(f)))
	eh = base.B2i32(1 < uint32(uH))
u:
	uI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if uI&64 == 0 {
		goto aL
	}
aM:
	lE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if lE&32 != 0 {
		goto aN
	}
	lF = 25636192
	if lF == f {
		goto aO
	}
	uM = *(*int32)(unsafe.Add(a, uint32(f)+24))
	lG = uM
aP:
	ej = lG
v:
	Fn8034(m, l0, e, f, ej, 0, l2, eh)
	a = m.M
	uN = m.ExcPending
	if uN != 0 {
		goto a
	}
	lH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if lH&64 != 0 {
		c = b
		goto b
	}
	uO = *(*int32)(unsafe.Add(a, uint32(f)))
	lI = uO - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = lI
	if lI == 0 {
		goto aQ
	}
	if lH&-1008 != 0 {
		c = b
		goto b
	}
	Fn11207(m, f)
	a = m.M
	uQ = m.ExcPending
	if uQ != 0 {
		goto a
	}
	c = b
	goto b
ab:
	ns = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(ns)+16))
	nt = *(*int32)(unsafe.Add(a, _consts[6]))
	if B != nt {
		goto w
	}
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+48)))
	if nu != 1 {
		goto w
	}
	nv = m.G0
	s = nv - 32
	m.G0 = s
	nw = *(*int32)(unsafe.Add(a, uint32(e)))
	cr = *(*int32)(unsafe.Add(a, uint32(nw)+24))
	if cr == 0 {
		p = w
		goto d
	}
	aF = Fn11250(m, cr, 8894619, 33)
	a = m.M
	if aF == 0 {
		goto x
	}
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+8)))
	if nx != 6 {
		goto x
	}
	ny = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = 0
	fS = *(*int32)(unsafe.Add(a, uint32(ny)+24))
	if fS == aG {
		h = aG
		goto g
	}
	cs = Fn11250(m, fS, 8828034, 27)
	a = m.M
	if cs == 0 {
		h = aG
		goto g
	}
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+8)))
	if nz != 6 {
		h = aG
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(cs)))
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if nA&64 != 0 {
		h = Q
		goto g
	}
	nB = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = nB + 1
	h = Q
g:
	if h == 0 {
		p = w
		goto d
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ct == 0 {
		goto aR
	}
	fT = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	cu = fT + 2
	nC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cu) < uint32(nC) {
		fV = ct
		fW = fT
		aH = cu
		goto aS
	}
	cv = cu
aT:
	nD = Fn11736(m, l0, cv, 0)
	a = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	fU = *(*int32)(unsafe.Add(a, uint32(l0)))
	nF = *(*int32)(unsafe.Add(a, uint32(fU)+12))
	fV = fU
	fW = nF
	aH = cv
aS:
	nG = 14915
	*(*uint16)(unsafe.Add(a, uint32(fV+fW)+16)) = uint16(nG)
	fX = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fX)+12)) = aH
	nH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fY = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+31)) = uint8(fY)
	aI = nH
	fZ = fY
	f0 = s + 31
aU:
	f1 = 1
	cw = f0 - f1
	f2 = 10
	f3 = base.I32_div_u_s(aI, f2)
	nI = aI - f3*f2 | 48
	*(*uint8)(unsafe.Add(a, uint32(cw))) = uint8(nI)
	aJ = fZ + f1
	if 9 < uint32(aI) {
		aI = f3
		fZ = aJ
		f0 = cw
		goto aU
	}
	R = aJ + aH
	nJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(nJ) <= uint32(R) {
		goto aV
	}
	f5 = aH
	f6 = fX
aW:
	if aJ != 0 {
		goto aX
	}
aY:
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(f7)+12)) = R
	S = R + 2
	nN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(nN) <= uint32(S) {
		goto aZ
	}
	f9 = f7
	ga = R
a0:
	nR = 8762
	*(*uint16)(unsafe.Add(a, uint32(f9+ga)+16)) = uint16(nR)
	gb = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gb)+12)) = S
	cx = *(*int32)(unsafe.Add(a, uint32(h)+12))
	T = cx + S
	nS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(nS) <= uint32(T) {
		goto a1
	}
	gd = gb
	ge = S
a2:
	if cx != 0 {
		goto a3
	}
a4:
	gg = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gg)+12)) = T
	U = T + 2
	nW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(nW) <= uint32(U) {
		goto a5
	}
	gi = gg
	gj = T
a6:
	n0 = 14882
	*(*uint16)(unsafe.Add(a, uint32(gj+gi)+16)) = uint16(n0)
	gk = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gk)+12)) = U
	n1 = *(*int32)(unsafe.Add(a, uint32(aF)))
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+12))
	gl = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+31)) = uint8(gl)
	aK = n2
	cy = gl
a7:
	gm = 10
	gn = base.I32_div_u_s(aK, gm)
	n3 = aK - gn*gm | 48
	*(*uint8)(unsafe.Add(a, uint32(cy+s+30))) = uint8(n3)
	aL = cy - 1
	if 9 < uint32(aK) {
		aK = gn
		cy = aL
		goto a7
	}
	gp = 0 - aL
	V = U - aL
	n4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(n4) <= uint32(V) {
		goto a8
	}
	gr = gk
	gs = U
a9:
	if gp != 0 {
		goto ba
	}
bb:
	gt = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gt)+12)) = V
	W = V + 2
	n8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(n8) <= uint32(W) {
		goto bc
	}
	gv = gt
	gw = V
bd:
	oc = 31546
	*(*uint16)(unsafe.Add(a, uint32(gv+gw)+16)) = uint16(oc)
	gx = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gx)+12)) = W
	gy = *(*int32)(unsafe.Add(a, uint32(aF)))
	cz = *(*int32)(unsafe.Add(a, uint32(gy)+12))
	aM = cz + W
	od = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(od) <= uint32(aM) {
		goto be
	}
	gA = W
	gB = gx
bf:
	if cz != 0 {
		goto bg
	}
bh:
	gD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gD)+12)) = aM
	aN = 1
	aO = aM + aN
	oh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(oh) <= uint32(aO) {
		goto bi
	}
	gE = gD
bj:
	ol = 125
	*(*uint8)(unsafe.Add(a, uint32(aO+gE+15))) = uint8(ol)
	om = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(om)+12)) = aO
	on = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if on&64 != 0 {
		p = aN
		goto d
	}
	oo = *(*int32)(unsafe.Add(a, uint32(h)))
	gF = oo - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = gF
	if gF == 0 {
		hh = aN
		hi = h
		goto y
	}
	p = aN
d:
	m.G0 = s + 32
	if p != 0 {
		c = b
		goto b
	}
w:
	hj = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if hj&536870912 != 0 {
		goto bk
	}
	if hj&268435456 != 0 {
		goto bl
	}
	pX = *(*int32)(unsafe.Add(a, uint32(B)+232))
	if pX != 0 {
		goto bm
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(B)+264))
	if i3 != 0 {
		goto bn
	}
	rS = *(*int32)(unsafe.Add(a, _consts[6]))
	if B == rS {
		goto z
	}
	jJ = B + 44
	rT = *(*int32)(unsafe.Add(a, _consts[3]))
	aj = *(*int32)(unsafe.Add(a, uint32(rT)+268))
	dD = *(*int32)(unsafe.Add(a, uint32(jJ)+16))
	jK = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	rU = *(*int32)(unsafe.Add(a, uint32(jJ)+12))
	jL = *(*int32)(unsafe.Add(a, uint32(dD+(jK|rU)<<2)))
	if jL == -1 {
		goto bo
	}
	dE = jL + dD
	jM = *(*int32)(unsafe.Add(a, uint32(dE)+20))
	if jM == aj {
		dG = dE
		goto A
	}
	bp = dE
	bq = jM
bp:
	rV = *(*int32)(unsafe.Add(a, uint32(bp)+16))
	if rV != jK {
		goto k
	}
	if bq == 0 {
		goto k
	}
	jN = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	rW = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if jN != rW {
		goto k
	}
	rX = Fn27942(m, bq+16, aj+16, jN)
	a = m.M
	if rX == 0 {
		dG = bp
		goto A
	}
k:
	jO = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	if jO == -1 {
		goto bq
	}
	dF = jO + dD
	jP = *(*int32)(unsafe.Add(a, uint32(dF)+20))
	if jP != aj {
		bp = dF
		bq = jP
		goto bp
	}
	dG = dF
A:
	br = dG
B:
	if br == 0 {
		goto z
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	rY = *(*int32)(unsafe.Add(a, uint32(k)))
	jQ = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = rY + jQ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	rZ = *(*int32)(unsafe.Add(a, uint32(br)))
	N = 0
	r0 = m.G0
	t = r0 - 32
	m.G0 = t
	r1 = 25552652
	r2 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = r2 + jQ
	r3 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	Fn10032(m, rZ, k, r3, t+16, N, N, N, N)
	a = m.M
	r4 = m.ExcPending
	if r4 != 0 {
		goto a
	}
	r5 = 25552652
	r6 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = r6 - 1
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(t)+24)))
	if jR != 0 {
		goto br
	}
bs:
	Fn11796(m, t+16)
	a = m.M
	r8 = m.ExcPending
	if r8 != 0 {
		goto a
	}
	l = N
C:
	m.G0 = t + 32
	if l == 0 {
		goto bt
	}
	u = m.G0
	E = u + -64
	m.G0 = E
	x = b + 80
	sp = *(*int32)(unsafe.Add(a, uint32(x)))
	bs = *(*int32)(unsafe.Add(a, uint32(sp)+16))
	v = Fn11588(m, x, 2)
	a = m.M
	sq = m.ExcPending
	if sq != 0 {
		goto a
	}
	sr = *(*int32)(unsafe.Add(a, uint32(l)+24))
	Fn11252(m, u+-44, sr, 1104, 0)
	a = m.M
	ss = m.ExcPending
	if ss != 0 {
		goto a
	}
	jY = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if jY != 0 {
		goto bu
	}
bv:
	O = 1
f:
	if v == 0 {
		goto l
	}
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if tm&64 != 0 {
		goto l
	}
	tn = *(*int32)(unsafe.Add(a, uint32(v)))
	ks = tn - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = ks
	if ks != 0 {
		goto l
	}
	Fn11314(m, v)
	a = m.M
	to = m.ExcPending
	if to != 0 {
		goto a
	}
l:
	if O != 0 {
		goto bw
	}
bx:
	Fn11312(m, u+-44)
	a = m.M
	tu = m.ExcPending
	if tu != 0 {
		goto a
	}
	m.G0 = E - -64
	tv = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if tv&64 != 0 {
		goto D
	}
	tw = *(*int32)(unsafe.Add(a, uint32(l)))
	kt = tw - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = kt
	if kt != 0 {
		goto D
	}
	Fn11314(m, l)
	a = m.M
	tx = m.ExcPending
	if tx != 0 {
		goto a
	}
D:
	al = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ty = *(*int32)(unsafe.Add(a, uint32(al)))
	ku = ty - 1
	*(*int32)(unsafe.Add(a, uint32(al))) = ku
	if ku == 0 {
		goto by
	}
	tA = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if tA&-1008 != 0 {
		c = b
		goto b
	}
	Fn11207(m, al)
	a = m.M
	tB = m.ExcPending
	if tB != 0 {
		goto a
	}
	c = b
	goto b
Z:
	fB = b + 111
	fC = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(fC)+12))
	if A < 0 {
		goto bz
	}
	nj = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+111)) = uint8(nj)
	aD = A
	fG = fB
bA:
	cl = fG - 1
	fH = 10
	fI = base.I32_div_u_s(aD, fH)
	nk = aD - fI*fH | 48
	*(*uint8)(unsafe.Add(a, uint32(cl))) = uint8(nk)
	if 9 < uint32(aD) {
		aD = fI
		fG = cl
		goto bA
	}
	cm = cl
bB:
	aE = fB - cm
	fJ = A + aE + 6
	cn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cn != 0 {
		goto bC
	}
	cp = fJ
bD:
	nm = Fn11736(m, l0, cp, 0)
	a = m.M
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(l0)))
	no = *(*int32)(unsafe.Add(a, uint32(fL)+12))
	cq = fL
	fM = cp
	fN = no
bE:
	*(*int32)(unsafe.Add(a, uint32(cq)+12)) = fM
	fO = cq + fN
	np = 14963
	*(*uint16)(unsafe.Add(a, uint32(fO)+16)) = uint16(np)
	fP = fO + 18
	if aE != 0 {
		goto bF
	}
bG:
	fQ = fP + aE
	nq = 8762
	*(*uint16)(unsafe.Add(a, uint32(fQ))) = uint16(nq)
	fR = fQ + 2
	if A != 0 {
		goto bH
	}
bI:
	nr = 15138
	*(*uint16)(unsafe.Add(a, uint32(fR+A))) = uint16(nr)
	c = b
	goto b
Y:
	uW = *(*float64)(unsafe.Add(a, uint32(e)))
	m8 = *(*int32)(unsafe.Add(a, _consts[8]))
	m9 = Fn11793(m, uW, m8, 46, 69, b+80)
	a = m.M
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	aB = Fn27955(m, b+80)
	a = m.M
	fu = aB + 3
	cf = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cf != 0 {
		goto bJ
	}
	ch = fu
bK:
	nc = Fn11736(m, l0, ch, 0)
	a = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l0)))
	ne = *(*int32)(unsafe.Add(a, uint32(fw)+12))
	ci = fw
	fx = ne
	fy = ch
bL:
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = fy
	fz = ci + fx
	nf = 14948
	*(*uint16)(unsafe.Add(a, uint32(fz)+16)) = uint16(nf)
	fA = fz + 18
	if aB != 0 {
		goto bM
	}
bN:
	ng = 59
	*(*uint8)(unsafe.Add(a, uint32(fA+aB))) = uint8(ng)
	c = b
	goto b
X:
	fg = b + 111
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b6 < 0 {
		goto bO
	}
	m0 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+111)) = uint8(m0)
	az = b6
	fk = fg
bP:
	b9 = fk - 1
	fl = 10
	fm = base.I32_div_u_s(az, fl)
	m1 = az - fm*fl | 48
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(m1)
	if 9 < uint32(az) {
		az = fm
		fk = b9
		goto bP
	}
	ca = b9
bQ:
	aA = fg - ca
	fn = aA + 3
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cb != 0 {
		goto bR
	}
	cd = fn
bS:
	m3 = Fn11736(m, l0, cd, 0)
	a = m.M
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l0)))
	m5 = *(*int32)(unsafe.Add(a, uint32(fp)+12))
	ce = fp
	fq = m5
	fr = cd
bT:
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = fr
	fs = ce + fq
	m6 = 14953
	*(*uint16)(unsafe.Add(a, uint32(fs)+16)) = uint16(m6)
	ft = fs + 18
	if aA != 0 {
		goto bU
	}
bV:
	m7 = 59
	*(*uint8)(unsafe.Add(a, uint32(ft+aA))) = uint8(m7)
	c = b
	goto b
U:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b3 == 0 {
		goto bW
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	b4 = fb + 2
	mS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(b4) < uint32(mS) {
		fd = b3
		fe = fb
		ff = b4
		goto bX
	}
	b5 = b4
bY:
	mT = Fn11736(m, l0, b5, 0)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, uint32(l0)))
	mV = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	fd = fc
	fe = mV
	ff = b5
bX:
	mW = 15182
	*(*uint16)(unsafe.Add(a, uint32(fd+fe)+16)) = uint16(mW)
	mX = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(mX)+12)) = ff
	c = b
	goto b
W:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b0 == 0 {
		goto bZ
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	b1 = e6 + 4
	mN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(b1) < uint32(mN) {
		e8 = b0
		e9 = e6
		fa = b1
		goto b0
	}
	b2 = b1
b1:
	mO = Fn11736(m, l0, b2, 0)
	a = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	mQ = *(*int32)(unsafe.Add(a, uint32(e7)+12))
	e8 = e7
	e9 = mQ
	fa = b2
b0:
	*(*int32)(unsafe.Add(a, uint32(e8+e9)+16)) = 993081954
	mR = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(mR)+12)) = fa
	c = b
	goto b
V:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bX == 0 {
		goto b2
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	bY = e1 + 4
	mI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bY) < uint32(mI) {
		e3 = bX
		e4 = e1
		e5 = bY
		goto b3
	}
	bZ = bY
b4:
	mJ = Fn11736(m, l0, bZ, 0)
	a = m.M
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	mL = *(*int32)(unsafe.Add(a, uint32(e2)+12))
	e3 = e2
	e4 = mL
	e5 = bZ
b3:
	*(*int32)(unsafe.Add(a, uint32(e3+e4)+16)) = 993016418
	mM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(mM)+12)) = e5
	c = b
	goto b
b2:
	bZ = 4
	goto b4
bZ:
	b2 = 4
	goto b1
bW:
	b5 = 2
	goto bY
bO:
	fh = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+111)) = uint8(fh)
	ay = fh - b6
	b7 = b + 110
b5:
	fi = 10
	fj = base.I32_div_u_s(ay, fi)
	mY = ay - fj*fi | 48
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(mY)
	b8 = b7 - 1
	if 9 < uint32(ay) {
		ay = fj
		b7 = b8
		goto b5
	}
	mZ = 45
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(mZ)
	ca = b8
	goto bQ
bR:
	fo = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	cc = fo + fn
	m2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cc) < uint32(m2) {
		ce = cb
		fq = fo
		fr = cc
		goto bT
	}
	cd = cc
	goto bS
bU:
	base.MemoryCopy(m, ft, ca, aA)
	goto bV
bJ:
	fv = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	cg = fv + fu
	nb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cg) < uint32(nb) {
		ci = cf
		fx = fv
		fy = cg
		goto bL
	}
	ch = cg
	goto bK
bM:
	base.MemoryCopy(m, fA, b+80, aB)
	goto bN
bz:
	fD = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+111)) = uint8(fD)
	aC = fD - A
	cj = b + 110
b6:
	fE = 10
	fF = base.I32_div_u_s(aC, fE)
	nh = aC - fF*fE | 48
	*(*uint8)(unsafe.Add(a, uint32(cj))) = uint8(nh)
	ck = cj - 1
	if 9 < uint32(aC) {
		aC = fF
		cj = ck
		goto b6
	}
	ni = 45
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(ni)
	cm = ck
	goto bB
bC:
	fK = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	co = fK + fJ
	nl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(co) < uint32(nl) {
		cq = cn
		fM = co
		fN = fK
		goto bE
	}
	cp = co
	goto bD
bF:
	base.MemoryCopy(m, fP, cm, aE)
	goto bG
bH:
	base.MemoryCopy(m, fR, fC+16, A)
	goto bI
y:
	Fn9438(m, hi)
	a = m.M
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	p = hh
	goto d
x:
	aP = Fn11250(m, cr, 8801688, 26)
	a = m.M
	if aP == 0 {
		p = w
		goto d
	}
	op = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+8)))
	if op != 6 {
		p = w
		goto d
	}
	oq = *(*int32)(unsafe.Add(a, uint32(e)))
	aQ = 0
	gG = *(*int32)(unsafe.Add(a, uint32(oq)+24))
	if gG == aQ {
		i = aQ
		goto h
	}
	cA = Fn11250(m, gG, 8828034, 27)
	a = m.M
	if cA == 0 {
		i = aQ
		goto h
	}
	or = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+8)))
	if or != 6 {
		i = aQ
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(cA)))
	os = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if os&64 != 0 {
		i = X
		goto h
	}
	ot = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = ot + 1
	i = X
h:
	if i == 0 {
		p = w
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cB == 0 {
		goto b7
	}
	gH = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	cC = gH + 2
	ou = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cC) < uint32(ou) {
		gJ = cB
		gK = gH
		aR = cC
		goto b8
	}
	cD = cC
b9:
	ov = Fn11736(m, l0, cD, 0)
	a = m.M
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	gI = *(*int32)(unsafe.Add(a, uint32(l0)))
	ox = *(*int32)(unsafe.Add(a, uint32(gI)+12))
	gJ = gI
	gK = ox
	aR = cD
b8:
	oy = 14917
	*(*uint16)(unsafe.Add(a, uint32(gJ+gK)+16)) = uint16(oy)
	gL = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gL)+12)) = aR
	oz = *(*int32)(unsafe.Add(a, uint32(i)+12))
	oA = *(*int32)(unsafe.Add(a, uint32(aP)))
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+12))
	gM = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+31)) = uint8(gM)
	aS = oz + oB + 1
	gN = gM
	gO = s + 31
ca:
	gP = 1
	cE = gO - gP
	gQ = 10
	gR = base.I32_div_u_s(aS, gQ)
	oC = aS - gR*gQ | 48
	*(*uint8)(unsafe.Add(a, uint32(cE))) = uint8(oC)
	aT = gN + gP
	if 9 < uint32(aS) {
		aS = gR
		gN = aT
		gO = cE
		goto ca
	}
	Y = aT + aR
	oD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(oD) <= uint32(Y) {
		goto cb
	}
	gT = aR
	gU = gL
cc:
	if aT != 0 {
		goto cd
	}
ce:
	gV = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gV)+12)) = Y
	Z = Y + 2
	oH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(oH) <= uint32(Z) {
		goto cf
	}
	gX = gV
	gY = Y
cg:
	oL = 8762
	*(*uint16)(unsafe.Add(a, uint32(gX+gY)+16)) = uint16(oL)
	gZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gZ)+12)) = Z
	cF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aU = cF + Z
	oM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(oM) <= uint32(aU) {
		goto ch
	}
	g1 = Z
	g2 = gZ
ci:
	if cF != 0 {
		goto cj
	}
ck:
	g4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g4)+12)) = aU
	J = aU + 1
	oQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(oQ) <= uint32(J) {
		goto cl
	}
	g5 = g4
cm:
	oU = 58
	*(*uint8)(unsafe.Add(a, uint32(J+g5+15))) = uint8(oU)
	g6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g6)+12)) = J
	g7 = *(*int32)(unsafe.Add(a, uint32(aP)))
	cG = *(*int32)(unsafe.Add(a, uint32(g7)+12))
	aa = cG + J
	oV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(oV) <= uint32(aa) {
		goto cn
	}
	g9 = J
	ha = g6
co:
	if cG != 0 {
		goto cp
	}
cq:
	hc = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hc)+12)) = aa
	cH = aa + 2
	oZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(oZ) <= uint32(cH) {
		goto cr
	}
	he = hc
	hf = aa
cs:
	o3 = 15138
	*(*uint16)(unsafe.Add(a, uint32(hf+he)+16)) = uint16(o3)
	o4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(o4)+12)) = cH
	cI = 1
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if o5&64 != 0 {
		p = cI
		goto d
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(i)))
	hg = o6 - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = hg
	if hg != 0 {
		p = cI
		goto d
	}
	hh = cI
	hi = i
	goto y
aR:
	cv = 2
	goto aT
aV:
	nK = Fn11736(m, l0, R, 0)
	a = m.M
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	nM = *(*int32)(unsafe.Add(a, uint32(f4)+12))
	f5 = nM
	f6 = f4
	goto aW
aX:
	base.MemoryCopy(m, f5+f6+16, cw, aJ)
	goto aY
aZ:
	nO = Fn11736(m, l0, S, 0)
	a = m.M
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	nQ = *(*int32)(unsafe.Add(a, uint32(f8)+12))
	f9 = f8
	ga = nQ
	goto a0
a1:
	nT = Fn11736(m, l0, T, 0)
	a = m.M
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l0)))
	nV = *(*int32)(unsafe.Add(a, uint32(gc)+12))
	gd = gc
	ge = nV
	goto a2
a3:
	gf = 16
	base.MemoryCopy(m, gd+ge+gf, h+gf, cx)
	goto a4
a5:
	nX = Fn11736(m, l0, U, 0)
	a = m.M
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, uint32(l0)))
	nZ = *(*int32)(unsafe.Add(a, uint32(gh)+12))
	gi = gh
	gj = nZ
	goto a6
a8:
	n5 = Fn11736(m, l0, V, 0)
	a = m.M
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	gq = *(*int32)(unsafe.Add(a, uint32(l0)))
	n7 = *(*int32)(unsafe.Add(a, uint32(gq)+12))
	gr = gq
	gs = n7
	goto a9
ba:
	base.MemoryCopy(m, gr+gs+16, aL+s+31, gp)
	goto bb
bc:
	n9 = Fn11736(m, l0, W, 0)
	a = m.M
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	gu = *(*int32)(unsafe.Add(a, uint32(l0)))
	ob = *(*int32)(unsafe.Add(a, uint32(gu)+12))
	gv = gu
	gw = ob
	goto bd
be:
	oe = Fn11736(m, l0, aM, 0)
	a = m.M
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	gz = *(*int32)(unsafe.Add(a, uint32(l0)))
	og = *(*int32)(unsafe.Add(a, uint32(gz)+12))
	gA = og
	gB = gz
	goto bf
bg:
	gC = 16
	base.MemoryCopy(m, gA+gB+gC, gy+gC, cz)
	goto bh
bi:
	oi = Fn11736(m, l0, aO, 0)
	a = m.M
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	ok = *(*int32)(unsafe.Add(a, uint32(l0)))
	gE = ok
	goto bj
b7:
	cD = 2
	goto b9
cb:
	oE = Fn11736(m, l0, Y, 0)
	a = m.M
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	gS = *(*int32)(unsafe.Add(a, uint32(l0)))
	oG = *(*int32)(unsafe.Add(a, uint32(gS)+12))
	gT = oG
	gU = gS
	goto cc
cd:
	base.MemoryCopy(m, gT+gU+16, cE, aT)
	goto ce
cf:
	oI = Fn11736(m, l0, Z, 0)
	a = m.M
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	gW = *(*int32)(unsafe.Add(a, uint32(l0)))
	oK = *(*int32)(unsafe.Add(a, uint32(gW)+12))
	gX = gW
	gY = oK
	goto cg
ch:
	oN = Fn11736(m, l0, aU, 0)
	a = m.M
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	oP = *(*int32)(unsafe.Add(a, uint32(g0)+12))
	g1 = oP
	g2 = g0
	goto ci
cj:
	g3 = 16
	base.MemoryCopy(m, g1+g2+g3, i+g3, cF)
	goto ck
cl:
	oR = Fn11736(m, l0, J, 0)
	a = m.M
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	oT = *(*int32)(unsafe.Add(a, uint32(l0)))
	g5 = oT
	goto cm
cn:
	oW = Fn11736(m, l0, aa, 0)
	a = m.M
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	oY = *(*int32)(unsafe.Add(a, uint32(g8)+12))
	g9 = oY
	ha = g8
	goto co
cp:
	hb = 16
	base.MemoryCopy(m, g9+ha+hb, g7+hb, cG)
	goto cq
cr:
	o0 = Fn11736(m, l0, cH, 0)
	a = m.M
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	hd = *(*int32)(unsafe.Add(a, uint32(l0)))
	o2 = *(*int32)(unsafe.Add(a, uint32(hd)+12))
	he = hd
	hf = o2
	goto cs
bk:
	o8 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = o8
	hk = 0
	o9 = Fn10001(m, hk, hk, 8895602, b)
	a = m.M
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	c = b
	goto b
bl:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	hl = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	pb = *(*int32)(unsafe.Add(a, _consts[6]))
	if hl == pb {
		goto ct
	}
	ac = *(*int32)(unsafe.Add(a, uint32(hl)+4))
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+4)))
	if ph&64 != 0 {
		q = ac
		goto m
	}
	pi = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = pi + 1
	q = ac
m:
	cK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cK == 0 {
		goto cu
	}
	hn = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	cL = hn + 2
	pj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cL) < uint32(pj) {
		hp = cK
		hq = hn
		aX = cL
		goto cv
	}
	cM = cL
cw:
	pk = Fn11736(m, l0, cM, 0)
	a = m.M
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	ho = *(*int32)(unsafe.Add(a, uint32(l0)))
	pm = *(*int32)(unsafe.Add(a, uint32(ho)+12))
	hp = ho
	hq = pm
	aX = cM
cv:
	pn = 14917
	*(*uint16)(unsafe.Add(a, uint32(hp+hq)+16)) = uint16(pn)
	hr = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hr)+12)) = aX
	po = *(*int32)(unsafe.Add(a, uint32(q)+12))
	pp = *(*int32)(unsafe.Add(a, uint32(aV)+32))
	pq = *(*int32)(unsafe.Add(a, uint32(pp)+12))
	hs = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+111)) = uint8(hs)
	aY = po + pq + 1
	ht = b + 111
	hu = hs
cx:
	hv = 1
	cN = ht - hv
	hw = 10
	hx = base.I32_div_u_s(aY, hw)
	pr = aY - hx*hw | 48
	*(*uint8)(unsafe.Add(a, uint32(cN))) = uint8(pr)
	aZ = hu + hv
	if 9 < uint32(aY) {
		aY = hx
		ht = cN
		hu = aZ
		goto cx
	}
	ad = aZ + aX
	ps = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ps) <= uint32(ad) {
		goto cy
	}
	hz = aX
	hA = hr
cz:
	if aZ != 0 {
		goto cA
	}
cB:
	hB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hB)+12)) = ad
	ae = ad + 2
	pw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(pw) <= uint32(ae) {
		goto cC
	}
	hD = hB
	hE = ad
cD:
	pA = 8762
	*(*uint16)(unsafe.Add(a, uint32(hE+hD)+16)) = uint16(pA)
	hF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hF)+12)) = ae
	cO = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a0 = cO + ae
	pB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(pB) <= uint32(a0) {
		goto cE
	}
	hH = ae
	hI = hF
cF:
	if cO != 0 {
		goto cG
	}
cH:
	hK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hK)+12)) = a0
	L = a0 + 1
	pF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(pF) <= uint32(L) {
		goto cI
	}
	hL = hK
cJ:
	pJ = 58
	*(*uint8)(unsafe.Add(a, uint32(L+hL+15))) = uint8(pJ)
	hM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hM)+12)) = L
	hN = *(*int32)(unsafe.Add(a, uint32(aV)+32))
	cP = *(*int32)(unsafe.Add(a, uint32(hN)+12))
	af = cP + L
	pK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(pK) <= uint32(af) {
		goto cK
	}
	hP = L
	hQ = hM
cL:
	if cP != 0 {
		goto cM
	}
cN:
	hS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hS)+12)) = af
	cQ = af + 2
	pO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(pO) <= uint32(cQ) {
		goto cO
	}
	hU = hS
	hV = af
cP:
	pS = 15138
	*(*uint16)(unsafe.Add(a, uint32(hU+hV)+16)) = uint16(pS)
	pT = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(pT)+12)) = cQ
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if pU&64 != 0 {
		c = b
		goto b
	}
	pV = *(*int32)(unsafe.Add(a, uint32(q)))
	hW = pV - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = hW
	if hW != 0 {
		c = b
		goto b
	}
	Fn9438(m, q)
	a = m.M
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	c = b
	goto b
ct:
	aW = 0
	hm = *(*int32)(unsafe.Add(a, uint32(aV)+24))
	if hm == aW {
		K = aW
		goto i
	}
	cJ = Fn11250(m, hm, 8828034, 27)
	a = m.M
	if cJ == 0 {
		K = aW
		goto i
	}
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+8)))
	if pc != 6 {
		K = aW
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(cJ)))
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if pd&64 != 0 {
		K = ab
		goto i
	}
	pe = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = pe + 1
	K = ab
i:
	if K != 0 {
		q = K
		goto m
	}
	C = Fn9461(m)
	a = m.M
	pf = m.ExcPending
	if pf != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 94489280512
	*(*int64)(unsafe.Add(a, uint32(C))) = 94489280513
	pg = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+38)) = uint8(pg)
	uX = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = uX
	uY = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = uY
	uZ = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(C)+30)) = uZ
	q = C
	goto m
cu:
	cM = 2
	goto cw
cy:
	pt = Fn11736(m, l0, ad, 0)
	a = m.M
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	hy = *(*int32)(unsafe.Add(a, uint32(l0)))
	pv = *(*int32)(unsafe.Add(a, uint32(hy)+12))
	hz = pv
	hA = hy
	goto cz
cA:
	base.MemoryCopy(m, hz+hA+16, cN, aZ)
	goto cB
cC:
	px = Fn11736(m, l0, ae, 0)
	a = m.M
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	hC = *(*int32)(unsafe.Add(a, uint32(l0)))
	pz = *(*int32)(unsafe.Add(a, uint32(hC)+12))
	hD = hC
	hE = pz
	goto cD
cE:
	pC = Fn11736(m, l0, a0, 0)
	a = m.M
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	hG = *(*int32)(unsafe.Add(a, uint32(l0)))
	pE = *(*int32)(unsafe.Add(a, uint32(hG)+12))
	hH = pE
	hI = hG
	goto cF
cG:
	hJ = 16
	base.MemoryCopy(m, hH+hI+hJ, q+hJ, cO)
	goto cH
cI:
	pG = Fn11736(m, l0, L, 0)
	a = m.M
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
	pI = *(*int32)(unsafe.Add(a, uint32(l0)))
	hL = pI
	goto cJ
cK:
	pL = Fn11736(m, l0, af, 0)
	a = m.M
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	hO = *(*int32)(unsafe.Add(a, uint32(l0)))
	pN = *(*int32)(unsafe.Add(a, uint32(hO)+12))
	hP = pN
	hQ = hO
	goto cL
cM:
	hR = 16
	base.MemoryCopy(m, hP+hQ+hR, hN+hR, cP)
	goto cN
cO:
	pP = Fn11736(m, l0, cQ, 0)
	a = m.M
	pQ = m.ExcPending
	if pQ != 0 {
		goto a
	}
	hT = *(*int32)(unsafe.Add(a, uint32(l0)))
	pR = *(*int32)(unsafe.Add(a, uint32(hT)+12))
	hU = hT
	hV = pR
	goto cP
bm:
	cR = *(*int32)(unsafe.Add(a, uint32(e)))
	pY = *(*int32)(unsafe.Add(a, uint32(cR)))
	hX = 1
	*(*int32)(unsafe.Add(a, uint32(cR))) = pY + hX
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cR
	ag = 0
	pZ = m.G0
	hY = 16
	a1 = pZ - hY
	m.G0 = a1
	p0 = 25552652
	p1 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = p1 + hX
	hZ = b - -64
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+16))
	p2 = *(*int32)(unsafe.Add(a, uint32(h1)+232))
	a2 = b + hY
	Fn10032(m, p2, h0, h1, a2, ag, ag, ag, ag)
	a = m.M
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	p4 = 25552652
	p5 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = p5 - 1
	p6 = *(*int32)(unsafe.Add(a, _consts[4]))
	if p6 != 0 {
		goto cQ
	}
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+8)))
	if p8 == 7 {
		h2 = ag
		goto cR
	}
	Fn11796(m, a2)
	a = m.M
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	qa = *(*int32)(unsafe.Add(a, uint32(hZ)))
	qb = *(*int32)(unsafe.Add(a, uint32(qa)+16))
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+4))
	*(*int32)(unsafe.Add(a, uint32(a1))) = qc
	Fn11871(m, 8414365, a1)
	a = m.M
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
cS:
	h2 = -1
cR:
	m.G0 = a1 + 16
	if h2 == -1 {
		goto cT
	}
	qm = Fn8033(m, l0, b - -64)
	a = m.M
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	qo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	qp = *(*int32)(unsafe.Add(a, uint32(qo)+24))
	h9 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+111)) = uint8(h9)
	a3 = qp
	cV = h9
cU:
	ia = 10
	ib = base.I32_div_u_s(a3, ia)
	qq = a3 - ib*ia | 48
	*(*uint8)(unsafe.Add(a, uint32(cV+b+110))) = uint8(qq)
	a4 = cV - 1
	if 9 < uint32(a3) {
		a3 = ib
		cV = a4
		goto cU
	}
	ic = 0
	cW = ic - a4
	cX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cX == ic {
		goto cV
	}
	id = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	cY = id - a4
	qr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cY) < uint32(qr) {
		ig = cX
		a5 = cY
		ih = id
		goto cW
	}
	cZ = cY
cX:
	qs = Fn11736(m, l0, cZ, 0)
	a = m.M
	qt = m.ExcPending
	if qt != 0 {
		goto a
	}
	ie = *(*int32)(unsafe.Add(a, uint32(l0)))
	qu = *(*int32)(unsafe.Add(a, uint32(ie)+12))
	ig = ie
	a5 = cZ
	ih = qu
cW:
	if cW != 0 {
		goto cY
	}
cZ:
	ii = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ii)+12)) = a5
	c0 = a5 + 2
	qv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(qv) <= uint32(c0) {
		goto c0
	}
	ik = ii
	il = a5
c1:
	qz = 31546
	*(*uint16)(unsafe.Add(a, uint32(ik+il)+16)) = uint16(qz)
	im = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(im)+12)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	in = *(*int32)(unsafe.Add(a, uint32(c1)+20))
	if in == 0 {
		di = im
		goto E
	}
	io = b + 110
	a6 = b + 111
	qA = *(*int32)(unsafe.Add(a, uint32(c1)+16))
	a7 = 0
	r = qA
	ip = in
	iq = w
c2:
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+8)))
	if qB&4 != 0 {
		goto c3
	}
	qC = *(*int32)(unsafe.Add(a, uint32(r)+20))
	qD = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a8 = qD
	ir = a7
	ah = qC
	is = r + 24
c4:
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if qE != 0 {
		goto c5
	}
c6:
	iY = ip - 1
	if iY != 0 {
		a7 = ir
		r = is
		ip = iY
		iq = ah
		goto c2
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if iZ != 0 {
		di = iZ
		goto E
	}
	dk = 1
c7:
	q7 = Fn11736(m, l0, dk, 0)
	a = m.M
	q8 = m.ExcPending
	if q8 != 0 {
		goto a
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	i0 = q9
	dl = dk
c8:
	ra = 125
	*(*uint8)(unsafe.Add(a, uint32(i0+dl+15))) = uint8(ra)
	rb = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(rb)+12)) = dl
	Fn11796(m, b - -64)
	a = m.M
	rc = m.ExcPending
	if rc != 0 {
		goto a
	}
	i1 = b
	i2 = b + 16
c9:
	Fn11796(m, i2)
	a = m.M
	rd = m.ExcPending
	if rd != 0 {
		goto a
	}
	c = i1
	goto b
cQ:
	Fn11796(m, a2)
	a = m.M
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
	goto cS
cT:
	h3 = b - -64
	qe = *(*int32)(unsafe.Add(a, _consts[4]))
	if qe != 0 {
		i1 = b
		i2 = h3
		goto c9
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cS == 0 {
		goto da
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	cT = h4 + 2
	qf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cT) < uint32(qf) {
		h6 = cT
		h7 = h4
		h8 = cS
		goto db
	}
	cU = cT
dc:
	qg = Fn11736(m, l0, cU, 0)
	a = m.M
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	qi = *(*int32)(unsafe.Add(a, uint32(h5)+12))
	h6 = cU
	h7 = qi
	h8 = h5
db:
	qj = 15182
	*(*uint16)(unsafe.Add(a, uint32(h7+h8)+16)) = uint16(qj)
	qk = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(qk)+12)) = h6
	Fn11796(m, h3)
	a = m.M
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	c = b
	goto b
da:
	cU = 2
	goto dc
cV:
	cZ = cW
	goto cX
cY:
	base.MemoryCopy(m, ig+ih+16, a4+b+111, cW)
	goto cZ
c0:
	qw = Fn11736(m, l0, c0, 0)
	a = m.M
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	ij = *(*int32)(unsafe.Add(a, uint32(l0)))
	qy = *(*int32)(unsafe.Add(a, uint32(ij)+12))
	ik = ij
	il = qy
	goto c1
E:
	q5 = *(*int32)(unsafe.Add(a, uint32(di)+12))
	dj = q5 + 1
	q6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(dj) < uint32(q6) {
		i0 = di
		dl = dj
		goto c8
	}
	dk = dj
	goto c7
c3:
	a8 = a7
	ir = a7 + 1
	ah = iq
	is = r + 16
	goto c4
c5:
	if ah == 0 {
		goto dd
	}
	D = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if D < 0 {
		goto de
	}
	qR = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+111)) = uint8(qR)
	bd = D
	iJ = a6
df:
	dc = iJ - 1
	iK = 10
	iL = base.I32_div_u_s(bd, iK)
	qS = bd - iL*iK | 48
	*(*uint8)(unsafe.Add(a, uint32(dc))) = uint8(qS)
	if 9 < uint32(bd) {
		bd = iL
		iJ = dc
		goto df
	}
	dd = dc
dg:
	be = a6 - dd
	iM = D + be + 6
	de = *(*int32)(unsafe.Add(a, uint32(l0)))
	if de != 0 {
		goto dh
	}
	dg = iM
di:
	qU = Fn11736(m, l0, dg, 0)
	a = m.M
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	iO = *(*int32)(unsafe.Add(a, uint32(l0)))
	qW = *(*int32)(unsafe.Add(a, uint32(iO)+12))
	dh = iO
	iP = dg
	iQ = qW
dj:
	*(*int32)(unsafe.Add(a, uint32(dh)+12)) = iP
	iR = dh + iQ
	qX = 14963
	*(*uint16)(unsafe.Add(a, uint32(iR)+16)) = uint16(qX)
	iS = iR + 18
	if be != 0 {
		goto dk
	}
dl:
	iT = iS + be
	qY = 8762
	*(*uint16)(unsafe.Add(a, uint32(iT))) = uint16(qY)
	iU = iT + 2
	if D != 0 {
		goto dm
	}
dn:
	qZ = 15138
	*(*uint16)(unsafe.Add(a, uint32(iU+D))) = uint16(qZ)
do:
	q0 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if q0 == 10 {
		goto dp
	}
	iX = r
dq:
	q2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	Fn8031(m, l0, iX, l2, base.B2i32(1 < uint32(q3)), 0)
	a = m.M
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	goto c6
dd:
	if a8 < 0 {
		goto dr
	}
	qH = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+111)) = uint8(qH)
	ba = a8
	iw = a6
ds:
	c4 = iw - 1
	ix = 10
	iy = base.I32_div_u_s(ba, ix)
	qI = ba - iy*ix | 48
	*(*uint8)(unsafe.Add(a, uint32(c4))) = uint8(qI)
	if 9 < uint32(ba) {
		ba = iy
		iw = c4
		goto ds
	}
	c5 = c4
dt:
	bb = a6 - c5
	iz = bb + 3
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c6 != 0 {
		goto du
	}
	c8 = iz
dv:
	qK = Fn11736(m, l0, c8, 0)
	a = m.M
	qL = m.ExcPending
	if qL != 0 {
		goto a
	}
	iB = *(*int32)(unsafe.Add(a, uint32(l0)))
	qM = *(*int32)(unsafe.Add(a, uint32(iB)+12))
	c9 = iB
	iC = c8
	iD = qM
dw:
	*(*int32)(unsafe.Add(a, uint32(c9)+12)) = iC
	iE = c9 + iD
	qN = 14953
	*(*uint16)(unsafe.Add(a, uint32(iE)+16)) = uint16(qN)
	iF = iE + 18
	if bb != 0 {
		goto dx
	}
dy:
	qO = 59
	*(*uint8)(unsafe.Add(a, uint32(iF+bb))) = uint8(qO)
	goto do
dr:
	it = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+111)) = uint8(it)
	a9 = it - a8
	c2 = io
dz:
	iu = 10
	iv = base.I32_div_u_s(a9, iu)
	qF = a9 - iv*iu | 48
	*(*uint8)(unsafe.Add(a, uint32(c2))) = uint8(qF)
	c3 = c2 - 1
	if 9 < uint32(a9) {
		a9 = iv
		c2 = c3
		goto dz
	}
	qG = 45
	*(*uint8)(unsafe.Add(a, uint32(c3))) = uint8(qG)
	c5 = c3
	goto dt
du:
	iA = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	c7 = iA + iz
	qJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(c7) < uint32(qJ) {
		c9 = c6
		iC = c7
		iD = iA
		goto dw
	}
	c8 = c7
	goto dv
dx:
	base.MemoryCopy(m, iF, c5, bb)
	goto dy
de:
	iG = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+111)) = uint8(iG)
	bc = iG - D
	da = io
dA:
	iH = 10
	iI = base.I32_div_u_s(bc, iH)
	qP = bc - iI*iH | 48
	*(*uint8)(unsafe.Add(a, uint32(da))) = uint8(qP)
	db = da - 1
	if 9 < uint32(bc) {
		bc = iI
		da = db
		goto dA
	}
	qQ = 45
	*(*uint8)(unsafe.Add(a, uint32(db))) = uint8(qQ)
	dd = db
	goto dg
dh:
	iN = *(*int32)(unsafe.Add(a, uint32(de)+12))
	df = iN + iM
	qT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(df) < uint32(qT) {
		dh = de
		iP = df
		iQ = iN
		goto dj
	}
	dg = df
	goto di
dk:
	base.MemoryCopy(m, iS, dd, be)
	goto dl
dm:
	base.MemoryCopy(m, iU, ah+16, D)
	goto dn
dp:
	iV = *(*int32)(unsafe.Add(a, uint32(r)))
	q1 = *(*int32)(unsafe.Add(a, uint32(iV)))
	if q1 == 1 {
		goto dB
	}
	iW = r
dC:
	iX = iW
	goto dq
dB:
	iW = iV + 8
	goto dC
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	re = m.T0[i3].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, b - -64, b+60, l2)
	a = m.M
	rf = m.ExcPending
	if rf != 0 {
		goto a
	}
	if re == 0 {
		goto dD
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	jx = 0
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if rE&4 != 0 {
		goto dE
	}
	jz = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	rI = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	jA = *(*int32)(unsafe.Add(a, uint32(jz+(rI|bn)<<2)))
	if jA == -1 {
		dz = jx
		goto n
	}
	jB = jA
dF:
	bo = jB + jz
	rJ = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	if rJ != bn {
		goto F
	}
	rK = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	if rK != 0 {
		goto F
	}
	ai = bo
G:
	if ai != 0 {
		goto dG
	}
dH:
	dA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dA == 0 {
		goto dI
	}
	jD = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	dB = jD + 2
	rL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(dB) < uint32(rL) {
		jF = dA
		jG = jD
		jH = dB
		goto dJ
	}
	dC = dB
dK:
	rM = Fn11736(m, l0, dC, 0)
	a = m.M
	rN = m.ExcPending
	if rN != 0 {
		goto a
	}
	jE = *(*int32)(unsafe.Add(a, uint32(l0)))
	rO = *(*int32)(unsafe.Add(a, uint32(jE)+12))
	jF = jE
	jG = rO
	jH = dC
dJ:
	rP = 15182
	*(*uint16)(unsafe.Add(a, uint32(jF+jG)+16)) = uint16(rP)
	rQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(rQ)+12)) = jH
dL:
	jI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if jI == 0 {
		c = b
		goto b
	}
	Fn9438(m, jI)
	a = m.M
	rR = m.ExcPending
	if rR != 0 {
		goto a
	}
	c = b
	goto b
dD:
	i4 = b + 111
	rg = *(*int32)(unsafe.Add(a, uint32(e)))
	rh = *(*int32)(unsafe.Add(a, uint32(rg)+16))
	ri = *(*int32)(unsafe.Add(a, uint32(rh)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(ri)+12))
	if bf < 0 {
		goto dM
	}
	rl = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+111)) = uint8(rl)
	i8 = i4
	bh = bf
dN:
	do = i8 - 1
	i9 = 10
	ja = base.I32_div_u_s(bh, i9)
	rm = bh - ja*i9 | 48
	*(*uint8)(unsafe.Add(a, uint32(do))) = uint8(rm)
	if 9 < uint32(bh) {
		i8 = do
		bh = ja
		goto dN
	}
	dp = do
dO:
	bi = i4 - dp
	jb = b + 47
	bj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bj < 0 {
		goto dP
	}
	rp = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(rp)
	jf = jb
	bl = bj
dQ:
	ds = jf - 1
	jg = 10
	jh = base.I32_div_u_s(bl, jg)
	rq = bl - jh*jg | 48
	*(*uint8)(unsafe.Add(a, uint32(ds))) = uint8(rq)
	if 9 < uint32(bl) {
		jf = ds
		bl = jh
		goto dQ
	}
	dt = ds
dR:
	bm = jb - dt
	ji = bm + (bi + bj) + bf + 9
	du = *(*int32)(unsafe.Add(a, uint32(l0)))
	if du != 0 {
		goto dS
	}
	dw = ji
dT:
	rs = Fn11736(m, l0, dw, 0)
	a = m.M
	rt = m.ExcPending
	if rt != 0 {
		goto a
	}
	jk = *(*int32)(unsafe.Add(a, uint32(l0)))
	ru = *(*int32)(unsafe.Add(a, uint32(jk)+12))
	jl = dw
	dx = jk
	jm = ru
dU:
	*(*int32)(unsafe.Add(a, uint32(dx)+12)) = jl
	jn = dx + jm
	rv = 14915
	*(*uint16)(unsafe.Add(a, uint32(jn)+16)) = uint16(rv)
	jo = jn + 18
	if bi != 0 {
		goto dV
	}
dW:
	jp = jo + bi
	rw = 8762
	*(*uint16)(unsafe.Add(a, uint32(jp))) = uint16(rw)
	jq = jp + 2
	rx = *(*int32)(unsafe.Add(a, uint32(e)))
	ry = *(*int32)(unsafe.Add(a, uint32(rx)+16))
	jr = *(*int32)(unsafe.Add(a, uint32(ry)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(jr)+12))
	if dy != 0 {
		goto dX
	}
dY:
	js = dy + jq
	rz = 14882
	*(*uint16)(unsafe.Add(a, uint32(js))) = uint16(rz)
	jt = js + 2
	if bm != 0 {
		goto dZ
	}
d0:
	ju = jt + bm
	rA = 31546
	*(*uint16)(unsafe.Add(a, uint32(ju))) = uint16(rA)
	jv = ju + 2
	jw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if jw != 0 {
		goto d1
	}
d2:
	rC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	rD = 125
	*(*uint8)(unsafe.Add(a, uint32(jv+rC))) = uint8(rD)
	goto dL
dM:
	i5 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+111)) = uint8(i5)
	dm = b + 110
	bg = i5 - bf
d3:
	i6 = 10
	i7 = base.I32_div_u_s(bg, i6)
	rj = bg - i7*i6 | 48
	*(*uint8)(unsafe.Add(a, uint32(dm))) = uint8(rj)
	dn = dm - 1
	if 9 < uint32(bg) {
		dm = dn
		bg = i7
		goto d3
	}
	rk = 45
	*(*uint8)(unsafe.Add(a, uint32(dn))) = uint8(rk)
	dp = dn
	goto dO
dP:
	jc = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(jc)
	dq = b + 46
	bk = jc - bj
d4:
	jd = 10
	je = base.I32_div_u_s(bk, jd)
	rn = bk - je*jd | 48
	*(*uint8)(unsafe.Add(a, uint32(dq))) = uint8(rn)
	dr = dq - 1
	if 9 < uint32(bk) {
		dq = dr
		bk = je
		goto d4
	}
	ro = 45
	*(*uint8)(unsafe.Add(a, uint32(dr))) = uint8(ro)
	dt = dr
	goto dR
dS:
	jj = *(*int32)(unsafe.Add(a, uint32(du)+12))
	dv = jj + ji
	rr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(dv) < uint32(rr) {
		jl = dv
		dx = du
		jm = jj
		goto dU
	}
	dw = dv
	goto dT
dV:
	base.MemoryCopy(m, jo, dp, bi)
	goto dW
dX:
	base.MemoryCopy(m, jq, jr+16, dy)
	goto dY
dZ:
	base.MemoryCopy(m, jt, dt, bm)
	goto d0
d1:
	rB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	base.MemoryCopy(m, jv, rB, jw)
	goto d2
n:
	ai = dz
	goto G
dE:
	rF = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(bn) < uint32(rF) {
		goto d5
	}
d6:
	ai = 0
	goto G
d5:
	rG = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	jy = rG + bn<<4
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(jy)+8)))
	if rH != 0 {
		dz = jy
		goto n
	}
	goto d6
d7:
	dz = jx
	goto n
F:
	jC = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	if jC != -1 {
		jB = jC
		goto dF
	}
	goto d7
dG:
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(ai))) = -1
	goto dH
dI:
	dC = 2
	goto dK
z:
	kv = Fn8033(m, l0, e)
	a = m.M
	tC = m.ExcPending
	if tC != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	tD = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if tD != 0 {
		goto j
	}
	kw = *(*int32)(unsafe.Add(a, uint32(y)+20))
	tE = *(*int32)(unsafe.Add(a, uint32(kw)+100))
	if tE != 0 {
		goto j
	}
	tF = *(*int32)(unsafe.Add(a, uint32(kw)+56))
	if tF != 2075 {
		goto j
	}
	tG = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if 1073741823 < uint32(tG) {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(y)+16))
	H = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if H <= 0 {
		bv = H
		goto H
	}
	kx = *(*int32)(unsafe.Add(a, uint32(am)+184))
	if H != 1 {
		goto d8
	}
	kG = H
	kH = w
d9:
	kI = *(*int32)(unsafe.Add(a, uint32(kx+kH<<2)))
	if kI != 0 {
		goto ea
	}
	kK = -1
eb:
	bv = kK + kG
H:
	if bv != 0 {
		goto ec
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ea == 0 {
		goto ed
	}
	lp = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	eb = lp + 4
	un = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(eb) < uint32(un) {
		lr = ea
		ls = lp
		lt = eb
		goto ee
	}
	ec = eb
ef:
	uo = Fn11736(m, l0, ec, 0)
	a = m.M
	up = m.ExcPending
	if up != 0 {
		goto a
	}
	lq = *(*int32)(unsafe.Add(a, uint32(l0)))
	uq = *(*int32)(unsafe.Add(a, uint32(lq)+12))
	lr = lq
	ls = uq
	lt = ec
ee:
	*(*int32)(unsafe.Add(a, uint32(lr+ls)+16)) = 2105227824
	ur = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ur)+12)) = lt
	c = b
	goto b
bo:
	br = 0
	goto B
bq:
	br = 0
	goto B
eg:
	if jR != 7 {
		goto eh
	}
	sd = *(*int32)(unsafe.Add(a, uint32(t)+16))
	l = sd
	goto C
br:
	r7 = *(*int32)(unsafe.Add(a, _consts[4]))
	if r7 == 0 {
		goto eg
	}
	goto bs
eh:
	Fn11796(m, t+16)
	a = m.M
	r9 = m.ExcPending
	if r9 != 0 {
		goto a
	}
	sa = *(*int32)(unsafe.Add(a, uint32(k)+16))
	sb = *(*int32)(unsafe.Add(a, uint32(sa)+4))
	*(*int32)(unsafe.Add(a, uint32(t))) = sb
	Fn8924(m, 0, 2, 8774025, t)
	a = m.M
	sc = m.ExcPending
	if sc != 0 {
		goto a
	}
	l = N
	goto C
bt:
	se = *(*int32)(unsafe.Add(a, _consts[4]))
	if se == 0 {
		goto ei
	}
ej:
	sl = *(*int32)(unsafe.Add(a, uint32(k)))
	jX = sl - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = jX
	if jX == 0 {
		goto ek
	}
	sn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if sn&-1008 != 0 {
		c = b
		goto b
	}
	Fn11207(m, k)
	a = m.M
	so = m.ExcPending
	if so != 0 {
		goto a
	}
	c = b
	goto b
ei:
	dH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dH == 0 {
		goto el
	}
	jS = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	dI = jS + 2
	sf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(dI) < uint32(sf) {
		jU = dI
		jV = jS
		jW = dH
		goto em
	}
	dJ = dI
en:
	sg = Fn11736(m, l0, dJ, 0)
	a = m.M
	sh = m.ExcPending
	if sh != 0 {
		goto a
	}
	jT = *(*int32)(unsafe.Add(a, uint32(l0)))
	si = *(*int32)(unsafe.Add(a, uint32(jT)+12))
	jU = dJ
	jV = si
	jW = jT
em:
	sj = 15182
	*(*uint16)(unsafe.Add(a, uint32(jV+jW)+16)) = uint16(sj)
	sk = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(sk)+12)) = jU
	goto ej
el:
	dJ = 2
	goto en
ek:
	Fn11591(m, k)
	a = m.M
	sm = m.ExcPending
	if sm != 0 {
		goto a
	}
	c = b
	goto b
e:
	O = 0
	goto f
o:
	Fn9438(m, dM)
	a = m.M
	tl = m.ExcPending
	if tl != 0 {
		goto a
	}
	goto e
bu:
	st = *(*int32)(unsafe.Add(a, uint32(l)+16))
	F = st
	jZ = jY
eo:
	su = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if su&4 != 0 {
		goto ep
	}
	j0 = F + 24
	sv = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if sv != 12 {
		dK = j0
		ak = F
		goto I
	}
	sw = *(*int32)(unsafe.Add(a, uint32(F)))
	dK = j0
	ak = sw
I:
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+8)))
	switch j1 {
	case 0:
		goto c
	default:
		bt = ak
		j3 = j1
	case 10:
		goto eq
	}
er:
	if j3&255 == 6 {
		goto J
	}
	sy = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = sy
	Fn8924(m, 0, 2, 8774025, u+-48)
	a = m.M
	sz = m.ExcPending
	if sz != 0 {
		goto a
	}
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+8)))
	if sA == 6 {
		goto J
	}
	g = Fn11646(m, bt)
	a = m.M
	sB = m.ExcPending
	if sB != 0 {
		goto a
	}
	sC = Fn8044(m, u+-44, v, g, g, x)
	a = m.M
	sD = m.ExcPending
	if sD != 0 {
		goto a
	}
	if sC == 0 {
		goto es
	}
	sG = *(*int32)(unsafe.Add(a, _consts[4]))
	if sG != 0 {
		goto et
	}
	d = g
	G = g
eu:
	j6 = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	j7 = 16
	sK = *(*int32)(unsafe.Add(a, uint32(j6)+12))
	j8 = G + j7
	sL = *(*int32)(unsafe.Add(a, uint32(G)+12))
	sM = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	n = Fn9851(m, j6+j7, sK, j8, sL, base.B2i32(sM == 1))
	a = m.M
	sN = m.ExcPending
	if sN != 0 {
		goto a
	}
	sO = Fn8044(m, u+-44, v, n, G, x)
	a = m.M
	sP = m.ExcPending
	if sP != 0 {
		goto a
	}
	if sO != 0 {
		goto ev
	}
	if d == 0 {
		goto p
	}
	sQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if sQ&64 != 0 {
		goto p
	}
	sR = *(*int32)(unsafe.Add(a, uint32(d)))
	j9 = sR - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j9
	if j9 != 0 {
		goto p
	}
	Fn9438(m, d)
	a = m.M
	sS = m.ExcPending
	if sS != 0 {
		goto a
	}
p:
	ka = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ka&64 != 0 {
		goto c
	}
	sT = *(*int32)(unsafe.Add(a, uint32(n)))
	kb = sT - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = kb
	if kb != 0 {
		goto c
	}
	if ka&128 == 0 {
		goto ew
	}
	Fn27978(m, n)
	a = m.M
c:
	kr = jZ - 1
	if kr != 0 {
		F = dK
		jZ = kr
		goto eo
	}
	goto bv
ep:
	dK = F + 16
	ak = F
	goto I
eq:
	j2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(j2)+16)))
	bt = j2 + 8
	j3 = sx
	goto er
K:
	Fn9438(m, kq)
	a = m.M
	tk = m.ExcPending
	if tk != 0 {
		goto a
	}
	goto c
ev:
	kd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if kd&64 != 0 {
		goto q
	}
	sX = *(*int32)(unsafe.Add(a, uint32(n)))
	ke = sX - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ke
	if ke != 0 {
		goto q
	}
	if kd&128 != 0 {
		goto ex
	}
	Fn9438(m, n)
	a = m.M
	sY = m.ExcPending
	if sY != 0 {
		goto a
	}
q:
	sZ = *(*int32)(unsafe.Add(a, _consts[4]))
	if sZ != 0 {
		goto ey
	}
	kh = 1
	s2 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	s3 = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	o = Fn9851(m, 9226329, kh, j8, s2, base.B2i32(s3 == kh))
	a = m.M
	s4 = m.ExcPending
	if s4 != 0 {
		goto a
	}
	s5 = Fn8044(m, u+-44, v, o, G, x)
	a = m.M
	s6 = m.ExcPending
	if s6 != 0 {
		goto a
	}
	if s5 == 0 {
		goto ez
	}
	kl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if kl&64 != 0 {
		goto r
	}
	tc = *(*int32)(unsafe.Add(a, uint32(o)))
	km = tc - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = km
	if km != 0 {
		goto r
	}
	if kl&128 != 0 {
		goto eA
	}
	Fn9438(m, o)
	a = m.M
	td = m.ExcPending
	if td != 0 {
		goto a
	}
r:
	te = *(*int32)(unsafe.Add(a, _consts[4]))
	if te != 0 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = G
	Fn8924(m, 0, 2, 8439702, E)
	a = m.M
	th = m.ExcPending
	if th != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	ti = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ti&64 != 0 {
		goto c
	}
	tj = *(*int32)(unsafe.Add(a, uint32(d)))
	kp = tj - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = kp
	if kp != 0 {
		goto c
	}
	kq = d
	goto K
ew:
	Fn9438(m, n)
	a = m.M
	sW = m.ExcPending
	if sW != 0 {
		goto a
	}
	goto c
et:
	if g == 0 {
		goto e
	}
	sU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if sU&64 != 0 {
		goto e
	}
	sV = *(*int32)(unsafe.Add(a, uint32(g)))
	kc = sV - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = kc
	if kc != 0 {
		O = 0
		goto f
	}
	dM = g
	goto o
J:
	dL = *(*int32)(unsafe.Add(a, uint32(bt)))
	sH = Fn8044(m, u+-44, v, dL, dL, x)
	a = m.M
	sI = m.ExcPending
	if sI != 0 {
		goto a
	}
	if sH == 0 {
		goto c
	}
	j5 = 0
	sJ = *(*int32)(unsafe.Add(a, _consts[4]))
	if sJ != 0 {
		O = j5
		goto f
	}
	d = j5
	G = dL
	goto eu
es:
	if g == 0 {
		goto c
	}
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if sE&64 != 0 {
		goto c
	}
	sF = *(*int32)(unsafe.Add(a, uint32(g)))
	j4 = sF - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = j4
	if j4 == 0 {
		kq = g
		goto K
	}
	goto c
ex:
	Fn27978(m, n)
	a = m.M
	goto q
ey:
	if d == 0 {
		goto e
	}
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if s0&64 != 0 {
		goto e
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(d)))
	kf = s1 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = kf
	kg = 0
	if kf == kg {
		dM = d
		goto o
	}
	O = kg
	goto f
ez:
	if d == 0 {
		goto s
	}
	s7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if s7&64 != 0 {
		goto s
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(d)))
	ki = s8 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ki
	if ki != 0 {
		goto s
	}
	Fn9438(m, d)
	a = m.M
	s9 = m.ExcPending
	if s9 != 0 {
		goto a
	}
s:
	kj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if kj&64 != 0 {
		goto c
	}
	ta = *(*int32)(unsafe.Add(a, uint32(o)))
	kk = ta - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = kk
	if kk != 0 {
		goto c
	}
	if kj&128 != 0 {
		goto eC
	}
	Fn9438(m, o)
	a = m.M
	tb = m.ExcPending
	if tb != 0 {
		goto a
	}
	goto c
eC:
	Fn27978(m, o)
	a = m.M
	goto c
eA:
	Fn27978(m, o)
	a = m.M
	goto r
eB:
	if d == 0 {
		goto e
	}
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if tf&64 != 0 {
		goto e
	}
	tg = *(*int32)(unsafe.Add(a, uint32(d)))
	kn = tg - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = kn
	ko = 0
	if kn == ko {
		dM = d
		goto o
	}
	O = ko
	goto f
bw:
	tp = Fn8033(m, l0, x)
	a = m.M
	tq = m.ExcPending
	if tq != 0 {
		goto a
	}
	tr = *(*int32)(unsafe.Add(a, uint32(E)+44))
	ts = *(*int32)(unsafe.Add(a, uint32(E)+20))
	Fn8034(m, l0, x, u+-44, tr, 0, l2, base.B2i32(1 < uint32(ts)))
	a = m.M
	tt = m.ExcPending
	if tt != 0 {
		goto a
	}
	goto bx
by:
	Fn11591(m, al)
	a = m.M
	tz = m.ExcPending
	if tz != 0 {
		goto a
	}
	c = b
	goto b
j:
	j = Fn11588(m, e, 2)
	a = m.M
	us = m.ExcPending
	if us != 0 {
		goto a
	}
	lu = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if lu&32 != 0 {
		goto eD
	}
	lv = 25636192
	if lv == j {
		goto eE
	}
	uv = *(*int32)(unsafe.Add(a, uint32(j)+24))
	lw = uv
eF:
	bD = lw
L:
	uw = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn8034(m, l0, e, j, bD-kv&base.B2i32(bD != 0), kv, l2, base.B2i32(1 < uint32(uw)))
	a = m.M
	ux = m.ExcPending
	if ux != 0 {
		goto a
	}
	uy = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if uy&64 != 0 {
		c = b
		goto b
	}
	uz = *(*int32)(unsafe.Add(a, uint32(j)))
	lx = uz - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = lx
	if lx != 0 {
		c = b
		goto b
	}
	Fn11314(m, j)
	a = m.M
	uA = m.ExcPending
	if uA != 0 {
		goto a
	}
	c = b
	goto b
d8:
	ky = H
	bu = kx
	kz = w
eG:
	kA = *(*int32)(unsafe.Add(a, uint32(bu)))
	if kA != 0 {
		goto eH
	}
	kC = -1
eI:
	kD = *(*int32)(unsafe.Add(a, uint32(bu+4)))
	if kD != 0 {
		goto eJ
	}
	kF = -1
eK:
	dN = kC + ky + kF
	dO = kz + 2
	if H&2147483646 != dO {
		ky = dN
		bu = bu + 8
		kz = dO
		goto eG
	}
	if H&1 == 0 {
		bv = dN
		goto H
	}
	kG = dN
	kH = dO
	goto d9
eH:
	tH = *(*int32)(unsafe.Add(a, uint32(kA)))
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(y+tH)+8)))
	if tI != 0 {
		goto eL
	}
	kB = -1
eM:
	kC = kB
	goto eI
eL:
	kB = 0
	goto eM
eJ:
	tJ = *(*int32)(unsafe.Add(a, uint32(kD)))
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(y+tJ)+8)))
	if tK != 0 {
		goto eN
	}
	kE = -1
eO:
	kF = kE
	goto eK
eN:
	kE = 0
	goto eO
ea:
	tL = *(*int32)(unsafe.Add(a, uint32(kI)))
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(y+tL)+8)))
	if tM != 0 {
		goto eP
	}
	kJ = -1
eQ:
	kK = kJ
	goto eb
eP:
	kJ = 0
	goto eQ
ec:
	kL = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+111)) = uint8(kL)
	bw = bv
	dP = kL
eR:
	kM = 10
	kN = base.I32_div_u_s(bw, kM)
	tN = bw - kN*kM | 48
	*(*uint8)(unsafe.Add(a, uint32(dP+b+110))) = uint8(tN)
	bx = dP - 1
	if 9 < uint32(bw) {
		bw = kN
		dP = bx
		goto eR
	}
	kO = 0
	dQ = kO - bx
	dR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dR == kO {
		goto eS
	}
	kP = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	dS = kP - bx
	tO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(dS) < uint32(tO) {
		kR = dR
		by = dS
		kS = kP
		goto eT
	}
	dT = dS
eU:
	tP = Fn11736(m, l0, dT, 0)
	a = m.M
	tQ = m.ExcPending
	if tQ != 0 {
		goto a
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	tR = *(*int32)(unsafe.Add(a, uint32(kQ)+12))
	kR = kQ
	by = dT
	kS = tR
eT:
	if dQ != 0 {
		goto eV
	}
eW:
	kT = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(kT)+12)) = by
	dU = by + 2
	tS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(tS) <= uint32(dU) {
		goto eX
	}
	kV = kT
	kW = by
eY:
	tW = 31546
	*(*uint16)(unsafe.Add(a, uint32(kV+kW)+16)) = uint16(tW)
	kX = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(kX)+12)) = dU
	kY = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if kY <= 0 {
		d6 = kX
		goto M
	}
	kZ = 0
	dV = kZ
	k0 = kZ
	dW = kY
eZ:
	tX = *(*int32)(unsafe.Add(a, uint32(am)+184))
	dX = *(*int32)(unsafe.Add(a, uint32(tX+dV)))
	if dX == 0 {
		bC = dW
		goto N
	}
	tY = *(*int32)(unsafe.Add(a, uint32(dX)))
	an = y + tY
	tZ = int32(*(*uint8)(unsafe.Add(a, uint32(an)+8)))
	if tZ == 0 {
		bC = dW
		goto N
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(dX)+8))
	I = *(*int32)(unsafe.Add(a, uint32(k1)+12))
	t0 = m.G0
	P = t0 - 32
	m.G0 = P
	k2 = P + 31
	if I < 0 {
		goto e0
	}
	t3 = 0
	*(*uint8)(unsafe.Add(a, uint32(P)+31)) = uint8(t3)
	bA = I
	k6 = k2
e1:
	d0 = k6 - 1
	k7 = 10
	k8 = base.I32_div_u_s(bA, k7)
	t4 = bA - k8*k7 | 48
	*(*uint8)(unsafe.Add(a, uint32(d0))) = uint8(t4)
	if 9 < uint32(bA) {
		bA = k8
		k6 = d0
		goto e1
	}
	d1 = d0
e2:
	bB = k2 - d1
	k9 = I + bB + 6
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d2 != 0 {
		goto e3
	}
	d4 = k9
e4:
	t6 = Fn11736(m, l0, d4, 0)
	a = m.M
	t7 = m.ExcPending
	if t7 != 0 {
		goto a
	}
	lb = *(*int32)(unsafe.Add(a, uint32(l0)))
	t8 = *(*int32)(unsafe.Add(a, uint32(lb)+12))
	d5 = lb
	lc = d4
	ld = t8
e5:
	*(*int32)(unsafe.Add(a, uint32(d5)+12)) = lc
	le = d5 + ld
	t9 = 14963
	*(*uint16)(unsafe.Add(a, uint32(le)+16)) = uint16(t9)
	lf = le + 18
	if bB != 0 {
		goto e6
	}
e7:
	lg = lf + bB
	ua = 8762
	*(*uint16)(unsafe.Add(a, uint32(lg))) = uint16(ua)
	lh = lg + 2
	if I != 0 {
		goto e8
	}
e9:
	ub = 15138
	*(*uint16)(unsafe.Add(a, uint32(lh+I))) = uint16(ub)
	m.G0 = P + 32
	uc = int32(*(*uint8)(unsafe.Add(a, uint32(an)+8)))
	if uc == 10 {
		goto fa
	}
	lk = an
fb:
	ll = 0
	Fn8031(m, l0, lk, l2, ll, ll)
	a = m.M
	ue = m.ExcPending
	if ue != 0 {
		goto a
	}
	uf = *(*int32)(unsafe.Add(a, uint32(am)+24))
	bC = uf
N:
	lm = k0 + 1
	if lm < bC {
		dV = dV + 4
		k0 = lm
		dW = bC
		goto eZ
	}
	ln = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ln != 0 {
		d6 = ln
		goto M
	}
	d8 = 1
fc:
	ui = Fn11736(m, l0, d8, 0)
	a = m.M
	uj = m.ExcPending
	if uj != 0 {
		goto a
	}
	uk = *(*int32)(unsafe.Add(a, uint32(l0)))
	lo = uk
	d9 = d8
fd:
	ul = 125
	*(*uint8)(unsafe.Add(a, uint32(lo+d9+15))) = uint8(ul)
	um = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(um)+12)) = d9
	c = b
	goto b
eS:
	dT = dQ
	goto eU
eV:
	base.MemoryCopy(m, kR+kS+16, bx+b+111, dQ)
	goto eW
eX:
	tT = Fn11736(m, l0, dU, 0)
	a = m.M
	tU = m.ExcPending
	if tU != 0 {
		goto a
	}
	kU = *(*int32)(unsafe.Add(a, uint32(l0)))
	tV = *(*int32)(unsafe.Add(a, uint32(kU)+12))
	kV = kU
	kW = tV
	goto eY
M:
	ug = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	d7 = ug + 1
	uh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(d7) < uint32(uh) {
		lo = d6
		d9 = d7
		goto fd
	}
	d8 = d7
	goto fc
e0:
	k3 = 0
	*(*uint8)(unsafe.Add(a, uint32(P)+31)) = uint8(k3)
	bz = k3 - I
	dY = P + 30
fe:
	k4 = 10
	k5 = base.I32_div_u_s(bz, k4)
	t1 = bz - k5*k4 | 48
	*(*uint8)(unsafe.Add(a, uint32(dY))) = uint8(t1)
	dZ = dY - 1
	if 9 < uint32(bz) {
		bz = k5
		dY = dZ
		goto fe
	}
	t2 = 45
	*(*uint8)(unsafe.Add(a, uint32(dZ))) = uint8(t2)
	d1 = dZ
	goto e2
e3:
	la = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	d3 = la + k9
	t5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(d3) < uint32(t5) {
		d5 = d2
		lc = d3
		ld = la
		goto e5
	}
	d4 = d3
	goto e4
e6:
	base.MemoryCopy(m, lf, d1, bB)
	goto e7
e8:
	base.MemoryCopy(m, lh, k1+16, I)
	goto e9
fa:
	li = *(*int32)(unsafe.Add(a, uint32(an)))
	ud = *(*int32)(unsafe.Add(a, uint32(li)))
	if ud == 1 {
		goto ff
	}
	lj = an
fg:
	lk = lj
	goto fb
ff:
	lj = li + 8
	goto fg
ed:
	ec = 4
	goto ef
eD:
	ed = Fn11272(m, j)
	a = m.M
	ut = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if ed != ut {
		lw = ed
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = lu & -33
	bD = ed
	goto L
eE:
	uu = Fn11272(m, lv)
	a = m.M
	bD = uu
	goto L
aI:
	eg = 2
	goto aK
aL:
	uJ = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = uJ + 1
	goto aM
aN:
	ei = Fn11272(m, f)
	a = m.M
	uK = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if ei != uK {
		lG = ei
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = lE & -33
	ej = ei
	goto v
aO:
	uL = Fn11272(m, lF)
	a = m.M
	ej = uL
	goto v
aQ:
	Fn11795(m, f)
	a = m.M
	uP = m.ExcPending
	if uP != 0 {
		goto a
	}
	c = b
	goto b
ac:
	em = 4
	goto ae
}
func Fn8034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var k, bi, c, l, y, ah, ai, bj, n, aj, z, A, ak, B, bk, C int32
	var bl, bm, al, bn, am, o, an, ao, p, bo, bp, bq, ap, br, aq, ar int32
	var bs, D, as, at, q, bt, f, au, d, av, g, bu, aw, ax, ay, bv int32
	var bw, e, h, b, E, F, bx, az, by, i, aA, aB, r, G, aC, aD int32
	var bz, H, bA, aE, s, I, aF, aG, bB, J, bC, bD, t, aH, K, aI int32
	var aJ, bE, L, u, aK, N, aL, O, bF, P, bG, bH, aM, bI, Q, aN int32
	var aO, aP, bJ, aQ, bK, R, aR, bL, v, aS, S, aT, aU, bM, T, j int32
	var aV, w, aW, U, aX, V, bN, W, bO, bP, aY, bQ, X, aZ, a0, a1 int32
	var bR, a2, a3, bS, a4, bT, a5, a6, bU, Y, bV, Z, a7, bW, bX, bY int32
	var bZ, b0, aa, a8, ab, b1, ac, b2, b3, a9, b4, ba, bb, bc, b5, b6 int32
	var b7, x, bd, be, ad, b8, bf, bg, ae, b9, af, ca, cb, cc, ag, bh int32
	var cd, ce int32
	var cf, cg, ch, ci int64
	_, _, _, _, _, _, _ = bl, bp, bG, bO, bZ, b2, ca
	k = 0
	bi = m.G0
	c = bi - 32
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(k)
	l = l3
	y = k
g:
	ah = 10
	ai = base.I32_div_u_s(l, ah)
	bj = l - ai*ah | 48
	*(*uint8)(unsafe.Add(a, uint32(y+c+30))) = uint8(bj)
	n = y - 1
	if 9 < uint32(l) {
		l = ai
		y = n
		goto g
	}
	aj = 0
	z = aj - n
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A == aj {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = ak - n
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(B) < uint32(bk) {
		am = A
		o = B
		an = ak
		goto i
	}
	C = B
j:
	bl = Fn11736(m, l0, C, 0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	bn = *(*int32)(unsafe.Add(a, uint32(al)+12))
	am = al
	o = C
	an = bn
i:
	if z != 0 {
		goto k
	}
l:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = o
	p = o + 2
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bo) <= uint32(p) {
		goto m
	}
	aq = ao
	ar = o
n:
	bs = 31546
	*(*uint16)(unsafe.Add(a, uint32(aq+ar)+16)) = uint16(bs)
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = p
	if l3 != 0 {
		goto o
	}
	bf = D
	bg = p
p:
	ae = bg + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ae) < uint32(b9) {
		ag = ae
		bh = bf
		goto q
	}
	af = ae
r:
	ca = Fn11736(m, l0, af, 0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = af
	bh = cc
q:
	cd = 125
	*(*uint8)(unsafe.Add(a, uint32(ag+bh+15))) = uint8(cd)
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = ag
	m.G0 = c + 32
	return
h:
	C = z
	goto j
a:
	return
k:
	base.MemoryCopy(m, am+an+16, n+c+31, z)
	goto l
m:
	bp = Fn11736(m, l0, p, 0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	br = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = ap
	ar = br
	goto n
o:
	as = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if as == 0 {
		ad = D
		goto d
	}
	at = c + 30
	q = c + 31
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	f = l4
	au = k
	d = bt
	av = as
	g = k
s:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if bu&4 != 0 {
		goto t
	}
	aw = d + 24
	ax = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bv != 12 {
		e = d
		h = ay
		b = ax
		E = aw
		F = g
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	e = bw
	h = ay
	b = ax
	E = aw
	F = g
e:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bx == 0 {
		x = f
		goto b
	}
	if f&1 != 0 {
		goto u
	}
	if b == 0 {
		goto v
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = by
w:
	aA = b + 16
	if 0 <= i {
		R = i
		aR = aA
		goto f
	}
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(aB)
	r = aB - i
	G = at
x:
	aC = 10
	aD = base.I32_div_u_s(r, aC)
	bz = r - aD*aC | 48
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(bz)
	H = G - 1
	if 9 < uint32(r) {
		r = aD
		G = H
		goto x
	}
	bA = 45
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(bA)
	T = H
	j = i
	aV = aA
y:
	w = q - T
	aW = j + w + 6
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if U != 0 {
		goto z
	}
	W = aW
A:
	bO = Fn11736(m, l0, W, 0)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	X = aY
	aZ = W
	a0 = bQ
B:
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aZ
	a1 = X + a0
	bR = 14963
	*(*uint16)(unsafe.Add(a, uint32(a1)+16)) = uint16(bR)
	a2 = a1 + 18
	if w != 0 {
		goto C
	}
D:
	a3 = a2 + w
	bS = 8762
	*(*uint16)(unsafe.Add(a, uint32(a3))) = uint16(bS)
	a4 = a3 + 2
	if j != 0 {
		goto E
	}
F:
	bT = 15138
	*(*uint16)(unsafe.Add(a, uint32(a4+j))) = uint16(bT)
G:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if a5 == 10 {
		goto H
	}
	Z = e
	a7 = a5
I:
	if a7&255 != 7 {
		goto c
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bW != 7 {
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, uint32(Z)))
	bY = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bX != bY {
		goto c
	}
	bZ = Fn8032(m, l5, l1, l6)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aa == 0 {
		goto J
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = a8 + 2
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ab) < uint32(b1) {
		ba = aa
		bb = ab
		bc = a8
		goto K
	}
	ac = ab
L:
	b2 = Fn11736(m, l0, ac, 0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b4 = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ba = a9
	bb = ac
	bc = b4
K:
	b5 = 15182
	*(*uint16)(unsafe.Add(a, uint32(ba+bc)+16)) = uint16(b5)
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = bb
	x = f
b:
	bd = av - 1
	if bd != 0 {
		f = x
		au = b
		d = E
		av = bd
		g = F
		goto s
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	if be != 0 {
		ad = be
		goto d
	}
	af = 1
	goto r
d:
	b8 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	bf = ad
	bg = b8
	goto p
t:
	e = d
	h = g
	b = au
	E = d + 16
	F = g + 1
	goto e
f:
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(bL)
	v = R
	aS = q
M:
	S = aS - 1
	aT = 10
	aU = base.I32_div_u_s(v, aT)
	bM = v - aU*aT | 48
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(bM)
	if 9 < uint32(v) {
		v = aU
		aS = S
		goto M
	}
	T = S
	j = R
	aV = aR
	goto y
N:
	R = 27
	aR = b + 16
	goto f
v:
	if h < 0 {
		goto O
	}
	bD = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(bD)
	t = h
	aH = q
P:
	K = aH - 1
	aI = 10
	aJ = base.I32_div_u_s(t, aI)
	bE = t - aJ*aI | 48
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(bE)
	if 9 < uint32(t) {
		t = aJ
		aH = K
		goto P
	}
	L = K
Q:
	u = q - L
	aK = u + 3
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N != 0 {
		goto R
	}
	P = aK
S:
	bG = Fn11736(m, l0, P, 0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	bI = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	Q = aM
	aN = P
	aO = bI
T:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aN
	aP = Q + aO
	bJ = 14953
	*(*uint16)(unsafe.Add(a, uint32(aP)+16)) = uint16(bJ)
	aQ = aP + 18
	if u != 0 {
		goto U
	}
V:
	bK = 59
	*(*uint8)(unsafe.Add(a, uint32(aQ+u))) = uint8(bK)
	goto G
u:
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if az != 27 {
		i = az
		goto w
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+16))
	cg = *(*int64)(unsafe.Add(a, uint32(b+24)))
	ch = *(*int64)(unsafe.Add(a, uint32(b+32)))
	ci = *(*int64)(unsafe.Add(a, uint32(b+35)))
	if cf^7946987815887200095|(cg^7310579611546251107)|(ch^5647359397138809695|(ci^7308604759528928097)) != 0 {
		goto N
	}
	x = 0
	goto b
O:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(aE)
	s = aE - h
	I = at
W:
	aF = 10
	aG = base.I32_div_u_s(s, aF)
	bB = s - aG*aF | 48
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(bB)
	J = I - 1
	if 9 < uint32(s) {
		s = aG
		I = J
		goto W
	}
	bC = 45
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(bC)
	L = J
	goto Q
R:
	aL = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = aL + aK
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(O) < uint32(bF) {
		Q = N
		aN = O
		aO = aL
		goto T
	}
	P = O
	goto S
U:
	base.MemoryCopy(m, aQ, L, u)
	goto V
z:
	aX = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = aX + aW
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(V) < uint32(bN) {
		X = U
		aZ = V
		a0 = aX
		goto B
	}
	W = V
	goto A
C:
	base.MemoryCopy(m, a2, T, w)
	goto D
E:
	base.MemoryCopy(m, a4, aV, j)
	goto F
c:
	Fn8031(m, l0, Z, l5, l6, 0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	x = f
	goto b
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	bU = *(*int32)(unsafe.Add(a, uint32(a6)))
	if bU == 1 {
		goto X
	}
	Y = e
Y:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	Z = Y
	a7 = bV
	goto I
X:
	Y = a6 + 8
	goto Y
J:
	ac = 2
	goto L
}
func Fn9374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, aR, lU, lV, lW, lX, dP, lY, dQ, dR, lZ, aS, l6, l7, l8, l9 int32
	var dS, ma, dT, dU, mb, mc, md, me, mf, bJ, mg, mh, bK, dV, dW, dX int32
	var mi, mj, ad, mk, ml, mm, mn, bL, mo, mp, bM, dY, dZ, d0, mq, mr int32
	var Q, ms, mt, mu, mv, bN, mw, mx, bO, d1, d2, d3, my, mz, ae, mA int32
	var mB, mC, mD, bP, mE, mF, bQ, d4, d5, d6, mG, mH, R, mI, mJ, mK int32
	var mL, d7, mM, d8, d9, ea, mN, mO, mP, mQ, mR, mS, eb, mT, ec, ed int32
	var ee, mU, mV, ef, mW, eg, mX, mY, mZ, m0, eh, m1, ei, ej, ek, m2 int32
	var m3, m4, m5, m6, m7, el, m8, em, en, eo, m9, na, ep, aT, nb, nc int32
	var nd, ne, eq, nf, er, es, ng, aU, nh, ni, nj, nk, et, nl, eu, ev int32
	var nm, nn, no, np, nq, bR, nr, ns, bS, ew, ex, ey, nt, nu, af, nv int32
	var nw, nx, ny, bT, nz, nA, bU, ez, eA, eB, nB, nC, S, nD, nE, nF int32
	var nG, bV, nH, nI, bW, eC, eD, eE, nJ, nK, ag, nL, nM, nN, nO, bX int32
	var nP, nQ, bY, eF, eG, eH, nR, nS, T, nT, nU, nV, nW, eI, nX, eJ int32
	var eK, eL, nY, nZ, n0, n1, n2, n3, eM, n4, eN, eO, eP, n5, n6, eQ int32
	var n7, eR, n8, n9, oa, ob, eS, oc, eT, eU, eV, od, oe, of, og, oh int32
	var oi, eW, oj, eX, eY, eZ, ok, ol, e0, aV, om, on, oo, op, e1, oq int32
	var e2, e3, or, aW, os, ot, ou, ov, e4, ow, e5, e6, ox, oy, oz, oA int32
	var oB, bZ, oC, oD, b0, e7, e8, e9, oE, oF, aJ, oG, oH, oI, oJ, b1 int32
	var oK, oL, b2, fa, fb, fc, oM, oN, aK, oO, oP, oQ, oR, b3, oS, oT int32
	var b4, fd, fe, ff, oU, oV, aL, oW, oX, oY, oZ, b5, o0, o1, b6, fg int32
	var fh, fi, o2, o3, aM, o4, o5, o6, o7, fj, o8, fk, fl, fm, o9, pa int32
	var pb, pc, pd, pe, fn, pf, fo, fp, fq, pg, ph, pi, pj, pk, pl, fr int32
	var pm, fs, ft, fu, pn, po, b7, fv, pp, pq, pr, ps, fw, pt, fx, fy int32
	var fz, pu, pv, fA, b8, aN, pw, b9, px, ca, py, pz, aX, aY, cb, aZ int32
	var a0, cc, fB, cd, ce, fC, a1, pA, pB, pC, pD, fD, pE, fE, fF, pF int32
	var a2, pG, pH, pI, pJ, fG, pK, fH, fI, pL, pM, pN, pO, pP, cf, pQ int32
	var pR, cg, fJ, fK, fL, pS, pT, U, pU, pV, pW, pX, ch, pY, pZ, ci int32
	var fM, fN, fO, p0, p1, V, p2, p3, p4, p5, cj, p6, p7, ck, fP, fQ int32
	var fR, p8, p9, aa, qa, qb, qc, qd, cl, qe, qf, cm, fS, fT, fU, qg int32
	var qh, O, qi, qj, qk, ql, fV, qm, fW, fX, fY, qn, qo, qp, qq, qr int32
	var qs, fZ, qt, f0, f1, f2, qu, qv, qw, qx, qy, qz, f3, qA, f4, f5 int32
	var f6, qB, qC, qD, qE, qF, qG, f7, qH, f8, f9, ga, qI, qJ, gb, qK int32
	var ar, as, cn, at, au, co, cp, gc, bl, gd, bm, cq, ge, bn, gf, bo int32
	var cr, cs, gg, ct, cu, cv, cw, cx, cy, gh, a3, qL, qM, qN, qO, gi int32
	var qP, gj, gk, qQ, a4, qR, qS, qT, qU, gl, qV, gm, gn, qW, qX, qY int32
	var qZ, q0, gp, q1, gq, gr, gs, q2, q3, q4, q5, q6, q7, gt, q8, gu int32
	var gv, gw, q9, ra, rb, rc, rd, re, gx, rf, gy, gz, gA, rg, rh, ri int32
	var rj, rk, rl, gB, rm, gC, gD, gE, rn, ro, a5, rp, rq, rr, rs, gF int32
	var rt, gG, gH, ru, a6, rv, rw, rx, ry, gI, rz, gJ, gK, rA, rB, rC int32
	var rD, rE, gL, rF, gM, gN, gO, rG, rH, rI, rJ, rK, rL, gP, rM, gQ int32
	var gR, gS, rN, rO, rP, rQ, rR, rS, gT, rT, gU, gV, gW, rU, rV, rW int32
	var rX, rY, rZ, gX, r0, gY, gZ, g0, r1, r2, a7, r3, r4, r5, r6, g1 int32
	var r7, g2, g3, r8, a8, r9, sa, sb, sc, g4, sd, g5, g6, se, sf, sg int32
	var sh, si, g7, sj, g8, g9, ha, sk, sl, sm, sn, so, sp, hb, sq, hc int32
	var hd, he, sr, ss, st, su, sv, sw, hf, sx, hg, hh, hi, sy, sz, sA int32
	var sB, sC, sD, hj, sE, hk, hl, hm, sF, sG, a9, sH, sI, sJ, sK, hn int32
	var sL, ho, hp, sM, ba, sN, sO, sP, sQ, hq, sR, hr, hs, sS, sT, sU int32
	var sV, sW, ht, sX, hu, hv, hw, sY, sZ, s0, s1, s2, s3, hx, s4, hy int32
	var hz, hA, s5, s6, s7, s8, s9, ta, hB, tb, hC, hD, hE, tc, td, te int32
	var tf, tg, th, hF, ti, hG, hH, hI, tj, tk, bb, tl, tm, tn, to, hJ int32
	var tp, hK, hL, tq, bc, tr, ts, tt, tu, hM, tv, hN, hO, tw, tx, ty int32
	var tz, tA, hP, tB, hQ, hR, hS, tC, tD, tE, tF, tG, tH, hT, tI, hU int32
	var hV, hW, tJ, tK, tL, tM, tN, tO, hX, tP, hY, hZ, h0, tQ, tR, tS int32
	var tT, tU, tV, h1, tW, h2, h3, h4, tX, tY, tZ, t0, t1, t2, cz, t3 int32
	var t4, cA, h5, h6, h7, t5, t6, i, t7, t8, t9, ua, cB, ub, uc, cC int32
	var h8, h9, ia, ud, ue, h, uf, ug, uh, ui, cD, uj, uk, cE, ib, ic int32
	var id, ul, um, d, un, uo, up, uq, cF, ur, J, ie, av, ig, ih, ii int32
	var bp, ij, ik, il, im, cG, cH, cI, in, aO, io, ip, iq, ir, is, it int32
	var w, x, iu, y, j, iv, iw, ix, iy, iz, iA, iB, iC, aw, iD, bq int32
	var iE, iF, iG, o, iH, iI, iJ, iK, ax, iL, br, iM, iN, iO, ah, ai int32
	var p, iP, iQ, bd, cJ, iR, iS, iT, us, ut, I, iU, ay, iV, iW, iX int32
	var bs, iY, iZ, i0, i1, cK, cL, cM, i2, aP, i3, i4, i5, i6, i7, i8 int32
	var z, A, i9, B, k, ja, jb, jc, jd, je, jf, jg, jh, az, ji, bt int32
	var jj, jk, jl, q, jm, jn, jo, jp, aA, jq, bu, jr, js, jt, aj, ak int32
	var r, ju, jv, be, uu, uv, uw, ux, cN, uy, uz, cO, jw, jx, jy, uA int32
	var uB, f, uC, uD, uE, uF, cP, uG, uH, cQ, jz, jA, jB, uI, uJ, e int32
	var uK, uL, uM, uN, cR, uO, uP, cS, jC, jD, jE, uQ, uR, g, uS, uT int32
	var uU, uV, cT, uW, L, jF, al, jG, jH, jI, jJ, jK, jL, jM, aB, jN int32
	var jO, jP, bv, jQ, jR, jS, jT, cU, cV, cW, jU, jV, jW, am, jX, bf int32
	var jY, jZ, j0, C, j1, s, j2, j3, j4, an, j5, bg, j6, j7, cX, bw int32
	var bx, D, j8, t, cY, j9, cZ, c0, E, ka, l, kb, kc, ab, c1, kd int32
	var ke, kf, uX, uY, K, kg, ao, kh, ki, kj, kk, kl, km, kn, aC, ko int32
	var kp, kq, by, kr, ks, kt, ku, c2, c3, c4, kv, kw, kx, ap, ky, bh int32
	var kz, kA, kB, F, kC, u, kD, kE, kF, aq, kG, bi, kH, kI, c5, bz int32
	var bA, G, kJ, v, c6, kK, c7, c8, H, kL, n, kM, kN, ac, uZ, u0 int32
	var u1, u2, c9, u3, u4, da, kO, kP, kQ, u5, u6, aD, u7, u8, u9, va int32
	var db, vb, vc, dc, kR, kS, kT, vd, ve, aE, vf, vg, vh, vi, dd, vj int32
	var vk, de, kU, kV, kW, vl, vm, aF, vn, vo, vp, vq, df, vr, vs, dg int32
	var kX, kY, kZ, vt, vu, aG, k0, dh, di, bB, k1, dj, dk, bC, dl, bD int32
	var bE, dm, k2, dn, do, k3, vv, vw, vx, vy, dp, vz, vA, dq, k4, k5 int32
	var k6, vB, vC, W, vD, vE, vF, vG, dr, vH, vI, ds, k7, k8, k9, vJ int32
	var vK, aH, vL, vM, vN, vO, dt, vP, vQ, du, la, lb, lc, vR, vS, X int32
	var vT, vU, vV, vW, dv, vX, ld, le, lf, vY, lg, bF, lh, aI, li, lj int32
	var bj, bk, lk, dw, bG, dx, bH, dy, ll, dz, dA, lm, vZ, v0, v1, v2 int32
	var dB, v3, v4, dC, ln, lo, lp, v5, v6, Y, v7, v8, v9, wa, dD, wb int32
	var wc, dE, lq, lr, ls, wd, we, Z, wf, wg, wh, wi, dF, wj, wk, dG int32
	var lt, lu, lv, wl, wm, N, wn, wo, wp, wq, dH, wr, ws, dI, lw, lx int32
	var ly, wt, wu, P, lz, lA, lB, lC, lD, dJ, lE, lF, bI, dK, lG, lH int32
	var lI, lJ, lK, lL, lM, lN, lO, b, lP int32
	var lQ, lR, dL, lS, lT, dM, aQ, dN, dO int64
	c = 0
	switch l4 - 2 {
	case 0:
		goto a9
	case 1:
		goto ba
	case 2:
		goto bb
	case 3:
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
		b = c
		goto a
	default:
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	switch aR {
	case 0:
		b = c
		goto a
	case 1:
		goto bi
	default:
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if dQ == 0 {
		goto bj
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l3)))
	if dR < 0 {
		b = c
		goto a
	}
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(dQ+dR*24)+4)))
	if lZ&1 == 0 {
		b = c
		goto a
	}
bk:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+26)))
	switch aS {
	case 0:
		b = c
		goto a
	case 1:
		goto bl
	default:
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if dT == 0 {
		b = c
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if dU < 0 {
		b = c
		goto a
	}
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(dT+dU*24)+4)))
	if mb&1 == 0 {
		b = c
		goto a
	}
bm:
	if aR == 1 {
		goto bn
	}
	bK = -2147483648
	dV = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if dV == 0 {
		ad = bK
		goto E
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l3)))
	if dW < 0 {
		ad = bK
		goto E
	}
	dX = dV + dW*24
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(dX)+4)))
	if mi&1 == 0 {
		ad = bK
		goto E
	}
	mj = *(*int32)(unsafe.Add(a, uint32(dX)+8))
	ad = mj
E:
	if aS == 1 {
		goto bo
	}
	bM = -2147483648
	dY = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if dY == 0 {
		Q = bM
		goto F
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if dZ < 0 {
		Q = bM
		goto F
	}
	d0 = dY + dZ*24
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(d0)+4)))
	if mq&1 == 0 {
		Q = bM
		goto F
	}
	mr = *(*int32)(unsafe.Add(a, uint32(d0)+8))
	Q = mr
F:
	if aR == 1 {
		goto bp
	}
	bO = 2147483647
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if d1 == 0 {
		ae = bO
		goto G
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if d2 < 0 {
		ae = bO
		goto G
	}
	d3 = d1 + d2*24
	my = int32(*(*uint8)(unsafe.Add(a, uint32(d3)+4)))
	if my&1 == 0 {
		ae = bO
		goto G
	}
	mz = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	ae = mz
G:
	if aS == 1 {
		goto bq
	}
	bQ = 2147483647
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if d4 == 0 {
		R = bQ
		goto H
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if d5 < 0 {
		R = bQ
		goto H
	}
	d6 = d4 + d5*24
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+4)))
	if mG&1 == 0 {
		R = bQ
		goto H
	}
	mH = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	R = mH
H:
	switch aR {
	case 0:
		goto v
	case 1:
		goto br
	default:
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if d8 == 0 {
		goto v
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if d9 < 0 {
		goto v
	}
	ea = d8 + d9*24
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(ea)+4)))
	if mN&1 == 0 {
		goto v
	}
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(ea)+16)))
	if mO != 0 {
		goto v
	}
bs:
	switch aS {
	case 0:
		goto v
	case 1:
		goto bt
	default:
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if ec == 0 {
		goto v
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if ed < 0 {
		goto v
	}
	ee = ec + ed*24
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+4)))
	if mU&1 == 0 {
		goto v
	}
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+16)))
	if mV != 0 {
		goto v
	}
bu:
	if base.B2i32(Q^2147483647 < ad)&base.B2i32(0 < Q) != 0 {
		goto v
	}
	ef = 0
	if base.B2i32(Q < ef)&base.B2i32(ad < -2147483648-Q) == ef {
		goto bv
	}
v:
	mW = 1
	*(*uint8)(unsafe.Add(a, uint32(l5)+8)) = uint8(mW)
	eg = -2147483648
bw:
	*(*int32)(unsafe.Add(a, uint32(l5))) = eg
	switch aR {
	case 0:
		goto w
	case 1:
		goto bx
	default:
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if ei == 0 {
		goto w
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ej < 0 {
		goto w
	}
	ek = ei + ej*24
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(ek)+4)))
	if m2&1 == 0 {
		goto w
	}
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(ek)+17)))
	if m3 != 0 {
		goto w
	}
by:
	switch aS {
	case 0:
		goto w
	case 1:
		goto bz
	default:
	}
	em = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if em == 0 {
		goto w
	}
	en = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if en < 0 {
		goto w
	}
	eo = em + en*24
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+4)))
	if m9&1 == 0 {
		goto w
	}
	na = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+17)))
	if na != 0 {
		goto w
	}
bA:
	if base.B2i32(R^2147483647 < ae)&base.B2i32(0 < R) != 0 {
		goto w
	}
	ep = 0
	if base.B2i32(R < ep)&base.B2i32(ae < -2147483648-R) == ep {
		goto bB
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = 2147483647
bC:
	lP = 1
	*(*uint8)(unsafe.Add(a, uint32(l5)+9)) = uint8(lP)
	return lP
a:
	return b
u:
	b = 1
	goto a
at:
	if a3 == 1 {
		goto bD
	}
	dC = -2147483648
	ln = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if ln == 0 {
		Y = dC
		goto I
	}
	lo = *(*int32)(unsafe.Add(a, uint32(l3)))
	if lo < 0 {
		Y = dC
		goto I
	}
	lp = ln + lo*24
	v5 = int32(*(*uint8)(unsafe.Add(a, uint32(lp)+4)))
	if v5&1 == 0 {
		Y = dC
		goto I
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(lp)+8))
	Y = v6
I:
	if a4 == 1 {
		goto bE
	}
	dE = -2147483648
	lq = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if lq == 0 {
		Z = dE
		goto J
	}
	lr = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if lr < 0 {
		Z = dE
		goto J
	}
	ls = lq + lr*24
	wd = int32(*(*uint8)(unsafe.Add(a, uint32(ls)+4)))
	if wd&1 == 0 {
		Z = dE
		goto J
	}
	we = *(*int32)(unsafe.Add(a, uint32(ls)+8))
	Z = we
J:
	if a3 == 1 {
		goto bF
	}
	dG = 2147483647
	lt = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if lt == 0 {
		N = dG
		goto K
	}
	lu = *(*int32)(unsafe.Add(a, uint32(l3)))
	if lu < 0 {
		N = dG
		goto K
	}
	lv = lt + lu*24
	wl = int32(*(*uint8)(unsafe.Add(a, uint32(lv)+4)))
	if wl&1 == 0 {
		N = dG
		goto K
	}
	wm = *(*int32)(unsafe.Add(a, uint32(lv)+12))
	N = wm
K:
	if a4 == 1 {
		goto bG
	}
	dI = 2147483647
	lw = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if lw == 0 {
		P = dI
		goto L
	}
	lx = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if lx < 0 {
		P = dI
		goto L
	}
	ly = lw + lx*24
	wt = int32(*(*uint8)(unsafe.Add(a, uint32(ly)+4)))
	if wt&1 == 0 {
		P = dI
		goto L
	}
	wu = *(*int32)(unsafe.Add(a, uint32(ly)+12))
	P = wu
L:
	if Z == -2147483648 {
		goto bH
	}
	if Z < 0 {
		goto bI
	}
	lC = 0
	if P == lC {
		b = lC
		goto a
	}
	lD = P
	dJ = Z
bJ:
	lE = 1
	if uint32(dJ) <= uint32(lE) {
		goto bK
	}
	lF = dJ
bL:
	bI = lD
	dK = lF
bM:
	if 0 <= Y {
		goto bN
	}
	lJ = 1 - bI
	if lJ < Y {
		goto bO
	}
	lK = lJ
bP:
	*(*int32)(unsafe.Add(a, uint32(l5))) = lK
	if N <= 0 {
		goto bQ
	}
	lN = bI - 1
	if N < lN {
		goto bR
	}
	lO = lN
bS:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = lO
	return 1
au:
	if a5 == 1 {
		goto bT
	}
	dq = -2147483648
	k4 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if k4 == 0 {
		W = dq
		goto M
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if k5 < 0 {
		W = dq
		goto M
	}
	k6 = k4 + k5*24
	vB = int32(*(*uint8)(unsafe.Add(a, uint32(k6)+4)))
	if vB&1 == 0 {
		W = dq
		goto M
	}
	vC = *(*int32)(unsafe.Add(a, uint32(k6)+8))
	W = vC
M:
	if a6 == 1 {
		goto bU
	}
	ds = -2147483648
	k7 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if k7 == 0 {
		aH = ds
		goto N
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if k8 < 0 {
		aH = ds
		goto N
	}
	k9 = k7 + k8*24
	vJ = int32(*(*uint8)(unsafe.Add(a, uint32(k9)+4)))
	if vJ&1 == 0 {
		aH = ds
		goto N
	}
	vK = *(*int32)(unsafe.Add(a, uint32(k9)+8))
	aH = vK
N:
	if a5 == 1 {
		goto bV
	}
	du = 2147483647
	la = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if la == 0 {
		X = du
		goto O
	}
	lb = *(*int32)(unsafe.Add(a, uint32(l3)))
	if lb < 0 {
		X = du
		goto O
	}
	lc = la + lb*24
	vR = int32(*(*uint8)(unsafe.Add(a, uint32(lc)+4)))
	if vR&1 == 0 {
		X = du
		goto O
	}
	vS = *(*int32)(unsafe.Add(a, uint32(lc)+12))
	X = vS
O:
	if a6 == 1 {
		goto bW
	}
	ld = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if ld == 0 {
		goto z
	}
	le = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if le < 0 {
		goto z
	}
	lf = ld + le*24
	vY = int32(*(*uint8)(unsafe.Add(a, uint32(lf)+4)))
	if vY&1 == 0 {
		goto z
	}
	lg = lf + 12
bX:
	bF = *(*int32)(unsafe.Add(a, uint32(lg)))
	if 31 < bF {
		goto z
	}
	lh = 0
	if lh < bF {
		goto bY
	}
	aI = lh
bZ:
	if bF != 31 {
		goto b0
	}
	if uint32(W-1) < 4294967294 {
		goto z
	}
	if uint32(X-1) < 4294967294 {
		goto z
	}
	bj = X << (uint(aI) % 32)
	bk = W << (uint(aI) % 32)
b1:
	lk = 0
	if lk < aH {
		goto b2
	}
	dw = lk
b3:
	bG = W << (uint(dw) % 32)
	if bk < bG {
		goto b4
	}
	dx = bk
b5:
	bH = X << (uint(dw) % 32)
	if bj < bH {
		goto b6
	}
	dy = bj
b7:
	if dy < dx {
		goto b8
	}
	ll = dy
b9:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = ll
	if bG < bk {
		goto ca
	}
	dz = bk
cb:
	if bH < bj {
		goto cc
	}
	dA = bj
cd:
	if dz < dA {
		goto ce
	}
	lm = dA
cf:
	*(*int32)(unsafe.Add(a, uint32(l5))) = lm
	goto u
av:
	if a7 == 1 {
		goto cg
	}
	da = -2147483648
	kO = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if kO == 0 {
		aD = da
		goto P
	}
	kP = *(*int32)(unsafe.Add(a, uint32(l3)))
	if kP < 0 {
		aD = da
		goto P
	}
	kQ = kO + kP*24
	u5 = int32(*(*uint8)(unsafe.Add(a, uint32(kQ)+4)))
	if u5&1 == 0 {
		aD = da
		goto P
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(kQ)+8))
	aD = u6
P:
	if a8 == 1 {
		goto ch
	}
	dc = -2147483648
	kR = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if kR == 0 {
		aE = dc
		goto Q
	}
	kS = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if kS < 0 {
		aE = dc
		goto Q
	}
	kT = kR + kS*24
	vd = int32(*(*uint8)(unsafe.Add(a, uint32(kT)+4)))
	if vd&1 == 0 {
		aE = dc
		goto Q
	}
	ve = *(*int32)(unsafe.Add(a, uint32(kT)+8))
	aE = ve
Q:
	if a7 == 1 {
		goto ci
	}
	de = 2147483647
	kU = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if kU == 0 {
		aF = de
		goto R
	}
	kV = *(*int32)(unsafe.Add(a, uint32(l3)))
	if kV < 0 {
		aF = de
		goto R
	}
	kW = kU + kV*24
	vl = int32(*(*uint8)(unsafe.Add(a, uint32(kW)+4)))
	if vl&1 == 0 {
		aF = de
		goto R
	}
	vm = *(*int32)(unsafe.Add(a, uint32(kW)+12))
	aF = vm
R:
	if a8 == 1 {
		goto cj
	}
	dg = 2147483647
	kX = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if kX == 0 {
		aG = dg
		goto S
	}
	kY = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if kY < 0 {
		aG = dg
		goto S
	}
	kZ = kX + kY*24
	vt = int32(*(*uint8)(unsafe.Add(a, uint32(kZ)+4)))
	if vt&1 == 0 {
		aG = dg
		goto S
	}
	vu = *(*int32)(unsafe.Add(a, uint32(kZ)+12))
	aG = vu
S:
	k0 = 0
	if k0 < aE {
		goto ck
	}
	dh = k0
cl:
	if 31 <= dh {
		goto cm
	}
	di = dh
cn:
	bB = aD >> (uint(di) % 32)
	k1 = 0
	if k1 < aG {
		goto co
	}
	dj = k1
cp:
	if 31 <= dj {
		goto cq
	}
	dk = dj
cr:
	bC = aD >> (uint(dk) % 32)
	if bC < bB {
		goto cs
	}
	dl = bC
ct:
	bD = aF >> (uint(di) % 32)
	bE = aF >> (uint(dk) % 32)
	if bE < bD {
		goto cu
	}
	dm = bE
cv:
	if dm < dl {
		goto cw
	}
	k2 = dm
cx:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = k2
	if bB < bC {
		goto cy
	}
	dn = bC
cz:
	if bD < bE {
		goto cA
	}
	do = bE
cB:
	if dn < do {
		goto cC
	}
	k3 = do
cD:
	*(*int32)(unsafe.Add(a, uint32(l5))) = k3
	goto u
aw:
	if a9 == 1 {
		goto cE
	}
	cO = -2147483648
	jw = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if jw == 0 {
		f = cO
		goto T
	}
	jx = *(*int32)(unsafe.Add(a, uint32(l3)))
	if jx < 0 {
		f = cO
		goto T
	}
	jy = jw + jx*24
	uA = int32(*(*uint8)(unsafe.Add(a, uint32(jy)+4)))
	if uA&1 == 0 {
		f = cO
		goto T
	}
	uB = *(*int32)(unsafe.Add(a, uint32(jy)+8))
	f = uB
T:
	if ba == 1 {
		goto cF
	}
	cQ = -2147483648
	jz = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if jz == 0 {
		e = cQ
		goto U
	}
	jA = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if jA < 0 {
		e = cQ
		goto U
	}
	jB = jz + jA*24
	uI = int32(*(*uint8)(unsafe.Add(a, uint32(jB)+4)))
	if uI&1 == 0 {
		e = cQ
		goto U
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(jB)+8))
	e = uJ
U:
	if a9 == 1 {
		goto cG
	}
	cS = 2147483647
	jC = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if jC == 0 {
		g = cS
		goto V
	}
	jD = *(*int32)(unsafe.Add(a, uint32(l3)))
	if jD < 0 {
		g = cS
		goto V
	}
	jE = jC + jD*24
	uQ = int32(*(*uint8)(unsafe.Add(a, uint32(jE)+4)))
	if uQ&1 == 0 {
		g = cS
		goto V
	}
	uR = *(*int32)(unsafe.Add(a, uint32(jE)+12))
	g = uR
V:
	if ba == 1 {
		goto cH
	}
	c1 = 2147483647
	kd = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if kd == 0 {
		K = c1
		goto an
	}
	ke = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if ke < 0 {
		K = c1
		goto an
	}
	kf = kd + ke*24
	uX = int32(*(*uint8)(unsafe.Add(a, uint32(kf)+4)))
	if uX&1 == 0 {
		K = c1
		goto an
	}
	uY = *(*int32)(unsafe.Add(a, uint32(kf)+12))
	K = uY
an:
	switch int32(uint32(e)>>30)&2 | (int32(uint32(g)>>29)&4 | int32(uint32(f)>>28)&8) | int32(uint32(K)>>31) {
	case 0, 3, 12, 15:
		goto cI
	default:
	case 2:
		goto cJ
	case 8:
		goto cK
	case 10:
		goto cL
	case 11:
		goto cM
	case 14:
		goto cN
	}
cO:
	goto u
ax:
	if bb == 1 {
		goto cP
	}
	cA = -2147483648
	h5 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if h5 == 0 {
		i = cA
		goto W
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if h6 < 0 {
		i = cA
		goto W
	}
	h7 = h5 + h6*24
	t5 = int32(*(*uint8)(unsafe.Add(a, uint32(h7)+4)))
	if t5&1 == 0 {
		i = cA
		goto W
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(h7)+8))
	i = t6
W:
	if bc == 1 {
		goto cQ
	}
	cC = -2147483648
	h8 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if h8 == 0 {
		h = cC
		goto X
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if h9 < 0 {
		h = cC
		goto X
	}
	ia = h8 + h9*24
	ud = int32(*(*uint8)(unsafe.Add(a, uint32(ia)+4)))
	if ud&1 == 0 {
		h = cC
		goto X
	}
	ue = *(*int32)(unsafe.Add(a, uint32(ia)+8))
	h = ue
X:
	if bb == 1 {
		goto cR
	}
	cE = 2147483647
	ib = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if ib == 0 {
		d = cE
		goto Y
	}
	ic = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ic < 0 {
		d = cE
		goto Y
	}
	id = ib + ic*24
	ul = int32(*(*uint8)(unsafe.Add(a, uint32(id)+4)))
	if ul&1 == 0 {
		d = cE
		goto Y
	}
	um = *(*int32)(unsafe.Add(a, uint32(id)+12))
	d = um
Y:
	if bc == 1 {
		goto cS
	}
	cJ = 2147483647
	iR = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if iR == 0 {
		I = cJ
		goto ao
	}
	iS = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if iS < 0 {
		I = cJ
		goto ao
	}
	iT = iR + iS*24
	us = int32(*(*uint8)(unsafe.Add(a, uint32(iT)+4)))
	if us&1 == 0 {
		I = cJ
		goto ao
	}
	ut = *(*int32)(unsafe.Add(a, uint32(iT)+12))
	I = ut
ao:
	switch int32(uint32(h)>>30)&2 | (int32(uint32(d)>>29)&4 | int32(uint32(i)>>28)&8) | int32(uint32(I)>>31) {
	case 0, 3, 12, 15:
		goto cT
	default:
	case 2:
		goto cU
	case 8:
		goto cV
	case 10:
		goto cW
	case 11:
		goto cX
	case 14:
		goto cY
	}
cZ:
	goto u
bB:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = R + ae
	goto u
bf:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	switch bb {
	case 0:
		b = c
		goto a
	case 1:
		goto c0
	default:
	}
	hK = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if hK == 0 {
		goto c1
	}
	hL = *(*int32)(unsafe.Add(a, uint32(l3)))
	if hL < 0 {
		b = c
		goto a
	}
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(hK+hL*24)+4)))
	if tq&1 == 0 {
		b = c
		goto a
	}
c2:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+26)))
	switch bc {
	case 0:
		b = c
		goto a
	case 1:
		goto c3
	default:
	}
	hN = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if hN == 0 {
		b = c
		goto a
	}
	hO = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if hO < 0 {
		b = c
		goto a
	}
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(hN+hO*24)+4)))
	if tw&1 == 0 {
		b = c
		goto a
	}
c4:
	if bb == 1 {
		goto c5
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if hQ == 0 {
		goto p
	}
	hR = *(*int32)(unsafe.Add(a, uint32(l3)))
	if hR < 0 {
		goto p
	}
	hS = hQ + hR*24
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(hS)+4)))
	if tC&1 == 0 {
		goto p
	}
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(hS)+16)))
	if tD != 0 {
		goto p
	}
c6:
	if bc == 1 {
		goto c7
	}
	hU = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if hU == 0 {
		goto p
	}
	hV = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if hV < 0 {
		goto p
	}
	hW = hU + hV*24
	tJ = int32(*(*uint8)(unsafe.Add(a, uint32(hW)+4)))
	if tJ&1 == 0 {
		goto p
	}
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(hW)+16)))
	if tK != 0 {
		goto p
	}
c8:
	if bb == 1 {
		goto c9
	}
	hY = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if hY == 0 {
		goto p
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if hZ < 0 {
		goto p
	}
	h0 = hY + hZ*24
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(h0)+4)))
	if tQ&1 == 0 {
		goto p
	}
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(h0)+17)))
	if tR != 0 {
		goto p
	}
da:
	if bc == 1 {
		goto db
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if h2 == 0 {
		goto p
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if h3 < 0 {
		goto p
	}
	h4 = h2 + h3*24
	tX = int32(*(*uint8)(unsafe.Add(a, uint32(h4)+4)))
	if tX&1 == 0 {
		goto p
	}
	tY = int32(*(*uint8)(unsafe.Add(a, uint32(h4)+17)))
	if tY == 0 {
		goto ax
	}
p:
	*(*int64)(unsafe.Add(a, uint32(l5))) = 9223372034707292160
	goto u
bg:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	switch a9 {
	case 0:
		b = c
		goto a
	case 1:
		goto dc
	default:
	}
	ho = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if ho == 0 {
		goto dd
	}
	hp = *(*int32)(unsafe.Add(a, uint32(l3)))
	if hp < 0 {
		b = c
		goto a
	}
	sM = int32(*(*uint8)(unsafe.Add(a, uint32(ho+hp*24)+4)))
	if sM&1 == 0 {
		b = c
		goto a
	}
de:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+26)))
	switch ba {
	case 0:
		b = c
		goto a
	case 1:
		goto df
	default:
	}
	hr = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if hr == 0 {
		b = c
		goto a
	}
	hs = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if hs < 0 {
		b = c
		goto a
	}
	sS = int32(*(*uint8)(unsafe.Add(a, uint32(hr+hs*24)+4)))
	if sS&1 == 0 {
		b = c
		goto a
	}
dg:
	if a9 == 1 {
		goto dh
	}
	hu = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if hu == 0 {
		goto q
	}
	hv = *(*int32)(unsafe.Add(a, uint32(l3)))
	if hv < 0 {
		goto q
	}
	hw = hu + hv*24
	sY = int32(*(*uint8)(unsafe.Add(a, uint32(hw)+4)))
	if sY&1 == 0 {
		goto q
	}
	sZ = int32(*(*uint8)(unsafe.Add(a, uint32(hw)+16)))
	if sZ != 0 {
		goto q
	}
di:
	if ba == 1 {
		goto dj
	}
	hy = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if hy == 0 {
		goto q
	}
	hz = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if hz < 0 {
		goto q
	}
	hA = hy + hz*24
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(hA)+4)))
	if s5&1 == 0 {
		goto q
	}
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(hA)+16)))
	if s6 != 0 {
		goto q
	}
dk:
	if a9 == 1 {
		goto dl
	}
	hC = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if hC == 0 {
		goto q
	}
	hD = *(*int32)(unsafe.Add(a, uint32(l3)))
	if hD < 0 {
		goto q
	}
	hE = hC + hD*24
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(hE)+4)))
	if tc&1 == 0 {
		goto q
	}
	td = int32(*(*uint8)(unsafe.Add(a, uint32(hE)+17)))
	if td != 0 {
		goto q
	}
dm:
	if ba == 1 {
		goto dn
	}
	hG = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if hG == 0 {
		goto q
	}
	hH = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if hH < 0 {
		goto q
	}
	hI = hG + hH*24
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(hI)+4)))
	if tj&1 == 0 {
		goto q
	}
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(hI)+17)))
	if tk == 0 {
		goto aw
	}
q:
	*(*int64)(unsafe.Add(a, uint32(l5))) = 9223372034707292160
	goto u
be:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	switch a7 {
	case 0:
		b = c
		goto a
	case 1:
		goto do
	default:
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if g2 == 0 {
		goto dp
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if g3 < 0 {
		b = c
		goto a
	}
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(g2+g3*24)+4)))
	if r8&1 == 0 {
		b = c
		goto a
	}
dq:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+26)))
	switch a8 {
	case 0:
		b = c
		goto a
	case 1:
		goto dr
	default:
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if g5 == 0 {
		b = c
		goto a
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if g6 < 0 {
		b = c
		goto a
	}
	se = int32(*(*uint8)(unsafe.Add(a, uint32(g5+g6*24)+4)))
	if se&1 == 0 {
		b = c
		goto a
	}
ds:
	if a7 == 1 {
		goto dt
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if g8 == 0 {
		goto r
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if g9 < 0 {
		goto r
	}
	ha = g8 + g9*24
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(ha)+4)))
	if sk&1 == 0 {
		goto r
	}
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(ha)+16)))
	if sl != 0 {
		goto r
	}
du:
	if a8 == 1 {
		goto dv
	}
	hc = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if hc == 0 {
		goto r
	}
	hd = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if hd < 0 {
		goto r
	}
	he = hc + hd*24
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(he)+4)))
	if sr&1 == 0 {
		goto r
	}
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(he)+16)))
	if ss != 0 {
		goto r
	}
dw:
	if a7 == 1 {
		goto dx
	}
	hg = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if hg == 0 {
		goto r
	}
	hh = *(*int32)(unsafe.Add(a, uint32(l3)))
	if hh < 0 {
		goto r
	}
	hi = hg + hh*24
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(hi)+4)))
	if sy&1 == 0 {
		goto r
	}
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(hi)+17)))
	if sz != 0 {
		goto r
	}
dy:
	if a8 == 1 {
		goto dz
	}
	hk = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if hk == 0 {
		goto r
	}
	hl = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if hl < 0 {
		goto r
	}
	hm = hk + hl*24
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(hm)+4)))
	if sF&1 == 0 {
		goto r
	}
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(hm)+17)))
	if sG == 0 {
		goto av
	}
r:
	*(*int64)(unsafe.Add(a, uint32(l5))) = 9223372034707292160
	goto u
bd:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	switch a5 {
	case 0:
		b = c
		goto a
	case 1:
		goto dA
	default:
	}
	gG = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if gG == 0 {
		goto dB
	}
	gH = *(*int32)(unsafe.Add(a, uint32(l3)))
	if gH < 0 {
		b = c
		goto a
	}
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(gG+gH*24)+4)))
	if ru&1 == 0 {
		b = c
		goto a
	}
dC:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+26)))
	switch a6 {
	case 0:
		b = c
		goto a
	case 1:
		goto dD
	default:
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if gJ == 0 {
		b = c
		goto a
	}
	gK = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if gK < 0 {
		b = c
		goto a
	}
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(gJ+gK*24)+4)))
	if rA&1 == 0 {
		b = c
		goto a
	}
dE:
	if a5 == 1 {
		goto dF
	}
	gM = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if gM == 0 {
		goto s
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l3)))
	if gN < 0 {
		goto s
	}
	gO = gM + gN*24
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(gO)+4)))
	if rG&1 == 0 {
		goto s
	}
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(gO)+16)))
	if rH != 0 {
		goto s
	}
dG:
	if a6 == 1 {
		goto dH
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if gQ == 0 {
		goto s
	}
	gR = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if gR < 0 {
		goto s
	}
	gS = gQ + gR*24
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(gS)+4)))
	if rN&1 == 0 {
		goto s
	}
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(gS)+16)))
	if rO != 0 {
		goto s
	}
dI:
	if a5 == 1 {
		goto dJ
	}
	gU = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if gU == 0 {
		goto s
	}
	gV = *(*int32)(unsafe.Add(a, uint32(l3)))
	if gV < 0 {
		goto s
	}
	gW = gU + gV*24
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(gW)+4)))
	if rU&1 == 0 {
		goto s
	}
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(gW)+17)))
	if rV != 0 {
		goto s
	}
dK:
	if a6 == 1 {
		goto dL
	}
	gY = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if gY == 0 {
		goto s
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if gZ < 0 {
		goto s
	}
	g0 = gY + gZ*24
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(g0)+4)))
	if r1&1 == 0 {
		goto s
	}
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(g0)+17)))
	if r2 == 0 {
		goto au
	}
s:
	*(*int64)(unsafe.Add(a, uint32(l5))) = 9223372034707292160
	goto u
bc:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	switch a3 {
	case 0:
		b = c
		goto a
	case 1:
		goto dM
	default:
	}
	gj = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if gj == 0 {
		goto dN
	}
	gk = *(*int32)(unsafe.Add(a, uint32(l3)))
	if gk < 0 {
		b = c
		goto a
	}
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(gj+gk*24)+4)))
	if qQ&1 == 0 {
		b = c
		goto a
	}
dO:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+26)))
	switch a4 {
	case 0:
		b = c
		goto a
	case 1:
		goto dP
	default:
	}
	gm = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if gm == 0 {
		goto dQ
	}
	gn = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if gn < 0 {
		b = c
		goto a
	}
	qW = int32(*(*uint8)(unsafe.Add(a, uint32(gm+gn*24)+4)))
	if qW&1 == 0 {
		b = c
		goto a
	}
dR:
	if a3 == 1 {
		goto dS
	}
	gq = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if gq == 0 {
		goto t
	}
	gr = *(*int32)(unsafe.Add(a, uint32(l3)))
	if gr < 0 {
		goto t
	}
	gs = gq + gr*24
	q2 = int32(*(*uint8)(unsafe.Add(a, uint32(gs)+4)))
	if q2&1 == 0 {
		goto t
	}
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(gs)+16)))
	if q3 != 0 {
		goto t
	}
dT:
	if a4 == 1 {
		goto dU
	}
	gu = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if gu == 0 {
		goto t
	}
	gv = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if gv < 0 {
		goto t
	}
	gw = gu + gv*24
	q9 = int32(*(*uint8)(unsafe.Add(a, uint32(gw)+4)))
	if q9&1 == 0 {
		goto t
	}
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(gw)+16)))
	if ra != 0 {
		goto t
	}
dV:
	if a3 == 1 {
		goto dW
	}
	gy = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if gy == 0 {
		goto t
	}
	gz = *(*int32)(unsafe.Add(a, uint32(l3)))
	if gz < 0 {
		goto t
	}
	gA = gy + gz*24
	rg = int32(*(*uint8)(unsafe.Add(a, uint32(gA)+4)))
	if rg&1 == 0 {
		goto t
	}
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(gA)+17)))
	if rh != 0 {
		goto t
	}
dX:
	if a4 == 1 {
		goto dY
	}
	gC = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if gC == 0 {
		goto t
	}
	gD = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if gD < 0 {
		goto t
	}
	gE = gC + gD*24
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(gE)+4)))
	if rn&1 == 0 {
		goto t
	}
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(gE)+17)))
	if ro == 0 {
		goto at
	}
t:
	*(*int64)(unsafe.Add(a, uint32(l5))) = 9223372034707292160
	goto u
bb:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	switch a1 {
	case 0:
		b = c
		goto a
	case 1:
		goto dZ
	default:
	}
	fE = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if fE == 0 {
		goto d0
	}
	fF = *(*int32)(unsafe.Add(a, uint32(l3)))
	if fF < 0 {
		b = c
		goto a
	}
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(fE+fF*24)+4)))
	if pF&1 == 0 {
		b = c
		goto a
	}
d1:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+26)))
	switch a2 {
	case 0:
		b = c
		goto a
	case 1:
		goto d2
	default:
	}
	fH = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if fH == 0 {
		b = c
		goto a
	}
	fI = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if fI < 0 {
		b = c
		goto a
	}
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(fH+fI*24)+4)))
	if pL&1 == 0 {
		b = c
		goto a
	}
d3:
	if a1 == 1 {
		goto d4
	}
	cg = -2147483648
	fJ = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if fJ == 0 {
		U = cg
		goto Z
	}
	fK = *(*int32)(unsafe.Add(a, uint32(l3)))
	if fK < 0 {
		U = cg
		goto Z
	}
	fL = fJ + fK*24
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(fL)+4)))
	if pS&1 == 0 {
		U = cg
		goto Z
	}
	pT = *(*int32)(unsafe.Add(a, uint32(fL)+8))
	U = pT
Z:
	if a2 == 1 {
		goto d5
	}
	ci = -2147483648
	fM = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if fM == 0 {
		V = ci
		goto aa
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if fN < 0 {
		V = ci
		goto aa
	}
	fO = fM + fN*24
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(fO)+4)))
	if p0&1 == 0 {
		V = ci
		goto aa
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(fO)+8))
	V = p1
aa:
	if a1 == 1 {
		goto d6
	}
	ck = 2147483647
	fP = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if fP == 0 {
		aa = ck
		goto ab
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if fQ < 0 {
		aa = ck
		goto ab
	}
	fR = fP + fQ*24
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(fR)+4)))
	if p8&1 == 0 {
		aa = ck
		goto ab
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(fR)+12))
	aa = p9
ab:
	if a2 == 1 {
		goto d7
	}
	cm = 2147483647
	fS = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if fS == 0 {
		O = cm
		goto ac
	}
	fT = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if fT < 0 {
		O = cm
		goto ac
	}
	fU = fS + fT*24
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(fU)+4)))
	if qg&1 == 0 {
		O = cm
		goto ac
	}
	qh = *(*int32)(unsafe.Add(a, uint32(fU)+12))
	O = qh
ac:
	switch a1 {
	case 0:
		goto n
	case 1:
		goto d8
	default:
	}
	fW = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if fW == 0 {
		goto n
	}
	fX = *(*int32)(unsafe.Add(a, uint32(l3)))
	if fX < 0 {
		goto n
	}
	fY = fW + fX*24
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(fY)+4)))
	if qn&1 == 0 {
		goto n
	}
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(fY)+16)))
	if qo != 0 {
		goto n
	}
d9:
	switch a2 {
	case 0:
		goto n
	case 1:
		goto ea
	default:
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if f0 == 0 {
		goto n
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if f1 < 0 {
		goto n
	}
	f2 = f0 + f1*24
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(f2)+4)))
	if qu&1 == 0 {
		goto n
	}
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(f2)+16)))
	if qv != 0 {
		goto n
	}
eb:
	if a1 == 1 {
		goto ec
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if f4 == 0 {
		goto n
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if f5 < 0 {
		goto n
	}
	f6 = f4 + f5*24
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(f6)+4)))
	if qB&1 == 0 {
		goto n
	}
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(f6)+17)))
	if qC != 0 {
		goto n
	}
ed:
	if a2 == 1 {
		goto ee
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if f8 == 0 {
		goto n
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if f9 < 0 {
		goto n
	}
	ga = f8 + f9*24
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(ga)+4)))
	if qI&1 == 0 {
		goto n
	}
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(ga)+17)))
	if qJ != 0 {
		goto n
	}
ef:
	gb = 0
	if base.B2i32(V <= gb)&base.B2i32(gb <= O) != 0 {
		goto n
	}
	if U != -2147483648 {
		goto ay
	}
	if O != -1 {
		goto ay
	}
n:
	*(*int64)(unsafe.Add(a, uint32(l5))) = 9223372034707292160
	qK = 257
	*(*uint16)(unsafe.Add(a, uint32(l5)+8)) = uint16(qK)
	goto u
ba:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	switch aV {
	case 0:
		b = c
		goto a
	case 1:
		goto eg
	default:
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if e2 == 0 {
		goto eh
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e3 < 0 {
		b = c
		goto a
	}
	or = int32(*(*uint8)(unsafe.Add(a, uint32(e2+e3*24)+4)))
	if or&1 == 0 {
		b = c
		goto a
	}
ei:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+26)))
	switch aW {
	case 0:
		b = c
		goto a
	case 1:
		goto ej
	default:
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if e5 == 0 {
		b = c
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if e6 < 0 {
		b = c
		goto a
	}
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(e5+e6*24)+4)))
	if ox&1 == 0 {
		b = c
		goto a
	}
ek:
	if aV == 1 {
		goto el
	}
	b0 = -2147483648
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if e7 == 0 {
		aJ = b0
		goto ad
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e8 < 0 {
		aJ = b0
		goto ad
	}
	e9 = e7 + e8*24
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(e9)+4)))
	if oE&1 == 0 {
		aJ = b0
		goto ad
	}
	oF = *(*int32)(unsafe.Add(a, uint32(e9)+8))
	aJ = oF
ad:
	if aW == 1 {
		goto em
	}
	b2 = -2147483648
	fa = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if fa == 0 {
		aK = b2
		goto ae
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if fb < 0 {
		aK = b2
		goto ae
	}
	fc = fa + fb*24
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(fc)+4)))
	if oM&1 == 0 {
		aK = b2
		goto ae
	}
	oN = *(*int32)(unsafe.Add(a, uint32(fc)+8))
	aK = oN
ae:
	if aV == 1 {
		goto en
	}
	b4 = 2147483647
	fd = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if fd == 0 {
		aL = b4
		goto af
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l3)))
	if fe < 0 {
		aL = b4
		goto af
	}
	ff = fd + fe*24
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(ff)+4)))
	if oU&1 == 0 {
		aL = b4
		goto af
	}
	oV = *(*int32)(unsafe.Add(a, uint32(ff)+12))
	aL = oV
af:
	if aW == 1 {
		goto eo
	}
	b6 = 2147483647
	fg = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if fg == 0 {
		aM = b6
		goto ag
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if fh < 0 {
		aM = b6
		goto ag
	}
	fi = fg + fh*24
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(fi)+4)))
	if o2&1 == 0 {
		aM = b6
		goto ag
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	aM = o3
ag:
	switch aV {
	case 0:
		goto o
	case 1:
		goto ep
	default:
	}
	fk = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if fk == 0 {
		goto o
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l3)))
	if fl < 0 {
		goto o
	}
	fm = fk + fl*24
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(fm)+4)))
	if o9&1 == 0 {
		goto o
	}
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(fm)+16)))
	if pa != 0 {
		goto o
	}
eq:
	switch aW {
	case 0:
		goto o
	case 1:
		goto er
	default:
	}
	fo = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if fo == 0 {
		goto o
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if fp < 0 {
		goto o
	}
	fq = fo + fp*24
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(fq)+4)))
	if pg&1 == 0 {
		goto o
	}
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(fq)+16)))
	if ph != 0 {
		goto o
	}
es:
	if aV == 1 {
		goto et
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if fs == 0 {
		goto o
	}
	ft = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ft < 0 {
		goto o
	}
	fu = fs + ft*24
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(fu)+4)))
	if pn&1 == 0 {
		goto o
	}
	po = int32(*(*uint8)(unsafe.Add(a, uint32(fu)+17)))
	if po != 0 {
		goto o
	}
eu:
	lQ = base.I64_extend_i32_s(aJ)
	lR = base.I64_extend_i32_s(aK)
	dL = lQ * lR
	b7 = base.I32_wrap_i64(dL)
	fv = base.B2i32(base.I32_wrap_i64(int64(uint64(dL)>>32)) != b7>>31)
	if aW == 1 {
		goto ev
	}
	fx = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if fx == 0 {
		goto o
	}
	fy = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if fy < 0 {
		goto o
	}
	fz = fx + fy*24
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(fz)+4)))
	if pu&1 == 0 {
		goto o
	}
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(fz)+17)))
	fA = fv | pv
ew:
	lS = base.I64_extend_i32_s(aL)
	lT = base.I64_extend_i32_s(aM)
	dM = lS * lT
	aQ = 32
	b8 = base.I32_wrap_i64(dM)
	aN = 31
	pw = base.B2i32(base.I32_wrap_i64(int64(uint64(dM)>>(uint(aQ)%64))) != b8>>(uint(aN)%32))
	dN = lS * lR
	b9 = base.I32_wrap_i64(dN)
	px = base.B2i32(base.I32_wrap_i64(int64(uint64(dN)>>(uint(aQ)%64))) != b9>>(uint(aN)%32))
	dO = lQ * lT
	ca = base.I32_wrap_i64(dO)
	py = base.B2i32(base.I32_wrap_i64(int64(uint64(dO)>>(uint(aQ)%64))) != ca>>(uint(aN)%32))
	if pw|(px|(py|fA)) != 1 {
		goto ex
	}
o:
	*(*int64)(unsafe.Add(a, uint32(l5))) = 9223372034707292160
	pz = 257
	*(*uint16)(unsafe.Add(a, uint32(l5)+8)) = uint16(pz)
	goto u
a9:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	switch aT {
	case 0:
		b = c
		goto a
	case 1:
		goto ey
	default:
	}
	er = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if er == 0 {
		goto ez
	}
	es = *(*int32)(unsafe.Add(a, uint32(l3)))
	if es < 0 {
		b = c
		goto a
	}
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(er+es*24)+4)))
	if ng&1 == 0 {
		b = c
		goto a
	}
eA:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+26)))
	switch aU {
	case 0:
		b = c
		goto a
	case 1:
		goto eB
	default:
	}
	eu = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if eu == 0 {
		b = c
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if ev < 0 {
		b = c
		goto a
	}
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(eu+ev*24)+4)))
	if nm&1 == 0 {
		b = c
		goto a
	}
eC:
	if aT == 1 {
		goto eD
	}
	bS = -2147483648
	ew = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if ew == 0 {
		af = bS
		goto ah
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ex < 0 {
		af = bS
		goto ah
	}
	ey = ew + ex*24
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(ey)+4)))
	if nt&1 == 0 {
		af = bS
		goto ah
	}
	nu = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	af = nu
ah:
	if aU == 1 {
		goto eE
	}
	bU = -2147483648
	ez = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if ez == 0 {
		S = bU
		goto ai
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if eA < 0 {
		S = bU
		goto ai
	}
	eB = ez + eA*24
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+4)))
	if nB&1 == 0 {
		S = bU
		goto ai
	}
	nC = *(*int32)(unsafe.Add(a, uint32(eB)+8))
	S = nC
ai:
	if aT == 1 {
		goto eF
	}
	bW = 2147483647
	eC = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if eC == 0 {
		ag = bW
		goto aj
	}
	eD = *(*int32)(unsafe.Add(a, uint32(l3)))
	if eD < 0 {
		ag = bW
		goto aj
	}
	eE = eC + eD*24
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+4)))
	if nJ&1 == 0 {
		ag = bW
		goto aj
	}
	nK = *(*int32)(unsafe.Add(a, uint32(eE)+12))
	ag = nK
aj:
	if aU == 1 {
		goto eG
	}
	bY = 2147483647
	eF = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if eF == 0 {
		T = bY
		goto ak
	}
	eG = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if eG < 0 {
		T = bY
		goto ak
	}
	eH = eF + eG*24
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(eH)+4)))
	if nR&1 == 0 {
		T = bY
		goto ak
	}
	nS = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	T = nS
ak:
	switch aT {
	case 0:
		goto x
	case 1:
		goto eH
	default:
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if eJ == 0 {
		goto x
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l3)))
	if eK < 0 {
		goto x
	}
	eL = eJ + eK*24
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+4)))
	if nY&1 == 0 {
		goto x
	}
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+16)))
	if nZ != 0 {
		goto x
	}
eI:
	switch aU {
	case 0:
		goto x
	case 1:
		goto eJ
	default:
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if eN == 0 {
		goto x
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if eO < 0 {
		goto x
	}
	eP = eN + eO*24
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(eP)+4)))
	if n5&1 == 0 {
		goto x
	}
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(eP)+17)))
	if n6 != 0 {
		goto x
	}
eK:
	if base.B2i32(af < T|-2147483648)&base.B2i32(0 < T) != 0 {
		goto x
	}
	eQ = 0
	if base.B2i32(T < eQ)&base.B2i32(T+2147483647 < af) == eQ {
		goto eL
	}
x:
	n7 = 1
	*(*uint8)(unsafe.Add(a, uint32(l5)+8)) = uint8(n7)
	eR = -2147483648
eM:
	*(*int32)(unsafe.Add(a, uint32(l5))) = eR
	switch aT {
	case 0:
		goto y
	case 1:
		goto eN
	default:
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if eT == 0 {
		goto y
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l3)))
	if eU < 0 {
		goto y
	}
	eV = eT + eU*24
	od = int32(*(*uint8)(unsafe.Add(a, uint32(eV)+4)))
	if od&1 == 0 {
		goto y
	}
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(eV)+17)))
	if oe != 0 {
		goto y
	}
eO:
	switch aU {
	case 0:
		goto y
	case 1:
		goto eP
	default:
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if eX == 0 {
		goto y
	}
	eY = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if eY < 0 {
		goto y
	}
	eZ = eX + eY*24
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(eZ)+4)))
	if ok&1 == 0 {
		goto y
	}
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(eZ)+16)))
	if ol != 0 {
		goto y
	}
eQ:
	if base.B2i32(ag < S|-2147483648)&base.B2i32(0 < S) != 0 {
		goto y
	}
	e0 = 0
	if base.B2i32(S < e0)&base.B2i32(S+2147483647 < ag) == e0 {
		goto eR
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = 2147483647
	goto bC
bi:
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if lU&2 != 0 {
		goto eS
	}
	lW = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	lX = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dP = lW + lX<<4
eT:
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(dP)+8)))
	if lY == 4 {
		goto bk
	}
	return 0
eS:
	lV = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dP = lV
	goto eT
bj:
	return 0
bl:
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if l6&2 != 0 {
		goto eU
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	l9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dS = l8 + l9<<4
eV:
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(dS)+8)))
	if ma == 4 {
		goto bm
	}
	b = c
	goto a
eU:
	l7 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dS = l7
	goto eV
bn:
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if mc&2 != 0 {
		goto eW
	}
	me = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	mf = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bJ = me + mf<<4
eX:
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+8)))
	if mg != 4 {
		ad = -2147483648
		goto E
	}
	mh = *(*int32)(unsafe.Add(a, uint32(bJ)))
	ad = mh
	goto E
eW:
	md = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bJ = md
	goto eX
bo:
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if mk&2 != 0 {
		goto eY
	}
	mm = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	mn = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bL = mm + mn<<4
eZ:
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+8)))
	if mo != 4 {
		Q = -2147483648
		goto F
	}
	mp = *(*int32)(unsafe.Add(a, uint32(bL)))
	Q = mp
	goto F
eY:
	ml = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bL = ml
	goto eZ
bp:
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if ms&2 != 0 {
		goto e0
	}
	mu = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	mv = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bN = mu + mv<<4
e1:
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+8)))
	if mw != 4 {
		ae = 2147483647
		goto G
	}
	mx = *(*int32)(unsafe.Add(a, uint32(bN)))
	ae = mx
	goto G
e0:
	mt = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bN = mt
	goto e1
bq:
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if mA&2 != 0 {
		goto e2
	}
	mC = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	mD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bP = mC + mD<<4
e3:
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+8)))
	if mE != 4 {
		R = 2147483647
		goto H
	}
	mF = *(*int32)(unsafe.Add(a, uint32(bP)))
	R = mF
	goto H
e2:
	mB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bP = mB
	goto e3
bv:
	eg = Q + ad
	goto bw
br:
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if mI&2 != 0 {
		goto e4
	}
	mK = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	mL = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d7 = mK + mL<<4
e5:
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(d7)+8)))
	if mM == 4 {
		goto bs
	}
	goto v
e4:
	mJ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d7 = mJ
	goto e5
bt:
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if mP&2 != 0 {
		goto e6
	}
	mR = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	mS = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	eb = mR + mS<<4
e7:
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+8)))
	if mT == 4 {
		goto bu
	}
	goto v
e6:
	mQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	eb = mQ
	goto e7
bx:
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if mX&2 != 0 {
		goto e8
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	m0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	eh = mZ + m0<<4
e9:
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(eh)+8)))
	if m1 == 4 {
		goto by
	}
	goto w
e8:
	mY = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	eh = mY
	goto e9
bz:
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if m4&2 != 0 {
		goto fa
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	m7 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	el = m6 + m7<<4
fb:
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(el)+8)))
	if m8 == 4 {
		goto bA
	}
	goto w
fa:
	m5 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	el = m5
	goto fb
ey:
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if nb&2 != 0 {
		goto fc
	}
	nd = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	ne = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	eq = nd + ne<<4
fd:
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(eq)+8)))
	if nf == 4 {
		goto eA
	}
	return 0
fc:
	nc = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	eq = nc
	goto fd
ez:
	return 0
eB:
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if nh&2 != 0 {
		goto fe
	}
	nj = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	nk = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	et = nj + nk<<4
ff:
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(et)+8)))
	if nl == 4 {
		goto eC
	}
	b = c
	goto a
fe:
	ni = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	et = ni
	goto ff
eD:
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if nn&2 != 0 {
		goto fg
	}
	np = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	nq = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bR = np + nq<<4
fh:
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+8)))
	if nr != 4 {
		af = -2147483648
		goto ah
	}
	ns = *(*int32)(unsafe.Add(a, uint32(bR)))
	af = ns
	goto ah
fg:
	no = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bR = no
	goto fh
eE:
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if nv&2 != 0 {
		goto fi
	}
	nx = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	ny = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bT = nx + ny<<4
fj:
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+8)))
	if nz != 4 {
		S = -2147483648
		goto ai
	}
	nA = *(*int32)(unsafe.Add(a, uint32(bT)))
	S = nA
	goto ai
fi:
	nw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bT = nw
	goto fj
eF:
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if nD&2 != 0 {
		goto fk
	}
	nF = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	nG = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bV = nF + nG<<4
fl:
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+8)))
	if nH != 4 {
		ag = 2147483647
		goto aj
	}
	nI = *(*int32)(unsafe.Add(a, uint32(bV)))
	ag = nI
	goto aj
fk:
	nE = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bV = nE
	goto fl
eG:
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if nL&2 != 0 {
		goto fm
	}
	nN = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	nO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bX = nN + nO<<4
fn:
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+8)))
	if nP != 4 {
		T = 2147483647
		goto ak
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(bX)))
	T = nQ
	goto ak
fm:
	nM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bX = nM
	goto fn
eL:
	eR = af - T
	goto eM
eH:
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if nT&2 != 0 {
		goto fo
	}
	nV = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	nW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	eI = nV + nW<<4
fp:
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(eI)+8)))
	if nX == 4 {
		goto eI
	}
	goto x
fo:
	nU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	eI = nU
	goto fp
eJ:
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if n0&2 != 0 {
		goto fq
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	n3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	eM = n2 + n3<<4
fr:
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(eM)+8)))
	if n4 == 4 {
		goto eK
	}
	goto x
fq:
	n1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	eM = n1
	goto fr
eR:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = ag - S
	goto u
eN:
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if n8&2 != 0 {
		goto fs
	}
	oa = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	ob = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	eS = oa + ob<<4
ft:
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(eS)+8)))
	if oc == 4 {
		goto eO
	}
	goto y
fs:
	n9 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	eS = n9
	goto ft
eP:
	of = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if of&2 != 0 {
		goto fu
	}
	oh = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	oi = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	eW = oh + oi<<4
fv:
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(eW)+8)))
	if oj == 4 {
		goto eQ
	}
	goto y
fu:
	og = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	eW = og
	goto fv
eg:
	om = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if om&2 != 0 {
		goto fw
	}
	oo = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	op = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	e1 = oo + op<<4
fx:
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(e1)+8)))
	if oq == 4 {
		goto ei
	}
	return 0
fw:
	on = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	e1 = on
	goto fx
eh:
	return 0
ej:
	os = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if os&2 != 0 {
		goto fy
	}
	ou = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	ov = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	e4 = ou + ov<<4
fz:
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(e4)+8)))
	if ow == 4 {
		goto ek
	}
	b = c
	goto a
fy:
	ot = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	e4 = ot
	goto fz
el:
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if oy&2 != 0 {
		goto fA
	}
	oA = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	oB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bZ = oA + oB<<4
fB:
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+8)))
	if oC != 4 {
		aJ = -2147483648
		goto ad
	}
	oD = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aJ = oD
	goto ad
fA:
	oz = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bZ = oz
	goto fB
em:
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if oG&2 != 0 {
		goto fC
	}
	oI = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	oJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	b1 = oI + oJ<<4
fD:
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+8)))
	if oK != 4 {
		aK = -2147483648
		goto ae
	}
	oL = *(*int32)(unsafe.Add(a, uint32(b1)))
	aK = oL
	goto ae
fC:
	oH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	b1 = oH
	goto fD
en:
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if oO&2 != 0 {
		goto fE
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	oR = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b3 = oQ + oR<<4
fF:
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+8)))
	if oS != 4 {
		aL = 2147483647
		goto af
	}
	oT = *(*int32)(unsafe.Add(a, uint32(b3)))
	aL = oT
	goto af
fE:
	oP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b3 = oP
	goto fF
eo:
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if oW&2 != 0 {
		goto fG
	}
	oY = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	oZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	b5 = oY + oZ<<4
fH:
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+8)))
	if o0 != 4 {
		aM = 2147483647
		goto ag
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aM = o1
	goto ag
fG:
	oX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	b5 = oX
	goto fH
ex:
	if base.I32_wrap_i64(int64(uint64(dL)>>32)) != b7>>31 {
		goto fI
	}
	aX = b7
fJ:
	if base.I32_wrap_i64(int64(uint64(dO)>>(uint(aQ)%64))) != ca>>(uint(aN)%32) {
		goto fK
	}
	aY = ca
fL:
	if aY < aX {
		goto fM
	}
	cb = aY
fN:
	if base.I32_wrap_i64(int64(uint64(dN)>>(uint(aQ)%64))) != b9>>(uint(aN)%32) {
		goto fO
	}
	aZ = b9
fP:
	if base.I32_wrap_i64(int64(uint64(dM)>>(uint(aQ)%64))) != b8>>(uint(aN)%32) {
		goto fQ
	}
	a0 = b8
fR:
	if a0 < aZ {
		goto fS
	}
	cc = a0
fT:
	if cc < cb {
		goto fU
	}
	fB = cc
fV:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = fB
	if aX < aY {
		goto fW
	}
	cd = aY
fX:
	if aZ < a0 {
		goto fY
	}
	ce = a0
fZ:
	if cd < ce {
		goto f0
	}
	fC = ce
f1:
	*(*int32)(unsafe.Add(a, uint32(l5))) = fC
	return 1
ep:
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if o4&2 != 0 {
		goto f2
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	o7 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fj = o6 + o7<<4
f3:
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(fj)+8)))
	if o8 == 4 {
		goto eq
	}
	goto o
f2:
	o5 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fj = o5
	goto f3
er:
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if pb&2 != 0 {
		goto f4
	}
	pd = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	pe = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	fn = pd + pe<<4
f5:
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(fn)+8)))
	if pf == 4 {
		goto es
	}
	goto o
f4:
	pc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	fn = pc
	goto f5
et:
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if pi&2 != 0 {
		goto f6
	}
	pk = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	pl = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fr = pk + pl<<4
f7:
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(fr)+8)))
	if pm == 4 {
		goto eu
	}
	goto o
f6:
	pj = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fr = pj
	goto f7
ev:
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if pp&2 != 0 {
		goto f8
	}
	pr = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	ps = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	fw = pr + ps<<4
f9:
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(fw)+8)))
	if pt == 4 {
		fA = fv
		goto ew
	}
	goto o
f8:
	pq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	fw = pq
	goto f9
fI:
	aX = 0
	goto fJ
fK:
	aY = 0
	goto fL
fM:
	cb = aX
	goto fN
fO:
	aZ = 0
	goto fP
fQ:
	a0 = 0
	goto fR
fS:
	cc = aZ
	goto fT
fU:
	fB = cb
	goto fV
fW:
	cd = aX
	goto fX
fY:
	ce = aZ
	goto fZ
f0:
	fC = cd
	goto f1
dZ:
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if pA&2 != 0 {
		goto ga
	}
	pC = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	pD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fD = pC + pD<<4
gb:
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(fD)+8)))
	if pE == 4 {
		goto d1
	}
	return 0
ga:
	pB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fD = pB
	goto gb
d0:
	return 0
d2:
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if pG&2 != 0 {
		goto gc
	}
	pI = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	pJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	fG = pI + pJ<<4
gd:
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(fG)+8)))
	if pK == 4 {
		goto d3
	}
	b = c
	goto a
gc:
	pH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	fG = pH
	goto gd
d4:
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if pM&2 != 0 {
		goto ge
	}
	pO = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	pP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cf = pO + pP<<4
gf:
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+8)))
	if pQ != 4 {
		U = -2147483648
		goto Z
	}
	pR = *(*int32)(unsafe.Add(a, uint32(cf)))
	U = pR
	goto Z
ge:
	pN = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cf = pN
	goto gf
d5:
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if pU&2 != 0 {
		goto gg
	}
	pW = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	pX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ch = pW + pX<<4
gh:
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+8)))
	if pY != 4 {
		V = -2147483648
		goto aa
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(ch)))
	V = pZ
	goto aa
gg:
	pV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ch = pV
	goto gh
d6:
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if p2&2 != 0 {
		goto gi
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	p5 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cj = p4 + p5<<4
gj:
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+8)))
	if p6 != 4 {
		aa = 2147483647
		goto ab
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(cj)))
	aa = p7
	goto ab
gi:
	p3 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cj = p3
	goto gj
d7:
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if qa&2 != 0 {
		goto gk
	}
	qc = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	qd = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cl = qc + qd<<4
gl:
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+8)))
	if qe != 4 {
		O = 2147483647
		goto ac
	}
	qf = *(*int32)(unsafe.Add(a, uint32(cl)))
	O = qf
	goto ac
gk:
	qb = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cl = qb
	goto gl
ay:
	ar = base.I32_div_s(U, V)
	as = base.I32_div_s(U, O)
	if as < ar {
		goto gm
	}
	cn = as
gn:
	at = base.I32_div_s(aa, V)
	au = base.I32_div_s(aa, O)
	if au < at {
		goto gp
	}
	co = au
gq:
	if co < cn {
		goto gr
	}
	cp = co
gs:
	if U-ar*V != 0 {
		goto gt
	}
	gc = 0
gu:
	bl = gc + ar
	if U-as*O != 0 {
		goto gv
	}
	gd = 0
gw:
	bm = gd + as
	if bm < bl {
		goto gx
	}
	cq = bm
gy:
	if aa-at*V != 0 {
		goto gz
	}
	ge = 0
gA:
	bn = ge + at
	if aa-au*O != 0 {
		goto gB
	}
	gf = 0
gC:
	bo = gf + au
	if bo < bn {
		goto gD
	}
	cr = bo
gE:
	if cr < cq {
		goto gF
	}
	cs = cr
gG:
	if cs < cp {
		goto gH
	}
	gg = cs
gI:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = gg
	if ar < as {
		goto gJ
	}
	ct = as
gK:
	if at < au {
		goto gL
	}
	cu = au
gM:
	if ct < cu {
		goto gN
	}
	cv = cu
gO:
	if bl < bm {
		goto gP
	}
	cw = bm
gQ:
	if bn < bo {
		goto gR
	}
	cx = bo
gS:
	if cw < cx {
		goto gT
	}
	cy = cx
gU:
	if cv < cy {
		goto gV
	}
	gh = cy
gW:
	*(*int32)(unsafe.Add(a, uint32(l5))) = gh
	return 1
d8:
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if qi&2 != 0 {
		goto gX
	}
	qk = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	ql = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fV = qk + ql<<4
gY:
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(fV)+8)))
	if qm == 4 {
		goto d9
	}
	goto n
gX:
	qj = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fV = qj
	goto gY
ea:
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if qp&2 != 0 {
		goto gZ
	}
	qr = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	qs = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	fZ = qr + qs<<4
g0:
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(fZ)+8)))
	if qt == 4 {
		goto eb
	}
	goto n
gZ:
	qq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	fZ = qq
	goto g0
ec:
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if qw&2 != 0 {
		goto g1
	}
	qy = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	qz = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f3 = qy + qz<<4
g2:
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(f3)+8)))
	if qA == 4 {
		goto ed
	}
	goto n
g1:
	qx = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f3 = qx
	goto g2
ee:
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if qD&2 != 0 {
		goto g3
	}
	qF = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	qG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f7 = qF + qG<<4
g4:
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(f7)+8)))
	if qH == 4 {
		goto ef
	}
	goto n
g3:
	qE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f7 = qE
	goto g4
gm:
	cn = ar
	goto gn
gp:
	co = at
	goto gq
gr:
	cp = cn
	goto gs
gt:
	gc = ar>>31 | 1
	goto gu
gv:
	gd = as>>31 | 1
	goto gw
gx:
	cq = bl
	goto gy
gz:
	ge = at>>31 | 1
	goto gA
gB:
	gf = au>>31 | 1
	goto gC
gD:
	cr = bn
	goto gE
gF:
	cs = cq
	goto gG
gH:
	gg = cp
	goto gI
gJ:
	ct = ar
	goto gK
gL:
	cu = at
	goto gM
gN:
	cv = ct
	goto gO
gP:
	cw = bl
	goto gQ
gR:
	cx = bn
	goto gS
gT:
	cy = cw
	goto gU
gV:
	gh = cv
	goto gW
dM:
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if qL&2 != 0 {
		goto g5
	}
	qN = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	qO = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	gi = qN + qO<<4
g6:
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(gi)+8)))
	if qP == 4 {
		goto dO
	}
	return 0
g5:
	qM = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	gi = qM
	goto g6
dN:
	return 0
dP:
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if qR&2 != 0 {
		goto g7
	}
	qT = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	qU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	gl = qT + qU<<4
g8:
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(gl)+8)))
	if qV == 4 {
		goto dR
	}
	return 0
g7:
	qS = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	gl = qS
	goto g8
dQ:
	return 0
dS:
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if qX&2 != 0 {
		goto g9
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	q0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	gp = qZ + q0<<4
ha:
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(gp)+8)))
	if q1 == 4 {
		goto dT
	}
	goto t
g9:
	qY = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	gp = qY
	goto ha
dU:
	q4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if q4&2 != 0 {
		goto hb
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	q7 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	gt = q6 + q7<<4
hc:
	q8 = int32(*(*uint8)(unsafe.Add(a, uint32(gt)+8)))
	if q8 == 4 {
		goto dV
	}
	goto t
hb:
	q5 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	gt = q5
	goto hc
dW:
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if rb&2 != 0 {
		goto hd
	}
	rd = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	re = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	gx = rd + re<<4
he:
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(gx)+8)))
	if rf == 4 {
		goto dX
	}
	goto t
hd:
	rc = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	gx = rc
	goto he
dY:
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if ri&2 != 0 {
		goto hf
	}
	rk = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	rl = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	gB = rk + rl<<4
hg:
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(gB)+8)))
	if rm != 4 {
		goto t
	}
	goto at
hf:
	rj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	gB = rj
	goto hg
dA:
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if rp&2 != 0 {
		goto hh
	}
	rr = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	rs = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	gF = rr + rs<<4
hi:
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(gF)+8)))
	if rt == 4 {
		goto dC
	}
	return 0
hh:
	rq = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	gF = rq
	goto hi
dB:
	return 0
dD:
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if rv&2 != 0 {
		goto hj
	}
	rx = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	ry = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	gI = rx + ry<<4
hk:
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(gI)+8)))
	if rz == 4 {
		goto dE
	}
	b = c
	goto a
hj:
	rw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	gI = rw
	goto hk
dF:
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if rB&2 != 0 {
		goto hl
	}
	rD = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	rE = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	gL = rD + rE<<4
hm:
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(gL)+8)))
	if rF == 4 {
		goto dG
	}
	goto s
hl:
	rC = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	gL = rC
	goto hm
dH:
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if rI&2 != 0 {
		goto hn
	}
	rK = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	rL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	gP = rK + rL<<4
ho:
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(gP)+8)))
	if rM == 4 {
		goto dI
	}
	goto s
hn:
	rJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	gP = rJ
	goto ho
dJ:
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if rP&2 != 0 {
		goto hp
	}
	rR = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	rS = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	gT = rR + rS<<4
hq:
	rT = int32(*(*uint8)(unsafe.Add(a, uint32(gT)+8)))
	if rT == 4 {
		goto dK
	}
	goto s
hp:
	rQ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	gT = rQ
	goto hq
dL:
	rW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if rW&2 != 0 {
		goto hr
	}
	rY = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	rZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	gX = rY + rZ<<4
hs:
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(gX)+8)))
	if r0 != 4 {
		goto s
	}
	goto au
hr:
	rX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	gX = rX
	goto hs
do:
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if r3&2 != 0 {
		goto ht
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	r6 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g1 = r5 + r6<<4
hu:
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(g1)+8)))
	if r7 == 4 {
		goto dq
	}
	return 0
ht:
	r4 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g1 = r4
	goto hu
dp:
	return 0
dr:
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if r9&2 != 0 {
		goto hv
	}
	sb = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	sc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	g4 = sb + sc<<4
hw:
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(g4)+8)))
	if sd == 4 {
		goto ds
	}
	b = c
	goto a
hv:
	sa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	g4 = sa
	goto hw
dt:
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if sf&2 != 0 {
		goto hx
	}
	sh = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	si = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g7 = sh + si<<4
hy:
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(g7)+8)))
	if sj == 4 {
		goto du
	}
	goto r
hx:
	sg = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g7 = sg
	goto hy
dv:
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if sm&2 != 0 {
		goto hz
	}
	so = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	sp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	hb = so + sp<<4
hA:
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(hb)+8)))
	if sq == 4 {
		goto dw
	}
	goto r
hz:
	sn = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	hb = sn
	goto hA
dx:
	st = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if st&2 != 0 {
		goto hB
	}
	sv = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	sw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	hf = sv + sw<<4
hC:
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(hf)+8)))
	if sx == 4 {
		goto dy
	}
	goto r
hB:
	su = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	hf = su
	goto hC
dz:
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if sA&2 != 0 {
		goto hD
	}
	sC = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	sD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	hj = sC + sD<<4
hE:
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(hj)+8)))
	if sE != 4 {
		goto r
	}
	goto av
hD:
	sB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	hj = sB
	goto hE
dc:
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if sH&2 != 0 {
		goto hF
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	sK = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	hn = sJ + sK<<4
hG:
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(hn)+8)))
	if sL == 4 {
		goto de
	}
	return 0
hF:
	sI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	hn = sI
	goto hG
dd:
	return 0
df:
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if sN&2 != 0 {
		goto hH
	}
	sP = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	sQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	hq = sP + sQ<<4
hI:
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(hq)+8)))
	if sR == 4 {
		goto dg
	}
	b = c
	goto a
hH:
	sO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	hq = sO
	goto hI
dh:
	sT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if sT&2 != 0 {
		goto hJ
	}
	sV = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	sW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ht = sV + sW<<4
hK:
	sX = int32(*(*uint8)(unsafe.Add(a, uint32(ht)+8)))
	if sX == 4 {
		goto di
	}
	goto q
hJ:
	sU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ht = sU
	goto hK
dj:
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if s0&2 != 0 {
		goto hL
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	s3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	hx = s2 + s3<<4
hM:
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(hx)+8)))
	if s4 == 4 {
		goto dk
	}
	goto q
hL:
	s1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	hx = s1
	goto hM
dl:
	s7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if s7&2 != 0 {
		goto hN
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	ta = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	hB = s9 + ta<<4
hO:
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(hB)+8)))
	if tb == 4 {
		goto dm
	}
	goto q
hN:
	s8 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	hB = s8
	goto hO
dn:
	te = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if te&2 != 0 {
		goto hP
	}
	tg = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	th = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	hF = tg + th<<4
hQ:
	ti = int32(*(*uint8)(unsafe.Add(a, uint32(hF)+8)))
	if ti != 4 {
		goto q
	}
	goto aw
hP:
	tf = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	hF = tf
	goto hQ
c0:
	tl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if tl&2 != 0 {
		goto hR
	}
	tn = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	to = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	hJ = tn + to<<4
hS:
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(hJ)+8)))
	if tp == 4 {
		goto c2
	}
	return 0
hR:
	tm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	hJ = tm
	goto hS
c1:
	return 0
c3:
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if tr&2 != 0 {
		goto hT
	}
	tt = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	tu = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	hM = tt + tu<<4
hU:
	tv = int32(*(*uint8)(unsafe.Add(a, uint32(hM)+8)))
	if tv == 4 {
		goto c4
	}
	b = c
	goto a
hT:
	ts = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	hM = ts
	goto hU
c5:
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if tx&2 != 0 {
		goto hV
	}
	tz = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	tA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	hP = tz + tA<<4
hW:
	tB = int32(*(*uint8)(unsafe.Add(a, uint32(hP)+8)))
	if tB == 4 {
		goto c6
	}
	goto p
hV:
	ty = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	hP = ty
	goto hW
c7:
	tE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if tE&2 != 0 {
		goto hX
	}
	tG = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	tH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	hT = tG + tH<<4
hY:
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(hT)+8)))
	if tI == 4 {
		goto c8
	}
	goto p
hX:
	tF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	hT = tF
	goto hY
c9:
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if tL&2 != 0 {
		goto hZ
	}
	tN = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	tO = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	hX = tN + tO<<4
h0:
	tP = int32(*(*uint8)(unsafe.Add(a, uint32(hX)+8)))
	if tP == 4 {
		goto da
	}
	goto p
hZ:
	tM = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	hX = tM
	goto h0
db:
	tS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if tS&2 != 0 {
		goto h1
	}
	tU = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	tV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h1 = tU + tV<<4
h2:
	tW = int32(*(*uint8)(unsafe.Add(a, uint32(h1)+8)))
	if tW != 4 {
		goto p
	}
	goto ax
h1:
	tT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h1 = tT
	goto h2
cP:
	tZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if tZ&2 != 0 {
		goto h3
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	t2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cz = t1 + t2<<4
h4:
	t3 = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+8)))
	if t3 != 4 {
		i = -2147483648
		goto W
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(cz)))
	i = t4
	goto W
h3:
	t0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cz = t0
	goto h4
cQ:
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if t7&2 != 0 {
		goto h5
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	ua = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cB = t9 + ua<<4
h6:
	ub = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+8)))
	if ub != 4 {
		h = -2147483648
		goto X
	}
	uc = *(*int32)(unsafe.Add(a, uint32(cB)))
	h = uc
	goto X
h5:
	t8 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cB = t8
	goto h6
cR:
	uf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if uf&2 != 0 {
		goto h7
	}
	uh = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	ui = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cD = uh + ui<<4
h8:
	uj = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+8)))
	if uj != 4 {
		d = 2147483647
		goto Y
	}
	uk = *(*int32)(unsafe.Add(a, uint32(cD)))
	d = uk
	goto Y
h7:
	ug = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cD = ug
	goto h8
cS:
	un = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if un&2 != 0 {
		goto h9
	}
	up = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	uq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cF = up + uq<<4
ia:
	ur = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+8)))
	if ur != 4 {
		I = 2147483647
		goto ao
	}
	J = *(*int32)(unsafe.Add(a, uint32(cF)))
	switch int32(uint32(h)>>30)&2 | (int32(uint32(d)>>29)&4 | int32(uint32(i)>>28)&8) | int32(uint32(J)>>31) {
	case 0, 3, 12, 15:
		goto ib
	default:
	case 2:
		goto ic
	case 8:
		goto id
	case 10:
		goto ie
	case 11:
		goto ig
	case 14:
		goto ih
	}
ii:
	goto u
h9:
	uo = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cF = uo
	goto ia
al:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = bd
	goto ii
az:
	*(*int32)(unsafe.Add(a, uint32(l5))) = iP & h
	if J < d {
		goto ij
	}
	iQ = J
ik:
	bd = iQ
	goto al
b:
	iP = (0 - p) & (i | p)
	goto az
C:
	bd = ah & ai
	goto al
aA:
	*(*int32)(unsafe.Add(a, uint32(l5))) = iH & h
	iI = -1
	iJ = J & (d ^ iI)
	iK = d & (J ^ iI)
	ax = -2147483648
il:
	if ax&iK != 0 {
		goto im
	}
	if ax&iJ == 0 {
		goto aB
	}
	iL = J | (ax ^ -1)
	if uint32(iL) < uint32(h) {
		goto aB
	}
	ah = d
	ai = iL
	goto C
c:
	iH = (0 - o) & (i | o)
	goto aA
ih:
	iu = 0
	y = i | h
	if iu <= y {
		j = -2147483648
		goto l
	}
	if uint32(y) < 3221225472 {
		j = 1073741824
		goto l
	}
	if uint32(y) < 3758096384 {
		j = 536870912
		goto l
	}
	if uint32(y) < 4026531840 {
		j = 268435456
		goto l
	}
	if uint32(y) < 4160749568 {
		j = 134217728
		goto l
	}
	if uint32(y) < 4227858432 {
		j = 67108864
		goto l
	}
	if uint32(y) < 4261412864 {
		j = 33554432
		goto l
	}
	if uint32(y) < 4278190080 {
		j = 16777216
		goto l
	}
	if uint32(y) < 4286578688 {
		j = 8388608
		goto l
	}
	if uint32(y) < 4290772992 {
		j = 4194304
		goto l
	}
	if uint32(y) < 4292870144 {
		j = 2097152
		goto l
	}
	if uint32(y) < 4293918720 {
		j = 1048576
		goto l
	}
	if uint32(y) < 4294443008 {
		j = 524288
		goto l
	}
	if uint32(y) < 4294705152 {
		j = 262144
		goto l
	}
	if uint32(y) < 4294836224 {
		j = 131072
		goto l
	}
	if uint32(y) < 4294901760 {
		j = 65536
		goto l
	}
	if uint32(y) < 4294934528 {
		j = 32768
		goto l
	}
	if uint32(y) < 4294950912 {
		j = 16384
		goto l
	}
	if uint32(y) < 4294959104 {
		j = 8192
		goto l
	}
	if uint32(y) < 4294963200 {
		j = 4096
		goto l
	}
	if uint32(y) < 4294965248 {
		j = 2048
		goto l
	}
	if uint32(y) < 4294966272 {
		j = 1024
		goto l
	}
	if uint32(y) < 4294966784 {
		j = 512
		goto l
	}
	if uint32(y) < 4294967040 {
		j = 256
		goto l
	}
	if uint32(y) < 4294967168 {
		j = 128
		goto l
	}
	if uint32(y) < 4294967232 {
		j = 64
		goto l
	}
	if uint32(y) < 4294967264 {
		j = 32
		goto l
	}
	if uint32(y) < 4294967280 {
		j = 16
		goto l
	}
	if uint32(y) < 4294967288 {
		j = 8
		goto l
	}
	if uint32(y) < 4294967292 {
		j = 4
		goto l
	}
	if uint32(y) < 4294967294 {
		j = 2
		goto l
	}
	if y == -1 {
		ix = h
		goto in
	}
	j = 1
l:
	iv = iu - j
	iw = iv & (i | j)
	if uint32(iw) <= uint32(d) {
		iy = h
		iz = iw
		goto io
	}
	ix = (h | j) & iv
in:
	iy = ix
	iz = i
io:
	*(*int32)(unsafe.Add(a, uint32(l5))) = iy & iz
	iA = -1
	iB = J & (d ^ iA)
	iC = d & (J ^ iA)
	aw = -2147483648
ip:
	if aw&iC != 0 {
		goto iq
	}
	if aw&iB == 0 {
		goto aC
	}
	iG = aw
ir:
	ah = d
	ai = J | (iG ^ -1)
	goto C
ig:
	x = i | h
	if 0 <= x {
		goto is
	}
	if uint32(x) < 3221225472 {
		goto it
	}
	if uint32(x) < 3758096384 {
		goto iu
	}
	if uint32(x) < 4026531840 {
		goto iv
	}
	if uint32(x) < 4160749568 {
		goto iw
	}
	if uint32(x) < 4227858432 {
		goto ix
	}
	if uint32(x) < 4261412864 {
		goto iy
	}
	if uint32(x) < 4278190080 {
		goto iz
	}
	if uint32(x) < 4286578688 {
		goto iA
	}
	if uint32(x) < 4290772992 {
		goto iB
	}
	if uint32(x) < 4292870144 {
		goto iC
	}
	if uint32(x) < 4293918720 {
		goto iD
	}
	if uint32(x) < 4294443008 {
		goto iE
	}
	if uint32(x) < 4294705152 {
		goto iF
	}
	if uint32(x) < 4294836224 {
		goto iG
	}
	if uint32(x) < 4294901760 {
		goto iH
	}
	if uint32(x) < 4294934528 {
		goto iI
	}
	if uint32(x) < 4294950912 {
		goto iJ
	}
	if uint32(x) < 4294959104 {
		goto iK
	}
	if uint32(x) < 4294963200 {
		goto iL
	}
	if uint32(x) < 4294965248 {
		goto iM
	}
	if uint32(x) < 4294966272 {
		goto iN
	}
	if uint32(x) < 4294966784 {
		goto iO
	}
	if uint32(x) < 4294967040 {
		goto iP
	}
	if uint32(x) < 4294967168 {
		goto iQ
	}
	if uint32(x) < 4294967232 {
		goto iR
	}
	if uint32(x) < 4294967264 {
		goto iS
	}
	if uint32(x) < 4294967280 {
		goto iT
	}
	if uint32(x) < 4294967288 {
		goto iU
	}
	if uint32(x) < 4294967292 {
		goto iV
	}
	if uint32(x) < 4294967294 {
		goto iW
	}
	if x == -1 {
		iH = i
		goto aA
	}
	o = 1
	goto c
ie:
	w = i | h
	if 0 <= w {
		goto iX
	}
	if uint32(w) < 3221225472 {
		goto iY
	}
	if uint32(w) < 3758096384 {
		goto iZ
	}
	if uint32(w) < 4026531840 {
		goto i0
	}
	if uint32(w) < 4160749568 {
		goto i1
	}
	if uint32(w) < 4227858432 {
		goto i2
	}
	if uint32(w) < 4261412864 {
		goto i3
	}
	if uint32(w) < 4278190080 {
		goto i4
	}
	if uint32(w) < 4286578688 {
		goto i5
	}
	if uint32(w) < 4290772992 {
		goto i6
	}
	if uint32(w) < 4292870144 {
		goto i7
	}
	if uint32(w) < 4293918720 {
		goto i8
	}
	if uint32(w) < 4294443008 {
		goto i9
	}
	if uint32(w) < 4294705152 {
		goto ja
	}
	if uint32(w) < 4294836224 {
		goto jb
	}
	if uint32(w) < 4294901760 {
		goto jc
	}
	if uint32(w) < 4294934528 {
		goto jd
	}
	if uint32(w) < 4294950912 {
		goto je
	}
	if uint32(w) < 4294959104 {
		goto jf
	}
	if uint32(w) < 4294963200 {
		goto jg
	}
	if uint32(w) < 4294965248 {
		goto jh
	}
	if uint32(w) < 4294966272 {
		goto ji
	}
	if uint32(w) < 4294966784 {
		goto jj
	}
	if uint32(w) < 4294967040 {
		goto jk
	}
	if uint32(w) < 4294967168 {
		goto jl
	}
	if uint32(w) < 4294967232 {
		goto jm
	}
	if uint32(w) < 4294967264 {
		goto jn
	}
	if uint32(w) < 4294967280 {
		goto jo
	}
	if uint32(w) < 4294967288 {
		goto jp
	}
	if uint32(w) < 4294967292 {
		goto jq
	}
	if uint32(w) < 4294967294 {
		goto jr
	}
	if w == -1 {
		iP = i
		goto az
	}
	p = 1
	goto b
id:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	bd = J
	goto al
ic:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	bd = d
	goto al
ib:
	ie = i | h ^ -1
	av = -2147483648
js:
	if av&ie != 0 {
		goto jt
	}
ju:
	bp = int32(uint32(av) >> 1)
	if bp&ie != 0 {
		goto jv
	}
jw:
	im = int32(uint32(av) >> 2)
	if im != 0 {
		av = im
		goto js
	}
	cG = h
aD:
	cH = cG
	cI = i
aE:
	*(*int32)(unsafe.Add(a, uint32(l5))) = cH & cI
	in = -1
	aO = -2147483648
jx:
	if aO&(d&(J^in)) != 0 {
		goto jy
	}
	if aO&(J&(d^in)) == 0 {
		goto aF
	}
	ip = J | (aO ^ -1)
	if uint32(h) <= uint32(ip) {
		is = d
		it = ip
		goto jz
	}
aF:
	iq = int32(uint32(aO) >> 1)
	if iq != 0 {
		aO = iq
		goto jx
	}
	ir = d
jA:
	is = ir
	it = J
jz:
	bd = is & it
	goto al
jt:
	ig = 0 - av
	ih = ig & (i | av)
	if uint32(ih) <= uint32(d) {
		goto jB
	}
	ii = (h | av) & ig
	if uint32(ii) <= uint32(J) {
		cG = ii
		goto aD
	}
	goto ju
jB:
	cH = h
	cI = ih
	goto aE
jv:
	ij = 0 - bp
	ik = ij & (i | bp)
	if uint32(ik) <= uint32(d) {
		goto jC
	}
	il = (h | bp) & ij
	if uint32(il) <= uint32(J) {
		cG = il
		goto aD
	}
	goto jw
jC:
	cH = h
	cI = ik
	goto aE
jy:
	io = d | (aO ^ -1)
	if uint32(io) < uint32(i) {
		goto aF
	}
	ir = io
	goto jA
iX:
	p = -2147483648
	goto b
iY:
	p = 1073741824
	goto b
iZ:
	p = 536870912
	goto b
i0:
	p = 268435456
	goto b
i1:
	p = 134217728
	goto b
i2:
	p = 67108864
	goto b
i3:
	p = 33554432
	goto b
i4:
	p = 16777216
	goto b
i5:
	p = 8388608
	goto b
i6:
	p = 4194304
	goto b
i7:
	p = 2097152
	goto b
i8:
	p = 1048576
	goto b
i9:
	p = 524288
	goto b
ja:
	p = 262144
	goto b
jb:
	p = 131072
	goto b
jc:
	p = 65536
	goto b
jd:
	p = 32768
	goto b
je:
	p = 16384
	goto b
jf:
	p = 8192
	goto b
jg:
	p = 4096
	goto b
jh:
	p = 2048
	goto b
ji:
	p = 1024
	goto b
jj:
	p = 512
	goto b
jk:
	p = 256
	goto b
jl:
	p = 128
	goto b
jm:
	p = 64
	goto b
jn:
	p = 32
	goto b
jo:
	p = 16
	goto b
jp:
	p = 8
	goto b
jq:
	p = 4
	goto b
jr:
	p = 2
	goto b
is:
	o = -2147483648
	goto c
it:
	o = 1073741824
	goto c
iu:
	o = 536870912
	goto c
iv:
	o = 268435456
	goto c
iw:
	o = 134217728
	goto c
ix:
	o = 67108864
	goto c
iy:
	o = 33554432
	goto c
iz:
	o = 16777216
	goto c
iA:
	o = 8388608
	goto c
iB:
	o = 4194304
	goto c
iC:
	o = 2097152
	goto c
iD:
	o = 1048576
	goto c
iE:
	o = 524288
	goto c
iF:
	o = 262144
	goto c
iG:
	o = 131072
	goto c
iH:
	o = 65536
	goto c
iI:
	o = 32768
	goto c
iJ:
	o = 16384
	goto c
iK:
	o = 8192
	goto c
iL:
	o = 4096
	goto c
iM:
	o = 2048
	goto c
iN:
	o = 1024
	goto c
iO:
	o = 512
	goto c
iP:
	o = 256
	goto c
iQ:
	o = 128
	goto c
iR:
	o = 64
	goto c
iS:
	o = 32
	goto c
iT:
	o = 16
	goto c
iU:
	o = 8
	goto c
iV:
	o = 4
	goto c
iW:
	o = 2
	goto c
aC:
	bq = int32(uint32(aw) >> 1)
	if iC&bq != 0 {
		goto jD
	}
	if bq&iB != 0 {
		iG = bq
		goto ir
	}
jE:
	iF = int32(uint32(aw) >> 2)
	if iF != 0 {
		aw = iF
		goto ip
	}
	ah = d
	ai = J
	goto C
iq:
	iD = d | (aw ^ -1)
	if uint32(iD) < uint32(i) {
		goto aC
	}
	ah = iD
	ai = J
	goto C
jD:
	iE = d | (bq ^ -1)
	if uint32(iE) < uint32(i) {
		goto jE
	}
	ah = iE
	ai = J
	goto C
jF:
	ah = d
	ai = J
	goto C
jG:
	if br&iJ == 0 {
		goto aG
	}
	iN = J | (br ^ -1)
	if uint32(iN) < uint32(h) {
		goto aG
	}
	ah = d
	ai = iN
	goto C
im:
	iM = ax
jH:
	ah = d | (iM ^ -1)
	ai = J
	goto C
aB:
	br = int32(uint32(ax) >> 1)
	if iK&br == 0 {
		goto jG
	}
	iM = br
	goto jH
aG:
	iO = int32(uint32(ax) >> 2)
	if iO != 0 {
		ax = iO
		goto il
	}
	goto jF
ij:
	iQ = d
	goto ik
am:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = be
	goto cZ
aH:
	*(*int32)(unsafe.Add(a, uint32(l5))) = ju & h
	if I < d {
		goto jI
	}
	jv = I
jJ:
	be = jv
	goto am
d:
	ju = (0 - r) & (i | r)
	goto aH
D:
	be = aj & ak
	goto am
aI:
	*(*int32)(unsafe.Add(a, uint32(l5))) = jm & h
	jn = -1
	jo = I & (d ^ jn)
	jp = d & (I ^ jn)
	aA = -2147483648
jK:
	if aA&jp != 0 {
		goto jL
	}
	if aA&jo == 0 {
		goto aJ
	}
	jq = I | (aA ^ -1)
	if uint32(jq) < uint32(h) {
		goto aJ
	}
	aj = d
	ak = jq
	goto D
e:
	jm = (0 - q) & (i | q)
	goto aI
cY:
	i9 = 0
	B = i | h
	if i9 <= B {
		k = -2147483648
		goto m
	}
	if uint32(B) < 3221225472 {
		k = 1073741824
		goto m
	}
	if uint32(B) < 3758096384 {
		k = 536870912
		goto m
	}
	if uint32(B) < 4026531840 {
		k = 268435456
		goto m
	}
	if uint32(B) < 4160749568 {
		k = 134217728
		goto m
	}
	if uint32(B) < 4227858432 {
		k = 67108864
		goto m
	}
	if uint32(B) < 4261412864 {
		k = 33554432
		goto m
	}
	if uint32(B) < 4278190080 {
		k = 16777216
		goto m
	}
	if uint32(B) < 4286578688 {
		k = 8388608
		goto m
	}
	if uint32(B) < 4290772992 {
		k = 4194304
		goto m
	}
	if uint32(B) < 4292870144 {
		k = 2097152
		goto m
	}
	if uint32(B) < 4293918720 {
		k = 1048576
		goto m
	}
	if uint32(B) < 4294443008 {
		k = 524288
		goto m
	}
	if uint32(B) < 4294705152 {
		k = 262144
		goto m
	}
	if uint32(B) < 4294836224 {
		k = 131072
		goto m
	}
	if uint32(B) < 4294901760 {
		k = 65536
		goto m
	}
	if uint32(B) < 4294934528 {
		k = 32768
		goto m
	}
	if uint32(B) < 4294950912 {
		k = 16384
		goto m
	}
	if uint32(B) < 4294959104 {
		k = 8192
		goto m
	}
	if uint32(B) < 4294963200 {
		k = 4096
		goto m
	}
	if uint32(B) < 4294965248 {
		k = 2048
		goto m
	}
	if uint32(B) < 4294966272 {
		k = 1024
		goto m
	}
	if uint32(B) < 4294966784 {
		k = 512
		goto m
	}
	if uint32(B) < 4294967040 {
		k = 256
		goto m
	}
	if uint32(B) < 4294967168 {
		k = 128
		goto m
	}
	if uint32(B) < 4294967232 {
		k = 64
		goto m
	}
	if uint32(B) < 4294967264 {
		k = 32
		goto m
	}
	if uint32(B) < 4294967280 {
		k = 16
		goto m
	}
	if uint32(B) < 4294967288 {
		k = 8
		goto m
	}
	if uint32(B) < 4294967292 {
		k = 4
		goto m
	}
	if uint32(B) < 4294967294 {
		k = 2
		goto m
	}
	if B == -1 {
		jc = h
		goto jM
	}
	k = 1
m:
	ja = i9 - k
	jb = ja & (i | k)
	if uint32(jb) <= uint32(d) {
		jd = h
		je = jb
		goto jN
	}
	jc = (h | k) & ja
jM:
	jd = jc
	je = i
jN:
	*(*int32)(unsafe.Add(a, uint32(l5))) = jd & je
	jf = -1
	jg = I & (d ^ jf)
	jh = d & (I ^ jf)
	az = -2147483648
jO:
	if az&jh != 0 {
		goto jP
	}
	if az&jg == 0 {
		goto aK
	}
	jl = az
jQ:
	aj = d
	ak = I | (jl ^ -1)
	goto D
cX:
	A = i | h
	if 0 <= A {
		goto jR
	}
	if uint32(A) < 3221225472 {
		goto jS
	}
	if uint32(A) < 3758096384 {
		goto jT
	}
	if uint32(A) < 4026531840 {
		goto jU
	}
	if uint32(A) < 4160749568 {
		goto jV
	}
	if uint32(A) < 4227858432 {
		goto jW
	}
	if uint32(A) < 4261412864 {
		goto jX
	}
	if uint32(A) < 4278190080 {
		goto jY
	}
	if uint32(A) < 4286578688 {
		goto jZ
	}
	if uint32(A) < 4290772992 {
		goto j0
	}
	if uint32(A) < 4292870144 {
		goto j1
	}
	if uint32(A) < 4293918720 {
		goto j2
	}
	if uint32(A) < 4294443008 {
		goto j3
	}
	if uint32(A) < 4294705152 {
		goto j4
	}
	if uint32(A) < 4294836224 {
		goto j5
	}
	if uint32(A) < 4294901760 {
		goto j6
	}
	if uint32(A) < 4294934528 {
		goto j7
	}
	if uint32(A) < 4294950912 {
		goto j8
	}
	if uint32(A) < 4294959104 {
		goto j9
	}
	if uint32(A) < 4294963200 {
		goto ka
	}
	if uint32(A) < 4294965248 {
		goto kb
	}
	if uint32(A) < 4294966272 {
		goto kc
	}
	if uint32(A) < 4294966784 {
		goto kd
	}
	if uint32(A) < 4294967040 {
		goto ke
	}
	if uint32(A) < 4294967168 {
		goto kf
	}
	if uint32(A) < 4294967232 {
		goto kg
	}
	if uint32(A) < 4294967264 {
		goto kh
	}
	if uint32(A) < 4294967280 {
		goto ki
	}
	if uint32(A) < 4294967288 {
		goto kj
	}
	if uint32(A) < 4294967292 {
		goto kk
	}
	if uint32(A) < 4294967294 {
		goto kl
	}
	if A == -1 {
		jm = i
		goto aI
	}
	q = 1
	goto e
cW:
	z = i | h
	if 0 <= z {
		goto km
	}
	if uint32(z) < 3221225472 {
		goto kn
	}
	if uint32(z) < 3758096384 {
		goto ko
	}
	if uint32(z) < 4026531840 {
		goto kp
	}
	if uint32(z) < 4160749568 {
		goto kq
	}
	if uint32(z) < 4227858432 {
		goto kr
	}
	if uint32(z) < 4261412864 {
		goto ks
	}
	if uint32(z) < 4278190080 {
		goto kt
	}
	if uint32(z) < 4286578688 {
		goto ku
	}
	if uint32(z) < 4290772992 {
		goto kv
	}
	if uint32(z) < 4292870144 {
		goto kw
	}
	if uint32(z) < 4293918720 {
		goto kx
	}
	if uint32(z) < 4294443008 {
		goto ky
	}
	if uint32(z) < 4294705152 {
		goto kz
	}
	if uint32(z) < 4294836224 {
		goto kA
	}
	if uint32(z) < 4294901760 {
		goto kB
	}
	if uint32(z) < 4294934528 {
		goto kC
	}
	if uint32(z) < 4294950912 {
		goto kD
	}
	if uint32(z) < 4294959104 {
		goto kE
	}
	if uint32(z) < 4294963200 {
		goto kF
	}
	if uint32(z) < 4294965248 {
		goto kG
	}
	if uint32(z) < 4294966272 {
		goto kH
	}
	if uint32(z) < 4294966784 {
		goto kI
	}
	if uint32(z) < 4294967040 {
		goto kJ
	}
	if uint32(z) < 4294967168 {
		goto kK
	}
	if uint32(z) < 4294967232 {
		goto kL
	}
	if uint32(z) < 4294967264 {
		goto kM
	}
	if uint32(z) < 4294967280 {
		goto kN
	}
	if uint32(z) < 4294967288 {
		goto kO
	}
	if uint32(z) < 4294967292 {
		goto kP
	}
	if uint32(z) < 4294967294 {
		goto kQ
	}
	if z == -1 {
		ju = i
		goto aH
	}
	r = 1
	goto d
cV:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	be = I
	goto am
cU:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	be = d
	goto am
cT:
	iU = i | h ^ -1
	ay = -2147483648
kR:
	if ay&iU != 0 {
		goto kS
	}
kT:
	bs = int32(uint32(ay) >> 1)
	if bs&iU != 0 {
		goto kU
	}
kV:
	i1 = int32(uint32(ay) >> 2)
	if i1 != 0 {
		ay = i1
		goto kR
	}
	cK = h
aL:
	cL = cK
	cM = i
aM:
	*(*int32)(unsafe.Add(a, uint32(l5))) = cL & cM
	i2 = -1
	aP = -2147483648
kW:
	if aP&(d&(I^i2)) != 0 {
		goto kX
	}
	if aP&(I&(d^i2)) == 0 {
		goto aN
	}
	i4 = I | (aP ^ -1)
	if uint32(h) <= uint32(i4) {
		i7 = d
		i8 = i4
		goto kY
	}
aN:
	i5 = int32(uint32(aP) >> 1)
	if i5 != 0 {
		aP = i5
		goto kW
	}
	i6 = d
kZ:
	i7 = i6
	i8 = I
kY:
	be = i7 & i8
	goto am
kS:
	iV = 0 - ay
	iW = iV & (i | ay)
	if uint32(iW) <= uint32(d) {
		goto k0
	}
	iX = (h | ay) & iV
	if uint32(iX) <= uint32(I) {
		cK = iX
		goto aL
	}
	goto kT
k0:
	cL = h
	cM = iW
	goto aM
kU:
	iY = 0 - bs
	iZ = iY & (i | bs)
	if uint32(iZ) <= uint32(d) {
		goto k1
	}
	i0 = (h | bs) & iY
	if uint32(i0) <= uint32(I) {
		cK = i0
		goto aL
	}
	goto kV
k1:
	cL = h
	cM = iZ
	goto aM
kX:
	i3 = d | (aP ^ -1)
	if uint32(i3) < uint32(i) {
		goto aN
	}
	i6 = i3
	goto kZ
km:
	r = -2147483648
	goto d
kn:
	r = 1073741824
	goto d
ko:
	r = 536870912
	goto d
kp:
	r = 268435456
	goto d
kq:
	r = 134217728
	goto d
kr:
	r = 67108864
	goto d
ks:
	r = 33554432
	goto d
kt:
	r = 16777216
	goto d
ku:
	r = 8388608
	goto d
kv:
	r = 4194304
	goto d
kw:
	r = 2097152
	goto d
kx:
	r = 1048576
	goto d
ky:
	r = 524288
	goto d
kz:
	r = 262144
	goto d
kA:
	r = 131072
	goto d
kB:
	r = 65536
	goto d
kC:
	r = 32768
	goto d
kD:
	r = 16384
	goto d
kE:
	r = 8192
	goto d
kF:
	r = 4096
	goto d
kG:
	r = 2048
	goto d
kH:
	r = 1024
	goto d
kI:
	r = 512
	goto d
kJ:
	r = 256
	goto d
kK:
	r = 128
	goto d
kL:
	r = 64
	goto d
kM:
	r = 32
	goto d
kN:
	r = 16
	goto d
kO:
	r = 8
	goto d
kP:
	r = 4
	goto d
kQ:
	r = 2
	goto d
jR:
	q = -2147483648
	goto e
jS:
	q = 1073741824
	goto e
jT:
	q = 536870912
	goto e
jU:
	q = 268435456
	goto e
jV:
	q = 134217728
	goto e
jW:
	q = 67108864
	goto e
jX:
	q = 33554432
	goto e
jY:
	q = 16777216
	goto e
jZ:
	q = 8388608
	goto e
j0:
	q = 4194304
	goto e
j1:
	q = 2097152
	goto e
j2:
	q = 1048576
	goto e
j3:
	q = 524288
	goto e
j4:
	q = 262144
	goto e
j5:
	q = 131072
	goto e
j6:
	q = 65536
	goto e
j7:
	q = 32768
	goto e
j8:
	q = 16384
	goto e
j9:
	q = 8192
	goto e
ka:
	q = 4096
	goto e
kb:
	q = 2048
	goto e
kc:
	q = 1024
	goto e
kd:
	q = 512
	goto e
ke:
	q = 256
	goto e
kf:
	q = 128
	goto e
kg:
	q = 64
	goto e
kh:
	q = 32
	goto e
ki:
	q = 16
	goto e
kj:
	q = 8
	goto e
kk:
	q = 4
	goto e
kl:
	q = 2
	goto e
aK:
	bt = int32(uint32(az) >> 1)
	if jh&bt != 0 {
		goto k2
	}
	if bt&jg != 0 {
		jl = bt
		goto jQ
	}
k3:
	jk = int32(uint32(az) >> 2)
	if jk != 0 {
		az = jk
		goto jO
	}
	aj = d
	ak = I
	goto D
jP:
	ji = d | (az ^ -1)
	if uint32(ji) < uint32(i) {
		goto aK
	}
	aj = ji
	ak = I
	goto D
k2:
	jj = d | (bt ^ -1)
	if uint32(jj) < uint32(i) {
		goto k3
	}
	aj = jj
	ak = I
	goto D
k4:
	aj = d
	ak = I
	goto D
k5:
	if bu&jo == 0 {
		goto aO
	}
	js = I | (bu ^ -1)
	if uint32(js) < uint32(h) {
		goto aO
	}
	aj = d
	ak = js
	goto D
jL:
	jr = aA
k6:
	aj = d | (jr ^ -1)
	ak = I
	goto D
aJ:
	bu = int32(uint32(aA) >> 1)
	if jp&bu == 0 {
		goto k5
	}
	jr = bu
	goto k6
aO:
	jt = int32(uint32(aA) >> 2)
	if jt != 0 {
		aA = jt
		goto jK
	}
	goto k4
jI:
	jv = d
	goto jJ
cE:
	uu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if uu&2 != 0 {
		goto k7
	}
	uw = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	ux = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cN = uw + ux<<4
k8:
	uy = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+8)))
	if uy != 4 {
		f = -2147483648
		goto T
	}
	uz = *(*int32)(unsafe.Add(a, uint32(cN)))
	f = uz
	goto T
k7:
	uv = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cN = uv
	goto k8
cF:
	uC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if uC&2 != 0 {
		goto k9
	}
	uE = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	uF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cP = uE + uF<<4
la:
	uG = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+8)))
	if uG != 4 {
		e = -2147483648
		goto U
	}
	uH = *(*int32)(unsafe.Add(a, uint32(cP)))
	e = uH
	goto U
k9:
	uD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cP = uD
	goto la
cG:
	uK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if uK&2 != 0 {
		goto lb
	}
	uM = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	uN = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cR = uM + uN<<4
lc:
	uO = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+8)))
	if uO != 4 {
		g = 2147483647
		goto V
	}
	uP = *(*int32)(unsafe.Add(a, uint32(cR)))
	g = uP
	goto V
lb:
	uL = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cR = uL
	goto lc
cH:
	uS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if uS&2 != 0 {
		goto ld
	}
	uU = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	uV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cT = uU + uV<<4
le:
	uW = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+8)))
	if uW != 4 {
		K = 2147483647
		goto an
	}
	L = *(*int32)(unsafe.Add(a, uint32(cT)))
	switch int32(uint32(e)>>30)&2 | (int32(uint32(g)>>29)&4 | int32(uint32(f)>>28)&8) | int32(uint32(L)>>31) {
	case 0, 3, 12, 15:
		goto lf
	default:
	case 2:
		goto lg
	case 8:
		goto lh
	case 10:
		goto li
	case 11:
		goto lj
	case 14:
		goto lk
	}
ll:
	goto u
ld:
	uT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cT = uT
	goto le
A:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = ab
	goto ll
ap:
	*(*int32)(unsafe.Add(a, uint32(l5))) = cZ | c0
	E = g & L
	if E < 0 {
		goto lm
	}
	if 1073741823 < uint32(E) {
		goto ln
	}
	if 536870911 < uint32(E) {
		goto lo
	}
	if 268435455 < uint32(E) {
		goto lp
	}
	if 134217727 < uint32(E) {
		goto lq
	}
	if 67108863 < uint32(E) {
		goto lr
	}
	if 33554431 < uint32(E) {
		goto ls
	}
	if 16777215 < uint32(E) {
		goto lt
	}
	if 8388607 < uint32(E) {
		goto lu
	}
	if 4194303 < uint32(E) {
		goto lv
	}
	if 2097151 < uint32(E) {
		goto lw
	}
	if 1048575 < uint32(E) {
		goto lx
	}
	if 524287 < uint32(E) {
		goto ly
	}
	if 262143 < uint32(E) {
		goto lz
	}
	if 131071 < uint32(E) {
		goto lA
	}
	if 65535 < uint32(E) {
		goto lB
	}
	if 32767 < uint32(E) {
		goto lC
	}
	if 16383 < uint32(E) {
		goto lD
	}
	if 8191 < uint32(E) {
		goto lE
	}
	if 4095 < uint32(E) {
		goto lF
	}
	if 2047 < uint32(E) {
		goto lG
	}
	if 1023 < uint32(E) {
		goto lH
	}
	if 511 < uint32(E) {
		goto lI
	}
	if 255 < uint32(E) {
		goto lJ
	}
	if 127 < uint32(E) {
		goto lK
	}
	if 63 < uint32(E) {
		goto lL
	}
	if 31 < uint32(E) {
		goto lM
	}
	if 15 < uint32(E) {
		goto lN
	}
	if 7 < uint32(E) {
		goto lO
	}
	if 3 < uint32(E) {
		goto lP
	}
	ka = 1
	if uint32(ka) < uint32(E) {
		goto lQ
	}
	if E != 0 {
		l = ka
		goto f
	}
	ab = g | L
	goto A
aP:
	cZ = j9
	c0 = f
	goto ap
aQ:
	j9 = (0 - cY) & (e | cY)
	goto aP
lh:
	j2 = -1
	j3 = f & (e ^ j2)
	j4 = e & (f ^ j2)
	an = -2147483648
lR:
	if an&j4 != 0 {
		cX = an
		goto aR
	}
	if an&j3 == 0 {
		goto aS
	}
	j5 = (0 - an) & (e | an)
	if uint32(L) < uint32(j5) {
		goto aS
	}
	bw = f
	bx = j5
aq:
	*(*int32)(unsafe.Add(a, uint32(l5))) = bw | bx
	D = g & L
	if D < 0 {
		goto lS
	}
	if 1073741823 < uint32(D) {
		goto lT
	}
	if 536870911 < uint32(D) {
		goto lU
	}
	if 268435455 < uint32(D) {
		goto lV
	}
	if 134217727 < uint32(D) {
		goto lW
	}
	if 67108863 < uint32(D) {
		goto lX
	}
	if 33554431 < uint32(D) {
		goto lY
	}
	if 16777215 < uint32(D) {
		goto lZ
	}
	if 8388607 < uint32(D) {
		goto l0
	}
	if 4194303 < uint32(D) {
		goto l1
	}
	if 2097151 < uint32(D) {
		goto l2
	}
	if 1048575 < uint32(D) {
		goto l3
	}
	if 524287 < uint32(D) {
		goto l4
	}
	if 262143 < uint32(D) {
		goto l5
	}
	if 131071 < uint32(D) {
		goto l6
	}
	if 65535 < uint32(D) {
		goto l7
	}
	if 32767 < uint32(D) {
		goto l8
	}
	if 16383 < uint32(D) {
		goto l9
	}
	if 8191 < uint32(D) {
		goto ma
	}
	if 4095 < uint32(D) {
		goto mb
	}
	if 2047 < uint32(D) {
		goto mc
	}
	if 1023 < uint32(D) {
		goto md
	}
	if 511 < uint32(D) {
		goto me
	}
	if 255 < uint32(D) {
		goto mf
	}
	if 127 < uint32(D) {
		goto mg
	}
	if 63 < uint32(D) {
		goto mh
	}
	if 31 < uint32(D) {
		goto mi
	}
	if 15 < uint32(D) {
		goto mj
	}
	if 7 < uint32(D) {
		goto mk
	}
	if 3 < uint32(D) {
		goto ml
	}
	j8 = 1
	if uint32(j8) < uint32(D) {
		goto mm
	}
	if D != 0 {
		t = j8
		goto g
	}
	ab = g | L
	goto A
li:
	if f < e {
		goto mn
	}
	j0 = e
mo:
	*(*int32)(unsafe.Add(a, uint32(l5))) = j0
	C = g & L
	if C < 0 {
		goto mp
	}
	if 1073741823 < uint32(C) {
		goto mq
	}
	if 536870911 < uint32(C) {
		goto mr
	}
	if 268435455 < uint32(C) {
		goto ms
	}
	if 134217727 < uint32(C) {
		goto mt
	}
	if 67108863 < uint32(C) {
		goto mu
	}
	if 33554431 < uint32(C) {
		goto mv
	}
	if 16777215 < uint32(C) {
		goto mw
	}
	if 8388607 < uint32(C) {
		goto mx
	}
	if 4194303 < uint32(C) {
		goto my
	}
	if 2097151 < uint32(C) {
		goto mz
	}
	if 1048575 < uint32(C) {
		goto mA
	}
	if 524287 < uint32(C) {
		goto mB
	}
	if 262143 < uint32(C) {
		goto mC
	}
	if 131071 < uint32(C) {
		goto mD
	}
	if 65535 < uint32(C) {
		goto mE
	}
	if 32767 < uint32(C) {
		goto mF
	}
	if 16383 < uint32(C) {
		goto mG
	}
	if 8191 < uint32(C) {
		goto mH
	}
	if 4095 < uint32(C) {
		goto mI
	}
	if 2047 < uint32(C) {
		goto mJ
	}
	if 1023 < uint32(C) {
		goto mK
	}
	if 511 < uint32(C) {
		goto mL
	}
	if 255 < uint32(C) {
		goto mM
	}
	if 127 < uint32(C) {
		goto mN
	}
	if 63 < uint32(C) {
		goto mO
	}
	if 31 < uint32(C) {
		goto mP
	}
	if 15 < uint32(C) {
		goto mQ
	}
	if 7 < uint32(C) {
		goto mR
	}
	if 3 < uint32(C) {
		goto mS
	}
	j1 = 1
	if uint32(j1) < uint32(C) {
		goto mT
	}
	if C != 0 {
		s = j1
		goto h
	}
	ab = g | L
	goto A
aT:
	ab = -1
	goto A
lj:
	*(*int32)(unsafe.Add(a, uint32(l5))) = e
	goto aT
lk:
	*(*int32)(unsafe.Add(a, uint32(l5))) = f
	goto aT
lg:
	jU = -1
	jV = f & (e ^ jU)
	jW = e & (f ^ jU)
	am = -2147483648
mU:
	if am&jW != 0 {
		goto mV
	}
	if am&jV == 0 {
		goto aU
	}
	cY = am
	goto aQ
lf:
	jF = -1
	al = -2147483648
mW:
	if al&(e&(f^jF)) != 0 {
		goto mX
	}
	if al&(f&(e^jF)) == 0 {
		goto aV
	}
	jH = (0 - al) & (e | al)
	if uint32(jH) <= uint32(L) {
		jJ = jH
		goto mY
	}
aV:
	jI = int32(uint32(al) >> 1)
	if jI != 0 {
		al = jI
		goto mW
	}
	jJ = e
mY:
	jK = f
	jL = jJ
mZ:
	*(*int32)(unsafe.Add(a, uint32(l5))) = jK | jL
	jM = g & L
	aB = -2147483648
m0:
	if aB&jM != 0 {
		goto m1
	}
m2:
	bv = int32(uint32(aB) >> 1)
	if jM&bv != 0 {
		goto m3
	}
m4:
	jT = int32(uint32(aB) >> 2)
	if jT != 0 {
		aB = jT
		goto m0
	}
	cU = g
aW:
	cV = cU
	cW = L
aX:
	ab = cV | cW
	goto A
mX:
	jG = (0 - al) & (f | al)
	if uint32(g) < uint32(jG) {
		goto aV
	}
	jK = jG
	jL = e
	goto mZ
m1:
	jN = aB - 1
	jO = jN | (g - aB)
	if uint32(f) <= uint32(jO) {
		goto m5
	}
	jP = L - aB | jN
	if uint32(e) <= uint32(jP) {
		cV = g
		cW = jP
		goto aX
	}
	goto m2
m5:
	cU = jO
	goto aW
m3:
	jQ = bv - 1
	jR = jQ | (g - bv)
	if uint32(f) <= uint32(jR) {
		goto m6
	}
	jS = L - bv | jQ
	if uint32(e) <= uint32(jS) {
		cV = g
		cW = jS
		goto aX
	}
	goto m4
m6:
	cU = jR
	goto aW
m7:
	j9 = e
	goto aP
aU:
	bf = int32(uint32(am) >> 1)
	if jW&bf != 0 {
		goto m8
	}
	if bf&jV != 0 {
		cY = bf
		goto aQ
	}
m9:
	jZ = int32(uint32(am) >> 2)
	if jZ != 0 {
		am = jZ
		goto mU
	}
	goto m7
mV:
	jX = (0 - am) & (f | am)
	if uint32(jX) <= uint32(g) {
		cZ = e
		c0 = jX
		goto ap
	}
	goto aU
m8:
	jY = (0 - bf) & (f | bf)
	if uint32(g) < uint32(jY) {
		goto m9
	}
	cZ = e
	c0 = jY
	goto ap
mn:
	j0 = f
	goto mo
h:
	ab = s - 1 | (g - s) | L
	goto A
mp:
	s = -2147483648
	goto h
mq:
	s = 1073741824
	goto h
mr:
	s = 536870912
	goto h
ms:
	s = 268435456
	goto h
mt:
	s = 134217728
	goto h
mu:
	s = 67108864
	goto h
mv:
	s = 33554432
	goto h
mw:
	s = 16777216
	goto h
mx:
	s = 8388608
	goto h
my:
	s = 4194304
	goto h
mz:
	s = 2097152
	goto h
mA:
	s = 1048576
	goto h
mB:
	s = 524288
	goto h
mC:
	s = 262144
	goto h
mD:
	s = 131072
	goto h
mE:
	s = 65536
	goto h
mF:
	s = 32768
	goto h
mG:
	s = 16384
	goto h
mH:
	s = 8192
	goto h
mI:
	s = 4096
	goto h
mJ:
	s = 2048
	goto h
mK:
	s = 1024
	goto h
mL:
	s = 512
	goto h
mM:
	s = 256
	goto h
mN:
	s = 128
	goto h
mO:
	s = 64
	goto h
mP:
	s = 32
	goto h
mQ:
	s = 16
	goto h
mR:
	s = 8
	goto h
mS:
	s = 4
	goto h
mT:
	s = 2
	goto h
na:
	bw = (0 - cX) & (f | cX)
	bx = e
	goto aq
aR:
	goto na
aS:
	bg = int32(uint32(an) >> 1)
	if j4&bg != 0 {
		goto nb
	}
	if bg&j3 == 0 {
		goto aY
	}
	j6 = (0 - bg) & (e | bg)
	if uint32(L) < uint32(j6) {
		goto aY
	}
	bw = f
	bx = j6
	goto aq
nb:
	cX = bg
	goto aR
aY:
	j7 = int32(uint32(an) >> 2)
	if j7 != 0 {
		an = j7
		goto lR
	}
	bw = f
	bx = e
	goto aq
g:
	ab = t - 1 | (g - t) | L
	goto A
lS:
	t = -2147483648
	goto g
lT:
	t = 1073741824
	goto g
lU:
	t = 536870912
	goto g
lV:
	t = 268435456
	goto g
lW:
	t = 134217728
	goto g
lX:
	t = 67108864
	goto g
lY:
	t = 33554432
	goto g
lZ:
	t = 16777216
	goto g
l0:
	t = 8388608
	goto g
l1:
	t = 4194304
	goto g
l2:
	t = 2097152
	goto g
l3:
	t = 1048576
	goto g
l4:
	t = 524288
	goto g
l5:
	t = 262144
	goto g
l6:
	t = 131072
	goto g
l7:
	t = 65536
	goto g
l8:
	t = 32768
	goto g
l9:
	t = 16384
	goto g
ma:
	t = 8192
	goto g
mb:
	t = 4096
	goto g
mc:
	t = 2048
	goto g
md:
	t = 1024
	goto g
me:
	t = 512
	goto g
mf:
	t = 256
	goto g
mg:
	t = 128
	goto g
mh:
	t = 64
	goto g
mi:
	t = 32
	goto g
mj:
	t = 16
	goto g
mk:
	t = 8
	goto g
ml:
	t = 4
	goto g
mm:
	t = 2
	goto g
f:
	kb = l - 1
	kc = kb | (g - l)
	if uint32(f) <= uint32(kc) {
		goto nc
	}
	ab = L - l | kb | g
	goto A
lm:
	l = -2147483648
	goto f
ln:
	l = 1073741824
	goto f
lo:
	l = 536870912
	goto f
lp:
	l = 268435456
	goto f
lq:
	l = 134217728
	goto f
lr:
	l = 67108864
	goto f
ls:
	l = 33554432
	goto f
lt:
	l = 16777216
	goto f
lu:
	l = 8388608
	goto f
lv:
	l = 4194304
	goto f
lw:
	l = 2097152
	goto f
lx:
	l = 1048576
	goto f
ly:
	l = 524288
	goto f
lz:
	l = 262144
	goto f
lA:
	l = 131072
	goto f
lB:
	l = 65536
	goto f
lC:
	l = 32768
	goto f
lD:
	l = 16384
	goto f
lE:
	l = 8192
	goto f
lF:
	l = 4096
	goto f
lG:
	l = 2048
	goto f
lH:
	l = 1024
	goto f
lI:
	l = 512
	goto f
lJ:
	l = 256
	goto f
lK:
	l = 128
	goto f
lL:
	l = 64
	goto f
lM:
	l = 32
	goto f
lN:
	l = 16
	goto f
lO:
	l = 8
	goto f
lP:
	l = 4
	goto f
lQ:
	l = 2
	goto f
nc:
	ab = L | kc
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = ac
	goto cO
ar:
	*(*int32)(unsafe.Add(a, uint32(l5))) = c7 | c8
	H = g & K
	if H < 0 {
		goto nd
	}
	if 1073741823 < uint32(H) {
		goto ne
	}
	if 536870911 < uint32(H) {
		goto nf
	}
	if 268435455 < uint32(H) {
		goto ng
	}
	if 134217727 < uint32(H) {
		goto nh
	}
	if 67108863 < uint32(H) {
		goto ni
	}
	if 33554431 < uint32(H) {
		goto nj
	}
	if 16777215 < uint32(H) {
		goto nk
	}
	if 8388607 < uint32(H) {
		goto nl
	}
	if 4194303 < uint32(H) {
		goto nm
	}
	if 2097151 < uint32(H) {
		goto nn
	}
	if 1048575 < uint32(H) {
		goto no
	}
	if 524287 < uint32(H) {
		goto np
	}
	if 262143 < uint32(H) {
		goto nq
	}
	if 131071 < uint32(H) {
		goto nr
	}
	if 65535 < uint32(H) {
		goto ns
	}
	if 32767 < uint32(H) {
		goto nt
	}
	if 16383 < uint32(H) {
		goto nu
	}
	if 8191 < uint32(H) {
		goto nv
	}
	if 4095 < uint32(H) {
		goto nw
	}
	if 2047 < uint32(H) {
		goto nx
	}
	if 1023 < uint32(H) {
		goto ny
	}
	if 511 < uint32(H) {
		goto nz
	}
	if 255 < uint32(H) {
		goto nA
	}
	if 127 < uint32(H) {
		goto nB
	}
	if 63 < uint32(H) {
		goto nC
	}
	if 31 < uint32(H) {
		goto nD
	}
	if 15 < uint32(H) {
		goto nE
	}
	if 7 < uint32(H) {
		goto nF
	}
	if 3 < uint32(H) {
		goto nG
	}
	kL = 1
	if uint32(kL) < uint32(H) {
		goto nH
	}
	if H != 0 {
		n = kL
		goto i
	}
	ac = g | K
	goto B
aZ:
	c7 = kK
	c8 = f
	goto ar
a0:
	kK = (0 - c6) & (e | c6)
	goto aZ
cK:
	kD = -1
	kE = f & (e ^ kD)
	kF = e & (f ^ kD)
	aq = -2147483648
nI:
	if aq&kF != 0 {
		c5 = aq
		goto a1
	}
	if aq&kE == 0 {
		goto a2
	}
	kG = (0 - aq) & (e | aq)
	if uint32(K) < uint32(kG) {
		goto a2
	}
	bz = f
	bA = kG
as:
	*(*int32)(unsafe.Add(a, uint32(l5))) = bz | bA
	G = g & K
	if G < 0 {
		goto nJ
	}
	if 1073741823 < uint32(G) {
		goto nK
	}
	if 536870911 < uint32(G) {
		goto nL
	}
	if 268435455 < uint32(G) {
		goto nM
	}
	if 134217727 < uint32(G) {
		goto nN
	}
	if 67108863 < uint32(G) {
		goto nO
	}
	if 33554431 < uint32(G) {
		goto nP
	}
	if 16777215 < uint32(G) {
		goto nQ
	}
	if 8388607 < uint32(G) {
		goto nR
	}
	if 4194303 < uint32(G) {
		goto nS
	}
	if 2097151 < uint32(G) {
		goto nT
	}
	if 1048575 < uint32(G) {
		goto nU
	}
	if 524287 < uint32(G) {
		goto nV
	}
	if 262143 < uint32(G) {
		goto nW
	}
	if 131071 < uint32(G) {
		goto nX
	}
	if 65535 < uint32(G) {
		goto nY
	}
	if 32767 < uint32(G) {
		goto nZ
	}
	if 16383 < uint32(G) {
		goto n0
	}
	if 8191 < uint32(G) {
		goto n1
	}
	if 4095 < uint32(G) {
		goto n2
	}
	if 2047 < uint32(G) {
		goto n3
	}
	if 1023 < uint32(G) {
		goto n4
	}
	if 511 < uint32(G) {
		goto n5
	}
	if 255 < uint32(G) {
		goto n6
	}
	if 127 < uint32(G) {
		goto n7
	}
	if 63 < uint32(G) {
		goto n8
	}
	if 31 < uint32(G) {
		goto n9
	}
	if 15 < uint32(G) {
		goto oa
	}
	if 7 < uint32(G) {
		goto ob
	}
	if 3 < uint32(G) {
		goto oc
	}
	kJ = 1
	if uint32(kJ) < uint32(G) {
		goto od
	}
	if G != 0 {
		v = kJ
		goto j
	}
	ac = g | K
	goto B
cL:
	if f < e {
		goto oe
	}
	kB = e
of:
	*(*int32)(unsafe.Add(a, uint32(l5))) = kB
	F = g & K
	if F < 0 {
		goto og
	}
	if 1073741823 < uint32(F) {
		goto oh
	}
	if 536870911 < uint32(F) {
		goto oi
	}
	if 268435455 < uint32(F) {
		goto oj
	}
	if 134217727 < uint32(F) {
		goto ok
	}
	if 67108863 < uint32(F) {
		goto ol
	}
	if 33554431 < uint32(F) {
		goto om
	}
	if 16777215 < uint32(F) {
		goto on
	}
	if 8388607 < uint32(F) {
		goto oo
	}
	if 4194303 < uint32(F) {
		goto op
	}
	if 2097151 < uint32(F) {
		goto oq
	}
	if 1048575 < uint32(F) {
		goto or
	}
	if 524287 < uint32(F) {
		goto os
	}
	if 262143 < uint32(F) {
		goto ot
	}
	if 131071 < uint32(F) {
		goto ou
	}
	if 65535 < uint32(F) {
		goto ov
	}
	if 32767 < uint32(F) {
		goto ow
	}
	if 16383 < uint32(F) {
		goto ox
	}
	if 8191 < uint32(F) {
		goto oy
	}
	if 4095 < uint32(F) {
		goto oz
	}
	if 2047 < uint32(F) {
		goto oA
	}
	if 1023 < uint32(F) {
		goto oB
	}
	if 511 < uint32(F) {
		goto oC
	}
	if 255 < uint32(F) {
		goto oD
	}
	if 127 < uint32(F) {
		goto oE
	}
	if 63 < uint32(F) {
		goto oF
	}
	if 31 < uint32(F) {
		goto oG
	}
	if 15 < uint32(F) {
		goto oH
	}
	if 7 < uint32(F) {
		goto oI
	}
	if 3 < uint32(F) {
		goto oJ
	}
	kC = 1
	if uint32(kC) < uint32(F) {
		goto oK
	}
	if F != 0 {
		u = kC
		goto k
	}
	ac = g | K
	goto B
a3:
	ac = -1
	goto B
cM:
	*(*int32)(unsafe.Add(a, uint32(l5))) = e
	goto a3
cN:
	*(*int32)(unsafe.Add(a, uint32(l5))) = f
	goto a3
cJ:
	kv = -1
	kw = f & (e ^ kv)
	kx = e & (f ^ kv)
	ap = -2147483648
oL:
	if ap&kx != 0 {
		goto oM
	}
	if ap&kw == 0 {
		goto a4
	}
	c6 = ap
	goto a0
cI:
	kg = -1
	ao = -2147483648
oN:
	if ao&(e&(f^kg)) != 0 {
		goto oO
	}
	if ao&(f&(e^kg)) == 0 {
		goto a5
	}
	ki = (0 - ao) & (e | ao)
	if uint32(ki) <= uint32(K) {
		kk = ki
		goto oP
	}
a5:
	kj = int32(uint32(ao) >> 1)
	if kj != 0 {
		ao = kj
		goto oN
	}
	kk = e
oP:
	kl = f
	km = kk
oQ:
	*(*int32)(unsafe.Add(a, uint32(l5))) = kl | km
	kn = g & K
	aC = -2147483648
oR:
	if aC&kn != 0 {
		goto oS
	}
oT:
	by = int32(uint32(aC) >> 1)
	if kn&by != 0 {
		goto oU
	}
oV:
	ku = int32(uint32(aC) >> 2)
	if ku != 0 {
		aC = ku
		goto oR
	}
	c2 = g
a6:
	c3 = c2
	c4 = K
a7:
	ac = c3 | c4
	goto B
oO:
	kh = (0 - ao) & (f | ao)
	if uint32(g) < uint32(kh) {
		goto a5
	}
	kl = kh
	km = e
	goto oQ
oS:
	ko = aC - 1
	kp = ko | (g - aC)
	if uint32(f) <= uint32(kp) {
		goto oW
	}
	kq = K - aC | ko
	if uint32(e) <= uint32(kq) {
		c3 = g
		c4 = kq
		goto a7
	}
	goto oT
oW:
	c2 = kp
	goto a6
oU:
	kr = by - 1
	ks = kr | (g - by)
	if uint32(f) <= uint32(ks) {
		goto oX
	}
	kt = K - by | kr
	if uint32(e) <= uint32(kt) {
		c3 = g
		c4 = kt
		goto a7
	}
	goto oV
oX:
	c2 = ks
	goto a6
oY:
	kK = e
	goto aZ
a4:
	bh = int32(uint32(ap) >> 1)
	if kx&bh != 0 {
		goto oZ
	}
	if bh&kw != 0 {
		c6 = bh
		goto a0
	}
o0:
	kA = int32(uint32(ap) >> 2)
	if kA != 0 {
		ap = kA
		goto oL
	}
	goto oY
oM:
	ky = (0 - ap) & (f | ap)
	if uint32(ky) <= uint32(g) {
		c7 = e
		c8 = ky
		goto ar
	}
	goto a4
oZ:
	kz = (0 - bh) & (f | bh)
	if uint32(g) < uint32(kz) {
		goto o0
	}
	c7 = e
	c8 = kz
	goto ar
oe:
	kB = f
	goto of
k:
	ac = u - 1 | (g - u) | K
	goto B
og:
	u = -2147483648
	goto k
oh:
	u = 1073741824
	goto k
oi:
	u = 536870912
	goto k
oj:
	u = 268435456
	goto k
ok:
	u = 134217728
	goto k
ol:
	u = 67108864
	goto k
om:
	u = 33554432
	goto k
on:
	u = 16777216
	goto k
oo:
	u = 8388608
	goto k
op:
	u = 4194304
	goto k
oq:
	u = 2097152
	goto k
or:
	u = 1048576
	goto k
os:
	u = 524288
	goto k
ot:
	u = 262144
	goto k
ou:
	u = 131072
	goto k
ov:
	u = 65536
	goto k
ow:
	u = 32768
	goto k
ox:
	u = 16384
	goto k
oy:
	u = 8192
	goto k
oz:
	u = 4096
	goto k
oA:
	u = 2048
	goto k
oB:
	u = 1024
	goto k
oC:
	u = 512
	goto k
oD:
	u = 256
	goto k
oE:
	u = 128
	goto k
oF:
	u = 64
	goto k
oG:
	u = 32
	goto k
oH:
	u = 16
	goto k
oI:
	u = 8
	goto k
oJ:
	u = 4
	goto k
oK:
	u = 2
	goto k
o1:
	bz = (0 - c5) & (f | c5)
	bA = e
	goto as
a1:
	goto o1
a2:
	bi = int32(uint32(aq) >> 1)
	if kF&bi != 0 {
		goto o2
	}
	if bi&kE == 0 {
		goto a8
	}
	kH = (0 - bi) & (e | bi)
	if uint32(K) < uint32(kH) {
		goto a8
	}
	bz = f
	bA = kH
	goto as
o2:
	c5 = bi
	goto a1
a8:
	kI = int32(uint32(aq) >> 2)
	if kI != 0 {
		aq = kI
		goto nI
	}
	bz = f
	bA = e
	goto as
j:
	ac = v - 1 | (g - v) | K
	goto B
nJ:
	v = -2147483648
	goto j
nK:
	v = 1073741824
	goto j
nL:
	v = 536870912
	goto j
nM:
	v = 268435456
	goto j
nN:
	v = 134217728
	goto j
nO:
	v = 67108864
	goto j
nP:
	v = 33554432
	goto j
nQ:
	v = 16777216
	goto j
nR:
	v = 8388608
	goto j
nS:
	v = 4194304
	goto j
nT:
	v = 2097152
	goto j
nU:
	v = 1048576
	goto j
nV:
	v = 524288
	goto j
nW:
	v = 262144
	goto j
nX:
	v = 131072
	goto j
nY:
	v = 65536
	goto j
nZ:
	v = 32768
	goto j
n0:
	v = 16384
	goto j
n1:
	v = 8192
	goto j
n2:
	v = 4096
	goto j
n3:
	v = 2048
	goto j
n4:
	v = 1024
	goto j
n5:
	v = 512
	goto j
n6:
	v = 256
	goto j
n7:
	v = 128
	goto j
n8:
	v = 64
	goto j
n9:
	v = 32
	goto j
oa:
	v = 16
	goto j
ob:
	v = 8
	goto j
oc:
	v = 4
	goto j
od:
	v = 2
	goto j
i:
	kM = n - 1
	kN = kM | (g - n)
	if uint32(f) <= uint32(kN) {
		goto o3
	}
	ac = K - n | kM | g
	goto B
nd:
	n = -2147483648
	goto i
ne:
	n = 1073741824
	goto i
nf:
	n = 536870912
	goto i
ng:
	n = 268435456
	goto i
nh:
	n = 134217728
	goto i
ni:
	n = 67108864
	goto i
nj:
	n = 33554432
	goto i
nk:
	n = 16777216
	goto i
nl:
	n = 8388608
	goto i
nm:
	n = 4194304
	goto i
nn:
	n = 2097152
	goto i
no:
	n = 1048576
	goto i
np:
	n = 524288
	goto i
nq:
	n = 262144
	goto i
nr:
	n = 131072
	goto i
ns:
	n = 65536
	goto i
nt:
	n = 32768
	goto i
nu:
	n = 16384
	goto i
nv:
	n = 8192
	goto i
nw:
	n = 4096
	goto i
nx:
	n = 2048
	goto i
ny:
	n = 1024
	goto i
nz:
	n = 512
	goto i
nA:
	n = 256
	goto i
nB:
	n = 128
	goto i
nC:
	n = 64
	goto i
nD:
	n = 32
	goto i
nE:
	n = 16
	goto i
nF:
	n = 8
	goto i
nG:
	n = 4
	goto i
nH:
	n = 2
	goto i
o3:
	ac = K | kN
	goto B
cg:
	uZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if uZ&2 != 0 {
		goto o4
	}
	u1 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	u2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c9 = u1 + u2<<4
o5:
	u3 = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+8)))
	if u3 != 4 {
		aD = -2147483648
		goto P
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(c9)))
	aD = u4
	goto P
o4:
	u0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c9 = u0
	goto o5
ch:
	u7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if u7&2 != 0 {
		goto o6
	}
	u9 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	va = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	db = u9 + va<<4
o7:
	vb = int32(*(*uint8)(unsafe.Add(a, uint32(db)+8)))
	if vb != 4 {
		aE = -2147483648
		goto Q
	}
	vc = *(*int32)(unsafe.Add(a, uint32(db)))
	aE = vc
	goto Q
o6:
	u8 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	db = u8
	goto o7
ci:
	vf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if vf&2 != 0 {
		goto o8
	}
	vh = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	vi = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dd = vh + vi<<4
o9:
	vj = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+8)))
	if vj != 4 {
		aF = 2147483647
		goto R
	}
	vk = *(*int32)(unsafe.Add(a, uint32(dd)))
	aF = vk
	goto R
o8:
	vg = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dd = vg
	goto o9
cj:
	vn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if vn&2 != 0 {
		goto pa
	}
	vp = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	vq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	df = vp + vq<<4
pb:
	vr = int32(*(*uint8)(unsafe.Add(a, uint32(df)+8)))
	if vr != 4 {
		aG = 2147483647
		goto S
	}
	vs = *(*int32)(unsafe.Add(a, uint32(df)))
	aG = vs
	goto S
pa:
	vo = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	df = vo
	goto pb
ck:
	dh = aE
	goto cl
cm:
	di = 31
	goto cn
co:
	dj = aG
	goto cp
cq:
	dk = 31
	goto cr
cs:
	dl = bB
	goto ct
cu:
	dm = bD
	goto cv
cw:
	k2 = dl
	goto cx
cy:
	dn = bB
	goto cz
cA:
	do = bD
	goto cB
cC:
	k3 = dn
	goto cD
bT:
	vv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if vv&2 != 0 {
		goto pc
	}
	vx = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	vy = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dp = vx + vy<<4
pd:
	vz = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+8)))
	if vz != 4 {
		W = -2147483648
		goto M
	}
	vA = *(*int32)(unsafe.Add(a, uint32(dp)))
	W = vA
	goto M
pc:
	vw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dp = vw
	goto pd
bU:
	vD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if vD&2 != 0 {
		goto pe
	}
	vF = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	vG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dr = vF + vG<<4
pf:
	vH = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+8)))
	if vH != 4 {
		aH = -2147483648
		goto N
	}
	vI = *(*int32)(unsafe.Add(a, uint32(dr)))
	aH = vI
	goto N
pe:
	vE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dr = vE
	goto pf
bV:
	vL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if vL&2 != 0 {
		goto pg
	}
	vN = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	vO = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dt = vN + vO<<4
ph:
	vP = int32(*(*uint8)(unsafe.Add(a, uint32(dt)+8)))
	if vP != 4 {
		X = 2147483647
		goto O
	}
	vQ = *(*int32)(unsafe.Add(a, uint32(dt)))
	X = vQ
	goto O
pg:
	vM = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dt = vM
	goto ph
z:
	*(*int64)(unsafe.Add(a, uint32(l5))) = 9223372034707292160
	goto u
bW:
	vT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if vT&2 != 0 {
		goto pi
	}
	vV = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	vW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dv = vV + vW<<4
pj:
	vX = int32(*(*uint8)(unsafe.Add(a, uint32(dv)+8)))
	if vX == 4 {
		lg = dv
		goto bX
	}
	goto z
pi:
	vU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dv = vU
	goto pj
bY:
	aI = bF
	goto bZ
b0:
	li = W << (uint(aI) % 32)
	if li>>(uint(aI)%32) != W {
		goto z
	}
	lj = X << (uint(aI) % 32)
	if lj>>(uint(aI)%32) != X {
		goto z
	}
	bj = lj
	bk = li
	goto b1
b2:
	dw = aH
	goto b3
b4:
	dx = bG
	goto b5
b6:
	dy = bH
	goto b7
b8:
	ll = dx
	goto b9
ca:
	dz = bG
	goto cb
cc:
	dA = bH
	goto cd
ce:
	lm = dz
	goto cf
bD:
	vZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if vZ&2 != 0 {
		goto pk
	}
	v1 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	v2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dB = v1 + v2<<4
pl:
	v3 = int32(*(*uint8)(unsafe.Add(a, uint32(dB)+8)))
	if v3 != 4 {
		Y = -2147483648
		goto I
	}
	v4 = *(*int32)(unsafe.Add(a, uint32(dB)))
	Y = v4
	goto I
pk:
	v0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dB = v0
	goto pl
bE:
	v7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if v7&2 != 0 {
		goto pm
	}
	v9 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	wa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dD = v9 + wa<<4
pn:
	wb = int32(*(*uint8)(unsafe.Add(a, uint32(dD)+8)))
	if wb != 4 {
		Z = -2147483648
		goto J
	}
	wc = *(*int32)(unsafe.Add(a, uint32(dD)))
	Z = wc
	goto J
pm:
	v8 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dD = v8
	goto pn
bF:
	wf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if wf&2 != 0 {
		goto po
	}
	wh = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	wi = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dF = wh + wi<<4
pp:
	wj = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+8)))
	if wj != 4 {
		N = 2147483647
		goto K
	}
	wk = *(*int32)(unsafe.Add(a, uint32(dF)))
	N = wk
	goto K
po:
	wg = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dF = wg
	goto pp
bG:
	wn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if wn&2 != 0 {
		goto pq
	}
	wp = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	wq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dH = wp + wq<<4
pr:
	wr = int32(*(*uint8)(unsafe.Add(a, uint32(dH)+8)))
	if wr != 4 {
		P = 2147483647
		goto L
	}
	ws = *(*int32)(unsafe.Add(a, uint32(dH)))
	P = ws
	goto L
pq:
	wo = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dH = wo
	goto pr
bH:
	return 0
bI:
	if P <= 0 {
		goto ps
	}
	lA = 0 - Z
	if uint32(lA) < uint32(P) {
		goto pt
	}
	lB = lA
pu:
	bI = lB
	dK = 1
	goto bM
ps:
	lz = 0
	lD = lz - Z
	dJ = lz - P
	goto bJ
pt:
	lB = P
	goto pu
bK:
	lF = lE
	goto bL
bN:
	if N < dK {
		goto pv
	}
	lG = 0
pw:
	*(*int32)(unsafe.Add(a, uint32(l5))) = lG
	lH = bI - 1
	if N < lH {
		goto px
	}
	lI = lH
py:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = lI
	goto u
pv:
	lG = Y
	goto pw
px:
	lI = N
	goto py
bO:
	lK = Y
	goto bP
bQ:
	lL = 0
	if uint32(lL-dK) < uint32(Y) {
		goto pz
	}
	lM = lL
pA:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = lM
	return 1
pz:
	lM = N
	goto pA
bR:
	lO = N
	goto bS
}
func Fn11205(m *base.Module) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[12])) = 0
	return
}
func Fn14542(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, ee, ef, b4, b5, eg, d, eh, ei, ej, ek, aW, aX, el, em, aC int32
	var en, eo, ep, eq, am, aY, er, es, et, eu, ev, ew, aa, ex, ey, ez int32
	var b6, b7, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, b8 int32
	var eN, eO, eP, eQ, b9, eR, eS, eT, eU, eV, an, eW, eX, aZ, a0, eY int32
	var eZ, a1, a2, e0, e1, ca, e2, cb, e3, e4, ao, a3, e5, e6, e7, cc int32
	var e8, cd, a4, e9, ap, fa, fb, fc, fd, fe, ff, fg, K, aD, fh, fi int32
	var fj, fk, ab, fl, fm, fn, fo, ce, fp, fq, fr, fs, ft, fu, fv, fw int32
	var fx, fy, fz, a5, fA, fB, fC, fD, fE, a6, fF, fG, fH, a7, a8, fI int32
	var a9, fJ, fK, fL, fM, ac, ad, fN, fO, fP, ba, fQ, cf, fR, cg, fS int32
	var u, fT, fU, L, fV, fW, fX, fY, N, fZ, c, f0, f1, bb, bc, f2 int32
	var f3, q, f4, aE, f5, f6, bd, be, bf, ch, f7, bg, f8, f9, ga, gb int32
	var gc, gd, aF, ge, gf, ci, cj, bh, H, gg, aG, gh, O, gi, P, gj int32
	var gk, ck, ae, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, h, gx int32
	var gy, cl, bi, cm, cn, gz, bj, gA, gB, gC, gD, gE, gF, gG, co, gH int32
	var gI, gJ, gK, gL, gM, cp, gN, gO, I, gP, gQ, gR, gS, aq, gT, gU int32
	var gV, gW, gX, Q, gY, gZ, cq, cr, g0, g1, g2, g3, g4, g5, g6, g7 int32
	var g8, g9, ha, hb, hc, hd, he, cs, hf, hg, ct, cu, hh, v, w, hi int32
	var hj, hk, af, hl, hm, bk, bl, hn, ho, x, hp, hq, hr, cv, hs, ht int32
	var hu, hv, hw, hx, hy, hz, bm, hA, hB, hC, cw, hD, hE, hF, hG, hH int32
	var cx, hI, hJ, hK, hL, hM, hN, cy, hO, hP, hQ, cz, hR, hS, cA, cB int32
	var hT, hU, hV, hW, hX, hY, hZ, h0, ar, h1, cC, cD, h2, h3, h4, h5 int32
	var h6, h7, h8, y, h9, ia, ib, bn, ic, id, ie, cE, bo, ig, bp, ih int32
	var ii, ij, ik, cF, cG, cH, il, im, cI, cJ, in, cK, bq, io, ip, br int32
	var cL, iq, aH, ir, is, it, iu, iv, iw, cM, ix, iy, cN, iz, iA, bs int32
	var iB, as, cO, R, S, T, iC, iD, iE, iF, bt, cP, cQ, iG, iH, iI int32
	var bu, iJ, cR, iK, iL, iM, bv, iN, bw, bx, U, V, W, X, iO, iP int32
	var iQ, iR, iS, iT, cS, iU, z, iV, iW, iX, b, iY, iZ, by, bz, i0 int32
	var i1, g, i2, i3, i4, bA, bB, cT, bC, cU, i5, bD, i6, i7, aI, i8 int32
	var i9, ja, cV, cW, aJ, jb, jc, jd, bE, cX, cY, je, jf, aK, jg, jh int32
	var ji, jj, jk, cZ, jl, ag, jm, jn, jo, jp, jq, jr, js, jt, ju, c0 int32
	var jv, jw, jx, c1, c2, jy, jz, jA, jB, jC, jD, jE, jF, c3, jG, jH int32
	var jI, c4, at, c5, c6, jJ, jK, ah, jL, jM, jN, jO, jP, jQ, c7, jR int32
	var aL, jS, jT, c8, bF, c9, da, jU, bG, jV, jW, jX, db, jY, jZ, j0 int32
	var j1, bH, j2, o, j3, j4, j5, dc, j6, j7, j8, aM, bI, j9, dd, ka int32
	var kb, kc, de, kd, aN, ke, kf, kg, kh, ki, df, kj, kk, kl, km, kn int32
	var dg, ko, kp, dh, kq, aO, kr, au, ks, E, kt, ku, kv, av, kw, kx int32
	var ky, kz, kA, aw, kB, kC, di, dj, kD, kE, kF, kG, kH, dk, kI, kJ int32
	var kK, kL, dl, kM, kN, kO, kP, dm, dn, kQ, kR, bJ, bK, kS, kT, k int32
	var kU, kV, kW, do, kX, kY, kZ, k0, k1, dp, k2, k3, k4, k5, dq, k6 int32
	var k7, k8, k9, la, lb, dr, lc, ld, le, lf, p, lg, lh, li, ds, lj int32
	var lk, ll, aP, bL, lm, ln, lo, lp, lq, dt, lr, du, dv, J, ls, lt int32
	var lu, dw, lv, lw, lx, ly, lz, lA, dx, dy, lB, lC, lD, lE, lF, ax int32
	var lG, dz, lH, lI, dA, lJ, i, lK, lL, lM, bM, lN, F, lO, lP, dB int32
	var bN, lQ, bO, lR, lS, lT, lU, lV, dC, lW, lX, lY, lZ, dD, l2, aQ int32
	var l3, l4, l5, l6, l7, l8, l9, dE, ma, mb, mc, md, dF, me, dG, l int32
	var n, mf, mg, mh, Y, aR, aS, mi, mj, mk, ml, mm, mn, bP, mo, A int32
	var mp, mq, mr, f, aT, ms, mt, bQ, bR, mu, mv, G, dH, mw, mx, my int32
	var mz, dI, mA, mB, mC, dJ, mD, mE, mF, r, mG, dK, mH, bS, mI, mJ int32
	var mK, mL, dL, mM, mN, B, mO, mP, bT, bU, mQ, mR, C, mS, mT, mU int32
	var mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5, dM, m6, m7, m8, s int32
	var m9, na, nb, dN, nc, dO, nd, ne, ay, bV, nf, ng, nh, dP, ai, D int32
	var ni, nj, nk, nl, nm, nn, no, az, np, nq, nr, ns, dQ, nt, nu, nv int32
	var nw, nx, ny, nz, nA, nB, dR, nC, nD, bW, nE, aj, ak, al, nF, nG int32
	var nH, nI, dS, bX, dT, nJ, nK, dU, nL, bY, dV, dW, bZ, dX, nM, b0 int32
	var nN, nO, nP, nQ, nR, nS, nT, dY, nU, nV, nW, nX, nY, dZ, nZ, n0 int32
	var d0, n1, n2, b1, aU, n3, n4, n5, n6, n7, n8, n9, aA, oa, ob, t int32
	var oc, od, oe, d1, of, og, oh, aB, d2, b2, oi, d3, oj, ok, aV, ol int32
	var om, on, j, b3, d4, d5, d6, oo, op, oq, d7, or, os, ot, d8, ou int32
	var Z int32
	var d9, ov, ow, ea, ox, oy, eb, oz, oA, ec, oB, oC, ed, oD, oE int64
	_, _, _, _ = et, hM, kx, la
	e = 0
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch ee {
	case 0:
		goto aq
	case 1:
		goto ar
	default:
		Z = e
	case 5:
		goto as
	}
l:
	return Z
X:
	fV = Fn15612(m, L, 9013152)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	if fV == 0 {
		goto at
	}
au:
	N = 0
	fZ = m.G0
	c = fZ - 80
	m.G0 = c
	switch l1 {
	case 0:
		goto av
	case 1:
		goto aw
	default:
	}
	Fn14959(m)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	Fn14960(m, 8982766, 346, 8815517)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	bs = 0
	Fn14961(m, 46, 125, bs, bs)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	z = bs
d:
	m.G0 = c + 80
	return z
aq:
	fT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+20))
	L = fU
	goto X
as:
	eg = m.G0
	d = eg - 352
	m.G0 = d
	switch l1 {
	case 0:
		goto ax
	case 1:
		goto ay
	default:
	}
	Fn14959(m)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	Fn14960(m, 8980058, 164, 8815472)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	ba = 0
	Fn14961(m, 46, 125, ba, ba)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	u = ba
e:
	m.G0 = d + 352
	return u
ar:
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(ef)+20))
	if b4 == 0 {
		Z = e
		goto l
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+64))
	if b5 != 0 {
		L = b5
		goto X
	}
	Z = e
	goto l
C:
	cg = 0
	Fn15057(m, cg)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	u = cg
	goto e
r:
	cf = 0
	Fn14172(m, cf)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	u = cf
	goto e
ax:
	*(*int32)(unsafe.Add(a, uint32(d)+340)) = 0
	eP = Fn14531(m, l0, d+348, d+344)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	if eP == 0 {
		goto az
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if eS == 5 {
		goto aA
	}
	an = 0
aB:
	if an == 0 {
		goto r
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch eW {
	case 0:
		aZ = l0
		a0 = 24
		goto D
	case 1:
		goto aC
	default:
		a1 = 0
	case 5:
		goto aD
	}
aE:
	if a1 == 0 {
		goto r
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+64))
	if a2 == 0 {
		goto r
	}
	e0 = Fn15586(m, a2)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	if e0 == 0 {
		goto r
	}
	ca = d + 340
	if ca != 0 {
		goto aF
	}
aG:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+340))
	if cb != 0 {
		goto aH
	}
aI:
	ao = d + 32
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = 256
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = d + 80
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(ao))) = 8764929
	a3 = d + 12
	*(*int32)(unsafe.Add(a, uint32(a3)+16)) = 0
	d9 = 0
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = d9
	*(*int64)(unsafe.Add(a, uint32(a3))) = d9
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = e5
	ov = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = ow
	e6 = Fn15617(m, a2, d+32)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	if e6 == 0 {
		goto r
	}
	cc = d + 32
	if cc == 0 {
		goto aJ
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(cc)+16))
	cd = base.B2i32(e8 != -1)
aK:
	if cd != 0 {
		goto aL
	}
	fd = Fn16067(m, 1496)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ff = Fn14173(m, an, fd, -1, 0)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	if ff == 0 {
		u = 0
		goto e
	}
	K = e
Y:
	aD = 0
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if fh == 5 {
		goto aM
	}
	ab = aD
aN:
	if ab == 0 {
		ac = aD
		ad = K
		goto s
	}
	fl = Fn15107(m, ab)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(d)+348))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fl
	if ab == 0 {
		goto aO
	}
	fo = *(*int32)(unsafe.Add(a, uint32(ab)))
	ce = fo
aP:
	fp = Fn15102(m, ce)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	fr = *(*int32)(unsafe.Add(a, uint32(d)+344))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	Fn14046(m, fs)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	fu = *(*int32)(unsafe.Add(a, uint32(d)+344))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	Fn14156(m, fv)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	fx = Fn16067(m, fp)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	fz = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fx
	a5 = Fn14131(m, 23328344)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	fB = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(fB)+4)) = a5
	if a5 == 0 {
		ac = aD
		ad = K
		goto s
	}
	fC = Fn15095(m, ab, a5)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	fE = *(*int32)(unsafe.Add(a, uint32(d)+344))
	a6 = *(*int32)(unsafe.Add(a, uint32(fE)+4))
	if fC <= 0 {
		goto aQ
	}
	a7 = 1
	a8 = *(*int32)(unsafe.Add(a, uint32(a6)))
	switch a8 - a7 {
	case 0, 4:
		a9 = a8
		goto Z
	default:
	}
	fI = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if fI != 0 {
		a9 = a8
		goto Z
	}
	a9 = 0
Z:
	if a9 != 0 {
		ac = a7
		ad = K
		goto s
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(d)+344))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	Fn14156(m, fK)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	fM = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(fM)+4)) = 0
	ac = a7
	ad = K
s:
	Fn14172(m, ad)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	u = ac
	goto e
ay:
	eh = Fn14531(m, l0, d+32, d+12)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if eh == 0 {
		goto C
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch ej {
	case 0:
		aW = l0
		aX = 24
		goto E
	case 1:
		goto aR
	default:
		aC = 0
	case 5:
		goto aS
	}
aT:
	if aC == 0 {
		goto C
	}
	en = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if en == 5 {
		goto aU
	}
	am = 0
aV:
	if am == 0 {
		goto C
	}
	aY = 0
	er = *(*int32)(unsafe.Add(a, uint32(d)+12))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = Fn16076(m, d+80, 50, es, aY)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aa = Fn15078(m, ev, d+80, ew)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	if aa == 0 {
		goto aW
	}
	if aa == 0 {
		goto aX
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	b6 = ez & 983047
aY:
	if b6 != 65538 {
		goto F
	}
	b7 = 0
	eA = Fn15070(m, am, aa, b7, b7)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	if eA == 0 {
		goto F
	}
	eC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	eE = Fn15097(m, am, eD)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	if eE <= 0 {
		goto F
	}
	eG = Fn15107(m, am)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	eI = *(*int32)(unsafe.Add(a, uint32(d)+32))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	if eG == eJ {
		goto aZ
	}
	Fn14959(m)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	Fn14960(m, 8980058, 54, 8451949)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	b8 = 0
	Fn14961(m, 46, 118, b8, b8)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
F:
	Fn15057(m, aa)
	a = m.M
	eO = m.ExcPending
	if eO == 0 {
		u = aY
		goto e
	}
a:
	return 0
E:
	el = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	em = *(*int32)(unsafe.Add(a, uint32(el+aX)))
	aC = em
	goto aT
aS:
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aW = ek
	aX = 36
	goto E
aR:
	aW = l0
	aX = 20
	goto E
aU:
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+40))
	am = eq
	goto aV
aW:
	Fn15057(m, 0)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	u = aY
	goto e
aX:
	b6 = 0
	goto aY
aZ:
	Fn15057(m, aa)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	u = 1
	goto e
az:
	b9 = 0
	Fn14172(m, b9)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	u = b9
	goto e
aA:
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+16))
	an = eV
	goto aB
D:
	eY = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY+a0)))
	a1 = eZ
	goto aE
aD:
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aZ = eX
	a0 = 36
	goto D
aC:
	aZ = l0
	a0 = 20
	goto D
aF:
	e2 = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = e2
	goto aG
aH:
	e3 = Fn16077(m, cb)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	if e3 != 0 {
		K = e
		goto Y
	}
	goto aI
aJ:
	cd = 0
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + 80
	a4 = 0
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ap = Fn14170(m, a4, d+12, e9)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	if ap == 0 {
		ac = a4
		ad = ap
		goto s
	}
	fb = Fn14178(m, an, ap)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	if fb != 0 {
		K = ap
		goto Y
	}
	ac = a4
	ad = ap
	goto s
aM:
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+40))
	ab = fk
	goto aN
aO:
	ce = 0
	goto aP
aQ:
	Fn14156(m, a6)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	fG = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(fG)+4)) = 0
	Fn14172(m, K)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	u = aD
	goto e
a0:
	iV = Fn15612(m, L, 9127648)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	if iV != 0 {
		goto a1
	}
	mp = Fn15612(m, L, 9132780)
	a = m.M
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	if mp != 0 {
		goto a2
	}
	b3 = 1
	d4 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if d4 == 0 {
		Z = b3
		goto l
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+92))
	if d5 == 0 {
		Z = b3
		goto l
	}
	d6 = m.T0[d5].(func(*base.Module, int32, int32, int32, int32) int32)(m, L, 7, l1, l0)
	a = m.M
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	if d6 == -2 {
		goto a3
	}
	if 0 < d6 {
		Z = b3
		goto l
	}
	Fn14959(m)
	a = m.M
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	Fn14960(m, 8974657, 156, 8702910)
	a = m.M
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	d8 = 0
	Fn14961(m, 46, 111, d8, d8)
	a = m.M
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	Z = 0
	goto l
at:
	fX = Fn15612(m, L, 9092375)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	if fX == 0 {
		goto a0
	}
	goto au
aa:
	Fn14959(m)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	Fn14960(m, 8982766, 184, 8451987)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	cS = 0
	Fn14961(m, 46, 188, cS, cS)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	z = aE
	goto d
h:
	Fn14084(m, U)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	Fn14339(m, W)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	Fn15841(m, X, 8982766, 76)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	Fn15598(m, V)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	goto aa
G:
	U = bw
	V = e
	W = bx
	X = 0
	goto h
w:
	bw = e
	bx = 0
	goto G
ab:
	U = H
	V = ae
	W = O
	X = P
	goto h
ac:
	Fn14959(m)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	Fn14960(m, 8982766, 190, 8451987)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	bv = 0
	Fn14961(m, 46, 189, bv, bv)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	z = bv
	goto d
ad:
	cQ = Fn15010(m, q, bt, cP)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	Fn14172(m, I)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	Fn15057(m, Q)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	bu = 0
	iJ = base.B2i32(cQ <= bu)
	if cQ <= bu {
		goto a4
	}
	cR = bu
a5:
	Fn15841(m, cR, 8982766, 163)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	if iJ == 0 {
		z = 1
		goto d
	}
	goto ac
i:
	iC = *(*int32)(unsafe.Add(a, uint32(c)+64))
	Fn15841(m, iC, 8982766, 330)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	Fn14172(m, T)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	Fn15841(m, S, 8982766, 332)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	z = R
	goto d
t:
	cO = 0
	R = cO
	S = as
	T = cO
	goto i
m:
	as = 0
	goto t
av:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = af
	hl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch hl {
	case 0:
		bk = l0
		bl = 24
		goto H
	case 1:
		goto a6
	default:
		x = af
	case 5:
		goto a7
	}
a8:
	if x == 0 {
		z = af
		goto d
	}
	hp = *(*int32)(unsafe.Add(a, uint32(x)+64))
	hq = Fn14536(m, l0, c, c+72)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	if hq == 0 {
		as = N
		goto t
	}
	cv = c + 76
	hs = *(*int32)(unsafe.Add(a, uint32(c)))
	if cv != 0 {
		goto a9
	}
ba:
	hu = *(*int32)(unsafe.Add(a, uint32(c)+76))
	hv = Fn16067(m, 0)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	if hu == hv {
		goto bb
	}
bc:
	cy = Fn15658(m, x, 920, 2048, 4102, -2, 0)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	if cy <= 0 {
		goto bd
	}
	hP = Fn15658(m, x, 920, 2048, 4104, 0, c+60)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	if hP <= 0 {
		goto m
	}
	cz = 0
	switch cy - 1 {
	case 0:
		goto be
	case 1:
		goto ae
	default:
		R = af
		S = N
		T = cz
		goto i
	}
aw:
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch f0 {
	case 0:
		bb = l0
		bc = 24
		goto I
	case 1:
		goto bf
	default:
		q = 0
	case 5:
		goto bg
	}
bh:
	if q == 0 {
		goto bi
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(q)+68))
	if f4 == 0 {
		goto bj
	}
bk:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	gx = Fn14535(m, l0, c+76, c+72)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	if gx == 0 {
		v = h
		w = h
		goto f
	}
	cl = c - -64
	bi = c + 56
	cm = c + 60
	cn = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if cl != 0 {
		goto bl
	}
bm:
	if bi == 0 {
		goto J
	}
	bj = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	if bj == 0 {
		goto bn
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = gA
	if cm == 0 {
		goto J
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	*(*int32)(unsafe.Add(a, uint32(cm))) = gB
J:
	gC = *(*int32)(unsafe.Add(a, uint32(c)+64))
	gD = Fn16077(m, gC)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	if gD != 245 {
		goto bo
	}
	gI = Fn15006(m, q)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	if gI <= 0 {
		v = h
		w = h
		goto f
	}
	gK = Fn15008(m, q, 23438188)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	if gK <= 0 {
		v = h
		w = h
		goto f
	}
	gM = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if gM != 16 {
		v = h
		w = h
		goto f
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+60))
	gN = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(cp)))
	I = Fn14170(m, 0, c+68, gO)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	if I == 0 {
		goto bp
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if gQ == 1 {
		goto bq
	}
	aq = 0
br:
	if aq == 0 {
		v = I
		w = h
		goto f
	}
	gT = *(*int32)(unsafe.Add(a, uint32(I)))
	gU = Fn16076(m, c, 50, gT, 0)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	if gU <= 0 {
		v = I
		w = h
		goto f
	}
	gW = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(q)+8))
	Q = Fn15078(m, gW, c, gX)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	if Q == 0 {
		v = I
		w = h
		goto f
	}
	if Q == 0 {
		goto bs
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	cq = gZ & 983047
bt:
	if cq != 65538 {
		goto u
	}
	cr = 0
	g0 = Fn15070(m, aq, Q, cr, cr)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	if g0 == 0 {
		goto u
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	g3 = Fn15097(m, aq, g2)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	if g3 <= 0 {
		goto u
	}
	g5 = Fn15107(m, aq)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	g7 = Fn15009(m, q, g5)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	if g7 <= 0 {
		goto u
	}
	g9 = Fn15102(m, Q)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	hb = Fn16067(m, g9)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	hd = Fn15007(m, q, hb)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	if hd <= 0 {
		goto u
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if cs == 0 {
		goto bu
	}
	hf = *(*int32)(unsafe.Add(a, uint32(c)+72))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = Fn15855(m, hg, ct, 8982766, 150)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	if cu != 0 {
		bt = cu
		cP = ct
		goto ad
	}
u:
	v = I
	w = Q
f:
	Fn14172(m, v)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	Fn15057(m, w)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	Fn15841(m, 0, 8982766, 163)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	goto ac
I:
	f2 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2+bc)))
	q = f3
	goto bh
bg:
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bb = f1
	bc = 36
	goto I
bf:
	bb = l0
	bc = 20
	goto I
bi:
	z = 0
	goto d
bj:
	aE = 0
	f5 = Fn14536(m, l0, c - -64, c+60)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	if f5 == 0 {
		z = aE
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if bd == 0 {
		z = aE
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if be == 0 {
		z = aE
		goto d
	}
	bf = c + 76
	ch = c + 72
	if c != 0 {
		goto bv
	}
bw:
	if bf == 0 {
		goto K
	}
	bg = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if bg == 0 {
		goto bx
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = f8
	if ch == 0 {
		goto K
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	*(*int32)(unsafe.Add(a, uint32(ch))) = f9
K:
	ga = *(*int32)(unsafe.Add(a, uint32(c)))
	gb = Fn16077(m, ga)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	if gb != 920 {
		goto w
	}
	gd = *(*int32)(unsafe.Add(a, uint32(c)+76))
	switch gd + 1 {
	case 0, 6:
		goto by
	default:
		U = e
		V = e
		W = 0
		X = e
		goto h
	}
bv:
	f7 = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f7
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint32(bf))) = -1
	goto K
by:
	aF = *(*int32)(unsafe.Add(a, uint32(q)+64))
	if aF == 0 {
		goto w
	}
	ge = Fn15612(m, aF, 9013152)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	if ge == 0 {
		goto w
	}
	ci = *(*int32)(unsafe.Add(a, uint32(be)))
	cj = *(*int32)(unsafe.Add(a, uint32(be)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cj
	if cj == 0 {
		goto w
	}
	bh = 0
	if ci == bh {
		U = e
		V = e
		W = bh
		X = e
		goto h
	}
	H = Fn14142(m, c+68, ci)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	if H == 0 {
		U = e
		V = e
		W = bh
		X = e
		goto h
	}
	aG = Fn15623(m, aF)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	O = Fn14035(m, H, 0)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	if O == 0 {
		goto bz
	}
	P = Fn15838(m, aG, 8982766, 60)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	if P == 0 {
		goto bA
	}
	if aG < 0 {
		goto bB
	}
	gk = Fn14352(m, O, P, aG, 0, 1)
	a = m.M
	ck = gk
bC:
	if ck < 0 {
		goto bD
	}
	ae = Fn15594(m)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	if ae == 0 {
		goto bE
	}
	gm = Fn15587(m, ae, aF)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	if gm == 0 {
		goto ab
	}
	gp = Fn15618(m, ae, P, aG)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	if gp <= 0 {
		goto ab
	}
	gr = Fn15428(m, q, ae)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	Fn14084(m, H)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	Fn14339(m, O)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	Fn15841(m, P, 8982766, 76)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	Fn15598(m, ae)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	if gr <= 0 {
		goto aa
	}
	goto bk
bz:
	bw = H
	bx = 0
	goto G
bA:
	bw = H
	bx = O
	goto G
bB:
	ck = -1
	goto bC
bD:
	U = H
	V = e
	W = O
	X = P
	goto h
bE:
	U = H
	V = e
	W = O
	X = P
	goto h
bl:
	gz = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = gz
	goto bm
bn:
	*(*int32)(unsafe.Add(a, uint32(bi))) = -1
	goto J
bo:
	Fn14959(m)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	Fn14960(m, 8982766, 107, 8635947)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	co = 0
	Fn14961(m, 46, 186, co, co)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	v = h
	w = h
	goto f
bp:
	v = 0
	w = h
	goto f
bq:
	gR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+24))
	aq = gS
	goto br
bs:
	cq = 0
	goto bt
bu:
	bt = 0
	cP = h
	goto ad
H:
	hn = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(hn+bl)))
	x = ho
	goto a8
a7:
	hm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bk = hm
	bl = 36
	goto H
a6:
	bk = l0
	bl = 20
	goto H
a9:
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = ht
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	hx = Fn15624(m, hp, 8990353, c+68)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	if hx == 0 {
		as = N
		goto t
	}
	hz = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bm = Fn14034(m, hz, 0)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	hB = *(*int32)(unsafe.Add(a, uint32(c)+68))
	Fn14339(m, hB)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	if bm == 0 {
		as = N
		goto t
	}
	cw = Fn14143(m, bm, c - -64)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	Fn14084(m, bm)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	if cw <= 0 {
		as = N
		goto t
	}
	hF = *(*int32)(unsafe.Add(a, uint32(c)+72))
	hG = *(*int32)(unsafe.Add(a, uint32(c)+64))
	Fn14085(m, hF, hG, cw)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+72))
	hI = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = 0 | hI&-16 | 8
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	hJ = *(*int32)(unsafe.Add(a, uint32(c)))
	hK = Fn16067(m, 920)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	hM = Fn14173(m, hJ, hK, -1, 0)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	goto bc
bd:
	R = af
	S = N
	T = 0
	goto i
ae:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if cA == 0 {
		goto bF
	}
	hV = *(*int32)(unsafe.Add(a, uint32(cA)))
	if hV != 64 {
		R = af
		S = N
		T = cz
		goto i
	}
bG:
	hW = Fn14535(m, l0, c, c+68)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	if hW == 0 {
		goto m
	}
	hY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if hY == 1 {
		goto bH
	}
	ar = 0
bI:
	if ar == 0 {
		goto bJ
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	cC = h1
bK:
	cD = Fn15102(m, cC)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	h3 = Fn16067(m, cD)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	h5 = Fn15007(m, x, h3)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	if h5 <= 0 {
		goto m
	}
	h7 = Fn15107(m, ar)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	y = Fn14131(m, 23328664)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	if y == 0 {
		goto m
	}
	ia = Fn16067(m, cD)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ia
	bn = Fn14131(m, 23328344)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bn
	if bn == 0 {
		goto v
	}
	id = Fn15095(m, ar, bn)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	if id <= 0 {
		goto v
	}
	cE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(cE)))
	switch bo - 1 {
	case 0, 4:
		bp = bo
		goto af
	default:
	}
	ig = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	if ig != 0 {
		bp = bo
		goto af
	}
	bp = 0
af:
	if bp == 0 {
		goto bL
	}
bM:
	ij = Fn15009(m, x, h7)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	if ij <= 0 {
		goto v
	}
	cF = 0
	cG = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if cG == cF {
		goto bN
	}
	il = *(*int32)(unsafe.Add(a, uint32(c)+68))
	im = *(*int32)(unsafe.Add(a, uint32(il)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(cG)))
	cJ = Fn15855(m, im, cI, 8982766, 302)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	if cJ == 0 {
		goto v
	}
	cK = cI
	bq = cJ
bO:
	io = Fn15010(m, x, bq, cK)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	if io <= 0 {
		R = cF
		S = bq
		T = y
		goto i
	}
	br = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = br
	cL = Fn14171(m, y, c - -64)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	if cL <= 0 {
		cN = br
		goto bP
	}
	aH = Fn14083(m)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	if aH == 0 {
		goto v
	}
	is = *(*int32)(unsafe.Add(a, uint32(c)+64))
	Fn14085(m, aH, is, cL)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	iu = *(*int32)(unsafe.Add(a, uint32(c)))
	iv = Fn16067(m, 245)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	cM = Fn14173(m, iu, iv, 16, aH)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	if cM != 0 {
		R = cM
		S = br
		T = y
		goto i
	}
	Fn14084(m, aH)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
v:
	cN = 0
bP:
	R = 0
	S = cN
	T = y
	goto i
be:
	hR = Fn15006(m, x)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	if hR <= 0 {
		goto m
	}
	goto ae
bF:
	cB = 23438188
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cB
	hT = Fn15008(m, x, cB)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	if hT <= 0 {
		goto m
	}
	goto bG
bH:
	hZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+24))
	ar = h0
	goto bI
bJ:
	cC = 0
	goto bK
bL:
	ih = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Fn14156(m, ih)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 0
	goto bM
bN:
	cH = 0
	cK = cH
	bq = cH
	goto bO
a4:
	cR = bt
	goto a5
a1:
	iX = m.G0
	b = iX - 96
	m.G0 = b
	switch l1 {
	case 0:
		goto bQ
	case 1:
		goto bR
	default:
	}
	Fn14959(m)
	a = m.M
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	Fn14960(m, 8986546, 398, 8815494)
	a = m.M
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	dF = 0
	Fn14961(m, 46, 125, dF, dF)
	a = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	A = e
g:
	m.G0 = b + 96
	return A
x:
	Fn14959(m)
	a = m.M
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	Fn14960(m, 8986546, 250, 8451985)
	a = m.M
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	bP = 0
	Fn14961(m, 46, 189, bP, bP)
	a = m.M
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	A = bP
	goto g
y:
	Fn15057(m, aS)
	a = m.M
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	Fn14172(m, au)
	a = m.M
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	mk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn15841(m, mk, 8986546, 222)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	if aR == 0 {
		A = 1
		goto g
	}
	goto x
j:
	aR = Y
	aS = aw
	goto y
c:
	mf = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn15841(m, mf, 8986546, 383)
	a = m.M
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	Fn14172(m, l)
	a = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	A = n
	goto g
k:
	dG = 0
	l = dG
	n = dG
	goto c
bQ:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dn
	kQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch kQ {
	case 0:
		bJ = l0
		bK = 24
		goto L
	case 1:
		goto bS
	default:
		k = dn
	case 5:
		goto bT
	}
bU:
	if k == 0 {
		A = e
		goto g
	}
	kU = *(*int32)(unsafe.Add(a, uint32(k)+64))
	kV = Fn14536(m, l0, b, b+88)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	if kV == 0 {
		goto bV
	}
	do = b + 92
	kX = *(*int32)(unsafe.Add(a, uint32(b)))
	if do != 0 {
		goto bW
	}
bX:
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	k0 = Fn16067(m, 0)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	if kZ == k0 {
		goto bY
	}
bZ:
	dr = Fn15658(m, k, 408, 2048, 4100, -2, 0)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	if dr <= 0 {
		goto b0
	}
	ld = Fn15658(m, k, 408, 2048, 4102, 0, b+72)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	if ld <= 0 {
		goto k
	}
	lf = m.G0
	p = lf - 80
	m.G0 = p
	if k != 0 {
		goto b1
	}
b2:
	Fn14959(m)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	Fn14960(m, 8981004, 26, 8533894)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	ds = 0
	Fn14961(m, 6, 147, ds, ds)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	J = -2
z:
	m.G0 = p + 80
	if J < 0 {
		goto b3
	}
	if dr != 1 {
		l = 0
		n = e
		goto c
	}
	ls = Fn15040(m, k)
	a = m.M
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	if ls <= 0 {
		goto k
	}
	lu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if lu == 0 {
		goto b4
	}
b5:
	lx = Fn14535(m, l0, b, b+84)
	a = m.M
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	if lx == 0 {
		goto k
	}
	lz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	if J == 1 {
		goto b6
	}
	dx = J
b7:
	if J != 0 {
		goto b8
	}
	dy = 946
b9:
	lB = Fn16089(m, b+76, lA, dy)
	a = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	if lB == 0 {
		goto k
	}
	lD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if lD == 1 {
		goto ca
	}
	ax = 0
cb:
	if ax == 0 {
		goto cc
	}
	lG = *(*int32)(unsafe.Add(a, uint32(ax)))
	dz = lG
cd:
	lH = Fn15102(m, dz)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	dA = Fn15107(m, ax)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	i = Fn14131(m, 23328664)
	a = m.M
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	if i == 0 {
		goto k
	}
	lL = Fn16067(m, lH)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = lL
	bM = Fn14131(m, 23328344)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bM
	F = 0
	if bM == F {
		l = i
		n = F
		goto c
	}
	lO = Fn15095(m, ax, bM)
	a = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	if lO <= 0 {
		l = i
		n = F
		goto c
	}
	dB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(dB)))
	switch bN - 1 {
	case 0, 4:
		bO = bN
		goto ag
	default:
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	if lQ != 0 {
		bO = bN
		goto ag
	}
	bO = 0
ag:
	if bO == 0 {
		goto ce
	}
cf:
	lT = Fn15042(m, k, dA)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	if lT <= 0 {
		l = i
		n = F
		goto c
	}
	lV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dC = Fn14459(m, b+80, i, lV, dA)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	if dC <= 0 {
		l = i
		n = F
		goto c
	}
	lX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	lY = Fn15043(m, k, lX, dC)
	a = m.M
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	if lY <= 0 {
		l = i
		n = F
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	dD = Fn14171(m, i, b+80)
	a = m.M
	l2 = m.ExcPending
	if l2 != 0 {
		goto a
	}
	if dD <= 0 {
		l = i
		n = F
		goto c
	}
	aQ = Fn14083(m)
	a = m.M
	l3 = m.ExcPending
	if l3 != 0 {
		goto a
	}
	if aQ == 0 {
		l = i
		n = F
		goto c
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn14085(m, aQ, l4, dD)
	a = m.M
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	l6 = *(*int32)(unsafe.Add(a, uint32(b)))
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	l8 = Fn16067(m, l7)
	a = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	dE = Fn14173(m, l6, l8, 16, aQ)
	a = m.M
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	if dE != 0 {
		goto cg
	}
	Fn14084(m, aQ)
	a = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	l = i
	n = F
	goto c
bR:
	iY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch iY {
	case 0:
		by = l0
		bz = 24
		goto M
	case 1:
		goto ch
	default:
		g = 0
	case 5:
		goto ci
	}
cj:
	if g == 0 {
		goto ck
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if i2 != 0 {
		goto ah
	}
	i3 = Fn14536(m, l0, b+72, b+68)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	if i3 == 0 {
		A = e
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bA == 0 {
		A = e
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bB == 0 {
		A = e
		goto g
	}
	cT = b + 84
	bC = b + 80
	cU = b + 76
	if cT != 0 {
		goto cl
	}
cm:
	if bC == 0 {
		goto N
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if bD == 0 {
		goto cn
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = i6
	if cU == 0 {
		goto N
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	*(*int32)(unsafe.Add(a, uint32(cU))) = i7
N:
	aI = 0
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	i9 = Fn16077(m, i8)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	if i9 != 408 {
		ah = aI
		goto n
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+80))
	switch cV + 1 {
	case 0, 6:
		goto co
	default:
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	switch cV - 6 {
	case 0:
		goto cp
	default:
	case 10:
		goto cq
	}
	Fn14959(m)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	Fn14960(m, 8986546, 63, 8699697)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	c3 = 0
	Fn14961(m, 46, 187, c3, c3)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	Fn15598(m, 0)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
O:
	Fn14959(m)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	Fn14960(m, 8986546, 244, 8451985)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	c7 = 0
	Fn14961(m, 46, 188, c7, c7)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	A = e
	goto g
M:
	i0 = *(*int32)(unsafe.Add(a, uint32(by)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0+bz)))
	g = i1
	goto cj
ci:
	iZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	by = iZ
	bz = 36
	goto M
ch:
	by = l0
	bz = 20
	goto M
ck:
	A = e
	goto g
ah:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	jS = Fn14535(m, l0, b+84, b+80)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	if jS == 0 {
		goto x
	}
	c8 = b + 68
	bF = b - -64
	c9 = b + 60
	da = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if c8 != 0 {
		goto cr
	}
cs:
	if bF == 0 {
		goto P
	}
	bG = *(*int32)(unsafe.Add(a, uint32(da)+4))
	if bG == 0 {
		goto ct
	}
	jV = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = jV
	if c9 == 0 {
		goto P
	}
	jW = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	*(*int32)(unsafe.Add(a, uint32(c9))) = jW
P:
	jX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	db = Fn16077(m, jX)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	if db == 0 {
		goto o
	}
	jZ = Fn16086(m, db, b+88, b+92)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	if jZ == 0 {
		goto o
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	switch j1 - 946 {
	case 0:
		bH = 0
		goto ai
	case 1:
		goto cu
	default:
	}
o:
	Fn14959(m)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	Fn14960(m, 8986546, 181, 8635945)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	dg = 0
	Fn14961(m, 46, 186, dg, dg)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	goto x
cl:
	i5 = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = i5
	goto cm
cn:
	*(*int32)(unsafe.Add(a, uint32(bC))) = -1
	goto N
cv:
	jM = Fn15428(m, g, at)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	Fn15598(m, at)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	if 0 < jM {
		goto ah
	}
	goto O
n:
	Fn15598(m, ah)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	goto O
aj:
	c5 = *(*int32)(unsafe.Add(a, uint32(bB)))
	c6 = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if c6 == 0 {
		goto ak
	}
	if c5 == 0 {
		goto ak
	}
	jJ = Fn15618(m, at, c6, c5)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	if 0 < jJ {
		goto cv
	}
ak:
	ah = at
	goto n
co:
	cW = *(*int32)(unsafe.Add(a, uint32(g)+64))
	if cW == 0 {
		ah = aI
		goto n
	}
	aJ = Fn15594(m)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	if aJ == 0 {
		ah = aI
		goto n
	}
	jc = Fn15587(m, aJ, cW)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	if jc != 0 {
		at = aJ
		goto aj
	}
	ah = aJ
	goto n
al:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if c4 == 0 {
		ah = aI
		goto n
	}
	at = c4
	goto aj
cw:
	Fn14922(m, aK)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	goto al
cx:
	Fn15645(m, ag)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	goto al
am:
	jy = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn15598(m, jy)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	Fn15645(m, c2)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	Fn14922(m, c1)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	Fn15598(m, 0)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	goto O
cp:
	ag = Fn15643(m, cX, 9127648, cY)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	if ag == 0 {
		goto Q
	}
	jn = Fn15632(m, ag)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	if jn <= 0 {
		goto Q
	}
	jp = Fn16076(m, b, 50, bE, 0)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	if 0 < jp {
		goto cy
	}
cz:
	Fn14959(m)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	Fn14960(m, 8986546, 54, 8699697)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	c0 = 0
	Fn14961(m, 46, 187, c0, c0)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
Q:
	c1 = 0
	c2 = ag
	goto am
cq:
	je = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = je
	jf = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jf
	aK = Fn14935(m, b+92, 9060949, 0, 9127648, 132, cX, cY)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	if aK != 0 {
		goto cA
	}
cB:
	c1 = aK
	c2 = 0
	goto am
cA:
	jh = Fn14897(m, aK, b, b+88)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	if jh != 0 {
		goto cw
	}
	Fn14959(m)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	Fn14960(m, 8986546, 39, 8699697)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	cZ = 0
	Fn14961(m, 46, 187, cZ, cZ)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	goto cB
cC:
	jw = Fn15637(m, ag, b+92)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	if 0 < jw {
		goto cx
	}
	goto Q
cy:
	jr = Fn15118(m, ag, b)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	if 0 < jr {
		goto cC
	}
	goto cz
cr:
	jU = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = jU
	goto cs
ct:
	*(*int32)(unsafe.Add(a, uint32(bF))) = -1
	goto P
cD:
	kp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if kp != 16 {
		goto x
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)+60))
	kq = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = kq
	aO = 0
	kr = *(*int32)(unsafe.Add(a, uint32(dh)))
	au = Fn14170(m, aO, b+76, kr)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	if au == 0 {
		goto cE
	}
	E = 1
	kt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if kt == E {
		goto cF
	}
	av = 0
cG:
	if av == 0 {
		aR = E
		aS = aO
		goto y
	}
	kw = *(*int32)(unsafe.Add(a, uint32(au)))
	kx = Fn16076(m, b, 50, kw, 0)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	kz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aw = Fn15078(m, kz, b, kA)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	if aw == 0 {
		aR = E
		aS = aO
		goto y
	}
	if aw == 0 {
		goto cH
	}
	kC = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	di = kC & 983047
cI:
	if di != 65538 {
		Y = E
		goto j
	}
	dj = 0
	kD = Fn15070(m, av, aw, dj, dj)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	if kD == 0 {
		Y = E
		goto j
	}
	kF = *(*int32)(unsafe.Add(a, uint32(au)+4))
	kG = Fn15097(m, av, kF)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	if kG <= 0 {
		Y = E
		goto j
	}
	dk = Fn15107(m, av)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	kJ = Fn15042(m, g, dk)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	if kJ <= 0 {
		Y = E
		goto j
	}
	kL = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dl = Fn14459(m, b+72, au, kL, dk)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	if dl <= 0 {
		Y = E
		goto j
	}
	kN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	kO = Fn15043(m, g, kN, dl)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	if kO <= 0 {
		Y = E
		goto j
	}
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dm
	Y = dm
	goto j
ai:
	j2 = m.G0
	o = j2 - 80
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+76)) = bH
	if g != 0 {
		goto cJ
	}
cK:
	Fn14959(m)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	Fn14960(m, 8981004, 26, 8533894)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	dc = 0
	Fn14961(m, 6, 147, dc, dc)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
cL:
	aN = -2
R:
	m.G0 = o + 80
	if aN <= 0 {
		goto o
	}
	ke = Fn15040(m, g)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	if ke <= 0 {
		goto o
	}
	kg = *(*int32)(unsafe.Add(a, uint32(b)+88))
	kh = Fn16069(m, kg)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	df = Fn15505(m, kh)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	if df == 0 {
		goto o
	}
	kk = Fn15041(m, g, df)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	if 0 < kk {
		goto cD
	}
	goto o
cu:
	bH = 1
	goto ai
cM:
	j7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if j7 == 0 {
		goto cN
	}
cO:
	if uint32(bH-2) < 4294967293 {
		aN = -2
		goto R
	}
	aM = o + 32
	*(*int64)(unsafe.Add(a, uint32(aM)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = o + 76
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = 8852050
	bI = o + 12
	*(*int32)(unsafe.Add(a, uint32(bI)+16)) = 0
	ea = 0
	*(*int64)(unsafe.Add(a, uint32(bI)+8)) = ea
	*(*int64)(unsafe.Add(a, uint32(bI))) = ea
	j9 = *(*int32)(unsafe.Add(a, uint32(o)+28))
	*(*int32)(unsafe.Add(a, uint32(o)+68)) = j9
	ox = *(*int64)(unsafe.Add(a, uint32(o)+20))
	*(*int64)(unsafe.Add(a, uint32(o)+60)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(o)+12))
	*(*int64)(unsafe.Add(a, uint32(o)+52)) = oy
	dd = Fn15654(m, g, o+32)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	if dd != -2 {
		aN = dd
		goto R
	}
	Fn14959(m)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	Fn14960(m, 8981004, 65, 8851510)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	de = 0
	Fn14961(m, 6, 147, de, de)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	goto cL
cJ:
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if j3&8 != 0 {
		goto cM
	}
	goto cK
cN:
	j8 = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if j8 != 408 {
		aN = -1
		goto R
	}
	goto cO
cE:
	aR = 1
	aS = aO
	goto y
cF:
	ku = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+24))
	av = kv
	goto cG
cH:
	di = 0
	goto cI
L:
	kS = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	kT = *(*int32)(unsafe.Add(a, uint32(kS+bK)))
	k = kT
	goto bU
bT:
	kR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bJ = kR
	bK = 36
	goto L
bS:
	bJ = l0
	bK = 20
	goto L
bV:
	l = 0
	n = e
	goto c
bW:
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(do))) = kY
	goto bX
bY:
	dp = Fn15619(m, kU, b+80)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	if dp <= 0 {
		goto k
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn14085(m, k3, k4, dp)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	k6 = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	*(*int32)(unsafe.Add(a, uint32(dq)+12)) = 0 | k6&-16 | 8
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	k7 = *(*int32)(unsafe.Add(a, uint32(b)))
	k8 = Fn16067(m, 408)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	la = Fn14173(m, k7, k8, -1, 0)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	goto bZ
b0:
	l = 0
	n = e
	goto c
cP:
	lk = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if lk != 0 {
		goto an
	}
	ll = *(*int32)(unsafe.Add(a, uint32(k)+60))
	if ll == 408 {
		goto an
	}
	J = -1
	goto z
b1:
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if lg&8 != 0 {
		goto cP
	}
	goto b2
an:
	aP = p + 32
	*(*int64)(unsafe.Add(a, uint32(aP)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = p + 76
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = 8852050
	bL = p + 12
	*(*int32)(unsafe.Add(a, uint32(bL)+16)) = 0
	eb = 0
	*(*int64)(unsafe.Add(a, uint32(bL)+8)) = eb
	*(*int64)(unsafe.Add(a, uint32(bL))) = eb
	lm = *(*int32)(unsafe.Add(a, uint32(p)+28))
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = lm
	oz = *(*int64)(unsafe.Add(a, uint32(p)+20))
	*(*int64)(unsafe.Add(a, uint32(p)+60)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(p)+12))
	*(*int64)(unsafe.Add(a, uint32(p)+52)) = oA
	ln = Fn15655(m, k, p+32)
	a = m.M
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	switch ln + 2 {
	case 0:
		goto cQ
	default:
		J = -1
		goto z
	case 3:
	}
	du = *(*int32)(unsafe.Add(a, uint32(p)+76))
	if 1 < uint32(du) {
		goto cR
	}
	dv = du
cS:
	J = dv
	goto z
cQ:
	Fn14959(m)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	Fn14960(m, 8981004, 86, 8851546)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	dt = 0
	Fn14961(m, 6, 147, dt, dt)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	J = -2
	goto z
cR:
	dv = -1
	goto cS
b3:
	l = 0
	n = e
	goto c
b4:
	dw = 23438188
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dw
	lv = Fn15041(m, k, dw)
	a = m.M
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	if lv <= 0 {
		goto k
	}
	goto b5
b6:
	dx = 947
	goto b7
b8:
	dy = dx
	goto b9
ca:
	lE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+24))
	ax = lF
	goto cb
cc:
	dz = 0
	goto cd
ce:
	lR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn14156(m, lR)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	goto cf
cg:
	l = i
	n = dE
	goto c
a2:
	mr = m.G0
	f = mr - 32
	m.G0 = f
	switch l1 {
	case 0:
		goto cT
	case 1:
		goto cU
	default:
	}
	Fn14959(m)
	a = m.M
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	Fn14960(m, 8987595, 198, 8815538)
	a = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	bW = 0
	Fn14961(m, 46, 125, bW, bW)
	a = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	j = bW
b:
	m.G0 = f + 32
	return j
ao:
	bX = -1
	dT = Fn14180(m, dS)
	a = m.M
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	if dT == 0 {
		goto p
	}
	nK = *(*int32)(unsafe.Add(a, uint32(r)))
	dU = Fn14180(m, nK)
	a = m.M
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	if dU == 0 {
		goto p
	}
	bY = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if bY == 0 {
		goto cV
	}
	dW = f + 24
	bZ = f + 16
	dX = f + 20
	if dW != 0 {
		goto cW
	}
cX:
	if bZ == 0 {
		goto S
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if b0 == 0 {
		goto cY
	}
	nN = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = nN
	if dX == 0 {
		goto S
	}
	nO = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	*(*int32)(unsafe.Add(a, uint32(dX))) = nO
S:
	nP = *(*int32)(unsafe.Add(a, uint32(f)+24))
	nQ = Fn16077(m, nP)
	a = m.M
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	if nQ != 935 {
		goto cZ
	}
	nW = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if nW != 4 {
		goto c0
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	n1 = *(*int32)(unsafe.Add(a, uint32(d0)+8))
	n2 = *(*int32)(unsafe.Add(a, uint32(d0)))
	b1 = n1
	aU = n2
c1:
	n3 = Fn16395(m, G, 4)
	a = m.M
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	if n3 <= 0 {
		goto p
	}
	n5 = Fn16397(m, G, dU)
	a = m.M
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	if n5 <= 0 {
		goto p
	}
	n7 = Fn16398(m, G, dT)
	a = m.M
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	if n7 <= 0 {
		goto p
	}
	if b1 == 0 {
		goto c2
	}
	aA = Fn15855(m, b1, aU, 8987595, 103)
	a = m.M
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	if aA == 0 {
		goto p
	}
	ob = m.G0
	t = ob - 80
	m.G0 = t
	if G != 0 {
		goto c3
	}
c4:
	Fn14959(m)
	a = m.M
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	Fn14960(m, 8987356, 1156, 8714598)
	a = m.M
	oe = m.ExcPending
	if oe != 0 {
		goto a
	}
	d1 = 0
	Fn14961(m, 6, 147, d1, d1)
	a = m.M
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	aV = -2
T:
	m.G0 = t + 80
	if 0 < aV {
		goto c5
	}
	Fn15841(m, aA, 8987595, 109)
	a = m.M
	om = m.ExcPending
	if om != 0 {
		goto a
	}
p:
	Fn16347(m, r)
	a = m.M
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	j = bX
	goto b
q:
	Fn16347(m, aj)
	a = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	nG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	Fn14084(m, nG)
	a = m.M
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	Fn14084(m, al)
	a = m.M
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	j = ak
	goto b
A:
	aj = 0
	ak = B
	al = e
	goto q
B:
	aj = D
	ak = B
	al = 0
	goto q
cT:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	mO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch mO {
	case 0:
		bT = l0
		bU = 24
		goto U
	case 1:
		goto c6
	default:
		C = B
	case 5:
		goto c7
	}
c8:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1
	mS = Fn14546(m, l0, f+16)
	a = m.M
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	if mS <= 0 {
		j = B
		goto b
	}
	if C == 0 {
		goto ap
	}
	mU = Fn16396(m, C, f+12)
	a = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	if mU <= 0 {
		j = B
		goto b
	}
	mW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	switch mW - 1 {
	case 0:
		goto ap
	default:
		j = B
		goto b
	case 3:
		goto c9
	}
cU:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aT
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aT
	ms = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch ms {
	case 0:
		bQ = l0
		bR = 24
		goto V
	case 1:
		goto da
	default:
		G = aT
	case 5:
		goto db
	}
dc:
	if G == 0 {
		j = aT
		goto b
	}
	dH = -1
	mw = Fn14546(m, l0, f+28)
	a = m.M
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	if mw == 0 {
		j = dH
		goto b
	}
	my = *(*int32)(unsafe.Add(a, uint32(f)+28))
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	dI = Fn16077(m, mz)
	a = m.M
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	if dI == 6 {
		goto dd
	}
	if dI != 919 {
		goto de
	}
	mE = *(*int32)(unsafe.Add(a, uint32(f)+28))
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+4))
	r = Fn14072(m, 23544700, mF)
	a = m.M
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	if r != 0 {
		goto df
	}
dg:
	Fn14959(m)
	a = m.M
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	Fn14960(m, 8987595, 69, 8452002)
	a = m.M
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	dL = 0
	Fn14961(m, 46, 191, dL, dL)
	a = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	Fn16347(m, 0)
	a = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	j = -1
	goto b
V:
	mu = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	mv = *(*int32)(unsafe.Add(a, uint32(mu+bR)))
	G = mv
	goto dc
db:
	mt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bQ = mt
	bR = 36
	goto V
da:
	bQ = l0
	bR = 20
	goto V
dd:
	j = 1
	goto b
de:
	Fn14959(m)
	a = m.M
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	Fn14960(m, 8987595, 62, 8452002)
	a = m.M
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	dJ = 0
	Fn14961(m, 46, 192, dJ, dJ)
	a = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	j = dH
	goto b
df:
	dK = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if dK == 0 {
		goto dh
	}
	bS = Fn14181(m, dK)
	a = m.M
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bS
	if bS != 0 {
		dS = bS
		goto ao
	}
	Fn16347(m, r)
	a = m.M
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	goto dg
dh:
	mH = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dS = mH
	goto ao
U:
	mQ = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	mR = *(*int32)(unsafe.Add(a, uint32(mQ+bU)))
	C = mR
	goto c8
c7:
	mP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bT = mP
	bU = 36
	goto U
c6:
	bT = l0
	bU = 20
	goto U
c9:
	m2 = Fn15650(m, C, 9132780)
	a = m.M
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	if m2 == 0 {
		dM = -1
		goto di
	}
	m4 = Fn15658(m, C, 6, 1536, 4107, 0, f+28)
	a = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	dM = m4
di:
	if dM <= 0 {
		goto A
	}
	m6 = Fn16399(m, C, f+24)
	a = m.M
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	if m6 <= 0 {
		goto A
	}
	m8 = m.G0
	s = m8 - 80
	m.G0 = s
	if C != 0 {
		goto dj
	}
dk:
	Fn14959(m)
	a = m.M
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	Fn14960(m, 8987356, 1189, 8714631)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	dN = 0
	Fn14961(m, 6, 147, dN, dN)
	a = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	ai = -2
W:
	m.G0 = s + 80
	if ai < 0 {
		goto A
	}
	D = Fn14131(m, 23544700)
	a = m.M
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	if D == 0 {
		goto A
	}
	nj = *(*int32)(unsafe.Add(a, uint32(f)+28))
	nk = Fn14179(m, D, nj)
	a = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	if nk == 0 {
		goto B
	}
	nm = *(*int32)(unsafe.Add(a, uint32(f)+24))
	nn = Fn14182(m, D+4, nm)
	a = m.M
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	if nn == 0 {
		goto B
	}
	if ai != 0 {
		goto dl
	}
dm:
	nu = Fn14092(m, D, 23544700, f+20)
	a = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	if nu == 0 {
		goto B
	}
	nw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	nx = Fn16067(m, 919)
	a = m.M
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	nz = *(*int32)(unsafe.Add(a, uint32(f)+20))
	nA = Fn14173(m, nw, nx, 16, nz)
	a = m.M
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	if nA == 0 {
		goto B
	}
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = dR
	aj = D
	ak = 1
	al = dR
	goto q
ap:
	mX = *(*int32)(unsafe.Add(a, uint32(f)+16))
	mY = Fn16067(m, 6)
	a = m.M
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	m0 = Fn14173(m, mX, mY, 5, 0)
	a = m.M
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	j = m0
	goto b
dn:
	dO = -1
	nd = Fn15650(m, C, 9132780)
	a = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	if nd == 0 {
		ai = dO
		goto W
	}
	ay = s + 32
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = f + 8
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = 7
	*(*int32)(unsafe.Add(a, uint32(ay))) = 8714664
	bV = s + 12
	*(*int32)(unsafe.Add(a, uint32(bV)+16)) = 0
	ec = 0
	*(*int64)(unsafe.Add(a, uint32(bV)+8)) = ec
	*(*int64)(unsafe.Add(a, uint32(bV))) = ec
	nf = *(*int32)(unsafe.Add(a, uint32(s)+28))
	*(*int32)(unsafe.Add(a, uint32(s)+68)) = nf
	oB = *(*int64)(unsafe.Add(a, uint32(s)+20))
	*(*int64)(unsafe.Add(a, uint32(s)+60)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(s)+12))
	*(*int64)(unsafe.Add(a, uint32(s)+52)) = oC
	ng = Fn15652(m, C, s+32)
	a = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	if ng == 0 {
		ai = dO
		goto W
	}
	dP = *(*int32)(unsafe.Add(a, uint32(s)+48))
	ai = dP | dP>>31
	goto W
dj:
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if m9&6 != 0 {
		goto dn
	}
	goto dk
dl:
	az = Fn14086(m, 4)
	a = m.M
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	if az == 0 {
		goto do
	}
	nq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	nr = Fn14081(m, az, nq, ai)
	a = m.M
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	if nr == 0 {
		aj = D
		ak = B
		al = az
		goto q
	}
	dQ = Fn14174(m, 935, 4, az)
	a = m.M
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = dQ
	if dQ == 0 {
		aj = D
		ak = B
		al = az
		goto q
	}
	goto dm
do:
	aj = D
	ak = B
	al = 0
	goto q
cV:
	dV = 0
	b1 = dV
	aU = dV
	goto c1
cW:
	nM = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = nM
	goto cX
cY:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = -1
	goto S
cZ:
	Fn14959(m)
	a = m.M
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	Fn14960(m, 8987595, 84, 8452002)
	a = m.M
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	dY = 0
	Fn14961(m, 46, 193, dY, dY)
	a = m.M
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	Fn16347(m, r)
	a = m.M
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	j = bX
	goto b
c0:
	Fn14959(m)
	a = m.M
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	Fn14960(m, 8987595, 88, 8452002)
	a = m.M
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	dZ = 0
	Fn14961(m, 46, 190, dZ, dZ)
	a = m.M
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	Fn16347(m, r)
	a = m.M
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	j = bX
	goto b
c2:
	Fn16347(m, r)
	a = m.M
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	j = 1
	goto b
dp:
	og = Fn15650(m, G, 9132780)
	a = m.M
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	if og == 0 {
		goto dq
	}
	aB = t + 32
	if aA|aU != 0 {
		goto dr
	}
	d2 = 9355702
ds:
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = d2
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(aB))) = 8714664
	b2 = t + 12
	*(*int32)(unsafe.Add(a, uint32(b2)+16)) = 0
	ed = 0
	*(*int64)(unsafe.Add(a, uint32(b2)+8)) = ed
	*(*int64)(unsafe.Add(a, uint32(b2))) = ed
	oi = *(*int32)(unsafe.Add(a, uint32(t)+28))
	*(*int32)(unsafe.Add(a, uint32(t)+68)) = oi
	oD = *(*int64)(unsafe.Add(a, uint32(t)+20))
	*(*int64)(unsafe.Add(a, uint32(t)+60)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(t)+12))
	*(*int64)(unsafe.Add(a, uint32(t)+52)) = oE
	d3 = Fn15654(m, G, t+32)
	a = m.M
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	if d3 <= 0 {
		aV = d3
		goto T
	}
	Fn15841(m, aA, 8987356, 1179)
	a = m.M
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	aV = 1
	goto T
c3:
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if oc&6 != 0 {
		goto dp
	}
	goto c4
dq:
	aV = -1
	goto T
dr:
	d2 = aA
	goto ds
c5:
	Fn16347(m, r)
	a = m.M
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	j = 1
	goto b
a3:
	Fn14959(m)
	a = m.M
	op = m.ExcPending
	if op != 0 {
		goto a
	}
	Fn14960(m, 8974657, 152, 8702910)
	a = m.M
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
	d7 = 0
	Fn14961(m, 46, 125, d7, d7)
	a = m.M
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	return 0
}
func Fn24175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var qo, qp, il, b, d, e, h, a6, c, qq, av, im, qr, dy, in, a7 int32
	var fs, qs, io, ip, ft, iq, ir, qt, qu, qv, qw, dz, qx, aw, is, qy int32
	var dA, it, a8, fu, qz, iu, iv, fv, iw, ix, qA, qB, qC, qD, dB, qE int32
	var cb, fw, iy, qF, qG, dC, iz, a9, dD, qH, iA, fx, iB, iC, qI, qJ int32
	var qK, qL, qM, iD, iE, iF, iG, iH, iI, iJ, qN, cc, iK, iL, iM, qO int32
	var qP, dE, iN, ba, dF, qQ, iO, fy, iP, iQ, qR, qS, qT, qU, qV, qW int32
	var iR, fz, iS, fA, fB, iT, fC, cd, iU, fD, iV, qX, ce, iW, iX, iY int32
	var qY, qZ, dG, iZ, bb, dH, q0, i0, fE, i1, i2, q1, q2, q3, q4, q5 int32
	var q6, fF, i3, fG, i4, fH, i5, i6, fI, i7, i8, q7, q8, i9, q9, ra int32
	var rb, ja, bc, rc, rd, re, rf, jb, rg, rh, ri, jc, rj, rk, cf, rl int32
	var rm, rn, ro, fJ, rp, rq, V, W, jd, rr, rs, ax, rt, je, fK, jf int32
	var ru, rv, rw, rx, cg, ry, jg, jh, rz, ji, rA, rB, ch, rC, dI, rD int32
	var rE, jj, fL, rF, fM, fN, rG, fO, jk, H, jl, jm, jn, ay, fP, jo int32
	var rH, dJ, rI, ci, x, fQ, jp, rJ, rK, rL, rM, j, rN, dK, bd, fR int32
	var rO, rP, rQ, jq, rR, rS, fS, jr, rT, dL, fT, rU, rV, js, rW, rX int32
	var jt, ju, rY, jv, rZ, r0, r1, jw, fU, r2, r3, jx, jy, r4, jz, r5 int32
	var r6, r7, jA, r8, r9, cj, ck, sa, cl, sb, sc, sd, jB, jC, dM, dN int32
	var se, sf, jD, jE, jF, sg, sh, si, sj, sk, k, sl, dO, be, fV, sm int32
	var sn, so, jG, sp, sq, fW, jH, sr, dP, fX, ss, st, jI, su, sv, jJ int32
	var jK, sw, jL, sx, sy, sz, jM, fY, sA, sB, jN, jO, sC, jP, sD, sE int32
	var sF, jQ, sG, sH, cm, cn, sI, co, sJ, sK, sL, jR, sM, sN, sO, sP int32
	var sQ, dQ, fZ, jS, f0, dR, sR, jT, cp, B, sS, az, jU, jV, E, jW int32
	var sT, jX, sU, jY, sV, jZ, sW, j0, sX, j1, sY, C, aA, j2, sZ, dS int32
	var j3, bf, f1, s0, j4, j5, f2, j6, j7, s1, s2, s3, s4, dT, s5, j8 int32
	var j9, aB, ka, s6, dU, kb, bg, f3, s7, kc, kd, f4, ke, kf, s8, s9 int32
	var ta, tb, dV, kg, tc, f5, td, kh, ki, te, aC, kj, tf, dW, kk, bh int32
	var f6, tg, kl, km, f7, kn, ko, th, ti, tj, tk, dX, tl, tm, kp, bi int32
	var tn, kq, to, kr, tp, ks, f8, kt, ku, dY, f9, ga, kv, kw, aD, kx int32
	var ky, tq, dZ, kz, bj, gb, tr, kA, kB, gc, kC, kD, ts, tt, tu, tv int32
	var d0, tw, cq, cr, kE, tx, ty, kF, kG, kH, kI, kJ, aE, kK, tz, d1 int32
	var kL, bk, gd, tA, kM, kN, ge, kO, kP, tB, tC, tD, tE, d2, tF, tG int32
	var kQ, kR, tH, tI, tJ, tK, tL, tM, tN, tO, tP, aF, kS, tQ, d3, kT int32
	var bl, gf, tR, kU, kV, gg, kW, kX, tS, tT, tU, tV, d4, tW, tX, tY int32
	var gh, kY, kZ, cs, k0, k1, bm, ct, k2, k3, k4, tZ, d5, k5, bn, gi int32
	var t0, k6, gj, k7, k8, t1, t2, t3, t4, t5, t6, d6, cu, k9, la, lb int32
	var cv, lc, ld, cw, le, lf, t7, t8, t9, ua, ub, uc, ud, d7, ue, I int32
	var lg, d8, uf, ug, uh, lh, li, ui, uj, lj, lk, ll, d9, uk, ul, um int32
	var lm, ln, un, uo, lo, up, uq, gk, lp, lq, lr, ls, lt, lu, lv, lw int32
	var lx, ly, lz, lA, aG, lB, ur, ea, lC, bo, gl, us, lD, lE, gm, lF int32
	var lG, ut, uu, uv, uw, eb, ux, uy, uz, uA, uB, gn, lH, lI, uC, uD int32
	var uE, aH, lJ, uF, ec, lK, bp, gp, uG, lL, lM, gq, lN, lO, uH, uI int32
	var uJ, uK, ed, uL, uM, uN, uO, uP, uQ, uR, uS, uT, aI, lP, gr, lQ int32
	var uU, lR, aJ, lS, cx, uV, lT, lU, lV, lW, gs, uW, lX, lY, gt, gu int32
	var lZ, gv, uX, gw, gx, cy, l6, ee, uY, uZ, l7, bq, gy, l8, l9, ef int32
	var u0, u1, u2, ma, G, u3, q, cz, mb, cA, u4, y, eg, gz, X, u5 int32
	var gA, eh, u6, ei, gB, mc, Y, gC, ej, md, me, u7, gD, gE, u8, mf int32
	var mg, mh, mi, u9, gF, gG, va, mj, mk, ml, ek, mm, cB, p, el, J int32
	var mn, em, aK, en, gH, eo, vb, vc, vd, ve, vf, vg, F, Z, cC, vh int32
	var mo, mp, gI, vi, gJ, gK, vj, gL, mq, K, mr, ms, mt, aL, gM, mu int32
	var vk, vl, vm, vn, cD, vo, cE, vp, vq, mv, aa, cF, vr, mw, mx, gN int32
	var vs, gO, gP, vt, gQ, my, L, mz, mA, mB, aM, gR, mC, vu, vv, vw int32
	var vx, cG, vy, ep, vz, vA, mD, eq, mE, mF, ab, mG, br, cH, vB, mH int32
	var cI, er, mI, es, vC, mJ, mK, bs, gS, mL, cJ, vD, bt, ac, mM, vE int32
	var mN, mO, cK, vF, mP, et, mQ, mR, gT, cL, mS, eu, vG, vH, mT, bu int32
	var aN, mU, ev, vI, mV, mW, bv, gU, mX, cM, vJ, bw, ad, mY, vK, mZ int32
	var m0, cN, vL, m1, ew, m2, m3, gV, cO, m4, ex, vM, vN, m5, bx, aO int32
	var gW, gX, ey, vO, vP, vQ, m6, m7, m8, m9, ae, cP, vR, na, nb, gY int32
	var vS, gZ, g0, vT, g1, nc, N, nd, ne, nf, aP, g2, ng, vU, vV, vW int32
	var cQ, vX, ez, vY, vZ, nh, cR, cS, cT, g, r, v0, v1, ni, by, v2 int32
	var v3, v4, v5, v6, v7, v8, eA, cU, v9, g3, wa, bz, wb, wc, nj, bA int32
	var wd, we, bB, wf, wg, wh, wi, wj, wk, eB, wl, aQ, nk, nl, wm, wn int32
	var wo, wp, nm, nn, no, np, nq, wq, cV, g4, f, eC, wr, s, ws, wt int32
	var nr, bC, wu, wv, ww, wx, wy, wz, wA, eD, cW, wB, g5, wC, bD, wD int32
	var wE, ns, bE, wF, wG, bF, wH, wI, wJ, wK, wL, wM, eE, wN, aR, nt int32
	var nu, wO, wP, wQ, wR, nv, nw, nx, ny, nz, wS, cX, g6, eF, O, cY int32
	var wT, nA, nB, g7, wU, g8, g9, wV, ha, nC, P, nD, nE, nF, aS, hb int32
	var nG, wW, wX, wY, wZ, cZ, w0, eG, w1, w2, nH, eH, w3, af, nI, nJ int32
	var nK, c0, w4, nL, nM, nN, t, u, w5, w6, nO, bG, w7, w8, w9, xa int32
	var xb, xc, xd, eI, c1, xe, hc, xf, bH, xg, xh, nP, bI, xi, xj, bJ int32
	var xk, xl, xm, xn, xo, xp, eJ, xq, aT, nQ, nR, xr, xs, xt, xu, nS int32
	var nT, nU, nV, nW, xv, c2, eK, nX, ag, nY, nZ, bK, c3, xw, n0, c4 int32
	var n1, n2, hd, xx, n3, n4, he, hf, n5, hg, xy, hh, hi, c5, n6, eL int32
	var xz, xA, n7, bL, hj, n8, n9, eM, xB, xC, xD, oa, xE, ob, oc, hk int32
	var hl, od, hm, xF, hn, ho, c6, oe, eN, xG, xH, of, bM, hp, xI, og int32
	var oh, hq, hr, oi, hs, xJ, ht, hu, c7, oj, eO, xK, xL, ok, bN, hv int32
	var hw, hx, eP, xM, xN, xO, ol, ah, xP, om, xQ, Q, xR, on, oo, op int32
	var oq, hy, xS, xT, xU, xV, xW, bO, xX, eQ, hz, ai, xY, hA, eR, xZ int32
	var eS, hB, or, aj, hC, eT, os, ot, x0, hD, hE, x1, ou, ov, ow, x2 int32
	var hF, hG, x3, ox, x4, oy, x5, x6, eU, x7, x8, oz, x9, oA, ya, yb int32
	var yc, yd, ye, yf, yg, c8, oB, oC, oD, aU, hH, yh, yi, oE, yj, oF int32
	var oG, yk, oH, oI, hI, bP, hJ, yl, oJ, ym, hK, ak, eV, hL, eW, yn int32
	var yo, yp, yq, yr, ys, aV, hM, aW, yt, oK, oL, yu, yv, yw, yx, yy int32
	var hN, oM, yz, al, am, eX, oN, c9, yA, oO, oP, hO, yB, hP, hQ, yC int32
	var hR, oQ, R, oR, oS, oT, aX, hS, oU, yD, yE, yF, yG, da, yH, eY int32
	var yI, yJ, oV, eZ, v, db, w, yK, yL, oW, bQ, yM, yN, yO, yP, yQ int32
	var yR, yS, e0, dc, yT, hT, yU, bR, yV, yW, oX, bS, yX, yY, bT, yZ int32
	var y0, y1, y2, y3, y4, e1, y5, aY, oY, oZ, y6, y7, y8, y9, o0, o1 int32
	var o2, o3, o4, za, dd, e2, S, z, an, o5, bU, de, zb, o6, df, e3 int32
	var e4, zc, o7, o8, bV, hU, o9, dg, zd, bW, ao, pa, ze, pb, pc, dh int32
	var zf, pd, e5, pe, pf, hV, di, pg, e6, zg, zh, ph, bX, aZ, pi, e7 int32
	var zi, pj, pk, bY, hW, pl, dj, zj, bZ, ap, pm, zk, pn, po, dk, zl int32
	var pp, e8, pq, pr, hX, dl, ps, e9, zm, zn, pt, b0, a0, hY, hZ, fa int32
	var zo, zp, zq, pu, b1, zr, pv, zs, zt, zu, zv, zw, zx, h0, h1, h2 int32
	var zy, T, dm, zz, fb, pw, h3, zA, h4, h5, zB, h6, px, U, py, pz int32
	var pA, a1, o, pB, zC, zD, zE, pC, zF, pD, pE, b2, zG, zH, zI, zJ int32
	var pF, zK, zL, zM, pG, zN, zO, dn, zP, pH, pI, pJ, aq, D, ar, pK int32
	var b3, do, zQ, pL, dp, fc, fd, zR, pM, pN, b4, h7, pO, dq, zS, b5 int32
	var as, pP, zT, pQ, pR, dr, zU, pS, fe, pT, pU, h8, ds, pV, ff, zV int32
	var zW, pW, b6, a2, pX, fg, zX, pY, pZ, b7, h9, p0, dt, zY, b8, at int32
	var p1, zZ, p2, p3, du, z0, p4, fh, p5, p6, ia, dv, p7, fi, z1, z2 int32
	var p8, b9, a3, ib, ic, fj, z3, z4, z5, p9, fk, z6, dw, fl, id, z7 int32
	var z8, fm, fn, au, qa, z9, qb, Aa, qc, a4, Ab, Ac, l, n, i, qd int32
	var A, dx, fo, a5, qe, Ad, fp, qf, ca, ie, Ae, qg, qh, ig, qi, qj int32
	var Af, Ag, Ah, Ai, fq, Aj, Ak int32
	var qk, ih, Al, ql, ii, qm, ij, qn, ik, fr, Am, An, Ao int64
	_, _, _, _, _, _, _, _, _, _, _, _ = rJ, rO, sg, sm, sM, xY, xZ, x2, x9, yx, zu, Ab
	qo = m.G0
	m.G0 = qo - 32
	qp = m.G0
	if qp < 0 {
		goto b6
	}
	il = 192
	if l3&il != il {
		A = l0
		dx = l3
		fo = l5
		goto T
	}
	b = l0
	d = l1
	e = l2
	h = l3
	a6 = l4
	c = l5
b7:
	switch h&15 - 1 {
	case 0:
		goto b8
	case 1:
		goto b9
	default:
	case 3:
		goto ca
	case 4:
		goto cb
	case 5:
		goto cc
	case 6:
		goto cd
	case 7:
		goto ce
	case 8:
		goto cf
	case 9:
		goto cg
	case 10:
		goto ch
	case 11:
		goto ci
	case 12:
		goto cj
	case 13:
		goto ck
	case 14:
		goto cl
	}
	qq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < qq {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 5
b:
	Ak = m.G0
	m.G0 = Ak + 32
	return
b6:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	*(*int32)(unsafe.Add(a, uint32(fo))) = 7
	goto b
d:
	goto b
T:
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if a5 < 40 {
		fq = a5
		goto av
	}
	qe = *(*int32)(unsafe.Add(a, uint32(A)+28))
	if a5 < qe {
		fq = a5
		goto av
	}
	Ad = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 0 < Ad {
		goto d
	}
	fp = qe
cm:
	if fp < 1000 {
		goto cn
	}
	qf = 1
co:
	ca = fp << (uint(qf) % 32)
	if ca <= a5 {
		fp = ca
		goto cm
	}
	if fp <= 0 {
		goto au
	}
	ie = Fn25405(m, ca<<3)
	a = m.M
	Ae = m.ExcPending
	if Ae != 0 {
		goto a
	}
	if ie == 0 {
		goto au
	}
	qg = *(*int32)(unsafe.Add(a, uint32(A)+24))
	qh = *(*int32)(unsafe.Add(a, uint32(A)+28))
	if a5 < qh {
		goto cp
	}
	ig = qh
cq:
	if ig < ca {
		goto cr
	}
	qi = ca
cs:
	qj = qi << 3
	if qj != 0 {
		goto ct
	}
cu:
	Af = int32(*(*uint8)(unsafe.Add(a, uint32(A)+32)))
	if Af != 0 {
		goto cv
	}
aw:
	Ah = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+32)) = uint8(Ah)
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = ca
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = ie
	Ai = *(*int32)(unsafe.Add(a, uint32(A)+16))
	fq = Ai
av:
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = fq + 1
	Aj = *(*int32)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(Aj+fq<<3))) = base.I64_extend_i32_u(dx<<8&65280) | (base.I64_extend_i32_u(dx<<16&-16777216) | base.I64_extend_i32_u(dx&-65536)<<32)
	goto d
cw:
	A = b
	dx = i
	fo = c
	goto T
c:
	qd = 192
	if i&qd == qd {
		d = l
		e = n
		h = i
		goto b7
	}
	goto cw
F:
	u3 = m.G0
	q = u3 - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = -1
	cz = fJ + 4
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = cz
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = cz
	mb = 0
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = mb
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if cA == mb {
		goto ax
	}
	u4 = int32(*(*uint16)(unsafe.Add(a, uint32(cA)+8)))
	if uint32(u4) < 32 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(cA)+148)) = -1
	*(*int32)(unsafe.Add(a, uint32(cA)+144)) = cz
	*(*int32)(unsafe.Add(a, uint32(cA)+140)) = cz
ax:
	y = q + 16
	if G <= 65535 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = -1
	ei = *(*int32)(unsafe.Add(a, uint32(y)+4))
	gB = ei + 2
	mc = int32(uint32(G)>>10) + 55232
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(ei))))
	if uint32(Y) < 48 {
		goto cy
	}
	if uint32(Y) < 64 {
		goto cz
	}
	if base.I32_extend16_s(Y) < 0 {
		goto G
	}
	gC = Y & 63
	if uint32(Y) < 16448 {
		ej = gB
		goto ay
	}
	if 32704 <= uint32(Y) {
		goto cA
	}
	ej = ei + 4
ay:
	if 47 < uint32(gC) {
		gD = ej
		gE = gC
		goto az
	}
	md = ej
	me = gC
cB:
	u7 = Fn26064(m, y, md, me, mc&65535)
	a = m.M
	mh = u7
cC:
	mi = 0
	if mh&1 == mi {
		ek = mi
		goto U
	}
aA:
	u9 = Fn26065(m, y, G&1023|56320)
	a = m.M
	ek = u9
U:
	cB = ek
H:
	p = 1
	el = cB
	J = V
	mn = G
	em = 2
cD:
	if 2 <= el {
		goto cE
	}
	if el == 0 {
		goto aB
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if aa == 0 {
		goto aC
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aa)+132))
	vr = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	mw = int32(*(*int16)(unsafe.Add(a, uint32(aa)+8)))
	if mw < 0 {
		goto cF
	}
	mx = mw >> 5
cG:
	if mx <= cF {
		goto aC
	}
	gN = aa + 4
	vs = *(*int32)(unsafe.Add(a, uint32(gN)+8))
	gO = int32(*(*int16)(unsafe.Add(a, uint32(gN)+4)))
	if gO < 0 {
		goto cH
	}
	gP = gO >> 5
cI:
	if uint32(gP) <= uint32(cF) {
		aM = 65535
		goto h
	}
	vt = *(*int32)(unsafe.Add(a, uint32(gN)+16))
	if gO&2 != 0 {
		goto cJ
	}
	gQ = vt
cK:
	my = gQ + cF<<1
	L = int32(*(*uint16)(unsafe.Add(a, uint32(my))))
	if L&63488 != 55296 {
		aM = L
		goto h
	}
	if L&1024 == 0 {
		goto cL
	}
	if cF <= 0 {
		aM = L
		goto h
	}
	mB = int32(*(*uint16)(unsafe.Add(a, uint32(my-2))))
	if mB&64512 != 55296 {
		aM = L
		goto h
	}
	aM = L + mB<<10 - 56613888
h:
	gR = aM
cM:
	if uint32(gR) < 65536 {
		goto cN
	}
	mC = 2
cO:
	vu = *(*int32)(unsafe.Add(a, uint32(aa)+132))
	*(*int32)(unsafe.Add(a, uint32(aa)+132)) = mC + vu
	eq = gR
aD:
	if 0 <= eq {
		mI = eq
		goto aE
	}
aB:
	if h&1024 == 0 {
		D = p
		goto i
	}
	mE = em - 1
	if mE <= p {
		goto cP
	}
	mF = 0
cQ:
	if mF != 0 {
		D = p
		goto i
	}
	if p < 2 {
		cS = p
		cT = mE
		g = mn
		goto cR
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if ab == 0 {
		ey = p
		goto aF
	}
	mG = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+8)))
	if uint32(mG) < 32 {
		ey = p
		goto aF
	}
	br = ab + 4
	cH = *(*int32)(unsafe.Add(a, uint32(ab)+132))
	vB = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	mH = base.I32_extend16_s(mG)
	if mH < 0 {
		goto cS
	}
	cI = mH >> 5
cT:
	er = cH - cI
	if er <= 0 {
		goto cU
	}
	if uint32(er) < uint32(p) {
		goto cV
	}
	gW = p
	gX = cH - p
aG:
	*(*int32)(unsafe.Add(a, uint32(ab)+132)) = gX
	ey = gW
aF:
	vO = *(*int32)(unsafe.Add(a, uint32(b)))
	vP = *(*int32)(unsafe.Add(a, uint32(vO)+52))
	m.T0[vP].(func(*base.Module, int32, int32, int32))(m, b, ey, c)
	a = m.M
	vQ = m.ExcPending
	if vQ != 0 {
		goto a
	}
	m6 = 0
	m7 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if m6 <= m7 {
		goto cW
	}
	m9 = m6
cX:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if ae == 0 {
		goto aH
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ae)+132))
	vR = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	na = int32(*(*int16)(unsafe.Add(a, uint32(ae)+8)))
	if na < 0 {
		goto cY
	}
	nb = na >> 5
cZ:
	if nb <= cP {
		goto aH
	}
	gY = ae + 4
	vS = *(*int32)(unsafe.Add(a, uint32(gY)+8))
	gZ = int32(*(*int16)(unsafe.Add(a, uint32(gY)+4)))
	if gZ < 0 {
		goto c0
	}
	g0 = gZ >> 5
c1:
	if uint32(g0) <= uint32(cP) {
		aP = 65535
		goto j
	}
	vT = *(*int32)(unsafe.Add(a, uint32(gY)+16))
	if gZ&2 != 0 {
		goto c2
	}
	g1 = vT
c3:
	nc = g1 + cP<<1
	N = int32(*(*uint16)(unsafe.Add(a, uint32(nc))))
	if N&63488 != 55296 {
		aP = N
		goto j
	}
	if N&1024 == 0 {
		goto c4
	}
	if cP <= 0 {
		aP = N
		goto j
	}
	nf = int32(*(*uint16)(unsafe.Add(a, uint32(nc-2))))
	if nf&64512 != 55296 {
		aP = N
		goto j
	}
	aP = N + nf<<10 - 56613888
j:
	g2 = aP
c5:
	if uint32(g2) < 65536 {
		goto c6
	}
	ng = 2
c7:
	vU = *(*int32)(unsafe.Add(a, uint32(ae)+132))
	*(*int32)(unsafe.Add(a, uint32(ae)+132)) = ng + vU
	cR = g2
I:
	cS = 1
	cT = em - p
	g = cR
cR:
	r = *(*int32)(unsafe.Add(a, uint32(d)+24))
	v0 = int32(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	if g < v0 {
		D = cS
		goto i
	}
	if uint32(g) <= 65535 {
		goto c8
	}
c9:
	if g&-1024 != 55296 {
		goto da
	}
	g3 = 1
	wa = int32(*(*uint16)(unsafe.Add(a, uint32(r)+22)))
	if uint32(g3) < uint32(wa) {
		aQ = g3
		goto J
	}
	bz = g3
db:
	wb = int32(*(*uint16)(unsafe.Add(a, uint32(r)+30)))
	if uint32(wb) <= uint32(bz) {
		cV = 0
		goto x
	}
	wc = int32(*(*uint16)(unsafe.Add(a, uint32(r)+26)))
	if uint32(wc) <= uint32(bz) {
		aQ = bz
		goto J
	}
	nj = bz & 6
	if 3 <= uint32(nj) {
		goto dc
	}
	g4 = int32(uint32(nj) >> 1)
aI:
	if uint32(g4) < 256 {
		D = cS
		goto i
	}
	f = q + 16
	eC = 0
	wr = *(*int32)(unsafe.Add(a, uint32(c)))
	if wr <= eC {
		goto dd
	}
	pI = 0
de:
	aq = pI
f:
	a4 = aq
y:
	Ab = Fn23371(m, q+16)
	a = m.M
	Ac = m.ExcPending
	if Ac != 0 {
		goto a
	}
	m.G0 = q + 32
	if a4 == 1 {
		goto d
	}
	l = d
	n = e
	i = a4
	goto c
aJ:
	if h&512 == 0 {
		G = aI
		goto F
	}
	if uint32(aI) < 768 {
		goto aK
	}
	lP = 65535
	if uint32(lP) < uint32(aI) {
		goto df
	}
	gr = aI
dg:
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(gr)>>5))+uint32(_consts[13]))))
	if lQ == 0 {
		goto aK
	}
	uU = *(*int32)(unsafe.Add(a, uint32(lQ<<2)+uint32(_consts[14])))
	if int32(uint32(uU)>>(uint(gr)%32))&1 != 0 {
		G = aI
		goto F
	}
aK:
	lR = 1
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if aJ == 0 {
		ef = lR
		goto aL
	}
	lS = int32(*(*uint16)(unsafe.Add(a, uint32(aJ)+8)))
	if uint32(lS) < 32 {
		ef = lR
		goto aL
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aJ)+132))
	uV = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	lT = base.I32_extend16_s(lS)
	if lT < 0 {
		goto dh
	}
	lU = lT >> 5
di:
	if lU < cx {
		goto dj
	}
	lW = 0
	gs = aJ + 4
	uW = *(*int32)(unsafe.Add(a, uint32(gs)+8))
	lX = int32(*(*uint16)(unsafe.Add(a, uint32(gs)+4)))
	lY = base.I32_extend16_s(lX)
	if lY < lW {
		goto dk
	}
	gt = lY >> 5
dl:
	if cx < gt {
		goto dm
	}
	gu = gt
dn:
	lZ = 0
	if lZ <= cx {
		goto do
	}
	gv = lZ
dp:
	uX = *(*int32)(unsafe.Add(a, uint32(gs)+16))
	if lX&2 != 0 {
		goto dq
	}
	gw = uX
dr:
	if gv <= 0 {
		gy = gv
		goto aM
	}
	gx = 1
	cy = gu
ds:
	l6 = 1
	ee = cy - l6
	uY = int32(*(*uint16)(unsafe.Add(a, uint32(gw+ee<<(uint(l6)%32)))))
	if uY&64512 != 56320 {
		goto dt
	}
	if uint32(cy) < 2 {
		bq = ee
		goto aN
	}
	uZ = int32(*(*uint16)(unsafe.Add(a, uint32(gw+cy<<1-4))))
	if uZ&64512 == 55296 {
		goto du
	}
	l7 = ee
dv:
	bq = l7
aN:
	if gx < 2 {
		gy = bq
		goto aM
	}
	if 0 < bq {
		gx = gx - 1
		cy = bq
		goto ds
	}
	gy = bq
aM:
	l8 = lW
	l9 = gy
dw:
	*(*int32)(unsafe.Add(a, uint32(aJ)+132)) = l9
	ef = l8
aL:
	u0 = *(*int32)(unsafe.Add(a, uint32(b)))
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)+52))
	m.T0[u1].(func(*base.Module, int32, int32, int32))(m, b, ef, c)
	a = m.M
	u2 = m.ExcPending
	if u2 != 0 {
		goto a
	}
	ma = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if ma < 0 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = ef + ma
	l = d
	n = e
	i = V
	goto c
aO:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	goto b
aP:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	goto b
aQ:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	goto b
aR:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	goto b
aS:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	goto b
aT:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	goto b
aU:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	goto b
aV:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	goto b
aW:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	goto b
dy:
	uM = *(*int32)(unsafe.Add(a, uint32(b)))
	uN = *(*int32)(unsafe.Add(a, uint32(uM)+52))
	m.T0[uN].(func(*base.Module, int32, int32, int32))(m, b, 1, c)
	a = m.M
	uO = m.ExcPending
	if uO != 0 {
		goto a
	}
	uP = Fn24179(m, b, d, h, c)
	a = m.M
	uQ = m.ExcPending
	if uQ != 0 {
		goto a
	}
	uR = *(*int32)(unsafe.Add(a, uint32(b)))
	uS = *(*int32)(unsafe.Add(a, uint32(uR)+48))
	m.T0[uS].(func(*base.Module, int32, int32, int32))(m, b, 1, c)
	a = m.M
	uT = m.ExcPending
	if uT != 0 {
		goto a
	}
	l = d
	n = e
	i = uP
	goto c
cl:
	if e&-2048 == 55296 {
		goto dz
	}
dA:
	gn = e + 1
	lH = 18
	lI = base.I32_div_s(gn, lH)
	uC = base.I32_rem_s(lI, int32(254))
	uD = base.I32_div_s(gn, int32(4572))
	uE = base.I32_rem_s(uD, int32(251))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aH < 40 {
		ed = aH
		goto aX
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aH < lJ {
		ed = aH
		goto aX
	}
	uF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < uF {
		goto d
	}
	ec = lJ
dB:
	if ec < 1000 {
		goto dC
	}
	lK = 1
dD:
	bp = ec << (uint(lK) % 32)
	if bp <= aH {
		ec = bp
		goto dB
	}
	if ec <= 0 {
		goto aO
	}
	gp = Fn25405(m, bp<<3)
	a = m.M
	uG = m.ExcPending
	if uG != 0 {
		goto a
	}
	if gp == 0 {
		goto aO
	}
	lL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	lM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aH < lM {
		goto dE
	}
	gq = lM
dF:
	if gq < bp {
		goto dG
	}
	lN = bp
dH:
	lO = lN << 3
	if lO != 0 {
		goto dI
	}
dJ:
	uH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if uH != 0 {
		goto dK
	}
dL:
	uJ = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(uJ)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gp
	uK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ed = uK
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ed + 1
	uL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(uL+ed<<3))) = base.I64_extend_i32_u((gn-lI*lH)*14+2|(uC<<8+512)|(uE<<16+262144)|-33554432)<<32 | 83887360
	goto b
ck:
	uq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fr = *(*int64)(unsafe.Add(a, uint32(uq+int32(uint32(h)>>10)&4194296)))
	gk = base.I32_wrap_i64(fr)
	lp = 255
	lq = (e-gk>>8)*(gk&127) + base.I32_wrap_i64(int64(uint64(fr)>>40))&lp - 2
	lr = base.I32_div_s(lq, int32(254))
	ls = lr + base.I32_wrap_i64(int64(uint64(fr)>>48))&lp
	if gk&128 != 0 {
		goto dM
	}
	lw = ls - 2
	lx = 254
	ly = base.I32_div_s(lw, lx)
	lz = ly
	lA = (lw-ly*lx)<<16 + 131072
dN:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aG < 40 {
		eb = aG
		goto aY
	}
	lB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aG < lB {
		eb = aG
		goto aY
	}
	ur = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < ur {
		goto d
	}
	ea = lB
dO:
	if ea < 1000 {
		goto dP
	}
	lC = 1
dQ:
	bo = ea << (uint(lC) % 32)
	if bo <= aG {
		ea = bo
		goto dO
	}
	if ea <= 0 {
		goto aP
	}
	gl = Fn25405(m, bo<<3)
	a = m.M
	us = m.ExcPending
	if us != 0 {
		goto a
	}
	if gl == 0 {
		goto aP
	}
	lD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	lE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aG < lE {
		goto dR
	}
	gm = lE
dS:
	if gm < bo {
		goto dT
	}
	lF = bo
dU:
	lG = lF << 3
	if lG != 0 {
		goto dV
	}
dW:
	ut = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if ut != 0 {
		goto dX
	}
dY:
	uv = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(uv)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gl
	uw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eb = uw
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eb + 1
	ux = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(ux+eb<<3))) = base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(fr)>>32))&-16777216+lz<<24|(lA|((lq-lr*254)<<8+512)))<<32 | 83887360
	goto b
cj:
	uc = *(*int32)(unsafe.Add(a, uint32(b)))
	ud = *(*int32)(unsafe.Add(a, uint32(uc)+36))
	d7 = m.T0[ud].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	ue = m.ExcPending
	if ue != 0 {
		goto a
	}
	if d7&64512 != 56320 {
		goto dZ
	}
	I = e<<10 + d7 - 56613888
	lg = h & 768
	if lg == 0 {
		goto d0
	}
	if lg != 256 {
		goto d1
	}
d2:
	ll = *(*int32)(unsafe.Add(a, uint32(d)+16))
	d9 = *(*int32)(unsafe.Add(a, uint32(ll)))
	uk = *(*int32)(unsafe.Add(a, uint32(d9)+8))
	ul = *(*int32)(unsafe.Add(a, uint32(d9)+32))
	if ul <= I {
		goto d3
	}
	lm = *(*int32)(unsafe.Add(a, uint32(d9)))
	ln = 1
	un = int32(*(*uint16)(unsafe.Add(a, uint32(lm+I>>11<<(uint(ln)%32))+uint32(_consts[15]))))
	uo = int32(*(*uint16)(unsafe.Add(a, uint32(lm+int32(uint32(I)>>4)&126+un<<(uint(ln)%32)))))
	lo = d7&31 + uo<<2
d4:
	up = *(*int32)(unsafe.Add(a, uint32(uk+lo<<2)))
	l = ll
	n = I
	i = up
	goto c
ci:
	gh = e - 44032
	kY = 28
	kZ = base.I32_div_s(gh, kY)
	cs = gh - kZ*kY
	k0 = base.I32_div_s(gh, int32(588))
	k1 = base.I32_rem_s(kZ, int32(21))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if h&256 != 0 {
		goto d5
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(bm+k0<<2)))
	Fn24175(m, b, d, -1, t7, a6, c)
	a = m.M
	t8 = m.ExcPending
	if t8 != 0 {
		goto a
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(bm+k1<<2+76)))
	Fn24175(m, b, d, -1, t9, a6, c)
	a = m.M
	ua = m.ExcPending
	if ua != 0 {
		goto a
	}
	if cs == 0 {
		goto d
	}
	ub = *(*int32)(unsafe.Add(a, uint32(bm+cs<<2+156)))
	l = d
	n = -1
	i = ub
	goto c
ch:
	if a6 == 0 {
		goto aZ
	}
	tM = *(*int32)(unsafe.Add(a, uint32(b)))
	tN = *(*int32)(unsafe.Add(a, uint32(tM)+40))
	tO = m.T0[tN].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	tP = m.ExcPending
	if tP != 0 {
		goto a
	}
	if tO == 0 {
		goto aZ
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aF < 40 {
		d4 = aF
		goto a0
	}
	kS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aF < kS {
		d4 = aF
		goto a0
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < tQ {
		goto d
	}
	d3 = kS
d6:
	if d3 < 1000 {
		goto d7
	}
	kT = 1
d8:
	bl = d3 << (uint(kT) % 32)
	if bl <= aF {
		d3 = bl
		goto d6
	}
	if d3 <= 0 {
		goto aR
	}
	gf = Fn25405(m, bl<<3)
	a = m.M
	tR = m.ExcPending
	if tR != 0 {
		goto a
	}
	if gf == 0 {
		goto aR
	}
	kU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	kV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aF < kV {
		goto d9
	}
	gg = kV
ea:
	if gg < bl {
		goto eb
	}
	kW = bl
ec:
	kX = kW << 3
	if kX != 0 {
		goto ed
	}
ee:
	tS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if tS != 0 {
		goto ef
	}
eg:
	tU = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(tU)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gf
	tV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d4 = tV
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d4 + 1
	tW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(tW+d4<<3))) = 4311744768
	goto b
cg:
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+372)))
	if rI != 0 {
		goto eh
	}
	tK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	tL = *(*int32)(unsafe.Add(a, uint32(tK+int32(uint32(h)>>11)&2097148)))
	l = d
	n = e
	i = tL
	goto c
cf:
	ro = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fJ = ro + int32(uint32(h)>>12)&1048574
	rp = int32(*(*uint16)(unsafe.Add(a, uint32(fJ))))
	rq = int32(*(*uint16)(unsafe.Add(a, uint32(fJ)+2)))
	V = rp<<16 | rq
	if a6 == 0 {
		goto ei
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if W == 0 {
		goto ej
	}
	cg = *(*int32)(unsafe.Add(a, uint32(W)+132))
	ry = *(*int32)(unsafe.Add(a, uint32(W)+12))
	jg = int32(*(*int16)(unsafe.Add(a, uint32(W)+8)))
	if jg < 0 {
		goto ek
	}
	jh = jg >> 5
el:
	if cg < jh {
		goto em
	}
	rz = *(*int32)(unsafe.Add(a, uint32(b)+368))
	ji = rz
en:
	if ji == 0 {
		goto eo
	}
	rA = *(*int32)(unsafe.Add(a, uint32(b)))
	rB = *(*int32)(unsafe.Add(a, uint32(rA)+24))
	ch = m.T0[rB].(func(*base.Module, int32, int32) int32)(m, b, c)
	a = m.M
	rC = m.ExcPending
	if rC != 0 {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if dI == 0 {
		goto V
	}
	if ch < 0 {
		goto V
	}
	rD = int32(*(*uint16)(unsafe.Add(a, uint32(dI)+8)))
	if uint32(rD) < 32 {
		goto V
	}
	rE = *(*int32)(unsafe.Add(a, uint32(dI)+132))
	*(*int32)(unsafe.Add(a, uint32(dI)+132)) = rE + 1
V:
	if ch < 0 {
		dJ = ch
		goto W
	}
	jj = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if jj <= 0 {
		dJ = ch
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = jj - 1
	aI = ch
	goto aJ
ce:
	if a6 != 0 {
		goto dy
	}
	rm = Fn24179(m, b, d, h, c)
	a = m.M
	rn = m.ExcPending
	if rn != 0 {
		goto a
	}
	l = d
	n = e
	i = rm
	goto c
cd:
	q7 = *(*int32)(unsafe.Add(a, uint32(b)))
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+60))
	i9 = m.T0[q8].(func(*base.Module, int32, int32, int32) int32)(m, b, h, c)
	a = m.M
	q9 = m.ExcPending
	if q9 != 0 {
		goto a
	}
	ra = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < ra {
		goto d
	}
	if i9 != 192 {
		l = d
		n = e
		i = i9
		goto c
	}
	rb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ja = *(*int32)(unsafe.Add(a, uint32(rb)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(ja)))
	rc = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if uint32(e) <= 55295 {
		goto ep
	}
	if uint32(e) <= 65535 {
		goto eq
	}
	if 1114111 < uint32(e) {
		cf = 128
		goto K
	}
	rh = *(*int32)(unsafe.Add(a, uint32(bc)+32))
	if rh <= e {
		goto er
	}
	jc = *(*int32)(unsafe.Add(a, uint32(bc)))
	rj = int32(*(*uint16)(unsafe.Add(a, uint32(jc+int32(uint32(e)>>10)&4194302)+uint32(_consts[15]))))
	rk = int32(*(*uint16)(unsafe.Add(a, uint32(jc+int32(uint32(e)>>4)&126+rj<<1))))
	cf = e&31 + rk<<2
K:
	rl = *(*int32)(unsafe.Add(a, uint32(rc+cf<<2)))
	l = ja
	n = e
	i = rl
	goto c
cc:
	qX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+16))
	iW = int32(uint32(h)>>8) & 31
	iX = ce + iW
	iY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if iX <= iY {
		goto es
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < qZ {
		goto d
	}
	dG = iY
et:
	if dG < 1000 {
		goto eu
	}
	iZ = 1
ev:
	bb = dG << (uint(iZ) % 32)
	if bb < iX {
		dG = bb
		goto et
	}
	if dG <= 0 {
		goto aS
	}
	dH = Fn25405(m, bb<<3)
	a = m.M
	q0 = m.ExcPending
	if q0 != 0 {
		goto a
	}
	if dH == 0 {
		goto aS
	}
	if ce <= 0 {
		goto a1
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ce < i0 {
		goto ew
	}
	fE = i0
ex:
	if fE < bb {
		goto ey
	}
	i1 = bb
ez:
	i2 = i1 << 3
	if i2 == 0 {
		goto a1
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, dH, q1, i2)
a1:
	q2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if q2 != 0 {
		goto eA
	}
eB:
	q5 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(q5)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dH
	q6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fF = q6
	i3 = dH
eC:
	fG = i3 + fF<<3
	i4 = fF
	fH = qX + int32(uint32(h)>>10)&4194296
	i5 = iW + 1
eD:
	Al = *(*int64)(unsafe.Add(a, uint32(fH)))
	*(*int64)(unsafe.Add(a, uint32(fG))) = Al
	i6 = 8
	fI = 1
	i7 = i4 + fI
	i8 = i5 - fI
	if uint32(fI) < uint32(i8) {
		fG = fG + i6
		i4 = i7
		fH = fH + i6
		i5 = i8
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i7
	goto b
cb:
	qN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	iK = int32(uint32(h)>>8) & 31
	iL = cc + iK
	iM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if iL <= iM {
		goto eE
	}
	qP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < qP {
		goto d
	}
	dE = iM
eF:
	if dE < 1000 {
		goto eG
	}
	iN = 1
eH:
	ba = dE << (uint(iN) % 32)
	if ba < iL {
		dE = ba
		goto eF
	}
	if dE <= 0 {
		goto aT
	}
	dF = Fn25405(m, ba<<3)
	a = m.M
	qQ = m.ExcPending
	if qQ != 0 {
		goto a
	}
	if dF == 0 {
		goto aT
	}
	if cc <= 0 {
		goto a2
	}
	iO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cc < iO {
		goto eI
	}
	fy = iO
eJ:
	if fy < ba {
		goto eK
	}
	iP = ba
eL:
	iQ = iP << 3
	if iQ == 0 {
		goto a2
	}
	qR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, dF, qR, iQ)
a2:
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if qS != 0 {
		goto eM
	}
eN:
	qV = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(qV)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dF
	qW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	iR = dF
	fz = qW
eO:
	iS = 1
	fA = fz + iS
	fB = qN + int32(uint32(h)>>11)&2097148
	iT = iK + iS
	fC = iR + fz<<3
eP:
	cd = *(*int32)(unsafe.Add(a, uint32(fB)))
	iU = cd & 255
	if uint32(iU) <= 191 {
		goto eQ
	}
	qk = base.I64_extend_i32_u(cd & -256)
	if cd&15 != 1 {
		ih = qk
		goto a3
	}
	ih = qk<<32 | 83887360
a3:
	*(*int64)(unsafe.Add(a, uint32(fC))) = ih
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fA
	fD = 1
	iV = iT - fD
	if fD < iV {
		fA = fA + fD
		fB = fB + 4
		iT = iV
		fC = fC + 8
		goto eP
	}
	goto d
ca:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fw = cb + 2
	iy = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if fw <= iy {
		goto eR
	}
	qG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < qG {
		goto d
	}
	dC = iy
eS:
	if dC < 1000 {
		goto eT
	}
	iz = 1
eU:
	a9 = dC << (uint(iz) % 32)
	if a9 < fw {
		dC = a9
		goto eS
	}
	if dC <= 0 {
		goto aU
	}
	dD = Fn25405(m, a9<<3)
	a = m.M
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	if dD == 0 {
		goto aU
	}
	if cb <= 0 {
		goto a4
	}
	iA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cb < iA {
		goto eV
	}
	fx = iA
eW:
	if fx < a9 {
		goto eX
	}
	iB = a9
eY:
	iC = iB << 3
	if iC == 0 {
		goto a4
	}
	qI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, dD, qI, iC)
a4:
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if qJ != 0 {
		goto eZ
	}
e0:
	qM = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(qM)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dD
	iD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	iE = dD
	iF = iD + 2
	iG = iD
e1:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = iF
	iH = iE + iG<<3
	iI = 8
	iJ = -16777216
	*(*int64)(unsafe.Add(a, uint32(iH+iI))) = base.I64_extend_i32_u(h<<16&iJ | 1280)
	*(*int64)(unsafe.Add(a, uint32(iH))) = base.I64_extend_i32_u(int32(uint32(h)>>(uint(iI)%32))&65280) | base.I64_extend_i32_u(h&iJ)<<32 | 83886080
	goto b
b9:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aw < 40 {
		dB = aw
		goto a5
	}
	is = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aw < is {
		dB = aw
		goto a5
	}
	qy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < qy {
		goto d
	}
	dA = is
e2:
	if dA < 1000 {
		goto e3
	}
	it = 1
e4:
	a8 = dA << (uint(it) % 32)
	if a8 <= aw {
		dA = a8
		goto e2
	}
	if dA <= 0 {
		goto aV
	}
	fu = Fn25405(m, a8<<3)
	a = m.M
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	if fu == 0 {
		goto aV
	}
	iu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	iv = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aw < iv {
		goto e5
	}
	fv = iv
e6:
	if fv < a8 {
		goto e7
	}
	iw = a8
e8:
	ix = iw << 3
	if ix != 0 {
		goto e9
	}
fa:
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if qA != 0 {
		goto fb
	}
fc:
	qC = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(qC)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fu
	qD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dB = qD
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dB + 1
	qE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(qE+dB<<3))) = base.I64_extend_i32_u(h & -256)
	goto b
b8:
	av = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if av < 40 {
		dz = av
		goto a6
	}
	im = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if av < im {
		dz = av
		goto a6
	}
	qr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < qr {
		goto d
	}
	dy = im
fd:
	if dy < 1000 {
		goto fe
	}
	in = 1
ff:
	a7 = dy << (uint(in) % 32)
	if a7 <= av {
		dy = a7
		goto fd
	}
	if dy <= 0 {
		goto aW
	}
	fs = Fn25405(m, a7<<3)
	a = m.M
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	if fs == 0 {
		goto aW
	}
	io = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ip = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if av < ip {
		goto fg
	}
	ft = ip
fh:
	if ft < a7 {
		goto fi
	}
	iq = a7
fj:
	ir = iq << 3
	if ir != 0 {
		goto fk
	}
fl:
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if qt != 0 {
		goto fm
	}
fn:
	qv = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(qv)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fs
	qw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dz = qw
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dz + 1
	qx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(qx+dz<<3))) = base.I64_extend_i32_u(h&-256)<<32 | 83887360
	goto b
fe:
	in = 2
	goto ff
a:
	return
fg:
	ft = av
	goto fh
fi:
	iq = ft
	goto fj
fk:
	base.MemoryCopy(m, fs, io, ir)
	goto fl
fm:
	Fn25407(m, io)
	a = m.M
	qu = m.ExcPending
	if qu != 0 {
		goto a
	}
	goto fn
e3:
	it = 2
	goto e4
e5:
	fv = aw
	goto e6
e7:
	iw = fv
	goto e8
e9:
	base.MemoryCopy(m, fu, iu, ix)
	goto fa
fb:
	Fn25407(m, iu)
	a = m.M
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	goto fc
eR:
	qF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	iE = qF
	iF = fw
	iG = cb
	goto e1
eT:
	iz = 2
	goto eU
eV:
	fx = cb
	goto eW
eX:
	iB = fx
	goto eY
eZ:
	qK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn25407(m, qK)
	a = m.M
	qL = m.ExcPending
	if qL != 0 {
		goto a
	}
	goto e0
eE:
	qO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	iR = qO
	fz = cc
	goto eO
eG:
	iN = 2
	goto eH
eI:
	fy = cc
	goto eJ
eK:
	iP = fy
	goto eL
eM:
	qT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn25407(m, qT)
	a = m.M
	qU = m.ExcPending
	if qU != 0 {
		goto a
	}
	goto eN
eQ:
	ih = base.I64_extend_i32_u(iU<<8) | (base.I64_extend_i32_u(cd<<16&-16777216) | base.I64_extend_i32_u(cd&-65536)<<32)
	goto a3
es:
	qY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fF = ce
	i3 = qY
	goto eC
eu:
	iZ = 2
	goto ev
ew:
	fE = ce
	goto ex
ey:
	i1 = fE
	goto ez
eA:
	q3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn25407(m, q3)
	a = m.M
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	goto eB
ep:
	rd = *(*int32)(unsafe.Add(a, uint32(bc)))
	re = int32(*(*uint16)(unsafe.Add(a, uint32(rd+int32(uint32(e)>>4)&268435454))))
	cf = e&31 + re<<2
	goto K
eq:
	rf = *(*int32)(unsafe.Add(a, uint32(bc)))
	if uint32(e) < 56320 {
		goto fo
	}
	jb = 0
fp:
	rg = int32(*(*uint16)(unsafe.Add(a, uint32(rf+jb+int32(uint32(e)>>4)&268435454))))
	cf = e&31 + rg<<2
	goto K
fo:
	jb = 640
	goto fp
er:
	ri = *(*int32)(unsafe.Add(a, uint32(bc)+36))
	cf = ri
	goto K
ei:
	l = d
	n = e
	i = V
	goto c
W:
	if 0 <= dJ {
		aI = dJ
		goto aJ
	}
	l = d
	n = e
	i = V
	goto c
em:
	fL = W + 4
	rF = *(*int32)(unsafe.Add(a, uint32(fL)+8))
	fM = int32(*(*int16)(unsafe.Add(a, uint32(fL)+4)))
	if fM < 0 {
		goto fq
	}
	fN = fM >> 5
fr:
	if uint32(fN) <= uint32(cg) {
		ay = 65535
		goto k
	}
	rG = *(*int32)(unsafe.Add(a, uint32(fL)+16))
	if fM&2 != 0 {
		goto fs
	}
	fO = rG
ft:
	jk = fO + cg<<1
	H = int32(*(*uint16)(unsafe.Add(a, uint32(jk))))
	if H&63488 != 55296 {
		ay = H
		goto k
	}
	if H&1024 == 0 {
		goto fu
	}
	if cg <= 0 {
		ay = H
		goto k
	}
	jn = int32(*(*uint16)(unsafe.Add(a, uint32(jk-2))))
	if jn&64512 != 55296 {
		ay = H
		goto k
	}
	ay = H + jn<<10 - 56613888
k:
	fP = ay
fv:
	if uint32(fP) < 65536 {
		goto fw
	}
	jo = 2
fx:
	rH = *(*int32)(unsafe.Add(a, uint32(W)+132))
	*(*int32)(unsafe.Add(a, uint32(W)+132)) = jo + rH
	dJ = fP
	goto W
ej:
	jd = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if 0 <= jd {
		ji = jd
		goto en
	}
	rr = *(*int32)(unsafe.Add(a, uint32(b)))
	rs = *(*int32)(unsafe.Add(a, uint32(rr)+24))
	ax = m.T0[rs].(func(*base.Module, int32, int32) int32)(m, b, c)
	a = m.M
	rt = m.ExcPending
	if rt != 0 {
		goto a
	}
	if ax < 0 {
		goto fy
	}
	if h&512 == 0 {
		G = ax
		goto F
	}
	if uint32(ax) < 768 {
		goto a7
	}
	je = 65535
	if uint32(je) < uint32(ax) {
		goto fz
	}
	fK = ax
fA:
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(fK)>>5))+uint32(_consts[13]))))
	if jf == 0 {
		goto a7
	}
	ru = *(*int32)(unsafe.Add(a, uint32(jf<<2)+uint32(_consts[14])))
	if int32(uint32(ru)>>(uint(fK)%32))&1 != 0 {
		G = ax
		goto F
	}
a7:
	rv = *(*int32)(unsafe.Add(a, uint32(b)))
	rw = *(*int32)(unsafe.Add(a, uint32(rv)+52))
	m.T0[rw].(func(*base.Module, int32, int32, int32))(m, b, 1, c)
	a = m.M
	rx = m.ExcPending
	if rx != 0 {
		goto a
	}
	l = d
	n = e
	i = V
	goto c
fy:
	l = d
	n = e
	i = V
	goto c
fz:
	fK = (int32(uint32(ax)>>10) + 55232) & je
	goto fA
ek:
	jh = ry
	goto el
eo:
	l = d
	n = e
	i = V
	goto c
fq:
	fN = rF
	goto fr
fs:
	fO = W + 10
	goto ft
fu:
	jl = cg + 1
	if jl == fN {
		ay = H
		goto k
	}
	jm = int32(*(*uint16)(unsafe.Add(a, uint32(fO+jl<<1))))
	if jm&64512 != 56320 {
		ay = H
		goto k
	}
	fP = H<<10 + jm - 56613888
	goto fv
fw:
	jo = 1
	goto fx
eh:
	ci = m.G0
	x = ci + -64
	m.G0 = x
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(x)+60)) = fQ
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(fQ)
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ci + -47
	if a6 == fQ {
		goto fB
	}
	sg = Fn25400(m, ci+-56, int32(uint32(h)>>8)&15, c)
	a = m.M
	sh = m.ExcPending
	if sh != 0 {
		goto a
	}
	si = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if si == 0 {
		goto z
	}
fC:
	sj = *(*int32)(unsafe.Add(a, uint32(b)))
	sk = *(*int32)(unsafe.Add(a, uint32(sj)+24))
	k = m.T0[sk].(func(*base.Module, int32, int32) int32)(m, b, c)
	a = m.M
	sl = m.ExcPending
	if sl != 0 {
		goto a
	}
	if k < 0 {
		goto z
	}
	dO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	be = *(*int32)(unsafe.Add(a, uint32(dO)))
	fV = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if 55296 <= uint32(k) {
		goto fD
	}
	jI = int32(uint32(k)>>5) << 1
	su = *(*int32)(unsafe.Add(a, uint32(be)))
	sv = int32(*(*uint16)(unsafe.Add(a, uint32(jI+su))))
	jJ = k & 31
	jK = *(*int32)(unsafe.Add(a, uint32(fV+sv<<4+jJ<<2)))
	if jK != 192 {
		co = jK
		goto X
	}
	sw = *(*int32)(unsafe.Add(a, uint32(dO)+16))
	jL = *(*int32)(unsafe.Add(a, uint32(sw)))
	sx = *(*int32)(unsafe.Add(a, uint32(jL)))
	sy = int32(*(*uint16)(unsafe.Add(a, uint32(sx+jI))))
	sz = *(*int32)(unsafe.Add(a, uint32(jL)+8))
	cm = sz
	cn = sy<<2 + jJ
L:
	sI = *(*int32)(unsafe.Add(a, uint32(cm+cn<<2)))
	co = sI
X:
	if co&207 != 202 {
		goto fE
	}
	jR = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if 0 < jR {
		goto fF
	}
fG:
	sM = Fn25400(m, ci+-56, int32(uint32(co)>>8)&15, c)
	a = m.M
	sN = m.ExcPending
	if sN != 0 {
		goto a
	}
	sO = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if sO != 0 {
		goto fC
	}
z:
	sP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < sP {
		goto a8
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(x)+60))
	dQ = 0
	fZ = sQ
fH:
	jS = *(*int32)(unsafe.Add(a, uint32(x)+8))
	f0 = fZ - 1
	if f0 <= dQ {
		cp = dQ
		goto a9
	}
	dR = dQ
fI:
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(jS+dR))))
	if sR != 0 {
		cp = dR
		goto a9
	}
	jT = dR + 1
	if f0 != jT {
		dR = jT
		goto fI
	}
	cp = f0
a9:
	B = jS + cp
	sS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	az = *(*int32)(unsafe.Add(a, uint32(sS)+28))
	jU = 254
	jV = fZ - cp
	if jU <= jV {
		goto fJ
	}
	E = jV
fK:
	if 7 < E {
		goto ba
	}
	jW = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	if E <= 1 {
		C = jW
		goto l
	}
	sT = int32(*(*int8)(unsafe.Add(a, uint32(B)+1)))
	jX = sT + jW*10
	if E == 2 {
		C = jX
		goto l
	}
	sU = int32(*(*int8)(unsafe.Add(a, uint32(B)+2)))
	jY = sU + jX*10
	if E == 3 {
		C = jY
		goto l
	}
	sV = int32(*(*int8)(unsafe.Add(a, uint32(B)+3)))
	jZ = sV + jY*10
	if E == 4 {
		C = jZ
		goto l
	}
	sW = int32(*(*int8)(unsafe.Add(a, uint32(B)+4)))
	j0 = sW + jZ*10
	if E == 5 {
		C = j0
		goto l
	}
	sX = int32(*(*int8)(unsafe.Add(a, uint32(B)+5)))
	j1 = sX + j0*10
	if E == 6 {
		C = j1
		goto l
	}
	sY = int32(*(*int8)(unsafe.Add(a, uint32(B)+6)))
	C = sY + j1*10
l:
	if C < 74 {
		goto fL
	}
	if uint32(C) <= 10233 {
		goto fM
	}
	if 1042489 < uint32(C) {
		goto ba
	}
	f5 = C - 10234
	td = base.I32_div_u_s(f5, int32(64516))
	kh = 254
	ki = base.I32_div_u_s(f5, kh)
	te = base.I32_rem_u_s(ki&65535, kh)
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aC < 40 {
		dX = aC
		goto bb
	}
	kj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aC < kj {
		dX = aC
		goto bb
	}
	tf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < tf {
		goto e
	}
	dW = kj
fN:
	if dW < 1000 {
		goto fO
	}
	kk = 1
fP:
	bh = dW << (uint(kk) % 32)
	if bh <= aC {
		dW = bh
		goto fN
	}
	if dW <= 0 {
		goto bc
	}
	f6 = Fn25405(m, bh<<3)
	a = m.M
	tg = m.ExcPending
	if tg != 0 {
		goto a
	}
	if f6 == 0 {
		goto bc
	}
	kl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	km = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aC < km {
		goto fQ
	}
	f7 = km
fR:
	if f7 < bh {
		goto fS
	}
	kn = bh
fT:
	ko = kn << 3
	if ko != 0 {
		goto fU
	}
fV:
	th = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if th != 0 {
		goto fW
	}
fX:
	tj = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(tj)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f6
	tk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dX = tk
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dX + 1
	tl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(tl+dX<<3))) = base.I64_extend_i32_u(f5-ki*254+td<<16+7602178|(te<<8+512)|az)<<32 | 83887360
e:
	tG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < tG {
		goto a8
	}
	kQ = E + cp
	kR = *(*int32)(unsafe.Add(a, uint32(x)+60))
	if kQ < kR {
		dQ = kQ
		fZ = kR
		goto fH
	}
a8:
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if tH != 0 {
		goto fY
	}
fZ:
	m.G0 = x - -64
	goto b
fB:
	jp = h
f0:
	rJ = Fn25400(m, ci+-56, int32(uint32(jp)>>8)&15, c)
	a = m.M
	rK = m.ExcPending
	if rK != 0 {
		goto a
	}
	rL = *(*int32)(unsafe.Add(a, uint32(b)))
	rM = *(*int32)(unsafe.Add(a, uint32(rL)+28))
	j = m.T0[rM].(func(*base.Module, int32, int32) int32)(m, b, c)
	a = m.M
	rN = m.ExcPending
	if rN != 0 {
		goto a
	}
	if j < 0 {
		goto f1
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(dK)))
	fR = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if 55296 <= uint32(j) {
		goto f2
	}
	js = int32(uint32(j)>>5) << 1
	rW = *(*int32)(unsafe.Add(a, uint32(bd)))
	rX = int32(*(*uint16)(unsafe.Add(a, uint32(js+rW))))
	jt = j & 31
	ju = *(*int32)(unsafe.Add(a, uint32(fR+rX<<4+jt<<2)))
	if ju != 192 {
		cl = ju
		goto Y
	}
	rY = *(*int32)(unsafe.Add(a, uint32(dK)+16))
	jv = *(*int32)(unsafe.Add(a, uint32(rY)))
	rZ = *(*int32)(unsafe.Add(a, uint32(jv)))
	r0 = int32(*(*uint16)(unsafe.Add(a, uint32(rZ+js))))
	r1 = *(*int32)(unsafe.Add(a, uint32(jv)+8))
	cj = r1
	ck = r0<<2 + jt
M:
	sa = *(*int32)(unsafe.Add(a, uint32(cj+ck<<2)))
	cl = sa
Y:
	if cl&207 == 202 {
		jp = cl
		goto f0
	}
	sb = *(*int32)(unsafe.Add(a, uint32(b)))
	sc = *(*int32)(unsafe.Add(a, uint32(sb)+48))
	m.T0[sc].(func(*base.Module, int32, int32, int32))(m, b, 1, c)
	a = m.M
	sd = m.ExcPending
	if sd != 0 {
		goto a
	}
f1:
	jB = *(*int32)(unsafe.Add(a, uint32(x)+60))
	if jB < 2 {
		goto z
	}
	jC = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dM = jC + jB - 1
	dN = jC
f3:
	se = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	*(*uint8)(unsafe.Add(a, uint32(dN))) = uint8(sf)
	*(*uint8)(unsafe.Add(a, uint32(dM))) = uint8(se)
	jD = 1
	jE = dN + jD
	jF = dM - jD
	if uint32(jE) < uint32(jF) {
		dM = jF
		dN = jE
		goto f3
	}
	goto z
f4:
	jA = *(*int32)(unsafe.Add(a, uint32(dL)))
	r8 = int32(*(*uint16)(unsafe.Add(a, uint32(jA+int32(uint32(j)>>10)&4194302)+uint32(_consts[15]))))
	r9 = int32(*(*uint16)(unsafe.Add(a, uint32(jA+int32(uint32(j)>>4)&126+r8<<1))))
	cj = fT
	ck = j&31 + r9<<2
	goto M
f5:
	jw = int32(uint32(j)>>4) & 268435454
	if uint32(j) < 56320 {
		goto f6
	}
	fU = 0
f7:
	r2 = *(*int32)(unsafe.Add(a, uint32(bd)))
	r3 = int32(*(*uint16)(unsafe.Add(a, uint32(jw+(fU+r2)))))
	jx = j & 31
	jy = *(*int32)(unsafe.Add(a, uint32(fR+r3<<4+jx<<2)))
	if jy != 192 {
		cl = jy
		goto Y
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(dK)+16))
	jz = *(*int32)(unsafe.Add(a, uint32(r4)))
	r5 = *(*int32)(unsafe.Add(a, uint32(jz)))
	r6 = int32(*(*uint16)(unsafe.Add(a, uint32(r5+fU+jw))))
	r7 = *(*int32)(unsafe.Add(a, uint32(jz)+8))
	cj = r7
	ck = r6<<2 + jx
	goto M
f2:
	if uint32(j) < 65536 {
		goto f5
	}
	rO = base.B2i32(1114111 < uint32(j))
	if 1114111 < uint32(j) {
		fS = 128
		goto bd
	}
	rP = *(*int32)(unsafe.Add(a, uint32(bd)+32))
	if rP <= j {
		goto f8
	}
	jq = *(*int32)(unsafe.Add(a, uint32(bd)))
	rR = int32(*(*uint16)(unsafe.Add(a, uint32(jq+int32(uint32(j)>>10)&4194302)+uint32(_consts[15]))))
	rS = int32(*(*uint16)(unsafe.Add(a, uint32(jq+int32(uint32(j)>>4)&126+rR<<1))))
	fS = j&31 + rS<<2
bd:
	jr = *(*int32)(unsafe.Add(a, uint32(fR+fS<<2)))
	if jr != 192 {
		cl = jr
		goto Y
	}
	rT = *(*int32)(unsafe.Add(a, uint32(dK)+16))
	dL = *(*int32)(unsafe.Add(a, uint32(rT)))
	fT = *(*int32)(unsafe.Add(a, uint32(dL)+8))
	if 1114111 < uint32(j) {
		cj = fT
		ck = 128
		goto M
	}
	rU = *(*int32)(unsafe.Add(a, uint32(dL)+32))
	if j < rU {
		goto f4
	}
	rV = *(*int32)(unsafe.Add(a, uint32(dL)+36))
	cj = fT
	ck = rV
	goto M
f8:
	rQ = *(*int32)(unsafe.Add(a, uint32(bd)+36))
	fS = rQ
	goto bd
f6:
	fU = 640
	goto f7
f9:
	jQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	sG = int32(*(*uint16)(unsafe.Add(a, uint32(jQ+int32(uint32(k)>>10)&4194302)+uint32(_consts[15]))))
	sH = int32(*(*uint16)(unsafe.Add(a, uint32(jQ+int32(uint32(k)>>4)&126+sG<<1))))
	cm = fX
	cn = k&31 + sH<<2
	goto L
ga:
	jM = int32(uint32(k)>>4) & 268435454
	if uint32(k) < 56320 {
		goto gb
	}
	fY = 0
gc:
	sA = *(*int32)(unsafe.Add(a, uint32(be)))
	sB = int32(*(*uint16)(unsafe.Add(a, uint32(jM+(fY+sA)))))
	jN = k & 31
	jO = *(*int32)(unsafe.Add(a, uint32(fV+sB<<4+jN<<2)))
	if jO != 192 {
		co = jO
		goto X
	}
	sC = *(*int32)(unsafe.Add(a, uint32(dO)+16))
	jP = *(*int32)(unsafe.Add(a, uint32(sC)))
	sD = *(*int32)(unsafe.Add(a, uint32(jP)))
	sE = int32(*(*uint16)(unsafe.Add(a, uint32(sD+fY+jM))))
	sF = *(*int32)(unsafe.Add(a, uint32(jP)+8))
	cm = sF
	cn = sE<<2 + jN
	goto L
fD:
	if uint32(k) < 65536 {
		goto ga
	}
	sm = base.B2i32(1114111 < uint32(k))
	if 1114111 < uint32(k) {
		fW = 128
		goto be
	}
	sn = *(*int32)(unsafe.Add(a, uint32(be)+32))
	if sn <= k {
		goto gd
	}
	jG = *(*int32)(unsafe.Add(a, uint32(be)))
	sp = int32(*(*uint16)(unsafe.Add(a, uint32(jG+int32(uint32(k)>>10)&4194302)+uint32(_consts[15]))))
	sq = int32(*(*uint16)(unsafe.Add(a, uint32(jG+int32(uint32(k)>>4)&126+sp<<1))))
	fW = k&31 + sq<<2
be:
	jH = *(*int32)(unsafe.Add(a, uint32(fV+fW<<2)))
	if jH != 192 {
		co = jH
		goto X
	}
	sr = *(*int32)(unsafe.Add(a, uint32(dO)+16))
	dP = *(*int32)(unsafe.Add(a, uint32(sr)))
	fX = *(*int32)(unsafe.Add(a, uint32(dP)+8))
	if 1114111 < uint32(k) {
		cm = fX
		cn = 128
		goto L
	}
	ss = *(*int32)(unsafe.Add(a, uint32(dP)+32))
	if k < ss {
		goto f9
	}
	st = *(*int32)(unsafe.Add(a, uint32(dP)+36))
	cm = fX
	cn = st
	goto L
gd:
	so = *(*int32)(unsafe.Add(a, uint32(be)+36))
	fW = so
	goto be
gb:
	fY = 640
	goto gc
fE:
	sJ = *(*int32)(unsafe.Add(a, uint32(b)))
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)+52))
	m.T0[sK].(func(*base.Module, int32, int32, int32))(m, b, 1, c)
	a = m.M
	sL = m.ExcPending
	if sL != 0 {
		goto a
	}
	goto z
fF:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = jR - 1
	goto fG
bf:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	goto e
bg:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	goto e
bc:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	goto e
ba:
	tm = base.I32_div_s(E+1, int32(2))
	kp = az | (tm<<16 + 8388608)
	bi = E
ge:
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(B+bi-1))))
	if tn == 0 {
		goto gf
	}
gg:
	kr = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	if bi&1 != 0 {
		goto gh
	}
	tp = int32(*(*int8)(unsafe.Add(a, uint32(B)+1)))
	ks = tp + kr*10
	f8 = 2
gi:
	kt = ks << 1
	ku = 8
	if f8 < bi {
		goto gj
	}
	kH = ku
	kI = kp
	kJ = kt
gk:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aE < 40 {
		d2 = aE
		goto bh
	}
	kK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aE < kK {
		d2 = aE
		goto bh
	}
	tz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < tz {
		goto e
	}
	d1 = kK
gl:
	if d1 < 1000 {
		goto gm
	}
	kL = 1
gn:
	bk = d1 << (uint(kL) % 32)
	if bk <= aE {
		d1 = bk
		goto gl
	}
	if d1 <= 0 {
		goto bi
	}
	gd = Fn25405(m, bk<<3)
	a = m.M
	tA = m.ExcPending
	if tA != 0 {
		goto a
	}
	if gd == 0 {
		goto bi
	}
	kM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	kN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aE < kN {
		goto gp
	}
	ge = kN
gq:
	if ge < bk {
		goto gr
	}
	kO = bk
gs:
	kP = kO << 3
	if kP != 0 {
		goto gt
	}
gu:
	tB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if tB != 0 {
		goto gv
	}
gw:
	tD = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(tD)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gd
	tE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d2 = tE
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d2 + 1
	tF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(tF+d2<<3))) = base.I64_extend_i32_u(int32(int64((kJ+10)<<(uint(kH)%32))|int64(kI)))<<32 | 83887360
	goto e
fJ:
	E = jU
	goto fK
fL:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aA < 40 {
		dT = aA
		goto bj
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aA < j2 {
		dT = aA
		goto bj
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < sZ {
		goto e
	}
	dS = j2
gx:
	if dS < 1000 {
		goto gy
	}
	j3 = 1
gz:
	bf = dS << (uint(j3) % 32)
	if bf <= aA {
		dS = bf
		goto gx
	}
	if dS <= 0 {
		goto bf
	}
	f1 = Fn25405(m, bf<<3)
	a = m.M
	s0 = m.ExcPending
	if s0 != 0 {
		goto a
	}
	if f1 == 0 {
		goto bf
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aA < j5 {
		goto gA
	}
	f2 = j5
gB:
	if f2 < bf {
		goto gC
	}
	j6 = bf
gD:
	j7 = j6 << 3
	if j7 != 0 {
		goto gE
	}
gF:
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if s1 != 0 {
		goto gG
	}
gH:
	s3 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(s3)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f1
	s4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dT = s4
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dT + 1
	s5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(s5+dT<<3))) = base.I64_extend_i32_u(C<<16+131072|az)<<32 | 83887360
	goto e
gy:
	j3 = 2
	goto gz
gA:
	f2 = aA
	goto gB
gC:
	j6 = f2
	goto gD
gE:
	base.MemoryCopy(m, f1, j4, j7)
	goto gF
gG:
	Fn25407(m, j4)
	a = m.M
	s2 = m.ExcPending
	if s2 != 0 {
		goto a
	}
	goto gH
fM:
	j8 = C - 74
	j9 = base.I32_div_u_s(j8&65535, int32(254))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aB < 40 {
		dV = aB
		goto bk
	}
	ka = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aB < ka {
		dV = aB
		goto bk
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < s6 {
		goto e
	}
	dU = ka
gI:
	if dU < 1000 {
		goto gJ
	}
	kb = 1
gK:
	bg = dU << (uint(kb) % 32)
	if bg <= aB {
		dU = bg
		goto gI
	}
	if dU <= 0 {
		goto bg
	}
	f3 = Fn25405(m, bg<<3)
	a = m.M
	s7 = m.ExcPending
	if s7 != 0 {
		goto a
	}
	if f3 == 0 {
		goto bg
	}
	kc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	kd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aB < kd {
		goto gL
	}
	f4 = kd
gM:
	if f4 < bg {
		goto gN
	}
	ke = bg
gO:
	kf = ke << 3
	if kf != 0 {
		goto gP
	}
gQ:
	s8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if s8 != 0 {
		goto gR
	}
gS:
	ta = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(ta)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f3
	tb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dV = tb
bk:
	kg = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dV + kg
	tc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(tc+dV<<3))) = base.I64_extend_i32_u((j8+j9<<(uint(kg)%32))<<8&65280+512|(j9<<16+4980736)|az)<<32 | 83887360
	goto e
gJ:
	kb = 2
	goto gK
gL:
	f4 = aB
	goto gM
gN:
	ke = f4
	goto gO
gP:
	base.MemoryCopy(m, f3, kc, kf)
	goto gQ
gR:
	Fn25407(m, kc)
	a = m.M
	s9 = m.ExcPending
	if s9 != 0 {
		goto a
	}
	goto gS
fO:
	kk = 2
	goto fP
fQ:
	f7 = aC
	goto fR
fS:
	kn = f7
	goto fT
fU:
	base.MemoryCopy(m, f6, kl, ko)
	goto fV
fW:
	Fn25407(m, kl)
	a = m.M
	ti = m.ExcPending
	if ti != 0 {
		goto a
	}
	goto fX
gf:
	kq = bi - 2
	to = int32(*(*uint8)(unsafe.Add(a, uint32(kq+B))))
	if to == 0 {
		bi = kq
		goto ge
	}
	goto gg
gh:
	ks = kr
	f8 = 1
	goto gi
gj:
	dY = ku
	f9 = f8
	ga = kp
	kv = kt
gT:
	kw = kv + 11
	if dY == 0 {
		goto gU
	}
	cq = dY - 8
	cr = int32(int64(kw<<(uint(dY)%32)) | int64(ga))
Z:
	kE = f9 + B
	tx = int32(*(*int8)(unsafe.Add(a, uint32(kE))))
	ty = int32(*(*int8)(unsafe.Add(a, uint32(kE)+1)))
	kF = (tx*10 + ty) << 1
	kG = f9 + 2
	if kG < bi {
		dY = cq
		f9 = kG
		ga = cr
		kv = kF
		goto gT
	}
	kH = cq
	kI = cr
	kJ = kF
	goto gk
bl:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	cq = ky
	cr = az
	goto Z
gU:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aD < 40 {
		d0 = aD
		goto bm
	}
	kx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aD < kx {
		d0 = aD
		goto bm
	}
	ky = 16
	tq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < tq {
		goto gV
	}
	dZ = kx
gW:
	if dZ < 1000 {
		goto gX
	}
	kz = 1
gY:
	bj = dZ << (uint(kz) % 32)
	if bj <= aD {
		dZ = bj
		goto gW
	}
	if dZ <= 0 {
		goto bl
	}
	gb = Fn25405(m, bj<<3)
	a = m.M
	tr = m.ExcPending
	if tr != 0 {
		goto a
	}
	if gb == 0 {
		goto bl
	}
	kA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	kB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aD < kB {
		goto gZ
	}
	gc = kB
g0:
	if gc < bj {
		goto g1
	}
	kC = bj
g2:
	kD = kC << 3
	if kD != 0 {
		goto g3
	}
g4:
	ts = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if ts != 0 {
		goto g5
	}
g6:
	tu = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(tu)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gb
	tv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d0 = tv
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d0 + 1
	tw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(tw+d0<<3))) = base.I64_extend_i32_u(ga|kw)<<32 | 83887360
	cq = 16
	cr = az
	goto Z
gV:
	cq = ky
	cr = az
	goto Z
gX:
	kz = 2
	goto gY
gZ:
	gc = aD
	goto g0
g1:
	kC = gc
	goto g2
g3:
	base.MemoryCopy(m, gb, kA, kD)
	goto g4
g5:
	Fn25407(m, kA)
	a = m.M
	tt = m.ExcPending
	if tt != 0 {
		goto a
	}
	goto g6
bi:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	goto e
gm:
	kL = 2
	goto gn
gp:
	ge = aE
	goto gq
gr:
	kO = ge
	goto gs
gt:
	base.MemoryCopy(m, gd, kM, kP)
	goto gu
gv:
	Fn25407(m, kM)
	a = m.M
	tC = m.ExcPending
	if tC != 0 {
		goto a
	}
	goto gw
fY:
	tI = *(*int32)(unsafe.Add(a, uint32(x)+8))
	Fn25407(m, tI)
	a = m.M
	tJ = m.ExcPending
	if tJ != 0 {
		goto a
	}
	goto fZ
aZ:
	tX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	l = d
	n = e
	i = tY
	goto c
d7:
	kT = 2
	goto d8
d9:
	gg = aF
	goto ea
eb:
	kW = gg
	goto ec
ed:
	base.MemoryCopy(m, gf, kU, kX)
	goto ee
ef:
	Fn25407(m, kU)
	a = m.M
	tT = m.ExcPending
	if tT != 0 {
		goto a
	}
	goto eg
d5:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cs != 0 {
		goto g7
	}
	k2 = 2
g8:
	k3 = ct + k2
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if k4 < k3 {
		goto g9
	}
	d6 = ct
ha:
	cu = *(*int32)(unsafe.Add(a, uint32(bm+k0<<2)))
	k9 = cu & 255
	if uint32(k9) <= 191 {
		goto hb
	}
	ql = base.I64_extend_i32_u(cu & -256)
	if cu&15 != 1 {
		ii = ql
		goto bn
	}
	ii = ql<<32 | 83887360
bn:
	la = *(*int32)(unsafe.Add(a, uint32(b)+24))
	lb = la + d6<<3
	*(*int64)(unsafe.Add(a, uint32(lb))) = ii
	cv = *(*int32)(unsafe.Add(a, uint32(bm+k1<<2+76)))
	lc = cv & 255
	if uint32(lc) <= 191 {
		goto hc
	}
	qm = base.I64_extend_i32_u(cv & -256)
	if cv&15 != 1 {
		ij = qm
		goto bo
	}
	ij = qm<<32 | 83887360
bo:
	ld = d6 + 2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ld
	*(*int64)(unsafe.Add(a, uint32(lb+8))) = ij
	if cs == 0 {
		goto d
	}
	cw = *(*int32)(unsafe.Add(a, uint32(bm+cs<<2+156)))
	le = cw & 255
	if uint32(le) <= 191 {
		goto hd
	}
	qn = base.I64_extend_i32_u(cw & -256)
	if cw&15 != 1 {
		ik = qn
		goto bp
	}
	ik = qn<<32 | 83887360
bp:
	lf = 3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d6 + lf
	*(*int64)(unsafe.Add(a, uint32(la+ld<<(uint(lf)%32)))) = ik
	goto b
g7:
	k2 = 3
	goto g8
g9:
	tZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < tZ {
		goto d
	}
	d5 = k4
he:
	if d5 < 1000 {
		goto hf
	}
	k5 = 1
hg:
	bn = d5 << (uint(k5) % 32)
	if bn < k3 {
		d5 = bn
		goto he
	}
	if d5 <= 0 {
		goto aQ
	}
	gi = Fn25405(m, bn<<3)
	a = m.M
	t0 = m.ExcPending
	if t0 != 0 {
		goto a
	}
	if gi == 0 {
		goto aQ
	}
	if ct <= 0 {
		goto bq
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ct < k6 {
		goto hh
	}
	gj = k6
hi:
	if gj < bn {
		goto hj
	}
	k7 = bn
hk:
	k8 = k7 << 3
	if k8 == 0 {
		goto bq
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, gi, t1, k8)
bq:
	t2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if t2 != 0 {
		goto hl
	}
hm:
	t5 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(t5)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gi
	t6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d6 = t6
	goto ha
hf:
	k5 = 2
	goto hg
hh:
	gj = ct
	goto hi
hj:
	k7 = gj
	goto hk
hl:
	t3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn25407(m, t3)
	a = m.M
	t4 = m.ExcPending
	if t4 != 0 {
		goto a
	}
	goto hm
hb:
	ii = base.I64_extend_i32_u(k9<<8) | (base.I64_extend_i32_u(cu<<16&-16777216) | base.I64_extend_i32_u(cu&-65536)<<32)
	goto bn
hc:
	ij = base.I64_extend_i32_u(lc<<8) | (base.I64_extend_i32_u(cv<<16&-16777216) | base.I64_extend_i32_u(cv&-65536)<<32)
	goto bo
hd:
	ik = base.I64_extend_i32_u(le<<8) | (base.I64_extend_i32_u(cw<<16&-16777216) | base.I64_extend_i32_u(cw&-65536)<<32)
	goto bp
dZ:
	l = d
	n = e
	i = -1
	goto c
d0:
	l = d
	n = I
	i = -1
	goto c
d1:
	d8 = *(*int32)(unsafe.Add(a, uint32(d)))
	uf = *(*int32)(unsafe.Add(a, uint32(d8)+8))
	ug = *(*int32)(unsafe.Add(a, uint32(d8)+32))
	if ug <= I {
		goto hn
	}
	lh = *(*int32)(unsafe.Add(a, uint32(d8)))
	li = 1
	ui = int32(*(*uint16)(unsafe.Add(a, uint32(lh+I>>11<<(uint(li)%32))+uint32(_consts[15]))))
	uj = int32(*(*uint16)(unsafe.Add(a, uint32(lh+int32(uint32(I)>>4)&126+ui<<(uint(li)%32)))))
	lj = d7&31 + uj<<2
ho:
	lk = *(*int32)(unsafe.Add(a, uint32(uf+lj<<2)))
	if lk != 192 {
		l = d
		n = I
		i = lk
		goto c
	}
	goto d2
hn:
	uh = *(*int32)(unsafe.Add(a, uint32(d8)+36))
	lj = uh
	goto ho
d3:
	um = *(*int32)(unsafe.Add(a, uint32(d9)+36))
	lo = um
	goto d4
dM:
	lt = ls - 4
	lu = 251
	lv = base.I32_div_s(lt, lu)
	lz = lv
	lA = (lt-lv*lu)<<16 + 262144
	goto dN
dP:
	lC = 2
	goto dQ
dR:
	gm = aG
	goto dS
dT:
	lF = gm
	goto dU
dV:
	base.MemoryCopy(m, gl, lD, lG)
	goto dW
dX:
	Fn25407(m, lD)
	a = m.M
	uu = m.ExcPending
	if uu != 0 {
		goto a
	}
	goto dY
dz:
	uy = *(*int32)(unsafe.Add(a, uint32(b)))
	uz = *(*int32)(unsafe.Add(a, uint32(uy)+44))
	uA = m.T0[uz].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	uB = m.ExcPending
	if uB != 0 {
		goto a
	}
	if uA != 0 {
		A = b
		dx = -195323
		fo = c
		goto T
	}
	goto dA
dC:
	lK = 2
	goto dD
dE:
	gq = aH
	goto dF
dG:
	lN = gq
	goto dH
dI:
	base.MemoryCopy(m, gp, lL, lO)
	goto dJ
dK:
	Fn25407(m, lL)
	a = m.M
	uI = m.ExcPending
	if uI != 0 {
		goto a
	}
	goto dL
df:
	gr = (int32(uint32(aI)>>10) + 55232) & lP
	goto dg
dh:
	lU = uV
	goto di
dj:
	lV = 1
	l8 = lV
	l9 = cx - lV
	goto dw
dk:
	gt = uW
	goto dl
dm:
	gu = cx
	goto dn
do:
	gv = gu
	goto dp
dq:
	gw = aJ + 10
	goto dr
dt:
	bq = ee
	goto aN
du:
	l7 = cy - 2
	goto dv
dx:
	l = d
	n = e
	i = V
	goto c
G:
	mm = 0
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = mm
	cB = mm
	goto H
br:
	va = int32(*(*uint16)(unsafe.Add(a, uint32(gF))))
	if G != va {
		goto G
	}
	mj = gF + 2
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = mj
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = gG - 49
	mk = 1
	if gG != 48 {
		ek = mk
		goto U
	}
	ml = int32(*(*uint16)(unsafe.Add(a, uint32(mj))))
	if uint32(ml) < 64 {
		ek = mk
		goto U
	}
	cB = int32(uint32(ml)>>15) ^ 3
	goto H
cx:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = -1
	eg = *(*int32)(unsafe.Add(a, uint32(y)+4))
	gz = eg + 2
	X = int32(*(*uint16)(unsafe.Add(a, uint32(eg))))
	if uint32(X) < 48 {
		goto hp
	}
	if uint32(X) < 64 {
		goto hq
	}
	if base.I32_extend16_s(X) < 0 {
		goto G
	}
	gA = X & 63
	if uint32(X) < 16448 {
		eh = gz
		goto bs
	}
	if 32704 <= uint32(X) {
		goto hr
	}
	eh = eg + 4
bs:
	if 47 < uint32(gA) {
		gF = eh
		gG = gA
		goto br
	}
	u6 = Fn26064(m, y, eh, gA, G)
	a = m.M
	cB = u6
	goto H
hp:
	u5 = Fn26064(m, y, gz, X, G)
	a = m.M
	cB = u5
	goto H
hq:
	gF = gz
	gG = X
	goto br
hr:
	eh = eg + 6
	goto bs
az:
	u8 = int32(*(*uint16)(unsafe.Add(a, uint32(gD))))
	if u8 != mc&65535 {
		goto G
	}
	mf = gD + 2
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = mf
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = gE - 49
	if gE != 48 {
		goto aA
	}
	mg = int32(*(*uint16)(unsafe.Add(a, uint32(mf))))
	if uint32(mg) < 64 {
		goto aA
	}
	mh = int32(uint32(mg)>>15) ^ 3
	goto cC
cy:
	md = gB
	me = Y
	goto cB
cz:
	gD = gB
	gE = Y
	goto az
cA:
	ej = ei + 6
	goto ay
N:
	qa = q + 16
	if 65536 <= au {
		goto hs
	}
	qb = au
ht:
	Aa = Fn26065(m, qa, qb)
	a = m.M
	qc = Aa
hu:
	p = fm
	el = qc
	J = fn
	mn = au
	em = em + 1
	goto cD
bt:
	id = 1
	if dw == 0 {
		fm = id
		fn = F
		au = fl
		goto N
	}
	z7 = int32(*(*uint16)(unsafe.Add(a, uint32(dw)+8)))
	if uint32(z7) < 32 {
		fm = id
		fn = F
		au = fl
		goto N
	}
	z8 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(dw)+140)) = z8
	Ao = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(dw)+144)) = Ao
	fm = id
	fn = F
	au = fl
	goto N
aa:
	if fk < 0 {
		a4 = F
		goto y
	}
	z6 = *(*int32)(unsafe.Add(a, uint32(b)+364))
	dw = z6
	fl = fk
	goto bt
cE:
	aK = *(*int32)(unsafe.Add(a, uint32(q)+24))
	en = int32(*(*int16)(unsafe.Add(a, uint32(aK))))
	gH = en & 65535
	if en < 0 {
		goto hv
	}
	if uint32(en) <= 16447 {
		goto hw
	}
	if uint32(en) <= 32703 {
		goto hx
	}
	vf = int32(*(*uint16)(unsafe.Add(a, uint32(aK)+4)))
	vg = int32(*(*uint16)(unsafe.Add(a, uint32(aK)+2)))
	F = vf | vg<<16
A:
	if el&1 == 0 {
		a4 = F
		goto y
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if Z == 0 {
		goto bu
	}
	cC = *(*int32)(unsafe.Add(a, uint32(Z)+132))
	vh = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	mo = int32(*(*int16)(unsafe.Add(a, uint32(Z)+8)))
	if mo < 0 {
		goto hy
	}
	mp = mo >> 5
hz:
	if mp <= cC {
		goto bu
	}
	gI = Z + 4
	vi = *(*int32)(unsafe.Add(a, uint32(gI)+8))
	gJ = int32(*(*int16)(unsafe.Add(a, uint32(gI)+4)))
	if gJ < 0 {
		goto hA
	}
	gK = gJ >> 5
hB:
	if uint32(gK) <= uint32(cC) {
		aL = 65535
		goto m
	}
	vj = *(*int32)(unsafe.Add(a, uint32(gI)+16))
	if gJ&2 != 0 {
		goto hC
	}
	gL = vj
hD:
	mq = gL + cC<<1
	K = int32(*(*uint16)(unsafe.Add(a, uint32(mq))))
	if K&63488 != 55296 {
		aL = K
		goto m
	}
	if K&1024 == 0 {
		goto hE
	}
	if cC <= 0 {
		aL = K
		goto m
	}
	mt = int32(*(*uint16)(unsafe.Add(a, uint32(mq-2))))
	if mt&64512 != 55296 {
		aL = K
		goto m
	}
	aL = K + mt<<10 - 56613888
m:
	gM = aL
hF:
	if uint32(gM) < 65536 {
		goto hG
	}
	mu = 2
hH:
	vk = *(*int32)(unsafe.Add(a, uint32(Z)+132))
	*(*int32)(unsafe.Add(a, uint32(Z)+132)) = mu + vk
	fk = gM
	goto aa
hv:
	eo = gH & 32767
	if uint32(eo) < 16384 {
		F = eo
		goto A
	}
	if eo == 32767 {
		vc = int32(*(*uint16)(unsafe.Add(a, uint32(aK)+4)))
		vd = int32(*(*uint16)(unsafe.Add(a, uint32(aK)+2)))
		F = vc | vd<<16
		goto A
	}
	vb = int32(*(*uint16)(unsafe.Add(a, uint32(aK)+2)))
	F = vb | eo<<16 - 1073741824
	goto A
hw:
	F = int32(uint32(gH)>>6) - 1
	goto A
hx:
	ve = int32(*(*uint16)(unsafe.Add(a, uint32(aK)+2)))
	F = ve | gH<<10&33488896 - 16842752
	goto A
bu:
	vl = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if vl == 0 {
		a4 = F
		goto y
	}
	vm = *(*int32)(unsafe.Add(a, uint32(b)))
	vn = *(*int32)(unsafe.Add(a, uint32(vm)+24))
	cD = m.T0[vn].(func(*base.Module, int32, int32) int32)(m, b, c)
	a = m.M
	vo = m.ExcPending
	if vo != 0 {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if cE == 0 {
		goto ab
	}
	if cD < 0 {
		goto ab
	}
	vp = int32(*(*uint16)(unsafe.Add(a, uint32(cE)+8)))
	if uint32(vp) < 32 {
		goto ab
	}
	vq = *(*int32)(unsafe.Add(a, uint32(cE)+132))
	*(*int32)(unsafe.Add(a, uint32(cE)+132)) = vq + 1
ab:
	if cD < 0 {
		fk = cD
		goto aa
	}
	mv = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if mv <= 0 {
		fk = cD
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = mv - 1
	dw = cE
	fl = cD
	goto bt
hy:
	mp = vh
	goto hz
hA:
	gK = vi
	goto hB
hC:
	gL = Z + 10
	goto hD
hE:
	mr = cC + 1
	if mr == gK {
		aL = K
		goto m
	}
	ms = int32(*(*uint16)(unsafe.Add(a, uint32(gL+mr<<1))))
	if ms&64512 != 56320 {
		aL = K
		goto m
	}
	gM = K<<10 + ms - 56613888
	goto hF
hG:
	mu = 1
	goto hH
i:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if ar == 0 {
		fj = D
		goto bv
	}
	pK = int32(*(*uint16)(unsafe.Add(a, uint32(ar)+8)))
	if uint32(pK) < 32 {
		fj = D
		goto bv
	}
	b3 = ar + 4
	do = *(*int32)(unsafe.Add(a, uint32(ar)+132))
	zQ = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	pL = base.I32_extend16_s(pK)
	if pL < 0 {
		goto hI
	}
	dp = pL >> 5
hJ:
	fc = do - dp
	if 0 < fc {
		goto hK
	}
	pX = 0
	fg = pX - D
	zX = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	pY = int32(*(*uint16)(unsafe.Add(a, uint32(b3)+4)))
	pZ = base.I32_extend16_s(pY)
	if pZ < pX {
		goto hL
	}
	b7 = pZ >> 5
hM:
	if do < b7 {
		goto hN
	}
	h9 = b7
hO:
	p0 = 0
	if p0 <= do {
		goto hP
	}
	dt = p0
hQ:
	zY = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	if pY&2 != 0 {
		goto hR
	}
	b8 = zY
hS:
	if 0 < fg {
		goto hT
	}
	if fg == 0 {
		a3 = dt
		goto n
	}
	if dt <= 0 {
		a3 = dt
		goto n
	}
	ia = 0 - fg
	dv = h9
hU:
	p7 = 1
	fi = dv - p7
	z1 = int32(*(*uint16)(unsafe.Add(a, uint32(b8+fi<<(uint(p7)%32)))))
	if z1&64512 != 56320 {
		goto hV
	}
	if uint32(dv) < 2 {
		b9 = fi
		goto bw
	}
	z2 = int32(*(*uint16)(unsafe.Add(a, uint32(b8+dv<<1-4))))
	if z2&64512 == 55296 {
		goto hW
	}
	p8 = fi
hX:
	b9 = p8
bw:
	if ia < 2 {
		a3 = b9
		goto n
	}
	if 0 < b9 {
		ia = ia - 1
		dv = b9
		goto hU
	}
	a3 = b9
n:
	ib = 0
	ic = a3
bx:
	*(*int32)(unsafe.Add(a, uint32(ar)+132)) = ic
	fj = ib
bv:
	z3 = *(*int32)(unsafe.Add(a, uint32(b)))
	z4 = *(*int32)(unsafe.Add(a, uint32(z3)+52))
	m.T0[z4].(func(*base.Module, int32, int32, int32))(m, b, fj, c)
	a = m.M
	z5 = m.ExcPending
	if z5 != 0 {
		goto a
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if p9 < 0 {
		a4 = J
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fj + p9
	a4 = J
	goto y
cU:
	mU = 0
	ev = mU - p
	vI = *(*int32)(unsafe.Add(a, uint32(br)+8))
	mV = int32(*(*uint16)(unsafe.Add(a, uint32(br)+4)))
	mW = base.I32_extend16_s(mV)
	if mW < mU {
		goto hY
	}
	bv = mW >> 5
hZ:
	if cH < bv {
		goto h0
	}
	gU = bv
h1:
	mX = 0
	if mX <= cH {
		goto h2
	}
	cM = mX
h3:
	vJ = *(*int32)(unsafe.Add(a, uint32(br)+16))
	if mV&2 != 0 {
		goto h4
	}
	bw = vJ
h5:
	if 0 < ev {
		goto h6
	}
	if ev == 0 {
		aO = cM
		goto o
	}
	if cM <= 0 {
		aO = cM
		goto o
	}
	gV = 0 - ev
	cO = gU
h7:
	m4 = 1
	ex = cO - m4
	vM = int32(*(*uint16)(unsafe.Add(a, uint32(bw+ex<<(uint(m4)%32)))))
	if vM&64512 != 56320 {
		goto h8
	}
	if uint32(cO) < 2 {
		bx = ex
		goto by
	}
	vN = int32(*(*uint16)(unsafe.Add(a, uint32(bw+cO<<1-4))))
	if vN&64512 == 55296 {
		goto h9
	}
	m5 = ex
ia:
	bx = m5
by:
	if gV < 2 {
		aO = bx
		goto o
	}
	if 0 < bx {
		gV = gV - 1
		cO = bx
		goto h7
	}
	aO = bx
o:
	gW = 0
	gX = aO
	goto aG
cV:
	es = er - p
	vC = *(*int32)(unsafe.Add(a, uint32(br)+8))
	mJ = int32(*(*uint16)(unsafe.Add(a, uint32(br)+4)))
	mK = base.I32_extend16_s(mJ)
	if mK < 0 {
		goto ib
	}
	bs = mK >> 5
ic:
	if cI < bs {
		goto id
	}
	gS = bs
ie:
	mL = 0
	if mL <= cI {
		goto ig
	}
	cJ = mL
ih:
	vD = *(*int32)(unsafe.Add(a, uint32(br)+16))
	if mJ&2 != 0 {
		goto ii
	}
	bt = vD
ij:
	if 0 < es {
		goto ik
	}
	if es == 0 {
		aN = cJ
		goto p
	}
	if cJ <= 0 {
		aN = cJ
		goto p
	}
	gT = 0 - es
	cL = gS
il:
	mS = 1
	eu = cL - mS
	vG = int32(*(*uint16)(unsafe.Add(a, uint32(bt+eu<<(uint(mS)%32)))))
	if vG&64512 != 56320 {
		goto im
	}
	if uint32(cL) < 2 {
		bu = eu
		goto bz
	}
	vH = int32(*(*uint16)(unsafe.Add(a, uint32(bt+cL<<1-4))))
	if vH&64512 == 55296 {
		goto in
	}
	mT = eu
io:
	bu = mT
bz:
	if gT < 2 {
		aN = bu
		goto p
	}
	if 0 < bu {
		gT = gT - 1
		cL = bu
		goto il
	}
	aN = bu
p:
	gW = er
	gX = aN
	goto aG
aE:
	fm = p + 1
	fn = J
	au = mI
	goto N
aC:
	vv = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if vv == 0 {
		goto aB
	}
	vw = *(*int32)(unsafe.Add(a, uint32(b)))
	vx = *(*int32)(unsafe.Add(a, uint32(vw)+24))
	cG = m.T0[vx].(func(*base.Module, int32, int32) int32)(m, b, c)
	a = m.M
	vy = m.ExcPending
	if vy != 0 {
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if ep == 0 {
		goto ac
	}
	if cG < 0 {
		goto ac
	}
	vz = int32(*(*uint16)(unsafe.Add(a, uint32(ep)+8)))
	if uint32(vz) < 32 {
		goto ac
	}
	vA = *(*int32)(unsafe.Add(a, uint32(ep)+132))
	*(*int32)(unsafe.Add(a, uint32(ep)+132)) = vA + 1
ac:
	if cG < 0 {
		eq = cG
		goto aD
	}
	mD = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if mD <= 0 {
		eq = cG
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = mD - 1
	mI = cG
	goto aE
cF:
	mx = vr
	goto cG
cH:
	gP = vs
	goto cI
cJ:
	gQ = aa + 10
	goto cK
cL:
	mz = cF + 1
	if mz == gP {
		aM = L
		goto h
	}
	mA = int32(*(*uint16)(unsafe.Add(a, uint32(gQ+mz<<1))))
	if mA&64512 != 56320 {
		aM = L
		goto h
	}
	gR = L<<10 + mA - 56613888
	goto cM
cN:
	mC = 1
	goto cO
cP:
	mF = h & 256
	goto cQ
cS:
	cI = vB
	goto cT
ib:
	bs = vC
	goto ic
id:
	gS = cI
	goto ie
ig:
	cJ = gS
	goto ih
ii:
	bt = ab + 10
	goto ij
ik:
	ac = cJ
	mM = es + 1
ip:
	if ac < bs {
		goto iq
	}
	if 0 <= bs {
		aN = ac
		goto p
	}
	mN = int32(*(*uint16)(unsafe.Add(a, uint32(bt+ac<<1))))
	if mN == 0 {
		aN = ac
		goto p
	}
	mO = mN
ir:
	cK = ac + 1
	if mO&64512 != 55296 {
		et = cK
		goto bA
	}
	if cK == bs {
		et = cK
		goto bA
	}
	vF = int32(*(*uint16)(unsafe.Add(a, uint32(bt+cK<<1))))
	if vF&64512 == 56320 {
		goto is
	}
	mP = cK
it:
	et = mP
bA:
	mQ = 1
	mR = mM - mQ
	if mQ < mR {
		ac = et
		mM = mR
		goto ip
	}
	aN = et
	goto p
iq:
	vE = int32(*(*uint16)(unsafe.Add(a, uint32(bt+ac<<1))))
	mO = vE
	goto ir
is:
	mP = ac + 2
	goto it
im:
	bu = eu
	goto bz
in:
	mT = cL - 2
	goto io
hY:
	bv = vI
	goto hZ
h0:
	gU = cH
	goto h1
h2:
	cM = gU
	goto h3
h4:
	bw = ab + 10
	goto h5
h6:
	ad = cM
	mY = ev + 1
iu:
	if ad < bv {
		goto iv
	}
	if 0 <= bv {
		aO = ad
		goto o
	}
	mZ = int32(*(*uint16)(unsafe.Add(a, uint32(bw+ad<<1))))
	if mZ == 0 {
		aO = ad
		goto o
	}
	m0 = mZ
iw:
	cN = ad + 1
	if m0&64512 != 55296 {
		ew = cN
		goto bB
	}
	if cN == bv {
		ew = cN
		goto bB
	}
	vL = int32(*(*uint16)(unsafe.Add(a, uint32(bw+cN<<1))))
	if vL&64512 == 56320 {
		goto ix
	}
	m1 = cN
iy:
	ew = m1
bB:
	m2 = 1
	m3 = mY - m2
	if m2 < m3 {
		ad = ew
		mY = m3
		goto iu
	}
	aO = ew
	goto o
iv:
	vK = int32(*(*uint16)(unsafe.Add(a, uint32(bw+ad<<1))))
	m0 = vK
	goto iw
ix:
	m1 = ad + 2
	goto iy
h8:
	bx = ex
	goto by
h9:
	m5 = cO - 2
	goto ia
cW:
	m8 = ey + m7
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = m8
	m9 = base.B2i32(m8 == 0)
	goto cX
aH:
	if m9 != 0 {
		cR = -1
		goto I
	}
	vV = *(*int32)(unsafe.Add(a, uint32(b)))
	vW = *(*int32)(unsafe.Add(a, uint32(vV)+24))
	cQ = m.T0[vW].(func(*base.Module, int32, int32) int32)(m, b, c)
	a = m.M
	vX = m.ExcPending
	if vX != 0 {
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if ez == 0 {
		goto ad
	}
	if cQ < 0 {
		goto ad
	}
	vY = int32(*(*uint16)(unsafe.Add(a, uint32(ez)+8)))
	if uint32(vY) < 32 {
		goto ad
	}
	vZ = *(*int32)(unsafe.Add(a, uint32(ez)+132))
	*(*int32)(unsafe.Add(a, uint32(ez)+132)) = vZ + 1
ad:
	if cQ < 0 {
		cR = cQ
		goto I
	}
	nh = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if nh <= 0 {
		cR = cQ
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = nh - 1
	cR = cQ
	goto I
cY:
	nb = vR
	goto cZ
c0:
	g0 = vS
	goto c1
c2:
	g1 = ae + 10
	goto c3
c4:
	nd = cP + 1
	if nd == g0 {
		aP = N
		goto j
	}
	ne = int32(*(*uint16)(unsafe.Add(a, uint32(g1+nd<<1))))
	if ne&64512 != 56320 {
		aP = N
		goto j
	}
	g2 = N<<10 + ne - 56613888
	goto c5
c6:
	ng = 1
	goto c7
c8:
	v1 = *(*int32)(unsafe.Add(a, uint32(r)+40))
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(v1+int32(uint32(g)>>8)))))
	if ni == 0 {
		D = cS
		goto i
	}
	if int32(1)<<(uint(int32(uint32(g)>>5)&7)%32)&ni == 0 {
		D = cS
		goto i
	}
	goto c9
x:
	g4 = cV
	goto aI
J:
	nk = 0
	nl = aQ & 65535
	wm = int32(*(*uint16)(unsafe.Add(a, uint32(r)+10)))
	if uint32(nl) <= uint32(wm) {
		cV = nk
		goto x
	}
	wn = int32(*(*uint16)(unsafe.Add(a, uint32(r)+12)))
	if nl == wn|1 {
		cV = nk
		goto x
	}
	wo = *(*int32)(unsafe.Add(a, uint32(r)+36))
	wp = int32(*(*uint16)(unsafe.Add(a, uint32(r)+22)))
	nm = int32(*(*uint16)(unsafe.Add(a, uint32(r)+26)))
	if uint32(aQ&65535) < uint32(nm) {
		goto iz
	}
	nn = wp + (aQ - nm)
iA:
	no = wo + nn&65534
	np = int32(*(*uint16)(unsafe.Add(a, uint32(no))))
	nq = int32(uint32(np) >> 8)
	if np&128 == 0 {
		cV = nq
		goto x
	}
	wq = int32(*(*uint8)(unsafe.Add(a, uint32(no-1))))
	cV = wq<<8 | nq
	goto x
da:
	by = *(*int32)(unsafe.Add(a, uint32(r)+32))
	v2 = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if uint32(g) <= 65535 {
		goto iB
	}
	if uint32(g) <= 1114111 {
		goto iC
	}
	v8 = *(*int32)(unsafe.Add(a, uint32(by)+12))
	eA = v8 - 1
ae:
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(v2+eA<<1))))
	v9 = int32(*(*uint16)(unsafe.Add(a, uint32(r)+22)))
	if uint32(cU) < uint32(v9) {
		aQ = cU
		goto J
	}
	if uint32(cU) < 64512 {
		bz = cU
		goto db
	}
	g4 = int32(uint32(cU)>>1) & 255 * 257
	goto aI
iB:
	v3 = *(*int32)(unsafe.Add(a, uint32(by)))
	v4 = int32(*(*uint16)(unsafe.Add(a, uint32(v3+int32(uint32(g)>>5)&134217726))))
	eA = v4 + g&63
	goto ae
iC:
	v5 = *(*int32)(unsafe.Add(a, uint32(by)+16))
	if !(v5 <= g) {
		v7 = Fn26316(m, by, g)
		a = m.M
		eA = v7
		goto ae
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(by)+12))
	eA = v6 - 2
	goto ae
dc:
	bA = *(*int32)(unsafe.Add(a, uint32(r)+32))
	wd = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	we = int32(*(*uint16)(unsafe.Add(a, uint32(r)+24)))
	bB = g + int32(uint32(bz)>>3) - we
	if uint32(bB) <= 65535 {
		goto iD
	}
	if uint32(bB) <= 1114111 {
		goto iE
	}
	wk = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	eB = wk - 1
af:
	wl = int32(*(*uint16)(unsafe.Add(a, uint32(wd+eB<<1))))
	aQ = wl
	goto J
iD:
	wf = *(*int32)(unsafe.Add(a, uint32(bA)))
	wg = int32(*(*uint16)(unsafe.Add(a, uint32(wf+int32(uint32(bB)>>5)&134217726))))
	eB = wg + bB&63
	goto af
iE:
	wh = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	if !(wh <= bB) {
		wj = Fn26316(m, bA, bB)
		a = m.M
		eB = wj
		goto af
	}
	wi = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	eB = wi - 2
	goto af
iz:
	nn = aQ
	goto iA
iF:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	pJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = pJ
	aq = pJ
	goto f
dd:
	s = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ws = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	if g < ws {
		eF = eC
		goto ag
	}
	if uint32(g) <= 65535 {
		goto iG
	}
iH:
	if g&-1024 != 55296 {
		goto iI
	}
	g5 = 1
	wC = int32(*(*uint16)(unsafe.Add(a, uint32(s)+22)))
	if uint32(g5) < uint32(wC) {
		aR = g5
		goto O
	}
	bD = g5
iJ:
	wD = int32(*(*uint16)(unsafe.Add(a, uint32(s)+30)))
	if uint32(wD) <= uint32(bD) {
		cX = 0
		goto B
	}
	wE = int32(*(*uint16)(unsafe.Add(a, uint32(s)+26)))
	if uint32(wE) <= uint32(bD) {
		aR = bD
		goto O
	}
	ns = bD & 6
	if 3 <= uint32(ns) {
		goto iK
	}
	g6 = int32(uint32(ns) >> 1)
bC:
	eF = g6
ag:
	O = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if O == 0 {
		goto bD
	}
	cY = *(*int32)(unsafe.Add(a, uint32(O)+132))
	wT = *(*int32)(unsafe.Add(a, uint32(O)+12))
	nA = int32(*(*int16)(unsafe.Add(a, uint32(O)+8)))
	if nA < 0 {
		goto iL
	}
	nB = nA >> 5
iM:
	if nB <= cY {
		goto bD
	}
	g7 = O + 4
	wU = *(*int32)(unsafe.Add(a, uint32(g7)+8))
	g8 = int32(*(*int16)(unsafe.Add(a, uint32(g7)+4)))
	if g8 < 0 {
		goto iN
	}
	g9 = g8 >> 5
iO:
	if uint32(g9) <= uint32(cY) {
		aS = 65535
		goto q
	}
	wV = *(*int32)(unsafe.Add(a, uint32(g7)+16))
	if g8&2 != 0 {
		goto iP
	}
	ha = wV
iQ:
	nC = ha + cY<<1
	P = int32(*(*uint16)(unsafe.Add(a, uint32(nC))))
	if P&63488 != 55296 {
		aS = P
		goto q
	}
	if P&1024 == 0 {
		goto iR
	}
	if cY <= 0 {
		aS = P
		goto q
	}
	nF = int32(*(*uint16)(unsafe.Add(a, uint32(nC-2))))
	if nF&64512 != 55296 {
		aS = P
		goto q
	}
	aS = P + nF<<10 - 56613888
q:
	hb = aS
iS:
	if uint32(hb) < 65536 {
		goto iT
	}
	nG = 2
iU:
	wW = *(*int32)(unsafe.Add(a, uint32(O)+132))
	*(*int32)(unsafe.Add(a, uint32(O)+132)) = nG + wW
	eH = hb
bE:
	if 0 <= eH {
		t = eH
		goto bF
	}
	w3 = *(*int32)(unsafe.Add(a, uint32(b)+364))
	af = w3
iV:
	nI = 1
	if af == 0 {
		eM = nI
		goto bG
	}
	nJ = int32(*(*uint16)(unsafe.Add(a, uint32(af)+8)))
	if uint32(nJ) < 32 {
		eM = nI
		goto bG
	}
	nK = 0
	c0 = *(*int32)(unsafe.Add(a, uint32(af)+132))
	w4 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	nL = base.I32_extend16_s(nJ)
	if nL < nK {
		goto iW
	}
	nM = nL >> 5
iX:
	if c0 <= nM {
		goto iY
	}
	nN = 1
	n8 = nN
	n9 = c0 - nN
iZ:
	*(*int32)(unsafe.Add(a, uint32(af)+132)) = n9
	eM = n8
bG:
	xB = *(*int32)(unsafe.Add(a, uint32(b)))
	xC = *(*int32)(unsafe.Add(a, uint32(xB)+52))
	m.T0[xC].(func(*base.Module, int32, int32, int32))(m, b, eM, c)
	a = m.M
	xD = m.ExcPending
	if xD != 0 {
		goto a
	}
	oa = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if oa < 0 {
		aq = J
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = eM + oa
	aq = J
	goto f
iG:
	wt = *(*int32)(unsafe.Add(a, uint32(s)+40))
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(wt+int32(uint32(g)>>8)))))
	if nr == 0 {
		eF = eC
		goto ag
	}
	if int32(1)<<(uint(int32(uint32(g)>>5)&7)%32)&nr == 0 {
		eF = eC
		goto ag
	}
	goto iH
B:
	g6 = cX
	goto bC
O:
	nt = 0
	nu = aR & 65535
	wO = int32(*(*uint16)(unsafe.Add(a, uint32(s)+10)))
	if uint32(nu) <= uint32(wO) {
		cX = nt
		goto B
	}
	wP = int32(*(*uint16)(unsafe.Add(a, uint32(s)+12)))
	if nu == wP|1 {
		cX = nt
		goto B
	}
	wQ = *(*int32)(unsafe.Add(a, uint32(s)+36))
	wR = int32(*(*uint16)(unsafe.Add(a, uint32(s)+22)))
	nv = int32(*(*uint16)(unsafe.Add(a, uint32(s)+26)))
	if uint32(aR&65535) < uint32(nv) {
		goto i0
	}
	nw = wR + (aR - nv)
i1:
	nx = wQ + nw&65534
	ny = int32(*(*uint16)(unsafe.Add(a, uint32(nx))))
	nz = int32(uint32(ny) >> 8)
	if ny&128 == 0 {
		cX = nz
		goto B
	}
	wS = int32(*(*uint8)(unsafe.Add(a, uint32(nx-1))))
	cX = wS<<8 | nz
	goto B
iI:
	bC = *(*int32)(unsafe.Add(a, uint32(s)+32))
	wu = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if uint32(g) <= 65535 {
		goto i2
	}
	if uint32(g) <= 1114111 {
		goto i3
	}
	wA = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	eD = wA - 1
ah:
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(wu+eD<<1))))
	wB = int32(*(*uint16)(unsafe.Add(a, uint32(s)+22)))
	if uint32(cW) < uint32(wB) {
		aR = cW
		goto O
	}
	if uint32(cW) < 64512 {
		bD = cW
		goto iJ
	}
	g6 = int32(uint32(cW)>>1) & 255 * 257
	goto bC
i2:
	wv = *(*int32)(unsafe.Add(a, uint32(bC)))
	ww = int32(*(*uint16)(unsafe.Add(a, uint32(wv+int32(uint32(g)>>5)&134217726))))
	eD = ww + g&63
	goto ah
i3:
	wx = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	if !(wx <= g) {
		wz = Fn26316(m, bC, g)
		a = m.M
		eD = wz
		goto ah
	}
	wy = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	eD = wy - 2
	goto ah
iK:
	bE = *(*int32)(unsafe.Add(a, uint32(s)+32))
	wF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	wG = int32(*(*uint16)(unsafe.Add(a, uint32(s)+24)))
	bF = g + int32(uint32(bD)>>3) - wG
	if uint32(bF) <= 65535 {
		goto i4
	}
	if uint32(bF) <= 1114111 {
		goto i5
	}
	wM = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	eE = wM - 1
ai:
	wN = int32(*(*uint16)(unsafe.Add(a, uint32(wF+eE<<1))))
	aR = wN
	goto O
i4:
	wH = *(*int32)(unsafe.Add(a, uint32(bE)))
	wI = int32(*(*uint16)(unsafe.Add(a, uint32(wH+int32(uint32(bF)>>5)&134217726))))
	eE = wI + bF&63
	goto ai
i5:
	wJ = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	if !(wJ <= bF) {
		wL = Fn26316(m, bE, bF)
		a = m.M
		eE = wL
		goto ai
	}
	wK = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	eE = wK - 2
	goto ai
i0:
	nw = aR
	goto i1
i6:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if ah != 0 {
		goto i7
	}
	Q = Fn25405(m, 152)
	a = m.M
	xR = m.ExcPending
	if xR != 0 {
		goto a
	}
	if Q == 0 {
		goto iF
	}
	on = 2
	*(*uint16)(unsafe.Add(a, uint32(Q)+72)) = uint16(on)
	*(*uint16)(unsafe.Add(a, uint32(Q)+8)) = uint16(on)
	*(*int32)(unsafe.Add(a, uint32(Q)+140)) = 0
	*(*int64)(unsafe.Add(a, uint32(Q)+132)) = 0
	oo = 24307284
	*(*int32)(unsafe.Add(a, uint32(Q)+68)) = oo
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = oo
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = Q
	op = Q
i8:
	oq = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = oq
	hy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = hy
	if 2 <= cT {
		goto i9
	}
	c8 = op
	oB = hy
	oC = hy
	oD = oq
ja:
	*(*int32)(unsafe.Add(a, uint32(c8)+148)) = oD
	*(*int32)(unsafe.Add(a, uint32(c8)+144)) = oB
	*(*int32)(unsafe.Add(a, uint32(c8)+140)) = oC
	aU = c8
aj:
	*(*int32)(unsafe.Add(a, uint32(aU)+136)) = 0
	hH = aU + 68
	yh = int32(*(*uint8)(unsafe.Add(a, uint32(hH)+4)))
	if yh&1 != 0 {
		goto jb
	}
jc:
	oE = 0
	yj = *(*int32)(unsafe.Add(a, uint32(aU)+76))
	oF = int32(*(*int16)(unsafe.Add(a, uint32(aU)+72)))
	if oF < oE {
		goto jd
	}
	oG = oF >> 5
je:
	Fn26683(m, hH, oE, oG, g)
	a = m.M
	yk = m.ExcPending
	if yk != 0 {
		goto a
	}
	oH = J
	oI = 2
	hI = eK
	bP = t
	hJ = eF
jf:
	if uint32(int32(uint32(hI&65280)>>8)) <= uint32(hJ&255) {
		goto bH
	}
	if 65536 <= bP {
		goto jg
	}
	oJ = bP
jh:
	ym = Fn26065(m, f, oJ)
	a = m.M
	hK = ym
ji:
	if hK < 2 {
		goto bH
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eV = int32(*(*int16)(unsafe.Add(a, uint32(ak))))
	hL = eV & 65535
	if eV < 0 {
		goto jj
	}
	if uint32(eV) <= 16447 {
		goto jk
	}
	if uint32(eV) <= 32703 {
		goto jl
	}
	yr = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+4)))
	ys = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+2)))
	aV = yr | ys<<16
C:
	hM = 0
	aW = *(*int32)(unsafe.Add(a, uint32(b)+364))
	yt = *(*int32)(unsafe.Add(a, uint32(aW)+76))
	oK = int32(*(*int16)(unsafe.Add(a, uint32(aW)+72)))
	if oK < hM {
		goto jm
	}
	oL = oK >> 5
jn:
	*(*int32)(unsafe.Add(a, uint32(aW)+136)) = oL
	if hK&1 == 0 {
		S = aV
		z = hM
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+144)) = ak
	yu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(aW)+140)) = yu
	yv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(aW)+148)) = yv
	al = aW
	am = aV
	eX = hM
	oN = hJ
jo:
	c9 = *(*int32)(unsafe.Add(a, uint32(al)+132))
	yA = *(*int32)(unsafe.Add(a, uint32(al)+12))
	oO = int32(*(*int16)(unsafe.Add(a, uint32(al)+8)))
	if oO < 0 {
		goto jp
	}
	oP = oO >> 5
jq:
	if c9 < oP {
		goto jr
	}
	yE = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if yE == 0 {
		S = am
		z = eX
		goto r
	}
	yF = *(*int32)(unsafe.Add(a, uint32(b)))
	yG = *(*int32)(unsafe.Add(a, uint32(yF)+24))
	da = m.T0[yG].(func(*base.Module, int32, int32) int32)(m, b, c)
	a = m.M
	yH = m.ExcPending
	if yH != 0 {
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if eY == 0 {
		goto ak
	}
	if da < 0 {
		goto ak
	}
	yI = int32(*(*uint16)(unsafe.Add(a, uint32(eY)+8)))
	if uint32(yI) < 32 {
		goto ak
	}
	yJ = *(*int32)(unsafe.Add(a, uint32(eY)+132))
	*(*int32)(unsafe.Add(a, uint32(eY)+132)) = yJ + 1
ak:
	if da < 0 {
		eZ = da
		goto al
	}
	oV = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if oV <= 0 {
		eZ = da
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = oV - 1
	v = da
js:
	db = eX + 1
	w = *(*int32)(unsafe.Add(a, uint32(d)+24))
	yK = int32(*(*uint16)(unsafe.Add(a, uint32(w)+4)))
	if uint32(v) < uint32(yK) {
		S = am
		z = db
		goto r
	}
	if uint32(v) <= 65535 {
		goto jt
	}
ju:
	if v&-1024 != 55296 {
		goto jv
	}
	hT = 1
	yU = int32(*(*uint16)(unsafe.Add(a, uint32(w)+22)))
	if uint32(hT) < uint32(yU) {
		aY = hT
		goto P
	}
	bR = hT
jw:
	yV = int32(*(*uint16)(unsafe.Add(a, uint32(w)+30)))
	if uint32(yV) <= uint32(bR) {
		dd = 0
		goto D
	}
	yW = int32(*(*uint16)(unsafe.Add(a, uint32(w)+26)))
	if uint32(yW) <= uint32(bR) {
		aY = bR
		goto P
	}
	oX = bR & 6
	if 3 <= uint32(oX) {
		goto jx
	}
	e2 = int32(uint32(oX) >> 1)
bI:
	if 255 < uint32(e2) {
		oH = am
		oI = db
		hI = e2
		bP = v
		hJ = oN
		goto jf
	}
	S = am
	z = db
r:
	an = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if an == 0 {
		fa = z
		goto bJ
	}
	o5 = int32(*(*uint16)(unsafe.Add(a, uint32(an)+8)))
	if uint32(o5) < 32 {
		fa = z
		goto bJ
	}
	bU = an + 4
	de = *(*int32)(unsafe.Add(a, uint32(an)+132))
	zb = *(*int32)(unsafe.Add(a, uint32(an)+12))
	o6 = base.I32_extend16_s(o5)
	if o6 < 0 {
		goto jy
	}
	df = o6 >> 5
jz:
	e3 = de - df
	if 0 < e3 {
		goto jA
	}
	pi = 0
	e7 = pi - z
	zi = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	pj = int32(*(*uint16)(unsafe.Add(a, uint32(bU)+4)))
	pk = base.I32_extend16_s(pj)
	if pk < pi {
		goto jB
	}
	bY = pk >> 5
jC:
	if de < bY {
		goto jD
	}
	hW = bY
jE:
	pl = 0
	if pl <= de {
		goto jF
	}
	dj = pl
jG:
	zj = *(*int32)(unsafe.Add(a, uint32(bU)+16))
	if pj&2 != 0 {
		goto jH
	}
	bZ = zj
jI:
	if 0 < e7 {
		goto jJ
	}
	if e7 == 0 {
		a0 = dj
		goto s
	}
	if dj <= 0 {
		a0 = dj
		goto s
	}
	hX = 0 - e7
	dl = hW
jK:
	ps = 1
	e9 = dl - ps
	zm = int32(*(*uint16)(unsafe.Add(a, uint32(bZ+e9<<(uint(ps)%32)))))
	if zm&64512 != 56320 {
		goto jL
	}
	if uint32(dl) < 2 {
		b0 = e9
		goto bK
	}
	zn = int32(*(*uint16)(unsafe.Add(a, uint32(bZ+dl<<1-4))))
	if zn&64512 == 55296 {
		goto jM
	}
	pt = e9
jN:
	b0 = pt
bK:
	if hX < 2 {
		a0 = b0
		goto s
	}
	if 0 < b0 {
		hX = hX - 1
		dl = b0
		goto jK
	}
	a0 = b0
s:
	hY = 0
	hZ = a0
bL:
	*(*int32)(unsafe.Add(a, uint32(an)+132)) = hZ
	fa = hY
bJ:
	zo = *(*int32)(unsafe.Add(a, uint32(b)))
	zp = *(*int32)(unsafe.Add(a, uint32(zo)+52))
	m.T0[zp].(func(*base.Module, int32, int32, int32))(m, b, fa, c)
	a = m.M
	zq = m.ExcPending
	if zq != 0 {
		goto a
	}
	pu = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if 0 <= pu {
		goto jO
	}
jP:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+364))
	zr = int32(*(*uint16)(unsafe.Add(a, uint32(b1)+8)))
	pv = 0
	zs = *(*int32)(unsafe.Add(a, uint32(b1)+132))
	zt = *(*int32)(unsafe.Add(a, uint32(b1)+136))
	zu = Fn26684(m, b1+4, pv, zs, b1+68, pv, zt)
	a = m.M
	zv = m.ExcPending
	if zv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b1)+132)) = 0
	if 31 < uint32(zr) {
		aq = S
		goto f
	}
	zw = *(*int32)(unsafe.Add(a, uint32(b)+364))
	zx = int32(*(*uint16)(unsafe.Add(a, uint32(zw)+8)))
	if uint32(zx) < 32 {
		aq = S
		goto f
	}
	h0 = S
	h1 = d
	h2 = -1
bM:
	Fn24175(m, b, h1, h2, h0, 1, c)
	a = m.M
	zy = m.ExcPending
	if zy != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+364))
	dm = *(*int32)(unsafe.Add(a, uint32(T)+132))
	zz = *(*int32)(unsafe.Add(a, uint32(T)+12))
	fb = int32(*(*int16)(unsafe.Add(a, uint32(T)+8)))
	if fb < 0 {
		goto jQ
	}
	pw = fb >> 5
jR:
	if pw <= dm {
		goto jS
	}
	h3 = T + 4
	zA = *(*int32)(unsafe.Add(a, uint32(h3)+8))
	h4 = int32(*(*int16)(unsafe.Add(a, uint32(h3)+4)))
	if h4 < 0 {
		goto jT
	}
	h5 = h4 >> 5
jU:
	if uint32(h5) <= uint32(dm) {
		a1 = 65535
		goto t
	}
	zB = *(*int32)(unsafe.Add(a, uint32(h3)+16))
	if h4&2 != 0 {
		goto jV
	}
	h6 = zB
jW:
	px = h6 + dm<<1
	U = int32(*(*uint16)(unsafe.Add(a, uint32(px))))
	if U&63488 != 55296 {
		a1 = U
		goto t
	}
	if U&1024 == 0 {
		goto jX
	}
	if dm <= 0 {
		a1 = U
		goto t
	}
	pA = int32(*(*uint16)(unsafe.Add(a, uint32(px-2))))
	if pA&64512 != 55296 {
		a1 = U
		goto t
	}
	a1 = U + pA<<10 - 56613888
t:
	o = a1
jY:
	if uint32(o) < 65536 {
		goto jZ
	}
	pB = 2
j0:
	zC = *(*int32)(unsafe.Add(a, uint32(T)+132))
	*(*int32)(unsafe.Add(a, uint32(T)+132)) = pB + zC
	zD = *(*int32)(unsafe.Add(a, uint32(b)))
	zE = *(*int32)(unsafe.Add(a, uint32(zD)+56))
	pC = m.T0[zE].(func(*base.Module, int32, int32) int32)(m, b, o)
	a = m.M
	zF = m.ExcPending
	if zF != 0 {
		goto a
	}
	pD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if pC != 192 {
		h0 = pC
		h1 = pD
		h2 = o
		goto bM
	}
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(pE)))
	zG = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	if uint32(o) <= 55295 {
		goto j1
	}
	if uint32(o) <= 65535 {
		goto j2
	}
	if 1114111 < uint32(o) {
		dn = 128
		goto Q
	}
	zL = *(*int32)(unsafe.Add(a, uint32(b2)+32))
	if zL <= o {
		goto j3
	}
	pG = *(*int32)(unsafe.Add(a, uint32(b2)))
	zN = int32(*(*uint16)(unsafe.Add(a, uint32(pG+int32(uint32(o)>>10)&4194302)+uint32(_consts[15]))))
	zO = int32(*(*uint16)(unsafe.Add(a, uint32(pG+int32(uint32(o)>>4)&126+zN<<1))))
	dn = o&31 + zO<<2
Q:
	zP = *(*int32)(unsafe.Add(a, uint32(zG+dn<<2)))
	h0 = zP
	h1 = pE
	h2 = o
	goto bM
am:
	xM = *(*int32)(unsafe.Add(a, uint32(b)))
	xN = *(*int32)(unsafe.Add(a, uint32(xM)+52))
	m.T0[xN].(func(*base.Module, int32, int32, int32))(m, b, eP, c)
	a = m.M
	xO = m.ExcPending
	if xO != 0 {
		goto a
	}
	ol = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if ol < 0 {
		aq = J
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = eP + ol
	aq = J
	goto f
an:
	*(*int32)(unsafe.Add(a, uint32(ag)+132)) = hx
	eP = hw
	goto am
j4:
	xI = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	og = int32(*(*uint16)(unsafe.Add(a, uint32(bK)+4)))
	oh = base.I32_extend16_s(og)
	if oh < 0 {
		goto j5
	}
	hq = oh >> 5
j6:
	if c3 < hq {
		goto j7
	}
	hr = hq
j8:
	oi = 0
	if oi <= c3 {
		goto j9
	}
	hs = oi
ka:
	xJ = *(*int32)(unsafe.Add(a, uint32(bK)+16))
	if og&2 != 0 {
		goto kb
	}
	ht = xJ
kc:
	if hs <= 0 {
		hv = hs
		goto bN
	}
	hu = 2
	c7 = hr
kd:
	oj = 1
	eO = c7 - oj
	xK = int32(*(*uint16)(unsafe.Add(a, uint32(ht+eO<<(uint(oj)%32)))))
	if xK&64512 != 56320 {
		goto ke
	}
	if uint32(c7) < 2 {
		bN = eO
		goto bO
	}
	xL = int32(*(*uint16)(unsafe.Add(a, uint32(ht+c7<<1-4))))
	if xL&64512 == 55296 {
		goto kf
	}
	ok = eO
kg:
	bN = ok
bO:
	if hu < 2 {
		hv = bN
		goto bN
	}
	if 0 < bN {
		hu = hu - 1
		c7 = bN
		goto kd
	}
	hv = bN
bN:
	hw = nZ
	hx = hv
	goto an
kh:
	xE = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	ob = int32(*(*uint16)(unsafe.Add(a, uint32(bK)+4)))
	oc = base.I32_extend16_s(ob)
	if oc < 0 {
		goto ki
	}
	hk = oc >> 5
kj:
	if c4 < hk {
		goto kk
	}
	hl = hk
kl:
	od = 0
	if od <= c4 {
		goto km
	}
	hm = od
kn:
	xF = *(*int32)(unsafe.Add(a, uint32(bK)+16))
	if ob&2 != 0 {
		goto ko
	}
	hn = xF
kp:
	if hm <= 0 {
		hp = hm
		goto bP
	}
	ho = 1
	c6 = hl
kq:
	oe = 1
	eN = c6 - oe
	xG = int32(*(*uint16)(unsafe.Add(a, uint32(hn+eN<<(uint(oe)%32)))))
	if xG&64512 != 56320 {
		goto kr
	}
	if uint32(c6) < 2 {
		bM = eN
		goto bQ
	}
	xH = int32(*(*uint16)(unsafe.Add(a, uint32(hn+c6<<1-4))))
	if xH&64512 == 55296 {
		goto ks
	}
	of = eN
kt:
	bM = of
bQ:
	if ho < 2 {
		hp = bM
		goto bP
	}
	if 0 < bM {
		ho = ho - 1
		c6 = bM
		goto kq
	}
	hp = bM
bP:
	hw = 1
	hx = hp
	goto an
iY:
	hd = af + 4
	xx = *(*int32)(unsafe.Add(a, uint32(hd)+8))
	n3 = int32(*(*uint16)(unsafe.Add(a, uint32(hd)+4)))
	n4 = base.I32_extend16_s(n3)
	if n4 < 0 {
		goto ku
	}
	he = n4 >> 5
kv:
	if c0 < he {
		goto kw
	}
	hf = he
kx:
	n5 = 0
	if n5 <= c0 {
		goto ky
	}
	hg = n5
kz:
	xy = *(*int32)(unsafe.Add(a, uint32(hd)+16))
	if n3&2 != 0 {
		goto kA
	}
	hh = xy
kB:
	if hg <= 0 {
		hj = hg
		goto bR
	}
	hi = 1
	c5 = hf
kC:
	n6 = 1
	eL = c5 - n6
	xz = int32(*(*uint16)(unsafe.Add(a, uint32(hh+eL<<(uint(n6)%32)))))
	if xz&64512 != 56320 {
		goto kD
	}
	if uint32(c5) < 2 {
		bL = eL
		goto bS
	}
	xA = int32(*(*uint16)(unsafe.Add(a, uint32(hh+c5<<1-4))))
	if xA&64512 == 55296 {
		goto kE
	}
	n7 = eL
kF:
	bL = n7
bS:
	if hi < 2 {
		hj = bL
		goto bR
	}
	if 0 < bL {
		hi = hi - 1
		c5 = bL
		goto kC
	}
	hj = bL
bR:
	n8 = nK
	n9 = hj
	goto iZ
bF:
	u = *(*int32)(unsafe.Add(a, uint32(d)+24))
	w5 = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	if uint32(t) < uint32(w5) {
		goto ao
	}
	if uint32(t) <= 65535 {
		goto kG
	}
kH:
	if t&-1024 != 55296 {
		goto kI
	}
	hc = 1
	xf = int32(*(*uint16)(unsafe.Add(a, uint32(u)+22)))
	if uint32(hc) < uint32(xf) {
		aT = hc
		goto R
	}
	bH = hc
kJ:
	xg = int32(*(*uint16)(unsafe.Add(a, uint32(u)+30)))
	if uint32(xg) <= uint32(bH) {
		c2 = 0
		goto E
	}
	xh = int32(*(*uint16)(unsafe.Add(a, uint32(u)+26)))
	if uint32(xh) <= uint32(bH) {
		aT = bH
		goto R
	}
	nP = bH & 6
	if 3 <= uint32(nP) {
		goto kK
	}
	eK = int32(uint32(nP) >> 1)
bT:
	if 255 < uint32(eK) {
		goto i6
	}
ao:
	nX = 2
	ag = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if ag == 0 {
		eP = nX
		goto am
	}
	nY = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+8)))
	if uint32(nY) < 32 {
		eP = nX
		goto am
	}
	nZ = 0
	bK = ag + 4
	c3 = *(*int32)(unsafe.Add(a, uint32(ag)+132))
	xw = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	n0 = base.I32_extend16_s(nY)
	if n0 < nZ {
		goto kL
	}
	c4 = n0 >> 5
kM:
	n1 = c3 - c4
	if n1 <= 0 {
		goto j4
	}
	if n1 == 1 {
		goto kh
	}
	n2 = 2
	hw = n2
	hx = c3 - n2
	goto an
bD:
	wX = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if wX == 0 {
		af = O
		goto iV
	}
	wY = *(*int32)(unsafe.Add(a, uint32(b)))
	wZ = *(*int32)(unsafe.Add(a, uint32(wY)+24))
	cZ = m.T0[wZ].(func(*base.Module, int32, int32) int32)(m, b, c)
	a = m.M
	w0 = m.ExcPending
	if w0 != 0 {
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if eG == 0 {
		goto ap
	}
	if cZ < 0 {
		goto ap
	}
	w1 = int32(*(*uint16)(unsafe.Add(a, uint32(eG)+8)))
	if uint32(w1) < 32 {
		goto ap
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(eG)+132))
	*(*int32)(unsafe.Add(a, uint32(eG)+132)) = w2 + 1
ap:
	if cZ < 0 {
		eH = cZ
		goto bE
	}
	nH = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if nH <= 0 {
		eH = cZ
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = nH - 1
	t = cZ
	goto bF
iL:
	nB = wT
	goto iM
iN:
	g9 = wU
	goto iO
iP:
	ha = O + 10
	goto iQ
iR:
	nD = cY + 1
	if nD == g9 {
		aS = P
		goto q
	}
	nE = int32(*(*uint16)(unsafe.Add(a, uint32(ha+nD<<1))))
	if nE&64512 != 56320 {
		aS = P
		goto q
	}
	hb = P<<10 + nE - 56613888
	goto iS
iT:
	nG = 1
	goto iU
iW:
	nM = w4
	goto iX
kG:
	w6 = *(*int32)(unsafe.Add(a, uint32(u)+40))
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(w6+int32(uint32(t)>>8)))))
	if nO == 0 {
		goto ao
	}
	if int32(1)<<(uint(int32(uint32(t)>>5)&7)%32)&nO == 0 {
		goto ao
	}
	goto kH
E:
	eK = c2
	goto bT
R:
	nQ = 0
	nR = aT & 65535
	xr = int32(*(*uint16)(unsafe.Add(a, uint32(u)+10)))
	if uint32(nR) <= uint32(xr) {
		c2 = nQ
		goto E
	}
	xs = int32(*(*uint16)(unsafe.Add(a, uint32(u)+12)))
	if nR == xs|1 {
		c2 = nQ
		goto E
	}
	xt = *(*int32)(unsafe.Add(a, uint32(u)+36))
	xu = int32(*(*uint16)(unsafe.Add(a, uint32(u)+22)))
	nS = int32(*(*uint16)(unsafe.Add(a, uint32(u)+26)))
	if uint32(aT&65535) < uint32(nS) {
		goto kN
	}
	nT = xu + (aT - nS)
kO:
	nU = xt + nT&65534
	nV = int32(*(*uint16)(unsafe.Add(a, uint32(nU))))
	nW = int32(uint32(nV) >> 8)
	if nV&128 == 0 {
		c2 = nW
		goto E
	}
	xv = int32(*(*uint8)(unsafe.Add(a, uint32(nU-1))))
	c2 = xv<<8 | nW
	goto E
kI:
	bG = *(*int32)(unsafe.Add(a, uint32(u)+32))
	w7 = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	if uint32(t) <= 65535 {
		goto kP
	}
	if uint32(t) <= 1114111 {
		goto kQ
	}
	xd = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	eI = xd - 1
aq:
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(w7+eI<<1))))
	xe = int32(*(*uint16)(unsafe.Add(a, uint32(u)+22)))
	if uint32(c1) < uint32(xe) {
		aT = c1
		goto R
	}
	if uint32(c1) < 64512 {
		bH = c1
		goto kJ
	}
	eK = int32(uint32(c1)>>1) & 255 * 257
	goto bT
kP:
	w8 = *(*int32)(unsafe.Add(a, uint32(bG)))
	w9 = int32(*(*uint16)(unsafe.Add(a, uint32(w8+int32(uint32(t)>>5)&134217726))))
	eI = w9 + t&63
	goto aq
kQ:
	xa = *(*int32)(unsafe.Add(a, uint32(bG)+16))
	if !(xa <= t) {
		xc = Fn26316(m, bG, t)
		a = m.M
		eI = xc
		goto aq
	}
	xb = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	eI = xb - 2
	goto aq
kK:
	bI = *(*int32)(unsafe.Add(a, uint32(u)+32))
	xi = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	xj = int32(*(*uint16)(unsafe.Add(a, uint32(u)+24)))
	bJ = t + int32(uint32(bH)>>3) - xj
	if uint32(bJ) <= 65535 {
		goto kR
	}
	if uint32(bJ) <= 1114111 {
		goto kS
	}
	xp = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	eJ = xp - 1
ar:
	xq = int32(*(*uint16)(unsafe.Add(a, uint32(xi+eJ<<1))))
	aT = xq
	goto R
kR:
	xk = *(*int32)(unsafe.Add(a, uint32(bI)))
	xl = int32(*(*uint16)(unsafe.Add(a, uint32(xk+int32(uint32(bJ)>>5)&134217726))))
	eJ = xl + bJ&63
	goto ar
kS:
	xm = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	if !(xm <= bJ) {
		xo = Fn26316(m, bI, bJ)
		a = m.M
		eJ = xo
		goto ar
	}
	xn = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	eJ = xn - 2
	goto ar
kN:
	nT = aT
	goto kO
kL:
	c4 = xw
	goto kM
ku:
	he = xx
	goto kv
kw:
	hf = c0
	goto kx
ky:
	hg = hf
	goto kz
kA:
	hh = af + 10
	goto kB
kD:
	bL = eL
	goto bS
kE:
	n7 = c5 - 2
	goto kF
ki:
	hk = xE
	goto kj
kk:
	hl = c4
	goto kl
km:
	hm = hl
	goto kn
ko:
	hn = ag + 10
	goto kp
kr:
	bM = eN
	goto bQ
ks:
	of = c6 - 2
	goto kt
j5:
	hq = xI
	goto j6
j7:
	hr = c3
	goto j8
j9:
	hs = hr
	goto ka
kb:
	ht = ag + 10
	goto kc
ke:
	bN = eO
	goto bO
kf:
	ok = c7 - 2
	goto kg
i7:
	xP = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+8)))
	if uint32(xP) <= 31 {
		op = ah
		goto i8
	}
	om = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if om == 0 {
		aU = ah
		goto aj
	}
	xQ = *(*int32)(unsafe.Add(a, uint32(ah)+140))
	if om != xQ {
		aU = ah
		goto aj
	}
	Am = *(*int64)(unsafe.Add(a, uint32(ah)+144))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = Am
	aU = ah
	goto aj
i9:
	xS = *(*int32)(unsafe.Add(a, uint32(b)))
	xT = *(*int32)(unsafe.Add(a, uint32(xS)+52))
	m.T0[xT].(func(*base.Module, int32, int32, int32))(m, b, cT+1, c)
	a = m.M
	xU = m.ExcPending
	if xU != 0 {
		goto a
	}
	xV = *(*int32)(unsafe.Add(a, uint32(b)))
	xW = *(*int32)(unsafe.Add(a, uint32(xV)+24))
	bO = m.T0[xW].(func(*base.Module, int32, int32) int32)(m, b, c)
	a = m.M
	xX = m.ExcPending
	if xX != 0 {
		goto a
	}
	if bO <= 65535 {
		goto kT
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = -1
	eS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hB = eS + 2
	or = int32(uint32(bO)>>10) + 55232
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(eS))))
	if uint32(aj) < 48 {
		goto kU
	}
	if uint32(aj) < 64 {
		goto kV
	}
	if base.I32_extend16_s(aj) < 0 {
		goto S
	}
	hC = aj & 63
	if uint32(aj) < 16448 {
		eT = hB
		goto bU
	}
	if 32704 <= uint32(aj) {
		goto kW
	}
	eT = eS + 4
bU:
	if 47 < uint32(hC) {
		hD = eT
		hE = hC
		goto bV
	}
	os = eT
	ot = hC
kX:
	x0 = Fn26064(m, f, os, ot, or&65535)
	a = m.M
	ow = x0
kY:
	if ow&1 == 0 {
		goto g
	}
bW:
	x2 = Fn26065(m, f, bO&1023|56320)
	a = m.M
g:
	if cT != 2 {
		goto kZ
	}
k0:
	ya = *(*int32)(unsafe.Add(a, uint32(b)))
	yb = *(*int32)(unsafe.Add(a, uint32(ya)+48))
	m.T0[yb].(func(*base.Module, int32, int32, int32))(m, b, 2, c)
	a = m.M
	yc = m.ExcPending
	if yc != 0 {
		goto a
	}
	yd = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ye = *(*int32)(unsafe.Add(a, uint32(f)+8))
	yf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	yg = *(*int32)(unsafe.Add(a, uint32(b)+364))
	c8 = yg
	oB = ye
	oC = yf
	oD = yd
	goto ja
S:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	goto g
bX:
	x3 = int32(*(*uint16)(unsafe.Add(a, uint32(hF))))
	if bO != x3 {
		goto S
	}
	ox = hF + 2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ox
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = hG - 49
	if hG != 48 {
		goto g
	}
	x4 = int32(*(*uint16)(unsafe.Add(a, uint32(ox))))
	if uint32(x4) < 64 {
		goto g
	}
	goto g
kT:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = -1
	eQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hz = eQ + 2
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(eQ))))
	if uint32(ai) < 48 {
		goto k1
	}
	if uint32(ai) < 64 {
		goto k2
	}
	if base.I32_extend16_s(ai) < 0 {
		goto S
	}
	hA = ai & 63
	if uint32(ai) < 16448 {
		eR = hz
		goto bY
	}
	if 32704 <= uint32(ai) {
		goto k3
	}
	eR = eQ + 4
bY:
	if 47 < uint32(hA) {
		hF = eR
		hG = hA
		goto bX
	}
	xZ = Fn26064(m, f, eR, hA, bO)
	a = m.M
	goto g
k1:
	xY = Fn26064(m, f, hz, ai, bO)
	a = m.M
	goto g
k2:
	hF = hz
	hG = ai
	goto bX
k3:
	eR = eQ + 6
	goto bY
bV:
	x1 = int32(*(*uint16)(unsafe.Add(a, uint32(hD))))
	if x1 != or&65535 {
		goto S
	}
	ou = hD + 2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ou
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = hE - 49
	if hE != 48 {
		goto bW
	}
	ov = int32(*(*uint16)(unsafe.Add(a, uint32(ou))))
	if uint32(ov) < 64 {
		goto bW
	}
	ow = int32(uint32(ov)>>15) ^ 3
	goto kY
kU:
	os = hB
	ot = aj
	goto kX
kV:
	hD = hB
	hE = aj
	goto bV
kW:
	eT = eS + 6
	goto bU
kZ:
	oy = cT - 2
k4:
	x5 = *(*int32)(unsafe.Add(a, uint32(b)))
	x6 = *(*int32)(unsafe.Add(a, uint32(x5)+24))
	eU = m.T0[x6].(func(*base.Module, int32, int32) int32)(m, b, c)
	a = m.M
	x7 = m.ExcPending
	if x7 != 0 {
		goto a
	}
	if 65536 <= eU {
		goto k5
	}
	oz = eU
k6:
	x9 = Fn26065(m, f, oz)
	a = m.M
k7:
	oA = oy - 1
	if oA != 0 {
		oy = oA
		goto k4
	}
	goto k0
k5:
	x8 = Fn26065(m, f, (int32(uint32(eU)>>10)+55232)&65535)
	a = m.M
	if x8&1 == 0 {
		goto k7
	}
	oz = eU&1023 | 56320
	goto k6
jb:
	yi = 2
	*(*uint16)(unsafe.Add(a, uint32(hH)+4)) = uint16(yi)
	goto jc
jd:
	oG = yj
	goto je
bH:
	yw = *(*int32)(unsafe.Add(a, uint32(b)+364))
	yx = Fn26658(m, yw+68, bP)
	a = m.M
	yy = m.ExcPending
	if yy != 0 {
		goto a
	}
	hN = *(*int32)(unsafe.Add(a, uint32(b)+364))
	oM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if oM == 0 {
		goto bZ
	}
	yz = *(*int32)(unsafe.Add(a, uint32(hN)+140))
	if oM != yz {
		goto bZ
	}
	An = *(*int64)(unsafe.Add(a, uint32(hN)+144))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = An
bZ:
	al = hN
	am = oH
	eX = oI
	oN = hI
	goto jo
jg:
	yl = Fn26065(m, f, (int32(uint32(bP)>>10)+55232)&65535)
	a = m.M
	if yl&1 == 0 {
		hK = 0
		goto ji
	}
	oJ = bP&1023 | 56320
	goto jh
jj:
	eW = hL & 32767
	if uint32(eW) < 16384 {
		aV = eW
		goto C
	}
	if eW == 32767 {
		yo = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+4)))
		yp = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+2)))
		aV = yo | yp<<16
		goto C
	}
	yn = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+2)))
	aV = yn | eW<<16 - 1073741824
	goto C
jk:
	aV = int32(uint32(hL)>>6) - 1
	goto C
jl:
	yq = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+2)))
	aV = yq | hL<<10&33488896 - 16842752
	goto C
jm:
	oL = yt
	goto jn
al:
	if eZ < 0 {
		S = am
		z = eX
		goto r
	}
	v = eZ
	goto js
jp:
	oP = yA
	goto jq
jr:
	hO = al + 4
	yB = *(*int32)(unsafe.Add(a, uint32(hO)+8))
	hP = int32(*(*int16)(unsafe.Add(a, uint32(hO)+4)))
	if hP < 0 {
		goto k8
	}
	hQ = hP >> 5
k9:
	if uint32(hQ) <= uint32(c9) {
		aX = 65535
		goto u
	}
	yC = *(*int32)(unsafe.Add(a, uint32(hO)+16))
	if hP&2 != 0 {
		goto la
	}
	hR = yC
lb:
	oQ = hR + c9<<1
	R = int32(*(*uint16)(unsafe.Add(a, uint32(oQ))))
	if R&63488 != 55296 {
		aX = R
		goto u
	}
	if R&1024 == 0 {
		goto lc
	}
	if c9 <= 0 {
		aX = R
		goto u
	}
	oT = int32(*(*uint16)(unsafe.Add(a, uint32(oQ-2))))
	if oT&64512 != 55296 {
		aX = R
		goto u
	}
	aX = R + oT<<10 - 56613888
u:
	hS = aX
ld:
	if uint32(hS) < 65536 {
		goto le
	}
	oU = 2
lf:
	yD = *(*int32)(unsafe.Add(a, uint32(al)+132))
	*(*int32)(unsafe.Add(a, uint32(al)+132)) = oU + yD
	eZ = hS
	goto al
k8:
	hQ = yB
	goto k9
la:
	hR = al + 10
	goto lb
lc:
	oR = c9 + 1
	if oR == hQ {
		aX = R
		goto u
	}
	oS = int32(*(*uint16)(unsafe.Add(a, uint32(hR+oR<<1))))
	if oS&64512 != 56320 {
		aX = R
		goto u
	}
	hS = R<<10 + oS - 56613888
	goto ld
le:
	oU = 1
	goto lf
jt:
	yL = *(*int32)(unsafe.Add(a, uint32(w)+40))
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(yL+int32(uint32(v)>>8)))))
	if oW == 0 {
		S = am
		z = db
		goto r
	}
	if int32(1)<<(uint(int32(uint32(v)>>5)&7)%32)&oW == 0 {
		S = am
		z = db
		goto r
	}
	goto ju
D:
	e2 = dd
	goto bI
P:
	oY = 0
	oZ = aY & 65535
	y6 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+10)))
	if uint32(oZ) <= uint32(y6) {
		dd = oY
		goto D
	}
	y7 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+12)))
	if oZ == y7|1 {
		dd = oY
		goto D
	}
	y8 = *(*int32)(unsafe.Add(a, uint32(w)+36))
	y9 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+22)))
	o0 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+26)))
	if uint32(aY&65535) < uint32(o0) {
		goto lg
	}
	o1 = y9 + (aY - o0)
lh:
	o2 = y8 + o1&65534
	o3 = int32(*(*uint16)(unsafe.Add(a, uint32(o2))))
	o4 = int32(uint32(o3) >> 8)
	if o3&128 == 0 {
		dd = o4
		goto D
	}
	za = int32(*(*uint8)(unsafe.Add(a, uint32(o2-1))))
	dd = za<<8 | o4
	goto D
jv:
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+32))
	yM = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	if uint32(v) <= 65535 {
		goto li
	}
	if uint32(v) <= 1114111 {
		goto lj
	}
	yS = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	e0 = yS - 1
as:
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(yM+e0<<1))))
	yT = int32(*(*uint16)(unsafe.Add(a, uint32(w)+22)))
	if uint32(dc) < uint32(yT) {
		aY = dc
		goto P
	}
	if uint32(dc) < 64512 {
		bR = dc
		goto jw
	}
	e2 = int32(uint32(dc)>>1) & 255 * 257
	goto bI
li:
	yN = *(*int32)(unsafe.Add(a, uint32(bQ)))
	yO = int32(*(*uint16)(unsafe.Add(a, uint32(yN+int32(uint32(v)>>5)&134217726))))
	e0 = yO + v&63
	goto as
lj:
	yP = *(*int32)(unsafe.Add(a, uint32(bQ)+16))
	if !(yP <= v) {
		yR = Fn26316(m, bQ, v)
		a = m.M
		e0 = yR
		goto as
	}
	yQ = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	e0 = yQ - 2
	goto as
jx:
	bS = *(*int32)(unsafe.Add(a, uint32(w)+32))
	yX = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	yY = int32(*(*uint16)(unsafe.Add(a, uint32(w)+24)))
	bT = v + int32(uint32(bR)>>3) - yY
	if uint32(bT) <= 65535 {
		goto lk
	}
	if uint32(bT) <= 1114111 {
		goto ll
	}
	y4 = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	e1 = y4 - 1
at:
	y5 = int32(*(*uint16)(unsafe.Add(a, uint32(yX+e1<<1))))
	aY = y5
	goto P
lk:
	yZ = *(*int32)(unsafe.Add(a, uint32(bS)))
	y0 = int32(*(*uint16)(unsafe.Add(a, uint32(yZ+int32(uint32(bT)>>5)&134217726))))
	e1 = y0 + bT&63
	goto at
ll:
	y1 = *(*int32)(unsafe.Add(a, uint32(bS)+16))
	if !(y1 <= bT) {
		y3 = Fn26316(m, bS, bT)
		a = m.M
		e1 = y3
		goto at
	}
	y2 = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	e1 = y2 - 2
	goto at
lg:
	o1 = aY
	goto lh
jy:
	df = zb
	goto jz
jA:
	if z <= e3 {
		goto lm
	}
	e4 = e3 - z
	zc = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	o7 = int32(*(*uint16)(unsafe.Add(a, uint32(bU)+4)))
	o8 = base.I32_extend16_s(o7)
	if o8 < 0 {
		goto ln
	}
	bV = o8 >> 5
lo:
	if df < bV {
		goto lp
	}
	hU = bV
lq:
	o9 = 0
	if o9 <= df {
		goto lr
	}
	dg = o9
ls:
	zd = *(*int32)(unsafe.Add(a, uint32(bU)+16))
	if o7&2 != 0 {
		goto lt
	}
	bW = zd
lu:
	if 0 < e4 {
		goto lv
	}
	if e4 == 0 {
		aZ = dg
		goto v
	}
	if dg <= 0 {
		aZ = dg
		goto v
	}
	hV = 0 - e4
	di = hU
lw:
	pg = 1
	e6 = di - pg
	zg = int32(*(*uint16)(unsafe.Add(a, uint32(bW+e6<<(uint(pg)%32)))))
	if zg&64512 != 56320 {
		goto lx
	}
	if uint32(di) < 2 {
		bX = e6
		goto b0
	}
	zh = int32(*(*uint16)(unsafe.Add(a, uint32(bW+di<<1-4))))
	if zh&64512 == 55296 {
		goto ly
	}
	ph = e6
lz:
	bX = ph
b0:
	if hV < 2 {
		aZ = bX
		goto v
	}
	if 0 < bX {
		hV = hV - 1
		di = bX
		goto lw
	}
	aZ = bX
v:
	hY = e3
	hZ = aZ
	goto bL
lm:
	hY = z
	hZ = de - z
	goto bL
ln:
	bV = zc
	goto lo
lp:
	hU = df
	goto lq
lr:
	dg = hU
	goto ls
lt:
	bW = an + 10
	goto lu
lv:
	ao = dg
	pa = e4 + 1
lA:
	if ao < bV {
		goto lB
	}
	if 0 <= bV {
		aZ = ao
		goto v
	}
	pb = int32(*(*uint16)(unsafe.Add(a, uint32(bW+ao<<1))))
	if pb == 0 {
		aZ = ao
		goto v
	}
	pc = pb
lC:
	dh = ao + 1
	if pc&64512 != 55296 {
		e5 = dh
		goto b1
	}
	if dh == bV {
		e5 = dh
		goto b1
	}
	zf = int32(*(*uint16)(unsafe.Add(a, uint32(bW+dh<<1))))
	if zf&64512 == 56320 {
		goto lD
	}
	pd = dh
lE:
	e5 = pd
b1:
	pe = 1
	pf = pa - pe
	if pe < pf {
		ao = e5
		pa = pf
		goto lA
	}
	aZ = e5
	goto v
lB:
	ze = int32(*(*uint16)(unsafe.Add(a, uint32(bW+ao<<1))))
	pc = ze
	goto lC
lD:
	pd = ao + 2
	goto lE
lx:
	bX = e6
	goto b0
ly:
	ph = di - 2
	goto lz
jB:
	bY = zi
	goto jC
jD:
	hW = de
	goto jE
jF:
	dj = hW
	goto jG
jH:
	bZ = an + 10
	goto jI
jJ:
	ap = dj
	pm = e7 + 1
lF:
	if ap < bY {
		goto lG
	}
	if 0 <= bY {
		a0 = ap
		goto s
	}
	pn = int32(*(*uint16)(unsafe.Add(a, uint32(bZ+ap<<1))))
	if pn == 0 {
		a0 = ap
		goto s
	}
	po = pn
lH:
	dk = ap + 1
	if po&64512 != 55296 {
		e8 = dk
		goto b2
	}
	if dk == bY {
		e8 = dk
		goto b2
	}
	zl = int32(*(*uint16)(unsafe.Add(a, uint32(bZ+dk<<1))))
	if zl&64512 == 56320 {
		goto lI
	}
	pp = dk
lJ:
	e8 = pp
b2:
	pq = 1
	pr = pm - pq
	if pq < pr {
		ap = e8
		pm = pr
		goto lF
	}
	a0 = e8
	goto s
lG:
	zk = int32(*(*uint16)(unsafe.Add(a, uint32(bZ+ap<<1))))
	po = zk
	goto lH
lI:
	pp = ap + 2
	goto lJ
jL:
	b0 = e9
	goto bK
jM:
	pt = dl - 2
	goto jN
jO:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fa + pu
	goto jP
jS:
	*(*int32)(unsafe.Add(a, uint32(T)+132)) = 0
	if fb&1 != 0 {
		goto lK
	}
	pH = fb & 30
lL:
	*(*uint16)(unsafe.Add(a, uint32(T)+8)) = uint16(pH)
	pI = 1
	goto de
jQ:
	pw = zz
	goto jR
jT:
	h5 = zA
	goto jU
jV:
	h6 = T + 10
	goto jW
jX:
	py = dm + 1
	if py == h5 {
		a1 = U
		goto t
	}
	pz = int32(*(*uint16)(unsafe.Add(a, uint32(h6+py<<1))))
	if pz&64512 != 56320 {
		a1 = U
		goto t
	}
	o = U<<10 + pz - 56613888
	goto jY
jZ:
	pB = 1
	goto j0
j1:
	zH = *(*int32)(unsafe.Add(a, uint32(b2)))
	zI = int32(*(*uint16)(unsafe.Add(a, uint32(zH+int32(uint32(o)>>4)&268435454))))
	dn = o&31 + zI<<2
	goto Q
j2:
	zJ = *(*int32)(unsafe.Add(a, uint32(b2)))
	if uint32(o) < 56320 {
		goto lM
	}
	pF = 0
lN:
	zK = int32(*(*uint16)(unsafe.Add(a, uint32(zJ+pF+int32(uint32(o)>>4)&268435454))))
	dn = o&31 + zK<<2
	goto Q
lM:
	pF = 640
	goto lN
j3:
	zM = *(*int32)(unsafe.Add(a, uint32(b2)+36))
	dn = zM
	goto Q
lK:
	pH = 2
	goto lL
hI:
	dp = zQ
	goto hJ
hK:
	if D <= fc {
		goto lO
	}
	fd = fc - D
	zR = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	pM = int32(*(*uint16)(unsafe.Add(a, uint32(b3)+4)))
	pN = base.I32_extend16_s(pM)
	if pN < 0 {
		goto lP
	}
	b4 = pN >> 5
lQ:
	if dp < b4 {
		goto lR
	}
	h7 = b4
lS:
	pO = 0
	if pO <= dp {
		goto lT
	}
	dq = pO
lU:
	zS = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	if pM&2 != 0 {
		goto lV
	}
	b5 = zS
lW:
	if 0 < fd {
		goto lX
	}
	if fd == 0 {
		a2 = dq
		goto w
	}
	if dq <= 0 {
		a2 = dq
		goto w
	}
	h8 = 0 - fd
	ds = h7
lY:
	pV = 1
	ff = ds - pV
	zV = int32(*(*uint16)(unsafe.Add(a, uint32(b5+ff<<(uint(pV)%32)))))
	if zV&64512 != 56320 {
		goto lZ
	}
	if uint32(ds) < 2 {
		b6 = ff
		goto b3
	}
	zW = int32(*(*uint16)(unsafe.Add(a, uint32(b5+ds<<1-4))))
	if zW&64512 == 55296 {
		goto l0
	}
	pW = ff
l1:
	b6 = pW
b3:
	if h8 < 2 {
		a2 = b6
		goto w
	}
	if 0 < b6 {
		h8 = h8 - 1
		ds = b6
		goto lY
	}
	a2 = b6
w:
	ib = fc
	ic = a2
	goto bx
lO:
	ib = D
	ic = do - D
	goto bx
lP:
	b4 = zR
	goto lQ
lR:
	h7 = dp
	goto lS
lT:
	dq = h7
	goto lU
lV:
	b5 = ar + 10
	goto lW
lX:
	as = dq
	pP = fd + 1
l2:
	if as < b4 {
		goto l3
	}
	if 0 <= b4 {
		a2 = as
		goto w
	}
	pQ = int32(*(*uint16)(unsafe.Add(a, uint32(b5+as<<1))))
	if pQ == 0 {
		a2 = as
		goto w
	}
	pR = pQ
l4:
	dr = as + 1
	if pR&64512 != 55296 {
		fe = dr
		goto b4
	}
	if dr == b4 {
		fe = dr
		goto b4
	}
	zU = int32(*(*uint16)(unsafe.Add(a, uint32(b5+dr<<1))))
	if zU&64512 == 56320 {
		goto l5
	}
	pS = dr
l6:
	fe = pS
b4:
	pT = 1
	pU = pP - pT
	if pT < pU {
		as = fe
		pP = pU
		goto l2
	}
	a2 = fe
	goto w
l3:
	zT = int32(*(*uint16)(unsafe.Add(a, uint32(b5+as<<1))))
	pR = zT
	goto l4
l5:
	pS = as + 2
	goto l6
lZ:
	b6 = ff
	goto b3
l0:
	pW = ds - 2
	goto l1
hL:
	b7 = zX
	goto hM
hN:
	h9 = do
	goto hO
hP:
	dt = h9
	goto hQ
hR:
	b8 = ar + 10
	goto hS
hT:
	at = dt
	p1 = fg + 1
l7:
	if at < b7 {
		goto l8
	}
	if 0 <= b7 {
		a3 = at
		goto n
	}
	p2 = int32(*(*uint16)(unsafe.Add(a, uint32(b8+at<<1))))
	if p2 == 0 {
		a3 = at
		goto n
	}
	p3 = p2
l9:
	du = at + 1
	if p3&64512 != 55296 {
		fh = du
		goto b5
	}
	if du == b7 {
		fh = du
		goto b5
	}
	z0 = int32(*(*uint16)(unsafe.Add(a, uint32(b8+du<<1))))
	if z0&64512 == 56320 {
		goto ma
	}
	p4 = du
mb:
	fh = p4
b5:
	p5 = 1
	p6 = p1 - p5
	if p5 < p6 {
		at = fh
		p1 = p6
		goto l7
	}
	a3 = fh
	goto n
l8:
	zZ = int32(*(*uint16)(unsafe.Add(a, uint32(b8+at<<1))))
	p3 = zZ
	goto l9
ma:
	p4 = at + 2
	goto mb
hV:
	b9 = fi
	goto bw
hW:
	p8 = dv - 2
	goto hX
hs:
	z9 = Fn26065(m, qa, (int32(uint32(au)>>10)+55232)&65535)
	a = m.M
	if z9&1 == 0 {
		qc = 0
		goto hu
	}
	qb = au&1023 | 56320
	goto ht
cn:
	qf = 2
	goto co
cp:
	ig = a5
	goto cq
cr:
	qi = ig
	goto cs
ct:
	base.MemoryCopy(m, ie, qg, qj)
	goto cu
cv:
	Fn25407(m, qg)
	a = m.M
	Ag = m.ExcPending
	if Ag != 0 {
		goto a
	}
	goto aw
	goto aw
}
func Fn26483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, s2, d, s3, s4, s5, s6, jn, eW, jo, eX, bc, jp, s7, s8, s9 int32
	var jq, ta, eY, eZ, tb, jr, tc, td, te, b8, js, tf, jt, tg, th, ti int32
	var tj, ju, e0, jv, e1, bd, jw, tk, tl, tm, jx, tn, e2, e3, to, jy int32
	var tp, tq, tr, b9, jz, ts, jA, tt, W, w, jB, tu, tv, tw, tx, ty int32
	var e4, j, ca, jC, tz, tA, cb, e5, e6, jD, tB, p, tC, tD, tE, tF int32
	var tG, tH, tI, tJ, tK, tL, tM, tN, tO, tP, tQ, tR, jE, be, jF, jG int32
	var aB, bf, e7, tS, aC, e8, jH, cc, cd, e9, jI, ce, fa, bg, N, bh int32
	var fb, fc, tT, tU, tV, tW, fd, tX, fe, tY, jJ, jK, bi, jL, bj, bk int32
	var s, jM, jN, ff, tZ, X, cf, jO, cg, ch, fg, t0, t1, jP, fh, jQ int32
	var fi, ci, t2, fj, jR, t3, fk, jS, t4, jT, t5, t6, Y, fl, t7, bl int32
	var fm, cj, t8, jU, jV, t9, jW, jX, jY, jZ, ua, fn, ak, j0, ck, ub int32
	var uc, cl, j1, cm, j2, aD, bm, aE, j3, cn, co, cp, cq, ud, bn, ue int32
	var bo, uf, bp, ug, fo, j4, j5, j6, cr, fp, fq, j7, j8, fr, bq, fs int32
	var j9, ka, cs, uh, kb, ft, kc, kd, br, ke, kf, aF, bs, aG, kg, ct int32
	var cu, cv, cw, ui, bt, uj, bu, uk, bv, ul, fu, kh, ki, kj, cx, fv int32
	var fw, kk, kl, fx, bw, fy, km, kn, cy, um, ko, fz, kp, kq, cz, fA int32
	var kr, un, ks, i, kt, h, uo, bx, ku, cA, kv, aH, by, aI, kw, cB int32
	var cC, cD, cE, up, bz, uq, bA, ur, bB, us, fB, kx, ky, kz, cF, fC int32
	var fD, kA, kB, fE, bC, fF, kC, kD, cG, ut, kE, fG, kF, kG, fH, uu int32
	var cH, kH, uv, kI, kJ, kK, Z, cI, cJ, uw, fI, bD, ux, fJ, kL, fK int32
	var bE, fL, cK, kM, uy, fM, fN, kN, kO, uz, fO, kP, uA, kQ, kR, kS int32
	var uB, cL, kT, kU, fP, cM, fQ, fR, kV, uC, uD, kW, kX, kY, fS, kZ int32
	var k0, cN, uE, k1, uF, k2, uG, k3, uH, fT, k4, k5, fU, k6, k7, al int32
	var fV, k8, k9, la, lb, cO, O, g, lc, ld, le, lf, cP, uI, fW, uJ int32
	var fX, lg, fY, lh, fZ, bF, f0, cQ, li, uK, f1, f2, lj, lk, uL, f3 int32
	var ll, uM, lm, ln, lo, uN, cR, lp, lq, f4, cS, f5, f6, lr, uO, uP int32
	var ls, lt, lu, f7, lv, lw, cT, n, aJ, P, aa, f8, cU, cV, f9, uQ int32
	var lx, ga, l, ly, lz, ab, lA, lB, lC, lD, gb, lE, lF, uR, cW, lG int32
	var gc, gd, lH, lI, cX, uS, ge, lJ, gf, lK, lL, lM, lN, cY, uT, lO int32
	var gg, uU, cZ, c0, lP, lQ, gh, lR, c1, c2, lS, uV, uW, uX, lT, uY int32
	var lU, lV, lW, lX, lY, lZ, gi, l4, uZ, gj, l5, l6, u0, c3, l7, gk int32
	var gl, gm, gn, l8, u1, u2, l9, ma, mb, gp, mc, md, me, mf, u3, u4 int32
	var mg, gq, u5, mh, c4, gr, gs, gt, mi, u6, u7, mj, mk, ml, ac, c5 int32
	var mm, gu, gv, mn, u8, mo, mp, c6, gw, mq, aK, aL, mr, ms, u9, c7 int32
	var va, mt, vb, mu, vc, mv, mw, mx, c8, my, mz, gx, mA, gy, bG, gz int32
	var c9, mB, vd, gA, gB, mC, mD, ve, gC, mE, vf, mF, mG, mH, vg, da int32
	var mI, mJ, gD, db, gE, gF, mK, vh, vi, mL, mM, mN, gG, mO, mP, dc int32
	var mQ, gH, vj, Q, dd, mR, aM, gI, gJ, mS, aN, aO, vk, gK, gL, vl int32
	var mT, gM, mU, aP, aQ, mV, gN, gO, gP, vm, mW, am, mX, mY, gQ, mZ int32
	var m0, m1, gR, m2, m3, m4, de, aR, m5, m6, gS, m7, m8, df, m9, na int32
	var gT, nb, gU, bH, gV, dg, nc, vn, gW, gX, nd, ne, vo, gY, nf, vp int32
	var ng, nh, ni, vq, dh, nj, nk, gZ, di, g0, g1, nl, vr, vs, nm, nn int32
	var no, g2, np, nq, dj, aS, nr, e, A, B, q, b, C, g3, ns, bI int32
	var t, D, g4, vt, vu, vv, vw, nt, nu, vx, nv, nw, bJ, vy, vz, aT int32
	var g5, bK, dk, bL, vA, vB, g6, nx, ny, bM, nz, nA, nB, g7, dl, g8 int32
	var dm, nC, nD, vC, dn, g9, nE, nF, vD, ha, nG, vE, nH, nI, nJ, vF int32
	var do, nK, nL, hb, dp, hc, hd, nM, vG, vH, nN, nO, nP, he, nQ, nR int32
	var dq, hf, vI, bN, bO, vJ, nS, vK, bP, an, aU, aV, bQ, dr, nT, hg int32
	var nU, nV, ds, nW, nX, nY, nZ, dt, n0, n1, n2, vL, n3, n4, vM, du int32
	var n5, hh, dv, vN, vO, vP, hi, vQ, vR, hj, n6, hk, n7, hl, aW, hm int32
	var dw, vS, vT, vU, vV, vW, vX, vY, vZ, n8, n9, oa, ob, oc, od, v0 int32
	var v1, aX, bR, aY, oe, of, bS, og, oh, k, E, hn, v2, oi, v3, oj int32
	var ok, ol, x, bT, ao, v4, om, ho, v5, hp, F, on, dx, dy, ap, v6 int32
	var hq, dz, v7, oo, aq, hr, dA, op, hs, ht, hu, oq, or, f, ar, hv int32
	var aZ, a0, os, ot, v8, v9, wa, ou, wb, ad, ov, G, hw, ow, R, ox int32
	var oy, hx, oz, oA, dB, oB, dC, oC, oD, hy, oE, oF, oG, oH, oI, wc int32
	var oJ, a1, wd, hz, oK, oL, we, hA, oM, wf, dD, oN, hB, dE, hC, hD int32
	var oO, wg, wh, oP, oQ, oR, hE, oS, oT, dF, wi, oU, hF, hG, hH, as int32
	var dG, oV, wj, wk, oW, dH, oX, wl, wm, oY, oZ, o0, o1, o2, o3, bU int32
	var ae, dI, o4, dJ, wn, o5, dK, hI, hJ, a2, a3, o6, o7, wo, o8, wp int32
	var dL, wq, o9, wr, pa, pb, pc, hK, a4, dM, pd, pe, dN, pf, pg, hL int32
	var dO, hM, dP, ph, pi, ws, dQ, hN, pj, pk, wt, hO, pl, wu, pm, pn int32
	var po, wv, dR, pp, pq, hP, dS, hQ, hR, pr, ww, wx, ps, pt, pu, hS int32
	var pv, pw, dT, hT, px, py, dU, pz, pA, hU, dV, hV, dW, pB, pC, wy int32
	var dX, hW, pD, pE, wz, hX, pF, wA, pG, pH, pI, wB, dY, pJ, pK, hY int32
	var dZ, hZ, h0, pL, wC, wD, pM, pN, pO, h1, pP, pQ, d0, pR, pS, d1 int32
	var d2, d3, wE, af, d4, pT, h2, d5, wF, wG, wH, h3, pU, wI, wJ, h4 int32
	var pV, h5, pW, h6, a5, h7, wK, d6, wL, wM, wN, wO, wP, wQ, wR, pX int32
	var pY, pZ, at, h8, p0, h9, ia, p1, wS, wT, p2, p3, p4, p5, p6, ib int32
	var ic, p7, wU, wV, p8, p9, qa, id, ie, d7, au, d8, ig, ih, qb, wW int32
	var qc, d9, ii, a6, a7, qd, qe, wX, ea, wY, qf, wZ, w0, qg, qh, a8 int32
	var eb, qi, qj, ec, qk, ql, ij, ed, ik, ee, qm, qn, w1, ef, il, qo int32
	var qp, w2, im, qq, w3, qr, qs, qt, w4, eg, qu, qv, in, eh, io, ip int32
	var qw, w5, w6, qx, qy, qz, iq, qA, qB, ei, ir, qC, qD, ej, qE, qF int32
	var is, ek, it, el, qG, qH, w7, em, iu, qI, qJ, w8, iv, qK, w9, qL int32
	var qM, qN, xa, en, qO, qP, iw, eo, ix, iy, qQ, xb, xc, qR, qS, qT int32
	var iz, qU, qV, ep, ag, av, aw, iA, eq, qW, qX, qY, qZ, q0, q1, q2 int32
	var q3, iB, q4, q5, q6, q7, q8, er, bV, q9, xd, S, y, ah, bW, iC int32
	var es, iD, xe, et, ra, iE, eu, xf, xg, xh, iF, rb, xi, xj, iG, rc int32
	var iH, rd, re, ev, ew, xk, ex, xl, rf, xm, xn, rg, xo, xp, rh, xq int32
	var xr, ri, rj, rk, rl, bX, iI, iJ, rm, xs, xt, rn, ro, rp, iK, iL int32
	var H, iM, bY, iN, iO, iP, rq, xu, xv, rr, rs, rt, ru, ey, rv, ez int32
	var rw, rx, ry, rz, iQ, rA, rB, eA, rC, rD, iR, eB, iS, eC, rE, rF int32
	var xw, eD, iT, rG, rH, xx, iU, rI, xy, rJ, rK, rL, xz, eE, rM, rN int32
	var iV, eF, iW, iX, rO, xA, xB, rP, rQ, rR, iY, rS, rT, eG, xC, rU int32
	var iZ, i0, i1, rV, rW, bZ, eH, eI, eJ, eK, eL, eM, eN, eO, eP, xD int32
	var c, ax, z, ai, T, r, ay, az, U, xE, xF, xG, i2, xH, rX, b0 int32
	var rY, i3, eQ, xI, eR, rZ, i4, xJ, xK, r0, r1, xL, xM, r2, i5, r3 int32
	var i6, r4, eS, i7, r5, r6, xN, xO, xP, i8, r7, xQ, r8, b1, b2, r9 int32
	var i9, sa, xR, xS, xT, sb, sc, xU, xV, xW, eT, sd, se, sf, sg, sh int32
	var xX, ja, si, sj, xY, sk, xZ, x0, b3, aj, jb, o, x1, sl, sm, x2 int32
	var x3, u, jc, x4, x5, x6, x7, aA, sn, so, sp, a9, ba, sq, x8, x9 int32
	var sr, ya, yb, jd, ss, st, su, je, jf, sv, yc, sw, sx, yd, bb, jg int32
	var b4, b5, sy, jh, ji, sz, ye, sA, sB, sC, sD, sE, sF, I, J, sG int32
	var yf, sH, yg, eU, yh, sI, yi, sJ, yj, yk, yl, ym, sK, sL, sM, sN int32
	var jj, jk, yn, sO, sP, sQ, sR, sS, sT, sU, sV, K, L, yo, sW, yp int32
	var eV, yq, yr, ys, yt, yu, yv, sX, sY, yw, yx, V, sZ, s0, s1, yy int32
	var yz, b6, b7 int32
	var jl, jm int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = tZ, ud, ue, uf, ug, uh, ui, uj, uk, ul, um, up, uq, ur, us, ut
	_, _, _, _, _ = uv, uF, uG, uH, v3
	v = 0
	s2 = m.G0
	d = s2 - 7360
	m.G0 = d
	s3 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if v < s3 {
		b6 = v
		b7 = d
		goto j
	}
	if base.B2i32(uint32(l2) < 3)&base.B2i32(uint32(l1) <= 1) == 0 {
		goto aJ
	}
	switch l2 {
	case 0:
		goto aK
	default:
	case 2:
		goto aL
	}
k:
	if l1 != 0 {
		goto aM
	}
	W = 65536
aN:
	w = int32(uint32(W) >> 4)
	jB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if jB <= 1114111 {
		e4 = l0 + 44
		goto A
	}
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[16]))))
	if tu == 0 {
		goto aO
	}
	tw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	tx = *(*int32)(unsafe.Add(a, uint32(l0)))
	ty = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[17])))
	e4 = tw + ty<<2 + 60
A:
	j = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j
	ca = jB >> 4
	if ca <= 0 {
		aB = j
		bf = v
		goto B
	}
	jC = 4
	tz = *(*int32)(unsafe.Add(a, uint32(l0)))
	tA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cb = ca
	e5 = tz + ca<<2 - jC
	e6 = ca<<(uint(jC)%32) + 496
aP:
	jD = *(*int32)(unsafe.Add(a, uint32(e5)))
	tB = int32(*(*uint8)(unsafe.Add(a, uint32(cb+(l0+51)))))
	if tB != 0 {
		goto aQ
	}
	if jD != j {
		goto b
	}
aR:
	jE = 1
	if uint32(jE) < uint32(cb) {
		cb = cb - jE
		e5 = e5 - 4
		e6 = e6 - 16
		goto aP
	}
	aB = j
	bf = v
B:
	e7 = int32(uint32(bf) >> 4)
	if uint32(e7) < uint32(w) {
		goto aS
	}
aT:
	ce = W
	fa = bf
aU:
	bg = l0 + 44
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ce
	N = l0 + 52
	bh = 0
	fb = d + 416
aV:
	if uint32(ce) <= uint32(bh) {
		fe = bg
		goto C
	}
	fc = int32(uint32(bh) >> 4)
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(N+fc))))
	if tT == 0 {
		goto aW
	}
	tV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	tW = *(*int32)(unsafe.Add(a, uint32(l0)))
	fd = 2
	tX = *(*int32)(unsafe.Add(a, uint32(tW+fc<<(uint(fd)%32))))
	fe = tV + tX<<(uint(fd)%32) + bh&15<<(uint(fd)%32)
C:
	tY = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = tY
	jJ = bh + 1
	if jJ != 128 {
		bh = jJ
		fb = fb + 4
		goto aV
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = -4294967296
	jK = 4
	bi = d + 288
	jL = d + 300
	bj = d + 32
	bk = d + 160
	s = 0
	jM = jK
	jN = 64
	ff = 148
aX:
	tZ = base.B2i32(s == w)
	if s == w {
		goto aY
	}
	X = jM
aZ:
	if s == w {
		goto a0
	}
	cf = jN
a1:
	jO = *(*int32)(unsafe.Add(a, uint32(l0)))
	cg = jO + s<<2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	fg = s + N
	t0 = int32(*(*uint8)(unsafe.Add(a, uint32(fg))))
	if t0 == 1 {
		goto a2
	}
	if uint32(X) < 2 {
		Y = ch
		goto p
	}
	fk = cg + 4
	jS = s + 1
a3:
	t4 = *(*int32)(unsafe.Add(a, uint32(fk)))
	if ch == t4 {
		goto a4
	}
	t5 = Fn26482(m, l0, s)
	a = m.M
	t6 = m.ExcPending
	if t6 != 0 {
		goto a
	}
	if 0 <= t5 {
		goto l
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	V = l0
	sZ = d
a5:
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = -1
	*(*int64)(unsafe.Add(a, uint32(V)+20)) = -4294967296
	s0 = 0
	*(*int32)(unsafe.Add(a, uint32(V)+40)) = s0
	s1 = *(*int32)(unsafe.Add(a, uint32(V)+28))
	*(*int32)(unsafe.Add(a, uint32(V)+44)) = s1
	*(*int32)(unsafe.Add(a, uint32(V)+32)) = s1
	yy = *(*int32)(unsafe.Add(a, uint32(V)+48))
	Fn25407(m, yy)
	a = m.M
	yz = m.ExcPending
	if yz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(V)+48)) = 0
	b6 = s0
	b7 = sZ
j:
	m.G0 = b7 + 7360
	return b6
aJ:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	b6 = v
	b7 = d
	goto j
aL:
	th = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = th
	ti = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ti
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = tj
	ju = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e0 = ju >> 4
	if e0 <= 0 {
		goto q
	}
	jv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e0 != 1 {
		goto a6
	}
	e3 = v
a7:
	to = int32(*(*uint8)(unsafe.Add(a, uint32(l0+52+e3))))
	if to != 0 {
		goto q
	}
	jy = jv + e3<<2
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(jy))))
	*(*int32)(unsafe.Add(a, uint32(jy))) = tp
q:
	tq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if tq <= 0 {
		goto k
	}
	tr = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b9 = tr
	jz = 0
a8:
	ts = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ts
	jA = jz + 1
	tt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if jA < tt {
		b9 = b9 + 4
		jz = jA
		goto a8
	}
	goto k
aK:
	s4 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = s4
	s5 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+36)))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = s5
	s6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+44)))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = s6
	jn = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	eW = jn >> 4
	if eW <= 0 {
		goto r
	}
	jo = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eW != 1 {
		goto a9
	}
	eZ = v
ba:
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(l0+52+eZ))))
	if tb != 0 {
		goto r
	}
	jr = jo + eZ<<2
	tc = int32(*(*uint16)(unsafe.Add(a, uint32(jr))))
	*(*int32)(unsafe.Add(a, uint32(jr))) = tc
r:
	td = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if td <= 0 {
		goto k
	}
	te = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b8 = te
	js = 0
bb:
	tf = int32(*(*uint16)(unsafe.Add(a, uint32(b8))))
	*(*int32)(unsafe.Add(a, uint32(b8))) = tf
	jt = js + 1
	tg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if jt < tg {
		b8 = b8 + 4
		js = jt
		goto bb
	}
	goto k
a9:
	eX = v
	bc = jo
bc:
	jp = l0 + eX
	s7 = int32(*(*uint8)(unsafe.Add(a, uint32(jp+52))))
	if s7 == 0 {
		goto bd
	}
be:
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(jp+53))))
	if s9 == 0 {
		goto bf
	}
bg:
	eY = eX + 2
	if eW&2147483646 != eY {
		eX = eY
		bc = bc + 8
		goto bc
	}
	if jn&16 == 0 {
		goto r
	}
	eZ = eY
	goto ba
bd:
	s8 = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	*(*int32)(unsafe.Add(a, uint32(bc))) = s8
	goto be
bf:
	jq = bc + 4
	ta = int32(*(*uint16)(unsafe.Add(a, uint32(jq))))
	*(*int32)(unsafe.Add(a, uint32(jq))) = ta
	goto bg
a6:
	e1 = v
	bd = jv
bh:
	jw = l0 + e1
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(jw+52))))
	if tk == 0 {
		goto bi
	}
bj:
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(jw+53))))
	if tm == 0 {
		goto bk
	}
bl:
	e2 = e1 + 2
	if e0&2147483646 != e2 {
		e1 = e2
		bd = bd + 8
		goto bh
	}
	if ju&16 == 0 {
		goto q
	}
	e3 = e2
	goto a7
bi:
	tl = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	*(*int32)(unsafe.Add(a, uint32(bd))) = tl
	goto bj
bk:
	jx = bd + 4
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(jx))))
	*(*int32)(unsafe.Add(a, uint32(jx))) = tn
	goto bl
aM:
	W = 4096
	goto aN
aO:
	tv = *(*int32)(unsafe.Add(a, uint32(l0)))
	e4 = tv + 278524
	goto A
bm:
	be = e6 & 2147483136
	if be == 1114112 {
		goto bn
	}
	jG = j
bo:
	if uint32(W) <= uint32(be) {
		ce = be
		fa = be
		goto aU
	}
	aB = jG
	bf = be
	goto B
b:
	goto bm
aQ:
	p = tA + jD<<2
	tC = *(*int32)(unsafe.Add(a, uint32(p)))
	if tC != j {
		goto b
	}
	tD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if tD != j {
		goto b
	}
	tE = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if tE != j {
		goto b
	}
	tF = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if tF != j {
		goto b
	}
	tG = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if tG != j {
		goto b
	}
	tH = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if tH != j {
		goto b
	}
	tI = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if tI != j {
		goto b
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if tJ != j {
		goto b
	}
	tK = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if tK != j {
		goto b
	}
	tL = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if tL != j {
		goto b
	}
	tM = *(*int32)(unsafe.Add(a, uint32(p)+40))
	if tM != j {
		goto b
	}
	tN = *(*int32)(unsafe.Add(a, uint32(p)+44))
	if tN != j {
		goto b
	}
	tO = *(*int32)(unsafe.Add(a, uint32(p)+48))
	if tO != j {
		goto b
	}
	tP = *(*int32)(unsafe.Add(a, uint32(p)+52))
	if tP != j {
		goto b
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(p)+56))
	if tQ != j {
		goto b
	}
	tR = *(*int32)(unsafe.Add(a, uint32(p)+60))
	if tR == j {
		goto aR
	}
	goto b
bn:
	jF = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = jF
	jG = jF
	goto bo
aS:
	tS = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = tS + int32(uint32(bf)>>2)
	e8 = l0
	jH = w
bp:
	cc = e8 + e7
	cd = 0
	*(*uint8)(unsafe.Add(a, uint32(cc+52))) = uint8(cd)
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB
	*(*uint8)(unsafe.Add(a, uint32(cc+53))) = uint8(cd)
	e9 = 4
	*(*int32)(unsafe.Add(a, uint32(aC+e9))) = aB
	*(*uint8)(unsafe.Add(a, uint32(cc+54))) = uint8(cd)
	*(*int32)(unsafe.Add(a, uint32(aC+8))) = aB
	*(*uint8)(unsafe.Add(a, uint32(cc+55))) = uint8(cd)
	*(*int32)(unsafe.Add(a, uint32(aC+12))) = aB
	jI = jH - e9
	if e7 != jI {
		aC = aC + 16
		e8 = e8 + e9
		jH = jI
		goto bp
	}
	goto aT
aW:
	tU = *(*int32)(unsafe.Add(a, uint32(l0)))
	fe = tU + fc<<2
	goto C
bq:
	if i < 0 {
		goto D
	}
	h = Fn25405(m, i<<2)
	a = m.M
	uo = m.ExcPending
	if uo != 0 {
		goto a
	}
	if h == 0 {
		goto D
	}
	base.MemoryCopy(m, h, d+416, int32(512))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bx != 0 {
		goto br
	}
	cH = -1
bs:
	kH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(kH)+16)) = 64
	*(*int32)(unsafe.Add(a, uint32(kH))) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	if uint32(i) < 4159 {
		goto bt
	}
	if uint32(i) < 32831 {
		goto bu
	}
	uv = base.B2i32(uint32(i) < 131135)
	if uint32(i) < 131135 {
		goto bv
	}
	kI = 1500007
bw:
	if uint32(i) < 131135 {
		goto bx
	}
	kJ = 21
by:
	if uint32(i) < 131135 {
		goto bz
	}
	kK = 2097151
bA:
	Z = kI
	cI = kJ
	cJ = kK
E:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cJ
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cI
	Fn25407(m, 0)
	a = m.M
	uw = m.ExcPending
	if uw != 0 {
		goto a
	}
	fI = Z << 2
	bD = Fn25405(m, fI)
	a = m.M
	ux = m.ExcPending
	if ux != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	if bD == 0 {
		q1 = l0
		q2 = l1
		q3 = l2
		iB = l3
		q4 = d
		q5 = W
		q6 = bg
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Z
	if fI != 0 {
		goto bB
	}
bC:
	fJ = 64
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fJ
	kL = 128
	fK = *(*int32)(unsafe.Add(a, uint32(d)))
	bE = 0
	fL = h + 4
bD:
	cK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	kM = h + bE<<2
	uy = *(*int32)(unsafe.Add(a, uint32(kM)))
	fM = bE + 1
	fN = fL
	kN = uy
	kO = fM
bE:
	uz = *(*int32)(unsafe.Add(a, uint32(fN)))
	fO = uz + kN*37
	kP = kO + 1
	if kP < cK+bE {
		fN = fN + 4
		kN = fO
		kO = kP
		goto bE
	}
	uA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	kQ = fO << (uint(uA) % 32)
	kR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	kS = 1
	uB = base.I32_rem_u_s(fO, kR-kS)
	cL = uB + kS
	kT = *(*int32)(unsafe.Add(a, uint32(fK+cL<<2)))
	if kT == 0 {
		goto bF
	}
	kU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fP = kT
	cM = cL
bG:
	if fP&(kU^-1) != kQ {
		goto G
	}
	if 0 < cK {
		goto bH
	}
	if cK == 0 {
		cN = cM
		goto H
	}
G:
	fS = base.I32_rem_s(cM+cL, kR)
	kZ = *(*int32)(unsafe.Add(a, uint32(fK+fS<<2)))
	if kZ != 0 {
		fP = kZ
		cM = fS
		goto bG
	}
	k0 = fS
bI:
	cN = k0 ^ -1
H:
	if cN < 0 {
		goto bJ
	}
bK:
	if bE < fJ {
		bE = fM
		fL = fL + 4
		goto bD
	}
	uE = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	k1 = uE >> 4
	if k1 < 9 {
		goto bL
	}
	uF = base.B2i32(uint32(i) < 4111)
	if uint32(i) < 4111 {
		goto bM
	}
	k2 = 32767
bN:
	uG = base.B2i32(uint32(i) < 131087)
	if uint32(i) < 131087 {
		goto bO
	}
	k3 = 2097151
bP:
	uH = base.B2i32(uint32(i) < 32783)
	if uint32(i) < 32783 {
		goto bQ
	}
	fT = k3
bR:
	if uint32(i) < 4111 {
		goto bS
	}
	k4 = 15
bT:
	if uint32(i) < 131087 {
		goto bU
	}
	k5 = 21
bV:
	if uint32(i) < 32783 {
		goto bW
	}
	fU = k5
bX:
	if uint32(i) < 4111 {
		goto bY
	}
	k6 = 50021
bZ:
	if uint32(i) < 131087 {
		goto b0
	}
	k7 = 1500007
b1:
	if uint32(i) < 32783 {
		goto b2
	}
	al = k7
b3:
	fV = al << 2
	k8 = 4
	k9 = 8
	la = fJ
	lb = Z
	cO = bD
	O = k9
	g = kL
	lc = cJ
	ld = k8
	le = cI
	lf = 0
	cP = Z
b4:
	if w == O {
		goto b5
	}
	n = la
	aJ = lb
	P = cO
	aa = lc
	f8 = ld
	cU = le
	cV = lf
	f9 = cP
b6:
	uQ = int32(*(*uint8)(unsafe.Add(a, uint32(O+N))))
	switch uQ {
	case 0:
		goto b7
	case 1:
		goto b8
	default:
	}
	md = *(*int32)(unsafe.Add(a, uint32(l0)))
	me = 2
	mf = md + O<<(uint(me)%32)
	u3 = *(*int32)(unsafe.Add(a, uint32(mf)))
	u4 = *(*int32)(unsafe.Add(a, uint32(md+u3<<(uint(me)%32))))
	*(*int32)(unsafe.Add(a, uint32(mf))) = u4
	aS = g
m:
	nr = O + f8
	if nr < k1 {
		la = n
		lb = aJ
		cO = P
		O = nr
		g = aS
		lc = aa
		ld = f8
		le = cU
		lf = cV
		cP = f9
		goto b4
	}
	e = l0
	A = l1
	B = l2
	q = l3
	b = d
	C = P
	g3 = aS
	ns = f9
	bI = fa
	t = W
	D = bg
b9:
	g4 = 0
	vt = *(*int32)(unsafe.Add(a, uint32(q)))
	if g4 < vt {
		c = e
		ax = A
		z = B
		ai = q
		T = b
		r = g4
		ay = C
		az = t
		U = D
		goto d
	}
	vu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn25407(m, vu)
	a = m.M
	vv = m.ExcPending
	if vv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = g3
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	if 262160 <= uint32(g3) {
		goto ca
	}
	if cH < 0 {
		goto cb
	}
	vw = *(*int32)(unsafe.Add(a, uint32(e)))
	nt = 2
	nu = *(*int32)(unsafe.Add(a, uint32(vw+cH<<(uint(nt)%32))))
	vx = *(*int32)(unsafe.Add(a, uint32(h+nu<<(uint(nt)%32))))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = vx
	nv = nu
cc:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = nv
	nw = 6
	bJ = int32(uint32(t) >> (uint(nw) % 32))
	vy = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if vy>>(uint(nw)%32) <= bJ {
		goto cd
	}
	vz = *(*int32)(unsafe.Add(a, uint32(e)))
	aT = vz
	g5 = b + 5312
	bK = -1
	dk = 0
ce:
	bL = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*uint16)(unsafe.Add(a, uint32(g5))) = uint16(bL)
	vA = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if bL != vA {
		g6 = -1
		goto I
	}
	if bK < 0 {
		g6 = dk
		goto I
	}
	vB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 <= vB {
		goto J
	}
	if bK+31 != dk {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bK
J:
	g6 = bK
I:
	*(*int32)(unsafe.Add(a, uint32(aT+12))) = bL + 48
	*(*int32)(unsafe.Add(a, uint32(aT+8))) = bL + 32
	nx = 16
	*(*int32)(unsafe.Add(a, uint32(aT+4))) = bL + nx
	ny = dk + 1
	if int32(uint32(w-4)>>2)+1 != ny {
		aT = aT + nx
		g5 = g5 + 2
		bK = g6
		dk = ny
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4095
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 51539613559
	bM = 0
	base.MemoryFill(m, C, bM, int32(24028))
	nz = 32
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = nz
	nA = b + 5312
	nB = bJ - nz
	if bM <= nB {
		goto cf
	}
cg:
	hf = 0
	vI = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bN = vI >> 4
	bO = w & 4096
	vJ = base.B2i32(bN <= bO)
	if vJ == hf {
		goto ch
	}
	of = hf
	bS = bM
ci:
	og = 5
	oh = (bN - bO) >> (uint(og) % 32)
	k = (oh+31)>>(uint(og)%32) + bJ
	E = k + oh + of
	hn = Fn25405(m, E<<1+2)
	a = m.M
	v2 = m.ExcPending
	if v2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = hn
	if hn == 0 {
		goto cj
	}
	oi = int32(uint32(t) >> 5)
	if oi != 0 {
		goto ck
	}
cl:
	if E < 4126 {
		goto cm
	}
	if uint32(E) < 32798 {
		goto cn
	}
	v3 = base.B2i32(uint32(E) < 131102)
	if uint32(E) < 131102 {
		goto co
	}
	oj = 1500007
cp:
	if uint32(E) < 131102 {
		goto cq
	}
	ok = 21
cr:
	if uint32(E) < 131102 {
		goto cs
	}
	ol = 2097151
ct:
	x = oj
	bT = ok
	ao = ol
K:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bT
	if uint32(x) <= uint32(ns) {
		goto cu
	}
	Fn25407(m, C)
	a = m.M
	v4 = m.ExcPending
	if v4 != 0 {
		goto a
	}
	om = x << 2
	ho = Fn25405(m, om)
	a = m.M
	v5 = m.ExcPending
	if v5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ho
	if ho == 0 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	hp = om
	F = ho
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	if hp != 0 {
		goto cx
	}
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 32
	jl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = jl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = jl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = jl
	on = 0
	if bS&1 != 0 {
		goto cz
	}
	aq = on
	hr = on
	dA = 0
	op = v
	hs = v
cA:
	ht = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bN <= bO {
		goto cB
	}
	hu = 1
	oq = -1
	or = ht
	f = k
	ar = bO
	hv = 0
	aZ = int32(uint32(t)>>2) & 16384
	a0 = ht
cC:
	os = int32(*(*uint8)(unsafe.Add(a, uint32(ar+N))))
	if os != 0 {
		goto L
	}
	if 0 <= a0 {
		goto L
	}
	ot = 0
	v8 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if 65536 <= v8 {
		ou = ot
		goto M
	}
	d1 = ot
cD:
	d2 = *(*int32)(unsafe.Add(a, uint32(e)))
	d3 = d2 + ar<<2
	wE = *(*int32)(unsafe.Add(a, uint32(d3)))
	af = *(*int32)(unsafe.Add(a, uint32(e)+48))
	d4 = 0
	pT = wE
cE:
	h2 = 37
	d5 = d4 + (d2 + aZ)
	wF = *(*int32)(unsafe.Add(a, uint32(d5+4)))
	wG = *(*int32)(unsafe.Add(a, uint32(d5+8)))
	wH = *(*int32)(unsafe.Add(a, uint32(d5+12)))
	h3 = ((pT*h2+wF)*h2+wG)*h2 + wH
	if base.B2i32(d4 == 112) == 0 {
		goto cF
	}
	wJ = base.I32_rem_u_s(h3, x-hu)
	h4 = wJ + 1
	pV = *(*int32)(unsafe.Add(a, uint32(F+h4<<2)))
	if pV == 0 {
		goto s
	}
	h5 = pV
	pW = h4
cG:
	if h5&(ao^oq) != h3<<(uint(bT)%32) {
		goto f
	}
	h6 = h5 & ao
	a5 = d3
	h7 = -2
cH:
	wK = *(*int32)(unsafe.Add(a, uint32(a5)))
	d6 = h7 + (af + h6<<1)
	wL = int32(*(*uint16)(unsafe.Add(a, uint32(d6))))
	if wK != wL {
		goto f
	}
	wM = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	wN = int32(*(*uint16)(unsafe.Add(a, uint32(d6+2))))
	if wM != wN {
		goto f
	}
	wO = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	wP = int32(*(*uint16)(unsafe.Add(a, uint32(d6+4))))
	if wO != wP {
		goto f
	}
	wQ = *(*int32)(unsafe.Add(a, uint32(a5+12)))
	wR = int32(*(*uint16)(unsafe.Add(a, uint32(d6+6))))
	if wQ != wR {
		goto f
	}
	pX = h7 + 8
	if pX != 62 {
		a5 = a5 + 16
		h7 = pX
		goto cH
	}
	if h6 == 0 {
		goto s
	}
	ag = h6 - 1
	av = f
	aw = d1
g:
	iA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 <= iA {
		eq = iA
		goto N
	}
	if aw < 0 {
		eq = iA
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ag
	eq = ag
N:
	qW = 1
	*(*uint16)(unsafe.Add(a, uint32(b+928+hv<<(uint(qW)%32)))) = uint16(ag)
	qX = hv + qW
	qY = ar + 32
	if qY < bN {
		or = eq
		f = av
		ar = qY
		hv = qX
		aZ = aZ + 128
		a0 = aw
		goto cC
	}
	q8 = eq
	er = av
	bV = qX
cI:
	if q8 < 0 {
		goto cJ
	}
cK:
	if er <= 32798 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 8
	bZ = e
	eH = A
	eI = B
	eJ = q
	eK = b
	eL = 0
	eM = F
	eN = aq
	eO = t
	eP = D
t:
	Fn25407(m, eN)
	a = m.M
	xD = m.ExcPending
	if xD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bZ)+40)) = bI
	c = bZ
	ax = eH
	z = eI
	ai = eJ
	T = eK
	r = eL
	ay = eM
	az = eO
	U = eP
d:
	Fn25407(m, ay)
	a = m.M
	xE = m.ExcPending
	if xE != 0 {
		goto a
	}
	xF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 0 < xF {
		V = c
		sZ = T
		goto a5
	}
	if z != 1 {
		goto O
	}
	if r&1 == 0 {
		goto O
	}
	xG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	i2 = 1
	xH = 65518
	*(*uint16)(unsafe.Add(a, uint32(xG+r<<(uint(i2)%32)))) = uint16(xH)
	rX = r + i2
	i5 = rX << (uint(i2) % 32)
	r3 = rX
cM:
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	r4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i7 = r4 + eS<<2
	r5 = *(*int32)(unsafe.Add(a, uint32(i7-4)))
	r6 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if r5 == r6 {
		goto cN
	}
cO:
	if i6 != r5 {
		goto cP
	}
	i8 = eS
	r7 = r6
cQ:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i8 + 1
	*(*int32)(unsafe.Add(a, uint32(r4+i8<<2))) = r7
	xQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	r8 = xQ
cR:
	b3 = i5
	aj = r3
	jb = r8<<2 + i5
P:
	o = Fn25405(m, jb+40)
	a = m.M
	x1 = m.ExcPending
	if x1 != 0 {
		goto a
	}
	if o == 0 {
		goto cS
	}
	jm = 0
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = jm
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = jm
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = jm
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aj
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = u
	*(*uint8)(unsafe.Add(a, uint32(o)+23)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(o)+22)) = uint8(ax)
	jc = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = jc
	x4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint16)(unsafe.Add(a, uint32(o)+30)) = uint16(x4)
	x5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = x5
	x6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = x6
	x7 = int32(uint32(jc+4095) >> 12)
	*(*uint16)(unsafe.Add(a, uint32(o)+20)) = uint16(x7)
	aA = o + 40
	*(*int32)(unsafe.Add(a, uint32(o))) = aA
	if jc <= az {
		goto cT
	}
	if b3 != 0 {
		goto cU
	}
cV:
	bb = aA + aj<<1
u:
	jg = o + 4
	b4 = b3 + aA
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch z - 1 {
	case 0:
		goto cW
	case 1:
		goto cX
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(jg))) = bb
	if u <= 0 {
		goto c
	}
	sy = u & 7
	if sy == 0 {
		goto cY
	}
	jh = bb
	ji = b5
	sz = sy
cZ:
	ye = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*uint16)(unsafe.Add(a, uint32(jh))) = uint16(ye)
	sA = jh + 2
	sB = ji + 4
	sC = sz - 1
	if sC != 0 {
		jh = sA
		ji = sB
		sz = sC
		goto cZ
	}
	sD = sA
	sE = sB
	sF = u & -8
c0:
	if uint32(u) < 8 {
		goto c
	}
	I = sD
	J = sE
	sG = sF + 8
c1:
	yf = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(yf)
	sH = 4
	yg = *(*int32)(unsafe.Add(a, uint32(J+sH)))
	*(*uint16)(unsafe.Add(a, uint32(I+2))) = uint16(yg)
	eU = 8
	yh = *(*int32)(unsafe.Add(a, uint32(J+eU)))
	*(*uint16)(unsafe.Add(a, uint32(I+sH))) = uint16(yh)
	sI = 12
	yi = *(*int32)(unsafe.Add(a, uint32(J+sI)))
	*(*uint16)(unsafe.Add(a, uint32(I+6))) = uint16(yi)
	sJ = 16
	yj = *(*int32)(unsafe.Add(a, uint32(J+sJ)))
	*(*uint16)(unsafe.Add(a, uint32(I+eU))) = uint16(yj)
	yk = *(*int32)(unsafe.Add(a, uint32(J+20)))
	*(*uint16)(unsafe.Add(a, uint32(I+10))) = uint16(yk)
	yl = *(*int32)(unsafe.Add(a, uint32(J+24)))
	*(*uint16)(unsafe.Add(a, uint32(I+sI))) = uint16(yl)
	ym = *(*int32)(unsafe.Add(a, uint32(J+28)))
	*(*uint16)(unsafe.Add(a, uint32(I+14))) = uint16(ym)
	sK = sG - eU
	if eU < sK {
		I = I + sJ
		J = J + 32
		sG = sK
		goto c1
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	sY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = sY
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = sY
	yw = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Fn25407(m, yw)
	a = m.M
	yx = m.ExcPending
	if yx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	b6 = o
	b7 = T
	goto j
aY:
	X = 1
	goto aZ
a0:
	cf = 16
	goto a1
Q:
	kt = s + X
	if uint32(kt) < uint32(int32(uint32(ce)>>(uint(jK)%32))) {
		s = kt
		jM = X
		jN = cf
		ff = i
		goto aX
	}
	goto bq
l:
	i = cf + ff
	goto Q
p:
	fl = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if 0 <= fl {
		goto c2
	}
c3:
	bl = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if 0 < bl {
		goto c4
	}
c5:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bl
	jV = 2
	*(*int32)(unsafe.Add(a, uint32(bj+bl<<(uint(jV)%32)))) = s
	t9 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(bk+t9<<(uint(jV)%32)))) = Y
	jW = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = jW + 1
	ks = jW
c6:
	*(*int32)(unsafe.Add(a, uint32(bi+ks<<2))) = X
	goto l
a2:
	t1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	jP = 2
	fh = t1 + ch<<(uint(jP)%32)
	jQ = fh + cf<<(uint(jP)%32)
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	ci = fh + 4
c7:
	t2 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if fi == t2 {
		goto c8
	}
	jR = ci
c9:
	if jR != jQ {
		goto l
	}
	t3 = 0
	*(*uint8)(unsafe.Add(a, uint32(fg))) = uint8(t3)
	*(*int32)(unsafe.Add(a, uint32(cg))) = fi
	Y = fi
	goto p
c8:
	fj = ci + 4
	if uint32(fj) < uint32(jQ) {
		ci = fj
		goto c7
	}
	jR = fj
	goto c9
a4:
	jT = jS + 1
	if uint32(jT) < uint32(s+X) {
		fk = fk + 4
		jS = jT
		goto a3
	}
	Y = ch
	goto p
a:
	return 0
R:
	un = 2
	*(*uint8)(unsafe.Add(a, uint32(fg))) = uint8(un)
	*(*int32)(unsafe.Add(a, uint32(cg))) = kr
	i = ff
	goto Q
da:
	if fn < 0 {
		goto l
	}
	kr = fn
	goto R
S:
	if s != 0 {
		goto db
	}
dc:
	cm = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if cm <= 0 {
		goto dd
	}
	j2 = cm & 3
	if uint32(cm) < 4 {
		goto de
	}
	aD = 0
	bm = 69632
	aE = jL
	j3 = -1
df:
	cn = *(*int32)(unsafe.Add(a, uint32(aE)))
	co = *(*int32)(unsafe.Add(a, uint32(aE-4)))
	cp = *(*int32)(unsafe.Add(a, uint32(aE-8)))
	cq = *(*int32)(unsafe.Add(a, uint32(aE-12)))
	ud = base.B2i32(cq < bm)
	if cq < bm {
		goto dg
	}
	bn = bm
dh:
	ue = base.B2i32(cp < bn)
	if cp < bn {
		goto di
	}
	bo = bn
dj:
	uf = base.B2i32(co < bo)
	if co < bo {
		goto dk
	}
	bp = bo
dl:
	ug = base.B2i32(cn < bp)
	if cn < bp {
		goto dm
	}
	fo = bp
dn:
	if cq < bm {
		goto do
	}
	j4 = j3
dp:
	if cp < bn {
		goto dq
	}
	j5 = j4
dr:
	if co < bo {
		goto ds
	}
	j6 = j5
dt:
	if cn < bp {
		goto du
	}
	cr = j6
dv:
	fp = aD + 4
	if fp != cm&2147483644 {
		aD = fp
		bm = fo
		aE = aE + 16
		j3 = cr
		goto df
	}
	if j2 == 0 {
		br = cr
		goto T
	}
	fq = fp
	j7 = fo
	j8 = cr
dw:
	fr = fq
	bq = j7
	fs = bi + fq<<2
	j9 = j8
	ka = j2
dx:
	cs = *(*int32)(unsafe.Add(a, uint32(fs)))
	uh = base.B2i32(cs < bq)
	if cs < bq {
		goto dy
	}
	kb = bq
dz:
	if cs < bq {
		goto dA
	}
	ft = j9
dB:
	kc = 1
	kd = ka - kc
	if kd != 0 {
		fr = fr + kc
		bq = kb
		fs = fs + 4
		j9 = ft
		ka = kd
		goto dx
	}
	br = ft
T:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = br
	ke = br << 2
	*(*int32)(unsafe.Add(a, uint32(bk+ke))) = Y
	*(*int32)(unsafe.Add(a, uint32(ke+bj))) = s
	ks = br
	goto c6
U:
	jY = jX << 2
	jZ = bi + jY
	ua = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = ua + X
	fn = *(*int32)(unsafe.Add(a, uint32(jY+bj)))
	if fn != -2 {
		goto da
	}
	goto S
c2:
	t7 = *(*int32)(unsafe.Add(a, uint32(bk+fl<<2)))
	if t7 == Y {
		jX = fl
		goto U
	}
	goto c3
dC:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cj
	jX = cj
	goto U
c4:
	fm = bk
	cj = 0
dD:
	t8 = *(*int32)(unsafe.Add(a, uint32(fm)))
	if t8 == Y {
		goto dC
	}
	jU = cj + 1
	if bl != jU {
		fm = fm + 4
		cj = jU
		goto dD
	}
	if bl == 32 {
		goto S
	}
	goto c5
v:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cz
	fA = cz << 2
	*(*int32)(unsafe.Add(a, uint32(bk+fA))) = Y
	*(*int32)(unsafe.Add(a, uint32(fA+bj))) = ak
	*(*int32)(unsafe.Add(a, uint32(fA+bi))) = ck + X
	kr = ak
	goto R
dE:
	kf = cl & 3
	if uint32(cl) < 4 {
		goto dF
	}
	aF = 0
	bs = 69632
	aG = jL
	kg = -1
dG:
	ct = *(*int32)(unsafe.Add(a, uint32(aG)))
	cu = *(*int32)(unsafe.Add(a, uint32(aG-4)))
	cv = *(*int32)(unsafe.Add(a, uint32(aG-8)))
	cw = *(*int32)(unsafe.Add(a, uint32(aG-12)))
	ui = base.B2i32(cw < bs)
	if cw < bs {
		goto dH
	}
	bt = bs
dI:
	uj = base.B2i32(cv < bt)
	if cv < bt {
		goto dJ
	}
	bu = bt
dK:
	uk = base.B2i32(cu < bu)
	if cu < bu {
		goto dL
	}
	bv = bu
dM:
	ul = base.B2i32(ct < bv)
	if ct < bv {
		goto dN
	}
	fu = bv
dO:
	if cw < bs {
		goto dP
	}
	kh = kg
dQ:
	if cv < bt {
		goto dR
	}
	ki = kh
dS:
	if cu < bu {
		goto dT
	}
	kj = ki
dU:
	if ct < bv {
		goto dV
	}
	cx = kj
dW:
	fv = aF + 4
	if fv != cl&2147483644 {
		aF = fv
		bs = fu
		aG = aG + 16
		kg = cx
		goto dG
	}
	if kf == 0 {
		cz = cx
		goto v
	}
	fw = fv
	kk = fu
	kl = cx
dX:
	fx = fw
	bw = kk
	fy = bi + fw<<2
	km = kl
	kn = kf
dY:
	cy = *(*int32)(unsafe.Add(a, uint32(fy)))
	um = base.B2i32(cy < bw)
	if cy < bw {
		goto dZ
	}
	ko = bw
d0:
	if cy < bw {
		goto d1
	}
	fz = km
d2:
	kp = 1
	kq = kn - kp
	if kq != 0 {
		fx = fx + kp
		bw = ko
		fy = fy + 4
		km = fz
		kn = kq
		goto dY
	}
	cz = fz
	goto v
db:
	ak = 0
	j0 = 4
d3:
	if ak == w {
		goto d4
	}
	ck = j0
d5:
	ub = int32(*(*uint8)(unsafe.Add(a, uint32(ak+N))))
	if ub != 0 {
		goto V
	}
	uc = *(*int32)(unsafe.Add(a, uint32(jO+ak<<2)))
	if uc != Y {
		goto V
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if 0 < cl {
		goto dE
	}
	cz = -1
	goto v
d4:
	ck = 1
	goto d5
V:
	j1 = ak + ck
	if j1 != s {
		ak = j1
		j0 = ck
		goto d3
	}
	goto dc
dd:
	br = -1
	goto T
de:
	fq = 0
	j7 = 69632
	j8 = -1
	goto dw
dg:
	bn = cq
	goto dh
di:
	bo = cp
	goto dj
dk:
	bp = co
	goto dl
dm:
	fo = cn
	goto dn
do:
	j4 = aD
	goto dp
dq:
	j5 = aD + 1
	goto dr
ds:
	j6 = aD + 2
	goto dt
du:
	cr = aD + 3
	goto dv
dy:
	kb = cs
	goto dz
dA:
	ft = fr
	goto dB
dF:
	fw = 0
	kk = 69632
	kl = -1
	goto dX
dH:
	bt = cw
	goto dI
dJ:
	bu = cv
	goto dK
dL:
	bv = cu
	goto dM
dN:
	fu = ct
	goto dO
dP:
	kh = aF
	goto dQ
dR:
	ki = aF + 1
	goto dS
dT:
	kj = aF + 2
	goto dU
dV:
	cx = aF + 3
	goto dW
dZ:
	ko = cy
	goto d0
d1:
	fz = fx
	goto d2
br:
	if bx <= 0 {
		goto d6
	}
	ku = bx & 3
	cA = 0
	kv = -1
	if 4 <= uint32(bx) {
		goto d7
	}
	fD = cA
	kA = cA
	kB = kv
d8:
	fE = fD
	bC = kA
	fF = fD<<2 + d + 288
	kC = kB
	kD = ku
d9:
	cG = *(*int32)(unsafe.Add(a, uint32(fF)))
	ut = base.B2i32(bC < cG)
	if bC < cG {
		goto ea
	}
	kE = bC
eb:
	if bC < cG {
		goto ec
	}
	fG = kC
ed:
	kF = 1
	kG = kD - kF
	if kG != 0 {
		fE = fE + kF
		bC = kE
		fF = fF + 4
		kC = fG
		kD = kG
		goto d9
	}
	fH = fG
W:
	uu = *(*int32)(unsafe.Add(a, uint32(bj+fH<<2)))
	cH = uu
	goto bs
d6:
	fH = -1
	goto W
d7:
	aH = cA
	by = cA
	aI = d + 300
	kw = kv
ee:
	cB = *(*int32)(unsafe.Add(a, uint32(aI)))
	cC = *(*int32)(unsafe.Add(a, uint32(aI-4)))
	cD = *(*int32)(unsafe.Add(a, uint32(aI-8)))
	cE = *(*int32)(unsafe.Add(a, uint32(aI-12)))
	up = base.B2i32(by < cE)
	if by < cE {
		goto ef
	}
	bz = by
eg:
	uq = base.B2i32(bz < cD)
	if bz < cD {
		goto eh
	}
	bA = bz
ei:
	ur = base.B2i32(bA < cC)
	if bA < cC {
		goto ej
	}
	bB = bA
ek:
	us = base.B2i32(bB < cB)
	if bB < cB {
		goto el
	}
	fB = bB
em:
	if by < cE {
		goto en
	}
	kx = kw
eo:
	if bz < cD {
		goto ep
	}
	ky = kx
eq:
	if bA < cC {
		goto er
	}
	kz = ky
es:
	if bB < cB {
		goto et
	}
	cF = kz
eu:
	fC = aH + 4
	if fC != bx&2147483644 {
		aH = fC
		by = fB
		aI = aI + 16
		kw = cF
		goto ee
	}
	if ku == 0 {
		fH = cF
		goto W
	}
	fD = fC
	kA = fB
	kB = cF
	goto d8
ef:
	bz = cE
	goto eg
eh:
	bA = cD
	goto ei
ej:
	bB = cC
	goto ek
el:
	fB = cB
	goto em
en:
	kx = aH
	goto eo
ep:
	ky = aH + 1
	goto eq
er:
	kz = aH + 2
	goto es
et:
	cF = aH + 3
	goto eu
ea:
	kE = cG
	goto eb
ec:
	fG = fE
	goto ed
bt:
	Z = 6007
	cI = 12
	cJ = 4095
	goto E
bu:
	Z = 50021
	cI = 15
	cJ = 32767
	goto E
bv:
	kI = 200003
	goto bw
bx:
	kJ = 17
	goto by
bz:
	kK = 131071
	goto bA
F:
	*(*int32)(unsafe.Add(a, uint32(iB))) = 7
	q7 = 0
	c = q1
	ax = q2
	z = q3
	ai = iB
	T = q4
	r = q7
	ay = q7
	az = q5
	U = q6
	goto d
bB:
	base.MemoryFill(m, bD, int32(0), fI)
	goto bC
bF:
	k0 = cL
	goto bI
bH:
	fQ = h + fP&kU<<2 - 4
	fR = kM
	kV = cK + 1
ev:
	uC = *(*int32)(unsafe.Add(a, uint32(fQ)))
	uD = *(*int32)(unsafe.Add(a, uint32(fR)))
	if uC != uD {
		goto G
	}
	kW = 4
	kX = 1
	kY = kV - kX
	if kX < kY {
		fQ = fQ + kW
		fR = fR + kW
		kV = kY
		goto ev
	}
	cN = cM
	goto H
bJ:
	*(*int32)(unsafe.Add(a, uint32(fK+(cN^-1)<<2))) = int32(int64(fM) | int64(kQ))
	goto bK
bL:
	e = l0
	A = l1
	B = l2
	q = l3
	b = d
	C = bD
	g3 = kL
	ns = Z
	bI = fa
	t = W
	D = bg
	goto b9
bM:
	k2 = 4095
	goto bN
bO:
	k3 = 131071
	goto bP
bQ:
	fT = k2
	goto bR
bS:
	k4 = 12
	goto bT
bU:
	k5 = 17
	goto bV
bW:
	fU = k4
	goto bX
bY:
	k6 = 6007
	goto bZ
b0:
	k7 = 200003
	goto b1
b2:
	al = k6
	goto b3
b5:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = fT
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = fU
	if cP < al {
		goto ew
	}
	fX = cO
	lg = cP
ex:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = al
	if fV != 0 {
		goto ey
	}
ez:
	fY = 16
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fY
	lh = g - fY
	if -1 < lh {
		goto eA
	}
eB:
	n = fY
	aJ = al
	P = fX
	aa = fT
	f8 = 1
	cU = fU
	cV = g
	f9 = lg
	goto b6
ew:
	Fn25407(m, cO)
	a = m.M
	uI = m.ExcPending
	if uI != 0 {
		goto a
	}
	fW = Fn25405(m, fV)
	a = m.M
	uJ = m.ExcPending
	if uJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fW
	if fW == 0 {
		q1 = l0
		q2 = l1
		q3 = l2
		iB = l3
		q4 = d
		q5 = W
		q6 = bg
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = al
	fX = fW
	lg = al
	goto ex
ey:
	base.MemoryFill(m, fX, int32(0), fV)
	goto ez
eA:
	fZ = *(*int32)(unsafe.Add(a, uint32(d)))
	bF = 0
	f0 = h + 4
eC:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	li = h + bF<<2
	uK = *(*int32)(unsafe.Add(a, uint32(li)))
	f1 = bF + 1
	f2 = f0
	lj = uK
	lk = f1
eD:
	uL = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = uL + lj*37
	ll = lk + 1
	if ll < cQ+bF {
		f2 = f2 + 4
		lj = f3
		lk = ll
		goto eD
	}
	uM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	lm = f3 << (uint(uM) % 32)
	ln = *(*int32)(unsafe.Add(a, uint32(d)+8))
	lo = 1
	uN = base.I32_rem_u_s(f3, ln-lo)
	cR = uN + lo
	lp = *(*int32)(unsafe.Add(a, uint32(fZ+cR<<2)))
	if lp == 0 {
		goto eE
	}
	lq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f4 = lp
	cS = cR
eF:
	if f4&(lq^-1) != lm {
		goto X
	}
	if 0 < cQ {
		goto eG
	}
	if cQ == 0 {
		cT = cS
		goto Y
	}
X:
	f7 = base.I32_rem_s(cS+cR, ln)
	lv = *(*int32)(unsafe.Add(a, uint32(fZ+f7<<2)))
	if lv != 0 {
		f4 = lv
		cS = f7
		goto eF
	}
	lw = f7
eH:
	cT = lw ^ -1
Y:
	if cT < 0 {
		goto eI
	}
eJ:
	if bF < lh {
		bF = f1
		f0 = f0 + 4
		goto eC
	}
	goto eB
eE:
	lw = cR
	goto eH
eG:
	f5 = h + f4&lq<<2 - 4
	f6 = li
	lr = cQ + 1
eK:
	uO = *(*int32)(unsafe.Add(a, uint32(f5)))
	uP = *(*int32)(unsafe.Add(a, uint32(f6)))
	if uO != uP {
		goto X
	}
	ls = 4
	lt = 1
	lu = lr - lt
	if lt < lu {
		f5 = f5 + ls
		f6 = f6 + ls
		lr = lu
		goto eK
	}
	cT = cS
	goto Y
eI:
	*(*int32)(unsafe.Add(a, uint32(fZ+(cT^-1)<<2))) = int32(int64(f1) | int64(lm))
	goto eJ
Z:
	if gH < 0 {
		goto eL
	}
	vj = *(*int32)(unsafe.Add(a, uint32(P+gH<<2)))
	Q = vj&aa - 1
eM:
	dd = base.B2i32(0 <= Q)
	if O != cH {
		aP = dd
		aQ = Q
		goto e
	}
	if Q < 0 {
		aP = dd
		aQ = Q
		goto e
	}
	if uint32(O) < uint32(w) {
		aP = dd
		aQ = Q
		goto e
	}
	if cV <= Q {
		aP = dd
		aQ = Q
		goto e
	}
	mR = g - n
	aM = Q
eN:
	gI = lx
	gJ = 4
eO:
	mS = *(*int32)(unsafe.Add(a, uint32(gI)))
	if aM != mS {
		goto eP
	}
eQ:
	if aM != mS {
		mV = aM
		goto aa
	}
	if uint32(mR) <= uint32(aM) {
		goto ab
	}
	aN = aM
eR:
	aO = aN + 1
	vk = *(*int32)(unsafe.Add(a, uint32(h+aO<<2)))
	if l != vk {
		goto eS
	}
	gK = h + k9 + aN<<2
	gL = 0
eT:
	vl = *(*int32)(unsafe.Add(a, uint32(gK)))
	if l == vl {
		goto eU
	}
	gM = aN - gL + 2
eV:
	if gM < mR {
		aN = gM
		goto eR
	}
ab:
	gN = g - n + 1
	if uint32(g) <= uint32(gN) {
		am = g
		goto ac
	}
	gO = h - k8 + g<<2
	gP = g
eW:
	vm = *(*int32)(unsafe.Add(a, uint32(gO)))
	if vm != l {
		am = gP
		goto ac
	}
	mW = gP - 1
	if gN < mW {
		gO = gO - 4
		gP = mW
		goto eW
	}
	am = gN
ac:
	*(*int32)(unsafe.Add(a, uint32(ga))) = am
	mX = g - am
	if n <= mX {
		df = g
		goto ad
	}
	mY = (am - g) & 3
	if mY != 0 {
		goto eX
	}
	m4 = mX
	de = g
eY:
	if uint32(am+n+(g^-1)) < 3 {
		df = de
		goto ad
	}
	aR = h + de<<2
	m5 = n - m4
	m6 = de
eZ:
	*(*int32)(unsafe.Add(a, uint32(aR))) = l
	*(*int32)(unsafe.Add(a, uint32(aR+12))) = l
	*(*int32)(unsafe.Add(a, uint32(aR+8))) = l
	gS = 4
	*(*int32)(unsafe.Add(a, uint32(aR+gS))) = l
	m7 = m6 + gS
	m8 = m5 - gS
	if m8 != 0 {
		aR = aR + 16
		m5 = m8
		m6 = m7
		goto eZ
	}
	df = m7
ad:
	m9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	na = g - m9
	gT = na | na>>31
	nb = df - m9
	if gT < nb {
		goto e0
	}
e1:
	aS = df
	goto m
ae:
	gH = mQ ^ -1
	goto Z
af:
	if gq < 0 {
		goto ag
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(P+gq<<2)))
	mh = u5 & aa
	if mh <= 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(gg))) = mh - 1
	aS = g
	goto m
ah:
	gq = mg ^ -1
	goto af
b8:
	lL = 2
	if n <= lL {
		goto e2
	}
	lM = n
e3:
	lN = lM - 1
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	uT = *(*int32)(unsafe.Add(a, uint32(l0)))
	lO = 2
	gg = uT + O<<(uint(lO)%32)
	uU = *(*int32)(unsafe.Add(a, uint32(gg)))
	cZ = uU << (uint(lO) % 32)
	c0 = cY + cZ
	lP = *(*int32)(unsafe.Add(a, uint32(c0)))
	if n == 0 {
		goto e4
	}
	lQ = lP
	gh = 0
	lR = 1
e5:
	c1 = 37
	c2 = gh + c0
	lS = 4
	uV = *(*int32)(unsafe.Add(a, uint32(c2+lS)))
	uW = *(*int32)(unsafe.Add(a, uint32(c2+8)))
	uX = *(*int32)(unsafe.Add(a, uint32(c2+12)))
	lT = 16
	uY = *(*int32)(unsafe.Add(a, uint32(c2+lT)))
	lU = (((lQ*c1+uV)*c1+uW)*c1+uX)*c1 + uY
	lV = lR + lS
	lW = gh + lT
	if lN<<2&-16 != lW {
		lQ = lU
		gh = lW
		lR = lV
		goto e5
	}
	lX = lU
	lY = lV
e6:
	lZ = lX
	gi = cY + (lY<<2 + cZ)
	l4 = lN & 3
e7:
	uZ = *(*int32)(unsafe.Add(a, uint32(gi)))
	gj = uZ + lZ*37
	l5 = l4 - 1
	if l5 != 0 {
		lZ = gj
		gi = gi + 4
		l4 = l5
		goto e7
	}
	l6 = 1
	u0 = base.I32_rem_u_s(gj, aJ-l6)
	c3 = u0 + l6
	l7 = *(*int32)(unsafe.Add(a, uint32(P+c3<<2)))
	if l7 == 0 {
		goto e8
	}
	gk = l7
	gl = c3
e9:
	if gk&(aa^-1) != gj<<(uint(cU)%32) {
		goto ai
	}
	gm = h + gk&aa<<2 - 4
	gn = c0
	l8 = n + 1
fa:
	u1 = *(*int32)(unsafe.Add(a, uint32(gm)))
	u2 = *(*int32)(unsafe.Add(a, uint32(gn)))
	if u1 != u2 {
		goto ai
	}
	l9 = 4
	ma = 1
	mb = l8 - ma
	if ma < mb {
		gm = gm + l9
		gn = gn + l9
		l8 = mb
		goto fa
	}
	gq = gl
	goto af
b7:
	lx = *(*int32)(unsafe.Add(a, uint32(l0)))
	ga = lx + O<<2
	l = *(*int32)(unsafe.Add(a, uint32(ga)))
	ly = l
	lz = n - 8
fb:
	ab = 37
	lA = (((((((ly*ab+l)*ab+l)*ab+l)*ab+l)*ab+l)*ab+l)*ab+l)*ab + l
	lB = lz - 8
	if lB != 0 {
		ly = lA
		lz = lB
		goto fb
	}
	lC = lA
	lD = 7
fc:
	gb = lC*37 + l
	lE = lD - 1
	if lE != 0 {
		lC = gb
		lD = lE
		goto fc
	}
	lF = 1
	uR = base.I32_rem_u_s(gb, aJ-lF)
	cW = uR + lF
	lG = *(*int32)(unsafe.Add(a, uint32(P+cW<<2)))
	if lG == 0 {
		goto fd
	}
	gc = lG
	gd = cW
fe:
	if gb<<(uint(cU)%32) == gc&(aa^-1) {
		goto ff
	}
fg:
	gf = base.I32_rem_u_s(gd+cW, aJ)
	lK = *(*int32)(unsafe.Add(a, uint32(P+gf<<2)))
	if lK != 0 {
		gc = lK
		gd = gf
		goto fe
	}
	mQ = gf
	goto ae
fd:
	mQ = cW
	goto ae
ff:
	lH = h + gc&aa<<2 - 4
	lI = lH + n<<2
	cX = lH
fh:
	uS = *(*int32)(unsafe.Add(a, uint32(cX)))
	if l == uS {
		goto fi
	}
	lJ = cX
fj:
	if lJ == lI {
		gH = gd
		goto Z
	}
	goto fg
fi:
	ge = cX + 4
	if uint32(ge) < uint32(lI) {
		cX = ge
		goto fh
	}
	lJ = ge
	goto fj
e2:
	lM = lL
	goto e3
e4:
	lX = lP
	lY = 1
	goto e6
e8:
	mg = c3
	goto ah
fk:
	mg = gp
	goto ah
ai:
	gp = base.I32_rem_u_s(gl+c3, aJ)
	mc = *(*int32)(unsafe.Add(a, uint32(P+gp<<2)))
	if mc != 0 {
		gk = mc
		gl = gp
		goto e9
	}
	goto fk
ag:
	c4 = n
fl:
	gr = c4 - 1
	gs = h + (g-gr)<<2
	gt = c0
	mi = c4
fm:
	u6 = *(*int32)(unsafe.Add(a, uint32(gs)))
	u7 = *(*int32)(unsafe.Add(a, uint32(gt)))
	if u6 == u7 {
		goto fn
	}
	if base.B2i32(c4 < 3) == 0 {
		c4 = gr
		goto fl
	}
	ac = 0
fo:
	*(*int32)(unsafe.Add(a, uint32(gg))) = g - ac
	if n <= ac {
		c8 = g
		goto aj
	}
	c5 = (0 - ac) & 3
	if c5 != 0 {
		goto fp
	}
	c6 = g
	gw = ac
fq:
	if 4294967292 < uint32(ac-n) {
		c8 = c6
		goto aj
	}
	mq = 2
	aK = h + c6<<(uint(mq)%32)
	aL = cY + (cZ + gw<<(uint(mq)%32))
	mr = n - gw
	ms = c6
fr:
	u9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = u9
	c7 = 4
	va = *(*int32)(unsafe.Add(a, uint32(aL+c7)))
	*(*int32)(unsafe.Add(a, uint32(aK+c7))) = va
	mt = 8
	vb = *(*int32)(unsafe.Add(a, uint32(aL+mt)))
	*(*int32)(unsafe.Add(a, uint32(aK+mt))) = vb
	mu = 12
	vc = *(*int32)(unsafe.Add(a, uint32(aL+mu)))
	*(*int32)(unsafe.Add(a, uint32(aK+mu))) = vc
	mv = 16
	mw = ms + c7
	mx = mr - c7
	if mx != 0 {
		aK = aK + mv
		aL = aL + mv
		mr = mx
		ms = mw
		goto fr
	}
	c8 = mw
aj:
	my = *(*int32)(unsafe.Add(a, uint32(d)+20))
	mz = g - my
	gx = mz | mz>>31
	mA = c8 - my
	if gx < mA {
		goto fs
	}
ft:
	aS = c8
	goto m
fn:
	mj = 4
	mk = 1
	ml = mi - mk
	if mk < ml {
		gs = gs + mj
		gt = gt + mj
		mi = ml
		goto fm
	}
	ac = gr
	goto fo
fp:
	mm = 2
	gu = h + g<<(uint(mm)%32)
	gv = cY + (ac<<(uint(mm)%32) + cZ)
	mn = c5
fu:
	u8 = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = u8
	mo = 4
	mp = mn - 1
	if mp != 0 {
		gu = gu + mo
		gv = gv + mo
		mn = mp
		goto fu
	}
	c6 = c5 + g
	gw = c5 + ac
	goto fq
fs:
	gy = *(*int32)(unsafe.Add(a, uint32(d)))
	bG = gx + 1
	gz = gx<<2 + h + 8
fv:
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	mB = h + bG<<2
	vd = *(*int32)(unsafe.Add(a, uint32(mB)))
	gA = bG + 1
	gB = gz
	mC = vd
	mD = gA
fw:
	ve = *(*int32)(unsafe.Add(a, uint32(gB)))
	gC = ve + mC*37
	mE = mD + 1
	if mE < c9+bG {
		gB = gB + 4
		mC = gC
		mD = mE
		goto fw
	}
	vf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	mF = gC << (uint(vf) % 32)
	mG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	mH = 1
	vg = base.I32_rem_u_s(gC, mG-mH)
	da = vg + mH
	mI = *(*int32)(unsafe.Add(a, uint32(gy+da<<2)))
	if mI == 0 {
		goto fx
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gD = mI
	db = da
fy:
	if gD&(mJ^-1) != mF {
		goto ak
	}
	if 0 < c9 {
		goto fz
	}
	if c9 == 0 {
		dc = db
		goto al
	}
ak:
	gG = base.I32_rem_s(db+da, mG)
	mO = *(*int32)(unsafe.Add(a, uint32(gy+gG<<2)))
	if mO != 0 {
		gD = mO
		db = gG
		goto fy
	}
	mP = gG
fA:
	dc = mP ^ -1
al:
	if dc < 0 {
		goto fB
	}
fC:
	if bG < mA {
		bG = gA
		gz = gz + 4
		goto fv
	}
	goto ft
fx:
	mP = da
	goto fA
fz:
	gE = h + gD&mJ<<2 - 4
	gF = mB
	mK = c9 + 1
fD:
	vh = *(*int32)(unsafe.Add(a, uint32(gE)))
	vi = *(*int32)(unsafe.Add(a, uint32(gF)))
	if vh != vi {
		goto ak
	}
	mL = 4
	mM = 1
	mN = mK - mM
	if mM < mN {
		gE = gE + mL
		gF = gF + mL
		mK = mN
		goto fD
	}
	dc = db
	goto al
fB:
	*(*int32)(unsafe.Add(a, uint32(gy+(dc^-1)<<2))) = int32(int64(gA) | int64(mF))
	goto fC
eL:
	Q = -1
	goto eM
aa:
	*(*int32)(unsafe.Add(a, uint32(ga))) = mV
	aS = g
	goto m
e:
	if aP == 0 {
		goto ab
	}
	mV = aQ
	goto aa
fE:
	aP = mU
	aQ = aO
	goto e
eP:
	if uint32(gJ) < uint32(w) {
		gI = gI + 16
		gJ = gJ + 4
		goto eO
	}
	goto eQ
fF:
	mU = base.B2i32(-2 < aN)
	if aN < -1 {
		aP = mU
		aQ = aO
		goto e
	}
	if aO < cV {
		aM = aO
		goto eN
	}
	goto fE
eS:
	gM = aO
	goto eV
eU:
	mT = gL - 1
	if mT != 1-n {
		gK = gK + 4
		gL = mT
		goto eT
	}
	goto fF
eX:
	gQ = h + g<<2
	mZ = 0 - g
	m0 = mY
fG:
	*(*int32)(unsafe.Add(a, uint32(gQ))) = l
	m1 = 1
	gR = mZ - m1
	m2 = m0 - m1
	if m2 != 0 {
		gQ = gQ + 4
		mZ = gR
		m0 = m2
		goto fG
	}
	m3 = 0
	m4 = m3 - (gR + am)
	de = m3 - gR
	goto eY
e0:
	gU = *(*int32)(unsafe.Add(a, uint32(d)))
	bH = gT + 1
	gV = gT<<2 + h + 8
fH:
	dg = *(*int32)(unsafe.Add(a, uint32(d)+20))
	nc = h + bH<<2
	vn = *(*int32)(unsafe.Add(a, uint32(nc)))
	gW = bH + 1
	gX = gV
	nd = vn
	ne = gW
fI:
	vo = *(*int32)(unsafe.Add(a, uint32(gX)))
	gY = vo + nd*37
	nf = ne + 1
	if nf < dg+bH {
		gX = gX + 4
		nd = gY
		ne = nf
		goto fI
	}
	vp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ng = gY << (uint(vp) % 32)
	nh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ni = 1
	vq = base.I32_rem_u_s(gY, nh-ni)
	dh = vq + ni
	nj = *(*int32)(unsafe.Add(a, uint32(gU+dh<<2)))
	if nj == 0 {
		goto fJ
	}
	nk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gZ = nj
	di = dh
fK:
	if gZ&(nk^-1) != ng {
		goto am
	}
	if 0 < dg {
		goto fL
	}
	if dg == 0 {
		dj = di
		goto an
	}
am:
	g2 = base.I32_rem_s(di+dh, nh)
	np = *(*int32)(unsafe.Add(a, uint32(gU+g2<<2)))
	if np != 0 {
		gZ = np
		di = g2
		goto fK
	}
	nq = g2
fM:
	dj = nq ^ -1
an:
	if dj < 0 {
		goto fN
	}
fO:
	if bH < nb {
		bH = gW
		gV = gV + 4
		goto fH
	}
	goto e1
fJ:
	nq = dh
	goto fM
fL:
	g0 = h + gZ&nk<<2 - 4
	g1 = nc
	nl = dg + 1
fP:
	vr = *(*int32)(unsafe.Add(a, uint32(g0)))
	vs = *(*int32)(unsafe.Add(a, uint32(g1)))
	if vr != vs {
		goto am
	}
	nm = 4
	nn = 1
	no = nl - nn
	if nn < no {
		g0 = g0 + nm
		g1 = g1 + nm
		nl = no
		goto fP
	}
	dj = di
	goto an
fN:
	*(*int32)(unsafe.Add(a, uint32(gU+(dj^-1)<<2))) = int32(int64(gW) | int64(ng))
	goto fO
ca:
	*(*int32)(unsafe.Add(a, uint32(q))) = 8
	c = e
	ax = A
	z = B
	ai = q
	T = b
	r = g4
	ay = C
	az = t
	U = D
	goto d
cb:
	nv = 1048575
	goto cc
cd:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 32767
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = bI
	c = e
	ax = A
	z = B
	ai = q
	T = b
	r = bJ
	ay = C
	az = t
	U = D
	goto d
cf:
	g7 = *(*int32)(unsafe.Add(a, uint32(b)))
	dl = bM
	g8 = b + 5314
fQ:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	nC = 1
	nD = nA + dl<<(uint(nC)%32)
	vC = int32(*(*uint16)(unsafe.Add(a, uint32(nD))))
	dn = dl + nC
	g9 = g8
	nE = vC
	nF = dn
fR:
	vD = int32(*(*uint16)(unsafe.Add(a, uint32(g9))))
	ha = vD + nE*37
	nG = nF + 1
	if nG < dm+dl {
		g9 = g9 + 2
		nE = ha
		nF = nG
		goto fR
	}
	vE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	nH = ha << (uint(vE) % 32)
	nI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	nJ = 1
	vF = base.I32_rem_u_s(ha, nI-nJ)
	do = vF + nJ
	nK = *(*int32)(unsafe.Add(a, uint32(g7+do<<2)))
	if nK == 0 {
		goto fS
	}
	nL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hb = nK
	dp = do
fT:
	if hb&(nL^-1) != nH {
		goto ao
	}
	if 0 < dm {
		goto fU
	}
	if dm == 0 {
		dq = dp
		goto ap
	}
ao:
	he = base.I32_rem_s(dp+do, nI)
	nQ = *(*int32)(unsafe.Add(a, uint32(g7+he<<2)))
	if nQ != 0 {
		hb = nQ
		dp = he
		goto fT
	}
	nR = he
fV:
	dq = nR ^ -1
ap:
	if dq < 0 {
		goto fW
	}
fX:
	if dn != nB+1 {
		dl = dn
		g8 = g8 + 2
		goto fQ
	}
	goto cg
fS:
	nR = do
	goto fV
fU:
	hc = nA + hb&nL<<1 - 2
	hd = nD
	nM = dm + 1
fY:
	vG = int32(*(*uint16)(unsafe.Add(a, uint32(hc))))
	vH = int32(*(*uint16)(unsafe.Add(a, uint32(hd))))
	if vG != vH {
		goto ao
	}
	nN = 2
	nO = 1
	nP = nM - nO
	if nO < nP {
		hc = hc + nN
		hd = hd + nN
		nM = nP
		goto fY
	}
	dq = dp
	goto ap
fW:
	*(*int32)(unsafe.Add(a, uint32(g7+(dq^-1)<<2))) = int32(int64(dn) | int64(nH))
	goto fX
ch:
	nS = *(*int32)(unsafe.Add(a, uint32(e)))
	vK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bP = nS + int32(uint32(t)>>2)&16384
	an = bO
	aU = hf
	aV = vK
	bQ = bM
fZ:
	dr = *(*int32)(unsafe.Add(a, uint32(e)+24))
	nT = 0
	hg = nT
	nU = 1
	nV = nT
f0:
	ds = hg + bP
	nW = *(*int32)(unsafe.Add(a, uint32(ds+12)))
	nX = *(*int32)(unsafe.Add(a, uint32(ds+8)))
	nY = *(*int32)(unsafe.Add(a, uint32(ds+4)))
	nZ = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = nW | (nX | (nY | (nZ | nV)))
	n0 = base.B2i32(dr == nW) & base.B2i32(dr == nX) & base.B2i32(dr == nY) & base.B2i32(dr == nZ) & nU
	n1 = hg + 16
	if n1 != 128 {
		hg = n1
		nU = n0
		nV = dt
		goto f0
	}
	if n0 != 0 {
		goto f1
	}
	if uint32(dt) <= 65535 {
		goto f2
	}
	v1 = 3
	*(*uint8)(unsafe.Add(a, uint32(an+N))) = uint8(v1)
	aX = aU + 36
	bR = aV
	aY = 1
n:
	oe = an + 32
	if oe < bN {
		bP = bP + 128
		an = oe
		aU = aX
		aV = bR
		bQ = aY
		goto fZ
	}
	of = aX
	bS = aY
	goto ci
f1:
	n2 = 0
	*(*uint8)(unsafe.Add(a, uint32(an+N))) = uint8(n2)
	if n2 <= aV {
		aX = aU
		bR = aV
		aY = bQ
		goto n
	}
	vL = base.B2i32(65535 < uint32(dt))
	if 65535 < uint32(dt) {
		goto f3
	}
	n3 = 32
f4:
	aX = n3 + aU
	bR = 0
	aY = vL | bQ
	goto n
f3:
	n3 = 36
	goto f4
f2:
	n4 = nS + an<<2
	vM = *(*int32)(unsafe.Add(a, uint32(n4)))
	du = -112
	n5 = vM
f5:
	hh = 37
	dv = du + bP
	vN = *(*int32)(unsafe.Add(a, uint32(dv+116)))
	vO = *(*int32)(unsafe.Add(a, uint32(dv+120)))
	vP = *(*int32)(unsafe.Add(a, uint32(dv+124)))
	hi = ((n5*hh+vN)*hh+vO)*hh + vP
	if du != 0 {
		goto f6
	}
	vR = base.I32_rem_u_s(hi, int32(6006))
	hj = vR + 1
	n6 = *(*int32)(unsafe.Add(a, uint32(C+hj<<2)))
	if n6 != 0 {
		goto f7
	}
f8:
	od = an + N
f9:
	v0 = 2
	*(*uint8)(unsafe.Add(a, uint32(od))) = uint8(v0)
	aX = aU + 32
	bR = aV
	aY = bQ
	goto n
f6:
	vQ = *(*int32)(unsafe.Add(a, uint32(dv+128)))
	du = du + 16
	n5 = vQ + hi*37
	goto f5
f7:
	hk = n6
	n7 = hj
ga:
	if hk&-4096 != hi<<12 {
		goto h
	}
	hl = hk & 4095
	aW = hl<<1 + b + 5310
	hm = 0
gb:
	dw = hm + bP
	vS = *(*int32)(unsafe.Add(a, uint32(dw)))
	vT = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	if vS != vT {
		goto h
	}
	vU = *(*int32)(unsafe.Add(a, uint32(dw+4)))
	vV = int32(*(*uint16)(unsafe.Add(a, uint32(aW+2))))
	if vU != vV {
		goto h
	}
	vW = *(*int32)(unsafe.Add(a, uint32(dw+8)))
	vX = int32(*(*uint16)(unsafe.Add(a, uint32(aW+4))))
	if vW != vX {
		goto h
	}
	vY = *(*int32)(unsafe.Add(a, uint32(dw+12)))
	vZ = int32(*(*uint16)(unsafe.Add(a, uint32(aW+6))))
	if vY != vZ {
		goto h
	}
	n8 = hm + 16
	if n8 != 128 {
		aW = aW + 8
		hm = n8
		goto gb
	}
	n9 = an + N
	if hl == 0 {
		od = n9
		goto f9
	}
	oa = 1
	*(*uint8)(unsafe.Add(a, uint32(n9))) = uint8(oa)
	*(*int32)(unsafe.Add(a, uint32(n4))) = hl - oa
	aX = aU
	bR = aV
	aY = bQ
	goto n
h:
	ob = base.I32_rem_u_s(n7+hj, int32(6007))
	oc = *(*int32)(unsafe.Add(a, uint32(C+ob<<2)))
	if oc != 0 {
		hk = oc
		n7 = ob
		goto ga
	}
	goto f8
cj:
	*(*int32)(unsafe.Add(a, uint32(q))) = 7
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = bI
	c = e
	ax = A
	z = B
	ai = q
	T = b
	r = 0
	ay = C
	az = t
	U = D
	goto d
ck:
	base.MemoryCopy(m, hn, b+5312, oi)
	goto cl
cm:
	x = 6007
	bT = 12
	ao = 4095
	goto K
cn:
	x = 50021
	bT = 15
	ao = 32767
	goto K
co:
	oj = 200003
	goto cp
cq:
	ok = 17
	goto cr
cs:
	ol = 131071
	goto ct
cv:
	*(*int32)(unsafe.Add(a, uint32(q))) = 7
	q0 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = bI
	c = e
	ax = A
	z = B
	ai = q
	T = b
	r = q0
	ay = q0
	az = t
	U = D
	goto d
cu:
	hp = x << 2
	F = C
	goto cw
cx:
	base.MemoryFill(m, F, int32(0), hp)
	goto cy
gc:
	*(*int32)(unsafe.Add(a, uint32(q))) = 7
	qZ = 0
	bZ = e
	eH = A
	eI = B
	eJ = q
	eK = b
	eL = qZ
	eM = F
	eN = qZ
	eO = t
	eP = D
	goto t
cz:
	if E <= 4129 {
		goto gd
	}
	if uint32(E) <= 32801 {
		goto ge
	}
	if uint32(E) <= 131105 {
		goto gf
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 9007194959773717
	dx = 2097151
	dy = 21
	ap = 1500007
w:
	Fn25407(m, 0)
	a = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		goto a
	}
	hq = ap << 2
	dz = Fn25405(m, hq)
	a = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = dz
	if dz == 0 {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ap
	if hq != 0 {
		goto gg
	}
gh:
	oo = 36
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = oo
	aq = dz
	hr = ap
	dA = dx
	op = dy
	hs = oo
	goto cA
gd:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 17587891077132
	dx = 4095
	dy = 12
	ap = 6007
	goto w
ge:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 140733193388047
	dx = 32767
	dy = 15
	ap = 50021
	goto w
gf:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 562945658454033
	dx = 131071
	dy = 17
	ap = 200003
	goto w
gg:
	base.MemoryFill(m, dz, int32(0), hq)
	goto gh
cB:
	q8 = ht
	er = k
	bV = 0
	goto cI
M:
	wb = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ov = f << 1
	G = wb + aZ
	hw = ov
	ow = ar
gi:
	R = hw + ad
	ox = 2
	oy = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*uint16)(unsafe.Add(a, uint32(R+ox))) = uint16(oy)
	hx = 4
	oz = *(*int32)(unsafe.Add(a, uint32(G+hx)))
	*(*uint16)(unsafe.Add(a, uint32(R+hx))) = uint16(oz)
	oA = 6
	dB = 8
	oB = *(*int32)(unsafe.Add(a, uint32(G+dB)))
	*(*uint16)(unsafe.Add(a, uint32(R+oA))) = uint16(oB)
	dC = 12
	oC = *(*int32)(unsafe.Add(a, uint32(G+dC)))
	*(*uint16)(unsafe.Add(a, uint32(R+dB))) = uint16(oC)
	oD = 10
	hy = 16
	oE = *(*int32)(unsafe.Add(a, uint32(G+hy)))
	*(*uint16)(unsafe.Add(a, uint32(R+oD))) = uint16(oE)
	oF = *(*int32)(unsafe.Add(a, uint32(G+20)))
	*(*uint16)(unsafe.Add(a, uint32(R+dC))) = uint16(oF)
	oG = 14
	oH = *(*int32)(unsafe.Add(a, uint32(G+24)))
	*(*uint16)(unsafe.Add(a, uint32(R+oG))) = uint16(oH)
	oI = *(*int32)(unsafe.Add(a, uint32(G+28)))
	*(*uint16)(unsafe.Add(a, uint32(R+hy))) = uint16(oI)
	wc = int32(uint32(oI)>>(uint(hy)%32))&3 | (int32(uint32(oH)>>(uint(oG)%32))&dC | (int32(uint32(oF)>>(uint(dC)%32))&48 | (int32(uint32(oE)>>(uint(oD)%32))&192 | (int32(uint32(oC)>>(uint(dB)%32))&768 | (int32(uint32(oB)>>(uint(oA)%32))&3072 | (int32(uint32(oz)>>(uint(hx)%32))&12288 | int32(uint32(oy)>>(uint(ox)%32))&49152))))))
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(wc)
	oJ = ow + dB
	if uint32(oJ) < uint32(ar+32) {
		G = G + 32
		hw = hw + 18
		ow = oJ
		goto gi
	}
	a1 = ad + ov
	wd = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	hz = a1 + 2
	oK = wd
	oL = f + 1
gj:
	we = int32(*(*uint16)(unsafe.Add(a, uint32(hz))))
	hA = we + oK*37
	oM = oL + 1
	if oM < f+hs {
		hz = hz + 2
		oK = hA
		oL = oM
		goto gj
	}
	wf = base.I32_rem_u_s(hA, hr-hu)
	dD = wf + 1
	oN = *(*int32)(unsafe.Add(a, uint32(aq+dD<<2)))
	if oN == 0 {
		goto gk
	}
	hB = oN
	dE = dD
gl:
	if hB&(dA^oq) != hA<<(uint(op)%32) {
		goto aq
	}
	if bS&1 == 0 {
		dF = dE
		goto ar
	}
	hC = ad + hB&dA<<1 - 2
	hD = a1
	oO = hs + hu
gm:
	wg = int32(*(*uint16)(unsafe.Add(a, uint32(hC))))
	wh = int32(*(*uint16)(unsafe.Add(a, uint32(hD))))
	if wg != wh {
		goto aq
	}
	oP = 2
	oQ = 1
	oR = oO - oQ
	if oQ < oR {
		hC = hC + oP
		hD = hD + oP
		oO = oR
		goto gm
	}
	dF = dE
ar:
	if dF < 0 {
		goto as
	}
	wi = *(*int32)(unsafe.Add(a, uint32(aq+dF<<2)))
	oU = wi & dA
	if oU <= 0 {
		goto as
	}
	pR = oU - 1
	pS = f
gn:
	ag = pR | 32768
	av = pS
	aw = ou
	goto g
L:
	switch os {
	case 0:
		ag = or
		av = f
		aw = a0
		goto g
	case 1:
	case 2:
		d1 = a0
		goto cD
	default:
		ou = a0
		goto M
	}
	v9 = *(*int32)(unsafe.Add(a, uint32(e)))
	wa = *(*int32)(unsafe.Add(a, uint32(v9+ar<<2)))
	ag = wa
	av = f
	aw = a0
	goto g
at:
	dF = oT ^ -1
	goto ar
gk:
	oT = dD
	goto at
gp:
	oT = hE
	goto at
aq:
	hE = base.I32_rem_s(dE+dD, hr)
	oS = *(*int32)(unsafe.Add(a, uint32(aq+hE<<2)))
	if oS != 0 {
		hB = oS
		dE = hE
		goto gl
	}
	goto gp
as:
	if k == f {
		hK = k
		goto x
	}
	hF = -70
	hG = -68
	hH = 36
	as = 35
gq:
	dG = a1
	oV = hH
gr:
	wj = int32(*(*uint16)(unsafe.Add(a, uint32(dG+hF))))
	wk = int32(*(*uint16)(unsafe.Add(a, uint32(dG))))
	if wj != wk {
		goto gs
	}
	o2 = 1
	o3 = oV - o2
	if o2 < o3 {
		dG = dG + 2
		oV = o3
		goto gr
	}
	bU = f - as
	ae = as
gt:
	if ae <= 0 {
		hK = bU
		goto x
	}
	if 35 < uint32(ae) {
		goto gu
	}
	dI = (0 - ae) & 3
	if dI != 0 {
		goto gv
	}
	dK = f
	hI = ae
gw:
	if 32 < uint32(ae) {
		a4 = dK
		dM = bU
		goto y
	}
	hJ = 1
	a2 = ad + (f<<(uint(hJ)%32) + hI<<(uint(hJ)%32))
	a3 = ad + dK<<(uint(hJ)%32)
	o6 = dK
	o7 = 36 - hI
gx:
	wo = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	*(*uint16)(unsafe.Add(a, uint32(a3))) = uint16(wo)
	o8 = 2
	wp = int32(*(*uint16)(unsafe.Add(a, uint32(a2+o8))))
	*(*uint16)(unsafe.Add(a, uint32(a3+o8))) = uint16(wp)
	dL = 4
	wq = int32(*(*uint16)(unsafe.Add(a, uint32(a2+dL))))
	*(*uint16)(unsafe.Add(a, uint32(a3+dL))) = uint16(wq)
	o9 = 6
	wr = int32(*(*uint16)(unsafe.Add(a, uint32(a2+o9))))
	*(*uint16)(unsafe.Add(a, uint32(a3+o9))) = uint16(wr)
	pa = 8
	pb = o6 + dL
	pc = o7 - dL
	if pc != 0 {
		a2 = a2 + pa
		a3 = a3 + pa
		o6 = pb
		o7 = pc
		goto gx
	}
	a4 = pb
	dM = bU
y:
	pd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	pe = f - pd + 1
	if pe < k {
		goto gy
	}
	dN = pe
gz:
	pf = a4 - pd
	if dN <= pf {
		goto gA
	}
gB:
	if bS&1 != 0 {
		goto gC
	}
gD:
	pR = dM
	pS = a4
	goto gn
x:
	a4 = f + 36
	dM = hK
	goto y
gs:
	if uint32(as) < 2 {
		goto gE
	}
	oW = as - 1
	dH = a1
	oX = as
gF:
	wl = int32(*(*uint16)(unsafe.Add(a, uint32(dH+hG))))
	wm = int32(*(*uint16)(unsafe.Add(a, uint32(dH))))
	if wl != wm {
		goto gG
	}
	o0 = 1
	o1 = oX - o0
	if o0 < o1 {
		dH = dH + 2
		oX = o1
		goto gF
	}
	bU = f - oW
	ae = oW
	goto gt
gE:
	hK = f
	goto x
gG:
	oY = 4
	oZ = 2
	hF = hF + oY
	hG = hG + oY
	hH = hH - oZ
	as = as - oZ
	goto gq
gu:
	a4 = f
	dM = bU
	goto y
gv:
	o4 = dI
	dJ = a1
gH:
	wn = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1+dJ))))
	*(*uint16)(unsafe.Add(a, uint32(dJ))) = uint16(wn)
	o5 = o4 - 1
	if o5 != 0 {
		o4 = o5
		dJ = dJ + 2
		goto gH
	}
	dK = dI + f
	hI = dI + ae
	goto gw
gy:
	dN = k
	goto gz
gA:
	pg = 1
	hL = *(*int32)(unsafe.Add(a, uint32(b)))
	dO = dN
	hM = dN<<(uint(pg)%32) + ad + 2
gI:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ph = 1
	pi = ad + dO<<(uint(ph)%32)
	ws = int32(*(*uint16)(unsafe.Add(a, uint32(pi))))
	dQ = dO + ph
	hN = hM
	pj = ws
	pk = dQ
gJ:
	wt = int32(*(*uint16)(unsafe.Add(a, uint32(hN))))
	hO = wt + pj*37
	pl = pk + 1
	if pl < dP+dO {
		hN = hN + 2
		pj = hO
		pk = pl
		goto gJ
	}
	wu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	pm = hO << (uint(wu) % 32)
	pn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	po = 1
	wv = base.I32_rem_u_s(hO, pn-po)
	dR = wv + po
	pp = *(*int32)(unsafe.Add(a, uint32(hL+dR<<2)))
	if pp == 0 {
		goto gK
	}
	pq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hP = pp
	dS = dR
gL:
	if hP&(pq^-1) != pm {
		goto au
	}
	if 0 < dP {
		goto gM
	}
	if dP == 0 {
		dT = dS
		goto av
	}
au:
	hS = base.I32_rem_s(dS+dR, pn)
	pv = *(*int32)(unsafe.Add(a, uint32(hL+hS<<2)))
	if pv != 0 {
		hP = pv
		dS = hS
		goto gL
	}
	pw = hS
gN:
	dT = pw ^ -1
av:
	if dT < 0 {
		goto gO
	}
gP:
	if dQ != pf+pg {
		dO = dQ
		hM = hM + 2
		goto gI
	}
	goto gB
gK:
	pw = dR
	goto gN
gM:
	hQ = ad + hP&pq<<1 - 2
	hR = pi
	pr = dP + 1
gQ:
	ww = int32(*(*uint16)(unsafe.Add(a, uint32(hQ))))
	wx = int32(*(*uint16)(unsafe.Add(a, uint32(hR))))
	if ww != wx {
		goto au
	}
	ps = 2
	pt = 1
	pu = pr - pt
	if pt < pu {
		hQ = hQ + ps
		hR = hR + ps
		pr = pu
		goto gQ
	}
	dT = dS
	goto av
gO:
	*(*int32)(unsafe.Add(a, uint32(hL+(dT^-1)<<2))) = int32(int64(dQ) | int64(pm))
	goto gP
gC:
	hT = *(*int32)(unsafe.Add(a, uint32(e)+48))
	px = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	py = f - px + 1
	if py < k {
		goto gR
	}
	dU = py
gS:
	pz = a4 - px
	if dU <= pz {
		goto gT
	}
gU:
	goto gD
gR:
	dU = k
	goto gS
gT:
	pA = 1
	hU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	dV = dU
	hV = dU<<(uint(pA)%32) + hT + 2
gV:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	pB = 1
	pC = hT + dV<<(uint(pB)%32)
	wy = int32(*(*uint16)(unsafe.Add(a, uint32(pC))))
	dX = dV + pB
	hW = hV
	pD = wy
	pE = dX
gW:
	wz = int32(*(*uint16)(unsafe.Add(a, uint32(hW))))
	hX = wz + pD*37
	pF = pE + 1
	if pF < dW+dV {
		hW = hW + 2
		pD = hX
		pE = pF
		goto gW
	}
	wA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	pG = hX << (uint(wA) % 32)
	pH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	pI = 1
	wB = base.I32_rem_u_s(hX, pH-pI)
	dY = wB + pI
	pJ = *(*int32)(unsafe.Add(a, uint32(hU+dY<<2)))
	if pJ == 0 {
		goto gX
	}
	pK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	hY = pJ
	dZ = dY
gY:
	if hY&(pK^-1) != pG {
		goto aw
	}
	if 0 < dW {
		goto gZ
	}
	if dW == 0 {
		d0 = dZ
		goto ax
	}
aw:
	h1 = base.I32_rem_s(dZ+dY, pH)
	pP = *(*int32)(unsafe.Add(a, uint32(hU+h1<<2)))
	if pP != 0 {
		hY = pP
		dZ = h1
		goto gY
	}
	pQ = h1
g0:
	d0 = pQ ^ -1
ax:
	if d0 < 0 {
		goto g1
	}
g2:
	if dX != pz+pA {
		dV = dX
		hV = hV + 2
		goto gV
	}
	goto gU
gX:
	pQ = dY
	goto g0
gZ:
	hZ = hT + hY&pK<<1 - 2
	h0 = pC
	pL = dW + 1
g3:
	wC = int32(*(*uint16)(unsafe.Add(a, uint32(hZ))))
	wD = int32(*(*uint16)(unsafe.Add(a, uint32(h0))))
	if wC != wD {
		goto aw
	}
	pM = 2
	pN = 1
	pO = pL - pN
	if pN < pO {
		hZ = hZ + pM
		h0 = h0 + pM
		pL = pO
		goto g3
	}
	d0 = dZ
	goto ax
g1:
	*(*int32)(unsafe.Add(a, uint32(hU+(d0^-1)<<2))) = int32(int64(dX) | int64(pG))
	goto g2
cF:
	pU = 16
	wI = *(*int32)(unsafe.Add(a, uint32(d5+pU)))
	d4 = d4 + pU
	pT = wI + h3*37
	goto cE
s:
	if f == k {
		goto g4
	}
	at = 31
	h8 = 32
g5:
	p0 = f - at
	h9 = af + p0<<1
	ia = d3
	p1 = h8
g6:
	wS = *(*int32)(unsafe.Add(a, uint32(ia)))
	wT = int32(*(*uint16)(unsafe.Add(a, uint32(h9))))
	if wS != wT {
		goto g7
	}
	p2 = 1
	p3 = p1 - p2
	if p2 < p3 {
		h9 = h9 + 2
		ia = ia + 4
		p1 = p3
		goto g6
	}
	id = p0
	ie = at
g8:
	if 31 < ie {
		a8 = f
		eb = id
		goto ay
	}
	d7 = id
	au = ie
az:
	d8 = (0 - au) & 3
	if d8 != 0 {
		goto g9
	}
	d9 = f
	ii = au
ha:
	if uint32(au-29) < 3 {
		a8 = d9
		eb = d7
		goto ay
	}
	a6 = af + d9<<1
	a7 = d2 + (aZ + ii<<2)
	qd = 32 - ii
	qe = d9
hb:
	wX = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*uint16)(unsafe.Add(a, uint32(a6))) = uint16(wX)
	ea = 4
	wY = *(*int32)(unsafe.Add(a, uint32(a7+ea)))
	*(*uint16)(unsafe.Add(a, uint32(a6+2))) = uint16(wY)
	qf = 8
	wZ = *(*int32)(unsafe.Add(a, uint32(a7+qf)))
	*(*uint16)(unsafe.Add(a, uint32(a6+ea))) = uint16(wZ)
	w0 = *(*int32)(unsafe.Add(a, uint32(a7+12)))
	*(*uint16)(unsafe.Add(a, uint32(a6+6))) = uint16(w0)
	qg = qe + ea
	qh = qd - ea
	if qh != 0 {
		a6 = a6 + qf
		a7 = a7 + 16
		qd = qh
		qe = qg
		goto hb
	}
	a8 = qg
	eb = d7
ay:
	qi = *(*int32)(unsafe.Add(a, uint32(b)+20))
	qj = f - qi + 1
	if qj < k {
		goto hc
	}
	ec = qj
hd:
	qk = a8 - qi
	if ec <= qk {
		goto he
	}
hf:
	if bS&1 == 0 {
		goto hg
	}
	ir = *(*int32)(unsafe.Add(a, uint32(e)+48))
	qC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	qD = f - qC + 1
	if qD < k {
		goto hh
	}
	ej = qD
hi:
	qE = a8 - qC
	if ej <= qE {
		goto hj
	}
hk:
	ag = eb
	av = a8
	aw = d1
	goto g
f:
	pY = base.I32_rem_u_s(pW+h4, x)
	pZ = *(*int32)(unsafe.Add(a, uint32(F+pY<<2)))
	if pZ != 0 {
		h5 = pZ
		pW = pY
		goto cG
	}
	goto s
g4:
	d7 = k
	au = 0
	goto az
g7:
	if uint32(at) < 2 {
		goto hl
	}
	p4 = 1
	p5 = at - p4
	p6 = f - p5
	ib = af + p6<<(uint(p4)%32)
	ic = d3
	p7 = at
hm:
	wU = *(*int32)(unsafe.Add(a, uint32(ic)))
	wV = int32(*(*uint16)(unsafe.Add(a, uint32(ib))))
	if wU != wV {
		goto hn
	}
	p9 = 1
	qa = p7 - p9
	if p9 < qa {
		ib = ib + 2
		ic = ic + 4
		p7 = qa
		goto hm
	}
	id = p6
	ie = p5
	goto g8
hl:
	d7 = f
	au = 0
	goto az
hn:
	p8 = 2
	at = at - p8
	h8 = h8 - p8
	goto g5
g9:
	ig = af + f<<1
	ih = d2 + (aZ + au<<2)
	qb = d8
ho:
	wW = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*uint16)(unsafe.Add(a, uint32(ig))) = uint16(wW)
	qc = qb - 1
	if qc != 0 {
		ig = ig + 2
		ih = ih + 4
		qb = qc
		goto ho
	}
	d9 = d8 + f
	ii = d8 + au
	goto ha
hc:
	ec = k
	goto hd
he:
	ql = 1
	ij = *(*int32)(unsafe.Add(a, uint32(b)))
	ed = ec
	ik = ec<<(uint(ql)%32) + af + 2
hp:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+20))
	qm = 1
	qn = af + ed<<(uint(qm)%32)
	w1 = int32(*(*uint16)(unsafe.Add(a, uint32(qn))))
	ef = ed + qm
	il = ik
	qo = w1
	qp = ef
hq:
	w2 = int32(*(*uint16)(unsafe.Add(a, uint32(il))))
	im = w2 + qo*37
	qq = qp + 1
	if qq < ee+ed {
		il = il + 2
		qo = im
		qp = qq
		goto hq
	}
	w3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	qr = im << (uint(w3) % 32)
	qs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	qt = 1
	w4 = base.I32_rem_u_s(im, qs-qt)
	eg = w4 + qt
	qu = *(*int32)(unsafe.Add(a, uint32(ij+eg<<2)))
	if qu == 0 {
		goto hr
	}
	qv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	in = qu
	eh = eg
hs:
	if in&(qv^-1) != qr {
		goto aA
	}
	if 0 < ee {
		goto ht
	}
	if ee == 0 {
		ei = eh
		goto aB
	}
aA:
	iq = base.I32_rem_s(eh+eg, qs)
	qA = *(*int32)(unsafe.Add(a, uint32(ij+iq<<2)))
	if qA != 0 {
		in = qA
		eh = iq
		goto hs
	}
	qB = iq
hu:
	ei = qB ^ -1
aB:
	if ei < 0 {
		goto hv
	}
hw:
	if ef != qk+ql {
		ed = ef
		ik = ik + 2
		goto hp
	}
	goto hf
hr:
	qB = eg
	goto hu
ht:
	io = af + in&qv<<1 - 2
	ip = qn
	qw = ee + 1
hx:
	w5 = int32(*(*uint16)(unsafe.Add(a, uint32(io))))
	w6 = int32(*(*uint16)(unsafe.Add(a, uint32(ip))))
	if w5 != w6 {
		goto aA
	}
	qx = 2
	qy = 1
	qz = qw - qy
	if qy < qz {
		io = io + qx
		ip = ip + qx
		qw = qz
		goto hx
	}
	ei = eh
	goto aB
hv:
	*(*int32)(unsafe.Add(a, uint32(ij+(ei^-1)<<2))) = int32(int64(ef) | int64(qr))
	goto hw
hg:
	ag = eb
	av = a8
	aw = d1
	goto g
hh:
	ej = k
	goto hi
hj:
	qF = 1
	is = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	ek = ej
	it = ej<<(uint(qF)%32) + ir + 2
hy:
	el = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	qG = 1
	qH = ir + ek<<(uint(qG)%32)
	w7 = int32(*(*uint16)(unsafe.Add(a, uint32(qH))))
	em = ek + qG
	iu = it
	qI = w7
	qJ = em
hz:
	w8 = int32(*(*uint16)(unsafe.Add(a, uint32(iu))))
	iv = w8 + qI*37
	qK = qJ + 1
	if qK < el+ek {
		iu = iu + 2
		qI = iv
		qJ = qK
		goto hz
	}
	w9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	qL = iv << (uint(w9) % 32)
	qM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	qN = 1
	xa = base.I32_rem_u_s(iv, qM-qN)
	en = xa + qN
	qO = *(*int32)(unsafe.Add(a, uint32(is+en<<2)))
	if qO == 0 {
		goto hA
	}
	qP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	iw = qO
	eo = en
hB:
	if iw&(qP^-1) != qL {
		goto aC
	}
	if 0 < el {
		goto hC
	}
	if el == 0 {
		ep = eo
		goto aD
	}
aC:
	iz = base.I32_rem_s(eo+en, qM)
	qU = *(*int32)(unsafe.Add(a, uint32(is+iz<<2)))
	if qU != 0 {
		iw = qU
		eo = iz
		goto hB
	}
	qV = iz
hD:
	ep = qV ^ -1
aD:
	if ep < 0 {
		goto hE
	}
hF:
	if em != qE+qF {
		ek = em
		it = it + 2
		goto hy
	}
	goto hk
hA:
	qV = en
	goto hD
hC:
	ix = ir + iw&qP<<1 - 2
	iy = qH
	qQ = el + 1
hG:
	xb = int32(*(*uint16)(unsafe.Add(a, uint32(ix))))
	xc = int32(*(*uint16)(unsafe.Add(a, uint32(iy))))
	if xb != xc {
		goto aC
	}
	qR = 2
	qS = 1
	qT = qQ - qS
	if qS < qT {
		ix = ix + qR
		iy = iy + qR
		qQ = qT
		goto hG
	}
	ep = eo
	goto aD
hE:
	*(*int32)(unsafe.Add(a, uint32(is+(ep^-1)<<2))) = int32(int64(em) | int64(qL))
	goto hF
cJ:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 32767
	goto cK
hH:
	q9 = 1
	xd = *(*int32)(unsafe.Add(a, uint32(e)+48))
	S = xd
	y = er
	ah = 0
	bW = 32
	iC = bJ
hI:
	es = bV - ah
	if bW <= es {
		goto hJ
	}
	rl = y - es
	if k <= rl {
		goto hK
	}
hL:
	H = es
z:
	if y != k {
		goto hM
	}
hN:
	ey = 0
hO:
	rv = y - ey
	if H <= ey {
		rz = rv
		iQ = y
		goto hP
	}
	ez = ey
	rw = rv
hQ:
	rx = (H - ez) << 1
	if rx != 0 {
		goto hR
	}
hS:
	rz = rw
	iQ = y + H - ez
hP:
	rA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	rB = y - rA + 1
	if rB < k {
		goto hT
	}
	eA = rB
hU:
	rC = iQ - rA
	if eA <= rC {
		goto hV
	}
hW:
	xC = *(*int32)(unsafe.Add(a, uint32(e)+48))
	rU = rz
	iZ = xC
	i0 = iQ
	i1 = H
hX:
	rV = 1
	*(*uint16)(unsafe.Add(a, uint32(iZ+iC<<(uint(rV)%32)))) = uint16(rU)
	rW = ah + i1
	if rW < bV {
		S = iZ
		y = i0
		ah = rW
		bW = i1
		iC = iC + rV
		goto hI
	}
	bZ = e
	eH = A
	eI = B
	eJ = q
	eK = b
	eL = i0
	eM = F
	eN = aq
	eO = t
	eP = D
	goto t
cL:
	if 0 < bV {
		goto hH
	}
	bZ = e
	eH = A
	eI = B
	eJ = q
	eK = b
	eL = er
	eM = F
	eN = aq
	eO = t
	eP = D
	goto t
aE:
	if 0 <= iK {
		rU = iK
		iZ = S
		i0 = y
		i1 = iL
		goto hX
	}
	H = iL
	goto z
hJ:
	iD = b + 928 + ah<<1
	xe = int32(*(*uint16)(unsafe.Add(a, uint32(iD))))
	et = 0
	ra = xe
hY:
	iE = 37
	eu = et + iD
	xf = int32(*(*uint16)(unsafe.Add(a, uint32(eu+2))))
	xg = int32(*(*uint16)(unsafe.Add(a, uint32(eu+4))))
	xh = int32(*(*uint16)(unsafe.Add(a, uint32(eu+6))))
	iF = ((ra*iE+xf)*iE+xg)*iE + xh
	if base.B2i32(et == 56) == 0 {
		goto hZ
	}
	xj = base.I32_rem_u_s(iF, x-q9)
	iG = xj + 1
	rc = *(*int32)(unsafe.Add(a, uint32(F+iG<<2)))
	if rc == 0 {
		H = bW
		goto z
	}
	iH = rc
	rd = iG
h0:
	if iH&(ao^-1) != iF<<(uint(bT)%32) {
		goto i
	}
	re = iH & ao
	ev = 0
h1:
	ew = ev + (S + re<<1 - 2)
	xk = int32(*(*uint16)(unsafe.Add(a, uint32(ew))))
	ex = ev + iD
	xl = int32(*(*uint16)(unsafe.Add(a, uint32(ex))))
	if xk != xl {
		goto i
	}
	rf = 2
	xm = int32(*(*uint16)(unsafe.Add(a, uint32(ew+rf))))
	xn = int32(*(*uint16)(unsafe.Add(a, uint32(ex+rf))))
	if xm != xn {
		goto i
	}
	rg = 4
	xo = int32(*(*uint16)(unsafe.Add(a, uint32(ew+rg))))
	xp = int32(*(*uint16)(unsafe.Add(a, uint32(ex+rg))))
	if xo != xp {
		goto i
	}
	rh = 6
	xq = int32(*(*uint16)(unsafe.Add(a, uint32(ew+rh))))
	xr = int32(*(*uint16)(unsafe.Add(a, uint32(ex+rh))))
	if xq != xr {
		goto i
	}
	ri = ev + 8
	if ri != 64 {
		ev = ri
		goto h1
	}
	iK = re - 1
	iL = bW
	goto aE
hZ:
	rb = 8
	xi = int32(*(*uint16)(unsafe.Add(a, uint32(eu+rb))))
	et = et + rb
	ra = xi + iF*37
	goto hY
h2:
	H = bW
	goto z
i:
	rj = base.I32_rem_u_s(rd+iG, x)
	rk = *(*int32)(unsafe.Add(a, uint32(F+rj<<2)))
	if rk != 0 {
		iH = rk
		rd = rj
		goto h0
	}
	goto h2
hK:
	bX = k
h3:
	iI = S + bX<<1
	iJ = b + 928 + ah<<1
	rm = bV + q9 - ah
h4:
	xs = int32(*(*uint16)(unsafe.Add(a, uint32(iI))))
	xt = int32(*(*uint16)(unsafe.Add(a, uint32(iJ))))
	if xs != xt {
		goto h5
	}
	rn = 2
	ro = 1
	rp = rm - ro
	if ro < rp {
		iI = iI + rn
		iJ = iJ + rn
		rm = rp
		goto h4
	}
	iK = bX
	iL = es
	goto aE
h5:
	if base.B2i32(bX == rl) == 0 {
		bX = bX + 1
		goto h3
	}
	goto hL
h6:
	ez = iM
	rw = y - iM
	goto hQ
hM:
	iM = H - 1
	if H < 2 {
		goto h6
	}
	bY = iM
	iN = H
h7:
	iO = S + (y-bY)<<1
	iP = b + 928 + ah<<1
	rq = iN
h8:
	xu = int32(*(*uint16)(unsafe.Add(a, uint32(iO))))
	xv = int32(*(*uint16)(unsafe.Add(a, uint32(iP))))
	if xu != xv {
		goto h9
	}
	rr = 2
	rs = 1
	rt = rq - rs
	if rs < rt {
		iO = iO + rr
		iP = iP + rr
		rq = rt
		goto h8
	}
	ey = bY
	goto hO
h9:
	ru = 1
	if 2 <= bY {
		bY = bY - ru
		iN = iN - ru
		goto h7
	}
	goto hN
hR:
	ry = 1
	base.MemoryCopy(m, S+y<<(uint(ry)%32), b+928+(ez+ah)<<(uint(ry)%32), rx)
	goto hS
hT:
	eA = k
	goto hU
hV:
	rD = 1
	iR = *(*int32)(unsafe.Add(a, uint32(b)))
	eB = eA
	iS = eA<<(uint(rD)%32) + S + 2
ia:
	eC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	rE = 1
	rF = S + eB<<(uint(rE)%32)
	xw = int32(*(*uint16)(unsafe.Add(a, uint32(rF))))
	eD = eB + rE
	iT = iS
	rG = xw
	rH = eD
ib:
	xx = int32(*(*uint16)(unsafe.Add(a, uint32(iT))))
	iU = xx + rG*37
	rI = rH + 1
	if rI < eC+eB {
		iT = iT + 2
		rG = iU
		rH = rI
		goto ib
	}
	xy = *(*int32)(unsafe.Add(a, uint32(b)+12))
	rJ = iU << (uint(xy) % 32)
	rK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	rL = 1
	xz = base.I32_rem_u_s(iU, rK-rL)
	eE = xz + rL
	rM = *(*int32)(unsafe.Add(a, uint32(iR+eE<<2)))
	if rM == 0 {
		goto ic
	}
	rN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	iV = rM
	eF = eE
id:
	if iV&(rN^-1) != rJ {
		goto aF
	}
	if 0 < eC {
		goto ie
	}
	if eC == 0 {
		eG = eF
		goto aG
	}
aF:
	iY = base.I32_rem_s(eF+eE, rK)
	rS = *(*int32)(unsafe.Add(a, uint32(iR+iY<<2)))
	if rS != 0 {
		iV = rS
		eF = iY
		goto id
	}
	rT = iY
ig:
	eG = rT ^ -1
aG:
	if eG < 0 {
		goto ih
	}
ii:
	if eD != rC+rD {
		eB = eD
		iS = iS + 2
		goto ia
	}
	goto hW
ic:
	rT = eE
	goto ig
ie:
	iW = S + iV&rN<<1 - 2
	iX = rF
	rO = eC + 1
ij:
	xA = int32(*(*uint16)(unsafe.Add(a, uint32(iW))))
	xB = int32(*(*uint16)(unsafe.Add(a, uint32(iX))))
	if xA != xB {
		goto aF
	}
	rP = 2
	rQ = 1
	rR = rO - rQ
	if rQ < rR {
		iW = iW + rP
		iX = iX + rP
		rO = rR
		goto ij
	}
	eG = eF
	goto aG
ih:
	*(*int32)(unsafe.Add(a, uint32(iR+(eG^-1)<<2))) = int32(int64(eD) | int64(rJ))
	goto ii
ik:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	r9 = (b2 + b0) & 3
	switch r9 - 1 {
	case 0:
		goto il
	case 1:
		ja = b2
		goto aH
	case 2:
		goto im
	default:
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	sa = b1 + b2<<2
	xR = *(*int32)(unsafe.Add(a, uint32(sa-4)))
	xS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if xR != xS {
		eT = i9
		goto o
	}
	xT = *(*int32)(unsafe.Add(a, uint32(sa-8)))
	if xT != i9 {
		eT = i9
		goto o
	}
aI:
	x0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b3 = b0
	aj = r
	jb = x0 + b0
	goto P
O:
	b0 = r << 1
	if z == 0 {
		goto in
	}
	if z != 1 {
		goto ik
	}
	i5 = b0
	r3 = r
	goto cM
in:
	rY = *(*int32)(unsafe.Add(a, uint32(c)+36))
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if (eQ^r)&1 != 0 {
		goto io
	}
	eR = eQ
ip:
	rZ = *(*int32)(unsafe.Add(a, uint32(U)))
	i4 = i3 + eR<<2
	xJ = *(*int32)(unsafe.Add(a, uint32(i4-4)))
	if rY == xJ {
		goto iq
	}
ir:
	r0 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eR + r0
	*(*int32)(unsafe.Add(a, uint32(i4))) = rZ
	r1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r1 + r0
	xL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(i3+r1<<2))) = xL
	xM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	r2 = xM
is:
	b3 = b0
	aj = r
	jb = (r2 + r) << 1
	goto P
io:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eQ + 1
	*(*int32)(unsafe.Add(a, uint32(i3+eQ<<2))) = rY
	xI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eR = xI
	goto ip
iq:
	xK = *(*int32)(unsafe.Add(a, uint32(i4-8)))
	if xK == rZ {
		r2 = eR
		goto is
	}
	goto ir
cN:
	xN = *(*int32)(unsafe.Add(a, uint32(i7-8)))
	if xN == i6 {
		r8 = eS
		goto cR
	}
	goto cO
cP:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eS + 1
	*(*int32)(unsafe.Add(a, uint32(i7))) = i6
	xO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	xP = *(*int32)(unsafe.Add(a, uint32(c)+36))
	i8 = xO
	r7 = xP
	goto cQ
aH:
	si = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ja + si
	sj = 2
	xY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b1+ja<<(uint(sj)%32)))) = xY
	sk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = sk + si
	xZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b1+sk<<(uint(sj)%32)))) = xZ
	goto aI
o:
	sd = r9
it:
	se = *(*int32)(unsafe.Add(a, uint32(c)+20))
	sf = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = se + sf
	sg = 2
	*(*int32)(unsafe.Add(a, uint32(b1+se<<(uint(sg)%32)))) = eT
	sh = (sd + sf) & 3
	if sh != sg {
		sd = sh
		goto it
	}
	xX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ja = xX
	goto aH
il:
	xW = *(*int32)(unsafe.Add(a, uint32(U)))
	eT = xW
	goto o
im:
	sb = *(*int32)(unsafe.Add(a, uint32(U)))
	sc = b1 + b2<<2
	xU = *(*int32)(unsafe.Add(a, uint32(sc-4)))
	if sb != xU {
		eT = sb
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b2 + 1
	xV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(sc))) = xV
	goto aI
cS:
	*(*int32)(unsafe.Add(a, uint32(ai))) = 7
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	sl = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = sl
	sm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = sm
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = sm
	x2 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Fn25407(m, x2)
	a = m.M
	x3 = m.ExcPending
	if x3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	b6 = sl
	b7 = T
	goto j
cT:
	if aj <= 0 {
		bb = aA
		goto u
	}
	sn = aj & 3
	so = *(*int32)(unsafe.Add(a, uint32(c)))
	if 4 <= uint32(aj) {
		goto iu
	}
	st = aA
	su = 0
iv:
	je = st
	jf = so + su<<2
	sv = sn
iw:
	yc = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*uint16)(unsafe.Add(a, uint32(je))) = uint16(yc)
	sw = je + 2
	sx = sv - 1
	if sx != 0 {
		je = sw
		jf = jf + 16
		sv = sx
		goto iw
	}
	bb = sw
	goto u
iu:
	sp = aj & 2147483644
	a9 = aA
	ba = so
	sq = sp
ix:
	x8 = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*uint16)(unsafe.Add(a, uint32(a9))) = uint16(x8)
	x9 = *(*int32)(unsafe.Add(a, uint32(ba+16)))
	*(*uint16)(unsafe.Add(a, uint32(a9+2))) = uint16(x9)
	sr = 4
	ya = *(*int32)(unsafe.Add(a, uint32(ba+32)))
	*(*uint16)(unsafe.Add(a, uint32(a9+sr))) = uint16(ya)
	yb = *(*int32)(unsafe.Add(a, uint32(ba+48)))
	*(*uint16)(unsafe.Add(a, uint32(a9+6))) = uint16(yb)
	jd = a9 + 8
	ss = sq - sr
	if ss != 0 {
		a9 = jd
		ba = ba - -64
		sq = ss
		goto ix
	}
	if sn == 0 {
		bb = jd
		goto u
	}
	st = jd
	su = sp << 2
	goto iv
cU:
	yd = *(*int32)(unsafe.Add(a, uint32(c)+48))
	base.MemoryCopy(m, aA, yd, b3)
	goto cV
cX:
	*(*int32)(unsafe.Add(a, uint32(jg))) = b4
	if u <= 0 {
		goto c
	}
	sM = u & 7
	if sM == 0 {
		goto iy
	}
	sN = sM
	jj = b5
	jk = b4
iz:
	yn = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*uint8)(unsafe.Add(a, uint32(jk))) = uint8(yn)
	sO = 1
	sP = jk + sO
	sQ = jj + 4
	sR = sN - sO
	if sR != 0 {
		sN = sR
		jj = sQ
		jk = sP
		goto iz
	}
	sS = sQ
	sT = sP
	sU = u & -8
iA:
	if uint32(u) < 8 {
		goto c
	}
	sV = sU + 8
	K = sS
	L = sT
iB:
	yo = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(yo)
	sW = 4
	yp = *(*int32)(unsafe.Add(a, uint32(K+sW)))
	*(*uint8)(unsafe.Add(a, uint32(L+1))) = uint8(yp)
	eV = 8
	yq = *(*int32)(unsafe.Add(a, uint32(K+eV)))
	*(*uint8)(unsafe.Add(a, uint32(L+2))) = uint8(yq)
	yr = *(*int32)(unsafe.Add(a, uint32(K+12)))
	*(*uint8)(unsafe.Add(a, uint32(L+3))) = uint8(yr)
	ys = *(*int32)(unsafe.Add(a, uint32(K+16)))
	*(*uint8)(unsafe.Add(a, uint32(L+sW))) = uint8(ys)
	yt = *(*int32)(unsafe.Add(a, uint32(K+20)))
	*(*uint8)(unsafe.Add(a, uint32(L+5))) = uint8(yt)
	yu = *(*int32)(unsafe.Add(a, uint32(K+24)))
	*(*uint8)(unsafe.Add(a, uint32(L+6))) = uint8(yu)
	yv = *(*int32)(unsafe.Add(a, uint32(K+28)))
	*(*uint8)(unsafe.Add(a, uint32(L+7))) = uint8(yv)
	sX = sV - eV
	if eV < sX {
		sV = sX
		K = K + 32
		L = L + eV
		goto iB
	}
	goto c
cW:
	*(*int32)(unsafe.Add(a, uint32(jg))) = b4
	sL = u << 2
	if sL == 0 {
		goto c
	}
	base.MemoryCopy(m, b4, b5, sL)
	goto c
cY:
	sD = bb
	sE = b5
	sF = u
	goto c0
iy:
	sS = b5
	sT = b4
	sU = u
	goto iA
}
