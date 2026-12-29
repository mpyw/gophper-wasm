//go:build !arm64 && !amd64

package p28

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p27"
	"unsafe"
)

func Fn4822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, gE, b, gF, gG, gH, gI, cO, A, gJ, gK, bS, gL, d, gM, aE int32
	var gN, bT, gO, gP, gQ, a0, gR, a1, gS, gT, gU, gV, cP, gW, gX, gY int32
	var gZ, g0, g1, g2, bU, ad, g3, g4, g5, g6, g7, g8, g9, j, a2, ha int32
	var hb, hc, hd, he, cQ, cR, cS, hf, hg, cT, hh, C, aF, a3, cU, cV int32
	var cW, cX, cY, cZ, aG, hi, ao, c0, c1, a4, a5, hj, c2, hk, hl, N int32
	var a6, a7, c3, aH, hm, hn, ho, hp, hq, ap, hr, aq, c4, c5, a8, bV int32
	var hs, ht, hu, hv, hw, aI, hx, hy, hz, c6, c7, hA, hB, hC, hD, hE int32
	var hF, hG, hH, hI, ae, hJ, hK, hL, hM, hN, hO, hP, k, a9, hQ, hR int32
	var hS, af, hT, hU, hV, hW, hX, hY, hZ, h0, c8, c9, h1, h2, w, h3 int32
	var da, ba, db, h4, h5, bW, bX, h6, dc, bY, dd, bb, bc, h7, de, h8 int32
	var h9, df, bZ, dg, b0, b1, b2, ia, ib, ic, id, ie, ig, l, bd, ih int32
	var ii, ij, ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, n int32
	var be, ix, iy, iz, f, b3, iA, b4, iB, iC, iD, b5, dh, iE, aJ, ar int32
	var di, dj, iF, dk, iG, iH, iI, iJ, iK, dl, dm, iL, iM, iN, bf, dn int32
	var iO, do, iP, dp, I, iQ, i, iR, iS, dq, ag, iT, iU, dr, iV, iW int32
	var ds, iX, dt, iY, iZ, i0, i1, i2, du, i3, dv, i4, i5, i6, i7, i8 int32
	var b6, i9, ja, jb, x, jc, jd, je, jf, jg, jh, ji, bg, jj, dw, jk int32
	var jl, dx, jm, jn, dy, jo, jp, jq, jr, js, jt, dz, ju, jv, jw, jx int32
	var dA, jy, dB, jz, dC, jA, jB, jC, jD, O, jE, jF, jG, dD, jH, jI int32
	var jJ, jK, jL, jM, dE, jN, dF, jO, bh, jP, dG, jQ, dH, jR, jS, jT int32
	var jU, dI, dJ, jV, jW, dK, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6 int32
	var j7, j8, j9, ka, dL, kb, kc, kd, ke, kf, kg, kh, dM, dN, ki, kj int32
	var kk, kl, km, kn, ko, kp, kq, kr, ks, kt, dO, ku, kv, kw, dP, kx int32
	var ky, kz, dQ, kA, kB, kC, dR, dS, kD, kE, kF, kG, kH, kI, kJ, kK int32
	var dT, kL, kM, kN, kO, kP, kQ, kR, kS, kT, b7, kU, kV, kW, kX, kY int32
	var kZ, k0, k1, dU, k2, k3, k4, k5, k6, k7, k8, B, k9, c, dV, la int32
	var aK, lb, lc, ld, dW, b8, le, lf, lg, lh, bi, li, lj, lk, ll, dX int32
	var lm, ln, lo, lp, lq, lr, ls, lt, ah, lu, lv, lw, lx, ly, lz, lA int32
	var b9, lB, lC, lD, lE, aL, bj, dY, dZ, d0, d1, d2, d3, aM, lF, as int32
	var d4, d5, bk, bl, lG, d6, lH, lI, P, bm, bn, d7, aN, lJ, lK, lL int32
	var lM, lN, at, lO, au, d8, d9, bo, ca, lP, lQ, lR, lS, lT, aO, lU int32
	var lV, lW, ea, eb, lX, lY, lZ, l4, l5, l6, l7, l8, l9, ai, ma, mb int32
	var mc, md, me, mf, mg, cb, mh, mi, av, mj, mk, ml, mm, mn, mo, mp int32
	var mq, ec, ed, mr, ms, ee, y, mt, ef, bp, eg, mu, mv, cc, cd, mw int32
	var eh, ce, ei, bq, br, mx, ej, my, mz, ek, cf, el, cg, ch, ci, mA int32
	var mB, mC, mD, mE, mF, cj, mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP int32
	var mQ, mR, mS, mT, mU, ck, mV, mW, cl, mX, cm, mY, mZ, m0, cn, em int32
	var m1, D, J, u, m2, m3, m4, en, m5, m6, m7, bs, m8, m9, eo, co int32
	var ep, na, nb, nc, eq, nd, ne, K, nf, er, ng, cp, nh, ni, nj, nk int32
	var nl, nm, p, bt, nn, no, es, np, nq, nr, ns, nt, nu, nv, nw, nx int32
	var ny, et, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM int32
	var z, nN, nO, nP, nQ, nR, nS, bu, nT, nU, nV, nW, nX, eu, nY, nZ int32
	var n0, n1, n2, ev, n3, n4, n5, n6, ew, n7, n8, n9, oa, ob, oc, Q int32
	var od, oe, of, ex, og, oh, oi, oj, ey, ok, ol, om, on, oo, op, ez int32
	var oq, or, os, ot, ou, ov, eA, ow, ox, oy, eB, oz, oA, oB, oC, oD int32
	var cq, oE, oF, oG, oH, eC, bv, oI, oJ, oK, oL, eD, oM, oN, oO, oP int32
	var oQ, bw, oR, oS, oT, eE, eF, oU, oV, oW, oX, oY, oZ, o0, o1, eG int32
	var o2, o3, o4, o5, o6, o7, o8, o9, pa, eH, pb, cr, pc, pd, pe, pf int32
	var pg, ph, pi, pj, pk, pl, pm, pn, eI, po, pp, pq, pr, ps, pt, h int32
	var pu, cs, eJ, pv, pw, px, ct, eK, py, o, s, e, pz, pA, pB, pC int32
	var pD, aP, bx, eL, eM, eN, eO, eP, eQ, aQ, pE, aw, eR, eS, by, bz int32
	var pF, eT, pG, pH, R, bA, bB, eU, aR, pI, pJ, pK, pL, pM, ax, pN int32
	var ay, eV, eW, bC, cu, pO, pP, pQ, pR, pS, pT, pU, pV, pW, eX, eY int32
	var pX, pY, pZ, p0, p1, p2, p3, p4, p5, p6, p7, eZ, p8, e0, e1, az int32
	var p9, e2, e3, qa, qb, e4, qc, qd, qe, qf, aS, qg, qh, qi, qj, qk int32
	var e5, ql, qm, qn, qo, e6, qp, qq, qr, qs, cv, bD, qt, qu, e7, qv int32
	var e8, qw, qx, qy, qz, qA, qB, qC, e9, fa, qD, fb, bE, L, bF, aA int32
	var aB, fc, S, bG, bH, qE, v, fd, qF, qG, qH, qI, qJ, T, U, fe int32
	var qK, qL, qM, cw, qN, qO, qP, qQ, qR, qS, qT, qU, ff, cx, qV, fg int32
	var fh, fi, qW, fj, fk, cy, aT, aU, cz, aV, cA, qX, qY, qZ, fl, q0 int32
	var q1, q2, g, cB, q3, q4, q5, q6, q7, q8, q9, ra, rb, fm, rc, rd int32
	var re, rf, rg, rh, ri, rj, rk, rl, rm, fn, fo, fp, fq, aj, rn, ro int32
	var rp, rq, rr, rs, rt, ru, fr, fs, rv, rw, cC, rx, ry, rz, rA, rB int32
	var rC, bI, rD, rE, rF, ft, rG, rH, rI, fu, rJ, rK, rL, rM, rN, rO int32
	var rP, fv, fw, rQ, rR, rS, rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2 int32
	var fx, r3, r4, r5, V, W, X, Y, Z, aa, ab, fy, fz, fA, q, fB int32
	var fC, fD, fE, fF, fG, bJ, r6, fH, cD, fI, r7, fJ, cE, fK, fL, r8 int32
	var r9, sa, sb, fM, sc, sd, se, sf, sg, sh, si, sj, sk, fN, sl, fO int32
	var sm, sn, bK, cF, so, sp, aW, sq, sr, fP, ss, st, su, sv, sw, sx int32
	var sy, sz, fQ, aX, sA, sB, fR, sC, fS, sD, bL, fT, sE, E, fU, sF int32
	var sG, sH, sI, fV, fW, sJ, sK, sL, sM, sN, sO, sP, sQ, sR, sS, fX int32
	var fY, sT, fZ, sU, sV, sW, sX, sY, sZ, aY, s0, s1, s2, s3, s4, bM int32
	var s5, s6, s7, s8, s9, f0, ta, tb, tc, td, te, tf, tg, th, f1, ti int32
	var tj, f2, f3, tk, tl, tm, tn, to, tp, tq, tr, ts, f4, tt, bN, aC int32
	var f5, tu, r, tv, cG, tw, tx, ty, f6, tz, f7, tA, tB, tC, tD, tE int32
	var tF, tG, tH, f8, tI, tJ, tK, tL, tM, tN, tO, tP, f9, tQ, tR, ga int32
	var gb, tS, tT, tU, tV, tW, tX, tY, tZ, gc, t0, t1, t2, t3, t4, gd int32
	var ge, t5, t6, cH, t7, t8, t9, ua, bO, gf, gg, ub, uc, gh, ud, ue int32
	var gi, uf, ac, ug, uh, ui, uj, uk, ul, um, un, uo, up, uq, ur, us int32
	var ut, uu, uv, uw, ux, uy, gj, uz, uA, uB, uC, uD, uE, gk, uF, uG int32
	var gl, uH, uI, uJ, uK, uL, uM, gm, uN, uO, uP, uQ, gn, bP, uR, uS int32
	var uT, uU, gp, uV, uW, uX, uY, uZ, bQ, u0, u1, u2, u3, u4, u5, u6 int32
	var u7, u8, u9, va, vb, vc, vd, ve, vf, vg, vh, cI, vi, vj, vk, vl int32
	var vm, vn, vo, vp, vq, vr, vs, vt, vu, vv, vw, vx, vy, bR, gq, vz int32
	var vA, vB, vC, vD, vE, cJ, vF, vG, vH, vI, gr, vJ, vK, F, vL, vM int32
	var gs, aZ, cK, gt, gu, vN, vO, cL, vP, gv, gw, aD, vQ, cM, vR, gx int32
	var vS, cN, vT, gy, gz, t int32
	var gA, vU, vV, vW, vX, ak, vY, vZ, al, v0, v1, am, an, gB, v2, v3 int64
	var gC, v4, v5, v6, v7, v8, v9, wa, wb, wc, wd, G, we, wf, gD, wg int64
	var wh int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gH, gN, gP, gY, g1, hb, hd, ht, hF, hH, hR, hY, h1, h4, ij, in
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ip, iy, iB, iI, iV, iY, i1, i4, i7, ja, jf, jo, jA, jC, jH, jJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jR, jX, j5, j8, kg, km, ks, kv, ky, kE, kI, kL, kP, kS, kU, kX
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = k0, k2, k4, k7, lb, lf, lp, lr, lB, lD, lQ, l6, l8, mh, mo, mr
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mu, mH, mL, mN, mV, mY, m5, nd, nr, nv, nx, nB, nD, nH, nJ, nP
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = n9, ob, og, om, oo, or, ou, ox, oA, oE, oK, oU, oW, oZ, o3, o5
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = o9, pg, pi, pm, po, pq, ps, pv, pC, pO, pQ, pT, p1, p3, p6, qc
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = qg, qi, ql, qn, qt, qF, q6, q8, rc, rf, ro, rq, rv, rB, rE, rQ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = rS, rV, rZ, se, sg, sj, st, sv, sy, sO, sQ, sV, sX, s0, tc, te
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ti, tm, to, tx, tC, tE, tI, tK, tM, tQ, tU, tW, t0, t9, ub, ud
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ui, um, uo, ur, uv, uB, uD, uF, uH, uJ, uN, uT, u4, u9, vb, vf
	_, _, _, _, _, _, _, _, _ = vm, vo, vs, vu, vw, vD, vF, vJ, vL
	H = 0
	gE = m.G0
	b = gE - 480
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 0
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+229)))
	if gF&1 != 0 {
		goto ay
	}
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = cO
	A = -1
	if l1 == cO {
		goto az
	}
aA:
	Fn11323(m, l0+80)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+228)))
	if bS&32 != 0 {
		goto aB
	}
	if bS&64 != 0 {
		goto aC
	}
	pu = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if pu != 0 {
		t = A
		goto c
	}
	if bS&8 != 0 {
		goto D
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if cs == 0 {
		goto D
	}
	eJ = 0
	pv = Fn9253(m, cs, eJ, eJ)
	a = m.M
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	o = cs
	s = H
aD:
	e = Fn9188(m, 0)
	a = m.M
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	if e == 0 {
		goto aE
	}
	if l1 != 0 {
		goto aF
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if eZ == 0 {
		goto E
	}
	if o == 0 {
		goto E
	}
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+228)))
	if p8&8 == 0 {
		goto aG
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+336))) = 22783968
	*(*int32)(unsafe.Add(a, uint32(b+332))) = 22782000
	e0 = 6661
	*(*int32)(unsafe.Add(a, uint32(b+328))) = e0
	*(*int32)(unsafe.Add(a, uint32(b+324))) = 22781984
	e1 = 8629909
	*(*int32)(unsafe.Add(a, uint32(b+320))) = e1
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 22781232
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 22779248
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = e1
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 22779232
	az = Fn11854(m, e0, 8558462, b+304)
	a = m.M
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e2
	e3 = Fn9245(m, e, az+16, e2)
	a = m.M
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = e3
	qb = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e3 != qb {
		aS = az
		goto F
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if e4&64 != 0 {
		goto m
	}
	if e4&128 == 0 {
		goto aH
	}
	Fn28045(m, az)
	a = m.M
m:
	qr = *(*int32)(unsafe.Add(a, uint32(e)+104))
	Fn11325(m, l0+36, 3683)
	a = m.M
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 0
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if cv != 0 {
		goto aI
	}
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+208)))
	if qx == 0 {
		goto G
	}
	qy = Fn8040(m)
	a = m.M
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = qy
	Fn8035(m, b+392, l0+200, b+404)
	a = m.M
	qA = m.ExcPending
	if qA != 0 {
		goto a
	}
	qB = *(*int32)(unsafe.Add(a, uint32(b)+404))
	Fn8042(m, qB)
	a = m.M
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
G:
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if e9 == 0 {
		goto aJ
	}
	qD = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	fb = 1
	bE = qD
	L = H
	bF = H
	aA = fb
	aB = fb
	fc = e9 * 24
	S = H
	bG = H
	bH = H
aK:
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(bE+8))))
	if qE == 0 {
		V = L
		W = bF
		X = aA
		Y = aB
		Z = S
		aa = bG
		ab = bH
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(bE)))
	fd = *(*int32)(unsafe.Add(a, uint32(v)+68))
	if fd != 0 {
		goto aL
	}
aM:
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(v)+106)))
	if qH&20 != 0 {
		V = L
		W = bF
		X = aA
		Y = aB
		Z = S
		aa = bG
		ab = bH
		goto g
	}
	qI = *(*int32)(unsafe.Add(a, uint32(v)+76))
	if qI == 0 {
		T = aA
		U = aB
		goto q
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(v)+72))
	switch qJ {
	case 0:
		goto aN
	case 1:
		goto aO
	default:
		T = aA
		U = aB
	}
q:
	fe = *(*int32)(unsafe.Add(a, uint32(v)+48))
	qK = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	Fn4892(m, l0, fe+16, qK)
	a = m.M
	qL = m.ExcPending
	if qL != 0 {
		goto a
	}
	qM = int32(*(*uint8)(unsafe.Add(a, uint32(v)+106)))
	cw = *(*int32)(unsafe.Add(a, uint32(v)+40))
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(v)+32)))
	if qN != 0 {
		goto aP
	}
	cx = cw
aQ:
	qV = *(*int32)(unsafe.Add(a, uint32(v)+48))
	fg = *(*int32)(unsafe.Add(a, uint32(qV)+12))
	if cx != 0 {
		fh = fg
		fi = cx
		goto H
	}
	fj = fg
	fk = 0
aR:
	cy = 1
	aT = bG + cy
	aU = int32(uint32(qM&8)>>3) | bH
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(v)+106)))
	aV = fj + bF + fk + int32(uint32(cz)>>3)&cy + 28
	cA = 0
	if base.B2i32(cz&8 == cA)&(base.B2i32(o == cA)|int32(uint32(cz&2)>>(uint(cy)%32))) == cA {
		goto aS
	}
	qY = Fn4876(m, v, 0)
	a = m.M
	qZ = m.ExcPending
	if qZ != 0 {
		goto a
	}
	if qY != 0 {
		g = v
		goto I
	}
	fl = Fn4894(m, l0, v, l3)
	a = m.M
	q0 = m.ExcPending
	if q0 != 0 {
		goto a
	}
	if fl != 0 {
		g = fl
		goto I
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn9443(m, q1)
	a = m.M
	q2 = m.ExcPending
	if q2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	V = L
	W = aV
	X = T
	Y = U
	Z = S
	aa = aT
	ab = aU
g:
	fy = 24
	fz = fc - fy
	if fz != 0 {
		bE = bE + fy
		L = V
		bF = W
		aA = X
		aB = Y
		fc = fz
		S = Z
		bG = aa
		bH = ab
		goto aK
	}
	if ab&1 != 0 {
		goto aT
	}
	fA = 0
aU:
	q = V
	fB = X
	fC = Y
	fD = aa
	fE = fA
	fF = W + 18
	fG = Z | 65536
aV:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+228)))
	if r6&1 != 0 {
		goto aW
	}
	cD = bJ
aX:
	fI = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if fI != 0 {
		goto aY
	}
	fJ = 0
aZ:
	cE = fJ + (cD + fF)
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = cE
	switch cE&255 - 10 {
	case 0, 3:
		goto a0
	default:
		fL = 0
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+462)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+458)) = fG
	*(*uint8)(unsafe.Add(a, uint32(b)+457)) = uint8(fE)
	r8 = 17
	*(*uint8)(unsafe.Add(a, uint32(b)+456)) = uint8(r8)
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = fD
	r9 = Fn9245(m, e, b+448, 18)
	a = m.M
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	if r9 == 18 {
		goto a2
	}
a3:
	if s != 0 {
		goto a4
	}
a5:
	sg = Fn9235(m, e, 3)
	a = m.M
	sh = m.ExcPending
	if sh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bJ
	si = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = si + 16
	sj = Fn11852(m, l3, 0, 9276607, b+192)
	a = m.M
	sk = m.ExcPending
	if sk != 0 {
		goto a
	}
	if q != 0 {
		F = q
		goto e
	}
f:
	gs = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if gs == 0 {
		t = A
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cK = 24
	gt = gs * cK
	gu = gt - cK
	vN = base.I32_div_u_s(gu, cK)
	if vN&1 == 0 {
		goto a6
	}
	gw = aZ
a7:
	if uint32(gu) < 24 {
		t = A
		goto c
	}
	aD = gw
a8:
	vQ = int32(*(*uint8)(unsafe.Add(a, uint32(aD+8))))
	if vQ == 0 {
		goto J
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aD)))
	vR = *(*int32)(unsafe.Add(a, uint32(cM)+68))
	if vR == 0 {
		goto J
	}
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(cM)+60)) = gx
	*(*int32)(unsafe.Add(a, uint32(cM)+68)) = gx
J:
	vS = int32(*(*uint8)(unsafe.Add(a, uint32(aD+32))))
	if vS == 0 {
		goto K
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aD+24)))
	vT = *(*int32)(unsafe.Add(a, uint32(cN)+68))
	if vT == 0 {
		goto K
	}
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(cN)+60)) = gy
	*(*int32)(unsafe.Add(a, uint32(cN)+68)) = gy
K:
	gz = aD + 48
	if gz != gt+aZ {
		aD = gz
		goto a8
	}
	t = A
c:
	m.G0 = b + 480
	return t
e:
	vL = Fn9235(m, F, 3)
	a = m.M
	vM = m.ExcPending
	if vM != 0 {
		goto a
	}
	goto f
r:
	vF = Fn9235(m, e, 3)
	a = m.M
	vG = m.ExcPending
	if vG != 0 {
		goto a
	}
	vH = *(*int32)(unsafe.Add(a, uint32(g)+48))
	vI = *(*int32)(unsafe.Add(a, uint32(l0)))
	gr = 16
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = vI + gr
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = vH + gr
	vJ = Fn11852(m, l3, 0, cJ, b+240)
	a = m.M
	vK = m.ExcPending
	if vK != 0 {
		goto a
	}
	F = bI
	goto e
n:
	t = -1
	goto c
ay:
	gG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gG + 16
	gH = Fn11852(m, l3, 0, 9279703, b+352)
	a = m.M
	gI = m.ExcPending
	if gI == 0 {
		goto n
	}
a:
	return 0
az:
	gJ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if gJ == 0 {
		t = A
		goto c
	}
	goto aA
aB:
	gL = m.G0
	d = gL - 256
	m.G0 = d
	gM = m.G0
	aE = gM - 16
	m.G0 = aE
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 0
	gA = 1000000000
	gN = Fn27780(m, 0, gA, aE+8)
	a = m.M
	vU = *(*int64)(unsafe.Add(a, uint32(aE)+8))
	vV = base.I64_div_u_s(vU, gA)
	m.G0 = aE + 16
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+228)))
	if bT&256 != 0 {
		goto a9
	}
	if bT&128 != 0 {
		goto ba
	}
	a0 = base.I32_wrap_i64(vV)
	if bT&1 != 0 {
		goto L
	}
	gR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if gR == 0 {
		goto L
	}
	a1 = Fn9188(m, 0)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	if a1 == 0 {
		goto bb
	}
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gW = Fn9245(m, a1, gV, cP)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	if gW != cP {
		goto bc
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = Fn9465(m)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 64424509440
	*(*int64)(unsafe.Add(a, uint32(ad))) = 94489280513
	g4 = 0
	*(*uint8)(unsafe.Add(a, uint32(ad)+31)) = uint8(g4)
	vW = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(ad)+16)) = vW
	vX = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(ad)+23)) = vX
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if g5&128 != 0 {
		goto bd
	}
	g8 = Fn9472(m)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	j = g8
be:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = ak
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = 1881195675648
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(j))) = bU
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = ak
	*(*int64)(unsafe.Add(a, uint32(j)+36)) = ak
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = a2
	*(*int64)(unsafe.Add(a, uint32(j)+52)) = ak
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = ad
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = a2
	*(*int64)(unsafe.Add(a, uint32(j)+76)) = ak
	*(*int64)(unsafe.Add(a, uint32(j)+68)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = a1
	*(*int32)(unsafe.Add(a, uint32(j)+84)) = a2
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = l0
	*(*int64)(unsafe.Add(a, uint32(j)+98)) = ak
	*(*int64)(unsafe.Add(a, uint32(j)+92)) = ak
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = a2
	ha = 130
	*(*uint16)(unsafe.Add(a, uint32(j)+106)) = uint16(ha)
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = j
	hb = Fn11293(m, l0+36, ad, d+232)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	cQ = bU
bf:
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cR != 0 {
		goto bg
	}
	C = l0
bh:
	if l1 == 0 {
		goto M
	}
	if l2 != 0 {
		goto M
	}
	aF = l1 + 16
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cU = 18
	if uint32(a3) < uint32(cU) {
		goto h
	}
	cV = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+uint32(_consts[4]))))
	cX = base.I32_extend8_s(cW)
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+uint32(_consts[5]))))
	cZ = base.I32_extend8_s(cY)
	aG = Fn28008(m, aF, cZ, a3)
	a = m.M
	if cY != cW {
		goto bi
	}
	ao = 0
bj:
	if uint32(aG) < uint32(ao) {
		goto bk
	}
	c0 = ao
bl:
	if aG != 0 {
		goto bm
	}
	c1 = ao
bn:
	if ao != 0 {
		goto bo
	}
	a4 = aG
bp:
	if a4 == 0 {
		goto h
	}
	a5 = aF + a3 - cU
	if uint32(a5) < uint32(a4) {
		goto h
	}
	hj = 22786481
	c2 = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[5]))))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[4]))))
	N = a4
	a6 = ao
	a7 = aG
bq:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(N+17))))
	if base.B2i32(c3 != hk)&base.B2i32(c3 != hl) != 0 {
		goto N
	}
	aH = 1
br:
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[3]))))
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(hm)+uint32(_consts[5]))))
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(aH+N))))
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(ho)+uint32(_consts[5]))))
	if hn != hp {
		goto N
	}
	if uint32(aH+22786465) < uint32(hj) {
		aH = aH + 1
		goto br
	}
	bV = N
bs:
	if bV == 0 {
		goto bt
	}
	hv = int32(*(*uint16)(unsafe.Add(a, _consts[7])))
	*(*uint16)(unsafe.Add(a, uint32(d)+228)) = uint16(hv)
	hw = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = hw
	aI = Fn9188(m, 0)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	if aI == 0 {
		goto bu
	}
	c6 = bV - aF
	c7 = c6 + 18
	hA = Fn9245(m, aI, aF, c7)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	if hA == c7 {
		goto bv
	}
bw:
	hE = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = hE + 16
	hF = Fn11852(m, l3, 0, 9277512, d+160)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	hH = Fn9235(m, aI, 3)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
bx:
	B = -1
d:
	m.G0 = d + 256
	t = B
	goto c
a9:
	gO = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = gO + 16
	gP = Fn11852(m, l3, 0, 9279703, d+192)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	B = -1
	goto d
i:
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+180))
	if b3 == 0 {
		goto O
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+228)))
	if iA&8 != 0 {
		goto O
	}
	b4 = 0
	iB = Fn9253(m, b3, b4, b4)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	aJ = b4
	ar = b3
by:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = di
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = d + 220
	dj = Fn9188(m, di)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+200)) = dj
	if dj == 0 {
		goto P
	}
	dk = Fn9188(m, 0)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = dk
	if dk == 0 {
		goto bz
	}
	iK = 257
	*(*uint16)(unsafe.Add(a, uint32(d)+216)) = uint16(iK)
	gB = 0
	*(*int64)(unsafe.Add(a, uint32(d)+236)) = gB
	*(*int64)(unsafe.Add(a, uint32(d)+244)) = gB
	dl = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+252)) = uint16(dl)
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = 101010256
	dm = *(*int32)(unsafe.Add(a, uint32(f)+188))
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+228)))
	if iL&128 == dl {
		goto bA
	}
	if dm == 0 {
		goto bB
	}
Q:
	iM = *(*int32)(unsafe.Add(a, uint32(f)+60))
	bf = iM + 1
bC:
	*(*uint8)(unsafe.Add(a, uint32(d)+240)) = uint8(bf)
	*(*uint8)(unsafe.Add(a, uint32(d)+242)) = uint8(bf)
	dn = int32(uint32(bf) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+243)) = uint8(dn)
	*(*uint8)(unsafe.Add(a, uint32(d)+241)) = uint8(dn)
	Fn11326(m, f+36, 3714, d+200)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	do = f + 200
	Fn4824(m, do)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if dp == 0 {
		goto bD
	}
	dG = dp
bE:
	jQ = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dG
	dH = 16
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = jQ + dH
	jR = Fn11852(m, l3, 4096, 8576779, d+dH)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	jT = *(*int32)(unsafe.Add(a, uint32(d)+220))
	Fn9443(m, jT)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
bF:
	kW = *(*int32)(unsafe.Add(a, uint32(d)+204))
	kX = Fn9235(m, kW, 3)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
s:
	kZ = *(*int32)(unsafe.Add(a, uint32(d)+200))
	k0 = Fn9235(m, kZ, 3)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	dU = -1
	if aJ == 0 {
		B = dU
		goto d
	}
	k2 = Fn9235(m, ar, 3)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	B = dU
	goto d
ba:
	f = l0
	goto i
L:
	hd = Fn11318(m, l0+36, 8433422, 15)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	cQ = H
	goto bf
bb:
	gT = Fn9499(m, 8832312)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = gT
	B = -1
	goto d
bc:
	gY = Fn9235(m, a1, 3)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = g0 + 16
	g1 = Fn11852(m, l3, 0, 9278151, d+176)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	B = -1
	goto d
bd:
	g6 = Fn9441(m, 112)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	j = g6
	goto be
M:
	af = Fn9188(m, 0)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	if af == 0 {
		goto bG
	}
	hW = Fn9245(m, af, 22786400, 60)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	if hW != 60 {
		goto bH
	}
	w = Fn9465(m)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 60129542144
	*(*int64)(unsafe.Add(a, uint32(w))) = 94489280513
	da = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+30)) = uint8(da)
	v0 = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = v0
	v1 = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(w)+22)) = v1
	ba = C + 36
	if l2 == da {
		goto bI
	}
	is = int32(*(*uint8)(unsafe.Add(a, uint32(C)+40)))
	if is&128 != 0 {
		goto bJ
	}
	iv = Fn9472(m)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	n = iv
bK:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(n)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 438
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 60
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(n))) = 60
	*(*int64)(unsafe.Add(a, uint32(n)+28)) = an
	*(*int64)(unsafe.Add(a, uint32(n)+36)) = an
	be = 0
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = be
	*(*int64)(unsafe.Add(a, uint32(n)+52)) = an
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = be
	*(*int64)(unsafe.Add(a, uint32(n)+76)) = an
	*(*int64)(unsafe.Add(a, uint32(n)+68)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = af
	*(*int32)(unsafe.Add(a, uint32(n)+84)) = be
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = l0
	*(*int64)(unsafe.Add(a, uint32(n)+98)) = an
	*(*int64)(unsafe.Add(a, uint32(n)+92)) = an
	*(*int32)(unsafe.Add(a, uint32(n)+108)) = be
	ix = 130
	*(*uint16)(unsafe.Add(a, uint32(n)+106)) = uint16(ix)
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = n
	iy = Fn11293(m, ba, w, d+232)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	f = C
	goto i
bL:
	ae = Fn9465(m)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 60129542144
	*(*int64)(unsafe.Add(a, uint32(ae))) = 94489280513
	hK = 0
	*(*uint8)(unsafe.Add(a, uint32(ae)+30)) = uint8(hK)
	vY = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(ae)+22)) = vY
	vZ = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = vZ
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(C)+40)))
	if hL&128 != 0 {
		goto bM
	}
	hO = Fn9472(m)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	k = hO
bN:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = al
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = 1881195675648
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(k))) = c6 + 23
	*(*int64)(unsafe.Add(a, uint32(k)+28)) = al
	*(*int64)(unsafe.Add(a, uint32(k)+36)) = al
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = a9
	*(*int64)(unsafe.Add(a, uint32(k)+52)) = al
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = ae
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = a9
	*(*int64)(unsafe.Add(a, uint32(k)+76)) = al
	*(*int64)(unsafe.Add(a, uint32(k)+68)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = aI
	*(*int32)(unsafe.Add(a, uint32(k)+84)) = a9
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = l0
	*(*int64)(unsafe.Add(a, uint32(k)+98)) = al
	*(*int64)(unsafe.Add(a, uint32(k)+92)) = al
	*(*int32)(unsafe.Add(a, uint32(k)+108)) = a9
	hQ = 130
	*(*uint16)(unsafe.Add(a, uint32(k)+106)) = uint16(hQ)
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = k
	hR = Fn11293(m, C+36, ae, d+232)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	f = C
	goto i
bg:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)))
	hf = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	hg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cT = Fn4882(m, cS+16, hf, hg, cR, l3)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	if cT == 0 {
		goto bx
	}
	C = cT
	goto bh
bO:
	bV = 0
	goto bs
h:
	goto bO
bi:
	hi = Fn28008(m, aF, cX, a3)
	a = m.M
	ao = hi
	goto bj
bk:
	c0 = aG
	goto bl
bm:
	c1 = c0
	goto bn
bo:
	a4 = c1
	goto bp
N:
	if N == a7 {
		goto bP
	}
	ap = a7
bQ:
	if N == a6 {
		goto bR
	}
	aq = a6
bS:
	if uint32(ap) < uint32(aq) {
		goto bT
	}
	c4 = aq
bU:
	if ap != 0 {
		goto bV
	}
	c5 = aq
bW:
	if aq != 0 {
		goto bX
	}
	a8 = ap
bY:
	if a8 == 0 {
		goto h
	}
	if uint32(a8) <= uint32(a5) {
		N = a8
		a6 = aq
		a7 = ap
		goto bq
	}
	goto h
bP:
	hq = Fn28008(m, a7+1, cZ, a5-N)
	a = m.M
	ap = hq
	goto bQ
bR:
	hr = Fn28008(m, a6+1, cX, a5-N)
	a = m.M
	aq = hr
	goto bS
bT:
	c4 = ap
	goto bU
bV:
	c5 = c4
	goto bW
bX:
	a8 = c5
	goto bY
bt:
	hs = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = hs + 16
	ht = Fn11852(m, l3, 0, 9277573, d+144)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	B = -1
	goto d
bu:
	hy = Fn9499(m, 8832312)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = hy
	B = -1
	goto d
bv:
	hC = Fn9245(m, aI, d+224, 5)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	if hC == 5 {
		goto bL
	}
	goto bw
bM:
	hM = Fn9441(m, 112)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	k = hM
	goto bN
bG:
	hU = Fn9499(m, 8832312)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = hU
	B = -1
	goto d
bH:
	hY = Fn9235(m, af, 3)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if l1 != 0 {
		goto bZ
	}
	c8 = 9292096
b0:
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = c8
	if l1 != 0 {
		goto b1
	}
	c9 = 8792523
b2:
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = c9
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = h0 + 16
	h1 = Fn11852(m, l3, 0, 8928236, d+128)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	B = -1
	goto d
bZ:
	c8 = 9300121
	goto b0
b1:
	c9 = 8787824
	goto b2
bI:
	db = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if db == 0 {
		goto b3
	}
	bW = db
b4:
	bX = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	h6 = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(bX+(h6|bW)<<2)))
	if dc == -1 {
		goto b5
	}
	bY = dc + bX
	dd = *(*int32)(unsafe.Add(a, uint32(bY)+20))
	if dd == w {
		b0 = bY
		goto R
	}
	bb = bY
	bc = dd
b6:
	h7 = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	if h7 != bW {
		goto t
	}
	if bc == 0 {
		goto t
	}
	de = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	h8 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if de != h8 {
		goto t
	}
	h9 = Fn28009(m, bc+16, w+16, de)
	a = m.M
	if h9 == 0 {
		b0 = bb
		goto R
	}
t:
	df = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	if df == -1 {
		goto b7
	}
	bZ = df + bX
	dg = *(*int32)(unsafe.Add(a, uint32(bZ)+20))
	if dg != w {
		bb = bZ
		bc = dg
		goto b6
	}
	b0 = bZ
R:
	b1 = b0
S:
	if b1 == 0 {
		goto b8
	}
	ip = Fn9235(m, af, 3)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	Fn9443(m, w)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	f = C
	goto i
b3:
	h4 = Fn11774(m, w)
	a = m.M
	h5 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bW = h5
	goto b4
b5:
	b1 = 0
	goto S
b7:
	b1 = 0
	goto S
b8:
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = 0
	b2 = Fn11291(m, ba, w, d+232)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	if b2 != 0 {
		goto b9
	}
ca:
	ij = Fn9235(m, af, 3)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	Fn9443(m, w)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	im = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = im + 16
	in = Fn11852(m, l3, 0, 9278592, d+112)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	B = -1
	goto d
b9:
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(C)+40)))
	if ib&128 != 0 {
		goto cb
	}
	ie = Fn9472(m)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	l = ie
cc:
	*(*int32)(unsafe.Add(a, uint32(b2))) = l
	am = 0
	*(*int64)(unsafe.Add(a, uint32(l)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 438
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 60
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(l))) = 60
	*(*int64)(unsafe.Add(a, uint32(l)+28)) = am
	*(*int64)(unsafe.Add(a, uint32(l)+36)) = am
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = bd
	*(*int64)(unsafe.Add(a, uint32(l)+52)) = am
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = bd
	*(*int64)(unsafe.Add(a, uint32(l)+76)) = am
	*(*int64)(unsafe.Add(a, uint32(l)+68)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = af
	*(*int32)(unsafe.Add(a, uint32(l)+84)) = bd
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = l0
	*(*int64)(unsafe.Add(a, uint32(l)+98)) = am
	*(*int64)(unsafe.Add(a, uint32(l)+92)) = am
	*(*int32)(unsafe.Add(a, uint32(l)+108)) = bd
	ih = 130
	*(*uint16)(unsafe.Add(a, uint32(l)+106)) = uint16(ih)
	ii = *(*int32)(unsafe.Add(a, uint32(b2)))
	if ii != 0 {
		f = C
		goto i
	}
	goto ca
cb:
	ic = Fn9441(m, 112)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	l = ic
	goto cc
bJ:
	it = Fn9441(m, 112)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	n = it
	goto bK
O:
	iD = *(*int32)(unsafe.Add(a, uint32(f)))
	b5 = 0
	dh = Fn9269(m, iD+16, 8992232, b5, b5, b5)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	aJ = base.B2i32(dh != 0)
	ar = dh
	goto by
P:
	if aJ != 0 {
		goto cd
	}
ce:
	k6 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k6 + 16
	k7 = Fn11852(m, l3, 4096, 8832188, d)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	B = -1
	goto d
bz:
	iH = *(*int32)(unsafe.Add(a, uint32(d)+200))
	iI = Fn9235(m, iH, 3)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	goto P
bB:
	iN = *(*int32)(unsafe.Add(a, uint32(f)+60))
	bf = iN
	goto bC
bA:
	if dm != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = 3
	goto Q
cf:
	dI = *(*int32)(unsafe.Add(a, uint32(d)+204))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+104))
	jV = *(*int32)(unsafe.Add(a, uint32(d)+200))
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+104))
	*(*int32)(unsafe.Add(a, uint32(d)+248)) = jW
	*(*int32)(unsafe.Add(a, uint32(d)+244)) = dJ
	dK = 0
	jX = Fn9253(m, dI, dK, dK)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(d)+204))
	j0 = *(*int32)(unsafe.Add(a, uint32(d)+200))
	j1 = Fn9258(m, jZ, j0, -1, d+224)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	if j1 == 0 {
		goto cg
	}
ch:
	j4 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = j4 + 16
	j5 = Fn11852(m, l3, 4096, 8395721, d+96)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	goto bF
bD:
	I = d + 200
	iQ = m.G0
	i = iQ - 144
	m.G0 = i
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+228)))
	if iR&128 != 0 {
		goto ci
	}
cj:
	dq = 0
	base.MemoryFill(m, i+24, dq, int32(112))
	ag = Fn9188(m, dq)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	if ag == 0 {
		goto ck
	}
	ds = *(*int32)(unsafe.Add(a, uint32(I)))
	iX = *(*int32)(unsafe.Add(a, uint32(ds)+104))
	dt = 0
	iY = Fn9253(m, ds, dt, dt)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(I)))
	i1 = Fn9258(m, i0, ag, iX, 0)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(I)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(du)+104))
	dv = 0
	i4 = Fn9253(m, du, dv, dv)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	i7 = Fn9258(m, i6, ag, i3, 0)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+216))
	if b6 != 0 {
		goto cl
	}
cm:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 0
	x = Fn4898(m, f, ag, i+20)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	if x == 0 {
		goto cn
	}
	bg = Fn9188(m, 0)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	dw = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+130)) = uint16(dw)
	*(*int32)(unsafe.Add(a, uint32(i)+96)) = dw
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = bg
	if bg == 0 {
		goto co
	}
	jq = *(*int32)(unsafe.Add(a, uint32(f)+188))
	*(*int32)(unsafe.Add(a, uint32(i)+136)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+140)) = jr
	js = Fn9245(m, bg, i+136, 8)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	if js == 8 {
		goto cp
	}
cq:
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if jw&64 != 0 {
		goto T
	}
	jx = *(*int32)(unsafe.Add(a, uint32(x)))
	dA = jx - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = dA
	if dA != 0 {
		goto T
	}
	Fn9443(m, x)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
T:
	dB = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if dB == 0 {
		goto u
	}
	jz = *(*int32)(unsafe.Add(a, uint32(f)))
	dC = 16
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = jz + dC
	jA = Fn11852(m, dB, 0, 8565571, i+dC)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
u:
	jC = Fn9235(m, ag, 3)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	bh = -1
v:
	m.G0 = i + 144
	if bh != -1 {
		goto cf
	}
	jP = *(*int32)(unsafe.Add(a, uint32(d)+220))
	dG = jP
	goto bE
w:
	bh = 0
	goto v
ci:
	iS = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if iS == 0 {
		goto w
	}
	goto cj
ck:
	iU = *(*int32)(unsafe.Add(a, uint32(I)+12))
	dr = 0
	iV = Fn11852(m, iU, dr, 8833859, dr)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	bh = -1
	goto v
cl:
	i9 = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	ja = Fn9245(m, ag, b6+16, i9)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	goto cm
cr:
	O = i - 48
	m.G0 = O
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 81604378624
	jE = 0
	*(*uint8)(unsafe.Add(a, uint32(O)+35)) = uint8(jE)
	v2 = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = v2
	v3 = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = v3
	jF = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(O)+31)) = jF
	*(*int64)(unsafe.Add(a, uint32(O))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+112)) = f
	jG = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dD = jG + 8
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = dD
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = dD
	jH = Fn4900(m, i+24, I)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	jJ = Fn9235(m, ag, 3)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if jL&64 != 0 {
		goto U
	}
	jM = *(*int32)(unsafe.Add(a, uint32(x)))
	dE = jM - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = dE
	if dE != 0 {
		goto U
	}
	Fn9443(m, x)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
U:
	dF = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if dF == 0 {
		goto w
	}
	jO = *(*int32)(unsafe.Add(a, uint32(dF)))
	if jO == 0 {
		goto w
	}
	bh = -1
	goto v
cn:
	jd = *(*int32)(unsafe.Add(a, uint32(I)+12))
	je = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i))) = je
	jf = Fn11852(m, jd, 0, 8572349, i)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	jh = *(*int32)(unsafe.Add(a, uint32(i)+20))
	Fn9443(m, jh)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	goto u
co:
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if jk&64 != 0 {
		goto V
	}
	jl = *(*int32)(unsafe.Add(a, uint32(x)))
	dx = jl - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = dx
	if dx != 0 {
		goto V
	}
	Fn9443(m, x)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
V:
	jn = *(*int32)(unsafe.Add(a, uint32(I)+12))
	dy = 0
	jo = Fn11852(m, jn, dy, 8803595, dy)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	goto u
cp:
	dz = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ju = Fn9245(m, bg, x+16, dz)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	if ju == dz {
		goto cr
	}
	goto cq
cs:
	j7 = *(*int32)(unsafe.Add(a, uint32(d)+204))
	j8 = Fn9235(m, j7, 3)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	Fn4824(m, do)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(f)+216))
	if dL != 0 {
		goto ct
	}
	ko = *(*int32)(unsafe.Add(a, uint32(d)+200))
	kp = Fn9245(m, ko, d+232, 22)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	if kp == 22 {
		goto W
	}
	kr = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = kr + 16
	ks = Fn11852(m, l3, 4096, 8395649, d+48)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	goto s
cg:
	j3 = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if j3 == dJ {
		goto cs
	}
	goto ch
W:
	dO = *(*int32)(unsafe.Add(a, uint32(f)+180))
	if dO == 0 {
		goto X
	}
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(d)+216)))
	if ku&1 == 0 {
		goto X
	}
	kv = Fn9235(m, dO, 3)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
X:
	dP = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if dP != 0 {
		goto cu
	}
cv:
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(f)+228)))
	kA = dQ & 65527
	*(*uint16)(unsafe.Add(a, uint32(f)+228)) = uint16(kA)
	if dQ&16 != 0 {
		goto cw
	}
	kC = *(*int32)(unsafe.Add(a, uint32(f)))
	dR = 0
	dS = Fn9269(m, kC+16, 8994876, 26, dR, dR)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = dS
	if dS == 0 {
		goto cx
	}
	kK = *(*int32)(unsafe.Add(a, uint32(d)+200))
	dT = 0
	kL = Fn9253(m, kK, dT, dT)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	kN = *(*int32)(unsafe.Add(a, uint32(d)+200))
	kO = *(*int32)(unsafe.Add(a, uint32(f)+180))
	kP = Fn9258(m, kN, kO, -1, 0)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	kR = *(*int32)(unsafe.Add(a, uint32(d)+200))
	kS = Fn9235(m, kR, 3)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
cy:
	b7 = 0
	if aJ == b7 {
		B = b7
		goto d
	}
	kU = Fn9235(m, ar, 3)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	B = b7
	goto d
ct:
	kb = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	*(*uint16)(unsafe.Add(a, uint32(d)+252)) = uint16(kb)
	kc = *(*int32)(unsafe.Add(a, uint32(d)+200))
	kd = Fn9245(m, kc, d+232, 22)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	if kd != 22 {
		goto cz
	}
	dM = *(*int32)(unsafe.Add(a, uint32(f)+216))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	ki = *(*int32)(unsafe.Add(a, uint32(d)+200))
	kj = Fn9245(m, ki, dM+16, dN)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	if kj == dN {
		goto W
	}
	kl = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = kl + 16
	km = Fn11852(m, l3, 4096, 8466036, d - -64)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	goto s
cz:
	kf = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = kf + 16
	kg = Fn11852(m, l3, 4096, 8395649, d+80)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	goto s
