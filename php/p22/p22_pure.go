//go:build !arm64 && !amd64

package p22

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p21"
	"unsafe"
)

func Fn8019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, o0, g, e, gH, o1, gI, gJ, bG, o2, gK, o3, dc, dd, o4, gL int32
	var o5, o6, de, bH, gM, df, dg, o7, o8, o9, gN, dh, gO, di, gP, gQ int32
	var X, dj, pa, gR, gS, dk, gT, gU, gV, gW, gX, gY, aq, pb, pc, dl int32
	var dm, gZ, g0, g1, g2, dn, g3, g4, g5, do, g6, dp, pd, g7, bI, bJ int32
	var pe, dq, aN, g8, g9, ha, bK, aO, dr, bL, pf, pg, o, ph, hb, pi int32
	var pj, hc, hd, he, ds, dt, hf, du, dv, pk, hg, hh, hi, dw, hj, hk int32
	var hl, hm, dx, hn, pl, pm, ho, hp, dy, dz, hq, hr, dA, pn, aP, po int32
	var pp, ar, pq, pr, dB, ps, pt, pu, dC, dD, hs, ht, hu, hv, dE, hw int32
	var hx, hy, dF, hz, dG, pv, hA, bM, bN, pw, dH, aQ, hB, hC, hD, bO int32
	var aR, dI, bP, px, py, K, hE, hF, pz, bQ, hG, dJ, pA, hH, hI, pB int32
	var pC, pD, dK, dL, bR, dM, pE, hJ, hK, hL, dN, hM, hN, hO, hP, dO int32
	var hQ, hR, pF, pG, pH, aS, L, hS, hT, pI, pJ, pK, dP, bS, dQ, bT int32
	var bU, pL, pM, as, hU, pN, pO, pP, hV, pQ, hW, pR, hX, hY, bV, pS int32
	var pT, hZ, dR, bW, pU, bX, Y, pV, pW, h0, pX, pY, aT, pZ, h1, h2 int32
	var p0, p1, h3, h4, dS, h5, h6, h7, h8, h9, ia, ib, bY, p2, ic, dT int32
	var p3, id, p4, Z, ie, d, p5, ig, p6, ih, dU, dV, ii, p7, ij, ik int32
	var il, im, p8, p9, in, qa, qb, qc, qd, qe, io, qf, ip, dW, N, aU int32
	var dX, dY, F, dZ, iq, qg, O, qh, ir, d0, is, bZ, qi, qj, b0, it int32
	var iu, at, au, qk, ql, iv, qm, qn, iw, qo, qp, ix, qq, qr, iy, iz int32
	var qs, iA, qt, qu, i, qv, qw, iB, qx, qy, b1, iC, qz, iD, qA, qB int32
	var d1, d2, qC, iE, d3, iF, b2, b3, qD, iG, qE, qF, iH, d4, iI, d5 int32
	var d6, d7, qG, qH, iJ, qI, iK, d8, d9, iL, qJ, iM, iN, iO, iP, ea int32
	var qK, qL, iQ, qM, qN, qO, qP, qQ, qR, iR, qS, b4, eb, qT, qU, iS int32
	var qV, iT, iU, qW, qX, ec, ed, qY, iV, ee, iW, b5, b6, qZ, iX, q0 int32
	var q1, iY, ef, iZ, eg, b7, b8, q2, eh, q3, q4, i0, q5, q6, i1, ei int32
	var ej, i2, q7, i3, i4, i5, i6, q8, q9, i7, ra, ek, rb, rc, i8, rd int32
	var re, rf, i9, rg, rh, ri, rj, rk, ja, rl, rm, el, rn, ro, jb, rp int32
	var aa, em, P, rq, jc, en, eo, ep, jd, je, jf, eq, jg, er, rr, jh int32
	var aV, rs, ji, rt, jj, jk, jl, ru, rv, rw, jm, rx, ry, rz, rA, rB int32
	var rC, rD, rE, jn, rF, rG, rH, rI, es, rJ, rK, rL, rM, jo, rN, rO int32
	var rP, l, q, aW, rQ, rR, aX, rS, rT, rU, rV, jp, rW, rX, rY, jq int32
	var rZ, A, b9, ca, jr, cb, cc, js, jt, ju, et, aY, eu, jv, jw, jx int32
	var jy, jz, jA, jB, ev, jC, aZ, a0, r0, jD, r1, r2, jE, jF, av, t int32
	var Q, r3, r4, a1, jG, jH, r5, jI, r6, aw, r7, jJ, r8, r9, sa, jK int32
	var sb, sc, sd, se, sf, sg, jL, sh, si, sj, sk, sl, sm, sn, so, sp int32
	var jM, sq, s, jN, sr, ss, st, jO, su, cd, sv, sw, sx, jP, sy, a2 int32
	var jQ, ce, jR, cf, cg, jS, jT, jU, ew, a3, ex, jV, jW, jX, jY, jZ int32
	var j0, ey, j1, ch, a4, sz, j2, sA, j3, j4, u, sB, sC, sD, sE, j5 int32
	var sF, a5, sG, ez, sH, sI, j6, sJ, sK, eA, sL, sM, j7, sN, j8, sO int32
	var eB, sP, sQ, sR, eC, sS, sT, j9, sU, sV, sW, eD, sX, sY, ka, sZ int32
	var s0, eE, s1, s2, kb, s3, s4, s5, s6, kc, s7, R, s8, h, ab, s9 int32
	var ta, tb, tc, ci, eF, eG, td, eH, kd, te, tf, tg, th, ti, ac, eI int32
	var cj, tj, eJ, eK, ax, ke, eL, kf, eM, kg, eN, kh, ki, kj, eO, tk int32
	var kk, eP, kl, km, ck, tl, ad, tm, cl, ay, tn, to, tp, tq, kn, tr int32
	var ko, ts, tt, tu, kp, tv, kq, tw, tx, ty, tz, a6, tA, tB, tC, a7 int32
	var tD, tE, tF, kr, ks, tG, tH, kt, ku, kv, tI, eQ, kw, eR, tJ, tK int32
	var tL, cm, eS, kx, a8, tM, cn, tN, ky, tO, tP, tQ, kz, kA, tR, tS int32
	var eT, kB, a9, tT, co, tU, tV, cp, cq, eU, kC, kD, kE, eV, kF, kG int32
	var tW, cr, ba, kH, kI, kJ, kK, eW, kL, eX, tX, eY, kM, cs, tY, kN int32
	var kO, tZ, kP, t0, ae, kQ, t1, t2, eZ, e0, t3, kR, e1, kS, ct, cu int32
	var t4, kT, t5, t6, kU, e2, kV, e3, e4, t7, e5, e6, t8, t9, f, ua int32
	var kW, ub, kX, kY, uc, v, p, ud, ue, kZ, uf, ug, uh, cv, k0, k1 int32
	var ui, uj, uk, k2, k3, ul, um, un, e7, uo, up, uq, k4, bb, k5, ur int32
	var us, ut, uu, uv, e8, k6, uw, k7, k8, ux, uy, e9, uz, uA, k9, uB int32
	var la, lb, uC, lc, uD, ld, fa, fb, le, lf, uE, lg, cw, lh, uF, li int32
	var lj, lk, ll, B, uG, uH, uI, uJ, lm, uK, ln, lo, uL, bc, bd, uM int32
	var lp, cx, lq, lr, uN, uO, ls, uP, uQ, uR, lt, uS, uT, cy, lu, fc int32
	var uU, uV, lv, uW, uX, uY, fd, fe, lw, uZ, w, C, be, u0, lx, az int32
	var ly, ff, aA, S, lz, lA, u1, u2, lB, u3, u4, u5, lC, u6, fg, fh int32
	var lD, lE, lF, bf, fi, lG, lH, u7, u8, fj, lI, lJ, lK, lL, fk, aB int32
	var bg, u9, fl, lM, lN, bh, va, fm, lO, lP, fn, lQ, fo, lR, T, lS int32
	var bi, bj, G, aC, lT, lU, vb, vc, lV, vd, ve, vf, lW, vg, H, cz int32
	var bk, fp, lX, lY, fq, vh, lZ, bl, vi, vj, vk, cA, aD, vl, l4, vm int32
	var vn, l5, vo, l6, I, fr, vp, fs, l7, l8, ft, cB, bm, aE, vq, fu int32
	var l9, ma, bn, vr, fv, mb, mc, fw, md, me, cC, aF, mf, mg, mh, fx int32
	var mi, fy, mj, bo, cD, vs, mk, aG, fz, ml, mm, vt, vu, vv, mn, aH int32
	var vw, mo, vx, vy, mp, vz, mq, vA, vB, vC, U, x, cE, fA, fB, vD int32
	var fC, mr, vE, vF, vG, fD, vH, vI, r, vJ, vK, vL, vM, af, ms, vN int32
	var vO, fE, fF, vP, mt, fG, mu, cF, cG, vQ, mv, vR, vS, mw, fH, mx int32
	var fI, V, vT, vU, my, vV, vW, vX, mz, vY, fJ, mA, vZ, v0, v1, v2 int32
	var v3, v4, v5, mB, v6, mC, v7, v8, v9, wa, wb, wc, wd, we, wf, wg int32
	var mD, wh, mE, wi, wj, wk, wl, wm, wn, bp, wo, wp, mF, wq, mG, y int32
	var wr, ag, fK, mH, ws, wt, mI, mJ, fL, wu, wv, ww, mK, wx, bq, mL int32
	var wy, wz, mM, mN, wA, cH, wB, wC, mO, mP, mQ, wD, cI, mR, wE, mS int32
	var wF, mT, mU, mV, fM, br, wG, wH, wI, wJ, wK, mW, wL, wM, bs, wN int32
	var fN, mX, wO, fO, mY, n, D, wP, mZ, wQ, m0, wR, wS, wT, wU, wV int32
	var wW, wX, cJ, wY, wZ, cK, w0, m1, m2, m3, w1, w2, w3, w4, w5, w6 int32
	var w7, w8, cL, w9, xa, cM, xb, m4, m5, m6, xc, xd, xe, xf, xg, xh int32
	var xi, m7, m8, xj, xk, m9, xl, xm, xn, na, xo, xp, xq, nb, nc, xr int32
	var xs, nd, ne, nf, xt, fP, ng, fQ, xu, fR, xv, xw, cN, fS, nh, bt int32
	var xx, cO, xy, ni, xz, xA, xB, nj, nk, xC, xD, cP, cQ, fT, nl, nm int32
	var nn, fU, no, fV, xE, cR, np, xF, z, cS, fW, xG, nq, xH, fX, fY int32
	var nr, xI, ns, bu, j, xJ, xK, nt, cT, k, xL, nu, nv, fZ, f0, nw int32
	var xM, nx, ny, nz, nA, xN, xO, xP, xQ, xR, xS, xT, xU, nB, nC, xV int32
	var xW, xX, xY, xZ, x0, x1, x2, nD, x3, x4, x5, bv, x6, x7, x8, x9 int32
	var nE, ya, nF, yb, nG, nH, yc, yd, cU, nI, ye, yf, f1, f2, yg, nJ int32
	var f3, nK, cV, cW, yh, nL, yi, yj, nM, f4, nN, f5, cX, yk, ah, yl int32
	var ym, yn, yo, nO, yp, f6, yq, yr, nP, ys, yt, yu, nQ, yv, yw, yx int32
	var nR, yy, yz, yA, yB, yC, yD, yE, yF, yG, f7, yH, nS, nT, yI, ai int32
	var cY, nU, J, yJ, nV, f8, W, nW, bw, nX, bx, cZ, by, nY, c0, c1 int32
	var nZ, n0, n1, yK, yL, aj, bz, yM, yN, yO, yP, yQ, n2, n3, yR, yS int32
	var yT, yU, f9, yV, n4, ga, n5, gb, n6, yW, n7, gc, n8, yX, yY, yZ int32
	var y0, y1, ak, gd, c2, y2, ge, gf, aI, n9, gg, oa, gh, ob, gi, oc int32
	var od, oe, gj, y3, of, gk, og, oh, c3, y4, al, y5, c4, aJ, y6, y7 int32
	var y8, y9, oi, za, oj, zb, zc, zd, ok, ze, ol, zf, zg, zh, zi, bA int32
	var zj, zk, zl, bB, zm, zn, zo, om, on, zp, zq, oo, op, oq, zr, or int32
	var gl, zs, os, ot, zt, E, gm, ou, zu, ov, zv, ow, zw, zx, aK, zy int32
	var ox, zz, zA, zB, zC, c5, gn, zD, oy, zE, gp, gq, oz, gr, oA, gs int32
	var bC, oB, gt, oC, gu, oD, oE, oF, gv, aL, gw, bD, oG, gx, oH, oI int32
	var c6, c7, oJ, oK, zF, oL, oM, zG, zH, c8, zI, zJ, gy, zK, zL, zM int32
	var zN, zO, zP, oN, oO, gz, aM, gA, bE, oP, gB, oQ, oR, c9, da, oS int32
	var oT, zQ, gC, am, an, oU, bF, ao, oV, ap, db, zR, oW, oX, gD, gE int32
	var gF, gG, zS, oY, b, oZ int32
	var zT, zU, zV, zW, zX, zY, zZ, z0, z1, z2, z3, z4, z5, z6, z7, z8 int64
	var z9 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = qA, qW, re, rh, ru, rx, rz, rH, rN, rS, r9, sf, sk, t1, vN, v1
	_, _, _, _, _, _, _, _, _, _ = wb, wL, xo, xQ, xZ, x4, x7, ye, yA, yF
	c = 0
	o0 = m.G0
	g = o0 - 208
	m.G0 = g
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(e) {
		b = c
		goto a
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if l3 != 0 {
		goto bB
	}
	gL = gH
bC:
	switch gL&255 - 67 {
	case 0, 12:
		goto bD
	default:
		b = c
	case 2:
		goto bE
	case 11:
		goto bF
	case 15:
		goto ac
	case 16:
		goto bG
	case 30:
		goto bH
	case 31:
		goto bI
	case 33:
		goto bJ
	case 38:
		goto bK
	case 47:
		goto bL
	case 48:
		goto bM
	case 58:
		goto bN
	}
a:
	m.G0 = g + 208
	return b
ad:
	oY = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = oY
	b = oY
	goto a
d:
	b = 1
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(l1))) = gG
	z9 = Fn11780(m, e+2, 0)
	a = m.M
	zS = m.ExcPending
	if zS != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = z9
	goto d
y:
	gG = gF + 1
	goto x
r:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+1)))
	if uint32(db) <= 44 {
		goto bO
	}
	if db == 45 {
		goto z
	}
	if 10 <= uint32((db-48)&255) {
		b = c
		goto a
	}
	oW = ap + 1
bP:
	oX = oW
bQ:
	gD = oX + 1
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(gD))))
	if uint32(gE) < 48 {
		b = c
		goto a
	}
	if uint32(gE) < 58 {
		oX = gD
		goto bQ
	}
	if gE != 59 {
		b = c
		goto a
	}
	gF = gD
	goto y
ae:
	bF = oU + 1
bR:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if 59 < uint32(ao) {
		goto bS
	}
	if uint32(ao) < 48 {
		b = c
		goto a
	}
	oV = bF + 1
	if uint32(ao) < 58 {
		bF = oV
		goto bR
	}
	if ao != 59 {
		b = c
		goto a
	}
	gF = oV - 1
	goto y
A:
	am = gC + 1
bT:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if uint32(an) <= 58 {
		goto bU
	}
	if uint32(an) <= 69 {
		goto bV
	}
	if an == 101 {
		ap = am
		goto r
	}
	b = c
	goto a
af:
	zK = int32(*(*uint8)(unsafe.Add(a, uint32(gy)+1)))
	if zK != 59 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = gy + 2
	zL = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	switch zL - 73 {
	case 0:
		goto bW
	default:
	case 5:
		goto bX
	}
s:
	oN = 9099270
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if oO == 0 {
		goto bY
	}
	oZ = 3
	gz = e + oZ
	aM = oN
	gA = oZ
	bE = oO
bZ:
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if bE != oP {
		c9 = aM
		da = bE
		goto B
	}
	if oP == 0 {
		c9 = aM
		da = bE
		goto B
	}
	if gA == 0 {
		c9 = aM
		da = bE
		goto B
	}
	gB = 1
	oQ = aM + gB
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(gz))))
	if oR != 0 {
		gz = gz + gB
		aM = oQ
		gA = gA - gB
		bE = oR
		goto bZ
	}
	c9 = oQ
	da = 0
B:
	oS = c9
	oT = da
b0:
	zQ = int32(*(*uint8)(unsafe.Add(a, uint32(oS))))
	if oT-zQ != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4503599627370496
	goto d
ag:
	zI = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+1)))
	if zI != 78 {
		b = c
		goto a
	}
	zJ = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+2)))
	if zJ != 70 {
		b = c
		goto a
	}
	gy = c8 + 2
	goto af
ah:
	gq = gp + 1
	oz = e - gp
b1:
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(gq))))
	if uint32(gr) < 48 {
		b = c
		goto a
	}
	oA = 1
	gs = oz - oA
	bC = gq + oA
	if uint32(gr) < 58 {
		gq = bC
		oz = gs
		goto b1
	}
	if gr != 59 {
		b = c
		goto a
	}
	oB = -4
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	if gt == 43 {
		goto b2
	}
	oC = -3
b3:
	if gt == 45 {
		goto b4
	}
	gu = oC
b5:
	if gu-gs+1 < 10 {
		goto ai
	}
	if gu-9 != gs {
		gG = bC
		goto x
	}
	oD = bC - 11
	oE = 23082640
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(oD))))
	if oF == 0 {
		goto b6
	}
	gv = oD + 1
	aL = oE
	gw = 9
	bD = oF
b7:
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if bD != oG {
		c6 = aL
		c7 = bD
		goto C
	}
	if oG == 0 {
		c6 = aL
		c7 = bD
		goto C
	}
	if gw == 0 {
		c6 = aL
		c7 = bD
		goto C
	}
	gx = 1
	oH = aL + gx
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(gv))))
	if oI != 0 {
		gv = gv + gx
		aL = oH
		gw = gw - gx
		bD = oI
		goto b7
	}
	c6 = oH
	c7 = 0
C:
	oJ = c6
	oK = c7
b8:
	zF = int32(*(*uint8)(unsafe.Add(a, uint32(oJ))))
	oL = oK - zF
	if oL < 0 {
		goto ai
	}
	oM = 0
	if base.B2i32(oL == oM)&base.B2i32(gt == 45) == oM {
		gG = bC
		goto x
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(l1))) = bC
	zG = Fn8021(m, dP)
	a = m.M
	zH = m.ExcPending
	if zH != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = zG
	b = 1
	goto a
aj:
	zE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if uint32((zE-58)&255) < 246 {
		b = c
		goto a
	}
	gp = e + 3
	goto ah
ak:
	gm = e + E + bR
	ou = gm + 4
	zu = int32(*(*uint8)(unsafe.Add(a, uint32(ou))))
	if zu != 34 {
		goto b9
	}
	ov = gm + 5
	zv = int32(*(*uint8)(unsafe.Add(a, uint32(ov))))
	if zv != 59 {
		goto ca
	}
	ow = dM + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = gm + 6
	if l3 == 0 {
		goto cb
	}
	if 2 <= uint32(E) {
		goto cc
	}
	if E == 0 {
		goto cd
	}
	zB = int32(*(*uint8)(unsafe.Add(a, uint32(dM+4))))
	zC = *(*int32)(unsafe.Add(a, uint32(zB<<2)+uint32(_consts[0])))
	c5 = zC
al:
	if c5 != 0 {
		gn = c5
		goto am
	}
	b = 0
	goto a
ce:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = ar
	ga = *(*int32)(unsafe.Add(a, uint32(l3)))
	n5 = *(*int32)(unsafe.Add(a, uint32(ga)+20))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+24))
	if gb <= 0 {
		goto an
	}
	if n5 < gb {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(g)+128)) = gb
	n6 = 0
	Fn8924(m, n6, 2, 8751574, g+128)
	a = m.M
	yW = m.ExcPending
	if yW != 0 {
		goto b
	}
	b = n6
	goto a
cf:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23159960
	f9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(f9) {
		b = c
		goto a
	}
	yV = int32(*(*uint8)(unsafe.Add(a, uint32(f9))))
	if yV != 125 {
		b = c
		goto a
	}
	n4 = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f9 + n4
	b = n4
	goto a
cg:
	yS = Fn11261(m, ar, 0, 1)
	a = m.M
	yT = m.ExcPending
	if yT != 0 {
		goto b
	}
	if yS != -1 {
		goto ce
	}
	Fn9438(m, ar)
	a = m.M
	yU = m.ExcPending
	if yU != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = c
	goto a
ao:
	cY = g + 188
	nU = 0
	J = Fn9497(m, ai&-8+24)
	a = m.M
	yJ = m.ExcPending
	if yJ != 0 {
		goto b
	}
	if J == 0 {
		aj = nU
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(J))) = 94489280513
	if ai != 0 {
		goto ch
	}
ci:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ai
	yK = 0
	*(*uint8)(unsafe.Add(a, uint32(ai+J)+16)) = uint8(yK)
	aj = J
ap:
	if aj == 0 {
		b = c
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(g)+188))
	yM = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if yM != 34 {
		goto cj
	}
	yO = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+1)))
	if yO != 59 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bz + 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj
	yQ = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if yQ&64 != 0 {
		goto cl
	}
	n2 = 262
cm:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n2
	n3 = 0
	Fn8924(m, n3, 8192, 8909485, n3)
	a = m.M
	yR = m.ExcPending
	if yR != 0 {
		goto b
	}
	goto d
cn:
	cS = e + aq + X
	fW = cS + 4
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = fW
	xG = int32(*(*uint8)(unsafe.Add(a, uint32(fW))))
	if xG != 34 {
		goto co
	}
	nq = cS + 5
	xH = int32(*(*uint8)(unsafe.Add(a, uint32(nq))))
	if xH != 59 {
		goto cp
	}
	fX = dj + 4
	fY = Fn27941(m, fX, 58, aq)
	a = m.M
	if fY == 0 {
		goto cq
	}
	ns = fY - e
	bu = ns - X - 4
	j = Fn9485(m, bu&-8+24)
	a = m.M
	xJ = m.ExcPending
	if xJ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	if bu != 0 {
		goto cr
	}
cs:
	xK = 0
	*(*uint8)(unsafe.Add(a, uint32(j+ns+gQ))) = uint8(xK)
	nt = aq - fY
	cT = e + nt + X + 3
	k = Fn9485(m, cT&-8+24)
	a = m.M
	xL = m.ExcPending
	if xL != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cT
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	if cT != 0 {
		goto ct
	}
cu:
	nu = 0
	*(*uint8)(unsafe.Add(a, uint32(k+nt+e+X+19))) = uint8(nu)
	nv = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if nv == nu {
		goto cv
	}
	fZ = j + 16
	f0 = nv - 1
cw:
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(fZ))))
	xM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(nw)>>3)&28)+uint32(_consts[1])))
	nx = int32(1) << (uint(nw) % 32) & xM
	ny = 0
	if nx == ny {
		goto cx
	}
	nz = 1
	if f0 != 0 {
		fZ = fZ + nz
		f0 = f0 - nz
		goto cw
	}
cx:
	nA = base.B2i32(nx != ny)
cy:
	if nA == 0 {
		goto n
	}
	xN = *(*int32)(unsafe.Add(a, uint32(l3)))
	xO = int32(*(*uint8)(unsafe.Add(a, uint32(xN)+28)))
	if xO == 1 {
		goto cz
	}
	x4 = 25552652
	x5 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = x5 + 1
	bv = Fn10037(m, j)
	a = m.M
	x6 = m.ExcPending
	if x6 != 0 {
		goto b
	}
	x7 = 25552652
	x8 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = x8 - 1
	if bv == 0 {
		goto cA
	}
	nE = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	if nE&268435456 == 0 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = cS + 6
	if nE&16777216 == 0 {
		goto aq
	}
	nF = *(*int32)(unsafe.Add(a, uint32(bv)+176))
	if nF == 0 {
		goto aq
	}
	yb = *(*int32)(unsafe.Add(a, _consts[3]))
	nG = *(*int32)(unsafe.Add(a, uint32(yb+nF)))
	if nG != 0 {
		goto cC
	}
cD:
	yc = Fn9563(m, bv)
	a = m.M
	yd = m.ExcPending
	if yd != 0 {
		goto b
	}
	cU = yc
ar:
	nI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if nI == 0 {
		goto cE
	}
	f1 = nI
cF:
	f2 = *(*int32)(unsafe.Add(a, uint32(cU)+16))
	yg = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	nJ = *(*int32)(unsafe.Add(a, uint32(f2+(yg|f1)<<2)))
	if nJ == -1 {
		goto cG
	}
	f3 = nJ + f2
	nK = *(*int32)(unsafe.Add(a, uint32(f3)+20))
	if nK == k {
		f5 = f3
		goto as
	}
	cV = f3
	cW = nK
cH:
	yh = *(*int32)(unsafe.Add(a, uint32(cV)+16))
	if yh != f1 {
		goto D
	}
	if cW == 0 {
		goto D
	}
	nL = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	yi = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if nL != yi {
		goto D
	}
	yj = Fn27942(m, cW+16, k+16, nL)
	a = m.M
	if yj == 0 {
		f5 = cV
		goto as
	}
D:
	nM = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	if nM == -1 {
		goto cI
	}
	f4 = nM + f2
	nN = *(*int32)(unsafe.Add(a, uint32(f4)+20))
	if nN != k {
		cV = f4
		cW = nN
		goto cH
	}
	f5 = f4
as:
	cX = f5
at:
	if cX == 0 {
		goto cJ
	}
	ah = *(*int32)(unsafe.Add(a, uint32(cX)))
	yl = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+12)))
	if yl&64 != 0 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(g)+116)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+112)) = j
	Fn8924(m, 0, 2, 8800883, g+112)
	a = m.M
	ym = m.ExcPending
	if ym != 0 {
		goto b
	}
n:
	yn = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if yn&64 != 0 {
		goto au
	}
	yo = *(*int32)(unsafe.Add(a, uint32(j)))
	nO = yo - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = nO
	if nO != 0 {
		goto au
	}
	Fn9438(m, j)
	a = m.M
	yp = m.ExcPending
	if yp != 0 {
		goto b
	}
au:
	f6 = 0
	yq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if yq&64 != 0 {
		b = f6
		goto a
	}
	yr = *(*int32)(unsafe.Add(a, uint32(k)))
	nP = yr - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = nP
	if nP != 0 {
		b = f6
		goto a
	}
	Fn9438(m, k)
	a = m.M
	ys = m.ExcPending
	if ys != 0 {
		goto b
	}
	b = f6
	goto a
cL:
	h3 = 0
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if uint32((h4-48)&255) <= 9 {
		goto cM
	}
	bY = h3
cN:
	if uint32(l2-e-bH-4) <= uint32(bY-1) {
		goto cO
	}
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ic = e + bY + bH
	dT = ic + 4
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = dT
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	if p3 != 34 {
		goto cP
	}
	id = ic + 5
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(id))))
	if p4 != 58 {
		goto cQ
	}
	Z = 0
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(dg+4))))
	if ie == Z {
		b = Z
		goto a
	}
	if ie == 92 {
		b = Z
		goto a
	}
	d = Fn11775(m, dg+4, bY)
	a = m.M
	p5 = m.ExcPending
	if p5 != 0 {
		goto b
	}
	if d == 0 {
		b = Z
		goto a
	}
	ig = *(*int32)(unsafe.Add(a, uint32(l3)))
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(ig)+28)))
	if p6 == 1 {
		goto cR
	}
	qc = *(*int32)(unsafe.Add(a, uint32(ig)+12))
	if qc != 0 {
		goto t
	}
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if qd&32 == 0 {
		goto t
	}
	qe = *(*int32)(unsafe.Add(a, _consts[4]))
	io = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(qe) <= uint32(int32(uint32(io-1)>>2)) {
		goto t
	}
	qf = *(*int32)(unsafe.Add(a, _consts[3]))
	ip = *(*int32)(unsafe.Add(a, uint32(qf+io)))
	if ip == 0 {
		goto t
	}
	l = ip
	q = 0
f:
	aW = *(*int32)(unsafe.Add(a, uint32(g)+188))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aW
	rQ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+19)))
	if rQ&32 != 0 {
		goto cS
	}
	if p2&255 == 67 {
		goto cT
	}
	if uint32(l2-2) <= uint32(aW) {
		goto cU
	}
	a2 = 0
	jQ = aW + 2
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(jQ))))
	if ce == 45 {
		goto cV
	}
	jR = 2147483647
	if ce != 43 {
		cf = jQ
		cg = jR
		goto av
	}
	cf = aW + 3
	cg = jR
av:
	jS = cf - 1
	jT = cf
cW:
	jU = 1
	ew = jT + jU
	a3 = jS + jU
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if ex == 48 {
		jS = a3
		jT = ew
		goto cW
	}
	if uint32((ex-48)&255) <= 9 {
		goto cX
	}
	ch = a3
	a4 = a2
cY:
	if l1 != 0 {
		goto cZ
	}
c0:
	if 10 < ch-ew+1 {
		goto E
	}
	if ew == ch-9 {
		goto c1
	}
	if uint32(a4) <= uint32(cg) {
		goto aw
	}
E:
	j2 = 0
	Fn8924(m, j2, 2, 8844784, j2)
	a = m.M
	sA = m.ExcPending
	if sA != 0 {
		goto b
	}
	if ce == 45 {
		goto c2
	}
	j3 = 2147483647
c3:
	u = j3
c4:
	if 0 <= u {
		goto c5
	}
c6:
	sD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if sD&64 != 0 {
		b = a2
		goto a
	}
	sE = *(*int32)(unsafe.Add(a, uint32(d)))
	j5 = sE - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j5
	if j5 != 0 {
		b = a2
		goto a
	}
	Fn9438(m, d)
	a = m.M
	sF = m.ExcPending
	if sF != 0 {
		goto b
	}
	b = a2
	goto a
c7:
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if p1 != 59 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto d
F:
	pZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	h1 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = pZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = aT
	if h1&65280 == 0 {
		goto d
	}
	h2 = 1
	p0 = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = p0 + h2
	b = h2
	goto a
c8:
	pM = *(*int32)(unsafe.Add(a, uint32(l3)))
	as = *(*int32)(unsafe.Add(a, uint32(pM)+16))
	if as == 0 {
		bX = c
		goto ax
	}
	hU = 0
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(as)+8)))
	if pN&4 != 0 {
		goto c9
	}
	hW = *(*int32)(unsafe.Add(a, uint32(as)+16))
	pR = *(*int32)(unsafe.Add(a, uint32(as)+12))
	hX = *(*int32)(unsafe.Add(a, uint32(hW+(pR|o)<<2)))
	if hX == -1 {
		dR = hU
		goto G
	}
	hY = hX
da:
	bV = hY + hW
	pS = *(*int32)(unsafe.Add(a, uint32(bV)+16))
	if pS != o {
		goto ay
	}
	pT = *(*int32)(unsafe.Add(a, uint32(bV)+20))
	if pT != 0 {
		goto ay
	}
	bW = bV
az:
	if bW == 0 {
		bX = c
		goto ax
	}
	pU = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = pU
ax:
	Y = Fn9460(m)
	a = m.M
	pV = m.ExcPending
	if pV != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(Y))) = 111669149697
	zT = *(*int64)(unsafe.Add(a, uint32(o)))
	pW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	h0 = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = h0
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = pW
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = zT
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if bX == h0 {
		aT = Y
		goto F
	}
	Fn10103(m, Y+24, bX)
	a = m.M
	pX = m.ExcPending
	if pX != 0 {
		goto b
	}
	pY = *(*int32)(unsafe.Add(a, uint32(o)))
	aT = pY
	goto F
db:
	if uint32(bT) < 58 {
		goto dc
	}
	if bT == 73 {
		c8 = dQ
		goto ag
	}
	b = c
	goto a
H:
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+1)))
	if 9 < uint32((pL-48)&255) {
		b = c
		goto a
	}
	oU = bU + 1
	goto ae
dd:
	dQ = e + 3
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if 47 < uint32(bT) {
		goto db
	}
	if bT != 46 {
		b = c
		goto a
	}
	bU = dQ
	goto H
bK:
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if pK != 58 {
		b = c
		goto a
	}
	dP = e + 2
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if uint32(bS) <= 44 {
		goto de
	}
	if bS == 45 {
		goto aj
	}
	if 10 <= uint32((bS-48)&255) {
		b = c
		goto a
	}
	gp = dP
	goto ah
bJ:
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if pH != 58 {
		b = c
		goto a
	}
	aS = e + 2
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if uint32(L) <= 47 {
		goto df
	}
	if uint32(L) <= 73 {
		goto dg
	}
	if L != 78 {
		b = c
		goto a
	}
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if pI != 65 {
		b = c
		goto a
	}
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if pJ != 78 {
		b = c
		goto a
	}
	gy = e + 4
	goto af
bF:
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if pG != 59 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + 2
	goto ad
bN:
	hR = 0
	Fn8924(m, hR, 2, 8997561, hR)
	a = m.M
	pF = m.ExcPending
	if pF != 0 {
		goto b
	}
	b = c
	goto a
bM:
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if pC != 58 {
		b = c
		goto a
	}
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if 9 < uint32((pD-48)&255) {
		b = c
		goto a
	}
	dK = 0
dh:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(e+dK+3))))
	if uint32(dL) < 48 {
		b = c
		goto a
	}
	bR = dK + 1
	if uint32(dL) < 58 {
		dK = bR
		goto dh
	}
	if dL != 58 {
		b = c
		goto a
	}
	dM = e + bR
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(dM+3))))
	if pE != 34 {
		b = c
		goto a
	}
	hJ = 0
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if 9 < uint32((hK-48)&255) {
		E = hJ
		goto ak
	}
	hL = hK
	dN = e + 3
	hM = hJ
di:
	hN = 10
	hO = 255
	hP = 48
	dO = hM*hN + hL&hO - hP
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	if uint32((hQ-hP)&hO) < uint32(hN) {
		hL = hQ
		dN = dN + 1
		hM = dO
		goto di
	}
	if uint32(dO) <= uint32(l2-e-bR-4) {
		E = dO
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + 2
	b = 0
	goto a
bL:
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if pt != 58 {
		b = c
		goto a
	}
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if 9 < uint32((pu-48)&255) {
		b = c
		goto a
	}
	dC = e + 3
dj:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	if uint32(dD) < 48 {
		b = c
		goto a
	}
	hs = dC + 1
	if uint32(dD) < 58 {
		dC = hs
		goto dj
	}
	if dD != 59 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = hs
	if l3 == 0 {
		b = c
		goto a
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if 9 < uint32((ht-48)&255) {
		b = c
		goto a
	}
	hu = 0
	hv = ht
	dE = e + 3
dk:
	hw = 10
	hx = 255
	hy = 48
	dF = hu*hw + hv&hx - hy
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	if uint32((hz-hy)&hx) < uint32(hw) {
		hu = dF
		hv = hz
		dE = dE + 1
		goto dk
	}
	if dF == 0 {
		b = c
		goto a
	}
	dG = dF - 1
	pv = *(*int32)(unsafe.Add(a, uint32(l3)))
	hA = pv + 32
	if dG < 1018 {
		hC = hA
		hD = dG
		goto aA
	}
	bM = hA
	bN = dG
dl:
	pw = *(*int32)(unsafe.Add(a, uint32(bM)))
	if pw != 1018 {
		hC = bM
		hD = bN
		goto aA
	}
	dH = bN - 1018
	aQ = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	hB = base.B2i32(aQ != 0)
	if bN < 2036 {
		bO = aQ
		aR = dH
		dI = hB
		goto aB
	}
	if aQ != 0 {
		bM = aQ
		bN = dH
		goto dl
	}
	bO = aQ
	aR = dH
	dI = hB
aB:
	bP = 0
	if aR < bP {
		K = bP
		goto I
	}
	if dI == 0 {
		K = bP
		goto I
	}
	px = *(*int32)(unsafe.Add(a, uint32(bO)))
	if px <= aR {
		K = bP
		goto I
	}
	py = *(*int32)(unsafe.Add(a, uint32(bO+aR<<2)+8))
	K = py
I:
	if K == 0 {
		b = c
		goto a
	}
	if l0 == K {
		b = c
		goto a
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if hE == 10 {
		goto dm
	}
	bQ = K
	hG = hE
dn:
	if hG&255 != 8 {
		b = c
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	pA = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = hH
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = pA
	*(*int32)(unsafe.Add(a, uint32(l0))) = dJ
	if hH&65280 == 0 {
		goto d
	}
	hI = 1
	pB = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = pB + hI
	b = hI
	goto a
bI:
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if pr != 58 {
		b = c
		goto a
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if uint32(dB) < 48 {
		b = c
		goto a
	}
	if dB == 48 {
		goto c7
	}
	if 50 <= uint32(dB) {
		b = c
		goto a
	}
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if ps != 59 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	goto d
bH:
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if pl != 58 {
		b = c
		goto a
	}
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if 9 < uint32((pm-48)&255) {
		b = c
		goto a
	}
	ho = 4
	hp = l2 - e - ho
	dy = e + ho
do:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(dy-1))))
	if uint32(dz) < 48 {
		b = c
		goto a
	}
	hq = 1
	hr = hp - hq
	dA = dy + hq
	if uint32(dz) < 58 {
		hp = hr
		dy = dA
		goto do
	}
	if dz != 58 {
		b = c
		goto a
	}
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(dA-1))))
	if pn != 123 {
		b = c
		goto a
	}
	aP = Fn8021(m, e+2)
	a = m.M
	po = m.ExcPending
	if po != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = dA
	if l3 == 0 {
		b = c
		goto a
	}
	if 33554431 < uint32(aP) {
		b = c
		goto a
	}
	pp = base.I32_div_s(hr, int32(2))
	if pp < aP {
		b = c
		goto a
	}
	if aP == 0 {
		goto cf
	}
	ar = Fn11257(m, aP)
	a = m.M
	pq = m.ExcPending
	if pq != 0 {
		goto b
	}
	if ar != 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = c
	goto a
bG:
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if pi != 58 {
		b = c
		goto a
	}
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if 9 < uint32((pj-48)&255) {
		b = c
		goto a
	}
	hc = e + 2
	hd = 4
	he = l2 - e - hd
	ds = e + hd
dp:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(ds-1))))
	if uint32(dt) < 48 {
		b = c
		goto a
	}
	hf = 1
	du = ds + hf
	dv = he - hf
	if uint32(dt) < 58 {
		he = dv
		ds = du
		goto dp
	}
	if dt != 58 {
		b = c
		goto a
	}
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(du-1))))
	if pk != 34 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = du
	hg = 0
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(hc))))
	if 9 < uint32((hh-48)&255) {
		ai = hg
		goto ao
	}
	hi = hh
	dw = e + 3
	hj = hg
dq:
	hk = 10
	hl = 255
	hm = 48
	dx = hj*hk + hi&hl - hm
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	if uint32((hn-hm)&hl) < uint32(hk) {
		hi = hn
		dw = dw + 1
		hj = dx
		goto dq
	}
	if uint32(dx) <= uint32(dv) {
		ai = dx
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = hc
	b = c
	goto a
ac:
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if pb != 58 {
		b = c
		goto a
	}
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if 9 < uint32((pc-48)&255) {
		b = c
		goto a
	}
	dl = e + 3
dr:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	if uint32(dm) < 48 {
		b = c
		goto a
	}
	gZ = dl + 1
	if uint32(dm) < 58 {
		dl = gZ
		goto dr
	}
	if dm != 59 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = gZ
	if l3 == 0 {
		b = c
		goto a
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if 9 < uint32((g0-48)&255) {
		b = c
		goto a
	}
	g1 = 0
	g2 = g0
	dn = e + 3
ds:
	g3 = 10
	g4 = 255
	g5 = 48
	do = g1*g3 + g2&g4 - g5
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	if uint32((g6-g5)&g4) < uint32(g3) {
		g1 = do
		g2 = g6
		dn = dn + 1
		goto ds
	}
	if do == 0 {
		b = c
		goto a
	}
	dp = do - 1
	pd = *(*int32)(unsafe.Add(a, uint32(l3)))
	g7 = pd + 32
	if dp < 1018 {
		g9 = g7
		ha = dp
		goto aC
	}
	bI = g7
	bJ = dp
dt:
	pe = *(*int32)(unsafe.Add(a, uint32(bI)))
	if pe != 1018 {
		g9 = bI
		ha = bJ
		goto aC
	}
	dq = bJ - 1018
	aN = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	g8 = base.B2i32(aN != 0)
	if bJ < 2036 {
		bK = aN
		aO = dq
		dr = g8
		goto aD
	}
	if aN != 0 {
		bI = aN
		bJ = dq
		goto dt
	}
	bK = aN
	aO = dq
	dr = g8
aD:
	bL = 0
	if aO < bL {
		o = bL
		goto J
	}
	if dr == 0 {
		o = bL
		goto J
	}
	pf = *(*int32)(unsafe.Add(a, uint32(bK)))
	if pf <= aO {
		o = bL
		goto J
	}
	pg = *(*int32)(unsafe.Add(a, uint32(bK+aO<<2)+8))
	o = pg
J:
	if o == 0 {
		b = c
		goto a
	}
	if l0 == o {
		b = c
		goto a
	}
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if ph != 10 {
		goto c8
	}
	hb = *(*int32)(unsafe.Add(a, uint32(o)))
	if hb+8 != l0 {
		aT = hb
		goto F
	}
	b = c
	goto a
bE:
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if o8 != 58 {
		b = c
		goto a
	}
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if 9 < uint32((o9-48)&255) {
		b = c
		goto a
	}
	gN = e + 2
	dh = 0
	gO = 12
du:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(e+dh+3))))
	if uint32(di) < 48 {
		b = c
		goto a
	}
	gP = 1
	gQ = gO - gP
	X = dh + gP
	if uint32(di) < 58 {
		dh = X
		gO = gQ
		goto du
	}
	if di != 58 {
		b = c
		goto a
	}
	dj = e + X
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(dj+3))))
	if pa != 34 {
		b = c
		goto a
	}
	if l3 == 0 {
		b = c
		goto a
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(gN))))
	if uint32((gR-48)&255) <= 9 {
		goto dv
	}
	aq = c
dw:
	if uint32(aq-1) < uint32(l2-e-X-4) {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = gN
	b = 0
	goto a
bD:
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if o5 != 58 {
		b = c
		goto a
	}
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if uint32((o6-58)&255) < 246 {
		b = c
		goto a
	}
	de = c
dx:
	bH = de + 1
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(e+de+3))))
	if 245 < uint32((gM-58)&255) {
		de = bH
		goto dx
	}
	df = 0
	if 11 <= uint32((gM-48)&255) {
		b = df
		goto a
	}
	dg = e + bH
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(dg+3))))
	if o7 != 34 {
		b = df
		goto a
	}
	if l3 != 0 {
		goto cL
	}
	b = df
	goto a
bB:
	if gH&255 == 82 {
		goto ac
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(l3)))
	gI = *(*int32)(unsafe.Add(a, uint32(o1)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	if gJ == 1018 {
		goto dy
	}
	dc = gI
	dd = gJ
dz:
	*(*int32)(unsafe.Add(a, uint32(dc))) = dd + 1
	*(*int32)(unsafe.Add(a, uint32(dc+dd<<2+8))) = l0
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	gL = o4
	goto bC
dy:
	bG = Fn9477(m, 4080)
	a = m.M
	o2 = m.ExcPending
	if o2 == 0 {
		*(*int64)(unsafe.Add(a, uint32(bG))) = 0
		gK = *(*int32)(unsafe.Add(a, uint32(l3)))
		o3 = *(*int32)(unsafe.Add(a, uint32(gK)))
		*(*int32)(unsafe.Add(a, uint32(gK))) = bG
		*(*int32)(unsafe.Add(a, uint32(o3)+4)) = bG
		dc = bG
		dd = 0
		goto dz
	}
b:
	return 0
dv:
	gS = gR
	dk = e + 3
	gT = c
dA:
	gU = 10
	gV = 255
	gW = 48
	gX = gT*gU + gS&gV - gW
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	if uint32((gY-gW)&gV) < uint32(gU) {
		gS = gY
		dk = dk + 1
		gT = gX
		goto dA
	}
	aq = gX
	goto dw
aC:
	bK = g9
	aO = ha
	dr = 1
	goto aD
aA:
	bO = hC
	aR = hD
	dI = 1
	goto aB
dm:
	hF = *(*int32)(unsafe.Add(a, uint32(K)))
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(hF)+16)))
	bQ = hF + 8
	hG = pz
	goto dn
df:
	if uint32(L) <= 44 {
		goto dB
	}
	switch L - 45 {
	case 0:
		goto dd
	default:
		bU = aS
		goto H
	case 2:
		b = c
		goto a
	}
dB:
	if L != 43 {
		b = c
		goto a
	}
	hS = e + 3
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if hT == 46 {
		bU = hS
		goto H
	}
	if 9 < uint32((hT-48)&255) {
		b = c
		goto a
	}
	gC = hS
	goto A
dg:
	if uint32(L) < 58 {
		gC = aS
		goto A
	}
	if L != 73 {
		b = c
		goto a
	}
	c8 = aS
	goto ag
de:
	if bS != 43 {
		b = c
		goto a
	}
	goto aj
dc:
	gC = dQ
	goto A
G:
	bW = dR
	goto az
c9:
	pO = *(*int32)(unsafe.Add(a, uint32(as)+20))
	if uint32(o) < uint32(pO) {
		goto dC
	}
dD:
	bW = 0
	goto az
dC:
	pP = *(*int32)(unsafe.Add(a, uint32(as)+16))
	hV = pP + o<<4
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(hV)+8)))
	if pQ != 0 {
		dR = hV
		goto G
	}
	goto dD
dE:
	dR = hU
	goto G
ay:
	hZ = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	if hZ != -1 {
		hY = hZ
		goto da
	}
	goto dE
cM:
	dS = e + 3
	h5 = h4
	h6 = h3
dF:
	h7 = 10
	h8 = 255
	h9 = 48
	ia = h6*h7 + h5&h8 - h9
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	if uint32((ib-h9)&h8) < uint32(h7) {
		dS = dS + 1
		h5 = ib
		h6 = ia
		goto dF
	}
	bY = ia
	goto cN
cO:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + 2
	b = 0
	goto a
cP:
	*(*int32)(unsafe.Add(a, uint32(l1))) = dT
	b = 0
	goto a
cQ:
	*(*int32)(unsafe.Add(a, uint32(l1))) = id
	b = 0
	goto a
cR:
	ih = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ih == 0 {
		goto dG
	}
	dU = d + 16
	dV = ih - 1
dH:
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	p7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ii)>>3)&28)+uint32(_consts[1])))
	ij = int32(1) << (uint(ii) % 32) & p7
	ik = 0
	if ij == ik {
		goto dI
	}
	il = 1
	if dV != 0 {
		dU = dU + il
		dV = dV - il
		goto dH
	}
dI:
	im = base.B2i32(ij != ik)
dJ:
	if im == 0 {
		goto dK
	}
	qb = *(*int32)(unsafe.Add(a, _consts[5]))
	l = qb
	q = 1
	goto f
dG:
	im = 1
	goto dJ
dK:
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if p8&64 != 0 {
		b = Z
		goto a
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(d)))
	in = p9 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = in
	if in != 0 {
		b = Z
		goto a
	}
	Fn9438(m, d)
	a = m.M
	qa = m.ExcPending
	if qa != 0 {
		goto b
	}
	b = Z
	goto a
t:
	dW = 0
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if N != 0 {
		goto dL
	}
dM:
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if qt&64 == 0 {
		goto dN
	}
dO:
	i = d
aE:
	if i == 0 {
		goto dP
	}
	qy = *(*int32)(unsafe.Add(a, uint32(l3)))
	b1 = *(*int32)(unsafe.Add(a, uint32(qy)+12))
	if b1 == 0 {
		d7 = 1
		goto aF
	}
	iC = 0
	qz = *(*int32)(unsafe.Add(a, uint32(b1)+24))
	if qz == iC {
		d7 = iC
		goto aF
	}
	iD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if iD == 0 {
		goto dQ
	}
	d1 = iD
dR:
	d2 = *(*int32)(unsafe.Add(a, uint32(b1)+16))
	qC = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	iE = *(*int32)(unsafe.Add(a, uint32(d2+(qC|d1)<<2)))
	if iE == -1 {
		goto dS
	}
	d3 = iE + d2
	iF = *(*int32)(unsafe.Add(a, uint32(d3)+20))
	if iF == i {
		d5 = d3
		goto aG
	}
	b2 = d3
	b3 = iF
dT:
	qD = *(*int32)(unsafe.Add(a, uint32(b2)+16))
	if qD != d1 {
		goto K
	}
	if b3 == 0 {
		goto K
	}
	iG = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	qE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if iG != qE {
		goto K
	}
	qF = Fn27942(m, b3+16, i+16, iG)
	a = m.M
	if qF == 0 {
		d5 = b2
		goto aG
	}
K:
	iH = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if iH == -1 {
		goto dU
	}
	d4 = iH + d2
	iI = *(*int32)(unsafe.Add(a, uint32(d4)+20))
	if iI != i {
		b2 = d4
		b3 = iI
		goto dT
	}
	d5 = d4
aG:
	d6 = d5
aH:
	d7 = base.B2i32(d6 != 0)
aF:
	if d7 == 0 {
		goto dV
	}
	qO = *(*int32)(unsafe.Add(a, uint32(l3)))
	qP = *(*int32)(unsafe.Add(a, uint32(qO)+12))
	if qP == 0 {
		goto u
	}
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if qQ&32 == 0 {
		goto u
	}
	qR = *(*int32)(unsafe.Add(a, _consts[4]))
	iR = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(qR) <= uint32(int32(uint32(iR-1)>>2)) {
		goto u
	}
	qS = *(*int32)(unsafe.Add(a, _consts[3]))
	b4 = *(*int32)(unsafe.Add(a, uint32(qS+iR)))
	if b4 == 0 {
		goto u
	}
	eb = 0
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if qT&64 != 0 {
		l = b4
		q = eb
		goto f
	}
	qU = *(*int32)(unsafe.Add(a, uint32(i)))
	iS = qU - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = iS
	if iS != 0 {
		l = b4
		q = eb
		goto f
	}
	Fn9438(m, i)
	a = m.M
	qV = m.ExcPending
	if qV != 0 {
		goto b
	}
	l = b4
	q = eb
	goto f
dL:
	aU = d + 16
	dX = aU + N
	dY = N
	F = c
dW:
	dZ = F + aU
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(iq)+uint32(_consts[6]))))
	if iq != qg {
		goto dX
	}
	iA = F + 1
	if uint32(aU+iA) < uint32(dX) {
		dY = dY + 3
		F = iA
		goto dW
	}
	goto dM
dX:
	O = Fn9497(m, N&-8+24)
	a = m.M
	qh = m.ExcPending
	if qh != 0 {
		goto b
	}
	if O == 0 {
		i = 0
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 22
	ir = O + 16
	if F != 0 {
		goto dY
	}
dZ:
	if uint32(dX) <= uint32(dZ) {
		goto aI
	}
	d0 = F + O
	if (N-F)&3 != 0 {
		goto d0
	}
	it = dZ
	iu = d0 + 16
d1:
	if 4294967292 < uint32(F-N) {
		goto aI
	}
	at = iu
	au = it
d2:
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(qk)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(ql)
	iv = 1
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(au+iv))))
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(qm)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(at+iv))) = uint8(qn)
	iw = 2
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(au+iw))))
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(qo)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(at+iw))) = uint8(qp)
	ix = 3
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(au+ix))))
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(qq)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(at+ix))) = uint8(qr)
	iy = 4
	iz = au + iy
	if iz != dX {
		at = at + iy
		au = iz
		goto d2
	}
aI:
	qs = 0
	*(*uint8)(unsafe.Add(a, uint32(N+ir))) = uint8(qs)
	i = O
	goto aE
dY:
	base.MemoryCopy(m, ir, aU, F)
	goto dZ
d0:
	is = F + aU
	bZ = 0
d3:
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+is))))
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(qi)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(d0+bZ+16))) = uint8(qj)
	b0 = bZ + 1
	if dY&3 != b0 {
		bZ = b0
		goto d3
	}
	it = b0 + is
	iu = d0 + b0 + 16
	goto d1
dN:
	qu = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = qu + 1
	goto dO
dP:
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if qv&64 != 0 {
		b = dW
		goto a
	}
	qw = *(*int32)(unsafe.Add(a, uint32(d)))
	iB = qw - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = iB
	if iB != 0 {
		b = dW
		goto a
	}
	Fn9438(m, d)
	a = m.M
	qx = m.ExcPending
	if qx != 0 {
		goto b
	}
	b = dW
	goto a
dQ:
	qA = Fn11765(m, i)
	a = m.M
	qB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	d1 = qB
	goto dR
dS:
	d6 = 0
	goto aH
dU:
	d6 = 0
	goto aH
dV:
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if qG&64 != 0 {
		goto aJ
	}
	qH = *(*int32)(unsafe.Add(a, uint32(i)))
	iJ = qH - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = iJ
	if iJ != 0 {
		goto aJ
	}
	Fn9438(m, i)
	a = m.M
	qI = m.ExcPending
	if qI != 0 {
		goto b
	}
aJ:
	iK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if iK == 0 {
		goto d4
	}
	d8 = d + 16
	d9 = iK - 1
d5:
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	qJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(iL)>>3)&28)+uint32(_consts[1])))
	iM = int32(1) << (uint(iL) % 32) & qJ
	iN = 0
	if iM == iN {
		goto d6
	}
	iO = 1
	if d9 != 0 {
		d8 = d8 + iO
		d9 = d9 - iO
		goto d5
	}
d6:
	iP = base.B2i32(iM != iN)
d7:
	if iP == 0 {
		goto d8
	}
	qN = *(*int32)(unsafe.Add(a, _consts[5]))
	l = qN
	q = 1
	goto f
d4:
	iP = 1
	goto d7
d8:
	ea = 0
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if qK&64 != 0 {
		b = ea
		goto a
	}
	qL = *(*int32)(unsafe.Add(a, uint32(d)))
	iQ = qL - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = iQ
	if iQ != 0 {
		b = ea
		goto a
	}
	Fn9438(m, d)
	a = m.M
	qM = m.ExcPending
	if qM != 0 {
		goto b
	}
	b = ea
	goto a
u:
	iT = *(*int32)(unsafe.Add(a, _consts[7]))
	iU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if iU == 0 {
		goto d9
	}
	ec = iU
ea:
	ed = *(*int32)(unsafe.Add(a, uint32(iT)+16))
	qY = *(*int32)(unsafe.Add(a, uint32(iT)+12))
	iV = *(*int32)(unsafe.Add(a, uint32(ed+(qY|ec)<<2)))
	if iV == -1 {
		goto eb
	}
	ee = iV + ed
	iW = *(*int32)(unsafe.Add(a, uint32(ee)+20))
	if iW == i {
		eg = ee
		goto aK
	}
	b5 = ee
	b6 = iW
ec:
	qZ = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	if qZ != ec {
		goto L
	}
	if b6 == 0 {
		goto L
	}
	iX = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	q0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if iX != q0 {
		goto L
	}
	q1 = Fn27942(m, b6+16, i+16, iX)
	a = m.M
	if q1 == 0 {
		eg = b5
		goto aK
	}
L:
	iY = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	if iY == -1 {
		goto ed
	}
	ef = iY + ed
	iZ = *(*int32)(unsafe.Add(a, uint32(ef)+20))
	if iZ != i {
		b5 = ef
		b6 = iZ
		goto ec
	}
	eg = ef
aK:
	b7 = eg
aL:
	if b7 == 0 {
		goto aM
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	q2 = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	if q2&12 != 8 {
		goto aM
	}
	eh = 0
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if q3&64 != 0 {
		l = b8
		q = eh
		goto f
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(i)))
	i0 = q4 - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = i0
	if i0 != 0 {
		l = b8
		q = eh
		goto f
	}
	Fn9438(m, i)
	a = m.M
	q5 = m.ExcPending
	if q5 != 0 {
		goto b
	}
	l = b8
	q = eh
	goto f
aM:
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if q6&32 != 0 {
		goto aN
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if i1 == 0 {
		goto ee
	}
	ei = d + 16
	ej = i1 - 1
ef:
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	q7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i2)>>3)&28)+uint32(_consts[1])))
	i3 = int32(1) << (uint(i2) % 32) & q7
	i4 = 0
	if i3 == i4 {
		goto eg
	}
	i5 = 1
	if ej != 0 {
		ei = ei + i5
		ej = ej - i5
		goto ef
	}
eg:
	i6 = base.B2i32(i3 != i4)
eh:
	if i6 != 0 {
		goto aN
	}
	q8 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if q8&64 != 0 {
		goto aO
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(i)))
	i7 = q9 - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = i7
	if i7 != 0 {
		goto aO
	}
	Fn9438(m, i)
	a = m.M
	ra = m.ExcPending
	if ra != 0 {
		goto b
	}
aO:
	ek = 0
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if rb&64 != 0 {
		b = ek
		goto a
	}
	rc = *(*int32)(unsafe.Add(a, uint32(d)))
	i8 = rc - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = i8
	if i8 != 0 {
		b = ek
		goto a
	}
	Fn9438(m, d)
	a = m.M
	rd = m.ExcPending
	if rd != 0 {
		goto b
	}
	b = ek
	goto a
d9:
	qW = Fn11765(m, i)
	a = m.M
	qX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ec = qX
	goto ea
eb:
	b7 = 0
	goto aL
ed:
	b7 = 0
	goto aL
aN:
	re = 25552652
	rf = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = rf + 1
	i9 = Fn10036(m, d, i, 0)
	a = m.M
	rg = m.ExcPending
	if rg != 0 {
		goto b
	}
	rh = 25552652
	ri = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = ri - 1
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if rj&64 != 0 {
		goto aP
	}
	rk = *(*int32)(unsafe.Add(a, uint32(i)))
	ja = rk - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ja
	if ja != 0 {
		goto aP
	}
	Fn9438(m, i)
	a = m.M
	rl = m.ExcPending
	if rl != 0 {
		goto b
	}
aP:
	rm = *(*int32)(unsafe.Add(a, _consts[8]))
	if rm != 0 {
		goto ei
	}
	if i9 != 0 {
		goto ej
	}
	aa = *(*int32)(unsafe.Add(a, _consts[9]))
	if aa == 0 {
		goto aQ
	}
	em = *(*int32)(unsafe.Add(a, _consts[10]))
	if aa == em {
		goto aQ
	}
	P = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	rq = *(*int32)(unsafe.Add(a, uint32(em)+12))
	if P != rq {
		goto aR
	}
	jc = 16
	en = 0
	if P == en {
		er = en
		goto aS
	}
	eo = aa + jc
	ep = em + jc
	jd = P
ek:
	je = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	if je == jf {
		goto el
	}
	er = je - jf
aS:
	if er != 0 {
		goto aR
	}
aQ:
	rr = *(*int32)(unsafe.Add(a, _consts[5]))
	l = rr
	q = 1
	goto f
ee:
	i6 = 1
	goto eh
ei:
	el = 0
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if rn&64 != 0 {
		b = el
		goto a
	}
	ro = *(*int32)(unsafe.Add(a, uint32(d)))
	jb = ro - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = jb
	if jb != 0 {
		b = el
		goto a
	}
	Fn9438(m, d)
	a = m.M
	rp = m.ExcPending
	if rp != 0 {
		goto b
	}
	b = el
	goto a
ej:
	l = i9
	q = 0
	goto f
aR:
	jh = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if jh&64 != 0 {
		goto em
	}
	aV = Fn9485(m, P&-8+24)
	a = m.M
	rs = m.ExcPending
	if rs != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aV))) = 94489280513
	ji = aV + 16
	if P != 0 {
		goto en
	}
eo:
	rt = 0
	*(*uint8)(unsafe.Add(a, uint32(P+ji))) = uint8(rt)
	jj = aV
	jk = 22
ep:
	if jk&64 != 0 {
		goto eq
	}
	jl = 262
er:
	*(*int32)(unsafe.Add(a, uint32(g)+200)) = jl
	ru = 25552652
	rv = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(g)+144)) = d
	rw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, _consts[2])) = rv + 1
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = jj
	if rw&64 != 0 {
		goto es
	}
	jm = 262
et:
	*(*int32)(unsafe.Add(a, uint32(g)+152)) = jm
	rx = Fn10029(m, 0, g+192, g+168, 1, g+144)
	a = m.M
	ry = m.ExcPending
	if ry != 0 {
		goto b
	}
	rz = 25552652
	rA = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = rA - 1
	Fn11796(m, g+168)
	a = m.M
	rB = m.ExcPending
	if rB != 0 {
		goto b
	}
	rC = *(*int32)(unsafe.Add(a, _consts[8]))
	if rC != 0 {
		goto eu
	}
	rH = 25552652
	rI = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = rI + 1
	es = Fn10037(m, d)
	a = m.M
	rJ = m.ExcPending
	if rJ != 0 {
		goto b
	}
	if es == 0 {
		goto ev
	}
	jo = es
ew:
	rN = 25552652
	rO = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = rO - 1
	Fn11796(m, g+192)
	a = m.M
	rP = m.ExcPending
	if rP != 0 {
		goto b
	}
	l = jo
	q = base.B2i32(es == 0)
	goto f
el:
	eq = 1
	jg = jd - eq
	if jg != 0 {
		eo = eo + eq
		ep = ep + eq
		jd = jg
		goto ek
	}
	er = en
	goto aS
em:
	jj = aa
	jk = jh
	goto ep
en:
	base.MemoryCopy(m, ji, aa+16, P)
	goto eo
eq:
	jl = 6
	goto er
es:
	jm = 6
	goto et
eu:
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if rD&64 != 0 {
		goto aT
	}
	rE = *(*int32)(unsafe.Add(a, uint32(d)))
	jn = rE - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = jn
	if jn != 0 {
		goto aT
	}
	Fn9438(m, d)
	a = m.M
	rF = m.ExcPending
	if rF != 0 {
		goto b
	}
aT:
	Fn11796(m, g+192)
	a = m.M
	rG = m.ExcPending
	if rG != 0 {
		goto b
	}
	b = 0
	goto a
ev:
	rK = *(*int32)(unsafe.Add(a, uint32(g)+192))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = rK
	Fn8924(m, 0, 2, 8593691, g+32)
	a = m.M
	rL = m.ExcPending
	if rL != 0 {
		goto b
	}
	rM = *(*int32)(unsafe.Add(a, _consts[5]))
	jo = rM
	goto ew
cS:
	rR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = rR
	aX = 0
	rS = Fn10001(m, aX, aX, 8895562, g+16)
	a = m.M
	rT = m.ExcPending
	if rT != 0 {
		goto b
	}
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if rU&64 != 0 {
		b = aX
		goto a
	}
	rV = *(*int32)(unsafe.Add(a, uint32(d)))
	jp = rV - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = jp
	if jp != 0 {
		b = aX
		goto a
	}
	Fn9438(m, d)
	a = m.M
	rW = m.ExcPending
	if rW != 0 {
		goto b
	}
	b = aX
	goto a
cT:
	rX = *(*int32)(unsafe.Add(a, uint32(l3)))
	rY = int32(*(*uint8)(unsafe.Add(a, uint32(rX)+28)))
	jq = 0
	rZ = m.G0
	A = rZ - 48
	m.G0 = A
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+2)))
	if ca == 45 {
		goto ex
	}
	jr = 2147483647
	if ca != 43 {
		cb = jr
		cc = b9 + 2
		goto aU
	}
	cb = jr
	cc = b9 + 3
aU:
	js = cc - 1
	jt = cc
ey:
	ju = 1
	et = jt + ju
	aY = js + ju
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if eu == 48 {
		js = aY
		jt = et
		goto ey
	}
	if uint32((eu-48)&255) <= 9 {
		goto ez
	}
	aZ = aY
	a0 = jq
eA:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aZ
	if 10 < aZ-et+1 {
		goto M
	}
	if et == aZ-9 {
		goto eB
	}
	if uint32(a0) <= uint32(cb) {
		goto aV
	}
M:
	jD = 0
	Fn8924(m, jD, 2, 8844784, jD)
	a = m.M
	r1 = m.ExcPending
	if r1 != 0 {
		goto b
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ca == 45 {
		goto eC
	}
	jE = 2147483647
eD:
	av = r2
	t = jE
eE:
	Q = 0
	if l2-av < 2 {
		s = Q
		goto h
	}
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if r3 != 58 {
		s = Q
		goto h
	}
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	if r4 != 123 {
		goto eF
	}
	a1 = av + 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = a1
	jG = l2 - a1
	jH = 0
	if base.B2i32(t < jG)&base.B2i32(jH <= t) == jH {
		goto eG
	}
	jI = a1 + t
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(jI))))
	if r6 != 125 {
		goto eH
	}
	if rY != 0 {
		goto eI
	}
	jL = *(*int32)(unsafe.Add(a, uint32(l)+268))
	if jL != 0 {
		goto eJ
	}
	sh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(A))) = sh
	Fn11863(m, 2, 8595366, A)
	a = m.M
	si = m.ExcPending
	if si != 0 {
		goto b
	}
	sj = *(*int32)(unsafe.Add(a, _consts[5]))
	if l != sj {
		s = Q
		goto h
	}
	sk = Fn9569(m, l0, l)
	a = m.M
	sl = m.ExcPending
	if sl != 0 {
		goto b
	}
eK:
	sm = *(*int32)(unsafe.Add(a, _consts[11]))
	if sm != 0 {
		s = 0
		goto h
	}
eL:
	jM = 1
	sq = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = sq + t + jM
	s = jM
h:
	m.G0 = A + 48
	jN = 0
	if base.B2i32(s == jN)|(q^1) == jN {
		goto eM
	}
eN:
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ss&64 != 0 {
		b = s
		goto a
	}
	st = *(*int32)(unsafe.Add(a, uint32(d)))
	jO = st - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = jO
	if jO != 0 {
		b = s
		goto a
	}
	Fn9438(m, d)
	a = m.M
	su = m.ExcPending
	if su != 0 {
		goto b
	}
	b = s
	goto a
ex:
	cb = -2147483648
	cc = b9 + 3
	goto aU
ez:
	jv = aY
	jw = eu
	jx = jq
eO:
	jy = 10
	jz = 255
	jA = 48
	jB = jx*jy + jw&jz - jA
	ev = jv + 1
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	if uint32((jC-jA)&jz) < uint32(jy) {
		jv = ev
		jw = jC
		jx = jB
		goto eO
	}
	aZ = ev
	a0 = jB
	goto eA
aV:
	if ca == 45 {
		goto eP
	}
	jF = a0
eQ:
	av = aZ
	t = jF
	goto eE
eB:
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if 50 < uint32(r0) {
		goto M
	}
	if uint32(cb) < uint32(a0) {
		goto M
	}
	goto aV
eC:
	jE = -2147483648
	goto eD
eP:
	jF = 0 - a0
	goto eQ
eF:
	*(*int32)(unsafe.Add(a, uint32(l1))) = av + 1
	s = Q
	goto h
eG:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = jG
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = t
	Fn11863(m, 2, 8461112, A+16)
	a = m.M
	r5 = m.ExcPending
	if r5 != 0 {
		goto b
	}
	s = Q
	goto h
eH:
	*(*int32)(unsafe.Add(a, uint32(l1))) = jI
	s = Q
	goto h
eJ:
	sn = m.T0[jL].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l, a1, t, l3)
	a = m.M
	so = m.ExcPending
	if so != 0 {
		goto b
	}
	sp = *(*int32)(unsafe.Add(a, _consts[11]))
	if sn|sp != 0 {
		s = Q
		goto h
	}
	goto eL
eI:
	aw = Fn9499(m, t, 1, 24)
	a = m.M
	r7 = m.ExcPending
	if r7 != 0 {
		goto b
	}
	if aw == 0 {
		s = Q
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aw))) = 94489280513
	jJ = aw + 16
	if t != 0 {
		goto eR
	}
eS:
	r8 = 0
	*(*uint8)(unsafe.Add(a, uint32(t+jJ))) = uint8(r8)
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = aw
	r9 = Fn9569(m, l0, l)
	a = m.M
	sa = m.ExcPending
	if sa != 0 {
		goto b
	}
	jK = *(*int32)(unsafe.Add(a, uint32(l0)))
	sb = *(*int32)(unsafe.Add(a, uint32(jK)+20))
	sc = *(*int32)(unsafe.Add(a, uint32(sb)+56))
	sd = m.T0[sc].(func(*base.Module, int32) int32)(m, jK)
	a = m.M
	se = m.ExcPending
	if se != 0 {
		goto b
	}
	sf = Fn11292(m, sd, 8894619, 33, A+32)
	a = m.M
	sg = m.ExcPending
	if sg != 0 {
		goto b
	}
	goto eK
eR:
	base.MemoryCopy(m, jJ, a1, t)
	goto eS
eM:
	Fn7593(m, l0, d)
	a = m.M
	sr = m.ExcPending
	if sr != 0 {
		goto b
	}
	goto eN
cU:
	cd = 0
	Fn11863(m, 2, 8997279, cd)
	a = m.M
	sv = m.ExcPending
	if sv != 0 {
		goto b
	}
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if sw&64 != 0 {
		b = cd
		goto a
	}
	sx = *(*int32)(unsafe.Add(a, uint32(d)))
	jP = sx - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = jP
	if jP != 0 {
		b = cd
		goto a
	}
	Fn9438(m, d)
	a = m.M
	sy = m.ExcPending
	if sy != 0 {
		goto b
	}
	b = cd
	goto a
eT:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = a5
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if sG != 58 {
		goto eU
	}
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+1)))
	if sK != 123 {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = a5 + 2
	j8 = 0
	if q == j8 {
		goto eW
	}
	eB = j8
eX:
	sP = *(*int32)(unsafe.Add(a, uint32(l)+264))
	if sP == 0 {
		goto aW
	}
	if eB != 0 {
		goto aW
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = sQ
	Fn11863(m, 2, 9268242, g)
	a = m.M
	sR = m.ExcPending
	if sR != 0 {
		goto b
	}
	eC = 0
	sS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if sS&64 != 0 {
		b = eC
		goto a
	}
	sT = *(*int32)(unsafe.Add(a, uint32(d)))
	j9 = sT - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j9
	if j9 != 0 {
		b = eC
		goto a
	}
	Fn9438(m, d)
	a = m.M
	sU = m.ExcPending
	if sU != 0 {
		goto b
	}
	b = eC
	goto a
cV:
	cf = aW + 3
	cg = -2147483648
	goto av
cX:
	jV = a3
	jW = a2
	jX = ex
eY:
	jY = 10
	jZ = 48
	j0 = jW*jY + jX - jZ
	ey = jV + 1
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(ey))))
	if uint32((j1-jZ)&255) < uint32(jY) {
		jV = ey
		jW = j0
		jX = j1
		goto eY
	}
	ch = ey
	a4 = j0
	goto cY
cZ:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ch
	goto c0
aw:
	if ce == 45 {
		goto eZ
	}
	j4 = a4
e0:
	u = j4
	goto c4
c1:
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if 50 < uint32(sz) {
		goto E
	}
	if uint32(cg) < uint32(a4) {
		goto E
	}
	goto aw
c2:
	j3 = -2147483648
	goto c3
eZ:
	j4 = 0 - a4
	goto e0
c5:
	sB = *(*int32)(unsafe.Add(a, uint32(g)+188))
	sC = base.I32_div_s(l2-sB, int32(2))
	if u <= sC {
		goto eT
	}
	goto c6
eU:
	ez = 0
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if sH&64 != 0 {
		b = ez
		goto a
	}
	sI = *(*int32)(unsafe.Add(a, uint32(d)))
	j6 = sI - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j6
	if j6 != 0 {
		b = ez
		goto a
	}
	Fn9438(m, d)
	a = m.M
	sJ = m.ExcPending
	if sJ != 0 {
		goto b
	}
	b = ez
	goto a
eV:
	*(*int32)(unsafe.Add(a, uint32(l1))) = a5 + 1
	eA = 0
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if sL&64 != 0 {
		b = eA
		goto a
	}
	sM = *(*int32)(unsafe.Add(a, uint32(d)))
	j7 = sM - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j7
	if j7 != 0 {
		b = eA
		goto a
	}
	Fn9438(m, d)
	a = m.M
	sN = m.ExcPending
	if sN != 0 {
		goto b
	}
	b = eA
	goto a
eW:
	sO = *(*int32)(unsafe.Add(a, uint32(l)+236))
	eB = base.B2i32(sO != 0)
	goto eX
aW:
	sV = Fn9569(m, l0, l)
	a = m.M
	sW = m.ExcPending
	if sW != 0 {
		goto b
	}
	if sV == -1 {
		goto e1
	}
	s0 = *(*int32)(unsafe.Add(a, _consts[11]))
	if s0 != 0 {
		goto e2
	}
	if q != 0 {
		goto e3
	}
e4:
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if s5&64 != 0 {
		goto aX
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(d)))
	kc = s6 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = kc
	if kc != 0 {
		goto aX
	}
	Fn9438(m, d)
	a = m.M
	s7 = m.ExcPending
	if s7 != 0 {
		goto b
	}
aX:
	R = 0
	s8 = m.G0
	h = s8 - 96
	m.G0 = h
	if eB != 0 {
		goto e5
	}
	kN = *(*int32)(unsafe.Add(a, uint32(l0)))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+16))
	tZ = *(*int32)(unsafe.Add(a, _consts[5]))
	if kO != tZ {
		goto e6
	}
	e5 = kN
	e6 = R
e7:
	t8 = *(*int32)(unsafe.Add(a, uint32(e5)+20))
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)+56))
	f = m.T0[t9].(func(*base.Module, int32) int32)(m, e5)
	a = m.M
	ua = m.ExcPending
	if ua != 0 {
		goto b
	}
	kW = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if 33554432-kW <= u {
		z = R
		goto g
	}
	ub = *(*int32)(unsafe.Add(a, uint32(f)+8))
	kX = int32(uint32(ub&4) >> 2)
	kY = 0
	uc = m.G0
	v = uc - 48
	m.G0 = v
	p = kW + u
	if p == kY {
		U = kY
		goto i
	}
	ud = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ud&8 != 0 {
		goto e8
	}
	if kX != 0 {
		goto e9
	}
	up = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if uint32(p) <= uint32(up) {
		goto e
	}
	uq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	k4 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if 9 <= uint32(p) {
		goto fa
	}
	bb = 8
fb:
	k5 = bb << 5
	ur = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ur&128 != 0 {
		goto fc
	}
	uu = Fn9497(m, k5)
	a = m.M
	uv = m.ExcPending
	if uv != 0 {
		goto b
	}
	e8 = uu
fd:
	if e8 == 0 {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = bb
	k6 = e8 + bb<<3
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k6
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0 - bb<<1
	uw = *(*int32)(unsafe.Add(a, uint32(f)+20))
	k7 = uw * 24
	if k7 != 0 {
		goto ff
	}
fg:
	k8 = k4 + uq<<2
	ux = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ux&128 != 0 {
		goto fh
	}
	Fn9438(m, k8)
	a = m.M
	uy = m.ExcPending
	if uy != 0 {
		goto b
	}
fi:
	e9 = 0
	uz = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if uz == e9 {
		goto fj
	}
	uK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ln = uK << 2
	lo = 0 - ln
	if lo != 0 {
		goto fk
	}
fl:
	bc = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+20))
	uM = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if bd == uM {
		goto fm
	}
	uT = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+8)))
	if uT == 0 {
		goto fn
	}
	cy = 0
	lu = e9
fo:
	fc = cy + bc
	uU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	uV = *(*int32)(unsafe.Add(a, uint32(fc+16)))
	lv = (uU | uV) << 2
	uW = *(*int32)(unsafe.Add(a, uint32(f)+16))
	uX = *(*int32)(unsafe.Add(a, uint32(lv+uW)))
	*(*int32)(unsafe.Add(a, uint32(fc+12))) = uX
	uY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(uY+lv))) = cy
	fd = lu + 1
	fe = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(fe) <= uint32(fd) {
		goto fp
	}
	lw = cy + 24
	uZ = int32(*(*uint8)(unsafe.Add(a, uint32(fc+32))))
	if uZ != 0 {
		cy = lw
		lu = fd
		goto fo
	}
	w = fe
	C = fd
	be = lw + bc
fq:
	u0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if u0 == 0 {
		goto fr
	}
	lF = *(*int32)(unsafe.Add(a, _consts[12]))
	if lF == 0 {
		fo = w
		goto aY
	}
	bf = *(*int32)(unsafe.Add(a, _consts[13]))
	fi = 12
	lG = lF * fi
	lH = lG - fi
	u7 = base.I32_div_u_s(lH, fi)
	if u7&1 == 0 {
		goto fs
	}
	lL = bf
	fk = w
ft:
	if uint32(lH) < 12 {
		fo = fk
		goto aY
	}
	aB = lL
	bg = fk
fu:
	u9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if f == u9 {
		goto fv
	}
	bh = bg
fw:
	va = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	if f == va {
		goto fx
	}
	fn = bh
fy:
	lQ = aB + 24
	if lQ != bf+lG {
		aB = lQ
		bg = fn
		goto fu
	}
	fo = fn
aY:
	lR = C + 1
	if uint32(w) <= uint32(lR) {
		bo = C
		goto N
	}
	T = be
	lS = w
	bi = lR
	bj = fo
	G = C
	aC = be
fz:
	lT = *(*int32)(unsafe.Add(a, uint32(aC)+32))
	if lT != 0 {
		goto fA
	}
	mh = T
	fx = lS
	mi = bj
	fy = G
fB:
	mj = bi + 1
	if uint32(mj) < uint32(fx) {
		T = mh
		lS = fx
		bi = mj
		bj = mi
		G = fy
		aC = aC + 24
		goto fz
	}
	bo = fy
N:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bo
	cD = bo
fC:
	vs = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if vs == 0 {
		goto e
	}
	mk = *(*int32)(unsafe.Add(a, _consts[12]))
	if mk == 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, _consts[13]))
	fz = 12
	ml = mk * fz
	mm = ml - fz
	vt = base.I32_div_u_s(mm, fz)
	if vt&1 == 0 {
		goto fD
	}
	mn = aG
fE:
	if uint32(mm) < 12 {
		goto e
	}
	aH = mn
fF:
	vw = *(*int32)(unsafe.Add(a, uint32(aH)))
	if vw != f {
		goto aZ
	}
	mo = aH + 4
	vx = *(*int32)(unsafe.Add(a, uint32(mo)))
	if vx != bd {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(mo))) = cD
aZ:
	vy = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	if vy != f {
		goto a0
	}
	mp = aH + 16
	vz = *(*int32)(unsafe.Add(a, uint32(mp)))
	if vz != bd {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(mp))) = cD
a0:
	mq = aH + 24
	if mq != ml+aG {
		aH = mq
		goto fF
	}
e:
	U = 0
i:
	m.G0 = v + 48
	if U == -1 {
		z = R
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	cE = *(*int32)(unsafe.Add(a, uint32(l3)))
	fA = *(*int32)(unsafe.Add(a, uint32(cE)+20))
	fB = *(*int32)(unsafe.Add(a, uint32(cE)+24))
	if fB <= 0 {
		goto a1
	}
	if fA < fB {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = fB
	Fn8924(m, 0, 2, 8751574, h+48)
	a = m.M
	vD = m.ExcPending
	if vD != 0 {
		goto b
	}
O:
	if e6 == 0 {
		z = R
		goto g
	}
	xA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if xA == 10 {
		goto fG
	}
	nj = l0
fH:
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	xC = *(*int32)(unsafe.Add(a, uint32(nk)+4))
	*(*int32)(unsafe.Add(a, uint32(nk)+4)) = xC | 256
	z = R
g:
	m.G0 = h + 96
	b = z
	goto a
e1:
	eD = 0
	sX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if sX&64 != 0 {
		b = eD
		goto a
	}
	sY = *(*int32)(unsafe.Add(a, uint32(d)))
	ka = sY - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ka
	if ka != 0 {
		b = eD
		goto a
	}
	Fn9438(m, d)
	a = m.M
	sZ = m.ExcPending
	if sZ != 0 {
		goto b
	}
	b = eD
	goto a
e2:
	eE = 0
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if s1&64 != 0 {
		b = eE
		goto a
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(d)))
	kb = s2 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = kb
	if kb != 0 {
		b = eE
		goto a
	}
	Fn9438(m, d)
	a = m.M
	s3 = m.ExcPending
	if s3 != 0 {
		goto b
	}
	b = eE
	goto a
e3:
	Fn7593(m, l0, d)
	a = m.M
	s4 = m.ExcPending
	if s4 != 0 {
		goto b
	}
	goto e4
e5:
	if 33554431 < uint32(u) {
		z = R
		goto g
	}
	ab = Fn11257(m, u)
	a = m.M
	s9 = m.ExcPending
	if s9 != 0 {
		goto b
	}
	if ab == 0 {
		z = R
		goto g
	}
	ta = Fn11261(m, ab, 0, 1)
	a = m.M
	tb = m.ExcPending
	if tb != 0 {
		goto b
	}
	if ta == -1 {
		goto fI
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l3)))
	eF = *(*int32)(unsafe.Add(a, uint32(ci)+20))
	eG = *(*int32)(unsafe.Add(a, uint32(ci)+24))
	if eG <= 0 {
		goto a2
	}
	if eF < eG {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eG
	Fn8924(m, 0, 2, 8751574, h)
	a = m.M
	td = m.ExcPending
	if td != 0 {
		goto b
	}
P:
	tP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if tP == 10 {
		goto fJ
	}
	kz = l0
fK:
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	tR = *(*int32)(unsafe.Add(a, uint32(kA)+4))
	*(*int32)(unsafe.Add(a, uint32(kA)+4)) = tR | 256
	tS = *(*int32)(unsafe.Add(a, uint32(l3)))
	eT = *(*int32)(unsafe.Add(a, uint32(tS)+8))
	if eT != 0 {
		goto fL
	}
fM:
	a9 = Fn9477(m, 4088)
	a = m.M
	tT = m.ExcPending
	if tT != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(a9))) = 0
	co = *(*int32)(unsafe.Add(a, uint32(l3)))
	tU = *(*int32)(unsafe.Add(a, uint32(co)+4))
	if tU == 0 {
		goto fN
	}
	tV = *(*int32)(unsafe.Add(a, uint32(co)+8))
	*(*int32)(unsafe.Add(a, uint32(tV)+4)) = a9
fO:
	*(*int32)(unsafe.Add(a, uint32(co)+8)) = a9
	cp = 0
	cq = a9
fP:
	eU = cq + 8
	kC = cp
fQ:
	kD = 4
	kE = 0
	*(*int32)(unsafe.Add(a, uint32(eU+kC<<(uint(kD)%32))+8)) = kE
	eV = *(*int32)(unsafe.Add(a, uint32(cq)))
	kF = eV + 1
	*(*int32)(unsafe.Add(a, uint32(cq))) = kF
	*(*int32)(unsafe.Add(a, uint32(eU+eV<<(uint(kD)%32))+12)) = kE
	if eV < cp {
		kC = kF
		goto fQ
	}
	kG = eU + cp<<4
	*(*int32)(unsafe.Add(a, uint32(kG)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(kG))) = ab
	z = 0
	goto g
fI:
	Fn9438(m, ab)
	a = m.M
	tc = m.ExcPending
	if tc != 0 {
		goto b
	}
	z = R
	goto g
a3:
	kH = ba + 8
	kI = cr
fR:
	kJ = 4
	kK = 0
	*(*int32)(unsafe.Add(a, uint32(kH+kI<<(uint(kJ)%32))+8)) = kK
	eW = *(*int32)(unsafe.Add(a, uint32(ba)))
	kL = eW + 1
	*(*int32)(unsafe.Add(a, uint32(ba))) = kL
	*(*int32)(unsafe.Add(a, uint32(kH+eW<<(uint(kJ)%32))+12)) = kK
	if eW <= cr {
		kI = kL
		goto fR
	}
	eX = *(*int32)(unsafe.Add(a, uint32(cm)))
	tX = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	eY = ba + cr<<4
	kM = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	*(*int32)(unsafe.Add(a, uint32(eY+16))) = kM
	*(*int32)(unsafe.Add(a, uint32(eY+12))) = tX
	cs = eY + 8
	*(*int32)(unsafe.Add(a, uint32(cs))) = eX
	if kM&65280 != 0 {
		goto fS
	}
fT:
	*(*int32)(unsafe.Add(a, uint32(cs)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(cs)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(cs)+12)) = 2
	z = 1
	goto g
a4:
	*(*int32)(unsafe.Add(a, uint32(cn)+8)) = a8
	cr = 0
	ba = a8
	goto a3
fU:
	tW = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	*(*int32)(unsafe.Add(a, uint32(tW)+4)) = a8
	goto a4
a2:
	*(*int32)(unsafe.Add(a, uint32(ci)+20)) = eF + 1
	if u != 0 {
		goto fV
	}
	eQ = ci
	kw = eF
fW:
	*(*int32)(unsafe.Add(a, uint32(eQ)+20)) = kw
	eR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(eR) {
		goto P
	}
	tJ = int32(*(*uint8)(unsafe.Add(a, uint32(eR))))
	if tJ != 125 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = eR + 1
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if tK == 10 {
		goto fX
	}
	cm = l0
fY:
	eS = *(*int32)(unsafe.Add(a, uint32(eQ)+8))
	if eS != 0 {
		goto fZ
	}
f0:
	a8 = Fn9477(m, 4088)
	a = m.M
	tM = m.ExcPending
	if tM != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(a8))) = 0
	cn = *(*int32)(unsafe.Add(a, uint32(l3)))
	tN = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	if tN != 0 {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = a8
	goto a4
j:
	ky = *(*int32)(unsafe.Add(a, uint32(l3)))
	tO = *(*int32)(unsafe.Add(a, uint32(ky)+20))
	*(*int32)(unsafe.Add(a, uint32(ky)+20)) = tO - 1
	goto P
fV:
	eH = u + 1
f1:
	kd = 0
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = kd
	te = Fn8019(m, h+80, l1, l2, kd)
	a = m.M
	tf = m.ExcPending
	if tf != 0 {
		goto b
	}
	if te == 0 {
		goto f2
	}
	th = int32(*(*uint8)(unsafe.Add(a, uint32(h)+88)))
	switch th - 4 {
	case 0:
		goto f3
	default:
	case 2:
		goto f4
	}
	Fn11796(m, h+80)
	a = m.M
	ty = m.ExcPending
	if ty != 0 {
		goto b
	}
	goto j
f5:
	kv = *(*int32)(unsafe.Add(a, uint32(l3)))
	tI = *(*int32)(unsafe.Add(a, uint32(kv)+20))
	eQ = kv
	kw = tI - 1
	goto fW
f2:
	Fn11796(m, h+80)
	a = m.M
	tg = m.ExcPending
	if tg != 0 {
		goto b
	}
	goto j
o:
	tD = Fn8019(m, a7, l1, l2, l3)
	a = m.M
	tE = m.ExcPending
	if tE != 0 {
		goto b
	}
	if tD == 0 {
		goto j
	}
	if eH != 2 {
		goto f6
	}
	tG = *(*int32)(unsafe.Add(a, _consts[11]))
	if tG == 0 {
		goto a5
	}
	goto j
v:
	tz = *(*int32)(unsafe.Add(a, uint32(h)+56))
	a6 = Fn11304(m, ab, tz)
	a = m.M
	tA = m.ExcPending
	if tA != 0 {
		goto b
	}
	tB = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if tB == 1 {
		a7 = a6
		goto o
	}
	Fn8022(m, l3, a6)
	a = m.M
	tC = m.ExcPending
	if tC != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = 1
	a7 = a6
	goto o
f4:
	ac = *(*int32)(unsafe.Add(a, uint32(h)+80))
	eI = int32(*(*int8)(unsafe.Add(a, uint32(ac)+16)))
	if 57 < eI {
		cl = ac
		goto Q
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if eI <= 47 {
		goto f7
	}
f8:
	eJ = ac + 16
	eK = h + 56
	ax = 0
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	eL = base.B2i32(ke == 45)
	kf = eJ + eL
	eM = int32(*(*int8)(unsafe.Add(a, uint32(kf))))
	if base.B2i32(eM == 48)&base.B2i32(2 <= uint32(cj)) != 0 {
		ad = ax
		goto k
	}
	kg = cj - eL
	if 10 < kg {
		ad = ax
		goto k
	}
	if base.B2i32(kg == 10)&base.B2i32(51 <= eM) != 0 {
		ad = ax
		goto k
	}
	eN = eM - 48
	*(*int32)(unsafe.Add(a, uint32(eK))) = eN
	if ke == 45 {
		goto f9
	}
	kh = 1
ga:
	if cj != kh {
		goto gb
	}
	ck = eN
gc:
	tl = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	if tl == 45 {
		goto gd
	}
	if ck < 0 {
		ad = ax
		goto k
	}
ge:
	ad = 1
k:
	if ad != 0 {
		goto gf
	}
	tm = *(*int32)(unsafe.Add(a, uint32(h)+80))
	cl = tm
Q:
	ay = Fn11289(m, ab, cl)
	a = m.M
	tn = m.ExcPending
	if tn != 0 {
		goto b
	}
	to = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if to != 1 {
		goto gg
	}
gh:
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+89)))
	if tq == 0 {
		a7 = ay
		goto o
	}
	kn = *(*int32)(unsafe.Add(a, uint32(h)+80))
	tr = *(*int32)(unsafe.Add(a, uint32(kn)))
	ko = tr - 1
	*(*int32)(unsafe.Add(a, uint32(kn))) = ko
	if ko != 0 {
		a7 = ay
		goto o
	}
	ts = *(*int32)(unsafe.Add(a, uint32(h)+80))
	Fn9438(m, ts)
	a = m.M
	tt = m.ExcPending
	if tt != 0 {
		goto b
	}
	a7 = ay
	goto o
f3:
	ti = *(*int32)(unsafe.Add(a, uint32(h)+80))
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = ti
	goto v
gf:
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(h)+89)))
	if tu == 0 {
		goto v
	}
	kp = *(*int32)(unsafe.Add(a, uint32(h)+80))
	tv = *(*int32)(unsafe.Add(a, uint32(kp)))
	kq = tv - 1
	*(*int32)(unsafe.Add(a, uint32(kp))) = kq
	if kq != 0 {
		goto v
	}
	tw = *(*int32)(unsafe.Add(a, uint32(h)+80))
	Fn9438(m, tw)
	a = m.M
	tx = m.ExcPending
	if tx != 0 {
		goto b
	}
	goto v
f7:
	if eI != 45 {
		cl = ac
		goto Q
	}
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+17)))
	if uint32((tj-58)&255) < 246 {
		cl = ac
		goto Q
	}
	goto f8
f9:
	kh = 2
	goto ga
gb:
	ki = eL ^ -1 + cj
	kj = eN
	eO = kf + 1
gi:
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	kk = (tk - 48) & 255
	if 9 < uint32(kk) {
		ad = ax
		goto k
	}
	eP = kj*10 + kk
	*(*int32)(unsafe.Add(a, uint32(eK))) = eP
	kl = 1
	km = ki - kl
	if km != 0 {
		ki = km
		kj = eP
		eO = eO + kl
		goto gi
	}
	ck = eP
	goto gc
gd:
	if ck-1 < 0 {
		ad = ax
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = 0 - ck
	goto ge
gg:
	Fn8022(m, l3, ay)
	a = m.M
	tp = m.ExcPending
	if tp != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = 1
	goto gh
a5:
	goto f5
a6:
	tH = *(*int32)(unsafe.Add(a, _consts[11]))
	if tH != 0 {
		goto j
	}
	kt = 1
	ku = eH - kt
	if uint32(kt) < uint32(ku) {
		eH = ku
		goto f1
	}
	goto a5
f6:
	tF = *(*int32)(unsafe.Add(a, uint32(l1)))
	kr = tF - 1
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(kr))))
	if ks == 59 {
		goto a6
	}
	if ks == 125 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = kr
	goto j
fX:
	tL = *(*int32)(unsafe.Add(a, uint32(l0)))
	cm = tL + 8
	goto fY
fZ:
	kx = *(*int32)(unsafe.Add(a, uint32(eS)))
	if kx < 254 {
		cr = kx
		ba = eS
		goto a3
	}
	goto f0
fJ:
	tQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	kz = tQ + 8
	goto fK
fL:
	kB = *(*int32)(unsafe.Add(a, uint32(eT)))
	if kB < 255 {
		cp = kB
		cq = eT
		goto fP
	}
	goto fM
fN:
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = a9
	goto fO
fS:
	tY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = tY + 1
	goto fT
e6:
	kP = kO + 44
	t0 = *(*int32)(unsafe.Add(a, _consts[14]))
	ae = *(*int32)(unsafe.Add(a, uint32(t0)+272))
	kQ = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if kQ == 0 {
		goto gj
	}
	eZ = kQ
gk:
	e0 = *(*int32)(unsafe.Add(a, uint32(kP)+16))
	t3 = *(*int32)(unsafe.Add(a, uint32(kP)+12))
	kR = *(*int32)(unsafe.Add(a, uint32(e0+(t3|eZ)<<2)))
	if kR == -1 {
		goto gl
	}
	e1 = kR + e0
	kS = *(*int32)(unsafe.Add(a, uint32(e1)+20))
	if kS == ae {
		e3 = e1
		goto a7
	}
	ct = e1
	cu = kS
gm:
	t4 = *(*int32)(unsafe.Add(a, uint32(ct)+16))
	if t4 != eZ {
		goto R
	}
	if cu == 0 {
		goto R
	}
	kT = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	t5 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if kT != t5 {
		goto R
	}
	t6 = Fn27942(m, cu+16, ae+16, kT)
	a = m.M
	if t6 == 0 {
		e3 = ct
		goto a7
	}
R:
	kU = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	if kU == -1 {
		goto gn
	}
	e2 = kU + e0
	kV = *(*int32)(unsafe.Add(a, uint32(e2)+20))
	if kV != ae {
		ct = e2
		cu = kV
		goto gm
	}
	e3 = e2
a7:
	e4 = e3
a8:
	t7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	e5 = t7
	e6 = base.B2i32(e4 != 0)
	goto e7
gj:
	t1 = Fn11765(m, ae)
	a = m.M
	t2 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	eZ = t2
	goto gk
gl:
	e4 = 0
	goto a8
gn:
	e4 = 0
	goto a8
gp:
	*(*int64)(unsafe.Add(a, uint32(v)+20)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = p
	Fn9433(m, 1, 9228268, v+16)
	a = m.M
	vC = m.ExcPending
	if vC != 0 {
		goto b
	}
	U = -1
	goto i
gq:
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(v))) = p
	Fn9433(m, 1, 9228268, v)
	a = m.M
	vB = m.ExcPending
	if vB != 0 {
		goto b
	}
	U = -1
	goto i
gr:
	*(*int64)(unsafe.Add(a, uint32(v)+36)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = p
	Fn9433(m, 1, 9228268, v+32)
	a = m.M
	vA = m.ExcPending
	if vA != 0 {
		goto b
	}
	U = -1
	goto i
e8:
	ue = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if uint32(ue) < uint32(p) {
		goto gs
	}
gt:
	uf = Fn11261(m, f, kX, 1)
	a = m.M
	ug = m.ExcPending
	if ug != 0 {
		goto b
	}
	if uf != -1 {
		goto e
	}
	U = -1
	goto i
gs:
	if 9 <= uint32(p) {
		goto gu
	}
	kZ = 8
gv:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = kZ
	goto gt
gu:
	if 33554432 < uint32(p) {
		goto gr
	}
	kZ = int32(2) << (uint(base.I32_clz(p-1)^31) % 32)
	goto gv
e9:
	uh = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if uint32(p) <= uint32(uh) {
		goto e
	}
	if 9 <= uint32(p) {
		goto gw
	}
	cv = 8
gx:
	k0 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	k1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ui = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ui&128 != 0 {
		goto gy
	}
	k2 = k0 << 2
	k3 = 4
	ul = *(*int32)(unsafe.Add(a, uint32(f)+20))
	um = Fn9501(m, k1+k2, cv<<(uint(k3)%32)|8, ul<<(uint(k3)%32)-k2)
	a = m.M
	un = m.ExcPending
	if un != 0 {
		goto b
	}
	e7 = um
gz:
	if e7 == 0 {
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = cv
	uo = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e7 - uo<<2
	goto e
gw:
	if 33554432 < uint32(p) {
		goto gq
	}
	cv = int32(2) << (uint(base.I32_clz(p-1)^31) % 32)
	goto gx
gy:
	uj = Fn9492(m, k1+k0<<2, cv<<4|8)
	a = m.M
	uk = m.ExcPending
	if uk != 0 {
		goto b
	}
	e7 = uj
	goto gz
gA:
	U = -1
	goto i
fa:
	if 33554432 < uint32(p) {
		goto gp
	}
	bb = int32(2) << (uint(base.I32_clz(p-1)^31) % 32)
	goto fb
fc:
	us = Fn9436(m, k5)
	a = m.M
	ut = m.ExcPending
	if ut != 0 {
		goto b
	}
	e8 = us
	goto fd
fe:
	U = -1
	goto i
ff:
	base.MemoryCopy(m, k6, k4, k7)
	goto fg
fh:
	Fn27978(m, k8)
	a = m.M
	goto fi
fj:
	uA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if uA&8 != 0 {
		goto e
	}
	k9 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = k9
	uB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	la = uB << 2
	lb = k9 - la
	if lb != 0 {
		goto gB
	}
gC:
	lc = 0
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = lc
	uD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if uD == lc {
		goto e
	}
	ld = *(*int32)(unsafe.Add(a, _consts[12]))
	if ld == 0 {
		goto e
	}
	fa = *(*int32)(unsafe.Add(a, _consts[13]))
	fb = 12
	le = ld * fb
	lf = le - fb
	uE = base.I32_div_u_s(lf, fb)
	lg = (uE + 1) & 3
	if lg != 0 {
		goto gD
	}
	ll = fa
gE:
	if uint32(lf) < 36 {
		goto e
	}
	B = ll
gF:
	uG = *(*int32)(unsafe.Add(a, uint32(B)))
	if f == uG {
		goto gG
	}
gH:
	uH = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if f == uH {
		goto gI
	}
gJ:
	uI = *(*int32)(unsafe.Add(a, uint32(B+24)))
	if f == uI {
		goto gK
	}
gL:
	uJ = *(*int32)(unsafe.Add(a, uint32(B+36)))
	if f == uJ {
		goto gM
	}
gN:
	lm = B + 48
	if lm != le+fa {
		B = lm
		goto gF
	}
	goto e
gB:
	uC = *(*int32)(unsafe.Add(a, uint32(f)+16))
	base.MemoryFill(m, uC+la, int32(255), lb)
	goto gC
gD:
	cw = fa
	lh = lg * 12
gO:
	uF = *(*int32)(unsafe.Add(a, uint32(cw)))
	if f == uF {
		goto gP
	}
gQ:
	li = 12
	lj = cw + li
	lk = lh - li
	if lk != 0 {
		cw = lj
		lh = lk
		goto gO
	}
	ll = lj
	goto gE
gP:
	*(*int32)(unsafe.Add(a, uint32(cw+4))) = 0
	goto gQ
gG:
	*(*int32)(unsafe.Add(a, uint32(B+4))) = 0
	goto gH
gI:
	*(*int32)(unsafe.Add(a, uint32(B+16))) = 0
	goto gJ
gK:
	*(*int32)(unsafe.Add(a, uint32(B+28))) = 0
	goto gL
gM:
	*(*int32)(unsafe.Add(a, uint32(B+40))) = 0
	goto gN
fk:
	uL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	base.MemoryFill(m, uL+ln, int32(255), lo)
	goto fl
fm:
	lp = 0
	cx = lp
	lq = lp
gR:
	lr = cx + bc
	uN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	uO = *(*int32)(unsafe.Add(a, uint32(lr+16)))
	ls = (uN | uO) << 2
	uP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	uQ = *(*int32)(unsafe.Add(a, uint32(ls+uP)))
	*(*int32)(unsafe.Add(a, uint32(lr+12))) = uQ
	uR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(uR+ls))) = cx
	lt = lq + 1
	uS = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(lt) < uint32(uS) {
		cx = cx + 24
		lq = lt
		goto gR
	}
	goto e
fp:
	cD = fe
	goto fC
fn:
	w = bd
	C = e9
	be = bc
	goto fq
fr:
	lx = C + 1
	if uint32(w) <= uint32(lx) {
		bo = C
		goto N
	}
	az = be + 24
	ly = w
	ff = lx
	aA = C
	S = be
gS:
	lz = *(*int32)(unsafe.Add(a, uint32(az+8)))
	if lz != 0 {
		goto gT
	}
	fg = ly
	fh = aA
	lD = S
gU:
	lE = ff + 1
	if uint32(lE) < uint32(fg) {
		az = az + 24
		ly = fg
		ff = lE
		aA = fh
		S = lD
		goto gS
	}
	bo = fh
	goto N
gT:
	zU = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = lz
	*(*int64)(unsafe.Add(a, uint32(S))) = zU
	lA = *(*int32)(unsafe.Add(a, uint32(az+16)))
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = lA
	u1 = *(*int32)(unsafe.Add(a, uint32(az+20)))
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = u1
	u2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	lB = (lA | u2) << 2
	u3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	u4 = *(*int32)(unsafe.Add(a, uint32(lB+u3)))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = u4
	u5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(u5+lB))) = aA * 24
	lC = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if uint32(lC) <= uint32(aA) {
		goto a9
	}
	if uint32(ff) < uint32(lC) {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aA
a9:
	u6 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	fg = u6
	fh = aA + 1
	lD = S + 24
	goto gU
fs:
	u8 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if f == u8 {
		goto gV
	}
	lK = w
gW:
	lL = bf + 12
	fk = lK
	goto ft
gV:
	fj = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if uint32(fj) < uint32(w) {
		goto gX
	}
	lI = w
gY:
	if uint32(C) < uint32(fj) {
		goto gZ
	}
	lJ = w
g0:
	lK = lJ
	goto gW
gX:
	lI = fj
	goto gY
gZ:
	lJ = lI
	goto g0
fv:
	fl = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	if uint32(fl) < uint32(bg) {
		goto g1
	}
	lM = bg
g2:
	if uint32(C) < uint32(fl) {
		goto g3
	}
	lN = bg
g4:
	bh = lN
	goto fw
g1:
	lM = fl
	goto g2
g3:
	lN = lM
	goto g4
fx:
	fm = *(*int32)(unsafe.Add(a, uint32(aB+16)))
	if uint32(fm) < uint32(bh) {
		goto g5
	}
	lO = bh
g6:
	if uint32(C) < uint32(fm) {
		goto g7
	}
	lP = bh
g8:
	fn = lP
	goto fy
g5:
	lO = fm
	goto g6
g7:
	lP = lO
	goto g8
fA:
	zV = *(*int64)(unsafe.Add(a, uint32(aC)+24))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = lT
	*(*int64)(unsafe.Add(a, uint32(T))) = zV
	lU = *(*int32)(unsafe.Add(a, uint32(aC)+40))
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = lU
	vb = *(*int32)(unsafe.Add(a, uint32(aC)+44))
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = vb
	vc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	lV = (lU | vc) << 2
	vd = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ve = *(*int32)(unsafe.Add(a, uint32(lV+vd)))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ve
	vf = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(vf+lV))) = G * 24
	lW = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if uint32(lW) <= uint32(G) {
		goto ba
	}
	if uint32(bi) < uint32(lW) {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = G
ba:
	if uint32(bi) < uint32(bj) {
		goto g9
	}
	H = *(*int32)(unsafe.Add(a, _consts[13]))
	cz = 12
	bk = H + cz
	fp = *(*int32)(unsafe.Add(a, _consts[12]))
	lX = fp * cz
	lY = H + lX
	fq = lX - cz
	vh = base.I32_div_u_s(fq, cz)
	lZ = vh & 1
	bl = bj
ha:
	vi = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if vi == 0 {
		goto bb
	}
	if fp == 0 {
		goto hb
	}
	if lZ != 0 {
		cA = H
		goto S
	}
	vj = *(*int32)(unsafe.Add(a, uint32(H)))
	if vj != f {
		cA = bk
		goto S
	}
	vk = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if vk != bl {
		cA = bk
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = G
	cA = bk
S:
	if uint32(fq) < 12 {
		goto bb
	}
	aD = cA
hc:
	vl = *(*int32)(unsafe.Add(a, uint32(aD)))
	if vl != f {
		goto bc
	}
	l4 = aD + 4
	vm = *(*int32)(unsafe.Add(a, uint32(l4)))
	if vm != bl {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = G
bc:
	vn = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	if vn != f {
		goto bd
	}
	l5 = aD + 16
	vo = *(*int32)(unsafe.Add(a, uint32(l5)))
	if vo != bl {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = G
bd:
	l6 = aD + 24
	if l6 != lY {
		aD = l6
		goto hc
	}
bb:
	I = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if fp == 0 {
		goto hd
	}
	fr = bl + 1
	if lZ != 0 {
		ft = H
		cB = I
		goto be
	}
	vp = *(*int32)(unsafe.Add(a, uint32(H)))
	if vp != f {
		ft = bk
		cB = I
		goto be
	}
	fs = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if uint32(fs) < uint32(I) {
		goto he
	}
	l7 = I
hf:
	if uint32(fs) < uint32(fr) {
		goto hg
	}
	l8 = l7
hh:
	ft = bk
	cB = l8
be:
	if uint32(fq) < 12 {
		cC = I
		aF = cB
		goto T
	}
	bm = cB
	aE = ft
hi:
	vq = *(*int32)(unsafe.Add(a, uint32(aE)))
	if f == vq {
		goto hj
	}
	bn = bm
hk:
	vr = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	if f == vr {
		goto hl
	}
	fw = bn
hm:
	md = aE + 24
	if md != lY {
		bm = fw
		aE = md
		goto hi
	}
	cC = I
	aF = fw
T:
	if uint32(aF) <= uint32(bi) {
		bl = aF
		goto ha
	}
	mf = cC
	mg = aF
hn:
	mh = T + 24
	fx = mf
	mi = mg
	fy = G + 1
	goto fB
g9:
	vg = *(*int32)(unsafe.Add(a, uint32(f)+20))
	mf = vg
	mg = bj
	goto hn
hb:
	me = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cC = me
	aF = me
	goto T
hd:
	cC = I
	aF = I
	goto T
he:
	l7 = fs
	goto hf
hg:
	l8 = I
	goto hh
hj:
	fu = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	if uint32(fu) < uint32(bm) {
		goto ho
	}
	l9 = bm
hp:
	if uint32(fu) < uint32(fr) {
		goto hq
	}
	ma = l9
hr:
	bn = ma
	goto hk
ho:
	l9 = fu
	goto hp
hq:
	ma = bm
	goto hr
hl:
	fv = *(*int32)(unsafe.Add(a, uint32(aE+16)))
	if uint32(fv) < uint32(bn) {
		goto hs
	}
	mb = bn
ht:
	if uint32(fv) < uint32(fr) {
		goto hu
	}
	mc = mb
hv:
	fw = mc
	goto hm
hs:
	mb = fv
	goto ht
hu:
	mc = bn
	goto hv
fD:
	vu = *(*int32)(unsafe.Add(a, uint32(aG)))
	if vu != f {
		goto bf
	}
	vv = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if vv != bd {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = cD
bf:
	mn = aG + 12
	goto fE
bg:
	fT = cQ + 8
	nl = cP
hw:
	nm = 4
	nn = 0
	*(*int32)(unsafe.Add(a, uint32(fT+nl<<(uint(nm)%32))+8)) = nn
	fU = *(*int32)(unsafe.Add(a, uint32(cQ)))
	no = fU + 1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = no
	*(*int32)(unsafe.Add(a, uint32(fT+fU<<(uint(nm)%32))+12)) = nn
	if fU < cP {
		nl = no
		goto hw
	}
	fV = *(*int32)(unsafe.Add(a, uint32(cN)))
	xE = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	cR = fT + cP<<4
	np = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	*(*int32)(unsafe.Add(a, uint32(cR)+8)) = np
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = xE
	*(*int32)(unsafe.Add(a, uint32(cR))) = fV
	if np&65280 != 0 {
		goto hx
	}
hy:
	*(*int32)(unsafe.Add(a, uint32(cR)+12)) = 1
	z = fR
	goto g
bh:
	*(*int32)(unsafe.Add(a, uint32(cO)+8)) = bt
	cP = 0
	cQ = bt
	goto bg
hz:
	xD = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	*(*int32)(unsafe.Add(a, uint32(xD)+4)) = bt
	goto bh
a1:
	*(*int32)(unsafe.Add(a, uint32(cE)+20)) = fA + 1
	if u != 0 {
		goto hA
	}
	fP = cE
	ng = fA
hB:
	*(*int32)(unsafe.Add(a, uint32(fP)+20)) = ng
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(fQ) {
		goto O
	}
	xu = int32(*(*uint8)(unsafe.Add(a, uint32(fQ))))
	if xu != 125 {
		goto O
	}
	fR = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = fQ + fR
	xv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if xv == 10 {
		goto hC
	}
	cN = l0
hD:
	if e6 == 0 {
		z = fR
		goto g
	}
	fS = *(*int32)(unsafe.Add(a, uint32(fP)+8))
	if fS != 0 {
		goto hE
	}
hF:
	bt = Fn9477(m, 4088)
	a = m.M
	xx = m.ExcPending
	if xx != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(bt))) = 0
	cO = *(*int32)(unsafe.Add(a, uint32(l3)))
	xy = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	if xy != 0 {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = bt
	goto bh
c:
	ni = *(*int32)(unsafe.Add(a, uint32(l3)))
	xz = *(*int32)(unsafe.Add(a, uint32(ni)+20))
	*(*int32)(unsafe.Add(a, uint32(ni)+20)) = xz - 1
	goto O
hA:
	fC = u + 1
hG:
	mr = 0
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = mr
	vE = Fn8019(m, h+56, l1, l2, mr)
	a = m.M
	vF = m.ExcPending
	if vF != 0 {
		goto b
	}
	if vE == 0 {
		goto hH
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+64)))
	vH = *(*int32)(unsafe.Add(a, uint32(l3)))
	vI = int32(*(*uint8)(unsafe.Add(a, uint32(vH)+28)))
	if vI == 1 {
		goto hI
	}
	if fD&255 == 6 {
		goto l
	}
hJ:
	if fD&255 == 4 {
		goto hK
	}
	Fn11796(m, h+56)
	a = m.M
	vM = m.ExcPending
	if vM != 0 {
		goto b
	}
	goto c
hL:
	nf = *(*int32)(unsafe.Add(a, uint32(l3)))
	xt = *(*int32)(unsafe.Add(a, uint32(nf)+20))
	fP = nf
	ng = xt - 1
	goto hB
hH:
	Fn11796(m, h+56)
	a = m.M
	vG = m.ExcPending
	if vG != 0 {
		goto b
	}
	goto c
l:
	af = *(*int32)(unsafe.Add(a, uint32(h)+56))
	ms = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if ms == 0 {
		goto hM
	}
	fE = ms
hN:
	fF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	vP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	mt = *(*int32)(unsafe.Add(a, uint32(fF+(vP|fE)<<2)))
	if mt == -1 {
		goto hO
	}
	fG = mt + fF
	mu = *(*int32)(unsafe.Add(a, uint32(fG)+20))
	if mu == af {
		fI = fG
		goto bi
	}
	cF = fG
	cG = mu
hP:
	vQ = *(*int32)(unsafe.Add(a, uint32(cF)+16))
	if vQ != fE {
		goto U
	}
	if cG == 0 {
		goto U
	}
	mv = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	vR = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if mv != vR {
		goto U
	}
	vS = Fn27942(m, cG+16, af+16, mv)
	a = m.M
	if vS == 0 {
		fI = cF
		goto bi
	}
U:
	mw = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	if mw == -1 {
		goto hQ
	}
	fH = mw + fF
	mx = *(*int32)(unsafe.Add(a, uint32(fH)+20))
	if mx != af {
		cF = fH
		cG = mx
		goto hP
	}
	fI = fH
bi:
	V = fI
bj:
	if V != 0 {
		goto hR
	}
	vX = *(*int32)(unsafe.Add(a, uint32(x)+16))
	mz = Fn8023(m, vX, h+56)
	a = m.M
	vY = m.ExcPending
	if vY != 0 {
		goto b
	}
	if mz == 0 {
		goto hS
	}
	if mz < 0 {
		goto c
	}
hT:
	wn = *(*int32)(unsafe.Add(a, uint32(h)+56))
	bp = Fn11289(m, f, wn)
	a = m.M
	wo = m.ExcPending
	if wo != 0 {
		goto b
	}
	wp = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+8)))
	if wp == 12 {
		mG = bp
		goto bk
	}
	mF = 0
	wq = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	if wq == 1 {
		n = bp
		D = mF
		goto V
	}
	fN = bp
	mX = mF
hU:
	Fn8022(m, l3, fN)
	a = m.M
	wO = m.ExcPending
	if wO != 0 {
		goto b
	}
	fO = fN
	mY = mX
hV:
	*(*int32)(unsafe.Add(a, uint32(fO)+8)) = 1
	n = fO
	D = mY
V:
	wP = int32(*(*uint8)(unsafe.Add(a, uint32(h)+65)))
	if wP == 0 {
		goto bl
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(h)+56))
	wQ = *(*int32)(unsafe.Add(a, uint32(mZ)))
	m0 = wQ - 1
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m0
	if m0 != 0 {
		goto bl
	}
	wR = *(*int32)(unsafe.Add(a, uint32(h)+56))
	Fn9438(m, wR)
	a = m.M
	wS = m.ExcPending
	if wS != 0 {
		goto b
	}
bl:
	wT = Fn8019(m, n, l1, l2, l3)
	a = m.M
	wU = m.ExcPending
	if wU != 0 {
		goto b
	}
	if wT == 0 {
		goto hW
	}
	if D == 0 {
		goto bm
	}
	w4 = Fn10102(m, D, n)
	a = m.M
	w5 = m.ExcPending
	if w5 != 0 {
		goto b
	}
	if w4 == 0 {
		goto hX
	}
	xf = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if xf == 10 {
		goto hY
	}
	xi = *(*int32)(unsafe.Add(a, uint32(l3)))
	m7 = *(*int32)(unsafe.Add(a, uint32(xi)+16))
	if m7 == 0 {
		goto hZ
	}
	na = m7
h0:
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = 13
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = D
	xo = Fn11302(m, na, n, h+80)
	a = m.M
	xp = m.ExcPending
	if xp != 0 {
		goto b
	}
bm:
	if fC != 2 {
		goto h1
	}
	xr = *(*int32)(unsafe.Add(a, _consts[11]))
	if xr == 0 {
		goto bn
	}
	goto c
hI:
	if fD&255 != 6 {
		goto hJ
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+56))
	vJ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	switch vJ - 26 {
	case 0:
		goto h2
	case 1:
		goto h3
	default:
		goto l
	case 7:
		goto h4
	}
W:
	Fn11796(m, h+56)
	a = m.M
	vK = m.ExcPending
	if vK != 0 {
		goto b
	}
	goto c
h2:
	z5 = *(*int64)(unsafe.Add(a, uint32(r)+16))
	z6 = *(*int64)(unsafe.Add(a, uint32(r+24)))
	z7 = *(*int64)(unsafe.Add(a, uint32(r+32)))
	z8 = int64(*(*uint16)(unsafe.Add(a, uint32(r+40))))
	if z5^7946987815887200095|(z6^7310579611546251107)|(z7^7008550368844858719|(z8^25971)) != 0 {
		goto l
	}
	goto W
h4:
	z0 = *(*int64)(unsafe.Add(a, uint32(r)+16))
	z1 = *(*int64)(unsafe.Add(a, uint32(r+24)))
	z2 = *(*int64)(unsafe.Add(a, uint32(r+32)))
	z3 = *(*int64)(unsafe.Add(a, uint32(r+40)))
	z4 = int64(*(*uint8)(unsafe.Add(a, uint32(r+48))))
	if z0^7946987815887200095|(z1^7310579611546251107)|(z2^6007647367328449375|(z3^7312272859201106533))|(z4^100) == 0 {
		goto W
	}
	goto l
h3:
	zW = *(*int64)(unsafe.Add(a, uint32(r)+16))
	zX = *(*int64)(unsafe.Add(a, uint32(r+24)))
	zY = *(*int64)(unsafe.Add(a, uint32(r+32)))
	zZ = *(*int64)(unsafe.Add(a, uint32(r+35)))
	if zW^7946987815887200095|(zX^7310579611546251107)|(zY^5647359397138809695|(zZ^7308604759528928097)) == 0 {
		goto W
	}
	goto l
hK:
	Fn11638(m, h+56)
	a = m.M
	vL = m.ExcPending
	if vL != 0 {
		goto b
	}
	goto l
bk:
	y = *(*int32)(unsafe.Add(a, uint32(mG)))
	wr = int32(*(*uint8)(unsafe.Add(a, uint32(x)+15)))
	if wr&64 != 0 {
		goto h5
	}
	wB = *(*int32)(unsafe.Add(a, uint32(x)+16))
	wC = *(*int32)(unsafe.Add(a, uint32(wB)+184))
	mO = *(*int32)(unsafe.Add(a, uint32(wC+(y-(x+32))>>2)))
	if mO != 0 {
		br = mO
		goto bo
	}
	mP = *(*int32)(unsafe.Add(a, uint32(x)+16))
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+108))
	if mQ != 0 {
		goto h6
	}
h7:
	mV = 0
h8:
	fM = mV
h9:
	if fM != 0 {
		br = fM
		goto bo
	}
	bs = 0
X:
	wN = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	if wN == 0 {
		fO = y
		mY = bs
		goto hV
	}
	fN = y
	mX = bs
	goto hU
hM:
	vN = Fn11765(m, af)
	a = m.M
	vO = *(*int32)(unsafe.Add(a, uint32(af)+8))
	fE = vO
	goto hN
hO:
	V = 0
	goto bj
hQ:
	V = 0
	goto bj
hR:
	vT = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if vT == 12 {
		mG = V
		goto bk
	}
	vU = *(*int32)(unsafe.Add(a, uint32(x)+16))
	my = Fn8023(m, vU, h+56)
	a = m.M
	vV = m.ExcPending
	if vV != 0 {
		goto b
	}
	if 0 < my {
		goto hT
	}
	if my != 0 {
		goto c
	}
	Fn8022(m, l3, V)
	a = m.M
	vW = m.ExcPending
	if vW != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = 1
	n = V
	D = 0
	goto V
hS:
	fJ = *(*int32)(unsafe.Add(a, uint32(x)+16))
	mA = *(*int32)(unsafe.Add(a, uint32(fJ)+16))
	if mA&8192 != 0 {
		goto ia
	}
	if mA&32768 != 0 {
		goto bp
	}
	v9 = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	wa = *(*int32)(unsafe.Add(a, uint32(h)+56))
	wb = Fn9852(m, wa, h+80, h+76, 0)
	a = m.M
	wc = m.ExcPending
	if wc != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = v9
	wd = *(*int32)(unsafe.Add(a, uint32(h)+76))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = wd
	Fn11863(m, 8192, 8909805, h+16)
	a = m.M
	we = m.ExcPending
	if we != 0 {
		goto b
	}
	wf = *(*int32)(unsafe.Add(a, _consts[8]))
	if wf == 0 {
		goto bp
	}
	wg = int32(*(*uint8)(unsafe.Add(a, uint32(h)+65)))
	if wg == 0 {
		goto c
	}
	mD = *(*int32)(unsafe.Add(a, uint32(h)+56))
	wh = *(*int32)(unsafe.Add(a, uint32(mD)))
	mE = wh - 1
	*(*int32)(unsafe.Add(a, uint32(mD))) = mE
	if mE != 0 {
		goto c
	}
	wi = *(*int32)(unsafe.Add(a, uint32(h)+56))
	Fn9438(m, wi)
	a = m.M
	wj = m.ExcPending
	if wj != 0 {
		goto b
	}
	goto c
ia:
	vZ = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	v0 = *(*int32)(unsafe.Add(a, uint32(h)+56))
	v1 = Fn9852(m, v0, h+80, h+76, 0)
	a = m.M
	v2 = m.ExcPending
	if v2 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = vZ
	v3 = *(*int32)(unsafe.Add(a, uint32(h)+76))
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = v3
	Fn11869(m, 0, 8563059, h+32)
	a = m.M
	v4 = m.ExcPending
	if v4 != 0 {
		goto b
	}
	v5 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+65)))
	if v5 == 0 {
		goto c
	}
	mB = *(*int32)(unsafe.Add(a, uint32(h)+56))
	v6 = *(*int32)(unsafe.Add(a, uint32(mB)))
	mC = v6 - 1
	*(*int32)(unsafe.Add(a, uint32(mB))) = mC
	if mC != 0 {
		goto c
	}
	v7 = *(*int32)(unsafe.Add(a, uint32(h)+56))
	Fn9438(m, v7)
	a = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		goto b
	}
	goto c
bp:
	wk = *(*int32)(unsafe.Add(a, uint32(h)+56))
	wl = Fn11284(m, f, wk, 25636024)
	a = m.M
	wm = m.ExcPending
	if wm != 0 {
		goto b
	}
	n = wl
	D = 0
	goto V
bo:
	wG = *(*int32)(unsafe.Add(a, uint32(br)+28))
	if wG&33554431 == 0 {
		goto ib
	}
	wH = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if wH == 10 {
		goto ic
	}
id:
	wK = *(*int32)(unsafe.Add(a, uint32(l3)))
	mW = *(*int32)(unsafe.Add(a, uint32(wK)+16))
	if mW == 0 {
		bs = br
		goto X
	}
	wL = Fn11311(m, mW, y)
	a = m.M
	wM = m.ExcPending
	if wM != 0 {
		goto b
	}
	bs = br
	goto X
h5:
	ag = x
ie:
	fK = (y - ag - 32) >> 4
	if fK < 0 {
		goto bq
	}
	mH = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	ws = *(*int32)(unsafe.Add(a, uint32(mH)+24))
	if ws <= fK {
		goto bq
	}
	wt = *(*int32)(unsafe.Add(a, uint32(mH)+184))
	mI = *(*int32)(unsafe.Add(a, uint32(wt+fK<<2)))
	if mI == 0 {
		mN = ag
		goto br
	}
	cH = mI
Y:
	fM = cH
	goto h9
br:
	wA = Fn11592(m, mN, y)
	a = m.M
	cH = wA
	goto Y
ig:
	wy = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	wz = *(*int32)(unsafe.Add(a, uint32(wy)+184))
	mM = *(*int32)(unsafe.Add(a, uint32(wz+(y-bq-32)>>2)))
	if mM != 0 {
		cH = mM
		goto Y
	}
	mN = bq
	goto br
bq:
	mJ = 0
	fL = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if fL < mJ {
		cH = mJ
		goto Y
	}
	if 1073741824 <= uint32(fL) {
		goto ih
	}
	bq = ag
	mL = fL
ii:
	if mL&1073741824 != 0 {
		ag = bq
		goto ie
	}
	goto ig
ih:
	wu = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	wv = Fn11325(m, 25636660, wu)
	a = m.M
	ww = *(*int32)(unsafe.Add(a, uint32(wv)))
	mK = *(*int32)(unsafe.Add(a, uint32(ww)))
	wx = *(*int32)(unsafe.Add(a, uint32(mK)+12))
	bq = mK
	mL = wx
	goto ii
h6:
	wD = *(*int32)(unsafe.Add(a, uint32(mP)+104))
	cI = wD
	mR = mQ * 24
ij:
	wE = int32(*(*uint8)(unsafe.Add(a, uint32(cI+8))))
	if wE != 0 {
		goto ik
	}
il:
	mT = 24
	mU = mR - mT
	if mU != 0 {
		cI = cI + mT
		mR = mU
		goto ij
	}
	goto h7
ik:
	mS = *(*int32)(unsafe.Add(a, uint32(cI)))
	wF = *(*int32)(unsafe.Add(a, uint32(mS)))
	if wF == y-x {
		mV = mS
		goto h8
	}
	goto il
ib:
	bs = 0
	goto X
ic:
	wI = *(*int32)(unsafe.Add(a, uint32(y)))
	Fn10104(m, wI+24, br)
	a = m.M
	wJ = m.ExcPending
	if wJ != 0 {
		goto b
	}
	goto id
hW:
	if D == 0 {
		goto c
	}
	wV = *(*int32)(unsafe.Add(a, uint32(x)+16))
	wW = *(*int32)(unsafe.Add(a, uint32(wV)+32))
	wX = *(*int32)(unsafe.Add(a, uint32(D)))
	cJ = wW + (wX-32)&-16
	wY = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if wY != 0 {
		goto im
	}
in:
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	w0 = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	m1 = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = m1
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = w0
	*(*int32)(unsafe.Add(a, uint32(n))) = cK
	if m1&65280 == 0 {
		goto bs
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	if m2&15 != 8 {
		goto io
	}
	m3 = 0
ip:
	if m3 == 0 {
		goto iq
	}
	Fn11800(m, n)
	a = m.M
	w2 = m.ExcPending
	if w2 != 0 {
		goto b
	}
bs:
	w3 = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = w3
	goto c
im:
	Fn8022(m, l3, n)
	a = m.M
	wZ = m.ExcPending
	if wZ != 0 {
		goto b
	}
	goto in
io:
	m3 = m2 & 128
	goto ip
iq:
	w1 = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = w1 + 1
	goto bs
hX:
	w6 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)+32))
	w8 = *(*int32)(unsafe.Add(a, uint32(D)))
	cL = w7 + (w8-32)&-16
	w9 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if w9 != 0 {
		goto ir
	}
is:
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	xb = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	m4 = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = m4
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = xb
	*(*int32)(unsafe.Add(a, uint32(n))) = cM
	if m4&65280 == 0 {
		goto bt
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	if m5&15 != 8 {
		goto it
	}
	m6 = 0
iu:
	if m6 == 0 {
		goto iv
	}
	Fn11800(m, n)
	a = m.M
	xd = m.ExcPending
	if xd != 0 {
		goto b
	}
bt:
	xe = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = xe
	goto c
ir:
	Fn8022(m, l3, n)
	a = m.M
	xa = m.ExcPending
	if xa != 0 {
		goto b
	}
	goto is
it:
	m6 = m5 & 128
	goto iu
iv:
	xc = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = xc + 1
	goto bt
hY:
	xg = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn10103(m, xg+24, D)
	a = m.M
	xh = m.ExcPending
	if xh != 0 {
		goto b
	}
	goto bm
hZ:
	m8 = Fn9462(m)
	a = m.M
	xj = m.ExcPending
	if xj != 0 {
		goto b
	}
	xk = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(xk)+16)) = m8
	m9 = 0
	Fn11252(m, m8, 8, m9, m9)
	a = m.M
	xl = m.ExcPending
	if xl != 0 {
		goto b
	}
	xm = *(*int32)(unsafe.Add(a, uint32(l3)))
	xn = *(*int32)(unsafe.Add(a, uint32(xm)+16))
	na = xn
	goto h0
bn:
	goto hL
bu:
	xs = *(*int32)(unsafe.Add(a, _consts[11]))
	if xs != 0 {
		goto c
	}
	nd = 1
	ne = fC - nd
	if uint32(nd) < uint32(ne) {
		fC = ne
		goto hG
	}
	goto bn
h1:
	xq = *(*int32)(unsafe.Add(a, uint32(l1)))
	nb = xq - 1
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(nb))))
	if nc == 59 {
		goto bu
	}
	if nc == 125 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = nb
	goto c
hC:
	xw = *(*int32)(unsafe.Add(a, uint32(l0)))
	cN = xw + 8
	goto hD
hE:
	nh = *(*int32)(unsafe.Add(a, uint32(fS)))
	if nh < 255 {
		cP = nh
		cQ = fS
		goto bg
	}
	goto hF
fG:
	xB = *(*int32)(unsafe.Add(a, uint32(l0)))
	nj = xB + 8
	goto fH
hx:
	xF = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = xF + 1
	goto hy
co:
	*(*int32)(unsafe.Add(a, uint32(l1))) = fW
	b = 0
	goto a
cp:
	*(*int32)(unsafe.Add(a, uint32(l1))) = nq
	b = 0
	goto a
cq:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = aq
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = dj + 4
	nr = 0
	Fn8924(m, nr, 2, 9234796, g+48)
	a = m.M
	xI = m.ExcPending
	if xI != 0 {
		goto b
	}
	b = nr
	goto a
cr:
	base.MemoryCopy(m, j+16, fX, bu)
	goto cs
ct:
	base.MemoryCopy(m, k+16, bu+fX+1, cT)
	goto cu
cK:
	yt = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if yt&64 != 0 {
		goto bv
	}
	yu = *(*int32)(unsafe.Add(a, uint32(j)))
	nQ = yu - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = nQ
	if nQ != 0 {
		goto bv
	}
	Fn9438(m, j)
	a = m.M
	yv = m.ExcPending
	if yv != 0 {
		goto b
	}
bv:
	yw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if yw&64 != 0 {
		goto bw
	}
	yx = *(*int32)(unsafe.Add(a, uint32(k)))
	nR = yx - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = nR
	if nR != 0 {
		goto bw
	}
	Fn9438(m, k)
	a = m.M
	yy = m.ExcPending
	if yy != 0 {
		goto b
	}
bw:
	yz = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+8)))
	if yz != 11 {
		goto bx
	}
	yA = 25552652
	yB = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = yB + 1
	yC = *(*int32)(unsafe.Add(a, uint32(ah)+24))
	yD = Fn10028(m, ah, yC)
	a = m.M
	yE = m.ExcPending
	if yE != 0 {
		goto b
	}
	yF = 25552652
	yG = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = yG - 1
	if yD != -1 {
		goto bx
	}
	b = 0
	goto a
cv:
	nA = 1
	goto cy
cz:
	*(*int32)(unsafe.Add(a, uint32(l1))) = cS + 6
	xP = *(*int32)(unsafe.Add(a, _consts[5]))
	xQ = Fn9569(m, l0, xP)
	a = m.M
	xR = m.ExcPending
	if xR != 0 {
		goto b
	}
	xS = *(*int32)(unsafe.Add(a, _consts[11]))
	if xS != 0 {
		goto n
	}
	Fn7593(m, l0, j)
	a = m.M
	xT = m.ExcPending
	if xT != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = k
	xU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if xU&64 != 0 {
		goto iw
	}
	nB = 262
ix:
	*(*int32)(unsafe.Add(a, uint32(g)+200)) = nB
	nC = *(*int32)(unsafe.Add(a, uint32(l0)))
	xV = *(*int32)(unsafe.Add(a, uint32(nC)+20))
	xW = *(*int32)(unsafe.Add(a, uint32(xV)+56))
	xX = m.T0[xW].(func(*base.Module, int32) int32)(m, nC)
	a = m.M
	xY = m.ExcPending
	if xY != 0 {
		goto b
	}
	xZ = Fn11292(m, xX, 8801688, 26, g+192)
	a = m.M
	x0 = m.ExcPending
	if x0 != 0 {
		goto b
	}
	x1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if x1&64 != 0 {
		goto d
	}
	x2 = *(*int32)(unsafe.Add(a, uint32(j)))
	nD = x2 - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = nD
	if nD != 0 {
		goto d
	}
	Fn9438(m, j)
	a = m.M
	x3 = m.ExcPending
	if x3 != 0 {
		goto b
	}
	goto d
iw:
	nB = 6
	goto ix
cA:
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = j
	Fn8924(m, 0, 2, 8880415, g - -64)
	a = m.M
	x9 = m.ExcPending
	if x9 != 0 {
		goto b
	}
	goto n
cB:
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = j
	Fn8924(m, 0, 2, 8690441, g+80)
	a = m.M
	ya = m.ExcPending
	if ya != 0 {
		goto b
	}
	goto n
aq:
	cU = bv + 132
	goto ar
cC:
	nH = *(*int32)(unsafe.Add(a, uint32(nG)+4))
	if nH != 0 {
		cU = nH
		goto ar
	}
	goto cD
cE:
	ye = Fn11765(m, k)
	a = m.M
	yf = *(*int32)(unsafe.Add(a, uint32(k)+8))
	f1 = yf
	goto cF
cG:
	cX = 0
	goto at
cI:
	cX = 0
	goto at
cJ:
	*(*int32)(unsafe.Add(a, uint32(g)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+96)) = j
	Fn8924(m, 0, 2, 9030561, g+96)
	a = m.M
	yk = m.ExcPending
	if yk != 0 {
		goto b
	}
	goto n
bx:
	f7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	yH = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	nS = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = nS
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = yH
	*(*int32)(unsafe.Add(a, uint32(l0))) = f7
	if nS&65280 == 0 {
		goto d
	}
	nT = 1
	yI = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = yI + nT
	b = nT
	goto a
Z:
	Fn9438(m, J)
	a = m.M
	yL = m.ExcPending
	if yL != 0 {
		goto b
	}
	aj = 0
	goto ap
ch:
	nV = *(*int32)(unsafe.Add(a, uint32(cY)))
	f8 = nU
	W = nV
iy:
	if uint32(nV+dv) <= uint32(W) {
		goto Z
	}
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if nW != 92 {
		goto iz
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = W + 1
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	nX = bw - 48
	if uint32(nX&255) < 10 {
		bx = nX
		goto by
	}
	if uint32((bw-97)&255) <= 5 {
		goto iA
	}
	if 5 < uint32((bw-65)&255) {
		goto Z
	}
	bx = bw - 55
by:
	cZ = W + 2
	*(*int32)(unsafe.Add(a, uint32(cY))) = cZ
	by = int32(*(*uint8)(unsafe.Add(a, uint32(W)+2)))
	nY = by - 48
	if 10 <= uint32(nY&255) {
		goto iB
	}
	c0 = cZ
	c1 = nY | bx<<4
aa:
	nZ = 1
	n0 = c0 + nZ
	*(*int32)(unsafe.Add(a, uint32(cY))) = n0
	*(*uint8)(unsafe.Add(a, uint32(f8+J+16))) = uint8(c1)
	n1 = f8 + nZ
	if ai != n1 {
		f8 = n1
		W = n0
		goto iy
	}
	goto ci
iz:
	c0 = W
	c1 = nW
	goto aa
iA:
	bx = bw - 87
	goto by
iC:
	c0 = cZ
	c1 = bx<<4 + by - 87
	goto aa
iB:
	if uint32((by-97)&255) < 6 {
		goto iC
	}
	if 5 < uint32((by-65)&255) {
		goto Z
	}
	c0 = cZ
	c1 = bx<<4 + by - 55
	goto aa
cj:
	Fn9438(m, aj)
	a = m.M
	yN = m.ExcPending
	if yN != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bz
	b = c
	goto a
ck:
	Fn9438(m, aj)
	a = m.M
	yP = m.ExcPending
	if yP != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bz + 1
	b = c
	goto a
cl:
	n2 = 6
	goto cm
an:
	n7 = 1
	*(*int32)(unsafe.Add(a, uint32(ga)+20)) = n5 + n7
	gc = aP + n7
iD:
	n8 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+200)) = n8
	yX = Fn8019(m, g+192, l1, l2, n8)
	a = m.M
	yY = m.ExcPending
	if yY != 0 {
		goto b
	}
	if yX == 0 {
		goto iE
	}
	y0 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+200)))
	switch y0 - 4 {
	case 0:
		goto iF
	default:
	case 2:
		goto iG
	}
	Fn11796(m, g+192)
	a = m.M
	zh = m.ExcPending
	if zh != 0 {
		goto b
	}
p:
	ot = *(*int32)(unsafe.Add(a, uint32(l3)))
	zt = *(*int32)(unsafe.Add(a, uint32(ot)+20))
	*(*int32)(unsafe.Add(a, uint32(ot)+20)) = zt - 1
	b = 0
	goto a
iH:
	oq = *(*int32)(unsafe.Add(a, uint32(l3)))
	zr = *(*int32)(unsafe.Add(a, uint32(oq)+20))
	*(*int32)(unsafe.Add(a, uint32(oq)+20)) = zr - 1
	or = 0
	gl = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(gl) {
		b = or
		goto a
	}
	zs = int32(*(*uint8)(unsafe.Add(a, uint32(gl))))
	if zs != 125 {
		b = or
		goto a
	}
	os = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = gl + os
	b = os
	goto a
iE:
	Fn11796(m, g+192)
	a = m.M
	yZ = m.ExcPending
	if yZ != 0 {
		goto b
	}
	goto p
q:
	zm = Fn8019(m, bB, l1, l2, l3)
	a = m.M
	zn = m.ExcPending
	if zn != 0 {
		goto b
	}
	if zm == 0 {
		goto p
	}
	if gc != 2 {
		goto iI
	}
	zp = *(*int32)(unsafe.Add(a, _consts[11]))
	if zp == 0 {
		goto bz
	}
	goto p
w:
	zi = *(*int32)(unsafe.Add(a, uint32(g)+168))
	bA = Fn11304(m, ar, zi)
	a = m.M
	zj = m.ExcPending
	if zj != 0 {
		goto b
	}
	zk = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if zk == 1 {
		bB = bA
		goto q
	}
	Fn8022(m, l3, bA)
	a = m.M
	zl = m.ExcPending
	if zl != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = 1
	bB = bA
	goto q
iG:
	ak = *(*int32)(unsafe.Add(a, uint32(g)+192))
	gd = int32(*(*int8)(unsafe.Add(a, uint32(ak)+16)))
	if 57 < gd {
		c4 = ak
		goto ab
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if gd <= 47 {
		goto iJ
	}
iK:
	ge = ak + 16
	gf = g + 168
	aI = 0
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(ge))))
	gg = base.B2i32(n9 == 45)
	oa = ge + gg
	gh = int32(*(*int8)(unsafe.Add(a, uint32(oa))))
	if base.B2i32(gh == 48)&base.B2i32(2 <= uint32(c2)) != 0 {
		al = aI
		goto m
	}
	ob = c2 - gg
	if 10 < ob {
		al = aI
		goto m
	}
	if base.B2i32(ob == 10)&base.B2i32(51 <= gh) != 0 {
		al = aI
		goto m
	}
	gi = gh - 48
	*(*int32)(unsafe.Add(a, uint32(gf))) = gi
	if n9 == 45 {
		goto iL
	}
	oc = 1
iM:
	if c2 != oc {
		goto iN
	}
	c3 = gi
iO:
	y4 = int32(*(*uint8)(unsafe.Add(a, uint32(ge))))
	if y4 == 45 {
		goto iP
	}
	if c3 < 0 {
		al = aI
		goto m
	}
iQ:
	al = 1
m:
	if al != 0 {
		goto iR
	}
	y5 = *(*int32)(unsafe.Add(a, uint32(g)+192))
	c4 = y5
ab:
	aJ = Fn11289(m, ar, c4)
	a = m.M
	y6 = m.ExcPending
	if y6 != 0 {
		goto b
	}
	y7 = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if y7 != 1 {
		goto iS
	}
iT:
	y9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+201)))
	if y9 == 0 {
		bB = aJ
		goto q
	}
	oi = *(*int32)(unsafe.Add(a, uint32(g)+192))
	za = *(*int32)(unsafe.Add(a, uint32(oi)))
	oj = za - 1
	*(*int32)(unsafe.Add(a, uint32(oi))) = oj
	if oj != 0 {
		bB = aJ
		goto q
	}
	zb = *(*int32)(unsafe.Add(a, uint32(g)+192))
	Fn9438(m, zb)
	a = m.M
	zc = m.ExcPending
	if zc != 0 {
		goto b
	}
	bB = aJ
	goto q
iF:
	y1 = *(*int32)(unsafe.Add(a, uint32(g)+192))
	*(*int32)(unsafe.Add(a, uint32(g)+168)) = y1
	goto w
iR:
	zd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+201)))
	if zd == 0 {
		goto w
	}
	ok = *(*int32)(unsafe.Add(a, uint32(g)+192))
	ze = *(*int32)(unsafe.Add(a, uint32(ok)))
	ol = ze - 1
	*(*int32)(unsafe.Add(a, uint32(ok))) = ol
	if ol != 0 {
		goto w
	}
	zf = *(*int32)(unsafe.Add(a, uint32(g)+192))
	Fn9438(m, zf)
	a = m.M
	zg = m.ExcPending
	if zg != 0 {
		goto b
	}
	goto w
iJ:
	if gd != 45 {
		c4 = ak
		goto ab
	}
	y2 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+17)))
	if uint32((y2-58)&255) < 246 {
		c4 = ak
		goto ab
	}
	goto iK
iL:
	oc = 2
	goto iM
iN:
	od = gg ^ -1 + c2
	oe = gi
	gj = oa + 1
iU:
	y3 = int32(*(*uint8)(unsafe.Add(a, uint32(gj))))
	of = (y3 - 48) & 255
	if 9 < uint32(of) {
		al = aI
		goto m
	}
	gk = oe*10 + of
	*(*int32)(unsafe.Add(a, uint32(gf))) = gk
	og = 1
	oh = od - og
	if oh != 0 {
		od = oh
		oe = gk
		gj = gj + og
		goto iU
	}
	c3 = gk
	goto iO
iP:
	if c3-1 < 0 {
		al = aI
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(gf))) = 0 - c3
	goto iQ
iS:
	Fn8022(m, l3, aJ)
	a = m.M
	y8 = m.ExcPending
	if y8 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = 1
	goto iT
bz:
	goto iH
bA:
	zq = *(*int32)(unsafe.Add(a, _consts[11]))
	if zq != 0 {
		goto p
	}
	oo = 1
	op = gc - oo
	if uint32(oo) < uint32(op) {
		gc = op
		goto iD
	}
	goto bz
iI:
	zo = *(*int32)(unsafe.Add(a, uint32(l1)))
	om = zo - 1
	on = int32(*(*uint8)(unsafe.Add(a, uint32(om))))
	if on == 59 {
		goto bA
	}
	if on == 125 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = om
	goto p
b9:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ou
	b = 0
	goto a
ca:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ov
	b = 0
	goto a
am:
	*(*int32)(unsafe.Add(a, uint32(l0))) = gn
	zD = *(*int32)(unsafe.Add(a, uint32(gn)+4))
	if zD&64 != 0 {
		goto iV
	}
	oy = 262
iW:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = oy
	goto d
cb:
	zw = Fn11775(m, ow, E)
	a = m.M
	zx = m.ExcPending
	if zx != 0 {
		goto b
	}
	c5 = zw
	goto al
cc:
	aK = Fn9499(m, E, 1, 24)
	a = m.M
	zy = m.ExcPending
	if zy != 0 {
		goto b
	}
	if aK == 0 {
		goto iX
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aK))) = 94489280513
	ox = aK + 16
	if E != 0 {
		goto iY
	}
iZ:
	zz = 0
	*(*uint8)(unsafe.Add(a, uint32(ox+E))) = uint8(zz)
	gn = aK
	goto am
iX:
	b = 0
	goto a
iY:
	base.MemoryCopy(m, ox, ow, E)
	goto iZ
cd:
	zA = *(*int32)(unsafe.Add(a, _consts[10]))
	c5 = zA
	goto al
iV:
	oy = 6
	goto iW
b2:
	oC = oB
	goto b3
b4:
	gu = oB
	goto b5
b6:
	oJ = oE
	oK = 0
	goto b8
bW:
	zO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if zO != 78 {
		goto s
	}
	zP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if zP != 70 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9218868437227405312
	goto d
bX:
	zM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if zM != 65 {
		goto s
	}
	zN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if zN != 78 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto d
bY:
	oS = oN
	oT = 0
	goto b0
bU:
	if uint32(an) <= 46 {
		goto i0
	}
	switch an - 47 {
	case 0, 11:
		b = c
		goto a
	default:
		am = am + 1
		goto bT
	}
i0:
	if an == 46 {
		oU = am
		goto ae
	}
	b = c
	goto a
bV:
	switch an - 59 {
	case 0:
		gF = am
		goto y
	default:
		b = c
		goto a
	case 10:
		ap = am
		goto r
	}
bS:
	if uint32(ao) <= 69 {
		goto i1
	}
	if ao != 101 {
		b = c
		goto a
	}
	ap = bF
	goto r
i1:
	if ao == 69 {
		ap = bF
		goto r
	}
	b = c
	goto a
z:
	zR = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+2)))
	if uint32((zR-58)&255) < 246 {
		b = c
		goto a
	}
	oW = ap + 2
	goto bP
bO:
	if db != 43 {
		b = c
		goto a
	}
	goto z
	goto z
}
func Fn11463(m *base.Module) int32 {
	a := m.M
	var aZ, f6, d, b0, b1, b2, aw, i, E, x, s, a0, e, ax, T, a1 int32
	var b3, ae, U, a2, ay, b4, f7, b5, a3, a4, b6, b7, b8, b, f, g int32
	var b9, ca, cb, cc, f8, a5, f9, ga, gb, gc, gd, ge, F, cd, gf, V int32
	var az, ce, cf, gg, aA, gh, af, cg, t, aB, j, ch, G, gi, gj, gk int32
	var gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, ci, gx, cj, gy, ck int32
	var gz, cl, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN int32
	var gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3 int32
	var g4, g5, y, g6, g7, ag, g8, a6, g9, ha, hb, hc, hd, he, a7, cm int32
	var a8, hf, hg, hh, hi, cn, aC, hj, hk, hl, hm, co, hn, ah, ho, hp int32
	var cp, hq, ai, hr, hs, cq, ht, hu, hv, hw, hx, aj, hy, hz, cr, hA int32
	var hB, hC, hD, hE, cs, hF, ct, hG, cu, hH, hI, hJ, hK, hL, hM, hN int32
	var hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3 int32
	var h4, h5, h6, h7, h8, h9, ia, cv, ib, cw, ic, id, ie, ig, ih, ii int32
	var ij, ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy int32
	var iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO int32
	var iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4 int32
	var i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk int32
	var jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, a9, cx, jw, aD, jx int32
	var ba, cy, cz, jy, cA, jz, bb, cB, cC, bc, bd, cD, jA, cE, jB, cF int32
	var be, cG, bf, jC, cH, jD, jE, jF, jG, cI, jH, ak, jI, jJ, jK, jL int32
	var z, jM, bg, jN, jO, jP, cJ, jQ, jR, jS, A, cK, cL, jT, jU, jV int32
	var jW, jX, jY, jZ, cM, j0, cN, cO, W, cP, j1, bh, j2, j3, j4, j5 int32
	var j6, j7, j8, j9, ka, kb, kc, kd, cQ, ke, kf, cR, cS, kg, bi, kh int32
	var ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx int32
	var ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN int32
	var kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3 int32
	var k4, k5, k6, k7, k8, k9, la, lb, lc, ld, le, cT, lf, lg, lh, li int32
	var lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, cU, lt, lu, lv, bj, lw int32
	var lx, ly, lz, lA, lB, lC, lD, lE, lF, cV, cW, bk, cX, cY, aE, cZ int32
	var lG, lH, lI, bl, lJ, c0, lK, lL, lM, c1, lN, lO, lP, lQ, lR, lS int32
	var lT, aF, lU, lV, lW, lX, lY, lZ, l0, l1, bm, l2, l3, l4, l5, l6 int32
	var l7, l8, l9, ma, c2, mb, mc, md, me, mf, mg, mh, mi, c3, mj, mk int32
	var c4, ml, mm, mn, mo, mp, mq, mr, ms, c5, mt, c6, mu, mv, mw, mx int32
	var my, mz, mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN int32
	var mO, mP, mQ, c7, mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2 int32
	var c8, m3, m4, m5, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh int32
	var ni, nj, nk, nl, nm, nn, no, np, nq, nr, ns, nt, nu, nv, nw, nx int32
	var ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN int32
	var nO, nP, nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3 int32
	var n4, n5, n6, n7, n8, n9, oa, ob, oc, od, oe, of, og, oh, oi, oj int32
	var ok, ol, om, on, oo, op, oq, or, os, ot, ou, c9, ov, ow, ox, oy int32
	var oz, oA, da, oB, oC, db, oD, oE, oF, oG, oH, oI, oJ, oK, oL, dc int32
	var oM, oN, dd, oO, oP, oQ, oR, bn, oS, oT, oU, oV, de, oW, oX, oY int32
	var oZ, o0, o1, o2, o3, o4, o5, o6, o7, o8, o9, pa, pb, pc, pd, pe int32
	var pf, pg, bo, ph, pi, pj, df, pk, pl, dg, pm, pn, po, pp, pq, pr int32
	var ps, pt, pu, pv, pw, px, py, pz, pA, pB, pC, pD, pE, pF, pG, pH int32
	var pI, pJ, pK, pL, pM, pN, pO, pP, pQ, pR, pS, pT, pU, pV, pW, X int32
	var Y, Z, bp, bq, dh, di, dj, br, B, pX, dk, dl, aG, bs, aH, h int32
	var pY, pZ, p0, dm, dn, bt, do, p1, dp, dq, bu, dr, ds, bv, bw, dt int32
	var p2, p3, du, p4, p5, dv, dw, bx, H, p6, p7, dx, I, by, p8, p9 int32
	var qa, qb, qc, qd, qe, qf, qg, qh, qi, dy, qj, qk, ql, qm, qn, qo int32
	var qp, qq, qr, qs, qt, qu, qv, qw, qx, qy, qz, qA, qB, qC, qD, qE int32
	var qF, qG, qH, qI, qJ, qK, qL, qM, qN, qO, qP, qQ, qR, qS, qT, qU int32
	var qV, qW, qX, qY, qZ, q0, q1, q2, q3, dz, q4, q5, q6, q7, q8, q9 int32
	var dA, ra, rb, rc, dB, dC, rd, re, rf, rg, dD, rh, ri, rj, rk, rl int32
	var rm, rn, ro, rp, rq, dE, rr, rs, rt, ru, rv, rw, rx, ry, rz, rA int32
	var rB, rC, rD, rE, rF, rG, rH, rI, rJ, rK, rL, rM, rN, rO, rP, rQ int32
	var rR, rS, rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2, r3, r4, r5, r6 int32
	var r7, r8, r9, sa, sb, sc, dF, sd, se, sf, bz, sg, sh, si, dG, sj int32
	var sk, bA, sl, sm, sn, so, sp, sq, sr, ss, st, su, sv, sw, dH, sx int32
	var sy, aI, sz, sA, aJ, sB, sC, sD, sE, sF, sG, sH, sI, sJ, sK, sL int32
	var sM, sN, sO, sP, sQ, sR, sS, sT, sU, dI, sV, sW, dJ, sX, sY, sZ int32
	var s0, dK, s1, s2, dL, s3, s4, s5, dM, s6, s7, dN, s8, s9, ta, tb int32
	var tc, dO, td, te, dP, tf, tg, th, ti, tj, tk, tl, tm, tn, to, tp int32
	var tq, tr, ts, tt, tu, tv, tw, dQ, tx, ty, tz, tA, tB, tC, tD, tE int32
	var tF, tG, bB, tH, tI, tJ, tK, tL, tM, tN, tO, tP, tQ, tR, tS, tT int32
	var tU, tV, tW, tX, tY, dR, tZ, t0, dS, t1, t2, t3, t4, t5, t6, t7 int32
	var t8, dT, t9, ua, dU, ub, uc, ud, ue, dV, uf, ug, dW, uh, ui, uj int32
	var uk, ul, um, un, uo, up, uq, ur, us, ut, uu, uv, uw, ux, uy, uz int32
	var uA, uB, uC, uD, uE, uF, uG, uH, uI, uJ, uK, uL, uM, uN, uO, uP int32
	var uQ, uR, uS, uT, uU, dX, uV, uW, bC, uX, uY, uZ, u0, u1, u2, u3 int32
	var u4, u5, u6, u7, u8, u9, va, vb, vc, vd, ve, vf, vg, vh, vi, vj int32
	var vk, vl, dY, vm, vn, vo, vp, vq, vr, dZ, vs, vt, vu, vv, vw, vx int32
	var vy, vz, vA, vB, vC, vD, vE, vF, vG, vH, d0, vI, vJ, vK, vL, vM int32
	var vN, vO, d1, vP, vQ, vR, vS, vT, vU, vV, vW, vX, d2, vY, vZ, v0 int32
	var v1, d3, v2, v3, v4, v5, d4, v6, v7, v8, v9, d5, wa, wb, wc, wd int32
	var d6, we, wf, wg, wh, d7, wi, wj, wk, wl, d8, wm, wn, wo, wp, d9 int32
	var wq, wr, ws, wt, ea, wu, wv, ww, wx, eb, wy, wz, wA, wB, ec, wC int32
	var wD, wE, wF, ed, wG, wH, wI, wJ, wK, wL, wM, wN, wO, wP, wQ, wR int32
	var wS, wT, wU, wV, wW, wX, wY, wZ, w0, w1, w2, w3, w4, w5, w6, w7 int32
	var w8, w9, xa, xb, xc, xd, xe, xf, ee, xg, xh, xi, xj, ef, xk, xl int32
	var xm, xn, eg, xo, xp, xq, xr, eh, xs, xt, xu, xv, ei, xw, xx, aK int32
	var J, xy, xz, bD, bE, aL, xA, xB, xC, xD, xE, ej, xF, ek, xG, xH int32
	var xI, al, el, bF, em, en, bG, K, xJ, aa, xK, am, eo, bH, ep, eq int32
	var bI, L, xL, N, xM, er, xN, xO, es, xP, xQ, et, xR, xS, xT, xU int32
	var eu, xV, xW, xX, xY, ev, xZ, x0, x1, x2, ew, x3, x4, x5, x6, ex int32
	var x7, x8, x9, ya, ey, yb, yc, yd, ye, ez, yf, yg, yh, yi, eA, yj int32
	var yk, yl, ym, yn, yo, yp, yq, yr, eB, ys, yt, yu, eC, yv, yw, yx int32
	var yy, eD, yz, yA, yB, yC, eE, yD, yE, yF, yG, eF, yH, yI, yJ, yK int32
	var eG, yL, yM, yN, yO, yP, yQ, yR, yS, eH, yT, yU, yV, yW, eI, yX int32
	var yY, yZ, y0, y1, y2, y3, y4, y5, y6, y7, y8, eJ, y9, za, zb, zc int32
	var zd, ze, ab, eK, zf, zg, zh, zi, zj, zk, zl, zm, zn, zo, zp, zq int32
	var zr, zs, zt, zu, zv, zw, zx, eL, zy, zz, zA, eM, zB, zC, zD, eN int32
	var zE, zF, zG, eO, zH, zI, zJ, eP, zK, zL, zM, eQ, zN, zO, zP, eR int32
	var zQ, zR, zS, zT, eS, zU, zV, zW, zX, zY, zZ, z0, z1, z2, z3, z4 int32
	var z5, z6, z7, z8, eT, z9, Aa, Ab, Ac, Ad, Ae, Af, Ag, Ah, Ai, Aj int32
	var Ak, Al, Am, An, Ao, Ap, Aq, Ar, As, At, Au, Av, Aw, Ax, Ay, Az int32
	var AA, bJ, AB, AC, AD, bK, AE, AF, AG, AH, AI, AJ, AK, eU, AL, AM int32
	var AN, AO, AP, AQ, AR, AS, AT, AU, AV, bL, AW, AX, AY, AZ, A0, A1 int32
	var A2, A3, A4, A5, A6, A7, A8, A9, Ba, Bb, Bc, Bd, Be, Bf, Bg, eV int32
	var Bh, Bi, Bj, Bk, Bl, Bm, Bn, Bo, Bp, Bq, Br, Bs, Bt, Bu, Bv, Bw int32
	var Bx, By, Bz, BA, BB, BC, BD, BE, BF, BG, eW, BH, BI, BJ, BK, eX int32
	var BL, an, eY, bM, eZ, e0, bN, O, BM, P, BN, BO, BP, BQ, BR, BS int32
	var BT, BU, BV, BW, BX, BY, BZ, B0, B1, e1, B2, e2, B3, B4, B5, B6 int32
	var B7, B8, B9, Ca, Cb, Cc, Cd, Ce, Cf, Cg, Ch, Ci, e3, Cj, Ck, e4 int32
	var Cl, Cm, e5, Cn, Co, e6, Cp, Cq, e7, Cr, Cs, e8, Ct, Cu, e9, Cv int32
	var Cw, fa, Cx, Cy, fb, Cz, CA, CB, CC, CD, CE, CF, CG, CH, CI, CJ int32
	var CK, CL, CM, CN, CO, CP, CQ, CR, CS, CT, aM, CU, CV, CW, CX, CY int32
	var CZ, C0, C1, C2, C3, C4, C5, C6, C7, C8, C9, Da, Db, Dc, Dd, De int32
	var Df, Dg, Dh, Di, Dj, Dk, Dl, Dm, Dn, Do, Dp, Dq, Dr, Ds, Dt, Du int32
	var Dv, Dw, Dx, Dy, Dz, DA, DB, DC, DD, DE, DF, DG, DH, DI, DJ, DK int32
	var DL, DM, DN, DO, DP, DQ, DR, DS, DT, DU, DV, DW, DX, DY, DZ, D0 int32
	var D1, D2, D3, D4, D5, D6, D7, D8, D9, Ea, Eb, Ec, Ed, Ee, Ef, Eg int32
	var ao, bO, fc, Eh, Ei, Ej, Ek, El, Em, En, Eo, Ep, Eq, Er, Es, Et int32
	var Eu, Ev, Ew, Ex, Ey, fd, Ez, EA, EB, fe, EC, ED, EE, EF, EG, ff int32
	var EH, EI, EJ, EK, EL, EM, fg, EN, EO, EP, EQ, ER, ES, ET, EU, EV int32
	var EW, EX, EY, EZ, E0, E1, E2, E3, E4, E5, E6, E7, E8, E9, Fa, Fb int32
	var Fc, Fd, Fe, Ff, Fg, Fh, Fi, Fj, Fk, Fl, Fm, Fn, Fo, Fp, Fq, Fr int32
	var Fs, fh, Ft, Fu, Fv, fi, Fw, Fx, Fy, Fz, FA, FB, fj, FC, FD, FE int32
	var FF, FG, u, FH, fk, ap, FI, FJ, FK, v, FL, ac, FM, FN, aq, FO int32
	var FP, ad, FQ, FR, fl, fm, FS, FT, ar, FU, FV, FW, FX, FY, FZ, F0 int32
	var F1, F2, F3, fn, F4, F5, F6, fo, F7, F8, F9, fp, Ga, Gb, Gc, fq int32
	var Gd, Ge, Gf, fr, Gg, Gh, Gi, Gj, Gk, Gl, Gm, Gn, Go, Gp, c, fs int32
	var ft, bP, bQ, fu, Gq, fv, Gr, bR, Gs, Gt, Gu, bS, aN, Gv, fw, bT int32
	var w, Gw, Gx, Gy, Gz, as, fx, fy, GA, GB, GC, GD, fz, GE, GF, GG int32
	var GH, fA, GI, Q, R, S, C, D, at, fB, au, fC, bU, bV, fD, GJ int32
	var fE, GK, fF, GL, fG, GM, GN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, GO, fH, fI, fJ, fK, fL, fM, k, l, n, o, p, q, r int32
	var fN, fO, fP, fQ, fR, fS, fT, GP, fU, fV, fW, fX, fY, fZ, f0, GQ int32
	var f1, bW, f2, av, f3, bX, f4, bY, bZ, GR, GS, GT, f5 int32
	var GU, GV int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gb, jE, j1, j2, j4, j6, lH, vd, Ab, Ag, Am, Ar, A4, A6, GG
	aZ = 0
	f6 = m.G0
	d = f6 - 1424
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+1420)) = aZ
	b0 = d + 80
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = b0
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 128
	b1 = d + 208
	b2 = d + 1008
	aw = b1
	i = aZ
	E = b2
	x = -2
	s = b2
	a0 = b1
	e = b0
	ax = 200
	T = aZ
J:
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(i)
	a1 = ax << 1
	if uint32(s+a1-2) <= uint32(E) {
		goto K
	}
	b = aw
	f = E
	g = s
	b9 = a0
	ca = ax
L:
	if i == 3 {
		goto M
	}
	cb = i << 1
	cc = int32(*(*int16)(unsafe.Add(a, uint32(cb)+uint32(_consts[15]))))
	if cc == -953 {
		af = x
		goto j
	}
	if x == -2 {
		goto N
	}
	F = x
O:
	if F <= 0 {
		goto P
	}
	if F == 256 {
		goto Q
	}
	if 412 < uint32(F) {
		V = F
		az = 2
		goto o
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[16]))))
	V = F
	az = gf
o:
	ce = cc + az
	if 11085 < uint32(ce) {
		af = V
		goto j
	}
	cf = ce << 1
	gg = int32(*(*int16)(unsafe.Add(a, uint32(cf)+uint32(_consts[17]))))
	if az != gg {
		af = V
		goto j
	}
	aA = int32(*(*int16)(unsafe.Add(a, uint32(cf)+uint32(_consts[18]))))
	if 0 < aA {
		goto R
	}
	if aA == -607 {
		goto S
	}
	t = V
	aB = 0 - aA
T:
	j = int32(*(*int8)(unsafe.Add(a, uint32(aB)+uint32(_consts[19]))))
	ch = 2
	G = *(*int32)(unsafe.Add(a, uint32(b+(1-j)<<(uint(ch)%32))))
	switch aB - ch {
	case 0:
		goto U
	default:
		c = G
	case 82:
		goto V
	case 83:
		goto W
	case 84:
		goto X
	case 85:
		goto Y
	case 86, 87, 88, 89, 90, 91:
		goto Z
	case 92:
		goto aa
	case 93:
		goto ab
	case 94:
		goto ac
	case 95:
		goto ad
	case 96:
		goto ae
	case 97:
		goto af
	case 98:
		goto ag
	case 99:
		goto ah
	case 100:
		goto ai
	case 101:
		goto aj
	case 102:
		goto ak
	case 103, 104, 105, 106, 107, 108:
		goto al
	case 109:
		goto am
	case 110, 111:
		goto an
	case 112:
		goto ao
	case 113:
		goto ap
	case 114:
		goto aq
	case 115:
		goto ar
	case 116:
		goto as
	case 117:
		goto at
	case 118:
		goto au
	case 119:
		goto av
	case 120:
		goto aw
	case 121:
		goto ax
	case 122:
		goto ay
	case 123:
		goto az
	case 124:
		goto aA
	case 125:
		goto aB
	case 126:
		goto aC
	case 129:
		goto aD
	case 130:
		goto aE
	case 131:
		goto aF
	case 132:
		goto aG
	case 133:
		goto aH
	case 134:
		goto aI
	case 135:
		goto aJ
	case 136:
		goto aK
	case 137:
		goto aL
	case 138:
		goto aM
	case 139:
		goto aN
	case 140:
		goto aO
	case 141:
		goto aP
	case 142:
		goto aQ
	case 143:
		goto aR
	case 144:
		goto aS
	case 145, 146:
		goto aT
	case 147:
		goto aU
	case 148:
		goto aV
	case 149:
		goto aW
	case 150, 151:
		goto aX
	case 152:
		goto aY
	case 153:
		goto aZ
	case 154:
		goto a0
	case 155:
		goto a1
	case 156:
		goto a2
	case 157:
		goto a3
	case 158:
		goto a4
	case 159:
		goto a5
	case 160:
		goto a6
	case 161:
		goto a7
	case 162:
		goto a8
	case 163:
		goto a9
	case 164:
		goto ba
	case 165:
		goto bb
	case 166:
		goto bc
	case 167:
		goto bd
	case 168:
		goto be
	case 169, 178, 180, 188, 190, 200, 211, 214, 216, 218, 220, 266, 270, 297, 336, 337, 351, 380, 382, 386, 389, 399, 402, 506, 508, 556, 597:
		goto bf
	case 170:
		goto bg
	case 171:
		goto bh
	case 172:
		goto bi
	case 173:
		goto bj
	case 174:
		goto bk
	case 175:
		goto bl
	case 176:
		goto bm
	case 177:
		goto bn
	case 179:
		goto bo
	case 181:
		goto bp
	case 182:
		goto bq
	case 183:
		goto br
	case 184:
		goto bs
	case 185:
		goto bt
	case 186:
		goto bu
	case 187:
		goto bv
	case 189:
		goto bw
	case 191:
		goto bx
	case 192:
		goto by
	case 193:
		goto bz
	case 194:
		goto bA
	case 195:
		goto bB
	case 196:
		goto bC
	case 197:
		goto bD
	case 198:
		goto bE
	case 199:
		goto bF
	case 201:
		goto bG
	case 202:
		goto bH
	case 203:
		goto bI
	case 204:
		goto bJ
	case 205:
		goto bK
	case 206:
		goto bL
	case 207:
		goto bM
	case 208:
		goto bN
	case 209:
		goto bO
	case 210:
		goto bP
	case 212:
		goto bQ
	case 213:
		goto bR
	case 215:
		goto bS
	case 217, 219:
		goto bT
	case 221, 222:
		goto bU
	case 223:
		goto bV
	case 224:
		goto bW
	case 225:
		goto bX
	case 226:
		goto bY
	case 227:
		goto bZ
	case 228:
		goto b0
	case 229:
		goto b1
	case 230:
		goto b2
	case 231:
		goto b3
	case 232:
		goto b4
	case 233:
		goto b5
	case 234:
		goto b6
	case 235:
		goto b7
	case 236:
		goto b8
	case 237:
		goto b9
	case 238:
		goto ca
	case 239:
		goto cb
	case 240:
		goto cc
	case 241:
		goto cd
	case 242:
		goto ce
	case 243:
		goto cf
	case 244:
		goto cg
	case 245:
		goto ch
	case 246:
		goto ci
	case 247:
		goto cj
	case 248:
		goto ck
	case 249:
		goto cl
	case 250:
		goto cm
	case 251:
		goto cn
	case 252:
		goto co
	case 253:
		goto cp
	case 254:
		goto cq
	case 255:
		goto cr
	case 256:
		goto cs
	case 257:
		goto ct
	case 258:
		goto cu
	case 259:
		goto cv
	case 260:
		goto cw
	case 261:
		goto cx
	case 262:
		goto cy
	case 263:
		goto cz
	case 264:
		goto cA
	case 265:
		goto cB
	case 267:
		goto cC
	case 268:
		goto cD
	case 269:
		goto cE
	case 271, 272:
		goto cF
	case 273:
		goto cG
	case 274:
		goto cH
	case 275, 276:
		goto cI
	case 277:
		goto cJ
	case 278:
		goto cK
	case 279:
		goto cL
	case 280:
		goto cM
	case 281:
		goto cN
	case 282:
		goto cO
	case 283:
		goto cP
	case 284:
		goto cQ
	case 285:
		goto cR
	case 286, 287:
		goto cS
	case 288:
		goto cT
	case 289:
		goto cU
	case 290, 291:
		goto cV
	case 292:
		goto cW
	case 293:
		goto cX
	case 294:
		goto cY
	case 295:
		goto cZ
	case 296:
		goto c0
	case 298:
		goto c1
	case 299:
		goto c2
	case 300:
		goto c3
	case 301:
		goto c4
	case 302:
		goto c5
	case 303:
		goto c6
	case 304:
		goto c7
	case 305:
		goto c8
	case 306:
		goto c9
	case 307:
		goto da
	case 308:
		goto db
	case 309:
		goto dc
	case 310:
		goto dd
	case 311:
		goto de
	case 312:
		goto df
	case 313:
		goto dg
	case 314, 315:
		goto dh
	case 316:
		goto di
	case 317:
		goto dj
	case 318:
		goto dk
	case 319:
		goto dl
	case 320:
		goto dm
	case 321:
		goto dn
	case 322:
		goto do
	case 323:
		goto dp
	case 324:
		goto dq
	case 325:
		goto dr
	case 326:
		goto ds
	case 327:
		goto dt
	case 328:
		goto du
	case 329:
		goto dv
	case 330, 331:
		goto dw
	case 332:
		goto dx
	case 333:
		goto dy
	case 334:
		goto dz
	case 335:
		goto dA
	case 338:
		goto dB
	case 339:
		goto dC
	case 340:
		goto dD
	case 341:
		goto dE
	case 342:
		goto dF
	case 343:
		goto dG
	case 344:
		goto dH
	case 345:
		goto dI
	case 346:
		goto dJ
	case 347:
		goto dK
	case 348:
		goto dL
	case 349:
		goto dM
	case 350:
		goto dN
	case 352:
		goto dO
	case 353:
		goto dP
	case 354, 355, 357:
		goto dQ
	case 356:
		goto dR
	case 358:
		goto dS
	case 359:
		goto dT
	case 360:
		goto dU
	case 361:
		goto dV
	case 362:
		goto dW
	case 363:
		goto dX
	case 364:
		goto dY
	case 365:
		goto dZ
	case 366:
		goto d0
	case 367:
		goto d1
	case 368:
		goto d2
	case 369:
		goto d3
	case 370:
		goto d4
	case 371:
		goto d5
	case 372:
		goto d6
	case 373:
		goto d7
	case 374:
		goto d8
	case 375:
		goto d9
	case 376:
		goto ea
	case 377:
		goto eb
	case 378:
		goto ec
	case 379:
		goto ed
	case 381:
		goto ee
	case 383:
		goto ef
	case 384:
		goto eg
	case 385:
		goto eh
	case 387:
		goto ei
	case 388:
		goto ej
	case 390:
		goto ek
	case 391:
		goto el
	case 392:
		goto em
	case 393:
		goto en
	case 394:
		goto eo
	case 395:
		goto ep
	case 396:
		goto eq
	case 397:
		goto er
	case 398:
		goto es
	case 400:
		goto et
	case 401:
		goto eu
	case 403:
		goto ev
	case 404:
		goto ew
	case 405:
		goto ex
	case 406:
		goto ey
	case 407:
		goto ez
	case 408:
		goto eA
	case 409:
		goto eB
	case 410:
		goto eC
	case 411:
		goto eD
	case 412:
		goto eE
	case 413:
		goto eF
	case 414:
		goto eG
	case 415:
		goto eH
	case 416:
		goto eI
	case 417:
		goto eJ
	case 418:
		goto eK
	case 419:
		goto eL
	case 420:
		goto eM
	case 421:
		goto eN
	case 422:
		goto eO
	case 423:
		goto eP
	case 424:
		goto eQ
	case 425:
		goto eR
	case 426:
		goto eS
	case 427:
		goto eT
	case 428:
		goto eU
	case 429:
		goto eV
	case 430:
		goto eW
	case 431:
		goto eX
	case 432:
		goto eY
	case 433:
		goto eZ
	case 434:
		goto e0
	case 435:
		goto e1
	case 436:
		goto e2
	case 437:
		goto e3
	case 438:
		goto e4
	case 439:
		goto e5
	case 440:
		goto e6
	case 441:
		goto e7
	case 442:
		goto e8
	case 443:
		goto e9
	case 444:
		goto fa
	case 445:
		goto fb
	case 446:
		goto fc
	case 447:
		goto fd
	case 448:
		goto fe
	case 449:
		goto ff
	case 450:
		goto fg
	case 451:
		goto fh
	case 452:
		goto fi
	case 453:
		goto fj
	case 454:
		goto fk
	case 455:
		goto fl
	case 456:
		goto fm
	case 457:
		goto fn
	case 458:
		goto fo
	case 459:
		goto fp
	case 460:
		goto fq
	case 461:
		goto fr
	case 462:
		goto fs
	case 463:
		goto ft
	case 464:
		goto fu
	case 465:
		goto fv
	case 466:
		goto fw
	case 467:
		goto fx
	case 468:
		goto fy
	case 469:
		goto fz
	case 470:
		goto fA
	case 471:
		goto fB
	case 472:
		goto fC
	case 473:
		goto fD
	case 474:
		goto fE
	case 475:
		goto fF
	case 476:
		goto fG
	case 477:
		goto fH
	case 478:
		goto fI
	case 479:
		goto fJ
	case 480:
		goto fK
	case 481:
		goto fL
	case 482:
		goto fM
	case 483:
		goto fN
	case 484:
		goto fO
	case 485:
		goto fP
	case 486:
		goto fQ
	case 487:
		goto fR
	case 488:
		goto fS
	case 489:
		goto fT
	case 490:
		goto fU
	case 491:
		goto fV
	case 492:
		goto fW
	case 493:
		goto fX
	case 494:
		goto fY
	case 495:
		goto fZ
	case 496:
		goto f0
	case 497:
		goto f1
	case 498:
		goto f2
	case 499:
		goto f3
	case 500:
		goto f4
	case 501:
		goto f5
	case 502:
		goto f6
	case 503:
		goto f7
	case 504:
		goto f8
	case 505:
		goto f9
	case 507:
		goto ga
	case 509:
		goto gb
	case 510:
		goto gc
	case 511:
		goto gd
	case 512:
		goto ge
	case 513:
		goto gf
	case 514:
		goto gg
	case 515:
		goto gh
	case 516:
		goto gi
	case 517:
		goto gj
	case 518:
		goto gk
	case 519:
		goto gl
	case 520:
		goto gm
	case 521:
		goto gn
	case 522:
		goto gp
	case 523:
		goto gq
	case 524:
		goto gr
	case 525:
		goto gs
	case 526:
		goto gt
	case 527:
		goto gu
	case 528:
		goto gv
	case 529:
		goto gw
	case 530:
		goto gx
	case 531:
		goto gy
	case 532:
		goto gz
	case 533:
		goto gA
	case 534:
		goto gB
	case 535:
		goto gC
	case 536:
		goto gD
	case 537:
		goto gE
	case 538:
		goto gF
	case 539:
		goto gG
	case 540:
		goto gH
	case 541:
		goto gI
	case 542:
		goto gJ
	case 543:
		goto gK
	case 544:
		goto gL
	case 545:
		goto gM
	case 546:
		goto gN
	case 547:
		goto gO
	case 548:
		goto gP
	case 549:
		goto gQ
	case 550:
		goto gR
	case 551:
		goto gS
	case 552:
		goto gT
	case 553:
		goto gU
	case 554:
		goto gV
	case 555:
		goto gW
	case 557:
		goto gX
	case 558:
		goto gY
	case 559:
		goto gZ
	case 560:
		goto g0
	case 561:
		goto g1
	case 562:
		goto g2
	case 563:
		goto g3
	case 564:
		goto g4
	case 565:
		goto g5
	case 566:
		goto g6
	case 567:
		goto g7
	case 568:
		goto g8
	case 569:
		goto g9
	case 570:
		goto ha
	case 571:
		goto hb
	case 572:
		goto hc
	case 573:
		goto hd
	case 574:
		goto he
	case 575:
		goto hf
	case 576:
		goto hg
	case 577:
		goto hh
	case 578:
		goto hi
	case 579:
		goto hj
	case 580:
		goto hk
	case 581:
		goto hl
	case 582:
		goto hm
	case 583:
		goto hn
	case 584:
		goto ho
	case 585:
		goto hp
	case 586:
		goto hq
	case 587:
		goto hr
	case 588:
		goto hs
	case 589:
		goto ht
	case 590:
		goto hu
	case 591:
		goto hv
	case 592:
		goto hw
	case 593:
		goto hx
	case 594:
		goto hy
	case 595:
		goto hz
	case 596:
		goto hA
	case 598:
		goto hB
	case 599:
		goto hC
	case 600:
		goto hD
	case 601:
		goto hE
	case 602:
		goto hF
	case 603:
		goto hG
	case 604:
		goto hH
	case 605:
		goto hI
	case 606:
		goto hJ
	case 607:
		goto hK
	case 608:
		goto hL
	case 609:
		goto hM
	case 610:
		goto hN
	case 611:
		goto hO
	case 612:
		goto hP
	case 613:
		goto hQ
	case 614:
		goto hR
	case 615:
		goto hS
	case 616:
		goto hT
	case 617:
		goto hU
	case 618:
		goto hV
	case 619:
		goto hW
	case 620:
		goto hX
	case 621:
		goto hY
	case 622:
		goto hZ
	case 623:
		goto h0
	case 624:
		goto h1
	case 625:
		goto h2
	case 626:
		goto h3
	case 627:
		goto h4
	case 628:
		goto h5
	case 629:
		goto h6
	case 630:
		goto h7
	case 631:
		goto h8
	case 632:
		goto h9
	case 633:
		goto ia
	}
a:
	fs = b - j<<2
	*(*int32)(unsafe.Add(a, uint32(fs)+4)) = c
	ft = fs + 4
	bP = 1
	bQ = f - j<<(uint(bP)%32)
	fu = int32(*(*int16)(unsafe.Add(a, uint32(bQ))))
	Gq = int32(*(*int16)(unsafe.Add(a, uint32(aB<<(uint(bP)%32))+uint32(_consts[20]))))
	fv = (Gq - 185) << (uint(bP) % 32)
	Gr = int32(*(*int16)(unsafe.Add(a, uint32(fv)+uint32(_consts[21]))))
	bR = fu + Gr
	if 11085 < uint32(bR) {
		goto p
	}
	Gs = int32(*(*uint16)(unsafe.Add(a, uint32(bR<<1)+uint32(_consts[17]))))
	if Gs != fu&65535 {
		goto p
	}
	Gt = int32(*(*int16)(unsafe.Add(a, uint32(bR<<1)+uint32(_consts[18]))))
	aO = ft
	aP = Gt
	aQ = bQ
	aR = t
	aS = e
	aT = T
k:
	aw = aO
	i = aP
	E = aQ + 2
	x = aR
	s = g
	a0 = b9
	e = aS
	ax = ca
	T = aT
	goto J
q:
	f4 = f2 - bW<<1
	if av != f4 {
		goto ib
	}
ic:
	if d+1008 != av {
		goto id
	}
ie:
	if d+80 != bX {
		goto ig
	}
ih:
	m.G0 = d + 1424
	return f3
r:
	Fn11465(m, f0, d+1420)
	a = m.M
	GQ = m.ExcPending
	if GQ != 0 {
		goto b
	}
	f1 = fU
	bW = fV
	f2 = fW
	av = fX
	f3 = fY
	bX = fZ
	goto q
s:
	GP = int32(*(*uint8)(unsafe.Add(a, uint32(fQ)+uint32(_consts[16]))))
	fU = fN
	fV = fO
	fW = fP
	fX = fR
	fY = fS
	fZ = fT
	f0 = GP
	goto r
d:
	if o == -2 {
		f1 = k
		bW = l
		f2 = n
		av = p
		f3 = q
		bX = r
		goto q
	}
	if 412 < uint32(o) {
		fU = k
		fV = l
		fW = n
		fX = p
		fY = q
		fZ = r
		f0 = 2
		goto r
	}
	fN = k
	fO = l
	fP = n
	fQ = o
	fR = p
	fS = q
	fT = r
	goto s
t:
	k = fH
	l = 0
	n = fI
	o = fJ
	p = fK
	q = fM
	r = fL
	goto d
g:
	Fn11852(m, 8898144)
	a = m.M
	GO = m.ExcPending
	if GO != 0 {
		goto b
	}
	fH = aU
	fI = aV
	fJ = aW
	fK = aX
	fL = aY
	fM = 2
	goto t
ii:
	fH = at - 4
	fI = au
	fJ = C
	fK = g
	fL = D
	fM = 1
	goto t
e:
	at = Q + 4
	fB = R
	au = S
ij:
	fC = fB << 1
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(fC)+uint32(_consts[15]))))
	if bU == 64583 {
		goto l
	}
	if 11085 < uint32((bU+1)&65535) {
		goto l
	}
	bV = 1
	fD = (base.I32_extend16_s(bU) + bV) << (uint(bV) % 32)
	GJ = int32(*(*uint16)(unsafe.Add(a, uint32(fD)+uint32(_consts[17]))))
	if GJ != bV {
		goto l
	}
	fE = int32(*(*int16)(unsafe.Add(a, uint32(fD)+uint32(_consts[18]))))
	if 0 < fE {
		goto ik
	}
l:
	if au == g {
		goto ii
	}
	GK = int32(*(*int16)(unsafe.Add(a, uint32(fC)+uint32(_consts[22]))))
	fF = at - 4
	Fn11465(m, GK, fF)
	a = m.M
	GL = m.ExcPending
	if GL != 0 {
		goto b
	}
	fG = au - 2
	GM = int32(*(*int16)(unsafe.Add(a, uint32(fG))))
	at = fF
	fB = GM
	au = fG
	goto ij
c:
	fA = f - j<<1
	GI = int32(*(*int16)(unsafe.Add(a, uint32(fA))))
	Q = b - j<<2
	R = GI
	S = fA
	C = t
	D = e
	goto e
aV:
	GF = *(*int32)(unsafe.Add(a, _consts[23]))
	GG = Fn9980(m, GF, 8815650, 0)
	a = m.M
	GH = m.ExcPending
	if GH != 0 {
		goto b
	}
	goto c
u:
	switch T {
	case 0:
		goto il
	default:
		Q = b
		R = i
		S = f
		C = w
		D = e
		goto e
	case 3:
		goto im
	}
v:
	if uint32(aN) <= 412 {
		goto in
	}
	fw = 2
io:
	bT = fw
	w = aN
	goto u
ip:
	bS = -2
	if af == bS {
		bT = bS
		w = bS
		goto u
	}
	aN = af
	goto v
j:
	cg = int32(*(*int16)(unsafe.Add(a, uint32(cb)+uint32(_consts[24]))))
	if cg == 0 {
		goto ip
	}
	t = af
	aB = cg
	goto T
iq:
	k = b6
	l = 0
	n = b8
	o = x
	p = U
	q = b7
	r = e
	goto d
K:
	if 9999 < ax {
		aU = aw
		aV = E
		aW = x
		aX = s
		aY = e
		goto g
	}
	b3 = 10000
	if b3 <= a1 {
		goto ir
	}
	ae = a1
is:
	U = Fn27977(m, ae*6|3)
	a = m.M
	if U == 0 {
		aU = aw
		aV = E
		aW = x
		aX = s
		aY = e
		goto g
	}
	a2 = 1
	ay = (E-s)>>(uint(a2)%32) + a2
	b4 = ay << (uint(a2) % 32)
	if b4 != 0 {
		goto it
	}
iu:
	f7 = base.I32_div_s(ae<<1|3, int32(4))
	b5 = 2
	a3 = U + f7<<(uint(b5)%32)
	a4 = ay << (uint(b5) % 32)
	if a4 != 0 {
		goto iv
	}
iw:
	if d+1008 != s {
		goto ix
	}
iy:
	b6 = a3 + a4 - 4
	b7 = 1
	b8 = U + ay<<(uint(b7)%32) - 2
	if ae <= ay {
		goto iq
	}
	b = b6
	f = b8
	g = U
	b9 = a3
	ca = ae
	goto L
ir:
	ae = b3
	goto is
it:
	base.MemoryCopy(m, U, s, b4)
	goto iu
iv:
	base.MemoryCopy(m, a3, a0, a4)
	goto iw
ix:
	Fn27978(m, s)
	a = m.M
	goto iy
M:
	k = b
	l = 0
	n = f
	o = x
	p = g
	q = 0
	r = e
	goto d
N:
	f8 = m.G0
	a5 = f8 - 16
	m.G0 = a5
	f9 = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if f9 == 1 {
		goto iz
	}
iA:
	gd = Fn11481(m, a5, d+1420)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto b
	}
	m.G0 = a5 + 16
	F = gd
	goto O
iz:
	ga = 0
	*(*uint8)(unsafe.Add(a, _consts[25])) = uint8(ga)
	gb = 25635608
	gc = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = gc + 1
	goto iA
b:
	return 0
P:
	cd = 0
	V = cd
	az = cd
	goto o
Q:
	Q = b
	R = i
	S = f
	C = 257
	D = e
	goto e
R:
	gh = *(*int32)(unsafe.Add(a, uint32(d)+1420))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gh
	aO = b + 4
	aP = aA
	aQ = f
	aR = -2
	aS = e
	aT = T - base.B2i32(T != 0)
	goto k
S:
	aN = V
	goto v
ia:
	Gn = *(*int32)(unsafe.Add(a, uint32(b)))
	Go = Fn9666(m, 264, Gn)
	a = m.M
	Gp = m.ExcPending
	if Gp != 0 {
		goto b
	}
	c = Go
	goto a
h9:
	Gj = *(*int32)(unsafe.Add(a, uint32(b-8)))
	Gk = *(*int32)(unsafe.Add(a, uint32(b)))
	Gl = Fn9667(m, 524, Gj, Gk)
	a = m.M
	Gm = m.ExcPending
	if Gm != 0 {
		goto b
	}
	c = Gl
	goto a
h8:
	Gi = *(*int32)(unsafe.Add(a, uint32(b)))
	c = Gi
	goto a
h7:
	Gf = *(*int32)(unsafe.Add(a, uint32(b)))
	fr = Fn9666(m, 268, Gf)
	a = m.M
	Gg = m.ExcPending
	if Gg != 0 {
		goto b
	}
	Gh = 16
	*(*uint16)(unsafe.Add(a, uint32(fr)+2)) = uint16(Gh)
	c = fr
	goto a
h6:
	Gc = *(*int32)(unsafe.Add(a, uint32(b)))
	fq = Fn9666(m, 268, Gc)
	a = m.M
	Gd = m.ExcPending
	if Gd != 0 {
		goto b
	}
	Ge = 8
	*(*uint16)(unsafe.Add(a, uint32(fq)+2)) = uint16(Ge)
	c = fq
	goto a
h5:
	F9 = *(*int32)(unsafe.Add(a, uint32(b-4)))
	fp = Fn9666(m, 268, F9)
	a = m.M
	Ga = m.ExcPending
	if Ga != 0 {
		goto b
	}
	Gb = 1
	*(*uint16)(unsafe.Add(a, uint32(fp)+2)) = uint16(Gb)
	c = fp
	goto a
h4:
	F6 = *(*int32)(unsafe.Add(a, uint32(b)))
	fo = Fn9666(m, 268, F6)
	a = m.M
	F7 = m.ExcPending
	if F7 != 0 {
		goto b
	}
	F8 = 4
	*(*uint16)(unsafe.Add(a, uint32(fo)+2)) = uint16(F8)
	c = fo
	goto a
h3:
	F3 = *(*int32)(unsafe.Add(a, uint32(b)))
	fn = Fn9666(m, 268, F3)
	a = m.M
	F4 = m.ExcPending
	if F4 != 0 {
		goto b
	}
	F5 = 2
	*(*uint16)(unsafe.Add(a, uint32(fn)+2)) = uint16(F5)
	c = fn
	goto a
h2:
	F0 = *(*int32)(unsafe.Add(a, uint32(b-4)))
	F1 = Fn9666(m, 263, F0)
	a = m.M
	F2 = m.ExcPending
	if F2 != 0 {
		goto b
	}
	c = F1
	goto a
h1:
	FZ = *(*int32)(unsafe.Add(a, uint32(b-8)))
	c = FZ
	goto a
h0:
	FW = *(*int32)(unsafe.Add(a, uint32(b)))
	FX = Fn9666(m, 256, FW)
	a = m.M
	FY = m.ExcPending
	if FY != 0 {
		goto b
	}
	c = FX
	goto a
hZ:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	FH = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if FH == 4 {
		goto iB
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	FL = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ac = FL + 1
	FM = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if FM&64 != 0 {
		goto w
	}
	FN = *(*int32)(unsafe.Add(a, uint32(v)))
	if FN != 1 {
		goto w
	}
	aq = Fn9490(m, v, 1, ac, 24)
	a = m.M
	FO = m.ExcPending
	if FO != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = ac
	FP = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = FP & -513
	ar = aq
x:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ar
	if ac != 0 {
		goto iC
	}
iD:
	FU = *(*int32)(unsafe.Add(a, uint32(u)+8))
	FV = 45
	*(*uint8)(unsafe.Add(a, uint32(FU)+16)) = uint8(FV)
y:
	c = u
	goto a
hY:
	FG = *(*int32)(unsafe.Add(a, uint32(b)))
	c = FG
	goto a
hX:
	FF = *(*int32)(unsafe.Add(a, uint32(b)))
	c = FF
	goto a
hW:
	FE = *(*int32)(unsafe.Add(a, uint32(b-4)))
	c = FE
	goto a
hV:
	Fy = *(*int32)(unsafe.Add(a, uint32(b-16)))
	Fz = Fn9666(m, 256, Fy)
	a = m.M
	FA = m.ExcPending
	if FA != 0 {
		goto b
	}
	FB = *(*int32)(unsafe.Add(a, uint32(b-8)))
	fj = Fn9667(m, 512, Fz, FB)
	a = m.M
	FC = m.ExcPending
	if FC != 0 {
		goto b
	}
	FD = 1
	*(*uint16)(unsafe.Add(a, uint32(fj)+2)) = uint16(FD)
	c = fj
	goto a
hU:
	Fv = *(*int32)(unsafe.Add(a, uint32(b-4)))
	fi = Fn9666(m, 256, Fv)
	a = m.M
	Fw = m.ExcPending
	if Fw != 0 {
		goto b
	}
	Fx = 1
	*(*uint16)(unsafe.Add(a, uint32(fi)+2)) = uint16(Fx)
	c = fi
	goto a
hT:
	Fs = *(*int32)(unsafe.Add(a, uint32(b-4)))
	fh = Fn9666(m, 256, Fs)
	a = m.M
	Ft = m.ExcPending
	if Ft != 0 {
		goto b
	}
	Fu = 2
	*(*uint16)(unsafe.Add(a, uint32(fh)+2)) = uint16(Fu)
	c = fh
	goto a
hS:
	Fm = *(*int32)(unsafe.Add(a, uint32(b-8)))
	Fn = Fn9666(m, 256, Fm)
	a = m.M
	Fo = m.ExcPending
	if Fo != 0 {
		goto b
	}
	Fp = *(*int32)(unsafe.Add(a, uint32(b)))
	Fq = Fn9667(m, 514, Fn, Fp)
	a = m.M
	Fr = m.ExcPending
	if Fr != 0 {
		goto b
	}
	c = Fq
	goto a
hR:
	Fg = *(*int32)(unsafe.Add(a, uint32(b-8)))
	Fh = Fn9666(m, 256, Fg)
	a = m.M
	Fi = m.ExcPending
	if Fi != 0 {
		goto b
	}
	Fj = *(*int32)(unsafe.Add(a, uint32(b)))
	Fk = Fn9667(m, 513, Fh, Fj)
	a = m.M
	Fl = m.ExcPending
	if Fl != 0 {
		goto b
	}
	c = Fk
	goto a
hQ:
	Fa = *(*int32)(unsafe.Add(a, uint32(b-12)))
	Fb = Fn9666(m, 256, Fa)
	a = m.M
	Fc = m.ExcPending
	if Fc != 0 {
		goto b
	}
	Fd = *(*int32)(unsafe.Add(a, uint32(b-4)))
	Fe = Fn9667(m, 512, Fb, Fd)
	a = m.M
	Ff = m.ExcPending
	if Ff != 0 {
		goto b
	}
	c = Fe
	goto a
hP:
	E7 = *(*int32)(unsafe.Add(a, uint32(b)))
	E8 = Fn9666(m, 256, E7)
	a = m.M
	E9 = m.ExcPending
	if E9 != 0 {
		goto b
	}
	c = E8
	goto a
hO:
	E3 = *(*int32)(unsafe.Add(a, uint32(b-4)))
	E4 = *(*int32)(unsafe.Add(a, uint32(b)))
	E5 = Fn9676(m, 130, E3, E4)
	a = m.M
	E6 = m.ExcPending
	if E6 != 0 {
		goto b
	}
	c = E5
	goto a
hN:
	E0 = *(*int32)(unsafe.Add(a, uint32(b)))
	E1 = Fn9675(m, 130, E0)
	a = m.M
	E2 = m.ExcPending
	if E2 != 0 {
		goto b
	}
	c = E1
	goto a
hM:
	EW = *(*int32)(unsafe.Add(a, uint32(b-4)))
	EX = *(*int32)(unsafe.Add(a, uint32(b)))
	EY = Fn9678(m, EW, EX)
	a = m.M
	EZ = m.ExcPending
	if EZ != 0 {
		goto b
	}
	c = EY
	goto a
hL:
	ES = *(*int32)(unsafe.Add(a, uint32(b-4)))
	ET = *(*int32)(unsafe.Add(a, uint32(b)))
	EU = Fn9678(m, ES, ET)
	a = m.M
	EV = m.ExcPending
	if EV != 0 {
		goto b
	}
	c = EU
	goto a
hK:
	fg = b - 4
	EN = *(*int32)(unsafe.Add(a, uint32(fg)))
	EO = 1
	*(*uint16)(unsafe.Add(a, uint32(EN)+2)) = uint16(EO)
	EP = *(*int32)(unsafe.Add(a, uint32(fg)))
	EQ = Fn9667(m, 526, EP, 0)
	a = m.M
	ER = m.ExcPending
	if ER != 0 {
		goto b
	}
	c = EQ
	goto a
hJ:
	ff = b - 4
	EH = *(*int32)(unsafe.Add(a, uint32(ff)))
	EI = 1
	*(*uint16)(unsafe.Add(a, uint32(EH)+2)) = uint16(EI)
	EJ = *(*int32)(unsafe.Add(a, uint32(ff)))
	EK = *(*int32)(unsafe.Add(a, uint32(b-20)))
	EL = Fn9667(m, 526, EJ, EK)
	a = m.M
	EM = m.ExcPending
	if EM != 0 {
		goto b
	}
	c = EL
	goto a
hI:
	EE = *(*int32)(unsafe.Add(a, uint32(b)))
	EF = Fn9666(m, 258, EE)
	a = m.M
	EG = m.ExcPending
	if EG != 0 {
		goto b
	}
	c = EF
	goto a
hH:
	EB = *(*int32)(unsafe.Add(a, uint32(b)))
	fe = Fn9667(m, 526, EB, 0)
	a = m.M
	EC = m.ExcPending
	if EC != 0 {
		goto b
	}
	ED = 1
	*(*uint16)(unsafe.Add(a, uint32(fe)+2)) = uint16(ED)
	c = fe
	goto a
hG:
	Ex = *(*int32)(unsafe.Add(a, uint32(b)))
	Ey = *(*int32)(unsafe.Add(a, uint32(b-12)))
	fd = Fn9667(m, 526, Ex, Ey)
	a = m.M
	Ez = m.ExcPending
	if Ez != 0 {
		goto b
	}
	EA = 1
	*(*uint16)(unsafe.Add(a, uint32(fd)+2)) = uint16(EA)
	c = fd
	goto a
hF:
	Eu = *(*int32)(unsafe.Add(a, uint32(b)))
	Ev = Fn9667(m, 526, Eu, 0)
	a = m.M
	Ew = m.ExcPending
	if Ew != 0 {
		goto b
	}
	c = Ev
	goto a
hE:
	Eq = *(*int32)(unsafe.Add(a, uint32(b)))
	Er = *(*int32)(unsafe.Add(a, uint32(b-8)))
	Es = Fn9667(m, 526, Eq, Er)
	a = m.M
	Et = m.ExcPending
	if Et != 0 {
		goto b
	}
	c = Es
	goto a
hD:
	En = *(*int32)(unsafe.Add(a, uint32(b)))
	Eo = Fn9675(m, 129, En)
	a = m.M
	Ep = m.ExcPending
	if Ep != 0 {
		goto b
	}
	c = Eo
	goto a
hC:
	Ej = *(*int32)(unsafe.Add(a, uint32(b-8)))
	Ek = *(*int32)(unsafe.Add(a, uint32(b)))
	El = Fn9678(m, Ej, Ek)
	a = m.M
	Em = m.ExcPending
	if Em != 0 {
		goto b
	}
	c = El
	goto a
hB:
	Ei = *(*int32)(unsafe.Add(a, uint32(b)))
	c = Ei
	goto a
hA:
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	bO = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if bO == 0 {
		c = ao
		goto a
	}
	fc = ao + 8
	Eh = *(*int32)(unsafe.Add(a, uint32(fc+bO<<2)))
	if Eh != 0 {
		c = ao
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(fc))) = bO - 1
	c = ao
	goto a
hz:
	Ee = *(*int32)(unsafe.Add(a, uint32(b)))
	Ef = Fn9666(m, 256, Ee)
	a = m.M
	Eg = m.ExcPending
	if Eg != 0 {
		goto b
	}
	c = Ef
	goto a
hy:
	Ed = *(*int32)(unsafe.Add(a, uint32(b-4)))
	c = Ed
	goto a
hx:
	Ec = *(*int32)(unsafe.Add(a, uint32(b)))
	c = Ec
	goto a
hw:
	D9 = *(*int32)(unsafe.Add(a, uint32(b)))
	Ea = Fn9666(m, 256, D9)
	a = m.M
	Eb = m.ExcPending
	if Eb != 0 {
		goto b
	}
	c = Ea
	goto a
hv:
	D8 = *(*int32)(unsafe.Add(a, uint32(b-4)))
	c = D8
	goto a
hu:
	D7 = *(*int32)(unsafe.Add(a, uint32(b)))
	c = D7
	goto a
ht:
	D3 = *(*int32)(unsafe.Add(a, uint32(b-8)))
	D4 = *(*int32)(unsafe.Add(a, uint32(b)))
	D5 = Fn9667(m, 515, D3, D4)
	a = m.M
	D6 = m.ExcPending
	if D6 != 0 {
		goto b
	}
	c = D5
	goto a
hs:
	DZ = *(*int32)(unsafe.Add(a, uint32(b-8)))
	D0 = *(*int32)(unsafe.Add(a, uint32(b)))
	D1 = Fn9667(m, 515, DZ, D0)
	a = m.M
	D2 = m.ExcPending
	if D2 != 0 {
		goto b
	}
	c = D1
	goto a
hr:
	DV = *(*int32)(unsafe.Add(a, uint32(b-8)))
	DW = *(*int32)(unsafe.Add(a, uint32(b)))
	DX = Fn9667(m, 514, DV, DW)
	a = m.M
	DY = m.ExcPending
	if DY != 0 {
		goto b
	}
	c = DX
	goto a
hq:
	DR = *(*int32)(unsafe.Add(a, uint32(b-8)))
	DS = *(*int32)(unsafe.Add(a, uint32(b)))
	DT = Fn9667(m, 513, DR, DS)
	a = m.M
	DU = m.ExcPending
	if DU != 0 {
		goto b
	}
	c = DT
	goto a
hp:
	DN = *(*int32)(unsafe.Add(a, uint32(b-12)))
	DO = *(*int32)(unsafe.Add(a, uint32(b-4)))
	DP = Fn9667(m, 512, DN, DO)
	a = m.M
	DQ = m.ExcPending
	if DQ != 0 {
		goto b
	}
	c = DP
	goto a
ho:
	DK = *(*int32)(unsafe.Add(a, uint32(b)))
	DL = Fn9666(m, 256, DK)
	a = m.M
	DM = m.ExcPending
	if DM != 0 {
		goto b
	}
	c = DL
	goto a
hn:
	DG = *(*int32)(unsafe.Add(a, uint32(b-8)))
	DH = *(*int32)(unsafe.Add(a, uint32(b)))
	DI = Fn9667(m, 515, DG, DH)
	a = m.M
	DJ = m.ExcPending
	if DJ != 0 {
		goto b
	}
	c = DI
	goto a
hm:
	DC = *(*int32)(unsafe.Add(a, uint32(b-8)))
	DD = *(*int32)(unsafe.Add(a, uint32(b)))
	DE = Fn9667(m, 515, DC, DD)
	a = m.M
	DF = m.ExcPending
	if DF != 0 {
		goto b
	}
	c = DE
	goto a
hl:
	Dz = *(*int32)(unsafe.Add(a, uint32(b)))
	DA = Fn9666(m, 256, Dz)
	a = m.M
	DB = m.ExcPending
	if DB != 0 {
		goto b
	}
	c = DA
	goto a
hk:
	Dy = *(*int32)(unsafe.Add(a, uint32(b-4)))
	c = Dy
	goto a
hj:
	Dx = *(*int32)(unsafe.Add(a, uint32(b)))
	c = Dx
	goto a
hi:
	Dt = *(*int32)(unsafe.Add(a, uint32(b-8)))
	Du = *(*int32)(unsafe.Add(a, uint32(b)))
	Dv = Fn9667(m, 514, Dt, Du)
	a = m.M
	Dw = m.ExcPending
	if Dw != 0 {
		goto b
	}
	c = Dv
	goto a
hh:
	Dp = *(*int32)(unsafe.Add(a, uint32(b-8)))
	Dq = *(*int32)(unsafe.Add(a, uint32(b)))
	Dr = Fn9667(m, 513, Dp, Dq)
	a = m.M
	Ds = m.ExcPending
	if Ds != 0 {
		goto b
	}
	c = Dr
	goto a
hg:
	Do = *(*int32)(unsafe.Add(a, uint32(b)))
	c = Do
	goto a
hf:
	Dn = *(*int32)(unsafe.Add(a, uint32(b)))
	c = Dn
	goto a
he:
	Dm = *(*int32)(unsafe.Add(a, uint32(b)))
	c = Dm
	goto a
hd:
	Dh = *(*int32)(unsafe.Add(a, uint32(b-12)))
	Di = *(*int32)(unsafe.Add(a, uint32(b-4)))
	Dj = *(*int32)(unsafe.Add(a, uint32(b)))
	Dk = Fn9670(m, 769, Dh, Di, Dj)
	a = m.M
	Dl = m.ExcPending
	if Dl != 0 {
		goto b
	}
	c = Dk
	goto a
hc:
	Dc = *(*int32)(unsafe.Add(a, uint32(b-12)))
	Dd = *(*int32)(unsafe.Add(a, uint32(b-4)))
	De = *(*int32)(unsafe.Add(a, uint32(b)))
	Df = Fn9670(m, 768, Dc, Dd, De)
	a = m.M
	Dg = m.ExcPending
	if Dg != 0 {
		goto b
	}
	c = Df
	goto a
hb:
	C8 = *(*int32)(unsafe.Add(a, uint32(b-12)))
	C9 = *(*int32)(unsafe.Add(a, uint32(b-4)))
	Da = Fn9667(m, 512, C8, C9)
	a = m.M
	Db = m.ExcPending
	if Db != 0 {
		goto b
	}
	c = Da
	goto a
ha:
	C5 = *(*int32)(unsafe.Add(a, uint32(b)))
	C6 = Fn9666(m, 256, C5)
	a = m.M
	C7 = m.ExcPending
	if C7 != 0 {
		goto b
	}
	c = C6
	goto a
g9:
	C4 = *(*int32)(unsafe.Add(a, uint32(b)))
	c = C4
	goto a
g8:
	C3 = *(*int32)(unsafe.Add(a, uint32(b)))
	c = C3
	goto a
g7:
	C2 = *(*int32)(unsafe.Add(a, uint32(b-4)))
	c = C2
	goto a
g6:
	C1 = *(*int32)(unsafe.Add(a, uint32(b)))
	c = C1
	goto a
g5:
	C0 = *(*int32)(unsafe.Add(a, uint32(b)))
	c = C0
	goto a
g4:
	CZ = *(*int32)(unsafe.Add(a, uint32(b)))
	c = CZ
	goto a
g3:
	CY = *(*int32)(unsafe.Add(a, uint32(b)))
	c = CY
	goto a
g2:
	CX = *(*int32)(unsafe.Add(a, uint32(b)))
	c = CX
	goto a
g1:
	CW = *(*int32)(unsafe.Add(a, uint32(b)))
	c = CW
	goto a
g0:
	aM = *(*int32)(unsafe.Add(a, uint32(b-4)))
	CU = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	if CU != 515 {
		c = aM
		goto a
	}
	CV = 1
	*(*uint16)(unsafe.Add(a, uint32(aM)+2)) = uint16(CV)
	c = aM
	goto a
gZ:
	CT = *(*int32)(unsafe.Add(a, uint32(b)))
	c = CT
	goto a
gY:
	CS = *(*int32)(unsafe.Add(a, uint32(b)))
	c = CS
	goto a
gX:
	CR = *(*int32)(unsafe.Add(a, uint32(b)))
	c = CR
	goto a
gW:
	CN = *(*int32)(unsafe.Add(a, uint32(b-16)))
	CO = *(*int32)(unsafe.Add(a, uint32(b-4)))
	CP = Fn9667(m, 517, CN, CO)
	a = m.M
	CQ = m.ExcPending
	if CQ != 0 {
		goto b
	}
	c = CP
	goto a
gV:
	CJ = *(*int32)(unsafe.Add(a, uint32(b-16)))
	CK = *(*int32)(unsafe.Add(a, uint32(b-4)))
	CL = Fn9667(m, 517, CJ, CK)
	a = m.M
	CM = m.ExcPending
	if CM != 0 {
		goto b
	}
	c = CL
	goto a
gU:
	CF = *(*int32)(unsafe.Add(a, uint32(b-8)))
	CG = *(*int32)(unsafe.Add(a, uint32(b)))
	CH = Fn9665(m, CF, CG)
	a = m.M
	CI = m.ExcPending
	if CI != 0 {
		goto b
	}
	c = CH
	goto a
gT:
	CB = *(*int32)(unsafe.Add(a, uint32(b-8)))
	CC = *(*int32)(unsafe.Add(a, uint32(b)))
	CD = Fn9665(m, CB, CC)
	a = m.M
	CE = m.ExcPending
	if CE != 0 {
		goto b
	}
	c = CD
	goto a
gS:
	fb = Fn9669(m, 0)
	a = m.M
	Cz = m.ExcPending
	if Cz != 0 {
		goto b
	}
	CA = 349
	*(*uint16)(unsafe.Add(a, uint32(fb)+2)) = uint16(CA)
	c = fb
	goto a
gR:
	fa = Fn9669(m, 0)
	a = m.M
	Cx = m.ExcPending
	if Cx != 0 {
		goto b
	}
	Cy = 354
	*(*uint16)(unsafe.Add(a, uint32(fa)+2)) = uint16(Cy)
	c = fa
	goto a
gQ:
	e9 = Fn9669(m, 0)
	a = m.M
	Cv = m.ExcPending
	if Cv != 0 {
		goto b
	}
	Cw = 353
	*(*uint16)(unsafe.Add(a, uint32(e9)+2)) = uint16(Cw)
	c = e9
	goto a
gP:
	e8 = Fn9669(m, 0)
	a = m.M
	Ct = m.ExcPending
	if Ct != 0 {
		goto b
	}
	Cu = 352
	*(*uint16)(unsafe.Add(a, uint32(e8)+2)) = uint16(Cu)
	c = e8
	goto a
gO:
	e7 = Fn9669(m, 0)
	a = m.M
	Cr = m.ExcPending
	if Cr != 0 {
		goto b
	}
	Cs = 351
	*(*uint16)(unsafe.Add(a, uint32(e7)+2)) = uint16(Cs)
	c = e7
	goto a
gN:
	e6 = Fn9669(m, 0)
	a = m.M
	Cp = m.ExcPending
	if Cp != 0 {
		goto b
	}
	Cq = 350
	*(*uint16)(unsafe.Add(a, uint32(e6)+2)) = uint16(Cq)
	c = e6
	goto a
gM:
	e5 = Fn9669(m, 0)
	a = m.M
	Cn = m.ExcPending
	if Cn != 0 {
		goto b
	}
	Co = 348
	*(*uint16)(unsafe.Add(a, uint32(e5)+2)) = uint16(Co)
	c = e5
	goto a
gL:
	e4 = Fn9669(m, 0)
	a = m.M
	Cl = m.ExcPending
	if Cl != 0 {
		goto b
	}
	Cm = 347
	*(*uint16)(unsafe.Add(a, uint32(e4)+2)) = uint16(Cm)
	c = e4
	goto a
gK:
	e3 = Fn9669(m, 0)
	a = m.M
	Cj = m.ExcPending
	if Cj != 0 {
		goto b
	}
	Ck = 346
	*(*uint16)(unsafe.Add(a, uint32(e3)+2)) = uint16(Ck)
	c = e3
	goto a
gJ:
	Cg = *(*int32)(unsafe.Add(a, uint32(b)))
	Ch = Fn9666(m, 257, Cg)
	a = m.M
	Ci = m.ExcPending
	if Ci != 0 {
		goto b
	}
	c = Ch
	goto a
gI:
	Cf = *(*int32)(unsafe.Add(a, uint32(b)))
	c = Cf
	goto a
gH:
	Ce = *(*int32)(unsafe.Add(a, uint32(b)))
	c = Ce
	goto a
gG:
	Cd = *(*int32)(unsafe.Add(a, uint32(b)))
	c = Cd
	goto a
gF:
	Cc = *(*int32)(unsafe.Add(a, uint32(b-4)))
	c = Cc
	goto a
gE:
	B9 = *(*int32)(unsafe.Add(a, _consts[10]))
	Ca = Fn9663(m, B9)
	a = m.M
	Cb = m.ExcPending
	if Cb != 0 {
		goto b
	}
	c = Ca
	goto a
gD:
	B8 = *(*int32)(unsafe.Add(a, uint32(b-4)))
	c = B8
	goto a
gC:
	B7 = *(*int32)(unsafe.Add(a, uint32(b)))
	c = B7
	goto a
gB:
	B6 = *(*int32)(unsafe.Add(a, uint32(b)))
	c = B6
	goto a
gA:
	B5 = *(*int32)(unsafe.Add(a, uint32(b-4)))
	c = B5
	goto a
gz:
	B4 = *(*int32)(unsafe.Add(a, uint32(b)))
	c = B4
	goto a
gy:
	e2 = *(*int32)(unsafe.Add(a, uint32(b-4)))
	B3 = 3
	*(*uint16)(unsafe.Add(a, uint32(e2)+2)) = uint16(B3)
	c = e2
	goto a
gx:
	e1 = *(*int32)(unsafe.Add(a, uint32(b-4)))
	B2 = 2
	*(*uint16)(unsafe.Add(a, uint32(e1)+2)) = uint16(B2)
	c = e1
	goto a
gw:
	B1 = *(*int32)(unsafe.Add(a, uint32(b)))
	c = B1
	goto a
gv:
	BZ = Fn9674(m, 128)
	a = m.M
	B0 = m.ExcPending
	if B0 != 0 {
		goto b
	}
	c = BZ
	goto a
gu:
	BY = *(*int32)(unsafe.Add(a, uint32(b)))
	c = BY
	goto a
gt:
	BX = *(*int32)(unsafe.Add(a, uint32(b)))
	c = BX
	goto a
gs:
	BU = *(*int32)(unsafe.Add(a, _consts[10]))
	BV = Fn9663(m, BU)
	a = m.M
	BW = m.ExcPending
	if BW != 0 {
		goto b
	}
	c = BV
	goto a
gr:
	BT = *(*int32)(unsafe.Add(a, uint32(b-4)))
	c = BT
	goto a
gq:
	BS = *(*int32)(unsafe.Add(a, uint32(b)))
	c = BS
	goto a
gp:
	BR = *(*int32)(unsafe.Add(a, uint32(b)))
	c = BR
	goto a
gn:
	BQ = *(*int32)(unsafe.Add(a, uint32(b)))
	c = BQ
	goto a
gm:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 6
	BJ = *(*int32)(unsafe.Add(a, _consts[14]))
	BK = *(*int32)(unsafe.Add(a, uint32(BJ)+84))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = BK
	eX = d + 56
	BL = *(*int32)(unsafe.Add(a, _consts[26]))
	an = *(*int32)(unsafe.Add(a, _consts[27]))
	eY = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 24 <= uint32(eY-bM) {
		goto iE
	}
	eZ = 40
	e0 = eY - an
	if uint32(e0) <= uint32(eZ) {
		goto iF
	}
	bN = e0
iG:
	O = Fn9485(m, bN)
	a = m.M
	BM = m.ExcPending
	if BM != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = an
	*(*int32)(unsafe.Add(a, _consts[27])) = O
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = O + bN
	*(*int32)(unsafe.Add(a, uint32(O))) = O + 40
	P = O + 16
iH:
	BN = 1
	*(*uint16)(unsafe.Add(a, uint32(P)+2)) = uint16(BN)
	BO = 64
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(BO)
	GV = *(*int64)(unsafe.Add(a, uint32(eX)))
	BP = *(*int32)(unsafe.Add(a, uint32(eX)+8))
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = BL
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = BP
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = GV
	c = P
	goto a
gl:
	BF = *(*int32)(unsafe.Add(a, uint32(b-8)))
	BG = *(*int32)(unsafe.Add(a, uint32(b)))
	eW = Fn9667(m, 516, BF, BG)
	a = m.M
	BH = m.ExcPending
	if BH != 0 {
		goto b
	}
	BI = *(*int32)(unsafe.Add(a, uint32(b-4)))
	*(*int32)(unsafe.Add(a, uint32(eW)+4)) = BI
	c = eW
	goto a
gk:
	BE = *(*int32)(unsafe.Add(a, _consts[26]))
	c = BE
	goto a
gj:
	Bz = *(*int32)(unsafe.Add(a, uint32(b-12)))
	BA = *(*int32)(unsafe.Add(a, uint32(b-4)))
	BB = *(*int32)(unsafe.Add(a, uint32(b)))
	BC = Fn9670(m, 770, Bz, BA, BB)
	a = m.M
	BD = m.ExcPending
	if BD != 0 {
		goto b
	}
	c = BC
	goto a
gi:
	Bu = *(*int32)(unsafe.Add(a, uint32(b-12)))
	Bv = *(*int32)(unsafe.Add(a, uint32(b-4)))
	Bw = *(*int32)(unsafe.Add(a, uint32(b)))
	Bx = Fn9670(m, 770, Bu, Bv, Bw)
	a = m.M
	By = m.ExcPending
	if By != 0 {
		goto b
	}
	c = Bx
	goto a
gh:
	Bm = *(*int32)(unsafe.Add(a, uint32(b-4)))
	Bn = Fn11469(m, d+56, Bm)
	a = m.M
	Bo = m.ExcPending
	if Bo != 0 {
		goto b
	}
	if Bn != -1 {
		goto iI
	}
	k = b
	l = j
	n = f
	o = t
	p = g
	q = 1
	r = e
	goto d
gg:
	Bi = *(*int32)(unsafe.Add(a, uint32(b-4)))
	Bj = *(*int32)(unsafe.Add(a, uint32(b)))
	Bk = Fn9667(m, 516, Bi, Bj)
	a = m.M
	Bl = m.ExcPending
	if Bl != 0 {
		goto b
	}
	c = Bk
	goto a
gf:
	eV = *(*int32)(unsafe.Add(a, uint32(b)))
	Bh = 1
	*(*uint16)(unsafe.Add(a, uint32(eV)+2)) = uint16(Bh)
	c = eV
	goto a
ge:
	Bg = *(*int32)(unsafe.Add(a, uint32(b)))
	c = Bg
	goto a
gd:
	Bd = *(*int32)(unsafe.Add(a, uint32(b)))
	Be = Fn9675(m, 137, Bd)
	a = m.M
	Bf = m.ExcPending
	if Bf != 0 {
		goto b
	}
	c = Be
	goto a
gc:
	A9 = *(*int32)(unsafe.Add(a, uint32(b-8)))
	Ba = *(*int32)(unsafe.Add(a, uint32(b)))
	Bb = Fn9678(m, A9, Ba)
	a = m.M
	Bc = m.ExcPending
	if Bc != 0 {
		goto b
	}
	c = Bb
	goto a
gb:
	A8 = *(*int32)(unsafe.Add(a, uint32(b-8)))
	c = A8
	goto a
ga:
	c = 4096
	goto a
f9:
	A6 = 25635676
	A7 = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = 0
	c = A7
	goto a
f8:
	A4 = 25635672
	A5 = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = 0
	c = A5
	goto a
f7:
	A3 = *(*int32)(unsafe.Add(a, _consts[26]))
	c = A3
	goto a
f6:
	A2 = *(*int32)(unsafe.Add(a, _consts[26]))
	c = A2
	goto a
f5:
	AS = *(*int32)(unsafe.Add(a, uint32(b)))
	AT = *(*int32)(unsafe.Add(a, uint32(b-36)))
	AU = *(*int32)(unsafe.Add(a, uint32(b-40)))
	AV = *(*int32)(unsafe.Add(a, uint32(b-32)))
	bL = 0
	AW = *(*int32)(unsafe.Add(a, uint32(b-24)))
	AX = *(*int32)(unsafe.Add(a, uint32(b-4)))
	AY = *(*int32)(unsafe.Add(a, uint32(b-16)))
	AZ = Fn9668(m, 72, AS|AT, AU, AV, bL, AW, bL, AX, AY, bL)
	a = m.M
	A0 = m.ExcPending
	if A0 != 0 {
		goto b
	}
	A1 = *(*int32)(unsafe.Add(a, uint32(b-8)))
	*(*int32)(unsafe.Add(a, _consts[28])) = A1
	c = AZ
	goto a
f4:
	AH = *(*int32)(unsafe.Add(a, uint32(b)))
	AI = *(*int32)(unsafe.Add(a, uint32(b-44)))
	AJ = *(*int32)(unsafe.Add(a, uint32(b-48)))
	AK = *(*int32)(unsafe.Add(a, uint32(b-40)))
	eU = 0
	AL = *(*int32)(unsafe.Add(a, uint32(b-32)))
	AM = *(*int32)(unsafe.Add(a, uint32(b-24)))
	AN = *(*int32)(unsafe.Add(a, uint32(b-8)))
	AO = *(*int32)(unsafe.Add(a, uint32(b-20)))
	AP = Fn9668(m, 69, AH|AI, AJ, AK, eU, AL, AM, AN, AO, eU)
	a = m.M
	AQ = m.ExcPending
	if AQ != 0 {
		goto b
	}
	AR = *(*int32)(unsafe.Add(a, uint32(b-16)))
	*(*int32)(unsafe.Add(a, _consts[28])) = AR
	c = AP
	goto a
f3:
	AG = *(*int32)(unsafe.Add(a, uint32(b)))
	c = AG
	goto a
f2:
	AC = *(*int32)(unsafe.Add(a, uint32(b)))
	AD = *(*int32)(unsafe.Add(a, uint32(b-8)))
	bK = Fn9706(m, AC, AD)
	a = m.M
	AE = m.ExcPending
	if AE != 0 {
		goto b
	}
	AF = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = AF | 16
	c = bK
	goto a
f1:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)))
	AB = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = AB | 16
	c = bJ
	goto a
f0:
	Ax = *(*int32)(unsafe.Add(a, uint32(b)))
	Ay = *(*int32)(unsafe.Add(a, uint32(b-4)))
	Az = Fn9706(m, Ax, Ay)
	a = m.M
	AA = m.ExcPending
	if AA != 0 {
		goto b
	}
	c = Az
	goto a
fZ:
	Aw = *(*int32)(unsafe.Add(a, uint32(b)))
	c = Aw
	goto a
fY:
	At = *(*int32)(unsafe.Add(a, uint32(b)))
	Au = Fn9666(m, 283, At)
	a = m.M
	Av = m.ExcPending
	if Av != 0 {
		goto b
	}
	c = Au
	goto a
fX:
	Ao = *(*int32)(unsafe.Add(a, uint32(b)))
	Ap = Fn9666(m, 274, Ao)
	a = m.M
	Aq = m.ExcPending
	if Aq != 0 {
		goto b
	}
	Ar = 25635676
	As = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = As | 16777216
	c = Ap
	goto a
fW:
	Ai = *(*int32)(unsafe.Add(a, uint32(b)))
	Aj = *(*int32)(unsafe.Add(a, uint32(b-8)))
	Ak = Fn9667(m, 529, Ai, Aj)
	a = m.M
	Al = m.ExcPending
	if Al != 0 {
		goto b
	}
	Am = 25635676
	An = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = An | 16777216
	c = Ak
	goto a
fV:
	Ad = *(*int32)(unsafe.Add(a, uint32(b)))
	Ae = Fn9667(m, 529, Ad, 0)
	a = m.M
	Af = m.ExcPending
	if Af != 0 {
		goto b
	}
	Ag = 25635676
	Ah = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = Ah | 16777216
	c = Ae
	goto a
fU:
	eT = 0
	z9 = Fn9667(m, 529, eT, eT)
	a = m.M
	Aa = m.ExcPending
	if Aa != 0 {
		goto b
	}
	Ab = 25635676
	Ac = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = Ac | 16777216
	c = z9
	goto a
fT:
	z6 = *(*int32)(unsafe.Add(a, uint32(b)))
	z7 = Fn9666(m, 267, z6)
	a = m.M
	z8 = m.ExcPending
	if z8 != 0 {
		goto b
	}
	c = z7
	goto a
fS:
	z3 = *(*int32)(unsafe.Add(a, uint32(b-4)))
	z4 = Fn9666(m, 266, z3)
	a = m.M
	z5 = m.ExcPending
	if z5 != 0 {
		goto b
	}
	c = z4
	goto a
fR:
	z2 = *(*int32)(unsafe.Add(a, uint32(b)))
	c = z2
	goto a
fQ:
	zZ = *(*int32)(unsafe.Add(a, uint32(b)))
	z0 = Fn9666(m, 265, zZ)
	a = m.M
	z1 = m.ExcPending
	if z1 != 0 {
		goto b
	}
	c = z0
	goto a
fP:
	zS = *(*int32)(unsafe.Add(a, _consts[14]))
	zT = *(*int32)(unsafe.Add(a, uint32(zS)+48))
	eS = Fn9663(m, zT)
	a = m.M
	zU = m.ExcPending
	if zU != 0 {
		goto b
	}
	zV = 0
	*(*uint16)(unsafe.Add(a, uint32(eS)+2)) = uint16(zV)
	zW = *(*int32)(unsafe.Add(a, uint32(b)))
	zX = Fn9667(m, 516, eS, zW)
	a = m.M
	zY = m.ExcPending
	if zY != 0 {
		goto b
	}
	c = zX
	goto a
fO:
	zP = *(*int32)(unsafe.Add(a, uint32(b)))
	eR = Fn9666(m, 261, zP)
	a = m.M
	zQ = m.ExcPending
	if zQ != 0 {
		goto b
	}
	zR = 1
	*(*uint16)(unsafe.Add(a, uint32(eR)+2)) = uint16(zR)
	c = eR
	goto a
fN:
	zM = *(*int32)(unsafe.Add(a, uint32(b)))
	eQ = Fn9666(m, 261, zM)
	a = m.M
	zN = m.ExcPending
	if zN != 0 {
		goto b
	}
	zO = 18
	*(*uint16)(unsafe.Add(a, uint32(eQ)+2)) = uint16(zO)
	c = eQ
	goto a
fM:
	zJ = *(*int32)(unsafe.Add(a, uint32(b)))
	eP = Fn9666(m, 261, zJ)
	a = m.M
	zK = m.ExcPending
	if zK != 0 {
		goto b
	}
	zL = 8
	*(*uint16)(unsafe.Add(a, uint32(eP)+2)) = uint16(zL)
	c = eP
	goto a
fL:
	zG = *(*int32)(unsafe.Add(a, uint32(b)))
	eO = Fn9666(m, 261, zG)
	a = m.M
	zH = m.ExcPending
	if zH != 0 {
		goto b
	}
	zI = 7
	*(*uint16)(unsafe.Add(a, uint32(eO)+2)) = uint16(zI)
	c = eO
	goto a
fK:
	zD = *(*int32)(unsafe.Add(a, uint32(b)))
	eN = Fn9666(m, 261, zD)
	a = m.M
	zE = m.ExcPending
	if zE != 0 {
		goto b
	}
	zF = 6
	*(*uint16)(unsafe.Add(a, uint32(eN)+2)) = uint16(zF)
	c = eN
	goto a
fJ:
	zA = *(*int32)(unsafe.Add(a, uint32(b)))
	eM = Fn9666(m, 261, zA)
	a = m.M
	zB = m.ExcPending
	if zB != 0 {
		goto b
	}
	zC = 5
	*(*uint16)(unsafe.Add(a, uint32(eM)+2)) = uint16(zC)
	c = eM
	goto a
fI:
	zx = *(*int32)(unsafe.Add(a, uint32(b)))
	eL = Fn9666(m, 261, zx)
	a = m.M
	zy = m.ExcPending
	if zy != 0 {
		goto b
	}
	zz = 4
	*(*uint16)(unsafe.Add(a, uint32(eL)+2)) = uint16(zz)
	c = eL
	goto a
fH:
	zw = *(*int32)(unsafe.Add(a, uint32(b)))
	c = zw
	goto a
fG:
	zs = *(*int32)(unsafe.Add(a, uint32(b-8)))
	zt = *(*int32)(unsafe.Add(a, uint32(b)))
	zu = Fn9667(m, 530, zs, zt)
	a = m.M
	zv = m.ExcPending
	if zv != 0 {
		goto b
	}
	c = zu
	goto a
fF:
	zo = *(*int32)(unsafe.Add(a, uint32(b-12)))
	zp = *(*int32)(unsafe.Add(a, uint32(b)))
	zq = Fn9670(m, 771, zo, 0, zp)
	a = m.M
	zr = m.ExcPending
	if zr != 0 {
		goto b
	}
	c = zq
	goto a
fE:
	zj = *(*int32)(unsafe.Add(a, uint32(b-16)))
	zk = *(*int32)(unsafe.Add(a, uint32(b-8)))
	zl = *(*int32)(unsafe.Add(a, uint32(b)))
	zm = Fn9670(m, 771, zj, zk, zl)
	a = m.M
	zn = m.ExcPending
	if zn != 0 {
		goto b
	}
	c = zm
	goto a
fD:
	zi = *(*int32)(unsafe.Add(a, uint32(b)))
	c = zi
	goto a
fC:
	zh = *(*int32)(unsafe.Add(a, uint32(b)))
	c = zh
	goto a
fB:
	ab = *(*int32)(unsafe.Add(a, uint32(b-4)))
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if eK != 72 {
		goto iJ
	}
	zg = 1
	*(*uint16)(unsafe.Add(a, uint32(ab)+2)) = uint16(zg)
	c = ab
	goto a
fA:
	zb = *(*int32)(unsafe.Add(a, uint32(b-8)))
	zc = *(*int32)(unsafe.Add(a, uint32(b)))
	zd = Fn9667(m, 528, zb, zc)
	a = m.M
	ze = m.ExcPending
	if ze != 0 {
		goto b
	}
	c = zd
	goto a
fz:
	y7 = *(*int32)(unsafe.Add(a, uint32(b-8)))
	y8 = *(*int32)(unsafe.Add(a, uint32(b)))
	eJ = Fn9667(m, 521, y7, y8)
	a = m.M
	y9 = m.ExcPending
	if y9 != 0 {
		goto b
	}
	za = 170
	*(*uint16)(unsafe.Add(a, uint32(eJ)+2)) = uint16(za)
	c = eJ
	goto a
fy:
	y3 = *(*int32)(unsafe.Add(a, uint32(b-8)))
	y4 = *(*int32)(unsafe.Add(a, uint32(b)))
	y5 = Fn9667(m, 523, y3, y4)
	a = m.M
	y6 = m.ExcPending
	if y6 != 0 {
		goto b
	}
	c = y5
	goto a
fx:
	yZ = *(*int32)(unsafe.Add(a, uint32(b-8)))
	y0 = *(*int32)(unsafe.Add(a, uint32(b)))
	y1 = Fn9667(m, 522, yZ, y0)
	a = m.M
	y2 = m.ExcPending
	if y2 != 0 {
		goto b
	}
	c = y1
	goto a
fw:
	yV = *(*int32)(unsafe.Add(a, uint32(b-8)))
	yW = *(*int32)(unsafe.Add(a, uint32(b)))
	eI = Fn9667(m, 521, yV, yW)
	a = m.M
	yX = m.ExcPending
	if yX != 0 {
		goto b
	}
	yY = 21
	*(*uint16)(unsafe.Add(a, uint32(eI)+2)) = uint16(yY)
	c = eI
	goto a
fv:
	yR = *(*int32)(unsafe.Add(a, uint32(b-8)))
	yS = *(*int32)(unsafe.Add(a, uint32(b)))
	eH = Fn9667(m, 521, yR, yS)
	a = m.M
	yT = m.ExcPending
	if yT != 0 {
		goto b
	}
	yU = 20
	*(*uint16)(unsafe.Add(a, uint32(eH)+2)) = uint16(yU)
	c = eH
	goto a
fu:
	yN = *(*int32)(unsafe.Add(a, uint32(b-8)))
	yO = *(*int32)(unsafe.Add(a, uint32(b)))
	yP = Fn9667(m, 550, yN, yO)
	a = m.M
	yQ = m.ExcPending
	if yQ != 0 {
		goto b
	}
	c = yP
	goto a
ft:
	yJ = *(*int32)(unsafe.Add(a, uint32(b-8)))
	yK = *(*int32)(unsafe.Add(a, uint32(b)))
	eG = Fn9667(m, 521, yJ, yK)
	a = m.M
	yL = m.ExcPending
	if yL != 0 {
		goto b
	}
	yM = 19
	*(*uint16)(unsafe.Add(a, uint32(eG)+2)) = uint16(yM)
	c = eG
	goto a
fs:
	yF = *(*int32)(unsafe.Add(a, uint32(b-8)))
	yG = *(*int32)(unsafe.Add(a, uint32(b)))
	eF = Fn9667(m, 521, yF, yG)
	a = m.M
	yH = m.ExcPending
	if yH != 0 {
		goto b
	}
	yI = 18
	*(*uint16)(unsafe.Add(a, uint32(eF)+2)) = uint16(yI)
	c = eF
	goto a
fr:
	yB = *(*int32)(unsafe.Add(a, uint32(b-8)))
	yC = *(*int32)(unsafe.Add(a, uint32(b)))
	eE = Fn9667(m, 521, yB, yC)
	a = m.M
	yD = m.ExcPending
	if yD != 0 {
		goto b
	}
	yE = 17
	*(*uint16)(unsafe.Add(a, uint32(eE)+2)) = uint16(yE)
	c = eE
	goto a
fq:
	yx = *(*int32)(unsafe.Add(a, uint32(b-8)))
	yy = *(*int32)(unsafe.Add(a, uint32(b)))
	eD = Fn9667(m, 521, yx, yy)
	a = m.M
	yz = m.ExcPending
	if yz != 0 {
		goto b
	}
	yA = 16
	*(*uint16)(unsafe.Add(a, uint32(eD)+2)) = uint16(yA)
	c = eD
	goto a
fp:
	yu = *(*int32)(unsafe.Add(a, uint32(b)))
	eC = Fn9666(m, 269, yu)
	a = m.M
	yv = m.ExcPending
	if yv != 0 {
		goto b
	}
	yw = 13
	*(*uint16)(unsafe.Add(a, uint32(eC)+2)) = uint16(yw)
	c = eC
	goto a
fo:
	yr = *(*int32)(unsafe.Add(a, uint32(b)))
	eB = Fn9666(m, 269, yr)
	a = m.M
	ys = m.ExcPending
	if ys != 0 {
		goto b
	}
	yt = 14
	*(*uint16)(unsafe.Add(a, uint32(eB)+2)) = uint16(yt)
	c = eB
	goto a
fn:
	yo = *(*int32)(unsafe.Add(a, uint32(b)))
	yp = Fn9666(m, 260, yo)
	a = m.M
	yq = m.ExcPending
	if yq != 0 {
		goto b
	}
	c = yp
	goto a
fm:
	yl = *(*int32)(unsafe.Add(a, uint32(b)))
	ym = Fn9666(m, 259, yl)
	a = m.M
	yn = m.ExcPending
	if yn != 0 {
		goto b
	}
	c = ym
	goto a
fl:
	yh = *(*int32)(unsafe.Add(a, uint32(b-8)))
	yi = *(*int32)(unsafe.Add(a, uint32(b)))
	eA = Fn9667(m, 521, yh, yi)
	a = m.M
	yj = m.ExcPending
	if yj != 0 {
		goto b
	}
	yk = 7
	*(*uint16)(unsafe.Add(a, uint32(eA)+2)) = uint16(yk)
	c = eA
	goto a
fk:
	yd = *(*int32)(unsafe.Add(a, uint32(b-8)))
	ye = *(*int32)(unsafe.Add(a, uint32(b)))
	ez = Fn9667(m, 521, yd, ye)
	a = m.M
	yf = m.ExcPending
	if yf != 0 {
		goto b
	}
	yg = 6
	*(*uint16)(unsafe.Add(a, uint32(ez)+2)) = uint16(yg)
	c = ez
	goto a
fj:
	x9 = *(*int32)(unsafe.Add(a, uint32(b-8)))
	ya = *(*int32)(unsafe.Add(a, uint32(b)))
	ey = Fn9667(m, 521, x9, ya)
	a = m.M
	yb = m.ExcPending
	if yb != 0 {
		goto b
	}
	yc = 5
	*(*uint16)(unsafe.Add(a, uint32(ey)+2)) = uint16(yc)
	c = ey
	goto a
fi:
	x5 = *(*int32)(unsafe.Add(a, uint32(b-8)))
	x6 = *(*int32)(unsafe.Add(a, uint32(b)))
	ex = Fn9667(m, 521, x5, x6)
	a = m.M
	x7 = m.ExcPending
	if x7 != 0 {
		goto b
	}
	x8 = 4
	*(*uint16)(unsafe.Add(a, uint32(ex)+2)) = uint16(x8)
	c = ex
	goto a
fh:
	x1 = *(*int32)(unsafe.Add(a, uint32(b-8)))
	x2 = *(*int32)(unsafe.Add(a, uint32(b)))
	ew = Fn9667(m, 521, x1, x2)
	a = m.M
	x3 = m.ExcPending
	if x3 != 0 {
		goto b
	}
	x4 = 12
	*(*uint16)(unsafe.Add(a, uint32(ew)+2)) = uint16(x4)
	c = ew
	goto a
fg:
	xX = *(*int32)(unsafe.Add(a, uint32(b-8)))
	xY = *(*int32)(unsafe.Add(a, uint32(b)))
	ev = Fn9667(m, 521, xX, xY)
	a = m.M
	xZ = m.ExcPending
	if xZ != 0 {
		goto b
	}
	x0 = 3
	*(*uint16)(unsafe.Add(a, uint32(ev)+2)) = uint16(x0)
	c = ev
	goto a
ff:
	xT = *(*int32)(unsafe.Add(a, uint32(b-8)))
	xU = *(*int32)(unsafe.Add(a, uint32(b)))
	eu = Fn9667(m, 521, xT, xU)
	a = m.M
	xV = m.ExcPending
	if xV != 0 {
		goto b
	}
	xW = 2
	*(*uint16)(unsafe.Add(a, uint32(eu)+2)) = uint16(xW)
	c = eu
	goto a
fe:
	xP = *(*int32)(unsafe.Add(a, uint32(b-8)))
	xQ = *(*int32)(unsafe.Add(a, uint32(b)))
	et = Fn9667(m, 521, xP, xQ)
	a = m.M
	xR = m.ExcPending
	if xR != 0 {
		goto b
	}
	xS = 1
	*(*uint16)(unsafe.Add(a, uint32(et)+2)) = uint16(xS)
	c = et
	goto a
fd:
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	J = *(*int32)(unsafe.Add(a, uint32(b-8)))
	xy = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if xy != 64 {
		goto h
	}
	xz = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	if xz != 64 {
		goto h
	}
	bD = 8
	bE = J + bD
	aL = aK + bD
	xA = Fn9864(m, bD, bE, aL)
	a = m.M
	xB = m.ExcPending
	if xB != 0 {
		goto b
	}
	if xA != 0 {
		goto h
	}
	xC = Fn11668(m, bE, bE, aL)
	a = m.M
	xD = m.ExcPending
	if xD != 0 {
		goto b
	}
	if xC != 0 {
		goto h
	}
	xE = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+17)))
	if xE == 0 {
		goto z
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aL)))
	xF = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = xF - 1
	*(*int32)(unsafe.Add(a, uint32(ej))) = ek
	if ek != 0 {
		goto z
	}
	xG = *(*int32)(unsafe.Add(a, uint32(aL)))
	Fn11795(m, xG)
	a = m.M
	xH = m.ExcPending
	if xH != 0 {
		goto b
	}
z:
	xI = *(*int32)(unsafe.Add(a, _consts[26]))
	al = *(*int32)(unsafe.Add(a, _consts[27]))
	el = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 24 <= uint32(el-bF) {
		goto iK
	}
	em = 40
	en = el - al
	if uint32(en) <= uint32(em) {
		goto iL
	}
	bG = en
iM:
	K = Fn9485(m, bG)
	a = m.M
	xJ = m.ExcPending
	if xJ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = al
	*(*int32)(unsafe.Add(a, _consts[27])) = K
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = K + bG
	*(*int32)(unsafe.Add(a, uint32(K))) = K + 40
	aa = K + 16
iN:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 64
	GU = *(*int64)(unsafe.Add(a, uint32(J)+8))
	xK = *(*int32)(unsafe.Add(a, uint32(J)+16))
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = xI
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = xK
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = GU
	es = aa
iO:
	c = es
	goto a
fc:
	xu = *(*int32)(unsafe.Add(a, uint32(b-8)))
	xv = *(*int32)(unsafe.Add(a, uint32(b)))
	ei = Fn9667(m, 521, xu, xv)
	a = m.M
	xw = m.ExcPending
	if xw != 0 {
		goto b
	}
	xx = 11
	*(*uint16)(unsafe.Add(a, uint32(ei)+2)) = uint16(xx)
	c = ei
	goto a
fb:
	xq = *(*int32)(unsafe.Add(a, uint32(b-8)))
	xr = *(*int32)(unsafe.Add(a, uint32(b)))
	eh = Fn9667(m, 521, xq, xr)
	a = m.M
	xs = m.ExcPending
	if xs != 0 {
		goto b
	}
	xt = 10
	*(*uint16)(unsafe.Add(a, uint32(eh)+2)) = uint16(xt)
	c = eh
	goto a
fa:
	xm = *(*int32)(unsafe.Add(a, uint32(b-8)))
	xn = *(*int32)(unsafe.Add(a, uint32(b)))
	eg = Fn9667(m, 521, xm, xn)
	a = m.M
	xo = m.ExcPending
	if xo != 0 {
		goto b
	}
	xp = 10
	*(*uint16)(unsafe.Add(a, uint32(eg)+2)) = uint16(xp)
	c = eg
	goto a
e9:
	xi = *(*int32)(unsafe.Add(a, uint32(b-8)))
	xj = *(*int32)(unsafe.Add(a, uint32(b)))
	ef = Fn9667(m, 521, xi, xj)
	a = m.M
	xk = m.ExcPending
	if xk != 0 {
		goto b
	}
	xl = 9
	*(*uint16)(unsafe.Add(a, uint32(ef)+2)) = uint16(xl)
	c = ef
	goto a
e8:
	xe = *(*int32)(unsafe.Add(a, uint32(b-8)))
	xf = *(*int32)(unsafe.Add(a, uint32(b)))
	ee = Fn9667(m, 521, xe, xf)
	a = m.M
	xg = m.ExcPending
	if xg != 0 {
		goto b
	}
	xh = 15
	*(*uint16)(unsafe.Add(a, uint32(ee)+2)) = uint16(xh)
	c = ee
	goto a
e7:
	xa = *(*int32)(unsafe.Add(a, uint32(b-8)))
	xb = *(*int32)(unsafe.Add(a, uint32(b)))
	xc = Fn9667(m, 524, xa, xb)
	a = m.M
	xd = m.ExcPending
	if xd != 0 {
		goto b
	}
	c = xc
	goto a
e6:
	w6 = *(*int32)(unsafe.Add(a, uint32(b-8)))
	w7 = *(*int32)(unsafe.Add(a, uint32(b)))
	w8 = Fn9667(m, 525, w6, w7)
	a = m.M
	w9 = m.ExcPending
	if w9 != 0 {
		goto b
	}
	c = w8
	goto a
e5:
	w2 = *(*int32)(unsafe.Add(a, uint32(b-8)))
	w3 = *(*int32)(unsafe.Add(a, uint32(b)))
	w4 = Fn9667(m, 524, w2, w3)
	a = m.M
	w5 = m.ExcPending
	if w5 != 0 {
		goto b
	}
	c = w4
	goto a
e4:
	wY = *(*int32)(unsafe.Add(a, uint32(b-8)))
	wZ = *(*int32)(unsafe.Add(a, uint32(b)))
	w0 = Fn9667(m, 525, wY, wZ)
	a = m.M
	w1 = m.ExcPending
	if w1 != 0 {
		goto b
	}
	c = w0
	goto a
e3:
	wV = *(*int32)(unsafe.Add(a, uint32(b)))
	wW = Fn9666(m, 271, wV)
	a = m.M
	wX = m.ExcPending
	if wX != 0 {
		goto b
	}
	c = wW
	goto a
e2:
	wS = *(*int32)(unsafe.Add(a, uint32(b-4)))
	wT = Fn9666(m, 273, wS)
	a = m.M
	wU = m.ExcPending
	if wU != 0 {
		goto b
	}
	c = wT
	goto a
e1:
	wP = *(*int32)(unsafe.Add(a, uint32(b)))
	wQ = Fn9666(m, 270, wP)
	a = m.M
	wR = m.ExcPending
	if wR != 0 {
		goto b
	}
	c = wQ
	goto a
e0:
	wM = *(*int32)(unsafe.Add(a, uint32(b-4)))
	wN = Fn9666(m, 272, wM)
	a = m.M
	wO = m.ExcPending
	if wO != 0 {
		goto b
	}
	c = wN
	goto a
eZ:
	wI = *(*int32)(unsafe.Add(a, uint32(b-8)))
	wJ = *(*int32)(unsafe.Add(a, uint32(b)))
	wK = Fn9667(m, 531, wI, wJ)
	a = m.M
	wL = m.ExcPending
	if wL != 0 {
		goto b
	}
	c = wK
	goto a
eY:
	wE = *(*int32)(unsafe.Add(a, uint32(b-8)))
	wF = *(*int32)(unsafe.Add(a, uint32(b)))
	ed = Fn9667(m, 520, wE, wF)
	a = m.M
	wG = m.ExcPending
	if wG != 0 {
		goto b
	}
	wH = 7
	*(*uint16)(unsafe.Add(a, uint32(ed)+2)) = uint16(wH)
	c = ed
	goto a
eX:
	wA = *(*int32)(unsafe.Add(a, uint32(b-8)))
	wB = *(*int32)(unsafe.Add(a, uint32(b)))
	ec = Fn9667(m, 520, wA, wB)
	a = m.M
	wC = m.ExcPending
	if wC != 0 {
		goto b
	}
	wD = 6
	*(*uint16)(unsafe.Add(a, uint32(ec)+2)) = uint16(wD)
	c = ec
	goto a
eW:
	ww = *(*int32)(unsafe.Add(a, uint32(b-8)))
	wx = *(*int32)(unsafe.Add(a, uint32(b)))
	eb = Fn9667(m, 520, ww, wx)
	a = m.M
	wy = m.ExcPending
	if wy != 0 {
		goto b
	}
	wz = 11
	*(*uint16)(unsafe.Add(a, uint32(eb)+2)) = uint16(wz)
	c = eb
	goto a
eV:
	ws = *(*int32)(unsafe.Add(a, uint32(b-8)))
	wt = *(*int32)(unsafe.Add(a, uint32(b)))
	ea = Fn9667(m, 520, ws, wt)
	a = m.M
	wu = m.ExcPending
	if wu != 0 {
		goto b
	}
	wv = 9
	*(*uint16)(unsafe.Add(a, uint32(ea)+2)) = uint16(wv)
	c = ea
	goto a
eU:
	wo = *(*int32)(unsafe.Add(a, uint32(b-8)))
	wp = *(*int32)(unsafe.Add(a, uint32(b)))
	d9 = Fn9667(m, 520, wo, wp)
	a = m.M
	wq = m.ExcPending
	if wq != 0 {
		goto b
	}
	wr = 10
	*(*uint16)(unsafe.Add(a, uint32(d9)+2)) = uint16(wr)
	c = d9
	goto a
eT:
	wk = *(*int32)(unsafe.Add(a, uint32(b-8)))
	wl = *(*int32)(unsafe.Add(a, uint32(b)))
	d8 = Fn9667(m, 520, wk, wl)
	a = m.M
	wm = m.ExcPending
	if wm != 0 {
		goto b
	}
	wn = 5
	*(*uint16)(unsafe.Add(a, uint32(d8)+2)) = uint16(wn)
	c = d8
	goto a
eS:
	wg = *(*int32)(unsafe.Add(a, uint32(b-8)))
	wh = *(*int32)(unsafe.Add(a, uint32(b)))
	d7 = Fn9667(m, 520, wg, wh)
	a = m.M
	wi = m.ExcPending
	if wi != 0 {
		goto b
	}
	wj = 8
	*(*uint16)(unsafe.Add(a, uint32(d7)+2)) = uint16(wj)
	c = d7
	goto a
eR:
	wc = *(*int32)(unsafe.Add(a, uint32(b-8)))
	wd = *(*int32)(unsafe.Add(a, uint32(b)))
	d6 = Fn9667(m, 520, wc, wd)
	a = m.M
	we = m.ExcPending
	if we != 0 {
		goto b
	}
	wf = 4
	*(*uint16)(unsafe.Add(a, uint32(d6)+2)) = uint16(wf)
	c = d6
	goto a
eQ:
	v8 = *(*int32)(unsafe.Add(a, uint32(b-8)))
	v9 = *(*int32)(unsafe.Add(a, uint32(b)))
	d5 = Fn9667(m, 520, v8, v9)
	a = m.M
	wa = m.ExcPending
	if wa != 0 {
		goto b
	}
	wb = 12
	*(*uint16)(unsafe.Add(a, uint32(d5)+2)) = uint16(wb)
	c = d5
	goto a
eP:
	v4 = *(*int32)(unsafe.Add(a, uint32(b-8)))
	v5 = *(*int32)(unsafe.Add(a, uint32(b)))
	d4 = Fn9667(m, 520, v4, v5)
	a = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		goto b
	}
	v7 = 3
	*(*uint16)(unsafe.Add(a, uint32(d4)+2)) = uint16(v7)
	c = d4
	goto a
eO:
	v0 = *(*int32)(unsafe.Add(a, uint32(b-8)))
	v1 = *(*int32)(unsafe.Add(a, uint32(b)))
	d3 = Fn9667(m, 520, v0, v1)
	a = m.M
	v2 = m.ExcPending
	if v2 != 0 {
		goto b
	}
	v3 = 2
	*(*uint16)(unsafe.Add(a, uint32(d3)+2)) = uint16(v3)
	c = d3
	goto a
eN:
	vW = *(*int32)(unsafe.Add(a, uint32(b-8)))
	vX = *(*int32)(unsafe.Add(a, uint32(b)))
	d2 = Fn9667(m, 520, vW, vX)
	a = m.M
	vY = m.ExcPending
	if vY != 0 {
		goto b
	}
	vZ = 1
	*(*uint16)(unsafe.Add(a, uint32(d2)+2)) = uint16(vZ)
	c = d2
	goto a
eM:
	vN = *(*int32)(unsafe.Add(a, _consts[14]))
	vO = *(*int32)(unsafe.Add(a, uint32(vN)+52))
	d1 = Fn9663(m, vO)
	a = m.M
	vP = m.ExcPending
	if vP != 0 {
		goto b
	}
	vQ = 0
	*(*uint16)(unsafe.Add(a, uint32(d1)+2)) = uint16(vQ)
	vR = *(*int32)(unsafe.Add(a, uint32(b)))
	vS = Fn9675(m, 128, vR)
	a = m.M
	vT = m.ExcPending
	if vT != 0 {
		goto b
	}
	vU = Fn9667(m, 516, d1, vS)
	a = m.M
	vV = m.ExcPending
	if vV != 0 {
		goto b
	}
	c = vU
	goto a
eL:
	vG = *(*int32)(unsafe.Add(a, _consts[14]))
	vH = *(*int32)(unsafe.Add(a, uint32(vG)+52))
	d0 = Fn9663(m, vH)
	a = m.M
	vI = m.ExcPending
	if vI != 0 {
		goto b
	}
	vJ = 0
	*(*uint16)(unsafe.Add(a, uint32(d0)+2)) = uint16(vJ)
	vK = *(*int32)(unsafe.Add(a, uint32(b)))
	vL = Fn9667(m, 516, d0, vK)
	a = m.M
	vM = m.ExcPending
	if vM != 0 {
		goto b
	}
	c = vL
	goto a
eK:
	vC = *(*int32)(unsafe.Add(a, uint32(b-12)))
	vD = *(*int32)(unsafe.Add(a, uint32(b)))
	vE = Fn9667(m, 519, vC, vD)
	a = m.M
	vF = m.ExcPending
	if vF != 0 {
		goto b
	}
	c = vE
	goto a
eJ:
	vy = *(*int32)(unsafe.Add(a, uint32(b-8)))
	vz = *(*int32)(unsafe.Add(a, uint32(b)))
	vA = Fn9667(m, 518, vy, vz)
	a = m.M
	vB = m.ExcPending
	if vB != 0 {
		goto b
	}
	c = vA
	goto a
eI:
	dZ = b - 12
	vs = *(*int32)(unsafe.Add(a, uint32(dZ)))
	vt = 3
	*(*uint16)(unsafe.Add(a, uint32(vs)+2)) = uint16(vt)
	vu = *(*int32)(unsafe.Add(a, uint32(dZ)))
	vv = *(*int32)(unsafe.Add(a, uint32(b)))
	vw = Fn9667(m, 518, vu, vv)
	a = m.M
	vx = m.ExcPending
	if vx != 0 {
		goto b
	}
	c = vw
	goto a
eH:
	dY = b - 12
	vm = *(*int32)(unsafe.Add(a, uint32(dY)))
	vn = 1
	*(*uint16)(unsafe.Add(a, uint32(vm)+2)) = uint16(vn)
	vo = *(*int32)(unsafe.Add(a, uint32(dY)))
	vp = *(*int32)(unsafe.Add(a, uint32(b)))
	vq = Fn9667(m, 518, vo, vp)
	a = m.M
	vr = m.ExcPending
	if vr != 0 {
		goto b
	}
	c = vq
	goto a
eG:
	vl = *(*int32)(unsafe.Add(a, uint32(b)))
	c = vl
	goto a
eF:
	vg = *(*int32)(unsafe.Add(a, uint32(b)))
	vh = Fn9674(m, 128)
	a = m.M
	vi = m.ExcPending
	if vi != 0 {
		goto b
	}
	vj = Fn9667(m, 527, vg, vh)
	a = m.M
	vk = m.ExcPending
	if vk != 0 {
		goto b
	}
	c = vj
	goto a
eE:
	va = *(*int32)(unsafe.Add(a, uint32(b)))
	vb = *(*int32)(unsafe.Add(a, uint32(va)+8))
	vc = *(*int32)(unsafe.Add(a, uint32(b-4)))
	vd = Fn9706(m, vb, vc)
	a = m.M
	ve = m.ExcPending
	if ve != 0 {
		goto b
	}
	vf = *(*int32)(unsafe.Add(a, uint32(b)))
	c = vf
	goto a
eD:
	u9 = *(*int32)(unsafe.Add(a, uint32(b)))
	c = u9
	goto a
eC:
	u5 = *(*int32)(unsafe.Add(a, uint32(b-4)))
	u6 = *(*int32)(unsafe.Add(a, uint32(b)))
	u7 = Fn9667(m, 527, u5, u6)
	a = m.M
	u8 = m.ExcPending
	if u8 != 0 {
		goto b
	}
	c = u7
	goto a
eB:
	uU = *(*int32)(unsafe.Add(a, uint32(b-36)))
	dX = 4
	uV = *(*int32)(unsafe.Add(a, uint32(b-28)))
	uW = *(*int32)(unsafe.Add(a, uint32(b-12)))
	bC = 0
	uX = *(*int32)(unsafe.Add(a, uint32(b-20)))
	uY = *(*int32)(unsafe.Add(a, uint32(b-16)))
	uZ = *(*int32)(unsafe.Add(a, uint32(b-dX)))
	u0 = Fn9668(m, 71, uU|dX, uV, uW, bC, uX, uY, uZ, bC, bC)
	a = m.M
	u1 = m.ExcPending
	if u1 != 0 {
		goto b
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(b-24)))
	u3 = Fn9667(m, 527, u0, u2)
	a = m.M
	u4 = m.ExcPending
	if u4 != 0 {
		goto b
	}
	c = u3
	goto a
eA:
	uT = *(*int32)(unsafe.Add(a, _consts[26]))
	c = uT
	goto a
ez:
	uQ = *(*int32)(unsafe.Add(a, uint32(b)))
	uR = Fn9675(m, 131, uQ)
	a = m.M
	uS = m.ExcPending
	if uS != 0 {
		goto b
	}
	c = uR
	goto a
ey:
	uL = *(*int32)(unsafe.Add(a, uint32(b)))
	uM = Fn9666(m, 262, uL)
	a = m.M
	uN = m.ExcPending
	if uN != 0 {
		goto b
	}
	uO = Fn9675(m, 131, uM)
	a = m.M
	uP = m.ExcPending
	if uP != 0 {
		goto b
	}
	c = uO
	goto a
ex:
	uF = *(*int32)(unsafe.Add(a, uint32(b-12)))
	uG = *(*int32)(unsafe.Add(a, uint32(b)))
	uH = Fn9666(m, 262, uG)
	a = m.M
	uI = m.ExcPending
	if uI != 0 {
		goto b
	}
	uJ = Fn9678(m, uF, uH)
	a = m.M
	uK = m.ExcPending
	if uK != 0 {
		goto b
	}
	c = uJ
	goto a
ew:
	uB = *(*int32)(unsafe.Add(a, uint32(b-8)))
	uC = *(*int32)(unsafe.Add(a, uint32(b)))
	uD = Fn9678(m, uB, uC)
	a = m.M
	uE = m.ExcPending
	if uE != 0 {
		goto b
	}
	c = uD
	goto a
ev:
	uA = *(*int32)(unsafe.Add(a, uint32(b)))
	c = uA
	goto a
eu:
	ux = *(*int32)(unsafe.Add(a, uint32(b)))
	uy = Fn9675(m, 131, ux)
	a = m.M
	uz = m.ExcPending
	if uz != 0 {
		goto b
	}
	c = uy
	goto a
et:
	ut = *(*int32)(unsafe.Add(a, uint32(b-8)))
	uu = *(*int32)(unsafe.Add(a, uint32(b)))
	uv = Fn9678(m, ut, uu)
	a = m.M
	uw = m.ExcPending
	if uw != 0 {
		goto b
	}
	c = uv
	goto a
es:
	uq = *(*int32)(unsafe.Add(a, uint32(b)))
	ur = Fn9666(m, 282, uq)
	a = m.M
	us = m.ExcPending
	if us != 0 {
		goto b
	}
	c = ur
	goto a
er:
	un = *(*int32)(unsafe.Add(a, uint32(b)))
	uo = Fn9675(m, 132, un)
	a = m.M
	up = m.ExcPending
	if up != 0 {
		goto b
	}
	c = uo
	goto a
eq:
	uj = *(*int32)(unsafe.Add(a, uint32(b-8)))
	uk = *(*int32)(unsafe.Add(a, uint32(b)))
	ul = Fn9678(m, uj, uk)
	a = m.M
	um = m.ExcPending
	if um != 0 {
		goto b
	}
	c = ul
	goto a
ep:
	ud = *(*int32)(unsafe.Add(a, uint32(b-12)))
	ue = *(*int32)(unsafe.Add(a, uint32(b-4)))
	dV = *(*int32)(unsafe.Add(a, uint32(b)))
	if dV != 0 {
		goto iP
	}
	dW = 0
iQ:
	uh = Fn9670(m, 775, ud, ue, dW)
	a = m.M
	ui = m.ExcPending
	if ui != 0 {
		goto b
	}
	c = uh
	goto a
eo:
	t3 = *(*int32)(unsafe.Add(a, uint32(b-12)))
	t4 = Fn11469(m, d+56, t3)
	a = m.M
	t5 = m.ExcPending
	if t5 != 0 {
		goto b
	}
	if t4 != -1 {
		goto iR
	}
	k = b
	l = j
	n = f
	o = t
	p = g
	q = 1
	r = e
	goto d
en:
	tX = *(*int32)(unsafe.Add(a, uint32(b-12)))
	tY = *(*int32)(unsafe.Add(a, uint32(b-4)))
	dR = *(*int32)(unsafe.Add(a, uint32(b)))
	if dR != 0 {
		goto iS
	}
	dS = 0
iT:
	t1 = Fn9670(m, 775, tX, tY, dS)
	a = m.M
	t2 = m.ExcPending
	if t2 != 0 {
		goto b
	}
	c = t1
	goto a
em:
	tU = *(*int32)(unsafe.Add(a, uint32(b)))
	tV = Fn9675(m, 140, tU)
	a = m.M
	tW = m.ExcPending
	if tW != 0 {
		goto b
	}
	c = tV
	goto a
el:
	tQ = *(*int32)(unsafe.Add(a, uint32(b-8)))
	tR = *(*int32)(unsafe.Add(a, uint32(b)))
	tS = Fn9678(m, tQ, tR)
	a = m.M
	tT = m.ExcPending
	if tT != 0 {
		goto b
	}
	c = tS
	goto a
ek:
	tP = *(*int32)(unsafe.Add(a, uint32(b-4)))
	c = tP
	goto a
ej:
	tM = *(*int32)(unsafe.Add(a, uint32(b-4)))
	tN = Fn9666(m, 287, tM)
	a = m.M
	tO = m.ExcPending
	if tO != 0 {
		goto b
	}
	c = tN
	goto a
ei:
	tL = *(*int32)(unsafe.Add(a, uint32(b-4)))
	c = tL
	goto a
eh:
	tz = *(*int32)(unsafe.Add(a, uint32(b)))
	tA = *(*int32)(unsafe.Add(a, uint32(b-28)))
	tB = *(*int32)(unsafe.Add(a, uint32(b-32)))
	tC = *(*int32)(unsafe.Add(a, uint32(b-16)))
	tD = *(*int32)(unsafe.Add(a, uint32(b-20)))
	tE = *(*int32)(unsafe.Add(a, uint32(b-24)))
	tF = *(*int32)(unsafe.Add(a, uint32(tE)+8))
	tG = *(*int32)(unsafe.Add(a, uint32(b-12)))
	bB = 0
	tH = *(*int32)(unsafe.Add(a, uint32(b-4)))
	tI = Fn9668(m, 73, tz|(tA|tB), tC, tD, tF, tG, bB, tH, bB, bB)
	a = m.M
	tJ = m.ExcPending
	if tJ != 0 {
		goto b
	}
	tK = *(*int32)(unsafe.Add(a, uint32(b-8)))
	*(*int32)(unsafe.Add(a, _consts[28])) = tK
	c = tI
	goto a
eg:
	ty = *(*int32)(unsafe.Add(a, _consts[26]))
	c = ty
	goto a
ef:
	tw = *(*int32)(unsafe.Add(a, uint32(b)))
	dQ = Fn9841(m, 4, tw)
	a = m.M
	tx = m.ExcPending
	if tx != 0 {
		goto b
	}
	if dQ == 0 {
		goto c
	}
	c = dQ
	goto a
ee:
	tv = *(*int32)(unsafe.Add(a, uint32(b-4)))
	c = tv
	goto a
ed:
	to = *(*int32)(unsafe.Add(a, uint32(b-8)))
	tp = *(*int32)(unsafe.Add(a, uint32(b)))
	tq = *(*int32)(unsafe.Add(a, uint32(b-4)))
	tr = Fn9706(m, tp, tq)
	a = m.M
	ts = m.ExcPending
	if ts != 0 {
		goto b
	}
	tt = Fn9678(m, to, tr)
	a = m.M
	tu = m.ExcPending
	if tu != 0 {
		goto b
	}
	c = tt
	goto a
ec:
	tk = *(*int32)(unsafe.Add(a, uint32(b-4)))
	tl = *(*int32)(unsafe.Add(a, uint32(b)))
	tm = Fn9678(m, tk, tl)
	a = m.M
	tn = m.ExcPending
	if tn != 0 {
		goto b
	}
	c = tm
	goto a
eb:
	ti = Fn9674(m, 132)
	a = m.M
	tj = m.ExcPending
	if tj != 0 {
		goto b
	}
	c = ti
	goto a
ea:
	tb = *(*int32)(unsafe.Add(a, uint32(b-24)))
	tc = *(*int32)(unsafe.Add(a, uint32(b-16)))
	dO = *(*int32)(unsafe.Add(a, uint32(b-12)))
	if dO != 0 {
		goto iU
	}
	dP = 0
iV:
	tf = *(*int32)(unsafe.Add(a, uint32(b-4)))
	tg = Fn9671(m, 1027, tb, tc, dP, tf)
	a = m.M
	th = m.ExcPending
	if th != 0 {
		goto b
	}
	c = tg
	goto a
d9:
	s5 = *(*int32)(unsafe.Add(a, uint32(b-16)))
	dM = *(*int32)(unsafe.Add(a, uint32(b-12)))
	if dM != 0 {
		goto iW
	}
	dN = 0
iX:
	s8 = *(*int32)(unsafe.Add(a, uint32(b-4)))
	s9 = Fn9671(m, 1027, s5, 0, dN, s8)
	a = m.M
	ta = m.ExcPending
	if ta != 0 {
		goto b
	}
	c = s9
	goto a
d8:
	sZ = *(*int32)(unsafe.Add(a, uint32(b-12)))
	s0 = *(*int32)(unsafe.Add(a, uint32(b-4)))
	dK = *(*int32)(unsafe.Add(a, uint32(b)))
	if dK != 0 {
		goto iY
	}
	dL = 0
iZ:
	s3 = Fn9671(m, 1027, sZ, s0, dL, 0)
	a = m.M
	s4 = m.ExcPending
	if s4 != 0 {
		goto b
	}
	c = s3
	goto a
d7:
	sU = *(*int32)(unsafe.Add(a, uint32(b-4)))
	dI = *(*int32)(unsafe.Add(a, uint32(b)))
	if dI != 0 {
		goto i0
	}
	dJ = 0
i1:
	sX = Fn9671(m, 1027, sU, 0, dJ, 0)
	a = m.M
	sY = m.ExcPending
	if sY != 0 {
		goto b
	}
	c = sX
	goto a
d6:
	sR = *(*int32)(unsafe.Add(a, uint32(b)))
	sS = Fn9675(m, 138, sR)
	a = m.M
	sT = m.ExcPending
	if sT != 0 {
		goto b
	}
	c = sS
	goto a
d5:
	sN = *(*int32)(unsafe.Add(a, uint32(b-8)))
	sO = *(*int32)(unsafe.Add(a, uint32(b)))
	sP = Fn9678(m, sN, sO)
	a = m.M
	sQ = m.ExcPending
	if sQ != 0 {
		goto b
	}
	c = sP
	goto a
d4:
	c = 330
	goto a
d3:
	c = 323
	goto a
d2:
	c = 322
	goto a
d1:
	c = 321
	goto a
d0:
	c = 327
	goto a
dZ:
	c = 328
	goto a
dY:
	c = 329
	goto a
dX:
	c = 324
	goto a
dW:
	c = 325
	goto a
dV:
	c = 326
	goto a
dU:
	sH = *(*int32)(unsafe.Add(a, uint32(b-4)))
	sI = *(*int32)(unsafe.Add(a, uint32(b)))
	sJ = Fn9664(m, sI)
	a = m.M
	sK = m.ExcPending
	if sK != 0 {
		goto b
	}
	sL = Fn9678(m, sH, sJ)
	a = m.M
	sM = m.ExcPending
	if sM != 0 {
		goto b
	}
	c = sL
	goto a
dT:
	sC = *(*int32)(unsafe.Add(a, uint32(b)))
	sD = Fn9664(m, sC)
	a = m.M
	sE = m.ExcPending
	if sE != 0 {
		goto b
	}
	sF = Fn9675(m, 149, sD)
	a = m.M
	sG = m.ExcPending
	if sG != 0 {
		goto b
	}
	c = sF
	goto a
dS:
	sA = *(*int32)(unsafe.Add(a, uint32(b)))
	aJ = Fn9841(m, 2, sA)
	a = m.M
	sB = m.ExcPending
	if sB != 0 {
		goto b
	}
	if aJ == 0 {
		goto c
	}
	if aJ&7 != 0 {
		c = aJ
		goto a
	}
	c = aJ | 1
	goto a
dR:
	sy = *(*int32)(unsafe.Add(a, uint32(b)))
	aI = Fn9841(m, 1, sy)
	a = m.M
	sz = m.ExcPending
	if sz != 0 {
		goto b
	}
	if aI == 0 {
		goto c
	}
	if aI&7 != 0 {
		c = aI
		goto a
	}
	c = aI | 1
	goto a
dQ:
	c = 1
	goto a
dP:
	sw = *(*int32)(unsafe.Add(a, uint32(b)))
	dH = Fn9841(m, 0, sw)
	a = m.M
	sx = m.ExcPending
	if sx != 0 {
		goto b
	}
	if dH == 0 {
		goto c
	}
	c = dH
	goto a
dO:
	sv = *(*int32)(unsafe.Add(a, uint32(b-4)))
	c = sv
	goto a
dN:
	sr = *(*int32)(unsafe.Add(a, uint32(b-8)))
	ss = *(*int32)(unsafe.Add(a, uint32(b)))
	st = Fn9667(m, 541, sr, ss)
	a = m.M
	su = m.ExcPending
	if su != 0 {
		goto b
	}
	c = st
	goto a
dM:
	sq = *(*int32)(unsafe.Add(a, uint32(b)))
	c = sq
	goto a
dL:
	sn = *(*int32)(unsafe.Add(a, uint32(b)))
	so = Fn9667(m, 541, 0, sn)
	a = m.M
	sp = m.ExcPending
	if sp != 0 {
		goto b
	}
	c = so
	goto a
dK:
	si = *(*int32)(unsafe.Add(a, uint32(b)))
	dG = Fn9840(m, 1, si)
	a = m.M
	sj = m.ExcPending
	if sj != 0 {
		goto b
	}
	sk = *(*int32)(unsafe.Add(a, uint32(b-8)))
	bA = Fn9667(m, 544, sk, 0)
	a = m.M
	sl = m.ExcPending
	if sl != 0 {
		goto b
	}
	*(*uint16)(unsafe.Add(a, uint32(bA)+2)) = uint16(dG)
	if dG != 0 {
		goto i2
	}
	Fn9684(m, bA)
	a = m.M
	sm = m.ExcPending
	if sm != 0 {
		goto b
	}
	goto c
dJ:
	sc = *(*int32)(unsafe.Add(a, uint32(b-4)))
	dF = Fn9840(m, 1, sc)
	a = m.M
	sd = m.ExcPending
	if sd != 0 {
		goto b
	}
	se = *(*int32)(unsafe.Add(a, uint32(b-12)))
	sf = *(*int32)(unsafe.Add(a, uint32(b)))
	bz = Fn9667(m, 544, se, sf)
	a = m.M
	sg = m.ExcPending
	if sg != 0 {
		goto b
	}
	*(*uint16)(unsafe.Add(a, uint32(bz)+2)) = uint16(dF)
	if dF != 0 {
		goto i3
	}
	Fn9684(m, bz)
	a = m.M
	sh = m.ExcPending
	if sh != 0 {
		goto b
	}
	goto c
dI:
	r4 = *(*int32)(unsafe.Add(a, uint32(b)))
	r5 = Fn11469(m, d+56, r4)
	a = m.M
	r6 = m.ExcPending
	if r6 != 0 {
		goto b
	}
	if r5 != -1 {
		goto i4
	}
	k = b
	l = j
	n = f
	o = t
	p = g
	q = 1
	r = e
	goto d
dH:
	r0 = *(*int32)(unsafe.Add(a, uint32(b-8)))
	r1 = *(*int32)(unsafe.Add(a, uint32(b)))
	r2 = Fn9667(m, 544, r0, r1)
	a = m.M
	r3 = m.ExcPending
	if r3 != 0 {
		goto b
	}
	c = r2
	goto a
dG:
	rW = *(*int32)(unsafe.Add(a, uint32(b-8)))
	rX = *(*int32)(unsafe.Add(a, uint32(b)))
	rY = Fn9667(m, 540, rW, rX)
	a = m.M
	rZ = m.ExcPending
	if rZ != 0 {
		goto b
	}
	c = rY
	goto a
dF:
	rV = *(*int32)(unsafe.Add(a, uint32(b-4)))
	c = rV
	goto a
dE:
	rU = *(*int32)(unsafe.Add(a, uint32(b-4)))
	c = rU
	goto a
dD:
	rQ = *(*int32)(unsafe.Add(a, uint32(b-4)))
	rR = *(*int32)(unsafe.Add(a, uint32(b)))
	rS = Fn9678(m, rQ, rR)
	a = m.M
	rT = m.ExcPending
	if rT != 0 {
		goto b
	}
	c = rS
	goto a
dC:
	rN = *(*int32)(unsafe.Add(a, uint32(b)))
	rO = Fn9675(m, 142, rN)
	a = m.M
	rP = m.ExcPending
	if rP != 0 {
		goto b
	}
	c = rO
	goto a
dB:
	rM = *(*int32)(unsafe.Add(a, uint32(b-4)))
	c = rM
	goto a
dA:
	rI = *(*int32)(unsafe.Add(a, uint32(b-8)))
	rJ = *(*int32)(unsafe.Add(a, uint32(b)))
	rK = Fn9678(m, rI, rJ)
	a = m.M
	rL = m.ExcPending
	if rL != 0 {
		goto b
	}
	c = rK
	goto a
dz:
	rF = *(*int32)(unsafe.Add(a, uint32(b)))
	rG = Fn9675(m, 141, rF)
	a = m.M
	rH = m.ExcPending
	if rH != 0 {
		goto b
	}
	c = rG
	goto a
dy:
	rB = *(*int32)(unsafe.Add(a, uint32(b-4)))
	rC = *(*int32)(unsafe.Add(a, uint32(b)))
	rD = Fn9667(m, 539, rB, rC)
	a = m.M
	rE = m.ExcPending
	if rE != 0 {
		goto b
	}
	c = rD
	goto a
dx:
	rx = *(*int32)(unsafe.Add(a, uint32(b)))
	ry = *(*int32)(unsafe.Add(a, uint32(b-4)))
	rz = Fn9706(m, rx, ry)
	a = m.M
	rA = m.ExcPending
	if rA != 0 {
		goto b
	}
	c = rz
	goto a
dw:
	rw = *(*int32)(unsafe.Add(a, uint32(b)))
	c = rw
	goto a
dv:
	rj = *(*int32)(unsafe.Add(a, uint32(b)))
	rk = *(*int32)(unsafe.Add(a, uint32(b-44)))
	rl = *(*int32)(unsafe.Add(a, uint32(b-36)))
	rm = *(*int32)(unsafe.Add(a, uint32(b-40)))
	rn = *(*int32)(unsafe.Add(a, uint32(b-28)))
	ro = *(*int32)(unsafe.Add(a, uint32(b-32)))
	rp = *(*int32)(unsafe.Add(a, uint32(ro)+8))
	rq = *(*int32)(unsafe.Add(a, uint32(b-20)))
	dE = 0
	rr = *(*int32)(unsafe.Add(a, uint32(b-4)))
	rs = *(*int32)(unsafe.Add(a, uint32(b-12)))
	rt = Fn9668(m, 70, rj|(rk|rl), rm, rn, rp, rq, dE, rr, rs, dE)
	a = m.M
	ru = m.ExcPending
	if ru != 0 {
		goto b
	}
	rv = *(*int32)(unsafe.Add(a, uint32(b-8)))
	*(*int32)(unsafe.Add(a, _consts[28])) = rv
	c = rt
	goto a
du:
	rf = *(*int32)(unsafe.Add(a, uint32(b-4)))
	rg = *(*int32)(unsafe.Add(a, uint32(b-8)))
	dD = Fn9670(m, 776, rf, 0, rg)
	a = m.M
	rh = m.ExcPending
	if rh != 0 {
		goto b
	}
	ri = *(*int32)(unsafe.Add(a, uint32(b-16)))
	*(*uint16)(unsafe.Add(a, uint32(dD)+2)) = uint16(ri)
	c = dD
	goto a
dt:
	rc = *(*int32)(unsafe.Add(a, uint32(b-4)))
	dB = 0
	dC = Fn9670(m, 776, rc, dB, dB)
	a = m.M
	rd = m.ExcPending
	if rd != 0 {
		goto b
	}
	re = *(*int32)(unsafe.Add(a, uint32(b-12)))
	*(*uint16)(unsafe.Add(a, uint32(dC)+2)) = uint16(re)
	c = dC
	goto a
ds:
	q6 = *(*int32)(unsafe.Add(a, uint32(b-4)))
	q7 = *(*int32)(unsafe.Add(a, uint32(b)))
	q8 = Fn9675(m, 138, q7)
	a = m.M
	q9 = m.ExcPending
	if q9 != 0 {
		goto b
	}
	dA = Fn9670(m, 774, q6, q8, 0)
	a = m.M
	ra = m.ExcPending
	if ra != 0 {
		goto b
	}
	rb = *(*int32)(unsafe.Add(a, uint32(b-8)))
	*(*uint16)(unsafe.Add(a, uint32(dA)+2)) = uint16(rb)
	c = dA
	goto a
dr:
	q2 = *(*int32)(unsafe.Add(a, uint32(b-8)))
	q3 = *(*int32)(unsafe.Add(a, uint32(b-4)))
	dz = Fn9670(m, 774, q2, q3, 0)
	a = m.M
	q4 = m.ExcPending
	if q4 != 0 {
		goto b
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(b-12)))
	*(*uint16)(unsafe.Add(a, uint32(dz)+2)) = uint16(q5)
	c = dz
	goto a
dq:
	q0 = Fn9674(m, 132)
	a = m.M
	q1 = m.ExcPending
	if q1 != 0 {
		goto b
	}
	c = q0
	goto a
dp:
	qW = *(*int32)(unsafe.Add(a, uint32(b-4)))
	qX = *(*int32)(unsafe.Add(a, uint32(b)))
	qY = Fn9678(m, qW, qX)
	a = m.M
	qZ = m.ExcPending
	if qZ != 0 {
		goto b
	}
	c = qY
	goto a
do:
	qS = *(*int32)(unsafe.Add(a, uint32(b-8)))
	qT = *(*int32)(unsafe.Add(a, uint32(b)))
	qU = Fn9667(m, 532, qS, qT)
	a = m.M
	qV = m.ExcPending
	if qV != 0 {
		goto b
	}
	c = qU
	goto a
dn:
	qP = *(*int32)(unsafe.Add(a, uint32(b)))
	qQ = Fn9667(m, 532, qP, 0)
	a = m.M
	qR = m.ExcPending
	if qR != 0 {
		goto b
	}
	c = qQ
	goto a
dm:
	qM = *(*int32)(unsafe.Add(a, uint32(b)))
	qN = Fn9675(m, 132, qM)
	a = m.M
	qO = m.ExcPending
	if qO != 0 {
		goto b
	}
	c = qN
	goto a
dl:
	qI = *(*int32)(unsafe.Add(a, uint32(b-8)))
	qJ = *(*int32)(unsafe.Add(a, uint32(b)))
	qK = Fn9678(m, qI, qJ)
	a = m.M
	qL = m.ExcPending
	if qL != 0 {
		goto b
	}
	c = qK
	goto a
dk:
	qD = *(*int32)(unsafe.Add(a, uint32(b)))
	qE = Fn9666(m, 256, qD)
	a = m.M
	qF = m.ExcPending
	if qF != 0 {
		goto b
	}
	qG = Fn9666(m, 276, qE)
	a = m.M
	qH = m.ExcPending
	if qH != 0 {
		goto b
	}
	c = qG
	goto a
dj:
	qA = *(*int32)(unsafe.Add(a, uint32(b)))
	qB = Fn9675(m, 132, qA)
	a = m.M
	qC = m.ExcPending
	if qC != 0 {
		goto b
	}
	c = qB
	goto a
di:
	qw = *(*int32)(unsafe.Add(a, uint32(b-8)))
	qx = *(*int32)(unsafe.Add(a, uint32(b)))
	qy = Fn9678(m, qw, qx)
	a = m.M
	qz = m.ExcPending
	if qz != 0 {
		goto b
	}
	c = qy
	goto a
dh:
	qv = *(*int32)(unsafe.Add(a, uint32(b)))
	c = qv
	goto a
dg:
	qs = *(*int32)(unsafe.Add(a, uint32(b)))
	qt = Fn9666(m, 258, qs)
	a = m.M
	qu = m.ExcPending
	if qu != 0 {
		goto b
	}
	c = qt
	goto a
df:
	qn = *(*int32)(unsafe.Add(a, uint32(b-8)))
	qo = Fn9669(m, 4)
	a = m.M
	qp = m.ExcPending
	if qp != 0 {
		goto b
	}
	qq = Fn9667(m, 549, qn, qo)
	a = m.M
	qr = m.ExcPending
	if qr != 0 {
		goto b
	}
	c = qq
	goto a
de:
	ql = Fn9669(m, 4)
	a = m.M
	qm = m.ExcPending
	if qm != 0 {
		goto b
	}
	c = ql
	goto a
dd:
	dy = Fn9669(m, 4)
	a = m.M
	qj = m.ExcPending
	if qj != 0 {
		goto b
	}
	qk = 1
	*(*uint16)(unsafe.Add(a, uint32(dy)+2)) = uint16(qk)
	c = dy
	goto a
dc:
	qf = *(*int32)(unsafe.Add(a, uint32(b-8)))
	qg = *(*int32)(unsafe.Add(a, uint32(b)))
	qh = Fn9667(m, 549, qf, qg)
	a = m.M
	qi = m.ExcPending
	if qi != 0 {
		goto b
	}
	c = qh
	goto a
db:
	qb = *(*int32)(unsafe.Add(a, uint32(b-8)))
	qc = *(*int32)(unsafe.Add(a, uint32(b)))
	qd = Fn9679(m, qb, qc)
	a = m.M
	qe = m.ExcPending
	if qe != 0 {
		goto b
	}
	c = qd
	goto a
da:
	p8 = *(*int32)(unsafe.Add(a, uint32(b)))
	p9 = Fn9677(m, p8)
	a = m.M
	qa = m.ExcPending
	if qa != 0 {
		goto b
	}
	c = p9
	goto a
c9:
	X = *(*int32)(unsafe.Add(a, uint32(b-8)))
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = *(*int32)(unsafe.Add(a, _consts[27]))
	bp = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 32 <= uint32(bp-bq) {
		goto i5
	}
	di = 48
	dj = bp - Z
	if uint32(dj) <= uint32(di) {
		goto i6
	}
	br = dj
i7:
	B = Fn9485(m, br)
	a = m.M
	pX = m.ExcPending
	if pX != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = Z
	*(*int32)(unsafe.Add(a, _consts[27])) = B
	dk = B + br
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = dk
	dl = B + 48
	*(*int32)(unsafe.Add(a, uint32(B))) = dl
	aG = B
	bs = dk
	aH = dl
	h = B + 16
i8:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 2
	pY = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(pY)
	pZ = 128
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(pZ)
	if X != 0 {
		goto i9
	}
	if Y != 0 {
		goto ja
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	ds = *(*int32)(unsafe.Add(a, _consts[26]))
	bv = ds
	bw = ds
A:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bw
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	if dt == 4 {
		goto i
	}
	if dt == 549 {
		goto jb
	}
jc:
	du = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if du == 4 {
		goto i
	}
	if du != 549 {
		by = h
		goto B
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	p5 = int32(*(*uint16)(unsafe.Add(a, uint32(p4))))
	if p5 == 4 {
		goto i
	}
	by = h
B:
	c = by
	goto a
c8:
	pU = *(*int32)(unsafe.Add(a, uint32(b-8)))
	pV = Fn9677(m, pU)
	a = m.M
	pW = m.ExcPending
	if pW != 0 {
		goto b
	}
	c = pV
	goto a
c7:
	pT = *(*int32)(unsafe.Add(a, uint32(b-8)))
	c = pT
	goto a
c6:
	pR = Fn9674(m, 128)
	a = m.M
	pS = m.ExcPending
	if pS != 0 {
		goto b
	}
	c = pR
	goto a
c5:
	pN = *(*int32)(unsafe.Add(a, uint32(b-8)))
	pO = *(*int32)(unsafe.Add(a, uint32(b)))
	pP = Fn9679(m, pN, pO)
	a = m.M
	pQ = m.ExcPending
	if pQ != 0 {
		goto b
	}
	c = pP
	goto a
c4:
	pK = *(*int32)(unsafe.Add(a, uint32(b)))
	pL = Fn9677(m, pK)
	a = m.M
	pM = m.ExcPending
	if pM != 0 {
		goto b
	}
	c = pL
	goto a
c3:
	pJ = *(*int32)(unsafe.Add(a, uint32(b-8)))
	c = pJ
	goto a
c2:
	pH = Fn9674(m, 128)
	a = m.M
	pI = m.ExcPending
	if pI != 0 {
		goto b
	}
	c = pH
	goto a
c1:
	pG = *(*int32)(unsafe.Add(a, uint32(b)))
	c = pG
	goto a
c0:
	pC = *(*int32)(unsafe.Add(a, uint32(b-8)))
	pD = *(*int32)(unsafe.Add(a, uint32(b)))
	pE = Fn9678(m, pC, pD)
	a = m.M
	pF = m.ExcPending
	if pF != 0 {
		goto b
	}
	c = pE
	goto a
cZ:
	py = *(*int32)(unsafe.Add(a, uint32(b-8)))
	pz = *(*int32)(unsafe.Add(a, uint32(b)))
	pA = Fn9676(m, 145, py, pz)
	a = m.M
	pB = m.ExcPending
	if pB != 0 {
		goto b
	}
	c = pA
	goto a
cY:
	pu = *(*int32)(unsafe.Add(a, uint32(b-8)))
	pv = *(*int32)(unsafe.Add(a, uint32(b)))
	pw = Fn9678(m, pu, pv)
	a = m.M
	px = m.ExcPending
	if px != 0 {
		goto b
	}
	c = pw
	goto a
cX:
	pq = *(*int32)(unsafe.Add(a, uint32(b-8)))
	pr = *(*int32)(unsafe.Add(a, uint32(b)))
	ps = Fn9676(m, 144, pq, pr)
	a = m.M
	pt = m.ExcPending
	if pt != 0 {
		goto b
	}
	c = ps
	goto a
cW:
	pp = *(*int32)(unsafe.Add(a, uint32(b-4)))
	c = pp
	goto a
cV:
	po = *(*int32)(unsafe.Add(a, uint32(b)))
	c = po
	goto a
cU:
	dg = Fn9669(m, 1)
	a = m.M
	pm = m.ExcPending
	if pm != 0 {
		goto b
	}
	pn = 12
	*(*uint16)(unsafe.Add(a, uint32(dg)+2)) = uint16(pn)
	c = dg
	goto a
cT:
	df = Fn9669(m, 1)
	a = m.M
	pk = m.ExcPending
	if pk != 0 {
		goto b
	}
	pl = 7
	*(*uint16)(unsafe.Add(a, uint32(df)+2)) = uint16(pl)
	c = df
	goto a
cS:
	pj = *(*int32)(unsafe.Add(a, uint32(b)))
	c = pj
	goto a
cR:
	bo = *(*int32)(unsafe.Add(a, uint32(b)))
	ph = int32(*(*uint16)(unsafe.Add(a, uint32(bo)+2)))
	pi = ph | 256
	*(*uint16)(unsafe.Add(a, uint32(bo)+2)) = uint16(pi)
	c = bo
	goto a
cQ:
	pg = *(*int32)(unsafe.Add(a, uint32(b)))
	c = pg
	goto a
cP:
	pc = *(*int32)(unsafe.Add(a, uint32(b-8)))
	pd = *(*int32)(unsafe.Add(a, uint32(b)))
	pe = Fn9678(m, pc, pd)
	a = m.M
	pf = m.ExcPending
	if pf != 0 {
		goto b
	}
	c = pe
	goto a
cO:
	o8 = *(*int32)(unsafe.Add(a, uint32(b-8)))
	o9 = *(*int32)(unsafe.Add(a, uint32(b)))
	pa = Fn9676(m, 145, o8, o9)
	a = m.M
	pb = m.ExcPending
	if pb != 0 {
		goto b
	}
	c = pa
	goto a
cN:
	o4 = *(*int32)(unsafe.Add(a, uint32(b-8)))
	o5 = *(*int32)(unsafe.Add(a, uint32(b)))
	o6 = Fn9678(m, o4, o5)
	a = m.M
	o7 = m.ExcPending
	if o7 != 0 {
		goto b
	}
	c = o6
	goto a
cM:
	o0 = *(*int32)(unsafe.Add(a, uint32(b-8)))
	o1 = *(*int32)(unsafe.Add(a, uint32(b)))
	o2 = Fn9676(m, 144, o0, o1)
	a = m.M
	o3 = m.ExcPending
	if o3 != 0 {
		goto b
	}
	c = o2
	goto a
cL:
	oZ = *(*int32)(unsafe.Add(a, uint32(b-4)))
	c = oZ
	goto a
cK:
	oY = *(*int32)(unsafe.Add(a, uint32(b)))
	c = oY
	goto a
cJ:
	de = Fn9669(m, 1)
	a = m.M
	oW = m.ExcPending
	if oW != 0 {
		goto b
	}
	oX = 15
	*(*uint16)(unsafe.Add(a, uint32(de)+2)) = uint16(oX)
	c = de
	goto a
cI:
	oV = *(*int32)(unsafe.Add(a, uint32(b)))
	c = oV
	goto a
cH:
	oU = *(*int32)(unsafe.Add(a, uint32(b)))
	c = oU
	goto a
cG:
	bn = *(*int32)(unsafe.Add(a, uint32(b)))
	oS = int32(*(*uint16)(unsafe.Add(a, uint32(bn)+2)))
	oT = oS | 256
	*(*uint16)(unsafe.Add(a, uint32(bn)+2)) = uint16(oT)
	c = bn
	goto a
cF:
	oR = *(*int32)(unsafe.Add(a, uint32(b)))
	c = oR
	goto a
cE:
	oG = *(*int32)(unsafe.Add(a, uint32(b-20)))
	oH = *(*int32)(unsafe.Add(a, uint32(b-24)))
	oI = *(*int32)(unsafe.Add(a, uint32(b-32)))
	oJ = *(*int32)(unsafe.Add(a, uint32(b-8)))
	oK = *(*int32)(unsafe.Add(a, uint32(b-16)))
	oL = *(*int32)(unsafe.Add(a, uint32(b-28)))
	dc = *(*int32)(unsafe.Add(a, uint32(b-4)))
	if dc != 0 {
		goto jd
	}
	dd = 0
je:
	oO = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d+52))) = oO
	*(*int32)(unsafe.Add(a, uint32(d+48))) = dd
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = oJ
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = oK
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = oL
	oP = Fn9673(m, oG|(oH|oI), d+32)
	a = m.M
	oQ = m.ExcPending
	if oQ != 0 {
		goto b
	}
	c = oP
	goto a
cD:
	ow = *(*int32)(unsafe.Add(a, uint32(b-12)))
	ox = *(*int32)(unsafe.Add(a, uint32(b-16)))
	oy = *(*int32)(unsafe.Add(a, uint32(b-24)))
	oz = *(*int32)(unsafe.Add(a, uint32(b-8)))
	oA = *(*int32)(unsafe.Add(a, uint32(b-20)))
	da = *(*int32)(unsafe.Add(a, uint32(b-4)))
	if da != 0 {
		goto jf
	}
	db = 0
jg:
	oD = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d+20))) = oD
	*(*int32)(unsafe.Add(a, uint32(d+16))) = db
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = oz
	*(*int32)(unsafe.Add(a, uint32(d))) = oA
	oE = Fn9673(m, ow|(ox|oy), d)
	a = m.M
	oF = m.ExcPending
	if oF != 0 {
		goto b
	}
	c = oE
	goto a
cC:
	ou = *(*int32)(unsafe.Add(a, uint32(b)))
	c9 = Fn9841(m, 3, ou)
	a = m.M
	ov = m.ExcPending
	if ov != 0 {
		goto b
	}
	if c9 == 0 {
		goto c
	}
	c = c9
	goto a
cB:
	ot = *(*int32)(unsafe.Add(a, uint32(b)))
	c = ot
	goto a
cA:
	op = *(*int32)(unsafe.Add(a, uint32(b)))
	oq = *(*int32)(unsafe.Add(a, uint32(b-4)))
	or = Fn9706(m, op, oq)
	a = m.M
	os = m.ExcPending
	if os != 0 {
		goto b
	}
	c = or
	goto a
cz:
	ol = *(*int32)(unsafe.Add(a, uint32(b-8)))
	om = *(*int32)(unsafe.Add(a, uint32(b)))
	on = Fn9678(m, ol, om)
	a = m.M
	oo = m.ExcPending
	if oo != 0 {
		goto b
	}
	c = on
	goto a
cy:
	oi = *(*int32)(unsafe.Add(a, uint32(b)))
	oj = Fn9675(m, 136, oi)
	a = m.M
	ok = m.ExcPending
	if ok != 0 {
		goto b
	}
	c = oj
	goto a
cx:
	og = Fn9674(m, 136)
	a = m.M
	oh = m.ExcPending
	if oh != 0 {
		goto b
	}
	c = og
	goto a
cw:
	of = *(*int32)(unsafe.Add(a, uint32(b-4)))
	c = of
	goto a
cv:
	n9 = *(*int32)(unsafe.Add(a, uint32(b-20)))
	oa = *(*int32)(unsafe.Add(a, uint32(b-8)))
	ob = Fn9667(m, 535, 0, oa)
	a = m.M
	oc = m.ExcPending
	if oc != 0 {
		goto b
	}
	od = Fn9678(m, n9, ob)
	a = m.M
	oe = m.ExcPending
	if oe != 0 {
		goto b
	}
	c = od
	goto a
cu:
	n8 = *(*int32)(unsafe.Add(a, uint32(b-8)))
	c = n8
	goto a
ct:
	n1 = *(*int32)(unsafe.Add(a, uint32(b-24)))
	n2 = *(*int32)(unsafe.Add(a, uint32(b-12)))
	n3 = *(*int32)(unsafe.Add(a, uint32(b)))
	n4 = Fn9667(m, 535, n2, n3)
	a = m.M
	n5 = m.ExcPending
	if n5 != 0 {
		goto b
	}
	n6 = Fn9678(m, n1, n4)
	a = m.M
	n7 = m.ExcPending
	if n7 != 0 {
		goto b
	}
	c = n6
	goto a
cs:
	nV = *(*int32)(unsafe.Add(a, uint32(b-12)))
	nW = *(*int32)(unsafe.Add(a, uint32(b)))
	nX = Fn9667(m, 535, nV, nW)
	a = m.M
	nY = m.ExcPending
	if nY != 0 {
		goto b
	}
	nZ = Fn9675(m, 133, nX)
	a = m.M
	n0 = m.ExcPending
	if n0 != 0 {
		goto b
	}
	c = nZ
	goto a
cr:
	nP = *(*int32)(unsafe.Add(a, uint32(b-8)))
	nQ = *(*int32)(unsafe.Add(a, uint32(b)))
	nR = Fn9667(m, 535, 0, nQ)
	a = m.M
	nS = m.ExcPending
	if nS != 0 {
		goto b
	}
	nT = Fn9678(m, nP, nR)
	a = m.M
	nU = m.ExcPending
	if nU != 0 {
		goto b
	}
	c = nT
	goto a
cq:
	nO = *(*int32)(unsafe.Add(a, uint32(b)))
	c = nO
	goto a
cp:
	nH = *(*int32)(unsafe.Add(a, uint32(b-20)))
	nI = *(*int32)(unsafe.Add(a, uint32(b-8)))
	nJ = *(*int32)(unsafe.Add(a, uint32(b)))
	nK = Fn9667(m, 535, nI, nJ)
	a = m.M
	nL = m.ExcPending
	if nL != 0 {
		goto b
	}
	nM = Fn9678(m, nH, nK)
	a = m.M
	nN = m.ExcPending
	if nN != 0 {
		goto b
	}
	c = nM
	goto a
co:
	nB = *(*int32)(unsafe.Add(a, uint32(b-8)))
	nC = *(*int32)(unsafe.Add(a, uint32(b)))
	nD = Fn9667(m, 535, nB, nC)
	a = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto b
	}
	nF = Fn9675(m, 133, nD)
	a = m.M
	nG = m.ExcPending
	if nG != 0 {
		goto b
	}
	c = nF
	goto a
cn:
	nA = *(*int32)(unsafe.Add(a, uint32(b-8)))
	c = nA
	goto a
cm:
	nz = *(*int32)(unsafe.Add(a, uint32(b)))
	c = nz
	goto a
cl:
	nv = *(*int32)(unsafe.Add(a, uint32(b-8)))
	nw = *(*int32)(unsafe.Add(a, uint32(b)))
	nx = Fn9678(m, nv, nw)
	a = m.M
	ny = m.ExcPending
	if ny != 0 {
		goto b
	}
	c = nx
	goto a
ck:
	ns = *(*int32)(unsafe.Add(a, uint32(b)))
	nt = Fn9675(m, 131, ns)
	a = m.M
	nu = m.ExcPending
	if nu != 0 {
		goto b
	}
	c = nt
	goto a
cj:
	np = *(*int32)(unsafe.Add(a, uint32(b)))
	nq = Fn9667(m, 548, 0, np)
	a = m.M
	nr = m.ExcPending
	if nr != 0 {
		goto b
	}
	c = nq
	goto a
ci:
	nl = *(*int32)(unsafe.Add(a, uint32(b-12)))
	nm = *(*int32)(unsafe.Add(a, uint32(b)))
	nn = Fn9667(m, 548, nl, nm)
	a = m.M
	no = m.ExcPending
	if no != 0 {
		goto b
	}
	c = nn
	goto a
ch:
	nh = *(*int32)(unsafe.Add(a, uint32(b-8)))
	ni = *(*int32)(unsafe.Add(a, uint32(b)))
	nj = Fn9678(m, nh, ni)
	a = m.M
	nk = m.ExcPending
	if nk != 0 {
		goto b
	}
	c = nj
	goto a
cg:
	ne = *(*int32)(unsafe.Add(a, uint32(b)))
	nf = Fn9675(m, 148, ne)
	a = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto b
	}
	c = nf
	goto a
cf:
	nd = *(*int32)(unsafe.Add(a, uint32(b-4)))
	c = nd
	goto a
ce:
	nb = Fn9674(m, 148)
	a = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto b
	}
	c = nb
	goto a
cd:
	m7 = *(*int32)(unsafe.Add(a, uint32(b-16)))
	m8 = *(*int32)(unsafe.Add(a, uint32(b-4)))
	m9 = Fn9667(m, 547, m7, m8)
	a = m.M
	na = m.ExcPending
	if na != 0 {
		goto b
	}
	c = m9
	goto a
cc:
	m1 = *(*int32)(unsafe.Add(a, uint32(b-12)))
	m2 = *(*int32)(unsafe.Add(a, uint32(b)))
	c8 = Fn9667(m, 537, 0, m2)
	a = m.M
	m3 = m.ExcPending
	if m3 != 0 {
		goto b
	}
	m4 = 2
	*(*uint16)(unsafe.Add(a, uint32(c8)+2)) = uint16(m4)
	m5 = Fn9678(m, m1, c8)
	a = m.M
	m6 = m.ExcPending
	if m6 != 0 {
		goto b
	}
	c = m5
	goto a
cb:
	mV = *(*int32)(unsafe.Add(a, uint32(b-12)))
	mW = *(*int32)(unsafe.Add(a, uint32(b)))
	mX = Fn9667(m, 537, 0, mW)
	a = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto b
	}
	mZ = Fn9678(m, mV, mX)
	a = m.M
	m0 = m.ExcPending
	if m0 != 0 {
		goto b
	}
	c = mZ
	goto a
ca:
	mO = *(*int32)(unsafe.Add(a, uint32(b-16)))
	mP = *(*int32)(unsafe.Add(a, uint32(b-8)))
	mQ = *(*int32)(unsafe.Add(a, uint32(b)))
	c7 = Fn9667(m, 537, mP, mQ)
	a = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto b
	}
	mS = 2
	*(*uint16)(unsafe.Add(a, uint32(c7)+2)) = uint16(mS)
	mT = Fn9678(m, mO, c7)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto b
	}
	c = mT
	goto a
b9:
	mH = *(*int32)(unsafe.Add(a, uint32(b-16)))
	mI = *(*int32)(unsafe.Add(a, uint32(b-8)))
	mJ = *(*int32)(unsafe.Add(a, uint32(b)))
	mK = Fn9667(m, 537, mI, mJ)
	a = m.M
	mL = m.ExcPending
	if mL != 0 {
		goto b
	}
	mM = Fn9678(m, mH, mK)
	a = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto b
	}
	c = mM
	goto a
b8:
	mF = Fn9674(m, 134)
	a = m.M
	mG = m.ExcPending
	if mG != 0 {
		goto b
	}
	c = mF
	goto a
b7:
	mE = *(*int32)(unsafe.Add(a, uint32(b-8)))
	c = mE
	goto a
b6:
	mD = *(*int32)(unsafe.Add(a, uint32(b-8)))
	c = mD
	goto a
b5:
	mC = *(*int32)(unsafe.Add(a, uint32(b-4)))
	c = mC
	goto a
b4:
	mB = *(*int32)(unsafe.Add(a, uint32(b-4)))
	c = mB
	goto a
b3:
	mA = *(*int32)(unsafe.Add(a, uint32(b-8)))
	c = mA
	goto a
b2:
	mz = *(*int32)(unsafe.Add(a, uint32(b)))
	c = mz
	goto a
b1:
	my = *(*int32)(unsafe.Add(a, uint32(b-8)))
	c = my
	goto a
b0:
	mx = *(*int32)(unsafe.Add(a, uint32(b)))
	c = mx
	goto a
bZ:
	mw = *(*int32)(unsafe.Add(a, uint32(b-8)))
	c = mw
	goto a
bY:
	mv = *(*int32)(unsafe.Add(a, uint32(b)))
	c = mv
	goto a
bX:
	c6 = *(*int32)(unsafe.Add(a, uint32(b-4)))
	mu = 3
	*(*uint16)(unsafe.Add(a, uint32(c6)+2)) = uint16(mu)
	c = c6
	goto a
bW:
	c5 = *(*int32)(unsafe.Add(a, uint32(b-4)))
	mt = 1
	*(*uint16)(unsafe.Add(a, uint32(c5)+2)) = uint16(mt)
	c = c5
	goto a
bV:
	mq = *(*int32)(unsafe.Add(a, uint32(b)))
	mr = Fn9666(m, 280, mq)
	a = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto b
	}
	c = mr
	goto a
bU:
	mp = *(*int32)(unsafe.Add(a, uint32(b)))
	c = mp
	goto a
bT:
	mo = *(*int32)(unsafe.Add(a, uint32(b)))
	c = mo
	goto a
bS:
	mn = *(*int32)(unsafe.Add(a, uint32(b)))
	c = mn
	goto a
bR:
	mh = *(*int32)(unsafe.Add(a, uint32(b-8)))
	mi = *(*int32)(unsafe.Add(a, uint32(b-4)))
	c3 = *(*int32)(unsafe.Add(a, uint32(b-12)))
	if c3 != 0 {
		goto jh
	}
	c4 = 0
ji:
	ml = Fn9671(m, 1026, mh, mi, c4, 0)
	a = m.M
	mm = m.ExcPending
	if mm != 0 {
		goto b
	}
	c = ml
	goto a
bQ:
	mg = *(*int32)(unsafe.Add(a, uint32(b)))
	c = mg
	goto a
bP:
	l7 = *(*int32)(unsafe.Add(a, uint32(b-28)))
	l8 = *(*int32)(unsafe.Add(a, uint32(b-12)))
	l9 = *(*int32)(unsafe.Add(a, uint32(b-24)))
	ma = *(*int32)(unsafe.Add(a, uint32(l9)+8))
	c2 = 0
	mb = *(*int32)(unsafe.Add(a, uint32(b-16)))
	mc = *(*int32)(unsafe.Add(a, uint32(b-4)))
	md = *(*int32)(unsafe.Add(a, uint32(b-20)))
	me = Fn9668(m, 71, 268435488, l7, l8, ma, c2, mb, mc, c2, md)
	a = m.M
	mf = m.ExcPending
	if mf != 0 {
		goto b
	}
	c = me
	goto a
bO:
	l6 = *(*int32)(unsafe.Add(a, _consts[26]))
	c = l6
	goto a
bN:
	lY = *(*int32)(unsafe.Add(a, uint32(b-24)))
	lZ = *(*int32)(unsafe.Add(a, uint32(b-12)))
	l0 = *(*int32)(unsafe.Add(a, uint32(b-20)))
	l1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bm = 0
	l2 = *(*int32)(unsafe.Add(a, uint32(b-16)))
	l3 = *(*int32)(unsafe.Add(a, uint32(b-4)))
	l4 = Fn9668(m, 71, 1, lY, lZ, l1, bm, l2, l3, bm, bm)
	a = m.M
	l5 = m.ExcPending
	if l5 != 0 {
		goto b
	}
	c = l4
	goto a
bM:
	lX = *(*int32)(unsafe.Add(a, _consts[26]))
	c = lX
	goto a
bL:
	lQ = *(*int32)(unsafe.Add(a, uint32(b-20)))
	lR = *(*int32)(unsafe.Add(a, uint32(b-12)))
	lS = *(*int32)(unsafe.Add(a, uint32(b-16)))
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+8))
	aF = 0
	lU = *(*int32)(unsafe.Add(a, uint32(b-4)))
	lV = Fn9668(m, 71, 2, lQ, lR, lT, aF, aF, lU, aF, aF)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto b
	}
	c = lV
	goto a
bK:
	lP = *(*int32)(unsafe.Add(a, _consts[26]))
	c = lP
	goto a
bJ:
	c = 73728
	goto a
bI:
	c = 32
	goto a
bH:
	c = 64
	goto a
bG:
	lO = *(*int32)(unsafe.Add(a, uint32(b)))
	c = lO
	goto a
bF:
	lL = *(*int32)(unsafe.Add(a, uint32(b-4)))
	lM = *(*int32)(unsafe.Add(a, uint32(b)))
	c1 = Fn9842(m, lL, lM)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto b
	}
	if c1 == 0 {
		goto c
	}
	c = c1
	goto a
bE:
	lJ = *(*int32)(unsafe.Add(a, uint32(b)))
	c0 = Fn9842(m, 0, lJ)
	a = m.M
	lK = m.ExcPending
	if lK != 0 {
		goto b
	}
	if c0 == 0 {
		goto c
	}
	c = c0
	goto a
bD:
	cV = *(*int32)(unsafe.Add(a, uint32(b-4)))
	cW = *(*int32)(unsafe.Add(a, uint32(b)))
	bk = cV & cW
	if bk&64 != 0 {
		aE = 8895802
		goto m
	}
	if bk&32 != 0 {
		aE = 8895884
		goto m
	}
	if bk&65536 != 0 {
		aE = 8895758
		goto m
	}
	cX = cW | cV
	cY = 96
	if cX&cY != cY {
		bl = cX
		goto jj
	}
	aE = 8513201
m:
	cZ = 0
	lG = *(*int32)(unsafe.Add(a, _consts[23]))
	lH = Fn9980(m, lG, aE, cZ)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto b
	}
	bl = cZ
jj:
	if bl == 0 {
		goto c
	}
	c = bl
	goto a
bC:
	lF = *(*int32)(unsafe.Add(a, uint32(b)))
	c = lF
	goto a
bB:
	bj = 0
	lw = *(*int32)(unsafe.Add(a, uint32(b-28)))
	lx = *(*int32)(unsafe.Add(a, uint32(b-12)))
	ly = *(*int32)(unsafe.Add(a, uint32(b-24)))
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+8))
	lA = *(*int32)(unsafe.Add(a, uint32(b-20)))
	lB = *(*int32)(unsafe.Add(a, uint32(b-16)))
	lC = *(*int32)(unsafe.Add(a, uint32(b-4)))
	lD = Fn9668(m, 71, bj, lw, lx, lz, lA, lB, lC, bj, bj)
	a = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto b
	}
	c = lD
	goto a
bA:
	lv = *(*int32)(unsafe.Add(a, _consts[26]))
	c = lv
	goto a
bz:
	ll = *(*int32)(unsafe.Add(a, uint32(b-36)))
	lm = *(*int32)(unsafe.Add(a, uint32(b-28)))
	ln = *(*int32)(unsafe.Add(a, uint32(b-12)))
	lo = *(*int32)(unsafe.Add(a, uint32(b-24)))
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+8))
	lq = *(*int32)(unsafe.Add(a, uint32(b-20)))
	lr = *(*int32)(unsafe.Add(a, uint32(b-16)))
	ls = *(*int32)(unsafe.Add(a, uint32(b-4)))
	cU = 0
	lt = Fn9668(m, 71, ll, lm, ln, lp, lq, lr, ls, cU, cU)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto b
	}
	c = lt
	goto a
by:
	lk = *(*int32)(unsafe.Add(a, _consts[26]))
	c = lk
	goto a
bx:
	c = 16
	goto a
bw:
	c = 8
	goto a
bv:
	k8 = *(*int32)(unsafe.Add(a, uint32(b)))
	k9 = *(*int32)(unsafe.Add(a, uint32(b-44)))
	la = *(*int32)(unsafe.Add(a, uint32(b-48)))
	lb = *(*int32)(unsafe.Add(a, uint32(b-36)))
	lc = *(*int32)(unsafe.Add(a, uint32(b-40)))
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+8))
	le = *(*int32)(unsafe.Add(a, uint32(b-28)))
	cT = 0
	lf = *(*int32)(unsafe.Add(a, uint32(b-8)))
	lg = *(*int32)(unsafe.Add(a, uint32(b-20)))
	lh = Fn9668(m, 68, k8|k9, la, lb, ld, le, cT, lf, lg, cT)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto b
	}
	lj = *(*int32)(unsafe.Add(a, uint32(b-16)))
	*(*int32)(unsafe.Add(a, _consts[28])) = lj
	c = lh
	goto a
bu:
	k3 = *(*int32)(unsafe.Add(a, uint32(b)))
	k4 = Fn11469(m, d+56, k3)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto b
	}
	if k4 != -1 {
		goto jk
	}
	k = b
	l = j
	n = f
	o = t
	p = g
	q = 1
	r = e
	goto d
bt:
	k2 = *(*int32)(unsafe.Add(a, uint32(b)))
	c = k2
	goto a
bs:
	kZ = *(*int32)(unsafe.Add(a, uint32(b)))
	k0 = Fn9666(m, 277, kZ)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto b
	}
	c = k0
	goto a
br:
	kV = *(*int32)(unsafe.Add(a, uint32(b-8)))
	kW = *(*int32)(unsafe.Add(a, uint32(b)))
	kX = Fn9678(m, kV, kW)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto b
	}
	c = kX
	goto a
bq:
	kS = *(*int32)(unsafe.Add(a, uint32(b)))
	kT = Fn9675(m, 132, kS)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto b
	}
	c = kT
	goto a
bp:
	kR = *(*int32)(unsafe.Add(a, uint32(b-4)))
	c = kR
	goto a
bo:
	kQ = *(*int32)(unsafe.Add(a, uint32(b)))
	c = kQ
	goto a
bn:
	kM = *(*int32)(unsafe.Add(a, uint32(b-8)))
	kN = *(*int32)(unsafe.Add(a, uint32(b)))
	kO = Fn9678(m, kM, kN)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto b
	}
	c = kO
	goto a
bm:
	kJ = *(*int32)(unsafe.Add(a, uint32(b)))
	kK = Fn9675(m, 141, kJ)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto b
	}
	c = kK
	goto a
bl:
	kB = *(*int32)(unsafe.Add(a, uint32(b-32)))
	kC = *(*int32)(unsafe.Add(a, uint32(b-20)))
	kD = *(*int32)(unsafe.Add(a, uint32(b-16)))
	kE = *(*int32)(unsafe.Add(a, uint32(b-4)))
	kF = Fn9670(m, 773, kC, kD, kE)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto b
	}
	kH = Fn9678(m, kB, kF)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto b
	}
	c = kH
	goto a
bk:
	kz = Fn9674(m, 135)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto b
	}
	c = kz
	goto a
bj:
	kw = *(*int32)(unsafe.Add(a, uint32(b-4)))
	kx = Fn9666(m, 262, kw)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto b
	}
	c = kx
	goto a
bi:
	kt = *(*int32)(unsafe.Add(a, uint32(b-4)))
	ku = Fn9666(m, 279, kt)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto b
	}
	c = ku
	goto a
bh:
	kq = *(*int32)(unsafe.Add(a, uint32(b-4)))
	kr = Fn9666(m, 284, kq)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto b
	}
	c = kr
	goto a
bg:
	kl = *(*int32)(unsafe.Add(a, uint32(b-12)))
	km = *(*int32)(unsafe.Add(a, uint32(b-4)))
	kn = *(*int32)(unsafe.Add(a, uint32(b)))
	ko = Fn9670(m, 772, kl, km, kn)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto b
	}
	c = ko
	goto a
bf:
	c = 0
	goto a
be:
	kh = *(*int32)(unsafe.Add(a, uint32(b-12)))
	ki = *(*int32)(unsafe.Add(a, uint32(b)))
	kj = Fn9667(m, 538, kh, ki)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto b
	}
	c = kj
	goto a
bd:
	a9 = *(*int32)(unsafe.Add(a, uint32(b-4)))
	cx = 0
	jw = m.G0
	aD = jw - 16
	m.G0 = aD
	jx = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if jx == cx {
		goto jl
	}
	ba = a9 + 12
	cy = cx
jm:
	cz = *(*int32)(unsafe.Add(a, uint32(ba)))
	jy = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(jy)+8))
	jz = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	if jz != 8 {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	cB = cA + 16
	cC = 8762804
	if cB == cC {
		goto jn
	}
	bc = cB
	bd = cC
	cD = 8
jo:
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(jA)+uint32(_consts[6]))))
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(jB)+uint32(_consts[6]))))
	if cE == cF {
		goto jp
	}
	bf = cE - cF
C:
	if bf != 0 {
		goto f
	}
	jC = int32(*(*uint16)(unsafe.Add(a, uint32(bb))))
	if jC != 64 {
		goto jq
	}
	jG = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if jG == 1 {
		goto jr
	}
	Fn11863(m, 128, 8535635, 0)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto b
	}
f:
	cR = 1
	cS = cy + cR
	kg = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if uint32(cS) < uint32(kg) {
		ba = ba + 4
		cy = cS
		goto jm
	}
	bi = cR
D:
	m.G0 = aD + 16
	if bi == 0 {
		goto c
	}
	c = G
	goto a
bc:
	jq = *(*int32)(unsafe.Add(a, uint32(b-24)))
	jr = *(*int32)(unsafe.Add(a, uint32(b-8)))
	js = *(*int32)(unsafe.Add(a, uint32(b-16)))
	jt = *(*int32)(unsafe.Add(a, uint32(b)))
	ju = Fn9671(m, 1025, jq, jr, js, jt)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto b
	}
	c = ju
	goto a
bb:
	jl = *(*int32)(unsafe.Add(a, uint32(b-16)))
	jm = *(*int32)(unsafe.Add(a, uint32(b-8)))
	jn = *(*int32)(unsafe.Add(a, uint32(b)))
	jo = Fn9671(m, 1025, jl, jm, 0, jn)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto b
	}
	c = jo
	goto a
ba:
	jk = *(*int32)(unsafe.Add(a, uint32(b-12)))
	c = jk
	goto a
a9:
	jj = *(*int32)(unsafe.Add(a, uint32(b-4)))
	c = jj
	goto a
a8:
	jg = *(*int32)(unsafe.Add(a, uint32(b)))
	jh = Fn9666(m, 282, jg)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto b
	}
	c = jh
	goto a
a7:
	jf = *(*int32)(unsafe.Add(a, uint32(b-4)))
	c = jf
	goto a
a6:
	je = *(*int32)(unsafe.Add(a, uint32(b-4)))
	c = je
	goto a
a5:
	jd = *(*int32)(unsafe.Add(a, uint32(b-4)))
	c = jd
	goto a
a4:
	ja = *(*int32)(unsafe.Add(a, uint32(b-4)))
	jb = Fn9666(m, 278, ja)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto b
	}
	c = jb
	goto a
a3:
	i7 = *(*int32)(unsafe.Add(a, uint32(b-4)))
	i8 = Fn9666(m, 286, i7)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto b
	}
	c = i8
	goto a
a2:
	i4 = *(*int32)(unsafe.Add(a, uint32(b-4)))
	i5 = Fn9666(m, 285, i4)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto b
	}
	c = i5
	goto a
a1:
	i0 = *(*int32)(unsafe.Add(a, uint32(b-8)))
	i1 = *(*int32)(unsafe.Add(a, uint32(b)))
	i2 = Fn9667(m, 536, i0, i1)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto b
	}
	c = i2
	goto a
a0:
	iU = *(*int32)(unsafe.Add(a, uint32(b-24)))
	iV = *(*int32)(unsafe.Add(a, uint32(b-16)))
	iW = *(*int32)(unsafe.Add(a, uint32(b-8)))
	iX = *(*int32)(unsafe.Add(a, uint32(b)))
	iY = Fn9671(m, 1024, iU, iV, iW, iX)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto b
	}
	c = iY
	goto a
aZ:
	iQ = *(*int32)(unsafe.Add(a, uint32(b-20)))
	iR = *(*int32)(unsafe.Add(a, uint32(b-8)))
	iS = Fn9667(m, 534, iQ, iR)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto b
	}
	c = iS
	goto a
aY:
	iM = *(*int32)(unsafe.Add(a, uint32(b-8)))
	iN = *(*int32)(unsafe.Add(a, uint32(b)))
	iO = Fn9667(m, 533, iM, iN)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto b
	}
	c = iO
	goto a
aX:
	iL = *(*int32)(unsafe.Add(a, uint32(b)))
	c = iL
	goto a
aW:
	iK = *(*int32)(unsafe.Add(a, uint32(b-4)))
	c = iK
	goto a
aU:
	iG = *(*int32)(unsafe.Add(a, uint32(b)))
	iH = *(*int32)(unsafe.Add(a, uint32(b-4)))
	iI = Fn9706(m, iG, iH)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto b
	}
	c = iI
	goto a
aT:
	iF = *(*int32)(unsafe.Add(a, uint32(b)))
	c = iF
	goto a
aS:
	iD = Fn9674(m, 132)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto b
	}
	c = iD
	goto a
aR:
	iz = *(*int32)(unsafe.Add(a, uint32(b-4)))
	iA = *(*int32)(unsafe.Add(a, uint32(b)))
	iB = Fn9678(m, iz, iA)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto b
	}
	c = iB
	goto a
aQ:
	iw = *(*int32)(unsafe.Add(a, uint32(b)))
	ix = Fn9675(m, 139, iw)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto b
	}
	c = ix
	goto a
aP:
	is = *(*int32)(unsafe.Add(a, uint32(b-8)))
	it = *(*int32)(unsafe.Add(a, uint32(b)))
	iu = Fn9678(m, is, it)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto b
	}
	c = iu
	goto a
aO:
	io = *(*int32)(unsafe.Add(a, uint32(b-8)))
	ip = *(*int32)(unsafe.Add(a, uint32(b)))
	iq = Fn9667(m, 543, io, ip)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto b
	}
	c = iq
	goto a
aN:
	il = *(*int32)(unsafe.Add(a, uint32(b)))
	im = Fn9667(m, 543, il, 0)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto b
	}
	c = im
	goto a
aM:
	ih = *(*int32)(unsafe.Add(a, uint32(b-8)))
	ii = *(*int32)(unsafe.Add(a, uint32(b)))
	ij = Fn9667(m, 543, ih, ii)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto b
	}
	c = ij
	goto a
aL:
	id = *(*int32)(unsafe.Add(a, uint32(b)))
	ie = Fn9667(m, 543, id, 0)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto b
	}
	c = ie
	goto a
aK:
	cw = *(*int32)(unsafe.Add(a, uint32(b)))
	ic = *(*int32)(unsafe.Add(a, uint32(b-4)))
	*(*uint16)(unsafe.Add(a, uint32(cw)+2)) = uint16(ic)
	c = cw
	goto a
aJ:
	cv = *(*int32)(unsafe.Add(a, uint32(b)))
	ib = 1
	*(*uint16)(unsafe.Add(a, uint32(cv)+2)) = uint16(ib)
	c = cv
	goto a
aI:
	h8 = *(*int32)(unsafe.Add(a, uint32(b)))
	h9 = Fn9675(m, 143, h8)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto b
	}
	c = h9
	goto a
aH:
	h4 = *(*int32)(unsafe.Add(a, uint32(b-8)))
	h5 = *(*int32)(unsafe.Add(a, uint32(b)))
	h6 = Fn9678(m, h4, h5)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto b
	}
	c = h6
	goto a
aG:
	h1 = *(*int32)(unsafe.Add(a, uint32(b)))
	h2 = Fn9675(m, 143, h1)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto b
	}
	c = h2
	goto a
aF:
	hX = *(*int32)(unsafe.Add(a, uint32(b-8)))
	hY = *(*int32)(unsafe.Add(a, uint32(b)))
	hZ = Fn9678(m, hX, hY)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto b
	}
	c = hZ
	goto a
aE:
	hU = *(*int32)(unsafe.Add(a, uint32(b)))
	hV = Fn9675(m, 143, hU)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto b
	}
	c = hV
	goto a
aD:
	hQ = *(*int32)(unsafe.Add(a, uint32(b-8)))
	hR = *(*int32)(unsafe.Add(a, uint32(b)))
	hS = Fn9678(m, hQ, hR)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto b
	}
	c = hS
	goto a
aC:
	hM = *(*int32)(unsafe.Add(a, uint32(b-20)))
	hN = *(*int32)(unsafe.Add(a, uint32(b-8)))
	hO = Fn9667(m, 545, hM, hN)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto b
	}
	c = hO
	goto a
aB:
	hI = *(*int32)(unsafe.Add(a, uint32(b-20)))
	hJ = *(*int32)(unsafe.Add(a, uint32(b-8)))
	hK = Fn9667(m, 545, hI, hJ)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto b
	}
	c = hK
	goto a
aA:
	c = 4
	goto a
az:
	c = 2
	goto a
ay:
	cu = *(*int32)(unsafe.Add(a, uint32(b-4)))
	hH = *(*int32)(unsafe.Add(a, uint32(b-8)))
	*(*uint16)(unsafe.Add(a, uint32(cu)+2)) = uint16(hH)
	c = cu
	goto a
ax:
	ct = *(*int32)(unsafe.Add(a, uint32(b-4)))
	hG = 1
	*(*uint16)(unsafe.Add(a, uint32(ct)+2)) = uint16(hG)
	c = ct
	goto a
aw:
	cs = *(*int32)(unsafe.Add(a, uint32(b-4)))
	hF = *(*int32)(unsafe.Add(a, uint32(b-8)))
	*(*uint16)(unsafe.Add(a, uint32(cs)+2)) = uint16(hF)
	c = cs
	goto a
av:
	hE = *(*int32)(unsafe.Add(a, uint32(b-4)))
	c = hE
	goto a
au:
	hB = *(*int32)(unsafe.Add(a, uint32(b-4)))
	hC = Fn9667(m, 542, 0, hB)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto b
	}
	c = hC
	goto a
at:
	aj = *(*int32)(unsafe.Add(a, _consts[29]))
	if aj == 0 {
		c = G
		goto a
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+4)))
	if hy&64 != 0 {
		goto E
	}
	hz = *(*int32)(unsafe.Add(a, uint32(aj)))
	cr = hz - 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cr
	if cr != 0 {
		goto E
	}
	Fn9438(m, aj)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto b
	}
E:
	*(*int32)(unsafe.Add(a, _consts[29])) = 0
	c = G
	goto a
as:
	hu = *(*int32)(unsafe.Add(a, uint32(b-16)))
	hv = *(*int32)(unsafe.Add(a, uint32(b-4)))
	hw = Fn9667(m, 542, hu, hv)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto b
	}
	c = hw
	goto a
ar:
	ai = *(*int32)(unsafe.Add(a, _consts[29]))
	if ai == 0 {
		c = G
		goto a
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	if hr&64 != 0 {
		goto F
	}
	hs = *(*int32)(unsafe.Add(a, uint32(ai)))
	cq = hs - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cq
	if cq != 0 {
		goto F
	}
	Fn9438(m, ai)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto b
	}
F:
	*(*int32)(unsafe.Add(a, _consts[29])) = 0
	c = G
	goto a
aq:
	hm = *(*int32)(unsafe.Add(a, uint32(b-4)))
	co = Fn9667(m, 542, hm, 0)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, _consts[29]))
	if ah == 0 {
		c = co
		goto a
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	if ho&64 != 0 {
		goto G
	}
	hp = *(*int32)(unsafe.Add(a, uint32(ah)))
	cp = hp - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cp
	if cp != 0 {
		goto G
	}
	Fn9438(m, ah)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto b
	}
G:
	*(*int32)(unsafe.Add(a, _consts[29])) = 0
	c = co
	goto a
ap:
	g5 = m.G0
	y = g5 - 16
	m.G0 = y
	g6 = *(*int32)(unsafe.Add(a, _consts[31]))
	g7 = *(*int32)(unsafe.Add(a, _consts[32]))
	ag = g6 - g7
	g8 = *(*int32)(unsafe.Add(a, _consts[33]))
	if g8 == 0 {
		goto js
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 0
	a6 = ag
jt:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	g9 = *(*int32)(unsafe.Add(a, _consts[34]))
	ha = *(*int32)(unsafe.Add(a, _consts[33]))
	hb = m.T0[ha].(func(*base.Module, int32, int32, int32, int32) int32)(m, y+8, y+12, g9, a6)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto b
	}
	if hb == -1 {
		goto ju
	}
	hd = *(*int32)(unsafe.Add(a, uint32(y)+8))
	Fn9438(m, hd)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cm = base.B2i32(uint32(a7) < uint32(ag)) - base.B2i32(uint32(ag) < uint32(a7)) + a6
	if ag != a7 {
		a6 = cm
		goto jt
	}
	a8 = cm
H:
	m.G0 = y + 16
	hf = Fn9664(m, a8)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto b
	}
	hh = Fn9666(m, 281, hf)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, _consts[35]))
	if cn != 0 {
		goto jv
	}
jw:
	hl = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[31])) = hl
	c = hh
	goto a
ao:
	g1 = *(*int32)(unsafe.Add(a, uint32(b)))
	g2 = *(*int32)(unsafe.Add(a, uint32(b-4)))
	g3 = Fn9706(m, g1, g2)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto b
	}
	c = g3
	goto a
an:
	g0 = *(*int32)(unsafe.Add(a, uint32(b)))
	c = g0
	goto a
am:
	gZ = *(*int32)(unsafe.Add(a, uint32(b-4)))
	c = gZ
	goto a
al:
	gY = *(*int32)(unsafe.Add(a, uint32(b)))
	c = gY
	goto a
ak:
	gU = *(*int32)(unsafe.Add(a, uint32(b-4)))
	gV = *(*int32)(unsafe.Add(a, uint32(b)))
	gW = Fn9678(m, gU, gV)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto b
	}
	c = gW
	goto a
aj:
	gR = *(*int32)(unsafe.Add(a, uint32(b)))
	gS = Fn9675(m, 146, gR)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto b
	}
	c = gS
	goto a
ai:
	gP = *(*int32)(unsafe.Add(a, uint32(b-8)))
	gQ = *(*int32)(unsafe.Add(a, uint32(b-12)))
	*(*int32)(unsafe.Add(a, _consts[29])) = gQ
	c = gP
	goto a
ah:
	gL = *(*int32)(unsafe.Add(a, uint32(b-8)))
	gM = *(*int32)(unsafe.Add(a, uint32(b)))
	gN = Fn9678(m, gL, gM)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto b
	}
	c = gN
	goto a
ag:
	gI = *(*int32)(unsafe.Add(a, uint32(b)))
	gJ = Fn9675(m, 147, gI)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto b
	}
	c = gJ
	goto a
af:
	gE = *(*int32)(unsafe.Add(a, uint32(b-4)))
	gF = *(*int32)(unsafe.Add(a, uint32(b)))
	gG = Fn9667(m, 546, gE, gF)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto b
	}
	c = gG
	goto a
ae:
	gB = *(*int32)(unsafe.Add(a, uint32(b)))
	gC = Fn9667(m, 546, gB, 0)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto b
	}
	c = gC
	goto a
ad:
	cl = *(*int32)(unsafe.Add(a, uint32(b)))
	gA = 2
	*(*uint16)(unsafe.Add(a, uint32(cl)+2)) = uint16(gA)
	c = cl
	goto a
ac:
	ck = *(*int32)(unsafe.Add(a, uint32(b)))
	gz = 0
	*(*uint16)(unsafe.Add(a, uint32(ck)+2)) = uint16(gz)
	c = ck
	goto a
ab:
	cj = *(*int32)(unsafe.Add(a, uint32(b)))
	gy = 1
	*(*uint16)(unsafe.Add(a, uint32(cj)+2)) = uint16(gy)
	c = cj
	goto a
aa:
	ci = *(*int32)(unsafe.Add(a, uint32(b)))
	gx = 1
	*(*uint16)(unsafe.Add(a, uint32(ci)+2)) = uint16(gx)
	c = ci
	goto a
Z:
	gw = *(*int32)(unsafe.Add(a, uint32(b)))
	c = gw
	goto a
Y:
	gu = Fn9674(m, 132)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto b
	}
	c = gu
	goto a
X:
	gq = *(*int32)(unsafe.Add(a, uint32(b-4)))
	gr = *(*int32)(unsafe.Add(a, uint32(b)))
	gs = Fn9678(m, gq, gr)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto b
	}
	c = gs
	goto a
W:
	gk = *(*int32)(unsafe.Add(a, uint32(b)))
	gl = Fn11469(m, d+56, gk)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto b
	}
	if gl != -1 {
		goto jx
	}
	k = b
	l = j
	n = f
	o = t
	p = g
	q = 1
	r = e
	goto d
V:
	gj = *(*int32)(unsafe.Add(a, uint32(b)))
	c = gj
	goto a
U:
	gi = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[37])) = gi
	c = G
	goto a
jx:
	gn = Fn9662(m, d+56)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto b
	}
	c = gn
	goto a
js:
	a8 = ag
	goto H
ju:
	a8 = -1
	goto H
jv:
	aC = 0
	hj = *(*int32)(unsafe.Add(a, _consts[38]))
	m.T0[cn].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, 2, aC, aC, aC, aC, hj)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto b
	}
	goto jw
jl:
	bi = 1
	goto D
jn:
	bf = 0
	goto C
jy:
	bf = 0
	goto C
jp:
	be = 1
	cG = cD - be
	if cG != 0 {
		bc = bc + be
		bd = bd + be
		cD = cG
		goto jo
	}
	goto jy
jq:
	cH = 0
	jD = *(*int32)(unsafe.Add(a, _consts[23]))
	jE = Fn9980(m, jD, 8716040, cH)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto b
	}
	bi = cH
	goto D
jr:
	cI = bb + 8
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+16)))
	if jH == 6 {
		goto jz
	}
	jK = Fn11646(m, cI)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto b
	}
	z = jK
I:
	jM = 1
	*(*uint8)(unsafe.Add(a, _consts[39])) = uint8(jM)
	bg = Fn11525(m, z+16)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto b
	}
	if bg == 0 {
		goto jA
	}
	jP = *(*int32)(unsafe.Add(a, _consts[40]))
	cJ = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn11470(m, bg)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto b
	}
	jR = *(*int32)(unsafe.Add(a, _consts[33]))
	if jR == cJ {
		goto jB
	}
jC:
	jS = m.G0
	A = jS - 16
	m.G0 = A
	cK = *(*int32)(unsafe.Add(a, _consts[33]))
	if cK == 0 {
		goto jD
	}
	jW = *(*int32)(unsafe.Add(a, _consts[34]))
	jX = *(*int32)(unsafe.Add(a, _consts[41]))
	jY = m.T0[cK].(func(*base.Module, int32, int32, int32, int32) int32)(m, A+8, A+12, jW, jX)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto b
	}
	if jY == -1 {
		goto jE
	}
	cM = *(*int32)(unsafe.Add(a, _consts[42]))
	if cM != 0 {
		goto jF
	}
jG:
	cN = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, _consts[42])) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, _consts[43])) = cO
	W = cN
	cP = cO
jH:
	*(*int32)(unsafe.Add(a, _consts[36])) = W + cP
	j1 = 25640700
	bh = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = W
	j2 = 25640708
	j3 = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = W + (j3 - bh)
	j4 = 25640712
	j5 = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = W + (j5 - bh)
	j6 = 25640704
	j7 = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = W + (j7 - bh)
	m.G0 = A + 16
n:
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if kc&64 != 0 {
		goto f
	}
	kd = *(*int32)(unsafe.Add(a, uint32(z)))
	cQ = kd - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = cQ
	if cQ != 0 {
		goto f
	}
	Fn9438(m, z)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto b
	}
	goto f
jz:
	ak = *(*int32)(unsafe.Add(a, uint32(cI)))
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+4)))
	if jI&64 != 0 {
		z = ak
		goto I
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = jJ + 1
	z = ak
	goto I
jA:
	*(*int32)(unsafe.Add(a, uint32(aD))) = z
	Fn11863(m, 128, 9006034, aD)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto b
	}
	goto n
jB:
	if cJ == 0 {
		goto n
	}
	if jP == bg {
		goto n
	}
	goto jC
jE:
	j8 = *(*int32)(unsafe.Add(a, _consts[40]))
	j9 = Fn11526(m, j8)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = j9
	Fn11865(m, 64, 8762352, A)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
jD:
	cL = *(*int32)(unsafe.Add(a, _consts[42]))
	if cL != 0 {
		goto jI
	}
jJ:
	*(*int32)(unsafe.Add(a, _consts[43])) = 0
	jU = *(*int32)(unsafe.Add(a, _consts[34]))
	jV = *(*int32)(unsafe.Add(a, _consts[41]))
	W = jU
	cP = jV
	goto jH
jI:
	Fn9438(m, cL)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 0
	goto jJ
jF:
	Fn9438(m, cM)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto b
	}
	goto jG
jk:
	k6 = Fn9662(m, d+56)
	a = m.M
	k7 = m.ExcPending
	if k7 != 0 {
		goto b
	}
	c = k6
	goto a
jh:
	mj = Fn9663(m, c3)
	a = m.M
	mk = m.ExcPending
	if mk != 0 {
		goto b
	}
	c4 = mj
	goto ji
jf:
	oB = Fn9663(m, da)
	a = m.M
	oC = m.ExcPending
	if oC != 0 {
		goto b
	}
	db = oB
	goto jg
jd:
	oM = Fn9663(m, dc)
	a = m.M
	oN = m.ExcPending
	if oN != 0 {
		goto b
	}
	dd = oM
	goto je
i5:
	dh = bq + 32
	*(*int32)(unsafe.Add(a, uint32(Z))) = dh
	aG = Z
	bs = bp
	aH = dh
	h = bq
	goto i8
i6:
	br = di
	goto i7
i9:
	p0 = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	if p0&65534 == 64 {
		goto jK
	}
	dm = 4
jL:
	dn = *(*int32)(unsafe.Add(a, uint32(X+dm)))
	bt = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(dn) < uint32(bt) {
		goto jM
	}
	do = bt
jN:
	bv = bt
	bw = do
	goto A
jK:
	dm = 20
	goto jL
jM:
	do = dn
	goto jN
ja:
	p1 = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if p1&65534 == 64 {
		goto jO
	}
	dp = 4
jP:
	dq = *(*int32)(unsafe.Add(a, uint32(Y+dp)))
	bu = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(dq) < uint32(bu) {
		goto jQ
	}
	dr = bu
jR:
	bv = bu
	bw = dr
	goto A
jO:
	dp = 20
	goto jP
jQ:
	dr = dq
	goto jR
i:
	if 24 <= uint32(bs-aH) {
		goto jS
	}
	dv = 40
	dw = bs - aG
	if uint32(dw) <= uint32(dv) {
		goto jT
	}
	bx = dw
jU:
	H = Fn9485(m, bx)
	a = m.M
	p6 = m.ExcPending
	if p6 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aG
	*(*int32)(unsafe.Add(a, _consts[27])) = H
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = bx + H
	*(*int32)(unsafe.Add(a, uint32(H))) = H + 40
	p7 = *(*int32)(unsafe.Add(a, _consts[26]))
	dx = p7
	I = H + 16
jV:
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = dx
	*(*int32)(unsafe.Add(a, uint32(I))) = 3
	by = I
	goto B
jb:
	p2 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	p3 = int32(*(*uint16)(unsafe.Add(a, uint32(p2))))
	if p3 == 4 {
		goto i
	}
	goto jc
jS:
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH + 24
	dx = bv
	I = aH
	goto jV
jT:
	bx = dv
	goto jU
i4:
	r7 = *(*int32)(unsafe.Add(a, uint32(b-8)))
	r8 = Fn9662(m, d+56)
	a = m.M
	r9 = m.ExcPending
	if r9 != 0 {
		goto b
	}
	sa = Fn9667(m, 544, r7, r8)
	a = m.M
	sb = m.ExcPending
	if sb != 0 {
		goto b
	}
	c = sa
	goto a
i3:
	c = bz
	goto a
i2:
	c = bA
	goto a
i0:
	sV = Fn9663(m, dI)
	a = m.M
	sW = m.ExcPending
	if sW != 0 {
		goto b
	}
	dJ = sV
	goto i1
iY:
	s1 = Fn9663(m, dK)
	a = m.M
	s2 = m.ExcPending
	if s2 != 0 {
		goto b
	}
	dL = s1
	goto iZ
iW:
	s6 = Fn9663(m, dM)
	a = m.M
	s7 = m.ExcPending
	if s7 != 0 {
		goto b
	}
	dN = s6
	goto iX
iU:
	td = Fn9663(m, dO)
	a = m.M
	te = m.ExcPending
	if te != 0 {
		goto b
	}
	dP = td
	goto iV
iS:
	tZ = Fn9663(m, dR)
	a = m.M
	t0 = m.ExcPending
	if t0 != 0 {
		goto b
	}
	dS = tZ
	goto iT
iR:
	t6 = Fn9662(m, d+56)
	a = m.M
	t7 = m.ExcPending
	if t7 != 0 {
		goto b
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(b-4)))
	dT = *(*int32)(unsafe.Add(a, uint32(b)))
	if dT != 0 {
		goto jW
	}
	dU = 0
jX:
	ub = Fn9670(m, 775, t6, t8, dU)
	a = m.M
	uc = m.ExcPending
	if uc != 0 {
		goto b
	}
	c = ub
	goto a
jW:
	t9 = Fn9663(m, dT)
	a = m.M
	ua = m.ExcPending
	if ua != 0 {
		goto b
	}
	dU = t9
	goto jX
iP:
	uf = Fn9663(m, dV)
	a = m.M
	ug = m.ExcPending
	if ug != 0 {
		goto b
	}
	dW = uf
	goto iQ
h:
	am = *(*int32)(unsafe.Add(a, _consts[27]))
	eo = *(*int32)(unsafe.Add(a, uint32(am)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(am)))
	if 16 <= uint32(eo-bH) {
		goto jY
	}
	ep = 32
	eq = eo - am
	if uint32(eq) <= uint32(ep) {
		goto jZ
	}
	bI = eq
j0:
	L = Fn9485(m, bI)
	a = m.M
	xL = m.ExcPending
	if xL != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = am
	*(*int32)(unsafe.Add(a, _consts[27])) = L
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = L + bI
	*(*int32)(unsafe.Add(a, uint32(L))) = L + 32
	N = L + 16
j1:
	*(*int32)(unsafe.Add(a, uint32(N))) = 521
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = J
	xM = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if xM&65534 == 64 {
		goto j2
	}
	er = 4
j3:
	xN = *(*int32)(unsafe.Add(a, uint32(J+er)))
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = xN
	xO = 8
	*(*uint16)(unsafe.Add(a, uint32(N)+2)) = uint16(xO)
	es = N
	goto iO
iK:
	*(*int32)(unsafe.Add(a, uint32(al))) = bF + 24
	aa = bF
	goto iN
iL:
	bG = em
	goto iM
jY:
	*(*int32)(unsafe.Add(a, uint32(am))) = bH + 16
	N = bH
	goto j1
jZ:
	bI = ep
	goto j0
j2:
	er = 20
	goto j3
iJ:
	if eK != 771 {
		c = ab
		goto a
	}
	zf = 1
	*(*uint16)(unsafe.Add(a, uint32(ab)+2)) = uint16(zf)
	c = ab
	goto a
iI:
	Bp = Fn9662(m, d+56)
	a = m.M
	Bq = m.ExcPending
	if Bq != 0 {
		goto b
	}
	Br = *(*int32)(unsafe.Add(a, uint32(b)))
	Bs = Fn9667(m, 516, Bp, Br)
	a = m.M
	Bt = m.ExcPending
	if Bt != 0 {
		goto b
	}
	c = Bs
	goto a
iE:
	*(*int32)(unsafe.Add(a, uint32(an))) = bM + 24
	P = bM
	goto iH
iF:
	bN = eZ
	goto iG
iB:
	fk = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if fk != 0 {
		*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0 - fk
		goto y
	}
	ap = Fn9459(m)
	a = m.M
	FI = m.ExcPending
	if FI != 0 {
		goto b
	}
	FJ = 0
	*(*uint8)(unsafe.Add(a, uint32(ap)+18)) = uint8(FJ)
	FK = 12333
	*(*uint16)(unsafe.Add(a, uint32(ap)+16)) = uint16(FK)
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(ap))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ap
	goto y
w:
	ad = Fn9485(m, ac&-8+24)
	a = m.M
	FQ = m.ExcPending
	if FQ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ac
	*(*int64)(unsafe.Add(a, uint32(ad))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = 0
	FR = *(*int32)(unsafe.Add(a, uint32(v)+12))
	fl = FR + 1
	if fl != 0 {
		goto j4
	}
j5:
	FS = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if FS&64 != 0 {
		ar = ad
		goto x
	}
	FT = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = FT - 1
	ar = ad
	goto x
j4:
	fm = 16
	base.MemoryCopy(m, ad+fm, v+fm, fl)
	goto j5
iC:
	base.MemoryCopy(m, ar+17, ar+16, ac)
	goto iD
p:
	Gu = int32(*(*int16)(unsafe.Add(a, uint32(fv)+uint32(_consts[46]))))
	aO = ft
	aP = Gu
	aQ = bQ
	aR = t
	aS = e
	aT = T
	goto k
in:
	Gv = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[16]))))
	fw = Gv
	goto io
im:
	if w <= 0 {
		goto j6
	}
	Fn11465(m, bT, d+1420)
	a = m.M
	GE = m.ExcPending
	if GE != 0 {
		goto b
	}
	Q = b
	R = i
	S = f
	C = -2
	D = e
	goto e
il:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = bT
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = f
	Gw = Fn11464(m, d+72, d+76, d+56)
	a = m.M
	Gx = m.ExcPending
	if Gx != 0 {
		goto b
	}
	switch Gw + 1 {
	case 0:
		goto j7
	case 1:
		goto j8
	default:
		fy = e
	}
j9:
	Fn11852(m, 8588409)
	a = m.M
	GA = m.ExcPending
	if GA != 0 {
		goto b
	}
	aU = b
	aV = f
	aW = w
	aX = g
	aY = fy
	goto g
ka:
	GB = Fn11464(m, d+72, d+76, d+56)
	a = m.M
	GC = m.ExcPending
	if GC != 0 {
		goto b
	}
	Fn11852(m, as)
	a = m.M
	GD = m.ExcPending
	if GD != 0 {
		goto b
	}
	if GB == -2 {
		aU = b
		aV = f
		aW = w
		aX = g
		aY = as
		goto g
	}
	Q = b
	R = i
	S = f
	C = w
	D = as
	goto e
j7:
	if d+80 != e {
		goto kb
	}
kc:
	Gz = *(*int32)(unsafe.Add(a, uint32(d)+72))
	as = Fn27977(m, Gz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = as
	if as != 0 {
		goto ka
	}
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 128
	fx = d + 80
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = fx
	fy = fx
	goto j9
j8:
	Fn11852(m, e)
	a = m.M
	Gy = m.ExcPending
	if Gy != 0 {
		goto b
	}
	Q = b
	R = i
	S = f
	C = w
	D = e
	goto e
kb:
	Fn27978(m, e)
	a = m.M
	goto kc
j6:
	if w != 0 {
		Q = b
		R = i
		S = f
		C = w
		D = e
		goto e
	}
	fz = 0
	fN = b
	fO = fz
	fP = f
	fQ = fz
	fR = g
	fS = 1
	fT = e
	goto s
ik:
	GN = *(*int32)(unsafe.Add(a, uint32(d)+1420))
	*(*int32)(unsafe.Add(a, uint32(at))) = GN
	aO = at
	aP = fE
	aQ = au
	aR = C
	aS = D
	aT = 3
	goto k
ib:
	bY = f1 + (0-bW)<<2
	bZ = f4
kd:
	GR = int32(*(*int16)(unsafe.Add(a, uint32(bZ))))
	GS = int32(*(*int16)(unsafe.Add(a, uint32(GR<<1)+uint32(_consts[22]))))
	Fn11465(m, GS, bY)
	a = m.M
	GT = m.ExcPending
	if GT != 0 {
		goto b
	}
	f5 = bZ - 2
	if f5 != av {
		bY = bY - 4
		bZ = f5
		goto kd
	}
	goto ic
id:
	Fn27978(m, av)
	a = m.M
	goto ie
ig:
	Fn27978(m, bX)
	a = m.M
	goto ih
}
func Fn11714(m *base.Module, l0 float64) int32 {
	var b, a, c float64
	b = float64(4.294967296e+09)
	a = base.F64_copysign(base.F64_sub(l0, base.F64_mul(base.F64_trunc(base.F64_mul(l0, float64(2.3283064365386963e-10))), b)), l0)
	if base.F64_lt(a, float64(0)) != 0 {
		c = base.F64_add(base.F64_ceil(a), b)
	} else {
		c = a
	}
	return base.I32_trunc_sat_f64_u(c)
}
func Fn21860(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var mf, x, mg, mh, c, mi, O, mj, dl, mk, dm, ml, dn, mm, do, mn int32
	var mo, dp, mp, dq, mq, mr, ms, dr, mt, ds, mu, mv, mw, dt, mx, du int32
	var my, dv, mz, dw, mA, dx, mB, dy, mC, dz, mD, dA, mE, mF, dB, mG int32
	var mH, dC, mI, dD, mJ, mK, dE, ax, mL, be, mM, dF, mN, dG, mO, mP int32
	var dH, mQ, dI, mR, dJ, ay, mS, bf, mT, dK, mU, dL, mV, mW, mX, dM int32
	var mY, dN, mZ, dO, m0, dP, m1, dQ, m2, dR, m3, dS, m4, dT, m5, dU int32
	var m6, dV, m7, m8, dW, az, m9, bg, na, dX, nb, dY, nc, nd, ne, dZ int32
	var nf, d0, ng, nh, ni, d1, d2, nj, d3, nk, d4, aA, nl, bh, nm, d5 int32
	var nn, d6, no, np, nq, nr, ns, d7, nt, d8, aB, nu, bi, nv, d9, nw int32
	var ea, nx, ny, nz, nA, nB, nC, nD, eb, nE, ec, nF, bj, nG, ed, nH int32
	var nI, nJ, nK, ee, nL, ef, nM, eg, nN, eh, nO, ei, nP, ej, nQ, ek int32
	var nR, el, nS, em, nT, en, G, aC, nU, eo, nV, nW, ep, s, bk, eq int32
	var er, es, nX, nY, et, bl, eu, ev, bm, ew, nZ, ex, ey, ez, aD, f int32
	var aE, eA, af, eB, eC, n0, n1, aF, aG, ag, eD, eE, eF, ah, p, n2 int32
	var n3, ai, aH, aI, aj, bn, n4, n5, aJ, eG, eH, eI, eJ, eK, n6, n7 int32
	var eL, n8, n9, eM, F, H, bo, oa, aK, y, bp, eN, ob, oc, od, oe int32
	var eO, of, eP, og, oh, oi, oj, eQ, ok, ak, ol, bq, eR, eS, br, aL int32
	var I, D, aM, bs, om, on, oo, op, oq, or, os, ot, ou, ov, ow, ox int32
	var eT, oy, P, oz, oA, eU, eV, oB, oC, oD, oE, oF, oG, oH, oI, eW int32
	var oJ, oK, eX, oL, eY, oM, oN, n, bt, oO, oP, eZ, oQ, e0, e1, oR int32
	var e2, oS, oT, bu, J, oU, e3, oV, bv, aN, e4, e5, oW, oX, oY, e6 int32
	var e7, e8, e9, bw, fa, bx, by, fb, al, fc, oZ, o0, o1, o2, o3, o4 int32
	var o5, fd, o6, o7, bz, b, o8, t, fe, ff, fg, fh, fi, fj, o9, pa int32
	var fk, aO, fl, fm, fn, pb, fo, fp, fq, pc, pd, bA, fr, fs, pe, bB int32
	var bC, ft, pf, fu, bD, fv, pg, bE, fw, fx, ph, fy, pi, pj, pk, pl int32
	var pm, pn, fz, fA, fB, po, pp, pq, bF, bG, pr, ps, pt, pu, fC, fD int32
	var fE, fF, fG, bH, pv, bI, pw, fH, fI, fJ, px, fK, py, fL, pz, pA int32
	var fM, pB, pC, pD, pE, pF, bJ, fN, pG, pH, pI, fO, pJ, fP, fQ, bK int32
	var pK, pL, pM, pN, fR, pO, pP, fS, pQ, pR, fT, pS, pT, fU, pU, pV int32
	var fV, pW, pX, fW, pY, pZ, fX, p0, p1, fY, p2, p3, fZ, p4, p5, f0 int32
	var p6, p7, f1, p8, p9, e, z, qa, qb, f2, f3, f4, qc, qd, f5, aP int32
	var f6, f7, f8, qe, f9, ga, gb, qf, qg, bL, gc, gd, qh, bM, bN, ge int32
	var qi, gf, bO, gg, qj, gh, qk, ql, qm, gi, gj, qn, qo, gk, aQ, gl int32
	var gm, gn, qp, gp, gq, gr, qq, qr, bP, gs, gt, qs, bQ, bR, gu, qt int32
	var gv, bS, gw, qu, gx, qv, qw, qx, gy, qy, qz, gz, qA, qB, gA, qC int32
	var qD, gB, gC, gD, qE, qF, gE, gF, gG, bT, qG, gH, qH, qI, qJ, qK int32
	var qL, gI, gJ, qM, qN, gK, qO, qP, gL, q, gM, qQ, qR, gN, qS, qT int32
	var gO, qU, qV, gP, qW, qX, gQ, qY, qZ, gR, q0, q1, gS, q2, q3, gT int32
	var q4, q5, gU, q6, q7, gV, q8, q9, gW, ra, rb, j, rc, r, gX, bU int32
	var gY, gZ, rd, g0, g1, re, rf, K, rg, rh, ri, L, aR, rj, rk, g2 int32
	var g3, g4, rl, rm, rn, ro, aS, bV, g5, g6, rp, rq, rr, rs, Q, N int32
	var R, rt, ru, rv, rw, rx, g7, g8, g9, ha, hb, hc, hd, he, ry, rz int32
	var hf, rA, rB, hg, am, hh, hi, hj, rC, hk, hl, hm, rD, rE, bW, hn int32
	var ho, rF, bX, bY, hp, rG, hq, bZ, b0, rH, rI, hr, hs, ht, hu, rJ int32
	var rK, hv, hw, hx, rL, rM, hy, aT, hz, hA, hB, rN, hC, hD, hE, rO int32
	var rP, b1, hF, hG, rQ, b2, b3, hH, rR, hI, b4, hJ, rS, hK, hL, hM int32
	var rT, rU, hN, aU, hO, hP, hQ, rV, hR, hS, hT, rW, rX, b5, hU, hV int32
	var rY, b6, b7, hW, rZ, hX, b8, hY, r0, hZ, r1, r2, r3, h0, r4, r5 int32
	var h1, r6, r7, h2, h3, r8, r9, h4, aV, h5, h6, h7, sa, h8, h9, ia int32
	var sb, sc, b9, ib, ic, sd, ca, cb, id, se, ie, cc, ig, sf, ih, sg int32
	var ii, sh, si, ij, sj, sk, ik, sl, sm, il, sn, so, im, sp, sq, in int32
	var sr, ss, io, st, su, ip, sv, sw, iq, sx, sy, ir, sz, sA, is, sB int32
	var sC, it, sD, sE, iu, sF, sG, iv, sH, sI, iw, sJ, sK, ix, sL, sM int32
	var g, sN, o, iy, aW, aX, iz, S, an, cd, iA, sO, ce, sP, iB, iC int32
	var sQ, iD, iE, cf, T, cg, ao, iF, ch, iG, iH, aY, aZ, iI, iJ, sR int32
	var sS, iK, iL, sT, iM, iN, ci, U, cj, ap, iO, ck, iP, iQ, a0, a1 int32
	var iR, iS, sU, iT, a2, iU, a3, sV, iV, sW, iW, iX, sX, sY, sZ, s0 int32
	var iY, s1, iZ, E, aq, s2, i0, cl, i1, s3, s4, i2, s5, s6, s7, s8 int32
	var cm, s9, ta, tb, tc, td, te, tf, tg, th, ti, i3, tj, i4, i5, i6 int32
	var tk, tl, i7, a4, i8, i9, ja, tm, jb, jc, jd, tn, to, cn, je, jf int32
	var tp, co, cp, jg, tq, jh, cq, ji, tr, jj, jk, ts, tt, jl, tu, tv int32
	var A, jm, jn, tw, tx, jo, a5, jp, jq, jr, ty, js, jt, ju, tz, tA int32
	var cr, jv, jw, tB, cs, ct, jx, tC, jy, cu, jz, tD, jA, jB, jC, jD int32
	var tE, tF, jE, tG, tH, B, cv, jF, cw, jG, cx, cy, jH, tI, tJ, tK int32
	var jI, jJ, jK, jL, tL, cz, tM, tN, tO, tP, jM, jN, tQ, tR, tS, tT int32
	var tU, cA, tV, jO, cB, jP, jQ, jR, cC, jS, tW, cD, tX, tY, tZ, jT int32
	var t0, t1, t2, t3, t4, jU, t5, t6, u, cE, cF, a6, cG, jV, cH, cI int32
	var jW, t7, t8, t9, jX, jY, jZ, j0, ua, cJ, ub, uc, ud, ue, uf, ug int32
	var cK, j1, cL, uh, ui, uj, uk, ar, ul, um, j2, j3, j4, un, uo, cM int32
	var a7, j5, j6, j7, up, j8, j9, ka, uq, ur, cN, kb, kc, us, cO, cP int32
	var kd, ut, ke, cQ, kf, uu, kg, kh, uv, uw, ki, ux, kj, kk, uy, uz int32
	var kl, uA, uB, uC, uD, uE, km, uF, uG, uH, uI, uJ, kn, ko, cR, kp int32
	var cS, cT, kq, uK, uL, uM, kr, ks, kt, ku, uN, cU, uO, a8, cV, kv int32
	var a9, kw, V, uP, uQ, uR, uS, uT, uU, uV, uW, uX, uY, uZ, u0, u1 int32
	var u2, u3, u4, kx, u5, cW, ky, cX, cY, kz, u6, u7, u8, kA, kB, kC int32
	var kD, u9, cZ, va, c0, kE, c1, c2, kF, vb, vc, vd, kG, kH, kI, kJ int32
	var ve, c3, vf, vg, vh, vi, kK, vj, vk, vl, vm, c4, kL, c5, c6, c7 int32
	var c8, kM, vn, vo, vp, kN, c9, da, ba, kO, db, dc, dd, vq, vr, vs int32
	var bb, kP, kQ, vt, vu, kR, vv, vw, kS, vx, kT, kU, vy, vz, kV, vA int32
	var vB, C, kW, vC, vD, kX, vE, vF, kY, vG, vH, k, W, bc, kZ, k0 int32
	var vI, vJ, k1, k2, vK, vL, vM, vN, k3, k4, k5, k6, vO, vP, vQ, vR int32
	var vS, vT, vU, vV, vW, vX, vY, vZ, v0, v1, v2, v3, k7, k8, v4, v5 int32
	var v, de, v6, v7, w, df, v8, v9, d, wa, wb, wc, k9, la, wd, lb int32
	var lc, we, ld, wf, X, wg, wh, wi, le, lf, wj, wk, wl, wm, lg, lh int32
	var wn, li, lj, wo, lk, wp, Y, wq, wr, ws, ll, lm, wt, wu, wv, ww int32
	var ln, lo, wx, lp, lq, wy, lr, wz, Z, wA, wB, wC, ls, lt, wD, wE int32
	var wF, dg, wG, wH, wI, lu, lv, wJ, lw, lx, wK, ly, wL, aa, wM, wN int32
	var lz, wO, wP, lA, lB, wQ, as, at, wR, wS, wT, wU, wV, wW, wX, lC int32
	var lD, wY, lE, lF, wZ, lG, w0, ab, w1, w2, w3, lH, lI, w4, w5, w6 int32
	var w7, lJ, lK, w8, lL, lM, w9, lN, xa, ac, xb, xc, xd, lO, lP, xe int32
	var xf, xg, dh, xh, xi, xj, lQ, lR, xk, lS, lT, xl, lU, xm, ad, xn int32
	var xo, lV, xp, xq, lW, lX, xr, au, av, xs, xt, xu, xv, xw, xx, xy int32
	var lY, lZ, xz, l3, l4, xA, l5, xB, ae, xC, xD, xE, l6, l7, xF, h int32
	var i, xG, l8, di, bd, xH, xI, xJ, xK int32
	var l9, ma, xL, mb, xM, xN, mc, aw, xO, l, xP, md, dj, xQ, xR, me int64
	var dk, xS, xT, xU, xV, xW, xX, xY, xZ, x0, x1 int64
	_ = oU
	mf = m.G0
	x = mf - 32
	m.G0 = x
	mg = Fn21332(m, x+24, l0, 11, x+20)
	a = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	if l0 == 0 {
		goto K
	}
	if mg == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = l2
	if uint32(l1) <= 9999 {
		goto bD
	}
	if uint32(l1) <= 19999 {
		goto bE
	}
	if uint32(l1) <= 29999 {
		goto bF
	}
	if uint32(l1) <= 39999 {
		goto bG
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch l1 - 40291 {
	case 0:
		goto bH
	case 1:
		goto bI
	case 2:
		goto bJ
	case 3:
		goto bK
	case 4:
		goto bL
	default:
		h = 48
	case 6:
		goto bM
	case 18:
		goto bN
	case 19:
		goto bO
	}
f:
	i = h
h:
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = i
	if i != 43 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = l1
	Fn21447(m, l0, 8464260, x)
	a = m.M
	xG = m.ExcPending
	if xG != 0 {
		goto a
	}
K:
	l8 = x + 24
	di = int32(*(*uint16)(unsafe.Add(a, uint32(l8)+4)))
	if di == 0 {
		goto F
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l8)))
	if bd == 0 {
		goto F
	}
	xH = *(*int32)(unsafe.Add(a, uint32(bd)))
	if xH != -1059136595 {
		goto F
	}
	xI = int32(*(*uint16)(unsafe.Add(a, uint32(bd)+24)))
	if uint32(xI) < uint32(di) {
		goto F
	}
	xJ = di - 1
	*(*uint16)(unsafe.Add(a, uint32(bd)+24)) = uint16(xJ)
F:
	xK = *(*int32)(unsafe.Add(a, uint32(x)+20))
	m.G0 = x + 32
	return xK
a:
	return 0
c:
	h = 0
	goto f
bD:
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	mi = m.G0
	O = mi - 16
	m.G0 = O
	switch l1 - 27 {
	case 0:
		goto bP
	default:
		s = 48
	case 14:
		goto bQ
	case 15:
		goto bR
	case 16:
		goto bS
	case 17:
		goto bT
	case 18:
		goto bU
	case 19, 27:
		goto bV
	case 20:
		goto bW
	case 21:
		goto bX
	case 23:
		goto bY
	case 26:
		goto bZ
	case 31:
		goto b0
	case 34:
		goto b1
	case 37:
		goto b2
	case 42:
		goto b3
	case 47:
		goto b4
	case 48:
		goto b5
	case 53:
		goto b6
	case 54:
		goto b7
	case 58:
		goto b8
	case 69:
		goto b9
	case 72:
		goto ca
	case 78:
		goto cb
	case 79:
		goto cc
	case 94:
		goto cd
	case 109:
		goto ce
	case 110:
		goto cf
	case 123:
		goto cg
	case 130:
		goto ch
	case 131:
		goto ci
	case 139:
		goto cj
	case 145:
		goto ck
	case 161:
		goto cl
	case 170:
		goto cm
	case 180:
		goto cn
	case 186:
		goto co
	case 191:
		goto cp
	case 199:
		goto cq
	case 205:
		goto cr
	case 207:
		goto cs
	case 210:
		goto ct
	case 217:
		goto cu
	case 218:
		goto cv
	case 221:
		goto cw
	case 222:
		goto cx
	case 238:
		goto cy
	case 247:
		goto cz
	case 248:
		goto cA
	case 251:
		goto cB
	case 258:
		goto cC
	case 279:
		goto cD
	case 280:
		goto cE
	case 281:
		goto cF
	case 295:
		goto cG
	}
n:
	m.G0 = O + 16
	if s != 48 {
		h = s
		goto f
	}
	bk = 48
	switch l1 - 3 {
	case 0:
		goto cH
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 69, 70, 71, 72, 73, 74, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 90, 91, 92, 93, 94, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 122, 123, 124, 125, 126, 127, 128, 129, 130, 131, 132, 133, 134, 135, 139, 140, 141, 142, 143, 144, 145, 146, 147, 148, 149, 150, 151:
		aD = bk
		goto L
	case 10:
		goto cI
	case 16:
		goto cJ
	case 17:
		goto cK
	case 68:
		goto cL
	case 75:
		goto cM
	case 88:
		goto w
	case 89:
		goto cN
	case 95:
		goto cO
	case 109:
		goto cP
	case 110:
		goto cQ
	case 111:
		goto cR
	case 136:
		goto cS
	case 137:
		goto cT
	case 138:
		goto cU
	case 152:
		goto cV
	case 153:
		goto cW
	default:
	}
	switch l1 - 271 {
	case 0:
		goto cX
	case 1, 2, 3, 4, 5, 6, 7, 8, 11, 12, 13, 14, 15, 16, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 44, 45, 46, 47, 48, 49, 50, 51, 52, 54:
		aD = bk
		goto L
	case 9:
		goto cY
	case 10:
		goto cZ
	case 17:
		goto c0
	case 43:
		goto c1
	case 53:
		goto c2
	case 55:
		goto c3
	default:
	}
	switch l1 - 214 {
	case 0:
		goto c4
	case 1:
		goto c5
	default:
		aD = bk
	}
L:
	f = aD
e:
	if f != 48 {
		h = f
		goto f
	}
	aE = 48
	if l1 <= 160 {
		goto c6
	}
	switch l1 - 227 {
	case 0:
		goto c7
	case 1, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		ah = aE
		goto z
	case 2:
		goto c8
	case 12:
		goto V
	default:
	}
	if l1 != 161 {
		ah = aE
		goto z
	}
	if c < 0 {
		p = 43
		goto l
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(l0)+1033))
	*(*int32)(unsafe.Add(a, uint32(l0)+1033)) = n0&-29360129 | c<<22&29360128
	p = 0
l:
	if p != 48 {
		h = p
		goto f
	}
	switch l1 - 101 {
	case 0:
		goto c9
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto W
	case 10:
		goto da
	default:
	}
	if l1 == 267 {
		goto db
	}
	if l1 != 59 {
		goto W
	}
	if 65535 < uint32(c) {
		i = 43
		goto h
	}
	n2 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+716)))
	if n2 != c {
		goto dc
	}
dd:
	*(*uint16)(unsafe.Add(a, uint32(l0)+716)) = uint16(c)
	goto c
M:
	ep = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1024)) = uint8(ep)
	s = ep
	goto n
v:
	aC = 0
	if uint32(c) <= uint32(G) {
		s = aC
		goto n
	}
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if nU&8 == 0 {
		s = aC
		goto n
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if eo != 0 {
		goto de
	}
df:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(O))) = l1
	Fn21450(m, l0, 8954401, O)
	a = m.M
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	s = aC
	goto n
d:
	G = 1
	goto v
cG:
	nT = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	if c != 0 {
		goto dg
	}
	en = 0
dh:
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = nT&-129 | en
	goto d
cB:
	nS = *(*int32)(unsafe.Add(a, uint32(l0)+1033))
	if c != 0 {
		goto di
	}
	em = 0
dj:
	*(*int32)(unsafe.Add(a, uint32(l0)+1033)) = nS&-16385 | em
	goto d
cA:
	nR = *(*int32)(unsafe.Add(a, uint32(l0)+1033))
	if c != 0 {
		goto dk
	}
	el = 0
dl:
	*(*int32)(unsafe.Add(a, uint32(l0)+1033)) = nR&-2049 | el
	goto d
cy:
	nQ = *(*int32)(unsafe.Add(a, uint32(l0)+1033))
	if c != 0 {
		goto dm
	}
	ek = 0
dn:
	*(*int32)(unsafe.Add(a, uint32(l0)+1033)) = nQ&-1025 | ek
	goto d
ct:
	nP = *(*int32)(unsafe.Add(a, uint32(l0)+1033))
	if c != 0 {
		goto do
	}
	ej = 0
dp:
	*(*int32)(unsafe.Add(a, uint32(l0)+1033)) = nP&-513 | ej
	goto d
cs:
	nO = *(*int32)(unsafe.Add(a, uint32(l0)+1033))
	if c != 0 {
		goto dq
	}
	ei = 0
dr:
	*(*int32)(unsafe.Add(a, uint32(l0)+1033)) = nO&-257 | ei
	goto d
cq:
	nN = *(*int32)(unsafe.Add(a, uint32(l0)+1033))
	if c != 0 {
		goto ds
	}
	eh = 0
dt:
	*(*int32)(unsafe.Add(a, uint32(l0)+1033)) = nN&-129 | eh
	goto d
cu:
	nM = *(*int32)(unsafe.Add(a, uint32(l0)+1033))
	if c != 0 {
		goto du
	}
	eg = 0
dv:
	*(*int32)(unsafe.Add(a, uint32(l0)+1033)) = nM&-65 | eg
	goto d
co:
	nL = *(*int32)(unsafe.Add(a, uint32(l0)+1033))
	if c != 0 {
		goto dw
	}
	ef = 0
dx:
	*(*int32)(unsafe.Add(a, uint32(l0)+1033)) = nL&-33 | ef
	goto d
cp:
	nK = *(*int32)(unsafe.Add(a, uint32(l0)+1033))
	if c != 0 {
		goto dy
	}
	ee = 0
dz:
	*(*int32)(unsafe.Add(a, uint32(l0)+1033)) = nK&-17 | ee
	goto d
cg:
	if c != 0 {
		goto dA
	}
	bj = 0
dB:
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+598)))
	ed = 239
	nH = bj | nG&ed
	*(*uint8)(unsafe.Add(a, uint32(l0)+598)) = uint8(nH)
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+694)))
	nJ = nI&ed | bj
	*(*uint8)(unsafe.Add(a, uint32(l0)+694)) = uint8(nJ)
	goto d
ce:
	nF = *(*int32)(unsafe.Add(a, uint32(l0)+1033))
	*(*int32)(unsafe.Add(a, uint32(l0)+1033)) = nF&-2 | base.B2i32(c != 0)
	goto d
cd:
	nE = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	if c != 0 {
		goto dC
	}
	ec = 0
dD:
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = nE&2147483647 | ec
	goto d
ca:
	nD = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	if c != 0 {
		goto dE
	}
	eb = 0
dF:
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = nD&-1073741825 | eb
	goto d
ck:
	nz = *(*int32)(unsafe.Add(a, _consts[47]))
	nA = *(*int32)(unsafe.Add(a, uint32(nz)+8))
	if base.B2i32(nA&2 != 0) == 0 {
		goto dG
	}
	nB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+612)))
	nC = nB&65534 | base.B2i32(c != 0)
	*(*uint16)(unsafe.Add(a, uint32(l0)+612)) = uint16(nC)
	goto d
cr:
	nq = Fn22050(m)
	a = m.M
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	if nq == 0 {
		goto dH
	}
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+598)))
	if c != 0 {
		goto dI
	}
	d7 = 0
dJ:
	nt = ns&251 | d7
	*(*uint8)(unsafe.Add(a, uint32(l0)+598)) = uint8(nt)
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d8 != 0 {
		goto dK
	}
dL:
	goto d
b7:
	d2 = 2
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+598)))
	if c != 0 {
		goto dM
	}
	d3 = 0
dN:
	nk = nj&253 | d3
	*(*uint8)(unsafe.Add(a, uint32(l0)+598)) = uint8(nk)
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d4 != 0 {
		goto dO
	}
dP:
	G = d2
	goto v
cF:
	ng = Fn22050(m)
	a = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	if ng == 0 {
		goto dQ
	}
	ni = *(*int32)(unsafe.Add(a, uint32(l0)+1033))
	if c != 0 {
		goto dR
	}
	d1 = 0
dS:
	*(*int32)(unsafe.Add(a, uint32(l0)+1033)) = ni&-262145 | d1
	G = 2
	goto v
cE:
	nf = *(*int32)(unsafe.Add(a, uint32(l0)+1033))
	if c != 0 {
		goto dT
	}
	d0 = 0
dU:
	*(*int32)(unsafe.Add(a, uint32(l0)+1033)) = nf&-131073 | d0
	G = 2
	goto v
cD:
	ne = *(*int32)(unsafe.Add(a, uint32(l0)+1033))
	if c != 0 {
		goto dV
	}
	dZ = 0
dW:
	*(*int32)(unsafe.Add(a, uint32(l0)+1033)) = ne&-65537 | dZ
	goto d
b2:
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+598)))
	m8 = m7&254 | base.B2i32(c != 0)
	*(*uint8)(unsafe.Add(a, uint32(l0)+598)) = uint8(m8)
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dW != 0 {
		goto dX
	}
dY:
	goto d
bZ:
	m6 = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	if c != 0 {
		goto dZ
	}
	dV = 0
d0:
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = m6&-1025 | dV
	goto d
bP:
	m5 = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	if c != 0 {
		goto d1
	}
	dU = 0
d2:
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = m5&-65 | dU
	goto d
cm:
	m4 = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	if c != 0 {
		goto d3
	}
	dT = 0
d4:
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = m4&-262145 | dT
	goto d
cf:
	m3 = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	if c != 0 {
		goto d5
	}
	dS = 0
d6:
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = m3&-131073 | dS
	goto d
cl:
	m2 = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	if c != 0 {
		goto d7
	}
	dR = 0
d8:
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = m2&-65537 | dR
	goto d
b8:
	m1 = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	if c != 0 {
		goto d9
	}
	dQ = 0
ea:
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = m1&-16385 | dQ
	goto d
cc:
	m0 = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	if c != 0 {
		goto eb
	}
	dP = 0
ec:
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = m0&-32769 | dP
	goto d
bY:
	mZ = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	if c != 0 {
		goto ed
	}
	dO = 0
ee:
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = mZ&-2049 | dO
	goto d
bX:
	mY = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	if c != 0 {
		goto ef
	}
	dN = 0
eg:
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = mY&-4097 | dN
	goto d
cj:
	mX = *(*int32)(unsafe.Add(a, uint32(l0)+1033))
	if c != 0 {
		goto eh
	}
	dM = 0
ei:
	*(*int32)(unsafe.Add(a, uint32(l0)+1033)) = mX&-9 | dM
	goto d
cx:
	dH = 2
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+694)))
	if c != 0 {
		goto ej
	}
	dI = 0
ek:
	mR = mQ&253 | dI
	*(*uint8)(unsafe.Add(a, uint32(l0)+694)) = uint8(mR)
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dJ != 0 {
		goto el
	}
em:
	G = dH
	goto v
cw:
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+694)))
	mK = mJ&254 | base.B2i32(c != 0)
	*(*uint8)(unsafe.Add(a, uint32(l0)+694)) = uint8(mK)
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dE != 0 {
		goto en
	}
eo:
	G = 1
	goto v
cz:
	mI = *(*int32)(unsafe.Add(a, uint32(l0)+1033))
	if c != 0 {
		goto ep
	}
	dD = 0
eq:
	*(*int32)(unsafe.Add(a, uint32(l0)+1033)) = mI&-4097 | dD
	goto d
b1:
	mH = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	if c != 0 {
		goto er
	}
	dC = 0
es:
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = mH&-513 | dC
	goto d
bW:
	if c == 0 {
		goto M
	}
	dB = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1024)) = uint8(dB)
	mG = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = mG & -67108865
	G = dB
	goto v
b6:
	if c == 0 {
		goto et
	}
	mE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1024)) = uint8(mE)
	mF = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = mF & -67108865
	goto d
ci:
	mD = *(*int32)(unsafe.Add(a, uint32(l0)+1033))
	if c != 0 {
		goto eu
	}
	dA = 4
ev:
	*(*int32)(unsafe.Add(a, uint32(l0)+1033)) = mD&-5 | dA
	goto d
ch:
	mC = *(*int32)(unsafe.Add(a, uint32(l0)+1033))
	if c != 0 {
		goto ew
	}
	dz = 2
ex:
	*(*int32)(unsafe.Add(a, uint32(l0)+1033)) = mC&-3 | dz
	goto d
cb:
	mB = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	if c != 0 {
		goto ey
	}
	dy = 0
ez:
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = mB&-4194305 | dy
	goto d
cn:
	mA = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	if c != 0 {
		goto eA
	}
	dx = 0
eB:
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = mA&-2097153 | dx
	goto d
b0:
	mz = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	if c != 0 {
		goto eC
	}
	dw = 0
eD:
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = mz&-33554433 | dw
	goto d
b9:
	my = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	if c != 0 {
		goto eE
	}
	dv = 0
eF:
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = my&-33 | dv
	goto d
cC:
	mx = *(*int32)(unsafe.Add(a, uint32(l0)+1033))
	if c != 0 {
		goto eG
	}
	du = 0
eH:
	*(*int32)(unsafe.Add(a, uint32(l0)+1033)) = mx&-524289 | du
	goto d
b3:
	mw = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	if c != 0 {
		goto eI
	}
	dt = 0
eJ:
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = mw&-257 | dt
	goto d
bV:
	if c == 0 {
		goto M
	}
	mu = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+1024)) = uint8(mu)
	mv = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = mv & -67108865
	goto d
cv:
	mt = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	if c != 0 {
		goto eK
	}
	ds = 0
eL:
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = mt&-1048577 | ds
	goto d
bU:
	ms = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	if c != 0 {
		goto eM
	}
	dr = 0
eN:
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = ms&-524289 | dr
	goto d
bT:
	dp = 0
	mp = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	if c != 0 {
		goto eO
	}
	dq = dp
eP:
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = mp&-67108865 | dq
	if c != 0 {
		goto eQ
	}
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1024)))
	if mr != 5 {
		s = dp
		goto n
	}
	goto M
bS:
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	mo = mn&254 | base.B2i32(c != 0)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(mo)
	goto d
bR:
	mm = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	if c != 0 {
		goto eR
	}
	do = 0
eS:
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = mm&-8388609 | do
	goto d
bQ:
	ml = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	if c != 0 {
		goto eT
	}
	dn = 0
eU:
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = ml&-134217729 | dn
	goto d
b4:
	mk = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	if c != 0 {
		goto eV
	}
	dm = 0
eW:
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = mk&-536870913 | dm
	goto d
b5:
	mj = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	if c != 0 {
		goto eX
	}
	dl = 0
eY:
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = mj&-268435457 | dl
	goto d
eX:
	dl = 268435456
	goto eY
eV:
	dm = 536870912
	goto eW
eT:
	dn = 134217728
	goto eU
eR:
	do = 8388608
	goto eS
eO:
	dq = 67108864
	goto eP
eQ:
	mq = 5
	*(*uint8)(unsafe.Add(a, uint32(l0)+1024)) = uint8(mq)
	goto d
eM:
	dr = 524288
	goto eN
eK:
	ds = 1048576
	goto eL
eI:
	dt = 256
	goto eJ
eG:
	du = 524288
	goto eH
eE:
	dv = 32
	goto eF
eC:
	dw = 33554432
	goto eD
eA:
	dx = 2097152
	goto eB
ey:
	dy = 4194304
	goto ez
ew:
	dz = 0
	goto ex
eu:
	dA = 0
	goto ev
et:
	s = 0
	goto n
er:
	dC = 512
	goto es
ep:
	dD = 4096
	goto eq
en:
	ax = dE + 430
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	be = l0 + 694
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	dF = mL&-3 | mM&2
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(dF)
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	dG = dF&-2 | mN&1
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(dG)
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	mP = dG&251 | mO&4
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(mP)
	goto eo
ej:
	dI = dH
	goto ek
el:
	ay = dJ + 430
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	bf = l0 + 694
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	dK = mS&-3 | mT&2
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(dK)
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	dL = dK&-2 | mU&1
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(dL)
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	mW = dL&251 | mV&4
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(mW)
	goto em
eh:
	dM = 8
	goto ei
ef:
	dN = 4096
	goto eg
ed:
	dO = 2048
	goto ee
eb:
	dP = 32768
	goto ec
d9:
	dQ = 16384
	goto ea
d7:
	dR = 65536
	goto d8
d5:
	dS = 131072
	goto d6
d3:
	dT = 262144
	goto d4
d1:
	dU = 64
	goto d2
dZ:
	dV = 1024
	goto d0
dX:
	az = dW + 350
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	bg = l0 + 598
	na = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	dX = m9&-3 | na&2
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(dX)
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	dY = dX&-2 | nb&1
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(dY)
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	nd = dY&251 | nc&4
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(nd)
	goto dY
dV:
	dZ = 65536
	goto dW
dT:
	d0 = 131072
	goto dU
dQ:
	s = 4
	goto n
dR:
	d1 = 262144
	goto dS
dM:
	d3 = d2
	goto dN
dO:
	aA = d4 + 350
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	bh = l0 + 598
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	d5 = nl&-3 | nm&2
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(d5)
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	d6 = d5&-2 | nn&1
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(d6)
	no = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	np = d6&251 | no&4
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(np)
	goto dP
dH:
	s = 4
	goto n
dI:
	d7 = 4
	goto dJ
dK:
	aB = d8 + 350
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	bi = l0 + 598
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	d9 = nu&-3 | nv&2
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(d9)
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	ea = d9&-2 | nw&1
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(ea)
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	ny = ea&251 | nx&4
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(ny)
	goto dL
dG:
	s = 4
	goto n
dE:
	eb = 1073741824
	goto dF
dC:
	ec = -2147483648
	goto dD
dA:
	bj = 16
	goto dB
dy:
	ee = 16
	goto dz
dw:
	ef = 32
	goto dx
du:
	eg = 64
	goto dv
ds:
	eh = 128
	goto dt
dq:
	ei = 256
	goto dr
do:
	ej = 512
	goto dp
dm:
	ek = 1024
	goto dn
dk:
	el = 2048
	goto dl
di:
	em = 16384
	goto dj
dg:
	en = 128
	goto dh
de:
	nV = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	if nV <= 0 {
		s = aC
		goto n
	}
	goto df
w:
	aD = 0
	goto L
eZ:
	*(*int64)(unsafe.Add(a, uint32(l0)+728)) = -1
	goto w
c1:
	if c < 0 {
		f = 43
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+440)) = base.I64_extend_i32_u(c) * 1000
	f = 0
	goto e
c0:
	if c < 0 {
		f = 43
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+432)) = base.I64_extend_i32_u(c) * 1000
	f = 0
	goto e
cZ:
	if c < 0 {
		f = 43
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+968)) = base.I64_extend_i32_u(c)
	f = 0
	goto e
cX:
	if c < 0 {
		f = 43
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+936)) = base.I64_extend_i32_u(c)
	f = 0
	goto e
c3:
	if c < 0 {
		f = 43
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+996)) = c
	f = 0
	goto e
c5:
	if c < 0 {
		f = 43
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+992)) = c
	f = 0
	goto e
c4:
	if c < 0 {
		f = 43
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+988)) = c
	f = 0
	goto e
cU:
	if 2 < uint32(c) {
		f = 43
		goto e
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	ex = 0
	ey = 2
	if c == ey {
		goto e0
	}
	ez = ex
e1:
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = nZ&-4 | (base.B2i32(c != ex) | ez)
	f = 0
	goto e
cQ:
	if 2 < uint32(c) {
		f = 43
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+1026)) = uint8(c)
	goto w
cR:
	if c < 0 {
		f = 43
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+752)) = base.I64_extend_i32_u(c)
	f = 0
	goto e
cY:
	if c < 0 {
		f = 43
		goto e
	}
	ev = 16384
	if uint32(c) <= uint32(ev) {
		goto e2
	}
	bm = c
e3:
	if 2097152 <= uint32(bm) {
		goto e4
	}
	ew = bm
e5:
	*(*int32)(unsafe.Add(a, uint32(l0)+740)) = ew
	f = 0
	goto e
cO:
	if c < 0 {
		f = 43
		goto e
	}
	et = 1024
	if uint32(c) <= uint32(et) {
		goto e6
	}
	bl = c
e7:
	if 10485760 <= uint32(bl) {
		goto e8
	}
	eu = bl
e9:
	*(*int32)(unsafe.Add(a, uint32(l0)+736)) = eu
	f = 0
	goto e
cT:
	if 65535 < uint32(c) {
		f = 43
		goto e
	}
	nY = c & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+1014)) = uint16(nY)
	goto w
cS:
	if 65535 < uint32(c) {
		f = 43
		goto e
	}
	nX = c & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+1012)) = uint16(nX)
	goto w
cW:
	if c < 0 {
		f = 43
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+928)) = base.I64_extend_i32_u(c)
	f = 0
	goto e
cM:
	if c < 0 {
		f = 43
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+928)) = base.I64_extend_i32_u(c) * 1000
	f = 0
	goto e
cV:
	if c < 0 {
		f = 43
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+920)) = base.I64_extend_i32_u(c)
	f = 0
	goto e
cI:
	if c < 0 {
		f = 43
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+920)) = base.I64_extend_i32_u(c) * 1000
	f = 0
	goto e
cH:
	if 65535 < uint32(c) {
		f = 43
		goto e
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+1008)) = uint16(c)
	goto w
cK:
	if c < 0 {
		f = 43
		goto e
	}
	er = 65535
	if uint32(er) <= uint32(c) {
		goto fa
	}
	es = c
fb:
	*(*uint16)(unsafe.Add(a, uint32(l0)+1010)) = uint16(es)
	f = 0
	goto e
cJ:
	if c < 0 {
		f = 43
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+456)) = base.I64_extend_i32_u(c)
	f = 0
	goto e
c2:
	if c < 0 {
		f = 43
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+944)) = base.I64_extend_i32_u(c)
	f = 0
	goto e
cP:
	if c < 0 {
		f = 43
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+944)) = base.I64_extend_i32_u(c) * 1000
	f = 0
	goto e
cL:
	if c < 0 {
		f = 43
		goto e
	}
	if c != 0 {
		goto fc
	}
	eq = 5
fd:
	*(*int32)(unsafe.Add(a, uint32(l0)+1000)) = eq
	f = 0
	goto e
cN:
	if c == -1 {
		goto eZ
	}
	if c < 0 {
		f = 43
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+728)) = base.I64_extend_i32_u(c) * 1000
	f = 0
	goto e
fc:
	eq = c
	goto fd
fa:
	es = er
	goto fb
e6:
	bl = et
	goto e7
e8:
	eu = 10485760
	goto e9
e2:
	bm = ev
	goto e3
e4:
	ew = 2097152
	goto e5
e0:
	ez = ey
	goto e1
z:
	p = ah
	goto l
V:
	ah = 4
	goto z
c7:
	if c < 0 {
		p = 43
		goto l
	}
	eE = 65535
	if uint32(eE) <= uint32(c) {
		goto fe
	}
	eF = c
ff:
	*(*uint16)(unsafe.Add(a, uint32(l0)+1006)) = uint16(eF)
	p = 0
	goto l
fg:
	if c < 0 {
		goto fh
	}
	eD = 1
fi:
	if 3 <= uint32(c) {
		p = eD
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+1025)) = uint8(c)
	p = 0
	goto l
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = ag
	p = 0
	goto l
fj:
	aF = 0
fk:
	aG = int32(uint32(af) >> (uint(aF) % 32))
	if aG&1 != 0 {
		ag = af
		goto A
	}
	if aG&2 != 0 {
		ag = af
		goto A
	}
	if aG&4 != 0 {
		ag = af
		goto A
	}
	if aF == 28 {
		goto V
	}
	if aG&8 != 0 {
		ag = af
		goto A
	}
	aF = aF + 4
	goto fk
c8:
	n1 = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = n1&-17 | c<<4&16
	p = 0
	goto l
fl:
	if c < -1 {
		p = 43
		goto l
	}
	eB = 32767
	if eB <= c {
		goto fm
	}
	eC = c
fn:
	*(*uint16)(unsafe.Add(a, uint32(l0)+1004)) = uint16(eC)
	p = 0
	goto l
fo:
	if 3 < uint32(c) {
		p = 43
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+1028)) = uint8(c)
	p = 0
	goto l
c6:
	switch l1 - 68 {
	case 0:
		goto fl
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		ah = aE
		goto z
	case 16:
		goto fg
	default:
	}
	if l1 == 52 {
		goto fo
	}
	if l1 != 107 {
		ah = aE
		goto z
	}
	eA = 0
	if c == eA {
		ag = eA
		goto A
	}
	af = int32(uint32(c)>>3)&2 | c&-29
	goto fj
fm:
	eC = eB
	goto fn
fh:
	eD = 43
	goto fi
fe:
	eF = eE
	goto ff
W:
	bn = 48
	if l1 <= 215 {
		goto fp
	}
	switch l1 - 216 {
	case 0:
		goto fq
	case 1, 2, 3, 4, 5, 6, 7, 8, 10, 11, 12, 13, 14, 15, 16, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44:
		F = bn
		goto p
	case 9:
		goto x
	case 17:
		goto fr
	case 34:
		goto X
	case 45:
		goto fs
	default:
	}
	if l1 != 321 {
		F = bn
		goto p
	}
	n4 = *(*int32)(unsafe.Add(a, _consts[47]))
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+8))
	if base.B2i32(n5&256 != 0) == 0 {
		H = 4
		goto B
	}
	if -1 <= c {
		goto ft
	}
	H = 43
B:
	if H != 48 {
		h = H
		goto f
	}
	bo = 48
	if l1 <= 128 {
		goto fu
	}
	switch l1 - 129 {
	case 0:
		goto fv
	case 1, 2, 3, 4, 5, 6, 7, 8, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 27, 28, 29, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51:
		aK = bo
		goto N
	case 9:
		goto fw
	case 25:
		goto fx
	case 30:
		goto fy
	case 52:
		goto fz
	case 53:
		goto fA
	default:
	}
	if l1 == 212 {
		goto fB
	}
	if l1 != 320 {
		aK = bo
		goto N
	}
	oa = *(*int32)(unsafe.Add(a, uint32(l0)+1033))
	*(*int32)(unsafe.Add(a, uint32(l0)+1033)) = oa&-3145729 | c<<20&3145728
q:
	aK = 0
N:
	y = aK
r:
	if y != 48 {
		h = y
		goto f
	}
	bp = 48
	switch l1 - 14 {
	case 0:
		goto fC
	case 1, 2, 3, 4, 5, 6, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45:
		aL = bp
		goto G
	case 7:
		goto fD
	case 19:
		goto fE
	case 20:
		goto fF
	case 46:
		goto fG
	default:
	}
	switch l1 - 299 {
	case 0:
		goto fH
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27:
		aL = bp
		goto G
	case 16:
		goto fI
	case 28:
		goto fJ
	default:
	}
	if l1 != 286 {
		aL = bp
		goto G
	}
	if c == 0 {
		br = 43
		goto Y
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+1048))
	if eQ == 0 {
		goto fK
	}
	eS = eQ
fL:
	*(*int32)(unsafe.Add(a, uint32(eS)+20)) = c
	br = 0
Y:
	I = br
y:
	i = I
	goto h
db:
	if c&-6 != 0 {
		i = 4
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+719)) = uint8(c)
	goto c
c9:
	if 8 < uint32(c) {
		i = 43
		goto h
	}
	if c == 8 {
		i = 4
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+718)) = uint8(c)
	goto c
da:
	if c == 0 {
		aj = 0
		goto C
	}
	ai = int32(uint32(c)>>3)&2 | c&-29
	aH = 0
fM:
	aI = int32(uint32(ai) >> (uint(aH) % 32))
	if aI&1 != 0 {
		aj = ai
		goto C
	}
	if aI&2 != 0 {
		aj = ai
		goto C
	}
	if aI&4 != 0 {
		aj = ai
		goto C
	}
	if aH == 28 {
		i = 4
		goto h
	}
	if aI&8 != 0 {
		aj = ai
		goto C
	}
	aH = aH + 4
	goto fM
dc:
	Fn21971(m, l0+1632)
	a = m.M
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
	l9 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+1696)) = l9
	*(*int64)(unsafe.Add(a, uint32(l0)+1688)) = l9
	goto dd
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = aj
	i = 0
	goto h
p:
	H = F
	goto B
x:
	F = 0
	goto p
ft:
	*(*int32)(unsafe.Add(a, uint32(l0)+720)) = c
	goto x
fN:
	Fn21917(m, l0+780, 44)
	a = m.M
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	n7 = *(*int32)(unsafe.Add(a, _consts[47]))
	eL = *(*int32)(unsafe.Add(a, uint32(n7)+68))
	if eL != 0 {
		goto fO
	}
	eM = 4
fP:
	H = eM
	goto B
fs:
	*(*uint8)(unsafe.Add(a, uint32(l0)+692)) = uint8(c)
	goto x
fq:
	*(*uint8)(unsafe.Add(a, uint32(l0)+596)) = uint8(c)
	goto x
fQ:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1022)) = uint8(c)
	goto x
fr:
	H = 4
	goto B
X:
	aJ = 43
	eG = c & -65536
	if 524287 < eG {
		F = aJ
		goto p
	}
	if c < 0 {
		F = aJ
		goto p
	}
	if c&65534 == 2 {
		F = aJ
		goto p
	}
	eH = c & 65535
	if 7 < uint32(eH) {
		F = aJ
		goto p
	}
	if l1 == 32 {
		goto fR
	}
	eI = 616
fS:
	eJ = l0 + eI
	*(*int32)(unsafe.Add(a, uint32(eJ)+72)) = eG
	if eH != 0 {
		goto fT
	}
	eK = 6
fU:
	*(*uint8)(unsafe.Add(a, uint32(eJ)+77)) = uint8(eK)
	goto x
fp:
	if l1 == 32 {
		goto X
	}
	if l1 == 90 {
		goto fN
	}
	if l1 != 119 {
		F = bn
		goto p
	}
	if uint32(c) <= 3 {
		goto fQ
	}
	H = 43
	goto B
fR:
	eI = 520
	goto fS
fT:
	eK = c
	goto fU
fO:
	n8 = m.T0[eL].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	eM = n8
	goto fP
fA:
	*(*int64)(unsafe.Add(a, uint32(l0)+888)) = base.I64_extend_i32_s(c)
	goto q
fz:
	*(*int64)(unsafe.Add(a, uint32(l0)+880)) = base.I64_extend_i32_s(c)
	goto q
fy:
	if 511 < uint32(c) {
		y = 43
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+876)) = c
	goto q
fV:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1017)) = uint8(c)
	goto q
fB:
	if c < 0 {
		y = 43
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+760)) = base.I64_extend_i32_u(c)
	y = 0
	goto r
fv:
	if 2 < uint32(c) {
		y = 43
		goto r
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+1019)) = uint8(c)
	goto q
fx:
	if 2 < uint32(c) {
		y = 43
		goto r
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+1020)) = uint8(c)
	goto q
fw:
	if 3 < uint32(c) {
		y = 43
		goto r
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+1018)) = uint8(c)
	goto q
fW:
	if 2 < uint32(c) {
		y = 43
		goto r
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+1016)) = uint8(c)
	goto q
fu:
	if l1 == 51 {
		goto fW
	}
	if l1 != 110 {
		aK = bo
		goto N
	}
	if uint32(c) <= 2 {
		goto fV
	}
	y = 43
	goto r
G:
	I = aL
	goto y
m:
	aL = 0
	goto G
fX:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1023)) = uint8(c)
	goto m
fH:
	if c&1 != 0 {
		goto fY
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if eP != 0 {
		goto fZ
	}
f0:
	Fn21492(m, l0+1044)
	a = m.M
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	oi = *(*int32)(unsafe.Add(a, uint32(l0)+1576))
	Fn21869(m, oi)
	a = m.M
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1576)) = 0
	goto m
fI:
	od = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = od&-5 | c<<2&4
	goto m
fJ:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1027)) = uint8(c)
	goto m
fD:
	if c < -1 {
		I = 43
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+480)) = base.I64_extend_i32_s(c)
	goto m
fC:
	if c < -1 {
		I = 43
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+448)) = base.I64_extend_i32_s(c)
	goto m
fG:
	if c < -1 {
		I = 43
		goto y
	}
	ma = base.I64_extend_i32_s(c)
	xL = *(*int64)(unsafe.Add(a, uint32(l0)+328))
	if ma <= xL {
		goto Z
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	if eN == 0 {
		goto Z
	}
	ob = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[ob].(func(*base.Module, int32))(m, eN)
	a = m.M
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+312)) = 0
Z:
	*(*int64)(unsafe.Add(a, uint32(l0)+328)) = ma
	goto m
fF:
	*(*int64)(unsafe.Add(a, uint32(l0)+512)) = base.I64_extend_i32_s(c)
	goto m
fE:
	if uint32(c) <= 3 {
		goto fX
	}
	I = 43
	goto y
fY:
	oe = *(*int32)(unsafe.Add(a, uint32(l0)+1044))
	if oe != 0 {
		goto m
	}
	eO = Fn21491(m)
	a = m.M
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1044)) = eO
	if eO != 0 {
		goto m
	}
	I = 27
	goto y
f1:
	*(*int32)(unsafe.Add(a, uint32(l0)+1044)) = 0
	goto m
fZ:
	og = *(*int32)(unsafe.Add(a, uint32(eP)+156))
	if og != 0 {
		goto f1
	}
	goto f0
fK:
	ok = *(*int32)(unsafe.Add(a, _consts[49]))
	ak = m.T0[ok].(func(*base.Module, int32, int32) int32)(m, 1, 24)
	a = m.M
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	if ak != 0 {
		bq = ak + 4
		eR = 0
		*(*int32)(unsafe.Add(a, uint32(bq)+8)) = eR
		*(*int32)(unsafe.Add(a, uint32(bq)+12)) = eR
		*(*int64)(unsafe.Add(a, uint32(bq))) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+1048)) = ak
		*(*int32)(unsafe.Add(a, uint32(ak)+20)) = 8
		eS = ak
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1048)) = 0
	br = 27
	goto Y
bE:
	switch l1 - 10023 {
	case 0, 5, 16, 47, 70, 81:
		goto aa
	case 1, 14, 77:
		goto ab
	case 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 71, 72, 73, 74, 75, 76, 78, 79, 80:
		goto ac
	default:
	}
	switch l1 - 10187 {
	case 0, 16, 41, 56:
		goto aa
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 55:
		goto ac
	case 53, 54:
		h = 0
		goto f
	default:
	}
	switch l1 - 10269 {
	case 0, 13:
		goto ab
	default:
	}
ac:
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	o8 = m.G0
	t = o8 - 16
	m.G0 = t
	switch l1 - 10001 {
	case 0:
		goto f2
	case 1:
		goto f3
	default:
	case 4:
		goto f4
	case 6:
		goto f5
	case 8:
		goto f6
	case 9:
		goto f7
	case 28:
		goto f8
	case 35:
		goto f9
	case 56:
		goto ga
	case 94:
		goto gb
	case 102:
		goto gc
	case 117:
		goto gd
	case 130:
		goto ge
	case 148:
		goto gf
	case 163:
		goto gg
	case 167:
		goto gh
	case 172:
		goto gi
	case 173:
		goto gj
	case 203, 204, 205, 250, 251, 252, 324:
		e = 4
		goto b
	case 208:
		goto gk
	case 219:
		goto gl
	case 223:
		goto gm
	case 235:
		goto gn
	case 237:
		goto gp
	case 265:
		goto gq
	case 272:
		goto gr
	case 286:
		goto gs
	case 288:
		goto gt
	case 299:
		goto gu
	case 301:
		goto gv
	case 303:
		goto gw
	case 312:
		goto gx
	case 317:
		goto gy
	case 318:
		goto gz
	}
	e = 48
b:
	m.G0 = t + 16
	if e != 48 {
		W = e
		goto D
	}
	z = 4
	if l1 <= 10168 {
		goto gA
	}
	if l1 <= 10275 {
		goto gB
	}
	switch l1 - 10325 {
	case 0:
		q = z
		goto k
	case 1, 2:
		goto H
	case 3:
		goto gC
	default:
	}
	if l1 == 10276 {
		goto gD
	}
	if l1 != 10298 {
		goto H
	}
	qa = *(*int32)(unsafe.Add(a, _consts[47]))
	qb = *(*int32)(unsafe.Add(a, uint32(qa)+8))
	if base.B2i32(qb&4096 != 0) == 0 {
		q = z
		goto k
	}
	if b != 0 {
		goto gE
	}
	gW = 0
gF:
	ra = Fn21918(m, l0+780, 58, b, gW)
	a = m.M
	rb = m.ExcPending
	if rb != 0 {
		goto a
	}
	j = ra
i:
	if j != 48 {
		W = j
		goto D
	}
	rc = m.G0
	r = rc - 16
	m.G0 = r
	gX = 48
	switch l1 - 10175 {
	case 0:
		goto gG
	case 1:
		goto gH
	case 2:
		goto gI
	case 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 73, 74, 75, 76, 77, 78, 86, 89, 90, 91, 92, 93, 94, 95, 96, 97, 98, 99, 100, 101, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 122, 123, 124, 125, 126, 127, 128, 129, 130, 131, 132, 133, 134, 135, 136, 137, 138, 139, 140, 141, 142, 143, 144, 145, 146, 147:
		g = gX
		goto g
	case 4, 60:
		goto gJ
	case 71:
		goto gK
	case 72:
		goto gL
	case 79:
		goto gM
	case 80:
		goto gN
	case 81:
		goto gO
	case 82:
		goto gP
	case 83:
		goto gQ
	case 84:
		goto gR
	case 85:
		goto gS
	case 87:
		goto gT
	case 88:
		goto gU
	case 102:
		goto gV
	case 121:
		goto gW
	case 148:
		goto gX
	default:
	}
	switch l1 - 10004 {
	case 0:
		goto gY
	default:
		g = gX
	case 2:
		goto gZ
	}
g:
	m.G0 = r + 16
	if g != 48 {
		W = g
		goto D
	}
	sN = m.G0
	o = sN - 16
	m.G0 = o
	iy = 48
	switch l1 - 10264 {
	case 0:
		goto g0
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		A = iy
		goto s
	case 15:
		goto g1
	default:
	}
	if l1 != 10231 {
		goto g2
	}
	ti = *(*int32)(unsafe.Add(a, uint32(l0)+1033))
	*(*int32)(unsafe.Add(a, uint32(l0)+1033)) = ti & -8193
	if b == 0 {
		goto g3
	}
	i3 = Fn27955(m, b)
	a = m.M
	if uint32(i3) <= 8000000 {
		jl = i3
		goto ad
	}
	A = 43
s:
	m.G0 = o + 16
	if A != 48 {
		W = A
		goto D
	}
	if l1 <= 10200 {
		goto g4
	}
	switch l1 - 10201 {
	case 0:
		goto g5
	case 1:
		goto g6
	default:
	}
ae:
	B = 48
t:
	if B != 48 {
		W = B
		goto D
	}
	cv = 48
	if l1 <= 10081 {
		goto g7
	}
	if l1 <= 10164 {
		goto g8
	}
	if l1 == 10305 {
		goto g9
	}
	if l1 == 10284 {
		goto ha
	}
	if l1 != 10165 {
		C = cv
		goto o
	}
	jM = 43
	aw = *(*int64)(unsafe.Add(a, uint32(l0)+328))
	if aw < -1 {
		C = jM
		goto o
	}
	if aw != -1 {
		goto hb
	}
	jN = 0
hc:
	if jN == 0 {
		goto hd
	}
	jO = 27
	cB = -1
	if 0 <= aw {
		goto he
	}
	jR = 0
hf:
	cC = jR
hg:
	if cC == -1 {
		C = jO
		goto o
	}
	jS = Fn22113(m, b, cC)
	a = m.M
	tW = m.ExcPending
	if tW != 0 {
		goto a
	}
	if jS == 0 {
		C = jO
		goto o
	}
	cD = jS
hh:
	tX = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	tY = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[tY].(func(*base.Module, int32))(m, tX)
	a = m.M
	tZ = m.ExcPending
	if tZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+316)) = cD
	jT = cD
hi:
	t0 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1024)) = uint8(t0)
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = jT
	k = 0
j:
	W = k
D:
	i = W
	goto h
ab:
	bs = 48
	switch l1 - 10024 {
	case 0:
		goto hj
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		h = bs
		goto f
	case 13:
		goto hk
	default:
	}
	switch l1 - 10269 {
	case 0:
		goto hl
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		h = bs
		goto f
	case 13:
		goto hm
	default:
	}
	if l1 != 10100 {
		h = bs
		goto f
	}
	oK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if oK != 0 {
		goto hn
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	bt = Fn21434(m, l0)
	a = m.M
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	if n == 0 {
		h = bt
		goto f
	}
	if bt != 0 {
		h = bt
		goto f
	}
	oP = *(*int32)(unsafe.Add(a, uint32(n)))
	if oP != 2115074590 {
		h = 0
		goto f
	}
	eZ = 0
	oQ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if oQ != 0 {
		bz = 2
		goto af
	}
	e0 = 0
	if n == e0 {
		bz = e0
		goto af
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if e1 == 0 {
		bu = eZ
		goto ag
	}
	oR = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if oR == 0 {
		bu = eZ
		goto ag
	}
	e2 = 1
	oS = *(*int32)(unsafe.Add(a, uint32(n)+48))
	m.T0[e1].(func(*base.Module, int32, int32, int32, int32))(m, l0, e2, 2, oS)
	a = m.M
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	bu = e2
ag:
	J = n + 12
	oU = Fn27777(m, J)
	a = m.M
	e3 = 1
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = e3
	oV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = oV + e3
	bv = 0
	aN = *(*int32)(unsafe.Add(a, uint32(J)))
	e4 = aN & 128
	e5 = aN & 15
	if e5 == bv {
		bx = bv
		by = bv
		goto O
	}
	oW = 25709512
	oX = *(*int32)(unsafe.Add(a, _consts[50]))
	if oX != oW {
		goto ho
	}
hp:
	oY = *(*int32)(unsafe.Add(a, _consts[51]))
	e6 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if oY != e6&1073741823 {
		goto ah
	}
	if aN&3 != 1 {
		goto ai
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if e7 == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = e7 - 1
hq:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = n
	oZ = *(*int32)(unsafe.Add(a, uint32(n)+152))
	if oZ != 0 {
		goto hr
	}
hs:
	o3 = *(*int32)(unsafe.Add(a, uint32(n)+156))
	if o3 != 0 {
		goto ht
	}
hu:
	if bu == 0 {
		goto aj
	}
	fd = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if fd == 0 {
		goto aj
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(n)+48))
	m.T0[fd].(func(*base.Module, int32, int32, int32))(m, l0, 1, o6)
	a = m.M
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
aj:
	bz = 0
af:
	i = bz
	goto h
aa:
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	aM = 48
	if l1 <= 10202 {
		goto hv
	}
	switch l1 - 10228 {
	case 0:
		goto hw
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		h = aM
		goto f
	case 15:
		goto hx
	default:
	}
	if l1 != 10203 {
		h = aM
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1944)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+500)) = D
	goto c
hx:
	*(*int32)(unsafe.Add(a, uint32(l0)+504)) = D
	goto c
hy:
	*(*int32)(unsafe.Add(a, uint32(l0)+488)) = D
	goto c
hz:
	*(*int32)(unsafe.Add(a, uint32(l0)+768)) = D
	goto c
hA:
	*(*int32)(unsafe.Add(a, uint32(l0)+776)) = D
	goto c
hB:
	*(*int32)(unsafe.Add(a, uint32(l0)+772)) = D
	goto c
hC:
	*(*int32)(unsafe.Add(a, uint32(l0)+748)) = D
	goto c
hv:
	switch l1 - 10023 {
	case 0:
		goto hy
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		h = aM
		goto f
	case 5:
		goto hz
	case 16:
		goto hB
	default:
	}
	switch l1 - 10093 {
	case 0:
		goto hA
	default:
		h = aM
		goto f
	case 11:
		goto hC
	}
hw:
	*(*int32)(unsafe.Add(a, uint32(l0)+712)) = D
	goto c
hk:
	eW = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = eW
	if eW != 0 {
		h = 0
		goto f
	}
	oJ = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = oJ
	i = 0
	goto h
hl:
	ox = *(*int32)(unsafe.Add(a, uint32(l2)))
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+496))
	if eT != 0 {
		goto hD
	}
	oy = *(*int32)(unsafe.Add(a, _consts[53]))
	P = m.T0[oy].(func(*base.Module, int32) int32)(m, 368)
	a = m.M
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+496)) = P
	if P == 0 {
		i = 27
		goto h
	}
	base.MemoryFill(m, P, int32(0), int32(368))
	mb = 0
	*(*int64)(unsafe.Add(a, uint32(P)+72)) = mb
	*(*int32)(unsafe.Add(a, uint32(P)+360)) = 1
	*(*int64)(unsafe.Add(a, uint32(P)+80)) = mb
	oA = *(*int32)(unsafe.Add(a, uint32(l0)+496))
	eU = oA
hE:
	eV = Fn21578(m, eU, ox, 0)
	a = m.M
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	if eV != 0 {
		h = eV
		goto f
	}
	oC = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+1024)) = uint8(oC)
	oD = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = oD & -67108865
	oE = *(*int32)(unsafe.Add(a, uint32(l0)+1952))
	Fn21571(m, oE)
	a = m.M
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	oG = *(*int32)(unsafe.Add(a, uint32(l0)+1952))
	oH = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[oH].(func(*base.Module, int32))(m, oG)
	a = m.M
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+1948)) = 0
	goto c
hj:
	op = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1024)) = uint8(op)
	oq = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+492)) = oq
	or = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = or & -67108865
	os = *(*int32)(unsafe.Add(a, uint32(l0)+1952))
	Fn21571(m, os)
	a = m.M
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	ou = *(*int32)(unsafe.Add(a, uint32(l0)+1952))
	ov = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[ov].(func(*base.Module, int32))(m, ou)
	a = m.M
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+1948)) = 0
	i = 0
	goto h
hm:
	Fn21462(m, l0+1920)
	a = m.M
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	Fn21917(m, l0+780, 42)
	a = m.M
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	oo = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+976)) = oo
	goto c
hD:
	eU = eT
	goto hE
hn:
	eX = 43
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if oL&8 == 0 {
		h = eX
		goto f
	}
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if eY != 0 {
		goto hF
	}
hG:
	Fn21450(m, l0, 8797036, 0)
	a = m.M
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	i = 43
	goto h
hF:
	oM = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	if oM <= 0 {
		h = eX
		goto f
	}
	goto hG
ah:
	goto hq
O:
	fb = n + 16
hH:
	al = *(*int32)(unsafe.Add(a, uint32(fb)))
	if al == al {
		goto hI
	}
	fc = al
hJ:
	*(*int32)(unsafe.Add(a, uint32(fb))) = fc
	if al != al {
		goto hH
	}
	if e5 == 0 {
		goto ak
	}
	if e4 == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(by)+80)) = 0
ak:
	goto ah
ho:
	Fn27768(m)
	a = m.M
	goto hp
ai:
	if e4 != 0 {
		goto hK
	}
hL:
	e8 = e6 << 1 & (aN << 29) >> 31 & 2147483647
	e9 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(J)+16))
	*(*int32)(unsafe.Add(a, uint32(e9))) = bw
	fa = 25709512
	if bw == 25709584 {
		bx = e8
		by = fa
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(bw-4))) = e9
	bx = e8
	by = fa
	goto O
hK:
	*(*int32)(unsafe.Add(a, _consts[54])) = n + 28
	goto hL
hI:
	fc = bx
	goto hJ
hr:
	o0 = *(*int32)(unsafe.Add(a, uint32(l0)+1040))
	Fn21423(m, o0)
	a = m.M
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(n)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+1040)) = o2
	goto hs
ht:
	Fn21492(m, l0+1044)
	a = m.M
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(n)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+1044)) = o5
	goto hu
al:
	p8 = Fn21918(m, l0+780, 53, b, f1)
	a = m.M
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	e = p8
	goto b
am:
	p6 = Fn21918(m, l0+780, 37, b, f0)
	a = m.M
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
	e = p6
	goto b
an:
	p4 = Fn21918(m, l0+780, 28, b, fZ)
	a = m.M
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	e = p4
	goto b
ao:
	p2 = Fn21918(m, l0+780, 12, b, fY)
	a = m.M
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	e = p2
	goto b
ap:
	p0 = Fn21918(m, l0+780, 45, b, fX)
	a = m.M
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	e = p0
	goto b
aq:
	pY = Fn21918(m, l0+780, 46, b, fW)
	a = m.M
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
	e = pY
	goto b
ar:
	pW = Fn21918(m, l0+780, 47, b, fV)
	a = m.M
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	e = pW
	goto b
as:
	pU = Fn21918(m, l0+780, 51, b, fU)
	a = m.M
	pV = m.ExcPending
	if pV != 0 {
		goto a
	}
	e = pU
	goto b
at:
	pS = Fn21918(m, l0+780, 40, b, fT)
	a = m.M
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
	e = pS
	goto b
au:
	pQ = Fn21918(m, l0+780, 29, b, fS)
	a = m.M
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	e = pQ
	goto b
av:
	pO = Fn21918(m, l0+780, 57, b, fR)
	a = m.M
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	e = pO
	goto b
aw:
	bK = Fn21918(m, l0+780, 55, b, fQ)
	a = m.M
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
	if b == 0 {
		e = bK
		goto b
	}
	if bK != 0 {
		e = bK
		goto b
	}
	pL = *(*int32)(unsafe.Add(a, uint32(l0)+1048))
	pM = Fn21466(m, pL, b)
	a = m.M
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	e = pM
	goto b
gs:
	pI = *(*int32)(unsafe.Add(a, uint32(l0)+1048))
	if pI != 0 {
		goto ax
	}
	fO = Fn21465(m)
	a = m.M
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1048)) = fO
	if fO != 0 {
		goto ax
	}
	e = 27
	goto b
gu:
	fJ = l0 + 1044
	px = *(*int32)(unsafe.Add(a, uint32(l0)+1044))
	if px != 0 {
		goto ay
	}
	fK = Fn21491(m)
	a = m.M
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fK
	if fK != 0 {
		goto ay
	}
	e = 27
	goto b
gw:
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = b
	e = 0
	goto b
gv:
	*(*int32)(unsafe.Add(a, uint32(l0)+408)) = b
	e = 0
	goto b
gt:
	if b == 0 {
		goto hM
	}
	fI = Fn27955(m, b)
	a = m.M
	if uint32(fI) <= 8000000 {
		fR = fI
		goto av
	}
	e = 43
	goto b
gp:
	if b == 0 {
		goto hN
	}
	fH = Fn27955(m, b)
	a = m.M
	if uint32(fH) <= 8000000 {
		fS = fH
		goto au
	}
	e = 43
	goto b
gz:
	if b != 0 {
		goto hO
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+888)) = 15
	e = 0
	goto b
gy:
	if b != 0 {
		goto hP
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+880)) = -1
	e = 0
	goto b
gc:
	*(*int32)(unsafe.Add(a, uint32(l0)+744)) = b
	e = 0
	goto b
f5:
	if b == 0 {
		goto hQ
	}
	fG = Fn27955(m, b)
	a = m.M
	if uint32(fG) <= 8000000 {
		fT = fG
		goto at
	}
	e = 43
	goto b
gl:
	if b == 0 {
		goto hR
	}
	fF = Fn27955(m, b)
	a = m.M
	if uint32(fF) <= 8000000 {
		fU = fF
		goto as
	}
	e = 43
	goto b
gm:
	if b == 0 {
		goto hS
	}
	fE = Fn27955(m, b)
	a = m.M
	if uint32(fE) <= 8000000 {
		fV = fE
		goto ar
	}
	e = 43
	goto b
gj:
	if b == 0 {
		goto hT
	}
	fD = Fn27955(m, b)
	a = m.M
	if uint32(fD) <= 8000000 {
		fW = fD
		goto aq
	}
	e = 43
	goto b
gi:
	if b == 0 {
		goto hU
	}
	fC = Fn27955(m, b)
	a = m.M
	if uint32(fC) <= 8000000 {
		fX = fC
		goto ap
	}
	e = 43
	goto b
f4:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = bE
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bE
	if b == bE {
		goto az
	}
	fw = Fn27955(m, b)
	a = m.M
	if uint32(fw) <= 8000000 {
		goto hV
	}
	fy = 43
hW:
	bF = 0
	bG = fy
aA:
	pr = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[pr].(func(*base.Module, int32))(m, 0)
	a = m.M
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	pt = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[pt].(func(*base.Module, int32))(m, bF)
	a = m.M
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	e = bG
	goto b
f3:
	if b == 0 {
		goto hX
	}
	fi = Fn27955(m, b)
	a = m.M
	if 8000000 < uint32(fi) {
		fk = 43
		goto hY
	}
	fj = fi
hZ:
	o9 = Fn21918(m, l0+780, 42, b, fj)
	a = m.M
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	fk = o9
hY:
	aO = l0 + 780
	fl = 42
	fm = 0
	fn = *(*int32)(unsafe.Add(a, uint32(aO)))
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+62)))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(pb)+uint32(_consts[55]))))
	fp = fo & fl
	fq = *(*int32)(unsafe.Add(a, uint32(fn+fp<<2)))
	if fq == fm {
		goto h0
	}
	pc = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	pd = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	bA = fp
	fr = fq
	fs = fm
h1:
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(bA+pc))))
	if pe == fl {
		bD = fr
		goto aB
	}
	bB = 0
	bC = (bA + 1) & fo
	ft = *(*int32)(unsafe.Add(a, uint32(fn+bC<<2)))
	if ft == bB {
		bD = bB
		goto aB
	}
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(bC+pd))))
	fu = fs + 1
	if uint32(fu&255) <= uint32(pf) {
		bA = bC
		fr = ft
		fs = fu
		goto h1
	}
	bD = bB
aB:
	fv = bD
h2:
	Fn21463(m, l0+1920, fv, 0)
	a = m.M
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	e = fk
	goto b
f7:
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = b
	e = 0
	goto b
gx:
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = b
	e = 0
	goto b
gk:
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = b
	e = 0
	goto b
gr:
	*(*int32)(unsafe.Add(a, uint32(l0)+964)) = b
	e = 0
	goto b
gg:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = b
	e = 0
	goto b
gf:
	*(*int32)(unsafe.Add(a, uint32(l0)+372)) = b
	e = 0
	goto b
ge:
	*(*int32)(unsafe.Add(a, uint32(l0)+424)) = b
	e = 0
	goto b
gh:
	*(*int32)(unsafe.Add(a, uint32(l0)+400)) = b
	e = 0
	goto b
ga:
	*(*int32)(unsafe.Add(a, uint32(l0)+420)) = b
	e = 0
	goto b
gb:
	*(*int32)(unsafe.Add(a, uint32(l0)+284)) = b
	e = 0
	goto b
f2:
	*(*int32)(unsafe.Add(a, uint32(l0)+292)) = b
	e = 0
	goto b
f6:
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = b
	e = 0
	goto b
f8:
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = b
	e = 0
	goto b
gn:
	if b == 0 {
		goto h3
	}
	fh = Fn27955(m, b)
	a = m.M
	if uint32(fh) <= 8000000 {
		fY = fh
		goto ao
	}
	e = 43
	goto b
f9:
	if b == 0 {
		goto h4
	}
	fg = Fn27955(m, b)
	a = m.M
	if uint32(fg) <= 8000000 {
		fZ = fg
		goto an
	}
	e = 43
	goto b
gd:
	if b == 0 {
		goto h5
	}
	ff = Fn27955(m, b)
	a = m.M
	if uint32(ff) <= 8000000 {
		f0 = ff
		goto am
	}
	e = 43
	goto b
gq:
	if b == 0 {
		goto h6
	}
	fe = Fn27955(m, b)
	a = m.M
	if uint32(fe) <= 8000000 {
		f1 = fe
		goto al
	}
	e = 43
	goto b
h6:
	f1 = 0
	goto al
h5:
	f0 = 0
	goto am
h4:
	fZ = 0
	goto an
h3:
	fY = 0
	goto ao
hX:
	fj = 0
	goto hZ
h0:
	fv = 0
	goto h2
az:
	pi = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[pi].(func(*base.Module, int32))(m, 0)
	a = m.M
	pj = m.ExcPending
	if pj != 0 {
		goto a
	}
	pk = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn22115(m, 0)
	a = m.M
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	pm = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[pm].(func(*base.Module, int32))(m, 0)
	a = m.M
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	fz = *(*int32)(unsafe.Add(a, uint32(t)+12))
	fA = l0 + 780
	fB = Fn21914(m, fA, 45, pk)
	a = m.M
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	if fB != 0 {
		goto h7
	}
	pp = Fn21914(m, fA, 46, fz)
	a = m.M
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
	bF = 0
	bG = pp
	goto aA
hV:
	fx = Fn21935(m, b, fw, t, t+12, 0)
	a = m.M
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	if fx == 0 {
		goto az
	}
	fy = fx
	goto hW
h7:
	bF = fz
	bG = fB
	goto aA
hU:
	fX = 0
	goto ap
hT:
	fW = 0
	goto aq
hS:
	fV = 0
	goto ar
hR:
	fU = 0
	goto as
hQ:
	fT = 0
	goto at
hP:
	bH = Fn21861(m, b, t)
	a = m.M
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	if bH != 0 {
		e = bH
		goto b
	}
	xM = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0)+880)) = xM
	e = bH
	goto b
hO:
	bI = Fn21861(m, b, t)
	a = m.M
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	if bI != 0 {
		e = bI
		goto b
	}
	xN = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0)+888)) = xN
	e = bI
	goto b
hN:
	fS = 0
	goto au
hM:
	fR = 0
	goto av
ay:
	if b != 0 {
		goto h8
	}
	pE = *(*int32)(unsafe.Add(a, uint32(l0)+1576))
	Fn21869(m, pE)
	a = m.M
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1576)) = bJ
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if fN != 0 {
		goto h9
	}
ia:
	Fn21492(m, fJ)
	a = m.M
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
	e = bJ
	goto b
h8:
	fL = Fn21857(m, l0, 56, b)
	a = m.M
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	if fL != 0 {
		e = fL
		goto b
	}
	pA = *(*int32)(unsafe.Add(a, uint32(l0)+1576))
	fM = Fn21867(m, pA, b)
	a = m.M
	pB = m.ExcPending
	if pB != 0 {
		goto a
	}
	if fM != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+1576)) = fM
		e = 0
		goto b
	}
	pC = *(*int32)(unsafe.Add(a, uint32(l0)+1576))
	Fn21869(m, pC)
	a = m.M
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1576)) = 0
	e = 27
	goto b
h9:
	pG = *(*int32)(unsafe.Add(a, uint32(fN)+156))
	if pG != 0 {
		e = bJ
		goto b
	}
	goto ia
ax:
	if b == 0 {
		goto ib
	}
	fP = Fn27955(m, b)
	a = m.M
	if uint32(fP) <= 8000000 {
		fQ = fP
		goto aw
	}
	e = 43
	goto b
ib:
	fQ = 0
	goto aw
aC:
	q8 = Fn21918(m, l0+780, 3, b, gV)
	a = m.M
	q9 = m.ExcPending
	if q9 != 0 {
		goto a
	}
	j = q8
	goto i
aD:
	q6 = Fn21918(m, l0+780, 10, b, gU)
	a = m.M
	q7 = m.ExcPending
	if q7 != 0 {
		goto a
	}
	j = q6
	goto i
aE:
	q4 = Fn21918(m, l0+780, 8, b, gT)
	a = m.M
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	j = q4
	goto i
aF:
	q2 = Fn21918(m, l0+780, 9, b, gS)
	a = m.M
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	j = q2
	goto i
aG:
	q0 = Fn21918(m, l0+780, 1, b, gR)
	a = m.M
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
	j = q0
	goto i
aH:
	qY = Fn21918(m, l0+780, 2, b, gQ)
	a = m.M
	qZ = m.ExcPending
	if qZ != 0 {
		goto a
	}
	j = qY
	goto i
aI:
	qW = Fn21918(m, l0+780, 4, b, gP)
	a = m.M
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	j = qW
	goto i
aJ:
	qU = Fn21918(m, l0+780, 11, b, gO)
	a = m.M
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	j = qU
	goto i
aK:
	qS = Fn21918(m, l0+780, 63, b, gN)
	a = m.M
	qT = m.ExcPending
	if qT != 0 {
		goto a
	}
	j = qS
	goto i
aL:
	qQ = Fn21918(m, l0+780, 7, b, gM)
	a = m.M
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	j = qQ
	goto i
k:
	j = q
	goto i
ic:
	qO = *(*int32)(unsafe.Add(a, _consts[47]))
	qP = *(*int32)(unsafe.Add(a, uint32(qO)+8))
	if base.B2i32(qP&4 != 0) == 0 {
		q = z
		goto k
	}
	if b == 0 {
		goto id
	}
	gL = Fn27955(m, b)
	a = m.M
	if uint32(gL) <= 8000000 {
		gM = gL
		goto aL
	}
	j = 43
	goto i
H:
	q = 48
	goto k
ie:
	if l1 == 10230 {
		goto ic
	}
	goto H
gC:
	qM = *(*int32)(unsafe.Add(a, _consts[47]))
	qN = *(*int32)(unsafe.Add(a, uint32(qM)+8))
	if base.B2i32(qN&1024 != 0) == 0 {
		q = z
		goto k
	}
	if b == 0 {
		goto ig
	}
	gK = Fn27955(m, b)
	a = m.M
	if uint32(gK) <= 8000000 {
		gN = gK
		goto aK
	}
	j = 43
	goto i
gE:
	gJ = Fn27955(m, b)
	a = m.M
	if uint32(gJ) <= 8000000 {
		gW = gJ
		goto gF
	}
	j = 43
	goto i
ih:
	qK = *(*int32)(unsafe.Add(a, _consts[47]))
	qL = *(*int32)(unsafe.Add(a, uint32(qK)+8))
	if base.B2i32(qL&2048 != 0) == 0 {
		q = z
		goto k
	}
	if b == 0 {
		goto ii
	}
	gI = Fn27955(m, b)
	a = m.M
	if uint32(gI) <= 8000000 {
		gO = gI
		goto aJ
	}
	j = 43
	goto i
ij:
	bT = 0
	if b == bT {
		q = bT
		goto k
	}
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if qG == 0 {
		q = bT
		goto k
	}
	gH = Fn21857(m, l0, 44, b)
	a = m.M
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	if gH != 0 {
		q = gH
		goto k
	}
	qI = Fn22046(m, l0, b)
	a = m.M
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	j = qI
	goto i
ik:
	if b == 0 {
		goto il
	}
	gG = Fn27955(m, b)
	a = m.M
	if uint32(gG) <= 8000000 {
		gP = gG
		goto aI
	}
	j = 43
	goto i
im:
	if b == 0 {
		goto in
	}
	gF = Fn27955(m, b)
	a = m.M
	if uint32(gF) <= 8000000 {
		gQ = gF
		goto aH
	}
	j = 43
	goto i
io:
	if b == 0 {
		goto ip
	}
	gE = Fn27955(m, b)
	a = m.M
	if uint32(gE) <= 8000000 {
		gR = gE
		goto aG
	}
	j = 43
	goto i
iq:
	gB = 0
	if b == gB {
		gD = gB
		goto aM
	}
	gC = Fn27955(m, b)
	a = m.M
	if uint32(gC) <= 8000000 {
		gD = gC
		goto aM
	}
	j = 43
	goto i
aN:
	j = 0
	goto i
ir:
	qC = *(*int32)(unsafe.Add(a, _consts[47]))
	qD = *(*int32)(unsafe.Add(a, uint32(qC)+8))
	if base.B2i32(qD&8 != 0) == 0 {
		q = z
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+608)) = b
	goto aN
gD:
	qA = *(*int32)(unsafe.Add(a, _consts[47]))
	qB = *(*int32)(unsafe.Add(a, uint32(qA)+8))
	if base.B2i32(qB&32 != 0) == 0 {
		q = z
		goto k
	}
	if b == 0 {
		goto is
	}
	gA = Fn27955(m, b)
	a = m.M
	if uint32(gA) <= 8000000 {
		gS = gA
		goto aF
	}
	j = 43
	goto i
it:
	qy = *(*int32)(unsafe.Add(a, _consts[47]))
	qz = *(*int32)(unsafe.Add(a, uint32(qy)+8))
	if base.B2i32(qz&512 != 0) == 0 {
		q = z
		goto k
	}
	if b == 0 {
		goto iu
	}
	gz = Fn27955(m, b)
	a = m.M
	if uint32(gz) <= 8000000 {
		gT = gz
		goto aE
	}
	j = 43
	goto i
iv:
	qw = *(*int32)(unsafe.Add(a, _consts[47]))
	qx = *(*int32)(unsafe.Add(a, uint32(qw)+8))
	if base.B2i32(qx&8192 != 0) == 0 {
		q = z
		goto k
	}
	if b == 0 {
		goto iw
	}
	gy = Fn27955(m, b)
	a = m.M
	if uint32(gy) <= 8000000 {
		gU = gy
		goto aD
	}
	j = 43
	goto i
ix:
	ql = *(*int32)(unsafe.Add(a, _consts[47]))
	qm = *(*int32)(unsafe.Add(a, uint32(ql)+8))
	if base.B2i32(qm&1 != 0) == 0 {
		q = z
		goto k
	}
	if b == 0 {
		goto iy
	}
	gi = Fn27955(m, b)
	a = m.M
	if 8000000 < uint32(gi) {
		gk = 43
		goto iz
	}
	gj = gi
iA:
	qn = Fn21918(m, l0+780, 5, b, gj)
	a = m.M
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	gk = qn
iz:
	aQ = l0 + 780
	gl = 5
	gm = 0
	gn = *(*int32)(unsafe.Add(a, uint32(aQ)))
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+62)))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(qp)+uint32(_consts[55]))))
	gq = gp & gl
	gr = *(*int32)(unsafe.Add(a, uint32(gn+gq<<2)))
	if gr == gm {
		goto iB
	}
	qq = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	qr = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	bP = gq
	gs = gr
	gt = gm
iC:
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(bP+qq))))
	if qs == gl {
		bS = gs
		goto aO
	}
	bQ = 0
	bR = (bP + 1) & gp
	gu = *(*int32)(unsafe.Add(a, uint32(gn+bR<<2)))
	if gu == bQ {
		bS = bQ
		goto aO
	}
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(bR+qr))))
	gv = gt + 1
	if uint32(gv&255) <= uint32(qt) {
		bP = bR
		gs = gu
		gt = gv
		goto iC
	}
	bS = bQ
aO:
	gw = bS
iD:
	qu = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+612)))
	if gw != 0 {
		goto iE
	}
	gx = 0
iF:
	qv = qu&65279 | gx
	*(*uint16)(unsafe.Add(a, uint32(l0)+612)) = uint16(qv)
	j = gk
	goto i
iG:
	if b == 0 {
		goto iH
	}
	f3 = Fn27955(m, b)
	a = m.M
	if 8000000 < uint32(f3) {
		f5 = 43
		goto iI
	}
	f4 = f3
iJ:
	qc = Fn21918(m, l0+780, 6, b, f4)
	a = m.M
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	f5 = qc
iI:
	aP = l0 + 780
	f6 = 6
	f7 = 0
	f8 = *(*int32)(unsafe.Add(a, uint32(aP)))
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+62)))
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(qe)+uint32(_consts[55]))))
	ga = f9 & f6
	gb = *(*int32)(unsafe.Add(a, uint32(f8+ga<<2)))
	if gb == f7 {
		goto iK
	}
	qf = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	qg = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	bL = ga
	gc = gb
	gd = f7
iL:
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(bL+qf))))
	if qh == f6 {
		bO = gc
		goto aP
	}
	bM = 0
	bN = (bL + 1) & f9
	ge = *(*int32)(unsafe.Add(a, uint32(f8+bN<<2)))
	if ge == bM {
		bO = bM
		goto aP
	}
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(bN+qg))))
	gf = gd + 1
	if uint32(gf&255) <= uint32(qi) {
		bL = bN
		gc = ge
		gd = gf
		goto iL
	}
	bO = bM
aP:
	gg = bO
iM:
	qj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+612)))
	if gg != 0 {
		goto iN
	}
	gh = 0
iO:
	qk = qj&65407 | gh
	*(*uint16)(unsafe.Add(a, uint32(l0)+612)) = uint16(qk)
	j = f5
	goto i
iP:
	if b == 0 {
		goto iQ
	}
	f2 = Fn27955(m, b)
	a = m.M
	if uint32(f2) <= 8000000 {
		gV = f2
		goto aC
	}
	j = 43
	goto i
gA:
	switch l1 - 10025 {
	case 0:
		goto iq
	case 1:
		goto iP
	default:
		goto H
	case 40:
		goto iG
	case 51, 52:
		goto aN
	case 58:
		goto it
	case 61:
		goto io
	case 62:
		goto im
	case 63:
		goto ik
	case 64:
		goto ij
	case 72:
		goto ix
	case 84:
		goto ir
	}
gB:
	switch l1 - 10169 {
	case 0:
		goto iv
	case 1:
		goto ih
	default:
		goto ie
	}
iQ:
	gV = 0
	goto aC
iH:
	f4 = 0
	goto iJ
iK:
	gg = 0
	goto iM
iN:
	gh = 128
	goto iO
iy:
	gj = 0
	goto iA
iB:
	gw = 0
	goto iD
iE:
	gx = 256
	goto iF
iw:
	gU = 0
	goto aD
iu:
	gT = 0
	goto aE
is:
	gS = 0
	goto aF
aM:
	qE = Fn21918(m, l0+780, 0, b, gD)
	a = m.M
	qF = m.ExcPending
	if qF != 0 {
		goto a
	}
	j = qE
	goto i
ip:
	gR = 0
	goto aG
in:
	gQ = 0
	goto aH
il:
	gP = 0
	goto aI
ii:
	gO = 0
	goto aJ
ig:
	gN = 0
	goto aK
id:
	gM = 0
	goto aL
aQ:
	sL = Fn21918(m, l0+780, 48, b, ix)
	a = m.M
	sM = m.ExcPending
	if sM != 0 {
		goto a
	}
	g = sL
	goto g
aR:
	sJ = Fn21918(m, l0+780, 49, b, iw)
	a = m.M
	sK = m.ExcPending
	if sK != 0 {
		goto a
	}
	g = sJ
	goto g
aS:
	sH = Fn21918(m, l0+780, 50, b, iv)
	a = m.M
	sI = m.ExcPending
	if sI != 0 {
		goto a
	}
	g = sH
	goto g
aT:
	sF = Fn21918(m, l0+780, 13, b, iu)
	a = m.M
	sG = m.ExcPending
	if sG != 0 {
		goto a
	}
	g = sF
	goto g
aU:
	sD = Fn21918(m, l0+780, 14, b, it)
	a = m.M
	sE = m.ExcPending
	if sE != 0 {
		goto a
	}
	g = sD
	goto g
aV:
	sB = Fn21918(m, l0+780, 15, b, is)
	a = m.M
	sC = m.ExcPending
	if sC != 0 {
		goto a
	}
	g = sB
	goto g
aW:
	sz = Fn21918(m, l0+780, 16, b, ir)
	a = m.M
	sA = m.ExcPending
	if sA != 0 {
		goto a
	}
	g = sz
	goto g
aX:
	sx = Fn21918(m, l0+780, 17, b, iq)
	a = m.M
	sy = m.ExcPending
	if sy != 0 {
		goto a
	}
	g = sx
	goto g
aY:
	sv = Fn21918(m, l0+780, 21, b, ip)
	a = m.M
	sw = m.ExcPending
	if sw != 0 {
		goto a
	}
	g = sv
	goto g
aZ:
	st = Fn21918(m, l0+780, 22, b, io)
	a = m.M
	su = m.ExcPending
	if su != 0 {
		goto a
	}
	g = st
	goto g
a0:
	sr = Fn21918(m, am, 38, b, in)
	a = m.M
	ss = m.ExcPending
	if ss != 0 {
		goto a
	}
	g = sr
	goto g
a1:
	sp = Fn21918(m, l0+780, 39, b, im)
	a = m.M
	sq = m.ExcPending
	if sq != 0 {
		goto a
	}
	g = sp
	goto g
a2:
	sn = Fn21918(m, l0+780, 25, b, il)
	a = m.M
	so = m.ExcPending
	if so != 0 {
		goto a
	}
	g = sn
	goto g
a3:
	sl = Fn21918(m, l0+780, 20, b, ik)
	a = m.M
	sm = m.ExcPending
	if sm != 0 {
		goto a
	}
	g = sl
	goto g
a4:
	sj = Fn21918(m, l0+780, 23, b, ij)
	a = m.M
	sk = m.ExcPending
	if sk != 0 {
		goto a
	}
	g = sj
	goto g
a5:
	sh = Fn21918(m, l0+780, 24, b, ii)
	a = m.M
	si = m.ExcPending
	if si != 0 {
		goto a
	}
	g = sh
	goto g
gL:
	r6 = *(*int32)(unsafe.Add(a, _consts[47]))
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)+8))
	if base.B2i32(r7&1 != 0) == 0 {
		goto iR
	}
	if b == 0 {
		goto iS
	}
	h2 = Fn27955(m, b)
	a = m.M
	if 8000000 < uint32(h2) {
		h4 = 43
		goto iT
	}
	h3 = h2
iU:
	r8 = Fn21918(m, l0+780, 18, b, h3)
	a = m.M
	r9 = m.ExcPending
	if r9 != 0 {
		goto a
	}
	h4 = r8
iT:
	aV = l0 + 780
	h5 = 18
	h6 = 0
	h7 = *(*int32)(unsafe.Add(a, uint32(aV)))
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+62)))
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(sa)+uint32(_consts[55]))))
	h9 = h8 & h5
	ia = *(*int32)(unsafe.Add(a, uint32(h7+h9<<2)))
	if ia == h6 {
		goto iV
	}
	sb = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	sc = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	b9 = h9
	ib = ia
	ic = h6
iW:
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(b9+sb))))
	if sd == h5 {
		cc = ib
		goto a6
	}
	ca = 0
	cb = (b9 + 1) & h8
	id = *(*int32)(unsafe.Add(a, uint32(h7+cb<<2)))
	if id == ca {
		cc = ca
		goto a6
	}
	se = int32(*(*uint8)(unsafe.Add(a, uint32(cb+sc))))
	ie = ic + 1
	if uint32(ie&255) <= uint32(se) {
		b9 = cb
		ib = id
		ic = ie
		goto iW
	}
	cc = ca
a6:
	ig = cc
iX:
	sf = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+708)))
	if ig != 0 {
		goto iY
	}
	ih = 0
iZ:
	sg = sf&65279 | ih
	*(*uint16)(unsafe.Add(a, uint32(l0)+708)) = uint16(sg)
	g = h4
	goto g
gW:
	r4 = *(*int32)(unsafe.Add(a, _consts[47]))
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)+8))
	if base.B2i32(r5&2048 != 0) == 0 {
		goto i0
	}
	if b == 0 {
		goto i1
	}
	h1 = Fn27955(m, b)
	a = m.M
	if uint32(h1) <= 8000000 {
		ii = h1
		goto a5
	}
	g = 43
	goto g
gS:
	r2 = *(*int32)(unsafe.Add(a, _consts[47]))
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)+8))
	if base.B2i32(r3&8192 != 0) == 0 {
		goto i2
	}
	if b == 0 {
		goto i3
	}
	h0 = Fn27955(m, b)
	a = m.M
	if uint32(h0) <= 8000000 {
		ij = h0
		goto a4
	}
	g = 43
	goto g
gK:
	if b == 0 {
		goto i4
	}
	hL = Fn27955(m, b)
	a = m.M
	if 8000000 < uint32(hL) {
		hN = 43
		goto i5
	}
	hM = hL
i6:
	rT = Fn21918(m, l0+780, 19, b, hM)
	a = m.M
	rU = m.ExcPending
	if rU != 0 {
		goto a
	}
	hN = rT
i5:
	aU = l0 + 780
	hO = 19
	hP = 0
	hQ = *(*int32)(unsafe.Add(a, uint32(aU)))
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+62)))
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(rV)+uint32(_consts[55]))))
	hS = hR & hO
	hT = *(*int32)(unsafe.Add(a, uint32(hQ+hS<<2)))
	if hT == hP {
		goto i7
	}
	rW = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	rX = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	b5 = hS
	hU = hT
	hV = hP
i8:
	rY = int32(*(*uint8)(unsafe.Add(a, uint32(b5+rW))))
	if rY == hO {
		b8 = hU
		goto a7
	}
	b6 = 0
	b7 = (b5 + 1) & hR
	hW = *(*int32)(unsafe.Add(a, uint32(hQ+b7<<2)))
	if hW == b6 {
		b8 = b6
		goto a7
	}
	rZ = int32(*(*uint8)(unsafe.Add(a, uint32(b7+rX))))
	hX = hV + 1
	if uint32(hX&255) <= uint32(rZ) {
		b5 = b7
		hU = hW
		hV = hX
		goto i8
	}
	b8 = b6
a7:
	hY = b8
i9:
	r0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+708)))
	if hY != 0 {
		goto ja
	}
	hZ = 0
jb:
	r1 = r0&65407 | hZ
	*(*uint16)(unsafe.Add(a, uint32(l0)+708)) = uint16(r1)
	g = hN
	goto g
gX:
	if b == 0 {
		goto jc
	}
	hw = Fn27955(m, b)
	a = m.M
	if 8000000 < uint32(hw) {
		hy = 43
		goto jd
	}
	hx = hw
je:
	rL = Fn21918(m, l0+780, 60, b, hx)
	a = m.M
	rM = m.ExcPending
	if rM != 0 {
		goto a
	}
	hy = rL
jd:
	aT = l0 + 780
	hz = 60
	hA = 0
	hB = *(*int32)(unsafe.Add(a, uint32(aT)))
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+62)))
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(rN)+uint32(_consts[55]))))
	hD = hC & hz
	hE = *(*int32)(unsafe.Add(a, uint32(hB+hD<<2)))
	if hE == hA {
		goto jf
	}
	rO = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	rP = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	b1 = hD
	hF = hE
	hG = hA
jg:
	rQ = int32(*(*uint8)(unsafe.Add(a, uint32(b1+rO))))
	if rQ == hz {
		b4 = hF
		goto a8
	}
	b2 = 0
	b3 = (b1 + 1) & hC
	hH = *(*int32)(unsafe.Add(a, uint32(hB+b3<<2)))
	if hH == b2 {
		b4 = b2
		goto a8
	}
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(b3+rP))))
	hI = hG + 1
	if uint32(hI&255) <= uint32(rR) {
		b1 = b3
		hF = hH
		hG = hI
		goto jg
	}
	b4 = b2
a8:
	hJ = b4
jh:
	rS = *(*int32)(unsafe.Add(a, uint32(l0)+1033))
	if hJ != 0 {
		goto ji
	}
	hK = 0
jj:
	*(*int32)(unsafe.Add(a, uint32(l0)+1033)) = rS&-4097 | hK
	g = hy
	goto g
gU:
	hu = 4
	rJ = *(*int32)(unsafe.Add(a, _consts[47]))
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)+8))
	if base.B2i32(rK&hu != 0) == 0 {
		g = hu
		goto g
	}
	if b == 0 {
		goto jk
	}
	hv = Fn27955(m, b)
	a = m.M
	if uint32(hv) <= 8000000 {
		ik = hv
		goto a3
	}
	g = 43
	goto g
gJ:
	if b == 0 {
		goto jl
	}
	ht = Fn27955(m, b)
	a = m.M
	if uint32(ht) <= 8000000 {
		il = ht
		goto a2
	}
	g = 43
	goto g
gT:
	if b == 0 {
		goto jm
	}
	hs = Fn27955(m, b)
	a = m.M
	if uint32(hs) <= 8000000 {
		im = hs
		goto a1
	}
	g = 43
	goto g
gY:
	am = l0 + 780
	hh = 38
	hi = 0
	hj = *(*int32)(unsafe.Add(a, uint32(am)))
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(am)+62)))
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(rC)+uint32(_consts[55]))))
	hl = hk & hh
	hm = *(*int32)(unsafe.Add(a, uint32(hj+hl<<2)))
	if hm == hi {
		goto jn
	}
	rD = *(*int32)(unsafe.Add(a, uint32(am)+4))
	rE = *(*int32)(unsafe.Add(a, uint32(am)+8))
	bW = hl
	hn = hm
	ho = hi
jo:
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(bW+rD))))
	if rF == hh {
		bZ = hn
		goto a9
	}
	bX = 0
	bY = (bW + 1) & hk
	hp = *(*int32)(unsafe.Add(a, uint32(hj+bY<<2)))
	if hp == bX {
		bZ = bX
		goto a9
	}
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(bY+rE))))
	hq = ho + 1
	if uint32(hq&255) <= uint32(rG) {
		bW = bY
		hn = hp
		ho = hq
		goto jo
	}
	bZ = bX
a9:
	b0 = bZ
jp:
	if b == 0 {
		goto P
	}
	if b0 == 0 {
		goto P
	}
	rH = Fn27948(m, b0, b)
	a = m.M
	if rH != 0 {
		goto P
	}
	g = 0
	goto g
gV:
	rA = *(*int32)(unsafe.Add(a, _consts[47]))
	rB = *(*int32)(unsafe.Add(a, uint32(rA)+8))
	if base.B2i32(rB&32 != 0) == 0 {
		goto jq
	}
	if b == 0 {
		goto jr
	}
	hg = Fn27955(m, b)
	a = m.M
	if uint32(hg) <= 8000000 {
		io = hg
		goto aZ
	}
	g = 43
	goto g
gR:
	ry = *(*int32)(unsafe.Add(a, _consts[47]))
	rz = *(*int32)(unsafe.Add(a, uint32(ry)+8))
	if base.B2i32(rz&512 != 0) == 0 {
		goto js
	}
	if b == 0 {
		goto jt
	}
	hf = Fn27955(m, b)
	a = m.M
	if uint32(hf) <= 8000000 {
		ip = hf
		goto aY
	}
	g = 43
	goto g
gP:
	if b == 0 {
		goto ju
	}
	he = Fn27955(m, b)
	a = m.M
	if uint32(he) <= 8000000 {
		iq = he
		goto aX
	}
	g = 43
	goto g
gQ:
	if b == 0 {
		goto jv
	}
	hd = Fn27955(m, b)
	a = m.M
	if uint32(hd) <= 8000000 {
		ir = hd
		goto aW
	}
	g = 43
	goto g
gO:
	if b == 0 {
		goto jw
	}
	hc = Fn27955(m, b)
	a = m.M
	if uint32(hc) <= 8000000 {
		is = hc
		goto aV
	}
	g = 43
	goto g
gN:
	if b == 0 {
		goto jx
	}
	hb = Fn27955(m, b)
	a = m.M
	if uint32(hb) <= 8000000 {
		it = hb
		goto aU
	}
	g = 43
	goto g
gM:
	if b == 0 {
		goto jy
	}
	ha = Fn27955(m, b)
	a = m.M
	if uint32(ha) <= 8000000 {
		iu = ha
		goto aT
	}
	g = 43
	goto g
gI:
	if b == 0 {
		goto jz
	}
	g9 = Fn27955(m, b)
	a = m.M
	if uint32(g9) <= 8000000 {
		iv = g9
		goto aS
	}
	g = 43
	goto g
gH:
	if b == 0 {
		goto jA
	}
	g8 = Fn27955(m, b)
	a = m.M
	if uint32(g8) <= 8000000 {
		iw = g8
		goto aR
	}
	g = 43
	goto g
gG:
	if b == 0 {
		goto jB
	}
	g7 = Fn27955(m, b)
	a = m.M
	if uint32(g7) <= 8000000 {
		ix = g7
		goto aQ
	}
	g = 43
	goto g
gZ:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bU
	if b == bU {
		goto ba
	}
	gY = Fn27955(m, b)
	a = m.M
	if uint32(gY) <= 8000000 {
		goto jC
	}
	g0 = 43
jD:
	g1 = 0
	Q = g0
	N = g1
	R = g1
E:
	rt = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[rt].(func(*base.Module, int32))(m, R)
	a = m.M
	ru = m.ExcPending
	if ru != 0 {
		goto a
	}
	Fn22115(m, N)
	a = m.M
	rv = m.ExcPending
	if rv != 0 {
		goto a
	}
	rw = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[rw].(func(*base.Module, int32))(m, N)
	a = m.M
	rx = m.ExcPending
	if rx != 0 {
		goto a
	}
	g = Q
	goto g
ba:
	re = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[re].(func(*base.Module, int32))(m, 0)
	a = m.M
	rf = m.ExcPending
	if rf != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn22115(m, 0)
	a = m.M
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
	rh = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[rh].(func(*base.Module, int32))(m, 0)
	a = m.M
	ri = m.ExcPending
	if ri != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 0
	aR = l0 + 780
	Fn21917(m, aR, 48)
	a = m.M
	rj = m.ExcPending
	if rj != 0 {
		goto a
	}
	Fn21917(m, aR, 49)
	a = m.M
	rk = m.ExcPending
	if rk != 0 {
		goto a
	}
	if K != 0 {
		goto jE
	}
	aS = 0
jF:
	if aS != 0 {
		goto jG
	}
	if L == 0 {
		Q = aS
		N = L
		R = K
		goto E
	}
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bV
	g5 = 4
	g6 = Fn21476(m, L, bV, r+g5, bV, g5)
	a = m.M
	rp = m.ExcPending
	if rp != 0 {
		goto a
	}
	if g6 != 0 {
		Q = g6
		N = L
		R = K
		goto E
	}
	rq = *(*int32)(unsafe.Add(a, uint32(r)+4))
	rr = Fn21914(m, aR, 49, rq)
	a = m.M
	rs = m.ExcPending
	if rs != 0 {
		goto a
	}
	Q = rr
	N = L
	R = K
	goto E
jC:
	gZ = Fn21935(m, b, gY, r+12, r+8, 0)
	a = m.M
	rd = m.ExcPending
	if rd != 0 {
		goto a
	}
	if gZ == 0 {
		goto ba
	}
	g0 = gZ
	goto jD
jE:
	g2 = 0
	g3 = 4
	g4 = Fn21476(m, K, g2, r+g3, g2, g3)
	a = m.M
	rl = m.ExcPending
	if rl != 0 {
		goto a
	}
	if g4 != 0 {
		Q = g4
		N = L
		R = K
		goto E
	}
	rm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	rn = Fn21914(m, aR, 48, rm)
	a = m.M
	ro = m.ExcPending
	if ro != 0 {
		goto a
	}
	aS = rn
	goto jF
jG:
	Q = aS
	N = L
	R = K
	goto E
jB:
	ix = 0
	goto aQ
jA:
	iw = 0
	goto aR
jz:
	iv = 0
	goto aS
jy:
	iu = 0
	goto aT
jx:
	it = 0
	goto aU
jw:
	is = 0
	goto aV
jv:
	ir = 0
	goto aW
ju:
	iq = 0
	goto aX
js:
	g = 4
	goto g
jt:
	ip = 0
	goto aY
jq:
	g = 4
	goto g
jr:
	io = 0
	goto aZ
jn:
	b0 = 0
	goto jp
P:
	Fn21971(m, l0+1632)
	a = m.M
	rI = m.ExcPending
	if rI != 0 {
		goto a
	}
	mc = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+1696)) = mc
	*(*int64)(unsafe.Add(a, uint32(l0)+1688)) = mc
	if b == 0 {
		goto jH
	}
	hr = Fn27955(m, b)
	a = m.M
	if uint32(hr) <= 8000000 {
		in = hr
		goto a0
	}
	g = 43
	goto g
jH:
	in = 0
	goto a0
jm:
	im = 0
	goto a1
jl:
	il = 0
	goto a2
jk:
	ik = 0
	goto a3
jc:
	hx = 0
	goto je
jf:
	hJ = 0
	goto jh
ji:
	hK = 4096
	goto jj
i4:
	hM = 0
	goto i6
i7:
	hY = 0
	goto i9
ja:
	hZ = 128
	goto jb
i2:
	g = 4
	goto g
i3:
	ij = 0
	goto a4
i0:
	g = 4
	goto g
i1:
	ii = 0
	goto a5
iR:
	g = 4
	goto g
iS:
	h3 = 0
	goto iU
iV:
	ig = 0
	goto iX
iY:
	ih = 256
	goto iZ
ad:
	tu = Fn21918(m, l0+780, 52, b, jl)
	a = m.M
	tv = m.ExcPending
	if tv != 0 {
		goto a
	}
	A = tu
	goto s
bb:
	ts = Fn21918(m, l0+780, 52, b, jk)
	a = m.M
	tt = m.ExcPending
	if tt != 0 {
		goto a
	}
	A = ts
	goto s
g1:
	if b == 0 {
		goto jI
	}
	i5 = Fn27955(m, b)
	a = m.M
	if 8000000 < uint32(i5) {
		i7 = 43
		goto jJ
	}
	i6 = i5
jK:
	tk = Fn21918(m, l0+780, 54, b, i6)
	a = m.M
	tl = m.ExcPending
	if tl != 0 {
		goto a
	}
	i7 = tk
jJ:
	a4 = l0 + 780
	i8 = 54
	i9 = 0
	ja = *(*int32)(unsafe.Add(a, uint32(a4)))
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+62)))
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(tm)+uint32(_consts[55]))))
	jc = jb & i8
	jd = *(*int32)(unsafe.Add(a, uint32(ja+jc<<2)))
	if jd == i9 {
		goto jL
	}
	tn = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	to = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	cn = jc
	je = jd
	jf = i9
jM:
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(cn+tn))))
	if tp == i8 {
		cq = je
		goto bc
	}
	co = 0
	cp = (cn + 1) & jb
	jg = *(*int32)(unsafe.Add(a, uint32(ja+cp<<2)))
	if jg == co {
		cq = co
		goto bc
	}
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(cp+to))))
	jh = jf + 1
	if uint32(jh&255) <= uint32(tq) {
		cn = cp
		je = jg
		jf = jh
		goto jM
	}
	cq = co
bc:
	ji = cq
jN:
	tr = *(*int32)(unsafe.Add(a, uint32(l0)+1033))
	if ji != 0 {
		goto jO
	}
	jj = 0
jP:
	*(*int32)(unsafe.Add(a, uint32(l0)+1033)) = tr&-32769 | jj
	A = i7
	goto s
g0:
	tj = *(*int32)(unsafe.Add(a, uint32(l0)+1033))
	*(*int32)(unsafe.Add(a, uint32(l0)+1033)) = tj | 8192
	if b == 0 {
		goto jQ
	}
	i4 = Fn27955(m, b)
	a = m.M
	if uint32(i4) <= 8000000 {
		jk = i4
		goto bb
	}
	A = 43
	goto s
g2:
	if l1 != 10062 {
		A = iy
		goto s
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aW
	if b != 0 {
		goto jR
	}
	i0 = aW
jS:
	cl = l0 + 780
	i1 = Fn21914(m, cl, 30, i0)
	a = m.M
	s3 = m.ExcPending
	if s3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	if i1 != 0 {
		cm = i1
		goto bd
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	i2 = Fn21914(m, cl, 31, s4)
	a = m.M
	s5 = m.ExcPending
	if s5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	if i2 != 0 {
		cm = i2
		goto bd
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	s7 = Fn21914(m, cl, 32, s6)
	a = m.M
	s8 = m.ExcPending
	if s8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 0
	cm = s7
bd:
	s9 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ta = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[ta].(func(*base.Module, int32))(m, s9)
	a = m.M
	tb = m.ExcPending
	if tb != 0 {
		goto a
	}
	tc = *(*int32)(unsafe.Add(a, uint32(o)+8))
	td = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[td].(func(*base.Module, int32))(m, tc)
	a = m.M
	te = m.ExcPending
	if te != 0 {
		goto a
	}
	tf = *(*int32)(unsafe.Add(a, uint32(o)+4))
	tg = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[tg].(func(*base.Module, int32))(m, tf)
	a = m.M
	th = m.ExcPending
	if th != 0 {
		goto a
	}
	A = cm
	goto s
jR:
	aX = o + 8
	iz = o + 4
	S = 43
	an = Fn27955(m, b)
	a = m.M
	if 512 < uint32(an) {
		E = S
		goto u
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cd != 105 {
		goto jT
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if iA != 102 {
		goto jU
	}
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	ce = 33 - sO
be:
	if ce == 0 {
		goto jV
	}
	iE = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if iE == 0 {
		goto jW
	}
	cf = 23796801
	T = b
	cg = 4
	ao = iE
jX:
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if ao != iF {
		aY = T
		aZ = ao
		goto Q
	}
	if iF == 0 {
		aY = T
		aZ = ao
		goto Q
	}
	if cg == 0 {
		aY = T
		aZ = ao
		goto Q
	}
	ch = 1
	iG = T + ch
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if iH != 0 {
		cf = cf + ch
		T = iG
		cg = cg - ch
		ao = iH
		goto jX
	}
	aY = iG
	aZ = 0
Q:
	iI = aY
	iJ = aZ
jY:
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(iI))))
	if iJ-sR == 0 {
		goto jZ
	}
	iN = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if iN == 0 {
		goto j0
	}
	ci = 23796807
	U = b
	cj = 6
	ap = iN
j1:
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if ap != iO {
		a0 = U
		a1 = ap
		goto R
	}
	if iO == 0 {
		a0 = U
		a1 = ap
		goto R
	}
	if cj == 0 {
		a0 = U
		a1 = ap
		goto R
	}
	ck = 1
	iP = U + ck
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if iQ != 0 {
		ci = ci + ck
		U = iP
		cj = cj - ck
		ap = iQ
		goto j1
	}
	a0 = iP
	a1 = 0
R:
	iR = a0
	iS = a1
j2:
	sU = int32(*(*uint8)(unsafe.Add(a, uint32(iR))))
	if iS-sU == 0 {
		goto j3
	}
	if cd == 0 {
		E = S
		goto u
	}
	iY = Fn22113(m, b, an)
	a = m.M
	s1 = m.ExcPending
	if s1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o+12))) = iY
	if iY != 0 {
		goto j4
	}
	iZ = 27
j5:
	E = iZ
u:
	aq = E
S:
	if aq != 0 {
		A = aq
		goto s
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	i0 = s2
	goto jS
jT:
	ce = 105 - cd
	goto be
jU:
	ce = 102 - iA
	goto be
jV:
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if sP == 0 {
		E = S
		goto u
	}
	iB = 3
	iC = Fn22113(m, b+iB, an-iB)
	a = m.M
	sQ = m.ExcPending
	if sQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = iC
	if iC != 0 {
		goto j6
	}
	iD = 27
j7:
	aq = iD
	goto S
j6:
	iD = 0
	goto j7
jW:
	iI = b
	iJ = 0
	goto jY
jZ:
	sS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if sS == 0 {
		E = S
		goto u
	}
	iK = 5
	iL = Fn22113(m, b+iK, an-iK)
	a = m.M
	sT = m.ExcPending
	if sT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(iz))) = iL
	if iL != 0 {
		goto j8
	}
	iM = 27
j9:
	aq = iM
	goto S
j8:
	iM = 0
	goto j9
j0:
	iR = b
	iS = 0
	goto j2
j3:
	iT = 7
	a2 = b + iT
	iU = an - iT
	a3 = Fn27941(m, a2, 33, iU)
	a = m.M
	if a3 == 0 {
		E = S
		goto u
	}
	sV = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+1)))
	if sV == 0 {
		E = S
		goto u
	}
	iV = Fn22113(m, a2, a3-a2)
	a = m.M
	sW = m.ExcPending
	if sW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = iV
	if iV == 0 {
		E = 27
		goto u
	}
	iW = a3 + 1
	iX = Fn22113(m, iW, a2+iU-iW)
	a = m.M
	sX = m.ExcPending
	if sX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(iz))) = iX
	if iX != 0 {
		E = 0
		goto u
	}
	sY = *(*int32)(unsafe.Add(a, uint32(aX)))
	sZ = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[sZ].(func(*base.Module, int32))(m, sY)
	a = m.M
	s0 = m.ExcPending
	if s0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aq = 27
	goto S
j4:
	iZ = 0
	goto j5
g3:
	jl = 0
	goto ad
jQ:
	jk = 0
	goto bb
jI:
	i6 = 0
	goto jK
jL:
	ji = 0
	goto jN
jO:
	jj = 32768
	goto jP
bf:
	tG = Fn21918(m, l0+780, 34, b, jE)
	a = m.M
	tH = m.ExcPending
	if tH != 0 {
		goto a
	}
	B = tG
	goto t
bg:
	tE = Fn21918(m, l0+780, 35, b, jD)
	a = m.M
	tF = m.ExcPending
	if tF != 0 {
		goto a
	}
	B = tE
	goto t
g6:
	*(*int32)(unsafe.Add(a, uint32(l0)+908)) = b
	B = 0
	goto t
g5:
	*(*int32)(unsafe.Add(a, uint32(l0)+912)) = b
	B = 0
	goto t
ka:
	if b == 0 {
		goto kb
	}
	jC = Fn27955(m, b)
	a = m.M
	if uint32(jC) <= 8000000 {
		jD = jC
		goto bg
	}
	B = 43
	goto t
kc:
	if b == 0 {
		goto kd
	}
	jB = Fn27955(m, b)
	a = m.M
	if uint32(jB) <= 8000000 {
		jE = jB
		goto bf
	}
	B = 43
	goto t
ke:
	if b != 0 {
		goto kf
	}
	jn = 0
kg:
	tw = Fn21918(m, l0+780, 36, b, jn)
	a = m.M
	tx = m.ExcPending
	if tx != 0 {
		goto a
	}
	jo = tw
kh:
	a5 = l0 + 780
	jp = 36
	jq = 0
	jr = *(*int32)(unsafe.Add(a, uint32(a5)))
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+62)))
	js = int32(*(*uint8)(unsafe.Add(a, uint32(ty)+uint32(_consts[55]))))
	jt = js & jp
	ju = *(*int32)(unsafe.Add(a, uint32(jr+jt<<2)))
	if ju == jq {
		goto ki
	}
	tz = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	tA = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	cr = jt
	jv = ju
	jw = jq
kj:
	tB = int32(*(*uint8)(unsafe.Add(a, uint32(cr+tz))))
	if tB == jp {
		cu = jv
		goto bh
	}
	cs = 0
	ct = (cr + 1) & js
	jx = *(*int32)(unsafe.Add(a, uint32(jr+ct<<2)))
	if jx == cs {
		cu = cs
		goto bh
	}
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(ct+tA))))
	jy = jw + 1
	if uint32(jy&255) <= uint32(tC) {
		cr = ct
		jv = jx
		jw = jy
		goto kj
	}
	cu = cs
bh:
	jz = cu
kk:
	tD = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	if jz != 0 {
		goto kl
	}
	jA = 0
km:
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = tD&-8193 | jA
	B = jo
	goto t
g4:
	switch l1 - 10134 {
	case 0:
		goto kc
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto ae
	case 13:
		goto ka
	default:
	}
	if l1 == 10017 {
		goto ke
	}
	if l1 != 10063 {
		goto ae
	}
	B = 4
	goto t
kf:
	jm = Fn27955(m, b)
	a = m.M
	if 8000000 < uint32(jm) {
		jo = 43
		goto kh
	}
	jn = jm
	goto kg
ki:
	jz = 0
	goto kk
kl:
	jA = 8192
	goto km
kd:
	jE = 0
	goto bf
kb:
	jD = 0
	goto bg
bi:
	vG = Fn21918(m, l0+780, 33, b, kY)
	a = m.M
	vH = m.ExcPending
	if vH != 0 {
		goto a
	}
	k = vG
	goto j
bj:
	vE = Fn21918(m, l0+780, 43, b, kX)
	a = m.M
	vF = m.ExcPending
	if vF != 0 {
		goto a
	}
	k = vE
	goto j
bk:
	vC = Fn21918(m, l0+780, 26, b, kW)
	a = m.M
	vD = m.ExcPending
	if vD != 0 {
		goto a
	}
	k = vC
	goto j
o:
	k = C
	goto j
bl:
	kU = Fn21918(m, l0+780, 27, b, kT)
	a = m.M
	vy = m.ExcPending
	if vy != 0 {
		goto a
	}
	if kU != 0 {
		C = kU
		goto o
	}
	vz = *(*int32)(unsafe.Add(a, uint32(l0)+1040))
	if vz != 0 {
		goto bm
	}
	kV = Fn21419(m)
	a = m.M
	vA = m.ExcPending
	if vA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1040)) = kV
	if kV != 0 {
		goto bm
	}
	k = 27
	goto j
kn:
	cR = 9038791
	if b == 0 {
		goto ko
	}
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if kp != 0 {
		goto kp
	}
	ku = cR
kq:
	uN = int32(*(*uint8)(unsafe.Add(a, uint32(ku))))
	cU = base.B2i32(uN == 0)
bn:
	if cU != 0 {
		goto kr
	}
	cW = 9090736
	if b == 0 {
		goto ks
	}
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ky != 0 {
		goto kt
	}
	kD = cW
ku:
	u9 = int32(*(*uint8)(unsafe.Add(a, uint32(kD))))
	cZ = base.B2i32(u9 == 0)
bo:
	if cZ != 0 {
		goto kv
	}
	c0 = 9124960
	if b == 0 {
		goto kw
	}
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if kE != 0 {
		goto kx
	}
	kJ = c0
ky:
	ve = int32(*(*uint8)(unsafe.Add(a, uint32(kJ))))
	c3 = base.B2i32(ve == 0)
bp:
	if c3 != 0 {
		goto kz
	}
	vi = *(*int32)(unsafe.Add(a, uint32(l0)+1040))
	if vi == 0 {
		goto kA
	}
kB:
	vl = Fn27955(m, b)
	a = m.M
	if 8000000 < uint32(vl) {
		k = 43
		goto j
	}
	Fn21431(m, l0, 2)
	a = m.M
	vm = m.ExcPending
	if vm != 0 {
		goto a
	}
	c4 = 9157781
	kL = 11
	if b == 0 {
		goto kC
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if c5 == 0 {
		goto kD
	}
	c6 = b + 1
	c7 = c4
	c8 = kL
	kM = c5
kE:
	vn = int32(*(*uint8)(unsafe.Add(a, uint32(kM)+uint32(_consts[58]))))
	vo = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	vp = int32(*(*uint8)(unsafe.Add(a, uint32(vo)+uint32(_consts[58]))))
	if vn != vp {
		goto kF
	}
	kN = 1
	c9 = c7 + kN
	da = c8 - kN
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	if ba == 0 {
		db = c9
		dc = ba
		dd = da
		goto bq
	}
	kO = 1
	if c8 != kO {
		c6 = c6 + kO
		c7 = c9
		c8 = da
		kM = ba
		goto kE
	}
	db = c9
	dc = ba
	dd = da
bq:
	if dd == 0 {
		goto kG
	}
	vq = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+uint32(_consts[58]))))
	vr = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	vs = int32(*(*uint8)(unsafe.Add(a, uint32(vr)+uint32(_consts[58]))))
	bb = base.B2i32(vq == vs)
T:
	kP = *(*int32)(unsafe.Add(a, uint32(l0)+1040))
	if bb != 0 {
		goto kH
	}
	kR = 0
	vv = Fn21416(m, l0, kP, b, kR, kR, 12)
	a = m.M
	vw = m.ExcPending
	if vw != 0 {
		goto a
	}
	kS = vv
kI:
	Fn21433(m, l0, 2)
	a = m.M
	vx = m.ExcPending
	if vx != 0 {
		goto a
	}
	C = kS
	goto o
kJ:
	if b == 0 {
		goto kK
	}
	ko = Fn27955(m, b)
	a = m.M
	if uint32(ko) <= 8000000 {
		kT = ko
		goto bl
	}
	k = 43
	goto j
kL:
	if b != 0 {
		goto kM
	}
	uD = *(*int32)(unsafe.Add(a, uint32(l0)+2020))
	Fn21869(m, uD)
	a = m.M
	uE = m.ExcPending
	if uE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2020)) = 0
	km = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if km != 0 {
		goto kN
	}
kO:
	uG = *(*int32)(unsafe.Add(a, uint32(l0)+1040))
	Fn21422(m, uG)
	a = m.M
	uH = m.ExcPending
	if uH != 0 {
		goto a
	}
	uI = *(*int32)(unsafe.Add(a, uint32(l0)+1040))
	Fn21423(m, uI)
	a = m.M
	uJ = m.ExcPending
	if uJ != 0 {
		goto a
	}
kP:
	kn = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1040)) = kn
	k = kn
	goto j
kQ:
	if b == 0 {
		goto kR
	}
	kk = Fn27955(m, b)
	a = m.M
	if uint32(kk) <= 8000000 {
		kW = kk
		goto bk
	}
	k = 43
	goto j
kS:
	if b == 0 {
		goto kT
	}
	kj = Fn27955(m, b)
	a = m.M
	if uint32(kj) <= 8000000 {
		kX = kj
		goto bj
	}
	k = 43
	goto j
kU:
	if b != 0 {
		goto kV
	}
	kh = 0
kW:
	uv = Fn21918(m, l0+780, 41, b, kh)
	a = m.M
	uw = m.ExcPending
	if uw != 0 {
		goto a
	}
	ki = uv
kX:
	Fn21462(m, l0+1932)
	a = m.M
	ux = m.ExcPending
	if ux != 0 {
		goto a
	}
	k = ki
	goto j
g9:
	if b == 0 {
		goto kY
	}
	j3 = Fn27955(m, b)
	a = m.M
	if 8000000 < uint32(j3) {
		cM = 43
		goto kZ
	}
	j4 = j3
k0:
	un = Fn21918(m, l0+780, 59, b, j4)
	a = m.M
	uo = m.ExcPending
	if uo != 0 {
		goto a
	}
	cM = un
kZ:
	a7 = l0 + 780
	j5 = 59
	j6 = 0
	j7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	up = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+62)))
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(up)+uint32(_consts[55]))))
	j9 = j8 & j5
	ka = *(*int32)(unsafe.Add(a, uint32(j7+j9<<2)))
	if ka == j6 {
		goto k1
	}
	uq = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	ur = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	cN = j9
	kb = ka
	kc = j6
k2:
	us = int32(*(*uint8)(unsafe.Add(a, uint32(cN+uq))))
	if us == j5 {
		cQ = kb
		goto br
	}
	cO = 0
	cP = (cN + 1) & j8
	kd = *(*int32)(unsafe.Add(a, uint32(j7+cP<<2)))
	if kd == cO {
		cQ = cO
		goto br
	}
	ut = int32(*(*uint8)(unsafe.Add(a, uint32(cP+ur))))
	ke = kc + 1
	if uint32(ke&255) <= uint32(ut) {
		cN = cP
		kb = kd
		kc = ke
		goto k2
	}
	cQ = cO
br:
	kf = cQ
k3:
	if kf != 0 {
		goto k4
	}
	uu = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = uu & -129
	k = cM
	goto j
k5:
	if b == 0 {
		goto k6
	}
	t5 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if t5 == 0 {
		goto k7
	}
	j2 = Fn27955(m, b)
	a = m.M
	if uint32(j2) <= 8000000 {
		kY = j2
		goto bi
	}
	k = 43
	goto j
ha:
	*(*int32)(unsafe.Add(a, uint32(l0)+980)) = b
	k = 0
	goto j
k8:
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = b
	t1 = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	t2 = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[t2].(func(*base.Module, int32))(m, t1)
	a = m.M
	t3 = m.ExcPending
	if t3 != 0 {
		goto a
	}
	t4 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1024)) = uint8(t4)
	jU = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+316)) = jU
	k = jU
	goto j
g7:
	switch l1 - 10015 {
	case 0:
		goto k8
	case 1:
		goto kU
	default:
		C = cv
		goto o
	case 3:
		goto kS
	case 7:
		goto kQ
	case 16:
		goto kL
	}
g8:
	if l1 == 10082 {
		goto kJ
	}
	if l1 == 10102 {
		goto k5
	}
	if l1 != 10135 {
		C = cv
		goto o
	}
	jF = 0
	if b == jF {
		C = jF
		goto o
	}
	cw = 9082063
	if b == 0 {
		goto k9
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if jG != 0 {
		goto la
	}
	jL = cw
lb:
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(jL))))
	cz = base.B2i32(tL == 0)
bs:
	if cz == 0 {
		goto kn
	}
	Fn21431(m, l0, 2)
	a = m.M
	tM = m.ExcPending
	if tM != 0 {
		goto a
	}
	tN = *(*int32)(unsafe.Add(a, uint32(l0)+1040))
	Fn21422(m, tN)
	a = m.M
	tO = m.ExcPending
	if tO != 0 {
		goto a
	}
	Fn21433(m, l0, 2)
	a = m.M
	tP = m.ExcPending
	if tP != 0 {
		goto a
	}
	k = 0
	goto j
k9:
	cz = base.B2i32(b|cw == 0)
	goto bs
la:
	cx = b + 1
	cy = cw
	jH = jG
lc:
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(jH)+uint32(_consts[58]))))
	tJ = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(tJ)+uint32(_consts[58]))))
	if tI != tK {
		goto ld
	}
	jI = 1
	jJ = cy + jI
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	if jK != 0 {
		cx = cx + jI
		cy = jJ
		jH = jK
		goto lc
	}
	jL = jJ
	goto lb
ld:
	cz = 0
	goto bs
hb:
	jN = b
	goto hc
hd:
	if b == 0 {
		goto le
	}
	tQ = Fn27955(m, b)
	a = m.M
	if 8000000 < uint32(tQ) {
		C = jM
		goto o
	}
	tR = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	tS = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[tS].(func(*base.Module, int32))(m, tR)
	a = m.M
	tT = m.ExcPending
	if tT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+316)) = 0
	tU = *(*int32)(unsafe.Add(a, _consts[59]))
	cA = m.T0[tU].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	tV = m.ExcPending
	if tV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+316)) = cA
	if cA != 0 {
		jT = cA
		goto hi
	}
	k = 27
	goto j
le:
	cD = 0
	goto hh
he:
	if 4294967295 < uint64(aw) {
		goto lf
	}
	jP = base.I32_wrap_i64(aw)
	if uint32(jP) < uint32(cB) {
		goto lg
	}
	jQ = cB
lh:
	jR = jQ
	goto hf
lf:
	cC = cB
	goto hg
lg:
	jQ = jP
	goto lh
k6:
	kY = 0
	goto bi
k7:
	t6 = m.G0
	u = t6 - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 255
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = 0
	cE = 23802468
	cF = 23802480
li:
	a6 = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = 8392534
	if a6 == 0 {
		goto lj
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if jV != 0 {
		goto lk
	}
	j0 = cG
ll:
	ua = int32(*(*uint8)(unsafe.Add(a, uint32(j0))))
	cJ = base.B2i32(ua == 0)
bt:
	if cJ == 0 {
		goto lm
	}
	cK = 1
ln:
	j1 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if j1 != 0 {
		goto lo
	}
lp:
	cL = 0
	if cK == cL {
		ar = cL
		goto U
	}
	uh = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if uh == 0 {
		goto lq
	}
lr:
	uk = *(*int32)(unsafe.Add(a, uint32(u)))
	ar = uk
U:
	m.G0 = u + 16
	if ar == 0 {
		k = 27
		goto j
	}
	ul = Fn21914(m, l0+780, 33, ar)
	a = m.M
	um = m.ExcPending
	if um != 0 {
		goto a
	}
	k = ul
	goto j
lj:
	cJ = base.B2i32(a6|cG == 0)
	goto bt
lk:
	cH = a6 + 1
	cI = cG
	jW = jV
ls:
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(jW)+uint32(_consts[58]))))
	t8 = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	t9 = int32(*(*uint8)(unsafe.Add(a, uint32(t8)+uint32(_consts[58]))))
	if t7 != t9 {
		goto lt
	}
	jX = 1
	jY = cI + jX
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	if jZ != 0 {
		cH = cH + jX
		cI = jY
		jW = jZ
		goto ls
	}
	j0 = jY
	goto ll
lt:
	cJ = 0
	goto bt
lm:
	ub = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if ub == 0 {
		goto lu
	}
	uc = Fn22102(m, u, 9298037, 2)
	a = m.M
	ud = m.ExcPending
	if ud != 0 {
		goto a
	}
	if uc != 0 {
		ar = 0
		goto U
	}
lu:
	ue = *(*int32)(unsafe.Add(a, uint32(cF)))
	uf = Fn22103(m, u, ue)
	a = m.M
	ug = m.ExcPending
	if ug != 0 {
		goto a
	}
	cK = base.B2i32(uf == 0)
	goto ln
lo:
	if cK != 0 {
		cE = cE + 4
		cF = j1
		goto li
	}
	goto lp
lq:
	ui = Fn22103(m, u, 8392534)
	a = m.M
	uj = m.ExcPending
	if uj != 0 {
		goto a
	}
	if ui != 0 {
		ar = cL
		goto U
	}
	goto lr
kY:
	j4 = 0
	goto k0
k1:
	kf = 0
	goto k3
k4:
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = 128
	k = cM
	goto j
kV:
	kg = Fn27955(m, b)
	a = m.M
	if 8000000 < uint32(kg) {
		ki = 43
		goto kX
	}
	kh = kg
	goto kW
kT:
	kX = 0
	goto bj
kR:
	kW = 0
	goto bk
kM:
	uy = Fn27955(m, b)
	a = m.M
	if 8000000 < uint32(uy) {
		k = 43
		goto j
	}
	uz = *(*int32)(unsafe.Add(a, uint32(l0)+2020))
	kl = Fn21867(m, uz, b)
	a = m.M
	uA = m.ExcPending
	if uA != 0 {
		goto a
	}
	if kl != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+2020)) = kl
		k = 0
		goto j
	}
	uB = *(*int32)(unsafe.Add(a, uint32(l0)+2020))
	Fn21869(m, uB)
	a = m.M
	uC = m.ExcPending
	if uC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2020)) = 0
	k = 27
	goto j
kN:
	uF = *(*int32)(unsafe.Add(a, uint32(km)+152))
	if uF != 0 {
		goto kP
	}
	goto kO
kK:
	kT = 0
	goto bl
ko:
	cU = base.B2i32(b|cR == 0)
	goto bn
kp:
	cS = b + 1
	cT = cR
	kq = kp
lv:
	uK = int32(*(*uint8)(unsafe.Add(a, uint32(kq)+uint32(_consts[58]))))
	uL = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	uM = int32(*(*uint8)(unsafe.Add(a, uint32(uL)+uint32(_consts[58]))))
	if uK != uM {
		goto lw
	}
	kr = 1
	ks = cT + kr
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if kt != 0 {
		cS = cS + kr
		cT = ks
		kq = kt
		goto lv
	}
	ku = ks
	goto kq
lw:
	cU = 0
	goto bn
kr:
	Fn21431(m, l0, 2)
	a = m.M
	uO = m.ExcPending
	if uO != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+1040))
	if a8 != 0 {
		goto lx
	}
ly:
	Fn21433(m, l0, 2)
	a = m.M
	u5 = m.ExcPending
	if u5 != 0 {
		goto a
	}
	k = 0
	goto j
lx:
	cV = 0
lz:
	kv = *(*int32)(unsafe.Add(a, uint32(a8+cV<<4)))
	if kv != 0 {
		goto lA
	}
lB:
	kx = cV + 1
	if kx != 63 {
		cV = kx
		goto lz
	}
	goto ly
lA:
	a9 = kv
lC:
	kw = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	V = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	xO = *(*int64)(unsafe.Add(a, uint32(V)+48))
	if xO == 0 {
		goto lD
	}
lE:
	if kw != 0 {
		a9 = kw
		goto lC
	}
	goto lB
lD:
	Fn21569(m, a9)
	a = m.M
	uP = m.ExcPending
	if uP != 0 {
		goto a
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(V)+44))
	uR = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[uR].(func(*base.Module, int32))(m, uQ)
	a = m.M
	uS = m.ExcPending
	if uS != 0 {
		goto a
	}
	uT = *(*int32)(unsafe.Add(a, uint32(V)+40))
	uU = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[uU].(func(*base.Module, int32))(m, uT)
	a = m.M
	uV = m.ExcPending
	if uV != 0 {
		goto a
	}
	uW = *(*int32)(unsafe.Add(a, uint32(V)+32))
	uX = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[uX].(func(*base.Module, int32))(m, uW)
	a = m.M
	uY = m.ExcPending
	if uY != 0 {
		goto a
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(V)+36))
	u0 = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[u0].(func(*base.Module, int32))(m, uZ)
	a = m.M
	u1 = m.ExcPending
	if u1 != 0 {
		goto a
	}
	u2 = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[u2].(func(*base.Module, int32))(m, V)
	a = m.M
	u3 = m.ExcPending
	if u3 != 0 {
		goto a
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(a8)+1016))
	*(*int32)(unsafe.Add(a, uint32(a8)+1016)) = u4 - 1
	goto lE
ks:
	cZ = base.B2i32(b|cW == 0)
	goto bo
kt:
	cX = b + 1
	cY = cW
	kz = ky
lF:
	u6 = int32(*(*uint8)(unsafe.Add(a, uint32(kz)+uint32(_consts[58]))))
	u7 = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	u8 = int32(*(*uint8)(unsafe.Add(a, uint32(u7)+uint32(_consts[58]))))
	if u6 != u8 {
		goto lG
	}
	kA = 1
	kB = cY + kA
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	if kC != 0 {
		cX = cX + kA
		cY = kB
		kz = kC
		goto lF
	}
	kD = kB
	goto ku
lG:
	cZ = 0
	goto bo
kv:
	Fn21424(m, l0, 0)
	a = m.M
	va = m.ExcPending
	if va != 0 {
		goto a
	}
	k = 0
	goto j
kw:
	c3 = base.B2i32(b|c0 == 0)
	goto bp
kx:
	c1 = b + 1
	c2 = c0
	kF = kE
lH:
	vb = int32(*(*uint8)(unsafe.Add(a, uint32(kF)+uint32(_consts[58]))))
	vc = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	vd = int32(*(*uint8)(unsafe.Add(a, uint32(vc)+uint32(_consts[58]))))
	if vb != vd {
		goto lI
	}
	kG = 1
	kH = c2 + kG
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	if kI != 0 {
		c1 = c1 + kG
		c2 = kH
		kF = kI
		goto lH
	}
	kJ = kH
	goto ky
lI:
	c3 = 0
	goto bp
kz:
	vf = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	vg = Fn21420(m, l0, vf<<1&64|8)
	a = m.M
	vh = m.ExcPending
	if vh != 0 {
		goto a
	}
	k = vg
	goto j
kA:
	kK = Fn21419(m)
	a = m.M
	vj = m.ExcPending
	if vj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1040)) = kK
	if kK == 0 {
		k = 27
		goto j
	}
	vk = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = vk | 4096
	goto kB
kC:
	bb = base.B2i32(b|c4 == 0) & 1
	goto T
kD:
	db = c4
	dc = c5
	dd = kL
	goto bq
kF:
	bb = 0
	goto T
kG:
	bb = 1
	goto T
kH:
	kQ = 0
	vt = Fn21416(m, l0, kP, b+11, kQ, kQ, 13)
	a = m.M
	vu = m.ExcPending
	if vu != 0 {
		goto a
	}
	kS = vt
	goto kI
bm:
	vB = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = vB | 4096
	k = 0
	goto j
bF:
	bc = 48
	if l1 <= 20129 {
		goto lJ
	}
	switch l1 - 20130 {
	case 0:
		goto lK
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 71, 72, 73, 74, 75, 76, 77, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88:
		h = bc
		goto f
	case 18:
		goto lL
	case 33:
		goto lM
	case 37:
		goto lN
	case 68:
		goto lO
	case 69:
		goto lP
	case 70:
		goto lQ
	case 78:
		goto lR
	case 89:
		goto lS
	default:
	}
	switch l1 - 20272 {
	case 0:
		goto lT
	default:
		h = bc
		goto f
	case 11:
		goto lU
	case 29:
		goto lV
	case 31:
		goto lW
	case 40:
	}
	v3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = v3
	goto c
lW:
	v2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+412)) = v2
	goto c
lV:
	v1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+404)) = v1
	goto c
lU:
	v0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+984)) = v0
	goto c
lQ:
	vZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+904)) = vZ
	goto c
lP:
	vY = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+900)) = vY
	goto c
lO:
	vX = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+896)) = vX
	goto c
lT:
	vW = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+960)) = vW
	goto c
lR:
	vV = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = vV
	goto c
lM:
	vU = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = vU
	goto c
lL:
	vT = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = vT
	goto c
lX:
	vQ = *(*int32)(unsafe.Add(a, _consts[47]))
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)+8))
	if base.B2i32(vR&8 != 0) == 0 {
		i = 4
		goto h
	}
	vS = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+604)) = vS
	goto c
lK:
	vP = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = vP
	goto c
lN:
	vO = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = vO
	goto c
lY:
	k5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+348)) = k5
	k6 = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	if k5 == 0 {
		goto lZ
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = k6 | 8
	goto c
l0:
	k3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k3 != 0 {
		goto l1
	}
	k4 = 14757
l2:
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = k4
	goto c
l3:
	vN = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = vN
	goto c
l4:
	vM = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = vM
	goto c
lS:
	k1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = k1
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	if k1 != 0 {
		goto l5
	}
	vL = k2 & 239
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(vL)
	goto c
l6:
	if l1 != 20056 {
		h = bc
		goto f
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = kZ
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	if kZ != 0 {
		goto l7
	}
	vJ = k0 & 239
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(vJ)
	goto c
lJ:
	switch l1 - 20079 {
	case 0:
		goto l3
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28:
		h = bc
		goto f
	case 15:
		goto l4
	case 29:
		goto lX
	default:
	}
	switch l1 - 20011 {
	case 0:
		goto l0
	case 1:
		goto lY
	default:
		goto l6
	}
l7:
	vI = k0 | 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(vI)
	goto c
l5:
	vK = k2 | 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(vK)
	goto c
l1:
	k4 = k3
	goto l2
lZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+348)) = 14623
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = k6 & -9
	goto c
bG:
	l = *(*int64)(unsafe.Add(a, uint32((l2+7)&-8)))
	k7 = 48
	switch l1 - 30115 {
	case 0:
		goto l8
	case 1:
		goto l9
	case 2:
		goto ma
	case 3, 4, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29:
		h = k7
		goto f
	case 5:
		goto mb
	case 30:
		goto mc
	case 31:
		goto md
	default:
	}
	if l1 != 30270 {
		h = k7
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+512)) = l
	goto c
ma:
	if l < 0 {
		i = 43
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+752)) = l
	goto c
l9:
	if l < -1 {
		i = 43
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+480)) = l
	goto c
md:
	if l < 0 {
		i = 43
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+472)) = l
	w = l0 + 1216
	me = 32768
	if uint64(l) <= uint64(me) {
		goto me
	}
	dk = l
mf:
	df = l0 + 1056
	Fn22133(m, df)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(w))) = l
	*(*int64)(unsafe.Add(a, uint32(w)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = 1000000
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = dk
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = dk
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = l
	xS = *(*int64)(unsafe.Add(a, uint32(df)))
	*(*int64)(unsafe.Add(a, uint32(w)+56)) = xS
	xT = *(*int64)(unsafe.Add(a, uint32(df)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+64)) = xT
	v8 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+72)))
	v9 = v8 & 254
	*(*uint8)(unsafe.Add(a, uint32(w)+72)) = uint8(v9)
	goto c
mc:
	if l < 0 {
		i = 43
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+464)) = l
	v = l0 + 1112
	md = 32768
	if uint64(l) <= uint64(md) {
		goto mg
	}
	dj = l
mh:
	de = l0 + 1056
	Fn22133(m, de)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(v))) = l
	*(*int64)(unsafe.Add(a, uint32(v)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = 1000000
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = dj
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = dj
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = l
	xQ = *(*int64)(unsafe.Add(a, uint32(de)))
	*(*int64)(unsafe.Add(a, uint32(v)+56)) = xQ
	xR = *(*int64)(unsafe.Add(a, uint32(de)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+64)) = xR
	v6 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+72)))
	v7 = v6 & 254
	*(*uint8)(unsafe.Add(a, uint32(v)+72)) = uint8(v7)
	goto c
l8:
	if l < -1 {
		i = 43
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+448)) = l
	goto c
mb:
	if l < -1 {
		i = 43
		goto h
	}
	xP = *(*int64)(unsafe.Add(a, uint32(l0)+328))
	if l <= xP {
		goto bu
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	if k8 == 0 {
		goto bu
	}
	v4 = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[v4].(func(*base.Module, int32))(m, k8)
	a = m.M
	v5 = m.ExcPending
	if v5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+312)) = 0
bu:
	*(*int64)(unsafe.Add(a, uint32(l0)+328)) = l
	goto c
mg:
	dj = md
	goto mh
me:
	dk = me
	goto mf
bL:
	xu = *(*int32)(unsafe.Add(a, _consts[47]))
	xv = *(*int32)(unsafe.Add(a, uint32(xu)+8))
	if base.B2i32(xv&16384 != 0) == 0 {
		i = 4
		goto h
	}
	xw = *(*int32)(unsafe.Add(a, uint32(l0)+852))
	xx = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[xx].(func(*base.Module, int32))(m, xw)
	a = m.M
	xy = m.ExcPending
	if xy != 0 {
		goto a
	}
	lY = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+852)) = lY
	if d == lY {
		h = 0
		goto f
	}
	lZ = 43
	xz = *(*int32)(unsafe.Add(a, uint32(d)))
	if xz == 0 {
		h = lZ
		goto f
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(l3-8000001) < 4286967296 {
		h = lZ
		goto f
	}
	l4 = 12
	xA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if xA&1 != 0 {
		goto mi
	}
	l5 = l4
mj:
	xB = *(*int32)(unsafe.Add(a, _consts[53]))
	ae = m.T0[xB].(func(*base.Module, int32) int32)(m, l5)
	a = m.M
	xC = m.ExcPending
	if xC != 0 {
		goto a
	}
	if ae == 0 {
		i = 27
		goto h
	}
	xD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = xD
	x1 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(ae))) = x1
	xE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if xE&1 == 0 {
		goto bv
	}
	l6 = ae + 12
	*(*int32)(unsafe.Add(a, uint32(ae))) = l6
	l7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l7 == 0 {
		goto bv
	}
	xF = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, l6, xF, l7)
bv:
	*(*int32)(unsafe.Add(a, uint32(l0)+852)) = ae
	goto c
bN:
	xf = *(*int32)(unsafe.Add(a, _consts[47]))
	xg = *(*int32)(unsafe.Add(a, uint32(xf)+8))
	if base.B2i32(xg&64 != 0) == 0 {
		i = 4
		goto h
	}
	dh = 0
	xh = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	xi = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[xi].(func(*base.Module, int32))(m, xh)
	a = m.M
	xj = m.ExcPending
	if xj != 0 {
		goto a
	}
	lQ = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+856)) = lQ
	if d == lQ {
		goto mk
	}
	lR = 43
	xk = *(*int32)(unsafe.Add(a, uint32(d)))
	if xk == 0 {
		au = lR
		av = dh
		goto I
	}
	lS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(lS-8000001) < 4286967296 {
		au = lR
		av = dh
		goto I
	}
	lT = 12
	xl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if xl&1 != 0 {
		goto ml
	}
	lU = lT
mm:
	xm = *(*int32)(unsafe.Add(a, _consts[53]))
	ad = m.T0[xm].(func(*base.Module, int32) int32)(m, lU)
	a = m.M
	xn = m.ExcPending
	if xn != 0 {
		goto a
	}
	if ad == 0 {
		goto mn
	}
	xp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = xp
	x0 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(ad))) = x0
	xq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if xq&1 == 0 {
		goto bw
	}
	lW = ad + 12
	*(*int32)(unsafe.Add(a, uint32(ad))) = lW
	lX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if lX == 0 {
		goto bw
	}
	xr = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, lW, xr, lX)
bw:
	*(*int32)(unsafe.Add(a, uint32(l0)+856)) = ad
	au = 0
	av = 512
I:
	xs = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+612)))
	xt = xs&65023 | av
	*(*uint16)(unsafe.Add(a, uint32(l0)+612)) = uint16(xt)
	i = au
	goto h
bI:
	w5 = *(*int32)(unsafe.Add(a, uint32(l0)+848))
	w6 = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[w6].(func(*base.Module, int32))(m, w5)
	a = m.M
	w7 = m.ExcPending
	if w7 != 0 {
		goto a
	}
	lJ = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+848)) = lJ
	if d == lJ {
		h = 0
		goto f
	}
	lK = 43
	w8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if w8 == 0 {
		h = lK
		goto f
	}
	lL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(lL-8000001) < 4286967296 {
		h = lK
		goto f
	}
	lM = 12
	w9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if w9&1 != 0 {
		goto mo
	}
	lN = lM
mp:
	xa = *(*int32)(unsafe.Add(a, _consts[53]))
	ac = m.T0[xa].(func(*base.Module, int32) int32)(m, lN)
	a = m.M
	xb = m.ExcPending
	if xb != 0 {
		goto a
	}
	if ac == 0 {
		i = 27
		goto h
	}
	xc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = xc
	xZ = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(ac))) = xZ
	xd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if xd&1 == 0 {
		goto bx
	}
	lO = ac + 12
	*(*int32)(unsafe.Add(a, uint32(ac))) = lO
	lP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if lP == 0 {
		goto bx
	}
	xe = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, lO, xe, lP)
bx:
	*(*int32)(unsafe.Add(a, uint32(l0)+848)) = ac
	goto c
bM:
	wT = *(*int32)(unsafe.Add(a, _consts[47]))
	wU = *(*int32)(unsafe.Add(a, uint32(wT)+8))
	if base.B2i32(wU&16384 != 0) == 0 {
		i = 4
		goto h
	}
	wV = *(*int32)(unsafe.Add(a, uint32(l0)+868))
	wW = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[wW].(func(*base.Module, int32))(m, wV)
	a = m.M
	wX = m.ExcPending
	if wX != 0 {
		goto a
	}
	lC = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+868)) = lC
	if d == lC {
		h = 0
		goto f
	}
	lD = 43
	wY = *(*int32)(unsafe.Add(a, uint32(d)))
	if wY == 0 {
		h = lD
		goto f
	}
	lE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(lE-8000001) < 4286967296 {
		h = lD
		goto f
	}
	lF = 12
	wZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if wZ&1 != 0 {
		goto mq
	}
	lG = lF
mr:
	w0 = *(*int32)(unsafe.Add(a, _consts[53]))
	ab = m.T0[w0].(func(*base.Module, int32) int32)(m, lG)
	a = m.M
	w1 = m.ExcPending
	if w1 != 0 {
		goto a
	}
	if ab == 0 {
		i = 27
		goto h
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = w2
	xY = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(ab))) = xY
	w3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if w3&1 == 0 {
		goto by
	}
	lH = ab + 12
	*(*int32)(unsafe.Add(a, uint32(ab))) = lH
	lI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if lI == 0 {
		goto by
	}
	w4 = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, lH, w4, lI)
by:
	*(*int32)(unsafe.Add(a, uint32(l0)+868)) = ab
	goto c
bO:
	wE = *(*int32)(unsafe.Add(a, _consts[47]))
	wF = *(*int32)(unsafe.Add(a, uint32(wE)+8))
	if base.B2i32(wF&64 != 0) == 0 {
		i = 4
		goto h
	}
	dg = 0
	wG = *(*int32)(unsafe.Add(a, uint32(l0)+872))
	wH = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[wH].(func(*base.Module, int32))(m, wG)
	a = m.M
	wI = m.ExcPending
	if wI != 0 {
		goto a
	}
	lu = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+872)) = lu
	if d == lu {
		goto ms
	}
	lv = 43
	wJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if wJ == 0 {
		as = lv
		at = dg
		goto J
	}
	lw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(lw-8000001) < 4286967296 {
		as = lv
		at = dg
		goto J
	}
	lx = 12
	wK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if wK&1 != 0 {
		goto mt
	}
	ly = lx
mu:
	wL = *(*int32)(unsafe.Add(a, _consts[53]))
	aa = m.T0[wL].(func(*base.Module, int32) int32)(m, ly)
	a = m.M
	wM = m.ExcPending
	if wM != 0 {
		goto a
	}
	if aa == 0 {
		goto mv
	}
	wO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = wO
	xX = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(aa))) = xX
	wP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if wP&1 == 0 {
		goto bz
	}
	lA = aa + 12
	*(*int32)(unsafe.Add(a, uint32(aa))) = lA
	lB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if lB == 0 {
		goto bz
	}
	wQ = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, lA, wQ, lB)
bz:
	*(*int32)(unsafe.Add(a, uint32(l0)+872)) = aa
	as = 0
	at = 512
J:
	wR = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+708)))
	wS = wR&65023 | at
	*(*uint16)(unsafe.Add(a, uint32(l0)+708)) = uint16(wS)
	i = as
	goto h
bK:
	wu = *(*int32)(unsafe.Add(a, uint32(l0)+864))
	wv = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[wv].(func(*base.Module, int32))(m, wu)
	a = m.M
	ww = m.ExcPending
	if ww != 0 {
		goto a
	}
	ln = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+864)) = ln
	if d == ln {
		h = 0
		goto f
	}
	lo = 43
	wx = *(*int32)(unsafe.Add(a, uint32(d)))
	if wx == 0 {
		h = lo
		goto f
	}
	lp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(lp-8000001) < 4286967296 {
		h = lo
		goto f
	}
	lq = 12
	wy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if wy&1 != 0 {
		goto mw
	}
	lr = lq
mx:
	wz = *(*int32)(unsafe.Add(a, _consts[53]))
	Z = m.T0[wz].(func(*base.Module, int32) int32)(m, lr)
	a = m.M
	wA = m.ExcPending
	if wA != 0 {
		goto a
	}
	if Z == 0 {
		i = 27
		goto h
	}
	wB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = wB
	xW = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = xW
	wC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if wC&1 == 0 {
		goto bA
	}
	ls = Z + 12
	*(*int32)(unsafe.Add(a, uint32(Z))) = ls
	lt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if lt == 0 {
		goto bA
	}
	wD = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, ls, wD, lt)
bA:
	*(*int32)(unsafe.Add(a, uint32(l0)+864)) = Z
	goto c
bJ:
	wk = *(*int32)(unsafe.Add(a, uint32(l0)+860))
	wl = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[wl].(func(*base.Module, int32))(m, wk)
	a = m.M
	wm = m.ExcPending
	if wm != 0 {
		goto a
	}
	lg = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+860)) = lg
	if d == lg {
		h = 0
		goto f
	}
	lh = 43
	wn = *(*int32)(unsafe.Add(a, uint32(d)))
	if wn == 0 {
		h = lh
		goto f
	}
	li = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(li-8000001) < 4286967296 {
		h = lh
		goto f
	}
	lj = 12
	wo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if wo&1 != 0 {
		goto my
	}
	lk = lj
mz:
	wp = *(*int32)(unsafe.Add(a, _consts[53]))
	Y = m.T0[wp].(func(*base.Module, int32) int32)(m, lk)
	a = m.M
	wq = m.ExcPending
	if wq != 0 {
		goto a
	}
	if Y == 0 {
		i = 27
		goto h
	}
	wr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = wr
	xV = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = xV
	ws = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ws&1 == 0 {
		goto bB
	}
	ll = Y + 12
	*(*int32)(unsafe.Add(a, uint32(Y))) = ll
	lm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if lm == 0 {
		goto bB
	}
	wt = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, ll, wt, lm)
bB:
	*(*int32)(unsafe.Add(a, uint32(l0)+860)) = Y
	goto c
bH:
	wa = *(*int32)(unsafe.Add(a, uint32(l0)+844))
	wb = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[wb].(func(*base.Module, int32))(m, wa)
	a = m.M
	wc = m.ExcPending
	if wc != 0 {
		goto a
	}
	k9 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+844)) = k9
	if d == k9 {
		h = 0
		goto f
	}
	la = 43
	wd = *(*int32)(unsafe.Add(a, uint32(d)))
	if wd == 0 {
		h = la
		goto f
	}
	lb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(lb-8000001) < 4286967296 {
		h = la
		goto f
	}
	lc = 12
	we = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if we&1 != 0 {
		goto mA
	}
	ld = lc
mB:
	wf = *(*int32)(unsafe.Add(a, _consts[53]))
	X = m.T0[wf].(func(*base.Module, int32) int32)(m, ld)
	a = m.M
	wg = m.ExcPending
	if wg != 0 {
		goto a
	}
	if X == 0 {
		i = 27
		goto h
	}
	wh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = wh
	xU = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(X))) = xU
	wi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if wi&1 == 0 {
		goto bC
	}
	le = X + 12
	*(*int32)(unsafe.Add(a, uint32(X))) = le
	lf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if lf == 0 {
		goto bC
	}
	wj = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, le, wj, lf)
bC:
	*(*int32)(unsafe.Add(a, uint32(l0)+844)) = X
	goto c
mA:
	ld = lb + lc
	goto mB
my:
	lk = li + lj
	goto mz
mw:
	lr = lp + lq
	goto mx
ms:
	as = 0
	at = dg
	goto J
mt:
	ly = lw + lx
	goto mu
mv:
	wN = *(*int32)(unsafe.Add(a, uint32(l0)+872))
	if wN != 0 {
		goto mC
	}
	lz = 0
mD:
	as = 27
	at = lz
	goto J
mC:
	lz = 512
	goto mD
mq:
	lG = lE + lF
	goto mr
mo:
	lN = lL + lM
	goto mp
mk:
	au = 0
	av = dh
	goto I
ml:
	lU = lS + lT
	goto mm
mn:
	xo = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	if xo != 0 {
		goto mE
	}
	lV = 0
mF:
	au = 27
	av = lV
	goto I
mE:
	lV = 512
	goto mF
mi:
	l5 = l3 + l4
	goto mj
}
func Fn25089(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, l, g, h, c, n, e, o, p, q, r, s, t, u, v int32
	var w, x, y, d, z, i, j, f, A, B, C, D, E, F, G, H int32
	_ = u
	k = m.G0
	b = k - 80
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	g = int32(*(*int16)(unsafe.Add(a, uint32(l0)+72)))
	if g < 0 {
		goto e
	}
	h = g >> 5
f:
	if h == 0 {
		goto g
	}
	x = Fn25308(m, l0+68, l0+4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = x
h:
	if d == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	i = int32(*(*int16)(unsafe.Add(a, uint32(l0)+136)))
	if i < 0 {
		goto i
	}
	j = i >> 5
j:
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	f = Fn25405(m, 152)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	B = Fn26607(m, f, l0+132, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if D <= 0 {
		goto c
	}
	E = Fn26540(m, B)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn24872(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return d
e:
	h = l
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23943264
	c = b + 16
	n = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	e = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if e == 0 {
		goto k
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(e+16))))
	if p != 0 {
		goto l
	}
	r = 264
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 9
d:
	s = Fn25308(m, c, l0+4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn26647(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	d = s
	goto h
k:
	o = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(o)
	goto d
l:
	q = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(q)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto d
a:
	return 0
i:
	j = z
	goto j
c:
	Fn25296(m, d, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ac, c, n, x, ad, ae, af, o, y, ag, b, ah, p, ai, e, z int32
	var A, B, aj, ak, al, am, an, ao, ap, f, q, C, d, g, h, aq int32
	var D, E, ar, F, i, G, H, r, I, J, K, L, s, N, O, P int32
	var as, Q, t, R, j, k, at, S, T, au, U, l, V, W, u, X int32
	var Y, Z, aa, v, ab, av, w int32
	_ = ak
	ac = m.G0
	c = ac - 80
	m.G0 = c
	n = l0 + 4
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if x&1 != 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = base.I32_extend16_s(x)
	if o < 0 {
		goto g
	}
	y = o >> 5
h:
	if y == 0 {
		goto c
	}
	ag = o & 30
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(ag)
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 23944300
	b = c + 16
	ah = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	p = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if p == 0 {
		goto i
	}
	e = Fn26892(m, p)
	a = m.M
	z = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if e <= 1023 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	A = z | -32
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 1
l:
	B = Fn25192(m, l0, l1, l2, l3, n, b, 0, l4)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
	ak = Fn26647(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if an <= 0 {
		w = B
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if ao == ap {
		w = B
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = l2
	q = 0
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = q
	C = l2 - 15
	if q < C {
		goto m
	}
	d = q
n:
	g = l2 - d
	h = f + 72
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if D&2 != 0 {
		goto o
	}
	E = aq
p:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = base.I32_extend16_s(D)
	if F < 0 {
		goto q
	}
	i = F >> 5
r:
	if d < i {
		goto s
	}
	G = i
t:
	H = 0
	if H <= d {
		goto u
	}
	r = H
v:
	I = E + r<<1
	if h == I {
		goto a
	}
	J = i - r
	if g < J {
		goto w
	}
	K = J
x:
	L = 0
	if L <= g {
		goto y
	}
	s = L
z:
	if s <= 0 {
		goto a
	}
	N = s << 1
	if N == 0 {
		goto a
	}
	base.MemoryCopy(m, h, I, N)
a:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	O = 0
	*(*uint16)(unsafe.Add(a, uint32(h+g<<1))) = uint16(O)
	P = l2 + 15
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if Q < O {
		goto A
	}
	t = Q >> 5
B:
	if P < t {
		goto C
	}
	R = t
D:
	j = R - l2
	k = f + 104
	at = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if S&2 != 0 {
		goto E
	}
	T = at
F:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = base.I32_extend16_s(S)
	if U < 0 {
		goto G
	}
	l = U >> 5
H:
	if l2 < l {
		goto I
	}
	V = l
J:
	W = 0
	if W <= l2 {
		goto K
	}
	u = W
L:
	X = T + u<<1
	if k == X {
		goto b
	}
	Y = l - u
	if j < Y {
		goto M
	}
	Z = Y
N:
	aa = 0
	if aa <= j {
		goto O
	}
	v = aa
P:
	if v <= 0 {
		goto b
	}
	ab = v << 1
	if ab == 0 {
		goto b
	}
	base.MemoryCopy(m, k, X, ab)
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65545
	av = 0
	*(*uint16)(unsafe.Add(a, uint32(k+j<<1))) = uint16(av)
	w = l2
e:
	m.G0 = c + 80
	return w
f:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if ad&1 != 0 {
		goto Q
	}
R:
	goto c
Q:
	ae = 2
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(ae)
	goto R
g:
	y = af
	goto h
i:
	ai = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ai)
	goto l
j:
	A = z&31 | e<<5
	goto k
d:
	return 0
m:
	d = C
	goto n
o:
	E = l1 + 6
	goto p
q:
	i = ar
	goto r
s:
	G = d
	goto t
u:
	r = G
	goto v
w:
	K = g
	goto x
y:
	s = K
	goto z
A:
	t = as
	goto B
C:
	R = P
	goto D
E:
	T = l1 + 6
	goto F
G:
	l = au
	goto H
I:
	V = l2
	goto J
K:
	u = V
	goto L
M:
	Z = j
	goto N
O:
	v = Z
	goto P
}
func Fn25192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var mb, b, mc, md, eZ, e0, e1, o, p, e2, cK, ar, as, d, e, f int32
	var g, me, cL, e3, mf, e4, mg, z, h, cM, mh, cN, e5, U, e6, e7 int32
	var e8, cO, e9, fa, mi, fb, fc, fd, fe, L, ff, at, mj, fg, mk, cP int32
	var fh, V, A, ml, au, cQ, W, av, aw, mm, fi, fj, mn, fk, ax, fl int32
	var fm, cR, fn, fo, fp, fq, cS, fr, fs, mo, ft, cT, fu, ay, az, mp int32
	var fv, fw, mq, fx, aA, fy, fz, cU, fA, fB, fC, fD, cV, fE, mr, ms int32
	var aB, cW, X, aC, aD, mt, fF, fG, mu, fH, aE, fI, fJ, cX, fK, fL int32
	var fM, fN, cY, fO, fP, mv, fQ, cZ, fR, aF, aG, mw, fS, fT, mx, fU int32
	var aH, fV, fW, c0, fX, fY, fZ, f0, c1, f1, my, mz, f2, N, Y, mA int32
	var aI, B, f3, mB, f4, mC, f5, mD, aJ, mE, f6, mF, f7, Z, f8, mG int32
	var v, f9, mH, mI, C, mJ, mK, mL, c2, mM, O, c3, mN, mO, mP, c4 int32
	var ga, mQ, mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0, gb, m1, m2, m3 int32
	var aa, m4, m5, m6, aK, c5, ab, aL, aM, m7, gc, gd, m8, ge, aN, gf int32
	var gg, c6, gh, gi, gj, gk, c7, gl, gm, m9, gn, c8, gp, aO, aP, na int32
	var gq, gr, nb, gs, aQ, gt, gu, c9, gv, gw, gx, gy, da, gz, nc, nd int32
	var ne, aR, db, ac, aS, aT, nf, gA, gB, ng, gC, aU, gD, gE, dc, gF int32
	var gG, gH, gI, dd, gJ, gK, nh, gL, de, gM, aV, aW, ni, gN, gO, nj int32
	var gP, aX, gQ, gR, df, gS, gT, gU, gV, dg, gW, nk, aY, nl, aZ, nm int32
	var a0, a1, gX, gY, gZ, dh, nn, g0, g1, no, g2, di, np, g3, nq, nr int32
	var ns, a2, nt, a3, a4, g4, g5, g6, dj, nu, g7, g8, nv, g9, dk, nw int32
	var nx, ny, dl, ha, hb, dm, nz, hc, dn, hd, he, ad, hf, do, nA, hg int32
	var dp, nB, hh, a5, hi, hj, dq, hk, nC, dr, hl, hm, hn, ds, ho, a6 int32
	var nD, hp, hq, a7, a8, nE, nF, nG, nH, nI, nJ, hr, P, a9, hs, ht int32
	var nK, nL, nM, dt, hu, nN, nO, nP, nQ, nR, hv, nS, hw, hx, nT, nU int32
	var ba, nV, du, ae, nW, hy, nX, hz, hA, af, dv, nY, hB, dw, nZ, hC int32
	var bb, hD, hE, dx, hF, n0, dy, hG, hH, hI, dz, hJ, bc, n1, hK, hL int32
	var bd, dA, be, n2, bf, bg, hM, hN, hO, dB, n3, hP, hQ, n4, hR, dC int32
	var n5, n6, dD, Q, hS, n7, n8, n9, dE, dF, oa, hT, hU, hV, bh, ob int32
	var bi, bj, hW, hX, hY, dG, oc, hZ, h0, od, h1, dH, oe, R, of, og int32
	var oh, dI, ag, bk, bl, oi, h2, h3, oj, h4, bm, h5, h6, dJ, h7, h8 int32
	var h9, ia, dK, ib, ic, ok, id, dL, ie, bn, bo, ol, ig, ih, om, ii int32
	var bp, ij, ik, dM, il, im, in, io, dN, ip, on, dO, oo, iq, bq, op int32
	var ir, dP, oq, is, br, dQ, it, iu, or, bs, iv, iw, ix, bt, os, iy int32
	var bu, ot, iz, iA, ah, iB, bv, dR, ai, bw, bx, ou, iC, iD, ov, iE int32
	var by, iF, iG, dS, iH, iI, iJ, iK, dT, iL, iM, ow, iN, dU, iO, bz int32
	var bA, ox, iP, iQ, oy, iR, bB, iS, iT, dV, iU, iV, iW, iX, dW, iY int32
	var oz, oA, oB, iZ, i0, oC, oD, bC, oE, bD, bE, i1, i2, i3, dX, oF int32
	var i4, i5, oG, i6, dY, oH, oI, i7, D, oJ, q, oK, dZ, oL, bF, i8 int32
	var i9, oM, oN, oO, oP, oQ, ja, oR, oS, bG, oT, bH, bI, jb, jc, jd int32
	var d0, oU, je, jf, oV, jg, d1, oW, E, oX, jh, ji, oY, oZ, bJ, o0 int32
	var o1, bK, o2, bL, bM, jj, jk, jl, d2, o3, jm, jn, o4, jo, d3, o5 int32
	var o6, o7, o8, aj, bN, o9, pa, pb, pc, pd, pe, pf, bO, d4, pg, ph int32
	var pi, d5, d6, bP, d7, pj, pk, pl, d8, pm, pn, po, ak, pp, jp, pq int32
	var pr, ps, pt, pu, pv, pw, d9, px, py, ea, jq, pz, jr, pA, n, pB int32
	var js, pC, pD, pE, bQ, jt, ju, jv, al, jw, jx, eb, pF, S, ec, pG int32
	var jy, jz, pH, jA, pI, bR, bS, pJ, bT, bU, jB, jC, jD, ed, pK, jE int32
	var jF, pL, jG, ee, pM, pN, pO, pP, pQ, pR, pS, pT, jH, pU, pV, pW int32
	var pX, jI, jJ, pY, pZ, jK, F, p0, bV, p1, jL, bW, p2, p3, jM, jN int32
	var p4, p5, jO, p6, jP, jQ, p7, p8, jR, p9, jS, jT, qa, qb, jU, qc int32
	var jV, jW, qd, qe, r, qf, G, jX, jY, qg, ef, qh, s, qi, eg, qj int32
	var bX, jZ, j0, H, qk, ql, qm, qn, eh, qo, ei, qp, T, ej, qq, qr int32
	var qs, ek, j1, qt, qu, qv, qw, qx, qy, qz, qA, qB, qC, qD, j2, qE int32
	var qF, qG, qH, qI, qJ, am, an, qK, qL, j3, bY, j4, j5, bZ, qM, b0 int32
	var b1, j6, j7, j8, el, qN, j9, ka, qO, kb, em, qP, qQ, b2, qR, b3 int32
	var b4, kc, kd, ke, en, qS, kf, kg, qT, kh, eo, qU, qV, ki, kj, qW int32
	var b5, qX, b6, b7, kk, kl, km, ep, qY, kn, ko, qZ, kp, eq, q0, q1 int32
	var kq, kr, q2, b8, q3, b9, ca, ks, kt, ku, er, q4, kv, kw, q5, kx int32
	var es, q6, q7, ky, kz, cb, q8, kA, kB, cc, q9, cd, ce, kC, kD, kE int32
	var et, ra, kF, kG, rb, kH, eu, rc, rd, re, kI, kJ, rf, cf, rg, cg int32
	var ch, kK, kL, kM, ev, rh, kN, kO, ri, kP, ew, rj, kQ, rk, kR, kS int32
	var rl, kT, kU, ci, rm, cj, ck, kV, kW, kX, ex, rn, kY, kZ, ro, k0 int32
	var ey, rp, cl, rq, cm, cn, k1, k2, k3, ez, rr, k4, k5, rs, k6, eA int32
	var rt, ru, rv, rw, rx, ry, k7, k8, rz, rA, co, rB, cp, cq, k9, la int32
	var lb, eB, rC, lc, ld, rD, le, eC, rE, ao, lf, I, rF, rG, eD, rH int32
	var rI, lg, lh, eE, eF, w, rJ, rK, cr, rL, cs, ct, li, lj, lk, eG int32
	var rM, ll, lm, rN, ln, eH, rO, rP, rQ, rR, rS, cu, rT, cv, cw, lo int32
	var lp, lq, eI, rU, lr, ls, rV, lt, eJ, rW, rX, rY, rZ, ap, r0, lu int32
	var r1, r2, r3, r4, r5, r6, r7, r8, eK, r9, x, sa, eL, sb, sc, sd int32
	var se, sf, sg, sh, si, sj, sk, sl, sm, J, eM, lv, lw, eN, sn, cx int32
	var cy, so, lx, sp, ly, cz, sq, eO, eP, sr, lz, ss, eQ, st, lA, lB int32
	var lC, lD, su, sv, sw, sx, sy, sz, sA, sB, sC, lE, sD, t, sE, eR int32
	var sF, cA, lF, lG, sG, sH, sI, sJ, sK, sL, K, sM, lH, lI, sN, sO int32
	var sP, y, sQ, u, sR, sS, sT, sU, sV, sW, sX, sY, cB, sZ, cC, cD int32
	var lJ, lK, lL, eS, s0, lM, lN, s1, lO, eT, s2, s3, s4, s5, s6, cE int32
	var s7, cF, cG, lP, lQ, lR, eU, s8, lS, lT, s9, lU, eV, ta, tb, tc int32
	var aq, td, lV, te, tf, tg, th, ti, tj, tk, tl, tm, i, j, k, l int32
	var eW, cH, tn, cI, cJ, lW, lX, lY, eX, to, lZ, l8, tp, l9, eY, tq int32
	var c, tr, ts int32
	var ma int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mK, m4, nx, nG, nT, oO, pv, pQ, p4, p7, qa, qd, ql, qK, ru, rx
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = r6, sc, se, sg, si, sk, sv, sx, sz, sI, sV, tb, tj, tl, tr
	mb = m.G0
	b = mb - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 23988876
	mc = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+144)) = uint16(mc)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 24307284
	if l3 <= l2 {
		goto ag
	}
	md = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	eZ = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if eZ < 0 {
		goto ah
	}
	e0 = eZ >> 5
ai:
	e1 = 15
	o = l2 + e1
	p = l2 - e1
	e2 = 6
	cK = l1 + e2
	ar = -1
	as = l2
	d = ar
	e = ar
	f = ar
	g = ar
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = as + 1
	me = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cL = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if cL < 0 {
		goto ak
	}
	e3 = cL >> 5
al:
	if uint32(as) < uint32(e3) {
		goto am
	}
	z = 65535
an:
	h = z & 65535
	cM = 0
	if h < cM {
		cN = cM
		goto E
	}
	if uint32(h) <= 255 {
		goto ao
	}
	if 27 < uint32(h-8206) {
		cN = cM
		goto E
	}
	cN = base.B2i32(uint32(h-8232) < 4294967272)
E:
	e5 = cN
ap:
	if e5 != 0 {
		i = d
		j = e
		k = f
		l = g
		goto c
	}
	U = 23944304
	if h&63488 != 55296 {
		goto aq
	}
	fa = int32(*(*uint16)(unsafe.Add(a, _consts[60])))
	if fa == 0 {
		goto ar
	}
	mi = 23944306
	if h == fa {
		goto as
	}
	fc = int32(*(*uint16)(unsafe.Add(a, _consts[61])))
	if fc != 0 {
		fd = fc
		goto F
	}
	A = 0
d:
	if A != 0 {
		goto at
	}
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+89)))
	if ms != 0 {
		goto au
	}
	mz = *(*int32)(unsafe.Add(a, uint32(b)+216))
	f2 = 1
	N = mz - f2
	Y = N + f2
	mA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aI = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aI < 0 {
		goto av
	}
	B = aI >> 5
aw:
	if B <= Y {
		goto G
	}
	if uint32(B) <= uint32(N) {
		goto G
	}
	f3 = 1
	mB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aI&2 != 0 {
		goto ax
	}
	f4 = mB
ay:
	mC = int32(*(*uint16)(unsafe.Add(a, uint32(N<<(uint(f3)%32)+f4))))
	if mC == 91 {
		Z = f3
		goto f
	}
G:
	if B < N+5 {
		goto g
	}
	if uint32(B) <= uint32(N) {
		goto g
	}
	f5 = 0
	mD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aI&2 != 0 {
		goto az
	}
	aJ = mD
aA:
	mE = int32(*(*uint16)(unsafe.Add(a, uint32(aJ+N<<1))))
	switch mE - 91 {
	case 0:
		goto aB
	case 1:
		goto aC
	default:
		Z = f5
	}
f:
	f8 = Z
aD:
	if f8 != 0 {
		goto aE
	}
	if h != 39 {
		goto aF
	}
	dl = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	ha = dl >> 5
	hb = 39
	dm = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dm < 0 {
		goto aG
	}
	hc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dl < 0 {
		goto aH
	}
	dn = ha
aI:
	if dm < dn {
		goto aJ
	}
	hd = dn
aK:
	he = hc
	ad = hd
aL:
	if dl < 0 {
		goto aM
	}
	hf = ha
aN:
	do = hf - ad
	nA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	hg = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if hg&2 != 0 {
		goto aO
	}
	dp = nA
aP:
	nB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hh = base.I32_extend16_s(hg)
	if hh < 0 {
		goto aQ
	}
	a5 = hh >> 5
aR:
	if ad < a5 {
		goto aS
	}
	hi = a5
aT:
	hj = 0
	if hj <= ad {
		goto aU
	}
	dq = hj
aV:
	hk = 0
	nC = m.G0
	dr = nC - 16
	m.G0 = dr
	*(*uint16)(unsafe.Add(a, uint32(dr)+14)) = uint16(hb)
	hl = a5 - dq
	if do < hl {
		goto aW
	}
	hm = hl
aX:
	hn = 0
	if hn <= do {
		goto aY
	}
	ds = hn
aZ:
	if ds <= 0 {
		a7 = hk
		goto H
	}
	ho = ds << 1
	a6 = dp + dq<<1
a0:
	nD = int32(*(*uint16)(unsafe.Add(a, uint32(a6))))
	if hb == nD {
		goto a1
	}
	hp = 2
	hq = ho - hp
	if hq != 0 {
		ho = hq
		a6 = a6 + hp
		goto a0
	}
	a7 = hk
H:
	m.G0 = dr + 16
	if a7 != 0 {
		goto a2
	}
	a8 = -1
a3:
	nE = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if a8 == nE {
		goto a4
	}
	if 0 <= a8 {
		goto a5
	}
a6:
	be = 0
	n2 = m.G0
	bf = n2 - 16
	m.G0 = bf
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(bg)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(bg)+64)) = be
	hM = 15
	hN = Fn26476(m, l2-hM, be)
	a = m.M
	hO = l2 - hN
	dB = bg + 72
	Fn26668(m, l1, hN, hO, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = dB
	*(*uint16)(unsafe.Add(a, uint32(dB+hO<<1))) = uint16(be)
	n3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hP = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if hP < be {
		goto a7
	}
	hQ = hP >> 5
a8:
	n4 = Fn26477(m, l2+hM, hQ)
	a = m.M
	hR = n4 - l2
	dC = bg + 104
	Fn26668(m, l1, l2, hR, dC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = dC
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65556
	n5 = 0
	*(*uint16)(unsafe.Add(a, uint32(dC+hR<<1))) = uint16(n5)
	m.G0 = bf + 16
	c = l2
b:
	tr = Fn26647(m, b+140)
	a = m.M
	ts = m.ExcPending
	if ts != 0 {
		goto a
	}
	m.G0 = b + 224
	return c
ag:
	c = l2
	goto b
ah:
	e0 = md
	goto ai
a9:
	cH = 0
	tn = m.G0
	cI = tn - 16
	m.G0 = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(cJ)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(cJ)+64)) = cH
	lW = 15
	lX = Fn26476(m, l2-lW, cH)
	a = m.M
	lY = l2 - lX
	eX = cJ + 72
	Fn26668(m, l1, lX, lY, eX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cI)+12)) = eX
	*(*uint16)(unsafe.Add(a, uint32(eX+lY<<1))) = uint16(cH)
	to = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	lZ = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if lZ < cH {
		goto ba
	}
	l8 = lZ >> 5
bb:
	tp = Fn26477(m, l2+lW, l8)
	a = m.M
	l9 = tp - l2
	eY = cJ + 104
	Fn26668(m, l1, l2, l9, eY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cI)+8)) = eY
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65570
	tq = 0
	*(*uint16)(unsafe.Add(a, uint32(eY+l9<<1))) = uint16(tq)
	m.G0 = cI + 16
	c = l2
	goto b
ak:
	e3 = me
	goto al
am:
	mf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cL&2 != 0 {
		goto bc
	}
	e4 = mf
bd:
	mg = int32(*(*uint16)(unsafe.Add(a, uint32(as<<1+e4))))
	z = mg
	goto an
bc:
	e4 = cK
	goto bd
m:
	goto a9
c:
	eW = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if eW < l3 {
		as = eW
		d = i
		e = j
		f = k
		g = l
		goto aj
	}
	c = eW
	goto b
ao:
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[62]))))
	e5 = int32(uint32(mh)>>2) & 1
	goto ap
e:
	A = V
	goto d
aq:
	e6 = int32(*(*uint16)(unsafe.Add(a, _consts[60])))
	if e6 == h {
		V = U
		goto e
	}
	e7 = U
	e8 = e6
be:
	if e8 == 0 {
		goto bf
	}
	cO = e7 + 2
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(cO))))
	if e9 != h {
		e7 = cO
		e8 = e9
		goto be
	}
	V = cO
	goto e
bf:
	A = 0
	goto d
ar:
	A = 0
	goto d
F:
	fe = h & 56320
	L = U
	ff = fd
	at = mi
bg:
	if h != ff {
		goto I
	}
	if base.B2i32(fe == 55296) == 0 {
		goto bh
	}
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(L+4))))
	if fg&64512 == 56320 {
		cP = fg
		goto J
	}
	V = L + 2
	goto e
as:
	if h&56320 != 55296 {
		V = U
		goto e
	}
	fb = int32(*(*uint16)(unsafe.Add(a, _consts[61])))
	if fb&64512 != 56320 {
		V = U
		goto e
	}
	fd = fb
	goto F
bi:
	A = 0
	goto d
J:
	fh = 2
	if cP != 0 {
		L = L + fh
		ff = cP
		at = at + fh
		goto bg
	}
	goto bi
I:
	mk = int32(*(*uint16)(unsafe.Add(a, uint32(L+4))))
	cP = mk
	goto J
bh:
	if fe != 56320 {
		goto bj
	}
	mj = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if mj&64512 == 55296 {
		goto I
	}
	A = at
	goto d
bj:
	A = at
	goto d
at:
	if l6 == 0 {
		goto bk
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(au)+68)) = l2
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(au)+64)) = cQ
	if cQ < p {
		goto bl
	}
	W = cQ
bm:
	av = l2 - W
	aw = au + 72
	mm = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if fi&2 != 0 {
		goto bn
	}
	fj = mm
bo:
	mn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fk = base.I32_extend16_s(fi)
	if fk < 0 {
		goto bp
	}
	ax = fk >> 5
bq:
	if W < ax {
		goto br
	}
	fl = ax
bs:
	fm = 0
	if fm <= W {
		goto bt
	}
	cR = fm
bu:
	fn = fj + cR<<1
	if aw == fn {
		goto n
	}
	fo = ax - cR
	if av < fo {
		goto bv
	}
	fp = fo
bw:
	fq = 0
	if fq <= av {
		goto bx
	}
	cS = fq
by:
	if cS <= 0 {
		goto n
	}
	fr = cS << 1
	if fr == 0 {
		goto n
	}
	base.MemoryCopy(m, aw, fn, fr)
n:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	fs = 0
	*(*uint16)(unsafe.Add(a, uint32(aw+av<<1))) = uint16(fs)
	mo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ft = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if ft < fs {
		goto bz
	}
	cT = ft >> 5
bA:
	if o < cT {
		goto bB
	}
	fu = cT
bC:
	ay = fu - l2
	az = au + 104
	mp = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if fv&2 != 0 {
		goto bD
	}
	fw = mp
bE:
	mq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fx = base.I32_extend16_s(fv)
	if fx < 0 {
		goto bF
	}
	aA = fx >> 5
bG:
	if l2 < aA {
		goto bH
	}
	fy = aA
bI:
	fz = 0
	if fz <= l2 {
		goto bJ
	}
	cU = fz
bK:
	fA = fw + cU<<1
	if az == fA {
		goto o
	}
	fB = aA - cU
	if ay < fB {
		goto bL
	}
	fC = fB
bM:
	fD = 0
	if fD <= ay {
		goto bN
	}
	cV = fD
bO:
	if cV <= 0 {
		goto o
	}
	fE = cV << 1
	if fE == 0 {
		goto o
	}
	base.MemoryCopy(m, az, fA, fE)
o:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = az
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65563
	mr = 0
	*(*uint16)(unsafe.Add(a, uint32(az+ay<<1))) = uint16(mr)
	c = l2
	goto b
bk:
	ml = *(*int32)(unsafe.Add(a, uint32(b)+216))
	c = ml
	goto b
bl:
	W = p
	goto bm
bn:
	fj = l1 + 6
	goto bo
bp:
	ax = mn
	goto bq
br:
	fl = W
	goto bs
bt:
	cR = fl
	goto bu
bv:
	fp = av
	goto bw
bx:
	cS = fp
	goto by
bz:
	cT = mo
	goto bA
bB:
	fu = o
	goto bC
bD:
	fw = l1 + 6
	goto bE
bF:
	aA = mq
	goto bG
bH:
	fy = l2
	goto bI
bJ:
	cU = fy
	goto bK
bL:
	fC = ay
	goto bM
bN:
	cV = fC
	goto bO
au:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(aB)+68)) = l2
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(aB)+64)) = cW
	if cW < p {
		goto bP
	}
	X = cW
bQ:
	aC = l2 - X
	aD = aB + 72
	mt = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if fF&2 != 0 {
		goto bR
	}
	fG = mt
bS:
	mu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fH = base.I32_extend16_s(fF)
	if fH < 0 {
		goto bT
	}
	aE = fH >> 5
bU:
	if X < aE {
		goto bV
	}
	fI = aE
bW:
	fJ = 0
	if fJ <= X {
		goto bX
	}
	cX = fJ
bY:
	fK = fG + cX<<1
	if aD == fK {
		goto p
	}
	fL = aE - cX
	if aC < fL {
		goto bZ
	}
	fM = fL
b0:
	fN = 0
	if fN <= aC {
		goto b1
	}
	cY = fN
b2:
	if cY <= 0 {
		goto p
	}
	fO = cY << 1
	if fO == 0 {
		goto p
	}
	base.MemoryCopy(m, aD, fK, fO)
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	fP = 0
	*(*uint16)(unsafe.Add(a, uint32(aD+aC<<1))) = uint16(fP)
	mv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fQ = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if fQ < fP {
		goto b3
	}
	cZ = fQ >> 5
b4:
	if o < cZ {
		goto b5
	}
	fR = cZ
b6:
	aF = fR - l2
	aG = aB + 104
	mw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if fS&2 != 0 {
		goto b7
	}
	fT = mw
b8:
	mx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fU = base.I32_extend16_s(fS)
	if fU < 0 {
		goto b9
	}
	aH = fU >> 5
ca:
	if l2 < aH {
		goto cb
	}
	fV = aH
cc:
	fW = 0
	if fW <= l2 {
		goto cd
	}
	c0 = fW
ce:
	fX = fT + c0<<1
	if aG == fX {
		goto q
	}
	fY = aH - c0
	if aF < fY {
		goto cf
	}
	fZ = fY
cg:
	f0 = 0
	if f0 <= aF {
		goto ch
	}
	c1 = f0
ci:
	if c1 <= 0 {
		goto q
	}
	f1 = c1 << 1
	if f1 == 0 {
		goto q
	}
	base.MemoryCopy(m, aG, fX, f1)
q:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aG
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65542
	my = 0
	*(*uint16)(unsafe.Add(a, uint32(aG+aF<<1))) = uint16(my)
	c = l2
	goto b
bP:
	X = p
	goto bQ
bR:
	fG = l1 + 6
	goto bS
bT:
	aE = mu
	goto bU
bV:
	fI = X
	goto bW
bX:
	cX = fI
	goto bY
bZ:
	fM = aC
	goto b0
b1:
	cY = fM
	goto b2
b3:
	cZ = mv
	goto b4
b5:
	fR = o
	goto b6
b7:
	fT = l1 + 6
	goto b8
b9:
	aH = mx
	goto ca
cb:
	fV = l2
	goto cc
cd:
	c0 = fV
	goto ce
cf:
	fZ = aF
	goto cg
ch:
	c1 = fZ
	goto ci
av:
	B = mA
	goto aw
ax:
	f4 = l1 + 6
	goto ay
aC:
	if uint32(B) <= uint32(Y) {
		Z = f5
		goto f
	}
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(aJ+Y<<1))))
	Z = base.B2i32(f7&65503 == 80) | base.B2i32(f7 == 78)
	goto f
g:
	f8 = 0
	goto aD
aB:
	if uint32(B) <= uint32(Y) {
		goto g
	}
	f6 = 1
	mF = int32(*(*uint16)(unsafe.Add(a, uint32(aJ+Y<<(uint(f6)%32)))))
	if mF == 58 {
		Z = f6
		goto f
	}
	goto g
az:
	aJ = l1 + 6
	goto aA
aE:
	mG = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = mG - 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	f9 = Fn25405(m, 152)
	a = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	if f9 == 0 {
		goto cj
	}
	mI = *(*int32)(unsafe.Add(a, uint32(v)+136))
	C = Fn26602(m, f9, l1, b+204, mI, l7)
	a = m.M
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	mK = Fn26575(m, C)
	a = m.M
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	c2 = v + 140
	mM = *(*int32)(unsafe.Add(a, uint32(v)+144))
	if 0 < mM {
		goto ck
	}
cl:
	mR = int32(*(*uint16)(unsafe.Add(a, uint32(v)+308)))
	mS = int32(*(*uint16)(unsafe.Add(a, uint32(v)+310)))
	if uint32(mS) <= uint32(mR) {
		goto cm
	}
	Fn27004(m, c2, C, l7)
	a = m.M
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	mX = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < mX {
		goto cn
	}
	gb = int32(*(*uint16)(unsafe.Add(a, uint32(v)+308)))
	m1 = gb + 1
	*(*uint16)(unsafe.Add(a, uint32(v)+308)) = uint16(m1)
	aa = gb
h:
	*(*uint16)(unsafe.Add(a, uint32(b)+76)) = uint16(aa)
	m4 = Fn26628(m, l4, b+76, 0, 1)
	a = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < m6 {
		goto co
	}
	nd = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = nd
	i = d
	j = e
	k = f
	l = g
	goto c
a:
	return 0
cj:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 7
	aa = 0
	goto h
cp:
	m2 = *(*int32)(unsafe.Add(a, uint32(v)+56))
	m3 = int32(*(*uint16)(unsafe.Add(a, uint32(m2)+1110)))
	aa = m3 + O
	goto h
ck:
	O = 0
cq:
	c3 = 0
	if O < c3 {
		c4 = c3
		goto K
	}
	mN = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	if mN <= O {
		c4 = c3
		goto K
	}
	mO = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	mP = *(*int32)(unsafe.Add(a, uint32(mO+O<<2)))
	c4 = mP
K:
	if c4 == C {
		goto cp
	}
	ga = O + 1
	mQ = *(*int32)(unsafe.Add(a, uint32(v)+144))
	if ga < mQ {
		O = ga
		goto cq
	}
	goto cl
cm:
	mT = *(*int32)(unsafe.Add(a, uint32(C)))
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+4))
	m.T0[mU].(func(*base.Module, int32))(m, C)
	a = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65565
	aa = 0
	goto h
cn:
	mY = *(*int32)(unsafe.Add(a, uint32(C)))
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)+4))
	m.T0[mZ].(func(*base.Module, int32))(m, C)
	a = m.M
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	aa = 0
	goto h
co:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(aK)+68)) = l2
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(aK)+64)) = c5
	if c5 < p {
		goto cr
	}
	ab = c5
cs:
	aL = l2 - ab
	aM = aK + 72
	m7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if gc&2 != 0 {
		goto ct
	}
	gd = m7
cu:
	m8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ge = base.I32_extend16_s(gc)
	if ge < 0 {
		goto cv
	}
	aN = ge >> 5
cw:
	if ab < aN {
		goto cx
	}
	gf = aN
cy:
	gg = 0
	if gg <= ab {
		goto cz
	}
	c6 = gg
cA:
	gh = gd + c6<<1
	if aM == gh {
		goto r
	}
	gi = aN - c6
	if aL < gi {
		goto cB
	}
	gj = gi
cC:
	gk = 0
	if gk <= aL {
		goto cD
	}
	c7 = gk
cE:
	if c7 <= 0 {
		goto r
	}
	gl = c7 << 1
	if gl == 0 {
		goto r
	}
	base.MemoryCopy(m, aM, gh, gl)
r:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aM
	gm = 0
	*(*uint16)(unsafe.Add(a, uint32(aM+aL<<1))) = uint16(gm)
	m9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gn = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if gn < gm {
		goto cF
	}
	c8 = gn >> 5
cG:
	if o < c8 {
		goto cH
	}
	gp = c8
cI:
	aO = gp - l2
	aP = aK + 104
	na = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if gq&2 != 0 {
		goto cJ
	}
	gr = na
cK:
	nb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gs = base.I32_extend16_s(gq)
	if gs < 0 {
		goto cL
	}
	aQ = gs >> 5
cM:
	if l2 < aQ {
		goto cN
	}
	gt = aQ
cO:
	gu = 0
	if gu <= l2 {
		goto cP
	}
	c9 = gu
cQ:
	gv = gr + c9<<1
	if aP == gv {
		goto s
	}
	gw = aQ - c9
	if aO < gw {
		goto cR
	}
	gx = gw
cS:
	gy = 0
	if gy <= aO {
		goto cT
	}
	da = gy
cU:
	if da <= 0 {
		goto s
	}
	gz = da << 1
	if gz == 0 {
		goto s
	}
	base.MemoryCopy(m, aP, gv, gz)
s:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aP
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65538
	nc = 0
	*(*uint16)(unsafe.Add(a, uint32(aP+aO<<1))) = uint16(nc)
	c = l2
	goto b
cr:
	ab = p
	goto cs
ct:
	gd = l1 + 6
	goto cu
cv:
	aN = m8
	goto cw
cx:
	gf = ab
	goto cy
cz:
	c6 = gf
	goto cA
cB:
	gj = aL
	goto cC
cD:
	c7 = gj
	goto cE
cF:
	c8 = m9
	goto cG
cH:
	gp = o
	goto cI
cJ:
	gr = l1 + 6
	goto cK
cL:
	aQ = nb
	goto cM
cN:
	gt = l2
	goto cO
cP:
	c9 = gt
	goto cQ
cR:
	gx = aO
	goto cS
cT:
	da = gx
	goto cU
cV:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	of = *(*int32)(unsafe.Add(a, uint32(R)+56))
	og = int32(*(*uint16)(unsafe.Add(a, uint32(of)+1110)))
	if uint32(h) < uint32(og) {
		goto L
	}
	oh = int32(*(*uint16)(unsafe.Add(a, uint32(R)+310)))
	if uint32(oh) <= uint32(h) {
		goto L
	}
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(R)+64)) = dI
	*(*int32)(unsafe.Add(a, uint32(R)+68)) = l2
	if dI < p {
		goto cW
	}
	ag = dI
cX:
	bk = l2 - ag
	bl = R + 72
	oi = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h2 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if h2&2 != 0 {
		goto cY
	}
	h3 = oi
cZ:
	oj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h4 = base.I32_extend16_s(h2)
	if h4 < 0 {
		goto c0
	}
	bm = h4 >> 5
c1:
	if ag < bm {
		goto c2
	}
	h5 = bm
c3:
	h6 = 0
	if h6 <= ag {
		goto c4
	}
	dJ = h6
c5:
	h7 = h3 + dJ<<1
	if bl == h7 {
		goto t
	}
	h8 = bm - dJ
	if bk < h8 {
		goto c6
	}
	h9 = h8
c7:
	ia = 0
	if ia <= bk {
		goto c8
	}
	dK = ia
c9:
	if dK <= 0 {
		goto t
	}
	ib = dK << 1
	if ib == 0 {
		goto t
	}
	base.MemoryCopy(m, bl, h7, ib)
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bl
	ic = 0
	*(*uint16)(unsafe.Add(a, uint32(bl+bk<<1))) = uint16(ic)
	ok = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	id = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if id < ic {
		goto da
	}
	dL = id >> 5
db:
	if o < dL {
		goto dc
	}
	ie = dL
dd:
	bn = ie - l2
	bo = R + 104
	ol = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ig = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if ig&2 != 0 {
		goto de
	}
	ih = ol
df:
	om = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ii = base.I32_extend16_s(ig)
	if ii < 0 {
		goto dg
	}
	bp = ii >> 5
dh:
	if l2 < bp {
		goto di
	}
	ij = bp
dj:
	ik = 0
	if ik <= l2 {
		goto dk
	}
	dM = ik
dl:
	il = ih + dM<<1
	if bo == il {
		goto u
	}
	im = bp - dM
	if bn < im {
		goto dm
	}
	in = im
dn:
	io = 0
	if io <= bn {
		goto do
	}
	dN = io
dp:
	if dN <= 0 {
		goto u
	}
	ip = dN << 1
	if ip == 0 {
		goto u
	}
	base.MemoryCopy(m, bo, il, ip)
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65566
	on = 0
	*(*uint16)(unsafe.Add(a, uint32(bo+bn<<1))) = uint16(on)
	c = l2
	goto b
aF:
	if h != 92 {
		goto cV
	}
	ne = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if l3 == ne {
		goto dq
	}
	aY = Fn26657(m, l1, b+216)
	a = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	if aY == -1 {
		goto dr
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	nq = *(*int32)(unsafe.Add(a, uint32(g3)+56))
	nr = int32(*(*uint16)(unsafe.Add(a, uint32(nq)+1110)))
	if aY < nr {
		goto M
	}
	ns = int32(*(*uint16)(unsafe.Add(a, uint32(g3)+310)))
	if ns <= aY {
		goto M
	}
	a2 = 0
	nt = m.G0
	a3 = nt - 16
	m.G0 = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(a4)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(a4)+64)) = a2
	g4 = 15
	g5 = Fn26476(m, l2-g4, a2)
	a = m.M
	g6 = l2 - g5
	dj = a4 + 72
	Fn26668(m, l1, g5, g6, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = dj
	*(*uint16)(unsafe.Add(a, uint32(dj+g6<<1))) = uint16(a2)
	nu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g7 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if g7 < a2 {
		goto ds
	}
	g8 = g7 >> 5
dt:
	nv = Fn26477(m, l2+g4, g8)
	a = m.M
	g9 = nv - l2
	dk = a4 + 104
	Fn26668(m, l1, l2, g9, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = dk
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65566
	nw = 0
	*(*uint16)(unsafe.Add(a, uint32(dk+g9<<1))) = uint16(nw)
	m.G0 = a3 + 16
	c = l2
	goto b
dq:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(aR)+68)) = l2
	db = 0
	*(*int32)(unsafe.Add(a, uint32(aR)+64)) = db
	if db < p {
		goto du
	}
	ac = db
dv:
	aS = l2 - ac
	aT = aR + 72
	nf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if gA&2 != 0 {
		goto dw
	}
	gB = nf
dx:
	ng = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gC = base.I32_extend16_s(gA)
	if gC < 0 {
		goto dy
	}
	aU = gC >> 5
dz:
	if ac < aU {
		goto dA
	}
	gD = aU
dB:
	gE = 0
	if gE <= ac {
		goto dC
	}
	dc = gE
dD:
	gF = gB + dc<<1
	if aT == gF {
		goto v
	}
	gG = aU - dc
	if aS < gG {
		goto dE
	}
	gH = gG
dF:
	gI = 0
	if gI <= aS {
		goto dG
	}
	dd = gI
dH:
	if dd <= 0 {
		goto v
	}
	gJ = dd << 1
	if gJ == 0 {
		goto v
	}
	base.MemoryCopy(m, aT, gF, gJ)
v:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aT
	gK = 0
	*(*uint16)(unsafe.Add(a, uint32(aT+aS<<1))) = uint16(gK)
	nh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gL = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if gL < gK {
		goto dI
	}
	de = gL >> 5
dJ:
	if o < de {
		goto dK
	}
	gM = de
dL:
	aV = gM - l2
	aW = aR + 104
	ni = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	gN = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if gN&2 != 0 {
		goto dM
	}
	gO = ni
dN:
	nj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gP = base.I32_extend16_s(gN)
	if gP < 0 {
		goto dO
	}
	aX = gP >> 5
dP:
	if l2 < aX {
		goto dQ
	}
	gQ = aX
dR:
	gR = 0
	if gR <= l2 {
		goto dS
	}
	df = gR
dT:
	gS = gO + df<<1
	if aW == gS {
		goto w
	}
	gT = aX - df
	if aV < gT {
		goto dU
	}
	gU = gT
dV:
	gV = 0
	if gV <= aV {
		goto dW
	}
	dg = gV
dX:
	if dg <= 0 {
		goto w
	}
	gW = dg << 1
	if gW == 0 {
		goto w
	}
	base.MemoryCopy(m, aW, gS, gW)
w:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aW
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65552
	nk = 0
	*(*uint16)(unsafe.Add(a, uint32(aW+aV<<1))) = uint16(nk)
	c = l2
	goto b
du:
	ac = p
	goto dv
dw:
	gB = l1 + 6
	goto dx
dy:
	aU = ng
	goto dz
dA:
	gD = ac
	goto dB
dC:
	dc = gD
	goto dD
dE:
	gH = aS
	goto dF
dG:
	dd = gH
	goto dH
dI:
	de = nh
	goto dJ
dK:
	gM = o
	goto dL
dM:
	gO = l1 + 6
	goto dN
dO:
	aX = nj
	goto dP
dQ:
	gQ = l2
	goto dR
dS:
	df = gQ
	goto dT
dU:
	gU = aV
	goto dV
dW:
	dg = gU
	goto dX
dr:
	aZ = 0
	nm = m.G0
	a0 = nm - 16
	m.G0 = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(a1)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(a1)+64)) = aZ
	gX = 15
	gY = Fn26476(m, l2-gX, aZ)
	a = m.M
	gZ = l2 - gY
	dh = a1 + 72
	Fn26668(m, l1, gY, gZ, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = dh
	*(*uint16)(unsafe.Add(a, uint32(dh+gZ<<1))) = uint16(aZ)
	nn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g0 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if g0 < aZ {
		goto dY
	}
	g1 = g0 >> 5
dZ:
	no = Fn26477(m, l2+gX, g1)
	a = m.M
	g2 = no - l2
	di = a1 + 104
	Fn26668(m, l1, l2, g2, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = di
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65540
	np = 0
	*(*uint16)(unsafe.Add(a, uint32(di+g2<<1))) = uint16(np)
	m.G0 = a0 + 16
	c = l2
	goto b
dY:
	g1 = nn
	goto dZ
M:
	nx = Fn26658(m, l4, aY)
	a = m.M
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	i = d
	j = e
	k = f
	l = g
	goto c
ds:
	g8 = nu
	goto dt
aG:
	nz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	he = nz
	ad = 0
	goto aL
aH:
	dn = hc
	goto aI
aJ:
	hd = dm
	goto aK
aM:
	hf = he
	goto aN
aO:
	dp = l1 + 6
	goto aP
aQ:
	a5 = nB
	goto aR
aS:
	hi = ad
	goto aT
aU:
	dq = hi
	goto aV
aW:
	hm = do
	goto aX
aY:
	ds = hm
	goto aZ
a1:
	a7 = a6
	goto H
a2:
	a8 = (a7 - dp) >> 1
	goto a3
a4:
	nF = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+76)) = uint16(nF)
	nG = Fn26628(m, l4, b+76, 0, 1)
	a = m.M
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	nI = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = nI + 1
	i = d
	j = e
	k = f
	l = g
	goto c
x:
	n6 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	dD = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if dD < 0 {
		goto d0
	}
	Q = dD >> 5
d1:
	if Q <= P {
		i = d
		j = e
		k = Q
		l = P
		goto c
	}
	hS = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	n7 = *(*int32)(unsafe.Add(a, uint32(hS)+56))
	n8 = int32(*(*uint16)(unsafe.Add(a, uint32(n7)+1110)))
	n9 = int32(*(*uint16)(unsafe.Add(a, uint32(hS)+310)))
	dE = P
	dF = P << 1
d2:
	if uint32(Q) <= uint32(dE) {
		goto N
	}
	oa = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if dD&2 != 0 {
		goto d3
	}
	hT = oa
d4:
	hU = int32(*(*uint16)(unsafe.Add(a, uint32(hT+dF))))
	if uint32(hU) < uint32(n8) {
		goto N
	}
	if uint32(hU) < uint32(n9) {
		goto d5
	}
N:
	hV = dE + 1
	if hV != Q {
		dE = hV
		dF = dF + 2
		goto d2
	}
	i = d
	j = e
	k = Q
	l = P
	goto c
a5:
	nJ = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	hr = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if hr < 0 {
		goto d6
	}
	P = hr >> 5
d7:
	a9 = a8
d8:
	hs = int32(*(*uint16)(unsafe.Add(a, uint32(b)+144)))
	if hs&1 != 0 {
		goto d9
	}
	nM = *(*int32)(unsafe.Add(a, uint32(b)+148))
	dt = base.I32_extend16_s(hs)
	if dt < 0 {
		goto ea
	}
	hu = dt >> 5
eb:
	if hu == 0 {
		goto O
	}
	nN = dt & 30
	*(*uint16)(unsafe.Add(a, uint32(b)+144)) = uint16(nN)
O:
	nO = *(*int32)(unsafe.Add(a, uint32(b)+216))
	nP = *(*int32)(unsafe.Add(a, uint32(l1)))
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+12))
	m.T0[nQ].(func(*base.Module, int32, int32, int32, int32))(m, l1, nO, a9, b+140)
	a = m.M
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	hv = 0
	nS = *(*int32)(unsafe.Add(a, uint32(b)+148))
	hw = int32(*(*int16)(unsafe.Add(a, uint32(b)+144)))
	if hw < hv {
		goto ec
	}
	hx = hw >> 5
ed:
	nT = Fn26686(m, l4, b+140, hv, hx)
	a = m.M
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	ba = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ba
	if l3 <= ba {
		goto x
	}
	nV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	du = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if du < 0 {
		goto ee
	}
	ae = du >> 5
ef:
	if uint32(ae) <= uint32(ba) {
		goto x
	}
	nW = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if du&2 != 0 {
		goto eg
	}
	hy = nW
eh:
	nX = int32(*(*uint16)(unsafe.Add(a, uint32(ba<<1+hy))))
	if nX != 39 {
		goto x
	}
	hz = 39
	hA = a9 + 2
	if hA < ae {
		goto ei
	}
	af = ae
ej:
	dv = ae - af
	nY = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if hB&2 != 0 {
		goto ek
	}
	dw = nY
el:
	nZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hC = base.I32_extend16_s(hB)
	if hC < 0 {
		goto em
	}
	bb = hC >> 5
en:
	if af < bb {
		goto eo
	}
	hD = bb
ep:
	hE = 0
	if hE <= af {
		goto eq
	}
	dx = hE
er:
	hF = 0
	n0 = m.G0
	dy = n0 - 16
	m.G0 = dy
	*(*uint16)(unsafe.Add(a, uint32(dy)+14)) = uint16(hz)
	hG = bb - dx
	if dv < hG {
		goto es
	}
	hH = hG
et:
	hI = 0
	if hI <= dv {
		goto eu
	}
	dz = hI
ev:
	if dz <= 0 {
		bd = hF
		goto P
	}
	hJ = dz << 1
	bc = dw + dx<<1
ew:
	n1 = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	if hz == n1 {
		goto ex
	}
	hK = 2
	hL = hJ - hK
	if hL != 0 {
		hJ = hL
		bc = bc + hK
		goto ew
	}
	bd = hF
P:
	m.G0 = dy + 16
	if bd != 0 {
		goto ey
	}
	dA = -1
ez:
	if 0 <= dA {
		a9 = dA
		goto d8
	}
	goto a6
d6:
	P = nJ
	goto d7
d9:
	ht = b + 140
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(ht)+4)))
	if nK&1 != 0 {
		goto eA
	}
eB:
	goto O
eA:
	nL = 2
	*(*uint16)(unsafe.Add(a, uint32(ht)+4)) = uint16(nL)
	goto eB
ea:
	hu = nM
	goto eb
ec:
	hx = nS
	goto ed
ee:
	ae = nV
	goto ef
eg:
	hy = cK
	goto eh
ei:
	af = hA
	goto ej
ek:
	dw = l1 + 6
	goto el
em:
	bb = nZ
	goto en
eo:
	hD = af
	goto ep
eq:
	dx = hD
	goto er
es:
	hH = dv
	goto et
eu:
	dz = hH
	goto ev
ex:
	bd = bc
	goto P
ey:
	dA = (bd - dw) >> 1
	goto ez
a7:
	hQ = n3
	goto a8
d0:
	Q = n6
	goto d1
d5:
	bh = 0
	ob = m.G0
	bi = ob - 16
	m.G0 = bi
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(bj)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(bj)+64)) = bh
	hW = 15
	hX = Fn26476(m, l2-hW, bh)
	a = m.M
	hY = l2 - hX
	dG = bj + 72
	Fn26668(m, l1, hX, hY, dG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = dG
	*(*uint16)(unsafe.Add(a, uint32(dG+hY<<1))) = uint16(bh)
	oc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hZ = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if hZ < bh {
		goto eC
	}
	h0 = hZ >> 5
eD:
	od = Fn26477(m, l2+hW, h0)
	a = m.M
	h1 = od - l2
	dH = bj + 104
	Fn26668(m, l1, l2, h1, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = dH
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65566
	oe = 0
	*(*uint16)(unsafe.Add(a, uint32(dH+h1<<1))) = uint16(oe)
	m.G0 = bi + 16
	c = l2
	goto b
d3:
	hT = l4 + e2
	goto d4
eC:
	h0 = oc
	goto eD
L:
	dO = 0
	oo = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	iq = int32(*(*int16)(unsafe.Add(a, uint32(l5)+4)))
	if iq < dO {
		goto eE
	}
	bq = iq >> 5
eF:
	op = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	ir = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+4)))
	if ir&2 != 0 {
		goto eG
	}
	dP = op
eH:
	oq = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	is = base.I32_extend16_s(ir)
	if is < 0 {
		goto eI
	}
	br = is >> 5
eJ:
	if dO < br {
		goto eK
	}
	dQ = br
eL:
	it = dP + dQ<<1
	iu = 0
	or = m.G0
	bs = or - 16
	m.G0 = bs
	*(*uint16)(unsafe.Add(a, uint32(bs)+14)) = uint16(h)
	iv = br - dQ
	if bq < iv {
		goto eM
	}
	iw = iv
eN:
	ix = 0
	if ix <= bq {
		goto eO
	}
	bt = ix
eP:
	if bt <= 0 {
		ah = iu
		goto y
	}
	if h&63488 == 55296 {
		goto eQ
	}
	iy = bt << 1
	bu = it
eR:
	ot = int32(*(*uint16)(unsafe.Add(a, uint32(bu))))
	if h == ot {
		goto eS
	}
	iz = 2
	iA = iy - iz
	if iA != 0 {
		iy = iA
		bu = bu + iz
		goto eR
	}
	ah = iu
y:
	m.G0 = bs + 16
	if ah != 0 {
		goto eT
	}
	iB = -1
eU:
	if 0 <= iB {
		goto eV
	}
eW:
	switch h - 36 {
	case 0:
		goto eX
	case 1, 3, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86:
		goto eY
	case 2:
		goto Q
	case 4:
		goto eZ
	case 5:
		goto e0
	case 6, 7, 27:
		goto e1
	case 10:
		goto e2
	case 28:
		goto e3
	case 58:
		goto e4
	case 87:
		goto e5
	case 88:
		goto e6
	case 89:
		goto e7
	default:
	}
	if h == 8710 {
		goto Q
	}
eY:
	if uint32((z-127)&65535) < 65442 {
		goto i
	}
	if uint32((z-48)&65535) < 10 {
		goto i
	}
	if uint32((z-65)&65535) < 26 {
		goto i
	}
	if uint32((z-97)&65535) < 26 {
		goto i
	}
	cl = 0
	rq = m.G0
	cm = rq - 16
	m.G0 = cm
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(cn)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(cn)+64)) = cl
	k1 = 15
	k2 = Fn26476(m, l2-k1, cl)
	a = m.M
	k3 = l2 - k2
	ez = cn + 72
	Fn26668(m, l1, k2, k3, ez)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = ez
	*(*uint16)(unsafe.Add(a, uint32(ez+k3<<1))) = uint16(cl)
	rr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k4 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if k4 < cl {
		goto e8
	}
	k5 = k4 >> 5
e9:
	rs = Fn26477(m, l2+k1, k5)
	a = m.M
	k6 = rs - l2
	eA = cn + 104
	Fn26668(m, l1, l2, k6, eA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cm)+8)) = eA
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65555
	rt = 0
	*(*uint16)(unsafe.Add(a, uint32(eA+k6<<1))) = uint16(rt)
	m.G0 = cm + 16
	c = l2
	goto b
cW:
	ag = p
	goto cX
cY:
	h3 = l1 + 6
	goto cZ
c0:
	bm = oj
	goto c1
c2:
	h5 = ag
	goto c3
c4:
	dJ = h5
	goto c5
c6:
	h9 = bk
	goto c7
c8:
	dK = h9
	goto c9
da:
	dL = ok
	goto db
dc:
	ie = o
	goto dd
de:
	ih = l1 + 6
	goto df
dg:
	bp = om
	goto dh
di:
	ij = l2
	goto dj
dk:
	dM = ij
	goto dl
dm:
	in = bn
	goto dn
do:
	dN = in
	goto dp
eE:
	bq = oo
	goto eF
eG:
	dP = l5 + 6
	goto eH
eI:
	br = oq
	goto eJ
eK:
	dQ = dO
	goto eL
eM:
	iw = bq
	goto eN
eO:
	bt = iw
	goto eP
eQ:
	os = Fn26890(m, it, bt, bs+14, 1)
	a = m.M
	ah = os
	goto y
eS:
	ah = bu
	goto y
eT:
	iB = (ah - dP) >> 1
	goto eU
eV:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(bv)+68)) = l2
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(bv)+64)) = dR
	if dR < p {
		goto fa
	}
	ai = dR
fb:
	bw = l2 - ai
	bx = bv + 72
	ou = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	iC = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if iC&2 != 0 {
		goto fc
	}
	iD = ou
fd:
	ov = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	iE = base.I32_extend16_s(iC)
	if iE < 0 {
		goto fe
	}
	by = iE >> 5
ff:
	if ai < by {
		goto fg
	}
	iF = by
fh:
	iG = 0
	if iG <= ai {
		goto fi
	}
	dS = iG
fj:
	iH = iD + dS<<1
	if bx == iH {
		goto z
	}
	iI = by - dS
	if bw < iI {
		goto fk
	}
	iJ = iI
fl:
	iK = 0
	if iK <= bw {
		goto fm
	}
	dT = iK
fn:
	if dT <= 0 {
		goto z
	}
	iL = dT << 1
	if iL == 0 {
		goto z
	}
	base.MemoryCopy(m, bx, iH, iL)
z:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bx
	iM = 0
	*(*uint16)(unsafe.Add(a, uint32(bx+bw<<1))) = uint16(iM)
	ow = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	iN = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if iN < iM {
		goto fo
	}
	dU = iN >> 5
fp:
	if o < dU {
		goto fq
	}
	iO = dU
fr:
	bz = iO - l2
	bA = bv + 104
	ox = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if iP&2 != 0 {
		goto fs
	}
	iQ = ox
ft:
	oy = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	iR = base.I32_extend16_s(iP)
	if iR < 0 {
		goto fu
	}
	bB = iR >> 5
fv:
	if l2 < bB {
		goto fw
	}
	iS = bB
fx:
	iT = 0
	if iT <= l2 {
		goto fy
	}
	dV = iT
fz:
	iU = iQ + dV<<1
	if bA == iU {
		goto A
	}
	iV = bB - dV
	if bz < iV {
		goto fA
	}
	iW = iV
fB:
	iX = 0
	if iX <= bz {
		goto fC
	}
	dW = iX
fD:
	if dW <= 0 {
		goto A
	}
	iY = dW << 1
	if iY == 0 {
		goto A
	}
	base.MemoryCopy(m, bA, iU, iY)
A:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bA
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65567
	oz = 0
	*(*uint16)(unsafe.Add(a, uint32(bA+bz<<1))) = uint16(oz)
	goto eW
fa:
	ai = p
	goto fb
fc:
	iD = l1 + 6
	goto fd
fe:
	by = ov
	goto ff
fg:
	iF = ai
	goto fh
fi:
	dS = iF
	goto fj
fk:
	iJ = bw
	goto fl
fm:
	dT = iJ
	goto fn
fo:
	dU = ow
	goto fp
fq:
	iO = o
	goto fr
fs:
	iQ = l1 + 6
	goto ft
fu:
	bB = oy
	goto fv
fw:
	iS = l2
	goto fx
fy:
	dV = iS
	goto fz
fA:
	iW = bz
	goto fB
fC:
	dW = iW
	goto fD
Q:
	r8 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r8
	eK = b + 68
	r9 = *(*int32)(unsafe.Add(a, uint32(eK)))
	x = Fn25091(m, l1, eK)
	a = m.M
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	if x == 0 {
		goto fE
	}
	eL = Fn25092(m, x, 0)
	a = m.M
	sb = m.ExcPending
	if sb != 0 {
		goto a
	}
	if eL != 0 {
		goto fF
	}
fG:
	se = Fn26647(m, x+196)
	a = m.M
	sf = m.ExcPending
	if sf != 0 {
		goto a
	}
	sg = Fn26647(m, x+132)
	a = m.M
	sh = m.ExcPending
	if sh != 0 {
		goto a
	}
	si = Fn26647(m, x+68)
	a = m.M
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
	sk = Fn26647(m, x+4)
	a = m.M
	sl = m.ExcPending
	if sl != 0 {
		goto a
	}
	Fn24872(m, x)
	a = m.M
	sm = m.ExcPending
	if sm != 0 {
		goto a
	}
	J = eL
fH:
	if J == 0 {
		goto m
	}
	eM = b + 68
	lv = 0
	lw = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	eN = base.I32_extend16_s(lw)
	if lw&17 != 0 {
		cx = lv
		goto R
	}
	if eN&2 != 0 {
		cx = l1 + 6
		goto R
	}
	sn = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cx = sn
R:
	cy = *(*int32)(unsafe.Add(a, uint32(eM)))
	so = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if eN < 0 {
		goto fI
	}
	lx = eN >> 5
fJ:
	sp = Fn25707(m, cx+cy<<1, lx-cy)
	a = m.M
	ly = sp - cx
	cz = ly >> 1
	*(*int32)(unsafe.Add(a, uint32(eM))) = cz
	sq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eO = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if eO < 0 {
		goto fK
	}
	eP = eO >> 5
fL:
	if eP != cz {
		goto fM
	}
	lB = lv
	lC = cy
fN:
	*(*int32)(unsafe.Add(a, uint32(eM))) = lC
	if lB == 0 {
		goto m
	}
	lD = Fn25089(m, J)
	a = m.M
	su = m.ExcPending
	if su != 0 {
		goto a
	}
	sv = Fn26647(m, J+132)
	a = m.M
	sw = m.ExcPending
	if sw != 0 {
		goto a
	}
	sx = Fn26647(m, J+68)
	a = m.M
	sy = m.ExcPending
	if sy != 0 {
		goto a
	}
	sz = Fn26647(m, J+4)
	a = m.M
	sA = m.ExcPending
	if sA != 0 {
		goto a
	}
	Fn24872(m, J)
	a = m.M
	sB = m.ExcPending
	if sB != 0 {
		goto a
	}
	if lD == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 23944336
	sC = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	lE = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	sD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	t = b + 76
	sE = 8
	*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(sE)
	*(*int32)(unsafe.Add(a, uint32(t))) = 24307284
	eR = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	if eR == 0 {
		goto fO
	}
	cA = Fn26892(m, eR)
	a = m.M
	lF = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	if cA <= 1023 {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = cA
	lG = lF | -32
fQ:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = eR
	*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(lG)
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = cA + 1
fR:
	sG = Fn25192(m, l0, l1, sD, l3, l4, t, 1, l7)
	a = m.M
	sH = m.ExcPending
	if sH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = sG
	sI = Fn26647(m, t)
	a = m.M
	sJ = m.ExcPending
	if sJ != 0 {
		goto a
	}
	sK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = sK
	sL = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(sL)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 24307284
	if lE < 0 {
		goto fS
	}
	K = lE >> 5
fT:
	sM = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	lH = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if lH < 0 {
		goto fU
	}
	lI = lH >> 5
fV:
	sN = *(*int32)(unsafe.Add(a, uint32(l4)))
	sO = *(*int32)(unsafe.Add(a, uint32(sN)+12))
	m.T0[sO].(func(*base.Module, int32, int32, int32, int32))(m, l4, K, lI, b+76)
	a = m.M
	sP = m.ExcPending
	if sP != 0 {
		goto a
	}
	y = Fn25405(m, 16)
	a = m.M
	sQ = m.ExcPending
	if sQ != 0 {
		goto a
	}
	if y != 0 {
		goto fW
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if s6 <= 0 {
		goto fX
	}
fY:
	cE = 0
	s7 = m.G0
	cF = s7 - 16
	m.G0 = cF
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(cG)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(cG)+64)) = cE
	lP = 15
	lQ = Fn26476(m, l2-lP, cE)
	a = m.M
	lR = l2 - lQ
	eU = cG + 72
	Fn26668(m, l1, lQ, lR, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cF)+12)) = eU
	*(*uint16)(unsafe.Add(a, uint32(eU+lR<<1))) = uint16(cE)
	s8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	lS = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if lS < cE {
		goto fZ
	}
	lT = lS >> 5
f0:
	s9 = Fn26477(m, l2+lP, lT)
	a = m.M
	lU = s9 - l2
	eV = cG + 104
	Fn26668(m, l1, l2, lU, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cF)+8)) = eV
	*(*int32)(unsafe.Add(a, uint32(l7))) = 7
	ta = 0
	*(*uint16)(unsafe.Add(a, uint32(eV+lU<<1))) = uint16(ta)
	m.G0 = cF + 16
f1:
	tb = Fn26647(m, b+76)
	a = m.M
	tc = m.ExcPending
	if tc != 0 {
		goto a
	}
	c = l2
	goto b
S:
	k8 = Fn25405(m, 92)
	a = m.M
	rz = m.ExcPending
	if rz != 0 {
		goto a
	}
	if k8 == 0 {
		goto f2
	}
	if bY < 0 {
		goto f3
	}
	ao = k7
f4:
	if ao == e {
		goto f5
	}
	lf = ao - 1
f6:
	if ao == f {
		goto f7
	}
	I = lf
f8:
	rF = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+56))
	eD = Fn25139(m, k8, l4, I, ao, 0, rG)
	a = m.M
	rH = m.ExcPending
	if rH != 0 {
		goto a
	}
	rI = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < rI {
		goto T
	}
	lg = 0
	if h != 63 {
		goto f9
	}
	eE = lg
	eF = 1
U:
	w = Fn25405(m, 20)
	a = m.M
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	if w != 0 {
		goto ga
	}
	rK = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < rK {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 7
T:
	cr = 0
	rL = m.G0
	cs = rL - 16
	m.G0 = cs
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(ct)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(ct)+64)) = cr
	li = 15
	lj = Fn26476(m, l2-li, cr)
	a = m.M
	lk = l2 - lj
	eG = ct + 72
	Fn26668(m, l1, lj, lk, eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cs)+12)) = eG
	*(*uint16)(unsafe.Add(a, uint32(eG+lk<<1))) = uint16(cr)
	rM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ll = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if ll < cr {
		goto gb
	}
	lm = ll >> 5
gc:
	rN = Fn26477(m, l2+li, lm)
	a = m.M
	ln = rN - l2
	eH = ct + 104
	Fn26668(m, l1, l2, ln, eH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cs)+8)) = eH
	*(*int32)(unsafe.Add(a, uint32(l7))) = 7
	rO = 0
	*(*uint16)(unsafe.Add(a, uint32(eH+ln<<1))) = uint16(rO)
	m.G0 = cs + 16
	rP = *(*int32)(unsafe.Add(a, uint32(eD)))
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)+4))
	m.T0[rQ].(func(*base.Module, int32))(m, eD)
	a = m.M
	rR = m.ExcPending
	if rR != 0 {
		goto a
	}
	c = l2
	goto b
gd:
	rw = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+89)) = uint8(rw)
	rx = Fn26647(m, b+76)
	a = m.M
	ry = m.ExcPending
	if ry != 0 {
		goto a
	}
	i = d
	j = e
	k = f
	l = g
	goto c
e3:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if cb < 0 {
		goto ge
	}
	if cb != 0 {
		goto gf
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if kQ == 0 {
		goto gg
	}
	if 0 <= kQ {
		goto V
	}
	rl = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	kT = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 1
	if kT < 0 {
		goto gh
	}
	kU = kT >> 5
gi:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = kU
	i = d
	j = e
	k = f
	l = g
	goto c
e6:
	q2 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if 0 <= q2 {
		goto gj
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	ky = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if ky < 0 {
		goto gk
	}
	kz = ky >> 5
gl:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = kz
	i = d
	j = e
	k = f
	l = g
	goto c
e7:
	qW = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if 0 <= qW {
		goto gm
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	kq = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if kq < 0 {
		goto gn
	}
	kr = kq >> 5
gp:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = kr
	i = d
	j = e
	k = f
	l = g
	goto c
e5:
	qQ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if 0 <= qQ {
		goto gq
	}
	qV = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	ki = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if ki < 0 {
		goto gr
	}
	kj = ki >> 5
gs:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = kj
	i = d
	j = e
	k = f
	l = g
	goto c
e1:
	j3 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	bY = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if l6 == 0 {
		goto gt
	}
	j4 = bY >> 5
	if bY < 0 {
		goto gu
	}
	j5 = j4
gv:
	if j5 != e0 {
		k7 = j4
		goto S
	}
	bZ = 0
	qM = m.G0
	b0 = qM - 16
	m.G0 = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(b1)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(b1)+64)) = bZ
	j6 = 15
	j7 = Fn26476(m, l2-j6, bZ)
	a = m.M
	j8 = l2 - j7
	el = b1 + 72
	Fn26668(m, l1, j7, j8, el)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = el
	*(*uint16)(unsafe.Add(a, uint32(el+j8<<1))) = uint16(bZ)
	qN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j9 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if j9 < bZ {
		goto gw
	}
	ka = j9 >> 5
gx:
	qO = Fn26477(m, l2+j6, ka)
	a = m.M
	kb = qO - l2
	em = b1 + 104
	Fn26668(m, l1, l2, kb, em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = em
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65546
	qP = 0
	*(*uint16)(unsafe.Add(a, uint32(em+kb<<1))) = uint16(qP)
	m.G0 = b0 + 16
	c = l2
	goto b
e2:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	qf = m.G0
	G = qf - 80
	m.G0 = G
	jX = int32(*(*uint16)(unsafe.Add(a, uint32(r)+376)))
	if jX != 65535 {
		an = jX
		goto j
	}
	jY = Fn25405(m, 152)
	a = m.M
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
	if jY == 0 {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 23944560
	s = G + 16
	qi = 8
	*(*uint16)(unsafe.Add(a, uint32(s)+4)) = uint16(qi)
	*(*int32)(unsafe.Add(a, uint32(s))) = 24307284
	eg = *(*int32)(unsafe.Add(a, uint32(G+12)))
	if eg == 0 {
		goto gz
	}
	bX = Fn26892(m, eg)
	a = m.M
	jZ = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	if bX <= 1023 {
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bX
	j0 = jZ | -32
gB:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = eg
	*(*uint16)(unsafe.Add(a, uint32(s)+4)) = uint16(j0)
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bX + 1
gC:
	H = Fn26607(m, jY, s, l7)
	a = m.M
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	ql = Fn26647(m, s)
	a = m.M
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	qn = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = qn
	eh = 0
	qo = *(*int32)(unsafe.Add(a, uint32(l7)))
	if qo <= eh {
		goto gD
	}
	qF = Fn26540(m, H)
	a = m.M
	qG = m.ExcPending
	if qG != 0 {
		goto a
	}
	Fn24872(m, qF)
	a = m.M
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	an = eh
j:
	m.G0 = G + 80
	*(*uint16)(unsafe.Add(a, uint32(b)+76)) = uint16(an)
	qK = Fn26628(m, l4, b+76, 0, 1)
	a = m.M
	qL = m.ExcPending
	if qL != 0 {
		goto a
	}
	i = d
	j = e
	k = f
	l = g
	goto c
eX:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if l3 == d9 {
		goto gE
	}
	py = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ea = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if ea < 0 {
		goto gF
	}
	jq = ea >> 5
gG:
	if uint32(d9) < uint32(jq) {
		goto gH
	}
	n = 65535
gI:
	if uint32(n) <= 55295 {
		goto gJ
	}
	if uint32(n) <= 65535 {
		goto gK
	}
	if 1114111 < uint32(n) {
		bQ = 4756
		goto B
	}
	pD = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(n)>>10)&4194302)+uint32(_consts[63]))))
	pE = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(n)>>4)&126+pD<<1)+uint32(_consts[64]))))
	bQ = n&31 + pE<<2
B:
	jt = int32(*(*uint16)(unsafe.Add(a, uint32(bQ<<1)+uint32(_consts[64]))))
	if 703 < uint32(jt) {
		goto W
	}
	ju = int32(uint32(jt) >> 6)
	if ju == 0 {
		goto W
	}
	al = ju - 1
k:
	jw = base.I32_extend8_s(al)
	if 10 <= jw {
		goto gL
	}
	jx = jw
gM:
	if uint32(jx-1) <= 8 {
		goto gN
	}
	pS = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = pS
	pT = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	jH = *(*int32)(unsafe.Add(a, uint32(pT)+136))
	pU = *(*int32)(unsafe.Add(a, uint32(jH)))
	pV = *(*int32)(unsafe.Add(a, uint32(pU)+16))
	m.T0[pV].(func(*base.Module, int32, int32, int32, int32, int32))(m, b+76, jH, l1, b+204, l3)
	a = m.M
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	pX = *(*int32)(unsafe.Add(a, uint32(b)+84))
	jI = int32(*(*int16)(unsafe.Add(a, uint32(b)+80)))
	if jI < 0 {
		goto gO
	}
	jJ = jI >> 5
gP:
	if jJ == 0 {
		goto gd
	}
	pY = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = pY
	pZ = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	jK = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	p0 = m.G0
	bV = p0 - 16
	m.G0 = bV
	p1 = *(*int32)(unsafe.Add(a, uint32(F)+164))
	jL = b + 76
	bW = Fn26376(m, p1, jL)
	a = m.M
	p2 = m.ExcPending
	if p2 != 0 {
		goto a
	}
	if bW == 0 {
		goto gQ
	}
	jR = 0
	p9 = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	jS = int32(*(*int16)(unsafe.Add(a, uint32(bW)+4)))
	if jS < jR {
		goto gR
	}
	jT = jS >> 5
gS:
	qa = Fn26686(m, l4, bW, jR, jT)
	a = m.M
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
C:
	m.G0 = bV + 16
	if jK < 0 {
		goto gT
	}
	jU = jK >> 5
gU:
	qc = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	jV = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if jV < 0 {
		goto gV
	}
	jW = jV >> 5
gW:
	qd = Fn26647(m, b+76)
	a = m.M
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	i = jU
	j = jW
	k = f
	l = g
	goto c
eZ:
	oI = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	i7 = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = D + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 23944320
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+216))
	q = b + 76
	oK = 8
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(oK)
	*(*int32)(unsafe.Add(a, uint32(q))) = 24307284
	dZ = *(*int32)(unsafe.Add(a, uint32(b+72)))
	if dZ == 0 {
		goto gX
	}
	bF = Fn26892(m, dZ)
	a = m.M
	i8 = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if bF <= 1023 {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bF
	i9 = i8 | -32
gZ:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = dZ
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(i9)
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bF + 1
g0:
	oM = Fn25192(m, l0, l1, oJ, l3, l4, q, 1, l7)
	a = m.M
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = oM
	oO = Fn26647(m, q)
	a = m.M
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = oQ
	ja = Fn25405(m, 92)
	a = m.M
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	if ja == 0 {
		goto g1
	}
	if i7 < 0 {
		goto g2
	}
	E = i7 >> 5
g3:
	oX = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	jh = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if jh < 0 {
		goto g4
	}
	ji = jh >> 5
g5:
	oY = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+56))
	bJ = Fn25139(m, ja, l4, E, ji, D, oZ)
	a = m.M
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < o1 {
		goto g6
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	bN = aj + 284
	o9 = *(*int32)(unsafe.Add(a, uint32(aj)+288))
	if o9 < D {
		goto g7
	}
g8:
	pb = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < pb {
		goto D
	}
	pc = Fn25194(m, aj, D, l7)
	a = m.M
	pd = m.ExcPending
	if pd != 0 {
		goto a
	}
	pe = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	pf = int32(*(*uint16)(unsafe.Add(a, uint32(pe)+1110)))
	bO = D - 1
	d4 = 0
	if bO < d4 {
		d5 = d4
		goto X
	}
	pg = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if pg <= bO {
		d5 = d4
		goto X
	}
	ph = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	pi = *(*int32)(unsafe.Add(a, uint32(ph+bO<<2)))
	d5 = pi
X:
	if d5 == 0 {
		goto g9
	}
ha:
	pm = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < pm {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65568
D:
	ak = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if E != 0 {
		goto Y
	}
	if ak&1 == 0 {
		goto Y
	}
	Fn26679(m, l4)
	a = m.M
hb:
	ps = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	pt = Fn25194(m, ps, D, l7)
	a = m.M
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+76)) = uint16(pt)
	pv = Fn26628(m, l4, b+76, 0, 1)
	a = m.M
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	i = d
	j = e
	k = f
	l = g
	goto c
e4:
	oB = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	iZ = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if iZ < 0 {
		goto hc
	}
	i0 = iZ >> 5
hd:
	if i0 != 0 {
		goto Z
	}
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if oC != 0 {
		goto Z
	}
	oD = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+88)) = uint8(oD)
	i = d
	j = e
	k = f
	l = g
	goto c
e0:
	oA = *(*int32)(unsafe.Add(a, uint32(b)+216))
	c = oA
	goto b
Z:
	bC = 0
	oE = m.G0
	bD = oE - 16
	m.G0 = bD
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(bE)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(bE)+64)) = bC
	i1 = 15
	i2 = Fn26476(m, l2-i1, bC)
	a = m.M
	i3 = l2 - i2
	dX = bE + 72
	Fn26668(m, l1, i2, i3, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = dX
	*(*uint16)(unsafe.Add(a, uint32(dX+i3<<1))) = uint16(bC)
	oF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i4 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if i4 < bC {
		goto he
	}
	i5 = i4 >> 5
hf:
	oG = Fn26477(m, l2+i1, i5)
	a = m.M
	i6 = oG - l2
	dY = bE + 104
	Fn26668(m, l1, l2, i6, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = dY
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65544
	oH = 0
	*(*uint16)(unsafe.Add(a, uint32(dY+i6<<1))) = uint16(oH)
	m.G0 = bD + 16
	c = l2
	goto b
hc:
	i0 = oB
	goto hd
he:
	i5 = oF
	goto hf
gX:
	oL = 2
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(oL)
	goto g0
gY:
	i9 = i8&31 | bF<<5
	goto gZ
g1:
	oS = *(*int32)(unsafe.Add(a, uint32(l7)))
	if oS <= 0 {
		goto hg
	}
hh:
	bG = 0
	oT = m.G0
	bH = oT - 16
	m.G0 = bH
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(bI)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(bI)+64)) = bG
	jb = 15
	jc = Fn26476(m, l2-jb, bG)
	a = m.M
	jd = l2 - jc
	d0 = bI + 72
	Fn26668(m, l1, jc, jd, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = d0
	*(*uint16)(unsafe.Add(a, uint32(d0+jd<<1))) = uint16(bG)
	oU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	je = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if je < bG {
		goto hi
	}
	jf = je >> 5
hj:
	oV = Fn26477(m, l2+jb, jf)
	a = m.M
	jg = oV - l2
	d1 = bI + 104
	Fn26668(m, l1, l2, jg, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = d1
	*(*int32)(unsafe.Add(a, uint32(l7))) = 7
	oW = 0
	*(*uint16)(unsafe.Add(a, uint32(d1+jg<<1))) = uint16(oW)
	m.G0 = bH + 16
	c = l2
	goto b
hg:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 7
	goto hh
hi:
	jf = oU
	goto hj
g2:
	E = oI
	goto g3
g4:
	ji = oX
	goto g5
g6:
	bK = 0
	o2 = m.G0
	bL = o2 - 16
	m.G0 = bL
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(bM)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(bM)+64)) = bK
	jj = 15
	jk = Fn26476(m, l2-jj, bK)
	a = m.M
	jl = l2 - jk
	d2 = bM + 72
	Fn26668(m, l1, jk, jl, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = d2
	*(*uint16)(unsafe.Add(a, uint32(d2+jl<<1))) = uint16(bK)
	o3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	jm = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if jm < bK {
		goto hk
	}
	jn = jm >> 5
hl:
	o4 = Fn26477(m, l2+jj, jn)
	a = m.M
	jo = o4 - l2
	d3 = bM + 104
	Fn26668(m, l1, l2, jo, d3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = d3
	*(*int32)(unsafe.Add(a, uint32(l7))) = 7
	o5 = 0
	*(*uint16)(unsafe.Add(a, uint32(d3+jo<<1))) = uint16(o5)
	m.G0 = bL + 16
	o6 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+4))
	m.T0[o7].(func(*base.Module, int32))(m, bJ)
	a = m.M
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	c = l2
	goto b
hk:
	jn = o3
	goto hl
g7:
	Fn27003(m, bN, D, l7)
	a = m.M
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	goto g8
hm:
	Fn27007(m, bN, bJ, bO)
	a = m.M
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	Fn27007(m, d6, bJ, bP)
	a = m.M
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	goto D
g9:
	d6 = aj + 140
	bP = pc - pf
	d7 = 0
	if bP < d7 {
		d8 = d7
		goto aa
	}
	pj = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	if pj <= bP {
		d8 = d7
		goto aa
	}
	pk = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	pl = *(*int32)(unsafe.Add(a, uint32(pk+bP<<2)))
	d8 = pl
aa:
	if d8 == 0 {
		goto hm
	}
	goto ha
Y:
	pp = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if ak < 0 {
		goto hn
	}
	jp = ak >> 5
ho:
	if uint32(E) < uint32(jp) {
		goto hp
	}
hq:
	goto hb
hn:
	jp = pp
	goto ho
hp:
	if E <= 1023 {
		goto hr
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = E
	pr = ak | 65504
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(pr)
hs:
	goto hq
hr:
	pq = ak&31 | E<<5
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(pq)
	goto hs
gE:
	px = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+89)) = uint8(px)
	i = d
	j = e
	k = f
	l = g
	goto c
gF:
	jq = py
	goto gG
gH:
	pz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ea&2 != 0 {
		goto ht
	}
	jr = pz
hu:
	pA = int32(*(*uint16)(unsafe.Add(a, uint32(d9<<1+jr))))
	n = pA
	goto gI
ht:
	jr = cK
	goto hu
W:
	if uint32(n-97) <= 25 {
		al = n - 87
		goto k
	}
	if uint32(n-65) <= 25 {
		al = n - 55
		goto k
	}
	if uint32(n-65345) <= 25 {
		al = n - 55
		goto k
	}
	if 26 <= uint32(n-65313) {
		goto hv
	}
	jv = n - 23
hw:
	al = jv
	goto k
gJ:
	pB = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(n)>>4)&268435454)+uint32(_consts[64]))))
	bQ = n&31 + pB<<2
	goto B
gK:
	if uint32(n) < 56320 {
		goto hx
	}
	js = 0
hy:
	pC = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(n)>>4)&268435454+js)+uint32(_consts[64]))))
	bQ = n&31 + pC<<2
	goto B
hx:
	js = 640
	goto hy
hv:
	jv = -1
	goto hw
gL:
	jx = -1
	goto gM
gN:
	eb = b + 216
	pF = *(*int32)(unsafe.Add(a, uint32(eb)))
	S = pF
	ec = 0
hz:
	pG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	jy = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if jy < 0 {
		goto hA
	}
	jz = jy >> 5
hB:
	if jz <= S {
		goto ab
	}
	pH = Fn26664(m, l1, S)
	a = m.M
	jA = Fn26055(m, pH, 10)
	a = m.M
	if jA < 0 {
		goto ab
	}
	ma = base.I64_extend_i32_u(jA) + base.I64_extend_i32_s(ec)*10
	if ma <= 2147483647 {
		S = S + 1
		ec = base.I32_wrap_i64(ma)
		goto hz
	}
	bR = -1
ac:
	if bR < 0 {
		goto hC
	}
	pN = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	pO = Fn25194(m, pN, bR, l7)
	a = m.M
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+76)) = uint16(pO)
	pQ = Fn26628(m, l4, b+76, 0, 1)
	a = m.M
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	i = d
	j = e
	k = f
	l = g
	goto c
ab:
	pI = *(*int32)(unsafe.Add(a, uint32(eb)))
	if S == pI {
		goto hD
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = S
	bR = ec
	goto ac
hA:
	jz = pG
	goto hB
hD:
	bR = -1
	goto ac
hC:
	bS = 0
	pJ = m.G0
	bT = pJ - 16
	m.G0 = bT
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(bU)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(bU)+64)) = bS
	jB = 15
	jC = Fn26476(m, l2-jB, bS)
	a = m.M
	jD = l2 - jC
	ed = bU + 72
	Fn26668(m, l1, jC, jD, ed)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = ed
	*(*uint16)(unsafe.Add(a, uint32(ed+jD<<1))) = uint16(bS)
	pK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	jE = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if jE < bS {
		goto hE
	}
	jF = jE >> 5
hF:
	pL = Fn26477(m, l2+jB, jF)
	a = m.M
	jG = pL - l2
	ee = bU + 104
	Fn26668(m, l1, l2, jG, ee)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = ee
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65553
	pM = 0
	*(*uint16)(unsafe.Add(a, uint32(ee+jG<<1))) = uint16(pM)
	m.G0 = bT + 16
	c = l2
	goto b
hE:
	jF = pK
	goto hF
gO:
	jJ = pX
	goto gP
gQ:
	p3 = *(*int32)(unsafe.Add(a, uint32(F)+320))
	jM = int32(*(*int16)(unsafe.Add(a, uint32(F)+316)))
	if jM < 0 {
		goto hG
	}
	jN = jM >> 5
hH:
	if jN == 0 {
		goto hI
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
	goto C
hG:
	jN = p3
	goto hH
hI:
	p4 = Fn26653(m, F+312, jL)
	a = m.M
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	jO = int32(*(*uint16)(unsafe.Add(a, uint32(F)+310)))
	p6 = int32(*(*uint16)(unsafe.Add(a, uint32(F)+308)))
	if uint32(jO) <= uint32(p6) {
		goto hJ
	}
	jP = 1
	jQ = jO - jP
	*(*uint16)(unsafe.Add(a, uint32(F)+310)) = uint16(jQ)
	*(*uint16)(unsafe.Add(a, uint32(bV)+14)) = uint16(jQ)
	p7 = Fn26628(m, l4, bV+14, 0, jP)
	a = m.M
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	goto C
hJ:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
	goto C
gR:
	jT = p9
	goto gS
gT:
	jU = pZ
	goto gU
gV:
	jW = qc
	goto gW
gy:
	ef = 0
	qh = *(*int32)(unsafe.Add(a, uint32(l7)))
	if ef < qh {
		an = ef
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 7
	an = ef
	goto j
gz:
	qj = 2
	*(*uint16)(unsafe.Add(a, uint32(s)+4)) = uint16(qj)
	goto gC
gA:
	j0 = jZ&31 | bX<<5
	goto gB
l:
	*(*uint16)(unsafe.Add(a, uint32(r)+376)) = uint16(am)
	an = am
	goto j
hK:
	qI = *(*int32)(unsafe.Add(a, uint32(r)+56))
	qJ = int32(*(*uint16)(unsafe.Add(a, uint32(qI)+1110)))
	am = qJ + T
	goto l
gD:
	ei = r + 140
	qp = *(*int32)(unsafe.Add(a, uint32(r)+144))
	if 0 < qp {
		goto hL
	}
hM:
	qu = int32(*(*uint16)(unsafe.Add(a, uint32(r)+308)))
	qv = int32(*(*uint16)(unsafe.Add(a, uint32(r)+310)))
	if uint32(qv) <= uint32(qu) {
		goto hN
	}
	Fn27004(m, ei, H, l7)
	a = m.M
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	qA = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < qA {
		goto hO
	}
	j2 = int32(*(*uint16)(unsafe.Add(a, uint32(r)+308)))
	qE = j2 + 1
	*(*uint16)(unsafe.Add(a, uint32(r)+308)) = uint16(qE)
	am = j2
	goto l
hL:
	T = eh
hP:
	ej = 0
	if T < ej {
		ek = ej
		goto ad
	}
	qq = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	if qq <= T {
		ek = ej
		goto ad
	}
	qr = *(*int32)(unsafe.Add(a, uint32(ei)+12))
	qs = *(*int32)(unsafe.Add(a, uint32(qr+T<<2)))
	ek = qs
ad:
	if ek == H {
		goto hK
	}
	j1 = T + 1
	qt = *(*int32)(unsafe.Add(a, uint32(r)+144))
	if j1 < qt {
		T = j1
		goto hP
	}
	goto hM
hN:
	qw = *(*int32)(unsafe.Add(a, uint32(H)))
	qx = *(*int32)(unsafe.Add(a, uint32(qw)+4))
	m.T0[qx].(func(*base.Module, int32))(m, H)
	a = m.M
	qy = m.ExcPending
	if qy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65565
	am = 0
	goto l
hO:
	qB = *(*int32)(unsafe.Add(a, uint32(H)))
	qC = *(*int32)(unsafe.Add(a, uint32(qB)+4))
	m.T0[qC].(func(*base.Module, int32))(m, H)
	a = m.M
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	am = 0
	goto l
gt:
	k7 = bY >> 5
	goto S
gu:
	j5 = j3
	goto gv
gw:
	ka = qN
	goto gx
gq:
	b2 = 0
	qR = m.G0
	b3 = qR - 16
	m.G0 = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(b4)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(b4)+64)) = b2
	kc = 15
	kd = Fn26476(m, l2-kc, b2)
	a = m.M
	ke = l2 - kd
	en = b4 + 72
	Fn26668(m, l1, kd, ke, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = en
	*(*uint16)(unsafe.Add(a, uint32(en+ke<<1))) = uint16(b2)
	qS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	kf = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if kf < b2 {
		goto hQ
	}
	kg = kf >> 5
hR:
	qT = Fn26477(m, l2+kc, kg)
	a = m.M
	kh = qT - l2
	eo = b4 + 104
	Fn26668(m, l1, l2, kh, eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = eo
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65549
	qU = 0
	*(*uint16)(unsafe.Add(a, uint32(eo+kh<<1))) = uint16(qU)
	m.G0 = b3 + 16
	c = l2
	goto b
hQ:
	kg = qS
	goto hR
gr:
	kj = qV
	goto gs
gm:
	b5 = 0
	qX = m.G0
	b6 = qX - 16
	m.G0 = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(b7)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(b7)+64)) = b5
	kk = 15
	kl = Fn26476(m, l2-kk, b5)
	a = m.M
	km = l2 - kl
	ep = b7 + 72
	Fn26668(m, l1, kl, km, ep)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = ep
	*(*uint16)(unsafe.Add(a, uint32(ep+km<<1))) = uint16(b5)
	qY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	kn = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if kn < b5 {
		goto hS
	}
	ko = kn >> 5
hT:
	qZ = Fn26477(m, l2+kk, ko)
	a = m.M
	kp = qZ - l2
	eq = b7 + 104
	Fn26668(m, l1, l2, kp, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = eq
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65551
	q0 = 0
	*(*uint16)(unsafe.Add(a, uint32(eq+kp<<1))) = uint16(q0)
	m.G0 = b6 + 16
	c = l2
	goto b
hS:
	ko = qY
	goto hT
gn:
	kr = q1
	goto gp
gj:
	b8 = 0
	q3 = m.G0
	b9 = q3 - 16
	m.G0 = b9
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(ca)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(ca)+64)) = b8
	ks = 15
	kt = Fn26476(m, l2-ks, b8)
	a = m.M
	ku = l2 - kt
	er = ca + 72
	Fn26668(m, l1, kt, ku, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = er
	*(*uint16)(unsafe.Add(a, uint32(er+ku<<1))) = uint16(b8)
	q4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	kv = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if kv < b8 {
		goto hU
	}
	kw = kv >> 5
hV:
	q5 = Fn26477(m, l2+ks, kw)
	a = m.M
	kx = q5 - l2
	es = ca + 104
	Fn26668(m, l1, l2, kx, es)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = es
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65550
	q6 = 0
	*(*uint16)(unsafe.Add(a, uint32(es+kx<<1))) = uint16(q6)
	m.G0 = b9 + 16
	c = l2
	goto b
hU:
	kw = q4
	goto hV
gk:
	kz = q7
	goto gl
ge:
	q8 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	kA = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if kA < 0 {
		goto hW
	}
	kB = kA >> 5
hX:
	if 0 < kB {
		goto hY
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = cb - 1
	i = d
	j = e
	k = f
	l = g
	goto c
hW:
	kB = q8
	goto hX
hY:
	cc = 0
	q9 = m.G0
	cd = q9 - 16
	m.G0 = cd
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(ce)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(ce)+64)) = cc
	kC = 15
	kD = Fn26476(m, l2-kC, cc)
	a = m.M
	kE = l2 - kD
	et = ce + 72
	Fn26668(m, l1, kD, kE, et)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = et
	*(*uint16)(unsafe.Add(a, uint32(et+kE<<1))) = uint16(cc)
	ra = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	kF = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if kF < cc {
		goto hZ
	}
	kG = kF >> 5
h0:
	rb = Fn26477(m, l2+kC, kG)
	a = m.M
	kH = rb - l2
	eu = ce + 104
	Fn26668(m, l1, l2, kH, eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = eu
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65545
	rc = 0
	*(*uint16)(unsafe.Add(a, uint32(eu+kH<<1))) = uint16(rc)
	m.G0 = cd + 16
	c = l2
	goto b
hZ:
	kG = ra
	goto h0
gf:
	rd = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	re = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	kI = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if kI < 0 {
		goto h1
	}
	kJ = kI >> 5
h2:
	if rd == kJ {
		goto h3
	}
h4:
	cf = 0
	rg = m.G0
	cg = rg - 16
	m.G0 = cg
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(ch)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(ch)+64)) = cf
	kK = 15
	kL = Fn26476(m, l2-kK, cf)
	a = m.M
	kM = l2 - kL
	ev = ch + 72
	Fn26668(m, l1, kL, kM, ev)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = ev
	*(*uint16)(unsafe.Add(a, uint32(ev+kM<<1))) = uint16(cf)
	rh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	kN = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if kN < cf {
		goto h5
	}
	kO = kN >> 5
h6:
	ri = Fn26477(m, l2+kK, kO)
	a = m.M
	kP = ri - l2
	ew = ch + 104
	Fn26668(m, l1, l2, kP, ew)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+8)) = ew
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65545
	rj = 0
	*(*uint16)(unsafe.Add(a, uint32(ew+kP<<1))) = uint16(rj)
	m.G0 = cg + 16
	c = l2
	goto b
h7:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = cb + 1
	i = d
	j = e
	k = f
	l = g
	goto c
h1:
	kJ = re
	goto h2
h3:
	rf = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if rf < 0 {
		goto h7
	}
	goto h4
h5:
	kO = rh
	goto h6
V:
	ci = 0
	rm = m.G0
	cj = rm - 16
	m.G0 = cj
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(ck)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(ck)+64)) = ci
	kV = 15
	kW = Fn26476(m, l2-kV, ci)
	a = m.M
	kX = l2 - kW
	ex = ck + 72
	Fn26668(m, l1, kW, kX, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = ex
	*(*uint16)(unsafe.Add(a, uint32(ex+kX<<1))) = uint16(ci)
	rn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	kY = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if kY < ci {
		goto h8
	}
	kZ = kY >> 5
h9:
	ro = Fn26477(m, l2+kV, kZ)
	a = m.M
	k0 = ro - l2
	ey = ck + 104
	Fn26668(m, l1, l2, k0, ey)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = ey
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65545
	rp = 0
	*(*uint16)(unsafe.Add(a, uint32(ey+k0<<1))) = uint16(rp)
	m.G0 = cj + 16
	c = l2
	goto b
gg:
	rk = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	kR = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if kR < 0 {
		goto ia
	}
	kS = kR >> 5
ib:
	if kS != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = -1
	i = d
	j = e
	k = f
	l = g
	goto c
ia:
	kS = rk
	goto ib
gh:
	kU = rl
	goto gi
h8:
	kZ = rn
	goto h9
i:
	*(*uint16)(unsafe.Add(a, uint32(b)+76)) = uint16(z)
	ru = Fn26628(m, l4, b+76, 0, 1)
	a = m.M
	rv = m.ExcPending
	if rv != 0 {
		goto a
	}
	i = d
	j = e
	k = f
	l = g
	goto c
e8:
	k5 = rr
	goto e9
f2:
	rA = *(*int32)(unsafe.Add(a, uint32(l7)))
	if rA <= 0 {
		goto ic
	}
id:
	co = 0
	rB = m.G0
	cp = rB - 16
	m.G0 = cp
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(cq)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(cq)+64)) = co
	k9 = 15
	la = Fn26476(m, l2-k9, co)
	a = m.M
	lb = l2 - la
	eB = cq + 72
	Fn26668(m, l1, la, lb, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cp)+12)) = eB
	*(*uint16)(unsafe.Add(a, uint32(eB+lb<<1))) = uint16(co)
	rC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	lc = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if lc < co {
		goto ie
	}
	ld = lc >> 5
ig:
	rD = Fn26477(m, l2+k9, ld)
	a = m.M
	le = rD - l2
	eC = cq + 104
	Fn26668(m, l1, l2, le, eC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cp)+8)) = eC
	*(*int32)(unsafe.Add(a, uint32(l7))) = 7
	rE = 0
	*(*uint16)(unsafe.Add(a, uint32(eC+le<<1))) = uint16(rE)
	m.G0 = cp + 16
	c = l2
	goto b
ic:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 7
	goto id
ie:
	ld = rC
	goto ig
f3:
	ao = j3
	goto f4
f5:
	lf = d
	goto f6
f7:
	I = g
	goto f8
ga:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = eF
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = eE
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = eD
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 23944044
	*(*int32)(unsafe.Add(a, uint32(w))) = 23943992
	rS = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < rS {
		goto ih
	}
	ap = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if I != 0 {
		goto ae
	}
	if ap&1 == 0 {
		goto ae
	}
	Fn26679(m, l4)
	a = m.M
ii:
	r3 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	r4 = Fn25195(m, r3, w, l7)
	a = m.M
	r5 = m.ExcPending
	if r5 != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+76)) = uint16(r4)
	r6 = Fn26628(m, l4, b+76, 0, 1)
	a = m.M
	r7 = m.ExcPending
	if r7 != 0 {
		goto a
	}
	i = d
	j = e
	k = f
	l = g
	goto c
f9:
	lh = 2147483647
	if h != 43 {
		eE = lg
		eF = lh
		goto U
	}
	eE = 1
	eF = lh
	goto U
gb:
	lm = rM
	goto gc
ih:
	cu = 0
	rT = m.G0
	cv = rT - 16
	m.G0 = cv
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(cw)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(cw)+64)) = cu
	lo = 15
	lp = Fn26476(m, l2-lo, cu)
	a = m.M
	lq = l2 - lp
	eI = cw + 72
	Fn26668(m, l1, lp, lq, eI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = eI
	*(*uint16)(unsafe.Add(a, uint32(eI+lq<<1))) = uint16(cu)
	rU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	lr = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if lr < cu {
		goto ij
	}
	ls = lr >> 5
ik:
	rV = Fn26477(m, l2+lo, ls)
	a = m.M
	lt = rV - l2
	eJ = cw + 104
	Fn26668(m, l1, l2, lt, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+8)) = eJ
	*(*int32)(unsafe.Add(a, uint32(l7))) = 7
	rW = 0
	*(*uint16)(unsafe.Add(a, uint32(eJ+lt<<1))) = uint16(rW)
	m.G0 = cv + 16
	rX = *(*int32)(unsafe.Add(a, uint32(w)))
	rY = *(*int32)(unsafe.Add(a, uint32(rX)+4))
	m.T0[rY].(func(*base.Module, int32))(m, w)
	a = m.M
	rZ = m.ExcPending
	if rZ != 0 {
		goto a
	}
	c = l2
	goto b
ij:
	ls = rU
	goto ik
ae:
	r0 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if ap < 0 {
		goto il
	}
	lu = ap >> 5
im:
	if uint32(I) < uint32(lu) {
		goto in
	}
io:
	goto ii
il:
	lu = r0
	goto im
in:
	if I <= 1023 {
		goto ip
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = I
	r2 = ap | 65504
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(r2)
iq:
	goto io
ip:
	r1 = ap&31 | I<<5
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(r1)
	goto iq
fE:
	*(*int32)(unsafe.Add(a, uint32(eK))) = r9
	J = 0
	goto fH
fF:
	sc = Fn26653(m, eL+132, x+196)
	a = m.M
	sd = m.ExcPending
	if sd != 0 {
		goto a
	}
	goto fG
fI:
	lx = so
	goto fJ
fK:
	eP = sq
	goto fL
fM:
	if uint32(cz) < uint32(eP) {
		goto ir
	}
	eQ = 65535
is:
	st = base.B2i32(eQ == 40)
	if eQ == 40 {
		goto it
	}
	lA = cy
iu:
	lB = st
	lC = lA
	goto fN
ir:
	sr = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if eO&2 != 0 {
		goto iv
	}
	lz = sr
iw:
	ss = int32(*(*uint16)(unsafe.Add(a, uint32(lz+ly))))
	eQ = ss
	goto is
iv:
	lz = l1 + 6
	goto iw
it:
	lA = cz + 1
	goto iu
fO:
	sF = 2
	*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(sF)
	goto fR
fP:
	lG = lF&31 | cA<<5
	goto fQ
fS:
	K = sC
	goto fT
fU:
	lI = sM
	goto fV
ix:
	aq = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if K != 0 {
		goto af
	}
	if aq&1 == 0 {
		goto af
	}
	Fn26679(m, l4)
	a = m.M
iy:
	tg = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	th = Fn25195(m, tg, y, l7)
	a = m.M
	ti = m.ExcPending
	if ti != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+222)) = uint16(th)
	tj = Fn26628(m, l4, b+222, 0, 1)
	a = m.M
	tk = m.ExcPending
	if tk != 0 {
		goto a
	}
	tl = Fn26647(m, b+76)
	a = m.M
	tm = m.ExcPending
	if tm != 0 {
		goto a
	}
	i = d
	j = e
	k = f
	l = g
	goto c
fW:
	u = Fn25405(m, 84)
	a = m.M
	sR = m.ExcPending
	if sR != 0 {
		goto a
	}
	if u != 0 {
		goto iz
	}
iA:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = lD
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 23944180
	*(*int32)(unsafe.Add(a, uint32(y))) = 23944132
	sY = *(*int32)(unsafe.Add(a, uint32(l7)))
	if sY <= 0 {
		goto ix
	}
	cB = 0
	sZ = m.G0
	cC = sZ - 16
	m.G0 = cC
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(cD)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(cD)+64)) = cB
	lJ = 15
	lK = Fn26476(m, l2-lJ, cB)
	a = m.M
	lL = l2 - lK
	eS = cD + 72
	Fn26668(m, l1, lK, lL, eS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+12)) = eS
	*(*uint16)(unsafe.Add(a, uint32(eS+lL<<1))) = uint16(cB)
	s0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	lM = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if lM < cB {
		goto iB
	}
	lN = lM >> 5
iC:
	s1 = Fn26477(m, l2+lJ, lN)
	a = m.M
	lO = s1 - l2
	eT = cD + 104
	Fn26668(m, l1, l2, lO, eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+8)) = eT
	*(*int32)(unsafe.Add(a, uint32(l7))) = 7
	s2 = 0
	*(*uint16)(unsafe.Add(a, uint32(eT+lO<<1))) = uint16(s2)
	m.G0 = cC + 16
	s3 = *(*int32)(unsafe.Add(a, uint32(y)))
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)+4))
	m.T0[s4].(func(*base.Module, int32))(m, y)
	a = m.M
	s5 = m.ExcPending
	if s5 != 0 {
		goto a
	}
	goto f1
iz:
	sS = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	sT = *(*int32)(unsafe.Add(a, uint32(sS)+56))
	sU = 2
	*(*uint16)(unsafe.Add(a, uint32(u)+12)) = uint16(sU)
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 23943676
	*(*int32)(unsafe.Add(a, uint32(u))) = 23943628
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 24307284
	sV = Fn26653(m, u+8, b+76)
	a = m.M
	sW = m.ExcPending
	if sW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+80)) = sT
	*(*int32)(unsafe.Add(a, uint32(u)+72)) = 0
	sX = 256
	*(*uint16)(unsafe.Add(a, uint32(u)+76)) = uint16(sX)
	goto iA
iB:
	lN = s0
	goto iC
fX:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 7
	goto fY
fZ:
	lT = s8
	goto f0
af:
	td = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aq < 0 {
		goto iD
	}
	lV = aq >> 5
iE:
	if uint32(K) < uint32(lV) {
		goto iF
	}
iG:
	goto iy
iD:
	lV = td
	goto iE
iF:
	if K <= 1023 {
		goto iH
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = K
	tf = aq | 65504
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(tf)
iI:
	goto iG
iH:
	te = aq&31 | K<<5
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(te)
	goto iI
ba:
	l8 = to
	goto bb
}
func Fn25198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cg, mj, mk, c, r, ml, aI, e6, mm, mn, e7, ch, e8, mo, e9, fa int32
	var mp, fb, fc, mq, fd, fe, ci, mr, ms, mt, mu, mv, I, mw, ff, mx int32
	var my, mz, D, mA, aJ, fg, mB, mC, fh, cj, fi, mD, fj, fk, mE, fl int32
	var fm, mF, fn, fo, aK, mG, mH, mI, mJ, mK, mL, aa, mM, ck, cl, mN int32
	var fp, fq, mO, fr, k, aL, aM, cm, b, J, R, p, mP, mQ, cn, fs int32
	var mR, ft, mS, fu, aN, S, co, mT, cp, fv, cq, fw, fx, mU, fy, cr int32
	var fz, fA, ak, fB, cs, mV, fC, ct, mW, fD, aO, fE, fF, cu, fG, mX int32
	var cv, fH, fI, fJ, cw, fK, aP, mY, fL, fM, aQ, fN, fO, al, ab, fP int32
	var mZ, cx, aR, fQ, fR, cy, fS, am, m0, fT, m1, cz, cA, fU, fV, cB int32
	var fW, cC, fX, fY, fZ, f0, f1, an, ac, m2, cD, f2, m3, f3, m4, ad int32
	var cE, m5, cF, f4, f5, cG, ao, m6, cH, f6, m7, f7, m8, ae, cI, m9 int32
	var cJ, f8, i, cK, na, nb, nc, nd, f9, ne, nf, ng, nh, E, ni, nj int32
	var cL, ga, gb, cM, nk, aS, aT, nl, gc, nm, gd, aU, nn, cN, cO, no int32
	var ge, np, cP, nq, gf, gg, gh, nr, gi, ns, gj, gk, nt, nu, nv, nw int32
	var nx, ny, cQ, nz, nA, aV, cR, nB, gl, gm, nC, nD, nE, aW, nF, cS int32
	var gn, gp, cT, nG, aX, aY, nH, gq, nI, gr, aZ, nJ, cU, cV, nK, gs int32
	var nL, cW, nM, gt, gu, gv, nN, gw, nO, nP, a0, nQ, a1, gx, gy, gz int32
	var cX, nR, gA, gB, nS, gC, cY, nT, nU, nV, nW, nX, nY, nZ, a2, n0 int32
	var a3, gD, gE, gF, cZ, n1, gG, gH, n2, gI, c0, n3, ap, c1, n4, n5 int32
	var n6, n7, n8, n9, oa, gJ, ob, gK, oc, c2, od, oe, of, og, oh, gL int32
	var oi, c3, oj, ok, ol, om, on, gM, gN, l, oo, gO, gP, op, oq, c4 int32
	var or, os, ot, ou, ov, gQ, ow, c5, ox, oy, oz, oA, gR, oB, oC, gS int32
	var oD, oE, oF, v, oG, c6, oH, oI, oJ, oK, oL, oM, oN, oO, c7, oP int32
	var f, a4, w, oQ, c8, oR, a5, gT, gU, a6, oS, oT, oU, c9, a7, oV int32
	var oW, oX, x, oY, da, oZ, a8, gV, gW, gX, o0, o1, o2, y, o3, db int32
	var o4, a9, gY, gZ, g0, o5, o6, o7, z, o8, dc, o9, ba, g1, g2, g3 int32
	var pa, pb, pc, T, dd, g4, aq, bb, pd, g5, g6, pe, g7, bc, g8, g9 int32
	var de, ha, hb, hc, hd, df, he, hf, hg, pf, hh, dg, hi, bd, pg, hj int32
	var hk, ph, hl, be, hm, hn, dh, ho, hp, hq, hr, di, hs, pi, pj, e int32
	var ht, hu, pk, pl, pm, dj, hv, pn, F, po, hw, pp, hx, hy, hz, pq int32
	var pr, t, ps, bf, dk, pt, hA, pu, dl, hB, pv, hC, pw, ar, as, U int32
	var hD, hE, hF, dm, hG, hH, px, hI, hJ, hK, hL, af, hM, bg, py, hN int32
	var pz, dn, hO, at, V, do, hP, au, bh, bi, pA, hQ, hR, pB, hS, bj int32
	var hT, hU, dp, hV, hW, hX, hY, dq, hZ, h0, h1, pC, h2, dr, h3, bk int32
	var bl, pD, h4, h5, pE, h6, bm, h7, h8, ds, h9, ia, ib, ic, dt, id int32
	var pF, pG, du, ie, pH, ig, ih, pI, ii, ag, K, av, pJ, pK, ij, pL int32
	var dv, ik, pM, il, pN, bn, pO, bo, im, in, io, dw, pP, ip, iq, pQ int32
	var ir, dx, pR, pS, is, dy, bp, pT, bq, it, iu, iv, dz, pU, iw, ix int32
	var pV, iy, dA, pW, pX, dB, iz, pY, iA, pZ, p0, br, p1, bs, iB, iC int32
	var iD, dC, p2, iE, iF, p3, iG, dD, p4, p5, p6, p7, p8, bt, p9, bu int32
	var iH, iI, iJ, dE, qa, iK, iL, qb, iM, dF, qc, iN, qd, qe, bv, qf int32
	var bw, iO, iP, iQ, dG, qg, iR, iS, qh, iT, dH, qi, dI, qj, qk, ql int32
	var qm, qn, bx, qo, by, iU, iV, iW, dJ, qp, iX, iY, qq, iZ, dK, qr int32
	var qs, qt, qu, bz, qv, bA, i0, i1, i2, dL, qw, i3, i4, qx, i5, dM int32
	var qy, qz, i6, dN, i7, i8, bB, qA, bC, i9, ja, jb, dO, qB, jc, jd int32
	var qC, je, dP, qD, qE, jf, jg, dQ, dR, jh, bD, ji, jj, bE, jk, jl int32
	var dS, jm, dT, jn, qF, jo, qG, dU, aw, bF, qH, jp, jq, qI, jr, bG int32
	var js, jt, dV, ju, jv, jw, jx, dW, jy, jz, qJ, jA, dX, jB, bH, qK int32
	var jC, jD, qL, jE, bI, jF, jG, dY, jH, jI, jJ, jK, dZ, jL, qM, qN int32
	var qO, d0, d1, jM, jN, jO, qP, bJ, jP, jQ, bK, jR, ax, d2, qQ, qR int32
	var qS, d3, d4, ay, bL, qT, jS, jT, qU, jU, bM, jV, jW, d5, jX, jY int32
	var jZ, j0, d6, j1, j2, qV, j3, d7, j4, bN, qW, j5, j6, qX, j7, bO int32
	var j8, j9, d8, ka, kb, kc, kd, d9, ke, qY, kf, qZ, kg, kh, A, bP int32
	var g, h, ea, ki, kj, eb, q0, q1, kk, bQ, q2, q3, kl, q4, q5, q6 int32
	var km, kn, q7, q8, q9, ra, rb, rc, rd, re, ko, kp, ec, ah, rf, ed int32
	var ee, rg, ef, kq, G, kr, ks, kt, W, eg, ku, rh, ri, az, eh, rj int32
	var aA, rk, rl, rm, aB, rn, ro, rp, rq, kv, kw, rr, kx, ky, bR, rs int32
	var kz, kA, ei, ai, rt, ej, ek, ru, el, kB, H, kC, kD, kE, X, em int32
	var kF, rv, rw, aC, en, rx, aD, ry, rz, rA, aE, rB, rC, rD, rE, kG int32
	var kH, rF, kI, kJ, bS, rG, rH, bT, rI, bU, kK, kL, kM, eo, rJ, kN int32
	var kO, rK, kP, ep, rL, kQ, aF, rM, rN, bV, rO, bW, kR, kS, kT, eq int32
	var rP, kU, kV, rQ, kW, er, rR, es, bX, kX, Y, kY, bY, rS, rT, et int32
	var rU, rV, kZ, rW, rX, k0, rY, rZ, k1, eu, k2, k3, ev, ew, k4, r0 int32
	var r1, k5, k6, ex, d, r2, r3, bZ, r4, b0, k7, k8, k9, ey, r5, la int32
	var lb, r6, lc, ez, r7, eA, b1, eB, r8, r9, sa, sb, sc, sd, eC, se int32
	var sf, ld, le, b2, sg, lf, lg, sh, lh, li, lj, si, lk, eD, ll, b3 int32
	var sj, sk, lm, ln, lo, sl, lp, sm, lq, sn, so, sp, sq, lr, ls, lt int32
	var sr, lu, ss, st, su, sv, sw, lv, lw, sx, lx, ly, sy, lz, sz, sA int32
	var sB, sC, lA, lB, sD, sE, sF, B, sG, sH, sI, sJ, sK, sL, eE, sM int32
	var sN, sO, b4, sP, b5, lC, lD, lE, eF, sQ, lF, lG, sR, lH, eG, sS int32
	var sT, sU, sV, b6, b7, sW, q, sX, sY, sZ, s0, L, N, O, P, eH int32
	var eI, b8, b9, ca, eJ, eK, s1, lI, lJ, lK, s2, eL, s3, lL, s4, s5 int32
	var s6, s7, s8, s9, eM, ta, tb, tc, td, eN, te, tf, tg, th, lM, ti int32
	var tj, tk, eO, eP, tl, s, Z, C, eQ, eR, cb, aj, eS, tm, tn, to int32
	var u, eT, lN, tp, lO, tq, lP, aG, eU, eV, tr, ts, tt, eW, tu, lQ int32
	var tv, tw, tx, lR, lS, lT, lU, lV, ty, lW, cc, eX, tz, lX, cd, eY int32
	var lY, tA, tB, lZ, tC, tD, tE, eZ, tF, tG, tH, tI, l5, l6, l7, l8 int32
	var l9, tJ, ma, ce, e0, tK, mb, cf, mc, tL, tM, md, me, mf, aH, e1 int32
	var tN, tO, tP, e2, tQ, mg, tR, mh, tS, tT, tU, mi, tV, tW, n, o int32
	var j, tX, tY, tZ, t0, e3, e4, e5 int32
	var Q int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nw, nz, nC, n4, n6, n8, oM, oS, o0, o5, pa, q0, q2, sj, sJ, sX
	_, _, _, _ = sZ, tG, tX, tZ
	cg = 0
	mj = *(*int32)(unsafe.Add(a, uint32(l4)))
	if mj <= cg {
		goto ay
	}
az:
	return
ay:
	mk = m.G0
	c = mk - 208
	m.G0 = c
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = -1
	r = l0 + 4
	ml = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ml != 0 {
		goto F
	}
aA:
	mv = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < mv {
		e3 = l0
		e4 = l3
		e5 = c
		goto G
	}
	I = l0 + 28
	Fn27001(m, I)
	a = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if ff != 0 {
		goto aB
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	D = l0 + 140
	mA = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if mA != 0 {
		goto H
	}
aD:
	mK = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	Fn26386(m, mK)
	a = m.M
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	aa = Fn25405(m, 16)
	a = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	if aa == 0 {
		goto aE
	}
	ck = l0 + 164
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = ck
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = D
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(aa))) = 23944280
	mN = 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+376)) = uint16(mN)
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = aa
	fp = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(fp)
	fq = 24307284
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = fq
	mO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fr = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = cl
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(fp)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fq
	if fr < cl {
		goto aF
	}
	k = fr >> 5
aG:
	if 0 < k {
		goto aH
	}
	eJ = 1
	eK = cg
aI:
	s1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	lI = int32(*(*int16)(unsafe.Add(a, uint32(c)+16)))
	if lI < 0 {
		goto aJ
	}
	lJ = lI >> 5
aK:
	if lJ <= 0 {
		eO = eJ
		eP = eK
		goto n
	}
	lK = Fn25405(m, 64)
	a = m.M
	s2 = m.ExcPending
	if s2 != 0 {
		goto a
	}
	if lK != 0 {
		goto aL
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < s5 {
		n = l0
		o = l3
		j = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	n = l0
	o = l3
	j = c
b:
	tX = Fn26647(m, j+12)
	a = m.M
	tY = m.ExcPending
	if tY != 0 {
		goto a
	}
	tZ = Fn26647(m, j+76)
	a = m.M
	t0 = m.ExcPending
	if t0 != 0 {
		goto a
	}
	e3 = n
	e4 = o
	e5 = j
G:
	m.G0 = e5 + 208
	base.MemoryCopy(m, e4, e3 - -64, int32(72))
	goto az
F:
	aI = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aI < e6 {
		goto aM
	}
	ci = aI
aN:
	if ci != 0 {
		goto aO
	}
aP:
	mu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if mu != 0 {
		goto F
	}
	goto aA
aM:
	mm = *(*int32)(unsafe.Add(a, uint32(r)+12))
	mn = *(*int32)(unsafe.Add(a, uint32(0+mm)))
	e7 = e6 - 1
	if e7 != 0 {
		goto aQ
	}
	fe = e7
aR:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = fe
	ci = mn
	goto aN
aQ:
	ch = aI
	e8 = aI
aS:
	mo = *(*int32)(unsafe.Add(a, uint32(r)+12))
	e9 = mo + ch
	fa = 4
	mp = *(*int32)(unsafe.Add(a, uint32(e9+fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = mp
	fb = 1
	fc = e8 + fb
	mq = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fd = mq - fb
	if fc < fd {
		ch = ch + fa
		e8 = fc
		goto aS
	}
	fe = fd
	goto aR
aO:
	mr = Fn25121(m, ci)
	a = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	Fn24872(m, mr)
	a = m.M
	mt = m.ExcPending
	if mt == 0 {
		goto aP
	}
a:
	return
aB:
	mx = Fn26540(m, ff)
	a = m.M
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	Fn24872(m, mx)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	goto aC
H:
	aJ = 0
	fg = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if aJ < fg {
		goto aT
	}
	aK = aJ
aU:
	if aK != 0 {
		goto aV
	}
aW:
	mJ = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if mJ != 0 {
		goto H
	}
	goto aD
aT:
	mB = *(*int32)(unsafe.Add(a, uint32(D)+12))
	mC = *(*int32)(unsafe.Add(a, uint32(0+mB)))
	fh = fg - 1
	if fh != 0 {
		goto aX
	}
	fo = fh
aY:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = fo
	aK = mC
	goto aU
aX:
	cj = aJ
	fi = aJ
aZ:
	mD = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fj = mD + cj
	fk = 4
	mE = *(*int32)(unsafe.Add(a, uint32(fj+fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = mE
	fl = 1
	fm = fi + fl
	mF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fn = mF - fl
	if fm < fn {
		cj = cj + fk
		fi = fm
		goto aZ
	}
	fo = fn
	goto aY
aV:
	mG = *(*int32)(unsafe.Add(a, uint32(aK)))
	mH = *(*int32)(unsafe.Add(a, uint32(mG)+4))
	m.T0[mH].(func(*base.Module, int32))(m, aK)
	a = m.M
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	goto aW
aE:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	e3 = l0
	e4 = l3
	e5 = c
	goto G
o:
	cb = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if 0 < cb {
		goto a0
	}
a1:
	Fn27001(m, D)
	a = m.M
	tL = m.ExcPending
	if tL != 0 {
		goto a
	}
	tM = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if tM == 0 {
		goto I
	}
	md = *(*int32)(unsafe.Add(a, uint32(s)+60))
	me = 0
	if base.B2i32(md == me)&eQ == me {
		goto a2
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65558
I:
	if 0 < cb {
		goto a4
	}
J:
	tR = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if tR != 1 {
		n = s
		o = Z
		j = C
		goto b
	}
	mh = 0
	tS = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if tS <= mh {
		mi = mh
		goto a5
	}
	tT = *(*int32)(unsafe.Add(a, uint32(I)+12))
	tU = *(*int32)(unsafe.Add(a, uint32(tT+0)))
	mi = tU
a5:
	tV = int32(*(*uint16)(unsafe.Add(a, uint32(mi)+4)))
	if 31 < uint32(tV) {
		n = s
		o = Z
		j = C
		goto b
	}
	Fn27010(m, I, 0)
	a = m.M
	tW = m.ExcPending
	if tW != 0 {
		goto a
	}
	n = s
	o = Z
	j = C
	goto b
n:
	tl = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < tl {
		n = l0
		o = l3
		j = c
		goto b
	}
	s = l0
	Z = l3
	C = c
	eQ = eO
	eR = eP
	goto o
a6:
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if eN == 0 {
		eO = b9
		eP = ca
		goto n
	}
	te = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if te == 0 {
		goto a7
	}
	Fn27008(m, r, eN, 0, l4)
	a = m.M
	tg = m.ExcPending
	if tg != 0 {
		goto a
	}
a8:
	th = *(*int32)(unsafe.Add(a, uint32(l4)))
	if th <= 0 {
		s = l0
		Z = l3
		C = c
		eQ = b9
		eR = ca
		goto o
	}
	lM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if lM != 0 {
		goto a9
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	eO = b9
	eP = ca
	goto n
aF:
	k = mO
	goto aG
aH:
	aL = l0 + 104
	aM = l0 + 72
	cm = l1 + 6
	b = 0
	J = 1
	R = cg
	p = -1
bb:
	mP = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < mP {
		eH = J
		eI = R
		b8 = p
		goto K
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cn = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if cn < 0 {
		goto bc
	}
	fs = cn >> 5
bd:
	if uint32(b) < uint32(fs) {
		goto be
	}
	fu = 65535
bf:
	aN = b + 1
	S = fu & 65535
	co = 0
	if S < co {
		cp = co
		goto L
	}
	if uint32(S) <= 255 {
		goto bg
	}
	if 27 < uint32(S-8206) {
		cp = co
		goto L
	}
	cp = base.B2i32(uint32(S-8232) < 4294967272)
L:
	fv = cp
bh:
	if fv != 0 {
		goto bi
	}
	if S == 59 {
		goto bj
	}
	if S == 35 {
		goto bk
	}
	al = R + 1
	if k < b+3 {
		goto M
	}
	ab = 2
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if fP&1 != 0 {
		an = 255
		goto m
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cx = base.I32_extend16_s(fP)
	if cx < 0 {
		goto bl
	}
	aR = cx >> 5
bm:
	if b < aR {
		goto bn
	}
	fQ = aR
bo:
	fR = 0
	if fR <= b {
		goto bp
	}
	cy = fR
bq:
	fS = aR - cy
	if ab < fS {
		goto br
	}
	am = fS
bs:
	m0 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fT = 23944358
	m1 = base.B2i32(am < ab)
	cz = base.B2i32(ab < am) - m1
	if am < ab {
		goto bt
	}
	cA = ab
bu:
	if cA <= 0 {
		an = cz
		goto m
	}
	if cx&2 != 0 {
		goto bv
	}
	fU = m0
bw:
	fV = cy<<1 + fU
	if fV == fT {
		an = cz
		goto m
	}
	cB = fV
	fW = cA + 1
	cC = fT
bx:
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(cB))))
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(cC))))
	if fX == fY {
		goto by
	}
	an = int32(uint32(fX-fY)>>15) | 1
m:
	if base.I32_extend8_s(an) != 0 {
		goto M
	}
	ac = b + 2
	m2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cD = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if cD < 0 {
		goto bz
	}
	f2 = cD >> 5
bA:
	if uint32(ac) < uint32(f2) {
		goto bB
	}
	ad = 65535
bC:
	cE = 0
	if ad < cE {
		cF = cE
		goto N
	}
	if uint32(ad) <= 255 {
		goto bD
	}
	if 27 < uint32(ad-8206) {
		cF = cE
		goto N
	}
	cF = base.B2i32(uint32(ad-8232) < 4294967272)
N:
	f4 = cF
bE:
	if f4 == 0 {
		i = ac
		goto p
	}
	if k <= ac {
		i = ac
		goto p
	}
	f5 = ac
	cG = b<<1 + 6
bF:
	ao = f5 + 1
	m6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cH = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if cH < 0 {
		goto bG
	}
	f6 = cH >> 5
bH:
	if uint32(ao) < uint32(f6) {
		goto bI
	}
	ae = 65535
bJ:
	cI = 0
	if ae < cI {
		cJ = cI
		goto O
	}
	if uint32(ae) <= 255 {
		goto bK
	}
	if 27 < uint32(ae-8206) {
		cJ = cI
		goto O
	}
	cJ = base.B2i32(uint32(ae-8232) < 4294967272)
O:
	f8 = cJ
bL:
	if f8 == 0 {
		i = ao
		goto p
	}
	if ao < k {
		f5 = ao
		cG = cG + 2
		goto bF
	}
	i = ao
p:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = i
	if J&255 != 0 {
		goto P
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if cK == 0 {
		goto P
	}
	na = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if na == 0 {
		goto bM
	}
	Fn27008(m, r, cK, 0, l4)
	a = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
bN:
	nd = *(*int32)(unsafe.Add(a, uint32(l4)))
	if nd <= 0 {
		goto Q
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if f9 == 0 {
		goto Q
	}
	ne = Fn25121(m, f9)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	Fn24872(m, ne)
	a = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
P:
	nh = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	E = Fn25090(m, l1, c+144, nh, l4)
	a = m.M
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	nj = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if nj == i {
		goto R
	}
	cL = c + 144
	ga = 0
	gb = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	cM = base.I32_extend16_s(gb)
	if gb&17 != 0 {
		aS = ga
		goto S
	}
	if cM&2 != 0 {
		aS = l1 + 6
		goto S
	}
	nk = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aS = nk
S:
	aT = *(*int32)(unsafe.Add(a, uint32(cL)))
	nl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cM < 0 {
		goto bO
	}
	gc = cM >> 5
bP:
	nm = Fn25707(m, aS+aT<<1, gc-aT)
	a = m.M
	gd = nm - aS
	aU = gd >> 1
	*(*int32)(unsafe.Add(a, uint32(cL))) = aU
	nn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cN = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if cN < 0 {
		goto bQ
	}
	cO = cN >> 5
bR:
	if cO != aU {
		goto bS
	}
	gg = ga
	gh = aT
bT:
	*(*int32)(unsafe.Add(a, uint32(cL))) = gh
	if gg == 0 {
		goto R
	}
	nr = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if nr == 0 {
		goto bU
	}
	ny = 59
	*(*uint16)(unsafe.Add(a, uint32(c)+140)) = uint16(ny)
	cQ = 0
	nz = Fn26644(m, c+12, cQ, cQ, c+140, cQ, 1)
	a = m.M
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	aV = 0
	cR = E + 4
	nB = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	gl = int32(*(*int16)(unsafe.Add(a, uint32(cR)+4)))
	if gl < aV {
		goto bV
	}
	gm = gl >> 5
bW:
	nC = Fn26684(m, c+12, aV, aV, cR, aV, gm)
	a = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	c1 = p
T:
	n4 = Fn26647(m, E+132)
	a = m.M
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	n6 = Fn26647(m, E+68)
	a = m.M
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	n8 = Fn26647(m, E+4)
	a = m.M
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	Fn24872(m, E)
	a = m.M
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	gJ = c1
bX:
	ob = *(*int32)(unsafe.Add(a, uint32(c)+144))
	L = ob
	N = 1
	O = al
	P = gJ
f:
	if L < k {
		b = L
		J = N
		R = O
		p = P
		goto bb
	}
	eH = N
	eI = O
	b8 = P
K:
	b9 = base.B2i32(b8 != 1)
	ca = base.B2i32(eI == b8)
	if eH&255 == 0 {
		goto a6
	}
	eJ = b9
	eK = ca
	goto aI
bc:
	fs = mQ
	goto bd
be:
	mR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cn&2 != 0 {
		goto bY
	}
	ft = mR
bZ:
	mS = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1+ft))))
	fu = mS
	goto bf
bY:
	ft = cm
	goto bZ
bg:
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[62]))))
	fv = int32(uint32(mT)>>2) & 1
	goto bh
bi:
	L = aN
	N = J
	O = R
	P = p
	goto f
bj:
	L = aN
	N = J
	O = R
	P = p
	goto f
bk:
	cq = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	fw = cq >> 5
	fx = 10
	if b <= -2 {
		goto b0
	}
	fy = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cq < 0 {
		goto b1
	}
	cr = fw
b2:
	if aN < cr {
		goto b3
	}
	fz = cr
b4:
	fA = fy
	ak = fz
b5:
	if cq < 0 {
		goto b6
	}
	fB = fw
b7:
	cs = fB - ak
	mV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if fC&2 != 0 {
		goto b8
	}
	ct = mV
b9:
	mW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fD = base.I32_extend16_s(fC)
	if fD < 0 {
		goto ca
	}
	aO = fD >> 5
cb:
	if ak < aO {
		goto cc
	}
	fE = aO
cd:
	fF = 0
	if fF <= ak {
		goto ce
	}
	cu = fF
cf:
	fG = 0
	mX = m.G0
	cv = mX - 16
	m.G0 = cv
	*(*uint16)(unsafe.Add(a, uint32(cv)+14)) = uint16(fx)
	fH = aO - cu
	if cs < fH {
		goto cg
	}
	fI = fH
ch:
	fJ = 0
	if fJ <= cs {
		goto ci
	}
	cw = fJ
cj:
	if cw <= 0 {
		aQ = fG
		goto U
	}
	fK = cw << 1
	aP = ct + cu<<1
ck:
	mY = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	if fx == mY {
		goto cl
	}
	fL = 2
	fM = fK - fL
	if fM != 0 {
		fK = fM
		aP = aP + fL
		goto ck
	}
	aQ = fG
U:
	m.G0 = cv + 16
	if aQ != 0 {
		goto cm
	}
	fN = -1
cn:
	fO = fN + 1
	if fO != 0 {
		L = fO
		N = J
		O = R
		P = p
		goto f
	}
	eH = J
	eI = R
	b8 = p
	goto K
b0:
	mU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fA = mU
	ak = 0
	goto b5
b1:
	cr = fy
	goto b2
b3:
	fz = aN
	goto b4
b6:
	fB = fA
	goto b7
b8:
	ct = l1 + 6
	goto b9
ca:
	aO = mW
	goto cb
cc:
	fE = ak
	goto cd
ce:
	cu = fE
	goto cf
cg:
	fI = cs
	goto ch
ci:
	cw = fI
	goto cj
cl:
	aQ = aP
	goto U
cm:
	fN = (aQ - ct) >> 1
	goto cn
M:
	if J&255 == 0 {
		goto q
	}
	gK = Fn25405(m, 64)
	a = m.M
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	if gK != 0 {
		goto co
	}
	ol = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ol {
		n = l0
		o = l3
		j = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	n = l0
	o = l3
	j = c
	goto b
bl:
	aR = mZ
	goto bm
bn:
	fQ = b
	goto bo
bp:
	cy = fQ
	goto bq
br:
	am = ab
	goto bs
bt:
	cA = am
	goto bu
bv:
	fU = l1 + 6
	goto bw
by:
	fZ = 2
	f0 = 1
	f1 = fW - f0
	if f0 < f1 {
		cB = cB + fZ
		fW = f1
		cC = cC + fZ
		goto bx
	}
	an = cz
	goto m
bz:
	f2 = m2
	goto bA
bB:
	m3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cD&2 != 0 {
		goto cp
	}
	f3 = m3
cq:
	m4 = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<1+f3))))
	ad = m4
	goto bC
cp:
	f3 = cm
	goto cq
bD:
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[62]))))
	f4 = int32(uint32(m5)>>2) & 1
	goto bE
bG:
	f6 = m6
	goto bH
bI:
	m7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cH&2 != 0 {
		goto cr
	}
	f7 = m7
cs:
	m8 = int32(*(*uint16)(unsafe.Add(a, uint32(f7+cG))))
	ae = m8
	goto bJ
cr:
	f7 = cm
	goto cs
bK:
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[62]))))
	f8 = int32(uint32(m9)>>2) & 1
	goto bL
bM:
	Fn27004(m, r, cK, l4)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	goto bN
R:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = -1
	nE = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aW = Fn25094(m, l1, c+144, nE, c+140, 0)
	a = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	if aW != 0 {
		goto ct
	}
	a2 = 0
	n0 = m.G0
	a3 = n0 - 16
	m.G0 = a3
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = a2
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = i
	gD = 15
	gE = Fn26476(m, i-gD, a2)
	a = m.M
	gF = i - gE
	cZ = l0 + 72
	Fn26668(m, l1, gE, gF, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = cZ
	*(*uint16)(unsafe.Add(a, uint32(cZ+gF<<1))) = uint16(a2)
	n1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gG = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if gG < a2 {
		goto cu
	}
	gH = gG >> 5
cv:
	n2 = Fn26477(m, i+gD, gH)
	a = m.M
	gI = n2 - i
	c0 = l0 + 104
	Fn26668(m, l1, i, gI, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65569
	n3 = 0
	*(*uint16)(unsafe.Add(a, uint32(c0+gI<<1))) = uint16(n3)
	m.G0 = a3 + 16
	ap = p
r:
	if E == 0 {
		gJ = ap
		goto bX
	}
	c1 = ap
	goto T
bO:
	gc = nl
	goto bP
bQ:
	cO = nn
	goto bR
bS:
	if uint32(aU) < uint32(cO) {
		goto cw
	}
	cP = 65535
cx:
	nq = base.B2i32(cP == 59)
	if cP == 59 {
		goto cy
	}
	gf = aT
cz:
	gg = nq
	gh = gf
	goto bT
cw:
	no = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cN&2 != 0 {
		goto cA
	}
	ge = no
cB:
	np = int32(*(*uint16)(unsafe.Add(a, uint32(ge+gd))))
	cP = np
	goto cx
cA:
	ge = l1 + 6
	goto cB
cy:
	gf = aU + 1
	goto cz
bU:
	gi = 0
	ns = *(*int32)(unsafe.Add(a, uint32(E)+12))
	gj = int32(*(*int16)(unsafe.Add(a, uint32(E)+8)))
	if gj < gi {
		goto cC
	}
	gk = gj >> 5
cD:
	nt = Fn26686(m, c+12, E+4, gi, gk)
	a = m.M
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	nv = 59
	*(*uint16)(unsafe.Add(a, uint32(c)+140)) = uint16(nv)
	nw = Fn26628(m, nt, c+140, 0, 1)
	a = m.M
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	c1 = p
	goto T
cC:
	gk = ns
	goto cD
bV:
	gm = nB
	goto bW
ct:
	cS = c + 144
	gn = 0
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	cT = base.I32_extend16_s(gp)
	if gp&17 != 0 {
		aX = gn
		goto V
	}
	if cT&2 != 0 {
		aX = l1 + 6
		goto V
	}
	nG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aX = nG
V:
	aY = *(*int32)(unsafe.Add(a, uint32(cS)))
	nH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cT < 0 {
		goto cE
	}
	gq = cT >> 5
cF:
	nI = Fn25707(m, aX+aY<<1, gq-aY)
	a = m.M
	gr = nI - aX
	aZ = gr >> 1
	*(*int32)(unsafe.Add(a, uint32(cS))) = aZ
	nJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cU = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if cU < 0 {
		goto cG
	}
	cV = cU >> 5
cH:
	if cV != aZ {
		goto cI
	}
	gu = gn
	gv = aY
cJ:
	*(*int32)(unsafe.Add(a, uint32(cS))) = gv
	if gu == 0 {
		goto W
	}
	nN = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	gw = 0
	nO = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if base.B2i32(nN == gw) == base.B2i32(nO != gw) {
		goto W
	}
	nP = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if nP != 0 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aW
	ap = al
	goto r
W:
	nX = Fn26540(m, aW)
	a = m.M
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	Fn24872(m, nX)
	a = m.M
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	ap = p
	goto r
cE:
	gq = nH
	goto cF
cG:
	cV = nJ
	goto cH
cI:
	if uint32(aZ) < uint32(cV) {
		goto cL
	}
	cW = 65535
cM:
	nM = base.B2i32(cW == 59)
	if cW == 59 {
		goto cN
	}
	gt = aY
cO:
	gu = nM
	gv = gt
	goto cJ
cL:
	nK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cU&2 != 0 {
		goto cP
	}
	gs = nK
cQ:
	nL = int32(*(*uint16)(unsafe.Add(a, uint32(gs+gr))))
	cW = nL
	goto cM
cP:
	gs = l1 + 6
	goto cQ
cN:
	gt = aZ + 1
	goto cO
cK:
	a0 = 0
	nQ = m.G0
	a1 = nQ - 16
	m.G0 = a1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = a0
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = i
	gx = 15
	gy = Fn26476(m, i-gx, a0)
	a = m.M
	gz = i - gy
	cX = l0 + 72
	Fn26668(m, l1, gy, gz, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = cX
	*(*uint16)(unsafe.Add(a, uint32(cX+gz<<1))) = uint16(a0)
	nR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gA = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if gA < a0 {
		goto cR
	}
	gB = gA >> 5
cS:
	nS = Fn26477(m, i+gx, gB)
	a = m.M
	gC = nS - i
	cY = l0 + 104
	Fn26668(m, l1, i, gC, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = cY
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65559
	nT = 0
	*(*uint16)(unsafe.Add(a, uint32(cY+gC<<1))) = uint16(nT)
	m.G0 = a1 + 16
	nU = Fn26540(m, aW)
	a = m.M
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	Fn24872(m, nU)
	a = m.M
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	ap = p
	goto r
cR:
	gB = nR
	goto cS
cu:
	gH = n1
	goto cv
q:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 23944362
	v = c + 144
	oG = 8
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(oG)
	*(*int32)(unsafe.Add(a, uint32(v))) = 24307284
	c6 = *(*int32)(unsafe.Add(a, uint32(c+140)))
	if c6 == 0 {
		goto cT
	}
	oI = int32(*(*uint16)(unsafe.Add(a, uint32(c6+8))))
	if oI != 0 {
		goto cU
	}
	oK = 136
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = c6
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(oK)
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 5
X:
	oL = Fn26969(m, l1, b, k, v, 0)
	a = m.M
	oM = Fn26647(m, v)
	a = m.M
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	oO = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = oO
	if 0 <= oL {
		goto cV
	}
	pj = m.G0
	e = pj - 224
	m.G0 = e
	ht = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+224)))
	if ht&1 != 0 {
		goto cW
	}
	pm = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	dj = base.I32_extend16_s(ht)
	if dj < 0 {
		goto cX
	}
	hv = dj >> 5
cY:
	if hv == 0 {
		goto Y
	}
	pn = dj & 30
	*(*uint16)(unsafe.Add(a, uint32(l0)+224)) = uint16(pn)
Y:
	F = l0 + 284
	Fn27001(m, F)
	a = m.M
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+220)) = l0
	hw = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+132)) = uint16(hw)
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = 24307284
	*(*int64)(unsafe.Add(a, uint32(e)+204)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = -1
	*(*int64)(unsafe.Add(a, uint32(e)+192)) = -1
	pp = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+212)) = uint16(pp)
	hx = 1
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = hx
	hy = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+316)))
	if hy&hx != 0 {
		goto cZ
	}
	hz = hy & 30
c0:
	*(*uint16)(unsafe.Add(a, uint32(l0)+316)) = uint16(hz)
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = l0
	pq = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+32)) = uint16(pq)
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 24307284
	*(*int64)(unsafe.Add(a, uint32(e)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = -1
	*(*int64)(unsafe.Add(a, uint32(e)+92)) = -1
	pr = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+112)) = uint16(pr)
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = 1
	t = Fn25191(m, e+124, l1, b, k, l4)
	a = m.M
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	bf = e + 28
	dk = e + 128
	pt = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < pt {
		q = b
		goto c
	}
	if k != t {
		goto c1
	}
c2:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = do
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	hP = b - 15
	if do < hP {
		goto c3
	}
	au = do
c4:
	bh = b - au
	bi = l0 + 72
	pA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	hQ = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if hQ&2 != 0 {
		goto c5
	}
	hR = pA
c6:
	pB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hS = base.I32_extend16_s(hQ)
	if hS < 0 {
		goto c7
	}
	bj = hS >> 5
c8:
	if au < bj {
		goto c9
	}
	hT = bj
da:
	hU = 0
	if hU <= au {
		goto db
	}
	dp = hU
dc:
	hV = hR + dp<<1
	if bi == hV {
		goto s
	}
	hW = bj - dp
	if bh < hW {
		goto dd
	}
	hX = hW
de:
	hY = 0
	if hY <= bh {
		goto df
	}
	dq = hY
dg:
	if dq <= 0 {
		goto s
	}
	hZ = dq << 1
	if hZ == 0 {
		goto s
	}
	base.MemoryCopy(m, bi, hV, hZ)
s:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bi
	h0 = 0
	*(*uint16)(unsafe.Add(a, uint32(bi+bh<<1))) = uint16(h0)
	h1 = b + 15
	pC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h2 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if h2 < h0 {
		goto dh
	}
	dr = h2 >> 5
di:
	if h1 < dr {
		goto dj
	}
	h3 = dr
dk:
	bk = h3 - b
	bl = l0 + 104
	pD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h4 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if h4&2 != 0 {
		goto dl
	}
	h5 = pD
dm:
	pE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h6 = base.I32_extend16_s(h4)
	if h6 < 0 {
		goto dn
	}
	bm = h6 >> 5
do:
	if b < bm {
		goto dp
	}
	h7 = bm
dq:
	h8 = 0
	if h8 <= b {
		goto dr
	}
	ds = h8
ds:
	h9 = h5 + ds<<1
	if bl == h9 {
		goto t
	}
	ia = bm - ds
	if bk < ia {
		goto dt
	}
	ib = ia
du:
	ic = 0
	if ic <= bk {
		goto dv
	}
	dt = ic
dw:
	if dt <= 0 {
		goto t
	}
	id = dt << 1
	if id == 0 {
		goto t
	}
	base.MemoryCopy(m, bl, h9, id)
t:
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65547
	pF = 0
	*(*uint16)(unsafe.Add(a, uint32(bl+bk<<1))) = uint16(pF)
	q = b
c:
	sX = Fn26647(m, bf)
	a = m.M
	sY = m.ExcPending
	if sY != 0 {
		goto a
	}
	sZ = Fn26647(m, dk)
	a = m.M
	s0 = m.ExcPending
	if s0 != 0 {
		goto a
	}
	m.G0 = e + 224
	L = q
	N = 0
	O = al
	P = p
	goto f
Z:
	on = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < on {
		n = l0
		o = l3
		j = c
		goto b
	}
	gM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if gM&1 != 0 {
		goto dx
	}
	gN = gM & 30
dy:
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(gN)
	l = Fn25405(m, 1116)
	a = m.M
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	if l == 0 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 23943548
	gO = l + 8
	base.MemoryFill(m, gO, int32(0), int32(1040))
	gP = Fn25405(m, 24)
	a = m.M
	op = m.ExcPending
	if op != 0 {
		goto a
	}
	if gP == 0 {
		goto dA
	}
	c4 = Fn26999(m, gP, 17209, 0, l4)
	a = m.M
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	os = *(*int32)(unsafe.Add(a, uint32(l4)))
	if os <= 0 {
		goto dB
	}
	ot = *(*int32)(unsafe.Add(a, uint32(c4)))
	ou = *(*int32)(unsafe.Add(a, uint32(ot)+4))
	m.T0[ou].(func(*base.Module, int32))(m, c4)
	a = m.M
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
u:
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(l)+1048)) = gQ
	ow = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ow <= gQ {
		goto dC
	}
dD:
	oz = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+1108)) = uint8(oz)
	*(*int32)(unsafe.Add(a, uint32(l)+1104)) = 0
dE:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l
	oD = 61440
	*(*uint16)(unsafe.Add(a, uint32(l)+1110)) = uint16(oD)
	oE = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(oE)+4)) = l
	oF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if oF != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = -117379072
	goto q
dF:
	Fn27008(m, I, c3, 0, l4)
	a = m.M
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	goto Z
co:
	c2 = Fn26640(m, gK, c+12)
	a = m.M
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	oe = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < oe {
		goto dG
	}
	c3 = c2
dH:
	oj = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if oj != 0 {
		goto dF
	}
	Fn27005(m, I, c3, l4)
	a = m.M
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	goto Z
dG:
	of = *(*int32)(unsafe.Add(a, uint32(c2)))
	og = *(*int32)(unsafe.Add(a, uint32(of)+4))
	m.T0[og].(func(*base.Module, int32))(m, c2)
	a = m.M
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	gL = 0
	oi = *(*int32)(unsafe.Add(a, uint32(l4)))
	if gL < oi {
		n = l0
		o = l3
		j = c
		goto b
	}
	c3 = gL
	goto dH
dx:
	gN = 2
	goto dy
dz:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	n = l0
	o = l3
	j = c
	goto b
dA:
	oq = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < oq {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto u
dB:
	*(*int32)(unsafe.Add(a, uint32(gO))) = c4
	goto u
dI:
	*(*int32)(unsafe.Add(a, uint32(l)+1048)) = c5
	*(*int32)(unsafe.Add(a, uint32(c5)+16)) = 15796
	oA = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+1108)) = uint8(oA)
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(l)+1104)) = gR
	oB = *(*int32)(unsafe.Add(a, uint32(l4)))
	if oB <= gR {
		goto dJ
	}
dK:
	goto dE
dC:
	c5 = l + 1052
	Fn26369(m, c5, 15812, 15813, 0, l4)
	a = m.M
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	oy = *(*int32)(unsafe.Add(a, uint32(l4)))
	if oy <= 0 {
		goto dI
	}
	goto dD
dJ:
	oC = *(*int32)(unsafe.Add(a, uint32(l)+1048))
	*(*int32)(unsafe.Add(a, uint32(oC)+20)) = 15796
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(l)+1112)) = gS
	*(*int32)(unsafe.Add(a, uint32(l)+1104)) = gS
	goto dK
cT:
	oH = 2
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(oH)
	goto X
cU:
	oJ = 1
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(oJ)
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = 0
	goto X
cV:
	c7 = 0
	oP = m.G0
	f = oP - 112
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 23944384
	a4 = b + 4
	w = f + 40
	oQ = 8
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(oQ)
	*(*int32)(unsafe.Add(a, uint32(w))) = 24307284
	c8 = *(*int32)(unsafe.Add(a, uint32(f+36)))
	if c8 == c7 {
		goto dL
	}
	a5 = Fn26892(m, c8)
	a = m.M
	gT = int32(*(*uint16)(unsafe.Add(a, uint32(w)+4)))
	if a5 <= 1023 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = a5
	gU = gT | -32
dN:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = c8
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(gU)
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = a5 + 1
dO:
	a6 = Fn26969(m, l1, a4, k, w, f+104)
	a = m.M
	oS = Fn26647(m, w)
	a = m.M
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	oU = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = oU
	if 0 <= a6 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 23944432
	x = f + 40
	oY = 8
	*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(oY)
	*(*int32)(unsafe.Add(a, uint32(x))) = 24307284
	da = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if da == 0 {
		goto dQ
	}
	a8 = Fn26892(m, da)
	a = m.M
	gV = int32(*(*uint16)(unsafe.Add(a, uint32(x)+4)))
	if a8 <= 1023 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = a8
	gW = gV | -32
dS:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = da
	*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(gW)
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = a8 + 1
dT:
	gX = Fn26969(m, l1, a4, k, x, f+104)
	a = m.M
	o0 = Fn26647(m, x)
	a = m.M
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = o2
	if 0 <= gX {
		T = gX
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 23944480
	y = f + 40
	o3 = 8
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(o3)
	*(*int32)(unsafe.Add(a, uint32(y))) = 24307284
	db = *(*int32)(unsafe.Add(a, uint32(f+28)))
	if db == 0 {
		goto dU
	}
	a9 = Fn26892(m, db)
	a = m.M
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	if a9 <= 1023 {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = a9
	gZ = gY | -32
dW:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = db
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(gZ)
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = a9 + 1
dX:
	g0 = Fn26969(m, l1, a4, k, y, 0)
	a = m.M
	o5 = Fn26647(m, y)
	a = m.M
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o7
	if 0 <= g0 {
		T = g0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 23944512
	z = f + 40
	o8 = 8
	*(*uint16)(unsafe.Add(a, uint32(z)+4)) = uint16(o8)
	*(*int32)(unsafe.Add(a, uint32(z))) = 24307284
	dc = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if dc == 0 {
		goto dY
	}
	ba = Fn26892(m, dc)
	a = m.M
	g1 = int32(*(*uint16)(unsafe.Add(a, uint32(z)+4)))
	if ba <= 1023 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ba
	g2 = g1 | -32
d0:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = dc
	*(*uint16)(unsafe.Add(a, uint32(z)+4)) = uint16(g2)
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ba + 1
d1:
	g3 = Fn26969(m, l1, a4, k, z, 0)
	a = m.M
	pa = Fn26647(m, z)
	a = m.M
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	pc = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = pc
	T = g3 | g3>>31
j:
	m.G0 = f + 112
	if 0 <= T {
		goto d2
	}
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = dd
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	g4 = b - 15
	if dd < g4 {
		goto d3
	}
	aq = dd
d4:
	bb = b - aq
	pd = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if g5&2 != 0 {
		goto d5
	}
	g6 = pd
d6:
	pe = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g7 = base.I32_extend16_s(g5)
	if g7 < 0 {
		goto d7
	}
	bc = g7 >> 5
d8:
	if aq < bc {
		goto d9
	}
	g8 = bc
ea:
	g9 = 0
	if g9 <= aq {
		goto eb
	}
	de = g9
ec:
	ha = g6 + de<<1
	if aM == ha {
		goto v
	}
	hb = bc - de
	if bb < hb {
		goto ed
	}
	hc = hb
ee:
	hd = 0
	if hd <= bb {
		goto ef
	}
	df = hd
eg:
	if df <= 0 {
		goto v
	}
	he = df << 1
	if he == 0 {
		goto v
	}
	base.MemoryCopy(m, aM, ha, he)
v:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aM
	hf = 0
	*(*uint16)(unsafe.Add(a, uint32(aM+bb<<1))) = uint16(hf)
	hg = b + 15
	pf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hh = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if hh < hf {
		goto eh
	}
	dg = hh >> 5
ei:
	if hg < dg {
		goto ej
	}
	hi = dg
ek:
	bd = hi - b
	pg = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if hj&2 != 0 {
		goto el
	}
	hk = pg
em:
	ph = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hl = base.I32_extend16_s(hj)
	if hl < 0 {
		goto en
	}
	be = hl >> 5
eo:
	if b < be {
		goto ep
	}
	hm = be
eq:
	hn = 0
	if hn <= b {
		goto er
	}
	dh = hn
es:
	ho = hk + dh<<1
	if aL == ho {
		goto w
	}
	hp = be - dh
	if bd < hp {
		goto et
	}
	hq = hp
eu:
	hr = 0
	if hr <= bd {
		goto ev
	}
	di = hr
ew:
	if di <= 0 {
		goto w
	}
	hs = di << 1
	if hs == 0 {
		goto w
	}
	base.MemoryCopy(m, aL, ho, hs)
w:
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65562
	pi = 0
	*(*uint16)(unsafe.Add(a, uint32(aL+bd<<1))) = uint16(pi)
	L = -1
	N = c7
	O = al
	P = p
	goto f
dL:
	oR = 2
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(oR)
	goto dO
dM:
	gU = gT&31 | a5<<5
	goto dN
dP:
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if 65535 < c9 {
		goto aa
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if a7 < 0 {
		goto aa
	}
	if a7 <= c9 {
		goto ex
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65562
	T = a6
	goto j
ex:
	oV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*uint16)(unsafe.Add(a, uint32(oV)+1110)) = uint16(a7)
	oW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if oW != 0 {
		T = a6
		goto j
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+308)) = uint16(a7)
	oX = c9 + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+310)) = uint16(oX)
	T = a6
	goto j
dQ:
	oZ = 2
	*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(oZ)
	goto dT
dR:
	gW = gV&31 | a8<<5
	goto dS
dU:
	o4 = 2
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(o4)
	goto dX
dV:
	gZ = gY&31 | a9<<5
	goto dW
dY:
	o9 = 2
	*(*uint16)(unsafe.Add(a, uint32(z)+4)) = uint16(o9)
	goto d1
dZ:
	g2 = g1&31 | ba<<5
	goto d0
d2:
	L = T
	N = c7
	O = al
	P = p
	goto f
d3:
	aq = g4
	goto d4
d5:
	g6 = l1 + 6
	goto d6
d7:
	bc = pe
	goto d8
d9:
	g8 = aq
	goto ea
eb:
	de = g8
	goto ec
ed:
	hc = bb
	goto ee
ef:
	df = hc
	goto eg
eh:
	dg = pf
	goto ei
ej:
	hi = hg
	goto ek
el:
	hk = l1 + 6
	goto em
en:
	be = ph
	goto eo
ep:
	hm = b
	goto eq
er:
	dh = hm
	goto es
et:
	hq = bd
	goto eu
ev:
	di = hq
	goto ew
cW:
	hu = l0 + 220
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(hu)+4)))
	if pk&1 != 0 {
		goto ey
	}
ez:
	goto Y
ey:
	pl = 2
	*(*uint16)(unsafe.Add(a, uint32(hu)+4)) = uint16(pl)
	goto ez
cX:
	hv = pm
	goto cY
cZ:
	hz = hw
	goto c0
eA:
	if k <= t {
		goto ab
	}
	if ar&65535 != 60 {
		goto ab
	}
	pG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	du = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if du < 0 {
		goto eB
	}
	ie = du >> 5
eC:
	if uint32(ie) <= uint32(t) {
		goto eD
	}
	pH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if du&2 != 0 {
		goto eE
	}
	ig = pH
eF:
	ih = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1+ig))))
	pI = base.B2i32(ih == 62)
	if ih == 62 {
		goto eG
	}
	ii = 60
eH:
	ag = pI + t
	K = ii
k:
	av = Fn25191(m, e+24, l1, ag, k, l4)
	a = m.M
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	pK = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < pK {
		q = b
		goto c
	}
	if k <= av {
		goto ac
	}
	ij = av - 1
	pL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dv = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if dv < 0 {
		goto eI
	}
	ik = dv >> 5
eJ:
	if uint32(ij) < uint32(ik) {
		goto eK
	}
eL:
	bn = 0
	pO = m.G0
	bo = pO - 16
	m.G0 = bo
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bn
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	im = 15
	in = Fn26476(m, b-im, bn)
	a = m.M
	io = b - in
	dw = l0 + 72
	Fn26668(m, l1, in, io, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = dw
	*(*uint16)(unsafe.Add(a, uint32(dw+io<<1))) = uint16(bn)
	pP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ip = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if ip < bn {
		goto eM
	}
	iq = ip >> 5
eN:
	pQ = Fn26477(m, b+im, iq)
	a = m.M
	ir = pQ - b
	dx = l0 + 104
	Fn26668(m, l1, b, ir, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = dx
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65555
	pR = 0
	*(*uint16)(unsafe.Add(a, uint32(dx+ir<<1))) = uint16(pR)
	m.G0 = bo + 16
	q = b
	goto c
c1:
	hA = t - 1
	pu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dl = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if dl < 0 {
		goto eO
	}
	hB = dl >> 5
eP:
	if uint32(hA) < uint32(hB) {
		goto eQ
	}
	ar = 65535
eR:
	as = 23944538
	U = ar & 65535
	if U&63488 != 55296 {
		goto eS
	}
	hH = int32(*(*uint16)(unsafe.Add(a, _consts[65])))
	if hH == 0 {
		goto eT
	}
	px = 23944540
	if U == hH {
		goto eU
	}
	hJ = int32(*(*uint16)(unsafe.Add(a, _consts[66])))
	if hJ != 0 {
		hK = hJ
		goto ad
	}
	V = 0
g:
	if V != 0 {
		goto eA
	}
	goto c2
eO:
	hB = pu
	goto eP
eQ:
	pv = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if dl&2 != 0 {
		goto eV
	}
	hC = pv
eW:
	pw = int32(*(*uint16)(unsafe.Add(a, uint32(hA<<1+hC))))
	ar = pw
	goto eR
eV:
	hC = l1 + 6
	goto eW
l:
	V = at
	goto g
eS:
	hD = int32(*(*uint16)(unsafe.Add(a, _consts[65])))
	if hD == U {
		at = as
		goto l
	}
	hE = as
	hF = hD
eX:
	if hF == 0 {
		goto eY
	}
	dm = hE + 2
	hG = int32(*(*uint16)(unsafe.Add(a, uint32(dm))))
	if hG != U {
		hE = dm
		hF = hG
		goto eX
	}
	at = dm
	goto l
eY:
	V = 0
	goto g
eT:
	V = 0
	goto g
ad:
	hL = U & 56320
	af = as
	hM = hK
	bg = px
eZ:
	if U != hM {
		goto ae
	}
	if base.B2i32(hL == 55296) == 0 {
		goto e0
	}
	hN = int32(*(*uint16)(unsafe.Add(a, uint32(af+4))))
	if hN&64512 == 56320 {
		dn = hN
		goto af
	}
	at = af + 2
	goto l
eU:
	if U&56320 != 55296 {
		at = as
		goto l
	}
	hI = int32(*(*uint16)(unsafe.Add(a, _consts[66])))
	if hI&64512 != 56320 {
		at = as
		goto l
	}
	hK = hI
	goto ad
e1:
	V = 0
	goto g
af:
	hO = 2
	if dn != 0 {
		af = af + hO
		hM = dn
		bg = bg + hO
		goto eZ
	}
	goto e1
ae:
	pz = int32(*(*uint16)(unsafe.Add(a, uint32(af+4))))
	dn = pz
	goto af
e0:
	if hL != 56320 {
		goto e2
	}
	py = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	if py&64512 == 55296 {
		goto ae
	}
	V = bg
	goto g
e2:
	V = bg
	goto g
c3:
	au = hP
	goto c4
c5:
	hR = l1 + 6
	goto c6
c7:
	bj = pB
	goto c8
c9:
	hT = au
	goto da
db:
	dp = hT
	goto dc
dd:
	hX = bh
	goto de
df:
	dq = hX
	goto dg
dh:
	dr = pC
	goto di
dj:
	h3 = h1
	goto dk
dl:
	h5 = l1 + 6
	goto dm
dn:
	bm = pE
	goto do
dp:
	h7 = b
	goto dq
dr:
	ds = h7
	goto ds
dt:
	ib = bk
	goto du
dv:
	dt = ib
	goto dw
ab:
	switch ar&65535 - 8592 {
	case 0:
		goto e3
	default:
		ag = t
		K = ar
		goto k
	case 2:
		goto e4
	case 4:
		goto e5
	}
eB:
	ie = pG
	goto eC
eD:
	ag = t
	K = 60
	goto k
eE:
	ig = l1 + 6
	goto eF
eG:
	ii = 126
	goto eH
e5:
	ag = t
	K = 126
	goto k
e3:
	ag = t
	K = 60
	goto k
e4:
	ag = t
	K = 62
	goto k
ac:
	pS = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	is = int32(*(*int16)(unsafe.Add(a, uint32(l0)+316)))
	if is < 0 {
		goto e6
	}
	dy = is >> 5
e7:
	if K&65535 == 61 {
		goto e8
	}
	if dy != 0 {
		goto e9
	}
	qz = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	i6 = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	dN = int32(*(*int16)(unsafe.Add(a, uint32(l0)+224)))
	i7 = dN >> 5
	if dN < 0 {
		goto fa
	}
	i8 = i7
fb:
	if qz < i8 {
		goto fc
	}
	jg = i7
	dQ = dN
	dR = i6
fd:
	if dQ < 0 {
		goto fe
	}
	jh = jg
ff:
	if 0 < jh {
		goto fg
	}
fh:
	qP = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	if 0 < qP {
		goto fi
	}
fj:
	kg = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	kh = K & 65535
	if kh == 126 {
		goto ag
	}
	if base.B2i32(kg == 0) != base.B2i32(kh != 62) {
		goto ag
	}
	q = av
	goto c
eI:
	ik = pL
	goto eJ
eK:
	pM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if dv&2 != 0 {
		goto fk
	}
	il = pM
fl:
	pN = int32(*(*uint16)(unsafe.Add(a, uint32(ij<<1+il))))
	if pN == 59 {
		goto ac
	}
	goto eL
fk:
	il = l1 + 6
	goto fl
eM:
	iq = pP
	goto eN
e6:
	dy = pS
	goto e7
e8:
	if dy == 0 {
		goto fm
	}
	pX = *(*int32)(unsafe.Add(a, uint32(e)+136))
	dB = int32(*(*int16)(unsafe.Add(a, uint32(e)+132)))
	if dB < 0 {
		goto fn
	}
	iz = dB >> 5
fo:
	if iz == 1 {
		goto fp
	}
fq:
	br = 0
	p1 = m.G0
	bs = p1 - 16
	m.G0 = bs
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = br
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	iB = 15
	iC = Fn26476(m, b-iB, br)
	a = m.M
	iD = b - iC
	dC = l0 + 72
	Fn26668(m, l1, iC, iD, dC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = dC
	*(*uint16)(unsafe.Add(a, uint32(dC+iD<<1))) = uint16(br)
	p2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	iE = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if iE < br {
		goto fr
	}
	iF = iE >> 5
fs:
	p3 = Fn26477(m, b+iB, iF)
	a = m.M
	iG = p3 - b
	dD = l0 + 104
	Fn26668(m, l1, b, iG, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = dD
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65541
	p4 = 0
	*(*uint16)(unsafe.Add(a, uint32(dD+iG<<1))) = uint16(p4)
	m.G0 = bs + 16
	q = b
	goto c
fm:
	bp = 0
	pT = m.G0
	bq = pT - 16
	m.G0 = bq
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bp
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	it = 15
	iu = Fn26476(m, b-it, bp)
	a = m.M
	iv = b - iu
	dz = l0 + 72
	Fn26668(m, l1, iu, iv, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = dz
	*(*uint16)(unsafe.Add(a, uint32(dz+iv<<1))) = uint16(bp)
	pU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	iw = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if iw < bp {
		goto ft
	}
	ix = iw >> 5
fu:
	pV = Fn26477(m, b+it, ix)
	a = m.M
	iy = pV - b
	dA = l0 + 104
	Fn26668(m, l1, b, iy, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = dA
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65536
	pW = 0
	*(*uint16)(unsafe.Add(a, uint32(dA+iy<<1))) = uint16(pW)
	m.G0 = bq + 16
	q = b
	goto c
ft:
	ix = pU
	goto fu
fv:
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+212)))
	if p5 != 0 {
		goto x
	}
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+213)))
	if p6 != 0 {
		goto x
	}
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+112)))
	if p7 != 0 {
		goto x
	}
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+113)))
	if p8 == 0 {
		goto fw
	}
x:
	bt = 0
	p9 = m.G0
	bu = p9 - 16
	m.G0 = bu
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bt
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	iH = 15
	iI = Fn26476(m, b-iH, bt)
	a = m.M
	iJ = b - iI
	dE = l0 + 72
	Fn26668(m, l1, iI, iJ, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = dE
	*(*uint16)(unsafe.Add(a, uint32(dE+iJ<<1))) = uint16(bt)
	qa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	iK = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if iK < bt {
		goto fx
	}
	iL = iK >> 5
fy:
	qb = Fn26477(m, b+iH, iL)
	a = m.M
	iM = qb - b
	dF = l0 + 104
	Fn26668(m, l1, b, iM, dF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = dF
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65541
	qc = 0
	*(*uint16)(unsafe.Add(a, uint32(dF+iM<<1))) = uint16(qc)
	m.G0 = bu + 16
	q = b
	goto c
fn:
	iz = pX
	goto fo
fp:
	pY = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if dB&2 != 0 {
		goto fz
	}
	iA = pY
fA:
	pZ = int32(*(*uint16)(unsafe.Add(a, uint32(iA))))
	p0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+310)))
	if pZ == p0 {
		goto fv
	}
	goto fq
fz:
	iA = e + 134
	goto fA
fr:
	iF = p2
	goto fs
fw:
	iN = Fn25405(m, 64)
	a = m.M
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	if iN == 0 {
		goto fB
	}
	dI = Fn26640(m, iN, bf)
	a = m.M
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	qk = *(*int32)(unsafe.Add(a, uint32(l4)))
	if qk <= 0 {
		goto fC
	}
	bx = 0
	qo = m.G0
	by = qo - 16
	m.G0 = by
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bx
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	iU = 15
	iV = Fn26476(m, b-iU, bx)
	a = m.M
	iW = b - iV
	dJ = l0 + 72
	Fn26668(m, l1, iV, iW, dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = dJ
	*(*uint16)(unsafe.Add(a, uint32(dJ+iW<<1))) = uint16(bx)
	qp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	iX = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if iX < bx {
		goto fD
	}
	iY = iX >> 5
fE:
	qq = Fn26477(m, b+iU, iY)
	a = m.M
	iZ = qq - b
	dK = l0 + 104
	Fn26668(m, l1, b, iZ, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = dK
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	qr = 0
	*(*uint16)(unsafe.Add(a, uint32(dK+iZ<<1))) = uint16(qr)
	m.G0 = by + 16
	qs = *(*int32)(unsafe.Add(a, uint32(dI)))
	qt = *(*int32)(unsafe.Add(a, uint32(qs)+4))
	m.T0[qt].(func(*base.Module, int32))(m, dI)
	a = m.M
	qu = m.ExcPending
	if qu != 0 {
		goto a
	}
	q = b
	goto c
fx:
	iL = qa
	goto fy
fB:
	qe = *(*int32)(unsafe.Add(a, uint32(l4)))
	if qe <= 0 {
		goto fF
	}
fG:
	bv = 0
	qf = m.G0
	bw = qf - 16
	m.G0 = bw
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bv
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	iO = 15
	iP = Fn26476(m, b-iO, bv)
	a = m.M
	iQ = b - iP
	dG = l0 + 72
	Fn26668(m, l1, iP, iQ, dG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = dG
	*(*uint16)(unsafe.Add(a, uint32(dG+iQ<<1))) = uint16(bv)
	qg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	iR = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if iR < bv {
		goto fH
	}
	iS = iR >> 5
fI:
	qh = Fn26477(m, b+iO, iS)
	a = m.M
	iT = qh - b
	dH = l0 + 104
	Fn26668(m, l1, b, iT, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = dH
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	qi = 0
	*(*uint16)(unsafe.Add(a, uint32(dH+iT<<1))) = uint16(qi)
	m.G0 = bw + 16
	q = b
	goto c
fF:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto fG
fH:
	iS = qg
	goto fI
fC:
	Fn23042(m, l0+164, l0+312, dI, l4)
	a = m.M
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	qm = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+310)))
	qn = qm + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+310)) = uint16(qn)
	q = av
	goto c
fD:
	iY = qp
	goto fE
e9:
	bz = 0
	qv = m.G0
	bA = qv - 16
	m.G0 = bA
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bz
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	i0 = 15
	i1 = Fn26476(m, b-i0, bz)
	a = m.M
	i2 = b - i1
	dL = l0 + 72
	Fn26668(m, l1, i1, i2, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = dL
	*(*uint16)(unsafe.Add(a, uint32(dL+i2<<1))) = uint16(bz)
	qw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i3 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if i3 < bz {
		goto fJ
	}
	i4 = i3 >> 5
fK:
	qx = Fn26477(m, b+i0, i4)
	a = m.M
	i5 = qx - b
	dM = l0 + 104
	Fn26668(m, l1, b, i5, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = dM
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65554
	qy = 0
	*(*uint16)(unsafe.Add(a, uint32(dM+i5<<1))) = uint16(qy)
	m.G0 = bA + 16
	q = b
	goto c
fJ:
	i4 = qw
	goto fK
fa:
	i8 = i6
	goto fb
fc:
	bB = 0
	qA = m.G0
	bC = qA - 16
	m.G0 = bC
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bB
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	i9 = 15
	ja = Fn26476(m, b-i9, bB)
	a = m.M
	jb = b - ja
	dO = l0 + 72
	Fn26668(m, l1, ja, jb, dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = dO
	*(*uint16)(unsafe.Add(a, uint32(dO+jb<<1))) = uint16(bB)
	qB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	jc = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if jc < bB {
		goto fL
	}
	jd = jc >> 5
fM:
	qC = Fn26477(m, b+i9, jd)
	a = m.M
	je = qC - b
	dP = l0 + 104
	Fn26668(m, l1, b, je, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = dP
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65553
	qD = 0
	*(*uint16)(unsafe.Add(a, uint32(dP+je<<1))) = uint16(qD)
	m.G0 = bC + 16
	qE = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	jf = int32(*(*int16)(unsafe.Add(a, uint32(l0)+224)))
	jg = jf >> 5
	dQ = jf
	dR = qE
	goto fd
fL:
	jd = qB
	goto fM
fe:
	jh = dR
	goto ff
fg:
	bD = l0 + 104
	ji = 15
	jj = b + ji
	bE = l0 + 72
	jk = b - ji
	jl = 0
	dS = jl
	jm = jl
	dT = dQ
	jn = dR
fN:
	qF = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if dT&2 != 0 {
		goto fO
	}
	jo = qF
fP:
	qG = int32(*(*uint16)(unsafe.Add(a, uint32(jo+dS))))
	if qG == 0 {
		goto fQ
	}
	d0 = dT
	d1 = jn
fR:
	jM = jm + 1
	jN = base.I32_extend16_s(d0)
	if jN < 0 {
		goto fS
	}
	jO = jN >> 5
fT:
	if jM < jO {
		dS = dS + 2
		jm = jM
		dT = d0
		jn = d1
		goto fN
	}
	goto fh
fO:
	jo = l0 + 226
	goto fP
fQ:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = dU
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if dU < jk {
		goto fU
	}
	aw = dU
fV:
	bF = b - aw
	qH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	jp = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if jp&2 != 0 {
		goto fW
	}
	jq = qH
fX:
	qI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	jr = base.I32_extend16_s(jp)
	if jr < 0 {
		goto fY
	}
	bG = jr >> 5
fZ:
	if aw < bG {
		goto f0
	}
	js = bG
f1:
	jt = 0
	if jt <= aw {
		goto f2
	}
	dV = jt
f3:
	ju = jq + dV<<1
	if bE == ju {
		goto y
	}
	jv = bG - dV
	if bF < jv {
		goto f4
	}
	jw = jv
f5:
	jx = 0
	if jx <= bF {
		goto f6
	}
	dW = jx
f7:
	if dW <= 0 {
		goto y
	}
	jy = dW << 1
	if jy == 0 {
		goto y
	}
	base.MemoryCopy(m, bE, ju, jy)
y:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bE
	jz = 0
	*(*uint16)(unsafe.Add(a, uint32(bE+bF<<1))) = uint16(jz)
	qJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	jA = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if jA < jz {
		goto f8
	}
	dX = jA >> 5
f9:
	if jj < dX {
		goto ga
	}
	jB = dX
gb:
	bH = jB - b
	qK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	jC = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if jC&2 != 0 {
		goto gc
	}
	jD = qK
gd:
	qL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	jE = base.I32_extend16_s(jC)
	if jE < 0 {
		goto ge
	}
	bI = jE >> 5
gf:
	if b < bI {
		goto gg
	}
	jF = bI
gh:
	jG = 0
	if jG <= b {
		goto gi
	}
	dY = jG
gj:
	jH = jD + dY<<1
	if bD == jH {
		goto z
	}
	jI = bI - dY
	if bH < jI {
		goto gk
	}
	jJ = jI
gl:
	jK = 0
	if jK <= bH {
		goto gm
	}
	dZ = jK
gn:
	if dZ <= 0 {
		goto z
	}
	jL = dZ << 1
	if jL == 0 {
		goto z
	}
	base.MemoryCopy(m, bD, jH, jL)
z:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bD
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65568
	qM = 0
	*(*uint16)(unsafe.Add(a, uint32(bD+bH<<1))) = uint16(qM)
	qN = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+224)))
	qO = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	d0 = qN
	d1 = qO
	goto fR
fU:
	aw = jk
	goto fV
fW:
	jq = l1 + 6
	goto fX
fY:
	bG = qI
	goto fZ
f0:
	js = aw
	goto f1
f2:
	dV = js
	goto f3
f4:
	jw = bF
	goto f5
f6:
	dW = jw
	goto f7
f8:
	dX = qJ
	goto f9
ga:
	jB = jj
	goto gb
gc:
	jD = l1 + 6
	goto gd
ge:
	bI = qL
	goto gf
gg:
	jF = b
	goto gh
gi:
	dY = jF
	goto gj
gk:
	jJ = bH
	goto gl
gm:
	dZ = jJ
	goto gn
fS:
	jO = d1
	goto fT
fi:
	bJ = l0 + 104
	jP = 15
	jQ = b + jP
	bK = l0 + 72
	jR = b - jP
	ax = 0
gp:
	d2 = 0
	if ax < d2 {
		d3 = d2
		goto ah
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if qQ <= ax {
		d3 = d2
		goto ah
	}
	qR = *(*int32)(unsafe.Add(a, uint32(F)+12))
	qS = *(*int32)(unsafe.Add(a, uint32(qR+ax<<2)))
	d3 = qS
ah:
	if d3 == 0 {
		goto gq
	}
gr:
	kf = ax + 1
	qZ = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	if kf < qZ {
		ax = kf
		goto gp
	}
	goto fj
gq:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = d4
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if d4 < jR {
		goto gs
	}
	ay = d4
gt:
	bL = b - ay
	qT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	jS = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if jS&2 != 0 {
		goto gu
	}
	jT = qT
gv:
	qU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	jU = base.I32_extend16_s(jS)
	if jU < 0 {
		goto gw
	}
	bM = jU >> 5
gx:
	if ay < bM {
		goto gy
	}
	jV = bM
gz:
	jW = 0
	if jW <= ay {
		goto gA
	}
	d5 = jW
gB:
	jX = jT + d5<<1
	if bK == jX {
		goto A
	}
	jY = bM - d5
	if bL < jY {
		goto gC
	}
	jZ = jY
gD:
	j0 = 0
	if j0 <= bL {
		goto gE
	}
	d6 = j0
gF:
	if d6 <= 0 {
		goto A
	}
	j1 = d6 << 1
	if j1 == 0 {
		goto A
	}
	base.MemoryCopy(m, bK, jX, j1)
A:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bK
	j2 = 0
	*(*uint16)(unsafe.Add(a, uint32(bK+bL<<1))) = uint16(j2)
	qV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j3 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if j3 < j2 {
		goto gG
	}
	d7 = j3 >> 5
gH:
	if jQ < d7 {
		goto gI
	}
	j4 = d7
gJ:
	bN = j4 - b
	qW = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j5 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if j5&2 != 0 {
		goto gK
	}
	j6 = qW
gL:
	qX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j7 = base.I32_extend16_s(j5)
	if j7 < 0 {
		goto gM
	}
	bO = j7 >> 5
gN:
	if b < bO {
		goto gO
	}
	j8 = bO
gP:
	j9 = 0
	if j9 <= b {
		goto gQ
	}
	d8 = j9
gR:
	ka = j6 + d8<<1
	if bJ == ka {
		goto B
	}
	kb = bO - d8
	if bN < kb {
		goto gS
	}
	kc = kb
gT:
	kd = 0
	if kd <= bN {
		goto gU
	}
	d9 = kd
gV:
	if d9 <= 0 {
		goto B
	}
	ke = d9 << 1
	if ke == 0 {
		goto B
	}
	base.MemoryCopy(m, bJ, ka, ke)
B:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65568
	qY = 0
	*(*uint16)(unsafe.Add(a, uint32(bJ+bN<<1))) = uint16(qY)
	goto gr
gs:
	ay = jR
	goto gt
gu:
	jT = l1 + 6
	goto gv
gw:
	bM = qU
	goto gx
gy:
	jV = ay
	goto gz
gA:
	d5 = jV
	goto gB
gC:
	jZ = bL
	goto gD
gE:
	d6 = jZ
	goto gF
gG:
	d7 = qV
	goto gH
gI:
	j4 = jQ
	goto gJ
gK:
	j6 = l1 + 6
	goto gL
gM:
	bO = qX
	goto gN
gO:
	j8 = b
	goto gP
gQ:
	d8 = j8
	goto gR
gS:
	kc = bN
	goto gT
gU:
	d9 = kc
	goto gV
ag:
	if kg != 1 {
		goto gW
	}
	A = bf
	bP = dk
	g = e + 124
	h = e + 24
gX:
	if K&65535 == 126 {
		goto gY
	}
gZ:
	q4 = *(*int32)(unsafe.Add(a, uint32(h)+72))
	if q4 < 0 {
		goto g0
	}
g1:
	q5 = *(*int32)(unsafe.Add(a, uint32(h)+76))
	if q5 < 0 {
		goto g2
	}
g3:
	q7 = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if 0 <= q7 {
		goto d
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(g)+76))
	if 0 <= q8 {
		goto d
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if 0 <= q9 {
		goto d
	}
	ra = *(*int32)(unsafe.Add(a, uint32(g)+80))
	if ra != 0 {
		goto g4
	}
g5:
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+88)))
	if rc != 0 {
		goto d
	}
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+89)))
	if rd != 0 {
		goto d
	}
	re = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ko = int32(*(*int16)(unsafe.Add(a, uint32(h)+8)))
	if ko < 0 {
		goto g6
	}
	kp = ko >> 5
g7:
	if kp <= 0 {
		bR = 1
		goto C
	}
	ec = h + 4
	ah = 0
g8:
	rf = *(*int32)(unsafe.Add(a, uint32(ec)+8))
	ed = int32(*(*int16)(unsafe.Add(a, uint32(ec)+4)))
	if ed < 0 {
		goto g9
	}
	ee = ed >> 5
ha:
	if uint32(ee) <= uint32(ah) {
		W = 65535
		goto h
	}
	rg = *(*int32)(unsafe.Add(a, uint32(ec)+16))
	if ed&2 != 0 {
		goto hb
	}
	ef = rg
hc:
	kq = ef + ah<<1
	G = int32(*(*uint16)(unsafe.Add(a, uint32(kq))))
	if G&63488 != 55296 {
		W = G
		goto h
	}
	if G&1024 == 0 {
		goto hd
	}
	if ah <= 0 {
		W = G
		goto h
	}
	kt = int32(*(*uint16)(unsafe.Add(a, uint32(kq-2))))
	if kt&64512 != 55296 {
		W = G
		goto h
	}
	W = G + kt<<10 - 56613888
h:
	eg = W
he:
	ku = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	rh = *(*int32)(unsafe.Add(a, uint32(ku)+4))
	ri = int32(*(*uint16)(unsafe.Add(a, uint32(rh)+1110)))
	az = eg - ri
	if az < 0 {
		goto ai
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ku)+8))
	rj = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	if rj <= az {
		goto ai
	}
	aA = 0
	if az < aA {
		aB = aA
		goto aj
	}
	rk = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	if rk <= az {
		aB = aA
		goto aj
	}
	rl = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	rm = *(*int32)(unsafe.Add(a, uint32(rl+az<<2)))
	aB = rm
aj:
	if aB == 0 {
		bR = aA
		goto C
	}
	rn = *(*int32)(unsafe.Add(a, uint32(aB)))
	ro = *(*int32)(unsafe.Add(a, uint32(rn)+16))
	rp = m.T0[ro].(func(*base.Module, int32) int32)(m, aB)
	a = m.M
	rq = m.ExcPending
	if rq != 0 {
		goto a
	}
	if rp == 0 {
		bR = aA
		goto C
	}
ai:
	if uint32(eg) < 65536 {
		goto hf
	}
	kv = 2
hg:
	kw = kv + ah
	rr = *(*int32)(unsafe.Add(a, uint32(h)+12))
	kx = int32(*(*int16)(unsafe.Add(a, uint32(h)+8)))
	if kx < 0 {
		goto hh
	}
	ky = kx >> 5
hi:
	if kw < ky {
		ah = kw
		goto g8
	}
	bR = 1
C:
	if bR == 0 {
		goto d
	}
	rs = *(*int32)(unsafe.Add(a, uint32(g)+12))
	kz = int32(*(*int16)(unsafe.Add(a, uint32(g)+8)))
	if kz < 0 {
		goto hj
	}
	kA = kz >> 5
hk:
	if kA <= 0 {
		bS = 1
		goto D
	}
	ei = g + 4
	ai = 0
hl:
	rt = *(*int32)(unsafe.Add(a, uint32(ei)+8))
	ej = int32(*(*int16)(unsafe.Add(a, uint32(ei)+4)))
	if ej < 0 {
		goto hm
	}
	ek = ej >> 5
hn:
	if uint32(ek) <= uint32(ai) {
		X = 65535
		goto i
	}
	ru = *(*int32)(unsafe.Add(a, uint32(ei)+16))
	if ej&2 != 0 {
		goto ho
	}
	el = ru
hp:
	kB = el + ai<<1
	H = int32(*(*uint16)(unsafe.Add(a, uint32(kB))))
	if H&63488 != 55296 {
		X = H
		goto i
	}
	if H&1024 == 0 {
		goto hq
	}
	if ai <= 0 {
		X = H
		goto i
	}
	kE = int32(*(*uint16)(unsafe.Add(a, uint32(kB-2))))
	if kE&64512 != 55296 {
		X = H
		goto i
	}
	X = H + kE<<10 - 56613888
i:
	em = X
hr:
	kF = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	rv = *(*int32)(unsafe.Add(a, uint32(kF)+4))
	rw = int32(*(*uint16)(unsafe.Add(a, uint32(rv)+1110)))
	aC = em - rw
	if aC < 0 {
		goto ak
	}
	en = *(*int32)(unsafe.Add(a, uint32(kF)+8))
	rx = *(*int32)(unsafe.Add(a, uint32(en)+4))
	if rx <= aC {
		goto ak
	}
	aD = 0
	if aC < aD {
		aE = aD
		goto al
	}
	ry = *(*int32)(unsafe.Add(a, uint32(en)+4))
	if ry <= aC {
		aE = aD
		goto al
	}
	rz = *(*int32)(unsafe.Add(a, uint32(en)+12))
	rA = *(*int32)(unsafe.Add(a, uint32(rz+aC<<2)))
	aE = rA
al:
	if aE == 0 {
		bS = aD
		goto D
	}
	rB = *(*int32)(unsafe.Add(a, uint32(aE)))
	rC = *(*int32)(unsafe.Add(a, uint32(rB)+20))
	rD = m.T0[rC].(func(*base.Module, int32) int32)(m, aE)
	a = m.M
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
	if rD == 0 {
		bS = aD
		goto D
	}
ak:
	if uint32(em) < 65536 {
		goto hs
	}
	kG = 2
ht:
	kH = kG + ai
	rF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	kI = int32(*(*int16)(unsafe.Add(a, uint32(g)+8)))
	if kI < 0 {
		goto hu
	}
	kJ = kI >> 5
hv:
	if kH < kJ {
		ai = kH
		goto hl
	}
	bS = 1
D:
	if bS == 0 {
		goto d
	}
	rG = *(*int32)(unsafe.Add(a, uint32(h)+72))
	rH = *(*int32)(unsafe.Add(a, uint32(h)+76))
	if rG <= rH {
		goto hw
	}
d:
	bT = 0
	rI = m.G0
	bU = rI - 16
	m.G0 = bU
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bT
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	kK = 15
	kL = Fn26476(m, b-kK, bT)
	a = m.M
	kM = b - kL
	eo = l0 + 72
	Fn26668(m, l1, kL, kM, eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = eo
	*(*uint16)(unsafe.Add(a, uint32(eo+kM<<1))) = uint16(bT)
	rJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	kN = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if kN < bT {
		goto hx
	}
	kO = kN >> 5
hy:
	rK = Fn26477(m, b+kK, kO)
	a = m.M
	kP = rK - b
	ep = l0 + 104
	Fn26668(m, l1, b, kP, ep)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = ep
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65537
	rL = 0
	*(*uint16)(unsafe.Add(a, uint32(ep+kP<<1))) = uint16(rL)
	m.G0 = bU + 16
	q = b
	goto c
gW:
	A = dk
	bP = bf
	g = e + 24
	h = e + 124
	goto gX
gY:
	ea = *(*int32)(unsafe.Add(a, uint32(g)+76))
	if ea < 0 {
		goto am
	}
	if ea == 0 {
		goto hz
	}
	eb = 0
	q0 = Fn26644(m, g+4, ea, 2147483647, eb, eb, eb)
	a = m.M
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
am:
	kk = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if 0 <= kk {
		goto hA
	}
hB:
	*(*int64)(unsafe.Add(a, uint32(g)+72)) = -1
	kl = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+88)) = uint16(kl)
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = kl
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = -1
	goto gZ
hz:
	ki = int32(*(*uint16)(unsafe.Add(a, uint32(g)+8)))
	if ki&1 != 0 {
		goto hC
	}
	kj = ki & 30
hD:
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(kj)
	goto am
hC:
	kj = 2
	goto hD
hA:
	bQ = 0
	q2 = Fn26644(m, g+4, bQ, kk, bQ, bQ, bQ)
	a = m.M
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	goto hB
g0:
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = 0
	goto g1
g2:
	q6 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	km = int32(*(*int16)(unsafe.Add(a, uint32(A)+4)))
	if km < 0 {
		goto hE
	}
	kn = km >> 5
hF:
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = kn
	goto g3
hE:
	kn = q6
	goto hF
hw:
	kQ = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	if kQ <= 0 {
		goto hG
	}
	aF = Fn25405(m, kQ<<2)
	a = m.M
	rM = m.ExcPending
	if rM != 0 {
		goto a
	}
	Fn25407(m, 0)
	a = m.M
	rN = m.ExcPending
	if rN != 0 {
		goto a
	}
	if aF == 0 {
		goto hH
	}
	es = 0
	bX = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if bX <= es {
		goto an
	}
	kX = bX & 3
	if 4 <= uint32(bX) {
		goto hI
	}
	k2 = aF
	k3 = es
hJ:
	ev = k2
	ew = k3 << 2
	k4 = kX
hK:
	r0 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	r1 = *(*int32)(unsafe.Add(a, uint32(r0+ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = r1
	k5 = 4
	k6 = k4 - 1
	if k6 != 0 {
		ev = ev + k5
		ew = ew + k5
		k4 = k6
		goto hK
	}
an:
	ex = aF
hL:
	d = Fn25405(m, 108)
	a = m.M
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	if d == 0 {
		goto hM
	}
	eA = *(*int32)(unsafe.Add(a, uint32(h)+72))
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+76))
	eB = *(*int32)(unsafe.Add(a, uint32(g)+68))
	r8 = *(*int32)(unsafe.Add(a, uint32(g)+80))
	r9 = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	sa = int32(*(*int8)(unsafe.Add(a, uint32(h)+88)))
	sb = int32(*(*int8)(unsafe.Add(a, uint32(h)+89)))
	sc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	sd = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(sd)
	*(*int32)(unsafe.Add(a, uint32(d))) = 23943468
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = sc
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = eC
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 24307284
	se = *(*int32)(unsafe.Add(a, uint32(l4)))
	if se <= eC {
		goto hN
	}
e:
	eE = 0
	sM = *(*int32)(unsafe.Add(a, uint32(l4)))
	if sM <= eE {
		goto hO
	}
	b4 = 0
	sP = m.G0
	b5 = sP - 16
	m.G0 = b5
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b4
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	lC = 15
	lD = Fn26476(m, b-lC, b4)
	a = m.M
	lE = b - lD
	eF = l0 + 72
	Fn26668(m, l1, lD, lE, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = eF
	*(*uint16)(unsafe.Add(a, uint32(eF+lE<<1))) = uint16(b4)
	sQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	lF = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if lF < b4 {
		goto hP
	}
	lG = lF >> 5
hQ:
	sR = Fn26477(m, b+lC, lG)
	a = m.M
	lH = sR - b
	eG = l0 + 104
	Fn26668(m, l1, b, lH, eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = eG
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	sS = 0
	*(*uint16)(unsafe.Add(a, uint32(eG+lH<<1))) = uint16(sS)
	m.G0 = b5 + 16
	sT = *(*int32)(unsafe.Add(a, uint32(d)))
	sU = *(*int32)(unsafe.Add(a, uint32(sT)+4))
	m.T0[sU].(func(*base.Module, int32))(m, d)
	a = m.M
	sV = m.ExcPending
	if sV != 0 {
		goto a
	}
	b6 = b
	b7 = eE
E:
	Fn25407(m, b7)
	a = m.M
	sW = m.ExcPending
	if sW != 0 {
		goto a
	}
	q = b6
	goto c
g4:
	rb = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if rb < 0 {
		goto d
	}
	goto g5
g6:
	kp = re
	goto g7
g9:
	ee = rf
	goto ha
hb:
	ef = h + 10
	goto hc
hd:
	kr = ah + 1
	if kr == ee {
		W = G
		goto h
	}
	ks = int32(*(*uint16)(unsafe.Add(a, uint32(ef+kr<<1))))
	if ks&64512 != 56320 {
		W = G
		goto h
	}
	eg = G<<10 + ks - 56613888
	goto he
hf:
	kv = 1
	goto hg
hh:
	ky = rr
	goto hi
hj:
	kA = rs
	goto hk
hm:
	ek = rt
	goto hn
ho:
	el = g + 10
	goto hp
hq:
	kC = ai + 1
	if kC == ek {
		X = H
		goto i
	}
	kD = int32(*(*uint16)(unsafe.Add(a, uint32(el+kC<<1))))
	if kD&64512 != 56320 {
		X = H
		goto i
	}
	em = H<<10 + kD - 56613888
	goto hr
hs:
	kG = 1
	goto ht
hu:
	kJ = rF
	goto hv
hx:
	kO = rJ
	goto hy
hG:
	ex = 0
	goto hL
hH:
	bV = 0
	rO = m.G0
	bW = rO - 16
	m.G0 = bW
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bV
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	kR = 15
	kS = Fn26476(m, b-kR, bV)
	a = m.M
	kT = b - kS
	eq = l0 + 72
	Fn26668(m, l1, kS, kT, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = eq
	*(*uint16)(unsafe.Add(a, uint32(eq+kT<<1))) = uint16(bV)
	rP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	kU = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if kU < bV {
		goto hR
	}
	kV = kU >> 5
hS:
	rQ = Fn26477(m, b+kR, kV)
	a = m.M
	kW = rQ - b
	er = l0 + 104
	Fn26668(m, l1, b, kW, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = er
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	rR = 0
	*(*uint16)(unsafe.Add(a, uint32(er+kW<<1))) = uint16(rR)
	m.G0 = bW + 16
	b6 = b
	b7 = 0
	goto E
hR:
	kV = rP
	goto hS
hI:
	Y = 0
	kY = es
hT:
	bY = aF + Y
	rS = *(*int32)(unsafe.Add(a, uint32(F)+12))
	rT = *(*int32)(unsafe.Add(a, uint32(rS+Y)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = rT
	et = 4
	rU = *(*int32)(unsafe.Add(a, uint32(F)+12))
	rV = *(*int32)(unsafe.Add(a, uint32(rU+Y+et)))
	*(*int32)(unsafe.Add(a, uint32(bY+et))) = rV
	kZ = 8
	rW = *(*int32)(unsafe.Add(a, uint32(F)+12))
	rX = *(*int32)(unsafe.Add(a, uint32(rW+Y+kZ)))
	*(*int32)(unsafe.Add(a, uint32(bY+kZ))) = rX
	k0 = 12
	rY = *(*int32)(unsafe.Add(a, uint32(F)+12))
	rZ = *(*int32)(unsafe.Add(a, uint32(rY+Y+k0)))
	*(*int32)(unsafe.Add(a, uint32(bY+k0))) = rZ
	k1 = Y + 16
	eu = kY + et
	if bX&2147483644 != eu {
		Y = k1
		kY = eu
		goto hT
	}
	if kX == 0 {
		goto an
	}
	k2 = aF + k1
	k3 = eu
	goto hJ
hM:
	r3 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if r3 <= 0 {
		goto hU
	}
hV:
	bZ = 0
	r4 = m.G0
	b0 = r4 - 16
	m.G0 = b0
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bZ
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	k7 = 15
	k8 = Fn26476(m, b-k7, bZ)
	a = m.M
	k9 = b - k8
	ey = l0 + 72
	Fn26668(m, l1, k8, k9, ey)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = ey
	*(*uint16)(unsafe.Add(a, uint32(ey+k9<<1))) = uint16(bZ)
	r5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	la = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if la < bZ {
		goto hW
	}
	lb = la >> 5
hX:
	r6 = Fn26477(m, b+k7, lb)
	a = m.M
	lc = r6 - b
	ez = l0 + 104
	Fn26668(m, l1, b, lc, ez)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = ez
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	r7 = 0
	*(*uint16)(unsafe.Add(a, uint32(ez+lc<<1))) = uint16(r7)
	m.G0 = b0 + 16
	b6 = b
	b7 = ex
	goto E
hU:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto hV
hW:
	lb = r5
	goto hX
hY:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto e
hZ:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	goto e
h0:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto e
hN:
	if eA < 0 {
		b2 = eC
		goto ao
	}
	sf = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ld = int32(*(*int16)(unsafe.Add(a, uint32(A)+4)))
	if ld < 0 {
		goto h1
	}
	le = ld >> 5
h2:
	if eA <= le {
		b2 = eA
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto e
ao:
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = b2
	if b1 < 0 {
		goto h3
	}
	if uint32(b2) <= uint32(b1) {
		goto h4
	}
h5:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto e
h1:
	le = sf
	goto h2
ap:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = lj - b2
	si = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	lk = int32(*(*int16)(unsafe.Add(a, uint32(bP)+4)))
	if lk < 0 {
		goto h6
	}
	eD = lk >> 5
h7:
	if eB < 0 {
		goto h8
	}
	if eB <= eD {
		ll = eB
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto e
h3:
	sg = *(*int32)(unsafe.Add(a, uint32(A)+8))
	lf = int32(*(*int16)(unsafe.Add(a, uint32(A)+4)))
	if lf < 0 {
		goto h9
	}
	lg = lf >> 5
ia:
	lj = lg
	goto ap
h9:
	lg = sg
	goto ia
h4:
	sh = *(*int32)(unsafe.Add(a, uint32(A)+8))
	lh = int32(*(*int16)(unsafe.Add(a, uint32(A)+4)))
	if lh < 0 {
		goto ib
	}
	li = lh >> 5
ic:
	if b1 <= li {
		lj = b1
		goto ap
	}
	goto h5
ib:
	li = sh
	goto ic
h6:
	eD = si
	goto h7
aq:
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = r9
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = ex
	b3 = d + 20
	sj = Fn26653(m, b3, A)
	a = m.M
	sk = m.ExcPending
	if sk != 0 {
		goto a
	}
	lm = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = lm
	ln = base.B2i32(sa != lm)
	if sb != 0 {
		goto id
	}
	lo = ln
ie:
	*(*uint8)(unsafe.Add(a, uint32(d)+100)) = uint8(lo)
	sl = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if 0 < sl {
		goto ig
	}
ih:
	lr = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = lr
	ls = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if lr < ls {
		goto ii
	}
	lv = ls
ij:
	lw = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = lw
	sx = *(*int32)(unsafe.Add(a, uint32(d)+28))
	lx = int32(*(*int16)(unsafe.Add(a, uint32(d)+24)))
	if lx < lw {
		goto ik
	}
	ly = lx >> 5
il:
	sy = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if 0 < ly-(sy+lv) {
		goto im
	}
in:
	B = Fn25405(m, 84)
	a = m.M
	sG = m.ExcPending
	if sG != 0 {
		goto a
	}
	if B != 0 {
		goto io
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	goto e
h8:
	ll = eD
	goto aq
id:
	lo = ln | 2
	goto ie
ig:
	lp = Fn25405(m, 92)
	a = m.M
	sm = m.ExcPending
	if sm != 0 {
		goto a
	}
	if lp == 0 {
		goto h0
	}
	lq = 0
	sn = *(*int32)(unsafe.Add(a, uint32(d)+92))
	so = *(*int32)(unsafe.Add(a, uint32(d)+104))
	sp = Fn25139(m, lp, b3, lq, sn, lq, so)
	a = m.M
	sq = m.ExcPending
	if sq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = sp
	goto ih
ii:
	lt = Fn25405(m, 92)
	a = m.M
	sr = m.ExcPending
	if sr != 0 {
		goto a
	}
	if lt == 0 {
		goto hZ
	}
	lu = *(*int32)(unsafe.Add(a, uint32(d)+92))
	ss = *(*int32)(unsafe.Add(a, uint32(d)+96))
	st = *(*int32)(unsafe.Add(a, uint32(d)+104))
	su = Fn25139(m, lt, b3, lu, lu+ss, 0, st)
	a = m.M
	sv = m.ExcPending
	if sv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = su
	sw = *(*int32)(unsafe.Add(a, uint32(d)+96))
	lv = sw
	goto ij
ik:
	ly = sx
	goto il
im:
	lz = Fn25405(m, 92)
	a = m.M
	sz = m.ExcPending
	if sz != 0 {
		goto a
	}
	if lz == 0 {
		goto hY
	}
	sA = *(*int32)(unsafe.Add(a, uint32(d)+96))
	sB = *(*int32)(unsafe.Add(a, uint32(d)+92))
	sC = *(*int32)(unsafe.Add(a, uint32(d)+28))
	lA = int32(*(*int16)(unsafe.Add(a, uint32(d)+24)))
	if lA < 0 {
		goto ip
	}
	lB = lA >> 5
iq:
	sD = *(*int32)(unsafe.Add(a, uint32(d)+104))
	sE = Fn25139(m, lz, b3, sA+sB, lB, 0, sD)
	a = m.M
	sF = m.ExcPending
	if sF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = sE
	goto in
ip:
	lB = sC
	goto iq
io:
	sH = *(*int32)(unsafe.Add(a, uint32(d)+104))
	sI = 2
	*(*uint16)(unsafe.Add(a, uint32(B)+12)) = uint16(sI)
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 23943676
	*(*int32)(unsafe.Add(a, uint32(B))) = 23943628
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 24307284
	sJ = Fn26653(m, B+8, bP)
	a = m.M
	sK = m.ExcPending
	if sK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+80)) = sH
	*(*int32)(unsafe.Add(a, uint32(B)+72)) = r8 + ll
	sL = 257
	*(*uint16)(unsafe.Add(a, uint32(B)+76)) = uint16(sL)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	goto e
hO:
	sN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Fn25117(m, sN+4, d, l4)
	a = m.M
	sO = m.ExcPending
	if sO != 0 {
		goto a
	}
	b6 = av
	b7 = eE
	goto E
hP:
	lG = sQ
	goto hQ
aJ:
	lJ = s1
	goto aK
ar:
	ta = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ta == 0 {
		goto ir
	}
	Fn27008(m, I, eM, 0, l4)
	a = m.M
	tc = m.ExcPending
	if tc != 0 {
		goto a
	}
is:
	td = *(*int32)(unsafe.Add(a, uint32(l4)))
	if td <= 0 {
		s = l0
		Z = l3
		C = c
		eQ = eJ
		eR = eK
		goto o
	}
	n = l0
	o = l3
	j = c
	goto b
it:
	s6 = *(*int32)(unsafe.Add(a, uint32(eL)))
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)+4))
	m.T0[s7].(func(*base.Module, int32))(m, eL)
	a = m.M
	s8 = m.ExcPending
	if s8 != 0 {
		goto a
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < s9 {
		n = l0
		o = l3
		j = c
		goto b
	}
	eM = lL
	goto ar
aL:
	eL = Fn26640(m, lK, c+12)
	a = m.M
	s3 = m.ExcPending
	if s3 != 0 {
		goto a
	}
	lL = 0
	s4 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if lL < s4 {
		goto it
	}
	eM = eL
	goto ar
ir:
	Fn27005(m, I, eM, l4)
	a = m.M
	tb = m.ExcPending
	if tb != 0 {
		goto a
	}
	goto is
a7:
	Fn27004(m, r, eN, l4)
	a = m.M
	tf = m.ExcPending
	if tf != 0 {
		goto a
	}
	goto a8
a9:
	ti = Fn25121(m, lM)
	a = m.M
	tj = m.ExcPending
	if tj != 0 {
		goto a
	}
	Fn24872(m, ti)
	a = m.M
	tk = m.ExcPending
	if tk != 0 {
		goto a
	}
	goto ba
iu:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	n = s
	o = Z
	j = C
	goto b
a0:
	aj = 0
iv:
	eS = 0
	if aj < eS {
		u = eS
		goto as
	}
	tm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if tm <= aj {
		u = eS
		goto as
	}
	tn = *(*int32)(unsafe.Add(a, uint32(r)+12))
	to = *(*int32)(unsafe.Add(a, uint32(tn+aj<<2)))
	u = to
as:
	eT = *(*int32)(unsafe.Add(a, uint32(s)+144))
	*(*int32)(unsafe.Add(a, uint32(u)+1112)) = eT
	if eT == 0 {
		goto iw
	}
	lN = Fn25405(m, eT<<2)
	a = m.M
	tp = m.ExcPending
	if tp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+1104)) = lN
	if lN == 0 {
		goto ix
	}
	lO = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+1108)) = uint8(base.B2i32(aj == lO))
	tq = *(*int32)(unsafe.Add(a, uint32(u)+1112))
	if tq <= lO {
		goto at
	}
	lP = 0
	aG = lP
	eU = lP
iy:
	eV = 0
	if aG < eV {
		eW = eV
		goto au
	}
	tr = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if tr <= aG {
		eW = eV
		goto au
	}
	ts = *(*int32)(unsafe.Add(a, uint32(D)+12))
	tt = *(*int32)(unsafe.Add(a, uint32(ts+aG<<2)))
	eW = tt
au:
	tu = *(*int32)(unsafe.Add(a, uint32(u)+1104))
	*(*int32)(unsafe.Add(a, uint32(tu+eU))) = eW
	lQ = aG + 1
	tv = *(*int32)(unsafe.Add(a, uint32(u)+1112))
	if lQ < tv {
		aG = lQ
		eU = eU + 4
		goto iy
	}
at:
	tw = *(*int32)(unsafe.Add(a, uint32(u)+1048))
	Fn26386(m, tw)
	a = m.M
	tx = m.ExcPending
	if tx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C)+144)) = -1
	lR = *(*int32)(unsafe.Add(a, uint32(ck)))
	lS = C + 144
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	lU = lT + 1
	lV = *(*int32)(unsafe.Add(a, uint32(lR)+28))
	if lV <= lU {
		goto iz
	}
	ty = *(*int32)(unsafe.Add(a, uint32(lR)))
	lW = 12
	cc = ty + lT*lW + lW
	eX = lU
iA:
	tz = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 0 <= tz {
		goto iB
	}
	lX = eX + 1
	if lX < lV {
		cc = cc + 12
		eX = lX
		goto iA
	}
	cd = 0
av:
	if cd != 0 {
		goto iC
	}
iD:
	mc = aj + 1
	if mc != cb {
		aj = mc
		goto iv
	}
	goto a1
iw:
	*(*int32)(unsafe.Add(a, uint32(u)+1104)) = 0
	goto at
ix:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	n = s
	o = Z
	j = C
	goto b
iz:
	cd = 0
	goto av
iB:
	*(*int32)(unsafe.Add(a, uint32(lS))) = eX
	cd = cc
	goto av
iC:
	eY = cd
iE:
	lY = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	tA = *(*int32)(unsafe.Add(a, uint32(lY)))
	tB = *(*int32)(unsafe.Add(a, uint32(tA)+28))
	lZ = m.T0[tB].(func(*base.Module, int32) int32)(m, lY)
	a = m.M
	tC = m.ExcPending
	if tC != 0 {
		goto a
	}
	if lZ == 0 {
		goto iu
	}
	tD = *(*int32)(unsafe.Add(a, uint32(u)+1048))
	tE = *(*int32)(unsafe.Add(a, uint32(eY)+8))
	eZ = Fn25405(m, 64)
	a = m.M
	tF = m.ExcPending
	if tF != 0 {
		goto a
	}
	if eZ != 0 {
		goto iF
	}
iG:
	Fn26378(m, tD, eZ, lZ, l4)
	a = m.M
	tI = m.ExcPending
	if tI != 0 {
		goto a
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(ck)))
	l6 = C + 144
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	l8 = l7 + 1
	l9 = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	if l9 <= l8 {
		goto iH
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(l5)))
	ma = 12
	ce = tJ + l7*ma + ma
	e0 = l8
iI:
	tK = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 0 <= tK {
		goto iJ
	}
	mb = e0 + 1
	if mb < l9 {
		ce = ce + 12
		e0 = mb
		goto iI
	}
	cf = 0
aw:
	if cf != 0 {
		eY = cf
		goto iE
	}
	goto iD
iF:
	tG = Fn26640(m, eZ, tE)
	a = m.M
	tH = m.ExcPending
	if tH != 0 {
		goto a
	}
	goto iG
iH:
	cf = 0
	goto aw
iJ:
	*(*int32)(unsafe.Add(a, uint32(l6))) = e0
	cf = ce
	goto aw
a2:
	mf = 1
	if (base.B2i32(md != mf)|eR)&mf != 0 {
		goto I
	}
	goto a3
a4:
	aH = 0
iK:
	e1 = 0
	if aH < e1 {
		e2 = e1
		goto ax
	}
	tN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if tN <= aH {
		e2 = e1
		goto ax
	}
	tO = *(*int32)(unsafe.Add(a, uint32(r)+12))
	tP = *(*int32)(unsafe.Add(a, uint32(tO+aH<<2)))
	e2 = tP
ax:
	Fn25118(m, e2+4, s - -64, l4)
	a = m.M
	tQ = m.ExcPending
	if tQ != 0 {
		goto a
	}
	mg = aH + 1
	if cb != mg {
		aH = mg
		goto iK
	}
	goto J
	goto J
}
func Fn25306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, bL, d, bM, bN, b, bO, bP, N, e, bQ, c, bR, av, aw, bS int32
	var bT, bU, O, ax, bV, P, bW, Q, ay, az, R, bX, t, u, bY, aA int32
	var bZ, aB, v, b0, S, T, b1, aC, b2, U, b3, aD, aE, aF, aG, b4 int32
	var b5, b6, V, aH, b7, b8, b9, ca, w, cb, cc, cd, ce, W, aI, aJ int32
	var X, cf, x, y, cg, aK, ch, aL, z, ci, Y, Z, cj, aM, ck, aa int32
	var cl, aN, aO, aP, aQ, k, ab, cm, cn, co, o, aR, cp, aS, aT, cq int32
	var cr, aU, cs, ct, cu, cv, aV, aW, ac, cw, ad, aX, ae, cx, A, B int32
	var cy, aY, cz, aZ, C, cA, af, ag, cB, a0, cC, a1, a2, a3, cD, cE int32
	var cF, a4, a5, ah, cG, D, a6, cH, a7, cI, cJ, cK, a8, a9, cL, ba int32
	var cM, cN, cO, bb, bc, bd, cP, cQ, cR, E, cS, i, f, cT, cU, cV int32
	var p, ai, cW, cX, cY, q, cZ, be, bf, bg, c0, c1, c2, bh, c3, c4 int32
	var bi, h, aj, c5, c6, c7, c8, bj, c9, da, db, dc, dd, de, df, dg int32
	var dh, F, bk, di, dj, bl, ak, bm, dk, bn, bo, dl, bp, bq, dm, br int32
	var bs, bt, dn, do, dp, dq, dr, ds, dt, al, bu, am, du, bv, G, dv int32
	var bw, an, dw, bx, H, ao, by, dx, ap, bz, bA, bB, aq, bC, I, dy int32
	var bD, bE, J, bF, bG, dz, dA, l, dB, r, dC, dD, dE, bH, dF, bI int32
	var dG, dH, dI, ar, g, K, dJ, dK, bJ, dL, dM, dN, s, L, as, dO int32
	var dP, dQ, dR, at, dS, dT, dU, dV, au, dW, dX, dY, j, dZ, d0, d1 int32
	var d2, bK int32
	_, _, _, _, _, _, _, _, _ = cq, ct, da, dq, dD, dJ, dL, dZ, d1
	n = 0
	bL = m.G0
	d = bL - 96
	m.G0 = d
	bM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bM <= n {
		goto w
	}
	bK = n
x:
	m.G0 = d + 96
	return bK
w:
	bN = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+32)) = uint16(bN)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 24307284
	b = Fn26996(m, d+4, l2)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bP {
		j = n
		goto b
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	e = d + 28
	bQ = m.G0
	c = bQ - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N
	Fn27001(m, b)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 17183
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if aw&1 != 0 {
		goto y
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = base.I32_extend16_s(aw)
	if O < 0 {
		goto z
	}
	ax = O >> 5
A:
	if ax == 0 {
		goto i
	}
	bV = O & 30
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bV)
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	P = Fn25094(m, l0, c+4, l1, c, e)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if P == 0 {
		goto e
	}
	Q = c + 4
	ay = 0
	az = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	R = base.I32_extend16_s(az)
	if az&17 != 0 {
		t = ay
		goto j
	}
	if R&2 != 0 {
		t = l0 + 6
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = bX
j:
	u = *(*int32)(unsafe.Add(a, uint32(Q)))
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if R < 0 {
		goto B
	}
	aA = R >> 5
C:
	bZ = Fn25707(m, t+u<<1, aA-u)
	a = m.M
	aB = bZ - t
	v = aB >> 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = v
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	S = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if S < 0 {
		goto D
	}
	T = S >> 5
E:
	if T != v {
		goto F
	}
	aE = ay
	aF = u
G:
	*(*int32)(unsafe.Add(a, uint32(Q))) = aF
	if aE == 0 {
		goto H
	}
I:
	if l1 == 0 {
		goto J
	}
	b8 = Fn26540(m, P)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	Fn24872(m, b8)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
e:
	w = Fn25090(m, l0, c+4, l1, c+8)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if w != 0 {
		goto K
	}
L:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aQ == 0 {
		goto f
	}
	if 0 < aQ {
		goto M
	}
N:
	if w != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	ac = Fn25094(m, l0, c+4, l1, c, e)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if ac == 0 {
		goto g
	}
	ad = c + 4
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	ae = base.I32_extend16_s(aX)
	if aX&17 != 0 {
		A = 0
		goto k
	}
	if ae&2 != 0 {
		A = l0 + 6
		goto k
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = cx
k:
	B = *(*int32)(unsafe.Add(a, uint32(ad)))
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ae < 0 {
		goto O
	}
	aY = ae >> 5
P:
	cz = Fn25707(m, A+B<<1, aY-B)
	a = m.M
	aZ = cz - A
	C = aZ >> 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = C
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if af < 0 {
		goto Q
	}
	ag = af >> 5
R:
	if ag != C {
		goto S
	}
	a3 = B
T:
	*(*int32)(unsafe.Add(a, uint32(ad))) = a3
	if l1 == 1 {
		goto U
	}
	cD = Fn26540(m, ac)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	Fn24872(m, cD)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
g:
	a4 = c + 4
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	ah = base.I32_extend16_s(a5)
	if a5&17 != 0 {
		D = 0
		goto l
	}
	if ah&2 != 0 {
		D = l0 + 6
		goto l
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = cG
l:
	a6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ah < 0 {
		goto V
	}
	a7 = ah >> 5
W:
	cI = Fn25707(m, D+a6<<1, a7-a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4))) = (cI - D) >> 1
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a8 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if a8 < 0 {
		goto X
	}
	a9 = a8 >> 5
Y:
	if cJ != a9 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
	bc = 1
Z:
	m.G0 = c + 16
	if bc == 0 {
		goto aa
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	cS = m.G0
	i = cS - 96
	m.G0 = i
	f = Fn26996(m, i+72, l2)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cU {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 17184
	cV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 < cV {
		goto ab
	}
ac:
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if c4 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 23943264
	bi = 8
	h = i + bi
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(bi)
	*(*int32)(unsafe.Add(a, uint32(h))) = 24307284
	aj = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aj == 0 {
		goto ad
	}
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(aj+16))))
	if c6 != 0 {
		goto ae
	}
	c8 = 264
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aj
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(c8)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 9
m:
	bj = Fn25308(m, h, 0)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = Fn26647(m, h)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i))) = dc
	if bj == 0 {
		goto af
	}
ag:
	Fn27005(m, f, bj, l2)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
c:
	de = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 17183
	Fn27001(m, b)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < dg {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 17184
ah:
	dh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if dh <= 0 {
		goto n
	}
	F = 0
	bk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if F < bk {
		goto ai
	}
	bt = F
aj:
	Fn27005(m, b, bt, l2)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(l2)))
	if do <= 0 {
		goto ah
	}
	Fn27001(m, b)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = de
	dq = Fn27000(m, f)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	m.G0 = i + 96
	ds = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ds {
		goto h
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dt <= 1 {
		goto ak
	}
al:
	bG = Fn25405(m, 88)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if bG == 0 {
		goto o
	}
	dA = m.G0
	l = dA + -64
	m.G0 = l
	dB = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(dB)
	*(*int32)(unsafe.Add(a, uint32(l))) = 24307284
	r = Fn25293(m, bG, l, 0)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	dD = Fn26647(m, l)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(r)+84)) = bH
	*(*int32)(unsafe.Add(a, uint32(r)+76)) = bH
	*(*int32)(unsafe.Add(a, uint32(r))) = 23943312
	Fn25100(m, r, b, l2)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	m.G0 = l - -64
	g = r
am:
	K = g + 4
	dJ = Fn26653(m, K, d+28)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	bJ = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+94)) = uint16(bJ)
	dL = Fn26628(m, K, d+94, bJ, 1)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	s = int32(*(*int16)(unsafe.Add(a, uint32(g)+8)))
	if s < 0 {
		goto an
	}
	L = s >> 5
ao:
	as = L - 1
	if as != 0 {
		goto p
	}
	if s&1 == 0 {
		goto p
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if dO&1 != 0 {
		goto ap
	}
d:
	if E == 0 {
		j = g
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if at != 0 {
		goto aq
	}
q:
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = E
	j = g
b:
	dZ = Fn27000(m, b)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	d1 = Fn26647(m, d+28)
	a = m.M
	d2 = m.ExcPending
	if d2 == 0 {
		bK = j
		goto x
	}
a:
	return 0
y:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bS&1 != 0 {
		goto ar
	}
as:
	goto i
ar:
	bT = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bT)
	goto as
z:
	ax = bU
	goto A
B:
	aA = bY
	goto C
D:
	T = b0
	goto E
F:
	if uint32(v) < uint32(T) {
		goto at
	}
	U = 65535
au:
	b3 = base.B2i32(U == 59)
	if U == 59 {
		goto av
	}
	aD = u
aw:
	aE = b3
	aF = aD
	goto G
at:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S&2 != 0 {
		goto ax
	}
	aC = b1
ay:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(aC+aB))))
	U = b2
	goto au
ax:
	aC = l0 + 6
	goto ay
av:
	aD = v + 1
	goto aw
H:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if aG&1 != 0 {
		goto az
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = base.I32_extend16_s(aG)
	if V < 0 {
		goto aA
	}
	aH = V >> 5
aB:
	if aH == 0 {
		goto r
	}
	b7 = V & 30
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(b7)
r:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto I
az:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if b4&1 != 0 {
		goto aC
	}
aD:
	goto r
aC:
	b5 = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(b5)
	goto aD
aA:
	aH = b6
	goto aB
J:
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	goto e
f:
	Fn27001(m, b)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if ba != 0 {
		goto aE
	}
aF:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	bc = bb
	goto Z
K:
	if l1 == 0 {
		goto aG
	}
	Fn27008(m, b, w, 0, c+8)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
aH:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < ce {
		goto f
	}
	W = c + 4
	aI = 0
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	X = base.I32_extend16_s(aJ)
	if aJ&17 != 0 {
		x = aI
		goto s
	}
	if X&2 != 0 {
		x = l0 + 6
		goto s
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = cf
s:
	y = *(*int32)(unsafe.Add(a, uint32(W)))
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if X < 0 {
		goto aI
	}
	aK = X >> 5
aJ:
	ch = Fn25707(m, x+y<<1, aK-y)
	a = m.M
	aL = ch - x
	z = aL >> 1
	*(*int32)(unsafe.Add(a, uint32(W))) = z
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Y = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if Y < 0 {
		goto aK
	}
	Z = Y >> 5
aL:
	if Z != z {
		goto aM
	}
	aO = aI
	aP = y
aN:
	*(*int32)(unsafe.Add(a, uint32(W))) = aP
	if aO != 0 {
		goto e
	}
	goto L
aG:
	Fn27005(m, b, w, c+8)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto aH
aI:
	aK = cg
	goto aJ
aK:
	Z = ci
	goto aL
aM:
	if uint32(z) < uint32(Z) {
		goto aO
	}
	aa = 65535
aP:
	cl = base.B2i32(aa == 59)
	if aa == 59 {
		goto aQ
	}
	aN = y
aR:
	aO = cl
	aP = aN
	goto aN
aO:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Y&2 != 0 {
		goto aS
	}
	aM = cj
aT:
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(aM+aL))))
	aa = ck
	goto aP
aS:
	aM = l0 + 6
	goto aT
aQ:
	aN = z + 1
	goto aR
M:
	k = 0
aU:
	ab = 0
	if k < ab {
		o = ab
		goto t
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cm <= k {
		o = ab
		goto t
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	co = *(*int32)(unsafe.Add(a, uint32(cn+k<<2)))
	o = co
t:
	aR = 0
	cp = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aS = int32(*(*int16)(unsafe.Add(a, uint32(o)+8)))
	if aS < aR {
		goto aV
	}
	aT = aS >> 5
aW:
	cq = Fn26686(m, e, o+4, aR, aT)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aU-1 != k {
		goto aX
	}
	aV = aU
aY:
	aW = k + 1
	if aW < aV {
		k = aW
		goto aU
	}
	goto N
aV:
	aT = cp
	goto aW
aX:
	cs = 59
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(cs)
	ct = Fn26628(m, e, c+14, 0, 1)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aV = cv
	goto aY
O:
	aY = cy
	goto P
Q:
	ag = cA
	goto R
S:
	if uint32(C) < uint32(ag) {
		goto aZ
	}
	a1 = 65535
a0:
	if a1 == 59 {
		goto a1
	}
	a2 = B
a2:
	a3 = a2
	goto T
aZ:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af&2 != 0 {
		goto a3
	}
	a0 = cB
a4:
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(a0+aZ))))
	a1 = cC
	goto a0
a3:
	a0 = l0 + 6
	goto a4
a1:
	a2 = C + 1
	goto a2
U:
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	goto g
V:
	a7 = cH
	goto W
X:
	a9 = cK
	goto Y
aE:
	cM = Fn26540(m, ba)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	Fn24872(m, cM)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto aF
aa:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65569
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if bd == 0 {
		j = n
		goto b
	}
	cP = Fn26540(m, bd)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	Fn24872(m, cP)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	j = n
	goto b
ab:
	p = 0
a5:
	ai = 0
	if p < ai {
		q = ai
		goto u
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cW <= p {
		q = ai
		goto u
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(cX+p<<2)))
	q = cY
u:
	cZ = *(*int32)(unsafe.Add(a, uint32(q)+76))
	be = int32(*(*int16)(unsafe.Add(a, uint32(q)+72)))
	if be < 0 {
		goto a6
	}
	bf = be >> 5
a7:
	if bf != 0 {
		goto a8
	}
a9:
	bh = p + 1
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bh < c3 {
		p = bh
		goto a5
	}
	goto ac
a6:
	bf = cZ
	goto a7
a8:
	bg = Fn25089(m, q)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if bg == 0 {
		goto ba
	}
	Fn27005(m, f, bg, l2)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < c2 {
		goto c
	}
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65569
	goto c
ad:
	c5 = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(c5)
	goto m
ae:
	c7 = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(c7)
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 0
	goto m
af:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65568
	goto ag
ai:
	di = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(0+di)))
	bl = bk - 1
	if bl != 0 {
		goto bb
	}
	bs = bl
bc:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bs
	bt = dj
	goto aj
bb:
	ak = F
	bm = F
bd:
	dk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bn = dk + ak
	bo = 4
	dl = *(*int32)(unsafe.Add(a, uint32(bn+bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = dl
	bp = 1
	bq = bm + bp
	dm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	br = dm - bp
	if bq < br {
		ak = ak + bo
		bm = bq
		goto bd
	}
	bs = br
	goto bc
h:
	au = 0
	if E == au {
		j = au
		goto b
	}
	dW = Fn26540(m, E)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	Fn24872(m, dW)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	j = au
	goto b
o:
	dV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < dV {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto h
be:
	bI = 0
	dG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dG <= bI {
		ar = bI
		goto bf
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(dH+0)))
	ar = dI
bf:
	if ar == 0 {
		goto o
	}
	g = ar
	goto am
ak:
	al = d + 28
	bu = 59
	am = 0
	du = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bv = int32(*(*int16)(unsafe.Add(a, uint32(d)+32)))
	if bv < am {
		goto bg
	}
	G = bv >> 5
bh:
	dv = *(*int32)(unsafe.Add(a, uint32(al)+16))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(al)+4)))
	if bw&2 != 0 {
		goto bi
	}
	an = dv
bj:
	dw = *(*int32)(unsafe.Add(a, uint32(al)+8))
	bx = base.I32_extend16_s(bw)
	if bx < 0 {
		goto bk
	}
	H = bx >> 5
bl:
	if am < H {
		goto bm
	}
	ao = H
bn:
	by = 0
	dx = m.G0
	ap = dx - 16
	m.G0 = ap
	*(*uint16)(unsafe.Add(a, uint32(ap)+14)) = uint16(bu)
	bz = H - ao
	if G < bz {
		goto bo
	}
	bA = bz
bp:
	bB = 0
	if bB <= G {
		goto bq
	}
	aq = bB
br:
	if aq <= 0 {
		J = by
		goto v
	}
	bC = aq << 1
	I = an + ao<<1
bs:
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if bu == dy {
		goto bt
	}
	bD = 2
	bE = bC - bD
	if bE != 0 {
		bC = bE
		I = I + bD
		goto bs
	}
	J = by
v:
	m.G0 = ap + 16
	if J != 0 {
		goto bu
	}
	bF = -1
bv:
	if bF < 0 {
		goto be
	}
	goto al
bg:
	G = du
	goto bh
bi:
	an = d + 34
	goto bj
bk:
	H = dw
	goto bl
bm:
	ao = am
	goto bn
bo:
	bA = G
	goto bp
bq:
	aq = bA
	goto br
bt:
	J = I
	goto v
bu:
	bF = (J - an) >> 1
	goto bv
p:
	if L == 0 {
		goto d
	}
	if L <= 1024 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = as
	dR = s | 65504
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(dR)
	goto d
an:
	L = dN
	goto ao
ap:
	dP = 2
	*(*uint16)(unsafe.Add(a, uint32(K)+4)) = uint16(dP)
	goto d
bw:
	dQ = s&31 | as<<5
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(dQ)
	goto d
aq:
	dS = *(*int32)(unsafe.Add(a, uint32(at)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	m.T0[dT].(func(*base.Module, int32))(m, at)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto q
	goto q
}
func Fn25308(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ar, de, b, df, a6, dg, dh, di, a7, dj, e, as, at, dk, a8, dl int32
	var dm, dn, do, dp, dq, dr, ds, dt, a9, y, du, dv, au, ba, dw, g int32
	var dx, bb, bc, dy, dz, dA, bd, dB, dC, dD, dE, be, dF, dG, dH, bf int32
	var N, dI, c, av, aw, dJ, f, dK, dL, dM, dN, dO, dP, dQ, dR, O int32
	var dS, dT, bg, o, bh, ax, dU, P, bi, bj, dV, dW, dX, dY, dZ, z int32
	var Q, bk, d0, d1, bl, ay, bm, d2, bn, bo, d3, bp, bq, d4, br, bs int32
	var bt, d5, bu, d6, d7, d8, bv, d9, ea, eb, ec, az, ed, ee, ef, bw int32
	var bx, by, bz, aA, bA, A, bB, u, eg, aB, eh, ei, ej, B, bC, bD int32
	var ek, bE, bF, el, em, en, R, bG, eo, ep, bH, aC, bI, eq, bJ, bK int32
	var er, bL, bM, es, bN, bO, S, et, eu, ev, ew, ex, ey, ez, eA, eB int32
	var bP, eC, eD, bQ, C, eE, eF, eG, eH, eI, eJ, aD, bR, eK, eL, eM int32
	var eN, eO, eP, aE, bS, eQ, eR, eS, d, T, eT, h, k, eU, eV, bT int32
	var eW, eX, bU, eY, eZ, e0, e1, e2, l, e3, e4, e5, e6, e7, i, bV int32
	var e8, aF, q, U, bW, D, bX, e9, V, aG, fa, bY, W, E, X, fb int32
	var fc, aH, fd, Y, aI, bZ, b0, b1, b2, b3, b4, b5, r, b6, b7, fe int32
	var aJ, s, Z, b8, F, ff, aa, b9, fg, ca, ab, G, aK, H, ac, fh int32
	var fi, aL, fj, ad, cb, cc, aM, cd, ce, cf, cg, ch, ci, cj, t, n int32
	var fk, fl, ck, aN, fm, cl, ae, fn, cm, aO, fo, cn, af, aP, co, fp int32
	var aQ, cp, cq, cr, aR, cs, ag, fq, ct, cu, ah, aS, aT, cv, fr, cw int32
	var cx, fs, ft, cy, cz, cA, ai, fu, fv, fw, fx, fy, fz, v, fA, aj int32
	var cB, fB, fC, cC, aU, cD, fD, cE, cF, fE, cG, cH, fF, cI, cJ, cK int32
	var fG, cL, aV, fH, cM, ak, fI, cN, aW, fJ, cO, al, aX, cP, fK, aY int32
	var cQ, cR, cS, aZ, cT, am, fL, cU, cV, an, a0, fM, fN, fO, fP, cW int32
	var fQ, w, ao, cX, fR, fS, cY, a1, cZ, fT, c0, c1, fU, c2, c3, fV int32
	var c4, c5, c6, fW, c7, fX, a2, fY, fZ, I, a3, f0, f1, f2, J, f3 int32
	var f4, f5, c8, f6, c9, f7, da, f8, f9, db, K, ga, gb, a4, gc, gd int32
	var ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, x, dc, gp, gq, gr, j int32
	var ap, gs, gt, dd, gu, gv, gw, L, aq, a5, gx, gy, gz, gA, p int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dm, do, dq, dL, dN, dP, dV, dX, d9, ee, el, eA, e6, fs, fu, gc
	_, _, _, _, _, _, _ = ge, gg, gi, gk, gm, gs, gu
	ar = 0
	de = m.G0
	b = de - 464
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ar
	Fn26494(m, 25705588)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[67]))
	if a6 == 0 {
		goto r
	}
	a7 = a6
s:
	dj = m.G0
	e = dj - 208
	m.G0 = e
	as = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+148)) = uint16(as)
	at = 24307284
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = at
	*(*uint16)(unsafe.Add(a, uint32(e)+84)) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = at
	*(*uint16)(unsafe.Add(a, uint32(e)+20)) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = at
	Fn25096(m, l0, e+144, e+80, e+16, e+15)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	a8 = Fn25216(m, a7, e+144, e+80, e+16)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = Fn26647(m, e+16)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = Fn26647(m, e+80)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = Fn26647(m, e+144)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if a8 != 0 {
		goto t
	}
	a9 = 0
u:
	m.G0 = e + 208
	y = a9
v:
	du = *(*int32)(unsafe.Add(a, _consts[68]))
	Fn27779(m, du)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if dv <= 0 {
		goto w
	}
	if y != 0 {
		goto x
	}
y:
	aE = 0
	bS = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if bS == aE {
		p = aE
		goto b
	}
	eQ = Fn25210(m, bS)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	Fn24872(m, eQ)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	p = aE
b:
	m.G0 = b + 464
	return p
a:
	return 0
r:
	dg = Fn25309(m, b+388)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg == 0 {
		y = ar
		goto v
	}
	di = *(*int32)(unsafe.Add(a, _consts[67]))
	a7 = di
	goto s
t:
	ds = Fn25217(m, l0, a8, b+384, b+388)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	a9 = ds
	goto u
h:
	if l1 == 0 {
		p = j
		goto b
	}
	if j == 0 {
		p = j
		goto b
	}
	ap = j + 4
	gs = Fn26653(m, ap, l1)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	dd = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(dd)
	gu = Fn26628(m, ap, b+4, dd, 1)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	gw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	L = int32(*(*int16)(unsafe.Add(a, uint32(j)+8)))
	if L < 0 {
		goto z
	}
	aq = L >> 5
A:
	a5 = aq - 1
	if a5 != 0 {
		goto i
	}
	if L&1 == 0 {
		goto i
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+4)))
	if gx&1 != 0 {
		goto B
	}
C:
	p = j
	goto b
D:
	d = *(*int32)(unsafe.Add(a, uint32(b)+384))
	T = 0
	eT = m.G0
	h = eT - 160
	m.G0 = h
	k = b + 388
	eU = *(*int32)(unsafe.Add(a, uint32(k)))
	if T < eU {
		x = T
		goto d
	}
	eV = *(*int32)(unsafe.Add(a, uint32(d)+144))
	switch eV {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	default:
		x = T
	}
d:
	m.G0 = h + 160
	dc = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if dc != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	j = x
	goto h
w:
	au = y
J:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if ba == 0 {
		j = au
		goto h
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ba)+144))
	if dw != 2 {
		goto D
	}
	g = Fn25196(m, b+4, b+388)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+384))
	bc = b + 388
	dy = *(*int32)(unsafe.Add(a, uint32(bc)))
	if dy <= 0 {
		goto K
	}
L:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if bd != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	Fn26494(m, 25705588)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, _consts[67]))
	if be == 0 {
		goto O
	}
	bf = be
P:
	N = b + 388
	dI = m.G0
	c = dI - 208
	m.G0 = c
	av = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(av)
	aw = 24307284
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = aw
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(av)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aw
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(av)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aw
	Fn25096(m, l0, c+144, c+80, c+16, c+15)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	f = Fn25216(m, bf, c+144, c+80, c+16)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = Fn26647(m, c+16)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	dN = Fn26647(m, c+80)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	dP = Fn26647(m, c+144)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if f != 0 {
		goto Q
	}
	bQ = 0
R:
	m.G0 = c + 208
	C = bQ
S:
	eE = *(*int32)(unsafe.Add(a, _consts[68]))
	Fn27779(m, eE)
	a = m.M
	Fn25197(m, g)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if eG <= 0 {
		au = C
		goto J
	}
	if C != 0 {
		goto T
	}
U:
	aD = 0
	bR = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if bR == aD {
		p = aD
		goto b
	}
	eK = Fn25210(m, bR)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	Fn24872(m, eK)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	p = aD
	goto b
K:
	dz = *(*int32)(unsafe.Add(a, uint32(bb)+140))
	Fn25198(m, g, bb+68, dz, b+392, bc)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto L
M:
	dB = Fn25210(m, bd)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	Fn24872(m, dB)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto N
O:
	dF = Fn25309(m, b+388)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	if dF == 0 {
		C = au
		goto S
	}
	dH = *(*int32)(unsafe.Add(a, _consts[67]))
	bf = dH
	goto P
Q:
	dR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 2 < uint32(dR) {
		goto e
	}
	O = g + 28
	dS = *(*int32)(unsafe.Add(a, uint32(g)+32))
	switch dS {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(f))) = 5
	ec = *(*int32)(unsafe.Add(a, uint32(g)+52))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = ec
	az = Fn25405(m, 24)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if az != 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = az
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(f)+8)))
	if bw&1 != 0 {
		goto Z
	}
	bx = bw & 30
aa:
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(bx)
	by = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if bz < by {
		goto ab
	}
	aA = bz
ac:
	if aA <= 0 {
		goto e
	}
	bA = 4
	A = g + bA
	bB = f + bA
	u = 0
ad:
	eg = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if eg <= u {
		goto k
	}
	aB = 0
	if u < aB {
		B = aB
		goto l
	}
	eh = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if eh <= u {
		B = aB
		goto l
	}
	ei = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(ei+u<<2)))
	B = ej
l:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(B)+4)))
	if uint32(bC) < 32 {
		goto k
	}
	bD = 0
	ek = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bE = base.I32_extend16_s(bC)
	if bE < bD {
		goto ae
	}
	bF = bE >> 5
af:
	el = Fn26686(m, bB, B, bD, bF)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
k:
	en = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if en != 0 {
		goto ag
	}
ah:
	bP = u + 1
	if aA != bP {
		u = bP
		goto ad
	}
e:
	eC = Fn25217(m, l0, f, b+384, N)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	bQ = eC
	goto R
W:
	d5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d5 != 0 {
		goto j
	}
	bu = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if d6 <= bu {
		bv = bu
		goto ai
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7+0)))
	bv = d8
ai:
	d9 = Fn26653(m, f+4, bv)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(g)+52))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 6
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = eb
	goto e
V:
	dT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	switch dT {
	case 0:
		goto aj
	case 1:
	default:
		goto j
	}
	z = g + 4
	Q = 0
	bk = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if Q < bk {
		goto ak
	}
	bt = Q
al:
	*(*int32)(unsafe.Add(a, uint32(f))) = 4
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = bt
	goto e
aj:
	*(*int32)(unsafe.Add(a, uint32(f))) = 6
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = bg
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 23944780
	o = c + 144
	bh = 8
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(bh)
	*(*int32)(unsafe.Add(a, uint32(o))) = 24307284
	ax = *(*int32)(unsafe.Add(a, uint32(c+bh)))
	if ax == bg {
		goto am
	}
	P = Fn26892(m, ax)
	a = m.M
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if P <= 1023 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = P
	bj = bi | -32
ao:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ax
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(bj)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = P + 1
ap:
	dV = Fn26655(m, f+4, o)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	dX = Fn26647(m, o)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dZ
	goto e
am:
	dU = 2
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(dU)
	goto ap
an:
	bj = bi&31 | P<<5
	goto ao
ak:
	d0 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(0+d0)))
	bl = bk - 1
	if bl != 0 {
		goto aq
	}
	bs = bl
ar:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = bs
	bt = d1
	goto al
aq:
	ay = Q
	bm = Q
as:
	d2 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bn = d2 + ay
	bo = 4
	d3 = *(*int32)(unsafe.Add(a, uint32(bn+bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = d3
	bp = 1
	bq = bm + bp
	d4 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	br = d4 - bp
	if bq < br {
		ay = ay + bo
		bm = bq
		goto as
	}
	bs = br
	goto ar
X:
	ee = Fn26996(m, az, N)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto Y
Z:
	bx = 2
	goto aa
ab:
	aA = by
	goto ac
ae:
	bF = ek
	goto af
ag:
	R = 0
	bG = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if R < bG {
		goto at
	}
	S = R
au:
	et = *(*int32)(unsafe.Add(a, uint32(f)+76))
	Fn27004(m, et, S, N)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if S == 0 {
		goto m
	}
	ev = *(*int32)(unsafe.Add(a, uint32(N)))
	if ev <= 0 {
		goto m
	}
	ew = Fn25121(m, S)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	Fn24872(m, ew)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
m:
	ez = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+144)) = uint16(ez)
	eA = Fn26628(m, bB, c+144, 0, 1)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	goto ah
at:
	eo = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(0+eo)))
	bH = bG - 1
	if bH != 0 {
		goto av
	}
	bO = bH
aw:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bO
	S = ep
	goto au
av:
	aC = R
	bI = R
ax:
	eq = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bJ = eq + aC
	bK = 4
	er = *(*int32)(unsafe.Add(a, uint32(bJ+bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = er
	bL = 1
	bM = bI + bL
	es = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bN = es - bL
	if bM < bN {
		aC = aC + bK
		bI = bM
		goto ax
	}
	bO = bN
	goto aw
T:
	eH = *(*int32)(unsafe.Add(a, uint32(C)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	m.T0[eI].(func(*base.Module, int32))(m, C)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto U
x:
	eN = *(*int32)(unsafe.Add(a, uint32(y)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	m.T0[eO].(func(*base.Module, int32))(m, y)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	goto y
G:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+132))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	l = h + 96
	e3 = 65535
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(e3)
	e4 = 34
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(e4)
	*(*int32)(unsafe.Add(a, uint32(l))) = 24307284
	e5 = 65535
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(e5)
	e6 = Fn26628(m, l, h+8, 0, 1)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	i = d + 68
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if bV&1 != 0 {
		goto c
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aF = base.I32_extend16_s(bV)
	if aF < 0 {
		goto ay
	}
	q = aF >> 5
az:
	if q < 0 {
		goto c
	}
	U = q & (q >> 31)
	bW = q - U
	if uint32(q) < uint32(bW) {
		goto aA
	}
	D = bW
aB:
	if D == 0 {
		goto c
	}
	bX = h + 102
	e9 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aF&2 != 0 {
		goto aC
	}
	V = e9
aD:
	aG = 0
	fa = *(*int32)(unsafe.Add(a, uint32(d)+76))
	bY = int32(*(*int16)(unsafe.Add(a, uint32(d)+72)))
	if bY < aG {
		goto aE
	}
	W = bY >> 5
aF:
	E = -1
	if D == 0 {
		r = E
		goto f
	}
	if U < 0 {
		r = E
		goto f
	}
	if V == 0 {
		r = E
		goto f
	}
	X = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if X&1 != 0 {
		r = E
		goto f
	}
	if D < 0 {
		goto aG
	}
aH:
	fc = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if X&2 != 0 {
		goto aI
	}
	aH = fc
aJ:
	fd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if X < 0 {
		goto aK
	}
	Y = X >> 5
aL:
	if aG < Y {
		goto aM
	}
	aI = Y
aN:
	bZ = Y - aI
	if W < bZ {
		goto aO
	}
	b0 = bZ
aP:
	b1 = 0
	if b1 <= W {
		goto aQ
	}
	b2 = b1
aR:
	b3 = 1
	b4 = Fn26890(m, aH+aI<<1, b2, V+U<<(uint(b3)%32), D)
	a = m.M
	if b4 != 0 {
		goto aS
	}
	b5 = -1
aT:
	r = b5
f:
	if r < 0 {
		goto c
	}
	b6 = r
aU:
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if b7&1 != 0 {
		goto c
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aJ = base.I32_extend16_s(b7)
	if aJ < 0 {
		goto aV
	}
	s = aJ >> 5
aW:
	if s < 0 {
		goto c
	}
	Z = s & (s >> 31)
	b8 = s - Z
	if uint32(s) < uint32(b8) {
		goto aX
	}
	F = b8
aY:
	if F == 0 {
		goto c
	}
	ff = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aJ&2 != 0 {
		goto aZ
	}
	aa = ff
a0:
	b9 = b6 + 1
	fg = *(*int32)(unsafe.Add(a, uint32(d)+76))
	ca = int32(*(*int16)(unsafe.Add(a, uint32(d)+72)))
	if ca < 0 {
		goto a1
	}
	ab = ca >> 5
a2:
	if b9 < ab {
		goto a3
	}
	G = ab
a4:
	aK = ab - G
	H = -1
	if F == 0 {
		t = H
		goto g
	}
	if Z < 0 {
		t = H
		goto g
	}
	if aa == 0 {
		t = H
		goto g
	}
	ac = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if ac&1 != 0 {
		t = H
		goto g
	}
	if F < 0 {
		goto a5
	}
a6:
	fi = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ac&2 != 0 {
		goto a7
	}
	aL = fi
a8:
	fj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ac < 0 {
		goto a9
	}
	ad = ac >> 5
ba:
	if G < ad {
		goto bb
	}
	cb = ad
bc:
	cc = 0
	if cc <= G {
		goto bd
	}
	aM = cc
be:
	cd = ad - aM
	if aK < cd {
		goto bf
	}
	ce = cd
bg:
	cf = 0
	if cf <= aK {
		goto bh
	}
	cg = cf
bi:
	ch = 1
	ci = Fn26890(m, aL+aM<<1, cg, aa+Z<<(uint(ch)%32), F)
	a = m.M
	if ci != 0 {
		goto bj
	}
	cj = -1
bk:
	t = cj
g:
	if 0 <= t {
		b6 = t
		goto aU
	}
c:
	n = Fn26999(m, h+72, 15796, 0, k)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	fl = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(fl)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 24307284
	ck = 65535
	aN = 0
	fm = *(*int32)(unsafe.Add(a, uint32(d)+76))
	cl = int32(*(*int16)(unsafe.Add(a, uint32(d)+72)))
	if cl < aN {
		goto bl
	}
	ae = cl >> 5
bm:
	fn = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if cm&2 != 0 {
		goto bn
	}
	aO = fn
bo:
	fo = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cn = base.I32_extend16_s(cm)
	if cn < 0 {
		goto bp
	}
	af = cn >> 5
bq:
	if aN < af {
		goto br
	}
	aP = af
bs:
	co = 0
	fp = m.G0
	aQ = fp - 16
	m.G0 = aQ
	*(*uint16)(unsafe.Add(a, uint32(aQ)+14)) = uint16(ck)
	cp = af - aP
	if ae < cp {
		goto bt
	}
	cq = cp
bu:
	cr = 0
	if cr <= ae {
		goto bv
	}
	aR = cr
bw:
	if aR <= 0 {
		ah = co
		goto n
	}
	cs = aR << 1
	ag = aO + aP<<1
bx:
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if ck == fq {
		goto by
	}
	ct = 2
	cu = cs - ct
	if cu != 0 {
		cs = cu
		ag = ag + ct
		goto bx
	}
	ah = co
n:
	m.G0 = aQ + 16
	if ah != 0 {
		goto bz
	}
	aS = -1
bA:
	if 0 <= aS {
		goto bB
	}
bC:
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(d)+72)))
	if 32 <= uint32(fM) {
		goto bD
	}
bE:
	cW = *(*int32)(unsafe.Add(a, uint32(d)+132))
	fQ = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	if fQ != 0 {
		goto bF
	}
bG:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = a2
	fY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < fY {
		goto bH
	}
	c9 = Fn25405(m, 88)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	if c9 == 0 {
		goto bI
	}
	da = *(*int32)(unsafe.Add(a, uint32(d)+136))
	if da != 0 {
		goto bJ
	}
	db = 0
bK:
	K = Fn25293(m, c9, d+4, db)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(K)+84)) = e2
	*(*int32)(unsafe.Add(a, uint32(K)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = 23943312
	Fn25100(m, K, n, k)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	a4 = K
o:
	gc = Fn26647(m, h+8)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	ge = Fn27000(m, n)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	gg = Fn26647(m, l)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	x = a4
	goto d
E:
	bT = Fn25306(m, d+68, 0, k)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < eX {
		x = T
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)+136))
	if bU != 0 {
		goto bL
	}
bM:
	x = bT
	goto d
bL:
	eY = Fn26544(m, bU)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	Fn25296(m, bT, eY)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	goto bM
ay:
	q = e8
	goto az
aA:
	D = q
	goto aB
aC:
	V = bX
	goto aD
aE:
	W = fa
	goto aF
aG:
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(V+U<<1))))
	if fb == 0 {
		r = E
		goto f
	}
	goto aH
aI:
	aH = d + 74
	goto aJ
aK:
	Y = fd
	goto aL
aM:
	aI = aG
	goto aN
aO:
	b0 = W
	goto aP
aQ:
	b2 = b0
	goto aR
aS:
	b5 = (b4 - aH) >> (uint(b3) % 32)
	goto aT
aV:
	s = fe
	goto aW
aX:
	F = s
	goto aY
aZ:
	aa = bX
	goto a0
a1:
	ab = fg
	goto a2
a3:
	G = b9
	goto a4
a5:
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(aa+Z<<1))))
	if fh == 0 {
		t = H
		goto g
	}
	goto a6
a7:
	aL = d + 74
	goto a8
a9:
	ad = fj
	goto ba
bb:
	cb = G
	goto bc
bd:
	aM = cb
	goto be
bf:
	ce = aK
	goto bg
bh:
	cg = ce
	goto bi
bj:
	cj = (ci - aL) >> (uint(ch) % 32)
	goto bk
bl:
	ae = fm
	goto bm
bn:
	aO = d + 74
	goto bo
bp:
	af = fo
	goto bq
br:
	aP = aN
	goto bs
bt:
	cq = ae
	goto bu
bv:
	aR = cq
	goto bw
by:
	ah = ag
	goto n
bz:
	aS = (ah - aO) >> 1
	goto bA
bB:
	aT = aS
bN:
	cv = 0
	fr = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cw = int32(*(*int16)(unsafe.Add(a, uint32(h)+12)))
	if cw < cv {
		goto bO
	}
	cx = cw >> 5
bP:
	fs = Fn26684(m, h+8, cv, cx, i, 0, aT)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	cy = aT + 1
	if cy == 2147483647 {
		goto bQ
	}
	ai = 0
	fu = Fn26644(m, i, ai, cy, ai, ai, ai)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
bR:
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(h)+12)))
	if 32 <= uint32(fw) {
		goto bS
	}
bT:
	v = *(*int32)(unsafe.Add(a, uint32(d)+132))
	fA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if fA != 0 {
		goto bU
	}
bV:
	cL = 65535
	aV = 0
	fH = *(*int32)(unsafe.Add(a, uint32(d)+76))
	cM = int32(*(*int16)(unsafe.Add(a, uint32(d)+72)))
	if cM < aV {
		goto bW
	}
	ak = cM >> 5
bX:
	fI = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if cN&2 != 0 {
		goto bY
	}
	aW = fI
bZ:
	fJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cO = base.I32_extend16_s(cN)
	if cO < 0 {
		goto b0
	}
	al = cO >> 5
b1:
	if aV < al {
		goto b2
	}
	aX = al
b3:
	cP = 0
	fK = m.G0
	aY = fK - 16
	m.G0 = aY
	*(*uint16)(unsafe.Add(a, uint32(aY)+14)) = uint16(cL)
	cQ = al - aX
	if ak < cQ {
		goto b4
	}
	cR = cQ
b5:
	cS = 0
	if cS <= ak {
		goto b6
	}
	aZ = cS
b7:
	if aZ <= 0 {
		an = cP
		goto p
	}
	cT = aZ << 1
	am = aW + aX<<1
b8:
	fL = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	if cL == fL {
		goto b9
	}
	cU = 2
	cV = cT - cU
	if cV != 0 {
		cT = cV
		am = am + cU
		goto b8
	}
	an = cP
p:
	m.G0 = aY + 16
	if an != 0 {
		goto ca
	}
	a0 = -1
cb:
	if 0 <= a0 {
		aT = a0
		goto bN
	}
	goto bC
bO:
	cx = fr
	goto bP
bQ:
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(d)+72)))
	if cz&1 != 0 {
		goto cc
	}
	cA = cz & 30
cd:
	*(*uint16)(unsafe.Add(a, uint32(d)+72)) = uint16(cA)
	goto bR
cc:
	cA = 2
	goto cd
bS:
	fx = Fn25306(m, h+8, 0, k)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	Fn27005(m, n, fx, k)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	goto bT
bU:
	aj = 0
	cB = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if aj < cB {
		goto ce
	}
	cK = aj
cf:
	Fn27005(m, n, cK, k)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	goto bV
ce:
	fB = *(*int32)(unsafe.Add(a, uint32(v)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(0+fB)))
	cC = cB - 1
	if cC != 0 {
		goto cg
	}
	cJ = cC
ch:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = cJ
	cK = fC
	goto cf
cg:
	aU = aj
	cD = aj
ci:
	fD = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cE = fD + aU
	cF = 4
	fE = *(*int32)(unsafe.Add(a, uint32(cE+cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = fE
	cG = 1
	cH = cD + cG
	fF = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cI = fF - cG
	if cH < cI {
		aU = aU + cF
		cD = cH
		goto ci
	}
	cJ = cI
	goto ch
bW:
	ak = fH
	goto bX
bY:
	aW = d + 74
	goto bZ
b0:
	al = fJ
	goto b1
b2:
	aX = aV
	goto b3
b4:
	cR = ak
	goto b5
b6:
	aZ = cR
	goto b7
b9:
	an = am
	goto p
ca:
	a0 = (an - aW) >> 1
	goto cb
bD:
	fN = Fn25306(m, i, 0, k)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	Fn27005(m, n, fN, k)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	goto bE
bF:
	w = cW
cj:
	ao = 0
	cX = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if ao < cX {
		goto ck
	}
	c6 = ao
cl:
	Fn27005(m, n, c6, k)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+132))
	fX = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if fX != 0 {
		w = c7
		goto cj
	}
	goto bG
ck:
	fR = *(*int32)(unsafe.Add(a, uint32(w)+12))
	fS = *(*int32)(unsafe.Add(a, uint32(0+fR)))
	cY = cX - 1
	if cY != 0 {
		goto cm
	}
	c5 = cY
cn:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = c5
	c6 = fS
	goto cl
cm:
	a1 = ao
	cZ = ao
co:
	fT = *(*int32)(unsafe.Add(a, uint32(w)+12))
	c0 = fT + a1
	c1 = 4
	fU = *(*int32)(unsafe.Add(a, uint32(c0+c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = fU
	c2 = 1
	c3 = cZ + c2
	fV = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c4 = fV - c2
	if c3 < c4 {
		a1 = a1 + c1
		cZ = c3
		goto co
	}
	c5 = c4
	goto cn
bI:
	*(*int32)(unsafe.Add(a, uint32(k))) = 7
	gi = Fn26647(m, h+8)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	gk = Fn27000(m, n)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	gm = Fn26647(m, l)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	x = 0
	goto d
bH:
	fZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if fZ <= 0 {
		a4 = a2
		goto o
	}
	I = 0
cp:
	a3 = 0
	if I < a3 {
		J = a3
		goto q
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if f0 <= I {
		J = a3
		goto q
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1+I<<2)))
	J = f2
q:
	if J != 0 {
		goto cq
	}
cr:
	c8 = I + 1
	f6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if c8 < f6 {
		I = c8
		goto cp
	}
	a4 = a2
	goto o
cq:
	f3 = *(*int32)(unsafe.Add(a, uint32(J)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+4))
	m.T0[f4].(func(*base.Module, int32))(m, J)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	goto cr
bJ:
	f8 = Fn26544(m, da)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	db = f8
	goto bK
H:
	gp = Fn25210(m, dc)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	Fn24872(m, gp)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	goto I
i:
	if aq == 0 {
		p = j
		goto b
	}
	if aq <= 1024 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a5
	gA = L | 65504
	*(*uint16)(unsafe.Add(a, uint32(j)+8)) = uint16(gA)
	p = j
	goto b
z:
	aq = gw
	goto A
B:
	gy = 2
	*(*uint16)(unsafe.Add(a, uint32(ap)+4)) = uint16(gy)
	goto C
cs:
	gz = L&31 | a5<<5
	*(*uint16)(unsafe.Add(a, uint32(j)+8)) = uint16(gz)
	p = j
	goto b
}
