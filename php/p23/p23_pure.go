//go:build !arm64 && !amd64

package p23

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p22"
	"unsafe"
)

func Fn601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32) int32 {
	a := m.M
	var ca, vF, bP, cj, do, lO, lP, vG, vH, vI, vJ, vK, lQ, vL, vM, lR int32
	var vN, lS, vO, hK, hL, hM, dp, hN, lT, lU, lV, ck, lW, lX, lY, lZ int32
	var ma, mb, mc, md, me, mf, hO, mg, cE, hP, e2, hQ, mh, bQ, mi, mj int32
	var mk, e3, ml, mm, mn, hR, mo, hS, mp, mq, hT, mr, vP, vQ, vR, vS int32
	var hU, ms, mt, e4, bA, mu, mv, vT, dq, ab, l, B, F, g, G, H int32
	var I, J, K, h, y, d, k, cF, i, b, mw, ap, az, e5, dr, aA int32
	var L, S, j, C, p, T, t, n, z, q, N, u, U, r, e6, A int32
	var ac, af, ag, v, e7, s, V, D, E, ad, ae, w, W, O, P, X int32
	var by, bw, vU, vV, mx, my, e8, mz, mA, c, e, Y, av, mB, mC, mD int32
	var mE, Z, f, Q, mF, hV, mG, hW, vW, mH, mI, mJ, vX, mK, mL, mM int32
	var mN, mO, mP, mQ, mR, mS, aw, e9, mT, hX, mU, vY, vZ, hY, v0, v1 int32
	var mV, mW, cG, hZ, h0, h1, h2, v2, mX, bR, mY, mZ, h3, h4, m0, v3 int32
	var m1, h5, m2, m3, h6, m4, m5, cH, m6, cI, fa, fb, v4, v5, v6, v7 int32
	var h7, m7, m8, h8, h9, m9, ia, na, v8, v9, nb, wa, wb, wc, nc, wd int32
	var we, nd, ds, cl, fc, wf, wg, wh, wi, wj, ib, ic, ne, fd, id, wk int32
	var nf, ng, nh, wl, wm, wn, wo, wp, ni, nj, nk, nl, nm, ie, nn, fe int32
	var ig, ih, no, cJ, ff, ii, ij, ik, il, wq, np, bS, nq, nr, im, in int32
	var ns, wr, nt, io, nu, nv, ip, nw, nx, cK, ny, cL, fg, fh, ws, wt int32
	var wu, wv, iq, nz, nA, ir, is, nB, it, nC, ww, wx, cM, wy, iu, iv int32
	var iw, nD, nE, fi, nF, nG, wz, nH, cm, fj, b4, nI, nJ, wA, nK, cN int32
	var ix, wB, wC, iy, iz, nL, nM, nN, nO, iA, nP, nQ, wD, fk, iB, wE int32
	var wF, nR, iC, wG, wH, wI, nS, nT, wJ, wK, wL, nU, dt, wM, wN, wO int32
	var wP, iD, wQ, wR, nV, wS, nW, du, wT, nX, wU, wV, nY, wW, wX, wY int32
	var wZ, w0, w1, nZ, w2, w3, n0, w4, w5, n1, w6, w7, n2, w8, w9, iE int32
	var dv, xa, xb, fl, cn, xc, n3, cO, n4, iF, iG, xd, xe, iH, iI, n5 int32
	var n6, n7, n8, iJ, n9, oa, co, ob, xf, oc, od, xg, cP, dw, oe, xh int32
	var fm, xi, xj, dx, iK, xk, xl, xm, xn, of, iL, og, oh, oi, fn, xo int32
	var fo, fp, xp, oj, xq, xr, fq, ok, xs, xt, xu, ol, om, xv, xw, on int32
	var oo, xx, op, xy, xz, xA, xB, xC, oq, or, xD, xE, xF, os, xG, xH int32
	var xI, xJ, xK, xL, iM, xM, xN, xO, iN, xP, xQ, xR, iO, xS, xT, xU int32
	var xV, xW, xX, iP, xY, iQ, xZ, ot, iR, ou, ov, x0, ow, ox, fr, oy int32
	var dy, fs, oz, oA, x1, oB, oC, iS, iT, oD, oE, iU, oF, oG, oH, x2 int32
	var oI, oJ, ft, dz, iV, oK, fu, oL, iW, oM, oN, oO, oP, oQ, oR, oS int32
	var oT, oU, oV, oW, oX, oY, oZ, aq, ar, R, ax, x, ak, aa, cQ, iX int32
	var dA, iY, o0, o1, cR, iZ, bB, bT, o2, fv, o3, o4, fw, i0, i1, x3 int32
	var i2, i3, i4, x4, o5, x5, o6, o7, x6, o8, x7, x8, x9, i5, ya, o9 int32
	var fx, pa, pb, cb, i6, i7, i8, pc, i9, pd, fy, fz, pe, pf, ja, pg int32
	var ph, pi, pj, pk, dB, jb, pl, jc, jd, je, yb, yc, jf, pm, pn, po int32
	var dC, dD, dE, pp, pq, pr, ps, pt, pu, pv, bJ, pw, px, py, yd, ye int32
	var jg, pz, yf, pA, pB, jh, ji, yg, yh, yi, yj, o, b5, fA, an, cS int32
	var bU, bK, bL, pC, cc, jj, pD, yk, yl, pE, pF, ym, yn, jk, jl, jm int32
	var pG, pH, yo, pI, pJ, pK, jn, jo, pL, pM, pN, jp, pO, pP, fB, pQ int32
	var pR, pS, jq, pT, pU, jr, pV, pW, pX, dF, dG, dH, dI, bM, fC, pY int32
	var cT, cU, fD, cd, bV, pZ, fE, p0, p1, yp, p2, js, yq, p3, jt, p4 int32
	var cp, ju, jv, p5, p6, p7, p8, yr, p9, jw, qa, cV, qb, qc, ys, jx int32
	var jy, yt, qd, qe, dJ, qf, yu, qg, qh, qi, qj, jz, fF, yv, qk, ql int32
	var qm, dK, jA, jB, cW, fG, jC, jD, fH, yw, yx, jE, qn, qo, yy, qp int32
	var jF, qq, qr, qs, qt, qu, yz, yA, bz, cq, bW, b6, cr, bX, ce, qv int32
	var qw, yB, yC, yD, yE, yF, qx, yG, yH, yI, yJ, jG, bY, yK, jH, yL int32
	var yM, yN, bu, qy, qz, qA, yO, cs, jI, qB, yP, qC, yQ, qD, qE, qF int32
	var jJ, jK, qG, qH, yR, qI, yS, jL, qJ, yT, yU, qK, qL, qM, qN, yV int32
	var qO, qP, jM, fI, qQ, qR, qS, yW, qT, qU, yX, yY, qV, qW, dL, yZ int32
	var fJ, y0, cf, fK, qX, qY, y1, y2, jN, y3, y4, qZ, q0, q1, fL, y5 int32
	var q2, q3, q4, jO, fM, fN, q5, q6, q7, jP, q8, q9, fO, fP, fQ, fR int32
	var y6, jQ, dM, y7, y8, jR, y9, jS, ra, rb, rc, rd, re, za, rf, zb int32
	var rg, rh, zc, zd, ri, ze, zf, rj, rk, rl, rm, rn, ro, rp, rq, rr int32
	var rs, rt, ru, rv, rw, bN, dN, dO, jT, dP, dQ, rx, fS, zg, zh, ry int32
	var bC, jU, rz, zi, bD, bE, bF, bG, bH, bI, dR, zj, zk, zl, jV, cX int32
	var rA, rB, rC, rD, jW, rE, zm, zn, zo, jX, zp, zq, cg, fT, fU, fV int32
	var fW, fX, b7, rF, zr, rG, zs, rH, zt, dS, rI, zu, zv, zw, dT, b8 int32
	var fY, rJ, rK, zx, zy, fZ, jY, zz, zA, zB, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, ay, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var zC, cY, cZ, c0, c1, c2, c3, c4, f0, f1, rL, rM, rN, rO, jZ, j0 int32
	var rP, rQ, f2, rR, zD, dU, rS, rT, zE, j1, zF, zG, rU, j2, zH, zI int32
	var dV, j3, zJ, zK, zL, zM, rV, j4, rW, rX, rY, f3, zN, f4, f5, zO int32
	var rZ, zP, zQ, f6, r0, zR, zS, zT, r1, r2, zU, zV, r3, zW, zX, r4 int32
	var f7, zY, r5, zZ, ct, cu, j5, j6, j7, j8, j9, r6, r7, r8, r9, sa int32
	var sb, sc, ka, kb, kc, ch, kd, ke, kf, kg, z0, z1, z2, z3, cv, z4 int32
	var z5, z6, dW, z7, z8, f8, sd, f9, z9, Aa, se, Ab, Ac, sf, c5, Ad int32
	var Ae, sg, c6, kh, Af, Ag, Ah, sh, ki, Ai, si, kj, sj, dX, sk, sl int32
	var sm, Aj, Ak, sn, so, Al, sp, sq, Am, sr, ss, st, su, An, sv, Ao int32
	var Ap, sw, kk, sx, sy, Aq, Ar, As, kl, sz, sA, bZ, c7, cw, b9, ga int32
	var km, kn, ko, kp, At, sB, b0, sC, sD, kq, kr, sE, Au, sF, ks, sG int32
	var sH, kt, sI, sJ, c8, sK, c9, gb, gc, Av, Aw, Ax, Ay, ku, sL, sM int32
	var kv, kw, sN, kx, sO, Az, AA, sP, bx, ky, sQ, sR, sS, kz, da, dY int32
	var bs, dZ, cx, b1, sT, db, bt, gd, as, al, kA, sU, kB, sV, d0, sW int32
	var sX, sY, sZ, s0, s1, AB, s2, kC, kD, AC, ge, kE, s3, s4, gf, s5 int32
	var kF, AD, s6, AE, s7, AF, s8, s9, AG, AH, AI, ta, gg, kG, gh, tb int32
	var AJ, gi, AK, AL, tc, td, AM, AN, AO, te, tf, AP, AQ, AR, tg, th int32
	var AS, AT, AU, ti, tj, AV, AW, AX, AY, gj, gk, kH, tk, AZ, gl, A0 int32
	var A1, tl, tm, A2, A3, A4, tn, to, A5, A6, A7, tp, tq, A8, A9, Ba int32
	var tr, gm, kI, Bb, ts, tt, Bc, tu, Bd, kJ, tv, Be, Bf, Bg, tw, kK int32
	var kL, kM, bv, tx, gn, ty, gp, tz, Bh, gq, Bi, Bj, tA, Bk, Bl, Bm int32
	var tB, Bn, Bo, Bp, tC, Bq, Br, Bs, tD, gr, kN, Bt, tE, Bu, tF, Bv int32
	var tG, tH, Bw, Bx, By, tI, gs, gt, tJ, Bz, gu, BA, BB, tK, BC, BD int32
	var BE, tL, BF, BG, BH, tM, BI, BJ, BK, tN, gv, kO, BL, tO, BM, tP int32
	var BN, tQ, tR, BO, BP, BQ, tS, gw, gx, tT, tU, BR, gy, BS, BT, tV int32
	var tW, BU, BV, BW, tX, tY, BX, BY, BZ, tZ, t0, B0, B1, B2, t1, gz int32
	var kP, B3, t2, B4, t3, B5, kQ, t4, B6, B7, B8, t5, t6, t7, gA, t8 int32
	var t9, ua, gB, kR, ub, B9, gC, uc, ud, Ca, kS, ue, kT, dc, Cb, kU int32
	var Cc, Cd, ci, cy, Ce, Cf, uf, Cg, gD, ug, Ch, Ci, Cj, uh, ui, uj int32
	var kV, Ck, uk, gE, ul, um, Cl, kW, un, kX, dd, Cm, kY, Cn, uo, up int32
	var gF, uq, ur, us, gG, kZ, ut, Co, ao, at, ah, am, au, de, Cp, k0 int32
	var bO, gH, df, uu, uv, uw, gI, ux, Cq, Cr, Cs, dg, uy, uz, k1, Ct int32
	var k2, uA, k3, uB, Cu, Cv, Cw, Cx, k4, k5, k6, k7, k8, k9, la, lb int32
	var lc, ld, le, uC, uD, uE, uF, uG, uH, uI, uJ, uK, uL, uM, uN, uO int32
	var uP, uQ, d1, gJ, lf, lg, lh, li, Cy, uR, b2, uS, uT, lj, lk, uU int32
	var Cz, uV, ll, uW, uX, lm, uY, uZ, dh, u0, di, gK, gL, CA, CB, CC int32
	var CD, ln, u1, u2, lo, lp, u3, lq, u4, CE, CF, CG, d2, d3, lr, ls int32
	var lt, lu, CH, u5, b3, u6, u7, lv, lw, u8, CI, u9, lx, va, vb, ly int32
	var vc, vd, dj, ve, dk, gM, gN, CJ, CK, CL, CM, lz, vf, vg, lA, lB int32
	var vh, lC, vi, CN, CO, CP, cz, CQ, vj, lD, CR, CS, vk, vl, lE, d4 int32
	var CT, gO, CU, vm, CV, CW, vn, CX, CY, vo, CZ, C0, vp, C1, lF, vq int32
	var vr, C2, lG, lH, lI, vs, gP, lJ, d5, C3, gQ, C4, vt, C5, C6, vu int32
	var C7, C8, vv, C9, Da, vw, lK, lL, lM, dl, dm, dn, cA, vx, vy, lN int32
	var vz, vA, cB, cC, d6, d7, d8, d9, ea, gR, gS, gT, gU, gV, gW, gX int32
	var gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd int32
	var he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht int32
	var hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, eb int32
	var ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, cD, eq int32
	var er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG int32
	var eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW int32
	var eX, eY, eZ, e0, e1, Db, vB, ai, aj int32
	var vC, vD, vE, hJ, Dc, Dd, De, Df, Dg, Dh, Di, Dj, Dk, Dl, Dm, Dn int64
	_, _, _, _, _, _, _, _, _, _ = Ak, B9, Ca, Cb, Cc, Cl, Cm, Cn, Co, Cp
	ca = 0
	vF = m.G0
	bP = vF - 144
	m.G0 = bP
	cj = *(*int32)(unsafe.Add(a, uint32(l2)))
	do = *(*int32)(unsafe.Add(a, uint32(l3)))
	lO = *(*int32)(unsafe.Add(a, uint32(l12)))
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+12))
	if lP == ca {
		goto P
	}
	vG = int32(*(*uint16)(unsafe.Add(a, uint32(l12)+92)))
	vH = *(*int32)(unsafe.Add(a, uint32(lO)+16))
	vI = m.T0[lP].(func(*base.Module, int32, int32) int32)(m, vG, vH)
	a = m.M
	vJ = m.ExcPending
	if vJ != 0 {
		goto Q
	}
	if vI == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 133
	ai = bP
	aj = ca
a:
	m.G0 = ai + 144
	return aj
P:
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = l10
	*(*int32)(unsafe.Add(a, uint32(bP)+16)) = cj
	vK = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	switch vK - 129 {
	case 0, 1, 3:
		goto aY
	default:
		hK = l11
		hL = 0
		hM = do
		dp = ca
		hN = ca
	case 8:
		goto aZ
	}
R:
	lT = 0
	*(*uint16)(unsafe.Add(a, uint32(cj)+1)) = uint16(lT)
	if l13 != 0 {
		goto a0
	}
	lU = lT
a1:
	lV = -1
	ck = l0
	lW = l1
	lX = l2
	lY = l3
	lZ = l4
	ma = l5
	mb = l6
	mc = l7
	md = l8
	me = l9
	mf = hK
	hO = l12
	mg = l13
	cE = hL
	hP = hM
	e2 = bP
	hQ = l5 + 6
	mh = 1
	bQ = l5 + cj + 3
	mi = cj
	mj = cj
	mk = lV
	e3 = dp
	ml = lV
	mm = ca
	mn = ca
	hR = hN
	mo = base.B2i32(l13 == 0)
	hS = int32(uint32(dp) >> 8)
	mp = lU
	mq = l12 + 44
	hT = base.B2i32(dp == 65535)
a2:
	if base.B2i32(cE != 0)&hR != 0 {
		goto a3
	}
	mt = hQ
	e4 = bQ
a4:
	*(*int32)(unsafe.Add(a, uint32(e2)+140)) = hP
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(e2)+136)) = bA
	mu = 1
	mv = int32(uint32(ck)>>18) & mu
	vT = *(*int32)(unsafe.Add(a, uint32(hO)+12))
	dq = -1
	ab = ck
	l = lW
	B = lX
	F = lY
	g = lZ
	G = ma
	H = mb
	I = mc
	J = md
	K = me
	h = dq
	y = mf
	d = hO
	k = mg
	cF = e4
	i = hP
	b = e2
	mw = bA
	ap = bA
	az = dq
	e5 = bA
	dr = mt
	aA = bA
	L = dq
	S = mh
	j = ck
	C = e4
	p = bA
	T = bA
	t = mi
	n = ck & 524288
	z = int32(uint32(ck)>>3) & mu
	q = vT
	N = mj
	u = mk
	U = e3
	r = ml
	e6 = e4
	A = mm
	ac = bA
	af = dq
	ag = bA
	v = bA
	e7 = dq
	s = mn
	V = hR
	D = ck & 655360
	E = mo
	ad = mv
	ae = base.B2i32(mv == bA)
	w = bA
	W = hS
	O = mp
	P = mq
	X = hT
a5:
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	bw = by & -65536
	if k == 0 {
		c = cF
		e = dr
		Y = e6
		goto S
	}
	vU = *(*int32)(unsafe.Add(a, uint32(d)+20))
	vV = *(*int32)(unsafe.Add(a, uint32(d)+40))
	mx = vU + vV
	if uint32(mx-100) < uint32(cF) {
		goto a6
	}
	if uint32(cF) < uint32(e6) {
		goto a7
	}
	e8 = cF
a8:
	if uint32(by) < 2150891520 {
		goto T
	}
	if 2151612417 <= uint32(bw) {
		goto T
	}
	c = e8
	e = dr
	Y = e8
S:
	av = by & 65535
	mB = 1
	if w != 0 {
		goto a9
	}
	mC = mB
ba:
	if e5 != 0 {
		goto bb
	}
	mD = e7
bc:
	mE = base.B2i32(uint32(by) < 2150891520) | base.B2i32(2151612416 < uint32(bw))
	if mE != 0 {
		goto bd
	}
	Z = e7
be:
	if mE != 0 {
		goto bf
	}
	f = mw
bg:
	Q = 0
	mF = 65536
	hV = 2
	mG = 139
	hW = 1
	switch int32(uint32(by)>>16) - 32768 {
	case 0, 1, 25:
		goto bh
	case 2:
		goto bi
	case 3:
		goto bj
	case 4, 33:
		goto bk
	case 5:
		goto bl
	case 6:
		goto bm
	case 7:
		goto bn
	case 8:
		goto bo
	case 9:
		goto bp
	case 10, 14:
		goto bq
	case 11, 12:
		goto br
	default:
	case 15:
		ka = Q
		kb = Q
		kc = Q
		ch = p
		kd = mG
		ke = Q
		kf = hW
		kg = E
		goto x
	case 16:
		goto bs
	case 17, 19, 20:
		goto bt
	case 18:
		goto bu
	case 21:
		goto bv
	case 22:
		goto bw
	case 23:
		goto bx
	case 24:
		goto by
	case 26:
		goto bz
	case 27:
		goto bA
	case 32:
		goto bB
	case 34:
		goto bC
	case 35:
		goto bD
	case 36:
		goto bE
	case 37:
		goto bF
	case 38:
		goto bG
	case 39:
		goto bH
	case 40:
		goto bI
	case 41, 45:
		goto y
	case 42:
		goto bJ
	case 43, 44:
		goto U
	case 46, 48:
		goto bK
	case 47, 49:
		goto bL
	case 50:
		goto bM
	case 51:
		goto bN
	case 52, 53, 54:
		aq = L
		ar = T
		R = af
		ax = Q
		x = mF
		ak = Q
		aa = ag
		cQ = Q
		iX = Q
		dA = hW
		iY = hV
		goto z
	case 55, 56, 57:
		goto bO
	case 58, 59, 60:
		goto bP
	case 61, 62, 63:
		goto bQ
	}
	if 0 <= by {
		cf = by
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 189
	ai = b
	aj = 0
	goto a
Q:
	return 0
aZ:
	lR = int32(*(*uint16)(unsafe.Add(a, uint32(cj)+3)))
	vN = int32(*(*uint16)(unsafe.Add(a, uint32(l12)+94)))
	*(*uint16)(unsafe.Add(a, uint32(bP)+26)) = uint16(vN)
	*(*int32)(unsafe.Add(a, uint32(bP)+20)) = l11
	lS = 8
	vO = lR<<(uint(lS)%32) | int32(uint32(lR)>>(uint(lS)%32))
	*(*uint16)(unsafe.Add(a, uint32(bP)+24)) = uint16(vO)
	hK = bP + 20
	hL = 0
	hM = do
	dp = ca
	hN = ca
	goto R
aY:
	lQ = 4
	vL = int32(*(*uint16)(unsafe.Add(a, uint32(do-lQ))))
	vM = *(*int32)(unsafe.Add(a, uint32(do)))
	hK = l11
	hL = vL
	hM = do + lQ
	dp = vM
	hN = 1
	goto R
a0:
	lU = bP + 136
	goto a1
a3:
	mr = 0
	if base.B2i32(hT == mr)&base.B2i32(cE != e3) == mr {
		goto bR
	}
	*(*uint8)(unsafe.Add(a, uint32(bQ)+2)) = uint8(e3)
	*(*uint8)(unsafe.Add(a, uint32(bQ)+1)) = uint8(hS)
	vR = 126
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(vR)
	vS = int32(uint32(cE) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bQ)+3)) = uint8(vS)
	hU = 5
	ms = 4
bS:
	*(*uint8)(unsafe.Add(a, uint32(ms+bQ))) = uint8(cE)
	mt = hU + hQ
	e4 = hU + bQ
	goto a4
bR:
	vP = 125
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(vP)
	vQ = int32(uint32(cE) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bQ)+1)) = uint8(vQ)
	hU = 3
	ms = 2
	goto bS
a6:
	if uint32(cF) < uint32(mx) {
		goto bT
	}
	my = 152
bU:
	*(*int32)(unsafe.Add(a, uint32(g))) = my
	ai = b
	aj = 0
	goto a
bT:
	my = 186
	goto bU
a7:
	e8 = e6
	goto a8
T:
	mz = e8 - C
	if uint32(2147483627-dr) < uint32(mz) {
		goto bV
	}
	mA = mz + dr
	if uint32(mA) < 65537 {
		c = C
		e = mA
		Y = C
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 120
	ai = b
	aj = 0
	goto a
bV:
	*(*int32)(unsafe.Add(a, uint32(g))) = 120
	ai = b
	aj = 0
	goto a
a9:
	mC = e7
	goto ba
bb:
	mD = mC
	goto bc
bd:
	Z = mD
	goto be
bf:
	f = c
	goto bg
l:
	Db = *(*int32)(unsafe.Add(a, uint32(cD)+140))
	vB = Db + 4
	*(*int32)(unsafe.Add(a, uint32(cD)+140)) = vB
	ab = eb
	l = ec
	B = ed
	F = ee
	g = ef
	G = eg
	H = eh
	I = ei
	J = ej
	K = ek
	h = el
	y = em
	d = en
	k = eo
	cF = ep
	i = vB
	b = cD
	mw = eq
	ap = er
	az = es
	e5 = et
	dr = eu
	aA = ev
	L = ew
	S = ex
	j = ey
	C = ez
	p = eA
	T = eB
	t = eC
	n = eD
	z = eE
	q = eF
	N = eG
	u = eH
	U = eI
	r = eJ
	e6 = eK
	A = eL
	ac = eM
	af = eN
	ag = eO
	v = eP
	e7 = eQ
	s = eR
	V = eS
	D = eT
	E = eU
	ad = eV
	ae = eW
	w = eX
	W = eY
	O = eZ
	P = e0
	X = e1
	goto a5
p:
	eb = gR
	ec = gS
	ed = gT
	ee = gU
	ef = gV
	eg = gW
	eh = gX
	ei = gY
	ej = gZ
	ek = g0
	el = g1
	em = g2
	en = g3
	eo = g4
	ep = g5
	cD = g6
	eq = g7
	er = g9
	es = hI
	et = g8
	eu = ha
	ev = hc
	ew = hb
	ex = hd
	ey = he
	ez = hf
	eA = hg
	eB = hh
	eC = hi
	eD = hj
	eE = hk
	eF = hl
	eG = hm
	eH = hn
	eI = ho
	eJ = hp
	eK = hq
	eL = hr
	eM = hs
	eN = ht
	eO = hu
	eP = hv
	eQ = hw
	eR = hx
	eS = hy
	eT = hz
	eU = hA
	eV = hB
	eW = hC
	eX = hD
	eY = hE
	eZ = hF
	e0 = hG
	e1 = hH
	goto l
m:
	gR = ab
	gS = l
	gT = B
	gU = F
	gV = g
	gW = G
	gX = H
	gY = I
	gZ = J
	g0 = K
	g1 = h
	g2 = y
	g3 = d
	g4 = k
	g5 = d6
	g6 = b
	g7 = f
	g8 = d7
	g9 = ap
	ha = d8
	hb = L
	hc = aA
	hd = S
	he = j
	hf = C
	hg = d9
	hh = T
	hi = t
	hj = n
	hk = z
	hl = q
	hm = N
	hn = u
	ho = U
	hp = r
	hq = Y
	hr = A
	hs = ac
	ht = af
	hu = ag
	hv = ea
	hw = Z
	hx = s
	hy = V
	hz = D
	hA = E
	hB = ad
	hC = ae
	hD = w
	hE = W
	hF = O
	hG = P
	hH = X
	hI = az
	goto p
g:
	d6 = cB
	d7 = Q
	d8 = cC
	d9 = p
	ea = v
	goto m
V:
	gR = ab
	gS = l
	gT = B
	gU = F
	gV = g
	gW = G
	gX = H
	gY = I
	gZ = J
	g0 = K
	g1 = lN
	g2 = y
	g3 = d
	g4 = k
	g5 = vx
	g6 = b
	g7 = f
	g8 = vy
	g9 = ap
	ha = e
	hb = lN
	hc = aA
	hd = S
	he = j
	hf = C
	hg = vz
	hh = ap
	hi = t
	hj = n
	hk = z
	hl = q
	hm = N
	hn = u
	ho = U
	hp = r
	hq = Y
	hr = A
	hs = vA
	ht = af
	hu = ag
	hv = v
	hw = Z
	hx = s
	hy = V
	hz = D
	hA = E
	hB = ad
	hC = ae
	hD = w
	hE = W
	hF = O
	hG = P
	hH = X
	hI = az
	goto p
i:
	gR = ab
	gS = l
	gT = B
	gU = F
	gV = g
	gW = G
	gX = H
	gY = I
	gZ = J
	g0 = K
	g1 = cA
	g2 = y
	g3 = d
	g4 = k
	g5 = dl
	g6 = b
	g7 = f
	g8 = dm
	g9 = ap
	ha = dn
	hb = cA
	hc = aA
	hd = S
	he = j
	hf = C
	hg = p
	hh = ap
	hi = t
	hj = n
	hk = z
	hl = q
	hm = N
	hn = u
	ho = U
	hp = r
	hq = Y
	hr = A
	hs = ac
	ht = az
	hu = aA
	hv = v
	hw = Z
	hx = s
	hy = V
	hz = D
	hA = E
	hB = ad
	hC = ae
	hD = w
	hE = W
	hF = O
	hG = P
	hH = X
	hI = az
	goto p
B:
	dl = lK
	dm = 1
	dn = lL
	cA = lM
	goto i
C:
	if lG == base.B2i32(bw == -2146566144) {
		goto bW
	}
	vs = 111
bX:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(vs)
	if k == 0 {
		goto bY
	}
bZ:
	dl = c + 33
	dm = 1
	dn = lH
	cA = lI
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cz + 1
	CQ = 0
	*(*uint8)(unsafe.Add(a, uint32(cz))) = uint8(CQ)
	vj = base.B2i32(bw == -2146566144)
	if am != 0 {
		goto b0
	}
	lD = vj
b1:
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(lD)
	CR = 112
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(CR)
	if 0 < at {
		goto b2
	}
	C1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	lF = C1
b3:
	vq = lF - f
	vr = 8
	C2 = vq<<(uint(vr)%32) | int32(uint32(vq&65280)>>(uint(vr)%32))
	*(*uint16)(unsafe.Add(a, uint32(f)+1)) = uint16(C2)
	lK = lF
	lL = df
	lM = gI
	goto B
W:
	d1 = 256
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	lf = 0
	lg = *(*int32)(unsafe.Add(a, _consts[0]))
	if lg <= lf {
		lo = d1
		lp = lf
		goto X
	}
	lh = lf
	li = 9769648
b4:
	Cy = *(*int32)(unsafe.Add(a, uint32(li)))
	if d1 <= Cy {
		b2 = lh
		goto b5
	}
	uR = lh + 1
	if lg != uR {
		lh = uR
		li = li + 4
		goto b4
	}
	b2 = lg
b5:
	uS = gJ + b2
	if b2 <= 0 {
		u3 = d1
		lq = b2
		u4 = uS
		goto b6
	}
	uT = b2 & 3
	if uT == 0 {
		goto b7
	}
	lj = d1
	lk = b2
	uU = uT
b8:
	Cz = lj&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(gJ+lk))) = uint8(Cz)
	uV = 1
	ll = lk - uV
	uW = int32(uint32(lj) >> 6)
	uX = uU - uV
	if uX != 0 {
		lj = uW
		lk = ll
		uU = uX
		goto b8
	}
	lm = uW
	uY = ll
	uZ = gJ + ll
b9:
	if uint32(b2) < 4 {
		lo = lm
		lp = b2
		goto X
	}
	dh = lm
	u0 = uY + 4
	di = uZ
ca:
	gK = 63
	gL = 128
	CA = dh&gK | gL
	*(*uint8)(unsafe.Add(a, uint32(di))) = uint8(CA)
	CB = int32(uint32(dh)>>6)&gK | gL
	*(*uint8)(unsafe.Add(a, uint32(di-1))) = uint8(CB)
	CC = int32(uint32(dh)>>12)&gK | gL
	*(*uint8)(unsafe.Add(a, uint32(di-2))) = uint8(CC)
	CD = int32(uint32(dh)>>18)&gK | gL
	*(*uint8)(unsafe.Add(a, uint32(di-3))) = uint8(CD)
	ln = 4
	u1 = int32(uint32(dh) >> 24)
	u2 = u0 - ln
	if ln < u2 {
		dh = u1
		u0 = u2
		di = di - ln
		goto ca
	}
	lo = u1
	lp = b2
X:
	u3 = lo
	lq = lp
	u4 = gJ
b6:
	CE = *(*int32)(unsafe.Add(a, uint32(lq<<2)+uint32(_consts[1])))
	CF = CE | u3
	*(*uint8)(unsafe.Add(a, uint32(u4))) = uint8(CF)
	CG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d2 = lq + 1 + CG
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d2
	d3 = 1114111
	lr = 0
	ls = *(*int32)(unsafe.Add(a, _consts[0]))
	if ls <= lr {
		lA = d3
		lB = lr
		goto Y
	}
	lt = lr
	lu = 9769648
cb:
	CH = *(*int32)(unsafe.Add(a, uint32(lu)))
	if d3 <= CH {
		b3 = lt
		goto cc
	}
	u5 = lt + 1
	if ls != u5 {
		lt = u5
		lu = lu + 4
		goto cb
	}
	b3 = ls
cc:
	u6 = d2 + b3
	if b3 <= 0 {
		vh = d3
		lC = b3
		vi = u6
		goto cd
	}
	u7 = b3 & 3
	if u7 == 0 {
		goto ce
	}
	lv = d3
	lw = b3
	u8 = u7
cf:
	CI = lv&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(d2+lw))) = uint8(CI)
	u9 = 1
	lx = lw - u9
	va = int32(uint32(lv) >> 6)
	vb = u8 - u9
	if vb != 0 {
		lv = va
		lw = lx
		u8 = vb
		goto cf
	}
	ly = va
	vc = lx
	vd = d2 + lx
cg:
	if uint32(b3) < 4 {
		lA = ly
		lB = b3
		goto Y
	}
	dj = ly
	ve = vc + 4
	dk = vd
ch:
	gM = 63
	gN = 128
	CJ = dj&gM | gN
	*(*uint8)(unsafe.Add(a, uint32(dk))) = uint8(CJ)
	CK = int32(uint32(dj)>>6)&gM | gN
	*(*uint8)(unsafe.Add(a, uint32(dk-1))) = uint8(CK)
	CL = int32(uint32(dj)>>12)&gM | gN
	*(*uint8)(unsafe.Add(a, uint32(dk-2))) = uint8(CL)
	CM = int32(uint32(dj)>>18)&gM | gN
	*(*uint8)(unsafe.Add(a, uint32(dk-3))) = uint8(CM)
	lz = 4
	vf = int32(uint32(dj) >> 24)
	vg = ve - lz
	if lz < vg {
		dj = vf
		ve = vg
		dk = dk - lz
		goto ch
	}
	lA = vf
	lB = b3
Y:
	vh = lA
	lC = lB
	vi = d2
cd:
	CN = *(*int32)(unsafe.Add(a, uint32(lC<<2)+uint32(_consts[1])))
	CO = CN | vh
	*(*uint8)(unsafe.Add(a, uint32(vi))) = uint8(CO)
	CP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cz = lC + 1 + CP
	goto j
Z:
	eb = ab
	ec = l
	ed = B
	ee = F
	ef = g
	eg = G
	eh = H
	ei = I
	ej = J
	ek = K
	el = uE
	em = y
	en = d
	eo = k
	ep = uF
	cD = b
	eq = f
	er = uG
	es = uH
	et = uI
	eu = e
	ev = uJ
	ew = uK
	ex = S
	ey = uL
	ez = C
	eA = uM
	eB = uN
	eC = t
	eD = n
	eE = uO
	eF = q
	eG = N
	eH = u
	eI = U
	eJ = r
	eK = Y
	eL = A
	eM = uP
	eN = az
	eO = aA
	eP = uQ
	eQ = Z
	eR = s
	eS = V
	eT = D
	eU = E
	eV = ad
	eW = ae
	eX = w
	eY = W
	eZ = O
	e0 = P
	e1 = X
	goto l
aa:
	if cw&8 != 0 {
		goto ci
	}
	uy = 29
cj:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(uy)
	uz = c + 1
	if dg != 0 {
		goto ck
	}
cl:
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	switch k1 - 10 {
	case 0, 3:
		goto cm
	default:
	}
cn:
	k2 = dg + uz
	uA = base.B2i32(b9 == 0) | base.B2i32(dg == 1)
	if h == -1 {
		goto co
	}
	if uA == 0 {
		goto cp
	}
	Cw = *(*int32)(unsafe.Add(a, uint32(d)+160))
	Cx = int32(*(*uint8)(unsafe.Add(a, uint32(k2-1))))
	k4 = Cw | b9
	k5 = Cx
	k6 = h
	k7 = ap
	k8 = h
ab:
	k9 = k8
	la = ap
	lb = k4
	lc = k5
	ld = k6
	le = k7
ac:
	if c7 != 0 {
		goto cq
	}
	uC = 0
cr:
	if c7 != 0 {
		goto cs
	}
	uD = cw & -9
ct:
	uE = k9
	uF = k2
	uG = la
	uH = lb
	uI = 1
	uJ = lc
	uK = ld
	uL = uD
	uM = p
	uN = le
	uO = uC
	uP = ac
	uQ = v
	goto Z
cu:
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(bZ)
	dg = 1
	goto aa
e:
	hJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hJ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hJ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hJ
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hJ
	sP = 4
	bx = c + sP
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bx
	ky = i + sP
	sQ = *(*int32)(unsafe.Add(a, uint32(ky)))
	if sQ == -2146631680 {
		goto cv
	}
	if j&524288 != 0 {
		goto cw
	}
	kz = -1
cx:
	da = j & -9
	dY = 0
	bs = ky
	dZ = bx
	cx = i
	b1 = sQ
	sT = dY
	db = dY
	bt = dY
	gd = e
	as = dY
	al = dY
cy:
	if b1 != -2147155968 {
		goto cz
	}
	Cd = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	ci = Cd
	cy = cx + 8
cA:
	switch ci - 10 {
	case 0, 3:
		goto cB
	default:
	}
cC:
	Cf = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	if Cf|65536 == -2145452032 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = ci
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = ci
	Cj = Fn612(m, b+96, b+92, j, l, d, ci, ci)
	a = m.M
	ao = cy
	at = Cj + db
	ah = bt
	am = as
	au = al
b:
	de = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Cp = base.B2i32(uint32(de) <= uint32(bx))
	if uint32(de) <= uint32(bx) {
		goto cE
	}
	k0 = 1
cF:
	if k == 0 {
		bO = de
		gH = k0
		df = gd
		goto ad
	}
	if uint32(de) <= uint32(bx) {
		bO = de
		gH = k0
		df = gd
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bx
	bO = bx
	gH = 1
	df = de - bx + gd
ad:
	uu = ao + 4
	uv = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if uv != -2146631680 {
		bs = uu
		dZ = bO
		cx = ao
		b1 = uv
		sT = gH
		db = at
		bt = ah
		gd = df
		as = am
		al = au
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = uu
	uw = -2
	if uint32(uw) <= uint32(h) {
		goto cG
	}
	gI = h
cH:
	if gH == 0 {
		lG = ah
		lH = df
		lI = gI
		goto C
	}
	ux = j & 131072
	if ux != 0 {
		goto ae
	}
	if am != 0 {
		goto ae
	}
	if ah != 0 {
		lG = ah
		lH = df
		lI = gI
		goto C
	}
ae:
	if au == 0 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bO + 1
	Cr = 2
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(Cr)
	if n != 0 {
		goto W
	}
	Cs = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cz = Cs
	goto j
n:
	if n == 0 {
		goto cu
	}
	ga = b + 68
	km = 0
	kn = *(*int32)(unsafe.Add(a, _consts[0]))
	if kn <= km {
		kv = bZ
		kw = km
		goto af
	}
	ko = km
	kp = 9769648
cJ:
	At = *(*int32)(unsafe.Add(a, uint32(kp)))
	if bZ <= At {
		b0 = ko
		goto cK
	}
	sB = ko + 1
	if kn != sB {
		ko = sB
		kp = kp + 4
		goto cJ
	}
	b0 = kn
cK:
	sC = ga + b0
	if b0 <= 0 {
		sN = bZ
		kx = b0
		sO = sC
		goto cL
	}
	sD = b0 & 3
	if sD == 0 {
		goto cM
	}
	kq = bZ
	kr = b0
	sE = sD
cN:
	Au = kq&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(ga+kr))) = uint8(Au)
	sF = 1
	ks = kr - sF
	sG = int32(uint32(kq) >> 6)
	sH = sE - sF
	if sH != 0 {
		kq = sG
		kr = ks
		sE = sH
		goto cN
	}
	kt = sG
	sI = ks
	sJ = ga + ks
cO:
	if uint32(b0) < 4 {
		kv = kt
		kw = b0
		goto af
	}
	c8 = kt
	sK = sI + 4
	c9 = sJ
cP:
	gb = 63
	gc = 128
	Av = c8&gb | gc
	*(*uint8)(unsafe.Add(a, uint32(c9))) = uint8(Av)
	Aw = int32(uint32(c8)>>6)&gb | gc
	*(*uint8)(unsafe.Add(a, uint32(c9-1))) = uint8(Aw)
	Ax = int32(uint32(c8)>>12)&gb | gc
	*(*uint8)(unsafe.Add(a, uint32(c9-2))) = uint8(Ax)
	Ay = int32(uint32(c8)>>18)&gb | gc
	*(*uint8)(unsafe.Add(a, uint32(c9-3))) = uint8(Ay)
	ku = 4
	sL = int32(uint32(c8) >> 24)
	sM = sK - ku
	if ku < sM {
		c8 = sL
		sK = sM
		c9 = c9 - ku
		goto cP
	}
	kv = sL
	kw = b0
af:
	sN = kv
	kx = kw
	sO = ga
cL:
	Az = *(*int32)(unsafe.Add(a, uint32(kx<<2)+uint32(_consts[1])))
	AA = Az | sN
	*(*uint8)(unsafe.Add(a, uint32(sO))) = uint8(AA)
	dg = kx + 1
	goto aa
ag:
	if aw == kl {
		goto e
	}
	if e9 != kl {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i + 12
	sz = j & 8
	if sz != 0 {
		goto cQ
	}
	sA = 1
cR:
	bZ = aw
	c7 = int32(uint32(sz) >> 3)
	cw = j | 8
	b9 = sA
	goto n
D:
	Ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	As = int32(*(*uint8)(unsafe.Add(a, uint32(Ar+aw))))
	kl = As
	goto ag
ah:
	*(*uint8)(unsafe.Add(a, uint32(sw))) = uint8(sx)
	Aq = 0
	*(*uint8)(unsafe.Add(a, uint32(kk))) = uint8(Aq)
	d6 = kk + 1
	d7 = Q
	d8 = sy
	d9 = p
	ea = v
	goto m
cS:
	Ap = *(*int32)(unsafe.Add(a, uint32(b)+132))
	sw = Ap
	kk = iu
	sx = iv
	sy = iw
	goto ah
ai:
	An = *(*int32)(unsafe.Add(a, uint32(b)+136))
	sv = An - 6
	if uint32(2147483627-e) < uint32(sv) {
		goto cT
	}
	Ao = 3
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(Ao)
	*(*int32)(unsafe.Add(a, uint32(c)+1)) = 7930624
	d6 = c + 6
	d7 = su
	d8 = sv + e
	d9 = ch
	ea = cv
	goto m
q:
	ai = b
	aj = 0
	goto a
x:
	z0 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+92)))
	z1 = z0 + 1
	*(*uint16)(unsafe.Add(a, uint32(d)+92)) = uint16(z1)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(kd)
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	z2 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = z2 + 4
	z3 = *(*int32)(unsafe.Add(a, uint32(d)+160))
	cv = Fn601(m, j, l, b+132, b+140, g, kb, b+84, b+76, b+88, b+80, b+12, y, d, O)
	a = m.M
	z4 = m.ExcPending
	if z4 != 0 {
		goto Q
	}
	if cv == 0 {
		goto q
	}
	z5 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+92)))
	z6 = z5 - 1
	*(*uint16)(unsafe.Add(a, uint32(d)+92)) = uint16(z6)
	dW = ke & base.B2i32(0 < cv)
	if kc != 0 {
		goto cU
	}
	if kg == 0 {
		c5 = dW
		goto E
	}
	f8 = c
	sd = 1
cV:
	f9 = sd - 1
	z9 = int32(*(*uint8)(unsafe.Add(a, uint32(f8)+2)))
	Aa = int32(*(*uint8)(unsafe.Add(a, uint32(f8)+1)))
	se = z9 + (f8 + Aa<<8)
	Ab = int32(*(*uint8)(unsafe.Add(a, uint32(se))))
	if Ab != 121 {
		f8 = se
		sd = f9
		goto cV
	}
	Ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if Ac == 168 {
		goto cW
	}
	if 2 <= uint32(0-f9) {
		goto cX
	}
	if f9 == 0 {
		goto cY
	}
	c5 = base.B2i32(0 < cv)
E:
	if k == 0 {
		goto cZ
	}
	su = c5
	goto ai
aj:
	ka = Q
	kb = r6
	kc = r7
	ch = r8
	kd = r9
	ke = sa
	kf = sc
	kg = sb
	goto x
F:
	r6 = j5
	r7 = Q
	r8 = j6
	r9 = j7
	sa = j8
	sb = j9
	sc = 1
	goto aj
h:
	j5 = ct
	j6 = cu
	j7 = mG
	j8 = Q
	j9 = E
	goto F
G:
	if uint32(jZ&65535) <= uint32(j0) {
		goto c0
	}
	if bw == -2146238464 {
		goto c1
	}
	rU = -111
c2:
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(rU)
	j2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j2
	if k == j2 {
		goto c3
	}
c4:
	zW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	zX = zW + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(zX)
	r4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+28)))
	f7 = 8
	zY = r4<<(uint(f7)%32) | int32(uint32(r4)>>(uint(f7)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(zY)
	r5 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	zZ = r5<<(uint(f7)%32) | int32(uint32(r5)>>(uint(f7)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(zZ)
	ct = 5
	cu = cm
	goto h
ak:
	rO = 0
	ka = 1
	kb = Q
	kc = rM
	ch = p
	kd = rN
	ke = Q
	kf = rO
	kg = rO
	goto x
r:
	rL = 0
	r6 = Q
	r7 = f0
	r8 = p
	r9 = f1
	sa = Q
	sb = rL
	sc = rL
	goto aj
k:
	gR = ab
	gS = l
	gT = B
	gU = F
	gV = g
	gW = G
	gX = H
	gY = I
	gZ = J
	g0 = K
	g1 = cY
	g2 = y
	g3 = d
	g4 = k
	g5 = cZ
	g6 = b
	g7 = f
	g8 = c0
	g9 = ap
	ha = c1
	hb = c2
	hc = aA
	hd = S
	he = j
	hf = C
	hg = c3
	hh = T
	hi = t
	hj = n
	hk = z
	hl = q
	hm = N
	hn = u
	ho = U
	hp = r
	hq = Y
	hr = A
	hs = ac
	ht = af
	hu = ag
	hv = v
	hw = Z
	hx = s
	hy = V
	hz = D
	hA = E
	hB = ad
	hC = ae
	hD = c4
	hE = W
	hF = O
	hG = P
	hH = X
	hI = az
	goto p
c:
	zC = *(*int32)(unsafe.Add(a, uint32(ay)+160))
	*(*int32)(unsafe.Add(a, uint32(ay)+160)) = zC | iY
	eb = aB
	ec = aC
	ed = aD
	ee = aE
	ef = aF
	eg = aG
	eh = aH
	ei = aI
	ej = aJ
	ek = aK
	el = aL
	em = aM
	en = ay
	eo = aN
	ep = aO
	cD = aP
	eq = aQ
	er = aR
	es = aS
	et = aT
	eu = aU
	ev = aV
	ew = aW
	ex = aX
	ey = aY
	ez = aZ
	eA = a0
	eB = a1
	eC = a2
	eD = a3
	eE = a4
	eF = a5
	eG = a6
	eH = a7
	eI = a8
	eJ = a9
	eK = ba
	eL = bb
	eM = bc
	eN = bd
	eO = be
	eP = bf
	eQ = bg
	eR = bh
	eS = bi
	eT = bj
	eU = bk
	eV = bl
	eW = bm
	eX = bn
	eY = bo
	eZ = bp
	e0 = bq
	e1 = br
	goto l
al:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	switch rF - 29 {
	case 0, 1, 2, 3, 12, 25, 38, 51:
		goto c5
	default:
		b8 = b7
	case 64:
		goto c6
	case 81, 82:
		goto c7
	case 83:
		goto c8
	}
H:
	fY = cg - b8
	if fY <= 0 {
		aB = ab
		aC = l
		aD = B
		aE = F
		aF = g
		aG = G
		aH = H
		aI = I
		aJ = J
		aK = K
		aL = aq
		aM = y
		ay = d
		aN = k
		aO = cg
		aP = b
		aQ = fT
		aR = ar
		aS = fU
		aT = ax
		aU = fV
		aV = fW
		aW = L
		aX = S
		aY = j
		aZ = C
		a0 = p
		a1 = T
		a2 = t
		a3 = n
		a4 = z
		a5 = q
		a6 = N
		a7 = u
		a8 = U
		a9 = r
		ba = Y
		bb = A
		bc = ac
		bd = af
		be = ag
		bf = fX
		bg = Z
		bh = s
		bi = V
		bj = D
		bk = E
		bl = ad
		bm = ae
		bn = w
		bo = W
		bp = O
		bq = P
		br = X
		goto c
	}
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if 117 < uint32(rJ) {
		goto am
	}
	rK = int32(*(*uint8)(unsafe.Add(a, uint32(rJ)+uint32(_consts[2]))))
	if rK == 0 {
		goto am
	}
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(rK)
	aB = ab
	aC = l
	aD = B
	aE = F
	aF = g
	aG = G
	aH = H
	aI = I
	aJ = J
	aK = K
	aL = aq
	aM = y
	ay = d
	aN = k
	aO = cg
	aP = b
	aQ = fT
	aR = ar
	aS = fU
	aT = ax
	aU = fV
	aV = fW
	aW = L
	aX = S
	aY = j
	aZ = C
	a0 = p
	a1 = T
	a2 = t
	a3 = n
	a4 = z
	a5 = q
	a6 = N
	a7 = u
	a8 = U
	a9 = r
	ba = Y
	bb = A
	bc = ac
	bd = af
	be = ag
	bf = fX
	bg = Z
	bh = s
	bi = V
	bj = D
	bk = E
	bl = ad
	bm = ae
	bn = w
	bo = W
	bp = O
	bq = P
	br = X
	goto c
an:
	if k != 0 {
		cX = dR
		goto I
	}
	if bL < 0 {
		goto c9
	}
	if dR != 139 {
		cX = dR
		goto I
	}
	zj = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+2)))
	zk = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+1)))
	zl = int32(*(*uint8)(unsafe.Add(a, uint32(zj+(bC+zk<<8)))))
	if zl == 120 {
		cX = 139
		goto I
	}
	jV = 144
da:
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(jV)
	cX = jV
I:
	if cR != 0 {
		goto db
	}
	zq = bB + 122
	*(*uint8)(unsafe.Add(a, uint32(fS))) = uint8(zq)
	aB = ab
	aC = l
	aD = B
	aE = F
	aF = g
	aG = G
	aH = H
	aI = I
	aJ = J
	aK = K
	aL = aq
	aM = y
	ay = d
	aN = k
	aO = bN
	aP = b
	aQ = dN
	aR = ar
	aS = dO
	aT = ax
	aU = dP
	aV = dQ
	aW = L
	aX = S
	aY = j
	aZ = C
	a0 = p
	a1 = T
	a2 = t
	a3 = n
	a4 = z
	a5 = q
	a6 = N
	a7 = u
	a8 = U
	a9 = r
	ba = Y
	bb = A
	bc = ac
	bd = af
	be = ag
	bf = bL
	bg = Z
	bh = s
	bi = V
	bj = D
	bk = E
	bl = ad
	bm = ae
	bn = w
	bo = W
	bp = O
	bq = P
	br = X
	goto c
d:
	if iZ != 0 {
		aB = ab
		aC = l
		aD = B
		aE = F
		aF = g
		aG = G
		aH = H
		aI = I
		aJ = J
		aK = K
		aL = aq
		aM = y
		ay = d
		aN = k
		aO = bD
		aP = b
		aQ = bE
		aR = ar
		aS = bF
		aT = ax
		aU = bG
		aV = bH
		aW = L
		aX = S
		aY = j
		aZ = C
		a0 = p
		a1 = T
		a2 = t
		a3 = n
		a4 = z
		a5 = q
		a6 = N
		a7 = u
		a8 = U
		a9 = r
		ba = Y
		bb = A
		bc = ac
		bd = af
		be = ag
		bf = bI
		bg = Z
		bh = s
		bi = V
		bj = D
		bk = E
		bl = ad
		bm = ae
		bn = w
		bo = W
		bp = O
		bq = P
		br = X
		goto c
	}
	cg = bD
	fT = bE
	fU = bF
	fV = bG
	fW = bH
	fX = bI
	goto al
ao:
	rx = 0
	fS = bN - 3
	zg = int32(*(*uint8)(unsafe.Add(a, uint32(bN-1))))
	zh = int32(*(*uint8)(unsafe.Add(a, uint32(bN-2))))
	ry = zg | zh<<8
	bC = fS - ry
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if base.B2i32(cR == rx)|base.B2i32(jU != 133) == rx {
		goto dc
	}
	if 1 < uint32((jU+123)&255) {
		dR = jU
		goto an
	}
	zi = bB + 122
	*(*uint8)(unsafe.Add(a, uint32(fS))) = uint8(zi)
	bD = bN
	bE = dN
	bF = dO
	bG = dP
	bH = dQ
	bI = bL
	goto d
ap:
	bN = rr
	dN = rw
	dO = rs
	jT = rt
	dP = ru
	dQ = rv
	goto ao
bh:
	if Z < 0 {
		goto dd
	}
	fL = S
de:
	if k == 0 {
		goto df
	}
	ra = *(*int32)(unsafe.Add(a, uint32(i)))
	if ra&-65536 == -2147418112 {
		goto dg
	}
	rb = r
	rc = u
	rd = A
	re = s
dh:
	za = 121
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(za)
	rf = c - N
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(rf)
	zb = int32(uint32(rf) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(zb)
	*(*int32)(unsafe.Add(a, uint32(H))) = re
	*(*int32)(unsafe.Add(a, uint32(I))) = rb
	*(*int32)(unsafe.Add(a, uint32(J))) = rd
	*(*int32)(unsafe.Add(a, uint32(F))) = i
	*(*int32)(unsafe.Add(a, uint32(B))) = c + 3
	*(*int32)(unsafe.Add(a, uint32(K))) = rc
	if k == 0 {
		ai = b
		aj = fL
		goto a
	}
	rg = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(e) <= uint32(2147483627-rg) {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 120
	ai = b
	aj = 0
	goto a
aq:
	*(*int32)(unsafe.Add(a, uint32(g))) = 120
	goto q
A:
	fK = 1
	if D == 0 {
		bZ = cf
		c7 = fK
		cw = j
		b9 = z
		goto n
	}
	if j&8 == 0 {
		bZ = cf
		c7 = fK
		cw = j
		b9 = z
		goto n
	}
	qX = base.I32_div_s(cf, int32(128))
	qY = 1
	y1 = int32(*(*uint16)(unsafe.Add(a, uint32(qX<<(uint(qY)%32))+uint32(_consts[3]))))
	y2 = int32(*(*uint16)(unsafe.Add(a, uint32(y1<<8+9813936+(cf-qX<<7)<<(uint(qY)%32)))))
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(y2*12)+uint32(_consts[4]))))
	if jN == 0 {
		bZ = cf
		c7 = fK
		cw = j
		b9 = z
		goto n
	}
	if l&128 != 0 {
		goto dj
	}
dk:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(jN)
	y4 = 2576
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(y4)
	qZ = -2
	if uint32(qZ) <= uint32(h) {
		goto dl
	}
	q0 = h
dm:
	if h == -1 {
		goto dn
	}
	q1 = L
do:
	cY = q0
	cZ = c + 3
	c0 = 1
	c1 = e
	c2 = q1
	c3 = p
	c4 = w
	goto k
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i + 4
	y0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cf = y0
	goto A
by:
	qO = -2
	if uint32(qO) <= uint32(h) {
		goto dp
	}
	qP = h
dq:
	jM = base.B2i32(uint32(av-6) < 17)
	if uint32(av-6) < 17 {
		goto dr
	}
	fI = h
ds:
	if uint32(av-15) <= 1 {
		goto dt
	}
	yX = int32(*(*uint16)(unsafe.Add(a, uint32(d)+94)))
	if yX == 0 {
		goto J
	}
	if av != 3 {
		goto J
	}
	if l&64 != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 199
	ai = b
	aj = 0
	goto a
bo:
	qN = 8
	yV = by<<(uint(qN)%32) | int32(uint32(by&65280)>>(uint(qN)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(yV)
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = av
	j5 = 2
	j6 = p
	j7 = 137
	j8 = 1
	j9 = 0
	goto F
ar:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(jL)
	yT = 117
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(yT)
	yU = int32(uint32(jL) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(yU)
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = 1
	qK = -2
	if uint32(qK) <= uint32(h) {
		goto du
	}
	qL = h
dv:
	qM = 0
	vx = c + 3
	vy = qM
	lN = qL
	vz = qJ
	vA = qM
	goto V
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i + 4
	qI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	yS = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if uint32(av) <= uint32(yS) {
		jL = av
		qJ = qI
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 115
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = qI
	ai = b
	aj = 0
	goto a
as:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(cs)
	qB = 8
	yP = int32(uint32(cs) >> (uint(qB) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(yP)
	if j&qB != 0 {
		goto dw
	}
	qC = 113
dx:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(qC)
	yQ = *(*int32)(unsafe.Add(a, uint32(d)+136))
	qD = 1
	if 32 <= uint32(cs) {
		goto dy
	}
	qE = qD << (uint(cs) % 32)
dz:
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = yQ | qE
	qF = -2
	if uint32(qF) <= uint32(h) {
		goto dA
	}
	jJ = h
dB:
	if h == -1 {
		goto dC
	}
	jK = L
dD:
	qG = c + 3
	qH = 0
	yR = *(*int32)(unsafe.Add(a, uint32(d)+132))
	if uint32(cs) <= uint32(yR) {
		cY = jJ
		cZ = qG
		c0 = qH
		c1 = e
		c2 = jK
		c3 = jI
		c4 = w
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = cs
	cY = jJ
	cZ = qG
	c0 = qH
	c1 = e
	c2 = jK
	c3 = jI
	c4 = w
	goto k
bj:
	if uint32(av) <= 9 {
		goto dE
	}
	qy = i + 4
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = qy
	qz = qy
dF:
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	yO = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if uint32(av) <= uint32(yO) {
		cs = av
		jI = qA
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 115
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = qA
	ai = b
	aj = 0
	goto a
z:
	o0 = int32(uint32(by+2144010240) >> 16)
	if 10 < uint32(o0) {
		goto at
	}
	o1 = int32(1) << (uint(o0) % 32)
	if o1&585 != 0 {
		cR = mB
		iZ = Q
		bB = 0
		goto au
	}
	if o1&1170 == 0 {
		goto at
	}
	cR = 0
	iZ = 1
	bB = ae
au:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch bT - 29 {
	case 0, 1, 2, 3:
		goto dG
	default:
	case 81, 82, 83, 84, 85, 86, 87:
		goto dH
	case 88:
		goto dI
	case 98, 99, 100, 101, 102, 103, 104, 105, 106, 108, 110:
		goto dJ
	case 134:
		aB = ab
		aC = l
		aD = B
		aE = F
		aF = g
		aG = G
		aH = H
		aI = I
		aJ = J
		aK = K
		aL = aq
		aM = y
		ay = d
		aN = k
		aO = c
		aP = b
		aQ = f
		aR = ar
		aS = R
		aT = ax
		aU = e
		aV = aa
		aW = L
		aX = S
		aY = j
		aZ = C
		a0 = p
		a1 = T
		a2 = t
		a3 = n
		a4 = z
		a5 = q
		a6 = N
		a7 = u
		a8 = U
		a9 = r
		ba = Y
		bb = A
		bc = ac
		bd = af
		be = ag
		bf = v
		bg = Z
		bh = s
		bi = V
		bj = D
		bk = E
		bl = ad
		bm = ae
		bn = w
		bo = W
		bp = O
		bq = P
		br = X
		goto c
	}
	if 23 <= uint32(bT) {
		goto dK
	}
	qr = 1
	if base.B2i32(x == qr)&base.B2i32(ak == qr) != 0 {
		aB = ab
		aC = l
		aD = B
		aE = F
		aF = g
		aG = G
		aH = H
		aI = I
		aJ = J
		aK = K
		aL = aq
		aM = y
		ay = d
		aN = k
		aO = c
		aP = b
		aQ = f
		aR = ar
		aS = R
		aT = ax
		aU = e
		aV = aa
		aW = L
		aX = S
		aY = j
		aZ = C
		a0 = p
		a1 = T
		a2 = t
		a3 = n
		a4 = z
		a5 = q
		a6 = N
		a7 = u
		a8 = U
		a9 = r
		ba = Y
		bb = A
		bc = ac
		bd = af
		be = ag
		bf = v
		bg = Z
		bh = s
		bi = V
		bj = D
		bk = E
		bl = ad
		bm = ae
		bn = w
		bo = W
		bp = O
		bq = P
		br = X
		goto c
	}
	qs = 255
	qt = 52
	qu = 0
	if 1 < uint32((bT-15)&qs) {
		bz = qu
		cq = qs
		bW = R
		b6 = -1
		cr = qt
		bX = aa
		goto o
	}
	yz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	yA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	bz = qu
	cq = yz
	bW = R
	b6 = yA
	cr = qt
	bX = aa
o:
	if x == 0 {
		goto dL
	}
	ce = bB + cr
	if dA != 0 {
		goto dM
	}
	if ak == 1 {
		goto dN
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(ak)
	yI = int32(uint32(ak) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(yI)
	yJ = cr + 41
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(yJ)
	jG = f + 3
	if cQ != 0 {
		bu = jG
		goto f
	}
	if bz != 0 {
		goto dO
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(bT)
	if b6 < 0 {
		bY = f + 4
		goto av
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+5)) = uint8(cq)
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(b6)
	bY = f + 6
av:
	if x == 65536 {
		goto dP
	}
	jH = x - ak
	if jH == 1 {
		goto dQ
	}
	*(*uint8)(unsafe.Add(a, uint32(bY)+2)) = uint8(jH)
	yM = int32(uint32(jH) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bY)+1)) = uint8(yM)
	yN = ce + 39
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(yN)
	bu = bY + 3
f:
	if bz != 0 {
		goto dR
	}
	*(*uint8)(unsafe.Add(a, uint32(bu))) = uint8(bT)
	if b6 < 0 {
		goto dS
	}
	*(*uint8)(unsafe.Add(a, uint32(bu)+2)) = uint8(cq)
	*(*uint8)(unsafe.Add(a, uint32(bu)+1)) = uint8(b6)
	bD = bu + 3
	bE = f
	bF = bW
	bG = e
	bH = bX
	bI = v
	goto d
aw:
	aq = L
	ar = T
	R = af
	ax = oT
	x = oU
	ak = oZ
	aa = ag
	cQ = oV
	iX = oW
	dA = oX
	iY = oY
	goto z
dT:
	oT = oK
	oU = fu
	oV = oL
	oW = iV
	oX = 1
	oY = iW
	oZ = 0
	goto aw
ax:
	aq = h
	ar = ap
	R = az
	ax = oM
	x = oN
	ak = oO
	aa = aA
	cQ = oP
	iX = oQ
	dA = oR
	iY = oS
	goto z
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i + 8
	ft = 0
	dz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	iV = base.B2i32(dz != ft)
	oK = iV & base.B2i32(e5 != ft)
	fu = *(*int32)(unsafe.Add(a, uint32(i)+8))
	oL = base.B2i32(dz == fu)
	if dz == fu {
		goto dU
	}
	iW = 2
dV:
	if dz == 0 {
		goto dT
	}
	oM = oK
	oN = fu
	oO = dz
	oP = oL
	oQ = iV
	oR = ft
	oS = iW
	goto ax
bP:
	oT = Q
	oU = 1
	oV = Q
	oW = Q
	oX = hW
	oY = hV
	oZ = 0
	goto aw
bO:
	oI = 0
	oJ = 1
	oM = base.B2i32(e5 != oI)
	oN = mF
	oO = oJ
	oP = Q
	oQ = oJ
	oR = oI
	oS = hV
	goto ax
bn:
	iN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if k != 0 {
		goto dW
	}
	xP = 119
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(xP)
	xQ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	xR = *(*int32)(unsafe.Add(a, uint32(xQ)+4))
	iO = 8
	xS = int32(uint32(xR) >> (uint(iO) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(xS)
	xT = *(*int32)(unsafe.Add(a, uint32(b)+140))
	xU = *(*int32)(unsafe.Add(a, uint32(xT)+4))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(xU)
	xV = *(*int32)(unsafe.Add(a, uint32(b)+140))
	xW = *(*int32)(unsafe.Add(a, uint32(xV)+8))
	xX = int32(uint32(xW) >> (uint(iO) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(xX)
	iP = *(*int32)(unsafe.Add(a, uint32(b)+140))
	xY = *(*int32)(unsafe.Add(a, uint32(iP)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(xY)
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+16))
	xZ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ot = iQ + xZ
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(ot))))
	ou = 1
	ov = iQ + ou
	x0 = int32(uint32(ov) >> (uint(iO) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(x0)
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ov)
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(iR)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = iP + 16
	ow = c + 10
	ox = iN - ou
	if 2 <= uint32(ox) {
		goto dX
	}
	iU = ow
dY:
	oF = 0
	*(*uint8)(unsafe.Add(a, uint32(iU))) = uint8(oF)
	oG = iU + 1
	oH = oG - c
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(oH)
	x2 = int32(uint32(oH) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(x2)
	d6 = oG
	d7 = oF
	d8 = e
	d9 = iQ
	ea = v
	goto m
bm:
	xD = 118
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(xD)
	xE = *(*int32)(unsafe.Add(a, uint32(b)+140))
	xF = *(*int32)(unsafe.Add(a, uint32(xE)+4))
	os = 8
	xG = int32(uint32(xF) >> (uint(os) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(xG)
	xH = *(*int32)(unsafe.Add(a, uint32(b)+140))
	xI = *(*int32)(unsafe.Add(a, uint32(xH)+4))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(xI)
	xJ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	xK = *(*int32)(unsafe.Add(a, uint32(xJ)+8))
	xL = int32(uint32(xK) >> (uint(os) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(xL)
	iM = *(*int32)(unsafe.Add(a, uint32(b)+140))
	xM = *(*int32)(unsafe.Add(a, uint32(iM)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(xM)
	xN = *(*int32)(unsafe.Add(a, uint32(iM)+12))
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(xN)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = iM + 12
	xO = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	cB = c + xO
	cC = e
	goto g
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i + 8
	dv = *(*int32)(unsafe.Add(a, uint32(i)+8))
	xa = int32(*(*uint16)(unsafe.Add(a, uint32(d)+88)))
	if xa != 0 {
		goto dZ
	}
d0:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = dv
	*(*int32)(unsafe.Add(a, uint32(g))) = 115
	ai = b
	aj = 0
	goto a
K:
	j5 = Q
	j6 = p
	j7 = iE
	j8 = 1
	j9 = 0
	goto F
bz:
	iE = 135
	goto K
bC:
	iE = 134
	goto K
bi:
	iE = 133
	goto K
bI:
	n2 = 1
	w8 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+94)))
	w9 = w8 + n2
	*(*uint16)(unsafe.Add(a, uint32(d)+94)) = uint16(w9)
	f0 = n2
	f1 = 132
	goto r
bG:
	n1 = 1
	w6 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+94)))
	w7 = w6 + n1
	*(*uint16)(unsafe.Add(a, uint32(d)+94)) = uint16(w7)
	f0 = n1
	f1 = 130
	goto r
bF:
	n0 = 1
	w4 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+94)))
	w5 = w4 + n0
	*(*uint16)(unsafe.Add(a, uint32(d)+94)) = uint16(w5)
	f0 = n0
	f1 = 129
	goto r
bE:
	wY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if wY != -2145845248 {
		goto ay
	}
	wZ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 4294246398 < uint32(wZ+2143354879) {
		goto ay
	}
	w0 = 163
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(w0)
	w1 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = w1 + 4
	cB = c + 1
	cC = e
	goto g
bH:
	nY = 1
	wW = int32(*(*uint16)(unsafe.Add(a, uint32(d)+94)))
	wX = wW + nY
	*(*uint16)(unsafe.Add(a, uint32(d)+94)) = uint16(wX)
	rM = nY
	rN = 131
	goto ak
bD:
	nX = 1
	wU = int32(*(*uint16)(unsafe.Add(a, uint32(d)+94)))
	wV = wU + nX
	*(*uint16)(unsafe.Add(a, uint32(d)+94)) = uint16(wV)
	rM = nX
	rN = 127
	goto ak
bv:
	iD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	wQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if wQ != 0 {
		goto d1
	}
	if iD != 10 {
		du = 149
		goto s
	}
	wS = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if wS == 44 {
		goto d2
	}
	nW = -107
d3:
	du = nW
s:
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(du)
	wT = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = wT + 12
	ct = 1
	cu = p
	goto h
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i + 8
	nU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(i)+8))
	wM = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if uint32(wM) < uint32(dt) {
		goto d4
	}
	wN = *(*int32)(unsafe.Add(a, uint32(d)+132))
	if uint32(wN) < uint32(dt) {
		goto d5
	}
d6:
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(dt)
	wO = 145
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(wO)
	wP = int32(uint32(dt) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(wP)
	ct = 3
	cu = nU - 2
	goto h
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i + 4
	wK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	wL = 168
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(wL)
	ct = 1
	cu = wK
	goto h
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i + 8
	nH = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cm = *(*int32)(unsafe.Add(a, uint32(i)+8))
	fj = nH + cm
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	nI = int32(*(*uint16)(unsafe.Add(a, uint32(d)+88)))
	if nI == 0 {
		goto d7
	}
	wA = *(*int32)(unsafe.Add(a, uint32(d)+96))
	nK = nI
	cN = wA
	ix = 0
d8:
	wB = int32(*(*uint16)(unsafe.Add(a, uint32(cN+8))))
	if wB == b4 {
		goto d9
	}
	fk = nK
ea:
	iB = ix + 1
	if uint32(iB) < uint32(fk&65535) {
		nK = fk
		cN = cN + 12
		ix = iB
		goto d8
	}
	jZ = fk
	j0 = iB
	goto G
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i + 8
	fi = *(*int32)(unsafe.Add(a, uint32(i)+4))
	nF = 1
	nG = int32(uint32(fi)>>18) & nF
	wz = *(*int32)(unsafe.Add(a, uint32(i)+8))
	eb = fi
	ec = wz
	ed = B
	ee = F
	ef = g
	eg = G
	eh = H
	ei = I
	ej = J
	ek = K
	el = h
	em = y
	en = d
	eo = k
	ep = c
	cD = b
	eq = f
	er = ap
	es = az
	et = Q
	eu = e
	ev = aA
	ew = L
	ex = S
	ey = fi
	ez = C
	eA = p
	eB = T
	eC = t
	eD = n
	eE = int32(uint32(fi)>>3) & nF
	eF = q
	eG = N
	eH = u
	eI = U
	eJ = r
	eK = Y
	eL = A
	eM = ac
	eN = af
	eO = ag
	eP = v
	eQ = Z
	eR = s
	eS = V
	eT = D
	eU = E
	eV = nG
	eW = base.B2i32(nG == 0)
	eX = w
	eY = W
	eZ = O
	e0 = P
	e1 = X
	goto l
y:
	wp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(by+2144796672)>>14)&262140)+uint32(_consts[6])))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(wp)
	ni = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ni
	nj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	nk = nj + 4
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = nk
	nl = c + 2
	nm = *(*int32)(unsafe.Add(a, uint32(nj)+4))
	if nm <= 0 {
		goto eb
	}
	ie = nk
	nn = nm
	fe = nl
	ig = 0
	ih = e
ec:
	no = ie + 4
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = no
	cJ = *(*int32)(unsafe.Add(a, uint32(ie)+4))
	if n != 0 {
		goto ed
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(cJ)
	cM = 1
ee:
	if k != 0 {
		goto ef
	}
	if cM != 0 {
		goto eg
	}
eh:
	wy = *(*int32)(unsafe.Add(a, uint32(b)+140))
	iu = cM + fe
	iv = cM + ig
	iw = ih
	nD = wy
ei:
	nE = nn - 1
	if nE != 0 {
		ie = nD
		nn = nE
		fe = iu
		ig = iv
		ih = iw
		goto ec
	}
	goto cS
bL:
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = 1
	goto y
bN:
	wo = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = wo | 4096
	goto y
bM:
	wm = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = wm | 4096
	wn = 159
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(wn)
	cB = c + 1
	cC = e
	goto g
U:
	wl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(by+2144796672)>>14)&262140)+uint32(_consts[6])))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(wl)
	cB = c + 1
	cC = e
	goto g
bK:
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = 1
	goto U
bJ:
	nd = 1
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = nd
	if y == 0 {
		fd = c
		id = e
		goto az
	}
	ds = y
	cl = c
	fc = e
ej:
	wf = int32(*(*uint16)(unsafe.Add(a, uint32(ds)+6)))
	wg = int32(*(*uint16)(unsafe.Add(a, uint32(d)+94)))
	if uint32(wf) < uint32(wg) {
		fd = cl
		id = fc
		goto az
	}
	if k != 0 {
		goto ek
	}
	wh = 166
	*(*uint8)(unsafe.Add(a, uint32(cl))) = uint8(wh)
	wi = int32(*(*uint8)(unsafe.Add(a, uint32(ds)+5)))
	*(*uint8)(unsafe.Add(a, uint32(cl)+1)) = uint8(wi)
	wj = int32(*(*uint8)(unsafe.Add(a, uint32(ds)+4)))
	*(*uint8)(unsafe.Add(a, uint32(cl)+2)) = uint8(wj)
	ib = cl + 3
	ic = fc
el:
	ne = *(*int32)(unsafe.Add(a, uint32(ds)))
	if ne != 0 {
		ds = ne
		cl = ib
		fc = ic
		goto ej
	}
	fd = ib
	id = ic
az:
	wk = int32(*(*uint16)(unsafe.Add(a, uint32(d)+94)))
	if wk != 0 {
		goto em
	}
	nf = -92
en:
	*(*uint8)(unsafe.Add(a, uint32(fd))) = uint8(nf)
	ng = -2
	if uint32(ng) <= uint32(h) {
		goto eo
	}
	nh = h
ep:
	cY = nh
	cZ = fd + 1
	c0 = Q
	c1 = id
	c2 = L
	c3 = p
	c4 = nd
	goto k
bq:
	aw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aw < 0 {
		goto e
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if e9 == -2146631680 {
		goto eq
	}
	if bw != -2146828288 {
		goto e
	}
	if e9 < 0 {
		goto e
	}
	wa = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if wa != -2146631680 {
		goto e
	}
	wb = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(aw)>>6)&67108862)+uint32(_consts[3]))))
	wc = int32(*(*uint16)(unsafe.Add(a, uint32(wb<<8+9813936+aw&127<<1))))
	nc = wc * 12
	wd = int32(*(*uint8)(unsafe.Add(a, uint32(nc)+uint32(_consts[4]))))
	if wd != 0 {
		goto er
	}
	if D == 0 {
		goto D
	}
	if uint32(aw) < 128 {
		goto D
	}
	we = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[7])))
	kl = we + aw
	goto ag
br:
	if bw == -2146697216 {
		goto es
	}
	mP = -93
et:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(mP)
	mQ = -2
	if uint32(mQ) <= uint32(h) {
		goto eu
	}
	mR = h
ev:
	mS = 1
	vx = c + mS
	vy = mS
	lN = mR
	vz = p
	vA = ac
	goto V
bx:
	if j&32 != 0 {
		goto ew
	}
	mL = 12
ex:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(mL)
	mM = -2
	if uint32(mM) <= uint32(h) {
		goto ey
	}
	mN = h
ez:
	mO = 1
	dl = c + mO
	dm = mO
	dn = e
	cA = mN
	goto i
bw:
	if j&1024 != 0 {
		goto eA
	}
	mK = 25
eB:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(mK)
	cB = c + 1
	cC = e
	goto g
bp:
	if j&1024 == 0 {
		vX = 27
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(vX)
		cB = c + 1
		cC = e
		goto g
	}
	vW = 28
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(vW)
	mH = -2
	if uint32(mH) <= uint32(h) {
		goto eC
	}
	mI = h
eD:
	if h == -1 {
		goto eE
	}
	mJ = L
eF:
	cY = mI
	cZ = c + 1
	c0 = Q
	c1 = e
	c2 = mJ
	c3 = p
	c4 = w
	goto k
eC:
	mI = mH
	goto eD
eE:
	mJ = -2
	goto eF
eA:
	mK = 26
	goto eB
ew:
	mL = 13
	goto ex
ey:
	mN = mM
	goto ez
es:
	mP = 13
	goto et
eu:
	mR = mQ
	goto ev
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i + 8
	if bw == -2146828288 {
		cf = aw
		goto A
	}
	mT = -2
	if uint32(mT) <= uint32(h) {
		goto eG
	}
	hX = h
eH:
	mU = j & 8
	if D == 0 {
		goto t
	}
	if mU == 0 {
		goto t
	}
	vY = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(aw)>>6)&67108862)+uint32(_consts[3]))))
	vZ = int32(*(*uint16)(unsafe.Add(a, uint32(vY<<8+9813936+aw&127<<1))))
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(vZ*12)+uint32(_consts[4]))))
	if hY == 0 {
		goto t
	}
	if l&128 != 0 {
		goto eI
	}
eJ:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(hY)
	v1 = 2575
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(v1)
	lK = c + 3
	lL = e
	lM = hX
	goto B
eG:
	hX = mT
	goto eH
t:
	if mU != 0 {
		goto eK
	}
	mV = 31
eL:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(mV)
	mW = 1
	cG = c + mW
	if n == 0 {
		goto aA
	}
	if uint32(aw) < 128 {
		goto aA
	}
	hZ = 0
	h0 = *(*int32)(unsafe.Add(a, _consts[0]))
	if h0 <= hZ {
		h8 = aw
		h9 = hZ
		goto aB
	}
	h1 = hZ
	h2 = 9769648
eM:
	v2 = *(*int32)(unsafe.Add(a, uint32(h2)))
	if aw <= v2 {
		bR = h1
		goto eN
	}
	mX = h1 + 1
	if h0 != mX {
		h1 = mX
		h2 = h2 + 4
		goto eM
	}
	bR = h0
eN:
	mY = cG + bR
	if bR <= 0 {
		m9 = aw
		ia = bR
		na = mY
		goto eO
	}
	mZ = bR & 3
	if mZ == 0 {
		goto eP
	}
	h3 = aw
	h4 = bR
	m0 = mZ
eQ:
	v3 = h3&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(cG+h4))) = uint8(v3)
	m1 = 1
	h5 = h4 - m1
	m2 = int32(uint32(h3) >> 6)
	m3 = m0 - m1
	if m3 != 0 {
		h3 = m2
		h4 = h5
		m0 = m3
		goto eQ
	}
	h6 = m2
	m4 = h5
	m5 = cG + h5
eR:
	if uint32(bR) < 4 {
		h8 = h6
		h9 = bR
		goto aB
	}
	cH = h6
	m6 = m4 + 4
	cI = m5
eS:
	fa = 63
	fb = 128
	v4 = cH&fa | fb
	*(*uint8)(unsafe.Add(a, uint32(cI))) = uint8(v4)
	v5 = int32(uint32(cH)>>6)&fa | fb
	*(*uint8)(unsafe.Add(a, uint32(cI-1))) = uint8(v5)
	v6 = int32(uint32(cH)>>12)&fa | fb
	*(*uint8)(unsafe.Add(a, uint32(cI-2))) = uint8(v6)
	v7 = int32(uint32(cH)>>18)&fa | fb
	*(*uint8)(unsafe.Add(a, uint32(cI-3))) = uint8(v7)
	h7 = 4
	m7 = int32(uint32(cH) >> 24)
	m8 = m6 - h7
	if h7 < m8 {
		cH = m7
		m6 = m8
		cI = cI - h7
		goto eS
	}
	h8 = m7
	h9 = bR
aB:
	m9 = h8
	ia = h9
	na = cG
eO:
	v8 = *(*int32)(unsafe.Add(a, uint32(ia<<2)+uint32(_consts[1])))
	v9 = v8 | m9
	*(*uint8)(unsafe.Add(a, uint32(na))) = uint8(v9)
	nb = ia + 1
eT:
	lK = cG + nb
	lL = e
	lM = hX
	goto B
eI:
	v0 = *(*int32)(unsafe.Add(a, uint32(hY<<2)+uint32(_consts[8])))
	if uint32(v0) < 128 {
		goto t
	}
	goto eJ
eK:
	mV = 32
	goto eL
aA:
	*(*uint8)(unsafe.Add(a, uint32(cG))) = uint8(aw)
	nb = mW
	goto eT
eP:
	h6 = aw
	m4 = bR
	m5 = mY
	goto eR
er:
	if l&128 == 0 {
		goto e
	}
	if 128 <= uint32(e9|aw) {
		goto e
	}
	goto D
ek:
	ib = cl
	ic = fc + 3
	goto el
em:
	nf = -91
	goto en
eo:
	nh = ng
	goto ep
eb:
	sw = ni
	kk = nl
	sx = 0
	sy = e
	goto ah
ed:
	ff = b + 68
	ii = 0
	ij = *(*int32)(unsafe.Add(a, _consts[0]))
	if ij <= ii {
		ir = cJ
		is = ii
		goto aC
	}
	ik = ii
	il = 9769648
eU:
	wq = *(*int32)(unsafe.Add(a, uint32(il)))
	if cJ <= wq {
		bS = ik
		goto eV
	}
	np = ik + 1
	if ij != np {
		ik = np
		il = il + 4
		goto eU
	}
	bS = ij
eV:
	nq = ff + bS
	if bS <= 0 {
		nB = cJ
		it = bS
		nC = nq
		goto eW
	}
	nr = bS & 3
	if nr == 0 {
		goto eX
	}
	im = cJ
	in = bS
	ns = nr
eY:
	wr = im&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(ff+in))) = uint8(wr)
	nt = 1
	io = in - nt
	nu = int32(uint32(im) >> 6)
	nv = ns - nt
	if nv != 0 {
		im = nu
		in = io
		ns = nv
		goto eY
	}
	ip = nu
	nw = io
	nx = ff + io
eZ:
	if uint32(bS) < 4 {
		ir = ip
		is = bS
		goto aC
	}
	cK = ip
	ny = nw + 4
	cL = nx
e0:
	fg = 63
	fh = 128
	ws = cK&fg | fh
	*(*uint8)(unsafe.Add(a, uint32(cL))) = uint8(ws)
	wt = int32(uint32(cK)>>6)&fg | fh
	*(*uint8)(unsafe.Add(a, uint32(cL-1))) = uint8(wt)
	wu = int32(uint32(cK)>>12)&fg | fh
	*(*uint8)(unsafe.Add(a, uint32(cL-2))) = uint8(wu)
	wv = int32(uint32(cK)>>18)&fg | fh
	*(*uint8)(unsafe.Add(a, uint32(cL-3))) = uint8(wv)
	iq = 4
	nz = int32(uint32(cK) >> 24)
	nA = ny - iq
	if iq < nA {
		cK = nz
		ny = nA
		cL = cL - iq
		goto e0
	}
	ir = nz
	is = bS
aC:
	nB = ir
	it = is
	nC = ff
eW:
	ww = *(*int32)(unsafe.Add(a, uint32(it<<2)+uint32(_consts[1])))
	wx = ww | nB
	*(*uint8)(unsafe.Add(a, uint32(nC))) = uint8(wx)
	cM = it + 1
	goto ee
eX:
	ip = cJ
	nw = bS
	nx = nq
	goto eZ
ef:
	iu = fe
	iv = ig
	iw = cM + ih
	nD = no
	goto ei
eg:
	base.MemoryCopy(m, fe, b+68, cM)
	goto eh
d7:
	nJ = 0
	jZ = nJ
	j0 = nJ
	goto G
e1:
	wE = int32(*(*uint16)(unsafe.Add(a, uint32(cN+10))))
	if wE != 0 {
		goto e2
	}
	if bw == -2146238464 {
		goto e3
	}
	nR = -111
e4:
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(nR)
	iC = cN + 4
	wG = *(*int32)(unsafe.Add(a, uint32(iC)))
	wH = int32(uint32(wG) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(wH)
	wI = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(wI)
	nS = 3
	nT = *(*int32)(unsafe.Add(a, uint32(iC)))
	wJ = *(*int32)(unsafe.Add(a, uint32(d)+132))
	if uint32(nT) <= uint32(wJ) {
		ct = nS
		cu = cm
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = nT
	ct = nS
	cu = cm
	goto h
d9:
	wC = *(*int32)(unsafe.Add(a, uint32(cN)))
	if b4 != 0 {
		goto e5
	}
e6:
	nQ = 0
e7:
	if nQ == 0 {
		goto e1
	}
	wD = int32(*(*uint16)(unsafe.Add(a, uint32(d)+88)))
	fk = wD
	goto ea
e5:
	iy = fj
	iz = wC
	nL = b4
e8:
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(iy))))
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(iz))))
	if nM != nN {
		goto e9
	}
	iA = 1
	nP = nL - iA
	if nP != 0 {
		iy = iy + iA
		iz = iz + iA
		nL = nP
		goto e8
	}
	goto e6
e9:
	if uint32(nN) < uint32(nM) {
		goto fa
	}
	nO = -1
fb:
	nQ = nO
	goto e7
fa:
	nO = 1
	goto fb
e2:
	wF = int32(*(*uint16)(unsafe.Add(a, uint32(d)+88)))
	jZ = wF
	j0 = ix
	goto G
e3:
	nR = -109
	goto e4
d4:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = nU
	*(*int32)(unsafe.Add(a, uint32(g))) = 115
	ai = b
	aj = 0
	goto a
d5:
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = dt
	goto d6
d1:
	if uint32(iD) < 10 {
		du = 150
		goto s
	}
	if iD != 10 {
		du = 149
		goto s
	}
	wR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(wR) < 45 {
		goto fc
	}
	nV = -107
fd:
	du = nV
	goto s
fc:
	nV = -106
	goto fd
d2:
	nW = -106
	goto d3
ay:
	nZ = 1
	w2 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+94)))
	w3 = w2 + nZ
	*(*uint16)(unsafe.Add(a, uint32(d)+94)) = uint16(w3)
	f0 = nZ
	f1 = 128
	goto r
fe:
	if dw == 0 {
		cs = cP
		jI = dv
		goto as
	}
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fm
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fm
	if k == fm {
		goto ff
	}
fg:
	if j&8 != 0 {
		goto fh
	}
	oo = 115
fi:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(oo)
	xx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	op = 8
	xy = int32(uint32(xx) >> (uint(op) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(xy)
	xz = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(xz)
	xA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	xB = int32(uint32(xA) >> (uint(op) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(xB)
	xC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(xC)
	oq = -2
	if uint32(oq) <= uint32(h) {
		goto fj
	}
	or = h
fk:
	cY = or
	cZ = c + 5
	c0 = fm
	c1 = e
	c2 = L
	c3 = dv
	c4 = w
	goto k
dZ:
	xb = *(*int32)(unsafe.Add(a, uint32(d)+28))
	fl = xb + dv
	cn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	xc = *(*int32)(unsafe.Add(a, uint32(d)+96))
	n3 = 0
	cO = xc
	n4 = n3
	iF = n3
	iG = Q
fl:
	xd = int32(*(*uint16)(unsafe.Add(a, uint32(cO+8))))
	if cn != xd {
		cP = iF
		dw = iG
		goto L
	}
	xe = *(*int32)(unsafe.Add(a, uint32(cO)))
	if cn != 0 {
		goto fm
	}
fn:
	oa = 0
fo:
	if oa != 0 {
		cP = iF
		dw = iG
		goto L
	}
	co = *(*int32)(unsafe.Add(a, uint32(cO+4)))
	if bw == -2145320960 {
		jL = co
		qJ = dv
		goto ar
	}
	ob = int32(*(*uint16)(unsafe.Add(a, uint32(cO+10))))
	xf = *(*int32)(unsafe.Add(a, uint32(d)+136))
	oc = 1
	if 32 <= uint32(co) {
		goto fp
	}
	od = oc << (uint(co) % 32)
fq:
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = xf | od
	xg = *(*int32)(unsafe.Add(a, uint32(d)+132))
	if uint32(co) <= uint32(xg) {
		cP = co
		dw = ob
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = co
	cP = co
	dw = ob
L:
	oe = n4 + 1
	xh = int32(*(*uint16)(unsafe.Add(a, uint32(d)+88)))
	if uint32(oe) < uint32(xh) {
		cO = cO + 12
		n4 = oe
		iF = cP
		iG = dw
		goto fl
	}
	if cP != 0 {
		goto fe
	}
	goto d0
fm:
	iH = fl
	iI = xe
	n5 = cn
fr:
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(iH))))
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(iI))))
	if n6 != n7 {
		goto fs
	}
	iJ = 1
	n9 = n5 - iJ
	if n9 != 0 {
		iH = iH + iJ
		iI = iI + iJ
		n5 = n9
		goto fr
	}
	goto fn
fs:
	if uint32(n7) < uint32(n6) {
		goto ft
	}
	n8 = -1
fu:
	oa = n8
	goto fo
ft:
	n8 = 1
	goto fu
fp:
	od = oc
	goto fq
ff:
	xi = int32(*(*uint16)(unsafe.Add(a, uint32(d)+88)))
	if xi != 0 {
		goto fv
	}
fw:
	*(*int32)(unsafe.Add(a, uint32(g))) = 153
	xo = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = fl - xo
	on = 0
fx:
	if on == 0 {
		goto q
	}
	goto fg
fy:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = fn
	fo = 1
	fp = oi
fz:
	xp = *(*int32)(unsafe.Add(a, uint32(d)+136))
	oj = 1
	xq = int32(*(*uint8)(unsafe.Add(a, uint32(fp)+1)))
	xr = int32(*(*uint8)(unsafe.Add(a, uint32(fp))))
	fq = xq | xr<<8
	if 32 <= uint32(fq) {
		goto fA
	}
	ok = oj << (uint(fq) % 32)
fB:
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = xp | ok
	xs = *(*int32)(unsafe.Add(a, uint32(d)+132))
	if uint32(xs) < uint32(fq) {
		goto fC
	}
fD:
	xt = int32(*(*uint16)(unsafe.Add(a, uint32(d)+88)))
	if uint32(xt) <= uint32(fo+fn) {
		goto aD
	}
	xu = int32(*(*uint16)(unsafe.Add(a, uint32(d)+90)))
	ol = fp + xu
	om = ol + 2
	xv = Fn637(m, fl, om, cn)
	a = m.M
	if xv != 0 {
		goto aD
	}
	xw = int32(*(*uint8)(unsafe.Add(a, uint32(cn+om))))
	if xw == 0 {
		fo = fo + 1
		fp = ol
		goto fz
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = fo
	on = 1
	goto fx
fv:
	xj = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dx = xj
	iK = 0
fE:
	xk = Fn637(m, fl, dx+2, cn)
	a = m.M
	if xk != 0 {
		goto aE
	}
	xl = int32(*(*uint8)(unsafe.Add(a, uint32(cn+dx+2))))
	if xl != 0 {
		goto aE
	}
	xm = int32(*(*uint16)(unsafe.Add(a, uint32(d)+88)))
	oh = xm
	oi = dx
	fn = iK
fF:
	if uint32(fn) < uint32(oh&65535) {
		goto fy
	}
	goto fw
aE:
	xn = int32(*(*uint16)(unsafe.Add(a, uint32(d)+90)))
	of = dx + xn
	iL = iK + 1
	og = int32(*(*uint16)(unsafe.Add(a, uint32(d)+88)))
	if uint32(iL) < uint32(og) {
		dx = of
		iK = iL
		goto fE
	}
	oh = og
	oi = of
	fn = iL
	goto fF
fA:
	ok = oj
	goto fB
fC:
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = fq
	goto fD
fh:
	oo = 116
	goto fi
fj:
	or = oq
	goto fk
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i + 16
	cB = c
	cC = iN + e + 9
	goto g
dX:
	if iR == 123 {
		goto fG
	}
	fr = iR
fH:
	oy = iN
	dy = ot + 1
	fs = ow
	oz = ox
fI:
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	if oA != fr {
		goto aF
	}
	x1 = int32(*(*uint8)(unsafe.Add(a, uint32(dy)+1)))
	if x1 != fr {
		goto aF
	}
	*(*uint8)(unsafe.Add(a, uint32(fs))) = uint8(fr)
	oB = 2
	oC = dy + oB
	iS = oy - oB
fJ:
	iT = 1
	oD = fs + iT
	oE = iS - iT
	if uint32(iT) < uint32(oE) {
		oy = iS
		dy = oC
		fs = oD
		oz = oE
		goto fI
	}
	iU = oD
	goto dY
fG:
	fr = 125
	goto fH
aF:
	*(*uint8)(unsafe.Add(a, uint32(fs))) = uint8(oA)
	oC = dy + 1
	iS = oz
	goto fJ
dU:
	iW = ft
	goto dV
at:
	cR = 0
	iZ = 1
	bB = ad
	goto au
u:
	if cS == 65536 {
		goto fK
	}
	pC = cS
fL:
	if uint32(fA) < 133 {
		goto fM
	}
	cc = cS
fN:
	switch bU {
	case 0:
		goto fO
	case 1:
		dF = b5
		dG = R
		dH = bK
		dI = aa
		goto M
	default:
	}
	if k != 0 {
		goto fP
	}
	pK = ac & base.B2i32(4294967293 < uint32(R))
	if pK != 0 {
		goto fQ
	}
	jn = aa
fR:
	if pK != 0 {
		goto fS
	}
	jo = R
fT:
	pL = bU - 1
	pM = 3
	pN = pL & pM
	if uint32(pM) <= uint32(bU-2) {
		goto fU
	}
	pU = b5
fV:
	jr = pU
	pV = pN
fW:
	if o != 0 {
		goto fX
	}
fY:
	pW = o + jr
	pX = pV - 1
	if pX != 0 {
		jr = pW
		pV = pX
		goto fW
	}
	dF = pW
	dG = jo
	dH = bK
	dI = jn
M:
	if cc == 65536 {
		goto fZ
	}
	bM = dF
	fC = dG
	pY = 0
	cT = 0
	cU = dH
	fD = dI
	cd = an
	bV = cc - bU
f0:
	if bV == 65536 {
		rr = bM
		rs = fC
		rt = pY
		ru = cU
		rv = fD
		rw = cd
		goto ap
	}
	if bV != 0 {
		goto f1
	}
	pZ = 0
f2:
	if pZ == 0 {
		goto f3
	}
	yv = *(*int32)(unsafe.Add(a, uint32(b)+136))
	vE = base.I64_extend_i32_s(yv+7) * base.I64_extend_i32_s(bV)
	if vE <= 4294967295 {
		goto f4
	}
	qk = 1
f5:
	if qk != 0 {
		goto aG
	}
	ql = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(2147483633-cU) < uint32(ql) {
		goto aG
	}
	qm = ql + cU - 6
f6:
	dK = bM
	jA = cT
	jB = qm
f7:
	if jA != 0 {
		goto f8
	}
	bD = dK
	bE = cd
	bF = fC
	bG = jB
	bH = fD
	bI = bL
	goto d
dJ:
	pB = 1
	if base.B2i32(x != pB)|base.B2i32(ak != pB)|cR == 0 {
		aB = ab
		aC = l
		aD = B
		aE = F
		aF = g
		aG = G
		aH = H
		aI = I
		aJ = J
		aK = K
		aL = aq
		aM = y
		ay = d
		aN = k
		aO = c
		aP = b
		aQ = f
		aR = ar
		aS = R
		aT = ax
		aU = e
		aV = aa
		aW = L
		aX = S
		aY = j
		aZ = C
		a0 = p
		a1 = T
		a2 = t
		a3 = n
		a4 = z
		a5 = q
		a6 = N
		a7 = u
		a8 = U
		a9 = r
		ba = Y
		bb = A
		bc = ac
		bd = af
		be = ag
		bf = v
		bg = Z
		bh = s
		bi = V
		bj = D
		bk = E
		bl = ad
		bm = ae
		bn = w
		bo = W
		bp = O
		bq = P
		br = X
		goto c
	}
	jh = c - f
	ji = 139
	if bT != ji {
		goto f9
	}
	yg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if yg != 149 {
		o = jh
		b5 = c
		fA = ji
		an = f
		cS = x
		bU = ak
		bK = e
		bL = v
		goto u
	}
	yh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	yi = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	yj = int32(*(*uint8)(unsafe.Add(a, uint32(yh+(f+yi<<8)))))
	if yj != 120 {
		aB = ab
		aC = l
		aD = B
		aE = F
		aF = g
		aG = G
		aH = H
		aI = I
		aJ = J
		aK = K
		aL = aq
		aM = y
		ay = d
		aN = k
		aO = c
		aP = b
		aQ = f
		aR = ar
		aS = R
		aT = ax
		aU = e
		aV = aa
		aW = L
		aX = S
		aY = j
		aZ = C
		a0 = p
		a1 = T
		a2 = t
		a3 = n
		a4 = z
		a5 = q
		a6 = N
		a7 = u
		a8 = U
		a9 = r
		ba = Y
		bb = A
		bc = ac
		bd = af
		be = ag
		bf = v
		bg = Z
		bh = s
		bi = V
		bj = D
		bk = E
		bl = ad
		bm = ae
		bn = w
		bo = W
		bp = O
		bq = P
		br = X
		goto c
	}
	o = jh
	b5 = c
	fA = ji
	an = f
	cS = x
	bU = ak
	bK = e
	bL = v
	goto u
dI:
	o9 = 1
	if base.B2i32(x != o9)|base.B2i32(ak != o9)|cR == 0 {
		aB = ab
		aC = l
		aD = B
		aE = F
		aF = g
		aG = G
		aH = H
		aI = I
		aJ = J
		aK = K
		aL = aq
		aM = y
		ay = d
		aN = k
		aO = c
		aP = b
		aQ = f
		aR = ar
		aS = R
		aT = ax
		aU = e
		aV = aa
		aW = L
		aX = S
		aY = j
		aZ = C
		a0 = p
		a1 = T
		a2 = t
		a3 = n
		a4 = z
		a5 = q
		a6 = N
		a7 = u
		a8 = U
		a9 = r
		ba = Y
		bb = A
		bc = ac
		bd = af
		be = ag
		bf = v
		bg = Z
		bh = s
		bi = V
		bj = D
		bk = E
		bl = ad
		bm = ae
		bn = w
		bo = W
		bp = O
		bq = P
		br = X
		goto c
	}
	if iX != 0 {
		goto ga
	}
	pr = c
	ps = f
	pt = x
	pu = e
gb:
	pv = pr
	bJ = ps
	pw = pt
	px = pu
	py = 0
gc:
	yd = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+2)))
	*(*uint8)(unsafe.Add(a, uint32(bJ)+5)) = uint8(yd)
	ye = int32(*(*uint16)(unsafe.Add(a, uint32(bJ))))
	*(*uint16)(unsafe.Add(a, uint32(bJ)+3)) = uint16(ye)
	jg = 6
	*(*uint8)(unsafe.Add(a, uint32(bJ)+2)) = uint8(jg)
	pz = 135
	*(*uint16)(unsafe.Add(a, uint32(bJ))) = uint16(pz)
	*(*uint8)(unsafe.Add(a, uint32(bJ)+8)) = uint8(jg)
	yf = 121
	*(*uint16)(unsafe.Add(a, uint32(bJ)+6)) = uint16(yf)
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 9
	pA = pv + jg
	o = pA - bJ
	b5 = pA
	fA = pz
	an = bJ
	cS = pw
	bU = py
	bK = px
	bL = -1
	goto u
dH:
	if x == 0 {
		goto gd
	}
	o5 = 1
	if base.B2i32(x == o5)&base.B2i32(ak == o5) != 0 {
		aB = ab
		aC = l
		aD = B
		aE = F
		aF = g
		aG = G
		aH = H
		aI = I
		aJ = J
		aK = K
		aL = aq
		aM = y
		ay = d
		aN = k
		aO = c
		aP = b
		aQ = f
		aR = ar
		aS = R
		aT = ax
		aU = e
		aV = aa
		aW = L
		aX = S
		aY = j
		aZ = C
		a0 = p
		a1 = T
		a2 = t
		a3 = n
		a4 = z
		a5 = q
		a6 = N
		a7 = u
		a8 = U
		a9 = r
		ba = Y
		bb = A
		bc = ac
		bd = af
		be = ag
		bf = v
		bg = Z
		bh = s
		bi = V
		bj = D
		bk = E
		bl = ad
		bm = ae
		bn = w
		bo = W
		bp = O
		bq = P
		br = X
		goto c
	}
	if base.B2i32(x == 65536)&dA != 0 {
		goto ge
	}
	o6 = 1
	o7 = c + o6
	if ak != o6 {
		goto aH
	}
	if x != 65536 {
		goto aH
	}
	x6 = bB + 100
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(x6)
	bD = o7
	bE = f
	bF = R
	bG = e
	bH = aa
	bI = v
	goto d
dG:
	o2 = 1
	if base.B2i32(x == o2)&base.B2i32(ak == o2) != 0 {
		aB = ab
		aC = l
		aD = B
		aE = F
		aF = g
		aG = G
		aH = H
		aI = I
		aJ = J
		aK = K
		aL = aq
		aM = y
		ay = d
		aN = k
		aO = c
		aP = b
		aQ = f
		aR = ar
		aS = R
		aT = ax
		aU = e
		aV = aa
		aW = L
		aX = S
		aY = j
		aZ = C
		a0 = p
		a1 = T
		a2 = t
		a3 = n
		a4 = z
		a5 = q
		a6 = N
		a7 = u
		a8 = U
		a9 = r
		ba = Y
		bb = A
		bc = ac
		bd = af
		be = ag
		bf = v
		bg = Z
		bh = s
		bi = V
		bj = D
		bk = E
		bl = ad
		bm = ae
		bn = w
		bo = W
		bp = O
		bq = P
		br = X
		goto c
	}
	fv = -1
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(c-1))))
	o4 = base.I32_extend8_s(o3)
	fw = *(*int32)(unsafe.Add(a, uint32(bT<<2)+uint32(_consts[9])))
	if n == 0 {
		goto aI
	}
	if -65 < o4 {
		goto aI
	}
	i0 = 0
gf:
	i1 = i0 - 1
	x3 = int32(*(*int8)(unsafe.Add(a, uint32(i0+c-2))))
	if x3 < -64 {
		i0 = i1
		goto gf
	}
	i2 = 1 - i1
	if i2 != 0 {
		goto gg
	}
gh:
	bz = i2
	cq = 255
	bW = R
	b6 = fv
	cr = fw
	bX = aa
	goto o
aI:
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(o4)
	i3 = 255
	i4 = 1
	if uint32(ak) < 2 {
		bz = i4
		cq = i3
		bW = R
		b6 = fv
		cr = fw
		bX = aa
		goto o
	}
	if 30 < uint32(bT) {
		bz = i4
		cq = i3
		bW = R
		b6 = fv
		cr = fw
		bX = aa
		goto o
	}
	x4 = *(*int32)(unsafe.Add(a, uint32(d)+160))
	bz = i4
	cq = i3
	bW = x4 | base.B2i32(bT == 30)
	b6 = fv
	cr = fw
	bX = o3
	goto o
gg:
	base.MemoryCopy(m, b+68, c+i1-1, i2)
	goto gh
gd:
	aB = ab
	aC = l
	aD = B
	aE = F
	aF = g
	aG = G
	aH = H
	aI = I
	aJ = J
	aK = K
	aL = aq
	aM = y
	ay = d
	aN = k
	aO = f
	aP = b
	aQ = f
	aR = ar
	aS = R
	aT = ax
	aU = e
	aV = aa
	aW = L
	aX = S
	aY = j
	aZ = C
	a0 = p
	a1 = T
	a2 = t
	a3 = n
	a4 = z
	a5 = q
	a6 = N
	a7 = u
	a8 = U
	a9 = r
	ba = Y
	bb = A
	bc = ac
	bd = af
	be = ag
	bf = v
	bg = Z
	bh = s
	bi = V
	bj = D
	bk = E
	bl = ad
	bm = ae
	bn = w
	bo = W
	bp = O
	bq = P
	br = X
	goto c
ge:
	x5 = bB + 98
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(x5)
	bD = c + 1
	bE = f
	bF = R
	bG = e
	bH = aa
	bI = v
	goto d
aH:
	o8 = 0
	if base.B2i32(dA == o8)|base.B2i32(x != 1) == o8 {
		goto gi
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(ak)
	x8 = int32(uint32(ak) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(x8)
	x9 = bB + 104
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(x9)
	if x != 65536 {
		goto gj
	}
	i5 = 0
gk:
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(i5)
	ya = int32(uint32(i5) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(ya)
	bD = c + 5
	bE = f
	bF = R
	bG = e
	bH = aa
	bI = v
	goto d
gi:
	x7 = bB + 102
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(x7)
	bD = o7
	bE = f
	bF = R
	bG = e
	bH = aa
	bI = v
	goto d
gj:
	i5 = x
	goto gk
ga:
	if ak != 1 {
		goto gl
	}
	if x == 65536 {
		pv = c
		bJ = f
		pw = 65536
		px = e
		py = 1
		goto gc
	}
gl:
	fx = ak - cQ
	if k == 0 {
		goto gm
	}
	vC = base.I64_extend_i32_s(int32(3)) * base.I64_extend_i32_s(fx)
	if vC <= 4294967295 {
		goto gn
	}
	pn = 1
gp:
	if pn != 0 {
		goto aq
	}
	po = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(2147483627-e) < uint32(po) {
		goto aq
	}
	dC = c
	dD = f
	dE = po + e
N:
	if cQ != 0 {
		bD = dC
		bE = dD
		bF = R
		bG = dE
		bH = aa
		bI = v
		goto d
	}
	pp = 65536
	if x == pp {
		goto gq
	}
	pq = x - ak
gr:
	pr = dC
	ps = dD
	pt = pq
	pu = dE
	goto gb
gm:
	if fx <= 0 {
		dC = c
		dD = f
		dE = e
		goto N
	}
	pa = 3
	pb = fx & pa
	if uint32(pa) <= uint32(ak-cQ-1) {
		goto gs
	}
	pj = c
	pk = f
gt:
	jb = pj
	jc = pb
	je = pk
	dB = jb
	pl = jc
	jd = je
gu:
	yb = int32(*(*uint8)(unsafe.Add(a, uint32(jd)+2)))
	*(*uint8)(unsafe.Add(a, uint32(dB)+2)) = uint8(yb)
	yc = int32(*(*uint16)(unsafe.Add(a, uint32(jd))))
	*(*uint16)(unsafe.Add(a, uint32(dB))) = uint16(yc)
	jf = dB + 3
	pm = pl - 1
	if pm != 0 {
		jb = jf
		jc = pm
		je = dB
		dB = jb
		pl = jc
		jd = je
		goto gu
	}
	dC = jf
	dD = jf - 3
	dE = e
	goto N
gs:
	i6 = c + 9
	i8 = f
	i9 = fx & 2147483644
	cb = i6
	i7 = i8
	pc = i9
gv:
	pd = cb - 9
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(i7)+2)))
	*(*uint8)(unsafe.Add(a, uint32(pd)+2)) = uint8(fy)
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(i7))))
	*(*uint16)(unsafe.Add(a, uint32(pd))) = uint16(fz)
	pe = cb - 6
	*(*uint16)(unsafe.Add(a, uint32(pe))) = uint16(fz)
	*(*uint8)(unsafe.Add(a, uint32(pe)+2)) = uint8(fy)
	pf = cb - 3
	*(*uint16)(unsafe.Add(a, uint32(pf))) = uint16(fz)
	*(*uint8)(unsafe.Add(a, uint32(pf)+2)) = uint8(fy)
	*(*uint16)(unsafe.Add(a, uint32(cb))) = uint16(fz)
	*(*uint8)(unsafe.Add(a, uint32(cb)+2)) = uint8(fy)
	ja = cb + 12
	pg = pc - 4
	if pg != 0 {
		i6 = ja
		i8 = cb
		i9 = pg
		cb = i6
		i7 = i8
		pc = i9
		goto gv
	}
	ph = ja - 9
	pi = ja - 12
	if pb == 0 {
		dC = ph
		dD = pi
		dE = e
		goto N
	}
	pj = ph
	pk = pi
	goto gt
gn:
	*(*uint32)(unsafe.Add(a, uint32(b+32))) = uint32(vC)
	pn = 0
	goto gp
gq:
	pq = pp
	goto gr
f9:
	o = jh
	b5 = c
	fA = bT
	an = f
	cS = x
	bU = ak
	bK = e
	bL = v
	goto u
fK:
	pC = bU + 1
	goto fL
fM:
	cc = pC
	goto fN
fO:
	if base.B2i32(cc != 65536)&base.B2i32(2 <= uint32(cc)) == 0 {
		goto gw
	}
	pE = an + 4
	if o != 0 {
		goto gx
	}
gy:
	pF = 0
	*(*uint8)(unsafe.Add(a, uint32(an)+3)) = uint8(pF)
	ym = 135
	*(*uint16)(unsafe.Add(a, uint32(an)+1)) = uint16(ym)
	yn = bB - 105
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(yn)
	jk = b5 + 4
	jl = pF
	jm = pE
	pG = an + 2
gz:
	if cc == 65536 {
		rr = jk
		rs = R
		rt = jl
		ru = bK
		rv = aa
		rw = jm
		goto ap
	}
	bM = jk
	fC = R
	pY = jl
	cT = pG
	cU = bK
	fD = aa
	cd = jm
	bV = cc - 1
	goto f0
gw:
	jj = an + 1
	if o != 0 {
		goto gA
	}
gB:
	pD = b5 + 1
	if cc == 0 {
		goto gC
	}
	yl = bB - 105
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(yl)
	jk = pD
	jl = an
	jm = jj
	pG = 0
	goto gz
gA:
	base.MemoryCopy(m, jj, an, o)
	goto gB
gC:
	yk = 167
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(yk)
	aB = ab
	aC = l
	aD = B
	aE = F
	aF = g
	aG = G
	aH = H
	aI = I
	aJ = J
	aK = K
	aL = aq
	aM = y
	ay = d
	aN = k
	aO = pD
	aP = b
	aQ = jj
	aR = ar
	aS = R
	aT = ax
	aU = bK
	aV = aa
	aW = L
	aX = S
	aY = j
	aZ = C
	a0 = p
	a1 = T
	a2 = t
	a3 = n
	a4 = z
	a5 = q
	a6 = N
	a7 = u
	a8 = U
	a9 = r
	ba = Y
	bb = A
	bc = ac
	bd = af
	be = ag
	bf = bL
	bg = Z
	bh = s
	bi = V
	bj = D
	bk = E
	bl = ad
	bm = ae
	bn = w
	bo = W
	bp = O
	bq = P
	br = X
	goto c
gx:
	base.MemoryCopy(m, pE, an, o)
	goto gy
fP:
	pH = 1
	yo = *(*int32)(unsafe.Add(a, uint32(b)+136))
	vD = base.I64_extend_i32_s(yo) * base.I64_extend_i32_s(bU-pH)
	if vD <= 4294967295 {
		goto gD
	}
	pI = pH
gE:
	if pI != 0 {
		goto gF
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if !(uint32(2147483627-bK) < uint32(pJ)) {
		dF = b5
		dG = R
		dH = pJ + bK
		dI = aa
		goto M
	}
gF:
	*(*int32)(unsafe.Add(a, uint32(g))) = 120
	ai = b
	aj = 0
	goto a
gD:
	*(*uint32)(unsafe.Add(a, uint32(b+32))) = uint32(vD)
	pI = 0
	goto gE
fQ:
	jn = ar
	goto fR
fS:
	jo = aq
	goto fT
fU:
	jp = b5
	pO = pL & -4
gG:
	pP = 0
	fB = base.B2i32(o == pP)
	if fB == pP {
		goto gH
	}
gI:
	pQ = o + jp
	if fB == 0 {
		goto gJ
	}
gK:
	pR = o + pQ
	if fB == 0 {
		goto gL
	}
gM:
	pS = o + pR
	if fB == 0 {
		goto gN
	}
gO:
	jq = o + pS
	pT = pO - 4
	if pT != 0 {
		jp = jq
		pO = pT
		goto gG
	}
	if pN == 0 {
		dF = jq
		dG = jo
		dH = bK
		dI = jn
		goto M
	}
	pU = jq
	goto fV
gH:
	base.MemoryCopy(m, jp, an, o)
	goto gI
gJ:
	base.MemoryCopy(m, pQ, an, o)
	goto gK
gL:
	base.MemoryCopy(m, pR, an, o)
	goto gM
gN:
	base.MemoryCopy(m, pS, an, o)
	goto gO
fX:
	base.MemoryCopy(m, jr, an, o)
	goto fY
fZ:
	bN = dF
	dN = an
	dO = dG
	jT = 0
	dP = dH
	dQ = dI
	goto ao
f8:
	cW = dK
	fG = jA
	jC = dK + 1
	jD = dK ^ -1
gP:
	fH = cW + (fG + jD)
	yw = int32(*(*uint8)(unsafe.Add(a, uint32(fH)+2)))
	yx = int32(*(*uint8)(unsafe.Add(a, uint32(fH)+1)))
	jE = jC - fG
	*(*uint8)(unsafe.Add(a, uint32(cW+2))) = uint8(jE)
	qn = 8
	qo = int32(uint32(jE) >> (uint(qn) % 32))
	*(*uint8)(unsafe.Add(a, uint32(cW+1))) = uint8(qo)
	yy = 121
	*(*uint8)(unsafe.Add(a, uint32(cW))) = uint8(yy)
	*(*uint8)(unsafe.Add(a, uint32(fH)+2)) = uint8(jE)
	*(*uint8)(unsafe.Add(a, uint32(fH)+1)) = uint8(qo)
	qp = yw | yx<<(uint(qn)%32)
	jF = 3
	qq = cW + jF
	if qp != 0 {
		cW = qq
		fG = fG - qp
		jC = jC + jF
		jD = jD - jF
		goto gP
	}
	bD = qq
	bE = cd
	bF = fC
	bG = jB
	bH = fD
	bI = bL
	goto d
aG:
	*(*int32)(unsafe.Add(a, uint32(g))) = 120
	ai = b
	aj = 0
	goto a
f1:
	pZ = k
	goto f2
f3:
	if bV == 0 {
		qm = cU
		goto f6
	}
	fE = bB - 105
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(fE)
	p0 = 1
	p1 = bM + p0
	if bV == p0 {
		goto gQ
	}
	if bV&1 != 0 {
		goto gR
	}
	yp = 135
	*(*uint8)(unsafe.Add(a, uint32(bM)+1)) = uint8(yp)
	p2 = bM + 2
	if cT != 0 {
		goto gS
	}
	js = 0
gT:
	*(*uint8)(unsafe.Add(a, uint32(bM)+3)) = uint8(js)
	yq = int32(uint32(js) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bM)+2)) = uint8(yq)
	p3 = bM + 4
	if o != 0 {
		goto gU
	}
gV:
	jt = o + p3
	*(*uint8)(unsafe.Add(a, uint32(jt))) = uint8(fE)
	p4 = 1
	cp = jt
	ju = p2
	jv = jt + p4
	p5 = bV - p4
gW:
	if bV == 2 {
		jz = ju
		fF = jv
		goto aJ
	}
	p6 = 1
	p7 = o + 4
	p8 = 8
	yr = int32(uint32(p7) >> (uint(p8) % 32))
	p9 = o<<(uint(p6)%32) + p8
	jw = ju
	qa = p5 - p6
	cV = 0
	qb = jv
	qc = cp
gX:
	ys = 135
	*(*uint8)(unsafe.Add(a, uint32(qb))) = uint8(ys)
	jx = cp + cV
	if jw != 0 {
		goto gY
	}
	jy = 0
gZ:
	*(*uint8)(unsafe.Add(a, uint32(jx+3))) = uint8(jy)
	yt = int32(uint32(jy) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(jx+2))) = uint8(yt)
	qd = 0
	qe = base.B2i32(o == qd)
	if qe == qd {
		goto g0
	}
g1:
	dJ = cV + (o + cp)
	*(*uint8)(unsafe.Add(a, uint32(dJ+7))) = uint8(p7)
	qf = dJ + 6
	*(*uint8)(unsafe.Add(a, uint32(qf))) = uint8(yr)
	yu = 135
	*(*uint8)(unsafe.Add(a, uint32(dJ+5))) = uint8(yu)
	*(*uint8)(unsafe.Add(a, uint32(dJ+4))) = uint8(fE)
	if qe == 0 {
		goto g2
	}
g3:
	*(*uint8)(unsafe.Add(a, uint32(cV+(p9+cp)))) = uint8(fE)
	qg = cV + p9
	qh = o + qc + o
	qi = qa - 2
	if qi != 0 {
		jw = qf
		qa = qi
		cV = qg
		qb = qh + 9
		qc = qh + 8
		goto gX
	}
	qj = cp + qg
	jz = qj - o - 2
	fF = qj + 1
aJ:
	if o != 0 {
		goto g4
	}
g5:
	dK = o + fF
	jA = jz
	jB = cU
	goto f7
gQ:
	jz = cT
	fF = p1
	goto aJ
gR:
	cp = bM
	ju = cT
	jv = p1
	p5 = bV
	goto gW
gS:
	js = p2 - cT
	goto gT
gU:
	base.MemoryCopy(m, p3, cd, o)
	goto gV
gY:
	jy = cV + (cp + 2) - jw
	goto gZ
g0:
	base.MemoryCopy(m, jx+4, cd, o)
	goto g1
g2:
	base.MemoryCopy(m, dJ+8, cd, o)
	goto g3
g4:
	base.MemoryCopy(m, fF, cd, o)
	goto g5
f4:
	*(*uint32)(unsafe.Add(a, uint32(b+32))) = uint32(vE)
	qk = 0
	goto f5
dK:
	*(*int32)(unsafe.Add(a, uint32(g))) = 110
	ai = b
	aj = 0
	goto a
dL:
	aB = ab
	aC = l
	aD = B
	aE = F
	aF = g
	aG = G
	aH = H
	aI = I
	aJ = J
	aK = K
	aL = aq
	aM = y
	ay = d
	aN = k
	aO = f
	aP = b
	aQ = f
	aR = ar
	aS = bW
	aT = ax
	aU = e
	aV = bX
	aW = L
	aX = S
	aY = j
	aZ = C
	a0 = p
	a1 = T
	a2 = t
	a3 = n
	a4 = z
	a5 = q
	a6 = N
	a7 = u
	a8 = U
	a9 = r
	ba = Y
	bb = A
	bc = ac
	bd = af
	be = ag
	bf = v
	bg = Z
	bh = s
	bi = V
	bj = D
	bk = E
	bl = ad
	bm = ae
	bn = w
	bo = W
	bp = O
	bq = P
	br = X
	goto c
dM:
	qv = 1
	qw = f + qv
	if x != qv {
		goto g6
	}
	yC = ce + 37
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(yC)
	bu = qw
	goto f
g7:
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(x)
	yD = int32(uint32(x) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(yD)
	yE = ce + 39
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(yE)
	bu = f + 3
	goto f
g6:
	if x != 65536 {
		goto g7
	}
	yB = ce + 33
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(yB)
	bu = qw
	goto f
dN:
	if x == 1 {
		aB = ab
		aC = l
		aD = B
		aE = F
		aF = g
		aG = G
		aH = H
		aI = I
		aJ = J
		aK = K
		aL = aq
		aM = y
		ay = d
		aN = k
		aO = c
		aP = b
		aQ = f
		aR = ar
		aS = bW
		aT = ax
		aU = e
		aV = bX
		aW = L
		aX = S
		aY = j
		aZ = C
		a0 = p
		a1 = T
		a2 = t
		a3 = n
		a4 = z
		a5 = q
		a6 = N
		a7 = u
		a8 = U
		a9 = r
		ba = Y
		bb = A
		bc = ac
		bd = af
		be = ag
		bf = v
		bg = Z
		bh = s
		bi = V
		bj = D
		bk = E
		bl = ad
		bm = ae
		bn = w
		bo = W
		bp = O
		bq = P
		br = X
		goto c
	}
	if x != 65536 {
		qx = x - 1
		*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(qx)
		yG = ce + 39
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(yG)
		yH = int32(uint32(qx) >> 8)
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(yH)
		bu = c + 3
		goto f
	}
	yF = ce + 35
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(yF)
	bu = f + 1
	goto f
dO:
	if bz != 0 {
		goto g8
	}
g9:
	bY = bz + jG
	goto av
g8:
	base.MemoryCopy(m, jG, b+68, bz)
	goto g9
dP:
	yK = ce + 33
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(yK)
	bu = bY + 1
	goto f
dQ:
	yL = ce + 37
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(yL)
	bu = bY + 1
	goto f
dR:
	if bz != 0 {
		goto ha
	}
hb:
	bD = bz + bu
	bE = f
	bF = bW
	bG = e
	bH = bX
	bI = v
	goto d
ha:
	base.MemoryCopy(m, bu, b+68, bz)
	goto hb
dS:
	bD = bu + 1
	bE = f
	bF = bW
	bG = e
	bH = bX
	bI = v
	goto d
dE:
	qz = P + av<<2
	goto dF
dw:
	qC = 114
	goto dx
dy:
	qE = qD
	goto dz
dA:
	jJ = qF
	goto dB
dC:
	jK = -2
	goto dD
du:
	qL = qK
	goto dv
dp:
	qP = qO
	goto dq
dr:
	fI = qP
	goto ds
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i + 4
	qQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	qR = 16
	qS = int32(uint32(qQ) >> (uint(qR) % 32))
	if av != qR {
		goto hc
	}
	if qS == 0 {
		yW = 13
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(yW)
		dl = c + 1
		dm = jM
		dn = e
		cA = fI
		goto i
	}
hc:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(qQ)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(qS)
	qT = 16
	if av == qT {
		goto hd
	}
	qU = 15
he:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(qU)
	dl = c + 3
	dm = jM
	dn = e
	cA = fI
	goto i
hd:
	qU = qT
	goto he
J:
	switch by&65535 - 1 {
	case 0:
		dL = av
		goto v
	default:
		fJ = av
	case 3, 4:
		goto hf
	case 13:
		goto hg
	}
O:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(fJ)
	dl = c + 1
	dm = jM
	dn = e
	cA = fI
	goto i
v:
	yZ = *(*int32)(unsafe.Add(a, uint32(d)+168))
	if yZ != 0 {
		fJ = dL
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = 1
	fJ = dL
	goto O
hf:
	if j&131072 == 0 {
		dL = av
		goto v
	}
	if l&1024 != 0 {
		dL = av
		goto v
	}
	if av == 4 {
		goto hh
	}
	qW = 170
hi:
	dL = qW
	goto v
hg:
	yY = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = yY | 4194304
	if n != 0 {
		goto hj
	}
	qV = 13
hk:
	fJ = qV
	goto O
hj:
	qV = av
	goto hk
hh:
	qW = 169
	goto hi
dj:
	y3 = *(*int32)(unsafe.Add(a, uint32(jN<<2)+uint32(_consts[8])))
	if uint32(y3) < 128 {
		bZ = cf
		c7 = fK
		cw = j
		b9 = z
		goto n
	}
	goto dk
dl:
	q0 = qZ
	goto dm
dn:
	q1 = -2
	goto do
dd:
	fL = -1
	goto de
di:
	*(*int32)(unsafe.Add(a, uint32(k))) = rg + e
	ai = b
	aj = fL
	goto a
aK:
	ck = ab
	lW = l
	lX = B
	lY = F
	lZ = g
	ma = G
	mb = H
	mc = I
	md = J
	me = K
	mf = y
	hO = d
	mg = k
	cE = rj & 65535
	hP = i + 4
	e2 = b
	hQ = rk
	mh = fL
	bQ = rq
	mi = rl
	mj = N
	mk = rm
	e3 = U
	ml = rn
	mm = ro
	mn = rp
	hR = V
	mo = E
	hS = W
	mp = O
	mq = P
	hT = X
	goto a2
hl:
	zd = 120
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(zd)
	ri = c - t
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(ri)
	ze = int32(uint32(ri) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(ze)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	zf = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	rj = zf
	rk = e
	rl = c
	rm = fR
	rn = fO
	ro = fP
	rp = fQ
	rq = c + 3
	goto aK
dg:
	rh = 3
	zc = *(*int32)(unsafe.Add(a, uint32(B)))
	rj = ra
	rk = e + rh
	rl = t
	rm = u
	rn = r
	ro = A
	rp = s
	rq = zc + G + rh
	goto aK
df:
	y5 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if y5 != 120 {
		goto hm
	}
	if h != r {
		goto aL
	}
	if ap != s {
		goto aL
	}
	jO = u
	fM = A
	fN = r
hn:
	q5 = -2
	q6 = -3
	q7 = base.B2i32(uint32(q6) < uint32(fN)) & base.B2i32(uint32(q6) < uint32(az)) & base.B2i32(uint32(h) < uint32(q5))
	if q7 != 0 {
		goto ho
	}
	jP = az
hp:
	if (jP^jO)&-3 != 0 {
		fO = fN
		fP = fM
		fQ = s
		fR = q5
		goto aM
	}
	if q7 != 0 {
		goto hq
	}
	q8 = aA
hr:
	if fM != q8 {
		goto hs
	}
	q9 = jP | jO
ht:
	fO = fN
	fP = fM
	fQ = s
	fR = q9
aM:
	y6 = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	if y6<<16 == -2147418112 {
		goto hl
	}
	jQ = c - t
	dM = t
hu:
	y7 = int32(*(*uint8)(unsafe.Add(a, uint32(dM)+2)))
	y8 = int32(*(*uint8)(unsafe.Add(a, uint32(dM)+1)))
	jR = 8
	y9 = jQ<<(uint(jR)%32) | int32(uint32(jQ&65280)>>(uint(jR)%32))
	*(*uint16)(unsafe.Add(a, uint32(dM)+1)) = uint16(y9)
	jS = y7 | y8<<(uint(jR)%32)
	if jS != 0 {
		jQ = jS
		dM = dM - jS
		goto hu
	}
	rb = fO
	rc = fR
	rd = fP
	re = fQ
	goto dh
hm:
	fO = h
	fP = aA
	fQ = ap
	fR = az
	goto aM
aL:
	q2 = base.B2i32(uint32(r) < 4294967294) & base.B2i32(4294967293 < uint32(u))
	if q2 != 0 {
		goto hv
	}
	q3 = u
hw:
	if q2 != 0 {
		goto hx
	}
	q4 = A
hy:
	jO = q3
	fM = q4
	fN = -2
	goto hn
hv:
	q3 = r
	goto hw
hx:
	q4 = s
	goto hy
ho:
	jP = h
	goto hp
hq:
	q8 = ap
	goto hr
hs:
	q9 = -2
	goto ht
dc:
	rz = 135
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(rz)
	dR = rz
	goto an
c9:
	jV = dR + 5
	goto da
db:
	switch cX&255 - 139 {
	case 0, 5:
		goto hz
	default:
	}
	zn = cX + 1
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(zn)
	zo = 124
	*(*uint8)(unsafe.Add(a, uint32(fS))) = uint8(zo)
	jX = bN
hA:
	if jT != 0 {
		goto hB
	}
hC:
	if 2 <= uint32(bU) {
		cg = jX
		fT = dN
		fU = dO
		fV = dP
		fW = dQ
		fX = bL
		goto al
	}
	aB = ab
	aC = l
	aD = B
	aE = F
	aF = g
	aG = G
	aH = H
	aI = I
	aJ = J
	aK = K
	aL = aq
	aM = y
	ay = d
	aN = k
	aO = jX
	aP = b
	aQ = dN
	aR = ar
	aS = dO
	aT = ax
	aU = dP
	aV = dQ
	aW = L
	aX = S
	aY = j
	aZ = C
	a0 = p
	a1 = T
	a2 = t
	a3 = n
	a4 = z
	a5 = q
	a6 = N
	a7 = u
	a8 = U
	a9 = r
	ba = Y
	bb = A
	bc = ac
	bd = af
	be = ag
	bf = bL
	bg = Z
	bh = s
	bi = V
	bj = D
	bk = E
	bl = ad
	bm = ae
	bn = w
	bo = W
	bp = O
	bq = P
	br = X
	goto c
hz:
	rA = 0 - ry
	rB = 3 - rA
	if rB != 0 {
		goto hD
	}
hE:
	if cX&255 == 139 {
		goto hF
	}
	rC = -115
hG:
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(rC)
	rD = 6
	jW = rD - rA
	*(*uint8)(unsafe.Add(a, uint32(bN)+5)) = uint8(jW)
	rE = int32(uint32(jW) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bN)+4)) = uint8(rE)
	zm = 124
	*(*uint8)(unsafe.Add(a, uint32(bN)+3)) = uint8(zm)
	*(*uint8)(unsafe.Add(a, uint32(bC)+2)) = uint8(jW)
	*(*uint8)(unsafe.Add(a, uint32(bC)+1)) = uint8(rE)
	jX = bN + rD
	goto hA
hD:
	base.MemoryCopy(m, bC+3, bC, rB)
	goto hE
hF:
	rC = -120
	goto hG
hB:
	zp = 153
	*(*uint8)(unsafe.Add(a, uint32(jT))) = uint8(zp)
	goto hC
w:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dT
	b8 = dT
	goto H
c8:
	zv = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+2)))
	zw = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+1)))
	dT = zv + (b7 + zw<<8)
	goto w
c7:
	dT = b7 + 33
	goto w
c5:
	zt = int32(*(*uint8)(unsafe.Add(a, uint32(rF)+uint32(_consts[10]))))
	dS = b7 + zt
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dS
	if n == 0 {
		b8 = dS
		goto H
	}
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(dS-1))))
	if uint32(rI) < 192 {
		b8 = dS
		goto H
	}
	zu = int32(*(*uint8)(unsafe.Add(a, uint32(rI&63)+uint32(_consts[11]))))
	dT = dS + zu
	goto w
c6:
	zr = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	rG = 2
	zs = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+3)))
	if uint32((zs-15)&255) < uint32(rG) {
		goto hH
	}
	rH = 0
hI:
	dT = zr + (b7 + rH)
	goto w
hH:
	rH = rG
	goto hI
am:
	if fY != 0 {
		goto hJ
	}
hK:
	zx = 133
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(zx)
	zy = 121
	*(*uint8)(unsafe.Add(a, uint32(cg)+3)) = uint8(zy)
	fZ = fY + 3
	*(*uint8)(unsafe.Add(a, uint32(cg)+5)) = uint8(fZ)
	jY = 8
	zz = int32(uint32(fZ) >> (uint(jY) % 32))
	*(*uint8)(unsafe.Add(a, uint32(cg)+4)) = uint8(zz)
	zA = *(*int32)(unsafe.Add(a, uint32(b)+132))
	zB = fZ<<(uint(jY)%32) | int32(uint32(fZ&65280)>>(uint(jY)%32))
	*(*uint16)(unsafe.Add(a, uint32(zA)+1)) = uint16(zB)
	aB = ab
	aC = l
	aD = B
	aE = F
	aF = g
	aG = G
	aH = H
	aI = I
	aJ = J
	aK = K
	aL = aq
	aM = y
	ay = d
	aN = k
	aO = cg + 6
	aP = b
	aQ = fT
	aR = ar
	aS = fU
	aT = ax
	aU = fV
	aV = fW
	aW = L
	aX = S
	aY = j
	aZ = C
	a0 = p
	a1 = T
	a2 = t
	a3 = n
	a4 = z
	a5 = q
	a6 = N
	a7 = u
	a8 = U
	a9 = r
	ba = Y
	bb = A
	bc = ac
	bd = af
	be = ag
	bf = fX
	bg = Z
	bh = s
	bi = V
	bj = D
	bk = E
	bl = ad
	bm = ae
	bn = w
	bo = W
	bp = O
	bq = P
	br = X
	goto c
hJ:
	base.MemoryCopy(m, b8+3, b8, fY)
	goto hK
c0:
	if bw == -2146172928 {
		goto hL
	}
hM:
	*(*int32)(unsafe.Add(a, uint32(g))) = 115
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = cm
	ai = b
	aj = 0
	goto a
aN:
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(j1)
	zF = 147
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(zF)
	zG = int32(uint32(j1) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(zG)
	ct = 3
	cu = cm
	goto h
aO:
	j1 = 65535
	goto aN
hN:
	if dU != 0 {
		j1 = dU
		goto aN
	}
	goto aO
hL:
	if uint32(b4) < 2 {
		goto aO
	}
	rP = 1
	rQ = b4 - rP
	f2 = cm + rP
	rR = 0
hO:
	zD = int32(*(*uint8)(unsafe.Add(a, uint32(f2+nH))))
	dU = zD + rR*10 - 48
	if 65536 <= uint32(dU) {
		goto hP
	}
	rS = 1
	rT = rQ - rS
	if rT != 0 {
		rQ = rT
		f2 = f2 + rS
		rR = dU
		goto hO
	}
	zE = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if uint32(dU) <= uint32(zE) {
		goto hN
	}
	goto hM
hP:
	*(*int32)(unsafe.Add(a, uint32(g))) = 161
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = f2
	ai = b
	aj = 0
	goto a
c1:
	rU = -109
	goto c2
c3:
	zH = int32(*(*uint16)(unsafe.Add(a, uint32(d)+88)))
	if zH != 0 {
		goto hQ
	}
hR:
	*(*int32)(unsafe.Add(a, uint32(g))) = 153
	zN = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = fj - zN
	r3 = 0
hS:
	if r3 == 0 {
		goto q
	}
	goto c4
hT:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = f3
	f4 = 1
	f5 = rY
hU:
	zO = *(*int32)(unsafe.Add(a, uint32(d)+136))
	rZ = 1
	zP = int32(*(*uint8)(unsafe.Add(a, uint32(f5)+1)))
	zQ = int32(*(*uint8)(unsafe.Add(a, uint32(f5))))
	f6 = zP | zQ<<8
	if 32 <= uint32(f6) {
		goto hV
	}
	r0 = rZ << (uint(f6) % 32)
hW:
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = zO | r0
	zR = *(*int32)(unsafe.Add(a, uint32(d)+132))
	if uint32(zR) < uint32(f6) {
		goto hX
	}
hY:
	zS = int32(*(*uint16)(unsafe.Add(a, uint32(d)+88)))
	if uint32(zS) <= uint32(f4+f3) {
		goto aP
	}
	zT = int32(*(*uint16)(unsafe.Add(a, uint32(d)+90)))
	r1 = f5 + zT
	r2 = r1 + 2
	zU = Fn637(m, fj, r2, b4)
	a = m.M
	if zU != 0 {
		goto aP
	}
	zV = int32(*(*uint8)(unsafe.Add(a, uint32(b4+r2))))
	if zV == 0 {
		f4 = f4 + 1
		f5 = r1
		goto hU
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = f4
	r3 = 1
	goto hS
hQ:
	zI = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dV = zI
	j3 = 0
hZ:
	zJ = Fn637(m, fj, dV+2, b4)
	a = m.M
	if zJ != 0 {
		goto aQ
	}
	zK = int32(*(*uint8)(unsafe.Add(a, uint32(b4+dV+2))))
	if zK != 0 {
		goto aQ
	}
	zL = int32(*(*uint16)(unsafe.Add(a, uint32(d)+88)))
	rX = zL
	rY = dV
	f3 = j3
h0:
	if uint32(f3) < uint32(rX&65535) {
		goto hT
	}
	goto hR
aQ:
	zM = int32(*(*uint16)(unsafe.Add(a, uint32(d)+90)))
	rV = dV + zM
	j4 = j3 + 1
	rW = int32(*(*uint16)(unsafe.Add(a, uint32(d)+88)))
	if uint32(j4) < uint32(rW) {
		dV = rV
		j3 = j4
		goto hZ
	}
	rX = rW
	rY = rV
	f3 = j4
	goto h0
hV:
	r0 = rZ
	goto hW
hX:
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = f6
	goto hY
cZ:
	sg = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if kf != 0 {
		goto h1
	}
	Al = *(*int32)(unsafe.Add(a, uint32(b)+88))
	sp = *(*int32)(unsafe.Add(a, uint32(b)+80))
	sq = -2
	Am = *(*int32)(unsafe.Add(a, uint32(b)+76))
	sr = ka & base.B2i32(uint32(sp) < uint32(sq)) & base.B2i32(uint32(Am) < uint32(sq))
	if sr != 0 {
		goto h2
	}
	ss = aA
h3:
	if sr != 0 {
		goto h4
	}
	st = az
h5:
	eb = ab
	ec = l
	ed = B
	ee = F
	ef = g
	eg = G
	eh = H
	ei = I
	ej = J
	ek = K
	el = h
	em = y
	en = d
	eo = k
	ep = sg
	cD = b
	eq = f
	er = ap
	es = st
	et = c5
	eu = e
	ev = ss
	ew = h
	ex = S
	ey = j
	ez = C
	eA = ch
	eB = ap
	eC = t
	eD = n
	eE = z
	eF = q
	eG = N
	eH = u
	eI = U
	eJ = r
	eK = Y
	eL = A
	eM = 0
	eN = az
	eO = aA
	eP = cv
	eQ = Z
	eR = s
	eS = V
	eT = D
	eU = E
	eV = ad
	eW = ae
	eX = w
	eY = W
	eZ = O
	e0 = P
	e1 = X
	goto l
h6:
	Ad = 149
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(Ad)
	if k != 0 {
		su = dW
		goto ai
	}
	Ae = *(*int32)(unsafe.Add(a, uint32(b)+132))
	d6 = Ae
	d7 = dW
	d8 = e
	d9 = ch
	ea = cv
	goto m
cU:
	z7 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+94)))
	z8 = z7 - 1
	*(*uint16)(unsafe.Add(a, uint32(d)+94)) = uint16(z8)
	c5 = dW
	goto E
cW:
	if f9 == 0 {
		goto h6
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 154
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = ch
	ai = b
	aj = 0
	goto a
cX:
	*(*int32)(unsafe.Add(a, uint32(g))) = 127
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = ch
	ai = b
	aj = 0
	goto a
cY:
	sf = -2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = sf
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = sf
	c5 = dW
	goto E
h1:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h != -1 {
		goto aR
	}
	if c6 == -1 {
		goto aR
	}
	kh = -2
	Af = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Ag = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Ah = base.B2i32(uint32(c6) < uint32(kh))
	if uint32(c6) < uint32(kh) {
		goto h7
	}
	sh = ap
h8:
	sj = c6
	dX = Af
	sk = kh
	sl = Ah
	sm = sh
h9:
	Aj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Ak = base.B2i32(uint32(dX) < 4294967294)
	if uint32(dX) < 4294967294 {
		goto ia
	}
	sn = aA
ib:
	if uint32(dX) < 4294967294 {
		goto ic
	}
	so = az
id:
	uE = sj
	uF = sg
	uG = sm
	uH = so
	uI = c5
	uJ = sn
	uK = sk
	uL = j
	uM = ch
	uN = ap
	uO = z
	uP = sl
	uQ = cv
	goto Z
aR:
	ki = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if 4294967293 < uint32(c6) {
		kj = ki
		goto aS
	}
	if uint32(ki) < 4294967294 {
		kj = ki
		goto aS
	}
	Ai = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Ai
	si = c6 | z3
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = si
	kj = si
aS:
	sj = h
	dX = kj
	sk = h
	sl = 0
	sm = ap
	goto h9
h7:
	sh = Ag
	goto h8
ia:
	sn = Aj
	goto ib
ic:
	so = dX
	goto id
h2:
	ss = Al
	goto h3
h4:
	st = sp
	goto h5
cT:
	*(*int32)(unsafe.Add(a, uint32(g))) = 120
	ai = b
	aj = 0
	goto a
cQ:
	sA = z
	goto cR
cM:
	kt = bZ
	sI = b0
	sJ = sC
	goto cO
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ky
	sR = -2
	if uint32(sR) <= uint32(h) {
		goto ie
	}
	sS = h
ig:
	lG = 0
	lH = e
	lI = sS
	goto C
ie:
	sS = sR
	goto ig
cw:
	kz = 1114111
	goto cx
ih:
	uo = *(*int32)(unsafe.Add(a, _consts[13]))
	if uo == -1 {
		ao = bs
		at = bv
		ah = bt
		am = as
		au = al
		goto b
	}
	up = 9769520
	gF = uo
ii:
	uq = gF
	ur = up
ij:
	us = uq + 1
	gG = ur + 4
	kZ = *(*int32)(unsafe.Add(a, uint32(gG)))
	if us == kZ {
		uq = us
		ur = gG
		goto ij
	}
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = gF
	ut = *(*int32)(unsafe.Add(a, uint32(gG-4)))
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = ut
	Co = Fn612(m, b+96, b+92, da, l, d, gF, ut)
	a = m.M
	if kZ != -1 {
		up = gG
		gF = kZ
		goto ii
	}
	ao = bs
	at = bv
	ah = bt
	am = as
	au = al
	goto b
ik:
	gE = *(*int32)(unsafe.Add(a, _consts[13]))
	if gE != 0 {
		goto il
	}
im:
	kW = 9769524
	un = gE
in:
	kX = un + 1
	dd = *(*int32)(unsafe.Add(a, uint32(kW)))
	if kX != dd {
		goto io
	}
ip:
	kW = kW + 4
	un = dd
	goto in
iq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dZ + 1
	uh = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	if tx == 16 {
		goto ir
	}
	ui = 4
is:
	*(*uint8)(unsafe.Add(a, uint32(dZ))) = uint8(ui)
	uj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	kV = 1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = uj + kV
	Ck = int32(uint32(uh) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(uj))) = uint8(Ck)
	uk = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = uk + kV
	*(*uint8)(unsafe.Add(a, uint32(uk))) = uint8(uh)
	ao = cx + 8
	at = db
	ah = bt
	am = kV
	au = al
	goto b
cz:
	kA = base.B2i32(b1 == -2145583104)
	sU = 0
	if base.B2i32(kA == sU)&base.B2i32(b1 != -2145648640) == sU {
		goto it
	}
	if 0 <= b1 {
		ci = b1
		cy = bs
		goto cA
	}
	if b1&-65536 != -2145910784 {
		goto iu
	}
	bv = db + 1
	tx = b1 & 65535
	switch tx - 6 {
	case 0:
		goto iv
	case 1:
		goto iw
	case 2:
		goto ix
	case 3:
		goto iy
	case 4:
		goto iz
	case 5:
		goto iA
	default:
		ao = bs
		at = bv
		ah = bt
		am = as
		au = al
		goto b
	case 9, 10:
		goto iq
	case 12:
		goto iB
	case 13:
		goto iC
	case 14:
		goto ik
	case 15:
		goto ih
	}
it:
	kB = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	if 3 <= kB {
		goto iD
	}
	sV = 0
iE:
	if j&8 != 0 {
		goto iF
	}
	d0 = kB
iG:
	if base.B2i32(l&2048 == 0)&int32(uint32(j)>>17) != 0 {
		goto iH
	}
	kC = al
iI:
	kD = d0 * 12
	AC = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[14])))
	ge = q + AC
	Dc = *(*int64)(unsafe.Add(a, uint32(ge)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Dc
	Dd = *(*int64)(unsafe.Add(a, uint32(ge)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Dd
	De = *(*int64)(unsafe.Add(a, uint32(ge)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = De
	Df = *(*int64)(unsafe.Add(a, uint32(ge)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Df
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[15])))
	s3 = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[16])))
	if s3 < 0 {
		goto aT
	}
	s4 = s3 + q
	if kE < 0 {
		goto iJ
	}
	gg = -32
iK:
	kG = 32
	gh = b + kG + gg
	tb = gh + kG
	AJ = int32(*(*uint8)(unsafe.Add(a, uint32(tb))))
	gi = gg + s4
	AK = int32(*(*uint8)(unsafe.Add(a, uint32(gi+kG))))
	AL = AJ | AK
	*(*uint8)(unsafe.Add(a, uint32(tb))) = uint8(AL)
	tc = 33
	td = gh + tc
	AM = int32(*(*uint8)(unsafe.Add(a, uint32(td))))
	AN = int32(*(*uint8)(unsafe.Add(a, uint32(gi+tc))))
	AO = AM | AN
	*(*uint8)(unsafe.Add(a, uint32(td))) = uint8(AO)
	te = 34
	tf = gh + te
	AP = int32(*(*uint8)(unsafe.Add(a, uint32(tf))))
	AQ = int32(*(*uint8)(unsafe.Add(a, uint32(gi+te))))
	AR = AP | AQ
	*(*uint8)(unsafe.Add(a, uint32(tf))) = uint8(AR)
	tg = 35
	th = gh + tg
	AS = int32(*(*uint8)(unsafe.Add(a, uint32(th))))
	AT = int32(*(*uint8)(unsafe.Add(a, uint32(gi+tg))))
	AU = AS | AT
	*(*uint8)(unsafe.Add(a, uint32(th))) = uint8(AU)
	ti = gg + 4
	if ti != 0 {
		gg = ti
		goto iK
	}
aT:
	tj = kE >> 31
	switch tj ^ -1 + (tj ^ kE) {
	case 0:
		goto iL
	case 1:
		goto iM
	default:
	}
aU:
	if b1 != -2145583104 {
		goto iN
	}
	gm = 0
iO:
	kI = b + 96 + gm
	Bb = int32(*(*uint8)(unsafe.Add(a, uint32(kI))))
	ts = 32
	tt = b + ts + gm
	Bc = int32(*(*uint8)(unsafe.Add(a, uint32(tt))))
	tu = -1
	Bd = Bb | (Bc ^ tu)
	*(*uint8)(unsafe.Add(a, uint32(kI))) = uint8(Bd)
	kJ = 1
	tv = kI + kJ
	Be = int32(*(*uint8)(unsafe.Add(a, uint32(tv))))
	Bf = int32(*(*uint8)(unsafe.Add(a, uint32(tt+kJ))))
	Bg = Be | (Bf ^ tu)
	*(*uint8)(unsafe.Add(a, uint32(tv))) = uint8(Bg)
	tw = gm + 2
	if tw != ts {
		gm = tw
		goto iO
	}
	kK = kJ
	kL = as
	kM = kC
aV:
	ao = cx + 8
	at = kK
	ah = kA
	am = kL
	au = kM
	goto b
iD:
	sV = kB
	goto iE
iF:
	d0 = sV
	goto iG
iH:
	if uint32(d0-8) <= 2 {
		goto iP
	}
	if n != 0 {
		goto iQ
	}
	s2 = 0
iR:
	kC = s2 | al
	goto iI
iP:
	sW = 1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dZ + sW
	if b1 == -2145583104 {
		goto iS
	}
	sX = 3
iT:
	*(*uint8)(unsafe.Add(a, uint32(dZ))) = uint8(sX)
	sY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = sY + 1
	if d0 == 9 {
		goto iU
	}
	sZ = 16
iV:
	if d0 == 8 {
		goto iW
	}
	s0 = sZ
iX:
	*(*uint8)(unsafe.Add(a, uint32(sY))) = uint8(s0)
	s1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s1 + 1
	AB = 0
	*(*uint8)(unsafe.Add(a, uint32(s1))) = uint8(AB)
	kK = db
	kL = sW
	kM = al
	goto aV
iS:
	sX = 4
	goto iT
iU:
	sZ = 15
	goto iV
iW:
	s0 = 14
	goto iX
iQ:
	s2 = kA
	goto iR
iJ:
	gf = 0
iY:
	s5 = 32
	kF = b + s5 + gf
	AD = int32(*(*uint8)(unsafe.Add(a, uint32(kF))))
	s6 = gf + s4
	AE = int32(*(*uint8)(unsafe.Add(a, uint32(s6))))
	s7 = -1
	AF = AD & (AE ^ s7)
	*(*uint8)(unsafe.Add(a, uint32(kF))) = uint8(AF)
	s8 = 1
	s9 = kF + s8
	AG = int32(*(*uint8)(unsafe.Add(a, uint32(s9))))
	AH = int32(*(*uint8)(unsafe.Add(a, uint32(s6+s8))))
	AI = AG & (AH ^ s7)
	*(*uint8)(unsafe.Add(a, uint32(s9))) = uint8(AI)
	ta = gf + 2
	if ta != s5 {
		gf = ta
		goto iY
	}
	goto aT
iM:
	AX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	AY = AX & 127
	*(*uint8)(unsafe.Add(a, uint32(b)+43)) = uint8(AY)
	goto aU
iL:
	AV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	AW = AV & 195
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(AW)
	goto aU
iN:
	gj = -32
iZ:
	gk = b + 96 + gj
	kH = 32
	tk = gk + kH
	AZ = int32(*(*uint8)(unsafe.Add(a, uint32(tk))))
	gl = b + kH + gj
	A0 = int32(*(*uint8)(unsafe.Add(a, uint32(gl+kH))))
	A1 = AZ | A0
	*(*uint8)(unsafe.Add(a, uint32(tk))) = uint8(A1)
	tl = 33
	tm = gk + tl
	A2 = int32(*(*uint8)(unsafe.Add(a, uint32(tm))))
	A3 = int32(*(*uint8)(unsafe.Add(a, uint32(gl+tl))))
	A4 = A2 | A3
	*(*uint8)(unsafe.Add(a, uint32(tm))) = uint8(A4)
	tn = 34
	to = gk + tn
	A5 = int32(*(*uint8)(unsafe.Add(a, uint32(to))))
	A6 = int32(*(*uint8)(unsafe.Add(a, uint32(gl+tn))))
	A7 = A5 | A6
	*(*uint8)(unsafe.Add(a, uint32(to))) = uint8(A7)
	tp = 35
	tq = gk + tp
	A8 = int32(*(*uint8)(unsafe.Add(a, uint32(tq))))
	A9 = int32(*(*uint8)(unsafe.Add(a, uint32(gl+tp))))
	Ba = A8 | A9
	*(*uint8)(unsafe.Add(a, uint32(tq))) = uint8(Ba)
	tr = gj + 4
	if tr != 0 {
		gj = tr
		goto iZ
	}
	kK = 1
	kL = as
	kM = kC
	goto aV
iu:
	*(*int32)(unsafe.Add(a, uint32(g))) = 189
	ai = b
	aj = 0
	goto a
iB:
	gC = *(*int32)(unsafe.Add(a, _consts[17]))
	if gC != 0 {
		goto i0
	}
i1:
	kS = 9769444
	ue = gC
i2:
	kT = ue + 1
	dc = *(*int32)(unsafe.Add(a, uint32(kS)))
	if kT != dc {
		goto i3
	}
i4:
	kS = kS + 4
	ue = dc
	goto i2
iC:
	t6 = *(*int32)(unsafe.Add(a, _consts[17]))
	if t6 == -1 {
		ao = bs
		at = bv
		ah = bt
		am = as
		au = al
		goto b
	}
	t7 = 9769440
	gA = t6
i5:
	t8 = gA
	t9 = t7
i6:
	ua = t8 + 1
	gB = t9 + 4
	kR = *(*int32)(unsafe.Add(a, uint32(gB)))
	if ua == kR {
		t8 = ua
		t9 = gB
		goto i6
	}
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = gA
	ub = *(*int32)(unsafe.Add(a, uint32(gB-4)))
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = ub
	B9 = Fn612(m, b+96, b+92, da, l, d, gA, ub)
	a = m.M
	if kR != -1 {
		t7 = gB
		gA = kR
		goto i5
	}
	ao = bs
	at = bv
	ah = bt
	am = as
	au = al
	goto b
ix:
	gz = 0
i7:
	kP = b + 96 + gz
	B3 = int32(*(*uint8)(unsafe.Add(a, uint32(kP))))
	t2 = gz + q
	B4 = int32(*(*uint8)(unsafe.Add(a, uint32(t2))))
	t3 = -1
	B5 = B3 | (B4 ^ t3)
	*(*uint8)(unsafe.Add(a, uint32(kP))) = uint8(B5)
	kQ = 1
	t4 = kP + kQ
	B6 = int32(*(*uint8)(unsafe.Add(a, uint32(t4))))
	B7 = int32(*(*uint8)(unsafe.Add(a, uint32(t2+kQ))))
	B8 = B6 | (B7 ^ t3)
	*(*uint8)(unsafe.Add(a, uint32(t4))) = uint8(B8)
	t5 = gz + 2
	if t5 != 32 {
		gz = t5
		goto i7
	}
	ao = bs
	at = bv
	ah = kQ
	am = as
	au = al
	goto b
iy:
	gw = -32
i8:
	gx = b + 96 + gw
	tT = 32
	tU = gx + tT
	BR = int32(*(*uint8)(unsafe.Add(a, uint32(tU))))
	gy = gw + q
	BS = int32(*(*uint8)(unsafe.Add(a, uint32(gy+tT))))
	BT = BR | BS
	*(*uint8)(unsafe.Add(a, uint32(tU))) = uint8(BT)
	tV = 33
	tW = gx + tV
	BU = int32(*(*uint8)(unsafe.Add(a, uint32(tW))))
	BV = int32(*(*uint8)(unsafe.Add(a, uint32(gy+tV))))
	BW = BU | BV
	*(*uint8)(unsafe.Add(a, uint32(tW))) = uint8(BW)
	tX = 34
	tY = gx + tX
	BX = int32(*(*uint8)(unsafe.Add(a, uint32(tY))))
	BY = int32(*(*uint8)(unsafe.Add(a, uint32(gy+tX))))
	BZ = BX | BY
	*(*uint8)(unsafe.Add(a, uint32(tY))) = uint8(BZ)
	tZ = 35
	t0 = gx + tZ
	B0 = int32(*(*uint8)(unsafe.Add(a, uint32(t0))))
	B1 = int32(*(*uint8)(unsafe.Add(a, uint32(gy+tZ))))
	B2 = B0 | B1
	*(*uint8)(unsafe.Add(a, uint32(t0))) = uint8(B2)
	t1 = gw + 4
	if t1 != 0 {
		gw = t1
		goto i8
	}
	ao = bs
	at = bv
	ah = bt
	am = as
	au = al
	goto b
iz:
	gv = 0
i9:
	kO = b + 96 + gv
	BL = int32(*(*uint8)(unsafe.Add(a, uint32(kO))))
	tO = gv + q
	BM = int32(*(*uint8)(unsafe.Add(a, uint32(tO+160))))
	tP = -1
	BN = BL | (BM ^ tP)
	*(*uint8)(unsafe.Add(a, uint32(kO))) = uint8(BN)
	tQ = 1
	tR = kO + tQ
	BO = int32(*(*uint8)(unsafe.Add(a, uint32(tR))))
	BP = int32(*(*uint8)(unsafe.Add(a, uint32(tO+161))))
	BQ = BO | (BP ^ tP)
	*(*uint8)(unsafe.Add(a, uint32(tR))) = uint8(BQ)
	tS = gv + 2
	if tS != 32 {
		gv = tS
		goto i9
	}
	ao = bs
	at = bv
	ah = tQ
	am = as
	au = al
	goto b
iA:
	gs = -32
ja:
	gt = b + 96 + gs
	tJ = gt + 32
	Bz = int32(*(*uint8)(unsafe.Add(a, uint32(tJ))))
	gu = gs + q
	BA = int32(*(*uint8)(unsafe.Add(a, uint32(gu+192))))
	BB = Bz | BA
	*(*uint8)(unsafe.Add(a, uint32(tJ))) = uint8(BB)
	tK = gt + 33
	BC = int32(*(*uint8)(unsafe.Add(a, uint32(tK))))
	BD = int32(*(*uint8)(unsafe.Add(a, uint32(gu+193))))
	BE = BC | BD
	*(*uint8)(unsafe.Add(a, uint32(tK))) = uint8(BE)
	tL = gt + 34
	BF = int32(*(*uint8)(unsafe.Add(a, uint32(tL))))
	BG = int32(*(*uint8)(unsafe.Add(a, uint32(gu+194))))
	BH = BF | BG
	*(*uint8)(unsafe.Add(a, uint32(tL))) = uint8(BH)
	tM = gt + 35
	BI = int32(*(*uint8)(unsafe.Add(a, uint32(tM))))
	BJ = int32(*(*uint8)(unsafe.Add(a, uint32(gu+195))))
	BK = BI | BJ
	*(*uint8)(unsafe.Add(a, uint32(tM))) = uint8(BK)
	tN = gs + 4
	if tN != 0 {
		gs = tN
		goto ja
	}
	ao = bs
	at = bv
	ah = bt
	am = as
	au = al
	goto b
iv:
	gr = 0
jb:
	kN = b + 96 + gr
	Bt = int32(*(*uint8)(unsafe.Add(a, uint32(kN))))
	tE = gr + q
	Bu = int32(*(*uint8)(unsafe.Add(a, uint32(tE - -64))))
	tF = -1
	Bv = Bt | (Bu ^ tF)
	*(*uint8)(unsafe.Add(a, uint32(kN))) = uint8(Bv)
	tG = 1
	tH = kN + tG
	Bw = int32(*(*uint8)(unsafe.Add(a, uint32(tH))))
	Bx = int32(*(*uint8)(unsafe.Add(a, uint32(tE+65))))
	By = Bw | (Bx ^ tF)
	*(*uint8)(unsafe.Add(a, uint32(tH))) = uint8(By)
	tI = gr + 2
	if tI != 32 {
		gr = tI
		goto jb
	}
	ao = bs
	at = bv
	ah = tG
	am = as
	au = al
	goto b
iw:
	gn = -32
jc:
	ty = 96
	gp = b + ty + gn
	tz = gp + 32
	Bh = int32(*(*uint8)(unsafe.Add(a, uint32(tz))))
	gq = gn + q
	Bi = int32(*(*uint8)(unsafe.Add(a, uint32(gq+ty))))
	Bj = Bh | Bi
	*(*uint8)(unsafe.Add(a, uint32(tz))) = uint8(Bj)
	tA = gp + 33
	Bk = int32(*(*uint8)(unsafe.Add(a, uint32(tA))))
	Bl = int32(*(*uint8)(unsafe.Add(a, uint32(gq+97))))
	Bm = Bk | Bl
	*(*uint8)(unsafe.Add(a, uint32(tA))) = uint8(Bm)
	tB = gp + 34
	Bn = int32(*(*uint8)(unsafe.Add(a, uint32(tB))))
	Bo = int32(*(*uint8)(unsafe.Add(a, uint32(gq+98))))
	Bp = Bn | Bo
	*(*uint8)(unsafe.Add(a, uint32(tB))) = uint8(Bp)
	tC = gp + 35
	Bq = int32(*(*uint8)(unsafe.Add(a, uint32(tC))))
	Br = int32(*(*uint8)(unsafe.Add(a, uint32(gq+99))))
	Bs = Bq | Br
	*(*uint8)(unsafe.Add(a, uint32(tC))) = uint8(Bs)
	tD = gn + 4
	if tD != 0 {
		gn = tD
		goto jc
	}
	ao = bs
	at = bv
	ah = bt
	am = as
	au = al
	goto b
i0:
	uc = 0
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = uc
	ud = gC - 1
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = ud
	Ca = Fn612(m, b+96, b+92, da, l, d, uc, ud)
	a = m.M
	if gC == -1 {
		ao = bs
		at = bv
		ah = bt
		am = as
		au = al
		goto b
	}
	goto i1
i3:
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = kT
	Cb = base.B2i32(dc == -1)
	if dc == -1 {
		goto jd
	}
	kU = dc - 1
je:
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = kU
	Cc = Fn612(m, b+96, b+92, da, l, d, kT, kU)
	a = m.M
	if dc == -1 {
		ao = bs
		at = bv
		ah = bt
		am = as
		au = al
		goto b
	}
	goto i4
jd:
	kU = kz
	goto je
cB:
	Ce = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = Ce | 2048
	goto cC
cD:
	uf = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	if uf != -2147155968 {
		goto jf
	}
	Cg = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	gD = Cg
	ug = cy + 12
jg:
	switch gD - 10 {
	case 0, 3:
		goto jh
	default:
	}
ji:
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = gD
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = ci
	Ci = Fn612(m, b+96, b+92, j, l, d, ci, gD)
	a = m.M
	ao = ug
	at = Ci + db
	ah = bt
	am = as
	au = al
	goto b
jf:
	gD = uf
	ug = cy + 8
	goto jg
jh:
	Ch = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = Ch | 2048
	goto ji
ir:
	ui = 3
	goto is
il:
	ul = 0
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = ul
	um = gE - 1
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = um
	Cl = Fn612(m, b+96, b+92, da, l, d, ul, um)
	a = m.M
	if gE == -1 {
		ao = bs
		at = bv
		ah = bt
		am = as
		au = al
		goto b
	}
	goto im
io:
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = kX
	Cm = base.B2i32(dd == -1)
	if dd == -1 {
		goto jj
	}
	kY = dd - 1
jk:
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = kY
	Cn = Fn612(m, b+96, b+92, da, l, d, kX, kY)
	a = m.M
	if dd == -1 {
		ao = bs
		at = bv
		ah = bt
		am = as
		au = al
		goto b
	}
	goto ip
jj:
	kY = kz
	goto jk
cE:
	k0 = sT
	goto cF
cG:
	gI = uw
	goto cH
cI:
	if ux != 0 {
		cz = bO
		goto j
	}
	if n == 0 {
		cz = bO
		goto j
	}
	if ah == 0 {
		cz = bO
		goto j
	}
	if bw == -2146566144 {
		cz = bO
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bO + 1
	Cq = 2
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(Cq)
	goto W
ci:
	uy = 30
	goto cj
ck:
	base.MemoryCopy(m, uz, b+68, dg)
	goto cl
cm:
	Ct = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = Ct | 2048
	goto cn
co:
	k3 = -2
	if uA == 0 {
		goto jl
	}
	if dg == 1 {
		goto jm
	}
	Cu = int32(*(*uint8)(unsafe.Add(a, uint32(k2-1))))
	Cv = *(*int32)(unsafe.Add(a, uint32(d)+160))
	k9 = b9
	la = k1
	lb = Cv
	lc = Cu
	ld = k3
	le = T
	goto ac
jl:
	uB = -2
	k4 = uB
	k5 = aA
	k6 = k3
	k7 = T
	k8 = uB
	goto ab
jm:
	k9 = b9
	la = k1
	lb = az
	lc = aA
	ld = k3
	le = T
	goto ac
cp:
	k4 = az
	k5 = aA
	k6 = h
	k7 = ap
	k8 = h
	goto ab
cq:
	uC = b9
	goto cr
cs:
	uD = cw
	goto ct
b7:
	lm = d1
	uY = b2
	uZ = uS
	goto b9
ce:
	ly = d3
	vc = b3
	vd = u6
	goto cg
b0:
	lD = vj | 4
	goto b1
b2:
	CS = lD | 2
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(CS)
	vk = *(*int32)(unsafe.Add(a, uint32(b)+92))
	vl = vk - bx
	if vl != 0 {
		goto jn
	}
jo:
	if bw != -2146566144 {
		goto aW
	}
	if am != 0 {
		goto aW
	}
	lE = 0
jp:
	d4 = b + 96 + lE
	CT = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	gO = -1
	CU = CT ^ gO
	*(*uint8)(unsafe.Add(a, uint32(d4))) = uint8(CU)
	vm = d4 + 1
	CV = int32(*(*uint8)(unsafe.Add(a, uint32(vm))))
	CW = CV ^ gO
	*(*uint8)(unsafe.Add(a, uint32(vm))) = uint8(CW)
	vn = d4 + 2
	CX = int32(*(*uint8)(unsafe.Add(a, uint32(vn))))
	CY = CX ^ gO
	*(*uint8)(unsafe.Add(a, uint32(vn))) = uint8(CY)
	vo = d4 + 3
	CZ = int32(*(*uint8)(unsafe.Add(a, uint32(vo))))
	C0 = CZ ^ gO
	*(*uint8)(unsafe.Add(a, uint32(vo))) = uint8(C0)
	vp = lE + 4
	if vp != 32 {
		lE = vp
		goto jp
	}
aW:
	Dg = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(bx)+24)) = Dg
	Dh = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(bx)+16)) = Dh
	Di = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(bx)+8)) = Di
	Dj = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(bx))) = Dj
	lF = vk + 32
	goto b3
jn:
	base.MemoryCopy(m, c+36, bx, vl)
	goto jo
bW:
	vs = 110
	goto bX
bY:
	gP = c + 1
	if bw == -2146566144 {
		goto jq
	}
aX:
	Dk = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(gP)+24)) = Dk
	Dl = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(gP)+16)) = Dl
	Dm = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(gP)+8)) = Dm
	Dn = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(gP))) = Dn
	goto bZ
jq:
	lJ = 0
jr:
	d5 = b + 96 + lJ
	C3 = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	gQ = -1
	C4 = C3 ^ gQ
	*(*uint8)(unsafe.Add(a, uint32(d5))) = uint8(C4)
	vt = d5 + 1
	C5 = int32(*(*uint8)(unsafe.Add(a, uint32(vt))))
	C6 = C5 ^ gQ
	*(*uint8)(unsafe.Add(a, uint32(vt))) = uint8(C6)
	vu = d5 + 2
	C7 = int32(*(*uint8)(unsafe.Add(a, uint32(vu))))
	C8 = C7 ^ gQ
	*(*uint8)(unsafe.Add(a, uint32(vu))) = uint8(C8)
	vv = d5 + 3
	C9 = int32(*(*uint8)(unsafe.Add(a, uint32(vv))))
	Da = C9 ^ gQ
	*(*uint8)(unsafe.Add(a, uint32(vv))) = uint8(Da)
	vw = lJ + 4
	if vw != 32 {
		lJ = vw
		goto jr
	}
	goto aX
	goto aX
}
func Fn8463(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bD, gD, gE, gF, b, gG, gH, gI, bE, c, gJ, gK, bF, gL, w, gM int32
	var gN, gO, gP, gQ, bG, bH, gR, x, gS, gT, gU, gV, gW, bI, bJ, gX int32
	var y, gY, gZ, g0, g1, g2, bK, g3, z, g4, g5, g6, g7, g8, bL, g9 int32
	var A, ha, hb, hc, hd, he, bM, bN, hf, B, hg, hh, hi, hj, hk, bO int32
	var hl, C, hm, hn, ho, hp, hq, bP, bQ, hr, D, hs, ht, hu, hv, hw int32
	var bR, hx, E, hy, hz, hA, hB, hC, bS, hD, F, hE, hF, hG, hH, hI int32
	var bT, hJ, G, hK, hL, hM, hN, hO, bU, hP, H, hQ, hR, hS, hT, hU int32
	var bV, hV, I, hW, hX, hY, hZ, h0, bW, h1, J, h2, h3, h4, h5, h6 int32
	var bX, h7, K, h8, h9, ia, ib, ic, bY, id, L, ie, ig, ih, ii, ij int32
	var bZ, ik, N, il, im, in, io, ip, b0, iq, O, ir, is, it, iu, iv int32
	var b1, iw, P, ix, iy, iz, iA, iB, b2, iC, Q, iD, iE, iF, iG, iH int32
	var b3, iI, R, iJ, iK, iL, iM, iN, b4, iO, S, iP, iQ, iR, iS, iT int32
	var b5, b6, iU, T, iV, iW, iX, iY, iZ, b7, i0, U, i1, i2, i3, i4 int32
	var i5, b8, i6, V, i7, i8, i9, ja, jb, b9, ca, jc, W, jd, je, jf int32
	var jg, jh, cb, ji, X, jj, jk, jl, jm, jn, cc, jo, Y, jp, jq, jr int32
	var js, jt, cd, ju, Z, jv, jw, jx, jy, jz, ce, jA, aa, jB, jC, jD int32
	var jE, jF, cf, jG, ab, jH, jI, jJ, jK, jL, cg, jM, ac, jN, jO, jP int32
	var jQ, jR, ch, jS, ad, jT, jU, jV, jW, jX, ci, jY, ae, jZ, j0, j1 int32
	var j2, j3, cj, j4, af, j5, j6, j7, j8, j9, ck, ka, ag, kb, kc, kd int32
	var ke, kf, cl, kg, ah, kh, ki, kj, kk, kl, cm, km, ai, kn, ko, kp int32
	var kq, kr, cn, ks, aj, kt, ku, kv, kw, kx, co, ky, ak, kz, kA, kB int32
	var kC, kD, cp, kE, al, kF, kG, kH, kI, kJ, cq, cr, kK, am, kL, kM int32
	var kN, kO, kP, cs, kQ, an, kR, kS, kT, kU, kV, ct, kW, ao, kX, kY int32
	var kZ, k0, k1, cu, cv, k2, ap, k3, k4, k5, k6, k7, cw, k8, aq, k9 int32
	var la, lb, lc, ld, cx, le, ar, lf, lg, lh, li, lj, cy, lk, as, ll int32
	var lm, ln, lo, lp, cz, lq, at, lr, ls, lt, lu, lv, cA, lw, au, lx int32
	var ly, lz, lA, lB, cB, lC, av, lD, lE, lF, lG, lH, cC, lI, aw, lJ int32
	var lK, lL, lM, lN, cD, lO, ax, lP, lQ, lR, lS, lT, cE, lU, ay, lV int32
	var lW, lX, lY, lZ, cF, l2, az, l3, l4, l5, l6, l7, cG, l8, aA, l9 int32
	var ma, mb, mc, md, cH, me, aB, mf, mg, mh, mi, mj, cI, mk, aC, ml int32
	var mm, mn, mo, mp, cJ, mq, aD, mr, ms, mt, mu, mv, cK, mw, aE, mx int32
	var my, mz, mA, mB, cL, mC, aF, mD, mE, mF, mG, mH, cM, mI, aG, mJ int32
	var mK, mL, mM, mN, cN, mO, aH, mP, mQ, mR, mS, mT, cO, mU, aI, mV int32
	var mW, mX, mY, mZ, cP, m0, aJ, m1, m2, m3, m4, m5, cQ, m6, aK, m7 int32
	var m8, m9, na, nb, cR, nc, aL, nd, ne, nf, ng, nh, cS, ni, aM, nj int32
	var nk, nl, nm, nn, cT, no, aN, np, nq, nr, ns, nt, cU, nu, aO, nv int32
	var nw, nx, ny, nz, cV, nA, aP, nB, nC, nD, nE, nF, cW, nG, aQ, nH int32
	var nI, nJ, nK, nL, cX, nM, aR, nN, nO, nP, nQ, nR, cY, nS, aS, nT int32
	var nU, nV, nW, nX, cZ, nY, aT, nZ, n0, n1, n2, n3, c0, n4, aU, n5 int32
	var n6, n7, n8, n9, c1, oa, aV, ob, oc, od, oe, of, c2, c3, og, aW int32
	var oh, oi, oj, ok, ol, c4, om, aX, on, oo, op, oq, or, c5, os, aY int32
	var ot, ou, ov, ow, ox, c6, oy, aZ, oz, oA, oB, oC, oD, c7, c8, oE int32
	var a0, oF, oG, oH, oI, oJ, c9, oK, a1, oL, oM, oN, oO, oP, da, oQ int32
	var a2, oR, oS, oT, oU, oV, db, dc, oW, a3, oX, oY, oZ, o0, o1, dd int32
	var o2, a4, o3, o4, o5, o6, o7, de, o8, a5, o9, pa, pb, pc, pd, df int32
	var pe, a6, pf, pg, ph, pi, pj, dg, pk, a7, pl, pm, pn, po, pp, dh int32
	var di, pq, a8, pr, ps, pt, pu, pv, dj, pw, a9, px, py, pz, pA, pB int32
	var dk, pC, ba, pD, pE, pF, pG, pH, dl, pI, bb, pJ, pK, pL, pM, pN int32
	var dm, pO, bc, pP, pQ, pR, pS, pT, dn, pU, bd, pV, pW, pX, pY, pZ int32
	var do, p0, be, p1, p2, p3, p4, p5, dp, p6, bf, p7, p8, p9, qa, qb int32
	var dq, qc, bg, qd, qe, qf, qg, qh, dr, qi, bh, qj, qk, ql, qm, qn int32
	var ds, qo, bi, qp, qq, qr, qs, qt, dt, qu, bj, qv, qw, qx, qy, qz int32
	var du, qA, bk, qB, qC, qD, qE, qF, dv, dw, qG, bl, qH, qI, qJ, qK int32
	var qL, dx, qM, bm, qN, qO, qP, qQ, qR, dy, bn, bo, qS, dz, qT, qU int32
	var bp, qV, qW, qX, qY, qZ, dA, q0, bq, q1, q2, q3, q4, q5, dB, q6 int32
	var br, q7, q8, q9, ra, rb, dC, e, rc, dD, rd, re, rf, rg, rh, ri int32
	var dE, f, rj, dF, rk, rl, rm, rn, ro, rp, dG, g, rq, dH, rr, rs int32
	var rt, ru, rv, dI, i, rw, dJ, rx, ry, rz, rA, dK, j, rB, dL, rC int32
	var rD, rE, rF, dM, h, rG, dN, rH, rI, rJ, rK, rL, rM, dO, rN, rO int32
	var rP, dP, bs, rQ, dQ, dR, rR, dS, rS, rT, dT, rU, rV, dU, rW, rX int32
	var rY, rZ, r0, r1, r2, r3, r4, r5, r6, r7, r8, r9, dV, sa, sb, dW int32
	var sc, dX, o, sd, dY, dZ, se, d0, sf, l, sg, bt, sh, si, sj, sk int32
	var sl, d1, sm, sn, d2, so, p, sp, d3, d4, sq, d5, sr, n, ss, bu int32
	var st, su, sv, sw, sx, d6, sy, sz, d7, sA, q, sB, d8, d9, sC, ea int32
	var sD, d, sE, bv, sF, sG, sH, sI, sJ, sK, eb, sL, sM, sN, bw, sO int32
	var ec, ed, sP, ee, sQ, sR, sS, ef, sT, sU, sV, eg, bx, sW, eh, ei int32
	var sX, ej, sY, sZ, s0, ek, s1, s2, el, s3, em, r, s4, en, eo, s5 int32
	var ep, s6, k, s7, by, s8, s9, ta, tb, tc, eq, td, te, er, tf, s int32
	var tg, bz, es, th, et, ti, tj, tk, eu, tl, tm, tn, ev, to, tp, ew int32
	var tq, ex, t, tr, bA, ey, ts, ez, tt, tu, tv, eA, tw, tx, ty, eB int32
	var tz, tA, eC, tB, eD, u, tC, bB, eE, tD, eF, tE, tF, tG, eG, tH int32
	var tI, tJ, eH, tK, tL, eI, tM, eJ, v, tN, bC, eK, tO, eL, tP, tQ int32
	var tR, eM, tS, tT, tU, tV, tW int32
	var eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2 int64
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi int64
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy int64
	var fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO int64
	var fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4 int64
	var f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk int64
	var gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, tX, gz, gA int64
	var gB, gC, tY, tZ, t0, t1, t2, t3, t4, t5, t6, t7, t8, t9, ua, ub int64
	var uc, ud, ue int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gN, gT, gZ, g5, hb, hh, hn, ht, hz, hL, hR, hX, h3, h9, ig, im
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = is, iy, iE, iK, iQ, iW, i2, i8, je, jk, jq, jw, jC, jI, jO, jU
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = j0, j6, kc, ki, ko, ku, kA, kG, kM, kS, kY, k4, la, lg, lm, ls
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ly, lE, lK, lQ, lW, l4, ma, mg, mm, ms, my, mE, mK, mQ, mW, m2
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = m8, ne, nk, nq, nw, nC, nI, nO, nU, n0, n6, oc, oi, oo, ou, oA
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = oG, oM, oS, oY, o4, pa, pg, pm, ps, py, pE, pK, pQ, pW, p2, p8
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = qe, qk, qq, qw, qC, qI, qO, qW, q2, q8, rf, rm, rs, rx, rC, rJ
	_, _, _, _, _, _ = rX, r6, sh, st, sG, s8
	bD = 0
	gD = 25635148
	base.MemoryCopy(m, gD, int32(23223184), int32(104))
	*(*int32)(unsafe.Add(a, _consts[18])) = 6674
	*(*int32)(unsafe.Add(a, _consts[19])) = 6675
	*(*int32)(unsafe.Add(a, _consts[20])) = 6676
	*(*int32)(unsafe.Add(a, _consts[21])) = 6677
	*(*int32)(unsafe.Add(a, _consts[22])) = 32
	*(*int32)(unsafe.Add(a, _consts[23])) = 6678
	*(*int32)(unsafe.Add(a, _consts[24])) = 6679
	*(*int32)(unsafe.Add(a, _consts[25])) = 6680
	*(*int32)(unsafe.Add(a, _consts[26])) = 6681
	*(*int32)(unsafe.Add(a, _consts[27])) = bD
	gE = *(*int32)(unsafe.Add(a, _consts[28]))
	gF = m.G0
	b = gF - 3968
	m.G0 = b
	base.MemoryFill(m, b+3636, bD, int32(332))
	gG = *(*int32)(unsafe.Add(a, _consts[29]))
	gH = m.T0[gG].(func(*base.Module, int32, int32, int32) int32)(m, 8780262, 10, 1)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = 23107216
	*(*int32)(unsafe.Add(a, uint32(b)+3876)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+3640)) = gH
	bE = 0
	c = Fn9623(m, b+3636, bE, bE)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+912)) = gE
	Fn9624(m, c, 1, b+912)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3624)) = 4
	bF = 1
	*(*int32)(unsafe.Add(a, uint32(b)+3616)) = bF
	gL = *(*int32)(unsafe.Add(a, _consts[29]))
	w = m.T0[gL].(func(*base.Module, int32, int32, int32) int32)(m, 9106574, 6, bF)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	eN = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = eN
	gN = Fn9648(m, c, w, b+3616, 1, 0, b+904)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if gP&64 != 0 {
		goto b
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(w)))
	bG = gQ - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = bG
	if bG != 0 {
		goto b
	}
	Fn28045(m, w)
	a = m.M
b:
	bH = 4
	*(*int32)(unsafe.Add(a, uint32(b)+3600)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+3592)) = 2
	gR = *(*int32)(unsafe.Add(a, _consts[29]))
	x = m.T0[gR].(func(*base.Module, int32, int32, int32) int32)(m, 9084197, bH, 1)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	eO = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = eO
	gT = Fn9648(m, c, x, b+3592, 1, 0, b+896)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if gV&64 != 0 {
		goto c
	}
	gW = *(*int32)(unsafe.Add(a, uint32(x)))
	bI = gW - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = bI
	if bI != 0 {
		goto c
	}
	Fn28045(m, x)
	a = m.M
c:
	bJ = 4
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = bJ
	gX = *(*int32)(unsafe.Add(a, _consts[29]))
	y = m.T0[gX].(func(*base.Module, int32, int32, int32) int32)(m, 9043612, 9, 1)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	eP = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = eP
	gZ = Fn9648(m, c, y, b+3568, 1, 0, b+888)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if g1&64 != 0 {
		goto d
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(y)))
	bK = g2 - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = bK
	if bK != 0 {
		goto d
	}
	Fn28045(m, y)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b)+3552)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+3544)) = 8
	g3 = *(*int32)(unsafe.Add(a, _consts[29]))
	z = m.T0[g3].(func(*base.Module, int32, int32, int32) int32)(m, 9105594, 9, 1)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	eQ = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = eQ
	g5 = Fn9648(m, c, z, b+3544, 1, 0, b+880)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if g7&64 != 0 {
		goto e
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(z)))
	bL = g8 - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = bL
	if bL != 0 {
		goto e
	}
	Fn28045(m, z)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(b)+3528)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+3520)) = 16
	g9 = *(*int32)(unsafe.Add(a, _consts[29]))
	A = m.T0[g9].(func(*base.Module, int32, int32, int32) int32)(m, 9010576, 6, 1)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	eR = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = eR
	hb = Fn9648(m, c, A, b+3520, 1, 0, b+872)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if hd&64 != 0 {
		goto f
	}
	he = *(*int32)(unsafe.Add(a, uint32(A)))
	bM = he - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = bM
	if bM != 0 {
		goto f
	}
	Fn28045(m, A)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+3504)) = 4
	bN = 1
	*(*int32)(unsafe.Add(a, uint32(b)+3496)) = bN
	hf = *(*int32)(unsafe.Add(a, _consts[29]))
	B = m.T0[hf].(func(*base.Module, int32, int32, int32) int32)(m, 9107815, 9, bN)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	eS = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = eS
	hh = Fn9648(m, c, B, b+3496, 1, 0, b+864)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if hj&64 != 0 {
		goto g
	}
	hk = *(*int32)(unsafe.Add(a, uint32(B)))
	bO = hk - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = bO
	if bO != 0 {
		goto g
	}
	Fn28045(m, B)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+3480)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+3472)) = 2
	hl = *(*int32)(unsafe.Add(a, _consts[29]))
	C = m.T0[hl].(func(*base.Module, int32, int32, int32) int32)(m, 9058829, 8, 1)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	eT = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = eT
	hn = Fn9648(m, c, C, b+3472, 1, 0, b+856)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if hp&64 != 0 {
		goto h
	}
	hq = *(*int32)(unsafe.Add(a, uint32(C)))
	bP = hq - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = bP
	if bP != 0 {
		goto h
	}
	Fn28045(m, C)
	a = m.M
h:
	bQ = 4
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = bQ
	hr = *(*int32)(unsafe.Add(a, _consts[29]))
	D = m.T0[hr].(func(*base.Module, int32, int32, int32) int32)(m, 9124219, 13, 1)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	eU = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = eU
	ht = Fn9648(m, c, D, b+3448, 1, 0, b+848)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if hv&64 != 0 {
		goto i
	}
	hw = *(*int32)(unsafe.Add(a, uint32(D)))
	bR = hw - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = bR
	if bR != 0 {
		goto i
	}
	Fn28045(m, D)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(b)+3432)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+3424)) = 8
	hx = *(*int32)(unsafe.Add(a, _consts[29]))
	E = m.T0[hx].(func(*base.Module, int32, int32, int32) int32)(m, 9125678, 12, 1)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	eV = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = eV
	hz = Fn9648(m, c, E, b+3424, 1, 0, b+840)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if hB&64 != 0 {
		goto j
	}
	hC = *(*int32)(unsafe.Add(a, uint32(E)))
	bS = hC - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = bS
	if bS != 0 {
		goto j
	}
	Fn28045(m, E)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+3408)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+3400)) = 16
	hD = *(*int32)(unsafe.Add(a, _consts[29]))
	F = m.T0[hD].(func(*base.Module, int32, int32, int32) int32)(m, 9040411, 13, 1)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	eW = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = eW
	hF = Fn9648(m, c, F, b+3400, 2049, 0, b+832)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if hH&64 != 0 {
		goto k
	}
	hI = *(*int32)(unsafe.Add(a, uint32(F)))
	bT = hI - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = bT
	if bT != 0 {
		goto k
	}
	Fn28045(m, F)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+3384)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+3376)) = 32
	hJ = *(*int32)(unsafe.Add(a, _consts[29]))
	G = m.T0[hJ].(func(*base.Module, int32, int32, int32) int32)(m, 9123447, 12, 1)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	eX = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = eX
	hL = Fn9648(m, c, G, b+3376, 1, 0, b+824)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if hN&64 != 0 {
		goto l
	}
	hO = *(*int32)(unsafe.Add(a, uint32(G)))
	bU = hO - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = bU
	if bU != 0 {
		goto l
	}
	Fn28045(m, G)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+3360)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = 8192
	hP = *(*int32)(unsafe.Add(a, _consts[29]))
	H = m.T0[hP].(func(*base.Module, int32, int32, int32) int32)(m, 9105591, 12, 1)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	eY = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = eY
	hR = Fn9648(m, c, H, b+3352, 1, 0, b+816)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if hT&64 != 0 {
		goto m
	}
	hU = *(*int32)(unsafe.Add(a, uint32(H)))
	bV = hU - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = bV
	if bV != 0 {
		goto m
	}
	Fn28045(m, H)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+3328)) = 256
	hV = *(*int32)(unsafe.Add(a, _consts[29]))
	I = m.T0[hV].(func(*base.Module, int32, int32, int32) int32)(m, 9085891, 8, 1)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	eZ = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = eZ
	hX = Fn9648(m, c, I, b+3328, 1, 0, b+808)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if hZ&64 != 0 {
		goto n
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(I)))
	bW = h0 - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = bW
	if bW != 0 {
		goto n
	}
	Fn28045(m, I)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = 512
	h1 = *(*int32)(unsafe.Add(a, _consts[29]))
	J = m.T0[h1].(func(*base.Module, int32, int32, int32) int32)(m, 9084968, 10, 1)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	e0 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = e0
	h3 = Fn9648(m, c, J, b+3304, 1, 0, b+800)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if h5&64 != 0 {
		goto o
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(J)))
	bX = h6 - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = bX
	if bX != 0 {
		goto o
	}
	Fn28045(m, J)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+3280)) = 0
	h7 = *(*int32)(unsafe.Add(a, _consts[29]))
	K = m.T0[h7].(func(*base.Module, int32, int32, int32) int32)(m, 9040305, 12, 1)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	e1 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = e1
	h9 = Fn9648(m, c, K, b+3280, 1, 0, b+792)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if ib&64 != 0 {
		goto p
	}
	ic = *(*int32)(unsafe.Add(a, uint32(K)))
	bY = ic - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = bY
	if bY != 0 {
		goto p
	}
	Fn28045(m, K)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+3264)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+3256)) = 64
	id = *(*int32)(unsafe.Add(a, _consts[29]))
	L = m.T0[id].(func(*base.Module, int32, int32, int32) int32)(m, 9017861, 10, 1)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	e2 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = e2
	ig = Fn9648(m, c, L, b+3256, 1, 0, b+784)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if ii&64 != 0 {
		goto q
	}
	ij = *(*int32)(unsafe.Add(a, uint32(L)))
	bZ = ij - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = bZ
	if bZ != 0 {
		goto q
	}
	Fn28045(m, L)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+3240)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+3232)) = 128
	ik = *(*int32)(unsafe.Add(a, _consts[29]))
	N = m.T0[ik].(func(*base.Module, int32, int32, int32) int32)(m, 9030060, 13, 1)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	e3 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = e3
	im = Fn9648(m, c, N, b+3232, 1, 0, b+776)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	io = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if io&64 != 0 {
		goto r
	}
	ip = *(*int32)(unsafe.Add(a, uint32(N)))
	b0 = ip - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = b0
	if b0 != 0 {
		goto r
	}
	Fn28045(m, N)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+3216)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+3208)) = 2048
	iq = *(*int32)(unsafe.Add(a, _consts[29]))
	O = m.T0[iq].(func(*base.Module, int32, int32, int32) int32)(m, 9162766, 12, 1)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	e4 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = e4
	is = Fn9648(m, c, O, b+3208, 1, 0, b+768)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if iu&64 != 0 {
		goto s
	}
	iv = *(*int32)(unsafe.Add(a, uint32(O)))
	b1 = iv - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = b1
	if b1 != 0 {
		goto s
	}
	Fn28045(m, O)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+3192)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = 4096
	iw = *(*int32)(unsafe.Add(a, _consts[29]))
	P = m.T0[iw].(func(*base.Module, int32, int32, int32) int32)(m, 9167005, 12, 1)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	e5 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = e5
	iy = Fn9648(m, c, P, b+3184, 1, 0, b+760)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if iA&64 != 0 {
		goto t
	}
	iB = *(*int32)(unsafe.Add(a, uint32(P)))
	b2 = iB - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = b2
	if b2 != 0 {
		goto t
	}
	Fn28045(m, P)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+3160)) = 1073741824
	iC = *(*int32)(unsafe.Add(a, _consts[29]))
	Q = m.T0[iC].(func(*base.Module, int32, int32, int32) int32)(m, 9016963, 16, 1)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	e6 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = e6
	iE = Fn9648(m, c, Q, b+3160, 1, 0, b+752)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if iG&64 != 0 {
		goto u
	}
	iH = *(*int32)(unsafe.Add(a, uint32(Q)))
	b3 = iH - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b3
	if b3 != 0 {
		goto u
	}
	Fn28045(m, Q)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+3144)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+3136)) = -1
	iI = *(*int32)(unsafe.Add(a, _consts[29]))
	R = m.T0[iI].(func(*base.Module, int32, int32, int32) int32)(m, 9027040, 10, 1)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	e7 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = e7
	iK = Fn9648(m, c, R, b+3136, 1, 0, b+744)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if iM&64 != 0 {
		goto v
	}
	iN = *(*int32)(unsafe.Add(a, uint32(R)))
	b4 = iN - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = b4
	if b4 != 0 {
		goto v
	}
	Fn28045(m, R)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+3120)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = 0
	iO = *(*int32)(unsafe.Add(a, _consts[29]))
	S = m.T0[iO].(func(*base.Module, int32, int32, int32) int32)(m, 9108157, 8, 1)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	e8 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = e8
	iQ = Fn9648(m, c, S, b+3112, 1, 0, b+736)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if iS&64 != 0 {
		goto w
	}
	iT = *(*int32)(unsafe.Add(a, uint32(S)))
	b5 = iT - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = b5
	if b5 != 0 {
		goto w
	}
	Fn28045(m, S)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+3096)) = 4
	b6 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+3088)) = b6
	iU = *(*int32)(unsafe.Add(a, _consts[29]))
	T = m.T0[iU].(func(*base.Module, int32, int32, int32) int32)(m, 9087089, 9, b6)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	e9 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = e9
	iW = Fn9648(m, c, T, b+3088, 1, 0, b+728)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if iY&64 != 0 {
		goto x
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(T)))
	b7 = iZ - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = b7
	if b7 != 0 {
		goto x
	}
	Fn28045(m, T)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+3072)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+3064)) = 2
	i0 = *(*int32)(unsafe.Add(a, _consts[29]))
	U = m.T0[i0].(func(*base.Module, int32, int32, int32) int32)(m, 9202657, 11, 1)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	fa = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = fa
	i2 = Fn9648(m, c, U, b+3064, 1, 0, b+720)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if i4&64 != 0 {
		goto y
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(U)))
	b8 = i5 - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = b8
	if b8 != 0 {
		goto y
	}
	Fn28045(m, U)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = 3
	i6 = *(*int32)(unsafe.Add(a, _consts[29]))
	V = m.T0[i6].(func(*base.Module, int32, int32, int32) int32)(m, 9191269, 11, 1)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	fb = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = fb
	i8 = Fn9648(m, c, V, b+3040, 1, 0, b+712)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if ja&64 != 0 {
		goto z
	}
	jb = *(*int32)(unsafe.Add(a, uint32(V)))
	b9 = jb - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = b9
	if b9 != 0 {
		goto z
	}
	Fn28045(m, V)
	a = m.M
z:
	ca = 4
	*(*int32)(unsafe.Add(a, uint32(b)+3024)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = ca
	jc = *(*int32)(unsafe.Add(a, _consts[29]))
	W = m.T0[jc].(func(*base.Module, int32, int32, int32) int32)(m, 9187348, 11, 1)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	fc = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = fc
	je = Fn9648(m, c, W, b+3016, 1, 0, b+704)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if jg&64 != 0 {
		goto A
	}
	jh = *(*int32)(unsafe.Add(a, uint32(W)))
	cb = jh - 1
	*(*int32)(unsafe.Add(a, uint32(W))) = cb
	if cb != 0 {
		goto A
	}
	Fn28045(m, W)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = 5
	ji = *(*int32)(unsafe.Add(a, _consts[29]))
	X = m.T0[ji].(func(*base.Module, int32, int32, int32) int32)(m, 9179011, 11, 1)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	fd = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = fd
	jk = Fn9648(m, c, X, b+2992, 1, 0, b+696)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if jm&64 != 0 {
		goto B
	}
	jn = *(*int32)(unsafe.Add(a, uint32(X)))
	cc = jn - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = cc
	if cc != 0 {
		goto B
	}
	Fn28045(m, X)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+2976)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2968)) = 6
	jo = *(*int32)(unsafe.Add(a, _consts[29]))
	Y = m.T0[jo].(func(*base.Module, int32, int32, int32) int32)(m, 9117081, 10, 1)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	fe = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = fe
	jq = Fn9648(m, c, Y, b+2968, 1, 0, b+688)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	js = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	if js&64 != 0 {
		goto C
	}
	jt = *(*int32)(unsafe.Add(a, uint32(Y)))
	cd = jt - 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cd
	if cd != 0 {
		goto C
	}
	Fn28045(m, Y)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = 8
	ju = *(*int32)(unsafe.Add(a, _consts[29]))
	Z = m.T0[ju].(func(*base.Module, int32, int32, int32) int32)(m, 9106191, 10, 1)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	ff = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = ff
	jw = Fn9648(m, c, Z, b+2944, 1, 0, b+680)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if jy&64 != 0 {
		goto D
	}
	jz = *(*int32)(unsafe.Add(a, uint32(Z)))
	ce = jz - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ce
	if ce != 0 {
		goto D
	}
	Fn28045(m, Z)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+2928)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2920)) = 9
	jA = *(*int32)(unsafe.Add(a, _consts[29]))
	aa = m.T0[jA].(func(*base.Module, int32, int32, int32) int32)(m, 9182338, 12, 1)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	fg = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = fg
	jC = Fn9648(m, c, aa, b+2920, 1, 0, b+672)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	if jE&64 != 0 {
		goto E
	}
	jF = *(*int32)(unsafe.Add(a, uint32(aa)))
	cf = jF - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cf
	if cf != 0 {
		goto E
	}
	Fn28045(m, aa)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = 10
	jG = *(*int32)(unsafe.Add(a, _consts[29]))
	ab = m.T0[jG].(func(*base.Module, int32, int32, int32) int32)(m, 9117092, 17, 1)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	fh = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = fh
	jI = Fn9648(m, c, ab, b+2896, 1, 0, b+664)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if jK&64 != 0 {
		goto F
	}
	jL = *(*int32)(unsafe.Add(a, uint32(ab)))
	cg = jL - 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cg
	if cg != 0 {
		goto F
	}
	Fn28045(m, ab)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2872)) = 12
	jM = *(*int32)(unsafe.Add(a, _consts[29]))
	ac = m.T0[jM].(func(*base.Module, int32, int32, int32) int32)(m, 9191679, 8, 1)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	fi = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = fi
	jO = Fn9648(m, c, ac, b+2872, 1, 0, b+656)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+4)))
	if jQ&64 != 0 {
		goto G
	}
	jR = *(*int32)(unsafe.Add(a, uint32(ac)))
	ch = jR - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ch
	if ch != 0 {
		goto G
	}
	Fn28045(m, ac)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+2856)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = 14
	jS = *(*int32)(unsafe.Add(a, _consts[29]))
	ad = m.T0[jS].(func(*base.Module, int32, int32, int32) int32)(m, 9134639, 7, 1)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	fj = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = fj
	jU = Fn9648(m, c, ad, b+2848, 1, 0, b+648)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	if jW&64 != 0 {
		goto H
	}
	jX = *(*int32)(unsafe.Add(a, uint32(ad)))
	ci = jX - 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ci
	if ci != 0 {
		goto H
	}
	Fn28045(m, ad)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = 33
	jY = *(*int32)(unsafe.Add(a, _consts[29]))
	ae = m.T0[jY].(func(*base.Module, int32, int32, int32) int32)(m, 9191955, 8, 1)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	fk = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = fk
	j0 = Fn9648(m, c, ae, b+2824, 1, 0, b+640)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	if j2&64 != 0 {
		goto I
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	cj = j3 - 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cj
	if cj != 0 {
		goto I
	}
	Fn28045(m, ae)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+2808)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2800)) = 93
	j4 = *(*int32)(unsafe.Add(a, _consts[29]))
	af = m.T0[j4].(func(*base.Module, int32, int32, int32) int32)(m, 9119637, 7, 1)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	fl = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = fl
	j6 = Fn9648(m, c, af, b+2800, 1, 0, b+632)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+4)))
	if j8&64 != 0 {
		goto J
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(af)))
	ck = j9 - 1
	*(*int32)(unsafe.Add(a, uint32(af))) = ck
	if ck != 0 {
		goto J
	}
	Fn28045(m, af)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = 95
	ka = *(*int32)(unsafe.Add(a, _consts[29]))
	ag = m.T0[ka].(func(*base.Module, int32, int32, int32) int32)(m, 9008074, 5, 1)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	fm = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = fm
	kc = Fn9648(m, c, ag, b+2776, 1, 0, b+624)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+4)))
	if ke&64 != 0 {
		goto K
	}
	kf = *(*int32)(unsafe.Add(a, uint32(ag)))
	cl = kf - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cl
	if cl != 0 {
		goto K
	}
	Fn28045(m, ag)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2752)) = 18
	kg = *(*int32)(unsafe.Add(a, _consts[29]))
	ah = m.T0[kg].(func(*base.Module, int32, int32, int32) int32)(m, 9107177, 8, 1)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	fn = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = fn
	ki = Fn9648(m, c, ah, b+2752, 1, 0, b+616)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	if kk&64 != 0 {
		goto L
	}
	kl = *(*int32)(unsafe.Add(a, uint32(ah)))
	cm = kl - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cm
	if cm != 0 {
		goto L
	}
	Fn28045(m, ah)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+2736)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = 19
	km = *(*int32)(unsafe.Add(a, _consts[29]))
	ai = m.T0[km].(func(*base.Module, int32, int32, int32) int32)(m, 9166666, 7, 1)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	fo = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = fo
	ko = Fn9648(m, c, ai, b+2728, 1, 0, b+608)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	if kq&64 != 0 {
		goto M
	}
	kr = *(*int32)(unsafe.Add(a, uint32(ai)))
	cn = kr - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cn
	if cn != 0 {
		goto M
	}
	Fn28045(m, ai)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+2712)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2704)) = 97
	ks = *(*int32)(unsafe.Add(a, _consts[29]))
	aj = m.T0[ks].(func(*base.Module, int32, int32, int32) int32)(m, 9088070, 10, 1)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	fp = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = fp
	ku = Fn9648(m, c, aj, b+2704, 1, 0, b+600)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+4)))
	if kw&64 != 0 {
		goto N
	}
	kx = *(*int32)(unsafe.Add(a, uint32(aj)))
	co = kx - 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = co
	if co != 0 {
		goto N
	}
	Fn28045(m, aj)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+2688)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2680)) = 98
	ky = *(*int32)(unsafe.Add(a, _consts[29]))
	ak = m.T0[ky].(func(*base.Module, int32, int32, int32) int32)(m, 9121205, 7, 1)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	fq = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = fq
	kA = Fn9648(m, c, ak, b+2680, 1, 0, b+592)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+4)))
	if kC&64 != 0 {
		goto O
	}
	kD = *(*int32)(unsafe.Add(a, uint32(ak)))
	cp = kD - 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cp
	if cp != 0 {
		goto O
	}
	Fn28045(m, ak)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+2664)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2656)) = 0
	kE = *(*int32)(unsafe.Add(a, _consts[29]))
	al = m.T0[kE].(func(*base.Module, int32, int32, int32) int32)(m, 9086818, 5, 1)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	fr = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = fr
	kG = Fn9648(m, c, al, b+2656, 1, 0, b+584)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	if kI&64 != 0 {
		goto P
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(al)))
	cq = kJ - 1
	*(*int32)(unsafe.Add(a, uint32(al))) = cq
	if cq != 0 {
		goto P
	}
	Fn28045(m, al)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+2640)) = 4
	cr = 1
	*(*int32)(unsafe.Add(a, uint32(b)+2632)) = cr
	kK = *(*int32)(unsafe.Add(a, _consts[29]))
	am = m.T0[kK].(func(*base.Module, int32, int32, int32) int32)(m, 9086345, 12, cr)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	fs = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = fs
	kM = Fn9648(m, c, am, b+2632, 1, 0, b+576)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(am)+4)))
	if kO&64 != 0 {
		goto Q
	}
	kP = *(*int32)(unsafe.Add(a, uint32(am)))
	cs = kP - 1
	*(*int32)(unsafe.Add(a, uint32(am))) = cs
	if cs != 0 {
		goto Q
	}
	Fn28045(m, am)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+2616)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2608)) = 2
	kQ = *(*int32)(unsafe.Add(a, _consts[29]))
	an = m.T0[kQ].(func(*base.Module, int32, int32, int32) int32)(m, 9112872, 9, 1)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	ft = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ft
	kS = Fn9648(m, c, an, b+2608, 1, 0, b+568)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(an)+4)))
	if kU&64 != 0 {
		goto R
	}
	kV = *(*int32)(unsafe.Add(a, uint32(an)))
	ct = kV - 1
	*(*int32)(unsafe.Add(a, uint32(an))) = ct
	if ct != 0 {
		goto R
	}
	Fn28045(m, an)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = 3
	kW = *(*int32)(unsafe.Add(a, _consts[29]))
	ao = m.T0[kW].(func(*base.Module, int32, int32, int32) int32)(m, 9107269, 8, 1)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	fu = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = fu
	kY = Fn9648(m, c, ao, b+2584, 1, 0, b+560)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+4)))
	if k0&64 != 0 {
		goto S
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	cu = k1 - 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cu
	if cu != 0 {
		goto S
	}
	Fn28045(m, ao)
	a = m.M
S:
	cv = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2568)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+2560)) = cv
	k2 = *(*int32)(unsafe.Add(a, _consts[29]))
	ap = m.T0[k2].(func(*base.Module, int32, int32, int32) int32)(m, 9087496, 7, 1)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	fv = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = fv
	k4 = Fn9648(m, c, ap, b+2560, 1, 0, b+552)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+4)))
	if k6&64 != 0 {
		goto T
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	cw = k7 - 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cw
	if cw != 0 {
		goto T
	}
	Fn28045(m, ap)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+2544)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2536)) = 5
	k8 = *(*int32)(unsafe.Add(a, _consts[29]))
	aq = m.T0[k8].(func(*base.Module, int32, int32, int32) int32)(m, 9126625, 7, 1)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	fw = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = fw
	la = Fn9648(m, c, aq, b+2536, 1, 0, b+544)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+4)))
	if lc&64 != 0 {
		goto U
	}
	ld = *(*int32)(unsafe.Add(a, uint32(aq)))
	cx = ld - 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cx
	if cx != 0 {
		goto U
	}
	Fn28045(m, aq)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+2520)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2512)) = 6
	le = *(*int32)(unsafe.Add(a, _consts[29]))
	ar = m.T0[le].(func(*base.Module, int32, int32, int32) int32)(m, 9105525, 8, 1)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	fx = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = fx
	lg = Fn9648(m, c, ar, b+2512, 1, 0, b+536)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+4)))
	if li&64 != 0 {
		goto V
	}
	lj = *(*int32)(unsafe.Add(a, uint32(ar)))
	cy = lj - 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cy
	if cy != 0 {
		goto V
	}
	Fn28045(m, ar)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+2496)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = 7
	lk = *(*int32)(unsafe.Add(a, _consts[29]))
	as = m.T0[lk].(func(*base.Module, int32, int32, int32) int32)(m, 9127550, 6, 1)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	fy = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = fy
	lm = Fn9648(m, c, as, b+2488, 1, 0, b+528)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	if lo&64 != 0 {
		goto W
	}
	lp = *(*int32)(unsafe.Add(a, uint32(as)))
	cz = lp - 1
	*(*int32)(unsafe.Add(a, uint32(as))) = cz
	if cz != 0 {
		goto W
	}
	Fn28045(m, as)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2464)) = 8
	lq = *(*int32)(unsafe.Add(a, _consts[29]))
	at = m.T0[lq].(func(*base.Module, int32, int32, int32) int32)(m, 9124295, 12, 1)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	fz = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = fz
	ls = Fn9648(m, c, at, b+2464, 1, 0, b+520)
	a = m.M
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(at)+4)))
	if lu&64 != 0 {
		goto X
	}
	lv = *(*int32)(unsafe.Add(a, uint32(at)))
	cA = lv - 1
	*(*int32)(unsafe.Add(a, uint32(at))) = cA
	if cA != 0 {
		goto X
	}
	Fn28045(m, at)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+2448)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2440)) = 9
	lw = *(*int32)(unsafe.Add(a, _consts[29]))
	au = m.T0[lw].(func(*base.Module, int32, int32, int32) int32)(m, 9024727, 8, 1)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	fA = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = fA
	ly = Fn9648(m, c, au, b+2440, 1, 0, b+512)
	a = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(au)+4)))
	if lA&64 != 0 {
		goto Y
	}
	lB = *(*int32)(unsafe.Add(a, uint32(au)))
	cB = lB - 1
	*(*int32)(unsafe.Add(a, uint32(au))) = cB
	if cB != 0 {
		goto Y
	}
	Fn28045(m, au)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2416)) = 10
	lC = *(*int32)(unsafe.Add(a, _consts[29]))
	av = m.T0[lC].(func(*base.Module, int32, int32, int32) int32)(m, 9038928, 9, 1)
	a = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	fB = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = fB
	lE = Fn9648(m, c, av, b+2416, 1, 0, b+504)
	a = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(av)+4)))
	if lG&64 != 0 {
		goto Z
	}
	lH = *(*int32)(unsafe.Add(a, uint32(av)))
	cC = lH - 1
	*(*int32)(unsafe.Add(a, uint32(av))) = cC
	if cC != 0 {
		goto Z
	}
	Fn28045(m, av)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+2400)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2392)) = 11
	lI = *(*int32)(unsafe.Add(a, _consts[29]))
	aw = m.T0[lI].(func(*base.Module, int32, int32, int32) int32)(m, 9075292, 7, 1)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	fC = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fC
	lK = Fn9648(m, c, aw, b+2392, 1, 0, b+496)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+4)))
	if lM&64 != 0 {
		goto aa
	}
	lN = *(*int32)(unsafe.Add(a, uint32(aw)))
	cD = lN - 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cD
	if cD != 0 {
		goto aa
	}
	Fn28045(m, aw)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2368)) = 12
	lO = *(*int32)(unsafe.Add(a, _consts[29]))
	ax = m.T0[lO].(func(*base.Module, int32, int32, int32) int32)(m, 9075321, 10, 1)
	a = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	fD = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = fD
	lQ = Fn9648(m, c, ax, b+2368, 1, 0, b+488)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+4)))
	if lS&64 != 0 {
		goto ab
	}
	lT = *(*int32)(unsafe.Add(a, uint32(ax)))
	cE = lT - 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cE
	if cE != 0 {
		goto ab
	}
	Fn28045(m, ax)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+2352)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2344)) = 13
	lU = *(*int32)(unsafe.Add(a, _consts[29]))
	ay = m.T0[lU].(func(*base.Module, int32, int32, int32) int32)(m, 9131612, 7, 1)
	a = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	fE = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fE
	lW = Fn9648(m, c, ay, b+2344, 1, 0, b+480)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+4)))
	if lY&64 != 0 {
		goto ac
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	cF = lZ - 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cF
	if cF != 0 {
		goto ac
	}
	Fn28045(m, ay)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+2328)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2320)) = 14
	l2 = *(*int32)(unsafe.Add(a, _consts[29]))
	az = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, 9009356, 9, 1)
	a = m.M
	l3 = m.ExcPending
	if l3 != 0 {
		goto a
	}
	fF = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = fF
	l4 = Fn9648(m, c, az, b+2320, 1, 0, b+472)
	a = m.M
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(az)+4)))
	if l6&64 != 0 {
		goto ad
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(az)))
	cG = l7 - 1
	*(*int32)(unsafe.Add(a, uint32(az))) = cG
	if cG != 0 {
		goto ad
	}
	Fn28045(m, az)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+2304)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2296)) = 15
	l8 = *(*int32)(unsafe.Add(a, _consts[29]))
	aA = m.T0[l8].(func(*base.Module, int32, int32, int32) int32)(m, 9125667, 10, 1)
	a = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	fG = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = fG
	ma = Fn9648(m, c, aA, b+2296, 1, 0, b+464)
	a = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+4)))
	if mc&64 != 0 {
		goto ae
	}
	md = *(*int32)(unsafe.Add(a, uint32(aA)))
	cH = md - 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cH
	if cH != 0 {
		goto ae
	}
	Fn28045(m, aA)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = 16
	me = *(*int32)(unsafe.Add(a, _consts[29]))
	aB = m.T0[me].(func(*base.Module, int32, int32, int32) int32)(m, 9065272, 14, 1)
	a = m.M
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	fH = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = fH
	mg = Fn9648(m, c, aB, b+2272, 1, 0, b+456)
	a = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+4)))
	if mi&64 != 0 {
		goto af
	}
	mj = *(*int32)(unsafe.Add(a, uint32(aB)))
	cI = mj - 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cI
	if cI != 0 {
		goto af
	}
	Fn28045(m, aB)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = 17
	mk = *(*int32)(unsafe.Add(a, _consts[29]))
	aC = m.T0[mk].(func(*base.Module, int32, int32, int32) int32)(m, 9100584, 6, 1)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	fI = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = fI
	mm = Fn9648(m, c, aC, b+2248, 1, 0, b+448)
	a = m.M
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+4)))
	if mo&64 != 0 {
		goto ag
	}
	mp = *(*int32)(unsafe.Add(a, uint32(aC)))
	cJ = mp - 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cJ
	if cJ != 0 {
		goto ag
	}
	Fn28045(m, aC)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2224)) = 18
	mq = *(*int32)(unsafe.Add(a, _consts[29]))
	aD = m.T0[mq].(func(*base.Module, int32, int32, int32) int32)(m, 9084334, 8, 1)
	a = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	fJ = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = fJ
	ms = Fn9648(m, c, aD, b+2224, 1, 0, b+440)
	a = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+4)))
	if mu&64 != 0 {
		goto ah
	}
	mv = *(*int32)(unsafe.Add(a, uint32(aD)))
	cK = mv - 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cK
	if cK != 0 {
		goto ah
	}
	Fn28045(m, aD)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+2208)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = 19
	mw = *(*int32)(unsafe.Add(a, _consts[29]))
	aE = m.T0[mw].(func(*base.Module, int32, int32, int32) int32)(m, 9066223, 8, 1)
	a = m.M
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	fK = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = fK
	my = Fn9648(m, c, aE, b+2200, 1, 0, b+432)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+4)))
	if mA&64 != 0 {
		goto ai
	}
	mB = *(*int32)(unsafe.Add(a, uint32(aE)))
	cL = mB - 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cL
	if cL != 0 {
		goto ai
	}
	Fn28045(m, aE)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = 20
	mC = *(*int32)(unsafe.Add(a, _consts[29]))
	aF = m.T0[mC].(func(*base.Module, int32, int32, int32) int32)(m, 9085106, 11, 1)
	a = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	fL = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fL
	mE = Fn9648(m, c, aF, b+2176, 1, 0, b+424)
	a = m.M
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+4)))
	if mG&64 != 0 {
		goto aj
	}
	mH = *(*int32)(unsafe.Add(a, uint32(aF)))
	cM = mH - 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cM
	if cM != 0 {
		goto aj
	}
	Fn28045(m, aF)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+2160)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = 21
	mI = *(*int32)(unsafe.Add(a, _consts[29]))
	aG = m.T0[mI].(func(*base.Module, int32, int32, int32) int32)(m, 9043602, 9, 1)
	a = m.M
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	fM = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = fM
	mK = Fn9648(m, c, aG, b+2152, 1, 0, b+416)
	a = m.M
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+4)))
	if mM&64 != 0 {
		goto ak
	}
	mN = *(*int32)(unsafe.Add(a, uint32(aG)))
	cN = mN - 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cN
	if cN != 0 {
		goto ak
	}
	Fn28045(m, aG)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+2136)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = 22
	mO = *(*int32)(unsafe.Add(a, _consts[29]))
	aH = m.T0[mO].(func(*base.Module, int32, int32, int32) int32)(m, 9102985, 9, 1)
	a = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	fN = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fN
	mQ = Fn9648(m, c, aH, b+2128, 1, 0, b+408)
	a = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+4)))
	if mS&64 != 0 {
		goto al
	}
	mT = *(*int32)(unsafe.Add(a, uint32(aH)))
	cO = mT - 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = cO
	if cO != 0 {
		goto al
	}
	Fn28045(m, aH)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = 23
	mU = *(*int32)(unsafe.Add(a, _consts[29]))
	aI = m.T0[mU].(func(*base.Module, int32, int32, int32) int32)(m, 9123558, 10, 1)
	a = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	fO = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fO
	mW = Fn9648(m, c, aI, b+2104, 1, 0, b+400)
	a = m.M
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+4)))
	if mY&64 != 0 {
		goto am
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(aI)))
	cP = mZ - 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cP
	if cP != 0 {
		goto am
	}
	Fn28045(m, aI)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = 24
	m0 = *(*int32)(unsafe.Add(a, _consts[29]))
	aJ = m.T0[m0].(func(*base.Module, int32, int32, int32) int32)(m, 9065244, 14, 1)
	a = m.M
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	fP = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = fP
	m2 = Fn9648(m, c, aJ, b+2080, 1, 0, b+392)
	a = m.M
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+4)))
	if m4&64 != 0 {
		goto an
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	cQ = m5 - 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cQ
	if cQ != 0 {
		goto an
	}
	Fn28045(m, aJ)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2056)) = 25
	m6 = *(*int32)(unsafe.Add(a, _consts[29]))
	aK = m.T0[m6].(func(*base.Module, int32, int32, int32) int32)(m, 9010562, 9, 1)
	a = m.M
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	fQ = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = fQ
	m8 = Fn9648(m, c, aK, b+2056, 1, 0, b+384)
	a = m.M
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	na = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+4)))
	if na&64 != 0 {
		goto ao
	}
	nb = *(*int32)(unsafe.Add(a, uint32(aK)))
	cR = nb - 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cR
	if cR != 0 {
		goto ao
	}
	Fn28045(m, aK)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+2040)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2032)) = 26
	nc = *(*int32)(unsafe.Add(a, _consts[29]))
	aL = m.T0[nc].(func(*base.Module, int32, int32, int32) int32)(m, 9119457, 11, 1)
	a = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	fR = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = fR
	ne = Fn9648(m, c, aL, b+2032, 1, 0, b+376)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+4)))
	if ng&64 != 0 {
		goto ap
	}
	nh = *(*int32)(unsafe.Add(a, uint32(aL)))
	cS = nh - 1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cS
	if cS != 0 {
		goto ap
	}
	Fn28045(m, aL)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+2016)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2008)) = 27
	ni = *(*int32)(unsafe.Add(a, _consts[29]))
	aM = m.T0[ni].(func(*base.Module, int32, int32, int32) int32)(m, 9119469, 14, 1)
	a = m.M
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	fS = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fS
	nk = Fn9648(m, c, aM, b+2008, 1, 0, b+368)
	a = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+4)))
	if nm&64 != 0 {
		goto aq
	}
	nn = *(*int32)(unsafe.Add(a, uint32(aM)))
	cT = nn - 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cT
	if cT != 0 {
		goto aq
	}
	Fn28045(m, aM)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+1992)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1984)) = 28
	no = *(*int32)(unsafe.Add(a, _consts[29]))
	aN = m.T0[no].(func(*base.Module, int32, int32, int32) int32)(m, 9065259, 12, 1)
	a = m.M
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	fT = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fT
	nq = Fn9648(m, c, aN, b+1984, 1, 0, b+360)
	a = m.M
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+4)))
	if ns&64 != 0 {
		goto ar
	}
	nt = *(*int32)(unsafe.Add(a, uint32(aN)))
	cU = nt - 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = cU
	if cU != 0 {
		goto ar
	}
	Fn28045(m, aN)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+1968)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1960)) = 29
	nu = *(*int32)(unsafe.Add(a, _consts[29]))
	aO = m.T0[nu].(func(*base.Module, int32, int32, int32) int32)(m, 9106831, 8, 1)
	a = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	fU = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fU
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = fU
	nw = Fn9648(m, c, aO, b+1960, 1, 0, b+352)
	a = m.M
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+4)))
	if ny&64 != 0 {
		goto as
	}
	nz = *(*int32)(unsafe.Add(a, uint32(aO)))
	cV = nz - 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = cV
	if cV != 0 {
		goto as
	}
	Fn28045(m, aO)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+1944)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1936)) = 30
	nA = *(*int32)(unsafe.Add(a, _consts[29]))
	aP = m.T0[nA].(func(*base.Module, int32, int32, int32) int32)(m, 9082824, 7, 1)
	a = m.M
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	fV = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fV
	nC = Fn9648(m, c, aP, b+1936, 1, 0, b+344)
	a = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+4)))
	if nE&64 != 0 {
		goto at
	}
	nF = *(*int32)(unsafe.Add(a, uint32(aP)))
	cW = nF - 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cW
	if cW != 0 {
		goto at
	}
	Fn28045(m, aP)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = 31
	nG = *(*int32)(unsafe.Add(a, _consts[29]))
	aQ = m.T0[nG].(func(*base.Module, int32, int32, int32) int32)(m, 9133792, 18, 1)
	a = m.M
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	fW = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fW
	nI = Fn9648(m, c, aQ, b+1912, 1, 0, b+336)
	a = m.M
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+4)))
	if nK&64 != 0 {
		goto au
	}
	nL = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cX = nL - 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cX
	if cX != 0 {
		goto au
	}
	Fn28045(m, aQ)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = 32
	nM = *(*int32)(unsafe.Add(a, _consts[29]))
	aR = m.T0[nM].(func(*base.Module, int32, int32, int32) int32)(m, 9125079, 12, 1)
	a = m.M
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	fX = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fX
	nO = Fn9648(m, c, aR, b+1888, 1, 0, b+328)
	a = m.M
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+4)))
	if nQ&64 != 0 {
		goto av
	}
	nR = *(*int32)(unsafe.Add(a, uint32(aR)))
	cY = nR - 1
	*(*int32)(unsafe.Add(a, uint32(aR))) = cY
	if cY != 0 {
		goto av
	}
	Fn28045(m, aR)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+1872)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1864)) = 33
	nS = *(*int32)(unsafe.Add(a, _consts[29]))
	aS = m.T0[nS].(func(*base.Module, int32, int32, int32) int32)(m, 9091668, 14, 1)
	a = m.M
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	fY = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fY
	nU = Fn9648(m, c, aS, b+1864, 1, 0, b+320)
	a = m.M
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+4)))
	if nW&64 != 0 {
		goto aw
	}
	nX = *(*int32)(unsafe.Add(a, uint32(aS)))
	cZ = nX - 1
	*(*int32)(unsafe.Add(a, uint32(aS))) = cZ
	if cZ != 0 {
		goto aw
	}
	Fn28045(m, aS)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+1848)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1840)) = 34
	nY = *(*int32)(unsafe.Add(a, _consts[29]))
	aT = m.T0[nY].(func(*base.Module, int32, int32, int32) int32)(m, 9123076, 14, 1)
	a = m.M
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	fZ = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = fZ
	n0 = Fn9648(m, c, aT, b+1840, 1, 0, b+312)
	a = m.M
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+4)))
	if n2&64 != 0 {
		goto ax
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(aT)))
	c0 = n3 - 1
	*(*int32)(unsafe.Add(a, uint32(aT))) = c0
	if c0 != 0 {
		goto ax
	}
	Fn28045(m, aT)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+1824)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1816)) = 35
	n4 = *(*int32)(unsafe.Add(a, _consts[29]))
	aU = m.T0[n4].(func(*base.Module, int32, int32, int32) int32)(m, 9066168, 16, 1)
	a = m.M
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	f0 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f0
	n6 = Fn9648(m, c, aU, b+1816, 1, 0, b+304)
	a = m.M
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+4)))
	if n8&64 != 0 {
		goto ay
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(aU)))
	c1 = n9 - 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = c1
	if c1 != 0 {
		goto ay
	}
	Fn28045(m, aU)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+1800)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1792)) = 2
	oa = *(*int32)(unsafe.Add(a, _consts[29]))
	aV = m.T0[oa].(func(*base.Module, int32, int32, int32) int32)(m, 9010572, 10, 1)
	a = m.M
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	f1 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = f1
	oc = Fn9648(m, c, aV, b+1792, 1, 0, b+296)
	a = m.M
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+4)))
	if oe&64 != 0 {
		goto az
	}
	of = *(*int32)(unsafe.Add(a, uint32(aV)))
	c2 = of - 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = c2
	if c2 != 0 {
		goto az
	}
	Fn28045(m, aV)
	a = m.M
az:
	c3 = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1776)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+1768)) = c3
	og = *(*int32)(unsafe.Add(a, _consts[29]))
	aW = m.T0[og].(func(*base.Module, int32, int32, int32) int32)(m, 9066205, 17, 1)
	a = m.M
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	f2 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = f2
	oi = Fn9648(m, c, aW, b+1768, 1, 0, b+288)
	a = m.M
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+4)))
	if ok&64 != 0 {
		goto aA
	}
	ol = *(*int32)(unsafe.Add(a, uint32(aW)))
	c4 = ol - 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = c4
	if c4 != 0 {
		goto aA
	}
	Fn28045(m, aW)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+1752)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1744)) = 8
	om = *(*int32)(unsafe.Add(a, _consts[29]))
	aX = m.T0[om].(func(*base.Module, int32, int32, int32) int32)(m, 9066185, 19, 1)
	a = m.M
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	f3 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f3
	oo = Fn9648(m, c, aX, b+1744, 1, 0, b+280)
	a = m.M
	op = m.ExcPending
	if op != 0 {
		goto a
	}
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+4)))
	if oq&64 != 0 {
		goto aB
	}
	or = *(*int32)(unsafe.Add(a, uint32(aX)))
	c5 = or - 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = c5
	if c5 != 0 {
		goto aB
	}
	Fn28045(m, aX)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+1728)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1720)) = 16
	os = *(*int32)(unsafe.Add(a, _consts[29]))
	aY = m.T0[os].(func(*base.Module, int32, int32, int32) int32)(m, 9104200, 41, 1)
	a = m.M
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	f4 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = f4
	ou = Fn9648(m, c, aY, b+1720, 1, 0, b+272)
	a = m.M
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+4)))
	if ow&64 != 0 {
		goto aC
	}
	ox = *(*int32)(unsafe.Add(a, uint32(aY)))
	c6 = ox - 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = c6
	if c6 != 0 {
		goto aC
	}
	Fn28045(m, aY)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+1704)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1696)) = 0
	oy = *(*int32)(unsafe.Add(a, _consts[29]))
	aZ = m.T0[oy].(func(*base.Module, int32, int32, int32) int32)(m, 9042791, 9, 1)
	a = m.M
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	f5 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = f5
	oA = Fn9648(m, c, aZ, b+1696, 1, 0, b+264)
	a = m.M
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+4)))
	if oC&64 != 0 {
		goto aD
	}
	oD = *(*int32)(unsafe.Add(a, uint32(aZ)))
	c7 = oD - 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c7
	if c7 != 0 {
		goto aD
	}
	Fn28045(m, aZ)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+1680)) = 4
	c8 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+1672)) = c8
	oE = *(*int32)(unsafe.Add(a, _consts[29]))
	a0 = m.T0[oE].(func(*base.Module, int32, int32, int32) int32)(m, 9137247, 11, c8)
	a = m.M
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	f6 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = f6
	oG = Fn9648(m, c, a0, b+1672, 1, 0, b+256)
	a = m.M
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+4)))
	if oI&64 != 0 {
		goto aE
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(a0)))
	c9 = oJ - 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = c9
	if c9 != 0 {
		goto aE
	}
	Fn28045(m, a0)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = 2
	oK = *(*int32)(unsafe.Add(a, _consts[29]))
	a1 = m.T0[oK].(func(*base.Module, int32, int32, int32) int32)(m, 9044009, 13, 1)
	a = m.M
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	f7 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = f7
	oM = Fn9648(m, c, a1, b+1648, 1, 0, b+248)
	a = m.M
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+4)))
	if oO&64 != 0 {
		goto aF
	}
	oP = *(*int32)(unsafe.Add(a, uint32(a1)))
	da = oP - 1
	*(*int32)(unsafe.Add(a, uint32(a1))) = da
	if da != 0 {
		goto aF
	}
	Fn28045(m, a1)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = 3
	oQ = *(*int32)(unsafe.Add(a, _consts[29]))
	a2 = m.T0[oQ].(func(*base.Module, int32, int32, int32) int32)(m, 9014366, 10, 1)
	a = m.M
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	f8 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = f8
	oS = Fn9648(m, c, a2, b+1624, 1, 0, b+240)
	a = m.M
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+4)))
	if oU&64 != 0 {
		goto aG
	}
	oV = *(*int32)(unsafe.Add(a, uint32(a2)))
	db = oV - 1
	*(*int32)(unsafe.Add(a, uint32(a2))) = db
	if db != 0 {
		goto aG
	}
	Fn28045(m, a2)
	a = m.M
aG:
	dc = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = dc
	oW = *(*int32)(unsafe.Add(a, _consts[29]))
	a3 = m.T0[oW].(func(*base.Module, int32, int32, int32) int32)(m, 9044323, 12, 1)
	a = m.M
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	f9 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = f9
	oY = Fn9648(m, c, a3, b+1600, 1, 0, b+232)
	a = m.M
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+4)))
	if o0&64 != 0 {
		goto aH
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(a3)))
	dd = o1 - 1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dd
	if dd != 0 {
		goto aH
	}
	Fn28045(m, a3)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+1584)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1576)) = 5
	o2 = *(*int32)(unsafe.Add(a, _consts[29]))
	a4 = m.T0[o2].(func(*base.Module, int32, int32, int32) int32)(m, 9020307, 14, 1)
	a = m.M
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	ga = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ga
	o4 = Fn9648(m, c, a4, b+1576, 1, 0, b+224)
	a = m.M
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+4)))
	if o6&64 != 0 {
		goto aI
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(a4)))
	de = o7 - 1
	*(*int32)(unsafe.Add(a, uint32(a4))) = de
	if de != 0 {
		goto aI
	}
	Fn28045(m, a4)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+1560)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1552)) = 6
	o8 = *(*int32)(unsafe.Add(a, _consts[29]))
	a5 = m.T0[o8].(func(*base.Module, int32, int32, int32) int32)(m, 9191192, 10, 1)
	a = m.M
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	gb = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gb
	pa = Fn9648(m, c, a5, b+1552, 1, 0, b+216)
	a = m.M
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+4)))
	if pc&64 != 0 {
		goto aJ
	}
	pd = *(*int32)(unsafe.Add(a, uint32(a5)))
	df = pd - 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = df
	if df != 0 {
		goto aJ
	}
	Fn28045(m, a5)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = 7
	pe = *(*int32)(unsafe.Add(a, _consts[29]))
	a6 = m.T0[pe].(func(*base.Module, int32, int32, int32) int32)(m, 9092304, 15, 1)
	a = m.M
	pf = m.ExcPending
	if pf != 0 {
		goto a
	}
	gc = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = gc
	pg = Fn9648(m, c, a6, b+1528, 1, 0, b+208)
	a = m.M
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+4)))
	if pi&64 != 0 {
		goto aK
	}
	pj = *(*int32)(unsafe.Add(a, uint32(a6)))
	dg = pj - 1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dg
	if dg != 0 {
		goto aK
	}
	Fn28045(m, a6)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = 8
	pk = *(*int32)(unsafe.Add(a, _consts[29]))
	a7 = m.T0[pk].(func(*base.Module, int32, int32, int32) int32)(m, 9078295, 14, 1)
	a = m.M
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	gd = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gd
	pm = Fn9648(m, c, a7, b+1504, 1, 0, b+200)
	a = m.M
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	po = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+4)))
	if po&64 != 0 {
		goto aL
	}
	pp = *(*int32)(unsafe.Add(a, uint32(a7)))
	dh = pp - 1
	*(*int32)(unsafe.Add(a, uint32(a7))) = dh
	if dh != 0 {
		goto aL
	}
	Fn28045(m, a7)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+1488)) = 4
	di = 9
	*(*int32)(unsafe.Add(a, uint32(b)+1480)) = di
	pq = *(*int32)(unsafe.Add(a, _consts[29]))
	a8 = m.T0[pq].(func(*base.Module, int32, int32, int32) int32)(m, 9077776, di, 1)
	a = m.M
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
	ge = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ge
	ps = Fn9648(m, c, a8, b+1480, 1, 0, b+192)
	a = m.M
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+4)))
	if pu&64 != 0 {
		goto aM
	}
	pv = *(*int32)(unsafe.Add(a, uint32(a8)))
	dj = pv - 1
	*(*int32)(unsafe.Add(a, uint32(a8))) = dj
	if dj != 0 {
		goto aM
	}
	Fn28045(m, a8)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = 10
	pw = *(*int32)(unsafe.Add(a, _consts[29]))
	a9 = m.T0[pw].(func(*base.Module, int32, int32, int32) int32)(m, 9046805, 18, 1)
	a = m.M
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	gf = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gf
	py = Fn9648(m, c, a9, b+1456, 1, 0, b+184)
	a = m.M
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+4)))
	if pA&64 != 0 {
		goto aN
	}
	pB = *(*int32)(unsafe.Add(a, uint32(a9)))
	dk = pB - 1
	*(*int32)(unsafe.Add(a, uint32(a9))) = dk
	if dk != 0 {
		goto aN
	}
	Fn28045(m, a9)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = 11
	pC = *(*int32)(unsafe.Add(a, _consts[29]))
	ba = m.T0[pC].(func(*base.Module, int32, int32, int32) int32)(m, 9038453, 9, 1)
	a = m.M
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	gg = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gg
	pE = Fn9648(m, c, ba, b+1432, 1, 0, b+176)
	a = m.M
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+4)))
	if pG&64 != 0 {
		goto aO
	}
	pH = *(*int32)(unsafe.Add(a, uint32(ba)))
	dl = pH - 1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dl
	if dl != 0 {
		goto aO
	}
	Fn28045(m, ba)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+1416)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = 12
	pI = *(*int32)(unsafe.Add(a, _consts[29]))
	bb = m.T0[pI].(func(*base.Module, int32, int32, int32) int32)(m, 9106773, 9, 1)
	a = m.M
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	gh = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gh
	pK = Fn9648(m, c, bb, b+1408, 1, 0, b+168)
	a = m.M
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+4)))
	if pM&64 != 0 {
		goto aP
	}
	pN = *(*int32)(unsafe.Add(a, uint32(bb)))
	dm = pN - 1
	*(*int32)(unsafe.Add(a, uint32(bb))) = dm
	if dm != 0 {
		goto aP
	}
	Fn28045(m, bb)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1384)) = 13
	pO = *(*int32)(unsafe.Add(a, _consts[29]))
	bc = m.T0[pO].(func(*base.Module, int32, int32, int32) int32)(m, 9127312, 16, 1)
	a = m.M
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	gi = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gi
	pQ = Fn9648(m, c, bc, b+1384, 1, 0, b+160)
	a = m.M
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+4)))
	if pS&64 != 0 {
		goto aQ
	}
	pT = *(*int32)(unsafe.Add(a, uint32(bc)))
	dn = pT - 1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dn
	if dn != 0 {
		goto aQ
	}
	Fn28045(m, bc)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+1368)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = 14
	pU = *(*int32)(unsafe.Add(a, _consts[29]))
	bd = m.T0[pU].(func(*base.Module, int32, int32, int32) int32)(m, 9031195, 10, 1)
	a = m.M
	pV = m.ExcPending
	if pV != 0 {
		goto a
	}
	gj = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = gj
	pW = Fn9648(m, c, bd, b+1360, 1, 0, b+152)
	a = m.M
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+4)))
	if pY&64 != 0 {
		goto aR
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(bd)))
	do = pZ - 1
	*(*int32)(unsafe.Add(a, uint32(bd))) = do
	if do != 0 {
		goto aR
	}
	Fn28045(m, bd)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1336)) = 15
	p0 = *(*int32)(unsafe.Add(a, _consts[29]))
	be = m.T0[p0].(func(*base.Module, int32, int32, int32) int32)(m, 9038463, 19, 1)
	a = m.M
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	gk = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gk
	p2 = Fn9648(m, c, be, b+1336, 1, 0, b+144)
	a = m.M
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(be)+4)))
	if p4&64 != 0 {
		goto aS
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(be)))
	dp = p5 - 1
	*(*int32)(unsafe.Add(a, uint32(be))) = dp
	if dp != 0 {
		goto aS
	}
	Fn28045(m, be)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+1320)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1312)) = 16
	p6 = *(*int32)(unsafe.Add(a, _consts[29]))
	bf = m.T0[p6].(func(*base.Module, int32, int32, int32) int32)(m, 9042780, 10, 1)
	a = m.M
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
	gl = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gl
	p8 = Fn9648(m, c, bf, b+1312, 1, 0, b+136)
	a = m.M
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+4)))
	if qa&64 != 0 {
		goto aT
	}
	qb = *(*int32)(unsafe.Add(a, uint32(bf)))
	dq = qb - 1
	*(*int32)(unsafe.Add(a, uint32(bf))) = dq
	if dq != 0 {
		goto aT
	}
	Fn28045(m, bf)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+1296)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1288)) = 17
	qc = *(*int32)(unsafe.Add(a, _consts[29]))
	bg = m.T0[qc].(func(*base.Module, int32, int32, int32) int32)(m, 9078563, 12, 1)
	a = m.M
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	gm = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gm
	qe = Fn9648(m, c, bg, b+1288, 1, 0, b+128)
	a = m.M
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+4)))
	if qg&64 != 0 {
		goto aU
	}
	qh = *(*int32)(unsafe.Add(a, uint32(bg)))
	dr = qh - 1
	*(*int32)(unsafe.Add(a, uint32(bg))) = dr
	if dr != 0 {
		goto aU
	}
	Fn28045(m, bg)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+1272)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1264)) = 18
	qi = *(*int32)(unsafe.Add(a, _consts[29]))
	bh = m.T0[qi].(func(*base.Module, int32, int32, int32) int32)(m, 9210560, 12, 1)
	a = m.M
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	gn = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gn
	qk = Fn9648(m, c, bh, b+1264, 1, 0, b+120)
	a = m.M
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+4)))
	if qm&64 != 0 {
		goto aV
	}
	qn = *(*int32)(unsafe.Add(a, uint32(bh)))
	ds = qn - 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ds
	if ds != 0 {
		goto aV
	}
	Fn28045(m, bh)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = 19
	qo = *(*int32)(unsafe.Add(a, _consts[29]))
	bi = m.T0[qo].(func(*base.Module, int32, int32, int32) int32)(m, 9014075, 10, 1)
	a = m.M
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	gp = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gp
	qq = Fn9648(m, c, bi, b+1240, 1, 0, b+112)
	a = m.M
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+4)))
	if qs&64 != 0 {
		goto aW
	}
	qt = *(*int32)(unsafe.Add(a, uint32(bi)))
	dt = qt - 1
	*(*int32)(unsafe.Add(a, uint32(bi))) = dt
	if dt != 0 {
		goto aW
	}
	Fn28045(m, bi)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+1224)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1216)) = 3
	qu = *(*int32)(unsafe.Add(a, _consts[29]))
	bj = m.T0[qu].(func(*base.Module, int32, int32, int32) int32)(m, 9026904, 13, 1)
	a = m.M
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	gq = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gq
	qw = Fn9648(m, c, bj, b+1216, 1, 0, b+104)
	a = m.M
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+4)))
	if qy&64 != 0 {
		goto aX
	}
	qz = *(*int32)(unsafe.Add(a, uint32(bj)))
	du = qz - 1
	*(*int32)(unsafe.Add(a, uint32(bj))) = du
	if du != 0 {
		goto aX
	}
	Fn28045(m, bj)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+1200)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1192)) = 0
	qA = *(*int32)(unsafe.Add(a, _consts[29]))
	bk = m.T0[qA].(func(*base.Module, int32, int32, int32) int32)(m, 9110146, 7, 1)
	a = m.M
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	gr = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gr
	qC = Fn9648(m, c, bk, b+1192, 1, 0, b+96)
	a = m.M
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+4)))
	if qE&64 != 0 {
		goto aY
	}
	qF = *(*int32)(unsafe.Add(a, uint32(bk)))
	dv = qF - 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = dv
	if dv != 0 {
		goto aY
	}
	Fn28045(m, bk)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+1176)) = 4
	dw = 1
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = dw
	qG = *(*int32)(unsafe.Add(a, _consts[29]))
	bl = m.T0[qG].(func(*base.Module, int32, int32, int32) int32)(m, 9108588, 14, dw)
	a = m.M
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	gs = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gs
	qI = Fn9648(m, c, bl, b+1168, 1, 0, b+88)
	a = m.M
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+4)))
	if qK&64 != 0 {
		goto aZ
	}
	qL = *(*int32)(unsafe.Add(a, uint32(bl)))
	dx = qL - 1
	*(*int32)(unsafe.Add(a, uint32(bl))) = dx
	if dx != 0 {
		goto aZ
	}
	Fn28045(m, bl)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+1152)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1144)) = 65535
	qM = *(*int32)(unsafe.Add(a, _consts[29]))
	bm = m.T0[qM].(func(*base.Module, int32, int32, int32) int32)(m, 9069462, 10, 1)
	a = m.M
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	gt = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gt
	qO = Fn9648(m, c, bm, b+1144, 1, 0, b+80)
	a = m.M
	qP = m.ExcPending
	if qP != 0 {
		goto a
	}
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+4)))
	if qQ&64 != 0 {
		goto a0
	}
	qR = *(*int32)(unsafe.Add(a, uint32(bm)))
	dy = qR - 1
	*(*int32)(unsafe.Add(a, uint32(bm))) = dy
	if dy != 0 {
		goto a0
	}
	Fn28045(m, bm)
	a = m.M
a0:
	bn = Fn28022(m, 9184458)
	a = m.M
	bo = Fn9441(m, bn&-8+24)
	a = m.M
	qS = m.ExcPending
	if qS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bo))) = 644245094401
	dz = bo + 16
	if bn != 0 {
		goto ba
	}
bb:
	qT = 0
	*(*uint8)(unsafe.Add(a, uint32(bn+dz))) = uint8(qT)
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = bo
	qU = *(*int32)(unsafe.Add(a, _consts[29]))
	bp = m.T0[qU].(func(*base.Module, int32, int32, int32) int32)(m, 9073304, 14, 1)
	a = m.M
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	gu = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gu
	qW = Fn9648(m, c, bp, b+1120, 1, 0, b+72)
	a = m.M
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	qY = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+4)))
	if qY&64 != 0 {
		goto a1
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(bp)))
	dA = qZ - 1
	*(*int32)(unsafe.Add(a, uint32(bp))) = dA
	if dA != 0 {
		goto a1
	}
	Fn28045(m, bp)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1096)) = 0
	q0 = *(*int32)(unsafe.Add(a, _consts[29]))
	bq = m.T0[q0].(func(*base.Module, int32, int32, int32) int32)(m, 9120698, 13, 1)
	a = m.M
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
	gv = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gv
	q2 = Fn9648(m, c, bq, b+1096, 1, 0, b - -64)
	a = m.M
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	q4 = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+4)))
	if q4&64 != 0 {
		goto a2
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(bq)))
	dB = q5 - 1
	*(*int32)(unsafe.Add(a, uint32(bq))) = dB
	if dB != 0 {
		goto a2
	}
	Fn28045(m, bq)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = -2
	q6 = *(*int32)(unsafe.Add(a, _consts[29]))
	br = m.T0[q6].(func(*base.Module, int32, int32, int32) int32)(m, 9125419, 16, 1)
	a = m.M
	q7 = m.ExcPending
	if q7 != 0 {
		goto a
	}
	gw = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gw
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gw
	q8 = Fn9648(m, c, br, b+1072, 1, 0, b+56)
	a = m.M
	q9 = m.ExcPending
	if q9 != 0 {
		goto a
	}
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(br)+4)))
	if ra&64 != 0 {
		goto a3
	}
	rb = *(*int32)(unsafe.Add(a, uint32(br)))
	dC = rb - 1
	*(*int32)(unsafe.Add(a, uint32(br))) = dC
	if dC != 0 {
		goto a3
	}
	Fn28045(m, br)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = 0
	e = Fn9441(m, 24)
	a = m.M
	rc = m.ExcPending
	if rc != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(e))) = 644245094401
	dD = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+22)) = uint8(dD)
	rd = int32(*(*uint16)(unsafe.Add(a, _consts[30])))
	*(*uint16)(unsafe.Add(a, uint32(e)+20)) = uint16(rd)
	re = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = re
	gx = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gx
	rf = Fn9635(m, c, e, b+1048, 1, dD, b+48)
	a = m.M
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if rh&64 != 0 {
		goto a4
	}
	ri = *(*int32)(unsafe.Add(a, uint32(e)))
	dE = ri - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dE
	if dE != 0 {
		goto a4
	}
	Fn28045(m, e)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = 0
	f = Fn9441(m, 24)
	a = m.M
	rj = m.ExcPending
	if rj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(f))) = 644245094401
	dF = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+22)) = uint8(dF)
	rk = int32(*(*uint16)(unsafe.Add(a, _consts[32])))
	*(*uint16)(unsafe.Add(a, uint32(f)+20)) = uint16(rk)
	rl = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = rl
	gy = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gy
	rm = Fn9635(m, c, f, b+1024, 1, dF, b+40)
	a = m.M
	rn = m.ExcPending
	if rn != 0 {
		goto a
	}
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ro&64 != 0 {
		goto a5
	}
	rp = *(*int32)(unsafe.Add(a, uint32(f)))
	dG = rp - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = dG
	if dG != 0 {
		goto a5
	}
	Fn28045(m, f)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+1008)) = 0
	g = Fn9441(m, 32)
	a = m.M
	rq = m.ExcPending
	if rq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 38654705664
	*(*int64)(unsafe.Add(a, uint32(g))) = 644245094401
	dH = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+25)) = uint8(dH)
	rr = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(rr)
	tX = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = tX
	gz = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gz
	rs = Fn9635(m, c, g, b+1000, 1, dH, b+32)
	a = m.M
	rt = m.ExcPending
	if rt != 0 {
		goto a
	}
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ru&64 != 0 {
		goto a6
	}
	rv = *(*int32)(unsafe.Add(a, uint32(g)))
	dI = rv - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = dI
	if dI != 0 {
		goto a6
	}
	Fn28045(m, g)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+984)) = 0
	i = Fn9441(m, 32)
	a = m.M
	rw = m.ExcPending
	if rw != 0 {
		goto a
	}
	dJ = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+24)) = uint8(dJ)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 8315171486418433390
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(i))) = 644245094401
	gA = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gA
	rx = Fn9635(m, c, i, b+976, 1, dJ, b+24)
	a = m.M
	ry = m.ExcPending
	if ry != 0 {
		goto a
	}
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if rz&64 != 0 {
		goto a7
	}
	rA = *(*int32)(unsafe.Add(a, uint32(i)))
	dK = rA - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = dK
	if dK != 0 {
		goto a7
	}
	Fn28045(m, i)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = 0
	j = Fn9441(m, 32)
	a = m.M
	rB = m.ExcPending
	if rB != 0 {
		goto a
	}
	dL = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+24)) = uint8(dL)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 7308604897068083558
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(j))) = 644245094401
	gB = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gB
	rC = Fn9635(m, c, j, b+952, 1, dL, b+16)
	a = m.M
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if rE&64 != 0 {
		goto a8
	}
	rF = *(*int32)(unsafe.Add(a, uint32(j)))
	dM = rF - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = dM
	if dM != 0 {
		goto a8
	}
	Fn28045(m, j)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = 0
	h = Fn9441(m, 24)
	a = m.M
	rG = m.ExcPending
	if rG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(h))) = 644245094401
	dN = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+23)) = uint8(dN)
	rH = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(h)+19)) = rH
	rI = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = rI
	gC = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gC
	rJ = Fn9635(m, c, h, b+928, 1, dN, b+8)
	a = m.M
	rK = m.ExcPending
	if rK != 0 {
		goto a
	}
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if rL&64 != 0 {
		goto a9
	}
	rM = *(*int32)(unsafe.Add(a, uint32(h)))
	dO = rM - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = dO
	if dO != 0 {
		goto a9
	}
	Fn28045(m, h)
	a = m.M
a9:
	rN = *(*int32)(unsafe.Add(a, _consts[38]))
	rO = *(*int32)(unsafe.Add(a, uint32(rN)+336))
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	dP = 0
	bs = Fn9728(m, hF+20, rO, 1, base.B2i32(rP != 2), dP, dP)
	a = m.M
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[38]))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+368))
	*(*int32)(unsafe.Add(a, uint32(bs)+40)) = dR
	rR = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	if rR&64 != 0 {
		goto bc
	}
	dS = 262
bd:
	*(*int32)(unsafe.Add(a, uint32(bs)+48)) = dS
	rS = *(*int32)(unsafe.Add(a, uint32(dQ)+340))
	*(*int32)(unsafe.Add(a, uint32(bs)+32)) = rS
	rT = Fn11258(m, c+44, 8877827, 11)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(rT)))
	rU = *(*int32)(unsafe.Add(a, _consts[38]))
	rV = *(*int32)(unsafe.Add(a, uint32(rU)+328))
	dU = 0
	rW = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	rX = Fn9728(m, dT+32, rV, dU, base.B2i32(rW != 2), 1, dU)
	a = m.M
	rY = m.ExcPending
	if rY != 0 {
		goto a
	}
	m.G0 = b + 3968
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = 6682
	*(*int32)(unsafe.Add(a, _consts[39])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 25635148
	Fn11260(m, 25635256, 0, 6683, 1)
	a = m.M
	rZ = m.ExcPending
	if rZ != 0 {
		goto a
	}
	Fn8473(m, 8950080, 6684, 0, 4)
	a = m.M
	r0 = m.ExcPending
	if r0 != 0 {
		goto a
	}
	Fn8473(m, 8498271, 6685, 0, 4)
	a = m.M
	r1 = m.ExcPending
	if r1 != 0 {
		goto a
	}
	Fn8473(m, 8497406, 6686, 0, 4)
	a = m.M
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	Fn8473(m, 8548113, 6687, 0, 4)
	a = m.M
	r3 = m.ExcPending
	if r3 != 0 {
		goto a
	}
	Fn8473(m, 8824417, 0, 6688, 6)
	a = m.M
	r4 = m.ExcPending
	if r4 != 0 {
		goto a
	}
	Fn8473(m, 8466173, 0, 6689, 6)
	a = m.M
	r5 = m.ExcPending
	if r5 != 0 {
		goto a
	}
	r6 = Fn9260(m, 8629524, 23111188)
	a = m.M
	r7 = m.ExcPending
	if r7 != 0 {
		goto a
	}
	r8 = *(*int32)(unsafe.Add(a, _consts[40]))
	r9 = Fn11258(m, r8, 8685514, 8)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(r9)))
	sa = *(*int32)(unsafe.Add(a, _consts[38]))
	sb = *(*int32)(unsafe.Add(a, uint32(sa)+336))
	dW = 2
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	dX = 0
	o = Fn9728(m, dV+32, sb, dW, base.B2i32(sc != dW), dX, dX)
	a = m.M
	sd = m.ExcPending
	if sd != 0 {
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, _consts[38]))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+356))
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = dZ
	se = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	if se&64 != 0 {
		goto be
	}
	d0 = 262
bf:
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = d0
	sf = *(*int32)(unsafe.Add(a, uint32(dY)+340))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = sf
	l = Fn9441(m, 48)
	a = m.M
	sg = m.ExcPending
	if sg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 128849018880
	*(*int64)(unsafe.Add(a, uint32(l))) = 644245094401
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+46)) = uint8(bt)
	tY = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = tY
	tZ = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = tZ
	t0 = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = t0
	t1 = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(l)+38)) = t1
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+72)) = 262
	sh = 25643208
	si = *(*int32)(unsafe.Add(a, _consts[38]))
	sj = *(*int32)(unsafe.Add(a, uint32(si)+112))
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = sj
	sk = *(*int32)(unsafe.Add(a, _consts[40]))
	sl = Fn11258(m, sk, 8798734, 9)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(sl)))
	sm = *(*int32)(unsafe.Add(a, _consts[38]))
	sn = *(*int32)(unsafe.Add(a, uint32(sm)+336))
	d2 = 2
	so = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	p = Fn9728(m, d1+32, sn, d2, base.B2i32(so != d2), bt, bt)
	a = m.M
	sp = m.ExcPending
	if sp != 0 {
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[38]))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+356))
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = d4
	sq = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	if sq&64 != 0 {
		goto bg
	}
	d5 = 262
bh:
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = d5
	sr = *(*int32)(unsafe.Add(a, uint32(d3)+340))
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = sr
	n = Fn9441(m, 48)
	a = m.M
	ss = m.ExcPending
	if ss != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 133143986176
	*(*int64)(unsafe.Add(a, uint32(n))) = 644245094401
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+47)) = uint8(bu)
	t2 = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = t2
	t3 = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = t3
	t4 = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = t4
	t5 = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(n)+39)) = t5
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+72)) = 262
	st = 25643208
	su = *(*int32)(unsafe.Add(a, _consts[38]))
	sv = *(*int32)(unsafe.Add(a, uint32(su)+112))
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = sv
	sw = *(*int32)(unsafe.Add(a, _consts[40]))
	sx = Fn11258(m, sw, 8949143, 8)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(sx)))
	sy = *(*int32)(unsafe.Add(a, _consts[38]))
	sz = *(*int32)(unsafe.Add(a, uint32(sy)+336))
	d7 = 2
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(d6))))
	q = Fn9728(m, d6+32, sz, d7, base.B2i32(sA != d7), bu, bu)
	a = m.M
	sB = m.ExcPending
	if sB != 0 {
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, _consts[38]))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+356))
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = d9
	sC = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	if sC&64 != 0 {
		goto bi
	}
	ea = 262
bj:
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = ea
	sD = *(*int32)(unsafe.Add(a, uint32(d8)+340))
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = sD
	d = Fn9441(m, 56)
	a = m.M
	sE = m.ExcPending
	if sE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 150323855360
	*(*int64)(unsafe.Add(a, uint32(d))) = 644245094401
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+51)) = uint8(bv)
	t6 = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = t6
	t7 = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = t7
	t8 = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = t8
	t9 = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = t9
	sF = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(d)+47)) = sF
	*(*int32)(unsafe.Add(a, uint32(q)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+72)) = 262
	sG = 25643208
	sH = *(*int32)(unsafe.Add(a, _consts[38]))
	sI = *(*int32)(unsafe.Add(a, uint32(sH)+112))
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = sI
	sJ = *(*int32)(unsafe.Add(a, _consts[40]))
	sK = Fn11258(m, sJ, 8685447, 14)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(sK)))
	sL = *(*int32)(unsafe.Add(a, _consts[38]))
	sM = *(*int32)(unsafe.Add(a, uint32(sL)+336))
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	bw = Fn9728(m, eb+32, sM, 1, base.B2i32(sN != 2), bv, bv)
	a = m.M
	sO = m.ExcPending
	if sO != 0 {
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, _consts[38]))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+356))
	*(*int32)(unsafe.Add(a, uint32(bw)+40)) = ed
	sP = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	if sP&64 != 0 {
		goto bk
	}
	ee = 262
bl:
	*(*int32)(unsafe.Add(a, uint32(bw)+48)) = ee
	sQ = *(*int32)(unsafe.Add(a, uint32(ec)+340))
	*(*int32)(unsafe.Add(a, uint32(bw)+32)) = sQ
	sR = *(*int32)(unsafe.Add(a, _consts[40]))
	sS = Fn11258(m, sR, 8798598, 15)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(sS)))
	sT = *(*int32)(unsafe.Add(a, _consts[38]))
	sU = *(*int32)(unsafe.Add(a, uint32(sT)+336))
	sV = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	eg = 0
	bx = Fn9728(m, ef+32, sU, 1, base.B2i32(sV != 2), eg, eg)
	a = m.M
	sW = m.ExcPending
	if sW != 0 {
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, _consts[38]))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+356))
	*(*int32)(unsafe.Add(a, uint32(bx)+40)) = ei
	sX = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	if sX&64 != 0 {
		goto bm
	}
	ej = 262
bn:
	*(*int32)(unsafe.Add(a, uint32(bx)+48)) = ej
	sY = *(*int32)(unsafe.Add(a, uint32(eh)+340))
	*(*int32)(unsafe.Add(a, uint32(bx)+32)) = sY
	sZ = *(*int32)(unsafe.Add(a, _consts[40]))
	s0 = Fn11258(m, sZ, 8949098, 14)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(s0)))
	s1 = *(*int32)(unsafe.Add(a, _consts[38]))
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)+336))
	el = 2
	s3 = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	em = 0
	r = Fn9728(m, ek+32, s2, el, base.B2i32(s3 != el), em, em)
	a = m.M
	s4 = m.ExcPending
	if s4 != 0 {
		goto a
	}
	en = *(*int32)(unsafe.Add(a, _consts[38]))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+356))
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = eo
	s5 = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	if s5&64 != 0 {
		goto bo
	}
	ep = 262
bp:
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = ep
	s6 = *(*int32)(unsafe.Add(a, uint32(en)+340))
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = s6
	k = Fn9441(m, 56)
	a = m.M
	s7 = m.ExcPending
	if s7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 163208757248
	*(*int64)(unsafe.Add(a, uint32(k))) = 644245094401
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+54)) = uint8(by)
	ua = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ua
	ub = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ub
	uc = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = uc
	ud = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = ud
	ue = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(k)+46)) = ue
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+72)) = 262
	s8 = 25643208
	s9 = *(*int32)(unsafe.Add(a, _consts[38]))
	ta = *(*int32)(unsafe.Add(a, uint32(s9)+112))
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = ta
	tb = *(*int32)(unsafe.Add(a, _consts[40]))
	tc = Fn11258(m, tb, 8824583, 14)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(tc)))
	td = *(*int32)(unsafe.Add(a, _consts[38]))
	te = *(*int32)(unsafe.Add(a, uint32(td)+336))
	er = 2
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	s = Fn9728(m, eq+32, te, er, base.B2i32(tf != er), by, by)
	a = m.M
	tg = m.ExcPending
	if tg != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, _consts[38]))
	es = *(*int32)(unsafe.Add(a, uint32(bz)+356))
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = es
	th = *(*int32)(unsafe.Add(a, uint32(es)+4))
	if th&64 != 0 {
		goto bq
	}
	et = 262
br:
	*(*int32)(unsafe.Add(a, uint32(s)+48)) = et
	ti = *(*int32)(unsafe.Add(a, uint32(bz)+340))
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = ti
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = d
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if tj&64 != 0 {
		goto bs
	}
	tk = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = tk + 1
	eu = 262
bt:
	*(*int32)(unsafe.Add(a, uint32(s)+72)) = eu
	tl = *(*int32)(unsafe.Add(a, uint32(bz)+112))
	*(*int32)(unsafe.Add(a, uint32(s)+56)) = tl
	tm = *(*int32)(unsafe.Add(a, _consts[40]))
	tn = Fn11258(m, tm, 8773181, 24)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(tn)))
	to = *(*int32)(unsafe.Add(a, _consts[38]))
	tp = *(*int32)(unsafe.Add(a, uint32(to)+336))
	ew = 2
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	ex = 0
	t = Fn9728(m, ev+32, tp, ew, base.B2i32(tq != ew), ex, ex)
	a = m.M
	tr = m.ExcPending
	if tr != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, _consts[38]))
	ey = *(*int32)(unsafe.Add(a, uint32(bA)+356))
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = ey
	ts = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	if ts&64 != 0 {
		goto bu
	}
	ez = 262
bv:
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = ez
	tt = *(*int32)(unsafe.Add(a, uint32(bA)+340))
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = tt
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = d
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if tu&64 != 0 {
		goto bw
	}
	tv = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = tv + 1
	eA = 262
bx:
	*(*int32)(unsafe.Add(a, uint32(t)+72)) = eA
	tw = *(*int32)(unsafe.Add(a, uint32(bA)+112))
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = tw
	tx = *(*int32)(unsafe.Add(a, _consts[40]))
	ty = Fn11258(m, tx, 8773104, 18)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(ty)))
	tz = *(*int32)(unsafe.Add(a, _consts[38]))
	tA = *(*int32)(unsafe.Add(a, uint32(tz)+336))
	eC = 2
	tB = int32(*(*uint8)(unsafe.Add(a, uint32(eB))))
	eD = 0
	u = Fn9728(m, eB+32, tA, eC, base.B2i32(tB != eC), eD, eD)
	a = m.M
	tC = m.ExcPending
	if tC != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, _consts[38]))
	eE = *(*int32)(unsafe.Add(a, uint32(bB)+356))
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = eE
	tD = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	if tD&64 != 0 {
		goto by
	}
	eF = 262
bz:
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = eF
	tE = *(*int32)(unsafe.Add(a, uint32(bB)+340))
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = tE
	*(*int32)(unsafe.Add(a, uint32(u)+64)) = d
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if tF&64 != 0 {
		goto bA
	}
	tG = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = tG + 1
	eG = 262
bB:
	*(*int32)(unsafe.Add(a, uint32(u)+72)) = eG
	tH = *(*int32)(unsafe.Add(a, uint32(bB)+112))
	*(*int32)(unsafe.Add(a, uint32(u)+56)) = tH
	tI = *(*int32)(unsafe.Add(a, _consts[40]))
	tJ = Fn11258(m, tI, 8879877, 27)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(tJ)))
	tK = *(*int32)(unsafe.Add(a, _consts[38]))
	tL = *(*int32)(unsafe.Add(a, uint32(tK)+336))
	eI = 2
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(eH))))
	eJ = 0
	v = Fn9728(m, eH+32, tL, eI, base.B2i32(tM != eI), eJ, eJ)
	a = m.M
	tN = m.ExcPending
	if tN != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, _consts[38]))
	eK = *(*int32)(unsafe.Add(a, uint32(bC)+356))
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = eK
	tO = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	if tO&64 != 0 {
		goto bC
	}
	eL = 262
bD:
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = eL
	tP = *(*int32)(unsafe.Add(a, uint32(bC)+340))
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = tP
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = d
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if tQ&64 != 0 {
		goto bE
	}
	tR = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = tR + 1
	eM = 262
bF:
	*(*int32)(unsafe.Add(a, uint32(v)+72)) = eM
	tS = *(*int32)(unsafe.Add(a, uint32(bC)+112))
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = tS
	tT = Fn11518(m, 6690, 0, 8396881, l1)
	a = m.M
	tU = m.ExcPending
	if tU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = tT
	tV = Fn11518(m, 6691, 0, 8395300, l1)
	a = m.M
	tW = m.ExcPending
	if tW == 0 {
		*(*int32)(unsafe.Add(a, _consts[60])) = tV
		return 0
	}
a:
	return 0
ba:
	base.MemoryCopy(m, dz, int32(9184458), bn)
	goto bb
bc:
	dS = 6
	goto bd
be:
	d0 = 6
	goto bf
bg:
	d5 = 6
	goto bh
bi:
	ea = 6
	goto bj
bk:
	ee = 6
	goto bl
bm:
	ej = 6
	goto bn
bo:
	ep = 6
	goto bp
bq:
	et = 6
	goto br
bs:
	eu = 6
	goto bt
bu:
	ez = 6
	goto bv
bw:
	eA = 6
	goto bx
by:
	eF = 6
	goto bz
bA:
	eG = 6
	goto bB
bC:
	eL = 6
	goto bD
bE:
	eM = 6
	goto bF
}
func Fn9910(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, mG, mH, d, ay, fs, mI, mJ, mK, cs, mL, ft, mM, mN, mO, mP int32
	var fu, mQ, mR, mS, fv, mT, mU, mV, C, mW, ct, mX, mY, mZ, az, cu int32
	var cv, m0, m1, fw, m2, fx, o, m3, m4, m5, fy, fz, fA, m6, cw, m7 int32
	var m8, m9, na, nb, fB, nc, fC, fD, fE, fF, nd, ne, nf, D, fG, ng int32
	var nh, cx, cy, ni, fH, cz, fI, by, bz, nj, fJ, nk, nl, fK, cA, fL int32
	var cB, bA, fM, aA, nm, nn, no, np, aB, fN, fO, nq, N, fP, fQ, fR int32
	var cC, cD, fS, nr, fT, ns, fU, cE, fV, cF, fW, fX, W, nt, fY, nu int32
	var cG, nv, O, X, nw, nx, P, fZ, f0, Y, ny, nz, f1, f2, cH, cI int32
	var f3, cJ, f4, f5, cK, nA, k, nB, nC, nD, nE, nF, l, bB, Q, F int32
	var nG, nH, f6, nI, cL, nJ, nK, cM, nL, nM, nN, nO, nP, nQ, nR, nS int32
	var nT, nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3, n4, n5, bC, n6, n7 int32
	var f7, n8, f8, n9, oa, ob, oc, od, oe, cN, of, f9, og, ga, oh, oi int32
	var oj, ok, ol, om, on, oo, op, bD, oq, or, gb, os, gc, ot, ou, ov int32
	var ow, e, ox, y, gd, oy, ge, oz, oA, oB, oC, oD, oE, oF, oG, cO int32
	var cP, oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS, gf, gg, oT int32
	var oU, oV, oW, gh, gi, oX, oY, gj, oZ, o0, o1, o2, o3, o4, o5, o6 int32
	var gk, o7, gl, o8, gm, aC, o9, pa, pb, pc, r, pd, gn, pe, gp, pf int32
	var pg, ph, pi, pj, pk, pl, pm, pn, gq, gr, cQ, cR, po, pp, pq, pr int32
	var ps, pt, pu, pv, gs, pw, px, py, pz, z, pA, aD, pB, gt, pC, pD int32
	var pE, cS, gu, pF, pG, pH, gv, gw, pI, pJ, pK, pL, pM, pN, pO, pP int32
	var n, pQ, pR, gx, pS, pT, bE, pU, gy, pV, cT, pW, pX, aE, pY, pZ int32
	var p0, bF, gz, gA, p1, p2, p3, gB, p4, p5, p6, p7, p8, p9, j, qa int32
	var bG, qb, gC, qc, qd, qe, gD, qf, qg, qh, gE, qi, qj, qk, ql, qm int32
	var gF, qn, qo, qp, qq, qr, qs, gG, qt, qu, gH, qv, qw, qx, qy, qz int32
	var qA, qB, gI, bH, qC, qD, qE, gJ, gK, gL, qF, qG, qH, qI, qJ, gM int32
	var cU, qK, gN, aF, aG, cV, gO, gP, gQ, cW, qL, gR, qM, qN, qO, qP int32
	var gS, gT, qQ, qR, bI, qS, qT, qU, cX, cY, gU, qV, gV, qW, gW, qX int32
	var qY, Z, aa, qZ, q0, q1, q2, q3, bJ, q4, gX, gY, q5, gZ, g0, q6 int32
	var cZ, bK, q7, g1, g2, q8, g3, g4, q9, ra, rb, c0, rc, rd, re, rf int32
	var g5, rg, rh, ri, rj, ab, ac, rk, rl, rm, rn, ro, g6, rp, g7, rq int32
	var g8, g9, ha, rr, hb, rs, hc, rt, ru, c1, rv, rw, rx, ry, hd, rz int32
	var rA, rB, rC, R, rD, rE, he, rF, rG, rH, rI, rJ, rK, rL, rM, rN int32
	var rO, rP, i, hf, aH, aI, rQ, rR, rS, rT, hg, rU, rV, hh, rW, hi int32
	var rX, rY, rZ, r0, r1, r2, r3, r4, r5, r6, hj, c2, r7, hk, aJ, aK int32
	var c3, hl, hm, hn, c4, r8, ho, r9, sa, sb, hp, hq, sc, sd, bL, se int32
	var sf, sg, c5, c6, hr, sh, hs, si, ht, sj, sk, sl, sm, sn, hu, c7 int32
	var so, sp, c8, hv, sq, sr, ss, hw, hx, hy, c9, st, hz, su, sv, sw int32
	var sx, sy, sz, sA, sB, aL, bM, da, sC, sD, hA, sE, hB, hC, aM, hD int32
	var sF, hE, sG, hF, sH, hG, sI, sJ, sK, sL, sM, hH, db, sN, hI, aN int32
	var aO, dc, hJ, hK, hL, dd, sO, hM, sP, sQ, sR, sS, hN, hO, sT, sU int32
	var bN, sV, sW, sX, de, df, hP, sY, hQ, sZ, hR, s0, s1, A, s2, hS int32
	var s3, hT, s4, s5, s6, s7, s8, s9, ta, tb, tc, td, te, hU, dg, tf int32
	var hV, aP, aQ, dh, hW, hX, hY, di, tg, hZ, th, ti, tj, tk, h0, h1 int32
	var tl, tm, bO, tn, to, tp, dj, dk, h2, tq, tr, ts, b, dl, tt, tu int32
	var x, tv, tw, dm, tx, ty, dn, tz, do, dp, tA, h3, dq, dr, ds, h4 int32
	var h5, h6, dt, h7, du, h8, tB, h9, tC, tD, tE, tF, tG, tH, tI, dv int32
	var tJ, tK, tL, tM, tN, tO, tP, tQ, tR, tS, tT, tU, tV, ia, tW, tX int32
	var ad, tY, ib, tZ, dw, t0, t1, dx, t2, t3, t4, t5, t6, ic, t7, id int32
	var t8, t9, ie, ua, ig, ub, uc, ih, ii, ij, ud, ue, ik, dy, uf, il int32
	var aR, aS, dz, im, in, io, dA, ug, ip, uh, ui, uj, uk, ul, iq, ir int32
	var um, un, bP, uo, up, uq, dB, dC, dD, is, ur, us, bQ, it, ut, uu int32
	var uv, iu, aT, bR, dE, uw, ux, iv, uy, iw, ix, aU, iy, uz, iz, uA int32
	var iA, uB, iB, uC, dF, iC, uD, uE, bS, iD, uF, iE, uG, iF, uH, uI int32
	var iG, dG, iH, uJ, iI, uK, iJ, uL, uM, uN, uO, uP, uQ, ae, uR, uS int32
	var uT, iK, uU, uV, iL, uW, uX, dH, uY, u, dI, S, uZ, u0, u1, u2 int32
	var u3, u4, u5, dJ, iM, bT, iN, iO, iP, iQ, u6, u7, u8, u9, iR, va int32
	var vb, vc, vd, ve, iS, vf, vg, vh, dK, vi, vj, vk, vl, af, iT, vm int32
	var vn, vo, vp, vq, vr, vs, vt, vu, vv, vw, vx, v, vy, vz, vA, iU int32
	var vB, vC, vD, vE, vF, vG, aV, vH, iV, vI, vJ, vK, vL, iW, iX, vM int32
	var vN, vO, ag, iY, vP, aW, dL, dM, vQ, vR, iZ, vS, i0, bU, vT, vU int32
	var vV, vW, vX, vY, vZ, v0, v1, aX, dN, dO, v2, v3, i1, v4, i2, bV int32
	var v5, v6, v7, w, s, dP, i3, dQ, v8, v9, wa, wb, wc, wd, we, aY int32
	var wf, wg, dR, wh, wi, wj, wk, i4, i5, wl, dS, wm, wn, dT, wo, wp int32
	var wq, dU, wr, ws, wt, wu, wv, ww, wx, wy, wz, wA, wB, wC, wD, wE int32
	var wF, i6, wG, wH, wI, dV, wJ, dW, dX, wK, i7, dY, dZ, d0, i8, i9 int32
	var ja, d1, jb, d2, jc, wL, wM, jd, wN, wO, wP, wQ, wR, je, wS, wT int32
	var wU, wV, wW, wX, wY, jf, wZ, w0, jg, jh, w1, w2, G, ji, w3, w4 int32
	var w5, w6, w7, ah, bW, aZ, d3, d4, w8, w9, jj, xa, jk, ai, jl, d5 int32
	var xb, xc, xd, jm, xe, xf, xg, xh, xi, xj, jn, xk, xl, xm, xn, T int32
	var xo, xp, aj, xq, xr, xs, xt, xu, xv, xw, jo, xx, xy, xz, xA, xB int32
	var xC, xD, xE, f, a0, xF, xG, xH, bX, a1, ak, a2, xI, al, xJ, xK int32
	var xL, xM, xN, a3, bY, d6, xO, xP, jp, xQ, jq, am, jr, js, xR, xS int32
	var xT, d7, jt, d8, xU, ju, a4, a5, d9, jv, jw, jx, ea, xV, jy, xW int32
	var xX, xY, bZ, xZ, x0, x1, x2, x3, x4, b0, eb, b1, x5, ec, ed, an int32
	var jz, ee, jA, ef, jB, eg, jC, jD, jE, eh, x6, jF, ei, jG, jH, b2 int32
	var x7, U, x8, x9, E, jI, ya, yb, yc, jJ, yd, ye, yf, yg, yh, jK int32
	var yi, yj, yk, jL, yl, ym, a6, yn, jM, a7, a8, ej, jN, jO, jP, ek int32
	var yo, jQ, yp, yq, yr, ys, yt, jR, jS, yu, yv, b3, yw, yx, yy, el int32
	var em, b4, a9, yz, jT, yA, yB, jU, jV, yC, yD, b5, yE, yF, yG, en int32
	var eo, ao, ap, jW, yH, yI, yJ, jX, yK, yL, b6, yM, yN, yO, yP, yQ int32
	var yR, B, ba, yS, yT, yU, yV, bb, ep, eq, yW, yX, jY, yY, jZ, H int32
	var j0, j1, yZ, y0, y1, aq, j2, j3, j4, er, j5, y2, y3, y4, bc, es int32
	var j6, y5, j7, y6, y7, y8, b7, j8, j9, y9, ka, za, kb, b8, zb, zc int32
	var zd, ze, zf, zg, zh, zi, et, kc, kd, zj, ke, kf, zk, zl, zm, kg int32
	var t, zn, kh, zo, h, ki, b9, kj, ar, I, as, eu, ev, kk, ca, ew int32
	var ex, kl, zp, zq, zr, zs, zt, zu, zv, zw, km, zx, zy, zz, zA, zB int32
	var zC, kn, bd, cb, ey, zD, zE, ko, zF, kp, be, zG, kq, kr, zH, zI int32
	var ks, kt, zJ, zK, zL, zM, ez, cc, zN, zO, at, J, bf, bg, ku, zP int32
	var kv, zQ, zR, zS, zT, zU, kw, kx, zV, zW, zX, zY, zZ, z0, cd, g int32
	var z1, z2, K, ky, z3, z4, z5, z6, z7, kz, kA, z8, z9, Aa, Ab, kB int32
	var Ac, Ad, kC, kD, Ae, Af, Ag, kE, Ah, Ai, Aj, kF, kG, kH, Ak, Al int32
	var kI, kJ, kK, eA, Am, An, kL, bh, kM, kN, Ao, V, Ap, kO, Aq, kP int32
	var Ar, As, At, Au, Av, bi, eB, eC, Aw, Ax, kQ, Ay, kR, L, kS, kT int32
	var kU, Az, AA, AB, AC, AD, AE, au, AF, AG, kV, AH, AI, kW, AJ, AK int32
	var kX, AL, AM, c, AN, p, AO, kY, AP, AQ, kZ, k0, AR, bj, k1, ce int32
	var eD, k2, AS, k3, AT, eE, AU, k4, AV, cf, eF, eG, k5, AW, k6, AX int32
	var bk, eH, eI, AY, cg, AZ, k7, ch, A0, k8, A1, A2, k9, A3, A4, bl int32
	var la, lb, A5, eJ, lc, ld, eK, eL, le, lf, lg, lh, li, A6, A7, eM int32
	var lj, bm, A8, lk, A9, ci, eN, Ba, ll, Bb, Bc, Bd, lm, Be, ln, Bf int32
	var Bg, lo, eO, Bh, eP, Bi, lp, lq, Bj, Bk, lr, ls, lt, eQ, Bl, lu int32
	var eR, cj, eS, Bm, ck, Bn, eT, eU, Bo, Bp, lv, Bq, Br, Bs, lw, bn int32
	var Bt, eV, bo, bp, eW, lx, ly, lz, eX, Bu, lA, Bv, lB, Bw, lC, lD int32
	var Bx, By, cl, Bz, BA, BB, cm, eY, lE, eZ, BC, BD, BE, lF, BF, lG int32
	var BG, e0, BH, e1, lH, BI, BJ, lI, lJ, lK, e2, BK, lL, BL, BM, lM int32
	var lN, lO, BN, BO, cn, e3, lP, bq, br, e4, BP, BQ, lQ, BR, lR, lS int32
	var bs, BS, lT, BT, lU, BU, lV, BV, lW, BW, lX, BX, e5, e6, e7, e8 int32
	var e9, fa, lY, fb, BY, BZ, B0, B1, B2, lZ, B3, l2, B4, fc, fd, bt int32
	var av, fe, aw, ff, B5, l3, l4, ax, fg, l5, l6, l7, l8, co, B6, fh int32
	var fi, l9, fj, ma, B7, B8, mb, B9, mc, Ca, Cb, Cc, md, Cd, Ce, Cf int32
	var Cg, Ch, Ci, Cj, me, fk, Ck, mf, Cl, mg, Cm, mh, Cn, mi, Co, Cp int32
	var cp, Cq, Cr, Cs, Ct, Cu, Cv, mj, fl, Cw, mk, bu, bv, fm, ml, mm int32
	var mn, fn, Cx, mo, Cy, Cz, CA, mp, mq, CB, CC, cq, CD, CE, CF, fo int32
	var fp, bw, cr, fq, CG, CH, mr, CI, ms, bx, CJ, mt, mu, mv, mw, CK int32
	var mx, fr, my, CL, CM, mz, CN, mA, CO, mB, CP, mC, mD, CQ, CR, CS int32
	var mE, CT, mF, CU, CV, CW, CX, CY, CZ, C0 int32
	var C1, C2, C3, C4, C5, C6, C7, C8, C9, Da, Db, Dc, Dd, De, Df, Dg int64
	var Dh, Di, Dj, Dk, Dl, Dm, Dn, Do int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mQ, nc, ng, nC, nP, nV, n0, oc, oh, ok, oK, o9, pp, pr, pw, pI
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pN, p1, p5, qw, q2, rg, rn, rz, rI, r1, sA, s4, s9, tF, tJ, tT
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = t5, t8, ub, ud, uH, va, vi, vt, wE, wX, xe, xk, yd, zg, zA, zK
	_, _, _, _, _, _ = z4, Al, AC, Cf, Ci, Cu
	q = 0
	mG = m.G0
	m.G0 = mG - 32
	mH = m.G0
	if mH < q {
		goto bg
	}
	d = m.G0
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if ay&65534 == 64 {
		goto bh
	}
	fs = 4
bi:
	mI = *(*int32)(unsafe.Add(a, uint32(l1+fs)))
	*(*int32)(unsafe.Add(a, _consts[61])) = mI
	mJ = *(*int32)(unsafe.Add(a, _consts[62]))
	if mJ != 0 {
		goto bj
	}
	if ay <= 511 {
		goto bk
	}
	switch ay - 512 {
	case 0, 1, 2, 3, 4, 38:
		goto z
	case 5:
		goto bl
	case 6:
		goto bm
	case 7:
		goto bn
	case 8:
		goto bo
	case 9:
		goto bp
	case 10, 11:
		goto bq
	case 12, 13:
		goto br
	case 14, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 36, 37:
		goto Y
	case 15:
		goto bs
	case 16:
		goto bt
	case 17:
		goto bu
	case 18:
		goto bv
	case 19:
		goto bw
	case 35:
		goto bx
	default:
	}
	if ay-771 != 0 {
		goto z
	}
	rP = m.G0
	i = rP - 80
	m.G0 = i
	hf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	rQ = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	if rQ != 771 {
		goto Z
	}
	rR = int32(*(*uint16)(unsafe.Add(a, uint32(aI)+2)))
	if rR == 1 {
		goto Z
	}
	rS = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	if rS != 0 {
		goto by
	}
	if aH == 0 {
		goto A
	}
	hg = 9006220
bz:
	Fn11872(m, 64, hg, 0)
	a = m.M
	rU = m.ExcPending
	if rU != 0 {
		goto a
	}
bA:
	sk = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(i) <= uint32(sk) {
		goto h
	}
	sl = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn9910(m, i+56, aI)
	a = m.M
	sm = m.ExcPending
	if sm != 0 {
		goto a
	}
	Fn9911(m, sl, i+56, aI)
	a = m.M
	sn = m.ExcPending
	if sn != 0 {
		goto a
	}
	hu = *(*int32)(unsafe.Add(a, _consts[65]))
	c7 = *(*int32)(unsafe.Add(a, uint32(hu)+64))
	so = int32(*(*uint8)(unsafe.Add(a, uint32(i)+56)))
	if so != 2 {
		goto i
	}
	if c7 == 0 {
		goto i
	}
	sp = *(*int32)(unsafe.Add(a, uint32(hu)+68))
	c8 = sp + c7*28
	hv = c8 - 1
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(hv))))
	if sq != 2 {
		goto i
	}
	sr = *(*int32)(unsafe.Add(a, uint32(c8-16)))
	ss = *(*int32)(unsafe.Add(a, uint32(i)+64))
	if sr != ss {
		goto i
	}
	hw = 1
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(c8-28)+24)))
	switch hx - 16 {
	case 0, 1, 2, 3, 4, 5, 32, 98, 99, 106, 107, 122, 132, 138:
		c9 = hw
		goto aa
	case 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 100, 101, 102, 103, 104, 105, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 123, 124, 125, 126, 127, 128, 129, 130, 131, 133, 134, 135, 136, 137:
		goto ab
	default:
	}
	hy = hx - 180
	if 16 < uint32(hy) {
		goto ab
	}
	if int32(1)<<(uint(hy)%32)&82433 != 0 {
		c9 = hw
		goto aa
	}
ab:
	c9 = 0
aa:
	if c9 == 0 {
		goto i
	}
	st = 18
	*(*uint8)(unsafe.Add(a, uint32(hv))) = uint8(st)
i:
	hz = 0
	su = Fn9866(m, hz, 43, i+56, hz)
	a = m.M
	sv = m.ExcPending
	if sv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(su)+8)) = 0
	sw = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(i) <= uint32(sw) {
		goto h
	}
	sx = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn9910(m, i+32, aH)
	a = m.M
	sy = m.ExcPending
	if sy != 0 {
		goto a
	}
	Fn9911(m, sx, i+32, aH)
	a = m.M
	sz = m.ExcPending
	if sz != 0 {
		goto a
	}
	sA = Fn9906(m, l0, 31, i+32, 0)
	a = m.M
	sB = m.ExcPending
	if sB != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, _consts[65]))
	bM = *(*int32)(unsafe.Add(a, uint32(aL)+64))
	*(*int32)(unsafe.Add(a, uint32(aL)+64)) = bM + 1
	da = *(*int32)(unsafe.Add(a, _consts[66]))
	if uint32(bM) < uint32(da) {
		goto bB
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = da << 2
	sD = *(*int32)(unsafe.Add(a, uint32(aL)+68))
	hA = Fn9491(m, sD, da*112)
	a = m.M
	sE = m.ExcPending
	if sE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+68)) = hA
	hB = hA
bC:
	hC = 28
	aM = hB + bM*hC
	hD = 42
	*(*int32)(unsafe.Add(a, uint32(aM)+24)) = hD
	*(*int64)(unsafe.Add(a, uint32(aM)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(aM)+12)) = 4294967295
	sF = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aM)+20)) = sF
	hE = *(*int32)(unsafe.Add(a, _consts[65]))
	sG = *(*int32)(unsafe.Add(a, uint32(hE)+68))
	hF = sG + c7*hC
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(hF)+24)))
	if sH == hD {
		goto bD
	}
	hG = 8
bE:
	sI = *(*int32)(unsafe.Add(a, uint32(hE)+64))
	*(*int32)(unsafe.Add(a, uint32(hF+hG))) = sI
	sJ = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(i) <= uint32(sJ) {
		goto h
	}
	sK = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn9910(m, i+8, hf)
	a = m.M
	sL = m.ExcPending
	if sL != 0 {
		goto a
	}
	Fn9911(m, sK, i+8, hf)
	a = m.M
	sM = m.ExcPending
	if sM != 0 {
		goto a
	}
	hH = 0
	db = Fn9906(m, hH, 31, i+8, hH)
	a = m.M
	sN = m.ExcPending
	if sN != 0 {
		goto a
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(db)+27)) = uint8(hI)
	if hI == 1 {
		goto bF
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(db)+12)) = sQ
bG:
	hP = *(*int32)(unsafe.Add(a, _consts[65]))
	sY = *(*int32)(unsafe.Add(a, uint32(hP)+68))
	hQ = sY + bM*28
	sZ = int32(*(*uint8)(unsafe.Add(a, uint32(hQ)+24)))
	if sZ == 42 {
		goto bH
	}
	hR = 8
bI:
	s0 = *(*int32)(unsafe.Add(a, uint32(hP)+64))
	*(*int32)(unsafe.Add(a, uint32(hQ+hR))) = s0
bJ:
	m.G0 = i + 80
	m.G0 = d
b:
	C0 = m.G0
	m.G0 = C0 + 32
	return
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	fs = 20
	goto bi
bj:
	Fn9934(m, l0, l1, 0)
	a = m.M
	mK = m.ExcPending
	if mK == 0 {
		m.G0 = d
		goto b
	}
a:
	return
bK:
	Fn9882(m)
	a = m.M
	CZ = m.ExcPending
	if CZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	Dm = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Dm
	Dn = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Dn
	Do = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Do
	m.G0 = d
	goto b
Y:
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	AM = m.G0
	c = AM - 80
	m.G0 = c
	AN = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(c) <= uint32(AN) {
		goto B
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	AO = *(*int32)(unsafe.Add(a, _consts[64]))
	kY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn9910(m, c+56, kY)
	a = m.M
	AP = m.ExcPending
	if AP != 0 {
		goto a
	}
	Fn9911(m, AO, c+56, kY)
	a = m.M
	AQ = m.ExcPending
	if AQ != 0 {
		goto a
	}
	kZ = *(*int32)(unsafe.Add(a, _consts[65]))
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+44))
	*(*int32)(unsafe.Add(a, uint32(kZ)+44)) = k0 + 1
	AR = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(AR)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k0
	bj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if bj == 0 {
		ls = q
		lt = q
		goto ac
	}
	k1 = p + 12
	if bj != 1 {
		goto bM
	}
	eG = q
	k5 = q
bN:
	AW = *(*int32)(unsafe.Add(a, uint32(k1+k5<<2)))
	k6 = *(*int32)(unsafe.Add(a, uint32(AW)+8))
	if k6 == 0 {
		bk = eG
		goto ad
	}
	AX = *(*int32)(unsafe.Add(a, uint32(k6)+8))
	bk = AX + eG
ad:
	eH = bj
	eI = 0
bO:
	AY = *(*int32)(unsafe.Add(a, uint32(k1+eI<<2)))
	cg = *(*int32)(unsafe.Add(a, uint32(AY)+8))
	if cg == 0 {
		bl = eH
		goto C
	}
	AZ = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	if AZ == 0 {
		bl = eH
		goto C
	}
	k7 = 0
	ch = cg + 12
bP:
	Fn9872(m, ch)
	a = m.M
	A0 = m.ExcPending
	if A0 != 0 {
		goto a
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(ch)))
	A1 = int32(*(*uint16)(unsafe.Add(a, uint32(k8))))
	if A1 != 64 {
		goto bQ
	}
	A2 = int32(*(*uint8)(unsafe.Add(a, uint32(k8)+16)))
	switch A2 - 4 {
	case 0, 2:
		goto bR
	default:
	}
bQ:
	A5 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	eJ = A5
	lc = 0
bS:
	if eJ == 0 {
		eM = q
		goto ae
	}
	ld = eJ
	eK = p + 12
	eL = q
bT:
	le = *(*int32)(unsafe.Add(a, uint32(eK)))
	lf = *(*int32)(unsafe.Add(a, uint32(le)+8))
	lg = 0
	if base.B2i32(lf == lg)&(eL&1) == lg {
		goto bU
	}
	A6 = *(*int32)(unsafe.Add(a, uint32(le)+4))
	*(*int32)(unsafe.Add(a, _consts[61])) = A6
	Fn11874(m, 64, 8694789, 0)
	a = m.M
	A7 = m.ExcPending
	if A7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	AE = m.G0
	au = AE - 32
	m.G0 = au
	AF = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(AF) < uint32(au) {
		goto bW
	}
	Fn9882(m)
	a = m.M
	AL = m.ExcPending
	if AL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	AC = Fn9883(m, l0, l1, 1, 0, -1)
	a = m.M
	AD = m.ExcPending
	if AD != 0 {
		goto a
	}
	m.G0 = d
	goto b
bY:
	At = Fn9875(m, l0+8, l1)
	a = m.M
	Au = m.ExcPending
	if Au != 0 {
		goto a
	}
	if At != 0 {
		goto bZ
	}
	bi = *(*int32)(unsafe.Add(a, _consts[65]))
	eB = *(*int32)(unsafe.Add(a, uint32(bi)+64))
	*(*int32)(unsafe.Add(a, uint32(bi)+64)) = eB + 1
	eC = *(*int32)(unsafe.Add(a, _consts[66]))
	if uint32(eB) < uint32(eC) {
		goto b0
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = eC << 2
	Ax = *(*int32)(unsafe.Add(a, uint32(bi)+68))
	kQ = Fn9491(m, Ax, eC*112)
	a = m.M
	Ay = m.ExcPending
	if Ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bi)+68)) = kQ
	kR = kQ
b1:
	L = kR + eB*28
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = 33554589
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = -1
	kS = *(*int32)(unsafe.Add(a, _consts[65]))
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+44))
	kU = 1
	*(*int32)(unsafe.Add(a, uint32(kS)+44)) = kT + kU
	Az = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = kT
	AA = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(AA)
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = Az
	AB = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = AB
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = kU
b2:
	m.G0 = d
	goto b
b3:
	kh = 0
	zo = m.G0
	h = zo - 48
	m.G0 = h
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(kh)
	ki = h + 8
	b9 = h + 32
	kj = -1
	ar = kj
	I = kh
	as = kj
	eu = q
	ev = l1 + 12
	kk = q
b4:
	ca = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(ca)+2)))
	if ew&3 == 0 {
		goto o
	}
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(ca))))
	if base.B2i32(ex != 512)&base.B2i32(ex != 256) != 0 {
		goto o
	}
	if ew&1 != 0 {
		goto b5
	}
	if ew&2 == 0 {
		goto o
	}
	if ex != 256 {
		goto o
	}
	kl = 8938631
b6:
	Fn11872(m, 8192, kl, 0)
	a = m.M
	zp = m.ExcPending
	if zp != 0 {
		goto a
	}
o:
	zq = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(h) <= uint32(zq) {
		goto b7
	}
	zr = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn9910(m, h+24, ca)
	a = m.M
	zs = m.ExcPending
	if zs != 0 {
		goto a
	}
	Fn9911(m, zr, h+24, ca)
	a = m.M
	zt = m.ExcPending
	if zt != 0 {
		goto a
	}
	zu = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if zu == 1 {
		goto b8
	}
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if I == 0 {
		goto b9
	}
	if kq&255 != 1 {
		ez = as
		cc = I
		goto af
	}
	zI = *(*int32)(unsafe.Add(a, _consts[65]))
	ks = as
	kt = zI
ca:
	zJ = *(*int32)(unsafe.Add(a, uint32(kt)+68))
	zK = Fn9949(m, zJ+ar*28, l0, I, h)
	a = m.M
	zL = m.ExcPending
	if zL != 0 {
		goto a
	}
	zM = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(zM)
	ez = ks
	cc = I + 1
af:
	zN = Fn9946(m, l0, cc, h+24)
	a = m.M
	zO = m.ExcPending
	if zO != 0 {
		goto a
	}
	at = ar
	J = cc + 1
	bf = ez
	bg = zN
D:
	ku = kk + 1
	zP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(ku) < uint32(zP) {
		ar = at
		I = J
		as = bf
		eu = bg
		ev = ev + 4
		kk = ku
		goto b4
	}
	if J == 0 {
		goto cb
	}
	zW = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if zW != 1 {
		goto cc
	}
	zX = *(*int32)(unsafe.Add(a, _consts[65]))
	zY = *(*int32)(unsafe.Add(a, uint32(zX)+68))
	zZ = Fn9949(m, zY+at*28, l0, J, h)
	a = m.M
	z0 = m.ExcPending
	if z0 != 0 {
		goto a
	}
	cd = J + 1
	g = zZ
cd:
	z1 = *(*int32)(unsafe.Add(a, _consts[65]))
	z2 = *(*int32)(unsafe.Add(a, uint32(z1)+68))
	K = z2 + bf*28
	switch cd - 1 {
	case 0:
		goto ce
	case 1:
		goto cf
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = cd
	Al = 25637644
	kI = *(*int32)(unsafe.Add(a, _consts[65]))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+44))
	kK = 1
	*(*int32)(unsafe.Add(a, uint32(kI)+44)) = kJ + kK
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = kJ
	eA = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(eA)
	*(*uint8)(unsafe.Add(a, uint32(g)+27)) = uint8(eA)
	Am = 56
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(Am)
	An = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = An
	kL = *(*int32)(unsafe.Add(a, _consts[65]))
	bh = *(*int32)(unsafe.Add(a, uint32(kL)+44))
	*(*int32)(unsafe.Add(a, uint32(kL)+44)) = bh + kK
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bh
	kM = cd<<(uint(eA)%32) + 12
	if 32 <= uint32(kM) {
		goto cg
	}
ch:
	if K != g {
		goto ci
	}
j:
	m.G0 = h + 48
	m.G0 = d
	goto b
cj:
	yR = m.G0
	B = yR - 32
	m.G0 = B
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	yS = Fn9880(m, l0+8, ba)
	a = m.M
	yT = m.ExcPending
	if yT != 0 {
		goto a
	}
	if yS != 0 {
		goto ck
	}
	yV = int32(*(*uint16)(unsafe.Add(a, uint32(ba))))
	if yV == 64 {
		goto cl
	}
	zb = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(B) <= uint32(zb) {
		goto cm
	}
	zc = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn9910(m, B+8, ba)
	a = m.M
	zd = m.ExcPending
	if zd != 0 {
		goto a
	}
	Fn9911(m, zc, B+8, ba)
	a = m.M
	ze = m.ExcPending
	if ze != 0 {
		goto a
	}
	zf = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if zf == 1 {
		goto cn
	}
	zg = Fn9906(m, l0, 157, B+8, 0)
	a = m.M
	zh = m.ExcPending
	if zh != 0 {
		goto a
	}
ag:
	m.G0 = B + 32
	m.G0 = d
	goto b
bl:
	Fn9932(m, l0, l1, 0)
	a = m.M
	yQ = m.ExcPending
	if yQ != 0 {
		goto a
	}
	m.G0 = d
	goto b
co:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	yM = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+4)))
	if yM&64 == 0 {
		goto cp
	}
cq:
	yO = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	Fn9933(m, l0, b6, int32(uint32(yO&2048)>>11), 0)
	a = m.M
	yP = m.ExcPending
	if yP != 0 {
		goto a
	}
	m.G0 = d
	goto b
cr:
	Fn9931(m, l0, l1, 0)
	a = m.M
	yL = m.ExcPending
	if yL != 0 {
		goto a
	}
	m.G0 = d
	goto b
cs:
	xE = m.G0
	f = xE - 48
	m.G0 = f
	a0 = l0 + 8
	xF = Fn9874(m, a0, l1)
	a = m.M
	xG = m.ExcPending
	if xG != 0 {
		goto a
	}
	if xF != 0 {
		goto ct
	}
	bX = -1
	a1 = q
	ak = 1
cu:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1+12+a1<<2)))
	if a2 == 0 {
		goto cv
	}
cw:
	al = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	xJ = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	if xJ == 258 {
		goto cx
	}
	xY = int32(*(*uint16)(unsafe.Add(a, uint32(a2)+2)))
	bZ = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	if bZ == 0 {
		goto cy
	}
	xZ = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(f) <= uint32(xZ) {
		goto p
	}
	x0 = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn9910(m, f, bZ)
	a = m.M
	x1 = m.ExcPending
	if x1 != 0 {
		goto a
	}
	Fn9911(m, x0, f, bZ)
	a = m.M
	x2 = m.ExcPending
	if x2 != 0 {
		goto a
	}
	x3 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if x3 != 1 {
		E = f
		goto e
	}
	x4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if x4 != 6 {
		E = f
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eb = int32(*(*int8)(unsafe.Add(a, uint32(b0)+16)))
	if 57 < eb {
		E = f
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	if eb <= 47 {
		goto cz
	}
cA:
	ec = b0 + 16
	ed = f + 24
	an = 0
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	ee = base.B2i32(jz == 45)
	jA = ec + ee
	ef = int32(*(*int8)(unsafe.Add(a, uint32(jA))))
	if base.B2i32(ef == 48)&base.B2i32(2 <= uint32(b1)) != 0 {
		U = an
		goto f
	}
	jB = b1 - ee
	if 10 < jB {
		U = an
		goto f
	}
	if base.B2i32(jB == 10)&base.B2i32(51 <= ef) != 0 {
		U = an
		goto f
	}
	eg = ef - 48
	*(*int32)(unsafe.Add(a, uint32(ed))) = eg
	if jz == 45 {
		goto cB
	}
	jC = 1
cC:
	if b1 != jC {
		goto cD
	}
	b2 = eg
cE:
	x7 = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	if x7 == 45 {
		goto cF
	}
	if b2 < 0 {
		U = an
		goto f
	}
cG:
	U = 1
f:
	if U == 0 {
		E = f
		goto e
	}
	Fn11805(m, f+8)
	a = m.M
	x8 = m.ExcPending
	if x8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 4
	x9 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x9
	E = f
e:
	jI = xY & 65535
	if jI != 0 {
		goto cH
	}
	yf = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(f) <= uint32(yf) {
		goto p
	}
	yg = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn9910(m, f+24, al)
	a = m.M
	yh = m.ExcPending
	if yh != 0 {
		goto a
	}
	jK = yg
cI:
	Fn9911(m, jK, f+24, al)
	a = m.M
	yi = m.ExcPending
	if yi != 0 {
		goto a
	}
	if a1 == 0 {
		goto cJ
	}
	a6 = Fn9866(m, 0, 72, f+24, E)
	a = m.M
	yn = m.ExcPending
	if yn != 0 {
		goto a
	}
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(a6)+27)) = uint8(jM)
	if jM == 1 {
		goto cK
	}
	yq = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = yq
	b4 = a6
	a9 = bX
ah:
	yz = *(*int32)(unsafe.Add(a, uint32(b4)+16))
	jT = 0
	*(*int32)(unsafe.Add(a, uint32(b4)+16)) = yz | base.B2i32(jI != jT)
	if bZ == jT {
		ao = a9
		ap = ak
		goto q
	}
	yA = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if yA != 1 {
		ao = a9
		ap = ak
		goto q
	}
	yB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	ao = a9
	ap = base.B2i32(yB != 6) & ak
q:
	jW = a1 + 1
	yH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(jW) < uint32(yH) {
		bX = ao
		a1 = jW
		ak = ap
		goto cu
	}
	if ap != 0 {
		goto ai
	}
	yI = *(*int32)(unsafe.Add(a, _consts[65]))
	yJ = *(*int32)(unsafe.Add(a, uint32(yI)+68))
	jX = yJ + ao*28
	yK = *(*int32)(unsafe.Add(a, uint32(jX)+16))
	*(*int32)(unsafe.Add(a, uint32(jX)+16)) = yK | 2
ai:
	m.G0 = f + 48
	m.G0 = d
	goto b
cL:
	xn = m.G0
	T = xn - 16
	m.G0 = T
	xo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn11872(m, 8192, 8948896, 0)
	a = m.M
	xp = m.ExcPending
	if xp != 0 {
		goto a
	}
	aj = Fn9465(m)
	a = m.M
	xq = m.ExcPending
	if xq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(aj))) = 94489280513
	xr = 0
	*(*uint8)(unsafe.Add(a, uint32(aj)+26)) = uint8(xr)
	Df = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(aj)+16)) = Df
	xs = int32(*(*uint16)(unsafe.Add(a, _consts[68])))
	*(*uint16)(unsafe.Add(a, uint32(aj)+24)) = uint16(xs)
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(T))) = aj
	xt = Fn9668(m, T)
	a = m.M
	xu = m.ExcPending
	if xu != 0 {
		goto a
	}
	xv = Fn9681(m, 128, xo)
	a = m.M
	xw = m.ExcPending
	if xw != 0 {
		goto a
	}
	jo = Fn9673(m, 516, xt, xv)
	a = m.M
	xx = m.ExcPending
	if xx != 0 {
		goto a
	}
	xy = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(T) <= uint32(xy) {
		goto cM
	}
	xA = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn9910(m, l0, jo)
	a = m.M
	xB = m.ExcPending
	if xB != 0 {
		goto a
	}
	Fn9911(m, xA, l0, jo)
	a = m.M
	xC = m.ExcPending
	if xC != 0 {
		goto a
	}
	Fn11805(m, T)
	a = m.M
	xD = m.ExcPending
	if xD != 0 {
		goto a
	}
	m.G0 = T + 16
	m.G0 = d
	goto b
cN:
	w7 = m.G0
	ah = w7 - 32
	m.G0 = ah
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aZ = *(*int32)(unsafe.Add(a, _consts[65]))
	d3 = *(*int32)(unsafe.Add(a, uint32(aZ)+64))
	*(*int32)(unsafe.Add(a, uint32(aZ)+64)) = d3 + 1
	d4 = *(*int32)(unsafe.Add(a, _consts[66]))
	if uint32(d3) < uint32(d4) {
		goto cO
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = d4 << 2
	w9 = *(*int32)(unsafe.Add(a, uint32(aZ)+68))
	jj = Fn9491(m, w9, d4*112)
	a = m.M
	xa = m.ExcPending
	if xa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+68)) = jj
	jk = jj
cP:
	ai = jk + d3*28
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(ai)+24)) = 33554489
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = -1
	jl = *(*int32)(unsafe.Add(a, _consts[65]))
	d5 = *(*int32)(unsafe.Add(a, uint32(jl)+44))
	*(*int32)(unsafe.Add(a, uint32(jl)+44)) = d5 + 1
	xb = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = d5
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = xb
	xc = 2
	*(*uint8)(unsafe.Add(a, uint32(ah)+8)) = uint8(xc)
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = d5
	xd = int32(*(*uint16)(unsafe.Add(a, uint32(bW))))
	if xd == 256 {
		goto cQ
	}
	xg = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(ah) <= uint32(xg) {
		goto cR
	}
	xh = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn9910(m, l0, bW)
	a = m.M
	xi = m.ExcPending
	if xi != 0 {
		goto a
	}
	Fn9911(m, xh, l0, bW)
	a = m.M
	xj = m.ExcPending
	if xj != 0 {
		goto a
	}
cS:
	jn = 0
	xk = Fn9866(m, jn, 58, ah+8, jn)
	a = m.M
	xl = m.ExcPending
	if xl != 0 {
		goto a
	}
	m.G0 = ah + 32
	m.G0 = d
	goto b
cT:
	v7 = m.G0
	w = v7 - 32
	m.G0 = w
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	switch dP - 512 {
	case 0:
		goto cU
	case 1, 2, 3:
		goto cV
	default:
	}
	i3 = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if dP != 256 {
		goto cW
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)+8))
	wf = int32(*(*uint16)(unsafe.Add(a, uint32(aY))))
	if wf != 64 {
		goto r
	}
	wg = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+16)))
	if wg != 6 {
		goto E
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	wh = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	if wh != 7 {
		goto E
	}
	wi = *(*int32)(unsafe.Add(a, uint32(dR)+16))
	wj = *(*int32)(unsafe.Add(a, uint32(dR+19)))
	if wi^1112493127|(wj^1397506370) != 0 {
		goto E
	}
	wk = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(wk)
	if i3&65535 == 264 {
		goto cX
	}
	i4 = 2
cY:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i4
s:
	m.G0 = w + 32
	m.G0 = d
	goto b
cZ:
	vO = m.G0
	ag = vO - 32
	m.G0 = ag
	iY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	vP = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if vP&2 != 0 {
		goto c0
	}
c1:
	vU = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(vU) < uint32(ag) {
		goto c2
	}
	Fn9882(m)
	a = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	vx = m.G0
	v = vx - 48
	m.G0 = v
	vy = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(vy) < uint32(v) {
		goto c3
	}
	Fn9882(m)
	a = m.M
	vN = m.ExcPending
	if vN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	vl = m.G0
	af = vl - 32
	m.G0 = af
	iT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn9904(m)
	a = m.M
	vm = m.ExcPending
	if vm != 0 {
		goto a
	}
	vn = *(*int32)(unsafe.Add(a, _consts[65]))
	vo = int32(*(*uint8)(unsafe.Add(a, uint32(vn)+5)))
	if vo&16 == 0 {
		goto c5
	}
	Fn11874(m, 64, 8587368, 0)
	a = m.M
	vv = m.ExcPending
	if vv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	uY = m.G0
	u = uY - 48
	m.G0 = u
	dI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	uZ = *(*int32)(unsafe.Add(a, _consts[65]))
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)+4))
	Fn9904(m)
	a = m.M
	u1 = m.ExcPending
	if u1 != 0 {
		goto a
	}
	if dI != 0 {
		goto c6
	}
	dJ = 0
c7:
	if S != 0 {
		goto c8
	}
	vi = Fn9906(m, l0, 160, 0, dJ)
	a = m.M
	vj = m.ExcPending
	if vj != 0 {
		goto a
	}
F:
	m.G0 = u + 48
	m.G0 = d
	goto b
c9:
	uQ = m.G0
	ae = uQ - 32
	m.G0 = ae
	uR = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(ae) <= uint32(uR) {
		goto da
	}
	uT = *(*int32)(unsafe.Add(a, _consts[64]))
	iK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn9910(m, ae+8, iK)
	a = m.M
	uU = m.ExcPending
	if uU != 0 {
		goto a
	}
	Fn9911(m, uT, ae+8, iK)
	a = m.M
	uV = m.ExcPending
	if uV != 0 {
		goto a
	}
	iL = 0
	uW = Fn9866(m, iL, 136, ae+8, iL)
	a = m.M
	uX = m.ExcPending
	if uX != 0 {
		goto a
	}
	dH = 1
	*(*int32)(unsafe.Add(a, uint32(uW)+16)) = dH
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(dH)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dH
	m.G0 = ae + 32
	m.G0 = d
	goto b
bw:
	ts = m.G0
	b = ts - 96
	m.G0 = b
	dl = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	tt = *(*int32)(unsafe.Add(a, _consts[70]))
	tu = *(*int32)(unsafe.Add(a, _consts[62]))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn9913(m, x)
	a = m.M
	tv = m.ExcPending
	if tv != 0 {
		goto a
	}
	tw = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if tw != 256 {
		goto t
	}
	dm = *(*int32)(unsafe.Add(a, uint32(x)+8))
	tx = int32(*(*uint16)(unsafe.Add(a, uint32(dm))))
	if tx != 64 {
		goto t
	}
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+16)))
	if ty != 6 {
		goto t
	}
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+8))
	tz = *(*int32)(unsafe.Add(a, _consts[38]))
	do = *(*int32)(unsafe.Add(a, uint32(tz)+88))
	if dn == do {
		goto aj
	}
	dp = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	tA = *(*int32)(unsafe.Add(a, uint32(do)+12))
	if dp != tA {
		goto t
	}
	h3 = 16
	dq = 0
	if dp == dq {
		du = dq
		goto ak
	}
	dr = dn + h3
	ds = do + h3
	h4 = dp
db:
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	if h5 == h6 {
		goto dc
	}
	du = h5 - h6
ak:
	if du == 0 {
		goto aj
	}
t:
	h8 = Fn9467(m)
	a = m.M
	tB = m.ExcPending
	if tB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = h8
	h9 = 0
	Fn11260(m, h8, h9, 7413, h9)
	a = m.M
	tC = m.ExcPending
	if tC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = 1
	tD = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(b) <= uint32(tD) {
		goto G
	}
	tE = *(*int32)(unsafe.Add(a, _consts[64]))
	tF = Fn9919(m, b+72, x, 3, 0)
	a = m.M
	tG = m.ExcPending
	if tG != 0 {
		goto a
	}
	Fn9911(m, tE, b+72, x)
	a = m.M
	tH = m.ExcPending
	if tH != 0 {
		goto a
	}
	tI = *(*int32)(unsafe.Add(a, _consts[65]))
	dv = *(*int32)(unsafe.Add(a, uint32(tI)+64))
	tJ = Fn9906(m, l0, 169, b+72, 0)
	a = m.M
	tK = m.ExcPending
	if tK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = 0
	tL = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if tL == 512 {
		goto dd
	}
	tN = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(b) <= uint32(tN) {
		goto G
	}
	tO = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn9910(m, b+24, dl)
	a = m.M
	tP = m.ExcPending
	if tP != 0 {
		goto a
	}
	Fn9911(m, tO, b+24, dl)
	a = m.M
	tQ = m.ExcPending
	if tQ != 0 {
		goto a
	}
de:
	*(*int32)(unsafe.Add(a, _consts[62])) = 2
	tR = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(b) <= uint32(tR) {
		goto G
	}
	tS = *(*int32)(unsafe.Add(a, _consts[64]))
	tT = Fn9919(m, b+48, x, 1, 0)
	a = m.M
	tU = m.ExcPending
	if tU != 0 {
		goto a
	}
	Fn9911(m, tS, b+48, x)
	a = m.M
	tV = m.ExcPending
	if tV != 0 {
		goto a
	}
	ia = *(*int32)(unsafe.Add(a, _consts[65]))
	tW = *(*int32)(unsafe.Add(a, uint32(ia)+68))
	tX = *(*int32)(unsafe.Add(a, uint32(ia)+64))
	ad = tW + tX*28
	tY = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	switch tY - 512 {
	case 0:
		goto df
	case 1, 2:
		goto dg
	case 3:
		goto dh
	default:
	}
di:
	t5 = Fn9906(m, b, 22, b+48, b+24)
	a = m.M
	t6 = m.ExcPending
	if t6 != 0 {
		goto a
	}
H:
	ik = 0
	dy = Fn9906(m, ik, 31, b, ik)
	a = m.M
	uf = m.ExcPending
	if uf != 0 {
		goto a
	}
	il = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(dy)+27)) = uint8(il)
	if il == 1 {
		goto dj
	}
	ui = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(dy)+12)) = ui
dk:
	dD = *(*int32)(unsafe.Add(a, _consts[70]))
	is = *(*int32)(unsafe.Add(a, uint32(dD)+20))
	if is == 0 {
		dG = dv
		goto al
	}
	ur = *(*int32)(unsafe.Add(a, uint32(dD)+8))
	us = *(*int32)(unsafe.Add(a, uint32(dD)+16))
	bQ = us
	it = is
dl:
	ut = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+8))))
	if ut == 0 {
		goto dm
	}
	uu = *(*int32)(unsafe.Add(a, uint32(bQ)))
	uv = int32(*(*uint8)(unsafe.Add(a, uint32(uu))))
	switch uv - 2 {
	case 0, 2:
		goto dn
	default:
	}
dm:
	iu = it - 1
	if iu != 0 {
		bQ = bQ + (ur<<1&8 ^ 24)
		it = iu
		goto dl
	}
	dG = dv
al:
	iH = *(*int32)(unsafe.Add(a, _consts[65]))
	uJ = *(*int32)(unsafe.Add(a, uint32(iH)+68))
	iI = uJ + dG*28
	uK = int32(*(*uint8)(unsafe.Add(a, uint32(iI)+24)))
	if uK == 42 {
		goto do
	}
	iJ = 8
dp:
	uL = *(*int32)(unsafe.Add(a, uint32(iH)+64))
	*(*int32)(unsafe.Add(a, uint32(iI+iJ))) = uL
	uM = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn11320(m, uM)
	a = m.M
	uN = m.ExcPending
	if uN != 0 {
		goto a
	}
	uO = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn9487(m, uO)
	a = m.M
	uP = m.ExcPending
	if uP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = tu
	*(*int32)(unsafe.Add(a, _consts[70])) = tt
	m.G0 = b + 96
	m.G0 = d
	goto b
bv:
	s1 = m.G0
	A = s1 - 48
	m.G0 = A
	s2 = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(A) <= uint32(s2) {
		goto am
	}
	hS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s3 = *(*int32)(unsafe.Add(a, _consts[64]))
	hT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s4 = Fn9919(m, A+24, hT, 3, 0)
	a = m.M
	s5 = m.ExcPending
	if s5 != 0 {
		goto a
	}
	Fn9911(m, s3, A+24, hT)
	a = m.M
	s6 = m.ExcPending
	if s6 != 0 {
		goto a
	}
	s7 = *(*int32)(unsafe.Add(a, _consts[65]))
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)+64))
	s9 = Fn9906(m, l0, 169, A+24, 0)
	a = m.M
	ta = m.ExcPending
	if ta != 0 {
		goto a
	}
	tb = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(A) <= uint32(tb) {
		goto am
	}
	tc = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn9910(m, A, hS)
	a = m.M
	td = m.ExcPending
	if td != 0 {
		goto a
	}
	Fn9911(m, tc, A, hS)
	a = m.M
	te = m.ExcPending
	if te != 0 {
		goto a
	}
	hU = 0
	dg = Fn9906(m, hU, 31, A, hU)
	a = m.M
	tf = m.ExcPending
	if tf != 0 {
		goto a
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(dg)+27)) = uint8(hV)
	if hV == 1 {
		goto dq
	}
	ti = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(dg)+12)) = ti
dr:
	h2 = *(*int32)(unsafe.Add(a, _consts[65]))
	tq = *(*int32)(unsafe.Add(a, uint32(h2)+68))
	tr = *(*int32)(unsafe.Add(a, uint32(h2)+64))
	*(*int32)(unsafe.Add(a, uint32(tq+s8*28)+8)) = tr
	m.G0 = A + 48
	m.G0 = d
	goto b
ds:
	rC = m.G0
	R = rC - 32
	m.G0 = R
	rD = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(rD) < uint32(R) {
		goto dt
	}
	Fn9882(m)
	a = m.M
	rO = m.ExcPending
	if rO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
du:
	rj = m.G0
	ab = rj - 32
	m.G0 = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn9913(m, ac)
	a = m.M
	rk = m.ExcPending
	if rk != 0 {
		goto a
	}
	rl = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	switch rl - 513 {
	case 0, 1:
		goto dv
	case 2:
		goto dw
	default:
	}
	rt = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(ab) <= uint32(rt) {
		goto dx
	}
	ru = *(*int32)(unsafe.Add(a, _consts[64]))
	c1 = Fn9919(m, ab+8, ac, 2, 0)
	a = m.M
	rv = m.ExcPending
	if rv != 0 {
		goto a
	}
	Fn9911(m, ru, ab+8, ac)
	a = m.M
	rw = m.ExcPending
	if rw != 0 {
		goto a
	}
	if c1 == 0 {
		goto an
	}
	rx = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+24)))
	if rx != 87 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c1)+16)) = 4
an:
	ry = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if ry == 270 {
		goto dy
	}
	hd = 35
dz:
	rz = Fn9906(m, l0, hd, ab+8, 0)
	a = m.M
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
ao:
	m.G0 = ab + 32
	m.G0 = d
	goto b
dA:
	qY = m.G0
	Z = qY - 32
	m.G0 = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn9913(m, aa)
	a = m.M
	qZ = m.ExcPending
	if qZ != 0 {
		goto a
	}
	q0 = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	switch q0 - 513 {
	case 0, 1:
		goto dB
	case 2:
		goto dC
	default:
	}
	ra = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(Z) <= uint32(ra) {
		goto dD
	}
	rb = *(*int32)(unsafe.Add(a, _consts[64]))
	c0 = Fn9919(m, Z+8, aa, 2, 0)
	a = m.M
	rc = m.ExcPending
	if rc != 0 {
		goto a
	}
	Fn9911(m, rb, Z+8, aa)
	a = m.M
	rd = m.ExcPending
	if rd != 0 {
		goto a
	}
	if c0 == 0 {
		goto ap
	}
	re = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+24)))
	if re != 87 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c0)+16)) = 4
ap:
	rf = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if rf == 272 {
		goto dE
	}
	g5 = 37
dF:
	rg = Fn9906(m, l0, g5, Z+8, 0)
	a = m.M
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
aq:
	m.G0 = Z + 32
	m.G0 = d
	goto b
br:
	p9 = m.G0
	j = p9 - 48
	m.G0 = j
	qa = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(j) <= uint32(qa) {
		goto I
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	qb = *(*int32)(unsafe.Add(a, _consts[64]))
	gC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn9910(m, j+24, gC)
	a = m.M
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
	Fn9911(m, qb, j+24, gC)
	a = m.M
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	if qe == 1 {
		goto dG
	}
	qz = *(*int32)(unsafe.Add(a, _consts[65]))
	qA = *(*int32)(unsafe.Add(a, uint32(qz)+64))
	qB = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if qB == 524 {
		goto dH
	}
	gI = 47
dI:
	bH = Fn9866(m, 0, gI, j+24, 0)
	a = m.M
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	if qD == 2 {
		goto dJ
	}
	gJ = *(*int32)(unsafe.Add(a, _consts[65]))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+44))
	*(*int32)(unsafe.Add(a, uint32(gJ)+44)) = gK + 1
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = gK
dK:
	gL = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gL)
	*(*uint8)(unsafe.Add(a, uint32(bH)+27)) = uint8(gL)
	qF = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = qF
	qG = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(j) <= uint32(qG) {
		goto I
	}
	qH = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn9910(m, j, bG)
	a = m.M
	qI = m.ExcPending
	if qI != 0 {
		goto a
	}
	Fn9911(m, qH, j, bG)
	a = m.M
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	gM = 0
	cU = Fn9866(m, gM, 52, j, gM)
	a = m.M
	qK = m.ExcPending
	if qK != 0 {
		goto a
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(cU)+27)) = uint8(gN)
	if gN == 1 {
		goto dL
	}
	qN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(cU)+12)) = qN
dM:
	gU = *(*int32)(unsafe.Add(a, _consts[65]))
	qV = *(*int32)(unsafe.Add(a, uint32(gU)+68))
	gV = qV + qA*28
	qW = int32(*(*uint8)(unsafe.Add(a, uint32(gV)+24)))
	if qW == 42 {
		goto dN
	}
	gW = 8
dO:
	qX = *(*int32)(unsafe.Add(a, uint32(gU)+64))
	*(*int32)(unsafe.Add(a, uint32(gV+gW))) = qX
dP:
	m.G0 = j + 48
	m.G0 = d
	goto b
dQ:
	pP = m.G0
	n = pP - 48
	m.G0 = n
	pQ = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(pQ) < uint32(n) {
		goto dR
	}
	Fn9882(m)
	a = m.M
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	pz = m.G0
	z = pz - 32
	m.G0 = z
	pA = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(pA) < uint32(z) {
		goto dT
	}
	Fn9882(m)
	a = m.M
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	pc = m.G0
	r = pc - 48
	m.G0 = r
	pd = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(r) <= uint32(pd) {
		goto ar
	}
	gn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	pe = *(*int32)(unsafe.Add(a, _consts[64]))
	gp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn9910(m, r+24, gp)
	a = m.M
	pf = m.ExcPending
	if pf != 0 {
		goto a
	}
	Fn9911(m, pe, r+24, gp)
	a = m.M
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	ph = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(r) <= uint32(ph) {
		goto ar
	}
	pi = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn9910(m, r, gn)
	a = m.M
	pj = m.ExcPending
	if pj != 0 {
		goto a
	}
	Fn9911(m, pi, r, gn)
	a = m.M
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(r)+24)))
	if pl != 1 {
		goto as
	}
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if pm != 1 {
		goto as
	}
	pn = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(pn)
	gq = 8
	gr = l0 + gq
	cQ = r + gq
	cR = r + 32
	po = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if po == 522 {
		goto dU
	}
	pr = Fn11698(m, gr, cQ, cR)
	a = m.M
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
dV:
	Fn11805(m, cR)
	a = m.M
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	Fn11805(m, cQ)
	a = m.M
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
dW:
	m.G0 = r + 48
	m.G0 = d
	goto b
bp:
	ow = m.G0
	e = ow - 48
	m.G0 = e
	ox = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(e) <= uint32(ox) {
		goto at
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	gd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	oy = *(*int32)(unsafe.Add(a, _consts[64]))
	ge = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn9910(m, e+24, ge)
	a = m.M
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	Fn9911(m, oy, e+24, ge)
	a = m.M
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
	oB = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(e) <= uint32(oB) {
		goto at
	}
	oC = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn9910(m, e, gd)
	a = m.M
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	Fn9911(m, oC, e, gd)
	a = m.M
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if oF != 1 {
		goto J
	}
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if oG != 1 {
		goto J
	}
	cO = e + 32
	cP = e + 8
	oH = Fn9870(m, y, cO, cP)
	a = m.M
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	if oH != 0 {
		goto J
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[71])))
	oK = m.T0[oJ].(func(*base.Module, int32, int32, int32) int32)(m, l0+8, cO, cP)
	a = m.M
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	oM = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(oM)
	Fn11805(m, cO)
	a = m.M
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	Fn11805(m, cP)
	a = m.M
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
K:
	m.G0 = e + 48
	m.G0 = d
	goto b
bo:
	nF = m.G0
	l = nF - 48
	m.G0 = l
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn9913(m, F)
	a = m.M
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	nH = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	switch nH - 512 {
	case 0:
		goto dX
	case 1, 2:
		goto dY
	case 3:
		goto dZ
	default:
	}
d0:
	nO = *(*int32)(unsafe.Add(a, _consts[72]))
	nP = Fn9925(m, l+24, F, 2, 0)
	a = m.M
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	nR = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(l) <= uint32(nR) {
		goto L
	}
	nS = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn9910(m, l, Q)
	a = m.M
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	Fn9911(m, nS, l, Q)
	a = m.M
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	nV = Fn9916(m, nO)
	a = m.M
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	nX = Fn9906(m, l0, 26, l+24, l)
	a = m.M
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(nX)+16)) = bB
M:
	m.G0 = l + 48
	m.G0 = d
	goto b
bs:
	mV = m.G0
	C = mV - 48
	m.G0 = C
	mW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	mX = int32(*(*uint16)(unsafe.Add(a, uint32(ct))))
	if mX == 71 {
		goto d1
	}
	Fn9928(m, C+24, ct, 512)
	a = m.M
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
d2:
	az = *(*int32)(unsafe.Add(a, _consts[65]))
	cu = *(*int32)(unsafe.Add(a, uint32(az)+64))
	*(*int32)(unsafe.Add(a, uint32(az)+64)) = cu + 1
	cv = *(*int32)(unsafe.Add(a, _consts[66]))
	if uint32(cu) < uint32(cv) {
		goto d3
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = cv << 2
	m1 = *(*int32)(unsafe.Add(a, uint32(az)+68))
	fw = Fn9491(m, m1, cv*112)
	a = m.M
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(az)+68)) = fw
	fx = fw
d4:
	o = fx + cu*28
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = 4294967295
	m3 = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+26)) = uint16(m3)
	m4 = 68
	*(*uint8)(unsafe.Add(a, uint32(o)+24)) = uint8(m4)
	m5 = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = m5
	if l0 != 0 {
		goto d5
	}
d6:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(C)+24)))
	if cw != 1 {
		goto d7
	}
	m8 = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+25)) = uint8(m8)
	m9 = *(*int32)(unsafe.Add(a, uint32(C)+32))
	na = Fn9923(m, m9)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = na
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+25)))
	if fB != 1 {
		fX = fB
		goto au
	}
	nc = 25637644
	fC = *(*int32)(unsafe.Add(a, _consts[65]))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+56))
	fE = 4
	*(*int32)(unsafe.Add(a, uint32(fC)+56)) = fD + fE
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = fD
	fF = *(*int32)(unsafe.Add(a, _consts[73]))
	nd = *(*int32)(unsafe.Add(a, _consts[65]))
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+124))
	nf = *(*int32)(unsafe.Add(a, uint32(o)+4))
	D = *(*int32)(unsafe.Add(a, uint32(ne+nf<<(uint(fE)%32))+16))
	fG = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if fG == 0 {
		goto d8
	}
	cx = fG
d9:
	cy = *(*int32)(unsafe.Add(a, uint32(fF)+16))
	ni = *(*int32)(unsafe.Add(a, uint32(fF)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(cy+(ni|cx)<<2)))
	if fH == -1 {
		goto ea
	}
	cz = fH + cy
	fI = *(*int32)(unsafe.Add(a, uint32(cz)+20))
	if fI == D {
		cB = cz
		goto av
	}
	by = cz
	bz = fI
eb:
	nj = *(*int32)(unsafe.Add(a, uint32(by)+16))
	if nj != cx {
		goto N
	}
	if bz == 0 {
		goto N
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	nk = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if fJ != nk {
		goto N
	}
	nl = Fn28009(m, bz+16, D+16, fJ)
	a = m.M
	if nl == 0 {
		cB = by
		goto av
	}
N:
	fK = *(*int32)(unsafe.Add(a, uint32(by)+12))
	if fK == -1 {
		goto ec
	}
	cA = fK + cy
	fL = *(*int32)(unsafe.Add(a, uint32(cA)+20))
	if fL != D {
		by = cA
		bz = fL
		goto eb
	}
	cB = cA
av:
	bA = cB
aw:
	if bA != 0 {
		goto ed
	}
	aB = 0
	fN = *(*int32)(unsafe.Add(a, _consts[74]))
	if fN == aB {
		k = aB
		goto c
	}
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+4))
	nq = *(*int32)(unsafe.Add(a, uint32(fO)+12))
	N = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if nq != N {
		k = aB
		goto c
	}
	fP = 16
	fQ = fO + fP
	fR = D + fP
	if fQ == fR {
		goto ee
	}
	if N == 0 {
		goto ax
	}
	cC = fQ
	cD = fR
	fS = N
ef:
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(nr)+uint32(_consts[75]))))
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(ns)+uint32(_consts[75]))))
	if fT == fU {
		goto eg
	}
	cF = fT - fU
ay:
	if cF != 0 {
		k = aB
		goto c
	}
	fW = *(*int32)(unsafe.Add(a, _consts[74]))
	if fW == 0 {
		k = aB
		goto c
	}
	O = fW
u:
	X = 0
	nw = *(*int32)(unsafe.Add(a, uint32(O)+240))
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+64))
	if nx != 7274 {
		k = X
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+188))
	if P == 0 {
		k = X
		goto c
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if fZ&1 != 0 {
		goto eh
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Y = *(*int32)(unsafe.Add(a, _consts[74]))
	if f0 == Y {
		goto ei
	}
	if fZ&4 != 0 {
		k = X
		goto c
	}
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(f0)+16)))
	if ny&8 == 0 {
		k = X
		goto c
	}
	if Y != 0 {
		goto ej
	}
ek:
	f1 = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if f1 != 0 {
		goto el
	}
	f2 = P
em:
	cH = *(*int32)(unsafe.Add(a, uint32(f2)+12))
	if cH != 0 {
		goto en
	}
eo:
	if Y == 0 {
		goto ep
	}
	cJ = Y
eq:
	f4 = base.B2i32(cH == cJ)
	if f4 == 0 {
		goto er
	}
es:
	cK = f4
az:
	if cK == 0 {
		k = X
		goto c
	}
	nA = *(*int32)(unsafe.Add(a, uint32(O)+188))
	k = nA
c:
	nB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nC = Fn9937(m, C, mW, k, nB, 0)
	a = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	Fn9897(m, C)
	a = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	m.G0 = C + 48
	m.G0 = d
	goto b
bn:
	Fn9898(m, l0, l1, 0)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	m.G0 = d
	goto b
bm:
	fv = 0
	Fn9896(m, l0, l1, fv, fv)
	a = m.M
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	m.G0 = d
	goto b
z:
	mO = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(d) <= uint32(mO) {
		goto bK
	}
	mP = *(*int32)(unsafe.Add(a, _consts[64]))
	fu = 0
	mQ = Fn9919(m, l0, l1, fu, fu)
	a = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	Fn9911(m, mP, l0, l1)
	a = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	m.G0 = d
	goto b
et:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	mL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ft
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = mL
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cs
	if ft&65280 != 0 {
		goto eu
	}
ev:
	mN = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(mN)
	m.G0 = d
	goto b
bk:
	switch ay + -64 {
	case 0:
		goto et
	case 1:
		goto co
	case 2, 4, 6, 7, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 122, 123, 124, 125, 126, 127, 128, 129, 130, 131, 132, 133, 134, 135, 136, 137, 138, 139, 140, 141, 142, 143, 144, 145, 146, 147, 148, 149, 150, 151, 152, 153, 154, 155, 156, 157, 158, 159, 160, 161, 162, 163, 164, 165, 166, 167, 168, 169, 170, 171, 172, 173, 174, 175, 176, 177, 178, 179, 180, 181, 182, 183, 184, 185, 186, 187, 188, 189, 190, 191, 194, 198, 212, 213, 214, 215, 216, 217, 218:
		goto Y
	case 3:
		goto bL
	case 5, 8:
		goto bX
	case 65:
		goto cs
	case 66:
		goto b3
	case 192:
		goto z
	case 193:
		goto cr
	case 195, 196:
		goto dQ
	case 197:
		goto ds
	case 199, 200:
		goto cT
	case 201:
		goto cN
	case 202:
		goto cL
	case 203:
		goto c9
	case 204:
		goto cZ
	case 205:
		goto dS
	case 206, 207:
		goto du
	case 208, 209:
		goto dA
	case 210:
		goto c4
	case 211:
		goto cj
	case 219:
		goto bV
	default:
		goto bY
	}
eu:
	mM = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = mM + 1
	goto ev
d1:
	Fn9887(m, C+24, ct, 0)
	a = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	goto d2
d3:
	m0 = *(*int32)(unsafe.Add(a, uint32(az)+68))
	fx = m0
	goto d4
d5:
	fy = *(*int32)(unsafe.Add(a, _consts[65]))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+44))
	*(*int32)(unsafe.Add(a, uint32(fy)+44)) = fz + 1
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = fz
	fA = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(fA)
	*(*uint8)(unsafe.Add(a, uint32(o)+27)) = uint8(fA)
	m6 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = m6
	goto d6
au:
	W = 0
	if fX != 0 {
		k = W
		goto c
	}
	nt = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if nt&15 != 1 {
		k = W
		goto c
	}
	fY = *(*int32)(unsafe.Add(a, _consts[65]))
	if fY == 0 {
		k = W
		goto c
	}
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(fY)+6)))
	if nu&64 != 0 {
		k = W
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, _consts[74]))
	if cG == 0 {
		k = W
		goto c
	}
	nv = *(*int32)(unsafe.Add(a, uint32(cG)+16))
	if nv&2 != 0 {
		k = W
		goto c
	}
	O = cG
	goto u
d7:
	*(*uint8)(unsafe.Add(a, uint32(o)+25)) = uint8(cw)
	m7 = *(*int32)(unsafe.Add(a, uint32(C)+32))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = m7
	fX = cw
	goto au
d8:
	ng = Fn11774(m, D)
	a = m.M
	nh = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cx = nh
	goto d9
ea:
	bA = 0
	goto aw
ec:
	bA = 0
	goto aw
ed:
	fM = *(*int32)(unsafe.Add(a, _consts[69]))
	aA = *(*int32)(unsafe.Add(a, uint32(bA)))
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if nm == 1 {
		goto ew
	}
	if fM&8192 == 0 {
		O = aA
		goto u
	}
	nn = *(*int32)(unsafe.Add(a, uint32(aA)+320))
	no = *(*int32)(unsafe.Add(a, _consts[65]))
	np = *(*int32)(unsafe.Add(a, uint32(no)+104))
	if nn == np {
		O = aA
		goto u
	}
	k = 0
	goto c
ew:
	if fM&16 == 0 {
		O = aA
		goto u
	}
	k = 0
	goto c
ee:
	cF = 0
	goto ay
ax:
	cF = base.B2i32(uint32(N) < uint32(N)) - base.B2i32(uint32(N) < uint32(N))
	goto ay
eg:
	cE = 1
	fV = fS - cE
	if fV != 0 {
		cC = cC + cE
		cD = cD + cE
		fS = fV
		goto ef
	}
	goto ax
eh:
	k = P
	goto c
ei:
	k = P
	goto c
ej:
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	if nz&8 == 0 {
		k = X
		goto c
	}
	goto ek
el:
	f2 = f1
	goto em
en:
	cI = cH
ex:
	if Y == cI {
		goto ey
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	if f3 != 0 {
		cI = f3
		goto ex
	}
	goto eo
ey:
	cK = 1
	goto az
ep:
	cK = 0
	goto az
er:
	f5 = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	if f5 != 0 {
		cJ = f5
		goto eq
	}
	goto es
L:
	Fn9882(m)
	a = m.M
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dY:
	oj = *(*int32)(unsafe.Add(a, _consts[72]))
	ok = Fn9917(m, l0, F, 2)
	a = m.M
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	om = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(l) <= uint32(om) {
		goto L
	}
	on = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn9910(m, l, Q)
	a = m.M
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	Fn9911(m, on, l, Q)
	a = m.M
	op = m.ExcPending
	if op != 0 {
		goto a
	}
	bD = Fn9916(m, oj)
	a = m.M
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
	or = 28
	*(*uint8)(unsafe.Add(a, uint32(bD)+24)) = uint8(or)
	gb = 2
	*(*uint8)(unsafe.Add(a, uint32(bD)+27)) = uint8(gb)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gb)
	os = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	*(*int32)(unsafe.Add(a, uint32(bD)+16)) = bB
	gc = 0
	ot = Fn9866(m, gc, 137, l, gc)
	a = m.M
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ot)+16)) = os
	goto M
k:
	ob = *(*int32)(unsafe.Add(a, _consts[72]))
	oc = Fn9915(m, l0, F, 2, 0)
	a = m.M
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	Fn9926(m, l, Q, F)
	a = m.M
	oe = m.ExcPending
	if oe != 0 {
		goto a
	}
	cN = Fn9916(m, ob)
	a = m.M
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	f9 = 2
	*(*uint8)(unsafe.Add(a, uint32(cN)+27)) = uint8(f9)
	*(*int32)(unsafe.Add(a, uint32(cN)+16)) = bB
	og = 27
	*(*uint8)(unsafe.Add(a, uint32(cN)+24)) = uint8(og)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f9)
	ga = 0
	oh = Fn9866(m, ga, 137, l, ga)
	a = m.M
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	goto M
dZ:
	nZ = *(*int32)(unsafe.Add(a, _consts[72]))
	n0 = Fn9925(m, l0, F, 2, 0)
	a = m.M
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	n2 = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(l) <= uint32(n2) {
		goto L
	}
	n3 = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn9910(m, l, Q)
	a = m.M
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	Fn9911(m, n3, l, Q)
	a = m.M
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	bC = Fn9916(m, nZ)
	a = m.M
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	n7 = 29
	*(*uint8)(unsafe.Add(a, uint32(bC)+24)) = uint8(n7)
	f7 = 2
	*(*uint8)(unsafe.Add(a, uint32(bC)+27)) = uint8(f7)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f7)
	n8 = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	*(*int32)(unsafe.Add(a, uint32(bC)+16)) = bB
	f8 = 0
	n9 = Fn9866(m, f8, 137, l, f8)
	a = m.M
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n9)+16)) = n8
	goto M
dX:
	f6 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	nI = int32(*(*uint16)(unsafe.Add(a, uint32(f6))))
	if nI != 256 {
		goto k
	}
	cL = *(*int32)(unsafe.Add(a, uint32(f6)+8))
	nJ = int32(*(*uint16)(unsafe.Add(a, uint32(cL))))
	if nJ != 64 {
		goto k
	}
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+16)))
	if nK != 6 {
		goto k
	}
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	nL = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	if nL != 7 {
		goto k
	}
	nM = *(*int32)(unsafe.Add(a, uint32(cM)+16))
	nN = *(*int32)(unsafe.Add(a, uint32(cM+19)))
	if nM^1112493127|(nN^1397506370) != 0 {
		goto k
	}
	goto d0
at:
	Fn9882(m)
	a = m.M
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if y&65534 == 16 {
		goto ez
	}
	if y != 8 {
		aC = y
		goto v
	}
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if oX != 1 {
		goto O
	}
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	switch oY - 6 {
	case 0:
		goto O
	case 1:
		goto eA
	default:
	}
	Fn11647(m, e+32)
	a = m.M
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
O:
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if o2 != 1 {
		goto P
	}
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	switch o3 - 6 {
	case 0:
		goto P
	case 1:
		goto eB
	default:
	}
	Fn11647(m, e+8)
	a = m.M
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
P:
	gk = 8
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if o7 == 1 {
		goto eC
	}
	gl = gk
eD:
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if o8 != 1 {
		goto eE
	}
	gm = gl
eF:
	aC = gm
v:
	o9 = Fn9906(m, l0, aC&255, e+24, e)
	a = m.M
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	goto K
ez:
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if oP == 1 {
		goto eG
	}
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if oT != 1 {
		aC = y
		goto v
	}
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if uint32((oU-4)&255) < 253 {
		aC = y
		goto v
	}
	oV = Fn9906(m, l0, 123, e+24, 0)
	a = m.M
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if y == 16 {
		goto eH
	}
	gi = int32(int64(int32(-1)<<(uint(gh)%32)) + int64(int32(1022)))
eI:
	*(*int32)(unsafe.Add(a, uint32(oV)+16)) = gi
	goto K
eG:
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	if uint32((oQ-4)&255) < 253 {
		aC = y
		goto v
	}
	oR = Fn9906(m, l0, 123, e, 0)
	a = m.M
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	if y == 16 {
		goto eJ
	}
	gg = int32(int64(int32(-1)<<(uint(gf)%32)) + int64(int32(1022)))
eK:
	*(*int32)(unsafe.Add(a, uint32(oR)+16)) = gg
	goto K
eJ:
	gg = int32(1) << (uint(gf) % 32)
	goto eK
eH:
	gi = int32(1) << (uint(gh) % 32)
	goto eI
eA:
	gj = e + 24
	oZ = Fn9906(m, gj, 51, gj, 0)
	a = m.M
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(oZ)+16)) = 6
	goto O
eB:
	o4 = Fn9906(m, e, 51, e, 0)
	a = m.M
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o4)+16)) = 6
	goto P
eC:
	gl = 53
	goto eD
eE:
	gm = gk
	goto eF
ar:
	Fn9882(m)
	a = m.M
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	pv = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if pv == 522 {
		goto eL
	}
	gs = 21
eM:
	pw = Fn9906(m, l0, gs, r, r+24)
	a = m.M
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	goto dW
dU:
	pp = Fn11697(m, gr, cQ, cR)
	a = m.M
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
	goto dV
eL:
	gs = 20
	goto eM
aA:
	m.G0 = z + 32
	m.G0 = d
	goto b
w:
	pN = Fn9906(m, l0, aD&255, z+8, 0)
	a = m.M
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	goto aA
dT:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	pB = *(*int32)(unsafe.Add(a, _consts[64]))
	gt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn9910(m, z+8, gt)
	a = m.M
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	Fn9911(m, pB, z+8, gt)
	a = m.M
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if pE != 1 {
		goto w
	}
	cS = z + 16
	switch aD - 13 {
	case 0:
		goto eN
	case 1:
		goto eO
	default:
	}
	if aD != 52 {
		goto Q
	}
eO:
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(z)+24)))
	if pH == 5 {
		goto w
	}
Q:
	if aD == 14 {
		goto eP
	}
	gv = 0
eQ:
	if aD == 13 {
		goto eR
	}
	gw = gv
eS:
	pI = m.T0[gw].(func(*base.Module, int32, int32) int32)(m, l0+8, cS)
	a = m.M
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	pK = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(pK)
	Fn11805(m, cS)
	a = m.M
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	goto aA
eN:
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(z)+24)))
	if gu == 6 {
		goto Q
	}
	if uint32(gu) < 4 {
		goto w
	}
	pF = Fn9869(m, cS)
	a = m.M
	pG = m.ExcPending
	if pG != 0 {
		goto a
	}
	if pF != 0 {
		goto Q
	}
	goto w
eP:
	gv = 8569
	goto eQ
eR:
	gw = 8568
	goto eS
aB:
	m.G0 = n + 48
	m.G0 = d
	goto b
aC:
	gB = n + 32
	p4 = *(*int32)(unsafe.Add(a, _consts[76]))
	p5 = m.T0[p4].(func(*base.Module, int32, int32, int32) int32)(m, l0+8, gB, n)
	a = m.M
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	p7 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(p7)
	Fn11805(m, gB)
	a = m.M
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	goto aB
dR:
	pR = *(*int32)(unsafe.Add(a, _consts[64]))
	gx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn9910(m, n+24, gx)
	a = m.M
	pS = m.ExcPending
	if pS != 0 {
		goto a
	}
	Fn9911(m, pR, n+24, gx)
	a = m.M
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(n)+24)))
	if pU != 1 {
		bF = bE
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 4
	if bE&65535 == 259 {
		goto eT
	}
	gy = -1
eU:
	*(*int32)(unsafe.Add(a, uint32(n))) = gy
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(n)+40)))
	switch pV - 6 {
	case 0:
		goto eV
	case 1:
		bF = bE
	default:
		goto aC
	}
R:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 4
	gz = 1
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(gz)
	if bF&65535 == 259 {
		goto eW
	}
	gA = -1
eX:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = gA
	p1 = Fn9906(m, l0, 3, n+24, n)
	a = m.M
	p2 = m.ExcPending
	if p2 != 0 {
		goto a
	}
	goto aB
eT:
	gy = 1
	goto eU
eV:
	cT = *(*int32)(unsafe.Add(a, uint32(n)+32))
	pW = int32(*(*int8)(unsafe.Add(a, uint32(cT)+16)))
	if 57 < pW {
		bF = bE
		goto R
	}
	pX = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	aE = 0
	pY = Fn11638(m, cT+16, pX, aE, aE, aE, aE, aE)
	a = m.M
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
	if pY != 0 {
		goto aC
	}
	p0 = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	bF = p0
	goto R
eW:
	gA = gz
	goto eX
aD:
	gT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if qQ != 6 {
		cX = gT
		goto aE
	}
	qR = *(*int32)(unsafe.Add(a, _consts[77]))
	bI = m.T0[qR].(func(*base.Module, int32) int32)(m, gT)
	a = m.M
	qS = m.ExcPending
	if qS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bI
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+4)))
	if qT&64 == 0 {
		cX = bI
		goto aE
	}
	qU = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(qU)
	cX = bI
aE:
	C1 = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	cY = gS + aG<<4
	*(*int32)(unsafe.Add(a, uint32(cY)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(cY)+4)) = C1
	*(*int32)(unsafe.Add(a, uint32(cY))) = cX
	*(*int32)(unsafe.Add(a, uint32(cU)+12)) = aG
	goto dM
eY:
	qP = *(*int32)(unsafe.Add(a, uint32(aF)+124))
	gS = qP
	goto aD
I:
	Fn9882(m)
	a = m.M
	qO = m.ExcPending
	if qO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dG:
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if gD == 524 {
		goto eZ
	}
	gE = gD
e0:
	if gE&65535 != 525 {
		goto aF
	}
	qi = Fn11668(m, j+32)
	a = m.M
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	if qi == 0 {
		goto aF
	}
e1:
	qk = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(qk)
	ql = Fn11668(m, j+32)
	a = m.M
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	if ql != 0 {
		goto e2
	}
	gF = 2
e3:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = gF
aG:
	Fn11805(m, j+32)
	a = m.M
	qy = m.ExcPending
	if qy != 0 {
		goto a
	}
	goto dP
aF:
	qn = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(j) <= uint32(qn) {
		goto I
	}
	qo = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn9910(m, j, bG)
	a = m.M
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	Fn9911(m, qo, j, bG)
	a = m.M
	qq = m.ExcPending
	if qq != 0 {
		goto a
	}
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if qr == 1 {
		goto e4
	}
	qw = Fn9906(m, l0, 52, j, 0)
	a = m.M
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	goto aG
eZ:
	qf = Fn11668(m, j+32)
	a = m.M
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
	if qf == 0 {
		goto e1
	}
	qh = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	gE = qh
	goto e0
e2:
	gF = 3
	goto e3
e4:
	qs = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(qs)
	gG = j + 8
	qt = Fn11668(m, gG)
	a = m.M
	qu = m.ExcPending
	if qu != 0 {
		goto a
	}
	if qt != 0 {
		goto e5
	}
	gH = 2
e6:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = gH
	Fn11805(m, gG)
	a = m.M
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	goto aG
e5:
	gH = 3
	goto e6
dH:
	gI = 46
	goto dI
dJ:
	qE = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = qE
	goto dK
dL:
	aF = *(*int32)(unsafe.Add(a, _consts[65]))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+116))
	*(*int32)(unsafe.Add(a, uint32(aF)+116)) = aG + 1
	cV = *(*int32)(unsafe.Add(a, _consts[78]))
	if uint32(aG) < uint32(cV) {
		goto eY
	}
	gO = cV
	gP = cV << 4
e7:
	gQ = gP + 256
	cW = gO + 16
	if uint32(cW) <= uint32(aG) {
		gO = cW
		gP = gQ
		goto e7
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = cW
	qL = *(*int32)(unsafe.Add(a, uint32(aF)+124))
	gR = Fn9491(m, qL, gQ)
	a = m.M
	qM = m.ExcPending
	if qM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+124)) = gR
	gS = gR
	goto aD
dN:
	gW = 4
	goto dO
dD:
	Fn9882(m)
	a = m.M
	ri = m.ExcPending
	if ri != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dC:
	cZ = 0
	bK = Fn9918(m, cZ, aa, 2, cZ, cZ)
	a = m.M
	q7 = m.ExcPending
	if q7 != 0 {
		goto a
	}
	g1 = *(*int32)(unsafe.Add(a, _consts[65]))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+44))
	*(*int32)(unsafe.Add(a, uint32(g1)+44)) = g2 + 1
	q8 = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = g2
	g3 = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(g3)
	*(*uint8)(unsafe.Add(a, uint32(bK)+27)) = uint8(g3)
	if q8 == 272 {
		goto e8
	}
	g4 = 41
e9:
	*(*uint8)(unsafe.Add(a, uint32(bK)+24)) = uint8(g4)
	q9 = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q9
	goto aq
dB:
	q1 = *(*int32)(unsafe.Add(a, _consts[72]))
	q2 = Fn9917(m, 0, aa, 2)
	a = m.M
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	bJ = Fn9916(m, q1)
	a = m.M
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	gX = *(*int32)(unsafe.Add(a, _consts[65]))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+44))
	*(*int32)(unsafe.Add(a, uint32(gX)+44)) = gY + 1
	q5 = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = gY
	gZ = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gZ)
	*(*uint8)(unsafe.Add(a, uint32(bJ)+27)) = uint8(gZ)
	if q5 == 272 {
		goto fa
	}
	g0 = -121
fb:
	*(*uint8)(unsafe.Add(a, uint32(bJ)+24)) = uint8(g0)
	q6 = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q6
	goto aq
fa:
	g0 = -122
	goto fb
e8:
	g4 = 40
	goto e9
dE:
	g5 = 36
	goto dF
dx:
	Fn9882(m)
	a = m.M
	rB = m.ExcPending
	if rB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dw:
	g9 = 0
	ha = Fn9918(m, l0, ac, 2, g9, g9)
	a = m.M
	rr = m.ExcPending
	if rr != 0 {
		goto a
	}
	hb = 2
	*(*uint8)(unsafe.Add(a, uint32(ha)+27)) = uint8(hb)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(hb)
	rs = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if rs == 270 {
		goto fc
	}
	hc = 39
fd:
	*(*uint8)(unsafe.Add(a, uint32(ha)+24)) = uint8(hc)
	goto ao
dv:
	rm = *(*int32)(unsafe.Add(a, _consts[72]))
	rn = Fn9917(m, l0, ac, 2)
	a = m.M
	ro = m.ExcPending
	if ro != 0 {
		goto a
	}
	g6 = Fn9916(m, rm)
	a = m.M
	rp = m.ExcPending
	if rp != 0 {
		goto a
	}
	g7 = 2
	*(*uint8)(unsafe.Add(a, uint32(g6)+27)) = uint8(g7)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(g7)
	rq = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if rq == 270 {
		goto fe
	}
	g8 = -123
ff:
	*(*uint8)(unsafe.Add(a, uint32(g6)+24)) = uint8(g8)
	goto ao
fe:
	g8 = -124
	goto ff
fc:
	hc = 38
	goto fd
dy:
	hd = 34
	goto dz
fg:
	m.G0 = d
	goto b
dt:
	rE = *(*int32)(unsafe.Add(a, _consts[64]))
	he = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn9910(m, R+8, he)
	a = m.M
	rF = m.ExcPending
	if rF != 0 {
		goto a
	}
	Fn9911(m, rE, R+8, he)
	a = m.M
	rG = m.ExcPending
	if rG != 0 {
		goto a
	}
	rH = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	switch rH - 1 {
	case 0:
		goto fh
	default:
	case 17:
		goto fi
	}
	rL = Fn9906(m, l0, 51, R+8, 0)
	a = m.M
	rM = m.ExcPending
	if rM != 0 {
		goto a
	}
	rN = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*int32)(unsafe.Add(a, uint32(rL)+16)) = rN
aH:
	m.G0 = R + 32
	goto fg
fh:
	Fn11872(m, 64, 8903252, 0)
	a = m.M
	rK = m.ExcPending
	if rK != 0 {
		goto a
	}
	goto aH
fi:
	rI = Fn9906(m, l0, 52, R+8, 0)
	a = m.M
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	goto aH
aI:
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	sT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if sT != 6 {
		de = hO
		goto aJ
	}
	sU = *(*int32)(unsafe.Add(a, _consts[77]))
	bN = m.T0[sU].(func(*base.Module, int32) int32)(m, hO)
	a = m.M
	sV = m.ExcPending
	if sV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bN
	sW = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+4)))
	if sW&64 == 0 {
		de = bN
		goto aJ
	}
	sX = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(sX)
	de = bN
aJ:
	C3 = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	df = hN + aO<<4
	*(*int32)(unsafe.Add(a, uint32(df)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(df)+4)) = C3
	*(*int32)(unsafe.Add(a, uint32(df))) = de
	*(*int32)(unsafe.Add(a, uint32(db)+12)) = aO
	goto bG
fj:
	sS = *(*int32)(unsafe.Add(a, uint32(aN)+124))
	hN = sS
	goto aI
h:
	Fn9882(m)
	a = m.M
	sR = m.ExcPending
	if sR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	rV = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(i) <= uint32(rV) {
		goto h
	}
	hh = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	rW = *(*int32)(unsafe.Add(a, _consts[64]))
	hi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn9910(m, i+56, hi)
	a = m.M
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	Fn9911(m, rW, i+56, hi)
	a = m.M
	rY = m.ExcPending
	if rY != 0 {
		goto a
	}
	rZ = *(*int32)(unsafe.Add(a, _consts[65]))
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)+64))
	r1 = Fn9906(m, l0, 152, i+56, 0)
	a = m.M
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	r3 = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(i) <= uint32(r3) {
		goto h
	}
	r4 = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn9910(m, i+32, hh)
	a = m.M
	r5 = m.ExcPending
	if r5 != 0 {
		goto a
	}
	Fn9911(m, r4, i+32, hh)
	a = m.M
	r6 = m.ExcPending
	if r6 != 0 {
		goto a
	}
	hj = 0
	c2 = Fn9906(m, hj, 31, i+32, hj)
	a = m.M
	r7 = m.ExcPending
	if r7 != 0 {
		goto a
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(c2)+27)) = uint8(hk)
	if hk == 1 {
		goto fk
	}
	sa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c2)+12)) = sa
fl:
	hr = *(*int32)(unsafe.Add(a, _consts[65]))
	sh = *(*int32)(unsafe.Add(a, uint32(hr)+68))
	hs = sh + r0*28
	si = int32(*(*uint8)(unsafe.Add(a, uint32(hs)+24)))
	if si == 42 {
		goto fm
	}
	ht = 8
fn:
	sj = *(*int32)(unsafe.Add(a, uint32(hr)+64))
	*(*int32)(unsafe.Add(a, uint32(hs+ht))) = sj
	goto bJ
Z:
	if aH != 0 {
		goto bA
	}
	goto A
by:
	if aH != 0 {
		hg = 9006005
		goto bz
	}
	Fn11872(m, 64, 9006117, 0)
	a = m.M
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
	goto A
aK:
	hq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if sc != 6 {
		c5 = hq
		goto aL
	}
	sd = *(*int32)(unsafe.Add(a, _consts[77]))
	bL = m.T0[sd].(func(*base.Module, int32) int32)(m, hq)
	a = m.M
	se = m.ExcPending
	if se != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bL
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+4)))
	if sf&64 == 0 {
		c5 = bL
		goto aL
	}
	sg = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(sg)
	c5 = bL
aL:
	C2 = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	c6 = hp + aK<<4
	*(*int32)(unsafe.Add(a, uint32(c6)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c6)+4)) = C2
	*(*int32)(unsafe.Add(a, uint32(c6))) = c5
	*(*int32)(unsafe.Add(a, uint32(c2)+12)) = aK
	goto fl
fo:
	sb = *(*int32)(unsafe.Add(a, uint32(aJ)+124))
	hp = sb
	goto aK
fk:
	aJ = *(*int32)(unsafe.Add(a, _consts[65]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+116))
	*(*int32)(unsafe.Add(a, uint32(aJ)+116)) = aK + 1
	c3 = *(*int32)(unsafe.Add(a, _consts[78]))
	if uint32(aK) < uint32(c3) {
		goto fo
	}
	hl = c3
	hm = c3 << 4
fp:
	hn = hm + 256
	c4 = hl + 16
	if uint32(c4) <= uint32(aK) {
		hl = c4
		hm = hn
		goto fp
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = c4
	r8 = *(*int32)(unsafe.Add(a, uint32(aJ)+124))
	ho = Fn9491(m, r8, hn)
	a = m.M
	r9 = m.ExcPending
	if r9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+124)) = ho
	hp = ho
	goto aK
fm:
	ht = 4
	goto fn
bB:
	sC = *(*int32)(unsafe.Add(a, uint32(aL)+68))
	hB = sC
	goto bC
bD:
	hG = 4
	goto bE
bF:
	aN = *(*int32)(unsafe.Add(a, _consts[65]))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+116))
	*(*int32)(unsafe.Add(a, uint32(aN)+116)) = aO + 1
	dc = *(*int32)(unsafe.Add(a, _consts[78]))
	if uint32(aO) < uint32(dc) {
		goto fj
	}
	hJ = dc
	hK = dc << 4
fq:
	hL = hK + 256
	dd = hJ + 16
	if uint32(dd) <= uint32(aO) {
		hJ = dd
		hK = hL
		goto fq
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = dd
	sO = *(*int32)(unsafe.Add(a, uint32(aN)+124))
	hM = Fn9491(m, sO, hL)
	a = m.M
	sP = m.ExcPending
	if sP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+124)) = hM
	hN = hM
	goto aI
bH:
	hR = 4
	goto bI
aM:
	h1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	tl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if tl != 6 {
		dj = h1
		goto aN
	}
	tm = *(*int32)(unsafe.Add(a, _consts[77]))
	bO = m.T0[tm].(func(*base.Module, int32) int32)(m, h1)
	a = m.M
	tn = m.ExcPending
	if tn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bO
	to = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+4)))
	if to&64 == 0 {
		dj = bO
		goto aN
	}
	tp = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(tp)
	dj = bO
aN:
	C4 = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	dk = h0 + aQ<<4
	*(*int32)(unsafe.Add(a, uint32(dk)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(dk)+4)) = C4
	*(*int32)(unsafe.Add(a, uint32(dk))) = dj
	*(*int32)(unsafe.Add(a, uint32(dg)+12)) = aQ
	goto dr
fr:
	tk = *(*int32)(unsafe.Add(a, uint32(aP)+124))
	h0 = tk
	goto aM
am:
	Fn9882(m)
	a = m.M
	tj = m.ExcPending
	if tj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	aP = *(*int32)(unsafe.Add(a, _consts[65]))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+116))
	*(*int32)(unsafe.Add(a, uint32(aP)+116)) = aQ + 1
	dh = *(*int32)(unsafe.Add(a, _consts[78]))
	if uint32(aQ) < uint32(dh) {
		goto fr
	}
	hW = dh
	hX = dh << 4
fs:
	hY = hX + 256
	di = hW + 16
	if uint32(di) <= uint32(aQ) {
		hW = di
		hX = hY
		goto fs
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = di
	tg = *(*int32)(unsafe.Add(a, uint32(aP)+124))
	hZ = Fn9491(m, tg, hY)
	a = m.M
	th = m.ExcPending
	if th != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+124)) = hZ
	h0 = hZ
	goto aM
aO:
	ir = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	um = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if um != 6 {
		dB = ir
		goto aP
	}
	un = *(*int32)(unsafe.Add(a, _consts[77]))
	bP = m.T0[un].(func(*base.Module, int32) int32)(m, ir)
	a = m.M
	uo = m.ExcPending
	if uo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bP
	up = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+4)))
	if up&64 == 0 {
		dB = bP
		goto aP
	}
	uq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(uq)
	dB = bP
aP:
	De = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	dC = iq + aS<<4
	*(*int32)(unsafe.Add(a, uint32(dC)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(dC)+4)) = De
	*(*int32)(unsafe.Add(a, uint32(dC))) = dB
	*(*int32)(unsafe.Add(a, uint32(dy)+12)) = aS
	goto dk
ft:
	ul = *(*int32)(unsafe.Add(a, uint32(aR)+124))
	iq = ul
	goto aO
G:
	Fn9882(m)
	a = m.M
	uk = m.ExcPending
	if uk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn11874(m, 64, 8534826, 0)
	a = m.M
	uj = m.ExcPending
	if uj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dc:
	dt = 1
	h7 = h4 - dt
	if h7 != 0 {
		dr = dr + dt
		ds = ds + dt
		h4 = h7
		goto db
	}
	du = dq
	goto ak
dd:
	Fn9926(m, b+24, dl, x)
	a = m.M
	tM = m.ExcPending
	if tM != 0 {
		goto a
	}
	goto de
dg:
	ih = 2
	*(*uint8)(unsafe.Add(a, uint32(ad-1))) = uint8(ih)
	ii = 24
	*(*uint8)(unsafe.Add(a, uint32(ad-4))) = uint8(ii)
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(ih)
	ij = 0
	ud = Fn9866(m, ij, 137, b+ii, ij)
	a = m.M
	ue = m.ExcPending
	if ue != 0 {
		goto a
	}
	Db = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Db
	Dc = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Dc
	Dd = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = Dd
	goto H
l:
	ie = 2
	*(*uint8)(unsafe.Add(a, uint32(ad-1))) = uint8(ie)
	ua = 23
	*(*uint8)(unsafe.Add(a, uint32(ad-4))) = uint8(ua)
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(ie)
	ig = 0
	ub = Fn9866(m, ig, 137, b+24, ig)
	a = m.M
	uc = m.ExcPending
	if uc != 0 {
		goto a
	}
	C8 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C8
	C9 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C9
	Da = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = Da
	goto H
dh:
	ic = 2
	*(*uint8)(unsafe.Add(a, uint32(ad-1))) = uint8(ic)
	t7 = 25
	*(*uint8)(unsafe.Add(a, uint32(ad-4))) = uint8(t7)
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(ic)
	id = 0
	t8 = Fn9866(m, id, 137, b+24, id)
	a = m.M
	t9 = m.ExcPending
	if t9 != 0 {
		goto a
	}
	C5 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C5
	C6 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C6
	C7 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = C7
	goto H
df:
	ib = *(*int32)(unsafe.Add(a, uint32(x)+8))
	tZ = int32(*(*uint16)(unsafe.Add(a, uint32(ib))))
	if tZ != 256 {
		goto l
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ib)+8))
	t0 = int32(*(*uint16)(unsafe.Add(a, uint32(dw))))
	if t0 != 64 {
		goto l
	}
	t1 = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+16)))
	if t1 != 6 {
		goto l
	}
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	t2 = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	if t2 != 7 {
		goto l
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(dx)+16))
	t4 = *(*int32)(unsafe.Add(a, uint32(dx+19)))
	if t3^1112493127|(t4^1397506370) != 0 {
		goto l
	}
	goto di
dj:
	aR = *(*int32)(unsafe.Add(a, _consts[65]))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+116))
	*(*int32)(unsafe.Add(a, uint32(aR)+116)) = aS + 1
	dz = *(*int32)(unsafe.Add(a, _consts[78]))
	if uint32(aS) < uint32(dz) {
		goto ft
	}
	im = dz
	in = dz << 4
fu:
	io = in + 256
	dA = im + 16
	if uint32(dA) <= uint32(aS) {
		im = dA
		in = io
		goto fu
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = dA
	ug = *(*int32)(unsafe.Add(a, uint32(aR)+124))
	ip = Fn9491(m, ug, io)
	a = m.M
	uh = m.ExcPending
	if uh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+124)) = ip
	iq = ip
	goto aO
dn:
	aT = *(*int32)(unsafe.Add(a, _consts[65]))
	bR = *(*int32)(unsafe.Add(a, uint32(aT)+64))
	*(*int32)(unsafe.Add(a, uint32(aT)+64)) = bR + 1
	dE = *(*int32)(unsafe.Add(a, _consts[66]))
	if uint32(bR) < uint32(dE) {
		goto fv
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = dE << 2
	ux = *(*int32)(unsafe.Add(a, uint32(aT)+68))
	iv = Fn9491(m, ux, dE*112)
	a = m.M
	uy = m.ExcPending
	if uy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+68)) = iv
	iw = iv
fw:
	ix = 28
	aU = iw + bR*ix
	iy = 42
	*(*int32)(unsafe.Add(a, uint32(aU)+24)) = iy
	*(*int64)(unsafe.Add(a, uint32(aU)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(aU)+12)) = 4294967295
	uz = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aU)+20)) = uz
	iz = *(*int32)(unsafe.Add(a, _consts[65]))
	uA = *(*int32)(unsafe.Add(a, uint32(iz)+68))
	iA = uA + dv*ix
	uB = int32(*(*uint8)(unsafe.Add(a, uint32(iA)+24)))
	if uB == iy {
		goto fx
	}
	iB = 8
fy:
	uC = *(*int32)(unsafe.Add(a, uint32(iz)+64))
	*(*int32)(unsafe.Add(a, uint32(iA+iB))) = uC
	dF = *(*int32)(unsafe.Add(a, _consts[70]))
	iC = *(*int32)(unsafe.Add(a, uint32(dF)+20))
	if iC != 0 {
		goto fz
	}
fA:
	dG = bR
	goto al
fv:
	uw = *(*int32)(unsafe.Add(a, uint32(aT)+68))
	iw = uw
	goto fw
fx:
	iB = 4
	goto fy
fz:
	uD = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	uE = *(*int32)(unsafe.Add(a, uint32(dF)+16))
	bS = uE
	iD = iC
fB:
	uF = int32(*(*uint8)(unsafe.Add(a, uint32(bS+8))))
	if uF == 0 {
		goto aQ
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bS)))
	uG = int32(*(*uint8)(unsafe.Add(a, uint32(iE))))
	switch uG - 2 {
	case 0, 2:
		goto fC
	default:
	}
aQ:
	iG = iD - 1
	if iG != 0 {
		bS = uD<<1&8 ^ 24 + bS
		iD = iG
		goto fB
	}
	goto fA
fC:
	iF = 0
	uH = Fn9866(m, iF, 70, iE, iF)
	a = m.M
	uI = m.ExcPending
	if uI != 0 {
		goto a
	}
	goto aQ
do:
	iJ = 4
	goto dp
da:
	Fn9882(m)
	a = m.M
	uS = m.ExcPending
	if uS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn9882(m)
	a = m.M
	vk = m.ExcPending
	if vk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	u2 = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(u) <= uint32(u2) {
		goto S
	}
	u3 = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn9910(m, u, dI)
	a = m.M
	u4 = m.ExcPending
	if u4 != 0 {
		goto a
	}
	Fn9911(m, u3, u, dI)
	a = m.M
	u5 = m.ExcPending
	if u5 != 0 {
		goto a
	}
	dJ = u
	goto c7
c8:
	iM = u0 & 4096
	if iM == 0 {
		goto T
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	switch bT - 512 {
	case 0, 1, 2, 3, 4, 38:
		goto aR
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		goto T
	default:
	}
	if uint32(bT-768) < 3 {
		goto aR
	}
	if bT != 256 {
		goto T
	}
aR:
	iN = S
	iO = bT
fD:
	iP = iO & 65535
	switch iP - 512 {
	case 0, 1, 3:
		goto aS
	case 2:
		goto aT
	default:
	}
	switch iP - 768 {
	case 0, 2:
		goto aS
	case 1:
		goto aT
	default:
	}
	u8 = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(u) <= uint32(u8) {
		goto S
	}
	u9 = *(*int32)(unsafe.Add(a, _consts[64]))
	iR = 1
	va = Fn9919(m, u+24, S, iR, iR)
	a = m.M
	vb = m.ExcPending
	if vb != 0 {
		goto a
	}
	iS = u9
fE:
	Fn9911(m, iS, u+24, S)
	a = m.M
	vf = m.ExcPending
	if vf != 0 {
		goto a
	}
	vg = Fn9906(m, l0, 160, u+24, dJ)
	a = m.M
	vh = m.ExcPending
	if vh != 0 {
		goto a
	}
	if iM == 0 {
		goto F
	}
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if uint32(dK-768) < 3 {
		goto aU
	}
	if dK == 550 {
		goto aU
	}
	if dK != 516 {
		goto F
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(vg)+16)) = 1
	goto F
T:
	vc = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(u) <= uint32(vc) {
		goto S
	}
	vd = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn9910(m, u+24, S)
	a = m.M
	ve = m.ExcPending
	if ve != 0 {
		goto a
	}
	iS = vd
	goto fE
fF:
	Fn11874(m, 64, 8676652, 0)
	a = m.M
	u7 = m.ExcPending
	if u7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	goto fF
aS:
	iQ = *(*int32)(unsafe.Add(a, uint32(iN)+8))
	u6 = int32(*(*uint16)(unsafe.Add(a, uint32(iQ))))
	iN = iQ
	iO = u6
	goto fD
fG:
	m.G0 = d
	goto b
fH:
	Fn9882(m)
	a = m.M
	vw = m.ExcPending
	if vw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	vp = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(af) <= uint32(vp) {
		goto fH
	}
	vq = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn9910(m, af+8, iT)
	a = m.M
	vr = m.ExcPending
	if vr != 0 {
		goto a
	}
	Fn9911(m, vq, af+8, iT)
	a = m.M
	vs = m.ExcPending
	if vs != 0 {
		goto a
	}
	vt = Fn9906(m, l0, 166, af+8, 0)
	a = m.M
	vu = m.ExcPending
	if vu != 0 {
		goto a
	}
	m.G0 = af + 32
	goto fG
fI:
	m.G0 = d
	goto b
c3:
	vz = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	vA = *(*int32)(unsafe.Add(a, _consts[64]))
	iU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn9910(m, v+24, iU)
	a = m.M
	vB = m.ExcPending
	if vB != 0 {
		goto a
	}
	Fn9911(m, vA, v+24, iU)
	a = m.M
	vC = m.ExcPending
	if vC != 0 {
		goto a
	}
	vD = int32(*(*uint8)(unsafe.Add(a, uint32(v)+24)))
	if vD == 1 {
		goto fJ
	}
	Fn9928(m, v, vz, 896)
	a = m.M
	vG = m.ExcPending
	if vG != 0 {
		goto a
	}
	aV = Fn9906(m, l0, 138, v+24, 0)
	a = m.M
	vH = m.ExcPending
	if vH != 0 {
		goto a
	}
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if iV == 1 {
		goto fK
	}
	*(*uint8)(unsafe.Add(a, uint32(aV)+26)) = uint8(iV)
	vM = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = vM
aV:
	m.G0 = v + 48
	goto fI
fJ:
	Fn9897(m, v+24)
	a = m.M
	vE = m.ExcPending
	if vE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	vF = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(vF)
	goto aV
fK:
	vI = 1
	*(*uint8)(unsafe.Add(a, uint32(aV)+26)) = uint8(vI)
	vJ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	vK = Fn9923(m, vJ)
	a = m.M
	vL = m.ExcPending
	if vL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = vK
	iW = *(*int32)(unsafe.Add(a, _consts[65]))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+56))
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = iX
	*(*int32)(unsafe.Add(a, uint32(iW)+56)) = iX + 4
	goto aV
c0:
	aW = *(*int32)(unsafe.Add(a, _consts[65]))
	dL = *(*int32)(unsafe.Add(a, uint32(aW)+64))
	*(*int32)(unsafe.Add(a, uint32(aW)+64)) = dL + 1
	dM = *(*int32)(unsafe.Add(a, _consts[66]))
	if uint32(dL) < uint32(dM) {
		goto fL
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = dM << 2
	vR = *(*int32)(unsafe.Add(a, uint32(aW)+68))
	iZ = Fn9491(m, vR, dM*112)
	a = m.M
	vS = m.ExcPending
	if vS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+68)) = iZ
	i0 = iZ
fM:
	bU = i0 + dL*28
	*(*int32)(unsafe.Add(a, uint32(bU)+24)) = 102
	*(*int64)(unsafe.Add(a, uint32(bU)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(bU)+12)) = 4294967295
	vT = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(bU)+20)) = vT
	goto c1
fL:
	vQ = *(*int32)(unsafe.Add(a, uint32(aW)+68))
	i0 = vQ
	goto fM
fN:
	m.G0 = d
	goto b
c2:
	vV = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn9910(m, ag+8, iY)
	a = m.M
	vW = m.ExcPending
	if vW != 0 {
		goto a
	}
	Fn9911(m, vV, ag+8, iY)
	a = m.M
	vX = m.ExcPending
	if vX != 0 {
		goto a
	}
	vY = Fn9906(m, l0, 73, ag+8, 0)
	a = m.M
	vZ = m.ExcPending
	if vZ != 0 {
		goto a
	}
	v0 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*int32)(unsafe.Add(a, uint32(vY)+16)) = v0
	v1 = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if v1&2 != 0 {
		goto fO
	}
fP:
	m.G0 = ag + 32
	goto fN
fO:
	aX = *(*int32)(unsafe.Add(a, _consts[65]))
	dN = *(*int32)(unsafe.Add(a, uint32(aX)+64))
	*(*int32)(unsafe.Add(a, uint32(aX)+64)) = dN + 1
	dO = *(*int32)(unsafe.Add(a, _consts[66]))
	if uint32(dN) < uint32(dO) {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = dO << 2
	v3 = *(*int32)(unsafe.Add(a, uint32(aX)+68))
	i1 = Fn9491(m, v3, dO*112)
	a = m.M
	v4 = m.ExcPending
	if v4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+68)) = i1
	i2 = i1
fR:
	bV = i2 + dN*28
	*(*int32)(unsafe.Add(a, uint32(bV)+24)) = 103
	*(*int64)(unsafe.Add(a, uint32(bV)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(bV)+12)) = 4294967295
	v5 = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(bV)+20)) = v5
	goto fP
fQ:
	v2 = *(*int32)(unsafe.Add(a, uint32(aX)+68))
	i2 = v2
	goto fR
fS:
	Fn11874(m, 64, 8765215, 0)
	a = m.M
	w6 = m.ExcPending
	if w6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	Fn9882(m)
	a = m.M
	w5 = m.ExcPending
	if w5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ji = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ji)
	*(*uint8)(unsafe.Add(a, uint32(G)+27)) = uint8(ji)
	w3 = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if w3 == 264 {
		goto s
	}
	w4 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = w4 | 1
	goto s
cV:
	wU = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
	wV = wU | 32768
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(wV)
	if dP != 515 {
		goto fT
	}
	jg = 0
	jh = Fn9918(m, l0, s, 3, jg, jg)
	a = m.M
	w1 = m.ExcPending
	if w1 != 0 {
		goto a
	}
	w2 = 180
	*(*uint8)(unsafe.Add(a, uint32(jh)+24)) = uint8(w2)
	G = jh
	goto g
r:
	wO = Fn9912(m, w+8, s, 3)
	a = m.M
	wP = m.ExcPending
	if wP != 0 {
		goto a
	}
	if wO == 0 {
		goto fU
	}
	je = Fn9914(m, l0, s, 3, 0)
	a = m.M
	wS = m.ExcPending
	if wS != 0 {
		goto a
	}
	wT = 114
	*(*uint8)(unsafe.Add(a, uint32(je)+24)) = uint8(wT)
	G = je
	goto g
E:
	wI = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+16)))
	if wI != 6 {
		goto r
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	wJ = *(*int32)(unsafe.Add(a, _consts[38]))
	dW = *(*int32)(unsafe.Add(a, uint32(wJ)+88))
	if dV != dW {
		goto fV
	}
fW:
	jc = 0
	wL = Fn9866(m, l0, 186, jc, jc)
	a = m.M
	wM = m.ExcPending
	if wM != 0 {
		goto a
	}
	jd = *(*int32)(unsafe.Add(a, _consts[65]))
	wN = *(*int32)(unsafe.Add(a, uint32(jd)+4))
	*(*int32)(unsafe.Add(a, uint32(jd)+4)) = wN | 131072
	G = wL
	goto g
cU:
	i5 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	wl = int32(*(*uint16)(unsafe.Add(a, uint32(i5))))
	if wl != 256 {
		goto m
	}
	dS = *(*int32)(unsafe.Add(a, uint32(i5)+8))
	wm = int32(*(*uint16)(unsafe.Add(a, uint32(dS))))
	if wm != 64 {
		goto m
	}
	wn = int32(*(*uint8)(unsafe.Add(a, uint32(dS)+16)))
	if wn != 6 {
		goto m
	}
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+8))
	wo = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	if wo != 7 {
		goto m
	}
	wp = *(*int32)(unsafe.Add(a, uint32(dT)+16))
	wq = *(*int32)(unsafe.Add(a, uint32(dT+19)))
	if wp^1112493127|(wq^1397506370) != 0 {
		goto m
	}
	dU = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if dU == 0 {
		goto fS
	}
	wr = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(w) <= uint32(wr) {
		goto aW
	}
	ws = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn9910(m, w+8, dU)
	a = m.M
	wt = m.ExcPending
	if wt != 0 {
		goto a
	}
	Fn9911(m, ws, w+8, dU)
	a = m.M
	wu = m.ExcPending
	if wu != 0 {
		goto a
	}
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if wv != 1 {
		goto aX
	}
	ww = int32(*(*uint8)(unsafe.Add(a, uint32(w)+24)))
	if ww == 6 {
		goto aX
	}
	Fn11647(m, w+16)
	a = m.M
	wx = m.ExcPending
	if wx != 0 {
		goto a
	}
aX:
	wy = Fn9906(m, l0, 114, w+8, 0)
	a = m.M
	wz = m.ExcPending
	if wz != 0 {
		goto a
	}
	wA = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(wy)+16)) = base.B2i32(wA == 263) | 2
	goto s
cW:
	if i3&65535 == 263 {
		goto fX
	}
	Fn11874(m, 64, 9241412, 0)
	a = m.M
	we = m.ExcPending
	if we != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fX:
	dQ = Fn9672(m, 269, s)
	a = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		goto a
	}
	v9 = 14
	*(*uint16)(unsafe.Add(a, uint32(dQ)+2)) = uint16(v9)
	wa = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(w) <= uint32(wa) {
		goto aW
	}
	wb = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn9910(m, l0, dQ)
	a = m.M
	wc = m.ExcPending
	if wc != 0 {
		goto a
	}
	Fn9911(m, wb, l0, dQ)
	a = m.M
	wd = m.ExcPending
	if wd != 0 {
		goto a
	}
	goto s
cX:
	i4 = 3
	goto cY
m:
	wB = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
	wC = wB | 32768
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(wC)
	wD = *(*int32)(unsafe.Add(a, _consts[72]))
	wE = Fn9915(m, l0, s, 3, 0)
	a = m.M
	wF = m.ExcPending
	if wF != 0 {
		goto a
	}
	i6 = Fn9916(m, wD)
	a = m.M
	wG = m.ExcPending
	if wG != 0 {
		goto a
	}
	wH = 115
	*(*uint8)(unsafe.Add(a, uint32(i6)+24)) = uint8(wH)
	G = i6
	goto g
fV:
	dX = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	wK = *(*int32)(unsafe.Add(a, uint32(dW)+12))
	if dX != wK {
		goto r
	}
	i7 = 16
	dY = 0
	if dX == dY {
		d2 = dY
		goto aY
	}
	dZ = dV + i7
	d0 = dW + i7
	i8 = dX
fY:
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	if i9 == ja {
		goto fZ
	}
	d2 = i9 - ja
aY:
	if d2 != 0 {
		goto r
	}
	goto fW
fZ:
	d1 = 1
	jb = i8 - d1
	if jb != 0 {
		dZ = dZ + d1
		d0 = d0 + d1
		i8 = jb
		goto fY
	}
	d2 = dY
	goto aY
fU:
	wQ = Fn9866(m, l0, 154, w+8, 0)
	a = m.M
	wR = m.ExcPending
	if wR != 0 {
		goto a
	}
	G = wQ
	goto g
fT:
	wW = *(*int32)(unsafe.Add(a, _consts[72]))
	wX = Fn9917(m, l0, s, 3)
	a = m.M
	wY = m.ExcPending
	if wY != 0 {
		goto a
	}
	jf = Fn9916(m, wW)
	a = m.M
	wZ = m.ExcPending
	if wZ != 0 {
		goto a
	}
	w0 = 148
	*(*uint8)(unsafe.Add(a, uint32(jf)+24)) = uint8(w0)
	G = jf
	goto g
cO:
	w8 = *(*int32)(unsafe.Add(a, uint32(aZ)+68))
	jk = w8
	goto cP
cR:
	Fn9882(m)
	a = m.M
	xm = m.ExcPending
	if xm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	jm = 0
	xe = Fn9914(m, l0, bW, jm, jm)
	a = m.M
	xf = m.ExcPending
	if xf != 0 {
		goto a
	}
	goto cS
cM:
	Fn9882(m)
	a = m.M
	xz = m.ExcPending
	if xz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	xH = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(xH)
	goto ai
cv:
	Fn11872(m, 64, 8497239, 0)
	a = m.M
	xI = m.ExcPending
	if xI != 0 {
		goto a
	}
	goto cw
aZ:
	jV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if yC != 6 {
		en = jV
		goto a0
	}
	yD = *(*int32)(unsafe.Add(a, _consts[77]))
	b5 = m.T0[yD].(func(*base.Module, int32) int32)(m, jV)
	a = m.M
	yE = m.ExcPending
	if yE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = b5
	yF = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+4)))
	if yF&64 == 0 {
		en = b5
		goto a0
	}
	yG = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(yG)
	en = b5
a0:
	Dh = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	eo = jU + a5<<4
	*(*int32)(unsafe.Add(a, uint32(eo)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(eo)+4)) = Dh
	*(*int32)(unsafe.Add(a, uint32(eo))) = en
	*(*int32)(unsafe.Add(a, uint32(d8)+12)) = a5
	ao = d7
	ap = ak
	goto q
a1:
	jS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if yu != 6 {
		el = jS
		goto a2
	}
	yv = *(*int32)(unsafe.Add(a, _consts[77]))
	b3 = m.T0[yv].(func(*base.Module, int32) int32)(m, jS)
	a = m.M
	yw = m.ExcPending
	if yw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = b3
	yx = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+4)))
	if yx&64 == 0 {
		el = b3
		goto a2
	}
	yy = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(yy)
	el = b3
a2:
	Dg = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	em = jR + a8<<4
	*(*int32)(unsafe.Add(a, uint32(em)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(em)+4)) = Dg
	*(*int32)(unsafe.Add(a, uint32(em))) = el
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = a8
	b4 = a6
	a9 = bX
	goto ah
f0:
	yt = *(*int32)(unsafe.Add(a, uint32(a7)+124))
	jR = yt
	goto a1
f1:
	ys = *(*int32)(unsafe.Add(a, uint32(a4)+124))
	jU = ys
	goto aZ
p:
	Fn9882(m)
	a = m.M
	yr = m.ExcPending
	if yr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	xK = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(f) <= uint32(xK) {
		goto p
	}
	xL = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn9910(m, f+24, al)
	a = m.M
	xM = m.ExcPending
	if xM != 0 {
		goto a
	}
	Fn9911(m, xL, f+24, al)
	a = m.M
	xN = m.ExcPending
	if xN != 0 {
		goto a
	}
	if a1 == 0 {
		goto f2
	}
	d7 = bX
f3:
	jt = 0
	d8 = Fn9866(m, jt, 147, f+24, jt)
	a = m.M
	xU = m.ExcPending
	if xU != 0 {
		goto a
	}
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(d8)+27)) = uint8(ju)
	if ju == 1 {
		goto f4
	}
	xX = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(d8)+12)) = xX
	ao = d7
	ap = ak
	goto q
f2:
	a3 = *(*int32)(unsafe.Add(a, _consts[65]))
	bY = *(*int32)(unsafe.Add(a, uint32(a3)+64))
	*(*int32)(unsafe.Add(a, uint32(a3)+64)) = bY + 1
	d6 = *(*int32)(unsafe.Add(a, _consts[66]))
	if uint32(bY) < uint32(d6) {
		goto f5
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = d6 << 2
	xP = *(*int32)(unsafe.Add(a, uint32(a3)+68))
	jp = Fn9491(m, xP, d6*112)
	a = m.M
	xQ = m.ExcPending
	if xQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a3)+68)) = jp
	jq = jp
f6:
	am = jq + bY*28
	*(*int32)(unsafe.Add(a, uint32(am)+24)) = 33554503
	*(*int64)(unsafe.Add(a, uint32(am)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(am)+12)) = 4294967295
	jr = *(*int32)(unsafe.Add(a, _consts[65]))
	js = *(*int32)(unsafe.Add(a, uint32(jr)+44))
	*(*int32)(unsafe.Add(a, uint32(jr)+44)) = js + 1
	xR = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = js
	xS = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(xS)
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = xR
	xT = *(*int32)(unsafe.Add(a, uint32(am)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = xT
	d7 = bY
	goto f3
f5:
	xO = *(*int32)(unsafe.Add(a, uint32(a3)+68))
	jq = xO
	goto f6
f4:
	a4 = *(*int32)(unsafe.Add(a, _consts[65]))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+116))
	*(*int32)(unsafe.Add(a, uint32(a4)+116)) = a5 + 1
	d9 = *(*int32)(unsafe.Add(a, _consts[78]))
	if uint32(a5) < uint32(d9) {
		goto f1
	}
	jv = d9
	jw = d9 << 4
f7:
	jx = jw + 256
	ea = jv + 16
	if uint32(ea) <= uint32(a5) {
		jv = ea
		jw = jx
		goto f7
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = ea
	xV = *(*int32)(unsafe.Add(a, uint32(a4)+124))
	jy = Fn9491(m, xV, jx)
	a = m.M
	xW = m.ExcPending
	if xW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+124)) = jy
	jU = jy
	goto aZ
cy:
	E = 0
	goto e
cz:
	if eb != 45 {
		E = f
		goto e
	}
	x5 = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+17)))
	if uint32((x5-58)&255) < 246 {
		E = f
		goto e
	}
	goto cA
cB:
	jC = 2
	goto cC
cD:
	jD = ee ^ -1 + b1
	jE = eg
	eh = jA + 1
f8:
	x6 = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	jF = (x6 - 48) & 255
	if 9 < uint32(jF) {
		U = an
		goto f
	}
	ei = jE*10 + jF
	*(*int32)(unsafe.Add(a, uint32(ed))) = ei
	jG = 1
	jH = jD - jG
	if jH != 0 {
		jD = jH
		jE = ei
		eh = eh + jG
		goto f8
	}
	b2 = ei
	goto cE
cF:
	if b2-1 < 0 {
		U = an
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = 0 - b2
	goto cG
cH:
	Fn9913(m, al)
	a = m.M
	ya = m.ExcPending
	if ya != 0 {
		goto a
	}
	yb = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(f) <= uint32(yb) {
		goto p
	}
	yc = *(*int32)(unsafe.Add(a, _consts[64]))
	jJ = 1
	yd = Fn9919(m, f+24, al, jJ, jJ)
	a = m.M
	ye = m.ExcPending
	if ye != 0 {
		goto a
	}
	jK = yc
	goto cI
cJ:
	yj = *(*int32)(unsafe.Add(a, _consts[65]))
	yk = *(*int32)(unsafe.Add(a, uint32(yj)+64))
	jL = Fn9906(m, l0, 71, f+24, E)
	a = m.M
	yl = m.ExcPending
	if yl != 0 {
		goto a
	}
	ym = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(jL)+16)) = ym << 2
	b4 = jL
	a9 = yk
	goto ah
cK:
	a7 = *(*int32)(unsafe.Add(a, _consts[65]))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+116))
	*(*int32)(unsafe.Add(a, uint32(a7)+116)) = a8 + 1
	ej = *(*int32)(unsafe.Add(a, _consts[78]))
	if uint32(a8) < uint32(ej) {
		goto f0
	}
	jN = ej
	jO = ej << 4
f9:
	jP = jO + 256
	ek = jN + 16
	if uint32(ek) <= uint32(a8) {
		jN = ek
		jO = jP
		goto f9
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = ek
	yo = *(*int32)(unsafe.Add(a, uint32(a7)+124))
	jQ = Fn9491(m, yo, jP)
	a = m.M
	yp = m.ExcPending
	if yp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a7)+124)) = jQ
	jR = jQ
	goto a1
cp:
	yN = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = yN + 1
	goto cq
cn:
	et = B + 16
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(et)+8)))
	if kc == 10 {
		goto ga
	}
	ke = et
	kf = kc
gb:
	switch kf&255 - 2 {
	case 0:
		goto gc
	case 1:
		goto gd
	case 2:
		goto ge
	case 3:
		goto gf
	case 4:
		goto gg
	case 5:
		goto gh
	case 6:
		goto gi
	case 7:
		goto gj
	case 8, 9, 13, 15:
		goto gk
	case 10:
		goto gl
	case 11:
		goto gm
	case 12:
		goto gn
	case 14:
		goto gp
	case 16:
		goto gq
	case 17:
		goto gr
	default:
		kg = 8710982
	}
gs:
	t = kg
d:
	*(*int32)(unsafe.Add(a, uint32(B))) = t
	Fn11874(m, 64, 8566507, B)
	a = m.M
	zn = m.ExcPending
	if zn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	Fn9882(m)
	a = m.M
	zi = m.ExcPending
	if zi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	yU = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(yU)
	goto ag
cl:
	bb = *(*int32)(unsafe.Add(a, _consts[65]))
	ep = *(*int32)(unsafe.Add(a, uint32(bb)+64))
	*(*int32)(unsafe.Add(a, uint32(bb)+64)) = ep + 1
	eq = *(*int32)(unsafe.Add(a, _consts[66]))
	if uint32(ep) < uint32(eq) {
		goto gt
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = eq << 2
	yX = *(*int32)(unsafe.Add(a, uint32(bb)+68))
	jY = Fn9491(m, yX, eq*112)
	a = m.M
	yY = m.ExcPending
	if yY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+68)) = jY
	jZ = jY
gu:
	H = jZ + ep*28
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = 33554589
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = -1
	j0 = *(*int32)(unsafe.Add(a, _consts[65]))
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+44))
	*(*int32)(unsafe.Add(a, uint32(j0)+44)) = j1 + 1
	yZ = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = j1
	y0 = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(y0)
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = yZ
	y1 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y1
	aq = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	j2 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	j3 = *(*int32)(unsafe.Add(a, _consts[38]))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+260))
	er = *(*int32)(unsafe.Add(a, uint32(j4)+12))
	if j2 == er {
		goto gv
	}
	bc = j2
	es = j3
gw:
	j6 = *(*int32)(unsafe.Add(a, uint32(es)+264))
	y5 = *(*int32)(unsafe.Add(a, uint32(j6)+12))
	if y5 == bc {
		goto gx
	}
	b7 = bc
	j8 = es
gy:
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+84))
	y9 = *(*int32)(unsafe.Add(a, uint32(j9)+12))
	if y9 != b7 {
		goto gz
	}
	ka = 16
	za = Fn11678(m, aq+ka, b7, j9+ka, b7)
	a = m.M
	if za != 0 {
		goto gA
	}
	kb = 3
gB:
	b8 = kb
U:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = b8
	goto ag
gt:
	yW = *(*int32)(unsafe.Add(a, uint32(bb)+68))
	jZ = yW
	goto gu
gv:
	j5 = 16
	y2 = Fn11678(m, aq+j5, er, j4+j5, er)
	a = m.M
	if y2 != 0 {
		y3 = *(*int32)(unsafe.Add(a, _consts[38]))
		y4 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
		bc = y4
		es = y3
		goto gw
	}
	b8 = 1
	goto U
gx:
	j7 = 16
	y6 = Fn11678(m, aq+j7, bc, j6+j7, bc)
	a = m.M
	if y6 != 0 {
		y7 = *(*int32)(unsafe.Add(a, _consts[38]))
		y8 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
		b7 = y8
		j8 = y7
		goto gy
	}
	b8 = 2
	goto U
gz:
	b8 = 0
	goto U
gA:
	kb = 0
	goto gB
gq:
	kg = 8705109
	goto gs
gd:
	t = 8780740
	goto d
gc:
	t = 8800673
	goto d
gk:
	base.Wasm_trap_unreachable()
	for {
	}
gr:
	t = 8493992
	goto d
gp:
	t = 8896023
	goto d
gn:
	t = 8891287
	goto d
gh:
	t = 8414685
	goto d
gm:
	t = 8839066
	goto d
gl:
	t = 8839331
	goto d
gj:
	t = 8869551
	goto d
gg:
	t = 8758555
	goto d
gf:
	t = 8494133
	goto d
ge:
	t = 8459864
	goto d
gi:
	zk = *(*int32)(unsafe.Add(a, uint32(ke)))
	zl = *(*int32)(unsafe.Add(a, uint32(zk)+16))
	zm = *(*int32)(unsafe.Add(a, uint32(zl)+4))
	t = zm + 16
	goto d
ga:
	kd = *(*int32)(unsafe.Add(a, uint32(et)))
	zj = int32(*(*uint8)(unsafe.Add(a, uint32(kd)+16)))
	ke = kd + 8
	kf = zj
	goto gb
b7:
	Fn9882(m)
	a = m.M
	As = m.ExcPending
	if As != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	kl = 8938714
	goto b6
b8:
	zv = int32(*(*uint8)(unsafe.Add(a, uint32(h)+40)))
	if zv != 6 {
		goto gC
	}
gD:
	km = *(*int32)(unsafe.Add(a, uint32(h)+32))
	zx = *(*int32)(unsafe.Add(a, uint32(km)+12))
	if zx == 0 {
		goto gE
	}
	zz = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if zz == 1 {
		goto gF
	}
	kn = 1
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(kn)
	bd = *(*int32)(unsafe.Add(a, _consts[65]))
	cb = *(*int32)(unsafe.Add(a, uint32(bd)+64))
	*(*int32)(unsafe.Add(a, uint32(bd)+64)) = cb + kn
	Di = *(*int64)(unsafe.Add(a, uint32(h)+36))
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = Di
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = km
	ey = *(*int32)(unsafe.Add(a, _consts[66]))
	if uint32(cb) < uint32(ey) {
		goto gG
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = ey << 2
	zE = *(*int32)(unsafe.Add(a, uint32(bd)+68))
	ko = Fn9491(m, zE, ey*112)
	a = m.M
	zF = m.ExcPending
	if zF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bd)+68)) = ko
	kp = ko
gH:
	be = kp + cb*28
	*(*int32)(unsafe.Add(a, uint32(be)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(be)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(be)+12)) = 4294967295
	zG = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(be)+20)) = zG
	at = cb
	J = I
	bf = as
	bg = be
	goto D
gC:
	Fn11647(m, b9)
	a = m.M
	zw = m.ExcPending
	if zw != 0 {
		goto a
	}
	goto gD
gE:
	Fn11805(m, b9)
	a = m.M
	zy = m.ExcPending
	if zy != 0 {
		goto a
	}
	at = ar
	J = I
	bf = as
	bg = eu
	goto D
gF:
	zA = Fn11677(m, ki, ki, b9)
	a = m.M
	zB = m.ExcPending
	if zB != 0 {
		goto a
	}
	Fn11805(m, b9)
	a = m.M
	zC = m.ExcPending
	if zC != 0 {
		goto a
	}
	at = ar
	J = I
	bf = as
	bg = eu
	goto D
gG:
	zD = *(*int32)(unsafe.Add(a, uint32(bd)+68))
	kp = zD
	goto gH
b9:
	kr = *(*int32)(unsafe.Add(a, _consts[65]))
	if kq&255 != 1 {
		zH = *(*int32)(unsafe.Add(a, uint32(kr)+64))
		ez = zH
		cc = 0
		goto af
	}
	ks = ar
	kt = kr
	goto ca
cb:
	kv = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(kv)
	zQ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if zQ == kv {
		goto gI
	}
	zU = *(*int32)(unsafe.Add(a, _consts[79]))
	kw = zU
	kx = 6
gJ:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = kx
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = kw
	zV = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(zV)+64)) = at - 1
	goto j
gI:
	zR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = zR
	zS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	zT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	kw = zS
	kx = zT
	goto gJ
cc:
	cd = J
	g = bg
	goto cd
cf:
	kE = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = kE
	Ah = 53
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(Ah)
	Ai = int32(*(*uint8)(unsafe.Add(a, uint32(K)+26)))
	*(*uint8)(unsafe.Add(a, uint32(g)+25)) = uint8(Ai)
	Aj = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Aj
	kF = *(*int32)(unsafe.Add(a, _consts[65]))
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+44))
	*(*int32)(unsafe.Add(a, uint32(kF)+44)) = kG + 1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = kG
	kH = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(kH)
	*(*uint8)(unsafe.Add(a, uint32(g)+27)) = uint8(kH)
	Ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Ak
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = kE
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = -1
	goto j
ce:
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(g)+26)))
	if ky != 1 {
		Ac = 512
		*(*uint16)(unsafe.Add(a, uint32(g)+26)) = uint16(Ac)
		Ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = -1
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = Ad
		kC = *(*int32)(unsafe.Add(a, _consts[65]))
		kD = *(*int32)(unsafe.Add(a, uint32(kC)+44))
		*(*int32)(unsafe.Add(a, uint32(kC)+44)) = kD + 1
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = kD
		Ae = 2
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Ae)
		*(*uint8)(unsafe.Add(a, uint32(g)+25)) = uint8(ky)
		*(*int32)(unsafe.Add(a, uint32(g)+16)) = 6
		Af = 51
		*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(Af)
		Ag = *(*int32)(unsafe.Add(a, uint32(g)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Ag
		goto j
	}
	z3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(z3)
	z4 = 25637644
	z5 = *(*int32)(unsafe.Add(a, _consts[65]))
	z6 = *(*int32)(unsafe.Add(a, uint32(z5)+124))
	z7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	kz = 4
	kA = z6 + z7<<(uint(kz)%32)
	Dj = *(*int64)(unsafe.Add(a, uint32(kA)))
	z8 = *(*int32)(unsafe.Add(a, uint32(kA)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = z8
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Dj
	z9 = *(*int32)(unsafe.Add(a, _consts[65]))
	Aa = *(*int32)(unsafe.Add(a, uint32(z9)+124))
	Ab = *(*int32)(unsafe.Add(a, uint32(g)+8))
	kB = 0
	*(*int32)(unsafe.Add(a, uint32(Aa+Ab<<(uint(kz)%32))+8)) = kB
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = kB
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = -1
	goto j
cg:
	kN = *(*int32)(unsafe.Add(a, _consts[65]))
	Ao = *(*int32)(unsafe.Add(a, uint32(kN)+44))
	*(*int32)(unsafe.Add(a, uint32(kN)+44)) = Ao + int32(uint32(kM)>>4) - 1
	goto ch
ci:
	V = g - 24
gK:
	Ap = int32(*(*uint8)(unsafe.Add(a, uint32(V+20))))
	switch Ap - 54 {
	case 0:
		goto gL
	case 1:
		goto gM
	default:
	}
x:
	if V-4 != K {
		V = V - 28
		goto gK
	}
	goto j
gL:
	kP = V + 8
	Ar = *(*int32)(unsafe.Add(a, uint32(kP)))
	if Ar != -1 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(kP))) = bh
	goto x
gM:
	kO = V + 8
	Aq = *(*int32)(unsafe.Add(a, uint32(kO)))
	if Aq != -1 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bh
	*(*int32)(unsafe.Add(a, uint32(kO))) = bh
	goto x
bZ:
	Av = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Av)
	goto b2
b0:
	Aw = *(*int32)(unsafe.Add(a, uint32(bi)+68))
	kR = Aw
	goto b1
gN:
	m.G0 = d
	goto b
bW:
	AG = *(*int32)(unsafe.Add(a, _consts[64]))
	kV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn9910(m, au+8, kV)
	a = m.M
	AH = m.ExcPending
	if AH != 0 {
		goto a
	}
	Fn9911(m, AG, au+8, kV)
	a = m.M
	AI = m.ExcPending
	if AI != 0 {
		goto a
	}
	kW = 0
	AJ = Fn9866(m, kW, 108, au+8, kW)
	a = m.M
	AK = m.ExcPending
	if AK != 0 {
		goto a
	}
	if l0 != 0 {
		goto gO
	}
gP:
	m.G0 = au + 32
	goto gN
gO:
	kX = 1
	*(*int32)(unsafe.Add(a, uint32(AJ)+16)) = kX
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(kX)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 3
	goto gP
gQ:
	m.G0 = fe
	goto b
B:
	Fn9882(m)
	a = m.M
	CY = m.ExcPending
	if CY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	B5 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if B5 != 0 {
		goto gR
	}
gS:
	mw = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = mw
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(mw)
	CK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if CK == 0 {
		goto gT
	}
gU:
	mx = 0
	fr = bt
gV:
	my = *(*int32)(unsafe.Add(a, _consts[65]))
	CL = *(*int32)(unsafe.Add(a, uint32(my)+68))
	CM = *(*int32)(unsafe.Add(a, uint32(fr)))
	mz = CL + CM*28
	CN = int32(*(*uint8)(unsafe.Add(a, uint32(mz)+24)))
	if CN == 42 {
		goto gW
	}
	mA = 8
gX:
	CO = *(*int32)(unsafe.Add(a, uint32(my)+64))
	*(*int32)(unsafe.Add(a, uint32(mz+mA))) = CO
	mB = mx + 1
	CP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(mB) < uint32(CP) {
		mx = mB
		fr = fr + 4
		goto gV
	}
gT:
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if mC&6 != 0 {
		goto gY
	}
	if mC != 1 {
		goto y
	}
	CS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if CS == 0 {
		goto y
	}
	mE = *(*int32)(unsafe.Add(a, uint32(c)+64))
	CT = *(*int32)(unsafe.Add(a, uint32(mE)))
	mF = CT - 1
	*(*int32)(unsafe.Add(a, uint32(mE))) = mF
	if mF != 0 {
		goto y
	}
	CU = *(*int32)(unsafe.Add(a, uint32(c)+64))
	Fn11804(m, CU)
	a = m.M
	CV = m.ExcPending
	if CV != 0 {
		goto a
	}
y:
	if aw != 0 {
		goto gZ
	}
a3:
	Fn9443(m, bt)
	a = m.M
	CX = m.ExcPending
	if CX != 0 {
		goto a
	}
	m.G0 = c + 80
	goto gQ
W:
	lY = 0
	fb = Fn9866(m, lY, 197, c+56, lY)
	a = m.M
	BY = m.ExcPending
	if BY != 0 {
		goto a
	}
	BZ = int32(*(*uint8)(unsafe.Add(a, uint32(fb)+25)))
	if BZ != 1 {
		goto a4
	}
	B0 = *(*int32)(unsafe.Add(a, _consts[65]))
	B1 = *(*int32)(unsafe.Add(a, uint32(B0)+124))
	B2 = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	lZ = B1 + B2<<4
	B3 = int32(*(*uint8)(unsafe.Add(a, uint32(lZ)+9)))
	if B3 == 0 {
		goto a4
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	B4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = B4 + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(fb)+16)) = 1
	fc = e5
	fd = e6
	bt = e7
	av = e8
	fe = d
	aw = e9
	ff = fa
	goto V
ac:
	eQ = Fn9493(m, 4, ls, 0)
	a = m.M
	Bl = m.ExcPending
	if Bl != 0 {
		goto a
	}
	lu = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if lu != 0 {
		goto g0
	}
g1:
	bq = *(*int32)(unsafe.Add(a, _consts[65]))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+64))
	*(*int32)(unsafe.Add(a, uint32(bq)+64)) = br + 1
	e4 = *(*int32)(unsafe.Add(a, _consts[66]))
	if uint32(br) < uint32(e4) {
		goto g2
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = e4 << 2
	BQ = *(*int32)(unsafe.Add(a, uint32(bq)+68))
	lQ = Fn9491(m, BQ, e4*112)
	a = m.M
	BR = m.ExcPending
	if BR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bq)+68)) = lQ
	lR = lQ
g3:
	lS = br * 28
	bs = lR + lS
	*(*int32)(unsafe.Add(a, uint32(bs)+24)) = 42
	*(*int64)(unsafe.Add(a, uint32(bs)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(bs)+12)) = 4294967295
	BS = *(*int32)(unsafe.Add(a, _consts[61]))
	lT = 0
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = lT
	*(*int32)(unsafe.Add(a, uint32(bs)+20)) = BS
	BT = *(*int32)(unsafe.Add(a, uint32(p)+8))
	lU = Fn9493(m, 4, BT, lT)
	a = m.M
	BU = m.ExcPending
	if BU != 0 {
		goto a
	}
	if lt&1 != 0 {
		goto g4
	}
	lV = *(*int32)(unsafe.Add(a, _consts[65]))
	BV = *(*int32)(unsafe.Add(a, uint32(lV)+68))
	lW = BV + lS
	BW = int32(*(*uint8)(unsafe.Add(a, uint32(lW)+24)))
	if BW == 42 {
		goto g5
	}
	lX = 8
g6:
	BX = *(*int32)(unsafe.Add(a, uint32(lV)+64))
	*(*int32)(unsafe.Add(a, uint32(lW+lX))) = BX
	e5 = br
	e6 = -1
	e7 = lU
	e8 = 0
	e9 = eQ
	fa = q
	goto W
bM:
	ce = p + 16
	eD = q
	k2 = q
g7:
	AS = *(*int32)(unsafe.Add(a, uint32(ce-4)))
	k3 = *(*int32)(unsafe.Add(a, uint32(AS)+8))
	if k3 != 0 {
		goto g8
	}
	eE = eD
g9:
	AU = *(*int32)(unsafe.Add(a, uint32(ce)))
	k4 = *(*int32)(unsafe.Add(a, uint32(AU)+8))
	if k4 != 0 {
		goto ha
	}
	cf = eE
hb:
	eF = k2 + 2
	if bj&-2 != eF {
		ce = ce + 8
		eD = cf
		k2 = eF
		goto g7
	}
	if bj&1 == 0 {
		bk = cf
		goto ad
	}
	eG = cf
	k5 = eF
	goto bN
g8:
	AT = *(*int32)(unsafe.Add(a, uint32(k3)+8))
	eE = AT + eD
	goto g9
ha:
	AV = *(*int32)(unsafe.Add(a, uint32(k4)+8))
	cf = AV + eE
	goto hb
C:
	la = 1
	lb = eI + la
	if uint32(lb) < uint32(bl) {
		eH = bl
		eI = lb
		goto bO
	}
	eJ = bl
	lc = la
	goto bS
hc:
	A4 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bl = A4
	goto C
bR:
	k9 = k7 + 1
	A3 = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	if uint32(k9) < uint32(A3) {
		k7 = k9
		ch = ch + 4
		goto bP
	}
	goto hc
ae:
	if lc&base.B2i32(1 < uint32(bk)) == 0 {
		ls = bk
		lt = eM
		goto ac
	}
	lj = 0
	bm = Fn9467(m)
	a = m.M
	A8 = m.ExcPending
	if A8 != 0 {
		goto a
	}
	lk = 0
	Fn11260(m, bm, bk, lk, lk)
	a = m.M
	A9 = m.ExcPending
	if A9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bm
	ci = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ci)
	eN = Fn9866(m, 0, 195, c+56, c+8)
	a = m.M
	Ba = m.ExcPending
	if Ba != 0 {
		goto a
	}
	ll = *(*int32)(unsafe.Add(a, _consts[65]))
	Bb = int32(*(*uint8)(unsafe.Add(a, uint32(eN)+25)))
	if Bb != 1 {
		goto a5
	}
	Bc = *(*int32)(unsafe.Add(a, uint32(ll)+124))
	Bd = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	lm = Bc + Bd<<4
	Be = int32(*(*uint8)(unsafe.Add(a, uint32(lm)+9)))
	if Be == 0 {
		goto a5
	}
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	Bf = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = Bf + 1
a5:
	Bg = *(*int32)(unsafe.Add(a, uint32(ll)+68))
	lo = eN - Bg
	eO = base.I32_div_s(lo, int32(28))
	Bh = *(*int32)(unsafe.Add(a, uint32(p)+8))
	eP = Fn9493(m, 4, Bh, 0)
	a = m.M
	Bi = m.ExcPending
	if Bi != 0 {
		goto a
	}
	if eM&1 != 0 {
		goto hd
	}
	if bm == 0 {
		goto he
	}
	lq = *(*int32)(unsafe.Add(a, _consts[65]))
	Bj = *(*int32)(unsafe.Add(a, uint32(lq)+68))
	Bk = *(*int32)(unsafe.Add(a, uint32(lq)+64))
	*(*int32)(unsafe.Add(a, uint32(Bj+lo)+16)) = Bk
	lr = 0
	e5 = lr
	e6 = eO
	e7 = eP
	e8 = bm
	e9 = lr
	fa = ci
	goto W
bU:
	lh = base.B2i32(lf == 0) | eL
	li = ld - 1
	if li != 0 {
		ld = li
		eK = eK + 4
		eL = lh
		goto bT
	}
	eM = lh
	goto ae
hd:
	fc = lj
	fd = eO
	bt = eP
	av = bm
	fe = d
	aw = 0
	ff = ci
	goto V
he:
	lp = 0
	e5 = lj
	e6 = eO
	e7 = eP
	e8 = lp
	e9 = lp
	fa = ci
	goto W
g0:
	eR = lu
	cj = 0
	eS = q
hf:
	Bm = *(*int32)(unsafe.Add(a, uint32(p+12+eS<<2)))
	ck = *(*int32)(unsafe.Add(a, uint32(Bm)+8))
	if ck == 0 {
		cn = eR
		e3 = cj
		goto a6
	}
	Bn = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	if Bn == 0 {
		cn = eR
		e3 = cj
		goto a6
	}
	eT = 0
	eU = cj
hg:
	Bo = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(c) <= uint32(Bo) {
		goto B
	}
	Bp = *(*int32)(unsafe.Add(a, _consts[64]))
	lv = *(*int32)(unsafe.Add(a, uint32(ck+12+eT<<2)))
	Fn9910(m, c+8, lv)
	a = m.M
	Bq = m.ExcPending
	if Bq != 0 {
		goto a
	}
	Fn9911(m, Bp, c+8, lv)
	a = m.M
	Br = m.ExcPending
	if Br != 0 {
		goto a
	}
	Bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if Bs&6 != 0 {
		goto hh
	}
	lw = 16
hi:
	bn = Fn9866(m, 0, lw, c+56, c+8)
	a = m.M
	Bt = m.ExcPending
	if Bt != 0 {
		goto a
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*uint8)(unsafe.Add(a, uint32(bn)+27)) = uint8(eV)
	if eV == 1 {
		goto hj
	}
	lB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = lB
	lE = lB
hk:
	eZ = *(*int32)(unsafe.Add(a, _consts[65]))
	BC = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+25)))
	if BC != 1 {
		goto a7
	}
	BD = *(*int32)(unsafe.Add(a, uint32(eZ)+124))
	BE = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	lF = BD + BE<<4
	BF = int32(*(*uint8)(unsafe.Add(a, uint32(lF)+9)))
	if BF == 0 {
		goto a7
	}
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	BG = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = BG + 1
a7:
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+64))
	if eV != 2 {
		goto n
	}
	if e0 == 0 {
		goto n
	}
	BH = *(*int32)(unsafe.Add(a, uint32(eZ)+68))
	e1 = BH + e0*28
	lH = e1 - 1
	BI = int32(*(*uint8)(unsafe.Add(a, uint32(lH))))
	if BI != 2 {
		goto n
	}
	BJ = *(*int32)(unsafe.Add(a, uint32(e1-16)))
	if BJ != lE {
		goto n
	}
	lI = 1
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(e1-28)+24)))
	switch lJ - 16 {
	case 0, 1, 2, 3, 4, 5, 32, 98, 99, 106, 107, 122, 132, 138:
		e2 = lI
		goto a8
	case 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 100, 101, 102, 103, 104, 105, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 123, 124, 125, 126, 127, 128, 129, 130, 131, 133, 134, 135, 136, 137:
		goto a9
	default:
	}
	lK = lJ - 180
	if 16 < uint32(lK) {
		goto a9
	}
	if int32(1)<<(uint(lK)%32)&82433 != 0 {
		e2 = lI
		goto a8
	}
a9:
	e2 = 0
a8:
	if e2 == 0 {
		goto n
	}
	BK = 34
	*(*uint8)(unsafe.Add(a, uint32(lH))) = uint8(BK)
n:
	lL = 0
	BL = Fn9866(m, lL, 44, c+32, lL)
	a = m.M
	BM = m.ExcPending
	if BM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(BL)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(eQ+eU<<2))) = e0
	lM = 1
	lN = eU + lM
	lO = eT + lM
	BN = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	if uint32(lO) < uint32(BN) {
		eT = lO
		eU = lN
		goto hg
	}
	BO = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cn = BO
	e3 = lN
a6:
	lP = eS + 1
	if uint32(lP) < uint32(cn) {
		eR = cn
		cj = e3
		eS = lP
		goto hf
	}
	goto g1
hh:
	lw = 196
	goto hi
ba:
	lD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	Bx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if Bx != 6 {
		cm = lD
		goto bb
	}
	By = *(*int32)(unsafe.Add(a, _consts[77]))
	cl = m.T0[By].(func(*base.Module, int32) int32)(m, lD)
	a = m.M
	Bz = m.ExcPending
	if Bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cl
	BA = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+4)))
	if BA&64 == 0 {
		cm = cl
		goto bb
	}
	BB = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+49)) = uint8(BB)
	cm = cl
bb:
	eY = lC + bp<<4
	*(*int32)(unsafe.Add(a, uint32(eY)+12)) = 0
	Dk = *(*int64)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(eY)+4)) = Dk
	*(*int32)(unsafe.Add(a, uint32(eY))) = cm
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = bp
	lE = cm
	goto hk
hl:
	Bw = *(*int32)(unsafe.Add(a, uint32(bo)+124))
	lC = Bw
	goto ba
hj:
	bo = *(*int32)(unsafe.Add(a, _consts[65]))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+116))
	*(*int32)(unsafe.Add(a, uint32(bo)+116)) = bp + 1
	eW = *(*int32)(unsafe.Add(a, _consts[78]))
	if uint32(bp) < uint32(eW) {
		goto hl
	}
	lx = eW << 4
	ly = eW
hm:
	lz = lx + 256
	eX = ly + 16
	if uint32(eX) <= uint32(bp) {
		lx = lz
		ly = eX
		goto hm
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = eX
	Bu = *(*int32)(unsafe.Add(a, uint32(bo)+124))
	lA = Fn9491(m, Bu, lz)
	a = m.M
	Bv = m.ExcPending
	if Bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+124)) = lA
	lC = lA
	goto ba
g2:
	BP = *(*int32)(unsafe.Add(a, uint32(bq)+68))
	lR = BP
	goto g3
g4:
	fc = br
	fd = -1
	bt = lU
	av = 0
	fe = d
	aw = eQ
	ff = q
	goto V
g5:
	lX = 4
	goto g6
gR:
	l3 = 28
	l4 = 0
	ax = l4
	fg = l4
	l5 = 1
hn:
	l6 = fg << 2
	l7 = *(*int32)(unsafe.Add(a, uint32(p+12+l6)))
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+12))
	co = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if co != 0 {
		goto ho
	}
	if ff == 0 {
		goto hp
	}
hq:
	if av == 0 {
		cp = ax
		goto X
	}
	mi = *(*int32)(unsafe.Add(a, _consts[65]))
	Co = *(*int32)(unsafe.Add(a, uint32(mi)+68))
	Cp = *(*int32)(unsafe.Add(a, uint32(mi)+64))
	*(*int32)(unsafe.Add(a, uint32(Co+fd*l3)+16)) = Cp
	cp = ax
X:
	Cq = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(c) <= uint32(Cq) {
		goto B
	}
	Cr = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn9910(m, c+8, l8)
	a = m.M
	Cs = m.ExcPending
	if Cs != 0 {
		goto a
	}
	Fn9911(m, Cr, c+8, l8)
	a = m.M
	Ct = m.ExcPending
	if Ct != 0 {
		goto a
	}
	if l5 != 0 {
		goto hr
	}
	mj = 0
	fl = Fn9866(m, mj, 31, c+8, mj)
	a = m.M
	Cw = m.ExcPending
	if Cw != 0 {
		goto a
	}
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(fl)+27)) = uint8(mk)
	if mk == 1 {
		goto hs
	}
	Cz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(fl)+12)) = Cz
bc:
	bw = *(*int32)(unsafe.Add(a, _consts[65]))
	cr = *(*int32)(unsafe.Add(a, uint32(bw)+64))
	*(*int32)(unsafe.Add(a, uint32(bw)+64)) = cr + 1
	fq = *(*int32)(unsafe.Add(a, _consts[66]))
	if uint32(cr) < uint32(fq) {
		goto ht
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = fq << 2
	CH = *(*int32)(unsafe.Add(a, uint32(bw)+68))
	mr = Fn9491(m, CH, fq*112)
	a = m.M
	CI = m.ExcPending
	if CI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bw)+68)) = mr
	ms = mr
hu:
	bx = ms + cr*28
	*(*int32)(unsafe.Add(a, uint32(bx)+24)) = 42
	*(*int64)(unsafe.Add(a, uint32(bx)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(bx)+12)) = 4294967295
	CJ = *(*int32)(unsafe.Add(a, _consts[61]))
	mt = 0
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = mt
	*(*int32)(unsafe.Add(a, uint32(bx)+20)) = CJ
	*(*int32)(unsafe.Add(a, uint32(bt+l6))) = cr
	mu = fg + 1
	mv = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(mu) < uint32(mv) {
		ax = cp
		fg = mu
		l5 = mt
		goto hn
	}
	if mv != 0 {
		goto gU
	}
	goto gS
ho:
	B6 = *(*int32)(unsafe.Add(a, uint32(co)+8))
	if B6 == 0 {
		cp = ax
		goto X
	}
	fh = aw + ax<<2
	fi = co + 12
	l9 = 0
hv:
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	if aw != 0 {
		goto hw
	}
hx:
	if av == 0 {
		goto bd
	}
	Cb = *(*int32)(unsafe.Add(a, _consts[65]))
	Cc = *(*int32)(unsafe.Add(a, uint32(Cb)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Cc
	md = 4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = md
	Cd = int32(*(*uint8)(unsafe.Add(a, uint32(fj)+16)))
	if Cd == md {
		goto hy
	}
	Ch = *(*int32)(unsafe.Add(a, uint32(fj)+8))
	Ci = Fn11291(m, av, Ch, c+8)
	a = m.M
	Cj = m.ExcPending
	if Cj != 0 {
		goto a
	}
bd:
	me = 4
	fk = l9 + 1
	Ck = *(*int32)(unsafe.Add(a, uint32(co)+8))
	if uint32(fk) < uint32(Ck) {
		fh = fh + me
		fi = fi + me
		l9 = fk
		goto hv
	}
	cp = fk + ax
	goto X
hw:
	ma = *(*int32)(unsafe.Add(a, _consts[65]))
	B7 = *(*int32)(unsafe.Add(a, uint32(ma)+68))
	B8 = *(*int32)(unsafe.Add(a, uint32(fh)))
	mb = B7 + B8*28
	B9 = int32(*(*uint8)(unsafe.Add(a, uint32(mb)+24)))
	if B9 == 42 {
		goto hz
	}
	mc = 8
hA:
	Ca = *(*int32)(unsafe.Add(a, uint32(ma)+64))
	*(*int32)(unsafe.Add(a, uint32(mb+mc))) = Ca
	goto hx
hz:
	mc = 4
	goto hA
hy:
	Ce = *(*int32)(unsafe.Add(a, uint32(fj)+8))
	Cf = Fn11304(m, av, Ce, c+8)
	a = m.M
	Cg = m.ExcPending
	if Cg != 0 {
		goto a
	}
	goto bd
hp:
	mf = *(*int32)(unsafe.Add(a, _consts[65]))
	Cl = *(*int32)(unsafe.Add(a, uint32(mf)+68))
	mg = Cl + fc*l3
	Cm = int32(*(*uint8)(unsafe.Add(a, uint32(mg)+24)))
	if Cm == 42 {
		goto hB
	}
	mh = 8
hC:
	Cn = *(*int32)(unsafe.Add(a, uint32(mf)+64))
	*(*int32)(unsafe.Add(a, uint32(mg+mh))) = Cn
	goto hq
hB:
	mh = 4
	goto hC
hr:
	Cu = Fn9906(m, l0, 31, c+8, 0)
	a = m.M
	Cv = m.ExcPending
	if Cv != 0 {
		goto a
	}
	goto bc
be:
	mq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	CB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if CB != 6 {
		fo = mq
		goto bf
	}
	CC = *(*int32)(unsafe.Add(a, _consts[77]))
	cq = m.T0[CC].(func(*base.Module, int32) int32)(m, mq)
	a = m.M
	CD = m.ExcPending
	if CD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cq
	CE = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+4)))
	if CE&64 == 0 {
		fo = cq
		goto bf
	}
	CF = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(CF)
	fo = cq
bf:
	Dl = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	fp = mp + bv<<4
	*(*int32)(unsafe.Add(a, uint32(fp)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(fp)+4)) = Dl
	*(*int32)(unsafe.Add(a, uint32(fp))) = fo
	*(*int32)(unsafe.Add(a, uint32(fl)+12)) = bv
	goto bc
hD:
	CA = *(*int32)(unsafe.Add(a, uint32(bu)+124))
	mp = CA
	goto be
hs:
	bu = *(*int32)(unsafe.Add(a, _consts[65]))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+116))
	*(*int32)(unsafe.Add(a, uint32(bu)+116)) = bv + 1
	fm = *(*int32)(unsafe.Add(a, _consts[78]))
	if uint32(bv) < uint32(fm) {
		goto hD
	}
	ml = fm << 4
	mm = fm
hE:
	mn = ml + 256
	fn = mm + 16
	if uint32(fn) <= uint32(bv) {
		ml = mn
		mm = fn
		goto hE
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = fn
	Cx = *(*int32)(unsafe.Add(a, uint32(bu)+124))
	mo = Fn9491(m, Cx, mn)
	a = m.M
	Cy = m.ExcPending
	if Cy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+124)) = mo
	mp = mo
	goto be
ht:
	CG = *(*int32)(unsafe.Add(a, uint32(bw)+68))
	ms = CG
	goto hu
gW:
	mA = 4
	goto gX
gY:
	mD = 0
	CQ = Fn9866(m, mD, 70, c+56, mD)
	a = m.M
	CR = m.ExcPending
	if CR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(CQ)+16)) = 2
	goto y
gZ:
	Fn9443(m, aw)
	a = m.M
	CW = m.ExcPending
	if CW != 0 {
		goto a
	}
	goto a3
	goto a3
}
func Fn10034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, r, c, s, b, t, u, v, f, w, x, h, y, i, z, A int32
	var g, B, j, k, l, C, D, n, E, F, G, H, I, J, K, o int32
	var L, N, p, O, q, P, Q, R, d int32
	var S int64
	e = 0
	r = m.G0
	c = r - 32
	m.G0 = c
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if s != 11 {
		d = e
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	if t == 65 {
		goto g
	}
	n = b + 8
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if E&64 != 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 1
	I = Fn9686(m, c+16, n, l1, c+15, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	o = K - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o == 0 {
		goto i
	}
d:
	if I != 0 {
		goto c
	}
j:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if N == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	q = O - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn11804(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
e:
	R = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	d = e
b:
	m.G0 = c + 32
	return d
c:
	d = -1
	goto b
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	f = Fn9964(m, u, l1, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if x == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	i = y - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn11804(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if j&65280 == 0 {
		d = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if k&15 != 8 {
		goto k
	}
	l = 0
l:
	if l == 0 {
		goto m
	}
	Fn11809(m, l0)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		d = e
		goto b
	}
a:
	return 0
k:
	l = k & 128
	goto l
m:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C + 1
	d = e
	goto b
h:
	F = Fn9686(m, c+16, n, l1, c+15, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto j
	}
	goto c
i:
	Fn11804(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn25156(m *base.Module, l0 int32) int32 {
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
	x = Fn25375(m, l0+68, l0+4)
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
	f = Fn25472(m, 152)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	B = Fn26674(m, f, l0+132, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if D <= 0 {
		goto c
	}
	E = Fn26607(m, B)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn24939(m, E)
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23945296
	c = b + 16
	n = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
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
	s = Fn25375(m, c, l0+4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn26714(m, c)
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
	Fn25363(m, d, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 23946332
	b = c + 16
	ah = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	p = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if p == 0 {
		goto i
	}
	e = Fn26959(m, p)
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
	B = Fn25259(m, l0, l1, l2, l3, n, b, 0, l4)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
	ak = Fn26714(m, b)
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
func Fn25259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 23990908
	mc = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+144)) = uint16(mc)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 24309316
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
	U = 23946336
	if h&63488 != 55296 {
		goto aq
	}
	fa = int32(*(*uint16)(unsafe.Add(a, _consts[80])))
	if fa == 0 {
		goto ar
	}
	mi = 23946338
	if h == fa {
		goto as
	}
	fc = int32(*(*uint16)(unsafe.Add(a, _consts[81])))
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
	hN = Fn26543(m, l2-hM, be)
	a = m.M
	hO = l2 - hN
	dB = bg + 72
	Fn26735(m, l1, hN, hO, dB)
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
	n4 = Fn26544(m, l2+hM, hQ)
	a = m.M
	hR = n4 - l2
	dC = bg + 104
	Fn26735(m, l1, l2, hR, dC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = dC
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65556
	n5 = 0
	*(*uint16)(unsafe.Add(a, uint32(dC+hR<<1))) = uint16(n5)
	m.G0 = bf + 16
	c = l2
b:
	tr = Fn26714(m, b+140)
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
	lX = Fn26543(m, l2-lW, cH)
	a = m.M
	lY = l2 - lX
	eX = cJ + 72
	Fn26735(m, l1, lX, lY, eX)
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
	tp = Fn26544(m, l2+lW, l8)
	a = m.M
	l9 = tp - l2
	eY = cJ + 104
	Fn26735(m, l1, l2, l9, eY)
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
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[82]))))
	e5 = int32(uint32(mh)>>2) & 1
	goto ap
e:
	A = V
	goto d
aq:
	e6 = int32(*(*uint16)(unsafe.Add(a, _consts[80])))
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
	fb = int32(*(*uint16)(unsafe.Add(a, _consts[81])))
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
	f9 = Fn25472(m, 152)
	a = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	if f9 == 0 {
		goto cj
	}
	mI = *(*int32)(unsafe.Add(a, uint32(v)+136))
	C = Fn26669(m, f9, l1, b+204, mI, l7)
	a = m.M
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	mK = Fn26642(m, C)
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
	Fn27071(m, c2, C, l7)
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
	m4 = Fn26695(m, l4, b+76, 0, 1)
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
	aY = Fn26724(m, l1, b+216)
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
	g5 = Fn26543(m, l2-g4, a2)
	a = m.M
	g6 = l2 - g5
	dj = a4 + 72
	Fn26735(m, l1, g5, g6, dj)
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
	nv = Fn26544(m, l2+g4, g8)
	a = m.M
	g9 = nv - l2
	dk = a4 + 104
	Fn26735(m, l1, l2, g9, dk)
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
	gY = Fn26543(m, l2-gX, aZ)
	a = m.M
	gZ = l2 - gY
	dh = a1 + 72
	Fn26735(m, l1, gY, gZ, dh)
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
	no = Fn26544(m, l2+gX, g1)
	a = m.M
	g2 = no - l2
	di = a1 + 104
	Fn26735(m, l1, l2, g2, di)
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
	nx = Fn26725(m, l4, aY)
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
	nG = Fn26695(m, l4, b+76, 0, 1)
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
	nT = Fn26753(m, l4, b+140, hv, hx)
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
	hX = Fn26543(m, l2-hW, bh)
	a = m.M
	hY = l2 - hX
	dG = bj + 72
	Fn26735(m, l1, hX, hY, dG)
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
	od = Fn26544(m, l2+hW, h0)
	a = m.M
	h1 = od - l2
	dH = bj + 104
	Fn26735(m, l1, l2, h1, dH)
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
	k2 = Fn26543(m, l2-k1, cl)
	a = m.M
	k3 = l2 - k2
	ez = cn + 72
	Fn26735(m, l1, k2, k3, ez)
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
	rs = Fn26544(m, l2+k1, k5)
	a = m.M
	k6 = rs - l2
	eA = cn + 104
	Fn26735(m, l1, l2, k6, eA)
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
	os = Fn26957(m, it, bt, bs+14, 1)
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
	x = Fn25158(m, l1, eK)
	a = m.M
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	if x == 0 {
		goto fE
	}
	eL = Fn25159(m, x, 0)
	a = m.M
	sb = m.ExcPending
	if sb != 0 {
		goto a
	}
	if eL != 0 {
		goto fF
	}
fG:
	se = Fn26714(m, x+196)
	a = m.M
	sf = m.ExcPending
	if sf != 0 {
		goto a
	}
	sg = Fn26714(m, x+132)
	a = m.M
	sh = m.ExcPending
	if sh != 0 {
		goto a
	}
	si = Fn26714(m, x+68)
	a = m.M
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
	sk = Fn26714(m, x+4)
	a = m.M
	sl = m.ExcPending
	if sl != 0 {
		goto a
	}
	Fn24939(m, x)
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
	sp = Fn25774(m, cx+cy<<1, lx-cy)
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
	lD = Fn25156(m, J)
	a = m.M
	su = m.ExcPending
	if su != 0 {
		goto a
	}
	sv = Fn26714(m, J+132)
	a = m.M
	sw = m.ExcPending
	if sw != 0 {
		goto a
	}
	sx = Fn26714(m, J+68)
	a = m.M
	sy = m.ExcPending
	if sy != 0 {
		goto a
	}
	sz = Fn26714(m, J+4)
	a = m.M
	sA = m.ExcPending
	if sA != 0 {
		goto a
	}
	Fn24939(m, J)
	a = m.M
	sB = m.ExcPending
	if sB != 0 {
		goto a
	}
	if lD == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 23946368
	sC = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	lE = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	sD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	t = b + 76
	sE = 8
	*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(sE)
	*(*int32)(unsafe.Add(a, uint32(t))) = 24309316
	eR = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	if eR == 0 {
		goto fO
	}
	cA = Fn26959(m, eR)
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
	sG = Fn25259(m, l0, l1, sD, l3, l4, t, 1, l7)
	a = m.M
	sH = m.ExcPending
	if sH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = sG
	sI = Fn26714(m, t)
	a = m.M
	sJ = m.ExcPending
	if sJ != 0 {
		goto a
	}
	sK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = sK
	sL = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(sL)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 24309316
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
	y = Fn25472(m, 16)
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
	lQ = Fn26543(m, l2-lP, cE)
	a = m.M
	lR = l2 - lQ
	eU = cG + 72
	Fn26735(m, l1, lQ, lR, eU)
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
	s9 = Fn26544(m, l2+lP, lT)
	a = m.M
	lU = s9 - l2
	eV = cG + 104
	Fn26735(m, l1, l2, lU, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cF)+8)) = eV
	*(*int32)(unsafe.Add(a, uint32(l7))) = 7
	ta = 0
	*(*uint16)(unsafe.Add(a, uint32(eV+lU<<1))) = uint16(ta)
	m.G0 = cF + 16
f1:
	tb = Fn26714(m, b+76)
	a = m.M
	tc = m.ExcPending
	if tc != 0 {
		goto a
	}
	c = l2
	goto b
S:
	k8 = Fn25472(m, 92)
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
	eD = Fn25206(m, k8, l4, I, ao, 0, rG)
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
	w = Fn25472(m, 20)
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
	lj = Fn26543(m, l2-li, cr)
	a = m.M
	lk = l2 - lj
	eG = ct + 72
	Fn26735(m, l1, lj, lk, eG)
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
	rN = Fn26544(m, l2+li, lm)
	a = m.M
	ln = rN - l2
	eH = ct + 104
	Fn26735(m, l1, l2, ln, eH)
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
	rx = Fn26714(m, b+76)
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
	j7 = Fn26543(m, l2-j6, bZ)
	a = m.M
	j8 = l2 - j7
	el = b1 + 72
	Fn26735(m, l1, j7, j8, el)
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
	qO = Fn26544(m, l2+j6, ka)
	a = m.M
	kb = qO - l2
	em = b1 + 104
	Fn26735(m, l1, l2, kb, em)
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
	jY = Fn25472(m, 152)
	a = m.M
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
	if jY == 0 {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 23946592
	s = G + 16
	qi = 8
	*(*uint16)(unsafe.Add(a, uint32(s)+4)) = uint16(qi)
	*(*int32)(unsafe.Add(a, uint32(s))) = 24309316
	eg = *(*int32)(unsafe.Add(a, uint32(G+12)))
	if eg == 0 {
		goto gz
	}
	bX = Fn26959(m, eg)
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
	H = Fn26674(m, jY, s, l7)
	a = m.M
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	ql = Fn26714(m, s)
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
	qF = Fn26607(m, H)
	a = m.M
	qG = m.ExcPending
	if qG != 0 {
		goto a
	}
	Fn24939(m, qF)
	a = m.M
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	an = eh
j:
	m.G0 = G + 80
	*(*uint16)(unsafe.Add(a, uint32(b)+76)) = uint16(an)
	qK = Fn26695(m, l4, b+76, 0, 1)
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
	pD = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(n)>>10)&4194302)+uint32(_consts[83]))))
	pE = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(n)>>4)&126+pD<<1)+uint32(_consts[84]))))
	bQ = n&31 + pE<<2
B:
	jt = int32(*(*uint16)(unsafe.Add(a, uint32(bQ<<1)+uint32(_consts[84]))))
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
	bW = Fn26443(m, p1, jL)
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
	qa = Fn26753(m, l4, bW, jR, jT)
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
	qd = Fn26714(m, b+76)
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 23946352
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+216))
	q = b + 76
	oK = 8
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(oK)
	*(*int32)(unsafe.Add(a, uint32(q))) = 24309316
	dZ = *(*int32)(unsafe.Add(a, uint32(b+72)))
	if dZ == 0 {
		goto gX
	}
	bF = Fn26959(m, dZ)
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
	oM = Fn25259(m, l0, l1, oJ, l3, l4, q, 1, l7)
	a = m.M
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = oM
	oO = Fn26714(m, q)
	a = m.M
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = oQ
	ja = Fn25472(m, 92)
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
	bJ = Fn25206(m, ja, l4, E, ji, D, oZ)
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
	pc = Fn25261(m, aj, D, l7)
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
	Fn26746(m, l4)
	a = m.M
hb:
	ps = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	pt = Fn25261(m, ps, D, l7)
	a = m.M
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+76)) = uint16(pt)
	pv = Fn26695(m, l4, b+76, 0, 1)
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
	i2 = Fn26543(m, l2-i1, bC)
	a = m.M
	i3 = l2 - i2
	dX = bE + 72
	Fn26735(m, l1, i2, i3, dX)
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
	oG = Fn26544(m, l2+i1, i5)
	a = m.M
	i6 = oG - l2
	dY = bE + 104
	Fn26735(m, l1, l2, i6, dY)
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
	jc = Fn26543(m, l2-jb, bG)
	a = m.M
	jd = l2 - jc
	d0 = bI + 72
	Fn26735(m, l1, jc, jd, d0)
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
	oV = Fn26544(m, l2+jb, jf)
	a = m.M
	jg = oV - l2
	d1 = bI + 104
	Fn26735(m, l1, l2, jg, d1)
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
	jk = Fn26543(m, l2-jj, bK)
	a = m.M
	jl = l2 - jk
	d2 = bM + 72
	Fn26735(m, l1, jk, jl, d2)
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
	o4 = Fn26544(m, l2+jj, jn)
	a = m.M
	jo = o4 - l2
	d3 = bM + 104
	Fn26735(m, l1, l2, jo, d3)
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
	Fn27070(m, bN, D, l7)
	a = m.M
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	goto g8
hm:
	Fn27074(m, bN, bJ, bO)
	a = m.M
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	Fn27074(m, d6, bJ, bP)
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
	pB = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(n)>>4)&268435454)+uint32(_consts[84]))))
	bQ = n&31 + pB<<2
	goto B
gK:
	if uint32(n) < 56320 {
		goto hx
	}
	js = 0
hy:
	pC = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(n)>>4)&268435454+js)+uint32(_consts[84]))))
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
	pH = Fn26731(m, l1, S)
	a = m.M
	jA = Fn26122(m, pH, 10)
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
	pO = Fn25261(m, pN, bR, l7)
	a = m.M
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+76)) = uint16(pO)
	pQ = Fn26695(m, l4, b+76, 0, 1)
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
	jC = Fn26543(m, l2-jB, bS)
	a = m.M
	jD = l2 - jC
	ed = bU + 72
	Fn26735(m, l1, jC, jD, ed)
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
	pL = Fn26544(m, l2+jB, jF)
	a = m.M
	jG = pL - l2
	ee = bU + 104
	Fn26735(m, l1, l2, jG, ee)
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
	p4 = Fn26720(m, F+312, jL)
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
	p7 = Fn26695(m, l4, bV+14, 0, jP)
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
	Fn27071(m, ei, H, l7)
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
	kd = Fn26543(m, l2-kc, b2)
	a = m.M
	ke = l2 - kd
	en = b4 + 72
	Fn26735(m, l1, kd, ke, en)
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
	qT = Fn26544(m, l2+kc, kg)
	a = m.M
	kh = qT - l2
	eo = b4 + 104
	Fn26735(m, l1, l2, kh, eo)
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
	kl = Fn26543(m, l2-kk, b5)
	a = m.M
	km = l2 - kl
	ep = b7 + 72
	Fn26735(m, l1, kl, km, ep)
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
	qZ = Fn26544(m, l2+kk, ko)
	a = m.M
	kp = qZ - l2
	eq = b7 + 104
	Fn26735(m, l1, l2, kp, eq)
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
	kt = Fn26543(m, l2-ks, b8)
	a = m.M
	ku = l2 - kt
	er = ca + 72
	Fn26735(m, l1, kt, ku, er)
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
	q5 = Fn26544(m, l2+ks, kw)
	a = m.M
	kx = q5 - l2
	es = ca + 104
	Fn26735(m, l1, l2, kx, es)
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
	kD = Fn26543(m, l2-kC, cc)
	a = m.M
	kE = l2 - kD
	et = ce + 72
	Fn26735(m, l1, kD, kE, et)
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
	rb = Fn26544(m, l2+kC, kG)
	a = m.M
	kH = rb - l2
	eu = ce + 104
	Fn26735(m, l1, l2, kH, eu)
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
	kL = Fn26543(m, l2-kK, cf)
	a = m.M
	kM = l2 - kL
	ev = ch + 72
	Fn26735(m, l1, kL, kM, ev)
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
	ri = Fn26544(m, l2+kK, kO)
	a = m.M
	kP = ri - l2
	ew = ch + 104
	Fn26735(m, l1, l2, kP, ew)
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
	kW = Fn26543(m, l2-kV, ci)
	a = m.M
	kX = l2 - kW
	ex = ck + 72
	Fn26735(m, l1, kW, kX, ex)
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
	ro = Fn26544(m, l2+kV, kZ)
	a = m.M
	k0 = ro - l2
	ey = ck + 104
	Fn26735(m, l1, l2, k0, ey)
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
	ru = Fn26695(m, l4, b+76, 0, 1)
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
	la = Fn26543(m, l2-k9, co)
	a = m.M
	lb = l2 - la
	eB = cq + 72
	Fn26735(m, l1, la, lb, eB)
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
	rD = Fn26544(m, l2+k9, ld)
	a = m.M
	le = rD - l2
	eC = cq + 104
	Fn26735(m, l1, l2, le, eC)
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
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 23946076
	*(*int32)(unsafe.Add(a, uint32(w))) = 23946024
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
	Fn26746(m, l4)
	a = m.M
ii:
	r3 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	r4 = Fn25262(m, r3, w, l7)
	a = m.M
	r5 = m.ExcPending
	if r5 != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+76)) = uint16(r4)
	r6 = Fn26695(m, l4, b+76, 0, 1)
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
	lp = Fn26543(m, l2-lo, cu)
	a = m.M
	lq = l2 - lp
	eI = cw + 72
	Fn26735(m, l1, lp, lq, eI)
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
	rV = Fn26544(m, l2+lo, ls)
	a = m.M
	lt = rV - l2
	eJ = cw + 104
	Fn26735(m, l1, l2, lt, eJ)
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
	sc = Fn26720(m, eL+132, x+196)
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
	Fn26746(m, l4)
	a = m.M
iy:
	tg = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	th = Fn25262(m, tg, y, l7)
	a = m.M
	ti = m.ExcPending
	if ti != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+222)) = uint16(th)
	tj = Fn26695(m, l4, b+222, 0, 1)
	a = m.M
	tk = m.ExcPending
	if tk != 0 {
		goto a
	}
	tl = Fn26714(m, b+76)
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
	u = Fn25472(m, 84)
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
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 23946212
	*(*int32)(unsafe.Add(a, uint32(y))) = 23946164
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
	lK = Fn26543(m, l2-lJ, cB)
	a = m.M
	lL = l2 - lK
	eS = cD + 72
	Fn26735(m, l1, lK, lL, eS)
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
	s1 = Fn26544(m, l2+lJ, lN)
	a = m.M
	lO = s1 - l2
	eT = cD + 104
	Fn26735(m, l1, l2, lO, eT)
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
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 23945708
	*(*int32)(unsafe.Add(a, uint32(u))) = 23945660
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 24309316
	sV = Fn26720(m, u+8, b+76)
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
func Fn25265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn27068(m, I)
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
	Fn26453(m, mK)
	a = m.M
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	aa = Fn25472(m, 16)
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
	*(*int32)(unsafe.Add(a, uint32(aa))) = 23946312
	mN = 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+376)) = uint16(mN)
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = aa
	fp = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(fp)
	fq = 24309316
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
	lK = Fn25472(m, 64)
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
	tX = Fn26714(m, j+12)
	a = m.M
	tY = m.ExcPending
	if tY != 0 {
		goto a
	}
	tZ = Fn26714(m, j+76)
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
	mr = Fn25188(m, ci)
	a = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	Fn24939(m, mr)
	a = m.M
	mt = m.ExcPending
	if mt == 0 {
		goto aP
	}
a:
	return
aB:
	mx = Fn26607(m, ff)
	a = m.M
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	Fn24939(m, mx)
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
	Fn27068(m, D)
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
	Fn27077(m, I, 0)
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
	Fn27075(m, r, eN, 0, l4)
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
	fT = 23946390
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
	Fn27075(m, r, cK, 0, l4)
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
	ne = Fn25188(m, f9)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	Fn24939(m, ne)
	a = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
P:
	nh = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	E = Fn25157(m, l1, c+144, nh, l4)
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
	nm = Fn25774(m, aS+aT<<1, gc-aT)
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
	nz = Fn26711(m, c+12, cQ, cQ, c+140, cQ, 1)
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
	nC = Fn26751(m, c+12, aV, aV, cR, aV, gm)
	a = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	c1 = p
T:
	n4 = Fn26714(m, E+132)
	a = m.M
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	n6 = Fn26714(m, E+68)
	a = m.M
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	n8 = Fn26714(m, E+4)
	a = m.M
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	Fn24939(m, E)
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
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[82]))))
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
	gK = Fn25472(m, 64)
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
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[82]))))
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
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[82]))))
	f8 = int32(uint32(m9)>>2) & 1
	goto bL
bM:
	Fn27071(m, r, cK, l4)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	goto bN
R:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = -1
	nE = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aW = Fn25161(m, l1, c+144, nE, c+140, 0)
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
	gE = Fn26543(m, i-gD, a2)
	a = m.M
	gF = i - gE
	cZ = l0 + 72
	Fn26735(m, l1, gE, gF, cZ)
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
	n2 = Fn26544(m, i+gD, gH)
	a = m.M
	gI = n2 - i
	c0 = l0 + 104
	Fn26735(m, l1, i, gI, c0)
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
	nt = Fn26753(m, c+12, E+4, gi, gk)
	a = m.M
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	nv = 59
	*(*uint16)(unsafe.Add(a, uint32(c)+140)) = uint16(nv)
	nw = Fn26695(m, nt, c+140, 0, 1)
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
	nI = Fn25774(m, aX+aY<<1, gq-aY)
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
	nX = Fn26607(m, aW)
	a = m.M
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	Fn24939(m, nX)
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
	gy = Fn26543(m, i-gx, a0)
	a = m.M
	gz = i - gy
	cX = l0 + 72
	Fn26735(m, l1, gy, gz, cX)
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
	nS = Fn26544(m, i+gx, gB)
	a = m.M
	gC = nS - i
	cY = l0 + 104
	Fn26735(m, l1, i, gC, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = cY
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65559
	nT = 0
	*(*uint16)(unsafe.Add(a, uint32(cY+gC<<1))) = uint16(nT)
	m.G0 = a1 + 16
	nU = Fn26607(m, aW)
	a = m.M
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	Fn24939(m, nU)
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
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 23946394
	v = c + 144
	oG = 8
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(oG)
	*(*int32)(unsafe.Add(a, uint32(v))) = 24309316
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
	oL = Fn27036(m, l1, b, k, v, 0)
	a = m.M
	oM = Fn26714(m, v)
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
	Fn27068(m, F)
	a = m.M
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+220)) = l0
	hw = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+132)) = uint16(hw)
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = 24309316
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
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 24309316
	*(*int64)(unsafe.Add(a, uint32(e)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = -1
	*(*int64)(unsafe.Add(a, uint32(e)+92)) = -1
	pr = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+112)) = uint16(pr)
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = 1
	t = Fn25258(m, e+124, l1, b, k, l4)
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
	sX = Fn26714(m, bf)
	a = m.M
	sY = m.ExcPending
	if sY != 0 {
		goto a
	}
	sZ = Fn26714(m, dk)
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
	l = Fn25472(m, 1116)
	a = m.M
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	if l == 0 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 23945580
	gO = l + 8
	base.MemoryFill(m, gO, int32(0), int32(1040))
	gP = Fn25472(m, 24)
	a = m.M
	op = m.ExcPending
	if op != 0 {
		goto a
	}
	if gP == 0 {
		goto dA
	}
	c4 = Fn27066(m, gP, 17232, 0, l4)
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
	Fn27075(m, I, c3, 0, l4)
	a = m.M
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	goto Z
co:
	c2 = Fn26707(m, gK, c+12)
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
	Fn27072(m, I, c3, l4)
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
	*(*int32)(unsafe.Add(a, uint32(c5)+16)) = 15819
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
	Fn26436(m, c5, 15835, 15836, 0, l4)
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
	*(*int32)(unsafe.Add(a, uint32(oC)+20)) = 15819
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
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 23946416
	a4 = b + 4
	w = f + 40
	oQ = 8
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(oQ)
	*(*int32)(unsafe.Add(a, uint32(w))) = 24309316
	c8 = *(*int32)(unsafe.Add(a, uint32(f+36)))
	if c8 == c7 {
		goto dL
	}
	a5 = Fn26959(m, c8)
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
	a6 = Fn27036(m, l1, a4, k, w, f+104)
	a = m.M
	oS = Fn26714(m, w)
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
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 23946464
	x = f + 40
	oY = 8
	*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(oY)
	*(*int32)(unsafe.Add(a, uint32(x))) = 24309316
	da = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if da == 0 {
		goto dQ
	}
	a8 = Fn26959(m, da)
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
	gX = Fn27036(m, l1, a4, k, x, f+104)
	a = m.M
	o0 = Fn26714(m, x)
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
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 23946512
	y = f + 40
	o3 = 8
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(o3)
	*(*int32)(unsafe.Add(a, uint32(y))) = 24309316
	db = *(*int32)(unsafe.Add(a, uint32(f+28)))
	if db == 0 {
		goto dU
	}
	a9 = Fn26959(m, db)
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
	g0 = Fn27036(m, l1, a4, k, y, 0)
	a = m.M
	o5 = Fn26714(m, y)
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
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 23946544
	z = f + 40
	o8 = 8
	*(*uint16)(unsafe.Add(a, uint32(z)+4)) = uint16(o8)
	*(*int32)(unsafe.Add(a, uint32(z))) = 24309316
	dc = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if dc == 0 {
		goto dY
	}
	ba = Fn26959(m, dc)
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
	g3 = Fn27036(m, l1, a4, k, z, 0)
	a = m.M
	pa = Fn26714(m, z)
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
	av = Fn25258(m, e+24, l1, ag, k, l4)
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
	in = Fn26543(m, b-im, bn)
	a = m.M
	io = b - in
	dw = l0 + 72
	Fn26735(m, l1, in, io, dw)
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
	pQ = Fn26544(m, b+im, iq)
	a = m.M
	ir = pQ - b
	dx = l0 + 104
	Fn26735(m, l1, b, ir, dx)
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
	as = 23946570
	U = ar & 65535
	if U&63488 != 55296 {
		goto eS
	}
	hH = int32(*(*uint16)(unsafe.Add(a, _consts[85])))
	if hH == 0 {
		goto eT
	}
	px = 23946572
	if U == hH {
		goto eU
	}
	hJ = int32(*(*uint16)(unsafe.Add(a, _consts[86])))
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
	hD = int32(*(*uint16)(unsafe.Add(a, _consts[85])))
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
	hI = int32(*(*uint16)(unsafe.Add(a, _consts[86])))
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
	iC = Fn26543(m, b-iB, br)
	a = m.M
	iD = b - iC
	dC = l0 + 72
	Fn26735(m, l1, iC, iD, dC)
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
	p3 = Fn26544(m, b+iB, iF)
	a = m.M
	iG = p3 - b
	dD = l0 + 104
	Fn26735(m, l1, b, iG, dD)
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
	iu = Fn26543(m, b-it, bp)
	a = m.M
	iv = b - iu
	dz = l0 + 72
	Fn26735(m, l1, iu, iv, dz)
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
	pV = Fn26544(m, b+it, ix)
	a = m.M
	iy = pV - b
	dA = l0 + 104
	Fn26735(m, l1, b, iy, dA)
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
	iI = Fn26543(m, b-iH, bt)
	a = m.M
	iJ = b - iI
	dE = l0 + 72
	Fn26735(m, l1, iI, iJ, dE)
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
	qb = Fn26544(m, b+iH, iL)
	a = m.M
	iM = qb - b
	dF = l0 + 104
	Fn26735(m, l1, b, iM, dF)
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
	iN = Fn25472(m, 64)
	a = m.M
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	if iN == 0 {
		goto fB
	}
	dI = Fn26707(m, iN, bf)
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
	iV = Fn26543(m, b-iU, bx)
	a = m.M
	iW = b - iV
	dJ = l0 + 72
	Fn26735(m, l1, iV, iW, dJ)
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
	qq = Fn26544(m, b+iU, iY)
	a = m.M
	iZ = qq - b
	dK = l0 + 104
	Fn26735(m, l1, b, iZ, dK)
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
	iP = Fn26543(m, b-iO, bv)
	a = m.M
	iQ = b - iP
	dG = l0 + 72
	Fn26735(m, l1, iP, iQ, dG)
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
	qh = Fn26544(m, b+iO, iS)
	a = m.M
	iT = qh - b
	dH = l0 + 104
	Fn26735(m, l1, b, iT, dH)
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
	Fn23109(m, l0+164, l0+312, dI, l4)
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
	i1 = Fn26543(m, b-i0, bz)
	a = m.M
	i2 = b - i1
	dL = l0 + 72
	Fn26735(m, l1, i1, i2, dL)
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
	qx = Fn26544(m, b+i0, i4)
	a = m.M
	i5 = qx - b
	dM = l0 + 104
	Fn26735(m, l1, b, i5, dM)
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
	ja = Fn26543(m, b-i9, bB)
	a = m.M
	jb = b - ja
	dO = l0 + 72
	Fn26735(m, l1, ja, jb, dO)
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
	qC = Fn26544(m, b+i9, jd)
	a = m.M
	je = qC - b
	dP = l0 + 104
	Fn26735(m, l1, b, je, dP)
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
	kL = Fn26543(m, b-kK, bT)
	a = m.M
	kM = b - kL
	eo = l0 + 72
	Fn26735(m, l1, kL, kM, eo)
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
	rK = Fn26544(m, b+kK, kO)
	a = m.M
	kP = rK - b
	ep = l0 + 104
	Fn26735(m, l1, b, kP, ep)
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
	q0 = Fn26711(m, g+4, ea, 2147483647, eb, eb, eb)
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
	q2 = Fn26711(m, g+4, bQ, kk, bQ, bQ, bQ)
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
	aF = Fn25472(m, kQ<<2)
	a = m.M
	rM = m.ExcPending
	if rM != 0 {
		goto a
	}
	Fn25474(m, 0)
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
	d = Fn25472(m, 108)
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 23945500
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = sc
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = eC
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 24309316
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
	lD = Fn26543(m, b-lC, b4)
	a = m.M
	lE = b - lD
	eF = l0 + 72
	Fn26735(m, l1, lD, lE, eF)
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
	sR = Fn26544(m, b+lC, lG)
	a = m.M
	lH = sR - b
	eG = l0 + 104
	Fn26735(m, l1, b, lH, eG)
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
	Fn25474(m, b7)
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
	kS = Fn26543(m, b-kR, bV)
	a = m.M
	kT = b - kS
	eq = l0 + 72
	Fn26735(m, l1, kS, kT, eq)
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
	rQ = Fn26544(m, b+kR, kV)
	a = m.M
	kW = rQ - b
	er = l0 + 104
	Fn26735(m, l1, b, kW, er)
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
	k8 = Fn26543(m, b-k7, bZ)
	a = m.M
	k9 = b - k8
	ey = l0 + 72
	Fn26735(m, l1, k8, k9, ey)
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
	r6 = Fn26544(m, b+k7, lb)
	a = m.M
	lc = r6 - b
	ez = l0 + 104
	Fn26735(m, l1, b, lc, ez)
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
	sj = Fn26720(m, b3, A)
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
	B = Fn25472(m, 84)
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
	lp = Fn25472(m, 92)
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
	sp = Fn25206(m, lp, b3, lq, sn, lq, so)
	a = m.M
	sq = m.ExcPending
	if sq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = sp
	goto ih
ii:
	lt = Fn25472(m, 92)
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
	su = Fn25206(m, lt, b3, lu, lu+ss, 0, st)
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
	lz = Fn25472(m, 92)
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
	sE = Fn25206(m, lz, b3, sA+sB, lB, 0, sD)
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
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 23945708
	*(*int32)(unsafe.Add(a, uint32(B))) = 23945660
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 24309316
	sJ = Fn26720(m, B+8, bP)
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
	Fn25184(m, sN+4, d, l4)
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
	Fn27075(m, I, eM, 0, l4)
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
	eL = Fn26707(m, lK, c+12)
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
	Fn27072(m, I, eM, l4)
	a = m.M
	tb = m.ExcPending
	if tb != 0 {
		goto a
	}
	goto is
a7:
	Fn27071(m, r, eN, l4)
	a = m.M
	tf = m.ExcPending
	if tf != 0 {
		goto a
	}
	goto a8
a9:
	ti = Fn25188(m, lM)
	a = m.M
	tj = m.ExcPending
	if tj != 0 {
		goto a
	}
	Fn24939(m, ti)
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
	lN = Fn25472(m, eT<<2)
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
	Fn26453(m, tw)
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
	eZ = Fn25472(m, 64)
	a = m.M
	tF = m.ExcPending
	if tF != 0 {
		goto a
	}
	if eZ != 0 {
		goto iF
	}
iG:
	Fn26445(m, tD, eZ, lZ, l4)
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
	tG = Fn26707(m, eZ, tE)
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
	Fn25185(m, e2+4, s - -64, l4)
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
func Fn25373(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 24309316
	b = Fn27063(m, d+4, l2)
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
	Fn27068(m, b)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 17206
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
	P = Fn25161(m, l0, c+4, l1, c, e)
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
	bZ = Fn25774(m, t+u<<1, aA-u)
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
	b8 = Fn26607(m, P)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	Fn24939(m, b8)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
e:
	w = Fn25157(m, l0, c+4, l1, c+8)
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
	ac = Fn25161(m, l0, c+4, l1, c, e)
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
	cz = Fn25774(m, A+B<<1, aY-B)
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
	cD = Fn26607(m, ac)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	Fn24939(m, cD)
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
	cI = Fn25774(m, D+a6<<1, a7-a6)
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
	f = Fn27063(m, i+72, l2)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cU {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 17207
	cV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 < cV {
		goto ab
	}
ac:
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if c4 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 23945296
	bi = 8
	h = i + bi
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(bi)
	*(*int32)(unsafe.Add(a, uint32(h))) = 24309316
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
	bj = Fn25375(m, h, 0)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = Fn26714(m, h)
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
	Fn27072(m, f, bj, l2)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
c:
	de = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 17206
	Fn27068(m, b)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < dg {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 17207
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
	Fn27072(m, b, bt, l2)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(l2)))
	if do <= 0 {
		goto ah
	}
	Fn27068(m, b)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = de
	dq = Fn27067(m, f)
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
	bG = Fn25472(m, 88)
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
	*(*int32)(unsafe.Add(a, uint32(l))) = 24309316
	r = Fn25360(m, bG, l, 0)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	dD = Fn26714(m, l)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(r)+84)) = bH
	*(*int32)(unsafe.Add(a, uint32(r)+76)) = bH
	*(*int32)(unsafe.Add(a, uint32(r))) = 23945344
	Fn25167(m, r, b, l2)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	m.G0 = l - -64
	g = r
am:
	K = g + 4
	dJ = Fn26720(m, K, d+28)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	bJ = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+94)) = uint16(bJ)
	dL = Fn26695(m, K, d+94, bJ, 1)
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
	dZ = Fn27067(m, b)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	d1 = Fn26714(m, d+28)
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
	Fn27068(m, b)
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
	Fn27075(m, b, w, 0, c+8)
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
	ch = Fn25774(m, x+y<<1, aK-y)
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
	Fn27072(m, b, w, c+8)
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
	cq = Fn26753(m, e, o+4, aR, aT)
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
	ct = Fn26695(m, e, c+14, 0, 1)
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
	cM = Fn26607(m, ba)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	Fn24939(m, cM)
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
	cP = Fn26607(m, bd)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	Fn24939(m, cP)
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
	bg = Fn25156(m, q)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if bg == 0 {
		goto ba
	}
	Fn27072(m, f, bg, l2)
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
	dW = Fn26607(m, E)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	Fn24939(m, dW)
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
func Fn25375(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn26561(m, 25707988)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[87]))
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
	at = 24309316
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = at
	*(*uint16)(unsafe.Add(a, uint32(e)+84)) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = at
	*(*uint16)(unsafe.Add(a, uint32(e)+20)) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = at
	Fn25163(m, l0, e+144, e+80, e+16, e+15)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	a8 = Fn25283(m, a7, e+144, e+80, e+16)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = Fn26714(m, e+16)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = Fn26714(m, e+80)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = Fn26714(m, e+144)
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
	du = *(*int32)(unsafe.Add(a, _consts[88]))
	Fn27846(m, du)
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
	eQ = Fn25277(m, bS)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	Fn24939(m, eQ)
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
	dg = Fn25376(m, b+388)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg == 0 {
		y = ar
		goto v
	}
	di = *(*int32)(unsafe.Add(a, _consts[87]))
	a7 = di
	goto s
t:
	ds = Fn25284(m, l0, a8, b+384, b+388)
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
	gs = Fn26720(m, ap, l1)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	dd = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(dd)
	gu = Fn26695(m, ap, b+4, dd, 1)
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
	g = Fn25263(m, b+4, b+388)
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
	Fn26561(m, 25707988)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, _consts[87]))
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
	aw = 24309316
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = aw
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(av)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aw
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(av)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aw
	Fn25163(m, l0, c+144, c+80, c+16, c+15)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	f = Fn25283(m, bf, c+144, c+80, c+16)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = Fn26714(m, c+16)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	dN = Fn26714(m, c+80)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	dP = Fn26714(m, c+144)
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
	eE = *(*int32)(unsafe.Add(a, _consts[88]))
	Fn27846(m, eE)
	a = m.M
	Fn25264(m, g)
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
	eK = Fn25277(m, bR)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	Fn24939(m, eK)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	p = aD
	goto b
K:
	dz = *(*int32)(unsafe.Add(a, uint32(bb)+140))
	Fn25265(m, g, bb+68, dz, b+392, bc)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto L
M:
	dB = Fn25277(m, bd)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	Fn24939(m, dB)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto N
O:
	dF = Fn25376(m, b+388)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	if dF == 0 {
		C = au
		goto S
	}
	dH = *(*int32)(unsafe.Add(a, _consts[87]))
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
	az = Fn25472(m, 24)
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
	el = Fn26753(m, bB, B, bD, bF)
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
	eC = Fn25284(m, l0, f, b+384, N)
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
	d9 = Fn26720(m, f+4, bv)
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 23946812
	o = c + 144
	bh = 8
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(bh)
	*(*int32)(unsafe.Add(a, uint32(o))) = 24309316
	ax = *(*int32)(unsafe.Add(a, uint32(c+bh)))
	if ax == bg {
		goto am
	}
	P = Fn26959(m, ax)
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
	dV = Fn26722(m, f+4, o)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	dX = Fn26714(m, o)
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
	ee = Fn27063(m, az, N)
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
	Fn27071(m, et, S, N)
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
	ew = Fn25188(m, S)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	Fn24939(m, ew)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
m:
	ez = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+144)) = uint16(ez)
	eA = Fn26695(m, bB, c+144, 0, 1)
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
	*(*int32)(unsafe.Add(a, uint32(l))) = 24309316
	e5 = 65535
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(e5)
	e6 = Fn26695(m, l, h+8, 0, 1)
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
	b4 = Fn26957(m, aH+aI<<1, b2, V+U<<(uint(b3)%32), D)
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
	ci = Fn26957(m, aL+aM<<1, cg, aa+Z<<(uint(ch)%32), F)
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
	n = Fn27066(m, h+72, 15819, 0, k)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	fl = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(fl)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 24309316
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
	c9 = Fn25472(m, 88)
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
	K = Fn25360(m, c9, d+4, db)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(K)+84)) = e2
	*(*int32)(unsafe.Add(a, uint32(K)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = 23945344
	Fn25167(m, K, n, k)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	a4 = K
o:
	gc = Fn26714(m, h+8)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	ge = Fn27067(m, n)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	gg = Fn26714(m, l)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	x = a4
	goto d
E:
	bT = Fn25373(m, d+68, 0, k)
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
	eY = Fn26611(m, bU)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	Fn25363(m, bT, eY)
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
	fs = Fn26751(m, h+8, cv, cx, i, 0, aT)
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
	fu = Fn26711(m, i, ai, cy, ai, ai, ai)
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
	fx = Fn25373(m, h+8, 0, k)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	Fn27072(m, n, fx, k)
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
	Fn27072(m, n, cK, k)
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
	fN = Fn25373(m, i, 0, k)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	Fn27072(m, n, fN, k)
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
	Fn27072(m, n, c6, k)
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
	gi = Fn26714(m, h+8)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	gk = Fn27067(m, n)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	gm = Fn26714(m, l)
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
	f8 = Fn26611(m, da)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	db = f8
	goto bK
H:
	gp = Fn25277(m, dc)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	Fn24939(m, gp)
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