cu:
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+217)))
	if kx == 1 {
		goto cA
	}
cB:
	*(*int32)(unsafe.Add(a, uint32(f)+184)) = 0
	goto cv
cA:
	ky = Fn9235(m, dP, 3)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	goto cB
cw:
	kB = *(*int32)(unsafe.Add(a, uint32(d)+200))
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = kB
	goto cy
cx:
	if aJ != 0 {
		goto cC
	}
cD:
	kG = *(*int32)(unsafe.Add(a, uint32(d)+200))
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = kG
	kH = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = kH + 16
	kI = Fn11852(m, l3, 4096, 8753054, d+32)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	B = -1
	goto d
cC:
	kE = Fn9235(m, ar, 3)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	goto cD
cd:
	k4 = Fn9235(m, ar, 3)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	goto ce
aC:
	k9 = m.G0
	c = k9 - 320
	m.G0 = c
	dV = 0
	base.MemoryFill(m, c+192, dV, int32(112))
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 438
	la = m.G0
	aK = la - 16
	m.G0 = aK
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = 0
	gC = 1000000000
	lb = Fn27780(m, dV, gC, aK+8)
	a = m.M
	v4 = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	v5 = base.I64_div_u_s(v4, gC)
	m.G0 = aK + 16
	lc = 67
	*(*uint16)(unsafe.Add(a, uint32(c)+298)) = uint16(lc)
	*(*uint32)(unsafe.Add(a, uint32(c)+196)) = uint32(v5)
	ld = 48
	*(*uint8)(unsafe.Add(a, uint32(c)+288)) = uint8(ld)
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 2
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = dW
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = dW
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+228)))
	if b8&256 != 0 {
		goto cE
	}
	if b8&128 != 0 {
		goto j
	}
	if b8&1 != 0 {
		goto Y
	}
	lh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if lh == 0 {
		goto Y
	}
	bi = Fn9188(m, 0)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = bi
	if bi == 0 {
		goto cF
	}
	ll = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lm = Fn9245(m, bi, ll, dX)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	if lm != dX {
		goto cG
	}
	lt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = lt
	ah = Fn9465(m)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 64424509440
	*(*int64)(unsafe.Add(a, uint32(ah))) = 94489280513
	lv = 0
	*(*uint8)(unsafe.Add(a, uint32(ah)+31)) = uint8(lv)
	v6 = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = v6
	v7 = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(ah)+23)) = v7
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = ah
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if lw&128 != 0 {
		goto cH
	}
	lz = Fn9472(m)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	b9 = lz
cI:
	base.MemoryCopy(m, b9, c+192, int32(112))
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = b9
	lB = Fn11293(m, l0+36, ah, c+304)
	a = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
cJ:
	if l1 == 0 {
		goto Z
	}
	if l2 != 0 {
		goto Z
	}
	aL = l1 + 16
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dY = 18
	if uint32(bj) < uint32(dY) {
		goto k
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(dZ)+uint32(_consts[4]))))
	d1 = base.I32_extend8_s(d0)
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(dZ)+uint32(_consts[5]))))
	d3 = base.I32_extend8_s(d2)
	aM = Fn28008(m, aL, d3, bj)
	a = m.M
	if d2 != d0 {
		goto cK
	}
	as = 0
cL:
	if uint32(aM) < uint32(as) {
		goto cM
	}
	d4 = as
cN:
	if aM != 0 {
		goto cO
	}
	d5 = as
cP:
	if as != 0 {
		goto cQ
	}
	bk = aM
cR:
	if bk == 0 {
		goto k
	}
	bl = aL + bj - dY
	if uint32(bl) < uint32(bk) {
		goto k
	}
	lG = 22786353
	d6 = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+uint32(_consts[5]))))
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+uint32(_consts[4]))))
	P = bk
	bm = as
	bn = aM
cS:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(P+17))))
	if base.B2i32(d7 != lH)&base.B2i32(d7 != lI) != 0 {
		goto aa
	}
	aN = 1
cT:
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[14]))))
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(lJ)+uint32(_consts[5]))))
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(aN+P))))
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(lL)+uint32(_consts[5]))))
	if lK != lM {
		goto aa
	}
	if uint32(aN+22786337) < uint32(lG) {
		aN = aN + 1
		goto cT
	}
	ca = P
cU:
	if ca == 0 {
		goto cV
	}
	lS = int32(*(*uint16)(unsafe.Add(a, _consts[7])))
	*(*uint16)(unsafe.Add(a, uint32(c)+180)) = uint16(lS)
	lT = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = lT
	aO = Fn9188(m, 0)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = aO
	if aO == 0 {
		goto cW
	}
	ea = ca - aL
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = ea + 23
	eb = ea + 18
	lX = Fn9245(m, aO, aL, eb)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	if lX == eb {
		goto cX
	}
cY:
	l5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = l5 + 16
	l6 = Fn11852(m, l3, 0, 9277154, c+128)
	a = m.M
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	l8 = Fn9235(m, aO, 3)
	a = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
ab:
	h = -1
b:
	m.G0 = c + 320
	t = h
	goto c
cE:
	le = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = le + 16
	lf = Fn11852(m, l3, 0, 9277452, c+160)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	h = -1
	goto b
j:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if cl == 0 {
		goto ac
	}
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+228)))
	if mX&8 != 0 {
		goto ac
	}
	cm = 0
	mY = Fn9253(m, cl, cm, cm)
	a = m.M
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	D = cm
	J = cl
cZ:
	u = Fn9188(m, 0)
	a = m.M
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	if u == 0 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = J
	m7 = 257
	*(*uint16)(unsafe.Add(a, uint32(c)+184)) = uint16(m7)
	bs = l0 + 200
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+8)))
	if m8 != 0 {
		goto c1
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	eo = base.B2i32(m9 != 0)
c2:
	if eo == 0 {
		goto x
	}
	co = l0 + 36
	ep = Fn11258(m, co, 8675728, 19)
	a = m.M
	if ep != 0 {
		goto c3
	}
	K = Fn9466(m)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 81604378624
	*(*int64)(unsafe.Add(a, uint32(K))) = 94489280513
	er = 0
	*(*uint8)(unsafe.Add(a, uint32(K)+35)) = uint8(er)
	wc = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = wc
	wd = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = wd
	ng = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(K)+31)) = ng
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = er
	cp = Fn11291(m, co, K, c+304)
	a = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	if cp != 0 {
		goto c4
	}
c5:
	Fn9443(m, K)
	a = m.M
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	nq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = nq + 16
	nr = Fn11852(m, l3, 0, 9280743, c)
	a = m.M
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	if D == 0 {
		goto ab
	}
c6:
	nx = Fn9235(m, J, 3)
	a = m.M
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	h = -1
	goto b
Y:
	lD = Fn11318(m, l0+36, 8433422, 15)
	a = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	goto cJ
cF:
	lj = Fn9499(m, 8832312)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = lj
	h = -1
	goto b
cG:
	lo = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = lo + 16
	lp = Fn11852(m, l3, 0, 9277252, c+144)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	lr = Fn9235(m, bi, 3)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	h = -1
	goto b
cH:
	lx = Fn9441(m, 112)
	a = m.M
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	b9 = lx
	goto cI
Z:
	av = Fn9188(m, 0)
	a = m.M
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = av
	if av == 0 {
		goto c7
	}
	mm = Fn9245(m, av, 22786272, 60)
	a = m.M
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	if mm != 60 {
		goto c8
	}
	ee = 60
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = ee
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = ee
	y = Fn9465(m)
	a = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 60129542144
	*(*int64)(unsafe.Add(a, uint32(y))) = 94489280513
	ef = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+30)) = uint8(ef)
	wa = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = wa
	wb = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(y)+22)) = wb
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = y
	bp = l0 + 36
	if l2 == ef {
		goto c9
	}
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if mQ&128 != 0 {
		goto da
	}
	mT = Fn9472(m)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	ck = mT
db:
	base.MemoryCopy(m, ck, c+192, int32(112))
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = ck
	mV = Fn11293(m, bp, y, c+304)
	a = m.M
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	goto j
dc:
	ca = 0
	goto cU
k:
	goto dc
cK:
	lF = Fn28008(m, aL, d1, bj)
	a = m.M
	as = lF
	goto cL
cM:
	d4 = aM
	goto cN
cO:
	d5 = d4
	goto cP
cQ:
	bk = d5
	goto cR
aa:
	if P == bn {
		goto dd
	}
	at = bn
de:
	if P == bm {
		goto df
	}
	au = bm
dg:
	if uint32(at) < uint32(au) {
		goto dh
	}
	d8 = au
di:
	if at != 0 {
		goto dj
	}
	d9 = au
dk:
	if au != 0 {
		goto dl
	}
	bo = at
dm:
	if bo == 0 {
		goto k
	}
	if uint32(bo) <= uint32(bl) {
		P = bo
		bm = au
		bn = at
		goto cS
	}
	goto k
dd:
	lN = Fn28008(m, bn+1, d3, bl-P)
	a = m.M
	at = lN
	goto de
df:
	lO = Fn28008(m, bm+1, d1, bl-P)
	a = m.M
	au = lO
	goto dg
dh:
	d8 = at
	goto di
dj:
	d9 = d8
	goto dk
dl:
	bo = d9
	goto dm
cV:
	lP = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = lP + 16
	lQ = Fn11852(m, l3, 0, 9277215, c+112)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	h = -1
	goto b
cW:
	lV = Fn9499(m, 8832312)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = lV
	h = -1
	goto b
dn:
	ai = Fn9465(m)
	a = m.M
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 60129542144
	*(*int64)(unsafe.Add(a, uint32(ai))) = 94489280513
	mb = 0
	*(*uint8)(unsafe.Add(a, uint32(ai)+30)) = uint8(mb)
	v8 = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = v8
	v9 = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(ai)+22)) = v9
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = ai
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if mc&128 != 0 {
		goto do
	}
	mf = Fn9472(m)
	a = m.M
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	cb = mf
dp:
	base.MemoryCopy(m, cb, c+192, int32(112))
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = cb
	mh = Fn11293(m, l0+36, ai, c+304)
	a = m.M
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	goto j
cX:
	lZ = Fn9245(m, aO, c+176, 5)
	a = m.M
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	if lZ == 5 {
		goto dn
	}
	goto cY
do:
	md = Fn9441(m, 112)
	a = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	cb = md
	goto dp
c7:
	mk = Fn9499(m, 8832312)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = mk
	h = -1
	goto b
c8:
	mo = Fn9235(m, av, 3)
	a = m.M
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	mq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 != 0 {
		goto dq
	}
	ec = 9292096
dr:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = ec
	if l1 != 0 {
		goto ds
	}
	ed = 8792523
dt:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ed
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = mq + 16
	mr = Fn11852(m, l3, 0, 8928186, c+96)
	a = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	h = -1
	goto b
dq:
	ec = 9300121
	goto dr
ds:
	ed = 8787824
	goto dt
c9:
	eg = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if eg == 0 {
		goto du
	}
	cc = eg
dv:
	cd = *(*int32)(unsafe.Add(a, uint32(bp)+16))
	mw = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(cd+(mw|cc)<<2)))
	if eh == -1 {
		goto dw
	}
	ce = eh + cd
	ei = *(*int32)(unsafe.Add(a, uint32(ce)+20))
	if ei == y {
		cg = ce
		goto ad
	}
	bq = ce
	br = ei
dx:
	mx = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	if mx != cc {
		goto y
	}
	if br == 0 {
		goto y
	}
	ej = *(*int32)(unsafe.Add(a, uint32(br)+12))
	my = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if ej != my {
		goto y
	}
	mz = Fn28009(m, br+16, y+16, ej)
	a = m.M
	if mz == 0 {
		cg = bq
		goto ad
	}
y:
	ek = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	if ek == -1 {
		goto dy
	}
	cf = ek + cd
	el = *(*int32)(unsafe.Add(a, uint32(cf)+20))
	if el != y {
		bq = cf
		br = el
		goto dx
	}
	cg = cf
ad:
	ch = cg
ae:
	if ch == 0 {
		goto dz
	}
	mN = Fn9235(m, av, 3)
	a = m.M
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	Fn9443(m, y)
	a = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	goto j
du:
	mu = Fn11774(m, y)
	a = m.M
	mv = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cc = mv
	goto dv
dw:
	ch = 0
	goto ae
dy:
	ch = 0
	goto ae
dz:
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = 0
	ci = Fn11291(m, bp, y, c+304)
	a = m.M
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	if ci != 0 {
		goto dA
	}
dB:
	mH = Fn9235(m, av, 3)
	a = m.M
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	Fn9443(m, y)
	a = m.M
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	mK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = mK + 16
	mL = Fn11852(m, l3, 0, 9277295, c+80)
	a = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	h = -1
	goto b
dA:
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if mB&128 != 0 {
		goto dC
	}
	mE = Fn9472(m)
	a = m.M
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	cj = mE
dD:
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj
	base.MemoryCopy(m, cj, c+192, int32(112))
	mG = *(*int32)(unsafe.Add(a, uint32(ci)))
	if mG != 0 {
		goto j
	}
	goto dB
dC:
	mC = Fn9441(m, 112)
	a = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	cj = mC
	goto dD
da:
	mR = Fn9441(m, 112)
	a = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	ck = mR
	goto db
ac:
	m0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cn = 0
	em = Fn9269(m, m0+16, 8992232, cn, cn, cn)
	a = m.M
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	D = base.B2i32(em != 0)
	J = em
	goto cZ
c0:
	m3 = Fn9499(m, 8832411)
	a = m.M
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = m3
	en = -1
	if D == 0 {
		h = en
		goto b
	}
	m5 = Fn9235(m, J, 3)
	a = m.M
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	h = en
	goto b
x:
	et = l0 + 36
	Fn11326(m, et, 3710, c+176)
	a = m.M
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	nA = *(*int32)(unsafe.Add(a, uint32(l3)))
	if nA != 0 {
		goto dE
	}
	Fn11326(m, et, 3711, c+176)
	a = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	nG = *(*int32)(unsafe.Add(a, uint32(l3)))
	if nG != 0 {
		goto dF
	}
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+228)))
	if nL&128 != 0 {
		goto dG
	}
dH:
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = 0
	z = Fn4898(m, l0, u, c+304)
	a = m.M
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	if z == 0 {
		goto dI
	}
	bu = Fn9188(m, 0)
	a = m.M
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = bu
	if bu == 0 {
		goto dJ
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = nZ
	n0 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = n0
	n1 = Fn9245(m, bu, c+168, 8)
	a = m.M
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	if n1 == 8 {
		goto dK
	}
dL:
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if n5&64 != 0 {
		goto af
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(z)))
	ew = n6 - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = ew
	if ew != 0 {
		goto af
	}
	Fn9443(m, z)
	a = m.M
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
af:
	n8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = n8 + 16
	n9 = Fn11852(m, l3, 0, 8565512, c - -64)
	a = m.M
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	if D == 0 {
		goto z
	}
ag:
	ob = Fn9235(m, J, 3)
	a = m.M
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
z:
	ps = Fn9235(m, u, 3)
	a = m.M
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	h = -1
	goto b
c1:
	eo = 1
	goto c2
c3:
	na = *(*int32)(unsafe.Add(a, uint32(ep)))
	nb = Fn4870(m, bs, na, l3)
	a = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	if nb == 0 {
		goto x
	}
	eq = -1
	if D == 0 {
		h = eq
		goto b
	}
	nd = Fn9235(m, J, 3)
	a = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	h = eq
	goto b
dM:
	nt = Fn4870(m, bs, es, l3)
	a = m.M
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	if nt == 0 {
		goto x
	}
	nv = Fn11316(m, co, K)
	a = m.M
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	if D == 0 {
		goto ab
	}
	goto c6
c4:
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if ni&128 != 0 {
		goto dN
	}
	nl = Fn9472(m)
	a = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	p = nl
dO:
	*(*int32)(unsafe.Add(a, uint32(cp))) = p
	G = 0
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = G
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(p))) = G
	*(*int64)(unsafe.Add(a, uint32(p)+52)) = G
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = K
	*(*int64)(unsafe.Add(a, uint32(p)+60)) = G
	*(*int64)(unsafe.Add(a, uint32(p)+68)) = G
	*(*int64)(unsafe.Add(a, uint32(p)+76)) = G
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(p)+84)) = bt
	*(*int64)(unsafe.Add(a, uint32(p)+97)) = G
	nn = 48
	*(*uint8)(unsafe.Add(a, uint32(p)+96)) = uint8(nn)
	*(*int32)(unsafe.Add(a, uint32(p)+92)) = bt
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = l0
	*(*uint8)(unsafe.Add(a, uint32(p)+105)) = uint8(bt)
	*(*int32)(unsafe.Add(a, uint32(p)+108)) = bt
	no = 64
	*(*uint16)(unsafe.Add(a, uint32(p)+106)) = uint16(no)
	es = *(*int32)(unsafe.Add(a, uint32(cp)))
	if es != 0 {
		goto dM
	}
	goto c5
dN:
	nj = Fn9441(m, 112)
	a = m.M
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	p = nj
	goto dO
dE:
	if D != 0 {
		goto dP
	}
dQ:
	nD = Fn9235(m, u, 3)
	a = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	h = -1
	goto b
dP:
	nB = Fn9235(m, J, 3)
	a = m.M
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	goto dQ
dF:
	if D != 0 {
		goto dR
	}
dS:
	nJ = Fn9235(m, u, 3)
	a = m.M
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	h = -1
	goto b
dR:
	nH = Fn9235(m, J, 3)
	a = m.M
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	goto dS
ah:
	ez = Fn9498(m, 1024, 1)
	a = m.M
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
	or = Fn9245(m, u, ez, 1024)
	a = m.M
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	Fn9443(m, ez)
	a = m.M
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	if D != 0 {
		goto dT
	}
dU:
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if eA == 0 {
		goto ai
	}
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(c)+184)))
	if ow&1 == 0 {
		goto ai
	}
	ox = Fn9235(m, eA, 3)
	a = m.M
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
ai:
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if eB != 0 {
		goto dV
	}
dW:
	oC = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+228)))
	oD = oC & 65527
	*(*uint16)(unsafe.Add(a, uint32(l0)+228)) = uint16(oD)
	cq = 0
	oE = Fn9253(m, u, cq, cq)
	a = m.M
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+228)))
	if oG&16 != 0 {
		goto dX
	}
	oH = *(*int32)(unsafe.Add(a, uint32(l0)))
	eC = 0
	bv = Fn9269(m, oH+16, 8994876, 26, eC, eC)
	a = m.M
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = bv
	if bv == 0 {
		goto dY
	}
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if eD&1048576 != 0 {
		goto dZ
	}
	if eD&2097152 != 0 {
		goto d0
	}
	eI = 0
	po = Fn9258(m, u, bv, -1, eI)
	a = m.M
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	pq = Fn9235(m, u, 3)
	a = m.M
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
	h = eI
	goto b
dG:
	nM = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if nM == 0 {
		goto ah
	}
	goto dH
d1:
	Q = c - 48
	m.G0 = Q
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 81604378624
	od = 0
	*(*uint8)(unsafe.Add(a, uint32(Q)+35)) = uint8(od)
	we = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = we
	wf = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = wf
	oe = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(Q)+31)) = oe
	*(*int64)(unsafe.Add(a, uint32(Q))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = Q
	of = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ex = of + 8
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = ex
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = ex
	og = Fn4873(m, c+192, c+176)
	a = m.M
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if oi&64 != 0 {
		goto aj
	}
	oj = *(*int32)(unsafe.Add(a, uint32(z)))
	ey = oj - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = ey
	if ey != 0 {
		goto aj
	}
	Fn9443(m, z)
	a = m.M
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
aj:
	ol = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ol == 0 {
		goto ah
	}
	if D != 0 {
		goto d2
	}
d3:
	oo = Fn9235(m, u, 3)
	a = m.M
	op = m.ExcPending
	if op != 0 {
		goto a
	}
	h = -1
	goto b
dI:
	nO = *(*int32)(unsafe.Add(a, uint32(c)+304))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = nO
	nP = Fn11852(m, l3, 0, 8572289, c+16)
	a = m.M
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	nR = *(*int32)(unsafe.Add(a, uint32(c)+304))
	Fn9443(m, nR)
	a = m.M
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	if D == 0 {
		goto z
	}
	goto ag
dJ:
	nU = Fn9499(m, 8832312)
	a = m.M
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = nU
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if nW&64 != 0 {
		goto ak
	}
	nX = *(*int32)(unsafe.Add(a, uint32(z)))
	eu = nX - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = eu
	if eu != 0 {
		goto ak
	}
	Fn9443(m, z)
	a = m.M
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
ak:
	if D != 0 {
		goto ag
	}
	goto z
dK:
	ev = *(*int32)(unsafe.Add(a, uint32(z)+12))
	n3 = Fn9245(m, bu, z+16, ev)
	a = m.M
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	if n3 == ev {
		goto d1
	}
	goto dL
d2:
	om = Fn9235(m, J, 3)
	a = m.M
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	goto d3
dT:
	ou = Fn9235(m, J, 3)
	a = m.M
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	goto dU
dV:
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+185)))
	if oz == 1 {
		goto d4
	}
d5:
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = 0
	goto dW
d4:
	oA = Fn9235(m, eB, 3)
	a = m.M
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	goto d5
dX:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = u
	h = cq
	goto b
dY:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = u
	oJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = oJ + 16
	oK = Fn11852(m, l3, 0, 8753054, c+32)
	a = m.M
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	h = -1
	goto b
dZ:
	oM = Fn11261(m)
	a = m.M
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = oM
	Fn9577(m, c+304, 8424730, 6, 31)
	a = m.M
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	oP = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	oQ = int32(*(*uint16)(unsafe.Add(a, uint32(oP)+64)))
	bw = Fn9154(m, 8791753, c+304, oQ&1)
	a = m.M
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	oS = *(*int32)(unsafe.Add(a, uint32(c)+304))
	Fn11322(m, oS)
	a = m.M
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if bw == 0 {
		goto d6
	}
	Fn9160(m, eE+24, bw)
	a = m.M
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	eG = 0
	o2 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	o3 = Fn9258(m, u, o2, -1, eG)
	a = m.M
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	o5 = Fn9161(m, bw)
	a = m.M
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
	Fn9162(m, bw)
	a = m.M
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	o9 = Fn9235(m, o8, 3)
	a = m.M
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = u
	h = eG
	goto b
d6:
	eF = -1
	oU = Fn9258(m, u, eE, eF, 0)
	a = m.M
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	oW = Fn9235(m, u, 3)
	a = m.M
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	oY = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = oY + 16
	oZ = Fn11852(m, l3, 4096, 8993030, c+48)
	a = m.M
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	h = eF
	goto b
