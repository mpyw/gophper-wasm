//go:build !arm64 && !amd64

package p25

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p24"
	"unsafe"
)

func Fn541(m *base.Module) {
	return
}
func Fn3562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var bW, pn, z, po, d9, pp, pq, ah, bn, hs, bo, Q, ht, aV, pr, hu int32
	var hv, ps, pt, pu, hw, pv, pw, px, ea, cK, bp, py, hx, cL, eb, hy int32
	var hz, pz, hA, pA, hB, hC, ec, pB, cM, bX, al, ak, ay, hD, aW, az int32
	var hE, aX, aA, hF, aY, bY, hG, aZ, bq, br, cN, pC, pD, pE, ed, bZ int32
	var bs, cO, pF, pG, hH, cP, bt, cQ, pH, b0, am, hI, hJ, pI, hK, pJ int32
	var hL, hM, ee, pK, pL, hN, hO, at, au, aB, b1, cR, ef, cS, eg, hP int32
	var hQ, cT, b2, b3, hR, hS, eh, hT, hU, hV, pM, pN, pO, hW, hX, ei int32
	var pP, b4, pQ, hY, hZ, cU, b5, ej, h0, h1, h2, h3, cV, pR, bu, aH int32
	var bv, cW, b6, b7, h4, cX, ek, h5, h6, h7, h8, h9, ia, ib, ic, id int32
	var ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it, iu int32
	var iv, iw, ix, d, c, i, an, D, h, b, e, n, v, aC, C, Z int32
	var aa, ao, ap, f, aM, ab, bw, b8, b9, cY, cZ, iy, el, pS, pT, pU int32
	var em, c0, c1, iz, iA, pV, iB, iC, iD, iE, iF, en, eo, ep, pW, iG int32
	var pX, iH, eq, er, es, et, pY, iI, pZ, iJ, eu, ev, ew, ex, p0, iK int32
	var p1, iL, ey, ez, eA, eB, p2, iM, p3, iN, eC, eD, eE, eF, p4, iO int32
	var p5, iP, eG, eH, eI, eJ, p6, iQ, p7, iR, eK, ac, p8, iS, iT, ca int32
	var p9, qa, qb, c2, iU, bx, R, iV, a0, qc, iW, iX, qd, qe, qf, iY int32
	var qg, qh, qi, eL, c3, s, J, iZ, qj, F, i0, cb, qk, ql, qm, qn int32
	var i1, i2, qo, i3, qp, i4, i5, eM, qq, eN, qr, cc, i6, qs, i7, qt int32
	var qu, qv, eO, a1, aq, c4, qw, by, S, i8, a2, qx, i9, ja, qy, qz int32
	var qA, jb, qB, qC, qD, eP, c5, t, K, jc, qE, G, jd, cd, qF, qG int32
	var qH, qI, je, jf, qJ, jg, qK, jh, ji, eQ, qL, eR, qM, ce, O, aN int32
	var qN, aO, qO, x, jj, qP, qQ, eS, jk, eT, eU, jl, qR, qS, eV, jm int32
	var jn, jo, jp, eW, bz, eX, qT, qU, eY, qV, qW, eZ, jq, qX, qY, e0 int32
	var qZ, q0, e1, jr, e2, js, jt, q1, q2, q3, ju, q4, q5, q6, jv, q7 int32
	var jw, bA, T, jx, a3, q8, jy, jz, q9, ra, rb, jA, rc, rd, re, e3 int32
	var c6, a4, rf, rg, rh, e4, cf, c7, bB, jB, cg, jC, jD, aP, ri, rj int32
	var jE, rk, jF, rl, e5, jG, c8, rm, rn, jH, jI, jJ, jK, ro, rp, rq int32
	var rr, rs, rt, ru, jL, rv, e6, jM, jN, rw, e7, rx, ry, rz, jO, e8 int32
	var rA, e9, fa, rB, jP, jQ, rC, rD, rE, rF, jR, fb, jS, fc, rG, fd int32
	var rH, rI, jT, jU, rJ, jV, jW, rK, rL, rM, rN, fe, jX, rO, rP, ar int32
	var jY, rQ, bC, c9, ff, jZ, rR, fg, rS, j0, rT, rU, rV, rW, rX, j1 int32
	var rY, rZ, r0, r1, r2, r3, r4, r5, r6, j2, bD, U, j3, a5, r7, j4 int32
	var j5, r8, r9, sa, j6, sb, sc, sd, fh, da, u, L, j7, se, H, j8 int32
	var ch, sf, sg, sh, si, j9, ka, sj, kb, sk, kc, kd, fi, sl, fj, sm int32
	var ci, ke, kf, sn, fk, so, kg, kh, ki, sp, sq, sr, ss, st, su, sv int32
	var sw, kj, fl, a6, kk, av, ad, bE, sx, kl, km, sy, kn, sz, sA, ko int32
	var sB, sC, sD, sE, kp, kq, sF, sG, sH, kr, ks, fm, sI, fn, cj, kt int32
	var sJ, sK, sL, sM, sN, ku, sO, sP, kv, sQ, fo, sR, kw, sS, sT, kx int32
	var sU, ky, sV, sW, sX, sY, aQ, sZ, db, kz, kA, s0, kB, dc, dd, ck int32
	var kC, s1, s2, s3, s4, s5, kD, s6, s7, kE, s8, s9, kF, kG, ta, tb int32
	var fp, de, kH, cl, kI, tc, td, te, tf, tg, kJ, th, ti, kK, tj, tk int32
	var kL, tl, tm, fq, kM, tn, g, fr, df, kN, fs, to, tp, dg, ft, kO int32
	var tq, tr, fu, kP, fv, ts, fw, tt, kQ, j, kR, ag, ai, a7, dh, bF int32
	var V, kS, a8, tu, kT, kU, tv, tw, tx, kV, ty, tz, tA, fx, di, w int32
	var N, kW, tB, I, kX, kY, kZ, tC, tD, tE, k0, k1, fy, tF, fz, k2 int32
	var tG, dj, fA, dk, tH, k3, tI, tJ, tK, k4, tL, dl, k5, dm, fB, dn int32
	var tM, k6, tN, tO, tP, tQ, k7, k8, tR, tS, tT, k9, la, fC, tU, lb int32
	var tV, do, lc, dp, fD, dq, tW, ld, tX, tY, tZ, t0, fE, t1, dr, fF int32
	var ds, t2, le, t3, t4, t5, lf, t6, aR, t7, t8, t9, fG, ua, dt, lg int32
	var ub, du, fH, dv, uc, lh, ud, ue, uf, li, ug, lj, uh, lk, ll, ui int32
	var uj, uk, lm, ln, fI, ul, um, un, aS, uo, up, lo, uq, lp, lq, ur int32
	var us, ut, lr, ls, fJ, uu, lt, dw, uv, dx, fK, dy, uw, lu, ux, uy int32
	var uz, bG, lv, lw, uA, dz, uB, dA, fL, dB, uC, lx, uD, uE, uF, bH int32
	var ly, bI, lz, lA, aI, uG, bJ, cm, cn, lB, uH, lC, uI, uJ, uK, uL int32
	var lD, uM, lE, lF, uN, uO, uP, lG, lH, fM, uQ, bK, lI, lJ, co, cp int32
	var lK, lL, uR, uS, uT, lM, uU, bL, lN, lO, cq, cr, lP, lQ, uV, uW int32
	var uX, lR, uY, aJ, aK, aL, uZ, lS, bM, lT, u0, fN, dC, fO, fP, fQ int32
	var cs, u1, u2, lU, lV, lW, u3, u4, u5, u6, fR, lX, lY, dD, dE, fS int32
	var fT, aT, ct, lZ, u7, dF, u8, u9, l7, va, l8, l9, vb, vc, vd, ve int32
	var vf, vg, vh, vi, vj, vk, cu, ae, ma, vl, vm, W, a9, mb, mc, ba int32
	var md, vn, bN, vo, fU, me, mf, vp, mg, vq, mh, mi, fV, vr, fW, vs int32
	var mj, vt, mk, ml, vu, vv, vw, vx, vy, dG, vz, vA, vB, vC, vD, mm int32
	var vE, mn, fX, vF, vG, mo, aD, aj, aE, fY, mp, mq, mr, vH, vI, fZ int32
	var vJ, ms, mt, dH, dI, mu, cv, dJ, cw, f0, vK, mv, f1, vL, vM, mw int32
	var vN, vO, vP, f2, vQ, vR, mx, vS, my, vT, vU, dK, mz, mA, mB, vV int32
	var mC, vW, mD, mE, f3, vX, f4, vY, mF, aw, vZ, v0, f5, v1, dL, f6 int32
	var mG, v2, mH, v3, mI, bO, v4, v5, mJ, dM, v6, mK, bb, dN, f7, v7 int32
	var mL, mM, mN, mO, v8, v9, mP, wa, wb, wc, wd, we, wf, wg, mQ, dO int32
	var wh, mR, f8, wi, wj, wk, wl, wm, wn, wo, wp, mS, wq, wr, dP, f9 int32
	var mT, mU, ws, mV, wt, mW, mX, ga, wu, gb, wv, mY, gc, bc, cx, ww int32
	var wx, gd, wy, ge, wz, wA, gf, wB, gg, wC, wD, wE, wF, wG, wH, cy int32
	var gh, mZ, wI, m0, wJ, m1, bP, gi, wK, wL, m2, wM, wN, dQ, cz, gj int32
	var bd, wO, wP, gk, gl, wQ, wR, wS, wT, be, m3, dR, m4, m5, m6, m7 int32
	var cA, aU, wU, m8, m9, gm, wV, wW, gn, na, nb, nc, wX, nd, wY, ne int32
	var nf, gp, wZ, gq, cB, ng, nh, ni, w0, nj, nk, nl, gr, w1, dS, as int32
	var nm, af, E, cC, nn, no, w2, gs, w3, w4, w5, w6, gt, w7, np, nq int32
	var nr, bf, bg, cD, dT, cE, dU, gu, gv, gw, gx, ns, w8, w9, xa, xb int32
	var nt, xc, xd, nu, xe, gy, xf, nv, nw, nx, ny, xg, nz, xh, bh, dV int32
	var dW, nA, aF, aG, ax, bQ, nB, nC, nD, xi, nE, xj, nF, nG, gz, xk int32
	var gA, dX, dY, gB, xl, gC, xm, xn, bi, xo, gD, xp, gE, nH, bj, bR int32
	var bS, bk, dZ, xq, d0, bl, bT, d1, gF, xr, gG, nI, gH, nJ, nK, nL int32
	var xs, nM, xt, nN, nO, gI, xu, gJ, xv, cF, xw, xx, nP, nQ, xy, nR int32
	var xz, nS, nT, gK, xA, gL, cG, gM, xB, nU, nV, xC, nW, xD, nX, nY int32
	var gN, xE, gO, xF, nZ, gP, n0, n1, n2, xG, n3, xH, xI, n4, xJ, xK int32
	var xL, xM, gQ, n5, n6, n7, xN, n8, xO, xP, n9, xQ, xR, xS, xT, xU int32
	var gR, xV, oa, xW, xX, xY, xZ, gS, ob, oc, od, x0, oe, x1, x2, of int32
	var x3, x4, x5, x6, d2, og, x7, oh, gT, x8, gU, oi, oj, ok, x9, ol int32
	var ya, yb, om, yc, yd, ye, yf, gV, on, oo, op, yg, oq, yh, yi, or int32
	var yj, yk, yl, ym, yn, gW, yo, yp, yq, yr, ys, yt, yu, yv, yw, yx int32
	var yy, yz, yA, gX, yB, yC, os, yD, yE, gY, ot, ou, ov, yF, ow, yG int32
	var yH, ox, yI, yJ, yK, yL, d3, oy, yM, yN, yO, yP, yQ, yR, gZ, yS int32
	var g0, yT, oz, yU, yV, d4, oA, cH, g1, bm, yW, yX, g2, oB, g3, yY int32
	var cI, yZ, y0, oC, oD, y1, oE, y2, oF, oG, g4, y3, g5, y4, y5, cJ int32
	var y6, y7, g6, oH, oI, oJ, y8, oK, y9, za, oL, zb, zc, zd, ze, zf int32
	var oM, oN, zg, zh, zi, zj, g7, zk, zl, zm, zn, g8, zo, zp, oO, zq int32
	var zr, zs, g9, ha, oP, oQ, zt, oR, zu, zv, oS, zw, zx, zy, zz, oT int32
	var zA, zB, zC, hb, hc, zD, oU, zE, d5, oV, zF, hd, oW, oX, zG, zH int32
	var zI, zJ, zK, A, y, B, oY, zL, zM, zN, he, bU, zO, zP, zQ, oZ int32
	var X, P, Y, hf, zR, zS, o0, o1, zT, o2, zU, o3, o4, hg, zV, hh int32
	var o5, zW, o6, hi, zX, zY, zZ, hj, hk, hl, o7, o8, o9, hm, pa, hn int32
	var d6, z0, pb, z1, z2, z3, pc, pd, z4, pe, o, p, q, r, k, l int32
	var ho, bV, hp, z5, pf, hq, pg, ph, pi, d7, pj, pk, pl, d8, hr, pm int64
	var z6, z7, z8, z9, Aa, Ab, Ac, Ad, Ae, Af, Ag, Ah int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pr, qc, qx, q8, r7, tu, tJ, tO, tY, t4, ue, uy, uE, vi, vl, vz
	_, _, _, _, _, _, _, _, _, _, _ = vJ, wm, w7, xK, xR, x4, yd, yk, yJ, zc, zx
	bW = 0
	pn = m.G0
	z = pn - 32
	m.G0 = z
	if l1 == bW {
		goto bR
	}
	at = l1
	au = l3
	aB = l4
bS:
	*(*int32)(unsafe.Add(a, uint32(l0))) = at
	b1 = au + aB
	cR = au
bT:
	ef = cR + 4
	if uint32(b1) < uint32(ef) {
		cT = cR
		goto bU
	}
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	eg = 16843009
	hP = (cS ^ 151587081 - eg | (cS ^ 168430090 - eg | (cS ^ 218959117 - eg))) & (cS ^ -1) & -2139062144
	if hP == 0 {
		cR = ef
		goto bT
	}
	hQ = 16843009
	cT = ef + int32(uint32((hP-1)&hQ*hQ)>>24) - 5
bU:
	if uint32(b1) <= uint32(cT) {
		goto bV
	}
	b2 = cT
	b3 = cT - au
bW:
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if int32(1)<<(uint(hR)%32)&9728 != 0 {
		goto bX
	}
	hS = 0
bY:
	if hS != 0 {
		goto bZ
	}
	eh = 1
	hT = b3 + eh
	if aB != hT {
		b2 = b2 + eh
		b3 = hT
		goto bW
	}
	bv = au
	cW = aB
	b6 = eh
	b7 = au
aa:
	if int32(base.Ui32(int32(1174405127))>>(uint(l6)%32))&1 != 0 {
		goto b0
	}
	h4 = l6
b1:
	if uint32(l6) < 31 {
		goto b2
	}
	cX = l6
b3:
	if uint32(cX) <= 42 {
		goto b4
	}
	ek = 0
b5:
	if ek == 0 {
		goto b6
	}
	h5 = 68
	h6 = 12
	if l5 != 0 {
		goto b7
	}
	h7 = 1
b8:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bv
	h8 = bv + cW
	h9 = l0
	ia = at
	ib = l2
	ic = bv
	id = l5
	ie = h7
	ig = z
	ih = h8
	ii = b6
	ij = at + h5
	ik = at + 52
	il = at + h6
	im = at + 56
	in = at + 40
	io = at + 32
	ip = b7
	iq = l2 + h5
	ir = 21950672
	is = at + 76
	it = l2 + h6
	iu = at + 16
	iv = cX
	iw = ek
	ix = h8 - 1
b9:
	d = h9
	c = ia
	i = ib
	an = ic
	D = id
	h = ie
	b = ig
	e = ih
	n = ii
	v = ij
	aC = 0
	C = ik
	Z = il
	aa = im
	ao = in
	ap = io
	f = ip
	aM = iq
	ab = ir
	bw = is
	b8 = it
	b9 = iu
	cY = iv
	cZ = iw
	iy = ix
b:
	switch h - 1 {
	case 0:
		goto ca
	case 1:
		goto cb
	case 2:
		goto cc
	case 3:
		goto cd
	case 4:
		goto ce
	case 5:
		goto cf
	case 6:
		goto cg
	case 7:
		goto ch
	case 8:
		goto ci
	case 9:
		goto cj
	case 10, 11:
		goto ck
	case 12:
		goto cl
	case 13:
		goto cm
	case 14:
		goto cn
	case 15:
		goto co
	case 16:
		goto cp
	case 17:
		goto cq
	case 18:
		goto cr
	case 19:
		goto cs
	case 20:
		goto ct
	default:
	}
aU:
	nv = 1
	if n == 0 {
		o = d
		p = nv
		q = b
		r = f
		goto d
	}
	k = nv
	l = b
c:
	m.G0 = l + 32
	return k
bR:
	po = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d9 = Fn2987(m, po, 88)
	a = m.M
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	if d9 == 0 {
		goto cu
	}
	pq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(d9)+84)) = pq
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l3
	ah = l3 + l4
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = ah
	if l4 == 0 {
		goto C
	}
	bn = l3
cv:
	hs = int32(*(*int8)(unsafe.Add(a, uint32(bn))))
	if 32 < hs {
		eb = bn
		goto aV
	}
	if hs < 0 {
		goto cw
	}
	hx = bn + 1
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = hx
	cL = hx
cx:
	if uint32(cL) < uint32(ah) {
		bn = cL
		goto cv
	}
	eb = cL
aV:
	if l3 == eb {
		goto C
	}
	hy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if hy != 0 {
		hC = hy
		goto aW
	}
	hz = Fn3536(m, 1, 16)
	a = m.M
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = hz
	hA = Fn2990(m, hz)
	a = m.M
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	if hA != 0 {
		k = hA
		l = z
		goto c
	}
	hB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if hB != 0 {
		hC = hB
		goto aW
	}
	k = 2
	l = z
	goto c
a:
	return 0
cu:
	k = 2
	l = z
	goto c
C:
	cM = *(*int32)(unsafe.Add(a, uint32(z)+28))
	bX = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if uint32(cM) <= uint32(bX) {
		goto cy
	}
	al = z + 28
	ak = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(ak) <= uint32(bX) {
		goto cz
	}
	ay = ak - 1
	hD = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	aW = hD & 255
	if 0 <= hD {
		goto cA
	}
	if aW&224 == 192 {
		goto cB
	}
	if aW&240 == 224 {
		goto cC
	}
	if aW&248 == 240 {
		goto cD
	}
	if uint32(ay) <= uint32(bX) {
		goto cE
	}
	az = ak - 2
	hE = int32(*(*int8)(unsafe.Add(a, uint32(az))))
	aX = hE & 255
	if 0 <= hE {
		goto cF
	}
	if aX&224 == 192 {
		goto cG
	}
	if aX&240 == 224 {
		goto cH
	}
	if aX&248 == 240 {
		goto cI
	}
	if uint32(az) <= uint32(bX) {
		b0 = az
		goto J
	}
	aA = ak - 3
	hF = int32(*(*int8)(unsafe.Add(a, uint32(aA))))
	aY = hF & 255
	if 0 <= hF {
		goto cJ
	}
	if aY&224 == 192 {
		goto cK
	}
	if aY&240 == 224 {
		goto cL
	}
	if aY&248 == 240 {
		goto cM
	}
	if uint32(aA) <= uint32(bX) {
		goto cN
	}
	bY = ak - 4
	hG = int32(*(*int8)(unsafe.Add(a, uint32(bY))))
	aZ = hG & 255
	if 0 <= hG {
		goto cO
	}
	if aZ&224 == 192 {
		goto cP
	}
	if aZ&240 == 224 {
		goto cQ
	}
	if aZ&248 == 240 {
		bq = aA
		br = bY
		cN = aZ
		goto K
	}
	b0 = ak - 4
J:
	*(*int32)(unsafe.Add(a, uint32(al))) = b0
	am = 2097151
m:
	if uint32(am) < 33 {
		goto C
	}
	if am == 2097151 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = cM
cy:
	if cM != ah {
		goto cR
	}
	hN = ah
cS:
	hO = *(*int32)(unsafe.Add(a, uint32(z)+12))
	at = d9
	au = hO
	aB = hN - hO
	goto bS
cw:
	bo = z + 12
	Q = *(*int32)(unsafe.Add(a, uint32(bo)))
	ht = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	aV = ht & 255
	if 0 <= ht {
		goto cT
	}
	if aV&224 == 192 {
		goto cU
	}
	if aV&240 == 224 {
		goto cV
	}
	if aV&248 == 240 {
		goto cW
	}
	cK = Q + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(bo))) = cK
	bp = 2097151
L:
	if base.B2i32(32 <= uint32(bp))&base.B2i32(bp != 2097151) == 0 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bn
	eb = bn
	goto aV
cT:
	pr = base.B2i32(ah-Q <= 0)
	if ah-Q <= 0 {
		goto cY
	}
	hu = Q + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(bo))) = hu
	if ah-Q <= 0 {
		goto c0
	}
	hv = aV
c1:
	bp = hv
	goto L
cY:
	hu = ah
	goto cZ
c0:
	hv = 2097151
	goto c1
cU:
	if ah-Q < 2 {
		cK = ah
		goto ab
	}
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = Q + 2
	bp = aV<<6&1984 | ps&127
	goto L
cV:
	if ah-Q < 3 {
		cK = ah
		goto ab
	}
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+2)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = Q + 3
	hw = 127
	bp = pu&hw | (aV<<12&61440 | pt&hw<<6)
	goto L
cW:
	if ah-Q < 4 {
		cK = ah
		goto ab
	}
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+2)))
	px = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+3)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = Q + 4
	ea = 127
	bp = px&ea | (aV<<18&1835008 | pv&ea<<12 | pw&ea<<6)
	goto L
cX:
	py = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cL = py
	goto cx
aW:
	ec = Fn2951(m, hC)
	a = m.M
	pB = m.ExcPending
	if pB != 0 {
		goto a
	}
	if ec != 0 {
		*(*int64)(unsafe.Add(a, uint32(ec)+4)) = 81604378624
		*(*int32)(unsafe.Add(a, uint32(ec))) = l3
		goto C
	}
	k = 2
	l = z
	goto c
cz:
	*(*int32)(unsafe.Add(a, uint32(al))) = ak
	am = 2097151
	goto m
cA:
	*(*int32)(unsafe.Add(a, uint32(al))) = ay
	am = aW
	goto m
M:
	if ak-bt < 2 {
		b0 = bt
		goto J
	}
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	*(*int32)(unsafe.Add(a, uint32(al))) = bt
	am = cQ<<6&1984 | pH&127
	goto m
cB:
	cP = ak
	bt = ay
	cQ = aW
	goto M
N:
	if ak-bs < 3 {
		b0 = bs
		goto J
	}
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+1)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bs
	hH = 127
	am = pG&hH | (cO<<12&61440 | pF&hH<<6)
	goto m
cC:
	bZ = ak
	bs = ay
	cO = aW
	goto N
K:
	if ak-br < 4 {
		b0 = br
		goto J
	}
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+1)))
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+2)))
	*(*int32)(unsafe.Add(a, uint32(al))) = br
	ed = 127
	am = pE&ed | (cN<<18&1835008 | pC&ed<<12 | pD&ed<<6)
	goto m
cD:
	bq = ak
	br = ay
	cN = aW
	goto K
cE:
	*(*int32)(unsafe.Add(a, uint32(al))) = ay
	am = 2097151
	goto m
cF:
	*(*int32)(unsafe.Add(a, uint32(al))) = az
	am = aX
	goto m
cG:
	cP = ay
	bt = az
	cQ = aX
	goto M
cH:
	bZ = ay
	bs = az
	cO = aX
	goto N
cI:
	bq = ay
	br = az
	cN = aX
	goto K
cJ:
	*(*int32)(unsafe.Add(a, uint32(al))) = aA
	am = aY
	goto m
cK:
	cP = az
	bt = aA
	cQ = aY
	goto M
cL:
	bZ = az
	bs = aA
	cO = aY
	goto N
cM:
	bq = az
	br = aA
	cN = aY
	goto K
cN:
	*(*int32)(unsafe.Add(a, uint32(al))) = aA
	am = 2097151
	goto m
cO:
	*(*int32)(unsafe.Add(a, uint32(al))) = bY
	am = aZ
	goto m
cP:
	cP = aA
	bt = bY
	cQ = aZ
	goto M
cQ:
	bZ = aA
	bs = bY
	cO = aZ
	goto N
cR:
	hI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if hI != 0 {
		hM = hI
		goto aX
	}
	hJ = Fn3536(m, 1, 16)
	a = m.M
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = hJ
	hK = Fn2990(m, hJ)
	a = m.M
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	if hK != 0 {
		k = hK
		l = z
		goto c
	}
	hL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if hL != 0 {
		hM = hL
		goto aX
	}
	k = 2
	l = z
	goto c
aX:
	ee = Fn2951(m, hM)
	a = m.M
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
	if ee != 0 {
		*(*int32)(unsafe.Add(a, uint32(ee))) = cM
		*(*int64)(unsafe.Add(a, uint32(ee)+4)) = 81604378624
		pL = *(*int32)(unsafe.Add(a, uint32(z)+28))
		hN = pL
		goto cS
	}
	k = 2
	l = z
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = r
	k = p
	l = q
	goto c
b6:
	pe = 9
	if b6 != 0 {
		k = pe
		l = z
		goto c
	}
	o = l0
	p = pe
	q = z
	r = b7
	goto d
c2:
	k = 2
	l = z
	goto c
bV:
	bv = au
	cW = aB
	b6 = 1
	b7 = au
	goto aa
bZ:
	hU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if hU == 0 {
		goto c3
	}
	hX = hU
c4:
	ei = Fn2951(m, hX)
	a = m.M
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	if ei == 0 {
		bu = aB
		aH = bW
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(ei)+4)) = 81604378624
	*(*int32)(unsafe.Add(a, uint32(ei))) = b2
	b4 = Fn3534(m, aB+1)
	a = m.M
	pQ = m.ExcPending
	if pQ != 0 {
		goto a
	}
	if b4 == 0 {
		bu = aB
		aH = bW
		goto O
	}
	if b3 != 0 {
		goto c5
	}
c6:
	hY = b4 + b3
	hZ = b2 + 1
	if uint32(b1) <= uint32(hZ) {
		cV = hY
		goto aY
	}
	cU = hY
	b5 = hZ
aZ:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if 13 < uint32(ej) {
		goto a0
	}
	if int32(1)<<(uint(ej)%32)&9728 == 0 {
		goto a0
	}
	h0 = b5 + 1
	if uint32(h0) < uint32(b1) {
		b5 = h0
		goto aZ
	}
	cV = cU
aY:
	pR = 0
	*(*uint8)(unsafe.Add(a, uint32(cV))) = uint8(pR)
	bu = cV - b4
	aH = b4
O:
	if au == aH {
		goto c7
	}
	if aH == 0 {
		goto c2
	}
	bv = aH
	cW = bu
	b6 = 0
	b7 = aH
	goto aa
bX:
	hS = base.B2i32(uint32(hR) <= 13)
	goto bY
c3:
	hV = Fn3536(m, 1, 16)
	a = m.M
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = hV
	pN = Fn2990(m, hV)
	a = m.M
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	if pN != 0 {
		bu = aB
		aH = bW
		goto O
	}
	hW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if hW == 0 {
		bu = aB
		aH = bW
		goto O
	}
	hX = hW
	goto c4
c5:
	base.MemoryCopy(m, b4, au, b3)
	goto c6
c8:
	cV = h2
	goto aY
a0:
	*(*uint8)(unsafe.Add(a, uint32(cU))) = uint8(ej)
	h1 = 1
	h2 = cU + h1
	h3 = b5 + h1
	if uint32(h3) < uint32(b1) {
		cU = h2
		b5 = h3
		goto aZ
	}
	goto c8
c7:
	bv = au
	cW = bu
	b6 = 1
	b7 = aH
	goto aa
b0:
	h4 = 27
	goto b1
b2:
	cX = h4
	goto b3
b4:
	ek = cX*24 + 20865408
	goto b5
b7:
	h7 = l5
	goto b8
c9:
	*(*int64)(unsafe.Add(a, uint32(hg)+4)) = 85899345920
	*(*int32)(unsafe.Add(a, uint32(hg))) = bU
	h = 14
	ab = ac
	goto b
a1:
	z4 = 0
	*(*uint8)(unsafe.Add(a, uint32(aa)+8)) = uint8(z4)
	*(*int64)(unsafe.Add(a, uint32(aa))) = 0
	h = pc
	ab = pd
	goto b
da:
	switch d5 - 1 {
	case 0:
		goto db
	default:
	case 6:
		goto dc
	}
	if i != 0 {
		goto dd
	}
de:
	h = 8
	ab = ac
	goto b
j:
	hf = 0
	if n == hf {
		o = X
		p = hf
		q = P
		r = Y
		goto d
	}
	k = hf
	l = P
	goto c
ac:
	zL = *(*int32)(unsafe.Add(a, uint32(c)+84))
	zM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn3001(m, c, zL, an, zM-an)
	a = m.M
	zN = m.ExcPending
	if zN != 0 {
		goto a
	}
	he = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bU = he + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bU
	if D == 0 {
		goto da
	}
	zO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+50)))
	if zO != 1 {
		X = d
		P = b
		Y = f
		goto j
	}
	zP = int32(*(*uint16)(unsafe.Add(a, uint32(c)+48)))
	zQ = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+8)))
	if zP != zQ {
		X = d
		P = b
		Y = f
		goto j
	}
	oZ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+50)) = uint8(oZ)
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(oZ)
	X = d
	P = b
	Y = f
	goto j
e:
	oY = 2
	if n == 0 {
		o = A
		p = oY
		q = y
		r = B
		goto d
	}
	k = oY
	l = y
	goto c
ad:
	oV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = oV
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d5
	zF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hd = zF - an
	oW = *(*int32)(unsafe.Add(a, uint32(c)+84))
	oX = *(*int32)(unsafe.Add(a, uint32(c)))
	if oX == oV {
		goto df
	}
	zI = *(*int32)(unsafe.Add(a, uint32(oX-4)))
	if uint32(hd) <= uint32(zI) {
		goto ac
	}
	zJ = Fn2998(m, c, oW, hd)
	a = m.M
	zK = m.ExcPending
	if zK != 0 {
		goto a
	}
	if zJ != 0 {
		goto ac
	}
	A = d
	y = b
	B = f
	goto e
ae:
	if iS != 7 {
		d5 = ca
		goto ad
	}
	zE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if zE == 5 {
		X = d
		P = b
		Y = f
		goto j
	}
	d5 = ca
	goto ad
p:
	oU = 12
	if n != 0 {
		k = oU
		l = b
		goto c
	}
	o = d
	p = oU
	q = b
	r = f
	goto d
cc:
	if i == 0 {
		goto dg
	}
	y5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+64)))
	if y5 == 1 {
		goto dh
	}
	zf = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if zf == 7 {
		goto di
	}
	oM = 6
dj:
	h = oM
	goto b
cd:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e-cI < 2 {
		goto af
	}
	yZ = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	if yZ != 47 {
		goto af
	}
	y0 = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+1)))
	if y0 != 47 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cI + 2
	h = 9
	goto b
ce:
	oB = 18
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(e) <= uint32(g3) {
		h = oB
		goto b
	}
	yY = int32(*(*uint8)(unsafe.Add(a, uint32(g3))))
	if yY != 47 {
		h = oB
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g3 + 1
	h = 10
	goto b
cf:
	xZ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = xZ
	gS = *(*int32)(unsafe.Add(a, uint32(i)))
	if gS == 0 {
		goto dk
	}
	ob = *(*int32)(unsafe.Add(a, uint32(c)+84))
	oc = *(*int32)(unsafe.Add(a, uint32(c)))
	if oc != 0 {
		goto dl
	}
	of = gS
dm:
	x3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	x4 = Fn2996(m, c, ob, of, x3)
	a = m.M
	x5 = m.ExcPending
	if x5 != 0 {
		goto a
	}
	x6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if x6 == 0 {
		A = d
		y = b
		B = f
		goto e
	}
ag:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e-d2 <= 0 {
		goto ah
	}
	og = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	if og == 47 {
		goto dn
	}
	if og != 92 {
		goto ah
	}
	x7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x7 == 1 {
		goto ah
	}
	oh = d2 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = oh
	gT = Fn3568(m, d, oh, 22)
	a = m.M
	x8 = m.ExcPending
	if x8 != 0 {
		goto a
	}
	if gT == 0 {
		h = 7
		goto b
	}
	if n == 0 {
		o = d
		p = gT
		q = b
		r = f
		goto d
	}
	k = gT
	l = b
	goto c
cg:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e-cG <= 0 {
		goto ai
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	xB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if xB != 1 {
		goto do
	}
	if gM != 47 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cG + 1
	h = 10
	goto b
ch:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e-cF < 2 {
		goto aj
	}
	xw = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	if xw != 47 {
		goto aj
	}
	xx = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+1)))
	if xx != 47 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cF + 2
	h = 9
	goto b
ci:
	nI = 10
	gH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(e) <= uint32(gH) {
		h = nI
		goto b
	}
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(gH))))
	if base.B2i32(nJ != 92)&base.B2i32(nJ != 47) != 0 {
		h = nI
		goto b
	}
	nK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if nK == 0 {
		goto dp
	}
	nO = nK
dq:
	gI = Fn2951(m, nO)
	a = m.M
	xu = m.ExcPending
	if xu != 0 {
		goto a
	}
	if gI != 0 {
		goto dr
	}
ds:
	gJ = 2
dt:
	if n == 0 {
		o = d
		p = gJ
		q = b
		r = f
		goto d
	}
	k = gJ
	l = b
	goto c
cj:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(e) <= uint32(dW) {
		gG = dW
		goto a2
	}
	nA = 0
	aF = dW
	aG = dW
	ax = nA
	bQ = nA
a3:
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if nB != 92 {
		goto du
	}
	xq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if xq != 1 {
		bl = aF
		bT = aG
		d1 = bQ
		goto ak
	}
	d0 = aG + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d0
	if uint32(d0) < uint32(e) {
		aG = d0
		goto a3
	}
	bl = aF
	bT = d0
	d1 = bQ
ak:
	if d1&1 == 0 {
		goto dv
	}
	if base.B2i32(bl != bT)&base.B2i32(bl != bT-1) == 0 {
		goto dw
	}
	gG = bl + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gG
	h = 11
	goto b
al:
	if n == 0 {
		o = d
		p = dV
		q = b
		r = f
		goto d
	}
	k = dV
	l = b
	goto c
q:
	if D == 0 {
		h = 17
		aC = bh
		goto b
	}
	X = d
	P = b
	Y = f
	goto j
a4:
	xg = *(*int32)(unsafe.Add(a, uint32(c)+84))
	nz = Fn3569(m, d, as, nx, Z, xg, nw)
	a = m.M
	xh = m.ExcPending
	if xh != 0 {
		goto a
	}
	if nz != 0 {
		dV = nz
		goto al
	}
	bh = ny
	goto q
ck:
	dS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if D != 0 {
		goto dx
	}
dy:
	nm = base.B2i32(dS == 1)
	if uint32(as) < uint32(e) {
		goto dz
	}
	gx = nm
	ns = aC
dA:
	if dS != 1 {
		goto am
	}
	if D != 0 {
		goto dB
	}
	xd = *(*int32)(unsafe.Add(a, uint32(c)+84))
	nu = Fn3569(m, d, as, as, Z, xd, gx)
	a = m.M
	xe = m.ExcPending
	if xe != 0 {
		goto a
	}
	if nu == 0 {
		h = 17
		aC = ns
		goto b
	}
	dV = nu
	goto al
cl:
	be = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(e) <= uint32(be) {
		goto dC
	}
	m3 = e - be
	dR = be
dD:
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	if 9 < uint32((m4-48)&255) {
		cA = m4
		aU = dR
		goto a5
	}
	m5 = 1
	m6 = dR + m5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = m6
	m7 = m3 - m5
	if m7 != 0 {
		m3 = m7
		dR = m6
		goto dD
	}
	cA = 0
	aU = e
a5:
	if cA == 35 {
		goto P
	}
	if uint32(e) <= uint32(aU) {
		goto P
	}
	if cA&239 == 47 {
		goto P
	}
	if D != 0 {
		goto P
	}
	wU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if base.B2i32(cA == 92)&base.B2i32(wU != 1) == 0 {
		goto dE
	}
P:
	if aU != be {
		goto dF
	}
	if D == 0 {
		h = 17
		goto b
	}
	goto aU
cm:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	mR = *(*int32)(unsafe.Add(a, uint32(c)+84))
	f8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if f8 != 0 {
		goto dG
	}
dH:
	wm = Fn2996(m, c, mR, 8834400, 4)
	a = m.M
	wn = m.ExcPending
	if wn != 0 {
		goto a
	}
	wo = *(*int32)(unsafe.Add(a, uint32(c)))
	if wo == 0 {
		A = d
		y = b
		B = f
		goto e
	}
dI:
	wp = *(*int32)(unsafe.Add(a, uint32(Z)))
	mS = 1
	if uint32(wp-mS) <= uint32(mS) {
		goto dJ
	}
dK:
	*(*int32)(unsafe.Add(a, uint32(Z))) = 5
	dP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(e) <= uint32(dP) {
		gc = 0
		goto a6
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	if f9 != 47 {
		goto dL
	}
	mY = dP
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = mY + 1
	h = 15
	ab = 21950784
	goto b
cn:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(e) <= uint32(dK) {
		goto a7
	}
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	if mz != 47 {
		goto dN
	}
	mF = dK
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = mF + 1
	h = 16
	goto b
co:
	vG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mo = base.B2i32(vG == 1)
	aD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(e) <= uint32(aD) {
		goto dP
	}
	aj = aD
	aE = mo
dQ:
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	switch fY - 35 {
	case 0, 12, 28, 57:
		cw = aj
		f0 = aE
		goto a8
	case 1, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 54, 55, 56:
		goto dR
	case 2:
		goto dS
	case 53:
		goto a9
	default:
	}
	if fY == 120 {
		goto a9
	}
dR:
	mq = aj + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = mq
	if base.I32_extend8_s(fY) < 0 {
		goto dT
	}
	mr = aE
dU:
	cv = mq
	dJ = mr
ba:
	if uint32(cv) < uint32(e) {
		aj = cv
		aE = dJ
		goto dQ
	}
	cw = cv
	f0 = dJ
a8:
	if D != 0 {
		goto Q
	}
	if cw-aD != 2 {
		goto Q
	}
	vK = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if 25 < uint32((vK&223-65)&255) {
		goto Q
	}
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+1)))
	if base.B2i32(mv != 124)&base.B2i32(mv != 58) != 0 {
		goto Q
	}
	f1 = Fn3568(m, d, aD, 28)
	a = m.M
	vL = m.ExcPending
	if vL != 0 {
		goto a
	}
	if f1 != 0 {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	h = 18
	goto b
cp:
	mc = 0
	ba = *(*int32)(unsafe.Add(a, uint32(b)+8))
	md = base.B2i32(uint32(e) <= uint32(ba))
	if md == mc {
		goto dW
	}
	bN = mc
dX:
	vo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if vo != 1 {
		goto dY
	}
	if D != 0 {
		goto bb
	}
	if bN != 35 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba + 1
	h = 21
	goto b
cq:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a6
	kk = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(e) <= uint32(a6) {
		goto d0
	}
	av = kk
	ad = a6
d1:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+uint32(_consts[0]))))
	if sx == 0 {
		aQ = av
		goto w
	}
	switch bE - 37 {
	case 0:
		goto d2
	default:
	case 10:
		goto d3
	}
	if D == 0 {
		goto d4
	}
d5:
	if bE != 46 {
		goto d6
	}
	sU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ad == sU {
		goto bc
	}
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(ad-1))))
	if ky == 47 {
		goto bc
	}
	if ky != 92 {
		aQ = av
		goto w
	}
	sV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if sV == 1 {
		aQ = av
		goto w
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = av
	sW = Fn3567(m, d, c, b+24, b+20, b+28, e, base.B2i32(D == 0))
	a = m.M
	sX = m.ExcPending
	if sX != 0 {
		goto a
	}
	if sW != 0 {
		A = d
		y = b
		B = f
		goto e
	}
d7:
	sY = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aQ = sY
w:
	sZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	db = sZ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = db
	if uint32(db) < uint32(e) {
		av = aQ
		ad = db
		goto d1
	}
	kz = aQ
	kA = db
d8:
	s0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	kB = kz
	dc = kA
	dd = s0
d9:
	ck = dc - dd
	kC = *(*int32)(unsafe.Add(a, uint32(c)+84))
	s1 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if s1 == 0 {
		goto ea
	}
	s4 = Fn2999(m, C, kC, ck+2)
	a = m.M
	s5 = m.ExcPending
	if s5 != 0 {
		goto a
	}
	kD = s4
eb:
	if kD == 0 {
		A = d
		y = b
		B = f
		goto e
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(C)))
	s7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	kE = s6 + s7
	s8 = 47
	*(*uint8)(unsafe.Add(a, uint32(kE))) = uint8(s8)
	if dd == dc {
		goto bd
	}
	if ck == 0 {
		goto bd
	}
	base.MemoryCopy(m, kE+1, dd, ck)
bd:
	s9 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	kF = 1
	kG = ck + s9 + kF
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = kG
	ta = *(*int32)(unsafe.Add(a, uint32(c)+52))
	tb = 0
	*(*uint8)(unsafe.Add(a, uint32(ta+kG))) = uint8(tb)
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = kB + kF
	a9 = dc
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a9
	if a9 == 0 {
		A = d
		y = b
		B = f
		goto e
	}
	if uint32(e) <= uint32(a9) {
		X = d
		P = b
		Y = f
		goto j
	}
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if mb != 35 {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a9 + 1
	h = 21
	goto b
cr:
	rQ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(rQ)
	bC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(bC) < uint32(e) {
		goto ee
	}
	ke = bC
ef:
	kf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = kf
	sn = *(*int32)(unsafe.Add(a, uint32(c)+84))
	fk = Fn3566(m, bC, ke, b+12, sn, 21950256, 1, kf)
	a = m.M
	so = m.ExcPending
	if so != 0 {
		goto a
	}
	if fk != 0 {
		goto eg
	}
	kg = c + 52
	kh = b + 12
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+4))
	sp = *(*int32)(unsafe.Add(a, uint32(kh)))
	sq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if sq != 0 {
		goto be
	}
	sr = *(*int32)(unsafe.Add(a, uint32(c)+84))
	ss = Fn2995(m, kg, sr, ki)
	a = m.M
	st = m.ExcPending
	if st != 0 {
		goto a
	}
	if ss != 0 {
		goto be
	}
	fl = 2
eh:
	if n == 0 {
		o = d
		p = fl
		q = b
		r = f
		goto d
	}
	k = fl
	l = b
	goto c
cs:
	if cY == 27 {
		goto ei
	}
	qu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if qu != 1 {
		goto ej
	}
ek:
	eO = 27
	a1 = 20866056
bf:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(e) <= uint32(aq) {
		O = aq
		goto bg
	}
	c4 = aq
el:
	if D != 0 {
		goto bh
	}
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	if qw != 35 {
		goto bh
	}
	O = c4
bg:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+84))
	qN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if qN == 1 {
		goto em
	}
	aO = 8
en:
	qO = m.G0
	x = qO - 176
	m.G0 = x
	jj = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = x + 16
	if 30 < uint32(jj) {
		goto bi
	}
	if int32(1)<<(uint(jj)%32)&1308622855 == 0 {
		goto bi
	}
	qP = Fn3566(m, aq, O, v, aN, 21950256, aO, 0)
	a = m.M
	qQ = m.ExcPending
	if qQ != 0 {
		goto a
	}
	ar = qP
n:
	m.G0 = x + 176
	if ar != 0 {
		goto eo
	}
	jY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(e) <= uint32(jY) {
		X = d
		P = b
		Y = f
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jY + 1
	h = 21
	cY = eO
	cZ = a1
	goto b
ct:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(c2) < uint32(e) {
		goto ep
	}
	i6 = c2
eq:
	qs = *(*int32)(unsafe.Add(a, uint32(c)+84))
	i7 = Fn3566(m, c2, i6, bw, qs, 21950256, 2, 0)
	a = m.M
	qt = m.ExcPending
	if qt != 0 {
		goto a
	}
	if n == 0 {
		o = d
		p = i7
		q = b
		r = f
		goto d
	}
	k = i7
	l = b
	goto c
bj:
	c0 = em + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c0
	if uint32(c0) < uint32(e) {
		goto er
	}
	iE = c0
es:
	if D == 0 {
		goto bk
	}
	if D != 1 {
		goto p
	}
	iF = iE
et:
	switch iF - an - 2 {
	case 0:
		goto eu
	case 1:
		goto ev
	case 2:
		goto ew
	case 3:
		goto ex
	default:
	}
R:
	ac = 21950688
x:
	if D == 0 {
		goto ey
	}
	iS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iT = 1
	ca = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if base.B2i32(iS != iT) != base.B2i32(ca != iT) {
		X = d
		P = b
		Y = f
		goto j
	}
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+50)))
	if p9 != 0 {
		goto bl
	}
	qa = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if qa != 0 {
		goto bl
	}
	if ca != 7 {
		goto ae
	}
	qb = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if qb != 0 {
		X = d
		P = b
		Y = f
		goto j
	}
	goto ae
cb:
	pU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	em = pU
	goto bj
ca:
	el = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(el) < uint32(e) {
		goto ez
	}
eA:
	if D == 0 {
		h = 3
		goto b
	}
	goto p
ez:
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	pT = *(*int32)(unsafe.Add(a, uint32(pS<<2)+uint32(_consts[1])))
	if pT != 255 {
		em = el
		goto bj
	}
	goto eA
eB:
	eH = 8834400
	eI = an
	eJ = 3
eC:
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(eH))))
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(p6)+uint32(_consts[2]))))
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(p7)+uint32(_consts[2]))))
	if iQ != iR {
		goto eD
	}
	eK = 1
	if eJ != 0 {
		eH = eH + eK
		eI = eI + eK
		eJ = eJ - eK
		goto eC
	}
eD:
	if base.B2i32(iQ == iR) == 0 {
		goto R
	}
	ac = 21950784
	goto x
ev:
	ez = 8509657
	eA = an
	eB = 2
eE:
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(p2)+uint32(_consts[2]))))
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(p3)+uint32(_consts[2]))))
	if iM != iN {
		goto eF
	}
	eC = 1
	if eB != 0 {
		ez = ez + eC
		eA = eA + eC
		eB = eB - eC
		goto eE
	}
eF:
	if iM == iN {
		ac = 21950752
		goto x
	}
	eD = 8625881
	eE = an
	eF = 2
eG:
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(p4)+uint32(_consts[2]))))
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(p5)+uint32(_consts[2]))))
	if iO != iP {
		goto eH
	}
	eG = 1
	if eF != 0 {
		eD = eD + eG
		eE = eE + eG
		eF = eF - eG
		goto eG
	}
eH:
	if base.B2i32(iO == iP) == 0 {
		goto R
	}
	ac = 21950768
	goto x
eu:
	ev = 8497782
	ew = an
	ex = 1
eI:
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(p0)+uint32(_consts[2]))))
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(p1)+uint32(_consts[2]))))
	if iK != iL {
		goto eJ
	}
	ey = 1
	if ex != 0 {
		ev = ev + ey
		ew = ew + ey
		ex = ex - ey
		goto eI
	}
eJ:
	if base.B2i32(iK == iL) == 0 {
		goto R
	}
	ac = 21950736
	goto x
ex:
	er = 8522850
	es = an
	et = 4
eK:
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(pY)+uint32(_consts[2]))))
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(pZ)+uint32(_consts[2]))))
	if iI != iJ {
		goto eL
	}
	eu = 1
	if et != 0 {
		er = er + eu
		es = es + eu
		et = et - eu
		goto eK
	}
eL:
	if base.B2i32(iI == iJ) == 0 {
		goto R
	}
	ac = 21950720
	goto x
ew:
	en = 8625734
	eo = an
	ep = 3
eM:
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(pW)+uint32(_consts[2]))))
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(pX)+uint32(_consts[2]))))
	if iG != iH {
		goto eN
	}
	eq = 1
	if ep != 0 {
		en = en + eq
		eo = eo + eq
		ep = ep - eq
		goto eM
	}
eN:
	if base.B2i32(iG == iH) == 0 {
		goto eB
	}
	ac = 21950704
	goto x
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	h = 3
	goto b
er:
	c1 = c0
	iz = iy - em
eO:
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	pV = *(*int32)(unsafe.Add(a, uint32(iA<<2)+uint32(_consts[3])))
	if pV != 255 {
		goto bm
	}
	switch iA - 43 {
	case 0, 2, 3:
		goto bm
	default:
	case 15:
		iF = c1
		goto et
	}
	if D != 0 {
		goto p
	}
	goto bk
eP:
	iE = e
	goto es
bm:
	iB = 1
	iC = c1 + iB
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iC
	iD = iz - iB
	if iD != 0 {
		c1 = iC
		iz = iD
		goto eO
	}
	goto eP
ey:
	p8 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	d5 = p8
	goto ad
bl:
	if ca == 7 {
		X = d
		P = b
		Y = f
		goto j
	}
	goto ae
ep:
	iU = c2
eQ:
	bx = b + 8
	R = *(*int32)(unsafe.Add(a, uint32(bx)))
	iV = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	a0 = iV & 255
	if 0 <= iV {
		goto eR
	}
	if a0&224 == 192 {
		goto eS
	}
	if a0&240 == 224 {
		goto eT
	}
	if a0&248 == 240 {
		goto eU
	}
	c3 = R + 1
an:
	*(*int32)(unsafe.Add(a, uint32(bx))) = c3
	s = 2097151
S:
	J = 0
	if uint32(s-160) <= 2096991 {
		goto eV
	}
	iZ = 255
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(s&iZ)+uint32(_consts[4]))))
	F = base.B2i32(qj != iZ)
f:
	i0 = F
eW:
	if base.B2i32(i0 == 0)&base.B2i32(s != 37) != 0 {
		goto ao
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s != 37 {
		cc = cb
		goto ap
	}
	if e-cb < 2 {
		goto ao
	}
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(qk)+uint32(_consts[5]))))
	if ql == 255 {
		goto ao
	}
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+1)))
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(qm)+uint32(_consts[5]))))
	if qn != 255 {
		cc = cb
		goto ap
	}
ao:
	i1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i1 == 0 {
		goto eX
	}
	i5 = i1
eY:
	eM = Fn2951(m, i5)
	a = m.M
	qq = m.ExcPending
	if qq != 0 {
		goto a
	}
	if eM != 0 {
		goto eZ
	}
e0:
	eN = 2
e1:
	if n == 0 {
		o = d
		p = eN
		q = b
		r = f
		goto d
	}
	k = eN
	l = b
	goto c
e2:
	i6 = cc
	goto eq
ap:
	if uint32(cc) < uint32(e) {
		iU = cc
		goto eQ
	}
	goto e2
eR:
	qc = base.B2i32(e-R <= 0)
	if e-R <= 0 {
		goto e3
	}
	iW = R + 1
e4:
	*(*int32)(unsafe.Add(a, uint32(bx))) = iW
	if e-R <= 0 {
		goto e5
	}
	iX = a0
e6:
	s = iX
	goto S
e3:
	iW = e
	goto e4
e5:
	iX = 2097151
	goto e6
eS:
	if e-R < 2 {
		c3 = e
		goto an
	}
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = R + 2
	s = a0<<6&1984 | qd&127
	goto S
eT:
	if e-R < 3 {
		c3 = e
		goto an
	}
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = R + 3
	iY = 127
	s = qf&iY | (a0<<12&61440 | qe&iY<<6)
	goto S
eU:
	if e-R < 4 {
		c3 = e
		goto an
	}
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(R)+3)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = R + 4
	eL = 127
	s = qi&eL | (a0<<18&1835008 | qg&eL<<12 | qh&eL<<6)
	goto S
eV:
	if 1114111 < uint32(s) {
		F = J
		goto f
	}
	if s&2095104 == 55296 {
		F = J
		goto f
	}
	if uint32(s-64976) < 32 {
		F = J
		goto f
	}
	if s <= 589821 {
		goto e7
	}
	if s <= 851965 {
		goto e8
	}
	if s <= 983037 {
		goto e9
	}
	if uint32(s-983038) < 2 {
		F = J
		goto f
	}
	if uint32(s-1048574) < 2 {
		F = J
		goto f
	}
	if uint32(s-1114110) < 2 {
		F = J
		goto f
	}
r:
	i0 = 1
	goto eW
e7:
	if s <= 327677 {
		goto fa
	}
	if s <= 458749 {
		goto fb
	}
	if uint32(s-458750) < 2 {
		F = J
		goto f
	}
	if 2 <= uint32(s-524286) {
		goto r
	}
	F = J
	goto f
fa:
	if s <= 196605 {
		goto fc
	}
	if uint32(s-196606) < 2 {
		F = J
		goto f
	}
	if 2 <= uint32(s-262142) {
		goto r
	}
	F = J
	goto f
fc:
	if uint32(s-65534) < 2 {
		F = J
		goto f
	}
	if 2 <= uint32(s-131070) {
		goto r
	}
	F = J
	goto f
fb:
	if uint32(s-327678) < 2 {
		F = J
		goto f
	}
	if 2 <= uint32(s-393214) {
		goto r
	}
	F = J
	goto f
e8:
	if s <= 720893 {
		goto fd
	}
	if uint32(s-720894) < 2 {
		F = J
		goto f
	}
	if 2 <= uint32(s-786430) {
		goto r
	}
	F = J
	goto f
fd:
	if uint32(s-589822) < 2 {
		F = J
		goto f
	}
	if 2 <= uint32(s-655358) {
		goto r
	}
	F = J
	goto f
e9:
	if uint32(s-851966) < 2 {
		F = J
		goto f
	}
	if 2 <= uint32(s-917502) {
		goto r
	}
	F = J
	goto f
eZ:
	*(*int32)(unsafe.Add(a, uint32(eM))) = iU
	*(*int64)(unsafe.Add(a, uint32(eM)+4)) = 81604378624
	qr = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cc = qr
	goto ap
eX:
	i2 = Fn3536(m, 1, 16)
	a = m.M
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i2
	i3 = Fn2990(m, i2)
	a = m.M
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	if i3 != 0 {
		eN = i3
		goto e1
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i4 == 0 {
		goto e0
	}
	i5 = i4
	goto eY
ei:
	eO = 27
	a1 = cZ
	goto bf
ej:
	qv = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if qv&-2 != 4 {
		eO = cY
		a1 = cZ
		goto bf
	}
	goto ek
fe:
	O = ce
	goto bg
bh:
	by = b + 8
	S = *(*int32)(unsafe.Add(a, uint32(by)))
	i8 = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	a2 = i8 & 255
	if 0 <= i8 {
		goto ff
	}
	if a2&224 == 192 {
		goto fg
	}
	if a2&240 == 224 {
		goto fh
	}
	if a2&248 == 240 {
		goto fi
	}
	c5 = S + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(by))) = c5
	t = 2097151
T:
	K = 0
	if uint32(t-160) <= 2096991 {
		goto fj
	}
	jc = 255
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(t&jc)+uint32(_consts[4]))))
	G = base.B2i32(qE != jc)
g:
	jd = G
fk:
	if base.B2i32(jd == 0)&base.B2i32(t != 37) != 0 {
		goto ar
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t != 37 {
		ce = cd
		goto as
	}
	if e-cd < 2 {
		goto ar
	}
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(qF)+uint32(_consts[5]))))
	if qG == 255 {
		goto ar
	}
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+1)))
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(qH)+uint32(_consts[5]))))
	if qI != 255 {
		ce = cd
		goto as
	}
ar:
	je = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if je == 0 {
		goto fl
	}
	ji = je
fm:
	eQ = Fn2951(m, ji)
	a = m.M
	qL = m.ExcPending
	if qL != 0 {
		goto a
	}
	if eQ != 0 {
		goto fn
	}
fo:
	eR = 2
fp:
	if n == 0 {
		o = d
		p = eR
		q = b
		r = f
		goto d
	}
	k = eR
	l = b
	goto c
as:
	if uint32(ce) < uint32(e) {
		c4 = ce
		goto el
	}
	goto fe
ff:
	qx = base.B2i32(e-S <= 0)
	if e-S <= 0 {
		goto fq
	}
	i9 = S + 1
fr:
	*(*int32)(unsafe.Add(a, uint32(by))) = i9
	if e-S <= 0 {
		goto fs
	}
	ja = a2
ft:
	t = ja
	goto T
fq:
	i9 = e
	goto fr
fs:
	ja = 2097151
	goto ft
fg:
	if e-S < 2 {
		c5 = e
		goto aq
	}
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	*(*int32)(unsafe.Add(a, uint32(by))) = S + 2
	t = a2<<6&1984 | qy&127
	goto T
fh:
	if e-S < 3 {
		c5 = e
		goto aq
	}
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(S)+2)))
	*(*int32)(unsafe.Add(a, uint32(by))) = S + 3
	jb = 127
	t = qA&jb | (a2<<12&61440 | qz&jb<<6)
	goto T
fi:
	if e-S < 4 {
		c5 = e
		goto aq
	}
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(S)+2)))
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(S)+3)))
	*(*int32)(unsafe.Add(a, uint32(by))) = S + 4
	eP = 127
	t = qD&eP | (a2<<18&1835008 | qB&eP<<12 | qC&eP<<6)
	goto T
fj:
	if 1114111 < uint32(t) {
		G = K
		goto g
	}
	if t&2095104 == 55296 {
		G = K
		goto g
	}
	if uint32(t-64976) < 32 {
		G = K
		goto g
	}
	if t <= 589821 {
		goto fu
	}
	if t <= 851965 {
		goto fv
	}
	if t <= 983037 {
		goto fw
	}
	if uint32(t-983038) < 2 {
		G = K
		goto g
	}
	if uint32(t-1048574) < 2 {
		G = K
		goto g
	}
	if uint32(t-1114110) < 2 {
		G = K
		goto g
	}
s:
	jd = 1
	goto fk
fu:
	if t <= 327677 {
		goto fx
	}
	if t <= 458749 {
		goto fy
	}
	if uint32(t-458750) < 2 {
		G = K
		goto g
	}
	if 2 <= uint32(t-524286) {
		goto s
	}
	G = K
	goto g
fx:
	if t <= 196605 {
		goto fz
	}
	if uint32(t-196606) < 2 {
		G = K
		goto g
	}
	if 2 <= uint32(t-262142) {
		goto s
	}
	G = K
	goto g
fz:
	if uint32(t-65534) < 2 {
		G = K
		goto g
	}
	if 2 <= uint32(t-131070) {
		goto s
	}
	G = K
	goto g
fy:
	if uint32(t-327678) < 2 {
		G = K
		goto g
	}
	if 2 <= uint32(t-393214) {
		goto s
	}
	G = K
	goto g
fv:
	if t <= 720893 {
		goto fA
	}
	if uint32(t-720894) < 2 {
		G = K
		goto g
	}
	if 2 <= uint32(t-786430) {
		goto s
	}
	G = K
	goto g
fA:
	if uint32(t-589822) < 2 {
		G = K
		goto g
	}
	if 2 <= uint32(t-655358) {
		goto s
	}
	G = K
	goto g
fw:
	if uint32(t-851966) < 2 {
		G = K
		goto g
	}
	if 2 <= uint32(t-917502) {
		goto s
	}
	G = K
	goto g
fn:
	*(*int32)(unsafe.Add(a, uint32(eQ))) = c4
	*(*int64)(unsafe.Add(a, uint32(eQ)+4)) = 81604378624
	qM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ce = qM
	goto as
fl:
	jf = Fn3536(m, 1, 16)
	a = m.M
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = jf
	jg = Fn2990(m, jf)
	a = m.M
	qK = m.ExcPending
	if qK != 0 {
		goto a
	}
	if jg != 0 {
		eR = jg
		goto fp
	}
	jh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jh == 0 {
		goto fo
	}
	ji = jh
	goto fm
em:
	aO = 4
	goto en
bi:
	ho = 0
	*(*int64)(unsafe.Add(a, uint32(x)+164)) = ho
	*(*int64)(unsafe.Add(a, uint32(x)+156)) = ho
	*(*int64)(unsafe.Add(a, uint32(x)+148)) = ho
	*(*int32)(unsafe.Add(a, uint32(x)+144)) = a1
	eS = O - aq
	if uint32(O) <= uint32(aq) {
		e2 = eS
		goto bn
	}
	jk = (O - aq) & 3
	if jk == 0 {
		goto fB
	}
	eT = aq
	eU = eS
	jl = jk
fC:
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(qR)+uint32(_consts[6]))))
	if aO&qS != 0 {
		goto fD
	}
	eV = eU
fE:
	jm = 1
	jn = eT + jm
	jo = jl - jm
	if jo != 0 {
		eT = jn
		eU = eV
		jl = jo
		goto fC
	}
	jp = jn
	eW = eV
fF:
	if 4294967292 < uint32(aq-O) {
		e2 = eW
		goto bn
	}
	bz = jp
	eX = eW
fG:
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(qT)+uint32(_consts[6]))))
	if aO&qU != 0 {
		goto fH
	}
	eY = eX
fI:
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(bz+1))))
	qW = int32(*(*uint8)(unsafe.Add(a, uint32(qV)+uint32(_consts[6]))))
	if aO&qW != 0 {
		goto fJ
	}
	eZ = eY
fK:
	jq = 2
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(bz+jq))))
	qY = int32(*(*uint8)(unsafe.Add(a, uint32(qX)+uint32(_consts[6]))))
	if aO&qY != 0 {
		goto fL
	}
	e0 = eZ
fM:
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(bz+3))))
	q0 = int32(*(*uint8)(unsafe.Add(a, uint32(qZ)+uint32(_consts[6]))))
	if aO&q0 != 0 {
		goto fN
	}
	e1 = e0
fO:
	jr = bz + 4
	if jr != O {
		bz = jr
		eX = e1
		goto fG
	}
	e2 = e1
bn:
	js = e2 + 1
	jt = *(*int32)(unsafe.Add(a, uint32(v)))
	if jt == 0 {
		goto fP
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ju = q3 + js
	q4 = *(*int32)(unsafe.Add(a, uint32(jt-4)))
	if uint32(ju) <= uint32(q4) {
		goto at
	}
	q5 = Fn2998(m, v, aN, ju)
	a = m.M
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
	if q5 != 0 {
		goto at
	}
	ar = 2
	goto n
fB:
	jp = aq
	eW = eS
	goto fF
fD:
	eV = eU + 2
	goto fE
fH:
	eY = eX + 2
	goto fI
fJ:
	eZ = eY + 2
	goto fK
fL:
	e0 = eZ + jq
	goto fM
fN:
	e1 = e0 + 2
	goto fO
at:
	jv = x + 144
	q7 = 37
	*(*uint8)(unsafe.Add(a, uint32(x)+13)) = uint8(q7)
	*(*int32)(unsafe.Add(a, uint32(x)+172)) = aq
	jw = aq
fQ:
	if uint32(jw) < uint32(O) {
		goto fR
	}
	jL = 0
	rv = *(*int32)(unsafe.Add(a, uint32(a1)))
	if rv != 8 {
		ar = jL
		goto n
	}
	e6 = x + 8
	jM = 0
	jN = x + 144
	rw = *(*int32)(unsafe.Add(a, uint32(jN)+24))
	if rw == jM {
		e8 = jM
		goto bo
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	if uint32(jv) < uint32(e7+3) {
		e8 = -2
		goto bo
	}
	rx = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	*(*uint8)(unsafe.Add(a, uint32(e7)+2)) = uint8(rx)
	ry = int32(*(*uint16)(unsafe.Add(a, _consts[8])))
	*(*uint16)(unsafe.Add(a, uint32(e7))) = uint16(ry)
	*(*int32)(unsafe.Add(a, uint32(jN)+24)) = 0
	rz = *(*int32)(unsafe.Add(a, uint32(e6)))
	jO = 3
	*(*int32)(unsafe.Add(a, uint32(e6))) = rz + jO
	e8 = jO
bo:
	if e8 == 0 {
		ar = jL
		goto n
	}
fS:
	rA = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(x+16) < uint32(rA) {
		goto fT
	}
fU:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = x + 16
bp:
	rP = *(*int32)(unsafe.Add(a, uint32(x)+172))
	jw = rP
	goto fQ
fP:
	q1 = Fn2995(m, v, aN, js)
	a = m.M
	q2 = m.ExcPending
	if q2 != 0 {
		goto a
	}
	if q1 != 0 {
		goto at
	}
	ar = 2
	goto n
fR:
	bA = x + 172
	T = *(*int32)(unsafe.Add(a, uint32(bA)))
	jx = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	a3 = jx & 255
	if 0 <= jx {
		goto fV
	}
	if a3&224 == 192 {
		goto fW
	}
	if a3&240 == 224 {
		goto fX
	}
	if a3&248 == 240 {
		goto fY
	}
	c6 = T + 1
au:
	*(*int32)(unsafe.Add(a, uint32(bA))) = c6
	a4 = 2097151
U:
	if 1114111 < uint32(a4) {
		goto bp
	}
	rf = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	rg = m.T0[rf].(func(*base.Module, int32, int32, int32, int32) int32)(m, x+144, x+8, jv, a4)
	a = m.M
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	if 0 <= rg {
		goto fS
	}
	e4 = 2
	bV = base.I64_extend_i32_u(a4)
	cf = x + 16
	c7 = 128
	if bV != 0 {
		goto fZ
	}
	rk = 48
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(rk)
	jK = 1
f0:
	ro = Fn3000(m, v, aN, 9188262, 6)
	a = m.M
	rp = m.ExcPending
	if rp != 0 {
		goto a
	}
	if ro == 0 {
		ar = e4
		goto n
	}
	rq = Fn3000(m, v, aN, x+16, jK)
	a = m.M
	rr = m.ExcPending
	if rr != 0 {
		goto a
	}
	if rq == 0 {
		ar = e4
		goto n
	}
	rs = 16947
	*(*uint16)(unsafe.Add(a, uint32(x)+14)) = uint16(rs)
	rt = Fn3000(m, v, aN, x+13, 3)
	a = m.M
	ru = m.ExcPending
	if ru != 0 {
		goto a
	}
	if rt != 0 {
		goto bp
	}
	ar = e4
	goto n
fV:
	q8 = base.B2i32(O-T <= 0)
	if O-T <= 0 {
		goto f1
	}
	jy = T + 1
f2:
	*(*int32)(unsafe.Add(a, uint32(bA))) = jy
	if O-T <= 0 {
		goto f3
	}
	jz = a3
f4:
	a4 = jz
	goto U
f1:
	jy = O
	goto f2
f3:
	jz = 2097151
	goto f4
fW:
	if O-T < 2 {
		c6 = O
		goto au
	}
	q9 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = T + 2
	a4 = a3<<6&1984 | q9&127
	goto U
fX:
	if O-T < 3 {
		c6 = O
		goto au
	}
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(T)+2)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = T + 3
	jA = 127
	a4 = rb&jA | (a3<<12&61440 | ra&jA<<6)
	goto U
fY:
	if O-T < 4 {
		c6 = O
		goto au
	}
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(T)+2)))
	re = int32(*(*uint8)(unsafe.Add(a, uint32(T)+3)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = T + 4
	e3 = 127
	a4 = re&e3 | (a3<<18&1835008 | rc&e3<<12 | rd&e3<<6)
	goto U
bq:
	jK = jJ
	goto f0
br:
	if aP != bB+jE {
		goto f5
	}
f6:
	jJ = aP
	goto bq
f7:
	jF = aP - 1
	pj = 10
	pk = base.I64_div_u_s(d7, pj)
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(d7-pk*pj))+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(cf+jF))) = uint8(rl)
	e5 = jF
	pl = pk
	goto br
fZ:
	bB = base.I32_wrap_i64(int64(uint64(bV) >> 63))
	jB = bB
	hp = bV
f8:
	cg = jB + 1
	z5 = base.I64_div_s(hp, int64(10))
	if 19 <= uint64(hp+9) {
		jB = cg
		hp = z5
		goto f8
	}
	pf = bV >> 63
	hq = bV ^ pf - pf
	if uint32(c7) < uint32(cg) {
		goto f9
	}
	aP = cg
	d7 = hq
ga:
	if bV < 0 {
		goto gb
	}
gc:
	rj = 0
	*(*uint8)(unsafe.Add(a, uint32(cf+aP))) = uint8(rj)
	if aP == bB {
		jJ = bB
		goto bq
	}
	jE = 1
	if (aP-bB)&jE != 0 {
		goto f7
	}
	e5 = aP
	pl = d7
	goto br
f9:
	if c7 != cg {
		goto gd
	}
	pi = hq
ge:
	aP = c7
	d7 = pi
	goto ga
gd:
	pg = hq
	jC = c7
gf:
	ph = base.I64_div_u_s(pg, int64(10))
	jD = jC + 1
	if cg != jD {
		pg = ph
		jC = jD
		goto gf
	}
	pi = ph
	goto ge
gb:
	ri = 45
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(ri)
	goto gc
f5:
	d8 = pl
	jG = bB - e5
	c8 = cf + e5 - 2
gg:
	hr = 10
	pm = base.I64_div_u_s(d8, hr)
	z6 = base.I64_rem_u_s(pm, hr)
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(z6))+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(c8))) = uint8(rm)
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(d8-pm*hr))+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(c8+1))) = uint8(rn)
	jH = 2
	z7 = base.I64_div_u_s(d8, int64(100))
	jI = jG + jH
	if jI != 0 {
		d8 = z7
		jG = jI
		c8 = c8 - jH
		goto gg
	}
	goto f6
fT:
	e9 = x + 16
gh:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e9))))
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(fa)+uint32(_consts[6]))))
	if aO&rB != 0 {
		goto gi
	}
	jR = 0
	fb = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if 4294967293 < uint32(fb) {
		fe = jR
		goto bs
	}
	jS = fb + 2
	fc = *(*int32)(unsafe.Add(a, uint32(v)))
	rG = *(*int32)(unsafe.Add(a, uint32(fc-4)))
	if uint32(rG) < uint32(jS) {
		goto gj
	}
	jT = fc
	jU = fb
gk:
	*(*uint8)(unsafe.Add(a, uint32(jU+jT))) = uint8(fa)
	rJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	jV = 1
	jW = rJ + jV
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = jW
	rK = *(*int32)(unsafe.Add(a, uint32(v)))
	rL = 0
	*(*uint8)(unsafe.Add(a, uint32(rK+jW))) = uint8(rL)
	rM = *(*int32)(unsafe.Add(a, uint32(v)))
	rN = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fe = rM + rN - jV
bs:
	if fe == 0 {
		ar = 2
		goto n
	}
gl:
	jX = e9 + 1
	rO = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(jX) < uint32(rO) {
		e9 = jX
		goto gh
	}
	goto fU
gi:
	jP = 2
	jQ = *(*int32)(unsafe.Add(a, uint32(fa<<(uint(jP)%32))+uint32(_consts[10])))
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(jQ))))
	*(*uint8)(unsafe.Add(a, uint32(x)+14)) = uint8(rC)
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(jQ)+1)))
	*(*uint8)(unsafe.Add(a, uint32(x)+15)) = uint8(rD)
	rE = Fn3000(m, v, aN, x+13, 3)
	a = m.M
	rF = m.ExcPending
	if rF != 0 {
		goto a
	}
	if rE == 0 {
		ar = jP
		goto n
	}
	goto gl
gj:
	fd = Fn2988(m, aN, fc, jS)
	a = m.M
	rH = m.ExcPending
	if rH != 0 {
		goto a
	}
	if fd == 0 {
		fe = jR
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = fd
	rI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	jT = fd
	jU = rI
	goto gk
eo:
	if n == 0 {
		o = d
		p = ar
		q = b
		r = f
		goto d
	}
	k = ar
	l = b
	goto c
ee:
	c9 = bC
gm:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	if base.B2i32(ff != 63)&base.B2i32(ff != 35) == 0 {
		goto gn
	}
	bD = b + 8
	U = *(*int32)(unsafe.Add(a, uint32(bD)))
	j3 = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	a5 = j3 & 255
	if 0 <= j3 {
		goto gp
	}
	if a5&224 == 192 {
		goto gq
	}
	if a5&240 == 224 {
		goto gr
	}
	if a5&248 == 240 {
		goto gs
	}
	da = U + 1
av:
	*(*int32)(unsafe.Add(a, uint32(bD))) = da
	u = 2097151
V:
	L = 0
	if uint32(u-160) <= 2096991 {
		goto gt
	}
	j7 = 255
	se = int32(*(*uint8)(unsafe.Add(a, uint32(u&j7)+uint32(_consts[4]))))
	H = base.B2i32(se != j7)
h:
	j8 = H
gu:
	if base.B2i32(j8 == 0)&base.B2i32(u != 37) != 0 {
		goto aw
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if u != 37 {
		ci = ch
		goto ax
	}
	if e-ch < 2 {
		goto aw
	}
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(sf)+uint32(_consts[5]))))
	if sg == 255 {
		goto aw
	}
	sh = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+1)))
	si = int32(*(*uint8)(unsafe.Add(a, uint32(sh)+uint32(_consts[5]))))
	if si != 255 {
		ci = ch
		goto ax
	}
aw:
	j9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j9 == 0 {
		goto gv
	}
	kd = j9
gw:
	fi = Fn2951(m, kd)
	a = m.M
	sl = m.ExcPending
	if sl != 0 {
		goto a
	}
	if fi != 0 {
		goto gx
	}
gy:
	fj = 2
gz:
	if n == 0 {
		o = d
		p = fj
		q = b
		r = f
		goto d
	}
	k = fj
	l = b
	goto c
gA:
	ke = ci
	goto ef
gn:
	jZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jZ
	rR = *(*int32)(unsafe.Add(a, uint32(c)+84))
	fg = Fn3566(m, bC, c9, b+12, rR, 21950256, 1, jZ)
	a = m.M
	rS = m.ExcPending
	if rS != 0 {
		goto a
	}
	if fg != 0 {
		goto gB
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(j0) <= uint32(bC) {
		goto bt
	}
	rT = int32(*(*uint8)(unsafe.Add(a, uint32(j0-1))))
	if rT != 32 {
		goto bt
	}
	rU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = rU - 1
	rV = *(*int32)(unsafe.Add(a, uint32(c)+84))
	rW = Fn3000(m, b+12, rV, 9209894, 3)
	a = m.M
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	if rW == 0 {
		A = d
		y = b
		B = f
		goto e
	}
bt:
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	rY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	rZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if rZ == 0 {
		goto gC
	}
gD:
	r3 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	r4 = Fn3000(m, C, r3, rY, j1)
	a = m.M
	r5 = m.ExcPending
	if r5 != 0 {
		goto a
	}
	if r4 == 0 {
		A = d
		y = b
		B = f
		goto e
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r6 + 1
	if ff == 35 {
		goto gE
	}
	j2 = 20
gF:
	h = j2
	goto b
gB:
	if n == 0 {
		o = d
		p = fg
		q = b
		r = f
		goto d
	}
	k = fg
	l = b
	goto c
gC:
	r0 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	r1 = Fn2995(m, C, r0, j1)
	a = m.M
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	if r1 == 0 {
		A = d
		y = b
		B = f
		goto e
	}
	goto gD
gE:
	j2 = 21
	goto gF
ax:
	if uint32(ci) < uint32(e) {
		c9 = ci
		goto gm
	}
	goto gA
gp:
	r7 = base.B2i32(e-U <= 0)
	if e-U <= 0 {
		goto gG
	}
	j4 = U + 1
gH:
	*(*int32)(unsafe.Add(a, uint32(bD))) = j4
	if e-U <= 0 {
		goto gI
	}
	j5 = a5
gJ:
	u = j5
	goto V
gG:
	j4 = e
	goto gH
gI:
	j5 = 2097151
	goto gJ
gq:
	if e-U < 2 {
		da = e
		goto av
	}
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = U + 2
	u = a5<<6&1984 | r8&127
	goto V
gr:
	if e-U < 3 {
		da = e
		goto av
	}
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(U)+2)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = U + 3
	j6 = 127
	u = sa&j6 | (a5<<12&61440 | r9&j6<<6)
	goto V
gs:
	if e-U < 4 {
		da = e
		goto av
	}
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(U)+2)))
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(U)+3)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = U + 4
	fh = 127
	u = sd&fh | (a5<<18&1835008 | sb&fh<<12 | sc&fh<<6)
	goto V
gt:
	if 1114111 < uint32(u) {
		H = L
		goto h
	}
	if u&2095104 == 55296 {
		H = L
		goto h
	}
	if uint32(u-64976) < 32 {
		H = L
		goto h
	}
	if u <= 589821 {
		goto gK
	}
	if u <= 851965 {
		goto gL
	}
	if u <= 983037 {
		goto gM
	}
	if uint32(u-983038) < 2 {
		H = L
		goto h
	}
	if uint32(u-1048574) < 2 {
		H = L
		goto h
	}
	if uint32(u-1114110) < 2 {
		H = L
		goto h
	}
t:
	j8 = 1
	goto gu
gK:
	if u <= 327677 {
		goto gN
	}
	if u <= 458749 {
		goto gO
	}
	if uint32(u-458750) < 2 {
		H = L
		goto h
	}
	if 2 <= uint32(u-524286) {
		goto t
	}
	H = L
	goto h
gN:
	if u <= 196605 {
		goto gP
	}
	if uint32(u-196606) < 2 {
		H = L
		goto h
	}
	if 2 <= uint32(u-262142) {
		goto t
	}
	H = L
	goto h
gP:
	if uint32(u-65534) < 2 {
		H = L
		goto h
	}
	if 2 <= uint32(u-131070) {
		goto t
	}
	H = L
	goto h
gO:
	if uint32(u-327678) < 2 {
		H = L
		goto h
	}
	if 2 <= uint32(u-393214) {
		goto t
	}
	H = L
	goto h
gL:
	if u <= 720893 {
		goto gQ
	}
	if uint32(u-720894) < 2 {
		H = L
		goto h
	}
	if 2 <= uint32(u-786430) {
		goto t
	}
	H = L
	goto h
gQ:
	if uint32(u-589822) < 2 {
		H = L
		goto h
	}
	if 2 <= uint32(u-655358) {
		goto t
	}
	H = L
	goto h
gM:
	if uint32(u-851966) < 2 {
		H = L
		goto h
	}
	if 2 <= uint32(u-917502) {
		goto t
	}
	H = L
	goto h
gx:
	*(*int32)(unsafe.Add(a, uint32(fi))) = c9
	*(*int64)(unsafe.Add(a, uint32(fi)+4)) = 81604378624
	sm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ci = sm
	goto ax
gv:
	ka = Fn3536(m, 1, 16)
	a = m.M
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ka
	kb = Fn2990(m, ka)
	a = m.M
	sk = m.ExcPending
	if sk != 0 {
		goto a
	}
	if kb != 0 {
		fj = kb
		goto gz
	}
	kc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if kc == 0 {
		goto gy
	}
	kd = kc
	goto gw
eg:
	if n == 0 {
		o = d
		p = fk
		q = b
		r = f
		goto d
	}
	k = fk
	l = b
	goto c
be:
	su = *(*int32)(unsafe.Add(a, uint32(c)+84))
	sv = Fn3000(m, kg, su, sp, ki)
	a = m.M
	sw = m.ExcPending
	if sw != 0 {
		goto a
	}
	if sv != 0 {
		goto gR
	}
	kj = 2
gS:
	fl = kj
	goto eh
gR:
	kj = 0
	goto gS
D:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = av
	fp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	de = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(de) < uint32(fp) {
		goto gT
	}
gU:
	fq = 0
	kM = base.B2i32(D == fq)
	tn = m.G0
	g = tn - 1040
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+1024)) = fp
	fr = g + 1024
	df = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if df == fq {
		goto gV
	}
	if uint32(fr) < uint32(df+g+2) {
		goto gW
	}
	dg = g
	ft = df
	kO = fr
gX:
	if ft != 0 {
		goto gY
	}
gZ:
	tr = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	fu = dg
	kP = kO
	fv = dg + tr
g0:
	ts = 47
	*(*uint8)(unsafe.Add(a, uint32(fv))) = uint8(ts)
	fw = fv + 1
	*(*int32)(unsafe.Add(a, uint32(g)+1028)) = fw
	*(*int32)(unsafe.Add(a, uint32(g)+1032)) = fw
	tt = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(g)+1036)) = tt
	kQ = *(*int32)(unsafe.Add(a, uint32(g)+1024))
	if uint32(e) <= uint32(kQ) {
		aT = fu
		ct = fw
		goto ay
	}
	j = fu
	kR = kQ
	ag = kP
g1:
	ai = kR
g2:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	dh = base.I32_extend8_s(a7)
	if dh < 0 {
		goto g3
	}
	if a7 != 92 {
		goto g4
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if tQ == 1 {
		goto bu
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k7 == 0 {
		goto g5
	}
	la = k7
g6:
	fC = Fn2951(m, la)
	a = m.M
	tU = m.ExcPending
	if tU != 0 {
		goto a
	}
	if fC == 0 {
		ae = j
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(fC)+4)) = 94489280512
	*(*int32)(unsafe.Add(a, uint32(fC))) = ai
	lb = *(*int32)(unsafe.Add(a, uint32(g)+1028))
	tV = 47
	*(*uint8)(unsafe.Add(a, uint32(lb))) = uint8(tV)
	do = lb + 1
	*(*int32)(unsafe.Add(a, uint32(g)+1028)) = do
	lc = *(*int32)(unsafe.Add(a, uint32(g)+1032))
	if uint32(do) < uint32(ag) {
		goto g7
	}
	dp = do - j
	fD = dp << 1
	if j == g {
		goto g8
	}
	ld = Fn3535(m, j, fD)
	a = m.M
	tX = m.ExcPending
	if tX != 0 {
		goto a
	}
	if ld != 0 {
		bK = ld
		goto az
	}
	tY = Fn3537(m, j)
	a = m.M
	tZ = m.ExcPending
	if tZ != 0 {
		goto a
	}
	W = 0
k:
	m.G0 = g + 1040
	a9 = W
	goto ec
d0:
	kB = kk
	dc = a6
	dd = a6
	goto d9
d2:
	if e-ad < 3 {
		goto D
	}
	km = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(km)+uint32(_consts[5]))))
	if sy == 255 {
		goto D
	}
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+2)))
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(kn)+uint32(_consts[5]))))
	if sz == 255 {
		goto D
	}
	if km != 50 {
		goto W
	}
	if kn|32 != 101 {
		goto W
	}
	sA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ad == sA {
		goto bv
	}
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(ad-1))))
	if ko == 47 {
		goto bv
	}
	if ko != 92 {
		goto W
	}
	sB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if sB == 1 {
		goto W
	}
bv:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = av
	sC = Fn3567(m, d, c, b+24, b+20, b+28, e, base.B2i32(D == 0))
	a = m.M
	sD = m.ExcPending
	if sD != 0 {
		goto a
	}
	if sC != 0 {
		A = d
		y = b
		B = f
		goto e
	}
	goto d7
d3:
	kl = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad + kl
	aQ = av + kl
	goto w
W:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad + 2
	aQ = av
	goto w
d4:
	if base.B2i32(bE == 63)|base.B2i32(bE == 35) != 0 {
		kz = av
		kA = ad
		goto d8
	}
	goto d5
d6:
	if bE != 92 {
		goto D
	}
	sE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if sE == 1 {
		goto D
	}
	kp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if kp == 0 {
		goto g9
	}
	ks = kp
ha:
	fm = Fn2951(m, ks)
	a = m.M
	sI = m.ExcPending
	if sI != 0 {
		goto a
	}
	if fm == 0 {
		A = d
		y = b
		B = f
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(fm)+4)) = 94489280512
	*(*int32)(unsafe.Add(a, uint32(fm))) = ad
	fn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cj = ad - fn
	kt = *(*int32)(unsafe.Add(a, uint32(c)+84))
	sJ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if sJ == 0 {
		goto hb
	}
	sM = Fn2999(m, C, kt, cj+2)
	a = m.M
	sN = m.ExcPending
	if sN != 0 {
		goto a
	}
	ku = sM
hc:
	if ku == 0 {
		A = d
		y = b
		B = f
		goto e
	}
	sO = *(*int32)(unsafe.Add(a, uint32(C)))
	sP = *(*int32)(unsafe.Add(a, uint32(aa)))
	kv = sO + sP
	sQ = 47
	*(*uint8)(unsafe.Add(a, uint32(kv))) = uint8(sQ)
	if fn == ad {
		goto bw
	}
	if cj == 0 {
		goto bw
	}
	base.MemoryCopy(m, kv+1, fn, cj)
bw:
	fo = 1
	sR = *(*int32)(unsafe.Add(a, uint32(aa)))
	kw = cj + sR + fo
	*(*int32)(unsafe.Add(a, uint32(aa))) = kw
	sS = *(*int32)(unsafe.Add(a, uint32(C)))
	sT = 0
	*(*uint8)(unsafe.Add(a, uint32(sS+kw))) = uint8(sT)
	kx = ad + fo
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = kx
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kx
	aQ = av + fo
	goto w
g9:
	kq = Fn3536(m, 1, 16)
	a = m.M
	sF = m.ExcPending
	if sF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = kq
	sG = Fn2990(m, kq)
	a = m.M
	sH = m.ExcPending
	if sH != 0 {
		goto a
	}
	if sG != 0 {
		A = d
		y = b
		B = f
		goto e
	}
	kr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if kr == 0 {
		A = d
		y = b
		B = f
		goto e
	}
	ks = kr
	goto ha
hb:
	sK = Fn2995(m, C, kt, cj+1)
	a = m.M
	sL = m.ExcPending
	if sL != 0 {
		goto a
	}
	ku = sK
	goto hc
ea:
	s2 = Fn2995(m, C, kC, ck+1)
	a = m.M
	s3 = m.ExcPending
	if s3 != 0 {
		goto a
	}
	kD = s2
	goto eb
gT:
	kH = fp - 1
	cl = kH - de
	kI = *(*int32)(unsafe.Add(a, uint32(c)+84))
	tc = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if tc == 0 {
		goto hd
	}
	tf = Fn2999(m, C, kI, cl+2)
	a = m.M
	tg = m.ExcPending
	if tg != 0 {
		goto a
	}
	kJ = tf
he:
	if kJ == 0 {
		A = d
		y = b
		B = f
		goto e
	}
	th = *(*int32)(unsafe.Add(a, uint32(C)))
	ti = *(*int32)(unsafe.Add(a, uint32(aa)))
	kK = th + ti
	tj = 47
	*(*uint8)(unsafe.Add(a, uint32(kK))) = uint8(tj)
	if de == kH {
		goto bx
	}
	if cl == 0 {
		goto bx
	}
	base.MemoryCopy(m, kK+1, de, cl)
bx:
	tk = *(*int32)(unsafe.Add(a, uint32(aa)))
	kL = cl + tk + 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = kL
	tl = *(*int32)(unsafe.Add(a, uint32(C)))
	tm = 0
	*(*uint8)(unsafe.Add(a, uint32(tl+kL))) = uint8(tm)
	goto gU
hd:
	td = Fn2995(m, C, kI, cl+1)
	a = m.M
	te = m.ExcPending
	if te != 0 {
		goto a
	}
	kJ = td
	goto he
gV:
	fu = g
	kP = fr
	fv = g
	goto g0
gW:
	kN = df + 1024
	fs = Fn3534(m, kN)
	a = m.M
	to = m.ExcPending
	if to != 0 {
		goto a
	}
	if fs != 0 {
		tp = *(*int32)(unsafe.Add(a, uint32(c)+56))
		dg = fs
		ft = tp
		kO = fs + kN
		goto gX
	}
	W = 0
	goto k
gY:
	tq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	base.MemoryCopy(m, dg, tq, ft)
	goto gZ
l:
	ma = 0
	if ae == g {
		W = ma
		goto k
	}
	vl = Fn3537(m, ae)
	a = m.M
	vm = m.ExcPending
	if vm != 0 {
		goto a
	}
	W = ma
	goto k
E:
	ae = cu
	goto l
ay:
	lZ = *(*int32)(unsafe.Add(a, uint32(g)+1036))
	if lZ != 0 {
		goto y
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u7 != 7 {
		goto y
	}
	dF = *(*int32)(unsafe.Add(a, uint32(g)+1032))
	switch ct - dF - 2 {
	case 0:
		goto by
	case 1:
		goto hf
	default:
	}
y:
	l8 = c + 52
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = lZ + 1
	l9 = ct - aT
	vb = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if vb == 0 {
		goto hg
	}
hh:
	vf = *(*int32)(unsafe.Add(a, uint32(c)+84))
	vg = Fn3000(m, l8, vf, aT, l9)
	a = m.M
	vh = m.ExcPending
	if vh != 0 {
		goto a
	}
	if vg == 0 {
		cu = aT
		goto E
	}
	if aT != g {
		goto hi
	}
hj:
	vk = *(*int32)(unsafe.Add(a, uint32(g)+1024))
	W = vk
	goto k
hk:
	aT = dD
	ct = fS
	goto ay
aA:
	if uint32(dE) < uint32(e) {
		j = dD
		kR = dE
		ag = fT
		goto g1
	}
	goto hk
bz:
	if uint32(fO) <= uint32(ai) {
		goto hl
	}
	fQ = ai
	cs = dC
hm:
	u1 = int32(*(*uint8)(unsafe.Add(a, uint32(fQ))))
	u2 = 37
	*(*uint8)(unsafe.Add(a, uint32(cs))) = uint8(u2)
	lU = 1
	lV = 2
	lW = u1 << (uint(lV) % 32)
	u3 = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[10])))
	u4 = int32(*(*uint8)(unsafe.Add(a, uint32(u3))))
	*(*uint8)(unsafe.Add(a, uint32(cs+lU))) = uint8(u4)
	u5 = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[10])))
	u6 = int32(*(*uint8)(unsafe.Add(a, uint32(u5)+1)))
	*(*uint8)(unsafe.Add(a, uint32(cs+lV))) = uint8(u6)
	fR = cs + 3
	lX = fQ + lU
	lY = *(*int32)(unsafe.Add(a, uint32(g)+1024))
	if uint32(lX) < uint32(lY) {
		fQ = lX
		cs = fR
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(g)+1028)) = fR
	dD = fN
	dE = lY
	fS = fR
	fT = fP
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(g)+1032)) = bM + (tG - j)
	lT = bM + dj
	*(*int32)(unsafe.Add(a, uint32(g)+1028)) = lT
	u0 = *(*int32)(unsafe.Add(a, uint32(g)+1024))
	fN = bM
	dC = lT
	fO = u0
	fP = bM + fA
	goto bz
o:
	uZ = *(*int32)(unsafe.Add(a, uint32(g)+1024))
	lS = uZ + 1
	*(*int32)(unsafe.Add(a, uint32(g)+1024)) = lS
	dD = aJ
	dE = lS
	fS = aK
	fT = aL
	goto aA
bA:
	lQ = *(*int32)(unsafe.Add(a, uint32(g)+1036))
	if lQ != 0 {
		goto z
	}
	uV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uV != 7 {
		goto z
	}
	switch cr - cq - 2 {
	case 0:
		goto bB
	case 1:
		goto hn
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(g)+1032)) = cr
	*(*int32)(unsafe.Add(a, uint32(g)+1036)) = lQ + 1
	aJ = lO
	aK = cr
	aL = lP
	goto o
aC:
	lN = bL + dm
	*(*int32)(unsafe.Add(a, uint32(g)+1028)) = lN
	lO = bL
	cq = bL + (k5 - j)
	cr = lN
	lP = bL + fB
	goto bA
bC:
	lL = *(*int32)(unsafe.Add(a, uint32(g)+1036))
	if lL != 0 {
		goto A
	}
	uR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uR != 7 {
		goto A
	}
	switch cp - co - 2 {
	case 0:
		goto bD
	case 1:
		goto ho
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(g)+1032)) = cp
	*(*int32)(unsafe.Add(a, uint32(g)+1036)) = lL + 1
	aJ = lJ
	aK = cp
	aL = lK
	goto o
az:
	lI = bK + dp
	*(*int32)(unsafe.Add(a, uint32(g)+1028)) = lI
	lJ = bK
	co = bK + (lc - j)
	cp = lI
	lK = bK + fD
	goto bC
bE:
	uH = 37
	*(*uint8)(unsafe.Add(a, uint32(cn))) = uint8(uH)
	lC = a7 << 2
	uI = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[10])))
	uJ = int32(*(*uint8)(unsafe.Add(a, uint32(uI))))
	*(*uint8)(unsafe.Add(a, uint32(cn)+1)) = uint8(uJ)
	uK = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[10])))
	uL = int32(*(*uint8)(unsafe.Add(a, uint32(uK)+1)))
	*(*uint8)(unsafe.Add(a, uint32(cn)+2)) = uint8(uL)
	lD = cn + 3
	*(*int32)(unsafe.Add(a, uint32(g)+1028)) = lD
	uM = *(*int32)(unsafe.Add(a, uint32(g)+1024))
	lE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if lE == 0 {
		goto hp
	}
	lH = lE
hq:
	fM = Fn2951(m, lH)
	a = m.M
	uQ = m.ExcPending
	if uQ != 0 {
		goto a
	}
	if fM == 0 {
		cu = cm
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(fM)+4)) = 81604378624
	*(*int32)(unsafe.Add(a, uint32(fM))) = uM
	aJ = cm
	aK = lD
	aL = lB
	goto o
aD:
	*(*int32)(unsafe.Add(a, uint32(g)+1032)) = bJ + (t1 - j)
	cm = bJ
	cn = bJ + dr
	lB = bJ + fF
	goto bE
hr:
	uG = *(*int32)(unsafe.Add(a, uint32(g)+1028))
	aT = j
	ct = uG
	goto ay
g3:
	bF = g + 1024
	V = *(*int32)(unsafe.Add(a, uint32(bF)))
	kS = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	a8 = kS & 255
	if 0 <= kS {
		goto hs
	}
	if a8&224 == 192 {
		goto ht
	}
	if a8&240 == 224 {
		goto hu
	}
	if a8&248 == 240 {
		goto hv
	}
	di = V + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(bF))) = di
	w = 2097151
X:
	N = 0
	if uint32(w-160) <= 2096991 {
		goto hw
	}
	kW = 255
	tB = int32(*(*uint8)(unsafe.Add(a, uint32(w&kW)+uint32(_consts[4]))))
	I = base.B2i32(tB != kW)
i:
	kX = I
hx:
	if kX == 0 {
		goto hy
	}
hz:
	fz = *(*int32)(unsafe.Add(a, uint32(g)+1028))
	k2 = *(*int32)(unsafe.Add(a, uint32(g)+1024))
	if uint32(fz+(k2-ai)*3+1) < uint32(ag) {
		goto hA
	}
	tG = *(*int32)(unsafe.Add(a, uint32(g)+1032))
	dj = fz - j
	fA = dj << 1
	if j == g {
		goto hB
	}
	k3 = Fn3535(m, j, fA)
	a = m.M
	tI = m.ExcPending
	if tI != 0 {
		goto a
	}
	if k3 != 0 {
		bM = k3
		goto aB
	}
	tJ = Fn3537(m, j)
	a = m.M
	tK = m.ExcPending
	if tK != 0 {
		goto a
	}
	W = 0
	goto k
hs:
	tu = base.B2i32(e-V <= 0)
	if e-V <= 0 {
		goto hC
	}
	kT = V + 1
hD:
	*(*int32)(unsafe.Add(a, uint32(bF))) = kT
	if e-V <= 0 {
		goto hE
	}
	kU = a8
hF:
	w = kU
	goto X
hC:
	kT = e
	goto hD
hE:
	kU = 2097151
	goto hF
ht:
	if e-V < 2 {
		di = e
		goto aE
	}
	tv = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = V + 2
	w = a8<<6&1984 | tv&127
	goto X
hu:
	if e-V < 3 {
		di = e
		goto aE
	}
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = V + 3
	kV = 127
	w = tx&kV | (a8<<12&61440 | tw&kV<<6)
	goto X
hv:
	if e-V < 4 {
		di = e
		goto aE
	}
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	tz = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2)))
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(V)+3)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = V + 4
	fx = 127
	w = tA&fx | (a8<<18&1835008 | ty&fx<<12 | tz&fx<<6)
	goto X
hw:
	if 1114111 < uint32(w) {
		I = N
		goto i
	}
	if w&2095104 == 55296 {
		I = N
		goto i
	}
	if uint32(w-64976) < 32 {
		I = N
		goto i
	}
	if w <= 589821 {
		goto hG
	}
	if w <= 851965 {
		goto hH
	}
	if w <= 983037 {
		goto hI
	}
	if uint32(w-983038) < 2 {
		I = N
		goto i
	}
	if uint32(w-1048574) < 2 {
		I = N
		goto i
	}
	if uint32(w-1114110) < 2 {
		I = N
		goto i
	}
u:
	kX = 1
	goto hx
hG:
	if w <= 327677 {
		goto hJ
	}
	if w <= 458749 {
		goto hK
	}
	if uint32(w-458750) < 2 {
		I = N
		goto i
	}
	if 2 <= uint32(w-524286) {
		goto u
	}
	I = N
	goto i
hJ:
	if w <= 196605 {
		goto hL
	}
	if uint32(w-196606) < 2 {
		I = N
		goto i
	}
	if 2 <= uint32(w-262142) {
		goto u
	}
	I = N
	goto i
hL:
	if uint32(w-65534) < 2 {
		I = N
		goto i
	}
	if 2 <= uint32(w-131070) {
		goto u
	}
	I = N
	goto i
hK:
	if uint32(w-327678) < 2 {
		I = N
		goto i
	}
	if 2 <= uint32(w-393214) {
		goto u
	}
	I = N
	goto i
hH:
	if w <= 720893 {
		goto hM
	}
	if uint32(w-720894) < 2 {
		I = N
		goto i
	}
	if 2 <= uint32(w-786430) {
		goto u
	}
	I = N
	goto i
hM:
	if uint32(w-589822) < 2 {
		I = N
		goto i
	}
	if 2 <= uint32(w-655358) {
		goto u
	}
	I = N
	goto i
hI:
	if uint32(w-851966) < 2 {
		I = N
		goto i
	}
	if 2 <= uint32(w-917502) {
		goto u
	}
	I = N
	goto i
hy:
	kY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if kY == 0 {
		goto hN
	}
	k1 = kY
hO:
	fy = Fn2951(m, k1)
	a = m.M
	tF = m.ExcPending
	if tF != 0 {
		goto a
	}
	if fy == 0 {
		ae = j
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(fy)+4)) = 81604378624
	*(*int32)(unsafe.Add(a, uint32(fy))) = ai
	goto hz
hN:
	kZ = Fn3536(m, 1, 16)
	a = m.M
	tC = m.ExcPending
	if tC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = kZ
	tD = Fn2990(m, kZ)
	a = m.M
	tE = m.ExcPending
	if tE != 0 {
		goto a
	}
	if tD != 0 {
		ae = j
		goto l
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k0 == 0 {
		ae = j
		goto l
	}
	k1 = k0
	goto hO
hA:
	fN = j
	dC = fz
	fO = k2
	fP = ag
	goto bz
hB:
	dk = Fn3534(m, fA)
	a = m.M
	tH = m.ExcPending
	if tH != 0 {
		goto a
	}
	if dk == 0 {
		goto hP
	}
	if dj == 0 {
		bM = dk
		goto aB
	}
	base.MemoryCopy(m, dk, j, dj)
	bM = dk
	goto aB
hP:
	W = 0
	goto k
bu:
	if D == fq {
		goto hQ
	}
hR:
	t0 = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[6]))))
	if t0&16 != 0 {
		goto hS
	}
	switch a7 - 37 {
	case 0:
		goto hT
	default:
	case 9:
		goto hU
	}
	uq = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[4]))))
	if uq == 255 {
		goto hV
	}
hW:
	lt = *(*int32)(unsafe.Add(a, uint32(g)+1028))
	*(*uint8)(unsafe.Add(a, uint32(lt))) = uint8(dh)
	dw = lt + 1
	*(*int32)(unsafe.Add(a, uint32(g)+1028)) = dw
	if uint32(dw) < uint32(ag) {
		goto hX
	}
	uv = *(*int32)(unsafe.Add(a, uint32(g)+1032))
	dx = dw - j
	fK = dx << 1
	if j == g {
		goto hY
	}
	lu = Fn3535(m, j, fK)
	a = m.M
	ux = m.ExcPending
	if ux != 0 {
		goto a
	}
	if lu != 0 {
		bG = lu
		goto aF
	}
	uy = Fn3537(m, j)
	a = m.M
	uz = m.ExcPending
	if uz != 0 {
		goto a
	}
	W = 0
	goto k
g4:
	if a7 != 47 {
		goto bu
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(g)+1028))
	tL = 47
	*(*uint8)(unsafe.Add(a, uint32(k4))) = uint8(tL)
	dl = k4 + 1
	*(*int32)(unsafe.Add(a, uint32(g)+1028)) = dl
	k5 = *(*int32)(unsafe.Add(a, uint32(g)+1032))
	if uint32(dl) < uint32(ag) {
		goto hZ
	}
	dm = dl - j
	fB = dm << 1
	if j == g {
		goto h0
	}
	k6 = Fn3535(m, j, fB)
	a = m.M
	tN = m.ExcPending
	if tN != 0 {
		goto a
	}
	if k6 != 0 {
		bL = k6
		goto aC
	}
	tO = Fn3537(m, j)
	a = m.M
	tP = m.ExcPending
	if tP != 0 {
		goto a
	}
	W = 0
	goto k
hZ:
	lO = j
	cq = k5
	cr = dl
	lP = ag
	goto bA
h0:
	dn = Fn3534(m, fB)
	a = m.M
	tM = m.ExcPending
	if tM != 0 {
		goto a
	}
	if dn == 0 {
		goto h1
	}
	if dm == 0 {
		bL = dn
		goto aC
	}
	base.MemoryCopy(m, dn, j, dm)
	bL = dn
	goto aC
h1:
	W = 0
	goto k
g5:
	k8 = Fn3536(m, 1, 16)
	a = m.M
	tR = m.ExcPending
	if tR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k8
	tS = Fn2990(m, k8)
	a = m.M
	tT = m.ExcPending
	if tT != 0 {
		goto a
	}
	if tS != 0 {
		ae = j
		goto l
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k9 == 0 {
		ae = j
		goto l
	}
	la = k9
	goto g6
g7:
	lJ = j
	co = lc
	cp = do
	lK = ag
	goto bC
g8:
	dq = Fn3534(m, fD)
	a = m.M
	tW = m.ExcPending
	if tW != 0 {
		goto a
	}
	if dq == 0 {
		goto h2
	}
	if dp == 0 {
		bK = dq
		goto az
	}
	base.MemoryCopy(m, dq, j, dp)
	bK = dq
	goto az
h2:
	W = 0
	goto k
bF:
	goto hr
hQ:
	if base.B2i32(dh == 63)|base.B2i32(dh == 35) != 0 {
		goto bF
	}
	goto hR
hS:
	fE = *(*int32)(unsafe.Add(a, uint32(g)+1028))
	if uint32(fE+4) < uint32(ag) {
		goto h3
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(g)+1032))
	dr = fE - j
	fF = dr << 1
	if j == g {
		goto h4
	}
	le = Fn3535(m, j, fF)
	a = m.M
	t3 = m.ExcPending
	if t3 != 0 {
		goto a
	}
	if le != 0 {
		bJ = le
		goto aD
	}
	t4 = Fn3537(m, j)
	a = m.M
	t5 = m.ExcPending
	if t5 != 0 {
		goto a
	}
	W = 0
	goto k
h3:
	cm = j
	cn = fE
	lB = ag
	goto bE
h4:
	ds = Fn3534(m, fF)
	a = m.M
	t2 = m.ExcPending
	if t2 != 0 {
		goto a
	}
	if ds == 0 {
		goto h5
	}
	if dr == 0 {
		bJ = ds
		goto aD
	}
	base.MemoryCopy(m, ds, j, dr)
	bJ = ds
	goto aD
h5:
	W = 0
	goto k
v:
	*(*int32)(unsafe.Add(a, uint32(g)+1024)) = aI
	if uint32(aI) < uint32(e) {
		ai = aI
		goto g2
	}
	goto bF
bG:
	aI = lA + 1
	goto v
aG:
	*(*int32)(unsafe.Add(a, uint32(g)+1032)) = bI + (ub - j)
	lz = bI + du
	*(*int32)(unsafe.Add(a, uint32(g)+1028)) = lz
	aJ = bI
	aK = lz
	aL = bI + fH
	goto o
F:
	lw = *(*int32)(unsafe.Add(a, uint32(g)+1028))
	uA = 37
	*(*uint8)(unsafe.Add(a, uint32(lw))) = uint8(uA)
	dz = lw + 1
	*(*int32)(unsafe.Add(a, uint32(g)+1028)) = dz
	if uint32(dz) < uint32(ag) {
		goto h6
	}
	uB = *(*int32)(unsafe.Add(a, uint32(g)+1032))
	dA = dz - j
	fL = dA << 1
	if j == g {
		goto h7
	}
	lx = Fn3535(m, j, fL)
	a = m.M
	uD = m.ExcPending
	if uD != 0 {
		goto a
	}
	if lx != 0 {
		bH = lx
		goto aH
	}
	uE = Fn3537(m, j)
	a = m.M
	uF = m.ExcPending
	if uF != 0 {
		goto a
	}
	W = 0
	goto k
hT:
	if e-ai < 3 {
		goto bH
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1)))
	ug = int32(*(*uint8)(unsafe.Add(a, uint32(li)+uint32(_consts[5]))))
	if ug == 255 {
		goto bH
	}
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+2)))
	uh = int32(*(*uint8)(unsafe.Add(a, uint32(lj)+uint32(_consts[5]))))
	if uh != 255 {
		goto h8
	}
bH:
	lk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if lk == 0 {
		goto h9
	}
	ln = lk
ia:
	fI = Fn2951(m, ln)
	a = m.M
	ul = m.ExcPending
	if ul != 0 {
		goto a
	}
	if fI == 0 {
		ae = j
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(fI)+4)) = 81604378624
	*(*int32)(unsafe.Add(a, uint32(fI))) = ai
	goto F
hU:
	lf = *(*int32)(unsafe.Add(a, uint32(g)+1028))
	t6 = *(*int32)(unsafe.Add(a, uint32(g)+1032))
	if lf == t6 {
		goto ib
	}
	fG = lf
ic:
	ua = 46
	*(*uint8)(unsafe.Add(a, uint32(fG))) = uint8(ua)
	dt = fG + 1
	*(*int32)(unsafe.Add(a, uint32(g)+1028)) = dt
	if !(uint32(ag) <= uint32(dt)) {
		aJ = j
		aK = dt
		aL = ag
		goto o
	}
	ub = *(*int32)(unsafe.Add(a, uint32(g)+1032))
	du = dt - j
	fH = du << 1
	if j == g {
		goto id
	}
	lh = Fn3535(m, j, fH)
	a = m.M
	ud = m.ExcPending
	if ud != 0 {
		goto a
	}
	if lh != 0 {
		bI = lh
		goto aG
	}
	ue = Fn3537(m, j)
	a = m.M
	uf = m.ExcPending
	if uf != 0 {
		goto a
	}
	W = 0
	goto k
ie:
	if uint32(e) <= uint32(aR) {
		aI = aR
		goto v
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if lg == 35 {
		aI = aR
		goto v
	}
	if lg == 63 {
		aI = aR
		goto v
	}
	lA = aR
	goto bG
ib:
	aR = Fn3575(m, d, c, ai, e, j, g+1028, g+1032, g+1036, kM)
	a = m.M
	t7 = m.ExcPending
	if t7 != 0 {
		goto a
	}
	if aR == 0 {
		ae = j
		goto l
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(g)+1024))
	if aR != t8 {
		goto ie
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(g)+1028))
	fG = t9
	goto ic
id:
	dv = Fn3534(m, fH)
	a = m.M
	uc = m.ExcPending
	if uc != 0 {
		goto a
	}
	if dv == 0 {
		goto ig
	}
	if du == 0 {
		bI = dv
		goto aG
	}
	base.MemoryCopy(m, dv, j, du)
	bI = dv
	goto aG
ig:
	W = 0
	goto k
h8:
	if li != 50 {
		goto F
	}
	if lj|32 != 101 {
		goto F
	}
	um = *(*int32)(unsafe.Add(a, uint32(g)+1032))
	un = *(*int32)(unsafe.Add(a, uint32(g)+1028))
	if um != un {
		goto F
	}
	aS = Fn3575(m, d, c, ai, e, j, g+1028, g+1032, g+1036, kM)
	a = m.M
	uo = m.ExcPending
	if uo != 0 {
		goto a
	}
	if aS == 0 {
		ae = j
		goto l
	}
	up = *(*int32)(unsafe.Add(a, uint32(g)+1024))
	if aS == up {
		goto F
	}
	if uint32(e) <= uint32(aS) {
		aI = aS
		goto v
	}
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if lo == 35 {
		aI = aS
		goto v
	}
	if lo != 63 {
		lA = aS
		goto bG
	}
	aI = aS
	goto v
h9:
	ll = Fn3536(m, 1, 16)
	a = m.M
	ui = m.ExcPending
	if ui != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ll
	uj = Fn2990(m, ll)
	a = m.M
	uk = m.ExcPending
	if uk != 0 {
		goto a
	}
	if uj != 0 {
		ae = j
		goto l
	}
	lm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if lm == 0 {
		ae = j
		goto l
	}
	ln = lm
	goto ia
hV:
	lp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if lp == 0 {
		goto ih
	}
	ls = lp
ii:
	fJ = Fn2951(m, ls)
	a = m.M
	uu = m.ExcPending
	if uu != 0 {
		goto a
	}
	if fJ == 0 {
		ae = j
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(fJ)+4)) = 81604378624
	*(*int32)(unsafe.Add(a, uint32(fJ))) = ai
	goto hW
ih:
	lq = Fn3536(m, 1, 16)
	a = m.M
	ur = m.ExcPending
	if ur != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = lq
	us = Fn2990(m, lq)
	a = m.M
	ut = m.ExcPending
	if ut != 0 {
		goto a
	}
	if us != 0 {
		ae = j
		goto l
	}
	lr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if lr == 0 {
		ae = j
		goto l
	}
	ls = lr
	goto ii
hX:
	aJ = j
	aK = dw
	aL = ag
	goto o
aF:
	*(*int32)(unsafe.Add(a, uint32(g)+1032)) = bG + (uv - j)
	lv = bG + dx
	*(*int32)(unsafe.Add(a, uint32(g)+1028)) = lv
	aJ = bG
	aK = lv
	aL = bG + fK
	goto o
hY:
	dy = Fn3534(m, fK)
	a = m.M
	uw = m.ExcPending
	if uw != 0 {
		goto a
	}
	if dy == 0 {
		goto ij
	}
	if dx == 0 {
		bG = dy
		goto aF
	}
	base.MemoryCopy(m, dy, j, dx)
	bG = dy
	goto aF
ij:
	W = 0
	goto k
h6:
	aJ = j
	aK = dz
	aL = ag
	goto o
aH:
	*(*int32)(unsafe.Add(a, uint32(g)+1032)) = bH + (uB - j)
	ly = bH + dA
	*(*int32)(unsafe.Add(a, uint32(g)+1028)) = ly
	aJ = bH
	aK = ly
	aL = bH + fL
	goto o
h7:
	dB = Fn3534(m, fL)
	a = m.M
	uC = m.ExcPending
	if uC != 0 {
		goto a
	}
	if dB == 0 {
		goto ik
	}
	if dA == 0 {
		bH = dB
		goto aH
	}
	base.MemoryCopy(m, dB, j, dA)
	bH = dB
	goto aH
ik:
	W = 0
	goto k
hp:
	lF = Fn3536(m, 1, 16)
	a = m.M
	uN = m.ExcPending
	if uN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = lF
	uO = Fn2990(m, lF)
	a = m.M
	uP = m.ExcPending
	if uP != 0 {
		goto a
	}
	if uO != 0 {
		cu = cm
		goto E
	}
	lG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if lG == 0 {
		cu = cm
		goto E
	}
	lH = lG
	goto hq
bD:
	uT = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if 25 < uint32((uT&223-65)&255) {
		goto A
	}
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(co)+1)))
	if base.B2i32(lM != 124)&base.B2i32(lM != 58) != 0 {
		goto A
	}
	uU = 58
	*(*uint8)(unsafe.Add(a, uint32(co)+1)) = uint8(uU)
	goto A
ho:
	uS = int32(*(*uint8)(unsafe.Add(a, uint32(cp-1))))
	if uS != 47 {
		goto A
	}
	goto bD
bB:
	uX = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	if 25 < uint32((uX&223-65)&255) {
		goto z
	}
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+1)))
	if base.B2i32(lR != 124)&base.B2i32(lR != 58) != 0 {
		goto z
	}
	uY = 58
	*(*uint8)(unsafe.Add(a, uint32(cq)+1)) = uint8(uY)
	goto z
hn:
	uW = int32(*(*uint8)(unsafe.Add(a, uint32(cr-1))))
	if uW != 47 {
		goto z
	}
	goto bB
hl:
	*(*int32)(unsafe.Add(a, uint32(g)+1028)) = dC
	dD = fN
	dE = fO
	fS = dC
	fT = fP
	goto aA
by:
	u9 = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	if 25 < uint32((u9&223-65)&255) {
		goto y
	}
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+1)))
	if base.B2i32(l7 != 124)&base.B2i32(l7 != 58) != 0 {
		goto y
	}
	va = 58
	*(*uint8)(unsafe.Add(a, uint32(dF)+1)) = uint8(va)
	goto y
hf:
	u8 = int32(*(*uint8)(unsafe.Add(a, uint32(ct-1))))
	if u8 != 47 {
		goto y
	}
	goto by
hg:
	vc = *(*int32)(unsafe.Add(a, uint32(c)+84))
	vd = Fn2995(m, l8, vc, l9)
	a = m.M
	ve = m.ExcPending
	if ve != 0 {
		goto a
	}
	if vd == 0 {
		cu = aT
		goto E
	}
	goto hh
hi:
	vi = Fn3537(m, aT)
	a = m.M
	vj = m.ExcPending
	if vj != 0 {
		goto a
	}
	goto hj
ed:
	if mb != 63 {
		h = 18
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a9 + 1
	h = 20
	goto b
dW:
	vn = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	bN = vn
	goto dX
dY:
	fU = 18
	if bN == 47 {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba + 1
		h = fU
		goto b
	}
	if bN != 92 {
		h = fU
		goto b
	}
	me = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if me == 0 {
		goto il
	}
	mi = me
im:
	fV = Fn2951(m, mi)
	a = m.M
	vr = m.ExcPending
	if vr != 0 {
		goto a
	}
	if fV != 0 {
		goto in
	}
io:
	fW = 2
ip:
	if n == 0 {
		o = d
		p = fW
		q = b
		r = f
		goto d
	}
	k = fW
	l = b
	goto c
in:
	*(*int32)(unsafe.Add(a, uint32(fV))) = ba
	*(*int64)(unsafe.Add(a, uint32(fV)+4)) = 94489280512
	vs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = vs + 1
	h = fU
	goto b
il:
	mf = Fn3536(m, 1, 16)
	a = m.M
	vp = m.ExcPending
	if vp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = mf
	mg = Fn2990(m, mf)
	a = m.M
	vq = m.ExcPending
	if vq != 0 {
		goto a
	}
	if mg != 0 {
		fW = mg
		goto ip
	}
	mh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if mh == 0 {
		goto io
	}
	mi = mh
	goto im
bb:
	if md == 0 {
		goto iq
	}
	if D == 0 {
		X = d
		P = b
		Y = f
		goto j
	}
	vt = *(*int32)(unsafe.Add(a, uint32(Z)))
	if vt != 0 {
		X = d
		P = b
		Y = f
		goto j
	}
	mk = c + 52
	ml = *(*int32)(unsafe.Add(a, uint32(c)+84))
	vu = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if vu == 0 {
		goto ir
	}
	vx = Fn2999(m, mk, ml, 2)
	a = m.M
	vy = m.ExcPending
	if vy != 0 {
		goto a
	}
	dG = vx
is:
	vz = base.B2i32(dG == 0)
	if dG == 0 {
		fX = 2
		goto it
	}
	vA = *(*int32)(unsafe.Add(a, uint32(c)+52))
	vB = *(*int32)(unsafe.Add(a, uint32(c)+56))
	vC = 47
	*(*uint8)(unsafe.Add(a, uint32(vA+vB))) = uint8(vC)
	vD = *(*int32)(unsafe.Add(a, uint32(c)+56))
	mm = vD + 1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = mm
	vE = *(*int32)(unsafe.Add(a, uint32(c)+52))
	mn = 0
	*(*uint8)(unsafe.Add(a, uint32(vE+mm))) = uint8(mn)
	fX = mn
it:
	if dG == 0 {
		goto iu
	}
	vF = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = vF + 1
	if n != 0 {
		goto iv
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	k = 0
	l = b
	goto c
dZ:
	if bN != 63 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba + 1
	h = 20
	goto b
iq:
	mj = 18
	if bN != 47 {
		h = mj
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba + 1
	h = mj
	goto b
ir:
	vv = Fn2995(m, mk, ml, 1)
	a = m.M
	vw = m.ExcPending
	if vw != 0 {
		goto a
	}
	dG = vv
	goto is
iu:
	if n == 0 {
		o = d
		p = fX
		q = b
		r = f
		goto d
	}
	k = fX
	l = b
	goto c
iv:
	k = 0
	l = b
	goto c
dP:
	cw = aD
	f0 = mo
	goto a8
a9:
	if uint32(e) < uint32(aj+4) {
		dH = aj
		dI = aE
		goto aI
	}
	vH = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+1)))
	if vH|32 != 110 {
		dH = aj
		dI = aE
		goto aI
	}
	vI = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+2)))
	if vI != 45 {
		dH = aj
		dI = aE
		goto aI
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+3)))
	vJ = base.B2i32(fZ == 45)
	if fZ == 45 {
		goto iw
	}
	ms = aE
ix:
	if fZ == 45 {
		goto iy
	}
	mt = aj
iz:
	dH = mt
	dI = ms
aI:
	mu = dH + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = mu
	cv = mu
	dJ = dI
	goto ba
dS:
	mp = aj + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = mp
	cv = mp
	dJ = aE | 2
	goto ba
dT:
	mr = aE | 4
	goto dU
iw:
	ms = aE | 4
	goto ix
iy:
	mt = aj + 3
	goto iz
Q:
	if aD == cw {
		goto iA
	}
	vP = *(*int32)(unsafe.Add(a, uint32(c)+84))
	f2 = Fn3569(m, d, aD, cw, Z, vP, f0)
	a = m.M
	vQ = m.ExcPending
	if vQ != 0 {
		goto a
	}
	if f2 != 0 {
		goto iB
	}
	vR = *(*int32)(unsafe.Add(a, uint32(Z)))
	mx = 1
	if uint32(mx) < uint32(vR-mx) {
		bh = aC
		goto q
	}
	vS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if vS != 9 {
		bh = aC
		goto q
	}
	my = *(*int32)(unsafe.Add(a, uint32(b9)))
	z8 = *(*int64)(unsafe.Add(a, uint32(my)))
	z9 = int64(*(*uint8)(unsafe.Add(a, uint32(my+8))))
	if z8^8317981851476258668|(z9^116) != 0 {
		bh = aC
		goto q
	}
	vT = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Fn2997(m, b9, vT)
	a = m.M
	vU = m.ExcPending
	if vU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 5
	bh = aC
	goto q
dV:
	if n == 0 {
		o = d
		p = f1
		q = b
		r = f
		goto d
	}
	k = f1
	l = b
	goto c
iA:
	vM = *(*int32)(unsafe.Add(a, uint32(Z)))
	mw = 1
	if uint32(vM-mw) <= uint32(mw) {
		goto iC
	}
iD:
	*(*int32)(unsafe.Add(a, uint32(Z))) = 5
	bh = aC
	goto q
iC:
	vN = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Fn2997(m, b9, vN)
	a = m.M
	vO = m.ExcPending
	if vO != 0 {
		goto a
	}
	goto iD
iB:
	if n == 0 {
		o = d
		p = f2
		q = b
		r = f
		goto d
	}
	k = f2
	l = b
	goto c
a7:
	aw = 18
	if i == 0 {
		h = aw
		goto b
	}
	vZ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if vZ != 7 {
		h = aw
		goto b
	}
	v0 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	f5 = Fn3570(m, b8, Z, v0)
	a = m.M
	v1 = m.ExcPending
	if v1 != 0 {
		goto a
	}
	if f5 != 0 {
		goto iE
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f6 = 0
	mG = e - dL
	if uint32(mG) < 2 {
		bO = f6
		goto G
	}
	v2 = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	if 25 < uint32((v2&223-65)&255) {
		bO = f6
		goto G
	}
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(dL)+1)))
	if base.B2i32(mH != 124)&base.B2i32(mH != 58) != 0 {
		bO = f6
		goto G
	}
	if mG == 2 {
		bO = 1
		goto G
	}
	v3 = int32(*(*uint8)(unsafe.Add(a, uint32(dL)+2)))
	mI = v3 - 35
	if 57 < uint32(mI&255) {
		bO = 0
		goto G
	}
	bO = base.I32_wrap_i64(int64(base.Ui64(int64(144115188344295425)) >> (uint(base.I64_extend_i32_u(mI)) % 64)))
G:
	if bO&1 != 0 {
		h = aw
		goto b
	}
	v4 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+64)))
	if v4 != 0 {
		h = aw
		goto b
	}
	v5 = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if v5 == 0 {
		h = aw
		goto b
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(i)+56))
	if mJ == 0 {
		h = aw
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(i)+52))
	v6 = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	mK = 0
	bb = mK
	dN = mK
	f7 = base.B2i32(v6 == 47)
iF:
	v7 = int32(*(*uint8)(unsafe.Add(a, uint32(dM+bb))))
	if v7 == 47 {
		goto iG
	}
	mL = dN
	mM = f7
iH:
	mN = bb + 1
	if mN != mJ {
		bb = mN
		dN = mL
		f7 = mM
		goto iF
	}
	h = aw
	goto b
dN:
	if mz != 92 {
		goto a7
	}
	mA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if mA == 0 {
		goto iI
	}
	mE = mA
iJ:
	f3 = Fn2951(m, mE)
	a = m.M
	vX = m.ExcPending
	if vX != 0 {
		goto a
	}
	if f3 != 0 {
		goto iK
	}
iL:
	f4 = 2
iM:
	if n == 0 {
		o = d
		p = f4
		q = b
		r = f
		goto d
	}
	k = f4
	l = b
	goto c
iK:
	*(*int32)(unsafe.Add(a, uint32(f3))) = dK
	*(*int64)(unsafe.Add(a, uint32(f3)+4)) = 94489280512
	vY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	mF = vY
	goto dO
iI:
	mB = Fn3536(m, 1, 16)
	a = m.M
	vV = m.ExcPending
	if vV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = mB
	mC = Fn2990(m, mB)
	a = m.M
	vW = m.ExcPending
	if vW != 0 {
		goto a
	}
	if mC != 0 {
		f4 = mC
		goto iM
	}
	mD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if mD == 0 {
		goto iL
	}
	mE = mD
	goto iJ
iE:
	if n == 0 {
		o = d
		p = f5
		q = b
		r = f
		goto d
	}
	k = f5
	l = b
	goto c
iN:
	if uint32(bb-dN) < 2 {
		h = aw
		goto b
	}
	mO = dM + dN
	v8 = int32(*(*uint8)(unsafe.Add(a, uint32(mO))))
	if 25 < uint32((v8&223-65)&255) {
		h = aw
		goto b
	}
	v9 = int32(*(*uint8)(unsafe.Add(a, uint32(mO)+1)))
	if v9 != 58 {
		h = aw
		goto b
	}
	mP = c + 52
	wa = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if wa != 0 {
		goto bI
	}
	wb = *(*int32)(unsafe.Add(a, uint32(c)+84))
	wc = Fn2995(m, mP, wb, bb)
	a = m.M
	wd = m.ExcPending
	if wd != 0 {
		goto a
	}
	if wc != 0 {
		goto bI
	}
	dO = 2
iO:
	if dO != 0 {
		goto iP
	}
	wh = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = wh + 1
	h = aw
	goto b
iG:
	if f7 == 0 {
		goto iN
	}
	mL = bb + 1
	mM = 0
	goto iH
bI:
	we = *(*int32)(unsafe.Add(a, uint32(c)+84))
	wf = Fn3000(m, mP, we, dM, bb)
	a = m.M
	wg = m.ExcPending
	if wg != 0 {
		goto a
	}
	if wf != 0 {
		goto iQ
	}
	mQ = 2
iR:
	dO = mQ
	goto iO
iQ:
	mQ = 0
	goto iR
iP:
	if n == 0 {
		o = d
		p = dO
		q = b
		r = f
		goto d
	}
	k = dO
	l = b
	goto c
dG:
	wi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 4 <= uint32(wi) {
		goto iS
	}
	Fn2997(m, c, mR)
	a = m.M
	wl = m.ExcPending
	if wl != 0 {
		goto a
	}
	goto dH
iS:
	wj = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	*(*uint8)(unsafe.Add(a, uint32(f8)+4)) = uint8(wj)
	wk = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(f8))) = wk
	goto dI
dJ:
	wq = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Fn2997(m, b9, wq)
	a = m.M
	wr = m.ExcPending
	if wr != 0 {
		goto a
	}
	goto dK
a6:
	bc = 21950784
	cx = 18
	if i == 0 {
		h = cx
		ab = bc
		goto b
	}
	ww = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ww != 7 {
		h = cx
		ab = bc
		goto b
	}
	wx = *(*int32)(unsafe.Add(a, uint32(c)+84))
	gd = Fn3570(m, b8, Z, wx)
	a = m.M
	wy = m.ExcPending
	if wy != 0 {
		goto a
	}
	if gd != 0 {
		goto iT
	}
	ge = Fn3572(m, i, c)
	a = m.M
	wz = m.ExcPending
	if wz != 0 {
		goto a
	}
	if ge != 0 {
		goto iU
	}
	wA = *(*int32)(unsafe.Add(a, uint32(c)+84))
	gf = Fn3573(m, aM, v, wA)
	a = m.M
	wB = m.ExcPending
	if wB != 0 {
		goto a
	}
	if gf != 0 {
		goto iV
	}
	gg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if gc != 35 {
		goto iW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gg + 1
	wE = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Fn2997(m, bw, wE)
	a = m.M
	wF = m.ExcPending
	if wF != 0 {
		goto a
	}
	h = 21
	ab = bc
	goto b
dL:
	if f9 != 92 {
		gc = f9
		goto a6
	}
	mT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if mT == 0 {
		goto iX
	}
	mX = mT
iY:
	ga = Fn2951(m, mX)
	a = m.M
	wu = m.ExcPending
	if wu != 0 {
		goto a
	}
	if ga != 0 {
		goto iZ
	}
i0:
	gb = 2
i1:
	if n == 0 {
		o = d
		p = gb
		q = b
		r = f
		goto d
	}
	k = gb
	l = b
	goto c
iZ:
	*(*int32)(unsafe.Add(a, uint32(ga))) = dP
	*(*int64)(unsafe.Add(a, uint32(ga)+4)) = 94489280512
	wv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	mY = wv
	goto dM
iX:
	mU = Fn3536(m, 1, 16)
	a = m.M
	ws = m.ExcPending
	if ws != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = mU
	mV = Fn2990(m, mU)
	a = m.M
	wt = m.ExcPending
	if wt != 0 {
		goto a
	}
	if mV != 0 {
		gb = mV
		goto i1
	}
	mW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if mW == 0 {
		goto i0
	}
	mX = mW
	goto iY
iT:
	if n == 0 {
		o = d
		p = gd
		q = b
		r = f
		goto d
	}
	k = gd
	l = b
	goto c
iU:
	if n == 0 {
		o = d
		p = ge
		q = b
		r = f
		goto d
	}
	k = ge
	l = b
	goto c
iV:
	if n == 0 {
		o = d
		p = gf
		q = b
		r = f
		goto d
	}
	k = gf
	l = b
	goto c
i2:
	if uint32(e) <= uint32(gg) {
		X = d
		P = b
		Y = f
		goto j
	}
	wG = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Fn2997(m, v, wG)
	a = m.M
	wH = m.ExcPending
	if wH != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gh = 0
	mZ = e - cy
	if uint32(mZ) < 2 {
		bP = gh
		goto H
	}
	wI = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if 25 < uint32((wI&223-65)&255) {
		bP = gh
		goto H
	}
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+1)))
	if base.B2i32(m0 != 124)&base.B2i32(m0 != 58) != 0 {
		bP = gh
		goto H
	}
	if mZ == 2 {
		bP = 1
		goto H
	}
	wJ = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+2)))
	m1 = wJ - 35
	if 57 < uint32(m1&255) {
		bP = 0
		goto H
	}
	bP = base.I32_wrap_i64(int64(base.Ui64(int64(144115188344295425)) >> (uint(base.I64_extend_i32_u(m1)) % 64)))
H:
	if bP&1 == 0 {
		goto i3
	}
	gl = Fn3568(m, d, cy, 27)
	a = m.M
	wQ = m.ExcPending
	if wQ != 0 {
		goto a
	}
	if gl != 0 {
		goto i4
	}
	wR = *(*int32)(unsafe.Add(a, uint32(C)))
	if wR == 0 {
		h = cx
		ab = bc
		goto b
	}
	wS = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Fn2997(m, C, wS)
	a = m.M
	wT = m.ExcPending
	if wT != 0 {
		goto a
	}
	pc = cx
	pd = bc
	goto a1
iW:
	if gc != 63 {
		goto i2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gg + 1
	wC = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Fn2997(m, v, wC)
	a = m.M
	wD = m.ExcPending
	if wD != 0 {
		goto a
	}
	h = 20
	ab = bc
	goto b
i3:
	gi = *(*int32)(unsafe.Add(a, uint32(c)+60))
	wK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if wK != 7 {
		goto bJ
	}
	if gi != 1 {
		goto bJ
	}
	wL = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if uint32(wL) < 3 {
		goto i5
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	wM = int32(*(*uint8)(unsafe.Add(a, uint32(m2)+1)))
	if 25 < uint32((wM&223-65)&255) {
		goto i6
	}
	wN = int32(*(*uint8)(unsafe.Add(a, uint32(m2)+2)))
	if wN != 58 {
		dQ = 1
		goto Y
	}
aJ:
	h = cx
	ab = bc
	goto b
Y:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if cz == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dQ - 1
	gj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if gj == 0 {
		goto i7
	}
	bd = gj + cz - 1
i8:
	wO = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if wO != 47 {
		goto i9
	}
	wP = 0
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(wP)
	gk = bd
bK:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = gk - cz
	goto aJ
bJ:
	if gi == 0 {
		goto aJ
	}
	dQ = gi
	goto Y
i5:
	dQ = 1
	goto Y
i6:
	dQ = 1
	goto Y
i7:
	gk = gj + cz
	goto bK
i9:
	if uint32(cz) < uint32(bd) {
		bd = bd - 1
		goto i8
	}
	gk = bd
	goto bK
i4:
	if n == 0 {
		o = d
		p = gl
		q = b
		r = f
		goto d
	}
	k = gl
	l = b
	goto c
dC:
	cA = 0
	aU = be
	goto a5
ja:
	*(*int64)(unsafe.Add(a, uint32(gp)+4)) = 107374182400
	*(*int32)(unsafe.Add(a, uint32(gp))) = aU
	goto p
dE:
	gr = Fn3568(m, d, aU, 26)
	a = m.M
	w1 = m.ExcPending
	if w1 != 0 {
		goto a
	}
	if gr == 0 {
		goto p
	}
	if n == 0 {
		o = d
		p = gr
		q = b
		r = f
		goto d
	}
	k = gr
	l = b
	goto c
bL:
	ng = 1
	nh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if nh != ng {
		goto jb
	}
	nk = cB
	nl = ng
jc:
	*(*uint8)(unsafe.Add(a, uint32(c)+50)) = uint8(nl)
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(nk)
	bh = aC
	goto q
jd:
	m9 = m8
	gm = be
je:
	wV = int32(*(*uint8)(unsafe.Add(a, uint32(gm))))
	wW = int32(*(*uint8)(unsafe.Add(a, uint32(wV)+uint32(_consts[13]))))
	gn = wW + m9*10
	if uint32(gn) < 65536 {
		goto jf
	}
	nb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if nb == 0 {
		goto jg
	}
	nf = nb
jh:
	gp = Fn2951(m, nf)
	a = m.M
	wZ = m.ExcPending
	if wZ != 0 {
		goto a
	}
	if gp != 0 {
		goto ja
	}
ji:
	gq = 2
jj:
	if n == 0 {
		o = d
		p = gq
		q = b
		r = f
		goto d
	}
	k = gq
	l = b
	goto c
dF:
	m8 = 0
	if uint32(aU) <= uint32(be) {
		cB = m8
		goto bL
	}
	goto jd
jf:
	na = gm + 1
	if uint32(na) < uint32(aU) {
		m9 = gn
		gm = na
		goto je
	}
	cB = gn
	goto bL
jg:
	nc = Fn3536(m, 1, 16)
	a = m.M
	wX = m.ExcPending
	if wX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = nc
	nd = Fn2990(m, nc)
	a = m.M
	wY = m.ExcPending
	if wY != 0 {
		goto a
	}
	if nd != 0 {
		gq = nd
		goto jj
	}
	ne = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ne == 0 {
		goto ji
	}
	nf = ne
	goto jh
jb:
	ni = int32(*(*uint16)(unsafe.Add(a, uint32(nh<<4)+uint32(_consts[14]))))
	w0 = base.B2i32(ni != cB&65535)
	if ni != cB&65535 {
		goto jk
	}
	nj = 0
jl:
	nk = nj
	nl = w0
	goto jc
jk:
	nj = cB
	goto jl
dx:
	if dS == 7 {
		h = 16
		goto b
	}
	goto dy
am:
	gy = Fn3568(m, d, as, 24)
	a = m.M
	xf = m.ExcPending
	if xf != 0 {
		goto a
	}
	if gy == 0 {
		goto p
	}
	if n == 0 {
		o = d
		p = gy
		q = b
		r = f
		goto d
	}
	k = gy
	l = b
	goto c
dz:
	af = nm
	E = as
	cC = aC
jm:
	nn = 1
	no = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	switch no - 35 {
	case 0, 12, 28:
		gu = af
		gv = E
		gw = cC
		goto jn
	default:
	case 2:
		goto jo
	case 23:
		goto jp
	case 53, 85:
		goto jq
	case 56:
		cD = af
		dT = E
		cE = nn
		goto aK
	case 57:
		goto jr
	case 58:
		goto js
	}
	if base.I32_extend8_s(no) < 0 {
		goto jt
	}
	nr = af
ju:
	bf = nr
	bg = E
B:
	cD = bf
	dT = bg
	cE = cC
aK:
	dU = dT + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dU
	if uint32(dU) < uint32(e) {
		af = cD
		E = dU
		cC = cE
		goto jm
	}
	gu = cD
	gv = dU
	gw = cE
jn:
	if gv != as {
		nw = gu
		nx = gv
		ny = gw
		goto a4
	}
	gx = gu
	ns = gw
	goto dA
jq:
	if uint32(e) < uint32(E+4) {
		bf = af
		bg = E
		goto B
	}
	w5 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if w5|32 != 110 {
		bf = af
		bg = E
		goto B
	}
	w6 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	if w6 != 45 {
		bf = af
		bg = E
		goto B
	}
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(E)+3)))
	w7 = base.B2i32(gt == 45)
	if gt == 45 {
		goto jv
	}
	np = af
jw:
	if gt == 45 {
		goto jx
	}
	nq = E
jy:
	bf = np
	bg = nq
	goto B
jo:
	bf = af | 2
	bg = E
	goto B
js:
	cD = af
	dT = E
	cE = 0
	goto aK
jp:
	if cC&1 != 0 {
		cD = af
		dT = E
		cE = nn
		goto aK
	}
	if E == as {
		goto am
	}
	if D == 12 {
		goto aU
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	gs = Fn3569(m, d, as, E, Z, w2, af)
	a = m.M
	w3 = m.ExcPending
	if w3 != 0 {
		goto a
	}
	if gs != 0 {
		goto jz
	}
	w4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w4 + 1
	h9 = d
	ia = c
	ib = i
	ic = an
	id = D
	ie = 13
	ig = b
	ih = e
	ii = n
	ij = v
	ik = C
	il = Z
	im = aa
	in = ao
	io = ap
	ip = f
	iq = aM
	ir = ab
	is = bw
	it = b8
	iu = b9
	iv = cY
	iw = cZ
	ix = iy
	goto b9
jr:
	if dS == 1 {
		bf = af
		bg = E
		goto B
	}
	if E == as {
		goto am
	}
	nw = af
	nx = E
	ny = cC
	goto a4
jz:
	if n == 0 {
		o = d
		p = gs
		q = b
		r = f
		goto d
	}
	k = gs
	l = b
	goto c
jv:
	np = af | 4
	goto jw
jx:
	nq = E + 3
	goto jy
jt:
	nr = af | 4
	goto ju
dB:
	w8 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if w8 != 0 {
		X = d
		P = b
		Y = f
		goto j
	}
	w9 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if w9 != 0 {
		X = d
		P = b
		Y = f
		goto j
	}
	xa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+50)))
	if xa == 1 {
		X = d
		P = b
		Y = f
		goto j
	}
	xb = *(*int32)(unsafe.Add(a, uint32(c)+84))
	nt = Fn3569(m, d, as, as, Z, xb, gx)
	a = m.M
	xc = m.ExcPending
	if xc != 0 {
		goto a
	}
	if nt == 0 {
		X = d
		P = b
		Y = f
		goto j
	}
	dV = nt
	goto al
du:
	switch nB - 35 {
	case 0, 12, 28:
		bl = aF
		bT = aG
		d1 = bQ
		goto ak
	default:
		bj = aF
		bR = aG
		bS = ax
		bk = bQ
	case 23:
		goto jA
	case 29:
		goto jB
	}
I:
	dZ = bR + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dZ
	if uint32(dZ) < uint32(e) {
		aF = bj
		aG = dZ
		ax = bS
		bQ = bk
		goto a3
	}
	bl = bj
	bT = dZ
	d1 = bk
	goto ak
jA:
	if ax != 0 {
		goto jC
	}
	nH = aG + 1
jD:
	bj = aF
	bR = aG
	bS = nH
	bk = bQ
	goto I
jB:
	nC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if nC == 0 {
		goto jE
	}
	nG = nC
jF:
	gz = Fn2951(m, nG)
	a = m.M
	xk = m.ExcPending
	if xk != 0 {
		goto a
	}
	if gz != 0 {
		goto jG
	}
jH:
	gA = 2
jI:
	if n == 0 {
		o = d
		p = gA
		q = b
		r = f
		goto d
	}
	k = gA
	l = b
	goto c
jG:
	*(*int32)(unsafe.Add(a, uint32(gz))) = aG
	*(*int64)(unsafe.Add(a, uint32(gz)+4)) = 98784247808
	dX = 1
	dY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dY == aF {
		bj = aF
		bR = dY
		bS = ax
		bk = dX
		goto I
	}
	if ax != 0 {
		goto jJ
	}
	gB = dY
jK:
	if uint32(aF) < uint32(gB) {
		goto jL
	}
	bi = dY
jM:
	if ax != 0 {
		goto jN
	}
	bj = bi
	bR = bi
	bS = 0
	bk = dX
	goto I
jE:
	nD = Fn3536(m, 1, 16)
	a = m.M
	xi = m.ExcPending
	if xi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = nD
	nE = Fn2990(m, nD)
	a = m.M
	xj = m.ExcPending
	if xj != 0 {
		goto a
	}
	if nE != 0 {
		gA = nE
		goto jI
	}
	nF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if nF == 0 {
		goto jH
	}
	nG = nF
	goto jF
jN:
	if uint32(bi) <= uint32(ax) {
		goto jO
	}
	xo = *(*int32)(unsafe.Add(a, uint32(c)+84))
	gD = Fn3566(m, ax, bi, ao, xo, 21950256, 32, 0)
	a = m.M
	xp = m.ExcPending
	if xp != 0 {
		goto a
	}
	if gD != 0 {
		goto jP
	}
	gE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bj = gE
	bR = gE
	bS = gE
	bk = dX
	goto I
jQ:
	if n == 0 {
		o = d
		p = gC
		q = b
		r = f
		goto d
	}
	k = gC
	l = b
	goto c
jJ:
	gB = ax - 1
	goto jK
jL:
	xl = *(*int32)(unsafe.Add(a, uint32(c)+84))
	gC = Fn3566(m, aF, gB, ap, xl, 21950256, 32, 0)
	a = m.M
	xm = m.ExcPending
	if xm != 0 {
		goto a
	}
	if gC != 0 {
		goto jQ
	}
	xn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bi = xn
	goto jM
jO:
	bj = bi
	bR = bi
	bS = ax
	bk = dX
	goto I
jP:
	if n == 0 {
		o = d
		p = gD
		q = b
		r = f
		goto d
	}
	k = gD
	l = b
	goto c
jC:
	nH = ax
	goto jD
dv:
	gG = bl
	goto a2
dw:
	gF = Fn3568(m, d, bT, 24)
	a = m.M
	xr = m.ExcPending
	if xr != 0 {
		goto a
	}
	if gF == 0 {
		goto p
	}
	if n == 0 {
		o = d
		p = gF
		q = b
		r = f
		goto d
	}
	k = gF
	l = b
	goto c
dr:
	*(*int32)(unsafe.Add(a, uint32(gI))) = gH
	*(*int64)(unsafe.Add(a, uint32(gI)+4)) = 85899345920
	xv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = xv + 1
	h = 9
	goto b
dp:
	nL = Fn3536(m, 1, 16)
	a = m.M
	xs = m.ExcPending
	if xs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = nL
	nM = Fn2990(m, nL)
	a = m.M
	xt = m.ExcPending
	if xt != 0 {
		goto a
	}
	if nM != 0 {
		gJ = nM
		goto dt
	}
	nN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if nN == 0 {
		goto ds
	}
	nO = nN
	goto dq
aj:
	nP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if nP == 0 {
		goto jR
	}
	nT = nP
jS:
	gK = Fn2951(m, nT)
	a = m.M
	xA = m.ExcPending
	if xA != 0 {
		goto a
	}
	if gK != 0 {
		goto jT
	}
jU:
	gL = 2
jV:
	if n == 0 {
		o = d
		p = gL
		q = b
		r = f
		goto d
	}
	k = gL
	l = b
	goto c
jT:
	*(*int64)(unsafe.Add(a, uint32(gK)+4)) = 85899345920
	*(*int32)(unsafe.Add(a, uint32(gK))) = cF
	h = 9
	goto b
jR:
	nQ = Fn3536(m, 1, 16)
	a = m.M
	xy = m.ExcPending
	if xy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = nQ
	nR = Fn2990(m, nQ)
	a = m.M
	xz = m.ExcPending
	if xz != 0 {
		goto a
	}
	if nR != 0 {
		gL = nR
		goto jV
	}
	nS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if nS == 0 {
		goto jU
	}
	nT = nS
	goto jS
ai:
	gP = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if gP == 0 {
		goto jW
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	n1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if n1 != 0 {
		goto jX
	}
	n4 = gP
jY:
	xJ = *(*int32)(unsafe.Add(a, uint32(i)+36))
	xK = Fn2996(m, ap, n0, n4, xJ)
	a = m.M
	xL = m.ExcPending
	if xL != 0 {
		goto a
	}
	xM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if xM == 0 {
		A = d
		y = b
		B = f
		goto e
	}
aL:
	gQ = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if gQ == 0 {
		goto jZ
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	n6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if n6 != 0 {
		goto j0
	}
	n9 = gQ
j1:
	xQ = *(*int32)(unsafe.Add(a, uint32(i)+44))
	xR = Fn2996(m, ao, n5, n9, xQ)
	a = m.M
	xS = m.ExcPending
	if xS != 0 {
		goto a
	}
	xT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if xT == 0 {
		A = d
		y = b
		B = f
		goto e
	}
aM:
	xU = *(*int32)(unsafe.Add(a, uint32(c)+84))
	gR = Fn3570(m, b8, Z, xU)
	a = m.M
	xV = m.ExcPending
	if xV != 0 {
		goto a
	}
	if gR != 0 {
		goto j2
	}
	oa = 18
	xW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+50)))
	if xW != 1 {
		h = oa
		goto b
	}
	xX = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+50)) = uint8(xX)
	xY = int32(*(*uint16)(unsafe.Add(a, uint32(i)+48)))
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(xY)
	h = oa
	goto b
do:
	if gM != 47 {
		goto j3
	}
	nZ = cG
j4:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = nZ + 1
	h = 9
	goto b
j3:
	if gM != 92 {
		goto ai
	}
	nU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if nU == 0 {
		goto j5
	}
	nY = nU
j6:
	gN = Fn2951(m, nY)
	a = m.M
	xE = m.ExcPending
	if xE != 0 {
		goto a
	}
	if gN != 0 {
		goto j7
	}
j8:
	gO = 2
j9:
	if n == 0 {
		o = d
		p = gO
		q = b
		r = f
		goto d
	}
	k = gO
	l = b
	goto c
j7:
	*(*int32)(unsafe.Add(a, uint32(gN))) = cG
	*(*int64)(unsafe.Add(a, uint32(gN)+4)) = 94489280512
	xF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	nZ = xF
	goto j4
j5:
	nV = Fn3536(m, 1, 16)
	a = m.M
	xC = m.ExcPending
	if xC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = nV
	nW = Fn2990(m, nV)
	a = m.M
	xD = m.ExcPending
	if xD != 0 {
		goto a
	}
	if nW != 0 {
		gO = nW
		goto j9
	}
	nX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if nX == 0 {
		goto j8
	}
	nY = nX
	goto j6
jW:
	Aa = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(ap))) = Aa
	goto aL
jX:
	n2 = *(*int32)(unsafe.Add(a, uint32(i)+36))
	xG = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(n2) <= uint32(xG) {
		goto ka
	}
	Fn2997(m, ap, n0)
	a = m.M
	xH = m.ExcPending
	if xH != 0 {
		goto a
	}
	xI = *(*int32)(unsafe.Add(a, uint32(i)+32))
	n4 = xI
	goto jY
ka:
	n3 = n2 + 1
	if n3 == 0 {
		goto aL
	}
	base.MemoryCopy(m, n1, gP, n3)
	goto aL
jZ:
	Ab = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(ao))) = Ab
	goto aM
j0:
	n7 = *(*int32)(unsafe.Add(a, uint32(i)+44))
	xN = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(n7) <= uint32(xN) {
		goto kb
	}
	Fn2997(m, ao, n5)
	a = m.M
	xO = m.ExcPending
	if xO != 0 {
		goto a
	}
	xP = *(*int32)(unsafe.Add(a, uint32(i)+40))
	n9 = xP
	goto j1
kb:
	n8 = n7 + 1
	if n8 == 0 {
		goto aM
	}
	base.MemoryCopy(m, n6, gQ, n8)
	goto aM
j2:
	if n == 0 {
		o = d
		p = gR
		q = b
		r = f
		goto d
	}
	k = gR
	l = b
	goto c
dk:
	Ac = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c))) = Ac
	goto ag
dl:
	od = *(*int32)(unsafe.Add(a, uint32(i)+4))
	x0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(od) <= uint32(x0) {
		goto kc
	}
	Fn2997(m, c, ob)
	a = m.M
	x1 = m.ExcPending
	if x1 != 0 {
		goto a
	}
	x2 = *(*int32)(unsafe.Add(a, uint32(i)))
	of = x2
	goto dm
kc:
	oe = od + 1
	if oe == 0 {
		goto ag
	}
	base.MemoryCopy(m, oc, gS, oe)
	goto ag
ah:
	gU = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if gU == 0 {
		goto kd
	}
	oi = *(*int32)(unsafe.Add(a, uint32(c)+84))
	oj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if oj != 0 {
		goto ke
	}
	om = gU
kf:
	yc = *(*int32)(unsafe.Add(a, uint32(i)+36))
	yd = Fn2996(m, ap, oi, om, yc)
	a = m.M
	ye = m.ExcPending
	if ye != 0 {
		goto a
	}
	yf = *(*int32)(unsafe.Add(a, uint32(ap)))
	if yf == 0 {
		A = d
		y = b
		B = f
		goto e
	}
aN:
	gV = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if gV == 0 {
		goto kg
	}
	on = *(*int32)(unsafe.Add(a, uint32(c)+84))
	oo = *(*int32)(unsafe.Add(a, uint32(ao)))
	if oo != 0 {
		goto kh
	}
	or = gV
ki:
	yj = *(*int32)(unsafe.Add(a, uint32(i)+44))
	yk = Fn2996(m, ao, on, or, yj)
	a = m.M
	yl = m.ExcPending
	if yl != 0 {
		goto a
	}
	ym = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ym == 0 {
		A = d
		y = b
		B = f
		goto e
	}
aO:
	yn = *(*int32)(unsafe.Add(a, uint32(c)+84))
	gW = Fn3570(m, b8, Z, yn)
	a = m.M
	yo = m.ExcPending
	if yo != 0 {
		goto a
	}
	if gW != 0 {
		goto kj
	}
	yp = int32(*(*uint8)(unsafe.Add(a, uint32(i)+50)))
	if yp == 1 {
		goto kk
	}
kl:
	ys = *(*int32)(unsafe.Add(a, uint32(C)))
	if ys != 0 {
		goto km
	}
kn:
	yw = int32(*(*uint8)(unsafe.Add(a, uint32(i)+64)))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(yw)
	yx = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if yx != 0 {
		goto ko
	}
kp:
	gY = *(*int32)(unsafe.Add(a, uint32(aM)))
	if gY == 0 {
		goto kq
	}
	ot = *(*int32)(unsafe.Add(a, uint32(c)+84))
	ou = *(*int32)(unsafe.Add(a, uint32(v)))
	if ou != 0 {
		goto kr
	}
	ox = gY
ks:
	yI = *(*int32)(unsafe.Add(a, uint32(i)+72))
	yJ = Fn2996(m, v, ot, ox, yI)
	a = m.M
	yK = m.ExcPending
	if yK != 0 {
		goto a
	}
	yL = *(*int32)(unsafe.Add(a, uint32(v)))
	if yL == 0 {
		A = d
		y = b
		B = f
		goto e
	}
aP:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e == d3 {
		X = d
		P = b
		Y = f
		goto j
	}
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	if oy != 35 {
		goto kt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d3 + 1
	yO = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Fn2997(m, bw, yO)
	a = m.M
	yP = m.ExcPending
	if yP != 0 {
		goto a
	}
	h = 21
	goto b
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d2 + 1
	h = 7
	goto b
kd:
	Ad = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(ap))) = Ad
	goto aN
ke:
	ok = *(*int32)(unsafe.Add(a, uint32(i)+36))
	x9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(ok) <= uint32(x9) {
		goto ku
	}
	Fn2997(m, ap, oi)
	a = m.M
	ya = m.ExcPending
	if ya != 0 {
		goto a
	}
	yb = *(*int32)(unsafe.Add(a, uint32(i)+32))
	om = yb
	goto kf
ku:
	ol = ok + 1
	if ol == 0 {
		goto aN
	}
	base.MemoryCopy(m, oj, gU, ol)
	goto aN
kg:
	Ae = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(ao))) = Ae
	goto aO
kh:
	op = *(*int32)(unsafe.Add(a, uint32(i)+44))
	yg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(op) <= uint32(yg) {
		goto kv
	}
	Fn2997(m, ao, on)
	a = m.M
	yh = m.ExcPending
	if yh != 0 {
		goto a
	}
	yi = *(*int32)(unsafe.Add(a, uint32(i)+40))
	or = yi
	goto ki
kv:
	oq = op + 1
	if oq == 0 {
		goto aO
	}
	base.MemoryCopy(m, oo, gV, oq)
	goto aO
kj:
	if n == 0 {
		o = d
		p = gW
		q = b
		r = f
		goto d
	}
	k = gW
	l = b
	goto c
kk:
	yq = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+50)) = uint8(yq)
	yr = int32(*(*uint16)(unsafe.Add(a, uint32(i)+48)))
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(yr)
	goto kl
km:
	yt = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Fn2997(m, C, yt)
	a = m.M
	yu = m.ExcPending
	if yu != 0 {
		goto a
	}
	yv = 0
	*(*uint8)(unsafe.Add(a, uint32(aa)+8)) = uint8(yv)
	*(*int64)(unsafe.Add(a, uint32(aa))) = 0
	goto kn
ko:
	yy = *(*int32)(unsafe.Add(a, uint32(i)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = yy
	yz = *(*int32)(unsafe.Add(a, uint32(c)+84))
	yA = *(*int32)(unsafe.Add(a, uint32(i)+56))
	gX = Fn2986(m, yz, yA+1)
	a = m.M
	yB = m.ExcPending
	if yB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gX
	if gX == 0 {
		A = d
		y = b
		B = f
		goto e
	}
	yC = *(*int32)(unsafe.Add(a, uint32(i)+56))
	os = yC + 1
	if os != 0 {
		goto kw
	}
kx:
	yE = *(*int32)(unsafe.Add(a, uint32(i)+56))
	*(*int32)(unsafe.Add(a, uint32(aa))) = yE
	goto kp
kw:
	yD = *(*int32)(unsafe.Add(a, uint32(i)+52))
	base.MemoryCopy(m, gX, yD, os)
	goto kx
kq:
	Af = *(*int64)(unsafe.Add(a, uint32(aM)))
	*(*int64)(unsafe.Add(a, uint32(v))) = Af
	goto aP
kr:
	ov = *(*int32)(unsafe.Add(a, uint32(i)+72))
	yF = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if uint32(ov) <= uint32(yF) {
		goto ky
	}
	Fn2997(m, v, ot)
	a = m.M
	yG = m.ExcPending
	if yG != 0 {
		goto a
	}
	yH = *(*int32)(unsafe.Add(a, uint32(aM)))
	ox = yH
	goto ks
ky:
	ow = ov + 1
	if ow == 0 {
		goto aP
	}
	base.MemoryCopy(m, ou, gY, ow)
	goto aP
kz:
	yQ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Fn2997(m, v, yQ)
	a = m.M
	yR = m.ExcPending
	if yR != 0 {
		goto a
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	yS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if yS != 7 {
		goto bM
	}
	if gZ != 1 {
		goto bM
	}
	g0 = 1
	yT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(yT) < 3 {
		d4 = g0
		goto aQ
	}
	oz = *(*int32)(unsafe.Add(a, uint32(C)))
	yU = int32(*(*uint8)(unsafe.Add(a, uint32(oz)+1)))
	if 25 < uint32((yU&223-65)&255) {
		d4 = g0
		goto aQ
	}
	yV = int32(*(*uint8)(unsafe.Add(a, uint32(oz)+2)))
	if yV == 58 {
		h = 18
		goto b
	}
	d4 = g0
aQ:
	oA = 18
	cH = *(*int32)(unsafe.Add(a, uint32(C)))
	if cH == 0 {
		h = oA
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d4 - 1
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if g1 == 0 {
		goto kA
	}
	bm = cH + g1 - 1
kB:
	yW = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if yW != 47 {
		goto kC
	}
	yX = 0
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(yX)
	g2 = bm
bN:
	*(*int32)(unsafe.Add(a, uint32(aa))) = g2 - cH
	h = oA
	goto b
kt:
	if oy != 63 {
		goto kz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d3 + 1
	yM = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Fn2997(m, v, yM)
	a = m.M
	yN = m.ExcPending
	if yN != 0 {
		goto a
	}
	h = 20
	goto b
bM:
	if gZ == 0 {
		h = 18
		goto b
	}
	d4 = gZ
	goto aQ
kA:
	g2 = cH + g1
	goto bN
kC:
	if uint32(cH) < uint32(bm) {
		bm = bm - 1
		goto kB
	}
	g2 = bm
	goto bN
af:
	oC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if oC == 0 {
		goto kD
	}
	oG = oC
kE:
	g4 = Fn2951(m, oG)
	a = m.M
	y3 = m.ExcPending
	if y3 != 0 {
		goto a
	}
	if g4 != 0 {
		goto kF
	}
kG:
	g5 = 2
kH:
	if n == 0 {
		o = d
		p = g5
		q = b
		r = f
		goto d
	}
	k = g5
	l = b
	goto c
kF:
	*(*int64)(unsafe.Add(a, uint32(g4)+4)) = 85899345920
	*(*int32)(unsafe.Add(a, uint32(g4))) = cI
	h = 6
	goto b
kD:
	oD = Fn3536(m, 1, 16)
	a = m.M
	y1 = m.ExcPending
	if y1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = oD
	oE = Fn2990(m, oD)
	a = m.M
	y2 = m.ExcPending
	if y2 != 0 {
		goto a
	}
	if oE != 0 {
		g5 = oE
		goto kH
	}
	oF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if oF == 0 {
		goto kG
	}
	oG = oF
	goto kE
aR:
	hc = Fn3568(m, d, hb, 21)
	a = m.M
	zD = m.ExcPending
	if zD != 0 {
		goto a
	}
	if hc == 0 {
		goto p
	}
	if n == 0 {
		o = d
		p = hc
		q = b
		r = f
		goto d
	}
	k = hc
	l = b
	goto c
dg:
	y4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hb = y4
	goto aR
Z:
	oN = *(*int32)(unsafe.Add(a, uint32(c)+84))
	zg = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if zg != 0 {
		goto kI
	}
	g7 = oN
kJ:
	zk = int32(*(*uint8)(unsafe.Add(a, uint32(i)+64)))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(zk)
	zl = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if zl != 0 {
		goto kK
	}
	g9 = g7
kL:
	ha = *(*int32)(unsafe.Add(a, uint32(aM)))
	if ha == 0 {
		goto kM
	}
	oP = *(*int32)(unsafe.Add(a, uint32(v)))
	if oP != 0 {
		goto kN
	}
	oS = ha
kO:
	zw = *(*int32)(unsafe.Add(a, uint32(i)+72))
	zx = Fn2996(m, v, g9, oS, zw)
	a = m.M
	zy = m.ExcPending
	if zy != 0 {
		goto a
	}
	zz = *(*int32)(unsafe.Add(a, uint32(v)))
	if zz == 0 {
		A = d
		y = b
		B = f
		goto e
	}
aS:
	oT = 21
	zA = *(*int32)(unsafe.Add(a, uint32(bw)))
	if zA == 0 {
		h = oT
		goto b
	}
	zB = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Fn2997(m, bw, zB)
	a = m.M
	zC = m.ExcPending
	if zC != 0 {
		goto a
	}
	h = oT
	goto b
dh:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(e) <= uint32(cJ) {
		hb = cJ
		goto aR
	}
	y6 = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	if y6 != 35 {
		hb = cJ
		goto aR
	}
	y7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y7
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cJ + 1
	g6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if g6 == 0 {
		goto kP
	}
	oH = *(*int32)(unsafe.Add(a, uint32(c)+84))
	oI = *(*int32)(unsafe.Add(a, uint32(c)))
	if oI != 0 {
		goto kQ
	}
	oL = g6
kR:
	zb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	zc = Fn2996(m, c, oH, oL, zb)
	a = m.M
	zd = m.ExcPending
	if zd != 0 {
		goto a
	}
	ze = *(*int32)(unsafe.Add(a, uint32(c)))
	if ze == 0 {
		A = d
		y = b
		B = f
		goto e
	}
	goto Z
kP:
	Ag = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c))) = Ag
	goto Z
kQ:
	oJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	y8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(oJ) <= uint32(y8) {
		goto kS
	}
	Fn2997(m, c, oH)
	a = m.M
	y9 = m.ExcPending
	if y9 != 0 {
		goto a
	}
	za = *(*int32)(unsafe.Add(a, uint32(i)))
	oL = za
	goto kR
kS:
	oK = oJ + 1
	if oK == 0 {
		goto Z
	}
	base.MemoryCopy(m, oI, g6, oK)
	goto Z
di:
	oM = 14
	goto dj
kI:
	Fn2997(m, C, oN)
	a = m.M
	zh = m.ExcPending
	if zh != 0 {
		goto a
	}
	zi = 0
	*(*uint8)(unsafe.Add(a, uint32(aa)+8)) = uint8(zi)
	*(*int64)(unsafe.Add(a, uint32(aa))) = 0
	zj = *(*int32)(unsafe.Add(a, uint32(c)+84))
	g7 = zj
	goto kJ
kK:
	zm = *(*int32)(unsafe.Add(a, uint32(i)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = zm
	zn = *(*int32)(unsafe.Add(a, uint32(i)+56))
	g8 = Fn2986(m, g7, zn+1)
	a = m.M
	zo = m.ExcPending
	if zo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = g8
	if g8 == 0 {
		A = d
		y = b
		B = f
		goto e
	}
	zp = *(*int32)(unsafe.Add(a, uint32(i)+56))
	oO = zp + 1
	if oO != 0 {
		goto kT
	}
kU:
	zr = *(*int32)(unsafe.Add(a, uint32(i)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = zr
	zs = *(*int32)(unsafe.Add(a, uint32(c)+84))
	g9 = zs
	goto kL
kT:
	zq = *(*int32)(unsafe.Add(a, uint32(i)+52))
	base.MemoryCopy(m, g8, zq, oO)
	goto kU
kM:
	Ah = *(*int64)(unsafe.Add(a, uint32(aM)))
	*(*int64)(unsafe.Add(a, uint32(v))) = Ah
	goto aS
kN:
	oQ = *(*int32)(unsafe.Add(a, uint32(i)+72))
	zt = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if uint32(oQ) <= uint32(zt) {
		goto kV
	}
	Fn2997(m, v, g9)
	a = m.M
	zu = m.ExcPending
	if zu != 0 {
		goto a
	}
	zv = *(*int32)(unsafe.Add(a, uint32(aM)))
	oS = zv
	goto kO
kV:
	oR = oQ + 1
	if oR == 0 {
		goto aS
	}
	base.MemoryCopy(m, oP, ha, oR)
	goto aS
df:
	zG = Fn2995(m, c, oW, hd)
	a = m.M
	zH = m.ExcPending
	if zH != 0 {
		goto a
	}
	if zG == 0 {
		A = d
		y = b
		B = f
		goto e
	}
	goto ac
db:
	if uint32(e) <= uint32(bU) {
		goto bO
	}
	z0 = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if z0 != 47 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = he + 2
	h = 5
	ab = ac
	goto b
dc:
	if e-bU < 2 {
		goto bP
	}
	zR = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if zR != 47 {
		goto bP
	}
	zS = int32(*(*uint8)(unsafe.Add(a, uint32(he)+2)))
	if zS == 47 {
		h = 14
		ab = ac
		goto b
	}
bP:
	o0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o0 == 0 {
		goto kW
	}
	o4 = o0
kX:
	hg = Fn2951(m, o4)
	a = m.M
	zV = m.ExcPending
	if zV != 0 {
		goto a
	}
	if hg != 0 {
		goto c9
	}
kY:
	hh = 2
kZ:
	if n == 0 {
		o = d
		p = hh
		q = b
		r = f
		goto d
	}
	k = hh
	l = b
	goto c
kW:
	o1 = Fn3536(m, 1, 16)
	a = m.M
	zT = m.ExcPending
	if zT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o1
	o2 = Fn2990(m, o1)
	a = m.M
	zU = m.ExcPending
	if zU != 0 {
		goto a
	}
	if o2 != 0 {
		hh = o2
		goto kZ
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o3 == 0 {
		goto kY
	}
	o4 = o3
	goto kX
dd:
	o5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	zW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if o5 != zW {
		d6 = 0
		goto aT
	}
	o6 = 1
	if o5 != o6 {
		d6 = o6
		goto aT
	}
	hi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if hi != zX {
		d6 = 0
		goto aT
	}
	zY = *(*int32)(unsafe.Add(a, uint32(c)))
	zZ = *(*int32)(unsafe.Add(a, uint32(i)))
	hj = 0
	if hi == hj {
		hn = hj
		goto bQ
	}
	hk = zY
	hl = zZ
	o7 = hi
k0:
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(hk))))
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(hl))))
	if o8 == o9 {
		goto k1
	}
	hn = o8 - o9
bQ:
	d6 = base.B2i32(hn == 0)
aT:
	if d6 != 0 {
		h = 4
		ab = ac
		goto b
	}
	goto de
k1:
	hm = 1
	pa = o7 - hm
	if pa != 0 {
		hk = hk + hm
		hl = hl + hm
		o7 = pa
		goto k0
	}
	hn = hj
	goto bQ
bO:
	pb = 19
	z1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if z1 == 0 {
		h = pb
		ab = ac
		goto b
	}
	z2 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Fn2997(m, C, z2)
	a = m.M
	z3 = m.ExcPending
	if z3 != 0 {
		goto a
	}
	pc = pb
	pd = ac
	goto a1
}
func Fn4206(m *base.Module, l0 int32) {
	a := m.M
	var ag, ah, ai, d, aj, ak, al, am, an, t, ao, u, ap, aq, v, ar int32
	var j, as, at, au, w, av, aw, ax, ay, az, aA, x, k, y, aB, l int32
	var z, A, B, aC, C, D, aD, E, aE, e, n, aF, F, G, b, H int32
	var aG, I, J, g, o, K, h, L, aH, i, N, aI, aJ, O, P, f int32
	var Q, aK, p, c, aL, aM, aN, aO, aP, R, aQ, S, aR, aS, T, aT int32
	var q, aU, aV, aW, U, aX, aY, V, W, aZ, a0, X, r, Y, a1, s int32
	var Z, aa, ab, a2, ac, ad, a3, ae, a4, af, a5, a6, a7, a8 int32
	ag = m.G0
	m.G0 = ag - 32
	ah = m.G0
	if ah < 0 {
		goto l
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch ai - 6 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	case 5:
		goto o
	}
a:
	a8 = m.G0
	m.G0 = a8 + 32
	return
l:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aZ = *(*int32)(unsafe.Add(a, _consts[15]))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+264)))
	if a0 == 0 {
		goto p
	}
q:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = Fn4228(m, a3, 8)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	if ae == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[15]))
	a5 = *(*int32)(unsafe.Add(a, uint32(af)+288))
	*(*int32)(unsafe.Add(a, uint32(af)+288)) = a5 + (ae+7)&-8
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn4210(m, a6+8)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	goto a
n:
	az = *(*int32)(unsafe.Add(a, _consts[15]))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az)+264)))
	if aA == 0 {
		goto r
	}
s:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = Fn4228(m, aD, 44)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	if E == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, _consts[15]))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+288))
	F = aF + (E+7)&-8
	*(*int32)(unsafe.Add(a, uint32(n)+288)) = F
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if G&8 != 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if b == 0 {
		goto g
	}
	if G&4 != 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(b) < 9 {
		goto h
	}
	J = 0 - I
	if uint32(int32(uint32(J)>>2)) <= uint32(b) {
		goto h
	}
	g = J
u:
	if uint32(b) < uint32(int32(uint32(g)>>2)) {
		g = int32(uint32(g) >> 1)
		goto u
	}
	o = b*24 + g<<2 + 4
i:
	*(*int32)(unsafe.Add(a, uint32(n)+288)) = F + o&-8
g:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(K)+20))
	L = *(*int32)(unsafe.Add(a, uint32(K)+16))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aH&4 != 0 {
		goto v
	}
	if h == 0 {
		goto a
	}
	f = L
	Q = h * 24
w:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if aK != 0 {
		goto x
	}
y:
	V = 24
	W = Q - V
	if W != 0 {
		f = f + V
		Q = W
		goto w
	}
	goto a
m:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, _consts[15]))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+264)))
	if ak == 1 {
		goto z
	}
	u = *(*int32)(unsafe.Add(a, _consts[16]))
	ap = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if uint32(ap) <= uint32(d) {
		goto A
	}
B:
	v = Fn4243(m, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v != j {
		goto C
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+12))
	at = Fn4228(m, j, as+17)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[15]))
	av = *(*int32)(unsafe.Add(a, uint32(w)+288))
	*(*int32)(unsafe.Add(a, uint32(w)+288)) = at + av
e:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+4)))
	if ax&64 == 0 {
		goto a
	}
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(ay)
	goto a
z:
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = Fn4228(m, d, al+17)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		t = *(*int32)(unsafe.Add(a, _consts[15]))
		ao = *(*int32)(unsafe.Add(a, uint32(t)+288))
		*(*int32)(unsafe.Add(a, uint32(t)+288)) = am + ao
		goto e
	}
b:
	return
A:
	aq = *(*int32)(unsafe.Add(a, uint32(u)+132))
	if uint32(d) < uint32(aq) {
		goto e
	}
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	goto e
r:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, _consts[17]))
	if k == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if y <= 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	l = aB
	z = y
D:
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if uint32(x) < uint32(B) {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if uint32(B+aC) <= uint32(x) {
		goto j
	}
	D = 1
E:
	if D != 0 {
		goto a
	}
	goto s
f:
	D = 0
	goto E
j:
	C = z - 1
	if C != 0 {
		l = l + 4
		z = C
		goto D
	}
	goto f
t:
	H = 4
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	o = b<<(uint(H)%32) | H - aG<<2
	goto i
h:
	o = b*24 | 4 - I<<2
	goto i
v:
	if h == 0 {
		goto a
	}
	i = L
	N = h << 4
F:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if aI != 0 {
		goto G
	}
H:
	O = 16
	P = N - O
	if P != 0 {
		i = i + O
		N = P
		goto F
	}
	goto a
G:
	Fn4206(m, i)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	goto H
x:
	p = f + 20
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	if c == 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, _consts[15]))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+264)))
	if aM == 1 {
		goto I
	}
	S = *(*int32)(unsafe.Add(a, _consts[16]))
	aR = *(*int32)(unsafe.Add(a, uint32(S)+128))
	if uint32(aR) <= uint32(c) {
		goto J
	}
K:
	T = Fn4243(m, c)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if T != q {
		goto L
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aV = Fn4228(m, q, aU+17)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[15]))
	aX = *(*int32)(unsafe.Add(a, uint32(U)+288))
	*(*int32)(unsafe.Add(a, uint32(U)+288)) = aV + aX
c:
	Fn4206(m, f)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	goto y
I:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aO = Fn4228(m, c, aN+17)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[15]))
	aQ = *(*int32)(unsafe.Add(a, uint32(R)+288))
	*(*int32)(unsafe.Add(a, uint32(R)+288)) = aO + aQ
	goto c
J:
	aS = *(*int32)(unsafe.Add(a, uint32(S)+132))
	if uint32(c) < uint32(aS) {
		goto c
	}
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(p))) = T
	goto c
p:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, _consts[17]))
	if r == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if Y <= 0 {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	s = a1
	Z = Y
M:
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if uint32(X) < uint32(ab) {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if uint32(ab+a2) <= uint32(X) {
		goto k
	}
	ad = 1
N:
	if ad != 0 {
		goto a
	}
	goto q
d:
	ad = 0
	goto N
k:
	ac = Z - 1
	if ac != 0 {
		s = s + 4
		Z = ac
		goto M
	}
	goto d
	goto d
}
func Fn4207(m *base.Module, l0 int32) {
	a := m.M
	var z, af, A, ag, ah, o, B, ai, p, C, D, E, aj, F, G, ak int32
	var q, al, H, c, I, J, am, K, L, h, r, i, N, j, an, k int32
	var ao, b, ap, f, aq, ar, as, at, s, au, O, av, aw, P, ax, t int32
	var ay, az, aA, aB, u, aC, l, g, aD, aE, aF, aG, Q, aH, R, aI int32
	var aJ, S, aK, v, aL, aM, aN, T, aO, d, aP, aQ, aR, aS, aT, U int32
	var aU, V, aV, aW, W, aX, w, aY, aZ, a0, X, a1, a2, n, Y, x int32
	var e, a3, a4, a5, a6, a7, Z, a8, aa, a9, ba, ab, bb, y, bc, bd int32
	var be, ac, bf, bg, ad, bh, ae int32
	z = Fn11333(m, 25545976, base.I32_rotl(l0, int32(29)))
	a = m.M
	if z == 0 {
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	A = af
n:
	if A != 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, _consts[15]))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+264)))
	if ah == 0 {
		goto o
	}
p:
	Fn4236(m, l0, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[15]))
	al = *(*int32)(unsafe.Add(a, uint32(q)+288))
	H = al + 48
	*(*int32)(unsafe.Add(a, uint32(q)+288)) = H
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if I&8 != 0 {
		i = c
		goto h
	}
	if c == 0 {
		goto q
	}
	if I&4 != 0 {
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(c) < 9 {
		goto i
	}
	L = 0 - K
	if uint32(int32(uint32(L)>>2)) <= uint32(c) {
		goto i
	}
	h = L
s:
	if uint32(c) < uint32(int32(uint32(h)>>2)) {
		h = int32(uint32(h) >> 1)
		goto s
	}
	r = c*24 + h<<2 + 4
j:
	*(*int32)(unsafe.Add(a, uint32(q)+288)) = r&-8 + H
	i = c
h:
	if i == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = N
t:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if an == 0 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, _consts[15]))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+288))
	b = *(*int32)(unsafe.Add(a, uint32(j)))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+288)) = ao + ap*24 + 32
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+264)))
	if aq == 1 {
		goto u
	}
	O = *(*int32)(unsafe.Add(a, _consts[16]))
	av = *(*int32)(unsafe.Add(a, uint32(O)+128))
	if uint32(av) <= uint32(f) {
		goto v
	}
w:
	P = Fn4243(m, f)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if P != t {
		goto x
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aA = Fn4228(m, t, az+17)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[15]))
	aC = *(*int32)(unsafe.Add(a, uint32(u)+288))
	*(*int32)(unsafe.Add(a, uint32(u)+288)) = aA + aC
	l = u
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l)+264)))
	if aD == 1 {
		goto y
	}
	R = *(*int32)(unsafe.Add(a, _consts[16]))
	aI = *(*int32)(unsafe.Add(a, uint32(R)+128))
	if uint32(aI) <= uint32(g) {
		goto z
	}
A:
	S = Fn4243(m, g)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if S != v {
		goto B
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aM = Fn4228(m, v, aL+17)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[15]))
	aO = *(*int32)(unsafe.Add(a, uint32(T)+288))
	*(*int32)(unsafe.Add(a, uint32(T)+288)) = aM + aO
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, _consts[15]))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+264)))
	if aQ == 1 {
		goto C
	}
	V = *(*int32)(unsafe.Add(a, _consts[16]))
	aV = *(*int32)(unsafe.Add(a, uint32(V)+128))
	if uint32(aV) <= uint32(d) {
		goto D
	}
E:
	W = Fn4243(m, d)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if W != w {
		goto F
	}
	aY = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aZ = Fn4228(m, w, aY+17)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[15]))
	a1 = *(*int32)(unsafe.Add(a, uint32(X)+288))
	*(*int32)(unsafe.Add(a, uint32(X)+288)) = aZ + a1
b:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a2 == 0 {
		goto k
	}
	n = b + 40
	Y = 0
G:
	x = n - 8
	e = *(*int32)(unsafe.Add(a, uint32(x)))
	if e == 0 {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[15]))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+264)))
	if a4 == 1 {
		goto H
	}
	aa = *(*int32)(unsafe.Add(a, _consts[16]))
	a9 = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if uint32(a9) <= uint32(e) {
		goto I
	}
J:
	ab = Fn4243(m, e)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if ab != y {
		goto K
	}
	bc = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bd = Fn4228(m, y, bc+17)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[15]))
	bf = *(*int32)(unsafe.Add(a, uint32(ac)+288))
	*(*int32)(unsafe.Add(a, uint32(ac)+288)) = bd + bf
c:
	Fn4206(m, n)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ad = Y + 1
	bh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(ad) < uint32(bh) {
		n = n + 24
		Y = ad
		goto G
	}
k:
	ae = j + 16
	if ae != N+i<<4 {
		j = ae
		goto t
	}
d:
	return
m:
	A = 0
	goto n
o:
	o = *(*int32)(unsafe.Add(a, _consts[17]))
	if o == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if B <= 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	p = ai
	C = B
L:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if uint32(l0) < uint32(E) {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if uint32(E+aj) <= uint32(l0) {
		goto l
	}
	G = 1
M:
	if G != 0 {
		goto d
	}
	goto p
g:
	G = 0
	goto M
l:
	F = C - 1
	if F != 0 {
		p = p + 4
		C = F
		goto L
	}
	goto g
a:
	return
q:
	i = 0
	goto h
r:
	J = 4
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = c<<(uint(J)%32) | J - am<<2
	goto j
i:
	r = c*24 | 4 - K<<2
	goto j
u:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = Fn4228(m, f, ar+17)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[15]))
	au = *(*int32)(unsafe.Add(a, uint32(s)+288))
	*(*int32)(unsafe.Add(a, uint32(s)+288)) = as + au
	l = s
	goto e
v:
	aw = *(*int32)(unsafe.Add(a, uint32(O)+132))
	if uint32(f) < uint32(aw) {
		l = k
		goto e
	}
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	ay = *(*int32)(unsafe.Add(a, _consts[15]))
	l = ay
	goto e
y:
	aE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aF = Fn4228(m, g, aE+17)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[15]))
	aH = *(*int32)(unsafe.Add(a, uint32(Q)+288))
	*(*int32)(unsafe.Add(a, uint32(Q)+288)) = aF + aH
	goto f
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(R)+132))
	if uint32(g) < uint32(aJ) {
		goto f
	}
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	goto f
C:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aS = Fn4228(m, d, aR+17)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[15]))
	aU = *(*int32)(unsafe.Add(a, uint32(U)+288))
	*(*int32)(unsafe.Add(a, uint32(U)+288)) = aS + aU
	goto b
D:
	aW = *(*int32)(unsafe.Add(a, uint32(V)+132))
	if uint32(d) < uint32(aW) {
		goto b
	}
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	goto b
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a6 = Fn4228(m, e, a5+17)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[15]))
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)+288))
	*(*int32)(unsafe.Add(a, uint32(Z)+288)) = a6 + a8
	goto c
I:
	ba = *(*int32)(unsafe.Add(a, uint32(aa)+132))
	if uint32(e) < uint32(ba) {
		goto c
	}
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(x))) = ab
	goto c
}
func Fn4209(m *base.Module, l0 int32) {
	a := m.M
	var bd, be, e, c, bf, bg, bh, bi, bj, R, bk, S, bl, bm, T, bn int32
	var t, bo, bp, bq, U, br, bs, V, bt, W, bu, bv, bw, X, bx, Y int32
	var Z, by, bz, u, v, aa, bA, w, ab, ac, ad, bB, ae, af, bC, ag int32
	var bD, ah, ai, bE, x, bF, aj, i, b, ak, al, bG, am, an, n, y int32
	var o, bH, j, ao, bI, z, k, bJ, bK, bL, bM, bN, ap, bO, aq, bP int32
	var bQ, ar, bR, A, bS, bT, bU, as, bV, bW, at, au, B, av, bX, aw int32
	var ax, C, bY, ay, az, bZ, aA, b0, aB, aC, b1, b2, aD, p, b3, b4 int32
	var b5, b6, aE, D, b7, b8, b9, aF, ca, aG, aH, cb, cc, E, F, d int32
	var aI, f, cd, ce, cf, cg, ch, aJ, ci, aK, cj, ck, aL, cl, G, cm int32
	var cn, co, aM, cp, cq, H, g, cr, cs, ct, cu, cv, aN, cw, aO, cx int32
	var cy, aP, cz, I, cA, cB, cC, aQ, cD, aR, cE, aS, cF, cG, cH, J int32
	var cI, cJ, cK, aT, cL, aU, cM, cN, aV, cO, cP, cQ, K, cR, aW, aX int32
	var q, aY, L, cS, l, cT, cU, cV, cW, N, cX, aZ, cY, cZ, a0, c0 int32
	var c1, a1, O, c2, c3, c4, c5, P, c6, r, a2, c7, a3, a4, c8, a5 int32
	var Q, a6, c9, s, a7, da, a8, db, a9, dc, dd, ba, de, df, h, dg int32
	var dh, di, bb, bc, dj, dk int32
	bd = m.G0
	m.G0 = bd - 32
	be = m.G0
	if be < 0 {
		goto u
	}
	e = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, _consts[15]))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+264)))
	if bg == 1 {
		goto v
	}
	S = *(*int32)(unsafe.Add(a, _consts[16]))
	bl = *(*int32)(unsafe.Add(a, uint32(S)+128))
	if uint32(bl) <= uint32(c) {
		goto w
	}
x:
	T = Fn4243(m, c)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if T != t {
		goto y
	}
	bo = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bp = Fn4228(m, t, bo+17)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[15]))
	br = *(*int32)(unsafe.Add(a, uint32(U)+288))
	*(*int32)(unsafe.Add(a, uint32(U)+288)) = bp + br
f:
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	if bs == c {
		goto e
	}
	V = Fn11333(m, 25545976, base.I32_rotl(e, int32(29)))
	a = m.M
	if V == 0 {
		goto z
	}
	bt = *(*int32)(unsafe.Add(a, uint32(V)))
	W = bt
A:
	if W != 0 {
		goto e
	}
	Fn4236(m, e, c)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
e:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bv == 0 {
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	X = Fn11333(m, 25545976, base.I32_rotl(bw, int32(29)))
	a = m.M
	if X == 0 {
		goto B
	}
	bx = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = bx
C:
	if Y != 0 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if Z == 0 {
		goto g
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if by&64 != 0 {
		goto g
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+18)))
	if bz&64 != 0 {
		goto D
	}
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if u == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[17]))
	if v == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if aa <= 0 {
		goto h
	}
	bA = *(*int32)(unsafe.Add(a, uint32(v)))
	w = bA
	ab = aa
E:
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if uint32(u) < uint32(ad) {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if uint32(ad+bB) <= uint32(u) {
		goto m
	}
	af = 1
F:
	if af != 0 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ag = Fn11333(m, 25545976, base.I32_rotl(bC, int32(29)))
	a = m.M
	if ag == 0 {
		goto G
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = bD
H:
	if ah != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Fn4236(m, ai, ai)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[15]))
	bF = *(*int32)(unsafe.Add(a, uint32(x)+288))
	aj = bF + 48
	*(*int32)(unsafe.Add(a, uint32(x)+288)) = aj
	i = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	b = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ak&8 != 0 {
		o = b
		goto n
	}
	if b == 0 {
		goto I
	}
	if ak&4 != 0 {
		goto J
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(b) < 9 {
		goto o
	}
	an = 0 - am
	if uint32(int32(uint32(an)>>2)) <= uint32(b) {
		goto o
	}
	n = an
K:
	if uint32(b) < uint32(int32(uint32(n)>>2)) {
		n = int32(uint32(n) >> 1)
		goto K
	}
	y = b*24 + n<<2 + 4
p:
	*(*int32)(unsafe.Add(a, uint32(x)+288)) = aj + y&-8
	o = b
n:
	if o == 0 {
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(i)+16))
	j = bH
	ao = o * 24
L:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(j+8))))
	if bI != 0 {
		goto M
	}
N:
	at = 24
	au = ao - at
	if au != 0 {
		j = j + at
		ao = au
		goto L
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if B == 0 {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, _consts[15]))
	bX = *(*int32)(unsafe.Add(a, uint32(av)+288))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	ax = aw << 4
	*(*int32)(unsafe.Add(a, uint32(av)+288)) = bX + ax
	if aw == 0 {
		goto q
	}
	C = B
O:
	Fn4206(m, C)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ay = C + 16
	if uint32(ay) < uint32(B+ax) {
		C = ay
		goto O
	}
q:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Fn4236(m, az, az)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[15]))
	b0 = *(*int32)(unsafe.Add(a, uint32(aA)+288))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aC = aB * 28
	*(*int32)(unsafe.Add(a, uint32(aA)+288)) = b0 + (aC+4)&-8
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if b1&16 == 0 {
		goto i
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b2 != 0 {
		goto i
	}
	if aB == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	p = aD
P:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(p+24))))
	if b3 == 210 {
		goto Q
	}
R:
	aE = p + 28
	if uint32(aE) < uint32(aD+aC) {
		p = aE
		goto P
	}
i:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if D != 0 {
		goto S
	}
T:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aG == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, _consts[15]))
	cb = *(*int32)(unsafe.Add(a, uint32(aH)+288))
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = cc + int32(uint32(E)>>14)&1 + int32(uint32(E&8192)>>13)
	*(*int32)(unsafe.Add(a, uint32(aH)+288)) = cb + (F*20+4)&-8
	if F == 0 {
		goto r
	}
	d = aG + E<<18>>31&-20
	aI = F
U:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, _consts[15]))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+264)))
	if ce == 1 {
		goto V
	}
	aK = *(*int32)(unsafe.Add(a, _consts[16]))
	cj = *(*int32)(unsafe.Add(a, uint32(aK)+128))
	if uint32(cj) <= uint32(f) {
		goto W
	}
X:
	aL = Fn4243(m, f)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if aL != G {
		goto Y
	}
	cm = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cn = Fn4228(m, G, cm+17)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, _consts[15]))
	cp = *(*int32)(unsafe.Add(a, uint32(aM)+288))
	*(*int32)(unsafe.Add(a, uint32(aM)+288)) = cn + cp
c:
	Fn4208(m, d+4)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	H = d + 16
	g = *(*int32)(unsafe.Add(a, uint32(H)))
	if g == 0 {
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, _consts[15]))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+264)))
	if cs == 1 {
		goto Z
	}
	aO = *(*int32)(unsafe.Add(a, _consts[16]))
	cx = *(*int32)(unsafe.Add(a, uint32(aO)+128))
	if uint32(cx) <= uint32(g) {
		goto aa
	}
ab:
	aP = Fn4243(m, g)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if aP != I {
		goto ac
	}
	cA = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cB = Fn4228(m, I, cA+17)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[15]))
	cD = *(*int32)(unsafe.Add(a, uint32(aQ)+288))
	*(*int32)(unsafe.Add(a, uint32(aQ)+288)) = cB + cD
d:
	aR = aI - 1
	if aR != 0 {
		d = d + 20
		aI = aR
		goto U
	}
r:
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if cE != 0 {
		goto ad
	}
ae:
	cH = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if cH != 1 {
		goto s
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if J == 0 {
		goto s
	}
	cI = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cJ = Fn4228(m, J, cI+17)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, _consts[15]))
	cL = *(*int32)(unsafe.Add(a, uint32(aT)+288))
	*(*int32)(unsafe.Add(a, uint32(aT)+288)) = cJ + cL
s:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if aU != 0 {
		goto af
	}
ag:
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if cN != 0 {
		goto ah
	}
ai:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if cQ == 0 {
		goto t
	}
	K = *(*int32)(unsafe.Add(a, _consts[15]))
	cR = *(*int32)(unsafe.Add(a, uint32(K)+288))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(K)+288)) = cR + (aW<<2+4)&-8
	if aW <= 0 {
		goto t
	}
	aX = 0
	q = aX
	aY = aX
	L = K
aj:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	l = *(*int32)(unsafe.Add(a, uint32(cS+q)))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(L)+264)))
	if cT == 1 {
		goto ak
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[16]))
	cY = *(*int32)(unsafe.Add(a, uint32(aZ)+128))
	if uint32(cY) <= uint32(l) {
		goto al
	}
am:
	a0 = Fn4243(m, l)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	a1 = c1 + q
	O = *(*int32)(unsafe.Add(a, uint32(a1)))
	if a0 != O {
		goto an
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	c4 = Fn4228(m, O, c3+17)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[15]))
	c6 = *(*int32)(unsafe.Add(a, uint32(P)+288))
	*(*int32)(unsafe.Add(a, uint32(P)+288)) = c4 + c6
	r = P
j:
	a2 = aY + 1
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if a2 < c7 {
		q = q + 4
		aY = a2
		L = r
		goto aj
	}
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if a3 == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[15]))
	c8 = *(*int32)(unsafe.Add(a, uint32(a4)+288))
	*(*int32)(unsafe.Add(a, uint32(a4)+288)) = c8 + (a3<<2+4)&-8
	a5 = 0
	Q = a5
	a6 = a5
ao:
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	s = *(*int32)(unsafe.Add(a, uint32(c9+Q)))
	a7 = Fn11333(m, 25545976, base.I32_rotl(s, int32(29)))
	a = m.M
	if a7 == 0 {
		goto ap
	}
	da = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = da
aq:
	if a8 == 0 {
		goto ar
	}
as:
	ba = a6 + 1
	de = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if uint32(ba) < uint32(de) {
		Q = Q + 4
		a6 = ba
		goto ao
	}
l:
	df = m.G0
	h = df - 16
	m.G0 = h
	dg = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if dg&8 != 0 {
		goto at
	}
	bb = 0
au:
	m.G0 = h + 16
	bc = *(*int32)(unsafe.Add(a, _consts[15]))
	dj = *(*int32)(unsafe.Add(a, uint32(bc)+288))
	*(*int32)(unsafe.Add(a, uint32(bc)+288)) = dj + (bb+7)&-8
D:
	dk = m.G0
	m.G0 = dk + 32
	return
u:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bi = Fn4228(m, c, bh+17)
	a = m.M
	bj = m.ExcPending
	if bj == 0 {
		R = *(*int32)(unsafe.Add(a, _consts[15]))
		bk = *(*int32)(unsafe.Add(a, uint32(R)+288))
		*(*int32)(unsafe.Add(a, uint32(R)+288)) = bi + bk
		goto f
	}
a:
	return
w:
	bm = *(*int32)(unsafe.Add(a, uint32(S)+132))
	if uint32(c) < uint32(bm) {
		goto f
	}
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	goto f
z:
	W = 0
	goto A
B:
	Y = 0
	goto C
h:
	af = 0
	goto F
m:
	ae = ab - 1
	if ae != 0 {
		w = w + 4
		ab = ae
		goto E
	}
	goto h
G:
	ah = 0
	goto H
I:
	o = 0
	goto n
J:
	al = 4
	bG = *(*int32)(unsafe.Add(a, uint32(i)+12))
	y = b<<(uint(al)%32) | al - bG<<2
	goto p
o:
	y = b*24 | 4 - am<<2
	goto p
M:
	z = j + 20
	k = *(*int32)(unsafe.Add(a, uint32(z)))
	bJ = *(*int32)(unsafe.Add(a, _consts[15]))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+264)))
	if bK == 1 {
		goto av
	}
	aq = *(*int32)(unsafe.Add(a, _consts[16]))
	bP = *(*int32)(unsafe.Add(a, uint32(aq)+128))
	if uint32(bP) <= uint32(k) {
		goto aw
	}
ax:
	ar = Fn4243(m, k)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if ar != A {
		goto ay
	}
	bS = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bT = Fn4228(m, A, bS+17)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[15]))
	bV = *(*int32)(unsafe.Add(a, uint32(as)+288))
	*(*int32)(unsafe.Add(a, uint32(as)+288)) = bT + bV
k:
	Fn4206(m, j)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto N
av:
	bL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bM = Fn4228(m, k, bL+17)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, _consts[15]))
	bO = *(*int32)(unsafe.Add(a, uint32(ap)+288))
	*(*int32)(unsafe.Add(a, uint32(ap)+288)) = bM + bO
	goto k
aw:
	bQ = *(*int32)(unsafe.Add(a, uint32(aq)+132))
	if uint32(k) < uint32(bQ) {
		goto k
	}
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(z))) = ar
	goto k
Q:
	b4 = *(*int32)(unsafe.Add(a, uint32(p+32)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	Fn4207(m, b5)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto R
S:
	b7 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	b8 = Fn4228(m, D, b7+17)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, _consts[15]))
	ca = *(*int32)(unsafe.Add(a, uint32(aF)+288))
	*(*int32)(unsafe.Add(a, uint32(aF)+288)) = b8 + ca
	goto T
V:
	cf = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cg = Fn4228(m, f, cf+17)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[15]))
	ci = *(*int32)(unsafe.Add(a, uint32(aJ)+288))
	*(*int32)(unsafe.Add(a, uint32(aJ)+288)) = cg + ci
	goto c
W:
	ck = *(*int32)(unsafe.Add(a, uint32(aK)+132))
	if uint32(f) < uint32(ck) {
		goto c
	}
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	goto c
Z:
	ct = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cu = Fn4228(m, g, ct+17)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, _consts[15]))
	cw = *(*int32)(unsafe.Add(a, uint32(aN)+288))
	*(*int32)(unsafe.Add(a, uint32(aN)+288)) = cu + cw
	goto d
aa:
	cy = *(*int32)(unsafe.Add(a, uint32(aO)+132))
	if uint32(g) < uint32(cy) {
		goto d
	}
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(H))) = aP
	goto d
ad:
	aS = *(*int32)(unsafe.Add(a, _consts[15]))
	cF = *(*int32)(unsafe.Add(a, uint32(aS)+288))
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(aS)+288)) = cF + (cG*12+4)&-8
	goto ae
af:
	Fn4207(m, aU)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto ag
ah:
	aV = *(*int32)(unsafe.Add(a, _consts[15]))
	cO = *(*int32)(unsafe.Add(a, uint32(aV)+288))
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(aV)+288)) = cO + cP<<4
	goto ai
ak:
	cU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cV = Fn4228(m, l, cU+17)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[15]))
	cX = *(*int32)(unsafe.Add(a, uint32(N)+288))
	*(*int32)(unsafe.Add(a, uint32(N)+288)) = cV + cX
	r = N
	goto j
al:
	cZ = *(*int32)(unsafe.Add(a, uint32(aZ)+132))
	if uint32(l) < uint32(cZ) {
		r = L
		goto j
	}
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0
	c2 = *(*int32)(unsafe.Add(a, _consts[15]))
	r = c2
	goto j
ap:
	a8 = 0
	goto aq
ar:
	Fn4236(m, s, s)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[15]))
	dc = *(*int32)(unsafe.Add(a, uint32(a9)+288))
	*(*int32)(unsafe.Add(a, uint32(a9)+288)) = dc + 160
	Fn4209(m, s)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto as
at:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l0
	Fn11528(m, 25641804, 8447, h+4)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bb = di
	goto au
}
func Fn4210(m *base.Module, l0 int32) {
	a := m.M
	var R, S, q, b, e, r, T, g, h, s, t, u, U, V, i, v int32
	var w, x, W, f, y, X, z, Y, A, Z, aa, j, ab, c, ac, ad int32
	var ae, af, B, ag, C, ah, ai, D, aj, k, ak, al, am, E, an, d int32
	var ao, ap, aq, ar, as, F, at, G, au, av, H, aw, l, ax, ay, az int32
	var I, aA, n, J, K, L, aB, aC, N, aD, o, p, O, P, aE, Q int32
	var aF int32
	R = m.G0
	m.G0 = R - 32
	S = m.G0
	if S < 0 {
		goto g
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if q&65534 != 64 {
		goto h
	}
	K = l0
i:
	L = *(*int32)(unsafe.Add(a, _consts[15]))
	aB = *(*int32)(unsafe.Add(a, uint32(L)+288))
	*(*int32)(unsafe.Add(a, uint32(L)+288)) = aB + 24
	Fn4206(m, K+8)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
e:
	aF = m.G0
	m.G0 = aF + 32
	return
g:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto e
j:
	N = *(*int32)(unsafe.Add(a, _consts[15]))
	aD = *(*int32)(unsafe.Add(a, uint32(N)+288))
	o = int32(uint32(e)>>8) & 255
	*(*int32)(unsafe.Add(a, uint32(N)+288)) = aD + (o<<2+12)&2040
	if o == 0 {
		goto b
	}
	p = b + 8
	O = o
k:
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	if P != 0 {
		goto l
	}
f:
	Q = O - 1
	if Q != 0 {
		p = p + 4
		O = Q
		goto k
	}
	goto b
h:
	b = l0
	e = q
m:
	if e&128 != 0 {
		goto n
	}
	w = e & 65535
	if w != 3 {
		goto o
	}
	j = *(*int32)(unsafe.Add(a, _consts[15]))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+288))
	*(*int32)(unsafe.Add(a, uint32(j)+288)) = ab + 24
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == 0 {
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j)+264)))
	if ac == 1 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, _consts[16]))
	ah = *(*int32)(unsafe.Add(a, uint32(C)+128))
	if uint32(ah) <= uint32(c) {
		goto q
	}
r:
	D = Fn4243(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if D != k {
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)+12))
	al = Fn4228(m, k, ak+17)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[15]))
	an = *(*int32)(unsafe.Add(a, uint32(E)+288))
	*(*int32)(unsafe.Add(a, uint32(E)+288)) = al + an
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, _consts[15]))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+264)))
	if ap == 1 {
		goto t
	}
	G = *(*int32)(unsafe.Add(a, _consts[16]))
	au = *(*int32)(unsafe.Add(a, uint32(G)+128))
	if uint32(au) <= uint32(d) {
		goto u
	}
v:
	H = Fn4243(m, d)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if H != l {
		goto w
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ay = Fn4228(m, l, ax+17)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[15]))
	aA = *(*int32)(unsafe.Add(a, uint32(I)+288))
	*(*int32)(unsafe.Add(a, uint32(I)+288)) = ay + aA
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if J&65534 != 64 {
		b = n
		e = J
		goto m
	}
	K = n
	goto i
n:
	r = *(*int32)(unsafe.Add(a, _consts[15]))
	T = *(*int32)(unsafe.Add(a, uint32(r)+288))
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+288)) = T + g<<2&-8 + 16
	if g == 0 {
		goto b
	}
	h = b + 12
	s = 0
	t = g
x:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if u != 0 {
		goto y
	}
	i = t
z:
	v = s + 1
	if uint32(v) < uint32(i) {
		h = h + 4
		s = v
		t = i
		goto x
	}
	goto b
y:
	Fn4210(m, u)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		V = *(*int32)(unsafe.Add(a, uint32(b)+8))
		i = V
		goto z
	}
a:
	return
o:
	if w != 66 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, _consts[15]))
	W = *(*int32)(unsafe.Add(a, uint32(x)+288))
	*(*int32)(unsafe.Add(a, uint32(x)+288)) = W + 16
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = Fn11333(m, 25545976, base.I32_rotl(f, int32(29)))
	a = m.M
	if y == 0 {
		goto A
	}
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	z = X
B:
	if z != 0 {
		goto b
	}
	Fn4236(m, f, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[15]))
	Z = *(*int32)(unsafe.Add(a, uint32(A)+288))
	*(*int32)(unsafe.Add(a, uint32(A)+288)) = Z + 160
	Fn4209(m, f)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto e
A:
	z = 0
	goto B
p:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = Fn4228(m, c, ad+17)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[15]))
	ag = *(*int32)(unsafe.Add(a, uint32(B)+288))
	*(*int32)(unsafe.Add(a, uint32(B)+288)) = ae + ag
	goto c
q:
	ai = *(*int32)(unsafe.Add(a, uint32(C)+132))
	if uint32(c) < uint32(ai) {
		goto c
	}
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	goto c
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = Fn4228(m, d, aq+17)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[15]))
	at = *(*int32)(unsafe.Add(a, uint32(F)+288))
	*(*int32)(unsafe.Add(a, uint32(F)+288)) = ar + at
	goto d
u:
	av = *(*int32)(unsafe.Add(a, uint32(G)+132))
	if uint32(d) < uint32(av) {
		goto d
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	goto d
l:
	Fn4210(m, P)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn9919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, mD, b, q, ft, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN, mO int32
	var fu, mP, mQ, mR, mS, mT, mU, e, Y, mV, mW, mX, mY, mZ, m0, m1 int32
	var m2, cp, m3, br, m4, cq, m5, m6, m7, fv, m8, m9, fw, na, nb, fx int32
	var nc, fy, fz, cr, cs, fA, nd, fB, ne, fC, ct, fD, cu, fE, nf, ng int32
	var nh, fF, ap, ni, Z, nj, cv, nk, nl, fG, cw, fH, nm, fI, fJ, nn int32
	var fK, fL, no, np, aa, fM, nq, nr, cx, cy, ns, fN, cz, fO, bs, bt int32
	var nt, fP, nu, nv, fQ, cA, fR, cB, bu, x, nw, nx, cC, bv, fS, bw int32
	var fT, fU, ny, nz, fV, cD, fW, nA, fX, fY, nB, cE, fZ, nC, cF, nD int32
	var nE, f0, nF, nG, f1, f2, bx, by, bz, aq, ab, ar, aM, cG, cH, nH int32
	var nI, f3, nJ, f4, as, nK, f5, f6, nL, nM, aN, bA, cI, nN, nO, f7 int32
	var nP, f8, aO, nQ, f9, nR, nS, nT, nU, nV, nW, nX, ga, gb, R, gc int32
	var nY, cJ, gd, aP, cK, ge, gf, gg, cL, nZ, gh, n0, n1, n2, gi, gj int32
	var n3, n4, bB, n5, n6, n7, cM, cN, gk, n8, gl, n9, gm, oa, ob, oc int32
	var c, od, gn, gp, oe, of, cO, cP, og, gq, cQ, gr, bC, bD, oh, gs int32
	var oi, oj, gt, cR, gu, cS, aQ, o, S, ok, ol, om, on, oo, gv, op int32
	var gw, oq, or, os, gx, ot, ou, ov, ow, ox, oy, i, A, oz, oA, aR int32
	var cT, gy, oB, gz, gA, p, oC, gB, oD, oE, oF, gC, oG, oH, oI, oJ int32
	var oK, cU, oL, bE, oM, oN, gD, oO, oP, gE, oQ, oR, r, oS, gF, oT int32
	var oU, oV, gG, oW, oX, gH, oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7 int32
	var o8, o9, gI, pa, pb, pc, pd, pe, pf, pg, ph, pi, at, pj, pk, pl int32
	var gJ, pm, pn, gK, po, pp, gL, pq, pr, gM, ps, pt, pu, pv, gN, pw int32
	var px, py, pz, pA, pB, pC, gO, pD, pE, pF, pG, pH, aS, aT, pI, cV int32
	var pJ, gP, pK, aU, pL, pM, pN, pO, j, bF, bG, cW, bH, pP, gQ, cX int32
	var cY, bI, pQ, gR, cZ, pR, pS, gS, pT, c0, gT, pU, pV, pW, pX, gU int32
	var pY, pZ, p0, gV, c1, p1, p2, p3, gW, p4, p5, gX, gY, ac, gZ, g0 int32
	var g1, g2, p6, g3, bJ, p7, bK, p8, p9, qa, qb, qc, qd, aV, g4, g5 int32
	var g6, qe, I, c2, qf, qg, qh, c3, qi, bL, qj, qk, au, ql, qm, qn int32
	var qo, B, qp, qq, g7, g8, c4, c5, g9, qr, ha, qs, hb, c6, hc, c7 int32
	var c8, c9, hd, qt, he, hf, bM, qu, qv, qw, qx, qy, qz, qA, qB, qC int32
	var qD, hg, qE, qF, hh, qG, qH, hi, qI, qJ, qK, hj, qL, qM, qN, hk int32
	var qO, qP, hl, qQ, qR, aW, da, db, qS, qT, hm, qU, hn, bN, qV, aX int32
	var dc, dd, qW, qX, ho, qY, hp, J, qZ, hq, hr, hs, q0, ht, hu, q1 int32
	var q2, av, hv, q3, q4, q5, de, df, dg, q6, q7, hw, q8, q9, hx, hy int32
	var ra, hz, rb, aY, dh, di, rc, rd, hA, re, hB, T, rf, hC, hD, hE int32
	var rg, hF, hG, dj, rh, ri, g, U, rj, dk, hH, rk, rl, hI, rm, rn int32
	var ro, V, rp, rq, rr, rs, rt, hJ, ru, hK, rv, rw, hL, rx, ry, rz int32
	var rA, bO, hM, rB, rC, rD, ad, hN, aZ, rE, rF, hO, bP, rG, a0, hP int32
	var rH, rI, rJ, rK, rL, rM, rN, hQ, rO, a1, hR, rP, bQ, rQ, rR, a2 int32
	var rS, rT, rU, hS, rV, rW, hT, rX, rY, rZ, r0, hU, r1, r2, r3, r4 int32
	var r5, r6, K, r7, hV, hW, bR, r8, bS, r9, sa, sb, sc, sd, se, sf int32
	var a3, L, C, D, hX, dl, sg, hY, dm, dn, do, hZ, h0, h1, dp, h2 int32
	var dq, sh, si, sj, sk, h3, sl, sm, h4, sn, so, sp, sq, sr, h5, ss int32
	var aw, h6, a4, dr, ds, st, su, h7, sv, h8, ae, sw, dt, h9, ia, ib int32
	var sx, sy, sz, ic, sA, sB, id, sC, sD, bT, sE, sF, a5, du, dv, sG int32
	var sH, ie, sI, ig, af, sJ, dw, ih, ii, ij, sK, dx, sL, sM, sN, ax int32
	var sO, sP, sQ, ik, sR, sS, il, sT, sU, im, sV, in, io, ay, sW, sX int32
	var dy, dz, sY, sZ, ip, s0, iq, ag, s1, dA, ir, is, it, s2, bU, iu int32
	var az, s3, s4, dB, dC, s5, s6, iv, s7, iw, ah, s8, dD, ix, iy, iz int32
	var s9, bV, ta, ai, aj, tb, tc, td, dE, te, bW, tf, tg, th, ti, tj int32
	var tk, tl, tm, tn, N, to, tp, iA, tq, tr, iB, iC, dF, dG, iD, ts int32
	var iE, tt, iF, dH, iG, dI, tu, tv, bX, iH, tw, tx, ty, tz, tA, iI int32
	var dJ, tB, tC, iJ, iK, tD, s, tE, E, tF, tG, tH, iL, tI, tJ, tK int32
	var tL, iM, tM, tN, tO, tP, iN, tQ, tR, tS, tT, tU, tV, tW, tX, l int32
	var tY, tZ, iO, aA, t0, t1, iP, t2, t3, t4, t5, t6, t7, dK, t8, t9 int32
	var ua, ub, uc, ud, ue, uf, ug, uh, iQ, ui, uj, uk, ul, iR, um, un int32
	var uo, up, uq, a6, ur, dL, us, iS, dM, dN, dO, iT, iU, iV, dP, iW int32
	var dQ, ut, aB, uu, uv, uw, iX, ux, uy, iY, uz, uA, iZ, uB, uC, d int32
	var bY, uD, uE, uF, t, i0, uG, i1, i2, uH, i3, i4, dR, i5, i6, i7 int32
	var uI, uJ, i8, i9, ja, uK, dS, uL, uM, aC, jb, jc, jd, dT, je, uN int32
	var uO, uP, a7, dU, jf, uQ, jg, uR, uS, uT, bZ, jh, ji, uU, jj, uV int32
	var jk, b0, uW, uX, jl, uY, uZ, jm, u0, u1, u2, jn, u3, u4, u5, u6 int32
	var u7, u8, jo, u9, aD, va, vb, vc, vd, ve, vf, vg, vh, jp, vi, vj int32
	var jq, jr, vk, vl, vm, dV, vn, vo, vp, js, vq, vr, vs, jt, vt, ju int32
	var vu, jv, vv, vw, b1, jw, vx, jx, vy, vz, dW, vA, jy, vB, vC, vD int32
	var dX, vE, jz, vF, jA, vG, vH, vI, vJ, jB, dY, vK, jC, jD, vL, vM int32
	var dZ, d0, vN, jE, d1, jF, b2, b3, vO, jG, vP, vQ, jH, d2, jI, d3 int32
	var d4, vR, vS, vT, vU, vV, vW, vX, a8, d5, d6, vY, vZ, jJ, v0, jK int32
	var ak, v1, jL, jM, jN, v2, v3, v4, jO, v5, v6, v7, v8, v9, jP, jQ int32
	var wa, wb, jR, wc, wd, jS, d7, we, jT, wf, wg, wh, jU, jV, wi, wj int32
	var wk, d8, wl, wm, wn, wo, wp, wq, wr, ws, wt, aE, jW, wu, wv, ww int32
	var wx, wy, wz, wA, wB, wC, wD, d9, wE, wF, wG, wH, wI, jX, wJ, jY int32
	var jZ, wK, wL, wM, j0, a9, ea, eb, wN, wO, j1, wP, j2, ec, ba, wQ int32
	var wR, j3, wS, j4, j5, wT, wU, wV, wW, ed, wX, wY, wZ, w0, b4, w1 int32
	var w2, w3, j6, w4, w5, w6, j7, w7, w8, y, w9, f, xa, xb, ee, b5 int32
	var j8, b6, j9, ka, xc, xd, kb, ef, kc, xe, xf, xg, kd, ke, kf, u int32
	var xh, xi, xj, kg, bb, xk, xl, kh, eg, ki, xm, kj, kk, xn, xo, xp int32
	var xq, xr, xs, xt, xu, xv, xw, kl, W, xx, xy, xz, xA, xB, xC, xD int32
	var xE, xF, km, xG, b7, xH, eh, xI, xJ, xK, xL, xM, xN, xO, xP, xQ int32
	var xR, xS, xT, xU, xV, xW, xX, bc, xY, bd, ei, ej, xZ, x0, kn, x1 int32
	var ko, al, x2, kp, x3, kq, x4, kr, be, bf, ek, ks, kt, ku, el, x5 int32
	var kv, x6, x7, x8, kw, x9, ya, yb, kx, ky, yc, yd, b8, ye, yf, yg int32
	var em, en, kz, yh, kA, yi, yj, yk, yl, ym, aF, O, F, yn, yo, eo int32
	var yp, yq, b9, yr, ys, yt, yu, yv, yw, kB, yx, kC, yy, kD, yz, kE int32
	var yA, z, kF, yB, kG, yC, kH, kI, yD, bg, yE, yF, yG, yH, P, kJ int32
	var aG, yI, ca, kK, ep, eq, kL, yJ, kM, yK, kN, er, kO, es, yL, kP int32
	var et, eu, kQ, yM, kR, yN, kS, ev, kT, ew, kU, bh, kV, yO, yP, yQ int32
	var ex, ey, ez, eA, eB, kW, kX, kY, eC, kZ, eD, k0, bi, eE, eF, yR int32
	var yS, k1, yT, k2, aH, yU, yV, bj, bk, eG, k3, k4, k5, eH, yW, k6 int32
	var yX, k7, yY, yZ, y0, y1, y2, y3, k8, y4, k9, la, eI, eJ, lb, y5 int32
	var lc, y6, ld, eK, le, eL, y7, y8, bl, eM, eN, y9, za, lf, zb, lg int32
	var h, zc, zd, lh, ze, zf, zg, zh, zi, li, lj, zj, lk, ll, zk, zl int32
	var zm, zn, zo, lm, ln, k, zp, zq, lo, zr, zs, zt, Q, lp, zu, zv int32
	var eO, eP, zw, lq, eQ, lr, cb, cc, zx, ls, zy, zz, lt, eR, lu, eS int32
	var cd, lv, ce, bm, zA, zB, zC, lw, lx, zD, am, ly, lz, lA, eT, eU int32
	var lB, zE, lC, zF, lD, eV, lE, eW, zG, eX, eY, zH, lF, zI, zJ, eZ int32
	var lG, lH, zK, cf, cg, lI, zL, zM, an, lJ, zN, zO, e0, e1, zP, lK int32
	var e2, lL, ch, ci, zQ, lM, zR, zS, lN, e3, lO, e4, cj, bn, lP, lQ int32
	var aI, zT, zU, lR, lS, e5, e6, lT, e7, lU, lV, e8, aJ, v, zV, lW int32
	var zW, zX, zY, zZ, z0, z1, z2, lX, z3, z4, z5, lY, z6, lZ, z7, z8 int32
	var e9, l4, z9, l5, Aa, Ab, Ac, Ad, ck, Ae, aK, fa, fb, Af, Ag, fc int32
	var Ah, fd, fe, Ai, l6, ff, fg, fh, l7, l8, l9, fi, ma, fj, fk, mb int32
	var mc, Aj, md, me, Ak, Al, Am, An, Ao, Ap, Aq, Ar, As, At, mf, cl int32
	var Au, Av, Aw, Ax, Ay, mg, Az, mh, AA, AB, AC, AD, AE, mi, AF, AG int32
	var AH, AI, AJ, mj, X, AK, mk, AL, AM, AN, AO, AP, ml, mm, AQ, bo int32
	var AR, AS, mn, fl, fm, AT, mo, AU, AV, fn, mp, mq, AW, AX, AY, ao int32
	var mr, AZ, A0, fo, fp, A1, ms, fq, mt, cm, cn, A2, mu, A3, A4, mv int32
	var fr, mw, fs, co, mx, A5, my, aL, A6, mz, A7, A8, A9, Ba, Bb, Bc int32
	var Bd, Be, mA, Bf, Bg, Bh, mB, mC, Bi, bp, bq, Bj, Bk, Bl, Bm, Bn int32
	var Bo, w, G, H, Bp int32
	var Bq, Br, Bs, Bt, Bu, Bv, Bw, Bx, By, Bz, BA, BB, BC, BD, BE, BF int64
	var BG, BH, BI, BJ, BK, BL, BM, BN, BO, BP, BQ, BR, BS, BT, BU, BV int64
	var BW, BX, BY, BZ, B0, B1, B2, B3, B4, B5, B6, B7, B8 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mK, nq, nF, nL, nV, oe, oQ, qQ, rJ, rM, rV, sC, sT, tx, tO, t8
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ug, ui, uk, um, uz, u6, vi, vL, vR, v5, v7, v9, wa, wi, wl, wq
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = wA, wR, wV, wZ, w1, w4, w7, xv, xE, yj, yO, zu, zN, zX, Ab, Ak
	_, _ = AC, AZ
	n = 0
	mD = m.G0
	b = mD - 128
	m.G0 = b
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if q&65534 == 64 {
		goto bB
	}
	ft = 4
bC:
	mE = *(*int32)(unsafe.Add(a, uint32(l1+ft)))
	*(*int32)(unsafe.Add(a, _consts[20])) = mE
	mF = *(*int32)(unsafe.Add(a, _consts[21]))
	if mF != 0 {
		goto bD
	}
	if 767 < q {
		goto bE
	}
	switch q - 512 {
	case 0:
		goto ai
	case 1, 2:
		goto aj
	case 3:
		goto ak
	case 4:
		goto bF
	case 5, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		goto n
	case 6:
		goto al
	case 7:
		goto am
	case 38:
		goto bG
	default:
	}
	if q == 67 {
		goto an
	}
	if q != 256 {
		goto n
	}
bH:
	mH = Fn9930(m, l0, l1, l2, 0)
	a = m.M
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	G = mH
	H = b
i:
	m.G0 = H + 128
	return G
bB:
	ft = 20
	goto bC
o:
	Fn9882(m)
	a = m.M
	Bp = m.ExcPending
	if Bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = 0
	H = w
	goto i
n:
	if 5 < uint32(l2) {
		goto ao
	}
	if int32(1)<<(uint(l2)%32)&38 == 0 {
		goto ao
	}
	Fn11874(m, 64, 8434816, 0)
	a = m.M
	Bk = m.ExcPending
	if Bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn11805(m, bq)
	a = m.M
	Bj = m.ExcPending
	if Bj != 0 {
		goto a
	}
	w = bp
	goto c
ap:
	Fn9443(m, c)
	a = m.M
	Bi = m.ExcPending
	if Bi != 0 {
		goto a
	}
	bp = mB
	bq = mC
	goto s
p:
	Bd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Bd&64 != 0 {
		goto aq
	}
	Be = *(*int32)(unsafe.Add(a, uint32(c)))
	mA = Be - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = mA
	if mA != 0 {
		goto aq
	}
	Fn9443(m, c)
	a = m.M
	Bf = m.ExcPending
	if Bf != 0 {
		goto a
	}
aq:
	Bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn9935(m, l0, b+96, e, Bg, l2)
	a = m.M
	Bh = m.ExcPending
	if Bh != 0 {
		goto a
	}
	w = b
	goto c
bI:
	Ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Ae = *(*int32)(unsafe.Add(a, _consts[22]))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	if uint32(fa-512) < 4 {
		goto ar
	}
	if uint32(fa-768) < 3 {
		goto ar
	}
	if fa != 256 {
		goto q
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	Af = int32(*(*uint16)(unsafe.Add(a, uint32(fb))))
	if Af != 64 {
		goto q
	}
	Ag = int32(*(*uint8)(unsafe.Add(a, uint32(fb)+16)))
	if Ag != 6 {
		goto q
	}
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+8))
	Ah = *(*int32)(unsafe.Add(a, _consts[23]))
	fd = *(*int32)(unsafe.Add(a, uint32(Ah)+88))
	if fc != fd {
		goto bJ
	}
bK:
	fk = 25637716
bL:
	mb = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+4))
	if mc&16 != 0 {
		goto as
	}
	Aj = *(*int32)(unsafe.Add(a, uint32(mb)+12))
	if Aj != 0 {
		goto bM
	}
	if mc&4194304 == 0 {
		goto as
	}
	md = *(*int32)(unsafe.Add(a, uint32(fk)))
	if md != 0 {
		fk = md
		goto bL
	}
as:
	me = 0
	Ak = Fn9906(m, b+96, 184, me, me)
	a = m.M
	Al = m.ExcPending
	if Al != 0 {
		goto a
	}
bN:
	mi = *(*int32)(unsafe.Add(a, _consts[24]))
	AF = *(*int32)(unsafe.Add(a, uint32(mi)+4))
	*(*int32)(unsafe.Add(a, uint32(mi)+4)) = AF | 131072
at:
	AG = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(b) <= uint32(AG) {
		goto o
	}
	AH = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn9910(m, b+72, ck)
	a = m.M
	AI = m.ExcPending
	if AI != 0 {
		goto a
	}
	Fn9911(m, AH, b+72, ck)
	a = m.M
	AJ = m.ExcPending
	if AJ != 0 {
		goto a
	}
	mj = 0
	X = Fn9866(m, mj, 112, b+96, mj)
	a = m.M
	AK = m.ExcPending
	if AK != 0 {
		goto a
	}
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if mk == 1 {
		goto bO
	}
	*(*uint8)(unsafe.Add(a, uint32(X)+26)) = uint8(mk)
	AQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = AQ
bP:
	bo = 0
	AR = int32(*(*uint8)(unsafe.Add(a, uint32(X)+25)))
	if AR != 0 {
		aL = bo
		goto t
	}
	AS = int32(*(*uint8)(unsafe.Add(a, uint32(X)+26)))
	if AS != 1 {
		aL = bo
		goto t
	}
	mn = *(*int32)(unsafe.Add(a, _consts[26]))
	if mn == 0 {
		aL = bo
		goto t
	}
	fl = 0
	fm = *(*int32)(unsafe.Add(a, _consts[24]))
	if fm == fl {
		fn = fl
		goto au
	}
	AT = int32(*(*uint8)(unsafe.Add(a, uint32(fm)+6)))
	if AT&64 != 0 {
		fn = fl
		goto au
	}
	mo = *(*int32)(unsafe.Add(a, _consts[26]))
	if mo == 0 {
		goto bQ
	}
	AV = int32(*(*uint8)(unsafe.Add(a, uint32(mo)+16)))
	fn = base.B2i32(AV&2 == 0)
au:
	mp = fn
bR:
	if mp == 0 {
		aL = bo
		goto t
	}
	mq = mn + 44
	AW = *(*int32)(unsafe.Add(a, _consts[24]))
	AX = *(*int32)(unsafe.Add(a, uint32(AW)+124))
	AY = *(*int32)(unsafe.Add(a, uint32(X)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(AX+AY<<4)+16))
	mr = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if mr == 0 {
		goto bS
	}
	fo = mr
bT:
	fp = *(*int32)(unsafe.Add(a, uint32(mq)+16))
	A1 = *(*int32)(unsafe.Add(a, uint32(mq)+12))
	ms = *(*int32)(unsafe.Add(a, uint32(fp+(A1|fo)<<2)))
	if ms == -1 {
		goto bU
	}
	fq = ms + fp
	mt = *(*int32)(unsafe.Add(a, uint32(fq)+20))
	if mt == ao {
		fs = fq
		goto av
	}
	cm = fq
	cn = mt
bV:
	A2 = *(*int32)(unsafe.Add(a, uint32(cm)+16))
	if A2 != fo {
		goto F
	}
	if cn == 0 {
		goto F
	}
	mu = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	A3 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if mu != A3 {
		goto F
	}
	A4 = Fn28009(m, cn+16, ao+16, mu)
	a = m.M
	if A4 == 0 {
		fs = cm
		goto av
	}
F:
	mv = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	if mv == -1 {
		goto bW
	}
	fr = mv + fp
	mw = *(*int32)(unsafe.Add(a, uint32(fr)+20))
	if mw != ao {
		cm = fr
		cn = mw
		goto bV
	}
	fs = fr
av:
	co = fs
aw:
	if co == 0 {
		aL = bo
		goto t
	}
	mx = *(*int32)(unsafe.Add(a, uint32(co)))
	A5 = int32(*(*uint8)(unsafe.Add(a, uint32(mx)+4)))
	if A5&36 != 0 {
		goto bX
	}
	my = 0
bY:
	aL = my
t:
	A6 = int32(*(*uint16)(unsafe.Add(a, uint32(ck))))
	if A6&65534 == 64 {
		goto bZ
	}
	mz = 4
b0:
	A7 = *(*int32)(unsafe.Add(a, uint32(ck+mz)))
	A8 = Fn9937(m, l0, Ad, aL, A7, l2)
	a = m.M
	A9 = m.ExcPending
	if A9 != 0 {
		goto a
	}
	if A8 == 0 {
		w = b
		goto c
	}
	Ba = *(*int32)(unsafe.Add(a, _consts[22]))
	if Ae == Ba {
		w = b
		goto c
	}
	Fn11874(m, 64, 8663508, 0)
	a = m.M
	Bb = m.ExcPending
	if Bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	ym = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = 0
	yn = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if yn != 515 {
		z = F
		goto g
	}
	yo = int32(*(*uint8)(unsafe.Add(a, uint32(O)+2)))
	if yo&1 != 0 {
		z = F
		goto g
	}
	eo = *(*int32)(unsafe.Add(a, uint32(O)+8))
	yp = int32(*(*uint16)(unsafe.Add(a, uint32(eo))))
	if yp != 64 {
		z = F
		goto g
	}
	yq = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+16)))
	if yq != 6 {
		z = F
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	yr = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	ys = Fn9859(m, yr)
	a = m.M
	if ys != 2 {
		z = F
		goto g
	}
	yt = *(*int32)(unsafe.Add(a, uint32(O)+12))
	yu = int32(*(*uint16)(unsafe.Add(a, uint32(yt))))
	if yu != 64 {
		z = F
		goto g
	}
	yv = int32(*(*uint16)(unsafe.Add(a, uint32(b9))))
	if yv != 64 {
		z = F
		goto g
	}
	yw = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+16)))
	if yw != 6 {
		z = F
		goto g
	}
	kB = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	yx = *(*int32)(unsafe.Add(a, uint32(kB)+12))
	if yx != 3 {
		z = F
		goto g
	}
	kC = 3
	yy = Fn11678(m, kB+16, kC, 8486279, kC)
	a = m.M
	if yy == 0 {
		goto b2
	}
	kD = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	yz = *(*int32)(unsafe.Add(a, uint32(kD)+12))
	if yz != 3 {
		z = F
		goto g
	}
	kE = 3
	yA = Fn11678(m, kD+16, kE, 8483396, kE)
	a = m.M
	z = base.B2i32(yA == 0)
g:
	kF = z
b3:
	if kF != 0 {
		goto b4
	}
	k7 = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if base.B2i32(4 <= uint32(k7-512))&base.B2i32(2 < uint32(k7-768)) == 0 {
		goto b5
	}
b6:
	Fn9928(m, b+96, O, 512)
	a = m.M
	y0 = m.ExcPending
	if y0 != 0 {
		goto a
	}
	Fn9894(m, b+72, aF)
	a = m.M
	y1 = m.ExcPending
	if y1 != 0 {
		goto a
	}
	y2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if y2 != 1 {
		goto G
	}
	y3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if y3 != 6 {
		goto b7
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	y4 = *(*int32)(unsafe.Add(a, uint32(k8)+12))
	if y4 != 11 {
		goto G
	}
	k9 = k8 + 16
	la = 8487986
	if k9 == la {
		goto b8
	}
	eI = k9
	eJ = la
	lb = 11
b9:
	y5 = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(y5)+uint32(_consts[27]))))
	y6 = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(y6)+uint32(_consts[27]))))
	if lc == ld {
		goto ca
	}
	eL = lc - ld
ax:
	if eL != 0 {
		goto G
	}
	Fn11805(m, b+80)
	a = m.M
	y7 = m.ExcPending
	if y7 != 0 {
		goto a
	}
	y8 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(y8)
G:
	bl = *(*int32)(unsafe.Add(a, _consts[24]))
	eM = *(*int32)(unsafe.Add(a, uint32(bl)+64))
	*(*int32)(unsafe.Add(a, uint32(bl)+64)) = eM + 1
	eN = *(*int32)(unsafe.Add(a, _consts[28]))
	if uint32(eM) < uint32(eN) {
		goto cb
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = eN << 2
	za = *(*int32)(unsafe.Add(a, uint32(bl)+68))
	lf = Fn9491(m, za, eN*112)
	a = m.M
	zb = m.ExcPending
	if zb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+68)) = lf
	lg = lf
cc:
	h = lg + eM*28
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	zc = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = zc
	zd = 113
	*(*uint8)(unsafe.Add(a, uint32(h)+24)) = uint8(zd)
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if lh == 1 {
		goto cd
	}
	*(*uint8)(unsafe.Add(a, uint32(h)+25)) = uint8(lh)
	zi = *(*int32)(unsafe.Add(a, uint32(b)+104))
	li = zi
ce:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = li
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if lj != 1 {
		goto cf
	}
	zl = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+26)) = uint8(zl)
	zm = *(*int32)(unsafe.Add(a, uint32(b)+80))
	zn = Fn9923(m, zm)
	a = m.M
	zo = m.ExcPending
	if zo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = zn
	lm = *(*int32)(unsafe.Add(a, _consts[24]))
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+56))
	*(*int32)(unsafe.Add(a, uint32(lm)+56)) = ln + 8
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ln
	k = 0
	zp = int32(*(*uint8)(unsafe.Add(a, uint32(h)+26)))
	if zp != 1 {
		v = k
		goto d
	}
	zq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+25)))
	switch zq {
	case 0:
		goto cg
	case 1:
		goto ch
	default:
		v = k
	}
d:
	zV = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	if zV&65534 == 64 {
		goto ci
	}
	lW = 4
cj:
	zW = *(*int32)(unsafe.Add(a, uint32(aF+lW)))
	zX = Fn9937(m, l0, ym, v, zW, l2)
	a = m.M
	zY = m.ExcPending
	if zY != 0 {
		goto a
	}
	w = b
	goto c
ay:
	yh = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(b) <= uint32(yh) {
		goto o
	}
	kA = 0
	yi = *(*int32)(unsafe.Add(a, _consts[22]))
	yj = Fn9919(m, l0, bc, l2, kA)
	a = m.M
	yk = m.ExcPending
	if yk != 0 {
		goto a
	}
	Fn9911(m, yi, l0, bc)
	a = m.M
	yl = m.ExcPending
	if yl != 0 {
		goto a
	}
	G = kA
	H = b
	goto i
az:
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = kz
	goto ay
aA:
	ky = *(*int32)(unsafe.Add(a, uint32(b)+104))
	yc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if yc != 6 {
		em = ky
		goto aB
	}
	yd = *(*int32)(unsafe.Add(a, _consts[29]))
	b8 = m.T0[yd].(func(*base.Module, int32) int32)(m, ky)
	a = m.M
	ye = m.ExcPending
	if ye != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b8
	yf = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+4)))
	if yf&64 == 0 {
		em = b8
		goto aB
	}
	yg = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+113)) = uint8(yg)
	em = b8
aB:
	B8 = *(*int64)(unsafe.Add(a, uint32(b)+108))
	en = kx + bf<<4
	*(*int32)(unsafe.Add(a, uint32(en)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(en)+4)) = B8
	*(*int32)(unsafe.Add(a, uint32(en))) = em
	kz = bf
	goto az
ck:
	yb = *(*int32)(unsafe.Add(a, uint32(be)+124))
	kx = yb
	goto aA
cl:
	Fn11874(m, 64, 8894717, 0)
	a = m.M
	ya = m.ExcPending
	if ya != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	switch q - 768 {
	case 0, 1:
		goto bI
	case 2:
		goto b1
	default:
		goto n
	}
al:
	kw = 0
	Fn9896(m, l0, l1, kw, l2)
	a = m.M
	x9 = m.ExcPending
	if x9 != 0 {
		goto a
	}
	G = kw
	H = b
	goto i
am:
	Fn9898(m, l0, l1, l2)
	a = m.M
	x8 = m.ExcPending
	if x8 != 0 {
		goto a
	}
	w = b
	goto c
an:
	B5 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = B5
	B6 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B6
	B7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B7
	w = b
	goto c
bG:
	kl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	xx = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	if xx == 72 {
		goto cm
	}
cn:
	xz = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(b) <= uint32(xz) {
		goto o
	}
	xA = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn9910(m, b+96, kl)
	a = m.M
	xB = m.ExcPending
	if xB != 0 {
		goto a
	}
	Fn9911(m, xA, b+96, kl)
	a = m.M
	xC = m.ExcPending
	if xC != 0 {
		goto a
	}
	xD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if xD&12 != 0 {
		goto co
	}
	B2 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B2
	B3 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B3
	B4 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B4
cp:
	km = Fn9667(m, b+72)
	a = m.M
	xG = m.ExcPending
	if xG != 0 {
		goto a
	}
	b7 = Fn9938(m, W, km)
	a = m.M
	xH = m.ExcPending
	if xH != 0 {
		goto a
	}
	if b7 != 0 {
		goto cq
	}
	xR = Fn9681(m, 128, km)
	a = m.M
	xS = m.ExcPending
	if xS != 0 {
		goto a
	}
	Fn9894(m, b+48, W)
	a = m.M
	xT = m.ExcPending
	if xT != 0 {
		goto a
	}
	xU = Fn9667(m, b+48)
	a = m.M
	xV = m.ExcPending
	if xV != 0 {
		goto a
	}
	xW = Fn9673(m, 516, xU, xR)
	a = m.M
	xX = m.ExcPending
	if xX != 0 {
		goto a
	}
	bc = xW
H:
	xY = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if xY&1 == 0 {
		goto ay
	}
	bd = *(*int32)(unsafe.Add(a, _consts[24]))
	ei = *(*int32)(unsafe.Add(a, uint32(bd)+64))
	*(*int32)(unsafe.Add(a, uint32(bd)+64)) = ei + 1
	ej = *(*int32)(unsafe.Add(a, _consts[28]))
	if uint32(ei) < uint32(ej) {
		goto cr
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = ej << 2
	x0 = *(*int32)(unsafe.Add(a, uint32(bd)+68))
	kn = Fn9491(m, x0, ej*112)
	a = m.M
	x1 = m.ExcPending
	if x1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bd)+68)) = kn
	ko = kn
cs:
	al = ko + ei*28
	*(*int64)(unsafe.Add(a, uint32(al)+12)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(al)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(al)+24)) = 101
	x2 = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = x2
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if kp == 1 {
		goto ct
	}
	*(*uint8)(unsafe.Add(a, uint32(al)+25)) = uint8(kp)
	x7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	kz = x7
	goto az
bF:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	mV = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if mV == 64 {
		goto cu
	}
cv:
	mX = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(b) <= uint32(mX) {
		goto o
	}
	mY = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn9910(m, b+96, Y)
	a = m.M
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	Fn9911(m, mY, b+96, Y)
	a = m.M
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn9935(m, l0, b+96, e, m1, l2)
	a = m.M
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	w = b
	goto c
ak:
	mT = Fn9918(m, l0, l1, l2, l3, 0)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	G = mT
	H = b
	goto i
aj:
	mO = *(*int32)(unsafe.Add(a, _consts[31]))
	fu = Fn9917(m, l0, l1, l2)
	a = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	if l3 != 0 {
		goto cw
	}
cx:
	mR = Fn9916(m, mO)
	a = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	G = mR
	H = b
	goto i
ai:
	mJ = *(*int32)(unsafe.Add(a, _consts[31]))
	mK = Fn9915(m, l0, l1, l2, l3)
	a = m.M
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	mM = Fn9916(m, mJ)
	a = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	G = mM
	H = b
	goto i
bD:
	if q <= 767 {
		goto cy
	}
	if 2 < uint32(q-768) {
		goto n
	}
cz:
	Fn9934(m, l0, l1, 1)
	a = m.M
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	w = b
	goto c
cy:
	switch q - 512 {
	case 0:
		goto ai
	case 1, 2:
		goto aj
	case 3:
		goto ak
	case 4, 38:
		goto cz
	case 5, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		goto n
	case 6:
		goto al
	case 7:
		goto am
	default:
	}
	if q == 67 {
		goto an
	}
	if q == 256 {
		goto bH
	}
	goto n
a:
	return 0
cw:
	mQ = *(*int32)(unsafe.Add(a, uint32(fu)+16))
	*(*int32)(unsafe.Add(a, uint32(fu)+16)) = mQ | 1
	goto cx
cA:
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	m3 = m.G0
	br = m3 - 16
	m.G0 = br
	m4 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	cq = b + 96
	m5 = 1
	*(*uint8)(unsafe.Add(a, uint32(cq))) = uint8(m5)
	m6 = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+2)))
	m7 = *(*int32)(unsafe.Add(a, _consts[32]))
	fv = Fn9876(m, m4, m6, br+15, 0, m7)
	a = m.M
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cq)+8)) = fv
	m9 = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	if m9&64 != 0 {
		goto cB
	}
	fw = 262
cC:
	*(*int32)(unsafe.Add(a, uint32(cq)+16)) = fw
	na = int32(*(*uint8)(unsafe.Add(a, uint32(br)+15)))
	nb = *(*int32)(unsafe.Add(a, _consts[33]))
	m.G0 = br + 16
	if (na^-1)&base.B2i32(nb != 0) != 0 {
		goto cD
	}
	oc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c = Fn11712(m, oc, 0)
	a = m.M
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	gn = *(*int32)(unsafe.Add(a, _consts[34]))
	gp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gp == 0 {
		goto cE
	}
	cO = gp
cF:
	cP = *(*int32)(unsafe.Add(a, uint32(gn)+16))
	og = *(*int32)(unsafe.Add(a, uint32(gn)+12))
	gq = *(*int32)(unsafe.Add(a, uint32(cP+(og|cO)<<2)))
	if gq == -1 {
		goto cG
	}
	cQ = gq + cP
	gr = *(*int32)(unsafe.Add(a, uint32(cQ)+20))
	if gr == c {
		cS = cQ
		goto aC
	}
	bC = cQ
	bD = gr
cH:
	oh = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	if oh != cO {
		goto I
	}
	if bD == 0 {
		goto I
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	oi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if gs != oi {
		goto I
	}
	oj = Fn28009(m, bD+16, c+16, gs)
	a = m.M
	if oj == 0 {
		cS = bC
		goto aC
	}
I:
	gt = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	if gt == -1 {
		goto cI
	}
	cR = gt + cP
	gu = *(*int32)(unsafe.Add(a, uint32(cR)+20))
	if gu != c {
		bC = cR
		bD = gu
		goto cH
	}
	cS = cR
aC:
	aQ = cS
aD:
	if aQ == 0 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if o == 0 {
		goto p
	}
	S = b + 104
	ok = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ok != 6 {
		goto J
	}
	ol = *(*int32)(unsafe.Add(a, uint32(c)+16))
	om = int32(*(*uint16)(unsafe.Add(a, uint32(c+20))))
	if ol^1702064993|(om^29810) != 0 {
		goto J
	}
	if cp&65535 == 3 {
		goto J
	}
	on = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn9936(m, l0, e, c, o, on, l2)
	a = m.M
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	gv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if gv&64 != 0 {
		bp = b
		bq = S
		goto s
	}
	op = *(*int32)(unsafe.Add(a, uint32(c)))
	gw = op - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = gw
	if gw != 0 {
		bp = b
		bq = S
		goto s
	}
	if gv&128 == 0 {
		mB = b
		mC = S
		goto ap
	}
	Fn28045(m, c)
	a = m.M
	Fn11805(m, S)
	a = m.M
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
	w = b
	goto c
cu:
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	if mW == 6 {
		goto cA
	}
	goto cv
cB:
	fw = 6
	goto cC
cD:
	fx = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	nc = *(*int32)(unsafe.Add(a, uint32(fx)+12))
	if nc != 6 {
		goto K
	}
	fy = fx + 16
	fz = 8449039
	if fy == fz {
		goto cJ
	}
	cr = fy
	cs = fz
	fA = 6
cK:
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(nd)+uint32(_consts[27]))))
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(ne)+uint32(_consts[27]))))
	if fB == fC {
		goto cL
	}
	cu = fB - fC
aE:
	if cu != 0 {
		goto K
	}
	if cp&65535 == 3 {
		goto K
	}
	fE = 0
	nf = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ng = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn9936(m, l0, e, nf, fE, ng, l2)
	a = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	G = fE
	H = b
	goto i
K:
	fF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = 0
	ni = m.G0
	Z = ni - 32
	m.G0 = Z
	nj = *(*int32)(unsafe.Add(a, uint32(b+96)+8))
	cv = Fn9939(m, nj)
	a = m.M
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	nl = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if nl == 3 {
		aq = n
		ab = ap
		ar = ap
		goto u
	}
	fG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fG != 0 {
		goto cM
	}
cN:
	nn = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if nn != 0 {
		aq = n
		ab = 0
		ar = ap
		goto u
	}
	fK = 0
	fL = *(*int32)(unsafe.Add(a, _consts[34]))
	no = *(*int32)(unsafe.Add(a, _consts[24]))
	np = *(*int32)(unsafe.Add(a, uint32(no)+124))
	aa = *(*int32)(unsafe.Add(a, uint32(np+cv<<4+32)))
	fM = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if fM == fK {
		goto cO
	}
	cx = fM
cP:
	cy = *(*int32)(unsafe.Add(a, uint32(fL)+16))
	ns = *(*int32)(unsafe.Add(a, uint32(fL)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(cy+(ns|cx)<<2)))
	if fN == -1 {
		goto cQ
	}
	cz = fN + cy
	fO = *(*int32)(unsafe.Add(a, uint32(cz)+20))
	if fO == aa {
		cB = cz
		goto aF
	}
	bs = cz
	bt = fO
cR:
	nt = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	if nt != cx {
		goto L
	}
	if bt == 0 {
		goto L
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	nu = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if fP != nu {
		goto L
	}
	nv = Fn28009(m, bt+16, aa+16, fP)
	a = m.M
	if nv == 0 {
		cB = bs
		goto aF
	}
L:
	fQ = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	if fQ == -1 {
		goto cS
	}
	cA = fQ + cy
	fR = *(*int32)(unsafe.Add(a, uint32(cA)+20))
	if fR != aa {
		bs = cA
		bt = fR
		goto cR
	}
	cB = cA
aF:
	bu = cB
aG:
	if bu == 0 {
		by = ap
		bz = fK
		goto x
	}
	x = *(*int32)(unsafe.Add(a, uint32(bu)))
	nw = *(*int32)(unsafe.Add(a, _consts[36]))
	if nw != 0 {
		by = x
		bz = 0
		goto x
	}
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if nx != 1 {
		by = x
		bz = 0
		goto x
	}
	cC = *(*int32)(unsafe.Add(a, uint32(x)+64))
	if cC == 0 {
		bx = x
		goto y
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 3 < uint32(bv) {
		goto cT
	}
	fS = *(*int32)(unsafe.Add(a, uint32(cC)))
	if fS == 0 {
		bx = x
		goto y
	}
	bw = cC
	fT = fS
cU:
	fU = *(*int32)(unsafe.Add(a, uint32(bw+4)))
	if uint32(fU) < uint32(bv) {
		goto M
	}
	ny = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if uint32(bv) < uint32(ny) {
		goto M
	}
	if bv != fU {
		goto cV
	}
cW:
	fV = *(*int32)(unsafe.Add(a, _consts[37]))
aH:
	if fV == 0 {
		goto aH
	}
	cD = 0
cX:
	fW = cD + 4
	nA = *(*int32)(unsafe.Add(a, uint32(cD+fV)))
	if nA != fT {
		cD = fW
		goto cX
	}
	if fW == 0 {
		goto aH
	}
	fX = 1
	*(*uint8)(unsafe.Add(a, _consts[35])) = uint8(fX)
	*(*uint8)(unsafe.Add(a, uint32(Z)+8)) = uint8(fX)
	fY = *(*int32)(unsafe.Add(a, _consts[24]))
	nB = *(*int32)(unsafe.Add(a, uint32(fY)+124))
	cE = nB + cv<<4
	fZ = *(*int32)(unsafe.Add(a, uint32(cE+24)))
	*(*int32)(unsafe.Add(a, uint32(Z)+24)) = fZ
	nC = *(*int32)(unsafe.Add(a, uint32(cE+20)))
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = nC
	cF = *(*int32)(unsafe.Add(a, uint32(cE+16)))
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = cF
	if fZ&65280 != 0 {
		goto cY
	}
cZ:
	nE = *(*int32)(unsafe.Add(a, uint32(fY)+64))
	f0 = 0
	nF = Fn9866(m, f0, 208, Z+8, f0)
	a = m.M
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	aq = nE
	ab = bw
	ar = x
u:
	aM = *(*int32)(unsafe.Add(a, _consts[24]))
	cG = *(*int32)(unsafe.Add(a, uint32(aM)+64))
	*(*int32)(unsafe.Add(a, uint32(aM)+64)) = cG + 1
	cH = *(*int32)(unsafe.Add(a, _consts[28]))
	if uint32(cG) < uint32(cH) {
		goto c0
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = cH << 2
	nI = *(*int32)(unsafe.Add(a, uint32(aM)+68))
	f3 = Fn9491(m, nI, cH*112)
	a = m.M
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+68)) = f3
	f4 = f3
c1:
	as = f4 + cG*28
	*(*int64)(unsafe.Add(a, uint32(as)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(as)+24)) = 65605
	*(*int64)(unsafe.Add(a, uint32(as)+12)) = 4294967295
	nK = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = cv
	f5 = *(*int32)(unsafe.Add(a, _consts[24]))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+56))
	*(*int32)(unsafe.Add(a, uint32(f5)+56)) = f6 + 4
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = nK
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = f6
	nL = Fn9937(m, l0, e, 0, fF, l2)
	a = m.M
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	if ab != 0 {
		goto c2
	}
c3:
	m.G0 = Z + 32
	w = b
	goto c
cJ:
	cu = 0
	goto aE
c4:
	cu = 0
	goto aE
cL:
	ct = 1
	fD = fA - ct
	if fD != 0 {
		cr = cr + ct
		cs = cs + ct
		fA = fD
		goto cK
	}
	goto c4
x:
	aq = n
	ab = bz
	ar = by
	goto u
y:
	by = bx
	bz = 0
	goto x
cM:
	cw = e + 12
	fH = fG
c5:
	nm = *(*int32)(unsafe.Add(a, uint32(cw)))
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(nm))))
	if fI == 258 {
		bx = ap
		goto y
	}
	if fI == 549 {
		bx = ap
		goto y
	}
	fJ = fH - 1
	if fJ != 0 {
		cw = cw + 4
		fH = fJ
		goto c5
	}
	goto cN
cO:
	nq = Fn11774(m, aa)
	a = m.M
	nr = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cx = nr
	goto cP
cQ:
	bu = 0
	goto aG
cS:
	bu = 0
	goto aG
cT:
	aq = n
	ab = 0
	ar = x
	goto u
c6:
	aq = n
	ab = 0
	ar = x
	goto u
M:
	f1 = bw + 8
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	if f2 != 0 {
		bw = f1
		fT = f2
		goto cU
	}
	goto c6
cV:
	nz = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if nz&16384 != 0 {
		goto M
	}
	goto cW
cY:
	nD = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = nD + 1
	goto cZ
c0:
	nH = *(*int32)(unsafe.Add(a, uint32(aM)+68))
	f4 = nH
	goto c1
c2:
	*(*int32)(unsafe.Add(a, _consts[20])) = fF
	aN = *(*int32)(unsafe.Add(a, _consts[24]))
	bA = *(*int32)(unsafe.Add(a, uint32(aN)+64))
	*(*int32)(unsafe.Add(a, uint32(aN)+64)) = bA + 1
	cI = *(*int32)(unsafe.Add(a, _consts[28]))
	if uint32(bA) < uint32(cI) {
		goto c7
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = cI << 2
	nO = *(*int32)(unsafe.Add(a, uint32(aN)+68))
	f7 = Fn9491(m, nO, cI*112)
	a = m.M
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+68)) = f7
	f8 = f7
c8:
	aO = f8 + bA*28
	*(*int32)(unsafe.Add(a, uint32(aO)+24)) = 42
	*(*int64)(unsafe.Add(a, uint32(aO)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(aO)+12)) = 4294967295
	nQ = *(*int32)(unsafe.Add(a, _consts[20]))
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = f9
	*(*int32)(unsafe.Add(a, uint32(aO)+20)) = nQ
	nR = *(*int32)(unsafe.Add(a, _consts[24]))
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+64))
	nT = Fn9940(m, f9, e, ar, ab)
	a = m.M
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	nV = 25637644
	nW = *(*int32)(unsafe.Add(a, _consts[24]))
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+68))
	ga = 28
	gb = nX + aq*ga
	*(*int32)(unsafe.Add(a, uint32(gb)+8)) = nS
	R = *(*int32)(unsafe.Add(a, _consts[24]))
	gc = *(*int32)(unsafe.Add(a, uint32(R)+56))
	*(*int32)(unsafe.Add(a, uint32(gb)+16)) = gc
	*(*int32)(unsafe.Add(a, uint32(R)+56)) = gc + 4
	nY = *(*int32)(unsafe.Add(a, uint32(R)+68))
	cJ = nY + nT*ga
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(cJ)+27)) = uint8(gd)
	if gd == 1 {
		goto c9
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(cJ)+12)) = n1
da:
	gk = *(*int32)(unsafe.Add(a, _consts[24]))
	n8 = *(*int32)(unsafe.Add(a, uint32(gk)+68))
	gl = n8 + bA*28
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(gl)+24)))
	if n9 == 42 {
		goto db
	}
	gm = 8
dc:
	oa = *(*int32)(unsafe.Add(a, uint32(gk)+64))
	*(*int32)(unsafe.Add(a, uint32(gl+gm))) = oa
	ob = 0
	*(*uint8)(unsafe.Add(a, _consts[35])) = uint8(ob)
	goto c3
c7:
	nN = *(*int32)(unsafe.Add(a, uint32(aN)+68))
	f8 = nN
	goto c8
aI:
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if n3 != 6 {
		cM = gj
		goto aJ
	}
	n4 = *(*int32)(unsafe.Add(a, _consts[29]))
	bB = m.T0[n4].(func(*base.Module, int32) int32)(m, gj)
	a = m.M
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bB
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+4)))
	if n6&64 == 0 {
		cM = bB
		goto aJ
	}
	n7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(n7)
	cM = bB
aJ:
	Bq = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	cN = gi + aP<<4
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(cN)+4)) = Bq
	*(*int32)(unsafe.Add(a, uint32(cN))) = cM
	*(*int32)(unsafe.Add(a, uint32(cJ)+12)) = aP
	goto da
dd:
	n2 = *(*int32)(unsafe.Add(a, uint32(R)+124))
	gi = n2
	goto aI
c9:
	aP = *(*int32)(unsafe.Add(a, uint32(R)+116))
	*(*int32)(unsafe.Add(a, uint32(R)+116)) = aP + 1
	cK = *(*int32)(unsafe.Add(a, _consts[38]))
	if uint32(aP) < uint32(cK) {
		goto dd
	}
	ge = cK
	gf = cK << 4
de:
	gg = gf + 256
	cL = ge + 16
	if uint32(cL) <= uint32(aP) {
		ge = cL
		gf = gg
		goto de
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = cL
	nZ = *(*int32)(unsafe.Add(a, uint32(R)+124))
	gh = Fn9491(m, nZ, gg)
	a = m.M
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(R)+124)) = gh
	gi = gh
	goto aI
db:
	gm = 4
	goto dc
cE:
	oe = Fn11774(m, c)
	a = m.M
	of = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cO = of
	goto cF
cG:
	aQ = 0
	goto aD
cI:
	aQ = 0
	goto aD
J:
	or = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if or != 1 {
		goto df
	}
	ow = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if ow&8 != 0 {
		goto p
	}
aK:
	if cp&65535 == 3 {
		bb = b
		goto aL
	}
	ox = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	oy = m.G0
	i = oy - 32
	m.G0 = i
	A = -1
	oz = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if oz&8 != 0 {
		u = A
		goto e
	}
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if oA != 1 {
		u = A
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aR != 0 {
		goto dg
	}
dh:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p == 6 {
		goto di
	}
	r = 0
	switch p - 3 {
	case 0:
		goto dj
	default:
		L = r
		C = r
		D = n
	case 4:
		goto dk
	case 5:
		goto dl
	case 6:
		goto dm
	case 8:
		goto dn
	case 11:
		goto do
	case 17:
		goto dp
	}
k:
	hX = *(*int32)(unsafe.Add(a, _consts[23]))
	dl = *(*int32)(unsafe.Add(a, uint32(hX)+304))
	if c == dl {
		goto aM
	}
	sg = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	if sg == p {
		goto dq
	}
dr:
	if p != 6 {
		goto aN
	}
	sh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	si = int32(*(*uint16)(unsafe.Add(a, uint32(c+20))))
	if sh^1702521203|(si^26223) != 0 {
		goto aN
	}
aM:
	if aR != 1 {
		f = -1
		goto b
	}
	sj = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(i) <= uint32(sj) {
		goto N
	}
	sk = *(*int32)(unsafe.Add(a, _consts[22]))
	h3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn9910(m, i+8, h3)
	a = m.M
	sl = m.ExcPending
	if sl != 0 {
		goto a
	}
	Fn9911(m, sk, i+8, h3)
	a = m.M
	sm = m.ExcPending
	if sm != 0 {
		goto a
	}
	h4 = 0
	sn = Fn9906(m, l0, 190, i+8, h4)
	a = m.M
	so = m.ExcPending
	if so != 0 {
		goto a
	}
	sp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if sp == 6 {
		goto ds
	}
	h5 = 1
dt:
	*(*int32)(unsafe.Add(a, uint32(sn)+16)) = base.B2i32(h5 == 0)
	f = h4
b:
	if f != 0 {
		goto O
	}
	u = 0
e:
	m.G0 = i + 32
	if u != 0 {
		bb = b
		goto aL
	}
	xi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if xi&64 != 0 {
		bp = b
		bq = S
		goto s
	}
	xj = *(*int32)(unsafe.Add(a, uint32(c)))
	kg = xj - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = kg
	if kg == 0 {
		mB = b
		mC = S
		goto ap
	}
	bp = b
	bq = S
	goto s
df:
	os = int32(*(*uint8)(unsafe.Add(a, uint32(o)+7)))
	if os&2 == 0 {
		goto p
	}
	gx = *(*int32)(unsafe.Add(a, _consts[30]))
	if gx&512 != 0 {
		goto p
	}
	if gx&8192 == 0 {
		goto aK
	}
	ot = *(*int32)(unsafe.Add(a, uint32(o)+104))
	ou = *(*int32)(unsafe.Add(a, _consts[24]))
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+104))
	if ot == ov {
		goto aK
	}
	goto p
aL:
	Fn11805(m, S)
	a = m.M
	xk = m.ExcPending
	if xk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+104)) = c
	xl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if xl&64 != 0 {
		goto du
	}
	kh = 262
dv:
	*(*int32)(unsafe.Add(a, uint32(bb)+112)) = kh
	eg = 0
	ki = Fn9866(m, eg, 61, eg, bb+96)
	a = m.M
	xm = m.ExcPending
	if xm != 0 {
		goto a
	}
	kj = *(*int32)(unsafe.Add(a, _consts[24]))
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+56))
	*(*int32)(unsafe.Add(a, uint32(kj)+56)) = kk + 4
	*(*int32)(unsafe.Add(a, uint32(ki)+12)) = kk
	xn = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if xn == 1 {
		goto dw
	}
dx:
	xu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	xv = Fn9937(m, l0, e, o, xu, l2)
	a = m.M
	xw = m.ExcPending
	if xw != 0 {
		goto a
	}
	G = eg
	H = bb
	goto i
N:
	Fn9882(m)
	a = m.M
	xh = m.ExcPending
	if xh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	xa = *(*int32)(unsafe.Add(a, _consts[36]))
	if xa != 0 {
		u = A
		goto e
	}
	xb = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if xb != 1 {
		u = A
		goto e
	}
	ee = *(*int32)(unsafe.Add(a, uint32(o)+64))
	if ee == 0 {
		u = A
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 3 < uint32(b5) {
		u = A
		goto e
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(ee)))
	if j8 == 0 {
		u = A
		goto e
	}
	b6 = ee
	j9 = j8
dy:
	ka = *(*int32)(unsafe.Add(a, uint32(b6+4)))
	if uint32(ka) < uint32(b5) {
		goto P
	}
	xc = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if uint32(b5) < uint32(xc) {
		goto P
	}
	if b5 != ka {
		goto dz
	}
dA:
	kb = *(*int32)(unsafe.Add(a, _consts[37]))
aO:
	if kb == 0 {
		goto aO
	}
	ef = 0
dB:
	kc = ef + 4
	xe = *(*int32)(unsafe.Add(a, uint32(ef+kb)))
	if xe != j9 {
		ef = kc
		goto dB
	}
	if kc == 0 {
		goto aO
	}
	xf = Fn9940(m, l0, e, o, b6)
	a = m.M
	xg = m.ExcPending
	if xg != 0 {
		goto a
	}
	if xf == -1 {
		goto dC
	}
	kd = 0
dD:
	u = kd
	goto e
aP:
	if l2|hW != 0 {
		L = r
		C = 0
		D = n
		goto k
	}
	bR = -1
	r8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if r8 != 1 {
		a3 = bR
		goto z
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	r9 = int32(*(*uint16)(unsafe.Add(a, uint32(bS))))
	if r9 != 64 {
		a3 = bR
		goto z
	}
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+16)))
	if sa != 6 {
		a3 = bR
		goto z
	}
	sb = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	sc = *(*int32)(unsafe.Add(a, uint32(sb)+12))
	if sc != 1 {
		a3 = bR
		goto z
	}
	sd = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(sd)
	se = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(se)+16)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = sf
	a3 = 0
z:
	f = a3
	goto b
dg:
	cT = e + 12
	gy = aR
dE:
	oB = *(*int32)(unsafe.Add(a, uint32(cT)))
	gz = int32(*(*uint16)(unsafe.Add(a, uint32(oB))))
	if gz == 258 {
		u = A
		goto e
	}
	if gz == 549 {
		u = A
		goto e
	}
	gA = gy - 1
	if gA != 0 {
		cT = cT + 4
		gy = gA
		goto dE
	}
	goto dh
dF:
	if uint32(g6) < 28530 {
		goto dG
	}
	hV = 1
dH:
	hW = hV
	goto aP
dI:
	BH = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if BH != 8746397786915696233 {
		L = r
		C = r
		D = n
		goto k
	}
	ri = m.G0
	g = ri - 48
	m.G0 = g
	U = -1
	rj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch rj - 2 {
	case 0:
		bO = 0
		goto Q
	case 1:
		goto dJ
	default:
		K = U
	}
l:
	m.G0 = g + 48
	f = K
	goto b
do:
	BF = *(*int64)(unsafe.Add(a, uint32(c)+16))
	BG = *(*int64)(unsafe.Add(a, uint32(c+22)))
	if BF^7310315672853832035|(BG^7164793139741484403) != 0 {
		L = r
		C = r
		D = n
		goto k
	}
	q2 = m.G0
	av = q2 - 32
	m.G0 = av
	hv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if hv == 0 {
		goto dK
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn9945(m, q3, hv-1, c)
	a = m.M
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 2 <= uint32(q5) {
		goto dL
	}
dM:
	aY = *(*int32)(unsafe.Add(a, _consts[24]))
	dh = *(*int32)(unsafe.Add(a, uint32(aY)+64))
	*(*int32)(unsafe.Add(a, uint32(aY)+64)) = dh + 1
	di = *(*int32)(unsafe.Add(a, _consts[28]))
	if uint32(dh) < uint32(di) {
		goto dN
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = di << 2
	rd = *(*int32)(unsafe.Add(a, uint32(aY)+68))
	hA = Fn9491(m, rd, di*112)
	a = m.M
	re = m.ExcPending
	if re != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+68)) = hA
	hB = hA
dO:
	T = hB + dh*28
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = 60
	*(*int64)(unsafe.Add(a, uint32(T)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(T)+12)) = 4294967295
	rf = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = rf
	if l0 != 0 {
		goto dP
	}
dQ:
	hF = 0
	switch l2 {
	case 0, 3:
		goto dR
	default:
		dj = hF
	}
aQ:
	m.G0 = av + 32
	f = dj
	goto b
dp:
	BC = *(*int64)(unsafe.Add(a, uint32(c)+16))
	BD = *(*int64)(unsafe.Add(a, uint32(c+24)))
	BE = int64(*(*uint32)(unsafe.Add(a, uint32(c+32))))
	if BC^7310315672853832035|(BD^7016436070533717874)|(BE^2036429426) != 0 {
		L = r
		C = r
		D = n
		goto k
	}
	I = m.G0
	c2 = I + -64
	m.G0 = c2
	qf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if qf == 2 {
		goto dS
	}
	hu = -1
dT:
	m.G0 = c2 - -64
	f = hu
	goto b
dj:
	gZ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	g0 = 8
	g1 = (gZ<<(uint(g0)%32) | int32(uint32(gZ)>>(uint(g0)%32))) & 65535
	if g1 != 25448 {
		goto dU
	}
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(c+18))))
	g3 = p6 - 114
dV:
	if g3|l2 == 0 {
		goto dW
	}
	g4 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	g5 = 8
	g6 = (g4<<(uint(g5)%32) | int32(uint32(g4)>>(uint(g5)%32))) & 65535
	if g6 != 28530 {
		goto dF
	}
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(c+18))))
	hW = qe - 100
	goto aP
dX:
	pF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	pG = *(*int32)(unsafe.Add(a, uint32(gM)))
	if pF^1768318308|(pG^1684369001) != 0 {
		goto dY
	}
	pH = m.G0
	aS = pH - 16
	m.G0 = aS
	aT = -1
	pI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if pI != 1 {
		ac = aT
		goto r
	}
	cV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	pJ = int32(*(*uint16)(unsafe.Add(a, uint32(cV))))
	if pJ != 64 {
		ac = aT
		goto r
	}
	gP = cV + 8
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+16)))
	if pK == 6 {
		goto dZ
	}
	pN = Fn11655(m, gP)
	a = m.M
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	j = pN
aR:
	bF = j + 16
	bG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cW = 0
	if bG == cW {
		cX = cW
		goto aS
	}
	bH = bG
d0:
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(bH+(bF-1)))))
	if 92 != pP {
		goto d1
	}
	cX = bF + bH - 1
aS:
	if cX == 0 {
		goto d2
	}
d3:
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if pR&64 != 0 {
		ac = aT
		goto r
	}
	pS = *(*int32)(unsafe.Add(a, uint32(j)))
	gS = pS - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = gS
	if gS != 0 {
		ac = aT
		goto r
	}
	Fn9443(m, j)
	a = m.M
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
	ac = aT
r:
	m.G0 = aS + 16
	f = ac
	goto b
d4:
	pB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	pC = int32(*(*uint16)(unsafe.Add(a, uint32(gN))))
	if pB^1987212403|(pC^27745) != 0 {
		goto d5
	}
	pD = Fn9942(m, l0, e, 6)
	a = m.M
	pE = m.ExcPending
	if pE != 0 {
		goto a
	}
	f = pD
	goto b
d6:
	BB = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if BB != 7809653471060126822 {
		goto dI
	}
	pz = Fn9942(m, l0, e, 5)
	a = m.M
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	f = pz
	goto b
d7:
	pv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gN = c + 20
	pw = int32(*(*uint16)(unsafe.Add(a, uint32(gN))))
	if pv^1987341929|(pw^27745) != 0 {
		goto d4
	}
	px = Fn9942(m, l0, e, 4)
	a = m.M
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	f = px
	goto b
d8:
	pr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gM = c + 19
	ps = *(*int32)(unsafe.Add(a, uint32(gM)))
	if pr^1819242338|(ps^1818326636) != 0 {
		goto dX
	}
	pt = Fn9942(m, l0, e, 18)
	a = m.M
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	f = pt
	goto b
d9:
	Bz = *(*int64)(unsafe.Add(a, uint32(c)+16))
	BA = int64(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	if Bz^7020092998929052521|(BA^114) != 0 {
		goto ea
	}
	pi = m.G0
	at = pi - 32
	m.G0 = at
	pj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if pj == 1 {
		goto eb
	}
	gL = -1
ec:
	m.G0 = at + 32
	f = gL
	goto b
dn:
	Bx = *(*int64)(unsafe.Add(a, uint32(c)+16))
	By = *(*int64)(unsafe.Add(a, uint32(c+19)))
	if Bx^8462109104400200553|(By^7305808869231650162) != 0 {
		goto ed
	}
	pg = Fn9941(m, l0, e, 9)
	a = m.M
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	f = pg
	goto b
ee:
	Bv = *(*int64)(unsafe.Add(a, uint32(c)+16))
	Bw = int64(*(*uint8)(unsafe.Add(a, uint32(gI))))
	if Bv^7162247753410507625|(Bw^116) != 0 {
		goto d9
	}
	pe = Fn9941(m, l0, e, 8)
	a = m.M
	pf = m.ExcPending
	if pf != 0 {
		goto a
	}
	f = pe
	goto b
ef:
	Bu = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if Bu != 8746397786915697513 {
		goto d6
	}
	pc = Fn9941(m, l0, e, 7)
	a = m.M
	pd = m.ExcPending
	if pd != 0 {
		goto a
	}
	f = pc
	goto b
dm:
	Bs = *(*int64)(unsafe.Add(a, uint32(c)+16))
	gI = c + 24
	Bt = int64(*(*uint8)(unsafe.Add(a, uint32(gI))))
	if Bs^7956016061204099945|(Bt^103) != 0 {
		goto ee
	}
	pa = Fn9941(m, l0, e, 6)
	a = m.M
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	f = pa
	goto b
dl:
	Br = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if Br != 8386106492505256809 {
		goto ef
	}
	o8 = Fn9941(m, l0, e, 5)
	a = m.M
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	f = o8
	goto b
eg:
	o4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o5 = int32(*(*uint16)(unsafe.Add(a, uint32(gB))))
	if o4^1767863145|(o5^29806) != 0 {
		goto d7
	}
	o6 = Fn9941(m, l0, e, 4)
	a = m.M
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	f = o6
	goto b
di:
	oC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gB = c + 20
	oD = int32(*(*uint16)(unsafe.Add(a, uint32(gB))))
	if oC^1819440243|(oD^28261) != 0 {
		goto eg
	}
	if aR != 1 {
		f = -1
		goto b
	}
	oE = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(i) <= uint32(oE) {
		goto N
	}
	oF = *(*int32)(unsafe.Add(a, _consts[22]))
	gC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn9910(m, i+8, gC)
	a = m.M
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	Fn9911(m, oF, i+8, gC)
	a = m.M
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if oI != 1 {
		goto aT
	}
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+24)))
	if oJ != 6 {
		goto aT
	}
	oK = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(oK)
	cU = *(*int32)(unsafe.Add(a, uint32(i)+16))
	oL = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = oL
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	bE = 0
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(i)+25)))
	if oM == bE {
		f = bE
		goto b
	}
	oN = *(*int32)(unsafe.Add(a, uint32(cU)))
	gD = oN - 1
	*(*int32)(unsafe.Add(a, uint32(cU))) = gD
	if gD != 0 {
		f = bE
		goto b
	}
	oO = *(*int32)(unsafe.Add(a, uint32(i)+16))
	Fn9443(m, oO)
	a = m.M
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
	f = bE
	goto b
aT:
	gE = 0
	oQ = Fn9906(m, l0, 121, i+8, gE)
	a = m.M
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	f = gE
	goto b
dk:
	oS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gF = c + 19
	oT = *(*int32)(unsafe.Add(a, uint32(gF)))
	if oS^1851749225|(oT^1819047278) == 0 {
		goto eh
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o1 = *(*int32)(unsafe.Add(a, uint32(gF)))
	if o0^1650422633|(o1^1819242338) != 0 {
		goto d8
	}
	o2 = Fn9941(m, l0, e, 18)
	a = m.M
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	f = o2
	goto b
eh:
	if aR != 1 {
		f = -1
		goto b
	}
	oU = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(i) <= uint32(oU) {
		goto N
	}
	oV = *(*int32)(unsafe.Add(a, _consts[22]))
	gG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn9910(m, i+8, gG)
	a = m.M
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	Fn9911(m, oV, i+8, gG)
	a = m.M
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	gH = 0
	oY = Fn9906(m, l0, 123, i+8, gH)
	a = m.M
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(oY)+16)) = 2
	f = gH
	goto b
ed:
	L = 1
	C = r
	D = n
	goto k
ea:
	L = r
	C = 1
	D = n
	goto k
ei:
	Fn9882(m)
	a = m.M
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	pk = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(at) <= uint32(pk) {
		goto ei
	}
	pl = *(*int32)(unsafe.Add(a, _consts[22]))
	gJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn9910(m, at+8, gJ)
	a = m.M
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	Fn9911(m, pl, at+8, gJ)
	a = m.M
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	gK = 0
	po = Fn9906(m, l0, 123, at+8, gK)
	a = m.M
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(po)+16)) = 124
	gL = gK
	goto ec
d5:
	gO = 0
	L = gO
	C = gO
	D = n
	goto k
dY:
	L = r
	C = 0
	D = 1
	goto k
dZ:
	aU = *(*int32)(unsafe.Add(a, uint32(gP)))
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+4)))
	if pL&64 != 0 {
		j = aU
		goto aR
	}
	pM = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = pM + 1
	j = aU
	goto aR
ej:
	c0 = 0
	gT = l0 + 8
	pU = Fn9877(m, gT, j, c0)
	a = m.M
	pV = m.ExcPending
	if pV != 0 {
		goto a
	}
	if pU != 0 {
		goto ek
	}
	gV = 0
	c1 = Fn9906(m, l0, 122, gV, gV)
	a = m.M
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	p2 = 1
	*(*uint8)(unsafe.Add(a, uint32(c1)+25)) = uint8(p2)
	*(*int32)(unsafe.Add(a, uint32(aS))) = j
	p3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if p3&64 != 0 {
		goto el
	}
	gW = 262
em:
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = gW
	p4 = Fn9891(m, aS)
	a = m.M
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = p4
	gX = *(*int32)(unsafe.Add(a, _consts[24]))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+56))
	*(*int32)(unsafe.Add(a, uint32(c1)+16)) = gY
	*(*int32)(unsafe.Add(a, uint32(gX)+56)) = gY + 4
	ac = c0
	goto r
d1:
	gQ = bH - 1
	if gQ != 0 {
		bH = gQ
		goto d0
	}
	cX = cW
	goto aS
d2:
	cY = 0
	if bG == cY {
		cZ = cY
		goto aU
	}
	bI = bG
en:
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(bI+(bF-1)))))
	if 58 != pQ {
		goto eo
	}
	cZ = bF + bI - 1
aU:
	if cZ == 0 {
		goto ej
	}
	goto d3
eo:
	gR = bI - 1
	if gR != 0 {
		bI = gR
		goto en
	}
	cZ = cY
	goto aU
ek:
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if pW&64 != 0 {
		goto aV
	}
	pX = *(*int32)(unsafe.Add(a, uint32(j)))
	gU = pX - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = gU
	if gU != 0 {
		goto aV
	}
	Fn9443(m, j)
	a = m.M
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
aV:
	Fn11805(m, gT)
	a = m.M
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
	p0 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(p0)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 3
	ac = c0
	goto r
el:
	gW = 6
	goto em
dU:
	if uint32(g1) < 25448 {
		goto ep
	}
	g2 = 1
eq:
	g3 = g2
	goto dV
ep:
	g2 = -1
	goto eq
dW:
	bJ = -1
	p7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if p7 != 1 {
		aV = bJ
		goto A
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	p8 = int32(*(*uint16)(unsafe.Add(a, uint32(bK))))
	if p8 != 64 {
		aV = bJ
		goto A
	}
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+16)))
	if p9 != 4 {
		aV = bJ
		goto A
	}
	qa = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	if 255 < uint32(qa) {
		aV = bJ
		goto A
	}
	qb = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(qb)
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+8)))
	qd = *(*int32)(unsafe.Add(a, uint32(qc<<2)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = qd
	aV = 0
A:
	f = aV
	goto b
er:
	Fn9882(m)
	a = m.M
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	qg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn9945(m, qg, 0, c)
	a = m.M
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	qi = int32(*(*uint16)(unsafe.Add(a, uint32(c3))))
	if qi != 516 {
		goto m
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	qj = int32(*(*uint16)(unsafe.Add(a, uint32(bL))))
	if qj != 64 {
		goto m
	}
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+16)))
	if qk != 6 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	ql = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	if ql != 128 {
		goto m
	}
	qm = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	qn = int32(*(*uint16)(unsafe.Add(a, uint32(bL)+2)))
	qo = *(*int32)(unsafe.Add(a, _consts[32]))
	B = Fn9876(m, qm, qn, I+-25, 0, qo)
	a = m.M
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	qq = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if qq != 11 {
		goto j
	}
	g7 = B + 16
	g8 = 8874361
	if g7 == g8 {
		goto es
	}
	c4 = g7
	c5 = g8
	g9 = 11
et:
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(qr)+uint32(_consts[27]))))
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(qs)+uint32(_consts[27]))))
	if ha == hb {
		goto eu
	}
	c7 = ha - hb
aW:
	if c7 != 0 {
		goto j
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if c8 == 0 {
		goto j
	}
	c9 = au + 12
	hd = c8
ev:
	qt = *(*int32)(unsafe.Add(a, uint32(c9)))
	he = int32(*(*uint16)(unsafe.Add(a, uint32(qt))))
	if he == 258 {
		goto j
	}
	if he == 549 {
		goto j
	}
	hf = hd - 1
	if hf != 0 {
		c9 = c9 + 4
		hd = hf
		goto ev
	}
	if c8 != 3 {
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(au)+16))
	qu = int32(*(*uint16)(unsafe.Add(a, uint32(bM))))
	if qu != 64 {
		goto j
	}
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+16)))
	if qv != 4 {
		goto j
	}
	qw = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	if qw < 0 {
		goto j
	}
	qx = *(*int32)(unsafe.Add(a, uint32(au)+12))
	Fn9894(m, I+-24, qx)
	a = m.M
	qy = m.ExcPending
	if qy != 0 {
		goto a
	}
	qz = *(*int32)(unsafe.Add(a, uint32(au)+20))
	Fn9894(m, I+-56, qz)
	a = m.M
	qA = m.ExcPending
	if qA != 0 {
		goto a
	}
	qB = Fn9866(m, 0, 119, I+-24, I+-56)
	a = m.M
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	qD = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	*(*int32)(unsafe.Add(a, uint32(qB)+16)) = qD
	hg = 0
	qE = Fn9866(m, l0, 60, hg, hg)
	a = m.M
	qF = m.ExcPending
	if qF != 0 {
		goto a
	}
	switch l2 {
	case 0, 3:
		goto ew
	default:
	}
ex:
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if qG&64 != 0 {
		goto R
	}
	qH = *(*int32)(unsafe.Add(a, uint32(B)))
	hi = qH - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = hi
	if hi != 0 {
		goto R
	}
	Fn9443(m, B)
	a = m.M
	qI = m.ExcPending
	if qI != 0 {
		goto a
	}
R:
	hu = 0
	goto dT
m:
	qM = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(c2) <= uint32(qM) {
		goto er
	}
	qN = *(*int32)(unsafe.Add(a, _consts[22]))
	hk = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Fn9910(m, I+-24, hk)
	a = m.M
	qO = m.ExcPending
	if qO != 0 {
		goto a
	}
	Fn9911(m, qN, I+-24, hk)
	a = m.M
	qP = m.ExcPending
	if qP != 0 {
		goto a
	}
	hl = 0
	qQ = Fn9866(m, hl, 119, I+-24, hl)
	a = m.M
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, _consts[24]))
	da = *(*int32)(unsafe.Add(a, uint32(aW)+64))
	*(*int32)(unsafe.Add(a, uint32(aW)+64)) = da + 1
	db = *(*int32)(unsafe.Add(a, _consts[28]))
	if uint32(da) < uint32(db) {
		goto ey
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = db << 2
	qT = *(*int32)(unsafe.Add(a, uint32(aW)+68))
	hm = Fn9491(m, qT, db*112)
	a = m.M
	qU = m.ExcPending
	if qU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+68)) = hm
	hn = hm
ez:
	bN = hn + da*28
	*(*int64)(unsafe.Add(a, uint32(bN)+12)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(bN)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(bN)+24)) = 199
	qV = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(bN)+20)) = qV
	aX = *(*int32)(unsafe.Add(a, _consts[24]))
	dc = *(*int32)(unsafe.Add(a, uint32(aX)+64))
	*(*int32)(unsafe.Add(a, uint32(aX)+64)) = dc + 1
	dd = *(*int32)(unsafe.Add(a, _consts[28]))
	if uint32(dc) < uint32(dd) {
		goto eA
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = dd << 2
	qX = *(*int32)(unsafe.Add(a, uint32(aX)+68))
	ho = Fn9491(m, qX, dd*112)
	a = m.M
	qY = m.ExcPending
	if qY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+68)) = ho
	hp = ho
eB:
	J = hp + dc*28
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = 60
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = -1
	qZ = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = qZ
	if l0 != 0 {
		goto eC
	}
eD:
	switch l2 {
	case 0, 3:
		goto eE
	default:
	}
eF:
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 1
	goto R
j:
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if qJ&64 != 0 {
		goto m
	}
	qK = *(*int32)(unsafe.Add(a, uint32(B)))
	hj = qK - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = hj
	if hj != 0 {
		goto m
	}
	Fn9443(m, B)
	a = m.M
	qL = m.ExcPending
	if qL != 0 {
		goto a
	}
	goto m
es:
	c7 = 0
	goto aW
eG:
	c7 = 0
	goto aW
eu:
	c6 = 1
	hc = g9 - c6
	if hc != 0 {
		c4 = c4 + c6
		c5 = c5 + c6
		g9 = hc
		goto et
	}
	goto eG
ew:
	hh = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(hh)
	*(*uint8)(unsafe.Add(a, uint32(qE)+27)) = uint8(hh)
	goto ex
ey:
	qS = *(*int32)(unsafe.Add(a, uint32(aW)+68))
	hn = qS
	goto ez
eA:
	qW = *(*int32)(unsafe.Add(a, uint32(aX)+68))
	hp = qW
	goto eB
eC:
	hq = *(*int32)(unsafe.Add(a, _consts[24]))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+44))
	*(*int32)(unsafe.Add(a, uint32(hq)+44)) = hr + 1
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = hr
	hs = 4
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(hs)
	*(*uint8)(unsafe.Add(a, uint32(J)+27)) = uint8(hs)
	q0 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q0
	goto eD
eE:
	ht = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ht)
	*(*uint8)(unsafe.Add(a, uint32(J)+27)) = uint8(ht)
	goto eF
eH:
	Fn9882(m)
	a = m.M
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	dj = -1
	goto aQ
dL:
	de = 48
	df = e + 16
	dg = 1
eI:
	q6 = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(av) <= uint32(q6) {
		goto eH
	}
	q7 = *(*int32)(unsafe.Add(a, _consts[22]))
	hw = *(*int32)(unsafe.Add(a, uint32(df)))
	Fn9910(m, av+8, hw)
	a = m.M
	q8 = m.ExcPending
	if q8 != 0 {
		goto a
	}
	Fn9911(m, q7, av+8, hw)
	a = m.M
	q9 = m.ExcPending
	if q9 != 0 {
		goto a
	}
	hx = 0
	hy = Fn9866(m, hx, 120, av+8, hx)
	a = m.M
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(hy)+12)) = de
	*(*int32)(unsafe.Add(a, uint32(hy)+8)) = dg
	hz = dg + 1
	rb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(hz) < uint32(rb) {
		de = de + 16
		df = df + 4
		dg = hz
		goto eI
	}
	goto dM
dN:
	rc = *(*int32)(unsafe.Add(a, uint32(aY)+68))
	hB = rc
	goto dO
dP:
	hC = *(*int32)(unsafe.Add(a, _consts[24]))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+44))
	*(*int32)(unsafe.Add(a, uint32(hC)+44)) = hD + 1
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = hD
	hE = 4
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(hE)
	*(*uint8)(unsafe.Add(a, uint32(T)+27)) = uint8(hE)
	rg = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = rg
	goto dQ
dR:
	hG = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(hG)
	*(*uint8)(unsafe.Add(a, uint32(T)+27)) = uint8(hG)
	dj = hF
	goto aQ
eJ:
	Fn9882(m)
	a = m.M
	r7 = m.ExcPending
	if r7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	hM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	rB = int32(*(*uint16)(unsafe.Add(a, uint32(hM))))
	if rB != 129 {
		K = U
		goto l
	}
	rC = Fn9874(m, g+32, hM)
	a = m.M
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
	if rC == 0 {
		K = U
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)+32))
	hN = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	if hN != 0 {
		goto eK
	}
eL:
	rY = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(rY)
	rZ = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(g) <= uint32(rZ) {
		goto eJ
	}
	r0 = *(*int32)(unsafe.Add(a, _consts[22]))
	hU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn9910(m, g, hU)
	a = m.M
	r1 = m.ExcPending
	if r1 != 0 {
		goto a
	}
	Fn9911(m, r0, g, hU)
	a = m.M
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	r3 = Fn9906(m, l0, 189, g, g+24)
	a = m.M
	r4 = m.ExcPending
	if r4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r3)+16)) = bO
	K = 0
	goto l
dJ:
	dk = *(*int32)(unsafe.Add(a, uint32(e)+20))
	hH = int32(*(*uint16)(unsafe.Add(a, uint32(dk))))
	if hH != 257 {
		goto eM
	}
	hI = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	rm = *(*int32)(unsafe.Add(a, uint32(hI)+8))
	rn = int32(*(*uint16)(unsafe.Add(a, uint32(hI)+2)))
	ro = *(*int32)(unsafe.Add(a, _consts[41]))
	V = Fn9876(m, rm, rn, g, 1, ro)
	a = m.M
	rp = m.ExcPending
	if rp != 0 {
		goto a
	}
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	rr = Fn9877(m, g+24, V, rq)
	a = m.M
	rs = m.ExcPending
	if rs != 0 {
		goto a
	}
	rt = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hJ = rt & 64
	if rr == 0 {
		goto eN
	}
	if hJ != 0 {
		goto aX
	}
	rw = *(*int32)(unsafe.Add(a, uint32(V)))
	hL = rw - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = hL
	if hL != 0 {
		goto aX
	}
	Fn9443(m, V)
	a = m.M
	rx = m.ExcPending
	if rx != 0 {
		goto a
	}
aX:
	ry = Fn11668(m, g+24)
	a = m.M
	rz = m.ExcPending
	if rz != 0 {
		goto a
	}
	Fn11805(m, g+24)
	a = m.M
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	bO = ry
	goto Q
eM:
	if hH != 64 {
		K = U
		goto l
	}
	rk = Fn11668(m, dk+8)
	a = m.M
	rl = m.ExcPending
	if rl != 0 {
		goto a
	}
	bO = rk
	goto Q
eN:
	if hJ != 0 {
		K = U
		goto l
	}
	ru = *(*int32)(unsafe.Add(a, uint32(V)))
	hK = ru - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = hK
	if hK != 0 {
		K = U
		goto l
	}
	Fn9443(m, V)
	a = m.M
	rv = m.ExcPending
	if rv != 0 {
		goto a
	}
	K = U
	goto l
S:
	Fn11322(m, aZ)
	a = m.M
	r5 = m.ExcPending
	if r5 != 0 {
		goto a
	}
	Fn11322(m, ad)
	a = m.M
	r6 = m.ExcPending
	if r6 != 0 {
		goto a
	}
	K = U
	goto l
eK:
	aZ = Fn11264(m, hN)
	a = m.M
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 3
	rF = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	hO = rF<<1&8 ^ 24
	bP = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if bO != 0 {
		goto eO
	}
	if bP == 0 {
		goto B
	}
	rO = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	a1 = rO
	hR = bP
eP:
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(a1+8))))
	switch rP {
	case 0:
		goto aY
	default:
		goto S
	case 6:
		goto eQ
	}
B:
	Fn11322(m, ad)
	a = m.M
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aZ
	goto eL
eO:
	if bP == 0 {
		goto B
	}
	rG = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	a0 = rG
	hP = bP
eR:
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(a0+8))))
	switch rH {
	case 0:
		goto T
	default:
		goto S
	case 4:
		goto eS
	case 6:
		goto eT
	}
eU:
	goto B
T:
	hQ = hP - 1
	if hQ != 0 {
		a0 = a0 + hO
		hP = hQ
		goto eR
	}
	goto eU
eS:
	rL = *(*int32)(unsafe.Add(a, uint32(a0)))
	rM = Fn11304(m, aZ, rL, g)
	a = m.M
	rN = m.ExcPending
	if rN != 0 {
		goto a
	}
	goto T
eT:
	rI = *(*int32)(unsafe.Add(a, uint32(a0)))
	rJ = Fn11291(m, aZ, rI, g)
	a = m.M
	rK = m.ExcPending
	if rK != 0 {
		goto a
	}
	goto T
aY:
	hT = hR - 1
	if hT != 0 {
		a1 = a1 + hO
		hR = hT
		goto eP
	}
	goto B
eQ:
	bQ = *(*int32)(unsafe.Add(a, uint32(a1)))
	rQ = int32(*(*int8)(unsafe.Add(a, uint32(bQ)+16)))
	if rQ <= 57 {
		goto eV
	}
	hS = bQ
eW:
	rV = Fn11291(m, aZ, hS, g)
	a = m.M
	rW = m.ExcPending
	if rW != 0 {
		goto a
	}
	goto aY
eV:
	rR = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	a2 = 0
	rS = Fn11638(m, bQ+16, rR, a2, a2, a2, a2, a2)
	a = m.M
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
	if rS != 0 {
		goto S
	}
	rU = *(*int32)(unsafe.Add(a, uint32(a1)))
	hS = rU
	goto eW
dG:
	hV = -1
	goto dH
aN:
	if C == 0 {
		goto aZ
	}
	BI = *(*int64)(unsafe.Add(a, uint32(c)+16))
	BJ = int64(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	if BI^8314045561161672039|(BJ^115) != 0 {
		goto aZ
	}
	ss = m.G0
	aw = ss - 32
	m.G0 = aw
	h6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h6 == 0 {
		goto eX
	}
	if h6 == 1 {
		goto eY
	}
	bT = -1
U:
	m.G0 = aw + 32
	f = bT
	goto b
dq:
	hY = 16
	dm = 0
	if p == dm {
		dq = dm
		goto a0
	}
	dn = c + hY
	do = dl + hY
	hZ = p
eZ:
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	if h0 == h1 {
		goto e0
	}
	dq = h0 - h1
a0:
	if dq == 0 {
		goto aM
	}
	goto dr
e0:
	dp = 1
	h2 = hZ - dp
	if h2 != 0 {
		dn = dn + dp
		do = do + dp
		hZ = h2
		goto eZ
	}
	dq = dm
	goto a0
ds:
	sq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	sr = int32(*(*uint16)(unsafe.Add(a, uint32(c+20))))
	h5 = sq ^ 1702521203 | (sr ^ 26223)
	goto dt
aZ:
	if p != 16 {
		goto a1
	}
	BK = *(*int64)(unsafe.Add(a, uint32(c)+16))
	BL = *(*int64)(unsafe.Add(a, uint32(c+24)))
	if BK^7812726533012088167|(BL^8319100054834996325) != 0 {
		goto a1
	}
	sF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if sF != 0 {
		dx = -1
		goto a2
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[24]))
	du = *(*int32)(unsafe.Add(a, uint32(a5)+64))
	*(*int32)(unsafe.Add(a, uint32(a5)+64)) = du + 1
	dv = *(*int32)(unsafe.Add(a, _consts[28]))
	if uint32(du) < uint32(dv) {
		goto e1
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = dv << 2
	sH = *(*int32)(unsafe.Add(a, uint32(a5)+68))
	ie = Fn9491(m, sH, dv*112)
	a = m.M
	sI = m.ExcPending
	if sI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+68)) = ie
	ig = ie
e2:
	af = ig + du*28
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = 192
	*(*int64)(unsafe.Add(a, uint32(af)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(af)+12)) = 4294967295
	sJ = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = sJ
	dw = 0
	if l0 == dw {
		dx = dw
		goto a2
	}
	ih = *(*int32)(unsafe.Add(a, _consts[24]))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+44))
	*(*int32)(unsafe.Add(a, uint32(ih)+44)) = ii + 1
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = ii
	ij = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ij)
	*(*uint8)(unsafe.Add(a, uint32(af)+27)) = uint8(ij)
	sK = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = sK
	dx = dw
a2:
	f = dx
	goto b
e3:
	Fn9882(m)
	a = m.M
	sE = m.ExcPending
	if sE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eX:
	a4 = *(*int32)(unsafe.Add(a, _consts[24]))
	dr = *(*int32)(unsafe.Add(a, uint32(a4)+64))
	*(*int32)(unsafe.Add(a, uint32(a4)+64)) = dr + 1
	ds = *(*int32)(unsafe.Add(a, _consts[28]))
	if uint32(dr) < uint32(ds) {
		goto e4
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = ds << 2
	su = *(*int32)(unsafe.Add(a, uint32(a4)+68))
	h7 = Fn9491(m, su, ds*112)
	a = m.M
	sv = m.ExcPending
	if sv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+68)) = h7
	h8 = h7
e5:
	ae = h8 + dr*28
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = 191
	*(*int64)(unsafe.Add(a, uint32(ae)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(ae)+12)) = 4294967295
	sw = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = sw
	dt = 0
	if l0 == dt {
		bT = dt
		goto U
	}
	h9 = *(*int32)(unsafe.Add(a, _consts[24]))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+44))
	*(*int32)(unsafe.Add(a, uint32(h9)+44)) = ia + 1
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ia
	ib = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ib)
	*(*uint8)(unsafe.Add(a, uint32(ae)+27)) = uint8(ib)
	sx = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = sx
	bT = dt
	goto U
e4:
	st = *(*int32)(unsafe.Add(a, uint32(a4)+68))
	h8 = st
	goto e5
eY:
	sy = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(aw) <= uint32(sy) {
		goto e3
	}
	sz = *(*int32)(unsafe.Add(a, _consts[22]))
	ic = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn9910(m, aw+8, ic)
	a = m.M
	sA = m.ExcPending
	if sA != 0 {
		goto a
	}
	Fn9911(m, sz, aw+8, ic)
	a = m.M
	sB = m.ExcPending
	if sB != 0 {
		goto a
	}
	id = 0
	sC = Fn9906(m, l0, 191, aw+8, id)
	a = m.M
	sD = m.ExcPending
	if sD != 0 {
		goto a
	}
	bT = id
	goto U
a1:
	if D == 0 {
		goto a3
	}
	sL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	sM = *(*int32)(unsafe.Add(a, uint32(c+19)))
	if sL^1953785191|(sM^1701869940) != 0 {
		goto a3
	}
	sN = m.G0
	ax = sN - 32
	m.G0 = ax
	sO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if sO == 1 {
		goto e6
	}
	im = -1
e7:
	m.G0 = ax + 32
	f = im
	goto b
e1:
	sG = *(*int32)(unsafe.Add(a, uint32(a5)+68))
	ig = sG
	goto e2
a3:
	if p == 13 {
		goto e8
	}
	if L != 0 {
		goto e9
	}
	if p != 16 {
		goto C
	}
	BS = *(*int64)(unsafe.Add(a, uint32(c)+16))
	BT = *(*int64)(unsafe.Add(a, uint32(c+24)))
	if BS^7308039795269333601|(BT^8319401308488818553) != 0 {
		goto C
	}
	tE = m.G0
	E = tE - 48
	m.G0 = E
	tF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if tF == 2 {
		goto fa
	}
	iN = -1
fb:
	m.G0 = E + 48
	f = iN
	goto b
fc:
	Fn9882(m)
	a = m.M
	sV = m.ExcPending
	if sV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e6:
	sP = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(ax) <= uint32(sP) {
		goto fc
	}
	sQ = *(*int32)(unsafe.Add(a, _consts[22]))
	ik = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn9910(m, ax+8, ik)
	a = m.M
	sR = m.ExcPending
	if sR != 0 {
		goto a
	}
	Fn9911(m, sQ, ax+8, ik)
	a = m.M
	sS = m.ExcPending
	if sS != 0 {
		goto a
	}
	il = 0
	sT = Fn9906(m, l0, 193, ax+8, il)
	a = m.M
	sU = m.ExcPending
	if sU != 0 {
		goto a
	}
	im = il
	goto e7
C:
	if D == 0 {
		goto a4
	}
	tR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	tS = *(*int32)(unsafe.Add(a, uint32(c+19)))
	if tR^1769107571|(tS^1718906473) != 0 {
		goto a4
	}
	tT = Fn9943(m, l0, e)
	a = m.M
	tU = m.ExcPending
	if tU != 0 {
		goto a
	}
	f = tT
	goto b
e8:
	BM = *(*int64)(unsafe.Add(a, uint32(c)+16))
	in = c + 21
	BN = *(*int64)(unsafe.Add(a, uint32(in)))
	if BM^7887331678378423654|(BN^8315740999501313390) == 0 {
		goto fd
	}
	BO = *(*int64)(unsafe.Add(a, uint32(c)+16))
	BP = *(*int64)(unsafe.Add(a, uint32(in)))
	if BO^8387223540435154278|(BP^8315740999501768039) != 0 {
		goto C
	}
	iu = -1
	az = *(*int32)(unsafe.Add(a, _consts[24]))
	s3 = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if s3 == 0 {
		bV = iu
		goto V
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if s4 != 0 {
		bV = iu
		goto V
	}
	dB = *(*int32)(unsafe.Add(a, uint32(az)+64))
	*(*int32)(unsafe.Add(a, uint32(az)+64)) = dB + 1
	dC = *(*int32)(unsafe.Add(a, _consts[28]))
	if uint32(dB) < uint32(dC) {
		goto fe
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = dC << 2
	s6 = *(*int32)(unsafe.Add(a, uint32(az)+68))
	iv = Fn9491(m, s6, dC*112)
	a = m.M
	s7 = m.ExcPending
	if s7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(az)+68)) = iv
	iw = iv
ff:
	ah = iw + dB*28
	*(*int32)(unsafe.Add(a, uint32(ah)+24)) = 172
	*(*int64)(unsafe.Add(a, uint32(ah)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(ah)+12)) = 4294967295
	s8 = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = s8
	dD = 0
	if l0 == dD {
		bV = dD
		goto V
	}
	ix = *(*int32)(unsafe.Add(a, _consts[24]))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+44))
	*(*int32)(unsafe.Add(a, uint32(ix)+44)) = iy + 1
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = iy
	iz = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(iz)
	*(*uint8)(unsafe.Add(a, uint32(ah)+27)) = uint8(iz)
	s9 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s9
	bV = dD
V:
	f = bV
	goto b
fd:
	io = -1
	ay = *(*int32)(unsafe.Add(a, _consts[24]))
	sW = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if sW == 0 {
		bU = io
		goto W
	}
	sX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if sX != 0 {
		bU = io
		goto W
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ay)+64))
	*(*int32)(unsafe.Add(a, uint32(ay)+64)) = dy + 1
	dz = *(*int32)(unsafe.Add(a, _consts[28]))
	if uint32(dy) < uint32(dz) {
		goto fg
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = dz << 2
	sZ = *(*int32)(unsafe.Add(a, uint32(ay)+68))
	ip = Fn9491(m, sZ, dz*112)
	a = m.M
	s0 = m.ExcPending
	if s0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+68)) = ip
	iq = ip
fh:
	ag = iq + dy*28
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = 171
	*(*int64)(unsafe.Add(a, uint32(ag)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(ag)+12)) = 4294967295
	s1 = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = s1
	dA = 0
	if l0 == dA {
		bU = dA
		goto W
	}
	ir = *(*int32)(unsafe.Add(a, _consts[24]))
	is = *(*int32)(unsafe.Add(a, uint32(ir)+44))
	*(*int32)(unsafe.Add(a, uint32(ir)+44)) = is + 1
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = is
	it = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(it)
	*(*uint8)(unsafe.Add(a, uint32(ag)+27)) = uint8(it)
	s2 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s2
	bU = dA
W:
	f = bU
	goto b
fg:
	sY = *(*int32)(unsafe.Add(a, uint32(ay)+68))
	iq = sY
	goto fh
fe:
	s5 = *(*int32)(unsafe.Add(a, uint32(az)+68))
	iw = s5
	goto ff
e9:
	BQ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	BR = *(*int64)(unsafe.Add(a, uint32(c+19)))
	if BQ^7814694753348514401|(BR^7305798935038097761) != 0 {
		goto C
	}
	ta = m.G0
	ai = ta - 32
	m.G0 = ai
	aj = -1
	tb = *(*int32)(unsafe.Add(a, _consts[24]))
	tc = *(*int32)(unsafe.Add(a, uint32(tb)+8))
	if tc == 0 {
		s = aj
		goto f
	}
	td = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if td != 2 {
		s = aj
		goto f
	}
	dE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	te = int32(*(*uint16)(unsafe.Add(a, uint32(dE))))
	if te != 516 {
		s = aj
		goto f
	}
	bW = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	tf = int32(*(*uint16)(unsafe.Add(a, uint32(bW))))
	if tf != 64 {
		s = aj
		goto f
	}
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+16)))
	if tg != 6 {
		s = aj
		goto f
	}
	th = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	ti = int32(*(*uint16)(unsafe.Add(a, uint32(th))))
	if ti != 128 {
		s = aj
		goto f
	}
	tj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	tk = int32(*(*uint16)(unsafe.Add(a, uint32(tj))))
	if tk != 64 {
		s = aj
		goto f
	}
	tl = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	tm = int32(*(*uint16)(unsafe.Add(a, uint32(bW)+2)))
	tn = *(*int32)(unsafe.Add(a, _consts[32]))
	N = Fn9876(m, tl, tm, ai+31, 0, tn)
	a = m.M
	to = m.ExcPending
	if to != 0 {
		goto a
	}
	tp = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if tp != 13 {
		goto v
	}
	iA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	tq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	tr = *(*int32)(unsafe.Add(a, uint32(tq)+12))
	iB = N + 16
	iC = 8535529
	if iB == iC {
		goto fi
	}
	dF = iB
	dG = iC
	iD = 13
fj:
	ts = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(ts)+uint32(_consts[27]))))
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(tt)+uint32(_consts[27]))))
	if iE == iF {
		goto fk
	}
	dI = iE - iF
a5:
	if dI != 0 {
		goto v
	}
	tu = *(*int32)(unsafe.Add(a, uint32(tr)+8))
	if tu != 0 {
		goto v
	}
	tv = int32(*(*uint8)(unsafe.Add(a, uint32(iA)+16)))
	if tv != 4 {
		goto v
	}
	bX = 0
	iH = *(*int32)(unsafe.Add(a, uint32(iA)+8))
	if iH < bX {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = iH
	tw = 1
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(tw)
	tx = Fn9906(m, l0, 172, ai, 0)
	a = m.M
	ty = m.ExcPending
	if ty != 0 {
		goto a
	}
	tz = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if tz&64 != 0 {
		s = bX
		goto f
	}
	tA = *(*int32)(unsafe.Add(a, uint32(N)))
	iI = tA - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = iI
	if iI == 0 {
		iK = bX
		goto a6
	}
	s = bX
f:
	m.G0 = ai + 32
	f = s
	goto b
a6:
	Fn9443(m, N)
	a = m.M
	tD = m.ExcPending
	if tD != 0 {
		goto a
	}
	s = iK
	goto f
v:
	dJ = -1
	tB = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if tB&64 != 0 {
		s = dJ
		goto f
	}
	tC = *(*int32)(unsafe.Add(a, uint32(N)))
	iJ = tC - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = iJ
	if iJ != 0 {
		s = dJ
		goto f
	}
	iK = dJ
	goto a6
fi:
	dI = 0
	goto a5
fl:
	dI = 0
	goto a5
fk:
	dH = 1
	iG = iD - dH
	if iG != 0 {
		dF = dF + dH
		dG = dG + dH
		iD = iG
		goto fj
	}
	goto fl
a7:
	Fn9882(m)
	a = m.M
	tQ = m.ExcPending
	if tQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fa:
	tG = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(E) <= uint32(tG) {
		goto a7
	}
	tH = *(*int32)(unsafe.Add(a, _consts[22]))
	iL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn9910(m, E, iL)
	a = m.M
	tI = m.ExcPending
	if tI != 0 {
		goto a
	}
	Fn9911(m, tH, E, iL)
	a = m.M
	tJ = m.ExcPending
	if tJ != 0 {
		goto a
	}
	tK = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(E) <= uint32(tK) {
		goto a7
	}
	tL = *(*int32)(unsafe.Add(a, _consts[22]))
	iM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Fn9910(m, E+24, iM)
	a = m.M
	tM = m.ExcPending
	if tM != 0 {
		goto a
	}
	Fn9911(m, tL, E+24, iM)
	a = m.M
	tN = m.ExcPending
	if tN != 0 {
		goto a
	}
	tO = Fn9906(m, l0, 194, E, E+24)
	a = m.M
	tP = m.ExcPending
	if tP != 0 {
		goto a
	}
	iN = 0
	goto fb
a4:
	if p != 6 {
		goto a8
	}
	tV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	tW = int32(*(*uint16)(unsafe.Add(a, uint32(c+20))))
	if tV^1852404336|(tW^26228) != 0 {
		goto a8
	}
	tX = m.G0
	l = tX - 48
	m.G0 = l
	tY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if tY != 1 {
		goto a9
	}
	Fn9872(m, e+12)
	a = m.M
	tZ = m.ExcPending
	if tZ != 0 {
		goto a
	}
	iO = -1
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	t0 = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	if t0 != 64 {
		a6 = iO
		goto D
	}
	t1 = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+16)))
	if t1 != 6 {
		a6 = iO
		goto D
	}
	iP = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	t2 = *(*int32)(unsafe.Add(a, uint32(iP)+12))
	t3 = Fn28008(m, iP+16, 37, t2)
	a = m.M
	if t3 != 0 {
		goto a9
	}
	t4 = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(l) <= uint32(t4) {
		goto fm
	}
	t5 = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn9910(m, l+24, aA)
	a = m.M
	t6 = m.ExcPending
	if t6 != 0 {
		goto a
	}
	Fn9911(m, t5, l+24, aA)
	a = m.M
	t7 = m.ExcPending
	if t7 != 0 {
		goto a
	}
	dK = 0
	t8 = Fn9866(m, dK, 136, l+24, dK)
	a = m.M
	t9 = m.ExcPending
	if t9 != 0 {
		goto a
	}
	ua = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ua)
	ub = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	uc = *(*int32)(unsafe.Add(a, uint32(ub)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = uc
	a6 = dK
D:
	m.G0 = l + 48
	f = a6
	goto b
a8:
	dL = *(*int32)(unsafe.Add(a, uint32(hX)+52))
	if dL != c {
		goto fn
	}
fo:
	ut = m.G0
	aB = ut - 32
	m.G0 = aB
	uu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uu == 1 {
		goto fp
	}
	iZ = -1
fq:
	m.G0 = aB + 32
	f = iZ
	goto b
fm:
	Fn9882(m)
	a = m.M
	ur = m.ExcPending
	if ur != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	ud = Fn9943(m, l+24, e)
	a = m.M
	ue = m.ExcPending
	if ue != 0 {
		goto a
	}
	if ud != 0 {
		a6 = -1
		goto D
	}
	uf = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if uf != 1 {
		goto fr
	}
	iR = 0
	um = Fn9866(m, iR, 136, l+24, iR)
	a = m.M
	un = m.ExcPending
	if un != 0 {
		goto a
	}
	uo = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(uo)
	up = *(*int32)(unsafe.Add(a, uint32(l)+32))
	uq = *(*int32)(unsafe.Add(a, uint32(up)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = uq
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
fs:
	a6 = 0
	goto D
fr:
	ug = Fn9906(m, l, 167, l+24, 0)
	a = m.M
	uh = m.ExcPending
	if uh != 0 {
		goto a
	}
	iQ = 0
	ui = Fn9866(m, iQ, 136, l+24, iQ)
	a = m.M
	uj = m.ExcPending
	if uj != 0 {
		goto a
	}
	uk = Fn9906(m, l0, 121, l, 0)
	a = m.M
	ul = m.ExcPending
	if ul != 0 {
		goto a
	}
	goto fs
ba:
	if C == 0 {
		goto O
	}
	BU = *(*int64)(unsafe.Add(a, uint32(c)+16))
	BV = int64(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	if BU^7020372369071043169|(BV^112) != 0 {
		goto O
	}
	uC = m.G0
	d = uC - 224
	m.G0 = d
	bY = -1
	uD = *(*int32)(unsafe.Add(a, _consts[24]))
	uE = *(*int32)(unsafe.Add(a, uint32(uD)+4))
	if uE < 0 {
		y = bY
		goto h
	}
	uF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uF != 2 {
		y = bY
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i0 = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if base.B2i32(i0 != 770)&base.B2i32(i0 != 516) != 0 {
		y = bY
		goto h
	}
	uG = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if uG != 516 {
		goto ft
	}
	i1 = 12
fu:
	i2 = *(*int32)(unsafe.Add(a, uint32(i1+t)))
	uH = int32(*(*uint16)(unsafe.Add(a, uint32(i2))))
	if uH != 3 {
		y = bY
		goto h
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+16))
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+8))
	if i4 != 0 {
		goto fv
	}
fw:
	uK = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if uK != 770 {
		goto bb
	}
	dS = *(*int32)(unsafe.Add(a, uint32(t)+8))
	uL = int32(*(*uint16)(unsafe.Add(a, uint32(dS))))
	if uL != 64 {
		goto bc
	}
	uM = int32(*(*uint8)(unsafe.Add(a, uint32(dS)+16)))
	if uM != 6 {
		goto bc
	}
	aC = *(*int32)(unsafe.Add(a, uint32(dS)+8))
	jb = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	jc = *(*int32)(unsafe.Add(a, _consts[23]))
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+260))
	dT = *(*int32)(unsafe.Add(a, uint32(jd)+12))
	if jb == dT {
		goto fx
	}
	a7 = jb
	dU = jc
fy:
	jf = *(*int32)(unsafe.Add(a, uint32(dU)+264))
	uQ = *(*int32)(unsafe.Add(a, uint32(jf)+12))
	if uQ == a7 {
		goto fz
	}
	bZ = a7
	jh = dU
fA:
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+84))
	uU = *(*int32)(unsafe.Add(a, uint32(ji)+12))
	if uU != bZ {
		goto fB
	}
	jj = 16
	uV = Fn11678(m, aC+jj, bZ, ji+jj, bZ)
	a = m.M
	if uV != 0 {
		goto fC
	}
	jk = 3
fD:
	b0 = jk
X:
	if b0 == 0 {
		goto fE
	}
	u0 = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if u0 != 770 {
		goto bb
	}
bc:
	u1 = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(d) <= uint32(u1) {
		goto Y
	}
	u2 = *(*int32)(unsafe.Add(a, _consts[22]))
	jn = *(*int32)(unsafe.Add(a, uint32(t)+8))
	Fn9910(m, d+176, jn)
	a = m.M
	u3 = m.ExcPending
	if u3 != 0 {
		goto a
	}
	Fn9911(m, u2, d+176, jn)
	a = m.M
	u4 = m.ExcPending
	if u4 != 0 {
		goto a
	}
	BW = *(*int64)(unsafe.Add(a, uint32(d)+176))
	*(*int64)(unsafe.Add(a, uint32(d)+200)) = BW
	BX = *(*int64)(unsafe.Add(a, uint32(d)+184))
	*(*int64)(unsafe.Add(a, uint32(d)+208)) = BX
	BY = *(*int64)(unsafe.Add(a, uint32(d)+192))
	*(*int64)(unsafe.Add(a, uint32(d)+216)) = BY
	u5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+176)))
	if uint32((u5-1)&255) < 2 {
		goto Z
	}
	u6 = Fn9906(m, d+200, 31, d+176, 0)
	a = m.M
	u7 = m.ExcPending
	if u7 != 0 {
		goto a
	}
Z:
	jo = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	u9 = base.B2i32(jo != 516)
	aD = *(*int32)(unsafe.Add(a, uint32(t+u9<<2)+8))
	if jo != 516 {
		goto aa
	}
	va = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	if va != 64 {
		goto aa
	}
	vb = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+16)))
	if vb != 6 {
		goto aa
	}
	vc = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+176)) = uint8(vc)
bd:
	jq = *(*int32)(unsafe.Add(a, _consts[24]))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+44))
	*(*int32)(unsafe.Add(a, uint32(jq)+44)) = jr + 1
	vk = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+152)) = uint8(vk)
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = jr
	vl = Fn9667(m, d+152)
	a = m.M
	vm = m.ExcPending
	if vm != 0 {
		goto a
	}
	dV = Fn9938(m, t, vl)
	a = m.M
	vn = m.ExcPending
	if vn != 0 {
		goto a
	}
	if dV == 0 {
		goto ab
	}
	vo = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(d) <= uint32(vo) {
		goto Y
	}
	vp = *(*int32)(unsafe.Add(a, _consts[22]))
	js = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Fn9910(m, d+128, js)
	a = m.M
	vq = m.ExcPending
	if vq != 0 {
		goto a
	}
	Fn9911(m, vp, d+128, js)
	a = m.M
	vr = m.ExcPending
	if vr != 0 {
		goto a
	}
	vs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	if vs != 1 {
		goto ac
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+145)))
	vt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	if vt == 7 {
		goto fF
	}
	if jt&255 == 0 {
		goto ab
	}
	ju = *(*int32)(unsafe.Add(a, uint32(d)+136))
	vu = *(*int32)(unsafe.Add(a, uint32(ju)))
	jv = vu - 1
	*(*int32)(unsafe.Add(a, uint32(ju))) = jv
	if jv != 0 {
		goto ab
	}
	vv = *(*int32)(unsafe.Add(a, uint32(d)+136))
	Fn11804(m, vv)
	a = m.M
	vw = m.ExcPending
	if vw != 0 {
		goto a
	}
ab:
	b1 = -1
	jw = *(*int32)(unsafe.Add(a, _consts[24]))
	vx = *(*int32)(unsafe.Add(a, uint32(jw)+44))
	jx = 1
	*(*int32)(unsafe.Add(a, uint32(jw)+44)) = vx - jx
	vy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+176)))
	if vy != jx {
		goto ad
	}
	vz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+193)))
	if vz == 0 {
		goto ad
	}
	dW = *(*int32)(unsafe.Add(a, uint32(d)+184))
	vA = *(*int32)(unsafe.Add(a, uint32(dW)))
	jy = vA - 1
	*(*int32)(unsafe.Add(a, uint32(dW))) = jy
	if jy != 0 {
		goto ad
	}
	Fn11804(m, dW)
	a = m.M
	vB = m.ExcPending
	if vB != 0 {
		goto a
	}
ad:
	vC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+200)))
	if vC != 1 {
		y = b1
		goto h
	}
	vD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+217)))
	if vD == 0 {
		y = b1
		goto h
	}
	dX = *(*int32)(unsafe.Add(a, uint32(d)+208))
	vE = *(*int32)(unsafe.Add(a, uint32(dX)))
	jz = vE - 1
	*(*int32)(unsafe.Add(a, uint32(dX))) = jz
	if jz != 0 {
		y = b1
		goto h
	}
	Fn11804(m, dX)
	a = m.M
	vF = m.ExcPending
	if vF != 0 {
		goto a
	}
	y = b1
h:
	m.G0 = d + 224
	f = y
	goto b
fn:
	us = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	if p != us {
		goto ba
	}
	iS = 16
	dM = 0
	if p == dM {
		dQ = dM
		goto be
	}
	dN = c + iS
	dO = dL + iS
	iT = p
fG:
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	if iU == iV {
		goto fH
	}
	dQ = iU - iV
be:
	if dQ != 0 {
		goto ba
	}
	goto fo
fH:
	dP = 1
	iW = iT - dP
	if iW != 0 {
		dN = dN + dP
		dO = dO + dP
		iT = iW
		goto fG
	}
	dQ = dM
	goto be
fI:
	Fn9882(m)
	a = m.M
	uB = m.ExcPending
	if uB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fp:
	uv = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(aB) <= uint32(uv) {
		goto fI
	}
	uw = *(*int32)(unsafe.Add(a, _consts[22]))
	iX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn9910(m, aB+8, iX)
	a = m.M
	ux = m.ExcPending
	if ux != 0 {
		goto a
	}
	Fn9911(m, uw, aB+8, iX)
	a = m.M
	uy = m.ExcPending
	if uy != 0 {
		goto a
	}
	iY = 0
	uz = Fn9906(m, l0, 110, aB+8, iY)
	a = m.M
	uA = m.ExcPending
	if uA != 0 {
		goto a
	}
	iZ = iY
	goto fq
Y:
	Fn9882(m)
	a = m.M
	w9 = m.ExcPending
	if w9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ft:
	i1 = 16
	goto fu
fJ:
	y = -1
	goto h
fv:
	dR = i3 + 12
	i5 = i4
fK:
	i6 = *(*int32)(unsafe.Add(a, uint32(dR)))
	i7 = int32(*(*uint16)(unsafe.Add(a, uint32(i6))))
	if i7 == 549 {
		goto fL
	}
	i8 = i7
fM:
	i9 = i8 & 65535
	if base.B2i32(i9 != 64)&base.B2i32(i9 != 4) != 0 {
		goto fJ
	}
	ja = i5 - 1
	if ja != 0 {
		dR = dR + 4
		i5 = ja
		goto fK
	}
	goto fw
fL:
	uI = *(*int32)(unsafe.Add(a, uint32(i6)+12))
	uJ = int32(*(*uint16)(unsafe.Add(a, uint32(uI))))
	i8 = uJ
	goto fM
bb:
	u8 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+200)) = uint8(u8)
	goto Z
fx:
	je = 16
	uN = Fn11678(m, aC+je, dT, jd+je, dT)
	a = m.M
	if uN != 0 {
		uO = *(*int32)(unsafe.Add(a, _consts[23]))
		uP = *(*int32)(unsafe.Add(a, uint32(aC)+12))
		a7 = uP
		dU = uO
		goto fy
	}
	b0 = 1
	goto X
fz:
	jg = 16
	uR = Fn11678(m, aC+jg, a7, jf+jg, a7)
	a = m.M
	if uR != 0 {
		uS = *(*int32)(unsafe.Add(a, _consts[23]))
		uT = *(*int32)(unsafe.Add(a, uint32(aC)+12))
		bZ = uT
		jh = uS
		goto fA
	}
	b0 = 2
	goto X
fB:
	b0 = 0
	goto X
fC:
	jk = 0
	goto fD
fE:
	uW = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+200)) = uint8(uW)
	uX = *(*int32)(unsafe.Add(a, uint32(t)+8))
	jl = Fn9878(m, uX)
	a = m.M
	uY = m.ExcPending
	if uY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = jl
	uZ = *(*int32)(unsafe.Add(a, uint32(jl)+4))
	if uZ&64 != 0 {
		goto fN
	}
	jm = 262
fO:
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = jm
	goto Z
fN:
	jm = 6
	goto fO
aa:
	vd = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(d) <= uint32(vd) {
		goto Y
	}
	ve = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn9910(m, d+152, aD)
	a = m.M
	vf = m.ExcPending
	if vf != 0 {
		goto a
	}
	Fn9911(m, ve, d+152, aD)
	a = m.M
	vg = m.ExcPending
	if vg != 0 {
		goto a
	}
	vh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+152)))
	jp = 1
	if uint32((vh-jp)&255) <= uint32(jp) {
		goto fP
	}
	vi = Fn9906(m, d+176, 31, d+152, 0)
	a = m.M
	vj = m.ExcPending
	if vj != 0 {
		goto a
	}
	goto bd
fP:
	BZ = *(*int64)(unsafe.Add(a, uint32(d)+168))
	*(*int64)(unsafe.Add(a, uint32(d)+192)) = BZ
	B0 = *(*int64)(unsafe.Add(a, uint32(d)+160))
	*(*int64)(unsafe.Add(a, uint32(d)+184)) = B0
	B1 = *(*int64)(unsafe.Add(a, uint32(d)+152))
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = B1
	goto bd
ac:
	vH = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+104)) = uint8(vH)
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = c
	vI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if vI&64 != 0 {
		goto fQ
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = vJ + 1
	jB = 262
fR:
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = jB
	dY = Fn9866(m, 0, 211, d+104, d+128)
	a = m.M
	vK = m.ExcPending
	if vK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dY)+16)) = 131079
	*(*int32)(unsafe.Add(a, uint32(dY)+20)) = ox
	jC = *(*int32)(unsafe.Add(a, _consts[34]))
	jD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if jD == 0 {
		goto fS
	}
	dZ = jD
fT:
	d0 = *(*int32)(unsafe.Add(a, uint32(jC)+16))
	vN = *(*int32)(unsafe.Add(a, uint32(jC)+12))
	jE = *(*int32)(unsafe.Add(a, uint32(d0+(vN|dZ)<<2)))
	if jE == -1 {
		goto fU
	}
	d1 = jE + d0
	jF = *(*int32)(unsafe.Add(a, uint32(d1)+20))
	if jF == c {
		d3 = d1
		goto bf
	}
	b2 = d1
	b3 = jF
fV:
	vO = *(*int32)(unsafe.Add(a, uint32(b2)+16))
	if vO != dZ {
		goto ae
	}
	if b3 == 0 {
		goto ae
	}
	jG = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	vP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if jG != vP {
		goto ae
	}
	vQ = Fn28009(m, b3+16, c+16, jG)
	a = m.M
	if vQ == 0 {
		d3 = b2
		goto bf
	}
ae:
	jH = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if jH == -1 {
		goto fW
	}
	d2 = jH + d0
	jI = *(*int32)(unsafe.Add(a, uint32(d2)+20))
	if jI != c {
		b2 = d2
		b3 = jI
		goto fV
	}
	d3 = d2
bf:
	d4 = d3
bg:
	vR = 25637644
	vS = *(*int32)(unsafe.Add(a, _consts[24]))
	vT = *(*int32)(unsafe.Add(a, uint32(vS)+124))
	vU = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	vV = *(*int32)(unsafe.Add(a, _consts[34]))
	vW = *(*int32)(unsafe.Add(a, uint32(vV)+16))
	vX = base.I32_div_s(d4-vW, int32(24))
	*(*int32)(unsafe.Add(a, uint32(vT+vU<<4)+12)) = vX
	a8 = *(*int32)(unsafe.Add(a, _consts[24]))
	d5 = *(*int32)(unsafe.Add(a, uint32(a8)+64))
	*(*int32)(unsafe.Add(a, uint32(a8)+64)) = d5 + 1
	d6 = *(*int32)(unsafe.Add(a, _consts[28]))
	if uint32(d5) < uint32(d6) {
		goto fX
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = d6 << 2
	vZ = *(*int32)(unsafe.Add(a, uint32(a8)+68))
	jJ = Fn9491(m, vZ, d6*112)
	a = m.M
	v0 = m.ExcPending
	if v0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a8)+68)) = jJ
	jK = jJ
fY:
	ak = jK + d5*28
	*(*int32)(unsafe.Add(a, uint32(ak)+24)) = 71
	*(*int64)(unsafe.Add(a, uint32(ak)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(ak)+12)) = 4294967295
	v1 = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = v1
	if l0 != 0 {
		goto fZ
	}
f0:
	v3 = *(*int32)(unsafe.Add(a, _consts[24]))
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)+64))
	jO = 0
	v5 = Fn9866(m, d+56, 77, d+128, jO)
	a = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		goto a
	}
	v7 = 25637744
	v8 = *(*int32)(unsafe.Add(a, _consts[42]))
	v9 = 25637748
	jP = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[42])) = jP
	jQ = jP + 1
	*(*int32)(unsafe.Add(a, _consts[43])) = jQ
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	wa = 25637752
	wb = *(*int32)(unsafe.Add(a, _consts[44]))
	jR = Fn9491(m, wb, jQ*20)
	a = m.M
	wc = m.ExcPending
	if wc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = jR
	wd = *(*int32)(unsafe.Add(a, _consts[43]))
	jS = 20
	d7 = jR + wd*jS
	we = 0
	*(*uint8)(unsafe.Add(a, uint32(d7-4))) = uint8(we)
	*(*int32)(unsafe.Add(a, uint32(d7-8))) = v8
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if jT&6 != 0 {
		goto f1
	}
	jU = jO
	jV = -1
f2:
	*(*int32)(unsafe.Add(a, uint32(d7-jS))) = jV
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(jU)
	wi = Fn11755(m, 25637616, d+8)
	a = m.M
	wj = m.ExcPending
	if wj != 0 {
		goto a
	}
	wk = *(*int32)(unsafe.Add(a, _consts[24]))
	d8 = *(*int32)(unsafe.Add(a, uint32(wk)+64))
	wl = Fn9906(m, d+80, 78, d+56, d+152)
	a = m.M
	wm = m.ExcPending
	if wm != 0 {
		goto a
	}
	wn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+176)))
	switch wn {
	case 0:
		aE = aD
		goto bh
	case 1:
		goto f3
	default:
	}
	wq = Fn9906(m, d+8, 167, d+176, 0)
	a = m.M
	wr = m.ExcPending
	if wr != 0 {
		goto a
	}
	ws = Fn9667(m, d+8)
	a = m.M
	wt = m.ExcPending
	if wt != 0 {
		goto a
	}
	aE = ws
bh:
	jW = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if jW != 770 {
		goto f4
	}
	wx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+200)))
	if wx == 1 {
		goto f5
	}
	wA = Fn9906(m, d+8, 167, d+200, 0)
	a = m.M
	wB = m.ExcPending
	if wB != 0 {
		goto a
	}
	wC = Fn9667(m, d+8)
	a = m.M
	wD = m.ExcPending
	if wD != 0 {
		goto a
	}
	d9 = wC
f6:
	wE = Fn9676(m, 770, d9, aE, dV)
	a = m.M
	wF = m.ExcPending
	if wF != 0 {
		goto a
	}
	Fn9894(m, d+32, wE)
	a = m.M
	wG = m.ExcPending
	if wG != 0 {
		goto a
	}
	Fn9690(m, d9)
	a = m.M
	wH = m.ExcPending
	if wH != 0 {
		goto a
	}
bi:
	if aD != aE {
		goto f7
	}
f8:
	jX = Fn9866(m, 0, 72, d+32, d+80)
	a = m.M
	wJ = m.ExcPending
	if wJ != 0 {
		goto a
	}
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(jX)+27)) = uint8(jY)
	jZ = l0 + 8
	if jY == 1 {
		goto f9
	}
	wM = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j0 = wM
ga:
	*(*int32)(unsafe.Add(a, uint32(jX)+12)) = j0
	a9 = *(*int32)(unsafe.Add(a, _consts[24]))
	ea = *(*int32)(unsafe.Add(a, uint32(a9)+64))
	*(*int32)(unsafe.Add(a, uint32(a9)+64)) = ea + 1
	eb = *(*int32)(unsafe.Add(a, _consts[28]))
	if uint32(ea) < uint32(eb) {
		goto gb
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = eb << 2
	wO = *(*int32)(unsafe.Add(a, uint32(a9)+68))
	j1 = Fn9491(m, wO, eb*112)
	a = m.M
	wP = m.ExcPending
	if wP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+68)) = j1
	j2 = j1
gc:
	ec = 28
	ba = j2 + ea*ec
	*(*int32)(unsafe.Add(a, uint32(ba)+24)) = 42
	*(*int64)(unsafe.Add(a, uint32(ba)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(ba)+12)) = 4294967295
	wQ = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = d8
	*(*int32)(unsafe.Add(a, uint32(ba)+20)) = wQ
	wR = 25637644
	j3 = *(*int32)(unsafe.Add(a, _consts[24]))
	wS = *(*int32)(unsafe.Add(a, uint32(j3)+68))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+64))
	*(*int32)(unsafe.Add(a, uint32(wS+v4*ec)+8)) = j4
	j5 = *(*int32)(unsafe.Add(a, _consts[24]))
	wT = *(*int32)(unsafe.Add(a, uint32(j5)+68))
	*(*int32)(unsafe.Add(a, uint32(wT+d8*ec)+16)) = j4
	wU = *(*int32)(unsafe.Add(a, _consts[44]))
	wV = 25637744
	wW = *(*int32)(unsafe.Add(a, _consts[42]))
	ed = wU + wW*20
	wX = *(*int32)(unsafe.Add(a, uint32(j5)+64))
	*(*int32)(unsafe.Add(a, uint32(ed)+8)) = wX
	*(*int32)(unsafe.Add(a, uint32(ed)+4)) = d8
	wY = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	*(*int32)(unsafe.Add(a, _consts[42])) = wY
	wZ = 25637616
	w0 = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = w0 - 1
	b4 = 0
	w1 = Fn9866(m, b4, 127, d+56, b4)
	a = m.M
	w2 = m.ExcPending
	if w2 != 0 {
		goto a
	}
	w3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+176)))
	if 2 <= uint32(w3) {
		goto gd
	}
ge:
	w6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+200)))
	if uint32(w6) < 2 {
		y = b4
		goto h
	}
	j7 = 0
	w7 = Fn9866(m, j7, 70, d+200, j7)
	a = m.M
	w8 = m.ExcPending
	if w8 != 0 {
		goto a
	}
	y = b4
	goto h
fF:
	if jt&255 == 0 {
		goto ac
	}
	jA = *(*int32)(unsafe.Add(a, uint32(d)+136))
	vG = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = vG + 1
	goto ac
fQ:
	jB = 6
	goto fR
fS:
	vL = Fn11774(m, c)
	a = m.M
	vM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dZ = vM
	goto fT
fU:
	d4 = 0
	goto bg
fW:
	d4 = 0
	goto bg
fX:
	vY = *(*int32)(unsafe.Add(a, uint32(a8)+68))
	jK = vY
	goto fY
fZ:
	jL = *(*int32)(unsafe.Add(a, _consts[24]))
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+44))
	*(*int32)(unsafe.Add(a, uint32(jL)+44)) = jM + 1
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = jM
	jN = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(jN)
	*(*uint8)(unsafe.Add(a, uint32(ak)+27)) = uint8(jN)
	v2 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v2
	goto f0
f1:
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(jT)
	wf = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = wf
	wg = *(*int32)(unsafe.Add(a, _consts[24]))
	wh = *(*int32)(unsafe.Add(a, uint32(wg)+64))
	jU = 127
	jV = wh
	goto f2
f3:
	wo = Fn9667(m, d+176)
	a = m.M
	wp = m.ExcPending
	if wp != 0 {
		goto a
	}
	aE = wo
	goto bh
f4:
	if jW != 516 {
		goto bi
	}
	wu = Fn9673(m, 516, aE, dV)
	a = m.M
	wv = m.ExcPending
	if wv != 0 {
		goto a
	}
	Fn9894(m, d+32, wu)
	a = m.M
	ww = m.ExcPending
	if ww != 0 {
		goto a
	}
	goto bi
f5:
	wy = Fn9667(m, d+200)
	a = m.M
	wz = m.ExcPending
	if wz != 0 {
		goto a
	}
	d9 = wy
	goto f6
f7:
	Fn9690(m, aE)
	a = m.M
	wI = m.ExcPending
	if wI != 0 {
		goto a
	}
	goto f8
f9:
	wK = Fn9891(m, jZ)
	a = m.M
	wL = m.ExcPending
	if wL != 0 {
		goto a
	}
	j0 = wK
	goto ga
gb:
	wN = *(*int32)(unsafe.Add(a, uint32(a9)+68))
	j2 = wN
	goto gc
gd:
	j6 = 0
	w4 = Fn9866(m, j6, 70, d+176, j6)
	a = m.M
	w5 = m.ExcPending
	if w5 != 0 {
		goto a
	}
	goto ge
gf:
	u = A
	goto e
P:
	ke = b6 + 8
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	if kf != 0 {
		b6 = ke
		j9 = kf
		goto dy
	}
	goto gf
dz:
	xd = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if xd&16384 != 0 {
		goto P
	}
	goto dA
dC:
	kd = -1
	goto dD
du:
	kh = 6
	goto dv
dw:
	xo = *(*int32)(unsafe.Add(a, _consts[24]))
	xp = *(*int32)(unsafe.Add(a, uint32(xo)+124))
	xq = *(*int32)(unsafe.Add(a, uint32(ki)+8))
	xr = *(*int32)(unsafe.Add(a, _consts[34]))
	xs = *(*int32)(unsafe.Add(a, uint32(xr)+16))
	xt = base.I32_div_s(aQ-xs, int32(24))
	*(*int32)(unsafe.Add(a, uint32(xp+xq<<4)+12)) = xt
	goto dx
cm:
	xy = int32(*(*uint8)(unsafe.Add(a, uint32(W)+2)))
	if xy&1 == 0 {
		goto cl
	}
	goto cn
co:
	xE = Fn9906(m, b+72, 31, b+96, 0)
	a = m.M
	xF = m.ExcPending
	if xF != 0 {
		goto a
	}
	goto cp
cq:
	eh = *(*int32)(unsafe.Add(a, uint32(W)+8))
	xI = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	switch xI - 768 {
	case 0:
		goto gg
	case 1:
		goto gh
	case 2:
		goto gi
	default:
	}
	xJ = Fn9673(m, 516, eh, b7)
	a = m.M
	xK = m.ExcPending
	if xK != 0 {
		goto a
	}
	bc = xJ
	goto H
gh:
	base.Wasm_trap_unreachable()
	for {
	}
gg:
	xO = *(*int32)(unsafe.Add(a, uint32(W)+12))
	xP = Fn9676(m, 768, eh, xO, b7)
	a = m.M
	xQ = m.ExcPending
	if xQ != 0 {
		goto a
	}
	bc = xP
	goto H
gi:
	xL = *(*int32)(unsafe.Add(a, uint32(W)+12))
	xM = Fn9676(m, 770, eh, xL, b7)
	a = m.M
	xN = m.ExcPending
	if xN != 0 {
		goto a
	}
	bc = xM
	goto H
cr:
	xZ = *(*int32)(unsafe.Add(a, uint32(bd)+68))
	ko = xZ
	goto cs
ct:
	x3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	if x3 != 0 {
		goto gj
	}
gk:
	kr = 1
	*(*uint8)(unsafe.Add(a, uint32(al)+25)) = uint8(kr)
	be = *(*int32)(unsafe.Add(a, _consts[24]))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+116))
	*(*int32)(unsafe.Add(a, uint32(be)+116)) = bf + kr
	ek = *(*int32)(unsafe.Add(a, _consts[38]))
	if uint32(bf) < uint32(ek) {
		goto ck
	}
	ks = ek
	kt = ek << 4
gl:
	ku = kt + 256
	el = ks + 16
	if uint32(el) <= uint32(bf) {
		ks = el
		kt = ku
		goto gl
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = el
	x5 = *(*int32)(unsafe.Add(a, uint32(be)+124))
	kv = Fn9491(m, x5, ku)
	a = m.M
	x6 = m.ExcPending
	if x6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(be)+124)) = kv
	kx = kv
	goto aA
gj:
	kq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	x4 = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = x4 + 1
	goto gk
bj:
	z6 = *(*int32)(unsafe.Add(a, _consts[29]))
	lZ = m.T0[z6].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	z7 = m.ExcPending
	if z7 != 0 {
		goto a
	}
	z8 = *(*int32)(unsafe.Add(a, uint32(lZ)+4))
	e9 = lY + bk<<4
	*(*int32)(unsafe.Add(a, uint32(e9)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e9))) = lZ
	if (yV|z8)&64 != 0 {
		goto gm
	}
	l4 = 262
gn:
	*(*int32)(unsafe.Add(a, uint32(e9)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bk
	z9 = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	if z9&65534 == 64 {
		goto gp
	}
	l5 = 4
gq:
	Aa = *(*int32)(unsafe.Add(a, uint32(aF+l5)))
	Ab = Fn9937(m, l0, kG, 0, Aa, 0)
	a = m.M
	Ac = m.ExcPending
	if Ac != 0 {
		goto a
	}
	G = 0
	H = b
	goto i
b7:
	Fn11874(m, 64, 8758102, 0)
	a = m.M
	z5 = m.ExcPending
	if z5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gr:
	z4 = *(*int32)(unsafe.Add(a, uint32(bj)+124))
	lY = z4
	goto bj
gs:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	if k0 != 0 {
		goto gt
	}
	lX = 8486279
gu:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lX
	Fn11874(m, 64, 9234354, b+16)
	a = m.M
	z3 = m.ExcPending
	if z3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	Fn11874(m, 64, 9234944, b+32)
	a = m.M
	z2 = m.ExcPending
	if z2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gv:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	Fn11874(m, 64, 8721275, b)
	a = m.M
	z1 = m.ExcPending
	if z1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gw:
	Fn11874(m, 64, 8712806, 0)
	a = m.M
	z0 = m.ExcPending
	if z0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gx:
	Fn11874(m, 64, 8777374, 0)
	a = m.M
	zZ = m.ExcPending
	if zZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	kF = 1
	goto b3
b4:
	yB = *(*int32)(unsafe.Add(a, _consts[26]))
	if yB == 0 {
		goto gx
	}
	kG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	yC = int32(*(*uint16)(unsafe.Add(a, uint32(kG))))
	if yC == 3 {
		goto gw
	}
	kH = *(*int32)(unsafe.Add(a, uint32(O)+12))
	kI = kH + 8
	yD = int32(*(*uint8)(unsafe.Add(a, uint32(kH)+16)))
	if yD == 6 {
		goto gy
	}
	yG = Fn11655(m, kI)
	a = m.M
	yH = m.ExcPending
	if yH != 0 {
		goto a
	}
	P = yG
bl:
	kJ = -1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	yI = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	if yI != 3 {
		bh = kJ
		goto af
	}
	ca = aG + 16
	kK = 8486279
	if ca == kK {
		goto gz
	}
	ep = ca
	eq = kK
	kL = 3
gA:
	yJ = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(yJ)+uint32(_consts[27]))))
	yK = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(yK)+uint32(_consts[27]))))
	if kM == kN {
		goto gB
	}
	es = kM - kN
bm:
	if es == 0 {
		goto gC
	}
	yL = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	if yL != 3 {
		bh = kJ
		goto af
	}
	kP = 8483396
	if ca == kP {
		goto gD
	}
	et = ca
	eu = kP
	kQ = 3
gE:
	yM = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(yM)+uint32(_consts[27]))))
	yN = int32(*(*uint8)(unsafe.Add(a, uint32(eu))))
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(yN)+uint32(_consts[27]))))
	if kR == kS {
		goto gF
	}
	ew = kR - kS
bn:
	if ew != 0 {
		goto gG
	}
	kU = 1
gH:
	bh = kU
af:
	kV = *(*int32)(unsafe.Add(a, _consts[46]))
	if kV == 0 {
		goto gv
	}
	yO = Fn9858(m, kV, b+48, b+124, 0)
	a = m.M
	yP = m.ExcPending
	if yP != 0 {
		goto a
	}
	yQ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ey = Fn28022(m, ex)
	a = m.M
	if yQ != ey {
		goto bk
	}
	ez = 0
	if ey == ez {
		eD = ez
		goto bo
	}
	eA = P + 16
	eB = ex
	kW = ey
gI:
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(eB))))
	if kX == kY {
		goto gJ
	}
	eD = kX - kY
bo:
	if eD != 0 {
		goto bk
	}
	k0 = *(*int32)(unsafe.Add(a, _consts[47]))
	if bh != k0 {
		goto gs
	}
	bi = *(*int32)(unsafe.Add(a, _consts[24]))
	eE = *(*int32)(unsafe.Add(a, uint32(bi)+64))
	*(*int32)(unsafe.Add(a, uint32(bi)+64)) = eE + 1
	eF = *(*int32)(unsafe.Add(a, _consts[28]))
	if uint32(eE) < uint32(eF) {
		goto gK
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = eF << 2
	yS = *(*int32)(unsafe.Add(a, uint32(bi)+68))
	k1 = Fn9491(m, yS, eF*112)
	a = m.M
	yT = m.ExcPending
	if yT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bi)+68)) = k1
	k2 = k1
gL:
	aH = k2 + eE*28
	*(*int64)(unsafe.Add(a, uint32(aH)+12)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(aH)+24)) = 465
	*(*int64)(unsafe.Add(a, uint32(aH)+4)) = -1
	yU = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(aH)+20)) = yU
	yV = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bj = *(*int32)(unsafe.Add(a, _consts[24]))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+116))
	*(*int32)(unsafe.Add(a, uint32(bj)+116)) = bk + 1
	eG = *(*int32)(unsafe.Add(a, _consts[38]))
	if uint32(bk) < uint32(eG) {
		goto gr
	}
	k3 = eG
	k4 = eG << 4
gM:
	k5 = k4 + 256
	eH = k3 + 16
	if uint32(eH) <= uint32(bk) {
		k3 = eH
		k4 = k5
		goto gM
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = eH
	yW = *(*int32)(unsafe.Add(a, uint32(bj)+124))
	k6 = Fn9491(m, yW, k5)
	a = m.M
	yX = m.ExcPending
	if yX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bj)+124)) = k6
	lY = k6
	goto bj
gy:
	bg = *(*int32)(unsafe.Add(a, uint32(kI)))
	yE = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+4)))
	if yE&64 != 0 {
		P = bg
		goto bl
	}
	yF = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = yF + 1
	P = bg
	goto bl
gz:
	es = 0
	goto bm
gN:
	es = 0
	goto bm
gB:
	er = 1
	kO = kL - er
	if kO != 0 {
		ep = ep + er
		eq = eq + er
		kL = kO
		goto gA
	}
	goto gN
gC:
	bh = 0
	goto af
gD:
	ew = 0
	goto bn
gO:
	ew = 0
	goto bn
gF:
	ev = 1
	kT = kQ - ev
	if kT != 0 {
		et = et + ev
		eu = eu + ev
		kQ = kT
		goto gE
	}
	goto gO
gG:
	kU = -1
	goto gH
gJ:
	eC = 1
	kZ = kW - eC
	if kZ != 0 {
		eA = eA + eC
		eB = eB + eC
		kW = kZ
		goto gI
	}
	eD = ez
	goto bo
gK:
	yR = *(*int32)(unsafe.Add(a, uint32(bi)+68))
	k2 = yR
	goto gL
b5:
	yY = int32(*(*uint16)(unsafe.Add(a, uint32(O)+2)))
	yZ = yY | 32768
	*(*uint16)(unsafe.Add(a, uint32(O)+2)) = uint16(yZ)
	goto b6
b8:
	eL = 0
	goto ax
gP:
	eL = 0
	goto ax
ca:
	eK = 1
	le = lb - eK
	if le != 0 {
		eI = eI + eK
		eJ = eJ + eK
		lb = le
		goto b9
	}
	goto gP
cb:
	y9 = *(*int32)(unsafe.Add(a, uint32(bl)+68))
	lg = y9
	goto cc
cd:
	ze = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+25)) = uint8(ze)
	zf = *(*int32)(unsafe.Add(a, uint32(b)+104))
	zg = Fn9923(m, zf)
	a = m.M
	zh = m.ExcPending
	if zh != 0 {
		goto a
	}
	li = zg
	goto ce
cf:
	zj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+25)))
	if zj == 1 {
		goto gQ
	}
gR:
	*(*uint8)(unsafe.Add(a, uint32(h)+26)) = uint8(lj)
	zk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = zk
	v = 0
	goto d
gQ:
	lk = *(*int32)(unsafe.Add(a, _consts[24]))
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+56))
	*(*int32)(unsafe.Add(a, uint32(lk)+56)) = ll + 4
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ll
	goto gR
E:
	lI = cf + 44
	zL = *(*int32)(unsafe.Add(a, uint32(cg)+124))
	zM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	an = *(*int32)(unsafe.Add(a, uint32(zL+zM<<4)+16))
	lJ = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if lJ == 0 {
		goto gS
	}
	e0 = lJ
gT:
	e1 = *(*int32)(unsafe.Add(a, uint32(lI)+16))
	zP = *(*int32)(unsafe.Add(a, uint32(lI)+12))
	lK = *(*int32)(unsafe.Add(a, uint32(e1+(zP|e0)<<2)))
	if lK == -1 {
		goto gU
	}
	e2 = lK + e1
	lL = *(*int32)(unsafe.Add(a, uint32(e2)+20))
	if lL == an {
		e4 = e2
		goto bp
	}
	ch = e2
	ci = lL
gV:
	zQ = *(*int32)(unsafe.Add(a, uint32(ch)+16))
	if zQ != e0 {
		goto ag
	}
	if ci == 0 {
		goto ag
	}
	lM = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	zR = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if lM != zR {
		goto ag
	}
	zS = Fn28009(m, ci+16, an+16, lM)
	a = m.M
	if zS == 0 {
		e4 = ch
		goto bp
	}
ag:
	lN = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	if lN == -1 {
		goto gW
	}
	e3 = lN + e1
	lO = *(*int32)(unsafe.Add(a, uint32(e3)+20))
	if lO != an {
		ch = e3
		ci = lO
		goto gV
	}
	e4 = e3
bp:
	cj = e4
bq:
	if cj == 0 {
		aJ = k
		goto w
	}
	bn = *(*int32)(unsafe.Add(a, uint32(cj)))
	lP = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if lP&1 != 0 {
		goto br
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	aI = *(*int32)(unsafe.Add(a, _consts[26]))
	if lQ == aI {
		goto br
	}
	if lP&4 != 0 {
		aJ = k
		goto w
	}
	zT = int32(*(*uint8)(unsafe.Add(a, uint32(lQ)+16)))
	if zT&8 == 0 {
		aJ = k
		goto w
	}
	if aI != 0 {
		goto gX
	}
gY:
	lR = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	if lR != 0 {
		goto gZ
	}
	lS = bn
g0:
	e5 = *(*int32)(unsafe.Add(a, uint32(lS)+12))
	if e5 != 0 {
		goto g1
	}
g2:
	if aI == 0 {
		goto g3
	}
	e7 = aI
g4:
	lU = base.B2i32(e5 == e7)
	if lU == 0 {
		goto g5
	}
g6:
	e8 = lU
bs:
	if e8 == 0 {
		aJ = k
		goto w
	}
br:
	aJ = bn
w:
	v = aJ
	goto d
bt:
	lH = *(*int32)(unsafe.Add(a, _consts[26]))
	if lH == 0 {
		v = k
		goto d
	}
	zK = *(*int32)(unsafe.Add(a, _consts[24]))
	cf = lH
	cg = zK
	goto E
cg:
	zG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if zG&15 != 1 {
		v = k
		goto d
	}
	eX = 0
	eY = *(*int32)(unsafe.Add(a, _consts[24]))
	if eY == eX {
		eZ = eX
		goto bu
	}
	zH = int32(*(*uint8)(unsafe.Add(a, uint32(eY)+6)))
	if zH&64 != 0 {
		eZ = eX
		goto bu
	}
	lF = *(*int32)(unsafe.Add(a, _consts[26]))
	if lF == 0 {
		goto g7
	}
	zJ = int32(*(*uint8)(unsafe.Add(a, uint32(lF)+16)))
	eZ = base.B2i32(zJ&2 == 0)
bu:
	lG = eZ
g8:
	if lG == 0 {
		v = k
		goto d
	}
	goto bt
ch:
	lo = *(*int32)(unsafe.Add(a, _consts[48]))
	zr = *(*int32)(unsafe.Add(a, _consts[24]))
	zs = *(*int32)(unsafe.Add(a, uint32(zr)+124))
	zt = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(zs+zt<<4)+16))
	lp = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if lp == 0 {
		goto g9
	}
	eO = lp
ha:
	eP = *(*int32)(unsafe.Add(a, uint32(lo)+16))
	zw = *(*int32)(unsafe.Add(a, uint32(lo)+12))
	lq = *(*int32)(unsafe.Add(a, uint32(eP+(zw|eO)<<2)))
	if lq == -1 {
		goto hb
	}
	eQ = lq + eP
	lr = *(*int32)(unsafe.Add(a, uint32(eQ)+20))
	if lr == Q {
		eS = eQ
		goto bv
	}
	cb = eQ
	cc = lr
hc:
	zx = *(*int32)(unsafe.Add(a, uint32(cb)+16))
	if zx != eO {
		goto ah
	}
	if cc == 0 {
		goto ah
	}
	ls = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	zy = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if ls != zy {
		goto ah
	}
	zz = Fn28009(m, cc+16, Q+16, ls)
	a = m.M
	if zz == 0 {
		eS = cb
		goto bv
	}
ah:
	lt = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	if lt == -1 {
		goto hd
	}
	eR = lt + eP
	lu = *(*int32)(unsafe.Add(a, uint32(eR)+20))
	if lu != Q {
		cb = eR
		cc = lu
		goto hc
	}
	eS = eR
bv:
	cd = eS
bw:
	if cd != 0 {
		goto he
	}
	lw = *(*int32)(unsafe.Add(a, _consts[26]))
	if lw == 0 {
		v = k
		goto d
	}
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+4))
	zD = *(*int32)(unsafe.Add(a, uint32(lx)+12))
	am = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if zD != am {
		v = k
		goto d
	}
	ly = 16
	lz = lx + ly
	lA = Q + ly
	if lz == lA {
		goto hf
	}
	if am == 0 {
		goto bx
	}
	eT = lz
	eU = lA
	lB = am
hg:
	zE = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(zE)+uint32(_consts[27]))))
	zF = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(zF)+uint32(_consts[27]))))
	if lC == lD {
		goto hh
	}
	eW = lC - lD
by:
	if eW == 0 {
		goto bt
	}
	v = k
	goto d
g9:
	zu = Fn11774(m, Q)
	a = m.M
	zv = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	eO = zv
	goto ha
hb:
	cd = 0
	goto bw
hd:
	cd = 0
	goto bw
he:
	lv = *(*int32)(unsafe.Add(a, _consts[30]))
	ce = *(*int32)(unsafe.Add(a, _consts[24]))
	bm = *(*int32)(unsafe.Add(a, uint32(cd)))
	zA = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if zA == 1 {
		goto hi
	}
	if lv&8192 == 0 {
		cf = bm
		cg = ce
		goto E
	}
	zB = *(*int32)(unsafe.Add(a, uint32(bm)+320))
	zC = *(*int32)(unsafe.Add(a, uint32(ce)+104))
	if zB == zC {
		cf = bm
		cg = ce
		goto E
	}
	v = k
	goto d
hi:
	if lv&16 == 0 {
		cf = bm
		cg = ce
		goto E
	}
	v = k
	goto d
hf:
	eW = 0
	goto by
bx:
	eW = base.B2i32(uint32(am) < uint32(am)) - base.B2i32(uint32(am) < uint32(am))
	goto by
hh:
	eV = 1
	lE = lB - eV
	if lE != 0 {
		eT = eT + eV
		eU = eU + eV
		lB = lE
		goto hg
	}
	goto bx
g7:
	zI = *(*int32)(unsafe.Add(a, uint32(eY)+8))
	lG = base.B2i32(zI != 0)
	goto g8
gS:
	zN = Fn11774(m, an)
	a = m.M
	zO = *(*int32)(unsafe.Add(a, uint32(an)+8))
	e0 = zO
	goto gT
gU:
	cj = 0
	goto bq
gW:
	cj = 0
	goto bq
gX:
	zU = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+16)))
	if zU&8 == 0 {
		aJ = k
		goto w
	}
	goto gY
gZ:
	lS = lR
	goto g0
g1:
	e6 = e5
hj:
	if aI == e6 {
		goto hk
	}
	lT = *(*int32)(unsafe.Add(a, uint32(e6)+8))
	if lT != 0 {
		e6 = lT
		goto hj
	}
	goto g2
hk:
	e8 = 1
	goto bs
g3:
	e8 = 0
	goto bs
g5:
	lV = *(*int32)(unsafe.Add(a, uint32(e7)+8))
	if lV != 0 {
		e7 = lV
		goto g4
	}
	goto g6
ci:
	lW = 20
	goto cj
gt:
	lX = 8483396
	goto gu
gm:
	l4 = 6
	goto gn
gp:
	l5 = 20
	goto gq
bM:
	AE = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(AE)
	goto bN
q:
	Ao = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(b) <= uint32(Ao) {
		goto o
	}
	Ap = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn9910(m, b+96, aK)
	a = m.M
	Aq = m.ExcPending
	if Aq != 0 {
		goto a
	}
	Fn9911(m, Ap, b+96, aK)
	a = m.M
	Ar = m.ExcPending
	if Ar != 0 {
		goto a
	}
	if q != 769 {
		goto at
	}
	As = *(*int32)(unsafe.Add(a, _consts[24]))
	At = *(*int32)(unsafe.Add(a, uint32(As)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = At
	mf = 0
	cl = Fn9866(m, mf, 198, b+96, mf)
	a = m.M
	Au = m.ExcPending
	if Au != 0 {
		goto a
	}
	Av = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+25)))
	if Av != 1 {
		goto bz
	}
	Aw = *(*int32)(unsafe.Add(a, _consts[24]))
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)+124))
	Ay = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	mg = Ax + Ay<<4
	Az = int32(*(*uint8)(unsafe.Add(a, uint32(mg)+9)))
	if Az == 0 {
		goto bz
	}
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	AA = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = AA + 1
bz:
	if l2 == 3 {
		goto hl
	}
hm:
	AC = Fn11755(m, 25637976, b+72)
	a = m.M
	AD = m.ExcPending
	if AD != 0 {
		goto a
	}
	goto at
ar:
	Am = int32(*(*uint16)(unsafe.Add(a, uint32(aK)+2)))
	An = Am | 32768
	*(*uint16)(unsafe.Add(a, uint32(aK)+2)) = uint16(An)
	goto q
bJ:
	fe = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	Ai = *(*int32)(unsafe.Add(a, uint32(fd)+12))
	if fe != Ai {
		goto q
	}
	l6 = 16
	ff = 0
	if fe == ff {
		fj = ff
		goto bA
	}
	fg = fc + l6
	fh = fd + l6
	l7 = fe
hn:
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(fg))))
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(fh))))
	if l8 == l9 {
		goto ho
	}
	fj = l8 - l9
bA:
	if fj != 0 {
		goto q
	}
	goto bK
ho:
	fi = 1
	ma = l7 - fi
	if ma != 0 {
		fg = fg + fi
		fh = fh + fi
		l7 = ma
		goto hn
	}
	fj = ff
	goto bA
hl:
	AB = *(*int32)(unsafe.Add(a, uint32(cl)+16))
	*(*int32)(unsafe.Add(a, uint32(cl)+16)) = AB | 4
	goto hm
hp:
	Fn11874(m, 64, 8758102, 0)
	a = m.M
	Bc = m.ExcPending
	if Bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	AL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if AL != 6 {
		goto hp
	}
	AM = 1
	*(*uint8)(unsafe.Add(a, uint32(X)+26)) = uint8(AM)
	AN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	AO = Fn9923(m, AN)
	a = m.M
	AP = m.ExcPending
	if AP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = AO
	ml = *(*int32)(unsafe.Add(a, _consts[24]))
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+56))
	*(*int32)(unsafe.Add(a, uint32(ml)+56)) = mm + 8
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = mm
	goto bP
bQ:
	AU = *(*int32)(unsafe.Add(a, uint32(fm)+8))
	mp = base.B2i32(AU != 0)
	goto bR
bS:
	AZ = Fn11774(m, ao)
	a = m.M
	A0 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	fo = A0
	goto bT
bU:
	co = 0
	goto aw
bW:
	co = 0
	goto aw
bX:
	my = mx
	goto bY
bZ:
	mz = 20
	goto b0
ao:
	Bl = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(b) <= uint32(Bl) {
		goto o
	}
	Bm = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn9910(m, l0, l1)
	a = m.M
	Bn = m.ExcPending
	if Bn != 0 {
		goto a
	}
	Fn9911(m, Bm, l0, l1)
	a = m.M
	Bo = m.ExcPending
	if Bo != 0 {
		goto a
	}
	w = b
	goto c
}
func Fn13052(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, eE, b, ap, eF, cb, eG, aF, eH, eI, eJ, eK, bh, eL, eM, cc int32
	var aG, eN, eO, eP, cd, eQ, eR, eS, eT, eU, eV, eW, ce, am, aH, eX int32
	var eY, eZ, e0, e1, aS, e2, aT, e3, bi, cf, e4, cg, e5, bj, ch, e6 int32
	var aI, e7, bk, e8, e9, fa, fb, ci, cj, ck, fc, fd, cl, cm, af, cn int32
	var aU, fe, co, ff, fg, fh, cp, fi, cq, fj, fk, aq, fl, fm, fn, cr int32
	var fo, cs, fp, fq, aV, fr, ct, fs, ft, cu, fu, cv, fv, fw, fx, fy int32
	var fz, fA, cw, fB, cx, fC, fD, cy, ai, fE, fF, cz, bl, o, fG, fH int32
	var fI, fJ, bm, cA, aW, aJ, fK, fL, fM, fN, fO, aX, fP, fQ, fR, cB int32
	var fS, cC, fT, fU, aK, fV, cD, bn, bo, fW, cE, fX, aY, fY, fZ, f0 int32
	var cF, f1, cG, f2, f3, cH, f4, f5, cI, f6, cJ, f7, f8, f9, ga, cK int32
	var gb, cL, gc, gd, cM, aZ, ge, cN, cO, cP, aL, a0, cQ, cR, gf, gg int32
	var bp, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, cS, gs, gt, cT, gu int32
	var gv, cU, gw, gx, gy, gz, cV, cW, cX, ar, cY, gA, cZ, gB, c0, gC int32
	var bq, gD, gE, c1, gF, c2, gG, gH, c3, br, c4, gI, gJ, gK, c5, gL int32
	var c6, gM, gN, as, gO, gP, gQ, gR, c7, gS, c8, gT, gU, c9, a1, gV int32
	var gW, da, db, gX, gY, dc, gZ, dd, g0, g1, g2, g3, de, g4, df, g5 int32
	var g6, bs, at, g7, g8, g9, ha, bt, hb, hc, hd, he, hf, hg, hh, hi int32
	var dg, hj, hk, dh, hl, hm, di, hn, ho, dj, au, dk, hp, dl, hq, dm int32
	var an, hr, av, dn, aM, do, hs, ht, a2, a3, hu, h, dp, hv, hw, hx int32
	var hy, hz, hA, dq, hB, dr, hC, hD, bu, hE, ds, hF, hG, dt, hH, hI int32
	var du, dv, dw, hJ, a4, dx, hK, dy, p, hL, bv, bw, dz, dA, aN, aO int32
	var dB, bx, by, a5, aP, dC, a6, hM, hN, a7, hO, bz, hP, hQ, dD, dE int32
	var hR, hS, hT, aw, hU, hV, hW, i, bA, bB, bC, dF, bD, K, L, N int32
	var O, P, Q, R, S, T, U, hX, r, s, t, u, v, w, x, y int32
	var z, dG, hY, dH, ag, d, e, A, f, g, ah, aj, ak, dI, bE, V int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, hZ, B, C, D, E, F, G int32
	var H, I, J, dJ, j, k, l, n, ax, ay, az, aA, aB, h0, bF, h1 int32
	var h2, h3, dK, h4, dL, h5, dM, h6, dN, h7, h8, h9, dO, ia, dP, ib int32
	var dQ, ic, dR, id, ie, ig, ih, ii, dS, ij, ik, il, bG, im, in, io int32
	var ip, iq, bH, ir, is, it, bI, iu, iv, iw, ix, iy, dT, iz, iA, iB int32
	var bJ, iC, aC, a8, iD, iE, iF, iG, dU, iH, a9, iI, iJ, iK, iL, iM int32
	var iN, iO, iP, iQ, dV, iR, iS, iT, iU, iV, dW, iW, iX, iY, bK, iZ int32
	var i0, i1, i2, i3, i4, i5, i6, i7, i8, bL, i9, ja, jb, jc, jd, dX int32
	var je, jf, jg, jh, ji, dY, jj, jk, jl, jm, jn, dZ, jo, jp, jq, bM int32
	var jr, js, jt, ju, jv, d0, jw, jx, jy, jz, jA, d1, jB, jC, jD, jE int32
	var jF, d2, jG, jH, jI, jJ, jK, d3, jL, jM, jN, jO, jP, bN, jQ, jR int32
	var jS, bO, jT, jU, jV, jW, jX, d4, jY, jZ, j0, j1, j2, bP, j3, j4 int32
	var j5, j6, j7, j8, j9, ka, kb, kc, d5, kd, ke, kf, kg, kh, bQ, ki int32
	var kj, kk, bR, kl, km, kn, ko, kp, d6, kq, kr, ks, kt, ku, d7, kv int32
	var kw, kx, ky, kz, kA, kB, kC, kD, kE, d8, kF, kG, kH, bS, kI, kJ int32
	var kK, kL, kM, d9, kN, kO, kP, bT, kQ, ba, bb, kR, kS, kT, kU, kV int32
	var ea, eb, ec, al, bc, bd, bU, ed, bV, ao, kW, kX, kY, kZ, bW, k0 int32
	var k1, k2, k3, k4, bX, k5, k6, aD, k7, k8, ee, k9, aE, ef, la, bY int32
	var eg, bZ, b0, eh, b1, ei, lb, lc, ej, ld, ek, el, be, b2, le, aQ int32
	var aR, lf, bf, em, en, eo, ep, eq, er, es, b3, et, bg, b4, lg, eu int32
	var ev, ew, b5, b6, b7, ex, b8, ey, ez, lh, b9, eA, li, lj, lk, eB int32
	var ca, eC, ll, eD, lm, ln, q int32
	_, _, _, _, _, _ = eT, eV, eZ, fI, fM, hw
	c = 0
	eE = m.G0
	b = eE - 16
	m.G0 = b
	ap = -1
	eF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eF != 4 {
		q = ap
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if cb&4194304 != 0 {
		goto aq
	}
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = cb | 4194304
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if aF == 0 {
		goto ar
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aF)))
	if cd == 1 {
		goto j
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+50)))
	if eQ&64 != 0 {
		goto j
	}
	eR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eR != 1 {
		goto as
	}
	switch cd - 4 {
	case 0:
		goto at
	case 1:
		goto au
	default:
	}
j:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if ce != 0 {
		goto av
	}
aw:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cn
	if af == cn {
		goto ax
	}
	co = *(*int32)(unsafe.Add(a, uint32(af)))
	switch co - 1 {
	case 0:
		goto ay
	default:
	case 3:
		goto J
	}
az:
	fg = Fn13048(m, b+12, af)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	cp = 0
	Fn13022(m, l0, 3008, l1, 0, 8814059, fg, cp, cp)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cq == 0 {
		goto b
	}
	fj = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[fj].(func(*base.Module, int32))(m, cq)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
b:
	lm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if lm == eG {
		goto aA
	}
	ln = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = ln
d:
	m.G0 = b + 16
	return q
aq:
	q = 0
	goto d
ar:
	eH = Fn12689(m, 9299373)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	eJ = Fn12703(m, eH, 8815868)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	bh = Fn12703(m, eJ, 9344683)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch eM - 1 {
	case 0:
		goto aB
	case 1:
		cc = 1818
		goto K
	default:
	}
aC:
	if bh == 0 {
		q = ap
		goto d
	}
	eO = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[eO].(func(*base.Module, int32))(m, bh)
	a = m.M
	eP = m.ExcPending
	if eP == 0 {
		q = ap
		goto d
	}
a:
	return 0
K:
	aG = 0
	Fn12997(m, l0, 2, cc, aG, aG, bh, 8632107, aG, aG, aG)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	goto aC
aB:
	cc = 3069
	goto K
as:
	Fn12994(m, l0, 8624393, 8434092)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	goto j
at:
	eV = Fn13052(m, l0, aF)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto j
au:
	eT = Fn13053(m, l0, aF)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	goto j
av:
	am = ce
aD:
	aH = *(*int32)(unsafe.Add(a, uint32(am)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(aH)))
	if eX == 1 {
		aS = aH
		goto L
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+50)))
	if eY&64 != 0 {
		aS = aH
		goto L
	}
	eZ = Fn13123(m, aH, l0)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	aS = e1
L:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+48)))
	if e2&128 == 0 {
		goto l
	}
	aT = aS
aE:
	e3 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if e3 != 4 {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(aT)+92))
	if bi == 0 {
		goto aF
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = e4
	cg = *(*int32)(unsafe.Add(a, uint32(bi)))
	if cg == 0 {
		goto l
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(am)))
	bj = cg
	ch = am
aG:
	e6 = *(*int32)(unsafe.Add(a, _consts[50]))
	aI = m.T0[e6].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	if aI == 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = aI
	*(*int32)(unsafe.Add(a, uint32(aI))) = e5
	fd = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = fd
	cl = *(*int32)(unsafe.Add(a, uint32(bj)))
	if cl != 0 {
		bj = cl
		ch = aI
		goto aG
	}
l:
	cm = *(*int32)(unsafe.Add(a, uint32(am)))
	if cm != 0 {
		am = cm
		goto aD
	}
	goto aw
aF:
	cf = *(*int32)(unsafe.Add(a, uint32(aT)+64))
	if cf != 0 {
		aT = cf
		goto aE
	}
	goto l
aH:
	bk = 0
	if l0 != 0 {
		goto aI
	}
	ci = bk
	cj = bk
	ck = bk
aJ:
	Fn12269(m, cj, ci, ck, 16, 0)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	q = ap
	goto d
aI:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e8 + 1
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ci = fb
	cj = fa
	ck = e9
	goto aJ
ax:
	aU = 0
	Fn13022(m, l0, 3008, l1, aU, 8459916, aU, aU, aU)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	goto b
J:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if aq&192 == 0 {
		goto m
	}
	if aq&4 != 0 {
		goto m
	}
	switch co - 1 {
	case 0:
		goto aK
	default:
	case 3:
		goto m
	}
aL:
	fm = Fn13048(m, b+12, af)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	cr = 0
	Fn13022(m, l0, 3008, l1, 0, 9262899, fm, cr, cr)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cs == 0 {
		goto b
	}
	fp = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[fp].(func(*base.Module, int32))(m, cs)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto b
ay:
	ff = *(*int32)(unsafe.Add(a, uint32(af)+88))
	if ff != 45 {
		goto J
	}
	goto az
m:
	if aq&448 == 0 {
		goto aM
	}
	ct = *(*int32)(unsafe.Add(a, uint32(af)+48))
	if ct&1024 != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	fx = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fx != 4 {
		goto aO
	}
	if aq&256 != 0 {
		goto aP
	}
	if aq&64 != 0 {
		goto aQ
	}
	if aq&128 == 0 {
		goto e
	}
	bm = l1 + 92
	cA = bm
aR:
	aW = *(*int32)(unsafe.Add(a, uint32(cA)))
	if aW == 0 {
		goto aS
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if fK == 1 {
		aX = aJ
		goto M
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+50)))
	if fL&64 != 0 {
		aX = aJ
		goto M
	}
	fM = Fn13123(m, aJ, l0)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	aX = fO
M:
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(aX)+48)))
	if fP&320 != 0 {
		cA = aW
		goto aR
	}
	fQ = Fn13048(m, b+12, aX)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	cB = 0
	Fn13022(m, l0, 3023, l1, 0, 8810451, fQ, cB, cB)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cC == 0 {
		goto b
	}
	fT = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[fT].(func(*base.Module, int32))(m, cC)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	goto b
aK:
	fl = *(*int32)(unsafe.Add(a, uint32(af)+88))
	if fl == 46 {
		goto m
	}
	goto aL
aM:
	aV = 0
	Fn13022(m, l0, 3008, l1, aV, 8461370, aV, aV, aV)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	goto b
aN:
	fs = Fn13048(m, b+12, af)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	cu = 0
	Fn13022(m, l0, 3010, l1, 0, 9267023, fs, cu, cu)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cv == 0 {
		goto b
	}
	fv = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[fv].(func(*base.Module, int32))(m, cv)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	goto b
aO:
	Fn12994(m, l0, 8508735, 8816029)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	q = ap
	goto d
e:
	dw = 0
	hJ = m.G0
	a4 = hJ - 16
	m.G0 = a4
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if dx == dw {
		aw = dw
		goto n
	}
	hK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if dy != 0 {
		a7 = dy
		goto o
	}
	p = Fn13055(m, 0)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = p
	if p != 0 {
		goto aT
	}
	*(*int64)(unsafe.Add(a, uint32(a4))) = 0
	a6 = 0
	Fn13013(m, l0, a6, 3069, 2, a6, a6, a6, 9339829, a4)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	aw = -1
n:
	m.G0 = a4 + 16
	switch aw + 1 {
	case 0:
		q = aw
		goto d
	case 1:
		goto aU
	default:
		goto b
	}
N:
	av = cy
	dn = 0
O:
	aM = *(*int32)(unsafe.Add(a, uint32(av)))
	do = -1
	if ai == 0 {
		a2 = do
		goto w
	}
	hs = *(*int32)(unsafe.Add(a, uint32(ai)))
	if hs != 1 {
		a2 = do
		goto w
	}
	ht = *(*int32)(unsafe.Add(a, uint32(ai)+88))
	switch ht - 1 {
	case 0, 20, 27, 28, 42, 43:
		goto aV
	default:
		a2 = 0
	case 2:
		goto aW
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto aX
	case 14:
		goto aY
	}
w:
	a3 = a2
x:
	if a3 == 0 {
		goto aZ
	}
	dv = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if dv != 0 {
		av = dv
		goto O
	}
	if dn&1 != 0 {
		goto b
	}
	goto e
h:
	Fn12994(m, l0, 8508735, an)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	q = ap
	goto d
aP:
	if ct&256 == 0 {
		goto a0
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if cy == 0 {
		goto e
	}
	ai = l1
a1:
	fE = *(*int32)(unsafe.Add(a, uint32(ai)+88))
	if fE == 46 {
		goto N
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+49)))
	if fF&64 != 0 {
		goto N
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ai)+64))
	if cz != 0 {
		ai = cz
		goto a1
	}
	an = 8812804
	goto h
a0:
	fz = Fn13048(m, b+12, af)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	cw = 0
	Fn13022(m, l0, 3011, l1, 0, 8813971, fz, cw, cw)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cx == 0 {
		goto b
	}
	fC = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[fC].(func(*base.Module, int32))(m, cx)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	goto b
y:
	bq = *(*int32)(unsafe.Add(a, uint32(o)+48))
	if bq&384 == 0 {
		goto a2
	}
	if bq&128 == 0 {
		goto P
	}
	c3 = o + 92
a3:
	br = *(*int32)(unsafe.Add(a, uint32(c3)))
	if br == 0 {
		goto P
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(br)+4))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+49)))
	if gI&1 != 0 {
		c3 = br
		goto a3
	}
	gJ = Fn13048(m, b+12, c4)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	c5 = 0
	Fn13022(m, l0, 3015, l1, 0, 8970100, gJ, c5, c5)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c6 == 0 {
		goto b
	}
	gM = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[gM].(func(*base.Module, int32))(m, c6)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	goto b
a4:
	gC = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if gC == 45 {
		an = bl
		goto h
	}
	goto y
aQ:
	bl = 8812538
	o = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if o == 0 {
		an = bl
		goto h
	}
	fG = *(*int32)(unsafe.Add(a, uint32(o)))
	switch fG - 1 {
	case 0:
		goto a4
	default:
		an = bl
		goto h
	case 3:
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(o)+50)))
	if fH&64 != 0 {
		goto y
	}
	fI = Fn13123(m, o, l0)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	goto y
aS:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	fV = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	if fV == 46 {
		goto a5
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aK)+48))
	if cH&128 == 0 {
		goto a6
	}
	if cH&1024 != 0 {
		goto a7
	}
	cM = *(*int32)(unsafe.Add(a, uint32(bm)))
	if cM != 0 {
		goto a8
	}
a9:
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if cX == 0 {
		goto e
	}
	ar = cX
	cY = 0
Q:
	gA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if gA&-2 == 1006 {
		goto ba
	}
	Fn13125(m, l0, 3029, l1, ar)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if c0 != 0 {
		ar = c0
		cY = 1
		goto Q
	}
	goto b
a5:
	cD = *(*int32)(unsafe.Add(a, uint32(bm)))
	if cD != 0 {
		goto bb
	}
bc:
	fX = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if fX == 0 {
		goto e
	}
	aY = 0
	Fn13022(m, l0, 3025, l1, aY, 8897228, aY, aY, aY)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	goto b
bd:
	fZ = Fn13048(m, b+12, bo)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	cF = 0
	Fn13022(m, l0, 3024, l1, 0, 9267291, fZ, cF, cF)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cG == 0 {
		goto b
	}
	f2 = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[f2].(func(*base.Module, int32))(m, cG)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	goto b
bb:
	bn = cD
be:
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if bo != 0 {
		goto bf
	}
bg:
	cE = *(*int32)(unsafe.Add(a, uint32(bn)))
	if cE != 0 {
		bn = cE
		goto be
	}
	goto bc
bf:
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+49)))
	if fW&16 != 0 {
		goto bd
	}
	goto bg
a6:
	f4 = Fn13048(m, b+12, aK)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	cI = 0
	Fn13022(m, l0, 3027, l1, 0, 8812371, f4, cI, cI)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cJ == 0 {
		goto b
	}
	f7 = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[f7].(func(*base.Module, int32))(m, cJ)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	goto b
a7:
	f9 = Fn13048(m, b+12, aK)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	cK = 0
	Fn13022(m, l0, 3026, l1, 0, 9267023, f9, cK, cK)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cL == 0 {
		goto b
	}
	gc = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[gc].(func(*base.Module, int32))(m, cL)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	goto b
a8:
	aZ = aK
bh:
	ge = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if ge == 4 {
		goto bi
	}
bj:
	cP = 0
bk:
	aL = cP
	a0 = cM
bl:
	if aL != 0 {
		goto bm
	}
	Fn12994(m, l0, 8508735, 8802484)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	cV = 0
bn:
	cW = *(*int32)(unsafe.Add(a, uint32(a0)))
	if cW != 0 {
		aL = cV
		a0 = cW
		goto bl
	}
	goto a9
bi:
	cN = *(*int32)(unsafe.Add(a, uint32(aZ)+92))
	if cN != 0 {
		cP = cN
		goto bk
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aZ)+64))
	if cO != 0 {
		aZ = cO
		goto bh
	}
	goto bj
R:
	gz = *(*int32)(unsafe.Add(a, uint32(aL)))
	cV = gz
	goto bn
bm:
	cQ = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if cQ == cR {
		goto R
	}
	gf = Fn13124(m, l0, cQ, cR, 0)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	if gf == 0 {
		goto R
	}
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bp
	gh = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	gi = Fn13048(m, b+12, gh)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	gk = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	gl = Fn13048(m, b+8, gk)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	gn = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	gp = Fn13048(m, b+4, gn)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	Fn13022(m, l0, 3028, l1, bp, 8567887, gi, gl, gp)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cS != 0 {
		goto bo
	}
bp:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cT != 0 {
		goto bq
	}
br:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cU == 0 {
		goto b
	}
	gw = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[gw].(func(*base.Module, int32))(m, cU)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	goto b
bo:
	gs = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[gs].(func(*base.Module, int32))(m, cS)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	goto bp
bq:
	gu = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[gu].(func(*base.Module, int32))(m, cT)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	goto br
ba:
	cZ = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if cZ != 0 {
		ar = cZ
		goto Q
	}
	if cY&1 != 0 {
		goto b
	}
	goto e
a2:
	gD = Fn13048(m, b+12, o)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	c1 = 0
	Fn13022(m, l0, 3015, l1, 0, 8673348, gD, c1, c1)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c2 == 0 {
		goto b
	}
	gG = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[gG].(func(*base.Module, int32))(m, c2)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	goto b
P:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	gO = *(*int32)(unsafe.Add(a, uint32(as)))
	if gO != 1 {
		goto S
	}
	gP = *(*int32)(unsafe.Add(a, uint32(as)+88))
	if gP != 46 {
		goto S
	}
	if bq&2048 != 0 {
		goto bs
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if c9 == 0 {
		goto e
	}
	a1 = c9
bt:
	gV = *(*int32)(unsafe.Add(a, uint32(a1)))
	if gV != 1008 {
		goto bu
	}
	da = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if da != 0 {
		a1 = da
		goto bt
	}
	goto e
S:
	db = *(*int32)(unsafe.Add(a, uint32(as)+48))
	if db&64 == 0 {
		goto bv
	}
	if db&1024 != 0 {
		goto bw
	}
	bs = 8813379
	at = *(*int32)(unsafe.Add(a, uint32(as)+28))
	if at == 0 {
		an = bs
		goto h
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(at)))
	switch g7 - 1 {
	case 0:
		goto bx
	default:
		an = bs
		goto h
	case 3:
		goto T
	}
bs:
	gQ = Fn13048(m, b+12, o)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	c7 = 0
	Fn13022(m, l0, 3016, l1, 0, 9260786, gQ, c7, c7)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c8 == 0 {
		goto b
	}
	gT = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[gT].(func(*base.Module, int32))(m, c8)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	goto b
bu:
	Fn13125(m, l0, 3017, l1, a1)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	goto b
bv:
	gX = Fn13048(m, b+12, as)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	dc = 0
	Fn13022(m, l0, 3018, l1, 0, 8810510, gX, dc, dc)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if dd == 0 {
		goto b
	}
	g0 = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[g0].(func(*base.Module, int32))(m, dd)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	goto b
bw:
	g2 = Fn13048(m, b+12, as)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	de = 0
	Fn13022(m, l0, 3019, l1, 0, 9267088, g2, de, de)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if df == 0 {
		goto b
	}
	g5 = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[g5].(func(*base.Module, int32))(m, df)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	goto b
T:
	if o == at {
		goto U
	}
	g9 = Fn13124(m, l0, o, at, 0)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	if g9 == 0 {
		goto U
	}
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bt
	hb = Fn13048(m, b+12, o)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	hd = Fn13048(m, b+8, at)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	hf = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	hg = Fn13048(m, b+4, hf)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	Fn13022(m, l0, 3020, l1, bt, 9265598, hb, hd, hg)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if dg != 0 {
		goto by
	}
bz:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dh != 0 {
		goto bA
	}
bB:
	di = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if di == 0 {
		goto b
	}
	hn = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[hn].(func(*base.Module, int32))(m, di)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	goto b
bx:
	g8 = *(*int32)(unsafe.Add(a, uint32(at)+88))
	if g8 == 45 {
		an = bs
		goto h
	}
	goto T
U:
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if dj == 0 {
		goto e
	}
	au = dj
	dk = 0
V:
	hp = *(*int32)(unsafe.Add(a, uint32(au)))
	if uint32(hp-1006) <= 5 {
		goto bC
	}
	Fn13125(m, l0, 3021, l1, au)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if dm != 0 {
		au = dm
		dk = 1
		goto V
	}
	goto b
by:
	hj = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[hj].(func(*base.Module, int32))(m, dg)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	goto bz
bA:
	hl = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[hl].(func(*base.Module, int32))(m, dh)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	goto bB
bC:
	dl = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if dl != 0 {
		au = dl
		goto V
	}
	if dk&1 == 0 {
		goto e
	}
	goto b
aX:
	a2 = base.B2i32(aM&-4 == 1000) | base.B2i32(uint32(aM-1006) < 3)
	goto w
aW:
	a3 = base.B2i32(uint32(aM-1000) < 9)
	goto x
aV:
	a3 = base.B2i32(uint32(aM-1006) < 6)
	goto x
aY:
	a3 = base.B2i32((aM-1006)&-3 == 0)
	goto x
aZ:
	hu = m.G0
	h = hu - 32
	m.G0 = h
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = dp
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = dp
	hv = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	hw = Fn13005(m, h+28, l1, hv)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	hy = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	hz = *(*int32)(unsafe.Add(a, uint32(h)+28))
	hA = *(*int32)(unsafe.Add(a, uint32(av)))
	dq = hA - 1000
	if uint32(dq) <= 11 {
		goto bD
	}
	dr = 8593507
bE:
	hC = Fn13005(m, h+24, ai, 0)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = hC
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = dr
	*(*int32)(unsafe.Add(a, uint32(h))) = hz
	bu = 0
	Fn13013(m, l0, hy, 3013, 2, bu, bu, bu, 9341177, h)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if ds != 0 {
		goto bF
	}
bG:
	dt = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if dt != 0 {
		goto bH
	}
bI:
	m.G0 = h + 32
	du = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if du == 0 {
		goto b
	}
	av = du
	dn = 1
	goto O
bD:
	hB = *(*int32)(unsafe.Add(a, uint32(dq<<2)+uint32(_consts[51])))
	dr = hB
	goto bE
bF:
	hF = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[hF].(func(*base.Module, int32))(m, ds)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 0
	goto bG
bH:
	hH = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[hH].(func(*base.Module, int32))(m, dt)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	goto bI
o:
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(a7)+20)) = hO
	bz = dx
bJ:
	hP = Fn12993(m, bz, l1, l0)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	if hP == -1 {
		aw = -1
		goto n
	}
	dD = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if dD != 0 {
		bz = dD
		goto bJ
	}
	dE = 0
	hR = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(hR)+20)) = dE
	hS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if hK == hS {
		aw = dE
		goto n
	}
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aw = hT
	goto n
bK:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bv
	hN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = hN
	a7 = p
	goto o
aT:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(p)+88))
	if bw == 0 {
		goto bK
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aN = bw
bL:
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = dz
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = dA
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = bv
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+92))
	if aO == 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = dz
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = dA
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = bv
	dB = *(*int32)(unsafe.Add(a, uint32(aO)+88))
	if dB != 0 {
		aN = dB
		goto bL
	}
bM:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = by
	a5 = bw
bN:
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(a5)+24)) = bx
	aP = *(*int32)(unsafe.Add(a, uint32(a5)+92))
	if aP == 0 {
		a7 = p
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = bx
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = by
	dC = *(*int32)(unsafe.Add(a, uint32(aP)+88))
	if dC != 0 {
		a5 = dC
		goto bN
	}
	a7 = p
	goto o
aU:
	hU = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if hU == 0 {
		goto bO
	}
bP:
	i = 0
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if bB != 0 {
		goto bQ
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bA)+96))
	if hY == 0 {
		bY = i
		goto W
	}
	dH = i
	ag = i
	d = i
	e = i
	A = i
	f = i
	g = i
	ah = c
	aj = c
	ak = c
bR:
	dI = *(*int32)(unsafe.Add(a, uint32(bA)+96))
	if dI != 0 {
		goto bS
	}
	j = c
	k = c
	l = c
	n = c
	ax = c
	ay = c
	az = c
	aA = c
	aB = c
bT:
	if A == 0 {
		goto X
	}
	if ag|ah == 0 {
		goto X
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	bF = 0
	Fn13022(m, l0, 1717, A, h0, 8650495, bF, bF, bF)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
X:
	if d == 0 {
		goto Y
	}
	if f == 0 {
		goto Y
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	h3 = *(*int32)(unsafe.Add(a, uint32(d)))
	dK = h3 - 1000
	if uint32(dK) <= 11 {
		goto bU
	}
	dL = 8593507
bV:
	h5 = *(*int32)(unsafe.Add(a, uint32(f)))
	dM = h5 - 1000
	if uint32(dM) <= 11 {
		goto bW
	}
	dN = 8593507
bX:
	Fn13022(m, l0, 1717, d, h2, 8650413, dL, dN, 0)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
Y:
	if e == 0 {
		goto Z
	}
	if g == 0 {
		goto Z
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	h9 = *(*int32)(unsafe.Add(a, uint32(e)))
	dO = h9 - 1000
	if uint32(dO) <= 11 {
		goto bY
	}
	dP = 8593507
bZ:
	ib = *(*int32)(unsafe.Add(a, uint32(g)))
	dQ = ib - 1000
	if uint32(dQ) <= 11 {
		goto b0
	}
	dR = 8593507
b1:
	Fn13022(m, l0, 1717, e, h8, 8650413, dP, dR, 0)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
Z:
	if A == 0 {
		goto p
	}
	if ax == 0 {
		goto p
	}
	ie = *(*int32)(unsafe.Add(a, uint32(A)+32))
	ig = *(*int32)(unsafe.Add(a, uint32(ax)+32))
	ih = Fn13175(m, ie, ig)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	switch ih + 2 {
	case 0:
		goto c
	default:
	case 2:
		goto p
	}
	dS = 0
	Fn13133(m, l0, A, ax, dS, dS, 1)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	ik = *(*int32)(unsafe.Add(a, uint32(ax)+24))
	if ik == 0 {
		goto p
	}
	il = *(*int32)(unsafe.Add(a, uint32(A)+20))
	bG = 0
	Fn13022(m, l0, 1717, A, il, 8610229, bG, bG, bG)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
p:
	if ag == 0 {
		goto q
	}
	if aB == 0 {
		goto q
	}
	in = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	io = *(*int32)(unsafe.Add(a, uint32(aB)+32))
	ip = Fn13175(m, in, io)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	switch ip + 2 {
	case 0:
		goto c
	case 1:
		goto b2
	case 2:
		goto q
	default:
	}
b3:
	is = *(*int32)(unsafe.Add(a, uint32(aB)+24))
	if is == 0 {
		goto q
	}
	it = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	bI = 0
	Fn13022(m, l0, 1717, ag, it, 8610229, bI, bI, bI)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
q:
	if ah == 0 {
		goto r
	}
	if aA == 0 {
		goto r
	}
	iv = *(*int32)(unsafe.Add(a, uint32(ah)+32))
	iw = *(*int32)(unsafe.Add(a, uint32(aA)+32))
	ix = Fn13175(m, iv, iw)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	switch ix + 2 {
	case 0:
		goto c
	default:
	case 2:
		goto r
	case 3:
		goto b4
	}
b5:
	iA = *(*int32)(unsafe.Add(a, uint32(aA)+24))
	if iA == 0 {
		goto r
	}
	iB = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	bJ = 0
	Fn13022(m, l0, 1717, ah, iB, 8610229, bJ, bJ, bJ)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
r:
	if A != 0 {
		goto b6
	}
	aC = ax
b7:
	if aC == 0 {
		goto z
	}
	if ag != 0 {
		goto b8
	}
	a8 = aB
b9:
	if a8 == 0 {
		goto aa
	}
	iD = *(*int32)(unsafe.Add(a, uint32(aC)+32))
	iE = *(*int32)(unsafe.Add(a, uint32(a8)+32))
	iF = Fn13175(m, iD, iE)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	switch iF + 2 {
	case 0:
		goto c
	case 1:
		goto ca
	default:
	}
aa:
	if ah != 0 {
		goto cb
	}
	a9 = aA
cc:
	if a9 == 0 {
		goto z
	}
	iI = *(*int32)(unsafe.Add(a, uint32(aC)+32))
	iJ = *(*int32)(unsafe.Add(a, uint32(a9)+32))
	iK = Fn13175(m, iI, iJ)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	switch iK + 2 {
	case 0:
		goto c
	default:
	case 3:
		goto cd
	}
z:
	if d == 0 {
		goto A
	}
	if e == 0 {
		goto ab
	}
	iN = *(*int32)(unsafe.Add(a, uint32(d)+32))
	iO = *(*int32)(unsafe.Add(a, uint32(e)+32))
	iP = Fn13175(m, iN, iO)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	switch iP + 2 {
	case 0:
		goto c
	case 1:
		goto ce
	default:
	}
ab:
	if k == 0 {
		goto B
	}
	iS = *(*int32)(unsafe.Add(a, uint32(d)+32))
	iT = *(*int32)(unsafe.Add(a, uint32(k)+32))
	iU = Fn13175(m, iS, iT)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	switch iU + 2 {
	case 0:
		goto c
	default:
	case 2:
		goto B
	case 3:
		goto cf
	}
cg:
	iX = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if iX == 0 {
		goto B
	}
	iY = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bK = 0
	Fn13022(m, l0, 1717, d, iY, 8610229, bK, bK, bK)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
B:
	if n == 0 {
		goto ac
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	i1 = *(*int32)(unsafe.Add(a, uint32(n)+32))
	i2 = Fn13175(m, i0, i1)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	switch i2 + 2 {
	case 0:
		goto c
	case 1:
		goto ac
	default:
	}
	Fn13133(m, l0, d, n, -1, 0, 1)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
ac:
	if j == 0 {
		goto ad
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	i6 = *(*int32)(unsafe.Add(a, uint32(j)+32))
	i7 = Fn13175(m, i5, i6)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	switch i7 + 2 {
	case 0:
		goto c
	case 1:
		goto ch
	default:
	}
ad:
	if l == 0 {
		goto A
	}
	ja = *(*int32)(unsafe.Add(a, uint32(d)+32))
	jb = *(*int32)(unsafe.Add(a, uint32(l)+32))
	jc = Fn13175(m, ja, jb)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	switch jc + 2 {
	case 0:
		goto c
	default:
	case 3:
		goto A
	}
	dX = 1
	Fn13133(m, l0, d, l, dX, 0, dX)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
A:
	if f == 0 {
		goto C
	}
	if g == 0 {
		goto ae
	}
	jf = *(*int32)(unsafe.Add(a, uint32(f)+32))
	jg = *(*int32)(unsafe.Add(a, uint32(g)+32))
	jh = Fn13175(m, jf, jg)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	switch jh + 2 {
	case 0:
		goto c
	case 1:
		goto ci
	default:
	}
ae:
	if n == 0 {
		goto D
	}
	jk = *(*int32)(unsafe.Add(a, uint32(f)+32))
	jl = *(*int32)(unsafe.Add(a, uint32(n)+32))
	jm = Fn13175(m, jk, jl)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	switch jm + 2 {
	case 0:
		goto c
	default:
	case 2:
		goto D
	case 3:
		goto cj
	}
ck:
	jp = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if jp == 0 {
		goto D
	}
	jq = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bM = 0
	Fn13022(m, l0, 1717, f, jq, 8610229, bM, bM, bM)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
D:
	if k == 0 {
		goto af
	}
	js = *(*int32)(unsafe.Add(a, uint32(f)+32))
	jt = *(*int32)(unsafe.Add(a, uint32(k)+32))
	ju = Fn13175(m, js, jt)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	switch ju + 2 {
	case 0:
		goto c
	default:
	case 3:
		goto cl
	}
af:
	if j == 0 {
		goto ag
	}
	jx = *(*int32)(unsafe.Add(a, uint32(f)+32))
	jy = *(*int32)(unsafe.Add(a, uint32(j)+32))
	jz = Fn13175(m, jx, jy)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	switch jz + 2 {
	case 0:
		goto c
	default:
	case 3:
		goto ag
	}
	d1 = 1
	Fn13133(m, l0, f, j, d1, 0, d1)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
ag:
	if l == 0 {
		goto C
	}
	jC = *(*int32)(unsafe.Add(a, uint32(f)+32))
	jD = *(*int32)(unsafe.Add(a, uint32(l)+32))
	jE = Fn13175(m, jC, jD)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	switch jE + 2 {
	case 0:
		goto c
	default:
	case 3:
		goto C
	}
	d2 = 1
	Fn13133(m, l0, f, l, d2, 0, d2)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
C:
	if g == 0 {
		goto E
	}
	if d == 0 {
		goto ah
	}
	jH = *(*int32)(unsafe.Add(a, uint32(g)+32))
	jI = *(*int32)(unsafe.Add(a, uint32(d)+32))
	jJ = Fn13175(m, jH, jI)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	switch jJ + 2 {
	case 0:
		goto c
	case 1:
		goto ah
	default:
	}
	d3 = 0
	Fn13133(m, l0, g, d, -1, d3, d3)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
ah:
	if l == 0 {
		goto F
	}
	jM = *(*int32)(unsafe.Add(a, uint32(g)+32))
	jN = *(*int32)(unsafe.Add(a, uint32(l)+32))
	jO = Fn13175(m, jM, jN)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	switch jO + 2 {
	case 0:
		goto c
	case 1:
		goto cm
	case 2:
		goto F
	default:
	}
cn:
	jR = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if jR == 0 {
		goto F
	}
	jS = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bO = 0
	Fn13022(m, l0, 1717, g, jS, 8610229, bO, bO, bO)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
F:
	if k == 0 {
		goto ai
	}
	jU = *(*int32)(unsafe.Add(a, uint32(g)+32))
	jV = *(*int32)(unsafe.Add(a, uint32(k)+32))
	jW = Fn13175(m, jU, jV)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	switch jW + 2 {
	case 0:
		goto c
	default:
	case 3:
		goto co
	}
ai:
	if j == 0 {
		goto aj
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(g)+32))
	j0 = *(*int32)(unsafe.Add(a, uint32(j)+32))
	j1 = Fn13175(m, jZ, j0)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	switch j1 + 2 {
	case 0:
		goto c
	case 1:
		goto cp
	default:
	}
aj:
	if n == 0 {
		goto E
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	j5 = *(*int32)(unsafe.Add(a, uint32(n)+32))
	j6 = Fn13175(m, j4, j5)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	switch j6 + 2 {
	case 0:
		goto c
	case 1:
		goto E
	default:
	}
	Fn13133(m, l0, g, n, -1, 0, 1)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
E:
	if e == 0 {
		goto G
	}
	if f == 0 {
		goto ak
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ka = *(*int32)(unsafe.Add(a, uint32(f)+32))
	kb = Fn13175(m, j9, ka)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	switch kb + 2 {
	case 0:
		goto c
	case 1:
		goto ak
	default:
	}
	d5 = 0
	Fn13133(m, l0, e, f, -1, d5, d5)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
ak:
	if j == 0 {
		goto H
	}
	ke = *(*int32)(unsafe.Add(a, uint32(e)+32))
	kf = *(*int32)(unsafe.Add(a, uint32(j)+32))
	kg = Fn13175(m, ke, kf)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	switch kg + 2 {
	case 0:
		goto c
	case 1:
		goto cq
	case 2:
		goto H
	default:
	}
cr:
	kj = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if kj == 0 {
		goto H
	}
	kk = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bR = 0
	Fn13022(m, l0, 1717, e, kk, 8610229, bR, bR, bR)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
H:
	if k == 0 {
		goto al
	}
	km = *(*int32)(unsafe.Add(a, uint32(e)+32))
	kn = *(*int32)(unsafe.Add(a, uint32(k)+32))
	ko = Fn13175(m, km, kn)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	switch ko + 2 {
	case 0:
		goto c
	default:
	case 3:
		goto cs
	}
al:
	if l == 0 {
		goto am
	}
	kr = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ks = *(*int32)(unsafe.Add(a, uint32(l)+32))
	kt = Fn13175(m, kr, ks)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	switch kt + 2 {
	case 0:
		goto c
	default:
	case 3:
		goto am
	}
	d7 = 1
	Fn13133(m, l0, e, l, d7, 0, d7)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
am:
	if n == 0 {
		goto G
	}
	kw = *(*int32)(unsafe.Add(a, uint32(e)+32))
	kx = *(*int32)(unsafe.Add(a, uint32(n)+32))
	ky = Fn13175(m, kw, kx)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	switch ky + 2 {
	case 0:
		goto c
	case 1:
		goto G
	default:
	}
	Fn13133(m, l0, e, n, -1, 0, 1)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
G:
	if ak == 0 {
		goto s
	}
	if ay == 0 {
		goto s
	}
	kB = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	kC = *(*int32)(unsafe.Add(a, uint32(ay)+32))
	kD = Fn13175(m, kB, kC)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	switch kD + 2 {
	case 0:
		goto c
	default:
	case 2:
		goto s
	case 3:
		goto ct
	}
cu:
	kG = *(*int32)(unsafe.Add(a, uint32(ay)+24))
	if kG == 0 {
		goto s
	}
	kH = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	bS = 0
	Fn13022(m, l0, 1717, ak, kH, 8610229, bS, bS, bS)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
s:
	if aj == 0 {
		goto t
	}
	if az == 0 {
		goto t
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	kK = *(*int32)(unsafe.Add(a, uint32(az)+32))
	kL = Fn13175(m, kJ, kK)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	switch kL + 2 {
	case 0:
		goto c
	default:
	case 2:
		goto t
	case 3:
		goto cv
	}
cw:
	kO = *(*int32)(unsafe.Add(a, uint32(az)+24))
	if kO == 0 {
		goto t
	}
	kP = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	bT = 0
	Fn13022(m, l0, 1717, aj, kP, 8610229, bT, bT, bT)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
t:
	if ak != 0 {
		goto cx
	}
	ba = ay
cy:
	if ba == 0 {
		goto I
	}
	if aj != 0 {
		goto cz
	}
	bb = az
cA:
	if bb == 0 {
		goto I
	}
	kR = *(*int32)(unsafe.Add(a, uint32(bb)+32))
	kS = *(*int32)(unsafe.Add(a, uint32(ba)+32))
	kT = Fn13175(m, kR, kS)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	switch kT + 2 {
	case 0:
		goto c
	default:
	case 3:
		goto cB
	}
I:
	ea = 0
	eb = *(*int32)(unsafe.Add(a, uint32(bA)+96))
	if eb == ea {
		eg = ea
		goto cC
	}
	ec = l1 + 96
	al = dH
	bc = eb
cD:
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(bd)))
	if bU&-2 == 1006 {
		aE = al
		goto k
	}
	ed = ec
cE:
	bV = *(*int32)(unsafe.Add(a, uint32(ed)))
	if bV == 0 {
		goto cF
	}
	ao = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	kW = *(*int32)(unsafe.Add(a, uint32(ao)))
	if kW != bU {
		ed = bV
		goto cE
	}
	if bU != 1008 {
		aE = al
		goto k
	}
	kX = *(*int32)(unsafe.Add(a, uint32(ao)+28))
	kY = *(*int32)(unsafe.Add(a, uint32(bd)+28))
	if kX < kY {
		goto cG
	}
cH:
	k1 = *(*int32)(unsafe.Add(a, uint32(bd)+24))
	if k1 == 0 {
		aE = al
		goto k
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(ao)+28))
	k3 = *(*int32)(unsafe.Add(a, uint32(bd)+28))
	if k2 == k3 {
		aE = al
		goto k
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	bX = 0
	Fn13022(m, l0, 1717, ao, k4, 8610229, bX, bX, bX)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	aE = al
k:
	ef = *(*int32)(unsafe.Add(a, uint32(bc)))
	if ef != 0 {
		al = aE
		bc = ef
		goto cD
	}
	bY = 0
W:
	eg = bY
cC:
	if eg == -1 {
		q = -1
		goto d
	}
cI:
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if b0&64 != 0 {
		aQ = 67108864
		goto u
	}
	if b0&128 != 0 {
		aR = bZ
		goto v
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if eh != 0 {
		goto cJ
	}
cK:
	el = l1
cL:
	be = *(*int32)(unsafe.Add(a, uint32(el)+64))
	if be == 0 {
		aR = bZ
		goto v
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(be)+88))
	if b2 == 45 {
		aR = bZ
		goto v
	}
	le = *(*int32)(unsafe.Add(a, uint32(be)))
	if le != 1 {
		el = be
		goto cL
	}
	switch b2 - 1 {
	case 0:
		goto cM
	case 1:
		aQ = 33554432
		goto u
	default:
	}
	if b2 != 46 {
		goto cN
	}
cM:
	aQ = 16777216
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = aQ | b0
	aR = 0
v:
	if aR == -1 {
		q = -1
		goto d
	}
	lf = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	bf = *(*int32)(unsafe.Add(a, uint32(lf)+48))
	em = 27
	en = int32(uint32(bf) >> (uint(em) % 32))
	eo = 1
	ep = en & int32(uint32(bf)>>28) & eo
	eq = en & int32(uint32(bf)>>21) & eo
	er = int32(uint32(bf&134217728) >> (uint(em) % 32))
	es = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if es != 0 {
		goto cO
	}
	b8 = er
	ey = eq
	ez = ep
cP:
	if ez != 0 {
		goto cQ
	}
cR:
	if ey == 0 {
		goto cS
	}
	lj = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = lj | 2097152
	if b8 == 0 {
		goto i
	}
	lk = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = lk | 134217728
i:
	goto b
bO:
	hV = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+96))
	if hW == 0 {
		goto cI
	}
	goto bP
bQ:
	bC = bB
cT:
	dF = *(*int32)(unsafe.Add(a, uint32(bC)))
	if dF != 0 {
		bC = dF
		goto cT
	}
	bD = bB
	K = i
	L = i
	N = i
	O = i
	P = i
	Q = i
	R = c
	S = c
	T = c
cU:
	U = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(U)))
	switch hX - 1000 {
	case 0:
		goto cV
	case 1:
		goto cW
	case 2:
		goto cX
	case 3:
		goto cY
	case 4:
		goto cZ
	case 5:
		goto c0
	default:
		r = K
		s = L
		t = N
		u = O
		v = P
		w = Q
		x = R
		y = S
		z = T
	case 9:
		goto c1
	case 10:
		goto c2
	case 11:
		goto c3
	}
f:
	dG = *(*int32)(unsafe.Add(a, uint32(bD)))
	if dG != 0 {
		bD = dG
		K = r
		L = s
		N = t
		O = u
		P = v
		Q = w
		R = x
		S = y
		T = z
		goto cU
	}
	dH = bC
	ag = r
	d = s
	e = t
	A = u
	f = v
	g = w
	ah = x
	aj = y
	ak = z
	goto bR
c0:
	r = K
	s = L
	t = N
	u = O
	v = P
	w = Q
	x = R
	y = U
	z = T
	goto f
cZ:
	r = K
	s = L
	t = N
	u = O
	v = P
	w = Q
	x = R
	y = S
	z = U
	goto f
cY:
	r = K
	s = L
	t = N
	u = O
	v = U
	w = Q
	x = R
	y = S
	z = T
	goto f
cX:
	r = K
	s = U
	t = N
	u = O
	v = P
	w = Q
	x = R
	y = S
	z = T
	goto f
c2:
	r = K
	s = L
	t = N
	u = O
	v = P
	w = Q
	x = U
	y = S
	z = T
	goto f
cW:
	r = K
	s = L
	t = N
	u = O
	v = P
	w = U
	x = R
	y = S
	z = T
	goto f
cV:
	r = K
	s = L
	t = U
	u = O
	v = P
	w = Q
	x = R
	y = S
	z = T
	goto f
c3:
	r = U
	s = L
	t = N
	u = O
	v = P
	w = Q
	x = R
	y = S
	z = T
	goto f
c1:
	r = K
	s = L
	t = N
	u = U
	v = P
	w = Q
	x = R
	y = S
	z = T
	goto f
bS:
	bE = dI
	V = c
	W = c
	X = c
	Y = c
	Z = c
	aa = c
	ab = c
	ac = c
	ad = c
c4:
	ae = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	hZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	switch hZ - 1000 {
	case 0:
		goto c5
	case 1:
		goto c6
	case 2:
		goto c7
	case 3:
		goto c8
	case 4:
		goto c9
	case 5:
		goto da
	default:
		B = V
		C = W
		D = X
		E = Y
		F = Z
		G = aa
		H = ab
		I = ac
		J = ad
	case 9:
		goto db
	case 10:
		goto dc
	case 11:
		goto dd
	}
g:
	dJ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if dJ != 0 {
		bE = dJ
		V = B
		W = C
		X = D
		Y = E
		Z = F
		aa = G
		ab = H
		ac = I
		ad = J
		goto c4
	}
	j = B
	k = C
	l = D
	n = E
	ax = F
	ay = G
	az = H
	aA = I
	aB = J
	goto bT
da:
	B = V
	C = W
	D = X
	E = Y
	F = Z
	G = aa
	H = ae
	I = ac
	J = ad
	goto g
c9:
	B = V
	C = W
	D = X
	E = Y
	F = Z
	G = ae
	H = ab
	I = ac
	J = ad
	goto g
c8:
	B = V
	C = W
	D = X
	E = ae
	F = Z
	G = aa
	H = ab
	I = ac
	J = ad
	goto g
c7:
	B = V
	C = ae
	D = X
	E = Y
	F = Z
	G = aa
	H = ab
	I = ac
	J = ad
	goto g
dc:
	B = V
	C = W
	D = X
	E = Y
	F = Z
	G = aa
	H = ab
	I = ae
	J = ad
	goto g
c6:
	B = V
	C = W
	D = ae
	E = Y
	F = Z
	G = aa
	H = ab
	I = ac
	J = ad
	goto g
c5:
	B = ae
	C = W
	D = X
	E = Y
	F = Z
	G = aa
	H = ab
	I = ac
	J = ad
	goto g
dd:
	B = V
	C = W
	D = X
	E = Y
	F = Z
	G = aa
	H = ab
	I = ac
	J = ae
	goto g
db:
	B = V
	C = W
	D = X
	E = Y
	F = ae
	G = aa
	H = ab
	I = ac
	J = ad
	goto g
bU:
	h4 = *(*int32)(unsafe.Add(a, uint32(dK<<2)+uint32(_consts[51])))
	dL = h4
	goto bV
bW:
	h6 = *(*int32)(unsafe.Add(a, uint32(dM<<2)+uint32(_consts[51])))
	dN = h6
	goto bX
bY:
	ia = *(*int32)(unsafe.Add(a, uint32(dO<<2)+uint32(_consts[51])))
	dP = ia
	goto bZ
b0:
	ic = *(*int32)(unsafe.Add(a, uint32(dQ<<2)+uint32(_consts[51])))
	dR = ic
	goto b1
an:
	bY = -1
	goto W
c:
	Fn12994(m, l0, 8508608, 8917360)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	goto an
b2:
	bH = 1
	Fn13133(m, l0, ag, aB, bH, bH, bH)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	goto b3
b4:
	dT = 1
	Fn13133(m, l0, ah, aA, -1, dT, dT)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	goto b5
b6:
	aC = A
	goto b7
b8:
	a8 = ag
	goto b9
ca:
	dU = 1
	Fn13133(m, l0, aC, a8, dU, dU, 0)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	goto aa
cb:
	a9 = ah
	goto cc
cd:
	Fn13133(m, l0, aC, a9, -1, 1, 0)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	goto z
ce:
	dV = 1
	Fn13133(m, l0, d, e, dV, dV, 0)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	goto ab
cf:
	dW = 1
	Fn13133(m, l0, d, k, -1, dW, dW)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	goto cg
ch:
	bL = 1
	Fn13133(m, l0, d, j, bL, bL, bL)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	goto ad
ci:
	dY = 1
	Fn13133(m, l0, f, g, dY, dY, 0)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	goto ae
cj:
	dZ = 1
	Fn13133(m, l0, f, n, -1, dZ, dZ)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	goto ck
cl:
	d0 = 1
	Fn13133(m, l0, f, k, -1, d0, d0)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	goto af
cm:
	bN = 1
	Fn13133(m, l0, g, l, bN, bN, bN)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	goto cn
co:
	d4 = 1
	Fn13133(m, l0, g, k, -1, d4, d4)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	goto ai
cp:
	bP = 1
	Fn13133(m, l0, g, j, bP, bP, bP)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	goto aj
cq:
	bQ = 1
	Fn13133(m, l0, e, j, bQ, bQ, bQ)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	goto cr
cs:
	d6 = 1
	Fn13133(m, l0, e, k, -1, d6, d6)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	goto al
ct:
	d8 = 1
	Fn13133(m, l0, ak, ay, -1, d8, d8)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	goto cu
cv:
	d9 = 1
	Fn13133(m, l0, aj, az, -1, d9, d9)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	goto cw
cx:
	ba = ak
	goto cy
cz:
	bb = aj
	goto cA
cB:
	Fn13133(m, l0, bb, ba, -1, 1, 0)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	goto I
cF:
	k6 = *(*int32)(unsafe.Add(a, _consts[50]))
	aD = m.T0[k6].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	if aD == 0 {
		goto de
	}
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(aD))) = ee
	k9 = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = k9
	if al == ee {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aD
dg:
	aE = aD
	goto k
cG:
	kZ = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	bW = 0
	Fn13022(m, l0, 1717, ao, kZ, 8813261, bW, bW, bW)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	goto cH
de:
	Fn13096(m, l0)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	goto an
df:
	*(*int32)(unsafe.Add(a, uint32(ec))) = aD
	goto dg
cJ:
	b1 = eh
dh:
	ei = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	lb = *(*int32)(unsafe.Add(a, uint32(ei)))
	if lb == 1008 {
		goto di
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b1)))
	if ek != 0 {
		b1 = ek
		goto dh
	}
	goto cK
di:
	lc = *(*int32)(unsafe.Add(a, uint32(ei)+28))
	ej = lc - 1
	if 3 <= uint32(ej) {
		aR = -1
		goto v
	}
	ld = *(*int32)(unsafe.Add(a, uint32(ej<<2)+uint32(_consts[52])))
	aQ = ld
	goto u
cN:
	aQ = 67108864
	goto u
cO:
	b3 = es
	et = er
	bg = eq
	b4 = ep
dj:
	lg = *(*int32)(unsafe.Add(a, uint32(b3)))
	switch lg - 1006 {
	case 0:
		eu = bg
		goto ao
	case 1:
		goto dk
	case 2:
		b5 = et
		b6 = bg
		b7 = b4
		goto dl
	default:
		ev = bg
		ew = b4
	}
dm:
	b5 = 1
	b6 = ev
	b7 = ew
dl:
	ex = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if ex != 0 {
		b3 = ex
		et = b5
		bg = b6
		b4 = b7
		goto dj
	}
	b8 = b5
	ey = b6
	ez = b7
	goto cP
ao:
	ev = eu
	ew = 1
	goto dm
dk:
	eu = 1
	goto ao
cQ:
	lh = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = lh | 268435456
	goto cR
ap:
	if eD == 1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = b9 | 136314880
	goto i
dn:
	eB = l1
do:
	ca = *(*int32)(unsafe.Add(a, uint32(eB)+64))
	eC = *(*int32)(unsafe.Add(a, uint32(ca)+88))
	if eC == 46 {
		goto i
	}
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+49)))
	if ll&64 == 0 {
		eB = ca
		goto do
	}
	eD = eC
	goto ap
cS:
	if b8 == 0 {
		goto i
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = b9 | 134217728
	if b9&256 == 0 {
		goto i
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if eA == 46 {
		goto i
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+49)))
	if li&64 != 0 {
		eD = eA
		goto ap
	}
	goto dn
aA:
	q = 0
	goto d
}
func Fn13053(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, eS, y, eT, b5, f, eU, b6, eV, eW, eX, eY, aW, eZ, e0, b7 int32
	var P, e1, e2, e3, e4, e5, e6, e7, e8, h, b8, b9, e9, am, ca, cb int32
	var fa, fb, fc, fd, cc, fe, ff, fg, fh, fi, an, cd, aX, fj, fk, fl int32
	var fm, fn, ce, fo, fp, fq, fr, ao, Q, fs, cf, ft, fu, fv, ap, aY int32
	var fw, cg, R, fx, fy, fz, fA, aZ, ch, ci, S, cj, fB, fC, ck, fD int32
	var fE, fF, fG, cl, fH, cm, fI, fJ, fK, aq, p, ar, cn, fL, fM, fN int32
	var fO, co, fP, fQ, fR, cp, fS, fT, fU, fV, cq, fW, fX, fY, fZ, as int32
	var f0, at, f1, cr, T, f2, cs, f3, f4, q, f5, f6, f7, ct, f8, f9 int32
	var ga, gb, gc, gd, ge, gf, gg, gh, gi, cu, gj, a0, gk, gl, gm, gn int32
	var a1, gp, gq, gr, gs, a2, gt, gu, o, au, gv, cv, cw, gw, gx, cx int32
	var cy, cz, cA, gy, gz, gA, cB, gB, a3, gC, gD, gE, cC, av, gF, gG int32
	var gH, cD, gI, z, H, a4, cE, cF, gJ, a5, gK, cG, cH, A, gL, a6 int32
	var U, gM, a7, cI, gN, cJ, cK, B, gO, a8, V, gP, gQ, cL, aw, gR int32
	var gS, gT, cM, gU, gV, cN, gW, gX, ax, gY, gZ, g0, g1, I, g2, g3 int32
	var g4, g5, g6, r, n, cO, g7, g8, g9, ha, hb, hc, hd, he, cP, hf int32
	var cQ, W, hg, hh, cR, a9, ba, cS, hi, hj, hk, X, hl, ay, hm, j int32
	var Y, cT, hn, cU, cV, cW, cX, bb, ho, hp, bc, hq, hr, bd, cY, az int32
	var hs, cZ, ht, hu, be, hv, J, bf, hw, bg, c0, hx, c1, hy, bh, c2 int32
	var c3, hz, hA, hB, c4, hC, c5, hD, bi, c6, hE, c7, hF, hG, hH, c8 int32
	var hI, Z, hJ, k, aa, c9, hK, da, bj, hL, hM, bk, hN, hO, bl, db int32
	var aA, hP, aB, hQ, ab, dc, hR, ac, aC, hS, dd, hT, hU, hV, hW, hX int32
	var s, b, de, hY, c, df, C, bm, dg, dh, hZ, h0, bn, di, bo, h1 int32
	var h2, dj, dk, bp, dl, h3, h4, dm, h5, h6, aD, h7, bq, h8, dn, h9 int32
	var ad, ia, br, ib, ic, id, ie, do, dp, dq, ig, ih, ii, dr, D, l int32
	var ds, ij, ik, il, im, dt, du, dv, bs, bt, dw, dx, in, dy, aE, aF int32
	var dz, dA, ae, af, bu, dB, io, ip, iq, bv, ir, is, bw, dC, it, iu int32
	var iv, bx, by, iw, dD, ix, bz, iy, bA, dE, iz, iA, bB, iB, iC, iD int32
	var dF, dG, bC, iE, bD, dH, iF, iG, iH, bE, iI, iJ, dI, bF, dJ, iK int32
	var iL, bG, iM, dK, iN, i, bH, iO, iP, iQ, dL, ag, iR, d, t, dM int32
	var ah, u, aG, ai, aH, bI, v, dN, dO, dP, K, aI, iS, bJ, iT, dQ int32
	var bK, iU, dR, iV, iW, iX, dS, iY, iZ, bL, i0, dT, i1, i2, i3, E int32
	var dU, dV, bM, i4, dW, dX, i5, bN, bO, dY, dZ, L, i6, d0, bP, i7 int32
	var i8, d1, d2, i9, ja, d3, d4, jb, jc, d5, d6, jd, d7, bQ, d8, d9 int32
	var ea, aJ, eb, bR, ec, ed, je, jf, bS, jg, ee, jh, ji, ef, w, jj int32
	var jk, eg, eh, bT, jl, ei, ej, jm, bU, bV, ek, N, jn, el, bW, jo int32
	var jp, em, en, jq, jr, eo, ep, js, jt, eq, er, ju, es, F, aK, et int32
	var e, eu, jv, jw, jx, ev, jy, bX, jz, jA, ew, ex, ey, jB, jC, aj int32
	var ez, aL, jD, jE, jF, aM, jG, jH, jI, aN, jJ, jK, jL, jM, jN, jO int32
	var jP, jQ, O, jR, jS, jT, jU, eA, jV, eB, eC, jW, jX, jY, jZ, j0 int32
	var j1, eD, j2, eE, j3, j4, eF, j5, j6, aO, bY, j7, eG, j8, j9, ak int32
	var aP, ka, kb, aQ, bZ, kc, eH, kd, ke, al, aR, kf, kg, aS, kh, aT int32
	var ki, kj, g, kk, kl, km, eI, kn, ko, b0, eJ, eK, b1, kp, eL, kq int32
	var kr, b2, eM, eN, b3, ks, b4, kt, ku, eO, kv, kw, aU, eP, kx, ky int32
	var kz, eQ, kA, kB, aV, eR, kC, kD, kE, kF, kG, G int32
	_, _ = e6, ga
	x = 0
	eS = m.G0
	y = eS - 16
	m.G0 = y
	eT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eT == 1 {
		G = x
		goto h
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if b5&4194304 != 0 {
		G = x
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = b5 | 4194304
	b6 = 0
	if f == b6 {
		goto aA
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if e4 == 1 {
		goto B
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+50)))
	if e5&64 != 0 {
		goto B
	}
	e6 = Fn13123(m, f, l0)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
B:
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+50)))
	if e8&128 != 0 {
		G = x
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	b8 = *(*int32)(unsafe.Add(a, uint32(h)))
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	switch b9 - 4 {
	case 0, 2:
		goto aB
	default:
	}
	if b8 == 5 {
		goto m
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if e9 == 45 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cb = *(*int32)(unsafe.Add(a, uint32(h)+112))
	if cb == 0 {
		goto aC
	}
	fa = Fn12689(m, 8389274)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	fc = Fn12703(m, fa, cb)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	cc = Fn12703(m, fc, 8389020)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	if am == 0 {
		eQ = cc
		goto C
	}
	ff = Fn12703(m, cc, am)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	aV = ff
aD:
	eR = 0
	Fn13022(m, l0, 3076, l1, ca, 8814217, aV, eR, eR)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	if aV == 0 {
		goto f
	}
	kD = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[kD].(func(*base.Module, int32))(m, aV)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
f:
	kF = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = kF | 8388608
	kG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = kG
h:
	m.G0 = y + 16
	return G
C:
	kA = Fn12703(m, eQ, 9247502)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	aV = kA
	goto aD
D:
	eP = 0
	Fn13022(m, l0, 3076, l1, b6, 8814099, aU, eP, eP)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	if aU == 0 {
		goto f
	}
	ky = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[ky].(func(*base.Module, int32))(m, aU)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	goto f
E:
	kv = Fn12703(m, eO, 9247502)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	aU = kv
	goto D
F:
	if b4 == 0 {
		goto f
	}
	kt = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[kt].(func(*base.Module, int32))(m, b4)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	goto f
G:
	b3 = 0
	Fn13022(m, l0, 3076, l1, b3, 8799051, eN, b3, b3)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	b4 = eM
	goto F
H:
	eM = b2
	eN = b2
	goto G
I:
	kq = Fn12703(m, eL, 9247502)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	b2 = kq
	goto H
J:
	b1 = 0
	Fn13022(m, l0, 3076, l1, b1, 8810296, eK, b1, b1)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	b4 = eJ
	goto F
K:
	eJ = b0
	eK = b0
	goto J
L:
	kn = Fn12703(m, eI, 9247502)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	b0 = kn
	goto K
b:
	km = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = km | 8388608
	G = -1
	goto h
aA:
	eV = Fn12689(m, 9299373)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	eX = Fn12703(m, eV, 8815868)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	aW = Fn12703(m, eX, 9344683)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch e0 - 1 {
	case 0:
		goto aE
	case 1:
		b7 = 1818
		goto M
	default:
	}
aF:
	if aW == 0 {
		goto b
	}
	e2 = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[e2].(func(*base.Module, int32))(m, aW)
	a = m.M
	e3 = m.ExcPending
	if e3 == 0 {
		goto b
	}
a:
	return 0
M:
	P = 0
	Fn12997(m, l0, 2, b7, P, P, aW, 8815114, P, P, P)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	goto aF
aE:
	b7 = 3069
	goto M
e:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if I == 0 {
		goto aG
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if g3 == 1 {
		goto N
	}
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+50)))
	if g4&64 != 0 {
		goto N
	}
	g5 = Fn13123(m, I, l0)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	if g5 == -1 {
		goto b
	}
N:
	r = *(*int32)(unsafe.Add(a, uint32(I)+116))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if n == 0 {
		W = x
		goto t
	}
	cO = l1 + 84
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	if g7&4 != 0 {
		goto aH
	}
	hc = Fn13049(m, l0, l1, cO, n, 0)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	if hc != -1 {
		W = x
		goto t
	}
	Fn12994(m, l0, 8544506, 8542656)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = 2
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if a4&4 != 0 {
		goto aI
	}
	cE = 1
	cF = a4 & cE
	gJ = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if gJ == cE {
		goto aJ
	}
	if cF != 0 {
		goto aK
	}
aL:
	a5 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if a5 == 0 {
		goto O
	}
	gK = *(*int32)(unsafe.Add(a, uint32(a5)))
	if gK != 8 {
		goto O
	}
	cG = 0
	cH = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch cH - 2 {
	case 0, 19, 20, 21, 22:
		goto aM
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		a6 = cG
		goto P
	case 2, 3, 12:
		A = 36
		goto j
	case 4, 5, 6:
		goto aN
	case 13:
		goto aO
	case 14:
		goto aP
	case 15, 23:
		goto aQ
	case 24:
		goto aR
	default:
	}
	if cH != 2000 {
		a6 = cG
		goto P
	}
aR:
	A = 20
j:
	gL = *(*int32)(unsafe.Add(a, uint32(l1+A)))
	a6 = gL
P:
	U = 0
	Fn12996(m, l0, 3091, a6, U, 8522460, U, U, U, U)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	goto e
Q:
	gE = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cC = 1
	av = Fn13112(m, l0, gE, cC, cC)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	gH = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cD = Fn13116(m, l0, gG, 6, gH)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = cD
	if cD == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = av
	z = av
	H = 1
	goto i
aS:
	a3 = 0
	gC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn13022(m, l0, 3069, l1, a3, 8810682, gC, a3, a3)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	goto b
aT:
	cB = 0
	Fn13022(m, l0, 3076, l1, ca, 8814217, am, cB, cB)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	goto f
m:
	if b9 == 4 {
		goto aU
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if o != 0 {
		goto aV
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if cz&1 != 0 {
		goto Q
	}
	cA = cz
aW:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = 1
	if cA&4 != 0 {
		goto e
	}
	gy = *(*int32)(unsafe.Add(a, uint32(f)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(f)+104))
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = gA
	goto e
aB:
	switch b8 - 1 {
	case 0:
		goto aX
	default:
	case 3:
		goto R
	}
aY:
	fr = *(*int32)(unsafe.Add(a, uint32(h)+52))
	switch fr - 3 {
	case 0:
		goto aZ
	case 1, 3:
		goto a0
	default:
	}
	fK = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	aq = fK
u:
	p = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+112))
	if aq&4 != 0 {
		goto a1
	}
	if ar == 0 {
		goto a2
	}
	fS = Fn12689(m, 8389274)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	fU = Fn12703(m, fS, ar)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	cq = Fn12703(m, fU, 8389020)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	if p == 0 {
		eI = cq
		goto L
	}
	fX = Fn12703(m, cq, p)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	b0 = fX
	goto K
aC:
	if am != 0 {
		goto aT
	}
	eQ = 0
	goto C
R:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	if fi&2 != 0 {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(h)+112))
	if cd == 0 {
		goto a3
	}
	fk = Fn12689(m, 8389274)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	fm = Fn12703(m, fk, cd)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	ce = Fn12703(m, fm, 8389020)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	if an == 0 {
		eO = ce
		goto E
	}
	fp = Fn12703(m, ce, an)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	aU = fp
	goto D
aX:
	fh = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if fh == 45 {
		goto aY
	}
	goto R
a3:
	if an == 0 {
		goto a4
	}
	aX = 0
	Fn13022(m, l0, 3076, l1, aX, 8814099, an, aX, aX)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	goto f
a4:
	eO = 0
	goto E
a0:
	fZ = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if fZ == 0 {
		goto aS
	}
	goto m
aZ:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if ao&4 == 0 {
		aq = ao
		goto u
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if Q == 0 {
		goto v
	}
	fs = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if fs == 0 {
		goto v
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if cf == 0 {
		goto v
	}
	ft = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 2 < uint32(ft-6) {
		aq = ao
		goto u
	}
	fu = m.G0
	m.G0 = fu - 32
	fv = m.G0
	if fv < 0 {
		goto a5
	}
	ap = 1
	aY = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if aY == 0 {
		S = ap
		goto o
	}
	fw = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if fw == 0 {
		S = ap
		goto o
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if cg == 0 {
		S = ap
		goto o
	}
	R = cg
a6:
	fx = *(*int32)(unsafe.Add(a, uint32(R)+12))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	switch fy - 2 {
	case 0, 12:
		goto a7
	default:
	}
	fA = Fn13128(m, R)
	a = m.M
	aZ = base.B2i32(fA == 0)
a8:
	ch = *(*int32)(unsafe.Add(a, uint32(aY)))
	if ch == 7 {
		goto a9
	}
	if aZ == 0 {
		goto S
	}
	S = 0
o:
	cj = S
ba:
	fB = m.G0
	m.G0 = fB + 32
	if cj == 0 {
		aq = ao
		goto u
	}
v:
	fC = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if fC != 0 {
		goto m
	}
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ck
	fD = *(*int32)(unsafe.Add(a, uint32(h)+112))
	fE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	fF = Fn13003(m, y+12, fD, fE)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	cl = 0
	Fn13022(m, l0, 3076, l1, ck, 8810164, fF, cl, cl)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if cm == 0 {
		goto f
	}
	fI = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[fI].(func(*base.Module, int32))(m, cm)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	goto f
a5:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	cj = base.B2i32(ch != 7)
	goto ba
a7:
	fz = *(*int32)(unsafe.Add(a, uint32(R)+16))
	aZ = base.B2i32(fz != 0)
	goto a8
S:
	ci = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if ci != 0 {
		R = ci
		goto a6
	}
	goto bb
a9:
	if aZ == 0 {
		S = ap
		goto o
	}
	goto S
a1:
	if ar == 0 {
		goto bc
	}
	fL = Fn12689(m, 8389274)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	fN = Fn12703(m, fL, ar)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	co = Fn12703(m, fN, 8389020)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	if p == 0 {
		eL = co
		goto I
	}
	fQ = Fn12703(m, co, p)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	b2 = fQ
	goto H
bc:
	cn = 0
	if p != 0 {
		eM = cn
		eN = p
		goto G
	}
	eL = cn
	goto I
a2:
	cp = 0
	if p != 0 {
		eJ = cp
		eK = p
		goto J
	}
	eI = cp
	goto L
aU:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if as != 5 {
		goto bd
	}
be:
	at = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if at == 0 {
		goto T
	}
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	if f1&4 == 0 {
		goto T
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if cr != 0 {
		goto bf
	}
	T = at
bg:
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cs = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	f4 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	q = Fn13099(m, l0, f2, 4, cs, f3, f4, cs)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	*(*int32)(unsafe.Add(a, uint32(q)+68)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	*(*int32)(unsafe.Add(a, uint32(q)+96)) = f7
	*(*int32)(unsafe.Add(a, uint32(q))) = 4
	*(*int32)(unsafe.Add(a, uint32(q)+64)) = T
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = q
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = ct
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = ct
	f8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if f8 == 1 {
		goto U
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+50)))
	if f9&64 != 0 {
		goto U
	}
	ga = Fn13123(m, T, l0)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
U:
	gc = Fn13050(m, l0, q)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	if gc == -1 {
		goto b
	}
	ge = Fn13052(m, l0, q)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	switch ge + 1 {
	case 0:
		goto b
	case 1:
		goto e
	default:
		goto f
	}
p:
	switch as - 1 {
	case 0:
		goto bh
	default:
	case 3:
		goto V
	}
W:
	a2 = 0
	gt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn13022(m, l0, 3069, l1, a2, 8801702, gt, a2, a2)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	goto b
bd:
	f0 = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if f0 != 45 {
		goto p
	}
	goto be
T:
	if as != 5 {
		goto bi
	}
bj:
	gh = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if gh != 3 {
		goto X
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	if gi&4 == 0 {
		goto X
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if cu != 0 {
		goto bk
	}
bl:
	a0 = 0
	gk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn13022(m, l0, 3069, l1, a0, 9257224, gk, a0, a0)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	goto b
bf:
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = 0
	T = cr
	goto bg
bi:
	gg = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if gg != 45 {
		goto p
	}
	goto bj
X:
	if as != 5 {
		goto bm
	}
bn:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	if gn&2 == 0 {
		goto p
	}
	if at == 0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = at
	goto e
bk:
	gj = *(*int32)(unsafe.Add(a, uint32(cu)+64))
	if gj != 0 {
		goto e
	}
	goto bl
bm:
	gm = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if gm != 45 {
		goto p
	}
	goto bn
bo:
	a1 = 0
	gp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn13022(m, l0, 3069, l1, a1, 8810836, gp, a1, a1)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	goto b
V:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	if gs&2 == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = f
	goto e
bh:
	gr = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if gr == 45 {
		goto W
	}
	goto V
aV:
	au = 0
	gv = *(*int32)(unsafe.Add(a, uint32(o)))
	if gv != 25 {
		z = o
		H = au
		goto i
	}
	cv = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	switch cw - 6 {
	case 0, 2:
	case 1:
		goto bp
	default:
		z = o
		H = au
		goto i
	}
bq:
	gx = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	if gx != 0 {
		z = o
		H = au
		goto i
	}
	cx = 1
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if cy&cx == 0 {
		cA = cy
		goto aW
	}
	if cw == 6 {
		z = o
		H = cx
		goto i
	}
	goto Q
bp:
	gw = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if gw != 0 {
		z = o
		H = au
		goto i
	}
	goto bq
aI:
	if a4&1 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = 3
	goto e
aJ:
	if cF == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = 3
	goto e
aK:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = 3
	goto aL
O:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if a7 == 0 {
		goto Y
	}
	cI = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	if cI == 0 {
		goto Z
	}
	gN = *(*int32)(unsafe.Add(a, uint32(cI)))
	if gN != 8 {
		goto Z
	}
	cJ = 0
	cK = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch cK - 2 {
	case 0, 19, 20, 21, 22:
		goto br
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		a8 = cJ
		goto aa
	case 2, 3, 12:
		B = 36
		goto k
	case 4, 5, 6:
		goto bs
	case 13:
		goto bt
	case 14:
		goto bu
	case 15, 23:
		goto bv
	case 24:
		goto bw
	default:
	}
	if cK != 2000 {
		a8 = cJ
		goto aa
	}
bw:
	B = 20
k:
	gO = *(*int32)(unsafe.Add(a, uint32(l1+B)))
	a8 = gO
aa:
	V = 0
	Fn12996(m, l0, 3091, a8, V, 8522201, V, V, V, V)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	goto e
aP:
	A = 32
	goto j
aN:
	A = 16
	goto j
aQ:
	A = 24
	goto j
aM:
	A = 12
	goto j
aO:
	A = 52
	goto j
Y:
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = a7
	goto e
Z:
	if H != 0 {
		goto Y
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cL = 1
	aw = Fn13112(m, l0, gQ, cL, cL)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	if aw == 0 {
		goto b
	}
	gS = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	gT = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cM = Fn13116(m, l0, gS, 6, gT)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = cM
	if cM == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = aw
	gV = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cN = *(*int32)(unsafe.Add(a, uint32(f)+28))
	gW = *(*int32)(unsafe.Add(a, uint32(cN)+16))
	gX = *(*int32)(unsafe.Add(a, uint32(cN)+20))
	ax = Fn13112(m, l0, gV, gW, gX)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	*(*int32)(unsafe.Add(a, uint32(gZ)+12)) = ax
	if ax == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = z
	g0 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+12))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = g1
	goto e
bu:
	B = 32
	goto k
bs:
	B = 16
	goto k
bv:
	B = 24
	goto k
br:
	B = 12
	goto k
bt:
	B = 52
	goto k
aG:
	Fn12994(m, l0, 8544506, 8813091)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	goto b
t:
	if r == 0 {
		ac = n
		goto w
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	if hg&4 == 0 {
		goto bx
	}
	if n != 0 {
		goto by
	}
	be = 0
bz:
	hv = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if hv <= 0 {
		ac = n
		goto w
	}
	J = n
	bf = x
bA:
	hw = *(*int32)(unsafe.Add(a, uint32(r)))
	bg = *(*int32)(unsafe.Add(a, uint32(hw+bf<<2)))
	if W == 0 {
		goto ab
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if c0 <= 0 {
		goto ab
	}
	hx = *(*int32)(unsafe.Add(a, uint32(W)))
	c1 = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	hy = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	bh = hx
	c2 = c0
bB:
	c3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	hz = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	if hz == hy {
		goto bC
	}
bD:
	c4 = c2 - 1
	if c4 != 0 {
		bh = bh + 4
		c2 = c4
		goto bB
	}
ab:
	if base.B2i32(be <= 0) == 0 {
		goto bE
	}
bF:
	if J == 0 {
		goto bG
	}
	k = J
bH:
	aa = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if c9 < aa {
		goto bI
	}
	if aa <= 0 {
		goto bJ
	}
	if 536870911 < uint32(aa) {
		goto ac
	}
	da = 1
	bj = int32(uint32(aa+da)>>(uint(da)%32)) + aa
bK:
	hL = *(*int32)(unsafe.Add(a, uint32(k)))
	hM = *(*int32)(unsafe.Add(a, _consts[53]))
	bk = m.T0[hM].(func(*base.Module, int32, int32) int32)(m, hL, bj<<2)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	if bk == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(k))) = bk
	hO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bl = hO
	db = bk
bL:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bl + 1
	*(*int32)(unsafe.Add(a, uint32(db+bl<<2))) = bg
	ab = k
x:
	dc = bf + 1
	hR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if dc < hR {
		J = ab
		bf = dc
		goto bA
	}
	ac = ab
w:
	if ac == 0 {
		goto ad
	}
	aC = ac
bM:
	hS = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if hS != 0 {
		goto ad
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aC)))
	if dd != 0 {
		goto bN
	}
bO:
	hV = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[hV].(func(*base.Module, int32))(m, aC)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+116)) = 0
ad:
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	if hX&2 == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(I)+84))
	if s == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if b != 0 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = s
c:
	dK = 0
	iN = m.G0
	i = iN - 16
	m.G0 = i
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if bH == dK {
		goto y
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bH)))
	switch iO - 1 {
	case 0:
		goto bQ
	default:
	case 3:
		goto ae
	}
y:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if d == 0 {
		goto af
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t < 2 {
		goto af
	}
	dM = t << 2
	ah = t - 1
	u = t
	aG = dM
	ai = dK
	aH = 0 - t
	bI = dM - 8
	v = x
bR:
	dN = ai - t
	dO = *(*int32)(unsafe.Add(a, uint32(d)))
	dP = 1
	K = u - dP
	aI = *(*int32)(unsafe.Add(a, uint32(dO+K<<2)))
	if u == dP {
		goto bS
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	iT = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	dQ = ah
	bK = dO + bI
bT:
	iU = *(*int32)(unsafe.Add(a, uint32(bK)))
	dR = *(*int32)(unsafe.Add(a, uint32(iU)+12))
	iV = *(*int32)(unsafe.Add(a, uint32(dR)+8))
	if iT != iV {
		goto ag
	}
	iW = *(*int32)(unsafe.Add(a, uint32(bJ)+56))
	iX = *(*int32)(unsafe.Add(a, uint32(dR)+56))
	if iW != iX {
		goto ag
	}
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = dS
	iY = Fn13038(m, i+12, aI)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	bL = 0
	Fn12996(m, l0, 3087, dS, l1, 8567596, iY, bL, bL, bL)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if dT != 0 {
		goto bU
	}
bV:
	i3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if i3 == 0 {
		goto ah
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if E < u {
		goto ah
	}
	if E == u {
		bQ = K
		goto ai
	}
	if (E+dN)&3 != 0 {
		goto bW
	}
	bO = K
bX:
	dY = E - 1
	if 4294967292 < uint32(t-(E+ai)) {
		bQ = dY
		goto ai
	}
	dZ = bO ^ -1 + E
	L = bO << 2
bY:
	i6 = *(*int32)(unsafe.Add(a, uint32(d)))
	d0 = i6 + L
	bP = 4
	i7 = *(*int32)(unsafe.Add(a, uint32(d0+bP)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(d)))
	d1 = i8 + L
	d2 = 8
	i9 = *(*int32)(unsafe.Add(a, uint32(d1+d2)))
	*(*int32)(unsafe.Add(a, uint32(d1+bP))) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(d)))
	d3 = ja + L
	d4 = 12
	jb = *(*int32)(unsafe.Add(a, uint32(d3+d4)))
	*(*int32)(unsafe.Add(a, uint32(d3+d2))) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(d)))
	d5 = jc + L
	d6 = 16
	jd = *(*int32)(unsafe.Add(a, uint32(d5+d6)))
	*(*int32)(unsafe.Add(a, uint32(d5+d4))) = jd
	d7 = dZ - bP
	if d7 != 0 {
		dZ = d7
		L = L + d6
		goto bY
	}
	bQ = dY
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bQ
	F = v
l:
	aK = 1
	et = 4
	if aK < u {
		ah = ah - aK
		u = K
		aG = aG - et
		ai = ai + aK
		aH = aH + aK
		bI = bI - et
		v = F
		goto bR
	}
af:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	eu = *(*int32)(unsafe.Add(a, uint32(e)))
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	if jv&2 != 0 {
		goto bZ
	}
	if eu == 5 {
		goto aj
	}
	jE = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if jE == 45 {
		goto aj
	}
	jF = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aM = 0
	Fn12996(m, l0, 1787, jF, l1, 8810414, aM, aM, aM, aM)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
g:
	kj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = kj
d:
	m.G0 = i + 16
	switch g + 1 {
	case 0:
		goto b
	case 1:
		goto b0
	default:
		goto f
	}
b1:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	hf = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	if hf != 0 {
		goto b2
	}
	cQ = 0
b3:
	W = cQ
	goto t
aH:
	g8 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	g9 = Fn13049(m, l0, l1, cO, n, g8)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	if g9 != -1 {
		goto b1
	}
	Fn12994(m, l0, 8544506, 8542656)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	goto b
b2:
	cQ = cP
	goto b3
bx:
	hh = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if hh <= 0 {
		ac = n
		goto w
	}
	cR = 0
	a9 = cR
	ba = n
	cS = cR
b4:
	hi = *(*int32)(unsafe.Add(a, uint32(r)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi+a9)))
	if ba == 0 {
		goto b5
	}
	j = ba
b6:
	Y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if cT < Y {
		goto b7
	}
	if Y <= 0 {
		goto b8
	}
	if 536870911 < uint32(Y) {
		goto ak
	}
	cX = 1
	bb = int32(uint32(Y+cX)>>(uint(cX)%32)) + Y
b9:
	ho = *(*int32)(unsafe.Add(a, uint32(j)))
	hp = *(*int32)(unsafe.Add(a, _consts[53]))
	bc = m.T0[hp].(func(*base.Module, int32, int32) int32)(m, ho, bb<<2)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	if bc == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(j))) = bc
	hr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bd = hr
	cY = bc
ca:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bd + 1
	*(*int32)(unsafe.Add(a, uint32(cY+bd<<2))) = hj
cb:
	cZ = cS + 1
	ht = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if cZ < ht {
		a9 = a9 + 4
		ba = j
		cS = cZ
		goto b4
	}
	aC = j
	goto bM
b5:
	hk = *(*int32)(unsafe.Add(a, _consts[50]))
	X = m.T0[hk].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	if X != 0 {
		*(*int32)(unsafe.Add(a, uint32(X)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(X))) = 0
		*(*int32)(unsafe.Add(a, uint32(l1)+116)) = X
		j = X
		goto b6
	}
	ay = 0
	Fn12269(m, ay, ay, ay, 16, ay)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+116)) = 0
	goto b
ak:
	az = 0
	Fn12269(m, az, az, az, 16, az)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	goto cb
b7:
	hn = *(*int32)(unsafe.Add(a, uint32(j)))
	bd = cT
	cY = hn
	goto ca
b8:
	cU = 1
	cV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if cV <= cU {
		goto cc
	}
	cW = cV
cd:
	bb = cW
	goto b9
cc:
	cW = cU
	goto cd
by:
	hu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	be = hu
	goto bz
bC:
	hA = *(*int32)(unsafe.Add(a, uint32(c1)+56))
	hB = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	if hA == hB {
		ab = J
		goto x
	}
	goto bD
bE:
	hC = *(*int32)(unsafe.Add(a, uint32(J)))
	c5 = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	bi = hC
	c6 = be
ce:
	hE = *(*int32)(unsafe.Add(a, uint32(bi)))
	c7 = *(*int32)(unsafe.Add(a, uint32(hE)+12))
	hF = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	if hF == hD {
		goto cf
	}
cg:
	c8 = c6 - 1
	if c8 != 0 {
		bi = bi + 4
		c6 = c8
		goto ce
	}
	goto bF
cf:
	hG = *(*int32)(unsafe.Add(a, uint32(c5)+56))
	hH = *(*int32)(unsafe.Add(a, uint32(c7)+56))
	if hG == hH {
		ab = J
		goto x
	}
	goto cg
ac:
	aB = 0
	Fn12269(m, aB, aB, aB, 16, aB)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	ab = k
	goto x
ch:
	aA = 0
	Fn12269(m, aA, aA, aA, 16, aA)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+116)) = 0
	goto b
bG:
	hI = *(*int32)(unsafe.Add(a, _consts[50]))
	Z = m.T0[hI].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	if Z == 0 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(Z))) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+116)) = Z
	k = Z
	goto bH
bI:
	hK = *(*int32)(unsafe.Add(a, uint32(k)))
	bl = c9
	db = hK
	goto bL
bJ:
	bj = 2
	goto bK
bN:
	hT = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[hT].(func(*base.Module, int32))(m, dd)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	goto bO
bP:
	de = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hY = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if de == hY {
		goto ci
	}
	if de != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	dk = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if dk != 0 {
		goto cj
	}
ck:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dm == 0 {
		goto c
	}
	h5 = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[h5].(func(*base.Module, int32))(m, dm)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto c
q:
	if c == 0 {
		goto al
	}
	if C == 0 {
		goto al
	}
	aD = C
cl:
	h7 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	bq = c
cm:
	h8 = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if h7 == h8 {
		goto cn
	}
	dn = *(*int32)(unsafe.Add(a, uint32(bq)))
	if dn != 0 {
		bq = dn
		goto cm
	}
	h9 = *(*int32)(unsafe.Add(a, _consts[50]))
	ad = m.T0[h9].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	if ad == 0 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = 0
	ih = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	*(*int32)(unsafe.Add(a, uint32(ad))) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ii
cn:
	dr = *(*int32)(unsafe.Add(a, uint32(aD)))
	if dr != 0 {
		aD = dr
		goto cl
	}
	goto c
ci:
	c = *(*int32)(unsafe.Add(a, uint32(b)+32))
	df = 0
	C = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if base.B2i32(c == df) == base.B2i32(C != df) {
		goto q
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dg = 0
	dh = *(*int32)(unsafe.Add(a, uint32(s)+36))
	if base.B2i32(bm == dg) == base.B2i32(dh != dg) {
		goto q
	}
	if bm != 0 {
		goto cp
	}
cq:
	if c == 0 {
		goto c
	}
	bn = c
cr:
	di = s + 32
cs:
	bo = *(*int32)(unsafe.Add(a, uint32(di)))
	if bo == 0 {
		goto q
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if h1 != h2 {
		di = bo
		goto cs
	}
	dj = *(*int32)(unsafe.Add(a, uint32(bn)))
	if dj != 0 {
		bn = dj
		goto cr
	}
	goto c
cp:
	hZ = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	if hZ != h0 {
		goto q
	}
	goto cq
cj:
	bp = dk
ct:
	dl = *(*int32)(unsafe.Add(a, uint32(bp)))
	h3 = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[h3].(func(*base.Module, int32))(m, bp)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	if dl != 0 {
		bp = dl
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto ck
al:
	D = *(*int32)(unsafe.Add(a, uint32(s)+36))
	l = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if l == 0 {
		goto z
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if D == 0 {
		goto am
	}
	ij = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if ds == ij {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 0
	goto c
co:
	br = 0
	if l0 != 0 {
		goto cu
	}
	do = br
	dp = br
	dq = br
cv:
	Fn12269(m, dp, do, dq, 16, 0)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	goto b
cu:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	ib = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ib + 1
	ic = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	id = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ie = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	do = ie
	dp = id
	dq = ic
	goto cv
an:
	bC = dG
cw:
	iE = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if iE == 0 {
		goto cx
	}
	dI = *(*int32)(unsafe.Add(a, uint32(bC)))
	if dI != 0 {
		bC = dI
		goto cw
	}
	if l != 0 {
		goto c
	}
	if c != 0 {
		goto cy
	}
cz:
	bG = Fn13121(m, l0)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bG
	if bG == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = 0
	goto c
cA:
	if c != 0 {
		goto cB
	}
	dF = C
cC:
	dG = dF
	goto an
ao:
	dv = 0
	bs = dv
	bt = dt
	dw = dv
cD:
	dx = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if dx == 0 {
		goto cE
	}
	in = *(*int32)(unsafe.Add(a, uint32(du)+4))
	if dx == in {
		goto cF
	}
	dy = bs
cG:
	aE = dy
	aF = dw
cH:
	if aE == 0 {
		goto ap
	}
	if aF == 0 {
		goto ap
	}
	dz = 1
	ae = dz
	af = dz
cI:
	if ae == 0 {
		goto aq
	}
	if af == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	if c != 0 {
		goto cJ
	}
	bv = l
cK:
	if bv == 0 {
		goto c
	}
	ir = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[ir].(func(*base.Module, int32))(m, bv)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto c
ar:
	dt = c
	du = D
	goto ao
cL:
	if c == 0 {
		dt = C
		du = l
		goto ao
	}
	goto ar
z:
	if D == 0 {
		goto as
	}
	if c == 0 {
		goto as
	}
	ik = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if ik != 0 {
		goto ar
	}
as:
	if l == 0 {
		goto at
	}
	if C == 0 {
		goto at
	}
	il = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if il == 0 {
		goto cA
	}
at:
	if D == 0 {
		goto c
	}
	if c == 0 {
		goto c
	}
	im = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if im == 0 {
		dG = c
		goto an
	}
	goto c
am:
	if C == 0 {
		goto z
	}
	if ds != 0 {
		goto cL
	}
	goto z
cE:
	aE = bs
	aF = 1
	goto cH
cF:
	dy = 1
	goto cG
ap:
	dA = *(*int32)(unsafe.Add(a, uint32(bt)))
	if dA != 0 {
		bs = aE
		bt = dA
		dw = aF
		goto cD
	}
	ae = aE
	af = aF
	goto cI
aq:
	if ae == 0 {
		goto au
	}
	if af != 0 {
		goto au
	}
	if c != 0 {
		goto cM
	}
	bx = l
cN:
	if bx == 0 {
		goto cO
	}
	dD = bx
cP:
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = 0
	goto c
cJ:
	bu = c
cQ:
	dB = *(*int32)(unsafe.Add(a, uint32(bu)))
	io = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[io].(func(*base.Module, int32))(m, bu)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	if dB != 0 {
		bu = dB
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	iq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bv = iq
	goto cK
au:
	if ae != 0 {
		goto av
	}
	if af == 0 {
		goto av
	}
	ix = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(y))) = 0
	bz = 0
	Fn13013(m, l0, ix, 1794, 2, bz, bz, bz, 9342778, y)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	goto c
cM:
	bw = c
cR:
	dC = *(*int32)(unsafe.Add(a, uint32(bw)))
	it = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[it].(func(*base.Module, int32))(m, bw)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	if dC != 0 {
		bw = dC
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	iv = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bx = iv
	goto cN
cO:
	by = Fn13121(m, l0)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = by
	if by == 0 {
		goto b
	}
	dD = by
	goto cP
av:
	if l != 0 {
		goto c
	}
	if ae != 0 {
		goto c
	}
	if af != 0 {
		goto c
	}
	if c != 0 {
		goto cS
	}
cT:
	bB = Fn13121(m, l0)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bB
	if bB == 0 {
		goto b
	}
	iC = *(*int32)(unsafe.Add(a, uint32(s)+36))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+4))
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = iD
	goto c
cS:
	bA = c
cU:
	dE = *(*int32)(unsafe.Add(a, uint32(bA)))
	iz = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[iz].(func(*base.Module, int32))(m, bA)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	if dE != 0 {
		bA = dE
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto cT
cB:
	dF = c
	goto cC
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	if c != 0 {
		goto cV
	}
	bE = l
cW:
	if bE == 0 {
		goto c
	}
	iI = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[iI].(func(*base.Module, int32))(m, bE)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto c
cV:
	bD = c
cX:
	dH = *(*int32)(unsafe.Add(a, uint32(bD)))
	iF = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[iF].(func(*base.Module, int32))(m, bD)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	if dH != 0 {
		bD = dH
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	iH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bE = iH
	goto cW
cy:
	bF = c
cY:
	dJ = *(*int32)(unsafe.Add(a, uint32(bF)))
	iK = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[iK].(func(*base.Module, int32))(m, bF)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	if dJ != 0 {
		bF = dJ
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto cz
ae:
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	if iQ&2 != 0 {
		goto y
	}
	dL = 3076
	ag = 0
	Fn12996(m, l0, dL, ag, l1, 9267214, ag, ag, ag, ag)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	g = dL
	goto d
bQ:
	iP = *(*int32)(unsafe.Add(a, uint32(bH)+88))
	if iP == 45 {
		goto y
	}
	goto ae
aw:
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+48))
	if ea == 0 {
		F = v
		goto l
	}
	aJ = ea
cZ:
	eb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if eb == 5 {
		F = v
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aJ)+88))
	if bR == 45 {
		F = v
		goto l
	}
	if eb == 1 {
		goto c0
	}
c1:
	ec = *(*int32)(unsafe.Add(a, uint32(aJ)+28))
	if ec != 0 {
		aJ = ec
		goto cZ
	}
	F = v
	goto l
bS:
	iS = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	d9 = iS
	goto aw
c2:
	d9 = bJ
	goto aw
ag:
	d8 = dQ - 1
	if 0 < d8 {
		dQ = d8
		bK = bK - 4
		goto bT
	}
	goto c2
bU:
	i1 = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[i1].(func(*base.Module, int32))(m, dT)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	goto bV
ah:
	g = -1
	goto d
bW:
	dU = 0
	dV = dU
	bM = aG
c3:
	i4 = *(*int32)(unsafe.Add(a, uint32(d)))
	dW = i4 + bM
	dX = 4
	i5 = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dW-dX))) = i5
	bN = dV - 1
	if dU-(E+aH)&3 != bN {
		dV = bN
		bM = bM + dX
		goto c3
	}
	bO = ah - bN
	goto bX
c4:
	if v == 0 {
		goto A
	}
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ed
	je = Fn13038(m, i+12, aI)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	bS = 0
	Fn12996(m, l0, 3087, ed, l1, 8458422, je, bS, bS, bS)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	ee = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ee != 0 {
		goto c5
	}
c6:
	ef = *(*int32)(unsafe.Add(a, uint32(d)))
	if ef == 0 {
		goto ax
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if w < u {
		goto ax
	}
	if w == 1 {
		goto c7
	}
	if w != u {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = K
A:
	F = 1
	goto l
c0:
	if bR == 23 {
		goto c4
	}
	if bR == 46 {
		F = v
		goto l
	}
	goto c1
c5:
	jh = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[jh].(func(*base.Module, int32))(m, ee)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	goto c6
ax:
	g = -1
	goto d
c7:
	jj = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[jj].(func(*base.Module, int32))(m, ef)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	goto A
c8:
	if (w+dN)&3 != 0 {
		goto c9
	}
	bV = K
da:
	if uint32(t-(w+ai)) <= 4294967292 {
		goto db
	}
dc:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w - 1
	goto A
c9:
	eg = 0
	eh = eg
	bT = aG
dd:
	jl = *(*int32)(unsafe.Add(a, uint32(d)))
	ei = jl + bT
	ej = 4
	jm = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ei-ej))) = jm
	bU = eh - 1
	if eg-(w+aH)&3 != bU {
		eh = bU
		bT = bT + ej
		goto dd
	}
	bV = ah - bU
	goto da
db:
	ek = bV ^ -1 + w
	N = bV << 2
de:
	jn = *(*int32)(unsafe.Add(a, uint32(d)))
	el = jn + N
	bW = 4
	jo = *(*int32)(unsafe.Add(a, uint32(el+bW)))
	*(*int32)(unsafe.Add(a, uint32(el))) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(d)))
	em = jp + N
	en = 8
	jq = *(*int32)(unsafe.Add(a, uint32(em+en)))
	*(*int32)(unsafe.Add(a, uint32(em+bW))) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(d)))
	eo = jr + N
	ep = 12
	js = *(*int32)(unsafe.Add(a, uint32(eo+ep)))
	*(*int32)(unsafe.Add(a, uint32(eo+en))) = js
	jt = *(*int32)(unsafe.Add(a, uint32(d)))
	eq = jt + N
	er = 16
	ju = *(*int32)(unsafe.Add(a, uint32(eq+er)))
	*(*int32)(unsafe.Add(a, uint32(eq+ep))) = ju
	es = ek - bW
	if es != 0 {
		ek = es
		N = N + er
		goto de
	}
	goto dc
df:
	g = 0
	goto d
bZ:
	if eu != 5 {
		goto dg
	}
dh:
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+49)))
	if jx&2 != 0 {
		goto ay
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if ev == 0 {
		goto az
	}
	jy = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if ev != jy {
		goto az
	}
	g = 0
	goto d
n:
	ez = 3063
	aL = 0
	Fn13022(m, l0, ez, l1, aL, aj, aL, aL, aL)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	g = ez
	goto d
ay:
	aj = 9267153
	goto n
di:
	jB = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if e != jB {
		goto dj
	}
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+49)))
	if jC&2 == 0 {
		goto df
	}
	goto ay
dg:
	jw = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if jw != 45 {
		goto di
	}
	goto dh
az:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if bX != 1 {
		goto dk
	}
	jz = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if jz == 1 {
		g = 0
		goto d
	}
dk:
	jA = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if jA == 0 {
		goto dl
	}
	ew = 0
	ex = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if ex == 1 {
		g = ew
		goto d
	}
	ey = 9260530
	if bX&-2 != 2 {
		aj = ey
		goto n
	}
	if ex != bX {
		aj = ey
		goto n
	}
	g = ew
	goto d
dl:
	aj = 8836339
	goto n
dj:
	aj = 8813104
	goto n
aj:
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+49)))
	if jH&4 != 0 {
		goto dm
	}
	jK = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	jL = *(*int32)(unsafe.Add(a, uint32(e)+116))
	jM = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	jN = *(*int32)(unsafe.Add(a, uint32(e)+84))
	jO = Fn13127(m, l0, 0, l1, e, jK, jL, jM, jN)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	if jO == -1 {
		g = -1
		goto d
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if jQ == 45 {
		goto dn
	}
	O = 0
	jR = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	switch jR - 1 {
	case 0:
		goto do
	case 1:
		g = O
		goto d
	case 2:
		goto dp
	case 3, 5:
		goto dq
	default:
	}
	aT = 0
	Fn13022(m, l0, 1787, l1, aT, 8813009, aT, aT, aT)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	goto g
dm:
	jI = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aN = 0
	Fn12996(m, l0, 1787, jI, l1, 9266960, aN, aN, aN, aN)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	goto g
dn:
	g = 0
	goto d
dp:
	kg = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if kg == 3 {
		g = O
		goto d
	}
	aS = 0
	Fn13022(m, l0, 1787, l1, aS, 9268462, aS, aS, aS)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	goto g
do:
	kb = *(*int32)(unsafe.Add(a, uint32(e)+52))
	switch kb - 1 {
	case 0:
		g = O
		goto d
	case 1, 2:
		goto dr
	default:
	}
ds:
	aR = 0
	Fn13022(m, l0, 1787, l1, aR, 8836126, aR, aR, aR)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	goto g
dq:
	jS = *(*int32)(unsafe.Add(a, uint32(e)+52))
	switch jS - 3 {
	case 0:
		goto dt
	case 1, 3:
		goto du
	default:
	}
dv:
	aP = 0
	Fn13022(m, l0, 1787, l1, aP, 8836239, aP, aP, aP)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	goto g
dt:
	aO = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bY = 1
	if aO == 0 {
		ak = bY
		goto r
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	if j7 == 0 {
		ak = bY
		goto r
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	if eG == 0 {
		ak = bY
		goto r
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 2 < uint32(j8-6) {
		ak = 0
		goto r
	}
	j9 = Fn13128(m, aO)
	a = m.M
	ak = j9
r:
	if ak != 0 {
		g = O
		goto d
	}
	goto dv
du:
	jT = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	jU = *(*int32)(unsafe.Add(a, uint32(e)+104))
	eA = Fn13124(m, l0, jT, jU, 0)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	if eA == 0 {
		g = O
		goto d
	}
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = eB
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = eB
	eC = -1
	if eA == eC {
		g = eC
		goto d
	}
	jW = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	jX = Fn13038(m, i+12, jW)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(e)+104))
	j0 = Fn13038(m, i+8, jZ)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	eD = 0
	Fn12996(m, l0, 1787, 0, l1, 8563395, jX, j0, eD, eD)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if eE != 0 {
		goto dw
	}
dx:
	eF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eF == 0 {
		goto g
	}
	j5 = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[j5].(func(*base.Module, int32))(m, eF)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	goto g
dw:
	j3 = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[j3].(func(*base.Module, int32))(m, eE)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	goto dx
dr:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bZ = 1
	if aQ == 0 {
		al = bZ
		goto s
	}
	kc = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	if kc == 0 {
		al = bZ
		goto s
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if eH == 0 {
		al = bZ
		goto s
	}
	kd = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 2 < uint32(kd-6) {
		al = 0
		goto s
	}
	ke = Fn13128(m, aQ)
	a = m.M
	al = ke
s:
	if al != 0 {
		g = O
		goto d
	}
	goto ds
b0:
	kk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if eU == kk {
		G = 0
		goto h
	}
	kl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = kl
	goto h
}
func Fn13123(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, i, j, k, l, e, n, o, f, d, p, q, r, g, s int32
	var t, u, v, w, b int32
	c = 0
	if l0 == c {
		b = c
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h != 1 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 1 {
		b = c
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+50)))
	if s&64 != 0 {
		b = c
		goto b
	}
	switch g - 4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		b = c
	}
b:
	return b
d:
	i = Fn12689(m, 9299373)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn12703(m, i, 8434092)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = Fn12703(m, k, 9344683)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch o - 1 {
	case 0:
		goto g
	case 1:
		f = 1818
		goto c
	default:
	}
h:
	if e == 0 {
		b = -1
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[q].(func(*base.Module, int32))(m, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return -1
	}
a:
	return 0
c:
	d = 0
	Fn12997(m, l1, 2, f, d, d, e, 8624393, d, d, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto h
g:
	f = 3069
	goto c
e:
	v = Fn13052(m, l1, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	b = v
	goto b
f:
	t = Fn13053(m, l1, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return t
}
func Fn13124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, p, q, r, s, t, h, b, u, v, w, x int32
	var y, z, A, B, C, i, e, d, D, E, F, G, H, f, I, J int32
	var c, g, K int32
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto i
	}
	if l1 == l2 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l == 1 {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+50)))
	if n&64 != 0 {
		goto d
	}
	o = Fn13123(m, l1, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		c = -1
		goto b
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if q == 1 {
		goto e
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+50)))
	if r&64 != 0 {
		goto e
	}
	s = Fn13123(m, l2, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		c = -1
		goto b
	}
e:
	h = 3031
	if l3&1 != 0 {
		c = h
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if b != 0 {
		goto j
	}
k:
	if l2 == b {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if v == 1 {
		goto l
	}
m:
	x = Fn13124(m, l0, b, l2, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto c
	}
n:
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if z != 1 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	if A != 46 {
		goto f
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	if B&192 != 0 {
		goto c
	}
f:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+48)))
	if C&128 == 0 {
		goto o
	}
	i = l2 + 92
p:
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	if e == 0 {
		goto q
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D == 1 {
		f = d
		goto g
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+50)))
	if E&64 != 0 {
		f = d
		goto g
	}
	F = Fn13123(m, d, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == -1 {
		c = -1
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = H
g:
	I = Fn13124(m, l0, l1, f, l3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		i = e
		goto p
	}
c:
	c = 0
b:
	g = c
h:
	K = m.G0
	m.G0 = K + 32
	return g
i:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
j:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if u&4 != 0 {
		c = h
		goto b
	}
	goto k
l:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 45 {
		goto n
	}
	goto m
o:
	g = 3032
	goto h
q:
	g = 3032
	goto h
}
func Fn13127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var Y, a5, b, a6, r, t, a7, g, Z, a8, u, a9, v, aa, w, x int32
	var ba, bb, bc, bd, be, y, ab, h, bf, z, bg, bh, ac, bi, ad, bj int32
	var bk, bl, bm, bn, bo, l, ae, i, bp, A, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, af, bB, bC, ag, bD, bE, ah, bF, bG, ai, bH int32
	var bI, j, aj, B, C, D, E, ak, bJ, al, n, am, an, F, G, H int32
	var ao, bK, ap, o, I, aq, k, bL, J, bM, bN, ar, bO, as, bP, bQ int32
	var at, bR, au, av, K, L, bS, N, bT, aw, bU, ax, bV, O, ay, bW int32
	var az, bX, bY, bZ, aA, P, b0, b1, b2, b3, b4, aB, b5, b6, aC, b7 int32
	var b8, b9, s, aD, p, aE, Q, ca, aF, aG, c, aH, aI, R, cb, aJ int32
	var aK, d, aL, cc, cd, ce, aM, cf, cg, ch, aN, aO, ci, cj, S, ck int32
	var T, aP, U, cl, cm, aQ, aR, cn, V, co, aS, aT, aU, W, cp, aV int32
	var aW, e, aX, cq, cr, cs, aY, ct, cu, X, cv, cw, cx, aZ, cy, cz int32
	var a0, a1, f, a2, a3, cA, cB, cC, a4, cD, cE, cF, q int32
	Y = 0
	a5 = m.G0
	b = a5 - 16
	m.G0 = b
	if l4 == Y {
		goto r
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if a6 <= 0 {
		goto r
	}
	if l1 != 0 {
		goto B
	}
	r = 8802520
C:
	t = Y
D:
	a7 = *(*int32)(unsafe.Add(a, uint32(l4)))
	g = *(*int32)(unsafe.Add(a, uint32(a7+t<<2)))
	if l5 == 0 {
		goto p
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if Z <= 0 {
		goto p
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l5)))
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = a8
	aa = Z
E:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if a9 != ba {
		goto s
	}
	bb = *(*int32)(unsafe.Add(a, uint32(u)+56))
	bc = *(*int32)(unsafe.Add(a, uint32(x)+56))
	if bb != bc {
		goto s
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if bd != 2 {
		goto t
	}
	be = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if be != 1 {
		goto t
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch ab - 2 {
	case 0, 19, 20, 21, 22:
		goto F
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		z = y
		goto u
	case 2, 3, 12:
		h = 36
		goto g
	case 4, 5, 6:
		goto G
	case 13:
		goto H
	case 14:
		goto I
	case 15, 23:
		goto J
	case 24:
		goto K
	default:
	}
	if ab != 2000 {
		z = y
		goto u
	}
K:
	h = 20
g:
	bf = *(*int32)(unsafe.Add(a, uint32(l2+h)))
	z = bf
u:
	bg = Fn13038(m, b+12, l3)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ac = 0
	Fn13134(m, l0, 1788, z, l2, g, 8564693, r, bg, ac, ac)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ad == 0 {
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[bj].(func(*base.Module, int32))(m, ad)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
f:
	at = t + 1
	bR = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if at < bR {
		t = at
		goto D
	}
r:
	if l5 == 0 {
		goto v
	}
	au = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if au <= 0 {
		goto v
	}
	if l1 != 0 {
		goto L
	}
	av = 8802520
M:
	K = au
	L = 0
N:
	bS = *(*int32)(unsafe.Add(a, uint32(l5)))
	N = *(*int32)(unsafe.Add(a, uint32(bS+L<<2)))
	bT = *(*int32)(unsafe.Add(a, uint32(N)+24))
	if bT != 1 {
		s = K
		goto w
	}
	if l4 == 0 {
		goto x
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if aw <= 0 {
		goto x
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l4)))
	ax = *(*int32)(unsafe.Add(a, uint32(N)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	O = bU
	ay = aw
O:
	bW = *(*int32)(unsafe.Add(a, uint32(O)))
	az = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if bV == bX {
		goto P
	}
Q:
	aA = ay - 1
	if aA != 0 {
		O = O + 4
		ay = aA
		goto O
	}
x:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	b0 = Fn13038(m, b+12, N)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = Fn13038(m, b+8, l3)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	Fn12996(m, l0, 1791, P, l2, 8753883, b0, av, b2, 0)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aB != 0 {
		goto R
	}
S:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aC != 0 {
		goto T
	}
U:
	b9 = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	s = b9
w:
	aD = L + 1
	if aD < s {
		K = s
		L = aD
		goto N
	}
v:
	p = 0
	if l6 == p {
		q = p
		goto k
	}
	if l7 == 0 {
		goto V
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l7)+28))
	if ch != 0 {
		goto q
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l6)+36))
	if aN == 0 {
		goto y
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l7)+36))
	if aO == 0 {
		goto y
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if ci == cj {
		goto q
	}
y:
	S = *(*int32)(unsafe.Add(a, uint32(l6)+32))
	if S == 0 {
		goto l
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l7)+32))
	if ck != 0 {
		goto W
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l7)+36))
	if aR == 0 {
		goto l
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	V = S
X:
	co = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if co == cn {
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(V)))
	if aS != 0 {
		V = aS
		goto X
	}
q:
	X = *(*int32)(unsafe.Add(a, uint32(l3)))
	if X == 1 {
		goto Y
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l6)+24))
	cz = *(*int32)(unsafe.Add(a, uint32(l7)+24))
	if cz <= cy {
		q = p
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if l1 != 0 {
		goto Z
	}
	a0 = 8802520
aa:
	switch X - 1 {
	case 0, 3:
		a1 = 8650675
		goto ab
	case 1:
		goto ac
	case 2, 8, 9, 10, 11, 12, 18, 19, 20:
		goto ad
	case 4:
		goto ae
	case 5:
		goto af
	case 6:
		goto ag
	case 7:
		goto ah
	case 13:
		goto ai
	case 14:
		goto aj
	case 15:
		goto ak
	case 16:
		goto al
	case 17:
		goto am
	case 21:
		goto an
	case 22:
		goto ao
	case 23:
		goto ap
	case 24:
		goto aq
	case 25:
		goto ar
	default:
	}
	switch X - 2000 {
	case 0:
		goto as
	case 1:
		goto at
	default:
	}
ad:
	a1 = 8463366
ab:
	f = a1
b:
	a2 = a0
	a3 = f
au:
	cA = Fn13048(m, b+12, l3)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	Fn12996(m, l0, 1799, 0, l3, 9263619, a2, a3, cA, 0)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a4 == 0 {
		goto j
	}
	cD = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[cD].(func(*base.Module, int32))(m, a4)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
j:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = cF
k:
	m.G0 = b + 16
	return q
B:
	r = 8922036
	goto C
p:
	if l7 == 0 {
		goto m
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l7)+28))
	if bH != 0 {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	j = *(*int32)(unsafe.Add(a, uint32(bI)+56))
	aj = *(*int32)(unsafe.Add(a, uint32(l7)+32))
	if aj != 0 {
		goto av
	}
	if j == 0 {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(l7)+36))
	if an == 0 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if F == j {
		goto aw
	}
	if F == 0 {
		goto ax
	}
	if j == 0 {
		goto ay
	}
	G = F
	H = j
az:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ao != bK {
		goto aA
	}
	ap = 1
	if ao != 0 {
		G = G + ap
		H = H + ap
		goto az
	}
	o = 1
n:
	if o == 0 {
		goto f
	}
m:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch aq - 2 {
	case 0, 19, 20, 21, 22:
		goto aB
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		J = I
		goto z
	case 2, 3, 12:
		k = 36
		goto h
	case 4, 5, 6:
		goto aC
	case 13:
		goto aD
	case 14:
		goto aE
	case 15, 23:
		goto aF
	case 24:
		goto aG
	default:
	}
	if aq != 2000 {
		J = I
		goto z
	}
aG:
	k = 20
h:
	bL = *(*int32)(unsafe.Add(a, uint32(l2+k)))
	J = bL
z:
	bM = Fn13038(m, b+12, l3)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	ar = 0
	Fn13134(m, l0, 1790, J, l2, g, 8564493, r, bM, ar, ar)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if as == 0 {
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[bP].(func(*base.Module, int32))(m, as)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto f
s:
	ai = aa - 1
	if ai != 0 {
		v = v + 4
		aa = ai
		goto E
	}
	goto p
t:
	bl = *(*int32)(unsafe.Add(a, uint32(u)+48))
	bm = *(*int32)(unsafe.Add(a, uint32(x)+48))
	bn = Fn13124(m, l0, bl, bm, 0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		goto f
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch ae - 2 {
	case 0, 19, 20, 21, 22:
		goto aH
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		A = l
		goto A
	case 2, 3, 12:
		i = 36
		goto i
	case 4, 5, 6:
		goto aI
	case 13:
		goto aJ
	case 14:
		goto aK
	case 15, 23:
		goto aL
	case 24:
		goto aM
	default:
	}
	if ae != 2000 {
		A = l
		goto A
	}
aM:
	i = 20
i:
	bp = *(*int32)(unsafe.Add(a, uint32(l2+i)))
	A = bp
A:
	bq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+48))
	bs = Fn13038(m, b+12, br)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+48))
	bw = Fn13038(m, b+8, bv)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = Fn13038(m, b+4, l3)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn13134(m, l0, 1789, A, l2, g, 8564571, bs, bw, r, by)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if af != 0 {
		goto aN
	}
aO:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ag != 0 {
		goto aP
	}
aQ:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ah == 0 {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[bF].(func(*base.Module, int32))(m, ah)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto f
I:
	h = 32
	goto g
G:
	h = 16
	goto g
J:
	h = 24
	goto g
F:
	h = 12
	goto g
H:
	h = 52
	goto g
a:
	return 0
aK:
	i = 32
	goto i
aI:
	i = 16
	goto i
aL:
	i = 24
	goto i
aH:
	i = 12
	goto i
aJ:
	i = 52
	goto i
aN:
	bB = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[bB].(func(*base.Module, int32))(m, af)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto aO
aP:
	bD = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[bD].(func(*base.Module, int32))(m, ag)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto aQ
av:
	B = aj
aR:
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if C == j {
		goto aS
	}
	if C == 0 {
		goto aT
	}
	if j == 0 {
		goto aU
	}
	D = C
	E = j
aV:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ak != bJ {
		goto aW
	}
	al = 1
	if ak != 0 {
		D = D + al
		E = E + al
		goto aV
	}
	n = 1
o:
	if n != 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(B)))
	if am != 0 {
		B = am
		goto aR
	}
	goto m
aS:
	n = 1
	goto o
aT:
	n = 0
	goto o
aU:
	n = 0
	goto o
aW:
	n = 0
	goto o
aw:
	o = 1
	goto n
ax:
	o = 0
	goto n
ay:
	o = 0
	goto n
aA:
	o = 0
	goto n
aE:
	k = 32
	goto h
aC:
	k = 16
	goto h
aF:
	k = 24
	goto h
aB:
	k = 12
	goto h
aD:
	k = 52
	goto h
L:
	av = 8922036
	goto M
P:
	bY = *(*int32)(unsafe.Add(a, uint32(az)+56))
	bZ = *(*int32)(unsafe.Add(a, uint32(ax)+56))
	if bY == bZ {
		s = K
		goto w
	}
	goto Q
R:
	b5 = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[b5].(func(*base.Module, int32))(m, aB)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto S
T:
	b7 = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[b7].(func(*base.Module, int32))(m, aC)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto U
V:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Q == 1 {
		goto aX
	}
	switch Q - 1 {
	case 0, 3:
		aG = 8650675
		goto aY
	case 1:
		goto aZ
	case 2, 8, 9, 10, 11, 12, 18, 19, 20:
		goto a0
	case 4:
		goto a1
	case 5:
		goto a2
	case 6:
		goto a3
	case 7:
		goto a4
	case 13:
		goto a5
	case 14:
		goto a6
	case 15:
		goto a7
	case 16:
		goto a8
	case 17:
		goto a9
	case 21:
		goto ba
	case 22:
		goto bb
	case 23:
		goto bc
	case 24:
		goto bd
	case 25:
		goto be
	default:
	}
	switch Q - 2000 {
	case 0:
		goto bf
	case 1:
		goto bg
	default:
	}
a0:
	aG = 8463366
aY:
	c = aG
c:
	aH = c
bh:
	if l1 != 0 {
		goto bi
	}
	aI = 8802520
bj:
	R = *(*int32)(unsafe.Add(a, uint32(l3)))
	if R == 1 {
		goto bk
	}
	switch R - 1 {
	case 0, 3:
		aK = 8650675
		goto bl
	case 1:
		goto bm
	case 2, 8, 9, 10, 11, 12, 18, 19, 20:
		goto bn
	case 4:
		goto bo
	case 5:
		goto bp
	case 6:
		goto bq
	case 7:
		goto br
	case 13:
		goto bs
	case 14:
		goto bt
	case 15:
		goto bu
	case 16:
		goto bv
	case 17:
		goto bw
	case 21:
		goto bx
	case 22:
		goto by
	case 23:
		goto bz
	case 24:
		goto bA
	case 25:
		goto bB
	default:
	}
	switch R - 2000 {
	case 0:
		goto bC
	case 1:
		goto bD
	default:
	}
bn:
	aK = 8463366
bl:
	d = aK
d:
	aL = d
bE:
	cc = Fn13048(m, b+12, l3)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	Fn12996(m, l0, 1797, aE, l2, 8818715, aH, aI, aL, cc)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aM == 0 {
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[cf].(func(*base.Module, int32))(m, aM)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto j
aX:
	ca = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	if ca == 45 {
		goto bF
	}
	aF = 8650675
bG:
	aH = aF
	goto bh
bF:
	aF = 8650389
	goto bG
bg:
	c = 8651692
	goto c
bf:
	c = 8872065
	goto c
aZ:
	c = 9228615
	goto c
bc:
	c = 8458368
	goto c
bb:
	c = 8458344
	goto c
ba:
	c = 8458395
	goto c
bd:
	c = 8836371
	goto c
a4:
	c = 9237283
	goto c
a3:
	c = 9239795
	goto c
a2:
	c = 9239772
	goto c
a9:
	c = 8661463
	goto c
a7:
	c = 8650280
	goto c
a8:
	c = 8650257
	goto c
a6:
	c = 8661484
	goto c
be:
	c = 8797997
	goto c
a5:
	c = 8661443
	goto c
a1:
	c = 8650389
	goto c
bi:
	aI = 8922036
	goto bj
bk:
	cb = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	if cb == 45 {
		goto bH
	}
	aJ = 8650675
bI:
	aL = aJ
	goto bE
bH:
	aJ = 8650389
	goto bI
bD:
	d = 8651692
	goto d
bC:
	d = 8872065
	goto d
bm:
	d = 9228615
	goto d
bz:
	d = 8458368
	goto d
by:
	d = 8458344
	goto d
bx:
	d = 8458395
	goto d
bA:
	d = 8836371
	goto d
br:
	d = 9237283
	goto d
bq:
	d = 9239795
	goto d
bp:
	d = 9239772
	goto d
bw:
	d = 8661463
	goto d
bu:
	d = 8650280
	goto d
bv:
	d = 8650257
	goto d
bt:
	d = 8661484
	goto d
bB:
	d = 8797997
	goto d
bs:
	d = 8661443
	goto d
bo:
	d = 8650389
	goto d
l:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aT
	if l1 != 0 {
		goto bJ
	}
	aU = 8802520
bK:
	W = *(*int32)(unsafe.Add(a, uint32(l3)))
	if W == 1 {
		goto bL
	}
	switch W - 1 {
	case 0, 3:
		aW = 8650675
		goto bM
	case 1:
		goto bN
	case 2, 8, 9, 10, 11, 12, 18, 19, 20:
		goto bO
	case 4:
		goto bP
	case 5:
		goto bQ
	case 6:
		goto bR
	case 7:
		goto bS
	case 13:
		goto bT
	case 14:
		goto bU
	case 15:
		goto bV
	case 16:
		goto bW
	case 17:
		goto bX
	case 21:
		goto bY
	case 22:
		goto bZ
	case 23:
		goto b0
	case 24:
		goto b1
	case 25:
		goto b2
	default:
	}
	switch W - 2000 {
	case 0:
		goto b3
	case 1:
		goto b4
	default:
	}
bO:
	aW = 8463366
bM:
	e = aW
e:
	aX = e
b5:
	cq = Fn13048(m, b+12, l3)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	Fn12996(m, l0, 1798, aT, l2, 9263709, aU, aX, cq, 0)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aY == 0 {
		goto j
	}
	ct = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[ct].(func(*base.Module, int32))(m, aY)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto j
W:
	T = S
b6:
	aP = l7 + 32
b7:
	U = *(*int32)(unsafe.Add(a, uint32(aP)))
	if U == 0 {
		goto l
	}
	cl = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if cl != cm {
		aP = U
		goto b7
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if aQ != 0 {
		T = aQ
		goto b6
	}
	goto q
bJ:
	aU = 8922036
	goto bK
bL:
	cp = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	if cp == 45 {
		goto b8
	}
	aV = 8650675
b9:
	aX = aV
	goto b5
b8:
	aV = 8650389
	goto b9
b4:
	e = 8651692
	goto e
b3:
	e = 8872065
	goto e
bN:
	e = 9228615
	goto e
b0:
	e = 8458368
	goto e
bZ:
	e = 8458344
	goto e
bY:
	e = 8458395
	goto e
b1:
	e = 8836371
	goto e
bS:
	e = 9237283
	goto e
bR:
	e = 9239795
	goto e
bQ:
	e = 9239772
	goto e
bX:
	e = 8661463
	goto e
bV:
	e = 8650280
	goto e
bW:
	e = 8650257
	goto e
bU:
	e = 8661484
	goto e
b2:
	e = 8797997
	goto e
bT:
	e = 8661443
	goto e
bP:
	e = 8650389
	goto e
Y:
	cv = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	if cv == 45 {
		q = p
		goto k
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l6)+24))
	cx = *(*int32)(unsafe.Add(a, uint32(l7)+24))
	if cx <= cw {
		q = p
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if l1 != 0 {
		goto ca
	}
	aZ = 8802520
cb:
	a2 = aZ
	a3 = 8650675
	goto au
ca:
	aZ = 8922036
	goto cb
Z:
	a0 = 8922036
	goto aa
at:
	f = 8651692
	goto b
as:
	f = 8872065
	goto b
ac:
	f = 9228615
	goto b
ap:
	f = 8458368
	goto b
ao:
	f = 8458344
	goto b
an:
	f = 8458395
	goto b
aq:
	f = 8836371
	goto b
ah:
	f = 9237283
	goto b
ag:
	f = 9239795
	goto b
af:
	f = 9239772
	goto b
am:
	f = 8661463
	goto b
ak:
	f = 8650280
	goto b
al:
	f = 8650257
	goto b
aj:
	f = 8661484
	goto b
ar:
	f = 8797997
	goto b
ai:
	f = 8661443
	goto b
ae:
	f = 8650389
	goto b
}
func Fn13317(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, f3, c, f4, B, a2, cG, f5, cH, f6, e, cI, f7, f8, a3, f9 int32
	var ga, gb, cJ, gc, an, cK, cL, cM, gd, cN, cO, ge, ao, gf, gg, gh int32
	var gi, cP, gj, gk, gl, a4, gm, gn, gp, gq, gr, gs, a5, gt, gu, gv int32
	var cQ, gw, ap, cR, cS, cT, gx, cU, cV, gy, aq, gz, gA, gB, gC, cW int32
	var gD, gE, gF, a6, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR int32
	var gS, gT, gU, gV, ar, cX, V, cY, as, a7, cZ, c0, gW, a8, gX, c1 int32
	var c2, c3, q, c4, gY, c5, c6, j, c7, c8, c9, a9, gZ, g0, g1, ba int32
	var bb, t, u, bc, g2, g3, da, g4, db, g5, g6, g7, g8, g9, ha, W int32
	var hb, hc, hd, he, hf, hg, C, hh, at, bd, X, dc, au, be, dd, de int32
	var hi, bf, hj, df, dg, dh, r, di, hk, dj, dk, k, dl, dm, dn, bg int32
	var hl, hm, hn, bh, bi, v, w, bj, ho, hp, do, hq, dp, hr, hs, ht int32
	var hu, hv, hw, Y, hx, hy, hz, hA, hB, hC, D, dq, hD, hE, hF, hG int32
	var hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW int32
	var hX, hY, dr, hZ, h0, ds, h1, h2, h3, h4, x, h5, h6, E, av, dt int32
	var du, dv, h7, dw, dx, bk, h8, h9, ia, ib, bl, ic, id, bm, ie, ig int32
	var bn, ih, aw, ii, bo, ij, ik, bp, il, im, bq, dy, in, io, dz, ip int32
	var iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, ax, iB, iC, F, ay int32
	var dA, dB, dC, iD, dD, dE, br, iE, iF, iG, iH, bs, iI, iJ, bt, iK int32
	var iL, bu, iM, G, az, dF, dG, dH, iN, dI, dJ, bv, iO, iP, iQ, iR int32
	var bw, iS, iT, bx, iU, iV, by, iW, H, aA, dK, dL, dM, iX, dN, dO int32
	var bz, iY, iZ, i0, i1, bA, i2, i3, bB, i4, i5, bC, dP, bD, dQ, dR int32
	var dS, dT, bE, aB, dU, dV, dW, bF, aC, dX, dY, bG, dZ, d0, aD, i6 int32
	var i7, i8, i9, ja, jb, jc, jd, je, d1, jf, aE, Z, d2, aF, aG, d3 int32
	var d4, jg, bH, jh, d5, bI, l, ji, d6, d7, n, d8, jj, jk, I, J int32
	var jl, jm, jn, jo, jp, d9, jq, jr, ea, js, jt, ju, eb, jv, jw, jx int32
	var jy, jz, jA, jB, bJ, jC, jD, ec, jE, jF, jG, jH, jI, jJ, ed, jK int32
	var jL, jM, jN, ee, jO, jP, jQ, jR, bK, jS, jT, jU, jV, jW, jX, ef int32
	var jY, jZ, j0, bL, i, aa, K, eg, j1, j2, j3, ab, ac, j4, aH, j5 int32
	var eh, ei, ej, ek, bM, el, em, en, bN, eo, ep, eq, er, es, bO, et int32
	var eu, bP, bQ, bR, ev, j6, j7, j8, ad, j9, ka, aI, bS, kb, kc, kd int32
	var aJ, ke, kf, ew, aK, ex, ey, kg, ez, kh, ki, kj, bT, eA, kk, kl int32
	var aL, km, kn, ko, y, kp, kq, L, eB, aM, eC, kr, eD, ks, eE, eF int32
	var ae, aN, kt, aO, ku, eG, eH, eI, eJ, bU, eK, eL, eM, bV, eN, eO int32
	var eP, eQ, aP, bW, eR, bX, eS, eT, eU, bY, eV, eW, bZ, b0, b1, eX int32
	var eY, b2, b3, b4, eZ, kv, kw, kx, af, ky, kz, b5, aQ, kA, kB, b6 int32
	var e0, kC, e1, kD, kE, kF, b7, b8, aR, kG, kH, b9, e2, kI, e3, kJ int32
	var e4, kK, s, ag, kL, e5, kM, kN, kO, aS, kP, kQ, e6, aT, e7, e8 int32
	var kR, e9, kS, kT, kU, ca, fa, kV, kW, aU, kX, kY, kZ, aV, k0, k1 int32
	var k2, k3, fb, k4, k5, cb, cc, k6, fc, fd, fe, cd, k7, k8, k9, la int32
	var lb, lc, ff, ld, le, lf, lg, o, ce, fg, fh, fi, lh, fj, li, cf int32
	var lj, N, lk, ll, ah, cg, lm, z, ln, fk, ai, ch, fl, lo, O, lp int32
	var fm, lq, fn, lr, ls, fo, lt, lu, lv, lw, lx, P, fp, ci, ly, fq int32
	var lz, fr, aW, lA, lB, lC, aX, fs, cj, ck, ft, lD, fu, aY, cl, lE int32
	var A, lF, lG, Q, cm, lH, aZ, lI, lJ, lK, p, lL, lM, lN, aj, lO int32
	var fv, fw, lP, lQ, cn, fx, fy, fz, lR, fA, fB, fC, co, fD, lS, lT int32
	var lU, fE, lV, lW, lX, lY, lZ, l2, R, a0, fF, fG, fH, l3, fI, fJ int32
	var cp, l4, l5, l6, l7, cq, l8, l9, cr, ma, mb, cs, S, ct, mc, cu int32
	var fK, md, me, g, h, cv, fL, mf, mg, mh, mi, cw, fM, mj, mk, ml int32
	var mm, fN, mn, mo, mp, mq, mr, b, fO, ms, d int32
	var mt, mu, mv, mw, mx, my, mz, mA, mB, ak, mC, T, fP, fQ, al, fR float64
	var mD, mE, mF float64
	var am, cx, U, fS, fT, fU, fV, cy, fW, fX, fY, cz, cA, cB, fZ, f0 int64
	var cC, cD, a1, cE, f1, cF, f2, mG, mH, mI int64
	f = 0
	f3 = m.G0
	c = f3 - 240
	m.G0 = c
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f4 != 0 {
		d = f
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(B)+204))
	if a2 != 0 {
		goto ap
	}
aq:
	cH = *(*int32)(unsafe.Add(a, uint32(B)+212))
	if 5000 <= cH {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(B)+212)) = cH + 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cI = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch cI {
	case 0:
		b = cI
		goto b
	case 1:
		goto as
	case 2:
		goto at
	case 3:
		goto au
	case 4:
		goto av
	case 5:
		goto aw
	case 6:
		goto ax
	case 7:
		goto ay
	case 8:
		goto az
	case 9:
		goto aA
	case 10:
		goto aB
	case 11:
		goto aC
	case 12:
		goto aD
	case 13:
		goto aE
	case 14:
		goto aF
	case 15, 16:
		goto aG
	case 17:
		goto aH
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8885386
	Fn13230(m, l0, 10, 9315432, c+16)
	a = m.M
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	d = 0
c:
	m.G0 = c + 240
	return d
ap:
	cG = *(*int32)(unsafe.Add(a, uint32(B)+208))
	if !(uint32(a2-1) < uint32(cG)) {
		*(*int32)(unsafe.Add(a, uint32(B)+208)) = cG + 1
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(B)+208)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 8936175
	Fn13230(m, l0, 25, 9315432, c+224)
	a = m.M
	f5 = m.ExcPending
	if f5 == 0 {
		d = 0
		goto c
	}
a:
	return 0
ar:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8936200
	Fn13230(m, l0, 26, 9315432, c)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	d = 0
	goto c
b:
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ms = *(*int32)(unsafe.Add(a, uint32(fO)+212))
	*(*int32)(unsafe.Add(a, uint32(fO)+212)) = ms - 1
	d = b
	goto c
z:
	d = 0
	goto c
A:
	fM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if fM != -1 {
		goto aI
	}
	fN = cw
aJ:
	mn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+4))
	mp = Fn13281(m, l0, mo)
	a = m.M
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	Fn13234(m, l0, mp)
	a = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	b = fN
	goto b
B:
	d = 0
	goto c
C:
	fL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if fL == -1 {
		b = cv
		goto b
	}
	mf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	mg = Fn13317(m, l0, mf+fL*40)
	a = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	mi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if mi != 0 {
		goto B
	}
	b = mg + cv
	goto b
d:
	if g == 2 {
		b = h
		goto b
	}
	d = 0
	goto c
D:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ct == 0 {
		b = S
		goto b
	}
	mc = *(*int32)(unsafe.Add(a, uint32(ct)))
	if mc != 1 {
		b = S
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if cu == 0 {
		b = S
		goto b
	}
	fK = *(*int32)(unsafe.Add(a, uint32(cu)))
	if fK < 2 {
		b = S
		goto b
	}
	md = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	Fn13225(m, md, fK)
	a = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	b = S
	goto b
aK:
	l2 = m.G0
	R = l2 - 32
	m.G0 = R
	if l0 == 0 {
		goto E
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if a0 <= 0 {
		goto E
	}
	fF = 1
	fG = a0 - fF
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a0 != fF {
		goto aL
	}
	fI = 0
aM:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fI
	fJ = fH + fG<<2
	cp = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = 0
	if cp != 0 {
		goto aN
	}
E:
	*(*int32)(unsafe.Add(a, uint32(R))) = 8885386
	Fn13230(m, l0, 10, 9315432, R)
	a = m.M
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
F:
	m.G0 = R + 32
	b = x
	goto b
aH:
	fE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if fE == -1 {
		goto aO
	}
	lV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	lW = Fn13317(m, l0, lV+fE*40)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	lY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if lY == 0 {
		S = lW
		goto D
	}
	d = 0
	goto c
aG:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if o == -1 {
		aj = 0
		goto p
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ce == -1 {
		p = o
		goto e
	}
	fg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fh = o * 40
	fi = fg + fh
	lh = *(*int32)(unsafe.Add(a, uint32(fi)))
	if lh&-2 != 16 {
		goto f
	}
	fj = fg + ce*40
	li = *(*int32)(unsafe.Add(a, uint32(fj)))
	if li != 11 {
		goto f
	}
	cf = *(*int32)(unsafe.Add(a, uint32(fj)+24))
	if cf == 0 {
		goto f
	}
	lj = *(*int32)(unsafe.Add(a, uint32(cf)))
	if lj != 3 {
		goto f
	}
	mD = *(*float64)(unsafe.Add(a, uint32(cf)+16))
	if base.F64_ne(mD, float64(1)) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = 0
	N = Fn13331(m, l0, fi, c+236)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	ll = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ll != 0 {
		g = 1
		h = N
		goto d
	}
	ah = 2
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cg == 0 {
		g = ah
		h = N
		goto d
	}
	lm = *(*int32)(unsafe.Add(a, uint32(cg)))
	if lm != 1 {
		g = ah
		h = N
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	if z == 0 {
		g = ah
		h = N
		goto d
	}
	ln = *(*int32)(unsafe.Add(a, uint32(z)))
	if ln < 2 {
		g = ah
		h = N
		goto d
	}
	if z == 0 {
		goto G
	}
	fk = *(*int32)(unsafe.Add(a, uint32(z)))
	if fk <= 1 {
		goto G
	}
	ai = fk
	ch = 4
	fl = 1
aP:
	lo = *(*int32)(unsafe.Add(a, uint32(z)+8))
	O = *(*int32)(unsafe.Add(a, uint32(lo+ch)))
	if O == 0 {
		P = ai
		goto j
	}
	lp = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if lp != 18 {
		P = ai
		goto j
	}
	fm = *(*int32)(unsafe.Add(a, uint32(O)))
	if fm == 0 {
		P = ai
		goto j
	}
	lq = *(*int32)(unsafe.Add(a, uint32(fm)+4))
	if lq == 18 {
		P = ai
		goto j
	}
	fn = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if fn != 0 {
		goto aQ
	}
aR:
	fo = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if fo != 0 {
		goto aS
	}
aT:
	lv = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[lv].(func(*base.Module, int32))(m, O)
	a = m.M
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	lx = *(*int32)(unsafe.Add(a, uint32(z)))
	P = lx
j:
	fp = fl + 1
	if fp < P {
		ai = P
		ch = ch + 4
		fl = fp
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
G:
	g = ah
	h = N
	goto d
aF:
	ff = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ff == -1 {
		goto aU
	}
	ld = *(*int32)(unsafe.Add(a, uint32(e)+8))
	le = Fn13317(m, l0, ld+ff*40)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	lg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if lg == 0 {
		cv = le
		goto C
	}
	goto B
aE:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e0 == -1 {
		goto aV
	}
	kC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	e1 = Fn13317(m, l0, kC+e0*40)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	kE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if kE != 0 {
		b = e1
		goto b
	}
	kF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b7 = e1
	b8 = kF
aW:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aR+b6 <= b8 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 8885386
	Fn13230(m, l0, 10, 9315432, c+112)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	d = 0
	goto c
aD:
	ef = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ef == -1 {
		goto aY
	}
	jY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	jZ = Fn13317(m, l0, jY+ef*40)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	bL = jZ
aZ:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if aa == 0 {
		goto a0
	}
	aJ = 0
	if i == aJ {
		aL = aJ
		goto q
	}
	if aa == 0 {
		aL = aJ
		goto q
	}
	ke = Fn12692(m, aa, 8709409)
	a = m.M
	if ke != 0 {
		aL = 8874834
		goto q
	}
	kf = *(*int32)(unsafe.Add(a, uint32(i)+56))
	if kf == 0 {
		goto H
	}
	ew = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if ew <= 0 {
		goto H
	}
	aK = 0
	ex = ew
	ey = aJ
a1:
	kg = *(*int32)(unsafe.Add(a, uint32(i)+56))
	ez = *(*int32)(unsafe.Add(a, uint32(kg+aK)))
	if ez != 0 {
		goto a2
	}
	bT = ex
a3:
	eA = ey + 1
	if eA < bT {
		aK = aK + 4
		ex = bT
		ey = eA
		goto a1
	}
H:
	kk = *(*int32)(unsafe.Add(a, uint32(i)+88))
	kl = Fn12297(m, kk, aa)
	a = m.M
	aL = kl
q:
	y = aL
a4:
	if y == 0 {
		goto a5
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	eB = 0
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aM == eB {
		aQ = eB
		goto I
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	if eC != 0 {
		goto a6
	}
a7:
	eE = 0
	if L == eE {
		aQ = eE
		goto I
	}
	eF = 0
	ae = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	if ae == eF {
		b5 = eF
		goto J
	}
	aN = 0
	kt = m.G0
	aO = kt - 16
	m.G0 = aO
	if ae == aN {
		af = aN
		goto k
	}
	if L == 0 {
		af = aN
		goto k
	}
	ku = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if ku == 0 {
		af = aN
		goto k
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	eH = base.I32_rotl(eG, int32(15))
	eI = eG ^ 15104
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if eJ != 0 {
		goto a8
	}
	eP = eH
	eQ = eI
a9:
	aP = eQ * 9
	bW = base.I32_rotl(eP+aP, int32(7)) * 5
	if y == 0 {
		bZ = bW
		b0 = aP
		goto K
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if eR == 0 {
		bZ = bW
		b0 = aP
		goto K
	}
	bX = y + 1
	eS = eR
	eT = bW
	eU = aP
ba:
	bY = (eU + eS&255) * 9
	eV = base.I32_rotl(bY+eT, int32(7)) * 5
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if eW != 0 {
		bX = bX + 1
		eS = eW
		eT = eV
		eU = bY
		goto ba
	}
	bZ = eV
	b0 = bY
K:
	b1 = 0
	eX = b0 * 9
	eY = 5
	b2 = base.I32_rotl(bZ+eX, int32(7)) * eY
	b3 = b2 ^ eX + base.I32_rotl(b2, int32(14))
	b4 = b3 ^ b2 + base.I32_rotl(b3, int32(26))
	eZ = b4 ^ b3 + base.I32_rotl(b4, eY)
	kv = Fn12292(m, ae, L, y, b1, eZ^b4+base.I32_rotl(eZ, int32(24)), aO+12)
	a = m.M
	kw = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	if kw == b1 {
		af = b1
		goto k
	}
	kx = *(*int32)(unsafe.Add(a, uint32(kv)+16))
	af = kx
k:
	m.G0 = aO + 16
	ky = Fn13249(m, af)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	b5 = ky
J:
	aQ = b5
I:
	if aQ == 0 {
		goto bb
	}
	Fn13234(m, l0, aQ)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	b = bL
	goto b
aC:
	jU = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	jV = Fn13266(m, l0, jU)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	Fn13234(m, l0, jV)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	b = 0
	goto b
aB:
	ee = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ee == -1 {
		goto bc
	}
	jO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	jP = Fn13317(m, l0, jO+ee*40)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	jR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if jR != 0 {
		goto bd
	}
	bK = 0
	jS = Fn13330(m, l0, l1, bK, bK, bK)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	b = jS + jP
	goto b
aA:
	ed = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ed == -1 {
		goto be
	}
	jK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	jL = Fn13317(m, l0, jK+ed*40)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	jN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if jN == 0 {
		cw = jL
		goto A
	}
	goto z
az:
	Fn13280(m, l0)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	b = 0
	goto b
ay:
	i6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	i7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i8 = Fn13317(m, l0, i6+i7*40)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	ja = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ja != 0 {
		goto bf
	}
	jb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	jc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	jd = Fn13317(m, l0, jb+jc*40)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	d1 = 0
	jf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if jf != 0 {
		d = d1
		goto c
	}
	aE = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if Z <= aE {
		I = aE
		J = aE
		goto g
	}
	d2 = 1
	aF = Z - d2
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Z == d2 {
		goto bg
	}
	bH = 2
	jh = *(*int32)(unsafe.Add(a, uint32(aG+Z<<(uint(bH)%32)-8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = jh
	d5 = Z - bH
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d5
	bI = aG + aF<<(uint(bH)%32)
	l = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	if aF != 1 {
		goto bh
	}
	d6 = 0
bi:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d6
	d7 = aG + d5<<2
	n = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(d7))) = d8
	if n == d8 {
		goto bj
	}
	jj = *(*int32)(unsafe.Add(a, uint32(n)))
	if jj != 1 {
		I = n
		J = l
		goto g
	}
	if l == 0 {
		I = n
		J = l
		goto g
	}
	jk = *(*int32)(unsafe.Add(a, uint32(l)))
	if jk == 1 {
		goto bk
	}
	I = n
	J = l
g:
	jl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, jl, I)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	jn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, jn, J)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8814681
	Fn13230(m, l0, 11, 9315432, c+48)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	d = d1
	goto c
ax:
	ir = *(*int32)(unsafe.Add(a, uint32(e)+8))
	is = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	it = Fn13317(m, l0, ir+is*40)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	iv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if iv != 0 {
		goto bl
	}
	iw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ix = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	iy = Fn13317(m, l0, iw+ix*40)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	iA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if iA != 0 {
		d = 0
		goto c
	}
	ax = iy + it
	iB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch iB {
	case 0:
		goto bm
	case 1:
		goto bn
	case 2:
		goto bo
	default:
		b = ax
		goto b
	}
aw:
	hX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dr = Fn13317(m, l0, hX+hY*40)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h0 != 0 {
		goto bp
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ds != -1 {
		goto bq
	}
	x = dr
br:
	h5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch h5 {
	case 0:
		goto aK
	case 1:
		goto bs
	case 2:
		goto bt
	case 3:
		goto bu
	default:
		b = x
		goto b
	}
av:
	hG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hI = Fn13317(m, l0, hG+hH*40)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	hK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if hK != 0 {
		goto bv
	}
	hL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hN = Fn13317(m, l0, hL+hM*40)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	hP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if hP != 0 {
		d = 0
		goto c
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	hR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	hS = Fn13263(m, l0, hQ, hR)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	hU = Fn13294(m, l0, hS)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	Fn13234(m, l0, hU)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	b = hN + hI
	goto b
au:
	gK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gM = Fn13317(m, l0, gK+gL*40)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if gO != 0 {
		goto bw
	}
	gP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gR = Fn13317(m, l0, gP+gQ*40)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	gT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if gT != 0 {
		d = 0
		goto c
	}
	gU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if gU != 0 {
		goto bx
	}
	hh = m.G0
	at = hh - 16
	m.G0 = at
	if l0 == 0 {
		D = f
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bd == 0 {
		D = f
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if X <= 0 {
		bg = f
		goto L
	}
	dc = 1
	au = X - dc
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = au
	be = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if X == dc {
		goto by
	}
	bf = 2
	hj = *(*int32)(unsafe.Add(a, uint32(be+X<<(uint(bf)%32)-8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = hj
	df = X - bf
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = df
	dg = au << (uint(bf) % 32)
	dh = be + dg
	r = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = 0
	di = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if au != 1 {
		goto bz
	}
	dj = 0
bA:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dj
	dk = di + df<<2
	k = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(dk))) = dl
	if r != 0 {
		goto bB
	}
	dm = dl
bC:
	if dm != 0 {
		goto bD
	}
	if k != 0 {
		goto bE
	}
	dn = r
bF:
	bg = dn
L:
	Fn13235(m, bd, bg)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = 8885386
	Fn13230(m, l0, 10, 9315432, at)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	D = f
h:
	m.G0 = at + 16
	dq = D
bG:
	hD = Fn13294(m, l0, dq)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	Fn13234(m, l0, hD)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	b = gR + gM
	goto b
at:
	gr = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = Fn13317(m, l0, gr+gs*40)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	gu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if gu != 0 {
		d = 0
		goto c
	}
	Fn13267(m, l0, 1)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cQ == 0 {
		goto bH
	}
	gw = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	if gw == 1 {
		goto bI
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 0 < ap {
		goto bJ
	}
	aq = f
bK:
	gz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gB = Fn13317(m, l0, gz+gA*40)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	cW = gB + a5
	gD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if gD != 0 {
		goto bL
	}
	Fn13267(m, l0, 1)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a6 != 0 {
		goto bM
	}
bN:
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, gI, aq)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	b = cW
	goto b
as:
	f7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = Fn13317(m, l0, f7+f8*40)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ga != 0 {
		d = 0
		goto c
	}
	Fn13267(m, l0, 1)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cJ == 0 {
		goto bO
	}
	gc = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	if gc == 0 {
		goto bP
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 0 < an {
		goto bQ
	}
	ao = f
bR:
	gf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gh = Fn13317(m, l0, gf+gg*40)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	cP = gh + a3
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if gj != 0 {
		goto bS
	}
	Fn13267(m, l0, 1)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a4 != 0 {
		goto bT
	}
bU:
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, gp, ao)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	b = cP
	goto b
bO:
	b = a3
	goto b
bP:
	b = a3
	goto b
bQ:
	cK = 1
	cL = an - cK
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if an != cK {
		goto bV
	}
	cN = 0
bW:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cN
	cO = cM + cL<<2
	ge = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = 0
	ao = ge
	goto bR
bV:
	gd = *(*int32)(unsafe.Add(a, uint32(cM+an<<2-8)))
	cN = gd
	goto bW
bS:
	Fn13232(m, ao)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	b = cP
	goto b
bT:
	gm = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	gn = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = gm & gn
	goto bU
bH:
	b = a5
	goto b
bI:
	b = a5
	goto b
bJ:
	cR = 1
	cS = ap - cR
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ap != cR {
		goto bX
	}
	cU = 0
bY:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cU
	cV = cT + cS<<2
	gy = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	aq = gy
	goto bK
bX:
	gx = *(*int32)(unsafe.Add(a, uint32(cT+ap<<2-8)))
	cU = gx
	goto bY
bL:
	Fn13232(m, aq)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	b = cW
	goto b
bM:
	gG = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = gG | gH
	goto bN
bw:
	d = 0
	goto c
bx:
	gV = m.G0
	ar = gV - 16
	m.G0 = ar
	if l0 == 0 {
		C = f
		goto i
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if cX == 0 {
		C = f
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if V <= 0 {
		a9 = f
		goto M
	}
	cY = 1
	as = V - cY
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = as
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if V == cY {
		goto bZ
	}
	a8 = 2
	gX = *(*int32)(unsafe.Add(a, uint32(a7+V<<(uint(a8)%32)-8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = gX
	c1 = V - a8
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c1
	c2 = as << (uint(a8) % 32)
	c3 = a7 + c2
	q = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if as != 1 {
		goto b0
	}
	c5 = 0
b1:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c5
	c6 = c4 + c1<<2
	j = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(c6))) = c7
	if q != 0 {
		goto b2
	}
	c8 = c7
b3:
	if c8 != 0 {
		goto b4
	}
	if j != 0 {
		goto b5
	}
	c9 = q
b6:
	a9 = c9
M:
	Fn13235(m, cX, a9)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = 8885386
	Fn13230(m, l0, 10, 9315432, ar)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	C = f
i:
	m.G0 = ar + 16
	dq = C
	goto bG
b4:
	if j == q {
		goto b7
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	switch bb - 1 {
	case 0, 8:
		goto b8
	default:
	}
	switch ba - 1 {
	case 0, 8:
		t = j
		u = q
		bc = bb
		goto r
	default:
	}
	hf = Fn13259(m, l0, j, q)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	C = hf
	goto i
bZ:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cZ
	c0 = a7 + as<<2
	gW = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = cZ
	a9 = gW
	goto M
b0:
	gY = *(*int32)(unsafe.Add(a, uint32(c4+c2-8)))
	c5 = gY
	goto b1
b2:
	c8 = j
	goto b3
b5:
	c9 = j
	goto b6
b7:
	Fn13232(m, j)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	C = 1
	goto i
r:
	switch bc - 1 {
	case 0, 8:
		goto b9
	case 1:
		goto ca
	case 2:
		goto cb
	case 3:
		goto cc
	default:
		W = 0
	}
l:
	hb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, hb, t)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	hd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, hd, u)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	C = W
	goto i
b8:
	switch ba - 1 {
	case 0, 8:
		t = j
		u = q
		bc = bb
		goto r
	default:
	}
	t = q
	u = j
	bc = ba
	goto r
cc:
	g8 = *(*int32)(unsafe.Add(a, uint32(u)+24))
	g9 = Fn13258(m, l0, t, g8, 0)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	W = g9
	goto l
cb:
	mt = *(*float64)(unsafe.Add(a, uint32(u)+16))
	g6 = Fn13257(m, l0, t, mt, 0)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	W = g6
	goto l
ca:
	da = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if da != 0 {
		goto cd
	}
	db = 0
ce:
	g5 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	W = base.B2i32(db == g5)
	goto l
b9:
	g2 = Fn13256(m, l0, t, u, 0)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	W = g2
	goto l
cd:
	g4 = *(*int32)(unsafe.Add(a, uint32(da)))
	db = base.B2i32(g4 != 0)
	goto ce
bD:
	if k == r {
		goto cf
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	bi = *(*int32)(unsafe.Add(a, uint32(r)))
	switch bi - 1 {
	case 0, 8:
		goto cg
	default:
	}
	switch bh - 1 {
	case 0, 8:
		v = k
		w = r
		bj = bi
		goto s
	default:
	}
	hB = Fn13259(m, l0, k, r)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	D = base.B2i32(hB == 0)
	goto h
by:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dd
	de = be + au<<2
	hi = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dd
	bg = hi
	goto L
bz:
	hk = *(*int32)(unsafe.Add(a, uint32(di+dg-8)))
	dj = hk
	goto bA
bB:
	dm = k
	goto bC
bE:
	dn = k
	goto bF
cf:
	Fn13235(m, bd, k)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	D = f
	goto h
s:
	switch bj - 1 {
	case 0, 8:
		goto ch
	case 1:
		goto ci
	case 2:
		goto cj
	case 3:
		goto ck
	default:
		Y = 0
	}
m:
	hx = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, hx, v)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	hz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, hz, w)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	D = Y
	goto h
cg:
	switch bh - 1 {
	case 0, 8:
		v = k
		w = r
		bj = bi
		goto s
	default:
	}
	v = r
	w = k
	bj = bh
	goto s
ck:
	hu = *(*int32)(unsafe.Add(a, uint32(w)+24))
	hv = Fn13258(m, l0, v, hu, 1)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	Y = hv
	goto m
cj:
	mu = *(*float64)(unsafe.Add(a, uint32(w)+16))
	hs = Fn13257(m, l0, v, mu, 1)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	Y = hs
	goto m
ci:
	do = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if do != 0 {
		goto cl
	}
	dp = 0
cm:
	hr = *(*int32)(unsafe.Add(a, uint32(w)+8))
	Y = base.B2i32(dp != hr)
	goto m
ch:
	ho = Fn13256(m, l0, v, w, 1)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	Y = ho
	goto m
cl:
	hq = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = base.B2i32(hq != 0)
	goto cm
bv:
	d = 0
	goto c
bp:
	d = 0
	goto c
bq:
	h1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	h2 = Fn13317(m, l0, h1+ds*40)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h4 == 0 {
		x = dr + h2
		goto br
	}
	d = 0
	goto c
bu:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dy == 0 {
		goto N
	}
	in = *(*int32)(unsafe.Add(a, uint32(dy)))
	if in == 3 {
		b = x
		goto b
	}
	Fn13262(m, l0, 1)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dz == 0 {
		goto N
	}
	ip = *(*int32)(unsafe.Add(a, uint32(dz)))
	if ip == 3 {
		b = x
		goto b
	}
N:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8814681
	Fn13230(m, l0, 11, 9315432, c+32)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	d = 0
	goto c
bt:
	ih = m.G0
	aw = ih - 16
	m.G0 = aw
	if l0 == 0 {
		goto t
	}
	ii = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ii == 0 {
		goto t
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bo == 0 {
		goto O
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bo)))
	if ij == 3 {
		bq = bo
		goto P
	}
	Fn13262(m, l0, 1)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bp == 0 {
		goto O
	}
	il = *(*int32)(unsafe.Add(a, uint32(bp)))
	if il == 3 {
		bq = bp
		goto P
	}
O:
	*(*int32)(unsafe.Add(a, uint32(aw))) = 8814681
	Fn13230(m, l0, 11, 9315432, aw)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
t:
	m.G0 = aw + 16
	b = x
	goto b
bs:
	h6 = m.G0
	E = h6 - 32
	m.G0 = E
	if l0 == 0 {
		goto Q
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if av <= 0 {
		goto Q
	}
	dt = 1
	du = av - dt
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if av != dt {
		goto cn
	}
	dw = 0
co:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dw
	dx = dv + du<<2
	bk = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = 0
	if bk != 0 {
		goto cp
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(E))) = 8885386
	Fn13230(m, l0, 10, 9315432, E)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
R:
	m.G0 = E + 32
	b = x
	goto b
cp:
	mv = Fn13236(m, l0, bk)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, ia, bk)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bl == 0 {
		goto S
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bl)))
	if ic == 3 {
		bn = bl
		goto T
	}
	Fn13262(m, l0, 1)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bm == 0 {
		goto S
	}
	ie = *(*int32)(unsafe.Add(a, uint32(bm)))
	if ie == 3 {
		bn = bm
		goto T
	}
S:
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 8814681
	Fn13230(m, l0, 11, 9315432, E+16)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	goto R
cn:
	h7 = *(*int32)(unsafe.Add(a, uint32(dv+av<<2-8)))
	dw = h7
	goto co
T:
	mw = *(*float64)(unsafe.Add(a, uint32(bn)+16))
	*(*float64)(unsafe.Add(a, uint32(bn)+16)) = base.F64_add(mv, mw)
	goto R
P:
	mx = *(*float64)(unsafe.Add(a, uint32(bq)+16))
	*(*float64)(unsafe.Add(a, uint32(bq)+16)) = base.F64_neg(mx)
	goto t
bl:
	d = 0
	goto c
bo:
	iW = m.G0
	H = iW - 32
	m.G0 = H
	if l0 == 0 {
		goto U
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aA <= 0 {
		goto U
	}
	dK = 1
	dL = aA - dK
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aA != dK {
		goto cq
	}
	dN = 0
cr:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dN
	dO = dM + dL<<2
	bz = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = 0
	if bz != 0 {
		goto cs
	}
U:
	*(*int32)(unsafe.Add(a, uint32(H))) = 8885386
	Fn13230(m, l0, 10, 9315432, H)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
V:
	m.G0 = H + 32
	b = ax
	goto b
bn:
	iM = m.G0
	G = iM - 32
	m.G0 = G
	if l0 == 0 {
		goto W
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if az <= 0 {
		goto W
	}
	dF = 1
	dG = az - dF
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if az != dF {
		goto ct
	}
	dI = 0
cu:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dI
	dJ = dH + dG<<2
	bv = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	if bv != 0 {
		goto cv
	}
W:
	*(*int32)(unsafe.Add(a, uint32(G))) = 8885386
	Fn13230(m, l0, 10, 9315432, G)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
X:
	m.G0 = G + 32
	b = ax
	goto b
bm:
	iC = m.G0
	F = iC - 32
	m.G0 = F
	if l0 == 0 {
		goto Y
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ay <= 0 {
		goto Y
	}
	dA = 1
	dB = ay - dA
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ay != dA {
		goto cw
	}
	dD = 0
cx:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dD
	dE = dC + dB<<2
	br = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = 0
	if br != 0 {
		goto cy
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(F))) = 8885386
	Fn13230(m, l0, 10, 9315432, F)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
Z:
	m.G0 = F + 32
	b = ax
	goto b
cy:
	my = Fn13236(m, l0, br)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	iG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, iG, br)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bs == 0 {
		goto aa
	}
	iI = *(*int32)(unsafe.Add(a, uint32(bs)))
	if iI == 3 {
		bu = bs
		goto ab
	}
	Fn13262(m, l0, 1)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bt == 0 {
		goto aa
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bt)))
	if iK == 3 {
		bu = bt
		goto ab
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 8814681
	Fn13230(m, l0, 11, 9315432, F+16)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	goto Z
cw:
	iD = *(*int32)(unsafe.Add(a, uint32(dC+ay<<2-8)))
	dD = iD
	goto cx
ab:
	mz = *(*float64)(unsafe.Add(a, uint32(bu)+16))
	*(*float64)(unsafe.Add(a, uint32(bu)+16)) = base.F64_mul(my, mz)
	goto Z
cv:
	mA = Fn13236(m, l0, bv)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, iQ, bv)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bw == 0 {
		goto ac
	}
	iS = *(*int32)(unsafe.Add(a, uint32(bw)))
	if iS == 3 {
		by = bw
		goto ad
	}
	Fn13262(m, l0, 1)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bx == 0 {
		goto ac
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bx)))
	if iU == 3 {
		by = bx
		goto ad
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = 8814681
	Fn13230(m, l0, 11, 9315432, G+16)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	goto X
ct:
	iN = *(*int32)(unsafe.Add(a, uint32(dH+az<<2-8)))
	dI = iN
	goto cu
ad:
	mB = *(*float64)(unsafe.Add(a, uint32(by)+16))
	*(*float64)(unsafe.Add(a, uint32(by)+16)) = base.F64_div(mB, mA)
	goto X
cs:
	ak = Fn13236(m, l0, bz)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, i0, bz)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bA == 0 {
		goto ae
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if i2 == 3 {
		bC = bA
		goto af
	}
	Fn13262(m, l0, 1)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bB == 0 {
		goto ae
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if i4 == 3 {
		bC = bB
		goto af
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 8814681
	Fn13230(m, l0, 11, 9315432, H+16)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	goto V
cq:
	iX = *(*int32)(unsafe.Add(a, uint32(dM+aA<<2-8)))
	dN = iX
	goto cr
af:
	if base.F64_eq(ak, float64(0)) != 0 {
		goto cz
	}
	T = *(*float64)(unsafe.Add(a, uint32(bC)+16))
	am = base.I64_reinterpret_f64(ak)
	cx = am << 1
	if cx == 0 {
		goto ag
	}
	if base.F64_ne(ak, ak) != 0 {
		goto ag
	}
	U = base.I64_reinterpret_f64(T)
	dP = 2047
	bD = base.I32_wrap_i64(int64(uint64(U)>>52)) & dP
	if bD != dP {
		goto cA
	}
ag:
	fP = base.F64_mul(T, ak)
	al = base.F64_div(fP, fP)
n:
	fR = al
cB:
	*(*float64)(unsafe.Add(a, uint32(bC)+16)) = fR
	goto V
cz:
	mC = *(*float64)(unsafe.Add(a, _consts[54]))
	fR = mC
	goto cB
cA:
	fS = U << 1
	if uint64(fS) <= uint64(cx) {
		goto cC
	}
	dQ = base.I32_wrap_i64(int64(uint64(am)>>52)) & 2047
	if bD == 0 {
		goto cD
	}
	aB = bD
	cy = U&4503599627370495 | 4503599627370496
cE:
	if dQ == 0 {
		goto cF
	}
	aC = dQ
	cz = am&4503599627370495 | 4503599627370496
cG:
	if aC < aB {
		goto cH
	}
	cC = cy
	bG = aB
cI:
	cD = cC - cz
	if cD < 0 {
		a1 = cC
		goto ah
	}
	if cD != 0 {
		a1 = cD
		goto ah
	}
	al = base.F64_mul(T, float64(0))
	goto n
cC:
	if cx == fS {
		goto cJ
	}
	fQ = T
cK:
	al = fQ
	goto n
cJ:
	fQ = base.F64_mul(T, float64(0))
	goto cK
cD:
	dR = 0
	fT = U << 12
	if 0 <= fT {
		goto cL
	}
	bE = dR
cM:
	aB = bE
	cy = U << (uint(base.I64_extend_i32_u(1-bE)) % 64)
	goto cE
cL:
	fU = fT
	dS = dR
cN:
	dT = dS - 1
	fV = fU << 1
	if 0 <= fV {
		fU = fV
		dS = dT
		goto cN
	}
	bE = dT
	goto cM
cF:
	dU = 0
	fW = am << 12
	if 0 <= fW {
		goto cO
	}
	bF = dU
cP:
	aC = bF
	cz = am << (uint(base.I64_extend_i32_u(1-bF)) % 64)
	goto cG
cO:
	fX = fW
	dV = dU
cQ:
	dW = dV - 1
	fY = fX << 1
	if 0 <= fY {
		fX = fY
		dV = dW
		goto cQ
	}
	bF = dW
	goto cP
cH:
	cA = cy
	dX = aB
cR:
	cB = cA - cz
	if cB < 0 {
		fZ = cA
		goto ai
	}
	if cB != 0 {
		fZ = cB
		goto ai
	}
	al = base.F64_mul(T, float64(0))
	goto n
cS:
	cC = f0
	bG = aC
	goto cI
ai:
	f0 = fZ << 1
	dY = dX - 1
	if aC < dY {
		cA = f0
		dX = dY
		goto cR
	}
	goto cS
ah:
	if uint64(a1) <= 4503599627370495 {
		goto cT
	}
	cF = a1
	aD = bG
cU:
	if 0 < aD {
		goto cV
	}
	f2 = int64(uint64(cF) >> (uint(base.I64_extend_i32_u(1-aD)) % 64))
cW:
	al = base.F64_reinterpret_i64(f2 | U&int64(-9223372036854775807-1))
	goto n
cT:
	cE = a1
	dZ = bG
cX:
	d0 = dZ - 1
	f1 = cE << 1
	if uint64(cE) < 2251799813685248 {
		cE = f1
		dZ = d0
		goto cX
	}
	cF = f1
	aD = d0
	goto cU
cV:
	f2 = cF - 4503599627370496 | base.I64_extend_i32_u(aD)<<52
	goto cW
bf:
	d = 0
	goto c
bk:
	d9 = i8 + jd
	jq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+204))
	if jr == 0 {
		goto u
	}
	ea = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ea != 0 {
		goto cY
	}
cZ:
	eb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if eb == 0 {
		goto u
	}
	jv = *(*int32)(unsafe.Add(a, uint32(eb)))
	jw = Fn13301(m, l0, jv)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	if 0 <= jw {
		goto u
	}
c0:
	jy = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, jy, n)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	jA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, jA, l)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	b = d9
	goto b
bg:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d3
	d4 = aG + aF<<2
	jg = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d3
	I = aE
	J = jg
	goto g
bh:
	ji = *(*int32)(unsafe.Add(a, uint32(bI-8)))
	d6 = ji
	goto bi
bj:
	I = 0
	J = l
	goto g
u:
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bJ == 0 {
		goto v
	}
	jC = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if jC == 0 {
		goto v
	}
	jD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ec = Fn13243(m, jD, bJ)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ec
	if ec != 0 {
		goto v
	}
	Fn13228(m, l0)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
v:
	Fn13234(m, l0, n)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	jH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, jH, l)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	b = d9
	goto b
cY:
	js = *(*int32)(unsafe.Add(a, uint32(ea)))
	jt = Fn13301(m, l0, js)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	if jt < 0 {
		goto c0
	}
	goto cZ
be:
	cw = 0
	goto A
bc:
	b = 0
	goto b
bd:
	d = 0
	goto c
aY:
	bL = 0
	goto aZ
a0:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if i == 0 {
		aI = f
		goto w
	}
	eg = *(*int32)(unsafe.Add(a, uint32(i)+92))
	if eg != 0 {
		goto c1
	}
	if K == 0 {
		aI = f
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ab == 0 {
		aI = f
		goto w
	}
	ac = 0
	j4 = m.G0
	aH = j4 - 16
	m.G0 = aH
	if ab == ac {
		ad = ac
		goto o
	}
	if K == 0 {
		ad = ac
		goto o
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if j5 == 0 {
		ad = ac
		goto o
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	ei = base.I32_rotl(eh, int32(15))
	ej = eh ^ 15104
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if ek != 0 {
		goto c2
	}
	eq = ei
	er = ej
c3:
	es = er * 9
	bO = 0
	et = es * 9
	eu = 5
	bP = base.I32_rotl(base.I32_rotl(eq+es, int32(7))*5+et, int32(7)) * eu
	bQ = bP ^ et + base.I32_rotl(bP, int32(14))
	bR = bQ ^ bP + base.I32_rotl(bQ, int32(26))
	ev = bR ^ bQ + base.I32_rotl(bR, eu)
	j6 = Fn12292(m, ab, K, ac, bO, ev^bR+base.I32_rotl(ev, int32(24)), aH+12)
	a = m.M
	j7 = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if j7 == bO {
		ad = bO
		goto o
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(j6)+16))
	ad = j8
o:
	m.G0 = aH + 16
	j9 = Fn13249(m, ad)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	aI = j9
w:
	bS = aI
c4:
	if bS == 0 {
		goto c5
	}
	Fn13234(m, l0, bS)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	b = bL
	goto b
c1:
	j1 = *(*int32)(unsafe.Add(a, uint32(i)+96))
	j2 = m.T0[eg].(func(*base.Module, int32, int32, int32) int32)(m, j1, K, 0)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	bS = j2
	goto c4
c2:
	bM = K + 1
	el = ek
	em = ei
	en = ej
c6:
	bN = (en + el&255) * 9
	eo = base.I32_rotl(bN+em, int32(7)) * 5
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if ep != 0 {
		bM = bM + 1
		el = ep
		em = eo
		en = bN
		goto c6
	}
	eq = eo
	er = bN
	goto c3
c5:
	kb = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = kb
	Fn13230(m, l0, 5, 9314280, c - -64)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	d = 0
	goto c
c7:
	km = *(*int32)(unsafe.Add(a, uint32(i)+56))
	kn = *(*int32)(unsafe.Add(a, uint32(km+aK)))
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+8))
	y = ko
	goto a4
a2:
	kh = *(*int32)(unsafe.Add(a, uint32(ez)+12))
	ki = Fn12692(m, kh, aa)
	a = m.M
	if ki != 0 {
		goto c7
	}
	kj = *(*int32)(unsafe.Add(a, uint32(i)+60))
	bT = kj
	goto a3
a5:
	kp = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = kp
	Fn13230(m, l0, 19, 9313721, c+80)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	d = 0
	goto c
a6:
	kr = *(*int32)(unsafe.Add(a, uint32(aM)+96))
	eD = m.T0[eC].(func(*base.Module, int32, int32, int32) int32)(m, kr, L, y)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	if eD != 0 {
		b5 = eD
		goto J
	}
	goto a7
a8:
	bU = L + 1
	eK = eJ
	eL = eH
	eM = eI
c8:
	bV = (eM + eK&255) * 9
	eN = base.I32_rotl(bV+eL, int32(7)) * 5
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if eO != 0 {
		bU = bU + 1
		eK = eO
		eL = eN
		eM = bV
		goto c8
	}
	eP = eN
	eQ = bV
	goto a9
bb:
	mG = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = base.I64_rotl(mG, int64(32))
	Fn13230(m, l0, 5, 9310126, c+96)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	d = 0
	goto c
aj:
	e4 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if e4 != 0 {
		goto c9
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if ag == 0 {
		goto da
	}
	aS = 0
	if s == aS {
		aU = aS
		goto x
	}
	if ag == 0 {
		aU = aS
		goto x
	}
	kP = Fn12692(m, ag, 8709409)
	a = m.M
	if kP != 0 {
		aU = 8874834
		goto x
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(s)+56))
	if kQ == 0 {
		goto ak
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(s)+60))
	if e6 <= 0 {
		goto ak
	}
	aT = 0
	e7 = e6
	e8 = aS
db:
	kR = *(*int32)(unsafe.Add(a, uint32(s)+56))
	e9 = *(*int32)(unsafe.Add(a, uint32(kR+aT)))
	if e9 != 0 {
		goto dc
	}
	ca = e7
dd:
	fa = e8 + 1
	if fa < ca {
		aT = aT + 4
		e7 = ca
		e8 = fa
		goto db
	}
ak:
	kV = *(*int32)(unsafe.Add(a, uint32(s)+88))
	kW = Fn12297(m, kV, ag)
	a = m.M
	aU = kW
x:
	aV = aU
de:
	if aV == 0 {
		goto df
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k3 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	fb = Fn13247(m, k2, k3, aV)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	if fb != 0 {
		cb = fb
		cc = aV
		goto al
	}
	mH = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = base.I64_rotl(mH, int64(32))
	Fn13230(m, l0, 9, 9310096, c+192)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	d = 0
	goto c
dg:
	b9 = kG + b8<<2 - 4
	e2 = aR
dh:
	kI = *(*int32)(unsafe.Add(a, uint32(b9)))
	if kI != 0 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 8885386
	Fn13230(m, l0, 10, 9315432, c+128)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	d = 0
	goto c
aV:
	b7 = 0
	b8 = b6
	goto aW
aX:
	if aR <= 0 {
		goto aj
	}
	kG = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	goto dg
di:
	e3 = e2 - 1
	if e3 != 0 {
		b9 = b9 - 4
		e2 = e3
		goto dh
	}
	goto aj
am:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	mI = *(*int64)(unsafe.Add(a, uint32(cd)+104))
	*(*int32)(unsafe.Add(a, uint32(cd)+108)) = fe
	k7 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(cd)+104)) = k7
	m.T0[fc].(func(*base.Module, int32, int32))(m, l0, fd)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int64)(unsafe.Add(a, uint32(k9)+104)) = mI
	la = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if la != 0 {
		b = b7
		goto b
	}
	lb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if lb == b6+1 {
		b = b7
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 8592135
	Fn13230(m, l0, 23, 9315432, c+160)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	d = 0
	goto c
c9:
	kK = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	fc = e4
	fd = aR
	fe = kK
	goto am
al:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = cc
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = cb
	k6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fc = cb
	fd = k6
	fe = cc
	goto am
da:
	kL = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	e5 = Fn13247(m, s, kL, 0)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	if e5 != 0 {
		cb = e5
		cc = f
		goto al
	}
	kN = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = kN
	Fn13230(m, l0, 9, 9314071, c+144)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	d = 0
	goto c
dj:
	kX = *(*int32)(unsafe.Add(a, uint32(s)+56))
	kY = *(*int32)(unsafe.Add(a, uint32(kX+aT)))
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+8))
	aV = kZ
	goto de
dc:
	kS = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	kT = Fn12692(m, kS, ag)
	a = m.M
	if kT != 0 {
		goto dj
	}
	kU = *(*int32)(unsafe.Add(a, uint32(s)+60))
	ca = kU
	goto dd
df:
	k0 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = k0
	Fn13230(m, l0, 19, 9313721, c+176)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	d = 0
	goto c
aU:
	cv = 0
	goto C
p:
	lO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if lO != 0 {
		goto dk
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if fv == -1 {
		b = aj
		goto b
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if fw == 0 {
		b = aj
		goto b
	}
	lP = *(*int32)(unsafe.Add(a, uint32(fw)))
	if lP != 1 {
		goto dl
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fx = 1
	fy = cn - fx
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if cn != fx {
		goto dm
	}
	fA = 0
dn:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fA
	fB = fz + fy<<2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = 0
	co = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	if co != 0 {
		goto do
	}
dp:
	Fn13234(m, l0, fC)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	b = aj
	goto b
e:
	lL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	lM = Fn13317(m, l0, lL+p*40)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	aj = lM
	goto p
f:
	ci = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ly = *(*int32)(unsafe.Add(a, uint32(ci+fh)))
	if ly != 17 {
		p = o
		goto e
	}
	fq = ci + ce*40
	lz = *(*int32)(unsafe.Add(a, uint32(fq)))
	if lz != 17 {
		p = o
		goto e
	}
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	if fr == -1 {
		p = o
		goto e
	}
	aW = ci + fr*40
	lA = *(*int32)(unsafe.Add(a, uint32(aW)))
	if lA != 13 {
		p = o
		goto e
	}
	lB = *(*int32)(unsafe.Add(a, uint32(aW)+28))
	if lB != 0 {
		p = o
		goto e
	}
	lC = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	if lC != 0 {
		p = o
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+24))
	if aX == 0 {
		p = o
		goto e
	}
	fs = 8446286
	if aX == fs {
		goto dq
	}
	if aX == 0 {
		goto dr
	}
	cj = aX
	ck = fs
ds:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if ft != lD {
		goto dt
	}
	fu = 1
	if ft != 0 {
		cj = cj + fu
		ck = ck + fu
		goto ds
	}
	aY = 1
y:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aY != 0 {
		goto du
	}
	if cl == -1 {
		aj = 0
		goto p
	}
	p = cl
	goto e
aQ:
	lr = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[lr].(func(*base.Module, int32))(m, fn)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	goto aR
aS:
	lt = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[lt].(func(*base.Module, int32))(m, fo)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	goto aT
dq:
	aY = 1
	goto y
dr:
	aY = 0
	goto y
dt:
	aY = 0
	goto y
du:
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = 0
	lE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = Fn13332(m, l0, lE+cl*40, c+236)
	a = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	lG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if lG != 0 {
		g = 1
		h = A
		goto d
	}
	Q = 2
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cm == 0 {
		g = Q
		h = A
		goto d
	}
	lH = *(*int32)(unsafe.Add(a, uint32(cm)))
	if lH != 1 {
		g = Q
		h = A
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	if aZ == 0 {
		g = Q
		h = A
		goto d
	}
	lI = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if lI == 0 {
		g = Q
		h = A
		goto d
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if lJ < 2 {
		g = Q
		h = A
		goto d
	}
	Fn13333(m, aZ)
	a = m.M
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	g = Q
	h = A
	goto d
dk:
	d = 0
	goto c
dl:
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 8814681
	Fn13230(m, l0, 11, 9315432, c+208)
	a = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	d = 0
	goto c
dm:
	lR = *(*int32)(unsafe.Add(a, uint32(fz+cn<<2-8)))
	fA = lR
	goto dn
do:
	fD = 1
	lS = *(*int32)(unsafe.Add(a, uint32(co)))
	Fn13334(m, l0, co, fv, fD, lS, fD)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	goto dp
aO:
	S = 0
	goto D
aN:
	mE = Fn13236(m, l0, cp)
	a = m.M
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, l6, cp)
	a = m.M
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cq == 0 {
		goto an
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if l8 == 3 {
		cs = cq
		goto ao
	}
	Fn13262(m, l0, 1)
	a = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cr == 0 {
		goto an
	}
	ma = *(*int32)(unsafe.Add(a, uint32(cr)))
	if ma == 3 {
		cs = cr
		goto ao
	}
an:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = 8814681
	Fn13230(m, l0, 11, 9315432, R+16)
	a = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	goto F
aL:
	l3 = *(*int32)(unsafe.Add(a, uint32(fH+a0<<2-8)))
	fI = l3
	goto aM
ao:
	mF = *(*float64)(unsafe.Add(a, uint32(cs)+16))
	*(*float64)(unsafe.Add(a, uint32(cs)+16)) = base.F64_sub(mF, mE)
	goto F
aI:
	mj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	mk = Fn13317(m, l0, mj+fM*40)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	mm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if mm != 0 {
		goto z
	}
	fN = mk + cw
	goto aJ
}
func Fn13330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var w, gB, W, c5, gC, gD, j, x, q, ay, aW, bw, aX, c6, c7, c8 int32
	var gE, c9, da, gF, U, db, bx, by, dc, gG, dd, aY, gH, de, df, dg int32
	var aZ, dh, gI, di, bz, bA, bB, dj, gJ, dk, az, gK, bC, dl, aA, ah int32
	var dm, dn, do, dp, dq, dr, bD, ds, dt, bE, du, dv, bF, dw, dx, dy int32
	var dz, bG, bH, bI, bJ, dA, dB, bK, dC, dD, dE, X, dF, bL, dG, gL int32
	var gM, gN, gO, gP, gQ, dH, bM, bN, dI, gR, ai, gS, gT, gU, bO, gV int32
	var gW, y, Y, V, bP, dJ, dK, gX, z, A, I, t, a0, gY, gZ, dL int32
	var dM, P, g0, bQ, Q, g1, dN, dO, g2, bR, g3, bS, dP, dQ, h, i int32
	var B, R, a1, r, g4, dR, dS, a2, bT, s, bU, g5, g6, g7, g8, a3 int32
	var g9, g, dT, bV, dU, J, c, d, a4, bW, dV, ha, b, hb, p, S int32
	var Z, hc, hd, bX, bY, he, hf, dW, aB, hg, dX, dY, bZ, hh, b0, dZ int32
	var hi, hj, d0, d1, a5, a6, a7, u, a8, aj, a9, ba, hk, d2, aC, hl int32
	var d3, d4, b1, hm, b2, d5, hn, aD, aa, ap, b3, d6, d7, bb, ho, d8 int32
	var d9, b4, ea, b5, K, hp, hq, b6, b7, hr, hs, C, D, ht, hu, bc int32
	var eb, bd, ec, ed, ee, L, ef, eg, be, eh, ei, ej, ek, ak, el, em int32
	var en, eo, ep, eq, er, es, et, b8, eu, ev, hv, hw, hx, hy, hz, hA int32
	var hB, ew, ex, b9, aq, ey, ez, eA, eB, eC, eD, eE, eF, eG, ca, eH int32
	var eI, hC, hD, hE, hF, hG, hH, hI, eJ, eK, cb, ab, ac, cc, cd, hJ int32
	var hK, hL, hM, ce, cf, hN, hO, eL, cg, al, l, o, T, ad, hP, hQ int32
	var ch, ci, hR, hS, eM, aE, hT, eN, eO, cj, hU, ck, eP, hV, hW, eQ int32
	var eR, bf, bg, bh, v, bi, am, bj, bk, hX, eS, aF, hY, eT, eU, cl int32
	var hZ, cm, eV, h0, aG, ae, ar, cn, eW, eX, bl, h1, eY, eZ, co, e0 int32
	var cp, N, h2, h3, cq, cr, h4, h5, E, F, h6, h7, bm, e1, bn, e2 int32
	var e3, e4, O, e5, e6, bo, e7, e8, e9, fa, an, fb, fc, fd, fe, ff int32
	var fg, fh, fi, fj, cs, fk, fl, h8, h9, ia, ib, ic, id, ie, fm, fn int32
	var ct, as, fo, fp, fq, fr, fs, ft, fu, fv, fw, cu, fx, fy, ig, ih int32
	var ii, ij, ik, il, im, fz, fA, cv, af, ag, cw, cx, in, io, ip, iq int32
	var cy, cz, ir, is, fB, cA, ao, n, aH, fC, it, iu, iv, fD, iw, ix int32
	var iy, iz, iA, iB, iC, iD, iE, fE, fF, iF, iG, iH, iI, iJ, fG, iK int32
	var iL, iM, iN, iO, iP, iQ, fH, iR, iS, iT, iU, iV, fI, iW, iX, iY int32
	var iZ, i0, i1, cB, cC, cD, fJ, i2, fK, aI, fL, i3, i4, i5, i6, i7 int32
	var cE, fM, i8, i9, ja, jb, jc, fN, cF, cG, cH, fO, jd, fP, aJ, fQ int32
	var je, jf, jg, jh, ji, fR, jj, jk, jl, jm, jn, jo, jp, fS, jq, jr int32
	var js, jt, ju, fT, cI, cJ, cK, fU, jv, fV, aK, fW, jw, jx, jy, jz int32
	var jA, cL, cM, cN, cO, fX, jB, fY, aL, bp, jC, fZ, jD, jE, bq, cP int32
	var cQ, f0, jF, f1, aM, f2, jG, jH, jI, cR, cS, cT, f3, jJ, f4, aN int32
	var cU, f5, jK, jL, jM, jN, jO, cV, cW, cX, f6, jP, f7, aO, f8, jQ int32
	var jR, jS, jT, jU, jV, jW, jX, cY, cZ, c0, f9, jY, ga, aP, gb, jZ int32
	var j0, j1, j2, j3, j4, j5, j6, j7, e, f, gc, j8, j9, gd, ka, kb int32
	var kc, kd, ge, ke, kf, br, bs, kg, gf, c1, gg, kh, ki, kj, gh, kk int32
	var kl, gi, c2, c3, aQ, aR, aS, km, k, G, H, kn, gj, gk, gl, ko int32
	var kp, kq, bt, kr, ks, at, gm, gn, gp, c4, gq, aT, kt, au, ku, gr int32
	var kv, gs, kw, kx, gt, ky, kz, kA, kB, kC, av, gu, kD, gv, kE, kF int32
	var kG, kH, gw, aU, aw, gx, kI, kJ, gy, kK, bu, gz, kL, kM, kN, bv int32
	var kO, gA, kP, kQ, ax int32
	var aV float64
	w = 0
	gB = m.G0
	W = gB - 48
	m.G0 = W
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c5 != 0 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(W))) = 8814681
	Fn13230(m, l0, 11, 9315432, W)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	ax = 0
r:
	m.G0 = W + 48
	return ax
aq:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 0 < aX {
		goto ar
	}
	U = w
as:
	if q == 0 {
		y = w
		goto L
	}
	if j != 0 {
		goto at
	}
au:
	Fn13235(m, j, U)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W)+32)) = q
	Fn13230(m, l0, 19, 9313721, W+32)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	ax = 0
	goto r
ao:
	gC = *(*int32)(unsafe.Add(a, uint32(c5)))
	if gC == 1 {
		goto aq
	}
	goto ap
a:
	return 0
ar:
	c6 = 1
	c7 = aX - c6
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aX != c6 {
		goto av
	}
	c9 = w
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c9
	da = c8 + c7<<2
	gF = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	U = gF
	goto as
av:
	gE = *(*int32)(unsafe.Add(a, uint32(c8+aX<<2-8)))
	c9 = gE
	goto aw
L:
	Y = 0
	V = 8947
	switch bw - 1 {
	case 0:
		z = l3
		A = Y
		I = 8948
		t = V
		goto h
	case 1:
		goto ax
	case 2:
		goto ay
	case 3:
		goto az
	case 4:
		goto aA
	case 5:
		goto aB
	case 6:
		goto aC
	case 7:
		goto aD
	case 8:
		goto aE
	case 9:
		goto aF
	case 10:
		goto aG
	case 11:
		goto aH
	case 12:
		goto aI
	default:
	}
	Fn13235(m, j, U)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	ax = 0
	goto r
at:
	db = 8709409
	if q == db {
		goto aJ
	}
	if q == 0 {
		goto aK
	}
	bx = q
	by = db
aL:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if dc != gG {
		goto aM
	}
	dd = 1
	if dc != 0 {
		bx = bx + dd
		by = by + dd
		goto aL
	}
	aY = 1
M:
	if aY != 0 {
		y = 8874834
		goto L
	}
	gH = *(*int32)(unsafe.Add(a, uint32(j)+56))
	if gH == 0 {
		goto aa
	}
	de = *(*int32)(unsafe.Add(a, uint32(j)+60))
	if de <= 0 {
		goto aa
	}
	df = 0
	dg = de
	aZ = df
	dh = df
aN:
	gI = *(*int32)(unsafe.Add(a, uint32(j)+56))
	di = *(*int32)(unsafe.Add(a, uint32(gI+aZ)))
	if di != 0 {
		goto aO
	}
	bC = dg
aP:
	dl = dh + 1
	if dl < bC {
		dg = bC
		aZ = aZ + 4
		dh = dl
		goto aN
	}
aa:
	aA = *(*int32)(unsafe.Add(a, uint32(j)+88))
	ah = 0
	if aA == ah {
		ai = ah
		goto o
	}
	if q == 0 {
		ai = ah
		goto o
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if dm == 0 {
		ai = ah
		goto o
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	do = base.I32_rotl(dn, int32(15))
	dp = dn ^ 15104
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if dq != 0 {
		goto aQ
	}
	bF = dp
	dw = do
aR:
	dx = *(*int32)(unsafe.Add(a, uint32(aA)))
	dy = bF * 81
	dz = 7
	bG = 5
	bH = base.I32_rotl(dy+base.I32_rotl(dw+bF*9, dz)*bG, dz) * bG
	bI = bH ^ dy + base.I32_rotl(bH, int32(14))
	bJ = bI ^ bH + base.I32_rotl(bI, int32(26))
	dA = bJ ^ bI + base.I32_rotl(bJ, bG)
	dB = dA ^ bJ + base.I32_rotl(dA, int32(24))
	bK = dm - 1
	dC = dB & bK
	dD = dx + dC*20
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	if dE == 0 {
		ai = ah
		goto o
	}
	X = dD
	dF = dE
	bL = 0
aS:
	if dF != dB|-2147483648 {
		goto N
	}
	dG = *(*int32)(unsafe.Add(a, uint32(X)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if gL == 0 {
		goto O
	}
	if q != dG {
		goto O
	}
	gM = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if gM != 0 {
		goto O
	}
	gN = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if gN == 0 {
		goto ab
	}
O:
	gO = Fn28015(m, dG, q)
	a = m.M
	if gO != 0 {
		goto N
	}
	gP = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if gP != 0 {
		goto N
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if gQ == 0 {
		goto ab
	}
N:
	dH = bL + (dC + 1)
	if dH&bK != 0 {
		goto aT
	}
	bM = dx
aU:
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if bN == 0 {
		ai = ah
		goto o
	}
	dI = bL + 1
	if uint32(dI) <= uint32((dH-bN)&bK) {
		X = bM
		dF = bN
		bL = dI
		goto aS
	}
	ai = ah
o:
	bO = ai
aV:
	if bO != 0 {
		y = bO
		goto L
	}
	goto au
aJ:
	aY = 1
	goto M
aK:
	aY = 0
	goto M
aM:
	aY = 0
	goto M
aW:
	gS = *(*int32)(unsafe.Add(a, uint32(j)+56))
	gT = *(*int32)(unsafe.Add(a, uint32(gS+aZ)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+8))
	bO = gU
	goto aV
aO:
	bz = *(*int32)(unsafe.Add(a, uint32(di)+12))
	if bz == q {
		goto aX
	}
	if bz == 0 {
		goto aY
	}
	if q == 0 {
		goto aZ
	}
	bA = bz
	bB = q
a0:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if dj != gJ {
		goto a1
	}
	dk = 1
	if dj != 0 {
		bA = bA + dk
		bB = bB + dk
		goto a0
	}
	az = 1
w:
	if az != 0 {
		goto aW
	}
	gK = *(*int32)(unsafe.Add(a, uint32(j)+60))
	bC = gK
	goto aP
aX:
	az = 1
	goto w
aY:
	az = 0
	goto w
aZ:
	az = 0
	goto w
a1:
	az = 0
	goto w
aQ:
	dr = dq
	bD = q + 1
	ds = dp
	dt = do
a2:
	bE = (ds + dr&255) * 9
	du = base.I32_rotl(bE+dt, int32(7)) * 5
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if dv != 0 {
		dr = dv
		bD = bD + 1
		ds = bE
		dt = du
		goto a2
	}
	bF = bE
	dw = du
	goto aR
a3:
	gR = *(*int32)(unsafe.Add(a, uint32(X)+16))
	ai = gR
	goto o
ab:
	goto a3
aT:
	bM = X + 20
	goto aU
h:
	a0 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if a0 != 0 {
		goto a4
	}
a5:
	Fn13234(m, l0, U)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	ax = 0
	goto r
ax:
	z = l3
	A = Y
	I = 8962
	t = V
	goto h
aI:
	z = 0
	A = Y
	I = 8961
	t = 8949
	goto h
aH:
	z = l3
	A = Y
	I = 8960
	t = V
	goto h
aG:
	z = l3
	A = Y
	I = 8959
	t = V
	goto h
aF:
	z = l3
	A = Y
	I = 8958
	t = V
	goto h
aE:
	z = 0
	A = Y
	I = 8957
	t = 8949
	goto h
aD:
	z = 0
	A = l2
	I = 8956
	t = V
	goto h
aC:
	z = 0
	A = l2
	I = 8955
	t = V
	goto h
aB:
	z = 0
	A = l2
	I = 8954
	t = V
	goto h
aA:
	z = 0
	A = l2
	I = 8953
	t = V
	goto h
az:
	if ay != 0 {
		goto a6
	}
	bP = 8952
a7:
	if aW != 3 {
		goto a8
	}
	dJ = bP
a9:
	if aW == 5 {
		goto ba
	}
	dK = dJ
bb:
	z = 0
	A = l2
	I = dK
	t = 8949
	goto h
ay:
	z = 0
	A = Y
	I = 8950
	t = 8949
	goto h
a6:
	bP = 8951
	goto a7
a8:
	dJ = 8951
	goto a9
ba:
	dK = bP
	goto bb
bc:
	dL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dL == -1 {
		goto bd
	}
	P = 1
	g0 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bQ = *(*int32)(unsafe.Add(a, uint32(g0)+8))
	Q = bQ + dL*40
	g1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(P) < uint32(g1-15) {
		h = w
		i = P
		B = Q
		R = P
		goto j
	}
	dN = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if dN == -1 {
		h = w
		i = P
		B = Q
		R = 1
		goto j
	}
	dO = bQ + dN*40
	g2 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if g2 != 11 {
		h = w
		i = P
		B = Q
		R = 1
		goto j
	}
	bR = *(*int32)(unsafe.Add(a, uint32(dO)+24))
	if bR == 0 {
		h = w
		i = P
		B = Q
		R = 1
		goto j
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if g3 != 3 {
		h = w
		i = P
		B = Q
		R = 1
		goto j
	}
	aV = *(*float64)(unsafe.Add(a, uint32(bR)+16))
	if base.F64_gt(aV, float64(-2.147483648e+09)) == 0 {
		h = w
		i = P
		B = Q
		R = 1
		goto j
	}
	if base.F64_lt(aV, float64(2.147483647e+09)) == 0 {
		h = w
		i = P
		B = Q
		R = 1
		goto j
	}
	bS = base.I32_trunc_sat_f64_s(aV)
	if base.F64_ne(base.F64_trunc(aV), aV) != 0 {
		h = bS
		i = P
		B = Q
		R = 1
		goto j
	}
	dP = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if dP == -1 {
		goto be
	}
	h = bS
	i = P
	B = bQ + dP*40
	R = 0
j:
	a1 = 0
	r = base.B2i32(B == a1) & base.B2i32(l4 != a1)
	g4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dR = 3
	dS = bw - dR
	a2 = a1
	bT = a1
	s = w
	bU = w
bf:
	g5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g5 != 0 {
		k = a2
		G = bT
		H = s
		goto i
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6+bU<<2)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g7
	if a2 == 0 {
		goto bg
	}
	g = a2
bh:
	dT = bU + 1
	bV = 0
	dU = bV
	J = bT
	c = bV
	d = bV
bi:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(a4)+204))
	if bW != 0 {
		goto bj
	}
bk:
	b = m.T0[I].(func(*base.Module, int32, int32) int32)(m, l0, dU)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	if b == 0 {
		goto s
	}
	if A == 0 {
		goto P
	}
	p = *(*int32)(unsafe.Add(a, uint32(A)))
	if p == 0 {
		goto P
	}
	if b == p {
		goto s
	}
	if J&255 != 0 {
		goto P
	}
	S = 0
	if p == S {
		goto bl
	}
	if b == 0 {
		goto bm
	}
	if p == b {
		goto bn
	}
	Z = 1
	hc = *(*int32)(unsafe.Add(a, uint32(p)+4))
	switch hc - Z {
	case 0:
		goto bo
	case 1:
		goto bp
	case 2, 3, 6, 7:
		goto bq
	default:
		u = p
		a8 = S
		aj = S
		a9 = Z
	case 17:
		al = Z
		goto k
	}
Q:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 18 < uint32(ba) {
		aD = S
		goto t
	}
	if int32(1)<<(uint(ba)%32)&408 == 0 {
		goto br
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if d2 != 0 {
		goto bs
	}
	d4 = b
bt:
	b1 = *(*int32)(unsafe.Add(a, uint32(d4)+20))
	if b1 == 0 {
		aD = b
		goto t
	}
	hm = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if hm != 1 {
		aD = b
		goto t
	}
	b2 = b1
	d5 = 2
bu:
	hn = *(*int32)(unsafe.Add(a, uint32(b2)+40))
	if 0 <= hn {
		aD = b
		goto t
	}
	aa = b2
	ap = d5
	b3 = b
ac:
	if aa == u {
		goto bv
	}
	if aj < 2 {
		goto R
	}
	if ap != 3 {
		goto R
	}
	d9 = u
bw:
	b4 = *(*int32)(unsafe.Add(a, uint32(d9)+20))
	if b4 == 0 {
		goto R
	}
	if b4 != aa {
		d9 = b4
		goto bw
	}
	l = 1
c:
	if 0 <= l {
		goto s
	}
P:
	if z == 0 {
		goto S
	}
	o = *(*int32)(unsafe.Add(a, uint32(z)))
	if o == 0 {
		goto S
	}
	if b == o {
		goto s
	}
	if J&255 != 0 {
		goto S
	}
	T = 0
	if b == T {
		goto bx
	}
	if o == 0 {
		goto by
	}
	if b == o {
		goto bz
	}
	ad = 1
	hP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch hP - ad {
	case 0:
		goto bA
	case 1:
		goto bB
	case 2, 3, 6, 7:
		goto bC
	default:
		v = b
		bi = T
		am = T
		bj = ad
	case 17:
		ao = ad
		goto l
	}
T:
	bk = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if 18 < uint32(bk) {
		aG = T
		goto u
	}
	if int32(1)<<(uint(bk)%32)&408 == 0 {
		goto bD
	}
	eS = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if eS != 0 {
		goto bE
	}
	eU = o
bF:
	cl = *(*int32)(unsafe.Add(a, uint32(eU)+20))
	if cl == 0 {
		aG = o
		goto u
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	if hZ != 1 {
		aG = o
		goto u
	}
	cm = cl
	eV = 2
bG:
	h0 = *(*int32)(unsafe.Add(a, uint32(cm)+40))
	if 0 <= h0 {
		aG = o
		goto u
	}
	ae = cm
	ar = eV
	cn = o
ad:
	if ae == v {
		goto bH
	}
	if am < 2 {
		goto U
	}
	if ar != 3 {
		goto U
	}
	eZ = v
bI:
	co = *(*int32)(unsafe.Add(a, uint32(eZ)+20))
	if co == 0 {
		goto U
	}
	if co != ae {
		eZ = co
		goto bI
	}
	n = 1
d:
	if 0 <= n {
		goto s
	}
S:
	switch aW {
	case 0:
		goto bJ
	case 1:
		goto bK
	case 2:
		goto bL
	case 3:
		goto bM
	default:
		e = c
		f = d
	case 5:
		goto bN
	}
b:
	gc = J + 1
	j8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j8 == 0 {
		dU = b
		J = gc
		c = e
		d = f
		goto bi
	}
	k = g
	G = gc
	H = s
i:
	kn = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if kn == 0 {
		goto ae
	}
	gj = *(*int32)(unsafe.Add(a, uint32(U)+28))
	if gj == 0 {
		goto ae
	}
	gk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(gk)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(gk)+28)) = gj
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = gl
	*(*int32)(unsafe.Add(a, uint32(U)+28)) = gl
ae:
	Fn13235(m, j, U)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	if H != 0 {
		at = H
		goto V
	}
	if k != 0 {
		goto bO
	}
bP:
	kq = *(*int32)(unsafe.Add(a, _consts[50]))
	bt = m.T0[kq].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	if bt != 0 {
		goto bQ
	}
	Fn13228(m, l0)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	at = 0
V:
	if k == 0 {
		goto af
	}
	if k == at {
		goto af
	}
	gm = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gm != 0 {
		goto bR
	}
bS:
	kG = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[kG].(func(*base.Module, int32))(m, k)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
af:
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if gw == 0 {
		goto W
	}
	aU = *(*int32)(unsafe.Add(a, uint32(gw)+200))
	if aU == 0 {
		goto W
	}
	aw = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if aw == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = at
	gx = 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gx
	kI = *(*int32)(unsafe.Add(a, uint32(aw)+24))
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = kI
	*(*int32)(unsafe.Add(a, uint32(aw)+24)) = 0
	kJ = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = kJ - gx
	bv = aw
X:
	Fn13234(m, l0, bv)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g4
	gA = *(*int32)(unsafe.Add(a, uint32(j)+120))
	if gA == 0 {
		ax = G
		goto r
	}
	kP = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[kP].(func(*base.Module, int32))(m, gA)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+120)) = 0
	ax = G
	goto r
a4:
	gY = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 0 < gY {
		goto bc
	}
	goto a5
bd:
	dM = 1
	h = w
	i = dM
	B = w
	R = dM
	goto j
be:
	dQ = 0
	h = bS
	i = dQ
	B = dQ
	R = 1
	goto j
x:
	km = *(*int32)(unsafe.Add(a, uint32(a0)))
	if dT < km {
		a2 = aQ
		bT = aR
		s = aS
		bU = dT
		goto bf
	}
	k = aQ
	G = aR
	H = aS
	goto i
e:
	if s == 0 {
		goto bT
	}
	gh = m.T0[t].(func(*base.Module, int32, int32) int32)(m, s, g)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	if gh == 0 {
		goto bU
	}
	gi = gh
bV:
	c2 = gi
	c3 = g
bW:
	if l4 == 0 {
		goto bX
	}
	k = c3
	G = J + 1
	H = c2
	goto i
f:
	Fn13228(m, l0)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	goto e
g:
	c1 = J + 1
	if s == 0 {
		goto bY
	}
	gg = m.T0[t].(func(*base.Module, int32, int32) int32)(m, s, g)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	if gg != 0 {
		k = g
		G = c1
		H = gg
		goto i
	}
	Fn13228(m, l0)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	k = g
	G = c1
	H = 0
	goto i
bZ:
	Fn13228(m, l0)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	gf = 0
	k = gf
	G = gf
	H = s
	goto i
bg:
	g8 = *(*int32)(unsafe.Add(a, _consts[50]))
	a3 = m.T0[g8].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	if a3 == 0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(a3))) = 0
	g = a3
	goto bh
bJ:
	k = g
	G = aW
	H = s
	goto i
b0:
	j9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j9 != 0 {
		k = g
		G = J
		H = s
		goto i
	}
	if B == 0 {
		goto ag
	}
	gd = *(*int32)(unsafe.Add(a, uint32(g)))
	if gd <= 0 {
		aQ = g
		aR = J
		aS = s
		goto x
	}
	if R == 0 {
		goto b1
	}
	Fn13339(m, l0, B, g, 1, gd, d)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
b2:
	kc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if kc == 0 {
		goto ag
	}
	k = g
	G = 0
	H = s
	goto i
bj:
	dV = *(*int32)(unsafe.Add(a, uint32(a4)+208))
	if !(uint32(bW-1) < uint32(dV)) {
		*(*int32)(unsafe.Add(a, uint32(a4)+208)) = dV + 1
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+208)) = bW
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = 8936175
	Fn13230(m, l0, 25, 9315432, W+16)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	k = g
	G = J
	H = s
	goto i
s:
	goto b0
bl:
	l = -2
	goto c
bm:
	l = -2
	goto c
bn:
	l = 0
	goto c
k:
	l = al
	goto c
m:
	ht = *(*int32)(unsafe.Add(a, uint32(C)+28))
	if ht == D {
		goto b3
	}
	hu = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if hu == D {
		goto b4
	}
	bc = 0
	eb = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if eb != 0 {
		goto b5
	}
	L = bc
	ef = C
b6:
	eg = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if eg != 0 {
		goto b7
	}
	ek = D
	ak = bc
b8:
	if ek != ef {
		goto b9
	}
	if ak <= L {
		b9 = D
		aq = ak
		goto ah
	}
	el = (ak - L) & 7
	if el == 0 {
		goto ca
	}
	em = ak
	en = D
	eo = el
cb:
	ep = 1
	eq = em - ep
	er = *(*int32)(unsafe.Add(a, uint32(en)+20))
	es = eo - ep
	if es != 0 {
		em = eq
		en = er
		eo = es
		goto cb
	}
	et = eq
	b8 = er
cc:
	if 4294967288 < uint32(L-ak) {
		b9 = b8
		aq = L
		goto ah
	}
	eu = et
	ev = b8
cd:
	hv = *(*int32)(unsafe.Add(a, uint32(ev)+20))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+20))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+20))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+20))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+20))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+20))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+20))
	ew = *(*int32)(unsafe.Add(a, uint32(hB)+20))
	ex = eu - 8
	if L < ex {
		eu = ex
		ev = ew
		goto cd
	}
	b9 = ew
	aq = L
ah:
	if L <= aq {
		cb = C
		goto ai
	}
	ey = (L - aq) & 7
	if ey == 0 {
		goto ce
	}
	ez = L
	eA = C
	eB = ey
cf:
	eC = 1
	eD = ez - eC
	eE = *(*int32)(unsafe.Add(a, uint32(eA)+20))
	eF = eB - eC
	if eF != 0 {
		ez = eD
		eA = eE
		eB = eF
		goto cf
	}
	eG = eD
	ca = eE
cg:
	if 4294967288 < uint32(aq-L) {
		cb = ca
		goto ai
	}
	eH = eG
	eI = ca
ch:
	hC = *(*int32)(unsafe.Add(a, uint32(eI)+20))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+20))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+20))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+20))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+20))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+20))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+20))
	eJ = *(*int32)(unsafe.Add(a, uint32(hI)+20))
	eK = eH - 8
	if aq < eK {
		eH = eK
		eI = eJ
		goto ch
	}
	cb = eJ
ai:
	ab = cb
	ac = b9
ci:
	cc = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	if cc == cd {
		goto cj
	}
	if cc == 0 {
		goto ck
	}
	if cd != 0 {
		ab = cd
		ac = cc
		goto ci
	}
	l = -2
	goto c
Y:
	C = b
	D = p
	goto m
y:
	u = a5
	a8 = p
	aj = a6
	a9 = a7
	goto Q
aj:
	a5 = d0
	a6 = d1
	a7 = 0
	goto y
bp:
	hj = *(*int32)(unsafe.Add(a, uint32(p)+20))
	d0 = hj
	d1 = 1
	goto aj
bq:
	dW = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if dW != 0 {
		goto cl
	}
	dY = p
cm:
	bZ = *(*int32)(unsafe.Add(a, uint32(dY)+20))
	if bZ == 0 {
		goto cn
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	if hh != 1 {
		goto co
	}
	b0 = bZ
	dZ = 2
cp:
	hi = *(*int32)(unsafe.Add(a, uint32(b0)+40))
	if hi < 0 {
		d0 = b0
		d1 = dZ
		goto aj
	}
	a5 = p
	a6 = 0
	a7 = Z
	goto y
bo:
	hd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if hd != 1 {
		goto cq
	}
	bX = *(*int32)(unsafe.Add(a, uint32(p)+40))
	if 0 <= bX {
		goto Y
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if 0 <= bY {
		goto Y
	}
	he = *(*int32)(unsafe.Add(a, uint32(p)+32))
	hf = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if he != hf {
		goto Y
	}
	if bY < bX {
		goto cr
	}
	if bY <= bX {
		goto cs
	}
	l = -1
	goto c
cq:
	u = p
	a8 = S
	aj = S
	a9 = Z
	goto Q
cr:
	l = 1
	goto c
cs:
	u = p
	a8 = S
	aj = S
	a9 = Z
	goto Q
cl:
	aB = dW
ct:
	hg = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if hg == 1 {
		b0 = aB
		dZ = 3
		goto cp
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aB)+28))
	if dX != 0 {
		aB = dX
		goto ct
	}
	dY = aB
	goto cm
cn:
	a5 = p
	a6 = S
	a7 = Z
	goto y
co:
	a5 = p
	a6 = S
	a7 = Z
	goto y
z:
	hp = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if hp != 1 {
		C = K
		D = u
		goto m
	}
	hq = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if hq != 1 {
		C = K
		D = u
		goto m
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(u)+40))
	if 0 <= b6 {
		C = K
		D = u
		goto m
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(K)+40))
	if 0 <= b7 {
		C = K
		D = u
		goto m
	}
	hr = *(*int32)(unsafe.Add(a, uint32(u)+32))
	hs = *(*int32)(unsafe.Add(a, uint32(K)+32))
	if hr != hs {
		C = K
		D = u
		goto m
	}
	if b7 < b6 {
		goto cu
	}
	if b7 <= b6 {
		C = K
		D = u
		goto m
	}
	l = -1
	goto c
t:
	if a9 != 0 {
		K = b
		goto z
	}
	aa = b
	ap = 0
	b3 = aD
	goto ac
br:
	if ba == 2 {
		hk = *(*int32)(unsafe.Add(a, uint32(b)+20))
		aa = hk
		ap = 1
		b3 = b
		goto ac
	}
	if ba != 18 {
		aD = S
		goto t
	}
	l = 1
	goto c
bs:
	aC = d2
cv:
	hl = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if hl == 1 {
		b2 = aC
		d5 = 3
		goto bu
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aC)+28))
	if d3 != 0 {
		aC = d3
		goto cv
	}
	d4 = aC
	goto bt
bv:
	if ap == aj {
		goto cw
	}
	if aj < ap {
		goto cx
	}
	d8 = -1
cy:
	l = d8
	goto c
cw:
	d6 = b3
cz:
	d7 = -1
	bb = *(*int32)(unsafe.Add(a, uint32(d6)+28))
	if bb == 0 {
		al = d7
		goto k
	}
	if bb == a8 {
		goto cA
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if ho != 1 {
		d6 = bb
		goto cz
	}
	al = d7
	goto k
cA:
	l = 1
	goto c
cx:
	d8 = 1
	goto cy
R:
	if aj != 3 {
		K = aa
		goto z
	}
	if ap < 2 {
		K = aa
		goto z
	}
	ea = aa
cB:
	b5 = *(*int32)(unsafe.Add(a, uint32(ea)+20))
	if b5 == 0 {
		K = aa
		goto z
	}
	if b5 != u {
		ea = b5
		goto cB
	}
	al = -1
	goto k
cu:
	l = 1
	goto c
b3:
	l = 1
	goto c
b4:
	l = -1
	goto c
b5:
	bd = eb
	ec = bc
cC:
	if bd == D {
		al = 1
		goto k
	}
	ed = ec + 1
	ee = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	if ee != 0 {
		bd = ee
		ec = ed
		goto cC
	}
	L = ed
	ef = bd
	goto b6
b7:
	be = eg
	eh = bc
cD:
	if C == be {
		goto cE
	}
	ei = eh + 1
	ej = *(*int32)(unsafe.Add(a, uint32(be)+20))
	if ej != 0 {
		be = ej
		eh = ei
		goto cD
	}
	ek = be
	ak = ei
	goto b8
cE:
	l = -1
	goto c
b9:
	l = -2
	goto c
ca:
	et = ak
	b8 = D
	goto cc
ce:
	eG = L
	ca = C
	goto cg
cj:
	hJ = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	if ac == hJ {
		al = 1
		goto k
	}
	hK = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	if hK == ac {
		goto cF
	}
	hL = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if hL != 1 {
		goto p
	}
	hM = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if hM != 1 {
		goto p
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ac)+40))
	if 0 <= ce {
		goto p
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ab)+40))
	if 0 <= cf {
		goto p
	}
	hN = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	hO = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	if hN != hO {
		goto p
	}
	if cf < ce {
		goto cG
	}
	if cf <= ce {
		goto p
	}
	l = -1
	goto c
ck:
	l = -2
	goto c
cF:
	l = -1
	goto c
p:
	eL = ac
cH:
	cg = *(*int32)(unsafe.Add(a, uint32(eL)+24))
	if cg == 0 {
		goto cI
	}
	if ab != cg {
		eL = cg
		goto cH
	}
	al = 1
	goto k
cG:
	l = 1
	goto c
cI:
	l = -1
	goto c
bx:
	n = -2
	goto d
by:
	n = -2
	goto d
bz:
	n = 0
	goto d
l:
	n = ao
	goto d
n:
	h6 = *(*int32)(unsafe.Add(a, uint32(E)+28))
	if h6 == F {
		goto cJ
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if h7 == F {
		goto cK
	}
	bm = 0
	e1 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if e1 != 0 {
		goto cL
	}
	O = bm
	e5 = E
cM:
	e6 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if e6 != 0 {
		goto cN
	}
	fa = F
	an = bm
cO:
	if fa != e5 {
		goto cP
	}
	if an <= O {
		ct = F
		as = an
		goto ak
	}
	fb = (an - O) & 7
	if fb == 0 {
		goto cQ
	}
	fc = an
	fd = F
	fe = fb
cR:
	ff = 1
	fg = fc - ff
	fh = *(*int32)(unsafe.Add(a, uint32(fd)+20))
	fi = fe - ff
	if fi != 0 {
		fc = fg
		fd = fh
		fe = fi
		goto cR
	}
	fj = fg
	cs = fh
cS:
	if 4294967288 < uint32(O-an) {
		ct = cs
		as = O
		goto ak
	}
	fk = fj
	fl = cs
cT:
	h8 = *(*int32)(unsafe.Add(a, uint32(fl)+20))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+20))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+20))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+20))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+20))
	id = *(*int32)(unsafe.Add(a, uint32(ic)+20))
	ie = *(*int32)(unsafe.Add(a, uint32(id)+20))
	fm = *(*int32)(unsafe.Add(a, uint32(ie)+20))
	fn = fk - 8
	if O < fn {
		fk = fn
		fl = fm
		goto cT
	}
	ct = fm
	as = O
ak:
	if O <= as {
		cv = E
		goto al
	}
	fo = (O - as) & 7
	if fo == 0 {
		goto cU
	}
	fp = O
	fq = E
	fr = fo
cV:
	fs = 1
	ft = fp - fs
	fu = *(*int32)(unsafe.Add(a, uint32(fq)+20))
	fv = fr - fs
	if fv != 0 {
		fp = ft
		fq = fu
		fr = fv
		goto cV
	}
	fw = ft
	cu = fu
cW:
	if 4294967288 < uint32(as-O) {
		cv = cu
		goto al
	}
	fx = fw
	fy = cu
cX:
	ig = *(*int32)(unsafe.Add(a, uint32(fy)+20))
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+20))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+20))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+20))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+20))
	il = *(*int32)(unsafe.Add(a, uint32(ik)+20))
	im = *(*int32)(unsafe.Add(a, uint32(il)+20))
	fz = *(*int32)(unsafe.Add(a, uint32(im)+20))
	fA = fx - 8
	if as < fA {
		fx = fA
		fy = fz
		goto cX
	}
	cv = fz
al:
	af = cv
	ag = ct
cY:
	cw = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if cw == cx {
		goto cZ
	}
	if cw == 0 {
		goto c0
	}
	if cx != 0 {
		af = cx
		ag = cw
		goto cY
	}
	n = -2
	goto d
Z:
	E = o
	F = b
	goto n
A:
	v = bf
	bi = b
	am = bg
	bj = bh
	goto T
am:
	bf = eQ
	bg = eR
	bh = 0
	goto A
bB:
	hW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eQ = hW
	eR = 1
	goto am
bC:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if eM != 0 {
		goto c1
	}
	eO = b
c2:
	cj = *(*int32)(unsafe.Add(a, uint32(eO)+20))
	if cj == 0 {
		goto c3
	}
	hU = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	if hU != 1 {
		goto c4
	}
	ck = cj
	eP = 2
c5:
	hV = *(*int32)(unsafe.Add(a, uint32(ck)+40))
	if hV < 0 {
		eQ = ck
		eR = eP
		goto am
	}
	bf = b
	bg = 0
	bh = ad
	goto A
bA:
	hQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if hQ != 1 {
		goto c6
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if 0 <= ch {
		goto Z
	}
	ci = *(*int32)(unsafe.Add(a, uint32(o)+40))
	if 0 <= ci {
		goto Z
	}
	hR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	hS = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if hR != hS {
		goto Z
	}
	if ci < ch {
		goto c7
	}
	if ci <= ch {
		goto c8
	}
	n = -1
	goto d
c6:
	v = b
	bi = T
	am = T
	bj = ad
	goto T
c7:
	n = 1
	goto d
c8:
	v = b
	bi = T
	am = T
	bj = ad
	goto T
c1:
	aE = eM
c9:
	hT = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if hT == 1 {
		ck = aE
		eP = 3
		goto c5
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aE)+28))
	if eN != 0 {
		aE = eN
		goto c9
	}
	eO = aE
	goto c2
c3:
	bf = b
	bg = T
	bh = ad
	goto A
c4:
	bf = b
	bg = T
	bh = ad
	goto A
B:
	h2 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if h2 != 1 {
		E = N
		F = v
		goto n
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if h3 != 1 {
		E = N
		F = v
		goto n
	}
	cq = *(*int32)(unsafe.Add(a, uint32(v)+40))
	if 0 <= cq {
		E = N
		F = v
		goto n
	}
	cr = *(*int32)(unsafe.Add(a, uint32(N)+40))
	if 0 <= cr {
		E = N
		F = v
		goto n
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(v)+32))
	h5 = *(*int32)(unsafe.Add(a, uint32(N)+32))
	if h4 != h5 {
		E = N
		F = v
		goto n
	}
	if cr < cq {
		goto da
	}
	if cr <= cq {
		E = N
		F = v
		goto n
	}
	n = -1
	goto d
u:
	if bj != 0 {
		N = o
		goto B
	}
	ae = o
	ar = 0
	cn = aG
	goto ad
bD:
	if bk == 2 {
		hX = *(*int32)(unsafe.Add(a, uint32(o)+20))
		ae = hX
		ar = 1
		cn = o
		goto ad
	}
	if bk != 18 {
		aG = T
		goto u
	}
	n = 1
	goto d
bE:
	aF = eS
db:
	hY = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if hY == 1 {
		cm = aF
		eV = 3
		goto bG
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aF)+28))
	if eT != 0 {
		aF = eT
		goto db
	}
	eU = aF
	goto bF
bH:
	if ar == am {
		goto dc
	}
	if am < ar {
		goto dd
	}
	eY = -1
de:
	n = eY
	goto d
dc:
	eW = cn
df:
	eX = -1
	bl = *(*int32)(unsafe.Add(a, uint32(eW)+28))
	if bl == 0 {
		ao = eX
		goto l
	}
	if bl == bi {
		goto dg
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if h1 != 1 {
		eW = bl
		goto df
	}
	ao = eX
	goto l
dg:
	n = 1
	goto d
dd:
	eY = 1
	goto de
U:
	if am != 3 {
		N = ae
		goto B
	}
	if ar < 2 {
		N = ae
		goto B
	}
	e0 = ae
dh:
	cp = *(*int32)(unsafe.Add(a, uint32(e0)+20))
	if cp == 0 {
		N = ae
		goto B
	}
	if cp != v {
		e0 = cp
		goto dh
	}
	ao = -1
	goto l
da:
	n = 1
	goto d
cJ:
	n = 1
	goto d
cK:
	n = -1
	goto d
cL:
	bn = e1
	e2 = bm
di:
	if bn == F {
		ao = 1
		goto l
	}
	e3 = e2 + 1
	e4 = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	if e4 != 0 {
		bn = e4
		e2 = e3
		goto di
	}
	O = e3
	e5 = bn
	goto cM
cN:
	bo = e6
	e7 = bm
dj:
	if E == bo {
		goto dk
	}
	e8 = e7 + 1
	e9 = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	if e9 != 0 {
		bo = e9
		e7 = e8
		goto dj
	}
	fa = bo
	an = e8
	goto cO
dk:
	n = -1
	goto d
cP:
	n = -2
	goto d
cQ:
	fj = an
	cs = F
	goto cS
cU:
	fw = O
	cu = E
	goto cW
cZ:
	in = *(*int32)(unsafe.Add(a, uint32(af)+28))
	if ag == in {
		ao = 1
		goto l
	}
	io = *(*int32)(unsafe.Add(a, uint32(af)+24))
	if io == ag {
		goto dl
	}
	ip = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if ip != 1 {
		goto q
	}
	iq = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if iq != 1 {
		goto q
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ag)+40))
	if 0 <= cy {
		goto q
	}
	cz = *(*int32)(unsafe.Add(a, uint32(af)+40))
	if 0 <= cz {
		goto q
	}
	ir = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	is = *(*int32)(unsafe.Add(a, uint32(af)+32))
	if ir != is {
		goto q
	}
	if cz < cy {
		goto dm
	}
	if cz <= cy {
		goto q
	}
	n = -1
	goto d
c0:
	n = -2
	goto d
dl:
	n = -1
	goto d
q:
	fB = ag
dn:
	cA = *(*int32)(unsafe.Add(a, uint32(fB)+24))
	if cA == 0 {
		goto do
	}
	if af != cA {
		fB = cA
		goto dn
	}
	ao = 1
	goto l
dm:
	n = 1
	goto d
do:
	n = -1
	goto d
v:
	e = c
	f = 1
	goto b
bN:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch dS {
	case 0:
		goto dp
	default:
	case 6:
		goto dq
	}
	if cL != 1 {
		e = c
		f = d
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x == cR {
		goto dr
	}
	if x == 0 {
		goto ds
	}
	if cR == 0 {
		goto dt
	}
	cS = x
	cT = cR
du:
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	if f3 != jJ {
		goto dv
	}
	f4 = 1
	if f3 != 0 {
		cS = cS + f4
		cT = cT + f4
		goto du
	}
	aN = 1
C:
	if aN == 0 {
		e = c
		f = d
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if q == 0 {
		goto dw
	}
	if cU == 0 {
		e = c
		f = d
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	if y == cV {
		goto dx
	}
	if y == 0 {
		goto dy
	}
	if cV == 0 {
		goto dz
	}
	cW = y
	cX = cV
dA:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	if f6 != jP {
		goto dB
	}
	f7 = 1
	if f6 != 0 {
		cW = cW + f7
		cX = cX + f7
		goto dA
	}
	aO = 1
D:
	if aO == 0 {
		e = c
		f = d
		goto b
	}
	if i == 0 {
		goto dC
	}
	jS = Fn13242(m, g, b)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	if jS < 0 {
		goto dD
	}
dE:
	if r != 0 {
		goto g
	}
	e = c
	f = d
	goto b
bM:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch dS {
	case 0:
		goto dF
	default:
	case 6:
		goto dG
	}
	if cE != 1 {
		e = c
		f = d
		goto b
	}
	if q == 0 {
		goto dH
	}
	fT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if fT == 0 {
		e = c
		f = d
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(fT)+8))
	if y == cI {
		goto dI
	}
	if y == 0 {
		goto dJ
	}
	if cI == 0 {
		goto dK
	}
	cJ = y
	cK = cI
dL:
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	if fU != jv {
		goto dM
	}
	fV = 1
	if fU != 0 {
		cJ = cJ + fV
		cK = cK + fV
		goto dL
	}
	aK = 1
E:
	if aK == 0 {
		e = c
		f = d
		goto b
	}
	if i == 0 {
		goto dN
	}
	jy = Fn13242(m, g, b)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	if jy < 0 {
		goto dO
	}
dP:
	if r != 0 {
		goto g
	}
	e = c
	f = d
	goto b
bL:
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i1 != 7 {
		e = c
		f = d
		goto b
	}
	if x != 0 {
		goto dQ
	}
dR:
	if i == 0 {
		goto dS
	}
	i5 = Fn13242(m, g, b)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	if i5 < 0 {
		goto dT
	}
dU:
	if r != 0 {
		goto g
	}
	e = c
	f = d
	goto b
bK:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ay == 0 {
		goto dV
	}
	if aH == ay {
		goto dW
	}
	if ay != dR {
		e = c
		f = d
		goto b
	}
	if aH != 4 {
		e = c
		f = d
		goto b
	}
	if i == 0 {
		goto dX
	}
	iY = Fn13242(m, g, b)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	if iY < 0 {
		goto dY
	}
dZ:
	if r != 0 {
		goto g
	}
	e = c
	f = d
	goto b
dV:
	if 18 < uint32(aH) {
		e = c
		f = d
		goto b
	}
	if int32(1)<<(uint(aH)%32)&9118 == 0 {
		goto d0
	}
	if i == 0 {
		goto d1
	}
	iy = Fn13242(m, g, b)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	if iy < 0 {
		goto d2
	}
d3:
	if r != 0 {
		goto g
	}
	e = c
	f = d
	goto b
d4:
	if i == 0 {
		goto d5
	}
	iH = Fn13242(m, g, b)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	if iH < 0 {
		goto d6
	}
d7:
	if r != 0 {
		goto g
	}
	goto v
d8:
	iB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iC = Fn13241(m, g, iB, b)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	if iC < 0 {
		goto d9
	}
ea:
	if r != 0 {
		goto g
	}
	goto v
d0:
	if aH != 18 {
		e = c
		f = d
		goto b
	}
	if bw != 9 {
		goto d4
	}
	if i != 0 {
		goto d8
	}
	fC = c + 1
	if fC != h {
		e = fC
		f = d
		goto b
	}
	it = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iu = Fn13241(m, g, it, b)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	if iu < 0 {
		goto f
	}
	goto e
d1:
	fD = c + 1
	if fD != h {
		e = fD
		f = d
		goto b
	}
	iw = Fn13242(m, g, b)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	if iw < 0 {
		goto f
	}
	goto e
d2:
	Fn13228(m, l0)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	goto d3
d9:
	Fn13228(m, l0)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	goto ea
d5:
	fE = 1
	fF = c + fE
	if fF != h {
		e = fF
		f = fE
		goto b
	}
	iF = Fn13242(m, g, b)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	if iF < 0 {
		goto f
	}
	goto e
d6:
	Fn13228(m, l0)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	goto d7
dW:
	if ay == 18 {
		goto eb
	}
	if i == 0 {
		goto ec
	}
	iT = Fn13242(m, g, b)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	if iT < 0 {
		goto ed
	}
ee:
	if r != 0 {
		goto g
	}
	e = c
	f = d
	goto b
eb:
	if i == 0 {
		goto ef
	}
	iN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iO = Fn13241(m, g, iN, b)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	if iO < 0 {
		goto eg
	}
eh:
	if r != 0 {
		goto g
	}
	goto v
ef:
	fG = c + 1
	if fG != h {
		e = fG
		f = d
		goto b
	}
	iK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iL = Fn13241(m, g, iK, b)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	if iL < 0 {
		goto f
	}
	goto e
eg:
	Fn13228(m, l0)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	goto eh
ec:
	fH = c + 1
	if fH != h {
		e = fH
		f = d
		goto b
	}
	iR = Fn13242(m, g, b)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	if iR < 0 {
		goto f
	}
	goto e
ed:
	Fn13228(m, l0)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	goto ee
dX:
	fI = c + 1
	if fI != h {
		e = fI
		f = d
		goto b
	}
	iW = Fn13242(m, g, b)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	if iW < 0 {
		goto f
	}
	goto e
dY:
	Fn13228(m, l0)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	goto dZ
dQ:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x == cB {
		goto ei
	}
	if x == 0 {
		goto ej
	}
	if cB == 0 {
		goto ek
	}
	cC = x
	cD = cB
el:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	if fJ != i2 {
		goto em
	}
	fK = 1
	if fJ != 0 {
		cC = cC + fK
		cD = cD + fK
		goto el
	}
	aI = 1
F:
	if aI == 0 {
		e = c
		f = d
		goto b
	}
	goto dR
ei:
	aI = 1
	goto F
ej:
	aI = 0
	goto F
ek:
	aI = 0
	goto F
em:
	aI = 0
	goto F
dS:
	fL = c + 1
	if fL != h {
		e = fL
		f = d
		goto b
	}
	i3 = Fn13242(m, g, b)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	if i3 < 0 {
		goto f
	}
	goto e
dT:
	Fn13228(m, l0)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	goto dU
dG:
	if cE != 18 {
		e = c
		f = d
		goto b
	}
	if i == 0 {
		goto en
	}
	jm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jn = Fn13241(m, g, jm, b)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	if jn < 0 {
		goto eo
	}
ep:
	if r != 0 {
		goto g
	}
	goto v
dF:
	if cE != 2 {
		e = c
		f = d
		goto b
	}
	if q == 0 {
		goto eq
	}
	fN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if fN == 0 {
		e = c
		f = d
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(fN)+8))
	if y == cF {
		goto er
	}
	if y == 0 {
		goto es
	}
	if cF == 0 {
		goto et
	}
	cG = y
	cH = cF
eu:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	if fO != jd {
		goto ev
	}
	fP = 1
	if fO != 0 {
		cG = cG + fP
		cH = cH + fP
		goto eu
	}
	aJ = 1
G:
	if aJ == 0 {
		e = c
		f = d
		goto b
	}
	if i == 0 {
		goto ew
	}
	jg = Fn13242(m, g, b)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	if jg < 0 {
		goto ex
	}
ey:
	if r != 0 {
		goto g
	}
	e = c
	f = d
	goto b
eq:
	if i == 0 {
		goto ez
	}
	ja = Fn13242(m, g, b)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	if ja < 0 {
		goto eA
	}
eB:
	if r != 0 {
		goto g
	}
	e = c
	f = d
	goto b
ez:
	fM = c + 1
	if fM != h {
		e = fM
		f = d
		goto b
	}
	i8 = Fn13242(m, g, b)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	if i8 < 0 {
		goto f
	}
	goto e
eA:
	Fn13228(m, l0)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	goto eB
er:
	aJ = 1
	goto G
es:
	aJ = 0
	goto G
et:
	aJ = 0
	goto G
ev:
	aJ = 0
	goto G
ew:
	fQ = c + 1
	if fQ != h {
		e = fQ
		f = d
		goto b
	}
	je = Fn13242(m, g, b)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	if je < 0 {
		goto f
	}
	goto e
ex:
	Fn13228(m, l0)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	goto ey
en:
	fR = c + 1
	if fR != h {
		e = fR
		f = d
		goto b
	}
	jj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jk = Fn13241(m, g, jj, b)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	if jk < 0 {
		goto f
	}
	goto e
eo:
	Fn13228(m, l0)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	goto ep
dH:
	if i == 0 {
		goto eC
	}
	js = Fn13242(m, g, b)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	if js < 0 {
		goto eD
	}
eE:
	if r != 0 {
		goto g
	}
	e = c
	f = d
	goto b
eC:
	fS = c + 1
	if fS != h {
		e = fS
		f = d
		goto b
	}
	jq = Fn13242(m, g, b)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	if jq < 0 {
		goto f
	}
	goto e
eD:
	Fn13228(m, l0)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	goto eE
dI:
	aK = 1
	goto E
dJ:
	aK = 0
	goto E
dK:
	aK = 0
	goto E
dM:
	aK = 0
	goto E
dN:
	fW = c + 1
	if fW != h {
		e = fW
		f = d
		goto b
	}
	jw = Fn13242(m, g, b)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	if jw < 0 {
		goto f
	}
	goto e
dO:
	Fn13228(m, l0)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	goto dP
eF:
	j4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	j5 = Fn13241(m, g, j4, b)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	if j5 < 0 {
		goto eG
	}
eH:
	if r != 0 {
		goto g
	}
	goto v
eI:
	if bp == 0 {
		e = c
		f = d
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	if y == cY {
		goto eJ
	}
	if y == 0 {
		goto eK
	}
	if cY == 0 {
		goto eL
	}
	cZ = y
	c0 = cY
eM:
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if f9 != jY {
		goto eN
	}
	ga = 1
	if f9 != 0 {
		cZ = cZ + ga
		c0 = c0 + ga
		goto eM
	}
	aP = 1
H:
	if aP == 0 {
		e = c
		f = d
		goto b
	}
	if i == 0 {
		goto eO
	}
	j1 = Fn13242(m, g, b)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	if j1 < 0 {
		goto eP
	}
eQ:
	if r == 0 {
		e = c
		f = d
		goto b
	}
	goto g
eR:
	jV = Fn13242(m, g, b)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	if jV < 0 {
		goto eS
	}
eT:
	if r != 0 {
		goto g
	}
	e = c
	f = d
	goto b
dq:
	if cL != 18 {
		e = c
		f = d
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bq == 0 {
		e = c
		f = d
		goto b
	}
	if x == 0 {
		e = c
		f = d
		goto b
	}
	if bq == x {
		goto eU
	}
	if bq == 0 {
		goto eV
	}
	if x == 0 {
		goto eW
	}
	cP = bq
	cQ = x
eX:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	if f0 != jF {
		goto eY
	}
	f1 = 1
	if f0 != 0 {
		cP = cP + f1
		cQ = cQ + f1
		goto eX
	}
	aM = 1
I:
	if aM == 0 {
		e = c
		f = d
		goto b
	}
	if i != 0 {
		goto eF
	}
	f2 = c + 1
	if f2 != h {
		e = f2
		f = d
		goto b
	}
	jG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jH = Fn13241(m, g, jG, b)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	if 0 <= jH {
		goto e
	}
	goto f
dp:
	if cL != 2 {
		e = c
		f = d
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x == cM {
		goto eZ
	}
	if x == 0 {
		goto e0
	}
	if cM == 0 {
		goto e1
	}
	cN = x
	cO = cM
e2:
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	if fX != jB {
		goto e3
	}
	fY = 1
	if fX != 0 {
		cN = cN + fY
		cO = cO + fY
		goto e2
	}
	aL = 1
J:
	if aL == 0 {
		e = c
		f = d
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if q != 0 {
		goto eI
	}
	if bp != 0 {
		goto e4
	}
e5:
	if i != 0 {
		goto eR
	}
	fZ = c + 1
	if fZ != h {
		e = fZ
		f = d
		goto b
	}
	jD = Fn13242(m, g, b)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	if jD < 0 {
		goto f
	}
	goto e
eZ:
	aL = 1
	goto J
e0:
	aL = 0
	goto J
e1:
	aL = 0
	goto J
e3:
	aL = 0
	goto J
e4:
	jC = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	if jC != 0 {
		e = c
		f = d
		goto b
	}
	goto e5
eU:
	aM = 1
	goto I
eV:
	aM = 0
	goto I
eW:
	aM = 0
	goto I
eY:
	aM = 0
	goto I
dr:
	aN = 1
	goto C
ds:
	aN = 0
	goto C
dt:
	aN = 0
	goto C
dv:
	aN = 0
	goto C
dw:
	if cU != 0 {
		e = c
		f = d
		goto b
	}
	if i == 0 {
		goto e6
	}
	jM = Fn13242(m, g, b)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	if jM < 0 {
		goto e7
	}
e8:
	if r != 0 {
		goto g
	}
	e = c
	f = d
	goto b
e6:
	f5 = c + 1
	if f5 != h {
		e = f5
		f = d
		goto b
	}
	jK = Fn13242(m, g, b)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	if jK < 0 {
		goto f
	}
	goto e
e7:
	Fn13228(m, l0)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	goto e8
dx:
	aO = 1
	goto D
dy:
	aO = 0
	goto D
dz:
	aO = 0
	goto D
dB:
	aO = 0
	goto D
dC:
	f8 = c + 1
	if f8 != h {
		e = f8
		f = d
		goto b
	}
	jQ = Fn13242(m, g, b)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	if jQ < 0 {
		goto f
	}
	goto e
dD:
	Fn13228(m, l0)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	goto dE
eS:
	Fn13228(m, l0)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	goto eT
eJ:
	aP = 1
	goto H
eK:
	aP = 0
	goto H
eL:
	aP = 0
	goto H
eN:
	aP = 0
	goto H
eO:
	gb = c + 1
	if gb != h {
		e = gb
		f = d
		goto b
	}
	jZ = Fn13242(m, g, b)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	if jZ < 0 {
		goto f
	}
	goto e
eP:
	Fn13228(m, l0)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	goto eQ
eG:
	Fn13228(m, l0)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	goto eH
ag:
	kd = *(*int32)(unsafe.Add(a, uint32(g)))
	if kd <= 0 {
		aQ = g
		aR = J
		aS = s
		goto x
	}
	if s == 0 {
		goto e9
	}
	ge = m.T0[t].(func(*base.Module, int32, int32) int32)(m, s, g)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	if ge != 0 {
		br = g
		bs = ge
		goto an
	}
	Fn13228(m, l0)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	br = g
	bs = 0
an:
	if l4 != 0 {
		k = br
		G = J
		H = bs
		goto i
	}
	aQ = br
	aR = J
	aS = bs
	goto x
b1:
	Fn13339(m, l0, B, g, h, h, d)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	goto b2
e9:
	br = 0
	bs = g
	goto an
bY:
	k = 0
	G = c1
	H = g
	goto i
bT:
	c2 = g
	c3 = 0
	goto bW
bU:
	Fn13228(m, l0)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	gi = 0
	goto bV
bX:
	aQ = c3
	aR = J + 1
	aS = c2
	goto x
bO:
	kp = *(*int32)(unsafe.Add(a, uint32(k)))
	if kp == 0 {
		at = k
		goto V
	}
	goto bP
bQ:
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bt))) = 0
	at = bt
	goto V
bR:
	gn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < gn {
		goto fa
	}
	gv = gm
fb:
	kE = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[kE].(func(*base.Module, int32))(m, gv)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	goto bS
fa:
	gp = 0
	c4 = gp
	gq = gp
	aT = gn
fc:
	kt = *(*int32)(unsafe.Add(a, uint32(k)+8))
	au = *(*int32)(unsafe.Add(a, uint32(kt+c4)))
	if au == 0 {
		av = aT
		goto K
	}
	ku = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if ku != 18 {
		av = aT
		goto K
	}
	gr = *(*int32)(unsafe.Add(a, uint32(au)))
	if gr == 0 {
		av = aT
		goto K
	}
	kv = *(*int32)(unsafe.Add(a, uint32(gr)+4))
	if kv == 18 {
		av = aT
		goto K
	}
	gs = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if gs != 0 {
		goto fd
	}
fe:
	gt = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if gt != 0 {
		goto ff
	}
fg:
	kA = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[kA].(func(*base.Module, int32))(m, au)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	kC = *(*int32)(unsafe.Add(a, uint32(k)))
	av = kC
K:
	gu = gq + 1
	if gu < av {
		c4 = c4 + 4
		gq = gu
		aT = av
		goto fc
	}
	kD = *(*int32)(unsafe.Add(a, uint32(k)+8))
	gv = kD
	goto fb
fd:
	kw = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[kw].(func(*base.Module, int32))(m, gs)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	goto fe
ff:
	ky = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[ky].(func(*base.Module, int32))(m, gt)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	goto fg
W:
	gy = Fn13245(m, at)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	if gy != 0 {
		bv = gy
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bu == 0 {
		goto fh
	}
	gz = 0
	kL = *(*int32)(unsafe.Add(a, uint32(bu)+132))
	kM = *(*int32)(unsafe.Add(a, uint32(bu)+128))
	Fn12269(m, kL, gz, kM, 12, bu+136)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	bv = gz
	goto X
fh:
	bv = 0
	goto X
}
func Fn13331(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aH, h, aI, j, B, T, aJ, U, aK, k, V, aL, aM, W, aN, aO int32
	var C, aP, s, D, aQ, aR, aS, aT, X, aU, aV, aW, aX, aY, aZ, Y int32
	var a0, t, q, Z, u, v, aa, ab, a1, E, a2, ac, F, c, a3, ad int32
	var ae, d, af, a4, a5, l, n, a6, a7, a8, a9, ba, bb, bc, ag, bd int32
	var be, bf, ah, bg, bh, bi, bj, bk, bl, bm, G, bn, bo, ai, bp, bq int32
	var br, bs, bt, bu, aj, bv, bw, bx, by, ak, bz, bA, bB, bC, al, bD int32
	var bE, bF, bG, bH, bI, am, bJ, bK, bL, bM, bN, o, bO, e, H, an int32
	var I, bP, ao, bQ, ap, w, bR, bS, bT, x, aq, J, K, ar, bU, as int32
	var y, L, at, bV, bW, bX, bY, N, bZ, z, b0, b1, b2, b3, b4, b5 int32
	var b6, g, b7, b8, b9, r, ca, au, av, cb, cc, O, aw, ax, ay, cd int32
	var az, aA, aB, aC, A, P, ce, cf, cg, ch, ci, i, cj, ck, p, Q int32
	var cl, R, aD, cm, cn, S, aE, co, cp, cq, cr, aF, cs, ct, cu, cv int32
	var cw, b, aG, cx, f int32
	aH = m.G0
	h = aH - 48
	m.G0 = h
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aI != 0 {
		f = 0
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(a, uint32(j)+204))
	if B != 0 {
		goto q
	}
r:
	U = *(*int32)(unsafe.Add(a, uint32(j)+212))
	if 5000 <= U {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j)+212)) = U + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch V {
	case 0:
		b = V
		goto b
	default:
	case 7:
		goto t
	case 8:
		goto u
	case 9:
		goto v
	case 10:
		goto w
	case 11:
		goto x
	case 16:
		goto y
	case 17:
		goto z
	}
	cj = Fn13317(m, l0, l1)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	b = cj
b:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(aG)+212))
	*(*int32)(unsafe.Add(a, uint32(aG)+212)) = cx - 1
	f = b
c:
	m.G0 = h + 48
	return f
q:
	T = *(*int32)(unsafe.Add(a, uint32(j)+208))
	if !(uint32(B-1) < uint32(T)) {
		*(*int32)(unsafe.Add(a, uint32(j)+208)) = T + 1
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(j)+208)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 8936175
	Fn13230(m, l0, 25, 9315432, h+32)
	a = m.M
	aJ = m.ExcPending
	if aJ == 0 {
		f = 0
		goto c
	}
a:
	return 0
s:
	*(*int32)(unsafe.Add(a, uint32(h))) = 8936200
	Fn13230(m, l0, 26, 9315432, h)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	f = 0
	goto c
l:
	f = 0
	goto c
m:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aE != -1 {
		goto A
	}
	aF = S
B:
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	cu = Fn13281(m, l0, ct)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	Fn13234(m, l0, cu)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	b = aF
	goto b
n:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == 0 {
		b = p
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cl != 1 {
		b = p
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if R == 0 {
		b = p
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(R)))
	if aD < 2 {
		b = p
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(R)+8))
	Fn13225(m, cm, aD)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	b = p
	goto b
y:
	bN = m.G0
	o = bN - 16
	m.G0 = o
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bO != 0 {
		i = 0
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e == -1 {
		r = 0
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if an == -1 {
		g = e
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(I+e*40)))
	if bP != 17 {
		g = e
		goto d
	}
	ao = I + an*40
	bQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bQ != 17 {
		g = e
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if ap == -1 {
		g = e
		goto d
	}
	w = I + ap*40
	bR = *(*int32)(unsafe.Add(a, uint32(w)))
	if bR != 13 {
		g = e
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(w)+28))
	if bS != 0 {
		g = e
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if bT != 0 {
		g = e
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if x == 0 {
		g = e
		goto d
	}
	aq = 8446286
	if x == aq {
		goto C
	}
	if x == 0 {
		goto D
	}
	J = x
	K = aq
E:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if ar != bU {
		goto F
	}
	as = 1
	if ar != 0 {
		J = J + as
		K = K + as
		goto E
	}
	y = 1
i:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if y != 0 {
		goto G
	}
	if L == -1 {
		r = 0
		goto o
	}
	g = L
d:
	b7 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	b8 = Fn13317(m, l0, b7+g*40)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	r = b8
o:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ca != 0 {
		goto H
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if au == -1 {
		i = r
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if av == 0 {
		i = r
		goto e
	}
	cb = *(*int32)(unsafe.Add(a, uint32(av)))
	if cb != 1 {
		goto I
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aw = 1
	ax = O - aw
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if O != aw {
		goto J
	}
	az = 0
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = az
	aA = ay + ax<<2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC
	A = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if A == aC {
		goto p
	}
	P = 1
	Fn13334(m, l0, A, au, P, P, P)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(A)))
	if cf <= 0 {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ch
p:
	Fn13234(m, l0, aB)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	i = r
e:
	m.G0 = o + 16
	b = i
	goto b
z:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if am == -1 {
		goto L
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bK = Fn13331(m, l0, bJ+am*40, l2)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bM == 0 {
		p = bK
		goto n
	}
	f = 0
	goto c
x:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bG = Fn13266(m, l0, bF)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	Fn13234(m, l0, bG)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	b = 0
	goto b
w:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ak == -1 {
		goto M
	}
	bz = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bA = Fn13317(m, l0, bz+ak*40)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bC != 0 {
		goto N
	}
	al = 0
	bD = Fn13330(m, l0, l1, l2, al, al)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	b = bD + bA
	goto b
v:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aj == -1 {
		goto O
	}
	bv = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bw = Fn13317(m, l0, bv+aj*40)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if by == 0 {
		S = bw
		goto m
	}
	goto l
u:
	Fn13280(m, l0)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	b = 0
	goto b
t:
	aL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = Fn13331(m, l0, aL+aM*40, l2)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aO != 0 {
		goto P
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if aP != 1 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if s == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if D <= 0 {
		goto h
	}
	if D != 1 {
		goto Q
	}
	X = s
R:
	aU = *(*int32)(unsafe.Add(a, uint32(X)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aV
h:
	aW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aY = Fn13331(m, l0, aW+aX*40, l2)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Y = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a0 != 0 {
		f = Y
		goto c
	}
	t = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if q <= t {
		l = t
		n = t
		goto f
	}
	Z = 1
	u = q - Z
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == Z {
		goto S
	}
	E = 2
	a2 = *(*int32)(unsafe.Add(a, uint32(v+q<<(uint(E)%32)-8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a2
	ac = q - E
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ac
	F = v + u<<(uint(E)%32)
	c = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	if u != 1 {
		goto T
	}
	ad = 0
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ad
	ae = v + ac<<2
	d = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = 0
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	if d == af {
		goto V
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a4 != 1 {
		l = d
		n = c
		goto f
	}
	if c == 0 {
		l = d
		n = c
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a5 == 1 {
		goto W
	}
	l = d
	n = c
f:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, a6, l)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, a8, n)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 8814681
	Fn13230(m, l0, 11, 9315432, h+16)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	f = Y
	goto c
P:
	f = 0
	goto c
Q:
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	Fn13225(m, aQ, D)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	X = aT
	goto R
W:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+204))
	if bc == 0 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ag != 0 {
		goto X
	}
Y:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ah == 0 {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ah)))
	bh = Fn13301(m, l0, bg)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if 0 <= bh {
		goto j
	}
Z:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, bj, d)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, bl, c)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	b = W
	goto b
S:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aa
	ab = v + u<<2
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa
	l = t
	n = a1
	goto f
T:
	a3 = *(*int32)(unsafe.Add(a, uint32(F-8)))
	ad = a3
	goto U
V:
	l = 0
	n = c
	goto f
j:
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if G == 0 {
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, uint32(G)))
	if bn == 0 {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = Fn13243(m, bo, G)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ai
	if ai != 0 {
		goto k
	}
	Fn13228(m, l0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
k:
	Fn13234(m, l0, d)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, bs, c)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	b = W + aY
	goto b
X:
	bd = *(*int32)(unsafe.Add(a, uint32(ag)))
	be = Fn13301(m, l0, bd)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be < 0 {
		goto Z
	}
	goto Y
O:
	S = 0
	goto m
M:
	b = 0
	goto b
N:
	f = 0
	goto c
L:
	p = 0
	goto n
C:
	y = 1
	goto i
D:
	y = 0
	goto i
F:
	y = 0
	goto i
G:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = at
	bV = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bW = Fn13332(m, l0, bV+L*40, o+12)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bY != 0 {
		i = at
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if N == 0 {
		goto g
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if bZ != 1 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if z == 0 {
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if b0 == 0 {
		goto g
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if b1 < 2 {
		goto g
	}
	Fn13333(m, z)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = b6
g:
	i = bW
	goto e
H:
	i = 0
	goto e
I:
	*(*int32)(unsafe.Add(a, uint32(o))) = 8814681
	Fn13230(m, l0, 11, 9315432, o)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	i = 0
	goto e
J:
	cd = *(*int32)(unsafe.Add(a, uint32(ay+O<<2-8)))
	az = cd
	goto K
A:
	co = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cp = Fn13317(m, l0, co+aE*40)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cr != 0 {
		goto l
	}
	aF = cp + S
	goto B
}
func Fn13332(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ac, f, ad, g, r, A, ae, B, af, h, C, ag, ah, D, ai, aj int32
	var s, ak, n, t, al, am, an, E, ao, F, G, ap, aq, ar, as, at int32
	var au, H, av, o, l, I, p, q, J, K, aw, u, ax, L, v, c int32
	var N, ay, O, P, d, Q, az, aA, i, j, aB, aC, aD, aE, aF, aG int32
	var aH, R, aI, aJ, aK, S, aL, aM, aN, aO, aP, aQ, aR, w, aS, aT int32
	var T, aU, aV, aW, aX, aY, aZ, U, a0, a1, a2, a3, V, a4, a5, a6 int32
	var a7, W, a8, a9, ba, bb, bc, bd, X, be, bf, bg, bh, bi, bj, k int32
	var x, bk, y, Y, bl, bm, z, Z, bn, bo, bp, bq, aa, br, bs, bt int32
	var bu, bv, b, ab, bw, e int32
	ac = m.G0
	f = ac - 48
	m.G0 = f
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ad != 0 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(g)+204))
	if r != 0 {
		goto l
	}
m:
	B = *(*int32)(unsafe.Add(a, uint32(g)+212))
	if 5000 <= B {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g)+212)) = B + 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch C {
	case 0:
		b = C
		goto b
	default:
	case 7:
		goto o
	case 8:
		goto p
	case 9:
		goto q
	case 10:
		goto r
	case 11:
		goto s
	case 17:
		goto t
	}
	bi = Fn13317(m, l0, l1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	b = bi
b:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(ab)+212))
	*(*int32)(unsafe.Add(a, uint32(ab)+212)) = bw - 1
	e = b
c:
	m.G0 = f + 48
	return e
k:
	e = 0
	goto c
l:
	A = *(*int32)(unsafe.Add(a, uint32(g)+208))
	if !(uint32(r-1) < uint32(A)) {
		*(*int32)(unsafe.Add(a, uint32(g)+208)) = A + 1
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g)+208)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 8936175
	Fn13230(m, l0, 25, 9315432, f+32)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		e = 0
		goto c
	}
a:
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(f))) = 8936200
	Fn13230(m, l0, 26, 9315432, f)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	e = 0
	goto c
h:
	e = 0
	goto c
i:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Z != -1 {
		goto u
	}
	aa = z
v:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+4))
	bt = Fn13281(m, l0, bs)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Fn13234(m, l0, bt)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	b = aa
	goto b
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x == 0 {
		b = k
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(x)))
	if bk != 1 {
		b = k
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if y == 0 {
		b = k
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	if Y < 2 {
		b = k
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(y)+8))
	Fn13225(m, bl, Y)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	b = k
	goto b
t:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if X == -1 {
		goto w
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bf = Fn13332(m, l0, be+X*40, l2)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bh == 0 {
		k = bf
		goto j
	}
	e = 0
	goto c
s:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bb = Fn13266(m, l0, ba)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn13234(m, l0, bb)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	b = 0
	goto b
r:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if V == -1 {
		goto x
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a5 = Fn13317(m, l0, a4+V*40)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a7 != 0 {
		goto y
	}
	W = 0
	a8 = Fn13330(m, l0, l1, W, l2, W)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	b = a8 + a5
	goto b
q:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if U == -1 {
		goto z
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a1 = Fn13317(m, l0, a0+U*40)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a3 == 0 {
		z = a1
		goto i
	}
	goto h
p:
	Fn13280(m, l0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	b = 0
	goto b
o:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = Fn13332(m, l0, ag+ah*40, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aj != 0 {
		goto A
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if ak != 1 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if n == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	if t <= 0 {
		goto e
	}
	if t != 1 {
		goto B
	}
	F = n
	G = 1
C:
	ap = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+G<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aq
e:
	ar = *(*int32)(unsafe.Add(a, uint32(h)+8))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = Fn13332(m, l0, ar+as*40, l2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	H = 0
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if av != 0 {
		e = H
		goto c
	}
	o = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l <= o {
		i = o
		j = o
		goto d
	}
	I = 1
	p = l - I
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == I {
		goto D
	}
	u = 2
	ax = *(*int32)(unsafe.Add(a, uint32(q+l<<(uint(u)%32)-8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ax
	L = l - u
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = L
	v = q + p<<(uint(u)%32)
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	N = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = N
	if p != 1 {
		goto E
	}
	O = N
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = O
	P = q + L<<2
	d = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if d == Q {
		goto G
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if az != 1 {
		i = d
		j = c
		goto d
	}
	if c == 0 {
		i = d
		j = c
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA == 1 {
		goto H
	}
	i = d
	j = c
d:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, aB, i)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, aD, j)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8814681
	Fn13230(m, l0, 11, 9315432, f+16)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	e = H
	goto c
A:
	e = 0
	goto c
B:
	al = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Fn13225(m, al, t)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(E)))
	F = E
	G = ao
	goto C
H:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+204))
	if aH == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if R != 0 {
		goto I
	}
J:
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if S == 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(S)))
	aM = Fn13301(m, l0, aL)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if 0 <= aM {
		goto f
	}
K:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, aO, d)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, aQ, c)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	b = D
	goto b
D:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = J
	K = q + p<<2
	aw = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	i = o
	j = aw
	goto d
E:
	ay = *(*int32)(unsafe.Add(a, uint32(v-8)))
	O = ay
	goto F
G:
	i = 0
	j = c
	goto d
f:
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if aS == 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = Fn13243(m, aT, w)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = T
	if T != 0 {
		goto g
	}
	Fn13228(m, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
g:
	Fn13234(m, l0, d)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, aX, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	b = at + D
	goto b
I:
	aI = *(*int32)(unsafe.Add(a, uint32(R)))
	aJ = Fn13301(m, l0, aI)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ < 0 {
		goto K
	}
	goto J
z:
	z = 0
	goto i
x:
	b = 0
	goto b
y:
	e = 0
	goto c
w:
	k = 0
	goto j
u:
	bn = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bo = Fn13317(m, l0, bn+Z*40)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bq != 0 {
		goto h
	}
	aa = bo + z
	goto v
}
func Fn13334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, aI, B, j, H, v, R, aJ, k, aK, S, aL, T, aM, aN, U int32
	var aO, aP, aQ, aR, aS, l, V, c, aT, aU, aV, aW, aX, aY, n, w int32
	var f, o, I, aZ, e, a0, W, a1, C, x, J, h, X, a2, K, y int32
	var p, a3, a4, a5, Y, a6, Z, a7, aa, a8, a9, z, ab, ba, bb, bc int32
	var bd, be, ac, bf, bg, bh, D, ad, ae, af, bi, ag, ah, ai, bj, bk int32
	var L, bl, E, aj, ak, al, bm, am, an, ao, ap, d, bn, bo, q, bp int32
	var bq, br, bs, aq, bt, ar, bu, r, F, as, bv, bw, b, bx, by, at int32
	var bz, bA, au, bB, av, bC, bD, aw, bE, bF, bG, bH, N, ax, O, bI int32
	var ay, s, i, az, P, A, aA, bJ, t, bK, aB, bL, aC, bM, bN, aD int32
	var bO, bP, bQ, bR, bS, u, aE, aF, bT, aG, Q, bU, aH, bV, G, bW int32
	var bX, bY int32
	var bZ, b0 float64
	_, _, _ = bc, bf, bj
	g = 0
	aI = m.G0
	B = aI - 16
	m.G0 = B
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == g {
		goto e
	}
	if j < l3 {
		goto o
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = j
	aU = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j <= 0 {
		s = g
		i = g
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	n = 1
	w = g
	f = g
	o = g
p:
	I = o + 1
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = I
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(aZ+w)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a0 == 18 {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if W == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W
l:
	a1 = m.G0
	C = a1 - 16
	m.G0 = C
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = *(*int32)(unsafe.Add(a, uint32(x)+204))
	h = aY + l2*40
q:
	if J != 0 {
		goto r
	}
s:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if K != 17 {
		goto t
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aa == -1 {
		goto u
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	h = a9 + aa*40
	goto q
e:
	m.G0 = B + 16
	return
o:
	if j <= 0 {
		goto e
	}
	if l5 != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto e
v:
	H = 0
	v = j
	R = g
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(aJ+H)))
	if k == 0 {
		l = v
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aK != 18 {
		l = v
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if S == 0 {
		l = v
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if aL == 18 {
		l = v
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if T != 0 {
		goto y
	}
z:
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if U != 0 {
		goto A
	}
B:
	aQ = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[aQ].(func(*base.Module, int32))(m, k)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = aS
g:
	V = R + 1
	if V < l {
		H = H + 4
		v = l
		R = V
		goto x
	}
	goto w
y:
	aM = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[aM].(func(*base.Module, int32))(m, T)
	a = m.M
	aN = m.ExcPending
	if aN == 0 {
		goto z
	}
b:
	return
A:
	aO = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[aO].(func(*base.Module, int32))(m, U)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	goto B
f:
	if l5 == 0 {
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	if az <= s {
		goto m
	}
	P = s << 2
	A = az
	aA = s
C:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(bJ+P)))
	if t == 0 {
		u = A
		goto h
	}
	bK = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if bK != 18 {
		u = A
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if aB == 0 {
		u = A
		goto h
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if bL == 18 {
		u = A
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if aC != 0 {
		goto D
	}
E:
	aD = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aD != 0 {
		goto F
	}
G:
	bQ = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[bQ].(func(*base.Module, int32))(m, t)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = bS
h:
	aE = aA + 1
	if aE < u {
		P = P + 4
		A = u
		aA = aE
		goto C
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aF < 11 {
		goto c
	}
	if int32(uint32(aF)>>1) <= i {
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = 10
	if i <= aG {
		goto H
	}
	Q = i
I:
	bU = *(*int32)(unsafe.Add(a, _consts[53]))
	aH = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, bT, Q<<2)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	if aH == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aH
c:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aT
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aW
	goto e
K:
	s = o + 1
	i = ay
	goto f
a:
	m.G0 = C + 16
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bx != 0 {
		s = o
		i = f
		goto f
	}
	if b < 0 {
		goto L
	}
	if b == 0 {
		goto i
	}
	if n < l3 {
		goto i
	}
	if l4 < n {
		goto i
	}
	if o != f {
		goto M
	}
N:
	N = f + 1
O:
	if l4 == n {
		ay = N
		goto P
	}
	ax = n + 1
	O = N
Q:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I < bI {
		n = ax
		w = w + 4
		f = O
		o = I
		goto p
	}
	ay = O
P:
	goto K
n:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if bn == 2 {
		goto R
	}
	q = 0
	if l0 == q {
		r = q
		goto d
	}
	if d == 0 {
		r = q
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	switch bp - 1 {
	case 0, 8:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto V
	default:
		r = q
	}
d:
	F = r
j:
	as = F
W:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, bv, d)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	b = as
	goto a
X:
	bj = Fn13317(m, l0, h)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	L = -1
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bl != 0 {
		b = L
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if E <= 0 {
		b = L
		goto a
	}
	aj = 1
	ak = E - aj
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != aj {
		goto Y
	}
	am = 0
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = am
	an = al + ak<<2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(an))) = ap
	if ao == ap {
		b = L
		goto a
	}
	d = ao
	goto n
aa:
	z = -1
	ab = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ab == z {
		goto ab
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	bc = Fn13317(m, l0, bb+ab*40)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if be != 0 {
		b = z
		goto a
	}
	ac = 0
	bf = Fn13330(m, l0, h, ac, ac, 1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bh != 0 {
		b = z
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if D <= 0 {
		b = z
		goto a
	}
	ad = 1
	ae = D - ad
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != ad {
		goto ac
	}
	ag = 0
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ag
	ah = af + ae<<2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	if ai != 0 {
		d = ai
		goto n
	}
	b = z
	goto a
r:
	X = *(*int32)(unsafe.Add(a, uint32(x)+208))
	if !(uint32(J-1) < uint32(X)) {
		*(*int32)(unsafe.Add(a, uint32(x)+208)) = X + 1
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x)+208)) = J
	*(*int32)(unsafe.Add(a, uint32(C))) = 8936175
	Fn13230(m, l0, 25, 9315432, C)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	b = 0
	goto a
t:
	switch K {
	case 0:
		b = K
		goto a
	default:
		goto X
	case 10:
		goto aa
	case 11:
	}
	y = 0
	p = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if p == y {
		b = y
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	switch a3 - 1 {
	case 0, 8:
		goto ae
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
	default:
		b = y
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if Z == 0 {
		b = y
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	b = base.B2i32(a7 != 0)
	goto a
ae:
	Y = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if Y == 0 {
		b = y
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	b = base.B2i32(a6 != 0)
	goto a
ag:
	bZ = *(*float64)(unsafe.Add(a, uint32(p)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(x)+72))
	b = base.F64_eq(bZ, base.F64_convert_i32_s(a5))
	goto a
af:
	a4 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b = a4
	goto a
u:
	b = 0
	goto a
ab:
	b = 0
	goto a
ac:
	bi = *(*int32)(unsafe.Add(a, uint32(af+D<<2-8)))
	ag = bi
	goto ad
Y:
	bm = *(*int32)(unsafe.Add(a, uint32(al+E<<2-8)))
	am = bm
	goto Z
R:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	as = bo
	goto W
V:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ar == 0 {
		r = q
		goto d
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	r = base.B2i32(bu != 0)
	goto d
S:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aq == 0 {
		r = q
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aq)))
	F = base.B2i32(bt != 0)
	goto j
U:
	b0 = *(*float64)(unsafe.Add(a, uint32(d)+16))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+72))
	F = base.F64_eq(b0, base.F64_convert_i32_s(bs))
	goto j
T:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = bq
	goto j
L:
	*(*int32)(unsafe.Add(a, uint32(B))) = 8667436
	Fn13230(m, l0, 7, 9315432, B)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	s = o
	i = f
	goto f
i:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(bz+w))) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bA != 18 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if au == 0 {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if bB == 18 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if av != 0 {
		goto ah
	}
ai:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aw != 0 {
		goto aj
	}
ak:
	bG = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[bG].(func(*base.Module, int32))(m, e)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
k:
	if b == 0 {
		ax = n
		O = f
		goto Q
	}
	N = f
	goto O
M:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(at+f<<2))) = e
	*(*int32)(unsafe.Add(a, uint32(at+w))) = 0
	goto N
ah:
	bC = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[bC].(func(*base.Module, int32))(m, av)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	goto ai
aj:
	bE = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[bE].(func(*base.Module, int32))(m, aw)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	goto ak
D:
	bM = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[bM].(func(*base.Module, int32))(m, aC)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	goto E
F:
	bO = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[bO].(func(*base.Module, int32))(m, aD)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	goto G
H:
	Q = aG
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if G == 0 {
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(G)+132))
	bX = *(*int32)(unsafe.Add(a, uint32(G)+128))
	Fn12269(m, bW, 0, bX, 12, G+136)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn13339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, b, c, k, l, d, n, o, e, f, p, g, q, r, h, s int32
	var t, i, u int32
	j = m.G0
	b = j - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c != -1 {
		goto c
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == -1 {
		goto a
	}
	Fn13334(m, l0, l2, i, l3, l4, l5)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
a:
	m.G0 = b + 32
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	d = l + c*40
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if n != 15 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(e)+212))
	if 5000 <= f {
		goto f
	}
	g = 1
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = f + g
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn13339(m, l0, d, l2, g, q, l5)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(h)+212))
	*(*int32)(unsafe.Add(a, uint32(h)+212)) = s - 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t != 0 {
		goto a
	}
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8885386
	Fn13230(m, l0, 10, 9315432, b+16)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto a
	}
b:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8936200
	Fn13230(m, l0, 26, 9315432, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
	goto a
}
