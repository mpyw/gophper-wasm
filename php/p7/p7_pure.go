//go:build !arm64 && !amd64

package p7

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p6"
	"unsafe"
)

func Fn9687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, iQ, b, q, iR, aq, iS, cw, iT, iU, cx, iV, cy, iW, iX, iY int32
	var iZ, bs, i0, cz, i1, i2, i3, i4, i5, i6, i7, i8, cA, i9, cB, cC int32
	var ja, cD, jb, jc, jd, je, jf, jg, jh, cE, ji, cF, jj, jk, jl, cG int32
	var jm, cH, jn, jo, jp, cI, ar, jq, cJ, jr, js, cK, jt, cL, ju, jv int32
	var jw, jx, bt, jy, cM, jz, jA, jB, jC, jD, jE, jF, jG, cN, jH, cO int32
	var cP, jI, cQ, jJ, jK, cR, cS, jL, jM, jN, jO, jP, jQ, cT, jR, cU int32
	var jS, jT, jU, cV, jV, cW, jW, jX, jY, cX, as, jZ, j0, j1, j2, j3 int32
	var cY, j4, j5, j6, cZ, c0, c1, c2, bu, j7, j8, c3, j9, c4, ka, kb int32
	var bv, kc, c5, bw, kd, ke, kf, at, kg, au, kh, c6, av, c7, c8, ki int32
	var kj, aw, kk, kl, km, c9, kn, ko, ax, kp, kq, da, db, kr, ay, ks int32
	var kt, az, ku, kv, kw, kx, ky, dc, kz, kA, kB, dd, aA, kC, kD, kE int32
	var kF, kG, kH, de, kI, df, kJ, kK, kL, kM, dg, kN, dh, kO, di, kP int32
	var kQ, aB, kR, dj, kS, dk, kT, kU, aC, kV, kW, kX, kY, kZ, dl, k0 int32
	var k1, k2, dm, dn, do, dp, k3, k4, k5, k6, dq, k7, k8, dr, k9, ac int32
	var la, lb, lc, ds, ld, le, lf, lg, lh, bx, J, li, dt, lj, lk, ll int32
	var lm, by, ln, lo, lp, lq, du, lr, ls, lt, lu, lv, lw, bz, lx, ly int32
	var lz, lA, dv, lB, lC, dw, lD, lE, lF, lG, dx, lH, lI, dy, lJ, lK int32
	var lL, dz, aD, lM, lN, lO, lP, lQ, dA, lR, lS, lT, dB, aE, lU, lV int32
	var lW, lX, lY, lZ, dC, l5, dD, l6, l7, l8, l9, dE, ma, dF, mb, dG int32
	var mc, md, aF, me, dH, mf, dI, mg, mh, aG, mi, mj, mk, ml, mm, dJ int32
	var mn, mo, mp, dK, mq, mr, dL, ms, mt, mu, dM, mv, dN, mw, mx, dO int32
	var my, mz, mA, mB, dP, mC, dQ, mD, mE, dR, aH, mF, mG, mH, mI, mJ int32
	var dS, mK, mL, mM, dT, mN, mO, mP, mQ, mR, dU, mS, dV, mT, mU, dW int32
	var aI, mV, mW, mX, mY, mZ, dX, m0, m1, m2, dY, bA, m3, m4, dZ, m5 int32
	var d0, m6, m7, aJ, m8, m9, na, nb, nc, d1, nd, ne, nf, d2, bB, ng int32
	var nh, d3, ni, d4, nj, nk, nl, nm, nn, d5, bC, aK, no, aL, np, nq int32
	var nr, ns, nt, d6, nu, nv, nw, d7, nx, d8, d9, ny, ea, nz, nA, nB int32
	var bD, eb, nC, ec, ed, x, nD, nE, aM, ee, nF, ef, nG, nH, nI, nJ int32
	var nK, eg, nL, eh, nM, ei, nN, ej, ad, nO, nP, nQ, nR, nS, ek, nT int32
	var nU, nV, el, nW, em, en, nX, eo, nY, nZ, aN, n0, n1, n2, n3, n4 int32
	var ep, n5, n6, n7, eq, n8, er, n9, es, oa, ob, oc, et, eu, od, ev int32
	var oe, of, ew, og, oh, oi, ex, oj, ok, ol, om, ey, on, ez, oo, op int32
	var oq, eA, or, eB, eC, os, ot, eD, eE, ou, eF, ov, aO, ow, ox, oy int32
	var oz, oA, eG, oB, oC, oD, eH, n, oE, eI, oF, oG, eJ, aP, oH, oI int32
	var oJ, oK, oL, eK, oM, oN, oO, eL, oP, eM, oQ, eN, oR, oS, oT, oU int32
	var oV, oW, eO, oX, eP, oY, oZ, o0, eQ, o1, eR, o2, o3, o4, o5, o6 int32
	var eS, o7, eT, o8, o9, pa, eU, pb, eV, pc, pd, eW, pe, pf, eX, pg int32
	var ph, eY, pi, eZ, pj, pk, pl, e0, pm, e1, pn, po, pp, aQ, pq, pr int32
	var ps, e2, pt, e3, pu, pv, pw, e4, px, e5, py, pz, bE, pA, e6, pB int32
	var pC, e7, pD, e8, pE, pF, aR, pG, e9, pH, fa, pI, pJ, pK, pL, pM int32
	var u, pN, fb, y, ae, bF, bG, pO, pP, bH, pQ, aS, fc, pR, pS, pT int32
	var bI, bJ, bK, aT, pU, fd, af, fe, pV, aU, ff, pW, pX, fg, pY, pZ int32
	var p, p0, bL, p1, p2, bM, p3, aV, fh, p4, p5, z, p6, fi, p7, fj int32
	var fk, bN, bO, fl, bP, fm, fn, bQ, p8, fo, p9, qa, qb, fp, qc, qd int32
	var j, fq, qe, qf, fr, qg, qh, qi, qj, qk, ql, qm, qn, fs, qo, bR int32
	var ft, e, D, aW, qp, qq, fu, qr, qs, qt, fv, qu, qv, fw, fx, fy int32
	var bS, qw, bT, qx, qy, K, fz, qz, fA, bU, A, ag, aX, bV, fB, qA int32
	var fC, fD, qB, fE, qC, fF, qD, ah, aY, bW, ai, qE, fG, qF, qG, qH int32
	var aZ, qI, qJ, qK, qL, qM, qN, qO, fH, qP, qQ, qR, fI, fJ, qS, fK int32
	var fL, fM, qT, fN, qU, qV, qW, fO, fP, bX, fQ, qX, qY, fR, qZ, a0 int32
	var fS, q0, q1, fT, q2, fU, fV, q3, B, fW, q4, fX, fY, q5, q6, q7 int32
	var fZ, q8, q9, ra, rb, rc, W, X, rd, f0, E, L, f1, re, rf, N int32
	var rg, rh, ri, rj, rk, rl, rm, f2, rn, ro, rp, f3, rq, rr, rs, C int32
	var f4, rt, f5, f6, ru, rv, rw, f7, rx, ry, rz, rA, rB, f8, bY, f9 int32
	var rC, rD, ga, rE, rF, rG, rH, r, bZ, rI, aj, rJ, rK, b0, gb, a1 int32
	var rL, rM, rN, rO, a2, ak, rP, rQ, rR, rS, rT, gc, rU, rV, rW, gd int32
	var rX, rY, rZ, r0, r1, r2, r3, r4, ge, r5, gf, r6, r7, gg, r8, gh int32
	var r9, a3, sa, sb, al, sc, sd, se, gi, gj, O, a4, a5, b1, a6, sf int32
	var sg, sh, si, sj, gk, sk, sl, sm, gl, gm, b2, sn, gn, so, sp, gp int32
	var sq, gq, sr, ss, gr, st, gs, su, b3, sv, sw, sx, gt, b4, sy, gu int32
	var sz, sA, sB, gv, sC, sD, a7, sE, gw, sF, sG, sH, sI, sJ, gx, sK int32
	var sL, sM, gy, P, gz, sN, sO, gA, sP, gB, sQ, sR, gC, sS, sT, sU int32
	var sV, sW, sX, gD, sY, sZ, s0, s1, am, gE, s2, gF, s3, gG, s4, s5 int32
	var a8, s6, gH, gI, gJ, s7, s8, a9, s9, gK, ta, gL, tb, tc, gM, td int32
	var gN, te, ba, tf, tg, th, ti, gO, gP, tj, tk, an, F, tl, tm, tn int32
	var o, to, b5, tp, gQ, bb, b6, tq, gR, tr, ts, gS, bc, gT, tt, Y int32
	var Z, gU, tu, b7, gV, gW, tv, gX, tw, gY, gZ, g0, bd, g1, be, g2 int32
	var g3, g4, g5, g6, g7, v, w, g8, g9, ha, hb, hc, hd, he, hf, tx int32
	var ty, tz, hg, hh, tA, b8, tB, tC, hi, tD, hj, tE, tF, tG, bf, tH int32
	var tI, tJ, tK, tL, hk, tM, tN, tO, hl, ao, tP, hm, tQ, tR, hn, tS int32
	var ho, tT, tU, hp, tV, tW, tX, tY, tZ, hq, t0, hr, t1, t2, b9, t3 int32
	var s, G, f, bg, ca, hs, ht, hu, hv, i, Q, hw, t4, H, cb, bh int32
	var t5, cc, cd, aa, hx, ce, hy, cf, hz, cg, hA, hB, hC, ch, t6, hD int32
	var ci, hE, hF, bi, t7, R, t8, t9, ua, ub, uc, hG, ud, hH, ue, bj int32
	var bk, uf, bl, hI, hJ, ug, hK, hL, uh, ui, uj, hM, k, uk, g, t int32
	var hN, ul, cj, um, un, hO, uo, up, uq, ur, us, ut, uu, uv, uw, ux int32
	var uy, uz, hP, uA, uB, uC, uD, uE, uF, hQ, uG, uH, uI, uJ, uK, uL int32
	var ab, I, hR, hS, hT, hU, uM, hV, uN, hW, uO, hX, S, uP, uQ, uR int32
	var T, uS, hY, hZ, h0, uT, ck, h1, uU, bm, uV, uW, ap, h2, uX, uY int32
	var cl, cm, uZ, h3, u0, u1, h4, u2, u3, l, h5, u4, u5, cn, co, u6 int32
	var h6, cp, h7, bn, bo, u7, h8, u8, u9, h9, cq, ia, cr, bp, ib, va int32
	var vb, vc, vd, ve, vf, ic, U, vg, vh, cs, vi, id, vj, ie, ig, bq int32
	var vk, vl, ih, ct, ii, vm, vn, vo, vp, ij, vq, vr, vs, vt, vu, vv int32
	var h, ik, il, im, vw, cu, in, vx, br, vy, vz, io, vA, ip, vB, vC int32
	var vD, iq, vE, ir, vF, vG, vH, is, vI, vJ, it, vK, iu, vL, vM, vN int32
	var iv, vO, iw, vP, vQ, vR, ix, iy, vS, iz, vT, vU, iA, iB, vV, vW int32
	var iC, vX, iD, vY, vZ, v0, iE, iF, v1, iG, v2, v3, iH, v4, iI, v5 int32
	var v6, iJ, v7, v8, iK, v9, iL, wa, wb, wc, c int32
	var wd, we, wf, wg, wh, wi, wj, wk, wl, wm, wn, wo, wp, wq, wr, ws int64
	var wt, wu, wv, ww, wx, wy, wz, wA, wB, wC, wD, wE, wF, wG, wH, wI int64
	var wJ, wK, wL, wM, wN, wO, wP int64
	var wQ, iM, iN, V, iO, cv, iP float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iS, iU, jf, jq, js, jM, jO, j1, kw, kX, lO, mk, mH, mX, na, nr
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nG, nQ, n2, oy, oJ, qJ, qN, q3, q5, q9, rs, ru, ry, rR, r3, sh
	_, _, _, _ = sH, sV, tJ, u4
	d = 0
	iQ = m.G0
	b = iQ - 80
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(d)
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if uint32(q) <= 511 {
		goto aF
	}
	switch q - 512 {
	case 0:
		goto aG
	case 1, 2:
		goto aH
	case 3, 6, 7, 8, 14, 16, 17:
		goto t
	case 4:
		goto E
	case 5:
		goto aI
	case 9:
		goto aJ
	case 10, 11:
		goto aK
	case 12:
		goto aL
	case 13:
		goto aM
	case 15:
		goto aN
	case 18:
		goto aO
	default:
	}
	switch q - 770 {
	case 0:
		goto E
	case 1:
		goto aP
	default:
	}
	if q == 1028 {
		goto aQ
	}
t:
	eF = 0
	Fn11878(m, eF, 8666943, eF)
	a = m.M
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
c:
	c = -1
b:
	m.G0 = b + 80
	return c
d:
	v8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if v8 == 0 {
		goto F
	}
	iK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	v9 = *(*int32)(unsafe.Add(a, uint32(iK)))
	iL = v9 - 1
	*(*int32)(unsafe.Add(a, uint32(iK))) = iL
	if iL != 0 {
		goto F
	}
	wa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11804(m, wa)
	a = m.M
	wb = m.ExcPending
	if wb != 0 {
		goto a
	}
F:
	wc = *(*int32)(unsafe.Add(a, _consts[0]))
	if wc != 0 {
		c = dn
		goto b
	}
	c = 0
	goto b
o:
	iH = Fn11261(m)
	a = m.M
	v4 = m.ExcPending
	if v4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = iH
	iI = Fn11307(m, iH, 0, b+56)
	a = m.M
	v5 = m.ExcPending
	if v5 != 0 {
		goto a
	}
	v6 = int32(*(*uint8)(unsafe.Add(a, uint32(iI)+9)))
	if v6 == 0 {
		goto d
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	v7 = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = v7 + 1
	goto d
G:
	iB = 0
	Fn11878(m, iB, iA, iB)
	a = m.M
	vV = m.ExcPending
	if vV != 0 {
		goto a
	}
	vW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if vW == 0 {
		goto H
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vX = *(*int32)(unsafe.Add(a, uint32(iC)))
	iD = vX - 1
	*(*int32)(unsafe.Add(a, uint32(iC))) = iD
	if iD != 0 {
		goto H
	}
	vY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11804(m, vY)
	a = m.M
	vZ = m.ExcPending
	if vZ != 0 {
		goto a
	}
H:
	v0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if v0 == 0 {
		goto c
	}
	iE = -1
	iF = *(*int32)(unsafe.Add(a, uint32(l0)))
	v1 = *(*int32)(unsafe.Add(a, uint32(iF)))
	iG = v1 - 1
	*(*int32)(unsafe.Add(a, uint32(iF))) = iG
	if iG != 0 {
		c = iE
		goto b
	}
	v2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn11804(m, v2)
	a = m.M
	v3 = m.ExcPending
	if v3 != 0 {
		goto a
	}
	c = iE
	goto b
I:
	vJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if vJ == 0 {
		goto J
	}
	it = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vK = *(*int32)(unsafe.Add(a, uint32(it)))
	iu = vK - 1
	*(*int32)(unsafe.Add(a, uint32(it))) = iu
	if iu != 0 {
		goto J
	}
	vL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11804(m, vL)
	a = m.M
	vM = m.ExcPending
	if vM != 0 {
		goto a
	}
J:
	vN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if vN == 0 {
		goto K
	}
	iv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	vO = *(*int32)(unsafe.Add(a, uint32(iv)))
	iw = vO - 1
	*(*int32)(unsafe.Add(a, uint32(iv))) = iw
	if iw != 0 {
		goto K
	}
	vP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11804(m, vP)
	a = m.M
	vQ = m.ExcPending
	if vQ != 0 {
		goto a
	}
K:
	vR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if vR == 0 {
		goto c
	}
	ix = -1
	iy = *(*int32)(unsafe.Add(a, uint32(l0)))
	vS = *(*int32)(unsafe.Add(a, uint32(iy)))
	iz = vS - 1
	*(*int32)(unsafe.Add(a, uint32(iy))) = iz
	if iz != 0 {
		c = ix
		goto b
	}
	vT = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn11804(m, vT)
	a = m.M
	vU = m.ExcPending
	if vU != 0 {
		goto a
	}
	c = ix
	goto b
aG:
	tG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if tG != 0 {
		goto aR
	}
	Fn11874(m, 64, 8765215, 0)
	a = m.M
	vI = m.ExcPending
	if vI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	gM = -1
	td = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if td != 0 {
		c = gM
		goto b
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	te = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(te)+8))
	tf = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+8))
	th = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ti = *(*int32)(unsafe.Add(a, uint32(th)+8))
	gO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gO
	if gN != 0 {
		goto aS
	}
	an = gO
aT:
	F = Fn10044(m, ti)
	a = m.M
	tl = m.ExcPending
	if tl != 0 {
		goto a
	}
	tm = *(*int32)(unsafe.Add(a, uint32(F)+24))
	tn = *(*int32)(unsafe.Add(a, uint32(F)+16))
	o = Fn9490(m, (tm-int32(uint32(tn^-1)>>30)&1)<<4+56)
	a = m.M
	to = m.ExcPending
	if to != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	b5 = o + 8
	Fn11602(m, b5, F)
	a = m.M
	tp = m.ExcPending
	if tp != 0 {
		goto a
	}
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(b5)+24)) = gQ
	bb = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if bb == gQ {
		goto u
	}
	b6 = o + 40
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(F)+19)))
	if tq&2 == 0 {
		goto L
	}
	gR = *(*int32)(unsafe.Add(a, uint32(F)+176))
	if gR == 0 {
		goto L
	}
	tr = *(*int32)(unsafe.Add(a, _consts[2]))
	ts = *(*int32)(unsafe.Add(a, uint32(tr+gR)))
	gS = ts
aU:
	bc = *(*int32)(unsafe.Add(a, uint32(gS)))
	gT = bc + bb<<4
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if tt != 1 {
		goto aV
	}
	g0 = bb & 3
	if g0 != 0 {
		goto aW
	}
	g6 = b6
	g7 = bc
aX:
	if uint32((bb-1)&268435455) < 3 {
		goto u
	}
	v = g6
	w = g7
aY:
	wE = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = wE
	wF = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(v))) = wF
	g8 = 24
	wG = *(*int64)(unsafe.Add(a, uint32(w+g8)))
	*(*int64)(unsafe.Add(a, uint32(v+g8))) = wG
	g9 = 16
	wH = *(*int64)(unsafe.Add(a, uint32(w+g9)))
	*(*int64)(unsafe.Add(a, uint32(v+g9))) = wH
	ha = 40
	wI = *(*int64)(unsafe.Add(a, uint32(w+ha)))
	*(*int64)(unsafe.Add(a, uint32(v+ha))) = wI
	hb = 32
	wJ = *(*int64)(unsafe.Add(a, uint32(w+hb)))
	*(*int64)(unsafe.Add(a, uint32(v+hb))) = wJ
	hc = 48
	wK = *(*int64)(unsafe.Add(a, uint32(w+hc)))
	*(*int64)(unsafe.Add(a, uint32(v+hc))) = wK
	hd = 56
	wL = *(*int64)(unsafe.Add(a, uint32(w+hd)))
	*(*int64)(unsafe.Add(a, uint32(v+hd))) = wL
	he = -64
	hf = w - he
	if hf != gT {
		v = v - he
		w = hf
		goto aY
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l0))) = b5
	*(*int32)(unsafe.Add(a, uint32(o))) = tg
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = ba
	tx = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = tx | 16
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+4)))
	if ty&64 == 0 {
		goto aZ
	}
	hg = 6
a0:
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = hg
	if an != 0 {
		goto a1
	}
a2:
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if tC == 0 {
		goto M
	}
	hi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tD = *(*int32)(unsafe.Add(a, uint32(hi)))
	hj = tD - 1
	*(*int32)(unsafe.Add(a, uint32(hi))) = hj
	if hj != 0 {
		goto M
	}
	tE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11804(m, tE)
	a = m.M
	tF = m.ExcPending
	if tF != 0 {
		goto a
	}
M:
	c = 0
	goto b
aI:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	sE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(sE)+8))
	if l2 == 0 {
		goto a3
	}
	sH = 25639324
	wA = *(*int64)(unsafe.Add(a, _consts[3]))
	sI = *(*int32)(unsafe.Add(a, uint32(l2)+320))
	*(*int32)(unsafe.Add(a, _consts[3])) = sI
	sJ = int32(*(*uint16)(unsafe.Add(a, uint32(a7))))
	if sJ&65534 == 64 {
		goto a4
	}
	gx = 4
a5:
	sK = *(*int32)(unsafe.Add(a, uint32(a7+gx)))
	*(*int32)(unsafe.Add(a, _consts[4])) = sK
	sL = Fn9687(m, b+40, a7, l2, b+76, l4)
	a = m.M
	sM = m.ExcPending
	if sM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[3])) = wA
	gy = sL
a6:
	P = -1
	if gy != 0 {
		c = P
		goto b
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if gz != 6 {
		goto a7
	}
	gC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if l2 == 0 {
		goto a8
	}
	sV = 25639324
	wB = *(*int64)(unsafe.Add(a, _consts[3]))
	sW = *(*int32)(unsafe.Add(a, uint32(l2)+320))
	*(*int32)(unsafe.Add(a, _consts[3])) = sW
	sX = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if sX&65534 == 64 {
		goto a9
	}
	gD = 4
ba:
	sY = *(*int32)(unsafe.Add(a, uint32(l1+gD)))
	*(*int32)(unsafe.Add(a, _consts[4])) = sY
	sZ = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	s0 = Fn9963(m, gw, gC, l2, sZ)
	a = m.M
	s1 = m.ExcPending
	if s1 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[3])) = wB
	am = s0
bb:
	if am == 0 {
		goto bc
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(am)))
	s6 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(am)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gH
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s6
	*(*int32)(unsafe.Add(a, uint32(l0))) = a8
	if gH&65280 == 0 {
		goto N
	}
	gI = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if gI&15 != 8 {
		goto bd
	}
	gJ = 0
be:
	if gJ == 0 {
		goto bf
	}
	Fn11809(m, l0)
	a = m.M
	s8 = m.ExcPending
	if s8 != 0 {
		goto a
	}
N:
	a9 = 0
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if s9 == a9 {
		c = a9
		goto b
	}
	gK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ta = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = ta - 1
	*(*int32)(unsafe.Add(a, uint32(gK))) = gL
	if gL != 0 {
		c = a9
		goto b
	}
	tb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11804(m, tb)
	a = m.M
	tc = m.ExcPending
	if tc != 0 {
		goto a
	}
	c = a9
	goto b
aN:
	bY = -1
	f9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	rC = *(*int32)(unsafe.Add(a, uint32(f9)+8))
	rD = int32(*(*uint16)(unsafe.Add(a, uint32(f9)+2)))
	ga = Fn10054(m, rC, int32(uint32(rD)>>2)|512, l2)
	a = m.M
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
	if ga == 0 {
		c = bY
		goto b
	}
	rF = Fn9574(m, l0, ga)
	a = m.M
	rG = m.ExcPending
	if rG != 0 {
		goto a
	}
	if rF != 0 {
		c = bY
		goto b
	}
	rH = 1
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(rH)
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	rI = int32(*(*uint16)(unsafe.Add(a, uint32(r)+2)))
	if rI != 0 {
		goto bg
	}
	al = bZ << 4
	if 32769 <= uint32(al) {
		goto bh
	}
	gi = b - (al+15)&-16
	m.G0 = gi
	gj = bZ
	O = gi
bi:
	if gj != 0 {
		goto bj
	}
bk:
	gq = *(*int32)(unsafe.Add(a, uint32(l0)))
	sr = *(*int32)(unsafe.Add(a, uint32(gq)+20))
	ss = *(*int32)(unsafe.Add(a, uint32(sr)+64))
	gr = m.T0[ss].(func(*base.Module, int32) int32)(m, gq)
	a = m.M
	st = m.ExcPending
	if st != 0 {
		goto a
	}
	if gr != 0 {
		goto bl
	}
bm:
	sx = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if sx != 0 {
		goto bn
	}
bo:
	if uint32(al) <= 32768 {
		goto O
	}
	Fn9443(m, O)
	a = m.M
	sA = m.ExcPending
	if sA != 0 {
		goto a
	}
O:
	sB = *(*int32)(unsafe.Add(a, _consts[0]))
	if sB == 0 {
		goto bp
	}
	gv = *(*int32)(unsafe.Add(a, uint32(l0)))
	sC = *(*int32)(unsafe.Add(a, uint32(gv)+4))
	*(*int32)(unsafe.Add(a, uint32(gv)+4)) = sC | 256
	Fn11805(m, l0)
	a = m.M
	sD = m.ExcPending
	if sD != 0 {
		goto a
	}
	c = bY
	goto b
E:
	u = -1
	pN = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if pN != 0 {
		c = u
		goto b
	}
	if q != 516 {
		goto bq
	}
	fb = 12
br:
	y = *(*int32)(unsafe.Add(a, uint32(fb+l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if q == 516 {
		goto bs
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	pY = *(*int32)(unsafe.Add(a, uint32(fg)+8))
	pZ = int32(*(*uint16)(unsafe.Add(a, uint32(fg)+2)))
	p = Fn10054(m, pY, int32(uint32(pZ)>>2)|512, l2)
	a = m.M
	p0 = m.ExcPending
	if p0 != 0 {
		goto a
	}
	if p == 0 {
		c = u
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if bL&1 != 0 {
		goto bt
	}
	bM = bL
bu:
	if bM != 0 {
		e = bM
		D = p
		goto h
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(p3)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(p)+260))
	if fh != 0 {
		goto bv
	}
	z = Fn11259(m, p+44, aV)
	a = m.M
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	if z != 0 {
		goto bw
	}
	qb = *(*int32)(unsafe.Add(a, uint32(p)+220))
	if qb != 0 {
		goto bx
	}
	Fn10091(m, p, aV)
	a = m.M
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	c = u
	goto b
by:
	pK = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if pK != 0 {
		goto c
	}
	pL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn9833(m, l0, pL, l2, l2, 0)
	a = m.M
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	c = d
	goto b
aH:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto bz
	}
	oy = 25639324
	wt = *(*int64)(unsafe.Add(a, _consts[3]))
	oz = *(*int32)(unsafe.Add(a, uint32(l2)+320))
	*(*int32)(unsafe.Add(a, _consts[3])) = oz
	oA = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	if oA&65534 == 64 {
		goto bA
	}
	eG = 4
bB:
	oB = *(*int32)(unsafe.Add(a, uint32(aO+eG)))
	*(*int32)(unsafe.Add(a, _consts[4])) = oB
	oC = Fn9687(m, b+56, aO, l2, b+76, l4)
	a = m.M
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[3])) = wt
	eH = oC
bC:
	n = -1
	if eH != 0 {
		c = n
		goto b
	}
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if oE == 1 {
		goto bD
	}
	oF = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if oF != 514 {
		goto P
	}
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if oG != 1 {
		goto P
	}
	eJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(eJ)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eJ
	c = 0
	goto b
bE:
	nl = Fn11261(m)
	a = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = nl
	nn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if nn == 0 {
		c = d
		goto b
	}
	d5 = d
	bC = d
bF:
	aK = *(*int32)(unsafe.Add(a, uint32(l1+12+bC<<2)))
	no = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	if no == 258 {
		goto bG
	}
	ad = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	if ad != 0 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
bI:
	aN = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if l2 == 0 {
		goto bJ
	}
	n2 = 25639324
	ws = *(*int64)(unsafe.Add(a, _consts[3]))
	n3 = *(*int32)(unsafe.Add(a, uint32(l2)+320))
	*(*int32)(unsafe.Add(a, _consts[3])) = n3
	n4 = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	if n4&65534 == 64 {
		goto bK
	}
	ep = 4
bL:
	n5 = *(*int32)(unsafe.Add(a, uint32(aN+ep)))
	*(*int32)(unsafe.Add(a, _consts[4])) = n5
	n6 = Fn9687(m, b+40, aN, l2, b+76, l4)
	a = m.M
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[3])) = ws
	eq = n6
bM:
	if eq != 0 {
		goto bN
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l0)))
	og = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if og == 0 {
		goto bO
	}
	ok = Fn9599(m, ew, b+56, b+40)
	a = m.M
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	if ok == -1 {
		goto I
	}
	om = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if om == 0 {
		goto Q
	}
	ey = *(*int32)(unsafe.Add(a, uint32(b)+56))
	on = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = on - 1
	*(*int32)(unsafe.Add(a, uint32(ey))) = ez
	if ez != 0 {
		goto Q
	}
	oo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11804(m, oo)
	a = m.M
	op = m.ExcPending
	if op != 0 {
		goto a
	}
Q:
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if oq == 0 {
		goto j
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	or = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = or - 1
	*(*int32)(unsafe.Add(a, uint32(eA))) = eB
	if eB != 0 {
		goto j
	}
	eC = b + 40
bP:
	os = *(*int32)(unsafe.Add(a, uint32(eC)))
	Fn11804(m, os)
	a = m.M
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
j:
	eD = 0
	eE = bC + 1
	ou = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(eE) < uint32(ou) {
		d5 = eD
		bC = eE
		goto bF
	}
	c = eD
	goto b
bQ:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto bR
	}
	na = 25639324
	wp = *(*int64)(unsafe.Add(a, _consts[3]))
	nb = *(*int32)(unsafe.Add(a, uint32(l2)+320))
	*(*int32)(unsafe.Add(a, _consts[3])) = nb
	nc = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	if nc&65534 == 64 {
		goto bS
	}
	d1 = 4
bT:
	nd = *(*int32)(unsafe.Add(a, uint32(aJ+d1)))
	*(*int32)(unsafe.Add(a, _consts[4])) = nd
	ne = Fn9687(m, b+40, aJ, l2, b+76, l4)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[3])) = wp
	d2 = ne
bU:
	if d2 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	bB = Fn11661(m, l0, b+56, b+40)
	a = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if nh == 0 {
		c = bB
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ni = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = ni - 1
	*(*int32)(unsafe.Add(a, uint32(d3))) = d4
	if d4 != 0 {
		c = bB
		goto b
	}
	nj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11804(m, nj)
	a = m.M
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	c = bB
	goto b
bV:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto bW
	}
	mX = 25639324
	wo = *(*int64)(unsafe.Add(a, _consts[3]))
	mY = *(*int32)(unsafe.Add(a, uint32(l2)+320))
	*(*int32)(unsafe.Add(a, _consts[3])) = mY
	mZ = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	if mZ&65534 == 64 {
		goto bX
	}
	dX = 4
bY:
	m0 = *(*int32)(unsafe.Add(a, uint32(aI+dX)))
	*(*int32)(unsafe.Add(a, _consts[4])) = m0
	m1 = Fn9687(m, b+40, aI, l2, b+76, l4)
	a = m.M
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[3])) = wo
	dY = m1
bZ:
	if dY != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	bA = Fn11656(m, l0, b+56, b+40)
	a = m.M
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if m4 == 0 {
		c = bA
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m5 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = m5 - 1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d0
	if d0 != 0 {
		c = bA
		goto b
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11804(m, m6)
	a = m.M
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	c = bA
	goto b
aO:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto b0
	}
	mH = 25639324
	wl = *(*int64)(unsafe.Add(a, _consts[3]))
	mI = *(*int32)(unsafe.Add(a, uint32(l2)+320))
	*(*int32)(unsafe.Add(a, _consts[3])) = mI
	mJ = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	if mJ&65534 == 64 {
		goto b1
	}
	dS = 4
b2:
	mK = *(*int32)(unsafe.Add(a, uint32(aH+dS)))
	*(*int32)(unsafe.Add(a, _consts[4])) = mK
	mL = Fn9687(m, b+56, aH, l2, b+76, l4)
	a = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[3])) = wl
	dT = mL
b3:
	if dT != 0 {
		goto c
	}
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if 2 <= uint32(mN) {
		goto b4
	}
	mO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	mP = Fn9686(m, l0, mO, l2, b+76, l4)
	a = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if mR == 0 {
		goto R
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mS = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = mS - 1
	*(*int32)(unsafe.Add(a, uint32(dU))) = dV
	if dV != 0 {
		goto R
	}
	mT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11804(m, mT)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
R:
	if mP != 0 {
		goto b5
	}
	dW = 0
b6:
	c = dW
	goto b
aP:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto b7
	}
	mk = 25639324
	wi = *(*int64)(unsafe.Add(a, _consts[3]))
	ml = *(*int32)(unsafe.Add(a, uint32(l2)+320))
	*(*int32)(unsafe.Add(a, _consts[3])) = ml
	mm = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	if mm&65534 == 64 {
		goto b8
	}
	dJ = 4
b9:
	mn = *(*int32)(unsafe.Add(a, uint32(aG+dJ)))
	*(*int32)(unsafe.Add(a, _consts[4])) = mn
	mo = Fn9687(m, b+56, aG, l2, b+76, l4)
	a = m.M
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[3])) = wi
	dK = mo
ca:
	if dK != 0 {
		goto c
	}
	mq = Fn11668(m, b+56)
	a = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	if mq != 0 {
		goto cb
	}
	my = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	mz = Fn9686(m, l0, my, l2, b+76, l4)
	a = m.M
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if mB == 0 {
		goto S
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mC = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = mC - 1
	*(*int32)(unsafe.Add(a, uint32(dP))) = dQ
	if dQ != 0 {
		goto S
	}
	mD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11804(m, mD)
	a = m.M
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
S:
	if mz != 0 {
		goto cc
	}
	dR = 0
cd:
	c = dR
	goto b
aM:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto ce
	}
	lO = 25639324
	wh = *(*int64)(unsafe.Add(a, _consts[3]))
	lP = *(*int32)(unsafe.Add(a, uint32(l2)+320))
	*(*int32)(unsafe.Add(a, _consts[3])) = lP
	lQ = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	if lQ&65534 == 64 {
		goto cf
	}
	dA = 4
cg:
	lR = *(*int32)(unsafe.Add(a, uint32(aD+dA)))
	*(*int32)(unsafe.Add(a, _consts[4])) = lR
	lS = Fn9687(m, b+56, aD, l2, b+76, l4)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[3])) = wh
	dB = lS
ch:
	aE = -1
	if dB != 0 {
		c = aE
		goto b
	}
	lU = Fn11668(m, b+56)
	a = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	if lU != 0 {
		goto ci
	}
	lW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	lX = Fn9686(m, b+40, lW, l2, b+76, l4)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	if lX != 0 {
		goto cj
	}
	l8 = Fn11668(m, b+40)
	a = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	if l8 != 0 {
		goto ck
	}
	dE = 2
cl:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dE
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if ma == 0 {
		goto v
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	mb = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = mb - 1
	*(*int32)(unsafe.Add(a, uint32(dF))) = dG
	if dG != 0 {
		goto v
	}
	mc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11804(m, mc)
	a = m.M
	md = m.ExcPending
	if md != 0 {
		goto a
	}
v:
	aF = 0
	me = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if me == aF {
		c = aF
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mf = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = mf - 1
	*(*int32)(unsafe.Add(a, uint32(dH))) = dI
	if dI != 0 {
		c = aF
		goto b
	}
	mg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11804(m, mg)
	a = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	c = aF
	goto b
cm:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto cn
	}
	kX = 25639324
	wf = *(*int64)(unsafe.Add(a, _consts[3]))
	kY = *(*int32)(unsafe.Add(a, uint32(l2)+320))
	*(*int32)(unsafe.Add(a, _consts[3])) = kY
	kZ = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	if kZ&65534 == 64 {
		goto co
	}
	dl = 4
cp:
	k0 = *(*int32)(unsafe.Add(a, uint32(aC+dl)))
	*(*int32)(unsafe.Add(a, _consts[4])) = k0
	k1 = Fn9687(m, b+56, aC, l2, b+76, l4)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[3])) = wf
	dm = k1
cq:
	dn = -1
	if dm != 0 {
		c = dn
		goto b
	}
	do = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if do == dp {
		goto cr
	}
	switch do - 5 {
	case 0:
		goto cs
	case 1:
		goto ct
	case 2:
		goto cu
	case 3:
		goto cv
	case 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto cw
	case 13:
		goto cx
	default:
	}
	k4 = Fn11642(m, b+56, 0)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = k4
	goto d
aL:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto cy
	}
	kw = 25639324
	we = *(*int64)(unsafe.Add(a, _consts[3]))
	kx = *(*int32)(unsafe.Add(a, uint32(l2)+320))
	*(*int32)(unsafe.Add(a, _consts[3])) = kx
	ky = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	if ky&65534 == 64 {
		goto cz
	}
	dc = 4
cA:
	kz = *(*int32)(unsafe.Add(a, uint32(az+dc)))
	*(*int32)(unsafe.Add(a, _consts[4])) = kz
	kA = Fn9687(m, b+56, az, l2, b+76, l4)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[3])) = we
	dd = kA
cB:
	aA = -1
	if dd != 0 {
		c = aA
		goto b
	}
	kC = Fn11668(m, b+56)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	if kC != 0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
w:
	aB = 0
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if kR == aB {
		c = aB
		goto b
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kS = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = kS - 1
	*(*int32)(unsafe.Add(a, uint32(dj))) = dk
	if dk != 0 {
		c = aB
		goto b
	}
	kT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11804(m, kT)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	c = aB
	goto b
cD:
	if l2 == 0 {
		goto cE
	}
	ko = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if ko == 1 {
		goto cF
	}
	da = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if da == 0 {
		goto cG
	}
	ay = *(*int32)(unsafe.Add(a, uint32(da)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ay
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+4)))
	if ks&64 != 0 {
		goto cH
	}
	kt = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = kt + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	c = d
	goto b
cI:
	if l2 != 0 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	km = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = km
	c = d
	goto b
cK:
	ke = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	kf = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	at = Fn9964(m, ke, l2, kf)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	if at != 0 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto c
cM:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	kc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c5
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = kc
	*(*int32)(unsafe.Add(a, uint32(l0))) = bv
	bw = 0
	if c5&65280 == bw {
		c = bw
		goto b
	}
	kd = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = kd + 1
	c = bw
	goto b
cN:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto cO
	}
	j1 = 25639324
	wd = *(*int64)(unsafe.Add(a, _consts[3]))
	j2 = *(*int32)(unsafe.Add(a, uint32(l2)+320))
	*(*int32)(unsafe.Add(a, _consts[3])) = j2
	j3 = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	if j3&65534 == 64 {
		goto cP
	}
	cY = 4
cQ:
	j4 = *(*int32)(unsafe.Add(a, uint32(as+cY)))
	*(*int32)(unsafe.Add(a, _consts[4])) = j4
	j5 = Fn9687(m, b+56, as, l2, b+76, l4)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[3])) = wd
	cZ = j5
cR:
	if cZ != 0 {
		goto c
	}
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if c0 == 14 {
		goto cS
	}
	c1 = 0
cT:
	if c0 == 13 {
		goto cU
	}
	c2 = c1
cV:
	bu = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, l0, b+56)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if j8 == 0 {
		c = bu
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	j9 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = j9 - 1
	*(*int32)(unsafe.Add(a, uint32(c3))) = c4
	if c4 != 0 {
		c = bu
		goto b
	}
	ka = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11804(m, ka)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	c = bu
	goto b
aF:
	if q <= 258 {
		goto cW
	}
	switch q - 259 {
	case 0:
		goto bV
	case 1:
		goto bQ
	case 2:
		goto cm
	default:
		goto t
	case 10:
		goto cN
	case 16:
		goto cD
	}
cW:
	switch q + -64 {
	case 0:
		goto cM
	case 1:
		goto cK
	case 2:
		goto by
	default:
	}
	if q == 2 {
		goto cI
	}
	if q != 129 {
		goto t
	}
	iR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if iR != 0 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23161624
	c = d
	goto b
aK:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 != 0 {
		goto cX
	}
	jC = Fn9687(m, b+56, ar, 0, b+76, l4)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	if jC != 0 {
		goto c
	}
	jE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	jF = Fn9687(m, b+40, jE, 0, b+76, l4)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	cN = jF
cY:
	if cN != 0 {
		goto cZ
	}
	cR = b + 40
	cS = b + 56
	jL = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if jL == 522 {
		goto c0
	}
	jO = Fn11698(m, l0, cR, cS)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
c1:
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if jQ == 0 {
		goto T
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jR = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = jR - 1
	*(*int32)(unsafe.Add(a, uint32(cT))) = cU
	if cU != 0 {
		goto T
	}
	jS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11804(m, jS)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
T:
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if jU == 0 {
		goto U
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jV = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = jV - 1
	*(*int32)(unsafe.Add(a, uint32(cV))) = cW
	if cW != 0 {
		goto U
	}
	jW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11804(m, jW)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
U:
	jY = *(*int32)(unsafe.Add(a, _consts[0]))
	if jY != 0 {
		goto c2
	}
	cX = 0
c3:
	c = cX
	goto b
aJ:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 != 0 {
		goto c4
	}
	i4 = Fn9687(m, b+56, aq, 0, b+76, l4)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	if i4 != 0 {
		goto c
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i7 = Fn9687(m, b+40, i6, 0, b+76, l4)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	cA = i7
c5:
	if cA != 0 {
		goto c6
	}
	jd = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	je = *(*int32)(unsafe.Add(a, uint32(jd<<2)+uint32(_consts[6])))
	jf = m.T0[je].(func(*base.Module, int32, int32, int32) int32)(m, l0, b+56, b+40)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if jh == 0 {
		goto V
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ji = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = ji - 1
	*(*int32)(unsafe.Add(a, uint32(cE))) = cF
	if cF != 0 {
		goto V
	}
	jj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11804(m, jj)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
V:
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if jl == 0 {
		goto W
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jm = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = jm - 1
	*(*int32)(unsafe.Add(a, uint32(cG))) = cH
	if cH != 0 {
		goto W
	}
	jn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11804(m, jn)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
W:
	jp = *(*int32)(unsafe.Add(a, _consts[0]))
	if jp != 0 {
		goto c7
	}
	cI = 0
c8:
	c = cI
	goto b
c4:
	iS = 25639324
	cw = *(*int32)(unsafe.Add(a, _consts[3]))
	iT = *(*int32)(unsafe.Add(a, uint32(l2)+320))
	*(*int32)(unsafe.Add(a, _consts[3])) = iT
	iU = 25639328
	cx = *(*int32)(unsafe.Add(a, _consts[4]))
	iV = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if iV&65534 == 64 {
		goto c9
	}
	cy = 4
da:
	iW = *(*int32)(unsafe.Add(a, uint32(aq+cy)))
	*(*int32)(unsafe.Add(a, _consts[4])) = iW
	iX = Fn9687(m, b+56, aq, l2, b+76, l4)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = cx
	*(*int32)(unsafe.Add(a, _consts[3])) = cw
	if iX != 0 {
		goto c
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(l2)+320))
	*(*int32)(unsafe.Add(a, _consts[3])) = iZ
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i0 = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	if i0&65534 == 64 {
		goto db
	}
	cz = 4
dc:
	i1 = *(*int32)(unsafe.Add(a, uint32(bs+cz)))
	*(*int32)(unsafe.Add(a, _consts[4])) = i1
	i2 = Fn9687(m, b+40, bs, l2, b+76, l4)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = cx
	*(*int32)(unsafe.Add(a, _consts[3])) = cw
	cA = i2
	goto c5
c9:
	cy = 20
	goto da
a:
	return 0
db:
	cz = 20
	goto dc
c6:
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if i9 == 0 {
		goto c
	}
	cB = -1
	cC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ja = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = ja - 1
	*(*int32)(unsafe.Add(a, uint32(cC))) = cD
	if cD != 0 {
		c = cB
		goto b
	}
	jb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11804(m, jb)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	c = cB
	goto b
c7:
	cI = -1
	goto c8
cX:
	jq = 25639324
	cJ = *(*int32)(unsafe.Add(a, _consts[3]))
	jr = *(*int32)(unsafe.Add(a, uint32(l2)+320))
	*(*int32)(unsafe.Add(a, _consts[3])) = jr
	js = 25639328
	cK = *(*int32)(unsafe.Add(a, _consts[4]))
	jt = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	if jt&65534 == 64 {
		goto dd
	}
	cL = 4
de:
	ju = *(*int32)(unsafe.Add(a, uint32(ar+cL)))
	*(*int32)(unsafe.Add(a, _consts[4])) = ju
	jv = Fn9687(m, b+56, ar, l2, b+76, l4)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = cK
	*(*int32)(unsafe.Add(a, _consts[3])) = cJ
	if jv != 0 {
		goto c
	}
	jx = *(*int32)(unsafe.Add(a, uint32(l2)+320))
	*(*int32)(unsafe.Add(a, _consts[3])) = jx
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	jy = int32(*(*uint16)(unsafe.Add(a, uint32(bt))))
	if jy&65534 == 64 {
		goto df
	}
	cM = 4
dg:
	jz = *(*int32)(unsafe.Add(a, uint32(bt+cM)))
	*(*int32)(unsafe.Add(a, _consts[4])) = jz
	jA = Fn9687(m, b+40, bt, l2, b+76, l4)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = cK
	*(*int32)(unsafe.Add(a, _consts[3])) = cJ
	cN = jA
	goto cY
dd:
	cL = 20
	goto de
df:
	cM = 20
	goto dg
cZ:
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if jH == 0 {
		goto c
	}
	cO = -1
	cP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jI = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = jI - 1
	*(*int32)(unsafe.Add(a, uint32(cP))) = cQ
	if cQ != 0 {
		c = cO
		goto b
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11804(m, jJ)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	c = cO
	goto b
c0:
	jM = Fn11697(m, l0, cR, cS)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	goto c1
c2:
	cX = -1
	goto c3
cO:
	jZ = Fn9687(m, b+56, as, 0, b+76, l4)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	cZ = jZ
	goto cR
cP:
	cY = 20
	goto cQ
cS:
	c1 = 8569
	goto cT
cU:
	c2 = 8568
	goto cV
cL:
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	kh = *(*int32)(unsafe.Add(a, uint32(at)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c6
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = kh
	*(*int32)(unsafe.Add(a, uint32(l0))) = au
	av = 0
	if c6&65280 == av {
		c = av
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if c7&15 != 8 {
		goto dh
	}
	c8 = 0
di:
	if c8 == 0 {
		goto dj
	}
	Fn11809(m, l0)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	c = av
	goto b
dh:
	c8 = c7 & 128
	goto di
dj:
	ki = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = ki + 1
	c = av
	goto b
cJ:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aw
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+4)))
	if kk&64 == 0 {
		kl = *(*int32)(unsafe.Add(a, uint32(aw)))
		*(*int32)(unsafe.Add(a, uint32(aw))) = kl + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	c = d
	goto b
cE:
	c9 = 0
	Fn11878(m, c9, 8777572, c9)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	goto c
cF:
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ax
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+4)))
	if kp&64 == 0 {
		kq = *(*int32)(unsafe.Add(a, uint32(ax)))
		*(*int32)(unsafe.Add(a, uint32(ax))) = kq + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	c = d
	goto b
cG:
	db = 0
	Fn11878(m, db, 8462955, db)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	goto c
cH:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	c = d
	goto b
cy:
	ku = Fn9687(m, b+56, az, 0, b+76, l4)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	dd = ku
	goto cB
cz:
	dc = 20
	goto cA
cC:
	kE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	kF = Fn9686(m, b+40, kE, l2, b+76, l4)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	if kF != 0 {
		goto dk
	}
	kL = Fn11668(m, b+40)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	if kL != 0 {
		goto dl
	}
	dg = 2
dm:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dg
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if kN == 0 {
		goto w
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	kO = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = kO - 1
	*(*int32)(unsafe.Add(a, uint32(dh))) = di
	if di != 0 {
		goto w
	}
	kP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11804(m, kP)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	goto w
dk:
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if kH == 0 {
		c = aA
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kI = *(*int32)(unsafe.Add(a, uint32(de)))
	df = kI - 1
	*(*int32)(unsafe.Add(a, uint32(de))) = df
	if df != 0 {
		c = aA
		goto b
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11804(m, kJ)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	c = aA
	goto b
dl:
	dg = 3
	goto dm
cn:
	kV = Fn9687(m, b+56, aC, 0, b+76, l4)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	dm = kV
	goto cq
co:
	dl = 20
	goto cp
cr:
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k3
	wg = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0))) = wg
	c = 0
	goto b
cx:
	lK = Fn11668(m, b+56)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	if lK != 0 {
		goto dn
	}
	dz = 2
do:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dz
	goto d
cw:
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	ls = *(*int32)(unsafe.Add(a, _consts[7]))
	lt = Fn11606(m, ls)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l0))) = lt
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	switch lv - 1 {
	case 0:
		goto d
	default:
	case 4:
		goto dp
	case 6:
		goto dq
	}
X:
	dw = Fn11261(m)
	a = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	lE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(lE)+24)) = dw
	lF = *(*int32)(unsafe.Add(a, _consts[8]))
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+76))
	dx = Fn11292(m, dw, lG, b+56)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+9)))
	if lI == 0 {
		goto d
	}
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	lJ = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = lJ + 1
	goto d
cu:
	switch dp - 1 {
	case 0:
		goto dr
	default:
		goto o
	case 4:
		goto ds
	case 7:
		goto dt
	}
ct:
	dq = Fn11655(m, b+56)
	a = m.M
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dq
	k8 = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	if k8&64 != 0 {
		goto du
	}
	dr = 262
dv:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dr
	goto d
cs:
	wQ = Fn11654(m, b+56)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = wQ
	goto d
du:
	dr = 6
	goto dv
dt:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+56))
	la = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	lb = *(*int32)(unsafe.Add(a, _consts[9]))
	if la == lb {
		goto o
	}
	lc = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	if lc != 0 {
		goto p
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	ld = *(*int32)(unsafe.Add(a, uint32(ds)+100))
	if ld != 0 {
		goto p
	}
	le = *(*int32)(unsafe.Add(a, uint32(ds)+56))
	if le != 2075 {
		goto p
	}
	lf = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if lf&-1073741824 == 1073741824 {
		goto p
	}
	lg = Fn11543(m, ac)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = lg
	goto d
dr:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23161624
	goto d
ds:
	iM = *(*float64)(unsafe.Add(a, uint32(b)+56))
	if base.F64_eq(iM, iM) != 0 {
		goto o
	}
	Fn11645(m, 7)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	goto o
p:
	bx = 1
	J = Fn11596(m, b+56, bx)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	if J == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
		*(*int32)(unsafe.Add(a, uint32(l0))) = 23161624
		goto d
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lj = *(*int32)(unsafe.Add(a, uint32(dt)+16))
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+24))
	if lk != 0 {
		by = bx
		goto Y
	}
	ll = *(*int32)(unsafe.Add(a, uint32(dt)+20))
	if ll != 23223184 {
		by = bx
		goto Y
	}
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	by = int32(uint32(lm&32) >> 5)
Y:
	ln = Fn11351(m, J, by)
	a = m.M
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = ln
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if lp&64 != 0 {
		goto d
	}
	lq = *(*int32)(unsafe.Add(a, uint32(J)))
	du = lq - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = du
	if du != 0 {
		goto d
	}
	Fn11322(m, J)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	goto d
dp:
	iN = *(*float64)(unsafe.Add(a, uint32(b)+56))
	if base.F64_eq(iN, iN) != 0 {
		goto X
	}
	Fn11645(m, 8)
	a = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	goto X
dq:
	lw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bz = Fn11350(m, lw)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+4)))
	if ly&64 != 0 {
		goto dw
	}
	dv = bz
dx:
	lB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(lB)+24)) = dv
	goto d
dw:
	lz = Fn11286(m, bz)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	dv = lz
	goto dx
dn:
	dz = 3
	goto do
ce:
	lM = Fn9687(m, b+56, aD, 0, b+76, l4)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	dB = lM
	goto ch
cf:
	dA = 20
	goto cg
ci:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	goto v
cj:
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if lZ == 0 {
		c = aE
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l5 = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = l5 - 1
	*(*int32)(unsafe.Add(a, uint32(dC))) = dD
	if dD != 0 {
		c = aE
		goto b
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11804(m, l6)
	a = m.M
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	c = aE
	goto b
ck:
	dE = 3
	goto cl
b7:
	mi = Fn9687(m, b+56, aG, 0, b+76, l4)
	a = m.M
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	dK = mi
	goto ca
b8:
	dJ = 20
	goto b9
cb:
	dL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if dL == 0 {
		goto dy
	}
	ms = Fn9686(m, l0, dL, l2, b+76, l4)
	a = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if mu == 0 {
		goto Z
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mv = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = mv - 1
	*(*int32)(unsafe.Add(a, uint32(dM))) = dN
	if dN != 0 {
		goto Z
	}
	mw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11804(m, mw)
	a = m.M
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
Z:
	if ms != 0 {
		goto dz
	}
	dO = 0
dA:
	c = dO
	goto b
dy:
	wj = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = wj
	wk = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0))) = wk
	c = d
	goto b
dz:
	dO = -1
	goto dA
cc:
	dR = -1
	goto cd
b0:
	mF = Fn9687(m, b+56, aH, 0, b+76, l4)
	a = m.M
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	dT = mF
	goto b3
b1:
	dS = 20
	goto b2
b4:
	wm = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = wm
	wn = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0))) = wn
	c = d
	goto b
b5:
	dW = -1
	goto b6
bW:
	mV = Fn9687(m, b+40, aI, 0, b+76, l4)
	a = m.M
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	dY = mV
	goto bZ
bX:
	dX = 20
	goto bY
bR:
	m8 = Fn9687(m, b+40, aJ, 0, b+76, l4)
	a = m.M
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	d2 = m8
	goto bU
bS:
	d1 = 20
	goto bT
bG:
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if l2 == 0 {
		goto dB
	}
	nr = 25639324
	wq = *(*int64)(unsafe.Add(a, _consts[3]))
	ns = *(*int32)(unsafe.Add(a, uint32(l2)+320))
	*(*int32)(unsafe.Add(a, _consts[3])) = ns
	nt = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	if nt&65534 == 64 {
		goto dC
	}
	d6 = 4
dD:
	nu = *(*int32)(unsafe.Add(a, uint32(aL+d6)))
	*(*int32)(unsafe.Add(a, _consts[4])) = nu
	nv = Fn9687(m, b+56, aL, l2, b+76, l4)
	a = m.M
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[3])) = wq
	d7 = nv
dE:
	if d7 != 0 {
		goto dF
	}
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if nB != 7 {
		goto dG
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eb = *(*int32)(unsafe.Add(a, uint32(bD)+20))
	if eb != 0 {
		goto dH
	}
dI:
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if nM == 0 {
		goto j
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nN = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = nN - 1
	*(*int32)(unsafe.Add(a, uint32(ei))) = ej
	if ej != 0 {
		goto j
	}
	eC = b + 56
	goto bP
dB:
	np = Fn9687(m, b+56, aL, 0, b+76, l4)
	a = m.M
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	d7 = np
	goto dE
dC:
	d6 = 20
	goto dD
dF:
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if nx == 0 {
		goto c
	}
	d8 = -1
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ny = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = ny - 1
	*(*int32)(unsafe.Add(a, uint32(d9))) = ea
	if ea != 0 {
		c = d8
		goto b
	}
	nz = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn11804(m, nz)
	a = m.M
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	c = d8
	goto b
dG:
	iA = 8666892
	goto G
dH:
	nC = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	ec = eb
	ed = d5
	x = nC
dJ:
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+8)))
	if nD&4 != 0 {
		goto dK
	}
	nE = *(*int32)(unsafe.Add(a, uint32(x)+20))
	aM = nE
	ee = x + 24
dL:
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if nF == 0 {
		goto x
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aM != 0 {
		goto dM
	}
	nI = Fn11308(m, ef, x)
	a = m.M
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	if nI != 0 {
		goto aa
	}
	iA = 8930920
	goto G
dK:
	aM = ed
	ee = x + 16
	goto dL
x:
	eh = ec - 1
	if eh != 0 {
		ec = eh
		ed = aM
		x = ee
		goto dJ
	}
	goto dI
aa:
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if nK == 0 {
		goto x
	}
	eg = *(*int32)(unsafe.Add(a, uint32(x)))
	nL = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = nL + 1
	goto x
dM:
	nG = Fn11293(m, ef, aM, x)
	a = m.M
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	goto aa
bH:
	if l2 == 0 {
		goto dN
	}
	nQ = 25639324
	wr = *(*int64)(unsafe.Add(a, _consts[3]))
	nR = *(*int32)(unsafe.Add(a, uint32(l2)+320))
	*(*int32)(unsafe.Add(a, _consts[3])) = nR
	nS = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if nS&65534 == 64 {
		goto dO
	}
	ek = 4
dP:
	nT = *(*int32)(unsafe.Add(a, uint32(ad+ek)))
	*(*int32)(unsafe.Add(a, _consts[4])) = nT
	nU = Fn9687(m, b+56, ad, l2, b+76, l4)
	a = m.M
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[3])) = wr
	el = nU
dQ:
	if el == 0 {
		goto bI
	}
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if nW == 0 {
		goto c
	}
	em = -1
	en = *(*int32)(unsafe.Add(a, uint32(l0)))
	nX = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = nX - 1
	*(*int32)(unsafe.Add(a, uint32(en))) = eo
	if eo != 0 {
		c = em
		goto b
	}
	nY = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn11804(m, nY)
	a = m.M
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	c = em
	goto b
dN:
	nO = Fn9687(m, b+56, ad, 0, b+76, l4)
	a = m.M
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	el = nO
	goto dQ
dO:
	ek = 20
	goto dP
bJ:
	n0 = Fn9687(m, b+40, aN, 0, b+76, l4)
	a = m.M
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	eq = n0
	goto bM
bK:
	ep = 20
	goto bL
bN:
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if n8 == 0 {
		goto ab
	}
	er = *(*int32)(unsafe.Add(a, uint32(b)+56))
	n9 = *(*int32)(unsafe.Add(a, uint32(er)))
	es = n9 - 1
	*(*int32)(unsafe.Add(a, uint32(er))) = es
	if es != 0 {
		goto ab
	}
	oa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11804(m, oa)
	a = m.M
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
ab:
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if oc == 0 {
		goto c
	}
	et = -1
	eu = *(*int32)(unsafe.Add(a, uint32(l0)))
	od = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = od - 1
	*(*int32)(unsafe.Add(a, uint32(eu))) = ev
	if ev != 0 {
		c = et
		goto b
	}
	oe = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn11804(m, oe)
	a = m.M
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	c = et
	goto b
bO:
	oh = Fn11308(m, ew, b+40)
	a = m.M
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	if oh != 0 {
		goto j
	}
	ex = 0
	Fn11878(m, ex, 8930920, ex)
	a = m.M
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	goto I
bz:
	ow = Fn9687(m, b+56, aO, 0, b+76, l4)
	a = m.M
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	eH = ow
	goto bC
bA:
	eG = 20
	goto bB
bD:
	eI = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(eI)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eI
	c = 0
	goto b
P:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l2 == 0 {
		goto dR
	}
	oJ = 25639324
	wu = *(*int64)(unsafe.Add(a, _consts[3]))
	oK = *(*int32)(unsafe.Add(a, uint32(l2)+320))
	*(*int32)(unsafe.Add(a, _consts[3])) = oK
	oL = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	if oL&65534 == 64 {
		goto dS
	}
	eK = 4
dT:
	oM = *(*int32)(unsafe.Add(a, uint32(aP+eK)))
	*(*int32)(unsafe.Add(a, _consts[4])) = oM
	oN = Fn9687(m, b+40, aP, l2, b+76, l4)
	a = m.M
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[3])) = wu
	eL = oN
dU:
	if eL != 0 {
		goto dV
	}
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if oT == 6 {
		goto ac
	}
	oU = Fn11649(m, b+40)
	a = m.M
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	if oU != 0 {
		goto ac
	}
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if oW == 0 {
		goto ad
	}
	eO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oX = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = oX - 1
	*(*int32)(unsafe.Add(a, uint32(eO))) = eP
	if eP != 0 {
		goto ad
	}
	oY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11804(m, oY)
	a = m.M
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
ad:
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if o0 == 0 {
		c = n
		goto b
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	o1 = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = o1 - 1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eR
	if eR != 0 {
		c = n
		goto b
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11804(m, o2)
	a = m.M
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	c = n
	goto b
dR:
	oH = Fn9687(m, b+40, aP, 0, b+76, l4)
	a = m.M
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	eL = oH
	goto dU
dS:
	eK = 20
	goto dT
dV:
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if oP == 0 {
		c = n
		goto b
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oQ = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = oQ - 1
	*(*int32)(unsafe.Add(a, uint32(eM))) = eN
	if eN != 0 {
		c = n
		goto b
	}
	oR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11804(m, oR)
	a = m.M
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	c = n
	goto b
ac:
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if o4 != 8 {
		goto dW
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pe = *(*int32)(unsafe.Add(a, uint32(eW)+16))
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(pe)+19)))
	if pf&16 == 0 {
		goto dX
	}
	pp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aQ = Fn9659(m, l2, eW, pp, 0, l0)
	a = m.M
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
	pr = *(*int32)(unsafe.Add(a, _consts[0]))
	if pr != 0 {
		goto dY
	}
	if l0 == aQ {
		goto ae
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	pA = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e6
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = pA
	*(*int32)(unsafe.Add(a, uint32(l0))) = bE
	if e6&65280 == 0 {
		goto ae
	}
	pB = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = pB + 1
ae:
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if pC == 0 {
		goto af
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pD = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = pD - 1
	*(*int32)(unsafe.Add(a, uint32(e7))) = e8
	if e8 != 0 {
		goto af
	}
	pE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11804(m, pE)
	a = m.M
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
af:
	aR = 0
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if pG == aR {
		c = aR
		goto b
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	pH = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = pH - 1
	*(*int32)(unsafe.Add(a, uint32(e9))) = fa
	if fa != 0 {
		c = aR
		goto b
	}
	pI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11804(m, pI)
	a = m.M
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	c = aR
	goto b
dW:
	Fn9523(m, b+56, b+40)
	a = m.M
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if o6 == 0 {
		goto ag
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o7 = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = o7 - 1
	*(*int32)(unsafe.Add(a, uint32(eS))) = eT
	if eT != 0 {
		goto ag
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11804(m, o8)
	a = m.M
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
ag:
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if pa == 0 {
		goto ah
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	pb = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = pb - 1
	*(*int32)(unsafe.Add(a, uint32(eU))) = eV
	if eV != 0 {
		goto ah
	}
	pc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11804(m, pc)
	a = m.M
	pd = m.ExcPending
	if pd != 0 {
		goto a
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = 0
	goto b
dX:
	eX = 0
	Fn11878(m, eX, 8896574, eX)
	a = m.M
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if ph == 0 {
		goto ai
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pi = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = pi - 1
	*(*int32)(unsafe.Add(a, uint32(eY))) = eZ
	if eZ != 0 {
		goto ai
	}
	pj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11804(m, pj)
	a = m.M
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
ai:
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if pl == 0 {
		c = n
		goto b
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	pm = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = pm - 1
	*(*int32)(unsafe.Add(a, uint32(e0))) = e1
	if e1 != 0 {
		c = n
		goto b
	}
	pn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11804(m, pn)
	a = m.M
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	c = n
	goto b
dY:
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if ps == 0 {
		goto aj
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pt = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = pt - 1
	*(*int32)(unsafe.Add(a, uint32(e2))) = e3
	if e3 != 0 {
		goto aj
	}
	pu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11804(m, pu)
	a = m.M
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
aj:
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if pw == 0 {
		c = n
		goto b
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	px = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = px - 1
	*(*int32)(unsafe.Add(a, uint32(e4))) = e5
	if e5 != 0 {
		c = n
		goto b
	}
	py = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11804(m, py)
	a = m.M
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	c = n
	goto b
bq:
	fb = 16
	goto br
h:
	aW = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if aW != 1 {
		goto ak
	}
	qp = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	qq = int32(*(*uint16)(unsafe.Add(a, uint32(qp)+2)))
	if qq != 1 {
		goto ak
	}
	fu = 0
	qr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn9834(m, l0, e, qr, D, fu)
	a = m.M
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	c = fu
	goto b
al:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = bR
	e = bR
	D = ft
	goto h
bs:
	bF = 0
	bG = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if bG&1 != 0 {
		goto dZ
	}
	bH = bG
d0:
	if bH != 0 {
		e = bH
		D = bF
		goto h
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(pQ)+8))
	fc = Fn10115(m, aS)
	a = m.M
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	if fc == 0 {
		goto d1
	}
	aU = fc
d2:
	ff = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if ff&1 == 0 {
		bR = aU
		ft = bF
		goto al
	}
	pW = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(pW+ff))) = aU
	e = aU
	D = bF
	goto h
dZ:
	pO = *(*int32)(unsafe.Add(a, _consts[2]))
	pP = *(*int32)(unsafe.Add(a, uint32(pO+bG)))
	bH = pP
	goto d0
y:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aS
	Fn11878(m, 0, 9257895, b+16)
	a = m.M
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	c = u
	goto b
d1:
	pS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	pT = int32(*(*uint16)(unsafe.Add(a, uint32(pS)+2)))
	if pT == 0 {
		goto y
	}
	bI = aS + 16
	bJ = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	bK = 0
	if bJ == bK {
		af = bK
		goto am
	}
	aT = bJ
d3:
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(aT+(bI-1)))))
	if 92 != pU {
		goto d4
	}
	af = bI + aT - 1
am:
	if af == 0 {
		goto y
	}
	fe = Fn10116(m, af+1, bI+bJ+(af^-1))
	a = m.M
	pV = m.ExcPending
	if pV != 0 {
		goto a
	}
	if fe == 0 {
		goto y
	}
	aU = fe
	goto d2
d4:
	fd = aT - 1
	if fd != 0 {
		aT = fd
		goto d3
	}
	af = bK
	goto am
bt:
	p1 = *(*int32)(unsafe.Add(a, _consts[2]))
	p2 = *(*int32)(unsafe.Add(a, uint32(p1+bL)))
	bM = p2
	goto bu
q:
	fq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if fq&16 == 0 {
		goto d5
	}
	if fq&64 != 0 {
		goto d6
	}
	fr = *(*int32)(unsafe.Add(a, uint32(j)+12))
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(fr)+16)))
	if qg&2 != 0 {
		goto d7
	}
d8:
	ql = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	qm = int32(*(*uint16)(unsafe.Add(a, uint32(ql)+2)))
	if 3 < uint32(qm) {
		e = j
		D = p
		goto h
	}
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if qn&1 == 0 {
		e = j
		D = p
		goto h
	}
	fs = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if fs&1 == 0 {
		bR = j
		ft = p
		goto al
	}
	qo = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(qo+fs))) = j
	e = j
	D = p
	goto h
bv:
	p4 = m.T0[fh].(func(*base.Module, int32, int32) int32)(m, p, aV)
	a = m.M
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	j = p4
	goto q
bw:
	fi = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if fi&1 != 0 {
		j = z
		goto q
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if p7 == l2 {
		j = z
		goto q
	}
	if fi&4 == 0 {
		goto d9
	}
ea:
	p8 = *(*int32)(unsafe.Add(a, uint32(p)+220))
	if p8 != 0 {
		goto eb
	}
	Fn11581(m, z, aV, l2)
	a = m.M
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	c = u
	goto b
d9:
	fj = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if fj != 0 {
		goto ec
	}
	fk = z
ed:
	bN = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	if bN != 0 {
		goto ee
	}
ef:
	if l2 == 0 {
		goto eg
	}
	bP = l2
eh:
	fm = base.B2i32(bN == bP)
	if fm == 0 {
		goto ei
	}
ej:
	bQ = fm
an:
	if bQ != 0 {
		j = z
		goto q
	}
	goto ea
ec:
	fk = fj
	goto ed
ee:
	bO = bN
ek:
	if l2 == bO {
		goto el
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	if fl != 0 {
		bO = fl
		goto ek
	}
	goto ef
el:
	bQ = 1
	goto an
eg:
	bQ = 0
	goto an
ei:
	fn = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	if fn != 0 {
		bP = fn
		goto eh
	}
	goto ej
eb:
	fo = 0
	Fn11878(m, fo, 8526383, fo)
	a = m.M
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	c = u
	goto b
bx:
	fp = 0
	Fn11878(m, fp, 8526383, fp)
	a = m.M
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
	c = u
	goto b
d5:
	Fn10092(m, j)
	a = m.M
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	c = u
	goto b
d6:
	Fn11582(m, j)
	a = m.M
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
	c = u
	goto b
d7:
	qh = *(*int32)(unsafe.Add(a, uint32(fr)+4))
	qi = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = qi
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = qh
	Fn11872(m, 8192, 8476963, b+32)
	a = m.M
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	qk = *(*int32)(unsafe.Add(a, _consts[0]))
	if qk != 0 {
		c = u
		goto b
	}
	goto d8
ak:
	qt = *(*int32)(unsafe.Add(a, uint32(e)+44))
	fv = aW + qt + 3
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if qu != 1 {
		goto em
	}
	fy = fv
en:
	bS = fy << 4
	qw = *(*int32)(unsafe.Add(a, _consts[10]))
	bT = *(*int32)(unsafe.Add(a, _consts[11]))
	if uint32(qw-bT) < uint32(bS) {
		goto eo
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = bT + bS
	K = bT
	fz = 0
ep:
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = fz
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	qz = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if qz != 0 {
		goto eq
	}
	E = K
	L = d
	f1 = d
er:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	re = int32(*(*uint8)(unsafe.Add(a, uint32(E)+27)))
	if re&8 != 0 {
		goto es
	}
	N = 0
et:
	rg = *(*int32)(unsafe.Add(a, uint32(E)+28))
	rh = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ri = *(*int32)(unsafe.Add(a, uint32(y)+12))
	rj = int32(*(*uint16)(unsafe.Add(a, uint32(y)+2)))
	Fn11724(m, l0, l2, E+16, e, rg, E+48, N, L, rh, l1+4, b+56, ri, rj&2|f1, 0)
	a = m.M
	rk = m.ExcPending
	if rk != 0 {
		goto a
	}
	if L == 0 {
		goto z
	}
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if rl&64 != 0 {
		goto z
	}
	rm = *(*int32)(unsafe.Add(a, uint32(L)))
	f2 = rm - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = f2
	if f2 != 0 {
		goto z
	}
	Fn11322(m, L)
	a = m.M
	rn = m.ExcPending
	if rn != 0 {
		goto a
	}
z:
	if N == 0 {
		goto A
	}
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if ro&64 != 0 {
		goto A
	}
	rp = *(*int32)(unsafe.Add(a, uint32(N)))
	f3 = rp - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = f3
	if f3 != 0 {
		goto A
	}
	Fn11322(m, N)
	a = m.M
	rq = m.ExcPending
	if rq != 0 {
		goto a
	}
A:
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(E)+26)))
	if rr&4 != 0 {
		goto eu
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = E
r:
	rB = *(*int32)(unsafe.Add(a, _consts[0]))
	if rB != 0 {
		goto ev
	}
	f8 = 0
ew:
	c = f8
	goto b
em:
	qv = *(*int32)(unsafe.Add(a, uint32(e)+60))
	fw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(fw) < uint32(aW) {
		goto ex
	}
	fx = aW
ey:
	fy = qv + fv - fx
	goto en
ex:
	fx = fw
	goto ey
eo:
	qx = Fn10060(m, bS)
	a = m.M
	qy = m.ExcPending
	if qy != 0 {
		goto a
	}
	K = qx
	fz = 262144
	goto ep
eq:
	fA = 0
	bU = ae + 12
	A = d
	ag = d
ez:
	aX = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = fA + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bV
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	if fB == 549 {
		goto eA
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	qD = *(*int32)(unsafe.Add(a, uint32(fF)+28))
	ah = aX
	aY = 0
	bW = fB
	ai = fF + qD<<4 + 48
eB:
	if bW&65535 == 4 {
		goto eC
	}
	if l2 == 0 {
		goto eD
	}
	qN = 25639324
	wv = *(*int64)(unsafe.Add(a, _consts[3]))
	qO = *(*int32)(unsafe.Add(a, uint32(l2)+320))
	*(*int32)(unsafe.Add(a, _consts[3])) = qO
	if bW&65534 == 64 {
		goto eE
	}
	fH = 4
eF:
	qP = *(*int32)(unsafe.Add(a, uint32(ah+fH)))
	*(*int32)(unsafe.Add(a, _consts[4])) = qP
	qQ = Fn9687(m, ai, ah, l2, l3, l4)
	a = m.M
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[3])) = wv
	fI = qQ
eG:
	if fI == -1 {
		goto eH
	}
	if aY == 0 {
		goto eI
	}
eJ:
	fK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fL = fK - 1
	fM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(fM) <= uint32(fL) {
		goto eK
	}
	fN = fL
eL:
	qU = *(*int32)(unsafe.Add(a, uint32(e)+28))
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(qU+fN*20)+11)))
	if qV&2 == 0 {
		W = A
		X = ag
		goto k
	}
	Fn10061(m, e, fK)
	a = m.M
	qW = m.ExcPending
	if qW != 0 {
		goto a
	}
ao:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+28))
	if fP != 0 {
		goto eM
	}
	a0 = fO
eN:
	fS = *(*int32)(unsafe.Add(a, uint32(a0)+24))
	if fS&134217728 != 0 {
		goto eO
	}
	fU = a0
	fV = fS
eP:
	if fV&262144 != 0 {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = fU
s:
	if A == 0 {
		goto c
	}
	Fn11322(m, A)
	a = m.M
	rc = m.ExcPending
	if rc != 0 {
		goto a
	}
	goto c
eR:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if f0 == 0 {
		goto c
	}
	E = f0
	L = W
	f1 = X
	goto er
k:
	rd = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if uint32(bV) < uint32(rd) {
		fA = bV
		bU = bU + 4
		A = W
		ag = X
		goto ez
	}
	goto eR
eA:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	qA = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(qA)+8))
	fD = Fn10124(m, b+40, fC, b+76, b+56)
	a = m.M
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	if fD == 0 {
		goto ao
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	qC = int32(*(*uint16)(unsafe.Add(a, uint32(fE))))
	ah = fE
	aY = fC
	bW = qC
	ai = fD
	goto eB
eC:
	qE = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+2)))
	if qE == 1 {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = 20
	if aY == 0 {
		goto eT
	}
	if A == 0 {
		goto eU
	}
	aZ = A
eV:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 4
	qI = *(*int32)(unsafe.Add(a, uint32(aZ)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qI
	qJ = Fn11291(m, aZ, aY, b+56)
	a = m.M
	qK = m.ExcPending
	if qK != 0 {
		goto a
	}
	W = aZ
	X = ag
	goto k
eS:
	W = A
	X = 1
	goto k
eT:
	fG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	qF = *(*int32)(unsafe.Add(a, uint32(fG)+28))
	*(*int32)(unsafe.Add(a, uint32(fG)+28)) = qF + 1
	W = A
	X = ag
	goto k
eU:
	qG = Fn11261(m)
	a = m.M
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	aZ = qG
	goto eV
eD:
	qL = Fn9687(m, ai, ah, 0, l3, l4)
	a = m.M
	qM = m.ExcPending
	if qM != 0 {
		goto a
	}
	fI = qL
	goto eG
eE:
	fH = 20
	goto eF
eH:
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = 0
	goto ao
eI:
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	qS = *(*int32)(unsafe.Add(a, uint32(fJ)+28))
	*(*int32)(unsafe.Add(a, uint32(fJ)+28)) = qS + 1
	goto eJ
eK:
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if qT&64 == 0 {
		W = A
		X = ag
		goto k
	}
	fN = fM
	goto eL
eM:
	bX = 48
	fQ = fP
eW:
	qX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11805(m, qX+bX)
	a = m.M
	qY = m.ExcPending
	if qY != 0 {
		goto a
	}
	fR = fQ - 1
	if fR != 0 {
		bX = bX + 16
		fQ = fR
		goto eW
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a0 = qZ
	goto eN
eO:
	q0 = *(*int32)(unsafe.Add(a, uint32(a0)+44))
	Fn11322(m, q0)
	a = m.M
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	q2 = *(*int32)(unsafe.Add(a, uint32(fT)+24))
	fU = fT
	fV = q2
	goto eP
eQ:
	q3 = 25638368
	B = *(*int32)(unsafe.Add(a, _consts[12]))
	fW = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, _consts[12])) = fW
	ww = *(*int64)(unsafe.Add(a, uint32(fW)))
	*(*int64)(unsafe.Add(a, _consts[11])) = ww
	q4 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fX = q4 - B
	if fX == 16384 {
		goto eX
	}
	fZ = *(*int32)(unsafe.Add(a, _consts[13]))
	if 31 < uint32(fZ) {
		goto ap
	}
	q8 = *(*int32)(unsafe.Add(a, _consts[14]))
	if fX != q8 {
		goto ap
	}
	q9 = 25639492
	ra = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ra
	*(*int32)(unsafe.Add(a, _consts[13])) = fZ + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = B
	goto s
eX:
	fY = *(*int32)(unsafe.Add(a, _consts[16]))
	if uint32(fY) <= 31 {
		goto eY
	}
	Fn9443(m, B)
	a = m.M
	q7 = m.ExcPending
	if q7 != 0 {
		goto a
	}
	goto s
eY:
	q5 = 25639500
	q6 = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = q6
	*(*int32)(unsafe.Add(a, _consts[16])) = fY + 1
	*(*int32)(unsafe.Add(a, _consts[17])) = B
	goto s
ap:
	Fn9443(m, B)
	a = m.M
	rb = m.ExcPending
	if rb != 0 {
		goto a
	}
	goto s
es:
	rf = *(*int32)(unsafe.Add(a, uint32(E)+44))
	N = rf
	goto et
eu:
	rs = 25638368
	C = *(*int32)(unsafe.Add(a, _consts[12]))
	f4 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, _consts[12])) = f4
	wx = *(*int64)(unsafe.Add(a, uint32(f4)))
	*(*int64)(unsafe.Add(a, _consts[11])) = wx
	rt = *(*int32)(unsafe.Add(a, uint32(C)+4))
	f5 = rt - C
	if f5 == 16384 {
		goto eZ
	}
	f7 = *(*int32)(unsafe.Add(a, _consts[13]))
	if 31 < uint32(f7) {
		goto aq
	}
	rx = *(*int32)(unsafe.Add(a, _consts[14]))
	if f5 != rx {
		goto aq
	}
	ry = 25639492
	rz = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = rz
	*(*int32)(unsafe.Add(a, _consts[13])) = f7 + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = C
	goto r
eZ:
	f6 = *(*int32)(unsafe.Add(a, _consts[16]))
	if uint32(f6) <= 31 {
		goto e0
	}
	Fn9443(m, C)
	a = m.M
	rw = m.ExcPending
	if rw != 0 {
		goto a
	}
	goto r
e0:
	ru = 25639500
	rv = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = rv
	*(*int32)(unsafe.Add(a, _consts[16])) = f6 + 1
	*(*int32)(unsafe.Add(a, _consts[17])) = C
	goto r
aq:
	Fn9443(m, C)
	a = m.M
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	goto r
ev:
	f8 = -1
	goto ew
bg:
	aj = Fn11264(m, bZ)
	a = m.M
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	rK = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if rK != 0 {
		goto e1
	}
e2:
	gf = *(*int32)(unsafe.Add(a, uint32(l0)))
	r6 = *(*int32)(unsafe.Add(a, uint32(gf)+20))
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)+64))
	gg = m.T0[r7].(func(*base.Module, int32) int32)(m, gf)
	a = m.M
	r8 = m.ExcPending
	if r8 != 0 {
		goto a
	}
	if gg != 0 {
		goto e3
	}
e4:
	Fn11322(m, aj)
	a = m.M
	sb = m.ExcPending
	if sb != 0 {
		goto a
	}
	goto O
e1:
	b0 = r + 12
	gb = d
e5:
	a1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	rL = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	if rL != 549 {
		goto e6
	}
	rM = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	rN = *(*int32)(unsafe.Add(a, uint32(rM)+8))
	rO = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	a2 = rN
	ak = rO
e7:
	if l2 == 0 {
		goto e8
	}
	rR = 25639324
	wy = *(*int64)(unsafe.Add(a, _consts[3]))
	rS = *(*int32)(unsafe.Add(a, uint32(l2)+320))
	*(*int32)(unsafe.Add(a, _consts[3])) = rS
	rT = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if rT&65534 == 64 {
		goto e9
	}
	gc = 4
fa:
	rU = *(*int32)(unsafe.Add(a, uint32(ak+gc)))
	*(*int32)(unsafe.Add(a, _consts[4])) = rU
	rV = Fn9687(m, b+56, ak, l2, b+76, l4)
	a = m.M
	rW = m.ExcPending
	if rW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[3])) = wy
	gd = rV
fb:
	if gd != -1 {
		goto fc
	}
fd:
	Fn11322(m, aj)
	a = m.M
	r1 = m.ExcPending
	if r1 != 0 {
		goto a
	}
	Fn11805(m, l0)
	a = m.M
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	goto c
e6:
	a2 = 0
	ak = a1
	goto e7
e8:
	rP = Fn9687(m, b+56, ak, 0, b+76, l4)
	a = m.M
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
	gd = rP
	goto fb
e9:
	gc = 20
	goto fa
ar:
	ge = gb + 1
	r5 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(ge) < uint32(r5) {
		b0 = b0 + 4
		gb = ge
		goto e5
	}
	goto e2
fe:
	r3 = Fn11308(m, aj, b+56)
	a = m.M
	r4 = m.ExcPending
	if r4 != 0 {
		goto a
	}
	goto ar
fc:
	if a2 == 0 {
		goto fe
	}
	rX = Fn11291(m, aj, a2, b+56)
	a = m.M
	rY = m.ExcPending
	if rY != 0 {
		goto a
	}
	if rX != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	Fn11878(m, 0, 8463480, b)
	a = m.M
	rZ = m.ExcPending
	if rZ != 0 {
		goto a
	}
	Fn11805(m, b+56)
	a = m.M
	r0 = m.ExcPending
	if r0 != 0 {
		goto a
	}
	goto fd
e3:
	gh = *(*int32)(unsafe.Add(a, uint32(l0)))
	r9 = *(*int32)(unsafe.Add(a, uint32(gh)+16))
	a3 = 0
	Fn10039(m, gg, gh, r9, a3, a3, a3, aj, a3)
	a = m.M
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	goto e4
bh:
	sc = Fn9490(m, al)
	a = m.M
	sd = m.ExcPending
	if sd != 0 {
		goto a
	}
	se = *(*int32)(unsafe.Add(a, uint32(r)+8))
	gj = se
	O = sc
	goto bi
bj:
	a4 = O
	a5 = 0
	b1 = r + 12
ff:
	a6 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if l2 == 0 {
		goto fg
	}
	sh = 25639324
	wz = *(*int64)(unsafe.Add(a, _consts[3]))
	si = *(*int32)(unsafe.Add(a, uint32(l2)+320))
	*(*int32)(unsafe.Add(a, _consts[3])) = si
	sj = int32(*(*uint16)(unsafe.Add(a, uint32(a6))))
	if sj&65534 == 64 {
		goto fh
	}
	gk = 4
fi:
	sk = *(*int32)(unsafe.Add(a, uint32(a6+gk)))
	*(*int32)(unsafe.Add(a, _consts[4])) = sk
	sl = Fn9687(m, a4, a6, l2, b+76, l4)
	a = m.M
	sm = m.ExcPending
	if sm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[3])) = wz
	gl = sl
fj:
	if gl == -1 {
		goto fk
	}
	gp = a5 + 1
	sq = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(gp) < uint32(sq) {
		a4 = a4 + 16
		a5 = gp
		b1 = b1 + 4
		goto ff
	}
	goto bk
fg:
	sf = Fn9687(m, a4, a6, 0, b+76, l4)
	a = m.M
	sg = m.ExcPending
	if sg != 0 {
		goto a
	}
	gl = sf
	goto fj
fh:
	gk = 20
	goto fi
fk:
	if a5 != 0 {
		goto fl
	}
fm:
	if 32768 < uint32(al) {
		goto fn
	}
fo:
	Fn11805(m, l0)
	a = m.M
	sp = m.ExcPending
	if sp != 0 {
		goto a
	}
	goto c
fl:
	gm = a5
	b2 = O
fp:
	Fn11805(m, b2)
	a = m.M
	sn = m.ExcPending
	if sn != 0 {
		goto a
	}
	gn = gm - 1
	if gn != 0 {
		gm = gn
		b2 = b2 + 16
		goto fp
	}
	goto fm
fn:
	Fn9443(m, O)
	a = m.M
	so = m.ExcPending
	if so != 0 {
		goto a
	}
	goto fo
bl:
	gs = *(*int32)(unsafe.Add(a, uint32(l0)))
	su = *(*int32)(unsafe.Add(a, uint32(gs)+16))
	b3 = 0
	sv = *(*int32)(unsafe.Add(a, uint32(r)+8))
	Fn10039(m, gr, gs, su, b3, sv, O, b3, b3)
	a = m.M
	sw = m.ExcPending
	if sw != 0 {
		goto a
	}
	goto bm
bn:
	gt = 0
	b4 = O
fq:
	Fn11805(m, b4)
	a = m.M
	sy = m.ExcPending
	if sy != 0 {
		goto a
	}
	gu = gt + 1
	sz = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(gu) < uint32(sz) {
		gt = gu
		b4 = b4 + 16
		goto fq
	}
	goto bo
bp:
	c = 0
	goto b
a3:
	sF = Fn9687(m, b+40, a7, 0, b+76, l4)
	a = m.M
	sG = m.ExcPending
	if sG != 0 {
		goto a
	}
	gy = sF
	goto a6
a4:
	gx = 20
	goto a5
a7:
	Fn10070(m, gz)
	a = m.M
	sN = m.ExcPending
	if sN != 0 {
		goto a
	}
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if sO == 0 {
		c = P
		goto b
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	sP = *(*int32)(unsafe.Add(a, uint32(gA)))
	gB = sP - 1
	*(*int32)(unsafe.Add(a, uint32(gA))) = gB
	if gB != 0 {
		c = P
		goto b
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11804(m, sQ)
	a = m.M
	sR = m.ExcPending
	if sR != 0 {
		goto a
	}
	c = P
	goto b
a8:
	sS = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	sT = Fn9963(m, gw, gC, 0, sS)
	a = m.M
	sU = m.ExcPending
	if sU != 0 {
		goto a
	}
	am = sT
	goto bb
a9:
	gD = 20
	goto ba
bc:
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gE
	s2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if s2 == gE {
		c = P
		goto b
	}
	gF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	s3 = *(*int32)(unsafe.Add(a, uint32(gF)))
	gG = s3 - 1
	*(*int32)(unsafe.Add(a, uint32(gF))) = gG
	if gG != 0 {
		c = P
		goto b
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11804(m, s4)
	a = m.M
	s5 = m.ExcPending
	if s5 != 0 {
		goto a
	}
	c = P
	goto b
bd:
	gJ = gI & 128
	goto be
bf:
	s7 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = s7 + 1
	goto N
aS:
	gP = b + 56
	tj = Fn9686(m, gP, gN, l2, b+76, l4)
	a = m.M
	tk = m.ExcPending
	if tk != 0 {
		goto a
	}
	if tj != 0 {
		c = gM
		goto b
	}
	an = gP
	goto aT
L:
	gS = F + 32
	goto aU
aV:
	Y = b6
	Z = bc
fr:
	gU = 4
	tu = *(*int32)(unsafe.Add(a, uint32(Z+gU)))
	b7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	gV = 8
	gW = *(*int32)(unsafe.Add(a, uint32(Z+gV)))
	*(*int32)(unsafe.Add(a, uint32(Y+gV))) = gW
	*(*int32)(unsafe.Add(a, uint32(Y+gU))) = tu
	*(*int32)(unsafe.Add(a, uint32(Y))) = b7
	if gW&65280 != 0 {
		goto fs
	}
ft:
	gX = 12
	tw = *(*int32)(unsafe.Add(a, uint32(Z+gX)))
	*(*int32)(unsafe.Add(a, uint32(Y+gX))) = tw
	gY = 16
	gZ = Z + gY
	if gZ != gT {
		Y = Y + gY
		Z = gZ
		goto fr
	}
	goto u
fs:
	tv = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = tv + 1
	goto ft
aW:
	bd = b6
	g1 = g0
	be = bc
fu:
	wC = *(*int64)(unsafe.Add(a, uint32(be)+8))
	*(*int64)(unsafe.Add(a, uint32(bd)+8)) = wC
	wD = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(bd))) = wD
	g2 = 16
	g3 = bd + g2
	g4 = be + g2
	g5 = g1 - 1
	if g5 != 0 {
		bd = g3
		g1 = g5
		be = g4
		goto fu
	}
	g6 = g3
	g7 = g4
	goto aX
aZ:
	tz = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = tz + 1
	hg = 262
	goto a0
a1:
	hh = *(*int32)(unsafe.Add(a, uint32(an)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = hh
	tA = *(*int32)(unsafe.Add(a, uint32(an)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+60)) = tA
	b8 = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = b8
	if hh&65280 != 0 {
		goto fv
	}
fw:
	*(*int32)(unsafe.Add(a, uint32(o)+68)) = 0
	goto a2
fv:
	tB = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = tB + 1
	goto fw
aR:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto fx
	}
	tJ = 25639324
	wM = *(*int64)(unsafe.Add(a, _consts[3]))
	tK = *(*int32)(unsafe.Add(a, uint32(l2)+320))
	*(*int32)(unsafe.Add(a, _consts[3])) = tK
	tL = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if tL&65534 == 64 {
		goto fy
	}
	hk = 4
fz:
	tM = *(*int32)(unsafe.Add(a, uint32(bf+hk)))
	*(*int32)(unsafe.Add(a, _consts[4])) = tM
	tN = Fn9687(m, b+56, bf, l2, b+76, l4)
	a = m.M
	tO = m.ExcPending
	if tO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[3])) = wM
	hl = tN
fA:
	ao = -1
	if hl != 0 {
		c = ao
		goto b
	}
	tP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if tP == 1 {
		goto fB
	}
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if tQ == 8 {
		goto fC
	}
	tW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	tX = Fn9686(m, b+40, tW, l2, b+76, l4)
	a = m.M
	tY = m.ExcPending
	if tY != 0 {
		goto a
	}
	if tX != 0 {
		goto fD
	}
	b9 = b + 40
	t3 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	s = (0 - t3&1) & 3
	G = m.G0
	f = G + -64
	m.G0 = f
	bg = b + 56
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+8)))
	if ca != 7 {
		goto fE
	}
	hv = bg
fF:
	i = *(*int32)(unsafe.Add(a, uint32(hv)))
	Q = b9
fG:
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if hw != 4 {
		goto fH
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = t4
as:
	vf = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ic = vf & 4
	U = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if s != 1 {
		goto fI
	}
	if ic == 0 {
		goto at
	}
	vo = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(vo) <= uint32(U) {
		goto at
	}
	vp = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ij = vp + U<<4
	vq = int32(*(*uint8)(unsafe.Add(a, uint32(ij)+8)))
	if vq != 0 {
		h = ij
		goto f
	}
at:
	vr = Fn11312(m, i, U)
	a = m.M
	vs = m.ExcPending
	if vs != 0 {
		goto a
	}
	h = vr
f:
	ik = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ik&65280 == 0 {
		br = h
		goto au
	}
	if ik&255 == 10 {
		goto fJ
	}
	cu = h
fK:
	in = *(*int32)(unsafe.Add(a, uint32(cu)))
	vx = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(in))) = vx + 1
	br = cu
au:
	wP = *(*int64)(unsafe.Add(a, uint32(br)))
	vy = *(*int32)(unsafe.Add(a, uint32(br)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = vy
	*(*int64)(unsafe.Add(a, uint32(l0))) = wP
g:
	m.G0 = f - -64
	vz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if vz == 0 {
		goto av
	}
	io = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vA = *(*int32)(unsafe.Add(a, uint32(io)))
	ip = vA - 1
	*(*int32)(unsafe.Add(a, uint32(io))) = ip
	if ip != 0 {
		goto av
	}
	vB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11804(m, vB)
	a = m.M
	vC = m.ExcPending
	if vC != 0 {
		goto a
	}
av:
	vD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if vD == 0 {
		goto aw
	}
	iq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	vE = *(*int32)(unsafe.Add(a, uint32(iq)))
	ir = vE - 1
	*(*int32)(unsafe.Add(a, uint32(iq))) = ir
	if ir != 0 {
		goto aw
	}
	vF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11804(m, vF)
	a = m.M
	vG = m.ExcPending
	if vG != 0 {
		goto a
	}
aw:
	vH = *(*int32)(unsafe.Add(a, _consts[0]))
	if vH != 0 {
		goto fL
	}
	is = 0
fM:
	c = is
	goto b
fx:
	tH = Fn9687(m, b+56, bf, 0, b+76, l4)
	a = m.M
	tI = m.ExcPending
	if tI != 0 {
		goto a
	}
	hl = tH
	goto fA
fy:
	hk = 20
	goto fz
fB:
	hm = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(hm)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = hm
	c = 0
	goto b
fC:
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if tR == 0 {
		goto ax
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tS = *(*int32)(unsafe.Add(a, uint32(hn)))
	ho = tS - 1
	*(*int32)(unsafe.Add(a, uint32(hn))) = ho
	if ho != 0 {
		goto ax
	}
	tT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11804(m, tT)
	a = m.M
	tU = m.ExcPending
	if tU != 0 {
		goto a
	}
ax:
	hp = 0
	Fn11878(m, hp, 8666582, hp)
	a = m.M
	tV = m.ExcPending
	if tV != 0 {
		goto a
	}
	c = ao
	goto b
fD:
	tZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if tZ == 0 {
		c = ao
		goto b
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	t0 = *(*int32)(unsafe.Add(a, uint32(hq)))
	hr = t0 - 1
	*(*int32)(unsafe.Add(a, uint32(hq))) = hr
	if hr != 0 {
		c = ao
		goto b
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11804(m, t1)
	a = m.M
	t2 = m.ExcPending
	if t2 != 0 {
		goto a
	}
	c = ao
	goto b
l:
	if s != 1 {
		goto fN
	}
	vd = Fn11297(m, i, l)
	a = m.M
	ve = m.ExcPending
	if ve != 0 {
		goto a
	}
	h = vd
	goto f
ay:
	if bj != 6 {
		goto fO
	}
	g = *(*int32)(unsafe.Add(a, uint32(bk)))
	t = b9
fP:
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if hN == 4 {
		goto fQ
	}
	switch hN {
	case 0:
		goto fR
	case 1, 2, 3, 5:
		goto B
	default:
	case 6:
		goto fS
	case 10:
		goto fT
	}
	Fn10100(m, t, 0)
	a = m.M
	u3 = m.ExcPending
	if u3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto g
fE:
	if ca != 10 {
		bj = ca
		bk = bg
		goto ay
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bg)))
	ht = hs + 8
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(hs)+16)))
	if hu != 7 {
		bj = hu
		bk = ht
		goto ay
	}
	hv = ht
	goto fF
fU:
	if uint32(s-3) <= 4294967293 {
		goto fV
	}
	ub = Fn10098(m, i, Q, G+-16, 0)
	a = m.M
	uc = m.ExcPending
	if uc != 0 {
		goto a
	}
	hG = ub
fW:
	switch hG - 4 {
	case 0:
		goto fX
	default:
	case 2:
		goto fY
	}
	if 2 <= uint32(s-1) {
		goto fZ
	}
	hH = 0
f0:
	h = hH
	goto f
f1:
	t8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	Q = t8 + 8
	goto fG
f2:
	H = *(*int32)(unsafe.Add(a, uint32(Q)))
	cb = int32(*(*int8)(unsafe.Add(a, uint32(H)+16)))
	if 57 < cb {
		l = H
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if cb <= 47 {
		goto f3
	}
f4:
	cc = H + 16
	cd = G + -4
	aa = 0
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	ce = base.B2i32(hx == 45)
	hy = cc + ce
	cf = int32(*(*int8)(unsafe.Add(a, uint32(hy))))
	if base.B2i32(cf == 48)&base.B2i32(2 <= uint32(bh)) != 0 {
		R = aa
		goto i
	}
	hz = bh - ce
	if 10 < hz {
		R = aa
		goto i
	}
	if base.B2i32(hz == 10)&base.B2i32(51 <= cf) != 0 {
		R = aa
		goto i
	}
	cg = cf - 48
	*(*int32)(unsafe.Add(a, uint32(cd))) = cg
	if hx == 45 {
		goto f5
	}
	hA = 1
f6:
	if bh != hA {
		goto f7
	}
	bi = cg
f8:
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if t7 == 45 {
		goto f9
	}
	if bi < 0 {
		R = aa
		goto i
	}
ga:
	R = 1
i:
	if R != 0 {
		goto as
	}
	l = H
	goto l
fH:
	switch hw - 6 {
	case 0:
		goto f2
	default:
		goto fU
	case 4:
		goto f1
	}
f3:
	if cb != 45 {
		l = H
		goto l
	}
	t5 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+17)))
	if uint32((t5-58)&255) < 246 {
		l = H
		goto l
	}
	goto f4
f5:
	hA = 2
	goto f6
f7:
	hB = ce ^ -1 + bh
	hC = cg
	ch = hy + 1
gb:
	t6 = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	hD = (t6 - 48) & 255
	if 9 < uint32(hD) {
		R = aa
		goto i
	}
	ci = hC*10 + hD
	*(*int32)(unsafe.Add(a, uint32(cd))) = ci
	hE = 1
	hF = hB - hE
	if hF != 0 {
		hB = hF
		hC = ci
		ch = ch + hE
		goto gb
	}
	bi = ci
	goto f8
f9:
	if bi-1 < 0 {
		R = aa
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0 - bi
	goto ga
fX:
	ue = *(*int32)(unsafe.Add(a, uint32(f)+48))
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = ue
	goto as
fY:
	ud = *(*int32)(unsafe.Add(a, uint32(f)+48))
	l = ud
	goto l
fV:
	t9 = Fn10097(m, i, Q, G+-16, 0)
	a = m.M
	ua = m.ExcPending
	if ua != 0 {
		goto a
	}
	hG = t9
	goto fW
fZ:
	hH = 25638056
	goto f0
gc:
	S = *(*int32)(unsafe.Add(a, uint32(bk)))
	uP = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = uP + 1
	uQ = *(*int32)(unsafe.Add(a, uint32(S)+20))
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)+28))
	T = m.T0[uR].(func(*base.Module, int32, int32, int32, int32) int32)(m, S, b9, s, l0)
	a = m.M
	uS = m.ExcPending
	if uS != 0 {
		goto a
	}
	if T != 0 {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
m:
	u1 = *(*int32)(unsafe.Add(a, uint32(S)))
	h4 = u1 - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = h4
	if h4 != 0 {
		goto g
	}
	Fn11600(m, S)
	a = m.M
	u2 = m.ExcPending
	if u2 != 0 {
		goto a
	}
	goto g
fO:
	if bj == 8 {
		goto gc
	}
	if s != 3 {
		goto ge
	}
gf:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto g
ge:
	if bj != 0 {
		goto gg
	}
	Fn10099(m, 0)
	a = m.M
	uf = m.ExcPending
	if uf != 0 {
		goto a
	}
	bl = 25638056
gh:
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+8)))
	if hI == 10 {
		goto gi
	}
	hK = bl
	hL = hI
gj:
	switch hL&255 - 2 {
	case 0:
		goto gk
	case 1:
		goto gl
	case 2:
		goto gm
	case 3:
		goto gn
	case 4:
		goto gp
	case 5:
		goto gq
	case 6:
		goto gr
	case 7:
		goto gs
	case 8, 9, 13, 15:
		goto gt
	case 10:
		goto gu
	case 11:
		goto gv
	case 12:
		goto gw
	case 14:
		goto gx
	case 16:
		goto gy
	case 17:
		goto gz
	default:
		hM = 8710982
	}
gA:
	k = hM
e:
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	Fn11872(m, 2, 8566410, f)
	a = m.M
	uk = m.ExcPending
	if uk != 0 {
		goto a
	}
	goto gf
gg:
	bl = bk
	goto gh
gy:
	hM = 8705109
	goto gA
gl:
	k = 8780740
	goto e
gk:
	k = 8800673
	goto e
gt:
	base.Wasm_trap_unreachable()
	for {
	}
gz:
	k = 8493992
	goto e
gx:
	k = 8896023
	goto e
gw:
	k = 8891287
	goto e
gq:
	k = 8414685
	goto e
gv:
	k = 8839066
	goto e
gu:
	k = 8839331
	goto e
gs:
	k = 8869551
	goto e
gp:
	k = 8758555
	goto e
gn:
	k = 8494133
	goto e
gm:
	k = 8459864
	goto e
gr:
	uh = *(*int32)(unsafe.Add(a, uint32(hK)))
	ui = *(*int32)(unsafe.Add(a, uint32(uh)+16))
	uj = *(*int32)(unsafe.Add(a, uint32(ui)+4))
	k = uj + 16
	goto e
gi:
	hJ = *(*int32)(unsafe.Add(a, uint32(bl)))
	ug = int32(*(*uint8)(unsafe.Add(a, uint32(hJ)+16)))
	hK = hJ + 8
	hL = ug
	goto gj
az:
	hR = 1
	hS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	hT = 0
	if I < hT {
		goto gB
	}
	hU = I + hR
gC:
	if uint32(hS) < uint32(hU) {
		goto gD
	}
	if I < 0 {
		goto gE
	}
	hV = I
gF:
	uN = int32(*(*uint8)(unsafe.Add(a, uint32(g+hV+16))))
	hW = uN<<2 + 25643280
gG:
	uO = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = uO
	hX = 6
gH:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = hX
	goto g
n:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ab
	I = ab
	goto az
fQ:
	uL = *(*int32)(unsafe.Add(a, uint32(t)))
	ab = uL
	goto n
gI:
	uJ = Fn11642(m, t, 0)
	a = m.M
	uK = m.ExcPending
	if uK != 0 {
		goto a
	}
	ab = uJ
	goto n
fT:
	uI = *(*int32)(unsafe.Add(a, uint32(t)))
	t = uI + 8
	goto fP
B:
	if s == 3 {
		goto C
	}
	uB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if uB&64 == 0 {
		goto gJ
	}
gK:
	Fn11872(m, 2, 8917271, 0)
	a = m.M
	uD = m.ExcPending
	if uD != 0 {
		goto a
	}
	uE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if uE&64 != 0 {
		goto C
	}
	uF = *(*int32)(unsafe.Add(a, uint32(g)))
	hQ = uF - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = hQ
	if hQ != 0 {
		goto C
	}
	Fn9443(m, g)
	a = m.M
	uG = m.ExcPending
	if uG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto g
fR:
	uv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if uv&64 == 0 {
		goto gL
	}
gM:
	Fn10101(m, 0)
	a = m.M
	ux = m.ExcPending
	if ux != 0 {
		goto a
	}
	uy = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if uy&64 != 0 {
		goto B
	}
	uz = *(*int32)(unsafe.Add(a, uint32(g)))
	hP = uz - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = hP
	if hP != 0 {
		goto B
	}
	Fn9443(m, g)
	a = m.M
	uA = m.ExcPending
	if uA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto g
fS:
	ul = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+60)) = uint8(ul)
	cj = *(*int32)(unsafe.Add(a, uint32(t)))
	um = int32(*(*int8)(unsafe.Add(a, uint32(cj)+16)))
	if 57 < um {
		goto aA
	}
	un = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	hO = 0
	uo = Fn11638(m, cj+16, un, G+-16, hO, 1, hO, G+-4)
	a = m.M
	up = m.ExcPending
	if up != 0 {
		goto a
	}
	if uo != 4 {
		goto aA
	}
	uq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+60)))
	if uq == 1 {
		goto gN
	}
gO:
	ut = *(*int32)(unsafe.Add(a, uint32(f)+48))
	I = ut
	goto az
aA:
	if s != 3 {
		goto gP
	}
gQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto g
gN:
	ur = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ur
	Fn11872(m, 2, 9284728, G+-32)
	a = m.M
	us = m.ExcPending
	if us != 0 {
		goto a
	}
	goto gO
gP:
	Fn10100(m, t, 0)
	a = m.M
	uu = m.ExcPending
	if uu != 0 {
		goto a
	}
	goto gQ
gL:
	uw = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = uw + 1
	goto gM
C:
	uH = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if uH != 5 {
		goto gI
	}
	V = *(*float64)(unsafe.Add(a, uint32(t)))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(V)<<1) {
		ab = 0
		goto n
	}
	if base.F64_lt(V, float64(-2.147483648e+09))|base.F64_gt(V, float64(2.147483647e+09)) != 0 {
		goto gR
	}
	ab = base.I32_trunc_sat_f64_s(V)
	goto n
gJ:
	uC = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = uC + 1
	goto gK
gR:
	iO = float64(4.294967296e+09)
	cv = base.F64_copysign(base.F64_sub(V, base.F64_mul(base.F64_trunc(base.F64_mul(V, float64(2.3283064365386963e-10))), iO)), V)
	if base.F64_lt(cv, float64(0)) != 0 {
		goto gS
	}
	iP = cv
gT:
	ab = base.I32_trunc_sat_f64_u(iP)
	goto n
gS:
	iP = base.F64_add(base.F64_ceil(cv), iO)
	goto gT
gB:
	hU = hT - I
	goto gC
gD:
	if s == 3 {
		hX = hR
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = I
	Fn11872(m, 2, 8955556, G+-48)
	a = m.M
	uM = m.ExcPending
	if uM != 0 {
		goto a
	}
	hW = 25643204
	goto gG
gE:
	hV = I + hS
	goto gF
gd:
	if l0 != T {
		goto gU
	}
	uW = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if uW != 10 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	h2 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if h2 == 1 {
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = h2 - 1
	cl = *(*int32)(unsafe.Add(a, uint32(l0)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	uZ = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	h3 = *(*int32)(unsafe.Add(a, uint32(cl)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = uZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = cm
	if h3&65280 == 0 {
		goto m
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = u0 + 1
	goto m
gU:
	hY = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if hY&65280 == 0 {
		bm = T
		goto aB
	}
	if hY&255 == 10 {
		goto gW
	}
	ck = T
gX:
	h1 = *(*int32)(unsafe.Add(a, uint32(ck)))
	uU = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = uU + 1
	bm = ck
aB:
	wN = *(*int64)(unsafe.Add(a, uint32(bm)))
	uV = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = uV
	*(*int64)(unsafe.Add(a, uint32(l0))) = wN
	goto m
gW:
	hZ = *(*int32)(unsafe.Add(a, uint32(T)))
	h0 = hZ + 8
	uT = int32(*(*uint8)(unsafe.Add(a, uint32(hZ)+17)))
	if uT == 0 {
		bm = h0
		goto aB
	}
	ck = h0
	goto gX
gV:
	wO = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	uX = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = uX
	*(*int64)(unsafe.Add(a, uint32(l0))) = wO
	Fn9486(m, ap)
	a = m.M
	uY = m.ExcPending
	if uY != 0 {
		goto a
	}
	goto m
gY:
	base.Wasm_trap_unreachable()
	for {
	}
fN:
	h5 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if h5 == 0 {
		goto gZ
	}
	cn = h5
g0:
	co = *(*int32)(unsafe.Add(a, uint32(i)+16))
	u6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	h6 = *(*int32)(unsafe.Add(a, uint32(co+(u6|cn)<<2)))
	if h6 == -1 {
		goto g1
	}
	cp = h6 + co
	h7 = *(*int32)(unsafe.Add(a, uint32(cp)+20))
	if h7 == l {
		cr = cp
		goto aC
	}
	bn = cp
	bo = h7
g2:
	u7 = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	if u7 != cn {
		goto D
	}
	if bo == 0 {
		goto D
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	u8 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if h8 != u8 {
		goto D
	}
	u9 = Fn28009(m, bo+16, l+16, h8)
	a = m.M
	if u9 == 0 {
		cr = bn
		goto aC
	}
D:
	h9 = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	if h9 == -1 {
		goto g3
	}
	cq = h9 + co
	ia = *(*int32)(unsafe.Add(a, uint32(cq)+20))
	if ia != l {
		bn = cq
		bo = ia
		goto g2
	}
	cr = cq
aC:
	bp = cr
aD:
	if bp != 0 {
		h = bp
		goto f
	}
	ib = 25638056
	switch s - 1 {
	case 0, 3:
		goto gY
	case 1:
		goto g4
	case 2, 4:
		h = ib
		goto f
	default:
	}
	Fn10090(m, l)
	a = m.M
	va = m.ExcPending
	if va != 0 {
		goto a
	}
	h = ib
	goto f
gZ:
	u4 = Fn11774(m, l)
	a = m.M
	u5 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cn = u5
	goto g0
g1:
	bp = 0
	goto aD
g3:
	bp = 0
	goto aD
g4:
	vb = Fn10089(m, i, l)
	a = m.M
	vc = m.ExcPending
	if vc != 0 {
		goto a
	}
	h = vb
	goto f
g5:
	vt = *(*int32)(unsafe.Add(a, uint32(f)+60))
	vu = Fn10087(m, i, vt)
	a = m.M
	vv = m.ExcPending
	if vv != 0 {
		goto a
	}
	h = vu
	goto f
fI:
	if ic != 0 {
		goto g6
	}
	id = *(*int32)(unsafe.Add(a, uint32(i)+16))
	vj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ie = *(*int32)(unsafe.Add(a, uint32(id+(vj|U)<<2)))
	if ie != -1 {
		goto g7
	}
g8:
	ct = 0
g9:
	if ct != 0 {
		h = ct
		goto f
	}
ha:
	ii = 0
hb:
	switch s {
	case 0:
		goto hc
	default:
		h = ii
		goto f
	case 2:
		goto g5
	case 3, 5:
		goto aE
	}
g6:
	vg = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(vg) <= uint32(U) {
		goto ha
	}
	vh = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cs = vh + U<<4
	vi = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+8)))
	if vi == 0 {
		ii = cs
		goto hb
	}
	h = cs
	goto f
g7:
	ig = ie
hd:
	bq = ig + id
	vk = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	if vk != U {
		goto he
	}
	vl = *(*int32)(unsafe.Add(a, uint32(bq)+20))
	if vl == 0 {
		ct = bq
		goto g9
	}
he:
	ih = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	if ih != -1 {
		ig = ih
		goto hd
	}
	goto g8
aE:
	h = 25638056
	goto f
hc:
	vm = *(*int32)(unsafe.Add(a, uint32(f)+60))
	Fn10088(m, vm)
	a = m.M
	vn = m.ExcPending
	if vn != 0 {
		goto a
	}
	goto aE
fJ:
	il = *(*int32)(unsafe.Add(a, uint32(h)))
	im = il + 8
	vw = int32(*(*uint8)(unsafe.Add(a, uint32(il)+17)))
	if vw == 0 {
		br = im
		goto au
	}
	cu = im
	goto fK
fL:
	is = -1
	goto fM
}
func Fn19990(m *base.Module, l0 int32) int32 {
	a := m.M
	var eH, ZJ, cQ, ZK, fW, cm, ZL, j0, hp, pu, pv, ZM, ZN, Aa, j1, j2 int32
	var Ab, pw, ZO, ZP, px, ZQ, ZR, Ac, Ad, py, pz, ZS, ZT, ZU, Ae, ZV int32
	var ZW, ZX, j3, ZY, ZZ, e, b, c, d, x, k, j, f, l, w, n int32
	var h, v, o, p, q, r, s, t, u, a1, Z0, Z1, Af, Z2, Z3, Z4 int32
	var Ag, Z5, Z6, Z7, Ah, Z8, Z9, aaa, aab, pA, aac, aad, Ai, aae, aaf, aag int32
	var j4, pB, aah, aai, aaj, Aj, aak, pC, aal, aam, Ak, aan, aao, Al, aap, pD int32
	var hq, Am, An, aaq, aar, aas, aat, pE, Ao, aau, Ap, aav, aaw, Aq, aax, aay int32
	var aaz, aaA, aaB, aaC, aaD, aaE, aaF, aaG, Ar, aaH, aaI, j5, aaJ, aaK, aaL, aaM int32
	var aaN, j6, aaO, aaP, aaQ, aaR, aaS, aaT, j7, aaU, aaV, aaW, aaX, aaY, aaZ, bC int32
	var aa0, aa1, aa2, pF, aa3, pG, aa4, aa5, pH, aa6, aa7, aa8, aa9, pI, As, aba int32
	var abb, abc, abd, abe, abf, At, Au, pJ, abg, abh, j8, abi, abj, eI, abk, abl int32
	var abm, abn, abo, Av, abp, pK, Aw, j9, abq, abr, abs, Ax, abt, pL, abu, Ay int32
	var Az, fX, AA, abv, abw, AB, AC, abx, AD, aby, abz, abA, abB, bD, abC, abD int32
	var abE, pM, AE, abF, abG, abH, abI, abJ, AF, AG, abK, abL, AH, abM, abN, abO int32
	var abP, AI, ka, kb, AJ, AK, abQ, AL, abR, abS, abT, fY, abU, abV, AM, abW int32
	var abX, AN, abY, abZ, pN, pO, AO, cn, ab0, ab1, ab2, eJ, AP, ab3, ab4, ab5 int32
	var ab6, AQ, AR, ab7, AS, ab8, ab9, pP, pQ, pR, hr, cR, aca, acb, acc, AT int32
	var pS, acd, AU, kc, ace, acf, acg, pT, ach, aci, AV, acj, AW, hs, ack, eK int32
	var acl, acm, acn, aco, acp, acq, acr, AX, acs, kd, act, acu, acv, acw, acx, acy int32
	var acz, acA, acB, acC, acD, acE, AY, pU, bt, AZ, co, A0, acF, dt, ke, acG int32
	var acH, acI, acJ, acK, acL, acM, acN, acO, kf, A1, acP, acQ, acR, acS, acT, A2 int32
	var A3, acU, acV, acW, acX, A4, acY, acZ, A5, ac0, ac1, ac2, pV, ac3, A6, ac4 int32
	var ac5, ac6, ac7, pW, cS, ac8, bP, pX, ac9, bE, pY, A7, ada, adb, adc, A8 int32
	var A9, Ba, add, ade, Bb, adf, Bc, kg, adg, adh, adi, adj, pZ, fZ, adk, eL int32
	var kh, adl, du, eM, adm, adn, ado, adp, adq, Bd, ht, adr, ads, adt, adu, adv int32
	var dv, Be, adw, adx, Bf, hu, ady, adz, adA, adB, p0, adC, p1, adD, adE, adF int32
	var b5, cT, adG, adH, Bg, hv, adI, adJ, adK, adL, adM, eN, adN, adO, ki, Bh int32
	var adP, Bi, adQ, Bj, adR, adS, dw, adT, f0, adU, adV, kj, adW, adX, p2, adY int32
	var Bk, adZ, ad0, p3, ad1, Bl, Bm, cp, bg, Bn, dx, bd, Bo, ad2, ad3, ad4 int32
	var p4, p5, Bp, Bq, ad5, ad6, kk, ad7, ad8, ad9, aea, aeb, Br, p6, hw, kl int32
	var hx, aec, aed, aee, aef, aeg, cq, cr, aeh, km, aei, p7, Bs, Bt, Bu, Bv int32
	var hy, hz, hA, f1, hB, aej, aek, Bw, ael, p8, Bx, p9, aem, By, aen, hC int32
	var qa, qb, aeo, aep, aeq, Bz, BA, BB, BC, aer, kn, aes, aet, aeu, aev, aew int32
	var ko, BD, BE, BF, aex, BG, aey, BH, aez, BI, aeA, kp, kq, aeB, qc, aeC int32
	var kr, ks, aeD, qd, aeE, hD, aeF, BJ, aeG, aeH, aeI, aeJ, aeK, BK, kt, aeL int32
	var ku, kv, aeM, aeN, qe, aeO, aeP, aeQ, aeR, aeS, BL, eO, aeT, hE, aeU, kw int32
	var aeV, BM, BN, aeW, aeX, aeY, aeZ, ae0, ae1, ae2, BO, f2, ae3, hF, ae4, ae5 int32
	var ae6, ae7, ae8, qf, ae9, BP, BQ, BR, BS, afa, BT, BU, afb, afc, afd, BV int32
	var afe, aff, kx, ky, afg, afh, afi, kz, kA, afj, afk, afl, afm, BW, BX, afn int32
	var BY, afo, qg, BZ, afp, B0, afq, B1, afr, afs, aft, kB, afu, afv, afw, afx int32
	var afy, afz, qh, afA, afB, afC, afD, kC, afE, afF, afG, afH, afI, afJ, afK, B2 int32
	var afL, afM, qi, afN, afO, afP, afQ, afR, afS, afT, B3, qj, hG, f3, cU, ag int32
	var kD, afU, afV, qk, afW, afX, afY, afZ, f4, af0, kE, B4, af1, af2, ql, af3 int32
	var af4, af5, af6, B5, B6, B7, af7, B8, B9, Ca, Cb, qm, Cc, Cd, qn, af8 int32
	var Ce, Cf, Cg, f5, Ch, Ci, Cj, af9, aga, agb, agc, Ck, qo, Cl, Cm, Cn int32
	var Co, agd, age, agf, Cp, agg, agh, kF, agi, agj, Cq, agk, Cr, Cs, kG, Ct int32
	var agl, agm, agn, ago, agp, agq, Cu, agr, ags, agt, agu, agv, agw, agx, agy, agz int32
	var agA, Cv, agB, agC, Cw, qp, Cx, Cy, Cz, CA, cV, qq, agD, agE, agF, CB int32
	var agG, CC, CD, kH, CE, agH, CF, qr, CG, agI, agJ, CH, CI, qs, hH, CJ int32
	var qt, CK, CL, agK, agL, agM, agN, agO, agP, CM, CN, qu, hI, CO, qv, CP int32
	var CQ, agQ, agR, CR, agS, agT, agU, CS, kI, CT, agV, CU, agW, agX, agY, agZ int32
	var CV, eP, ag0, CW, ag1, ag2, ag3, ag4, ag5, ag6, ag7, ag8, CX, ag9, aha, ahb int32
	var dy, bm, ahc, eQ, CY, qw, qx, qy, qz, CZ, C0, kJ, C1, f6, f7, C2 int32
	var C3, C4, C5, ahd, ahe, ahf, ahg, ahh, ahi, C6, C7, C8, ahj, ahk, ahl, ahm int32
	var qA, ahn, aho, kK, ahp, ahq, ahr, kL, ahs, aht, kM, ahu, ahv, ahw, ahx, ahy int32
	var kN, qB, qC, ahz, ahA, C9, qD, Da, ahB, ahC, ahD, Db, ahE, ahF, kO, ahG int32
	var ahH, ahI, ahJ, ahK, ahL, ahM, ahN, qE, ahO, kP, Dc, Dd, qF, ahP, hJ, De int32
	var ahQ, Df, Dg, cs, ct, Dh, Di, Dj, qG, Dk, Dl, qH, qI, Dm, Dn, ahR int32
	var eR, ahS, ahT, ahU, ahV, ahW, qJ, qK, ahX, ahY, qL, ahZ, hK, ah0, ah1, ah2 int32
	var Do, ah3, ah4, ah5, ah6, qM, ah7, ah8, ah9, aia, aib, aic, qN, aid, Dp, Dq int32
	var Dr, aie, kQ, aif, aig, Ds, aih, aii, aij, aik, ail, bu, aim, ain, qO, aio int32
	var aip, aiq, air, ais, Dt, ait, Du, aiu, aiv, aiw, aix, aiy, aiz, aiA, aiB, aiC int32
	var aiD, aiE, aiF, aiG, aiH, aiI, kR, aiJ, aiK, aiL, aiM, qP, qQ, Dv, aiN, aiO int32
	var aiP, Dw, qR, Dx, Dy, qS, hL, Dz, DA, f8, f9, DB, DC, DD, qT, qU int32
	var DE, qV, qW, DF, DG, aiQ, aiR, kS, aiS, aiT, DH, aiU, aiV, aiW, aiX, aiY int32
	var aiZ, ai0, ai1, ai2, ai3, ai4, DI, ai5, ai6, ai7, kT, ai8, ai9, aja, ajb, ajc int32
	var qX, ajd, aje, ajf, qY, ajg, ajh, DJ, aji, hM, ajj, ajk, DK, ajl, ajm, cW int32
	var ajn, ajo, ajp, ajq, ajr, ajs, ajt, kU, aju, ajv, ajw, qZ, kV, ajx, DL, ajy int32
	var ajz, ajA, ajB, ajC, ajD, ajE, kW, ajF, ajG, ajH, q0, q1, ajI, ajJ, ajK, ajL int32
	var ajM, q2, ajN, ajO, ajP, ajQ, ajR, DM, DN, ajS, eS, q3, ajT, q4, ajU, ajV int32
	var ajW, q5, ajX, DO, ajY, ajZ, aj0, aj1, aj2, aj3, aj4, q6, aj5, aj6, aj7, aj8 int32
	var b6, aj9, q7, q8, aka, akb, DP, DQ, eT, DR, DS, q9, akc, ga, DT, akd int32
	var DU, DV, ake, DW, akf, akg, kX, akh, DX, aki, akj, akk, DY, akl, akm, akn int32
	var kY, ra, kZ, rb, ako, akp, akq, akr, aks, k0, k1, DZ, akt, aku, akv, akw int32
	var rc, akx, D0, aky, k2, akz, akA, k3, akB, k4, D1, rd, D2, D3, D4, D5 int32
	var re, D6, akC, akD, D7, D8, D9, Ea, Eb, Ec, Ed, k5, akE, akF, rf, rg int32
	var rh, Ee, akG, akH, Ef, Eg, ri, rj, Eh, Ei, akI, akJ, akK, Ej, akL, k6 int32
	var Ek, rk, akM, El, k7, akN, eU, akO, akP, akQ, akR, akS, akT, akU, rl, akV int32
	var k8, rm, rn, Em, hN, akW, En, Eo, akX, akY, gb, hO, akZ, ak0, ak1, bF int32
	var eV, ak2, Ep, ro, Eq, ak3, rp, Er, ak4, Es, Et, ak5, eW, ak6, ak7, ak8 int32
	var ak9, ala, alb, alc, rq, Eu, ald, k9, rr, rs, ale, alf, Ev, Ew, Ex, alg int32
	var Ey, Ez, alh, ali, alj, alk, rt, EA, EB, all, alm, aln, ru, eX, alo, alp int32
	var gc, EC, alq, dz, alr, als, eY, alt, rv, dA, alu, alv, alw, rw, rx, hP int32
	var alx, aly, ED, alz, alA, alB, EE, gd, alC, alD, EF, alE, alF, EG, alG, alH int32
	var alI, la, alJ, alK, alL, alM, alN, ry, alO, alP, alQ, rz, alR, alS, EH, alT int32
	var alU, dB, alV, EI, EJ, alW, alX, alY, alZ, al0, EK, al1, al2, al3, al4, al5 int32
	var EL, al6, al7, al8, EM, al9, lb, ama, amb, EN, amc, amd, ame, amf, amg, EO int32
	var bG, amh, ami, amj, amk, rA, EP, lc, aml, ld, EQ, dC, amm, amn, ER, amo int32
	var ES, ET, EU, EV, amp, EW, EX, EY, rB, EZ, amq, E0, rC, cX, E1, E2 int32
	var amr, E3, E4, E5, E6, E7, ams, E8, E9, Fa, amt, Fb, le, amu, amv, Fc int32
	var Fd, amw, amx, ge, hQ, amy, amz, amA, amB, amC, amD, Fe, amE, amF, amG, amH int32
	var amI, amJ, hR, amK, amL, rD, Ff, eZ, rE, rF, Fg, bQ, gf, amM, aO, amN int32
	var amO, amP, amQ, rG, rH, amR, Fh, amS, amT, amU, amV, amW, rI, rJ, Fi, amX int32
	var Fj, Fk, amY, Fl, aR, amZ, Fm, am0, am1, Fn, lf, am2, lg, am3, Fo, Fp int32
	var am4, lh, am5, am6, am7, Fq, Fr, gg, rK, bh, aY, am8, Fs, Ft, Fu, am9 int32
	var ana, anb, anc, and, ane, rL, li, anf, Fv, ang, anh, Fw, lj, dD, ani, anj int32
	var ank, anl, anm, Fx, ann, lk, ano, anp, rM, anq, Fy, anr, b7, Fz, ans, ant int32
	var rN, FA, hS, rO, anu, rP, rQ, rR, rS, FB, anv, FC, FD, anw, anx, FE int32
	var anz, anA, FF, FG, anB, FH, rT, FI, FJ, rU, FK, ll, FL, anC, anD, lm int32
	var anE, ln, anF, anG, anH, anI, FM, anJ, FN, anK, anL, lo, rV, anM, anN, rW int32
	var anO, FO, cY, FP, hT, rX, anP, anQ, FQ, rY, FR, lp, FS, FT, anR, lq int32
	var FU, anS, FV, rZ, r0, r1, r2, r3, anT, anU, FW, anV, anW, FX, FY, FZ int32
	var anX, anY, lr, anZ, F0, hU, an0, an1, an2, an3, r4, F1, an4, r5, hV, an5 int32
	var ls, r6, an6, an7, an8, an9, aoa, aob, aoc, F2, r7, aod, F3, aoe, aof, F4 int32
	var hW, hX, aog, aoh, aoi, F5, aoj, F6, aok, aol, F7, aom, aon, F8, aoo, lt int32
	var r8, F9, r9, aop, aoq, aor, aos, aot, aou, sa, Ga, aov, aow, Gb, aox, Gc int32
	var aoy, aoz, lu, bn, Gd, aoA, sb, aoB, aoC, Ge, Gf, aoD, sc, aoE, aoF, aoG int32
	var aoH, sd, aoI, Gg, aoJ, aoK, aoL, aoM, hY, aoN, aoO, Gh, se, Gi, aoP, aoQ int32
	var hZ, Gj, aoR, sf, aoS, aoT, aoU, Gk, lv, h0, aoV, aoW, aoX, lw, aoY, Gl int32
	var aoZ, Gm, Gn, Go, ao0, ao1, ao2, bi, a3, Gp, b8, ao3, Gq, Gr, ao4, ao5 int32
	var Gs, Gt, sg, ao6, ao7, ao8, ao9, apa, apb, apc, apd, Gu, ape, gh, apf, apg int32
	var cZ, aph, api, apj, apk, apl, Gv, apm, aE, bo, apn, Gw, sh, apo, app, bR int32
	var Gx, apq, apr, aps, lx, apt, apu, apv, apw, Gy, apx, apy, Gz, si, apz, apA int32
	var GA, apB, apC, h1, GB, GC, apD, GD, apE, apF, GE, apG, apH, GF, apI, GG int32
	var apJ, apK, sj, apL, apM, apN, apO, ly, GH, sk, lz, apP, GI, apQ, apR, GJ int32
	var apS, apT, GK, apU, GL, apV, apW, apX, GM, apY, GN, apZ, GO, GP, ap0, ap1 int32
	var ap2, ap3, ap4, ap5, ap6, GQ, GR, ap7, ap8, ap9, aqa, aqb, aqc, e0, aqd, aqe int32
	var aqf, aqg, GS, aqh, aqi, b9, bv, GT, GU, aqj, aqk, GV, GW, aql, GX, GY int32
	var aqm, aqn, GZ, G1, G2, G3, sl, sm, sn, so, G4, sp, sq, aqo, sr, ss int32
	var st, aqp, dE, G5, G6, aqq, su, aqr, aqs, G7, G8, aqt, G9, aqu, aqv, aqw int32
	var aqx, aqy, aqz, dF, aqA, Ha, aqB, Hb, Hc, Hd, sv, sw, He, e1, Hf, Hg int32
	var lA, aqC, bS, aqD, aqE, aqF, aqG, aqH, aqI, aqJ, aqK, aqL, aqM, lB, Hh, Hi int32
	var lC, aqN, aqO, aqP, aqQ, aqR, aqS, aqT, aqU, aqV, aqW, aqX, aqY, cu, gi, sx int32
	var Hj, Hk, aqZ, aq0, aq1, aq2, lD, aq3, aq4, Hl, aq5, aq6, aq7, Hm, Hn, bH int32
	var aq8, lE, lF, aq9, ara, arb, arc, a6, ard, lG, are, arf, c0, Ho, sy, sz int32
	var sA, sB, Hp, Hq, lH, Hr, gj, gk, Hs, Ht, Hu, Hv, lI, arg, Hw, arh int32
	var ari, Hx, arj, ark, Hy, sC, h2, Hz, HA, arl, arm, arn, aro, lJ, arp, arq int32
	var lK, arr, HB, lL, ars, art, aru, arv, lM, arw, arx, ary, arz, HC, lN, arA int32
	var arB, HD, arC, HE, arD, HF, arE, arF, arG, h3, arH, arI, arJ, arK, HG, HH int32
	var sD, HI, arL, HJ, arM, bT, c1, arN, arO, HK, h4, arP, arQ, arR, arS, arT int32
	var e2, arU, arV, bU, c2, arW, arX, arY, HL, h5, arZ, ar0, ar1, ar2, ar3, gl int32
	var ar4, ar5, ar6, ar7, ar8, ar9, cv, asa, asb, asc, asd, HM, sE, ase, asf, HN int32
	var asg, ash, asi, h6, asj, ask, asl, asm, asn, aso, cw, asp, HO, asq, sF, asr int32
	var HP, ass, ast, c3, asu, sG, asv, h7, sH, a7, asw, sI, asx, asy, asz, asA int32
	var e3, asB, asC, asD, asE, asF, asG, asH, asI, sJ, HQ, HR, asJ, HS, lO, HT int32
	var asK, HU, HV, HW, a8, dG, HX, asL, sK, asM, asN, lP, ca, h8, lQ, asO int32
	var asP, sL, asQ, asR, HY, HZ, asS, H0, sM, asT, asU, asV, lR, asW, lS, asX int32
	var asY, asZ, H1, a9, as0, bI, as1, lT, H2, as2, sN, as3, bV, h9, sO, H3 int32
	var H4, H5, H6, sP, H7, gm, H8, dH, sQ, lU, sR, sS, H9, Ia, Ib, Ic int32
	var Id, Ie, If, Ig, Ih, Ii, Ij, Ik, lV, sT, sU, Il, gn, Im, dI, sV int32
	var lW, sW, sX, In, Io, Ip, Iq, as4, lX, Ir, sY, Is, gp, gq, It, Iu int32
	var Iv, sZ, lY, s0, gr, s1, as5, gs, as6, as7, lZ, Iw, Ix, ia, as8, as9 int32
	var ata, l1, atb, Iy, Iz, IA, atc, l2, e4, s2, s3, s4, IB, atd, IC, ate int32
	var ID, IE, gt, l3, s5, dJ, s6, s7, IF, IG, IH, II, IJ, IK, ib, l4 int32
	var IL, bw, atf, atg, ath, s8, ati, s9, atj, atk, atl, l5, atm, IM, atn, IN int32
	var ato, ic, atp, atq, IO, l6, IP, IQ, IR, ta, l7, tb, gu, tc, atr, gv int32
	var ats, att, l8, IS, IT, id, atu, atv, atw, l9, atx, IU, IV, aty, atz, td int32
	var IW, te, IX, tf, IY, IZ, I0, tg, atA, atB, atC, ie, I1, dK, th, I2 int32
	var ti, atD, bW, ig, tj, I3, I4, I5, I6, tk, I7, gw, I8, dL, tl, ma int32
	var tm, tn, I9, Ja, Jb, Jc, Jd, Je, Jf, Jg, Jh, Ji, Jj, Jk, mb, to int32
	var tp, Jl, gx, Jm, dM, tq, mc, tr, ts, Jn, Jo, Jp, Jq, atE, md, Jr int32
	var atF, Js, atG, Jt, tt, Ju, atH, Jv, atI, Jw, atJ, atK, atL, me, atM, atN int32
	var atO, atP, atQ, tu, atR, atS, atT, atU, atV, atW, atX, atY, atZ, at0, tv, at1 int32
	var at2, at3, at4, at5, at6, Jx, at7, c4, at8, at9, aua, Jy, a2, aub, Jz, ih int32
	var mf, auc, JA, aud, gy, aue, JB, auf, aug, tw, tx, ty, auh, tz, aui, gz int32
	var auj, mg, auk, aul, JC, aum, aun, auo, aup, tA, auq, mh, aur, aus, aut, auu int32
	var auv, auw, aux, tB, auy, mi, auz, auA, auB, tC, auC, auD, JD, auE, auF, auG int32
	var JE, tD, JF, JG, mj, tE, auH, auI, JH, mk, tF, gA, JI, JJ, tG, JK int32
	var tH, JL, tI, JM, ml, tJ, JN, JO, tK, tL, JP, JQ, tM, JR, mm, auJ int32
	var auK, tN, JS, JT, auL, auM, mn, auN, auO, auP, auQ, auR, mo, tO, gB, mp int32
	var tP, dN, auS, auT, JU, auU, auV, auW, JV, JW, auX, auY, ii, auZ, au0, au1 int32
	var au2, au3, JX, au4, tQ, tR, au5, dO, dP, JY, JZ, au6, au7, au8, au9, J0 int32
	var ava, J1, avb, avc, avd, J2, J3, ave, avf, avg, avh, avi, avj, J4, avk, J5 int32
	var avl, avm, avn, J6, J7, avo, avp, avq, avr, J8, avs, dQ, avt, avu, avv, avw int32
	var avx, avy, J9, avz, avA, Ka, avB, avC, avD, avE, avF, avG, avH, avI, avJ, avK int32
	var avL, avM, avN, avO, avP, avQ, tS, avR, avS, avT, avU, avV, avW, avX, avY, avZ int32
	var av0, tT, e5, av1, cb, cx, av2, av3, av4, av5, av6, av7, av8, av9, awa, awb int32
	var awc, awd, awe, awf, awg, awh, awi, Kb, awj, Kc, awk, awl, awm, awn, awo, c5 int32
	var tU, gC, awp, awq, awr, Kd, aws, awt, awu, awv, aww, awx, awy, awz, awA, awB int32
	var awC, e6, awD, ij, awE, tV, Ke, Kf, tW, Kg, Kh, Ki, tX, Kj, awF, awG int32
	var Kk, Kl, Km, Kn, Ko, Kp, Kq, mq, awH, awI, tY, tZ, t0, Kr, awJ, awK int32
	var Ks, Kt, t1, t2, mr, t3, ms, Ku, Kv, awL, awM, awN, awO, awP, awQ, awR int32
	var e7, awS, Kw, Kx, awT, mt, Ky, awU, awV, awW, awX, awY, awZ, aw0, mu, aw1 int32
	var aw2, aw3, Kz, aw4, aw5, aw6, t4, aw7, mv, aw8, aw9, axa, axb, axc, axd, axe int32
	var axf, axg, axh, axi, axj, KA, axk, axl, axm, axn, axo, t5, axp, axq, axr, t6 int32
	var KB, axs, axt, t7, axu, KC, axv, KD, axw, axx, ik, axy, axz, KE, axA, axB int32
	var axC, KF, KG, axD, axE, axF, KH, mw, axG, axH, axI, t8, axJ, axK, axL, axM int32
	var mx, axN, axO, axP, t9, axQ, axR, axS, axT, ua, axU, axV, axW, KI, ub, axX int32
	var axY, uc, axZ, ax0, ud, ax1, ax2, ax3, ax4, ax5, ue, ax6, uf, KJ, ax7, ax8 int32
	var e8, ax9, aya, KK, ayb, ayc, ayd, aye, ug, gD, cc, ayf, cy, ayg, KL, ayh int32
	var KM, ayi, KN, ayj, KO, ayk, uh, bJ, ayl, aym, KP, ayn, KQ, ayo, ayp, ayq int32
	var ui, KR, dR, ayr, KS, ays, il, ayt, my, ayu, ayv, ayw, KT, im, ayx, mz int32
	var ayy, ayz, ayA, KU, ayB, KV, ayC, uj, dS, ayD, ayE, KW, KX, KY, ayF, ayG int32
	var KZ, ayH, in, ayI, ayJ, ayK, K0, ayL, ayM, K1, ayN, ayO, K2, gE, mA, K3 int32
	var K4, ayP, ayQ, K5, ayR, K6, K7, K8, ayS, ayT, ayU, ayV, ayW, io, ayX, mB int32
	var ayY, ayZ, ay0, ip, iq, ay1, uk, K9, ay2, La, Lb, ul, Lc, ay3, Ld, Le int32
	var um, Lf, ay4, Lg, dT, ay5, ay6, Lh, ay7, ay8, ay9, Li, aza, gF, azb, ir int32
	var Lj, azc, mC, un, azd, aze, uo, Lk, Ll, Lm, azf, up, azg, azh, azi, Ln int32
	var Lo, uq, ur, Lp, azj, azk, azl, Lq, azm, Lr, azn, azo, Ls, azp, us, azq int32
	var azr, azs, is, azt, azu, ut, azv, uu, azw, gG, azx, aS, azy, mD, uv, uw int32
	var azz, azA, ux, Lt, Lu, Lv, azB, Lw, azC, azD, bp, mE, Lx, Ly, Lz, c6 int32
	var uy, LA, uz, LB, LC, it, LD, mF, LE, uA, LF, LG, uB, mG, LH, LI int32
	var LJ, LK, LL, azE, LM, LN, e9, uC, uD, cz, mH, LO, LP, LQ, c7, uE int32
	var LR, uF, LS, LT, iu, LU, mI, LV, uG, LW, LX, uH, mJ, LY, LZ, L0 int32
	var L2, L3, azF, L5, L6, cd, L7, aV, aZ, L9, azG, azH, azI, azJ, azK, azL int32
	var azM, azN, azO, azP, uI, azQ, Ma, azR, azS, azT, Mb, Mc, Md, Me, azU, uJ int32
	var azV, uK, azW, azX, azY, azZ, Mf, az0, fa, az1, az2, az3, iv, az4, Mg, az5 int32
	var az6, az7, mK, az8, az9, aAa, aAb, uL, aAc, aAd, aAe, aAf, aAg, aAh, aAi, aAj int32
	var uM, aAk, uN, Mh, aAl, aAm, aAn, uO, aAo, aAp, Mi, aAq, uP, aAr, Mj, aAs int32
	var aAt, aAu, aAv, fb, aAw, Mk, aAx, aN, mL, mM, Ml, Mm, Mn, c8, c9, uQ int32
	var Mo, uR, Mp, Mq, iw, Mr, mN, Ms, uS, Mt, Mu, uT, mO, Mv, Mw, Mx int32
	var My, Mz, aAy, MA, MB, fc, aAz, aAA, aAB, aAC, aAD, mP, MC, mQ, MD, gH int32
	var uU, aAE, aAF, aAG, aAH, dU, aAI, mR, uV, ME, MF, MG, mS, aAJ, uW, aAK int32
	var MH, MI, aAL, uX, uY, uZ, u0, u1, aAM, aAN, ix, MJ, aAO, aAP, aAQ, mT int32
	var aAR, aAS, u2, MK, aAT, ML, aAU, aAV, u3, aAW, aAX, aAY, aAZ, aA0, MM, u4 int32
	var aA1, aA2, aA3, MN, aA4, aA5, aA6, aA7, aA8, u5, dV, aA9, aBa, aBb, aBc, MO int32
	var aBd, aBe, aBf, aBg, aBh, aBi, aBj, gI, gJ, aBk, aBl, mU, aBm, aBn, u6, aBo int32
	var MP, aBp, bX, MQ, aBq, aBr, aBs, aBt, aBu, aBv, aBw, aBx, aBy, aBz, aBA, aBB int32
	var aBC, aBD, aBE, aBF, aBG, aBH, u7, gK, dW, MR, MS, MT, aBI, MU, aBJ, MV int32
	var MW, MX, aBK, aBL, aBM, aBN, MY, aBO, mV, mW, aBP, aBQ, iy, aBR, aBS, aBT int32
	var iz, aBU, MZ, cA, aBV, aBW, aBX, aBY, M0, aBZ, M1, aB0, M2, M3, u8, fd int32
	var u9, iA, M4, M5, mX, M6, aB1, aB2, aB3, aB4, M7, aB5, aB6, aB7, mY, aB8 int32
	var aB9, aCa, aCb, aCc, va, aCd, aCe, aCf, vb, aCg, aCh, M8, aCi, bx, vc, M9 int32
	var Na, Nb, Nc, mZ, vd, Nd, Ne, Nf, Ng, aCj, aCk, m0, aCl, Nh, Ni, ve int32
	var Nj, Nk, Nl, Nm, Nn, No, vf, Np, Nq, aCm, aCn, aCo, Nr, Ns, Nt, aCp int32
	var aCq, aCr, aCs, Nu, aCt, aCu, aCv, m1, aCw, aCx, aCy, aCz, aCA, vg, aCB, aCC int32
	var aCD, vh, aCE, aCF, Nv, aCG, dX, Nw, Nx, Ny, aCH, aCI, Nz, aCJ, NA, NB int32
	var NC, aCK, aCL, ND, NE, NF, aCM, NG, m2, NH, aCN, vi, aCO, aCP, aCQ, aCR int32
	var NI, iB, m3, aCS, aCT, aCU, aCV, aCW, aCX, aCY, aCZ, aC0, aC1, aC2, aC3, gL int32
	var gM, aC4, aC5, NJ, NK, vj, NL, NM, NN, NO, NP, NQ, NR, NS, NT, NU int32
	var NV, NW, NX, NY, NZ, N0, N1, m4, m5, iC, m6, iD, vk, vl, m7, vm int32
	var vn, vo, m8, vp, vq, vr, vs, vt, vu, vv, vw, aC6, m9, iE, na, nb int32
	var nc, nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np, nq, vx int32
	var nr, aC7, aC8, aC9, aDa, gN, ns, aDb, aDc, N2, aDd, N3, aDe, iF, gO, N4 int32
	var aDf, N5, aDg, aDh, aDi, vy, N6, vz, N7, aDj, N8, N9, Oa, Ob, vA, Oc int32
	var Od, Oe, Of, vB, aDk, Og, aDl, aDm, fe, nt, aDn, aDo, aDp, vC, nu, iG int32
	var aDq, Oh, Oi, aDr, aDs, Oj, Ok, ff, aDt, aDu, aDv, aDw, iH, aDx, aDy, aDz int32
	var aDA, aDB, aDC, gP, aDD, aDE, aDF, aDG, aDH, dY, aDI, aDJ, aDK, nv, aDL, Ol int32
	var aDM, aDN, vD, aDO, aDP, aDQ, nw, aDR, aDS, aDT, vE, Om, aDU, vF, vG, vH int32
	var aDV, aDW, aDX, da, aDY, aDZ, aD0, aD1, aD2, aD3, gQ, aD4, nx, aD5, On, aD6 int32
	var aD7, vI, Oo, Op, Oq, Or, aD8, vJ, aD9, ny, nz, aEa, aEb, aEc, aEd, aEe int32
	var dZ, aEf, aEg, aEh, vK, aEi, Os, aEj, aEk, aEl, Ot, aEm, Ou, Ov, Ow, iI int32
	var aEn, Ox, aEo, aEp, aEq, aEr, Oy, Oz, OA, aEs, aEt, aEu, aEv, vL, aEw, aEx int32
	var OB, gR, OC, vM, OD, aEy, aEz, aEA, aEB, d0, nA, aEC, OE, aED, aEE, aEF int32
	var OF, aEG, OG, OH, OI, aEH, aEI, aEJ, vN, OJ, aEK, OK, vO, OL, aEL, aEM int32
	var aEN, aEO, aEP, aEQ, fg, aER, OM, aES, ON, aET, aEU, aEV, vP, vQ, aEW, aEX int32
	var OO, aEY, fh, iJ, aEZ, aE0, fi, aE1, OP, iK, gS, OQ, aE2, aE3, aE4, OR int32
	var aE5, OS, aE6, aE7, aE8, OT, vR, bY, bj, d1, aE9, gT, aFa, aFb, aFc, iL int32
	var iM, vS, nB, aFd, vT, vU, aFe, aFf, OU, OV, gU, vV, nC, OW, aFg, OX int32
	var OY, aFh, aFi, aFj, OZ, nD, O0, O1, vW, vX, O2, aFk, vY, O3, vZ, d2 int32
	var aFl, aFm, aFn, aFo, aFp, aFq, aFr, aFs, O4, O5, be, aFt, O6, aFu, aFv, aFw int32
	var iN, iO, v0, nE, aFx, v1, v2, aFy, aFz, O7, O8, gV, v3, nF, O9, aFA int32
	var Pa, Pb, aFB, aFC, aFD, Pc, nG, Pd, Pe, v4, v5, Pf, aFE, v6, Pg, v7 int32
	var d3, aFF, aFG, aFH, aFI, aFJ, aFK, aFL, aFM, Ph, v8, fj, v9, d4, wa, aFN int32
	var Pi, Pj, aFO, wb, wc, d5, aFP, nH, aFQ, Pk, aFR, Pl, aFS, aFT, Pm, gW int32
	var aFU, Pn, wd, we, Po, Pp, aFV, wf, Pq, Pr, Ps, wg, Pt, Pu, Pv, Pw int32
	var db, fk, iP, iQ, iR, nI, nJ, wh, fl, wi, Px, gX, Py, gY, aFW, nK int32
	var aFX, aFY, aFZ, aF0, wj, aF1, aF2, Pz, wk, PA, PB, aF3, aF4, wl, nL, nM int32
	var aF5, aF6, wm, PC, aF7, aF8, aF9, aGa, iS, aGb, nN, aGc, aGd, aGe, wn, wo int32
	var PD, aGf, PE, PF, PG, PH, PI, aGg, nO, gZ, nP, g0, nQ, iT, nR, iU int32
	var aGh, nS, aGi, aGj, aGk, g1, aGl, nT, aGm, aGn, aGo, aGp, PJ, aGq, aGr, aGs int32
	var iV, wp, aGt, PK, aGu, aGv, aGw, aGx, aGy, nU, wq, nV, nW, aGz, aGA, PL int32
	var aGB, PM, aGC, aGD, PN, aGE, wr, aGF, PO, aGG, aGH, PP, aGI, aGJ, aGK, aGL int32
	var nX, aGM, aGN, aGO, aGP, aGQ, PQ, cB, aGR, nY, aGS, aGT, nZ, aGU, aGV, aGW int32
	var ws, wt, aGX, aGY, aGZ, wu, PR, iW, PS, PT, wv, PU, aG0, PV, cC, dc int32
	var aG1, aG2, fm, aG3, ww, aG4, PW, aG5, wx, aG6, aG7, n0, aG8, PX, wy, PY int32
	var PZ, P0, P1, aG9, aHa, n1, aHb, aHc, aHd, aHe, aHf, P2, aHg, P3, g2, aHh int32
	var aHi, aHj, P4, iX, aHk, aHl, iY, aHm, iZ, aHn, P5, P6, aHo, P7, aHp, aHq int32
	var aHr, aHs, aHt, aHu, aHv, wz, P8, aHw, aHx, ce, aHy, aHz, aHA, aHB, aHC, aHD int32
	var aHE, aHF, n2, P9, aHG, aHH, aHI, aHJ, a4, aHK, aHL, Qa, aHM, aHN, aHO, aHP int32
	var aHQ, n3, aHR, aHS, aHT, aHU, aHV, aHW, aHX, aHY, aHZ, aH0, aH1, aH2, aH3, aH4 int32
	var aH5, aH6, aH7, aH8, d6, wA, wB, Qb, Qc, aH9, wC, Qd, aIa, Qe, aIb, aIc int32
	var aId, Qf, aIe, Qg, aIf, aIg, wD, Qh, Qi, aIh, aIi, i0, aIj, aIk, Qj, aIl int32
	var aIm, aIn, aIo, aIp, Qk, Ql, g3, aIq, i1, Qm, aIr, n4, wE, aIs, aIt, wF int32
	var Qn, Qo, Qp, aIu, wG, aIv, aIw, aIx, Qq, Qr, n5, Qs, aIy, aIz, aIA, aIB int32
	var Qt, Qu, aIC, i2, aID, wH, wI, aIE, aIF, cf, Qv, aIG, aIH, aW, wJ, Qw int32
	var aII, n6, Qx, wK, Qy, wL, wM, Qz, n7, QA, QB, wN, wO, wP, QC, QD int32
	var cD, wQ, n8, fn, g4, QE, aIJ, wR, wS, g5, fo, n9, aIK, wT, dd, oa int32
	var aIL, QF, wU, wV, wW, QG, QH, QI, i3, wX, QJ, aIM, aIN, QK, g6, QL int32
	var ob, wY, wZ, w0, aIO, aIP, w1, QM, QN, w2, QO, w3, aIQ, aIR, aIS, de int32
	var d7, aIT, aIU, QP, i4, aIV, aIW, aIX, aIY, QQ, fp, d8, w4, aIZ, aI0, w5 int32
	var aI1, QR, QS, QT, w6, QU, aI2, w7, aI3, aI4, aI5, aI6, w8, QV, aI7, QW int32
	var aI8, i5, aI9, QX, QY, aJa, i6, d9, fq, oc, aJb, i7, aJc, ea, aJd, aJe int32
	var aJf, aJg, QZ, aJh, aJi, aJj, i8, aJk, aJl, aJm, Q0, w9, aJn, od, fr, fs int32
	var Q1, Q2, Q3, Q4, Q5, Q6, aJo, aJp, aJq, Q7, Q8, aJr, aJs, i9, aJt, Q9 int32
	var aJu, aJv, aJw, Ra, aJx, aJy, ja, aJz, Rb, Rc, aJA, Rd, xa, a0, aJB, Re int32
	var aJC, Rf, Rg, aJD, Rh, aJE, oe, aJF, aJG, aJH, aJI, xb, aJJ, aJK, Ri, Rj int32
	var aJL, Rk, aJM, Rl, jb, aJN, Rm, aJO, aJP, aJQ, aJR, Rn, Ro, aJS, Rp, eb int32
	var aJT, aJU, aJV, aJW, bf, aJX, aJY, aJZ, aJ0, xc, aJ1, Rq, aJ2, jc, aJ3, aJ4 int32
	var aJ5, aJ6, aJ7, Rr, aJ8, xd, aJ9, aKa, aKb, aKc, xe, xf, Rs, aKd, aKe, Rt int32
	var aKf, aKg, aKh, of, aKi, aKj, aKk, aKl, aKm, Ru, aKn, og, aKo, aKp, aKq, aKr int32
	var aKs, xg, xh, oh, aKt, aKu, Rv, aKv, aKw, aKx, aKy, aKz, Rw, aKA, aKB, xi int32
	var aKC, Rx, Ry, aKD, aKE, aKF, aKG, ec, aKH, by, aKI, Rz, aKJ, RA, aKK, aKL int32
	var aKM, aKN, RB, aKO, RC, aKP, aKQ, aKR, bZ, aKS, xj, jd, aKT, aKU, RD, aKV int32
	var ft, RE, RF, aKW, aKX, xk, aKY, RG, xl, je, RH, aKZ, aK0, xm, aK1, xn int32
	var RI, RJ, aK2, RK, aK3, aK4, aK5, aK6, aK7, oi, aK8, aK9, aLa, aLb, aLc, aLd int32
	var RL, RM, oj, xo, RN, RO, aLe, RP, aLf, RQ, df, dg, aLg, aLh, fu, aLi int32
	var aLj, ok, xp, aLk, RR, aLl, aLm, xq, ol, aLn, cE, aLo, aLp, aLq, aLr, aLs int32
	var aLt, aLu, aLv, aLw, aLx, aLy, RS, om, aLz, aLA, aLB, aLC, aLD, xr, aLE, aLF int32
	var aLG, xs, aLH, aLI, aLJ, aLK, aLL, aLM, aLN, aLO, aLP, RT, xt, RU, aLQ, RV int32
	var g7, aLR, aLS, aLT, aLU, RW, RX, aLV, aLW, aLX, RY, on, aLY, aLZ, RZ, aL0 int32
	var aL1, aL2, aL3, xu, xv, aL4, R0, aL5, aL6, aL7, aL8, aL9, xw, R1, R2, aMa int32
	var aMb, oo, aMc, aMd, aMe, R3, op, xx, aMf, aMg, R4, ed, xy, aMh, R5, aMi int32
	var aMj, R6, aMk, aMl, xz, R7, oq, aMm, R8, xA, aMn, aMo, aMp, aMq, or, g8 int32
	var aMr, aMs, aMt, aMu, aMv, R9, aMw, Sa, aMx, Sb, Sc, Sd, aMy, Se, Sf, aMz int32
	var Sg, xB, aMA, aMB, aMC, aMD, xC, Sh, xD, aME, Si, aMF, aMG, aMH, aMI, aMJ int32
	var aMK, aML, aMM, aMN, xE, aMO, aMP, Sj, Sk, aMQ, Sl, aMR, aMS, Sm, aMT, aMU int32
	var aMV, Sn, So, xF, Sp, aMW, Sq, aMX, aMY, aMZ, xG, Sr, aM0, aM1, os, Ss int32
	var jf, aM2, aM3, aM4, St, aM5, aM6, Su, aM7, aM8, aM9, aNa, aNb, aNc, Sv, Sw int32
	var Sx, Sy, Sz, aNd, jg, ee, aNe, aNf, aNg, xH, aNh, aNi, ot, aNj, fv, aNk int32
	var SA, SB, aNl, aNm, aNn, aNo, aNp, SC, cF, ou, aNq, xI, xJ, xK, SD, aNr int32
	var aNs, aNt, aNu, SE, SF, aNv, SG, aNw, SH, SI, SJ, aNx, aNy, aNz, xL, aNA int32
	var aNB, aNC, aND, xM, aNE, xN, aNF, SK, SL, aNG, xO, xP, SM, aNH, aNI, xQ int32
	var aNJ, SN, SO, SP, SQ, xR, xS, xT, SR, aNK, aNL, xU, aNM, SS, aNN, xV int32
	var g9, xW, ST, ov, aNO, aNP, SU, aNQ, aNR, aNS, SV, SW, SX, xX, SY, b0 int32
	var aNT, aNU, aNV, aNW, aNX, aNY, aNZ, aN0, aN1, aN2, aN3, aN4, aN5, aN6, aN7, aN8 int32
	var aN9, aOa, aOb, SZ, aOc, aOd, aOe, xY, aOf, jh, aOg, cG, cH, aOh, aOi, aOj int32
	var ba, aOk, S0, aOl, S1, aOm, ji, ha, S2, aOn, S3, aOo, aOp, aOq, xZ, S4 int32
	var x0, S5, aOr, S6, S7, S8, S9, aOs, jj, aOt, fw, aOu, x1, aOv, Ta, x2 int32
	var aOw, aOx, aOy, Tb, Tc, aOz, aOA, Td, Te, jk, aOB, ow, aOC, aOD, aOE, aOF int32
	var aOG, x3, ox, Tf, aOH, fx, x4, Tg, aOI, aOJ, oy, aOK, aOL, aOM, aON, aOO int32
	var aOP, Th, aOQ, Ti, aOR, oz, aOS, aOT, aOU, Tj, Tk, aOV, Tl, aOW, Tm, hb int32
	var Tn, To, aOX, aOY, oA, aOZ, aO0, aO1, aO2, Tp, aO3, Tq, Tr, Ts, x5, aO4 int32
	var oB, x6, Tt, aO5, aO6, Tu, Tv, aO7, Tw, Tx, bz, Ty, x7, jl, Tz, bq int32
	var oC, dh, hc, ef, aO8, aO9, oD, oE, jm, TA, x8, x9, ya, TB, aPa, aPb int32
	var TC, aPc, aPd, TD, aPe, aPf, aPg, eg, oF, TE, oG, bb, TF, TG, TH, TI int32
	var jn, jo, TJ, oH, jp, aPh, yb, aPi, aPj, aPk, aPl, aPm, aPn, TK, TL, aPo int32
	var aPp, eh, TM, aPq, aPr, aPs, yc, TN, cI, a5, bk, TO, cg, TP, TQ, TR int32
	var TS, aPt, TT, TU, aPu, yd, ye, aPv, aPw, aPx, aPy, aPz, jq, jr, yf, oI int32
	var aPA, yg, yh, aPB, aPC, TV, TW, hd, yi, oJ, TX, aPD, TY, TZ, aPE, aPF int32
	var aPG, T1, oK, T2, T3, yj, yk, T4, aPH, yl, T5, ym, ei, aPI, aPJ, aPK int32
	var aPL, aPM, aPN, aPO, aPP, T6, T7, T8, yn, aPQ, aPR, fy, fz, T9, Ua, aPS int32
	var Ub, aPT, fA, yo, Uc, aPU, aPV, Ud, Ue, Uf, aPW, Ug, Uh, aPX, yp, aPY int32
	var js, Ui, Uj, Uk, Ul, Um, Un, he, di, Uo, Up, Uq, aPZ, aP0, ej, Ur int32
	var aP1, Us, Ut, Uu, aP2, Uv, aP3, aP4, aP5, aP6, aP7, aP8, yq, Uw, Ux, oL int32
	var oM, aP9, Uy, Uz, UA, aQa, aQb, yr, aQc, aQd, fB, bl, jt, ju, aQe, UB int32
	var aQf, oN, UC, UD, aQg, UE, aQh, dj, ys, UF, yt, UG, UH, jv, UI, oO int32
	var UJ, yu, UK, UL, yv, oP, UM, UN, UO, UP, UQ, UR, aQi, US, dk, UT int32
	var yw, yx, yy, yz, UU, aQj, UV, UW, aQk, aQl, ek, oQ, oR, jw, UX, UY int32
	var UZ, yA, oS, oT, U0, aQm, aQn, yB, U1, U2, U3, U4, aQo, aQp, aQq, oU int32
	var aQr, aQs, aQt, aQu, yC, yD, el, em, yE, en, jx, oV, U5, U6, bc, oW int32
	var yF, yG, U7, yH, U8, U9, aQv, Va, aQw, dl, yI, Vb, yJ, Vc, Vd, jy int32
	var Ve, oX, Vf, yK, Vg, Vh, yL, oY, Vi, Vj, Vk, Vl, Vm, Vn, aQx, Vo int32
	var cJ, fC, yM, Vp, aQy, Vq, yN, Vr, Vs, Vt, Vu, fD, oZ, yO, aQz, aQA int32
	var aQB, aQC, aQD, aQE, aQF, yP, jz, aQG, aQH, aQI, aQJ, aQK, o0, o1, eo, o2 int32
	var ep, aQL, cK, aQM, jA, aQN, aQO, aQP, aQQ, aQR, aQS, aQT, aQU, aQV, ch, Vv int32
	var b1, cL, aP, ci, jB, hf, hg, cM, fE, jC, jD, cN, fF, jE, jF, jG int32
	var jH, jI, jJ, jK, aQW, af, aQX, aQY, aQZ, yQ, aQ0, aQ1, aQ2, aT, Vw, aQ3 int32
	var aQ4, aQ5, aQ6, aQ7, aQ8, aQ9, aRa, aRb, aRc, yR, aRd, Vx, aRe, aRf, aRg, Vy int32
	var Vz, VA, VB, aRh, yS, aRi, fG, VC, aRj, aRk, aRl, aRm, aRn, aRo, VD, VE int32
	var aRp, VF, aRq, VG, aRr, aRs, yT, aRt, aRu, VH, aRv, aRw, aRx, aRy, aRz, aRA int32
	var aRB, aRC, aRD, aRE, yU, aRF, VI, aRG, aRH, aRI, VJ, VK, VL, VM, aRJ, yV int32
	var aRK, VN, aRL, dm, VO, aRM, VP, aRN, aRO, aRP, fH, aRQ, aRR, aRS, bK, o3 int32
	var aRT, aRU, aRV, aRW, aRX, yW, o4, o5, aRY, aRZ, aR0, aR1, aR2, aR3, aR4, aR5 int32
	var aR6, aR7, aR8, aR9, yX, aSa, o6, aSb, VQ, aSc, VR, VS, aSd, aSe, o7, VT int32
	var aSf, aSg, aSh, aSi, aSj, aSk, aSl, VU, aSm, aX, VV, aSn, aSo, aSp, aSq, aSr int32
	var aSs, aSt, aSu, aSv, aSw, yY, aSx, VW, aSy, aSz, aSA, VX, VY, VZ, V0, aSB int32
	var yZ, aSC, o8, aSD, aSE, aSF, aSG, jL, aSH, aSI, o9, dn, do, eq, er, es int32
	var et, eu, ev, aSJ, jM, hh, V1, V2, V3, aSK, V4, V5, V6, y0, fI, V7 int32
	var pa, y1, aSL, y2, aSM, aSN, y3, aSO, y4, aSP, aSQ, aSR, aSS, aST, aSU, aSV int32
	var aSW, ai, aj, ak, al, am, an, ao, ah, ap, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aSX, V8, ew, ex, aSY, V9, bL, cj, bM, ck, bN int32
	var aSZ, Wa, aS0, aS1, aS2, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, aF, aG, aH, aD, aI, aJ, aK int32
	var aS3, aS4, aS5, aS6, Wb, aS7, Wc, aS8, Wd, We, jN, aS9, Wf, aTa, V, W int32
	var X, Y, Z, aa, ab, ac, dp, Wg, ey, aQ, Wh, Wi, Wj, Wk, Wl, y5 int32
	var y6, y7, hi, aTb, Wm, aTc, b2, aTd, Wn, y8, aTe, hj, aTf, Wo, Wp, Wq int32
	var aTg, aTh, Wr, aTi, aTj, aTk, aTl, aTm, aTn, aTo, aTp, Ws, aTq, Wt, aTr, Wu int32
	var Wv, jO, aTs, Ww, aTt, y9, Wx, Wy, Wz, WA, aTu, WB, aTv, aTw, WC, aTx int32
	var aTy, aTz, WD, za, WE, WF, aTA, WG, aTB, aTC, aTD, zb, WH, WI, WJ, aTE int32
	var aTF, aTG, jP, jQ, aTH int32
	var zc, pb, i, WK, g, WL, aTI, aTJ, aTK, aTL, aTM, aTN, aTO, aTP, aTQ, aTR int64
	var aTS, aTT, aTU, aTV, aTW, aTX, WM, aTY, aTZ, aT0, pc, aT1, WN, aT2, WO, aT3 int64
	var bO, aT4, WP, aT5, br, WQ, jR, WR, WS, fJ, aT6, WT, aT7, ez, aT8, aT9 int64
	var WU, WV, aUa, aUb, WW, aUc, WX, aUd, WY, WZ, aUe, aUf, zd, jS, aUg, aUh int64
	var fK, aUi, fL, W0, W1, fM, aUj, fN, W2, W3, aUk, W4, aUl, aUm, aUn, aUo int64
	var W5, aUp, W6, W7, W8, W9, Xa, jT, aUq, aUr, pd, aUs, Xb, pe, aUt, Xc int64
	var Xd, Xe, Xf, Xg, Xh, aUu, aUv, aUw, aUx, aUy, aUz, Xi, Xj, Xk, Xl, Xm int64
	var Xn, Xo, Xp, Xq, Xr, aUA, aUB, aUC, hk, aUD, aUE, pf, Xs, Xt, Xu, Xv int64
	var Xw, ze, zf, zg, Xx, Xy, Xz, XA, aUF, aUG, XB, aUH, fO, aUI, XC, aUJ int64
	var eA, aUK, aUL, aUM, aUN, aUO, aUP, aUQ, XD, aUR, aUS, aUT, aUU, aUV, aUW, XE int64
	var aUX, aUY, aUZ, XF, XG, XH, XI, XJ, XK, XL, XM, XN, aU0, XO, XP, XQ int64
	var XR, aU1, XS, aU2, pg, aU3, aU4, XT, aU5, zh, aU6, aU7, XU, aU8, aU9, XV int64
	var XW, aVa, aVb, aVc, aVd, aVe, aVf, aVg, XX, aVh, XY, aVi, aVj, XZ, aVk, aVl int64
	var X0, aVm, X1, X2, aVn, aVo, aVp, aVq, X3, X4, X5, X6, X7, X8, aVr, aVs int64
	var zi, X9, ph, Ya, zj, zk, aVt, aVu, Yb, Yc, Yd, Ye, Yf, Yg, Yh, Yi int64
	var Yj, Yk, Yl, Ym, pi, pj, pk, pl, zl, Yn, aVv, pm, aVw, aVx, aVy, zm int64
	var Yo, Yp, aVz, Yq, zn, eB, zo, Yr, pn, zp, Ys, zq, Yt, zr, zs, aVA int64
	var aVB, aVC, aVD, Yu, Yv, aVE, aVF, aVG, aVH, aVI, bA, dq, zt, Yw, zu, Yx int64
	var Yy, aVJ, zv, aVK, zw, Yz, aVL, aVM, fP, zx, YA, YB, YC, aVN, aVO, zy int64
	var YD, YE, aVP, aVQ, aVR, aVS, aVT, aVU, aVV, zz, aVW, YF, jU, YG, zA, YH int64
	var zB, YI, zC, YJ, YK, YL, YM, aVX, YN, aVY, cl, YO, YP, YQ, YR, YS int64
	var YT, YU, YV, aVZ, aV0, fQ, YW, aV1, aV2, aV3, aV4, aV5, aV6, aV7, aV8, aV9 int64
	var aWa, zD, YX, aWb, po, aWc, aWd, aWe, zE, YY, YZ, aWf, Y0, zF, zG, Y1 int64
	var pp, aWg, Y2, zH, aWh, Y3, b3, bs, jV, jW, Y4, pq, b4, bB, hl, zI int64
	var Y5, aWi, aWj, fR, zJ, zK, zL, zM, Y6, dr, zN, Y7, Y8, Y9, Za, jX int64
	var aWk, Zb, aWl, Zc, Zd, pr, aWm, aWn, aWo, aWp, cO, cP, aWq, aWr, aWs, aWt int64
	var aWu, aWv, aWw, Ze, aWx, Zf, aWy, aWz, Zg, aWA, aWB, Zh, aWC, Zi, Zj, aWD int64
	var aWE, aWF, aWG, aWH, aWI, aWJ, Zk, aWK, Zl, aWL, aWM, Zm, aWN, aWO, Zn, aWP int64
	var Zo, Zp, Zq, ps, aWQ, aWR, Zr, aWS, aWT, Zs, aWU, aWV, aWW, aWX, aWY, aWZ int64
	var aW0, Zt, aW1, Zu, aW2, aW3, Zv, aW4, aW5, Zw, aW6, Zx, Zy, eC, eD, aU int64
	var ds, eE, aW7, aW8, aW9, Zz, aXa, aXb, ZA, aXc, zO, fS, ZB, aXd, aXe, ZC int64
	var aXf, aXg, zP, fT, ZD, aXh, aXi, zQ, hm, ZE, aXj, aXk, aB, aC, jY, aXl int64
	var T, U, aL, aM, ad, ae, ZF, zR, eF, aXm, aXn, jZ int64
	var aXo, zS, zT, zU, aXp, aXq, pt, aXr, aXs, zV, aXt, aXu, zW, aXv, aXw, zX float64
	var aXx, aXy, zY, zZ, aXz, aXA, z0, aXB, aXC, ZG, z1, z2, z3, z4, z5, hn float64
	var z6, fU, ZH, z7, aXD, aXE, eG, aXF, aXG, fV, z8, z9, ho, ZI float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = abM, acC, adu, adB, adC, adL, ad9, aee, agu, agz, aiL, aje, ajI, aj3, alP, aoG
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ao6, ap2, ap9, aqd, aqf, aqm, aqr, aqA, aq6, arS, ar2, aul, auo, auw, auZ, avv
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = avx, avz, avF, avL, avN, avV, avX, awd, awf, aws, aww, aBB, aBD, aBQ, aCe, aCC
	_, _, _, _, _, _, _, _, _, _ = aCY, aC0, aH3, aH5, aIY, aN5, aN7, aR2, aR4, aTk
	eH = 0
	zc = 0
	ZJ = m.G0
	cQ = ZJ - 752
	m.G0 = cQ
	ZK = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fW = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	cm = *(*int32)(unsafe.Add(a, uint32(l0)))
	ZL = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+84)))
	j0 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if j0 == eH {
		goto A
	}
	hp = *(*int32)(unsafe.Add(a, uint32(cm)+20))
	if hp <= 0 {
		goto A
	}
	pu = *(*int32)(unsafe.Add(a, uint32(cm)+16))
	if j0&1 == 0 {
		goto bO
	}
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+4))
	if pv == 0 {
		goto bO
	}
	ZM = *(*int32)(unsafe.Add(a, uint32(pv)+4))
	ZN = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(ZM)+4)) = ZN
bO:
	if uint32(hp) < 3 {
		goto A
	}
	Aa = 2
	if hp != 3 {
		goto fh
	}
	py = Aa
fi:
	if int32(uint32(j0)>>(uint(py)%32))&1 == 0 {
		goto A
	}
	pz = *(*int32)(unsafe.Add(a, uint32(pu+py<<4)+4))
	if pz == 0 {
		goto A
	}
	ZS = *(*int32)(unsafe.Add(a, uint32(pz)+4))
	ZT = *(*int32)(unsafe.Add(a, uint32(pz)))
	*(*int32)(unsafe.Add(a, uint32(ZS)+4)) = ZT
A:
	ZU = *(*int32)(unsafe.Add(a, uint32(cm)+372))
	if ZU != 0 {
		goto fj
	}
	pb = -1
fk:
	ZX = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ZX == 7 {
		goto fl
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 0
	j3 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = j3
	*(*int32)(unsafe.Add(a, uint32(cm)+456)) = j3
	ZY = *(*int32)(unsafe.Add(a, uint32(cm)+296))
	if ZY != 0 {
		goto fm
	}
	ZZ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	e = l0
	b = fW + ZZ*20
	c = cQ
	d = cm
	x = eH
	k = eH
	j = ZK
	f = fW
	l = ZL
	w = eH
	n = l0 + 124
	i = pb
	h = j3
	v = eH
	o = cQ + 672
	WK = zc
	p = cQ + 572
	q = l0 + 164
	r = l0 + 228
	s = cQ + 712
	t = cQ + 564
	u = cQ + 568
fn:
	g = WK + 1
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch a1 {
	case 0:
		goto fo
	case 1:
		goto fp
	case 2:
		goto fq
	case 3:
		goto fr
	case 4:
		goto fs
	case 5:
		goto ft
	case 6:
		goto fu
	case 7:
		goto fv
	case 8, 186:
		goto fw
	case 9:
		ew = x
		ex = k
		goto o
	case 10:
		goto fx
	case 11:
		goto fy
	case 12:
		goto fz
	case 13:
		goto fA
	case 14:
		goto fB
	case 15:
		goto fC
	case 16:
		goto fD
	case 17:
		goto fE
	case 18:
		goto fF
	case 19:
		goto fG
	case 20:
		goto fH
	case 21, 22, 23, 24:
		goto fI
	case 25:
		goto fJ
	case 26:
		goto fK
	case 27, 28, 29:
		goto bP
	case 30:
		goto fL
	case 31:
		goto fM
	case 32, 139:
		goto fN
	case 33:
		goto fO
	case 34, 35:
		goto fP
	case 36:
		goto bQ
	case 37:
		goto fQ
	case 38:
		goto fR
	case 39:
		goto fS
	case 40:
		goto fT
	case 41, 42, 45, 46:
		goto fU
	case 43, 44:
		goto fV
	case 47:
		goto fW
	case 48:
		goto fX
	case 49:
		goto fY
	case 50:
		goto fZ
	case 51:
		goto f0
	case 52:
		goto f1
	case 53, 54, 55, 56, 57, 58:
		goto f2
	case 59:
		goto f3
	case 60:
		goto f4
	case 61:
		goto f5
	case 62:
		goto f6
	case 63:
		goto f7
	case 64:
		goto f8
	case 65:
		goto f9
	case 66:
		goto ga
	case 67, 68:
		goto gb
	case 69:
		goto gc
	case 70:
		goto gd
	case 71:
		goto ge
	case 72:
		goto bR
	case 73:
		goto gf
	case 74:
		goto gg
	case 75:
		j8 = k
		goto bS
	case 76, 77:
		goto gh
	case 78:
		goto gi
	case 79:
		goto gj
	case 80:
		goto gk
	case 81:
		goto gl
	case 82:
		goto gm
	case 83:
		goto gn
	case 84:
		goto gp
	case 85:
		goto gq
	case 86:
		goto gr
	case 87:
		goto gs
	case 88:
		goto gt
	case 89:
		goto gu
	case 90:
		goto gv
	default:
		y = e
		z = b
		A = c
		B = d
		C = x
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
	case 92:
		goto gw
	case 93:
		goto gx
	case 94:
		goto gy
	case 96:
		goto gz
	case 97:
		goto gA
	case 98:
		goto gB
	case 99:
		goto gC
	case 100:
		goto gD
	case 101:
		goto gE
	case 102:
		goto gF
	case 103, 104, 105, 106:
		goto gG
	case 107, 108, 109, 110, 111:
		goto gH
	case 112:
		goto gI
	case 113:
		goto gJ
	case 114, 116:
		goto aB
	case 115:
		goto gK
	case 117:
		goto gL
	case 118:
		goto gM
	case 119, 120:
		goto gN
	case 121:
		goto gO
	case 122:
		goto gP
	case 123:
		goto gQ
	case 124:
		goto gR
	case 126:
		goto gS
	case 127:
		goto gT
	case 128:
		goto gU
	case 129:
		goto gV
	case 130:
		goto gW
	case 131:
		goto gX
	case 132:
		goto gY
	case 133:
		goto gZ
	case 134:
		goto g0
	case 135:
		goto g1
	case 136:
		goto g2
	case 137:
		goto g3
	case 138:
		goto g4
	case 140:
		goto g5
	case 141:
		goto g6
	case 142:
		goto g7
	case 143, 144:
		goto g8
	case 145:
		goto g9
	case 146:
		goto ha
	case 147:
		goto hb
	case 148:
		goto hc
	case 149:
		goto hd
	case 150:
		goto he
	case 151:
		goto hf
	case 152:
		goto hg
	case 153:
		goto hh
	case 154:
		goto hi
	case 155:
		goto hj
	case 156:
		goto hk
	case 157:
		goto hl
	case 158:
		goto hm
	case 159:
		goto hn
	case 160:
		goto ho
	case 161:
		goto hp
	case 162:
		goto hq
	case 163, 164:
		goto hr
	case 165:
		goto hs
	case 166, 167:
		goto ht
	case 168:
		goto hu
	case 169:
		goto hv
	case 170:
		goto hw
	case 171:
		goto hx
	case 172:
		goto hy
	case 173:
		goto hz
	case 174:
		goto hA
	case 175:
		goto hB
	case 176:
		goto hC
	case 177:
		goto hD
	case 178:
		goto hE
	case 179:
		goto hF
	case 180:
		goto hG
	case 181:
		goto hH
	case 182:
		goto hI
	case 183:
		goto hJ
	case 184:
		goto hK
	case 185:
		goto hL
	}
b:
	e = y
	b = z + 20
	c = A
	d = B
	x = C
	k = D
	j = E
	f = F
	l = G
	w = H
	n = I
	i = T
	h = J
	v = K
	o = L
	WK = U
	p = N
	q = O
	r = P
	s = Q
	t = R
	u = S
	goto fn
fh:
	j1 = pu + 52
	j2 = Aa
hM:
	Ab = int32(uint32(j0) >> (uint(j2) % 32))
	if Ab&1 == 0 {
		goto bT
	}
	pw = *(*int32)(unsafe.Add(a, uint32(j1-16)))
	if pw == 0 {
		goto bT
	}
	ZO = *(*int32)(unsafe.Add(a, uint32(pw)+4))
	ZP = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(ZO)+4)) = ZP
bT:
	if Ab&2 == 0 {
		goto bU
	}
	px = *(*int32)(unsafe.Add(a, uint32(j1)))
	if px == 0 {
		goto bU
	}
	ZQ = *(*int32)(unsafe.Add(a, uint32(px)+4))
	ZR = *(*int32)(unsafe.Add(a, uint32(px)))
	*(*int32)(unsafe.Add(a, uint32(ZQ)+4)) = ZR
bU:
	Ac = 2
	Ad = j2 + Ac
	if j2-Ac != hp&2147483646-4 {
		j1 = j1 + 32
		j2 = Ad
		goto hM
	}
	if hp&1 == 0 {
		goto A
	}
	py = Ad
	goto fi
fj:
	Ae = *(*int32)(unsafe.Add(a, uint32(cm)+380))
	ZV = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	ZW = base.I32_rem_u_s(ZV, Ae)
	pb = base.I64_extend_i32_u(Ae - ZW)
	goto fk
bV:
	y5 = Wl
	y6 = Wh
	y7 = Wi
	eF = ZF
	hi = Wk
bW:
	if y5 == 0 {
		goto hN
	}
	if uint64(zR) < uint64(eF) {
		goto bX
	}
	WJ = *(*int32)(unsafe.Add(a, uint32(aQ)+372))
	if WJ == 0 {
		goto bX
	}
	aXn = int64(*(*uint32)(unsafe.Add(a, uint32(aQ)+380)))
	aTE = *(*int32)(unsafe.Add(a, uint32(aQ)+376))
	aTF = m.T0[WJ].(func(*base.Module, int32) int32)(m, aTE)
	a = m.M
	aTG = m.ExcPending
	if aTG != 0 {
		goto a
	}
	if aTF != 0 {
		goto hO
	}
	jP = y7
	jZ = eF + aXn
	jQ = hi
ad:
	y5 = 1
	y7 = jP
	eF = jZ
	hi = jQ
	goto bW
c:
	dp = V
	Wg = W
	ey = X
	aQ = Y
	Wh = Z
	Wi = aa
	Wj = ab
	ZF = ad
	Wk = ac
	zR = ae
	Wl = 0
	goto bV
e:
	aS3 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+87)))
	if aS3 != 0 {
		goto ae
	}
	aS4 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+88)))
	if aS4 != 0 {
		goto ae
	}
	aS5 = 1
	*(*uint8)(unsafe.Add(a, uint32(aD)+87)) = uint8(aS5)
	aS6 = *(*int32)(unsafe.Add(a, uint32(aD)+200))
	if 0 < aS6 {
		goto hP
	}
hQ:
	Wb = 0
	*(*uint16)(unsafe.Add(a, uint32(aD)+308)) = uint16(Wb)
	aS7 = *(*int32)(unsafe.Add(a, uint32(aD)+304))
	*(*int32)(unsafe.Add(a, uint32(aD)+304)) = aS7 + 1
	Wc = *(*int32)(unsafe.Add(a, uint32(aD)+268))
	if Wc == Wb {
		goto ae
	}
	Fn19984(m, Wc, 8397351, 0)
	a = m.M
	aS8 = m.ExcPending
	if aS8 != 0 {
		goto a
	}
	Wd = *(*int32)(unsafe.Add(a, uint32(aD)+268))
	*(*int32)(unsafe.Add(a, uint32(Wd)+12)) = 7
	We = *(*int32)(unsafe.Add(a, uint32(Wd)+168))
	if We == 0 {
		goto ae
	}
	jN = We
hR:
	*(*int32)(unsafe.Add(a, uint32(jN)+12)) = 7
	aS9 = *(*int32)(unsafe.Add(a, uint32(jN)+40))
	*(*int32)(unsafe.Add(a, uint32(jN)+40)) = aS9 + 1
	Wf = *(*int32)(unsafe.Add(a, uint32(jN)+168))
	if Wf != 0 {
		jN = Wf
		goto hR
	}
ae:
	Fn19986(m, aF, 8397351, 0)
	a = m.M
	aTa = m.ExcPending
	if aTa != 0 {
		goto a
	}
	V = aF
	W = aG
	X = aH
	Y = aD
	Z = 7
	aa = aI
	ab = aJ
	ad = aL
	ac = aK
	ae = aM
	goto c
fl:
	aF = l0
	aG = fW
	aH = cQ
	aD = cm
	aI = eH
	aJ = fW
	aL = pb
	aK = 0
	aM = zc
	goto e
fm:
	V = l0
	W = fW
	X = cQ
	Y = cm
	Z = 9
	aa = eH
	ab = fW
	ad = pb
	ac = j3
	ae = zc
	goto c
g:
	aSZ = *(*int32)(unsafe.Add(a, uint32(d)+296))
	if aSZ != 0 {
		goto hS
	}
	jY = i
hT:
	if uint64(g) < uint64(jY) {
		y = e
		z = bL
		A = c
		B = d
		C = cj
		D = bM
		E = ck
		F = bN
		G = l
		H = w
		I = n
		T = jY
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	Wa = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if Wa == 0 {
		y = e
		z = bL
		A = c
		B = d
		C = cj
		D = bM
		E = ck
		F = bN
		G = l
		H = w
		I = n
		T = jY
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	aXl = int64(*(*uint32)(unsafe.Add(a, uint32(d)+380)))
	aS0 = *(*int32)(unsafe.Add(a, uint32(d)+376))
	aS1 = m.T0[Wa].(func(*base.Module, int32) int32)(m, aS0)
	a = m.M
	aS2 = m.ExcPending
	if aS2 != 0 {
		goto a
	}
	if aS1 == 0 {
		jY = jY + aXl
		goto hT
	}
	V = e
	W = bL
	X = c
	Y = d
	Z = 9
	aa = bM
	ab = bN
	ad = -1
	ac = h
	ae = g
	goto c
o:
	aSY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	V9 = 20
	bL = f + aSY*V9 - V9
	cj = ew
	bM = ex
	ck = j
	bN = f
	goto g
d:
	aSX = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	V8 = 20
	y = ai
	z = ah + aSX*V8 - V8
	A = ak
	B = al
	C = am
	D = an
	E = ao
	F = ah
	G = ap
	H = aq
	I = ar
	T = aB
	J = as
	K = at
	L = au
	U = aC
	N = av
	O = aw
	P = ax
	Q = ay
	R = az
	S = aA
	goto b
aC:
	aXk = *(*int64)(unsafe.Add(a, uint32(c)+560))
	*(*int64)(unsafe.Add(a, uint32(cS))) = aXk
	aSV = int32(*(*uint16)(unsafe.Add(a, uint32(cS)+16)))
	aSW = aSV&62016 | 4
	*(*uint16)(unsafe.Add(a, uint32(cS)+16)) = uint16(aSW)
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
B:
	aSS = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+17)))
	if aSS&144 != 0 {
		goto hU
	}
	aSU = 1
	*(*uint16)(unsafe.Add(a, uint32(cS)+16)) = uint16(aSU)
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
C:
	y1 = int32(*(*uint16)(unsafe.Add(a, uint32(bP)+16)))
	if y1&8 != 0 {
		goto hV
	}
	if y1&36 != 0 {
		goto hW
	}
	if y1&18 == 0 {
		eG = float64(0)
		goto aD
	}
	aXE = Fn19936(m, bP)
	a = m.M
	aSL = m.ExcPending
	if aSL != 0 {
		goto a
	}
	eG = aXE
aD:
	y2 = int32(*(*uint16)(unsafe.Add(a, uint32(bE)+16)))
	if y2&8 != 0 {
		goto hX
	}
	if y2&36 != 0 {
		goto hY
	}
	if y2&18 == 0 {
		fV = float64(0)
		goto aE
	}
	aXG = Fn19936(m, bE)
	a = m.M
	aSM = m.ExcPending
	if aSM != 0 {
		goto a
	}
	fV = aXG
aE:
	aSN = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch aSN - 107 {
	case 0:
		goto hZ
	case 1:
		goto h0
	case 2:
		goto h1
	case 3:
		goto h2
	default:
	}
	ZC = 0
	y3 = int32(*(*uint16)(unsafe.Add(a, uint32(bP)+16)))
	if y3&36 != 0 {
		goto h3
	}
	if y3&8 != 0 {
		goto h4
	}
	if y3&18 == 0 {
		zP = ZC
		goto bY
	}
	aSO = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	if aSO == 0 {
		zP = ZC
		goto bY
	}
	aXg = Fn19935(m, bP)
	a = m.M
	zP = aXg
bY:
	fT = zP
af:
	ZD = 0
	y4 = int32(*(*uint16)(unsafe.Add(a, uint32(bE)+16)))
	if y4&36 != 0 {
		goto h5
	}
	if y4&8 != 0 {
		goto h6
	}
	if y4&18 == 0 {
		zQ = ZD
		goto bZ
	}
	aSP = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	if aSP == 0 {
		zQ = ZD
		goto bZ
	}
	aXi = Fn19935(m, bE)
	a = m.M
	zQ = aXi
bZ:
	hm = zQ
ag:
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = hm
	if fT == 0 {
		goto B
	}
	if fT == -1 {
		goto h7
	}
	ZE = fT
h8:
	aXj = base.I64_rem_s(hm, ZE)
	ZI = base.F64_convert_i64_s(aXj)
h9:
	*(*float64)(unsafe.Add(a, uint32(cS))) = ZI
	aSQ = int32(*(*uint16)(unsafe.Add(a, uint32(cS)+16)))
	aSR = aSQ&62016 | 8
	*(*uint16)(unsafe.Add(a, uint32(cS)+16)) = uint16(aSR)
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
b0:
	aU = *(*int64)(unsafe.Add(a, uint32(bP)))
	ds = *(*int64)(unsafe.Add(a, uint32(bE)))
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = ds
	switch V4&255 - 107 {
	case 0:
		goto ia
	case 1:
		goto ib
	case 2:
		goto ic
	case 3:
		goto id
	default:
	}
	if aU == 0 {
		goto B
	}
	if aU == -1 {
		goto ie
	}
	ZA = aU
ig:
	aXc = base.I64_rem_s(ds, ZA)
	zO = aXc
b1:
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = zO
	goto aC
R:
	V1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 0 < V1 {
		goto ih
	}
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 99871
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 8646157
	V3 = 11
	Fn19918(m, V3, 9006668, c+112)
	a = m.M
	aSK = m.ExcPending
	if aSK != 0 {
		goto a
	}
	V = e
	W = b
	X = c
	Y = d
	Z = V3
	aa = hh
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
p:
	Fn19986(m, do, 8766842, 0)
	a = m.M
	aSJ = m.ExcPending
	if aSJ != 0 {
		goto a
	}
	V = do
	W = eq
	X = er
	Y = es
	Z = 18
	aa = et
	ab = eu
	ad = eC
	ac = ev
	ae = eD
	goto c
b2:
	aQW = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	af = hg + aQW*40
	aQX = int32(*(*uint8)(unsafe.Add(a, uint32(af)+17)))
	if aQX&144 != 0 {
		goto ii
	}
ij:
	aQZ = *(*int32)(unsafe.Add(a, uint32(ag)+76))
	yQ = Vv + cU<<2
	aQ0 = *(*int32)(unsafe.Add(a, uint32(yQ)+4))
	if uint32(aQ0) <= uint32(aQZ) {
		goto ik
	}
	*(*uint8)(unsafe.Add(a, uint32(af)+18)) = uint8(fE)
	aRs = int32(*(*uint16)(unsafe.Add(a, uint32(b1)+2)))
	yT = aRs & 192
	if yT != 0 {
		goto il
	}
im:
	if 127 < uint32(aP) {
		goto b3
	}
in:
	aRt = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[18]))))
	if aRt != 0 {
		goto b3
	}
aF:
	aRu = 23764544
	switch aP {
	case 0, 11:
		goto io
	case 1:
		goto ip
	case 2:
		goto iq
	case 3:
		goto ir
	case 4:
		goto is
	case 5:
		goto it
	case 6, 7:
		goto iu
	case 8, 9:
		goto iv
	case 10:
		goto iw
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aRu
	yV = 1
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = int32(uint32(aP-12) >> (uint(yV) % 32))
	aRK = int32(*(*uint16)(unsafe.Add(a, uint32(aP&yV<<(uint(yV)%32))+uint32(_consts[19]))))
	*(*uint16)(unsafe.Add(a, uint32(af)+16)) = uint16(aRK)
k:
	y = ch
	z = b1
	A = cL
	B = ci
	C = jB
	D = hf
	E = hg
	F = cM
	G = fE
	H = jC
	I = jD
	T = cO
	J = cN
	K = fF
	L = jE
	U = cP
	N = jF
	O = jG
	P = jH
	Q = jI
	R = jJ
	S = jK
	goto b
ah:
	if uint32(cU) < uint32(o2&65535) {
		ch = e
		Vv = o0
		b1 = b
		cL = c
		aP = o1
		ci = d
		jB = eo
		hf = ep
		hg = j
		cM = f
		fE = l
		jC = w
		jD = n
		cO = i
		cN = h
		fF = v
		jE = o
		cP = g
		jF = p
		jG = q
		jH = r
		jI = s
		jJ = t
		jK = u
		goto b2
	}
	aQL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cK = j + aQL*40
	aQM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aQM == 245 {
		goto ix
	}
	aQT = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+17)))
	if aQT&144 != 0 {
		goto iy
	}
	aQV = 1
	*(*uint16)(unsafe.Add(a, uint32(cK)+16)) = uint16(aQV)
	y = e
	z = b
	A = c
	B = d
	C = eo
	D = ep
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
aG:
	*(*uint16)(unsafe.Add(a, uint32(ag)+54)) = uint16(jz)
	*(*int32)(unsafe.Add(a, uint32(ag)+44)) = yP - jx
	aQG = *(*int32)(unsafe.Add(a, uint32(ag)+68))
	if aQG != 0 {
		o0 = el
		o1 = oZ
		eo = em
		o2 = jz
		ep = en
		goto ah
	}
	aQH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+577)))
	if aQH&144 == 0 {
		goto iz
	}
iA:
	Fn20049(m, c+560)
	a = m.M
	aQJ = m.ExcPending
	if aQJ != 0 {
		goto a
	}
	aQK = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+54)))
	o0 = el
	o1 = oZ
	eo = em
	o2 = aQK
	ep = en
	goto ah
iB:
	aQF = *(*int32)(unsafe.Add(a, uint32(ag+cU<<2)+84))
	ch = e
	Vv = ek
	b1 = b
	cL = c
	aP = aQF
	ci = d
	jB = oQ
	hf = jw
	hg = j
	cM = f
	fE = l
	jC = w
	jD = n
	cO = i
	cN = h
	fF = v
	jE = o
	cP = g
	jF = p
	jG = q
	jH = r
	jI = s
	jJ = t
	jK = u
	goto b2
iC:
	aQE = 1
	*(*uint16)(unsafe.Add(a, uint32(yr)+16)) = uint16(aQE)
	y = e
	z = b
	A = c
	B = d
	C = oL
	D = oM
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
aH:
	oV = yD + jx
	U5 = yE & 65535
	U6 = U5 << 2
	aWk = int64(*(*uint32)(unsafe.Add(a, uint32(el+U6))))
	bc = yC + jx
	oW = U6
	Zb = aWk
	yF = U5
iD:
	yG = oW + (ag + 84)
	U7 = int32(*(*int8)(unsafe.Add(a, uint32(bc))))
	yH = U7 & 255
	*(*int32)(unsafe.Add(a, uint32(yG))) = yH
	if 0 <= U7 {
		goto iE
	}
	U8 = int32(*(*int8)(unsafe.Add(a, uint32(bc)+1)))
	U9 = U8 & 255
	if 0 <= U8 {
		goto iF
	}
	Va = int32(*(*int8)(unsafe.Add(a, uint32(bc)+2)))
	if 0 <= Va {
		goto iG
	}
	dl = c + 664
	yI = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	Vb = base.I32_extend8_s(yI)
	if 0 <= Vb {
		goto iH
	}
	yJ = int32(*(*int8)(unsafe.Add(a, uint32(bc)+1)))
	if 0 <= yJ {
		goto iI
	}
	Vc = yJ & 255
	Vd = int32(*(*int8)(unsafe.Add(a, uint32(bc)+2)))
	jy = (Vd&127 | yI<<14) & 2080895
	if 0 <= Vd {
		goto iJ
	}
	Ve = int32(*(*int8)(unsafe.Add(a, uint32(bc)+3)))
	oX = (Ve&127 | Vc<<14) & 2080895
	if 0 <= Ve {
		goto iK
	}
	Vf = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+4)))
	yK = Vf | jy<<14
	Vg = base.I32_extend8_s(Vf)
	if 0 <= Vg {
		goto iL
	}
	Vh = int32(*(*int8)(unsafe.Add(a, uint32(bc)+5)))
	yL = Vh&255 | oX<<14
	oY = oX | jy<<7
	if 0 <= Vh {
		goto iM
	}
	Vi = int32(*(*int8)(unsafe.Add(a, uint32(bc)+6)))
	Vj = Vi&255 | yK<<14
	if 0 <= Vi {
		goto iN
	}
	Vl = int32(*(*int8)(unsafe.Add(a, uint32(bc)+7)))
	Vm = Vl&255 | yL<<14
	Vn = Vj & 2080895
	if 0 <= Vl {
		goto iO
	}
	aQx = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+8)))
	Vo = 15
	*(*int64)(unsafe.Add(a, uint32(dl))) = base.I64_extend_i32_u(Vm<<8&532709120|(aQx|Vn<<(uint(Vo)%32))) | base.I64_extend_i32_u(int32(uint32(Vg)>>3)&Vo|oY<<4)<<32
	cJ = 9
q:
	Zc = *(*int64)(unsafe.Add(a, uint32(c)+664))
	if 4294967296 <= uint64(Zc) {
		goto iP
	}
	fC = base.I32_wrap_i64(Zc)
	yM = cJ
b4:
	*(*int32)(unsafe.Add(a, uint32(yG))) = fC
	Vp = bc + yM
	if 128 <= uint32(fC) {
		yN = fC
		Vr = Vp
		goto b5
	}
	aQy = int32(*(*uint8)(unsafe.Add(a, uint32(fC)+uint32(_consts[18]))))
	Vs = Vp
	Vt = fC
	Vu = aQy
iQ:
	fD = Vs
	oZ = Vt
	Zd = base.I64_extend_i32_u(Vu)
iR:
	pr = Zd + Zb
	*(*uint32)(unsafe.Add(a, uint32(oW+el+4))) = uint32(pr)
	yO = yF + 1
	if uint32(yF) < uint32(cU) {
		goto iS
	}
iT:
	if uint32(oV) <= uint32(fD) {
		goto iU
	}
	aWn = int64(*(*uint32)(unsafe.Add(a, uint32(ag)+72)))
	if uint64(pr) <= uint64(aWn) {
		yP = fD
		jz = yO
		goto aG
	}
b6:
	aQz = *(*int32)(unsafe.Add(a, uint32(el)))
	if aQz == 0 {
		goto iV
	}
	aQA = *(*int32)(unsafe.Add(a, uint32(ag)+68))
	if aQA != 0 {
		jM = em
		hh = en
		goto R
	}
	aQB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+577)))
	if aQB&144 == 0 {
		goto iW
	}
iX:
	Fn20049(m, c+560)
	a = m.M
	aQD = m.ExcPending
	if aQD != 0 {
		goto a
	}
	jM = em
	hh = en
	goto R
b7:
	if uint32(cU) < uint32(oR&65535) {
		goto iB
	}
	UX = *(*int32)(unsafe.Add(a, uint32(ag)+44))
	UY = *(*int32)(unsafe.Add(a, uint32(ek)))
	if uint32(UY) <= uint32(UX) {
		o0 = ek
		o1 = 0
		eo = oQ
		o2 = oR
		ep = jw
		goto ah
	}
	UZ = *(*int32)(unsafe.Add(a, uint32(ag)+68))
	if UZ != 0 {
		yC = UX
		yD = UY
		el = ek
		em = oQ
		yE = oR
		en = jw
		jx = UZ
		goto aH
	}
	jX = 0
	*(*int64)(unsafe.Add(a, uint32(c)+592)) = jX
	*(*int64)(unsafe.Add(a, uint32(c)+584)) = jX
	*(*int64)(unsafe.Add(a, uint32(c)+576)) = jX
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = jX
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = jX
	yA = *(*int32)(unsafe.Add(a, uint32(ek)))
	oS = c + 560
	oT = *(*int32)(unsafe.Add(a, uint32(ag)+36))
	U0 = *(*int32)(unsafe.Add(a, uint32(oT)+40))
	*(*int32)(unsafe.Add(a, uint32(oS)+8)) = U0
	aQm = *(*int32)(unsafe.Add(a, uint32(oT)+116))
	aQn = *(*int32)(unsafe.Add(a, uint32(aQm)+60))
	yB = aQn - U0
	U1 = 0
	if U1 < yB {
		goto iY
	}
	U2 = U1
iZ:
	U3 = int32(*(*uint16)(unsafe.Add(a, uint32(oT)+48)))
	if yB < U3 {
		goto i0
	}
	U4 = U3
i1:
	if uint32(yA) <= uint32(U4) {
		goto i2
	}
	aQp = Fn20080(m, oT, 0, yA, oS)
	a = m.M
	aQq = m.ExcPending
	if aQq != 0 {
		goto a
	}
	oU = aQp
i3:
	if oU != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = oU
		aa = jw
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	aQr = *(*int32)(unsafe.Add(a, uint32(ek)))
	aQs = *(*int32)(unsafe.Add(a, uint32(ag)+44))
	aQt = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+54)))
	aQu = *(*int32)(unsafe.Add(a, uint32(c)+568))
	yC = aQs
	yD = aQr
	el = ek
	em = oU
	yE = aQt
	en = 0
	jx = aQu
	goto aH
b8:
	*(*int32)(unsafe.Add(a, uint32(ag)+68)) = bl
	aQe = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = aQe
	UB = int32(*(*int8)(unsafe.Add(a, uint32(bl))))
	*(*int32)(unsafe.Add(a, uint32(fB))) = UB & 255
	if UB < 0 {
		goto i4
	}
	yy = 1
i5:
	*(*int32)(unsafe.Add(a, uint32(ag)+44)) = yy
	yz = 0
	*(*uint16)(unsafe.Add(a, uint32(ag)+54)) = uint16(yz)
	UU = *(*int32)(unsafe.Add(a, uint32(fB)))
	aQj = *(*int32)(unsafe.Add(a, uint32(ag)+76))
	if uint32(aQj) < uint32(UU) {
		goto i6
	}
	aQl = *(*int32)(unsafe.Add(a, uint32(ag)+68))
	yC = yy
	yD = UU
	el = fB
	em = jt
	yE = yz
	en = ju
	jx = aQl
	goto aH
b9:
	aP9 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if aP9 != 3 {
		goto ca
	}
	Uy = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	if Uy <= 0 {
		goto ca
	}
	Uz = j + Uy*40
	UA = *(*int32)(unsafe.Add(a, uint32(Uz)+12))
	*(*int32)(unsafe.Add(a, uint32(ag)+72)) = UA
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = UA
	aQa = *(*int32)(unsafe.Add(a, uint32(Uz)+8))
	fB = Ux
	bl = aQa
	jt = oL
	ju = oM
	goto b8
gA:
	aPX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aPY = *(*int32)(unsafe.Add(a, uint32(yp)+4))
	js = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 2 <= js {
		goto i7
	}
	Ui = 0
	Uj = int32(*(*int16)(unsafe.Add(a, uint32(yp)+34)))
	if Uj <= Ui {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	Uk = Ui
	Ul = Uj
i8:
	Um = 2
	if js <= Um {
		goto i9
	}
	Un = js
ja:
	he = aPY + Un*12 - 24
	di = j + aPX*40
	Uo = Uk
jb:
	Up = int32(*(*uint16)(unsafe.Add(a, uint32(he+10))))
	if Up&96 == 0 {
		goto aI
	}
	Uq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 1 < Uq {
		goto aI
	}
	if Up&32 != 0 {
		yq = di
		goto cb
	}
	if Uq == 0 {
		goto aI
	}
	yq = di + 40
cb:
	Uw = Uo + 1
	if Uw < Ul {
		he = he + 12
		di = yq
		Uo = Uw
		goto jb
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
gB:
	aPS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Ub = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aPT = int32(*(*uint8)(unsafe.Add(a, uint32(Ub))))
	fA = j + aPS*40
	yo = Ub
	Uc = aPT
jc:
	Fn20312(m, fA, base.I32_extend8_s(Uc), l)
	a = m.M
	aPU = m.ExcPending
	if aPU != 0 {
		goto a
	}
	aPV = int32(*(*uint8)(unsafe.Add(a, uint32(yo))))
	if aPV != 69 {
		goto cc
	}
	Ud = int32(*(*uint16)(unsafe.Add(a, uint32(fA+16))))
	if Ud&4 == 0 {
		goto cc
	}
	Y8 = *(*int64)(unsafe.Add(a, uint32(fA)))
	if uint64(Y8+140737488355328) < 281474976710656 {
		goto jd
	}
	*(*float64)(unsafe.Add(a, uint32(fA))) = base.F64_convert_i64_s(Y8)
	Ue = 65521
	Uf = 8
je:
	aPW = Uf | Ud&Ue
	*(*uint16)(unsafe.Add(a, uint32(fA+16))) = uint16(aPW)
cc:
	Ug = yo + 1
	Uh = int32(*(*uint8)(unsafe.Add(a, uint32(Ug))))
	if Uh != 0 {
		fA = fA + 40
		yo = Ug
		Uc = Uh
		goto jc
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
gC:
	aO2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Tp = 40
	aO3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Tq = aO3 * Tp
	Tr = j + Tq
	Ts = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if x5 != 0 {
		goto jf
	}
jg:
	bz = aO2*Tp + j
	Ty = Ts * 40
	Y3 = 0
	x7 = Tq + Ty
	jl = 0
	b3 = Y3
	Tz = Ts * -40
	bs = Y3
jh:
	bq = x7 + j
	oC = bq - 24
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(oC))))
	if dh&1 != 0 {
		goto ji
	}
	hc = bq - 40
	if dh&36 != 0 {
		goto jj
	}
	if dh&8 != 0 {
		goto jk
	}
	oD = 1
	oE = bq - 28
	jm = *(*int32)(unsafe.Add(a, uint32(oE)))
	TA = int32(uint32(dh)>>(uint(oD)%32))&oD | jm<<(uint(oD)%32) + 12
	if dh&1024 == 0 {
		eg = TA
		oF = jm
		pq = bs
		goto aJ
	}
	x8 = *(*int32)(unsafe.Add(a, uint32(hc)))
	x9 = x8<<1 + TA
	if b3 != 0 {
		goto jl
	}
	eg = x9
	oF = jm
	pq = bs + base.I64_extend_i32_s(x8)
aJ:
	if uint32(eg) < 128 {
		oG = oD
		goto aK
	}
	if uint32(eg) < 16384 {
		goto jm
	}
	if uint32(eg) < 2097152 {
		goto jn
	}
	if uint32(eg) < 268435456 {
		goto jo
	}
	TE = 5
jp:
	oG = TE
aK:
	*(*int32)(unsafe.Add(a, uint32(bq-12))) = eg
	bb = jl + oG
	b4 = b3 + base.I64_extend_i32_u(oF)
	bB = pq
h:
	TF = 40
	TG = Tz + TF
	if TG != 0 {
		x7 = x7 - TF
		jl = bb
		b3 = b4
		Tz = TG
		bs = bB
		goto jh
	}
	if bb <= 126 {
		goto jq
	}
	TH = 1
	if bb == 127 {
		jn = TH
		goto aL
	}
	if uint32(bb) < 16384 {
		jn = 2
		goto aL
	}
	if uint32(bb) < 2097152 {
		jn = 3
		goto aL
	}
	if uint32(bb) < 268435456 {
		goto jr
	}
	TI = 5
js:
	jn = TI
aL:
	jo = bb + jn
	if uint32(jo) < 128 {
		oH = TH
		goto aM
	}
	if uint32(jo) < 16384 {
		goto jt
	}
	if uint32(jo) < 2097152 {
		goto ju
	}
	if uint32(jo) < 268435456 {
		goto jv
	}
	TJ = 5
jw:
	oH = TJ
aM:
	jp = jo + base.B2i32(uint32(jn) < uint32(oH))
jx:
	hl = base.I64_extend_i32_s(jp)
	zI = b4 + hl
	Y5 = zI + bB
	aWi = int64(*(*int32)(unsafe.Add(a, uint32(bz)+24)))
	if Y5 <= aWi {
		goto jy
	}
	aWj = int64(*(*int32)(unsafe.Add(a, uint32(d)+120)))
	if aWj < Y5 {
		do = e
		eq = b
		er = c
		es = d
		et = k
		eu = f
		eC = i
		ev = h
		eD = g
		goto p
	}
	yb = base.I32_wrap_i64(zI)
	aPi = *(*int32)(unsafe.Add(a, uint32(bz)+24))
	if aPi < yb {
		goto jz
	}
	aPl = *(*int32)(unsafe.Add(a, uint32(bz)+32))
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = aPl
	aPm = int32(*(*uint16)(unsafe.Add(a, uint32(bz)+16)))
	aPn = aPm & 45
	*(*uint16)(unsafe.Add(a, uint32(bz)+16)) = uint16(aPn)
	TK = 0
jA:
	if TK != 0 {
		aF = e
		aG = b
		aH = c
		aD = d
		aI = k
		aJ = f
		aL = i
		aK = h
		aM = g
		goto e
	}
	TL = yb
jB:
	aPo = 16
	*(*uint16)(unsafe.Add(a, uint32(bz)+16)) = uint16(aPo)
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = TL
	if bB != 0 {
		goto jC
	}
jD:
	eh = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	if jp <= 127 {
		goto jE
	}
	if uint64(hl) <= 127 {
		goto jF
	}
	if uint64(hl) <= 16383 {
		goto jG
	}
	aPs = Fn20347(m, eh, hl)
	a = m.M
	yc = aPs
cd:
	TN = yc + eh
jH:
	cI = Tr
	a5 = TN
	bk = jp + eh
	TO = Ty
jI:
	cg = *(*int32)(unsafe.Add(a, uint32(cI+28)))
	if uint32(cg) <= 7 {
		goto jJ
	}
	if uint32(cg) <= 127 {
		goto jK
	}
	if uint32(cg) <= 16383 {
		goto jL
	}
	dr = base.I64_extend_i32_u(cg)
	if uint64(dr) <= 72057594037927935 {
		goto jM
	}
	*(*uint8)(unsafe.Add(a, uint32(a5)+8)) = uint8(dr)
	ym = base.I32_wrap_i64(dr)
	ei = 128
	aPI = int32(uint32(ym)>>8) | ei
	*(*uint8)(unsafe.Add(a, uint32(a5)+7)) = uint8(aPI)
	aPJ = int32(uint32(ym)>>15) | ei
	*(*uint8)(unsafe.Add(a, uint32(a5)+6)) = uint8(aPJ)
	aPK = int32(uint32(ym)>>22) | ei
	*(*uint8)(unsafe.Add(a, uint32(a5)+5)) = uint8(aPK)
	aPL = base.I32_wrap_i64(int64(uint64(dr)>>29)) | ei
	*(*uint8)(unsafe.Add(a, uint32(a5)+4)) = uint8(aPL)
	aPM = base.I32_wrap_i64(int64(uint64(dr)>>36)) | ei
	*(*uint8)(unsafe.Add(a, uint32(a5)+3)) = uint8(aPM)
	aPN = base.I32_wrap_i64(int64(uint64(dr)>>43)) | ei
	*(*uint8)(unsafe.Add(a, uint32(a5)+2)) = uint8(aPN)
	aPO = base.I32_wrap_i64(int64(uint64(dr)>>50)) | ei
	*(*uint8)(unsafe.Add(a, uint32(a5)+1)) = uint8(aPO)
	aPP = base.I32_wrap_i64(int64(uint64(dr)>>57)) | ei
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(aPP)
	T6 = 9
jN:
	T7 = T6
jO:
	T8 = T7 + a5
	yn = *(*int32)(unsafe.Add(a, uint32(cI+12)))
	if yn == 0 {
		fy = T8
		fz = bk
		goto D
	}
	if yn != 0 {
		goto jP
	}
jQ:
	aPR = *(*int32)(unsafe.Add(a, uint32(cI+12)))
	fy = T8
	fz = bk + aPR
D:
	T9 = 40
	Ua = TO - T9
	if Ua != 0 {
		cI = cI + T9
		a5 = fy
		bk = fz
		TO = Ua
		goto jI
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
gD:
	aOh = *(*int32)(unsafe.Add(a, uint32(e)+96))
	aOi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aOj = *(*int32)(unsafe.Add(a, uint32(aOh+aOi<<2)))
	ba = *(*int32)(unsafe.Add(a, uint32(aOj)+36))
	aOk = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aOk != 0 {
		goto jR
	}
	Y1 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = Y1
	S7 = 0
	S8 = c + 560
	S9 = Fn20339(m, ba)
	a = m.M
	aOs = m.ExcPending
	if aOs != 0 {
		goto a
	}
	switch S9 {
	case 0:
		goto jS
	default:
		Tm = S9
	case 16:
		goto jT
	}
jU:
	hb = Tm
aN:
	if hb != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = hb
		aa = S7
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	Tn = hb
	To = S7
jV:
	aOX = *(*int32)(unsafe.Add(a, uint32(e)+88))
	aOY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	oA = aOX + aOY*40
	aOZ = int32(*(*uint8)(unsafe.Add(a, uint32(oA)+17)))
	if aOZ&144 != 0 {
		goto jW
	}
	aO1 = 4
	*(*uint16)(unsafe.Add(a, uint32(oA)+16)) = uint16(aO1)
jX:
	aWh = *(*int64)(unsafe.Add(a, uint32(c)+560))
	*(*int64)(unsafe.Add(a, uint32(oA))) = aWh
	bL = b
	cj = Tn
	bM = To
	ck = j
	bN = f
	goto g
i:
	dp = e
	Wg = b
	ey = c
	aQ = d
	Wh = cG
	Wi = cH
	Wj = f
	ZF = i
	Wk = h
	zR = g
	Wl = 1
	goto bV
fo:
	jg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ee == 0 {
		goto jY
	}
	SC = *(*int32)(unsafe.Add(a, uint32(d)+492))
	if SC != 0 {
		goto jZ
	}
j0:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = jg
	Fn19986(m, e, 8570239, c+144)
	a = m.M
	aNv = m.ExcPending
	if aNv != 0 {
		goto a
	}
	V = e
	W = b
	X = c
	Y = d
	Z = 1
	aa = k
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
fp:
	Ss = *(*int32)(unsafe.Add(a, uint32(b)+8))
	jf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aM2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+85)))
	if jf != aM2 {
		goto j1
	}
	if Ss != 0 {
		goto j2
	}
	Sw = 8776736
j3:
	if jf != 0 {
		goto j4
	}
	Sx = 8655939
j5:
	Sy = 1
	Sz = Sx
j6:
	Fn19986(m, e, Sz, 0)
	a = m.M
	aNd = m.ExcPending
	if aNd != 0 {
		goto a
	}
	V = e
	W = b
	X = c
	Y = d
	Z = Sy
	aa = k
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
fq:
	R3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = R3
	op = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if op == R3 {
		goto ce
	}
	YW = *(*int64)(unsafe.Add(a, uint32(d)+32))
	if YW&8590983168 == 0 {
		goto ce
	}
	if YW&1048576 == 0 {
		goto j7
	}
	xx = 8
j8:
	V = e
	W = b
	X = c
	Y = d
	Z = xx
	aa = xx
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
gE:
	aL2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aL3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xu = *(*int32)(unsafe.Add(a, uint32(aL2+aL3<<4)+4))
	xv = *(*int32)(unsafe.Add(a, uint32(xu)+4))
	aL4 = *(*int32)(unsafe.Add(a, uint32(xu)))
	*(*int32)(unsafe.Add(a, uint32(xv)+4)) = aL4
	R0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if R0 == 15 {
		goto j9
	}
	aL8 = *(*int32)(unsafe.Add(a, uint32(xv)+12))
	aL9 = *(*int32)(unsafe.Add(a, uint32(aL8)+56))
	xw = *(*int32)(unsafe.Add(a, uint32(aL9+R0<<2+36)))
	R1 = 8
	R2 = int32(uint32((xw^base.I32_rotr(xw, int32(16)))&-16711936)>>(uint(R1)%32)) ^ base.I32_rotr(xw, R1)
ka:
	aMa = *(*int32)(unsafe.Add(a, uint32(e)+88))
	aMb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	oo = aMa + aMb*40
	aMc = int32(*(*uint8)(unsafe.Add(a, uint32(oo)+17)))
	if aMc&144 != 0 {
		goto kb
	}
	aMe = 4
	*(*uint16)(unsafe.Add(a, uint32(oo)+16)) = uint16(aMe)
kc:
	*(*int64)(unsafe.Add(a, uint32(oo))) = base.I64_extend_i32_s(R2)
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
gF:
	aLC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aLD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xr = aLC + aLD<<4
	aLE = *(*int32)(unsafe.Add(a, uint32(xr)+4))
	aLF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aLG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	xs = Fn20010(m, aLE, aLF, aLG)
	a = m.M
	aLH = m.ExcPending
	if aLH != 0 {
		goto a
	}
	aLI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch aLI - 1 {
	case 0:
		goto kd
	case 1:
		goto ke
	default:
	}
cf:
	aLX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aLX == 1 {
		goto kf
	}
kg:
	if xs != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = xs
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	y = e
	z = b
	A = c
	B = d
	C = xs
	D = 0
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
cg:
	aLz = *(*int32)(unsafe.Add(a, uint32(RS)+36))
	aLA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aLB = aLA & 3
	*(*uint8)(unsafe.Add(a, uint32(aLz)+3)) = uint8(aLB)
	if om != 0 {
		goto kh
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = 0
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
aB:
	aLc = int32(*(*uint16)(unsafe.Add(a, uint32(e)+152)))
	if aLc&3 == 1 {
		goto ki
	}
	aLd = *(*int32)(unsafe.Add(a, uint32(d)+16))
	RL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	RM = aLd + RL<<4
	oj = *(*int32)(unsafe.Add(a, uint32(RM)+4))
	xo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	RN = 0
	if a1 != 116 {
		goto kj
	}
	RO = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	aLe = *(*int32)(unsafe.Add(a, uint32(RM)+12))
	RP = int32(*(*uint8)(unsafe.Add(a, uint32(aLe)+76)))
	aLf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+149)))
	if uint32(RP) < uint32(aLf) {
		goto kk
	}
kl:
	RQ = RO&8 | 4
	if RO&16 == 0 {
		ok = xo
		xp = RQ
		goto ch
	}
	df = j + xo*40
	YV = 0
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(df)+16)))
	if dg&36 != 0 {
		goto km
	}
	if dg&8 != 0 {
		goto kn
	}
	if dg&18 == 0 {
		fQ = YV
		fu = dg
		goto E
	}
	aLg = *(*int32)(unsafe.Add(a, uint32(df)+8))
	if aLg == 0 {
		fQ = YV
		fu = dg
		goto E
	}
	aV0 = Fn19935(m, df)
	a = m.M
	aLh = int32(*(*uint16)(unsafe.Add(a, uint32(df)+16)))
	fQ = aV0
	fu = aLh
E:
	*(*int64)(unsafe.Add(a, uint32(df))) = fQ
	aLi = fu&62016 | 4
	*(*uint16)(unsafe.Add(a, uint32(df)+16)) = uint16(aLi)
	aLj = *(*int32)(unsafe.Add(a, uint32(df)))
	ok = aLj
	xp = RQ
ch:
	aLk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch aLk - 247 {
	case 0:
		goto ko
	default:
		xq = 0
		ol = RN
	case 6:
		goto kp
	}
ci:
	aLn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cE = Fn20317(m, e, aLn, xq, 0)
	a = m.M
	aLo = m.ExcPending
	if aLo != 0 {
		goto a
	}
	if cE == 0 {
		aF = e
		aG = b
		aH = c
		aD = d
		aI = k
		aJ = f
		aL = i
		aK = h
		aM = g
		goto e
	}
	aLp = 1
	*(*uint8)(unsafe.Add(a, uint32(cE)+2)) = uint8(aLp)
	*(*uint8)(unsafe.Add(a, uint32(cE)+1)) = uint8(RL)
	aLq = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+5)))
	aLr = aLq | 4
	*(*uint8)(unsafe.Add(a, uint32(cE)+5)) = uint8(aLr)
	*(*int32)(unsafe.Add(a, uint32(cE)+48)) = ok
	aLs = *(*int32)(unsafe.Add(a, uint32(cE)+36))
	aLt = int32(*(*uint8)(unsafe.Add(a, uint32(oj)+9)))
	if aLt != 0 {
		goto kq
	}
kr:
	aLw = Fn20350(m, oj, ok, xp, ol, aLs)
	a = m.M
	aLx = m.ExcPending
	if aLx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cE)+40)) = ol
	aLy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	*(*uint8)(unsafe.Add(a, uint32(cE)+4)) = uint8(base.B2i32(aLy != 247))
	RS = cE
	om = aLw
	goto cg
gJ:
	aK6 = *(*int32)(unsafe.Add(a, uint32(e)+96))
	aK7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oi = *(*int32)(unsafe.Add(a, uint32(aK6+aK7<<2)))
	if oi == 0 {
		goto aB
	}
	aK8 = *(*int32)(unsafe.Add(a, uint32(oi)+48))
	aK9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aK8 != aK9 {
		goto aB
	}
	aLa = *(*int32)(unsafe.Add(a, uint32(oi)+36))
	Fn20288(m, aLa)
	a = m.M
	aLb = m.ExcPending
	if aLb != 0 {
		goto a
	}
	RS = oi
	om = k
	goto cg
gL:
	aKE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aKF = *(*int32)(unsafe.Add(a, uint32(e)+96))
	aKG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(aKF+aKG<<2)))
	aKH = int32(*(*int16)(unsafe.Add(a, uint32(ec)+52)))
	by = Fn20317(m, e, aKE, aKH, 0)
	a = m.M
	aKI = m.ExcPending
	if aKI != 0 {
		goto a
	}
	if by == 0 {
		aF = e
		aG = b
		aH = c
		aD = d
		aI = k
		aJ = f
		aL = i
		aK = h
		aM = g
		goto e
	}
	Rz = 1
	*(*uint8)(unsafe.Add(a, uint32(by)+2)) = uint8(Rz)
	aKJ = int32(*(*uint8)(unsafe.Add(a, uint32(by)+5)))
	RA = aKJ | Rz
	*(*uint8)(unsafe.Add(a, uint32(by)+5)) = uint8(RA)
	aKK = *(*int32)(unsafe.Add(a, uint32(ec)+40))
	*(*int32)(unsafe.Add(a, uint32(by)+40)) = aKK
	aKL = int32(*(*uint8)(unsafe.Add(a, uint32(ec)+4)))
	*(*uint8)(unsafe.Add(a, uint32(by)+4)) = uint8(aKL)
	aKM = *(*int32)(unsafe.Add(a, uint32(ec)+48))
	*(*int32)(unsafe.Add(a, uint32(by)+48)) = aKM
	aKN = int32(*(*uint8)(unsafe.Add(a, uint32(ec)+5)))
	RB = aKN&4 | RA&-5
	*(*uint8)(unsafe.Add(a, uint32(by)+5)) = uint8(RB)
	aKO = *(*int32)(unsafe.Add(a, uint32(ec)+8))
	RC = 8
	aKP = RB | RC
	*(*uint8)(unsafe.Add(a, uint32(by)+5)) = uint8(aKP)
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = aKO
	aKQ = int32(*(*uint8)(unsafe.Add(a, uint32(ec)+5)))
	aKR = aKQ | RC
	*(*uint8)(unsafe.Add(a, uint32(ec)+5)) = uint8(aKR)
	bZ = *(*int32)(unsafe.Add(a, uint32(by)+36))
	aKS = *(*int32)(unsafe.Add(a, uint32(by)+40))
	xj = *(*int32)(unsafe.Add(a, uint32(by)+48))
	jd = *(*int32)(unsafe.Add(a, uint32(by)+8))
	aKT = int32(*(*uint8)(unsafe.Add(a, uint32(jd)+9)))
	if aKT == 0 {
		goto ks
	}
	RD = *(*int32)(unsafe.Add(a, uint32(jd)+4))
	aKV = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(RD)+4)) = aKV
	ft = RD
kt:
	RE = 1
	if uint32(xj) <= uint32(RE) {
		goto ku
	}
	xk = xj
kv:
	*(*int32)(unsafe.Add(a, uint32(bZ)+112)) = aKS
	aKY = 255
	*(*uint8)(unsafe.Add(a, uint32(bZ)+68)) = uint8(aKY)
	*(*int32)(unsafe.Add(a, uint32(bZ)+64)) = xk
	*(*int32)(unsafe.Add(a, uint32(bZ)+20)) = ft
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = jd
	RG = 0
	*(*uint8)(unsafe.Add(a, uint32(bZ)+1)) = uint8(RG)
	xl = *(*int32)(unsafe.Add(a, uint32(ft)+8))
	if xl != 0 {
		goto kw
	}
	RJ = RE
kx:
	*(*int32)(unsafe.Add(a, uint32(bZ)+24)) = xl
	aK2 = 1
	*(*uint8)(unsafe.Add(a, uint32(bZ))) = uint8(aK2)
	*(*int32)(unsafe.Add(a, uint32(ft)+8)) = bZ
	RK = 0
	*(*uint8)(unsafe.Add(a, uint32(bZ)+2)) = uint8(RK)
	*(*uint8)(unsafe.Add(a, uint32(bZ)+1)) = uint8(RJ)
	aK3 = *(*int32)(unsafe.Add(a, uint32(ft)+84))
	if aK3 != 0 {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = RK
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	aK4 = Fn20351(m, ft)
	a = m.M
	aK5 = m.ExcPending
	if aK5 != 0 {
		goto a
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = aK4
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
gN:
	Rn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < Rn {
		goto ky
	}
kz:
	aJS = *(*int32)(unsafe.Add(a, uint32(e)+96))
	Rp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(aJS+Rp<<2)))
	if eb == 0 {
		goto cj
	}
	aJT = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+5)))
	if aJT&8 != 0 {
		goto cj
	}
	aJU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aJV = int32(*(*int16)(unsafe.Add(a, uint32(eb)+52)))
	if aJU <= aJV {
		goto kA
	}
cj:
	aJW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bf = Fn20317(m, e, Rp, aJW, 0)
	a = m.M
	aJX = m.ExcPending
	if aJX != 0 {
		goto a
	}
	if bf == 0 {
		aF = e
		aG = b
		aH = c
		aD = d
		aI = k
		aJ = f
		aL = i
		aK = h
		aM = g
		goto e
	}
	aJY = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+5)))
	aJZ = aJY | 1
	*(*uint8)(unsafe.Add(a, uint32(bf)+5)) = uint8(aJZ)
	aJ0 = *(*int32)(unsafe.Add(a, uint32(d)))
	xc = bf + 8
	aJ1 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	Rq = Fn20125(m, aJ0, 0, d, xc, aJ1|5, 1054)
	a = m.M
	aJ2 = m.ExcPending
	if aJ2 != 0 {
		goto a
	}
	if Rq != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = Rq
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	jc = *(*int32)(unsafe.Add(a, uint32(xc)))
	aJ3 = int32(*(*uint8)(unsafe.Add(a, uint32(jc)+9)))
	if aJ3 == 0 {
		goto kB
	}
kC:
	aJ5 = Fn20005(m, jc, 1, 0)
	a = m.M
	aJ6 = m.ExcPending
	if aJ6 != 0 {
		goto a
	}
	xe = aJ5
kD:
	if xe != 0 {
		oh = xe
		goto kE
	}
ck:
	xf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(bf)+40)) = xf
	if xf != 0 {
		goto kF
	}
	Ru = 1
	*(*int32)(unsafe.Add(a, uint32(bf)+48)) = Ru
	aKn = *(*int32)(unsafe.Add(a, uint32(bf)+36))
	og = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	aKo = int32(*(*uint8)(unsafe.Add(a, uint32(og)+9)))
	if aKo != 0 {
		goto kG
	}
kH:
	aKr = Fn20350(m, og, 1, 4, 0, aKn)
	a = m.M
	aKs = m.ExcPending
	if aKs != 0 {
		goto a
	}
	xg = Ru
	xh = aKr
cl:
	*(*uint8)(unsafe.Add(a, uint32(bf)+4)) = uint8(xg)
	oh = xh
kE:
	aKt = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+5)))
	aKu = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if aKu != 8 {
		goto kI
	}
	Rv = 0
kJ:
	aKv = aKt&251 | Rv
	*(*uint8)(unsafe.Add(a, uint32(bf)+5)) = uint8(aKv)
	if oh == 0 {
		Rx = bf
		Ry = oh
		goto cm
	}
	aKw = *(*int32)(unsafe.Add(a, uint32(xc)))
	Fn20044(m, aKw)
	a = m.M
	aKx = m.ExcPending
	if aKx != 0 {
		goto a
	}
	aKy = *(*int32)(unsafe.Add(a, uint32(e)+96))
	aKz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(aKy+aKz<<2))) = 0
	V = e
	W = b
	X = c
	Y = d
	Z = oh
	aa = k
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
gO:
	aJx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aJy = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ja = Fn20317(m, e, aJx, aJy, 1)
	a = m.M
	aJz = m.ExcPending
	if aJz != 0 {
		goto a
	}
	if ja == 0 {
		aF = e
		aG = b
		aH = c
		aD = d
		aI = k
		aJ = f
		aL = i
		aK = h
		aM = g
		goto e
	}
	Rb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(ja)+40)) = Rb
	Rc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aJA = int32(*(*uint16)(unsafe.Add(a, uint32(Rb)+8)))
	Rd = aJA << 2
	xa = Rd + 180
	a0 = Fn19943(m, d, base.I64_extend_i32_u(xa))
	a = m.M
	aJB = m.ExcPending
	if aJB != 0 {
		goto a
	}
	if a0 == 0 {
		goto kK
	}
	if xa != 0 {
		goto kL
	}
kM:
	*(*int32)(unsafe.Add(a, uint32(ja)+36)) = a0
	Re = a0 + 160
	*(*int32)(unsafe.Add(a, uint32(a0)+28)) = Re
	aJC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Rf = *(*int32)(unsafe.Add(a, uint32(aJC)+4))
	Rg = Rd + 20
	if Rg != 0 {
		goto kN
	}
kO:
	*(*int32)(unsafe.Add(a, uint32(a0)+172)) = 0
	if Rc != 0 {
		goto kP
	}
kQ:
	Rh = *(*int32)(unsafe.Add(a, uint32(Rf)+4))
	aJE = *(*int32)(unsafe.Add(a, uint32(Rf)))
	*(*int32)(unsafe.Add(a, uint32(Rh)+4)) = aJE
	oe = *(*int32)(unsafe.Add(a, uint32(Rh)+36))
	aJF = 1
	*(*uint8)(unsafe.Add(a, uint32(a0)+67)) = uint8(aJF)
	aJG = 65280
	*(*uint16)(unsafe.Add(a, uint32(a0)+65)) = uint16(aJG)
	*(*int32)(unsafe.Add(a, uint32(a0)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = oe
	*(*int32)(unsafe.Add(a, uint32(a0)+84)) = a0
	aJH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+86)))
	if aJH == 2 {
		jb = 0
		goto cn
	}
	aJI = *(*int32)(unsafe.Add(a, _consts[20]))
	xb = aJI * oe
	*(*int32)(unsafe.Add(a, uint32(a0))) = xb
	YQ = base.I64_extend_i32_s(oe)
	aJJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aJK = *(*int32)(unsafe.Add(a, uint32(aJJ)+12))
	YR = int64(*(*int32)(unsafe.Add(a, uint32(aJK)+80)))
	if YR < 0 {
		goto kR
	}
	YS = YQ
kS:
	YT = YS * YR
	if 536870912 <= YT {
		goto kT
	}
	YU = YT
kU:
	Ri = base.I32_wrap_i64(YU)
	if Ri < xb {
		goto kV
	}
	Rj = Ri
kW:
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = Rj
	aJL = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if aJL != 0 {
		jb = 0
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+60)) = oe
	Rk = Fn19930(m, YQ)
	a = m.M
	aJM = m.ExcPending
	if aJM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+44)) = Rk
	if Rk != 0 {
		goto kX
	}
	Rl = 7
kY:
	jb = Rl
cn:
	aJN = int32(*(*uint16)(unsafe.Add(a, uint32(a0)+168)))
	if 12 < uint32(aJN) {
		goto aO
	}
	Rm = *(*int32)(unsafe.Add(a, uint32(a0)+180))
	if Rm != 0 {
		goto kZ
	}
k0:
	aJP = *(*int32)(unsafe.Add(a, uint32(a0)+176))
	aJQ = int32(*(*uint8)(unsafe.Add(a, uint32(aJP))))
	if aJQ&2 != 0 {
		goto aO
	}
	aJR = 3
	*(*uint8)(unsafe.Add(a, uint32(a0)+68)) = uint8(aJR)
aO:
	if jb != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = jb
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	y = e
	z = b
	A = c
	B = d
	C = jb
	D = 0
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
gP:
	aJv = *(*int32)(unsafe.Add(a, uint32(e)+96))
	aJw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Ra = *(*int32)(unsafe.Add(a, uint32(aJv+aJw<<2)))
	YP = *(*int64)(unsafe.Add(a, uint32(Ra)+16))
	*(*int64)(unsafe.Add(a, uint32(Ra)+16)) = YP + 1
	if YP == 0 {
		ai = e
		aj = b
		ak = c
		al = d
		am = x
		an = k
		ao = j
		ah = f
		ap = l
		aq = w
		ar = n
		aB = i
		as = h
		at = v
		au = o
		aC = g
		av = p
		aw = q
		ax = r
		ay = s
		az = t
		aA = u
		goto d
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
gQ:
	aJr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aJs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i9 = Fn20317(m, e, aJr, aJs, 3)
	a = m.M
	aJt = m.ExcPending
	if aJt != 0 {
		goto a
	}
	if i9 == 0 {
		aF = e
		aG = b
		aH = c
		aD = d
		aI = k
		aJ = f
		aL = i
		aK = h
		aM = g
		goto e
	}
	Q9 = 1
	*(*uint8)(unsafe.Add(a, uint32(i9)+2)) = uint8(Q9)
	aJu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(i9)+36)) = 25704896
	*(*uint8)(unsafe.Add(a, uint32(i9)+4)) = uint8(Q9)
	*(*int32)(unsafe.Add(a, uint32(i9)+28)) = aJu
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
gR:
	Q4 = *(*int32)(unsafe.Add(a, uint32(e)+96))
	Q5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q6 = *(*int32)(unsafe.Add(a, uint32(Q4+Q5<<2)))
	if Q6 != 0 {
		goto k1
	}
	Q7 = Q4
	Q8 = Q5
k2:
	*(*int32)(unsafe.Add(a, uint32(Q7+Q8<<2))) = 0
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
fI:
	aIE = *(*int32)(unsafe.Add(a, uint32(e)+96))
	aIF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(aIE+aIF<<2)))
	Qv = 0
	*(*int32)(unsafe.Add(a, uint32(cf)+24)) = Qv
	*(*uint16)(unsafe.Add(a, uint32(cf)+2)) = uint16(Qv)
	aIG = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+4)))
	if aIG != 0 {
		goto k3
	}
	aI4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint16)(unsafe.Add(a, uint32(c)+580)) = uint16(aI4)
	aI5 = *(*int32)(unsafe.Add(a, uint32(cf)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = aI5
	aI6 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+586)) = uint8(aI6)
	w8 = 1
	if a1&w8 != 0 {
		goto k4
	}
	QV = -1
k5:
	*(*uint8)(unsafe.Add(a, uint32(c)+582)) = uint8(QV)
	aI7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = j + aI7*40
	QW = *(*int32)(unsafe.Add(a, uint32(cf)+36))
	aI8 = int32(*(*uint8)(unsafe.Add(a, uint32(QW)+3)))
	i5 = Fn20333(m, QW, c+560, c+552)
	a = m.M
	aI9 = m.ExcPending
	if aI9 != 0 {
		goto a
	}
	if i5 != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = i5
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	QX = aI8 & 2
	QY = int32(uint32(QX) >> 1)
	if QX == 0 {
		i6 = a1
		d9 = QY
		fq = i5
		goto co
	}
	aJa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+586)))
	if aJa == 0 {
		Q0 = w8
		w9 = i5
		goto cp
	}
	i6 = a1
	d9 = QY
	fq = i5
co:
	oc = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if 23 <= uint32(i6) {
		goto k6
	}
	if oc <= 0 {
		goto k7
	}
k8:
	ea = *(*int32)(unsafe.Add(a, uint32(cf)+36))
	aJd = 0
	*(*uint16)(unsafe.Add(a, uint32(ea)+50)) = uint16(aJd)
	aJe = int32(*(*uint8)(unsafe.Add(a, uint32(ea)+1)))
	aJf = aJe & 241
	*(*uint8)(unsafe.Add(a, uint32(ea)+1)) = uint8(aJf)
	aJg = int32(*(*uint8)(unsafe.Add(a, uint32(ea))))
	if aJg != 0 {
		goto aP
	}
	QZ = int32(*(*uint16)(unsafe.Add(a, uint32(ea)+70)))
	if QZ == 0 {
		goto aP
	}
	aJh = *(*int32)(unsafe.Add(a, uint32(ea)+116))
	aJi = int32(*(*uint8)(unsafe.Add(a, uint32(aJh)+8)))
	if aJi == 0 {
		goto aP
	}
	aJj = QZ - 1
	*(*uint16)(unsafe.Add(a, uint32(ea)+70)) = uint16(aJj)
	fr = d9
	fs = fq
F:
	if fr != 0 {
		goto k9
	}
	Q1 = 0
la:
	Q2 = b + Q1
	Q3 = fs
lb:
	y = e
	z = Q2
	A = c
	B = d
	C = Q3
	D = 0
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
gS:
	aIh = *(*int32)(unsafe.Add(a, uint32(e)+96))
	aIi = *(*int32)(unsafe.Add(a, uint32(b)+24))
	i0 = *(*int32)(unsafe.Add(a, uint32(aIh+aIi<<2)))
	aIj = *(*int32)(unsafe.Add(a, uint32(i0)+36))
	aIk = int32(*(*uint8)(unsafe.Add(a, uint32(aIj))))
	if aIk != 0 {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	Qj = b + 20
	aIl = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+686)) = uint8(aIl)
	aIm = *(*int32)(unsafe.Add(a, uint32(i0)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = aIm
	aIn = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*uint16)(unsafe.Add(a, uint32(c)+684)) = uint16(aIn)
	aIo = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+668)) = j + aIo*40
	aIp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Qk = x
	Ql = aIp + 1
lc:
	g3 = *(*int32)(unsafe.Add(a, uint32(i0)+36))
	Fn20079(m, g3)
	a = m.M
	aIq = m.ExcPending
	if aIq != 0 {
		goto a
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(g3)+44))
	if i1 <= 0 {
		goto ld
	}
	n4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = n4
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = d
	*(*uint16)(unsafe.Add(a, uint32(c)+576)) = uint16(n4)
	wE = *(*int32)(unsafe.Add(a, uint32(g3)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = wE
	aIs = *(*int32)(unsafe.Add(a, uint32(g3)+116))
	aIt = *(*int32)(unsafe.Add(a, uint32(aIs)+60))
	wF = aIt - wE
	if n4 < wF {
		goto le
	}
	Qn = n4
lf:
	Qo = int32(*(*uint16)(unsafe.Add(a, uint32(g3)+48)))
	if wF < Qo {
		goto lg
	}
	Qp = Qo
lh:
	if uint32(i1) <= uint32(Qp) {
		goto li
	}
	wG = Fn20080(m, g3, 0, i1, c+560)
	a = m.M
	aIv = m.ExcPending
	if aIv != 0 {
		goto a
	}
	if wG != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = wG
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	aIw = *(*int32)(unsafe.Add(a, uint32(c)+568))
	aIx = *(*int32)(unsafe.Add(a, uint32(c)+572))
	Qq = aIx
	Qr = aIw
	n5 = wG
lj:
	Qs = Fn20332(m, Qq, Qr, c+664, 0)
	a = m.M
	aIy = m.ExcPending
	if aIy != 0 {
		goto a
	}
	aIz = *(*int32)(unsafe.Add(a, uint32(c)+584))
	if aIz != 0 {
		goto lk
	}
ll:
	if 0 < Qs {
		goto lm
	}
	if 0 <= Qs {
		goto ln
	}
	Qu = Ql - 1
	if Qu <= 0 {
		goto lo
	}
	*(*int32)(unsafe.Add(a, uint32(i0)+24)) = 0
	aIC = *(*int32)(unsafe.Add(a, uint32(i0)+36))
	i2 = Fn20077(m, aIC)
	a = m.M
	aID = m.ExcPending
	if aID != 0 {
		goto a
	}
	if i2 == 0 {
		Qk = i2
		Ql = Qu
		goto lc
	}
	if i2 != 101 {
		V = e
		W = b
		X = c
		Y = d
		Z = i2
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	wH = i2
	wI = Qj
cq:
	ai = e
	aj = wI
	ak = c
	al = d
	am = wH
	an = 0
	ao = j
	ah = f
	ap = l
	aq = w
	ar = n
	aB = i
	as = h
	at = v
	au = o
	aC = g
	av = p
	aw = q
	ax = r
	ay = s
	az = t
	aA = u
	goto d
gT:
	Qg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aIf = *(*int32)(unsafe.Add(a, uint32(e)+96))
	aIg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wD = *(*int32)(unsafe.Add(a, uint32(aIf+aIg<<2)))
	Qh = int32(*(*uint16)(unsafe.Add(a, uint32(wD)+6)))
	if Qh < Qg {
		goto lp
	}
	Qi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Qh <= Qi {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	*(*uint16)(unsafe.Add(a, uint32(wD)+6)) = uint16(Qi)
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
fJ:
	aIc = *(*int32)(unsafe.Add(a, uint32(e)+96))
	aId = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Qf = *(*int32)(unsafe.Add(a, uint32(aIc+aId<<2)))
	if Qf == 0 {
		ew = x
		ex = k
		goto o
	}
	aIe = int32(*(*uint8)(unsafe.Add(a, uint32(Qf)+2)))
	if aIe != 0 {
		ew = x
		ex = k
		goto o
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
bP:
	aHv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	wz = j + aHv*40
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = wz
	P8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint16)(unsafe.Add(a, uint32(c)+580)) = uint16(P8)
	aHw = *(*int32)(unsafe.Add(a, uint32(e)+96))
	aHx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(aHw+aHx<<2)))
	if P8&65535 != 0 {
		goto lq
	}
	aHD = int32(*(*uint8)(unsafe.Add(a, uint32(wz)+17)))
	if aHD&4 != 0 {
		goto lr
	}
ls:
	n2 = *(*int32)(unsafe.Add(a, uint32(ce)+40))
	aVW = int64(*(*uint16)(unsafe.Add(a, uint32(n2)+6)))
	YF = aVW*40 + 72
	P9 = *(*int32)(unsafe.Add(a, uint32(n2)+12))
	if P9 != 0 {
		goto lt
	}
	aHI = Fn19930(m, YF)
	a = m.M
	aHJ = m.ExcPending
	if aHJ != 0 {
		goto a
	}
	a4 = aHI
lu:
	if a4 == 0 {
		aF = e
		aG = b
		aH = c
		aD = d
		aI = k
		aJ = f
		aL = i
		aK = h
		aM = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a4 + 32
	*(*int32)(unsafe.Add(a, uint32(a4))) = n2
	aHK = int32(*(*uint16)(unsafe.Add(a, uint32(n2)+6)))
	aHL = aHK + 1
	*(*uint16)(unsafe.Add(a, uint32(a4)+20)) = uint16(aHL)
	Qa = *(*int32)(unsafe.Add(a, uint32(c)+564))
	aHM = *(*int32)(unsafe.Add(a, uint32(Qa)+12))
	aHN = *(*int32)(unsafe.Add(a, uint32(Qa)+8))
	Fn20346(m, aHM, aHN, a4)
	a = m.M
	aHO = m.ExcPending
	if aHO != 0 {
		goto a
	}
	aHP = 0
	*(*uint8)(unsafe.Add(a, uint32(a4)+22)) = uint8(aHP)
	aHQ = *(*int32)(unsafe.Add(a, uint32(ce)+36))
	n3 = Fn20333(m, aHQ, a4, ce+28)
	a = m.M
	aHR = m.ExcPending
	if aHR != 0 {
		goto a
	}
	aHS = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(aHS) <= uint32(a4) {
		goto cr
	}
	aHT = *(*int32)(unsafe.Add(a, uint32(d)+348))
	if uint32(aHT) <= uint32(a4) {
		goto lv
	}
	aHV = *(*int32)(unsafe.Add(a, uint32(d)+352))
	if uint32(a4) < uint32(aHV) {
		goto cr
	}
	aHW = *(*int32)(unsafe.Add(a, uint32(d)+336))
	*(*int32)(unsafe.Add(a, uint32(a4))) = aHW
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = a4
	d6 = n3
ai:
	if d6 != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = d6
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	wA = 0
	*(*uint8)(unsafe.Add(a, uint32(ce)+3)) = uint8(wA)
	wB = *(*int32)(unsafe.Add(a, uint32(ce)+28))
	*(*uint8)(unsafe.Add(a, uint32(ce)+2)) = uint8(base.B2i32(wB != wA))
	*(*int32)(unsafe.Add(a, uint32(ce)+24)) = wA
	Qb = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if Qb == 29 {
		goto lw
	}
	if wB != 0 {
		goto aQ
	}
	switch Qb - 26 {
	case 0:
		goto lx
	case 1:
		goto ly
	default:
	}
aj:
	y = e
	z = b
	A = c
	B = d
	C = d6
	D = 0
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
fK:
	aHq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aHr = *(*int32)(unsafe.Add(a, uint32(e)+96))
	aHs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aHt = *(*int32)(unsafe.Add(a, uint32(aHr+aHs<<2)))
	aHu = int32(*(*uint16)(unsafe.Add(a, uint32(aHt)+6)))
	if aHq <= aHu {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	goto bP
cs:
	iX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = iX
	aHk = *(*int32)(unsafe.Add(a, uint32(e)+96))
	aHl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(aHk+aHl<<2)))
	aHm = *(*int32)(unsafe.Add(a, uint32(iY)+36))
	iZ = Fn20349(m, aHm, zz, iX, c+544)
	a = m.M
	aHn = m.ExcPending
	if aHn != 0 {
		goto a
	}
	P5 = 0
	*(*int32)(unsafe.Add(a, uint32(iY)+24)) = P5
	*(*int64)(unsafe.Add(a, uint32(iY)+56)) = zz
	*(*uint16)(unsafe.Add(a, uint32(iY)+2)) = uint16(P5)
	P6 = *(*int32)(unsafe.Add(a, uint32(c)+544))
	*(*int32)(unsafe.Add(a, uint32(iY)+28)) = P6
	if P6 != 0 {
		goto lz
	}
	if iZ == 0 {
		y = e
		z = b
		A = c
		B = d
		C = iZ
		D = iX
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	V = e
	W = b
	X = c
	Y = d
	Z = iZ
	aa = iX
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
ct:
	aVV = *(*int64)(unsafe.Add(a, uint32(j+P4*40)))
	zz = aVV
	goto cs
fL:
	P3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g2 = j + P3*40
	aHh = int32(*(*uint8)(unsafe.Add(a, uint32(g2)+16)))
	if aHh&36 != 0 {
		P4 = P3
		goto ct
	}
	aVP = *(*int64)(unsafe.Add(a, uint32(g2)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+592)) = aVP
	aVQ = *(*int64)(unsafe.Add(a, uint32(g2)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+584)) = aVQ
	aVR = *(*int64)(unsafe.Add(a, uint32(g2)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+576)) = aVR
	aVS = *(*int64)(unsafe.Add(a, uint32(g2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = aVS
	aVT = *(*int64)(unsafe.Add(a, uint32(g2)))
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = aVT
	Fn20312(m, c+560, 67, l)
	a = m.M
	aHi = m.ExcPending
	if aHi != 0 {
		goto a
	}
	aHj = int32(*(*uint16)(unsafe.Add(a, uint32(c)+576)))
	if aHj&4 == 0 {
		ai = e
		aj = b
		ak = c
		al = d
		am = x
		an = k
		ao = j
		ah = f
		ap = l
		aq = w
		ar = n
		aB = i
		as = h
		at = v
		au = o
		aC = g
		av = p
		aw = q
		ax = r
		ay = s
		az = t
		aA = u
		goto d
	}
	aVU = *(*int64)(unsafe.Add(a, uint32(c)+560))
	zz = aVU
	goto cs
fM:
	aHg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P4 = aHg
	goto ct
gU:
	aG9 = *(*int32)(unsafe.Add(a, uint32(e)+88))
	aHa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n1 = aG9 + aHa*40
	aHb = int32(*(*uint8)(unsafe.Add(a, uint32(n1)+17)))
	if aHb&144 != 0 {
		goto lA
	}
	aHd = 4
	*(*uint16)(unsafe.Add(a, uint32(n1)+16)) = uint16(aHd)
lB:
	aHe = *(*int32)(unsafe.Add(a, uint32(e)+96))
	aHf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P2 = *(*int32)(unsafe.Add(a, uint32(aHe+aHf<<2)))
	YE = *(*int64)(unsafe.Add(a, uint32(P2)+16))
	*(*int64)(unsafe.Add(a, uint32(P2)+16)) = YE + 1
	*(*int64)(unsafe.Add(a, uint32(n1))) = YE
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
gV:
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = 0
	aGK = *(*int32)(unsafe.Add(a, uint32(e)+88))
	aGL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	nX = aGK + aGL*40
	aGM = int32(*(*uint8)(unsafe.Add(a, uint32(nX)+17)))
	if aGM&144 != 0 {
		goto lC
	}
	aGO = 4
	*(*uint16)(unsafe.Add(a, uint32(nX)+16)) = uint16(aGO)
lD:
	aGP = *(*int32)(unsafe.Add(a, uint32(e)+96))
	aGQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	PQ = 2
	cB = *(*int32)(unsafe.Add(a, uint32(aGP+aGQ<<(uint(PQ)%32))))
	aGR = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+5)))
	if aGR&PQ == 0 {
		goto lE
	}
	PR = x
	iW = k
lF:
	PS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if PS != 0 {
		goto lG
	}
	PW = PR
lH:
	aG5 = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+5)))
	if aG5&2 == 0 {
		goto lI
	}
	wx = 0
lJ:
	Fn19950(m, 8, c+560)
	a = m.M
	aG6 = m.ExcPending
	if aG6 != 0 {
		goto a
	}
	aVO = *(*int64)(unsafe.Add(a, uint32(c)+560))
	zy = aVO&4611686018427387903 + 1
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = zy
	aG7 = *(*int32)(unsafe.Add(a, uint32(cB)+36))
	n0 = Fn20349(m, aG7, zy, 0, c+664)
	a = m.M
	aG8 = m.ExcPending
	if aG8 != 0 {
		goto a
	}
	PX = *(*int32)(unsafe.Add(a, uint32(c)+664))
	if n0 != 0 {
		goto cu
	}
	if PX != 0 {
		goto cu
	}
	if uint32(wx) < 99 {
		wx = wx + 1
		goto lJ
	}
cu:
	if n0 != 0 {
		P0 = iW
		goto cv
	}
	wy = 0
	if PX == wy {
		P0 = wy
		goto cv
	}
	YD = zy
	PY = wy
lK:
	PZ = 0
	*(*int32)(unsafe.Add(a, uint32(cB)+24)) = PZ
	*(*uint8)(unsafe.Add(a, uint32(cB)+3)) = uint8(PZ)
	*(*int64)(unsafe.Add(a, uint32(nX))) = YD
	y = e
	z = b
	A = c
	B = d
	C = PW
	D = PY
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
gW:
	aGp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	PJ = 40
	zv = *(*int64)(unsafe.Add(a, uint32(j+aGp*PJ)))
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = zv
	aGq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aGr = *(*int32)(unsafe.Add(a, uint32(e)+96))
	aGs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iV = *(*int32)(unsafe.Add(a, uint32(aGr+aGs<<2)))
	wp = 0
	aGt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aGt != 251 {
		nU = wp
		wq = wp
		goto cw
	}
	PK = 0
	aGu = *(*int32)(unsafe.Add(a, uint32(d)+252))
	if aGu == PK {
		nU = wp
		wq = PK
		goto cw
	}
	aGv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aGw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aGx = int32(*(*int8)(unsafe.Add(a, uint32(iV)+1)))
	aGy = *(*int32)(unsafe.Add(a, uint32(aGw+aGx<<4)))
	nU = aGv
	wq = aGy
cw:
	nV = aGq*PJ + j
	nW = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if nW&1 == 0 {
		goto cx
	}
	aVK = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aVK + 1
	if nW&32 == 0 {
		goto cx
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = zv
cx:
	aGz = *(*int32)(unsafe.Add(a, uint32(nV)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = aGz
	aGA = *(*int32)(unsafe.Add(a, uint32(nV)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+588)) = aGA
	PL = 0
	if nW&16 != 0 {
		goto lL
	}
	PM = PL
lM:
	aGC = int32(*(*uint8)(unsafe.Add(a, uint32(nV)+17)))
	if aGC&4 != 0 {
		goto lN
	}
	PN = PL
lO:
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = PN
	aGE = *(*int32)(unsafe.Add(a, uint32(iV)+36))
	wr = Fn20336(m, aGE, c+560, nW&138, PM)
	a = m.M
	aGF = m.ExcPending
	if aGF != 0 {
		goto a
	}
	PO = 0
	*(*int32)(unsafe.Add(a, uint32(iV)+24)) = PO
	*(*uint8)(unsafe.Add(a, uint32(iV)+3)) = uint8(PO)
	if wr != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = wr
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	if nU != 0 {
		goto lP
	}
lQ:
	y = e
	z = b
	A = c
	B = d
	C = wr
	D = 0
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v + 1
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
gX:
	OR = *(*int32)(unsafe.Add(a, uint32(e)+96))
	aE5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	OS = 2
	aE6 = *(*int32)(unsafe.Add(a, uint32(OR+aE5<<(uint(OS)%32))))
	aE7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE8 = *(*int32)(unsafe.Add(a, uint32(OR+aE7<<(uint(OS)%32))))
	OT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if OT != 0 {
		goto lR
	}
	bA = 0
lS:
	vR = *(*int32)(unsafe.Add(a, uint32(aE8)+36))
	bY = *(*int32)(unsafe.Add(a, uint32(vR)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(bY)+84))
	d1 = *(*int32)(unsafe.Add(a, uint32(aE6)+36))
	Fn20079(m, d1)
	a = m.M
	aE9 = m.ExcPending
	if aE9 != 0 {
		goto a
	}
	gT = *(*int32)(unsafe.Add(a, uint32(d1)+44))
	if uint32(gT) <= 127 {
		goto lT
	}
	if uint32(gT) <= 16383 {
		goto lU
	}
	dq = base.I64_extend_i32_u(gT)
	if uint64(dq) <= 72057594037927935 {
		goto lV
	}
	*(*uint8)(unsafe.Add(a, uint32(bj)+8)) = uint8(dq)
	vZ = base.I32_wrap_i64(dq)
	d2 = 128
	aFl = int32(uint32(vZ)>>8) | d2
	*(*uint8)(unsafe.Add(a, uint32(bj)+7)) = uint8(aFl)
	aFm = int32(uint32(vZ)>>15) | d2
	*(*uint8)(unsafe.Add(a, uint32(bj)+6)) = uint8(aFm)
	aFn = int32(uint32(vZ)>>22) | d2
	*(*uint8)(unsafe.Add(a, uint32(bj)+5)) = uint8(aFn)
	aFo = base.I32_wrap_i64(int64(uint64(dq)>>29)) | d2
	*(*uint8)(unsafe.Add(a, uint32(bj)+4)) = uint8(aFo)
	aFp = base.I32_wrap_i64(int64(uint64(dq)>>36)) | d2
	*(*uint8)(unsafe.Add(a, uint32(bj)+3)) = uint8(aFp)
	aFq = base.I32_wrap_i64(int64(uint64(dq)>>43)) | d2
	*(*uint8)(unsafe.Add(a, uint32(bj)+2)) = uint8(aFq)
	aFr = base.I32_wrap_i64(int64(uint64(dq)>>50)) | d2
	*(*uint8)(unsafe.Add(a, uint32(bj)+1)) = uint8(aFr)
	aFs = base.I32_wrap_i64(int64(uint64(dq)>>57)) | d2
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(aFs)
	O4 = 9
lW:
	O5 = O4
lX:
	be = O5 + bj
lY:
	aFt = *(*int32)(unsafe.Add(a, uint32(vR)+112))
	if aFt == 0 {
		goto lZ
	}
	fj = be
l0:
	v9 = *(*int32)(unsafe.Add(a, uint32(d1)+40))
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(d1)+48)))
	wa = v9 + d4
	aFN = *(*int32)(unsafe.Add(a, uint32(d1)+116))
	Pi = *(*int32)(unsafe.Add(a, uint32(aFN)+60))
	if uint32(Pi) < uint32(wa) {
		goto l1
	}
	wb = *(*int32)(unsafe.Add(a, uint32(vR)+116))
	wc = int32(*(*uint16)(unsafe.Add(a, uint32(wb)+14)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d1)+44))
	if d5 != d4 {
		goto cy
	}
	if uint32(wc) <= uint32(d4) {
		goto cy
	}
	if d4 != 0 {
		goto l2
	}
l3:
	aFP = *(*int32)(unsafe.Add(a, uint32(bY)+84))
	*(*int32)(unsafe.Add(a, uint32(bY)+88)) = d4 + fj - aFP
	y = e
	z = b
	A = c
	B = d
	C = x
	D = 0
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
gY:
	aEP = *(*int32)(unsafe.Add(a, uint32(e)+96))
	aEQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(aEP+aEQ<<2)))
	aER = *(*int32)(unsafe.Add(a, uint32(b)+8))
	OM = 0
	aES = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aES != 251 {
		goto l4
	}
	ON = 0
	aET = *(*int32)(unsafe.Add(a, uint32(d)+252))
	if aET == ON {
		fh = OM
		iJ = ON
		goto ak
	}
	aEU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aEV = int32(*(*int8)(unsafe.Add(a, uint32(fg)+1)))
	vP = *(*int32)(unsafe.Add(a, uint32(aEU+aEV<<4)))
	vQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aEW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aEW&2 == 0 {
		fh = vQ
		iJ = vP
		goto ak
	}
	aEX = int32(*(*uint8)(unsafe.Add(a, uint32(fg)+4)))
	if aEX == 0 {
		fh = vQ
		iJ = vP
		goto ak
	}
	OO = *(*int32)(unsafe.Add(a, uint32(fg)+36))
	Fn20079(m, OO)
	a = m.M
	aEY = m.ExcPending
	if aEY != 0 {
		goto a
	}
	aVF = *(*int64)(unsafe.Add(a, uint32(OO)+32))
	*(*int64)(unsafe.Add(a, uint32(fg)+56)) = aVF
	fh = vQ
	iJ = vP
ak:
	aEZ = *(*int32)(unsafe.Add(a, uint32(fg)+36))
	aE0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	fi = Fn20334(m, aEZ, aE0)
	a = m.M
	aE1 = m.ExcPending
	if aE1 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(fg)+24)) = 0
	if fi != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = fi
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	OP = 1
	iK = v + OP
	gS = 0
	if aER&OP == gS {
		y = e
		z = b
		A = c
		B = d
		C = fi
		D = gS
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = iK
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	aVG = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aVG + 1
	OQ = *(*int32)(unsafe.Add(a, uint32(d)+252))
	if OQ == 0 {
		y = e
		z = b
		A = c
		B = d
		C = fi
		D = gS
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = iK
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	if fh == 0 {
		y = e
		z = b
		A = c
		B = d
		C = fi
		D = gS
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = iK
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	aE2 = int32(*(*uint8)(unsafe.Add(a, uint32(fh)+28)))
	if aE2&128 != 0 {
		y = e
		z = b
		A = c
		B = d
		C = fi
		D = gS
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = iK
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	aE3 = *(*int32)(unsafe.Add(a, uint32(d)+248))
	aE4 = *(*int32)(unsafe.Add(a, uint32(fh)))
	aVH = *(*int64)(unsafe.Add(a, uint32(fg)+56))
	m.T0[OQ].(func(*base.Module, int32, int32, int32, int32, int64))(m, aE3, 9, iJ, aE4, aVH)
	a = m.M
	y = e
	z = b
	A = c
	B = d
	C = fi
	D = gS
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = iK
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
gZ:
	Yv = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = Yv
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	aVE = *(*int64)(unsafe.Add(a, uint32(d)+112))
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = Yv + aVE
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
g0:
	aEv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	vL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aEw = *(*int32)(unsafe.Add(a, uint32(e)+96))
	aEx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	OB = *(*int32)(unsafe.Add(a, uint32(aEw+aEx<<2)))
	gR = *(*int32)(unsafe.Add(a, uint32(OB)+36))
	OC = *(*int32)(unsafe.Add(a, uint32(gR)+32))
	if OC == 0 {
		goto l5
	}
	nA = OC
l6:
	aEC = int32(*(*uint8)(unsafe.Add(a, uint32(gR)+64)))
	if aEC != 0 {
		goto l7
	}
	OG = *(*int32)(unsafe.Add(a, uint32(gR)+40))
	OH = OG
	OI = OG + 8
l8:
	aEH = *(*int32)(unsafe.Add(a, uint32(OH)))
	Fn20346(m, aEH, OI, nA)
	a = m.M
	aEI = m.ExcPending
	if aEI != 0 {
		goto a
	}
	if vL <= 0 {
		goto cz
	}
	aEJ = *(*int32)(unsafe.Add(a, uint32(nA)+4))
	vN = aEJ + 16
	OJ = vL
l9:
	aEK = int32(*(*uint8)(unsafe.Add(a, uint32(vN))))
	if aEK&1 == 0 {
		goto ma
	}
	ai = e
	aj = b
	ak = c
	al = d
	am = x
	an = 0
	ao = j
	ah = f
	ap = l
	aq = w
	ar = n
	aB = i
	as = h
	at = v
	au = o
	aC = g
	av = p
	aw = q
	ax = r
	ay = s
	az = t
	aA = u
	goto d
g1:
	aEe = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dZ = j + aEe*40
	aEf = *(*int32)(unsafe.Add(a, uint32(e)+96))
	aEg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aEh = *(*int32)(unsafe.Add(a, uint32(aEf+aEg<<2)))
	vK = *(*int32)(unsafe.Add(a, uint32(aEh)+36))
	aEi = int32(*(*uint8)(unsafe.Add(a, uint32(vK)+64)))
	if aEi != 0 {
		goto mb
	}
	Ou = *(*int32)(unsafe.Add(a, uint32(vK)+40))
	Ov = Ou
	Ow = Ou + 8
mc:
	iI = *(*int32)(unsafe.Add(a, uint32(Ov)))
	aEn = *(*int32)(unsafe.Add(a, uint32(dZ)+24))
	if iI <= aEn {
		goto md
	}
	aEo = Fn19985(m, dZ, iI, 0)
	a = m.M
	aEp = m.ExcPending
	if aEp != 0 {
		goto a
	}
	if aEo != 0 {
		goto me
	}
	aEq = *(*int32)(unsafe.Add(a, uint32(dZ)+8))
	aEr = int32(*(*uint16)(unsafe.Add(a, uint32(dZ)+16)))
	Oy = aEq
	Oz = aEr&-3520 | 16
mf:
	*(*uint16)(unsafe.Add(a, uint32(dZ)+16)) = uint16(Oz)
	*(*int32)(unsafe.Add(a, uint32(dZ)+12)) = iI
	if iI != 0 {
		goto mg
	}
mh:
	OA = 0
	aEs = *(*int32)(unsafe.Add(a, uint32(e)+96))
	aEt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aEu = *(*int32)(unsafe.Add(a, uint32(aEs+aEt<<2)))
	*(*int32)(unsafe.Add(a, uint32(aEu)+24)) = OA
	y = e
	z = b
	A = c
	B = d
	C = x
	D = OA
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
g2:
	aDW = *(*int32)(unsafe.Add(a, uint32(e)+88))
	aDX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	da = aDW + aDX*40
	aDY = int32(*(*uint8)(unsafe.Add(a, uint32(da)+17)))
	if aDY&144 != 0 {
		goto mi
	}
	aD0 = 4
	*(*uint16)(unsafe.Add(a, uint32(da)+16)) = uint16(aD0)
mj:
	aD1 = *(*int32)(unsafe.Add(a, uint32(e)+96))
	aD2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aD3 = *(*int32)(unsafe.Add(a, uint32(aD1+aD2<<2)))
	gQ = *(*int32)(unsafe.Add(a, uint32(aD3)+36))
	Fn20079(m, gQ)
	a = m.M
	aD4 = m.ExcPending
	if aD4 != 0 {
		goto a
	}
	nx = *(*int32)(unsafe.Add(a, uint32(gQ)+44))
	aD5 = *(*int32)(unsafe.Add(a, uint32(d)+120))
	if uint32(aD5) < uint32(nx) {
		do = e
		eq = b
		er = c
		es = d
		et = k
		eu = f
		eC = i
		ev = h
		eD = g
		goto p
	}
	On = *(*int32)(unsafe.Add(a, uint32(gQ)+40))
	*(*int32)(unsafe.Add(a, uint32(da)+8)) = On
	aD6 = *(*int32)(unsafe.Add(a, uint32(gQ)+116))
	aD7 = *(*int32)(unsafe.Add(a, uint32(aD6)+60))
	vI = aD7 - On
	Oo = 0
	if Oo < vI {
		goto mk
	}
	Op = Oo
ml:
	Oq = int32(*(*uint16)(unsafe.Add(a, uint32(gQ)+48)))
	if vI < Oq {
		goto mm
	}
	Or = Oq
mn:
	if uint32(nx) <= uint32(Or) {
		goto mo
	}
	vJ = Fn20080(m, gQ, 0, nx, da)
	a = m.M
	aD9 = m.ExcPending
	if aD9 != 0 {
		goto a
	}
	if vJ != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = vJ
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	ny = vJ
mp:
	nz = 0
	aEa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aEa != 0 {
		y = e
		z = b
		A = c
		B = d
		C = ny
		D = nz
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	aEb = int32(*(*uint8)(unsafe.Add(a, uint32(da)+17)))
	if aEb&64 == 0 {
		y = e
		z = b
		A = c
		B = d
		C = ny
		D = nz
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	aEc = Fn20060(m, da)
	a = m.M
	aEd = m.ExcPending
	if aEd != 0 {
		goto a
	}
	if aEc == 0 {
		y = e
		z = b
		A = c
		B = d
		C = ny
		D = nz
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	aF = e
	aG = b
	aH = c
	aD = d
	aI = nz
	aJ = f
	aL = i
	aK = h
	aM = g
	goto e
g3:
	aDB = *(*int32)(unsafe.Add(a, uint32(e)+88))
	aDC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gP = aDB + aDC*40
	aDD = int32(*(*uint8)(unsafe.Add(a, uint32(gP)+17)))
	if aDD&144 != 0 {
		goto mq
	}
	aDF = 4
	*(*uint16)(unsafe.Add(a, uint32(gP)+16)) = uint16(aDF)
mr:
	aDG = *(*int32)(unsafe.Add(a, uint32(e)+96))
	aDH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(aDG+aDH<<2)))
	aDI = int32(*(*uint8)(unsafe.Add(a, uint32(dY)+2)))
	if aDI != 0 {
		goto ms
	}
	aDK = int32(*(*uint8)(unsafe.Add(a, uint32(dY)+3)))
	if aDK != 0 {
		vF = x
		vG = k
		vH = dY + 56
		goto cA
	}
	nv = *(*int32)(unsafe.Add(a, uint32(dY)+36))
	aDL = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	if aDL == 2 {
		goto mt
	}
	aDQ = int32(*(*uint8)(unsafe.Add(a, uint32(nv))))
	if aDQ != 0 {
		goto mu
	}
	vE = nv
	Om = x
mv:
	Fn20079(m, vE)
	a = m.M
	aDU = m.ExcPending
	if aDU != 0 {
		goto a
	}
	vF = Om
	vG = 0
	vH = vE + 32
cA:
	aVC = *(*int64)(unsafe.Add(a, uint32(vH)))
	*(*int64)(unsafe.Add(a, uint32(gP))) = aVC
	y = e
	z = b
	A = c
	B = d
	C = vF
	D = vG
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
g4:
	aDs = *(*int32)(unsafe.Add(a, uint32(e)+96))
	Oj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Ok = *(*int32)(unsafe.Add(a, uint32(aDs+Oj<<2)))
	if Ok == 0 {
		goto mw
	}
	iH = Ok
mx:
	*(*int32)(unsafe.Add(a, uint32(iH)+24)) = 0
	aDx = 1
	*(*uint8)(unsafe.Add(a, uint32(iH)+2)) = uint8(aDx)
	aDy = int32(*(*uint8)(unsafe.Add(a, uint32(iH))))
	if aDy != 0 {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	aDz = *(*int32)(unsafe.Add(a, uint32(iH)+36))
	Fn20288(m, aDz)
	a = m.M
	aDA = m.ExcPending
	if aDA != 0 {
		goto a
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
fN:
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = 0
	aDl = *(*int32)(unsafe.Add(a, uint32(e)+96))
	aDm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(aDl+aDm<<2)))
	nt = *(*int32)(unsafe.Add(a, uint32(fe)+36))
	if a1 == 139 {
		goto my
	}
	aDo = int32(*(*uint8)(unsafe.Add(a, uint32(nt))))
	if aDo != 0 {
		goto aR
	}
	aDp = int32(*(*uint8)(unsafe.Add(a, uint32(nt)+1)))
	if aDp&8 == 0 {
		goto aR
	}
	vC = 0
	*(*int32)(unsafe.Add(a, uint32(fe)+24)) = vC
	*(*uint16)(unsafe.Add(a, uint32(fe)+2)) = uint16(vC)
	y = e
	z = b
	A = c
	B = d
	C = x
	D = vC
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
fO:
	aC8 = *(*int32)(unsafe.Add(a, uint32(e)+96))
	aC9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aDa = *(*int32)(unsafe.Add(a, uint32(aC8+aC9<<2)))
	gN = *(*int32)(unsafe.Add(a, uint32(aDa)+36))
	ns = Fn20078(m, gN, c+560)
	a = m.M
	aDb = m.ExcPending
	if aDb != 0 {
		goto a
	}
	if ns != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = ns
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	aDc = *(*int32)(unsafe.Add(a, uint32(c)+560))
	if aDc == 0 {
		goto mz
	}
	zs = -1
mA:
	aVA = int64(*(*int32)(unsafe.Add(a, uint32(b)+12)))
	if zs < aVA {
		goto cB
	}
	aVB = int64(*(*int32)(unsafe.Add(a, uint32(b)+16)))
	if aVB < zs {
		goto cB
	}
	ai = e
	aj = b
	ak = c
	al = d
	am = ns
	an = 0
	ao = j
	ah = f
	ap = l
	aq = w
	ar = n
	aB = i
	as = h
	at = v
	au = o
	aC = g
	av = p
	aw = q
	ax = r
	ay = s
	az = t
	aA = u
	goto d
bQ:
	aBS = *(*int32)(unsafe.Add(a, uint32(e)+96))
	aBT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iz = *(*int32)(unsafe.Add(a, uint32(aBS+aBT<<2)))
	aBU = int32(*(*uint8)(unsafe.Add(a, uint32(iz))))
	MZ = 1
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = MZ
	cA = *(*int32)(unsafe.Add(a, uint32(iz)+36))
	if aBU == MZ {
		goto mB
	}
	aCQ = Fn20078(m, cA, c+540)
	a = m.M
	aCR = m.ExcPending
	if aCR != 0 {
		goto a
	}
	NI = 0
	*(*int32)(unsafe.Add(a, uint32(iz)+24)) = NI
	*(*uint8)(unsafe.Add(a, uint32(iz)+3)) = uint8(NI)
	m4 = e
	m5 = b
	iC = c
	m6 = d
	iD = aCQ
	vk = k
	vl = j
	m7 = f
	vm = l
	vn = w
	vo = n
	pi = i
	m8 = h
	vp = v
	vq = o
	pj = g
	vr = p
	vs = q
	vt = r
	vu = s
	vv = t
	vw = u
cC:
	if iD != 0 {
		V = m4
		W = m5
		X = iC
		Y = m6
		Z = iD
		aa = vk
		ab = m7
		ad = pi
		ac = m8
		ae = pj
		goto c
	}
	aC6 = *(*int32)(unsafe.Add(a, uint32(iC)+540))
	m9 = m4
	iE = m5
	na = iC
	nb = m6
	nc = iD
	nd = vl
	ne = m7
	nf = vm
	ng = vn
	nh = vo
	pk = pi
	ni = m8
	nj = vp
	nk = vq
	pl = pj
	nl = vr
	nm = vs
	nn = vt
	no = vu
	np = vv
	nq = vw
	vx = aC6
mC:
	*(*uint8)(unsafe.Add(a, uint32(iz)+2)) = uint8(vx)
	nr = 0
	aC7 = *(*int32)(unsafe.Add(a, uint32(iE)+8))
	if aC7 <= nr {
		y = m9
		z = iE
		A = na
		B = nb
		C = nc
		D = nr
		E = nd
		F = ne
		G = nf
		H = ng
		I = nh
		T = pk
		J = ni
		K = nj
		L = nk
		U = pl
		N = nl
		O = nm
		P = nn
		Q = no
		R = np
		S = nq
		goto b
	}
	if vx != 0 {
		ai = m9
		aj = iE
		ak = na
		al = nb
		am = nc
		an = nr
		ao = nd
		ah = ne
		ap = nf
		aq = ng
		ar = nh
		aB = pk
		as = ni
		at = nj
		au = nk
		aC = pl
		av = nl
		aw = nm
		ax = nn
		ay = no
		az = np
		aA = nq
		goto d
	}
	y = m9
	z = iE
	A = na
	B = nb
	C = nc
	D = nr
	E = nd
	F = ne
	G = nf
	H = ng
	I = nh
	T = pk
	J = ni
	K = nj
	L = nk
	U = pl
	N = nl
	O = nm
	P = nn
	Q = no
	R = np
	S = nq
	goto b
fP:
	aBR = *(*int32)(unsafe.Add(a, uint32(e)+172))
	*(*int32)(unsafe.Add(a, uint32(e)+172)) = aBR + 1
	goto bQ
fQ:
	aBL = *(*int32)(unsafe.Add(a, uint32(e)+96))
	aBM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aBN = *(*int32)(unsafe.Add(a, uint32(aBL+aBM<<2)))
	MY = *(*int32)(unsafe.Add(a, uint32(aBN)+36))
	aBO = int32(*(*uint8)(unsafe.Add(a, uint32(MY))))
	if aBO == 0 {
		goto mD
	}
	mV = 0
	mW = Fn20339(m, MY)
	a = m.M
	aBP = m.ExcPending
	if aBP != 0 {
		goto a
	}
	aBQ = base.B2i32(mW == 16)
	if mW == 16 {
		goto mE
	}
	iy = mW
mF:
	if iy != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = iy
		aa = mV
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	if mW == 16 {
		ai = e
		aj = b
		ak = c
		al = d
		am = iy
		an = mV
		ao = j
		ah = f
		ap = l
		aq = w
		ar = n
		aB = i
		as = h
		at = v
		au = o
		aC = g
		av = p
		aw = q
		ax = r
		ay = s
		az = t
		aA = u
		goto d
	}
	y = e
	z = b
	A = c
	B = d
	C = iy
	D = mV
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
cD:
	aBK = 1
	*(*uint8)(unsafe.Add(a, uint32(MW)+2)) = uint8(aBK)
	bL = b
	cj = MX
	bM = 0
	ck = j
	bN = f
	goto g
cE:
	*(*int32)(unsafe.Add(a, uint32(gI)+24)) = 0
	MW = gI
	MX = MV
	goto cD
cF:
	MT = 0
	*(*uint8)(unsafe.Add(a, uint32(MR)+2)) = uint8(MT)
	aBI = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	MU = q + aBI<<2
	aBJ = *(*int32)(unsafe.Add(a, uint32(MU)))
	*(*int32)(unsafe.Add(a, uint32(MU))) = aBJ + 1
	ew = MS
	ex = MT
	goto o
al:
	*(*int32)(unsafe.Add(a, uint32(gK)+24)) = 0
	if dW == 101 {
		MW = gK
		MX = dW
		goto cD
	}
	if dW != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = dW
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	MR = gK
	MS = dW
	goto cF
cG:
	*(*int32)(unsafe.Add(a, uint32(u7)+24)) = 0
	MR = u7
	MS = x
	goto cF
fR:
	aBi = *(*int32)(unsafe.Add(a, uint32(e)+96))
	aBj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(aBi+aBj<<2)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+36))
	aBk = int32(*(*uint8)(unsafe.Add(a, uint32(gJ)+64)))
	if aBk != 0 {
		goto mG
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(gJ)+40))
	aBo = *(*int32)(unsafe.Add(a, uint32(u6)+4))
	*(*int32)(unsafe.Add(a, uint32(gJ)+40)) = aBo
	MP = 0
	*(*int32)(unsafe.Add(a, uint32(u6)+4)) = MP
	aBp = *(*int32)(unsafe.Add(a, uint32(gJ)+44))
	if aBp == MP {
		goto mH
	}
mI:
	aBH = *(*int32)(unsafe.Add(a, uint32(gJ)+40))
	if aBH == 0 {
		MV = x
		goto cE
	}
	u7 = gI
	goto cG
fS:
	aA7 = *(*int32)(unsafe.Add(a, uint32(e)+96))
	aA8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u5 = *(*int32)(unsafe.Add(a, uint32(aA7+aA8<<2)))
	dV = *(*int32)(unsafe.Add(a, uint32(u5)+36))
	aA9 = 0
	*(*uint16)(unsafe.Add(a, uint32(dV)+50)) = uint16(aA9)
	aBa = int32(*(*uint8)(unsafe.Add(a, uint32(dV)+1)))
	aBb = aBa & 241
	*(*uint8)(unsafe.Add(a, uint32(dV)+1)) = uint8(aBb)
	aBc = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	if aBc != 0 {
		goto cH
	}
	MO = int32(*(*uint16)(unsafe.Add(a, uint32(dV)+70)))
	if MO == 0 {
		goto cH
	}
	aBd = *(*int32)(unsafe.Add(a, uint32(dV)+116))
	aBe = int32(*(*uint8)(unsafe.Add(a, uint32(aBd)+8)))
	if aBe != 0 {
		goto mJ
	}
cH:
	aBf = Fn20337(m, dV)
	a = m.M
	aBg = m.ExcPending
	if aBg != 0 {
		goto a
	}
	gK = u5
	dW = aBf
	goto al
fT:
	aA2 = *(*int32)(unsafe.Add(a, uint32(e)+96))
	aA3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	MN = *(*int32)(unsafe.Add(a, uint32(aA2+aA3<<2)))
	aA4 = *(*int32)(unsafe.Add(a, uint32(MN)+36))
	aA5 = Fn20077(m, aA4)
	a = m.M
	aA6 = m.ExcPending
	if aA6 != 0 {
		goto a
	}
	gK = MN
	dW = aA5
	goto al
g5:
	aAQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	mT = j + aAQ*40
	aAR = *(*int32)(unsafe.Add(a, uint32(e)+96))
	aAS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u2 = *(*int32)(unsafe.Add(a, uint32(aAR+aAS<<2)))
	MK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if MK&1 != 0 {
		goto mK
	}
mL:
	aAT = int32(*(*uint8)(unsafe.Add(a, uint32(mT)+17)))
	if aAT&4 != 0 {
		goto mM
	}
	u3 = MK
mN:
	aAW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = j + aAW*40
	aVu = int64(*(*int32)(unsafe.Add(a, uint32(mT)+12)))
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = aVu
	aAX = *(*int32)(unsafe.Add(a, uint32(mT)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = aAX
	aAY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint16)(unsafe.Add(a, uint32(c)+584)) = uint16(aAY)
	aAZ = *(*int32)(unsafe.Add(a, uint32(u2)+36))
	if u3&16 != 0 {
		goto mO
	}
	MM = 0
mP:
	u4 = Fn20336(m, aAZ, c+560, u3&138, MM)
	a = m.M
	aA1 = m.ExcPending
	if aA1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u2)+24)) = 0
	if u4 != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = u4
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	y = e
	z = b
	A = c
	B = d
	C = u4
	D = 0
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
g6:
	aAs = *(*int32)(unsafe.Add(a, uint32(e)+96))
	aAt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aAu = *(*int32)(unsafe.Add(a, uint32(aAs+aAt<<2)))
	aAv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fb = j + aAv*40
	aAw = int32(*(*uint8)(unsafe.Add(a, uint32(fb)+17)))
	if aAw&4 != 0 {
		goto mQ
	}
mR:
	aN = *(*int32)(unsafe.Add(a, uint32(aAu)+36))
	mL = *(*int32)(unsafe.Add(a, uint32(fb)+8))
	mM = int32(*(*int8)(unsafe.Add(a, uint32(mL)+1)))
	if 0 <= mM {
		fc = mM
		goto aS
	}
	Ml = int32(*(*int8)(unsafe.Add(a, uint32(mL)+2)))
	Mm = Ml & 255
	if 0 <= Ml {
		goto mS
	}
	Mn = int32(*(*int8)(unsafe.Add(a, uint32(mL)+3)))
	if 0 <= Mn {
		goto mT
	}
	c8 = mL + 1
	c9 = c + 560
	uQ = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	Mo = base.I32_extend8_s(uQ)
	if 0 <= Mo {
		goto mU
	}
	uR = int32(*(*int8)(unsafe.Add(a, uint32(c8)+1)))
	if 0 <= uR {
		goto mV
	}
	Mp = uR & 255
	Mq = int32(*(*int8)(unsafe.Add(a, uint32(c8)+2)))
	iw = (Mq&127 | uQ<<14) & 2080895
	if 0 <= Mq {
		goto mW
	}
	Mr = int32(*(*int8)(unsafe.Add(a, uint32(c8)+3)))
	mN = (Mr&127 | Mp<<14) & 2080895
	if 0 <= Mr {
		goto mX
	}
	Ms = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+4)))
	uS = Ms | iw<<14
	Mt = base.I32_extend8_s(Ms)
	if 0 <= Mt {
		goto mY
	}
	Mu = int32(*(*int8)(unsafe.Add(a, uint32(c8)+5)))
	uT = Mu&255 | mN<<14
	mO = mN | iw<<7
	if 0 <= Mu {
		goto mZ
	}
	Mv = int32(*(*int8)(unsafe.Add(a, uint32(c8)+6)))
	Mw = Mv&255 | uS<<14
	if 0 <= Mv {
		goto m0
	}
	Mx = int32(*(*int8)(unsafe.Add(a, uint32(c8)+7)))
	My = Mx&255 | uT<<14
	Mz = Mw & 2080895
	if 0 <= Mx {
		goto m1
	}
	aAy = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+8)))
	MA = 15
	*(*int64)(unsafe.Add(a, uint32(c9))) = base.I64_extend_i32_u(My<<8&532709120|(aAy|Mz<<(uint(MA)%32))) | base.I64_extend_i32_u(int32(uint32(Mt)>>3)&MA|mO<<4)<<32
r:
	X3 = *(*int64)(unsafe.Add(a, uint32(c)+560))
	if 4294967296 <= uint64(X3) {
		goto m2
	}
	MB = base.I32_wrap_i64(X3)
m3:
	fc = MB
aS:
	if fc == 7 {
		goto cI
	}
	if 8 < uint32(fc-1) {
		goto cI
	}
	aAz = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+68)))
	aAA = aAz & 1
	*(*uint8)(unsafe.Add(a, uint32(aN)+68)) = uint8(aAA)
cJ:
	mP = *(*int32)(unsafe.Add(a, uint32(fb)+12))
	MC = mP
	X4 = base.I64_extend_i32_s(mP)
m4:
	mQ = MC + 1
	X5 = int64(uint64(X4) >> 7)
	if X5 != 0 {
		MC = mQ
		X4 = X5
		goto m4
	}
	MD = mP + 8
	X6 = base.I64_extend_i32_u(MD)
	gH = 0
	uU = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if uU == gH {
		dU = gH
		goto S
	}
	aAE = *(*int32)(unsafe.Add(a, uint32(aN)+44))
	if aAE != 0 {
		goto m5
	}
	X8 = *(*int64)(unsafe.Add(a, uint32(aN)+48))
	if base.I64_extend_i32_s(uU) < X8 {
		goto cK
	}
	aVr = int64(*(*int32)(unsafe.Add(a, uint32(aN))))
	if X8 <= aVr {
		dU = gH
		goto S
	}
	aAF = *(*int32)(unsafe.Add(a, _consts[22]))
	if aAF == 0 {
		dU = gH
		goto S
	}
cK:
	aAG = Fn20335(m, aN)
	a = m.M
	aAH = m.ExcPending
	if aAH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(aN)+48)) = 0
	dU = aAG
S:
	aVs = *(*int64)(unsafe.Add(a, uint32(aN)+48))
	*(*int64)(unsafe.Add(a, uint32(aN)+48)) = aVs + base.I64_extend_i32_s(mQ)
	aAI = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if aAI < mQ {
		goto m6
	}
m7:
	mR = *(*int32)(unsafe.Add(a, uint32(aN)+44))
	if mR != 0 {
		goto m8
	}
	u1 = Fn19930(m, X6)
	a = m.M
	aAM = m.ExcPending
	if aAM != 0 {
		goto a
	}
	if u1 == 0 {
		goto m9
	}
	aAN = *(*int32)(unsafe.Add(a, uint32(aN)+40))
	*(*int32)(unsafe.Add(a, uint32(u1)+4)) = aAN
	ix = u1
cL:
	MJ = *(*int32)(unsafe.Add(a, uint32(fb)+12))
	if MJ != 0 {
		goto na
	}
nb:
	*(*int32)(unsafe.Add(a, uint32(aN)+40)) = ix
	aAP = *(*int32)(unsafe.Add(a, uint32(fb)+12))
	*(*int32)(unsafe.Add(a, uint32(ix))) = aAP
	if dU != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = dU
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	y = e
	z = b
	A = c
	B = d
	C = dU
	D = 0
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
g7:
	aAf = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+582)) = uint8(aAf)
	aAg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint16)(unsafe.Add(a, uint32(c)+580)) = uint16(aAg)
	aAh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = j + aAh*40
	aAi = *(*int32)(unsafe.Add(a, uint32(e)+96))
	aAj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	uM = *(*int32)(unsafe.Add(a, uint32(aAi+aAj<<2)))
	aAk = *(*int32)(unsafe.Add(a, uint32(uM)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = aAk
	uN = *(*int32)(unsafe.Add(a, uint32(uM)+36))
	Mh = Fn20333(m, uN, c+560, c+664)
	a = m.M
	aAl = m.ExcPending
	if aAl != 0 {
		goto a
	}
	if Mh != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = Mh
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	aAm = *(*int32)(unsafe.Add(a, uint32(c)+664))
	if aAm == 0 {
		goto cM
	}
	aAn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	uO = Fn20322(m, uN, aAn, c+560, c+664, 0)
	a = m.M
	aAo = m.ExcPending
	if aAo != 0 {
		goto a
	}
	if uO != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = uO
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	aAp = *(*int32)(unsafe.Add(a, uint32(c)+664))
	if aAp == 0 {
		goto cM
	}
	aVq = *(*int64)(unsafe.Add(a, uint32(d)+32))
	if aVq&268435457 == 1 {
		Mj = uO
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 103270
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 8646140
	Mi = 779
	Fn19918(m, Mi, 9006668, c+240)
	a = m.M
	aAq = m.ExcPending
	if aAq != 0 {
		goto a
	}
	V = e
	W = b
	X = c
	Y = d
	Z = Mi
	aa = k
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
g8:
	azr = *(*int32)(unsafe.Add(a, uint32(e)+96))
	azs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	is = *(*int32)(unsafe.Add(a, uint32(azr+azs<<2)))
	azt = *(*int32)(unsafe.Add(a, uint32(is)+36))
	azu = int32(*(*uint8)(unsafe.Add(a, uint32(azt))))
	if azu != 0 {
		goto nc
	}
	uu = x
nd:
	azw = int32(*(*uint8)(unsafe.Add(a, uint32(is)+2)))
	if azw == 0 {
		goto ne
	}
	aAb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	uL = j + aAb*40
	aAc = int32(*(*uint8)(unsafe.Add(a, uint32(uL)+17)))
	if aAc&144 != 0 {
		goto nf
	}
	aAe = 1
	*(*uint16)(unsafe.Add(a, uint32(uL)+16)) = uint16(aAe)
	y = e
	z = b
	A = c
	B = d
	C = uu
	D = 0
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
g9:
	azn = *(*int32)(unsafe.Add(a, uint32(e)+96))
	azo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Ls = *(*int32)(unsafe.Add(a, uint32(azn+azo<<2)))
	azp = int32(*(*uint8)(unsafe.Add(a, uint32(Ls)+3)))
	if azp == 0 {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	us = Fn20316(m, Ls)
	a = m.M
	azq = m.ExcPending
	if azq != 0 {
		goto a
	}
	if us != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = us
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	y = e
	z = b
	A = c
	B = d
	C = us
	D = 0
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
fU:
	ay6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint16)(unsafe.Add(a, uint32(c)+684)) = uint16(ay6)
	if uint32(a1) < 45 {
		goto ng
	}
	Lh = 0
nh:
	*(*uint8)(unsafe.Add(a, uint32(c)+686)) = uint8(Lh)
	ay7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+668)) = j + ay7*40
	ay8 = *(*int32)(unsafe.Add(a, uint32(e)+96))
	ay9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Li = *(*int32)(unsafe.Add(a, uint32(ay8+ay9<<2)))
	aza = *(*int32)(unsafe.Add(a, uint32(Li)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = aza
	gF = *(*int32)(unsafe.Add(a, uint32(Li)+36))
	Fn20079(m, gF)
	a = m.M
	azb = m.ExcPending
	if azb != 0 {
		goto a
	}
	ir = *(*int32)(unsafe.Add(a, uint32(gF)+44))
	if ir <= 0 {
		goto ni
	}
	mC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = mC
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = d
	*(*uint16)(unsafe.Add(a, uint32(c)+576)) = uint16(mC)
	un = *(*int32)(unsafe.Add(a, uint32(gF)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = un
	azd = *(*int32)(unsafe.Add(a, uint32(gF)+116))
	aze = *(*int32)(unsafe.Add(a, uint32(azd)+60))
	uo = aze - un
	if mC < uo {
		goto nj
	}
	Lk = mC
nk:
	Ll = int32(*(*uint16)(unsafe.Add(a, uint32(gF)+48)))
	if uo < Ll {
		goto nl
	}
	Lm = Ll
nm:
	if uint32(ir) <= uint32(Lm) {
		goto nn
	}
	up = Fn20080(m, gF, 0, ir, c+560)
	a = m.M
	azg = m.ExcPending
	if azg != 0 {
		goto a
	}
	if up != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = up
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	azh = *(*int32)(unsafe.Add(a, uint32(c)+568))
	azi = *(*int32)(unsafe.Add(a, uint32(c)+572))
	Ln = azi
	Lo = azh
	uq = up
no:
	ur = 0
	Lp = Fn20332(m, Ln, Lo, c+664, ur)
	a = m.M
	azj = m.ExcPending
	if azj != 0 {
		goto a
	}
	azk = *(*int32)(unsafe.Add(a, uint32(c)+584))
	if azk != 0 {
		goto np
	}
nq:
	Lq = 1
	azm = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if azm&Lq != 0 {
		goto nr
	}
	Lr = Lp + Lq
ns:
	if 0 < Lr {
		ai = e
		aj = b
		ak = c
		al = d
		am = uq
		an = ur
		ao = j
		ah = f
		ap = l
		aq = w
		ar = n
		aB = i
		as = h
		at = v
		au = o
		aC = g
		av = p
		aw = q
		ax = r
		ay = s
		az = t
		aA = u
		goto d
	}
	y = e
	z = b
	A = c
	B = d
	C = uq
	D = ur
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
ha:
	ax7 = *(*int32)(unsafe.Add(a, uint32(e)+88))
	ax8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e8 = ax7 + ax8*40
	ax9 = int32(*(*uint8)(unsafe.Add(a, uint32(e8)+17)))
	if ax9&144 != 0 {
		goto nt
	}
nu:
	KK = 1
	*(*uint16)(unsafe.Add(a, uint32(e8)+16)) = uint16(KK)
	ayb = *(*int32)(unsafe.Add(a, uint32(d)+192))
	ayc = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if ayc+KK < ayb {
		goto nv
	}
	aye = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ug = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gD = *(*int32)(unsafe.Add(a, uint32(aye+ug<<4)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(gD)+4))
	ayf = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = ayf
	cy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ayg = *(*int32)(unsafe.Add(a, uint32(cc)+48))
	if uint32(ayg) < uint32(cy) {
		goto nw
	}
	KM = Fn20330(m, gD, cy, 0)
	a = m.M
	ayi = m.ExcPending
	if ayi != 0 {
		goto a
	}
	if KM != 0 {
		dT = KM
		goto s
	}
	KN = *(*int32)(unsafe.Add(a, uint32(cc)))
	ayj = *(*int32)(unsafe.Add(a, uint32(KN)+220))
	KO = m.T0[ayj].(func(*base.Module, int32, int32, int32, int32) int32)(m, KN, cy, c+560, 0)
	a = m.M
	ayk = m.ExcPending
	if ayk != 0 {
		goto a
	}
	if KO != 0 {
		dT = KO
		goto s
	}
	uh = *(*int32)(unsafe.Add(a, uint32(c)+560))
	bJ = *(*int32)(unsafe.Add(a, uint32(uh)+8))
	ayl = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	if ayl != cy {
		goto nx
	}
ny:
	ayn = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+17)))
	if ayn != 0 {
		goto nz
	}
	ayU = *(*int32)(unsafe.Add(a, uint32(bJ)+52))
	ayV = Fn20331(m, ayU, bJ, cy)
	a = m.M
	ayW = m.ExcPending
	if ayW != 0 {
		goto a
	}
	io = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	ayX = int32(*(*uint8)(unsafe.Add(a, uint32(io)+28)))
	if ayX&32 != 0 {
		goto nA
	}
	Fn19977(m, io)
	a = m.M
	ay0 = m.ExcPending
	if ay0 != 0 {
		goto a
	}
nB:
	ip = ayV
	iq = 0
nC:
	ay1 = 4
	*(*uint16)(unsafe.Add(a, uint32(e8)+16)) = uint16(ay1)
	*(*int64)(unsafe.Add(a, uint32(e8))) = base.I64_extend_i32_s(iq)
	if ip != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = ip
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	uk = 0
	if iq == uk {
		y = e
		z = b
		A = c
		B = d
		C = ip
		D = uk
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	K9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ay2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	La = *(*int32)(unsafe.Add(a, uint32(ay2+ug<<4)+12))
	Lb = *(*int32)(unsafe.Add(a, uint32(La)+16))
	if Lb != 0 {
		goto nD
	}
nE:
	Le = *(*int32)(unsafe.Add(a, uint32(La)+32))
	if Le != 0 {
		goto nF
	}
nG:
	y = e
	z = b
	A = c
	B = d
	C = ip
	D = uk
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = ug + 1
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
hb:
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = 0
	ax2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ax3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ax4 = *(*int32)(unsafe.Add(a, uint32(ax2+ax3<<4)+4))
	ax5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ue = Fn20330(m, ax4, ax5, c+560)
	a = m.M
	ax6 = m.ExcPending
	if ax6 != 0 {
		goto a
	}
	uf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uf == 0 {
		goto cO
	}
	XU = *(*int64)(unsafe.Add(a, uint32(c)+560))
	aU8 = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = XU + aU8
	if uf <= 0 {
		goto cO
	}
	KJ = j + uf*40
	aU9 = *(*int64)(unsafe.Add(a, uint32(KJ)))
	*(*int64)(unsafe.Add(a, uint32(KJ))) = aU9 + XU
cO:
	if ue != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = ue
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	y = e
	z = b
	A = c
	B = d
	C = ue
	D = 0
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
hc:
	axV = *(*int32)(unsafe.Add(a, uint32(e)+96))
	axW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	KI = *(*int32)(unsafe.Add(a, uint32(axV+axW<<2)))
	ub = *(*int32)(unsafe.Add(a, uint32(KI)+36))
	axX = int32(*(*uint8)(unsafe.Add(a, uint32(KI))))
	if axX == 1 {
		goto nH
	}
	uc = 0
	axZ = *(*int32)(unsafe.Add(a, uint32(ub)+8))
	ax0 = *(*int32)(unsafe.Add(a, uint32(ub)+64))
	ud = Fn20330(m, axZ, ax0, uc)
	a = m.M
	ax1 = m.ExcPending
	if ax1 != 0 {
		goto a
	}
	if ud == 0 {
		y = e
		z = b
		A = c
		B = d
		C = ud
		D = uc
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	V = e
	W = b
	X = c
	Y = d
	Z = ud
	aa = uc
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
hd:
	axL = *(*int32)(unsafe.Add(a, uint32(e)+88))
	axM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	mx = axL + axM*40
	axN = int32(*(*uint8)(unsafe.Add(a, uint32(mx)+17)))
	if axN&144 != 0 {
		goto nI
	}
	axP = 4
	*(*uint16)(unsafe.Add(a, uint32(mx)+16)) = uint16(axP)
nJ:
	t9 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = t9
	axQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	axR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	axS = *(*int32)(unsafe.Add(a, uint32(axQ+axR<<4)+4))
	axT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ua = Fn20329(m, axS, c+560, axT)
	a = m.M
	axU = m.ExcPending
	if axU != 0 {
		goto a
	}
	if ua != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = ua
		aa = t9
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	aU7 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+560)))
	*(*int64)(unsafe.Add(a, uint32(mx))) = aU7
	y = e
	z = b
	A = c
	B = d
	C = ua
	D = t9
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
he:
	axz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	KE = 1
	axA = axz + KE
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(axA)
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = 0
	axB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+94)))
	axC = *(*int32)(unsafe.Add(a, uint32(d)+364))
	KF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if KF&KE != 0 {
		goto nK
	}
nL:
	axD = *(*int32)(unsafe.Add(a, uint32(d)+496))
	if KF&2 != 0 {
		goto nM
	}
nN:
	axF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	KH = 0
	mw = Fn19975(m, d, axF, KH, KH, c+560)
	a = m.M
	axG = m.ExcPending
	if axG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = axC
	*(*int32)(unsafe.Add(a, uint32(d)+496)) = axD
	*(*uint8)(unsafe.Add(a, uint32(d)+94)) = uint8(axB)
	axH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	axI = axH - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(axI)
	t8 = *(*int32)(unsafe.Add(a, uint32(c)+560))
	if t8 != 0 {
		goto cP
	}
	if mw != 0 {
		goto cP
	}
	y = e
	z = b
	A = c
	B = d
	C = mw
	D = 0
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
hf:
	mv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aw8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aw8 == 0 {
		goto nO
	}
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = mv
	axj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	KA = axj + mv<<4
	axk = *(*int32)(unsafe.Add(a, uint32(KA)+4))
	axl = *(*int32)(unsafe.Add(a, uint32(axk)+4))
	axm = *(*int32)(unsafe.Add(a, uint32(axl)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = axm
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = n
	axn = *(*int32)(unsafe.Add(a, uint32(KA)))
	axo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = axo
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = axn
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = 8598866
	t5 = Fn20114(m, d, 8890791, c+320)
	a = m.M
	axp = m.ExcPending
	if axp != 0 {
		goto a
	}
	if t5 == 0 {
		goto nP
	}
	axr = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+181)) = uint8(axr)
	t6 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = t6
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = t6
	KB = Fn19975(m, d, t5, 14057, c+560, t6)
	a = m.M
	axs = m.ExcPending
	if axs != 0 {
		goto a
	}
	axt = *(*int32)(unsafe.Add(a, uint32(c)+572))
	if KB != 0 {
		goto nQ
	}
	t7 = axt
nR:
	axu = *(*int32)(unsafe.Add(a, uint32(c)+580))
	if t7|axu == 0 {
		goto nS
	}
	KD = t7
nT:
	Fn20191(m, d, t5)
	a = m.M
	axw = m.ExcPending
	if axw != 0 {
		goto a
	}
	axx = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+181)) = uint8(axx)
	ik = KD
nU:
	if ik == 0 {
		goto nV
	}
	Fn20011(m, d)
	a = m.M
	axy = m.ExcPending
	if axy != 0 {
		goto a
	}
	if ik != 7 {
		V = e
		W = b
		X = c
		Y = d
		Z = ik
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	aF = e
	aG = b
	aH = c
	aD = d
	aI = k
	aJ = f
	aL = i
	aK = h
	aM = g
	goto e
hg:
	aw6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t4 = Fn20327(m, d, aw6)
	a = m.M
	aw7 = m.ExcPending
	if aw7 != 0 {
		goto a
	}
	if t4 != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = t4
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	y = e
	z = b
	A = c
	B = d
	C = t4
	D = 0
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
hh:
	awX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	awY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	awZ = *(*int32)(unsafe.Add(a, uint32(awX+awY<<4)+12))
	aw0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	mu = Fn20167(m, awZ+8, aw0, 0)
	a = m.M
	aw1 = m.ExcPending
	if aw1 != 0 {
		goto a
	}
	if mu == 0 {
		goto cQ
	}
	aw2 = *(*int32)(unsafe.Add(a, uint32(d)+528))
	if aw2 == 0 {
		goto nW
	}
nX:
	Fn19920(m, d, mu)
	a = m.M
	aw4 = m.ExcPending
	if aw4 != 0 {
		goto a
	}
cQ:
	aw5 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aw5 | 1
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
hj:
	awO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	awP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	awQ = *(*int32)(unsafe.Add(a, uint32(awO+awP<<4)+12))
	awR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e7 = Fn20167(m, awQ+24, awR, 0)
	a = m.M
	awS = m.ExcPending
	if awS != 0 {
		goto a
	}
	if e7 != 0 {
		goto nY
	}
nZ:
	awW = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = awW | 1
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
hk:
	awz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	awA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	awB = *(*int32)(unsafe.Add(a, uint32(awz+awA<<4)+12))
	awC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e6 = Fn20167(m, awB+40, awC, 0)
	a = m.M
	awD = m.ExcPending
	if awD != 0 {
		goto a
	}
	if e6 == 0 {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	ij = *(*int32)(unsafe.Add(a, uint32(e6)+24))
	awE = *(*int32)(unsafe.Add(a, uint32(e6)+20))
	if ij != awE {
		goto T
	}
	tV = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	Ke = int32(*(*uint8)(unsafe.Add(a, uint32(tV))))
	if Ke == 0 {
		goto n0
	}
	Kf = Ke
	tW = tV + 1
	Kg = 0
n1:
	Kh = (Kg + Kf&223) * -1640531535
	Ki = int32(*(*uint8)(unsafe.Add(a, uint32(tW))))
	if Ki != 0 {
		Kf = Ki
		tW = tW + 1
		Kg = Kh
		goto n1
	}
	tX = Kh
n2:
	Kj = *(*int32)(unsafe.Add(a, uint32(ij)+20))
	if Kj != 0 {
		goto n3
	}
	Kl = ij + 12
	Km = ij + 16
n4:
	Kn = 25704900
	Ko = *(*int32)(unsafe.Add(a, uint32(Kl)))
	if Ko == 0 {
		t1 = Kn
		goto aT
	}
	Kp = Km
	Kq = Ko
n5:
	mq = *(*int32)(unsafe.Add(a, uint32(Kp)))
	awH = *(*int32)(unsafe.Add(a, uint32(mq)+16))
	if tX != awH {
		goto cR
	}
	awI = *(*int32)(unsafe.Add(a, uint32(mq)+12))
	tY = awI
	tZ = tV
n6:
	t0 = int32(*(*uint8)(unsafe.Add(a, uint32(tY))))
	Kr = int32(*(*uint8)(unsafe.Add(a, uint32(tZ))))
	if t0 == Kr {
		goto n7
	}
	awJ = int32(*(*uint8)(unsafe.Add(a, uint32(t0)+uint32(_consts[23]))))
	awK = int32(*(*uint8)(unsafe.Add(a, uint32(Kr)+uint32(_consts[23]))))
	if awJ != awK {
		goto cR
	}
n8:
	Ks = 1
	tY = tY + Ks
	tZ = tZ + Ks
	goto n6
hl:
	at7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c4 = j + at7*40
	at8 = *(*int32)(unsafe.Add(a, uint32(c4)))
	at9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aua = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	Jy = *(*int32)(unsafe.Add(a, uint32(at9+aua<<4)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(Jy)+4))
	aub = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	Jz = 0
	ih = *(*int32)(unsafe.Add(a, uint32(b)+16))
	mf = *(*int32)(unsafe.Add(a, uint32(ih)+4))
	if mf == Jz {
		goto n9
	}
	JA = Jz
oa:
	aud = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gy = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aU3 = *(*int64)(unsafe.Add(a, uint32(aub)+32))
	aue = *(*int32)(unsafe.Add(a, uint32(Jy)))
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = aue
	JB = 0
	base.MemoryFill(m, o, JB, int32(80))
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = d
	auf = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+733)) = uint8(auf)
	*(*int64)(unsafe.Add(a, uint32(c)+720)) = 4294967296000000100
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = at8 + 1
	aug = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(c)+668)) = aug
	tw = *(*int32)(unsafe.Add(a, uint32(a2)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+676)) = tw
	*(*int32)(unsafe.Add(a, uint32(c)+716)) = c + 560
	if tw == JB {
		goto w
	}
	tx = int32(uint32(tw)>>3) + 1
	ty = Fn19930(m, base.I64_extend_i32_u(tx))
	a = m.M
	auh = m.ExcPending
	if auh != 0 {
		goto a
	}
	if ty == 0 {
		goto ob
	}
	if tx != 0 {
		goto oc
	}
od:
	*(*int32)(unsafe.Add(a, uint32(c)+672)) = ty
	gz = *(*int32)(unsafe.Add(a, uint32(a2)+36))
	auj = *(*int32)(unsafe.Add(a, _consts[24]))
	if auj < gz {
		goto cS
	}
	mg = *(*int32)(unsafe.Add(a, _consts[25]))
	if mg == 0 {
		goto cS
	}
	auk = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, _consts[25])) = auk
	aul = 25704876
	JC = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = JC - 1
	aum = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[28])) = base.B2i32(JC <= aum)
	aun = *(*int32)(unsafe.Add(a, _consts[29]))
	if uint32(aun) < uint32(gz) {
		goto oe
	}
of:
	auo = 25704420
	aup = *(*int32)(unsafe.Add(a, _consts[30]))
	tA = aup + 1
	*(*int32)(unsafe.Add(a, _consts[30])) = tA
	auq = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(tA) <= uint32(auq) {
		mi = mg
		goto aU
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = tA
	mi = mg
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+736)) = mi
	auz = *(*int32)(unsafe.Add(a, _consts[32]))
	auA = *(*int32)(unsafe.Add(a, uint32(a2)+36))
	auB = base.I32_div_u_s(auz, auA)
	tC = auB + 1
	auC = *(*int32)(unsafe.Add(a, uint32(c)+676))
	if uint32(tC) <= uint32(auC) {
		goto og
	}
oh:
	if JA == 0 {
		goto oi
	}
oj:
	if mf == 0 {
		goto am
	}
	auI = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+17)))
	if auI != 0 {
		goto ok
	}
	auM = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	mn = *(*int32)(unsafe.Add(a, uint32(auM)+56))
	auN = int32(*(*uint8)(unsafe.Add(a, uint32(mn)+65)))
	auO = int32(*(*uint8)(unsafe.Add(a, uint32(mn)+64)))
	auP = int32(*(*uint8)(unsafe.Add(a, uint32(mn)+66)))
	auQ = int32(*(*uint8)(unsafe.Add(a, uint32(mn)+67)))
	if auN|auO|auP|auQ == 0 {
		goto am
	}
	Fn20324(m, c+664, 8633639, 0)
	a = m.M
	auR = m.ExcPending
	if auR != 0 {
		goto a
	}
am:
	mo = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	aU4 = *(*int64)(unsafe.Add(a, uint32(mo)+32))
	*(*int64)(unsafe.Add(a, uint32(mo)+32)) = aU4 & -2097153
	tO = *(*int32)(unsafe.Add(a, uint32(c)+680))
	if gy <= 0 {
		tQ = mo
		tR = tO
		goto cT
	}
	if tO == 0 {
		tQ = mo
		tR = tO
		goto cT
	}
	gB = j + aud*40
	mp = ih + 4
	tP = 1
ol:
	XT = 0
	*(*int64)(unsafe.Add(a, uint32(c)+744)) = XT
	dN = *(*int32)(unsafe.Add(a, uint32(mp)))
	if dN != 0 {
		goto om
	}
	zh = XT
on:
	au1 = int32(*(*uint8)(unsafe.Add(a, uint32(gB+17))))
	if au1&144 != 0 {
		goto oo
	}
	*(*int64)(unsafe.Add(a, uint32(gB))) = zh
	au3 = 4
	*(*uint16)(unsafe.Add(a, uint32(gB+16))) = uint16(au3)
op:
	JX = *(*int32)(unsafe.Add(a, uint32(c)+680))
	if tP < gy {
		goto oq
	}
or:
	au4 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	tQ = au4
	tR = JX
cT:
	*(*int64)(unsafe.Add(a, uint32(tQ)+32)) = aU3
	if mf == 0 {
		goto w
	}
	au5 = *(*int32)(unsafe.Add(a, uint32(c)+676))
	if au5 == 0 {
		goto w
	}
	if tR == 0 {
		goto w
	}
	dO = -1
os:
	dP = dO + 2
	JY = int32(1) << (uint(dP&7) % 32)
	JZ = int32(uint32(dP) >> 3)
	au6 = *(*int32)(unsafe.Add(a, uint32(c)+672))
	au7 = int32(*(*uint8)(unsafe.Add(a, uint32(JZ+au6))))
	if JY&au7 == 0 {
		goto ot
	}
ou:
	if 2 <= uint32(dP) {
		goto ov
	}
	J7 = 0
ow:
	if J7 != dP {
		goto an
	}
	avo = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+17)))
	if avo == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = dP
	Fn20324(m, c+664, 8937297, c+336)
	a = m.M
	avp = m.ExcPending
	if avp != 0 {
		goto a
	}
an:
	avq = *(*int32)(unsafe.Add(a, uint32(c)+676))
	if uint32(avq) < uint32(dO+3) {
		goto w
	}
	avr = *(*int32)(unsafe.Add(a, uint32(c)+680))
	if avr != 0 {
		dO = dO + 1
		goto os
	}
w:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+736))
	if dQ == 0 {
		goto aV
	}
	avt = *(*int32)(unsafe.Add(a, _consts[33]))
	if uint32(dQ) < uint32(avt) {
		goto cU
	}
	avu = *(*int32)(unsafe.Add(a, _consts[34]))
	if uint32(avu) <= uint32(dQ) {
		goto cU
	}
	avv = 25704872
	avw = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = avw
	*(*int32)(unsafe.Add(a, _consts[25])) = dQ
	avx = 25704420
	avy = *(*int32)(unsafe.Add(a, _consts[30]))
	J9 = 1
	*(*int32)(unsafe.Add(a, _consts[30])) = avy - J9
	avz = 25704876
	avA = *(*int32)(unsafe.Add(a, _consts[26]))
	Ka = avA + J9
	*(*int32)(unsafe.Add(a, _consts[26])) = Ka
	avB = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[28])) = base.B2i32(Ka < avB)
aV:
	tS = *(*int32)(unsafe.Add(a, uint32(c)+672))
	if tS != 0 {
		goto ox
	}
oy:
	tT = *(*int32)(unsafe.Add(a, uint32(c)+684))
	if tT == 0 {
		goto oz
	}
	Kb = *(*int32)(unsafe.Add(a, uint32(c)+716))
	if Kb == 0 {
		goto aW
	}
	awj = *(*int32)(unsafe.Add(a, uint32(c)+728))
	Kc = 0
	*(*uint8)(unsafe.Add(a, uint32(Kb+awj))) = uint8(Kc)
	awk = *(*int32)(unsafe.Add(a, uint32(c)+724))
	if awk == Kc {
		goto aW
	}
	awl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+733)))
	if awl&4 != 0 {
		goto aW
	}
	awm = Fn19946(m, s)
	a = m.M
	awn = m.ExcPending
	if awn != 0 {
		goto a
	}
	c5 = awm
x:
	tU = c4 + 40
	gC = *(*int32)(unsafe.Add(a, uint32(c)+688))
	awp = int32(*(*uint8)(unsafe.Add(a, uint32(c4+57))))
	if awp&144 != 0 {
		goto oA
	}
	awr = 1
	*(*uint16)(unsafe.Add(a, uint32(c4+56))) = uint16(awr)
oB:
	if tT != 0 {
		goto oC
	}
oD:
	awu = int32(*(*uint8)(unsafe.Add(a, uint32(c4+56))))
	if awu&2 == 0 {
		goto oE
	}
	awv = int32(*(*uint8)(unsafe.Add(a, uint32(c4+58))))
	if l == awv {
		bL = b
		cj = x
		bM = gC
		ck = j
		bN = f
		goto g
	}
	aww = Fn20065(m, tU, l)
	a = m.M
	awx = m.ExcPending
	if awx != 0 {
		goto a
	}
	bL = b
	cj = x
	bM = gC
	ck = j
	bN = f
	goto g
fW:
	atW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pg = 0
	*(*int64)(unsafe.Add(a, uint32(c)+584)) = pg
	*(*int64)(unsafe.Add(a, uint32(c)+576)) = pg
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = pg
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = pg
	atX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	atY = int32(*(*uint16)(unsafe.Add(a, uint32(atX)+52)))
	*(*uint16)(unsafe.Add(a, uint32(c)+580)) = uint16(atY)
	atZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = j + atZ*40
	at0 = *(*int32)(unsafe.Add(a, uint32(e)+96))
	tv = *(*int32)(unsafe.Add(a, uint32(at0+atW<<2)))
	at1 = *(*int32)(unsafe.Add(a, uint32(tv)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = at1
	at2 = *(*int32)(unsafe.Add(a, uint32(tv)+36))
	at3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	at4 = Fn20322(m, at2, at3, c+560, c+664, 1)
	a = m.M
	at5 = m.ExcPending
	if at5 != 0 {
		goto a
	}
	at6 = *(*int32)(unsafe.Add(a, uint32(c)+664))
	if at4|at6 != 0 {
		goto oF
	}
	Jx = 0
	*(*uint8)(unsafe.Add(a, uint32(tv)+2)) = uint8(Jx)
	y = e
	z = b
	A = c
	B = d
	C = x
	D = Jx
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
hm:
	atP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	atQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tu = j + atQ*40
	atR = int32(*(*uint8)(unsafe.Add(a, uint32(tu)+16)))
	if atR&16 == 0 {
		goto oG
	}
oH:
	atU = *(*int32)(unsafe.Add(a, uint32(tu)+8))
	aU2 = *(*int64)(unsafe.Add(a, uint32(j+atP*40)))
	Fn20321(m, atU, aU2)
	a = m.M
	atV = m.ExcPending
	if atV != 0 {
		goto a
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
fX:
	atC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ie = j + atC*40
	I1 = int32(*(*uint16)(unsafe.Add(a, uint32(ie)+16)))
	if I1&16 != 0 {
		goto oI
	}
	Jw = I1
oJ:
	if Jw&36864 != 0 {
		goto oK
	}
	atK = 1
	*(*uint16)(unsafe.Add(a, uint32(ie)+16)) = uint16(atK)
	ew = x
	ex = k
	goto o
fY:
	asV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	lR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	asW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lS = j + asW*40
	asX = int32(*(*uint8)(unsafe.Add(a, uint32(lS)+16)))
	if asX&16 == 0 {
		goto oL
	}
oM:
	H1 = j + asV*40
	if lR != 0 {
		goto oN
	}
oO:
	atA = *(*int32)(unsafe.Add(a, uint32(lS)+8))
	aU0 = *(*int64)(unsafe.Add(a, uint32(H1)))
	Fn20321(m, atA, aU0)
	a = m.M
	atB = m.ExcPending
	if atB != 0 {
		goto a
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
fZ:
	aso = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	asp = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if asp == 0 {
		goto cV
	}
	HO = *(*int32)(unsafe.Add(a, uint32(e)+208))
	if HO == 0 {
		goto cV
	}
	asq = *(*int32)(unsafe.Add(a, uint32(cw)+20))
	sF = HO
oP:
	asr = *(*int32)(unsafe.Add(a, uint32(sF)+24))
	if asr == asq {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	HP = *(*int32)(unsafe.Add(a, uint32(sF)+4))
	if HP != 0 {
		sF = HP
		goto oP
	}
cV:
	ass = *(*int32)(unsafe.Add(a, uint32(e)+216))
	ast = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if ass < ast {
		goto oQ
	}
	Fn19986(m, e, 8668479, 0)
	a = m.M
	asU = m.ExcPending
	if asU != 0 {
		goto a
	}
	V = e
	W = b
	X = c
	Y = d
	Z = 1
	aa = k
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
hn:
	ar8 = *(*int32)(unsafe.Add(a, uint32(e)+88))
	ar9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cv = ar8 + ar9*40
	asa = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+17)))
	if asa&144 != 0 {
		goto oR
	}
	asd = 4
	*(*uint16)(unsafe.Add(a, uint32(cv)+16)) = uint16(asd)
	HM = 1
oS:
	sE = *(*int32)(unsafe.Add(a, uint32(e)+208))
	ase = *(*int32)(unsafe.Add(a, uint32(sE)+12))
	asf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	HN = 40
	asg = *(*int32)(unsafe.Add(a, uint32(sE)+8))
	ash = *(*int32)(unsafe.Add(a, uint32(sE)+48))
	asi = *(*int32)(unsafe.Add(a, uint32(asg+ash*20)+4))
	h6 = ase + asf*HN + asi*HN
	if HM == 0 {
		goto oT
	}
	ask = *(*int32)(unsafe.Add(a, uint32(h6)+16))
	*(*int32)(unsafe.Add(a, uint32(cv)+16)) = ask
	aUT = *(*int64)(unsafe.Add(a, uint32(h6)+8))
	*(*int64)(unsafe.Add(a, uint32(cv)+8)) = aUT
	aUU = *(*int64)(unsafe.Add(a, uint32(h6)))
	*(*int64)(unsafe.Add(a, uint32(cv))) = aUU
	asl = int32(*(*uint8)(unsafe.Add(a, uint32(h6)+17)))
	if asl&32 != 0 {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	asm = int32(*(*uint16)(unsafe.Add(a, uint32(cv)+16)))
	asn = asm&36863 | 16384
	*(*uint16)(unsafe.Add(a, uint32(cv)+16)) = uint16(asn)
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
ho:
	ar6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ar6 != 0 {
		goto oU
	}
	XD = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	ar7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+34)))
	if ar7&8 != 0 {
		goto oV
	}
	aUS = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = aUS + XD
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
f4:
	ar5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ar5 != 0 {
		goto oW
	}
	aUN = *(*int64)(unsafe.Add(a, uint32(e)+64))
	if aUN != 0 {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	aUO = *(*int64)(unsafe.Add(a, uint32(d)+520))
	if aUO == 0 {
		ai = e
		aj = b
		ak = c
		al = d
		am = x
		an = k
		ao = j
		ah = f
		ap = l
		aq = w
		ar = n
		aB = i
		as = h
		at = v
		au = o
		aC = g
		av = p
		aw = q
		ax = r
		ay = s
		az = t
		aA = u
		goto d
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
hp:
	HH = *(*int32)(unsafe.Add(a, uint32(e)+208))
	if HH != 0 {
		goto oX
	}
	HJ = j
oY:
	arM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bT = HJ + arM*40
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(bT)+16)))
	if c1&36 != 0 {
		goto oZ
	}
	if c1&8 != 0 {
		goto o0
	}
	XB = 0
	if c1&18 == 0 {
		e2 = c1
		fO = XB
		goto G
	}
	arN = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	if arN == 0 {
		e2 = c1
		fO = XB
		goto G
	}
	arO = m.G0
	HK = 16
	h4 = arO - HK
	m.G0 = h4
	*(*int64)(unsafe.Add(a, uint32(h4)+8)) = 0
	arP = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	arQ = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	arR = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+18)))
	arS = Fn20109(m, arP, h4+8, arQ, arR)
	a = m.M
	aUH = *(*int64)(unsafe.Add(a, uint32(h4)+8))
	m.G0 = h4 + HK
	arT = int32(*(*uint16)(unsafe.Add(a, uint32(bT)+16)))
	e2 = arT
	fO = aUH
G:
	*(*int64)(unsafe.Add(a, uint32(bT))) = fO
	arU = e2&62016 | 4
	*(*uint16)(unsafe.Add(a, uint32(bT)+16)) = uint16(arU)
	arV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bU = j + arV*40
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(bU)+16)))
	if c2&36 != 0 {
		goto o1
	}
	if c2&8 != 0 {
		goto o2
	}
	XC = 0
	if c2&18 == 0 {
		gl = c2
		eA = XC
		goto U
	}
	arX = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	if arX == 0 {
		gl = c2
		eA = XC
		goto U
	}
	arY = m.G0
	HL = 16
	h5 = arY - HL
	m.G0 = h5
	*(*int64)(unsafe.Add(a, uint32(h5)+8)) = 0
	arZ = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	ar0 = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	ar1 = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+18)))
	ar2 = Fn20109(m, arZ, h5+8, ar0, ar1)
	a = m.M
	aUJ = *(*int64)(unsafe.Add(a, uint32(h5)+8))
	m.G0 = h5 + HL
	ar3 = int32(*(*uint16)(unsafe.Add(a, uint32(bU)+16)))
	gl = ar3
	eA = aUJ
U:
	*(*int64)(unsafe.Add(a, uint32(bU))) = eA
	ar4 = gl&62016 | 4
	*(*uint16)(unsafe.Add(a, uint32(bU)+16)) = uint16(ar4)
	aUK = *(*int64)(unsafe.Add(a, uint32(bT)))
	if eA <= aUK {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(bT))) = eA
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
f5:
	arK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	HG = j + arK*40
	XA = *(*int64)(unsafe.Add(a, uint32(HG)))
	if XA <= 0 {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	aUF = int64(*(*int32)(unsafe.Add(a, uint32(b)+12)))
	*(*int64)(unsafe.Add(a, uint32(HG))) = XA - aUF
	ai = e
	aj = b
	ak = c
	al = d
	am = x
	an = k
	ao = j
	ah = f
	ap = l
	aq = w
	ar = n
	aB = i
	as = h
	at = v
	au = o
	aC = g
	av = p
	aw = q
	ax = r
	ay = s
	az = t
	aA = u
	goto d
hq:
	arD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	HF = 40
	arE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	arF = *(*int32)(unsafe.Add(a, uint32(e)+88))
	arG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h3 = arF + arG*HF
	arH = int32(*(*uint8)(unsafe.Add(a, uint32(h3)+17)))
	if arH&144 != 0 {
		goto o3
	}
	arJ = 4
	*(*uint16)(unsafe.Add(a, uint32(h3)+16)) = uint16(arJ)
o4:
	zf = *(*int64)(unsafe.Add(a, uint32(j+arD*HF)))
	if zf <= 0 {
		goto o5
	}
	zg = *(*int64)(unsafe.Add(a, uint32(j+arE*40)))
	Xx = 0
	if Xx < zg {
		goto o6
	}
	Xy = Xx
o7:
	if zf^9223372036854775807 < zg {
		goto o8
	}
	Xz = Xy + zf
o9:
	*(*int64)(unsafe.Add(a, uint32(h3))) = Xz
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
f6:
	arC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	HE = j + arC*40
	ze = *(*int64)(unsafe.Add(a, uint32(HE)))
	if ze == 0 {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	if ze <= 0 {
		ai = e
		aj = b
		ak = c
		al = d
		am = x
		an = k
		ao = j
		ah = f
		ap = l
		aq = w
		ar = n
		aB = i
		as = h
		at = v
		au = o
		aC = g
		av = p
		aw = q
		ax = r
		ay = s
		az = t
		aA = u
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(HE))) = ze - 1
	ai = e
	aj = b
	ak = c
	al = d
	am = x
	an = k
	ao = j
	ah = f
	ap = l
	aq = w
	ar = n
	aB = i
	as = h
	at = v
	au = o
	aC = g
	av = p
	aw = q
	ax = r
	ay = s
	az = t
	aA = u
	goto d
f7:
	arB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	HD = j + arB*40
	Xv = *(*int64)(unsafe.Add(a, uint32(HD)))
	if Xv == int64(-9223372036854775807-1) {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	Xw = Xv - 1
	*(*int64)(unsafe.Add(a, uint32(HD))) = Xw
	if Xw == 0 {
		ai = e
		aj = b
		ak = c
		al = d
		am = x
		an = k
		ao = j
		ah = f
		ap = l
		aq = w
		ar = n
		aB = i
		as = h
		at = v
		au = o
		aC = g
		av = p
		aw = q
		ax = r
		ay = s
		az = t
		aA = u
		goto d
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
cW:
	ard = *(*int32)(unsafe.Add(a, uint32(b)+12))
	lG = j + ard*40
	are = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if lG == are {
		goto pa
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = lG
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(a6)+26)))
	if c0 == 0 {
		goto pb
	}
	Ho = *(*int32)(unsafe.Add(a, uint32(b)+8))
	sy = c0 & 3
	if sy == 0 {
		goto pc
	}
	sz = 40
	sA = j + (Ho*sz + c0*sz) - sz
	sB = a6 + c0<<2 + 24
	Hp = sy
pd:
	*(*int32)(unsafe.Add(a, uint32(sB))) = sA
	Hq = Hp - 1
	if Hq != 0 {
		sA = sA - 40
		sB = sB - 4
		Hp = Hq
		goto pd
	}
	lH = c0 - sy
pe:
	if uint32(c0) < 4 {
		lI = c0
		goto aX
	}
	Hr = 40
	gj = j + (lH*Hr + Ho*Hr) - 160
	gk = a6 + lH<<2
	Hs = lH + 4
pf:
	*(*int32)(unsafe.Add(a, uint32(gk+20))) = gj + 80
	*(*int32)(unsafe.Add(a, uint32(gk+24))) = gj + 120
	Ht = 16
	*(*int32)(unsafe.Add(a, uint32(gk+Ht))) = gj + 40
	*(*int32)(unsafe.Add(a, uint32(gk+12))) = gj
	Hu = 4
	Hv = Hs - Hu
	if Hu < Hv {
		gj = gj - 160
		gk = gk - Ht
		Hs = Hv
		goto pf
	}
	lI = c0
aX:
	arg = *(*int32)(unsafe.Add(a, uint32(lG)+12))
	*(*int32)(unsafe.Add(a, uint32(lG)+12)) = arg + 1
	Hw = 28
	arh = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	ari = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ari != 0 {
		goto pg
	}
	Hx = 16
ph:
	arj = *(*int32)(unsafe.Add(a, uint32(arh+Hx)))
	m.T0[arj].(func(*base.Module, int32, int32, int32))(m, a6, lI&65535, a6+Hw)
	a = m.M
	ark = m.ExcPending
	if ark != 0 {
		goto a
	}
	Hy = *(*int32)(unsafe.Add(a, uint32(a6)+20))
	if Hy == 0 {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	if 0 < Hy {
		goto pi
	}
	lK = k
pj:
	arr = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+25)))
	if arr != 0 {
		goto pk
	}
pl:
	lM = *(*int32)(unsafe.Add(a, uint32(a6)))
	arw = int32(*(*uint8)(unsafe.Add(a, uint32(lM)+17)))
	if arw&144 == 0 {
		goto pm
	}
pn:
	Fn20049(m, lM)
	a = m.M
	ary = m.ExcPending
	if ary != 0 {
		goto a
	}
	arz = *(*int32)(unsafe.Add(a, uint32(a6)))
	HC = arz
po:
	lN = 0
	*(*int32)(unsafe.Add(a, uint32(a6)+20)) = lN
	arA = 1
	*(*uint16)(unsafe.Add(a, uint32(HC)+16)) = uint16(arA)
	if lK == lN {
		y = e
		z = b
		A = c
		B = d
		C = lK
		D = lN
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	V = e
	W = b
	X = c
	Y = d
	Z = lK
	aa = lN
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
hr:
	Hm = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	Hn = (Hm<<2 + 32) & 524280
	bH = Fn19943(m, d, base.I64_extend_i32_u(Hn+40))
	a = m.M
	aq8 = m.ExcPending
	if aq8 != 0 {
		goto a
	}
	if bH == 0 {
		aF = e
		aG = b
		aH = c
		aD = d
		aI = k
		aJ = f
		aL = i
		aK = h
		aM = g
		goto e
	}
	lE = 0
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = lE
	lF = Hn + bH
	*(*int32)(unsafe.Add(a, uint32(lF)+24)) = lE
	*(*int32)(unsafe.Add(a, uint32(lF)+20)) = d
	aq9 = 1
	*(*uint16)(unsafe.Add(a, uint32(lF)+16)) = uint16(aq9)
	*(*int32)(unsafe.Add(a, uint32(bH))) = lF
	ara = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint16)(unsafe.Add(a, uint32(bH)+26)) = uint16(Hm)
	arb = base.I32_div_s(b-f, int32(20))
	*(*int32)(unsafe.Add(a, uint32(bH)+16)) = arb
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = ara
	*(*uint8)(unsafe.Add(a, uint32(bH)+25)) = uint8(lE)
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = e
	*(*uint8)(unsafe.Add(a, uint32(bH)+24)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(bH)+20)) = lE
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bH
	arc = 61605
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(arc)
	a6 = bH
	goto cW
ht:
	aqM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lB = j + aqM*40
	Hh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Hh != 0 {
		goto pp
	}
	aqW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aqX = Fn20303(m, lB, aqW)
	a = m.M
	aqY = m.ExcPending
	if aqY != 0 {
		goto a
	}
	cu = lB
	gi = aqX
pq:
	if gi != 0 {
		goto pr
	}
	aq4 = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+16)))
	if aq4&2 == 0 {
		goto ps
	}
	Hl = 0
	aq5 = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+18)))
	if l == aq5 {
		y = e
		z = b
		A = c
		B = d
		C = gi
		D = Hl
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	aq6 = Fn20065(m, cu, l)
	a = m.M
	aq7 = m.ExcPending
	if aq7 != 0 {
		goto a
	}
	y = e
	z = b
	A = c
	B = d
	C = gi
	D = Hl
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
fr:
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = -4294967296
	GZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if GZ <= 0 {
		lA = x
		pf = 0
		goto aY
	}
	G1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G3 = 0
	sl = G3
	sm = 4
	sn = t
	so = G3
	G4 = GZ
	sp = u
pt:
	if G2 == 12 {
		goto cX
	}
	if sl == G2 {
		goto cX
	}
	Hd = sn
	sv = so
	sw = G4
	He = sp
	e1 = 0
pu:
	Hf = sl + 1
	if Hf < sw {
		goto pv
	}
pw:
	if sv != 0 {
		goto px
	}
	Hg = 1
py:
	if Hg == 0 {
		goto cY
	}
	switch e1 {
	case 0:
		goto pz
	default:
		V = e
		W = b
		X = c
		Y = d
		Z = e1
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	case 5:
		goto cY
	}
fs:
	apf = *(*int32)(unsafe.Add(a, uint32(e)+88))
	apg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cZ = apf + apg*40
	aph = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+17)))
	if aph&144 != 0 {
		goto pA
	}
	apj = 4
	*(*uint16)(unsafe.Add(a, uint32(cZ)+16)) = uint16(apj)
pB:
	apk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	apl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Gv = *(*int32)(unsafe.Add(a, uint32(apk+apl<<4)+4))
	apm = *(*int32)(unsafe.Add(a, uint32(Gv)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(apm)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+5)))
	apn = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+17)))
	if uint32(apn) <= 2 {
		goto pC
	}
pD:
	bR = bo
cZ:
	Gx = 23768686
	apq = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+15)))
	if apq != 0 {
		lx = Gx
		goto c0
	}
	apr = *(*int32)(unsafe.Add(a, uint32(aE)))
	if apr == 25512936 {
		lx = Gx
		goto c0
	}
	aps = *(*int32)(unsafe.Add(a, uint32(aE)+184))
	lx = aps
c0:
	if bR != 5 {
		goto c1
	}
	if lx == 0 {
		goto pE
	}
	apt = Fn28022(m, lx)
	a = m.M
	if apt&1073741823 == 0 {
		goto pF
	}
	apu = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+13)))
	if apu != 0 {
		goto pG
	}
	apv = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+4)))
	if apv != 0 {
		goto c1
	}
	apw = *(*int32)(unsafe.Add(a, uint32(aE)+64))
	Gy = *(*int32)(unsafe.Add(a, uint32(apw)))
	apx = *(*int32)(unsafe.Add(a, uint32(Gy)))
	if apx < 2 {
		goto pH
	}
	apy = *(*int32)(unsafe.Add(a, uint32(Gy)+52))
	if apy == 0 {
		goto pI
	}
	if bo != 5 {
		si = 0
		goto aZ
	}
	b9 = bo
	bv = k
j:
	if bv != 0 {
		goto pJ
	}
	GT = b9
pK:
	GU = Fn20318(m, aE, GT)
	a = m.M
	aqj = m.ExcPending
	if aqj != 0 {
		goto a
	}
	aqk = 8706
	*(*uint16)(unsafe.Add(a, uint32(cZ)+16)) = uint16(aqk)
	if GU == 6 {
		goto pL
	}
	GW = *(*int32)(unsafe.Add(a, uint32(GU<<2)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(cZ)+8)) = GW
	aql = Fn28022(m, GW)
	a = m.M
	GX = aql & 1073741823
pM:
	GY = 1
	*(*uint8)(unsafe.Add(a, uint32(cZ)+18)) = uint8(GY)
	*(*int32)(unsafe.Add(a, uint32(cZ)+12)) = GX
	if l != GY {
		goto pN
	}
pO:
	if bv != 0 {
		goto pP
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = 0
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
ft:
	rE = 0
	rF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Fg != 0 {
		goto pQ
	}
	bQ = rE
pR:
	gf = 0
	amM = m.G0
	aO = amM - 160
	m.G0 = aO
	amN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+85)))
	if amN == gf {
		goto pS
	}
	amP = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if 2 <= amP {
		goto pT
	}
	rG = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if bQ == 0 {
		goto pU
	}
	rH = int32(*(*uint16)(unsafe.Add(a, uint32(bQ)+16)))
	if int64(1)<<(uint(base.I64_extend_i32_u(rH))%64)&1125899907104772 == 0 {
		goto pV
	}
	Fh = 514
	if rH&Fh != Fh {
		goto c2
	}
	amS = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+18)))
	if amS != 1 {
		goto c2
	}
	amT = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	rI = amT
	rJ = rG
c3:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = rJ&-8 | 6
	Fi = rI
pW:
	amX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+94)))
	Fj = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+94)) = uint8(Fj)
	Fk = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Fk | 6
	Xh = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = Xh&-485599760898 | 481036337665
	amY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Fl = amY + rF<<4
	aR = *(*int32)(unsafe.Add(a, uint32(Fl)+4))
	amZ = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	Fm = *(*int32)(unsafe.Add(a, uint32(amZ)))
	am0 = int32(*(*uint8)(unsafe.Add(a, uint32(Fm)+12)))
	if am0 == Fj {
		goto pX
	}
	Fn = gf
pY:
	lf = *(*int32)(unsafe.Add(a, uint32(Fl)))
	aUu = *(*int64)(unsafe.Add(a, uint32(d)+112))
	aUv = *(*int64)(unsafe.Add(a, uint32(d)+104))
	Fn19950(m, 8, aO+144)
	a = m.M
	am2 = m.ExcPending
	if am2 != 0 {
		goto a
	}
	aUw = *(*int64)(unsafe.Add(a, uint32(aO)+144))
	*(*int64)(unsafe.Add(a, uint32(aO)+80)) = aUw
	lg = Fn19949(m, 42, aO+96, 8416804, aO+80)
	a = m.M
	am3 = m.ExcPending
	if am3 != 0 {
		goto a
	}
	Fo = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(aO)+68)) = lg
	*(*int32)(unsafe.Add(a, uint32(aO)+64)) = Fi
	Fp = Fn20382(m, d, n, 8569393, aO - -64)
	a = m.M
	am4 = m.ExcPending
	if am4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = rG
	if Fp != 0 {
		bi = Fp
		a3 = gf
		goto f
	}
	lh = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	am5 = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(lh)+4)) = am5
	am6 = *(*int32)(unsafe.Add(a, uint32(lh)+36))
	am7 = *(*int32)(unsafe.Add(a, uint32(lh)+40))
	Fq = am6 - am7
	Fr = int32(*(*uint8)(unsafe.Add(a, uint32(lh)+22)))
	if Fr < Fq {
		goto pZ
	}
	gg = Fr
p0:
	rK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bh = rK + Fo<<4
	aY = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if bQ != 0 {
		goto p1
	}
	rU = gg
	FK = rK
	ll = 33
p2:
	FL = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	anC = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(FL)+4)) = anC
	anD = *(*int32)(unsafe.Add(a, uint32(FL)))
	lm = *(*int32)(unsafe.Add(a, uint32(anD)+228))
	anE = *(*int32)(unsafe.Add(a, uint32(FK+rF<<4)+12))
	ln = *(*int32)(unsafe.Add(a, uint32(anE)+80))
	*(*int32)(unsafe.Add(a, uint32(lm)+24)) = ln
	anF = *(*int32)(unsafe.Add(a, _consts[36]))
	anG = *(*int32)(unsafe.Add(a, uint32(lm)+52))
	if ln < 0 {
		goto p3
	}
	FM = ln
p4:
	m.T0[anF].(func(*base.Module, int32, int32))(m, anG, FM)
	a = m.M
	anJ = m.ExcPending
	if anJ != 0 {
		goto a
	}
	FN = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	anK = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(FN)+4)) = anK
	anL = *(*int32)(unsafe.Add(a, uint32(FN)))
	lo = *(*int32)(unsafe.Add(a, uint32(anL)+228))
	rV = *(*int32)(unsafe.Add(a, uint32(lo)+24))
	if rV < 0 {
		goto p5
	}
	rW = rV
p6:
	anO = *(*int32)(unsafe.Add(a, uint32(aY)))
	FO = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(FO)))
	FP = *(*int32)(unsafe.Add(a, uint32(lo)+28))
	if FP < rW {
		goto p7
	}
	hT = FP
p8:
	if hT != 0 {
		goto p9
	}
qa:
	*(*int32)(unsafe.Add(a, uint32(FO)+4)) = anO
	rY = 1
	FR = 0
	lp = ll & 7
	if lp == rY {
		goto qb
	}
	FT = 0
	anR = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+12)))
	if anR != 0 {
		rZ = FT
		r0 = rY
		r1 = FR
		r2 = gf
		r3 = FT
		goto c4
	}
	if ll&8 != 0 {
		goto qc
	}
	lq = 2
qd:
	if ll&16 != 0 {
		goto qe
	}
	FU = lq << 2
qf:
	anS = base.B2i32(2 < uint32(lp))
	if 2 < uint32(lp) {
		goto qg
	}
	FV = 0
qh:
	rZ = lq
	r0 = 0
	r1 = anS
	r2 = FU | FV
	r3 = base.B2i32(lp == 4)
c4:
	*(*uint8)(unsafe.Add(a, uint32(cY)+11)) = uint8(r2)
	*(*uint8)(unsafe.Add(a, uint32(cY)+10)) = uint8(rZ)
	*(*uint8)(unsafe.Add(a, uint32(cY)+9)) = uint8(r3)
	*(*uint8)(unsafe.Add(a, uint32(cY)+8)) = uint8(r1)
	*(*uint8)(unsafe.Add(a, uint32(cY)+7)) = uint8(r0)
	anT = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+21)))
	anU = anT & 254
	*(*uint8)(unsafe.Add(a, uint32(cY)+21)) = uint8(anU)
	FW = Fn20383(m, d, n, 9074716)
	a = m.M
	anV = m.ExcPending
	if anV != 0 {
		goto a
	}
	if FW != 0 {
		bi = FW
		a3 = bh
		goto f
	}
	anW = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+9)))
	if anW != 0 {
		goto c5
	}
	FX = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+8)))
	if FX == 0 {
		goto c5
	}
	FY = 0
	if base.B2i32(bQ == FY)&base.B2i32(FX == 1) == FY {
		goto qi
	}
c5:
	if bQ != 0 {
		goto qj
	}
	FZ = 2
qk:
	anX = Fn20005(m, aR, FZ, 0)
	a = m.M
	anY = m.ExcPending
	if anY != 0 {
		goto a
	}
	r4 = anX
ql:
	if r4 != 0 {
		bi = r4
		a3 = bh
		goto f
	}
	F1 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	an4 = *(*int32)(unsafe.Add(a, uint32(F1)))
	r5 = an4
	hV = F1
c6:
	if bQ != 0 {
		ls = hV
		goto a0
	}
	an5 = int32(*(*uint8)(unsafe.Add(a, uint32(r5)+5)))
	if an5 != 5 {
		ls = hV
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = 0
	ls = hV
a0:
	r6 = 7
	an6 = *(*int32)(unsafe.Add(a, uint32(ls)+36))
	an7 = Fn20006(m, aY, an6, rU, 0)
	a = m.M
	an8 = m.ExcPending
	if an8 != 0 {
		goto a
	}
	if an7 != 0 {
		bi = r6
		a3 = bh
		goto f
	}
	if Fn != 0 {
		goto qm
	}
qn:
	aoc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aoc != 0 {
		bi = r6
		a3 = bh
		goto f
	}
	F2 = int32(*(*int8)(unsafe.Add(a, uint32(d)+90)))
	if 0 <= F2 {
		hW = F2
		goto c7
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	aod = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(r7)+4)) = aod
	F3 = 0
	aoe = int32(*(*uint8)(unsafe.Add(a, uint32(r7)+17)))
	if aoe == F3 {
		hW = F3
		goto c7
	}
	aof = int32(*(*uint8)(unsafe.Add(a, uint32(r7)+18)))
	if aof != 0 {
		goto qo
	}
	F4 = 1
qp:
	hW = F4
c7:
	hX = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	aog = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(hX)+4)) = aog
	aoh = int32(*(*uint8)(unsafe.Add(a, uint32(hX)+24)))
	if aoh&2 != 0 {
		goto qq
	}
qr:
	*(*uint8)(unsafe.Add(a, uint32(hX)+18)) = uint8(base.B2i32(hW == 2))
	*(*uint8)(unsafe.Add(a, uint32(hX)+17)) = uint8(base.B2i32(hW != 0))
qs:
	*(*uint8)(unsafe.Add(a, uint32(d)+180)) = uint8(Fo)
	*(*int32)(unsafe.Add(a, uint32(aO)+48)) = lf
	F5 = Fn20382(m, d, n, 9208274, aO+48)
	a = m.M
	aoj = m.ExcPending
	if aoj != 0 {
		goto a
	}
	if F5 != 0 {
		bi = F5
		a3 = bh
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+32)) = lf
	F6 = Fn20382(m, d, n, 9260622, aO+32)
	a = m.M
	aok = m.ExcPending
	if aok != 0 {
		goto a
	}
	if F6 != 0 {
		bi = F6
		a3 = bh
		goto f
	}
	aol = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+180)) = uint8(aol)
	*(*int32)(unsafe.Add(a, uint32(aO)+24)) = lg
	*(*int32)(unsafe.Add(a, uint32(aO)+20)) = lf
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = lg
	F7 = Fn20382(m, d, n, 9208137, aO+16)
	a = m.M
	aom = m.ExcPending
	if aom != 0 {
		goto a
	}
	aon = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aon & -5
	if F7 != 0 {
		bi = F7
		a3 = bh
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = lf
	*(*int32)(unsafe.Add(a, uint32(aO))) = lg
	F8 = Fn20382(m, d, n, 9250034, aO)
	a = m.M
	aoo = m.ExcPending
	if aoo != 0 {
		goto a
	}
	if F8 != 0 {
		bi = F8
		a3 = bh
		goto f
	}
	lt = -2
qt:
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(lt)+uint32(_consts[37]))))
	F9 = aO + 152
	r9 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	aop = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(r9)+4)) = aop
	if r8 == 15 {
		goto qu
	}
	aot = *(*int32)(unsafe.Add(a, uint32(r9)+12))
	aou = *(*int32)(unsafe.Add(a, uint32(aot)+56))
	sa = *(*int32)(unsafe.Add(a, uint32(aou+r8<<2+36)))
	Ga = 8
	*(*int32)(unsafe.Add(a, uint32(F9))) = int32(uint32((sa^base.I32_rotr(sa, int32(16)))&-16711936)>>(uint(Ga)%32)) ^ base.I32_rotr(sa, Ga)
qv:
	aov = *(*int32)(unsafe.Add(a, uint32(aO)+152))
	aow = int32(*(*uint8)(unsafe.Add(a, uint32(lt)+uint32(_consts[38]))))
	Gb = Fn20010(m, aY, r8, aov+aow)
	a = m.M
	aox = m.ExcPending
	if aox != 0 {
		goto a
	}
	if Gb != 0 {
		bi = Gb
		a3 = bh
		goto f
	}
	Gc = lt + 2
	if uint32(Gc) <= 7 {
		lt = Gc
		goto qt
	}
	if bQ != 0 {
		goto qw
	}
	lu = m.G0
	bn = lu + -64
	m.G0 = bn
	Gd = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	aoA = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(Gd)+4)) = aoA
	sb = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	aoB = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(sb)+4)) = aoB
	aoC = *(*int32)(unsafe.Add(a, uint32(Gd)))
	Ge = *(*int32)(unsafe.Add(a, uint32(aoC)+64))
	Gf = *(*int32)(unsafe.Add(a, uint32(Ge)))
	if Gf == 0 {
		goto c8
	}
	aUB = int64(*(*uint32)(unsafe.Add(a, uint32(sb)+48)))
	aUC = int64(*(*int32)(unsafe.Add(a, uint32(sb)+36)))
	*(*int64)(unsafe.Add(a, uint32(bn)+8)) = aUB * aUC
	aoD = *(*int32)(unsafe.Add(a, uint32(Gf)+40))
	sc = m.T0[aoD].(func(*base.Module, int32, int32, int32) int32)(m, Ge, 11, lu+-56)
	a = m.M
	aoE = m.ExcPending
	if aoE != 0 {
		goto a
	}
	if sc == 12 {
		goto c8
	}
	if sc != 0 {
		hZ = sc
		goto a1
	}
c8:
	hk = 0
	*(*int64)(unsafe.Add(a, uint32(bn)+24)) = hk
	*(*int64)(unsafe.Add(a, uint32(bn)+16)) = hk
	*(*int64)(unsafe.Add(a, uint32(bn)+32)) = hk
	*(*int32)(unsafe.Add(a, uint32(bn)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(bn)+48)) = hk
	*(*int64)(unsafe.Add(a, uint32(bn)+40)) = hk
	*(*int64)(unsafe.Add(a, uint32(bn)+8)) = hk
	*(*int32)(unsafe.Add(a, uint32(bn)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(bn)+36)) = aY
	aoF = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(bn)+32)) = aoF
	aoG = Fn20004(m, lu+-56, 2147483647)
	a = m.M
	aoH = m.ExcPending
	if aoH != 0 {
		goto a
	}
	sd = Fn20038(m, lu+-56)
	a = m.M
	aoI = m.ExcPending
	if aoI != 0 {
		goto a
	}
	if sd == 0 {
		goto qx
	}
	aoL = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	aoM = *(*int32)(unsafe.Add(a, uint32(aoL)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(aoM)))
	aoN = int32(*(*uint8)(unsafe.Add(a, uint32(hY)+12)))
	if aoN != 0 {
		hZ = sd
		goto a1
	}
	aoO = *(*int32)(unsafe.Add(a, uint32(hY)+108))
	*(*int32)(unsafe.Add(a, uint32(hY)+108)) = aoO + 1
	Gh = *(*int32)(unsafe.Add(a, uint32(hY)+96))
	if Gh != 0 {
		goto qy
	}
qz:
	aoP = *(*int32)(unsafe.Add(a, uint32(hY)+228))
	Fn20185(m, aoP, 0)
	a = m.M
	aoQ = m.ExcPending
	if aoQ != 0 {
		goto a
	}
	hZ = sd
a1:
	m.G0 = bn - -64
	if hZ != 0 {
		bi = hZ
		a3 = bh
		goto f
	}
	Gj = Fn20385(m, aY)
	a = m.M
	aoR = m.ExcPending
	if aoR != 0 {
		goto a
	}
	if Gj != 0 {
		bi = Gj
		a3 = bh
		goto f
	}
	sf = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	aoS = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(sf)+4)) = aoS
	aoT = int32(*(*uint8)(unsafe.Add(a, uint32(sf)+17)))
	if aoT != 0 {
		goto qA
	}
	lv = 0
qB:
	h0 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	aoV = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(h0)+4)) = aoV
	aoW = int32(*(*uint8)(unsafe.Add(a, uint32(h0)+24)))
	if aoW&2 != 0 {
		goto qC
	}
qD:
	*(*uint8)(unsafe.Add(a, uint32(h0)+18)) = uint8(base.B2i32(lv == 2))
	*(*uint8)(unsafe.Add(a, uint32(h0)+17)) = uint8(base.B2i32(lv != 0))
qE:
	lw = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	aoY = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(lw)+4)) = aoY
	Gl = *(*int32)(unsafe.Add(a, uint32(lw)+36))
	aoZ = *(*int32)(unsafe.Add(a, uint32(lw)+40))
	Gm = Gl - aoZ
	Gn = int32(*(*uint8)(unsafe.Add(a, uint32(lw)+22)))
	if Gn < Gm {
		goto qF
	}
	Go = Gn
qG:
	ao0 = Fn20006(m, aR, Gl, Go, 1)
	a = m.M
	ao1 = m.ExcPending
	if ao1 != 0 {
		goto a
	}
	bi = ao0
	a3 = bh
f:
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = aUu
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = aUv
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = Xh
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Fk
	Gp = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+180)) = uint8(Gp)
	*(*uint8)(unsafe.Add(a, uint32(d)+94)) = uint8(amX)
	b8 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	*(*uint8)(unsafe.Add(a, uint32(b8)+22)) = uint8(Gp)
	ao3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = ao3
	Gq = *(*int32)(unsafe.Add(a, uint32(b8)+40))
	Gr = *(*int32)(unsafe.Add(a, uint32(b8)+36))
	if Gq&Gr == -1 {
		goto c9
	}
	ao4 = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+24)))
	if ao4&2 != 0 {
		goto c9
	}
	ao5 = *(*int32)(unsafe.Add(a, uint32(b8)))
	Gs = Gr - Gq
	Gt = 0
	if Gt < Gs {
		goto qH
	}
	sg = Gt
qI:
	ao6 = Fn20184(m, ao5, b8+36, sg)
	a = m.M
	ao7 = m.ExcPending
	if ao7 != 0 {
		goto a
	}
	ao8 = *(*int32)(unsafe.Add(a, uint32(b8)+36))
	*(*int32)(unsafe.Add(a, uint32(b8)+40)) = ao8 - sg&65535
	ao9 = int32(*(*uint16)(unsafe.Add(a, uint32(b8)+24)))
	apa = ao9 | 2
	*(*uint16)(unsafe.Add(a, uint32(b8)+24)) = uint16(apa)
c9:
	apb = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+85)) = uint8(apb)
	if a3 != 0 {
		goto qJ
	}
qK:
	Fn20011(m, d)
	a = m.M
	ape = m.ExcPending
	if ape != 0 {
		goto a
	}
	gh = bi
a2:
	m.G0 = aO + 160
	if gh == 0 {
		y = e
		z = b
		A = c
		B = d
		C = gh
		D = rE
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	V = e
	W = b
	X = c
	Y = d
	Z = gh
	aa = rE
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
f8:
	amf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	amg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	EO = *(*int32)(unsafe.Add(a, uint32(amf+amg<<4)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(EO)+4))
	amh = *(*int32)(unsafe.Add(a, uint32(EO)))
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = amh
	ami = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+17)))
	if ami == 0 {
		goto qL
	}
	amj = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	amk = *(*int32)(unsafe.Add(a, uint32(amj)+56))
	rA = *(*int32)(unsafe.Add(a, uint32(amk)+36))
	EP = 8
	lc = int32(uint32((rA^base.I32_rotr(rA, int32(16)))&-16711936)>>(uint(EP)%32)) ^ base.I32_rotr(rA, EP)
	aml = *(*int32)(unsafe.Add(a, uint32(bG)+40))
	ld = base.I32_div_u_s(aml, int32(5))
	EQ = *(*int32)(unsafe.Add(a, _consts[32]))
	dC = *(*int32)(unsafe.Add(a, uint32(bG)+48))
	if uint32(dC) <= 1 {
		goto qM
	}
	ER = 2
	amo = *(*int32)(unsafe.Add(a, uint32(bG)+36))
	ES = base.I32_div_u_s(EQ, amo)
	ET = dC - ER
	EU = 1
	EV = ld + EU
	amp = base.I32_rem_u_s(ET, EV)
	EW = ET - amp
	if ES == EW+EU {
		goto qN
	}
	EX = ER
qO:
	EY = EX + EW
	rB = ES
	EZ = EV
qP:
	amq = base.I32_div_u_s(ld-dC+lc+EY, ld)
	E0 = dC - (lc + amq)
	rC = rB + 1
	cX = E0 - base.B2i32(uint32(rC) < uint32(dC))&base.B2i32(uint32(E0) < uint32(rC))
da:
	if 2 <= uint32(cX) {
		goto qQ
	}
	E5 = 0
qR:
	E6 = cX - 1
	if cX == E5 {
		cX = E6
		goto da
	}
	if cX == rC {
		cX = E6
		goto da
	}
	if base.B2i32(uint32(cX) <= uint32(dC))&base.B2i32(uint32(lc) < uint32(dC)) == 0 {
		goto qS
	}
	if lc == 0 {
		goto qT
	}
	E8 = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	if E8 == 0 {
		goto db
	}
	E9 = 0
	Fa = Fn20035(m, E8, E9, E9)
	a = m.M
	amt = m.ExcPending
	if amt != 0 {
		goto a
	}
	if Fa != 0 {
		eZ = Fa
		goto dc
	}
	Fb = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	if Fb == 0 {
		goto db
	}
	le = Fb
qU:
	amu = int32(*(*uint8)(unsafe.Add(a, uint32(le)+1)))
	amv = amu & 251
	*(*uint8)(unsafe.Add(a, uint32(le)+1)) = uint8(amv)
	Fc = *(*int32)(unsafe.Add(a, uint32(le)+24))
	if Fc != 0 {
		le = Fc
		goto qU
	}
db:
	Fd = Fn20036(m, bG, cX, dC, 0)
	a = m.M
	amw = m.ExcPending
	if amw != 0 {
		goto a
	}
	if Fd != 0 {
		eZ = Fd
		goto dc
	}
	amx = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	ge = *(*int32)(unsafe.Add(a, uint32(amx)+72))
	hQ = *(*int32)(unsafe.Add(a, uint32(ge)+20))
	amy = int32(*(*uint8)(unsafe.Add(a, uint32(ge)+28)))
	if amy&4 == 0 {
		goto dd
	}
	amz = *(*int32)(unsafe.Add(a, uint32(hQ)+28))
	amA = *(*int32)(unsafe.Add(a, uint32(ge)+24))
	if uint32(amz) < uint32(amA) {
		goto dd
	}
	amB = *(*int32)(unsafe.Add(a, uint32(hQ)+104))
	if amB == 0 {
		goto qV
	}
	amC = Fn20013(m, ge)
	a = m.M
	amD = m.ExcPending
	if amD != 0 {
		goto a
	}
	hR = amC
ao:
	amK = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	amL = *(*int32)(unsafe.Add(a, uint32(amK)+56))
	rD = *(*int32)(unsafe.Add(a, uint32(bG)+48))
	Ff = 8
	*(*int32)(unsafe.Add(a, uint32(amL)+28)) = int32(uint32((rD^base.I32_rotr(rD, int32(16)))&-16711936)>>(uint(Ff)%32)) ^ base.I32_rotr(rD, Ff)
	eZ = hR
dc:
	if eZ == 101 {
		goto qW
	}
	if eZ == 0 {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = eZ
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	V = e
	W = b
	X = c
	Y = d
	Z = eZ
	aa = eZ
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
hu:
	al8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if al8 == 0 {
		goto qX
	}
	amc = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	amd = int32(*(*uint16)(unsafe.Add(a, uint32(e)+152)))
	ame = (amc+1)&3 | amd&65532
	*(*uint16)(unsafe.Add(a, uint32(e)+152)) = uint16(ame)
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
hv:
	al3 = *(*int32)(unsafe.Add(a, uint32(e)+96))
	al4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	al5 = *(*int32)(unsafe.Add(a, uint32(al3+al4<<2)))
	EL = *(*int32)(unsafe.Add(a, uint32(al5)+36))
	al6 = int32(*(*uint8)(unsafe.Add(a, uint32(EL)+1)))
	al7 = al6 | 64
	*(*uint8)(unsafe.Add(a, uint32(EL)+1)) = uint8(al7)
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
hw:
	alY = *(*int32)(unsafe.Add(a, uint32(e)+96))
	alZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	al0 = *(*int32)(unsafe.Add(a, uint32(alY+alZ<<2)))
	EK = *(*int32)(unsafe.Add(a, uint32(al0)+36))
	al1 = int32(*(*uint8)(unsafe.Add(a, uint32(EK)+1)))
	al2 = al1 & 191
	*(*uint8)(unsafe.Add(a, uint32(EK)+1)) = uint8(al2)
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
hx:
	EC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if EC == 0 {
		goto qY
	}
qZ:
	dz = 0
	alr = *(*int32)(unsafe.Add(a, uint32(d)+16))
	als = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(alr+als<<4)+4))
	alt = int32(*(*uint8)(unsafe.Add(a, uint32(eY)+9)))
	if alt == dz {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = dz
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	rv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	alu = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = alu
	alv = *(*int32)(unsafe.Add(a, uint32(dA)+80))
	if eY != alv {
		goto q0
	}
q1:
	rw = EC + 1
	rx = *(*int32)(unsafe.Add(a, uint32(dA)+76))
	if rx != 0 {
		goto q2
	}
q3:
	alE = *(*int32)(unsafe.Add(a, _consts[39]))
	if alE != 0 {
		goto q4
	}
	alS = *(*int32)(unsafe.Add(a, _consts[40]))
	EH = m.T0[alS].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	alT = m.ExcPending
	if alT != 0 {
		goto a
	}
	if EH != 0 {
		dB = EH
		goto a3
	}
	V = e
	W = b
	X = c
	Y = d
	Z = 7
	aa = dz
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
hy:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(d)+384))
	if eV <= 0 {
		goto de
	}
	ak2 = *(*int32)(unsafe.Add(a, uint32(d)+408))
	if ak2 != 0 {
		goto de
	}
	ru = 6
q5:
	if bF == 0 {
		gc = ru
		goto a4
	}
	eX = ru
H:
	alo = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	Fn20295(m, e, alo)
	a = m.M
	alp = m.ExcPending
	if alp != 0 {
		goto a
	}
	gc = eX
a4:
	if gc != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = gc
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	y = e
	z = b
	A = c
	B = d
	C = gc
	D = 0
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
hz:
	jT = 0
	*(*int64)(unsafe.Add(a, uint32(c)+576)) = jT
	*(*int64)(unsafe.Add(a, uint32(c)+592)) = jT
	*(*int64)(unsafe.Add(a, uint32(c)+584)) = jT
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = jT
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = jT
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = d
	akn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kY = j + akn*40
	ra = *(*int32)(unsafe.Add(a, uint32(kY)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = ra
	aUq = *(*int64)(unsafe.Add(a, uint32(kY)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = aUq
	aUr = *(*int64)(unsafe.Add(a, uint32(kY)))
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = aUr
	kZ = ra & -4097
	*(*uint16)(unsafe.Add(a, uint32(c)+576)) = uint16(kZ)
	rb = 0
	if ra&18 == rb {
		k0 = kZ
		k1 = rb
		goto df
	}
	ako = int32(*(*uint8)(unsafe.Add(a, uint32(kY)+17)))
	if ako&32 != 0 {
		k0 = kZ
		k1 = rb
		goto df
	}
	akp = kZ | 16384
	*(*uint16)(unsafe.Add(a, uint32(c)+576)) = uint16(akp)
	akq = Fn20060(m, c+560)
	a = m.M
	akr = m.ExcPending
	if akr != 0 {
		goto a
	}
	aks = int32(*(*uint16)(unsafe.Add(a, uint32(c)+576)))
	k0 = aks
	k1 = akq
df:
	DZ = 514
	if k0&DZ != DZ {
		goto dg
	}
	akt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+578)))
	if akt != 1 {
		goto dg
	}
	aku = *(*int32)(unsafe.Add(a, uint32(c)+568))
	rc = aku
q6:
	if rc == 0 {
		hO = k1
		goto a5
	}
	akx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D0 = 0
	aky = m.G0
	k2 = aky - 16
	m.G0 = k2
	akz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	akA = *(*int32)(unsafe.Add(a, uint32(akz+akx<<4)))
	k3 = Fn20122(m, d, rc, akA)
	a = m.M
	akB = *(*int32)(unsafe.Add(a, uint32(k3)+48))
	k4 = *(*int32)(unsafe.Add(a, uint32(akB)))
	D1 = int32(*(*uint8)(unsafe.Add(a, uint32(k4))))
	if D1 != 0 {
		goto q7
	}
	re = D0
q8:
	D6 = *(*int32)(unsafe.Add(a, uint32(d)+400))
	if D6 != 0 {
		goto q9
	}
	D8 = d + 392
	D9 = d + 396
ra:
	Ea = 25704900
	Eb = *(*int32)(unsafe.Add(a, uint32(D8)))
	if Eb == 0 {
		ri = Ea
		goto a6
	}
	Ec = D9
	Ed = Eb
rb:
	k5 = *(*int32)(unsafe.Add(a, uint32(Ec)))
	akE = *(*int32)(unsafe.Add(a, uint32(k5)+16))
	if re != akE {
		goto dh
	}
	akF = *(*int32)(unsafe.Add(a, uint32(k5)+12))
	rf = k4
	rg = akF
rc:
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(rg))))
	Ee = int32(*(*uint8)(unsafe.Add(a, uint32(rf))))
	if rh == Ee {
		goto rd
	}
	akG = int32(*(*uint8)(unsafe.Add(a, uint32(rh)+uint32(_consts[23]))))
	akH = int32(*(*uint8)(unsafe.Add(a, uint32(Ee)+uint32(_consts[23]))))
	if akG != akH {
		goto dh
	}
re:
	Ef = 1
	rf = rf + Ef
	rg = rg + Ef
	goto rc
hA:
	q6 = *(*int32)(unsafe.Add(a, uint32(d)+204))
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = q6 + 1
	aj5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aj6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aj7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aj8 = *(*int32)(unsafe.Add(a, uint32(aj6+aj7<<4)))
	b6 = Fn20122(m, d, aj5, aj8)
	a = m.M
	if b6 == 0 {
		goto a7
	}
	aj9 = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+43)))
	if aj9 != 1 {
		goto a7
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(b6)+52))
	if q7 == 0 {
		goto a7
	}
	q8 = q7
rf:
	aka = *(*int32)(unsafe.Add(a, uint32(q8)+8))
	akb = *(*int32)(unsafe.Add(a, uint32(aka)+4))
	if 0 < akb {
		goto rg
	}
	DP = *(*int32)(unsafe.Add(a, uint32(q8)+24))
	if DP != 0 {
		q8 = DP
		goto rf
	}
	DQ = 0
	*(*int32)(unsafe.Add(a, uint32(b6)+52)) = DQ
	eT = q7
	DR = DQ
rh:
	DS = *(*int32)(unsafe.Add(a, uint32(eT)+24))
	q9 = *(*int32)(unsafe.Add(a, uint32(eT)))
	if d == q9 {
		goto ri
	}
	akc = *(*int32)(unsafe.Add(a, uint32(q9)+412))
	*(*int32)(unsafe.Add(a, uint32(q9)+412)) = eT
	ga = DR
	DT = akc
rj:
	*(*int32)(unsafe.Add(a, uint32(eT)+24)) = DT
	if DS != 0 {
		eT = DS
		DR = ga
		goto rh
	}
	akd = *(*int32)(unsafe.Add(a, uint32(ga)+4))
	DU = *(*int32)(unsafe.Add(a, uint32(akd)))
	DV = *(*int32)(unsafe.Add(a, uint32(DU)+20))
	if DV == 0 {
		goto rk
	}
	DW = DV
rl:
	akf = *(*int32)(unsafe.Add(a, uint32(b6)+24))
	*(*int32)(unsafe.Add(a, uint32(b6)+24)) = akf + 1
	akg = *(*int32)(unsafe.Add(a, uint32(ga)+8))
	kX = m.T0[DW].(func(*base.Module, int32) int32)(m, akg)
	a = m.M
	akh = m.ExcPending
	if akh != 0 {
		goto a
	}
	if kX == 0 {
		goto rm
	}
rn:
	akj = *(*int32)(unsafe.Add(a, uint32(d)+528))
	if akj == 0 {
		goto ro
	}
rp:
	Fn19920(m, d, b6)
	a = m.M
	akl = m.ExcPending
	if akl != 0 {
		goto a
	}
rq:
	akm = *(*int32)(unsafe.Add(a, uint32(d)+204))
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = akm - 1
	if kX != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = kX
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	y = e
	z = b
	A = c
	B = d
	C = kX
	D = 0
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
hB:
	ajL = *(*int32)(unsafe.Add(a, uint32(e)+96))
	ajM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q2 = *(*int32)(unsafe.Add(a, uint32(ajL+ajM<<2)))
	if q2 == 0 {
		goto di
	}
	ajN = int32(*(*uint8)(unsafe.Add(a, uint32(q2))))
	if ajN != 2 {
		goto di
	}
	ajO = *(*int32)(unsafe.Add(a, uint32(q2)+36))
	ajP = *(*int32)(unsafe.Add(a, uint32(ajO)))
	ajQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ajR = *(*int32)(unsafe.Add(a, uint32(ajQ)+8))
	if ajP == ajR {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
di:
	DM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = DM
	DN = 6
	ajS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eS = *(*int32)(unsafe.Add(a, uint32(ajS)+8))
	if eS == DM {
		V = e
		W = b
		X = c
		Y = d
		Z = DN
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(eS)))
	if q3 == 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = DN
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	ajT = *(*int32)(unsafe.Add(a, uint32(q3)+24))
	q4 = m.T0[ajT].(func(*base.Module, int32, int32) int32)(m, eS, c+560)
	a = m.M
	ajU = m.ExcPending
	if ajU != 0 {
		goto a
	}
	Fn20295(m, e, eS)
	a = m.M
	ajV = m.ExcPending
	if ajV != 0 {
		goto a
	}
	if q4 != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = q4
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	ajW = *(*int32)(unsafe.Add(a, uint32(c)+560))
	*(*int32)(unsafe.Add(a, uint32(ajW))) = eS
	q5 = 0
	ajX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	DO = Fn20317(m, e, ajX, q5, 2)
	a = m.M
	ajY = m.ExcPending
	if ajY != 0 {
		goto a
	}
	if DO != 0 {
		goto rr
	}
	aj1 = *(*int32)(unsafe.Add(a, uint32(c)+560))
	aj2 = *(*int32)(unsafe.Add(a, uint32(q3)+28))
	aj3 = m.T0[aj2].(func(*base.Module, int32) int32)(m, aj1)
	a = m.M
	aj4 = m.ExcPending
	if aj4 != 0 {
		goto a
	}
	aF = e
	aG = b
	aH = c
	aD = d
	aI = q5
	aJ = f
	aL = i
	aK = h
	aM = g
	goto e
hC:
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = 0
	ajt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kU = j + ajt*40
	aju = int32(*(*uint8)(unsafe.Add(a, uint32(kU)+17)))
	if aju&144 != 0 {
		goto rs
	}
	ajw = 1
	*(*uint16)(unsafe.Add(a, uint32(kU)+16)) = uint16(ajw)
rt:
	qZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	kV = *(*int32)(unsafe.Add(a, uint32(qZ)+52))
	if kV == 0 {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	ajx = *(*int32)(unsafe.Add(a, uint32(kV)+12))
	*(*int32)(unsafe.Add(a, uint32(kV)+12)) = ajx + 1
	DL = *(*int32)(unsafe.Add(a, uint32(kV)+8))
	ajy = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ajz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ajA = *(*int32)(unsafe.Add(a, uint32(ajy+ajz<<4)))
	ajB = *(*int32)(unsafe.Add(a, uint32(qZ)))
	ajC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ajD = *(*int32)(unsafe.Add(a, uint32(DL)))
	ajE = *(*int32)(unsafe.Add(a, uint32(ajD)+96))
	kW = m.T0[ajE].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, DL, ajA, ajB, ajC, c+560)
	a = m.M
	ajF = m.ExcPending
	if ajF != 0 {
		goto a
	}
	ajG = *(*int32)(unsafe.Add(a, uint32(qZ)+52))
	Fn20021(m, ajG)
	a = m.M
	ajH = m.ExcPending
	if ajH != 0 {
		goto a
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(c)+560))
	if kW == 0 {
		goto ru
	}
	Fn19931(m, q0)
	a = m.M
	ajK = m.ExcPending
	if ajK != 0 {
		goto a
	}
	V = e
	W = b
	X = c
	Y = d
	Z = kW
	aa = k
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
hD:
	aiY = *(*int32)(unsafe.Add(a, uint32(e)+96))
	aiZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ai0 = *(*int32)(unsafe.Add(a, uint32(aiY+aiZ<<2)))
	ai1 = Fn19928(m)
	a = m.M
	ai2 = m.ExcPending
	if ai2 != 0 {
		goto a
	}
	if ai1 != 0 {
		aF = e
		aG = b
		aH = c
		aD = d
		aI = k
		aJ = f
		aL = i
		aK = h
		aM = g
		goto e
	}
	ai3 = *(*int32)(unsafe.Add(a, _consts[39]))
	if ai3 != 0 {
		goto rv
	}
	ajh = *(*int32)(unsafe.Add(a, _consts[40]))
	DJ = m.T0[ajh].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	aji = m.ExcPending
	if aji != 0 {
		goto a
	}
	if DJ == 0 {
		aF = e
		aG = b
		aH = c
		aD = d
		aI = k
		aJ = f
		aL = i
		aK = h
		aM = g
		goto e
	}
	hM = DJ
dj:
	ajj = *(*int32)(unsafe.Add(a, uint32(ai0)+36))
	*(*int32)(unsafe.Add(a, uint32(hM))) = ajj
	ajk = *(*int32)(unsafe.Add(a, uint32(b)+12))
	DK = 40
	*(*int32)(unsafe.Add(a, uint32(hM)+4)) = j + ajk*DK
	ajl = *(*int32)(unsafe.Add(a, uint32(e)+88))
	ajm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cW = ajl + ajm*DK
	ajn = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+17)))
	if ajn&144 != 0 {
		goto rw
	}
rx:
	ajp = 1
	*(*uint16)(unsafe.Add(a, uint32(cW)+16)) = uint16(ajp)
	Fn20049(m, cW)
	a = m.M
	ajq = m.ExcPending
	if ajq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cW)+36)) = 14055
	ajr = 112
	*(*uint8)(unsafe.Add(a, uint32(cW)+19)) = uint8(ajr)
	ajs = 6657
	*(*uint16)(unsafe.Add(a, uint32(cW)+16)) = uint16(ajs)
	*(*int32)(unsafe.Add(a, uint32(cW)+8)) = hM
	*(*int32)(unsafe.Add(a, uint32(cW))) = 8443589
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
fu:
	qQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Dv = j + qQ*40
	aiN = *(*int32)(unsafe.Add(a, uint32(Dv)))
	aiO = *(*int32)(unsafe.Add(a, uint32(e)+96))
	aiP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Dw = *(*int32)(unsafe.Add(a, uint32(aiO+aiP<<2)))
	qR = *(*int32)(unsafe.Add(a, uint32(Dw)+36))
	Dx = *(*int32)(unsafe.Add(a, uint32(qR)))
	Dy = *(*int32)(unsafe.Add(a, uint32(Dx)))
	qS = *(*int32)(unsafe.Add(a, uint32(e)+92))
	hL = *(*int32)(unsafe.Add(a, uint32(Dv)+40))
	if hL <= 0 {
		goto dk
	}
	Dz = hL & 3
	DA = 0
	if 4 <= uint32(hL) {
		goto ry
	}
	qU = DA
rz:
	DE = 40
	qV = j + (qU*DE + qQ*DE) + 80
	qW = qS + qU<<2
	DF = Dz
rA:
	*(*int32)(unsafe.Add(a, uint32(qW))) = qV
	DG = DF - 1
	if DG != 0 {
		qV = qV + 40
		qW = qW + 4
		DF = DG
		goto rA
	}
dk:
	aiQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aiR = *(*int32)(unsafe.Add(a, uint32(Dy)+32))
	kS = m.T0[aiR].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, qR, aiN, aiQ, hL, qS)
	a = m.M
	aiS = m.ExcPending
	if aiS != 0 {
		goto a
	}
	Fn20295(m, e, Dx)
	a = m.M
	aiT = m.ExcPending
	if aiT != 0 {
		goto a
	}
	if kS != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = kS
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	DH = 0
	aiU = *(*int32)(unsafe.Add(a, uint32(Dy)+40))
	aiV = m.T0[aiU].(func(*base.Module, int32) int32)(m, qR)
	a = m.M
	aiW = m.ExcPending
	if aiW != 0 {
		goto a
	}
	aiX = 0
	*(*uint8)(unsafe.Add(a, uint32(Dw)+2)) = uint8(aiX)
	if aiV != 0 {
		ai = e
		aj = b
		ak = c
		al = d
		am = kS
		an = DH
		ao = j
		ah = f
		ap = l
		aq = w
		ar = n
		aB = i
		as = h
		at = v
		au = o
		aC = g
		av = p
		aw = q
		ax = r
		ay = s
		az = t
		aA = u
		goto d
	}
	y = e
	z = b
	A = c
	B = d
	C = kS
	D = DH
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
hE:
	ail = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bu = j + ail*40
	aim = *(*int32)(unsafe.Add(a, uint32(e)+96))
	ain = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qO = *(*int32)(unsafe.Add(a, uint32(aim+ain<<2)))
	aio = int32(*(*uint8)(unsafe.Add(a, uint32(qO)+2)))
	if aio != 0 {
		goto rB
	}
	ais = *(*int32)(unsafe.Add(a, uint32(qO)+36))
	Dt = *(*int32)(unsafe.Add(a, uint32(ais)))
	ait = *(*int32)(unsafe.Add(a, uint32(Dt)))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 0
	W6 = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = W6
	*(*int64)(unsafe.Add(a, uint32(o))) = W6
	*(*int64)(unsafe.Add(a, uint32(c)+564)) = 16777216
	*(*uint8)(unsafe.Add(a, uint32(c)+688)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+668)) = c + 560
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = bu
	Du = int32(*(*uint16)(unsafe.Add(a, uint32(bu)+16)))
	aiu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aiu&1 != 0 {
		goto rC
	}
	aix = Du&62016 | 1
	*(*uint16)(unsafe.Add(a, uint32(bu)+16)) = uint16(aix)
rD:
	aiy = *(*int32)(unsafe.Add(a, uint32(qO)+36))
	aiz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aiA = *(*int32)(unsafe.Add(a, uint32(ait)+44))
	aiB = m.T0[aiA].(func(*base.Module, int32, int32, int32) int32)(m, aiy, c+664, aiz)
	a = m.M
	aiC = m.ExcPending
	if aiC != 0 {
		goto a
	}
	Fn20295(m, e, Dt)
	a = m.M
	aiD = m.ExcPending
	if aiD != 0 {
		goto a
	}
	aiE = *(*int32)(unsafe.Add(a, uint32(c)+684))
	if 0 < aiE {
		goto rE
	}
	kR = aiB
rF:
	aiJ = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+16)))
	if aiJ&2 == 0 {
		goto rG
	}
	aiK = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+18)))
	if l == aiK {
		goto dl
	}
	aiL = Fn20065(m, bu, l)
	a = m.M
	aiM = m.ExcPending
	if aiM != 0 {
		goto a
	}
dl:
	qP = 0
	if kR == qP {
		y = e
		z = b
		A = c
		B = d
		C = kR
		D = qP
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	V = e
	W = b
	X = c
	Y = d
	Z = kR
	aa = qP
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
f9:
	aib = *(*int32)(unsafe.Add(a, uint32(e)+96))
	aic = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qN = *(*int32)(unsafe.Add(a, uint32(aib+aic<<2)))
	aid = int32(*(*uint8)(unsafe.Add(a, uint32(qN)+2)))
	if aid != 0 {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	Dp = *(*int32)(unsafe.Add(a, uint32(qN)+36))
	Dq = *(*int32)(unsafe.Add(a, uint32(Dp)))
	Dr = *(*int32)(unsafe.Add(a, uint32(Dq)))
	aie = *(*int32)(unsafe.Add(a, uint32(Dr)+36))
	kQ = m.T0[aie].(func(*base.Module, int32) int32)(m, Dp)
	a = m.M
	aif = m.ExcPending
	if aif != 0 {
		goto a
	}
	Fn20295(m, e, Dq)
	a = m.M
	aig = m.ExcPending
	if aig != 0 {
		goto a
	}
	if kQ != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = kQ
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	Ds = 0
	aih = *(*int32)(unsafe.Add(a, uint32(qN)+36))
	aii = *(*int32)(unsafe.Add(a, uint32(Dr)+40))
	aij = m.T0[aii].(func(*base.Module, int32) int32)(m, aih)
	a = m.M
	aik = m.ExcPending
	if aik != 0 {
		goto a
	}
	if aij == 0 {
		ew = kQ
		ex = Ds
		goto o
	}
	bL = b
	cj = kQ
	bM = Ds
	ck = j
	bN = f
	goto g
hF:
	W5 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = W5 | 67108864
	ahY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	qL = *(*int32)(unsafe.Add(a, uint32(ahY)+8))
	ahZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hK = j + ahZ*40
	ah0 = int32(*(*uint8)(unsafe.Add(a, uint32(hK)+16)))
	if ah0&2 == 0 {
		goto rH
	}
	ah2 = int32(*(*uint8)(unsafe.Add(a, uint32(hK)+18)))
	if ah2 == 1 {
		goto dm
	}
	Do = Fn20065(m, hK, 1)
	a = m.M
	ah3 = m.ExcPending
	if ah3 != 0 {
		goto a
	}
	if Do != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = Do
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
dm:
	ah4 = *(*int32)(unsafe.Add(a, uint32(hK)+8))
	ah5 = *(*int32)(unsafe.Add(a, uint32(qL)))
	ah6 = *(*int32)(unsafe.Add(a, uint32(ah5)+76))
	qM = m.T0[ah6].(func(*base.Module, int32, int32) int32)(m, qL, ah4)
	a = m.M
	ah7 = m.ExcPending
	if ah7 != 0 {
		goto a
	}
	if W5&67108864 == 0 {
		goto rI
	}
rJ:
	Fn20295(m, e, qL)
	a = m.M
	ah8 = m.ExcPending
	if ah8 != 0 {
		goto a
	}
	ah9 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+152)))
	aia = ah9 & 65532
	*(*uint16)(unsafe.Add(a, uint32(e)+152)) = uint16(aia)
	if qM != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = qM
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	y = e
	z = b
	A = c
	B = d
	C = qM
	D = 0
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
fv:
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = 0
	ahN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if ahN != 0 {
		aF = e
		aG = b
		aH = c
		aD = d
		aI = k
		aJ = f
		aL = i
		aK = h
		aM = g
		goto e
	}
	qE = 6
	ahO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	kP = *(*int32)(unsafe.Add(a, uint32(ahO)+8))
	if kP == 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = qE
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	Dc = *(*int32)(unsafe.Add(a, uint32(kP)))
	if Dc == 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = qE
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	Dd = *(*int32)(unsafe.Add(a, uint32(Dc)+52))
	if Dd == 0 {
		y = e
		z = b
		A = c
		B = d
		C = qE
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	qF = *(*int32)(unsafe.Add(a, uint32(e)+92))
	ahP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if hJ <= 0 {
		goto dn
	}
	De = hJ & 7
	ahQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Df = j + ahQ*40
	Dg = 0
	if 8 <= uint32(hJ) {
		goto rK
	}
	Dk = Df
	Dl = Dg
rL:
	qH = Dk
	qI = qF + Dl<<2
	Dm = De
rM:
	*(*int32)(unsafe.Add(a, uint32(qI))) = qH
	Dn = Dm - 1
	if Dn != 0 {
		qH = qH + 40
		qI = qI + 4
		Dm = Dn
		goto rM
	}
dn:
	ahR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(ahR)
	eR = m.T0[Dd].(func(*base.Module, int32, int32, int32, int32) int32)(m, kP, hJ, qF, c+560)
	a = m.M
	ahS = m.ExcPending
	if ahS != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(ahP)
	Fn20295(m, e, kP)
	a = m.M
	ahT = m.ExcPending
	if ahT != 0 {
		goto a
	}
	if eR == 0 {
		goto rN
	}
	if eR&255 != 19 {
		goto do
	}
	ahV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ahW = int32(*(*uint8)(unsafe.Add(a, uint32(ahV)+16)))
	if ahW == 0 {
		goto do
	}
	qJ = 0
	qK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if qK == 4 {
		y = e
		z = b
		A = c
		B = d
		C = eR
		D = qJ
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	if qK == 5 {
		goto rO
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+148)) = uint8(qK)
	V = e
	W = b
	X = c
	Y = d
	Z = eR
	aa = qJ
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
hG:
	ahE = *(*int32)(unsafe.Add(a, uint32(e)+88))
	ahF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kO = ahE + ahF*40
	ahG = int32(*(*uint8)(unsafe.Add(a, uint32(kO)+17)))
	if ahG&144 != 0 {
		goto rP
	}
	ahI = 4
	*(*uint16)(unsafe.Add(a, uint32(kO)+16)) = uint16(ahI)
rQ:
	ahJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ahK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ahL = *(*int32)(unsafe.Add(a, uint32(ahJ+ahK<<4)+4))
	ahM = *(*int32)(unsafe.Add(a, uint32(ahL)+4))
	aUl = int64(*(*uint32)(unsafe.Add(a, uint32(ahM)+48)))
	*(*int64)(unsafe.Add(a, uint32(kO))) = aUl
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
hH:
	ahs = *(*int32)(unsafe.Add(a, uint32(e)+88))
	aht = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kM = ahs + aht*40
	ahu = int32(*(*uint8)(unsafe.Add(a, uint32(kM)+17)))
	if ahu&144 != 0 {
		goto rR
	}
	ahw = 4
	*(*uint16)(unsafe.Add(a, uint32(kM)+16)) = uint16(ahw)
rS:
	ahx = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ahy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kN = *(*int32)(unsafe.Add(a, uint32(ahx+ahy<<4)+4))
	qB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if qB != 0 {
		goto rT
	}
	Da = *(*int32)(unsafe.Add(a, uint32(kN)+4))
	ahB = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(Da)+4)) = ahB
	ahC = *(*int32)(unsafe.Add(a, uint32(Da)))
	ahD = *(*int32)(unsafe.Add(a, uint32(ahC)+160))
	Db = ahD
rU:
	*(*int64)(unsafe.Add(a, uint32(kM))) = base.I64_extend_i32_u(Db)
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
gb:
	ahb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dy = j + ahb*40
	bm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ahc = *(*int32)(unsafe.Add(a, uint32(bm)))
	if dy == ahc {
		goto a8
	}
	*(*uint8)(unsafe.Add(a, uint32(bm)+24)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(bm))) = dy
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = e
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(bm)+26)))
	if eQ == 0 {
		goto a8
	}
	CY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	qw = eQ & 3
	if qw == 0 {
		goto rV
	}
	qx = 40
	qy = j + (CY*qx + eQ*qx) - qx
	qz = bm + eQ<<2 + 24
	CZ = qw
rW:
	*(*int32)(unsafe.Add(a, uint32(qz))) = qy
	C0 = CZ - 1
	if C0 != 0 {
		qy = qy - 40
		qz = qz - 4
		CZ = C0
		goto rW
	}
	kJ = eQ - qw
rX:
	if uint32(eQ) < 4 {
		goto a8
	}
	C1 = 40
	f6 = j + (kJ*C1 + CY*C1) - 160
	f7 = bm + kJ<<2
	C2 = kJ + 4
rY:
	*(*int32)(unsafe.Add(a, uint32(f7+20))) = f6 + 80
	*(*int32)(unsafe.Add(a, uint32(f7+24))) = f6 + 120
	C3 = 16
	*(*int32)(unsafe.Add(a, uint32(f7+C3))) = f6 + 40
	*(*int32)(unsafe.Add(a, uint32(f7+12))) = f6
	C4 = 4
	C5 = C2 - C4
	if C4 < C5 {
		f6 = f6 - 160
		f7 = f7 - C3
		C2 = C5
		goto rY
	}
a8:
	ahd = int32(*(*uint16)(unsafe.Add(a, uint32(dy)+16)))
	ahe = ahd&62016 | 1
	*(*uint16)(unsafe.Add(a, uint32(dy)+16)) = uint16(ahe)
	ahf = int32(*(*uint16)(unsafe.Add(a, uint32(bm)+26)))
	ahg = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	ahh = *(*int32)(unsafe.Add(a, uint32(ahg)+16))
	m.T0[ahh].(func(*base.Module, int32, int32, int32))(m, bm, ahf, bm+28)
	a = m.M
	ahi = m.ExcPending
	if ahi != 0 {
		goto a
	}
	C6 = *(*int32)(unsafe.Add(a, uint32(bm)+20))
	if C6 == 0 {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	if 0 < C6 {
		goto rZ
	}
	kK = k
r0:
	ahp = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	ahq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn20293(m, d, r, ahp, ahq)
	a = m.M
	ahr = m.ExcPending
	if ahr != 0 {
		goto a
	}
	kL = 0
	*(*int32)(unsafe.Add(a, uint32(bm)+20)) = kL
	if kK == kL {
		y = e
		z = b
		A = c
		B = d
		C = kK
		D = kL
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	V = e
	W = b
	X = c
	Y = d
	Z = kK
	aa = kL
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
hI:
	ag8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	CX = j + ag8*40
	ag9 = int32(*(*uint16)(unsafe.Add(a, uint32(CX)+16)))
	aha = ag9 & 63487
	*(*uint16)(unsafe.Add(a, uint32(CX)+16)) = uint16(aha)
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
hJ:
	agZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	CV = 40
	eP = j + agZ*CV
	ag0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	CW = j + ag0*CV
	ag1 = int32(*(*uint8)(unsafe.Add(a, uint32(CW)+17)))
	if ag1&8 != 0 {
		goto r1
	}
	ag5 = int32(*(*uint8)(unsafe.Add(a, uint32(eP)+17)))
	if ag5&144 != 0 {
		goto r2
	}
	ag7 = 1
	*(*uint16)(unsafe.Add(a, uint32(eP)+16)) = uint16(ag7)
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
hK:
	agU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	CS = 40
	kI = j + agU*CS
	CT = int32(*(*uint16)(unsafe.Add(a, uint32(kI)+16)))
	agV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	CU = j + agV*CS
	agW = int32(*(*uint8)(unsafe.Add(a, uint32(CU)+16)))
	if agW&1 != 0 {
		goto r3
	}
	agY = CT | 2048
	*(*uint16)(unsafe.Add(a, uint32(kI)+16)) = uint16(agY)
	aUk = *(*int64)(unsafe.Add(a, uint32(CU)))
	*(*uint8)(unsafe.Add(a, uint32(kI)+19)) = uint8(aUk)
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
hL:
	agP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	CM = j + agP*40
	CN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if CN <= 0 {
		goto r4
	}
	qu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hI = j + qu*40
	CO = qu
	fM = 0
r5:
	qv = int32(*(*uint16)(unsafe.Add(a, uint32(hI+16))))
	if qv&36 != 0 {
		goto r6
	}
	if qv&8 != 0 {
		goto r7
	}
	CP = qv & 18
	if CP == 0 {
		fN = fM
		goto V
	}
	fN = fM + base.I64_extend_i32_u(CP+4093)
V:
	CQ = CO + 1
	if CQ < CN+qu {
		hI = hI + 40
		CO = CQ
		fM = fN
		goto r5
	}
	W2 = fN
r8:
	agQ = *(*int32)(unsafe.Add(a, uint32(CM)+8))
	agR = *(*int32)(unsafe.Add(a, uint32(CM)+12))
	W3 = base.I64_rem_u_s(W2, base.I64_extend_i32_s(agR<<3))
	CR = agQ + base.I32_wrap_i64(int64(uint64(W3)>>3))
	agS = int32(*(*uint8)(unsafe.Add(a, uint32(CR))))
	agT = int32(int64(agS) | int64(int32(1)<<(uint(base.I32_wrap_i64(W3)&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(CR))) = uint8(agT)
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
ga:
	agJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	CH = j + agJ*40
	CI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if CI <= 0 {
		goto r9
	}
	qs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hH = j + qs*40
	CJ = qs
	fK = 0
sa:
	qt = int32(*(*uint16)(unsafe.Add(a, uint32(hH+16))))
	if qt&36 != 0 {
		goto sb
	}
	if qt&8 != 0 {
		goto sc
	}
	CK = qt & 18
	if CK == 0 {
		fL = fK
		goto W
	}
	fL = fK + base.I64_extend_i32_u(CK+4093)
W:
	CL = CJ + 1
	if CL < CI+qs {
		hH = hH + 40
		CJ = CL
		fK = fL
		goto sa
	}
	W0 = fL
sd:
	agK = *(*int32)(unsafe.Add(a, uint32(CH)+8))
	agL = *(*int32)(unsafe.Add(a, uint32(CH)+12))
	W1 = base.I64_rem_u_s(W0, base.I64_extend_i32_s(agL<<3))
	agM = int32(*(*uint8)(unsafe.Add(a, uint32(agK+base.I32_wrap_i64(int64(uint64(W1)>>3))))))
	if int32(uint32(agM)>>(uint(base.I32_wrap_i64(W1)&7)%32))&1 == 0 {
		goto se
	}
	agO = *(*int32)(unsafe.Add(a, uint32(e)+192))
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = agO + 1
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
fw:
	Cq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+94)))
	if Cq&65 == 0 {
		goto X
	}
	agk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+149)))
	if agk == 254 {
		goto X
	}
	Cr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if Cr == 0 {
		goto sf
	}
	kG = Cr
sg:
	if Cq&64 != 0 {
		goto sh
	}
	agq = *(*int32)(unsafe.Add(a, uint32(d)+200))
	if 2 <= agq {
		goto si
	}
	agx = *(*int32)(unsafe.Add(a, uint32(d)+220))
	agy = *(*int32)(unsafe.Add(a, uint32(d)+216))
	agz = m.T0[agy].(func(*base.Module, int32, int32, int32, int32) int32)(m, 1, agx, e, kG)
	a = m.M
	agA = m.ExcPending
	if agA != 0 {
		goto a
	}
X:
	Cv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	agB = *(*int32)(unsafe.Add(a, _consts[41]))
	if Cv < agB {
		qr = Cv
		goto dp
	}
	agC = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if agC == 186 {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	Cw = 0
	qp = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if qp < 2 {
		qr = Cw
		goto dp
	}
	Cx = qp - 1
	Cy = 3
	Cz = Cx & Cy
	CA = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if uint32(Cy) <= uint32(qp-2) {
		goto sj
	}
	CD = 1
sk:
	kH = CA + CD*20
	CE = Cz
sl:
	agH = int32(*(*uint8)(unsafe.Add(a, uint32(kH))))
	if agH == 15 {
		goto sm
	}
sn:
	CF = CE - 1
	if CF != 0 {
		kH = kH + 20
		CE = CF
		goto sl
	}
so:
	qr = Cw
dp:
	CG = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = qr + CG
	agI = *(*int32)(unsafe.Add(a, uint32(e)+188))
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = agI + CG
	ai = e
	aj = b
	ak = c
	al = d
	am = x
	an = k
	ao = j
	ah = f
	ap = l
	aq = w
	ar = n
	aB = i
	as = h
	at = v
	au = o
	aC = g
	av = p
	aw = q
	ax = r
	ay = s
	az = t
	aA = u
	goto d
gd:
	agf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Cp = j + agf*40
	agg = *(*int32)(unsafe.Add(a, uint32(Cp)))
	agh = *(*int32)(unsafe.Add(a, uint32(e)+104))
	kF = 20
	agi = base.I32_div_s(b-agh, kF)
	*(*int64)(unsafe.Add(a, uint32(Cp))) = base.I64_extend_i32_s(agi - 1)
	agj = *(*int32)(unsafe.Add(a, uint32(f+agg*kF)+8))
	y = e
	z = f + agj*kF - kF
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
sp:
	agd = Fn20294(m, e)
	a = m.M
	age = m.ExcPending
	if age != 0 {
		goto a
	}
	V = e
	W = b
	X = c
	Y = d
	Z = agd
	aa = k
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
gz:
	afQ = *(*int32)(unsafe.Add(a, uint32(e)+96))
	afR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	afS = *(*int32)(unsafe.Add(a, uint32(e)+28))
	afT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B3 = afQ + afR<<2
	qj = afS
	hG = x
	f3 = k
	cU = afT
sq:
	ag = *(*int32)(unsafe.Add(a, uint32(B3)))
	kD = *(*int32)(unsafe.Add(a, uint32(ag)+64))
	afU = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	if qj != afU {
		goto sr
	}
	afY = *(*int32)(unsafe.Add(a, uint32(ag)+36))
	afZ = int32(*(*uint8)(unsafe.Add(a, uint32(afY))))
	if afZ == 0 {
		B5 = kD
		B6 = hG
		B7 = f3
		goto ss
	}
a9:
	f4 = Fn20315(m, ag)
	a = m.M
	af0 = m.ExcPending
	if af0 != 0 {
		goto a
	}
	if f4 != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = f4
		aa = f3
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	kE = *(*int32)(unsafe.Add(a, uint32(ag)+64))
	B4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	af1 = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	if B4 != af1 {
		goto st
	}
	af5 = *(*int32)(unsafe.Add(a, uint32(ag)+36))
	af6 = int32(*(*uint8)(unsafe.Add(a, uint32(af5))))
	if af6 != 0 {
		goto a9
	}
	B5 = kE
	B6 = f4
	B7 = 0
ss:
	af7 = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+54)))
	ek = B5
	oQ = B6
	oR = af7
	jw = B7
	goto b7
fH:
	afJ = *(*int32)(unsafe.Add(a, uint32(e)+96))
	afK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B2 = *(*int32)(unsafe.Add(a, uint32(afJ+afK<<2)))
	if B2 == 0 {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	afL = int32(*(*uint8)(unsafe.Add(a, uint32(B2)+2)))
	if afL == 0 {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	afM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	qi = j + afM*40
	afN = int32(*(*uint8)(unsafe.Add(a, uint32(qi)+17)))
	if afN&144 != 0 {
		goto su
	}
	afP = 1
	*(*uint16)(unsafe.Add(a, uint32(qi)+16)) = uint16(afP)
	ai = e
	aj = b
	ak = c
	al = d
	am = x
	an = k
	ao = j
	ah = f
	ap = l
	aq = w
	ar = n
	aB = i
	as = h
	at = v
	au = o
	aC = g
	av = p
	aw = q
	ax = r
	ay = s
	az = t
	aA = u
	goto d
f1:
	afH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	afI = int32(*(*uint8)(unsafe.Add(a, uint32(j+afH*40)+16)))
	if afI&1 == 0 {
		ai = e
		aj = b
		ak = c
		al = d
		am = x
		an = k
		ao = j
		ah = f
		ap = l
		aq = w
		ar = n
		aB = i
		as = h
		at = v
		au = o
		aC = g
		av = p
		aw = q
		ax = r
		ay = s
		az = t
		aA = u
		goto d
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
gy:
	afv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	afw = int32(*(*uint8)(unsafe.Add(a, uint32(j+afv*40)+16)))
	if afw&1 == 0 {
		goto sv
	}
sw:
	afz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	qh = j + afz*40
	afA = int32(*(*uint8)(unsafe.Add(a, uint32(qh)+17)))
	if afA&144 != 0 {
		goto sx
	}
	afC = 1
	*(*uint16)(unsafe.Add(a, uint32(qh)+16)) = uint16(afC)
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
fF:
	BW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 <= BW {
		goto sy
	}
	B1 = 1
	afr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	afs = int32(*(*uint16)(unsafe.Add(a, uint32(j+afr*40)+16)))
	aft = int32(*(*uint8)(unsafe.Add(a, uint32(afs&63)+uint32(_consts[42]))))
	kB = B1 << (uint(aft-B1) % 32)
ba:
	afu = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if kB&afu != 0 {
		ai = e
		aj = b
		ak = c
		al = d
		am = x
		an = k
		ao = j
		ah = f
		ap = l
		aq = w
		ar = n
		aB = i
		as = h
		at = v
		au = o
		aC = g
		av = p
		aw = q
		ax = r
		ay = s
		az = t
		aA = u
		goto d
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
f0:
	afl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	afm = int32(*(*uint8)(unsafe.Add(a, uint32(j+afl*40)+16)))
	if afm&1 != 0 {
		ai = e
		aj = b
		ak = c
		al = d
		am = x
		an = k
		ao = j
		ah = f
		ap = l
		aq = w
		ar = n
		aB = i
		as = h
		at = v
		au = o
		aC = g
		av = p
		aw = q
		ax = r
		ay = s
		az = t
		aA = u
		goto d
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
fE:
	afi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kz = j + afi*40
	kA = int32(*(*uint16)(unsafe.Add(a, uint32(kz)+16)))
	if kA&36 != 0 {
		goto sz
	}
	if kA&1 == 0 {
		goto sA
	}
	afk = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if afk != 0 {
		ai = e
		aj = b
		ak = c
		al = d
		am = x
		an = k
		ao = j
		ah = f
		ap = l
		aq = w
		ar = n
		aB = i
		as = h
		at = v
		au = o
		aC = g
		av = p
		aw = q
		ax = r
		ay = s
		az = t
		aA = u
		goto d
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
fD:
	aff = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kx = j + aff*40
	ky = int32(*(*uint16)(unsafe.Add(a, uint32(kx)+16)))
	if ky&36 != 0 {
		goto sB
	}
	if ky&1 != 0 {
		goto sC
	}
	if ky&8 != 0 {
		goto sD
	}
	if ky&18 == 0 {
		z0 = float64(0)
		goto dq
	}
	aXA = Fn19936(m, kx)
	a = m.M
	afh = m.ExcPending
	if afh != 0 {
		goto a
	}
	z0 = aXA
dq:
	if base.F64_ne(z0, float64(0)) != 0 {
		ai = e
		aj = b
		ak = c
		al = d
		am = x
		an = k
		ao = j
		ah = f
		ap = l
		aq = w
		ar = n
		aB = i
		as = h
		at = v
		au = o
		aC = g
		av = p
		aw = q
		ax = r
		ay = s
		az = t
		aA = u
		goto d
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
fC:
	BP = *(*int32)(unsafe.Add(a, uint32(e)+104))
	BQ = *(*int32)(unsafe.Add(a, uint32(e)+208))
	if BQ != 0 {
		goto sE
	}
	BV = *(*int32)(unsafe.Add(a, uint32(BP)+4))
	afe = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if BV == afe {
		ai = e
		aj = b
		ak = c
		al = d
		am = x
		an = k
		ao = j
		ah = f
		ap = l
		aq = w
		ar = n
		aB = i
		as = h
		at = v
		au = o
		aC = g
		av = p
		aw = q
		ax = r
		ay = s
		az = t
		aA = u
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = BV
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
gK:
	ae2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	BO = 40
	f2 = j + ae2*BO
	ae3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hF = j + ae3*BO
	ae4 = int32(*(*uint8)(unsafe.Add(a, uint32(hF)+17)))
	if ae4&144 != 0 {
		goto sF
	}
	ae6 = 1
	*(*uint16)(unsafe.Add(a, uint32(hF)+16)) = uint16(ae6)
sG:
	ae7 = int32(*(*uint8)(unsafe.Add(a, uint32(f2)+16)))
	if ae7&1 != 0 {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	ae8 = 4
	*(*uint16)(unsafe.Add(a, uint32(hF)+16)) = uint16(ae8)
	WZ = 0
	qf = int32(*(*uint16)(unsafe.Add(a, uint32(f2)+16)))
	if qf&36 != 0 {
		goto sH
	}
	if qf&8 != 0 {
		goto sI
	}
	if qf&18 == 0 {
		zd = WZ
		goto dr
	}
	ae9 = *(*int32)(unsafe.Add(a, uint32(f2)+8))
	if ae9 == 0 {
		zd = WZ
		goto dr
	}
	aUf = Fn19935(m, f2)
	a = m.M
	zd = aUf
dr:
	jS = zd
ap:
	*(*int64)(unsafe.Add(a, uint32(hF))) = jS ^ -1
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
fG:
	aeS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	BL = 40
	eO = j + aeS*BL
	aeT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hE = j + aeT*BL
	aeU = int32(*(*uint8)(unsafe.Add(a, uint32(hE)+16)))
	if aeU&1 == 0 {
		goto sJ
	}
	aeZ = int32(*(*uint8)(unsafe.Add(a, uint32(eO)+17)))
	if aeZ&144 != 0 {
		goto sK
	}
	ae1 = 1
	*(*uint16)(unsafe.Add(a, uint32(eO)+16)) = uint16(ae1)
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
gx:
	aeK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	BK = 40
	kt = j + aeK*BK
	aeL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ku = j + aeL*BK
	kv = int32(*(*uint16)(unsafe.Add(a, uint32(ku)+16)))
	if kv&36 != 0 {
		goto sL
	}
	if kv&1 != 0 {
		goto sM
	}
	if kv&8 != 0 {
		goto sN
	}
	if kv&18 == 0 {
		zX = float64(0)
		goto ds
	}
	aXw = Fn19936(m, ku)
	a = m.M
	aeN = m.ExcPending
	if aeN != 0 {
		goto a
	}
	zX = aXw
ds:
	qe = base.F64_ne(zX, float64(0))
dt:
	aeO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	WX = base.I64_extend_i32_s(qe ^ aeO)
	aeP = int32(*(*uint8)(unsafe.Add(a, uint32(kt)+17)))
	if aeP&144 != 0 {
		goto sO
	}
	aeR = 4
	*(*uint16)(unsafe.Add(a, uint32(kt)+16)) = uint16(aeR)
	*(*int64)(unsafe.Add(a, uint32(kt))) = WX
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
fV:
	aeA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kp = j + aeA*40
	kq = int32(*(*uint16)(unsafe.Add(a, uint32(kp)+16)))
	if kq&36 != 0 {
		goto sP
	}
	if kq&1 != 0 {
		qc = 2
		goto du
	}
	if kq&8 != 0 {
		goto sQ
	}
	if kq&18 == 0 {
		zV = float64(0)
		goto dv
	}
	aXs = Fn19936(m, kp)
	a = m.M
	aeB = m.ExcPending
	if aeB != 0 {
		goto a
	}
	zV = aXs
dv:
	qc = base.F64_ne(zV, float64(0))
du:
	aeC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kr = j + aeC*40
	ks = int32(*(*uint16)(unsafe.Add(a, uint32(kr)+16)))
	if ks&36 != 0 {
		goto sR
	}
	if ks&1 != 0 {
		qd = 2
		goto dw
	}
	if ks&8 != 0 {
		goto sS
	}
	if ks&18 == 0 {
		zW = float64(0)
		goto dx
	}
	aXu = Fn19936(m, kr)
	a = m.M
	aeD = m.ExcPending
	if aeD != 0 {
		goto a
	}
	zW = aXu
dx:
	qd = base.F64_ne(zW, float64(0))
dw:
	aeE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hD = j + aeE*40
	aeF = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aeF == 44 {
		goto sT
	}
	BJ = 23768441
sU:
	WW = int64(*(*uint8)(unsafe.Add(a, uint32(qc*3+BJ+qd))))
	if WW == 2 {
		goto sV
	}
	*(*int64)(unsafe.Add(a, uint32(hD))) = WW
	aeI = int32(*(*uint16)(unsafe.Add(a, uint32(hD)+16)))
	aeJ = aeI&62016 | 4
	*(*uint16)(unsafe.Add(a, uint32(hD)+16)) = uint16(aeJ)
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
fB:
	if w < 0 {
		goto sW
	}
	if w == 0 {
		goto sX
	}
	aez = *(*int32)(unsafe.Add(a, uint32(b)+12))
	BI = 20
	y = e
	z = f + aez*BI - BI
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
gw:
	aek = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aek&1 != 0 {
		goto sY
	}
	p8 = 0
sZ:
	Bx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Bx <= 0 {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aem = *(*int32)(unsafe.Add(a, uint32(b)+8))
	By = 40
	aen = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hC = 0
	qa = p9 + 20
	qb = p8
s0:
	aeo = *(*int32)(unsafe.Add(a, uint32(p9)+16))
	aep = int32(*(*uint8)(unsafe.Add(a, uint32(aeo+hC))))
	if p8 != 0 {
		goto s1
	}
	Bz = hC
s2:
	BA = Bz * 40
	BB = j + aen*By + BA
	BC = BA + (j + aem*By)
	aer = *(*int32)(unsafe.Add(a, uint32(qa)))
	kn = Fn20314(m, BB, BC, aer)
	a = m.M
	aes = m.ExcPending
	if aes != 0 {
		goto a
	}
	if kn != 0 {
		goto s3
	}
	BE = 4
	BF = hC + 1
	if Bx != BF {
		hC = BF
		qa = qa + BE
		qb = qb + BE
		goto s0
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = 0
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
f3:
	if w != 0 {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	ai = e
	aj = b
	ak = c
	al = d
	am = x
	an = k
	ao = j
	ah = f
	ap = l
	aq = 0
	ar = n
	aB = i
	as = h
	at = v
	au = o
	aC = g
	av = p
	aw = q
	ax = r
	ay = s
	az = t
	aA = u
	goto d
f2:
	Bl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Bm = 40
	cp = j + Bl*Bm
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(cp)+16)))
	Bn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dx = j + Bn*Bm
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(dx)+16)))
	Bo = bg & bd
	if Bo&4 != 0 {
		goto s4
	}
	p4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	p5 = bg | bd
	if p5&1 != 0 {
		goto s5
	}
	Bq = p4 & 71
	if 67 <= uint32(Bq) {
		goto s6
	}
	if p5&2 == 0 {
		cq = bg
		cr = bd
		goto y
	}
	if Bq != 66 {
		cq = bg
		cr = bd
		goto y
	}
	if bd&2 != 0 {
		goto s7
	}
	if bd&44 == 0 {
		goto s8
	}
	ad9 = Fn20306(m, dx, l, 1)
	a = m.M
	aea = m.ExcPending
	if aea != 0 {
		goto a
	}
	aeb = int32(*(*uint16)(unsafe.Add(a, uint32(dx)+16)))
	Br = aeb&-3520 | bd&3517
	if Bl == Bn {
		goto s9
	}
	p6 = bg
ta:
	hw = p6
	kl = p6 & 65535
	hx = Br
dy:
	if kl&2 != 0 {
		goto tb
	}
	if kl&44 == 0 {
		goto tc
	}
	aee = Fn20306(m, cp, l, 1)
	a = m.M
	aef = m.ExcPending
	if aef != 0 {
		goto a
	}
	aeg = int32(*(*uint16)(unsafe.Add(a, uint32(cp)+16)))
	cq = aeg&-3520 | hw&3517
	cr = hx
y:
	aeh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	km = Fn20314(m, cp, dx, aeh)
	a = m.M
	aei = m.ExcPending
	if aei != 0 {
		goto a
	}
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if km < 0 {
		hy = p7
		hz = cq
		hA = cr
		f1 = km
		hB = 23764379
		goto aq
	}
	if km != 0 {
		Bs = p7
		Bt = cq
		Bu = cr
		Bv = km
		goto dz
	}
	hy = p7
	hz = cq
	hA = cr
	f1 = 0
	hB = 23764385
aq:
	*(*uint16)(unsafe.Add(a, uint32(cp)+16)) = uint16(hz)
	*(*uint16)(unsafe.Add(a, uint32(dx)+16)) = uint16(hA)
	aej = int32(*(*uint8)(unsafe.Add(a, uint32(hB+hy&255))))
	if aej != 0 {
		ai = e
		aj = b
		ak = c
		al = d
		am = x
		an = k
		ao = j
		ah = f
		ap = l
		aq = f1
		ar = n
		aB = i
		as = h
		at = v
		au = o
		aC = g
		av = p
		aw = q
		ax = r
		ay = s
		az = t
		aA = u
		goto d
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = f1
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
gv:
	adX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p2 = j + adX*40
	adY = int32(*(*uint8)(unsafe.Add(a, uint32(p2)+17)))
	if adY&4 != 0 {
		goto td
	}
te:
	ad0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	p3 = Fn20313(m, p2, ad0, l)
	a = m.M
	ad1 = m.ExcPending
	if ad1 != 0 {
		goto a
	}
	if p3 != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = p3
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	y = e
	z = b
	A = c
	B = d
	C = p3
	D = 0
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
gu:
	adS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dw = j + adS*40
	adT = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+16)))
	if adT&36 == 0 {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(dw)+16)))
	if f0&8 != 0 {
		goto tf
	}
	if f0&36 != 0 {
		goto tg
	}
	if f0&18 == 0 {
		kj = f0
		pt = float64(0)
		goto bb
	}
	aXq = Fn19936(m, dw)
	a = m.M
	adU = m.ExcPending
	if adU != 0 {
		goto a
	}
	adV = int32(*(*uint16)(unsafe.Add(a, uint32(dw)+16)))
	kj = adV
	pt = aXq
bb:
	*(*float64)(unsafe.Add(a, uint32(dw))) = pt
	adW = kj&62016 | 8
	*(*uint16)(unsafe.Add(a, uint32(dw)+16)) = uint16(adW)
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
fA:
	adO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ki = j + adO*40
	Bh = int32(*(*uint16)(unsafe.Add(a, uint32(ki)+16)))
	if Bh&4 != 0 {
		Bj = Bh
		goto dA
	}
	Fn20312(m, ki, 67, l)
	a = m.M
	adP = m.ExcPending
	if adP != 0 {
		goto a
	}
	Bi = int32(*(*uint16)(unsafe.Add(a, uint32(ki)+16)))
	if Bi&4 != 0 {
		Bj = Bi
		goto dA
	}
	adQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if adQ != 0 {
		ai = e
		aj = b
		ak = c
		al = d
		am = x
		an = k
		ao = j
		ah = f
		ap = l
		aq = w
		ar = n
		aB = i
		as = h
		at = v
		au = o
		aC = g
		av = p
		aw = q
		ax = r
		ay = s
		az = t
		aA = u
		goto d
	}
	V = e
	W = b
	X = c
	Y = d
	Z = 20
	aa = k
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
gt:
	adF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b5 = j + adF*40
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(b5)+16)))
	if cT&36 != 0 {
		goto th
	}
	if cT&8 != 0 {
		goto ti
	}
	WT = 0
	if cT&18 == 0 {
		eN = cT
		ez = WT
		goto I
	}
	adG = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	if adG == 0 {
		eN = cT
		ez = WT
		goto I
	}
	adH = m.G0
	Bg = 16
	hv = adH - Bg
	m.G0 = hv
	*(*int64)(unsafe.Add(a, uint32(hv)+8)) = 0
	adI = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	adJ = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	adK = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+18)))
	adL = Fn20109(m, adI, hv+8, adJ, adK)
	a = m.M
	aT7 = *(*int64)(unsafe.Add(a, uint32(hv)+8))
	m.G0 = hv + Bg
	adM = int32(*(*uint16)(unsafe.Add(a, uint32(b5)+16)))
	eN = adM
	ez = aT7
I:
	*(*int64)(unsafe.Add(a, uint32(b5))) = ez
	adN = eN&62016 | 4
	*(*uint16)(unsafe.Add(a, uint32(b5)+16)) = uint16(adN)
	aT8 = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	*(*int64)(unsafe.Add(a, uint32(b5))) = ez + aT8
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
gG:
	adj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	pZ = 40
	fZ = j + adj*pZ
	adk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eL = j + adk*pZ
	kh = int32(*(*uint16)(unsafe.Add(a, uint32(eL)+16)))
	adl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	du = j + adl*pZ
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(du)+16)))
	if (kh|eM)&1 != 0 {
		goto tj
	}
	if kh&36 != 0 {
		goto tk
	}
	if kh&8 != 0 {
		goto tl
	}
	WO = 0
	if kh&18 == 0 {
		dv = eM
		bO = WO
		goto J
	}
	adp = *(*int32)(unsafe.Add(a, uint32(eL)+8))
	if adp == 0 {
		dv = eM
		bO = WO
		goto J
	}
	adq = m.G0
	Bd = 16
	ht = adq - Bd
	m.G0 = ht
	*(*int64)(unsafe.Add(a, uint32(ht)+8)) = 0
	adr = *(*int32)(unsafe.Add(a, uint32(eL)+8))
	ads = *(*int32)(unsafe.Add(a, uint32(eL)+12))
	adt = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+18)))
	adu = Fn20109(m, adr, ht+8, ads, adt)
	a = m.M
	aT3 = *(*int64)(unsafe.Add(a, uint32(ht)+8))
	m.G0 = ht + Bd
	adv = int32(*(*uint16)(unsafe.Add(a, uint32(du)+16)))
	dv = adv
	bO = aT3
J:
	if dv&36 != 0 {
		goto tm
	}
	Be = dv & 65535
	if Be&8 != 0 {
		goto tn
	}
	WP = 0
	if Be&18 == 0 {
		br = WP
		goto K
	}
	adw = *(*int32)(unsafe.Add(a, uint32(du)+8))
	if adw == 0 {
		br = WP
		goto K
	}
	adx = m.G0
	Bf = 16
	hu = adx - Bf
	m.G0 = hu
	*(*int64)(unsafe.Add(a, uint32(hu)+8)) = 0
	ady = *(*int32)(unsafe.Add(a, uint32(du)+8))
	adz = *(*int32)(unsafe.Add(a, uint32(du)+12))
	adA = int32(*(*uint8)(unsafe.Add(a, uint32(du)+18)))
	adB = Fn20109(m, ady, hu+8, adz, adA)
	a = m.M
	aT5 = *(*int64)(unsafe.Add(a, uint32(hu)+8))
	m.G0 = hu + Bf
	br = aT5
K:
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch p0 - 103 {
	case 0:
		goto to
	case 1:
		goto tp
	default:
	}
	if br == 0 {
		fJ = bO
		goto L
	}
	adC = base.B2i32(br < 0)
	if br < 0 {
		goto tq
	}
	p1 = p0
tr:
	if br <= -64 {
		goto ts
	}
	WQ = 0 - br
tt:
	if br < 0 {
		goto tu
	}
	jR = br
tv:
	if 64 <= jR {
		goto tw
	}
	if p1&255 == 105 {
		goto tx
	}
	WS = int64(uint64(bO) >> (uint(jR) % 64))
	if 0 <= bO {
		goto ty
	}
	fJ = int64(-1)<<(uint(64-jR)%64) | WS
L:
	*(*int64)(unsafe.Add(a, uint32(fZ))) = fJ
	adD = int32(*(*uint16)(unsafe.Add(a, uint32(fZ)+16)))
	adE = adD&62016 | 4
	*(*uint16)(unsafe.Add(a, uint32(fZ)+16)) = uint16(adE)
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
gs:
	Bc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Bc == 0 {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	kg = j + Bc*40
	adg = int32(*(*uint8)(unsafe.Add(a, uint32(kg)+17)))
	if adg&144 != 0 {
		goto tz
	}
	adi = 4
	*(*uint16)(unsafe.Add(a, uint32(kg)+16)) = uint16(adi)
	*(*int64)(unsafe.Add(a, uint32(kg))) = 0
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
gH:
	ac7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	pW = 40
	cS = j + ac7*pW
	ac8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bP = j + ac8*pW
	pX = int32(*(*uint16)(unsafe.Add(a, uint32(bP)+16)))
	ac9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bE = j + ac9*pW
	pY = int32(*(*uint16)(unsafe.Add(a, uint32(bE)+16)))
	if pX&pY&4 != 0 {
		V4 = a1
		goto b0
	}
	if (pY|pX)&1 != 0 {
		goto B
	}
	A7 = pX & 45
	if A7 != 0 {
		goto tA
	}
	ada = Fn20311(m, bP)
	a = m.M
	adb = m.ExcPending
	if adb != 0 {
		goto a
	}
	adc = int32(*(*uint16)(unsafe.Add(a, uint32(bE)+16)))
	A8 = ada
	A9 = adc
tB:
	Ba = A9 & 45
	if Ba != 0 {
		goto tC
	}
	add = Fn20311(m, bE)
	a = m.M
	ade = m.ExcPending
	if ade != 0 {
		goto a
	}
	Bb = add
tD:
	if Bb&A8&4 == 0 {
		goto C
	}
	adf = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	V4 = adf
	goto b0
gI:
	AY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	pU = 40
	bt = j + AY*pU
	AZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	co = j + AZ*pU
	A0 = int32(*(*uint16)(unsafe.Add(a, uint32(co)+16)))
	acF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dt = j + acF*pU
	ke = int32(*(*uint16)(unsafe.Add(a, uint32(dt)+16)))
	if (A0|ke)&1 != 0 {
		goto tE
	}
	if ke&18 == 0 {
		goto tF
	}
	if ke&1024 == 0 {
		kf = A0
		A1 = ke
		goto tG
	}
	acL = Fn20051(m, dt)
	a = m.M
	acM = m.ExcPending
	if acM != 0 {
		goto a
	}
	if acL != 0 {
		aF = e
		aG = b
		aH = c
		aD = d
		aI = k
		aJ = f
		aL = i
		aK = h
		aM = g
		goto e
	}
tH:
	acN = int32(*(*uint16)(unsafe.Add(a, uint32(dt)+16)))
	acO = int32(*(*uint16)(unsafe.Add(a, uint32(co)+16)))
	kf = acO
	A1 = acN & -3
tG:
	if kf&18 == 0 {
		goto tI
	}
	if kf&1024 == 0 {
		A2 = kf
		goto tJ
	}
	acR = Fn20051(m, co)
	a = m.M
	acS = m.ExcPending
	if acS != 0 {
		goto a
	}
	if acR != 0 {
		aF = e
		aG = b
		aH = c
		aD = d
		aI = k
		aJ = f
		aL = i
		aK = h
		aM = g
		goto e
	}
tK:
	acT = int32(*(*uint16)(unsafe.Add(a, uint32(co)+16)))
	A2 = acT & -3
tJ:
	aTZ = int64(*(*int32)(unsafe.Add(a, uint32(co)+12)))
	aT0 = int64(*(*int32)(unsafe.Add(a, uint32(dt)+12)))
	pc = aTZ + aT0
	aT1 = int64(*(*int32)(unsafe.Add(a, uint32(d)+120)))
	if aT1 < pc {
		do = e
		eq = b
		er = c
		es = d
		et = k
		eu = f
		eC = i
		ev = h
		eD = g
		goto p
	}
	A3 = base.B2i32(AZ == AY)
	acU = Fn19985(m, bt, base.I32_wrap_i64(pc)+2, A3)
	a = m.M
	acV = m.ExcPending
	if acV != 0 {
		goto a
	}
	if acU != 0 {
		aF = e
		aG = b
		aH = c
		aD = d
		aI = k
		aJ = f
		aL = i
		aK = h
		aM = g
		goto e
	}
	acW = int32(*(*uint16)(unsafe.Add(a, uint32(bt)+16)))
	acX = acW&62016 | 2
	*(*uint16)(unsafe.Add(a, uint32(bt)+16)) = uint16(acX)
	if A3 == 0 {
		goto tL
	}
tM:
	A5 = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	if A5 != 0 {
		goto tN
	}
tO:
	*(*uint16)(unsafe.Add(a, uint32(dt)+16)) = uint16(A1)
	if 1 < uint32(l) {
		goto tP
	}
	WN = pc
tQ:
	pV = base.I32_wrap_i64(WN)
	ac3 = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	A6 = 0
	*(*uint8)(unsafe.Add(a, uint32(pV+ac3))) = uint8(A6)
	ac4 = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	*(*uint8)(unsafe.Add(a, uint32(ac4+pV+1))) = uint8(A6)
	*(*uint8)(unsafe.Add(a, uint32(bt)+18)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = pV
	ac5 = int32(*(*uint16)(unsafe.Add(a, uint32(bt)+16)))
	ac6 = ac5 | 512
	*(*uint16)(unsafe.Add(a, uint32(bt)+16)) = uint16(ac6)
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
gr:
	acw = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = acw | 1 + 2
	acx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = j + acx*40
	acy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if acy != 0 {
		aF = e
		aG = b
		aH = c
		aD = d
		aI = k
		aJ = f
		aL = i
		aK = h
		aM = g
		goto e
	}
	acz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+94)))
	if acz&4 != 0 {
		goto tR
	}
tS:
	acE = base.I32_div_s(b-f, int32(20))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = acE + 1
	cG = x
	cH = 100
	goto i
gq:
	aTY = *(*int64)(unsafe.Add(a, uint32(e)+64))
	if aTY != 0 {
		goto sp
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = 0
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
gp:
	acr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	AX = 40
	WM = *(*int64)(unsafe.Add(a, uint32(j+acr*AX)))
	acs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kd = j + acs*AX
	act = int32(*(*uint8)(unsafe.Add(a, uint32(kd)+17)))
	if act&144 != 0 {
		goto tT
	}
	acv = 4
	*(*uint16)(unsafe.Add(a, uint32(kd)+16)) = uint16(acv)
	*(*int64)(unsafe.Add(a, uint32(kd))) = WM
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
gn:
	acj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	AW = 40
	hs = j + acj*AW
	ack = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eK = j + ack*AW
	acl = int32(*(*uint8)(unsafe.Add(a, uint32(eK)+17)))
	if acl&144 != 0 {
		goto tU
	}
	acn = *(*int32)(unsafe.Add(a, uint32(hs)+16))
	*(*int32)(unsafe.Add(a, uint32(eK)+16)) = acn
	aTW = *(*int64)(unsafe.Add(a, uint32(hs)+8))
	*(*int64)(unsafe.Add(a, uint32(eK)+8)) = aTW
	aTX = *(*int64)(unsafe.Add(a, uint32(hs)))
	*(*int64)(unsafe.Add(a, uint32(eK))) = aTX
	aco = int32(*(*uint8)(unsafe.Add(a, uint32(hs)+17)))
	if aco&32 != 0 {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	acp = int32(*(*uint16)(unsafe.Add(a, uint32(eK)+16)))
	acq = acp&36863 | 16384
	*(*uint16)(unsafe.Add(a, uint32(eK)+16)) = uint16(acq)
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
gm:
	ab7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	AS = 40
	ab8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ab9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	pP = ab7 * AS
	pQ = ab8 * AS
	pR = ab9
tV:
	hr = pP + j
	cR = pQ + j
	aca = int32(*(*uint8)(unsafe.Add(a, uint32(cR+17))))
	if aca&144 != 0 {
		goto tW
	}
	AT = cR + 16
	pS = *(*int32)(unsafe.Add(a, uint32(hr)+16))
	*(*int32)(unsafe.Add(a, uint32(AT))) = pS
	aTU = *(*int64)(unsafe.Add(a, uint32(hr)+8))
	*(*int64)(unsafe.Add(a, uint32(cR)+8)) = aTU
	aTV = *(*int64)(unsafe.Add(a, uint32(hr)))
	*(*int64)(unsafe.Add(a, uint32(cR))) = aTV
	acd = int32(*(*uint8)(unsafe.Add(a, uint32(hr+17))))
	if acd&32 != 0 {
		kc = pS
		goto dB
	}
	AU = pS&-28673 | 16384
	*(*uint16)(unsafe.Add(a, uint32(AT))) = uint16(AU)
	kc = AU
dB:
	if kc&16384 != 0 {
		goto tX
	}
	pT = kc
tY:
	if pT&2048 == 0 {
		goto dC
	}
	ach = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ach&2 == 0 {
		goto dC
	}
	aci = pT & 63487
	*(*uint16)(unsafe.Add(a, uint32(cR+16))) = uint16(aci)
dC:
	if pR == 0 {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	AV = 40
	pP = pP + AV
	pQ = pQ + AV
	pR = pR - 1
	goto tV
gl:
	abX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	AN = 40
	abY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	abZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	pN = abX * AN
	pO = abY * AN
	AO = abZ
tZ:
	cn = pO + j
	ab0 = int32(*(*uint8)(unsafe.Add(a, uint32(cn+17))))
	if ab0&144 == 0 {
		goto t0
	}
t1:
	Fn20049(m, cn)
	a = m.M
	ab2 = m.ExcPending
	if ab2 != 0 {
		goto a
	}
t2:
	eJ = pN + j
	aTP = *(*int64)(unsafe.Add(a, uint32(eJ)+32))
	*(*int64)(unsafe.Add(a, uint32(cn)+32)) = aTP
	aTQ = *(*int64)(unsafe.Add(a, uint32(eJ)+24))
	*(*int64)(unsafe.Add(a, uint32(cn)+24)) = aTQ
	AP = 16
	aTR = *(*int64)(unsafe.Add(a, uint32(eJ)+16))
	*(*int64)(unsafe.Add(a, uint32(cn+AP))) = aTR
	aTS = *(*int64)(unsafe.Add(a, uint32(eJ)+8))
	*(*int64)(unsafe.Add(a, uint32(cn)+8)) = aTS
	aTT = *(*int64)(unsafe.Add(a, uint32(eJ)))
	*(*int64)(unsafe.Add(a, uint32(cn))) = aTT
	*(*int32)(unsafe.Add(a, uint32(eJ+24))) = 0
	ab3 = 1
	*(*uint16)(unsafe.Add(a, uint32(eJ+AP))) = uint16(ab3)
	ab4 = int32(*(*uint8)(unsafe.Add(a, uint32(cn+17))))
	if ab4&64 != 0 {
		goto t3
	}
t4:
	AQ = 40
	AR = AO - 1
	if AR != 0 {
		pN = pN + AQ
		pO = pO + AQ
		AO = AR
		goto tZ
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
gk:
	abO = *(*int32)(unsafe.Add(a, uint32(e)+100))
	abP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	AI = 40
	ka = abO + abP*AI
	kb = ka - AI
	AJ = int32(*(*uint16)(unsafe.Add(a, uint32(ka-24))))
	if AJ&18 != 0 {
		goto t5
	}
t6:
	abT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fY = j + abT*40
	abU = int32(*(*uint8)(unsafe.Add(a, uint32(fY)+17)))
	if abU&144 != 0 {
		goto t7
	}
t8:
	AM = *(*int32)(unsafe.Add(a, uint32(kb)+16))
	*(*int32)(unsafe.Add(a, uint32(fY)+16)) = AM
	aTN = *(*int64)(unsafe.Add(a, uint32(kb)+8))
	*(*int64)(unsafe.Add(a, uint32(fY)+8)) = aTN
	aTO = *(*int64)(unsafe.Add(a, uint32(kb)))
	*(*int64)(unsafe.Add(a, uint32(fY))) = aTO
	abW = AM&36799 | 8256
	*(*uint16)(unsafe.Add(a, uint32(fY)+16)) = uint16(abW)
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
gj:
	abA = *(*int32)(unsafe.Add(a, uint32(e)+88))
	abB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bD = abA + abB*40
	abC = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+17)))
	if abC&144 != 0 {
		goto t9
	}
	abE = 4
	*(*uint16)(unsafe.Add(a, uint32(bD)+16)) = uint16(abE)
ua:
	pM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	AE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if AE == 0 {
		goto ub
	}
	AH = 0
	abM = Fn19988(m, bD, AE, base.I64_extend_i32_s(pM), AH, AH)
	a = m.M
	abN = m.ExcPending
	if abN != 0 {
		goto a
	}
uc:
	*(*uint8)(unsafe.Add(a, uint32(bD)+18)) = uint8(l)
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
gi:
	abx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	AD = j + abx*40
	aby = int32(*(*uint16)(unsafe.Add(a, uint32(AD)+16)))
	abz = aby&65472 | 1
	*(*uint16)(unsafe.Add(a, uint32(AD)+16)) = uint16(abz)
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
gh:
	pK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Aw = *(*int32)(unsafe.Add(a, uint32(e)+88))
	j9 = Aw + pK*40
	abq = int32(*(*uint8)(unsafe.Add(a, uint32(j9)+17)))
	if abq&144 != 0 {
		goto ud
	}
	Ax = pK
ue:
	*(*int32)(unsafe.Add(a, uint32(j9)+12)) = 0
	abt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if abt != 0 {
		goto uf
	}
	pL = 1
ug:
	*(*uint16)(unsafe.Add(a, uint32(j9)+16)) = uint16(pL)
	abu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Ay = abu - Ax
	if Ay <= 0 {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	Az = 40
	fX = Aw + pK*Az + Az
	AA = Ay + 1
uh:
	abv = int32(*(*uint8)(unsafe.Add(a, uint32(fX+17))))
	if abv&144 != 0 {
		goto ui
	}
uj:
	*(*int32)(unsafe.Add(a, uint32(fX+12))) = 0
	*(*uint16)(unsafe.Add(a, uint32(fX+16))) = uint16(pL)
	AB = 1
	AC = AA - AB
	if AB < AC {
		fX = fX + 40
		AA = AC
		goto uh
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
bS:
	abi = *(*int32)(unsafe.Add(a, uint32(e)+88))
	abj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eI = abi + abj*40
	abk = int32(*(*uint8)(unsafe.Add(a, uint32(eI)+17)))
	if abk&144 != 0 {
		goto uk
	}
ul:
	abm = 8706
	*(*uint16)(unsafe.Add(a, uint32(eI)+16)) = uint16(abm)
	abn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(eI)+8)) = abn
	*(*uint8)(unsafe.Add(a, uint32(eI)+18)) = uint8(l)
	abo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(eI)+12)) = abo
	Av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Av <= 0 {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = j8
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	aTL = *(*int64)(unsafe.Add(a, uint32(j+Av*40)))
	aTM = int64(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if aTL != aTM {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = j8
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	abp = 8720
	*(*uint16)(unsafe.Add(a, uint32(eI)+16)) = uint16(abp)
	y = e
	z = b
	A = c
	B = d
	C = x
	D = j8
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
gM:
	aaY = *(*int32)(unsafe.Add(a, uint32(e)+88))
	aaZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bC = aaY + aaZ*40
	aa0 = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+17)))
	if aa0&144 != 0 {
		goto um
	}
	aa2 = 4
	*(*uint16)(unsafe.Add(a, uint32(bC)+16)) = uint16(aa2)
un:
	pF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if pF != 0 {
		goto uo
	}
	pG = 0
up:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = pG
	if l != 1 {
		goto uq
	}
	Au = pG
	pJ = k
ur:
	abg = *(*int32)(unsafe.Add(a, uint32(d)+120))
	if abg < Au {
		do = e
		eq = b
		er = c
		es = d
		et = pJ
		eu = f
		eC = i
		ev = h
		eD = g
		goto p
	}
	abh = 75
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(abh)
	j8 = pJ
	goto bS
hi:
	aaS = *(*int32)(unsafe.Add(a, uint32(e)+88))
	aaT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j7 = aaS + aaT*40
	aaU = int32(*(*uint8)(unsafe.Add(a, uint32(j7)+17)))
	if aaU&144 != 0 {
		goto us
	}
ut:
	aaW = 8
	*(*uint16)(unsafe.Add(a, uint32(j7)+16)) = uint16(aaW)
	aaX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aXo = *(*float64)(unsafe.Add(a, uint32(aaX)))
	*(*float64)(unsafe.Add(a, uint32(j7))) = aXo
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
gg:
	aaM = *(*int32)(unsafe.Add(a, uint32(e)+88))
	aaN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j6 = aaM + aaN*40
	aaO = int32(*(*uint8)(unsafe.Add(a, uint32(j6)+17)))
	if aaO&144 != 0 {
		goto uu
	}
	aaQ = 4
	*(*uint16)(unsafe.Add(a, uint32(j6)+16)) = uint16(aaQ)
uv:
	aaR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aTK = *(*int64)(unsafe.Add(a, uint32(aaR)))
	*(*int64)(unsafe.Add(a, uint32(j6))) = aTK
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
gf:
	aaH = *(*int32)(unsafe.Add(a, uint32(e)+88))
	aaI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j5 = aaH + aaI*40
	aaJ = int32(*(*uint8)(unsafe.Add(a, uint32(j5)+17)))
	if aaJ&144 != 0 {
		goto uw
	}
	aaL = 4
	*(*uint16)(unsafe.Add(a, uint32(j5)+16)) = uint16(aaL)
ux:
	aTJ = int64(*(*int32)(unsafe.Add(a, uint32(b)+4)))
	*(*int64)(unsafe.Add(a, uint32(j5))) = aTJ
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
bR:
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pB = *(*int32)(unsafe.Add(a, uint32(e)+208))
	if pB != 0 {
		goto uy
	}
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = j4
	aao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+148)) = uint8(aao)
	if j4 == 0 {
		goto uz
	}
uA:
	Al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Al <= 0 {
		goto dD
	}
	aap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aap != 0 {
		goto dD
	}
	pD = 0
	hq = j + Al*40
	if hq == pD {
		pE = pD
		goto bc
	}
	Am = int32(*(*uint16)(unsafe.Add(a, uint32(hq)+16)))
	An = 514
	if Am&An != An {
		goto dE
	}
	aaq = int32(*(*uint8)(unsafe.Add(a, uint32(hq)+18)))
	if aaq != 1 {
		goto dE
	}
	aar = *(*int32)(unsafe.Add(a, uint32(hq)+8))
	Ao = aar
uB:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Ao
	Fn19986(m, e, 8580673, c+32)
	a = m.M
	aau = m.ExcPending
	if aau != 0 {
		goto a
	}
bd:
	aaC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn20308(m, e, aaC, b, f)
	a = m.M
	aaD = m.ExcPending
	if aaD != 0 {
		goto a
	}
uz:
	aaE = Fn20048(m, e)
	a = m.M
	aaF = m.ExcPending
	if aaF != 0 {
		goto a
	}
	if aaE == 5 {
		goto uC
	}
	aaG = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if aaG != 0 {
		goto uD
	}
	Ar = 101
uE:
	cG = x
	cH = Ar
	goto i
ge:
	aaf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aag = int32(*(*uint8)(unsafe.Add(a, uint32(j+aaf*40)+16)))
	if aag&1 == 0 {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	goto bR
fz:
	aab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pA = j + aab*40
	aac = 4
	*(*uint16)(unsafe.Add(a, uint32(pA)+16)) = uint16(aac)
	aad = *(*int32)(unsafe.Add(a, uint32(pA)))
	Ai = 20
	aae = base.I32_div_s(b-f, Ai)
	*(*int64)(unsafe.Add(a, uint32(pA))) = base.I64_extend_i32_s(aae)
	y = e
	z = f + aad*Ai
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
fy:
	Z7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Ah = j + Z7*40
	Z8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(Ah))) = base.I64_extend_i32_s(Z8 - 1)
	Z9 = 4
	*(*uint16)(unsafe.Add(a, uint32(Ah)+16)) = uint16(Z9)
	aaa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aaa == 0 {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	ai = e
	aj = b
	ak = c
	al = d
	am = x
	an = k
	ao = j
	ah = f
	ap = l
	aq = w
	ar = n
	aB = i
	as = h
	at = v
	au = o
	aC = g
	av = p
	aw = q
	ax = r
	ay = s
	az = t
	aA = u
	goto d
gc:
	Z4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Ag = j + Z4*40
	Z5 = int32(*(*uint8)(unsafe.Add(a, uint32(Ag)+16)))
	if Z5&4 == 0 {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	Z6 = *(*int32)(unsafe.Add(a, uint32(Ag)))
	y = e
	z = f + Z6*20
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
fx:
	Z1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Af = j + Z1*40
	Z2 = 4
	*(*uint16)(unsafe.Add(a, uint32(Af)+16)) = uint16(Z2)
	Z3 = base.I32_div_s(b-f, int32(20))
	*(*int64)(unsafe.Add(a, uint32(Af))) = base.I64_extend_i32_s(Z3)
	ew = x
	ex = k
	goto o
hs:
	Z0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a6 = Z0
	goto cW
uy:
	if j4 != 0 {
		goto uF
	}
	aai = *(*int32)(unsafe.Add(a, uint32(pB)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = aai
	WL = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = WL
	aaj = *(*int32)(unsafe.Add(a, uint32(e)+216))
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = aaj - 1
	aTI = *(*int64)(unsafe.Add(a, uint32(d)+112))
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = WL + aTI
	Aj = Fn20291(m, pB)
	a = m.M
	aak = m.ExcPending
	if aak != 0 {
		goto a
	}
	pC = *(*int32)(unsafe.Add(a, uint32(e)+104))
	aal = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aal == 4 {
		goto uG
	}
	Ak = Aj
uH:
	aan = *(*int32)(unsafe.Add(a, uint32(e)+88))
	y = e
	z = pC + Ak*20
	A = c
	B = d
	C = x
	D = k
	E = aan
	F = pC
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
uF:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = j4
	aah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+148)) = uint8(aah)
	goto uA
a:
	return 0
uG:
	aam = *(*int32)(unsafe.Add(a, uint32(pC+Aj*20)+8))
	Ak = aam - 1
	goto uH
dD:
	Ap = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if Ap != 0 {
		goto uI
	}
	aaA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aaA
	Fn19986(m, e, 8580673, c+48)
	a = m.M
	aaB = m.ExcPending
	if aaB != 0 {
		goto a
	}
	goto bd
bc:
	Ao = pE
	goto uB
dE:
	if Am&1 != 0 {
		pE = pD
		goto bc
	}
	aas = Fn19937(m, hq, 1)
	a = m.M
	aat = m.ExcPending
	if aat != 0 {
		goto a
	}
	pE = aas
	goto bc
uI:
	aav = *(*int32)(unsafe.Add(a, uint32(Ap<<2)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aav
	Fn19986(m, e, 8924323, c+80)
	a = m.M
	aaw = m.ExcPending
	if aaw != 0 {
		goto a
	}
	Aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if Aq == 0 {
		goto bd
	}
	aax = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = Aq
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aax
	aay = Fn20114(m, d, 8569761, c - -64)
	a = m.M
	aaz = m.ExcPending
	if aaz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aay
	goto bd
uC:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 5
	cG = x
	cH = 5
	goto i
uD:
	Ar = 1
	goto uE
uw:
	Fn20309(m, j5)
	a = m.M
	aaK = m.ExcPending
	if aaK != 0 {
		goto a
	}
	goto ux
uu:
	Fn20309(m, j6)
	a = m.M
	aaP = m.ExcPending
	if aaP != 0 {
		goto a
	}
	goto uv
us:
	Fn20309(m, j7)
	a = m.M
	aaV = m.ExcPending
	if aaV != 0 {
		goto a
	}
	goto ut
um:
	Fn20309(m, bC)
	a = m.M
	aa1 = m.ExcPending
	if aa1 != 0 {
		goto a
	}
	goto un
uo:
	aa3 = Fn28022(m, pF)
	a = m.M
	pG = aa3 & 1073741823
	goto up
uq:
	aa4 = Fn19988(m, bC, pF, -1, 1, 0)
	a = m.M
	aa5 = m.ExcPending
	if aa5 != 0 {
		goto a
	}
	if aa4 != 0 {
		do = e
		eq = b
		er = c
		es = d
		et = k
		eu = f
		eC = i
		ev = h
		eD = g
		goto p
	}
	pH = int32(*(*uint16)(unsafe.Add(a, uint32(bC)+16)))
	if pH&2 == 0 {
		goto uJ
	}
	aa6 = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+18)))
	if l == aa6 {
		pI = pH
		goto dF
	}
	aa7 = Fn20065(m, bC, l)
	a = m.M
	aa8 = m.ExcPending
	if aa8 != 0 {
		goto a
	}
	if aa7 != 0 {
		aF = e
		aG = b
		aH = c
		aD = d
		aI = k
		aJ = f
		aL = i
		aK = h
		aM = g
		goto e
	}
	aa9 = int32(*(*uint16)(unsafe.Add(a, uint32(bC)+16)))
	pI = aa9
dF:
	As = 0
	*(*int32)(unsafe.Add(a, uint32(bC)+24)) = As
	aba = pI | 8192
	*(*uint16)(unsafe.Add(a, uint32(bC)+16)) = uint16(aba)
	abb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if abb == 249 {
		goto uK
	}
uL:
	abe = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = abe
	abf = 249
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(abf)
	At = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = At
	Au = At
	pJ = As
	goto ur
uJ:
	*(*uint8)(unsafe.Add(a, uint32(bC)+18)) = uint8(l)
	pI = pH
	goto dF
uK:
	abc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn19945(m, d, abc)
	a = m.M
	abd = m.ExcPending
	if abd != 0 {
		goto a
	}
	goto uL
uk:
	Fn20309(m, eI)
	a = m.M
	abl = m.ExcPending
	if abl != 0 {
		goto a
	}
	goto ul
ud:
	Fn20309(m, j9)
	a = m.M
	abr = m.ExcPending
	if abr != 0 {
		goto a
	}
	abs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Ax = abs
	goto ue
uf:
	pL = 257
	goto ug
ui:
	Fn19989(m, fX)
	a = m.M
	abw = m.ExcPending
	if abw != 0 {
		goto a
	}
	goto uj
t9:
	Fn20309(m, bD)
	a = m.M
	abD = m.ExcPending
	if abD != 0 {
		goto a
	}
	goto ua
ub:
	abF = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+17)))
	if abF&144 == 0 {
		goto uM
	}
uN:
	Fn20049(m, bD)
	a = m.M
	abH = m.ExcPending
	if abH != 0 {
		goto a
	}
uO:
	abI = 1040
	*(*uint16)(unsafe.Add(a, uint32(bD)+16)) = uint16(abI)
	abJ = 1
	*(*uint8)(unsafe.Add(a, uint32(bD)+18)) = uint8(abJ)
	*(*int64)(unsafe.Add(a, uint32(bD)+8)) = 0
	AF = 0
	if AF < pM {
		goto uP
	}
	AG = AF
uQ:
	*(*int32)(unsafe.Add(a, uint32(bD))) = AG
	abK = Fn20051(m, bD)
	a = m.M
	abL = m.ExcPending
	if abL != 0 {
		goto a
	}
	if abK == 0 {
		goto uc
	}
	aF = e
	aG = b
	aH = c
	aD = d
	aI = k
	aJ = f
	aL = i
	aK = h
	aM = g
	goto e
uM:
	abG = *(*int32)(unsafe.Add(a, uint32(bD)+24))
	if abG == 0 {
		goto uO
	}
	goto uN
uP:
	AG = pM
	goto uQ
t5:
	AK = *(*int32)(unsafe.Add(a, uint32(ka-28)))
	if AJ&1024 != 0 {
		goto uR
	}
	AL = AK
uS:
	abR = *(*int32)(unsafe.Add(a, uint32(ka-20)))
	abS = *(*int32)(unsafe.Add(a, uint32(abR)+120))
	if abS < AL {
		do = e
		eq = b
		er = c
		es = d
		et = k
		eu = f
		eC = i
		ev = h
		eD = g
		goto p
	}
	goto t6
uR:
	abQ = *(*int32)(unsafe.Add(a, uint32(kb)))
	AL = abQ + AK
	goto uS
t7:
	Fn19989(m, fY)
	a = m.M
	abV = m.ExcPending
	if abV != 0 {
		goto a
	}
	goto t8
t0:
	ab1 = *(*int32)(unsafe.Add(a, uint32(cn+24)))
	if ab1 == 0 {
		goto t2
	}
	goto t1
t3:
	ab5 = Fn20060(m, cn)
	a = m.M
	ab6 = m.ExcPending
	if ab6 != 0 {
		goto a
	}
	if ab5 != 0 {
		aF = e
		aG = b
		aH = c
		aD = d
		aI = k
		aJ = f
		aL = i
		aK = h
		aM = g
		goto e
	}
	goto t4
tW:
	Fn20310(m, cR, hr, 16384)
	a = m.M
	acb = m.ExcPending
	if acb != 0 {
		goto a
	}
	acc = int32(*(*uint16)(unsafe.Add(a, uint32(cR+16))))
	kc = acc
	goto dB
tX:
	ace = Fn20060(m, cR)
	a = m.M
	acf = m.ExcPending
	if acf != 0 {
		goto a
	}
	if ace != 0 {
		aF = e
		aG = b
		aH = c
		aD = d
		aI = k
		aJ = f
		aL = i
		aK = h
		aM = g
		goto e
	}
	acg = int32(*(*uint16)(unsafe.Add(a, uint32(cR+16))))
	pT = acg
	goto tY
tU:
	Fn20310(m, eK, hs, 16384)
	a = m.M
	acm = m.ExcPending
	if acm != 0 {
		goto a
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
tT:
	Fn19987(m, kd, WM)
	a = m.M
	acu = m.ExcPending
	if acu != 0 {
		goto a
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
tR:
	acA = *(*int32)(unsafe.Add(a, uint32(d)+220))
	acB = *(*int32)(unsafe.Add(a, uint32(d)+216))
	acC = m.T0[acB].(func(*base.Module, int32, int32, int32, int32) int32)(m, 4, acA, e, 0)
	a = m.M
	acD = m.ExcPending
	if acD != 0 {
		goto a
	}
	goto tS
tE:
	acG = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+17)))
	if acG&144 == 0 {
		acI = 1
		*(*uint16)(unsafe.Add(a, uint32(bt)+16)) = uint16(acI)
		y = e
		z = b
		A = c
		B = d
		C = x
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	Fn19989(m, bt)
	a = m.M
	acH = m.ExcPending
	if acH != 0 {
		goto a
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
tF:
	acJ = Fn20306(m, dt, l, 0)
	a = m.M
	acK = m.ExcPending
	if acK != 0 {
		goto a
	}
	if acJ == 0 {
		goto tH
	}
	aF = e
	aG = b
	aH = c
	aD = d
	aI = k
	aJ = f
	aL = i
	aK = h
	aM = g
	goto e
tI:
	acP = Fn20306(m, co, l, 0)
	a = m.M
	acQ = m.ExcPending
	if acQ != 0 {
		goto a
	}
	if acP == 0 {
		goto tK
	}
	aF = e
	aG = b
	aH = c
	aD = d
	aI = k
	aJ = f
	aL = i
	aK = h
	aM = g
	goto e
tL:
	A4 = *(*int32)(unsafe.Add(a, uint32(co)+12))
	if A4 != 0 {
		goto uT
	}
uU:
	*(*uint16)(unsafe.Add(a, uint32(co)+16)) = uint16(A2)
	goto tM
uT:
	acY = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	acZ = *(*int32)(unsafe.Add(a, uint32(co)+8))
	base.MemoryCopy(m, acY, acZ, A4)
	goto uU
tN:
	ac0 = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	ac1 = *(*int32)(unsafe.Add(a, uint32(co)+12))
	ac2 = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	base.MemoryCopy(m, ac0+ac1, ac2, A5)
	goto tO
tP:
	WN = pc & 4294967294
	goto tQ
tA:
	A8 = A7
	A9 = pY
	goto tB
tC:
	Bb = Ba
	goto tD
tz:
	Fn19987(m, kg, 0)
	a = m.M
	adh = m.ExcPending
	if adh != 0 {
		goto a
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
tj:
	adm = int32(*(*uint8)(unsafe.Add(a, uint32(fZ)+17)))
	if adm&144 == 0 {
		ado = 1
		*(*uint16)(unsafe.Add(a, uint32(fZ)+16)) = uint16(ado)
		y = e
		z = b
		A = c
		B = d
		C = x
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	Fn19989(m, fZ)
	a = m.M
	adn = m.ExcPending
	if adn != 0 {
		goto a
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
tk:
	aT2 = *(*int64)(unsafe.Add(a, uint32(eL)))
	dv = eM
	bO = aT2
	goto J
tl:
	zS = *(*float64)(unsafe.Add(a, uint32(eL)))
	if base.F64_lt(zS, float64(-9.223372036854775e+18)) != 0 {
		goto uV
	}
	if base.F64_gt(zS, float64(9.223372036854775e+18)) != 0 {
		goto uW
	}
	dv = eM
	bO = base.I64_trunc_sat_f64_s(zS)
	goto J
uV:
	dv = eM
	bO = int64(-9223372036854775807 - 1)
	goto J
uW:
	dv = eM
	bO = 9223372036854775807
	goto J
tm:
	aT4 = *(*int64)(unsafe.Add(a, uint32(du)))
	br = aT4
	goto K
tn:
	zT = *(*float64)(unsafe.Add(a, uint32(du)))
	if base.F64_lt(zT, float64(-9.223372036854775e+18)) != 0 {
		goto uX
	}
	if base.F64_gt(zT, float64(9.223372036854775e+18)) != 0 {
		goto uY
	}
	br = base.I64_trunc_sat_f64_s(zT)
	goto K
uX:
	br = int64(-9223372036854775807 - 1)
	goto K
uY:
	br = 9223372036854775807
	goto K
tp:
	fJ = bO | br
	goto L
to:
	fJ = bO & br
	goto L
tq:
	p1 = -45 - p0
	goto tr
ts:
	WQ = 64
	goto tt
tu:
	jR = WQ
	goto tv
tw:
	WR = 0
	fJ = WR - base.I64_extend_i32_u(base.B2i32(p1&255 != 105)&base.B2i32(bO < WR))
	goto L
tx:
	fJ = bO << (uint(jR) % 64)
	goto L
ty:
	fJ = WS
	goto L
th:
	aT6 = *(*int64)(unsafe.Add(a, uint32(b5)))
	eN = cT
	ez = aT6
	goto I
ti:
	zU = *(*float64)(unsafe.Add(a, uint32(b5)))
	if base.F64_lt(zU, float64(-9.223372036854775e+18)) != 0 {
		goto uZ
	}
	if base.F64_gt(zU, float64(9.223372036854775e+18)) != 0 {
		goto u0
	}
	eN = cT
	ez = base.I64_trunc_sat_f64_s(zU)
	goto I
uZ:
	eN = cT
	ez = int64(-9223372036854775807 - 1)
	goto I
u0:
	eN = cT
	ez = 9223372036854775807
	goto I
dA:
	adR = Bj&62016 | 4
	*(*uint16)(unsafe.Add(a, uint32(ki)+16)) = uint16(adR)
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
tf:
	aXp = *(*float64)(unsafe.Add(a, uint32(dw)))
	kj = f0
	pt = aXp
	goto bb
tg:
	aT9 = *(*int64)(unsafe.Add(a, uint32(dw)))
	kj = f0
	pt = base.F64_convert_i64_s(aT9)
	goto bb
td:
	Bk = Fn20051(m, p2)
	a = m.M
	adZ = m.ExcPending
	if adZ != 0 {
		goto a
	}
	if Bk != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = Bk
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	goto te
s4:
	WU = *(*int64)(unsafe.Add(a, uint32(cp)))
	WV = *(*int64)(unsafe.Add(a, uint32(dx)))
	if WV < WU {
		goto u1
	}
	if WU < WV {
		goto u2
	}
	ad4 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[44]))))
	if ad4 != 0 {
		ai = e
		aj = b
		ak = c
		al = d
		am = x
		an = k
		ao = j
		ah = f
		ap = l
		aq = w
		ar = n
		aB = i
		as = h
		at = v
		au = o
		aC = g
		av = p
		aw = q
		ax = r
		ay = s
		az = t
		aA = u
		goto d
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = 0
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
u1:
	ad2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[45]))))
	if ad2 != 0 {
		ai = e
		aj = b
		ak = c
		al = d
		am = x
		an = k
		ao = j
		ah = f
		ap = l
		aq = w
		ar = n
		aB = i
		as = h
		at = v
		au = o
		aC = g
		av = p
		aw = q
		ax = r
		ay = s
		az = t
		aA = u
		goto d
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = 1
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
u2:
	ad3 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[46]))))
	if ad3 != 0 {
		ai = e
		aj = b
		ak = c
		al = d
		am = x
		an = k
		ao = j
		ah = f
		ap = l
		aq = w
		ar = n
		aB = i
		as = h
		at = v
		au = o
		aC = g
		av = p
		aw = q
		ax = r
		ay = s
		az = t
		aA = u
		goto d
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = -1
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
dz:
	hy = Bs
	hz = Bt
	hA = Bu
	f1 = Bv
	hB = 23764391
	goto aq
s5:
	if p4&128 != 0 {
		goto u3
	}
	if p4&16 != 0 {
		ai = e
		aj = b
		ak = c
		al = d
		am = x
		an = k
		ao = j
		ah = f
		ap = l
		aq = w
		ar = n
		aB = i
		as = h
		at = v
		au = o
		aC = g
		av = p
		aw = q
		ax = r
		ay = s
		az = t
		aA = u
		goto d
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = 1
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
u3:
	if bg&256 != 0 {
		goto u4
	}
	if Bo&1 != 0 {
		hy = a1
		hz = bg
		hA = bd
		f1 = 0
		hB = 23764385
		goto aq
	}
u4:
	Bp = 1
	if bg&Bp == 0 {
		Bs = a1
		Bt = bg
		Bu = bd
		Bv = Bp
		goto dz
	}
	hy = a1
	hz = bg
	hA = bd
	f1 = -1
	hB = 23764379
	goto aq
s6:
	if p5&2 == 0 {
		cq = bg
		cr = bd
		goto y
	}
	if bd&46 == 2 {
		goto u5
	}
	kk = bg
u6:
	if kk&46 != 2 {
		cq = kk
		cr = bd
		goto y
	}
	Fn20110(m, cp, 0)
	a = m.M
	ad7 = m.ExcPending
	if ad7 != 0 {
		goto a
	}
	cq = kk
	cr = bd
	goto y
u5:
	Fn20110(m, dx, 0)
	a = m.M
	ad5 = m.ExcPending
	if ad5 != 0 {
		goto a
	}
	ad6 = int32(*(*uint16)(unsafe.Add(a, uint32(cp)+16)))
	kk = ad6
	goto u6
s7:
	ad8 = bd & 65491
	*(*uint16)(unsafe.Add(a, uint32(dx)+16)) = uint16(ad8)
	hw = bg
	kl = bg
	hx = bd
	goto dy
s8:
	hw = bg
	kl = bg
	hx = bd
	goto dy
s9:
	p6 = Br | 2
	goto ta
tb:
	aec = int32(*(*uint16)(unsafe.Add(a, uint32(cp)+16)))
	aed = aec & 65491
	*(*uint16)(unsafe.Add(a, uint32(cp)+16)) = uint16(aed)
	cq = hw
	cr = hx
	goto y
tc:
	cq = hw
	cr = hx
	goto y
sY:
	Bw = 4
	ael = *(*int32)(unsafe.Add(a, uint32(b-Bw)))
	p8 = ael + Bw
	goto sZ
s1:
	aeq = *(*int32)(unsafe.Add(a, uint32(qb)))
	Bz = aeq
	goto s2
s3:
	aet = *(*int32)(unsafe.Add(a, uint32(p9)+16))
	aeu = int32(*(*uint8)(unsafe.Add(a, uint32(aet+hC))))
	if aeu&2 == 0 {
		ko = kn
		goto dG
	}
	aev = int32(*(*uint8)(unsafe.Add(a, uint32(BB)+16)))
	if aev&1 == 0 {
		goto u7
	}
u8:
	ko = 0 - kn
dG:
	if aep&1 != 0 {
		goto u9
	}
	BD = ko
va:
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = BD
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
u7:
	aew = int32(*(*uint8)(unsafe.Add(a, uint32(BC)+16)))
	if aew&1 == 0 {
		ko = kn
		goto dG
	}
	goto u8
u9:
	BD = 0 - ko
	goto va
sW:
	aex = *(*int32)(unsafe.Add(a, uint32(b)+4))
	BG = 20
	y = e
	z = f + aex*BG - BG
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
sX:
	aey = *(*int32)(unsafe.Add(a, uint32(b)+8))
	BH = 20
	y = e
	z = f + aey*BH - BH
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = 0
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
sP:
	aUa = *(*int64)(unsafe.Add(a, uint32(kp)))
	qc = base.B2i32(aUa != 0)
	goto du
sQ:
	aXr = *(*float64)(unsafe.Add(a, uint32(kp)))
	zV = aXr
	goto dv
sR:
	aUb = *(*int64)(unsafe.Add(a, uint32(kr)))
	qd = base.B2i32(aUb != 0)
	goto dw
sS:
	aXt = *(*float64)(unsafe.Add(a, uint32(kr)))
	zW = aXt
	goto dx
sT:
	BJ = 23768432
	goto sU
sV:
	aeG = int32(*(*uint16)(unsafe.Add(a, uint32(hD)+16)))
	aeH = aeG&62016 | 1
	*(*uint16)(unsafe.Add(a, uint32(hD)+16)) = uint16(aeH)
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
sL:
	aUc = *(*int64)(unsafe.Add(a, uint32(ku)))
	qe = base.B2i32(aUc != 0)
	goto dt
sM:
	aeM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	qe = aeM
	goto dt
sN:
	aXv = *(*float64)(unsafe.Add(a, uint32(ku)))
	zX = aXv
	goto ds
sO:
	Fn19987(m, kt, WX)
	a = m.M
	aeQ = m.ExcPending
	if aeQ != 0 {
		goto a
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
sJ:
	kw = int32(*(*uint16)(unsafe.Add(a, uint32(hE)+16)))
	if kw&36 != 0 {
		goto vb
	}
	if kw&1 != 0 {
		goto vc
	}
	if kw&8 != 0 {
		goto vd
	}
	if kw&18 == 0 {
		zY = float64(0)
		goto dH
	}
	aXy = Fn19936(m, hE)
	a = m.M
	aeV = m.ExcPending
	if aeV != 0 {
		goto a
	}
	zY = aXy
dH:
	BM = base.F64_ne(zY, float64(0))
ve:
	BN = BM
vf:
	WY = base.I64_extend_i32_u(base.B2i32(BN == 0))
	aeW = int32(*(*uint8)(unsafe.Add(a, uint32(eO)+17)))
	if aeW&144 != 0 {
		goto vg
	}
	aeY = 4
	*(*uint16)(unsafe.Add(a, uint32(eO)+16)) = uint16(aeY)
	*(*int64)(unsafe.Add(a, uint32(eO))) = WY
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
vb:
	aUd = *(*int64)(unsafe.Add(a, uint32(hE)))
	BN = base.B2i32(aUd != 0)
	goto vf
vc:
	BM = 0
	goto ve
vd:
	aXx = *(*float64)(unsafe.Add(a, uint32(hE)))
	zY = aXx
	goto dH
vg:
	Fn19987(m, eO, WY)
	a = m.M
	aeX = m.ExcPending
	if aeX != 0 {
		goto a
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
sK:
	Fn19989(m, eO)
	a = m.M
	ae0 = m.ExcPending
	if ae0 != 0 {
		goto a
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
sF:
	Fn19989(m, hF)
	a = m.M
	ae5 = m.ExcPending
	if ae5 != 0 {
		goto a
	}
	goto sG
sH:
	aUe = *(*int64)(unsafe.Add(a, uint32(f2)))
	jS = aUe
	goto ap
sI:
	zZ = *(*float64)(unsafe.Add(a, uint32(f2)))
	if base.F64_lt(zZ, float64(-9.223372036854775e+18)) != 0 {
		goto vh
	}
	if base.F64_gt(zZ, float64(9.223372036854775e+18)) != 0 {
		goto vi
	}
	jS = base.I64_trunc_sat_f64_s(zZ)
	goto ap
vh:
	jS = int64(-9223372036854775807 - 1)
	goto ap
vi:
	jS = 9223372036854775807
	goto ap
sE:
	BR = base.I32_div_s(b-BP, int32(20))
	BS = int32(1) << (uint(BR&7) % 32)
	afa = *(*int32)(unsafe.Add(a, uint32(BQ)+20))
	BT = afa + int32(uint32(BR)>>3)
	BU = int32(*(*uint8)(unsafe.Add(a, uint32(BT))))
	if BS&BU != 0 {
		ai = e
		aj = b
		ak = c
		al = d
		am = x
		an = k
		ao = j
		ah = f
		ap = l
		aq = w
		ar = n
		aB = i
		as = h
		at = v
		au = o
		aC = g
		av = p
		aw = q
		ax = r
		ay = s
		az = t
		aA = u
		goto d
	}
	afb = int32(int64(BU) | int64(BS))
	*(*uint8)(unsafe.Add(a, uint32(BT))) = uint8(afb)
	afc = *(*int32)(unsafe.Add(a, uint32(e)+104))
	afd = *(*int32)(unsafe.Add(a, uint32(afc)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = afd
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
sB:
	aUg = *(*int64)(unsafe.Add(a, uint32(kx)))
	if aUg != 0 {
		ai = e
		aj = b
		ak = c
		al = d
		am = x
		an = k
		ao = j
		ah = f
		ap = l
		aq = w
		ar = n
		aB = i
		as = h
		at = v
		au = o
		aC = g
		av = p
		aw = q
		ax = r
		ay = s
		az = t
		aA = u
		goto d
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
sC:
	afg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if afg != 0 {
		ai = e
		aj = b
		ak = c
		al = d
		am = x
		an = k
		ao = j
		ah = f
		ap = l
		aq = w
		ar = n
		aB = i
		as = h
		at = v
		au = o
		aC = g
		av = p
		aw = q
		ax = r
		ay = s
		az = t
		aA = u
		goto d
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
sD:
	aXz = *(*float64)(unsafe.Add(a, uint32(kx)))
	z0 = aXz
	goto dq
sz:
	aUh = *(*int64)(unsafe.Add(a, uint32(kz)))
	if aUh == 0 {
		ai = e
		aj = b
		ak = c
		al = d
		am = x
		an = k
		ao = j
		ah = f
		ap = l
		aq = w
		ar = n
		aB = i
		as = h
		at = v
		au = o
		aC = g
		av = p
		aw = q
		ax = r
		ay = s
		az = t
		aA = u
		goto d
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
sA:
	if kA&8 != 0 {
		goto vj
	}
	if kA&18 == 0 {
		ai = e
		aj = b
		ak = c
		al = d
		am = x
		an = k
		ao = j
		ah = f
		ap = l
		aq = w
		ar = n
		aB = i
		as = h
		at = v
		au = o
		aC = g
		av = p
		aw = q
		ax = r
		ay = s
		az = t
		aA = u
		goto d
	}
	aXC = Fn19936(m, kz)
	a = m.M
	afj = m.ExcPending
	if afj != 0 {
		goto a
	}
	ZG = aXC
vk:
	if base.F64_eq(ZG, float64(0)) != 0 {
		ai = e
		aj = b
		ak = c
		al = d
		am = x
		an = k
		ao = j
		ah = f
		ap = l
		aq = w
		ar = n
		aB = i
		as = h
		at = v
		au = o
		aC = g
		av = p
		aw = q
		ax = r
		ay = s
		az = t
		aA = u
		goto d
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
vj:
	aXB = *(*float64)(unsafe.Add(a, uint32(kz)))
	ZG = aXB
	goto vk
sy:
	BX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	afn = *(*int32)(unsafe.Add(a, uint32(e)+96))
	BY = *(*int32)(unsafe.Add(a, uint32(afn+BW<<2)))
	afo = int32(*(*uint16)(unsafe.Add(a, uint32(BY)+54)))
	if !(BX < afo) {
		B0 = 1
		afq = *(*int32)(unsafe.Add(a, uint32(b)+16))
		kB = B0 << (uint(afq-B0) % 32)
		goto ba
	}
	qg = *(*int32)(unsafe.Add(a, uint32(BY+BX<<2+84)))
	if !(12 <= uint32(qg)) {
		afp = int32(*(*uint8)(unsafe.Add(a, uint32(qg)+uint32(_consts[47]))))
		kB = afp
		goto ba
	}
	if qg&1 != 0 {
		goto vl
	}
	BZ = 8
vm:
	kB = BZ
	goto ba
vl:
	BZ = 4
	goto vm
vn:
	afD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kC = j + afD*40
	afE = int32(*(*uint8)(unsafe.Add(a, uint32(kC)+17)))
	if afE&144 != 0 {
		goto vo
	}
	afG = 4
	*(*uint16)(unsafe.Add(a, uint32(kC)+16)) = uint16(afG)
	*(*int64)(unsafe.Add(a, uint32(kC))) = 0
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
sv:
	afx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	afy = int32(*(*uint8)(unsafe.Add(a, uint32(j+afx*40)+16)))
	if afy&1 == 0 {
		goto vn
	}
	goto sw
sx:
	Fn19989(m, qh)
	a = m.M
	afB = m.ExcPending
	if afB != 0 {
		goto a
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
vo:
	Fn19987(m, kC, 0)
	a = m.M
	afF = m.ExcPending
	if afF != 0 {
		goto a
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
su:
	Fn19989(m, qi)
	a = m.M
	afO = m.ExcPending
	if afO != 0 {
		goto a
	}
	ai = e
	aj = b
	ak = c
	al = d
	am = x
	an = k
	ao = j
	ah = f
	ap = l
	aq = w
	ar = n
	aB = i
	as = h
	at = v
	au = o
	aC = g
	av = p
	aw = q
	ax = r
	ay = s
	az = t
	aA = u
	goto d
dI:
	Fn20079(m, f5)
	a = m.M
	af9 = m.ExcPending
	if af9 != 0 {
		goto a
	}
	aga = *(*int32)(unsafe.Add(a, uint32(f5)+44))
	*(*int32)(unsafe.Add(a, uint32(ag)+72)) = aga
	agb = *(*int32)(unsafe.Add(a, uint32(f5)+116))
	agc = *(*int32)(unsafe.Add(a, uint32(agb)+60))
	Ck = *(*int32)(unsafe.Add(a, uint32(f5)+40))
	qo = agc - Ck
	Cl = 0
	if Cl < qo {
		goto vp
	}
	Cm = Cl
vq:
	Cn = int32(*(*uint16)(unsafe.Add(a, uint32(f5)+48)))
	if qo < Cn {
		goto vr
	}
	Co = Cn
vs:
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = Co
	fB = Ch
	bl = Ck
	jt = Ci
	ju = Cj
	goto b8
vt:
	f5 = Ce
	Ch = Cf
	Ci = Cg
	Cj = 0
	goto dI
dJ:
	goto vt
dK:
	Cc = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if Cc != 0 {
		goto vu
	}
vv:
	qn = Fn20316(m, ag)
	a = m.M
	af8 = m.ExcPending
	if af8 != 0 {
		goto a
	}
	if qn == 0 {
		Ce = B9
		Cf = Ca
		Cg = qn
		goto dJ
	}
	V = e
	W = b
	X = c
	Y = d
	Z = qn
	aa = qm
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
sr:
	afV = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+2)))
	if afV != 0 {
		Ux = kD
		oL = hG
		oM = f3
		goto b9
	}
	qk = *(*int32)(unsafe.Add(a, uint32(ag)+36))
	afW = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+3)))
	if afW != 0 {
		B8 = qj
		B9 = qk
		Ca = kD
		Cb = hG
		qm = f3
		goto dK
	}
	afX = int32(*(*uint8)(unsafe.Add(a, uint32(qk))))
	if afX != 0 {
		goto a9
	}
	f5 = qk
	Ch = kD
	Ci = hG
	Cj = f3
	goto dI
st:
	af2 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+2)))
	if af2 != 0 {
		goto vw
	}
	ql = *(*int32)(unsafe.Add(a, uint32(ag)+36))
	af3 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+3)))
	if af3 != 0 {
		goto vx
	}
	af4 = int32(*(*uint8)(unsafe.Add(a, uint32(ql))))
	if af4 != 0 {
		goto a9
	}
	Ce = ql
	Cf = kE
	Cg = f4
	goto dJ
vw:
	Ux = kE
	oL = f4
	oM = 0
	goto b9
vx:
	B8 = B4
	B9 = ql
	Ca = kE
	Cb = f4
	qm = 0
	goto dK
vy:
	B3 = ag + 32
	qj = B8
	hG = Cb
	f3 = qm
	cU = Cd - 1
	goto sq
vu:
	Cd = *(*int32)(unsafe.Add(a, uint32(Cc+cU<<2+4)))
	if Cd != 0 {
		goto vy
	}
	goto vv
vp:
	Cm = qo
	goto vq
vr:
	Co = Cm
	goto vs
sf:
	Cs = *(*int32)(unsafe.Add(a, uint32(e)+200))
	if Cs == 0 {
		goto X
	}
	kG = Cs
	goto sg
sh:
	Ct = Fn20104(m, e, kG)
	a = m.M
	agl = m.ExcPending
	if agl != 0 {
		goto a
	}
	agm = *(*int32)(unsafe.Add(a, uint32(d)+220))
	agn = *(*int32)(unsafe.Add(a, uint32(d)+216))
	m.T0[agn].(func(*base.Module, int32, int32))(m, agm, Ct)
	a = m.M
	ago = m.ExcPending
	if ago != 0 {
		goto a
	}
	Fn19931(m, Ct)
	a = m.M
	agp = m.ExcPending
	if agp != 0 {
		goto a
	}
	goto X
si:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = kG
	Cu = Fn20114(m, d, 8579195, c+96)
	a = m.M
	agr = m.ExcPending
	if agr != 0 {
		goto a
	}
	ags = *(*int32)(unsafe.Add(a, uint32(d)+220))
	agt = *(*int32)(unsafe.Add(a, uint32(d)+216))
	agu = m.T0[agt].(func(*base.Module, int32, int32, int32, int32) int32)(m, 1, ags, e, Cu)
	a = m.M
	agv = m.ExcPending
	if agv != 0 {
		goto a
	}
	Fn19945(m, d, Cu)
	a = m.M
	agw = m.ExcPending
	if agw != 0 {
		goto a
	}
	goto X
sj:
	cV = CA
	qq = 0
vz:
	agD = int32(*(*uint8)(unsafe.Add(a, uint32(cV+20))))
	if agD == 15 {
		goto vA
	}
vB:
	agE = int32(*(*uint8)(unsafe.Add(a, uint32(cV+40))))
	if agE == 15 {
		goto vC
	}
vD:
	agF = int32(*(*uint8)(unsafe.Add(a, uint32(cV+60))))
	if agF == 15 {
		goto vE
	}
vF:
	CB = cV + 80
	agG = int32(*(*uint8)(unsafe.Add(a, uint32(CB))))
	if agG == 15 {
		goto vG
	}
vH:
	CC = qq + 4
	if Cx&-4 != CC {
		cV = CB
		qq = CC
		goto vz
	}
	if Cz == 0 {
		goto so
	}
	CD = qq + 5
	goto sk
vA:
	*(*int32)(unsafe.Add(a, uint32(cV+24))) = 0
	goto vB
vC:
	*(*int32)(unsafe.Add(a, uint32(cV+44))) = 0
	goto vD
vE:
	*(*int32)(unsafe.Add(a, uint32(cV - -64))) = 0
	goto vF
vG:
	*(*int32)(unsafe.Add(a, uint32(cV+84))) = 0
	goto vH
sm:
	*(*int32)(unsafe.Add(a, uint32(kH+4))) = 0
	goto sn
r9:
	W0 = 0
	goto sd
sb:
	aUi = *(*int64)(unsafe.Add(a, uint32(hH)))
	fL = aUi + fK
	goto W
sc:
	z1 = *(*float64)(unsafe.Add(a, uint32(hH)))
	if base.F64_lt(z1, float64(-9.223372036854775e+18)) != 0 {
		goto vI
	}
	if base.F64_gt(z1, float64(9.223372036854775e+18)) != 0 {
		goto vJ
	}
	fL = base.I64_trunc_sat_f64_s(z1) + fK
	goto W
vI:
	fL = fK - int64(-9223372036854775807-1)
	goto W
vJ:
	fL = fK + 9223372036854775807
	goto W
se:
	agN = *(*int32)(unsafe.Add(a, uint32(e)+196))
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = agN + 1
	ai = e
	aj = b
	ak = c
	al = d
	am = x
	an = k
	ao = j
	ah = f
	ap = l
	aq = w
	ar = n
	aB = i
	as = h
	at = v
	au = o
	aC = g
	av = p
	aw = q
	ax = r
	ay = s
	az = t
	aA = u
	goto d
r4:
	W2 = 0
	goto r8
r6:
	aUj = *(*int64)(unsafe.Add(a, uint32(hI)))
	fN = aUj + fM
	goto V
r7:
	z2 = *(*float64)(unsafe.Add(a, uint32(hI)))
	if base.F64_lt(z2, float64(-9.223372036854775e+18)) != 0 {
		goto vK
	}
	if base.F64_gt(z2, float64(9.223372036854775e+18)) != 0 {
		goto vL
	}
	fN = base.I64_trunc_sat_f64_s(z2) + fM
	goto V
vK:
	fN = fM - int64(-9223372036854775807-1)
	goto V
vL:
	fN = fM + 9223372036854775807
	goto V
r3:
	agX = CT & 63487
	*(*uint16)(unsafe.Add(a, uint32(kI)+16)) = uint16(agX)
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
r1:
	W4 = int64(*(*uint8)(unsafe.Add(a, uint32(CW)+19)))
	ag2 = int32(*(*uint8)(unsafe.Add(a, uint32(eP)+17)))
	if ag2&144 == 0 {
		ag4 = 4
		*(*uint16)(unsafe.Add(a, uint32(eP)+16)) = uint16(ag4)
		*(*int64)(unsafe.Add(a, uint32(eP))) = W4
		y = e
		z = b
		A = c
		B = d
		C = x
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	Fn19987(m, eP, W4)
	a = m.M
	ag3 = m.ExcPending
	if ag3 != 0 {
		goto a
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
r2:
	Fn19989(m, eP)
	a = m.M
	ag6 = m.ExcPending
	if ag6 != 0 {
		goto a
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
rV:
	kJ = eQ
	goto rX
rZ:
	C7 = int32(*(*uint16)(unsafe.Add(a, uint32(dy)+16)))
	C8 = 514
	if C7&C8 != C8 {
		goto dL
	}
	ahj = int32(*(*uint8)(unsafe.Add(a, uint32(dy)+18)))
	if ahj != 1 {
		goto dL
	}
	ahk = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	qA = ahk
dM:
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = qA
	Fn19986(m, e, 8580673, c+528)
	a = m.M
	ahn = m.ExcPending
	if ahn != 0 {
		goto a
	}
	aho = *(*int32)(unsafe.Add(a, uint32(bm)+20))
	kK = aho
	goto r0
dL:
	if C7&1 != 0 {
		qA = 0
		goto dM
	}
	ahl = Fn19937(m, dy, 1)
	a = m.M
	ahm = m.ExcPending
	if ahm != 0 {
		goto a
	}
	qA = ahl
	goto dM
rR:
	Fn20309(m, kM)
	a = m.M
	ahv = m.ExcPending
	if ahv != 0 {
		goto a
	}
	goto rS
rT:
	qC = *(*int32)(unsafe.Add(a, uint32(kN)+4))
	ahz = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(qC)+4)) = ahz
	ahA = *(*int32)(unsafe.Add(a, uint32(qC)))
	C9 = *(*int32)(unsafe.Add(a, uint32(qC)+48))
	if uint32(qB) < uint32(C9) {
		goto vM
	}
	qD = qB
vN:
	*(*int32)(unsafe.Add(a, uint32(ahA)+160)) = qD
	Db = qD
	goto rU
vM:
	qD = C9
	goto vN
rP:
	Fn20309(m, kO)
	a = m.M
	ahH = m.ExcPending
	if ahH != 0 {
		goto a
	}
	goto rQ
rK:
	cs = Df
	ct = qF
	Dh = Dg
vO:
	*(*int32)(unsafe.Add(a, uint32(ct))) = cs
	*(*int32)(unsafe.Add(a, uint32(ct+28))) = cs + 280
	*(*int32)(unsafe.Add(a, uint32(ct+24))) = cs + 240
	*(*int32)(unsafe.Add(a, uint32(ct+20))) = cs + 200
	*(*int32)(unsafe.Add(a, uint32(ct+16))) = cs + 160
	*(*int32)(unsafe.Add(a, uint32(ct+12))) = cs + 120
	Di = 8
	*(*int32)(unsafe.Add(a, uint32(ct+Di))) = cs + 80
	*(*int32)(unsafe.Add(a, uint32(ct+4))) = cs + 40
	Dj = cs + 320
	qG = Dh + Di
	if hJ&2147483640 != qG {
		cs = Dj
		ct = ct + 32
		Dh = qG
		goto vO
	}
	if De == 0 {
		goto dn
	}
	Dk = Dj
	Dl = qG
	goto rL
rN:
	ahU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ahU != 0 {
		goto vP
	}
vQ:
	aUn = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aUn + 1
	y = e
	z = b
	A = c
	B = d
	C = eR
	D = 0
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
vP:
	aUm = *(*int64)(unsafe.Add(a, uint32(c)+560))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aUm
	goto vQ
rO:
	ahX = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+148)) = uint8(ahX)
	V = e
	W = b
	X = c
	Y = d
	Z = eR
	aa = qJ
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
do:
	aUo = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aUo + 1
	V = e
	W = b
	X = c
	Y = d
	Z = eR
	aa = k
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
rH:
	ah1 = 1
	*(*uint8)(unsafe.Add(a, uint32(hK)+18)) = uint8(ah1)
	goto dm
rI:
	aUp = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aUp & -67108865
	goto rJ
rB:
	aip = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+17)))
	if aip&144 == 0 {
		air = 1
		*(*uint16)(unsafe.Add(a, uint32(bu)+16)) = uint16(air)
		y = e
		z = b
		A = c
		B = d
		C = x
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	Fn19989(m, bu)
	a = m.M
	aiq = m.ExcPending
	if aiq != 0 {
		goto a
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
rC:
	if Du&36864 != 0 {
		goto vR
	}
vS:
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	aiw = 1025
	*(*uint16)(unsafe.Add(a, uint32(bu)+16)) = uint16(aiw)
	goto rD
vR:
	Fn19989(m, bu)
	a = m.M
	aiv = m.ExcPending
	if aiv != 0 {
		goto a
	}
	goto vS
rE:
	aiF = Fn20052(m, bu)
	a = m.M
	aiG = m.ExcPending
	if aiG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = aiF
	Fn19986(m, e, 8580673, c+512)
	a = m.M
	aiH = m.ExcPending
	if aiH != 0 {
		goto a
	}
	aiI = *(*int32)(unsafe.Add(a, uint32(c)+684))
	kR = aiI
	goto rF
rG:
	*(*uint8)(unsafe.Add(a, uint32(bu)+18)) = uint8(l)
	goto dl
ry:
	f8 = j + qQ*40 + 120
	f9 = qS
	DB = DA
vT:
	*(*int32)(unsafe.Add(a, uint32(f9+12))) = f8 + 80
	DC = 40
	*(*int32)(unsafe.Add(a, uint32(f9+8))) = f8 + DC
	DD = 4
	*(*int32)(unsafe.Add(a, uint32(f9+DD))) = f8
	*(*int32)(unsafe.Add(a, uint32(f9))) = f8 - DC
	qT = DB + DD
	if hL&2147483644 != qT {
		f8 = f8 + 160
		f9 = f9 + 16
		DB = qT
		goto vT
	}
	if Dz == 0 {
		goto dk
	}
	qU = qT
	goto rz
rv:
	ai4 = *(*int32)(unsafe.Add(a, _consts[48]))
	DI = m.T0[ai4].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	ai5 = m.ExcPending
	if ai5 != 0 {
		goto a
	}
	ai6 = *(*int32)(unsafe.Add(a, _consts[49]))
	if uint32(ai6) <= 7 {
		goto vU
	}
vV:
	W7 = *(*int64)(unsafe.Add(a, _consts[50]))
	if W7 <= 0 {
		goto be
	}
	W8 = base.I64_extend_i32_s(DI)
	W9 = int64(*(*uint32)(unsafe.Add(a, _consts[51])))
	if W7-W8 <= W9 {
		goto vW
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = 0
be:
	ai7 = *(*int32)(unsafe.Add(a, _consts[40]))
	kT = m.T0[ai7].(func(*base.Module, int32) int32)(m, DI)
	a = m.M
	ai8 = m.ExcPending
	if ai8 != 0 {
		goto a
	}
	if kT == 0 {
		aF = e
		aG = b
		aH = c
		aD = d
		aI = k
		aJ = f
		aL = i
		aK = h
		aM = g
		goto e
	}
	ai9 = *(*int32)(unsafe.Add(a, _consts[52]))
	aja = m.T0[ai9].(func(*base.Module, int32) int32)(m, kT)
	a = m.M
	ajb = m.ExcPending
	if ajb != 0 {
		goto a
	}
	ajc = *(*int32)(unsafe.Add(a, _consts[51]))
	qX = aja + ajc
	*(*int32)(unsafe.Add(a, _consts[51])) = qX
	ajd = *(*int32)(unsafe.Add(a, _consts[53]))
	if uint32(ajd) < uint32(qX) {
		goto vX
	}
vY:
	aje = 25704452
	ajf = *(*int32)(unsafe.Add(a, _consts[54]))
	qY = ajf + 1
	*(*int32)(unsafe.Add(a, _consts[54])) = qY
	ajg = *(*int32)(unsafe.Add(a, _consts[55]))
	if uint32(qY) <= uint32(ajg) {
		hM = kT
		goto dj
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = qY
	hM = kT
	goto dj
vU:
	*(*int32)(unsafe.Add(a, _consts[49])) = 8
	goto vV
vW:
	*(*int32)(unsafe.Add(a, _consts[22])) = 1
	Xa = *(*int64)(unsafe.Add(a, _consts[56]))
	if Xa == 0 {
		goto be
	}
	if W9 < Xa-W8 {
		goto be
	}
	aF = e
	aG = b
	aH = c
	aD = d
	aI = k
	aJ = f
	aL = i
	aK = h
	aM = g
	goto e
vX:
	*(*int32)(unsafe.Add(a, _consts[53])) = qX
	goto vY
rw:
	Fn20309(m, cW)
	a = m.M
	ajo = m.ExcPending
	if ajo != 0 {
		goto a
	}
	goto rx
rs:
	Fn19989(m, kU)
	a = m.M
	ajv = m.ExcPending
	if ajv != 0 {
		goto a
	}
	goto rt
ru:
	q1 = 0
	if q0 == q1 {
		y = e
		z = b
		A = c
		B = d
		C = kW
		D = q1
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	ajI = Fn19988(m, kU, q0, -1, 1, 14052)
	a = m.M
	ajJ = m.ExcPending
	if ajJ != 0 {
		goto a
	}
	y = e
	z = b
	A = c
	B = d
	C = kW
	D = q1
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
rr:
	ajZ = *(*int32)(unsafe.Add(a, uint32(c)+560))
	*(*int32)(unsafe.Add(a, uint32(DO)+36)) = ajZ
	aj0 = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	*(*int32)(unsafe.Add(a, uint32(eS)+4)) = aj0 + 1
	y = e
	z = b
	A = c
	B = d
	C = q4
	D = q5
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
a7:
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = q6
	y = e
	z = b
	A = c
	B = d
	C = x
	D = 0
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
rg:
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = q6
	V = e
	W = b
	X = c
	Y = d
	Z = 6
	aa = k
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
ri:
	*(*int32)(unsafe.Add(a, uint32(b6)+52)) = eT
	ga = eT
	DT = 0
	goto rj
rk:
	ake = *(*int32)(unsafe.Add(a, uint32(DU)+16))
	DW = ake
	goto rl
rm:
	DX = 0
	*(*int32)(unsafe.Add(a, uint32(ga)+8)) = DX
	*(*int32)(unsafe.Add(a, uint32(b6)+52)) = DX
	Fn20021(m, ga)
	a = m.M
	aki = m.ExcPending
	if aki != 0 {
		goto a
	}
	goto rn
ro:
	akk = *(*int32)(unsafe.Add(a, uint32(b6)+24))
	DY = akk - 1
	*(*int32)(unsafe.Add(a, uint32(b6)+24)) = DY
	if DY != 0 {
		goto rq
	}
	goto rp
a5:
	akZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+577)))
	if akZ&144 == 0 {
		goto vZ
	}
v0:
	Fn20049(m, c+560)
	a = m.M
	ak1 = m.ExcPending
	if ak1 != 0 {
		goto a
	}
v1:
	if hO != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = hO
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	y = e
	z = b
	A = c
	B = d
	C = hO
	D = 0
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
dg:
	if k0&1 != 0 {
		hO = k1
		goto a5
	}
	akv = Fn19937(m, c+560, 1)
	a = m.M
	akw = m.ExcPending
	if akw != 0 {
		goto a
	}
	rc = akv
	goto q6
q7:
	rd = k4 + 1
	D2 = D1
	D3 = D0
v2:
	D4 = (D3 + D2&223) * -1640531535
	D5 = int32(*(*uint8)(unsafe.Add(a, uint32(rd))))
	if D5 != 0 {
		rd = rd + 1
		D2 = D5
		D3 = D4
		goto v2
	}
	re = D4
	goto q8
q9:
	akC = *(*int32)(unsafe.Add(a, uint32(d)+388))
	akD = base.I32_rem_u_s(re, akC)
	D7 = D6 + akD<<3
	D8 = D7
	D9 = D7 + 4
	goto ra
a6:
	rj = *(*int32)(unsafe.Add(a, uint32(ri)+8))
	if rj == 0 {
		goto dN
	}
	Eh = *(*int32)(unsafe.Add(a, uint32(rj)))
	Ei = *(*int32)(unsafe.Add(a, uint32(Eh)+4))
	if Ei == 0 {
		goto dN
	}
	akI = *(*int32)(unsafe.Add(a, uint32(Eh)+20))
	if akI != 0 {
		goto v3
	}
dN:
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4
	akJ = Fn20114(m, d, 8574714, k2)
	a = m.M
	akK = m.ExcPending
	if akK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = akJ
	gb = 1
Y:
	m.G0 = k2 + 16
	hO = gb
	goto a5
v4:
	ri = Ea
	goto a6
dh:
	Eg = Ed - 1
	if Eg != 0 {
		Ec = k5
		Ed = Eg
		goto rb
	}
	goto v4
rd:
	if rh != 0 {
		goto re
	}
	ri = k5
	goto a6
v3:
	Ej = Fn20124(m, d, k3, rj, Ei, n)
	a = m.M
	akL = m.ExcPending
	if akL != 0 {
		goto a
	}
	if Ej != 0 {
		gb = Ej
		goto Y
	}
	k6 = 0
	Ek = *(*int32)(unsafe.Add(a, uint32(k3)+52))
	if Ek == k6 {
		gb = k6
		goto Y
	}
	rk = Ek
v5:
	akM = *(*int32)(unsafe.Add(a, uint32(rk)))
	if d != akM {
		goto v6
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(d)+384))
	akN = base.I32_rem_s(k7, int32(5))
	if akN == 0 {
		goto v7
	}
v8:
	Em = k3 + 52
v9:
	hN = *(*int32)(unsafe.Add(a, uint32(Em)))
	akW = *(*int32)(unsafe.Add(a, uint32(hN)))
	if akW != d {
		Em = hN + 24
		goto v9
	}
	En = *(*int32)(unsafe.Add(a, uint32(d)+384))
	Eo = 1
	*(*int32)(unsafe.Add(a, uint32(d)+384)) = En + Eo
	akX = *(*int32)(unsafe.Add(a, uint32(hN)+12))
	*(*int32)(unsafe.Add(a, uint32(hN)+12)) = akX + Eo
	akY = *(*int32)(unsafe.Add(a, uint32(d)+408))
	*(*int32)(unsafe.Add(a, uint32(akY+En<<2))) = hN
	gb = k6
	goto Y
v6:
	El = *(*int32)(unsafe.Add(a, uint32(rk)+24))
	if El != 0 {
		rk = El
		goto v5
	}
	gb = k6
	goto Y
v7:
	pd = base.I64_extend_i32_s(k7)<<2 + 20
	eU = *(*int32)(unsafe.Add(a, uint32(d)+408))
	if eU == 0 {
		goto wa
	}
	akQ = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(akQ) <= uint32(eU) {
		goto bf
	}
	akR = *(*int32)(unsafe.Add(a, uint32(d)+348))
	if uint32(akR) <= uint32(eU) {
		goto wb
	}
	akS = *(*int32)(unsafe.Add(a, uint32(d)+352))
	if uint32(eU) < uint32(akS) {
		goto bf
	}
	aUs = int64(*(*uint16)(unsafe.Add(a, uint32(d)+310)))
	if uint64(pd) <= uint64(aUs) {
		k8 = eU
		rm = k7
		goto dO
	}
bf:
	akT = Fn19944(m, d, eU, pd)
	a = m.M
	akU = m.ExcPending
	if akU != 0 {
		goto a
	}
	rl = akT
wc:
	if rl == 0 {
		goto wd
	}
	akV = *(*int32)(unsafe.Add(a, uint32(d)+384))
	k8 = rl
	rm = akV
dO:
	rn = k8 + rm<<2
	*(*int32)(unsafe.Add(a, uint32(rn)+16)) = 0
	Xb = 0
	*(*int64)(unsafe.Add(a, uint32(rn)+8)) = Xb
	*(*int64)(unsafe.Add(a, uint32(rn))) = Xb
	*(*int32)(unsafe.Add(a, uint32(d)+408)) = k8
	goto v8
wa:
	akO = Fn19943(m, d, pd)
	a = m.M
	akP = m.ExcPending
	if akP != 0 {
		goto a
	}
	rl = akO
	goto wc
wb:
	if 129 <= uint64(pd) {
		goto bf
	}
	k8 = eU
	rm = k7
	goto dO
wd:
	gb = 7
	goto Y
vZ:
	ak0 = *(*int32)(unsafe.Add(a, uint32(c)+584))
	if ak0 == 0 {
		goto v1
	}
	goto v0
de:
	if bF == 0 {
		goto we
	}
	Ep = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	ro = *(*int32)(unsafe.Add(a, uint32(Ep)))
	Eq = *(*int32)(unsafe.Add(a, uint32(ro)+56))
	if Eq == 0 {
		goto wf
	}
	if eV <= 0 {
		goto dP
	}
	ak3 = *(*int32)(unsafe.Add(a, uint32(d)+408))
	rp = ak3
	Er = eV
wg:
	ak4 = *(*int32)(unsafe.Add(a, uint32(rp)))
	if bF != ak4 {
		goto wh
	}
	Et = 0
	if bF != 0 {
		eX = Et
		goto H
	}
	gc = Et
	goto a4
we:
	y = e
	z = b
	A = c
	B = d
	C = x
	D = 0
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
wf:
	eX = 0
	goto H
dP:
	ak5 = base.I32_rem_s(eV, int32(5))
	if ak5 != 0 {
		goto wi
	}
	pe = base.I64_extend_i32_s(eV)<<2 + 20
	eW = *(*int32)(unsafe.Add(a, uint32(d)+408))
	if eW == 0 {
		goto wj
	}
	ak8 = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(ak8) <= uint32(eW) {
		goto bg
	}
	ak9 = *(*int32)(unsafe.Add(a, uint32(d)+348))
	if uint32(ak9) <= uint32(eW) {
		goto wk
	}
	ala = *(*int32)(unsafe.Add(a, uint32(d)+352))
	if uint32(eW) < uint32(ala) {
		goto bg
	}
	aUt = int64(*(*uint16)(unsafe.Add(a, uint32(d)+310)))
	if uint64(pe) <= uint64(aUt) {
		k9 = eW
		rr = eV
		goto dQ
	}
bg:
	alb = Fn19944(m, d, eW, pe)
	a = m.M
	alc = m.ExcPending
	if alc != 0 {
		goto a
	}
	rq = alb
wl:
	if rq == 0 {
		goto wm
	}
	ald = *(*int32)(unsafe.Add(a, uint32(d)+384))
	k9 = rq
	rr = ald
dQ:
	rs = k9 + rr<<2
	*(*int32)(unsafe.Add(a, uint32(rs)+16)) = 0
	Xc = 0
	*(*int64)(unsafe.Add(a, uint32(rs)+8)) = Xc
	*(*int64)(unsafe.Add(a, uint32(rs))) = Xc
	*(*int32)(unsafe.Add(a, uint32(d)+408)) = k9
	ale = *(*int32)(unsafe.Add(a, uint32(ro)+56))
	alf = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	Ev = ale
	Ew = alf
wn:
	Ex = m.T0[Ev].(func(*base.Module, int32) int32)(m, Ew)
	a = m.M
	alg = m.ExcPending
	if alg != 0 {
		goto a
	}
	if Ex != 0 {
		ru = Ex
		goto q5
	}
	Ey = *(*int32)(unsafe.Add(a, uint32(d)+384))
	Ez = 1
	*(*int32)(unsafe.Add(a, uint32(d)+384)) = Ey + Ez
	alh = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = alh + Ez
	ali = *(*int32)(unsafe.Add(a, uint32(d)+408))
	*(*int32)(unsafe.Add(a, uint32(ali+Ey<<2))) = bF
	alj = *(*int32)(unsafe.Add(a, uint32(d)+504))
	alk = *(*int32)(unsafe.Add(a, uint32(d)+508))
	rt = alj + alk
	if rt == 0 {
		goto wo
	}
	EA = 0
	EB = *(*int32)(unsafe.Add(a, uint32(ro)+80))
	if EB == EA {
		eX = EA
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(bF)+20)) = rt
	all = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	alm = m.T0[EB].(func(*base.Module, int32, int32) int32)(m, all, rt-1)
	a = m.M
	aln = m.ExcPending
	if aln != 0 {
		goto a
	}
	eX = alm
	goto H
wh:
	Es = Er - 1
	if Es != 0 {
		rp = rp + 4
		Er = Es
		goto wg
	}
	goto dP
wi:
	Ev = Eq
	Ew = Ep
	goto wn
wj:
	ak6 = Fn19943(m, d, pe)
	a = m.M
	ak7 = m.ExcPending
	if ak7 != 0 {
		goto a
	}
	rq = ak6
	goto wl
wk:
	if 129 <= uint64(pe) {
		goto bg
	}
	k9 = eW
	rr = eV
	goto dQ
wm:
	Eu = 7
	if bF != 0 {
		eX = Eu
		goto H
	}
	gc = Eu
	goto a4
wo:
	eX = 0
	goto H
qY:
	alq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if alq&4 != 0 {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	goto qZ
bh:
	alW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = alW
	Fn19986(m, e, 8576851, c+496)
	a = m.M
	alX = m.ExcPending
	if alX != 0 {
		goto a
	}
	V = e
	W = b
	X = c
	Y = d
	Z = 262
	aa = dz
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
q0:
	alw = int32(*(*uint8)(unsafe.Add(a, uint32(dA)+24)))
	if alw&64 != 0 {
		goto bh
	}
	goto q1
dR:
	if uint32(rw&255) <= uint32(EJ&255) {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = dz
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(EI)+8)) = uint8(rw)
	y = e
	z = b
	A = c
	B = d
	C = x
	D = dz
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
a3:
	*(*int64)(unsafe.Add(a, uint32(dB)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(dB)+4)) = rv
	*(*int32)(unsafe.Add(a, uint32(dB))) = eY
	alV = *(*int32)(unsafe.Add(a, uint32(dA)+76))
	*(*int32)(unsafe.Add(a, uint32(dA)+76)) = dB
	*(*int32)(unsafe.Add(a, uint32(dB)+12)) = alV
	EI = dB
	EJ = 0
	goto dR
wp:
	alU = int32(*(*uint8)(unsafe.Add(a, uint32(gd)+8)))
	EI = gd
	EJ = alU
	goto dR
q2:
	hP = rx
wq:
	alx = *(*int32)(unsafe.Add(a, uint32(hP)))
	if alx == eY {
		goto bi
	}
	aly = *(*int32)(unsafe.Add(a, uint32(hP)+4))
	if aly != rv {
		goto bi
	}
	ED = rw & 255
	alz = int32(*(*uint8)(unsafe.Add(a, uint32(hP)+8)))
	if ED == alz {
		goto bi
	}
	if ED != 2 {
		goto bh
	}
	alA = int32(*(*uint16)(unsafe.Add(a, uint32(dA)+24)))
	alB = alA | 128
	*(*uint16)(unsafe.Add(a, uint32(dA)+24)) = uint16(alB)
	goto bh
wr:
	gd = rx
ws:
	alC = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	if rv == alC {
		goto wt
	}
wu:
	EF = *(*int32)(unsafe.Add(a, uint32(gd)+12))
	if EF != 0 {
		gd = EF
		goto ws
	}
	goto q3
bi:
	EE = *(*int32)(unsafe.Add(a, uint32(hP)+12))
	if EE != 0 {
		hP = EE
		goto wq
	}
	goto wr
wt:
	alD = *(*int32)(unsafe.Add(a, uint32(gd)))
	if alD == eY {
		goto wp
	}
	goto wu
q4:
	alF = *(*int32)(unsafe.Add(a, _consts[48]))
	EG = m.T0[alF].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	alG = m.ExcPending
	if alG != 0 {
		goto a
	}
	alH = *(*int32)(unsafe.Add(a, _consts[49]))
	if uint32(alH) <= 15 {
		goto wv
	}
ww:
	Xd = *(*int64)(unsafe.Add(a, _consts[50]))
	if Xd <= 0 {
		goto bj
	}
	Xe = base.I64_extend_i32_s(EG)
	Xf = int64(*(*uint32)(unsafe.Add(a, _consts[51])))
	if Xd-Xe <= Xf {
		goto wx
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = 0
bj:
	alI = *(*int32)(unsafe.Add(a, _consts[40]))
	la = m.T0[alI].(func(*base.Module, int32) int32)(m, EG)
	a = m.M
	alJ = m.ExcPending
	if alJ != 0 {
		goto a
	}
	if la == 0 {
		goto wy
	}
	alK = *(*int32)(unsafe.Add(a, _consts[52]))
	alL = m.T0[alK].(func(*base.Module, int32) int32)(m, la)
	a = m.M
	alM = m.ExcPending
	if alM != 0 {
		goto a
	}
	alN = *(*int32)(unsafe.Add(a, _consts[51]))
	ry = alL + alN
	*(*int32)(unsafe.Add(a, _consts[51])) = ry
	alO = *(*int32)(unsafe.Add(a, _consts[53]))
	if uint32(alO) < uint32(ry) {
		goto wz
	}
wA:
	alP = 25704452
	alQ = *(*int32)(unsafe.Add(a, _consts[54]))
	rz = alQ + 1
	*(*int32)(unsafe.Add(a, _consts[54])) = rz
	alR = *(*int32)(unsafe.Add(a, _consts[55]))
	if uint32(rz) <= uint32(alR) {
		dB = la
		goto a3
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = rz
	dB = la
	goto a3
wv:
	*(*int32)(unsafe.Add(a, _consts[49])) = 16
	goto ww
wx:
	*(*int32)(unsafe.Add(a, _consts[22])) = 1
	Xg = *(*int64)(unsafe.Add(a, _consts[56]))
	if Xg == 0 {
		goto bj
	}
	if Xf < Xg-Xe {
		goto bj
	}
	V = e
	W = b
	X = c
	Y = d
	Z = 7
	aa = dz
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
wy:
	V = e
	W = b
	X = c
	Y = d
	Z = 7
	aa = dz
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
wz:
	*(*int32)(unsafe.Add(a, _consts[53])) = ry
	goto wA
qX:
	EM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if EM == 0 {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	al9 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	lb = EM
wB:
	ama = int32(*(*uint16)(unsafe.Add(a, uint32(lb)+152)))
	amb = ama&65532 | (al9+1)&3
	*(*uint16)(unsafe.Add(a, uint32(lb)+152)) = uint16(amb)
	EN = *(*int32)(unsafe.Add(a, uint32(lb)+8))
	if EN != 0 {
		lb = EN
		goto wB
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
qL:
	ai = e
	aj = b
	ak = c
	al = d
	am = x
	an = 0
	ao = j
	ah = f
	ap = l
	aq = w
	ar = n
	aB = i
	as = h
	at = v
	au = o
	aC = g
	av = p
	aw = q
	ax = r
	ay = s
	az = t
	aA = u
	goto d
qM:
	amm = *(*int32)(unsafe.Add(a, uint32(bG)+36))
	amn = base.I32_div_u_s(EQ, amm)
	EY = 0
	rB = amn
	EZ = ld + 1
	goto qP
qN:
	EX = 3
	goto qO
qQ:
	E1 = 2
	E2 = cX - E1
	amr = base.I32_rem_u_s(E2, EZ)
	E3 = E2 - amr
	if E3+1 == rB {
		goto wC
	}
	E4 = E1
wD:
	E5 = E4 + E3
	goto qR
wC:
	E4 = 3
	goto wD
qS:
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(c)+484)) = 77404
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = 8646157
	E7 = 11
	Fn19918(m, E7, 9006668, c+480)
	a = m.M
	ams = m.ExcPending
	if ams != 0 {
		goto a
	}
	V = e
	W = b
	X = c
	Y = d
	Z = E7
	aa = k
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
qT:
	ai = e
	aj = b
	ak = c
	al = d
	am = x
	an = 0
	ao = j
	ah = f
	ap = l
	aq = w
	ar = n
	aB = i
	as = h
	at = v
	au = o
	aC = g
	av = p
	aw = q
	ax = r
	ay = s
	az = t
	aA = u
	goto d
dd:
	Fe = *(*int32)(unsafe.Add(a, uint32(hQ)+44))
	if Fe != 0 {
		hR = Fe
		goto ao
	}
	amE = *(*int32)(unsafe.Add(a, uint32(hQ)+156))
	amF = *(*int32)(unsafe.Add(a, uint32(hQ)+168))
	if uint32(amF) < uint32(amE) {
		goto wE
	}
	amI = Fn20015(m, ge)
	a = m.M
	amJ = m.ExcPending
	if amJ != 0 {
		goto a
	}
	hR = amI
	goto ao
qV:
	hR = 0
	goto ao
wE:
	amG = Fn20014(m, ge)
	a = m.M
	amH = m.ExcPending
	if amH != 0 {
		goto a
	}
	hR = amG
	goto ao
qW:
	ai = e
	aj = b
	ak = c
	al = d
	am = x
	an = 0
	ao = j
	ah = f
	ap = l
	aq = w
	ar = n
	aB = i
	as = h
	at = v
	au = o
	aC = g
	av = p
	aw = q
	ax = r
	ay = s
	az = t
	aA = u
	goto d
pQ:
	bQ = j + Fg*40
	goto pR
pS:
	Fn20374(m, n, d, 8656101)
	a = m.M
	amO = m.ExcPending
	if amO != 0 {
		goto a
	}
	gh = 1
	goto a2
pT:
	Fn20374(m, n, d, 8510595)
	a = m.M
	amQ = m.ExcPending
	if amQ != 0 {
		goto a
	}
	gh = 1
	goto a2
pU:
	Fi = 9357320
	goto pW
pV:
	Fn20374(m, n, d, 8824264)
	a = m.M
	amR = m.ExcPending
	if amR != 0 {
		goto a
	}
	gh = 1
	goto a2
c2:
	if rH&1 != 0 {
		rI = gf
		rJ = rG
		goto c3
	}
	amU = Fn19937(m, bQ, 1)
	a = m.M
	amV = m.ExcPending
	if amV != 0 {
		goto a
	}
	amW = *(*int32)(unsafe.Add(a, uint32(d)+60))
	rI = amU
	rJ = amW
	goto c3
pX:
	am1 = int32(*(*uint8)(unsafe.Add(a, uint32(Fm)+16)))
	Fn = base.B2i32(am1 == 0)
	goto pY
pZ:
	gg = Fq
	goto p0
dS:
	Fn20374(m, n, d, 8500380)
	a = m.M
	ao2 = m.ExcPending
	if ao2 != 0 {
		goto a
	}
	bi = 1
	a3 = bh
	goto f
p1:
	am8 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	Fs = *(*int32)(unsafe.Add(a, uint32(am8)))
	Ft = *(*int32)(unsafe.Add(a, uint32(Fs)+64))
	*(*int64)(unsafe.Add(a, uint32(aO)+88)) = 0
	Fu = *(*int32)(unsafe.Add(a, uint32(Ft)))
	if Fu != 0 {
		goto wF
	}
	rL = rK
	li = Fs
wG:
	anf = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = anf | 8
	aUy = int64(*(*uint8)(unsafe.Add(a, uint32(rL+rF<<4)+8)))
	aUz = *(*int64)(unsafe.Add(a, uint32(d)+32))
	Fv = 23768686
	ang = int32(*(*uint8)(unsafe.Add(a, uint32(li)+15)))
	if ang != 0 {
		lj = Fv
		goto dT
	}
	anh = *(*int32)(unsafe.Add(a, uint32(li)))
	if anh == 25512936 {
		lj = Fv
		goto dT
	}
	Fw = *(*int32)(unsafe.Add(a, uint32(li)+184))
	if Fw == 0 {
		FJ = gg
		goto dU
	}
	lj = Fw
dT:
	if lj == 0 {
		goto bk
	}
	dD = lj + 1
wH:
	ani = int32(*(*uint8)(unsafe.Add(a, uint32(dD-2))))
	if ani != 0 {
		goto bl
	}
	anj = int32(*(*uint8)(unsafe.Add(a, uint32(dD-3))))
	if anj != 0 {
		goto bl
	}
	ank = int32(*(*uint8)(unsafe.Add(a, uint32(dD-4))))
	if ank != 0 {
		goto bl
	}
	anl = int32(*(*uint8)(unsafe.Add(a, uint32(dD-5))))
	if anl == 0 {
		goto wI
	}
bl:
	dD = dD - 1
	goto wH
wF:
	am9 = *(*int32)(unsafe.Add(a, uint32(Fu)+24))
	ana = m.T0[am9].(func(*base.Module, int32, int32) int32)(m, Ft, aO+88)
	a = m.M
	anb = m.ExcPending
	if anb != 0 {
		goto a
	}
	if ana != 0 {
		goto dS
	}
	aUx = *(*int64)(unsafe.Add(a, uint32(aO)+88))
	if 0 < aUx {
		goto dS
	}
	anc = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	and = *(*int32)(unsafe.Add(a, uint32(anc)))
	ane = *(*int32)(unsafe.Add(a, uint32(d)+16))
	rL = ane
	li = and
	goto wG
dU:
	rU = FJ
	FK = rL
	ll = base.I32_wrap_i64(aUy | aUz&24)
	goto p2
dV:
	if b7 != 0 {
		goto wJ
	}
	rT = gg
wK:
	if uint32(rT) < 256 {
		goto wL
	}
	FI = gg
wM:
	FJ = FI
	goto dU
bk:
	b7 = 0
	goto dV
wI:
	anm = Fn28022(m, dD-1)
	a = m.M
	Fx = dD + anm&1073741823
	ann = int32(*(*uint8)(unsafe.Add(a, uint32(Fx))))
	if ann == 0 {
		goto bk
	}
	lk = Fx
wN:
	ano = Fn28015(m, lk, 8775974)
	a = m.M
	anp = Fn28022(m, lk)
	a = m.M
	rM = lk + anp&1073741823 + 1
	if ano == 0 {
		goto wO
	}
	anq = Fn28022(m, rM)
	a = m.M
	Fy = rM + anq&1073741823
	anr = int32(*(*uint8)(unsafe.Add(a, uint32(Fy)+1)))
	if anr != 0 {
		lk = Fy + 1
		goto wN
	}
	goto bk
wO:
	b7 = rM
	goto dV
wJ:
	Fz = aO + 152
	Xi = 0
	ans = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if ans != 48 {
		goto dW
	}
	ant = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+1)))
	if ant|32 != 120 {
		goto dW
	}
	rN = 1
wP:
	FA = 1
	hS = rN + FA
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(b7+rN+FA))))
	if rO == 48 {
		rN = hS
		goto wP
	}
	anu = int32(*(*uint8)(unsafe.Add(a, uint32(rO)+uint32(_consts[57]))))
	if anu&8 == 0 {
		goto wQ
	}
	rP = rO
	rQ = hS
	Xj = Xi
wR:
	rR = 1
	Xk = base.I64_extend_i32_u((int32(uint32(base.I32_extend8_s(rP<<(uint(rR)%32)))>>7)&9+rP)&15) | Xj<<4
	rS = rQ + rR
	FB = int32(*(*uint8)(unsafe.Add(a, uint32(b7+rQ+rR))))
	anv = int32(*(*uint8)(unsafe.Add(a, uint32(FB)+uint32(_consts[57]))))
	if anv&8 != 0 {
		rP = FB
		rQ = rS
		Xj = Xk
		goto wR
	}
	FC = rS
	Xl = Xk
	FD = b7 + rS
wS:
	*(*int64)(unsafe.Add(a, uint32(Fz))) = Xl
	if 16 < FC-hS {
		FF = 2
		goto dX
	}
	anw = int32(*(*uint8)(unsafe.Add(a, uint32(FD))))
	FG = base.B2i32(anw != 0)
wT:
	anB = *(*int32)(unsafe.Add(a, uint32(aO)+152))
	if FG != 0 {
		goto wU
	}
	FH = anB
wV:
	rT = FH
	goto wK
dX:
	FG = FF
	goto wT
dW:
	anx = Fn28029(m, b7, 9160106)
	a = m.M
	FE = anx & 1073741823
	anz = int32(*(*uint8)(unsafe.Add(a, uint32(b7+FE))))
	anA = Fn20109(m, b7, Fz, FE+base.B2i32(anz != 0), 1)
	a = m.M
	FF = anA
	goto dX
wQ:
	FC = hS
	Xl = Xi
	FD = b7 + hS
	goto wS
wU:
	FH = gg
	goto wV
wL:
	FI = rT
	goto wM
p3:
	Xm = 1000000000
	anH = *(*int32)(unsafe.Add(a, uint32(lm)+36))
	anI = *(*int32)(unsafe.Add(a, uint32(lm)+32))
	Xn = base.I64_div_s(0-base.I64_extend_i32_s(ln)<<10, base.I64_extend_i32_s(anH+anI))
	if Xm <= Xn {
		goto wW
	}
	Xo = Xn
wX:
	FM = base.I32_wrap_i64(Xo)
	goto p4
wW:
	Xo = Xm
	goto wX
p5:
	Xp = 1000000000
	anM = *(*int32)(unsafe.Add(a, uint32(lo)+36))
	anN = *(*int32)(unsafe.Add(a, uint32(lo)+32))
	Xq = base.I64_div_s(0-base.I64_extend_i32_s(rV)<<10, base.I64_extend_i32_s(anM+anN))
	if Xp <= Xq {
		goto wY
	}
	Xr = Xq
wZ:
	rW = base.I32_wrap_i64(Xr)
	goto p6
wY:
	Xr = Xp
	goto wZ
p7:
	hT = rW
	goto p8
p9:
	rX = *(*int32)(unsafe.Add(a, uint32(cY)+228))
	if hT < 0 {
		goto w0
	}
	FQ = hT
w1:
	*(*int32)(unsafe.Add(a, uint32(rX)+28)) = FQ
	goto qa
w0:
	anP = *(*int32)(unsafe.Add(a, uint32(rX)+36))
	anQ = *(*int32)(unsafe.Add(a, uint32(rX)+32))
	aUA = base.I64_div_s(0-base.I64_extend_i32_s(hT)<<10, base.I64_extend_i32_s(anP+anQ))
	FQ = base.I32_wrap_i64(aUA)
	goto w1
qb:
	FS = 0
	rZ = FS
	r0 = rY
	r1 = FR
	r2 = gf
	r3 = FS
	goto c4
qc:
	lq = 3
	goto qd
qe:
	FU = 12
	goto qf
qg:
	FV = lq
	goto qh
qi:
	lr = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if bQ != 0 {
		ls = lr
		goto a0
	}
	anZ = *(*int32)(unsafe.Add(a, uint32(aR)))
	F0 = *(*int32)(unsafe.Add(a, uint32(anZ)+504))
	hU = *(*int32)(unsafe.Add(a, uint32(lr)))
	an0 = *(*int32)(unsafe.Add(a, uint32(hU)+104))
	if F0 <= an0 {
		r5 = hU
		hV = lr
		goto c6
	}
	an1 = int32(*(*uint8)(unsafe.Add(a, uint32(hU)+6)))
	if an1 == 0 {
		r5 = hU
		hV = lr
		goto c6
	}
	an2 = Fn20007(m, hU, F0)
	a = m.M
	an3 = m.ExcPending
	if an3 != 0 {
		goto a
	}
	r4 = an2
	goto ql
qj:
	FZ = 0
	goto qk
qm:
	an9 = *(*int32)(unsafe.Add(a, uint32(d)+100))
	aoa = Fn20006(m, aY, an9, rU, 0)
	a = m.M
	aob = m.ExcPending
	if aob != 0 {
		goto a
	}
	if aoa != 0 {
		bi = r6
		a3 = bh
		goto f
	}
	goto qn
qo:
	F4 = 2
	goto qp
qq:
	aoi = int32(*(*uint8)(unsafe.Add(a, uint32(hX)+17)))
	if aoi != base.B2i32(hW != 0) {
		goto qs
	}
	goto qr
qu:
	aoq = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	aor = *(*int32)(unsafe.Add(a, uint32(r9)))
	aos = *(*int32)(unsafe.Add(a, uint32(aor)+108))
	*(*int32)(unsafe.Add(a, uint32(F9))) = aoq + aos
	goto qv
qw:
	aoy = Fn20385(m, aY)
	a = m.M
	aoz = m.ExcPending
	if aoz != 0 {
		goto a
	}
	bi = aoy
	a3 = bh
	goto f
qx:
	Gg = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	aoJ = int32(*(*uint16)(unsafe.Add(a, uint32(Gg)+24)))
	aoK = aoJ & 65533
	*(*uint16)(unsafe.Add(a, uint32(Gg)+24)) = uint16(aoK)
	hZ = 0
	goto a1
qy:
	se = Gh
w2:
	*(*int32)(unsafe.Add(a, uint32(se)+20)) = 1
	Gi = *(*int32)(unsafe.Add(a, uint32(se)+48))
	if Gi != 0 {
		se = Gi
		goto w2
	}
	goto qz
qA:
	aoU = int32(*(*uint8)(unsafe.Add(a, uint32(sf)+18)))
	if aoU != 0 {
		goto w3
	}
	Gk = 1
w4:
	lv = Gk
	goto qB
w3:
	Gk = 2
	goto w4
qC:
	aoX = int32(*(*uint8)(unsafe.Add(a, uint32(h0)+17)))
	if aoX != base.B2i32(lv != 0) {
		goto qE
	}
	goto qD
qF:
	Go = Gm
	goto qG
qH:
	sg = Gs
	goto qI
qJ:
	apc = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	Fn20044(m, apc)
	a = m.M
	apd = m.ExcPending
	if apd != 0 {
		goto a
	}
	Gu = 0
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = Gu
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = Gu
	goto qK
pA:
	Fn20309(m, cZ)
	a = m.M
	api = m.ExcPending
	if api != 0 {
		goto a
	}
	goto pB
pC:
	Gw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Gw == -1 {
		goto w5
	}
	sh = Gw
w6:
	apo = *(*int32)(unsafe.Add(a, uint32(aE)+68))
	app = *(*int32)(unsafe.Add(a, uint32(apo)))
	if app == 0 {
		bR = sh
		goto cZ
	}
	aUD = *(*int64)(unsafe.Add(a, uint32(aE)+80))
	if aUD <= 0 {
		bR = sh
		goto cZ
	}
	goto pD
w5:
	sh = bo
	goto w6
aZ:
	apz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+85)))
	if apz != 0 {
		goto w7
	}
w8:
	if bR == 5 {
		goto w9
	}
	GA = 8769734
xa:
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = GA
	Fn19986(m, e, 8655987, c+464)
	a = m.M
	apB = m.ExcPending
	if apB != 0 {
		goto a
	}
	V = e
	W = b
	X = c
	Y = d
	Z = 1
	aa = k
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
c1:
	if bo == bR {
		goto xb
	}
	Gz = base.B2i32(bo == 5)
	if bo == 5 {
		si = Gz
		goto aZ
	}
	if bR != 5 {
		b9 = bR
		bv = k
		goto j
	}
	si = Gz
	goto aZ
pE:
	b9 = bo
	bv = k
	goto j
pF:
	b9 = bo
	bv = k
	goto j
pG:
	b9 = bo
	bv = k
	goto j
pH:
	b9 = bo
	bv = k
	goto j
pI:
	b9 = bo
	bv = k
	goto j
xb:
	b9 = bo
	bv = k
	goto j
xc:
	if si != 0 {
		goto xd
	}
	if bo == 4 {
		goto xe
	}
xf:
	if k != 0 {
		b9 = bR
		bv = k
		goto j
	}
xg:
	if bR == 5 {
		goto xh
	}
	GS = 1
xi:
	aqh = Fn20012(m, Gv, GS)
	a = m.M
	aqi = m.ExcPending
	if aqi != 0 {
		goto a
	}
	b9 = bR
	bv = aqh
	goto j
w7:
	apA = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if apA < 2 {
		goto xc
	}
	goto w8
w9:
	GA = 8632714
	goto xa
xd:
	apC = m.G0
	h1 = apC - 16
	m.G0 = h1
	GB = *(*int32)(unsafe.Add(a, uint32(aE)+232))
	if GB != 0 {
		sk = GB
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(h1)+12)) = 0
	GC = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+18)))
	switch GC {
	case 0, 5:
		goto xj
	default:
	}
dZ:
	GG = *(*int32)(unsafe.Add(a, uint32(aE)))
	apJ = *(*int32)(unsafe.Add(a, uint32(aE)+236))
	apK = *(*int32)(unsafe.Add(a, uint32(GG)+32))
	sj = m.T0[apK].(func(*base.Module, int32, int32, int32, int32) int32)(m, GG, apJ, 0, h1+12)
	a = m.M
	apL = m.ExcPending
	if apL != 0 {
		goto a
	}
	if sj != 0 {
		ly = sj
		goto d0
	}
	apM = *(*int32)(unsafe.Add(a, uint32(h1)+12))
	if apM == 0 {
		ly = sj
		goto d0
	}
	apN = Fn20241(m, aE)
	a = m.M
	apO = m.ExcPending
	if apO != 0 {
		goto a
	}
	ly = apN
d0:
	if ly != 0 {
		e0 = ly
		goto Z
	}
	GH = *(*int32)(unsafe.Add(a, uint32(aE)+232))
	if GH != 0 {
		sk = GH
		goto dY
	}
	e0 = 0
Z:
	m.G0 = h1 + 16
	if e0 != 0 {
		b9 = bR
		bv = e0
		goto j
	}
	aqd = Fn20318(m, aE, bR)
	a = m.M
	aqe = m.ExcPending
	if aqe != 0 {
		goto a
	}
	goto xg
dY:
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+18)))
	if base.B2i32(4 <= uint32(lz))&base.B2i32(lz != 5) == 0 {
		goto xk
	}
	GL = sk
xl:
	apV = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+11)))
	apW = *(*int32)(unsafe.Add(a, uint32(aE)+168))
	apX = *(*int32)(unsafe.Add(a, uint32(aE)+224))
	GM = Fn20300(m, GL, d, apV, apW, apX)
	a = m.M
	apY = m.ExcPending
	if apY != 0 {
		goto a
	}
	GN = 0
	*(*int32)(unsafe.Add(a, uint32(aE)+232)) = GN
	if GM == GN {
		e0 = 0
		goto Z
	}
	apZ = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+4)))
	if apZ == 0 {
		goto xm
	}
xn:
	e0 = GM
	goto Z
xj:
	apD = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+13)))
	if apD != 0 {
		goto xo
	}
	GD = *(*int32)(unsafe.Add(a, uint32(aE)+64))
	apE = *(*int32)(unsafe.Add(a, uint32(GD)))
	apF = *(*int32)(unsafe.Add(a, uint32(apE)+28))
	GE = m.T0[apF].(func(*base.Module, int32, int32) int32)(m, GD, 1)
	a = m.M
	apG = m.ExcPending
	if apG != 0 {
		goto a
	}
	if GE != 0 {
		e0 = GE
		goto Z
	}
	apH = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+18)))
	GF = apH
xp:
	if GF&255 == 5 {
		goto dZ
	}
	apI = 1
	*(*uint8)(unsafe.Add(a, uint32(aE)+18)) = uint8(apI)
	goto dZ
xo:
	GF = GC
	goto xp
xq:
	GQ = *(*int32)(unsafe.Add(a, uint32(aE)+64))
	GR = *(*int32)(unsafe.Add(a, uint32(GQ)))
	if GR == 0 {
		goto d1
	}
	ap7 = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+13)))
	if ap7 == 0 {
		goto xr
	}
xs:
	aqb = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+18)))
	if aqb == 5 {
		goto d1
	}
	*(*uint8)(unsafe.Add(a, uint32(aE)+18)) = uint8(lz)
d1:
	aqc = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+12)))
	*(*uint8)(unsafe.Add(a, uint32(aE)+19)) = uint8(aqc)
	e0 = GJ
	goto Z
xk:
	apP = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+13)))
	if apP == 0 {
		goto xt
	}
	GK = sk
xu:
	apU = 4
	*(*uint8)(unsafe.Add(a, uint32(aE)+18)) = uint8(apU)
	GL = GK
	goto xl
xt:
	GI = *(*int32)(unsafe.Add(a, uint32(aE)+64))
	apQ = *(*int32)(unsafe.Add(a, uint32(GI)))
	apR = *(*int32)(unsafe.Add(a, uint32(apQ)+28))
	GJ = m.T0[apR].(func(*base.Module, int32, int32) int32)(m, GI, 4)
	a = m.M
	apS = m.ExcPending
	if apS != 0 {
		goto a
	}
	if GJ != 0 {
		goto xq
	}
	apT = *(*int32)(unsafe.Add(a, uint32(aE)+232))
	GK = apT
	goto xu
xm:
	GO = *(*int32)(unsafe.Add(a, uint32(aE)+64))
	GP = *(*int32)(unsafe.Add(a, uint32(GO)))
	if GP == 0 {
		goto d2
	}
	ap0 = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+13)))
	if ap0 == 0 {
		goto xv
	}
xw:
	ap4 = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+18)))
	if ap4 == 5 {
		goto d2
	}
	ap5 = 1
	*(*uint8)(unsafe.Add(a, uint32(aE)+18)) = uint8(ap5)
d2:
	ap6 = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+12)))
	*(*uint8)(unsafe.Add(a, uint32(aE)+19)) = uint8(ap6)
	goto xn
xv:
	ap1 = *(*int32)(unsafe.Add(a, uint32(GP)+32))
	ap2 = m.T0[ap1].(func(*base.Module, int32, int32) int32)(m, GO, 1)
	a = m.M
	ap3 = m.ExcPending
	if ap3 != 0 {
		goto a
	}
	goto xw
xr:
	ap8 = *(*int32)(unsafe.Add(a, uint32(GR)+32))
	ap9 = m.T0[ap8].(func(*base.Module, int32, int32) int32)(m, GQ, lz)
	a = m.M
	aqa = m.ExcPending
	if aqa != 0 {
		goto a
	}
	goto xs
xe:
	aqf = Fn20318(m, aE, 2)
	a = m.M
	aqg = m.ExcPending
	if aqg != 0 {
		goto a
	}
	goto xf
xh:
	GS = 2
	goto xi
pJ:
	GT = bo
	goto pK
pL:
	GV = 0
	*(*int32)(unsafe.Add(a, uint32(cZ)+8)) = GV
	GX = GV
	goto pM
pN:
	aqm = Fn20065(m, cZ, l)
	a = m.M
	aqn = m.ExcPending
	if aqn != 0 {
		goto a
	}
	goto pO
pP:
	V = e
	W = b
	X = c
	Y = d
	Z = bv
	aa = bv
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
aY:
	aqC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bS = j + aqC*40
	aqD = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+17)))
	if aqD&144 != 0 {
		goto xx
	}
	aqF = 4
	*(*uint16)(unsafe.Add(a, uint32(bS)+16)) = uint16(aqF)
	*(*int64)(unsafe.Add(a, uint32(bS))) = pf
xy:
	Xs = int64(*(*int32)(unsafe.Add(a, uint32(c)+564)))
	aqG = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+57)))
	if aqG&144 != 0 {
		goto xz
	}
	aqI = 4
	*(*uint16)(unsafe.Add(a, uint32(bS)+56)) = uint16(aqI)
	*(*int64)(unsafe.Add(a, uint32(bS)+40)) = Xs
xA:
	Xt = int64(*(*int32)(unsafe.Add(a, uint32(c)+568)))
	aqJ = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+97)))
	if aqJ&144 != 0 {
		goto xB
	}
	aqL = 4
	*(*uint16)(unsafe.Add(a, uint32(bS)+96)) = uint16(aqL)
	*(*int64)(unsafe.Add(a, uint32(bS)+80)) = Xt
	y = e
	z = b
	A = c
	B = d
	C = lA
	D = 0
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
cX:
	sq = 0
	aqo = *(*int32)(unsafe.Add(a, uint32(d)+16))
	sr = *(*int32)(unsafe.Add(a, uint32(aqo+sm)))
	if sr == sq {
		dF = sq
		goto ar
	}
	ss = *(*int32)(unsafe.Add(a, uint32(sr)+4))
	st = *(*int32)(unsafe.Add(a, uint32(sr)))
	*(*int32)(unsafe.Add(a, uint32(ss)+4)) = st
	aqp = int32(*(*uint8)(unsafe.Add(a, uint32(ss)+20)))
	if aqp != 0 {
		dF = 6
		goto ar
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ss)))
	G5 = *(*int32)(unsafe.Add(a, uint32(dE)+232))
	if G5 == 0 {
		goto xC
	}
	G8 = G5
xD:
	if G1 <= 0 {
		goto xE
	}
	aqt = *(*int32)(unsafe.Add(a, uint32(dE)+192))
	G9 = aqt
xF:
	aqu = *(*int32)(unsafe.Add(a, uint32(dE)+196))
	aqv = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+11)))
	aqw = *(*int32)(unsafe.Add(a, uint32(dE)+168))
	aqx = *(*int32)(unsafe.Add(a, uint32(dE)+224))
	aqy = Fn20169(m, G8, st, G1, G9, aqu, aqv, aqw, aqx, sn, sp)
	a = m.M
	aqz = m.ExcPending
	if aqz != 0 {
		goto a
	}
	dF = aqy
ar:
	aqA = base.B2i32(dF == 5)
	if dF == 5 {
		goto xG
	}
	Ha = so
xH:
	aqB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Hb = 0
	if dF == 5 {
		goto xI
	}
	Hc = dF
xJ:
	Hd = sq
	sv = Ha
	sw = aqB
	He = Hb
	e1 = Hc
	goto pu
xC:
	G6 = 0
	aqq = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+5)))
	if aqq != 5 {
		dF = G6
		goto ar
	}
	su = 0
	aqr = Fn19975(m, st, 8442358, su, su, su)
	a = m.M
	aqs = m.ExcPending
	if aqs != 0 {
		goto a
	}
	G7 = *(*int32)(unsafe.Add(a, uint32(dE)+232))
	if G7 == 0 {
		dF = G6
		goto ar
	}
	G8 = G7
	goto xD
xE:
	G9 = 0
	goto xF
xG:
	Ha = 1
	goto xH
xI:
	Hc = Hb
	goto xJ
pv:
	if e1 == 0 {
		sl = Hf
		sm = sm + 16
		sn = Hd
		so = sv
		G4 = sw
		sp = He
		goto pt
	}
	goto pw
cY:
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = 1
	lA = e1
	pf = 1
	goto aY
px:
	Hg = e1
	goto py
pz:
	aUE = int64(*(*int32)(unsafe.Add(a, uint32(c)+560)))
	lA = e1
	pf = aUE
	goto aY
xx:
	Fn19987(m, bS, pf)
	a = m.M
	aqE = m.ExcPending
	if aqE != 0 {
		goto a
	}
	goto xy
xz:
	Fn19987(m, bS+40, Xs)
	a = m.M
	aqH = m.ExcPending
	if aqH != 0 {
		goto a
	}
	goto xA
xB:
	Fn19987(m, bS+80, Xt)
	a = m.M
	aqK = m.ExcPending
	if aqK != 0 {
		goto a
	}
	y = e
	z = b
	A = c
	B = d
	C = lA
	D = 0
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
pp:
	Hi = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Xu = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = Xu
	*(*int64)(unsafe.Add(a, uint32(p))) = Xu
	lC = j + Hh*40
	aqN = int32(*(*uint8)(unsafe.Add(a, uint32(lC)+17)))
	if aqN&144 != 0 {
		goto xK
	}
	aqP = 1
	*(*uint16)(unsafe.Add(a, uint32(lC)+16)) = uint16(aqP)
xL:
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = lB
	aqQ = *(*int32)(unsafe.Add(a, uint32(lB)+20))
	aqR = int32(*(*uint8)(unsafe.Add(a, uint32(aqQ)+84)))
	*(*uint8)(unsafe.Add(a, uint32(c)+584)) = uint8(aqR)
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = lC
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = Hi
	aqS = *(*int32)(unsafe.Add(a, uint32(Hi)+24))
	m.T0[aqS].(func(*base.Module, int32))(m, c+560)
	a = m.M
	aqT = m.ExcPending
	if aqT != 0 {
		goto a
	}
	aqU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aqV = *(*int32)(unsafe.Add(a, uint32(c)+580))
	cu = j + aqU*40
	gi = aqV
	goto pq
xK:
	Fn19989(m, lC)
	a = m.M
	aqO = m.ExcPending
	if aqO != 0 {
		goto a
	}
	goto xL
pr:
	sx = 0
	if cu == sx {
		lD = sx
		goto bm
	}
	Hj = int32(*(*uint16)(unsafe.Add(a, uint32(cu)+16)))
	Hk = 514
	if Hj&Hk != Hk {
		goto d3
	}
	aqZ = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+18)))
	if aqZ != 1 {
		goto d3
	}
	aq0 = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	lD = aq0
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = lD
	Fn19986(m, e, 8580673, c+448)
	a = m.M
	aq3 = m.ExcPending
	if aq3 != 0 {
		goto a
	}
	V = e
	W = b
	X = c
	Y = d
	Z = gi
	aa = k
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
d3:
	if Hj&1 != 0 {
		lD = sx
		goto bm
	}
	aq1 = Fn19937(m, cu, 1)
	a = m.M
	aq2 = m.ExcPending
	if aq2 != 0 {
		goto a
	}
	lD = aq1
	goto bm
ps:
	*(*uint8)(unsafe.Add(a, uint32(cu)+18)) = uint8(l)
	y = e
	z = b
	A = c
	B = d
	C = gi
	D = 0
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
pa:
	arf = int32(*(*uint16)(unsafe.Add(a, uint32(a6)+26)))
	lI = arf
	goto aX
pb:
	lI = 0
	goto aX
pc:
	lH = c0
	goto pe
pg:
	Hx = Hw
	goto ph
pi:
	sC = 0
	h2 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if h2 == sC {
		lJ = sC
		goto bn
	}
	Hz = int32(*(*uint16)(unsafe.Add(a, uint32(h2)+16)))
	HA = 514
	if Hz&HA != HA {
		goto d4
	}
	arl = int32(*(*uint8)(unsafe.Add(a, uint32(h2)+18)))
	if arl != 1 {
		goto d4
	}
	arm = *(*int32)(unsafe.Add(a, uint32(h2)+8))
	lJ = arm
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = lJ
	Fn19986(m, e, 8580673, c+432)
	a = m.M
	arp = m.ExcPending
	if arp != 0 {
		goto a
	}
	arq = *(*int32)(unsafe.Add(a, uint32(a6)+20))
	lK = arq
	goto pj
d4:
	if Hz&1 != 0 {
		lJ = sC
		goto bn
	}
	arn = Fn19937(m, h2, 1)
	a = m.M
	aro = m.ExcPending
	if aro != 0 {
		goto a
	}
	lJ = arn
	goto bn
pk:
	HB = *(*int32)(unsafe.Add(a, uint32(b-16)))
	if HB == 0 {
		goto d5
	}
	lL = j + HB*40
	ars = int32(*(*uint8)(unsafe.Add(a, uint32(lL)+17)))
	if ars&144 != 0 {
		goto xM
	}
	aru = 4
	*(*uint16)(unsafe.Add(a, uint32(lL)+16)) = uint16(aru)
	*(*int64)(unsafe.Add(a, uint32(lL))) = 1
d5:
	arv = 0
	*(*uint8)(unsafe.Add(a, uint32(a6)+25)) = uint8(arv)
	goto pl
xM:
	Fn19987(m, lL, 1)
	a = m.M
	art = m.ExcPending
	if art != 0 {
		goto a
	}
	goto d5
pm:
	arx = *(*int32)(unsafe.Add(a, uint32(lM)+24))
	if arx == 0 {
		HC = lM
		goto po
	}
	goto pn
o3:
	Fn20309(m, h3)
	a = m.M
	arI = m.ExcPending
	if arI != 0 {
		goto a
	}
	goto o4
o5:
	*(*int64)(unsafe.Add(a, uint32(h3))) = -1
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
o6:
	Xy = zg
	goto o7
o8:
	Xz = -1
	goto o9
oX:
	sD = HH
xN:
	HI = *(*int32)(unsafe.Add(a, uint32(sD)+4))
	if HI != 0 {
		sD = HI
		goto xN
	}
	arL = *(*int32)(unsafe.Add(a, uint32(sD)+12))
	HJ = arL
	goto oY
oZ:
	aUG = *(*int64)(unsafe.Add(a, uint32(bT)))
	e2 = c1
	fO = aUG
	goto G
o0:
	z3 = *(*float64)(unsafe.Add(a, uint32(bT)))
	if base.F64_lt(z3, float64(-9.223372036854775e+18)) != 0 {
		goto xO
	}
	if base.F64_gt(z3, float64(9.223372036854775e+18)) != 0 {
		goto xP
	}
	e2 = c1
	fO = base.I64_trunc_sat_f64_s(z3)
	goto G
xO:
	e2 = c1
	fO = int64(-9223372036854775807 - 1)
	goto G
xP:
	e2 = c1
	fO = 9223372036854775807
	goto G
o1:
	aUI = *(*int64)(unsafe.Add(a, uint32(bU)))
	gl = c2
	eA = aUI
	goto U
o2:
	z4 = *(*float64)(unsafe.Add(a, uint32(bU)))
	if base.F64_lt(z4, float64(-9.223372036854775e+18)) != 0 {
		goto xQ
	}
	if base.F64_gt(z4, float64(9.223372036854775e+18)) != 0 {
		gl = c2
		eA = 9223372036854775807
		goto U
	}
	gl = c2
	eA = base.I64_trunc_sat_f64_s(z4)
	goto U
xQ:
	*(*int64)(unsafe.Add(a, uint32(bU))) = int64(-9223372036854775807 - 1)
	arW = c2&62016 | 4
	*(*uint16)(unsafe.Add(a, uint32(bU)+16)) = uint16(arW)
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
oW:
	aUL = *(*int64)(unsafe.Add(a, uint32(d)+512))
	if aUL != 0 {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	aUM = *(*int64)(unsafe.Add(a, uint32(d)+520))
	if aUM == 0 {
		ai = e
		aj = b
		ak = c
		al = d
		am = x
		an = k
		ao = j
		ah = f
		ap = l
		aq = w
		ar = n
		aB = i
		as = h
		at = v
		au = o
		aC = g
		av = p
		aw = q
		ax = r
		ay = s
		az = t
		aA = u
		goto d
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
oU:
	aUP = *(*int64)(unsafe.Add(a, uint32(d)+512))
	aUQ = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	*(*int64)(unsafe.Add(a, uint32(d)+512)) = aUP + aUQ
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
oV:
	aUR = *(*int64)(unsafe.Add(a, uint32(d)+520))
	*(*int64)(unsafe.Add(a, uint32(d)+520)) = aUR + XD
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
oR:
	Fn20309(m, cv)
	a = m.M
	asb = m.ExcPending
	if asb != 0 {
		goto a
	}
	asc = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+17)))
	HM = base.B2i32(asc&144 == 0)
	goto oS
oT:
	Fn20310(m, cv, h6, 16384)
	a = m.M
	asj = m.ExcPending
	if asj != 0 {
		goto a
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
oQ:
	c3 = j + aso*40
	asu = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+16)))
	if asu&16 == 0 {
		goto xR
	}
	asL = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	sK = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	asM = int32(*(*uint16)(unsafe.Add(a, uint32(sK)+64)))
	asN = *(*int32)(unsafe.Add(a, uint32(sK)+60))
	lP = asM
	ca = sK
	h8 = asN
	lQ = asL
bo:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h8
	asO = *(*int32)(unsafe.Add(a, uint32(e)+208))
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = ca
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = asO
	aUX = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(ca)+32)) = aUX
	aUY = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(ca)+72)) = aUY
	asP = *(*int32)(unsafe.Add(a, uint32(e)+228))
	*(*int32)(unsafe.Add(a, uint32(e)+228)) = 0
	*(*int32)(unsafe.Add(a, uint32(ca)+40)) = asP
	sL = ca + 88
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = sL
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = lP & 65535
	asQ = *(*int32)(unsafe.Add(a, uint32(e)+216))
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = asQ + 1
	asR = *(*int32)(unsafe.Add(a, uint32(e)))
	aUZ = *(*int64)(unsafe.Add(a, uint32(asR)+104))
	*(*int64)(unsafe.Add(a, uint32(ca)+80)) = aUZ
	HY = sL + h8*40
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = HY
	HZ = HY + lQ<<2
	*(*int32)(unsafe.Add(a, uint32(ca)+20)) = HZ
	asS = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	H0 = base.I32_div_s(asS+7, int32(8))
	if H0 != 0 {
		goto xS
	}
xT:
	sM = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = sM
	asT = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = asT
	bL = sM - 20
	cj = x
	bM = k
	ck = sL
	bN = sM
	goto g
xR:
	sG = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	asv = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	h7 = base.B2i32(sG == 0) + (sG + asv)
	sH = h7 * 40
	aUV = int64(*(*int32)(unsafe.Add(a, uint32(cw)+4)))
	aUW = base.I64_div_s(aUV+7, int64(8))
	XE = base.I64_extend_i32_u(sG<<2+sH+88) + aUW
	a7 = Fn19943(m, d, XE)
	a = m.M
	asw = m.ExcPending
	if asw != 0 {
		goto a
	}
	if a7 == 0 {
		aF = e
		aG = b
		aH = c
		aD = d
		aI = k
		aJ = f
		aL = i
		aK = h
		aM = g
		goto e
	}
	sI = base.I32_wrap_i64(XE)
	if sI != 0 {
		goto xU
	}
xV:
	asx = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+17)))
	if asx&144 == 0 {
		goto xW
	}
xX:
	Fn20049(m, c3)
	a = m.M
	asz = m.ExcPending
	if asz != 0 {
		goto a
	}
xY:
	*(*int32)(unsafe.Add(a, uint32(c3)+36)) = 14056
	*(*int32)(unsafe.Add(a, uint32(c3)+12)) = sI
	*(*int32)(unsafe.Add(a, uint32(c3)+8)) = a7
	asA = 4112
	*(*uint16)(unsafe.Add(a, uint32(c3)+16)) = uint16(asA)
	*(*int32)(unsafe.Add(a, uint32(a7)+60)) = h7
	*(*int32)(unsafe.Add(a, uint32(a7))) = e
	e3 = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	*(*int32)(unsafe.Add(a, uint32(a7)+64)) = e3
	asB = *(*int32)(unsafe.Add(a, uint32(e)+88))
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = asB
	asC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(a7)+56)) = asC
	asD = *(*int32)(unsafe.Add(a, uint32(e)+96))
	*(*int32)(unsafe.Add(a, uint32(a7)+16)) = asD
	asE = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(a7)+44)) = asE
	asF = *(*int32)(unsafe.Add(a, uint32(e)+104))
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = asF
	asG = base.I32_div_s(b-f, int32(20))
	*(*int32)(unsafe.Add(a, uint32(a7)+48)) = asG
	asH = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(a7)+52)) = asH
	asI = *(*int32)(unsafe.Add(a, uint32(cw)+20))
	*(*int32)(unsafe.Add(a, uint32(a7)+24)) = asI
	if h7 == 0 {
		goto xZ
	}
	sJ = a7 + 88
	HQ = 40
	HR = sH - HQ
	asJ = base.I32_div_u_s(HR, HQ)
	HS = (asJ + 1) & 7
	if HS != 0 {
		goto x0
	}
	HW = sJ
x1:
	if uint32(HR) < 280 {
		goto x2
	}
	a8 = HW
x3:
	*(*int32)(unsafe.Add(a, uint32(a8+300))) = d
	dG = 0
	*(*uint16)(unsafe.Add(a, uint32(a8+296))) = uint16(dG)
	*(*int32)(unsafe.Add(a, uint32(a8+260))) = d
	*(*uint16)(unsafe.Add(a, uint32(a8+256))) = uint16(dG)
	*(*int32)(unsafe.Add(a, uint32(a8+220))) = d
	*(*uint16)(unsafe.Add(a, uint32(a8+216))) = uint16(dG)
	*(*int32)(unsafe.Add(a, uint32(a8+180))) = d
	*(*uint16)(unsafe.Add(a, uint32(a8+176))) = uint16(dG)
	*(*int32)(unsafe.Add(a, uint32(a8+140))) = d
	*(*uint16)(unsafe.Add(a, uint32(a8+136))) = uint16(dG)
	*(*int32)(unsafe.Add(a, uint32(a8+100))) = d
	*(*uint16)(unsafe.Add(a, uint32(a8+96))) = uint16(dG)
	*(*int32)(unsafe.Add(a, uint32(a8+60))) = d
	*(*uint16)(unsafe.Add(a, uint32(a8+56))) = uint16(dG)
	*(*int32)(unsafe.Add(a, uint32(a8+20))) = d
	*(*uint16)(unsafe.Add(a, uint32(a8+16))) = uint16(dG)
	HX = a8 + 320
	if HX != sJ+sH {
		a8 = HX
		goto x3
	}
	lP = e3
	ca = a7
	h8 = h7
	lQ = e3
	goto bo
xU:
	base.MemoryFill(m, a7, int32(0), sI)
	goto xV
xW:
	asy = *(*int32)(unsafe.Add(a, uint32(c3)+24))
	if asy == 0 {
		goto xY
	}
	goto xX
xZ:
	lP = e3
	ca = a7
	h8 = 0
	lQ = e3
	goto bo
x0:
	lO = sJ
	HT = HS
x4:
	*(*int32)(unsafe.Add(a, uint32(lO+20))) = d
	asK = 0
	*(*uint16)(unsafe.Add(a, uint32(lO+16))) = uint16(asK)
	HU = lO + 40
	HV = HT - 1
	if HV != 0 {
		lO = HU
		HT = HV
		goto x4
	}
	HW = HU
	goto x1
x2:
	lP = e3
	ca = a7
	h8 = h7
	lQ = e3
	goto bo
xS:
	base.MemoryFill(m, HZ, int32(0), H0)
	goto xT
oL:
	asY = Fn20320(m, lS)
	a = m.M
	asZ = m.ExcPending
	if asZ != 0 {
		goto a
	}
	if asY != 0 {
		aF = e
		aG = b
		aH = c
		aD = d
		aI = k
		aJ = f
		aL = i
		aK = h
		aM = g
		goto e
	}
	goto oM
oN:
	a9 = *(*int32)(unsafe.Add(a, uint32(lS)+8))
	XF = *(*int64)(unsafe.Add(a, uint32(H1)))
	as0 = m.G0
	bI = as0 - 32
	m.G0 = bI
	as1 = *(*int32)(unsafe.Add(a, uint32(a9)+28))
	if as1 != lR {
		goto x5
	}
x6:
	td = 0
	IW = *(*int32)(unsafe.Add(a, uint32(a9)+20))
	if IW == td {
		tg = td
		goto d6
	}
	te = IW
x7:
	IX = *(*int32)(unsafe.Add(a, uint32(te)+12))
	if IX != 0 {
		goto x8
	}
x9:
	I0 = *(*int32)(unsafe.Add(a, uint32(te)+8))
	if I0 != 0 {
		te = I0
		goto x7
	}
	tg = td
d6:
	m.G0 = bI + 32
	if tg != 0 {
		ai = e
		aj = b
		ak = c
		al = d
		am = x
		an = k
		ao = j
		ah = f
		ap = l
		aq = w
		ar = n
		aB = i
		as = h
		at = v
		au = o
		aC = g
		av = p
		aw = q
		ax = r
		ay = s
		az = t
		aA = u
		goto d
	}
	if lR < 0 {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	goto oO
x5:
	lT = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if lT != 0 {
		goto ya
	}
yb:
	*(*int32)(unsafe.Add(a, uint32(a9)+28)) = lR
	goto x6
ya:
	H2 = a9 + 20
	as2 = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+26)))
	if as2&1 == 0 {
		goto yc
	}
	sY = lT
yd:
	Is = *(*int32)(unsafe.Add(a, uint32(H2)))
	if Is != 0 {
		goto ye
	}
	ib = sY
	l4 = H2
yf:
	IL = int32(*(*uint16)(unsafe.Add(a, uint32(a9)+24)))
	if IL == 0 {
		goto yg
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = l5 + 16
	atm = IL - 1
	*(*uint16)(unsafe.Add(a, uint32(a9)+24)) = uint16(atm)
	*(*int32)(unsafe.Add(a, uint32(l4))) = l5
	if l5 == 0 {
		goto as
	}
	l6 = l5
yh:
	IP = 0
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = IP
	XM = 0
	*(*int64)(unsafe.Add(a, uint32(l6))) = XM
	IQ = *(*int32)(unsafe.Add(a, uint32(ib)+8))
	*(*int64)(unsafe.Add(a, uint32(ib)+8)) = XM
	if IQ == IP {
		goto yi
	}
	ta = ib
	tb = 1
	tc = IQ
	IR = ta
	l7 = tb
	gu = tc
yj:
	*(*int32)(unsafe.Add(a, uint32(gu)+12)) = IR
	atr = *(*int32)(unsafe.Add(a, uint32(gu)+8))
	*(*int32)(unsafe.Add(a, uint32(bI)+16)) = atr
	gv = bI + 16
	ats = m.G0
	m.G0 = ats - 32
	att = m.G0
	if att < 0 {
		goto yk
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(gv)))
	if l8 == 0 {
		goto yl
	}
	if 2 <= l7 {
		goto ym
	}
	atw = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	*(*int32)(unsafe.Add(a, uint32(gv))) = atw
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = 0
	l9 = l8
bp:
	atx = m.G0
	m.G0 = atx + 32
	*(*int32)(unsafe.Add(a, uint32(gu)+8)) = l9
	IU = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	if IU != 0 {
		ta = gu
		tb = l7 + 1
		tc = IU
		IR = ta
		l7 = tb
		gu = tc
		goto yj
	}
	IV = gu
yn:
	*(*int32)(unsafe.Add(a, uint32(l6)+12)) = IV
as:
	*(*int64)(unsafe.Add(a, uint32(a9)+8)) = 0
	aty = int32(*(*uint16)(unsafe.Add(a, uint32(a9)+26)))
	atz = aty | 1
	*(*uint16)(unsafe.Add(a, uint32(a9)+26)) = uint16(atz)
	goto yb
yc:
	sN = 0
	as3 = m.G0
	bV = as3 - 176
	m.G0 = bV
	base.MemoryFill(m, bV, sN, int32(160))
	if lT != 0 {
		goto yo
	}
	Ik = sN
yp:
	lV = Ik
	sT = 1
yq:
	sU = *(*int32)(unsafe.Add(a, uint32(bV+sT<<2)))
	if sU == 0 {
		lX = lV
		goto d7
	}
	if lV == 0 {
		goto yr
	}
	Il = sU
	gn = lV
	Im = bV + 160
ys:
	XI = *(*int64)(unsafe.Add(a, uint32(gn)))
	sV = Il
	sW = Im
	dI = sV
	lW = sW
yt:
	XJ = *(*int64)(unsafe.Add(a, uint32(dI)))
	if XI <= XJ {
		goto yu
	}
	*(*int32)(unsafe.Add(a, uint32(lW)+8)) = dI
	Io = *(*int32)(unsafe.Add(a, uint32(dI)+8))
	if Io != 0 {
		sV = Io
		sW = dI
		dI = sV
		lW = sW
		goto yt
	}
	Ip = gn
	Iq = dI
yv:
	*(*int32)(unsafe.Add(a, uint32(Iq)+8)) = Ip
	as4 = *(*int32)(unsafe.Add(a, uint32(bV)+168))
	lX = as4
d7:
	Ir = sT + 1
	if Ir != 40 {
		lV = lX
		sT = Ir
		goto yq
	}
	m.G0 = bV + 176
	sY = lX
	goto yd
yo:
	h9 = lT
	sO = sN
yw:
	H3 = *(*int32)(unsafe.Add(a, uint32(h9)+8))
	H4 = 0
	*(*int32)(unsafe.Add(a, uint32(h9)+8)) = H4
	if sO == H4 {
		goto yx
	}
	H5 = h9
	H6 = sO
	sP = 0
yy:
	H7 = H5
	gm = H6
	H8 = bV + 160
yz:
	XG = *(*int64)(unsafe.Add(a, uint32(gm)))
	sQ = H7
	sR = H8
	dH = sQ
	lU = sR
yA:
	XH = *(*int64)(unsafe.Add(a, uint32(dH)))
	if XG <= XH {
		goto yB
	}
	*(*int32)(unsafe.Add(a, uint32(lU)+8)) = dH
	Ia = *(*int32)(unsafe.Add(a, uint32(dH)+8))
	if Ia != 0 {
		sQ = Ia
		sR = dH
		dH = sQ
		lU = sR
		goto yA
	}
	Ib = gm
	Ic = dH
yC:
	*(*int32)(unsafe.Add(a, uint32(Ic)+8)) = Ib
	Id = *(*int32)(unsafe.Add(a, uint32(bV)+168))
	*(*int32)(unsafe.Add(a, uint32(bV+sP<<2))) = 0
	Ie = sP + 1
	If = bV + Ie<<2
	Ig = *(*int32)(unsafe.Add(a, uint32(If)))
	if Ig != 0 {
		H5 = Id
		H6 = Ig
		sP = Ie
		goto yy
	}
	Ih = Id
	Ii = If
yD:
	*(*int32)(unsafe.Add(a, uint32(Ii))) = Ih
	Ij = *(*int32)(unsafe.Add(a, uint32(bV)))
	if H3 != 0 {
		h9 = H3
		sO = Ij
		goto yw
	}
	Ik = Ij
	goto yp
yx:
	Ih = h9
	Ii = bV
	goto yD
yB:
	if XG < XH {
		goto yE
	}
	sS = lU
yF:
	H9 = *(*int32)(unsafe.Add(a, uint32(gm)+8))
	if H9 != 0 {
		H7 = dH
		gm = H9
		H8 = sS
		goto yz
	}
	Ib = dH
	Ic = sS
	goto yC
yE:
	*(*int32)(unsafe.Add(a, uint32(lU)+8)) = gm
	sS = gm
	goto yF
yr:
	lX = sU
	goto d7
yu:
	if XI < XJ {
		goto yG
	}
	sX = lW
yH:
	In = *(*int32)(unsafe.Add(a, uint32(gn)+8))
	if In != 0 {
		Il = dI
		gn = In
		Im = sX
		goto ys
	}
	Ip = dI
	Iq = sX
	goto yv
yG:
	*(*int32)(unsafe.Add(a, uint32(lW)+8)) = gn
	sX = gn
	goto yH
ye:
	gp = sY
	gq = Is
yI:
	It = *(*int32)(unsafe.Add(a, uint32(gq)+12))
	if It == 0 {
		goto yJ
	}
	Iz = 8
	IA = gq + Iz
	atc = m.G0
	l2 = atc - 16
	m.G0 = l2
	s2 = It
	s4 = bI + 12
	e4 = s2
	s3 = s4
yK:
	IB = *(*int32)(unsafe.Add(a, uint32(e4)+12))
	if IB != 0 {
		goto yL
	}
	*(*int32)(unsafe.Add(a, uint32(s3))) = e4
yM:
	IC = *(*int32)(unsafe.Add(a, uint32(e4)+8))
	if IC != 0 {
		s2 = IC
		s4 = e4 + 8
		e4 = s2
		s3 = s4
		goto yK
	}
	*(*int32)(unsafe.Add(a, uint32(bI+Iz))) = e4
	m.G0 = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(gq)+12)) = 0
	ate = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	ID = gp
	IE = bI + 16
	gt = ate
yN:
	XK = *(*int64)(unsafe.Add(a, uint32(gt)))
	s5 = IE
	s6 = ID
	l3 = s5
	dJ = s6
yO:
	XL = *(*int64)(unsafe.Add(a, uint32(dJ)))
	if XK <= XL {
		goto yP
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = dJ
	IG = *(*int32)(unsafe.Add(a, uint32(dJ)+8))
	if IG != 0 {
		s5 = dJ
		s6 = IG
		l3 = s5
		dJ = s6
		goto yO
	}
	IH = gt
	II = dJ
yQ:
	*(*int32)(unsafe.Add(a, uint32(II)+8)) = IH
	IJ = *(*int32)(unsafe.Add(a, uint32(bI)+24))
	IK = *(*int32)(unsafe.Add(a, uint32(IA)))
	if IK != 0 {
		gp = IJ
		gq = IK
		goto yI
	}
	ib = IJ
	l4 = IA
	goto yf
yJ:
	Iu = *(*int32)(unsafe.Add(a, uint32(gp)+8))
	*(*int64)(unsafe.Add(a, uint32(gp)+8)) = 0
	if Iu == 0 {
		goto yR
	}
	sZ = gp
	s0 = 1
	s1 = Iu
	Iv = sZ
	lY = s0
	gr = s1
yS:
	*(*int32)(unsafe.Add(a, uint32(gr)+12)) = Iv
	as5 = *(*int32)(unsafe.Add(a, uint32(gr)+8))
	*(*int32)(unsafe.Add(a, uint32(bI)+16)) = as5
	gs = bI + 16
	as6 = m.G0
	m.G0 = as6 - 32
	as7 = m.G0
	if as7 < 0 {
		goto yT
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(gs)))
	if lZ == 0 {
		goto yU
	}
	if 2 <= lY {
		goto yV
	}
	ata = *(*int32)(unsafe.Add(a, uint32(lZ)+8))
	*(*int32)(unsafe.Add(a, uint32(gs))) = ata
	*(*int64)(unsafe.Add(a, uint32(lZ)+8)) = 0
	l1 = lZ
bq:
	atb = m.G0
	m.G0 = atb + 32
	*(*int32)(unsafe.Add(a, uint32(gr)+8)) = l1
	Iy = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	if Iy != 0 {
		sZ = gr
		s0 = lY + 1
		s1 = Iy
		Iv = sZ
		lY = s0
		gr = s1
		goto yS
	}
	*(*int32)(unsafe.Add(a, uint32(gq)+12)) = gr
	goto as
yR:
	*(*int32)(unsafe.Add(a, uint32(gq)+12)) = gp
	goto as
yT:
	base.Wasm_trap_unreachable()
	for {
	}
yU:
	l1 = 0
	goto bq
yV:
	Iw = lY - 1
	Ix = Fn20380(m, gs, Iw)
	a = m.M
	ia = *(*int32)(unsafe.Add(a, uint32(gs)))
	if ia != 0 {
		*(*int32)(unsafe.Add(a, uint32(ia)+12)) = Ix
		as8 = *(*int32)(unsafe.Add(a, uint32(ia)+8))
		*(*int32)(unsafe.Add(a, uint32(gs))) = as8
		as9 = Fn20380(m, gs, Iw)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(ia)+8)) = as9
		l1 = ia
		goto bq
	}
	l1 = Ix
	goto bq
yL:
	Fn20381(m, IB, s3, l2+12)
	a = m.M
	atd = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(atd)+8)) = e4
	goto yM
yP:
	if XK < XL {
		goto yW
	}
	s7 = l3
yX:
	IF = *(*int32)(unsafe.Add(a, uint32(gt)+8))
	if IF != 0 {
		ID = dJ
		IE = s7
		gt = IF
		goto yN
	}
	IH = dJ
	II = s7
	goto yQ
yW:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = gt
	s7 = gt
	goto yX
d8:
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = ic + 24
	atp = 62
	*(*uint16)(unsafe.Add(a, uint32(a9)+24)) = uint16(atp)
	atq = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = atq
	*(*int32)(unsafe.Add(a, uint32(a9))) = ic
	IO = ic + 8
	*(*int32)(unsafe.Add(a, uint32(l4))) = IO
	l6 = IO
	goto yh
d9:
	ato = *(*int32)(unsafe.Add(a, uint32(bw)+320))
	*(*int32)(unsafe.Add(a, uint32(bw)+320)) = ato + 1
	ic = IN
	goto d8
ea:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	goto as
br:
	IM = Fn20126(m, bw, 1016)
	a = m.M
	atn = m.ExcPending
	if atn != 0 {
		goto a
	}
	if IM != 0 {
		ic = IM
		goto d8
	}
	goto ea
yg:
	bw = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	atf = int32(*(*uint16)(unsafe.Add(a, uint32(bw)+308)))
	if uint32(atf) <= 1015 {
		goto yY
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(bw)+336))
	if s8 != 0 {
		goto yZ
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(bw)+332))
	if s9 != 0 {
		goto y0
	}
	atk = *(*int32)(unsafe.Add(a, uint32(bw)+328))
	*(*int32)(unsafe.Add(a, uint32(bw)+328)) = atk + 1
	goto br
y1:
	atl = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+87)))
	if atl == 0 {
		goto br
	}
	goto ea
yY:
	atg = *(*int32)(unsafe.Add(a, uint32(bw)+304))
	if atg != 0 {
		goto y1
	}
	ath = *(*int32)(unsafe.Add(a, uint32(bw)+324))
	*(*int32)(unsafe.Add(a, uint32(bw)+324)) = ath + 1
	goto br
yZ:
	ati = *(*int32)(unsafe.Add(a, uint32(s8)))
	*(*int32)(unsafe.Add(a, uint32(bw)+336)) = ati
	IN = s8
	goto d9
y0:
	atj = *(*int32)(unsafe.Add(a, uint32(s9)))
	*(*int32)(unsafe.Add(a, uint32(bw)+332)) = atj
	IN = s9
	goto d9
yi:
	IV = ib
	goto yn
yk:
	base.Wasm_trap_unreachable()
	for {
	}
yl:
	l9 = 0
	goto bp
ym:
	IS = l7 - 1
	IT = Fn20380(m, gv, IS)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(gv)))
	if id != 0 {
		*(*int32)(unsafe.Add(a, uint32(id)+12)) = IT
		atu = *(*int32)(unsafe.Add(a, uint32(id)+8))
		*(*int32)(unsafe.Add(a, uint32(gv))) = atu
		atv = Fn20380(m, gv, IS)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(id)+8)) = atv
		l9 = id
		goto bp
	}
	l9 = IT
	goto bp
x8:
	tf = IX
y2:
	XN = *(*int64)(unsafe.Add(a, uint32(tf)))
	if XN < XF {
		goto y3
	}
	if XN <= XF {
		goto y4
	}
	IY = 12
y5:
	IZ = *(*int32)(unsafe.Add(a, uint32(IY+tf)))
	if IZ != 0 {
		tf = IZ
		goto y2
	}
	goto x9
y3:
	IY = 8
	goto y5
y4:
	tg = 1
	goto d6
y6:
	XS = *(*int64)(unsafe.Add(a, uint32(c)+560))
	atL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	me = j + atL*40
	atM = int32(*(*uint8)(unsafe.Add(a, uint32(me)+17)))
	if atM&144 != 0 {
		goto y7
	}
	atO = 4
	*(*uint16)(unsafe.Add(a, uint32(me)+16)) = uint16(atO)
	*(*int64)(unsafe.Add(a, uint32(me))) = XS
	bL = b
	cj = x
	bM = k
	ck = j
	bN = f
	goto g
oI:
	dK = *(*int32)(unsafe.Add(a, uint32(ie)+8))
	th = int32(*(*uint16)(unsafe.Add(a, uint32(dK)+26)))
	if th&2 == 0 {
		goto y8
	}
y9:
	Jt = 0
	tt = *(*int32)(unsafe.Add(a, uint32(dK)+8))
	if tt == Jt {
		Jv = Jt
		goto za
	}
	aU1 = *(*int64)(unsafe.Add(a, uint32(tt)))
	*(*int64)(unsafe.Add(a, uint32(c+560))) = aU1
	Ju = *(*int32)(unsafe.Add(a, uint32(tt)+8))
	*(*int32)(unsafe.Add(a, uint32(dK)+8)) = Ju
	if Ju == 0 {
		goto zb
	}
zc:
	Jv = 1
za:
	if Jv != 0 {
		goto y6
	}
	atI = int32(*(*uint16)(unsafe.Add(a, uint32(ie)+16)))
	Jw = atI
	goto oJ
y8:
	if th&1 != 0 {
		goto zd
	}
	I2 = *(*int32)(unsafe.Add(a, uint32(dK)+8))
	ti = 0
	atD = m.G0
	bW = atD - 176
	m.G0 = bW
	base.MemoryFill(m, bW, ti, int32(160))
	if I2 != 0 {
		goto ze
	}
	Jk = ti
zf:
	mb = Jk
	to = 1
zg:
	tp = *(*int32)(unsafe.Add(a, uint32(bW+to<<2)))
	if tp == 0 {
		md = mb
		goto eb
	}
	if mb == 0 {
		goto zh
	}
	Jl = tp
	gx = mb
	Jm = bW + 160
zi:
	XQ = *(*int64)(unsafe.Add(a, uint32(gx)))
	tq = Jl
	tr = Jm
	dM = tq
	mc = tr
zj:
	XR = *(*int64)(unsafe.Add(a, uint32(dM)))
	if XQ <= XR {
		goto zk
	}
	*(*int32)(unsafe.Add(a, uint32(mc)+8)) = dM
	Jo = *(*int32)(unsafe.Add(a, uint32(dM)+8))
	if Jo != 0 {
		tq = Jo
		tr = dM
		dM = tq
		mc = tr
		goto zj
	}
	Jp = gx
	Jq = dM
zl:
	*(*int32)(unsafe.Add(a, uint32(Jq)+8)) = Jp
	atE = *(*int32)(unsafe.Add(a, uint32(bW)+168))
	md = atE
eb:
	Jr = to + 1
	if Jr != 40 {
		mb = md
		to = Jr
		goto zg
	}
	m.G0 = bW + 176
	*(*int32)(unsafe.Add(a, uint32(dK)+8)) = md
	atF = int32(*(*uint16)(unsafe.Add(a, uint32(dK)+26)))
	Js = atF
zm:
	atG = Js | 3
	*(*uint16)(unsafe.Add(a, uint32(dK)+26)) = uint16(atG)
	goto y9
zd:
	Js = th
	goto zm
ze:
	ig = I2
	tj = ti
zn:
	I3 = *(*int32)(unsafe.Add(a, uint32(ig)+8))
	I4 = 0
	*(*int32)(unsafe.Add(a, uint32(ig)+8)) = I4
	if tj == I4 {
		goto zo
	}
	I5 = ig
	I6 = tj
	tk = 0
zp:
	I7 = I5
	gw = I6
	I8 = bW + 160
zq:
	XO = *(*int64)(unsafe.Add(a, uint32(gw)))
	tl = I7
	tm = I8
	dL = tl
	ma = tm
zr:
	XP = *(*int64)(unsafe.Add(a, uint32(dL)))
	if XO <= XP {
		goto zs
	}
	*(*int32)(unsafe.Add(a, uint32(ma)+8)) = dL
	Ja = *(*int32)(unsafe.Add(a, uint32(dL)+8))
	if Ja != 0 {
		tl = Ja
		tm = dL
		dL = tl
		ma = tm
		goto zr
	}
	Jb = gw
	Jc = dL
zt:
	*(*int32)(unsafe.Add(a, uint32(Jc)+8)) = Jb
	Jd = *(*int32)(unsafe.Add(a, uint32(bW)+168))
	*(*int32)(unsafe.Add(a, uint32(bW+tk<<2))) = 0
	Je = tk + 1
	Jf = bW + Je<<2
	Jg = *(*int32)(unsafe.Add(a, uint32(Jf)))
	if Jg != 0 {
		I5 = Jd
		I6 = Jg
		tk = Je
		goto zp
	}
	Jh = Jd
	Ji = Jf
zu:
	*(*int32)(unsafe.Add(a, uint32(Ji))) = Jh
	Jj = *(*int32)(unsafe.Add(a, uint32(bW)))
	if I3 != 0 {
		ig = I3
		tj = Jj
		goto zn
	}
	Jk = Jj
	goto zf
zo:
	Jh = ig
	Ji = bW
	goto zu
zs:
	if XO < XP {
		goto zv
	}
	tn = ma
zw:
	I9 = *(*int32)(unsafe.Add(a, uint32(gw)+8))
	if I9 != 0 {
		I7 = dL
		gw = I9
		I8 = tn
		goto zq
	}
	Jb = dL
	Jc = tn
	goto zt
zv:
	*(*int32)(unsafe.Add(a, uint32(ma)+8)) = gw
	tn = gw
	goto zw
zh:
	md = tp
	goto eb
zk:
	if XQ < XR {
		goto zx
	}
	ts = mc
zy:
	Jn = *(*int32)(unsafe.Add(a, uint32(gx)+8))
	if Jn != 0 {
		Jl = dM
		gx = Jn
		Jm = ts
		goto zi
	}
	Jp = dM
	Jq = ts
	goto zl
zx:
	*(*int32)(unsafe.Add(a, uint32(mc)+8)) = gx
	ts = gx
	goto zy
zb:
	Fn20001(m, dK)
	a = m.M
	atH = m.ExcPending
	if atH != 0 {
		goto a
	}
	goto zc
oK:
	Fn19989(m, ie)
	a = m.M
	atJ = m.ExcPending
	if atJ != 0 {
		goto a
	}
	ew = x
	ex = k
	goto o
y7:
	Fn19987(m, me, XS)
	a = m.M
	atN = m.ExcPending
	if atN != 0 {
		goto a
	}
	bL = b
	cj = x
	bM = k
	ck = j
	bN = f
	goto g
oG:
	atS = Fn20320(m, tu)
	a = m.M
	atT = m.ExcPending
	if atT != 0 {
		goto a
	}
	if atS != 0 {
		aF = e
		aG = b
		aH = c
		aD = d
		aI = k
		aJ = f
		aL = i
		aK = h
		aM = g
		goto e
	}
	goto oH
oF:
	ai = e
	aj = b
	ak = c
	al = d
	am = x
	an = 0
	ao = j
	ah = f
	ap = l
	aq = w
	ar = n
	aB = i
	as = h
	at = v
	au = o
	aC = g
	av = p
	aw = q
	ax = r
	ay = s
	az = t
	aA = u
	goto d
n9:
	auc = *(*int32)(unsafe.Add(a, uint32(ih)+8))
	JA = base.B2i32(auc != 1)
	goto oa
ec:
	*(*int32)(unsafe.Add(a, uint32(c)+684)) = 1
	goto w
ob:
	*(*int32)(unsafe.Add(a, uint32(c)+688)) = 7
	tz = 0
	*(*int32)(unsafe.Add(a, uint32(c)+672)) = tz
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = tz
	aui = *(*int32)(unsafe.Add(a, uint32(c)+684))
	if aui == tz {
		goto ec
	}
	goto w
oc:
	base.MemoryFill(m, ty, int32(0), tx)
	goto od
zz:
	*(*int32)(unsafe.Add(a, uint32(c)+688)) = 7
	J8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+736)) = J8
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = J8
	avs = *(*int32)(unsafe.Add(a, uint32(c)+684))
	if avs != 0 {
		goto aV
	}
	goto ec
cS:
	mh = Fn19930(m, base.I64_extend_i32_s(gz))
	a = m.M
	aur = m.ExcPending
	if aur != 0 {
		goto a
	}
	if mh == 0 {
		goto zz
	}
	aus = *(*int32)(unsafe.Add(a, _consts[52]))
	aut = m.T0[aus].(func(*base.Module, int32) int32)(m, mh)
	a = m.M
	auu = m.ExcPending
	if auu != 0 {
		goto a
	}
	auv = *(*int32)(unsafe.Add(a, _consts[29]))
	if uint32(auv) < uint32(gz) {
		goto zA
	}
zB:
	auw = 25704424
	aux = *(*int32)(unsafe.Add(a, _consts[58]))
	tB = aux + aut
	*(*int32)(unsafe.Add(a, _consts[58])) = tB
	auy = *(*int32)(unsafe.Add(a, _consts[59]))
	if uint32(tB) <= uint32(auy) {
		mi = mh
		goto aU
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = tB
	mi = mh
	goto aU
oe:
	*(*int32)(unsafe.Add(a, _consts[29])) = gz
	goto of
zA:
	*(*int32)(unsafe.Add(a, _consts[29])) = gz
	goto zB
og:
	auD = *(*int32)(unsafe.Add(a, uint32(c)+672))
	JD = auD + int32(uint32(tC)>>3)
	auE = int32(*(*uint8)(unsafe.Add(a, uint32(JD))))
	auF = int32(int64(auE) | int64(int32(1)<<(uint(tC&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(JD))) = uint8(auF)
	goto oh
oi:
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = 9297047
	auG = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	JE = *(*int32)(unsafe.Add(a, uint32(auG)+56))
	tD = *(*int32)(unsafe.Add(a, uint32(JE)+32))
	JF = 16
	JG = -16711936
	mj = 8
	tE = *(*int32)(unsafe.Add(a, uint32(JE)+36))
	Fn20323(m, c+664, 1, int32(uint32((tD^base.I32_rotr(tD, JF))&JG)>>(uint(mj)%32))^base.I32_rotr(tD, mj), int32(uint32((tE^base.I32_rotr(tE, JF))&JG)>>(uint(mj)%32))^base.I32_rotr(tE, mj))
	a = m.M
	auH = m.ExcPending
	if auH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = 0
	goto oj
ok:
	if gy <= 0 {
		goto zC
	}
	JH = gy & 3
	mk = 0
	if 4 <= uint32(gy) {
		goto zD
	}
	JN = mk
	JO = mk
zE:
	tK = JN
	tL = ih + JO<<2 + 4
	JP = JH
zF:
	JQ = *(*int32)(unsafe.Add(a, uint32(tL)))
	if uint32(JQ) < uint32(tK) {
		goto zG
	}
	tM = JQ
zH:
	JR = JP - 1
	if JR != 0 {
		tK = tM
		tL = tL + 4
		JP = JR
		goto zF
	}
	mm = tM
ed:
	auJ = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	auK = *(*int32)(unsafe.Add(a, uint32(auJ)+56))
	tN = *(*int32)(unsafe.Add(a, uint32(auK)+52))
	JS = 8
	JT = int32(uint32((tN^base.I32_rotr(tN, int32(16)))&-16711936)>>(uint(JS)%32)) ^ base.I32_rotr(tN, JS)
	if mm == JT {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = JT
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = mm
	Fn20324(m, c+664, 9230275, c+416)
	a = m.M
	auL = m.ExcPending
	if auL != 0 {
		goto a
	}
	goto am
zC:
	mm = 0
	goto ed
zD:
	tF = mk
	gA = ih + 16
	JI = mk
zI:
	JJ = *(*int32)(unsafe.Add(a, uint32(gA-12)))
	if uint32(JJ) < uint32(tF) {
		goto zJ
	}
	tG = JJ
zK:
	JK = *(*int32)(unsafe.Add(a, uint32(gA-8)))
	if uint32(JK) < uint32(tG) {
		goto zL
	}
	tH = JK
zM:
	JL = *(*int32)(unsafe.Add(a, uint32(gA-4)))
	if uint32(JL) < uint32(tH) {
		goto zN
	}
	tI = JL
zO:
	JM = *(*int32)(unsafe.Add(a, uint32(gA)))
	if uint32(JM) < uint32(tI) {
		goto zP
	}
	ml = JM
zQ:
	tJ = JI + 4
	if gy&2147483644 != tJ {
		tF = ml
		gA = gA + 16
		JI = tJ
		goto zI
	}
	if JH == 0 {
		mm = ml
		goto ed
	}
	JN = ml
	JO = tJ
	goto zE
zJ:
	tG = tF
	goto zK
zL:
	tH = tG
	goto zM
zN:
	tI = tH
	goto zO
zP:
	ml = tI
	goto zQ
zG:
	tM = tK
	goto zH
om:
	if mf == 0 {
		ii = dN
		goto bs
	}
	if dN == 1 {
		ii = dN
		goto bs
	}
	auS = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+17)))
	if auS == 0 {
		ii = dN
		goto bs
	}
	auT = *(*int32)(unsafe.Add(a, uint32(c)+664))
	JU = Fn20275(m, auT, dN, c+548, c+552)
	a = m.M
	auU = m.ExcPending
	if auU != 0 {
		goto a
	}
	switch JU {
	case 0:
		goto zR
	case 1, 2, 3, 4, 5, 6:
		goto bt
	case 7:
		goto zS
	default:
	}
	if JU != 3082 {
		goto bt
	}
zS:
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+688)) = 7
	auV = *(*int32)(unsafe.Add(a, uint32(c)+684))
	if auV != 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(c)+684)) = 1
bt:
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = dN
	Fn20324(m, c+664, 8430433, c+368)
	a = m.M
	auW = m.ExcPending
	if auW != 0 {
		goto a
	}
ee:
	auY = *(*int32)(unsafe.Add(a, uint32(mp)))
	ii = auY
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+700)) = ii
	auZ = Fn20325(m, c+664, ii, c+552, 9223372036854775807)
	a = m.M
	au0 = m.ExcPending
	if au0 != 0 {
		goto a
	}
	aU5 = *(*int64)(unsafe.Add(a, uint32(c)+744))
	zh = aU5
	goto on
zR:
	JV = *(*int32)(unsafe.Add(a, uint32(c)+552))
	JW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+548)))
	if base.B2i32(JV == 0)&base.B2i32(JW == 1) != 0 {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(c+400))) = JV
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = JW
	*(*int64)(unsafe.Add(a, uint32(c)+388)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = dN
	Fn20324(m, c+664, 9230191, c+384)
	a = m.M
	auX = m.ExcPending
	if auX != 0 {
		goto a
	}
	goto ee
oo:
	Fn19987(m, gB, zh)
	a = m.M
	au2 = m.ExcPending
	if au2 != 0 {
		goto a
	}
	goto op
oq:
	if JX != 0 {
		gB = gB + 40
		mp = mp + 4
		tP = tP + 1
		goto ol
	}
	goto or
ot:
	if 2 <= uint32(dP) {
		goto zT
	}
	J3 = 0
zU:
	if J3 == dP {
		goto zV
	}
zW:
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = dP
	Fn20324(m, c+664, 8914620, c+352)
	a = m.M
	avf = m.ExcPending
	if avf != 0 {
		goto a
	}
	avg = *(*int32)(unsafe.Add(a, uint32(c)+672))
	avh = int32(*(*uint8)(unsafe.Add(a, uint32(avg+JZ))))
	if JY&avh == 0 {
		goto an
	}
	goto ou
zT:
	au8 = *(*int32)(unsafe.Add(a, uint32(a2)+40))
	au9 = base.I32_div_u_s(au8, int32(5))
	J0 = 1
	ava = base.I32_rem_u_s(dO, au9+J0)
	J1 = dO - ava
	avb = *(*int32)(unsafe.Add(a, _consts[32]))
	avc = *(*int32)(unsafe.Add(a, uint32(a2)+36))
	avd = base.I32_div_u_s(avb, avc)
	if J1+J0 == avd {
		goto zX
	}
	J2 = 2
zY:
	J3 = J2 + J1
	goto zU
zX:
	J2 = 3
	goto zY
zV:
	ave = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+17)))
	if ave != 0 {
		goto an
	}
	goto zW
ov:
	avi = *(*int32)(unsafe.Add(a, uint32(a2)+40))
	avj = base.I32_div_u_s(avi, int32(5))
	J4 = 1
	avk = base.I32_rem_u_s(dO, avj+J4)
	J5 = dO - avk
	avl = *(*int32)(unsafe.Add(a, _consts[32]))
	avm = *(*int32)(unsafe.Add(a, uint32(a2)+36))
	avn = base.I32_div_u_s(avl, avm)
	if J5+J4 == avn {
		goto zZ
	}
	J6 = 2
z0:
	J7 = J6 + J5
	goto ow
zZ:
	J6 = 3
	goto z0
cU:
	avC = *(*int32)(unsafe.Add(a, _consts[52]))
	avD = m.T0[avC].(func(*base.Module, int32) int32)(m, dQ)
	a = m.M
	avE = m.ExcPending
	if avE != 0 {
		goto a
	}
	avF = 25704424
	avG = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = avG - avD
	avH = *(*int32)(unsafe.Add(a, _consts[39]))
	if avH != 0 {
		goto z1
	}
z2:
	avP = *(*int32)(unsafe.Add(a, _consts[60]))
	m.T0[avP].(func(*base.Module, int32))(m, dQ)
	a = m.M
	avQ = m.ExcPending
	if avQ != 0 {
		goto a
	}
	goto aV
z1:
	avI = *(*int32)(unsafe.Add(a, _consts[52]))
	avJ = m.T0[avI].(func(*base.Module, int32) int32)(m, dQ)
	a = m.M
	avK = m.ExcPending
	if avK != 0 {
		goto a
	}
	avL = 25704416
	avM = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = avM - avJ
	avN = 25704452
	avO = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = avO - 1
	goto z2
ox:
	avR = *(*int32)(unsafe.Add(a, _consts[39]))
	if avR != 0 {
		goto z3
	}
z4:
	avZ = *(*int32)(unsafe.Add(a, _consts[60]))
	m.T0[avZ].(func(*base.Module, int32))(m, tS)
	a = m.M
	av0 = m.ExcPending
	if av0 != 0 {
		goto a
	}
	goto oy
z3:
	avS = *(*int32)(unsafe.Add(a, _consts[52]))
	avT = m.T0[avS].(func(*base.Module, int32) int32)(m, tS)
	a = m.M
	avU = m.ExcPending
	if avU != 0 {
		goto a
	}
	avV = 25704416
	avW = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = avW - avT
	avX = 25704452
	avY = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = avY - 1
	goto z4
oz:
	e5 = 0
	av1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+733)))
	if av1&4 == e5 {
		c5 = e5
		goto x
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+716))
	if cb == 0 {
		c5 = e5
		goto x
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+712))
	if cx == 0 {
		goto ef
	}
	av2 = *(*int32)(unsafe.Add(a, uint32(cx)+356))
	if uint32(av2) <= uint32(cb) {
		goto eg
	}
	av3 = *(*int32)(unsafe.Add(a, uint32(cx)+348))
	if uint32(av3) <= uint32(cb) {
		goto z5
	}
	av5 = *(*int32)(unsafe.Add(a, uint32(cx)+352))
	if uint32(cb) < uint32(av5) {
		goto eg
	}
	av6 = *(*int32)(unsafe.Add(a, uint32(cx)+336))
	*(*int32)(unsafe.Add(a, uint32(cb))) = av6
	*(*int32)(unsafe.Add(a, uint32(cx)+336)) = cb
	c5 = e5
	goto x
ef:
	av9 = *(*int32)(unsafe.Add(a, _consts[39]))
	if av9 != 0 {
		goto z6
	}
z7:
	awh = *(*int32)(unsafe.Add(a, _consts[60]))
	m.T0[awh].(func(*base.Module, int32))(m, cb)
	a = m.M
	awi = m.ExcPending
	if awi != 0 {
		goto a
	}
	c5 = e5
	goto x
eg:
	av7 = *(*int32)(unsafe.Add(a, uint32(cx)+528))
	if av7 == 0 {
		goto ef
	}
	Fn19923(m, cx, cb)
	a = m.M
	av8 = m.ExcPending
	if av8 != 0 {
		goto a
	}
	c5 = e5
	goto x
z5:
	av4 = *(*int32)(unsafe.Add(a, uint32(cx)+344))
	*(*int32)(unsafe.Add(a, uint32(cb))) = av4
	*(*int32)(unsafe.Add(a, uint32(cx)+344)) = cb
	c5 = e5
	goto x
z6:
	awa = *(*int32)(unsafe.Add(a, _consts[52]))
	awb = m.T0[awa].(func(*base.Module, int32) int32)(m, cb)
	a = m.M
	awc = m.ExcPending
	if awc != 0 {
		goto a
	}
	awd = 25704416
	awe = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = awe - awb
	awf = 25704452
	awg = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = awg - 1
	goto z7
aW:
	awo = *(*int32)(unsafe.Add(a, uint32(c)+716))
	c5 = awo
	goto x
oA:
	Fn19989(m, tU)
	a = m.M
	awq = m.ExcPending
	if awq != 0 {
		goto a
	}
	goto oB
z8:
	Fn19931(m, c5)
	a = m.M
	awy = m.ExcPending
	if awy != 0 {
		goto a
	}
	V = e
	W = b
	X = c
	Y = d
	Z = gC
	aa = gC
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
oC:
	if gC != 0 {
		goto z8
	}
	aU6 = *(*int64)(unsafe.Add(a, uint32(c4)))
	Kd = 1
	*(*int64)(unsafe.Add(a, uint32(c4))) = aU6 - base.I64_extend_i32_s(tT-Kd)
	aws = Fn19988(m, tU, c5, -1, Kd, 14052)
	a = m.M
	awt = m.ExcPending
	if awt != 0 {
		goto a
	}
	goto oD
oE:
	*(*uint8)(unsafe.Add(a, uint32(c4+58))) = uint8(l)
	bL = b
	cj = x
	bM = gC
	ck = j
	bN = f
	goto g
T:
	Fn19919(m, d, e6)
	a = m.M
	awM = m.ExcPending
	if awM != 0 {
		goto a
	}
	awN = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = awN | 1
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
n0:
	tX = 0
	goto n2
n3:
	awF = *(*int32)(unsafe.Add(a, uint32(ij)+8))
	awG = base.I32_rem_u_s(tX, awF)
	Kk = Kj + awG<<3
	Kl = Kk
	Km = Kk + 4
	goto n4
aT:
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)+8))
	if t2 == 0 {
		goto T
	}
	mr = *(*int32)(unsafe.Add(a, uint32(t2)+56))
	if mr == 0 {
		goto T
	}
	if mr == e6 {
		goto z9
	}
	t3 = mr
Aa:
	ms = *(*int32)(unsafe.Add(a, uint32(t3)+32))
	if ms == 0 {
		goto T
	}
	if ms != e6 {
		t3 = ms
		goto Aa
	}
	Ku = ms
	Kv = t3 + 32
Ab:
	awL = *(*int32)(unsafe.Add(a, uint32(Ku)+32))
	*(*int32)(unsafe.Add(a, uint32(Kv))) = awL
	goto T
Ac:
	t1 = Kn
	goto aT
cR:
	Kt = Kq - 1
	if Kt != 0 {
		Kp = mq
		Kq = Kt
		goto n5
	}
	goto Ac
n7:
	if t0 != 0 {
		goto n8
	}
	t1 = mq
	goto aT
z9:
	Ku = mr
	Kv = t2 + 56
	goto Ab
nY:
	Kw = *(*int32)(unsafe.Add(a, uint32(e7)+12))
	Kx = *(*int32)(unsafe.Add(a, uint32(Kw)+8))
	if e7 == Kx {
		goto Ad
	}
	mt = Kx
Ae:
	if mt == 0 {
		goto eh
	}
	Ky = *(*int32)(unsafe.Add(a, uint32(mt)+20))
	if Ky != e7 {
		mt = Ky
		goto Ae
	}
	awU = *(*int32)(unsafe.Add(a, uint32(e7)+20))
	*(*int32)(unsafe.Add(a, uint32(mt)+20)) = awU
eh:
	Fn20326(m, d, e7)
	a = m.M
	awV = m.ExcPending
	if awV != 0 {
		goto a
	}
	goto nZ
Ad:
	awT = *(*int32)(unsafe.Add(a, uint32(e7)+20))
	*(*int32)(unsafe.Add(a, uint32(Kw)+8)) = awT
	goto eh
nW:
	aw3 = *(*int32)(unsafe.Add(a, uint32(mu)+24))
	Kz = aw3 - 1
	*(*int32)(unsafe.Add(a, uint32(mu)+24)) = Kz
	if Kz != 0 {
		goto cQ
	}
	goto nX
nO:
	aw9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	axa = *(*int32)(unsafe.Add(a, uint32(aw9+mv<<4)+12))
	Fn20020(m, axa)
	a = m.M
	axb = m.ExcPending
	if axb != 0 {
		goto a
	}
	axc = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = axc & -17
	axd = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	axe = Fn20121(m, d, mv, n, axd)
	a = m.M
	axf = m.ExcPending
	if axf != 0 {
		goto a
	}
	axg = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = axg | 1
	axh = int32(*(*uint16)(unsafe.Add(a, uint32(e)+152)))
	axi = axh & 65532
	*(*uint16)(unsafe.Add(a, uint32(e)+152)) = uint16(axi)
	ik = axe
	goto nU
nP:
	Fn20011(m, d)
	a = m.M
	axq = m.ExcPending
	if axq != 0 {
		goto a
	}
	aF = e
	aG = b
	aH = c
	aD = d
	aI = k
	aJ = f
	aL = i
	aK = h
	aM = g
	goto e
nQ:
	t7 = KB
	goto nR
nS:
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = 103775
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = 8646157
	KC = 11
	Fn19918(m, KC, 9006668, c+304)
	a = m.M
	axv = m.ExcPending
	if axv != 0 {
		goto a
	}
	KD = KC
	goto nT
nV:
	y = e
	z = b
	A = c
	B = d
	C = ik
	D = 0
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
nK:
	KG = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+94)) = uint8(KG)
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = KG
	goto nL
nM:
	axE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+496)) = axE
	goto nN
cP:
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = t8
	Fn19986(m, e, 8580673, c+288)
	a = m.M
	axJ = m.ExcPending
	if axJ != 0 {
		goto a
	}
	Fn19931(m, t8)
	a = m.M
	axK = m.ExcPending
	if axK != 0 {
		goto a
	}
	if mw != 7 {
		V = e
		W = b
		X = c
		Y = d
		Z = mw
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	aF = e
	aG = b
	aH = c
	aD = d
	aI = k
	aJ = f
	aL = i
	aK = h
	aM = g
	goto e
nI:
	Fn20309(m, mx)
	a = m.M
	axO = m.ExcPending
	if axO != 0 {
		goto a
	}
	goto nJ
nH:
	Fn20297(m, d, ub)
	a = m.M
	axY = m.ExcPending
	if axY != 0 {
		goto a
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
nt:
	Fn20309(m, e8)
	a = m.M
	aya = m.ExcPending
	if aya != 0 {
		goto a
	}
	goto nu
nv:
	ayd = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+148)) = uint8(ayd)
	V = e
	W = b
	X = c
	Y = d
	Z = 6
	aa = k
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
s:
	*(*int64)(unsafe.Add(a, uint32(e8))) = 0
	ay5 = 4
	*(*uint16)(unsafe.Add(a, uint32(e8)+16)) = uint16(ay5)
	V = e
	W = b
	X = c
	Y = d
	Z = dT
	aa = k
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
nw:
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = 83562
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = 8646157
	KL = 11
	Fn19918(m, KL, 9006668, c+272)
	a = m.M
	ayh = m.ExcPending
	if ayh != 0 {
		goto a
	}
	dT = KL
	goto s
nx:
	*(*int32)(unsafe.Add(a, uint32(bJ)+72)) = uh
	*(*int32)(unsafe.Add(a, uint32(bJ)+52)) = cc
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = cy
	aym = *(*int32)(unsafe.Add(a, uint32(uh)+4))
	*(*int32)(unsafe.Add(a, uint32(bJ)+56)) = aym
	if cy == 1 {
		goto Af
	}
	KP = 0
Ag:
	*(*uint8)(unsafe.Add(a, uint32(bJ)+9)) = uint8(KP)
	goto ny
Af:
	KP = 100
	goto Ag
nz:
	KQ = *(*int32)(unsafe.Add(a, uint32(gD)+4))
	ayo = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(KQ)+4)) = ayo
	ayp = *(*int32)(unsafe.Add(a, uint32(KQ)+12))
	ayq = *(*int32)(unsafe.Add(a, uint32(ayp)+56))
	ui = *(*int32)(unsafe.Add(a, uint32(ayq+52)))
	KR = 8
	dR = int32(uint32((ui^base.I32_rotr(ui, int32(16)))&-16711936)>>(uint(KR)%32)) ^ base.I32_rotr(ui, KR)
	if dR == cy {
		goto Ah
	}
	im = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	ayx = int32(*(*uint8)(unsafe.Add(a, uint32(im)+28)))
	if ayx&32 != 0 {
		goto Ai
	}
	Fn19977(m, im)
	a = m.M
	ayA = m.ExcPending
	if ayA != 0 {
		goto a
	}
Aj:
	KU = *(*int32)(unsafe.Add(a, uint32(cc)))
	ayB = *(*int32)(unsafe.Add(a, uint32(KU)+220))
	KV = m.T0[ayB].(func(*base.Module, int32, int32, int32, int32) int32)(m, KU, dR, c+560, 0)
	a = m.M
	ayC = m.ExcPending
	if ayC != 0 {
		goto a
	}
	if KV != 0 {
		dT = KV
		goto s
	}
	uj = *(*int32)(unsafe.Add(a, uint32(c)+560))
	dS = *(*int32)(unsafe.Add(a, uint32(uj)+8))
	ayD = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	if ayD != dR {
		goto Ak
	}
Al:
	KX = 0
	KY = Fn20278(m, cc, dS, 1, KX, cy, KX)
	a = m.M
	ayF = m.ExcPending
	if ayF != 0 {
		goto a
	}
	Fn20277(m, dS)
	a = m.M
	ayG = m.ExcPending
	if ayG != 0 {
		goto a
	}
	if KY != 0 {
		dT = KY
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = 0
	KZ = Fn20240(m, cc, dR, c+664)
	a = m.M
	ayH = m.ExcPending
	if ayH != 0 {
		goto a
	}
	in = *(*int32)(unsafe.Add(a, uint32(c)+664))
	if KZ != 0 {
		goto Am
	}
	ayJ = *(*int32)(unsafe.Add(a, uint32(in)+52))
	ayK = *(*int32)(unsafe.Add(a, uint32(in)+4))
	K0 = Fn20331(m, ayJ, in, ayK)
	a = m.M
	ayL = m.ExcPending
	if ayL != 0 {
		goto a
	}
	Fn20277(m, in)
	a = m.M
	ayM = m.ExcPending
	if ayM != 0 {
		goto a
	}
	if K0 != 0 {
		dT = K0
		goto s
	}
	K1 = dR
An:
	ayN = *(*int32)(unsafe.Add(a, _consts[32]))
	ayO = *(*int32)(unsafe.Add(a, uint32(cc)+36))
	K2 = base.I32_div_u_s(ayN, ayO)
	gE = dR
ei:
	mA = gE - 1
	if gE == K2+2 {
		gE = mA
		goto ei
	}
	if 2 <= uint32(mA) {
		goto Ao
	}
	K8 = 0
Ap:
	if K8 == mA {
		gE = mA
		goto ei
	}
	ayS = Fn20010(m, gD, 4, gE-1)
	a = m.M
	ayT = m.ExcPending
	if ayT != 0 {
		goto a
	}
	ip = ayS
	iq = K1
	goto nC
Ah:
	ayr = *(*int32)(unsafe.Add(a, uint32(bJ)+52))
	KS = Fn20331(m, ayr, bJ, cy)
	a = m.M
	ays = m.ExcPending
	if ays != 0 {
		goto a
	}
	il = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	ayt = int32(*(*uint8)(unsafe.Add(a, uint32(il)+28)))
	if ayt&32 != 0 {
		goto Aq
	}
	Fn19977(m, il)
	a = m.M
	ayw = m.ExcPending
	if ayw != 0 {
		goto a
	}
Ar:
	KT = 0
	if KS == KT {
		K1 = KT
		goto An
	}
	dT = KS
	goto s
Aq:
	my = *(*int32)(unsafe.Add(a, uint32(il)+20))
	ayu = *(*int32)(unsafe.Add(a, uint32(my)+144))
	*(*int32)(unsafe.Add(a, uint32(my)+144)) = il
	*(*int32)(unsafe.Add(a, uint32(il)+16)) = ayu
	ayv = *(*int32)(unsafe.Add(a, uint32(my)+128))
	*(*int32)(unsafe.Add(a, uint32(my)+128)) = ayv - 1
	goto Ar
Ai:
	mz = *(*int32)(unsafe.Add(a, uint32(im)+20))
	ayy = *(*int32)(unsafe.Add(a, uint32(mz)+144))
	*(*int32)(unsafe.Add(a, uint32(mz)+144)) = im
	*(*int32)(unsafe.Add(a, uint32(im)+16)) = ayy
	ayz = *(*int32)(unsafe.Add(a, uint32(mz)+128))
	*(*int32)(unsafe.Add(a, uint32(mz)+128)) = ayz - 1
	goto Aj
Ak:
	*(*int32)(unsafe.Add(a, uint32(dS)+72)) = uj
	*(*int32)(unsafe.Add(a, uint32(dS)+52)) = cc
	*(*int32)(unsafe.Add(a, uint32(dS)+4)) = dR
	ayE = *(*int32)(unsafe.Add(a, uint32(uj)+4))
	*(*int32)(unsafe.Add(a, uint32(dS)+56)) = ayE
	if dR == 1 {
		goto As
	}
	KW = 0
At:
	*(*uint8)(unsafe.Add(a, uint32(dS)+9)) = uint8(KW)
	goto Al
As:
	KW = 100
	goto At
Am:
	Fn20277(m, in)
	a = m.M
	ayI = m.ExcPending
	if ayI != 0 {
		goto a
	}
	dT = KZ
	goto s
Ao:
	K3 = 3
	K4 = gE - K3
	ayP = *(*int32)(unsafe.Add(a, uint32(cc)+40))
	ayQ = base.I32_div_u_s(ayP, int32(5))
	K5 = 1
	ayR = base.I32_rem_u_s(K4, ayQ+K5)
	K6 = K4 - ayR
	if K6+K5 == K2 {
		goto Au
	}
	K7 = 2
Av:
	K8 = K7 + K6
	goto Ap
Au:
	K7 = K3
	goto Av
nA:
	mB = *(*int32)(unsafe.Add(a, uint32(io)+20))
	ayY = *(*int32)(unsafe.Add(a, uint32(mB)+144))
	*(*int32)(unsafe.Add(a, uint32(mB)+144)) = io
	*(*int32)(unsafe.Add(a, uint32(io)+16)) = ayY
	ayZ = *(*int32)(unsafe.Add(a, uint32(mB)+128))
	*(*int32)(unsafe.Add(a, uint32(mB)+128)) = ayZ - 1
	goto nB
nD:
	ul = Lb
Aw:
	Lc = *(*int32)(unsafe.Add(a, uint32(ul)+8))
	ay3 = *(*int32)(unsafe.Add(a, uint32(Lc)+20))
	if iq == ay3 {
		goto Ax
	}
Ay:
	Ld = *(*int32)(unsafe.Add(a, uint32(ul)))
	if Ld != 0 {
		ul = Ld
		goto Aw
	}
	goto nE
Ax:
	*(*int32)(unsafe.Add(a, uint32(Lc)+20)) = K9
	goto Ay
nF:
	um = Le
Az:
	Lf = *(*int32)(unsafe.Add(a, uint32(um)+8))
	ay4 = *(*int32)(unsafe.Add(a, uint32(Lf)+44))
	if iq == ay4 {
		goto AA
	}
AB:
	Lg = *(*int32)(unsafe.Add(a, uint32(um)))
	if Lg != 0 {
		um = Lg
		goto Az
	}
	goto nG
AA:
	*(*int32)(unsafe.Add(a, uint32(Lf)+44)) = K9
	goto AB
ng:
	Lh = -1
	goto nh
ni:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = 103482
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 8646157
	Lj = 11
	Fn19918(m, Lj, 9006668, c+256)
	a = m.M
	azc = m.ExcPending
	if azc != 0 {
		goto a
	}
	V = e
	W = b
	X = c
	Y = d
	Z = Lj
	aa = k
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
nj:
	Lk = uo
	goto nk
nl:
	Lm = Lk
	goto nm
nn:
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = ir
	azf = 16400
	*(*uint16)(unsafe.Add(a, uint32(c)+576)) = uint16(azf)
	Ln = ir
	Lo = un
	uq = x
	goto no
np:
	Fn20049(m, c+560)
	a = m.M
	azl = m.ExcPending
	if azl != 0 {
		goto a
	}
	goto nq
nr:
	Lr = 0 - Lp
	goto ns
nc:
	ut = Fn20315(m, is)
	a = m.M
	azv = m.ExcPending
	if azv != 0 {
		goto a
	}
	if ut != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = ut
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	uu = ut
	goto nd
ne:
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = 0
	gG = *(*int32)(unsafe.Add(a, uint32(is)+36))
	azx = m.G0
	aS = azx - 96
	m.G0 = aS
	Fn20079(m, gG)
	a = m.M
	azy = m.ExcPending
	if azy != 0 {
		goto a
	}
	mD = 0
	*(*int32)(unsafe.Add(a, uint32(aS)+80)) = mD
	*(*int32)(unsafe.Add(a, uint32(aS)+76)) = d
	*(*uint16)(unsafe.Add(a, uint32(aS)+72)) = uint16(mD)
	uv = *(*int32)(unsafe.Add(a, uint32(gG)+40))
	*(*int32)(unsafe.Add(a, uint32(aS)+64)) = uv
	uw = *(*int32)(unsafe.Add(a, uint32(gG)+44))
	azz = *(*int32)(unsafe.Add(a, uint32(gG)+116))
	azA = *(*int32)(unsafe.Add(a, uint32(azz)+60))
	ux = azA - uv
	if mD < ux {
		goto AC
	}
	Lt = mD
AD:
	Lu = int32(*(*uint16)(unsafe.Add(a, uint32(gG)+48)))
	if ux < Lu {
		goto AE
	}
	Lv = Lu
AF:
	if uint32(uw) <= uint32(Lv) {
		goto AG
	}
	Lw = Fn20080(m, gG, 0, uw, aS+56)
	a = m.M
	azC = m.ExcPending
	if azC != 0 {
		goto a
	}
	if Lw != 0 {
		fa = Lw
		goto bu
	}
	azD = *(*int32)(unsafe.Add(a, uint32(aS)+64))
	bp = azD
AH:
	mE = int32(*(*int8)(unsafe.Add(a, uint32(bp))))
	if 0 <= mE {
		e9 = mE
		goto bv
	}
	Lx = int32(*(*int8)(unsafe.Add(a, uint32(bp)+1)))
	Ly = Lx & 255
	if 0 <= Lx {
		goto AI
	}
	Lz = int32(*(*int8)(unsafe.Add(a, uint32(bp)+2)))
	if 0 <= Lz {
		goto AJ
	}
	c6 = aS + 16
	uy = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	LA = base.I32_extend8_s(uy)
	if 0 <= LA {
		goto AK
	}
	uz = int32(*(*int8)(unsafe.Add(a, uint32(bp)+1)))
	if 0 <= uz {
		goto AL
	}
	LB = uz & 255
	LC = int32(*(*int8)(unsafe.Add(a, uint32(bp)+2)))
	it = (LC&127 | uy<<14) & 2080895
	if 0 <= LC {
		goto AM
	}
	LD = int32(*(*int8)(unsafe.Add(a, uint32(bp)+3)))
	mF = (LD&127 | LB<<14) & 2080895
	if 0 <= LD {
		goto AN
	}
	LE = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+4)))
	uA = LE | it<<14
	LF = base.I32_extend8_s(LE)
	if 0 <= LF {
		goto AO
	}
	LG = int32(*(*int8)(unsafe.Add(a, uint32(bp)+5)))
	uB = LG&255 | mF<<14
	mG = mF | it<<7
	if 0 <= LG {
		goto AP
	}
	LH = int32(*(*int8)(unsafe.Add(a, uint32(bp)+6)))
	LI = LH&255 | uA<<14
	if 0 <= LH {
		goto AQ
	}
	LJ = int32(*(*int8)(unsafe.Add(a, uint32(bp)+7)))
	LK = LJ&255 | uB<<14
	LL = LI & 2080895
	if 0 <= LJ {
		goto AR
	}
	azE = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+8)))
	LM = 15
	*(*int64)(unsafe.Add(a, uint32(c6))) = base.I64_extend_i32_u(LK<<8&532709120|(azE|LL<<(uint(LM)%32))) | base.I64_extend_i32_u(int32(uint32(LF)>>3)&LM|mG<<4)<<32
t:
	XV = *(*int64)(unsafe.Add(a, uint32(aS)+16))
	if 4294967296 <= uint64(XV) {
		goto AS
	}
	LN = base.I32_wrap_i64(XV)
AT:
	e9 = LN
bv:
	if uint32(e9) < 3 {
		goto aa
	}
	uC = *(*int32)(unsafe.Add(a, uint32(aS)+68))
	if uint32(uC) < uint32(e9) {
		goto aa
	}
	uD = bp + e9
	cz = uD - 1
	mH = int32(*(*int8)(unsafe.Add(a, uint32(cz))))
	if 0 <= mH {
		cd = mH
		goto bw
	}
	LO = int32(*(*int8)(unsafe.Add(a, uint32(uD))))
	LP = LO & 255
	if 0 <= LO {
		goto AU
	}
	LQ = int32(*(*int8)(unsafe.Add(a, uint32(uD+1))))
	if 0 <= LQ {
		goto AV
	}
	c7 = aS + 16
	uE = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	LR = base.I32_extend8_s(uE)
	if 0 <= LR {
		goto AW
	}
	uF = int32(*(*int8)(unsafe.Add(a, uint32(cz)+1)))
	if 0 <= uF {
		goto AX
	}
	LS = uF & 255
	LT = int32(*(*int8)(unsafe.Add(a, uint32(cz)+2)))
	iu = (LT&127 | uE<<14) & 2080895
	if 0 <= LT {
		goto AY
	}
	LU = int32(*(*int8)(unsafe.Add(a, uint32(cz)+3)))
	mI = (LU&127 | LS<<14) & 2080895
	if 0 <= LU {
		goto AZ
	}
	LV = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+4)))
	uG = LV | iu<<14
	LW = base.I32_extend8_s(LV)
	if 0 <= LW {
		goto A0
	}
	LX = int32(*(*int8)(unsafe.Add(a, uint32(cz)+5)))
	uH = LX&255 | mI<<14
	mJ = mI | iu<<7
	if 0 <= LX {
		goto A1
	}
	LY = int32(*(*int8)(unsafe.Add(a, uint32(cz)+6)))
	LZ = LY&255 | uG<<14
	if 0 <= LY {
		goto A2
	}
	L0 = int32(*(*int8)(unsafe.Add(a, uint32(cz)+7)))
	L2 = L0&255 | uH<<14
	L3 = LZ & 2080895
	if 0 <= L0 {
		goto A3
	}
	azF = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+8)))
	L5 = 15
	*(*int64)(unsafe.Add(a, uint32(c7))) = base.I64_extend_i32_u(L2<<8&532709120|(azF|L3<<(uint(L5)%32))) | base.I64_extend_i32_u(int32(uint32(LW)>>3)&L5|mJ<<4)<<32
u:
	XW = *(*int64)(unsafe.Add(a, uint32(aS)+16))
	if 4294967296 <= uint64(XW) {
		goto A4
	}
	L6 = base.I32_wrap_i64(XW)
A5:
	cd = L6
bw:
	if cd == 7 {
		goto aa
	}
	if uint32(cd-10) < 4294967287 {
		goto aa
	}
	L7 = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+uint32(_consts[18]))))
	if uint32(uC) < uint32(e9+L7) {
		goto aa
	}
	aV = bp + (uC - L7)
	aZ = aS + 16
	switch cd {
	case 0, 11:
		goto A6
	case 1:
		goto A7
	case 2:
		goto A8
	case 3:
		goto A9
	case 4:
		goto Ba
	case 5:
		goto Bb
	case 6, 7:
		goto Bc
	case 8, 9:
		goto Bd
	case 10:
		goto Be
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = aV
	uJ = 1
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = int32(uint32(cd-12) >> (uint(uJ) % 32))
	azV = int32(*(*uint16)(unsafe.Add(a, uint32(cd&uJ<<(uint(uJ)%32))+uint32(_consts[19]))))
	*(*uint16)(unsafe.Add(a, uint32(aZ)+16)) = uint16(azV)
l:
	aVn = *(*int64)(unsafe.Add(a, uint32(aS)+16))
	*(*int64)(unsafe.Add(a, uint32(c+560))) = aVn
	uK = 0
	azW = *(*int32)(unsafe.Add(a, uint32(aS)+80))
	if azW == uK {
		fa = uK
		goto bu
	}
	Fn20049(m, aS+56)
	a = m.M
	azX = m.ExcPending
	if azX != 0 {
		goto a
	}
	fa = uK
bu:
	m.G0 = aS + 96
	if fa != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = fa
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	az1 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if az1 == 143 {
		goto Bf
	}
	az6 = *(*int32)(unsafe.Add(a, uint32(e)+88))
	az7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	mK = az6 + az7*40
	az8 = int32(*(*uint8)(unsafe.Add(a, uint32(mK)+17)))
	if az8&144 != 0 {
		goto Bg
	}
	aAa = 4
	*(*uint16)(unsafe.Add(a, uint32(mK)+16)) = uint16(aAa)
Bh:
	aVp = *(*int64)(unsafe.Add(a, uint32(c)+560))
	*(*int64)(unsafe.Add(a, uint32(mK))) = aVp
	y = e
	z = b
	A = c
	B = d
	C = fa
	D = 0
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
AC:
	Lt = ux
	goto AD
AE:
	Lv = Lt
	goto AF
AG:
	*(*int32)(unsafe.Add(a, uint32(aS)+68)) = uw
	azB = 16400
	*(*uint16)(unsafe.Add(a, uint32(aS)+72)) = uint16(azB)
	bp = uv
	goto AH
AI:
	e9 = mE&127<<7 | Ly
	goto bv
AJ:
	e9 = Ly<<7&16256 | mE&127<<14 | Lz
	goto bv
AK:
	*(*int64)(unsafe.Add(a, uint32(c6))) = base.I64_extend_i32_u(uy)
	goto t
AL:
	*(*int64)(unsafe.Add(a, uint32(c6))) = base.I64_extend_i32_u(uz)&255 | base.I64_extend_i32_u(LA)&127<<7
	goto t
AM:
	*(*int64)(unsafe.Add(a, uint32(c6))) = base.I64_extend_i32_u(it | LB<<7&16256)
	goto t
AN:
	*(*int64)(unsafe.Add(a, uint32(c6))) = base.I64_extend_i32_u(mF | it<<7)
	goto t
AO:
	*(*int64)(unsafe.Add(a, uint32(c6))) = base.I64_extend_i32_u(uA|mF<<7) | base.I64_extend_i32_u(int32(uint32(it)>>18))<<32
	goto t
AP:
	*(*int64)(unsafe.Add(a, uint32(c6))) = base.I64_extend_i32_u(uB|uA<<7&266354560) | base.I64_extend_i32_u(int32(uint32(mG)>>18))<<32
	goto t
AQ:
	*(*int64)(unsafe.Add(a, uint32(c6))) = base.I64_extend_i32_u(LI&-266354561|uB<<7&266354560) | base.I64_extend_i32_u(int32(uint32(mG)>>11))<<32
	goto t
AR:
	*(*int64)(unsafe.Add(a, uint32(c6))) = base.I64_extend_i32_u(LK&-266354561|LL<<7) | base.I64_extend_i32_u(int32(uint32(mG)>>4))<<32
	goto t
AS:
	LN = -1
	goto AT
aa:
	azY = *(*int32)(unsafe.Add(a, uint32(aS)+80))
	if azY != 0 {
		goto Bi
	}
Bj:
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = 93130
	*(*int32)(unsafe.Add(a, uint32(aS))) = 8646157
	Mf = 11
	Fn19918(m, Mf, 9006668, aS)
	a = m.M
	az0 = m.ExcPending
	if az0 != 0 {
		goto a
	}
	fa = Mf
	goto bu
AU:
	cd = mH&127<<7 | LP
	goto bw
AV:
	cd = LP<<7&16256 | mH&127<<14 | LQ
	goto bw
AW:
	*(*int64)(unsafe.Add(a, uint32(c7))) = base.I64_extend_i32_u(uE)
	goto u
AX:
	*(*int64)(unsafe.Add(a, uint32(c7))) = base.I64_extend_i32_u(uF)&255 | base.I64_extend_i32_u(LR)&127<<7
	goto u
AY:
	*(*int64)(unsafe.Add(a, uint32(c7))) = base.I64_extend_i32_u(iu | LS<<7&16256)
	goto u
AZ:
	*(*int64)(unsafe.Add(a, uint32(c7))) = base.I64_extend_i32_u(mI | iu<<7)
	goto u
A0:
	*(*int64)(unsafe.Add(a, uint32(c7))) = base.I64_extend_i32_u(uG|mI<<7) | base.I64_extend_i32_u(int32(uint32(iu)>>18))<<32
	goto u
A1:
	*(*int64)(unsafe.Add(a, uint32(c7))) = base.I64_extend_i32_u(uH|uG<<7&266354560) | base.I64_extend_i32_u(int32(uint32(mJ)>>18))<<32
	goto u
A2:
	*(*int64)(unsafe.Add(a, uint32(c7))) = base.I64_extend_i32_u(LZ&-266354561|uH<<7&266354560) | base.I64_extend_i32_u(int32(uint32(mJ)>>11))<<32
	goto u
A3:
	*(*int64)(unsafe.Add(a, uint32(c7))) = base.I64_extend_i32_u(L2&-266354561|L3<<7) | base.I64_extend_i32_u(int32(uint32(mJ)>>4))<<32
	goto u
A4:
	L6 = -1
	goto A5
Bd:
	azU = 4
	*(*uint16)(unsafe.Add(a, uint32(aZ)+16)) = uint16(azU)
	*(*int64)(unsafe.Add(a, uint32(aZ))) = base.I64_extend_i32_u(cd - 8)
	goto l
Bc:
	aVf = int64(*(*uint8)(unsafe.Add(a, uint32(aV)+7)))
	aVg = int64(*(*uint8)(unsafe.Add(a, uint32(aV)+5)))
	XX = 16
	aVh = int64(*(*uint8)(unsafe.Add(a, uint32(aV)+4)))
	XY = 24
	aVi = int64(*(*uint8)(unsafe.Add(a, uint32(aV)+1)))
	aVj = int64(*(*uint8)(unsafe.Add(a, uint32(aV))))
	XZ = aVi<<(uint(XX)%64) | aVj<<(uint(XY)%64)
	aVk = int64(*(*uint8)(unsafe.Add(a, uint32(aV)+3)))
	aVl = int64(*(*uint8)(unsafe.Add(a, uint32(aV)+2)))
	X0 = 8
	aVm = int64(*(*uint8)(unsafe.Add(a, uint32(aV)+6)))
	X1 = aVf | (aVg<<(uint(XX)%64) | aVh<<(uint(XY)%64) | (XZ|(aVk|aVl<<(uint(X0)%64)))<<32) | aVm<<(uint(X0)%64)
	if cd != 6 {
		goto Bk
	}
	Me = 4
Bl:
	*(*uint16)(unsafe.Add(a, uint32(aZ)+16)) = uint16(Me)
	*(*int64)(unsafe.Add(a, uint32(aZ))) = X1
	goto l
Bb:
	azR = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+1)))
	azS = int32(*(*int8)(unsafe.Add(a, uint32(aV))))
	aVb = int64(*(*uint8)(unsafe.Add(a, uint32(aV)+5)))
	aVc = int64(*(*uint8)(unsafe.Add(a, uint32(aV)+4)))
	aVd = int64(*(*uint8)(unsafe.Add(a, uint32(aV)+3)))
	aVe = int64(*(*uint8)(unsafe.Add(a, uint32(aV)+2)))
	azT = 4
	*(*uint16)(unsafe.Add(a, uint32(aZ)+16)) = uint16(azT)
	*(*int64)(unsafe.Add(a, uint32(aZ))) = aVb | (aVd<<16 | aVe<<24 | aVc<<8) | base.I64_extend_i32_u(azR|azS<<8)<<32
	goto l
Ba:
	uI = *(*int32)(unsafe.Add(a, uint32(aV)))
	azQ = 4
	*(*uint16)(unsafe.Add(a, uint32(aZ)+16)) = uint16(azQ)
	Ma = 8
	*(*int64)(unsafe.Add(a, uint32(aZ))) = base.I64_extend_i32_s(int32(uint32((uI^base.I32_rotr(uI, int32(16)))&-16711936)>>(uint(Ma)%32)) ^ base.I32_rotr(uI, Ma))
	goto l
A9:
	azM = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+2)))
	azN = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+1)))
	azO = int32(*(*int8)(unsafe.Add(a, uint32(aV))))
	azP = 4
	*(*uint16)(unsafe.Add(a, uint32(aZ)+16)) = uint16(azP)
	*(*int64)(unsafe.Add(a, uint32(aZ))) = base.I64_extend_i32_s(azM | (azN<<8 | azO<<16))
	goto l
A8:
	azJ = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+1)))
	azK = int32(*(*int8)(unsafe.Add(a, uint32(aV))))
	azL = 4
	*(*uint16)(unsafe.Add(a, uint32(aZ)+16)) = uint16(azL)
	*(*int64)(unsafe.Add(a, uint32(aZ))) = base.I64_extend_i32_s(azJ | azK<<8)
	goto l
A7:
	aVa = int64(*(*int8)(unsafe.Add(a, uint32(aV))))
	azI = 4
	*(*uint16)(unsafe.Add(a, uint32(aZ)+16)) = uint16(azI)
	*(*int64)(unsafe.Add(a, uint32(aZ))) = aVa
	goto l
A6:
	azH = 1
	*(*uint16)(unsafe.Add(a, uint32(aZ)+16)) = uint16(azH)
	goto l
Be:
	L9 = 0
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = L9
	azG = 1025
	*(*uint16)(unsafe.Add(a, uint32(aZ)+16)) = uint16(azG)
	*(*int32)(unsafe.Add(a, uint32(aZ))) = L9
	goto l
Bk:
	Mb = 8
	if X1&4503599627370495 != 0 {
		goto Bm
	}
	Mc = Mb
Bn:
	X2 = 2146435072
	if XZ&X2 != X2 {
		goto Bo
	}
	Md = Mc
Bp:
	Me = Md
	goto Bl
Bm:
	Mc = 1
	goto Bn
Bo:
	Md = Mb
	goto Bp
Bi:
	Fn20049(m, aS+56)
	a = m.M
	azZ = m.ExcPending
	if azZ != 0 {
		goto a
	}
	goto Bj
Bf:
	az2 = *(*int32)(unsafe.Add(a, uint32(e)+96))
	az3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	iv = *(*int32)(unsafe.Add(a, uint32(az2+az3<<2)))
	aVo = *(*int64)(unsafe.Add(a, uint32(c)+560))
	*(*int64)(unsafe.Add(a, uint32(iv)+56)) = aVo
	az4 = 256
	*(*uint16)(unsafe.Add(a, uint32(iv)+2)) = uint16(az4)
	Mg = 0
	*(*int32)(unsafe.Add(a, uint32(iv)+24)) = Mg
	az5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(iv)+8)) = az5
	*(*int32)(unsafe.Add(a, uint32(iv)+32)) = is
	y = e
	z = b
	A = c
	B = d
	C = fa
	D = Mg
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
Bg:
	Fn20309(m, mK)
	a = m.M
	az9 = m.ExcPending
	if az9 != 0 {
		goto a
	}
	goto Bh
nf:
	Fn19989(m, uL)
	a = m.M
	aAd = m.ExcPending
	if aAd != 0 {
		goto a
	}
	y = e
	z = b
	A = c
	B = d
	C = uu
	D = 0
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
cN:
	*(*int64)(unsafe.Add(a, uint32(uM)+24)) = 0
	y = e
	z = b
	A = c
	B = d
	C = Mj
	D = 0
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
cM:
	uP = Fn20334(m, uN, 4)
	a = m.M
	aAr = m.ExcPending
	if aAr != 0 {
		goto a
	}
	if uP != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = uP
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	Mj = uP
	goto cN
mQ:
	Mk = Fn20051(m, fb)
	a = m.M
	aAx = m.ExcPending
	if aAx != 0 {
		goto a
	}
	if Mk != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = Mk
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	goto mR
mS:
	fc = mM&127<<7 | Mm
	goto aS
mT:
	fc = Mm<<7&16256 | mM&127<<14 | Mn
	goto aS
mU:
	*(*int64)(unsafe.Add(a, uint32(c9))) = base.I64_extend_i32_u(uQ)
	goto r
mV:
	*(*int64)(unsafe.Add(a, uint32(c9))) = base.I64_extend_i32_u(uR)&255 | base.I64_extend_i32_u(Mo)&127<<7
	goto r
mW:
	*(*int64)(unsafe.Add(a, uint32(c9))) = base.I64_extend_i32_u(iw | Mp<<7&16256)
	goto r
mX:
	*(*int64)(unsafe.Add(a, uint32(c9))) = base.I64_extend_i32_u(mN | iw<<7)
	goto r
mY:
	*(*int64)(unsafe.Add(a, uint32(c9))) = base.I64_extend_i32_u(uS|mN<<7) | base.I64_extend_i32_u(int32(uint32(iw)>>18))<<32
	goto r
mZ:
	*(*int64)(unsafe.Add(a, uint32(c9))) = base.I64_extend_i32_u(uT|uS<<7&266354560) | base.I64_extend_i32_u(int32(uint32(mO)>>18))<<32
	goto r
m0:
	*(*int64)(unsafe.Add(a, uint32(c9))) = base.I64_extend_i32_u(Mw&-266354561|uT<<7&266354560) | base.I64_extend_i32_u(int32(uint32(mO)>>11))<<32
	goto r
m1:
	*(*int64)(unsafe.Add(a, uint32(c9))) = base.I64_extend_i32_u(My&-266354561|Mz<<7) | base.I64_extend_i32_u(int32(uint32(mO)>>4))<<32
	goto r
m2:
	MB = -1
	goto m3
cI:
	if fc < 11 {
		goto Bq
	}
	if fc&1 != 0 {
		aAB = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+68)))
		aAC = aAB & 2
		*(*uint8)(unsafe.Add(a, uint32(aN)+68)) = uint8(aAC)
		goto cJ
	}
Bq:
	aAD = 0
	*(*uint8)(unsafe.Add(a, uint32(aN)+68)) = uint8(aAD)
	goto cJ
m5:
	X7 = int64(*(*int32)(unsafe.Add(a, uint32(aN)+56)))
	if X7 == 0 {
		dU = gH
		goto S
	}
	if base.I64_extend_i32_s(uU) < X6+X7 {
		goto cK
	}
	dU = gH
	goto S
m6:
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = mQ
	goto m7
m8:
	uV = *(*int32)(unsafe.Add(a, uint32(aN)+40))
	ME = *(*int32)(unsafe.Add(a, uint32(aN)+56))
	MF = ME + MD
	MG = *(*int32)(unsafe.Add(a, uint32(aN)+60))
	if MF <= MG {
		goto Br
	}
	zi = base.I64_extend_i32_s(MF)
	X9 = base.I64_extend_i32_s(MG)
Bs:
	ph = X9 << 1
	if ph < zi {
		X9 = ph
		goto Bs
	}
	Ya = int64(*(*int32)(unsafe.Add(a, uint32(aN)+4)))
	if ph < Ya {
		goto Bt
	}
	zj = Ya
Bu:
	if zi < zj {
		goto Bv
	}
	zk = zi
Bw:
	mS = Fn19932(m, mR, zk)
	a = m.M
	aAJ = m.ExcPending
	if aAJ != 0 {
		goto a
	}
	if mS == 0 {
		goto Bx
	}
	if uV != 0 {
		goto By
	}
	uW = -1
Bz:
	if uW < 0 {
		goto BA
	}
	MH = uW + mS
	*(*int32)(unsafe.Add(a, uint32(aN)+40)) = MH
	MI = MH
BB:
	*(*uint32)(unsafe.Add(a, uint32(aN)+60)) = uint32(zk)
	*(*int32)(unsafe.Add(a, uint32(aN)+44)) = mS
	aAL = *(*int32)(unsafe.Add(a, uint32(aN)+56))
	uX = aAL
	uY = MI
	uZ = mS
BC:
	*(*int32)(unsafe.Add(a, uint32(aN)+56)) = uX + (mP+15)&-8
	u0 = uX + uZ
	if uY == 0 {
		ix = u0
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(u0)+4)) = uY - uZ
	ix = u0
	goto cL
Br:
	uX = ME
	uY = uV
	uZ = mR
	goto BC
Bt:
	zj = ph
	goto Bu
Bv:
	zk = zj
	goto Bw
Bx:
	V = e
	W = b
	X = c
	Y = d
	Z = 7
	aa = k
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
By:
	uW = uV - mR
	goto Bz
BA:
	aAK = *(*int32)(unsafe.Add(a, uint32(aN)+40))
	MI = aAK
	goto BB
m9:
	V = e
	W = b
	X = c
	Y = d
	Z = 7
	aa = k
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
na:
	aAO = *(*int32)(unsafe.Add(a, uint32(fb)+8))
	base.MemoryCopy(m, ix+8, aAO, MJ)
	goto nb
mK:
	aVt = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aVt + 1
	goto mL
mM:
	ML = Fn20051(m, mT)
	a = m.M
	aAU = m.ExcPending
	if aAU != 0 {
		goto a
	}
	if ML != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = ML
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	aAV = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	u3 = aAV
	goto mN
mO:
	aA0 = *(*int32)(unsafe.Add(a, uint32(u2)+28))
	MM = aA0
	goto mP
mJ:
	aBh = MO - 1
	*(*uint16)(unsafe.Add(a, uint32(dV)+70)) = uint16(aBh)
	u7 = u5
	goto cG
mG:
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = 0
	aBl = *(*int32)(unsafe.Add(a, uint32(gJ)+20))
	mU = Fn20338(m, aBl, c+560)
	a = m.M
	aBm = m.ExcPending
	if aBm != 0 {
		goto a
	}
	if mU != 0 {
		gK = gI
		dW = mU
		goto al
	}
	aBn = *(*int32)(unsafe.Add(a, uint32(c)+560))
	if aBn == 0 {
		gK = gI
		dW = mU
		goto al
	}
	MV = mU
	goto cE
mH:
	bX = u6
BD:
	MQ = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	aBq = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(aBq) <= uint32(bX) {
		goto ej
	}
	aBr = *(*int32)(unsafe.Add(a, uint32(d)+348))
	if uint32(aBr) <= uint32(bX) {
		goto BE
	}
	aBt = *(*int32)(unsafe.Add(a, uint32(d)+352))
	if uint32(bX) < uint32(aBt) {
		goto ej
	}
	aBu = *(*int32)(unsafe.Add(a, uint32(d)+336))
	*(*int32)(unsafe.Add(a, uint32(bX))) = aBu
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = bX
bx:
	if MQ != 0 {
		bX = MQ
		goto BD
	}
	goto mI
ej:
	aBv = *(*int32)(unsafe.Add(a, uint32(d)+528))
	if aBv != 0 {
		goto BF
	}
	aBx = *(*int32)(unsafe.Add(a, _consts[39]))
	if aBx != 0 {
		goto BG
	}
BH:
	aBF = *(*int32)(unsafe.Add(a, _consts[60]))
	m.T0[aBF].(func(*base.Module, int32))(m, bX)
	a = m.M
	aBG = m.ExcPending
	if aBG != 0 {
		goto a
	}
	goto bx
BE:
	aBs = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(bX))) = aBs
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = bX
	goto bx
BF:
	Fn19923(m, d, bX)
	a = m.M
	aBw = m.ExcPending
	if aBw != 0 {
		goto a
	}
	goto bx
BG:
	aBy = *(*int32)(unsafe.Add(a, _consts[52]))
	aBz = m.T0[aBy].(func(*base.Module, int32) int32)(m, bX)
	a = m.M
	aBA = m.ExcPending
	if aBA != 0 {
		goto a
	}
	aBB = 25704416
	aBC = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = aBC - aBz
	aBD = 25704452
	aBE = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = aBE - 1
	goto BH
mD:
	y = e
	z = b
	A = c
	B = d
	C = x
	D = 0
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
mE:
	iy = mV
	goto mF
ek:
	*(*int32)(unsafe.Add(a, uint32(vj)+540)) = 0
	m4 = NJ
	m5 = NK
	iC = vj
	m6 = NL
	iD = NM
	vk = NN
	vl = NO
	m7 = NP
	vm = NQ
	vn = NR
	vo = NS
	pi = Yl
	m8 = NT
	vp = NU
	vq = NV
	pj = Ym
	vr = NW
	vs = NX
	vt = NY
	vu = NZ
	vv = N0
	vw = N1
	goto cC
M:
	Fn20298(m, gM)
	a = m.M
	aC4 = m.ExcPending
	if aC4 != 0 {
		goto a
	}
	Fn20298(m, M3)
	a = m.M
	aC5 = m.ExcPending
	if aC5 != 0 {
		goto a
	}
	NJ = e
	NK = b
	vj = c
	NL = d
	NM = gL
	NN = k
	NO = j
	NP = f
	NQ = l
	NR = w
	NS = n
	Yl = i
	NT = h
	NU = v
	NV = o
	Ym = g
	NW = p
	NX = q
	NY = r
	NZ = s
	N0 = t
	N1 = u
	goto ek
el:
	gL = 7
	gM = 0
	goto M
em:
	gL = 7
	gM = 0
	goto M
at:
	m3 = *(*int32)(unsafe.Add(a, uint32(c)+664))
	if m3 == 0 {
		gL = iB
		gM = bx
		goto M
	}
	aCS = *(*int32)(unsafe.Add(a, uint32(m3)+4))
	Fn20298(m, aCS)
	a = m.M
	aCT = m.ExcPending
	if aCT != 0 {
		goto a
	}
	aCU = *(*int32)(unsafe.Add(a, _consts[39]))
	if aCU != 0 {
		goto BI
	}
BJ:
	aC2 = *(*int32)(unsafe.Add(a, _consts[60]))
	m.T0[aC2].(func(*base.Module, int32))(m, m3)
	a = m.M
	aC3 = m.ExcPending
	if aC3 != 0 {
		goto a
	}
	gL = iB
	gM = bx
	goto M
mB:
	aBV = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+64)))
	if aBV == 0 {
		goto BK
	}
	M0 = Fn20335(m, cA)
	a = m.M
	aBZ = m.ExcPending
	if aBZ != 0 {
		goto a
	}
	if M0 != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = M0
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	M1 = cA + 72
	aB0 = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+67)))
	if aB0 == 0 {
		goto BL
	}
	M2 = 0
	M3 = M2
	u8 = M2
BM:
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 0
	fd = M1 + u8*88
	u9 = *(*int32)(unsafe.Add(a, uint32(fd)+8))
	if 17 <= u9 {
		goto BN
	}
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = 0
	NF = Fn20341(m, fd, u9, c+560, c+552)
	a = m.M
	aCM = m.ExcPending
	if aCM != 0 {
		goto a
	}
	NG = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if NF != 0 {
		gL = NF
		gM = NG
		goto M
	}
	m2 = NG
en:
	NH = u8 + 1
	aCN = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+67)))
	if uint32(NH) < uint32(aCN) {
		M3 = m2
		u8 = NH
		goto BM
	}
	vi = m2
BO:
	aCO = Fn20343(m, M1, vi)
	a = m.M
	aCP = m.ExcPending
	if aCP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cA)+20)) = vi
	NJ = e
	NK = b
	vj = c
	NL = d
	NM = aCO
	NN = k
	NO = j
	NP = f
	NQ = l
	NR = w
	NS = n
	Yl = i
	NT = h
	NU = v
	NV = o
	Ym = g
	NW = p
	NX = q
	NY = r
	NZ = s
	N0 = t
	N1 = u
	goto ek
BK:
	aBW = *(*int32)(unsafe.Add(a, uint32(cA)+40))
	if aBW == 0 {
		m9 = e
		iE = b
		na = c
		nb = d
		nc = x
		nd = j
		ne = f
		nf = l
		ng = w
		nh = n
		pk = i
		ni = h
		nj = v
		nk = o
		pl = g
		nl = p
		nm = q
		nn = r
		no = s
		np = t
		nq = u
		vx = 1
		goto mC
	}
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = 0
	aBX = Fn20340(m, cA+72, cA+40)
	a = m.M
	aBY = m.ExcPending
	if aBY != 0 {
		goto a
	}
	m4 = e
	m5 = b
	iC = c
	m6 = d
	iD = aBX
	vk = k
	vl = j
	m7 = f
	vm = l
	vn = w
	vo = n
	pi = i
	m8 = h
	vp = v
	vq = o
	pj = g
	vr = p
	vs = q
	vt = r
	vu = s
	vv = t
	vw = u
	goto cC
BL:
	vi = 0
	goto BO
BN:
	iA = 0
	M4 = -1
	Yb = 16
BP:
	M5 = 1
	mX = M4 + M5
	Yc = Yb << 4
	if Yc < base.I64_extend_i32_s(u9) {
		iA = iA + M5
		M4 = mX
		Yb = Yc
		goto BP
	}
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = 0
	M6 = *(*int32)(unsafe.Add(a, _consts[61]))
	if M6 != 0 {
		goto BQ
	}
BR:
	aB3 = *(*int32)(unsafe.Add(a, _consts[39]))
	if aB3 != 0 {
		goto BS
	}
	aCh = *(*int32)(unsafe.Add(a, _consts[40]))
	M8 = m.T0[aCh].(func(*base.Module, int32) int32)(m, 976)
	a = m.M
	aCi = m.ExcPending
	if aCi != 0 {
		goto a
	}
	if M8 == 0 {
		goto em
	}
	bx = M8
eo:
	vc = 0
	M9 = bx + 16
	base.MemoryFill(m, M9, vc, int32(960))
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = M9
	*(*int64)(unsafe.Add(a, uint32(bx))) = 16
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = bx + 912
	Na = *(*int32)(unsafe.Add(a, uint32(fd)+8))
	if Na <= vc {
		m2 = bx
		goto en
	}
	Nb = 7
	Nc = Na
	mZ = vc
	vd = 0
BT:
	*(*int32)(unsafe.Add(a, uint32(c)+548)) = 0
	Nd = 16
	Ne = Nc - vd
	if Nd <= Ne {
		goto BU
	}
	Nf = Ne
BV:
	Ng = Fn20341(m, fd, Nf, c+560, c+548)
	a = m.M
	aCj = m.ExcPending
	if aCj != 0 {
		goto a
	}
	if Ng != 0 {
		gL = Ng
		gM = bx
		goto M
	}
	aCk = *(*int32)(unsafe.Add(a, uint32(c)+548))
	m0 = Fn20342(m, fd, aCk, c+664)
	a = m.M
	aCl = m.ExcPending
	if aCl != 0 {
		goto a
	}
	if mX != 0 {
		goto BW
	}
	if m0 != 0 {
		iB = m0
		goto at
	}
	NC = bx
BX:
	aCK = *(*int32)(unsafe.Add(a, uint32(NC)+12))
	aCL = *(*int32)(unsafe.Add(a, uint32(c)+664))
	*(*int32)(unsafe.Add(a, uint32(aCK+mZ&15*56)+48)) = aCL
	ND = vd + 16
	NE = *(*int32)(unsafe.Add(a, uint32(fd)+8))
	if ND < NE {
		Nc = NE
		mZ = mZ + 1
		vd = ND
		goto BT
	}
	m2 = bx
	goto en
BQ:
	aB1 = m.T0[M6].(func(*base.Module, int32) int32)(m, 100)
	a = m.M
	aB2 = m.ExcPending
	if aB2 != 0 {
		goto a
	}
	if aB1 != 0 {
		goto el
	}
	goto BR
BS:
	aB4 = *(*int32)(unsafe.Add(a, _consts[48]))
	M7 = m.T0[aB4].(func(*base.Module, int32) int32)(m, 976)
	a = m.M
	aB5 = m.ExcPending
	if aB5 != 0 {
		goto a
	}
	aB6 = *(*int32)(unsafe.Add(a, _consts[49]))
	if uint32(aB6) <= 975 {
		goto BY
	}
BZ:
	Yd = *(*int64)(unsafe.Add(a, _consts[50]))
	if Yd <= 0 {
		goto by
	}
	Ye = base.I64_extend_i32_s(M7)
	Yf = int64(*(*uint32)(unsafe.Add(a, _consts[51])))
	if Yd-Ye <= Yf {
		goto B0
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = 0
by:
	aB7 = *(*int32)(unsafe.Add(a, _consts[40]))
	mY = m.T0[aB7].(func(*base.Module, int32) int32)(m, M7)
	a = m.M
	aB8 = m.ExcPending
	if aB8 != 0 {
		goto a
	}
	if mY == 0 {
		goto em
	}
	aB9 = *(*int32)(unsafe.Add(a, _consts[52]))
	aCa = m.T0[aB9].(func(*base.Module, int32) int32)(m, mY)
	a = m.M
	aCb = m.ExcPending
	if aCb != 0 {
		goto a
	}
	aCc = *(*int32)(unsafe.Add(a, _consts[51]))
	va = aCa + aCc
	*(*int32)(unsafe.Add(a, _consts[51])) = va
	aCd = *(*int32)(unsafe.Add(a, _consts[53]))
	if uint32(aCd) < uint32(va) {
		goto B1
	}
B2:
	aCe = 25704452
	aCf = *(*int32)(unsafe.Add(a, _consts[54]))
	vb = aCf + 1
	*(*int32)(unsafe.Add(a, _consts[54])) = vb
	aCg = *(*int32)(unsafe.Add(a, _consts[55]))
	if uint32(vb) <= uint32(aCg) {
		bx = mY
		goto eo
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = vb
	bx = mY
	goto eo
BY:
	*(*int32)(unsafe.Add(a, _consts[49])) = 976
	goto BZ
B0:
	*(*int32)(unsafe.Add(a, _consts[22])) = 1
	Yg = *(*int64)(unsafe.Add(a, _consts[56]))
	if Yg == 0 {
		goto by
	}
	if Yg-Ye <= Yf {
		goto el
	}
	goto by
B1:
	*(*int32)(unsafe.Add(a, _consts[53])) = va
	goto B2
BU:
	Nf = Nd
	goto BV
BW:
	if 7 <= uint32(mX-1) {
		goto B3
	}
	Nj = 1
B4:
	Nk = Nj
	Nl = iA & Nb
B5:
	Nm = Nk << 4
	Nn = Nl - 1
	if Nn != 0 {
		Nk = Nm
		Nl = Nn
		goto B5
	}
	No = Nm
B6:
	if m0 != 0 {
		iB = m0
		goto at
	}
	vf = No
	Np = bx
	Nq = iA
B7:
	aCm = *(*int32)(unsafe.Add(a, uint32(Np)+12))
	aCn = base.I32_div_s(mZ, vf)
	aCo = base.I32_rem_s(aCn, int32(16))
	Nr = aCm + aCo*56
	Ns = *(*int32)(unsafe.Add(a, uint32(Nr)+48))
	if Ns == 0 {
		goto B8
	}
	Nz = Ns
B9:
	aCJ = base.I32_div_s(vf, int32(16))
	NA = *(*int32)(unsafe.Add(a, uint32(Nz)+4))
	NB = Nq - 1
	if NB != 0 {
		vf = aCJ
		Np = NA
		Nq = NB
		goto B7
	}
	NC = NA
	goto BX
B3:
	Nh = iA & -8
Ca:
	Ni = Nh - 8
	if Ni != 0 {
		Nh = Ni
		goto Ca
	}
	ve = 0
	if mX&Nb == ve {
		No = ve
		goto B6
	}
	Nj = ve
	goto B4
B8:
	Nt = *(*int32)(unsafe.Add(a, _consts[61]))
	if Nt != 0 {
		goto Cb
	}
Cc:
	aCr = *(*int32)(unsafe.Add(a, _consts[39]))
	if aCr != 0 {
		goto Cd
	}
	aCF = *(*int32)(unsafe.Add(a, _consts[40]))
	Nv = m.T0[aCF].(func(*base.Module, int32) int32)(m, 976)
	a = m.M
	aCG = m.ExcPending
	if aCG != 0 {
		goto a
	}
	if Nv != 0 {
		dX = Nv
		goto bz
	}
bA:
	iB = 7
	goto at
bz:
	Nw = dX + 16
	base.MemoryFill(m, Nw, int32(0), int32(960))
	*(*int32)(unsafe.Add(a, uint32(dX)+12)) = Nw
	*(*int64)(unsafe.Add(a, uint32(dX))) = 16
	*(*int32)(unsafe.Add(a, uint32(dX)+8)) = dX + 912
	Nx = Nr + 48
	Ny = Fn20342(m, fd, dX, Nx)
	a = m.M
	aCH = m.ExcPending
	if aCH != 0 {
		goto a
	}
	if Ny != 0 {
		iB = Ny
		goto at
	}
	aCI = *(*int32)(unsafe.Add(a, uint32(Nx)))
	Nz = aCI
	goto B9
Cb:
	aCp = m.T0[Nt].(func(*base.Module, int32) int32)(m, 100)
	a = m.M
	aCq = m.ExcPending
	if aCq != 0 {
		goto a
	}
	if aCp != 0 {
		goto bA
	}
	goto Cc
Cd:
	aCs = *(*int32)(unsafe.Add(a, _consts[48]))
	Nu = m.T0[aCs].(func(*base.Module, int32) int32)(m, 976)
	a = m.M
	aCt = m.ExcPending
	if aCt != 0 {
		goto a
	}
	aCu = *(*int32)(unsafe.Add(a, _consts[49]))
	if uint32(aCu) <= 975 {
		goto Ce
	}
Cf:
	Yh = *(*int64)(unsafe.Add(a, _consts[50]))
	if Yh <= 0 {
		goto bB
	}
	Yi = base.I64_extend_i32_s(Nu)
	Yj = int64(*(*uint32)(unsafe.Add(a, _consts[51])))
	if Yh-Yi <= Yj {
		goto Cg
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = 0
bB:
	aCv = *(*int32)(unsafe.Add(a, _consts[40]))
	m1 = m.T0[aCv].(func(*base.Module, int32) int32)(m, Nu)
	a = m.M
	aCw = m.ExcPending
	if aCw != 0 {
		goto a
	}
	if m1 == 0 {
		goto bA
	}
	aCx = *(*int32)(unsafe.Add(a, _consts[52]))
	aCy = m.T0[aCx].(func(*base.Module, int32) int32)(m, m1)
	a = m.M
	aCz = m.ExcPending
	if aCz != 0 {
		goto a
	}
	aCA = *(*int32)(unsafe.Add(a, _consts[51]))
	vg = aCy + aCA
	*(*int32)(unsafe.Add(a, _consts[51])) = vg
	aCB = *(*int32)(unsafe.Add(a, _consts[53]))
	if uint32(aCB) < uint32(vg) {
		goto Ch
	}
Ci:
	aCC = 25704452
	aCD = *(*int32)(unsafe.Add(a, _consts[54]))
	vh = aCD + 1
	*(*int32)(unsafe.Add(a, _consts[54])) = vh
	aCE = *(*int32)(unsafe.Add(a, _consts[55]))
	if uint32(vh) <= uint32(aCE) {
		dX = m1
		goto bz
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = vh
	dX = m1
	goto bz
Ce:
	*(*int32)(unsafe.Add(a, _consts[49])) = 976
	goto Cf
Cg:
	*(*int32)(unsafe.Add(a, _consts[22])) = 1
	Yk = *(*int64)(unsafe.Add(a, _consts[56]))
	if Yk == 0 {
		goto bB
	}
	if Yj < Yk-Yi {
		goto bB
	}
	goto bA
Ch:
	*(*int32)(unsafe.Add(a, _consts[53])) = vg
	goto Ci
BI:
	aCV = *(*int32)(unsafe.Add(a, _consts[52]))
	aCW = m.T0[aCV].(func(*base.Module, int32) int32)(m, m3)
	a = m.M
	aCX = m.ExcPending
	if aCX != 0 {
		goto a
	}
	aCY = 25704416
	aCZ = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = aCZ - aCW
	aC0 = 25704452
	aC1 = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = aC1 - 1
	goto BJ
mz:
	N2 = 0
	aDd = int32(*(*uint8)(unsafe.Add(a, uint32(gN))))
	if aDd != 0 {
		goto Cj
	}
	N3 = *(*int32)(unsafe.Add(a, uint32(gN)+116))
	aDe = int32(*(*uint8)(unsafe.Add(a, uint32(N3)+8)))
	if aDe == 0 {
		goto Ck
	}
	zl = int64(*(*uint16)(unsafe.Add(a, uint32(N3)+24)))
	iF = int32(*(*int8)(unsafe.Add(a, uint32(gN)+68)))
	if iF <= 0 {
		zn = zl
		goto ep
	}
	if 4 <= uint32(iF) {
		goto Cl
	}
	Yo = zl
	N6 = N2
Cm:
	vz = N6<<2 + gN + 120
	Yp = Yo
	N7 = iF & 3
Cn:
	aDj = *(*int32)(unsafe.Add(a, uint32(vz)))
	aVz = int64(*(*uint16)(unsafe.Add(a, uint32(aDj)+24)))
	Yq = (aVz + 1) * Yp
	N8 = N7 - 1
	if N8 != 0 {
		vz = vz + 4
		Yp = Yq
		N7 = N8
		goto Cn
	}
	zn = Yq
ep:
	eB = zn
eq:
	if 8 <= uint64(eB) {
		goto Co
	}
	if uint64(eB) < 2 {
		Og = 0
		goto Cp
	}
	zq = eB
	Oe = 40
Cq:
	Yt = zq << 1
	Of = Oe - 10
	if uint64(zq) < 4 {
		zq = Yt
		Oe = Of
		goto Cq
	}
	zr = Yt
	vB = Of
er:
	aDk = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(zr)&7<<1)+uint32(_consts[62]))))
	Og = vB + aDk - 10
Cp:
	zs = base.I64_extend_i32_s(base.I32_extend16_s(Og))
	goto mA
Cj:
	eB = 0
	goto eq
Ck:
	eB = -1
	goto eq
Cl:
	gO = gN + 132
	Yn = zl
	N4 = N2
Cr:
	aDf = *(*int32)(unsafe.Add(a, uint32(gO)))
	aVv = int64(*(*uint16)(unsafe.Add(a, uint32(aDf)+24)))
	pm = 1
	N5 = 4
	aDg = *(*int32)(unsafe.Add(a, uint32(gO-N5)))
	aVw = int64(*(*uint16)(unsafe.Add(a, uint32(aDg)+24)))
	aDh = *(*int32)(unsafe.Add(a, uint32(gO-8)))
	aVx = int64(*(*uint16)(unsafe.Add(a, uint32(aDh)+24)))
	aDi = *(*int32)(unsafe.Add(a, uint32(gO-12)))
	aVy = int64(*(*uint16)(unsafe.Add(a, uint32(aDi)+24)))
	zm = (aVv + pm) * ((aVw + pm) * ((aVx + pm) * ((aVy + pm) * Yn)))
	vy = N4 + N5
	if iF&124 != vy {
		gO = gO + 16
		Yn = zm
		N4 = vy
		goto Cr
	}
	if iF&3 == 0 {
		zn = zm
		goto ep
	}
	Yo = zm
	N6 = vy
	goto Cm
Co:
	N9 = 40
	if 256 <= uint64(eB) {
		goto Cs
	}
	pn = eB
	vA = N9
Ct:
	if uint64(pn) < 16 {
		zr = pn
		vB = vA
		goto er
	}
	zp = pn
	Oc = vA
Cu:
	Ys = int64(uint64(zp) >> 1)
	Od = Oc + 10
	if 31 < uint64(zp) {
		zp = Ys
		Oc = Od
		goto Cu
	}
	zr = Ys
	vB = Od
	goto er
Cs:
	zo = eB
	Oa = N9
Cv:
	Yr = int64(uint64(zo) >> 4)
	Ob = Oa + 40
	if 4095 < uint64(zo) {
		zo = Yr
		Oa = Ob
		goto Cv
	}
	pn = Yr
	vA = Ob
	goto Ct
cB:
	y = e
	z = b
	A = c
	B = d
	C = ns
	D = 0
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
aR:
	nu = 0
	iG = Fn20345(m, nt, c+560)
	a = m.M
	aDq = m.ExcPending
	if aDq != 0 {
		goto a
	}
	Oh = 0
	*(*int32)(unsafe.Add(a, uint32(fe)+24)) = Oh
	*(*uint8)(unsafe.Add(a, uint32(fe)+3)) = uint8(Oh)
	Oi = *(*int32)(unsafe.Add(a, uint32(c)+560))
	*(*uint8)(unsafe.Add(a, uint32(fe)+2)) = uint8(Oi)
	if iG != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = iG
		aa = nu
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	aDr = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aDr <= 0 {
		y = e
		z = b
		A = c
		B = d
		C = iG
		D = nu
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	if Oi == 0 {
		y = e
		z = b
		A = c
		B = d
		C = iG
		D = nu
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	ai = e
	aj = b
	ak = c
	al = d
	am = iG
	an = nu
	ao = j
	ah = f
	ap = l
	aq = w
	ar = n
	aB = i
	as = h
	at = v
	au = o
	aC = g
	av = p
	aw = q
	ax = r
	ay = s
	az = t
	aA = u
	goto d
my:
	*(*int32)(unsafe.Add(a, uint32(fe)+28)) = -1
	aDn = int32(*(*uint8)(unsafe.Add(a, uint32(nt))))
	if aDn == 0 {
		y = e
		z = b
		A = c
		B = d
		C = x
		D = k
		E = j
		F = f
		G = l
		H = w
		I = n
		T = i
		J = h
		K = v
		L = o
		U = g
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		goto b
	}
	goto aR
mw:
	ff = Fn20317(m, e, Oj, 1, 3)
	a = m.M
	aDt = m.ExcPending
	if aDt != 0 {
		goto a
	}
	if ff == 0 {
		aF = e
		aG = b
		aH = c
		aD = d
		aI = k
		aJ = f
		aL = i
		aK = h
		aM = g
		goto e
	}
	aDu = 1
	*(*uint8)(unsafe.Add(a, uint32(ff)+4)) = uint8(aDu)
	*(*int32)(unsafe.Add(a, uint32(ff)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(ff)+36)) = 25704896
	aDv = int32(*(*uint8)(unsafe.Add(a, uint32(ff)+5)))
	aDw = aDv | 8
	*(*uint8)(unsafe.Add(a, uint32(ff)+5)) = uint8(aDw)
	iH = ff
	goto mx
mq:
	Fn20309(m, gP)
	a = m.M
	aDE = m.ExcPending
	if aDE != 0 {
		goto a
	}
	goto mr
ms:
	aDJ = 1
	*(*uint16)(unsafe.Add(a, uint32(gP)+16)) = uint16(aDJ)
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
Cw:
	aDV = 1
	*(*uint16)(unsafe.Add(a, uint32(gP)+16)) = uint16(aDV)
	y = e
	z = b
	A = c
	B = d
	C = nw
	D = 0
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
mt:
	Ol = *(*int32)(unsafe.Add(a, uint32(nv)))
	aDM = *(*int32)(unsafe.Add(a, uint32(Ol)))
	aDN = *(*int32)(unsafe.Add(a, uint32(aDM)+48))
	vD = m.T0[aDN].(func(*base.Module, int32, int32) int32)(m, nv, c+560)
	a = m.M
	aDO = m.ExcPending
	if aDO != 0 {
		goto a
	}
	Fn20295(m, e, Ol)
	a = m.M
	aDP = m.ExcPending
	if aDP != 0 {
		goto a
	}
	if vD != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = vD
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	vF = vD
	vG = 0
	vH = c + 560
	goto cA
mu:
	nw = Fn20315(m, dY)
	a = m.M
	aDR = m.ExcPending
	if aDR != 0 {
		goto a
	}
	if nw != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = nw
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	aDS = int32(*(*uint8)(unsafe.Add(a, uint32(dY)+2)))
	if aDS != 0 {
		goto Cw
	}
	aDT = *(*int32)(unsafe.Add(a, uint32(dY)+36))
	vE = aDT
	Om = nw
	goto mv
mi:
	Fn20309(m, da)
	a = m.M
	aDZ = m.ExcPending
	if aDZ != 0 {
		goto a
	}
	goto mj
mk:
	Op = vI
	goto ml
mm:
	Or = Op
	goto mn
mo:
	*(*int32)(unsafe.Add(a, uint32(da)+12)) = nx
	aD8 = 16400
	*(*uint16)(unsafe.Add(a, uint32(da)+16)) = uint16(aD8)
	ny = x
	goto mp
mb:
	Os = *(*int32)(unsafe.Add(a, uint32(vK)+20))
	aEj = *(*int32)(unsafe.Add(a, uint32(Os)+12))
	aEk = *(*int32)(unsafe.Add(a, uint32(Os)+8))
	aEl = *(*int32)(unsafe.Add(a, uint32(aEk)+4))
	Ot = aEj + aEl*56
	aEm = *(*int32)(unsafe.Add(a, uint32(Ot)+32))
	Ov = Ot + 20
	Ow = aEm
	goto mc
md:
	Ox = *(*int32)(unsafe.Add(a, uint32(dZ)+32))
	*(*int32)(unsafe.Add(a, uint32(dZ)+8)) = Ox
	Oy = Ox
	Oz = 16
	goto mf
me:
	V = e
	W = b
	X = c
	Y = d
	Z = 7
	aa = k
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
mg:
	base.MemoryCopy(m, Oy, Ow, iI)
	goto mh
Cx:
	*(*int32)(unsafe.Add(a, uint32(gR)+32)) = 0
	V = e
	W = b
	X = c
	Y = d
	Z = 7
	aa = k
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
l5:
	vM = *(*int32)(unsafe.Add(a, uint32(OB)+40))
	aVD = int64(*(*uint16)(unsafe.Add(a, uint32(vM)+6)))
	Yu = aVD*40 + 72
	OD = *(*int32)(unsafe.Add(a, uint32(vM)+12))
	if OD != 0 {
		goto Cy
	}
	aEA = Fn19930(m, Yu)
	a = m.M
	aEB = m.ExcPending
	if aEB != 0 {
		goto a
	}
	d0 = aEA
Cz:
	if d0 == 0 {
		goto Cx
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = vM
	*(*int32)(unsafe.Add(a, uint32(gR)+32)) = d0
	*(*uint16)(unsafe.Add(a, uint32(d0)+20)) = uint16(vL)
	*(*int32)(unsafe.Add(a, uint32(d0)+4)) = d0 + 32
	nA = d0
	goto l6
Cy:
	aEy = Fn19943(m, OD, Yu)
	a = m.M
	aEz = m.ExcPending
	if aEz != 0 {
		goto a
	}
	d0 = aEy
	goto Cz
l7:
	OE = *(*int32)(unsafe.Add(a, uint32(gR)+20))
	aED = *(*int32)(unsafe.Add(a, uint32(OE)+12))
	aEE = *(*int32)(unsafe.Add(a, uint32(OE)+8))
	aEF = *(*int32)(unsafe.Add(a, uint32(aEE)+4))
	OF = aED + aEF*56
	aEG = *(*int32)(unsafe.Add(a, uint32(OF)+32))
	OH = OF + 20
	OI = aEG
	goto l8
cz:
	vO = 0
	OL = j + aEv*40
	aEL = *(*int32)(unsafe.Add(a, uint32(OL)+12))
	aEM = *(*int32)(unsafe.Add(a, uint32(OL)+8))
	aEN = Fn20332(m, aEL, aEM, nA, vO)
	a = m.M
	aEO = m.ExcPending
	if aEO != 0 {
		goto a
	}
	if aEN != 0 {
		ai = e
		aj = b
		ak = c
		al = d
		am = x
		an = vO
		ao = j
		ah = f
		ap = l
		aq = w
		ar = n
		aB = i
		as = h
		at = v
		au = o
		aC = g
		av = p
		aw = q
		ax = r
		ay = s
		az = t
		aA = u
		goto d
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = vO
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
ma:
	OK = OJ - 1
	if OK != 0 {
		vN = vN + 40
		OJ = OK
		goto l9
	}
	goto cz
l4:
	fh = OM
	iJ = 0
	goto ak
lR:
	aVI = *(*int64)(unsafe.Add(a, uint32(j+OT*40)))
	bA = aVI
	goto lS
lT:
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(gT)
	be = bj + 1
	goto lY
lU:
	aFa = gT & 127
	*(*uint8)(unsafe.Add(a, uint32(bj)+1)) = uint8(aFa)
	aFb = int32(uint32(gT)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(aFb)
	O5 = 2
	goto lX
lV:
	aFc = m.G0
	iL = aFc - 16
	zt = dq
	iM = 1
	vS = iL + 3
	nB = 0
CA:
	aFd = base.I32_wrap_i64(zt) | 128
	*(*uint8)(unsafe.Add(a, uint32(nB+(iL+6)))) = uint8(aFd)
	vT = 1
	vU = nB + vT
	Yw = int64(uint64(zt) >> 7)
	if Yw != 0 {
		zt = Yw
		iM = iM + vT
		vS = vS + vT
		nB = vU
		goto CA
	}
	aFe = int32(*(*uint8)(unsafe.Add(a, uint32(iL)+6)))
	aFf = aFe & 127
	*(*uint8)(unsafe.Add(a, uint32(iL)+6)) = uint8(aFf)
	OU = iM & 3
	OV = 0
	if 4 <= uint32(iM) {
		goto CB
	}
	O0 = nB
	O1 = OV
CC:
	vW = bj + O1
	vX = iL + 6 + O0
	O2 = OU
CD:
	aFk = int32(*(*uint8)(unsafe.Add(a, uint32(vX))))
	*(*uint8)(unsafe.Add(a, uint32(vW))) = uint8(aFk)
	vY = 1
	O3 = O2 - vY
	if O3 != 0 {
		vW = vW + vY
		vX = vX - vY
		O2 = O3
		goto CD
	}
CE:
	O4 = vU
	goto lW
CB:
	gU = vS
	vV = OV
CF:
	nC = bj + vV
	OW = 3
	aFg = int32(*(*uint8)(unsafe.Add(a, uint32(gU+OW))))
	*(*uint8)(unsafe.Add(a, uint32(nC))) = uint8(aFg)
	OX = 1
	OY = 2
	aFh = int32(*(*uint8)(unsafe.Add(a, uint32(gU+OY))))
	*(*uint8)(unsafe.Add(a, uint32(nC+OX))) = uint8(aFh)
	aFi = int32(*(*uint8)(unsafe.Add(a, uint32(gU+OX))))
	*(*uint8)(unsafe.Add(a, uint32(nC+OY))) = uint8(aFi)
	aFj = int32(*(*uint8)(unsafe.Add(a, uint32(gU))))
	*(*uint8)(unsafe.Add(a, uint32(nC+OW))) = uint8(aFj)
	OZ = 4
	nD = vV + OZ
	if iM&-4 != nD {
		gU = gU - OZ
		vV = nD
		goto CF
	}
	if OU == 0 {
		goto CE
	}
	O0 = nD ^ -1 + vU
	O1 = nD
	goto CC
lZ:
	if uint64(bA) <= 127 {
		goto CG
	}
	if uint64(bA) <= 16383 {
		goto CH
	}
	if uint64(bA) <= 72057594037927935 {
		goto CI
	}
	*(*uint8)(unsafe.Add(a, uint32(be)+8)) = uint8(bA)
	v7 = base.I32_wrap_i64(bA)
	d3 = 128
	aFF = int32(uint32(v7)>>8) | d3
	*(*uint8)(unsafe.Add(a, uint32(be)+7)) = uint8(aFF)
	aFG = int32(uint32(v7)>>15) | d3
	*(*uint8)(unsafe.Add(a, uint32(be)+6)) = uint8(aFG)
	aFH = int32(uint32(v7)>>22) | d3
	*(*uint8)(unsafe.Add(a, uint32(be)+5)) = uint8(aFH)
	aFI = base.I32_wrap_i64(int64(uint64(bA)>>29)) | d3
	*(*uint8)(unsafe.Add(a, uint32(be)+4)) = uint8(aFI)
	aFJ = base.I32_wrap_i64(int64(uint64(bA)>>36)) | d3
	*(*uint8)(unsafe.Add(a, uint32(be)+3)) = uint8(aFJ)
	aFK = base.I32_wrap_i64(int64(uint64(bA)>>43)) | d3
	*(*uint8)(unsafe.Add(a, uint32(be)+2)) = uint8(aFK)
	aFL = base.I32_wrap_i64(int64(uint64(bA)>>50)) | d3
	*(*uint8)(unsafe.Add(a, uint32(be)+1)) = uint8(aFL)
	aFM = base.I32_wrap_i64(int64(uint64(bA)>>57)) | d3
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(aFM)
	Ph = 9
CJ:
	v8 = Ph
es:
	fj = v8 + be
	goto l0
CG:
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(bA)
	v8 = 1
	goto es
CH:
	O6 = base.I32_wrap_i64(bA)
	aFu = O6 & 127
	*(*uint8)(unsafe.Add(a, uint32(be)+1)) = uint8(aFu)
	aFv = int32(uint32(O6)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(aFv)
	v8 = 2
	goto es
CI:
	aFw = m.G0
	iN = aFw - 16
	zu = bA
	iO = 1
	v0 = iN + 3
	nE = 0
CK:
	aFx = base.I32_wrap_i64(zu) | 128
	*(*uint8)(unsafe.Add(a, uint32(nE+(iN+6)))) = uint8(aFx)
	v1 = 1
	v2 = nE + v1
	Yx = int64(uint64(zu) >> 7)
	if Yx != 0 {
		zu = Yx
		iO = iO + v1
		v0 = v0 + v1
		nE = v2
		goto CK
	}
	aFy = int32(*(*uint8)(unsafe.Add(a, uint32(iN)+6)))
	aFz = aFy & 127
	*(*uint8)(unsafe.Add(a, uint32(iN)+6)) = uint8(aFz)
	O7 = iO & 3
	O8 = 0
	if 4 <= uint32(iO) {
		goto CL
	}
	Pd = nE
	Pe = O8
CM:
	v4 = be + Pe
	v5 = iN + 6 + Pd
	Pf = O7
CN:
	aFE = int32(*(*uint8)(unsafe.Add(a, uint32(v5))))
	*(*uint8)(unsafe.Add(a, uint32(v4))) = uint8(aFE)
	v6 = 1
	Pg = Pf - v6
	if Pg != 0 {
		v4 = v4 + v6
		v5 = v5 - v6
		Pf = Pg
		goto CN
	}
CO:
	Ph = v2
	goto CJ
CL:
	gV = v0
	v3 = O8
CP:
	nF = be + v3
	O9 = 3
	aFA = int32(*(*uint8)(unsafe.Add(a, uint32(gV+O9))))
	*(*uint8)(unsafe.Add(a, uint32(nF))) = uint8(aFA)
	Pa = 1
	Pb = 2
	aFB = int32(*(*uint8)(unsafe.Add(a, uint32(gV+Pb))))
	*(*uint8)(unsafe.Add(a, uint32(nF+Pa))) = uint8(aFB)
	aFC = int32(*(*uint8)(unsafe.Add(a, uint32(gV+Pa))))
	*(*uint8)(unsafe.Add(a, uint32(nF+Pb))) = uint8(aFC)
	aFD = int32(*(*uint8)(unsafe.Add(a, uint32(gV))))
	*(*uint8)(unsafe.Add(a, uint32(nF+O9))) = uint8(aFD)
	Pc = 4
	nG = v3 + Pc
	if iO&-4 != nG {
		gV = gV - Pc
		v3 = nG
		goto CP
	}
	if O7 == 0 {
		goto CO
	}
	Pd = nG ^ -1 + v2
	Pe = nG
	goto CM
l1:
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = 82969
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 8646157
	Pj = 11
	Fn19918(m, Pj, 9006668, c+208)
	a = m.M
	aFO = m.ExcPending
	if aFO != 0 {
		goto a
	}
	V = e
	W = b
	X = c
	Y = d
	Z = Pj
	aa = k
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
cy:
	nH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = nH
	aFQ = *(*int32)(unsafe.Add(a, uint32(d1)+20))
	Pk = *(*int32)(unsafe.Add(a, uint32(aFQ)))
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = nH
	if uint32(d5) <= uint32(wc) {
		goto CQ
	}
	Pl = int32(*(*uint16)(unsafe.Add(a, uint32(wb)+16)))
	Yy = base.I64_extend_i32_u(Pl)
	aFS = *(*int32)(unsafe.Add(a, uint32(wb)+52))
	aFT = *(*int32)(unsafe.Add(a, uint32(aFS)+40))
	aVJ = base.I64_rem_s(base.I64_extend_i32_u(d5)-Yy, base.I64_extend_i32_u(aFT-4))
	Pm = base.I32_wrap_i64(aVJ + Yy)
	if wc < Pm {
		goto CR
	}
	gW = Pm
CS:
	aFU = *(*int32)(unsafe.Add(a, uint32(bY)+84))
	Pn = gW + (fj - aFU)
	*(*int32)(unsafe.Add(a, uint32(bY)+88)) = Pn
	if uint32(d5) <= uint32(gW) {
		wd = gW
		we = nH
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(bY)+88)) = Pn + 4
	wd = gW
	we = gW + fj
et:
	Po = 0
	if uint32(d4) < uint32(d5) {
		goto CT
	}
	Pr = Po
CU:
	Ps = d4
	wg = wd
	Pt = v9
	Pu = fj
	Pv = Pr
	Pw = d5
	db = Po
	fk = we
CV:
	iP = Pw - wg
	iQ = Ps
	iR = wg
	nI = Pt
	nJ = Pu
	wh = Pv
CW:
	if iQ != 0 {
		goto CX
	}
	wi = iR
	Px = nI
	gX = nJ
	Py = 0
CY:
	if wi != 0 {
		goto CZ
	}
	wl = 0
	nL = *(*int32)(unsafe.Add(a, uint32(c)+560))
	if nL != 0 {
		nO = wl
		gZ = nL
		nP = gX
		g0 = db
		nQ = fk
		goto bC
	}
	if iP == 0 {
		nO = wl
		gZ = nL
		nP = gX
		g0 = db
		nQ = fk
		goto bC
	}
	if fk == 0 {
		nO = wl
		gZ = nL
		nP = gX
		g0 = db
		nQ = fk
		goto bC
	}
	nM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = nM
	*(*int32)(unsafe.Add(a, uint32(c)+548)) = nM
	aF5 = Fn20276(m, bY, c+548, c+552, nM, nM)
	a = m.M
	aF6 = m.ExcPending
	if aF6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = aF5
	wm = *(*int32)(unsafe.Add(a, uint32(c)+552))
	PC = 8
	*(*int32)(unsafe.Add(a, uint32(fk))) = int32(uint32((wm^base.I32_rotr(wm, int32(16)))&-16711936)>>(uint(PC)%32)) ^ base.I32_rotr(wm, PC)
	aF7 = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+17)))
	if aF7 == 0 {
		goto eu
	}
	if db == 0 {
		goto eu
	}
	aF8 = *(*int32)(unsafe.Add(a, uint32(c)+552))
	aF9 = *(*int32)(unsafe.Add(a, uint32(db)+4))
	Fn20285(m, bY, aF8, 4, aF9, c+560)
	a = m.M
	aGa = m.ExcPending
	if aGa != 0 {
		goto a
	}
C0:
	iS = *(*int32)(unsafe.Add(a, uint32(db)+72))
	aGb = int32(*(*uint8)(unsafe.Add(a, uint32(iS)+28)))
	if aGb&32 != 0 {
		goto C1
	}
	Fn19977(m, iS)
	a = m.M
	aGe = m.ExcPending
	if aGe != 0 {
		goto a
	}
ev:
	wn = *(*int32)(unsafe.Add(a, uint32(c)+548))
	if wn != 0 {
		goto C2
	}
	PG = gX
	PH = fk
	PI = 0
C3:
	aGg = *(*int32)(unsafe.Add(a, uint32(c)+560))
	nO = PI
	gZ = aGg
	nP = PG
	g0 = wn
	nQ = PH
bC:
	if iP == 0 {
		iT = gZ
		nR = g0
		goto ew
	}
	if gZ == 0 {
		Ps = Py
		wg = nO
		Pt = Px
		Pu = nP
		Pv = wh
		Pw = iP
		db = g0
		fk = nQ
		goto CV
	}
	iT = gZ
	nR = g0
ew:
	if nR == 0 {
		goto ex
	}
	iU = *(*int32)(unsafe.Add(a, uint32(nR)+72))
	aGh = int32(*(*uint8)(unsafe.Add(a, uint32(iU)+28)))
	if aGh&32 != 0 {
		goto C4
	}
	Fn19977(m, iU)
	a = m.M
	aGk = m.ExcPending
	if aGk != 0 {
		goto a
	}
ex:
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+664))
	if g1 == 0 {
		goto ey
	}
	aGl = int32(*(*uint8)(unsafe.Add(a, uint32(g1)+28)))
	if aGl&32 != 0 {
		goto C5
	}
	Fn19977(m, g1)
	a = m.M
	aGo = m.ExcPending
	if aGo != 0 {
		goto a
	}
ey:
	if iT != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = iT
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	y = e
	z = b
	A = c
	B = d
	C = iT
	D = 0
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
l2:
	base.MemoryCopy(m, fj, v9, d4)
	goto l3
CQ:
	aFR = *(*int32)(unsafe.Add(a, uint32(bY)+84))
	*(*int32)(unsafe.Add(a, uint32(bY)+88)) = fj + d5 - aFR
	wd = d5
	we = nH
	goto et
CR:
	gW = Pl
	goto CS
CT:
	if !(uint32(Pi) < uint32(wa+4)) {
		wf = *(*int32)(unsafe.Add(a, uint32(wa)))
		Pq = 8
		Pr = int32(uint32((wf^base.I32_rotr(wf, int32(16)))&-16711936)>>(uint(Pq)%32)) ^ base.I32_rotr(wf, Pq)
		goto CU
	}
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = 82994
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 8646157
	Pp = 11
	Fn19918(m, Pp, 9006668, c+224)
	a = m.M
	aFV = m.ExcPending
	if aFV != 0 {
		goto a
	}
	V = e
	W = b
	X = c
	Y = d
	Z = Pp
	aa = k
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
CX:
	if uint32(iR) < uint32(iQ) {
		goto C6
	}
	fl = iQ
C7:
	if fl != 0 {
		goto C8
	}
C9:
	wi = iR - fl
	Px = fl + nI
	gX = fl + nJ
	Py = iQ - fl
	goto CY
C6:
	fl = iR
	goto C7
C8:
	base.MemoryCopy(m, nJ, nI, fl)
	goto C9
CZ:
	gY = *(*int32)(unsafe.Add(a, uint32(c)+664))
	if gY == 0 {
		goto ez
	}
	aFW = int32(*(*uint8)(unsafe.Add(a, uint32(gY)+28)))
	if aFW&32 != 0 {
		goto Da
	}
	Fn19977(m, gY)
	a = m.M
	aFZ = m.ExcPending
	if aFZ != 0 {
		goto a
	}
ez:
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = 0
	aF0 = *(*int32)(unsafe.Add(a, uint32(Pk)+220))
	wj = m.T0[aF0].(func(*base.Module, int32, int32, int32, int32) int32)(m, Pk, wh, c+664, 2)
	a = m.M
	aF1 = m.ExcPending
	if aF1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = wj
	if wj != 0 {
		iT = wj
		nR = db
		goto ew
	}
	aF2 = *(*int32)(unsafe.Add(a, uint32(c)+664))
	Pz = *(*int32)(unsafe.Add(a, uint32(aF2)+4))
	wk = *(*int32)(unsafe.Add(a, uint32(Pz)))
	PA = 8
	PB = 4
	aF3 = *(*int32)(unsafe.Add(a, uint32(d1)+20))
	aF4 = *(*int32)(unsafe.Add(a, uint32(aF3)+40))
	iQ = aF4 - PB
	iR = wi
	nI = Pz + PB
	nJ = gX
	wh = int32(uint32((wk^base.I32_rotr(wk, int32(16)))&-16711936)>>(uint(PA)%32)) ^ base.I32_rotr(wk, PA)
	goto CW
Da:
	nK = *(*int32)(unsafe.Add(a, uint32(gY)+20))
	aFX = *(*int32)(unsafe.Add(a, uint32(nK)+144))
	*(*int32)(unsafe.Add(a, uint32(nK)+144)) = gY
	*(*int32)(unsafe.Add(a, uint32(gY)+16)) = aFX
	aFY = *(*int32)(unsafe.Add(a, uint32(nK)+128))
	*(*int32)(unsafe.Add(a, uint32(nK)+128)) = aFY - 1
	goto ez
eu:
	if db == 0 {
		goto ev
	}
	goto C0
C1:
	nN = *(*int32)(unsafe.Add(a, uint32(iS)+20))
	aGc = *(*int32)(unsafe.Add(a, uint32(nN)+144))
	*(*int32)(unsafe.Add(a, uint32(nN)+144)) = iS
	*(*int32)(unsafe.Add(a, uint32(iS)+16)) = aGc
	aGd = *(*int32)(unsafe.Add(a, uint32(nN)+128))
	*(*int32)(unsafe.Add(a, uint32(nN)+128)) = aGd - 1
	goto ev
C2:
	wo = *(*int32)(unsafe.Add(a, uint32(wn)+56))
	*(*int32)(unsafe.Add(a, uint32(wo))) = 0
	PD = 4
	aGf = *(*int32)(unsafe.Add(a, uint32(bY)+40))
	PE = aGf - PD
	if uint32(PE) < uint32(iP) {
		goto Db
	}
	PF = iP
Dc:
	PG = wo + PD
	PH = wo
	PI = PF
	goto C3
Db:
	PF = PE
	goto Dc
C4:
	nS = *(*int32)(unsafe.Add(a, uint32(iU)+20))
	aGi = *(*int32)(unsafe.Add(a, uint32(nS)+144))
	*(*int32)(unsafe.Add(a, uint32(nS)+144)) = iU
	*(*int32)(unsafe.Add(a, uint32(iU)+16)) = aGi
	aGj = *(*int32)(unsafe.Add(a, uint32(nS)+128))
	*(*int32)(unsafe.Add(a, uint32(nS)+128)) = aGj - 1
	goto ex
C5:
	nT = *(*int32)(unsafe.Add(a, uint32(g1)+20))
	aGm = *(*int32)(unsafe.Add(a, uint32(nT)+144))
	*(*int32)(unsafe.Add(a, uint32(nT)+144)) = g1
	*(*int32)(unsafe.Add(a, uint32(g1)+16)) = aGm
	aGn = *(*int32)(unsafe.Add(a, uint32(nT)+128))
	*(*int32)(unsafe.Add(a, uint32(nT)+128)) = aGn - 1
	goto ey
lL:
	aGB = *(*int32)(unsafe.Add(a, uint32(iV)+28))
	PM = aGB
	goto lM
lN:
	aGD = *(*int32)(unsafe.Add(a, uint32(nV)))
	PN = aGD
	goto lO
lP:
	aGG = *(*int32)(unsafe.Add(a, uint32(d)+248))
	aGH = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if aGH&4 != 0 {
		goto Dd
	}
	PP = 18
De:
	aGI = *(*int32)(unsafe.Add(a, uint32(nU)))
	aGJ = *(*int32)(unsafe.Add(a, uint32(d)+252))
	m.T0[aGJ].(func(*base.Module, int32, int32, int32, int32, int64))(m, aGG, PP, wq, aGI, zv)
	a = m.M
	goto lQ
Dd:
	PP = 23
	goto De
lC:
	Fn20309(m, nX)
	a = m.M
	aGN = m.ExcPending
	if aGN != 0 {
		goto a
	}
	goto lD
lE:
	nY = *(*int32)(unsafe.Add(a, uint32(cB)+36))
	aGS = int32(*(*uint8)(unsafe.Add(a, uint32(nY))))
	if aGS != 0 {
		goto eA
	}
	aGT = int32(*(*uint8)(unsafe.Add(a, uint32(nY)+1)))
	if aGT&8 == 0 {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = 0
	ws = nY
	wt = x
Df:
	Fn20079(m, ws)
	a = m.M
	aGX = m.ExcPending
	if aGX != 0 {
		goto a
	}
	zw = *(*int64)(unsafe.Add(a, uint32(ws)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = zw
	if zw == 9223372036854775807 {
		goto Dg
	}
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = zw + 1
	wu = wt
eB:
	PR = wu
	iW = 0
	goto lF
Dh:
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = 1
	wu = nZ
	goto eB
eA:
	nZ = Fn20345(m, nY, c+664)
	a = m.M
	aGU = m.ExcPending
	if aGU != 0 {
		goto a
	}
	if nZ != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = nZ
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	aGV = *(*int32)(unsafe.Add(a, uint32(c)+664))
	if aGV != 0 {
		goto Dh
	}
	aGW = *(*int32)(unsafe.Add(a, uint32(cB)+36))
	ws = aGW
	wt = nZ
	goto Df
Dg:
	aGY = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+5)))
	aGZ = aGY | 2
	*(*uint8)(unsafe.Add(a, uint32(cB)+5)) = uint8(aGZ)
	wu = wt
	goto eB
lG:
	PT = *(*int32)(unsafe.Add(a, uint32(e)+208))
	if PT != 0 {
		goto Di
	}
	PV = j
Dj:
	cC = PV + PS*40
	Yz = 0
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(cC)+16)))
	if dc&36 != 0 {
		goto Dk
	}
	if dc&8 != 0 {
		goto Dl
	}
	if dc&18 == 0 {
		fP = Yz
		fm = dc
		goto N
	}
	aG1 = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	if aG1 == 0 {
		fP = Yz
		fm = dc
		goto N
	}
	aVM = Fn19935(m, cC)
	a = m.M
	aG2 = int32(*(*uint16)(unsafe.Add(a, uint32(cC)+16)))
	fP = aVM
	fm = aG2
N:
	*(*int64)(unsafe.Add(a, uint32(cC))) = fP
	aG3 = fm&62016 | 4
	*(*uint16)(unsafe.Add(a, uint32(cC)+16)) = uint16(aG3)
	ww = 13
	zx = *(*int64)(unsafe.Add(a, uint32(cC)))
	if zx == 9223372036854775807 {
		V = e
		W = b
		X = c
		Y = d
		Z = ww
		aa = iW
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	aG4 = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+5)))
	if aG4&2 != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = ww
		aa = iW
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	YA = *(*int64)(unsafe.Add(a, uint32(c)+560))
	if YA <= zx {
		goto Dm
	}
	YC = YA
Dn:
	*(*int64)(unsafe.Add(a, uint32(cC))) = YC
	PW = ww
	goto lH
Di:
	wv = PT
Do:
	PU = *(*int32)(unsafe.Add(a, uint32(wv)+4))
	if PU != 0 {
		wv = PU
		goto Do
	}
	aG0 = *(*int32)(unsafe.Add(a, uint32(wv)+12))
	PV = aG0
	goto Dj
Dk:
	aVL = *(*int64)(unsafe.Add(a, uint32(cC)))
	fP = aVL
	fm = dc
	goto N
Dl:
	z5 = *(*float64)(unsafe.Add(a, uint32(cC)))
	if base.F64_lt(z5, float64(-9.223372036854775e+18)) != 0 {
		goto Dp
	}
	if base.F64_gt(z5, float64(9.223372036854775e+18)) != 0 {
		goto Dq
	}
	fP = base.I64_trunc_sat_f64_s(z5)
	fm = dc
	goto N
Dp:
	fP = int64(-9223372036854775807 - 1)
	fm = dc
	goto N
Dq:
	fP = 9223372036854775807
	fm = dc
	goto N
Dm:
	YB = zx + 1
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = YB
	YC = YB
	goto Dn
cv:
	if n0 != 0 {
		goto Dr
	}
	P1 = 13
Ds:
	V = e
	W = b
	X = c
	Y = d
	Z = P1
	aa = P0
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
lI:
	aVN = *(*int64)(unsafe.Add(a, uint32(c)+560))
	YD = aVN
	PY = iW
	goto lK
Dr:
	P1 = n0
	goto Ds
lA:
	Fn20309(m, n1)
	a = m.M
	aHc = m.ExcPending
	if aHc != 0 {
		goto a
	}
	goto lB
lz:
	aHo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aHo != 0 {
		goto Dt
	}
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 102153
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 8646157
	P7 = 11
	Fn19918(m, P7, 9006668, c+192)
	a = m.M
	aHp = m.ExcPending
	if aHp != 0 {
		goto a
	}
	V = e
	W = b
	X = c
	Y = d
	Z = P7
	aa = iX
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
Dt:
	ai = e
	aj = b
	ak = c
	al = d
	am = iZ
	an = iZ
	ao = j
	ah = f
	ap = l
	aq = w
	ar = n
	aB = i
	as = h
	at = v
	au = o
	aC = g
	av = p
	aw = q
	ax = r
	ay = s
	az = t
	aA = u
	goto d
lq:
	aHy = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+582)) = uint8(aHy)
	aHz = *(*int32)(unsafe.Add(a, uint32(ce)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = aHz
	aHA = *(*int32)(unsafe.Add(a, uint32(ce)+36))
	aHB = Fn20333(m, aHA, c+560, ce+28)
	a = m.M
	aHC = m.ExcPending
	if aHC != 0 {
		goto a
	}
	d6 = aHB
	goto ai
lr:
	aHE = Fn20051(m, wz)
	a = m.M
	aHF = m.ExcPending
	if aHF != 0 {
		goto a
	}
	if aHE != 0 {
		aF = e
		aG = b
		aH = c
		aD = d
		aI = k
		aJ = f
		aL = i
		aK = h
		aM = g
		goto e
	}
	goto ls
lt:
	aHG = Fn19943(m, P9, YF)
	a = m.M
	aHH = m.ExcPending
	if aHH != 0 {
		goto a
	}
	a4 = aHG
	goto lu
cr:
	aHX = *(*int32)(unsafe.Add(a, uint32(d)+528))
	if aHX != 0 {
		goto Du
	}
	aHZ = *(*int32)(unsafe.Add(a, _consts[39]))
	if aHZ != 0 {
		goto Dv
	}
Dw:
	aH7 = *(*int32)(unsafe.Add(a, _consts[60]))
	m.T0[aH7].(func(*base.Module, int32))(m, a4)
	a = m.M
	aH8 = m.ExcPending
	if aH8 != 0 {
		goto a
	}
	d6 = n3
	goto ai
lv:
	aHU = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(a4))) = aHU
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = a4
	d6 = n3
	goto ai
Du:
	Fn19923(m, d, a4)
	a = m.M
	aHY = m.ExcPending
	if aHY != 0 {
		goto a
	}
	d6 = n3
	goto ai
Dv:
	aH0 = *(*int32)(unsafe.Add(a, _consts[52]))
	aH1 = m.T0[aH0].(func(*base.Module, int32) int32)(m, a4)
	a = m.M
	aH2 = m.ExcPending
	if aH2 != 0 {
		goto a
	}
	aH3 = 25704416
	aH4 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = aH4 - aH1
	aH5 = 25704452
	aH6 = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = aH6 - 1
	goto Dw
lx:
	aIb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint16)(unsafe.Add(a, uint32(ce)+6)) = uint16(aIb)
	goto aj
aQ:
	ai = e
	aj = b
	ak = c
	al = d
	am = d6
	an = 0
	ao = j
	ah = f
	ap = l
	aq = w
	ar = n
	aB = i
	as = h
	at = v
	au = o
	aC = g
	av = p
	aw = q
	ax = r
	ay = s
	az = t
	aA = u
	goto d
lw:
	if wB == 0 {
		goto aQ
	}
	goto aj
ly:
	Qc = int32(*(*uint16)(unsafe.Add(a, uint32(c)+580)))
	if Qc == 0 {
		goto aj
	}
	aH9 = *(*int32)(unsafe.Add(a, uint32(c)+564))
	wC = aH9 + 16
	Qd = Qc
Dx:
	aIa = int32(*(*uint8)(unsafe.Add(a, uint32(wC))))
	if aIa&1 != 0 {
		goto aQ
	}
	Qe = Qd - 1
	if Qe != 0 {
		wC = wC + 40
		Qd = Qe
		goto Dx
	}
	goto aj
lp:
	*(*uint16)(unsafe.Add(a, uint32(wD)+6)) = uint16(Qg)
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
ld:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = 93163
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 8646157
	Qm = 11
	Fn19918(m, Qm, 9006668, c+176)
	a = m.M
	aIr = m.ExcPending
	if aIr != 0 {
		goto a
	}
	V = e
	W = b
	X = c
	Y = d
	Z = Qm
	aa = k
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
le:
	Qn = wF
	goto lf
lg:
	Qp = Qn
	goto lh
li:
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = i1
	aIu = 16400
	*(*uint16)(unsafe.Add(a, uint32(c)+576)) = uint16(aIu)
	Qq = i1
	Qr = wE
	n5 = Qk
	goto lj
lk:
	Fn20049(m, c+560)
	a = m.M
	aIA = m.ExcPending
	if aIA != 0 {
		goto a
	}
	goto ll
lm:
	aIB = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if aIB != 0 {
		goto Dy
	}
	Qt = Qj
Dz:
	wH = n5
	wI = Qt
	goto cq
Dy:
	Qt = b
	goto Dz
ln:
	wH = n5
	wI = b
	goto cq
lo:
	y = e
	z = b
	A = c
	B = d
	C = n5
	D = 0
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
au:
	ai = e
	aj = b
	ak = c
	al = d
	am = od
	an = 0
	ao = j
	ah = f
	ap = l
	aq = w
	ar = n
	aB = i
	as = h
	at = v
	au = o
	aC = g
	av = p
	aw = q
	ax = r
	ay = s
	az = t
	aA = u
	goto d
cp:
	aJn = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if aJn == 0 {
		fr = Q0
		fs = w9
		goto F
	}
	od = w9
	goto au
k3:
	aIH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aW = j + aIH*40
	wJ = int32(*(*uint16)(unsafe.Add(a, uint32(aW)+16)))
	if wJ&46 == 2 {
		goto DA
	}
	de = wJ
DB:
	d7 = de & 65535
	if de&36 != 0 {
		goto DC
	}
	if d7&8 != 0 {
		goto DD
	}
	YN = 0
	if d7&18 == 0 {
		fp = de
		d8 = d7
		cl = YN
		goto O
	}
	aIT = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	if aIT == 0 {
		fp = de
		d8 = d7
		cl = YN
		goto O
	}
	aIU = m.G0
	QP = 16
	i4 = aIU - QP
	m.G0 = i4
	*(*int64)(unsafe.Add(a, uint32(i4)+8)) = 0
	aIV = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	aIW = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	aIX = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+18)))
	aIY = Fn20109(m, aIV, i4+8, aIW, aIX)
	a = m.M
	aVY = *(*int64)(unsafe.Add(a, uint32(i4)+8))
	m.G0 = i4 + QP
	QQ = int32(*(*uint16)(unsafe.Add(a, uint32(aW)+16)))
	fp = QQ
	d8 = QQ
	cl = aVY
O:
	*(*uint16)(unsafe.Add(a, uint32(aW)+16)) = uint16(wJ)
	if d8&36 != 0 {
		w6 = a1
		goto eC
	}
	if d8&8 == 0 {
		goto DE
	}
	fU = *(*float64)(unsafe.Add(a, uint32(aW)))
	if base.F64_ne(fU, fU) != 0 {
		goto bD
	}
	if base.F64_lt(fU, float64(-9.223372036854776e+18)) != 0 {
		goto bD
	}
	if base.F64_ge(fU, float64(9.223372036854776e+18)) != 0 {
		goto bE
	}
	YO = base.I64_trunc_sat_f64_s(fU)
	if cl < YO {
		goto bE
	}
	if YO < cl {
		goto bD
	}
	ZH = base.F64_convert_i64_s(cl)
	if base.F64_gt(fU, ZH) != 0 {
		goto bE
	}
	QR = 0
	if base.F64_lt(fU, ZH) == QR {
		QT = QR
		goto eD
	}
bD:
	QS = 1
	w6 = a1 + a1&QS - QS
eC:
	QU = 0
	aI2 = *(*int32)(unsafe.Add(a, uint32(cf)+36))
	w7 = Fn20349(m, aI2, cl, QU, c+552)
	a = m.M
	aI3 = m.ExcPending
	if aI3 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(cf)+56)) = cl
	if w7 == 0 {
		i6 = w6
		d9 = QU
		fq = w7
		goto co
	}
	V = e
	W = b
	X = c
	Y = d
	Z = w7
	aa = k
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
DA:
	Qw = Fn20108(m, aW, c+664)
	a = m.M
	aII = m.ExcPending
	if aII != 0 {
		goto a
	}
	if 0 < Qw {
		goto DF
	}
DG:
	aIS = int32(*(*uint16)(unsafe.Add(a, uint32(aW)+16)))
	de = aIS
	goto DB
DF:
	hn = *(*float64)(unsafe.Add(a, uint32(c)+664))
	if Qw&2 != 0 {
		goto eE
	}
	if base.F64_lt(hn, float64(-9.223372036854775e+18)) != 0 {
		jU = int64(-9223372036854775807 - 1)
		goto eF
	}
	if base.F64_gt(hn, float64(9.223372036854775e+18)) != 0 {
		jU = 9223372036854775807
		goto eF
	}
	jU = base.I64_trunc_sat_f64_s(hn)
eF:
	if base.F64_ne(hn, float64(0)) != 0 {
		goto DH
	}
DI:
	*(*int64)(unsafe.Add(a, uint32(aW))) = jU
	w3 = 4
eG:
	aIQ = int32(*(*uint16)(unsafe.Add(a, uint32(aW)+16)))
	aIR = w3 | aIQ&65533
	*(*uint16)(unsafe.Add(a, uint32(aW)+16)) = uint16(aIR)
	goto DG
eE:
	*(*float64)(unsafe.Add(a, uint32(aW))) = hn
	w3 = 8
	goto eG
eH:
	n6 = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	Qx = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	wK = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+18)))
	Qy = 0
	YG = 0
	wL = 1
	if wK == wL {
		goto DJ
	}
	wM = 3 - wK
	Qz = Qx & -2
	if Qz <= wM {
		wO = wM
		wP = Qy
		goto eI
	}
	n7 = wM
DK:
	QA = int32(*(*uint8)(unsafe.Add(a, uint32(n6+n7))))
	QB = base.B2i32(QA != 0)
	if QA != 0 {
		wO = n7
		wP = QB
		goto eI
	}
	wN = n7 + 2
	if wN < Qz {
		n7 = wN
		goto DK
	}
	wO = wN
	wP = QB
eI:
	QC = 1
	QD = wO ^ QC
	cD = 2
	wQ = wP
	n8 = n6 + wK&QC
DL:
	fn = n6 + QD
	if uint32(fn) <= uint32(n8) {
		g5 = n8
		fo = wL
		goto eJ
	}
	g4 = n8
DM:
	QE = int32(*(*uint8)(unsafe.Add(a, uint32(g4))))
	aIJ = int32(*(*uint8)(unsafe.Add(a, uint32(QE)+uint32(_consts[57]))))
	if aIJ&1 != 0 {
		goto DN
	}
	switch QE - 43 {
	case 0:
		goto DO
	default:
		wS = g4
	case 2:
		goto DP
	}
eK:
	g5 = wS
	fo = wL
eJ:
	if uint32(fn) <= uint32(g5) {
		dd = g5
		goto eL
	}
	n9 = g5
DQ:
	aIK = int32(*(*uint8)(unsafe.Add(a, uint32(n9))))
	if aIK != 48 {
		dd = n9
		goto eL
	}
	wT = n9 + cD
	if uint32(wT) < uint32(fn) {
		n9 = wT
		goto DQ
	}
	dd = wT
eL:
	if uint32(fn) <= uint32(dd) {
		goto DR
	}
	oa = 0
	zA = YG
DS:
	aIL = int32(*(*int8)(unsafe.Add(a, uint32(oa+dd))))
	QF = aIL - 48
	if 9 < uint32(QF) {
		wV = oa
		zB = zA
		wW = wQ
		goto DT
	}
	YH = base.I64_extend_i32_u(QF) + zA*10
	wU = oa + cD
	if uint32(dd+wU) < uint32(fn) {
		oa = wU
		zA = YH
		goto DS
	}
	wV = wU
	zB = YH
	wW = 1
DT:
	if 0 <= zB {
		QG = wW
		QH = wV
		zC = zB
		goto eM
	}
	if fo != 0 {
		goto DU
	}
	YI = int64(-9223372036854775807 - 1)
DV:
	QI = wW
	i3 = wV
	YK = YI
DW:
	*(*int64)(unsafe.Add(a, uint32(aW))) = YK
	if i3 != 0 {
		goto eN
	}
	if g5 != dd {
		goto eN
	}
	g6 = -1
bF:
	QL = cD * 19
	if uint32(i3) < uint32(QL) {
		w2 = g6
		goto eO
	}
	if uint32(QL) < uint32(i3) {
		goto DX
	}
	ob = 0
	wY = dd
DY:
	wZ = int32(*(*uint8)(unsafe.Add(a, uint32(wY))))
	w0 = int32(*(*uint8)(unsafe.Add(a, uint32(ob)+uint32(_consts[63]))))
	aIO = base.B2i32(wZ != w0)
	if aIO == 0 {
		goto DZ
	}
D0:
	if wZ != w0 {
		goto D1
	}
	aIP = int32(*(*int8)(unsafe.Add(a, uint32(dd+cD*18))))
	w1 = aIP - 56
D2:
	if w1 < 0 {
		w2 = g6
		goto eO
	}
	if fo != 0 {
		goto D3
	}
	YL = int64(-9223372036854775807 - 1)
D4:
	*(*int64)(unsafe.Add(a, uint32(aW))) = YL
	if fo != 0 {
		goto D5
	}
	QM = g6
D6:
	if w1 != 0 {
		goto D7
	}
	QN = QM
D8:
	w2 = QN
eO:
	QO = w2
D9:
	if QO != 0 {
		goto eE
	}
	w3 = 4
	goto eG
DH:
	if uint64(jU-2251799813685248) < 18442240474082181120 {
		goto eH
	}
	if base.I64_reinterpret_f64(hn) != base.I64_reinterpret_f64(base.F64_convert_i64_s(jU)) {
		goto eH
	}
	goto DI
DJ:
	QD = Qx
	cD = 1
	wQ = Qy
	n8 = n6
	goto DL
DN:
	wR = g4 + cD
	if uint32(wR) < uint32(fn) {
		g4 = wR
		goto DM
	}
	wS = wR
	goto eK
DO:
	wS = g4 + cD
	goto eK
DP:
	g5 = g4 + cD
	fo = 0
	goto eJ
eM:
	if fo != 0 {
		goto Ea
	}
	YJ = 0 - zC
Eb:
	QI = QG
	i3 = QH
	YK = YJ
	goto DW
DR:
	QG = 1
	QH = 0
	zC = YG
	goto eM
DU:
	YI = 9223372036854775807
	goto DV
Ea:
	YJ = zC
	goto Eb
eN:
	if QI != 0 {
		g6 = wQ
		goto bF
	}
	wX = i3 + dd
Ec:
	QJ = 1
	aIM = int32(*(*uint8)(unsafe.Add(a, uint32(wX))))
	aIN = int32(*(*uint8)(unsafe.Add(a, uint32(aIM)+uint32(_consts[57]))))
	if aIN&QJ == 0 {
		g6 = QJ
		goto bF
	}
	QK = wX + cD
	if uint32(QK) < uint32(fn) {
		wX = QK
		goto Ec
	}
	g6 = 0
	goto bF
DX:
	if fo != 0 {
		goto Ed
	}
	YM = int64(-9223372036854775807 - 1)
Ee:
	*(*int64)(unsafe.Add(a, uint32(aW))) = YM
	QO = 2
	goto D9
DZ:
	if uint32(ob) < 17 {
		ob = ob + 1
		wY = wY + cD
		goto DY
	}
	goto D0
D1:
	w1 = (base.I32_extend8_s(wZ) - base.I32_extend8_s(w0)) * 10
	goto D2
D3:
	YL = 9223372036854775807
	goto D4
D5:
	QM = 3
	goto D6
D7:
	QN = 2
	goto D8
Ed:
	YM = 9223372036854775807
	goto Ee
DC:
	aVX = *(*int64)(unsafe.Add(a, uint32(aW)))
	fp = de
	d8 = d7
	cl = aVX
	goto O
DD:
	z6 = *(*float64)(unsafe.Add(a, uint32(aW)))
	if base.F64_lt(z6, float64(-9.223372036854775e+18)) != 0 {
		goto Ef
	}
	if base.F64_gt(z6, float64(9.223372036854775e+18)) != 0 {
		goto Eg
	}
	fp = de
	d8 = d7
	cl = base.I64_trunc_sat_f64_s(z6)
	goto O
Ef:
	fp = de
	d8 = d7
	cl = int64(-9223372036854775807 - 1)
	goto O
Eg:
	fp = de
	d8 = d7
	cl = 9223372036854775807
	goto O
DE:
	if (fp^1)&base.B2i32(uint32(a1) < 23) == 0 {
		ai = e
		aj = b
		ak = c
		al = d
		am = x
		an = k
		ao = j
		ah = f
		ap = l
		aq = w
		ar = n
		aB = i
		as = h
		at = v
		au = o
		aC = g
		av = p
		aw = q
		ax = r
		ay = s
		az = t
		aA = u
		goto d
	}
	w4 = *(*int32)(unsafe.Add(a, uint32(cf)+36))
	aIZ = int32(*(*uint8)(unsafe.Add(a, uint32(w4))))
	if aIZ == 0 {
		goto Eh
	}
Ei:
	w5 = Fn20345(m, w4, c+552)
	a = m.M
	aI1 = m.ExcPending
	if aI1 != 0 {
		goto a
	}
	if w5 != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = w5
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	Q0 = 0
	w9 = w5
	goto cp
Eh:
	aI0 = int32(*(*uint8)(unsafe.Add(a, uint32(w4)+1)))
	if aI0&8 != 0 {
		Q2 = b
		Q3 = x
		goto lb
	}
	goto Ei
eD:
	w6 = a1 + QT
	goto eC
bE:
	QT = a1 & 1
	goto eD
k4:
	QV = w8
	goto k5
k6:
	if 0 <= oc {
		goto Ej
	}
Ek:
	aJb = *(*int32)(unsafe.Add(a, uint32(cf)+36))
	i7 = Fn20077(m, aJb)
	a = m.M
	aJc = m.ExcPending
	if aJc != 0 {
		goto a
	}
	if i7 == 0 {
		fr = d9
		fs = i7
		goto F
	}
	if i7 == 101 {
		od = i7
		goto au
	}
	V = e
	W = b
	X = c
	Y = d
	Z = i7
	aa = k
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
Ej:
	if i6 != 24 {
		fr = d9
		fs = fq
		goto F
	}
	if oc != 0 {
		fr = d9
		fs = fq
		goto F
	}
	goto Ek
eP:
	aJl = *(*int32)(unsafe.Add(a, uint32(cf)+36))
	aJm = int32(*(*uint8)(unsafe.Add(a, uint32(aJl))))
	if aJm != 0 {
		od = fq
		goto au
	}
	fr = d9
	fs = fq
	goto F
k7:
	if i6 != 21 {
		goto eP
	}
	if oc != 0 {
		goto eP
	}
	goto k8
aP:
	i8 = Fn20337(m, ea)
	a = m.M
	aJk = m.ExcPending
	if aJk != 0 {
		goto a
	}
	if i8 == 0 {
		fr = d9
		fs = i8
		goto F
	}
	if i8 != 101 {
		V = e
		W = b
		X = c
		Y = d
		Z = i8
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	od = i8
	goto au
k9:
	Q1 = 20
	goto la
k1:
	Fn20292(m, e, Q6)
	a = m.M
	aJo = m.ExcPending
	if aJo != 0 {
		goto a
	}
	aJp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aJq = *(*int32)(unsafe.Add(a, uint32(e)+96))
	Q7 = aJq
	Q8 = aJp
	goto k2
kK:
	*(*int32)(unsafe.Add(a, uint32(ja)+36)) = 0
	V = e
	W = b
	X = c
	Y = d
	Z = 7
	aa = k
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
kL:
	base.MemoryFill(m, a0, int32(0), xa)
	goto kM
kN:
	aJD = *(*int32)(unsafe.Add(a, uint32(ja)+40))
	base.MemoryCopy(m, Re, aJD, Rg)
	goto kO
kP:
	*(*uint16)(unsafe.Add(a, uint32(a0)+166)) = uint16(Rc)
	goto kQ
kR:
	YS = -1024
	goto kS
kT:
	YU = 536870912
	goto kU
kV:
	Rj = xb
	goto kW
kX:
	Rl = 0
	goto kY
kZ:
	aJO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Rm != aJO {
		goto aO
	}
	goto k0
ky:
	Ro = j + Rn*40
	*(*int32)(unsafe.Add(a, uint32(Ro)+8)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(Ro)+12)) = 0
	goto kz
cm:
	aKD = 1
	*(*uint8)(unsafe.Add(a, uint32(Rx)+2)) = uint8(aKD)
	y = e
	z = b
	A = c
	B = d
	C = Ry
	D = 0
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
kA:
	Rw = 0
	*(*int32)(unsafe.Add(a, uint32(eb)+24)) = Rw
	*(*int64)(unsafe.Add(a, uint32(eb)+16)) = 0
	aKA = *(*int32)(unsafe.Add(a, uint32(eb)+8))
	aKB = *(*int32)(unsafe.Add(a, uint32(eb)+48))
	xi = Fn20330(m, aKA, aKB, Rw)
	a = m.M
	aKC = m.ExcPending
	if aKC != 0 {
		goto a
	}
	if xi != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = xi
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	Rx = eb
	Ry = xi
	goto cm
El:
	aJ7 = *(*int32)(unsafe.Add(a, uint32(jc)))
	Rr = *(*int32)(unsafe.Add(a, uint32(aJ7)+504))
	aJ8 = *(*int32)(unsafe.Add(a, uint32(jc)+4))
	xd = *(*int32)(unsafe.Add(a, uint32(aJ8)))
	aJ9 = *(*int32)(unsafe.Add(a, uint32(xd)+104))
	if Rr <= aJ9 {
		goto ck
	}
	aKa = int32(*(*uint8)(unsafe.Add(a, uint32(xd)+6)))
	if aKa == 0 {
		goto ck
	}
	aKb = Fn20007(m, xd, Rr)
	a = m.M
	aKc = m.ExcPending
	if aKc != 0 {
		goto a
	}
	xe = aKb
	goto kD
kB:
	aJ4 = int32(*(*uint8)(unsafe.Add(a, uint32(jc)+8)))
	if 1 < uint32(aJ4) {
		goto El
	}
	goto kC
kF:
	Rs = 0
	aKd = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	aKe = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	Rt = Fn20329(m, aKd, bf+48, aKe|2)
	a = m.M
	aKf = m.ExcPending
	if aKf != 0 {
		goto a
	}
	if Rt != 0 {
		xg = Rs
		xh = Rt
		goto cl
	}
	aKg = *(*int32)(unsafe.Add(a, uint32(bf)+36))
	aKh = *(*int32)(unsafe.Add(a, uint32(bf)+48))
	of = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	aKi = int32(*(*uint8)(unsafe.Add(a, uint32(of)+9)))
	if aKi != 0 {
		goto Em
	}
En:
	aKl = Fn20350(m, of, aKh, 4, xf, aKg)
	a = m.M
	aKm = m.ExcPending
	if aKm != 0 {
		goto a
	}
	xg = Rs
	xh = aKl
	goto cl
Em:
	aKj = *(*int32)(unsafe.Add(a, uint32(of)+4))
	aKk = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(aKj)+4)) = aKk
	goto En
kG:
	aKp = *(*int32)(unsafe.Add(a, uint32(og)+4))
	aKq = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(aKp)+4)) = aKq
	goto kH
kI:
	Rv = 4
	goto kJ
ks:
	aKU = *(*int32)(unsafe.Add(a, uint32(jd)+4))
	ft = aKU
	goto kt
ku:
	if xj != 0 {
		aKX = *(*int32)(unsafe.Add(a, uint32(ft)+48))
		xk = base.B2i32(aKX != 0)
		goto kv
	}
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 77946
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 8646157
	RF = 11
	Fn19918(m, RF, 9006668, c+160)
	a = m.M
	aKW = m.ExcPending
	if aKW != 0 {
		goto a
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = RF
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
kw:
	je = xl
	RH = RG
Eo:
	aKZ = *(*int32)(unsafe.Add(a, uint32(je)+64))
	if xk == aKZ {
		goto Ep
	}
	xn = RH
Eq:
	RI = *(*int32)(unsafe.Add(a, uint32(je)+24))
	if RI != 0 {
		je = RI
		RH = xn
		goto Eo
	}
	RJ = xn | 1
	goto kx
Ep:
	aK0 = int32(*(*uint8)(unsafe.Add(a, uint32(je)+1)))
	xm = 32
	aK1 = aK0 | xm
	*(*uint8)(unsafe.Add(a, uint32(je)+1)) = uint8(aK1)
	*(*uint8)(unsafe.Add(a, uint32(bZ)+1)) = uint8(xm)
	xn = xm
	goto Eq
ki:
	V = e
	W = b
	X = c
	Y = d
	Z = 516
	aa = k
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
kj:
	ok = xo
	xp = 0
	goto ch
kk:
	*(*uint8)(unsafe.Add(a, uint32(e)+149)) = uint8(RP)
	goto kl
km:
	aVZ = *(*int64)(unsafe.Add(a, uint32(df)))
	fQ = aVZ
	fu = dg
	goto E
kn:
	z7 = *(*float64)(unsafe.Add(a, uint32(df)))
	if base.F64_lt(z7, float64(-9.223372036854775e+18)) != 0 {
		goto Er
	}
	if base.F64_gt(z7, float64(9.223372036854775e+18)) != 0 {
		goto Es
	}
	fQ = base.I64_trunc_sat_f64_s(z7)
	fu = dg
	goto E
Er:
	fQ = int64(-9223372036854775807 - 1)
	fu = dg
	goto E
Es:
	fQ = 9223372036854775807
	fu = dg
	goto E
kp:
	aLm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	xq = aLm
	ol = RN
	goto ci
ko:
	RR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aLl = int32(*(*uint16)(unsafe.Add(a, uint32(RR)+8)))
	xq = aLl
	ol = RR
	goto ci
kq:
	aLu = *(*int32)(unsafe.Add(a, uint32(oj)+4))
	aLv = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(aLu)+4)) = aLv
	goto kr
kh:
	V = e
	W = b
	X = c
	Y = d
	Z = om
	aa = om
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
ke:
	aLV = *(*int32)(unsafe.Add(a, uint32(xr)+12))
	aLW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(aLV)+76)) = uint8(aLW)
	goto cf
kd:
	aLJ = *(*int32)(unsafe.Add(a, uint32(xr)+12))
	aLK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aLL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	*(*int32)(unsafe.Add(a, uint32(aLJ))) = aLK - aLL
	aLM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aLM | 1
	aLN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aLO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aLP = *(*int32)(unsafe.Add(a, uint32(aLN+aLO<<4)+12))
	RT = *(*int32)(unsafe.Add(a, uint32(aLP)+16))
	if RT != 0 {
		goto Et
	}
Eu:
	goto cf
Et:
	xt = RT
Ev:
	RU = *(*int32)(unsafe.Add(a, uint32(xt)+8))
	aLQ = int32(*(*uint8)(unsafe.Add(a, uint32(RU)+43)))
	if aLQ != 0 {
		goto eQ
	}
	RV = *(*int32)(unsafe.Add(a, uint32(RU)+48))
	if RV == 0 {
		goto eQ
	}
	g7 = RV
Ew:
	aLR = *(*int32)(unsafe.Add(a, uint32(g7)+28))
	Fn20356(m, d, aLR)
	a = m.M
	aLS = m.ExcPending
	if aLS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g7)+28)) = 0
	aLT = *(*int32)(unsafe.Add(a, uint32(g7)+32))
	Fn20356(m, d, aLT)
	a = m.M
	aLU = m.ExcPending
	if aLU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g7)+32)) = 0
	RW = *(*int32)(unsafe.Add(a, uint32(g7)+4))
	if RW != 0 {
		g7 = RW
		goto Ew
	}
eQ:
	RX = *(*int32)(unsafe.Add(a, uint32(xt)))
	if RX != 0 {
		xt = RX
		goto Ev
	}
	goto Eu
kf:
	RY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if RY != 0 {
		goto Ex
	}
Ey:
	aL0 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+152)))
	aL1 = aL0 & 65532
	*(*uint16)(unsafe.Add(a, uint32(e)+152)) = uint16(aL1)
	goto kg
Ex:
	on = RY
Ez:
	aLY = int32(*(*uint16)(unsafe.Add(a, uint32(on)+152)))
	aLZ = aLY&65532 | 1
	*(*uint16)(unsafe.Add(a, uint32(on)+152)) = uint16(aLZ)
	RZ = *(*int32)(unsafe.Add(a, uint32(on)+8))
	if RZ != 0 {
		on = RZ
		goto Ez
	}
	goto Ey
j9:
	aL5 = *(*int32)(unsafe.Add(a, uint32(xu)+20))
	aL6 = *(*int32)(unsafe.Add(a, uint32(xv)))
	aL7 = *(*int32)(unsafe.Add(a, uint32(aL6)+108))
	R2 = aL5 + aL7
	goto ka
kb:
	Fn20309(m, oo)
	a = m.M
	aMd = m.ExcPending
	if aMd != 0 {
		goto a
	}
	goto kc
ce:
	aMf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aMg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R4 = aMf + aMg<<4
	ed = *(*int32)(unsafe.Add(a, uint32(R4)+4))
	if ed != 0 {
		goto EA
	}
	xD = k
EB:
	if xD != 0 {
		os = xD
		goto eR
	}
bG:
	aME = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if aME == 0 {
		goto eS
	}
	Si = *(*int32)(unsafe.Add(a, uint32(c)+560))
	aMF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Si == aMF {
		goto EC
	}
ED:
	aMJ = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn19945(m, d, aMJ)
	a = m.M
	aMK = m.ExcPending
	if aMK != 0 {
		goto a
	}
	aML = Fn20075(m, d, 8933896)
	a = m.M
	aMM = m.ExcPending
	if aMM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aML
	aMN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	xE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aMO = *(*int32)(unsafe.Add(a, uint32(aMN+xE<<4)+12))
	aMP = *(*int32)(unsafe.Add(a, uint32(aMO)))
	if Si != aMP {
		goto EE
	}
EF:
	aM0 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+152)))
	aM1 = aM0&65516 | 1
	*(*uint16)(unsafe.Add(a, uint32(e)+152)) = uint16(aM1)
	os = 17
eR:
	V = e
	W = b
	X = c
	Y = d
	Z = os
	aa = os
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
j7:
	xx = 11
	goto j8
eS:
	y = e
	z = b
	A = c
	B = d
	C = x
	D = 0
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
EA:
	xy = c + 560
	aMh = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+9)))
	if aMh != 0 {
		goto eT
	}
	R5 = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+8)))
	if R5 == 0 {
		goto eT
	}
	if op == 0 {
		goto eU
	}
	if R5 != 1 {
		goto eU
	}
eT:
	aMi = Fn20005(m, ed, op, xy)
	a = m.M
	aMj = m.ExcPending
	if aMj != 0 {
		goto a
	}
	g8 = aMi
EG:
	if g8 != 0 {
		goto EH
	}
	aMs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+152)))
	if aMs&32 == 0 {
		goto bG
	}
	aMt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aMt == 0 {
		goto bG
	}
	aMu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+85)))
	if aMu != 0 {
		goto EI
	}
EJ:
	R9 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if R9 == 0 {
		goto EK
	}
	Sc = R9
EL:
	Sd = Fn20302(m, d, 0, Sc-1)
	a = m.M
	aMy = m.ExcPending
	if aMy != 0 {
		goto a
	}
	if Sd == 0 {
		goto EM
	}
	Sh = Sd
EN:
	aV1 = *(*int64)(unsafe.Add(a, uint32(d)+512))
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = aV1
	aV2 = *(*int64)(unsafe.Add(a, uint32(d)+520))
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = aV2
	xD = Sh
	goto EB
eU:
	R6 = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	if xy != 0 {
		goto EO
	}
EP:
	oq = 0
	if op == oq {
		or = oq
		goto bH
	}
	aMm = *(*int32)(unsafe.Add(a, uint32(ed)))
	R8 = *(*int32)(unsafe.Add(a, uint32(aMm)+504))
	xA = *(*int32)(unsafe.Add(a, uint32(R6)))
	aMn = *(*int32)(unsafe.Add(a, uint32(xA)+104))
	if R8 <= aMn {
		or = oq
		goto bH
	}
	aMo = int32(*(*uint8)(unsafe.Add(a, uint32(xA)+6)))
	if aMo == 0 {
		or = oq
		goto bH
	}
	aMp = Fn20007(m, xA, R8)
	a = m.M
	aMq = m.ExcPending
	if aMq != 0 {
		goto a
	}
	or = aMp
bH:
	g8 = or
	goto EG
EO:
	aMk = *(*int32)(unsafe.Add(a, uint32(R6)+12))
	aMl = *(*int32)(unsafe.Add(a, uint32(aMk)+56))
	xz = *(*int32)(unsafe.Add(a, uint32(aMl)+40))
	R7 = 8
	*(*int32)(unsafe.Add(a, uint32(xy))) = int32(uint32((xz^base.I32_rotr(xz, int32(16)))&-16711936)>>(uint(R7)%32)) ^ base.I32_rotr(xz, R7)
	goto EP
EH:
	if g8&255 != 5 {
		os = g8
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = g8
	aMr = base.I32_div_s(b-f, int32(20))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aMr
	cG = x
	cH = g8
	goto i
EI:
	aMv = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if aMv < 2 {
		goto bG
	}
	goto EJ
EK:
	aMw = *(*int32)(unsafe.Add(a, uint32(d)+508))
	Sa = aMw + 1
	*(*int32)(unsafe.Add(a, uint32(d)+508)) = Sa
	aMx = *(*int32)(unsafe.Add(a, uint32(d)+504))
	Sb = aMx + Sa
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = Sb
	Sc = Sb
	goto EL
EM:
	Se = *(*int32)(unsafe.Add(a, uint32(e)+48))
	Sf = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	aMz = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(Sf)+4)) = aMz
	Sg = 0
	xB = *(*int32)(unsafe.Add(a, uint32(Sf)))
	aMA = *(*int32)(unsafe.Add(a, uint32(xB)+104))
	if Se <= aMA {
		xC = Sg
		goto eV
	}
	aMB = int32(*(*uint8)(unsafe.Add(a, uint32(xB)+6)))
	if aMB == 0 {
		xC = Sg
		goto eV
	}
	aMC = Fn20007(m, xB, Se)
	a = m.M
	aMD = m.ExcPending
	if aMD != 0 {
		goto a
	}
	xC = aMC
eV:
	Sh = xC
	goto EN
EC:
	aMG = *(*int32)(unsafe.Add(a, uint32(R4)+12))
	aMH = *(*int32)(unsafe.Add(a, uint32(aMG)+4))
	aMI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aMH == aMI {
		goto eS
	}
	goto ED
EE:
	if 0 <= xE {
		goto EQ
	}
ER:
	aMV = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if aMV != 0 {
		goto eW
	}
	Sn = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if Sn <= 0 {
		goto eW
	}
	So = 0
	xF = 12
	Sp = Sn
ES:
	aMW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Sq = *(*int32)(unsafe.Add(a, uint32(aMW+xF)))
	aMX = int32(*(*uint8)(unsafe.Add(a, uint32(Sq)+78)))
	if aMX&8 != 0 {
		goto ET
	}
	xG = Sp
EU:
	Sr = So + 1
	if Sr < xG {
		So = Sr
		xF = xF + 16
		Sp = xG
		goto ES
	}
eW:
	goto EF
EQ:
	Sj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Sk = *(*int32)(unsafe.Add(a, uint32(Sj+xE<<4)+12))
	aMQ = int32(*(*uint16)(unsafe.Add(a, uint32(Sk)+78)))
	Sl = 8
	aMR = aMQ | Sl
	*(*uint16)(unsafe.Add(a, uint32(Sk)+78)) = uint16(aMR)
	aMS = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aMS & -17
	Sm = *(*int32)(unsafe.Add(a, uint32(Sj)+28))
	aMT = int32(*(*uint16)(unsafe.Add(a, uint32(Sm)+78)))
	aMU = aMT | Sl
	*(*uint16)(unsafe.Add(a, uint32(Sm)+78)) = uint16(aMU)
	goto ER
ET:
	Fn20020(m, Sq)
	a = m.M
	aMY = m.ExcPending
	if aMY != 0 {
		goto a
	}
	aMZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	xG = aMZ
	goto EU
j1:
	if Ss != 0 {
		goto EV
	}
	if jf == 0 {
		goto eX
	}
	aM4 = *(*int32)(unsafe.Add(a, uint32(d)+196))
	if aM4 <= 0 {
		goto eX
	}
	Sy = 5
	Sz = 8510540
	goto j6
eY:
	*(*uint8)(unsafe.Add(a, uint32(d)+85)) = uint8(Su)
	aM7 = Fn20048(m, e)
	a = m.M
	aM8 = m.ExcPending
	if aM8 != 0 {
		goto a
	}
	if aM7 == 5 {
		goto EW
	}
	Fn20043(m, d)
	a = m.M
	aNb = m.ExcPending
	if aNb != 0 {
		goto a
	}
	aNc = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if aNc != 0 {
		goto EX
	}
	Sv = 101
EY:
	cG = x
	cH = Sv
	goto i
EV:
	Fn20042(m, d, 516)
	a = m.M
	aM3 = m.ExcPending
	if aM3 != 0 {
		goto a
	}
	Su = 1
	goto eY
eX:
	St = *(*int32)(unsafe.Add(a, uint32(e)))
	aV3 = *(*int64)(unsafe.Add(a, uint32(St)+512))
	aV4 = *(*int64)(unsafe.Add(a, uint32(St)+520))
	if aV3 == 0-aV4 {
		Su = jf
		goto eY
	}
	aM5 = Fn20294(m, e)
	a = m.M
	aM6 = m.ExcPending
	if aM6 != 0 {
		goto a
	}
	cG = x
	cH = aM5
	goto i
EW:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 5
	aM9 = 1 - jf
	*(*uint8)(unsafe.Add(a, uint32(d)+85)) = uint8(aM9)
	aNa = base.I32_div_s(b-f, int32(20))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aNa
	cG = x
	cH = 5
	goto i
EX:
	Sv = 1
	goto EY
j2:
	Sw = 8776777
	goto j3
j4:
	Sx = Sw
	goto j5
av:
	aOg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+151)))
	if aOg != 3 {
		goto EZ
	}
	cG = jh
	cH = 101
	goto i
jY:
	aNe = *(*int32)(unsafe.Add(a, uint32(d)+196))
	if 0 < aNe {
		goto E0
	}
	if jg != 0 {
		goto E1
	}
	xH = 0
E2:
	aNh = *(*int32)(unsafe.Add(a, uint32(d)+504))
	aNi = *(*int32)(unsafe.Add(a, uint32(d)+508))
	ot = Fn20302(m, d, 0, aNh+aNi)
	a = m.M
	aNj = m.ExcPending
	if aNj != 0 {
		goto a
	}
	if ot != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = ot
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	fv = Fn19943(m, d, base.I64_extend_i32_u(xH+33))
	a = m.M
	aNk = m.ExcPending
	if aNk != 0 {
		goto a
	}
	if fv == 0 {
		jh = ot
		goto av
	}
	SA = fv + 32
	*(*int32)(unsafe.Add(a, uint32(fv))) = SA
	SB = xH + 1
	if SB != 0 {
		goto E3
	}
E4:
	aNl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+85)))
	if aNl != 0 {
		goto E5
	}
	aNo = *(*int32)(unsafe.Add(a, uint32(d)+504))
	*(*int32)(unsafe.Add(a, uint32(d)+504)) = aNo + 1
E6:
	aNp = *(*int32)(unsafe.Add(a, uint32(d)+492))
	*(*int32)(unsafe.Add(a, uint32(fv)+24)) = aNp
	*(*int32)(unsafe.Add(a, uint32(d)+492)) = fv
	aV5 = *(*int64)(unsafe.Add(a, uint32(d)+512))
	*(*int64)(unsafe.Add(a, uint32(fv)+8)) = aV5
	aV6 = *(*int64)(unsafe.Add(a, uint32(d)+520))
	*(*int64)(unsafe.Add(a, uint32(fv)+16)) = aV6
	jh = ot
	goto av
E0:
	Fn19986(m, e, 8510435, 0)
	a = m.M
	aNf = m.ExcPending
	if aNf != 0 {
		goto a
	}
	V = e
	W = b
	X = c
	Y = d
	Z = 5
	aa = k
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
E1:
	aNg = Fn28022(m, jg)
	a = m.M
	xH = aNg & 1073741823
	goto E2
E3:
	base.MemoryCopy(m, SA, jg, SB)
	goto E4
E5:
	aNm = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+93)) = uint8(aNm)
	aNn = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+85)) = uint8(aNn)
	goto E6
eZ:
	SG = 0
	aNw = *(*int32)(unsafe.Add(a, uint32(cF)+24))
	if aNw != 0 {
		xN = SG
		goto bI
	}
	SH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+93)))
	SI = base.B2i32(SH != 0)
	if ee != 1 {
		xN = SI
		goto bI
	}
	if SH == 0 {
		xN = SI
		goto bI
	}
	SJ = *(*int32)(unsafe.Add(a, uint32(e)))
	aV7 = *(*int64)(unsafe.Add(a, uint32(SJ)+512))
	aV8 = *(*int64)(unsafe.Add(a, uint32(SJ)+520))
	if aV7 != 0-aV8 {
		goto E7
	}
	aNz = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+85)) = uint8(aNz)
	xL = 5
	aNA = Fn20048(m, e)
	a = m.M
	aNB = m.ExcPending
	if aNB != 0 {
		goto a
	}
	if aNA == 5 {
		goto E8
	}
	xM = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if xM == 0 {
		goto E9
	}
	aNE = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+85)) = uint8(aNE)
	V = e
	W = b
	X = c
	Y = d
	Z = xM
	aa = xL
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
jZ:
	cF = SC
	ou = 0
Fa:
	aNq = *(*int32)(unsafe.Add(a, uint32(cF)))
	xI = aNq
	xJ = jg
Fb:
	xK = int32(*(*uint8)(unsafe.Add(a, uint32(xI))))
	SD = int32(*(*uint8)(unsafe.Add(a, uint32(xJ))))
	if xK == SD {
		goto Fc
	}
	aNt = int32(*(*uint8)(unsafe.Add(a, uint32(xK)+uint32(_consts[23]))))
	aNu = int32(*(*uint8)(unsafe.Add(a, uint32(SD)+uint32(_consts[23]))))
	if aNt != aNu {
		goto Fd
	}
Fe:
	SE = 1
	xI = xI + SE
	xJ = xJ + SE
	goto Fb
Fd:
	SF = *(*int32)(unsafe.Add(a, uint32(cF)+24))
	if SF != 0 {
		cF = SF
		ou = ou + 1
		goto Fa
	}
	goto j0
Fc:
	if xK != 0 {
		goto Fe
	}
	if ee != 1 {
		goto eZ
	}
	aNr = *(*int32)(unsafe.Add(a, uint32(d)+196))
	if aNr <= 0 {
		goto eZ
	}
	Fn19986(m, e, 8510486, 0)
	a = m.M
	aNs = m.ExcPending
	if aNs != 0 {
		goto a
	}
	V = e
	W = b
	X = c
	Y = d
	Z = 5
	aa = k
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
e0:
	SY = *(*int32)(unsafe.Add(a, uint32(d)+492))
	if cF != SY {
		goto Ff
	}
Fg:
	if ee == 1 {
		goto Fh
	}
	aV9 = *(*int64)(unsafe.Add(a, uint32(cF)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+512)) = aV9
	aWa = *(*int64)(unsafe.Add(a, uint32(cF)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+520)) = aWa
Fi:
	if base.B2i32(ee != 2)&xX != 0 {
		jh = SV
		goto av
	}
Fj:
	xY = Fn20302(m, d, ee, SW)
	a = m.M
	aOf = m.ExcPending
	if aOf != 0 {
		goto a
	}
	if xY != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = xY
		aa = SX
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	jh = xY
	goto av
E9:
	aNS = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+93)) = uint8(aNS)
	SV = xM
	SW = ou
	SX = xL
	xX = 1
	goto e0
bI:
	aNF = *(*int32)(unsafe.Add(a, uint32(d)+504))
	SK = aNF + (ou ^ -1)
	SL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ee == 2 {
		goto Fk
	}
	SP = SL
	SQ = x
	xR = k
	xS = SG
Fl:
	if SP <= 0 {
		xV = SQ
		g9 = xR
		xW = xS
		goto e1
	}
	xT = 4
	SR = 0
Fm:
	aNK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aNL = *(*int32)(unsafe.Add(a, uint32(aNK+xT)))
	xU = Fn20301(m, aNL, ee, SK)
	a = m.M
	aNM = m.ExcPending
	if aNM != 0 {
		goto a
	}
	if xU != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = xU
		aa = xR
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	SS = SR + 1
	aNN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if SS < aNN {
		xT = xT + 16
		SR = SS
		goto Fm
	}
	xV = xU
	g9 = 0
	xW = xS
e1:
	if xW != 0 {
		goto Fn
	}
Fo:
	if g9 == 0 {
		SV = xV
		SW = SK
		SX = g9
		xX = xN
		goto e0
	}
	V = e
	W = b
	X = c
	Y = d
	Z = g9
	aa = g9
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
E7:
	aNx = Fn20294(m, e)
	a = m.M
	aNy = m.ExcPending
	if aNy != 0 {
		goto a
	}
	cG = x
	cH = aNx
	goto i
E8:
	aNC = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+85)) = uint8(aNC)
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 5
	aND = base.I32_div_s(b-f, int32(20))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aND
	cG = x
	cH = xL
	goto i
Fk:
	aNG = *(*int32)(unsafe.Add(a, uint32(d)+24))
	xO = aNG & 1
	if SL <= 0 {
		xV = x
		g9 = k
		xW = xO
		goto e1
	}
	xP = 4
	SM = 0
Fp:
	aNH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aNI = *(*int32)(unsafe.Add(a, uint32(aNH+xP)))
	xQ = Fn20040(m, aNI, 516, xO^1)
	a = m.M
	aNJ = m.ExcPending
	if aNJ != 0 {
		goto a
	}
	if xQ != 0 {
		V = e
		W = b
		X = c
		Y = d
		Z = xQ
		aa = k
		ab = f
		ad = i
		ac = h
		ae = g
		goto c
	}
	SN = SM + 1
	SO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if SN < SO {
		xP = xP + 16
		SM = SN
		goto Fp
	}
	SP = SO
	SQ = xQ
	xR = 0
	xS = xO
	goto Fl
Fn:
	ST = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ST != 0 {
		goto Fq
	}
Fr:
	Fn20011(m, d)
	a = m.M
	aNQ = m.ExcPending
	if aNQ != 0 {
		goto a
	}
	aNR = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aNR | 1
	goto Fo
Fq:
	ov = ST
Fs:
	aNO = int32(*(*uint16)(unsafe.Add(a, uint32(ov)+152)))
	aNP = aNO&65532 | 1
	*(*uint16)(unsafe.Add(a, uint32(ov)+152)) = uint16(aNP)
	SU = *(*int32)(unsafe.Add(a, uint32(ov)+8))
	if SU != 0 {
		ov = SU
		goto Fs
	}
	goto Fr
Ff:
	b0 = SY
Ft:
	aNT = *(*int32)(unsafe.Add(a, uint32(b0)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+492)) = aNT
	aNU = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(aNU) <= uint32(b0) {
		goto e2
	}
	aNV = *(*int32)(unsafe.Add(a, uint32(d)+348))
	if uint32(aNV) <= uint32(b0) {
		goto Fu
	}
	aNX = *(*int32)(unsafe.Add(a, uint32(d)+352))
	if uint32(b0) < uint32(aNX) {
		goto e2
	}
	aNY = *(*int32)(unsafe.Add(a, uint32(d)+336))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aNY
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = b0
bJ:
	aOb = *(*int32)(unsafe.Add(a, uint32(d)+504))
	*(*int32)(unsafe.Add(a, uint32(d)+504)) = aOb - 1
	SZ = *(*int32)(unsafe.Add(a, uint32(d)+492))
	if SZ != cF {
		b0 = SZ
		goto Ft
	}
	goto Fg
e2:
	aNZ = *(*int32)(unsafe.Add(a, uint32(d)+528))
	if aNZ != 0 {
		goto Fv
	}
	aN1 = *(*int32)(unsafe.Add(a, _consts[39]))
	if aN1 != 0 {
		goto Fw
	}
Fx:
	aN9 = *(*int32)(unsafe.Add(a, _consts[60]))
	m.T0[aN9].(func(*base.Module, int32))(m, b0)
	a = m.M
	aOa = m.ExcPending
	if aOa != 0 {
		goto a
	}
	goto bJ
Fu:
	aNW = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aNW
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = b0
	goto bJ
Fv:
	Fn19923(m, d, b0)
	a = m.M
	aN0 = m.ExcPending
	if aN0 != 0 {
		goto a
	}
	goto bJ
Fw:
	aN2 = *(*int32)(unsafe.Add(a, _consts[52]))
	aN3 = m.T0[aN2].(func(*base.Module, int32) int32)(m, b0)
	a = m.M
	aN4 = m.ExcPending
	if aN4 != 0 {
		goto a
	}
	aN5 = 25704416
	aN6 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = aN6 - aN3
	aN7 = 25704452
	aN8 = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = aN8 - 1
	goto Fx
Fh:
	aOc = *(*int32)(unsafe.Add(a, uint32(cF)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+492)) = aOc
	Fn19945(m, d, cF)
	a = m.M
	aOd = m.ExcPending
	if aOd != 0 {
		goto a
	}
	if xX != 0 {
		goto Fi
	}
	aOe = *(*int32)(unsafe.Add(a, uint32(d)+504))
	*(*int32)(unsafe.Add(a, uint32(d)+504)) = aOe - 1
	goto Fj
EZ:
	y = e
	z = b
	A = c
	B = d
	C = jh
	D = 0
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
jR:
	S0 = 0
	aOl = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if aOl != 0 {
		goto Fy
	}
	S1 = *(*int32)(unsafe.Add(a, uint32(ba)+116))
	aOm = int32(*(*uint8)(unsafe.Add(a, uint32(S1)+8)))
	if aOm == 0 {
		goto Fz
	}
	zD = int64(*(*uint16)(unsafe.Add(a, uint32(S1)+24)))
	ji = int32(*(*int8)(unsafe.Add(a, uint32(ba)+68)))
	if ji <= 0 {
		zF = zD
		goto e3
	}
	if 4 <= uint32(ji) {
		goto FA
	}
	YY = zD
	S4 = S0
FB:
	x0 = S4<<2 + ba + 120
	YZ = YY
	S5 = ji & 3
FC:
	aOr = *(*int32)(unsafe.Add(a, uint32(x0)))
	aWf = int64(*(*uint16)(unsafe.Add(a, uint32(aOr)+24)))
	Y0 = (aWf + 1) * YZ
	S6 = S5 - 1
	if S6 != 0 {
		x0 = x0 + 4
		YZ = Y0
		S5 = S6
		goto FC
	}
	zF = Y0
e3:
	zG = zF
e4:
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = zG
	Tn = x
	To = k
	goto jV
Fy:
	zG = 0
	goto e4
Fz:
	zG = -1
	goto e4
FA:
	ha = ba + 132
	YX = zD
	S2 = S0
FD:
	aOn = *(*int32)(unsafe.Add(a, uint32(ha)))
	aWb = int64(*(*uint16)(unsafe.Add(a, uint32(aOn)+24)))
	po = 1
	S3 = 4
	aOo = *(*int32)(unsafe.Add(a, uint32(ha-S3)))
	aWc = int64(*(*uint16)(unsafe.Add(a, uint32(aOo)+24)))
	aOp = *(*int32)(unsafe.Add(a, uint32(ha-8)))
	aWd = int64(*(*uint16)(unsafe.Add(a, uint32(aOp)+24)))
	aOq = *(*int32)(unsafe.Add(a, uint32(ha-12)))
	aWe = int64(*(*uint16)(unsafe.Add(a, uint32(aOq)+24)))
	zE = (aWb + po) * ((aWc + po) * ((aWd + po) * ((aWe + po) * YX)))
	xZ = S2 + S3
	if ji&124 != xZ {
		ha = ha + 16
		YX = zE
		S2 = xZ
		goto FD
	}
	if ji&3 == 0 {
		zF = zE
		goto e3
	}
	YY = zE
	S4 = xZ
	goto FB
jS:
	jj = ba + 70
	pp = Y1
FE:
	aOt = *(*int32)(unsafe.Add(a, uint32(d)+296))
	if aOt != 0 {
		hb = 0
		goto aN
	}
	fw = *(*int32)(unsafe.Add(a, uint32(ba)+116))
	aOu = int32(*(*uint8)(unsafe.Add(a, uint32(fw)+8)))
	if aOu == 0 {
		goto FF
	}
	aWg = int64(*(*uint16)(unsafe.Add(a, uint32(fw)+24)))
	Y2 = pp + aWg
	Ta = fw
FG:
	x2 = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+68)))
	if x2 == 0 {
		goto FH
	}
	aOy = 0
	*(*uint16)(unsafe.Add(a, uint32(ba)+50)) = uint16(aOy)
	Tb = 1
	Tc = x2 - Tb
	*(*uint8)(unsafe.Add(a, uint32(ba)+68)) = uint8(Tc)
	aOz = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+1)))
	aOA = aOz & 249
	*(*uint8)(unsafe.Add(a, uint32(ba)+1)) = uint8(aOA)
	Td = int32(*(*uint16)(unsafe.Add(a, uint32(jj+base.I32_extend8_s(x2)<<(uint(Tb)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(jj))) = uint16(Td)
	Te = *(*int32)(unsafe.Add(a, uint32(ba+120+base.I32_extend8_s(Tc)<<2)))
	*(*int32)(unsafe.Add(a, uint32(ba)+116)) = Te
	jk = *(*int32)(unsafe.Add(a, uint32(Ta)+72))
	aOB = int32(*(*uint8)(unsafe.Add(a, uint32(jk)+28)))
	if aOB&32 != 0 {
		goto FI
	}
	Fn19977(m, jk)
	a = m.M
	aOE = m.ExcPending
	if aOE != 0 {
		goto a
	}
	aOF = int32(*(*uint16)(unsafe.Add(a, uint32(jj))))
	aOG = *(*int32)(unsafe.Add(a, uint32(ba)+116))
	x3 = aOF
	ox = aOG
FJ:
	Tf = int32(*(*uint16)(unsafe.Add(a, uint32(ox)+24)))
	if uint32(Tf) <= uint32(x3&65535) {
		Ta = ox
		goto FG
	}
	aOH = x3 + 1
	*(*uint16)(unsafe.Add(a, uint32(jj))) = uint16(aOH)
	fx = ox
	x4 = Tf
	zH = Y2
e5:
	Tg = int32(*(*uint16)(unsafe.Add(a, uint32(jj))))
	if Tg == x4&65535 {
		goto FK
	}
	aON = *(*int32)(unsafe.Add(a, uint32(fx)+56))
	aOO = int32(*(*uint16)(unsafe.Add(a, uint32(fx)+26)))
	aOP = *(*int32)(unsafe.Add(a, uint32(fx)+64))
	Th = aOP + Tg<<1
	aOQ = int32(*(*uint8)(unsafe.Add(a, uint32(Th))))
	Ti = 8
	aOR = int32(*(*uint8)(unsafe.Add(a, uint32(Th)+1)))
	oz = aON + aOO&(aOQ<<(uint(Ti)%32)|aOR)
	aOS = int32(*(*uint8)(unsafe.Add(a, uint32(oz)+1)))
	aOT = int32(*(*uint8)(unsafe.Add(a, uint32(oz))))
	aOU = int32(*(*uint8)(unsafe.Add(a, uint32(oz)+2)))
	Tj = aOS<<16 | aOT<<24 | aOU<<(uint(Ti)%32)
	Tk = oz + 3
FL:
	aOV = int32(*(*uint8)(unsafe.Add(a, uint32(Tk))))
	Tl = Fn20355(m, ba, aOV|Tj)
	a = m.M
	aOW = m.ExcPending
	if aOW != 0 {
		goto a
	}
	if Tl == 0 {
		pp = zH
		goto FE
	}
	Tm = Tl
	goto jU
jT:
	*(*int64)(unsafe.Add(a, uint32(S8))) = 0
	hb = 0
	goto aN
FF:
	x1 = int32(*(*uint16)(unsafe.Add(a, uint32(fw)+24)))
	aOv = int32(*(*uint8)(unsafe.Add(a, uint32(fw)+1)))
	if aOv != 0 {
		fx = fw
		x4 = x1
		zH = pp
		goto e5
	}
	fx = fw
	x4 = x1
	zH = pp + base.I64_extend_i32_u(x1)&65535
	goto e5
FH:
	*(*int64)(unsafe.Add(a, uint32(S8))) = Y2
	aOw = Fn20339(m, ba)
	a = m.M
	aOx = m.ExcPending
	if aOx != 0 {
		goto a
	}
	hb = aOw
	goto aN
FI:
	ow = *(*int32)(unsafe.Add(a, uint32(jk)+20))
	aOC = *(*int32)(unsafe.Add(a, uint32(ow)+144))
	*(*int32)(unsafe.Add(a, uint32(ow)+144)) = jk
	*(*int32)(unsafe.Add(a, uint32(jk)+16)) = aOC
	aOD = *(*int32)(unsafe.Add(a, uint32(ow)+128))
	*(*int32)(unsafe.Add(a, uint32(ow)+128)) = aOD - 1
	x3 = Td
	ox = Te
	goto FJ
FK:
	aOI = *(*int32)(unsafe.Add(a, uint32(fx)+56))
	aOJ = int32(*(*uint8)(unsafe.Add(a, uint32(fx)+9)))
	oy = aOI + aOJ
	aOK = int32(*(*uint8)(unsafe.Add(a, uint32(oy)+9)))
	aOL = int32(*(*uint8)(unsafe.Add(a, uint32(oy)+8)))
	aOM = int32(*(*uint8)(unsafe.Add(a, uint32(oy)+10)))
	Tj = aOK<<16 | aOL<<24 | aOM<<8
	Tk = oy + 11
	goto FL
jW:
	Fn20309(m, oA)
	a = m.M
	aO0 = m.ExcPending
	if aO0 != 0 {
		goto a
	}
	goto jX
jf:
	aO4 = int32(*(*uint8)(unsafe.Add(a, uint32(x5))))
	oB = Tr
	x6 = x5
	Tt = aO4
FM:
	Fn20312(m, oB, base.I32_extend8_s(Tt), l)
	a = m.M
	aO5 = m.ExcPending
	if aO5 != 0 {
		goto a
	}
	aO6 = int32(*(*uint8)(unsafe.Add(a, uint32(x6))))
	if aO6 != 69 {
		goto e6
	}
	Tu = oB + 16
	Tv = int32(*(*uint16)(unsafe.Add(a, uint32(Tu))))
	if Tv&4 == 0 {
		goto e6
	}
	aO7 = Tv&65499 | 32
	*(*uint16)(unsafe.Add(a, uint32(Tu))) = uint16(aO7)
e6:
	Tw = x6 + 1
	Tx = int32(*(*uint8)(unsafe.Add(a, uint32(Tw))))
	if Tx != 0 {
		oB = oB + 40
		x6 = Tw
		Tt = Tx
		goto FM
	}
	goto jg
ji:
	*(*int32)(unsafe.Add(a, uint32(bq-12))) = dh << 21 >> 31 & 10
	bb = jl + 1
	b4 = b3
	bB = bs
	goto h
jj:
	ef = jl + 1
	jV = *(*int64)(unsafe.Add(a, uint32(hc)))
	jW = jV>>63 ^ jV
	if uint64(jW) <= 127 {
		goto FN
	}
	if uint64(jW) <= 32767 {
		goto FO
	}
	if uint64(jW) <= 8388607 {
		goto FP
	}
	if uint64(jW) <= 2147483647 {
		goto FQ
	}
	if uint64(jW) <= 140737488355327 {
		goto FR
	}
	Y4 = b3 + 8
	if dh&32 != 0 {
		goto FS
	}
	*(*int32)(unsafe.Add(a, uint32(bq-12))) = 6
	bb = ef
	b4 = Y4
	bB = bs
	goto h
FN:
	if 1 < uint64(jV) {
		goto FT
	}
	aO8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+149)))
	if !(uint32(aO8) < 4) {
		*(*int32)(unsafe.Add(a, uint32(bq-12))) = base.I32_wrap_i64(jV) | 8
		bb = ef
		b4 = b3
		bB = bs
		goto h
	}
FT:
	*(*int32)(unsafe.Add(a, uint32(bq-12))) = 1
	bb = ef
	b4 = b3 + 1
	bB = bs
	goto h
FO:
	*(*int32)(unsafe.Add(a, uint32(bq-12))) = 2
	bb = ef
	b4 = b3 + 2
	bB = bs
	goto h
FP:
	*(*int32)(unsafe.Add(a, uint32(bq-12))) = 3
	bb = ef
	b4 = b3 + 3
	bB = bs
	goto h
FQ:
	*(*int32)(unsafe.Add(a, uint32(bq-12))) = 4
	bb = ef
	b4 = b3 + 4
	bB = bs
	goto h
FR:
	*(*int32)(unsafe.Add(a, uint32(bq-12))) = 5
	bb = ef
	b4 = b3 + 6
	bB = bs
	goto h
FS:
	*(*float64)(unsafe.Add(a, uint32(hc))) = base.F64_convert_i64_s(jV)
	aO9 = dh&65495 | 8
	*(*uint16)(unsafe.Add(a, uint32(oC))) = uint16(aO9)
	*(*int32)(unsafe.Add(a, uint32(bq-12))) = 7
	bb = ef
	b4 = Y4
	bB = bs
	goto h
jk:
	*(*int32)(unsafe.Add(a, uint32(bq-12))) = 7
	bb = jl + 1
	b4 = b3 + 8
	bB = bs
	goto h
e7:
	aPa = Fn19985(m, hc, TB, 1)
	a = m.M
	aPb = m.ExcPending
	if aPb != 0 {
		goto a
	}
	if aPa != 0 {
		aF = e
		aG = b
		aH = c
		aD = d
		aI = k
		aJ = f
		aL = i
		aK = h
		aM = g
		goto e
	}
	TC = *(*int32)(unsafe.Add(a, uint32(hc)))
	if TC != 0 {
		goto FU
	}
FV:
	TD = *(*int32)(unsafe.Add(a, uint32(hc)))
	aPe = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = TD + aPe
	aPf = int32(*(*uint16)(unsafe.Add(a, uint32(oC))))
	aPg = aPf & 63999
	*(*uint16)(unsafe.Add(a, uint32(oC))) = uint16(aPg)
	eg = x9
	oF = TD + jm
	pq = bs
	goto aJ
jl:
	ya = jm + x8
	if 0 < ya {
		goto FW
	}
	if dh&16 != 0 {
		TB = 1
		goto e7
	}
	eg = x9
	oF = ya
	pq = bs
	goto aJ
FW:
	TB = ya
	goto e7
FU:
	aPc = *(*int32)(unsafe.Add(a, uint32(bq-32)))
	aPd = *(*int32)(unsafe.Add(a, uint32(oE)))
	base.MemoryFill(m, aPc+aPd, int32(0), TC)
	goto FV
jm:
	oG = 2
	goto aK
jn:
	oG = 3
	goto aK
jo:
	TE = 4
	goto jp
jq:
	jp = bb + 1
	goto jx
jr:
	TI = 4
	goto js
jt:
	oH = 2
	goto aM
ju:
	oH = 3
	goto aM
jv:
	TJ = 4
	goto jw
jy:
	aPh = *(*int32)(unsafe.Add(a, uint32(bz)+32))
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = aPh
	TL = base.I32_wrap_i64(zI)
	goto jB
jz:
	aPj = Fn19985(m, bz, yb, 0)
	a = m.M
	aPk = m.ExcPending
	if aPk != 0 {
		goto a
	}
	TK = aPj
	goto jA
jC:
	aPp = 1040
	*(*uint16)(unsafe.Add(a, uint32(bz)+16)) = uint16(aPp)
	*(*uint32)(unsafe.Add(a, uint32(bz))) = uint32(bB)
	goto jD
jE:
	*(*uint8)(unsafe.Add(a, uint32(eh))) = uint8(jp)
	TN = eh + 1
	goto jH
jF:
	*(*uint8)(unsafe.Add(a, uint32(eh))) = uint8(hl)
	yc = 1
	goto cd
jG:
	TM = base.I32_wrap_i64(hl)
	aPq = TM & 127
	*(*uint8)(unsafe.Add(a, uint32(eh)+1)) = uint8(aPq)
	aPr = int32(uint32(TM)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(eh))) = uint8(aPr)
	yc = 2
	goto cd
jJ:
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(cg)
	TP = a5 + 1
	if cg == 0 {
		fy = TP
		fz = bk
		goto D
	}
	fR = *(*int64)(unsafe.Add(a, uint32(cI)))
	TQ = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+uint32(_consts[18]))))
	switch TQ - 1 {
	case 0:
		Y6 = fR
		goto FX
	case 1:
		zM = fR
		goto FY
	case 2:
		zL = fR
		goto FZ
	case 3:
		zK = fR
		goto F0
	default:
	case 5:
		zJ = fR
		goto F1
	}
	TR = base.I32_wrap_i64(fR)
	TS = 8
	aPt = TR<<(uint(TS)%32) | int32(uint32(TR&65280)>>(uint(TS)%32))
	*(*uint16)(unsafe.Add(a, uint32(bk)+6)) = uint16(aPt)
	zJ = int64(uint64(fR) >> 16)
F1:
	TT = base.I32_wrap_i64(zJ)
	TU = 8
	aPu = TT<<(uint(TU)%32) | int32(uint32(TT&65280)>>(uint(TU)%32))
	*(*uint16)(unsafe.Add(a, uint32(bk)+4)) = uint16(aPu)
	zK = int64(uint64(zJ) >> 16)
F0:
	*(*uint8)(unsafe.Add(a, uint32(bk)+3)) = uint8(zK)
	zL = int64(uint64(zK) >> 8)
FZ:
	*(*uint8)(unsafe.Add(a, uint32(bk)+2)) = uint8(zL)
	zM = int64(uint64(zL) >> 8)
FY:
	*(*uint8)(unsafe.Add(a, uint32(bk)+1)) = uint8(zM)
	Y6 = int64(uint64(zM) >> 8)
FX:
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(Y6)
	fy = TP
	fz = TQ + bk
	goto D
jK:
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(cg)
	yd = a5 + 1
	if uint32(cg) < 14 {
		fy = yd
		fz = bk
		goto D
	}
	ye = *(*int32)(unsafe.Add(a, uint32(cI+12)))
	if ye <= 0 {
		fy = yd
		fz = bk
		goto D
	}
	if ye != 0 {
		goto F2
	}
F3:
	aPw = *(*int32)(unsafe.Add(a, uint32(cI+12)))
	fy = yd
	fz = bk + aPw
	goto D
F2:
	aPv = *(*int32)(unsafe.Add(a, uint32(cI+8)))
	base.MemoryCopy(m, bk, aPv, ye)
	goto F3
jL:
	aPx = cg & 127
	*(*uint8)(unsafe.Add(a, uint32(a5)+1)) = uint8(aPx)
	aPy = int32(uint32(cg)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(aPy)
	T7 = 2
	goto jO
jM:
	aPz = m.G0
	jq = aPz - 16
	zN = dr
	jr = 1
	yf = jq + 3
	oI = 0
F4:
	aPA = base.I32_wrap_i64(zN) | 128
	*(*uint8)(unsafe.Add(a, uint32(oI+(jq+6)))) = uint8(aPA)
	yg = 1
	yh = oI + yg
	Y7 = int64(uint64(zN) >> 7)
	if Y7 != 0 {
		zN = Y7
		jr = jr + yg
		yf = yf + yg
		oI = yh
		goto F4
	}
	aPB = int32(*(*uint8)(unsafe.Add(a, uint32(jq)+6)))
	aPC = aPB & 127
	*(*uint8)(unsafe.Add(a, uint32(jq)+6)) = uint8(aPC)
	TV = jr & 3
	TW = 0
	if 4 <= uint32(jr) {
		goto F5
	}
	T2 = oI
	T3 = TW
F6:
	yj = a5 + T3
	yk = jq + 6 + T2
	T4 = TV
F7:
	aPH = int32(*(*uint8)(unsafe.Add(a, uint32(yk))))
	*(*uint8)(unsafe.Add(a, uint32(yj))) = uint8(aPH)
	yl = 1
	T5 = T4 - yl
	if T5 != 0 {
		yj = yj + yl
		yk = yk - yl
		T4 = T5
		goto F7
	}
F8:
	T6 = yh
	goto jN
F5:
	hd = yf
	yi = TW
F9:
	oJ = a5 + yi
	TX = 3
	aPD = int32(*(*uint8)(unsafe.Add(a, uint32(hd+TX))))
	*(*uint8)(unsafe.Add(a, uint32(oJ))) = uint8(aPD)
	TY = 1
	TZ = 2
	aPE = int32(*(*uint8)(unsafe.Add(a, uint32(hd+TZ))))
	*(*uint8)(unsafe.Add(a, uint32(oJ+TY))) = uint8(aPE)
	aPF = int32(*(*uint8)(unsafe.Add(a, uint32(hd+TY))))
	*(*uint8)(unsafe.Add(a, uint32(oJ+TZ))) = uint8(aPF)
	aPG = int32(*(*uint8)(unsafe.Add(a, uint32(hd))))
	*(*uint8)(unsafe.Add(a, uint32(oJ+TX))) = uint8(aPG)
	T1 = 4
	oK = yi + T1
	if jr&-4 != oK {
		hd = hd - T1
		yi = oK
		goto F9
	}
	if TV == 0 {
		goto F8
	}
	T2 = oK ^ -1 + yh
	T3 = oK
	goto F6
jP:
	aPQ = *(*int32)(unsafe.Add(a, uint32(cI+8)))
	base.MemoryCopy(m, bk, aPQ, yn)
	goto jQ
jd:
	Ue = 65499
	Uf = 32
	goto je
i7:
	Uk = js - 2
	Ul = js - 1
	goto i8
i9:
	Un = Um
	goto ja
aI:
	aPZ = int32(*(*int8)(unsafe.Add(a, uint32(he+5))))
	Fn20312(m, di, aPZ, l)
	a = m.M
	aP0 = m.ExcPending
	if aP0 != 0 {
		goto a
	}
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(di)+16)))
	if ej&1 != 0 {
		goto P
	}
	Ur = 4
	aP1 = int32(*(*uint8)(unsafe.Add(a, uint32(he+Ur))))
	Us = int32(uint32(aP1) >> (uint(Ur) % 32))
	switch Us - 2 {
	case 0:
		goto Ga
	case 1, 2:
		goto Gb
	case 3:
		goto Gc
	case 4:
		goto Gd
	default:
	}
P:
	yq = di + 40
	goto cb
aw:
	Uv = 2
	aP3 = *(*int32)(unsafe.Add(a, uint32(Us<<(uint(Uv)%32))+uint32(_consts[64])))
	aP4 = *(*int32)(unsafe.Add(a, uint32(yp)))
	aP5 = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = aP5
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = aP4
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aP3
	aP6 = int32(*(*uint8)(unsafe.Add(a, uint32(ej&63)+uint32(_consts[42]))))
	aP7 = *(*int32)(unsafe.Add(a, uint32(aP6<<(uint(Uv)%32))+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = aP7
	Fn19986(m, e, 8562264, c+128)
	a = m.M
	aP8 = m.ExcPending
	if aP8 != 0 {
		goto a
	}
	V = e
	W = b
	X = c
	Y = d
	Z = 3091
	aa = k
	ab = f
	ad = i
	ac = h
	ae = g
	goto c
Ga:
	if ej&16 != 0 {
		goto P
	}
	goto aw
Gc:
	if ej&4 != 0 {
		goto Ge
	}
	if ej&40 != 0 {
		goto P
	}
	goto aw
Gd:
	if ej&2 != 0 {
		goto P
	}
	goto aw
Gb:
	if ej&4 != 0 {
		goto P
	}
	goto aw
e8:
	aP2 = Uu | ej&Ut
	*(*uint16)(unsafe.Add(a, uint32(di)+16)) = uint16(aP2)
	goto P
Gf:
	*(*float64)(unsafe.Add(a, uint32(di))) = base.F64_convert_i64_s(Y9)
	Ut = 65523
	Uu = 8
	goto e8
Ge:
	Y9 = *(*int64)(unsafe.Add(a, uint32(di)))
	if 281474976710656 <= uint64(Y9+140737488355328) {
		goto Gf
	}
	Ut = 65499
	Uu = 32
	goto e8
ca:
	aQb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	yr = j + aQb*40
	aQc = int32(*(*uint8)(unsafe.Add(a, uint32(yr)+17)))
	if aQc&144 == 0 {
		goto iC
	}
	Fn19989(m, yr)
	a = m.M
	aQd = m.ExcPending
	if aQd != 0 {
		goto a
	}
	y = e
	z = b
	A = c
	B = d
	C = oL
	D = oM
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
i4:
	aQf = m.G0
	oN = aQf - 16
	m.G0 = oN
	UC = int32(*(*int8)(unsafe.Add(a, uint32(bl)+1)))
	UD = UC & 255
	if 0 <= UC {
		goto Gg
	}
	UE = int32(*(*int8)(unsafe.Add(a, uint32(bl)+2)))
	if 0 <= UE {
		goto Gh
	}
	dj = oN + 8
	ys = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	UF = base.I32_extend8_s(ys)
	if 0 <= UF {
		goto Gi
	}
	yt = int32(*(*int8)(unsafe.Add(a, uint32(bl)+1)))
	if 0 <= yt {
		goto Gj
	}
	UG = yt & 255
	UH = int32(*(*int8)(unsafe.Add(a, uint32(bl)+2)))
	jv = (UH&127 | ys<<14) & 2080895
	if 0 <= UH {
		goto Gk
	}
	UI = int32(*(*int8)(unsafe.Add(a, uint32(bl)+3)))
	oO = (UI&127 | UG<<14) & 2080895
	if 0 <= UI {
		goto Gl
	}
	UJ = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+4)))
	yu = UJ | jv<<14
	UK = base.I32_extend8_s(UJ)
	if 0 <= UK {
		goto Gm
	}
	UL = int32(*(*int8)(unsafe.Add(a, uint32(bl)+5)))
	yv = UL&255 | oO<<14
	oP = oO | jv<<7
	if 0 <= UL {
		goto Gn
	}
	UM = int32(*(*int8)(unsafe.Add(a, uint32(bl)+6)))
	UN = UM&255 | yu<<14
	if 0 <= UM {
		goto Go
	}
	UP = int32(*(*int8)(unsafe.Add(a, uint32(bl)+7)))
	UQ = UP&255 | yv<<14
	UR = UN & 2080895
	if 0 <= UP {
		goto Gp
	}
	aQi = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+8)))
	US = 15
	*(*int64)(unsafe.Add(a, uint32(dj))) = base.I64_extend_i32_u(UQ<<8&532709120|(aQi|UR<<(uint(US)%32))) | base.I64_extend_i32_u(int32(uint32(UK)>>3)&US|oP<<4)<<32
	dk = 9
v:
	Za = *(*int64)(unsafe.Add(a, uint32(oN)+8))
	if 4294967296 <= uint64(Za) {
		goto Gq
	}
	UT = base.I32_wrap_i64(Za)
Gr:
	yw = dk
	yx = UT
e9:
	*(*int32)(unsafe.Add(a, uint32(fB))) = yx
	m.G0 = oN + 16
	yy = yw
	goto i5
Gg:
	aQg = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	yw = 2
	yx = aQg&127<<7 | UD
	goto e9
Gh:
	aQh = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	yw = 3
	yx = UD<<7&16256 | aQh&127<<14 | UE
	goto e9
Gi:
	*(*int64)(unsafe.Add(a, uint32(dj))) = base.I64_extend_i32_u(ys)
	dk = 1
	goto v
Gj:
	*(*int64)(unsafe.Add(a, uint32(dj))) = base.I64_extend_i32_u(yt)&255 | base.I64_extend_i32_u(UF)&127<<7
	dk = 2
	goto v
Gk:
	*(*int64)(unsafe.Add(a, uint32(dj))) = base.I64_extend_i32_u(jv | UG<<7&16256)
	dk = 3
	goto v
Gl:
	*(*int64)(unsafe.Add(a, uint32(dj))) = base.I64_extend_i32_u(oO | jv<<7)
	dk = 4
	goto v
Gm:
	*(*int64)(unsafe.Add(a, uint32(dj))) = base.I64_extend_i32_u(yu|oO<<7) | base.I64_extend_i32_u(int32(uint32(jv)>>18))<<32
	dk = 5
	goto v
Gn:
	*(*int64)(unsafe.Add(a, uint32(dj))) = base.I64_extend_i32_u(yv|yu<<7&266354560) | base.I64_extend_i32_u(int32(uint32(oP)>>18))<<32
	dk = 6
	goto v
Go:
	UO = 7
	*(*int64)(unsafe.Add(a, uint32(dj))) = base.I64_extend_i32_u(UN&-266354561|yv<<(uint(UO)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(oP)>>11))<<32
	dk = UO
	goto v
Gp:
	*(*int64)(unsafe.Add(a, uint32(dj))) = base.I64_extend_i32_u(UQ&-266354561|UR<<7) | base.I64_extend_i32_u(int32(uint32(oP)>>4))<<32
	dk = 8
	goto v
Gq:
	UT = -1
	goto Gr
i6:
	UV = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = UV
	*(*int32)(unsafe.Add(a, uint32(ag)+68)) = UV
	UW = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 98307 < uint32(UW) {
		jM = jt
		hh = ju
		goto R
	}
	aQk = *(*int32)(unsafe.Add(a, uint32(ag)+72))
	if uint32(UW) <= uint32(aQk) {
		ek = fB
		oQ = jt
		oR = yz
		jw = ju
		goto b7
	}
	jM = jt
	hh = ju
	goto R
iY:
	U2 = yB
	goto iZ
i0:
	U4 = U2
	goto i1
i2:
	*(*int32)(unsafe.Add(a, uint32(oS)+12)) = yA
	aQo = 16400
	*(*uint16)(unsafe.Add(a, uint32(oS)+16)) = uint16(aQo)
	oU = 0
	goto i3
iE:
	aWl = int64(*(*uint8)(unsafe.Add(a, uint32(yH)+uint32(_consts[18]))))
	fD = bc + 1
	oZ = yH
	Zd = aWl
	goto iR
b5:
	Vs = Vr
	Vt = yN
	Vu = int32(uint32(yN-12) >> 1)
	goto iQ
iP:
	Vq = -1
	*(*int32)(unsafe.Add(a, uint32(yG))) = Vq
	yN = Vq
	Vr = bc + cJ
	goto b5
iF:
	aQv = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	fC = aQv&127<<7 | U9
	yM = 2
	goto b4
iG:
	aQw = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	fC = U9<<7&16256 | aQw&127<<14 | Va
	yM = 3
	goto b4
iH:
	*(*int64)(unsafe.Add(a, uint32(dl))) = base.I64_extend_i32_u(yI)
	cJ = 1
	goto q
iI:
	*(*int64)(unsafe.Add(a, uint32(dl))) = base.I64_extend_i32_u(yJ)&255 | base.I64_extend_i32_u(Vb)&127<<7
	cJ = 2
	goto q
iJ:
	*(*int64)(unsafe.Add(a, uint32(dl))) = base.I64_extend_i32_u(jy | Vc<<7&16256)
	cJ = 3
	goto q
iK:
	*(*int64)(unsafe.Add(a, uint32(dl))) = base.I64_extend_i32_u(oX | jy<<7)
	cJ = 4
	goto q
iL:
	*(*int64)(unsafe.Add(a, uint32(dl))) = base.I64_extend_i32_u(yK|oX<<7) | base.I64_extend_i32_u(int32(uint32(jy)>>18))<<32
	cJ = 5
	goto q
iM:
	*(*int64)(unsafe.Add(a, uint32(dl))) = base.I64_extend_i32_u(yL|yK<<7&266354560) | base.I64_extend_i32_u(int32(uint32(oY)>>18))<<32
	cJ = 6
	goto q
iN:
	Vk = 7
	*(*int64)(unsafe.Add(a, uint32(dl))) = base.I64_extend_i32_u(Vj&-266354561|yL<<(uint(Vk)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(oY)>>11))<<32
	cJ = Vk
	goto q
iO:
	*(*int64)(unsafe.Add(a, uint32(dl))) = base.I64_extend_i32_u(Vm&-266354561|Vn<<7) | base.I64_extend_i32_u(int32(uint32(oY)>>4))<<32
	cJ = 8
	goto q
iS:
	if uint32(fD) < uint32(oV) {
		bc = fD
		oW = oW + 4
		Zb = pr
		yF = yO
		goto iD
	}
	goto iT
iU:
	if uint32(oV) < uint32(fD) {
		goto b6
	}
	aWm = int64(*(*uint32)(unsafe.Add(a, uint32(ag)+72)))
	if pr != aWm {
		goto b6
	}
	yP = fD
	jz = yO
	goto aG
iV:
	yP = oV
	jz = 0
	goto aG
iW:
	aQC = *(*int32)(unsafe.Add(a, uint32(c)+584))
	if aQC == 0 {
		jM = em
		hh = en
		goto R
	}
	goto iX
iz:
	aQI = *(*int32)(unsafe.Add(a, uint32(c)+584))
	if aQI == 0 {
		o0 = el
		o1 = oZ
		eo = em
		o2 = jz
		ep = en
		goto ah
	}
	goto iA
ix:
	jA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aQN = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+17)))
	if aQN&144 != 0 {
		goto Gs
	}
	aQP = *(*int32)(unsafe.Add(a, uint32(jA)+16))
	*(*int32)(unsafe.Add(a, uint32(cK)+16)) = aQP
	aWo = *(*int64)(unsafe.Add(a, uint32(jA)+8))
	*(*int64)(unsafe.Add(a, uint32(cK)+8)) = aWo
	aWp = *(*int64)(unsafe.Add(a, uint32(jA)))
	*(*int64)(unsafe.Add(a, uint32(cK))) = aWp
	aQQ = int32(*(*uint8)(unsafe.Add(a, uint32(jA)+17)))
	if aQQ&32 == 0 {
		goto Gt
	}
Gu:
	y = e
	z = b
	A = c
	B = d
	C = eo
	D = ep
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
Gs:
	Fn20310(m, cK, jA, 8192)
	a = m.M
	aQO = m.ExcPending
	if aQO != 0 {
		goto a
	}
	y = e
	z = b
	A = c
	B = d
	C = eo
	D = ep
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
Gt:
	aQR = int32(*(*uint16)(unsafe.Add(a, uint32(cK)+16)))
	aQS = aQR&36863 | 8192
	*(*uint16)(unsafe.Add(a, uint32(cK)+16)) = uint16(aQS)
	goto Gu
iy:
	Fn19989(m, cK)
	a = m.M
	aQU = m.ExcPending
	if aQU != 0 {
		goto a
	}
	y = e
	z = b
	A = c
	B = d
	C = eo
	D = ep
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
ii:
	Fn19989(m, af)
	a = m.M
	aQY = m.ExcPending
	if aQY != 0 {
		goto a
	}
	goto ij
ik:
	aQ1 = *(*int32)(unsafe.Add(a, uint32(ag)+68))
	aQ2 = *(*int32)(unsafe.Add(a, uint32(yQ)))
	aT = aQ1 + aQ2
	if uint32(aP) <= 11 {
		goto Gv
	}
	*(*uint8)(unsafe.Add(a, uint32(af)+18)) = uint8(fE)
	fG = int32(uint32(aP-12) >> 1)
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = fG
	VC = fG + 2
	aRj = *(*int32)(unsafe.Add(a, uint32(af)+24))
	if aRj < VC {
		goto Gw
	}
	VD = *(*int32)(unsafe.Add(a, uint32(af)+32))
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = VD
	VE = VD
Gx:
	if fG != 0 {
		goto Gy
	}
Gz:
	aRp = *(*int32)(unsafe.Add(a, uint32(af)+8))
	VF = 0
	*(*uint8)(unsafe.Add(a, uint32(aRp+fG))) = uint8(VF)
	aRq = *(*int32)(unsafe.Add(a, uint32(af)+8))
	*(*uint8)(unsafe.Add(a, uint32(aRq+fG)+1)) = uint8(VF)
	VG = 1
	aRr = int32(*(*uint16)(unsafe.Add(a, uint32(aP&VG<<(uint(VG)%32))+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(af)+16)) = uint16(aRr)
	y = ch
	z = b1
	A = cL
	B = ci
	C = jB
	D = hf
	E = hg
	F = cM
	G = fE
	H = jC
	I = jD
	T = cO
	J = cN
	K = fF
	L = jE
	U = cP
	N = jF
	O = jG
	P = jH
	Q = jI
	R = jJ
	S = jK
	goto b
Gv:
	switch aP {
	case 0, 11:
		goto GA
	case 1:
		goto GB
	case 2:
		goto GC
	case 3:
		goto GD
	case 4:
		goto GE
	case 5:
		goto GF
	case 6, 7:
		goto GG
	case 8, 9:
		goto GH
	case 10:
		goto GI
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aT
	yS = 1
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = int32(uint32(aP-12) >> (uint(yS) % 32))
	aRi = int32(*(*uint16)(unsafe.Add(a, uint32(aP&yS<<(uint(yS)%32))+uint32(_consts[19]))))
	*(*uint16)(unsafe.Add(a, uint32(af)+16)) = uint16(aRi)
m:
	y = ch
	z = b1
	A = cL
	B = ci
	C = jB
	D = hf
	E = hg
	F = cM
	G = fE
	H = jC
	I = jD
	T = cO
	J = cN
	K = fF
	L = jE
	U = cP
	N = jF
	O = jG
	P = jH
	Q = jI
	R = jJ
	S = jK
	goto b
GH:
	aRh = 4
	*(*uint16)(unsafe.Add(a, uint32(af)+16)) = uint16(aRh)
	*(*int64)(unsafe.Add(a, uint32(af))) = base.I64_extend_i32_u(aP - 8)
	goto m
GG:
	aWv = int64(*(*uint8)(unsafe.Add(a, uint32(aT)+7)))
	aWw = int64(*(*uint8)(unsafe.Add(a, uint32(aT)+5)))
	Ze = 16
	aWx = int64(*(*uint8)(unsafe.Add(a, uint32(aT)+4)))
	Zf = 24
	aWy = int64(*(*uint8)(unsafe.Add(a, uint32(aT)+1)))
	aWz = int64(*(*uint8)(unsafe.Add(a, uint32(aT))))
	Zg = aWy<<(uint(Ze)%64) | aWz<<(uint(Zf)%64)
	aWA = int64(*(*uint8)(unsafe.Add(a, uint32(aT)+3)))
	aWB = int64(*(*uint8)(unsafe.Add(a, uint32(aT)+2)))
	Zh = 8
	aWC = int64(*(*uint8)(unsafe.Add(a, uint32(aT)+6)))
	Zi = aWv | (aWw<<(uint(Ze)%64) | aWx<<(uint(Zf)%64) | (Zg|(aWA|aWB<<(uint(Zh)%64)))<<32) | aWC<<(uint(Zh)%64)
	if aP != 6 {
		goto GJ
	}
	VB = 4
GK:
	*(*uint16)(unsafe.Add(a, uint32(af)+16)) = uint16(VB)
	*(*int64)(unsafe.Add(a, uint32(af))) = Zi
	goto m
GF:
	aRe = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+1)))
	aRf = int32(*(*int8)(unsafe.Add(a, uint32(aT))))
	aWr = int64(*(*uint8)(unsafe.Add(a, uint32(aT)+5)))
	aWs = int64(*(*uint8)(unsafe.Add(a, uint32(aT)+4)))
	aWt = int64(*(*uint8)(unsafe.Add(a, uint32(aT)+3)))
	aWu = int64(*(*uint8)(unsafe.Add(a, uint32(aT)+2)))
	aRg = 4
	*(*uint16)(unsafe.Add(a, uint32(af)+16)) = uint16(aRg)
	*(*int64)(unsafe.Add(a, uint32(af))) = aWr | (aWt<<16 | aWu<<24 | aWs<<8) | base.I64_extend_i32_u(aRe|aRf<<8)<<32
	goto m
GE:
	yR = *(*int32)(unsafe.Add(a, uint32(aT)))
	aRd = 4
	*(*uint16)(unsafe.Add(a, uint32(af)+16)) = uint16(aRd)
	Vx = 8
	*(*int64)(unsafe.Add(a, uint32(af))) = base.I64_extend_i32_s(int32(uint32((yR^base.I32_rotr(yR, int32(16)))&-16711936)>>(uint(Vx)%32)) ^ base.I32_rotr(yR, Vx))
	goto m
GD:
	aQ9 = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+2)))
	aRa = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+1)))
	aRb = int32(*(*int8)(unsafe.Add(a, uint32(aT))))
	aRc = 4
	*(*uint16)(unsafe.Add(a, uint32(af)+16)) = uint16(aRc)
	*(*int64)(unsafe.Add(a, uint32(af))) = base.I64_extend_i32_s(aQ9 | (aRa<<8 | aRb<<16))
	goto m
GC:
	aQ6 = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+1)))
	aQ7 = int32(*(*int8)(unsafe.Add(a, uint32(aT))))
	aQ8 = 4
	*(*uint16)(unsafe.Add(a, uint32(af)+16)) = uint16(aQ8)
	*(*int64)(unsafe.Add(a, uint32(af))) = base.I64_extend_i32_s(aQ6 | aQ7<<8)
	goto m
GB:
	aWq = int64(*(*int8)(unsafe.Add(a, uint32(aT))))
	aQ5 = 4
	*(*uint16)(unsafe.Add(a, uint32(af)+16)) = uint16(aQ5)
	*(*int64)(unsafe.Add(a, uint32(af))) = aWq
	goto m
GA:
	aQ4 = 1
	*(*uint16)(unsafe.Add(a, uint32(af)+16)) = uint16(aQ4)
	goto m
GI:
	Vw = 0
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = Vw
	aQ3 = 1025
	*(*uint16)(unsafe.Add(a, uint32(af)+16)) = uint16(aQ3)
	*(*int32)(unsafe.Add(a, uint32(af))) = Vw
	goto m
GJ:
	Vy = 8
	if Zi&4503599627370495 != 0 {
		goto GL
	}
	Vz = Vy
GM:
	Zj = 2146435072
	if Zg&Zj != Zj {
		goto GN
	}
	VA = Vz
GO:
	VB = VA
	goto GK
GL:
	Vz = 1
	goto GM
GN:
	VA = Vy
	goto GO
Gw:
	aRk = *(*int32)(unsafe.Add(a, uint32(ci)+120))
	if aRk < fG {
		do = ch
		eq = b1
		er = cL
		es = ci
		et = hf
		eu = cM
		eC = cO
		ev = cN
		eD = cP
		goto p
	}
	aRl = 1
	*(*uint16)(unsafe.Add(a, uint32(af)+16)) = uint16(aRl)
	aRm = Fn19985(m, af, VC, 0)
	a = m.M
	aRn = m.ExcPending
	if aRn != 0 {
		goto a
	}
	if aRm != 0 {
		aF = ch
		aG = b1
		aH = cL
		aD = ci
		aI = hf
		aJ = cM
		aL = cO
		aK = cN
		aM = cP
		goto e
	}
	aRo = *(*int32)(unsafe.Add(a, uint32(af)+8))
	VE = aRo
	goto Gx
Gy:
	base.MemoryCopy(m, VE, aT, fG)
	goto Gz
b3:
	Zq = int64(*(*uint32)(unsafe.Add(a, uint32(yQ))))
	VN = *(*int32)(unsafe.Add(a, uint32(ch)+28))
	if 128 <= uint32(aP) {
		goto GP
	}
	aRL = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[18]))))
	dm = aRL
GQ:
	VO = *(*int32)(unsafe.Add(a, uint32(af)+20))
	aRM = *(*int32)(unsafe.Add(a, uint32(VO)+120))
	if aRM < dm {
		o9 = 18
		goto ax
	}
	VP = int32(*(*uint8)(unsafe.Add(a, uint32(af)+18)))
	if uint32(dm) < 4001 {
		goto fa
	}
	aRN = *(*int32)(unsafe.Add(a, uint32(ag)+40))
	if aRN != 0 {
		goto fa
	}
	aRO = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+5)))
	if aRO&16 != 0 {
		goto GR
	}
	fH = Fn19943(m, VO, 32)
	a = m.M
	aRQ = m.ExcPending
	if aRQ != 0 {
		goto a
	}
	if fH == 0 {
		goto GS
	}
	ps = 0
	*(*int64)(unsafe.Add(a, uint32(fH)+24)) = ps
	*(*int64)(unsafe.Add(a, uint32(fH)+16)) = ps
	*(*int64)(unsafe.Add(a, uint32(fH)+8)) = ps
	*(*int64)(unsafe.Add(a, uint32(fH))) = ps
	*(*int32)(unsafe.Add(a, uint32(ag)+80)) = fH
	aRR = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+5)))
	aRS = aRR | 16
	*(*uint8)(unsafe.Add(a, uint32(ag)+5)) = uint8(aRS)
	bK = fH
GT:
	o3 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if o3 == 0 {
		goto bK
	}
	aRT = *(*int32)(unsafe.Add(a, uint32(bK)+16))
	if aRT != cU {
		o4 = o3
		goto bL
	}
	aRU = *(*int32)(unsafe.Add(a, uint32(bK)+20))
	if aRU != VN {
		o4 = o3
		goto bL
	}
	aRV = *(*int32)(unsafe.Add(a, uint32(bK)+24))
	if aRV != fF {
		o4 = o3
		goto bL
	}
	aWQ = *(*int64)(unsafe.Add(a, uint32(bK)+8))
	aRW = *(*int32)(unsafe.Add(a, uint32(ag)+36))
	aWR = Fn20354(m, aRW)
	a = m.M
	aRX = m.ExcPending
	if aRX != 0 {
		goto a
	}
	yW = *(*int32)(unsafe.Add(a, uint32(bK)))
	if aWR == aWQ {
		o7 = yW
		goto fb
	}
	if yW == 0 {
		goto bK
	}
	o4 = yW
bL:
	o5 = o4 - 8
	Zr = *(*int64)(unsafe.Add(a, uint32(o5)))
	if 2 <= uint64(Zr) {
		goto GU
	}
	aRY = *(*int32)(unsafe.Add(a, _consts[39]))
	if aRY != 0 {
		goto GV
	}
GW:
	aR6 = *(*int32)(unsafe.Add(a, _consts[60]))
	m.T0[aR6].(func(*base.Module, int32))(m, o5)
	a = m.M
	aR7 = m.ExcPending
	if aR7 != 0 {
		goto a
	}
bK:
	aR8 = Fn19928(m)
	a = m.M
	aR9 = m.ExcPending
	if aR9 != 0 {
		goto a
	}
	if aR8 == 0 {
		goto GX
	}
GY:
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	dn = 7
fc:
	if dn == 0 {
		y = ch
		z = b1
		A = cL
		B = ci
		C = jB
		D = dn
		E = hg
		F = cM
		G = fE
		H = jC
		I = jD
		T = cO
		J = cN
		K = fF
		L = jE
		U = cP
		N = jF
		O = jG
		P = jH
		Q = jI
		R = jJ
		S = jK
		goto b
	}
	switch dn - 7 {
	case 0:
		aF = ch
		aG = b1
		aH = cL
		aD = ci
		aI = dn
		aJ = cM
		aL = cO
		aK = cN
		aM = cP
		goto e
	default:
		V = ch
		W = b1
		X = cL
		Y = ci
		Z = dn
		aa = dn
		ab = cM
		ad = cO
		ac = cN
		ae = cP
		goto c
	case 11:
		do = ch
		eq = b1
		er = cL
		es = ci
		et = dn
		eu = cM
		eC = cO
		ev = cN
		eD = cP
		goto p
	}
il:
	if yT == 128 {
		goto aF
	}
	if uint32(aP) < 12 {
		goto in
	}
	if aP&1 == 0 {
		goto aF
	}
	if yT == 192 {
		goto aF
	}
	goto im
iv:
	aRJ = 4
	*(*uint16)(unsafe.Add(a, uint32(af)+16)) = uint16(aRJ)
	*(*int64)(unsafe.Add(a, uint32(af))) = base.I64_extend_i32_u(aP - 8)
	goto k
iu:
	aWI = int64(*(*uint8)(unsafe.Add(a, _consts[67])))
	aWJ = int64(*(*uint8)(unsafe.Add(a, _consts[68])))
	Zk = 16
	aWK = int64(*(*uint8)(unsafe.Add(a, _consts[69])))
	Zl = 24
	aWL = int64(*(*uint8)(unsafe.Add(a, _consts[70])))
	aWM = int64(*(*uint8)(unsafe.Add(a, _consts[57])))
	Zm = aWL<<(uint(Zk)%64) | aWM<<(uint(Zl)%64)
	aWN = int64(*(*uint8)(unsafe.Add(a, _consts[71])))
	aWO = int64(*(*uint8)(unsafe.Add(a, _consts[72])))
	Zn = 8
	aWP = int64(*(*uint8)(unsafe.Add(a, _consts[73])))
	Zo = aWI | (aWJ<<(uint(Zk)%64) | aWK<<(uint(Zl)%64) | (Zm|(aWN|aWO<<(uint(Zn)%64)))<<32) | aWP<<(uint(Zn)%64)
	if aP != 6 {
		goto GZ
	}
	VM = 4
G0:
	*(*uint16)(unsafe.Add(a, uint32(af)+16)) = uint16(VM)
	*(*int64)(unsafe.Add(a, uint32(af))) = Zo
	goto k
it:
	aRG = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	aRH = int32(*(*int8)(unsafe.Add(a, _consts[57])))
	aWE = int64(*(*uint8)(unsafe.Add(a, _consts[68])))
	aWF = int64(*(*uint8)(unsafe.Add(a, _consts[69])))
	aWG = int64(*(*uint8)(unsafe.Add(a, _consts[71])))
	aWH = int64(*(*uint8)(unsafe.Add(a, _consts[72])))
	aRI = 4
	*(*uint16)(unsafe.Add(a, uint32(af)+16)) = uint16(aRI)
	*(*int64)(unsafe.Add(a, uint32(af))) = aWE | (aWG<<16 | aWH<<24 | aWF<<8) | base.I64_extend_i32_u(aRG|aRH<<8)<<32
	goto k
is:
	yU = *(*int32)(unsafe.Add(a, _consts[57]))
	aRF = 4
	*(*uint16)(unsafe.Add(a, uint32(af)+16)) = uint16(aRF)
	VI = 8
	*(*int64)(unsafe.Add(a, uint32(af))) = base.I64_extend_i32_s(int32(uint32((yU^base.I32_rotr(yU, int32(16)))&-16711936)>>(uint(VI)%32)) ^ base.I32_rotr(yU, VI))
	goto k
ir:
	aRB = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	aRC = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	aRD = int32(*(*int8)(unsafe.Add(a, _consts[57])))
	aRE = 4
	*(*uint16)(unsafe.Add(a, uint32(af)+16)) = uint16(aRE)
	*(*int64)(unsafe.Add(a, uint32(af))) = base.I64_extend_i32_s(aRB | (aRC<<8 | aRD<<16))
	goto k
iq:
	aRy = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	aRz = int32(*(*int8)(unsafe.Add(a, _consts[57])))
	aRA = 4
	*(*uint16)(unsafe.Add(a, uint32(af)+16)) = uint16(aRA)
	*(*int64)(unsafe.Add(a, uint32(af))) = base.I64_extend_i32_s(aRy | aRz<<8)
	goto k
ip:
	aWD = int64(*(*int8)(unsafe.Add(a, _consts[57])))
	aRx = 4
	*(*uint16)(unsafe.Add(a, uint32(af)+16)) = uint16(aRx)
	*(*int64)(unsafe.Add(a, uint32(af))) = aWD
	goto k
io:
	aRw = 1
	*(*uint16)(unsafe.Add(a, uint32(af)+16)) = uint16(aRw)
	goto k
iw:
	VH = 0
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = VH
	aRv = 1025
	*(*uint16)(unsafe.Add(a, uint32(af)+16)) = uint16(aRv)
	*(*int32)(unsafe.Add(a, uint32(af))) = VH
	goto k
GZ:
	VJ = 8
	if Zo&4503599627370495 != 0 {
		goto G1
	}
	VK = VJ
G2:
	Zp = 2146435072
	if Zm&Zp != Zp {
		goto G3
	}
	VL = VK
G4:
	VM = VL
	goto G0
G1:
	VK = 1
	goto G2
G3:
	VL = VJ
	goto G4
ax:
	dn = o9
	goto fc
GP:
	dm = int32(uint32(aP-12) >> 1)
	goto GQ
ab:
	aSH = int32(*(*uint16)(unsafe.Add(a, uint32(af)+16)))
	aSI = aSH & 49151
	*(*uint16)(unsafe.Add(a, uint32(af)+16)) = uint16(aSI)
	o9 = jL
	goto ax
fa:
	aSl = *(*int32)(unsafe.Add(a, uint32(ag)+36))
	VU = Fn20080(m, aSl, base.I32_wrap_i64(Zq), dm, af)
	a = m.M
	aSm = m.ExcPending
	if aSm != 0 {
		goto a
	}
	if VU != 0 {
		o9 = VU
		goto ax
	}
	aX = *(*int32)(unsafe.Add(a, uint32(af)+8))
	switch aP {
	case 0, 11:
		goto G5
	case 1:
		goto G6
	case 2:
		goto G7
	case 3:
		goto G8
	case 4:
		goto G9
	case 5:
		goto Ha
	case 6, 7:
		goto Hb
	case 8, 9:
		goto Hc
	case 10:
		goto Hd
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aX
	yZ = 1
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = int32(uint32(aP-12) >> (uint(yZ) % 32))
	aSC = int32(*(*uint16)(unsafe.Add(a, uint32(aP&yZ<<(uint(yZ)%32))+uint32(_consts[19]))))
	*(*uint16)(unsafe.Add(a, uint32(af)+16)) = uint16(aSC)
n:
	o8 = 0
	if aP&1 == o8 {
		jL = o8
		goto ab
	}
	if VP != 1 {
		jL = o8
		goto ab
	}
	aSD = *(*int32)(unsafe.Add(a, uint32(af)+8))
	aSE = 0
	*(*uint8)(unsafe.Add(a, uint32(aSD+dm))) = uint8(aSE)
	aSF = int32(*(*uint16)(unsafe.Add(a, uint32(af)+16)))
	aSG = aSF | 512
	*(*uint16)(unsafe.Add(a, uint32(af)+16)) = uint16(aSG)
	jL = o8
	goto ab
GR:
	aRP = *(*int32)(unsafe.Add(a, uint32(ag)+80))
	bK = aRP
	goto GT
GS:
	*(*int32)(unsafe.Add(a, uint32(ag)+80)) = 0
	dn = 7
	goto fc
fb:
	VT = o7 - 8
	aWT = *(*int64)(unsafe.Add(a, uint32(VT)))
	*(*int64)(unsafe.Add(a, uint32(VT))) = aWT + 1
	Zs = base.I64_extend_i32_u(dm)
	if aP&1 != 0 {
		goto He
	}
	aSj = Fn19988(m, af, o7, Zs, 0, 14053)
	a = m.M
	aSk = m.ExcPending
	if aSk != 0 {
		goto a
	}
	jL = aSj
	goto ab
GU:
	*(*int64)(unsafe.Add(a, uint32(o5))) = Zr - 1
	goto bK
GV:
	aRZ = *(*int32)(unsafe.Add(a, _consts[52]))
	aR0 = m.T0[aRZ].(func(*base.Module, int32) int32)(m, o5)
	a = m.M
	aR1 = m.ExcPending
	if aR1 != 0 {
		goto a
	}
	aR2 = 25704416
	aR3 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = aR3 - aR0
	aR4 = 25704452
	aR5 = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = aR5 - 1
	goto GW
Hf:
	*(*int64)(unsafe.Add(a, uint32(yX))) = 1
	o6 = yX + 8
	*(*int32)(unsafe.Add(a, uint32(bK))) = o6
	aSb = *(*int32)(unsafe.Add(a, uint32(ag)+36))
	VQ = Fn20137(m, aSb, base.I32_wrap_i64(Zq), dm, o6, 0)
	a = m.M
	aSc = m.ExcPending
	if aSc != 0 {
		goto a
	}
	if VQ != 0 {
		o9 = VQ
		goto ax
	}
	VR = dm + o6
	VS = 0
	*(*uint8)(unsafe.Add(a, uint32(VR)+2)) = uint8(VS)
	*(*uint16)(unsafe.Add(a, uint32(VR))) = uint16(VS)
	*(*int32)(unsafe.Add(a, uint32(bK)+24)) = fF
	*(*int32)(unsafe.Add(a, uint32(bK)+20)) = VN
	*(*int32)(unsafe.Add(a, uint32(bK)+16)) = cU
	aSd = *(*int32)(unsafe.Add(a, uint32(ag)+36))
	aWS = Fn20354(m, aSd)
	a = m.M
	aSe = m.ExcPending
	if aSe != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bK)+8)) = aWS
	o7 = o6
	goto fb
GX:
	yX = Fn19930(m, base.I64_extend_i32_u(dm+12))
	a = m.M
	aSa = m.ExcPending
	if aSa != 0 {
		goto a
	}
	if yX != 0 {
		goto Hf
	}
	goto GY
He:
	aSf = Fn19988(m, af, o7, Zs, VP, 14053)
	a = m.M
	aSg = m.ExcPending
	if aSg != 0 {
		goto a
	}
	aSh = int32(*(*uint16)(unsafe.Add(a, uint32(af)+16)))
	aSi = aSh | 512
	*(*uint16)(unsafe.Add(a, uint32(af)+16)) = uint16(aSi)
	jL = aSf
	goto ab
Hc:
	aSB = 4
	*(*uint16)(unsafe.Add(a, uint32(af)+16)) = uint16(aSB)
	*(*int64)(unsafe.Add(a, uint32(af))) = base.I64_extend_i32_u(aP - 8)
	goto n
Hb:
	aWZ = int64(*(*uint8)(unsafe.Add(a, uint32(aX)+7)))
	aW0 = int64(*(*uint8)(unsafe.Add(a, uint32(aX)+5)))
	Zt = 16
	aW1 = int64(*(*uint8)(unsafe.Add(a, uint32(aX)+4)))
	Zu = 24
	aW2 = int64(*(*uint8)(unsafe.Add(a, uint32(aX)+1)))
	aW3 = int64(*(*uint8)(unsafe.Add(a, uint32(aX))))
	Zv = aW2<<(uint(Zt)%64) | aW3<<(uint(Zu)%64)
	aW4 = int64(*(*uint8)(unsafe.Add(a, uint32(aX)+3)))
	aW5 = int64(*(*uint8)(unsafe.Add(a, uint32(aX)+2)))
	Zw = 8
	aW6 = int64(*(*uint8)(unsafe.Add(a, uint32(aX)+6)))
	Zx = aWZ | (aW0<<(uint(Zt)%64) | aW1<<(uint(Zu)%64) | (Zv|(aW4|aW5<<(uint(Zw)%64)))<<32) | aW6<<(uint(Zw)%64)
	if aP != 6 {
		goto Hg
	}
	V0 = 4
Hh:
	*(*uint16)(unsafe.Add(a, uint32(af)+16)) = uint16(V0)
	*(*int64)(unsafe.Add(a, uint32(af))) = Zx
	goto n
Ha:
	aSy = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+1)))
	aSz = int32(*(*int8)(unsafe.Add(a, uint32(aX))))
	aWV = int64(*(*uint8)(unsafe.Add(a, uint32(aX)+5)))
	aWW = int64(*(*uint8)(unsafe.Add(a, uint32(aX)+4)))
	aWX = int64(*(*uint8)(unsafe.Add(a, uint32(aX)+3)))
	aWY = int64(*(*uint8)(unsafe.Add(a, uint32(aX)+2)))
	aSA = 4
	*(*uint16)(unsafe.Add(a, uint32(af)+16)) = uint16(aSA)
	*(*int64)(unsafe.Add(a, uint32(af))) = aWV | (aWX<<16 | aWY<<24 | aWW<<8) | base.I64_extend_i32_u(aSy|aSz<<8)<<32
	goto n
G9:
	yY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aSx = 4
	*(*uint16)(unsafe.Add(a, uint32(af)+16)) = uint16(aSx)
	VW = 8
	*(*int64)(unsafe.Add(a, uint32(af))) = base.I64_extend_i32_s(int32(uint32((yY^base.I32_rotr(yY, int32(16)))&-16711936)>>(uint(VW)%32)) ^ base.I32_rotr(yY, VW))
	goto n
G8:
	aSt = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+2)))
	aSu = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+1)))
	aSv = int32(*(*int8)(unsafe.Add(a, uint32(aX))))
	aSw = 4
	*(*uint16)(unsafe.Add(a, uint32(af)+16)) = uint16(aSw)
	*(*int64)(unsafe.Add(a, uint32(af))) = base.I64_extend_i32_s(aSt | (aSu<<8 | aSv<<16))
	goto n
G7:
	aSq = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+1)))
	aSr = int32(*(*int8)(unsafe.Add(a, uint32(aX))))
	aSs = 4
	*(*uint16)(unsafe.Add(a, uint32(af)+16)) = uint16(aSs)
	*(*int64)(unsafe.Add(a, uint32(af))) = base.I64_extend_i32_s(aSq | aSr<<8)
	goto n
G6:
	aWU = int64(*(*int8)(unsafe.Add(a, uint32(aX))))
	aSp = 4
	*(*uint16)(unsafe.Add(a, uint32(af)+16)) = uint16(aSp)
	*(*int64)(unsafe.Add(a, uint32(af))) = aWU
	goto n
G5:
	aSo = 1
	*(*uint16)(unsafe.Add(a, uint32(af)+16)) = uint16(aSo)
	goto n
Hd:
	VV = 0
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = VV
	aSn = 1025
	*(*uint16)(unsafe.Add(a, uint32(af)+16)) = uint16(aSn)
	*(*int32)(unsafe.Add(a, uint32(af))) = VV
	goto n
Hg:
	VX = 8
	if Zx&4503599627370495 != 0 {
		goto Hi
	}
	VY = VX
Hj:
	Zy = 2146435072
	if Zv&Zy != Zy {
		goto Hk
	}
	VZ = VY
Hl:
	V0 = VZ
	goto Hh
Hi:
	VY = 1
	goto Hj
Hk:
	VZ = VX
	goto Hl
ih:
	V2 = 20
	y = e
	z = f + V1*V2 - V2
	A = c
	B = d
	C = jM
	D = hh
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
ib:
	V7 = c + 560
	fS = *(*int64)(unsafe.Add(a, uint32(V7)))
	if aU == int64(-9223372036854775807-1) {
		goto Hm
	}
	if aU <= 0 {
		goto Hn
	}
	if 0 <= fS {
		goto ay
	}
	if -9223372036854775807-fS <= 1-aU {
		goto ay
	}
	pa = 1
bM:
	if pa == 0 {
		goto aC
	}
	goto C
id:
	if aU == 0 {
		goto B
	}
	if base.B2i32(aU == -1)&base.B2i32(ds == int64(-9223372036854775807-1)) != 0 {
		goto C
	}
	aXb = base.I64_div_s(ds, aU)
	zO = aXb
	goto b1
ic:
	V5 = c + 560
	eE = *(*int64)(unsafe.Add(a, uint32(V5)))
	if 0 < aU {
		goto Ho
	}
	if 0 <= aU {
		goto az
	}
	if 0 < eE {
		goto Hp
	}
	if 0 <= eE {
		goto az
	}
	y0 = 1
	if aU == int64(-9223372036854775807-1) {
		fI = y0
		goto Q
	}
	if eE == int64(-9223372036854775807-1) {
		fI = y0
		goto Q
	}
	Zz = 0
	aXa = base.I64_div_u_s(int64(9223372036854775807), Zz-aU)
	if uint64(aXa) < uint64(Zz-eE) {
		fI = y0
		goto Q
	}
az:
	*(*int64)(unsafe.Add(a, uint32(V5))) = aU * eE
	fI = 0
Q:
	if fI == 0 {
		goto aC
	}
	goto C
ia:
	if 0 <= aU {
		goto Hq
	}
	if 0 <= ds {
		goto bN
	}
	if aU+1 < -9223372036854775807-ds {
		goto C
	}
bN:
	zO = aU + ds
	goto b1
Hq:
	if ds <= 0 {
		goto bN
	}
	if uint64(aU) <= uint64(ds^9223372036854775807) {
		goto bN
	}
	goto C
Ho:
	V6 = 1
	aW7 = base.I64_div_u_s(int64(9223372036854775807), aU)
	if aW7 < eE {
		fI = V6
		goto Q
	}
	aW8 = base.I64_div_u_s(int64(-9223372036854775807-1), aU)
	if 0-aW8 <= eE {
		goto az
	}
	fI = V6
	goto Q
Hp:
	aW9 = base.I64_div_u_s(int64(-9223372036854775807-1), eE)
	if uint64(0-aW9) <= uint64(aU) {
		goto az
	}
	fI = 1
	goto Q
ie:
	ZA = 1
	goto ig
fd:
	*(*int64)(unsafe.Add(a, uint32(V7))) = ZB
	pa = 0
	goto bM
Hm:
	if 0 <= fS {
		pa = 1
		goto bM
	}
	ZB = fS & 9223372036854775807
	goto fd
ay:
	ZB = fS - aU
	goto fd
Hn:
	if fS <= 0 {
		goto ay
	}
	if uint64(0-aU) <= uint64(fS^9223372036854775807) {
		goto ay
	}
	pa = 1
	goto bM
hV:
	aXD = *(*float64)(unsafe.Add(a, uint32(bP)))
	eG = aXD
	goto aD
hW:
	aXd = *(*int64)(unsafe.Add(a, uint32(bP)))
	eG = base.F64_convert_i64_s(aXd)
	goto aD
hX:
	aXF = *(*float64)(unsafe.Add(a, uint32(bE)))
	fV = aXF
	goto aE
hY:
	aXe = *(*int64)(unsafe.Add(a, uint32(bE)))
	fV = base.F64_convert_i64_s(aXe)
	goto aE
aA:
	if base.F64_ne(ho, ho) != 0 {
		goto B
	}
	ZI = ho
	goto h9
hZ:
	ho = base.F64_add(eG, fV)
	goto aA
h2:
	if base.F64_eq(eG, float64(0)) != 0 {
		goto B
	}
	ho = base.F64_div(fV, eG)
	goto aA
h1:
	ho = base.F64_mul(eG, fV)
	goto aA
h0:
	ho = base.F64_sub(fV, eG)
	goto aA
h3:
	aXf = *(*int64)(unsafe.Add(a, uint32(bP)))
	fT = aXf
	goto af
h4:
	z8 = *(*float64)(unsafe.Add(a, uint32(bP)))
	if base.F64_lt(z8, float64(-9.223372036854775e+18)) != 0 {
		goto Hr
	}
	if base.F64_gt(z8, float64(9.223372036854775e+18)) != 0 {
		goto Hs
	}
	fT = base.I64_trunc_sat_f64_s(z8)
	goto af
Hr:
	fT = int64(-9223372036854775807 - 1)
	goto af
Hs:
	fT = 9223372036854775807
	goto af
h5:
	aXh = *(*int64)(unsafe.Add(a, uint32(bE)))
	hm = aXh
	goto ag
h6:
	z9 = *(*float64)(unsafe.Add(a, uint32(bE)))
	if base.F64_lt(z9, float64(-9.223372036854775e+18)) != 0 {
		goto Ht
	}
	if base.F64_gt(z9, float64(9.223372036854775e+18)) != 0 {
		goto Hu
	}
	hm = base.I64_trunc_sat_f64_s(z9)
	goto ag
Ht:
	hm = int64(-9223372036854775807 - 1)
	goto ag
Hu:
	hm = 9223372036854775807
	goto ag
h7:
	ZE = 1
	goto h8
hU:
	Fn19989(m, cS)
	a = m.M
	aST = m.ExcPending
	if aST != 0 {
		goto a
	}
	y = e
	z = b
	A = c
	B = d
	C = x
	D = k
	E = j
	F = f
	G = l
	H = w
	I = n
	T = i
	J = h
	K = v
	L = o
	U = g
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	goto b
hS:
	V = e
	W = bL
	X = c
	Y = d
	Z = 9
	aa = bM
	ab = bN
	ad = i
	ac = h
	ae = g
	goto c
hP:
	*(*int32)(unsafe.Add(a, uint32(aD)+296)) = 1
	goto hQ
hO:
	y5 = 0
	y6 = 9
	eF = -1
	goto bW
bX:
	aTH = *(*int32)(unsafe.Add(a, uint32(dp)+180))
	*(*int32)(unsafe.Add(a, uint32(dp)+180)) = aTH + base.I32_wrap_i64(zR)
	m.G0 = ey + 752
	return y7
hN:
	aTb = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+87)))
	if aTb != 0 {
		b2 = 7
		goto fe
	}
	if y6 != 8458 {
		b2 = y6
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(ey)+24)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(ey)+20)) = 105897
	*(*int32)(unsafe.Add(a, uint32(ey)+16)) = 8646157
	Wm = 11
	Fn19918(m, Wm, 9006668, ey+16)
	a = m.M
	aTc = m.ExcPending
	if aTc != 0 {
		goto a
	}
	b2 = Wm
fe:
	aTd = *(*int32)(unsafe.Add(a, uint32(dp)+124))
	if aTd != 0 {
		goto ff
	}
	if b2 == 3082 {
		goto ff
	}
	switch b2 - 100 {
	case 0:
		goto Hv
	case 1:
		goto Hw
	default:
	}
	if b2 == 516 {
		hj = 9088135
		goto ac
	}
	Wn = 8590136
	y8 = b2 & 255
	if 28 < uint32(y8) {
		hj = Wn
		goto ac
	}
	if int32(1)<<(uint(y8)%32)&21037060 != 0 {
		hj = Wn
		goto ac
	}
	aTe = *(*int32)(unsafe.Add(a, uint32(y8<<2)+uint32(_consts[74])))
	hj = aTe
ac:
	*(*int32)(unsafe.Add(a, uint32(ey))) = hj
	Fn19986(m, dp, 8580673, ey)
	a = m.M
	aTf = m.ExcPending
	if aTf != 0 {
		goto a
	}
ff:
	*(*int32)(unsafe.Add(a, uint32(dp)+36)) = b2
	if b2 == 3082 {
		goto fg
	}
	if b2&251 != 10 {
		goto fg
	}
	Wo = *(*int32)(unsafe.Add(a, uint32(aQ)))
	Wp = *(*int32)(unsafe.Add(a, uint32(Wo)+68))
	if Wp != 0 {
		goto Hx
	}
	Wr = 0
Hy:
	*(*int32)(unsafe.Add(a, uint32(aQ)+76)) = Wr
fg:
	Fn20308(m, dp, b2, Wg, Wj)
	a = m.M
	aTi = m.ExcPending
	if aTi != 0 {
		goto a
	}
	aTj = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+151)))
	if aTj == 2 {
		goto Hz
	}
HA:
	if b2 != 11 {
		goto HB
	}
	aTt = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+85)))
	if aTt != 0 {
		goto z
	}
	aXm = *(*int64)(unsafe.Add(a, uint32(aQ)+32))
	*(*int64)(unsafe.Add(a, uint32(aQ)+32)) = aXm | 8589934592
z:
	y9 = 1
	Wx = hi & 255
	if Wx == 0 {
		goto HC
	}
	Wy = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	Wz = 4
	WA = *(*int32)(unsafe.Add(a, uint32(Wy+Wx<<(uint(Wz)%32)-Wz)))
	aTu = int32(*(*uint16)(unsafe.Add(a, uint32(WA)+78)))
	WB = 8
	aTv = aTu | WB
	*(*uint16)(unsafe.Add(a, uint32(WA)+78)) = uint16(aTv)
	aTw = *(*int32)(unsafe.Add(a, uint32(aQ)+24))
	*(*int32)(unsafe.Add(a, uint32(aQ)+24)) = aTw & -17
	WC = *(*int32)(unsafe.Add(a, uint32(Wy)+28))
	aTx = int32(*(*uint16)(unsafe.Add(a, uint32(WC)+78)))
	aTy = aTx | WB
	*(*uint16)(unsafe.Add(a, uint32(WC)+78)) = uint16(aTy)
	aTz = *(*int32)(unsafe.Add(a, uint32(aQ)+56))
	if aTz != 0 {
		jP = y9
		jZ = eF
		jQ = hi
		goto ad
	}
	WD = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	if WD <= 0 {
		jP = y9
		jZ = eF
		jQ = hi
		goto ad
	}
	za = 12
	WE = 0
	WF = WD
HD:
	aTA = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	WG = *(*int32)(unsafe.Add(a, uint32(aTA+za)))
	aTB = int32(*(*uint8)(unsafe.Add(a, uint32(WG)+78)))
	if aTB&8 != 0 {
		goto HE
	}
	zb = WF
HF:
	WH = 1
	WI = WE + WH
	if WI < zb {
		za = za + 16
		WE = WI
		WF = zb
		goto HD
	}
	jP = WH
	jZ = eF
	jQ = hi
	goto ad
Hw:
	hj = 8839872
	goto ac
Hv:
	hj = 8839561
	goto ac
Hx:
	Wq = 0
	aTg = m.T0[Wp].(func(*base.Module, int32, int32, int32) int32)(m, Wo, Wq, Wq)
	a = m.M
	aTh = m.ExcPending
	if aTh != 0 {
		goto a
	}
	Wr = aTg
	goto Hy
Hz:
	aTk = Fn20048(m, dp)
	a = m.M
	aTl = m.ExcPending
	if aTl != 0 {
		goto a
	}
	goto HA
HB:
	if b2 != 3082 {
		goto z
	}
	aTm = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+87)))
	if aTm != 0 {
		goto z
	}
	aTn = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+88)))
	if aTn != 0 {
		goto z
	}
	aTo = 1
	*(*uint8)(unsafe.Add(a, uint32(aQ)+87)) = uint8(aTo)
	aTp = *(*int32)(unsafe.Add(a, uint32(aQ)+200))
	if 0 < aTp {
		goto HG
	}
HH:
	Ws = 0
	*(*uint16)(unsafe.Add(a, uint32(aQ)+308)) = uint16(Ws)
	aTq = *(*int32)(unsafe.Add(a, uint32(aQ)+304))
	*(*int32)(unsafe.Add(a, uint32(aQ)+304)) = aTq + 1
	Wt = *(*int32)(unsafe.Add(a, uint32(aQ)+268))
	if Wt == Ws {
		goto z
	}
	Fn19984(m, Wt, 8397351, 0)
	a = m.M
	aTr = m.ExcPending
	if aTr != 0 {
		goto a
	}
	Wu = *(*int32)(unsafe.Add(a, uint32(aQ)+268))
	*(*int32)(unsafe.Add(a, uint32(Wu)+12)) = 7
	Wv = *(*int32)(unsafe.Add(a, uint32(Wu)+168))
	if Wv == 0 {
		goto z
	}
	jO = Wv
HI:
	*(*int32)(unsafe.Add(a, uint32(jO)+12)) = 7
	aTs = *(*int32)(unsafe.Add(a, uint32(jO)+40))
	*(*int32)(unsafe.Add(a, uint32(jO)+40)) = aTs + 1
	Ww = *(*int32)(unsafe.Add(a, uint32(jO)+168))
	if Ww != 0 {
		jO = Ww
		goto HI
	}
	goto z
HG:
	*(*int32)(unsafe.Add(a, uint32(aQ)+296)) = 1
	goto HH
HC:
	jP = y9
	jZ = eF
	jQ = 0
	goto ad
HE:
	Fn20020(m, WG)
	a = m.M
	aTC = m.ExcPending
	if aTC != 0 {
		goto a
	}
	aTD = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	zb = aTD
	goto HF
}
func Fn27820(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, Z, B, e, C, f, D, E, g, F, c, r, G, s, H, I int32
	var J, t, u, K, v, L, k, N, b, l, n, aa, w, O, o, x int32
	var P, Q, y, d, z, h, R, A, S, T, p, q, U, V, ab, W int32
	var X, ac, Y, i int32
	j = 0
	Z = *(*int32)(unsafe.Add(a, _consts[75]))
	if Z == -1 {
		goto h
	}
i:
	if l0&3 == 0 {
		c = l0
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if B == 0 {
		goto j
	}
	if B != 61 {
		goto k
	}
	l = l0
e:
	if l0 == l {
		goto l
	}
	n = l - l0
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0+n))))
	if aa != 0 {
		i = j
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[75]))
	if w == 0 {
		i = j
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if O == 0 {
		i = j
		goto c
	}
	o = O
	x = w + 4
m:
	if n == 0 {
		goto n
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if P == 0 {
		goto o
	}
	Q = 1
	y = l0 + Q
	d = o
	z = n - Q
	h = P
p:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if h != R {
		p = d
		q = h
		goto d
	}
	if R == 0 {
		p = d
		q = h
		goto d
	}
	if z == 0 {
		p = d
		q = h
		goto d
	}
	A = 1
	S = d + A
	T = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if T != 0 {
		y = y + A
		d = S
		z = z - A
		h = T
		goto p
	}
	p = S
	q = 0
d:
	U = p
	V = q
q:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	W = V - ab
r:
	if W == 0 {
		goto s
	}
f:
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	if Y != 0 {
		o = Y
		x = x + 4
		goto m
	}
	i = j
c:
	return i
h:
	Fn27801(m)
	a = m.M
	goto i
a:
	l = b
	goto e
b:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	G = -2139062144
	if (16843008-r|r)&G != G {
		v = c
		goto g
	}
	s = c
	H = r
t:
	I = H ^ 1027423549
	J = -2139062144
	if (16843008-I|I)&J != J {
		v = s
		goto g
	}
	t = s + 4
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	K = -2139062144
	if (16843008-u|u)&K == K {
		s = t
		H = u
		goto t
	}
	v = t
g:
	L = v - 1
u:
	k = L + 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if N == 0 {
		b = k
		goto a
	}
	if N != 61 {
		L = k
		goto u
	}
	b = k
	goto a
k:
	e = l0 + 1
	if e&3 == 0 {
		goto v
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if C == 0 {
		b = e
		goto a
	}
	if C == 61 {
		b = e
		goto a
	}
	f = l0 + 2
	if f&3 == 0 {
		goto w
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if D == 0 {
		b = f
		goto a
	}
	if D == 61 {
		b = f
		goto a
	}
	E = 3
	g = l0 + E
	if g&E == 0 {
		goto x
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if F == 0 {
		b = g
		goto a
	}
	if F == 61 {
		b = g
		goto a
	}
	c = l0 + 4
	goto b
j:
	l = l0
	goto e
v:
	c = e
	goto b
w:
	c = f
	goto b
x:
	c = g
	goto b
l:
	return 0
y:
	i = X + 1
	goto c
n:
	W = 0
	goto r
o:
	U = o
	V = 0
	goto q
s:
	X = o + n
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if ac == 61 {
		goto y
	}
	goto f
	goto f
}