d0:
	eH = 0
	pb = int32(*(*uint16)(unsafe.Add(a, uint32(bv)+64)))
	cr = Fn9154(m, 8510280, eH, pb&1)
	a = m.M
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
	pd = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	Fn9160(m, pd+24, cr)
	a = m.M
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	pf = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	pg = Fn9258(m, u, pf, -1, 0)
	a = m.M
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	pi = Fn9161(m, cr)
	a = m.M
	pj = m.ExcPending
	if pj != 0 {
		goto a
	}
	Fn9162(m, cr)
	a = m.M
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	pl = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	pm = Fn9235(m, pl, 3)
	a = m.M
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = u
	h = eH
	goto b
D:
	px = *(*int32)(unsafe.Add(a, uint32(l0)))
	ct = 0
	eK = Fn9269(m, px+16, 8992232, ct, ct, ct)
	a = m.M
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	o = eK
	s = base.B2i32(eK != 0)
	goto aD
aE:
	pA = Fn9499(m, 8832411)
	a = m.M
	pB = m.ExcPending
	if pB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = pA
	if s == 0 {
		t = A
		goto c
	}
	pC = Fn9235(m, o, 3)
	a = m.M
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	t = A
	goto c
d7:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = eX + 23
	goto m
aF:
	aP = l1 + 16
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eL = 18
	if uint32(bx) < uint32(eL) {
		goto l
	}
	eM = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(eM)+uint32(_consts[4]))))
	eO = base.I32_extend8_s(eN)
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(eM)+uint32(_consts[5]))))
	eQ = base.I32_extend8_s(eP)
	aQ = Fn28008(m, aP, eQ, bx)
	a = m.M
	if eP != eN {
		goto d8
	}
	aw = 0
d9:
	if uint32(aQ) < uint32(aw) {
		goto ea
	}
	eR = aw
eb:
	if aQ != 0 {
		goto ec
	}
	eS = aw
ed:
	if aw != 0 {
		goto ee
	}
	by = aQ
ef:
	if by == 0 {
		goto l
	}
	bz = aP + bx - eL
	if uint32(bz) < uint32(by) {
		goto l
	}
	pF = 22779217
	eT = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(eT)+uint32(_consts[5]))))
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(eT)+uint32(_consts[4]))))
	R = by
	bA = aw
	bB = aQ
eg:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(R+17))))
	if base.B2i32(eU != pG)&base.B2i32(eU != pH) != 0 {
		goto al
	}
	aR = 1
eh:
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[19]))))
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(pI)+uint32(_consts[5]))))
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(aR+R))))
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(pK)+uint32(_consts[5]))))
	if pJ != pL {
		goto al
	}
	if uint32(aR+22779201) < uint32(pF) {
		aR = aR + 1
		goto eh
	}
	cu = R
ei:
	if cu == 0 {
		goto ej
	}
	pV = int32(*(*uint16)(unsafe.Add(a, _consts[7])))
	*(*uint16)(unsafe.Add(a, uint32(b)+420)) = uint16(pV)
	pW = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = pW
	eX = cu - aP
	eY = eX + 18
	pX = Fn9245(m, e, aP, eY)
	a = m.M
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	if pX == eY {
		goto ek
	}
el:
	if s != 0 {
		goto em
	}
en:
	p3 = Fn9235(m, e, 3)
	a = m.M
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = p5 + 16
	p6 = Fn11852(m, l3, 0, 9276099, b+256)
	a = m.M
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
	t = A
	goto c
eo:
	cu = 0
	goto ei
l:
	goto eo
d8:
	pE = Fn28008(m, aP, eO, bx)
	a = m.M
	aw = pE
	goto d9
ea:
	eR = aQ
	goto eb
ec:
	eS = eR
	goto ed
ee:
	by = eS
	goto ef
al:
	if R == bB {
		goto ep
	}
	ax = bB
eq:
	if R == bA {
		goto er
	}
	ay = bA
es:
	if uint32(ax) < uint32(ay) {
		goto et
	}
	eV = ay
eu:
	if ax != 0 {
		goto ev
	}
	eW = ay
ew:
	if ay != 0 {
		goto ex
	}
	bC = ax
ey:
	if bC == 0 {
		goto l
	}
	if uint32(bC) <= uint32(bz) {
		R = bC
		bA = ay
		bB = ax
		goto eg
	}
	goto l
ep:
	pM = Fn28008(m, bB+1, eQ, bz-R)
	a = m.M
	ax = pM
	goto eq
er:
	pN = Fn28008(m, bA+1, eO, bz-R)
	a = m.M
	ay = pN
	goto es
et:
	eV = ax
	goto eu
ev:
	eW = eV
	goto ew
ex:
	bC = eW
	goto ey
ej:
	if s != 0 {
		goto ez
	}
eA:
	pQ = Fn9235(m, e, 3)
	a = m.M
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	pS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b))) = pS + 16
	pT = Fn11852(m, l3, 0, 9237909, b)
	a = m.M
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	t = A
	goto c
ez:
	pO = Fn9235(m, o, 3)
	a = m.M
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	goto eA
ek:
	pZ = Fn9245(m, e, b+416, 5)
	a = m.M
	p0 = m.ExcPending
	if p0 != 0 {
		goto a
	}
	if pZ == 5 {
		goto d7
	}
	goto el
em:
	p1 = Fn9235(m, o, 3)
	a = m.M
	p2 = m.ExcPending
	if p2 != 0 {
		goto a
	}
	goto en
eB:
	Fn9443(m, aS)
	a = m.M
	qq = m.ExcPending
	if qq != 0 {
		goto a
	}
	t = A
	goto c
aH:
	Fn9443(m, az)
	a = m.M
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	goto m
F:
	if s != 0 {
		goto eC
	}
eD:
	qi = Fn9235(m, e, 3)
	a = m.M
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	qk = *(*int32)(unsafe.Add(a, uint32(l0)))
	e5 = qk + 16
	if aS == 0 {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e5
	qn = Fn11852(m, l3, 0, 9276150, b+288)
	a = m.M
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if e6&64 != 0 {
		t = A
		goto c
	}
	if e6&128 == 0 {
		goto eB
	}
	Fn28045(m, aS)
	a = m.M
	t = A
	goto c
aG:
	qc = Fn9258(m, o, e, eZ, b+416)
	a = m.M
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	qe = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	qf = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if qe == qf {
		goto m
	}
	aS = 0
	goto F
eC:
	qg = Fn9235(m, o, 3)
	a = m.M
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
	goto eD
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = e5
	ql = Fn11852(m, l3, 0, 9275946, b+272)
	a = m.M
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	t = A
	goto c
aI:
	bD = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	qt = Fn11745(m, b+392, bD, 0)
	a = m.M
	qu = m.ExcPending
	if qu != 0 {
		goto a
	}
	if bD != 0 {
		goto eF
	}
eG:
	qw = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(qw)+12)) = bD
	goto G
eF:
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	qv = *(*int32)(unsafe.Add(a, uint32(e7)+12))
	e8 = 16
	base.MemoryCopy(m, e7+qv+e8, cv+e8, bD)
	goto eG
aJ:
	fa = 1
	q = H
	fB = fa
	fC = fa
	fD = H
	fE = H
	fF = 18
	fG = 65536
	goto aV
aL:
	qF = Fn9235(m, fd, 3)
	a = m.M
	qG = m.ExcPending
	if qG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+68)) = 0
	goto aM
aO:
	T = 0
	U = aB
	goto q
aN:
	T = aA
	U = 0
	goto q
H:
	qW = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	fj = fh
	fk = qW
	goto aR
aP:
	if cw != 0 {
		goto eH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = 0
	qQ = Fn8040(m)
	a = m.M
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = qQ
	Fn8035(m, b+416, v+24, b+404)
	a = m.M
	qS = m.ExcPending
	if qS != 0 {
		goto a
	}
	qT = *(*int32)(unsafe.Add(a, uint32(b)+404))
	Fn8042(m, qT)
	a = m.M
	qU = m.ExcPending
	if qU != 0 {
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = ff
	cx = ff
	goto aQ
eH:
	qO = *(*int32)(unsafe.Add(a, uint32(v)+48))
	qP = *(*int32)(unsafe.Add(a, uint32(qO)+12))
	fh = qP
	fi = cw
	goto H
aS:
	qX = *(*int32)(unsafe.Add(a, uint32(v)+72))
	if qX != 1 {
		V = L
		W = aV
		X = T
		Y = U
		Z = S
		aa = aT
		ab = aU
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(v)+72)) = 0
	V = L
	W = aV
	X = T
	Y = U
	Z = S
	aa = aT
	ab = aU
	goto g
I:
	cB = Fn4876(m, g, 0)
	a = m.M
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	q4 = Fn4878(m, g, 0, 1)
	a = m.M
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	if q4 == -1 {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = -1
	re = *(*int32)(unsafe.Add(a, uint32(g)))
	rf = Fn7364(m, b+408, cB, re)
	a = m.M
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
	rh = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = rh ^ -1
	ri = int32(*(*uint16)(unsafe.Add(a, uint32(g)+106)))
	rj = ri | 1
	*(*uint16)(unsafe.Add(a, uint32(g)+106)) = uint16(rj)
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if rk&240 == 0 {
		goto eJ
	}
	rm = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	fn = rm & 61440
	if fn == 8192 {
		goto eK
	}
	fo = 0
eL:
	if fn == 4096 {
		goto eM
	}
	fp = fo
eN:
	fq = 0
	aj = Fn9154(m, fp, fq, fq)
	a = m.M
	rn = m.ExcPending
	if rn != 0 {
		goto a
	}
	if aj == 0 {
		goto eO
	}
	if L != 0 {
		goto eP
	}
	cC = Fn9188(m, 0)
	a = m.M
	rx = m.ExcPending
	if rx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = cC
	if cC != 0 {
		bI = cC
		goto am
	}
	Fn9157(m, aj)
	a = m.M
	ry = m.ExcPending
	if ry != 0 {
		goto a
	}
	rz = Fn9499(m, 8832411)
	a = m.M
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = rz
	if s != 0 {
		goto eQ
	}
eR:
	F = e
	goto e
eI:
	if s != 0 {
		goto eS
	}
eT:
	q8 = Fn9235(m, e, 3)
	a = m.M
	q9 = m.ExcPending
	if q9 != 0 {
		goto a
	}
	ra = *(*int32)(unsafe.Add(a, uint32(g)+48))
	rb = *(*int32)(unsafe.Add(a, uint32(l0)))
	fm = 16
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = rb + fm
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ra + fm
	rc = Fn11852(m, l3, 0, 9276243, b+208)
	a = m.M
	rd = m.ExcPending
	if rd != 0 {
		goto a
	}
	goto n
eS:
	q6 = Fn9235(m, o, 3)
	a = m.M
	q7 = m.ExcPending
	if q7 != 0 {
		goto a
	}
	goto eT
eJ:
	rl = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = rl
	V = L
	W = aV
	X = T
	Y = U
	Z = S
	aa = aT
	ab = aU
	goto g
eK:
	fo = 8510280
	goto eL
eM:
	fp = 8791753
	goto eN
eO:
	if s != 0 {
		goto eU
	}
eV:
	rq = Fn9235(m, e, 3)
	a = m.M
	rr = m.ExcPending
	if rr != 0 {
		goto a
	}
	rs = *(*int32)(unsafe.Add(a, uint32(g)+16))
	rt = *(*int32)(unsafe.Add(a, uint32(g)+48))
	ru = *(*int32)(unsafe.Add(a, uint32(l0)))
	fr = 16
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ru + fr
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = rt + fr
	if rs&4096 != 0 {
		goto eW
	}
	fs = 9190675
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fs
	rv = Fn11852(m, l3, 0, 9275995, b+224)
	a = m.M
	rw = m.ExcPending
	if rw != 0 {
		goto a
	}
	goto n
eU:
	ro = Fn9235(m, o, 3)
	a = m.M
	rp = m.ExcPending
	if rp != 0 {
		goto a
	}
	goto eV
eW:
	fs = 8628604
	goto eX
am:
	rD = *(*int32)(unsafe.Add(a, uint32(bI)+104))
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = rD
	rE = Fn9251(m, cB)
	a = m.M
	rF = m.ExcPending
	if rF != 0 {
		goto a
	}
	ft = 0
	rG = Fn4878(m, g, ft, ft)
	a = m.M
	rH = m.ExcPending
	if rH != 0 {
		goto a
	}
	if rG == -1 {
		goto eY
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(g)+68))
	Fn9160(m, rJ+24, aj)
	a = m.M
	rK = m.ExcPending
	if rK != 0 {
		goto a
	}
	rL = *(*int32)(unsafe.Add(a, uint32(g)+68))
	rM = *(*int32)(unsafe.Add(a, uint32(g)))
	rN = Fn9258(m, cB, rL, rM, 0)
	a = m.M
	rO = m.ExcPending
	if rO != 0 {
		goto a
	}
	if rN == 0 {
		goto eZ
	}
	Fn9162(m, aj)
	a = m.M
	rP = m.ExcPending
	if rP != 0 {
		goto a
	}
	fv = 9276309
	if s == 0 {
		cJ = fv
		goto r
	}
	fw = fv
e0:
	rQ = Fn9235(m, o, 3)
	a = m.M
	rR = m.ExcPending
	if rR != 0 {
		goto a
	}
	cJ = fw
	goto r
eP:
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = L
	bI = L
	goto am
eQ:
	rB = Fn9235(m, o, 3)
	a = m.M
	rC = m.ExcPending
	if rC != 0 {
		goto a
	}
	goto eR
eZ:
	rS = Fn9161(m, aj)
	a = m.M
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
	rU = *(*int32)(unsafe.Add(a, uint32(g)+68))
	rV = Fn9251(m, rU)
	a = m.M
	rW = m.ExcPending
	if rW != 0 {
		goto a
	}
	Fn9162(m, aj)
	a = m.M
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	rY = *(*int32)(unsafe.Add(a, uint32(g)+68))
	rZ = Fn9253(m, rY, 0, 2)
	a = m.M
	r0 = m.ExcPending
	if r0 != 0 {
		goto a
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(g)+68))
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)+104))
	fx = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = fx
	r3 = *(*int32)(unsafe.Add(a, uint32(g)+60))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r2 - r3
	r4 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+106)))
	r5 = r4 | 2
	*(*uint16)(unsafe.Add(a, uint32(g)+106)) = uint16(r5)
	V = bI
	W = aV
	X = T
	Y = U
	Z = fx&61440 | S
	aa = aT
	ab = aU
	goto g
eY:
	Fn9157(m, aj)
	a = m.M
	rI = m.ExcPending
	if rI != 0 {
		goto a
	}
	fu = 9276243
	if s != 0 {
		fw = fu
		goto e0
	}
	cJ = fu
	goto r
aT:
	fA = 16
	goto aU
aW:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fH
	cD = fH
	goto aX
aY:
	r7 = *(*int32)(unsafe.Add(a, uint32(fI)+12))
	fJ = r7
	goto aZ
a0:
	fK = 1
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = cE + fK
	fL = fK
	goto a1
e1:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bJ
	fN = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if fN != 0 {
		goto e2
	}
	fO = 0
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = fO
	sm = Fn9245(m, e, b+448, 4)
	a = m.M
	sn = m.ExcPending
	if sn != 0 {
		goto a
	}
	if sm == 4 {
		goto e4
	}
e5:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if aW != 0 {
		goto e6
	}
e7:
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 0
	if s != 0 {
		goto e8
	}
e9:
	sv = Fn9235(m, e, 3)
	a = m.M
	sw = m.ExcPending
	if sw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bJ
	sx = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = sx + 16
	sy = Fn11852(m, l3, 0, 9276656, b+176)
	a = m.M
	sz = m.ExcPending
	if sz != 0 {
		goto a
	}
	if q != 0 {
		F = q
		goto e
	}
	goto f
a2:
	sb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	sc = Fn9245(m, e, sb, fM)
	a = m.M
	sd = m.ExcPending
	if sd != 0 {
		goto a
	}
	if sc == fM {
		goto e1
	}
	goto a3
a4:
	se = Fn9235(m, o, 3)
	a = m.M
	sf = m.ExcPending
	if sf != 0 {
		goto a
	}
	goto a5
e2:
	sl = *(*int32)(unsafe.Add(a, uint32(fN)+12))
	fO = sl
	goto e3
A:
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 0
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if fS != 0 {
		goto fa
	}
fb:
	if fL == 0 {
		goto an
	}
	tk = Fn9245(m, e, b+448, 1)
	a = m.M
	tl = m.ExcPending
	if tl != 0 {
		goto a
	}
	if tk == 1 {
		goto an
	}
	if s != 0 {
		goto fc
	}
fd:
	to = Fn9235(m, e, 3)
	a = m.M
	tp = m.ExcPending
	if tp != 0 {
		goto a
	}
	tq = Fn9499(m, 8785441)
	a = m.M
	tr = m.ExcPending
	if tr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = tq
	if q != 0 {
		F = q
		goto e
	}
	goto f
ao:
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+4)))
	if sA&64 != 0 {
		goto ap
	}
	sB = *(*int32)(unsafe.Add(a, uint32(aX)))
	fR = sB - 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fR
	if fR != 0 {
		goto ap
	}
	Fn9443(m, aX)
	a = m.M
	sC = m.ExcPending
	if sC != 0 {
		goto a
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 0
	goto A
fe:
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if fQ == 0 {
		goto A
	}
	aX = fQ
	goto ao
e4:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if bK == 0 {
		goto A
	}
	cF = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	if cF == 0 {
		aX = bK
		goto ao
	}
	so = Fn9245(m, e, bK+16, cF)
	a = m.M
	sp = m.ExcPending
	if sp != 0 {
		goto a
	}
	if so == cF {
		goto fe
	}
	goto e5
e6:
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+4)))
	if sq&64 != 0 {
		goto aq
	}
	sr = *(*int32)(unsafe.Add(a, uint32(aW)))
	fP = sr - 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fP
	if fP != 0 {
		goto aq
	}
	Fn9443(m, aW)
	a = m.M
	ss = m.ExcPending
	if ss != 0 {
		goto a
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 0
	goto e7
e8:
	st = Fn9235(m, o, 3)
	a = m.M
	su = m.ExcPending
	if su != 0 {
		goto a
	}
	goto e9
fa:
	sD = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bL = sD
	fT = fS * 24
ff:
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(bL+8))))
	if sE == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(bL)))
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(E)+106)))
	if fU&20 != 0 {
		goto o
	}
	sF = *(*int32)(unsafe.Add(a, uint32(E)+48))
	sG = *(*int32)(unsafe.Add(a, uint32(sF)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = sG + int32(uint32(fU)>>3)&1
	sH = Fn9245(m, e, b+416, 4)
	a = m.M
	sI = m.ExcPending
	if sI != 0 {
		goto a
	}
	if sH != 4 {
		goto ar
	}
	fV = *(*int32)(unsafe.Add(a, uint32(E)+48))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+12))
	sJ = Fn9245(m, e, fV+16, fW)
	a = m.M
	sK = m.ExcPending
	if sK != 0 {
		goto a
	}
	if sJ != fW {
		goto ar
	}
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(E)+106)))
	if sL&8 == 0 {
		goto as
	}
	sM = Fn9245(m, e, 9216739, 1)
	a = m.M
	sN = m.ExcPending
	if sN != 0 {
		goto a
	}
	if sM == 1 {
		goto as
	}
ar:
	if s != 0 {
		goto fg
	}
fh:
	sQ = Fn9235(m, e, 3)
	a = m.M
	sR = m.ExcPending
	if sR != 0 {
		goto a
	}
	sS = *(*int32)(unsafe.Add(a, uint32(l0)))
	fX = 16
	fY = sS + fX
	sT = *(*int32)(unsafe.Add(a, uint32(E)+48))
	fZ = sT + fX
	sU = int32(*(*uint8)(unsafe.Add(a, uint32(E)+106)))
	if sU&8 != 0 {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fZ
	sX = Fn11852(m, l3, 0, 9276540, b+144)
	a = m.M
	sY = m.ExcPending
	if sY != 0 {
		goto a
	}
	if q != 0 {
		F = q
		goto e
	}
	goto f
o:
	f2 = 24
	f3 = fT - f2
	if f3 != 0 {
		bL = bL + f2
		fT = f3
		goto ff
	}
	goto fb
as:
	sZ = m.G0
	aY = sZ - 16
	m.G0 = aY
	*(*int64)(unsafe.Add(a, uint32(aY)+8)) = 0
	gD = 1000000000
	s0 = Fn27780(m, 0, gD, aY+8)
	a = m.M
	wg = *(*int64)(unsafe.Add(a, uint32(aY)+8))
	wh = base.I64_div_u_s(wg, gD)
	m.G0 = aY + 16
	s1 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*uint32)(unsafe.Add(a, uint32(b)+420)) = uint32(wh)
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = s1
	s2 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	s3 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	s4 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = s4
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = s3
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = s2
	bM = *(*int32)(unsafe.Add(a, uint32(E)+40))
	if bM == 0 {
		goto fj
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = s7
	s8 = Fn9245(m, e, b+416, 24)
	a = m.M
	s9 = m.ExcPending
	if s9 != 0 {
		goto a
	}
	if s8 != 24 {
		goto at
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	ta = Fn9245(m, e, bM+16, f0)
	a = m.M
	tb = m.ExcPending
	if tb != 0 {
		goto a
	}
	if ta == f0 {
		goto o
	}
at:
	if s != 0 {
		goto fk
	}
fl:
	te = Fn9235(m, e, 3)
	a = m.M
	tf = m.ExcPending
	if tf != 0 {
		goto a
	}
	tg = *(*int32)(unsafe.Add(a, uint32(E)+48))
	th = *(*int32)(unsafe.Add(a, uint32(l0)))
	f1 = 16
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = th + f1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = tg + f1
	ti = Fn11852(m, l3, 0, 9276463, b+128)
	a = m.M
	tj = m.ExcPending
	if tj != 0 {
		goto a
	}
	if q != 0 {
		F = q
		goto e
	}
	goto f
fg:
	sO = Fn9235(m, o, 3)
	a = m.M
	sP = m.ExcPending
	if sP != 0 {
		goto a
	}
	goto fh
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fZ
	sV = Fn11852(m, l3, 0, 9276391, b+160)
	a = m.M
	sW = m.ExcPending
	if sW != 0 {
		goto a
	}
	if q != 0 {
		F = q
		goto e
	}
	goto f
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = 0
	s5 = Fn9245(m, e, b+416, 24)
	a = m.M
	s6 = m.ExcPending
	if s6 != 0 {
		goto a
	}
	if s5 != 24 {
		goto at
	}
	goto o
fk:
	tc = Fn9235(m, o, 3)
	a = m.M
	td = m.ExcPending
	if td != 0 {
		goto a
	}
	goto fl
an:
	ts = *(*int32)(unsafe.Add(a, uint32(e)+104))
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if f4 != 0 {
		goto fm
	}
fn:
	if q != 0 {
		goto fo
	}
fp:
	gh = 0
	ud = Fn9253(m, e, gh, gh)
	a = m.M
	ue = m.ExcPending
	if ue != 0 {
		goto a
	}
	gi = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if gi != 0 {
		goto fq
	}
fr:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	ac = Fn4898(m, l0, e, b+388)
	a = m.M
	ug = m.ExcPending
	if ug != 0 {
		goto a
	}
	if ac == 0 {
		goto fs
	}
	uq = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ur = Fn9245(m, e, ac+16, uq)
	a = m.M
	us = m.ExcPending
	if us != 0 {
		goto a
	}
	ut = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if uint32(ut-16) <= 2 {
		goto ft
	}
fu:
	ux = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+4)))
	if ux&64 != 0 {
		goto au
	}
	uy = *(*int32)(unsafe.Add(a, uint32(ac)))
	gj = uy - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gj
	if gj != 0 {
		goto au
	}
	Fn9443(m, ac)
	a = m.M
	uz = m.ExcPending
	if uz != 0 {
		goto a
	}
au:
	uA = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = uA
	uB = Fn9245(m, e, b+368, 4)
	a = m.M
	uC = m.ExcPending
	if uC != 0 {
		goto a
	}
	uD = Fn9245(m, e, 9131599, 4)
	a = m.M
	uE = m.ExcPending
	if uE != 0 {
		goto a
	}
	gk = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if fC&base.B2i32(gk != 0) != 0 {
		goto fv
	}
fw:
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if gl != 0 {
		goto fx
	}
fy:
	if s != 0 {
		goto fz
	}
fA:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = qr
	uL = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+228)))
	uM = uL & 65527
	*(*uint16)(unsafe.Add(a, uint32(l0)+228)) = uint16(uM)
	gm = 0
	uN = Fn9253(m, e, gm, gm)
	a = m.M
	uO = m.ExcPending
	if uO != 0 {
		goto a
	}
	uP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+228)))
	if uP&16 != 0 {
		goto fB
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	gn = 0
	bP = Fn9269(m, uQ+16, 8994876, 26, gn, gn)
	a = m.M
	uR = m.ExcPending
	if uR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = bP
	if bP == 0 {
		goto fC
	}
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if gp&1048576 != 0 {
		goto fD
	}
	if gp&2097152 != 0 {
		goto fE
	}
	vu = Fn9258(m, e, bP, -1, 0)
	a = m.M
	vv = m.ExcPending
	if vv != 0 {
		goto a
	}
	vw = Fn9235(m, e, 3)
	a = m.M
	vx = m.ExcPending
	if vx != 0 {
		goto a
	}
	vy = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	bR = vy
B:
	gq = 0
	vz = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	vA = Fn9253(m, bR, vz, gq)
	a = m.M
	vB = m.ExcPending
	if vB != 0 {
		goto a
	}
	if vA != -1 {
		t = gq
		goto c
	}
	vC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vC + 16
	vD = Fn11852(m, l3, 0, 9276189, b+48)
	a = m.M
	vE = m.ExcPending
	if vE != 0 {
		goto a
	}
	goto n
fc:
	tm = Fn9235(m, o, 3)
	a = m.M
	tn = m.ExcPending
	if tn != 0 {
		goto a
	}
	goto fd
fm:
	tt = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bN = tt
	aC = ts
	f5 = f4 * 24
fF:
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(bN+8))))
	if tu == 0 {
		bO = aC
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(bN)))
	tv = int32(*(*uint8)(unsafe.Add(a, uint32(r)+106)))
	if tv&28 != 0 {
		bO = aC
		goto p
	}
	cG = *(*int32)(unsafe.Add(a, uint32(r)+68))
	if cG != 0 {
		goto fG
	}
	f6 = Fn4876(m, r, 0)
	a = m.M
	tz = m.ExcPending
	if tz != 0 {
		goto a
	}
	f7 = 0
	tA = Fn4878(m, r, f7, f7)
	a = m.M
	tB = m.ExcPending
	if tB != 0 {
		goto a
	}
	if tA == -1 {
		goto fH
	}
	if f6 != 0 {
		ga = f6
		goto av
	}
	if s != 0 {
		goto fI
	}
fJ:
	tM = Fn9235(m, e, 3)
	a = m.M
	tN = m.ExcPending
	if tN != 0 {
		goto a
	}
	tO = *(*int32)(unsafe.Add(a, uint32(r)+48))
	tP = *(*int32)(unsafe.Add(a, uint32(l0)))
	f9 = 16
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = tP + f9
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = tO + f9
	tQ = Fn11852(m, l3, 0, 9276243, b+96)
	a = m.M
	tR = m.ExcPending
	if tR != 0 {
		goto a
	}
	if q != 0 {
		F = q
		goto e
	}
	goto f
p:
	gf = 24
	gg = f5 - gf
	if gg != 0 {
		bN = bN + gf
		aC = bO
		f5 = gg
		goto fF
	}
	goto fn
av:
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = aC
	*(*int32)(unsafe.Add(a, uint32(r)+52)) = aC
	gb = *(*int32)(unsafe.Add(a, uint32(r)+8))
	tS = Fn9258(m, ga, e, gb, b+412)
	a = m.M
	tT = m.ExcPending
	if tT != 0 {
		goto a
	}
	if tS == -1 {
		goto fK
	}
	t2 = int32(*(*uint16)(unsafe.Add(a, uint32(r)+106)))
	t3 = t2 & 65533
	*(*uint16)(unsafe.Add(a, uint32(r)+106)) = uint16(t3)
	t4 = *(*int32)(unsafe.Add(a, uint32(r)+68))
	if t4 != 0 {
		goto fL
	}
fM:
	ge = aC + gb
	t5 = *(*int32)(unsafe.Add(a, uint32(r)+72))
	switch t5 - 1 {
	case 0:
		goto aw
	case 1:
		goto fN
	default:
		bO = ge
		goto p
	}
fG:
	tw = *(*int32)(unsafe.Add(a, uint32(r)+60))
	tx = Fn9253(m, cG, tw, 0)
	a = m.M
	ty = m.ExcPending
	if ty != 0 {
		goto a
	}
	ga = cG
	goto av
fH:
	if s != 0 {
		goto fO
	}
fP:
	tE = Fn9235(m, e, 3)
	a = m.M
	tF = m.ExcPending
	if tF != 0 {
		goto a
	}
	tG = *(*int32)(unsafe.Add(a, uint32(r)+48))
	tH = *(*int32)(unsafe.Add(a, uint32(l0)))
	f8 = 16
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = tH + f8
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = tG + f8
	tI = Fn11852(m, l3, 0, 9276243, b+80)
	a = m.M
	tJ = m.ExcPending
	if tJ != 0 {
		goto a
	}
	if q != 0 {
		F = q
		goto e
	}
	goto f
fO:
	tC = Fn9235(m, o, 3)
	a = m.M
	tD = m.ExcPending
	if tD != 0 {
		goto a
	}
	goto fP
fI:
	tK = Fn9235(m, o, 3)
	a = m.M
	tL = m.ExcPending
	if tL != 0 {
		goto a
	}
	goto fJ
fK:
	if s != 0 {
		goto fQ
	}
fR:
	tW = Fn9235(m, e, 3)
	a = m.M
	tX = m.ExcPending
	if tX != 0 {
		goto a
	}
	tY = *(*int32)(unsafe.Add(a, uint32(r)+48))
	tZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	gc = 16
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = tZ + gc
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = tY + gc
	t0 = Fn11852(m, l3, 0, 9276044, b+112)
	a = m.M
	t1 = m.ExcPending
	if t1 != 0 {
		goto a
	}
	if q != 0 {
		F = q
		goto e
	}
	goto f
fQ:
	tU = Fn9235(m, o, 3)
	a = m.M
	tV = m.ExcPending
	if tV != 0 {
		goto a
	}
	goto fR
fL:
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(r)+60)) = gd
	*(*int32)(unsafe.Add(a, uint32(r)+68)) = gd
	goto fM
aw:
	*(*int32)(unsafe.Add(a, uint32(r)+72)) = 0
	bO = ge
	goto p
fN:
	t6 = *(*int32)(unsafe.Add(a, uint32(r)+76))
	if t6 != 0 {
		goto C
	}
	cH = *(*int32)(unsafe.Add(a, uint32(r)+64))
	t7 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if cH == t7 {
		goto C
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if cH == t8 {
		goto C
	}
	t9 = Fn9235(m, cH, 3)
	a = m.M
	ua = m.ExcPending
	if ua != 0 {
		goto a
	}
C:
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = 0
	goto aw
fo:
	ub = Fn9235(m, q, 3)
	a = m.M
	uc = m.ExcPending
	if uc != 0 {
		goto a
	}
	goto fp
fq:
	Fn9443(m, gi)
	a = m.M
	uf = m.ExcPending
	if uf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = 0
	goto fr
fs:
	uh = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = uh
	ui = Fn11852(m, l3, 0, 8574298, b+16)
	a = m.M
	uj = m.ExcPending
	if uj != 0 {
		goto a
	}
	uk = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Fn9443(m, uk)
	a = m.M
	ul = m.ExcPending
	if ul != 0 {
		goto a
	}
	if s != 0 {
		goto fS
	}
fT:
	uo = Fn9235(m, e, 3)
	a = m.M
	up = m.ExcPending
	if up != 0 {
		goto a
	}
	t = A
	goto c
fS:
	um = Fn9235(m, o, 3)
	a = m.M
	un = m.ExcPending
	if un != 0 {
		goto a
	}
	goto fT
ft:
	uu = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = uu
	uv = Fn9245(m, e, b+368, 4)
	a = m.M
	uw = m.ExcPending
	if uw != 0 {
		goto a
	}
	goto fu
fv:
	uF = Fn9235(m, gk, 3)
	a = m.M
	uG = m.ExcPending
	if uG != 0 {
		goto a
	}
	goto fw
fx:
	if fB != 0 {
		goto fU
	}
fV:
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = 0
	goto fy
fU:
	uH = Fn9235(m, gl, 3)
	a = m.M
	uI = m.ExcPending
	if uI != 0 {
		goto a
	}
	goto fV
fz:
	uJ = Fn9235(m, o, 3)
	a = m.M
	uK = m.ExcPending
	if uK != 0 {
		goto a
	}
	goto fA
fB:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = e
	bR = e
	goto B
fC:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = e
	uS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = uS + 16
	uT = Fn11852(m, l3, 4096, 8753054, b+32)
	a = m.M
	uU = m.ExcPending
	if uU != 0 {
		goto a
	}
	t = A
	goto c
fD:
	uV = Fn11261(m)
	a = m.M
	uW = m.ExcPending
	if uW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = uV
	Fn9577(m, b+368, 8424730, 6, 31)
	a = m.M
	uX = m.ExcPending
	if uX != 0 {
		goto a
	}
	uY = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	uZ = int32(*(*uint16)(unsafe.Add(a, uint32(uY)+64)))
	bQ = Fn9154(m, 8791753, b+368, uZ&1)
	a = m.M
	u0 = m.ExcPending
	if u0 != 0 {
		goto a
	}
	u1 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	Fn11322(m, u1)
	a = m.M
	u2 = m.ExcPending
	if u2 != 0 {
		goto a
	}
	if bQ == 0 {
		goto fW
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	Fn9160(m, u6+24, bQ)
	a = m.M
	u7 = m.ExcPending
	if u7 != 0 {
		goto a
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	u9 = Fn9258(m, e, u8, -1, 0)
	a = m.M
	va = m.ExcPending
	if va != 0 {
		goto a
	}
	vb = Fn9161(m, bQ)
	a = m.M
	vc = m.ExcPending
	if vc != 0 {
		goto a
	}
	Fn9162(m, bQ)
	a = m.M
	vd = m.ExcPending
	if vd != 0 {
		goto a
	}
	ve = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	vf = Fn9235(m, ve, 3)
	a = m.M
	vg = m.ExcPending
	if vg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = e
	bR = e
	goto B
fW:
	u3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u3 + 16
	u4 = Fn11852(m, l3, 4096, 8993030, b - -64)
	a = m.M
	u5 = m.ExcPending
	if u5 != 0 {
		goto a
	}
	t = A
	goto c
fE:
	vh = int32(*(*uint16)(unsafe.Add(a, uint32(bP)+64)))
	cI = Fn9154(m, 8510280, 0, vh&1)
	a = m.M
	vi = m.ExcPending
	if vi != 0 {
		goto a
	}
	vj = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	Fn9160(m, vj+24, cI)
	a = m.M
	vk = m.ExcPending
	if vk != 0 {
		goto a
	}
	vl = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	vm = Fn9258(m, e, vl, -1, 0)
	a = m.M
	vn = m.ExcPending
	if vn != 0 {
		goto a
	}
	vo = Fn9161(m, cI)
	a = m.M
	vp = m.ExcPending
	if vp != 0 {
		goto a
	}
	Fn9162(m, cI)
	a = m.M
	vq = m.ExcPending
	if vq != 0 {
		goto a
	}
	vr = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	vs = Fn9235(m, vr, 3)
	a = m.M
	vt = m.ExcPending
	if vt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = e
	bR = e
	goto B
a6:
	vO = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+8)))
	if vO == 0 {
		goto ax
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aZ)))
	vP = *(*int32)(unsafe.Add(a, uint32(cL)+68))
	if vP == 0 {
		goto ax
	}
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(cL)+60)) = gv
	*(*int32)(unsafe.Add(a, uint32(cL)+68)) = gv
ax:
	gw = aZ + 24
	goto a7
}
func Fn7188(m *base.Module, l0 int32, l1 int32) {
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
	ok = Fn9553(m, di, b+12, gd)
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
	Fn9530(m, bG, bF, 0, bH, bE)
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
	os = Fn11286(m, bn)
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
	Fn9538(m, 3, 8811411, 0)
	a = m.M
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	aB = b
	goto k
bD:
	gb = 1
	Fn9529(m, gb, 3)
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
	gf = Fn9547(m, dj, ge)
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
	Fn9538(m, 2, 8811452, 0)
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
	oz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gi)>>3)&28)+uint32(_consts[21])))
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
	oC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gr)>>3)&28)+uint32(_consts[22])))
	if int32(uint32(oC)>>(uint(gr)%32))&1 == 0 {
		goto C
	}
B:
	oD = *(*int32)(unsafe.Add(a, _consts[23]))
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(oD)+27)))
	if oE&2 != 0 {
		goto bO
	}
	c = Fn10057(m)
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
	v2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(my)>>3)&28)+uint32(_consts[21])))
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
	v5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(mH)>>3)&28)+uint32(_consts[22])))
	if int32(uint32(v5)>>(uint(mH)%32))&1 == 0 {
		Q = P
		goto d
	}
al:
	v6 = *(*int32)(unsafe.Add(a, _consts[24]))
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
	wb = Fn28009(m, c0+16, Y+16, mP)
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
	bA = Fn9465(m)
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
	wn = Fn11292(m, c, Y, w)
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
	bk = Fn11648(m, nQ)
	a = m.M
	xo = m.ExcPending
	if xo != 0 {
		goto a
	}
	xp = *(*int32)(unsafe.Add(a, uint32(g)+12))
	xq = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	f5 = Fn11788(m, nN, xp, 9006627, 1, bk+16, xq)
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
	Fn9443(m, bk)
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
	xv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(nV)>>3)&28)+uint32(_consts[21])))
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
	xy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(n3)>>3)&28)+uint32(_consts[22])))
	if int32(uint32(xy)>>(uint(n3)%32))&1 == 0 {
		aP = aA
		goto u
	}
ao:
	xz = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if xz == 10 {
		goto cf
	}
	bD = Fn9465(m)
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
	xI = Fn28009(m, de+16, u+16, n8)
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
	xN = Fn11292(m, c, u, J)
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
	Fn9443(m, u)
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
	bi = Fn11648(m, m1)
	a = m.M
	wK = m.ExcPending
	if wK != 0 {
		goto a
	}
	wL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	wM = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	ai = Fn11788(m, mX, wL, 9006627, 1, bi+16, wM)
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
	Fn9443(m, bi)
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
	wR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(nt)>>3)&28)+uint32(_consts[21])))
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
	wU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(nB)>>3)&28)+uint32(_consts[22])))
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
	rE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(iZ)>>3)&28)+uint32(_consts[21])))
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
	rH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i8)>>3)&28)+uint32(_consts[22])))
	if int32(uint32(rH)>>(uint(i8)%32))&1 == 0 {
		N = L
		goto e
	}
as:
	rI = *(*int32)(unsafe.Add(a, _consts[24]))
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
	rN = Fn28009(m, ce+16, X+16, jg)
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
	rX = Fn11292(m, c, X, cg)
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
	Fn11805(m, d+16)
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
	Fn9538(m, 3, 8606057, 0)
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
	oA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gm)>>3)&28)+uint32(_consts[22])))
	if int32(uint32(oA)>>(uint(gm)%32))&1 == 0 {
		goto C
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(gl+18))))
	oB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gn)>>3)&28)+uint32(_consts[22])))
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
	aQ = Fn10026(m)
	a = m.M
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	oG = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = oG
	Fn11878(m, 0, 8403329, b)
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
	Fn9443(m, aQ)
	a = m.M
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	aB = b
	goto k
cS:
	Fn28045(m, aQ)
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
	qp = Fn28009(m, b0+16, B+16, hQ)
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
	qx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hV)>>3)&28)+uint32(_consts[21])))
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
	qA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(h4)>>3)&28)+uint32(_consts[22])))
	if int32(uint32(qA)>>(uint(h4)%32))&1 == 0 {
		K = y
		goto f
	}
ax:
	qB = *(*int32)(unsafe.Add(a, _consts[24]))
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
	bt = Fn9465(m)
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
	qH = Fn11292(m, c, B, h)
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
	pL = Fn28009(m, bT+16, aD+16, ho)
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
	a2 = Fn9465(m)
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
	pb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gV)>>3)&28)+uint32(_consts[21])))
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
	pe = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g3)>>3)&28)+uint32(_consts[22])))
	if int32(uint32(pe)>>(uint(g3)%32))&1 == 0 {
		al = ak
		goto m
	}
aB:
	pf = *(*int32)(unsafe.Add(a, _consts[24]))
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
	pk = Fn28009(m, bR+16, D+16, hb)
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
	bp = Fn9465(m)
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
	pD = Fn11292(m, c, D, v)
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
	oR = Fn28009(m, bM+16, S+16, gz)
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
	oU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gD)>>3)&28)+uint32(_consts[21])))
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
	oX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gL)>>3)&28)+uint32(_consts[22])))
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
	o0 = *(*int32)(unsafe.Add(a, _consts[24]))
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
	bo = Fn9465(m)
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
	Fn11805(m, bN)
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
	Fn11878(m, gS, 8534826, gS)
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
	oV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gH)>>3)&28)+uint32(_consts[22])))
	if int32(uint32(oV)>>(uint(gH)%32))&1 == 0 {
		T = R
		goto i
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(gG+18))))
	oW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gI)>>3)&28)+uint32(_consts[22])))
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
	Fn11878(m, hi, 8534826, hi)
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
	pc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gZ)>>3)&28)+uint32(_consts[22])))
	if int32(uint32(pc)>>(uint(gZ)%32))&1 == 0 {
		al = ak
		goto m
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(gY+18))))
	pd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g0)>>3)&28)+uint32(_consts[22])))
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
	a1 = Fn9465(m)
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
	Fn11805(m, b+16)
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
	x = Fn11788(m, g+16, pT, 9006627, 1, aD+16, pU)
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
	pW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ht)>>3)&28)+uint32(_consts[21])))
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
	pZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hB)>>3)&28)+uint32(_consts[22])))
	if int32(uint32(pZ)>>(uint(hB)%32))&1 == 0 {
		aE = ab
		goto v
	}
aL:
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if p0 == 10 {
		goto dQ
	}
	br = Fn9465(m)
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
	p9 = Fn28009(m, bX+16, x+16, hG)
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
	qe = Fn11292(m, c, x, s)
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
	Fn9443(m, x)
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
	pX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hx)>>3)&28)+uint32(_consts[22])))
	if int32(uint32(pX)>>(uint(hx)%32))&1 == 0 {
		aE = ab
		goto v
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(hw+18))))
	pY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hy)>>3)&28)+uint32(_consts[22])))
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
	p4 = Fn11774(m, x)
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
	Fn11805(m, bY)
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
	z = Fn11788(m, g+16, qJ, 9006627, 1, B+16, qK)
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
	qM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ia)>>3)&28)+uint32(_consts[21])))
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
	qP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ij)>>3)&28)+uint32(_consts[22])))
	if int32(uint32(qP)>>(uint(ij)%32))&1 == 0 {
		aG = y
		goto w
	}
aO:
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if qQ == 10 {
		goto d4
	}
	bu = Fn9465(m)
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
	qZ = Fn28009(m, b5+16, z+16, io)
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
	q4 = Fn11292(m, c, z, h)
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
	Fn9443(m, z)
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
	a4 = Fn9465(m)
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
	qy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(h0)>>3)&28)+uint32(_consts[22])))
	if int32(uint32(qy)>>(uint(h0)%32))&1 == 0 {
		K = y
		goto f
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(hZ+18))))
	qz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(h1)>>3)&28)+uint32(_consts[22])))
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
	qN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ie)>>3)&28)+uint32(_consts[22])))
	if int32(uint32(qN)>>(uint(ie)%32))&1 == 0 {
		aG = y
		goto w
	}
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(id+18))))
	qO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ig)>>3)&28)+uint32(_consts[22])))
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
	qU = Fn11774(m, z)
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
	Fn11805(m, b6)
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
	vt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(l9)>>3)&28)+uint32(_consts[21])))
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
	vw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(mh)>>3)&28)+uint32(_consts[22])))
	if int32(uint32(vw)>>(uint(mh)%32))&1 == 0 {
		ao = am
		goto j
	}
aS:
	vx = *(*int32)(unsafe.Add(a, _consts[24]))
	fu = *(*int32)(unsafe.Add(a, uint32(vx)+88))
	if fu != G {
		goto eo
	}
ep:
	mm = 0
	Fn11878(m, mm, 8534826, mm)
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
	uM = Fn28009(m, cK+16, aL+16, lD)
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
	tQ = Fn28009(m, cz+16, C+16, kR)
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
	tW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kY)>>3)&28)+uint32(_consts[21])))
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
	tZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k7)>>3)&28)+uint32(_consts[22])))
	if int32(uint32(tZ)>>(uint(k7)%32))&1 == 0 {
		O = A
		goto g
	}
aZ:
	t0 = *(*int32)(unsafe.Add(a, _consts[24]))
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
	t6 = Fn11292(m, c, C, cC)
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
	ba = Fn11648(m, km)
	a = m.M
	s7 = m.ExcPending
	if s7 != 0 {
		goto a
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	s9 = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	eP = Fn11788(m, kj, s8, 9006627, 1, ba+16, s9)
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
	Fn9443(m, ba)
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
	te = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kr)>>3)&28)+uint32(_consts[21])))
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
	th = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kz)>>3)&28)+uint32(_consts[22])))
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
	tp = Fn28009(m, cv+16, k+16, kD)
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
	tA = Fn11292(m, c, k, av)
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
	Fn9443(m, k)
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
	a8 = Fn11648(m, ju)
	a = m.M
	sk = m.ExcPending
	if sk != 0 {
		goto a
	}
	sl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	sm = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ae = Fn11788(m, jq, sl, 9006627, 1, a8+16, sm)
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
	Fn9443(m, a8)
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
	sr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jW)>>3)&28)+uint32(_consts[21])))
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
	su = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j4)>>3)&28)+uint32(_consts[22])))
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
	ri = Fn28009(m, b8+16, V+16, iz)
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
	rj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(iG)>>3)&28)+uint32(_consts[21])))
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
	rm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(iO)>>3)&28)+uint32(_consts[22])))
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
	rp = *(*int32)(unsafe.Add(a, _consts[24]))
	eg = *(*int32)(unsafe.Add(a, uint32(rp)+88))
	if eg != V {
		goto fi
	}
fj:
	iT = 0
	Fn11878(m, iT, 8534826, iT)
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
	rk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(iK)>>3)&28)+uint32(_consts[22])))
	if int32(uint32(rk)>>(uint(iK)%32))&1 == 0 {
		W = U
		goto h
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(iJ+18))))
	rl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(iL)>>3)&28)+uint32(_consts[22])))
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
	Fn11806(m, cb)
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
	rB = *(*int32)(unsafe.Add(a, _consts[25]))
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
	Fn9647(m, em, a7)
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
	rF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i4)>>3)&28)+uint32(_consts[22])))
	if int32(uint32(rF)>>(uint(i4)%32))&1 == 0 {
		N = L
		goto e
	}
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(i3+18))))
	rG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i5)>>3)&28)+uint32(_consts[22])))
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
	Fn9443(m, eN)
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
	sE = Fn28009(m, co+16, j+16, j9)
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
	sP = Fn11292(m, c, j, ar)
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
	r4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jx)>>3)&28)+uint32(_consts[21])))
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
	r7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jG)>>3)&28)+uint32(_consts[22])))
	if int32(uint32(r7)>>(uint(jG)%32))&1 == 0 {
		goto s
	}
bd:
	r8 = *(*int32)(unsafe.Add(a, _consts[24]))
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
	ad = Fn11788(m, jq, sa, 9006627, 1, E+16, aI)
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
	sc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jL)>>3)&28)+uint32(_consts[21])))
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
	sf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jT)>>3)&28)+uint32(_consts[22])))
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
	r5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jC)>>3)&28)+uint32(_consts[22])))
	if int32(uint32(r5)>>(uint(jC)%32))&1 == 0 {
		goto s
	}
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(jB+18))))
	r6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jD)>>3)&28)+uint32(_consts[22])))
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
	sd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jP)>>3)&28)+uint32(_consts[22])))
	if int32(uint32(sd)>>(uint(jP)%32))&1 == 0 {
		goto J
	}
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(jO+18))))
	se = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jQ)>>3)&28)+uint32(_consts[22])))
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
	ss = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j0)>>3)&28)+uint32(_consts[22])))
	if int32(uint32(ss)>>(uint(j0)%32))&1 == 0 {
		goto I
	}
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(jZ+18))))
	st = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j1)>>3)&28)+uint32(_consts[22])))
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
	sS = *(*int32)(unsafe.Add(a, _consts[25]))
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
	Fn9443(m, j)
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
	Fn9647(m, eL, ar)
	a = m.M
	sR = m.ExcPending
	if sR != 0 {
		goto a
	}
	goto bg
fD:
	sz = Fn11774(m, j)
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
	Fn11806(m, cq)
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
	s5 = Fn11788(m, kj, s4, 9006627, 1, bw+16, kp)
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
	tf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kv)>>3)&28)+uint32(_consts[22])))
	if int32(uint32(tf)>>(uint(kv)%32))&1 == 0 {
		aJ = at
		goto x
	}
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(ku+18))))
	tg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kw)>>3)&28)+uint32(_consts[22])))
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
	tD = *(*int32)(unsafe.Add(a, _consts[25]))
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
	Fn9443(m, k)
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
	Fn9647(m, eV, av)
	a = m.M
	tC = m.ExcPending
	if tC != 0 {
		goto a
	}
	goto bh
eT:
	tk = Fn11774(m, k)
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
	Fn11806(m, cx)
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
	q = Fn11788(m, g+16, t8, 9006627, 1, C+16, t9)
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
	ub = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ld)>>3)&28)+uint32(_consts[21])))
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
	ue = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ll)>>3)&28)+uint32(_consts[22])))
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
	um = Fn28009(m, cG+16, q+16, lp)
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
	ux = Fn11292(m, c, q, aw)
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
	Fn9443(m, q)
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
	tX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k3)>>3)&28)+uint32(_consts[22])))
	if int32(uint32(tX)>>(uint(k3)%32))&1 == 0 {
		O = A
		goto g
	}
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(k2+18))))
	tY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k4)>>3)&28)+uint32(_consts[22])))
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
	uc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lh)>>3)&28)+uint32(_consts[22])))
	if int32(uint32(uc)>>(uint(lh)%32))&1 == 0 {
		aK = A
		goto y
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(lg+18))))
	ud = *(*int32)(unsafe.Add(a, uint32(int32(uint32(li)>>3)&28)+uint32(_consts[22])))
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
	uA = *(*int32)(unsafe.Add(a, _consts[25]))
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
	Fn9443(m, q)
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
	Fn9647(m, fe, aw)
	a = m.M
	uz = m.ExcPending
	if uz != 0 {
		goto a
	}
	goto bn
gg:
	uh = Fn11774(m, q)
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
	Fn11806(m, cI)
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
	r = Fn11788(m, g+16, uS, 9006627, 1, aL+16, uT)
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
	uV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lK)>>3)&28)+uint32(_consts[21])))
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
	uY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lS)>>3)&28)+uint32(_consts[22])))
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
	u6 = Fn28009(m, cP+16, r+16, lW)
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
	vh = Fn11292(m, c, r, ax)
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
	Fn9443(m, r)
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
	uW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lO)>>3)&28)+uint32(_consts[22])))
	if int32(uint32(uW)>>(uint(lO)%32))&1 == 0 {
		aM = ag
		goto z
	}
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(lN+18))))
	uX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lP)>>3)&28)+uint32(_consts[22])))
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
	vk = *(*int32)(unsafe.Add(a, _consts[25]))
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
	Fn9443(m, r)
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
	Fn9647(m, fr, ax)
	a = m.M
	vj = m.ExcPending
	if vj != 0 {
		goto a
	}
	goto br
gI:
	u1 = Fn11774(m, r)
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
	Fn11806(m, cR)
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
	vu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(md)>>3)&28)+uint32(_consts[22])))
	if int32(uint32(vu)>>(uint(md)%32))&1 == 0 {
		ao = am
		goto j
	}
	me = int32(*(*uint8)(unsafe.Add(a, uint32(mc+18))))
	vv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(me)>>3)&28)+uint32(_consts[22])))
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
	vD = Fn28009(m, cU+16, G+16, mq)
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
	vV = Fn11292(m, c, G, cX)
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
	vY = *(*int32)(unsafe.Add(a, _consts[25]))
	if vY == 0 {
		goto ha
	}
	e = l1
	f = -1
	d = b
	goto b
hd:
	Fn9647(m, fE, bg)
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
	Fn11806(m, cW)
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
	v3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(mD)>>3)&28)+uint32(_consts[22])))
	if int32(uint32(v3)>>(uint(mD)%32))&1 == 0 {
		Q = P
		goto d
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(mC+18))))
	v4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(mE)>>3)&28)+uint32(_consts[22])))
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
	bh = Fn9465(m)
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
	Fn9443(m, f3)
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
	bB = Fn9465(m)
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
	w6 = Fn28009(m, c8+16, t+16, nH)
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
	xb = Fn11292(m, c, t, H)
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
	wu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(m4)>>3)&28)+uint32(_consts[21])))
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
	wx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(nd)>>3)&28)+uint32(_consts[22])))
	if int32(uint32(wx)>>(uint(nd)%32))&1 == 0 {
		goto t
	}
bA:
	wy = *(*int32)(unsafe.Add(a, _consts[24]))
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
	ah = Fn11788(m, mX, wA, 9006627, 1, I+16, aO)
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
	wC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ni)>>3)&28)+uint32(_consts[21])))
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
	wF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(nq)>>3)&28)+uint32(_consts[22])))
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
	wv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(m9)>>3)&28)+uint32(_consts[22])))
	if int32(uint32(wv)>>(uint(m9)%32))&1 == 0 {
		goto t
	}
	na = int32(*(*uint8)(unsafe.Add(a, uint32(m8+18))))
	ww = *(*int32)(unsafe.Add(a, uint32(int32(uint32(na)>>3)&28)+uint32(_consts[22])))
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
	wD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(nm)>>3)&28)+uint32(_consts[22])))
	if int32(uint32(wD)>>(uint(nm)%32))&1 == 0 {
		goto K
	}
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(nl+18))))
	wE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(nn)>>3)&28)+uint32(_consts[22])))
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
	wS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(nx)>>3)&28)+uint32(_consts[22])))
	if int32(uint32(wS)>>(uint(nx)%32))&1 == 0 {
		goto E
	}
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(nw+18))))
	wT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ny)>>3)&28)+uint32(_consts[22])))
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
	w1 = Fn11774(m, t)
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
	Fn11805(m, c9)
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
	xm = Fn11788(m, nN, xl, 9006627, 1, bC+16, nT)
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
	xw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(nZ)>>3)&28)+uint32(_consts[22])))
	if int32(uint32(xw)>>(uint(nZ)%32))&1 == 0 {
		aP = aA
		goto u
	}
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(nY+18))))
	xx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(n0)>>3)&28)+uint32(_consts[22])))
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
	xD = Fn11774(m, u)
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
	Fn11805(m, df)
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
func Fn9379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn11355(m *base.Module, l0 int32) int32 {
	var a, b int32
	if l0&4 != 0 {
		a = 8789122
	} else {
		a = 8907126
	}
	if l0&1 != 0 {
		b = 8970458
	} else {
		b = a
	}
	return b
}
func Fn20491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) {
	a := m.M
	var aV, B, fd, b, d, fe, ff, fg, fh, b9, fi, ca, fj, fk, cb, cc int32
	var fl, aW, cd, aX, aY, fm, fn, fo, ce, fp, cf, fq, fr, fs, cg, ch int32
	var aq, ft, ci, cj, ck, cl, fu, aZ, fv, fw, fx, cm, fy, fz, fA, X int32
	var P, fB, cn, fC, fD, fE, fF, fG, co, x, a0, fH, fI, cp, fJ, fK int32
	var cq, fL, fM, fN, fO, cr, cs, ct, a1, cu, fP, cv, cw, a2, fQ, fR int32
	var y, fS, fT, fU, fV, fW, fX, ar, fY, cx, as, fZ, cy, a3, cz, cA int32
	var f0, a4, cB, cC, f1, cD, e, p, q, J, f2, z, C, a5, a6, a7 int32
	var a8, a9, ba, bb, K, L, f3, D, E, f4, f5, f6, f7, f8, cE, f9 int32
	var cF, ga, bc, r, gb, gc, gd, ge, gf, at, gg, gh, gi, cG, cH, gj int32
	var Y, cI, cJ, au, gk, bd, be, bf, cK, gl, gm, cL, av, bg, cM, gn int32
	var gp, cN, cO, bh, cP, cQ, cR, bi, cS, gq, gr, cT, cU, cV, cW, cX int32
	var cY, cZ, aw, gs, gt, bj, bk, bl, c0, gu, gv, c1, c2, bm, c3, c4 int32
	var c5, gw, gx, gy, c6, c7, c8, c9, da, db, Q, gz, gA, gB, dc, gC int32
	var gD, R, gE, dd, de, gF, gG, df, gH, gI, gJ, s, gK, gL, dg, dh int32
	var di, gM, gN, bn, gO, dj, gP, gQ, gR, ax, gS, dk, dl, gT, gU, gV int32
	var gW, gX, gY, N, ay, dm, bo, bp, dn, gZ, do, g0, dp, bq, dq, dr int32
	var g1, ds, g2, dt, Z, du, dv, dw, br, dx, dy, g3, g4, g5, g6, c int32
	var dz, dA, dB, dC, g7, g8, bs, bt, bu, g9, dD, ha, hb, hc, hd, he int32
	var hf, hg, hh, bv, hi, F, S, G, H, bw, hj, dE, hk, dF, hl, hm int32
	var hn, ho, dG, az, hp, hq, hr, dH, hs, ht, bx, hu, hv, hw, hx, dI int32
	var hy, aA, hz, dJ, dK, hA, hB, hC, hD, dL, hE, hF, hG, aa, hH, dM int32
	var hI, dN, dO, by, hJ, aB, hK, dP, dQ, bz, dR, dS, hL, dT, dU, dV int32
	var ab, ac, aC, aD, hM, bA, dW, dX, ad, hN, hO, hP, hQ, bB, dY, dZ int32
	var hR, hS, hT, d0, bC, hU, O, aE, d1, d2, bD, ae, T, bE, bF, d3 int32
	var d4, hV, hW, hX, aF, hY, hZ, d5, h0, h1, h2, bG, bH, bI, d6, h3 int32
	var h4, d7, d8, d9, h5, h6, h7, h8, h9, ia, ea, ib, ic, id, ie, ig int32
	var ih, eb, bJ, ec, ii, ij, ik, ed, ee, af, aG, ef, eg, eh, bK, il int32
	var ei, ej, ek, bL, el, im, em, en, eo, in, io, ip, ag, aH, iq, ir int32
	var bM, ep, aI, eq, er, es, is, et, eu, it, ev, bN, bO, ew, ex, ey int32
	var iu, ez, eA, aJ, eB, eC, eD, bP, eE, eF, iv, bQ, iw, ix, bR, eG int32
	var iy, iz, bS, eH, aK, iA, iB, eI, eJ, bT, iC, eK, iD, eL, iE, aL int32
	var iF, bU, eM, iG, eN, iH, eO, iI, eP, aM, A, iJ, iK, iL, U, eQ int32
	var iM, iN, eR, iO, iP, iQ, iR, bV, bW, bX, eS, eT, iS, iT, eU, bY int32
	var eV, iU, iV, eW, iW, eX, aN, eY, iX, iY, bZ, iZ, i0, i1, i2, i3 int32
	var aO, i4, eZ, e0, i5, i6, i7, i8, aP, I, i9, ja, jb, jc, jd, je int32
	var e1, e2, jf, e3, e4, jg, jh, b0, ji, jj, jk, jl, jm, jn, jo, jp int32
	var jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, e5, e6, jB, jC, jD int32
	var jE, jF, jG, jH, jI, jJ, jK, aQ, aR, ah, ai, aj, ak, al, am, V int32
	var jL, o, h, i, j, k, l, n, aS, jM, b1, aT, jN, an, e7, e8 int32
	var e9, b2, W, b3, jO, jP, fa, v, t, u, w, g, f, jQ, jR, jS int32
	var jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8 int32
	var j9 int32
	var b4, b5, b6, fb, aU, b7, fc, b8, ao, ap int64
	_, _, _, _, _, _ = fL, gE, jd, ju, j4, j6
	aV = l5
	B = 0
	fd = m.G0
	b = fd - 336
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = B
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if fe != 0 {
		v = l3
		t = l4
		u = l7
		w = b
		g = B
		f = d
		goto c
	}
	if l10 != 2 {
		goto X
	}
Y:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+181)))
	if fg != 0 {
		goto v
	}
	fh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(fh)+12))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+77)))
	*(*uint8)(unsafe.Add(a, uint32(d)+84)) = uint8(fi)
	ca = l0 + 4
	fj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+78)))
	if fk&1 == 0 {
		goto Z
	}
aa:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if 2 <= aW {
		goto ab
	}
ac:
	if fj&1 == 0 {
		goto ad
	}
ae:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+95)))
	if fr == 0 {
		goto v
	}
	fs = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = fs | 16
v:
	if l4 == 0 {
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l4)))
	if cg <= 0 {
		goto k
	}
	ch = cg
	aq = l4 + 16
af:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(aq+1))))
	if ft&32 == 0 {
		goto ag
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if cj == 3 {
		goto ah
	}
	ck = 9021567
ai:
	if cj != 0 {
		goto aj
	}
	cl = 9020437
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cl
	Fn19984(m, l0, 8569352, b+208)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	v = l3
	t = l4
	u = l7
	w = b
	g = B
	f = d
c:
	if u != 0 {
		goto al
	}
am:
	if t != 0 {
		goto an
	}
ao:
	Fn20386(m, f, v)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	if g == 0 {
		goto g
	}
	if f == 0 {
		goto w
	}
	jT = *(*int32)(unsafe.Add(a, uint32(f)+356))
	if uint32(jT) <= uint32(g) {
		goto x
	}
	jU = *(*int32)(unsafe.Add(a, uint32(f)+348))
	if uint32(jU) <= uint32(g) {
		goto ap
	}
	jW = *(*int32)(unsafe.Add(a, uint32(f)+352))
	if uint32(g) < uint32(jW) {
		goto x
	}
	jX = *(*int32)(unsafe.Add(a, uint32(f)+336))
	*(*int32)(unsafe.Add(a, uint32(g))) = jX
	*(*int32)(unsafe.Add(a, uint32(f)+336)) = g
g:
	m.G0 = w + 336
	return
X:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if ff == 1 {
		v = l3
		t = l4
		u = l7
		w = b
		g = B
		f = d
		goto c
	}
	goto Y
b:
	aS = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aS == 0 {
		v = h
		t = i
		u = j
		w = k
		g = l
		f = n
		goto c
	}
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+54)))
	if jM == 5 {
		goto aq
	}
	b1 = aS
ar:
	aT = *(*int32)(unsafe.Add(a, uint32(b1)+20))
	if aT == 0 {
		v = h
		t = i
		u = j
		w = k
		g = l
		f = n
		goto c
	}
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+54)))
	if jN != 5 {
		b1 = aT
		goto ar
	}
	an = aT
	e7 = b1 + 20
as:
	e8 = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if e8 == 0 {
		v = h
		t = i
		u = j
		w = k
		g = l
		f = n
		goto c
	}
	b2 = e7
	b3 = e8
	e9 = b2
	W = b3
at:
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(W)+54)))
	if jO == 5 {
		v = h
		t = i
		u = j
		w = k
		g = l
		f = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e9))) = W
	jP = *(*int32)(unsafe.Add(a, uint32(W)+20))
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = jP
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = an
	fa = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if fa != 0 {
		b2 = W + 20
		b3 = fa
		e9 = b2
		W = b3
		goto at
	}
	v = h
	t = i
	u = j
	w = k
	g = l
	f = n
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = c
	o = e
	h = l3
	i = O
	j = 0
	k = b
	l = s
	n = d
	goto b
f:
	Fn20326(m, V, c)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	o = ah
	h = ai
	i = aj
	j = ak
	k = al
	l = am
	n = V
	goto b
l:
	if c == 0 {
		o = e
		h = l3
		i = aQ
		j = aR
		k = b
		l = s
		n = d
		goto b
	}
	ah = e
	ai = l3
	aj = aQ
	ak = aR
	al = b
	am = s
	V = d
	goto f
z:
	aQ = O
	aR = 0
	goto l
au:
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if 2 <= uint32(jK) {
		goto y
	}
	goto z
m:
	jJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = jJ
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	o = e
	h = l3
	i = O
	j = 0
	k = b
	l = s
	n = d
	goto b
n:
	if l3 == 0 {
		goto m
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+181)))
	if jI == 0 {
		goto au
	}
	goto m
o:
	jC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	jD = *(*int32)(unsafe.Add(a, uint32(c)))
	jE = Fn20167(m, jC+24, jD, c)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	if jE != 0 {
		goto av
	}
	jH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = jH | 1
	goto n
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e6
	jB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = jB + 1
	v = l3
	t = l4
	u = l7
	w = b
	g = B
	f = d
	goto c
Z:
	cb = 0
	cc = Fn20121(m, d, cb, ca, cb)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	if cc != 0 {
		e6 = cc
		goto A
	}
	goto aa
a:
	return
ab:
	cd = 4
	aX = aW + 1
	aY = aW<<(uint(cd)%32) - cd
aw:
	fm = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fn = *(*int32)(unsafe.Add(a, uint32(fm+aY)))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(fn)+78)))
	if fo&1 == 0 {
		goto ax
	}
ay:
	cf = aX - 1
	if 2 < uint32(cf) {
		aX = cf
		aY = aY - 16
		goto aw
	}
	goto ac
ax:
	ce = Fn20121(m, d, aX-2, ca, 0)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	if ce != 0 {
		e6 = ce
		goto A
	}
	goto ay
ad:
	fq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = fq & -2
	goto ae
k:
	if l3 != 0 {
		goto az
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if a3 == 0 {
		v = l3
		t = l4
		u = l7
		w = b
		g = B
		f = d
		goto c
	}
	cz = 0
	cA = *(*int32)(unsafe.Add(a, uint32(a3)+60))
	if cA == cz {
		goto aA
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a4 = f0 + 12
	cB = -1
aB:
	cC = cB + 1
	f1 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if cA != f1 {
		a4 = a4 + 16
		cB = cC
		goto aB
	}
	cD = cC
aC:
	e = a3
	p = cD
	q = 0
	J = cz
h:
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if z == 0 {
		goto i
	}
	C = 0
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if a5 == C {
		goto aD
	}
	if a5&223 != 83 {
		goto aE
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if a6 == 0 {
		goto aF
	}
	if a6&223 != 81 {
		goto aG
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	if a7 == 0 {
		goto aH
	}
	if a7&223 != 76 {
		goto aI
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+3)))
	if a8 == 0 {
		goto aJ
	}
	if a8&223 != 73 {
		goto aK
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if a9 == 0 {
		goto aL
	}
	if a9&223 != 84 {
		goto aM
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(z)+5)))
	if ba == 0 {
		goto aN
	}
	if ba&223 != 69 {
		goto aO
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(z)+6)))
	if bb == 0 {
		goto aP
	}
	if bb == 95 {
		goto aQ
	}
	K = bb + 23764176
	L = 9006373
e:
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	D = L
	E = f3
d:
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(f4)+uint32(_consts[26]))))
	if E != f5 {
		goto i
	}
aQ:
	if l3 == 0 {
		goto i
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+181)))
	if f6 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = z
	Fn19984(m, l0, 8896184, b+160)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	o = e
	h = l3
	i = l4
	j = l7
	k = b
	l = 0
	n = d
	goto b
ag:
	ci = ch - 1
	if ci != 0 {
		ch = ci
		aq = aq + 16
		goto af
	}
	goto k
ah:
	ck = 9020437
	goto ai
aj:
	cl = ck
	goto ak
az:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	fv = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if fv != 0 {
		goto aR
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+180)))
	X = fA
	P = l1
aS:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+181)))
	if fB != 0 {
		x = X
		goto p
	}
	cn = Fn20568(m, l0, l3)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	fD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if fD != 0 {
		x = X
		goto p
	}
	if cn == 0 {
		x = X
		goto p
	}
	fE = *(*int32)(unsafe.Add(a, uint32(cn)+60))
	fF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+28))
	if fE == fG {
		goto aT
	}
	co = X
aU:
	x = co
p:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 8418710
	a0 = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(a0)
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 14109
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 14110
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 14111
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = l0
	*(*uint8)(unsafe.Add(a, uint32(b)+252)) = uint8(base.B2i32(x == 1))
	fH = *(*int32)(unsafe.Add(a, uint32(l0)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+16))
	cp = fI + x<<4
	fJ = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fK
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b + 216
	cq = b + 268
	base.MemoryFill(m, cq, a0, int32(68))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = l3
	fL = Fn20571(m, b+220, cq)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+23)))
	if fN&1 != 0 {
		goto aV
	}
	cw = l3 + 52
aW:
	a2 = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	fR = *(*int32)(unsafe.Add(a, uint32(cw)))
	y = Fn20112(m, l0, a2, fQ, fR)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	if y == 0 {
		v = l3
		t = l4
		u = l7
		w = b
		g = a2
		f = d
		goto c
	}
	if x != 1 {
		goto B
	}
	fT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+28))
	fV = *(*int32)(unsafe.Add(a, uint32(y)+60))
	if fU == fV {
		goto B
	}
	fW = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fW
	Fn19984(m, l0, 9282359, b+176)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	o = y
	h = l3
	i = l4
	j = l7
	k = b
	l = a2
	n = d
	goto b
aR:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+181)))
	if fw != 0 {
		goto aX
	}
	cm = Fn20547(m, aZ, l1)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	if 0 <= cm {
		X = cm
		P = l2
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l1
	Fn19984(m, l0, 9031428, b+192)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	v = l3
	t = l4
	u = l7
	w = b
	g = B
	f = d
	goto c
aX:
	Fn19984(m, l0, 8802038, 0)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	v = l3
	t = l4
	u = l7
	w = b
	g = B
	f = d
	goto c
aT:
	co = 1
	goto aU
aV:
	fO = *(*int32)(unsafe.Add(a, uint32(l0)))
	cr = *(*int32)(unsafe.Add(a, uint32(fO)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	if cs == 0 {
		goto aY
	}
	ct = -1
	a1 = cr + 12
aZ:
	cu = ct + 1
	fP = *(*int32)(unsafe.Add(a, uint32(a1)))
	if cs != fP {
		ct = cu
		a1 = a1 + 16
		goto aZ
	}
	cv = cu
a0:
	cw = cr + cv<<4
	goto aW
aY:
	cv = -32768
	goto a0
B:
	ar = 0
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(y)+28)))
	if fY&128 == ar {
		e = y
		p = x
		q = ar
		J = P
		goto h
	}
	cx = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if cx == 0 {
		e = y
		p = x
		q = ar
		J = P
		goto h
	}
	as = cx
a1:
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(as)+55)))
	if fZ&3 == 2 {
		goto a2
	}
	cy = *(*int32)(unsafe.Add(a, uint32(as)+20))
	if cy != 0 {
		as = cy
		goto a1
	}
	e = y
	p = x
	q = ar
	J = P
	goto h
a2:
	e = y
	p = x
	q = as
	J = P
	goto h
aA:
	cD = -32768
	goto aC
i:
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	switch f8 - 1 {
	case 0:
		goto a3
	case 1:
		goto a4
	default:
	}
	bc = f2 + p<<4
	if J != 0 {
		goto a5
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c6 == 0 {
		goto a6
	}
	c7 = c6
	c8 = 1
a7:
	c9 = c8 + 1
	da = *(*int32)(unsafe.Add(a, uint32(c7)+20))
	if da != 0 {
		c7 = da
		c8 = c9
		goto a7
	}
	db = c9
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	Q = Fn20114(m, d, 8951132, b+112)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	if Q == 0 {
		goto a9
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if gA == 0 {
		R = Q
		goto C
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+7)))
	dc = 1
	gC = gB + dc
	*(*uint8)(unsafe.Add(a, uint32(Q)+7)) = uint8(gC)
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if uint32(dc) < uint32(gD) {
		s = Q
		goto D
	}
	R = Q
C:
	gE = base.B2i32(p == 1)
	if p == 1 {
		goto ba
	}
	dd = 8598866
bb:
	de = *(*int32)(unsafe.Add(a, uint32(bc)))
	gF = Fn20572(m, l0, 18, dd, 0, de)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	if gF != 0 {
		o = e
		h = l3
		i = l4
		j = l7
		k = b
		l = R
		n = d
		goto b
	}
	if p == 1 {
		goto bc
	}
	df = 1
bd:
	gH = *(*int32)(unsafe.Add(a, uint32(e)))
	gI = Fn20572(m, l0, df, R, gH, de)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	if gI != 0 {
		o = e
		h = l3
		i = l4
		j = l7
		k = b
		l = R
		n = d
		goto b
	}
	s = R
D:
	if l4 == 0 {
		goto be
	}
	gT = *(*int32)(unsafe.Add(a, uint32(l4)))
	gU = *(*int32)(unsafe.Add(a, uint32(l0)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+128))
	if gV < gT {
		goto bf
	}
bg:
	gX = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if gX != 0 {
		o = e
		h = l3
		i = l4
		j = l7
		k = b
		l = s
		n = d
		goto b
	}
	gY = *(*int32)(unsafe.Add(a, uint32(l4)))
	N = l4
	ay = gY
bh:
	if 0 < ay {
		goto bi
	}
	dr = 1
bj:
	g1 = Fn28022(m, s)
	a = m.M
	ds = g1 & 1073741823
	if q != 0 {
		goto bk
	}
	dt = 1
bl:
	Z = dt + ay
	du = 2
	dv = -8
	dw = (Z<<(uint(du)%32) + 4) & dv
	br = Z << 1
	dx = br + du
	dy = dw + (Z+br+dx+7)&dv + 72
	b4 = base.I64_extend_i32_u(dy) + base.I64_extend_i32_u(ds+dr)
	if d != 0 {
		goto bm
	}
	g5 = Fn19930(m, b4)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	c = g5
bn:
	if c != 0 {
		goto bo
	}
bp:
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if g8 != 0 {
		aQ = N
		aR = l7
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	bt = ds + 1
	bu = bs + bt
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bu
	if bt != 0 {
		goto bq
	}
br:
	g9 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+55)))
	if aV != 0 {
		goto bs
	}
	dD = 0
bt:
	ha = g9&65524 | (dD | l10)
	*(*uint16)(unsafe.Add(a, uint32(c)+55)) = uint16(ha)
	*(*uint8)(unsafe.Add(a, uint32(c)+54)) = uint8(aV)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	hb = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*uint16)(unsafe.Add(a, uint32(c)+50)) = uint16(hb)
	hc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	hd = *(*int32)(unsafe.Add(a, uint32(hc+p<<4)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hd
	if l7 != 0 {
		goto bu
	}
bv:
	hf = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(hf)+76)))
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if 2 <= uint32(hh) {
		goto bw
	}
	bv = N
bx:
	hi = int32(*(*uint16)(unsafe.Add(a, uint32(c)+50)))
	if hi == 0 {
		goto by
	}
	F = bv
	S = 0
	G = N + 8
	H = bu
bz:
	bw = *(*int32)(unsafe.Add(a, uint32(G)))
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	switch hj - 114 {
	case 0:
		goto bA
	default:
	case 4:
		dF = bw
		goto E
	}
F:
	hm = *(*int32)(unsafe.Add(a, uint32(G)))
	Fn20573(m, l0, e, 32, hm)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	ho = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if ho != 0 {
		goto bB
	}
	dG = G
bC:
	az = *(*int32)(unsafe.Add(a, uint32(dG)))
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(az)+5)))
	if hp&32 != 0 {
		dG = az + 12
		goto bC
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if hq != 168 {
		goto bD
	}
	aA = int32(*(*int16)(unsafe.Add(a, uint32(az)+32)))
	if aA < 0 {
		goto bE
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dK = aA * 12
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(dJ+dK)+4)))
	if hA&15 != 0 {
		goto bF
	}
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(c)+55)))
	hC = hB & 65527
	*(*uint16)(unsafe.Add(a, uint32(c)+55)) = uint16(hC)
	hD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dL = hD
bG:
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(dL+dK)+10)))
	if hE&32 == 0 {
		aa = aA
		goto G
	}
	hF = int32(*(*uint16)(unsafe.Add(a, uint32(c)+55)))
	hG = hF | 3072
	*(*uint16)(unsafe.Add(a, uint32(c)+55)) = uint16(hG)
	aa = aA
G:
	hH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*uint16)(unsafe.Add(a, uint32(hH+S<<1))) = uint16(aa)
	dM = *(*int32)(unsafe.Add(a, uint32(G)))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	if hI != 114 {
		goto bH
	}
	dN = F
	dO = dM
bI:
	by = *(*int32)(unsafe.Add(a, uint32(dO)+8))
	if by != 0 {
		goto bJ
	}
	aB = 1
bK:
	if aB != 0 {
		goto bL
	}
bM:
	ab = dN
	ac = aB + H
	aC = H
H:
	if aC != 0 {
		goto bN
	}
	aD = 23767616
bO:
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+181)))
	if hM != 0 {
		goto I
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+84)))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+181)))
	ad = Fn20180(m, bA, dW, aD, dX)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	if dX != 0 {
		bB = ad
		goto J
	}
	if ad != 0 {
		goto bP
	}
bQ:
	hP = Fn20480(m, l0, dW, ad, aD)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	bB = hP
J:
	if bB != 0 {
		goto I
	}
	dY = ab
	dZ = ac
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dZ
	ah = e
	ai = l3
	aj = dY
	ak = 0
	al = b
	am = s
	V = d
	goto f
aD:
	D = 9006367
	E = C
	goto d
aE:
	K = a5 + 23764176
	L = 9006367
	goto e
aF:
	D = 9006368
	E = C
	goto d
aG:
	K = a6 + 23764176
	L = 9006368
	goto e
aH:
	D = 9006369
	E = C
	goto d
aI:
	K = a7 + 23764176
	L = 9006369
	goto e
aJ:
	D = 9006370
	E = C
	goto d
aK:
	K = a8 + 23764176
	L = 9006370
	goto e
aL:
	D = 9006371
	E = C
	goto d
aM:
	K = a9 + 23764176
	L = 9006371
	goto e
aN:
	D = 9006372
	E = C
	goto d
aO:
	K = ba + 23764176
	L = 9006372
	goto e
aP:
	D = 9006373
	E = C
	goto d
a3:
	cF = 0
	Fn19984(m, l0, 8896150, cF)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	o = e
	h = l3
	i = l4
	j = l7
	k = b
	l = cF
	n = d
	goto b
a4:
	cE = 0
	Fn19984(m, l0, 8896125, cE)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	o = e
	h = l3
	i = l4
	j = l7
	k = b
	l = cE
	n = d
	goto b
a5:
	r = Fn20507(m, d, J)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	if r == 0 {
		goto bS
	}
	gc = *(*int32)(unsafe.Add(a, uint32(e)))
	gd = Fn20548(m, l0, r, 8418710, gc)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	if gd != 0 {
		o = e
		h = l3
		i = l4
		j = l7
		k = b
		l = r
		n = d
		goto b
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if 1 < uint32(gf) {
		s = r
		goto D
	}
	at = *(*int32)(unsafe.Add(a, uint32(bc)))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+181)))
	if gg != 0 {
		goto K
	}
	gh = Fn20122(m, d, r, at)
	a = m.M
	if gh == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = r
	Fn19984(m, l0, 8568855, b+144)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	o = e
	h = l3
	i = l4
	j = l7
	k = b
	l = r
	n = d
	goto b
bS:
	o = e
	h = l3
	i = l4
	j = l7
	k = b
	l = 0
	n = d
	goto b
K:
	cG = 0
	cH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if cG < cH {
		goto bT
	}
bU:
	c5 = 0
bV:
	if c5 == 0 {
		R = r
		goto C
	}
	if l9 == 0 {
		goto bW
	}
	Fn20549(m, l0, p)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	Fn20550(m, l0)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	o = e
	h = l3
	i = l4
	j = l7
	k = b
	l = r
	n = d
	goto b
bT:
	gj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Y = cG
bX:
	cI = base.B2i32(uint32(Y) < 2)
	cJ = gj + (Y^cI)<<4
	au = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	if at == 0 {
		goto q
	}
	gk = *(*int32)(unsafe.Add(a, uint32(cJ)))
	bd = gk
	be = at
bY:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if bf == cK {
		goto bZ
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[26]))))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+uint32(_consts[26]))))
	if gl != gm {
		goto b0
	}
b1:
	cL = 1
	bd = bd + cL
	be = be + cL
	goto bY
r:
	c4 = Y + 1
	if c4 != cH {
		Y = c4
		goto bX
	}
	goto bU
q:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if cN == 0 {
		goto b2
	}
	cO = cN
	bh = r + 1
	cP = 0
b3:
	cQ = (cP + cO&223) * -1640531535
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if cR != 0 {
		cO = cR
		bh = bh + 1
		cP = cQ
		goto b3
	}
	bi = cQ
b4:
	cS = *(*int32)(unsafe.Add(a, uint32(au)+36))
	if cS != 0 {
		goto b5
	}
	cU = au + 28
	cV = au + 32
b6:
	cW = 25704900
	cX = *(*int32)(unsafe.Add(a, uint32(cU)))
	if cX == 0 {
		bm = cW
		goto s
	}
	cY = cV
	cZ = cX
b7:
	aw = *(*int32)(unsafe.Add(a, uint32(cY)))
	gs = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if bi != gs {
		goto L
	}
	gt = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	bj = gt
	bk = r
b8:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if bl == c0 {
		goto b9
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[26]))))
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+uint32(_consts[26]))))
	if gu != gv {
		goto L
	}
ca:
	c1 = 1
	bj = bj + c1
	bk = bk + c1
	goto b8
b0:
	if cI != Y {
		goto r
	}
	av = 0
cb:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[27]))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(av+at))))
	if bg == cM {
		goto cc
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+uint32(_consts[26]))))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+uint32(_consts[26]))))
	if gn != gp {
		goto r
	}
cd:
	av = av + 1
	goto cb
bZ:
	if bf != 0 {
		goto b1
	}
	goto q
cc:
	if bg != 0 {
		goto cd
	}
	goto q
b2:
	bi = 0
	goto b4
b5:
	gq = *(*int32)(unsafe.Add(a, uint32(au)+24))
	gr = base.I32_rem_u_s(bi, gq)
	cT = cS + gr<<3
	cU = cT
	cV = cT + 4
	goto b6
s:
	c3 = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	if c3 != 0 {
		c5 = c3
		goto bV
	}
	goto r
ce:
	bm = cW
	goto s
L:
	c2 = cZ - 1
	if c2 != 0 {
		cY = aw
		cZ = c2
		goto b7
	}
	goto ce
b9:
	if bl != 0 {
		goto ca
	}
	bm = aw
	goto s
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = r
	Fn19984(m, l0, 8500136, b+128)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	o = e
	h = l3
	i = l4
	j = l7
	k = b
	l = r
	n = d
	goto b
a6:
	db = 1
	goto a8
a9:
	o = e
	h = l3
	i = l4
	j = l7
	k = b
	l = 0
	n = d
	goto b
ba:
	dd = 8598847
	goto bb
bc:
	df = 3
	goto bd
be:
	gK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gL = int32(*(*int16)(unsafe.Add(a, uint32(e)+34)))
	dg = 12
	dh = gK + gL*dg
	di = dh - 2
	gM = int32(*(*uint16)(unsafe.Add(a, uint32(di))))
	gN = gM | 8
	*(*uint16)(unsafe.Add(a, uint32(di))) = uint16(gN)
	bn = *(*int32)(unsafe.Add(a, uint32(dh-dg)))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bn
	if bn != 0 {
		goto cf
	}
	dj = 0
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dj
	gP = Fn20518(m, d, 60, b+268, 0)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	gR = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = Fn20509(m, gR, gP)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	if ax != 0 {
		goto ch
	}
	o = e
	h = l3
	i = 0
	j = l7
	k = b
	l = s
	n = d
	goto b
cf:
	gO = Fn28022(m, bn)
	a = m.M
	dj = gO & 1073741823
	goto cg
ch:
	dk = *(*int32)(unsafe.Add(a, uint32(ax)))
	if l8 != -1 {
		goto ci
	}
	dl = 0
cj:
	*(*uint8)(unsafe.Add(a, uint32(ax+dk<<4))) = uint8(dl)
	N = ax
	ay = dk
	goto bh
ci:
	dl = l8
	goto cj
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 8418710
	Fn19984(m, l0, 8566718, b+96)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	goto bg
bi:
	dm = ay
	bo = 0
	bp = N + 8
ck:
	dn = *(*int32)(unsafe.Add(a, uint32(bp)))
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	if gZ == 114 {
		goto cl
	}
	bq = bo
cm:
	dq = dm - 1
	if dq != 0 {
		dm = dq
		bo = bq
		bp = bp + 16
		goto ck
	}
	dr = bq + 1
	goto bj
cl:
	do = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	if do != 0 {
		goto cn
	}
	dp = 1
co:
	bq = dp + bo
	goto cm
cn:
	g0 = Fn28022(m, do)
	a = m.M
	dp = g0&1073741823 + 1
	goto co
bk:
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(q)+50)))
	dt = g2
	goto bl
bm:
	g3 = Fn19943(m, d, b4)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	c = g3
	goto bn
bo:
	dz = base.I32_wrap_i64(b4)
	if dz != 0 {
		goto cp
	}
cq:
	dA = c + 72
	dB = dA + dw
	dC = dB + dx
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dC + br
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dB
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dA
	*(*uint16)(unsafe.Add(a, uint32(c)+52)) = uint16(Z)
	g7 = Z - 1
	*(*uint16)(unsafe.Add(a, uint32(c)+50)) = uint16(g7)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dC
	*(*int32)(unsafe.Add(a, uint32(b+212))) = c + dy
	goto bp
cp:
	base.MemoryFill(m, c, int32(0), dz)
	goto cq
bq:
	base.MemoryCopy(m, bs, s, bt)
	goto br
bs:
	dD = 8
	goto bt
bu:
	Fn20573(m, l0, e, 2, l7)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l7
	goto bv
bw:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = N
	bv = 0
	goto bx
M:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d1
	if q != 0 {
		goto cr
	}
	ii = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ij = 65535
	*(*uint16)(unsafe.Add(a, uint32(ii+aE<<1))) = uint16(ij)
	ik = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(ik+aE<<2))) = 23767616
N:
	ed = 5
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(c)+50)))
	if uint32(ed) <= uint32(ee) {
		goto cs
	}
	af = ee
ct:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eg = int32(*(*int16)(unsafe.Add(a, uint32(ef)+38)))
	if eg <= 98 {
		goto cu
	}
	bK = eg
cv:
	il = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if il != 0 {
		goto cw
	}
	ei = bK
cx:
	*(*uint16)(unsafe.Add(a, uint32(aG))) = uint16(ei)
	ej = af << 1
	if ej != 0 {
		goto cy
	}
cz:
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(c)+50)))
	if uint32(af) < uint32(ek) {
		goto cA
	}
	eo = ek
cB:
	in = int32(*(*uint8)(unsafe.Add(a, uint32(c)+54)))
	if in != 0 {
		goto cC
	}
cD:
	ip = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if ip == 0 {
		goto cE
	}
cF:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(c)+52)))
	if bR == 0 {
		goto cG
	}
	eG = 1
	iy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bS = iy + bR<<(uint(eG)%32) - 2
	eH = bR + eG
	ao = 0
cH:
	aK = int32(*(*int16)(unsafe.Add(a, uint32(bS))))
	if aK < 0 {
		ap = ao
		goto t
	}
	if 62 < uint32(aK) {
		ap = ao
		goto t
	}
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+4))
	iB = int32(*(*uint16)(unsafe.Add(a, uint32(iA+aK*12)+10)))
	if iB&32 != 0 {
		ap = ao
		goto t
	}
	ap = int64(1)<<(uint(base.I64_extend_i32_u(aK))%64) | ao
t:
	eI = 1
	eJ = eH - eI
	if uint32(eI) < uint32(eJ) {
		bS = bS - 2
		eH = eJ
		ao = ap
		goto cH
	}
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ap ^ -1
cI:
	if l3 == 0 {
		goto j
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(c)+52)))
	iC = int32(*(*int16)(unsafe.Add(a, uint32(e)+34)))
	if bT < iC {
		goto j
	}
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(c)+55)))
	iD = eK | 32
	*(*uint16)(unsafe.Add(a, uint32(c)+55)) = uint16(iD)
	eL = int32(*(*int16)(unsafe.Add(a, uint32(e)+34)))
	if eL <= 0 {
		goto j
	}
	iE = int32(*(*int16)(unsafe.Add(a, uint32(e)+32)))
	aL = 0
cJ:
	if aL == iE {
		goto O
	}
	if bT != 0 {
		goto cK
	}
cL:
	iH = eK & 65503
	*(*uint16)(unsafe.Add(a, uint32(c)+55)) = uint16(iH)
j:
	iI = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if e != iI {
		goto P
	}
	eP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eP == 0 {
		goto P
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+50)))
	A = eP
cM:
	iJ = int32(*(*uint16)(unsafe.Add(a, uint32(A)+50)))
	if aM == iJ {
		goto cN
	}
cO:
	eV = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if eV != 0 {
		A = eV
		goto cM
	}
P:
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if 1 < uint32(iU) {
		goto n
	}
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+181)))
	if iV == 0 {
		goto cP
	}
	if l3 == 0 {
		goto o
	}
	eW = *(*int32)(unsafe.Add(a, uint32(d)+176))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = eW
	iW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eX = *(*int32)(unsafe.Add(a, uint32(iW)+8))
	if eX != 0 {
		goto cQ
	}
	goto o
by:
	O = bv
	aE = 0
	d1 = bu
	goto M
cR:
	O = ab
	aE = bC
	d1 = ac
	goto M
E:
	hl = 60
	*(*uint8)(unsafe.Add(a, uint32(dF))) = uint8(hl)
	goto F
bA:
	dE = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	if hk != 118 {
		goto F
	}
	dF = dE
	goto E
I:
	hR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(hR+S<<2))) = aD
	hS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if 3 < uint32(hg&255) {
		goto cS
	}
	d0 = 0
cT:
	*(*uint8)(unsafe.Add(a, uint32(hS+S))) = uint8(d0)
	bC = S + 1
	hU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+50)))
	if uint32(bC) < uint32(hU) {
		F = ab
		S = bC
		G = G + 16
		H = ac
		goto bz
	}
	goto cR
bB:
	dY = F
	dZ = H
	goto bR
Q:
	ab = dV
	ac = H
	aC = 0
	goto H
bH:
	if aa < 0 {
		dV = F
		goto Q
	}
	hK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dP = hK + aa*12
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(dP)+10)))
	if dQ&512 != 0 {
		goto cU
	}
	dU = 0
cV:
	ab = F
	ac = H
	aC = dU
	goto H
bD:
	hr = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if hr == e {
		goto cW
	}
	ht = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ht == 0 {
		goto cX
	}
	bx = F
cY:
	hu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hv = 65534
	*(*uint16)(unsafe.Add(a, uint32(hu+S<<1))) = uint16(hv)
	hw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+55)))
	hx = hw&63479 | 2048
	*(*uint16)(unsafe.Add(a, uint32(c)+55)) = uint16(hx)
	dI = *(*int32)(unsafe.Add(a, uint32(G)))
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	if hy == 114 {
		dN = bx
		dO = dI
		goto bI
	}
	dV = bx
	goto Q
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = H
	dH = 0
	Fn19984(m, l0, 8502411, dH)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	ah = e
	ai = l3
	aj = F
	ak = dH
	al = b
	am = s
	V = d
	goto f
cX:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = F
	bx = 0
	goto cY
bE:
	hz = int32(*(*int16)(unsafe.Add(a, uint32(e)+32)))
	aa = hz
	goto G
bF:
	dL = dJ
	goto bG
bJ:
	hJ = Fn28022(m, by)
	a = m.M
	aB = hJ&1073741823 + 1
	goto bK
bL:
	base.MemoryCopy(m, H, by, aB)
	goto bM
cU:
	bz = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = Fn28022(m, bz)
	a = m.M
	if dQ&4 != 0 {
		goto cZ
	}
	dT = bz + dR
c0:
	dU = dT + 1
	goto cV
cZ:
	dS = bz + dR + 1
	hL = Fn28022(m, dS)
	a = m.M
	dT = hL + dS
	goto c0
bN:
	aD = aC
	goto bO
bP:
	hO = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if hO != 0 {
		bB = ad
		goto J
	}
	goto bQ
cS:
	d0 = hT
	goto cT
cr:
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(q)+50)))
	if d2 == 0 {
		goto N
	}
	bD = 0
	ae = bD
	T = aE
	bE = bD
	bF = bD
	d3 = d2
c1:
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+50)))
	if d4 != 0 {
		goto c2
	}
c3:
	d9 = 0
c4:
	if d9 != 0 {
		goto c5
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	h8 = *(*int32)(unsafe.Add(a, uint32(q)+32))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8+bE)))
	*(*int32)(unsafe.Add(a, uint32(h7+T<<2))) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ea = 1
	ib = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ic = int32(*(*uint16)(unsafe.Add(a, uint32(ib+bF))))
	*(*uint16)(unsafe.Add(a, uint32(ia+T<<(uint(ea)%32)))) = uint16(ic)
	id = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ie = *(*int32)(unsafe.Add(a, uint32(q)+28))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(ie+ae))))
	*(*uint8)(unsafe.Add(a, uint32(id+T))) = uint8(ig)
	ih = int32(*(*uint16)(unsafe.Add(a, uint32(q)+50)))
	eb = T + ea
	bJ = ih
c6:
	ec = ae + 1
	if uint32(ec) < uint32(bJ&65535) {
		ae = ec
		T = eb
		bE = bE + 4
		bF = bF + 2
		d3 = bJ
		goto c1
	}
	goto N
c2:
	hV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hX = int32(*(*uint16)(unsafe.Add(a, uint32(hW+ae<<1))))
	aF = 0
c7:
	hY = int32(*(*uint16)(unsafe.Add(a, uint32(hV+aF<<1))))
	if hY != hX {
		goto R
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(q)+32))
	d5 = 2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ+ae<<(uint(d5)%32))))
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1+aF<<(uint(d5)%32))))
	bG = h0
	bH = h2
c8:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if bI == d6 {
		goto c9
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+uint32(_consts[26]))))
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+uint32(_consts[26]))))
	if h3 != h4 {
		goto R
	}
da:
	d7 = 1
	bG = bG + d7
	bH = bH + d7
	goto c8
R:
	d8 = aF + 1
	if d8 != d4 {
		aF = d8
		goto c7
	}
	goto c3
c9:
	if bI != 0 {
		goto da
	}
	d9 = 1
	goto c4
c5:
	h5 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+52)))
	h6 = h5 - 1
	*(*uint16)(unsafe.Add(a, uint32(c)+52)) = uint16(h6)
	eb = T
	bJ = d3
	goto c6
cs:
	af = ed
	goto ct
cu:
	eh = 99
	*(*uint16)(unsafe.Add(a, uint32(ef)+38)) = uint16(eh)
	bK = eh
	goto cv
cw:
	ei = bK - 10
	goto cx
cy:
	base.MemoryCopy(m, aG+2, int32(23768672), ej)
	goto cz
cA:
	bL = af<<1 + aG + 2
	el = af
db:
	im = 23
	*(*uint16)(unsafe.Add(a, uint32(bL))) = uint16(im)
	em = el + 1
	en = int32(*(*uint16)(unsafe.Add(a, uint32(c)+50)))
	if uint32(em) < uint32(en) {
		bL = bL + 2
		el = em
		goto db
	}
	eo = en
	goto cB
cC:
	io = 0
	*(*uint16)(unsafe.Add(a, uint32(aG+eo<<1))) = uint16(io)
	goto cD
cE:
	ag = 0
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c)+52)))
	if aH == ag {
		goto dc
	}
	ir = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(ir)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aH != 1 {
		goto dd
	}
	ew = ag
	ex = ag
de:
	ey = int32(*(*int16)(unsafe.Add(a, uint32(ep+ex<<1))))
	if 0 <= ey {
		goto df
	}
	ez = 1
dg:
	eA = ez + ew
dh:
	aJ = eA << 2
	b5 = base.I64_extend_i32_u(aJ)
	if 8 <= uint32(aJ) {
		goto di
	}
	if aJ == 0 {
		goto dj
	}
	bQ = 30
	b8 = b5 << 1
S:
	iw = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(b8)&7<<1)+uint32(_consts[28]))))
	ix = bQ + iw - 10
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(ix)
T:
	goto cF
dc:
	iq = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(iq)
	goto T
dd:
	aI = ep
	eq = ag
	er = ag
dk:
	es = int32(*(*int16)(unsafe.Add(a, uint32(aI))))
	if 0 <= es {
		goto dl
	}
	et = 1
dm:
	eu = int32(*(*int16)(unsafe.Add(a, uint32(aI+2))))
	if 0 <= eu {
		goto dn
	}
	ev = 1
do:
	bN = ev + (eq + et)
	bO = er + 2
	if aH&65534 != bO {
		aI = aI + 4
		eq = bN
		er = bO
		goto dk
	}
	if aH&1 == 0 {
		eA = bN
		goto dh
	}
	ew = bN
	ex = bO
	goto de
dl:
	is = int32(*(*uint8)(unsafe.Add(a, uint32(bM+es*12)+6)))
	et = is
	goto dm
dn:
	it = int32(*(*uint8)(unsafe.Add(a, uint32(bM+eu*12)+6)))
	ev = it
	goto do
df:
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(bM+ey*12)+6)))
	ez = iu
	goto dg
di:
	eB = 40
	if 256 <= uint32(aJ) {
		goto dp
	}
	bP = eB
	aU = b5
dq:
	if uint64(aU) < 16 {
		bQ = bP
		b8 = aU
		goto S
	}
	eE = bP
	b7 = aU
dr:
	fc = int64(uint64(b7) >> 1)
	eF = eE + 10
	if 31 < uint64(b7) {
		eE = eF
		b7 = fc
		goto dr
	}
	bQ = eF
	b8 = fc
	goto S
dp:
	eC = eB
	b6 = b5
ds:
	fb = int64(uint64(b6) >> 4)
	eD = eC + 40
	if 4095 < uint64(b6) {
		eC = eD
		b6 = fb
		goto ds
	}
	bP = eD
	aU = fb
	goto dq
dj:
	iv = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(iv)
	goto T
cG:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = -1
	goto cI
O:
	eO = aL + 1
	if eO != eL {
		aL = eO
		goto cJ
	}
	goto j
cK:
	iF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = iF
	eM = bT
dt:
	iG = int32(*(*int16)(unsafe.Add(a, uint32(bU))))
	if base.I32_extend16_s(aL) == iG {
		goto O
	}
	eN = eM - 1
	if eN != 0 {
		bU = bU + 2
		eM = eN
		goto dt
	}
	goto cL
cP:
	if l3 == 0 {
		goto du
	}
dv:
	i8 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aP = i8 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aP
	I = Fn20543(m, l0)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	if I == 0 {
		goto z
	}
	Fn20551(m, l0, 1, p)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	jb = Fn20552(m, I, 189)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = jb
	jd = Fn20421(m, I, 149, p, aP, 2)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	if l6 != 0 {
		goto dw
	}
	b0 = 0
dx:
	ji = *(*int32)(unsafe.Add(a, uint32(d)+16))
	jj = *(*int32)(unsafe.Add(a, uint32(ji+p<<4)))
	jk = *(*int32)(unsafe.Add(a, uint32(c)))
	jl = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jl
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jk
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jj
	Fn20562(m, l0, 9157294, b+16)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	Fn19945(m, d, b0)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	if l3 != 0 {
		goto dy
	}
dz:
	jw = *(*int32)(unsafe.Add(a, uint32(I)+108))
	jx = *(*int32)(unsafe.Add(a, uint32(I)))
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(jx)+87)))
	if jy != 0 {
		goto dA
	}
	jz = *(*int32)(unsafe.Add(a, uint32(I)+104))
	jA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	e5 = jz + jA*20
dB:
	*(*int32)(unsafe.Add(a, uint32(e5)+8)) = jw
	goto n
cQ:
	aO = eX
dC:
	if c != aO {
		goto dD
	}
dE:
	eZ = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	if eZ != 0 {
		aO = eZ
		goto dC
	}
	goto o
U:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(A)+54)))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+54)))
	if aN == eY {
		goto V
	}
	if aN == 11 {
		bZ = aN
		goto W
	}
	if eY == 11 {
		bZ = aN
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	Fn19984(m, l0, 8931954, b+80)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(A)+54)))
	bZ = iY
W:
	if bZ&255 != 11 {
		goto V
	}
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+54)))
	*(*uint8)(unsafe.Add(a, uint32(A)+54)) = uint8(iZ)
V:
	if l10 == 2 {
		goto dF
	}
dG:
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if uint32(i2) < 2 {
		ah = e
		ai = l3
		aj = O
		ak = 0
		al = b
		am = s
		V = d
		goto f
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i3
	goto y
cN:
	if aM == 0 {
		goto dH
	}
	iK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	U = 0
dI:
	eQ = U << 1
	iM = int32(*(*uint16)(unsafe.Add(a, uint32(iL+eQ))))
	iN = int32(*(*uint16)(unsafe.Add(a, uint32(eQ+iK))))
	if iM != iN {
		bY = U
		goto u
	}
	eR = U << 2
	iO = *(*int32)(unsafe.Add(a, uint32(c)+32))
	iP = *(*int32)(unsafe.Add(a, uint32(eR+iO)))
	iQ = *(*int32)(unsafe.Add(a, uint32(A)+32))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ+eR)))
	bV = iP
	bW = iR
dJ:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if bX == eS {
		goto dK
	}
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[26]))))
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(eS)+uint32(_consts[26]))))
	if iS != iT {
		bY = U
		goto u
	}
dL:
	eU = 1
	bV = bV + eU
	bW = bW + eU
	goto dJ
u:
	if bY == aM {
		goto U
	}
	goto cO
dH:
	bY = 0
	goto u
dK:
	if bX != 0 {
		goto dL
	}
	eT = U + 1
	if eT != aM {
		U = eT
		goto dI
	}
	goto U
dF:
	i0 = int32(*(*uint16)(unsafe.Add(a, uint32(A)+55)))
	i1 = i0&65532 | 2
	*(*uint16)(unsafe.Add(a, uint32(A)+55)) = uint16(i1)
	goto dG
dM:
	e0 = 0
	Fn19984(m, l0, 8849872, e0)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 130938
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8646157
	Fn19918(m, 11, 9006668, b - -64)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 11
	aQ = O
	aR = e0
	goto l
dD:
	i4 = *(*int32)(unsafe.Add(a, uint32(aO)+44))
	if i4 == eW {
		goto dM
	}
	goto dE
du:
	i7 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if i7&128 != 0 {
		goto m
	}
	goto dv
dw:
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(e1+e2-1))))
	e3 = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e3
	if aV != 0 {
		goto dN
	}
	e4 = 9357320
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e2 + (e1 - e3) - base.B2i32(jf == 59)
	jg = Fn20114(m, d, 8557985, b+48)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	b0 = jg
	goto dx
dN:
	e4 = 9104477
	goto dO
dy:
	Fn20574(m, l0, c, aP)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	Fn20563(m, l0, p)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	jq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = jq
	jr = Fn20114(m, d, 9260736, b)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	Fn20564(m, I, p, jr, 0)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	ju = Fn20420(m, I, 168, 0, 1)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	goto dz
dA:
	e5 = 25704920
	goto dB
av:
	Fn20074(m, d)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	ah = e
	ai = l3
	aj = O
	ak = 0
	al = b
	am = s
	V = d
	goto f
aq:
	an = aS
	e7 = o + 8
	goto as
al:
	Fn19924(m, f, u)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	goto am
an:
	Fn20133(m, f, t)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	goto ao
w:
	j0 = *(*int32)(unsafe.Add(a, _consts[29]))
	if j0 != 0 {
		goto dP
	}
dQ:
	j8 = *(*int32)(unsafe.Add(a, _consts[30]))
	m.T0[j8].(func(*base.Module, int32))(m, g)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	goto g
x:
	jY = *(*int32)(unsafe.Add(a, uint32(f)+528))
	if jY == 0 {
		goto w
	}
	Fn19923(m, f, g)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	goto g
ap:
	jV = *(*int32)(unsafe.Add(a, uint32(f)+344))
	*(*int32)(unsafe.Add(a, uint32(g))) = jV
	*(*int32)(unsafe.Add(a, uint32(f)+344)) = g
	goto g
dP:
	j1 = *(*int32)(unsafe.Add(a, _consts[31]))
	j2 = m.T0[j1].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	j4 = 25704416
	j5 = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = j5 - j2
	j6 = 25704452
	j7 = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = j7 - 1
	goto dQ
}
func Fn24242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	ie = Fn25472(m, ca<<3)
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
	u7 = Fn26131(m, y, md, me, mc&65535)
	a = m.M
	mh = u7
cC:
	mi = 0
	if mh&1 == mi {
		ek = mi
		goto U
	}
aA:
	u9 = Fn26132(m, y, G&1023|56320)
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
	Ab = Fn23438(m, q+16)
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
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(gr)>>5))+uint32(_consts[34]))))
	if lQ == 0 {
		goto aK
	}
	uU = *(*int32)(unsafe.Add(a, uint32(lQ<<2)+uint32(_consts[35])))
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
	uP = Fn24246(m, b, d, h, c)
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
	gp = Fn25472(m, bp<<3)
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
	gl = Fn25472(m, bo<<3)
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
	un = int32(*(*uint16)(unsafe.Add(a, uint32(lm+I>>11<<(uint(ln)%32))+uint32(_consts[36]))))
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
	Fn24242(m, b, d, -1, t7, a6, c)
	a = m.M
	t8 = m.ExcPending
	if t8 != 0 {
		goto a
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(bm+k1<<2+76)))
	Fn24242(m, b, d, -1, t9, a6, c)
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
	gf = Fn25472(m, bl<<3)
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
	rm = Fn24246(m, b, d, h, c)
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
	rj = int32(*(*uint16)(unsafe.Add(a, uint32(jc+int32(uint32(e)>>10)&4194302)+uint32(_consts[36]))))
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
	dH = Fn25472(m, bb<<3)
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
	dF = Fn25472(m, ba<<3)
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
	dD = Fn25472(m, a9<<3)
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
	fu = Fn25472(m, a8<<3)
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
	fs = Fn25472(m, a7<<3)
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
	Fn25474(m, io)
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
	Fn25474(m, iu)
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
	Fn25474(m, qK)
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
	Fn25474(m, qT)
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
	Fn25474(m, q3)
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
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(fK)>>5))+uint32(_consts[34]))))
	if jf == 0 {
		goto a7
	}
	ru = *(*int32)(unsafe.Add(a, uint32(jf<<2)+uint32(_consts[35])))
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
	sg = Fn25467(m, ci+-56, int32(uint32(h)>>8)&15, c)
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
	sM = Fn25467(m, ci+-56, int32(uint32(co)>>8)&15, c)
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
	f6 = Fn25472(m, bh<<3)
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
	rJ = Fn25467(m, ci+-56, int32(uint32(jp)>>8)&15, c)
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
	r8 = int32(*(*uint16)(unsafe.Add(a, uint32(jA+int32(uint32(j)>>10)&4194302)+uint32(_consts[36]))))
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
	rR = int32(*(*uint16)(unsafe.Add(a, uint32(jq+int32(uint32(j)>>10)&4194302)+uint32(_consts[36]))))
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
	sG = int32(*(*uint16)(unsafe.Add(a, uint32(jQ+int32(uint32(k)>>10)&4194302)+uint32(_consts[36]))))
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
	sp = int32(*(*uint16)(unsafe.Add(a, uint32(jG+int32(uint32(k)>>10)&4194302)+uint32(_consts[36]))))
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
	gd = Fn25472(m, bk<<3)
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
	f1 = Fn25472(m, bf<<3)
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
	Fn25474(m, j4)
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
	f3 = Fn25472(m, bg<<3)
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
	Fn25474(m, kc)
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
	Fn25474(m, kl)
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
	gb = Fn25472(m, bj<<3)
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
	Fn25474(m, kA)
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
	Fn25474(m, kM)
	a = m.M
	tC = m.ExcPending
	if tC != 0 {
		goto a
	}
	goto gw
fY:
	tI = *(*int32)(unsafe.Add(a, uint32(x)+8))
	Fn25474(m, tI)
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
	Fn25474(m, kU)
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
	gi = Fn25472(m, bn<<3)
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
	Fn25474(m, t3)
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
	ui = int32(*(*uint16)(unsafe.Add(a, uint32(lh+I>>11<<(uint(li)%32))+uint32(_consts[36]))))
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
	Fn25474(m, lD)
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
	Fn25474(m, lL)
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
	u6 = Fn26131(m, y, eh, gA, G)
	a = m.M
	cB = u6
	goto H
hp:
	u5 = Fn26131(m, y, gz, X, G)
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
	Aa = Fn26132(m, qa, qb)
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
		v7 = Fn26383(m, by, g)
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
		wj = Fn26383(m, bA, bB)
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
		wz = Fn26383(m, bC, g)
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
		wL = Fn26383(m, bE, bF)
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
	Q = Fn25472(m, 152)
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
	oo = 24309316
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
	Fn26750(m, hH, oE, oG, g)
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
	ym = Fn26132(m, f, oJ)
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
	zu = Fn26751(m, b1+4, pv, zs, b1+68, pv, zt)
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
	Fn24242(m, b, h1, h2, h0, 1, c)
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
	zN = int32(*(*uint16)(unsafe.Add(a, uint32(pG+int32(uint32(o)>>10)&4194302)+uint32(_consts[36]))))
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
		xc = Fn26383(m, bG, t)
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
		xo = Fn26383(m, bI, bJ)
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
	x0 = Fn26131(m, f, os, ot, or&65535)
	a = m.M
	ow = x0
kY:
	if ow&1 == 0 {
		goto g
	}
bW:
	x2 = Fn26132(m, f, bO&1023|56320)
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
	xZ = Fn26131(m, f, eR, hA, bO)
	a = m.M
	goto g
k1:
	xY = Fn26131(m, f, hz, ai, bO)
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
	x9 = Fn26132(m, f, oz)
	a = m.M
k7:
	oA = oy - 1
	if oA != 0 {
		oy = oA
		goto k4
	}
	goto k0
k5:
	x8 = Fn26132(m, f, (int32(uint32(eU)>>10)+55232)&65535)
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
	yx = Fn26725(m, yw+68, bP)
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
	yl = Fn26132(m, f, (int32(uint32(bP)>>10)+55232)&65535)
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
		yR = Fn26383(m, bQ, v)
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
		y3 = Fn26383(m, bS, bT)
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
	z9 = Fn26132(m, qa, (int32(uint32(au)>>10)+55232)&65535)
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
	Fn25474(m, qg)
	a = m.M
	Ag = m.ExcPending
	if Ag != 0 {
		goto a
	}
	goto aw
	goto aw
}
func Fn26550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[37]))))
	if tu == 0 {
		goto aO
	}
	tw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	tx = *(*int32)(unsafe.Add(a, uint32(l0)))
	ty = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[38])))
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
	t5 = Fn26549(m, l0, s)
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
	Fn25474(m, yy)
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
	h = Fn25472(m, i<<2)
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
	Fn25474(m, 0)
	a = m.M
	uw = m.ExcPending
	if uw != 0 {
		goto a
	}
	fI = Z << 2
	bD = Fn25472(m, fI)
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
	Fn25474(m, vu)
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
	hn = Fn25472(m, E<<1+2)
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
	Fn25474(m, C)
	a = m.M
	v4 = m.ExcPending
	if v4 != 0 {
		goto a
	}
	om = x << 2
	ho = Fn25472(m, om)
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = jl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = jl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = jl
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
	Fn25474(m, eN)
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
	Fn25474(m, ay)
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
	o = Fn25472(m, jb+40)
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
	Fn25474(m, yw)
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
	Fn25474(m, cO)
	a = m.M
	uI = m.ExcPending
	if uI != 0 {
		goto a
	}
	fW = Fn25472(m, fV)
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = 9007194959773717
	dx = 2097151
	dy = 21
	ap = 1500007
w:
	Fn25474(m, 0)
	a = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		goto a
	}
	hq = ap << 2
	dz = Fn25472(m, hq)
	a = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = dz
	if dz == 0 {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ap
	if hq != 0 {
		goto gg
	}
gh:
	oo = 36
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = oo
	aq = dz
	hr = ap
	dA = dx
	op = dy
	hs = oo
	goto cA
gd:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = 17587891077132
	dx = 4095
	dy = 12
	ap = 6007
	goto w
ge:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = 140733193388047
	dx = 32767
	dy = 15
	ap = 50021
	goto w
gf:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = 562945658454033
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
	px = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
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
	hU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	dV = dU
	hV = dU<<(uint(pA)%32) + hT + 2
gV:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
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
	wA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	pG = hX << (uint(wA) % 32)
	pH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	pI = 1
	wB = base.I32_rem_u_s(hX, pH-pI)
	dY = wB + pI
	pJ = *(*int32)(unsafe.Add(a, uint32(hU+dY<<2)))
	if pJ == 0 {
		goto gX
	}
	pK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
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
	qC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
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
	is = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	ek = ej
	it = ej<<(uint(qF)%32) + ir + 2
hy:
	el = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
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
	w9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	qL = iv << (uint(w9) % 32)
	qM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	qN = 1
	xa = base.I32_rem_u_s(iv, qM-qN)
	en = xa + qN
	qO = *(*int32)(unsafe.Add(a, uint32(is+en<<2)))
	if qO == 0 {
		goto hA
	}
	qP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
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
	Fn25474(m, x2)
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
