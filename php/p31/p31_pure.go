//go:build !arm64 && !amd64

package p31

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p30"
	"unsafe"
)

func Fn2096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ub, uc, aY, ud, ue, uf, dc, ug, uh, fJ, ui, kL, uj, uk, fK int32
	var kM, ul, kN, um, un, kO, uo, kP, fL, fM, up, fN, kQ, fO, fP, uq int32
	var ur, bW, ap, kR, kS, fQ, us, P, ut, uu, uv, uw, ux, uy, uz, uA int32
	var uB, uC, uD, aq, uE, kT, uF, fR, fS, kU, fT, uG, uH, aZ, fU, kV int32
	var ar, uI, uJ, kW, uK, uL, kX, uM, uN, kY, uO, uP, kZ, k0, k1, k2 int32
	var k3, uQ, k4, k5, fV, k6, b, uR, uS, uT, uU, ad, k7, dd, fW, k8 int32
	var uV, fX, fY, fZ, f0, k9, de, df, la, lb, lc, uW, dg, a0, dh, f1 int32
	var di, ld, le, lf, lg, uX, dj, uY, f2, uZ, u0, u1, lh, f3, li, lj int32
	var lk, a1, as, bX, ll, dk, u2, dl, dm, u3, dn, u4, do, u5, dp, bY int32
	var u6, bZ, a2, dq, lm, ln, u7, u8, u9, va, f4, lo, lp, lq, dr, lr int32
	var ls, lt, lu, lv, lw, lx, ly, lz, lA, f5, f6, lB, vb, a3, lC, lD int32
	var lE, vc, lF, vd, at, lG, ds, ve, lH, vf, lI, vg, lJ, vh, lK, dt int32
	var lL, lM, lN, du, lO, f7, f8, dv, b0, f9, b1, au, av, lP, dw, vi int32
	var lQ, vj, lR, vk, lS, vl, b2, lT, aw, lU, dx, vm, lV, vn, lW, vo int32
	var lX, vp, b3, lY, lZ, ga, vq, l4, gb, l5, gc, vr, vs, vt, a4, vu int32
	var b4, a5, a6, b5, gd, dy, l6, ge, vv, l7, vw, l8, l9, ma, vx, b6 int32
	var dz, dA, vy, a7, gf, aD, mb, mc, vz, md, me, mf, mg, vA, mh, mi int32
	var mj, mk, ml, vB, mm, mn, mo, mp, mq, vC, mr, ms, mt, X, Y, mu int32
	var vD, vE, mv, vF, vG, vH, vI, vJ, vK, mw, gg, b7, mx, dB, vL, vM int32
	var vN, vO, my, gh, v, ae, a8, gi, gj, gk, Z, dC, dD, b8, gl, mz int32
	var mA, gm, mB, dE, vP, gn, gp, gq, gr, gs, b9, a9, ba, mC, dF, dG int32
	var dH, dI, vQ, ca, vR, cb, vS, cc, vT, gt, mD, mE, mF, gu, mG, ax int32
	var dJ, aa, vU, vV, vW, vX, vY, vZ, v0, v1, v2, mH, mI, mJ, dK, mK int32
	var gv, mL, mM, af, mN, mO, mP, cd, gw, mQ, bb, mR, mS, mT, gx, gy int32
	var gz, mU, bc, mV, v3, v4, bd, v5, v6, dL, mW, ce, dM, v7, mX, v8 int32
	var v9, wa, mY, mZ, wb, m0, dN, dO, wc, wd, dP, cf, gA, dQ, m1, m2 int32
	var m3, gB, cg, m4, m5, gC, ag, ch, ci, gD, cj, ck, we, gE, m6, wf int32
	var m7, m8, m9, na, gF, wg, nb, nc, dR, wh, nd, ne, gG, wi, ab, aE int32
	var be, cl, wj, gH, nf, wk, ng, nh, ni, nj, gI, wl, nk, nl, dS, wm int32
	var nm, nn, gJ, wn, cm, aF, bf, no, np, nq, nr, ns, wo, gK, nt, nu int32
	var wp, wq, r, bg, dT, cn, gL, nv, nw, wr, ws, wt, nx, ny, wu, nz int32
	var dU, gM, nA, nB, gN, gO, nC, wv, ww, wx, wy, wz, wA, dV, nD, wB int32
	var gP, nE, nF, nG, wC, nH, gQ, nI, wD, wE, wF, nJ, wG, wH, wI, nK int32
	var wJ, nL, dW, nM, nN, wK, wL, wM, wN, nO, wO, nP, wP, wQ, dX, co int32
	var nQ, cp, wR, nR, wS, nS, wT, wU, nT, wV, nU, wW, B, cq, aG, nV int32
	var w, wX, gR, c, wY, gS, nW, wZ, nX, w0, w1, s, w2, dY, dZ, d0 int32
	var gT, nY, nZ, n0, n1, gU, gV, d1, d2, n2, gW, n3, w3, gX, gY, w4 int32
	var d, w5, i, w6, w7, w8, w9, xa, xb, xc, xd, xe, xf, xg, xh, xi int32
	var xj, xk, xl, xm, xn, xo, xp, xq, xr, xs, xt, xu, xv, xw, xx, xy int32
	var xz, xA, n4, n5, xB, n6, gZ, xC, g0, n7, d3, n8, xD, n9, oa, g1 int32
	var ob, oc, od, oe, xE, xF, q, xG, L, C, ah, aH, aI, cr, g2, bh int32
	var xH, d4, g3, of, xI, og, G, bi, xJ, d5, g4, oh, xK, oi, Q, bj int32
	var d6, xL, g5, oj, xM, ok, R, bk, d7, xN, g6, ol, xO, om, ay, bl int32
	var d8, xP, g7, on, xQ, oo, ai, bm, d9, xR, g8, op, xS, oq, ea, or int32
	var os, ot, ou, ov, ow, ox, oy, g9, eb, xT, ec, ed, oz, ha, oA, oB int32
	var oC, oD, oE, oF, xU, oG, oH, oI, oJ, hb, bn, oK, oL, xV, ee, xW int32
	var oM, xX, xY, oN, oO, ef, hc, oP, oQ, aj, eg, hd, oR, eh, oS, ac int32
	var oT, cs, ei, ej, ek, el, xZ, ct, x0, cu, x1, cv, x2, he, oU, oV int32
	var oW, em, oX, oY, oZ, o0, o1, o2, en, o3, cw, eo, x3, o4, hf, o5 int32
	var o6, o7, az, hg, ep, o8, hh, x4, o9, pa, hi, eq, pb, hj, x5, pc int32
	var pd, er, hk, pe, pf, es, hl, pg, x6, x7, ph, p, t, hm, hn, ho int32
	var hp, hq, hr, hs, ht, pi, pj, pk, pl, pm, N, D, ak, aJ, aK, cx int32
	var hu, bo, x8, et, hv, pn, x9, po, H, bp, ya, eu, hw, pp, yb, pq int32
	var S, bq, ev, yc, hx, pr, yd, ps, T, br, ew, ye, hy, pt, yf, pu int32
	var aA, bs, ex, yg, hz, pv, yh, pw, al, bt, ey, yi, hA, px, yj, py int32
	var ez, pz, pA, pB, pC, pD, pE, pF, pG, hB, eA, yk, eB, eC, pH, hC int32
	var pI, pJ, pK, pL, pM, pN, yl, pO, pP, pQ, pR, hD, bu, pS, pT, ym int32
	var eD, yn, pU, yo, yp, pV, pW, eE, hE, pX, O, E, am, aL, aM, cy int32
	var hF, bv, yq, eF, hG, pY, yr, pZ, I, bw, ys, eG, hH, p0, yt, p1 int32
	var U, bx, eH, yu, hI, p2, yv, p3, V, by, eI, yw, hJ, p4, yx, p5 int32
	var aB, bz, eJ, yy, hK, p6, yz, p7, an, bA, eK, yA, hL, p8, yB, p9 int32
	var eL, qa, qb, qc, qd, qe, qf, qg, qh, hM, eM, yC, eN, eO, qi, hN int32
	var qj, qk, ql, qm, qn, qo, yD, qp, qq, qr, qs, hO, bB, qt, qu, yE int32
	var eP, yF, qv, yG, yH, qw, qx, eQ, hP, qy, hQ, qz, cz, qA, qB, hR int32
	var hS, yI, bC, bD, qC, qD, qE, aN, hT, eR, qF, eS, hU, hV, hW, cA int32
	var hX, yJ, hY, cB, cC, cD, cE, cF, qG, hZ, h0, cG, qH, qI, qJ, qK int32
	var h1, qL, h2, h3, h4, h5, h6, eT, eU, h7, h8, h9, qM, cH, ia, ib int32
	var ic, id, cI, ie, ig, ih, ii, qN, eV, eW, eX, eY, aO, ij, ik, il int32
	var qO, im, yK, yL, yM, qP, in, qQ, qR, qS, qT, qU, eZ, yN, yO, yP int32
	var yQ, x, e0, u, F, j, yR, k, l, yS, yT, yU, yV, yW, yX, yY int32
	var yZ, y0, y1, y2, y3, y4, y5, y6, y7, y8, y9, za, zb, zc, zd, ze int32
	var zf, zg, zh, zi, zj, zk, zl, zm, zn, qV, qW, io, zo, e1, qX, qY int32
	var ip, qZ, zp, q0, zq, q1, zr, zs, zt, q2, q3, iq, ir, is, it, ao int32
	var iu, iv, iw, ix, iy, aP, iz, iA, iB, iC, e2, q4, iD, e3, q5, zu int32
	var q6, e4, zv, zw, q7, q8, iE, iF, iG, iH, zx, q9, zy, ra, zz, rb int32
	var rc, iI, iJ, rd, e5, re, rf, zA, zB, rg, rh, iK, iL, iM, ri, rj int32
	var iN, zC, J, rk, rl, iO, rm, bE, rn, ro, bF, rp, bG, zD, cJ, rq int32
	var cK, iP, cL, cM, cN, iQ, iR, rr, bH, rs, rt, ru, cO, iS, rv, bI int32
	var rw, rx, ry, cP, iT, rz, bJ, rA, rB, rC, iU, iV, rD, rE, cQ, rF int32
	var rG, e6, e7, e8, e9, zE, fa, zF, rH, zG, fb, iW, iX, fc, zH, cR int32
	var iY, fd, rI, iZ, y, i0, zI, i1, i2, fe, ff, fg, zJ, rJ, i3, rK int32
	var rL, rM, rN, rO, rP, aQ, i4, cS, i5, i6, i7, i8, i9, fh, zK, ja int32
	var rQ, zL, jb, rR, zM, rS, rT, zN, rU, jc, rV, rW, aR, jd, cT, je int32
	var jf, jg, jh, ji, fi, zO, jj, rX, zP, jk, rY, zQ, rZ, r0, zR, r1 int32
	var jl, r2, r3, aS, jm, bK, jn, cU, jo, jp, jq, zS, jr, r4, zT, js int32
	var r5, zU, r6, r7, zV, r8, r9, sa, aT, jt, bL, ju, cV, jv, jw, jx int32
	var zW, jy, sb, zX, jz, sc, zY, sd, se, zZ, sf, sg, e, jA, z0, n int32
	var z1, g, z2, z3, z4, z5, z6, z7, z8, sh, z9, Aa, Ab, Ac, Ad, Ae int32
	var Af, Ag, Ah, Ai, Aj, Ak, Al, Am, An, Ao, Ap, Aq, Ar, As, At, Au int32
	var Av, Aw, si, Ax, Ay, Az, AA, AB, AC, AD, AE, AF, AG, AH, AI, AJ int32
	var AK, AL, AM, AN, AO, AP, AQ, AR, AS, AT, AU, AV, AW, AX, AY, AZ int32
	var A0, A1, A2, sj, A3, sk, sl, jB, A4, fj, jC, A5, A6, fk, A7, A8 int32
	var fl, A9, jD, jE, sm, sn, jF, jG, so, jH, sp, sq, sr, jI, ss, st int32
	var su, sv, fm, sw, sx, sy, sz, sA, Ba, jJ, sB, Bb, Bc, Bd, Be, sC int32
	var jK, jL, fn, sD, Bf, sE, jM, Bg, fo, jN, sF, sG, jO, Bh, K, sH int32
	var sI, jP, sJ, bM, sK, sL, bN, sM, bO, Bi, cW, sN, cX, jQ, cY, cZ int32
	var c0, jR, jS, sO, bP, sP, sQ, sR, c1, jT, sS, bQ, sT, sU, sV, c2 int32
	var jU, sW, bR, sX, sY, sZ, jV, jW, s0, s1, c3, s2, s3, fp, fq, fr int32
	var fs, Bj, ft, Bk, s4, Bl, fu, jX, jY, fv, Bm, c4, jZ, fw, s5, j0 int32
	var z, j1, Bn, j2, j3, fx, fy, fz, Bo, s6, j4, s7, s8, s9, ta, tb int32
	var tc, aU, j5, c5, j6, j7, j8, j9, ka, fA, Bp, kb, td, Bq, kc, te int32
	var Br, tf, tg, Bs, th, kd, ti, tj, aV, ke, c6, kf, kg, kh, ki, kj int32
	var fB, Bt, kk, tk, Bu, kl, tl, Bv, tm, tn, Bw, to, km, tp, tq, aW int32
	var kn, bS, ko, c7, kp, kq, kr, Bx, ks, tr, By, kt, ts, Bz, tt, tu int32
	var BA, tv, tw, tx, aX, ku, bT, kv, c8, kw, kx, ky, BB, kz, ty, BC int32
	var kA, tz, BD, tA, tB, BE, tC, tD, f, kB, BF, o, BG, h, BH, BI int32
	var BJ, BK, BL, BM, BN, tE, BO, BP, BQ, BR, BS, BT, BU, BV, BW, BX int32
	var BY, BZ, B0, B1, B2, B3, B4, B5, B6, B7, B8, B9, Ca, Cb, tF, Cc int32
	var Cd, Ce, Cf, Cg, Ch, Ci, Cj, Ck, Cl, Cm, Cn, Co, Cp, Cq, Cr, Cs int32
	var Ct, Cu, Cv, Cw, Cx, Cy, Cz, CA, CB, CC, CD, CE, CF, CG, CH, tG int32
	var CI, tH, tI, kC, tJ, tK, tL, tM, fC, CJ, kD, tN, CK, CL, CM, tO int32
	var CN, CO, CP, c9, bU, W, aC, CQ, tP, tQ, tR, kE, tS, tT, CR, tU int32
	var CS, CT, kF, tV, CU, tW, CV, CW, fD, fE, da, kG, CX, fF, bV, kH int32
	var CY, tX, CZ, tY, tZ, C0, kI, db, t0, C1, t1, C2, C3, t2 int32
	var t3, kJ, kK, t4, t5, t6, t7, t8 float64
	var fG, t9, ua, fH, fI int64
	_, _, _, _, _, _, _, _, _, _, _, _ = vP, vQ, vR, vS, vT, xZ, x0, x1, x2, x3, x4, x5
	A = 0
	if l3 != 0 {
		goto V
	}
	ue = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0])))
	if ue != 0 {
		goto W
	}
	return 1
o:
	return t2
f:
	t0 = *(*int32)(unsafe.Add(a, uint32(db)+4))
	if t0 != 0 {
		goto X
	}
Y:
	t1 = *(*int32)(unsafe.Add(a, uint32(db)+16))
	if t1 != 0 {
		goto Z
	}
p:
	Fn9443(m, db)
	a = m.M
	C3 = m.ExcPending
	if C3 != 0 {
		goto a
	}
	t2 = kI
	goto o
g:
	kH = 0
aa:
	CY = *(*int32)(unsafe.Add(a, uint32(bV)))
	tX = *(*int32)(unsafe.Add(a, uint32(CY+kH)))
	if tX != 0 {
		goto ab
	}
ac:
	tY = kH + 4
	if tY != 128 {
		kH = tY
		goto aa
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if tZ == 0 {
		kI = fF
		db = bV
		goto f
	}
	Fn9443(m, tZ)
	a = m.M
	C0 = m.ExcPending
	if C0 != 0 {
		goto a
	}
	kI = fF
	db = bV
	goto f
q:
	if da == 0 {
		goto ad
	}
	kG = 0
	CX = *(*int32)(unsafe.Add(a, uint32(da)))
	if CX == kG {
		kI = kG
		db = da
		goto f
	}
	fF = kG
	bV = da
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(fD))) = 0
	da = fE
	goto q
b:
	CQ = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[0])))
	if CQ == 0 {
		da = aC
		goto q
	}
	if bU == 0 {
		goto ae
	}
	Fn2113(m, W)
	a = m.M
	CW = m.ExcPending
	if CW != 0 {
		goto a
	}
	fD = bU
	fE = aC
	goto d
r:
	w = Fn9503(m, 20, 1)
	a = m.M
	wX = m.ExcPending
	if wX != 0 {
		goto a
	}
	if w == 0 {
		goto af
	}
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = gR
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = gR
	c = Fn9502(m, 128)
	a = m.M
	wY = m.ExcPending
	if wY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	gS = gR
ag:
	nW = Fn9502(m, 4096)
	a = m.M
	wZ = m.ExcPending
	if wZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(gS+c))) = nW
	if nW == 0 {
		c9 = l0
		bU = l3
		W = B
		aC = w
		goto b
	}
	nX = gS + 4
	if nX != 128 {
		gS = nX
		goto ag
	}
	w0 = Fn9502(m, 6)
	a = m.M
	w1 = m.ExcPending
	if w1 != 0 {
		goto a
	}
	s = Fn9502(m, 2044)
	a = m.M
	w2 = m.ExcPending
	if w2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = s
	if s != 0 {
		goto ah
	}
ai:
	w3 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gX = w3*6 + 12
	gY = Fn2145(m, w0, gX)
	a = m.M
	w4 = m.ExcPending
	if w4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = gY
	if gY == 0 {
		c9 = l0
		bU = l3
		W = B
		aC = w
		goto b
	}
	if gX != 0 {
		goto aj
	}
ak:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = d
	w5 = *(*int32)(unsafe.Add(a, uint32(c)))
	i = 4096
	base.MemoryFill(m, w5, d, i)
	w6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryFill(m, w6, d, i)
	w7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	base.MemoryFill(m, w7, d, i)
	w8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryFill(m, w8, d, i)
	w9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryFill(m, w9, d, i)
	xa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	base.MemoryFill(m, xa, d, i)
	xb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	base.MemoryFill(m, xb, d, i)
	xc = *(*int32)(unsafe.Add(a, uint32(c)+28))
	base.MemoryFill(m, xc, d, i)
	xd = *(*int32)(unsafe.Add(a, uint32(c)+32))
	base.MemoryFill(m, xd, d, i)
	xe = *(*int32)(unsafe.Add(a, uint32(c)+36))
	base.MemoryFill(m, xe, d, i)
	xf = *(*int32)(unsafe.Add(a, uint32(c)+40))
	base.MemoryFill(m, xf, d, i)
	xg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	base.MemoryFill(m, xg, d, i)
	xh = *(*int32)(unsafe.Add(a, uint32(c)+48))
	base.MemoryFill(m, xh, d, i)
	xi = *(*int32)(unsafe.Add(a, uint32(c)+52))
	base.MemoryFill(m, xi, d, i)
	xj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	base.MemoryFill(m, xj, d, i)
	xk = *(*int32)(unsafe.Add(a, uint32(c)+60))
	base.MemoryFill(m, xk, d, i)
	xl = *(*int32)(unsafe.Add(a, uint32(c)+64))
	base.MemoryFill(m, xl, d, i)
	xm = *(*int32)(unsafe.Add(a, uint32(c)+68))
	base.MemoryFill(m, xm, d, i)
	xn = *(*int32)(unsafe.Add(a, uint32(c)+72))
	base.MemoryFill(m, xn, d, i)
	xo = *(*int32)(unsafe.Add(a, uint32(c)+76))
	base.MemoryFill(m, xo, d, i)
	xp = *(*int32)(unsafe.Add(a, uint32(c)+80))
	base.MemoryFill(m, xp, d, i)
	xq = *(*int32)(unsafe.Add(a, uint32(c)+84))
	base.MemoryFill(m, xq, d, i)
	xr = *(*int32)(unsafe.Add(a, uint32(c)+88))
	base.MemoryFill(m, xr, d, i)
	xs = *(*int32)(unsafe.Add(a, uint32(c)+92))
	base.MemoryFill(m, xs, d, i)
	xt = *(*int32)(unsafe.Add(a, uint32(c)+96))
	base.MemoryFill(m, xt, d, i)
	xu = *(*int32)(unsafe.Add(a, uint32(c)+100))
	base.MemoryFill(m, xu, d, i)
	xv = *(*int32)(unsafe.Add(a, uint32(c)+104))
	base.MemoryFill(m, xv, d, i)
	xw = *(*int32)(unsafe.Add(a, uint32(c)+108))
	base.MemoryFill(m, xw, d, i)
	xx = *(*int32)(unsafe.Add(a, uint32(c)+112))
	base.MemoryFill(m, xx, d, i)
	xy = *(*int32)(unsafe.Add(a, uint32(c)+116))
	base.MemoryFill(m, xy, d, i)
	xz = *(*int32)(unsafe.Add(a, uint32(c)+120))
	base.MemoryFill(m, xz, d, i)
	xA = *(*int32)(unsafe.Add(a, uint32(c)+124))
	base.MemoryFill(m, xA, d, i)
	n4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n4 <= d {
		goto s
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n5 <= 0 {
		goto s
	}
	xB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[1])))
	n6 = *(*int32)(unsafe.Add(a, uint32(cq)))
	gZ = 0
al:
	xC = *(*int32)(unsafe.Add(a, uint32(xB+gZ<<2)))
	g0 = xC
	n7 = n5 + 1
am:
	d3 = *(*int32)(unsafe.Add(a, uint32(g0)))
	n8 = 0
	if base.B2i32(d3 == n6)&base.B2i32(n8 <= n6) == n8 {
		goto an
	}
ao:
	oc = 1
	od = n7 - oc
	if oc < od {
		g0 = g0 + 4
		n7 = od
		goto am
	}
	oe = gZ + 1
	if oe != n4 {
		gZ = oe
		goto al
	}
s:
	xE = Fn2089(m, aG, 32)
	a = m.M
	xF = m.ExcPending
	if xF != 0 {
		goto a
	}
	if xE != 0 {
		x = l0
		e0 = l3
		u = B
		F = w
		goto t
	}
	q = Fn9502(m, aG<<5)
	a = m.M
	xG = m.ExcPending
	if xG != 0 {
		goto a
	}
	if q == 0 {
		x = l0
		e0 = l3
		u = B
		F = w
		goto t
	}
	ua = 133143986176
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = ua
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 270582939648
	*(*int64)(unsafe.Add(a, uint32(q))) = ua
	L = *(*int32)(unsafe.Add(a, uint32(q)+20))
	C = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	cr = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if g2 < cr {
		goto ap
	}
aq:
	G = g2
ar:
	if G < cr {
		goto as
	}
at:
	Q = cr
au:
	if aH < ah {
		goto av
	}
aw:
	R = aH
ax:
	if R < ah {
		goto ay
	}
az:
	ay = ah
aA:
	if C < L {
		goto aB
	}
aC:
	ai = C
aD:
	if ai < L {
		goto aE
	}
aF:
	ea = L
aG:
	or = (ay - R) * 12
	os = (Q - G) << 4
	ot = ea - ai
	ou = ot << 3
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = or*or + os*os + ou*ou
	ov = 0
	if G <= Q {
		goto aH
	}
	oP = ov
aI:
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = oP
	oQ = 1
	if aG < 2 {
		cz = oQ
		goto u
	}
	aj = oQ
	eg = 0
	hd = 1
aJ:
	if aj<<1 <= aG {
		goto aK
	}
	eh = 0
	if 3 <= uint32(eg) {
		goto aL
	}
	oZ = q
	o0 = eh
	o1 = eh
aM:
	o2 = hd & 3
	en = oZ
	o3 = o0
	cw = o1
aN:
	eo = *(*int32)(unsafe.Add(a, uint32(en+24)))
	x3 = base.B2i32(cw < eo)
	if cw < eo {
		goto aO
	}
	o4 = cw
aP:
	if cw < eo {
		goto aQ
	}
	hf = o3
aR:
	o5 = o2 - 1
	if o5 != 0 {
		o2 = o5
		en = en + 32
		o3 = hf
		cw = o4
		goto aN
	}
	p = hf
e:
	if p == 0 {
		cz = aj
		goto u
	}
	t = q + aj<<5
	hm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(t))) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = hr
	hs = (hm - hp) << 4
	ht = (hn - hq) * 12
	if ht < hs {
		goto aS
	}
	pi = ht
aT:
	if pi < (ho-hr)<<3 {
		goto aU
	}
	pj = base.B2i32(hs <= ht)
aV:
	switch pj - 1 {
	case 0:
		goto aW
	case 1:
		goto aX
	default:
	}
	pk = base.I32_div_s(hm+hp, int32(2))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = pk
	*(*int32)(unsafe.Add(a, uint32(t))) = pk + 1
v:
	N = *(*int32)(unsafe.Add(a, uint32(p)+20))
	D = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	cx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(p)))
	if hu < cx {
		goto aY
	}
aZ:
	H = hu
a0:
	if H < cx {
		goto a1
	}
a2:
	S = cx
a3:
	if aJ < ak {
		goto a4
	}
a5:
	T = aJ
a6:
	if T < ak {
		goto a7
	}
a8:
	aA = ak
a9:
	if D < N {
		goto ba
	}
bb:
	al = D
bc:
	if al < N {
		goto bd
	}
be:
	ez = N
bf:
	pz = (aA - T) * 12
	pA = (S - H) << 4
	pB = ez - al
	pC = pB << 3
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = pz*pz + pA*pA + pC*pC
	pD = 0
	if H <= S {
		goto bg
	}
	pX = pD
bh:
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = pX
	O = *(*int32)(unsafe.Add(a, uint32(t)+20))
	E = *(*int32)(unsafe.Add(a, uint32(t)+16))
	am = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	cy = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(t)))
	if hF < cy {
		goto bi
	}
bj:
	I = hF
bk:
	if I < cy {
		goto bl
	}
bm:
	U = cy
bn:
	if aL < am {
		goto bo
	}
bp:
	V = aL
bq:
	if V < am {
		goto br
	}
bs:
	aB = am
bt:
	if E < O {
		goto bu
	}
bv:
	an = E
bw:
	if an < O {
		goto bx
	}
by:
	eL = O
bz:
	qa = (aB - V) * 12
	qb = (U - I) << 4
	qc = eL - an
	qd = qc << 3
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = qa*qa + qb*qb + qd*qd
	qe = 0
	if I <= U {
		goto bA
	}
	qy = qe
bB:
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = qy
	hQ = 1
	qz = aj + hQ
	if qz != aG {
		aj = qz
		eg = eg + hQ
		hd = hd + hQ
		goto aJ
	}
	cz = aG
u:
	qA = B + 3088
	qB = B + 2064
	hR = B + 1040
	hS = B + 16
	yI = *(*int32)(unsafe.Add(a, uint32(w)))
	bC = A
bC:
	bD = q + bC<<5
	qC = *(*int32)(unsafe.Add(a, uint32(bD)))
	qD = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if qD < qC {
		goto w
	}
	qE = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	hT = 1
	eR = *(*int32)(unsafe.Add(a, uint32(bD)+20))
	qF = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	eS = 0
	hU = eS
	hV = eS
	hW = eS
	cA = qC
	hX = eS
bD:
	if qE <= qF {
		goto bE
	}
	aO = hU
	ij = hV
	ik = hW
	il = hX
bF:
	if cA != qD {
		hU = aO
		hV = ij
		hW = ik
		cA = cA + 1
		hX = il
		goto bD
	}
	if aO == 0 {
		goto w
	}
	qO = bC << 2
	im = aO >> 1
	yK = base.I32_div_s(ik+im, aO)
	*(*int32)(unsafe.Add(a, uint32(hR+qO))) = yK
	yL = base.I32_div_s(im+il, aO)
	*(*int32)(unsafe.Add(a, uint32(qO+hS))) = yL
	yM = base.I32_div_s(im+ij, aO)
	qQ = yM
bG:
	qR = bC << 2
	*(*int32)(unsafe.Add(a, uint32(qA+qR))) = 0
	*(*int32)(unsafe.Add(a, uint32(qR+qB))) = qQ
	qS = bC + 1
	if qS != cz {
		bC = qS
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = cz
	qT = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 0 <= qT {
		goto bH
	}
bI:
	Fn9443(m, q)
	a = m.M
	yQ = m.ExcPending
	if yQ != 0 {
		goto a
	}
	x = l0
	e0 = l3
	u = B
	F = w
t:
	j = *(*int32)(unsafe.Add(a, uint32(F)))
	yR = *(*int32)(unsafe.Add(a, uint32(j)))
	k = 0
	l = 4096
	base.MemoryFill(m, yR, k, l)
	yS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	base.MemoryFill(m, yS, k, l)
	yT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	base.MemoryFill(m, yT, k, l)
	yU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	base.MemoryFill(m, yU, k, l)
	yV = *(*int32)(unsafe.Add(a, uint32(j)+16))
	base.MemoryFill(m, yV, k, l)
	yW = *(*int32)(unsafe.Add(a, uint32(j)+20))
	base.MemoryFill(m, yW, k, l)
	yX = *(*int32)(unsafe.Add(a, uint32(j)+24))
	base.MemoryFill(m, yX, k, l)
	yY = *(*int32)(unsafe.Add(a, uint32(j)+28))
	base.MemoryFill(m, yY, k, l)
	yZ = *(*int32)(unsafe.Add(a, uint32(j)+32))
	base.MemoryFill(m, yZ, k, l)
	y0 = *(*int32)(unsafe.Add(a, uint32(j)+36))
	base.MemoryFill(m, y0, k, l)
	y1 = *(*int32)(unsafe.Add(a, uint32(j)+40))
	base.MemoryFill(m, y1, k, l)
	y2 = *(*int32)(unsafe.Add(a, uint32(j)+44))
	base.MemoryFill(m, y2, k, l)
	y3 = *(*int32)(unsafe.Add(a, uint32(j)+48))
	base.MemoryFill(m, y3, k, l)
	y4 = *(*int32)(unsafe.Add(a, uint32(j)+52))
	base.MemoryFill(m, y4, k, l)
	y5 = *(*int32)(unsafe.Add(a, uint32(j)+56))
	base.MemoryFill(m, y5, k, l)
	y6 = *(*int32)(unsafe.Add(a, uint32(j)+60))
	base.MemoryFill(m, y6, k, l)
	y7 = *(*int32)(unsafe.Add(a, uint32(j)+64))
	base.MemoryFill(m, y7, k, l)
	y8 = *(*int32)(unsafe.Add(a, uint32(j)+68))
	base.MemoryFill(m, y8, k, l)
	y9 = *(*int32)(unsafe.Add(a, uint32(j)+72))
	base.MemoryFill(m, y9, k, l)
	za = *(*int32)(unsafe.Add(a, uint32(j)+76))
	base.MemoryFill(m, za, k, l)
	zb = *(*int32)(unsafe.Add(a, uint32(j)+80))
	base.MemoryFill(m, zb, k, l)
	zc = *(*int32)(unsafe.Add(a, uint32(j)+84))
	base.MemoryFill(m, zc, k, l)
	zd = *(*int32)(unsafe.Add(a, uint32(j)+88))
	base.MemoryFill(m, zd, k, l)
	ze = *(*int32)(unsafe.Add(a, uint32(j)+92))
	base.MemoryFill(m, ze, k, l)
	zf = *(*int32)(unsafe.Add(a, uint32(j)+96))
	base.MemoryFill(m, zf, k, l)
	zg = *(*int32)(unsafe.Add(a, uint32(j)+100))
	base.MemoryFill(m, zg, k, l)
	zh = *(*int32)(unsafe.Add(a, uint32(j)+104))
	base.MemoryFill(m, zh, k, l)
	zi = *(*int32)(unsafe.Add(a, uint32(j)+108))
	base.MemoryFill(m, zi, k, l)
	zj = *(*int32)(unsafe.Add(a, uint32(j)+112))
	base.MemoryFill(m, zj, k, l)
	zk = *(*int32)(unsafe.Add(a, uint32(j)+116))
	base.MemoryFill(m, zk, k, l)
	zl = *(*int32)(unsafe.Add(a, uint32(j)+120))
	base.MemoryFill(m, zl, k, l)
	zm = *(*int32)(unsafe.Add(a, uint32(j)+124))
	base.MemoryFill(m, zm, k, l)
	if l1 != 0 {
		goto bJ
	}
	sy = 0
	sz = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if sz <= sy {
		goto h
	}
	sA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if sA <= 0 {
		goto h
	}
	Ba = *(*int32)(unsafe.Add(a, uint32(F)))
	jJ = sy
bK:
	sB = jJ << 2
	Bb = *(*int32)(unsafe.Add(a, uint32(u)))
	Bc = *(*int32)(unsafe.Add(a, uint32(sB+Bb)))
	Bd = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[1])))
	Be = *(*int32)(unsafe.Add(a, uint32(Bd+sB)))
	sC = sA + 1
	jK = Bc
	jL = Be
bL:
	fn = *(*int32)(unsafe.Add(a, uint32(jL)))
	sD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[2])))
	if sD < 0 {
		goto x
	}
	if fn != sD {
		goto x
	}
	Bf = *(*int32)(unsafe.Add(a, uint32(u)+12))
	tI = Bf
bM:
	*(*uint8)(unsafe.Add(a, uint32(jK))) = uint8(tI)
	kC = 1
	tJ = sC - kC
	if kC < tJ {
		sC = tJ
		jK = jK + kC
		jL = jL + 4
		goto bL
	}
	tK = jJ + 1
	if tK != sz {
		jJ = tK
		goto bK
	}
h:
	if nV != 0 {
		goto bN
	}
bO:
	tM = 1
	if e0 != 0 {
		fF = tM
		bV = F
		goto g
	}
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[0]))) = fC
	CJ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if fC < CJ {
		goto bP
	}
bQ:
	CO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[1])))
	Fn9443(m, CO)
	a = m.M
	CP = m.ExcPending
	if CP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[1]))) = 0
	fF = tM
	bV = F
	goto g
i:
	if l3 != 0 {
		goto bR
	}
	nG = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0]))) = nG
	wC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if nG < wC {
		goto bS
	}
bT:
	wH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[1])))
	Fn9443(m, wH)
	a = m.M
	wI = m.ExcPending
	if wI != 0 {
		goto a
	}
	nK = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[1]))) = nK
	wJ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if nK < wJ {
		goto bU
	}
bV:
	nP = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0]))) = nP
	wP = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = wP
	wQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2]))) = wQ
	dX = nP
bW:
	co = l0 + dX
	nQ = 16
	cp = dX + r
	wR = *(*int32)(unsafe.Add(a, uint32(cp+nQ)))
	*(*int32)(unsafe.Add(a, uint32(co+nQ))) = wR
	nR = 1040
	wS = *(*int32)(unsafe.Add(a, uint32(cp+nR)))
	*(*int32)(unsafe.Add(a, uint32(co+nR))) = wS
	nS = 2064
	wT = *(*int32)(unsafe.Add(a, uint32(cp+nS)))
	*(*int32)(unsafe.Add(a, uint32(co+nS))) = wT
	wU = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[3]))) = wU
	nT = 3088
	wV = *(*int32)(unsafe.Add(a, uint32(cp+nT)))
	*(*int32)(unsafe.Add(a, uint32(co+nT))) = wV
	nU = dX + 4
	if nU != 1024 {
		dX = nU
		goto bW
	}
	Fn2113(m, r)
	a = m.M
	wW = m.ExcPending
	if wW != 0 {
		goto a
	}
	return 1
y:
	ny = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ny <= 0 {
		goto i
	}
	wu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nz = ny
	dU = wu
	gM = A
bX:
	if 0 < dU {
		goto bY
	}
	gP = nz
	nE = dU
bZ:
	nF = gM + 1
	if nF < gP {
		nz = gP
		dU = nE
		gM = nF
		goto bX
	}
	goto i
b0:
	wt = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0])))
	if wt == 0 {
		t2 = A
		goto o
	}
	fD = l0
	fE = A
	goto d
z:
	kS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[4])))
	if kS != 0 {
		goto b1
	}
	fQ = 2
b2:
	us = m.G0
	P = us - 1072
	m.G0 = P
	base.MemoryFill(m, P+48, int32(0), int32(1024))
	if uint32(ap-257) <= 4294967039 {
		goto b3
	}
	uu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	uv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	uw = Fn2089(m, uu, uv)
	a = m.M
	ux = m.ExcPending
	if ux != 0 {
		goto a
	}
	if uw != 0 {
		r = A
		goto c
	}
	uy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	uz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	uA = Fn2089(m, uy*uz, 4)
	a = m.M
	uB = m.ExcPending
	if uB != 0 {
		goto a
	}
	if uA != 0 {
		r = A
		goto c
	}
	uC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	uD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aq = Fn9502(m, uC*uD<<2)
	a = m.M
	uE = m.ExcPending
	if uE != 0 {
		goto a
	}
	if aq == 0 {
		r = A
		goto c
	}
	kT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < kT {
		goto b4
	}
b5:
	b = Fn9502(m, 8340)
	a = m.M
	uR = m.ExcPending
	if uR != 0 {
		goto a
	}
	if b == 0 {
		goto b6
	}
	uT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	uU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ad = b + 1040
	k7 = 0
	base.MemoryFill(m, ad, k7, int32(5120))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	if fQ <= k7 {
		goto b7
	}
	dd = fQ
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aq
	fW = uU * uT << 2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fW
	k8 = b + 7184
	uV = base.I32_div_u_s(int32(65536), ap)
	fX = 0
	fY = fX
	fZ = fX
	f0 = fX
	k9 = ap
b9:
	de = fZ + b
	df = base.I32_div_u_s(fY, ap)
	*(*int32)(unsafe.Add(a, uint32(de+1048))) = df
	*(*int32)(unsafe.Add(a, uint32(de+1052))) = df
	*(*int32)(unsafe.Add(a, uint32(de+1044))) = df
	*(*int32)(unsafe.Add(a, uint32(de+1040))) = df
	la = f0 + b
	*(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[6]))) = 0
	*(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[7]))) = uV
	lb = k9 - 1
	if lb != 0 {
		fY = fY + 4096
		fZ = fZ + 20
		f0 = f0 + 4
		k9 = lb
		goto b9
	}
	lc = 3
	uW = base.I32_div_s(dd-1, lc)
	*(*int32)(unsafe.Add(a, uint32(b))) = uW + 30
	dg = 785664
	a0 = lc
	dh = 512
	f1 = 0
ca:
	di = f1 + b
	ld = 261120
	*(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[8]))) = dg * a0 & ld
	le = 262144
	*(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[9]))) = le - dh*(a0-1)
	*(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[10]))) = (dg - 523776) * (a0 - 2) & ld
	*(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[11]))) = le - (dh-512)*(a0-3)
	lf = a0 + 4
	if lf != 35 {
		dg = dg + 1047552
		a0 = lf
		dh = dh + 1024
		f1 = f1 + 16
		goto ca
	}
	lg = 32
	*(*int32)(unsafe.Add(a, uint32(P)+32)) = lg
	Fn2109(m, 5, 9326112, P+lg)
	a = m.M
	uX = m.ExcPending
	if uX != 0 {
		goto a
	}
	dj = base.I32_div_s(fW, dd<<2)
	uY = base.I32_div_s(dj, int32(100))
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	uZ = base.I32_rem_s(f2, int32(499))
	if uZ != 0 {
		f3 = 1996
		goto A
	}
	u0 = base.I32_rem_s(f2, int32(491))
	if u0 != 0 {
		f3 = 1964
		goto A
	}
	u1 = base.I32_rem_s(f2, int32(487))
	if u1 != 0 {
		goto cb
	}
	lh = 2012
cc:
	f3 = lh
A:
	if dj <= 0 {
		goto cd
	}
	if uint32(dj+99) < 199 {
		goto ce
	}
	li = uY
cf:
	lj = aq + fW
	lk = b + 8212
	a1 = aq
	as = 1024
	bX = 32
	ll = A
	dk = 2048
cg:
	u2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+1)))
	dl = 4
	dm = u2 << (uint(dl) % 32)
	u3 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+3)))
	dn = u3 << (uint(dl) % 32)
	u4 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+2)))
	do = u4 << (uint(dl) % 32)
	u5 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	dp = u5 << (uint(dl) % 32)
	bY = 0
	u6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bY < u6 {
		goto ch
	}
	a3 = bY
	lC = bY
ci:
	lD = lC << 2
	lE = k8 + lD
	vc = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = vc - -64
	lF = lD + (b + 6160)
	vd = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = vd - 65536
	at = ad + a3*20
	lG = *(*int32)(unsafe.Add(a, uint32(at)))
	ds = -1024
	ve = base.I32_div_s((lG-dp)*as, ds)
	*(*int32)(unsafe.Add(a, uint32(at))) = ve + lG
	lH = *(*int32)(unsafe.Add(a, uint32(at)+4))
	vf = base.I32_div_s((lH-do)*as, ds)
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = vf + lH
	lI = *(*int32)(unsafe.Add(a, uint32(at)+8))
	vg = base.I32_div_s((lI-dn)*as, ds)
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = vg + lI
	lJ = *(*int32)(unsafe.Add(a, uint32(at)+12))
	vh = base.I32_div_s((lJ-dm)*as, ds)
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = vh + lJ
	if bX == 0 {
		goto B
	}
	lK = a3 - bX
	dt = lK | lK>>31
	lL = a3 + 1
	lM = a3 + bX
	lN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if lM < lN {
		goto cj
	}
	du = lN
ck:
	lO = base.B2i32(lL < du)
	f7 = a3 - 1
	if base.B2i32(lO == 0)&base.B2i32(f7 <= dt) != 0 {
		goto B
	}
	f8 = lO
	dv = lk
	b0 = f7
	f9 = base.B2i32(dt < f7)
	b1 = lL
C:
	au = *(*int32)(unsafe.Add(a, uint32(dv)))
	if f8&1 != 0 {
		goto cl
	}
	b2 = b1
cm:
	lT = dv + 4
	if f9&1 != 0 {
		goto cn
	}
	b3 = b0
co:
	lY = base.B2i32(dt < b3)
	lZ = base.B2i32(b2 < du)
	if b2 < du {
		f8 = lZ
		dv = lT
		b0 = b3
		f9 = lY
		b1 = b2
		goto C
	}
	if dt < b3 {
		f8 = lZ
		dv = lT
		b0 = b3
		f9 = lY
		b1 = b2
		goto C
	}
B:
	ga = a1 + f3
	if uint32(lj) <= uint32(ga) {
		goto cp
	}
	l5 = ga
cq:
	gc = ll + 1
	vr = base.I32_rem_u_s(gc, li)
	if vr != 0 {
		b6 = as
		dz = bX
		dA = dk
		goto j
	}
	vs = *(*int32)(unsafe.Add(a, uint32(b)))
	vt = base.I32_div_s(as, vs)
	a4 = as - vt
	vu = base.I32_div_s(dk, int32(-30))
	b4 = vu + dk
	a5 = b4 >> 6
	if a5 < 2 {
		goto cr
	}
	a6 = a5 * a5
	b5 = 0
	gd = -1024
	dy = lk
	l6 = a6 << 8
cs:
	ge = 8
	vv = base.I32_div_s((a6-b5*b5)<<(uint(ge)%32), a6)
	*(*int32)(unsafe.Add(a, uint32(dy-4))) = vv * a4
	l7 = b5 + 1
	vw = base.I32_div_s((a6-l7*l7)<<(uint(ge)%32), a6)
	*(*int32)(unsafe.Add(a, uint32(dy))) = vw * a4
	l8 = gd + l6
	l9 = dy + ge
	ma = b5 + 2
	if a5&2147483646 != ma {
		b5 = ma
		gd = gd - 2048
		dy = l9
		l6 = l8
		goto cs
	}
	if b4&64 == 0 {
		b6 = a4
		dz = a5
		dA = b4
		goto j
	}
	vx = base.I32_div_s(l8, a6)
	*(*int32)(unsafe.Add(a, uint32(l9-4))) = vx * a4
	b6 = a4
	dz = a5
	dA = b4
j:
	if gc != dj {
		a1 = l5
		as = b6
		bX = dz
		ll = gc
		dk = dA
		goto cg
	}
	t8 = base.F64_promote_f32(base.F32_mul(base.F32_convert_i32_s(b6), float32(0.0009765625)))
ct:
	*(*float64)(unsafe.Add(a, uint32(P)+16)) = t8
	Fn2109(m, 5, 9351029, P+16)
	a = m.M
	vy = m.ExcPending
	if vy != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < a7 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 127
	bb = 0
cv:
	mR = 7
	mS = bb & mR
	if mS != mR {
		goto cw
	}
	gz = bb
cx:
	if uint32(bb-248) < 7 {
		goto D
	}
	mU = gz - 255
	bc = b + gz<<2
cy:
	fG = 1095216660735
	*(*int64)(unsafe.Add(a, uint32(bc+44))) = fG
	*(*int64)(unsafe.Add(a, uint32(bc+36))) = fG
	*(*int64)(unsafe.Add(a, uint32(bc+28))) = fG
	*(*int64)(unsafe.Add(a, uint32(bc+20))) = fG
	mV = mU + 8
	if mV != 0 {
		mU = mV
		bc = bc + 32
		goto cy
	}
D:
	v3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bd = Fn2111(m, v3, v4)
	a = m.M
	v5 = m.ExcPending
	if v5 != 0 {
		goto a
	}
	if bd == 0 {
		goto E
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	dL = 0
	mW = ap
cz:
	ce = dL + bd
	dM = P + 48 + dL
	v7 = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	*(*int32)(unsafe.Add(a, uint32(ce+16))) = v7
	*(*int32)(unsafe.Add(a, uint32(ce+3088))) = 0
	mX = 1
	v8 = int32(*(*uint8)(unsafe.Add(a, uint32(dM+mX))))
	*(*int32)(unsafe.Add(a, uint32(ce+1040))) = v8
	v9 = int32(*(*uint8)(unsafe.Add(a, uint32(dM+2))))
	*(*int32)(unsafe.Add(a, uint32(ce+2064))) = v9
	wa = int32(*(*uint8)(unsafe.Add(a, uint32(dM+3))))
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[3]))) = wa
	mY = mW - mX
	if mY != 0 {
		dL = dL + 4
		mW = mY
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = v6 + ap
	mZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if mZ <= 0 {
		goto E
	}
	wb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m0 = mZ
	dN = wb
	dO = 0
cA:
	if 0 < dN {
		goto cB
	}
	gK = m0
	nt = dN
cC:
	nu = dO + 1
	if nu < gK {
		m0 = gK
		dN = nt
		dO = nu
		goto cA
	}
E:
	Fn9443(m, aq)
	a = m.M
	wp = m.ExcPending
	if wp != 0 {
		goto a
	}
	Fn9443(m, b)
	a = m.M
	wq = m.ExcPending
	if wq != 0 {
		goto a
	}
	r = bd
c:
	m.G0 = P + 1072
	if r == 0 {
		goto cD
	}
	if kR == 0 {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[2])))
	if dT < 0 {
		goto F
	}
	if bg <= dT {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(r+dT<<2)+uint32(_consts[3]))) = 127
	nx = dT
	goto y
cE:
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2])))
	kQ = base.B2i32(0 <= fN)
	if 0 <= fN {
		goto cF
	}
	fO = 256
cG:
	if l2 < fO {
		goto cH
	}
	fP = fO
cI:
	uq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[12])))
	if uq != 2 {
		goto cJ
	}
	Fn2113(m, aY)
	a = m.M
	ur = m.ExcPending
	if ur != 0 {
		goto a
	}
	bW = fN
	ap = fP
	kR = kQ
	goto z
W:
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2])))
	ui = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	kL = Fn9503(m, 4, ui)
	a = m.M
	uj = m.ExcPending
	if uj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kL
	if kL == 0 {
		goto b0
	}
	uk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uk <= 0 {
		goto cK
	}
	fK = A
	kM = A
cL:
	ul = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kN = Fn9503(m, 1, ul)
	a = m.M
	um = m.ExcPending
	if um != 0 {
		goto a
	}
	un = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(un+fK))) = kN
	if kN == 0 {
		goto cM
	}
	kO = kM + 1
	uo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if kO < uo {
		fK = fK + 4
		kM = kO
		goto cL
	}
cK:
	kP = base.B2i32(0 <= fJ)
	if 0 <= fJ {
		goto cN
	}
	fL = 256
cO:
	if l2 < fL {
		goto cP
	}
	fM = fL
cQ:
	up = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[12])))
	if up == 2 {
		bW = fJ
		ap = fM
		kR = kP
		goto z
	}
	B = l0
	cq = l0 + 4112
	aG = fM
	nV = kP
	goto r
cR:
	uf = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0])))
	if uf != 0 {
		goto cE
	}
	dc = 0
	ug = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	uh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn2138(m, aY, l0, dc, dc, dc, dc, ug, uh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = aY
	return 1
V:
	ub = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	uc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aY = Fn2111(m, ub, uc)
	a = m.M
	ud = m.ExcPending
	if ud != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = aY
	if aY != 0 {
		goto cR
	}
	return 0
a:
	return 0
cM:
	c9 = l0
	bU = l3
	W = l0
	aC = A
	goto b
cN:
	fL = 255
	goto cO
cP:
	fM = l2
	goto cQ
cF:
	fO = 255
	goto cG
cH:
	fP = l2
	goto cI
cJ:
	B = aY
	cq = l0 + 4112
	aG = fP
	nV = kQ
	goto r
b1:
	fQ = kS
	goto b2
b3:
	*(*int32)(unsafe.Add(a, uint32(P))) = 256
	Fn2108(m, 9327072, P)
	a = m.M
	ut = m.ExcPending
	if ut != 0 {
		goto a
	}
	r = A
	goto c
b4:
	uF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fR = uF
	fS = aq
	kU = kT
	fT = A
cS:
	if 0 < fR {
		goto cT
	}
	k4 = fR
	k5 = fS
	fV = kU
cU:
	k6 = fT + 1
	if k6 < fV {
		fR = k4
		fS = k5
		kU = fV
		fT = k6
		goto cS
	}
	goto b5
cT:
	uG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[1])))
	uH = *(*int32)(unsafe.Add(a, uint32(uG+fT<<2)))
	aZ = fS
	fU = uH
	kV = 0
cV:
	ar = *(*int32)(unsafe.Add(a, uint32(fU)))
	uI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0])))
	if uI != 0 {
		goto cW
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(l0+6200+ar<<2)))
	kW = uJ
cX:
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(kW)
	uK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0])))
	if uK != 0 {
		goto cY
	}
	uL = *(*int32)(unsafe.Add(a, uint32(l0+16+ar<<2)))
	kX = uL
cZ:
	*(*uint8)(unsafe.Add(a, uint32(aZ+1))) = uint8(kX)
	uM = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0])))
	if uM != 0 {
		goto c0
	}
	uN = *(*int32)(unsafe.Add(a, uint32(l0+2064+ar<<2)))
	kY = uN
c1:
	*(*uint8)(unsafe.Add(a, uint32(aZ+2))) = uint8(kY)
	uO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0])))
	if uO != 0 {
		goto c2
	}
	uP = *(*int32)(unsafe.Add(a, uint32(l0+1040+ar<<2)))
	kZ = uP
c3:
	*(*uint8)(unsafe.Add(a, uint32(aZ+3))) = uint8(kZ)
	k0 = 4
	k1 = aZ + k0
	k2 = kV + 1
	k3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k2 < k3 {
		aZ = k1
		fU = fU + k0
		kV = k2
		goto cV
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k4 = k3
	k5 = k1
	fV = uQ
	goto cU
cW:
	kW = int32(uint32(ar)>>24) & 127
	goto cX
cY:
	kX = int32(uint32(ar) >> 16)
	goto cZ
c0:
	kY = ar
	goto c1
c2:
	kZ = int32(uint32(ar) >> 8)
	goto c3
b6:
	Fn9443(m, aq)
	a = m.M
	uS = m.ExcPending
	if uS != 0 {
		goto a
	}
	r = A
	goto c
b7:
	dd = 3
	goto b8
cb:
	lh = 1948
	goto cc
cd:
	t8 = float64(1)
	goto ct
ce:
	li = 1
	goto cf
ch:
	t3 = float64(2.147483647e+09)
	bZ = k8
	a2 = b + 1052
	dq = 0
	lm = bY
	ln = bY
	kJ = t3
	kK = t3
c4:
	u7 = *(*int32)(unsafe.Add(a, uint32(a2-4)))
	u8 = *(*int32)(unsafe.Add(a, uint32(a2-8)))
	u9 = *(*int32)(unsafe.Add(a, uint32(a2-12)))
	va = *(*int32)(unsafe.Add(a, uint32(a2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = f4 - f4>>10
	lo = bZ - 1024
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = f4&-1024 + lp
	lq = u8 - do
	dr = 31
	lr = lq >> (uint(dr) % 32)
	ls = u9 - dp
	lt = ls >> (uint(dr) % 32)
	lu = u7 - dn
	lv = lu >> (uint(dr) % 32)
	lw = va - dm
	lx = lw >> (uint(dr) % 32)
	ly = lq ^ lr - lr + (ls ^ lt - lt) + (lu ^ lv - lv) + (lw ^ lx - lx)
	t4 = base.F64_convert_i32_u(ly)
	lz = base.F64_gt(kK, t4)
	if lz != 0 {
		goto c5
	}
	t5 = kK
c6:
	t6 = base.F64_convert_i32_s(ly - lp>>12)
	lA = base.F64_gt(kJ, t6)
	if lA != 0 {
		goto c7
	}
	t7 = kJ
c8:
	if lz != 0 {
		goto c9
	}
	f5 = ln
da:
	if lA != 0 {
		goto db
	}
	f6 = lm
dc:
	lB = dq + 1
	vb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if lB < vb {
		bZ = bZ + 4
		a2 = a2 + 20
		dq = lB
		lm = f6
		ln = f5
		kJ = t7
		kK = t5
		goto c4
	}
	a3 = f6
	lC = f5
	goto ci
c5:
	t5 = t4
	goto c6
c7:
	t7 = t6
	goto c8
c9:
	f5 = dq
	goto da
db:
	f6 = dq
	goto dc
cj:
	du = lM
	goto ck
cl:
	av = ad + b1*20
	lP = *(*int32)(unsafe.Add(a, uint32(av)))
	dw = -262144
	vi = base.I32_div_s((lP-dp)*au, dw)
	*(*int32)(unsafe.Add(a, uint32(av))) = vi + lP
	lQ = *(*int32)(unsafe.Add(a, uint32(av)+4))
	vj = base.I32_div_s((lQ-do)*au, dw)
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = vj + lQ
	lR = *(*int32)(unsafe.Add(a, uint32(av)+8))
	vk = base.I32_div_s((lR-dn)*au, dw)
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = vk + lR
	lS = *(*int32)(unsafe.Add(a, uint32(av)+12))
	vl = base.I32_div_s((lS-dm)*au, dw)
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = vl + lS
	b2 = b1 + 1
	goto cm
cn:
	aw = ad + b0*20
	lU = *(*int32)(unsafe.Add(a, uint32(aw)))
	dx = -262144
	vm = base.I32_div_s((lU-dp)*au, dx)
	*(*int32)(unsafe.Add(a, uint32(aw))) = vm + lU
	lV = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	vn = base.I32_div_s((lV-do)*au, dx)
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = vn + lV
	lW = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	vo = base.I32_div_s((lW-dn)*au, dx)
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = vo + lW
	lX = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	vp = base.I32_div_s((lX-dm)*au, dx)
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = vp + lX
	b3 = b0 - 1
	goto co
cp:
	vq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l4 = ga
dd:
	gb = 0 - vq + l4
	if uint32(lj) <= uint32(gb) {
		l4 = gb
		goto dd
	}
	l5 = gb
	goto cq
cr:
	b6 = a4
	dz = 0
	dA = b4
	goto j
cu:
	gf = 0
	aD = b + 1056
de:
	*(*int32)(unsafe.Add(a, uint32(aD))) = gf
	mb = aD - 16
	mc = 255
	vz = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = (vz + 8) >> 4
	if mc <= md {
		goto df
	}
	me = md
dg:
	*(*int32)(unsafe.Add(a, uint32(mb))) = me
	mf = aD - 12
	mg = 255
	vA = *(*int32)(unsafe.Add(a, uint32(mf)))
	mh = (vA + 8) >> 4
	if mg <= mh {
		goto dh
	}
	mi = mh
di:
	*(*int32)(unsafe.Add(a, uint32(mf))) = mi
	mj = 8
	mk = aD - mj
	ml = 255
	vB = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = (vB + mj) >> 4
	if ml <= mm {
		goto dj
	}
	mn = mm
dk:
	*(*int32)(unsafe.Add(a, uint32(mk))) = mn
	mo = 4
	mp = aD - mo
	mq = 255
	vC = *(*int32)(unsafe.Add(a, uint32(mp)))
	mr = (vC + 8) >> (uint(mo) % 32)
	if mq <= mr {
		goto dl
	}
	ms = mr
dm:
	*(*int32)(unsafe.Add(a, uint32(mp))) = ms
	mt = gf + 1
	if a7 != mt {
		gf = mt
		aD = aD + 20
		goto de
	}
	if a7 == 1 {
		goto dn
	}
	X = b
	Y = P + 48
	mu = 0
do:
	vD = *(*int32)(unsafe.Add(a, uint32(X+1052)))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(vD)
	vE = *(*int32)(unsafe.Add(a, uint32(X+1048)))
	*(*uint8)(unsafe.Add(a, uint32(Y+1))) = uint8(vE)
	mv = 2
	vF = *(*int32)(unsafe.Add(a, uint32(X+1044)))
	*(*uint8)(unsafe.Add(a, uint32(Y+mv))) = uint8(vF)
	vG = *(*int32)(unsafe.Add(a, uint32(X+1040)))
	*(*uint8)(unsafe.Add(a, uint32(Y+3))) = uint8(vG)
	vH = *(*int32)(unsafe.Add(a, uint32(X+1072)))
	*(*uint8)(unsafe.Add(a, uint32(Y+4))) = uint8(vH)
	vI = *(*int32)(unsafe.Add(a, uint32(X+1068)))
	*(*uint8)(unsafe.Add(a, uint32(Y+5))) = uint8(vI)
	vJ = *(*int32)(unsafe.Add(a, uint32(X+1064)))
	*(*uint8)(unsafe.Add(a, uint32(Y+6))) = uint8(vJ)
	vK = *(*int32)(unsafe.Add(a, uint32(X+1060)))
	*(*uint8)(unsafe.Add(a, uint32(Y+7))) = uint8(vK)
	mw = Y + 8
	gg = mu + mv
	if a7&2147483646 != gg {
		X = X + 40
		Y = mw
		mu = gg
		goto do
	}
	if a7&1 == 0 {
		goto dp
	}
	b7 = mw
	mx = gg
dq:
	dB = ad + mx*20
	vL = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(vL)
	vM = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	*(*uint8)(unsafe.Add(a, uint32(b7)+1)) = uint8(vM)
	vN = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	*(*uint8)(unsafe.Add(a, uint32(b7)+2)) = uint8(vN)
	vO = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*uint8)(unsafe.Add(a, uint32(b7)+3)) = uint8(vO)
dp:
	my = b + 16
	gh = 0
	v = gh
	ae = gh
	a8 = a7
	gi = gh
	gj = b + 1068
	gk = 3
dr:
	Z = ad + v*20
	dC = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	dD = v + 1
	if a8 <= dD {
		ax = dC
		dJ = v
		goto G
	}
	if (a8+(v^-1))&3 != 0 {
		goto ds
	}
	gq = dC
	gr = dD
	gs = v
dt:
	if uint32(a8-v-2) < 3 {
		ax = gq
		dJ = gs
		goto G
	}
	b9 = gq
	a9 = b + 1108 + gr*20
	ba = gr
	mC = gs
du:
	dF = *(*int32)(unsafe.Add(a, uint32(a9)))
	dG = *(*int32)(unsafe.Add(a, uint32(a9-20)))
	dH = *(*int32)(unsafe.Add(a, uint32(a9-40)))
	dI = *(*int32)(unsafe.Add(a, uint32(a9-60)))
	vQ = base.B2i32(dI < b9)
	if dI < b9 {
		goto dv
	}
	ca = b9
dw:
	vR = base.B2i32(dH < ca)
	if dH < ca {
		goto dx
	}
	cb = ca
dy:
	vS = base.B2i32(dG < cb)
	if dG < cb {
		goto dz
	}
	cc = cb
dA:
	vT = base.B2i32(dF < cc)
	if dF < cc {
		goto dB
	}
	gt = cc
dC:
	if dI < b9 {
		goto dD
	}
	mD = mC
dE:
	if dH < ca {
		goto dF
	}
	mE = mD
dG:
	if dG < cb {
		goto dH
	}
	mF = mE
dI:
	if dF < cc {
		goto dJ
	}
	gu = mF
dK:
	mG = ba + 4
	if mG != a8 {
		b9 = gt
		a9 = a9 + 80
		ba = mG
		mC = gu
		goto du
	}
	ax = gt
	dJ = gu
G:
	if v != dJ {
		goto dL
	}
dM:
	if ax != ae {
		goto dN
	}
	cd = ae
	gw = gi
dO:
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if dD < mQ {
		v = dD
		ae = cd
		a8 = mQ
		gi = gw
		gj = gj + 20
		gk = gk + 3
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(my+cd<<2))) = int32(uint32(gw+255) >> 1)
	if 254 < cd {
		goto D
	}
	bb = cd
	goto cv
df:
	me = mc
	goto dg
dh:
	mi = mg
	goto di
dj:
	mn = ml
	goto dk
dl:
	ms = mq
	goto dm
dn:
	b7 = P + 48
	mx = 0
	goto dq
ds:
	b8 = dC
	gl = gj
	mz = 0
	mA = v
dP:
	gm = mz + 1
	mB = gm + v
	dE = *(*int32)(unsafe.Add(a, uint32(gl)))
	vP = base.B2i32(dE < b8)
	if dE < b8 {
		goto dQ
	}
	gn = mA
dR:
	if dE < b8 {
		goto dS
	}
	gp = b8
dT:
	if gm != (a8+gk)&3 {
		b8 = gp
		gl = gl + 20
		mz = gm
		mA = gn
		goto dP
	}
	gq = gp
	gr = mB + 1
	gs = gn
	goto dt
dQ:
	gn = mB
	goto dR
dS:
	gp = dE
	goto dT
dv:
	ca = dI
	goto dw
dx:
	cb = dH
	goto dy
dz:
	cc = dG
	goto dA
dB:
	gt = dF
	goto dC
dD:
	mD = ba
	goto dE
dF:
	mE = ba + 1
	goto dG
dH:
	mF = ba + 2
	goto dI
dJ:
	gu = ba + 3
	goto dK
dL:
	aa = ad + dJ*20
	vU = *(*int32)(unsafe.Add(a, uint32(aa)))
	vV = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = vV
	vW = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	vX = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = vX
	vY = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = dC
	vZ = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	v0 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = v0
	*(*int32)(unsafe.Add(a, uint32(Z))) = vU
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = vW
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = vY
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = vZ
	v1 = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	v2 = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = v2
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = v1
	goto dM
dN:
	mH = ae << 2
	mI = 1
	*(*int32)(unsafe.Add(a, uint32(my+mH))) = int32(uint32(v+gi) >> (uint(mI) % 32))
	mJ = ae + mI
	if ax <= mJ {
		goto H
	}
	dK = (ax + (ae ^ -1)) & 7
	if dK != 0 {
		goto dU
	}
	mM = mJ
dV:
	if uint32(ax-ae-2) < 7 {
		goto H
	}
	af = b + (ae+dK)<<2
	mN = mM
dW:
	*(*int32)(unsafe.Add(a, uint32(af+48))) = v
	*(*int32)(unsafe.Add(a, uint32(af+44))) = v
	*(*int32)(unsafe.Add(a, uint32(af+40))) = v
	*(*int32)(unsafe.Add(a, uint32(af+36))) = v
	mO = af + 32
	*(*int32)(unsafe.Add(a, uint32(mO))) = v
	*(*int32)(unsafe.Add(a, uint32(af+28))) = v
	*(*int32)(unsafe.Add(a, uint32(af+24))) = v
	*(*int32)(unsafe.Add(a, uint32(af+20))) = v
	mP = mN + 8
	if ax != mP {
		af = mO
		mN = mP
		goto dW
	}
H:
	cd = ax
	gw = v
	goto dO
dU:
	mK = dK
	gv = mH + (b + 20)
dX:
	*(*int32)(unsafe.Add(a, uint32(gv))) = v
	mL = mK - 1
	if mL != 0 {
		mK = mL
		gv = gv + 4
		goto dX
	}
	mM = ae + dK + 1
	goto dV
cw:
	mT = 0
	gx = bb<<2 + b + 20
dY:
	*(*int32)(unsafe.Add(a, uint32(gx))) = 255
	gy = mT + 1
	if mS^gy != 7 {
		mT = gy
		gx = gx + 4
		goto dY
	}
	gz = gy + bb
	goto cx
cB:
	wc = *(*int32)(unsafe.Add(a, uint32(bd)))
	wd = *(*int32)(unsafe.Add(a, uint32(wc+dO<<2)))
	dP = 0
dZ:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gA = 2
	dQ = aq + (dP+dN*dO)<<(uint(gA)%32)
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(dQ+1))))
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(dQ+gA))))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(dQ+3))))
	cg = *(*int32)(unsafe.Add(a, uint32(b+16+gB<<(uint(gA)%32))))
	m4 = 0
	m5 = base.B2i32(m4 < cg)
	if m5 == m4 {
		goto d0
	}
d1:
	gC = base.B2i32(cg < cf)
	ag = 1000
	ch = cg
	ci = cg - 1
	gD = m5
	cj = 0
I:
	if gC&1 == 0 {
		goto d2
	}
	ck = ad + ch*20
	we = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	gE = we - gB
	if ag <= gE {
		goto d3
	}
	m6 = ch + 1
	wf = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	m7 = wf - m3
	m8 = 31
	m9 = m7 >> (uint(m8) % 32)
	na = gE >> (uint(m8) % 32)
	gF = m7 ^ m9 - m9 + (gE ^ na - na)
	if gF < ag {
		goto d4
	}
	dR = gF
d5:
	if dR < ag {
		goto d6
	}
	gG = dR
d7:
	if ag <= gG {
		goto d8
	}
	wi = *(*int32)(unsafe.Add(a, uint32(ck)+16))
	ab = gG
	aE = m6
	be = wi
k:
	if gD&1 == 0 {
		goto d9
	}
	cl = ad + ci*20
	wj = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	gH = gB - wj
	if ab <= gH {
		goto ea
	}
	nf = ci - 1
	wk = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	ng = wk - m3
	nh = 31
	ni = ng >> (uint(nh) % 32)
	nj = gH >> (uint(nh) % 32)
	gI = ng ^ ni - ni + (gH ^ nj - nj)
	if gI < ab {
		goto eb
	}
	dS = gI
ec:
	if dS < ab {
		goto ed
	}
	gJ = dS
ee:
	if ab <= gJ {
		goto ef
	}
	wn = *(*int32)(unsafe.Add(a, uint32(cl)+16))
	cm = gJ
	aF = nf
	bf = wn
l:
	no = base.B2i32(0 <= aF)
	np = base.B2i32(aE < cf)
	if aE < cf {
		gC = np
		ag = cm
		ch = aE
		ci = aF
		gD = no
		cj = bf
		goto I
	}
	if 0 <= aF {
		gC = np
		ag = cm
		ch = aE
		ci = aF
		gD = no
		cj = bf
		goto I
	}
	nq = bf
eg:
	*(*uint8)(unsafe.Add(a, uint32(dP+wd))) = uint8(nq)
	nr = dP + 1
	ns = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if nr < ns {
		dP = nr
		goto dZ
	}
	wo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gK = wo
	nt = ns
	goto cC
d0:
	if cf <= cg {
		nq = 0
		goto eg
	}
	goto d1
d2:
	ab = ag
	aE = ch
	be = cj
	goto k
d3:
	ab = ag
	aE = cf
	be = cj
	goto k
d4:
	wg = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	nb = wg - m2
	nc = nb >> 31
	dR = nb ^ nc - nc + gF
	goto d5
d6:
	wh = *(*int32)(unsafe.Add(a, uint32(ck)))
	nd = wh - m1
	ne = nd >> 31
	gG = nd ^ ne - ne + dR
	goto d7
d8:
	ab = ag
	aE = m6
	be = cj
	goto k
d9:
	cm = ab
	aF = ci
	bf = be
	goto l
ea:
	cm = ab
	aF = -1
	bf = be
	goto l
eb:
	wl = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	nk = wl - m2
	nl = nk >> 31
	dS = nk ^ nl - nl + gI
	goto ec
ed:
	wm = *(*int32)(unsafe.Add(a, uint32(cl)))
	nm = wm - m1
	nn = nm >> 31
	gJ = nm ^ nn - nn + dS
	goto ee
ef:
	cm = ab
	aF = nf
	bf = be
	goto l
cD:
	return 0
F:
	if bg <= 255 {
		goto eh
	}
ei:
	Fn2113(m, r)
	a = m.M
	ws = m.ExcPending
	if ws != 0 {
		goto a
	}
	return 0
eh:
	cn = r + bg<<2
	gL = 255
	*(*int32)(unsafe.Add(a, uint32(cn+1040))) = int32(uint32(bW)>>8) & gL
	nv = 16
	*(*int32)(unsafe.Add(a, uint32(cn+nv))) = int32(uint32(bW)>>(uint(nv)%32)) & gL
	*(*int32)(unsafe.Add(a, uint32(cn+2064))) = bW & gL
	*(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[3]))) = 127
	nw = 0
	*(*int32)(unsafe.Add(a, uint32(cn+3088))) = nw
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[2]))) = bg
	wr = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = wr + 1
	if nw <= bg {
		nx = bg
		goto y
	}
	goto ei
bY:
	nA = 0
	nB = gM << 2
	gN = nA
	gO = nA
	nC = dU
ej:
	wv = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[1])))
	ww = *(*int32)(unsafe.Add(a, uint32(wv+nB)))
	wx = *(*int32)(unsafe.Add(a, uint32(ww+gN)))
	if bW == wx {
		goto ek
	}
	dV = nC
el:
	nD = gO + 1
	if nD < dV {
		gN = gN + 4
		gO = nD
		nC = dV
		goto ej
	}
	wB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gP = wB
	nE = dV
	goto bZ
ek:
	wy = *(*int32)(unsafe.Add(a, uint32(r)))
	wz = *(*int32)(unsafe.Add(a, uint32(wy+nB)))
	*(*uint8)(unsafe.Add(a, uint32(wz+gO))) = uint8(nx)
	wA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dV = wA
	goto el
bR:
	*(*int32)(unsafe.Add(a, uint32(l3))) = r
	return 1
bS:
	nH = 0
	gQ = nH
	nI = nH
em:
	wD = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[1])))
	wE = *(*int32)(unsafe.Add(a, uint32(wD+gQ)))
	Fn9443(m, wE)
	a = m.M
	wF = m.ExcPending
	if wF != 0 {
		goto a
	}
	nJ = nI + 1
	wG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if nJ < wG {
		gQ = gQ + 4
		nI = nJ
		goto em
	}
	goto bT
bU:
	nL = 0
	dW = nL
	nM = nL
en:
	nN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if nN != 0 {
		goto eo
	}
ep:
	nO = nM + 1
	wO = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if nO < wO {
		dW = dW + 4
		nM = nO
		goto en
	}
	goto bV
eo:
	wK = *(*int32)(unsafe.Add(a, uint32(l0)))
	wL = *(*int32)(unsafe.Add(a, uint32(wK+dW)))
	wM = *(*int32)(unsafe.Add(a, uint32(r)))
	wN = *(*int32)(unsafe.Add(a, uint32(wM+dW)))
	base.MemoryCopy(m, wL, wN, nN)
	goto ep
af:
	c9 = l0
	bU = l3
	W = B
	aC = 0
	goto b
ah:
	*(*int64)(unsafe.Add(a, uint32(s)+1020)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(s)+1028)) = 12884901890
	*(*int64)(unsafe.Add(a, uint32(s)+1012)) = -2
	*(*int64)(unsafe.Add(a, uint32(s)+1036)) = 21474836484
	*(*int64)(unsafe.Add(a, uint32(s)+1004)) = -8589934596
	*(*int64)(unsafe.Add(a, uint32(s)+1044)) = 30064771078
	*(*int64)(unsafe.Add(a, uint32(s)+996)) = -17179869190
	*(*int64)(unsafe.Add(a, uint32(s)+1052)) = 38654705672
	*(*int64)(unsafe.Add(a, uint32(s)+988)) = -25769803784
	*(*int64)(unsafe.Add(a, uint32(s)+1060)) = 47244640266
	*(*int64)(unsafe.Add(a, uint32(s)+980)) = -34359738378
	*(*int64)(unsafe.Add(a, uint32(s)+1068)) = 55834574860
	*(*int64)(unsafe.Add(a, uint32(s)+972)) = -42949672972
	*(*int64)(unsafe.Add(a, uint32(s)+1076)) = 64424509454
	*(*int64)(unsafe.Add(a, uint32(s)+964)) = -51539607566
	*(*int32)(unsafe.Add(a, uint32(s)+960)) = -15
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = s + 1020
	dY = s + 952
	dZ = 16
	d0 = -16
	gT = A
eq:
	nY = s + gT
	*(*int32)(unsafe.Add(a, uint32(nY+1084))) = dZ
	*(*int32)(unsafe.Add(a, uint32(dY+4))) = d0
	*(*int32)(unsafe.Add(a, uint32(nY+1088))) = dZ
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0
	nZ = 8
	n0 = 1
	n1 = gT + nZ
	if n1 != 128 {
		dY = dY - nZ
		dZ = dZ + n0
		d0 = d0 - n0
		gT = n1
		goto eq
	}
	gU = 0
	gV = 832
er:
	d1 = s + gV
	d2 = -32
	*(*int32)(unsafe.Add(a, uint32(d1-8))) = d2
	n2 = s + gU
	t9 = 137438953504
	*(*int64)(unsafe.Add(a, uint32(n2+1212))) = t9
	*(*int64)(unsafe.Add(a, uint32(n2+1220))) = t9
	*(*int32)(unsafe.Add(a, uint32(d1-4))) = d2
	gW = 16
	*(*int32)(unsafe.Add(a, uint32(d1-gW))) = d2
	*(*int32)(unsafe.Add(a, uint32(d1-12))) = d2
	n3 = gV - gW
	if n3 != 0 {
		gU = gU + gW
		gV = n3
		goto er
	}
	goto ai
aj:
	base.MemoryFill(m, gY, int32(0), gX)
	goto ak
an:
	xD = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(d3)>>17)&124)))
	n9 = xD + int32(uint32(d3)>>4)&4032 + int32(uint32(d3)>>2)&62
	oa = int32(*(*uint16)(unsafe.Add(a, uint32(n9))))
	g1 = oa + 1
	if g1 != g1&65535 {
		goto es
	}
	ob = g1
et:
	*(*uint16)(unsafe.Add(a, uint32(n9))) = uint16(ob)
	goto ao
es:
	ob = oa
	goto et
ap:
	bh = g2
eu:
	if aH <= ah {
		goto ev
	}
ew:
	if bh != cr {
		bh = bh + 1
		goto eu
	}
	goto aq
ev:
	xH = *(*int32)(unsafe.Add(a, uint32(aI+bh<<2)))
	d4 = aH
ex:
	if C <= L {
		goto ey
	}
ez:
	if d4 != ah {
		d4 = d4 + 1
		goto ex
	}
	goto ew
ey:
	g3 = xH + C<<1 + d4<<6
	of = L - C + 1
eA:
	xI = int32(*(*uint16)(unsafe.Add(a, uint32(g3))))
	if xI != 0 {
		goto eB
	}
	og = of - 1
	if og != 0 {
		g3 = g3 + 2
		of = og
		goto eA
	}
	goto ez
eB:
	*(*int32)(unsafe.Add(a, uint32(q))) = bh
	G = bh
	goto ar
as:
	bi = cr
eC:
	if aH <= ah {
		goto eD
	}
eE:
	if G < bi {
		bi = bi - 1
		goto eC
	}
	goto at
eD:
	xJ = *(*int32)(unsafe.Add(a, uint32(aI+bi<<2)))
	d5 = aH
eF:
	if C <= L {
		goto eG
	}
eH:
	if d5 != ah {
		d5 = d5 + 1
		goto eF
	}
	goto eE
eG:
	g4 = xJ + C<<1 + d5<<6
	oh = L - C + 1
eI:
	xK = int32(*(*uint16)(unsafe.Add(a, uint32(g4))))
	if xK != 0 {
		goto eJ
	}
	oi = oh - 1
	if oi != 0 {
		g4 = g4 + 2
		oh = oi
		goto eI
	}
	goto eH
eJ:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bi
	Q = bi
	goto au
av:
	bj = aH
eK:
	if G <= Q {
		goto eL
	}
eM:
	if ah != bj {
		bj = bj + 1
		goto eK
	}
	goto aw
eL:
	d6 = G
eN:
	if C <= L {
		goto eO
	}
eP:
	if d6 != Q {
		d6 = d6 + 1
		goto eN
	}
	goto eM
eO:
	xL = *(*int32)(unsafe.Add(a, uint32(aI+d6<<2)))
	g5 = xL + bj<<6 + C<<1
	oj = L - C + 1
eQ:
	xM = int32(*(*uint16)(unsafe.Add(a, uint32(g5))))
	if xM != 0 {
		goto eR
	}
	ok = oj - 1
	if ok != 0 {
		g5 = g5 + 2
		oj = ok
		goto eQ
	}
	goto eP
eR:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bj
	R = bj
	goto ax
ay:
	bk = ah
eS:
	if G <= Q {
		goto eT
	}
eU:
	if R < bk {
		bk = bk - 1
		goto eS
	}
	goto az
eT:
	d7 = G
eV:
	if C <= L {
		goto eW
	}
eX:
	if d7 != Q {
		d7 = d7 + 1
		goto eV
	}
	goto eU
eW:
	xN = *(*int32)(unsafe.Add(a, uint32(aI+d7<<2)))
	g6 = xN + bk<<6 + C<<1
	ol = L - C + 1
eY:
	xO = int32(*(*uint16)(unsafe.Add(a, uint32(g6))))
	if xO != 0 {
		goto eZ
	}
	om = ol - 1
	if om != 0 {
		g6 = g6 + 2
		ol = om
		goto eY
	}
	goto eX
eZ:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bk
	ay = bk
	goto aA
aB:
	bl = C
e0:
	if G <= Q {
		goto e1
	}
e2:
	if bl != L {
		bl = bl + 1
		goto e0
	}
	goto aC
e1:
	d8 = G
e3:
	if R <= ay {
		goto e4
	}
e5:
	if d8 != Q {
		d8 = d8 + 1
		goto e3
	}
	goto e2
e4:
	xP = *(*int32)(unsafe.Add(a, uint32(aI+d8<<2)))
	g7 = xP + R<<6 + bl<<1
	on = ay - R + 1
e6:
	xQ = int32(*(*uint16)(unsafe.Add(a, uint32(g7))))
	if xQ != 0 {
		goto e7
	}
	oo = on - 1
	if oo != 0 {
		g7 = g7 - -64
		on = oo
		goto e6
	}
	goto e5
e7:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bl
	ai = bl
	goto aD
aE:
	bm = L
e8:
	if G <= Q {
		goto e9
	}
fa:
	if ai < bm {
		bm = bm - 1
		goto e8
	}
	goto aF
e9:
	d9 = G
fb:
	if R <= ay {
		goto fc
	}
fd:
	if d9 != Q {
		d9 = d9 + 1
		goto fb
	}
	goto fa
fc:
	xR = *(*int32)(unsafe.Add(a, uint32(aI+d9<<2)))
	g8 = xR + R<<6 + bm<<1
	op = ay - R + 1
fe:
	xS = int32(*(*uint16)(unsafe.Add(a, uint32(g8))))
	if xS != 0 {
		goto ff
	}
	oq = op - 1
	if oq != 0 {
		g8 = g8 - -64
		op = oq
		goto fe
	}
	goto fd
ff:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = bm
	ea = bm
	goto aG
aH:
	ow = ea + 1
	ox = 3
	oy = (ow - ai) & ox
	g9 = ov
	eb = G
fg:
	if R <= ay {
		goto fh
	}
	hc = g9
fi:
	if eb != Q {
		g9 = hc
		eb = eb + 1
		goto fg
	}
	oP = hc
	goto aI
fh:
	xT = *(*int32)(unsafe.Add(a, uint32(aI+eb<<2)))
	ec = R
	ed = g9
fj:
	if ea < ai {
		ef = ed
		goto J
	}
	oz = xT + ai<<1 + ec<<6
	if oy == 0 {
		goto fk
	}
	ha = oz
	oA = ai
	oB = ed
	oC = oy
fl:
	oD = ha + 2
	oE = 1
	oF = oA + oE
	xU = int32(*(*uint16)(unsafe.Add(a, uint32(ha))))
	oG = oB + base.B2i32(xU != 0)
	oH = oC - oE
	if oH != 0 {
		ha = oD
		oA = oF
		oB = oG
		oC = oH
		goto fl
	}
	oI = oD
	oJ = oF
	hb = oG
fm:
	if uint32(ot) < uint32(ox) {
		ef = hb
		goto J
	}
	bn = oI
	oK = ow - oJ
	oL = hb
fn:
	xV = int32(*(*uint16)(unsafe.Add(a, uint32(bn))))
	ee = 0
	xW = int32(*(*uint16)(unsafe.Add(a, uint32(bn+2))))
	oM = 4
	xX = int32(*(*uint16)(unsafe.Add(a, uint32(bn+oM))))
	xY = int32(*(*uint16)(unsafe.Add(a, uint32(bn+6))))
	oN = oL + base.B2i32(xV != ee) + base.B2i32(xW != ee) + base.B2i32(xX != ee) + base.B2i32(xY != ee)
	oO = oK - oM
	if oO != 0 {
		bn = bn + 8
		oK = oO
		oL = oN
		goto fn
	}
	ef = oN
J:
	if ay != ec {
		ec = ec + 1
		ed = ef
		goto fj
	}
	hc = ef
	goto fi
fk:
	oI = oz
	oJ = ai
	hb = ed
	goto fm
K:
	x6 = *(*int32)(unsafe.Add(a, uint32(es)+28))
	if x6 <= pg {
		p = hl
		goto e
	}
	x7 = *(*int32)(unsafe.Add(a, uint32(es)+24))
	if 0 < x7 {
		goto fo
	}
	ph = hl
fp:
	p = ph
	goto e
fq:
	o6 = 0
	o7 = aj & -2
	az = q
	hg = o6
	ep = o6
fr:
	o8 = *(*int32)(unsafe.Add(a, uint32(az+28)))
	if ep < o8 {
		goto fs
	}
	hi = hg
	eq = ep
ft:
	pb = *(*int32)(unsafe.Add(a, uint32(az+60)))
	if eq < pb {
		goto fu
	}
	er = hi
	hk = eq
fv:
	pe = az - -64
	pf = o7 - 2
	if pf != 0 {
		o7 = pf
		az = pe
		hg = er
		ep = hk
		goto fr
	}
	if aj&1 == 0 {
		p = er
		goto e
	}
	es = pe
	hl = er
	pg = hk
	goto K
aK:
	if eg != 0 {
		goto fq
	}
	oR = 0
	es = q
	hl = oR
	pg = oR
	goto K
aL:
	oS = aj & -4
	ac = q
	oT = eh
	cs = eh
fw:
	ei = *(*int32)(unsafe.Add(a, uint32(ac+120)))
	ej = *(*int32)(unsafe.Add(a, uint32(ac+88)))
	ek = *(*int32)(unsafe.Add(a, uint32(ac+56)))
	el = *(*int32)(unsafe.Add(a, uint32(ac+24)))
	xZ = base.B2i32(cs < el)
	if cs < el {
		goto fx
	}
	ct = cs
fy:
	x0 = base.B2i32(ct < ek)
	if ct < ek {
		goto fz
	}
	cu = ct
fA:
	x1 = base.B2i32(cu < ej)
	if cu < ej {
		goto fB
	}
	cv = cu
fC:
	x2 = base.B2i32(cv < ei)
	if cv < ei {
		goto fD
	}
	he = cv
fE:
	if cs < el {
		goto fF
	}
	oU = oT
fG:
	if ct < ek {
		goto fH
	}
	oV = oU
fI:
	if cu < ej {
		goto fJ
	}
	oW = oV
fK:
	if cv < ei {
		goto fL
	}
	em = oW
fM:
	oX = ac + 128
	oY = oS - 4
	if oY != 0 {
		oS = oY
		ac = oX
		oT = em
		cs = he
		goto fw
	}
	if aj&3 == 0 {
		p = em
		goto e
	}
	oZ = oX
	o0 = em
	o1 = he
	goto aM
fx:
	ct = el
	goto fy
fz:
	cu = ek
	goto fA
fB:
	cv = ej
	goto fC
fD:
	he = ei
	goto fE
fF:
	oU = ac
	goto fG
fH:
	oV = ac + 32
	goto fI
fJ:
	oW = ac - -64
	goto fK
fL:
	em = ac + 96
	goto fM
aO:
	o4 = eo
	goto aP
aQ:
	hf = en
	goto aR
fs:
	hh = *(*int32)(unsafe.Add(a, uint32(az+24)))
	x4 = base.B2i32(0 < hh)
	if 0 < hh {
		goto fN
	}
	o9 = hg
fO:
	if 0 < hh {
		goto fP
	}
	pa = ep
fQ:
	hi = o9
	eq = pa
	goto ft
fN:
	o9 = az
	goto fO
fP:
	pa = o8
	goto fQ
fu:
	hj = *(*int32)(unsafe.Add(a, uint32(az+56)))
	x5 = base.B2i32(0 < hj)
	if 0 < hj {
		goto fR
	}
	pc = hi
fS:
	if 0 < hj {
		goto fT
	}
	pd = eq
fU:
	er = pc
	hk = pd
	goto fv
fR:
	pc = az + 32
	goto fS
fT:
	pd = pb
	goto fU
fo:
	ph = es
	goto fp
aX:
	pm = base.I32_div_s(hr+ho, int32(2))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = pm
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = pm + 1
	goto v
aW:
	pl = base.I32_div_s(hq+hn, int32(2))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = pl
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = pl + 1
	goto v
aS:
	pi = hs
	goto aT
aU:
	pj = 2
	goto aV
aY:
	bo = hu
fV:
	if aJ <= ak {
		goto fW
	}
fX:
	if bo != cx {
		bo = bo + 1
		goto fV
	}
	goto aZ
fW:
	x8 = *(*int32)(unsafe.Add(a, uint32(aK+bo<<2)))
	et = aJ
fY:
	if D <= N {
		goto fZ
	}
f0:
	if et != ak {
		et = et + 1
		goto fY
	}
	goto fX
fZ:
	hv = x8 + D<<1 + et<<6
	pn = N - D + 1
f1:
	x9 = int32(*(*uint16)(unsafe.Add(a, uint32(hv))))
	if x9 != 0 {
		goto f2
	}
	po = pn - 1
	if po != 0 {
		hv = hv + 2
		pn = po
		goto f1
	}
	goto f0
f2:
	*(*int32)(unsafe.Add(a, uint32(p))) = bo
	H = bo
	goto a0
a1:
	bp = cx
f3:
	if aJ <= ak {
		goto f4
	}
f5:
	if H < bp {
		bp = bp - 1
		goto f3
	}
	goto a2
f4:
	ya = *(*int32)(unsafe.Add(a, uint32(aK+bp<<2)))
	eu = aJ
f6:
	if D <= N {
		goto f7
	}
f8:
	if eu != ak {
		eu = eu + 1
		goto f6
	}
	goto f5
f7:
	hw = ya + D<<1 + eu<<6
	pp = N - D + 1
f9:
	yb = int32(*(*uint16)(unsafe.Add(a, uint32(hw))))
	if yb != 0 {
		goto ga
	}
	pq = pp - 1
	if pq != 0 {
		hw = hw + 2
		pp = pq
		goto f9
	}
	goto f8
ga:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bp
	S = bp
	goto a3
a4:
	bq = aJ
gb:
	if H <= S {
		goto gc
	}
gd:
	if ak != bq {
		bq = bq + 1
		goto gb
	}
	goto a5
gc:
	ev = H
ge:
	if D <= N {
		goto gf
	}
gg:
	if ev != S {
		ev = ev + 1
		goto ge
	}
	goto gd
gf:
	yc = *(*int32)(unsafe.Add(a, uint32(aK+ev<<2)))
	hx = yc + bq<<6 + D<<1
	pr = N - D + 1
gh:
	yd = int32(*(*uint16)(unsafe.Add(a, uint32(hx))))
	if yd != 0 {
		goto gi
	}
	ps = pr - 1
	if ps != 0 {
		hx = hx + 2
		pr = ps
		goto gh
	}
	goto gg
gi:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bq
	T = bq
	goto a6
a7:
	br = ak
gj:
	if H <= S {
		goto gk
	}
gl:
	if T < br {
		br = br - 1
		goto gj
	}
	goto a8
gk:
	ew = H
gm:
	if D <= N {
		goto gn
	}
gp:
	if ew != S {
		ew = ew + 1
		goto gm
	}
	goto gl
gn:
	ye = *(*int32)(unsafe.Add(a, uint32(aK+ew<<2)))
	hy = ye + br<<6 + D<<1
	pt = N - D + 1
gq:
	yf = int32(*(*uint16)(unsafe.Add(a, uint32(hy))))
	if yf != 0 {
		goto gr
	}
	pu = pt - 1
	if pu != 0 {
		hy = hy + 2
		pt = pu
		goto gq
	}
	goto gp
gr:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = br
	aA = br
	goto a9
ba:
	bs = D
gs:
	if H <= S {
		goto gt
	}
gu:
	if bs != N {
		bs = bs + 1
		goto gs
	}
	goto bb
gt:
	ex = H
gv:
	if T <= aA {
		goto gw
	}
gx:
	if ex != S {
		ex = ex + 1
		goto gv
	}
	goto gu
gw:
	yg = *(*int32)(unsafe.Add(a, uint32(aK+ex<<2)))
	hz = yg + T<<6 + bs<<1
	pv = aA - T + 1
gy:
	yh = int32(*(*uint16)(unsafe.Add(a, uint32(hz))))
	if yh != 0 {
		goto gz
	}
	pw = pv - 1
	if pw != 0 {
		hz = hz - -64
		pv = pw
		goto gy
	}
	goto gx
gz:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = bs
	al = bs
	goto bc
bd:
	bt = N
gA:
	if H <= S {
		goto gB
	}
gC:
	if al < bt {
		bt = bt - 1
		goto gA
	}
	goto be
gB:
	ey = H
gD:
	if T <= aA {
		goto gE
	}
gF:
	if ey != S {
		ey = ey + 1
		goto gD
	}
	goto gC
gE:
	yi = *(*int32)(unsafe.Add(a, uint32(aK+ey<<2)))
	hA = yi + T<<6 + bt<<1
	px = aA - T + 1
gG:
	yj = int32(*(*uint16)(unsafe.Add(a, uint32(hA))))
	if yj != 0 {
		goto gH
	}
	py = px - 1
	if py != 0 {
		hA = hA - -64
		px = py
		goto gG
	}
	goto gF
gH:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = bt
	ez = bt
	goto bf
bg:
	pE = ez + 1
	pF = 3
	pG = (pE - al) & pF
	hB = pD
	eA = H
gI:
	if T <= aA {
		goto gJ
	}
	hE = hB
gK:
	if eA != S {
		hB = hE
		eA = eA + 1
		goto gI
	}
	pX = hE
	goto bh
gJ:
	yk = *(*int32)(unsafe.Add(a, uint32(aK+eA<<2)))
	eB = T
	eC = hB
gL:
	if ez < al {
		eE = eC
		goto L
	}
	pH = yk + al<<1 + eB<<6
	if pG == 0 {
		goto gM
	}
	hC = pH
	pI = al
	pJ = eC
	pK = pG
gN:
	pL = hC + 2
	pM = 1
	pN = pI + pM
	yl = int32(*(*uint16)(unsafe.Add(a, uint32(hC))))
	pO = pJ + base.B2i32(yl != 0)
	pP = pK - pM
	if pP != 0 {
		hC = pL
		pI = pN
		pJ = pO
		pK = pP
		goto gN
	}
	pQ = pL
	pR = pN
	hD = pO
gO:
	if uint32(pB) < uint32(pF) {
		eE = hD
		goto L
	}
	bu = pQ
	pS = pE - pR
	pT = hD
gP:
	ym = int32(*(*uint16)(unsafe.Add(a, uint32(bu))))
	eD = 0
	yn = int32(*(*uint16)(unsafe.Add(a, uint32(bu+2))))
	pU = 4
	yo = int32(*(*uint16)(unsafe.Add(a, uint32(bu+pU))))
	yp = int32(*(*uint16)(unsafe.Add(a, uint32(bu+6))))
	pV = pT + base.B2i32(ym != eD) + base.B2i32(yn != eD) + base.B2i32(yo != eD) + base.B2i32(yp != eD)
	pW = pS - pU
	if pW != 0 {
		bu = bu + 8
		pS = pW
		pT = pV
		goto gP
	}
	eE = pV
L:
	if aA != eB {
		eB = eB + 1
		eC = eE
		goto gL
	}
	hE = eE
	goto gK
gM:
	pQ = pH
	pR = al
	hD = eC
	goto gO
bi:
	bv = hF
gQ:
	if aL <= am {
		goto gR
	}
gS:
	if bv != cy {
		bv = bv + 1
		goto gQ
	}
	goto bj
gR:
	yq = *(*int32)(unsafe.Add(a, uint32(aM+bv<<2)))
	eF = aL
gT:
	if E <= O {
		goto gU
	}
gV:
	if eF != am {
		eF = eF + 1
		goto gT
	}
	goto gS
gU:
	hG = yq + E<<1 + eF<<6
	pY = O - E + 1
gW:
	yr = int32(*(*uint16)(unsafe.Add(a, uint32(hG))))
	if yr != 0 {
		goto gX
	}
	pZ = pY - 1
	if pZ != 0 {
		hG = hG + 2
		pY = pZ
		goto gW
	}
	goto gV
gX:
	*(*int32)(unsafe.Add(a, uint32(t))) = bv
	I = bv
	goto bk
bl:
	bw = cy
gY:
	if aL <= am {
		goto gZ
	}
g0:
	if I < bw {
		bw = bw - 1
		goto gY
	}
	goto bm
gZ:
	ys = *(*int32)(unsafe.Add(a, uint32(aM+bw<<2)))
	eG = aL
g1:
	if E <= O {
		goto g2
	}
g3:
	if eG != am {
		eG = eG + 1
		goto g1
	}
	goto g0
g2:
	hH = ys + E<<1 + eG<<6
	p0 = O - E + 1
g4:
	yt = int32(*(*uint16)(unsafe.Add(a, uint32(hH))))
	if yt != 0 {
		goto g5
	}
	p1 = p0 - 1
	if p1 != 0 {
		hH = hH + 2
		p0 = p1
		goto g4
	}
	goto g3
g5:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bw
	U = bw
	goto bn
bo:
	bx = aL
g6:
	if I <= U {
		goto g7
	}
g8:
	if am != bx {
		bx = bx + 1
		goto g6
	}
	goto bp
g7:
	eH = I
g9:
	if E <= O {
		goto ha
	}
hb:
	if eH != U {
		eH = eH + 1
		goto g9
	}
	goto g8
ha:
	yu = *(*int32)(unsafe.Add(a, uint32(aM+eH<<2)))
	hI = yu + bx<<6 + E<<1
	p2 = O - E + 1
hc:
	yv = int32(*(*uint16)(unsafe.Add(a, uint32(hI))))
	if yv != 0 {
		goto hd
	}
	p3 = p2 - 1
	if p3 != 0 {
		hI = hI + 2
		p2 = p3
		goto hc
	}
	goto hb
hd:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bx
	V = bx
	goto bq
br:
	by = am
he:
	if I <= U {
		goto hf
	}
hg:
	if V < by {
		by = by - 1
		goto he
	}
	goto bs
hf:
	eI = I
hh:
	if E <= O {
		goto hi
	}
hj:
	if eI != U {
		eI = eI + 1
		goto hh
	}
	goto hg
hi:
	yw = *(*int32)(unsafe.Add(a, uint32(aM+eI<<2)))
	hJ = yw + by<<6 + E<<1
	p4 = O - E + 1
hk:
	yx = int32(*(*uint16)(unsafe.Add(a, uint32(hJ))))
	if yx != 0 {
		goto hl
	}
	p5 = p4 - 1
	if p5 != 0 {
		hJ = hJ + 2
		p4 = p5
		goto hk
	}
	goto hj
hl:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = by
	aB = by
	goto bt
bu:
	bz = E
hm:
	if I <= U {
		goto hn
	}
ho:
	if bz != O {
		bz = bz + 1
		goto hm
	}
	goto bv
hn:
	eJ = I
hp:
	if V <= aB {
		goto hq
	}
hr:
	if eJ != U {
		eJ = eJ + 1
		goto hp
	}
	goto ho
hq:
	yy = *(*int32)(unsafe.Add(a, uint32(aM+eJ<<2)))
	hK = yy + V<<6 + bz<<1
	p6 = aB - V + 1
hs:
	yz = int32(*(*uint16)(unsafe.Add(a, uint32(hK))))
	if yz != 0 {
		goto ht
	}
	p7 = p6 - 1
	if p7 != 0 {
		hK = hK - -64
		p6 = p7
		goto hs
	}
	goto hr
ht:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bz
	an = bz
	goto bw
bx:
	bA = O
hu:
	if I <= U {
		goto hv
	}
hw:
	if an < bA {
		bA = bA - 1
		goto hu
	}
	goto by
hv:
	eK = I
hx:
	if V <= aB {
		goto hy
	}
hz:
	if eK != U {
		eK = eK + 1
		goto hx
	}
	goto hw
hy:
	yA = *(*int32)(unsafe.Add(a, uint32(aM+eK<<2)))
	hL = yA + V<<6 + bA<<1
	p8 = aB - V + 1
hA:
	yB = int32(*(*uint16)(unsafe.Add(a, uint32(hL))))
	if yB != 0 {
		goto hB
	}
	p9 = p8 - 1
	if p9 != 0 {
		hL = hL - -64
		p8 = p9
		goto hA
	}
	goto hz
hB:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = bA
	eL = bA
	goto bz
bA:
	qf = eL + 1
	qg = 3
	qh = (qf - an) & qg
	hM = qe
	eM = I
hC:
	if V <= aB {
		goto hD
	}
	hP = hM
hE:
	if eM != U {
		hM = hP
		eM = eM + 1
		goto hC
	}
	qy = hP
	goto bB
hD:
	yC = *(*int32)(unsafe.Add(a, uint32(aM+eM<<2)))
	eN = V
	eO = hM
hF:
	if eL < an {
		eQ = eO
		goto M
	}
	qi = yC + an<<1 + eN<<6
	if qh == 0 {
		goto hG
	}
	hN = qi
	qj = an
	qk = eO
	ql = qh
hH:
	qm = hN + 2
	qn = 1
	qo = qj + qn
	yD = int32(*(*uint16)(unsafe.Add(a, uint32(hN))))
	qp = qk + base.B2i32(yD != 0)
	qq = ql - qn
	if qq != 0 {
		hN = qm
		qj = qo
		qk = qp
		ql = qq
		goto hH
	}
	qr = qm
	qs = qo
	hO = qp
hI:
	if uint32(qc) < uint32(qg) {
		eQ = hO
		goto M
	}
	bB = qr
	qt = qf - qs
	qu = hO
hJ:
	yE = int32(*(*uint16)(unsafe.Add(a, uint32(bB))))
	eP = 0
	yF = int32(*(*uint16)(unsafe.Add(a, uint32(bB+2))))
	qv = 4
	yG = int32(*(*uint16)(unsafe.Add(a, uint32(bB+qv))))
	yH = int32(*(*uint16)(unsafe.Add(a, uint32(bB+6))))
	qw = qu + base.B2i32(yE != eP) + base.B2i32(yF != eP) + base.B2i32(yG != eP) + base.B2i32(yH != eP)
	qx = qt - qv
	if qx != 0 {
		bB = bB + 8
		qt = qx
		qu = qw
		goto hJ
	}
	eQ = qw
M:
	if aB != eN {
		eN = eN + 1
		eO = eQ
		goto hF
	}
	hP = eQ
	goto hE
hG:
	qr = qi
	qs = an
	hO = eO
	goto hI
w:
	qP = bC << 2
	in = 255
	*(*int32)(unsafe.Add(a, uint32(hR+qP))) = in
	*(*int32)(unsafe.Add(a, uint32(qP+hS))) = in
	qQ = in
	goto bG
bE:
	yJ = *(*int32)(unsafe.Add(a, uint32(yI+cA<<2)))
	hY = cA<<3 | 4
	cB = hU
	cC = qE
	cD = hV
	cE = hW
	cF = hX
hK:
	if eR < aN {
		eV = cB
		eW = cD
		eX = cE
		eY = cF
		goto N
	}
	qG = 2
	hZ = cC<<(uint(qG)%32) | qG
	h0 = yJ + aN<<1 + cC<<6
	if (aN+eR)&hT != 0 {
		goto hL
	}
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(h0))))
	if cG != 0 {
		goto hM
	}
	qH = cB
	qI = cD
	qJ = cE
	qK = cF
hN:
	h1 = qH
	qL = h0 + 2
	h2 = qI
	h3 = qJ
	h4 = qK
	h5 = aN + hT
hO:
	if aN == eR {
		eV = h1
		eW = h2
		eX = h3
		eY = h4
		goto N
	}
	h6 = h1
	eT = qL
	eU = h5<<3 + 12
	h7 = h2
	h8 = h3
	h9 = h4
	qM = eR + hT - h5
hP:
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(eT))))
	if cH != 0 {
		goto hQ
	}
	ia = h6
	ib = h7
	ic = h8
	id = h9
hR:
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(eT+2))))
	if cI != 0 {
		goto hS
	}
	ie = ia
	ig = ib
	ih = ic
	ii = id
hT:
	qN = qM - 2
	if qN != 0 {
		h6 = ie
		eT = eT + 4
		eU = eU + 16
		h7 = ig
		h8 = ih
		h9 = ii
		qM = qN
		goto hP
	}
	eV = ie
	eW = ig
	eX = ih
	eY = ii
N:
	if cC != qF {
		cB = eV
		cC = cC + 1
		cD = eW
		cE = eX
		cF = eY
		goto hK
	}
	aO = eV
	ij = eW
	ik = eX
	il = eY
	goto bF
hL:
	h1 = cB
	qL = h0
	h2 = cD
	h3 = cE
	h4 = cF
	h5 = aN
	goto hO
hM:
	qH = cB + cG
	qI = cG*(aN<<3|4) + cD
	qJ = cG*hZ + cE
	qK = cG*hY + cF
	goto hN
hQ:
	ia = h6 + cH
	ib = (eU-8)*cH + h7
	ic = cH*hZ + h8
	id = cH*hY + h9
	goto hR
hS:
	ie = ia + cI
	ig = cI*eU + ib
	ih = cI*hZ + ic
	ii = cI*hY + id
	goto hT
bH:
	qU = 2
	eZ = cz << (uint(qU) % 32)
	*(*int32)(unsafe.Add(a, uint32(hS+eZ))) = int32(uint32(qT)>>16) & 255
	yN = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+1)))
	*(*int32)(unsafe.Add(a, uint32(eZ+hR))) = yN
	yO = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	*(*int32)(unsafe.Add(a, uint32(eZ+B)+uint32(_consts[3]))) = 127
	*(*int32)(unsafe.Add(a, uint32(eZ+qB))) = yO
	yP = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(qA+yP<<(uint(qU)%32)))) = 0
	goto bI
bJ:
	zn = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if zn == 0 {
		c9 = x
		bU = e0
		W = u
		aC = F
		goto b
	}
	qV = 0
	qW = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if qV < qW {
		goto hU
	}
hV:
	goto h
hU:
	io = *(*int32)(unsafe.Add(a, uint32(F)+12))
	zo = *(*int32)(unsafe.Add(a, uint32(F)))
	e1 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	qX = 1
	qY = e1 - qX
	ip = qV
hW:
	qZ = ip << 2
	zp = *(*int32)(unsafe.Add(a, uint32(u)))
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ+zp)))
	zq = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[1])))
	q1 = *(*int32)(unsafe.Add(a, uint32(zq+qZ)))
	zr = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if zr != 0 {
		goto hX
	}
	zt = *(*int32)(unsafe.Add(a, uint32(F)+4))
	q2 = q0
	q3 = q1
	iq = 3
	ir = 1
	is = zt
hY:
	if e1 <= 0 {
		goto hZ
	}
	ao = 0
	iu = ao
	iv = ao
	iw = ao
	ix = ao
	iy = ao
	aP = is
	iz = ao
	iA = ao
	iB = ao
	iC = ao
	e2 = q2
	q4 = e1 + qX
	iD = q3
h0:
	e3 = *(*int32)(unsafe.Add(a, uint32(iD)))
	q5 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[2])))
	if q5 < 0 {
		goto O
	}
	if e3 != q5 {
		goto O
	}
	zu = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*uint8)(unsafe.Add(a, uint32(e2))) = uint8(zu)
	*(*int64)(unsafe.Add(a, uint32(aP))) = 0
	sm = iu
	sn = iv
	jF = iw
	jG = ix
	so = iy
	jH = iz
	sp = iA
	sq = iB
	sr = iC
	jI = aP + iq<<1
h1:
	ss = 1
	st = q4 - ss
	if ss < st {
		iu = sm
		iv = sn
		iw = jF
		ix = jG
		iy = so
		aP = jI
		iz = jH
		iA = sp
		iB = sq
		iC = sr
		e2 = e2 + ir
		q4 = st
		iD = iD + ir<<2
		goto h0
	}
	su = jF
	sv = jG
	fm = jI
	sw = jH
h2:
	*(*uint16)(unsafe.Add(a, uint32(fm)+4)) = uint16(sw)
	*(*uint16)(unsafe.Add(a, uint32(fm)+2)) = uint16(sv)
	*(*uint16)(unsafe.Add(a, uint32(fm))) = uint16(su)
	sx = ip + 1
	if sx != qW {
		ip = sx
		goto hW
	}
	goto hV
hX:
	zs = *(*int32)(unsafe.Add(a, uint32(F)+4))
	q2 = q0 + qY
	q3 = q1 + qY*12
	iq = -3
	ir = -1
	is = zs + e1*6 + 6
	goto hY
hZ:
	it = 0
	su = it
	sv = it
	fm = is
	sw = it
	goto h2
O:
	q6 = 255
	e4 = aP + iq<<1
	zv = int32(*(*int16)(unsafe.Add(a, uint32(e4))))
	zw = *(*int32)(unsafe.Add(a, uint32(io+(iy+zv+8)>>4<<2)))
	q7 = zw + int32(uint32(e3)>>16)&q6
	q8 = 0
	if q8 < q7 {
		goto h3
	}
	iE = q8
h4:
	if 255 <= iE {
		goto h5
	}
	iF = iE
h6:
	iG = int32(uint32(iF) >> 3)
	iH = 2
	zx = *(*int32)(unsafe.Add(a, uint32(zo+iG<<(uint(iH)%32))))
	q9 = 255
	zy = int32(*(*int16)(unsafe.Add(a, uint32(e4+iH))))
	ra = 8
	zz = *(*int32)(unsafe.Add(a, uint32(io+(iB+zy+ra)>>4<<(uint(iH)%32))))
	rb = zz + int32(uint32(e3)>>(uint(ra)%32))&q9
	rc = 0
	if rc < rb {
		goto h7
	}
	iI = rc
h8:
	if 255 <= iI {
		goto h9
	}
	iJ = iI
ia:
	rd = 2
	e5 = int32(uint32(iJ) >> (uint(rd) % 32))
	re = 255
	rf = 4
	zA = int32(*(*int16)(unsafe.Add(a, uint32(e4+rf))))
	zB = *(*int32)(unsafe.Add(a, uint32(io+(iC+zA+8)>>(uint(rf)%32)<<(uint(rd)%32))))
	rg = zB + e3&re
	rh = 0
	if rh < rg {
		goto ib
	}
	iK = rh
ic:
	if 255 <= iK {
		goto id
	}
	iL = iK
ie:
	iM = int32(uint32(iL) >> 3)
	ri = zx + e5<<6 + iM<<1
	rj = int32(*(*uint16)(unsafe.Add(a, uint32(ri))))
	if rj != 0 {
		goto ig
	}
	iN = 0
	zC = m.G0
	J = zC - 1408
	m.G0 = J
	rk = 3
	rl = iM << (uint(rk) % 32)
	iO = -32
	rm = 4
	bE = rl&iO | rm
	rn = 2
	ro = e5 << (uint(rn) % 32)
	bF = ro&iO | rn
	rp = iG << (uint(rk) % 32)
	bG = rp&iO | rm
	zD = *(*int32)(unsafe.Add(a, uint32(F)))
	cJ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if cJ <= iN {
		cR = iN
		goto m
	}
	rq = 28
	cK = rl | rq
	iP = 1
	cL = ro | 30
	cM = rp | rq
	cN = u + 2064
	iQ = 2147483647
	iR = J + 384
	rr = cJ
ih:
	bH = *(*int32)(unsafe.Add(a, uint32(cN-2048)))
	if bH < bG {
		goto ii
	}
	if cM < bH {
		goto ij
	}
	if (bG+cM)>>(uint(iP)%32) < bH {
		goto ik
	}
	ru = cM
il:
	cO = 0
	iS = ru
P:
	rv = (bH - iS) << 1
	bI = *(*int32)(unsafe.Add(a, uint32(cN-1024)))
	if bI < bF {
		goto im
	}
	if cL < bI {
		goto in
	}
	if (bF+cL)>>(uint(iP)%32) < bI {
		goto io
	}
	ry = cL
ip:
	cP = cO
	iT = ry
Q:
	rz = (bI - iT) * 3
	bJ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if bJ < bE {
		goto iq
	}
	if cK < bJ {
		goto ir
	}
	if (bE+cK)>>(uint(iP)%32) < bJ {
		goto is
	}
	rC = cK
it:
	iU = cP
	iV = rC
R:
	*(*int32)(unsafe.Add(a, uint32(iR))) = iU
	rD = bJ - iV
	rE = rz*rz + rv*rv + rD*rD
	if rE < iQ {
		goto iu
	}
	cQ = iQ
iv:
	rF = 4
	rG = rr - 1
	if rG != 0 {
		cN = cN + rF
		iQ = cQ
		iR = iR + rF
		rr = rG
		goto ih
	}
	e6 = 0
	if cJ != 1 {
		goto iw
	}
	iX = e6
	fc = e6
ix:
	zH = *(*int32)(unsafe.Add(a, uint32(J+384+iX<<2)))
	if cQ < zH {
		cR = fc
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(J+128+fc))) = uint8(iX)
	cR = fc + 1
m:
	iY = iN
iy:
	fd = J + 384 + iY
	fH = 9223372034707292159
	*(*int64)(unsafe.Add(a, uint32(fd))) = fH
	*(*int64)(unsafe.Add(a, uint32(fd+24))) = fH
	*(*int64)(unsafe.Add(a, uint32(fd+16))) = fH
	*(*int64)(unsafe.Add(a, uint32(fd+8))) = fH
	rI = iY + 32
	if rI != 512 {
		iY = rI
		goto iy
	}
	if 0 < cR {
		goto iz
	}
iA:
	e = J
	jA = 0
iB:
	z0 = *(*int32)(unsafe.Add(a, uint32(jA+(zD+iG&1073741820<<2))))
	n = z0 + e5&-8<<6 + iM&-4<<1
	z1 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	g = 1
	z2 = z1 + g
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(z2)
	z3 = int32(*(*uint8)(unsafe.Add(a, uint32(e+g))))
	z4 = z3 + g
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(z4)
	z5 = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	z6 = z5 + g
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(z6)
	z7 = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	z8 = z7 + g
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(z8)
	sh = 4
	z9 = int32(*(*uint8)(unsafe.Add(a, uint32(e+sh))))
	Aa = z9 + g
	*(*uint16)(unsafe.Add(a, uint32(n - -64))) = uint16(Aa)
	Ab = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	Ac = Ab + g
	*(*uint16)(unsafe.Add(a, uint32(n+66))) = uint16(Ac)
	Ad = int32(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	Ae = Ad + g
	*(*uint16)(unsafe.Add(a, uint32(n+68))) = uint16(Ae)
	Af = int32(*(*uint8)(unsafe.Add(a, uint32(e+7))))
	Ag = Af + g
	*(*uint16)(unsafe.Add(a, uint32(n+70))) = uint16(Ag)
	Ah = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	Ai = Ah + g
	*(*uint16)(unsafe.Add(a, uint32(n+128))) = uint16(Ai)
	Aj = int32(*(*uint8)(unsafe.Add(a, uint32(e+9))))
	Ak = Aj + g
	*(*uint16)(unsafe.Add(a, uint32(n+130))) = uint16(Ak)
	Al = int32(*(*uint8)(unsafe.Add(a, uint32(e+10))))
	Am = Al + g
	*(*uint16)(unsafe.Add(a, uint32(n+132))) = uint16(Am)
	An = int32(*(*uint8)(unsafe.Add(a, uint32(e+11))))
	Ao = An + g
	*(*uint16)(unsafe.Add(a, uint32(n+134))) = uint16(Ao)
	Ap = int32(*(*uint8)(unsafe.Add(a, uint32(e+12))))
	Aq = Ap + g
	*(*uint16)(unsafe.Add(a, uint32(n+192))) = uint16(Aq)
	Ar = int32(*(*uint8)(unsafe.Add(a, uint32(e+13))))
	As = Ar + g
	*(*uint16)(unsafe.Add(a, uint32(n+194))) = uint16(As)
	At = int32(*(*uint8)(unsafe.Add(a, uint32(e+14))))
	Au = At + g
	*(*uint16)(unsafe.Add(a, uint32(n+196))) = uint16(Au)
	Av = int32(*(*uint8)(unsafe.Add(a, uint32(e+15))))
	Aw = Av + g
	*(*uint16)(unsafe.Add(a, uint32(n+198))) = uint16(Aw)
	si = 16
	Ax = int32(*(*uint8)(unsafe.Add(a, uint32(e+si))))
	Ay = Ax + g
	*(*uint16)(unsafe.Add(a, uint32(n+256))) = uint16(Ay)
	Az = int32(*(*uint8)(unsafe.Add(a, uint32(e+17))))
	AA = Az + g
	*(*uint16)(unsafe.Add(a, uint32(n+258))) = uint16(AA)
	AB = int32(*(*uint8)(unsafe.Add(a, uint32(e+18))))
	AC = AB + g
	*(*uint16)(unsafe.Add(a, uint32(n+260))) = uint16(AC)
	AD = int32(*(*uint8)(unsafe.Add(a, uint32(e+19))))
	AE = AD + g
	*(*uint16)(unsafe.Add(a, uint32(n+262))) = uint16(AE)
	AF = int32(*(*uint8)(unsafe.Add(a, uint32(e+20))))
	AG = AF + g
	*(*uint16)(unsafe.Add(a, uint32(n+320))) = uint16(AG)
	AH = int32(*(*uint8)(unsafe.Add(a, uint32(e+21))))
	AI = AH + g
	*(*uint16)(unsafe.Add(a, uint32(n+322))) = uint16(AI)
	AJ = int32(*(*uint8)(unsafe.Add(a, uint32(e+22))))
	AK = AJ + g
	*(*uint16)(unsafe.Add(a, uint32(n+324))) = uint16(AK)
	AL = int32(*(*uint8)(unsafe.Add(a, uint32(e+23))))
	AM = AL + g
	*(*uint16)(unsafe.Add(a, uint32(n+326))) = uint16(AM)
	AN = int32(*(*uint8)(unsafe.Add(a, uint32(e+24))))
	AO = AN + g
	*(*uint16)(unsafe.Add(a, uint32(n+384))) = uint16(AO)
	AP = int32(*(*uint8)(unsafe.Add(a, uint32(e+25))))
	AQ = AP + g
	*(*uint16)(unsafe.Add(a, uint32(n+386))) = uint16(AQ)
	AR = int32(*(*uint8)(unsafe.Add(a, uint32(e+26))))
	AS = AR + g
	*(*uint16)(unsafe.Add(a, uint32(n+388))) = uint16(AS)
	AT = int32(*(*uint8)(unsafe.Add(a, uint32(e+27))))
	AU = AT + g
	*(*uint16)(unsafe.Add(a, uint32(n+390))) = uint16(AU)
	AV = int32(*(*uint8)(unsafe.Add(a, uint32(e+28))))
	AW = AV + g
	*(*uint16)(unsafe.Add(a, uint32(n+448))) = uint16(AW)
	AX = int32(*(*uint8)(unsafe.Add(a, uint32(e+29))))
	AY = AX + g
	*(*uint16)(unsafe.Add(a, uint32(n+450))) = uint16(AY)
	AZ = int32(*(*uint8)(unsafe.Add(a, uint32(e+30))))
	A0 = AZ + g
	*(*uint16)(unsafe.Add(a, uint32(n+452))) = uint16(A0)
	A1 = int32(*(*uint8)(unsafe.Add(a, uint32(e+31))))
	A2 = A1 + g
	*(*uint16)(unsafe.Add(a, uint32(n+454))) = uint16(A2)
	sj = jA + sh
	if sj != si {
		e = e + 32
		jA = sj
		goto iB
	}
	m.G0 = J + 1408
	A3 = int32(*(*uint16)(unsafe.Add(a, uint32(ri))))
	sk = A3
iC:
	sl = sk&65535 - 1
	*(*uint8)(unsafe.Add(a, uint32(e2))) = uint8(sl)
	jB = sl << 2
	A4 = *(*int32)(unsafe.Add(a, uint32(u+2064+jB)))
	fj = iL - A4
	jC = 3
	A5 = fj*jC + iz
	*(*uint16)(unsafe.Add(a, uint32(aP)+4)) = uint16(A5)
	A6 = *(*int32)(unsafe.Add(a, uint32(jB+(u+1040))))
	fk = iJ - A6
	A7 = fk*jC + ix
	*(*uint16)(unsafe.Add(a, uint32(aP)+2)) = uint16(A7)
	A8 = *(*int32)(unsafe.Add(a, uint32(jB+(u+16))))
	fl = iF - A8
	A9 = fl*jC + iw
	*(*uint16)(unsafe.Add(a, uint32(aP))) = uint16(A9)
	jD = 7
	jE = 5
	sm = fk
	sn = fj
	jF = fl*jE + iA
	jG = fk*jE + iu
	so = fl * jD
	jH = fj*jE + iv
	sp = fl
	sq = fk * jD
	sr = fj * jD
	jI = e4
	goto h1
h3:
	iE = q7
	goto h4
h5:
	iF = q6
	goto h6
h7:
	iI = rb
	goto h8
h9:
	iJ = q9
	goto ia
ib:
	iK = rg
	goto ic
id:
	iL = re
	goto ie
ig:
	sk = rj
	goto iC
ii:
	rs = (bH - bG) << 1
	cO = rs * rs
	iS = cM
	goto P
ij:
	rt = (bH - cM) << 1
	cO = rt * rt
	iS = bG
	goto P
ik:
	ru = bG
	goto il
im:
	rw = (bI - bF) * 3
	cP = rw*rw + cO
	iT = cL
	goto Q
in:
	rx = (bI - cL) * 3
	cP = rx*rx + cO
	iT = bF
	goto Q
io:
	ry = bF
	goto ip
iq:
	rA = bJ - bE
	iU = rA*rA + cP
	iV = cK
	goto R
ir:
	rB = bJ - cK
	iU = rB*rB + cP
	iV = bE
	goto R
is:
	rC = bE
	goto it
iu:
	cQ = rE
	goto iv
iw:
	e7 = J + 384
	e8 = e6
	e9 = e6
iD:
	zE = *(*int32)(unsafe.Add(a, uint32(e7)))
	if zE <= cQ {
		goto iE
	}
	fa = e9
iF:
	zF = *(*int32)(unsafe.Add(a, uint32(e7+4)))
	if zF <= cQ {
		goto iG
	}
	fb = fa
iH:
	iW = e8 + 2
	if cJ&2147483646 != iW {
		e7 = e7 + 8
		e8 = iW
		e9 = fb
		goto iD
	}
	if cJ&1 == 0 {
		cR = fb
		goto m
	}
	iX = iW
	fc = fb
	goto ix
iE:
	*(*uint8)(unsafe.Add(a, uint32(J+128+e9))) = uint8(e8)
	fa = e9 + 1
	goto iF
iG:
	rH = 1
	zG = e8 + rH
	*(*uint8)(unsafe.Add(a, uint32(J+128+fa))) = uint8(zG)
	fb = fa + rH
	goto iH
iz:
	iZ = 0
iI:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(J+128+iZ))))
	i0 = y << 2
	zI = *(*int32)(unsafe.Add(a, uint32(u+2064+i0)))
	i1 = bE - zI
	i2 = i1 << 4
	fe = i2 + 320
	ff = i2 + 192
	fg = i2 - -64
	zJ = *(*int32)(unsafe.Add(a, uint32(i0+(u+16))))
	rJ = bG - zJ
	i3 = rJ << 6
	rK = *(*int32)(unsafe.Add(a, uint32(i0+(u+1040))))
	rL = bF - rK
	rM = rL*72 + 144
	rN = rL * 3
	rO = rJ << 1
	rP = rN*rN + rO*rO + i1*i1
	i4 = J + 384
	i5 = rP
	i7 = rM
	i9 = 0
	aQ = i4
	cS = i5
	i6 = i7
	i8 = i9
iJ:
	fh = i8 + J
	zK = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if cS < zK {
		goto iK
	}
iL:
	ja = cS + fg
	rQ = aQ + 4
	zL = *(*int32)(unsafe.Add(a, uint32(rQ)))
	if ja < zL {
		goto iM
	}
iN:
	jb = ja + ff
	rR = aQ + 8
	zM = *(*int32)(unsafe.Add(a, uint32(rR)))
	if jb < zM {
		goto iO
	}
iP:
	rS = fe + jb
	rT = aQ + 12
	zN = *(*int32)(unsafe.Add(a, uint32(rT)))
	if rS < zN {
		goto iQ
	}
iR:
	rU = aQ + 16
	jc = i8 + 4
	if jc != 32 {
		i4 = rU
		i5 = cS + i6
		i7 = i6 + 288
		i9 = jc
		aQ = i4
		cS = i5
		i6 = i7
		i8 = i9
		goto iJ
	}
	rV = jc + J
	rW = i3 + 256 + rP
	jd = rU
	je = rW
	jg = 0
	ji = rM
	aR = jd
	cT = je
	jf = jg
	jh = ji
iS:
	fi = jf + rV
	zO = *(*int32)(unsafe.Add(a, uint32(aR)))
	if cT < zO {
		goto iT
	}
iU:
	jj = cT + fg
	rX = aR + 4
	zP = *(*int32)(unsafe.Add(a, uint32(rX)))
	if jj < zP {
		goto iV
	}
iW:
	jk = jj + ff
	rY = aR + 8
	zQ = *(*int32)(unsafe.Add(a, uint32(rY)))
	if jk < zQ {
		goto iX
	}
iY:
	rZ = fe + jk
	r0 = aR + 12
	zR = *(*int32)(unsafe.Add(a, uint32(r0)))
	if rZ < zR {
		goto iZ
	}
i0:
	r1 = aR + 16
	jl = jf + 4
	if jl != 32 {
		jd = r1
		je = cT + jh
		jg = jl
		ji = jh + 288
		aR = jd
		cT = je
		jf = jg
		jh = ji
		goto iS
	}
	r2 = int32(uint32(e5)>>3)*2304 - rK*72
	r3 = rW + i3 + 768
	jm = r1
	jn = jl + rV
	jo = r3
	jq = 288
	aS = jm
	bK = jn
	cU = jo
	jp = jq
i1:
	zS = *(*int32)(unsafe.Add(a, uint32(aS)))
	if cU < zS {
		goto i2
	}
i3:
	jr = cU + fg
	r4 = aS + 4
	zT = *(*int32)(unsafe.Add(a, uint32(r4)))
	if jr < zT {
		goto i4
	}
i5:
	js = jr + ff
	r5 = aS + 8
	zU = *(*int32)(unsafe.Add(a, uint32(r5)))
	if js < zU {
		goto i6
	}
i7:
	r6 = js + fe
	r7 = aS + 12
	zV = *(*int32)(unsafe.Add(a, uint32(r7)))
	if r6 < zV {
		goto i8
	}
i9:
	r8 = bK + 4
	r9 = aS + 16
	sa = jp + 288
	if sa != 2592 {
		jm = r9
		jn = r8
		jo = cU + (r2 + jp)
		jq = sa
		aS = jm
		bK = jn
		cU = jo
		jp = jq
		goto i1
	}
	jt = r9
	ju = r8
	jv = r3 + i3 + 1280
	jx = 288
	aT = jt
	bL = ju
	cV = jv
	jw = jx
ja:
	zW = *(*int32)(unsafe.Add(a, uint32(aT)))
	if cV < zW {
		goto jb
	}
jc:
	jy = cV + fg
	sb = aT + 4
	zX = *(*int32)(unsafe.Add(a, uint32(sb)))
	if jy < zX {
		goto jd
	}
je:
	jz = jy + ff
	sc = aT + 8
	zY = *(*int32)(unsafe.Add(a, uint32(sc)))
	if jz < zY {
		goto jf
	}
jg:
	sd = jz + fe
	se = aT + 12
	zZ = *(*int32)(unsafe.Add(a, uint32(se)))
	if sd < zZ {
		goto jh
	}
ji:
	sf = jw + 288
	if sf != 2592 {
		jt = aT + 16
		ju = bL + 4
		jv = cV + (r2 + jw)
		jx = sf
		aT = jt
		bL = ju
		cV = jv
		jw = jx
		goto ja
	}
	sg = iZ + 1
	if sg != cR {
		iZ = sg
		goto iI
	}
	goto iA
iK:
	*(*uint8)(unsafe.Add(a, uint32(fh))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cS
	goto iL
iM:
	*(*int32)(unsafe.Add(a, uint32(rQ))) = ja
	*(*uint8)(unsafe.Add(a, uint32(fh+1))) = uint8(y)
	goto iN
iO:
	*(*int32)(unsafe.Add(a, uint32(rR))) = jb
	*(*uint8)(unsafe.Add(a, uint32(fh+2))) = uint8(y)
	goto iP
iQ:
	*(*int32)(unsafe.Add(a, uint32(rT))) = rS
	*(*uint8)(unsafe.Add(a, uint32(fh+3))) = uint8(y)
	goto iR
iT:
	*(*uint8)(unsafe.Add(a, uint32(fi))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(aR))) = cT
	goto iU
iV:
	*(*int32)(unsafe.Add(a, uint32(rX))) = jj
	*(*uint8)(unsafe.Add(a, uint32(fi+1))) = uint8(y)
	goto iW
iX:
	*(*int32)(unsafe.Add(a, uint32(rY))) = jk
	*(*uint8)(unsafe.Add(a, uint32(fi+2))) = uint8(y)
	goto iY
iZ:
	*(*int32)(unsafe.Add(a, uint32(r0))) = rZ
	*(*uint8)(unsafe.Add(a, uint32(fi+3))) = uint8(y)
	goto i0
i2:
	*(*uint8)(unsafe.Add(a, uint32(bK))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(aS))) = cU
	goto i3
i4:
	*(*uint8)(unsafe.Add(a, uint32(bK+1))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(r4))) = jr
	goto i5
i6:
	*(*uint8)(unsafe.Add(a, uint32(bK+2))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(r5))) = js
	goto i7
i8:
	*(*uint8)(unsafe.Add(a, uint32(bK+3))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(r7))) = r6
	goto i9
jb:
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(aT))) = cV
	goto jc
jd:
	*(*uint8)(unsafe.Add(a, uint32(bL+1))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(sb))) = jy
	goto je
jf:
	*(*uint8)(unsafe.Add(a, uint32(bL+2))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(sc))) = jz
	goto jg
jh:
	*(*uint8)(unsafe.Add(a, uint32(bL+3))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(se))) = sd
	goto ji
x:
	sE = 31
	jM = int32(uint32(fn)>>19) & sE
	Bg = *(*int32)(unsafe.Add(a, uint32(Ba+jM<<2)))
	fo = int32(uint32(fn)>>10) & 63
	jN = int32(uint32(fn)>>3) & sE
	sF = Bg + fo<<6 + jN<<1
	sG = int32(*(*uint16)(unsafe.Add(a, uint32(sF))))
	if sG != 0 {
		goto jj
	}
	jO = 0
	Bh = m.G0
	K = Bh - 1408
	m.G0 = K
	sH = 3
	sI = jN << (uint(sH) % 32)
	jP = -32
	sJ = 4
	bM = sI&jP | sJ
	sK = 2
	sL = fo << (uint(sK) % 32)
	bN = sL&jP | sK
	sM = jM << (uint(sH) % 32)
	bO = sM&jP | sJ
	Bi = *(*int32)(unsafe.Add(a, uint32(F)))
	cW = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if cW <= jO {
		c4 = jO
		goto n
	}
	sN = 28
	cX = sI | sN
	jQ = 1
	cY = sL | 30
	cZ = sM | sN
	c0 = u + 2064
	jR = 2147483647
	jS = K + 384
	sO = cW
jk:
	bP = *(*int32)(unsafe.Add(a, uint32(c0-2048)))
	if bP < bO {
		goto jl
	}
	if cZ < bP {
		goto jm
	}
	if (bO+cZ)>>(uint(jQ)%32) < bP {
		goto jn
	}
	sR = cZ
jo:
	c1 = 0
	jT = sR
S:
	sS = (bP - jT) << 1
	bQ = *(*int32)(unsafe.Add(a, uint32(c0-1024)))
	if bQ < bN {
		goto jp
	}
	if cY < bQ {
		goto jq
	}
	if (bN+cY)>>(uint(jQ)%32) < bQ {
		goto jr
	}
	sV = cY
js:
	c2 = c1
	jU = sV
T:
	sW = (bQ - jU) * 3
	bR = *(*int32)(unsafe.Add(a, uint32(c0)))
	if bR < bM {
		goto jt
	}
	if cX < bR {
		goto ju
	}
	if (bM+cX)>>(uint(jQ)%32) < bR {
		goto jv
	}
	sZ = cX
jw:
	jV = c2
	jW = sZ
U:
	*(*int32)(unsafe.Add(a, uint32(jS))) = jV
	s0 = bR - jW
	s1 = sW*sW + sS*sS + s0*s0
	if s1 < jR {
		goto jx
	}
	c3 = jR
jy:
	s2 = 4
	s3 = sO - 1
	if s3 != 0 {
		c0 = c0 + s2
		jR = c3
		jS = jS + s2
		sO = s3
		goto jk
	}
	fp = 0
	if cW != 1 {
		goto jz
	}
	jY = fp
	fv = fp
jA:
	Bm = *(*int32)(unsafe.Add(a, uint32(K+384+jY<<2)))
	if c3 < Bm {
		c4 = fv
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(K+128+fv))) = uint8(jY)
	c4 = fv + 1
n:
	jZ = jO
jB:
	fw = K + 384 + jZ
	fI = 9223372034707292159
	*(*int64)(unsafe.Add(a, uint32(fw))) = fI
	*(*int64)(unsafe.Add(a, uint32(fw+24))) = fI
	*(*int64)(unsafe.Add(a, uint32(fw+16))) = fI
	*(*int64)(unsafe.Add(a, uint32(fw+8))) = fI
	s5 = jZ + 32
	if s5 != 512 {
		jZ = s5
		goto jB
	}
	if 0 < c4 {
		goto jC
	}
jD:
	f = K
	kB = 0
jE:
	BF = *(*int32)(unsafe.Add(a, uint32(kB+(Bi+jM&1073741820<<2))))
	o = BF + fo&-8<<6 + jN&-4<<1
	BG = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	h = 1
	BH = BG + h
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(BH)
	BI = int32(*(*uint8)(unsafe.Add(a, uint32(f+h))))
	BJ = BI + h
	*(*uint16)(unsafe.Add(a, uint32(o)+2)) = uint16(BJ)
	BK = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	BL = BK + h
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(BL)
	BM = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	BN = BM + h
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(BN)
	tE = 4
	BO = int32(*(*uint8)(unsafe.Add(a, uint32(f+tE))))
	BP = BO + h
	*(*uint16)(unsafe.Add(a, uint32(o - -64))) = uint16(BP)
	BQ = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	BR = BQ + h
	*(*uint16)(unsafe.Add(a, uint32(o+66))) = uint16(BR)
	BS = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	BT = BS + h
	*(*uint16)(unsafe.Add(a, uint32(o+68))) = uint16(BT)
	BU = int32(*(*uint8)(unsafe.Add(a, uint32(f+7))))
	BV = BU + h
	*(*uint16)(unsafe.Add(a, uint32(o+70))) = uint16(BV)
	BW = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	BX = BW + h
	*(*uint16)(unsafe.Add(a, uint32(o+128))) = uint16(BX)
	BY = int32(*(*uint8)(unsafe.Add(a, uint32(f+9))))
	BZ = BY + h
	*(*uint16)(unsafe.Add(a, uint32(o+130))) = uint16(BZ)
	B0 = int32(*(*uint8)(unsafe.Add(a, uint32(f+10))))
	B1 = B0 + h
	*(*uint16)(unsafe.Add(a, uint32(o+132))) = uint16(B1)
	B2 = int32(*(*uint8)(unsafe.Add(a, uint32(f+11))))
	B3 = B2 + h
	*(*uint16)(unsafe.Add(a, uint32(o+134))) = uint16(B3)
	B4 = int32(*(*uint8)(unsafe.Add(a, uint32(f+12))))
	B5 = B4 + h
	*(*uint16)(unsafe.Add(a, uint32(o+192))) = uint16(B5)
	B6 = int32(*(*uint8)(unsafe.Add(a, uint32(f+13))))
	B7 = B6 + h
	*(*uint16)(unsafe.Add(a, uint32(o+194))) = uint16(B7)
	B8 = int32(*(*uint8)(unsafe.Add(a, uint32(f+14))))
	B9 = B8 + h
	*(*uint16)(unsafe.Add(a, uint32(o+196))) = uint16(B9)
	Ca = int32(*(*uint8)(unsafe.Add(a, uint32(f+15))))
	Cb = Ca + h
	*(*uint16)(unsafe.Add(a, uint32(o+198))) = uint16(Cb)
	tF = 16
	Cc = int32(*(*uint8)(unsafe.Add(a, uint32(f+tF))))
	Cd = Cc + h
	*(*uint16)(unsafe.Add(a, uint32(o+256))) = uint16(Cd)
	Ce = int32(*(*uint8)(unsafe.Add(a, uint32(f+17))))
	Cf = Ce + h
	*(*uint16)(unsafe.Add(a, uint32(o+258))) = uint16(Cf)
	Cg = int32(*(*uint8)(unsafe.Add(a, uint32(f+18))))
	Ch = Cg + h
	*(*uint16)(unsafe.Add(a, uint32(o+260))) = uint16(Ch)
	Ci = int32(*(*uint8)(unsafe.Add(a, uint32(f+19))))
	Cj = Ci + h
	*(*uint16)(unsafe.Add(a, uint32(o+262))) = uint16(Cj)
	Ck = int32(*(*uint8)(unsafe.Add(a, uint32(f+20))))
	Cl = Ck + h
	*(*uint16)(unsafe.Add(a, uint32(o+320))) = uint16(Cl)
	Cm = int32(*(*uint8)(unsafe.Add(a, uint32(f+21))))
	Cn = Cm + h
	*(*uint16)(unsafe.Add(a, uint32(o+322))) = uint16(Cn)
	Co = int32(*(*uint8)(unsafe.Add(a, uint32(f+22))))
	Cp = Co + h
	*(*uint16)(unsafe.Add(a, uint32(o+324))) = uint16(Cp)
	Cq = int32(*(*uint8)(unsafe.Add(a, uint32(f+23))))
	Cr = Cq + h
	*(*uint16)(unsafe.Add(a, uint32(o+326))) = uint16(Cr)
	Cs = int32(*(*uint8)(unsafe.Add(a, uint32(f+24))))
	Ct = Cs + h
	*(*uint16)(unsafe.Add(a, uint32(o+384))) = uint16(Ct)
	Cu = int32(*(*uint8)(unsafe.Add(a, uint32(f+25))))
	Cv = Cu + h
	*(*uint16)(unsafe.Add(a, uint32(o+386))) = uint16(Cv)
	Cw = int32(*(*uint8)(unsafe.Add(a, uint32(f+26))))
	Cx = Cw + h
	*(*uint16)(unsafe.Add(a, uint32(o+388))) = uint16(Cx)
	Cy = int32(*(*uint8)(unsafe.Add(a, uint32(f+27))))
	Cz = Cy + h
	*(*uint16)(unsafe.Add(a, uint32(o+390))) = uint16(Cz)
	CA = int32(*(*uint8)(unsafe.Add(a, uint32(f+28))))
	CB = CA + h
	*(*uint16)(unsafe.Add(a, uint32(o+448))) = uint16(CB)
	CC = int32(*(*uint8)(unsafe.Add(a, uint32(f+29))))
	CD = CC + h
	*(*uint16)(unsafe.Add(a, uint32(o+450))) = uint16(CD)
	CE = int32(*(*uint8)(unsafe.Add(a, uint32(f+30))))
	CF = CE + h
	*(*uint16)(unsafe.Add(a, uint32(o+452))) = uint16(CF)
	CG = int32(*(*uint8)(unsafe.Add(a, uint32(f+31))))
	CH = CG + h
	*(*uint16)(unsafe.Add(a, uint32(o+454))) = uint16(CH)
	tG = kB + tE
	if tG != tF {
		f = f + 32
		kB = tG
		goto jE
	}
	m.G0 = K + 1408
	CI = int32(*(*uint8)(unsafe.Add(a, uint32(sF))))
	tH = CI
jF:
	tI = tH - 1
	goto bM
jj:
	tH = sG
	goto jF
jl:
	sP = (bP - bO) << 1
	c1 = sP * sP
	jT = cZ
	goto S
jm:
	sQ = (bP - cZ) << 1
	c1 = sQ * sQ
	jT = bO
	goto S
jn:
	sR = bO
	goto jo
jp:
	sT = (bQ - bN) * 3
	c2 = sT*sT + c1
	jU = cY
	goto T
jq:
	sU = (bQ - cY) * 3
	c2 = sU*sU + c1
	jU = bN
	goto T
jr:
	sV = bN
	goto js
jt:
	sX = bR - bM
	jV = sX*sX + c2
	jW = cX
	goto U
ju:
	sY = bR - cX
	jV = sY*sY + c2
	jW = bM
	goto U
jv:
	sZ = bM
	goto jw
jx:
	c3 = s1
	goto jy
jz:
	fq = K + 384
	fr = fp
	fs = fp
jG:
	Bj = *(*int32)(unsafe.Add(a, uint32(fq)))
	if Bj <= c3 {
		goto jH
	}
	ft = fs
jI:
	Bk = *(*int32)(unsafe.Add(a, uint32(fq+4)))
	if Bk <= c3 {
		goto jJ
	}
	fu = ft
jK:
	jX = fr + 2
	if cW&2147483646 != jX {
		fq = fq + 8
		fr = jX
		fs = fu
		goto jG
	}
	if cW&1 == 0 {
		c4 = fu
		goto n
	}
	jY = jX
	fv = fu
	goto jA
jH:
	*(*uint8)(unsafe.Add(a, uint32(K+128+fs))) = uint8(fr)
	ft = fs + 1
	goto jI
jJ:
	s4 = 1
	Bl = fr + s4
	*(*uint8)(unsafe.Add(a, uint32(K+128+ft))) = uint8(Bl)
	fu = ft + s4
	goto jK
jC:
	j0 = 0
jL:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(K+128+j0))))
	j1 = z << 2
	Bn = *(*int32)(unsafe.Add(a, uint32(u+2064+j1)))
	j2 = bM - Bn
	j3 = j2 << 4
	fx = j3 + 320
	fy = j3 + 192
	fz = j3 - -64
	Bo = *(*int32)(unsafe.Add(a, uint32(j1+(u+16))))
	s6 = bO - Bo
	j4 = s6 << 6
	s7 = *(*int32)(unsafe.Add(a, uint32(j1+(u+1040))))
	s8 = bN - s7
	s9 = s8*72 + 144
	ta = s8 * 3
	tb = s6 << 1
	tc = ta*ta + tb*tb + j2*j2
	j5 = K + 384
	j6 = tc
	j8 = s9
	ka = 0
	aU = j5
	c5 = j6
	j7 = j8
	j9 = ka
jM:
	fA = j9 + K
	Bp = *(*int32)(unsafe.Add(a, uint32(aU)))
	if c5 < Bp {
		goto jN
	}
jO:
	kb = c5 + fz
	td = aU + 4
	Bq = *(*int32)(unsafe.Add(a, uint32(td)))
	if kb < Bq {
		goto jP
	}
jQ:
	kc = kb + fy
	te = aU + 8
	Br = *(*int32)(unsafe.Add(a, uint32(te)))
	if kc < Br {
		goto jR
	}
jS:
	tf = fx + kc
	tg = aU + 12
	Bs = *(*int32)(unsafe.Add(a, uint32(tg)))
	if tf < Bs {
		goto jT
	}
jU:
	th = aU + 16
	kd = j9 + 4
	if kd != 32 {
		j5 = th
		j6 = c5 + j7
		j8 = j7 + 288
		ka = kd
		aU = j5
		c5 = j6
		j7 = j8
		j9 = ka
		goto jM
	}
	ti = kd + K
	tj = j4 + 256 + tc
	ke = th
	kf = tj
	kh = 0
	kj = s9
	aV = ke
	c6 = kf
	kg = kh
	ki = kj
jV:
	fB = kg + ti
	Bt = *(*int32)(unsafe.Add(a, uint32(aV)))
	if c6 < Bt {
		goto jW
	}
jX:
	kk = c6 + fz
	tk = aV + 4
	Bu = *(*int32)(unsafe.Add(a, uint32(tk)))
	if kk < Bu {
		goto jY
	}
jZ:
	kl = kk + fy
	tl = aV + 8
	Bv = *(*int32)(unsafe.Add(a, uint32(tl)))
	if kl < Bv {
		goto j0
	}
j1:
	tm = fx + kl
	tn = aV + 12
	Bw = *(*int32)(unsafe.Add(a, uint32(tn)))
	if tm < Bw {
		goto j2
	}
j3:
	to = aV + 16
	km = kg + 4
	if km != 32 {
		ke = to
		kf = c6 + ki
		kh = km
		kj = ki + 288
		aV = ke
		c6 = kf
		kg = kh
		ki = kj
		goto jV
	}
	tp = int32(uint32(fo)>>3)*2304 - s7*72
	tq = tj + j4 + 768
	kn = to
	ko = km + ti
	kp = tq
	kr = 288
	aW = kn
	bS = ko
	c7 = kp
	kq = kr
j4:
	Bx = *(*int32)(unsafe.Add(a, uint32(aW)))
	if c7 < Bx {
		goto j5
	}
j6:
	ks = c7 + fz
	tr = aW + 4
	By = *(*int32)(unsafe.Add(a, uint32(tr)))
	if ks < By {
		goto j7
	}
j8:
	kt = ks + fy
	ts = aW + 8
	Bz = *(*int32)(unsafe.Add(a, uint32(ts)))
	if kt < Bz {
		goto j9
	}
ka:
	tt = kt + fx
	tu = aW + 12
	BA = *(*int32)(unsafe.Add(a, uint32(tu)))
	if tt < BA {
		goto kb
	}
kc:
	tv = bS + 4
	tw = aW + 16
	tx = kq + 288
	if tx != 2592 {
		kn = tw
		ko = tv
		kp = c7 + (tp + kq)
		kr = tx
		aW = kn
		bS = ko
		c7 = kp
		kq = kr
		goto j4
	}
	ku = tw
	kv = tv
	kw = tq + j4 + 1280
	ky = 288
	aX = ku
	bT = kv
	c8 = kw
	kx = ky
kd:
	BB = *(*int32)(unsafe.Add(a, uint32(aX)))
	if c8 < BB {
		goto ke
	}
kf:
	kz = c8 + fz
	ty = aX + 4
	BC = *(*int32)(unsafe.Add(a, uint32(ty)))
	if kz < BC {
		goto kg
	}
kh:
	kA = kz + fy
	tz = aX + 8
	BD = *(*int32)(unsafe.Add(a, uint32(tz)))
	if kA < BD {
		goto ki
	}
kj:
	tA = kA + fx
	tB = aX + 12
	BE = *(*int32)(unsafe.Add(a, uint32(tB)))
	if tA < BE {
		goto kk
	}
kl:
	tC = kx + 288
	if tC != 2592 {
		ku = aX + 16
		kv = bT + 4
		kw = c8 + (tp + kx)
		ky = tC
		aX = ku
		bT = kv
		c8 = kw
		kx = ky
		goto kd
	}
	tD = j0 + 1
	if tD != c4 {
		j0 = tD
		goto jL
	}
	goto jD
jN:
	*(*uint8)(unsafe.Add(a, uint32(fA))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(aU))) = c5
	goto jO
jP:
	*(*int32)(unsafe.Add(a, uint32(td))) = kb
	*(*uint8)(unsafe.Add(a, uint32(fA+1))) = uint8(z)
	goto jQ
jR:
	*(*int32)(unsafe.Add(a, uint32(te))) = kc
	*(*uint8)(unsafe.Add(a, uint32(fA+2))) = uint8(z)
	goto jS
jT:
	*(*int32)(unsafe.Add(a, uint32(tg))) = tf
	*(*uint8)(unsafe.Add(a, uint32(fA+3))) = uint8(z)
	goto jU
jW:
	*(*uint8)(unsafe.Add(a, uint32(fB))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(aV))) = c6
	goto jX
jY:
	*(*int32)(unsafe.Add(a, uint32(tk))) = kk
	*(*uint8)(unsafe.Add(a, uint32(fB+1))) = uint8(z)
	goto jZ
j0:
	*(*int32)(unsafe.Add(a, uint32(tl))) = kl
	*(*uint8)(unsafe.Add(a, uint32(fB+2))) = uint8(z)
	goto j1
j2:
	*(*int32)(unsafe.Add(a, uint32(tn))) = tm
	*(*uint8)(unsafe.Add(a, uint32(fB+3))) = uint8(z)
	goto j3
j5:
	*(*uint8)(unsafe.Add(a, uint32(bS))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(aW))) = c7
	goto j6
j7:
	*(*uint8)(unsafe.Add(a, uint32(bS+1))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(tr))) = ks
	goto j8
j9:
	*(*uint8)(unsafe.Add(a, uint32(bS+2))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(ts))) = kt
	goto ka
kb:
	*(*uint8)(unsafe.Add(a, uint32(bS+3))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(tu))) = tt
	goto kc
ke:
	*(*uint8)(unsafe.Add(a, uint32(bT))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(aX))) = c8
	goto kf
kg:
	*(*uint8)(unsafe.Add(a, uint32(bT+1))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(ty))) = kz
	goto kh
ki:
	*(*uint8)(unsafe.Add(a, uint32(bT+2))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(tz))) = kA
	goto kj
kk:
	*(*uint8)(unsafe.Add(a, uint32(bT+3))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(tB))) = tA
	goto kl
bN:
	tL = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[2]))) = tL
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = tL + 1
	goto bO
bP:
	kD = fC
	tN = fC
km:
	CK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[1])))
	CL = *(*int32)(unsafe.Add(a, uint32(CK+kD)))
	Fn9443(m, CL)
	a = m.M
	CM = m.ExcPending
	if CM != 0 {
		goto a
	}
	tO = tN + 1
	CN = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if tO < CN {
		kD = kD + 4
		tN = tO
		goto km
	}
	goto bQ
ae:
	tP = *(*int32)(unsafe.Add(a, uint32(W)))
	if tP == 0 {
		fD = W
		fE = aC
		goto d
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if 0 < tQ {
		goto kn
	}
	tW = tP
ko:
	Fn9443(m, tW)
	a = m.M
	CV = m.ExcPending
	if CV != 0 {
		goto a
	}
	fD = W
	fE = aC
	goto d
kn:
	tR = 0
	kE = tR
	tS = tR
	tT = tQ
kp:
	CR = *(*int32)(unsafe.Add(a, uint32(W)))
	tU = *(*int32)(unsafe.Add(a, uint32(CR+kE)))
	if tU != 0 {
		goto kq
	}
	kF = tT
kr:
	tV = tS + 1
	if tV < kF {
		kE = kE + 4
		tS = tV
		tT = kF
		goto kp
	}
	CU = *(*int32)(unsafe.Add(a, uint32(W)))
	tW = CU
	goto ko
kq:
	Fn9443(m, tU)
	a = m.M
	CS = m.ExcPending
	if CS != 0 {
		goto a
	}
	CT = *(*int32)(unsafe.Add(a, uint32(W)+8))
	kF = CT
	goto kr
ad:
	return 0
ab:
	Fn9443(m, tX)
	a = m.M
	CZ = m.ExcPending
	if CZ != 0 {
		goto a
	}
	goto ac
X:
	Fn9443(m, t0)
	a = m.M
	C1 = m.ExcPending
	if C1 != 0 {
		goto a
	}
	goto Y
Z:
	Fn9443(m, t1)
	a = m.M
	C2 = m.ExcPending
	if C2 != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn2176(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var dk, o, e, f, g, h, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, u, bc, U, bd, V, be, W, bf, X, bg int32
	var Y, bh, E, bi, F, bj, Z, bk, bl, bm, aa, bn, ab, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, bx, by, ca, bz, cb, cc, ac, p, q, ad int32
	var n, r, ae, d, af, G, ag, ah, i, dl, cd, dm, j, b, dn, k int32
	var do, l, dp, ce, v, ai, aj, dq, dr, ds, dt, cf, ak, al, du, dv int32
	var dw, dx, cg, am, an, dy, dz, dA, dB, ch, ao, ap, aq, ar, as, at int32
	var dC, dD, dE, dF, ci, au, av, dG, dH, dI, dJ, cj, aw, ax, dK, dL int32
	var dM, dN, ck, ay, az, dO, dP, dQ, dR, cl, aA, dS, dT, dU, dV, cm int32
	var aB, dW, dX, dY, dZ, cn, aC, d0, d1, d2, d3, co, aD, d4, d5, d6 int32
	var d7, cp, aE, d8, d9, ea, eb, cq, aF, ec, ed, ee, ef, cr, aG, eg int32
	var eh, ei, ej, cs, aH, ek, el, em, en, ct, aI, eo, ep, eq, er, cu int32
	var aJ, es, et, eu, ev, cv, aK, ew, ex, ey, ez, cw, aL, eA, eB, eC int32
	var eD, cx, aM, eE, eF, eG, eH, cy, aN, eI, eJ, eK, eL, cz, aO, eM int32
	var eN, eO, eP, cA, aP, eQ, eR, eS, eT, cB, aQ, eU, eV, eW, eX, cC int32
	var aR, eY, eZ, e0, e1, cD, aS, e2, e3, e4, e5, cE, aT, e6, e7, e8 int32
	var e9, cF, aU, fa, fb, fc, fd, cG, aV, fe, ff, fg, fh, cH, aW, fi int32
	var fj, fk, fl, cI, aX, fm, fn, fo, fp, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, cS, cT, cU, cV, cW, s, c, aY, w, H, cX, x, bA, bB int32
	var cY, bC, bD, bE, bF, y, bG, bH, cZ, aZ, a0, bI, t, c0, c1, a1 int32
	var bJ, a2, c2, bK, c3, a3, c4, I, z, a4, bL, a5, bM, bN, c5, c6 int32
	var bO, bP, c7, a6, c8, bQ, bR, J, c9, a7, da, db, dc, dd, K, de int32
	var df, A, a8, B, dg, dh, bS, a9, di, L, bT, N, O, ba, P, C int32
	var Q, R, bb, S, T, D, dj int32
	dk = m.G0
	o = dk - 32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	f = e + 3072
	g = e + 2048
	h = e + 1024
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bc = 0
	bd = bX
	be = b3
	bf = b4
	bg = b5
	bh = b6
	bi = bY
	bj = bZ
	bk = bU
	bm = b0
	bn = bV
	bo = bW
	bq = b1
	bs = b9
	bu = b2
	bw = b7
	by = b8
	bz = -2
	u = bc
	U = bd
	V = be
	W = bf
	X = bg
	Y = bh
	E = bi
	F = bj
	Z = bk
	bl = bm
	aa = bn
	ab = bo
	bp = bq
	br = bs
	bt = bu
	bv = bw
	bx = by
	ca = bz
a:
	cb = l0 + u
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	ac = U ^ X
	p = 16
	q = 16711680
	ad = V ^ F
	n = 8
	r = 65280
	ae = bp ^ br
	d = 255
	af = aa ^ bv
	G = 24
	ag = ac<<(uint(p)%32)&q | (ad<<(uint(n)%32)&r | ae&d) | af<<(uint(G)%32)
	ah = cc + ag
	i = 2
	dl = *(*int32)(unsafe.Add(a, uint32(e+ah&d<<(uint(i)%32))))
	cd = 4
	dm = *(*int32)(unsafe.Add(a, uint32(cb+cd)))
	j = 6
	b = 1020
	dn = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(ah)>>(uint(j)%32))&b)))
	k = 14
	do = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(ah)>>(uint(k)%32))&b)))
	l = 22
	dp = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(ah)>>(uint(l)%32))&b)))
	ce = dl ^ dm ^ dn ^ do ^ dp
	v = -16777216
	ai = af<<(uint(p)%32)&v | (ac<<(uint(n)%32)&q | (ad&r | int32(uint32(ae)>>(uint(n)%32))&d))
	aj = ce + ai
	dq = *(*int32)(unsafe.Add(a, uint32(e+aj&d<<(uint(i)%32))))
	dr = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aj)>>(uint(j)%32))&b)))
	ds = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aj)>>(uint(k)%32))&b)))
	dt = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aj)>>(uint(l)%32))&b)))
	cf = dq ^ dr ^ ds ^ dt ^ cc
	ak = af<<(uint(n)%32)&v | (ac&q | (int32(uint32(ad)>>(uint(n)%32))&r | int32(uint32(ae)>>(uint(p)%32))&d))
	al = cf + ak
	du = *(*int32)(unsafe.Add(a, uint32(e+al&d<<(uint(i)%32))))
	dv = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(al)>>(uint(j)%32))&b)))
	dw = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(al)>>(uint(k)%32))&b)))
	dx = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(al)>>(uint(l)%32))&b)))
	cg = du ^ dv ^ dw ^ dx ^ ce
	am = af&v | (int32(uint32(ac)>>(uint(n)%32))&q | (int32(uint32(ad)>>(uint(p)%32))&r | int32(uint32(ae)>>(uint(G)%32))))
	an = cg + am
	dy = *(*int32)(unsafe.Add(a, uint32(e+an&d<<(uint(i)%32))))
	dz = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(an)>>(uint(j)%32))&b)))
	dA = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(an)>>(uint(k)%32))&b)))
	dB = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(an)>>(uint(l)%32))&b)))
	ch = dy ^ dz ^ dA ^ dB ^ cf
	ao = Y ^ ab
	ap = W ^ E
	aq = bl ^ bt
	ar = Z ^ bx
	as = ao<<(uint(p)%32)&q | (ap<<(uint(n)%32)&r | aq&d) | ar<<(uint(G)%32)
	at = ch + as
	dC = *(*int32)(unsafe.Add(a, uint32(e+at&d<<(uint(i)%32))))
	dD = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(at)>>(uint(j)%32))&b)))
	dE = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(at)>>(uint(k)%32))&b)))
	dF = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(at)>>(uint(l)%32))&b)))
	ci = dC ^ dD ^ dE ^ dF ^ cg
	au = ar<<(uint(p)%32)&v | (ao<<(uint(n)%32)&q | (ap&r | int32(uint32(aq)>>(uint(n)%32))&d))
	av = ci + au
	dG = *(*int32)(unsafe.Add(a, uint32(e+av&d<<(uint(i)%32))))
	dH = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(av)>>(uint(j)%32))&b)))
	dI = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(av)>>(uint(k)%32))&b)))
	dJ = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(av)>>(uint(l)%32))&b)))
	cj = dG ^ dH ^ dI ^ dJ ^ ch
	aw = ar<<(uint(n)%32)&v | (ao&q | (int32(uint32(ap)>>(uint(n)%32))&r | int32(uint32(aq)>>(uint(p)%32))&d))
	ax = cj + aw
	dK = *(*int32)(unsafe.Add(a, uint32(e+ax&d<<(uint(i)%32))))
	dL = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(ax)>>(uint(j)%32))&b)))
	dM = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(ax)>>(uint(k)%32))&b)))
	dN = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(ax)>>(uint(l)%32))&b)))
	ck = dK ^ dL ^ dM ^ dN ^ ci
	ay = ar&v | (int32(uint32(ao)>>(uint(n)%32))&q | (int32(uint32(ap)>>(uint(p)%32))&r | int32(uint32(aq)>>(uint(G)%32))))
	az = ck + ay
	dO = *(*int32)(unsafe.Add(a, uint32(e+az&d<<(uint(i)%32))))
	dP = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(az)>>(uint(j)%32))&b)))
	dQ = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(az)>>(uint(k)%32))&b)))
	dR = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(az)>>(uint(l)%32))&b)))
	cl = dO ^ dP ^ dQ ^ dR ^ cj
	aA = cl + ag
	dS = *(*int32)(unsafe.Add(a, uint32(e+aA&d<<(uint(i)%32))))
	dT = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aA)>>(uint(j)%32))&b)))
	dU = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aA)>>(uint(k)%32))&b)))
	dV = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aA)>>(uint(l)%32))&b)))
	cm = dS ^ dT ^ dU ^ dV ^ ck
	aB = cm + ai
	dW = *(*int32)(unsafe.Add(a, uint32(e+aB&d<<(uint(i)%32))))
	dX = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aB)>>(uint(j)%32))&b)))
	dY = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aB)>>(uint(k)%32))&b)))
	dZ = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aB)>>(uint(l)%32))&b)))
	cn = dW ^ dX ^ dY ^ dZ ^ cl
	aC = cn + ak
	d0 = *(*int32)(unsafe.Add(a, uint32(e+aC&d<<(uint(i)%32))))
	d1 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aC)>>(uint(j)%32))&b)))
	d2 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aC)>>(uint(k)%32))&b)))
	d3 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aC)>>(uint(l)%32))&b)))
	co = d0 ^ d1 ^ d2 ^ d3 ^ cm
	aD = co + am
	d4 = *(*int32)(unsafe.Add(a, uint32(e+aD&d<<(uint(i)%32))))
	d5 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aD)>>(uint(j)%32))&b)))
	d6 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aD)>>(uint(k)%32))&b)))
	d7 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aD)>>(uint(l)%32))&b)))
	cp = d4 ^ d5 ^ d6 ^ d7 ^ cn
	aE = cp + as
	d8 = *(*int32)(unsafe.Add(a, uint32(e+aE&d<<(uint(i)%32))))
	d9 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aE)>>(uint(j)%32))&b)))
	ea = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aE)>>(uint(k)%32))&b)))
	eb = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aE)>>(uint(l)%32))&b)))
	cq = d8 ^ d9 ^ ea ^ eb ^ co
	aF = cq + au
	ec = *(*int32)(unsafe.Add(a, uint32(e+aF&d<<(uint(i)%32))))
	ed = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aF)>>(uint(j)%32))&b)))
	ee = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aF)>>(uint(k)%32))&b)))
	ef = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aF)>>(uint(l)%32))&b)))
	cr = ec ^ ed ^ ee ^ ef ^ cp
	aG = cr + aw
	eg = *(*int32)(unsafe.Add(a, uint32(e+aG&d<<(uint(i)%32))))
	eh = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aG)>>(uint(j)%32))&b)))
	ei = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aG)>>(uint(k)%32))&b)))
	ej = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aG)>>(uint(l)%32))&b)))
	cs = eg ^ eh ^ ei ^ ej ^ cq
	aH = cs + ay
	ek = *(*int32)(unsafe.Add(a, uint32(e+aH&d<<(uint(i)%32))))
	el = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aH)>>(uint(j)%32))&b)))
	em = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aH)>>(uint(k)%32))&b)))
	en = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aH)>>(uint(l)%32))&b)))
	ct = ek ^ el ^ em ^ en ^ cr
	aI = ct + ag
	eo = *(*int32)(unsafe.Add(a, uint32(e+aI&d<<(uint(i)%32))))
	ep = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aI)>>(uint(j)%32))&b)))
	eq = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aI)>>(uint(k)%32))&b)))
	er = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aI)>>(uint(l)%32))&b)))
	cu = eo ^ ep ^ eq ^ er ^ cs
	aJ = cu + ai
	es = *(*int32)(unsafe.Add(a, uint32(e+aJ&d<<(uint(i)%32))))
	et = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aJ)>>(uint(j)%32))&b)))
	eu = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aJ)>>(uint(k)%32))&b)))
	ev = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aJ)>>(uint(l)%32))&b)))
	cv = es ^ et ^ eu ^ ev ^ ct
	aK = cv + ak
	ew = *(*int32)(unsafe.Add(a, uint32(e+aK&d<<(uint(i)%32))))
	ex = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aK)>>(uint(j)%32))&b)))
	ey = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aK)>>(uint(k)%32))&b)))
	ez = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aK)>>(uint(l)%32))&b)))
	cw = ew ^ ex ^ ey ^ ez ^ cu
	aL = cw + am
	eA = *(*int32)(unsafe.Add(a, uint32(e+aL&d<<(uint(i)%32))))
	eB = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aL)>>(uint(j)%32))&b)))
	eC = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aL)>>(uint(k)%32))&b)))
	eD = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aL)>>(uint(l)%32))&b)))
	cx = eA ^ eB ^ eC ^ eD ^ cv
	aM = cx + as
	eE = *(*int32)(unsafe.Add(a, uint32(e+aM&d<<(uint(i)%32))))
	eF = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aM)>>(uint(j)%32))&b)))
	eG = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aM)>>(uint(k)%32))&b)))
	eH = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aM)>>(uint(l)%32))&b)))
	cy = eE ^ eF ^ eG ^ eH ^ cw
	aN = cy + au
	eI = *(*int32)(unsafe.Add(a, uint32(e+aN&d<<(uint(i)%32))))
	eJ = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aN)>>(uint(j)%32))&b)))
	eK = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aN)>>(uint(k)%32))&b)))
	eL = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aN)>>(uint(l)%32))&b)))
	cz = eI ^ eJ ^ eK ^ eL ^ cx
	aO = cz + aw
	eM = *(*int32)(unsafe.Add(a, uint32(e+aO&d<<(uint(i)%32))))
	eN = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aO)>>(uint(j)%32))&b)))
	eO = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aO)>>(uint(k)%32))&b)))
	eP = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aO)>>(uint(l)%32))&b)))
	cA = eM ^ eN ^ eO ^ eP ^ cy
	aP = cA + ay
	eQ = *(*int32)(unsafe.Add(a, uint32(e+aP&d<<(uint(i)%32))))
	eR = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aP)>>(uint(j)%32))&b)))
	eS = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aP)>>(uint(k)%32))&b)))
	eT = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aP)>>(uint(l)%32))&b)))
	cB = eQ ^ eR ^ eS ^ eT ^ cz
	aQ = cB + ay
	eU = *(*int32)(unsafe.Add(a, uint32(e+aQ&d<<(uint(i)%32))))
	eV = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aQ)>>(uint(j)%32))&b)))
	eW = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aQ)>>(uint(k)%32))&b)))
	eX = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aQ)>>(uint(l)%32))&b)))
	cC = eU ^ eV ^ eW ^ eX ^ cA
	aR = cC + aw
	eY = *(*int32)(unsafe.Add(a, uint32(e+aR&d<<(uint(i)%32))))
	eZ = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aR)>>(uint(j)%32))&b)))
	e0 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aR)>>(uint(k)%32))&b)))
	e1 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aR)>>(uint(l)%32))&b)))
	cD = eY ^ eZ ^ e0 ^ e1 ^ cB
	aS = cD + au
	e2 = *(*int32)(unsafe.Add(a, uint32(e+aS&d<<(uint(i)%32))))
	e3 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aS)>>(uint(j)%32))&b)))
	e4 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aS)>>(uint(k)%32))&b)))
	e5 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aS)>>(uint(l)%32))&b)))
	cE = e2 ^ e3 ^ e4 ^ e5 ^ cC
	aT = cE + as
	e6 = *(*int32)(unsafe.Add(a, uint32(e+aT&d<<(uint(i)%32))))
	e7 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aT)>>(uint(j)%32))&b)))
	e8 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aT)>>(uint(k)%32))&b)))
	e9 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aT)>>(uint(l)%32))&b)))
	cF = e6 ^ e7 ^ e8 ^ e9 ^ cD
	aU = cF + am
	fa = *(*int32)(unsafe.Add(a, uint32(e+aU&d<<(uint(i)%32))))
	fb = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aU)>>(uint(j)%32))&b)))
	fc = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aU)>>(uint(k)%32))&b)))
	fd = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aU)>>(uint(l)%32))&b)))
	cG = fa ^ fb ^ fc ^ fd ^ cE
	aV = cG + ak
	fe = *(*int32)(unsafe.Add(a, uint32(e+aV&d<<(uint(i)%32))))
	ff = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aV)>>(uint(j)%32))&b)))
	fg = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aV)>>(uint(k)%32))&b)))
	fh = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aV)>>(uint(l)%32))&b)))
	cH = fe ^ ff ^ fg ^ fh ^ cF
	aW = cH + ai
	fi = *(*int32)(unsafe.Add(a, uint32(e+aW&d<<(uint(i)%32))))
	fj = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aW)>>(uint(j)%32))&b)))
	fk = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aW)>>(uint(k)%32))&b)))
	fl = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aW)>>(uint(l)%32))&b)))
	cI = fi ^ fj ^ fk ^ fl ^ cG
	aX = cI + ag
	fm = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aX)>>(uint(l)%32))&b)))
	fn = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aX)>>(uint(k)%32))&b)))
	fo = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aX)>>(uint(j)%32))&b)))
	fp = *(*int32)(unsafe.Add(a, uint32(e+aX&d<<(uint(i)%32))))
	cJ = u + o
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cI
	*(*int32)(unsafe.Add(a, uint32(cJ+cd))) = fm ^ (fn ^ (fp ^ fo)) ^ cH
	if u == G {
		goto b
	}
	cK = E ^ bl
	cL = F ^ br
	if u != 8 {
		goto c
	}
	cM = -16711936
	cN = 16711935
	cO = aa ^ 16776960
	cP = ab ^ cN
	cQ = U ^ cN
	cR = E ^ cM
	cS = cL ^ 255
	cT = Z ^ -16776961
	cU = F ^ cM
	cV = cK ^ -16711681
d:
	cW = ca + 2
	if uint32(cW) < 6 {
		bc = u + 8
		bd = cO
		be = bv
		bf = bx
		bg = V ^ bp
		bh = W ^ bt
		bi = cP
		bj = cQ
		bk = cV
		bm = cR
		bn = cS
		bo = cT
		bq = X
		bs = cU
		bu = Y
		bw = V ^ X
		by = W ^ Y
		bz = cW
		u = bc
		U = bd
		V = be
		W = bf
		X = bg
		Y = bh
		E = bi
		F = bj
		Z = bk
		bl = bm
		aa = bn
		ab = bo
		bp = bq
		br = bs
		bt = bu
		bv = bw
		bx = by
		ca = bz
		goto a
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(o)+28))
	c = 16
	aY = int32(uint32(s) >> (uint(c) % 32))
	w = *(*int32)(unsafe.Add(a, uint32(o)+24))
	H = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cX = int32(uint32(H) >> (uint(c) % 32))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	bA = x << (uint(c) % 32)
	bB = cX | bA
	cY = w ^ (bB ^ b3)
	bC = int32(uint32(x) >> (uint(c) % 32))
	bD = (aY^(cY^bC^x^H))<<(uint(c)%32) ^ b0
	bE = s ^ b2
	bF = bD ^ int32(uint32(bE)>>(uint(c)%32))
	y = 65535
	bG = w ^ b1
	bH = int32(uint32(bG)>>(uint(c)%32)) ^ b9
	cZ = bE << (uint(c) % 32)
	aZ = bH ^ cZ
	a0 = int32(uint32(aZ) >> (uint(c) % 32))
	bI = bH << (uint(c) % 32)
	t = -65536
	c0 = aZ & t
	c1 = a0 | bI ^ c0
	a1 = int32(uint32(w) >> (uint(c) % 32))
	bJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a2 = bJ << (uint(c) % 32)
	c2 = H << (uint(c) % 32)
	bK = H & y
	c3 = a2 ^ (c2 ^ (bK ^ (b4 ^ x&y ^ bB ^ w)))
	a3 = int32(uint32(bJ) >> (uint(c) % 32))
	c4 = (a1^(c3^a3)^aY^s)<<(uint(c)%32) ^ bZ
	I = w << (uint(c) % 32)
	z = c4 ^ int32(uint32(I^(cY^a2)^s)>>(uint(c)%32))
	a4 = int32(uint32(c4) >> (uint(c) % 32))
	bL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a5 = bL << (uint(c) % 32)
	bM = x & t
	bN = int32(uint32(bL) >> (uint(c) % 32))
	c5 = a5 ^ (bM ^ (s&t ^ b6 ^ bA ^ bC) ^ bK ^ bJ ^ a3) ^ bN
	c6 = aY ^ a1
	bO = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bP = int32(uint32(bO) >> (uint(c) % 32))
	c7 = (c5^(c6^bP))<<(uint(c)%32) ^ bX
	a6 = int32(uint32(c7) >> (uint(c) % 32))
	c8 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bQ = c8 << (uint(c) % 32)
	bR = bO << (uint(c) % 32)
	J = s << (uint(c) % 32)
	c9 = int32(uint32(bQ^(I^(c5^bR)^J))>>(uint(c)%32)) ^ bW
	a7 = c9 << (uint(c) % 32)
	da = int32(uint32(c8) >> (uint(c) % 32))
	db = b8 ^ (bM | s&y) ^ a1 ^ bA ^ bK ^ c2 ^ a3 ^ a5 ^ bO ^ bP ^ bQ ^ da
	dc = (db^aY)<<(uint(c)%32) ^ bV
	dd = w ^ b7 ^ x ^ cX ^ a2 ^ bL ^ bN
	K = dc ^ int32(uint32(I^(dd^bR^bQ)^J)>>(uint(c)%32))
	de = bB ^ H&t ^ b5 ^ bM ^ bC ^ a2 ^ a3
	df = (de^(s^c6^bN))<<(uint(c)%32) ^ bY
	A = df ^ int32(uint32(I^(a5^c3)^J)>>(uint(c)%32))
	a8 = A << (uint(c) % 32)
	B = K << (uint(c) % 32)
	dg = (dd ^ bP ^ da ^ a1) << (uint(c) % 32)
	dh = J ^ db
	bS = bG&t ^ bG<<(uint(c)%32) | int32(uint32(dh)>>(uint(c)%32)) ^ bU
	a9 = dg ^ (cZ ^ (dh^bE)&t) ^ bS
	di = a9 & t
	L = int32(uint32(a9) >> (uint(c) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bF&y ^ c1 ^ z ^ a4 ^ a6 ^ a7 ^ K ^ a8 ^ B ^ di ^ L
	bT = bS & y
	N = c7 ^ int32(uint32(I^(a5^de)^J^bR)>>(uint(c)%32))
	O = int32(uint32(bD) >> (uint(c) % 32))
	ba = bD & t
	P = z << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bT ^ (N ^ (O ^ (ba ^ c1) ^ a4 ^ z ^ a6) ^ a7 ^ P ^ a8 ^ B) ^ L
	C = bS << (uint(c) % 32)
	Q = N << (uint(c) % 32)
	R = int32(uint32(df) >> (uint(c) % 32))
	bb = bF << (uint(c) % 32)
	S = dg ^ c9
	T = int32(uint32(S) >> (uint(c) % 32))
	D = int32(uint32(dc) >> (uint(c) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C ^ (Q ^ (R ^ (bb ^ (O ^ (bH&y | bI) ^ ba) ^ P) ^ A) ^ T ^ K ^ D ^ bT) ^ L
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a0 | bb ^ bF ^ a4 ^ z ^ S ^ R ^ A ^ Q ^ T ^ D ^ a8 ^ B ^ C
	dj = bI ^ c0
	*(*int32)(unsafe.Add(a, uint32(l0))) = O ^ (dj | a0) ^ ba ^ S ^ P ^ R ^ Q ^ T ^ D ^ C ^ bT ^ L
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aZ ^ a0 ^ O ^ bb ^ N ^ S ^ P ^ R ^ A ^ Q ^ T ^ D ^ B ^ C ^ a9
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = z ^ aZ ^ a4 ^ N ^ a6 ^ a7 ^ S ^ A ^ T ^ D ^ K ^ a8 ^ B ^ C ^ a9
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bb ^ dj | O ^ ba ^ z ^ a6 ^ N ^ a7 ^ P ^ R ^ A ^ Q ^ D ^ K ^ B ^ C ^ L ^ di
	return
c:
	cO = aa
	cP = ab
	cQ = U
	cR = E
	cS = cL
	cT = Z
	cU = F
	cV = cK
	goto d
}
func Fn8054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bQ, dG, b, dH, dI, co, bR, dJ, bS, bT, dK, cp, R, dL, cq, cr int32
	var O, bF, cs, dM, ct, bU, bV, dN, dO, cu, bW, cv, dP, dQ, cw, cx int32
	var cy, dR, dS, cz, bG, bX, S, bH, L, bY, bZ, b0, cA, dT, b1, b2 int32
	var T, cB, cC, cD, cE, b3, b4, cF, b5, b6, cG, b7, b8, cH, cI, cJ int32
	var cK, cL, dU, b9, cM, cN, cO, dV, d, e, f, cP, cQ, cR, bI, cS int32
	var dW, cT, t, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9 int32
	var ea, q, ca, cU, eb, ec, ed, U, u, g, ee, v, ef, w, eg, eh int32
	var V, ei, ej, ek, el, W, em, en, eo, ep, X, eq, er, es, et, Y int32
	var eu, ev, ew, ex, Z, ey, ez, eA, eB, aa, eC, eD, eE, eF, ab, eG int32
	var eH, eI, eJ, ac, eK, eL, eM, eN, ad, eO, eP, eQ, eR, ae, eS, eT int32
	var eU, eV, af, eW, eX, eY, eZ, ag, e0, e1, e2, e3, ah, e4, e5, e6 int32
	var e7, ai, e8, e9, fa, fb, aj, fc, fd, fe, ff, fg, fh, cb, cc, cV int32
	var cW, bJ, cX, fi, cY, k, fj, cZ, fk, fl, c0, fm, fn, c1, fo, fp int32
	var fq, fr, ak, l, c, fs, n, ft, o, fu, p, fv, al, c2, fw, fx int32
	var fy, fz, am, fA, fB, fC, fD, an, fE, fF, fG, fH, ao, fI, fJ, fK int32
	var fL, ap, c3, fM, fN, fO, fP, aq, fQ, fR, fS, fT, ar, fU, fV, fW int32
	var fX, as, fY, fZ, f0, f1, at, c4, f2, f3, f4, f5, au, f6, f7, f8 int32
	var f9, av, ga, gb, gc, gd, aw, ge, gf, gg, gh, ax, c5, gi, gj, gk int32
	var gl, ay, gm, gn, gp, gq, az, gr, gs, gt, gu, gv, bK, gw, c6, c7 int32
	var gx, gy, gz, gA, gB, gC, gD, gE, aA, gF, gG, gH, gI, gJ, gK, aB int32
	var gL, gM, gN, gO, aC, gP, gQ, gR, gS, aD, gT, gU, gV, gW, aE, gX int32
	var gY, gZ, g0, aF, g1, g2, g3, g4, aG, g5, g6, g7, g8, aH, g9, ha int32
	var hb, hc, aI, hd, he, hf, hg, aJ, hh, hi, hj, hk, aK, hl, hm, hn int32
	var ho, aL, hp, hq, hr, hs, aM, ht, hu, hv, hw, aN, hx, hy, hz, hA int32
	var aO, hB, hC, hD, hE, aP, hF, hG, hH, hI, hJ, hK, c8, c9, da, hL int32
	var hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1 int32
	var h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii int32
	var ij, ik, il, db, dc, dd, de, cd, im, ce, r, in, io, ip, iq, ir int32
	var is, it, iu, iv, iw, ix, iy, iz, iA, iB, aQ, x, h, iC, y, iD int32
	var z, iE, A, iF, aR, iG, iH, iI, iJ, aS, iK, iL, iM, iN, aT, iO int32
	var iP, iQ, iR, aU, iS, iT, iU, iV, aV, iW, iX, iY, iZ, aW, i0, i1 int32
	var i2, i3, aX, i4, i5, i6, i7, aY, i8, i9, ja, jb, aZ, jc, jd, je int32
	var jf, a0, jg, jh, ji, jj, a1, jk, jl, jm, jn, a2, jo, jp, jq, jr int32
	var a3, js, jt, ju, jv, a4, jw, jx, jy, jz, a5, jA, jB, jC, jD, jE int32
	var df, jF, cf, cg, dg, dh, di, bL, jG, dj, s, jH, jI, jJ, jK, jL int32
	var jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, a6, B, i, jW, C, jX int32
	var D, jY, E, jZ, a7, j0, j1, j2, j3, a8, j4, j5, j6, j7, a9, j8 int32
	var j9, ka, kb, ba, kc, kd, ke, kf, bb, kg, kh, ki, kj, bc, kk, kl int32
	var km, kn, bd, ko, kp, kq, kr, be, ks, kt, ku, kv, bf, kw, kx, ky int32
	var kz, bg, kA, kB, kC, kD, bh, kE, kF, kG, kH, bi, kI, kJ, kK, kL int32
	var bj, kM, kN, kO, kP, bk, kQ, kR, kS, kT, bl, kU, kV, kW, kX, kY int32
	var dk, kZ, dl, dm, bm, k0, bn, k1, bM, k2, bN, k3, k4, k5, k6, k7 int32
	var k8, k9, la, lb, lc, ld, le, lf, lg, lh, dn, li, lj, lk, ll, lm int32
	var ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, bo, do, dp int32
	var lA, dq, lB, dr, ds, dt, F, bp, G, j, lC, H, lD, I, lE, J int32
	var lF, bq, lG, lH, lI, lJ, br, lK, lL, lM, lN, bs, lO, lP, lQ, lR int32
	var bt, lS, lT, lU, lV, bu, lW, lX, lY, lZ, bv, l5, l6, l7, l8, bw int32
	var l9, ma, mb, mc, bx, md, me, mf, mg, by, mh, mi, mj, mk, bz, ml int32
	var mm, mn, mo, bA, mp, mq, mr, ms, bB, mt, mu, mv, mw, bC, mx, my int32
	var mz, mA, bD, mB, mC, mD, mE, bE, mF, mG, mH, mI, du, dv, dw, mJ int32
	var mK, mL, mM, ch, P, Q, K, ci, cj, ck, cl, cm, N, bO, cn, dx int32
	var dy, mN, dz, dA, dB, mO, dC, dD, dE, dF, mP, mQ, mR, mS, bP int32
	var mT, mU, mV int64
	bQ = 0
	dG = m.G0
	b = dG - 4272
	m.G0 = b
	if l3 <= 60 {
		goto f
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if dH != 36 {
		goto a
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if dI != 50 {
		goto a
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if uint32((co-123)&255) < 230 {
		goto a
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(co)+uint32(_consts[13]))))
	if bR == 0 {
		goto a
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if dJ != 36 {
		goto a
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if uint32((bS-52)&255) < 252 {
		goto a
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if uint32((bT-58)&255) < 246 {
		goto a
	}
	if base.B2i32(bS == 51)&base.B2i32(49 < uint32(bT)) != 0 {
		goto a
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if dK == 36 {
		goto g
	}
a:
	*(*int32)(unsafe.Add(a, _consts[14])) = 28
	bP = 0
c:
	m.G0 = b + 4272
	return bP
f:
	*(*int32)(unsafe.Add(a, _consts[14])) = 68
	bP = 0
	goto c
g:
	cp = int32(1) << (uint(bS*10+bT-528) % 32)
	if uint32(cp) < uint32(l4) {
		goto e
	}
	R = b + 4248
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(l1+7))))
	cq = dL - 32
	if 95 < uint32(cq) {
		bG = -1
		goto d
	}
	cr = cq
	O = l1 + 9
	bF = bQ
h:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+uint32(_consts[15]))))
	if 63 < uint32(cs) {
		bG = -1
		goto d
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(O-1))))
	ct = dM - 32
	if 95 < uint32(ct) {
		goto b
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+uint32(_consts[15]))))
	if 63 < uint32(bU) {
		goto b
	}
	bV = bF + R
	dN = cs<<2 | int32(uint32(bU)>>4)
	*(*uint8)(unsafe.Add(a, uint32(bV))) = uint8(dN)
	if 14 < uint32(bF) {
		bG = 0
		goto d
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	cu = dO - 32
	if 95 < uint32(cu) {
		goto b
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+uint32(_consts[15]))))
	if 63 < uint32(bW) {
		goto b
	}
	cv = 1
	dP = bU<<4 | int32(uint32(bW)>>2)
	*(*uint8)(unsafe.Add(a, uint32(bV+cv))) = uint8(dP)
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(O+cv))))
	cw = dQ - 32
	if 95 < uint32(cw) {
		goto b
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+uint32(_consts[15]))))
	if 63 < uint32(cx) {
		goto b
	}
	cy = 2
	dR = cx | bW<<6
	*(*uint8)(unsafe.Add(a, uint32(bV+cy))) = uint8(dR)
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(O+cy))))
	cz = dS - 32
	if uint32(cz) < 96 {
		cr = cz
		O = O + 4
		bF = bF + 3
		goto h
	}
b:
	bG = -1
d:
	if bG != 0 {
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	S = 16
	bH = -16711936
	L = 8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = int32(uint32((bX^base.I32_rotr(bX, S))&bH)>>(uint(L)%32)) ^ base.I32_rotr(bX, L)
	bY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = int32(uint32((bY^base.I32_rotr(bY, S))&bH)>>(uint(L)%32)) ^ base.I32_rotr(bY, L)
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = int32(uint32((bZ^base.I32_rotr(bZ, S))&bH)>>(uint(L)%32)) ^ base.I32_rotr(bZ, L)
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = int32(uint32((b0^base.I32_rotr(b0, S))&bH)>>(uint(L)%32)) ^ base.I32_rotr(b0, L)
	cA = 0
	dT = m.G0
	b1 = dT - S
	b2 = l0
	T = cA
	cB = cA
	cC = bQ
i:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	cE = cD << 16
	if cD != 0 {
		goto j
	}
	b3 = l0
k:
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(b3))))
	cF = b4 & 255
	if cF != 0 {
		goto l
	}
	b5 = l0
m:
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(b5))))
	cG = b6 & 255
	if cG != 0 {
		goto n
	}
	b7 = l0
o:
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(b7))))
	cH = (cE|b4<<8|b6)<<8 | b8
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = cH
	cI = 8
	cJ = b8 & 255
	cK = (cE|cF<<(uint(cI)%32)|cG)<<(uint(cI)%32) | cJ
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(b1+L+bR&1<<2)))
	*(*int32)(unsafe.Add(a, uint32(T+(b+4176)))) = cL
	dU = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(T+(b+4104)))) = cL ^ dU
	b9 = cK ^ cH | cB
	if cJ != 0 {
		goto p
	}
	cM = l0
q:
	cN = (b8|(b4|b6))&128 | cC
	cO = T + 4
	if cO != 72 {
		b2 = cM
		T = cO
		cB = b9
		cC = cN
		goto i
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = dV ^ (65536-(b9&65535|int32(uint32(b9)>>16)))&(bR<<15&(cN<<9))
	base.MemoryCopy(m, b+8, int32(23084636), int32(4096))
	d = b + 1032
	e = b + 2056
	f = b + 3080
	cP = 0
	cQ = cP
	cR = cP
	bI = b + 4108
	cS = -2
r:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	cT = 8
	t = b + cT
	dX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	q = 2
	ca = cS + q
	cU = R + ca&q<<(uint(q)%32)
	eb = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	ed = *(*int32)(unsafe.Add(a, uint32(cU)))
	U = ec ^ (ed ^ cR)
	u = 22
	g = 1020
	ee = *(*int32)(unsafe.Add(a, uint32(t+int32(uint32(U)>>(uint(u)%32))&g)))
	v = 14
	ef = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(U)>>(uint(v)%32))&g)))
	w = 6
	eg = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(U)>>(uint(w)%32))&g)))
	eh = *(*int32)(unsafe.Add(a, uint32(f+U<<(uint(q)%32)&g)))
	V = ea ^ (eb ^ cQ) ^ (ee + ef ^ eg + eh)
	ei = *(*int32)(unsafe.Add(a, uint32(t+int32(uint32(V)>>(uint(u)%32))&g)))
	ej = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(V)>>(uint(v)%32))&g)))
	ek = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(V)>>(uint(w)%32))&g)))
	el = *(*int32)(unsafe.Add(a, uint32(f+V<<(uint(q)%32)&g)))
	W = d9 ^ (ei + ej ^ ek + el) ^ U
	em = *(*int32)(unsafe.Add(a, uint32(t+int32(uint32(W)>>(uint(u)%32))&g)))
	en = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(W)>>(uint(v)%32))&g)))
	eo = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(W)>>(uint(w)%32))&g)))
	ep = *(*int32)(unsafe.Add(a, uint32(f+W<<(uint(q)%32)&g)))
	X = d8 ^ (em + en ^ eo + ep) ^ V
	eq = *(*int32)(unsafe.Add(a, uint32(t+int32(uint32(X)>>(uint(u)%32))&g)))
	er = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(X)>>(uint(v)%32))&g)))
	es = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(X)>>(uint(w)%32))&g)))
	et = *(*int32)(unsafe.Add(a, uint32(f+X<<(uint(q)%32)&g)))
	Y = d7 ^ (eq + er ^ es + et) ^ W
	eu = *(*int32)(unsafe.Add(a, uint32(t+int32(uint32(Y)>>(uint(u)%32))&g)))
	ev = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(Y)>>(uint(v)%32))&g)))
	ew = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(Y)>>(uint(w)%32))&g)))
	ex = *(*int32)(unsafe.Add(a, uint32(f+Y<<(uint(q)%32)&g)))
	Z = d6 ^ (eu + ev ^ ew + ex) ^ X
	ey = *(*int32)(unsafe.Add(a, uint32(t+int32(uint32(Z)>>(uint(u)%32))&g)))
	ez = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(Z)>>(uint(v)%32))&g)))
	eA = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(Z)>>(uint(w)%32))&g)))
	eB = *(*int32)(unsafe.Add(a, uint32(f+Z<<(uint(q)%32)&g)))
	aa = d5 ^ (ey + ez ^ eA + eB) ^ Y
	eC = *(*int32)(unsafe.Add(a, uint32(t+int32(uint32(aa)>>(uint(u)%32))&g)))
	eD = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aa)>>(uint(v)%32))&g)))
	eE = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aa)>>(uint(w)%32))&g)))
	eF = *(*int32)(unsafe.Add(a, uint32(f+aa<<(uint(q)%32)&g)))
	ab = d4 ^ (eC + eD ^ eE + eF) ^ Z
	eG = *(*int32)(unsafe.Add(a, uint32(t+int32(uint32(ab)>>(uint(u)%32))&g)))
	eH = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ab)>>(uint(v)%32))&g)))
	eI = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ab)>>(uint(w)%32))&g)))
	eJ = *(*int32)(unsafe.Add(a, uint32(f+ab<<(uint(q)%32)&g)))
	ac = d3 ^ (eG + eH ^ eI + eJ) ^ aa
	eK = *(*int32)(unsafe.Add(a, uint32(t+int32(uint32(ac)>>(uint(u)%32))&g)))
	eL = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ac)>>(uint(v)%32))&g)))
	eM = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ac)>>(uint(w)%32))&g)))
	eN = *(*int32)(unsafe.Add(a, uint32(f+ac<<(uint(q)%32)&g)))
	ad = d2 ^ (eK + eL ^ eM + eN) ^ ab
	eO = *(*int32)(unsafe.Add(a, uint32(t+int32(uint32(ad)>>(uint(u)%32))&g)))
	eP = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ad)>>(uint(v)%32))&g)))
	eQ = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ad)>>(uint(w)%32))&g)))
	eR = *(*int32)(unsafe.Add(a, uint32(f+ad<<(uint(q)%32)&g)))
	ae = d1 ^ (eO + eP ^ eQ + eR) ^ ac
	eS = *(*int32)(unsafe.Add(a, uint32(t+int32(uint32(ae)>>(uint(u)%32))&g)))
	eT = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ae)>>(uint(v)%32))&g)))
	eU = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ae)>>(uint(w)%32))&g)))
	eV = *(*int32)(unsafe.Add(a, uint32(f+ae<<(uint(q)%32)&g)))
	af = d0 ^ (eS + eT ^ eU + eV) ^ ad
	eW = *(*int32)(unsafe.Add(a, uint32(t+int32(uint32(af)>>(uint(u)%32))&g)))
	eX = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(af)>>(uint(v)%32))&g)))
	eY = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(af)>>(uint(w)%32))&g)))
	eZ = *(*int32)(unsafe.Add(a, uint32(f+af<<(uint(q)%32)&g)))
	ag = dZ ^ (eW + eX ^ eY + eZ) ^ ae
	e0 = *(*int32)(unsafe.Add(a, uint32(t+int32(uint32(ag)>>(uint(u)%32))&g)))
	e1 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ag)>>(uint(v)%32))&g)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ag)>>(uint(w)%32))&g)))
	e3 = *(*int32)(unsafe.Add(a, uint32(f+ag<<(uint(q)%32)&g)))
	ah = dY ^ (e0 + e1 ^ e2 + e3) ^ af
	e4 = *(*int32)(unsafe.Add(a, uint32(t+int32(uint32(ah)>>(uint(u)%32))&g)))
	e5 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ah)>>(uint(v)%32))&g)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ah)>>(uint(w)%32))&g)))
	e7 = *(*int32)(unsafe.Add(a, uint32(f+ah<<(uint(q)%32)&g)))
	ai = dX ^ (e4 + e5 ^ e6 + e7) ^ ag
	e8 = *(*int32)(unsafe.Add(a, uint32(t+int32(uint32(ai)>>(uint(u)%32))&g)))
	e9 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ai)>>(uint(v)%32))&g)))
	fa = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ai)>>(uint(w)%32))&g)))
	fb = *(*int32)(unsafe.Add(a, uint32(f+ai<<(uint(q)%32)&g)))
	aj = dW ^ (e8 + e9 ^ fa + fb) ^ ah
	fc = *(*int32)(unsafe.Add(a, uint32(f+aj<<(uint(q)%32)&g)))
	fd = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aj)>>(uint(w)%32))&g)))
	fe = *(*int32)(unsafe.Add(a, uint32(t+int32(uint32(aj)>>(uint(u)%32))&g)))
	ff = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aj)>>(uint(v)%32))&g)))
	fg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	fh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	cb = fh ^ aj
	*(*int32)(unsafe.Add(a, uint32(bI-4))) = cb
	cc = fg ^ (fc + (fd ^ (fe + ff))) ^ ai
	*(*int32)(unsafe.Add(a, uint32(bI))) = cc
	if uint32(ca) < 16 {
		cQ = cc
		cR = cb
		bI = bI + cT
		cS = ca
		goto r
	}
	cV = cc
	cW = cb
	bJ = 0
s:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	fi = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	cY = 8
	k = b + cY
	fj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	fk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	fl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	fm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	fn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	fo = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	fp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	fq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	fr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	ak = fq ^ (fr ^ cW)
	l = 22
	c = 1020
	fs = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(ak)>>(uint(l)%32))&c)))
	n = 14
	ft = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ak)>>(uint(n)%32))&c)))
	o = 6
	fu = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ak)>>(uint(o)%32))&c)))
	p = 2
	fv = *(*int32)(unsafe.Add(a, uint32(f+ak<<(uint(p)%32)&c)))
	al = fo ^ (fp ^ cV) ^ (fs + ft ^ fu + fv)
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	fw = *(*int32)(unsafe.Add(a, uint32(f+al<<(uint(p)%32)&c)))
	fx = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(al)>>(uint(o)%32))&c)))
	fy = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(al)>>(uint(l)%32))&c)))
	fz = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(al)>>(uint(n)%32))&c)))
	am = c2 ^ (ak ^ (fw + (fx ^ (fy + fz))))
	fA = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(am)>>(uint(l)%32))&c)))
	fB = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(am)>>(uint(n)%32))&c)))
	fC = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(am)>>(uint(o)%32))&c)))
	fD = *(*int32)(unsafe.Add(a, uint32(f+am<<(uint(p)%32)&c)))
	an = c1 ^ (al ^ (fA + fB ^ fC + fD))
	fE = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(an)>>(uint(l)%32))&c)))
	fF = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(an)>>(uint(n)%32))&c)))
	fG = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(an)>>(uint(o)%32))&c)))
	fH = *(*int32)(unsafe.Add(a, uint32(f+an<<(uint(p)%32)&c)))
	ao = fn ^ (fE + fF ^ fG + fH) ^ am
	fI = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(ao)>>(uint(l)%32))&c)))
	fJ = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ao)>>(uint(n)%32))&c)))
	fK = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ao)>>(uint(o)%32))&c)))
	fL = *(*int32)(unsafe.Add(a, uint32(f+ao<<(uint(p)%32)&c)))
	ap = fm ^ (fI + fJ ^ fK + fL) ^ an
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	fM = *(*int32)(unsafe.Add(a, uint32(f+ap<<(uint(p)%32)&c)))
	fN = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ap)>>(uint(o)%32))&c)))
	fO = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(ap)>>(uint(l)%32))&c)))
	fP = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ap)>>(uint(n)%32))&c)))
	aq = c3 ^ (ao ^ (fM + (fN ^ (fO + fP))))
	fQ = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(aq)>>(uint(l)%32))&c)))
	fR = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aq)>>(uint(n)%32))&c)))
	fS = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aq)>>(uint(o)%32))&c)))
	fT = *(*int32)(unsafe.Add(a, uint32(f+aq<<(uint(p)%32)&c)))
	ar = c0 ^ (ap ^ (fQ + fR ^ fS + fT))
	fU = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(ar)>>(uint(l)%32))&c)))
	fV = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ar)>>(uint(n)%32))&c)))
	fW = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ar)>>(uint(o)%32))&c)))
	fX = *(*int32)(unsafe.Add(a, uint32(f+ar<<(uint(p)%32)&c)))
	as = fl ^ (fU + fV ^ fW + fX) ^ aq
	fY = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(as)>>(uint(l)%32))&c)))
	fZ = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(as)>>(uint(n)%32))&c)))
	f0 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(as)>>(uint(o)%32))&c)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f+as<<(uint(p)%32)&c)))
	at = fk ^ (fY + fZ ^ f0 + f1) ^ ar
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	f2 = *(*int32)(unsafe.Add(a, uint32(f+at<<(uint(p)%32)&c)))
	f3 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(at)>>(uint(o)%32))&c)))
	f4 = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(at)>>(uint(l)%32))&c)))
	f5 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(at)>>(uint(n)%32))&c)))
	au = c4 ^ (as ^ (f2 + (f3 ^ (f4 + f5))))
	f6 = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(au)>>(uint(l)%32))&c)))
	f7 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(au)>>(uint(n)%32))&c)))
	f8 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(au)>>(uint(o)%32))&c)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f+au<<(uint(p)%32)&c)))
	av = cZ ^ (at ^ (f6 + f7 ^ f8 + f9))
	ga = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(av)>>(uint(l)%32))&c)))
	gb = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(av)>>(uint(n)%32))&c)))
	gc = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(av)>>(uint(o)%32))&c)))
	gd = *(*int32)(unsafe.Add(a, uint32(f+av<<(uint(p)%32)&c)))
	aw = fj ^ (ga + gb ^ gc + gd) ^ au
	ge = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(aw)>>(uint(l)%32))&c)))
	gf = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aw)>>(uint(n)%32))&c)))
	gg = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aw)>>(uint(o)%32))&c)))
	gh = *(*int32)(unsafe.Add(a, uint32(f+aw<<(uint(p)%32)&c)))
	ax = fi ^ (ge + gf ^ gg + gh) ^ av
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	gi = *(*int32)(unsafe.Add(a, uint32(f+ax<<(uint(p)%32)&c)))
	gj = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ax)>>(uint(o)%32))&c)))
	gk = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(ax)>>(uint(l)%32))&c)))
	gl = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ax)>>(uint(n)%32))&c)))
	ay = c5 ^ (aw ^ (gi + (gj ^ (gk + gl))))
	gm = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(ay)>>(uint(l)%32))&c)))
	gn = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ay)>>(uint(n)%32))&c)))
	gp = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ay)>>(uint(o)%32))&c)))
	gq = *(*int32)(unsafe.Add(a, uint32(f+ay<<(uint(p)%32)&c)))
	az = cX ^ (ax ^ (gm + gn ^ gp + gq))
	gr = *(*int32)(unsafe.Add(a, uint32(f+az<<(uint(p)%32)&c)))
	gs = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(az)>>(uint(o)%32))&c)))
	gt = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(az)>>(uint(l)%32))&c)))
	gu = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(az)>>(uint(n)%32))&c)))
	gv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	bK = k + bJ
	gw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	c6 = gw ^ az
	*(*int32)(unsafe.Add(a, uint32(bK))) = c6
	c7 = gv ^ (gr + (gs ^ (gt + gu))) ^ ay
	*(*int32)(unsafe.Add(a, uint32(bK+4))) = c7
	gx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	gy = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	gz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	gA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	gB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	gC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	gD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	gE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	aA = gD ^ gE ^ c6
	gF = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(aA)>>(uint(l)%32))&c)))
	gG = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aA)>>(uint(n)%32))&c)))
	gH = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aA)>>(uint(o)%32))&c)))
	gI = *(*int32)(unsafe.Add(a, uint32(f+aA<<(uint(p)%32)&c)))
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	gK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	aB = gF + gG ^ gH + gI ^ (gJ ^ gK) ^ c7
	gL = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(aB)>>(uint(l)%32))&c)))
	gM = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aB)>>(uint(n)%32))&c)))
	gN = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aB)>>(uint(o)%32))&c)))
	gO = *(*int32)(unsafe.Add(a, uint32(f+aB<<(uint(p)%32)&c)))
	aC = c2 ^ (gL + gM ^ gN + gO) ^ aA
	gP = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(aC)>>(uint(l)%32))&c)))
	gQ = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aC)>>(uint(n)%32))&c)))
	gR = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aC)>>(uint(o)%32))&c)))
	gS = *(*int32)(unsafe.Add(a, uint32(f+aC<<(uint(p)%32)&c)))
	aD = c1 ^ (gP + gQ ^ gR + gS) ^ aB
	gT = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(aD)>>(uint(l)%32))&c)))
	gU = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aD)>>(uint(n)%32))&c)))
	gV = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aD)>>(uint(o)%32))&c)))
	gW = *(*int32)(unsafe.Add(a, uint32(f+aD<<(uint(p)%32)&c)))
	aE = gC ^ (gT + gU ^ gV + gW) ^ aC
	gX = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(aE)>>(uint(l)%32))&c)))
	gY = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aE)>>(uint(n)%32))&c)))
	gZ = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aE)>>(uint(o)%32))&c)))
	g0 = *(*int32)(unsafe.Add(a, uint32(f+aE<<(uint(p)%32)&c)))
	aF = gB ^ (gX + gY ^ gZ + g0) ^ aD
	g1 = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(aF)>>(uint(l)%32))&c)))
	g2 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aF)>>(uint(n)%32))&c)))
	g3 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aF)>>(uint(o)%32))&c)))
	g4 = *(*int32)(unsafe.Add(a, uint32(f+aF<<(uint(p)%32)&c)))
	aG = c3 ^ (g1 + g2 ^ g3 + g4) ^ aE
	g5 = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(aG)>>(uint(l)%32))&c)))
	g6 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aG)>>(uint(n)%32))&c)))
	g7 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aG)>>(uint(o)%32))&c)))
	g8 = *(*int32)(unsafe.Add(a, uint32(f+aG<<(uint(p)%32)&c)))
	aH = c0 ^ (g5 + g6 ^ g7 + g8) ^ aF
	g9 = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(aH)>>(uint(l)%32))&c)))
	ha = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aH)>>(uint(n)%32))&c)))
	hb = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aH)>>(uint(o)%32))&c)))
	hc = *(*int32)(unsafe.Add(a, uint32(f+aH<<(uint(p)%32)&c)))
	aI = gA ^ (g9 + ha ^ hb + hc) ^ aG
	hd = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(aI)>>(uint(l)%32))&c)))
	he = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aI)>>(uint(n)%32))&c)))
	hf = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aI)>>(uint(o)%32))&c)))
	hg = *(*int32)(unsafe.Add(a, uint32(f+aI<<(uint(p)%32)&c)))
	aJ = gz ^ (hd + he ^ hf + hg) ^ aH
	hh = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(aJ)>>(uint(l)%32))&c)))
	hi = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aJ)>>(uint(n)%32))&c)))
	hj = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aJ)>>(uint(o)%32))&c)))
	hk = *(*int32)(unsafe.Add(a, uint32(f+aJ<<(uint(p)%32)&c)))
	aK = c4 ^ (hh + hi ^ hj + hk) ^ aI
	hl = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(aK)>>(uint(l)%32))&c)))
	hm = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aK)>>(uint(n)%32))&c)))
	hn = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aK)>>(uint(o)%32))&c)))
	ho = *(*int32)(unsafe.Add(a, uint32(f+aK<<(uint(p)%32)&c)))
	aL = cZ ^ (hl + hm ^ hn + ho) ^ aJ
	hp = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(aL)>>(uint(l)%32))&c)))
	hq = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aL)>>(uint(n)%32))&c)))
	hr = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aL)>>(uint(o)%32))&c)))
	hs = *(*int32)(unsafe.Add(a, uint32(f+aL<<(uint(p)%32)&c)))
	aM = gy ^ (hp + hq ^ hr + hs) ^ aK
	ht = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(aM)>>(uint(l)%32))&c)))
	hu = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aM)>>(uint(n)%32))&c)))
	hv = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aM)>>(uint(o)%32))&c)))
	hw = *(*int32)(unsafe.Add(a, uint32(f+aM<<(uint(p)%32)&c)))
	aN = gx ^ (ht + hu ^ hv + hw) ^ aL
	hx = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(aN)>>(uint(l)%32))&c)))
	hy = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aN)>>(uint(n)%32))&c)))
	hz = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aN)>>(uint(o)%32))&c)))
	hA = *(*int32)(unsafe.Add(a, uint32(f+aN<<(uint(p)%32)&c)))
	aO = c5 ^ (hx + hy ^ hz + hA) ^ aM
	hB = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(aO)>>(uint(l)%32))&c)))
	hC = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aO)>>(uint(n)%32))&c)))
	hD = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aO)>>(uint(o)%32))&c)))
	hE = *(*int32)(unsafe.Add(a, uint32(f+aO<<(uint(p)%32)&c)))
	aP = cX ^ (hB + hC ^ hD + hE) ^ aN
	hF = *(*int32)(unsafe.Add(a, uint32(f+aP<<(uint(p)%32)&c)))
	hG = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aP)>>(uint(o)%32))&c)))
	hH = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(aP)>>(uint(l)%32))&c)))
	hI = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aP)>>(uint(n)%32))&c)))
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	hK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	c8 = hK ^ aP
	*(*int32)(unsafe.Add(a, uint32(bK+cY))) = c8
	c9 = hJ ^ (hF + (hG ^ (hH + hI))) ^ aO
	*(*int32)(unsafe.Add(a, uint32(bK+12))) = c9
	if uint32(bJ) < 4076 {
		cV = c9
		cW = c8
		bJ = bJ + 16
		goto s
	}
	da = cp
t:
	hL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	hM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = hL ^ hM
	hN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	hO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = hN ^ hO
	hP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hP ^ hQ
	hR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	hS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = hR ^ hS
	hT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	hU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = hT ^ hU
	hV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	hW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = hV ^ hW
	hX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	hY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = hX ^ hY
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = hZ ^ h0
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h1 ^ h2
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = h3 ^ h4
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = h5 ^ h6
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = h7 ^ h8
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	ia = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h9 ^ ia
	ib = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	ic = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ib ^ ic
	id = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	ie = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = id ^ ie
	ig = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	ih = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ig ^ ih
	ii = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	ij = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ii ^ ij
	ik = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	il = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ik ^ il
	db = 1
u:
	dc = 0
	dd = dc
	de = dc
	cd = 4088
v:
	im = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	ce = 8
	r = b + ce
	in = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	io = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	ip = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	iq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	ir = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	is = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	it = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	iu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	iv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	iw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	ix = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	iy = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	iz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	iA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	iB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	aQ = iB ^ de
	x = 22
	h = 1020
	iC = *(*int32)(unsafe.Add(a, uint32(r+int32(uint32(aQ)>>(uint(x)%32))&h)))
	y = 14
	iD = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aQ)>>(uint(y)%32))&h)))
	z = 6
	iE = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aQ)>>(uint(z)%32))&h)))
	A = 2
	iF = *(*int32)(unsafe.Add(a, uint32(f+aQ<<(uint(A)%32)&h)))
	aR = iA ^ dd ^ (iC + iD ^ iE + iF)
	iG = *(*int32)(unsafe.Add(a, uint32(r+int32(uint32(aR)>>(uint(x)%32))&h)))
	iH = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aR)>>(uint(y)%32))&h)))
	iI = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aR)>>(uint(z)%32))&h)))
	iJ = *(*int32)(unsafe.Add(a, uint32(f+aR<<(uint(A)%32)&h)))
	aS = iz ^ (iG + iH ^ iI + iJ) ^ aQ
	iK = *(*int32)(unsafe.Add(a, uint32(r+int32(uint32(aS)>>(uint(x)%32))&h)))
	iL = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aS)>>(uint(y)%32))&h)))
	iM = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aS)>>(uint(z)%32))&h)))
	iN = *(*int32)(unsafe.Add(a, uint32(f+aS<<(uint(A)%32)&h)))
	aT = iy ^ (iK + iL ^ iM + iN) ^ aR
	iO = *(*int32)(unsafe.Add(a, uint32(r+int32(uint32(aT)>>(uint(x)%32))&h)))
	iP = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aT)>>(uint(y)%32))&h)))
	iQ = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aT)>>(uint(z)%32))&h)))
	iR = *(*int32)(unsafe.Add(a, uint32(f+aT<<(uint(A)%32)&h)))
	aU = ix ^ (iO + iP ^ iQ + iR) ^ aS
	iS = *(*int32)(unsafe.Add(a, uint32(r+int32(uint32(aU)>>(uint(x)%32))&h)))
	iT = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aU)>>(uint(y)%32))&h)))
	iU = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aU)>>(uint(z)%32))&h)))
	iV = *(*int32)(unsafe.Add(a, uint32(f+aU<<(uint(A)%32)&h)))
	aV = iw ^ (iS + iT ^ iU + iV) ^ aT
	iW = *(*int32)(unsafe.Add(a, uint32(r+int32(uint32(aV)>>(uint(x)%32))&h)))
	iX = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aV)>>(uint(y)%32))&h)))
	iY = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aV)>>(uint(z)%32))&h)))
	iZ = *(*int32)(unsafe.Add(a, uint32(f+aV<<(uint(A)%32)&h)))
	aW = iv ^ (iW + iX ^ iY + iZ) ^ aU
	i0 = *(*int32)(unsafe.Add(a, uint32(r+int32(uint32(aW)>>(uint(x)%32))&h)))
	i1 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aW)>>(uint(y)%32))&h)))
	i2 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aW)>>(uint(z)%32))&h)))
	i3 = *(*int32)(unsafe.Add(a, uint32(f+aW<<(uint(A)%32)&h)))
	aX = iu ^ (i0 + i1 ^ i2 + i3) ^ aV
	i4 = *(*int32)(unsafe.Add(a, uint32(r+int32(uint32(aX)>>(uint(x)%32))&h)))
	i5 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aX)>>(uint(y)%32))&h)))
	i6 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aX)>>(uint(z)%32))&h)))
	i7 = *(*int32)(unsafe.Add(a, uint32(f+aX<<(uint(A)%32)&h)))
	aY = it ^ (i4 + i5 ^ i6 + i7) ^ aW
	i8 = *(*int32)(unsafe.Add(a, uint32(r+int32(uint32(aY)>>(uint(x)%32))&h)))
	i9 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aY)>>(uint(y)%32))&h)))
	ja = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aY)>>(uint(z)%32))&h)))
	jb = *(*int32)(unsafe.Add(a, uint32(f+aY<<(uint(A)%32)&h)))
	aZ = is ^ (i8 + i9 ^ ja + jb) ^ aX
	jc = *(*int32)(unsafe.Add(a, uint32(r+int32(uint32(aZ)>>(uint(x)%32))&h)))
	jd = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aZ)>>(uint(y)%32))&h)))
	je = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aZ)>>(uint(z)%32))&h)))
	jf = *(*int32)(unsafe.Add(a, uint32(f+aZ<<(uint(A)%32)&h)))
	a0 = ir ^ (jc + jd ^ je + jf) ^ aY
	jg = *(*int32)(unsafe.Add(a, uint32(r+int32(uint32(a0)>>(uint(x)%32))&h)))
	jh = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a0)>>(uint(y)%32))&h)))
	ji = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a0)>>(uint(z)%32))&h)))
	jj = *(*int32)(unsafe.Add(a, uint32(f+a0<<(uint(A)%32)&h)))
	a1 = iq ^ (jg + jh ^ ji + jj) ^ aZ
	jk = *(*int32)(unsafe.Add(a, uint32(r+int32(uint32(a1)>>(uint(x)%32))&h)))
	jl = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a1)>>(uint(y)%32))&h)))
	jm = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a1)>>(uint(z)%32))&h)))
	jn = *(*int32)(unsafe.Add(a, uint32(f+a1<<(uint(A)%32)&h)))
	a2 = ip ^ (jk + jl ^ jm + jn) ^ a0
	jo = *(*int32)(unsafe.Add(a, uint32(r+int32(uint32(a2)>>(uint(x)%32))&h)))
	jp = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a2)>>(uint(y)%32))&h)))
	jq = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a2)>>(uint(z)%32))&h)))
	jr = *(*int32)(unsafe.Add(a, uint32(f+a2<<(uint(A)%32)&h)))
	a3 = io ^ (jo + jp ^ jq + jr) ^ a1
	js = *(*int32)(unsafe.Add(a, uint32(r+int32(uint32(a3)>>(uint(x)%32))&h)))
	jt = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a3)>>(uint(y)%32))&h)))
	ju = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a3)>>(uint(z)%32))&h)))
	jv = *(*int32)(unsafe.Add(a, uint32(f+a3<<(uint(A)%32)&h)))
	a4 = in ^ (js + jt ^ ju + jv) ^ a2
	jw = *(*int32)(unsafe.Add(a, uint32(r+int32(uint32(a4)>>(uint(x)%32))&h)))
	jx = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a4)>>(uint(y)%32))&h)))
	jy = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a4)>>(uint(z)%32))&h)))
	jz = *(*int32)(unsafe.Add(a, uint32(f+a4<<(uint(A)%32)&h)))
	a5 = im ^ (jw + jx ^ jy + jz) ^ a3
	jA = *(*int32)(unsafe.Add(a, uint32(f+a5<<(uint(A)%32)&h)))
	jB = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a5)>>(uint(z)%32))&h)))
	jC = *(*int32)(unsafe.Add(a, uint32(r+int32(uint32(a5)>>(uint(x)%32))&h)))
	jD = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a5)>>(uint(y)%32))&h)))
	jE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	df = r + cd
	jF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	cf = jF ^ a5
	*(*int32)(unsafe.Add(a, uint32(df+ce))) = cf
	cg = jE ^ (jA + (jB ^ (jD + jC))) ^ a4
	*(*int32)(unsafe.Add(a, uint32(df+12))) = cg
	dg = cd + ce
	if uint32(dg) < 4160 {
		dd = cg
		de = cf
		cd = dg
		goto v
	}
	dh = cg
	di = cf
	bL = 0
w:
	jG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	dj = 8
	s = b + dj
	jH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	jI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	jK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	jL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	jM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	jN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	jO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	jP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	jR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	jS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	jT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	jU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	jV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	a6 = jV ^ di
	B = 22
	i = 1020
	jW = *(*int32)(unsafe.Add(a, uint32(s+int32(uint32(a6)>>(uint(B)%32))&i)))
	C = 14
	jX = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a6)>>(uint(C)%32))&i)))
	D = 6
	jY = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a6)>>(uint(D)%32))&i)))
	E = 2
	jZ = *(*int32)(unsafe.Add(a, uint32(f+a6<<(uint(E)%32)&i)))
	a7 = jU ^ dh ^ (jW + jX ^ jY + jZ)
	j0 = *(*int32)(unsafe.Add(a, uint32(s+int32(uint32(a7)>>(uint(B)%32))&i)))
	j1 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a7)>>(uint(C)%32))&i)))
	j2 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a7)>>(uint(D)%32))&i)))
	j3 = *(*int32)(unsafe.Add(a, uint32(f+a7<<(uint(E)%32)&i)))
	a8 = jT ^ (j0 + j1 ^ j2 + j3) ^ a6
	j4 = *(*int32)(unsafe.Add(a, uint32(s+int32(uint32(a8)>>(uint(B)%32))&i)))
	j5 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a8)>>(uint(C)%32))&i)))
	j6 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a8)>>(uint(D)%32))&i)))
	j7 = *(*int32)(unsafe.Add(a, uint32(f+a8<<(uint(E)%32)&i)))
	a9 = jS ^ (j4 + j5 ^ j6 + j7) ^ a7
	j8 = *(*int32)(unsafe.Add(a, uint32(s+int32(uint32(a9)>>(uint(B)%32))&i)))
	j9 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a9)>>(uint(C)%32))&i)))
	ka = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a9)>>(uint(D)%32))&i)))
	kb = *(*int32)(unsafe.Add(a, uint32(f+a9<<(uint(E)%32)&i)))
	ba = jR ^ (j8 + j9 ^ ka + kb) ^ a8
	kc = *(*int32)(unsafe.Add(a, uint32(s+int32(uint32(ba)>>(uint(B)%32))&i)))
	kd = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ba)>>(uint(C)%32))&i)))
	ke = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ba)>>(uint(D)%32))&i)))
	kf = *(*int32)(unsafe.Add(a, uint32(f+ba<<(uint(E)%32)&i)))
	bb = jQ ^ (kc + kd ^ ke + kf) ^ a9
	kg = *(*int32)(unsafe.Add(a, uint32(s+int32(uint32(bb)>>(uint(B)%32))&i)))
	kh = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bb)>>(uint(C)%32))&i)))
	ki = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bb)>>(uint(D)%32))&i)))
	kj = *(*int32)(unsafe.Add(a, uint32(f+bb<<(uint(E)%32)&i)))
	bc = jP ^ (kg + kh ^ ki + kj) ^ ba
	kk = *(*int32)(unsafe.Add(a, uint32(s+int32(uint32(bc)>>(uint(B)%32))&i)))
	kl = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bc)>>(uint(C)%32))&i)))
	km = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bc)>>(uint(D)%32))&i)))
	kn = *(*int32)(unsafe.Add(a, uint32(f+bc<<(uint(E)%32)&i)))
	bd = jO ^ (kk + kl ^ km + kn) ^ bb
	ko = *(*int32)(unsafe.Add(a, uint32(s+int32(uint32(bd)>>(uint(B)%32))&i)))
	kp = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bd)>>(uint(C)%32))&i)))
	kq = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bd)>>(uint(D)%32))&i)))
	kr = *(*int32)(unsafe.Add(a, uint32(f+bd<<(uint(E)%32)&i)))
	be = jN ^ (ko + kp ^ kq + kr) ^ bc
	ks = *(*int32)(unsafe.Add(a, uint32(s+int32(uint32(be)>>(uint(B)%32))&i)))
	kt = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(be)>>(uint(C)%32))&i)))
	ku = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(be)>>(uint(D)%32))&i)))
	kv = *(*int32)(unsafe.Add(a, uint32(f+be<<(uint(E)%32)&i)))
	bf = jM ^ (ks + kt ^ ku + kv) ^ bd
	kw = *(*int32)(unsafe.Add(a, uint32(s+int32(uint32(bf)>>(uint(B)%32))&i)))
	kx = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bf)>>(uint(C)%32))&i)))
	ky = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bf)>>(uint(D)%32))&i)))
	kz = *(*int32)(unsafe.Add(a, uint32(f+bf<<(uint(E)%32)&i)))
	bg = jL ^ (kw + kx ^ ky + kz) ^ be
	kA = *(*int32)(unsafe.Add(a, uint32(s+int32(uint32(bg)>>(uint(B)%32))&i)))
	kB = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bg)>>(uint(C)%32))&i)))
	kC = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bg)>>(uint(D)%32))&i)))
	kD = *(*int32)(unsafe.Add(a, uint32(f+bg<<(uint(E)%32)&i)))
	bh = jK ^ (kA + kB ^ kC + kD) ^ bf
	kE = *(*int32)(unsafe.Add(a, uint32(s+int32(uint32(bh)>>(uint(B)%32))&i)))
	kF = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bh)>>(uint(C)%32))&i)))
	kG = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bh)>>(uint(D)%32))&i)))
	kH = *(*int32)(unsafe.Add(a, uint32(f+bh<<(uint(E)%32)&i)))
	bi = jJ ^ (kE + kF ^ kG + kH) ^ bg
	kI = *(*int32)(unsafe.Add(a, uint32(s+int32(uint32(bi)>>(uint(B)%32))&i)))
	kJ = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bi)>>(uint(C)%32))&i)))
	kK = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bi)>>(uint(D)%32))&i)))
	kL = *(*int32)(unsafe.Add(a, uint32(f+bi<<(uint(E)%32)&i)))
	bj = jI ^ (kI + kJ ^ kK + kL) ^ bh
	kM = *(*int32)(unsafe.Add(a, uint32(s+int32(uint32(bj)>>(uint(B)%32))&i)))
	kN = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bj)>>(uint(C)%32))&i)))
	kO = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bj)>>(uint(D)%32))&i)))
	kP = *(*int32)(unsafe.Add(a, uint32(f+bj<<(uint(E)%32)&i)))
	bk = jH ^ (kM + kN ^ kO + kP) ^ bi
	kQ = *(*int32)(unsafe.Add(a, uint32(s+int32(uint32(bk)>>(uint(B)%32))&i)))
	kR = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bk)>>(uint(C)%32))&i)))
	kS = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bk)>>(uint(D)%32))&i)))
	kT = *(*int32)(unsafe.Add(a, uint32(f+bk<<(uint(E)%32)&i)))
	bl = jG ^ (kQ + kR ^ kS + kT) ^ bj
	kU = *(*int32)(unsafe.Add(a, uint32(f+bl<<(uint(E)%32)&i)))
	kV = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bl)>>(uint(D)%32))&i)))
	kW = *(*int32)(unsafe.Add(a, uint32(s+int32(uint32(bl)>>(uint(B)%32))&i)))
	kX = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bl)>>(uint(C)%32))&i)))
	kY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	dk = s + bL
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	dl = kZ ^ bl
	*(*int32)(unsafe.Add(a, uint32(dk))) = dl
	dm = kY ^ (kU + (kV ^ (kX + kW))) ^ bk
	*(*int32)(unsafe.Add(a, uint32(dk+4))) = dm
	if uint32(bL) < 4084 {
		dh = dm
		di = dl
		bL = bL + dj
		goto w
	}
	if db&1 != 0 {
		goto x
	}
	dn = da - 1
	if dn != 0 {
		da = dn
		goto t
	}
	li = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	lj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	lk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	ll = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	lm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	ln = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	lo = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	lp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	lq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	lr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	ls = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	lt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	lu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	lv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	lw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	lx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	ly = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	lz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	bo = bQ
y:
	do = 2
	dp = bo << (uint(do) % 32)
	lA = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[56])))
	dq = (bo | 1) << (uint(do) % 32)
	lB = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[56])))
	dr = lA
	ds = lB
	dt = -64
z:
	F = b + 8
	bp = dr ^ lz
	G = 22
	j = 1020
	lC = *(*int32)(unsafe.Add(a, uint32(F+int32(uint32(bp)>>(uint(G)%32))&j)))
	H = 14
	lD = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bp)>>(uint(H)%32))&j)))
	I = 6
	lE = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bp)>>(uint(I)%32))&j)))
	J = 2
	lF = *(*int32)(unsafe.Add(a, uint32(f+bp<<(uint(J)%32)&j)))
	bq = lC + lD ^ lE + lF ^ (ds ^ ly)
	lG = *(*int32)(unsafe.Add(a, uint32(F+int32(uint32(bq)>>(uint(G)%32))&j)))
	lH = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bq)>>(uint(H)%32))&j)))
	lI = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bq)>>(uint(I)%32))&j)))
	lJ = *(*int32)(unsafe.Add(a, uint32(f+bq<<(uint(J)%32)&j)))
	br = lx ^ (lG + lH ^ lI + lJ) ^ bp
	lK = *(*int32)(unsafe.Add(a, uint32(F+int32(uint32(br)>>(uint(G)%32))&j)))
	lL = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(br)>>(uint(H)%32))&j)))
	lM = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(br)>>(uint(I)%32))&j)))
	lN = *(*int32)(unsafe.Add(a, uint32(f+br<<(uint(J)%32)&j)))
	bs = lw ^ (lK + lL ^ lM + lN) ^ bq
	lO = *(*int32)(unsafe.Add(a, uint32(F+int32(uint32(bs)>>(uint(G)%32))&j)))
	lP = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bs)>>(uint(H)%32))&j)))
	lQ = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bs)>>(uint(I)%32))&j)))
	lR = *(*int32)(unsafe.Add(a, uint32(f+bs<<(uint(J)%32)&j)))
	bt = lv ^ (lO + lP ^ lQ + lR) ^ br
	lS = *(*int32)(unsafe.Add(a, uint32(F+int32(uint32(bt)>>(uint(G)%32))&j)))
	lT = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bt)>>(uint(H)%32))&j)))
	lU = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bt)>>(uint(I)%32))&j)))
	lV = *(*int32)(unsafe.Add(a, uint32(f+bt<<(uint(J)%32)&j)))
	bu = lu ^ (lS + lT ^ lU + lV) ^ bs
	lW = *(*int32)(unsafe.Add(a, uint32(F+int32(uint32(bu)>>(uint(G)%32))&j)))
	lX = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bu)>>(uint(H)%32))&j)))
	lY = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bu)>>(uint(I)%32))&j)))
	lZ = *(*int32)(unsafe.Add(a, uint32(f+bu<<(uint(J)%32)&j)))
	bv = lt ^ (lW + lX ^ lY + lZ) ^ bt
	l5 = *(*int32)(unsafe.Add(a, uint32(F+int32(uint32(bv)>>(uint(G)%32))&j)))
	l6 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bv)>>(uint(H)%32))&j)))
	l7 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bv)>>(uint(I)%32))&j)))
	l8 = *(*int32)(unsafe.Add(a, uint32(f+bv<<(uint(J)%32)&j)))
	bw = ls ^ (l5 + l6 ^ l7 + l8) ^ bu
	l9 = *(*int32)(unsafe.Add(a, uint32(F+int32(uint32(bw)>>(uint(G)%32))&j)))
	ma = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bw)>>(uint(H)%32))&j)))
	mb = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bw)>>(uint(I)%32))&j)))
	mc = *(*int32)(unsafe.Add(a, uint32(f+bw<<(uint(J)%32)&j)))
	bx = lr ^ (l9 + ma ^ mb + mc) ^ bv
	md = *(*int32)(unsafe.Add(a, uint32(F+int32(uint32(bx)>>(uint(G)%32))&j)))
	me = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bx)>>(uint(H)%32))&j)))
	mf = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bx)>>(uint(I)%32))&j)))
	mg = *(*int32)(unsafe.Add(a, uint32(f+bx<<(uint(J)%32)&j)))
	by = lq ^ (md + me ^ mf + mg) ^ bw
	mh = *(*int32)(unsafe.Add(a, uint32(F+int32(uint32(by)>>(uint(G)%32))&j)))
	mi = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(by)>>(uint(H)%32))&j)))
	mj = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(by)>>(uint(I)%32))&j)))
	mk = *(*int32)(unsafe.Add(a, uint32(f+by<<(uint(J)%32)&j)))
	bz = lp ^ (mh + mi ^ mj + mk) ^ bx
	ml = *(*int32)(unsafe.Add(a, uint32(F+int32(uint32(bz)>>(uint(G)%32))&j)))
	mm = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bz)>>(uint(H)%32))&j)))
	mn = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bz)>>(uint(I)%32))&j)))
	mo = *(*int32)(unsafe.Add(a, uint32(f+bz<<(uint(J)%32)&j)))
	bA = lo ^ (ml + mm ^ mn + mo) ^ by
	mp = *(*int32)(unsafe.Add(a, uint32(F+int32(uint32(bA)>>(uint(G)%32))&j)))
	mq = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bA)>>(uint(H)%32))&j)))
	mr = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bA)>>(uint(I)%32))&j)))
	ms = *(*int32)(unsafe.Add(a, uint32(f+bA<<(uint(J)%32)&j)))
	bB = ln ^ (mp + mq ^ mr + ms) ^ bz
	mt = *(*int32)(unsafe.Add(a, uint32(F+int32(uint32(bB)>>(uint(G)%32))&j)))
	mu = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bB)>>(uint(H)%32))&j)))
	mv = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bB)>>(uint(I)%32))&j)))
	mw = *(*int32)(unsafe.Add(a, uint32(f+bB<<(uint(J)%32)&j)))
	bC = lm ^ (mt + mu ^ mv + mw) ^ bA
	mx = *(*int32)(unsafe.Add(a, uint32(F+int32(uint32(bC)>>(uint(G)%32))&j)))
	my = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bC)>>(uint(H)%32))&j)))
	mz = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bC)>>(uint(I)%32))&j)))
	mA = *(*int32)(unsafe.Add(a, uint32(f+bC<<(uint(J)%32)&j)))
	bD = ll ^ (mx + my ^ mz + mA) ^ bB
	mB = *(*int32)(unsafe.Add(a, uint32(F+int32(uint32(bD)>>(uint(G)%32))&j)))
	mC = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bD)>>(uint(H)%32))&j)))
	mD = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bD)>>(uint(I)%32))&j)))
	mE = *(*int32)(unsafe.Add(a, uint32(f+bD<<(uint(J)%32)&j)))
	bE = lk ^ (mB + mC ^ mD + mE) ^ bC
	mF = *(*int32)(unsafe.Add(a, uint32(F+int32(uint32(bE)>>(uint(G)%32))&j)))
	mG = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bE)>>(uint(H)%32))&j)))
	mH = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bE)>>(uint(I)%32))&j)))
	mI = *(*int32)(unsafe.Add(a, uint32(f+bE<<(uint(J)%32)&j)))
	du = lj ^ (mF + mG ^ mH + mI) ^ bD
	dv = bE ^ li
	dw = dt + 1
	if dw != 0 {
		dr = dv
		ds = du
		dt = dw
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(R+dq))) = du
	*(*int32)(unsafe.Add(a, uint32(R+dp))) = dv
	if uint32(bo) < 4 {
		bo = bo + 2
		goto y
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = mJ
	mT = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = mV
	mK = int32(*(*int8)(unsafe.Add(a, uint32(l1)+28)))
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(mK)+uint32(_consts[57]))))
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(mL&48)+uint32(_consts[58]))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+28)) = uint8(mM)
	ch = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	P = 16
	Q = -16711936
	K = 8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = int32(uint32((ch^base.I32_rotr(ch, P))&Q)>>(uint(K)%32)) ^ base.I32_rotr(ch, K)
	ci = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = int32(uint32((ci^base.I32_rotr(ci, P))&Q)>>(uint(K)%32)) ^ base.I32_rotr(ci, K)
	cj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = int32(uint32((cj^base.I32_rotr(cj, P))&Q)>>(uint(K)%32)) ^ base.I32_rotr(cj, K)
	ck = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = int32(uint32((ck^base.I32_rotr(ck, P))&Q)>>(uint(K)%32)) ^ base.I32_rotr(ck, K)
	cl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = int32(uint32((cl^base.I32_rotr(cl, P))&Q)>>(uint(K)%32)) ^ base.I32_rotr(cl, K)
	cm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = int32(uint32((cm^base.I32_rotr(cm, P))&Q)>>(uint(K)%32)) ^ base.I32_rotr(cm, K)
	N = l2 + 29
	bO = 0
A:
	cn = bO + R
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	dy = 2
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(dx)>>(uint(dy)%32)))+uint32(_consts[58]))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(mN)
	dz = 1
	dA = 4
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(cn+dz))))
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(dx<<(uint(dA)%32)&48|int32(uint32(dB)>>(uint(dA)%32)))+uint32(_consts[58]))))
	*(*uint8)(unsafe.Add(a, uint32(N+dz))) = uint8(mO)
	dC = dB << (uint(dy) % 32) & 60
	if bO != 21 {
		goto B
	}
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+uint32(_consts[58]))))
	*(*uint8)(unsafe.Add(a, uint32(N+2))) = uint8(mR)
	mS = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+60)) = uint8(mS)
	bP = l2
	goto c
e:
	*(*int32)(unsafe.Add(a, _consts[14])) = 28
	bP = 0
	goto c
j:
	b3 = b2 + 1
	goto k
l:
	b5 = b3 + 1
	goto m
n:
	b7 = b5 + 1
	goto o
p:
	cM = b7 + 1
	goto q
x:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bm ^ k0
	bn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bn ^ k1
	bM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bM ^ k2
	bN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bN ^ k3
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bm ^ k4
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bn ^ k5
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bM ^ k6
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bN ^ k7
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bm ^ k8
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bn ^ k9
	la = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bM ^ la
	lb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bN ^ lb
	lc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bm ^ lc
	ld = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bn ^ ld
	le = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bM ^ le
	lf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bN ^ lf
	lg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bm ^ lg
	lh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bn ^ lh
	db = 0
	goto u
B:
	dD = 3
	dE = 2
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(cn+dE))))
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(dF&63)+uint32(_consts[58]))))
	*(*uint8)(unsafe.Add(a, uint32(N+dD))) = uint8(mP)
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(dC+int32(uint32(dF)>>6))+uint32(_consts[58]))))
	*(*uint8)(unsafe.Add(a, uint32(N+dE))) = uint8(mQ)
	N = N + 4
	bO = bO + dD
	goto A
}
func Fn20513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, la, d, h, lb, fL, lc, ld, fM, fN, df, fO, fP, le, fQ, fR int32
	var lf, b, lg, b7, fS, lh, li, fT, lj, lk, ll, lm, ln, fU, fV, b8 int32
	var lo, dg, dh, di, fW, lp, lq, fX, fY, lr, ls, lt, fZ, f0, lu, dj int32
	var f1, f2, lv, dk, lw, lx, f3, ly, lz, f4, lA, lB, v, T, lC, lD int32
	var H, lE, lF, lG, lH, lI, I, b9, ca, cb, lJ, cc, lK, f5, bl, dl int32
	var dm, f6, dn, do, f7, au, j, dp, lL, lM, ag, aS, lN, f, lO, lP int32
	var f8, av, U, bm, dq, lQ, f9, ga, gb, gc, lR, lS, lT, lU, lV, gd int32
	var lW, e, lX, ge, aw, dr, ds, dt, cd, lY, lZ, l6, du, V, ce, gf int32
	var gg, gh, dv, l7, gi, gj, cf, l8, gk, gl, gm, gn, l9, ma, dw, dx int32
	var dy, gp, mb, mc, gq, gr, gs, gt, cg, gu, md, me, dz, dA, dB, gv int32
	var mf, mg, gw, gx, W, mh, mi, mj, ch, gy, mk, ml, ci, dC, gz, mm int32
	var mn, cj, dD, gA, mo, mp, ck, dE, gB, mq, mr, ms, mt, mu, mv, dF int32
	var dG, dH, dI, dJ, mw, gC, dK, dL, dM, dN, gD, dO, gE, mx, my, gF int32
	var mz, mA, mB, mC, mD, dP, mE, gG, gH, mF, gI, mG, aT, gJ, ax, cl int32
	var aU, mH, mI, gK, gL, cm, gM, dQ, cn, mJ, mK, gN, mL, dR, mM, dS int32
	var mN, gO, gP, mO, mP, mQ, co, gQ, bn, gR, gS, mR, gT, aV, cp, mS int32
	var mT, cq, dT, gU, gV, gW, dU, gX, gY, dV, gZ, mU, mV, g0, g1, g2 int32
	var g3, g4, g5, g6, cr, mW, mX, dW, dX, dY, g7, mY, mZ, g8, g9, dZ int32
	var m0, m1, ha, bo, d0, aW, hb, d1, hc, hd, m2, m3, he, d2, hf, hg int32
	var d3, d4, d5, d6, hh, m4, m5, hi, hj, ay, az, hk, d7, d8, cs, d9 int32
	var hl, hm, ea, hn, ho, hp, eb, hq, m6, m7, hr, hs, ht, hu, hv, hw int32
	var hx, ct, m8, m9, ec, ed, ee, hy, na, nb, hz, hA, ef, hB, bp, cu int32
	var hC, hD, eg, hE, bq, nc, nd, ne, hF, nf, eh, ei, ej, hG, ng, nh int32
	var hH, ni, hI, hJ, hK, nj, aX, hL, ek, el, hM, w, hN, hO, B, cv int32
	var aY, hP, nk, nl, hQ, hR, nm, hS, nn, no, hT, em, en, hU, np, hV int32
	var nq, nr, hW, ns, nt, nu, eo, hX, hY, nv, nw, ep, nx, ny, hZ, cw int32
	var cx, eq, h0, h1, er, h2, h3, br, es, nz, h4, et, nA, nB, nC, h5 int32
	var nD, bs, eu, h6, cy, nE, h7, ev, nF, h8, h9, ew, nG, ia, cz, k int32
	var aZ, ib, X, bt, ic, nH, nI, ex, ey, nJ, nK, nL, id, ie, ig, ih int32
	var ii, bu, aA, aB, aC, nM, ah, bv, c, ij, cA, nN, ik, x, l, il int32
	var J, K, cB, nO, nP, nQ, nR, bw, im, in, a0, ez, C, nS, nT, io int32
	var nU, nV, nW, s, nX, ip, nY, nZ, n0, iq, n1, ir, aD, n2, is, n3 int32
	var it, iu, iv, iw, n4, n5, n6, t, n7, ix, n8, n9, oa, iy, ob, oc int32
	var ai, aj, od, iz, oe, of, o, eA, eB, iA, iB, iC, og, oh, cC, oi int32
	var oj, ok, eC, ol, om, on, oo, eD, op, n, oq, iD, or, os, ot, iE int32
	var ou, iF, ov, ow, ox, oy, eE, oz, oA, oB, oC, eF, aE, iG, oD, cD int32
	var oE, eG, oF, bx, cE, by, oG, oH, iH, a1, eH, iI, oI, oJ, iJ, eI int32
	var oK, oL, oM, oN, bz, iK, oO, oP, iL, oQ, oR, eJ, oS, oT, oU, oV int32
	var bA, iM, eK, oW, eL, oX, oY, oZ, o0, bB, iN, iO, eM, o1, o2, eN int32
	var eO, o3, o4, o5, o6, bC, iP, iQ, eP, o7, o8, o9, pa, bD, iR, pb int32
	var iS, pc, pd, cF, pe, pf, pg, ph, eQ, pi, iT, pj, pk, cG, iU, iV int32
	var pl, eR, pm, pn, po, pp, bE, eS, pq, pr, ps, pt, bF, iW, eT, pu int32
	var pv, pw, px, bG, cH, py, pz, cI, pA, iX, pB, pC, pD, cJ, eU, bH int32
	var iY, eV, pE, pF, pG, pH, bI, iZ, pI, cK, pJ, pK, pL, pM, cL, eW int32
	var pN, pO, pP, pQ, i0, cM, pR, pS, pT, pU, i1, pV, i2, i3, eX, pW int32
	var pX, i4, eY, pY, pZ, p0, p1, bJ, i5, cN, p2, p3, p4, i6, p5, i7 int32
	var p6, p7, p8, cO, p9, cP, qa, cQ, qb, qc, qd, qe, cR, eZ, qf, qg int32
	var qh, qi, i8, cS, qj, qk, ql, qm, i9, qn, ja, jb, e0, qo, qp, qq int32
	var qr, jc, Y, qs, qt, qu, qv, qw, e1, qx, qy, Z, qz, jd, qA, qB int32
	var e2, qC, qD, je, qE, a2, e3, jf, jg, cT, bK, e4, qF, jh, aF, e5 int32
	var qG, qH, qI, qJ, ji, qK, e6, qL, qM, cU, qN, jj, ak, aa, L, cV int32
	var ab, al, N, e7, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv int32
	var jw, jx, jy, qO, a3, qP, qQ, qR, aG, e8, ac, qS, e9, qT, bL, aH int32
	var bM, fa, jz, jA, qU, fb, qV, jB, am, u, O, D, an, ao, P, ad int32
	var ap, ae, aq, qW, aI, fc, jC, fd, qX, qY, qZ, jD, jE, q0, q1, q2 int32
	var jF, q3, q4, jG, q5, q6, jH, q7, q8, jI, q9, ra, rb, rc, jJ, fe int32
	var ff, af, bN, i, E, aJ, a4, a5, y, bO, bP, a6, bQ, jK, rd, fg int32
	var re, rf, rg, rh, cW, ri, rj, rk, jL, rl, rm, rn, jM, ro, rp, rq int32
	var jN, jO, jP, rr, rs, rt, ar, ru, rv, cX, fh, cY, rw, rx, jQ, ry int32
	var rz, rA, rB, rC, rD, rE, rF, rG, rH, rI, rJ, rK, fi, rL, rM, rN int32
	var rO, p, aK, rP, rQ, rR, rS, rT, rU, rV, jR, rW, rX, rY, jS, jT int32
	var z, fj, cZ, c0, rZ, c1, a7, jU, jV, r0, c2, c3, c4, r1, r2, r3 int32
	var fk, fl, jW, jX, fm, jY, jZ, r4, j0, j1, j2, c5, r5, r6, c6, j3 int32
	var j4, r7, r8, r9, j5, j6, sa, sb, sc, j7, sd, se, j8, sf, q, fn int32
	var fo, a8, j9, aL, sg, fp, sh, ka, si, sj, sk, c7, kb, sl, kc, fq int32
	var kd, sm, sn, so, sp, sq, sr, ss, aM, as, ke, kf, kg, kh, st, su int32
	var sv, sw, sx, sy, sz, sA, sB, ki, a9, c8, fr, fs, c9, sC, kj, sD int32
	var sE, sF, sG, da, bR, kk, kl, sH, sI, km, sJ, sK, sL, sM, sN, sO int32
	var sP, sQ, sR, sS, kn, sT, sU, sV, ko, kp, sW, ft, sX, sY, db, fu int32
	var kq, fv, kr, ks, kt, ku, fw, kv, sZ, s0, kw, kx, ky, kz, kA, kB int32
	var kC, dc, s1, s2, fx, fy, fz, kD, s3, s4, kE, kF, fA, kG, bS, kH int32
	var kI, fB, kJ, bT, s5, s6, s7, kK, s8, fC, fD, fE, kL, s9, ta, kM int32
	var tb, kN, kO, dd, tc, kP, td, te, tf, tg, th, ti, tj, de, kQ, kR int32
	var kS, bU, tk, tl, kT, kU, tm, tn, kV, to, tp, tq, kW, kX, tr, kY int32
	var ts, tt, tu, kZ, tv, k0, k1, k2, tw, bV, ba, bW, bX, bY, bZ, b0 int32
	var b1, tx, ty, tz, tA, tB, tC, tD, tE, tF, tG, tH, tI, tJ, tK, bb int32
	var bc, bd, be, bf, bg, bh, b2, aN, aO, aP, aQ, aR, at, b3, b4, b5 int32
	var b6, Q, r, tL, tM, tN, tO, tP, tQ, tR, k3, k4, k5, k6, fF, k7 int32
	var tS, tT, tU, tV, tW, tX, tY, tZ, t0, t1, R, F, G, S, A, t2 int32
	var t3, t4 int32
	var fG, fH, k8, k9, fI, fJ, bi, bj, bk, fK int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mO, nk, ns, oL, oT, oY, o4, o8, pj, pn, pr, pv, pF, pZ, p6, qx
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = qA, qI, q0, q3, q9, rb, rg, rj, ro, rr, ru, rw, ry, rA, rC, rE
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = rG, rI, rN, rQ, rS, r8, sb, si, sm, sr, sy, sA, sL, sN, sR, sT
	_, _, _, _, _ = tt, tx, tD, tW, tY
	g = 0
	la = m.G0
	d = la - 128
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	lb = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if lb != 0 {
		R = l1
		F = l2
		G = l3
		S = d
		A = h
		goto b
	}
	fL = l1 + 52
	lc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	if ld&1 != 0 {
		goto aT
	}
	fR = fL
aU:
	lf = *(*int32)(unsafe.Add(a, uint32(fR)))
	b = Fn20112(m, l0, 0, lc, lf)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if b7 == 0 {
		goto R
	}
	fS = *(*int32)(unsafe.Add(a, uint32(l0)))
	lh = *(*int32)(unsafe.Add(a, uint32(fS)+528))
	if lh == 0 {
		goto aV
	}
aW:
	Fn19920(m, fS, b7)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
R:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = b
	lk = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+21)))
	ll = lk | 1024
	*(*uint16)(unsafe.Add(a, uint32(l1)+21)) = uint16(ll)
	if b == 0 {
		R = l1
		F = l2
		G = l3
		S = d
		A = h
		goto b
	}
	lm = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lm + 1
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+21)))
	if ln&2 == 0 {
		goto S
	}
	fU = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	fV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fV != 0 {
		goto aX
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = fU
	Fn19984(m, l0, 8569922, d+32)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	ls = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	lt = ls | 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(lt)
	R = l1
	F = l2
	G = l3
	S = d
	A = h
b:
	Fn20386(m, A, R)
	a = m.M
	t2 = m.ExcPending
	if t2 != 0 {
		goto a
	}
	if F != 0 {
		goto aZ
	}
a0:
	if G != 0 {
		goto a1
	}
T:
	m.G0 = S + 128
	return
aT:
	fM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	fN = *(*int32)(unsafe.Add(a, uint32(fL)))
	if fN == 0 {
		goto a2
	}
	df = fM + 12
	fO = -1
a3:
	fP = fO + 1
	le = *(*int32)(unsafe.Add(a, uint32(df)))
	if fN != le {
		df = df + 16
		fO = fP
		goto a3
	}
	fQ = fP
a4:
	fR = fM + fQ<<4
	goto aU
a2:
	fQ = -32768
	goto a4
a:
	return
aV:
	li = *(*int32)(unsafe.Add(a, uint32(b7)+24))
	fT = li - 1
	*(*int32)(unsafe.Add(a, uint32(b7)+24)) = fT
	if fT != 0 {
		goto R
	}
	goto aW
S:
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if f0 == 0 {
		goto a5
	}
	lu = *(*int32)(unsafe.Add(a, uint32(fZ)+16))
	dj = lu + 12
	f1 = -1
a6:
	f2 = f1 + 1
	lv = *(*int32)(unsafe.Add(a, uint32(dj)))
	if f0 != lv {
		dj = dj + 16
		f1 = f2
		goto a6
	}
	dk = f2
a7:
	lw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if lw == 0 {
		goto a8
	}
a9:
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if lz&1 == 0 {
		goto ba
	}
U:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = f4
	v = f4
bb:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	lC = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 2 <= lC {
		goto bc
	}
	H = g
bd:
	if T != 1 {
		goto be
	}
bf:
	lF = Fn20577(m, l0, b)
	a = m.M
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	if lF != 0 {
		R = l1
		F = l2
		G = l3
		S = d
		A = h
		goto b
	}
bg:
	lH = Fn20642(m, l0, b, v)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	if lH != 0 {
		R = l1
		F = l2
		G = l3
		S = d
		A = h
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	b9 = I + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cb = 0
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if lJ&128 == cb {
		bl = g
		goto V
	}
	if ca == 0 {
		goto bh
	}
	cc = ca
bi:
	lK = int32(*(*uint16)(unsafe.Add(a, uint32(cc)+55)))
	if lK&3 == 2 {
		bl = cc
		goto V
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(cc)+20))
	if f5 != 0 {
		cc = f5
		goto bi
	}
	bl = 0
V:
	if ca == 0 {
		goto bj
	}
	dl = ca
	dm = cb
	f6 = I
bk:
	if dl == bl {
		goto bl
	}
	dn = f6
bm:
	do = dm + 1
	f7 = *(*int32)(unsafe.Add(a, uint32(dl)+20))
	if f7 != 0 {
		dl = f7
		dm = do
		f6 = dn
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = do + b9
	au = do
	j = bl
	dp = dn
W:
	if l5 != 0 {
		goto bn
	}
	ag = dp
	aS = b9
bo:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = ag
	lN = int32(*(*int16)(unsafe.Add(a, uint32(b)+34)))
	f = Fn19943(m, h, base.I64_extend_i32_u(au+(au+lN)<<2+6))
	a = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	if f == 0 {
		R = l1
		F = l2
		G = l3
		S = d
		A = h
		goto b
	}
	lP = int32(*(*int16)(unsafe.Add(a, uint32(b)+34)))
	f8 = 2
	av = f + lP<<(uint(f8)%32)
	U = av + au<<(uint(f8)%32) + 4
	bm = au + 1
	dq = 0
	lQ = base.B2i32(bm == dq)
	if lQ == dq {
		goto bp
	}
bq:
	f9 = 0
	*(*uint8)(unsafe.Add(a, uint32(bm+U))) = uint8(f9)
	ga = int32(*(*int16)(unsafe.Add(a, uint32(b)+34)))
	if ga <= f9 {
		goto X
	}
	gb = ga << 2
	if gb == 0 {
		goto X
	}
	base.MemoryFill(m, f, int32(255), gb)
X:
	fG = 0
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = fG
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = fG
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = fG
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = l5
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = 512
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = l0
	gc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if gc == 0 {
		goto br
	}
	e = gc
bs:
	lX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if lX <= 0 {
		goto bt
	}
	ge = l2 + 8
	aw = g
	dr = g
	ds = -1
	dt = g
	cd = g
bu:
	if H == 0 {
		goto bv
	}
bw:
	du = ge + aw<<4
	V = *(*int32)(unsafe.Add(a, uint32(du)+4))
	ce = 0
	if V == ce {
		cf = ce
		goto Y
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if gf == 0 {
		cf = ce
		goto Y
	}
	gg = gf
	gh = ce
	dv = V + 1
bx:
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(gg&255)+uint32(_consts[61]))))
	gi = l7 + gh
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	if gj != 0 {
		gg = gj
		gh = gi
		dv = dv + 1
		goto bx
	}
	cf = gi
Y:
	l8 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+34)))
	gk = cf & 255
	gl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(b+cf&15)+64)))
	gn = gl + gm*12
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(gn)+7)))
	if gk != l9 {
		goto Z
	}
	ma = *(*int32)(unsafe.Add(a, uint32(gn)))
	dw = ma
	dx = V
by:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	if dy == gp {
		goto bz
	}
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(dy)+uint32(_consts[61]))))
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(gp)+uint32(_consts[61]))))
	if mb != mc {
		goto Z
	}
bA:
	gq = 1
	dw = dw + gq
	dx = dx + gq
	goto by
aX:
	b8 = fV
bB:
	lo = *(*int32)(unsafe.Add(a, uint32(b8)))
	dg = lo
	dh = fU
bC:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	if di == fW {
		goto bD
	}
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(di)+uint32(_consts[61]))))
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(fW)+uint32(_consts[61]))))
	if lp != lq {
		goto bE
	}
bF:
	fX = 1
	dg = dg + fX
	dh = dh + fX
	goto bC
bE:
	fY = *(*int32)(unsafe.Add(a, uint32(b8)+20))
	if fY != 0 {
		b8 = fY
		goto bB
	}
	goto aY
bD:
	if di != 0 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = b8
	goto S
a5:
	dk = -32768
	goto a7
ba:
	lA = Fn20640(m, l0, b, 130, l2, d+56)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	v = lA
	goto bb
a8:
	lx = *(*int32)(unsafe.Add(a, uint32(fZ)+16))
	f3 = *(*int32)(unsafe.Add(a, uint32(lx)+28))
	if f3 == 0 {
		goto U
	}
	ly = *(*int32)(unsafe.Add(a, uint32(f3)+48))
	if ly == 0 {
		goto U
	}
	goto a9
bc:
	lD = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = lD
	goto bd
be:
	lE = int32(*(*int16)(unsafe.Add(a, uint32(b)+34)))
	if 0 < lE {
		goto bg
	}
	goto bf
bh:
	au = cb
	j = g
	dp = I
	goto W
bj:
	au = cb
	j = bl
	dp = I
	goto W
bl:
	dn = dm + b9
	goto bm
bn:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = I
	lL = *(*int32)(unsafe.Add(a, uint32(l5)+44))
	lM = *(*int32)(unsafe.Add(a, uint32(l5)+40))
	ag = lM
	aS = lL
	goto bo
bp:
	base.MemoryFill(m, U, int32(1), bm)
	goto bq
aa:
	tS = *(*int32)(unsafe.Add(a, _consts[62]))
	if tS != 0 {
		goto bG
	}
bH:
	t0 = *(*int32)(unsafe.Add(a, _consts[63]))
	m.T0[t0].(func(*base.Module, int32))(m, fF)
	a = m.M
	t1 = m.ExcPending
	if t1 != 0 {
		goto a
	}
	R = k3
	F = k4
	G = k5
	S = k6
	A = k7
	goto b
ab:
	tL = *(*int32)(unsafe.Add(a, uint32(r)+356))
	if uint32(tL) <= uint32(Q) {
		goto ac
	}
	tM = *(*int32)(unsafe.Add(a, uint32(r)+348))
	if uint32(tM) <= uint32(Q) {
		goto bI
	}
	tO = *(*int32)(unsafe.Add(a, uint32(r)+352))
	if uint32(Q) < uint32(tO) {
		goto ac
	}
	tP = *(*int32)(unsafe.Add(a, uint32(r)+336))
	*(*int32)(unsafe.Add(a, uint32(Q))) = tP
	*(*int32)(unsafe.Add(a, uint32(r)+336)) = Q
	R = b3
	F = b4
	G = b5
	S = b6
	A = r
	goto b
d:
	if at == 0 {
		k3 = aN
		k4 = aO
		k5 = aP
		k6 = aQ
		fF = aR
		k7 = at
		goto aa
	}
	b3 = aN
	b4 = aO
	b5 = aP
	b6 = aQ
	Q = aR
	r = at
	goto ab
br:
	lR = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if lR != 0 {
		goto ad
	}
	lS = *(*int32)(unsafe.Add(a, uint32(l0)))
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(lS)+80)))
	if lT&8 != 0 {
		goto ad
	}
	lU = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	lV = lU | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(lV)
ad:
	gd = Fn20115(m, l0)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	if gd == 0 {
		aN = l1
		aO = l2
		aP = l3
		aQ = d
		aR = f
		at = h
		goto d
	}
	e = gd
	goto bs
ae:
	aU = ax + cl
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if mH&96 == 0 {
		goto af
	}
	mI = int32(*(*uint16)(unsafe.Add(a, uint32(b)+34)))
	gK = mI
bJ:
	if base.I32_extend16_s(gK) <= 0 {
		goto af
	}
	gL = 0
	cm = f
	gM = gL
	dQ = 8
	cn = gL
bK:
	mJ = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 0 <= mJ {
		bn = cn
		goto r
	}
	mK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gN = mK + dQ
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(gN+2))))
	if mL&96 == 0 {
		bn = cn
		goto r
	}
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(gN))))
	if dR == 0 {
		goto s
	}
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	if mM != 0 {
		goto s
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dS == 0 {
		goto s
	}
	mN = *(*int32)(unsafe.Add(a, uint32(dS)))
	if dR <= mN {
		goto bL
	}
s:
	co = 0
ag:
	if ax&255 != 0 {
		goto bM
	}
	gQ = co & 65533
bN:
	if gQ&65535 == 0 {
		bn = cn
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = 99999
	bn = 1
r:
	gR = gM + 1
	gS = int32(*(*int16)(unsafe.Add(a, uint32(b)+34)))
	if gR < gS {
		cm = cm + 4
		gM = gR
		dQ = dQ + 12
		cn = bn
		goto bK
	}
	if bn != 0 {
		gK = gS
		goto bJ
	}
af:
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	if mR == 1 {
		goto bO
	}
	k8 = 0
bP:
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = k8
	gT = base.B2i32(l4 == 5)
	aV = aU & 255
	cp = 0
	mS = *(*int32)(unsafe.Add(a, uint32(l0)))
	k9 = *(*int64)(unsafe.Add(a, uint32(mS)+32))
	if k9&16384 == 0 {
		goto t
	}
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	if mT != 0 {
		goto t
	}
	if f == 0 {
		goto bQ
	}
	ha = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ha == 0 {
		goto bR
	}
	bo = ha
	d0 = cp
	aW = 1
bS:
	hb = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	if hb <= 0 {
		ay = d0
		az = aW
		goto j
	}
	d1 = bo + 36
	hc = hb
bT:
	hd = *(*int32)(unsafe.Add(a, uint32(d1)))
	m2 = *(*int32)(unsafe.Add(a, uint32(f+hd<<2)))
	if 0 <= m2 {
		goto ah
	}
	if aV != 0 {
		goto bU
	}
bV:
	he = hc - 1
	if he != 0 {
		d1 = d1 + 8
		hc = he
		goto bT
	}
	ay = d0
	az = aW
j:
	hk = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if hk != 0 {
		bo = hk
		d0 = ay
		aW = az
		goto bS
	}
	d7 = ay
	d8 = az
bW:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	if hl != 0 {
		goto bX
	}
	eb = cp
bY:
	hq = *(*int32)(unsafe.Add(a, uint32(cs)+68))
	if hq != 0 {
		goto bZ
	}
	hs = cs + 60
	ht = cs - -64
b0:
	hu = 25704900
	hv = *(*int32)(unsafe.Add(a, uint32(hs)))
	if hv == 0 {
		ef = hu
		goto u
	}
	hw = ht
	hx = hv
b1:
	ct = *(*int32)(unsafe.Add(a, uint32(hw)))
	m8 = *(*int32)(unsafe.Add(a, uint32(ct)+16))
	if eb != m8 {
		goto ai
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	ec = m9
	ed = d9
b2:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	if ee == hy {
		goto b3
	}
	na = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+uint32(_consts[61]))))
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(hy)+uint32(_consts[61]))))
	if na != nb {
		goto ai
	}
b4:
	hz = 1
	ec = ec + hz
	ed = ed + hz
	goto b2
bt:
	aT = g
	gJ = -1
	ax = g
	cl = g
	goto ae
b5:
	aT = dK
	gJ = dL
	ax = dM
	cl = dN
	goto ae
bv:
	lY = *(*int32)(unsafe.Add(a, uint32(ge+aw<<4)))
	lZ = Fn20556(m, d+60, lY)
	a = m.M
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	if lZ != 0 {
		aN = l1
		aO = l2
		aP = l3
		aQ = d
		aR = f
		at = h
		goto d
	}
	goto bw
aj:
	dO = *(*int32)(unsafe.Add(a, uint32(l0)))
	gE = *(*int32)(unsafe.Add(a, uint32(dO)+364))
	if gE == 0 {
		goto k
	}
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+181)))
	if mx != 0 {
		goto k
	}
	my = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if my != 0 {
		goto k
	}
	gF = 23
	mz = *(*int32)(unsafe.Add(a, uint32(dO)+368))
	mA = *(*int32)(unsafe.Add(a, uint32(b)))
	mB = *(*int32)(unsafe.Add(a, uint32(h)+16))
	mC = *(*int32)(unsafe.Add(a, uint32(mB+dk<<4)))
	mD = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	dP = m.T0[gE].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, mz, gF, mA, gD, mC, mD)
	a = m.M
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	if dP == 1 {
		goto b6
	}
	if dP&-3 == 0 {
		goto b7
	}
	gG = 1
	gH = 8652067
b8:
	Fn19984(m, l0, gH, 0)
	a = m.M
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = gG
	b3 = l1
	b4 = l2
	b5 = l3
	b6 = d
	Q = f
	r = h
	goto ab
v:
	*(*int32)(unsafe.Add(a, uint32(f+W<<2))) = aw
	mw = *(*int32)(unsafe.Add(a, uint32(dF+W*12)))
	gC = W
	dK = dG
	dL = dH
	dM = dI
	dN = dJ
	gD = mw
	goto aj
b9:
	if 0 <= W {
		goto ca
	}
	if j != 0 {
		goto ak
	}
	ci = 0
cb:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(ci+V))))
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+uint32(_consts[64]))))
	if dC == gz {
		goto cc
	}
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+uint32(_consts[61]))))
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(gz)+uint32(_consts[61]))))
	if mm == mn {
		goto al
	}
	cj = 0
cd:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(cj+V))))
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+uint32(_consts[65]))))
	if dD == gA {
		goto ce
	}
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(dD)+uint32(_consts[61]))))
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(gA)+uint32(_consts[61]))))
	if mo == mp {
		goto am
	}
	ck = 0
cf:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(ck+V))))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+uint32(_consts[66]))))
	if dE == gB {
		goto cg
	}
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+uint32(_consts[61]))))
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(gB)+uint32(_consts[61]))))
	if mq != mr {
		goto ak
	}
ch:
	ck = ck + 1
	goto cf
w:
	goto b9
Z:
	gr = 1
	gs = base.I32_extend16_s(l8)
	if gs <= gr {
		goto ci
	}
	gt = gs
cj:
	cg = 0
ck:
	gu = gl + cg*12
	md = int32(*(*uint8)(unsafe.Add(a, uint32(gu)+7)))
	if md != gk {
		goto an
	}
	me = *(*int32)(unsafe.Add(a, uint32(gu)))
	dz = me
	dA = V
cl:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	if dB == gv {
		goto cm
	}
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(dB)+uint32(_consts[61]))))
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(gv)+uint32(_consts[61]))))
	if mf != mg {
		goto an
	}
cn:
	gw = 1
	dz = dz + gw
	dA = dA + gw
	goto cl
bz:
	if dy != 0 {
		goto bA
	}
	W = gm
	goto w
ci:
	gt = gr
	goto cj
co:
	W = -1
	goto w
an:
	gx = cg + 1
	if gx != gt {
		cg = gx
		goto ck
	}
	goto co
cm:
	if dB != 0 {
		goto cn
	}
	W = cg
	goto w
ca:
	mh = int32(*(*int16)(unsafe.Add(a, uint32(b)+32)))
	if mh == W {
		goto cp
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(ch+W*12)+10)))
	if j == 0 {
		goto ao
	}
	if gy&1 == 0 {
		goto ao
	}
	dF = ch
	dG = dr
	dH = ds
	dI = dt
	dJ = 1
	goto v
cp:
	mi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mj = *(*int32)(unsafe.Add(a, uint32(du)))
	dF = mi
	dG = mj
	dH = aw
	dI = 1
	dJ = cd
	goto v
ao:
	if gy&96 == 0 {
		dF = ch
		dG = dr
		dH = ds
		dI = dt
		dJ = cd
		goto v
	}
	mk = *(*int32)(unsafe.Add(a, uint32(ch+W*12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = mk
	Fn19984(m, l0, 9279995, d)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	aN = l1
	aO = l2
	aP = l3
	aQ = d
	aR = f
	at = h
	goto d
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = V
	Fn19984(m, l0, 8573115, d+16)
	a = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	mu = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	mv = mu | 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(mv)
	aN = l1
	aO = l2
	aP = l3
	aQ = d
	aR = f
	at = h
	goto d
al:
	ci = ci + 1
	goto cb
x:
	ms = *(*int32)(unsafe.Add(a, uint32(du)))
	gC = -1
	dK = ms
	dL = aw
	dM = 1
	dN = cd
	gD = 9121931
	goto aj
cc:
	if dC == 0 {
		goto x
	}
	goto al
am:
	cj = cj + 1
	goto cd
ce:
	if dD == 0 {
		goto x
	}
	goto am
cg:
	if dE != 0 {
		goto ch
	}
	goto x
k:
	gI = aw + 1
	mG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if gI < mG {
		aw = gI
		dr = dK
		ds = dL
		dt = dM
		cd = dN
		goto bu
	}
	goto b5
b7:
	if dP != 2 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f+gC<<2))) = -1
	goto k
b6:
	gG = gF
	gH = 8894810
	goto b8
bL:
	gO = *(*int32)(unsafe.Add(a, uint32(dS+dR<<4-8)))
	fH = 0
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = fH
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = fH
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = fH
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = 14128
	gP = 0
	if gO == gP {
		co = gP
		goto ag
	}
	mO = Fn20528(m, d+96, gO)
	a = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	mQ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+116)))
	co = mQ
	goto ag
bM:
	gQ = co
	goto bN
bO:
	k8 = -1
	goto bP
y:
	hN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if hN == 0 {
		goto cq
	}
	hO = 0
	B = hN
	cv = hO
	aY = gT
cr:
	if base.B2i32(aV != hO)|base.B2i32(1 < uint32(w))|base.B2i32(B == j) == 0 {
		goto cs
	}
ct:
	nm = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	hS = nm + 1
	nn = int32(*(*uint16)(unsafe.Add(a, uint32(B)+52)))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = hS + nn
	cw = hS
	cx = aY
ap:
	if cw != 0 {
		h1 = cw
		er = cx
		goto cu
	}
	eq = cx
aq:
	h0 = 0
	*(*uint8)(unsafe.Add(a, uint32(U+cv)+1)) = uint8(h0)
	h1 = h0
	er = eq
cu:
	*(*int32)(unsafe.Add(a, uint32(av+cv<<2))) = h1
	h2 = cv + 1
	h3 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if h3 != 0 {
		B = h3
		cv = h2
		aY = er
		goto cr
	}
	br = h2
	es = er
cv:
	nz = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	h4 = nz + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = h4
	et = av + br<<2
	*(*int32)(unsafe.Add(a, uint32(et))) = h4
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = es
	if es == 0 {
		goto ar
	}
	if bm == dq {
		goto ar
	}
	base.MemoryFill(m, U, int32(1), bm)
ar:
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if nA == 0 {
		goto cw
	}
cx:
	h5 = 0
	Fn20551(m, l0, base.B2i32(v|w != h5), dk)
	a = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	bs = 0
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	if eu != 1 {
		goto cy
	}
	cz = bs
	k = h5
	aZ = bs
	ib = bs
	X = bs
cz:
	if T != 2 {
		goto cA
	}
	ic = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	nH = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = nH
	if H != 0 {
		goto cB
	}
	Fn20643(m, l0, b, l3, ag)
	a = m.M
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	ex = ic
	ey = l0
cC:
	nJ = Fn20556(m, d+60, l3)
	a = m.M
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	if nJ != 0 {
		goto cD
	}
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	id = nL
	ie = 1
	ig = ex
	ih = ey
cE:
	ii = id
	bu = ie
	aA = ih
	aB = ig
cF:
	if ii&255 == 1 {
		goto cG
	}
	qr = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	jc = 1
	Y = qr - jc
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = Y
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(h)+36)))
	if qs&jc == 0 {
		Z = g
		goto l
	}
	qt = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if qt != 0 {
		Z = g
		goto l
	}
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if qu != 0 {
		Z = g
		goto l
	}
	if l5 != 0 {
		Z = g
		goto l
	}
	qv = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	if qv&8 != 0 {
		Z = g
		goto l
	}
	qw = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	e1 = qw + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e1
	qx = Fn20420(m, e, 73, 0, e1)
	a = m.M
	qy = m.ExcPending
	if qy != 0 {
		goto a
	}
	Z = e1
l:
	if bu == 0 {
		goto as
	}
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if qz&128 != 0 {
		goto as
	}
	jd = 0
	qA = Fn20421(m, e, 77, jd, cz, k)
	a = m.M
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = e2 + 1
	qC = Fn20421(m, e, 120, e2, 0, cz)
	a = m.M
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	ak = g
	aa = jd
	L = ag
	cV = br
	ab = e2
	al = qC
	N = g
at:
	if H == 0 {
		goto cH
	}
	e7 = aa
	jk = L
	jl = cV
	jm = base.I32_extend16_s(N)
	jn = ab
	jo = N
cI:
	jp = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if jp != 0 {
		goto cJ
	}
	jq = l0
cK:
	jr = 1
	*(*uint8)(unsafe.Add(a, uint32(jq)+20)) = uint8(jr)
	af = e7
	bN = e7
	i = jk
	E = g
	aJ = jl
	a4 = jm
	a5 = H
	y = jn
	bO = g
	bP = jo
	a6 = 1
	bQ = jr
z:
	jK = 0
	if l5 != 0 {
		goto cL
	}
	if base.B2i32(E != 2)&bu != 0 {
		goto cM
	}
cN:
	if T == 2 {
		goto n
	}
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = fg
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fg
	if E == fg {
		goto au
	}
	if 0 <= a5 {
		goto cO
	}
cP:
	if 0 <= aJ {
		goto cQ
	}
cR:
	if E != 2 {
		goto au
	}
	if 0 < au+(aJ^-1)>>31 {
		goto cS
	}
au:
	rg = Fn20646(m, l0, b, 116, 0, I, U, d+96, d+48)
	a = m.M
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
n:
	if E != 0 {
		goto cT
	}
	if j|a6 != 0 {
		goto cU
	}
	rI = Fn20420(m, e, 36, y, Y)
	a = m.M
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	rK = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	fi = rK - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = fi
	rL = Fn20420(m, e, 137, y, k)
	a = m.M
	rM = m.ExcPending
	if rM != 0 {
		goto a
	}
	rN = Fn20421(m, e, 31, i, fi, k)
	a = m.M
	rO = m.ExcPending
	if rO != 0 {
		goto a
	}
	p = fi
	aK = rL
e:
	if ax&255 != 0 {
		goto cV
	}
cW:
	if v != 0 {
		goto av
	}
	if cl != 0 {
		goto av
	}
	if w == 0 {
		goto A
	}
av:
	if w != 0 {
		goto cX
	}
	jR = 0
cY:
	rW = Fn20657(m, l0, v, l2, 0, 3, b, l4)
	a = m.M
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	rY = int32(*(*int16)(unsafe.Add(a, uint32(b)+34)))
	if 0 < rY {
		goto cZ
	}
c0:
	if j != 0 {
		goto A
	}
	if ax&255 != 0 {
		goto A
	}
	sb = Fn20420(m, e, 82, k, X)
	a = m.M
	sc = m.ExcPending
	if sc != 0 {
		goto a
	}
A:
	j7 = 1
	sd = Fn20657(m, l0, v, l2, j7, j7, b, l4)
	a = m.M
	se = m.ExcPending
	if se != 0 {
		goto a
	}
	j8 = int32(*(*int16)(unsafe.Add(a, uint32(b)+34)))
	if 0 < j8 {
		goto c1
	}
	kh = bQ
c2:
	st = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if st&96 != 0 {
		goto c3
	}
c4:
	sv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if sv&1 == 0 {
		goto aw
	}
	Fn20560(m, e, b, aZ)
	a = m.M
	sw = m.ExcPending
	if sw != 0 {
		goto a
	}
	Fn20659(m, l0, v, 130, l2, 1, b, k, l4, p)
	a = m.M
	sx = m.ExcPending
	if sx != 0 {
		goto a
	}
	if T == 2 {
		bV = l1
		ba = l2
		bW = l3
		bX = d
		bY = f
		bZ = h
		b0 = aA
		b1 = aB
		goto B
	}
	if j != 0 {
		goto c5
	}
	sA = Fn20421(m, e, 31, i, p, k)
	a = m.M
	sB = m.ExcPending
	if sB != 0 {
		goto a
	}
c6:
	ki = int32(*(*int16)(unsafe.Add(a, uint32(b)+34)))
	if 0 < ki {
		goto c7
	}
c8:
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if sH&96 == 0 {
		goto aw
	}
	Fn20658(m, l0, aZ, b)
	a = m.M
	sI = m.ExcPending
	if sI != 0 {
		goto a
	}
aw:
	if T == 2 {
		bV = l1
		ba = l2
		bW = l3
		bX = d
		bY = f
		bZ = h
		b0 = aA
		b1 = aB
		goto B
	}
	km = 255
	Fn20660(m, l0, b, av, i, aS, X, k, aU&km, l4&km, p, d+52, f, 0)
	a = m.M
	sJ = m.ExcPending
	if sJ != 0 {
		goto a
	}
	sK = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if sK|aU&255 == 0 {
		goto ax
	}
	if j != 0 {
		goto c9
	}
	sN = Fn20421(m, e, 31, i, p, k)
	a = m.M
	sO = m.ExcPending
	if sO != 0 {
		goto a
	}
ax:
	if w != 0 {
		goto da
	}
db:
	Fn20662(m, l0, b, i, aS, av, -1)
	a = m.M
	sQ = m.ExcPending
	if sQ != 0 {
		goto a
	}
	if kh != 0 {
		goto dc
	}
dd:
	kn = 0
	if base.B2i32(aU&255 == kn)&base.B2i32(uint32(w) <= 1) == kn {
		goto de
	}
df:
	if w != 0 {
		goto dg
	}
	if E == 2 {
		goto dh
	}
	k1 = 4
di:
	k2 = 0
	Fn20663(m, l0, b, i, aS, X, av, k1, k2, k2)
	a = m.M
	tw = m.ExcPending
	if tw != 0 {
		goto a
	}
	bV = l1
	ba = l2
	bW = l3
	bX = d
	bY = f
	bZ = h
	b0 = aA
	b1 = aB
B:
	if Z != 0 {
		goto dj
	}
dk:
	if v != 0 {
		goto dl
	}
dm:
	switch E - 1 {
	case 0:
		goto ay
	case 1:
		goto dn
	default:
	}
	Fn20608(m, e, p)
	a = m.M
	tC = m.ExcPending
	if tC != 0 {
		goto a
	}
	tD = Fn20420(m, e, 40, y, aK)
	a = m.M
	tE = m.ExcPending
	if tE != 0 {
		goto a
	}
ay:
	Fn20608(m, e, Y)
	a = m.M
	tF = m.ExcPending
	if tF != 0 {
		goto a
	}
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if tG != 0 {
		goto C
	}
	tH = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if l5|tH != 0 {
		goto C
	}
	tI = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if tI == 0 {
		goto C
	}
	Fn20650(m, l0)
	a = m.M
	tJ = m.ExcPending
	if tJ != 0 {
		goto a
	}
C:
	if Z == 0 {
		bb = bV
		bc = ba
		bd = bW
		be = bX
		bf = bY
		bg = bZ
		bh = b0
		b2 = b1
		goto o
	}
	Fn20651(m, e, Z, 8909726)
	a = m.M
	tK = m.ExcPending
	if tK != 0 {
		goto a
	}
	bb = bV
	bc = ba
	bd = bW
	be = bX
	bf = bY
	bg = bZ
	bh = b0
	b2 = b1
o:
	if bh == 0 {
		aN = bb
		aO = bc
		aP = bd
		aQ = be
		aR = bf
		at = bg
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+260)) = b2
	aN = bb
	aO = bc
	aP = bd
	aQ = be
	aR = bf
	at = bg
	goto d
az:
	w = hM
	goto y
t:
	hM = 0
	goto az
D:
	if ek != 0 {
		hM = el
		goto az
	}
	goto t
bQ:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dT = *(*int32)(unsafe.Add(a, uint32(b)))
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	if gU == 0 {
		goto do
	}
	gV = gU
	gW = 0
	dU = dT + 1
dp:
	gX = (gW + gV&223) * -1640531535
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	if gY != 0 {
		gV = gY
		gW = gX
		dU = dU + 1
		goto dp
	}
	dV = gX
dq:
	gZ = *(*int32)(unsafe.Add(a, uint32(cq)+68))
	if gZ != 0 {
		goto dr
	}
	g1 = cq + 60
	g2 = cq - -64
ds:
	g3 = 25704900
	g4 = *(*int32)(unsafe.Add(a, uint32(g1)))
	if g4 == 0 {
		dZ = g3
		goto E
	}
	g5 = g2
	g6 = g4
dt:
	cr = *(*int32)(unsafe.Add(a, uint32(g5)))
	mW = *(*int32)(unsafe.Add(a, uint32(cr)+16))
	if dV != mW {
		goto aA
	}
	mX = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	dW = mX
	dX = dT
du:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	if dY == g7 {
		goto dv
	}
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(dY)+uint32(_consts[61]))))
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(g7)+uint32(_consts[61]))))
	if mY != mZ {
		goto aA
	}
dw:
	g8 = 1
	dW = dW + g8
	dX = dX + g8
	goto du
do:
	dV = 0
	goto dq
dr:
	mU = *(*int32)(unsafe.Add(a, uint32(cq)+56))
	mV = base.I32_rem_u_s(dV, mU)
	g0 = gZ + mV<<3
	g1 = g0
	g2 = g0 + 4
	goto ds
E:
	m0 = *(*int32)(unsafe.Add(a, uint32(dZ)+8))
	if m0 != 0 {
		goto dx
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ek = base.B2i32(m1 != 0)
	el = 1
	goto D
dy:
	dZ = g3
	goto E
aA:
	g9 = g6 - 1
	if g9 != 0 {
		g5 = cr
		g6 = g9
		goto dt
	}
	goto dy
dv:
	if dY != 0 {
		goto dw
	}
	dZ = cr
	goto E
dx:
	w = 1
	goto y
bR:
	d7 = cp
	d8 = 1
	goto bW
dz:
	d2 = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	hf = *(*int32)(unsafe.Add(a, uint32(b)))
	if hf == 0 {
		goto dA
	}
	d3 = 1
	if d2 == 0 {
		ay = d3
		az = aW
		goto j
	}
	d4 = d2
	d5 = hf
dB:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	if d6 == hh {
		goto dC
	}
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+uint32(_consts[61]))))
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(hh)+uint32(_consts[61]))))
	if m4 != m5 {
		ay = d3
		az = aW
		goto j
	}
dD:
	hi = 1
	d4 = d4 + hi
	d5 = d5 + hi
	goto dB
ah:
	goto dz
bU:
	m3 = int32(*(*int16)(unsafe.Add(a, uint32(b)+32)))
	if hd == m3 {
		goto ah
	}
	goto bV
aB:
	ay = hj
	az = 2
	goto j
dA:
	hg = 1
	if d2 == 0 {
		hj = hg
		goto aB
	}
	ay = hg
	az = aW
	goto j
dC:
	if d6 != 0 {
		goto dD
	}
	hj = d3
	goto aB
bX:
	hm = hl
	ea = d9 + 1
	hn = cp
dE:
	ho = (hn + hm&223) * -1640531535
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(ea))))
	if hp != 0 {
		hm = hp
		ea = ea + 1
		hn = ho
		goto dE
	}
	eb = ho
	goto bY
bZ:
	m6 = *(*int32)(unsafe.Add(a, uint32(cs)+56))
	m7 = base.I32_rem_u_s(eb, m6)
	hr = hq + m7<<3
	hs = hr
	ht = hr + 4
	goto b0
u:
	hB = *(*int32)(unsafe.Add(a, uint32(ef)+8))
	if hB == 0 {
		ek = d7
		el = d8
		goto D
	}
	bp = hB
	cu = d7
dF:
	hC = *(*int32)(unsafe.Add(a, uint32(bp)+20))
	if hC <= 0 {
		aX = cu
		goto p
	}
	hD = int32(*(*int16)(unsafe.Add(a, uint32(b)+34)))
	if hD <= 0 {
		aX = cu
		goto p
	}
	eg = 0
dG:
	hE = *(*int32)(unsafe.Add(a, uint32(bp+eg<<3)+40))
	bq = 0
dH:
	nc = *(*int32)(unsafe.Add(a, uint32(f+bq<<2)))
	if nc < 0 {
		goto dI
	}
dJ:
	ne = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hF = ne + bq*12
	if hE != 0 {
		goto dK
	}
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(hF)+10)))
	if ni&1 != 0 {
		goto aC
	}
F:
	hI = bq + 1
	if hI != hD {
		bq = hI
		goto dH
	}
	hJ = eg + 1
	if hJ != hC {
		eg = hJ
		goto dG
	}
	aX = cu
p:
	hL = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	if hL != 0 {
		bp = hL
		cu = aX
		goto dF
	}
	ek = aX
	el = d8
	goto D
dL:
	ef = hu
	goto u
ai:
	hA = hx - 1
	if hA != 0 {
		hw = ct
		hx = hA
		goto b1
	}
	goto dL
b3:
	if ee != 0 {
		goto b4
	}
	ef = ct
	goto u
dM:
	hK = 1
	if k9&34359738368 != 0 {
		aX = hK
		goto p
	}
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+26)))
	if nj == 0 {
		aX = hK
		goto p
	}
	w = 2
	goto y
aC:
	goto dM
dI:
	if aV == 0 {
		goto F
	}
	nd = int32(*(*int16)(unsafe.Add(a, uint32(b)+32)))
	if bq != nd {
		goto F
	}
	goto dJ
dK:
	nf = *(*int32)(unsafe.Add(a, uint32(hF)))
	eh = nf
	ei = hE
dN:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	if ej == hG {
		goto dO
	}
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(ej)+uint32(_consts[61]))))
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(hG)+uint32(_consts[61]))))
	if ng != nh {
		goto F
	}
dP:
	hH = 1
	eh = eh + hH
	ei = ei + hH
	goto dN
dO:
	if ej != 0 {
		goto dP
	}
	goto aC
cq:
	br = 0
	es = gT
	goto cv
aD:
	no = int32(*(*uint16)(unsafe.Add(a, uint32(B)+50)))
	if no == 0 {
		eq = aY
		goto aq
	}
	hT = 0
	em = 8
	en = hT
	hU = hT
dQ:
	np = *(*int32)(unsafe.Add(a, uint32(B)+4))
	hV = int32(*(*int16)(unsafe.Add(a, uint32(np+en))))
	if 0 <= hV {
		goto dR
	}
	nr = *(*int32)(unsafe.Add(a, uint32(B)+40))
	hW = *(*int32)(unsafe.Add(a, uint32(nr+em)))
	fJ = 0
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = fJ
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = fJ
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = fJ
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = 14128
	if hW != 0 {
		goto dS
	}
	eo = 0
dT:
	if ax&255 != 0 {
		goto dU
	}
	hX = eo & 65533
dV:
	if hX&65535 != 0 {
		goto aE
	}
dW:
	hY = hU + 1
	nv = int32(*(*uint16)(unsafe.Add(a, uint32(B)+50)))
	if uint32(hY) < uint32(nv) {
		em = em + 16
		en = en + 2
		hU = hY
		goto dQ
	}
	eq = aY
	goto aq
cs:
	hP = *(*int32)(unsafe.Add(a, uint32(B)+36))
	if hP == 0 {
		goto aD
	}
	fI = 0
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = fI
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = fI
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = fI
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = 14128
	nk = Fn20528(m, d+96, hP)
	a = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	hQ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+116)))
	if ax&255 != 0 {
		goto dX
	}
	hR = hQ & 65533
dY:
	if hR == 0 {
		goto aD
	}
	goto ct
dX:
	hR = hQ
	goto dY
dZ:
	nw = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ep = nw + 1
	nx = int32(*(*uint16)(unsafe.Add(a, uint32(B)+52)))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ep + nx
	if l4 != 11 {
		cw = ep
		cx = aY
		goto ap
	}
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(B)+54)))
	if ny == 5 {
		goto d0
	}
	hZ = aY
d1:
	cw = ep
	cx = hZ
	goto ap
aE:
	goto dZ
dR:
	nq = *(*int32)(unsafe.Add(a, uint32(f+hV<<2)))
	if nq < 0 {
		goto dW
	}
	goto aE
dS:
	ns = Fn20528(m, d+96, hW)
	a = m.M
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	nu = int32(*(*uint16)(unsafe.Add(a, uint32(d)+116)))
	eo = nu
	goto dT
dU:
	hX = eo
	goto dV
d0:
	hZ = 1
	goto d1
cw:
	nB = int32(*(*uint16)(unsafe.Add(a, uint32(e)+152)))
	nC = nB | 16
	*(*uint16)(unsafe.Add(a, uint32(e)+152)) = uint16(nC)
	goto cx
cy:
	h6 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cy = h6 + 1
	if v != 0 {
		goto aF
	}
	if cl != 0 {
		goto aF
	}
	if w == 0 {
		h7 = bs
		ev = cy
		goto d2
	}
aF:
	nE = int32(*(*int16)(unsafe.Add(a, uint32(b)+34)))
	h7 = h6 + 2
	ev = cy + nE
d2:
	nF = *(*int32)(unsafe.Add(a, uint32(et)))
	h8 = ev + 1
	h9 = v | aU&255 | w
	if h9 != 0 {
		goto d3
	}
	ew = ev
d4:
	nG = int32(*(*int16)(unsafe.Add(a, uint32(b)+34)))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ew + nG
	if h9 != 0 {
		goto d5
	}
	ia = cy
d6:
	cz = nF
	k = cy
	aZ = ew + 1
	ib = h7
	X = ia
	goto cz
d3:
	ew = h8
	goto d4
d5:
	ia = h8
	goto d6
cA:
	bt = 0
	if H == bt {
		ex = bt
		ey = bt
		goto cC
	}
	ii = eu
	bu = bt
	aA = bt
	aB = g
	goto cF
cB:
	id = eu
	ie = 0
	ig = ic
	ih = l0
	goto cE
cD:
	bb = l1
	bc = l2
	bd = l3
	be = d
	bf = f
	bg = h
	bh = ey
	b2 = ex
	goto o
cG:
	aC = 0
	nM = m.G0
	ah = nM - 48
	m.G0 = ah
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ij = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ij == aC {
		x = aC
		goto aG
	}
	cA = ij
d7:
	nN = *(*int32)(unsafe.Add(a, uint32(cA)))
	if bv == nN {
		goto d8
	}
	ik = *(*int32)(unsafe.Add(a, uint32(cA)+24))
	if ik != 0 {
		cA = ik
		goto d7
	}
	x = aC
aG:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l + 1
	il = int32(*(*int16)(unsafe.Add(a, uint32(b)+34)))
	J = il + 2
	K = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+108))
	nO = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if nO <= cB {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cB + 1
	nR = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bw = nR + cB*20
	im = 0
	*(*int32)(unsafe.Add(a, uint32(bw)+16)) = im
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = im
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(bw))) = 120
	in = cB
ea:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ez = a0 + J
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ez
	C = a0 + 1
	nS = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 2 <= nS {
		goto eb
	}
	bx = ez + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bx
	cE = 0
	by = Fn20606(m, l0, l1, l3, cE, cE, cE, 4, cE)
	a = m.M
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	if by == 0 {
		goto G
	}
	oH = int32(*(*int16)(unsafe.Add(a, uint32(b)+34)))
	if 0 < oH {
		goto ec
	}
ed:
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if oR&128 == 0 {
		goto ee
	}
	iO = b + 8
ef:
	eM = *(*int32)(unsafe.Add(a, uint32(iO)))
	o1 = int32(*(*uint16)(unsafe.Add(a, uint32(eM)+55)))
	if o1&3 != 2 {
		iO = eM + 20
		goto ef
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	eN = int32(*(*int16)(unsafe.Add(a, uint32(o2))))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+108))
	o3 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if o3 <= eO {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = eO + 1
	o6 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bC = o6 + eO*20
	*(*int32)(unsafe.Add(a, uint32(bC)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = eN
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(bC))) = 178
eh:
	iP = a0 + 2
	iQ = eN + a0 + 3
	eP = *(*int32)(unsafe.Add(a, uint32(c)+108))
	o7 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if o7 <= eP {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = eP + 1
	pa = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bD = pa + eP*20
	iR = 0
	*(*int32)(unsafe.Add(a, uint32(bD)+16)) = iR
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = iR
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = iP
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = iQ
	*(*int32)(unsafe.Add(a, uint32(bD))) = 83
q:
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(by)+46)))
	if pb != 0 {
		goto ej
	}
	cG = ez + 1
	iU = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if iU != 0 {
		goto ek
	}
	iV = l0
el:
	pl = 1
	*(*uint8)(unsafe.Add(a, uint32(iV)+20)) = uint8(pl)
	eR = *(*int32)(unsafe.Add(a, uint32(c)+108))
	pm = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if pm <= eR {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = eR + 1
	pp = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bE = pp + eR*20
	*(*int32)(unsafe.Add(a, uint32(bE)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = cG
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(bE))) = 99
en:
	eS = *(*int32)(unsafe.Add(a, uint32(c)+108))
	pq = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if pq <= eS {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = eS + 1
	pt = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bF = pt + eS*20
	iW = 0
	*(*int32)(unsafe.Add(a, uint32(bF)+16)) = iW
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = iW
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(bF))) = 129
ep:
	eT = *(*int32)(unsafe.Add(a, uint32(c)+108))
	pu = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if pu <= eT {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = eT + 1
	px = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bG = px + eT*20
	*(*int32)(unsafe.Add(a, uint32(bG)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(bG))) = 130
	cH = by
H:
	py = *(*int32)(unsafe.Add(a, uint32(l1)))
	if py == 1 {
		goto er
	}
es:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+108))
	pA = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if pA <= cI {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cI + 1
	pD = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cJ = pD + cI*20
	*(*int32)(unsafe.Add(a, uint32(cJ)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(cJ)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 36
	eU = cI
eu:
	if -1 <= il {
		goto ev
	}
ew:
	Fn20648(m, l0, b)
	a = m.M
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+108))
	pJ = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if pJ <= cK {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cK + 1
	pM = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cL = pM + cK*20
	*(*int32)(unsafe.Add(a, uint32(cL)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(cL)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(cL)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(cL))) = 7
	eW = cK
ey:
	pN = *(*int32)(unsafe.Add(a, uint32(c)))
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(pN)+87)))
	if pO != 0 {
		goto I
	}
	pP = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if eW < 0 {
		goto ez
	}
	i0 = eW
eA:
	cM = pP + i0*20
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+1)))
	if pR != 0 {
		goto eB
	}
	if x == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(cM)+16)) = x
	pT = 244
	*(*uint8)(unsafe.Add(a, uint32(cM)+1)) = uint8(pT)
	pU = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = pU + 1
I:
	i1 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if 0 < i1 {
		goto eC
	}
eD:
	i3 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if i3 != 0 {
		goto eE
	}
	eX = l0
eF:
	pW = int32(*(*uint16)(unsafe.Add(a, uint32(eX)+27)))
	pX = pW | 2
	*(*uint16)(unsafe.Add(a, uint32(eX)+27)) = uint16(pX)
	i4 = eU + 1
	eY = *(*int32)(unsafe.Add(a, uint32(c)+108))
	pY = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if pY <= eY {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = eY + 1
	p1 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bJ = p1 + eY*20
	i5 = 0
	*(*int32)(unsafe.Add(a, uint32(bJ)+16)) = i5
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = i5
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = i4
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 40
eH:
	cN = *(*int32)(unsafe.Add(a, uint32(c)+108))
	p2 = *(*int32)(unsafe.Add(a, uint32(c)))
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(p2)+87)))
	if p3 != 0 {
		goto eI
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	i6 = p4 + eU*20
eJ:
	*(*int32)(unsafe.Add(a, uint32(i6)+8)) = cN
	p5 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if p5 <= cN {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cN + 1
	p8 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cO = p8 + cN*20
	*(*int32)(unsafe.Add(a, uint32(cO)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(cO)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(cO))) = 124
G:
	m.G0 = ah + 48
	bb = l1
	bc = l2
	bd = l3
	be = d
	bf = f
	bg = h
	bh = aA
	b2 = aB
	goto o
d8:
	x = cA
	goto aG
d9:
	nP = Fn20127(m, c, 120, l, J, 0)
	a = m.M
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	in = nP
	goto ea
aH:
	Fn20648(m, l0, b)
	a = m.M
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+108))
	qb = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if qb <= cQ {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cQ + 1
	qe = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cR = qe + cQ*20
	*(*int32)(unsafe.Add(a, uint32(cR)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(cR)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(cR)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(cR))) = 7
	eZ = cQ
eM:
	qf = *(*int32)(unsafe.Add(a, uint32(c)))
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(qf)+87)))
	if qg != 0 {
		goto J
	}
	qh = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if eZ < 0 {
		goto eN
	}
	i8 = eZ
eO:
	cS = qh + i8*20
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+1)))
	if qj != 0 {
		goto eP
	}
	if x == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(cS)+16)) = x
	ql = 244
	*(*uint8)(unsafe.Add(a, uint32(cS)+1)) = uint8(ql)
	qm = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = qm + 1
J:
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if 0 < i9 {
		goto eQ
	}
eR:
	jb = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if jb != 0 {
		goto eS
	}
	e0 = l0
eT:
	qo = int32(*(*uint16)(unsafe.Add(a, uint32(e0)+27)))
	qp = qo | 2
	*(*uint16)(unsafe.Add(a, uint32(e0)+27)) = uint16(qp)
	Fn20617(m, by)
	a = m.M
	qq = m.ExcPending
	if qq != 0 {
		goto a
	}
	goto G
eU:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = eQ + 1
	p9 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cP = p9 + eQ*20
	*(*int32)(unsafe.Add(a, uint32(cP)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(cP)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(cP))) = 124
	goto aH
eb:
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if nT&128 == 0 {
		goto eV
	}
	ir = b + 8
eW:
	aD = *(*int32)(unsafe.Add(a, uint32(ir)))
	n2 = int32(*(*uint16)(unsafe.Add(a, uint32(aD)+55)))
	if n2&3 != 2 {
		ir = aD + 20
		goto eW
	}
	is = 0
	n3 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	it = int32(*(*int16)(unsafe.Add(a, uint32(n3))))
	iu = *(*int32)(unsafe.Add(a, uint32(f+it<<2)))
	if is <= iu {
		goto eX
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = Fn19943(m, n6, 52)
	a = m.M
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	if t == 0 {
		goto eY
	}
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = bj
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = bj
	*(*int64)(unsafe.Add(a, uint32(t))) = bj
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = ix
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = bj
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = bj
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 1
	n8 = 65535
	*(*uint16)(unsafe.Add(a, uint32(t)+34)) = uint16(n8)
	n9 = 76
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(n9)
	oa = *(*int32)(unsafe.Add(a, uint32(l0)))
	iy = *(*int32)(unsafe.Add(a, uint32(oa)+132))
	if iy <= ix {
		goto eZ
	}
e0:
	oc = it + 1
	*(*uint16)(unsafe.Add(a, uint32(t)+32)) = uint16(oc)
	ai = t
	aj = aD
c:
	od = *(*int32)(unsafe.Add(a, uint32(l0)))
	iz = Fn20509(m, od, ai)
	a = m.M
	oe = m.ExcPending
	if oe != 0 {
		goto a
	}
	of = int32(*(*int16)(unsafe.Add(a, uint32(b)+34)))
	if 0 < of {
		goto e1
	}
	cD = iz
e2:
	Fn20655(m, l0, l, aj, cD, l1, l3)
	a = m.M
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	eG = 0
	if cD == eG {
		cH = eG
		goto H
	}
	Fn20133(m, bv, cD)
	a = m.M
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	cH = eG
	goto H
eV:
	if aT != 0 {
		goto e3
	}
	nW = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = Fn19943(m, nW, 52)
	a = m.M
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	if s == 0 {
		goto e4
	}
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = bi
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = bi
	*(*int64)(unsafe.Add(a, uint32(s))) = bi
	ip = 0
	*(*int32)(unsafe.Add(a, uint32(s)+48)) = ip
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = bi
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = bi
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 1
	nY = 65535
	*(*uint16)(unsafe.Add(a, uint32(s)+34)) = uint16(nY)
	nZ = 76
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(nZ)
	n0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	iq = *(*int32)(unsafe.Add(a, uint32(n0)+132))
	if ip < iq {
		ai = s
		aj = aC
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = iq
	Fn19984(m, l0, 9244169, ah+16)
	a = m.M
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	ai = s
	aj = aC
	goto c
e3:
	io = 0
	nU = Fn20565(m, bv, aT, io, io)
	a = m.M
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	ai = nU
	aj = aC
	goto c
e4:
	ai = 0
	aj = aC
	goto c
eX:
	iv = *(*int32)(unsafe.Add(a, uint32(l2+iu<<4)+8))
	if iv == 0 {
		ai = is
		aj = aD
		goto c
	}
	iw = 0
	n4 = Fn20565(m, bv, iv, iw, iw)
	a = m.M
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	ai = n4
	aj = aD
	goto c
eY:
	ai = 0
	aj = aD
	goto c
eZ:
	*(*int32)(unsafe.Add(a, uint32(ah)+32)) = iy
	Fn19984(m, l0, 9244169, ah+32)
	a = m.M
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	goto e0
e1:
	o = iz
	eA = f
	eB = 0
e5:
	iA = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 0 <= iA {
		goto e6
	}
	op = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = Fn19943(m, op, 52)
	a = m.M
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
	if n != 0 {
		goto e7
	}
e8:
	if o == 0 {
		goto e9
	}
	eE = *(*int32)(unsafe.Add(a, uint32(o)))
	oz = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if oz <= eE {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = eE + 1
	eF = o + eE<<4
	*(*int32)(unsafe.Add(a, uint32(eF+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(eF+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(eF+8))) = n
	aE = o
m:
	iG = eB + 1
	oD = int32(*(*int16)(unsafe.Add(a, uint32(b)+34)))
	if iG < oD {
		o = aE
		eA = eA + 4
		eB = iG
		goto e5
	}
	cD = aE
	goto e2
e6:
	iB = *(*int32)(unsafe.Add(a, uint32(l2+8+iA<<4)))
	if iB != 0 {
		goto fb
	}
	cC = 0
fc:
	if o == 0 {
		goto fd
	}
	eC = *(*int32)(unsafe.Add(a, uint32(o)))
	ol = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ol <= eC {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = eC + 1
	eD = o + eC<<4
	*(*int32)(unsafe.Add(a, uint32(eD+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(eD+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(eD+8))) = cC
	aE = o
	goto m
fb:
	iC = 0
	og = Fn20565(m, bv, iB, iC, iC)
	a = m.M
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	cC = og
	goto fc
fd:
	oi = *(*int32)(unsafe.Add(a, uint32(l0)))
	oj = Fn20509(m, oi, cC)
	a = m.M
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	aE = oj
	goto m
fe:
	om = *(*int32)(unsafe.Add(a, uint32(l0)))
	on = Fn20575(m, om, o, cC)
	a = m.M
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	aE = on
	goto m
e7:
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = bk
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = bk
	*(*int64)(unsafe.Add(a, uint32(n))) = bk
	iD = 0
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = iD
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = bk
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = bk
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 1
	or = 65535
	*(*uint16)(unsafe.Add(a, uint32(n)+34)) = uint16(or)
	os = 76
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(os)
	ot = *(*int32)(unsafe.Add(a, uint32(l0)))
	iE = *(*int32)(unsafe.Add(a, uint32(ot)+132))
	if iE <= iD {
		goto ff
	}
fg:
	iF = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(iF)
	ov = eB + iF
	*(*uint16)(unsafe.Add(a, uint32(n)+32)) = uint16(ov)
	goto e8
ff:
	*(*int32)(unsafe.Add(a, uint32(ah))) = iE
	Fn19984(m, l0, 9244169, ah)
	a = m.M
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	goto fg
e9:
	ow = *(*int32)(unsafe.Add(a, uint32(l0)))
	ox = Fn20509(m, ow, n)
	a = m.M
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	aE = ox
	goto m
fa:
	oA = *(*int32)(unsafe.Add(a, uint32(l0)))
	oB = Fn20575(m, oA, o, n)
	a = m.M
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	aE = oB
	goto m
ec:
	iH = a0 + 3
	a1 = 0
	eH = f
fh:
	iI = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 0 <= iI {
		goto fi
	}
	iJ = a1 + iH
	eI = *(*int32)(unsafe.Add(a, uint32(c)+108))
	oK = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if oK <= eI {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = eI + 1
	oN = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bz = oN + eI*20
	*(*int32)(unsafe.Add(a, uint32(bz)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = iJ
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(bz))) = 178
fk:
	iK = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if iK <= 0 {
		goto aI
	}
	oO = *(*int32)(unsafe.Add(a, uint32(c)+104))
	oP = 1
	*(*uint16)(unsafe.Add(a, uint32(oO+iK*20-18))) = uint16(oP)
aI:
	iL = a1 + 1
	oQ = int32(*(*int16)(unsafe.Add(a, uint32(b)+34)))
	if iL < oQ {
		a1 = iL
		eH = eH + 4
		goto fh
	}
	goto ed
fi:
	oI = *(*int32)(unsafe.Add(a, uint32(l2+8+iI<<4)))
	Fn20546(m, l0, oI, a1+iH)
	a = m.M
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	goto aI
fj:
	oL = Fn20127(m, c, 178, K, a1, iJ)
	a = m.M
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	goto fk
ee:
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+108))
	oS = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if oS <= eJ {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = eJ + 1
	oV = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bA = oV + eJ*20
	iM = 0
	*(*int32)(unsafe.Add(a, uint32(bA)+16)) = iM
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = iM
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(bA))) = 137
fm:
	eK = a0 + 2
	if aT != 0 {
		goto fn
	}
	eL = *(*int32)(unsafe.Add(a, uint32(c)+108))
	oX = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if oX <= eL {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = eL + 1
	o0 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bB = o0 + eL*20
	iN = 0
	*(*int32)(unsafe.Add(a, uint32(bB)+16)) = iN
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = iN
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = eK
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(bB))) = 137
	goto q
fl:
	oT = Fn20127(m, c, 137, K, C, 0)
	a = m.M
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	goto fm
fn:
	Fn20546(m, l0, aT, eK)
	a = m.M
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	goto q
fo:
	oY = Fn20127(m, c, 137, K, eK, 0)
	a = m.M
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	goto q
eg:
	o4 = Fn20127(m, c, 178, K, eN, C)
	a = m.M
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	goto eh
ei:
	o8 = Fn20127(m, c, 83, iQ, iP, 0)
	a = m.M
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	goto q
ej:
	iS = *(*int32)(unsafe.Add(a, uint32(c)))
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(iS)+87)))
	if pc == 0 {
		goto fp
	}
fq:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+108))
	pi = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if eQ < pi {
		goto eU
	}
	iT = 0
	pj = Fn20127(m, c, 124, K, iT, iT)
	a = m.M
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	goto aH
fp:
	pd = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cF = pd + in*20
	pe = int32(*(*int8)(unsafe.Add(a, uint32(cF)+1)))
	pf = *(*int32)(unsafe.Add(a, uint32(cF)+16))
	Fn20131(m, iS, pe, pf)
	a = m.M
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cF)+16)) = 0
	ph = 189
	*(*uint16)(unsafe.Add(a, uint32(cF))) = uint16(ph)
	goto fq
ek:
	iV = iU
	goto el
em:
	pn = Fn20127(m, c, 99, C, J, cG)
	a = m.M
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	goto en
eo:
	pr = Fn20127(m, c, 129, l, bx, 0)
	a = m.M
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	goto ep
eq:
	pv = Fn20127(m, c, 130, l, cG, bx)
	a = m.M
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	cH = by
	goto H
er:
	Fn20617(m, cH)
	a = m.M
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	goto es
et:
	iX = 0
	pB = Fn20127(m, c, 36, l, iX, iX)
	a = m.M
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	eU = pB
	goto eu
ev:
	bH = 0
fr:
	iY = bH + C
	eV = *(*int32)(unsafe.Add(a, uint32(c)+108))
	pE = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if pE <= eV {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = eV + 1
	pH = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bI = pH + eV*20
	*(*int32)(unsafe.Add(a, uint32(bI)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = iY
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(bI))) = 96
ft:
	iZ = bH + 1
	if J != iZ {
		bH = iZ
		goto fr
	}
	goto ew
fs:
	pF = Fn20127(m, c, 96, l, bH, iY)
	a = m.M
	pG = m.ExcPending
	if pG != 0 {
		goto a
	}
	goto ft
ex:
	pK = Fn20127(m, c, 7, 0, J, C)
	a = m.M
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	eW = pK
	goto ey
ez:
	pQ = *(*int32)(unsafe.Add(a, uint32(c)+108))
	i0 = pQ - 1
	goto eA
eB:
	Fn20118(m, c, cM, x, -12)
	a = m.M
	pS = m.ExcPending
	if pS != 0 {
		goto a
	}
	goto I
eC:
	pV = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if l4 == 11 {
		goto fu
	}
	i2 = l4
fv:
	*(*uint16)(unsafe.Add(a, uint32(pV+i1*20-18))) = uint16(i2)
	goto eD
fu:
	i2 = 2
	goto fv
eE:
	eX = i3
	goto eF
eG:
	pZ = Fn20127(m, c, 40, l, i4, 0)
	a = m.M
	p0 = m.ExcPending
	if p0 != 0 {
		goto a
	}
	goto eH
eI:
	i6 = 25704920
	goto eJ
eK:
	i7 = 0
	p6 = Fn20127(m, c, 124, l, i7, i7)
	a = m.M
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
	goto G
eL:
	qc = Fn20127(m, c, 7, 0, J, C)
	a = m.M
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	eZ = qc
	goto eM
eN:
	qi = *(*int32)(unsafe.Add(a, uint32(c)+108))
	i8 = qi - 1
	goto eO
eP:
	Fn20118(m, c, cS, x, -12)
	a = m.M
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	goto J
eQ:
	qn = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if l4 == 11 {
		goto fw
	}
	ja = l4
fx:
	*(*uint16)(unsafe.Add(a, uint32(qn+i9*20-18))) = uint16(ja)
	goto eR
fw:
	ja = 2
	goto fx
eS:
	e0 = jb
	goto eT
f:
	qW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if qW&128 != 0 {
		goto fy
	}
	q0 = Fn20420(m, e, 137, O, k)
	a = m.M
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
	if D == 0 {
		goto fz
	}
	jG = 0
	if ad == jG {
		fe = D
		ff = jG
		goto aJ
	}
	Fn20607(m, e, ad)
	a = m.M
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	fe = D
	ff = 0
aJ:
	af = am
	bN = u
	i = O
	E = fe
	aJ = an
	a4 = 0
	a5 = ao
	y = P
	bO = ap
	bP = ae
	a6 = ff
	bQ = aq
	goto z
fA:
	a3 = 4
	if v != 0 {
		aG = a3
		goto g
	}
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if qP != 0 {
		aG = a3
		goto g
	}
	if w != 0 {
		aG = a3
		goto g
	}
	if aU&255 != 0 {
		aG = a3
		goto g
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if qQ != 0 {
		aG = a3
		goto g
	}
	if l3 != 0 {
		goto fB
	}
fC:
	aG = 12
g:
	e8 = 0
	ac = Fn20606(m, l0, l1, l3, e8, e8, e8, aG, aS)
	a = m.M
	qS = m.ExcPending
	if qS != 0 {
		goto a
	}
	if ac == 0 {
		bb = l1
		bc = l2
		bd = l3
		be = d
		bf = f
		bg = h
		bh = aA
		b2 = aB
		goto o
	}
	e9 = 1
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+48)))
	bL = qT & e9
	fK = *(*int64)(unsafe.Add(a, uint32(ac)+20))
	aH = base.I32_wrap_i64(int64(uint64(fK) >> 32))
	bM = base.I32_wrap_i64(fK)
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+46)))
	if fa == e9 {
		am = ak
		u = aa
		O = L
		D = e9
		an = aH
		ao = bM
		P = ab
		ad = al
		ap = ac
		ae = N
		aq = bL
		goto f
	}
	jz = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if jz != 0 {
		goto fD
	}
	jA = l0
fE:
	qU = 1
	*(*uint8)(unsafe.Add(a, uint32(jA)+20)) = uint8(qU)
	fb = 2
	if fa != fb {
		goto fF
	}
	if fK < 0 {
		am = ak
		u = aa
		O = L
		D = fb
		an = aH
		ao = bM
		P = ab
		ad = al
		ap = ac
		ae = N
		aq = bL
		goto f
	}
	if L == aH {
		am = ak
		u = aa
		O = L
		D = fb
		an = aH
		ao = bM
		P = ab
		ad = al
		ap = ac
		ae = N
		aq = bL
		goto f
	}
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(U+(aH-I)))))
	if qV != 0 {
		goto fG
	}
	jB = 2
fH:
	am = ak
	u = aa
	O = L
	D = jB
	an = aH
	ao = bM
	P = ab
	ad = al
	ap = ac
	ae = N
	aq = bL
	goto f
aK:
	Fn20621(m, l0, l3, Y, 16)
	a = m.M
	qO = m.ExcPending
	if qO != 0 {
		goto a
	}
	am = js
	u = jt
	O = ju
	D = 1
	an = jv
	ao = H
	P = jw
	ad = jx
	ap = g
	ae = jy
	aq = g
	goto f
cH:
	if l5 == 0 {
		goto fA
	}
	js = ak
	jt = aa
	ju = L
	jv = cV
	jw = ab
	jx = al
	jy = N
	goto aK
fI:
	if H == 0 {
		js = cT
		jt = bK
		ju = ag
		jv = br
		jw = g
		jx = g
		jy = a2
		goto aK
	}
	e7 = bK
	jk = ag
	jl = br
	jm = e3
	jn = g
	jo = a2
	goto cI
as:
	je = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if j != 0 {
		goto fJ
	}
	a2 = 0
fK:
	e3 = base.I32_extend16_s(a2)
	jf = je + e3
	jg = 1
	cT = H + jf + jg
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = cT
	bK = je + jg
	if l5 != 0 {
		goto fI
	}
	e4 = e3 + H
	if T == 2 {
		goto fL
	}
	jh = 0
fM:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aF + 1
	e5 = jh + e4
	if j == 0 {
		goto fN
	}
	qI = Fn20421(m, e, 77, 0, bK, jf)
	a = m.M
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	ji = Fn20420(m, e, 120, aF, e5)
	a = m.M
	qK = m.ExcPending
	if qK != 0 {
		goto a
	}
	e6 = Fn20625(m, l0, j)
	a = m.M
	qL = m.ExcPending
	if qL != 0 {
		goto a
	}
	if e6 == 0 {
		cU = ji
		goto aL
	}
	*(*uint16)(unsafe.Add(a, uint32(e6)+8)) = uint16(e5)
	Fn20654(m, e, e6, -9)
	a = m.M
	qM = m.ExcPending
	if qM != 0 {
		goto a
	}
	cU = ji
aL:
	if bu != 0 {
		ak = cT
		aa = bK
		L = ag
		cV = e4
		ab = aF
		al = cU
		N = a2
		goto at
	}
	Fn20655(m, l0, aF, j, l2, l1, l3)
	a = m.M
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	if T == 2 {
		goto fO
	}
	jj = ag
fP:
	ak = cT
	aa = bK
	L = jj
	cV = e4
	ab = aF
	al = cU
	N = a2
	goto at
fJ:
	qE = int32(*(*int16)(unsafe.Add(a, uint32(j)+50)))
	a2 = qE
	goto fK
fL:
	qF = int32(*(*int16)(unsafe.Add(a, uint32(b)+34)))
	jh = qF
	goto fM
fN:
	qG = Fn20420(m, e, 120, aF, e5)
	a = m.M
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	cU = qG
	goto aL
fO:
	jj = aF
	goto fP
cJ:
	jq = jp
	goto cK
fB:
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+6)))
	if qR&64 != 0 {
		aG = a3
		goto g
	}
	goto fC
fD:
	jA = jz
	goto fE
fF:
	am = ak
	u = aa
	O = L
	D = fa
	an = aH
	ao = bM
	P = ab
	ad = al
	ap = ac
	ae = N
	aq = bL
	goto f
fG:
	jB = 0
	goto fH
aM:
	jJ = 0
	fe = jJ
	ff = jJ
	goto aJ
fQ:
	jH = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if jH != 0 {
		goto fR
	}
	q7 = Fn20647(m, h, j)
	a = m.M
	q8 = m.ExcPending
	if q8 != 0 {
		goto a
	}
	jI = q7
fS:
	q9 = Fn20544(m, e, 99, u, aI, am, jI, aI)
	a = m.M
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	rb = Fn20128(m, e, 140, P, am, u, aI)
	a = m.M
	rc = m.ExcPending
	if rc != 0 {
		goto a
	}
	goto aM
fT:
	Fn20607(m, e, ad)
	a = m.M
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
	af = u
	bN = u
	i = O
	E = D
	aJ = an
	a4 = aI
	a5 = ao
	y = P
	bO = ap
	bP = ae
	a6 = g
	bQ = aq
	goto z
fy:
	aI = base.I32_extend16_s(ae)
	if 0 < aI {
		goto fU
	}
fV:
	if D == 0 {
		goto fQ
	}
	if ad != 0 {
		goto fT
	}
	af = u
	bN = u
	i = O
	E = D
	aJ = an
	a4 = aI
	a5 = ao
	y = P
	bO = ap
	bP = ae
	a6 = g
	bQ = aq
	goto z
fU:
	fc = 0
	jC = aI
	fd = u
fW:
	qX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	qY = int32(*(*int16)(unsafe.Add(a, uint32(qX+fc))))
	Fn20645(m, e, b, O, qY, fd)
	a = m.M
	qZ = m.ExcPending
	if qZ != 0 {
		goto a
	}
	jD = 1
	jE = jC - jD
	if jE != 0 {
		fc = fc + 2
		jC = jE
		fd = fd + jD
		goto fW
	}
	goto fV
fz:
	q2 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	jF = q2 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = jF
	*(*int32)(unsafe.Add(a, uint32(et))) = jF
	q3 = Fn20421(m, e, 130, P, cz, k)
	a = m.M
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	goto aM
fR:
	jI = jH
	goto fS
cL:
	p = Y
	aK = jK
	goto e
cM:
	Fn20617(m, bO)
	a = m.M
	rd = m.ExcPending
	if rd != 0 {
		goto a
	}
	goto cN
cS:
	cW = Fn20552(m, e, 15)
	a = m.M
	ri = m.ExcPending
	if ri != 0 {
		goto a
	}
	rj = Fn20646(m, l0, b, 116, 0, I, U, d+96, d+48)
	a = m.M
	rk = m.ExcPending
	if rk != 0 {
		goto a
	}
	if cW == 0 {
		goto n
	}
	jL = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if jL-1 == cW {
		goto fX
	}
	rl = *(*int32)(unsafe.Add(a, uint32(e)))
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(rl)+87)))
	if rm != 0 {
		goto fY
	}
	rn = *(*int32)(unsafe.Add(a, uint32(e)+104))
	jM = rn + cW*20
fZ:
	*(*int32)(unsafe.Add(a, uint32(jM)+8)) = jL
	goto n
cO:
	re = 0
	*(*uint8)(unsafe.Add(a, uint32(U+(a5-I)))) = uint8(re)
	goto cP
cQ:
	rf = 0
	*(*uint8)(unsafe.Add(a, uint32(U+(aJ-I)))) = uint8(rf)
	goto cR
fX:
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = cW
	goto n
fY:
	jM = 25704920
	goto fZ
cT:
	if i == a5 {
		goto aN
	}
	if i == aJ {
		goto aN
	}
	ro = Fn20128(m, e, 28, i, Y, af, a4)
	a = m.M
	rp = m.ExcPending
	if rp != 0 {
		goto a
	}
aN:
	if E != 1 {
		goto f0
	}
	jO = Y
f1:
	if j != 0 {
		goto f2
	}
	jP = k
f3:
	rr = Fn20420(m, e, 51, jP, Y)
	a = m.M
	rs = m.ExcPending
	if rs != 0 {
		goto a
	}
	p = jO
	aK = jK
	goto e
f0:
	rq = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	jN = rq - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = jN
	jO = jN
	goto f1
f2:
	jP = af
	goto f3
cU:
	rt = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ar = rt - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ar
	ru = Fn20420(m, e, 36, y, Y)
	a = m.M
	rv = m.ExcPending
	if rv != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if a6 != 0 {
		goto f4
	}
	rE = Fn20420(m, e, 136, y, af)
	a = m.M
	rF = m.ExcPending
	if rF != 0 {
		goto a
	}
	rG = Fn20128(m, e, 28, i, ar, af, 0)
	a = m.M
	rH = m.ExcPending
	if rH != 0 {
		goto a
	}
	p = ar
	aK = cX
	goto e
f4:
	if T == 2 {
		p = ar
		aK = cX
		goto e
	}
	if j != 0 {
		goto f5
	}
	rA = Fn20420(m, e, 137, y, k)
	a = m.M
	rB = m.ExcPending
	if rB != 0 {
		goto a
	}
	rC = Fn20421(m, e, 31, i, ar, k)
	a = m.M
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
	p = ar
	aK = cX
	goto e
f5:
	fh = base.I32_extend16_s(bP)
	if 0 < fh {
		goto f6
	}
f7:
	ry = Fn20128(m, e, 28, i, ar, bN, fh)
	a = m.M
	rz = m.ExcPending
	if rz != 0 {
		goto a
	}
	p = ar
	aK = cX
	goto e
f6:
	cY = 0
f8:
	rw = Fn20421(m, e, 96, y, cY, cY+bN)
	a = m.M
	rx = m.ExcPending
	if rx != 0 {
		goto a
	}
	jQ = cY + 1
	if fh != jQ {
		cY = jQ
		goto f8
	}
	goto f7
cV:
	if bu != 0 {
		goto f9
	}
	rQ = Fn20421(m, e, 96, y, gJ, X)
	a = m.M
	rR = m.ExcPending
	if rR != 0 {
		goto a
	}
ga:
	rS = Fn20553(m, e, 13, X)
	a = m.M
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
	goto cW
f9:
	Fn20546(m, l0, aT, X)
	a = m.M
	rP = m.ExcPending
	if rP != 0 {
		goto a
	}
	goto ga
cX:
	rU = Fn20656(m, l0, b)
	a = m.M
	rV = m.ExcPending
	if rV != 0 {
		goto a
	}
	jR = rU
	goto cY
cZ:
	jS = jR | rW
	jT = 0
	z = jT
	fj = jT
gb:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c0 = base.I32_extend16_s(z)
	if c0 < 0 {
		c6 = c0
		goto K
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if rZ&32 == 0 {
		c6 = c0
		goto K
	}
	if z&65535 == 0 {
		goto gc
	}
	c1 = 0
	if 3 <= uint32(z-1) {
		goto gd
	}
	jW = c1
	jX = c1
ge:
	fm = cZ + jW*12 + 10
	jY = fj & 3
	jZ = jX
gf:
	r4 = int32(*(*uint16)(unsafe.Add(a, uint32(fm))))
	j0 = 1
	j1 = int32(uint32(r4^-1)>>5)&j0 + jZ
	j2 = jY - j0
	if j2 != 0 {
		fm = fm + 12
		jY = j2
		jZ = j1
		goto gf
	}
	c5 = j1
aO:
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ+c0*12)+10)))
	if r5&32 == 0 {
		goto gg
	}
	r6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+36)))
	c6 = r6 + (z - c5)
K:
	j3 = ib + base.I32_extend16_s(c6)
	if jS == -1 {
		goto L
	}
	j4 = int32(*(*uint16)(unsafe.Add(a, uint32(cZ+z*12)+10)))
	if uint32(z) <= 31 {
		goto gh
	}
	if j4&1 == 0 {
		goto aP
	}
L:
	Fn20645(m, e, b, i, z, j3)
	a = m.M
	r7 = m.ExcPending
	if r7 != 0 {
		goto a
	}
gi:
	j5 = 1
	j6 = z + j5
	sa = int32(*(*int16)(unsafe.Add(a, uint32(b)+34)))
	if j6 < sa {
		z = j6
		fj = fj + j5
		goto gb
	}
	goto c0
gc:
	c5 = 0
	goto aO
gd:
	a7 = cZ + 46
	jU = c1
	jV = c1
gj:
	r0 = int32(*(*uint16)(unsafe.Add(a, uint32(a7-36))))
	c2 = -1
	c3 = 5
	c4 = 1
	r1 = int32(*(*uint16)(unsafe.Add(a, uint32(a7-24))))
	r2 = int32(*(*uint16)(unsafe.Add(a, uint32(a7-12))))
	r3 = int32(*(*uint16)(unsafe.Add(a, uint32(a7))))
	fk = int32(uint32(r0^c2)>>(uint(c3)%32))&c4 + jV + int32(uint32(r1^c2)>>(uint(c3)%32))&c4 + int32(uint32(r2^c2)>>(uint(c3)%32))&c4 + int32(uint32(r3^c2)>>(uint(c3)%32))&c4
	fl = jU + 4
	if z&2147450876 != fl {
		a7 = a7 + 48
		jU = fl
		jV = fk
		goto gj
	}
	if z&3 == 0 {
		c5 = fk
		goto aO
	}
	jW = fl
	jX = fk
	goto ge
gg:
	c6 = c5
	goto K
aP:
	r8 = Fn20420(m, e, 77, 0, j3)
	a = m.M
	r9 = m.ExcPending
	if r9 != 0 {
		goto a
	}
	goto gi
gh:
	if int32(uint32(jS)>>(uint(z)%32))&1 != 0 {
		goto L
	}
	if j4&1 != 0 {
		goto L
	}
	goto aP
c1:
	sf = *(*int32)(unsafe.Add(a, uint32(d)+56))
	q = aZ
	fn = f
	fo = 10
	a8 = 0
	j9 = j8
	aL = bQ
gk:
	sg = int32(*(*int16)(unsafe.Add(a, uint32(b)+32)))
	if sg == a8 {
		goto gl
	}
	sl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kc = int32(*(*uint16)(unsafe.Add(a, uint32(sl+fo))))
	if kc&96 != 0 {
		goto gm
	}
	fq = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 0 <= fq {
		goto gn
	}
	if sf&1 == 0 {
		goto aQ
	}
	if 31 < uint32(a8) {
		goto aQ
	}
	if int32(uint32(sd)>>(uint(a8)%32))&1 == 0 {
		goto gp
	}
aQ:
	Fn20645(m, e, b, i, a8, q)
	a = m.M
	sq = m.ExcPending
	if sq != 0 {
		goto a
	}
	aM = q
	as = 0
h:
	ke = 1
	kf = a8 + ke
	kg = int32(*(*int16)(unsafe.Add(a, uint32(b)+34)))
	if kf < kg {
		q = aM + ke
		fn = fn + 4
		fo = fo + 12
		a8 = kf
		j9 = kg
		aL = as
		goto gk
	}
	kh = as
	goto c2
gl:
	fp = *(*int32)(unsafe.Add(a, uint32(e)+108))
	sh = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if !(sh <= fp) {
		*(*int32)(unsafe.Add(a, uint32(e)+108)) = fp + 1
		sk = *(*int32)(unsafe.Add(a, uint32(e)+104))
		c7 = sk + fp*20
		kb = 0
		*(*int32)(unsafe.Add(a, uint32(c7)+16)) = kb
		*(*int32)(unsafe.Add(a, uint32(c7)+12)) = kb
		*(*int32)(unsafe.Add(a, uint32(c7)+8)) = q
		*(*int64)(unsafe.Add(a, uint32(c7))) = 77
		aM = q
		as = aL
		goto h
	}
	ka = 0
	si = Fn20127(m, e, 77, ka, q, ka)
	a = m.M
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
	aM = q
	as = aL
	goto h
gm:
	aM = kc<<26>>31 + q
	as = aL
	goto h
gn:
	if a6 != 0 {
		goto gq
	}
	so = *(*int32)(unsafe.Add(a, uint32(l2+8+fq<<4)))
	Fn20546(m, l0, so, q)
	a = m.M
	sp = m.ExcPending
	if sp != 0 {
		goto a
	}
	aM = q
	as = aL
	goto h
gq:
	if T == 2 {
		goto gr
	}
	kd = base.I32_extend16_s(bP)
gs:
	sm = Fn20421(m, e, 96, y, fq+kd, q)
	a = m.M
	sn = m.ExcPending
	if sn != 0 {
		goto a
	}
	aM = q
	as = aL
	goto h
gr:
	kd = j9
	goto gs
gp:
	sr = Fn20420(m, e, 77, 0, q)
	a = m.M
	ss = m.ExcPending
	if ss != 0 {
		goto a
	}
	aM = q
	as = aL
	goto h
c3:
	Fn20658(m, l0, aZ, b)
	a = m.M
	su = m.ExcPending
	if su != 0 {
		goto a
	}
	goto c4
c5:
	sy = Fn20128(m, e, 28, i, p, af, a4)
	a = m.M
	sz = m.ExcPending
	if sz != 0 {
		goto a
	}
	goto c6
c7:
	a9 = aZ
	c8 = 0
	fr = f
	fs = 10
	c9 = ki
gt:
	sC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kj = int32(*(*uint16)(unsafe.Add(a, uint32(sC+fs))))
	if kj&96 != 0 {
		goto gu
	}
	sD = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 0 <= sD {
		da = a9
		bR = c9
		goto M
	}
	sE = int32(*(*int16)(unsafe.Add(a, uint32(b)+32)))
	if c8 == sE {
		da = a9
		bR = c9
		goto M
	}
	Fn20645(m, e, b, i, c8, a9)
	a = m.M
	sF = m.ExcPending
	if sF != 0 {
		goto a
	}
	sG = int32(*(*uint16)(unsafe.Add(a, uint32(b)+34)))
	da = a9
	bR = sG
M:
	kk = 1
	kl = c8 + kk
	if kl < base.I32_extend16_s(bR) {
		a9 = da + kk
		c8 = kl
		fr = fr + 4
		fs = fs + 12
		c9 = bR
		goto gt
	}
	goto c8
gu:
	da = kj<<26>>31 + a9
	bR = c9
	goto M
c9:
	sL = Fn20128(m, e, 28, i, p, af, a4)
	a = m.M
	sM = m.ExcPending
	if sM != 0 {
		goto a
	}
	goto ax
da:
	Fn20661(m, l0, b, k, 0, f, aV)
	a = m.M
	sP = m.ExcPending
	if sP != 0 {
		goto a
	}
	goto db
dc:
	sR = Fn20553(m, e, 145, i)
	a = m.M
	sS = m.ExcPending
	if sS != 0 {
		goto a
	}
	goto dd
de:
	sT = Fn20420(m, e, 132, i, 0)
	a = m.M
	sU = m.ExcPending
	if sU != 0 {
		goto a
	}
	goto df
dg:
	Fn20661(m, l0, b, 0, X, f, aV)
	a = m.M
	sV = m.ExcPending
	if sV != 0 {
		goto a
	}
	if E == 2 {
		goto gv
	}
	ko = 4
gw:
	kp = 0
	Fn20663(m, l0, b, i, aS, X, av, ko, kp, kp)
	a = m.M
	sW = m.ExcPending
	if sW != 0 {
		goto a
	}
	ft = 0
	sX = *(*int32)(unsafe.Add(a, uint32(l0)))
	sY = int32(*(*uint8)(unsafe.Add(a, uint32(sX)+33)))
	if sY&64 == ft {
		goto N
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+60))
	fu = *(*int32)(unsafe.Add(a, uint32(b)))
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(fu))))
	if kq != 0 {
		goto gx
	}
	fw = ft
gy:
	kv = *(*int32)(unsafe.Add(a, uint32(db)+68))
	if kv != 0 {
		goto gz
	}
	kx = db + 60
	ky = db - -64
gA:
	kz = 25704900
	kA = *(*int32)(unsafe.Add(a, uint32(kx)))
	if kA == 0 {
		fA = kz
		goto O
	}
	kB = ky
	kC = kA
gB:
	dc = *(*int32)(unsafe.Add(a, uint32(kB)))
	s1 = *(*int32)(unsafe.Add(a, uint32(dc)+16))
	if fw != s1 {
		goto aR
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	fx = fu
	fy = s2
gC:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(fy))))
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(fx))))
	if fz == kD {
		goto gD
	}
	s3 = int32(*(*uint8)(unsafe.Add(a, uint32(fz)+uint32(_consts[61]))))
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(kD)+uint32(_consts[61]))))
	if s3 != s4 {
		goto aR
	}
gE:
	kE = 1
	fx = fx + kE
	fy = fy + kE
	goto gC
gv:
	ko = 6
	goto gw
N:
	bV = l1
	ba = l2
	bW = l3
	bX = d
	bY = f
	bZ = h
	b0 = aA
	b1 = aB
	goto B
gx:
	fv = fu + 1
	kr = kq
	ks = ft
gF:
	kt = (ks + kr&223) * -1640531535
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(fv))))
	if ku != 0 {
		fv = fv + 1
		kr = ku
		ks = kt
		goto gF
	}
	fw = kt
	goto gy
gz:
	sZ = *(*int32)(unsafe.Add(a, uint32(db)+56))
	s0 = base.I32_rem_u_s(fw, sZ)
	kw = kv + s0<<3
	kx = kw
	ky = kw + 4
	goto gA
O:
	kG = *(*int32)(unsafe.Add(a, uint32(fA)+8))
	if kG == 0 {
		goto N
	}
	bS = kG
gG:
	if f == 0 {
		goto P
	}
	kH = *(*int32)(unsafe.Add(a, uint32(bS)+20))
	if kH <= 0 {
		goto i
	}
	kI = int32(*(*int16)(unsafe.Add(a, uint32(b)+34)))
	if kI <= 0 {
		goto i
	}
	fB = 0
gH:
	kJ = *(*int32)(unsafe.Add(a, uint32(bS+fB<<3)+40))
	bT = 0
gI:
	s5 = *(*int32)(unsafe.Add(a, uint32(f+bT<<2)))
	if s5 < 0 {
		goto gJ
	}
gK:
	s7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kK = s7 + bT*12
	if kJ != 0 {
		goto gL
	}
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(kK)+10)))
	if tb&1 != 0 {
		goto P
	}
Q:
	kN = bT + 1
	if kN != kI {
		bT = kN
		goto gI
	}
	kO = fB + 1
	if kO != kH {
		fB = kO
		goto gH
	}
i:
	k0 = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	if k0 != 0 {
		bS = k0
		goto gG
	}
	goto N
gM:
	fA = kz
	goto O
aR:
	kF = kC - 1
	if kF != 0 {
		kB = dc
		kC = kF
		goto gB
	}
	goto gM
gD:
	if fz != 0 {
		goto gE
	}
	fA = dc
	goto O
P:
	dd = Fn20839(m, l0, b, bS, l2)
	a = m.M
	tc = m.ExcPending
	if tc != 0 {
		goto a
	}
	if dd == 0 {
		goto i
	}
	kP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if kP == 0 {
		goto gN
	}
	de = kP
gO:
	kQ = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if kQ != 0 {
		goto gP
	}
	kR = l0
gQ:
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+128))
	if kS != 0 {
		goto gR
	}
gS:
	kU = Fn20836(m, l0, dd, b, 2)
	a = m.M
	tm = m.ExcPending
	if tm != 0 {
		goto a
	}
	tn = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(tn)+68)) = -1
	if kU == 0 {
		goto i
	}
	kV = kU
gT:
	to = *(*int32)(unsafe.Add(a, uint32(dd)))
	if to != 0 {
		goto gU
	}
	kW = 1
gV:
	kX = 0
	tr = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	kY = tr + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = kY
	ts = *(*int32)(unsafe.Add(a, uint32(kV)+8))
	tt = Fn20544(m, de, 50, k, kX, kY, ts, -4)
	a = m.M
	tu = m.ExcPending
	if tu != 0 {
		goto a
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(de)+108))
	if kZ <= 0 {
		goto i
	}
	tv = *(*int32)(unsafe.Add(a, uint32(de)+104))
	*(*uint16)(unsafe.Add(a, uint32(tv+kZ*20-18))) = uint16(base.B2i32(kW == kX))
	goto i
gJ:
	if aV == 0 {
		goto Q
	}
	s6 = int32(*(*int16)(unsafe.Add(a, uint32(b)+32)))
	if bT != s6 {
		goto Q
	}
	goto gK
gL:
	s8 = *(*int32)(unsafe.Add(a, uint32(kK)))
	fC = kJ
	fD = s8
gW:
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(fD))))
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(fC))))
	if fE == kL {
		goto gX
	}
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(fE)+uint32(_consts[61]))))
	ta = int32(*(*uint8)(unsafe.Add(a, uint32(kL)+uint32(_consts[61]))))
	if s9 != ta {
		goto Q
	}
gY:
	kM = 1
	fC = fC + kM
	fD = fD + kM
	goto gW
gX:
	if fE != 0 {
		goto gY
	}
	goto P
gN:
	td = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if td != 0 {
		goto aS
	}
	te = *(*int32)(unsafe.Add(a, uint32(l0)))
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(te)+80)))
	if tf&8 != 0 {
		goto aS
	}
	tg = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	th = tg | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(th)
aS:
	ti = Fn20115(m, l0)
	a = m.M
	tj = m.ExcPending
	if tj != 0 {
		goto a
	}
	de = ti
	goto gO
gP:
	kR = kQ
	goto gQ
gR:
	bU = kS
gZ:
	tk = *(*int32)(unsafe.Add(a, uint32(bU)))
	if dd == tk {
		goto g0
	}
g1:
	kT = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	if kT != 0 {
		bU = kT
		goto gZ
	}
	goto gS
g0:
	tl = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	if tl == 2 {
		kV = bU
		goto gT
	}
	goto g1
gU:
	tp = *(*int32)(unsafe.Add(a, uint32(l0)))
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(tp)+33)))
	kW = tq & 32
	goto gV
dh:
	k1 = 6
	goto di
dj:
	tx = Fn20420(m, e, 88, Z, 1)
	a = m.M
	ty = m.ExcPending
	if ty != 0 {
		goto a
	}
	goto dk
dl:
	Fn20659(m, l0, v, 130, ba, 2, b, k, l4, p)
	a = m.M
	tz = m.ExcPending
	if tz != 0 {
		goto a
	}
	goto dm
dn:
	Fn20608(m, e, p)
	a = m.M
	tA = m.ExcPending
	if tA != 0 {
		goto a
	}
	Fn20617(m, bO)
	a = m.M
	tB = m.ExcPending
	if tB != 0 {
		goto a
	}
	goto ay
ac:
	tQ = *(*int32)(unsafe.Add(a, uint32(r)+528))
	if tQ == 0 {
		k3 = b3
		k4 = b4
		k5 = b5
		k6 = b6
		fF = Q
		k7 = r
		goto aa
	}
	Fn19923(m, r, Q)
	a = m.M
	tR = m.ExcPending
	if tR != 0 {
		goto a
	}
	R = b3
	F = b4
	G = b5
	S = b6
	A = r
	goto b
bI:
	tN = *(*int32)(unsafe.Add(a, uint32(r)+344))
	*(*int32)(unsafe.Add(a, uint32(Q))) = tN
	*(*int32)(unsafe.Add(a, uint32(r)+344)) = Q
	R = b3
	F = b4
	G = b5
	S = b6
	A = r
	goto b
bG:
	tT = *(*int32)(unsafe.Add(a, _consts[67]))
	tU = m.T0[tT].(func(*base.Module, int32) int32)(m, fF)
	a = m.M
	tV = m.ExcPending
	if tV != 0 {
		goto a
	}
	tW = 25704416
	tX = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = tX - tU
	tY = 25704452
	tZ = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[69])) = tZ - 1
	goto bH
aZ:
	Fn20133(m, A, F)
	a = m.M
	t3 = m.ExcPending
	if t3 != 0 {
		goto a
	}
	goto a0
a1:
	Fn19924(m, A, G)
	a = m.M
	t4 = m.ExcPending
	if t4 != 0 {
		goto a
	}
	goto T
	goto T
}
func Fn22273(m *base.Module, l0 int32) {
	a := m.M
	var l, iF, a9, dx, dy, dz, dA, dB, dC, n, K, bG, bH, dD, dE, iG int32
	var iH, dF, dG, bI, dH, iI, dI, ba, iJ, iK, dJ, dK, iL, bJ, iM, ac int32
	var iN, dL, t, b, A, ay, ad, az, d, i, aA, o, dM, dN, iO, B int32
	var dO, dP, iP, aB, L, dQ, dR, C, dS, aC, aD, dT, dU, bK, dV, D int32
	var aE, aF, dW, dX, bL, dY, dZ, E, d0, u, iQ, d1, iR, d2, ae, bM int32
	var d3, af, aG, d4, d5, d6, iS, iT, d7, d8, d9, ea, eb, ec, iU, iV int32
	var ed, ee, ef, eg, eh, ei, iW, iX, ej, ek, el, bb, bc, bd, be, p int32
	var q, em, F, aH, bf, aI, bg, aJ, iY, en, iZ, i0, v, i1, i2, eo int32
	var bN, i3, i4, i5, bO, ag, i6, ep, bP, eq, er, bQ, es, et, bR, i7 int32
	var eu, i8, i9, ev, aK, ew, aL, aM, ex, ey, ez, eA, N, O, ja, eB int32
	var eC, P, eD, jb, jc, bS, jd, je, jf, eE, eF, eG, bT, aN, jg, bh int32
	var jh, eH, ji, jj, eI, jk, jl, eJ, jm, jn, bU, eK, eL, bi, jo, jp int32
	var eM, eN, jq, r, jr, js, bj, bk, bl, jt, ju, jv, jw, jx, jy, jz int32
	var jA, jB, bm, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, eO, jN int32
	var jO, jP, jQ, eP, jR, jS, aO, jT, eQ, eR, eS, eT, jU, bV, w, jV int32
	var bW, bn, bX, jW, bY, eU, bZ, ah, jX, eV, eW, jY, eX, jZ, eY, eZ int32
	var j0, e0, j1, e1, j2, e2, j3, j4, j5, j6, j7, b0, e3, e4, e5, b1 int32
	var aP, ai, bo, b2, j8, aj, G, e6, e7, Q, e8, j9, e9, fa, ka, fb int32
	var fc, kb, kc, kd, ke, aQ, fd, fe, kf, b3, kg, ak, H, ff, fg, R int32
	var fh, kh, fi, fj, ki, fk, fl, kj, kk, kl, km, aR, fm, fn, b4, kn int32
	var al, I, fo, fp, S, fq, ko, fr, fs, kp, ft, fu, kq, kr, ks, kt int32
	var aS, fv, fw, ku, fx, fy, fz, b5, fA, kv, b6, b7, fB, fC, kw, fD int32
	var fE, fF, x, f, kx, j, b8, b9, ky, kz, s, aT, am, ca, an, fG int32
	var bp, fH, fI, bq, fJ, kA, cb, fK, fL, fM, T, aU, kB, aV, fN, kC int32
	var fO, kD, cc, kE, U, fP, fQ, br, fR, kF, cd, kG, fS, fT, fU, V int32
	var aW, kH, aX, bs, fV, kI, fW, kJ, fX, kK, fY, kL, kM, kN, kO, W int32
	var kP, kQ, fZ, kR, ce, kS, cf, f0, kT, f1, kU, f2, kV, cg, kW, kX int32
	var kY, kZ, k0, f3, f4, f5, f6, f7, ao, ap, bt, f8, ch, f9, ci, ga int32
	var k1, k2, cj, ck, cl, bu, gb, cm, gc, cn, gd, k3, k4, co, cp, cq int32
	var cr, cs, ct, cu, bv, c, k5, k6, aY, bw, aZ, k7, k8, ge, k9, cv int32
	var cw, cx, cy, la, lb, gf, lc, ld, le, lf, lg, gg, lh, li, lj, lk int32
	var ll, cz, y, cA, gh, aq, lm, gi, gj, ln, lo, gk, lp, gl, gm, lq int32
	var lr, gn, ls, cB, lt, lu, gp, lv, lw, gq, lx, ly, gr, lz, gs, lA int32
	var lB, lC, gt, gu, gv, gw, gx, lD, gy, gz, gA, gB, gC, lE, lF, e int32
	var g, lG, lH, a0, gD, lI, gE, cC, lJ, a1, gF, lK, gG, cD, lL, k int32
	var lM, lN, lO, gH, lP, gI, cE, lQ, a2, gJ, lR, gK, cF, lS, a3, gL int32
	var lT, gM, cG, lU, a4, gN, lV, gO, cH, lW, a5, gP, lX, gQ, cI, lY int32
	var a6, gR, lZ, gS, cJ, l1, cK, l2, l3, l4, gT, a7, gU, z, gV, cL int32
	var X, l5, l6, gW, l7, l8, gX, l9, ma, gY, mb, mc, gZ, md, me, g0 int32
	var mf, mg, g1, g2, ar, mh, mi, mj, mk, ml, mm, cM, J, mn, h, g3 int32
	var g4, g5, g6, g7, bx, Y, g8, mo, mp, g9, mq, mr, ha, ms, mt, hb int32
	var mu, mv, cN, hc, by, hd, mw, mx, he, hf, hg, hh, hi, hj, bz, Z int32
	var hk, my, mz, hl, mA, mB, hm, mC, mD, hn, mE, mF, cO, ho, bA, hp int32
	var mG, mH, hq, hr, hs, ht, hu, hv, bB, aa, hw, mI, mJ, hx, mK, mL int32
	var hy, mM, mN, hz, mO, mP, cP, hA, hB, bC, mQ, mR, hC, mS, hD, hE int32
	var hF, hG, hH, hI, mT, mU, mV, hJ, mW, as, hK, hL, hM, mX, hN, cQ int32
	var at, mY, mZ, hO, hP, hQ, m0, m1, m2, au, m3, ab, bD, hR, m4, hS int32
	var hT, hU, av, m5, cR, hV, hW, hX, aw, m6, m7, hY, hZ, ax, m8, cS int32
	var cT, h0, h1, a8, m9, na, nb, nc, nd, ne, nf, ng, nh, ni, h2, h3 int32
	var nj, h4, h5, h6, nk, h7, h8, nl, h9, nm, nn, no, np, nq, nr, ns int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, bE, c6, bF, c7 float64
	var c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, ia, dk, ib, dl float64
	var dm, dn, ic, nt, do, id, nu, dp, ie, nv, dq, ig, ih, ii, nw, dr float64
	var ds, ij, nx, ik, ny, il, nz, im, nA, in, nB, io, nC, dt, du, dv float64
	var dw, ip, nD, iq, nE, ir, nF, is, nG, it, nH, iu, nI, iv, nJ, iw float64
	var nK, ix, nL, iy, nM, iz, nN, iA, nO, iB, nP, iC, nQ, iD, nR, iE float64
	var nS float64
	var nT int64
	_, _, _ = iO, iP, lG
	l = 0
	iF = m.G0
	a9 = iF - 16
	m.G0 = a9
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	if dx != 0 {
		n = dx
		goto o
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if dy != 0 {
		n = dy
		goto o
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+540))
	if dz != 0 {
		n = dz
		goto o
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if dA == 0 {
		goto F
	}
	cU = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), base.F64_convert_i32_s(dA)), float64(0.5)))
	if base.F64_ge(cU, float64(-2.147483648e+09)) != 0 {
		goto aq
	}
	dB = 0
ar:
	if base.F64_le(cU, float64(2.147483647e+09)) != 0 {
		goto as
	}
	dC = 0
at:
	n = dC
o:
	if n <= 0 {
		goto F
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if 0 < K {
		goto au
	}
	cW = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), base.F64_convert_i32_s(n)), float64(0.5)))
	if base.F64_ge(cW, float64(-2.147483648e+09)) != 0 {
		goto av
	}
	dD = 0
aw:
	if base.F64_le(cW, float64(2.147483647e+09)) != 0 {
		goto ax
	}
	dE = 0
ay:
	dG = n
	bI = dE
az:
	*(*int32)(unsafe.Add(a, uint32(l0)+528)) = bI
	*(*int32)(unsafe.Add(a, uint32(l0)+532)) = dG
	dH = bI
aA:
	iI = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	dI = dH
	ba = iI & -8193
aB:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = ba
	if ba&262272 == 262144 {
		goto aC
	}
aD:
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if base.B2i32(uint32(dI-105001) < 4294957295) == 0 {
		goto aE
	}
	bJ = dJ
aF:
	if bJ&6291456 != 0 {
		goto aG
	}
	v = bJ
aH:
	if v&256 != 0 {
		goto aI
	}
	eo = 16512
	if v&eo != eo {
		goto f
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+462)))
	i3 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+464)))
	if bN != i3 {
		goto f
	}
	i4 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+466)))
	if bN != i4 {
		goto f
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+468)) = uint16(bN)
	i5 = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = i5 | 2048
f:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if bO == 3 {
		goto aJ
	}
	if bO&4 != 0 {
		goto aK
	}
	eu = v & -8388609
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = eu
	i8 = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = i8 & -8193
	i9 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+432)))
	if i9 != 0 {
		aK = eu
		goto G
	}
	ev = v & -8388993
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = ev
	aK = ev
G:
	if bO&2 != 0 {
		goto p
	}
	ew = 4352
	if aK&ew != ew {
		goto p
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+592)))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+468)))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if base.I32_popcnt(ex) != 1 {
		N = aM
		O = aL
		goto h
	}
	switch base.I32_ctz(ex) {
	case 0:
		goto aL
	case 1:
		goto aM
	case 2:
		goto aN
	default:
		N = aM
		O = aL
	}
h:
	*(*uint16)(unsafe.Add(a, uint32(l0)+464)) = uint16(N)
	*(*uint16)(unsafe.Add(a, uint32(l0)+466)) = uint16(N)
	*(*uint16)(unsafe.Add(a, uint32(l0)+462)) = uint16(N)
	if aK&33554432 != 0 {
		goto p
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+588)) = uint16(O)
	*(*uint16)(unsafe.Add(a, uint32(l0)+590)) = uint16(O)
	*(*uint16)(unsafe.Add(a, uint32(l0)+586)) = uint16(O)
p:
	r = aK
i:
	if r&896 != 640 {
		goto H
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if jr == 16 {
		goto H
	}
	js = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+462)))
	bj = 255
	bk = 32895
	bl = 16
	jt = int32(uint32(js*bj+bk) >> (uint(bl) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+462)) = uint16(jt)
	ju = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+464)))
	jv = int32(uint32(ju*bj+bk) >> (uint(bl) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+464)) = uint16(jv)
	jw = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+466)))
	jx = int32(uint32(jw*bj+bk) >> (uint(bl) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+466)) = uint16(jx)
	jy = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+468)))
	jz = int32(uint32(jy*bj+bk) >> (uint(bl) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+468)) = uint16(jz)
H:
	if r&67109888 == 0 {
		goto q
	}
	if r&384 != 128 {
		goto q
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if jA != 16 {
		goto q
	}
	jB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+462)))
	bm = 257
	jC = jB * bm
	*(*uint16)(unsafe.Add(a, uint32(l0)+462)) = uint16(jC)
	jD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+464)))
	jE = jD * bm
	*(*uint16)(unsafe.Add(a, uint32(l0)+464)) = uint16(jE)
	jF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+466)))
	jG = jF * bm
	*(*uint16)(unsafe.Add(a, uint32(l0)+466)) = uint16(jG)
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+468)))
	jI = jH * bm
	*(*uint16)(unsafe.Add(a, uint32(l0)+468)) = uint16(jI)
q:
	jJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+468)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+478)) = uint16(jJ)
	nT = *(*int64)(unsafe.Add(a, uint32(l0)+460))
	*(*int64)(unsafe.Add(a, uint32(l0)+470)) = nT
	if r&8192 != 0 {
		goto d
	}
	if r&6291456 != 0 {
		goto aO
	}
	eO = r
aP:
	if eO&128 == 0 {
		goto I
	}
	jN = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	if uint32(jN-105001) < 4294957295 {
		goto d
	}
	jO = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if uint32(jO-105001) < 4294957295 {
		goto d
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+452)))
	if jP != 3 {
		goto I
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	if uint32(jQ-105001) < 4294957295 {
		goto d
	}
I:
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if eP&8388608 != 0 {
		goto aQ
	}
	aO = eP
aR:
	if aO&128 == 0 {
		J = aO
		goto e
	}
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if jT != 3 {
		J = aO
		goto e
	}
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+432)))
	if eQ != 0 {
		goto aS
	}
	e2 = aO
aT:
	cM = e2 & -129
aU:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = cM
	J = cM
e:
	if J&4104 != 8 {
		goto g
	}
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if mn != 3 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = J & -4105
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+424)))
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+568)))
	if 6 < uint32((g3-1)&255) {
		goto r
	}
	if h == 0 {
		goto r
	}
	g4 = 8 - g3
	g5 = h & 3
	g6 = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	g7 = 0
	if 4 <= uint32(h) {
		goto aV
	}
	hc = g7
aW:
	by = g6 + hc*3
	hd = g5
aX:
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	mx = int32(uint32(mw) >> (uint(g4&65535) % 32))
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(mx)
	he = hd - 1
	if he != 0 {
		by = by + 3
		hd = he
		goto aX
	}
r:
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+569)))
	if 6 < uint32((hf-1)&255) {
		goto s
	}
	if h == 0 {
		goto s
	}
	hg = 8 - hf
	hh = h & 3
	hi = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	hj = 0
	if 4 <= uint32(h) {
		goto aY
	}
	ho = hj
aZ:
	bA = ho*3 + hi + 1
	hp = hh
a0:
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	mH = int32(uint32(mG) >> (uint(hg&65535) % 32))
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(mH)
	hq = hp - 1
	if hq != 0 {
		bA = bA + 3
		hp = hq
		goto a0
	}
s:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+570)))
	if 6 < uint32((hr-1)&255) {
		goto g
	}
	if h == 0 {
		goto g
	}
	hs = 8 - hr
	ht = h & 3
	hu = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	hv = 0
	if 4 <= uint32(h) {
		goto a1
	}
	hA = hv
a2:
	hB = ht
	bC = hA*3 + hu + 2
a3:
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	mR = int32(uint32(mQ) >> (uint(hs&65535) % 32))
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(mR)
	hC = hB - 1
	if hC != 0 {
		hB = hC
		bC = bC + 3
		goto a3
	}
g:
	m.G0 = a9 + 16
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+436)))
	if mS != 0 {
		goto a4
	}
	mV = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = mV
	hJ = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = hJ
	mW = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	as = mW
	hK = hJ
a5:
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+442)))
	if as&4 != 0 {
		goto a6
	}
	cQ = hL
a7:
	at = cQ & 255
	if as&4096 != 0 {
		goto a8
	}
	if as&512 == 0 {
		ab = at
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = as & -4609
	ab = at
t:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	hR = bD & 32768
	if hR == 0 {
		av = ab
		goto u
	}
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	switch m4 {
	case 0:
		goto a9
	default:
		av = ab
	case 2, 3:
		goto ba
	}
u:
	if bD&16384 == 0 {
		aw = av
		goto v
	}
	if hR != 0 {
		goto J
	}
	m5 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+432)))
	if int32(uint32(bD)>>12)&base.B2i32(m5 != 0) != 0 {
		goto J
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if cR != 4 {
		goto bb
	}
J:
	if uint32(av) < 17 {
		goto bc
	}
	hV = 64
bd:
	aw = hV
v:
	if bD&1048576 != 0 {
		goto be
	}
	ax = aw
bf:
	m8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+447)) = uint8(m8)
	*(*uint8)(unsafe.Add(a, uint32(l0)+446)) = uint8(ax)
	cS = 7
	cT = 3
	h0 = (hK + cS) & -8
	if uint32(cS) < uint32(ax) {
		goto bg
	}
	h1 = int32(uint32(ax*h0) >> (uint(cT) % 32))
bh:
	a8 = int32(uint32(ax+cS)>>(uint(cT)%32)) + h1 + 49
	m9 = *(*int32)(unsafe.Add(a, uint32(l0)+816))
	if uint32(m9) < uint32(a8) {
		goto bi
	}
bj:
	h7 = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	if h7 != -1 {
		goto bk
	}
	Fn22232(m, l0, 8397157)
	a = m.M
	nq = m.ExcPending
	if nq != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	dF = 100000
	dG = dF
	bI = dF
	goto az
aq:
	dB = base.I32_trunc_sat_f64_s(cU)
	goto ar
as:
	dC = dB
	goto at
K:
	iH = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	dI = K
	ba = iH | 8192
	goto aB
bl:
	iG = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+528)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+532)) = n
	if base.B2i32(uint32(iG-105001) < 4294957295) == 0 {
		dH = K
		goto aA
	}
	goto K
au:
	if n == 0 {
		bG = l
		goto L
	}
	if K == 0 {
		bG = l
		goto L
	}
	cV = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_s(n), base.F64_convert_i32_s(K)), float64(100000)), float64(0.5)))
	if base.F64_le(cV, float64(2.147483647e+09)) == 0 {
		bH = l
		goto M
	}
	if base.F64_ge(cV, float64(-2.147483648e+09)) == 0 {
		bH = l
		goto M
	}
	bG = base.I32_trunc_sat_f64_s(cV)
L:
	*(*int32)(unsafe.Add(a, uint32(a9+12))) = bG
	bH = 1
M:
	if bH != 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+528)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+532)) = n
	goto K
av:
	dD = base.I32_trunc_sat_f64_s(cW)
	goto aw
ax:
	dE = dD
	goto ay
aC:
	iJ = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+432)) = uint16(iJ)
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = ba & -41943425
	iK = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = iK & -8193
	goto aD
aE:
	dK = dJ & -8388609
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = dK
	iL = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = iL & -8193
	bJ = dK
	goto aF
aG:
	iM = m.G0
	ac = iM - 48
	m.G0 = ac
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+733)))
	if iN != 0 {
		goto c
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if base.B2i32(dL&65536 == 0)&base.B2i32(dL&8388672 != 64) != 0 {
		goto N
	}
	t = ac + 12
	b = l0 + 492
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 110000 < uint32(A) {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ay < 0 {
		goto a
	}
	if 110000-A < ay {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 110000 < uint32(ad) {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if az < 0 {
		goto a
	}
	if 110000-ad < az {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if 110000 < uint32(d) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if i < 0 {
		goto a
	}
	if 110000-d < i {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 110000 < uint32(aA) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if o < 5 {
		goto a
	}
	if 110000-aA < o {
		goto a
	}
	dM = ay - i
	dN = ad - d
	iO = base.B2i32(ad == d)
	if ad == d {
		B = l
		goto O
	}
	if ay == i {
		B = l
		goto O
	}
	cX = base.F64_floor(base.F64_add(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(dN), base.F64_convert_i32_s(dM)), float64(0.125)), float64(0.5)))
	if base.F64_gt(cX, float64(2.147483647e+09)) != 0 {
		goto a
	}
	if base.F64_lt(cX, float64(-2.147483648e+09)) != 0 {
		goto a
	}
	B = base.I32_trunc_sat_f64_s(cX)
O:
	dO = A - d
	dP = az - i
	iP = base.B2i32(A == d)
	if A == d {
		L = B
		goto w
	}
	if az == i {
		L = B
		goto w
	}
	cY = base.F64_floor(base.F64_add(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(dO), base.F64_convert_i32_s(dP)), float64(0.125)), float64(0.5)))
	if base.F64_gt(cY, float64(2.147483647e+09)) != 0 {
		goto a
	}
	if base.F64_lt(cY, float64(-2.147483648e+09)) != 0 {
		goto a
	}
	aB = base.I32_trunc_sat_f64_s(cY)
	if 0 < aB {
		goto bm
	}
	if 0 <= aB {
		L = B
		goto w
	}
	if aB+2147483647 < B {
		goto a
	}
bn:
	L = B - aB
w:
	dQ = o - i
	dR = 0
	if ad == d {
		C = dR
		goto P
	}
	if i == o {
		C = dR
		goto P
	}
	cZ = base.F64_floor(base.F64_add(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(dN), base.F64_convert_i32_s(dQ)), float64(0.125)), float64(0.5)))
	if base.F64_gt(cZ, float64(2.147483647e+09)) != 0 {
		goto a
	}
	if base.F64_lt(cZ, float64(-2.147483648e+09)) != 0 {
		goto a
	}
	C = base.I32_trunc_sat_f64_s(cZ)
P:
	dS = aA - d
	if az == i {
		aD = C
		goto x
	}
	if d == aA {
		aD = C
		goto x
	}
	c0 = base.F64_floor(base.F64_add(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(dP), base.F64_convert_i32_s(dS)), float64(0.125)), float64(0.5)))
	if base.F64_gt(c0, float64(2.147483647e+09)) != 0 {
		goto a
	}
	if base.F64_lt(c0, float64(-2.147483648e+09)) != 0 {
		goto a
	}
	aC = base.I32_trunc_sat_f64_s(c0)
	if 0 < aC {
		goto bo
	}
	if 0 <= aC {
		aD = C
		goto x
	}
	if aC+2147483647 < C {
		goto Q
	}
bp:
	aD = C - aC
x:
	if aD == 0 {
		goto a
	}
	dT = aD
	dU = 1
bq:
	if L != 0 {
		goto br
	}
	bK = 0
bs:
	if dU&base.B2i32(o < bK) == 0 {
		goto a
	}
	dV = 0
	if ay == i {
		D = dV
		goto R
	}
	if d == aA {
		D = dV
		goto R
	}
	c2 = base.F64_floor(base.F64_add(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(dM), base.F64_convert_i32_s(dS)), float64(0.125)), float64(0.5)))
	if base.F64_gt(c2, float64(2.147483647e+09)) != 0 {
		goto a
	}
	if base.F64_lt(c2, float64(-2.147483648e+09)) != 0 {
		goto a
	}
	D = base.I32_trunc_sat_f64_s(c2)
R:
	if A == d {
		aF = D
		goto y
	}
	if i == o {
		aF = D
		goto y
	}
	c3 = base.F64_floor(base.F64_add(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(dO), base.F64_convert_i32_s(dQ)), float64(0.125)), float64(0.5)))
	if base.F64_gt(c3, float64(2.147483647e+09)) != 0 {
		goto a
	}
	if base.F64_lt(c3, float64(-2.147483648e+09)) != 0 {
		goto a
	}
	aE = base.I32_trunc_sat_f64_s(c3)
	if 0 < aE {
		goto bt
	}
	if 0 <= aE {
		aF = D
		goto y
	}
	if aE+2147483647 < D {
		goto S
	}
bu:
	aF = D - aE
y:
	if aF != 0 {
		dW = aF
		dX = 1
		goto T
	}
a:
	el = 1
bv:
	if el != 0 {
		goto N
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if bb < 0 {
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ac)+40))
	bd = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	be = bc + (bd + bb)
	if be <= 0 {
		goto c
	}
	if bb != 0 {
		goto bw
	}
	p = l
bx:
	if bd < 0 {
		goto c
	}
	if 32768 < uint32(p) {
		goto c
	}
	if bd != 0 {
		goto by
	}
	q = 0
bz:
	if bc < 0 {
		goto c
	}
	if 32768 < uint32(q) {
		goto c
	}
	if bc == 0 {
		goto bA
	}
	dj = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(bc), float64(32768)), base.F64_convert_i32_u(be)), float64(0.5)))
	if base.F64_le(dj, float64(2.147483647e+09)) == 0 {
		goto c
	}
	if base.F64_ge(dj, float64(-2.147483648e+09)) == 0 {
		goto c
	}
	em = base.I32_trunc_sat_f64_s(dj)
	if 32768 < uint32(em) {
		goto c
	}
	F = em
bB:
	aH = q + p + F
	if 32769 < uint32(aH) {
		goto c
	}
	if base.B2i32(aH != 32769)&base.B2i32(32767 < uint32(aH)) != 0 {
		aI = q
		bg = F
		aJ = p
		goto z
	}
	if aH == 32769 {
		goto bC
	}
	bf = base.B2i32(uint32(aH) < 32768)
bD:
	if uint32(q) < uint32(p) {
		goto U
	}
	if uint32(q) < uint32(F) {
		goto U
	}
	aI = q + bf
	bg = F
	aJ = p
z:
	if aI+aJ+bg != 32768 {
		goto bE
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+734)) = uint16(aJ)
	en = aI
bF:
	*(*uint16)(unsafe.Add(a, uint32(l0)+736)) = uint16(en)
c:
	m.G0 = ac + 48
	i0 = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	v = i0
	goto aH
bE:
	Fn22232(m, l0, 8505427)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	iY = 6968
	*(*uint16)(unsafe.Add(a, uint32(l0)+734)) = uint16(iY)
	en = 23434
	goto bF
bm:
	if B < aB-2147483647 {
		goto a
	}
	goto bn
Q:
	dT = 50000
	dU = 0
	goto bq
bo:
	if aC-2147483647 <= C {
		goto bp
	}
	goto Q
br:
	c1 = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(o), base.F64_convert_i32_s(L)), base.F64_convert_i32_s(dT)), float64(0.5)))
	if base.F64_le(c1, float64(2.147483647e+09)) == 0 {
		goto a
	}
	if base.F64_ge(c1, float64(-2.147483648e+09)) == 0 {
		goto a
	}
	bK = base.I32_trunc_sat_f64_s(c1)
	goto bs
T:
	if L != 0 {
		goto bG
	}
	bL = 0
bH:
	if dX&base.B2i32(o < bL) == 0 {
		goto a
	}
	dY = 0
	c5 = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), base.F64_convert_i32_u(o)), float64(0.5)))
	if base.F64_ge(c5, float64(-2.147483648e+09)) != 0 {
		goto bI
	}
	dZ = dY
bJ:
	if base.F64_le(c5, float64(2.147483647e+09)) != 0 {
		goto bK
	}
	E = 0
bL:
	bE = base.F64_convert_i32_u(bK)
	c6 = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), bE), float64(0.5)))
	if base.F64_ge(c6, float64(-2.147483648e+09)) != 0 {
		goto bM
	}
	d0 = 0
bN:
	if base.F64_le(c6, float64(2.147483647e+09)) != 0 {
		goto bO
	}
	u = 0
bP:
	if 0 < u {
		goto bQ
	}
	if 0 <= u {
		ae = E
		bM = dY
		goto V
	}
	iR = base.B2i32(u+2147483647 < E)
	if u+2147483647 < E {
		goto bR
	}
	d2 = E - u
bS:
	ae = d2
	bM = iR
V:
	bF = base.F64_convert_i32_u(bL)
	c7 = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), bF), float64(0.5)))
	if base.F64_ge(c7, float64(-2.147483648e+09)) != 0 {
		goto bT
	}
	d3 = 0
bU:
	if base.F64_le(c7, float64(2.147483647e+09)) != 0 {
		goto bV
	}
	af = 0
bW:
	if 0 < af {
		goto bX
	}
	if 0 <= af {
		aG = ae
		goto W
	}
	if ae <= af+2147483647 {
		goto X
	}
	goto a
S:
	dW = 50000
	dX = 0
	goto T
bt:
	if aE-2147483647 <= D {
		goto bu
	}
	goto S
bG:
	c4 = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(o), base.F64_convert_i32_s(L)), base.F64_convert_i32_s(dW)), float64(0.5)))
	if base.F64_le(c4, float64(2.147483647e+09)) == 0 {
		goto a
	}
	if base.F64_ge(c4, float64(-2.147483648e+09)) == 0 {
		goto a
	}
	bL = base.I32_trunc_sat_f64_s(c4)
	goto bH
bI:
	dZ = base.I32_trunc_sat_f64_s(c5)
	goto bJ
bK:
	E = dZ
	goto bL
bM:
	d0 = base.I32_trunc_sat_f64_s(c6)
	goto bN
bO:
	u = d0
	goto bP
bQ:
	iQ = base.B2i32(E < u-2147483647)
	if E < u-2147483647 {
		goto bY
	}
	d1 = E - u
bZ:
	ae = d1
	bM = iQ
	goto V
bY:
	d1 = 50000
	goto bZ
bR:
	d2 = 50000
	goto bS
W:
	if bM|base.B2i32(aG <= 0) != 0 {
		goto a
	}
	if A != 0 {
		goto b0
	}
	d4 = 0
b1:
	*(*int32)(unsafe.Add(a, uint32(t))) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d5 != 0 {
		goto b2
	}
	d6 = 0
b3:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = d6
	iS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iT = *(*int32)(unsafe.Add(a, uint32(b)))
	d7 = iS + iT
	if d7 != 100000 {
		goto b4
	}
	d8 = 0
b5:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d9 != 0 {
		goto b6
	}
	ea = 0
b7:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if eb != 0 {
		goto b8
	}
	ec = 0
b9:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = ec
	iU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	iV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ed = iU + iV
	if ed != 100000 {
		goto ca
	}
	ee = 0
cb:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ef != 0 {
		goto cc
	}
	eg = 0
cd:
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if eh != 0 {
		goto ce
	}
	ei = 0
cf:
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = ei
	iW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	iX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ej = iW + iX
	if ej != 100000 {
		goto cg
	}
	ek = 0
ch:
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = ek
	el = 0
	goto bv
X:
	aG = ae - af
	goto W
bT:
	d3 = base.I32_trunc_sat_f64_s(c7)
	goto bU
bV:
	af = d3
	goto bW
bX:
	if ae < af-2147483647 {
		goto a
	}
	goto X
b0:
	c8 = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(A), float64(100000)), bE), float64(0.5)))
	if base.F64_le(c8, float64(2.147483647e+09)) == 0 {
		goto a
	}
	if base.F64_ge(c8, float64(-2.147483648e+09)) == 0 {
		goto a
	}
	d4 = base.I32_trunc_sat_f64_s(c8)
	goto b1
b2:
	c9 = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_s(d5), float64(100000)), bE), float64(0.5)))
	if base.F64_le(c9, float64(2.147483647e+09)) == 0 {
		goto a
	}
	if base.F64_ge(c9, float64(-2.147483648e+09)) == 0 {
		goto a
	}
	d6 = base.I32_trunc_sat_f64_s(c9)
	goto b3
b4:
	da = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_s(100000-d7), float64(100000)), bE), float64(0.5)))
	if base.F64_le(da, float64(2.147483647e+09)) == 0 {
		goto a
	}
	if base.F64_ge(da, float64(-2.147483648e+09)) == 0 {
		goto a
	}
	d8 = base.I32_trunc_sat_f64_s(da)
	goto b5
b6:
	db = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_s(d9), float64(100000)), bF), float64(0.5)))
	if base.F64_le(db, float64(2.147483647e+09)) == 0 {
		goto a
	}
	if base.F64_ge(db, float64(-2.147483648e+09)) == 0 {
		goto a
	}
	ea = base.I32_trunc_sat_f64_s(db)
	goto b7
b8:
	dc = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_s(eb), float64(100000)), bF), float64(0.5)))
	if base.F64_le(dc, float64(2.147483647e+09)) == 0 {
		goto a
	}
	if base.F64_ge(dc, float64(-2.147483648e+09)) == 0 {
		goto a
	}
	ec = base.I32_trunc_sat_f64_s(dc)
	goto b9
ca:
	dd = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_s(100000-ed), float64(100000)), bF), float64(0.5)))
	if base.F64_le(dd, float64(2.147483647e+09)) == 0 {
		goto a
	}
	if base.F64_ge(dd, float64(-2.147483648e+09)) == 0 {
		goto a
	}
	ee = base.I32_trunc_sat_f64_s(dd)
	goto cb
cc:
	de = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(aG), base.F64_convert_i32_s(ef)), float64(100000)), float64(0.5)))
	if base.F64_gt(de, float64(2.147483647e+09)) != 0 {
		goto a
	}
	if base.F64_lt(de, float64(-2.147483648e+09)) != 0 {
		goto a
	}
	eg = base.I32_trunc_sat_f64_s(de)
	goto cd
ce:
	df = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(aG), base.F64_convert_i32_s(eh)), float64(100000)), float64(0.5)))
	if base.F64_gt(df, float64(2.147483647e+09)) != 0 {
		goto a
	}
	if base.F64_lt(df, float64(-2.147483648e+09)) != 0 {
		goto a
	}
	ei = base.I32_trunc_sat_f64_s(df)
	goto cf
cg:
	dg = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(aG), base.F64_convert_i32_s(100000-ej)), float64(100000)), float64(0.5)))
	if base.F64_gt(dg, float64(2.147483647e+09)) != 0 {
		goto a
	}
	if base.F64_lt(dg, float64(-2.147483648e+09)) != 0 {
		goto a
	}
	ek = base.I32_trunc_sat_f64_s(dg)
	goto ch
bw:
	dh = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(bb), float64(32768)), base.F64_convert_i32_u(be)), float64(0.5)))
	if base.F64_le(dh, float64(2.147483647e+09)) == 0 {
		goto c
	}
	if base.F64_ge(dh, float64(-2.147483648e+09)) == 0 {
		goto c
	}
	p = base.I32_trunc_sat_f64_s(dh)
	goto bx
by:
	di = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(bd), float64(32768)), base.F64_convert_i32_u(be)), float64(0.5)))
	if base.F64_le(di, float64(2.147483647e+09)) == 0 {
		goto c
	}
	if base.F64_ge(di, float64(-2.147483648e+09)) == 0 {
		goto c
	}
	q = base.I32_trunc_sat_f64_s(di)
	goto bz
bA:
	F = 0
	goto bB
bC:
	bf = -1
	goto bD
U:
	if uint32(p) < uint32(q) {
		goto ci
	}
	if !(uint32(p) < uint32(F)) {
		aI = q
		bg = F
		aJ = bf + p
		goto z
	}
ci:
	aI = q
	bg = F + bf
	aJ = p
	goto z
b:
	return
aI:
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if i1&2 != 0 {
		goto f
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = i2 | 2048
	goto f
A:
	eD = 4352
	if P&eD != eD {
		r = P
		goto i
	}
	jb = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+460)))
	bS = jb + jc*3
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+462)) = uint16(jd)
	je = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+1)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+464)) = uint16(je)
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+2)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+466)) = uint16(jf)
	if P&34078720 != 524288 {
		r = P
		goto i
	}
	if ag == 0 {
		r = P
		goto i
	}
	eE = ag & 3
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	eG = 0
	if 4 <= uint32(ag) {
		goto cj
	}
	eK = eG
ck:
	eL = eE
	bi = eK + eF
cl:
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	jp = jo ^ -1
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(jp)
	eM = 1
	eN = eL - eM
	if eN != 0 {
		eL = eN
		bi = bi + eM
		goto cl
	}
cm:
	jq = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	r = jq
	goto i
Y:
	eC = eB & -8388993
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = eC
	P = eC
	goto A
cn:
	ja = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = ja & -8193
	eB = v
	goto Y
aJ:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+432)))
	if ag == 0 {
		goto cn
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	ep = ag
	bP = i6
	eq = l
co:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if er != 255 {
		goto cp
	}
	bQ = eq
cq:
	es = 1
	et = ep - es
	if et != 0 {
		ep = et
		bP = bP + es
		eq = bQ
		goto co
	}
	bR = v & -8388609
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = bR
	i7 = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = i7 & -8193
	if bQ != 0 {
		P = bR
		goto A
	}
	eB = bR
	goto Y
cp:
	if er != 0 {
		P = v
		goto A
	}
	bQ = 1
	goto cq
aK:
	aK = v
	goto G
aN:
	eA = 17
	N = aM * eA
	O = aL * eA
	goto h
aM:
	ez = 85
	N = aM * ez
	O = aL * ez
	goto h
aL:
	ey = 255
	N = aM * ey
	O = aL * ey
	goto h
cj:
	bT = eG
cr:
	aN = bT + eF
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	bh = -1
	jh = jg ^ bh
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(jh)
	eH = aN + 1
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(eH))))
	jj = ji ^ bh
	*(*uint8)(unsafe.Add(a, uint32(eH))) = uint8(jj)
	eI = aN + 2
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	jl = jk ^ bh
	*(*uint8)(unsafe.Add(a, uint32(eI))) = uint8(jl)
	eJ = aN + 3
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	jn = jm ^ bh
	*(*uint8)(unsafe.Add(a, uint32(eJ))) = uint8(jn)
	bU = bT + 4
	if ag&65532 != bU {
		bT = bU
		goto cr
	}
	if eE == 0 {
		goto cm
	}
	eK = bU
	goto ck
d:
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	j4 = *(*int32)(unsafe.Add(a, uint32(l0)+544))
	if j4 == 0 {
		goto cs
	}
ct:
	Fn22234(m, l0, 8473075)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto b
	}
	Fn22230(m, l0)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto b
	}
cu:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	ia = base.F64_convert_i32_s(b0)
	dk = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), ia), float64(0.5)))
	if base.F64_ge(dk, float64(-2.147483648e+09)) != 0 {
		goto cv
	}
	e3 = 0
cw:
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if e4 <= 0 {
		goto cx
	}
	ib = base.F64_convert_i32_u(e4)
	dl = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), ib), float64(0.5)))
	if base.F64_ge(dl, float64(-2.147483648e+09)) != 0 {
		goto cy
	}
	e5 = 0
cz:
	if base.F64_le(dl, float64(2.147483647e+09)) != 0 {
		goto cA
	}
	b1 = 0
cB:
	if b0 == 0 {
		goto B
	}
	dm = base.F64_floor(base.F64_add(base.F64_div(base.F64_div(float64(1e+15), ib), ia), float64(0.5)))
	if base.F64_le(dm, float64(2.147483647e+09)) == 0 {
		goto B
	}
	if base.F64_ge(dm, float64(-2.147483648e+09)) == 0 {
		goto B
	}
	aP = b1
	ai = base.I32_trunc_sat_f64_s(dm)
Z:
	if base.F64_le(dk, float64(2.147483647e+09)) != 0 {
		goto cC
	}
	bo = 0
cD:
	if j3 <= 8 {
		goto cE
	}
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if ku&2 != 0 {
		goto cF
	}
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+571)))
	b6 = kv
cG:
	if uint32((b6-1)&255) < 15 {
		goto cH
	}
	b7 = 0
cI:
	fB = b7 & 255
	if uint32(fB) <= 5 {
		goto cJ
	}
	fC = fB
cK:
	kw = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	fD = kw & 67109888
	if fD != 0 {
		goto cL
	}
	fE = b7
cM:
	fF = fE & 255
	if 8 <= uint32(fF) {
		goto cN
	}
	x = fF
cO:
	*(*int32)(unsafe.Add(a, uint32(l0)+524)) = x
	if fD != 0 {
		goto cP
	}
	Fn22231(m, l0, l0+548, x, ai)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto b
	}
C:
	kM = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if kM&6291584 == 0 {
		goto j
	}
	Fn22231(m, l0, l0+564, x, bo)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto b
	}
	Fn22231(m, l0, l0+560, x, aP)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto b
	}
j:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if W&128 != 0 {
		goto cQ
	}
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if l4 != 3 {
		J = W
		goto e
	}
	if W&6291456 != 0 {
		goto cR
	}
	gT = 0
cS:
	if gT != 0 {
		J = W
		goto e
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+424)))
	if a7 == 0 {
		goto aa
	}
	gU = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+544))
	if a7 != 1 {
		goto cT
	}
	g2 = l
cU:
	ar = gU + g2*3
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(z+mh))))
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(mi)
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+1)))
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(z+mj))))
	*(*uint8)(unsafe.Add(a, uint32(ar)+1)) = uint8(mk)
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+2)))
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(z+ml))))
	*(*uint8)(unsafe.Add(a, uint32(ar)+2)) = uint8(mm)
aa:
	cM = W & -8321
	goto aU
aO:
	jK = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	if uint32(jK-105001) < 4294957295 {
		goto d
	}
	jL = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if uint32(jL-105001) < 4294957295 {
		goto d
	}
	jM = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	eO = jM
	goto aP
aQ:
	jR = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if uint32(jR-105001) < 4294957295 {
		goto d
	}
	jS = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	aO = jS
	goto aR
aS:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+466)))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+464)))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	jU = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	bV = 0
	w = jU
cV:
	jV = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	bW = jV + bV
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if bn == 255 {
		goto ab
	}
	if bn == 0 {
		goto cW
	}
	bX = 255
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	bY = 128
	eU = eT*(bn^bX) + jW*bn + bY
	bZ = 65280
	ah = 8
	jX = int32(uint32(int32(uint32(eU&bZ)>>(uint(ah)%32))+eU) >> (uint(ah) % 32))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(jX)
	eV = w + 1
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(eV))))
	eX = eS*(eW^bX) + eW*jY + bY
	jZ = int32(uint32(int32(uint32(eX&bZ)>>(uint(ah)%32))+eX) >> (uint(ah) % 32))
	*(*uint8)(unsafe.Add(a, uint32(eV))) = uint8(jZ)
	eY = w + 2
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(eY))))
	e0 = eR*(eZ^bX) + eZ*j0 + bY
	j1 = int32(uint32(int32(uint32(e0&bZ)>>(uint(ah)%32))+e0) >> (uint(ah) % 32))
	*(*uint8)(unsafe.Add(a, uint32(eY))) = uint8(j1)
ab:
	e1 = bV + 1
	if eQ != e1 {
		bV = e1
		w = w + 3
		goto cV
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	e2 = j2
	goto aT
cW:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(eT)
	*(*uint8)(unsafe.Add(a, uint32(w+2))) = uint8(eR)
	*(*uint8)(unsafe.Add(a, uint32(w+1))) = uint8(eS)
	goto ab
cs:
	j5 = *(*int32)(unsafe.Add(a, uint32(l0)+548))
	if j5 == 0 {
		goto cu
	}
	goto ct
cv:
	e3 = base.I32_trunc_sat_f64_s(dk)
	goto cw
cx:
	aP = b0
	ai = 100000
	goto Z
cy:
	e5 = base.I32_trunc_sat_f64_s(dl)
	goto cz
cA:
	b1 = e5
	goto cB
B:
	aP = b1
	ai = 0
	goto Z
cC:
	bo = e3
	goto cD
cE:
	b2 = Fn22249(m, l0, 256)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+544)) = b2
	if uint32(ai-95000) <= 10000 {
		goto cX
	}
	aQ = 0
	dn = float64(0)
cY:
	if uint32(aQ-1) <= 253 {
		goto cZ
	}
	fd = aQ
c0:
	*(*uint8)(unsafe.Add(a, uint32(aQ+b2))) = uint8(fd)
	fe = aQ + 1
	if fe != 256 {
		aQ = fe
		dn = base.F64_add(dn, float64(1))
		goto cY
	}
c1:
	kf = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if kf&6291584 == 0 {
		goto j
	}
	b3 = Fn22249(m, l0, 256)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+556)) = b3
	if uint32(bo-95000) <= 10000 {
		goto c2
	}
	aR = 0
	do = float64(0)
c3:
	if uint32(aR-1) <= 253 {
		goto c4
	}
	fm = aR
c5:
	*(*uint8)(unsafe.Add(a, uint32(aR+b3))) = uint8(fm)
	fn = aR + 1
	if fn != 256 {
		aR = fn
		do = base.F64_add(do, float64(1))
		goto c3
	}
c6:
	b4 = Fn22249(m, l0, 256)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+552)) = b4
	if uint32(aP-95000) <= 10000 {
		goto c7
	}
	aS = 0
	dp = float64(0)
c8:
	if uint32(aS-1) <= 253 {
		goto c9
	}
	fv = aS
da:
	*(*uint8)(unsafe.Add(a, uint32(aS+b4))) = uint8(fv)
	fw = aS + 1
	if fw != 256 {
		aS = fw
		dp = base.F64_add(dp, float64(1))
		goto c8
	}
	goto j
cX:
	aj = 7
db:
	G = aj + b2
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aj)
	e6 = 1
	e7 = 7
	Q = aj - e7
	e8 = 6
	j9 = Q + e8
	*(*uint8)(unsafe.Add(a, uint32(G-e6))) = uint8(j9)
	e9 = 2
	fa = 5
	ka = Q + fa
	*(*uint8)(unsafe.Add(a, uint32(G-e9))) = uint8(ka)
	fb = 3
	fc = 4
	kb = Q + fc
	*(*uint8)(unsafe.Add(a, uint32(G-fb))) = uint8(kb)
	kc = Q + fb
	*(*uint8)(unsafe.Add(a, uint32(G-fc))) = uint8(kc)
	kd = Q + e9
	*(*uint8)(unsafe.Add(a, uint32(G-fa))) = uint8(kd)
	ke = Q + e6
	*(*uint8)(unsafe.Add(a, uint32(G-e8))) = uint8(ke)
	*(*uint8)(unsafe.Add(a, uint32(G-e7))) = uint8(Q)
	if aj != 255 {
		aj = aj + 8
		goto db
	}
	goto c1
cZ:
	ic = float64(255)
	nt = Fn27915(m, base.F64_div(dn, ic), base.F64_mul(base.F64_convert_i32_s(ai), float64(1e-05)))
	a = m.M
	fd = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nt, ic), float64(0.5))))
	goto c0
c2:
	ak = 7
dc:
	H = ak + b3
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(ak)
	ff = 1
	fg = 7
	R = ak - fg
	fh = 6
	kh = R + fh
	*(*uint8)(unsafe.Add(a, uint32(H-ff))) = uint8(kh)
	fi = 2
	fj = 5
	ki = R + fj
	*(*uint8)(unsafe.Add(a, uint32(H-fi))) = uint8(ki)
	fk = 3
	fl = 4
	kj = R + fl
	*(*uint8)(unsafe.Add(a, uint32(H-fk))) = uint8(kj)
	kk = R + fk
	*(*uint8)(unsafe.Add(a, uint32(H-fl))) = uint8(kk)
	kl = R + fi
	*(*uint8)(unsafe.Add(a, uint32(H-fj))) = uint8(kl)
	km = R + ff
	*(*uint8)(unsafe.Add(a, uint32(H-fh))) = uint8(km)
	*(*uint8)(unsafe.Add(a, uint32(H-fg))) = uint8(R)
	if ak != 255 {
		ak = ak + 8
		goto dc
	}
	goto c6
c4:
	id = float64(255)
	nu = Fn27915(m, base.F64_div(do, id), base.F64_mul(base.F64_convert_i32_s(bo), float64(1e-05)))
	a = m.M
	fm = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nu, id), float64(0.5))))
	goto c5
c7:
	al = 7
dd:
	I = al + b4
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(al)
	fo = 1
	fp = 7
	S = al - fp
	fq = 6
	ko = S + fq
	*(*uint8)(unsafe.Add(a, uint32(I-fo))) = uint8(ko)
	fr = 2
	fs = 5
	kp = S + fs
	*(*uint8)(unsafe.Add(a, uint32(I-fr))) = uint8(kp)
	ft = 3
	fu = 4
	kq = S + fu
	*(*uint8)(unsafe.Add(a, uint32(I-ft))) = uint8(kq)
	kr = S + ft
	*(*uint8)(unsafe.Add(a, uint32(I-fu))) = uint8(kr)
	ks = S + fr
	*(*uint8)(unsafe.Add(a, uint32(I-fs))) = uint8(ks)
	kt = S + fo
	*(*uint8)(unsafe.Add(a, uint32(I-fq))) = uint8(kt)
	*(*uint8)(unsafe.Add(a, uint32(I-fp))) = uint8(S)
	if base.B2i32(al == 255) == 0 {
		al = al + 8
		goto dd
	}
	goto j
c9:
	ie = float64(255)
	nv = Fn27915(m, base.F64_div(dp, ie), base.F64_mul(base.F64_convert_i32_s(aP), float64(1e-05)))
	a = m.M
	fv = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nv, ie), float64(0.5))))
	goto da
cF:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+570)))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+569)))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+568)))
	if uint32(fz) < uint32(fy) {
		goto de
	}
	b5 = fz
df:
	if uint32(b5) < uint32(fx) {
		goto dg
	}
	fA = b5
dh:
	b6 = fA
	goto cG
de:
	b5 = fy
	goto df
dg:
	fA = fx
	goto dh
cH:
	b7 = 16 - b6
	goto cI
cJ:
	fC = 5
	goto cK
cL:
	fE = fC
	goto cM
cN:
	x = 8
	goto cO
cP:
	f = Fn22248(m, l0, int32(base.Ui32(int32(1024))>>(uint(x)%32)))
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+548)) = f
	j = 8 - x
	b8 = f
	b9 = 1
di:
	ky = Fn22249(m, l0, 512)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = ky
	if int32(uint32(b9)>>(uint(j)%32)) == 0 {
		b8 = b8 + 4
		b9 = b9 + 1
		goto di
	}
	dq = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), base.F64_convert_i32_s(ai)), float64(0.5)))
	if base.F64_ge(dq, float64(-2.147483648e+09)) != 0 {
		goto dj
	}
	ig = float64(0)
dk:
	if base.F64_le(dq, float64(2.147483647e+09)) != 0 {
		goto dl
	}
	ih = float64(0)
dm:
	s = int32(base.Ui32(int32(255)) >> (uint(x) % 32))
	aT = int32(base.Ui32(int32(65536)) >> (uint(x) % 32))
	am = 0
	ca = l
dn:
	an = ca * 257
	fG = 65535
	ii = float64(65535)
	nw = Fn27915(m, base.F64_div(base.F64_convert_i32_u(an&fG+128), ii), ih)
	a = m.M
	bp = base.I32_div_u_s((aT-1)*base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nw, ii), float64(0.5))))+32768, fG)
	if uint32(am) <= uint32(bp) {
		goto do
	}
	U = am
dp:
	fP = ca + 1
	if fP != 255 {
		am = U
		ca = fP
		goto dn
	}
	if uint32(aT) <= uint32(U) {
		goto C
	}
	fQ = (aT - U) & 3
	if fQ != 0 {
		goto dq
	}
	fU = U
dr:
	if 4294967292 < uint32(U-aT) {
		goto C
	}
	V = fU
ds:
	aW = 2
	kH = *(*int32)(unsafe.Add(a, uint32(f+s&V<<(uint(aW)%32))))
	aX = 1
	bs = 65535
	*(*uint16)(unsafe.Add(a, uint32(kH+int32(uint32(V)>>(uint(j)%32))<<(uint(aX)%32)))) = uint16(bs)
	fV = V + aX
	kI = *(*int32)(unsafe.Add(a, uint32(f+fV&s<<(uint(aW)%32))))
	*(*uint16)(unsafe.Add(a, uint32(kI+int32(uint32(fV)>>(uint(j)%32))<<(uint(aX)%32)))) = uint16(bs)
	fW = V + aW
	kJ = *(*int32)(unsafe.Add(a, uint32(f+fW&s<<(uint(aW)%32))))
	*(*uint16)(unsafe.Add(a, uint32(kJ+int32(uint32(fW)>>(uint(j)%32))<<(uint(aX)%32)))) = uint16(bs)
	fX = V + 3
	kK = *(*int32)(unsafe.Add(a, uint32(f+fX&s<<(uint(aW)%32))))
	*(*uint16)(unsafe.Add(a, uint32(kK+int32(uint32(fX)>>(uint(j)%32))<<(uint(aX)%32)))) = uint16(bs)
	fY = V + 4
	if fY != aT {
		V = fY
		goto ds
	}
	goto C
dj:
	ig = base.F64_mul(base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(dq)), float64(1e-05))
	goto dk
dl:
	ih = ig
	goto dm
do:
	fH = bp - am
	fI = (fH + 1) & 3
	if fI != 0 {
		goto dt
	}
	fM = am
du:
	if 3 <= uint32(fH) {
		goto dv
	}
dw:
	U = bp + 1
	goto dp
dt:
	bq = am
	fJ = fI
dx:
	kA = *(*int32)(unsafe.Add(a, uint32(f+bq&s<<2)))
	cb = 1
	*(*uint16)(unsafe.Add(a, uint32(kA+int32(uint32(bq)>>(uint(j)%32))<<(uint(cb)%32)))) = uint16(an)
	fK = bq + cb
	fL = fJ - cb
	if fL != 0 {
		bq = fK
		fJ = fL
		goto dx
	}
	fM = fK
	goto du
dv:
	T = fM
dy:
	aU = 2
	kB = *(*int32)(unsafe.Add(a, uint32(f+T&s<<(uint(aU)%32))))
	aV = 1
	*(*uint16)(unsafe.Add(a, uint32(kB+int32(uint32(T)>>(uint(j)%32))<<(uint(aV)%32)))) = uint16(an)
	fN = T + aV
	kC = *(*int32)(unsafe.Add(a, uint32(f+fN&s<<(uint(aU)%32))))
	*(*uint16)(unsafe.Add(a, uint32(kC+int32(uint32(fN)>>(uint(j)%32))<<(uint(aV)%32)))) = uint16(an)
	fO = T + aU
	kD = *(*int32)(unsafe.Add(a, uint32(f+fO&s<<(uint(aU)%32))))
	*(*uint16)(unsafe.Add(a, uint32(kD+int32(uint32(fO)>>(uint(j)%32))<<(uint(aV)%32)))) = uint16(an)
	cc = T + 3
	kE = *(*int32)(unsafe.Add(a, uint32(f+cc&s<<(uint(aU)%32))))
	*(*uint16)(unsafe.Add(a, uint32(kE+int32(uint32(cc)>>(uint(j)%32))<<(uint(aV)%32)))) = uint16(an)
	if cc != bp {
		T = T + 4
		goto dy
	}
	goto dw
dq:
	br = U
	fR = fQ
dz:
	kF = *(*int32)(unsafe.Add(a, uint32(f+s&br<<2)))
	cd = 1
	kG = 65535
	*(*uint16)(unsafe.Add(a, uint32(kF+int32(uint32(br)>>(uint(j)%32))<<(uint(cd)%32)))) = uint16(kG)
	fS = br + cd
	fT = fR - cd
	if fT != 0 {
		br = fS
		fR = fT
		goto dz
	}
	fU = fS
	goto dr
cQ:
	if W&6291456 != 0 {
		goto dA
	}
dB:
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if kQ == 3 {
		goto dC
	}
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+452)))
	switch lB - 1 {
	case 0:
		goto dD
	case 1:
		goto dE
	case 2:
		goto dF
	default:
	}
	Fn22232(m, l0, 8814890)
	a = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
dA:
	Fn22234(m, l0, 8414925)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto b
	}
	goto dB
dC:
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+424)))
	kR = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	ce = 100000
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+452)))
	switch kS - 1 {
	case 0:
		goto dG
	case 1:
		goto dH
	case 2:
		goto dI
	default:
		ao = ce
		ap = ce
	}
ac:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+462)))
	if uint32(ap-105001) < 4294957295 {
		goto dJ
	}
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+464)))
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+466)))
	cj = bt
	ck = k1
	cl = k2
dK:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+462)))
	if uint32(ao-105001) < 4294957295 {
		goto dL
	}
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+466)))
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+464)))
	co = k3
	cp = bu
	cq = k4
	cr = cj
	cs = ck
	ct = cl
ad:
	if fZ != 0 {
		goto dM
	}
dN:
	lz = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	gs = lz & -8321
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = gs
	lA = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = lA & -8193
	J = gs
	goto e
dI:
	k0 = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	dr = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), base.F64_convert_i32_s(k0)), float64(0.5)))
	if base.F64_ge(dr, float64(-2.147483648e+09)) != 0 {
		goto dO
	}
	f3 = 0
dP:
	if base.F64_le(dr, float64(2.147483647e+09)) != 0 {
		goto dQ
	}
	f4 = 0
dR:
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if f5 == 0 {
		goto k
	}
	if f6 == 0 {
		goto k
	}
	ds = base.F64_floor(base.F64_add(base.F64_div(base.F64_div(float64(1e+15), base.F64_convert_i32_s(f5)), base.F64_convert_i32_s(f6)), float64(0.5)))
	if base.F64_le(ds, float64(2.147483647e+09)) == 0 {
		goto k
	}
	if base.F64_ge(ds, float64(-2.147483648e+09)) == 0 {
		goto k
	}
	f7 = base.I32_trunc_sat_f64_s(ds)
dS:
	ao = f4
	ap = f7
	goto ac
dG:
	kZ = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	ao = kZ
	ap = ce
	goto ac
dH:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+466)))
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(cf+f0))))
	f1 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+464)))
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(cf+f1))))
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+462)))
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(cf+f2))))
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+544))
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(cg+f0))))
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(cg+f1))))
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(cg+f2))))
	co = kT
	cp = kV
	cq = kU
	cr = kY
	cs = kX
	ct = kW
	goto ad
dO:
	f3 = base.I32_trunc_sat_f64_s(dr)
	goto dP
dQ:
	f4 = f3
	goto dR
k:
	f7 = 0
	goto dS
dJ:
	if uint32(bt-1) <= 253 {
		goto dT
	}
	f8 = bt
dU:
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+464)))
	if uint32(ch-1) <= 253 {
		goto dV
	}
	f9 = ch
dW:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+466)))
	if uint32(ci-1) <= 253 {
		goto dX
	}
	ga = ci
dY:
	cj = f8 & 255
	ck = f9 & 255
	cl = ga & 255
	goto dK
dT:
	ij = float64(255)
	nx = Fn27915(m, base.F64_div(base.F64_convert_i32_u(bt), ij), base.F64_mul(base.F64_convert_i32_s(ap), float64(1e-05)))
	a = m.M
	f8 = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nx, ij), float64(0.5))))
	goto dU
dV:
	ik = float64(255)
	ny = Fn27915(m, base.F64_div(base.F64_convert_i32_u(ch), ik), base.F64_mul(base.F64_convert_i32_s(ap), float64(1e-05)))
	a = m.M
	f9 = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(ny, ik), float64(0.5))))
	goto dW
dX:
	il = float64(255)
	nz = Fn27915(m, base.F64_div(base.F64_convert_i32_u(ci), il), base.F64_mul(base.F64_convert_i32_s(ap), float64(1e-05)))
	a = m.M
	ga = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nz, il), float64(0.5))))
	goto dY
dL:
	if uint32(bu-1) <= 253 {
		goto dZ
	}
	gb = bu
d0:
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+464)))
	if uint32(cm-1) <= 253 {
		goto d1
	}
	gc = cm
d2:
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+466)))
	if uint32(cn-1) <= 253 {
		goto d3
	}
	gd = cn
d4:
	co = gd & 255
	cp = gb & 255
	cq = gc & 255
	cr = cj
	cs = ck
	ct = cl
	goto ad
dZ:
	im = float64(255)
	nA = Fn27915(m, base.F64_div(base.F64_convert_i32_u(bu), im), base.F64_mul(base.F64_convert_i32_s(ao), float64(1e-05)))
	a = m.M
	gb = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nA, im), float64(0.5))))
	goto d0
d1:
	in = float64(255)
	nB = Fn27915(m, base.F64_div(base.F64_convert_i32_u(cm), in), base.F64_mul(base.F64_convert_i32_s(ao), float64(1e-05)))
	a = m.M
	gc = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nB, in), float64(0.5))))
	goto d2
d3:
	io = float64(255)
	nC = Fn27915(m, base.F64_div(base.F64_convert_i32_u(cn), io), base.F64_mul(base.F64_convert_i32_s(ao), float64(1e-05)))
	a = m.M
	gd = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nC, io), float64(0.5))))
	goto d4
dM:
	cu = 255
	bv = 0
	c = kR
d5:
	k5 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+432)))
	if uint32(k5) <= uint32(bv) {
		goto ae
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	aY = k6 + bv
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if bw == 255 {
		goto ae
	}
	if bw == 0 {
		goto d6
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+k7))))
	ge = k8 * bw
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+221)))
	if k9&32 != 0 {
		goto d7
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+552))
	y = 255
	cA = 128
	gh = (bw^y)*(cp&cu) + ge + cA
	aq = 8
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(cz+int32(uint32(int32(uint32(gh)>>(uint(aq)%32))&y+gh)>>(uint(aq)%32))&y))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(lm)
	gi = c + 1
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+ln))))
	gk = (gj^y)*(cq&cu) + gj*lo + cA
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(cz+int32(uint32(int32(uint32(gk)>>(uint(aq)%32))&y+gk)>>(uint(aq)%32))&y))))
	*(*uint8)(unsafe.Add(a, uint32(gi))) = uint8(lp)
	gl = c + 2
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(gl))))
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+lq))))
	gn = (gm^y)*(co&cu) + gm*lr + cA
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(cz+int32(uint32(int32(uint32(gn)>>(uint(aq)%32))&y+gn)>>(uint(aq)%32))&y))))
	*(*uint8)(unsafe.Add(a, uint32(gl))) = uint8(ls)
D:
	gr = bv + 1
	if fZ != gr {
		bv = gr
		c = c + 3
		goto d5
	}
	goto dN
ae:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+544))
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(cB+lt))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(lu)
	gp = c + 1
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(gp))))
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(cB+lv))))
	*(*uint8)(unsafe.Add(a, uint32(gp))) = uint8(lw)
	gq = c + 2
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(gq))))
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(cB+lx))))
	*(*uint8)(unsafe.Add(a, uint32(gq))) = uint8(ly)
	goto D
d6:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cr)
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(ct)
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(cs)
	goto D
d7:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+552))
	cw = 128
	cx = 65535
	cy = 255
	la = base.I32_div_u_s((ge+cw)&cx, cy)
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(cv+la))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(lb)
	gf = c + 1
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(gf))))
	le = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+ld))))
	lf = base.I32_div_u_s((lc*le+cw)&cx, cy)
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(cv+lf))))
	*(*uint8)(unsafe.Add(a, uint32(gf))) = uint8(lg)
	gg = c + 2
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	li = int32(*(*uint8)(unsafe.Add(a, uint32(gg))))
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+li))))
	lk = base.I32_div_u_s((lh*lj+cw)&cx, cy)
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(cv+lk))))
	*(*uint8)(unsafe.Add(a, uint32(gg))) = uint8(ll)
	goto D
E:
	lG = base.B2i32(uint32(e-105001) < 4294957295)
	lH = base.B2i32(uint32(g-105001) < 4294957295)
	if uint32(e-105001) < 4294957295 {
		goto d8
	}
d9:
	if uint32(g-105001) < 4294957295 {
		goto ea
	}
eb:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+462)))
	lM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+464)))
	if k != lM {
		goto af
	}
	lN = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+466)))
	if k != lN {
		goto af
	}
	lO = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+468)))
	if k == lO {
		goto ec
	}
af:
	if uint32(e-105001) < 4294957295 {
		goto ed
	}
ee:
	if lH == 0 {
		goto ag
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+462)))
	gN = a4 - 1
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if lV == 8 {
		goto ef
	}
	if 65533 < uint32(gN) {
		cH = a4
		goto ah
	}
	iA = float64(65535)
	nO = Fn27915(m, base.F64_div(base.F64_convert_i32_u(a4), iA), base.F64_mul(base.F64_convert_i32_s(g), float64(1e-05)))
	a = m.M
	cH = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nO, iA), float64(0.5))))
ah:
	lW = cH & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+462)) = uint16(lW)
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+464)))
	gP = a5 - 1
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if lX == 8 {
		goto eg
	}
	if 65533 < uint32(gP) {
		cI = a5
		goto ai
	}
	iC = float64(65535)
	nQ = Fn27915(m, base.F64_div(base.F64_convert_i32_u(a5), iC), base.F64_mul(base.F64_convert_i32_s(g), float64(1e-05)))
	a = m.M
	cI = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nQ, iC), float64(0.5))))
ai:
	lY = cI & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+464)) = uint16(lY)
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+466)))
	gR = a6 - 1
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if lZ == 8 {
		goto eh
	}
	if 65533 < uint32(gR) {
		cJ = a6
		goto aj
	}
	iE = float64(65535)
	nS = Fn27915(m, base.F64_div(base.F64_convert_i32_u(a6), iE), base.F64_mul(base.F64_convert_i32_s(g), float64(1e-05)))
	a = m.M
	cJ = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nS, iE), float64(0.5))))
aj:
	l1 = cJ & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+466)) = uint16(l1)
ag:
	l2 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+452)) = uint8(l2)
	l3 = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	J = l3
	goto e
dD:
	lF = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	e = lF
	g = 100000
	goto E
dF:
	lD = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	dv = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), base.F64_convert_i32_s(lD)), float64(0.5)))
	if base.F64_ge(dv, float64(-2.147483648e+09)) != 0 {
		goto ei
	}
	gy = 0
ej:
	if base.F64_le(dv, float64(2.147483647e+09)) != 0 {
		goto ek
	}
	gz = 0
el:
	gA = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	gB = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if gA == 0 {
		goto l
	}
	if gB == 0 {
		goto l
	}
	dw = base.F64_floor(base.F64_add(base.F64_div(base.F64_div(float64(1e+15), base.F64_convert_i32_s(gA)), base.F64_convert_i32_s(gB)), float64(0.5)))
	if base.F64_le(dw, float64(2.147483647e+09)) == 0 {
		goto l
	}
	if base.F64_ge(dw, float64(-2.147483648e+09)) == 0 {
		goto l
	}
	gC = base.I32_trunc_sat_f64_s(dw)
em:
	e = gz
	g = gC
	goto E
dE:
	lC = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	dt = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), base.F64_convert_i32_s(lC)), float64(0.5)))
	if base.F64_ge(dt, float64(-2.147483648e+09)) != 0 {
		goto en
	}
	gt = 0
eo:
	if base.F64_le(dt, float64(2.147483647e+09)) != 0 {
		goto ep
	}
	gu = 0
eq:
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if gv == 0 {
		goto m
	}
	if gw == 0 {
		goto m
	}
	du = base.F64_floor(base.F64_add(base.F64_div(base.F64_div(float64(1e+15), base.F64_convert_i32_s(gv)), base.F64_convert_i32_s(gw)), float64(0.5)))
	if base.F64_le(du, float64(2.147483647e+09)) == 0 {
		goto m
	}
	if base.F64_ge(du, float64(-2.147483648e+09)) == 0 {
		goto m
	}
	gx = base.I32_trunc_sat_f64_s(du)
er:
	e = gu
	g = gx
	goto E
en:
	gt = base.I32_trunc_sat_f64_s(dt)
	goto eo
ep:
	gu = gt
	goto eq
m:
	gx = 0
	goto er
ei:
	gy = base.I32_trunc_sat_f64_s(dv)
	goto ej
ek:
	gz = gy
	goto el
l:
	gC = 0
	goto em
d8:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+468)))
	gD = a0 - 1
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if lI == 8 {
		goto es
	}
	if 65533 < uint32(gD) {
		cC = a0
		goto ak
	}
	iq = float64(65535)
	nE = Fn27915(m, base.F64_div(base.F64_convert_i32_u(a0), iq), base.F64_mul(base.F64_convert_i32_s(e), float64(1e-05)))
	a = m.M
	cC = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nE, iq), float64(0.5))))
ak:
	lJ = cC & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+478)) = uint16(lJ)
	goto d9
es:
	if uint32(gD) <= 253 {
		goto et
	}
	gE = a0
eu:
	cC = gE & 255
	goto ak
et:
	ip = float64(255)
	nD = Fn27915(m, base.F64_div(base.F64_convert_i32_u(a0), ip), base.F64_mul(base.F64_convert_i32_s(e), float64(1e-05)))
	a = m.M
	gE = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nD, ip), float64(0.5))))
	goto eu
ea:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+468)))
	gF = a1 - 1
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if lK == 8 {
		goto ev
	}
	if 65533 < uint32(gF) {
		cD = a1
		goto al
	}
	is = float64(65535)
	nG = Fn27915(m, base.F64_div(base.F64_convert_i32_u(a1), is), base.F64_mul(base.F64_convert_i32_s(g), float64(1e-05)))
	a = m.M
	cD = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nG, is), float64(0.5))))
al:
	lL = cD & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+468)) = uint16(lL)
	goto eb
ev:
	if uint32(gF) <= 253 {
		goto ew
	}
	gG = a1
ex:
	cD = gG & 255
	goto al
ew:
	ir = float64(255)
	nF = Fn27915(m, base.F64_div(base.F64_convert_i32_u(a1), ir), base.F64_mul(base.F64_convert_i32_s(g), float64(1e-05)))
	a = m.M
	gG = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nF, ir), float64(0.5))))
	goto ex
ec:
	*(*uint16)(unsafe.Add(a, uint32(l0)+466)) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(l0)+464)) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(l0)+462)) = uint16(k)
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+478)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+476)) = uint16(cK)
	*(*uint16)(unsafe.Add(a, uint32(l0)+474)) = uint16(cK)
	*(*uint16)(unsafe.Add(a, uint32(l0)+472)) = uint16(cK)
	goto ag
ed:
	gH = k - 1
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if lP == 8 {
		goto ey
	}
	if 65533 < uint32(gH) {
		cE = k
		goto am
	}
	iu = float64(65535)
	nI = Fn27915(m, base.F64_div(base.F64_convert_i32_u(k), iu), base.F64_mul(base.F64_convert_i32_s(e), float64(1e-05)))
	a = m.M
	cE = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nI, iu), float64(0.5))))
am:
	lQ = cE & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+472)) = uint16(lQ)
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+464)))
	gJ = a2 - 1
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if lR == 8 {
		goto ez
	}
	if 65533 < uint32(gJ) {
		cF = a2
		goto an
	}
	iw = float64(65535)
	nK = Fn27915(m, base.F64_div(base.F64_convert_i32_u(a2), iw), base.F64_mul(base.F64_convert_i32_s(e), float64(1e-05)))
	a = m.M
	cF = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nK, iw), float64(0.5))))
an:
	lS = cF & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+474)) = uint16(lS)
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+466)))
	gL = a3 - 1
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if lT == 8 {
		goto eA
	}
	if 65533 < uint32(gL) {
		cG = a3
		goto ao
	}
	iy = float64(65535)
	nM = Fn27915(m, base.F64_div(base.F64_convert_i32_u(a3), iy), base.F64_mul(base.F64_convert_i32_s(e), float64(1e-05)))
	a = m.M
	cG = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nM, iy), float64(0.5))))
ao:
	lU = cG & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+476)) = uint16(lU)
	goto ee
ey:
	if uint32(gH) <= 253 {
		goto eB
	}
	gI = k
eC:
	cE = gI & 255
	goto am
eB:
	it = float64(255)
	nH = Fn27915(m, base.F64_div(base.F64_convert_i32_u(k), it), base.F64_mul(base.F64_convert_i32_s(e), float64(1e-05)))
	a = m.M
	gI = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nH, it), float64(0.5))))
	goto eC
ez:
	if uint32(gJ) <= 253 {
		goto eD
	}
	gK = a2
eE:
	cF = gK & 255
	goto an
eD:
	iv = float64(255)
	nJ = Fn27915(m, base.F64_div(base.F64_convert_i32_u(a2), iv), base.F64_mul(base.F64_convert_i32_s(e), float64(1e-05)))
	a = m.M
	gK = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nJ, iv), float64(0.5))))
	goto eE
eA:
	if uint32(gL) <= 253 {
		goto eF
	}
	gM = a3
eG:
	cG = gM & 255
	goto ao
eF:
	ix = float64(255)
	nL = Fn27915(m, base.F64_div(base.F64_convert_i32_u(a3), ix), base.F64_mul(base.F64_convert_i32_s(e), float64(1e-05)))
	a = m.M
	gM = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nL, ix), float64(0.5))))
	goto eG
ef:
	if uint32(gN) <= 253 {
		goto eH
	}
	gO = a4
eI:
	cH = gO & 255
	goto ah
eH:
	iz = float64(255)
	nN = Fn27915(m, base.F64_div(base.F64_convert_i32_u(a4), iz), base.F64_mul(base.F64_convert_i32_s(g), float64(1e-05)))
	a = m.M
	gO = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nN, iz), float64(0.5))))
	goto eI
eg:
	if uint32(gP) <= 253 {
		goto eJ
	}
	gQ = a5
eK:
	cI = gQ & 255
	goto ai
eJ:
	iB = float64(255)
	nP = Fn27915(m, base.F64_div(base.F64_convert_i32_u(a5), iB), base.F64_mul(base.F64_convert_i32_s(g), float64(1e-05)))
	a = m.M
	gQ = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nP, iB), float64(0.5))))
	goto eK
eh:
	if uint32(gR) <= 253 {
		goto eL
	}
	gS = a6
eM:
	cJ = gS & 255
	goto aj
eL:
	iD = float64(255)
	nR = Fn27915(m, base.F64_div(base.F64_convert_i32_u(a6), iD), base.F64_mul(base.F64_convert_i32_s(g), float64(1e-05)))
	a = m.M
	gS = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nR, iD), float64(0.5))))
	goto eM
cR:
	gT = W & 4096
	goto cS
cT:
	gV = 1
	cL = 0
eN:
	X = cL + gU
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(z+l5))))
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(l6)
	gW = X + 1
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(gW))))
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(z+l7))))
	*(*uint8)(unsafe.Add(a, uint32(gW))) = uint8(l8)
	gX = X + 2
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(gX))))
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(z+l9))))
	*(*uint8)(unsafe.Add(a, uint32(gX))) = uint8(ma)
	gY = X + 3
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(gY))))
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(z+mb))))
	*(*uint8)(unsafe.Add(a, uint32(gY))) = uint8(mc)
	gZ = X + 4
	md = int32(*(*uint8)(unsafe.Add(a, uint32(gZ))))
	me = int32(*(*uint8)(unsafe.Add(a, uint32(z+md))))
	*(*uint8)(unsafe.Add(a, uint32(gZ))) = uint8(me)
	g0 = X + 5
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(g0))))
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(z+mf))))
	*(*uint8)(unsafe.Add(a, uint32(g0))) = uint8(mg)
	g1 = cL + 6
	if int32(uint32(a7)>>(uint(gV)%32))*6 != g1 {
		cL = g1
		goto eN
	}
	if a7&gV == 0 {
		goto aa
	}
	g2 = a7 & 65534
	goto cU
aV:
	bx = g4 & 65535
	Y = g6
	g8 = g7
eO:
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	mp = int32(uint32(mo) >> (uint(bx) % 32))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(mp)
	g9 = Y + 3
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(g9))))
	mr = int32(uint32(mq) >> (uint(bx) % 32))
	*(*uint8)(unsafe.Add(a, uint32(g9))) = uint8(mr)
	ha = Y + 6
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(ha))))
	mt = int32(uint32(ms) >> (uint(bx) % 32))
	*(*uint8)(unsafe.Add(a, uint32(ha))) = uint8(mt)
	hb = Y + 9
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(hb))))
	mv = int32(uint32(mu) >> (uint(bx) % 32))
	*(*uint8)(unsafe.Add(a, uint32(hb))) = uint8(mv)
	cN = g8 + 4
	if h&65532 != cN {
		Y = Y + 12
		g8 = cN
		goto eO
	}
	if g5 == 0 {
		goto r
	}
	hc = cN
	goto aW
aY:
	bz = hg & 65535
	Z = hi + 10
	hk = hj
eP:
	my = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	mz = int32(uint32(my) >> (uint(bz) % 32))
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(mz)
	hl = Z - 9
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(hl))))
	mB = int32(uint32(mA) >> (uint(bz) % 32))
	*(*uint8)(unsafe.Add(a, uint32(hl))) = uint8(mB)
	hm = Z - 6
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(hm))))
	mD = int32(uint32(mC) >> (uint(bz) % 32))
	*(*uint8)(unsafe.Add(a, uint32(hm))) = uint8(mD)
	hn = Z - 3
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(hn))))
	mF = int32(uint32(mE) >> (uint(bz) % 32))
	*(*uint8)(unsafe.Add(a, uint32(hn))) = uint8(mF)
	cO = hk + 4
	if h&65532 != cO {
		Z = Z + 12
		hk = cO
		goto eP
	}
	if hh == 0 {
		goto s
	}
	ho = cO
	goto aZ
a1:
	bB = hs & 65535
	aa = hu + 11
	hw = hv
eQ:
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	mJ = int32(uint32(mI) >> (uint(bB) % 32))
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(mJ)
	hx = aa - 9
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(hx))))
	mL = int32(uint32(mK) >> (uint(bB) % 32))
	*(*uint8)(unsafe.Add(a, uint32(hx))) = uint8(mL)
	hy = aa - 6
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(hy))))
	mN = int32(uint32(mM) >> (uint(bB) % 32))
	*(*uint8)(unsafe.Add(a, uint32(hy))) = uint8(mN)
	hz = aa - 3
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(hz))))
	mP = int32(uint32(mO) >> (uint(bB) % 32))
	*(*uint8)(unsafe.Add(a, uint32(hz))) = uint8(mP)
	cP = hw + 4
	if h&65532 != cP {
		aa = aa + 12
		hw = cP
		goto eQ
	}
	if ht == 0 {
		goto g
	}
	hA = cP
	goto a2
a4:
	hD = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	hE = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if hE&2 != 0 {
		goto eR
	}
	hF = int32(uint32(hD+7) >> 3)
eS:
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+437)))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(hH)+uint32(_consts[70]))))
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(hH)+uint32(_consts[71]))))
	mU = base.I32_div_u_s(hG+hI+(mT^-1), hI)
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = mU
	as = hE
	hK = hG
	goto a5
eR:
	hF = hD
	goto eS
a6:
	hM = 8
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if uint32(mX) < uint32(hM) {
		goto eT
	}
	hN = hL
eU:
	cQ = hN
	goto a7
eT:
	hN = hM
	goto eU
a8:
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	switch mY {
	case 0:
		goto eV
	default:
		au = at
	case 2:
		goto eW
	case 3:
		goto eX
	}
n:
	if as&512 == 0 {
		ab = au
		goto t
	}
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	ab = au << (uint(base.B2i32(uint32(m3) < 16)) % 32)
	goto t
eW:
	m1 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+432)))
	if m1 == 0 {
		au = at
		goto n
	}
	m2 = base.I32_div_u_s(cQ&255<<2, int32(3))
	au = m2
	goto n
eV:
	hP = 8
	if uint32(at) <= uint32(hP) {
		goto eY
	}
	hQ = at
eZ:
	m0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+432)))
	au = hQ << (uint(base.B2i32(m0 != 0)) % 32)
	goto n
eX:
	mZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+432)))
	if mZ != 0 {
		goto e0
	}
	hO = 24
e1:
	au = hO
	goto n
e0:
	hO = 32
	goto e1
eY:
	hQ = hP
	goto eZ
ba:
	hT = 32
	if uint32(hT) < uint32(ab) {
		goto e2
	}
	hU = hT
e3:
	av = hU
	goto u
a9:
	if uint32(ab) < 9 {
		goto e4
	}
	hS = 32
e5:
	av = hS
	goto u
e4:
	hS = 16
	goto e5
e2:
	hU = 64
	goto e3
bb:
	if uint32(av) <= 8 {
		goto e6
	}
	if cR == 6 {
		goto e7
	}
	hX = 48
e8:
	aw = hX
	goto v
bc:
	hV = 32
	goto bd
e6:
	if cR == 6 {
		goto e9
	}
	hW = 24
fa:
	aw = hW
	goto v
e9:
	hW = 32
	goto fa
e7:
	hX = 64
	goto e8
be:
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+213)))
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+212)))
	hY = m6 * m7
	if uint32(aw) < uint32(hY) {
		goto fb
	}
	hZ = aw
fc:
	ax = hZ
	goto bf
fb:
	hZ = hY
	goto fc
bg:
	h1 = h0 * int32(uint32(ax)>>(uint(cT)%32))
	goto bh
bi:
	na = *(*int32)(unsafe.Add(a, uint32(l0)+764))
	Fn22247(m, l0, na)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto b
	}
	nc = *(*int32)(unsafe.Add(a, uint32(l0)+836))
	Fn22247(m, l0, nc)
	a = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto b
	}
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+436)))
	if ne != 0 {
		goto fd
	}
	nh = Fn22249(m, l0, a8)
	a = m.M
	ni = m.ExcPending
	if ni != 0 {
		goto b
	}
	h2 = nh
fe:
	*(*int32)(unsafe.Add(a, uint32(l0)+764)) = h2
	h3 = Fn22249(m, l0, a8)
	a = m.M
	nj = m.ExcPending
	if nj != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+836)) = h3
	*(*int32)(unsafe.Add(a, uint32(l0)+816)) = a8
	h4 = 32
	h5 = -16
	h6 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = (h3+h4)&h5 - h6
	nk = *(*int32)(unsafe.Add(a, uint32(l0)+764))
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = (nk+h4)&h5 - h6
	goto bj
fd:
	nf = Fn22248(m, l0, a8)
	a = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto b
	}
	h2 = nf
	goto fe
ff:
	nr = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	Fn22232(m, l0, nr)
	a = m.M
	ns = m.ExcPending
	if ns != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	h8 = h7 + 1
	if h8 != 0 {
		goto fg
	}
fh:
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)+820))
	if h9 != 0 {
		goto fi
	}
ap:
	nn = Fn22274(m, l0, 1229209940)
	a = m.M
	no = m.ExcPending
	if no != 0 {
		goto b
	}
	if nn != 0 {
		goto ff
	}
	np = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = np | 64
	return
fg:
	nl = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	base.MemoryFill(m, nl, int32(0), h8)
	goto fh
fi:
	*(*int64)(unsafe.Add(a, uint32(l0)+820)) = 0
	Fn22247(m, l0, h9)
	a = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto b
	}
	goto ap
	goto ap
}
func Fn22323(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g1, g2, qO, qP, bH, qQ, dj, bI, g3, dk, dl, b, qR, dm, g4, qS int32
	var qT, qU, qV, i, qW, qX, qY, g5, qZ, q0, bJ, g6, q1, bK, g7, q2 int32
	var q3, g8, q4, dn, q5, do, R, q6, q7, q8, dp, q9, ra, rb, rc, rd int32
	var g9, re, ha, hb, rf, rg, rh, ri, rj, rk, rl, rm, rn, ro, rp, rq int32
	var rr, rs, rt, ru, rv, rw, rx, ry, rz, rA, rB, rC, dq, hc, hd, he int32
	var dr, bL, rD, rE, p, rF, rG, g, at, h, hf, q, l, F, G, rH int32
	var hg, hh, bM, rI, hi, hj, hk, rJ, hl, hm, hn, rK, ho, hp, hq, hr int32
	var rL, hs, ht, hu, rM, hv, hw, hx, rN, hy, hz, hA, rO, hB, rP, hC int32
	var S, hD, L, hE, hF, au, aY, av, rQ, hG, hH, ds, rR, hI, hJ, hK int32
	var rS, hL, hM, rT, rU, hN, aw, hO, bN, bO, dt, bP, rV, hP, hQ, du int32
	var hR, rW, rX, hS, aZ, a0, hT, bQ, bR, hU, hV, r, s, t, N, hW int32
	var rY, dv, dw, hX, rZ, r0, r1, c, a1, r2, j, dx, hY, r3, r4, r5 int32
	var bS, a2, hZ, T, r6, U, dy, ax, r7, h0, h1, dz, dA, dB, dC, r8 int32
	var h2, h3, h4, dD, dE, bT, bU, r9, h5, sa, h6, h7, a3, sb, sc, sd int32
	var se, h8, h9, ia, dF, a4, a5, sf, ib, sg, ic, sh, id, ie, ig, ih int32
	var ii, dG, V, W, si, ij, sj, ik, sk, il, sl, im, sm, in, sn, io int32
	var ip, a6, bV, so, sp, sq, bW, sr, dH, ss, iq, ir, is, dI, bX, st int32
	var su, it, sv, a7, sw, sx, sy, iu, ay, dJ, O, H, dK, X, sz, dL int32
	var Y, sA, iv, iw, sB, ix, iy, sC, iz, iA, sD, iB, iC, sE, iD, iE int32
	var sF, iF, iG, sG, sH, iH, a8, az, dM, bY, bZ, sI, iI, sJ, iJ, iK int32
	var sK, iL, iM, sL, sM, iN, iO, b0, b1, dN, sN, iP, iQ, sO, sP, iR int32
	var iS, u, v, sQ, iT, iU, dO, iV, sR, a9, sS, iW, sT, sU, sV, b2 int32
	var iX, w, iY, iZ, sW, sX, i0, sY, i1, sZ, i2, i3, s0, i4, s1, i5 int32
	var s2, i6, s3, i7, i8, i9, ja, ba, jb, jc, s4, s5, jd, s6, b3, dP int32
	var x, je, jf, jg, s7, jh, s8, ji, dQ, jj, jk, s9, aA, jl, b4, dR int32
	var jm, jn, jo, jp, dS, jq, jr, js, b5, jt, ju, jv, dT, dU, jw, jx int32
	var jy, jz, jA, jB, jC, jD, ta, b6, jE, jF, b7, dV, dW, jG, dX, dY int32
	var jH, aB, dZ, jI, tb, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, bb, d0 int32
	var d1, jS, d2, d3, tc, td, jT, aC, d4, jU, te, jV, jW, d5, jX, tf int32
	var jY, jZ, j0, tg, d6, th, ai, ti, aD, tj, y, j1, tk, j2, tl, j3 int32
	var tm, j4, tn, j5, to, tp, j6, j7, aj, tq, tr, ts, I, j8, tt, tu int32
	var j9, tv, tw, ka, kb, tx, kc, Z, ty, kd, z, ke, kf, tz, tA, kg int32
	var tB, kh, tC, ki, kj, tD, kk, tE, kl, tF, km, tG, kn, ko, kp, bc int32
	var kq, kr, ks, tH, tI, kt, bd, ku, tJ, kv, kw, tK, kx, ky, d7, tL int32
	var tM, be, b8, tN, aa, tO, kz, ak, kA, tP, b9, tQ, d8, kB, tR, tS int32
	var kC, tT, tU, kD, tV, tW, kE, kF, kG, ca, kH, tX, tY, kI, kJ, A int32
	var kK, tZ, ab, t0, kL, t1, t2, kM, t3, t4, kN, t5, t6, kO, t7, t8 int32
	var kP, t9, ua, kQ, ub, uc, kR, ud, ue, kS, kT, kU, bf, kV, uf, kW int32
	var ug, kX, kY, uh, ui, kZ, ac, uj, k0, al, k1, uk, cb, ul, k2, k3 int32
	var um, un, k4, uo, up, k5, k6, uq, ur, k7, k8, k9, cc, la, us, ut int32
	var lb, lc, B, ld, uu, ad, uv, le, uw, ux, lf, uy, uz, lg, uA, uB int32
	var lh, uC, uD, li, uE, uF, lj, lk, uG, uH, ll, uI, uJ, lm, ln, lo int32
	var bg, lp, uK, lq, uL, lr, ls, uM, uN, lt, lu, uO, ae, d9, k, uP int32
	var lv, C, lw, lx, uQ, uR, ly, lz, uS, lA, uT, lB, uU, lC, uV, lD int32
	var uW, lE, uX, lF, lG, lH, lI, bh, lJ, uY, uZ, lK, lL, D, lM, lN int32
	var u0, u1, lO, u2, lP, u3, lQ, u4, lR, u5, lS, u6, lT, u7, lU, lV int32
	var lW, lX, bi, lY, u8, u9, lZ, l2, am, va, l3, vb, l4, vc, l5, vd int32
	var l6, l7, bj, ve, vf, l8, an, vg, l9, vh, ma, vi, mb, vj, mc, md int32
	var bk, vk, vl, vm, me, vn, aE, vo, cd, mf, ao, mg, vp, ce, vq, mh int32
	var vr, vs, mi, vt, vu, mj, vv, vw, mk, ml, mm, mn, mo, cf, vx, vy int32
	var mp, mq, vz, ea, eb, mr, ms, ap, mt, vA, cg, vB, mu, vC, vD, mv int32
	var mw, vE, vF, mx, vG, vH, my, mz, mA, mB, ch, vI, vJ, mC, ec, mD int32
	var mE, mF, E, mG, vK, af, vL, mH, vM, vN, mI, mJ, vO, vP, mK, vQ int32
	var vR, mL, vS, vT, mM, vU, vV, mN, vW, vX, mO, vY, vZ, mP, mQ, mR int32
	var mS, bl, v0, mT, v1, mU, mV, v2, v3, mW, mX, v4, v5, v6, v7, ci int32
	var mY, aF, v8, ed, mZ, m0, m1, aG, ee, m2, v9, m3, m4, wa, wb, wc int32
	var bm, wd, m5, we, m6, wf, wg, m7, m8, aH, wh, m9, wi, wj, wk, na int32
	var nb, ag, nc, wl, nd, ne, wm, bn, ef, wn, wo, nf, ng, nh, wp, ni int32
	var wq, nj, wr, ws, nk, wt, nl, wu, cj, nm, eg, bo, ah, aq, wv, ww int32
	var eh, wx, ei, ej, ek, nn, no, wy, np, el, em, en, wz, ck, eo, nq int32
	var cl, ep, nr, eq, er, wA, cm, es, ns, nt, wB, cn, et, eu, co, cp int32
	var cq, cr, wC, bp, wD, bq, wE, cs, ev, br, ew, ct, ex, ey, cu, cv int32
	var cw, wF, bs, wG, bt, wH, cx, ez, nu, wI, eA, wJ, nv, eB, wK, eC int32
	var f, P, e, nw, nx, ny, nz, bu, nA, eD, nB, nC, nD, nE, nF, nG int32
	var nH, nI, nJ, nK, nL, nM, eE, nN, nO, nP, eF, nQ, nR, nS, nT, nU int32
	var nV, nW, nX, Q, o, d, bv, eG, eH, eI, nY, nZ, n0, J, K, wL int32
	var n1, wM, n2, wN, n3, wO, n4, wP, n5, wQ, n6, wR, n7, wS, eJ, eK int32
	var eL, n8, n9, oa, eM, eN, ob, wT, eO, oc, od, oe, cy, cz, eP, eQ int32
	var eR, of, og, wU, cA, eS, wV, wW, oh, oi, oj, ok, ol, om, on, oo int32
	var aI, aJ, aK, wX, eT, wY, wZ, eU, w0, eV, w1, w2, w3, w4, w5, w6 int32
	var w7, w8, cB, op, cC, eW, eX, eY, oq, or, os, aL, aM, ot, eZ, ou int32
	var e0, ov, e1, ow, e2, ox, oy, oz, oA, oB, oC, oD, oE, e3, e4, e5 int32
	var e6, oF, oG, oH, oI, oJ, e7, e8, oK, e9, oL, oM, oN, fa, oO, oP int32
	var oQ, cD, fb, fc, oR, oS, fd, fe, ff, fg, w9, xa, fh, oT, oU, cE int32
	var cF, cG, oV, aN, cH, ar, xb, oW, oX, fi, bw, cI, fj, cJ, xc, cK int32
	var xd, xe, fk, xf, xg, xh, fl, xi, xj, xk, cL, xl, xm, xn, bx, oY int32
	var oZ, o0, fm, fn, fo, fp, o1, xo, xp, xq, cM, o2, cN, xr, cO, xs int32
	var o3, fq, fr, fs, ft, xt, xu, fu, o4, o5, cP, cQ, cR, o6, cS, aO int32
	var by, xv, fv, fw, fx, xw, fy, o7, o8, aP, aQ, aR, o9, xx, xy, as int32
	var xz, xA, xB, xC, fz, xD, xE, xF, fA, xG, xH, xI, cT, fB, fC, fD int32
	var pa, pb, pc, pd, pe, fE, fF, fG, xJ, xK, bz, xL, pf, pg, ph, pi int32
	var bA, bB, bC, pj, pk, xM, xN, xO, bD, xP, pl, pm, pn, po, pp, cU int32
	var cV, cW, cX, pq, xQ, aS, xR, xS, xT, xU, xV, xW, xX, bE, pr, cY int32
	var xY, fH, fI, fJ, xZ, fK, ps, pt, cZ, pu, c0, c1, x0, x1, bF, fL int32
	var x2, x3, fM, pv, pw, px, py, fN, c2, fO, fP, fQ, pz, pA, fR, fS int32
	var fT, x4, x5, fU, pB, pC, fV, fW, c3, fX, fY, pD, fZ, f0, pE, f1 int32
	var f2, f3, x6, x7, x8, f4, pF, pG, c4, bG, c5, pH, c6, c7, c8, x9 int32
	var f5, c9, pI, f6, f7, pJ, pK, aT, aU, aV, pL, ya, yb, yc, f8, yd int32
	var ye, yf, f9, yg, yh, yi, ga, yj, yk, yl, da, gb, gc, gd, pM, db int32
	var ym, ge, gf, pN, gg, gh, pO, pP, dc, pQ, dd, de, yn, yo, gi, gj int32
	var yp, yq, gk, pR, pS, pT, pU, gl, df, gm, gn, gp, pV, pW, gq, gr int32
	var gs, yr, ys, gt, pX, pY, gu, gv, gw, gx, dg, gy, gz, gA, gB, gC int32
	var gD, gE, pZ, yt, gF, p0, p1, gG, p2, p3, p4, gH, p5, p6, p7, gI int32
	var p8, p9, qa, qb, gJ, qc, qd, dh, aW, gK, qe, qf, qg, qh, gL, gM int32
	var gN, qi, yu, yv, yw, di, qj, qk, ql, qm, gO, gP, gQ, gR, gS, gT int32
	var gU, gV, qn, yx, gW, qo, qp, gX, qq, qr, qs, gY, qt, qu, qv, gZ int32
	var qw, qx, qy, qz, yy, aX, qA, n, yz, yA, qB, yB, yC, yD, qC, qD int32
	var yE, yF, yG, qE, yH, qF, yI, qG, yJ, yK, yL, yM, yN, qH, qI, qJ int32
	var qK, qL, g0, qM, qN int32
	_, _, _, _, _, _, _, _ = tb, te, wC, wD, wE, wF, wG, wH
	g1 = 0
	if l0 == g1 {
		goto E
	}
	g2 = 1
	if l0 == 0 {
		bH = g2
		goto F
	}
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+436)))
	if qO == 0 {
		bH = g2
		goto F
	}
	qP = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = qP | 2
	bH = 7
F:
	if bH <= 0 {
		goto E
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	dj = l0
	bI = l1
	g3 = qQ
	dk = bH
	dl = g1
aa:
	if g3 != 0 {
		goto ab
	}
	qJ = dj
	qK = bI
	qL = 0
	g0 = dk
	qM = dl
ac:
	qN = qM + 1
	if qN != g0 {
		dj = qJ
		bI = qK
		g3 = qL
		dk = g0
		dl = qN
		goto aa
	}
E:
	return
ab:
	b = dj
	qR = bI
	dm = bI
	g4 = 0
	qS = dk
	qT = dl
ad:
	qU = *(*int32)(unsafe.Add(a, uint32(dm)))
	qV = m.G0
	i = qV - 16
	m.G0 = i
	if b == 0 {
		goto j
	}
	qW = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if qW != 0 {
		goto v
	}
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+437)))
	if qX != 0 {
		goto v
	}
	qY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+217)))
	if qY&4 == 0 {
		goto ae
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+360))
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+441)))
	q0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+444)))
	bJ = qZ * q0
	if 8 <= uint32(bJ) {
		goto af
	}
	g6 = int32(uint32(bJ*g5+7) >> 3)
ag:
	*(*uint8)(unsafe.Add(a, uint32(b)+446)) = uint8(bJ)
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+442)))
	*(*uint8)(unsafe.Add(a, uint32(b)+447)) = uint8(q1)
	bK = g6 + 1
	g7 = Fn22249(m, b, bK)
	a = m.M
	q2 = m.ExcPending
	if q2 != 0 {
		goto a
	}
	q3 = 0
	*(*uint8)(unsafe.Add(a, uint32(g7))) = uint8(q3)
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = g7
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+438)))
	q4 = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if q4 == 1 {
		goto ah
	}
	dn = g8
ai:
	q5 = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if q5 == 1 {
		goto aj
	}
	do = dn
ak:
	if do != 0 {
		goto al
	}
	R = 8
am:
	*(*uint8)(unsafe.Add(a, uint32(b)+438)) = uint8(R)
	if uint32(R) < 16 {
		goto G
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if q6 != 0 {
		goto H
	}
	q7 = Fn22249(m, b, bK)
	a = m.M
	q8 = m.ExcPending
	if q8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = q7
	dp = 1
	if uint32(int32(uint32(R)>>5)&dp+int32(uint32(R)>>7)+int32(uint32(R)>>4)&dp+int32(uint32(R)>>6)&dp) < 2 {
		goto H
	}
	q9 = Fn22249(m, b, bK)
	a = m.M
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = q9
H:
	if uint32(R) < 32 {
		goto G
	}
	rb = Fn22248(m, b, bK)
	a = m.M
	rc = m.ExcPending
	if rc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = rb
G:
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+436)))
	if rd != 0 {
		goto an
	}
	rg = *(*int32)(unsafe.Add(a, uint32(b)+364))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = rg
ao:
	rh = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = rh
v:
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(b)+436)))
	if ri == 0 {
		goto k
	}
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+224)))
	if rj&2 == 0 {
		goto k
	}
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+437)))
	switch rk {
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
	case 6:
		goto av
	default:
	}
k:
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+439)))
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(rC)
	dq = *(*int32)(unsafe.Add(a, uint32(b)+372))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = dq
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+444)))
	*(*uint8)(unsafe.Add(a, uint32(i)+14)) = uint8(hc)
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+441)))
	*(*uint8)(unsafe.Add(a, uint32(i)+13)) = uint8(hd)
	he = hd * hc
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(he)
	dr = he & 255
	if 8 <= uint32(dr) {
		goto aw
	}
	bL = int32(uint32(dq*dr+7) >> 3)
ax:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bL
	if bL != 0 {
		goto ay
	}
az:
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+436)))
	if rE == 0 {
		goto q
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+437)))
	if 5 < uint32(p) {
		goto q
	}
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+224)))
	if rF&2 == 0 {
		goto q
	}
	rG = *(*int32)(unsafe.Add(a, uint32(b)+396))
	g = rG + 1
	if p <= 5 {
		goto aA
	}
aB:
	rZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if rZ != 0 {
		goto q
	}
	Fn22335(m, b)
	a = m.M
	r0 = m.ExcPending
	if r0 != 0 {
		goto a
	}
j:
	m.G0 = i + 16
	qH = g4 + 1
	qI = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if uint32(qH) < uint32(qI) {
		dm = dm + 4
		g4 = qH
		goto ad
	}
	qJ = b
	qK = qR
	qL = qI
	g0 = qS
	qM = qT
	goto ac
I:
	Fn22232(m, b, 8592717)
	a = m.M
	yN = m.ExcPending
	if yN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Fn22232(m, b, 8423731)
	a = m.M
	yM = m.ExcPending
	if yM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	g6 = g5 * int32(uint32(bJ)>>3)
	goto ag
a:
	return
ah:
	dn = g8 & 31
	goto ai
aj:
	do = dn & 47
	goto ak
al:
	R = do
	goto am
an:
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+364))
	re = int32(*(*uint8)(unsafe.Add(a, uint32(b)+224)))
	if re&2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+368)) = g9
		goto ao
	}
	ha = 7
	hb = 3
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = int32(uint32(g9+ha) >> (uint(hb) % 32))
	rf = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = int32(uint32(rf+ha) >> (uint(hb) % 32))
	goto v
av:
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+384)))
	if rA&1 != 0 {
		goto k
	}
	Fn22335(m, b)
	a = m.M
	rB = m.ExcPending
	if rB != 0 {
		goto a
	}
	goto j
au:
	rx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+384)))
	if rx&1 == 0 {
		goto aC
	}
aD:
	Fn22335(m, b)
	a = m.M
	rz = m.ExcPending
	if rz != 0 {
		goto a
	}
	goto j
at:
	rv = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if rv&3 == 2 {
		goto k
	}
	Fn22335(m, b)
	a = m.M
	rw = m.ExcPending
	if rw != 0 {
		goto a
	}
	goto j
as:
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+384)))
	if rs&3 == 0 {
		goto aE
	}
aF:
	Fn22335(m, b)
	a = m.M
	ru = m.ExcPending
	if ru != 0 {
		goto a
	}
	goto j
ar:
	rq = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if rq&7 == 4 {
		goto k
	}
	Fn22335(m, b)
	a = m.M
	rr = m.ExcPending
	if rr != 0 {
		goto a
	}
	goto j
aq:
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+384)))
	if rn&7 == 0 {
		goto aG
	}
aH:
	Fn22335(m, b)
	a = m.M
	rp = m.ExcPending
	if rp != 0 {
		goto a
	}
	goto j
ap:
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+384)))
	if rl&7 == 0 {
		goto k
	}
	Fn22335(m, b)
	a = m.M
	rm = m.ExcPending
	if rm != 0 {
		goto a
	}
	goto j
aG:
	ro = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if 4 < uint32(ro) {
		goto k
	}
	goto aH
aE:
	rt = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if 2 < uint32(rt) {
		goto k
	}
	goto aF
aC:
	ry = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint32(ry) {
		goto k
	}
	goto aD
aw:
	bL = int32(uint32(dr)>>3) * dq
	goto ax
ay:
	rD = *(*int32)(unsafe.Add(a, uint32(b)+396))
	base.MemoryCopy(m, rD+1, qU, bL)
	goto az
q:
	r1 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if r1 != 0 {
		goto aI
	}
aJ:
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+15)))
	v4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+442)))
	if mX != v4 {
		goto I
	}
	v5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+447)))
	if mX != v5 {
		goto I
	}
	v6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+744)))
	if v6&4 == 0 {
		goto l
	}
	v7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+748)))
	if v7 != 64 {
		goto l
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	if ci&2 == 0 {
		nl = ci
		goto aK
	}
	mY = *(*int32)(unsafe.Add(a, uint32(b)+396))
	aF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	v8 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+13)))
	switch v8 - 8 {
	case 0:
		goto aL
	default:
	case 8:
		goto aM
	}
l:
	wt = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	nl = wt
aK:
	if nl&255 != 3 {
		goto b
	}
	wu = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if wu < 0 {
		goto b
	}
	cj = i + 4
	nm = int32(*(*uint16)(unsafe.Add(a, uint32(b)+424)))
	if nm == 0 {
		goto b
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+9)))
	if int32(1)<<(uint(eg)%32) <= nm {
		goto b
	}
	if base.I32_popcnt(eg) != 1 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+396))
	ah = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	aq = bo + ah
	wv = *(*int32)(unsafe.Add(a, uint32(cj)))
	ww = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+11)))
	eh = (0 - wv*ww) & 7
	switch base.I32_ctz(eg) {
	case 0:
		goto aN
	case 1:
		goto aO
	case 2:
		goto aP
	case 3:
		goto aQ
	default:
	}
b:
	eB = i + 4
	wK = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+11)))
	eC = wK + 7
	f = *(*int32)(unsafe.Add(a, uint32(b)+396))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+438)))
	e = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	if 33554431 <= uint32(e) {
		goto aR
	}
	nw = -257
	if P&8 == 0 {
		Q = nw
		o = P
		goto o
	}
	if P == 8 {
		Q = nw
		o = P
		goto o
	}
	if e == 0 {
		goto aS
	}
	nx = e & 3
	ny = 0
	if 4 <= uint32(e) {
		goto aT
	}
	nO = f
	nP = ny
aU:
	eF = nO + 1
	nQ = nx
	nR = nP
aV:
	nS = int32(*(*int8)(unsafe.Add(a, uint32(eF))))
	nT = nS & 255
	if nS < 0 {
		goto aW
	}
	nU = nT
aX:
	nV = nU + nR
	nW = 1
	nX = nQ - nW
	if nX != 0 {
		eF = eF + nW
		nQ = nX
		nR = nV
		goto aV
	}
	Q = nV
	o = P
o:
	d = int32(uint32(eC) >> 3)
	if o == 16 {
		goto aY
	}
	if o&16 == 0 {
		aN = Q
		cH = f
		goto J
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+400))
	eW = 1
	*(*uint8)(unsafe.Add(a, uint32(cC))) = uint8(eW)
	eX = f + eW
	eY = cC + eW
	if d == 0 {
		goto aZ
	}
	oq = 3
	or = d & oq
	if uint32(d-1) < uint32(oq) {
		goto a0
	}
	os = 0
	aL = eX
	aM = eY
	ot = d & 60
a1:
	eZ = int32(*(*int8)(unsafe.Add(a, uint32(aL))))
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(eZ)
	ou = 1
	e0 = int32(*(*int8)(unsafe.Add(a, uint32(aL+ou))))
	*(*uint8)(unsafe.Add(a, uint32(aM+ou))) = uint8(e0)
	ov = 2
	e1 = int32(*(*int8)(unsafe.Add(a, uint32(aL+ov))))
	*(*uint8)(unsafe.Add(a, uint32(aM+ov))) = uint8(e1)
	ow = 3
	e2 = int32(*(*int8)(unsafe.Add(a, uint32(aL+ow))))
	*(*uint8)(unsafe.Add(a, uint32(aM+ow))) = uint8(e2)
	ox = e2 & 255
	if e2 < 0 {
		goto a2
	}
	oy = ox
a3:
	oz = e1 & 255
	if e1 < 0 {
		goto a4
	}
	oA = oz
a5:
	oB = e0 & 255
	if e0 < 0 {
		goto a6
	}
	oC = oB
a7:
	oD = eZ & 255
	if eZ < 0 {
		goto a8
	}
	oE = oD
a9:
	e3 = oy + (oA + (oC + (oE + os)))
	e4 = 4
	e5 = aL + e4
	e6 = aM + e4
	oF = ot - e4
	if oF != 0 {
		os = e3
		aL = e5
		aM = e6
		ot = oF
		goto a1
	}
	if or == 0 {
		cD = e3
		fb = e5
		fc = e6
		goto K
	}
	oG = e3
	oH = e5
	oI = e6
ba:
	oJ = oG
	e7 = oH
	e8 = oI
	oK = or
bb:
	e9 = int32(*(*int8)(unsafe.Add(a, uint32(e7))))
	*(*uint8)(unsafe.Add(a, uint32(e8))) = uint8(e9)
	oL = e9 & 255
	if e9 < 0 {
		goto bc
	}
	oM = oL
bd:
	oN = oM + oJ
	fa = 1
	oO = e7 + fa
	oP = e8 + fa
	oQ = oK - fa
	if oQ != 0 {
		oJ = oN
		e7 = oO
		e8 = oP
		oK = oQ
		goto bb
	}
	cD = oN
	fb = oO
	fc = oP
K:
	if uint32(e) <= uint32(d) {
		cG = cD
		goto L
	}
	oR = 1
	oS = cD
	fd = fb
	fe = fc
	ff = d + oR
	fg = f + oR
be:
	w9 = int32(*(*uint8)(unsafe.Add(a, uint32(fd))))
	xa = int32(*(*uint8)(unsafe.Add(a, uint32(fg))))
	fh = w9 - xa
	*(*uint8)(unsafe.Add(a, uint32(fe))) = uint8(fh)
	oT = fh & 255
	if base.I32_extend8_s(fh) < 0 {
		goto bf
	}
	oU = oT
bg:
	cE = oU + oS
	if uint32(Q) < uint32(cE) {
		cG = cE
		goto L
	}
	cF = 1
	if uint32(ff) < uint32(e) {
		oS = cE
		fd = fd + cF
		fe = fe + cF
		ff = ff + cF
		fg = fg + cF
		goto be
	}
	cG = cE
L:
	if uint32(Q) <= uint32(cG) {
		aN = Q
		cH = f
		goto J
	}
	oV = *(*int32)(unsafe.Add(a, uint32(b)+404))
	if oV != 0 {
		goto bh
	}
bi:
	aN = cG
	cH = cC
J:
	if o == 32 {
		goto bj
	}
	if o&32 == 0 {
		cS = cH
		aO = aN
		goto M
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+400))
	xr = 2
	*(*uint8)(unsafe.Add(a, uint32(cN))) = uint8(xr)
	if e == 0 {
		goto bk
	}
	cO = 1
	xs = *(*int32)(unsafe.Add(a, uint32(b)+392))
	o3 = 0
	fq = xs + cO
	fr = f + cO
	fs = cN + cO
	ft = e - cO
bl:
	xt = int32(*(*uint8)(unsafe.Add(a, uint32(fr))))
	xu = int32(*(*uint8)(unsafe.Add(a, uint32(fq))))
	fu = xt - xu
	*(*uint8)(unsafe.Add(a, uint32(fs))) = uint8(fu)
	o4 = fu & 255
	if base.I32_extend8_s(fu) < 0 {
		goto bm
	}
	o5 = o4
bn:
	cP = o5 + o3
	if uint32(aN) < uint32(cP) {
		cR = cP
		goto N
	}
	cQ = 1
	if ft != 0 {
		o3 = cP
		fq = fq + cQ
		fr = fr + cQ
		fs = fs + cQ
		ft = ft - cQ
		goto bl
	}
	cR = cP
N:
	if uint32(aN) <= uint32(cR) {
		cS = cH
		aO = aN
		goto M
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+404))
	if o6 != 0 {
		goto bo
	}
bp:
	cS = cN
	aO = cR
M:
	if o == 64 {
		goto bq
	}
	if o&64 == 0 {
		c6 = cS
		c7 = aO
		goto O
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+400))
	xY = 3
	*(*uint8)(unsafe.Add(a, uint32(cY))) = uint8(xY)
	fH = 1
	fI = f + fH
	fJ = cY + fH
	xZ = *(*int32)(unsafe.Add(a, uint32(b)+392))
	fK = xZ + fH
	ps = 0
	switch d {
	case 0:
		fW = fK
		c3 = d
		fX = fI
		fY = fJ
		goto P
	case 1:
		pA = ps
		fR = fK
		fS = fI
		fT = fJ
		goto br
	default:
	}
	pt = ps
	cZ = fK
	pu = d & 62
	c0 = fI
	c1 = fJ
bs:
	x0 = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	x1 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	bF = 1
	fL = x0 - int32(uint32(x1)>>(uint(bF)%32))
	*(*uint8)(unsafe.Add(a, uint32(c1))) = uint8(fL)
	x2 = int32(*(*uint8)(unsafe.Add(a, uint32(c0+bF))))
	x3 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ+bF))))
	fM = x2 - int32(uint32(x3)>>(uint(bF)%32))
	*(*uint8)(unsafe.Add(a, uint32(c1+bF))) = uint8(fM)
	pv = fM & 255
	if base.I32_extend8_s(fM) < 0 {
		goto bt
	}
	pw = pv
bu:
	px = fL & 255
	if base.I32_extend8_s(fL) < 0 {
		goto bv
	}
	py = px
bw:
	fN = pw + (py + pt)
	c2 = 2
	fO = c0 + c2
	fP = c1 + c2
	fQ = cZ + c2
	pz = pu - c2
	if pz != 0 {
		pt = fN
		cZ = fQ
		pu = pz
		c0 = fO
		c1 = fP
		goto bs
	}
	if eC&8 == 0 {
		fW = fQ
		c3 = fN
		fX = fO
		fY = fP
		goto P
	}
	pA = fN
	fR = fQ
	fS = fO
	fT = fP
br:
	x4 = int32(*(*uint8)(unsafe.Add(a, uint32(fS))))
	x5 = int32(*(*uint8)(unsafe.Add(a, uint32(fR))))
	fU = x4 - int32(uint32(x5)>>1)
	*(*uint8)(unsafe.Add(a, uint32(fT))) = uint8(fU)
	pB = fU & 255
	if base.I32_extend8_s(fU) < 0 {
		goto bx
	}
	pC = pB
by:
	fV = 1
	fW = fR + fV
	c3 = pC + pA
	fX = fS + fV
	fY = fT + fV
P:
	if uint32(e) <= uint32(d) {
		c5 = c3
		goto Q
	}
	pD = 1
	fZ = d + pD
	f0 = fW
	pE = c3
	f1 = fX
	f2 = fY
	f3 = f + pD
bz:
	x6 = int32(*(*uint8)(unsafe.Add(a, uint32(f1))))
	x7 = int32(*(*uint8)(unsafe.Add(a, uint32(f3))))
	x8 = int32(*(*uint8)(unsafe.Add(a, uint32(f0))))
	f4 = x6 - int32(uint32(x7+x8)>>1)
	*(*uint8)(unsafe.Add(a, uint32(f2))) = uint8(f4)
	pF = f4 & 255
	if base.I32_extend8_s(f4) < 0 {
		goto bA
	}
	pG = pF
bB:
	c4 = pG + pE
	if uint32(aO) < uint32(c4) {
		c5 = c4
		goto Q
	}
	bG = 1
	if uint32(fZ) < uint32(e) {
		fZ = fZ + bG
		f0 = f0 + bG
		pE = c4
		f1 = f1 + bG
		f2 = f2 + bG
		f3 = f3 + bG
		goto bz
	}
	c5 = c4
Q:
	if uint32(aO) <= uint32(c5) {
		c6 = cS
		c7 = aO
		goto O
	}
	pH = *(*int32)(unsafe.Add(a, uint32(b)+404))
	if pH != 0 {
		goto bC
	}
bD:
	c6 = cY
	c7 = c5
O:
	if o == 128 {
		goto bE
	}
	if o&128 == 0 {
		n = c6
		goto d
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+400))
	ym = 4
	*(*uint8)(unsafe.Add(a, uint32(db))) = uint8(ym)
	ge = 1
	gf = f + ge
	pN = *(*int32)(unsafe.Add(a, uint32(b)+392))
	gg = pN + ge
	gh = db + ge
	pO = 0
	switch d {
	case 0:
		gv = gh
		gw = gf
		gx = gg
		dg = d
		goto R
	case 1:
		pW = pO
		gq = gh
		gr = gf
		gs = gg
		goto bF
	default:
	}
	pP = pO
	dc = gh
	pQ = d & 62
	dd = gf
	de = gg
bG:
	yn = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	yo = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	gi = yn - yo
	*(*uint8)(unsafe.Add(a, uint32(dc))) = uint8(gi)
	gj = 1
	yp = int32(*(*uint8)(unsafe.Add(a, uint32(dd+gj))))
	yq = int32(*(*uint8)(unsafe.Add(a, uint32(de+gj))))
	gk = yp - yq
	*(*uint8)(unsafe.Add(a, uint32(dc+gj))) = uint8(gk)
	pR = gk & 255
	if base.I32_extend8_s(gk) < 0 {
		goto bH
	}
	pS = pR
bI:
	pT = gi & 255
	if base.I32_extend8_s(gi) < 0 {
		goto bJ
	}
	pU = pT
bK:
	gl = pS + (pU + pP)
	df = 2
	gm = de + df
	gn = dc + df
	gp = dd + df
	pV = pQ - df
	if pV != 0 {
		pP = gl
		dc = gn
		pQ = pV
		dd = gp
		de = gm
		goto bG
	}
	if eC&8 == 0 {
		gv = gn
		gw = gp
		gx = gm
		dg = gl
		goto R
	}
	pW = gl
	gq = gn
	gr = gp
	gs = gm
bF:
	yr = int32(*(*uint8)(unsafe.Add(a, uint32(gr))))
	ys = int32(*(*uint8)(unsafe.Add(a, uint32(gs))))
	gt = yr - ys
	*(*uint8)(unsafe.Add(a, uint32(gq))) = uint8(gt)
	pX = gt & 255
	if base.I32_extend8_s(gt) < 0 {
		goto bL
	}
	pY = pX
bM:
	gu = 1
	gv = gq + gu
	gw = gr + gu
	gx = gs + gu
	dg = pY + pW
R:
	if uint32(e) <= uint32(d) {
		gK = dg
		goto S
	}
	gy = 1
	gz = gv
	gA = d + gy
	gB = gw
	gC = gx
	gD = pN + gy
	gE = f + gy
	pZ = dg
bN:
	yt = int32(*(*uint8)(unsafe.Add(a, uint32(gB))))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(gD))))
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(gC))))
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(gE))))
	gG = p1 - gF
	p2 = 31
	p3 = gG >> (uint(p2) % 32)
	p4 = gG ^ p3 - p3
	gH = p0 - gF
	p5 = gG + gH
	p6 = p5 >> (uint(p2) % 32)
	p7 = p5 ^ p6 - p6
	if uint32(p7) < uint32(p4) {
		goto bO
	}
	gI = p0
bP:
	p8 = gH >> 31
	p9 = gH ^ p8 - p8
	if uint32(p7) < uint32(p9) {
		goto bQ
	}
	qa = p1
bR:
	if uint32(p4) < uint32(p9) {
		goto bS
	}
	qb = qa
bT:
	gJ = yt - qb
	*(*uint8)(unsafe.Add(a, uint32(gz))) = uint8(gJ)
	qc = gJ & 255
	if base.I32_extend8_s(gJ) < 0 {
		goto bU
	}
	qd = qc
bV:
	dh = qd + pZ
	if uint32(c7) < uint32(dh) {
		gK = dh
		goto S
	}
	aW = 1
	if uint32(gA) < uint32(e) {
		gz = gz + aW
		gA = gA + aW
		gB = gB + aW
		gC = gC + aW
		gD = gD + aW
		gE = gE + aW
		pZ = dh
		goto bN
	}
	gK = dh
S:
	if uint32(c7) <= uint32(gK) {
		n = c6
		goto d
	}
	qe = *(*int32)(unsafe.Add(a, uint32(b)+404))
	if qe != 0 {
		goto bW
	}
bX:
	n = db
d:
	yz = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	Fn22326(m, b, n, yz+1, 0)
	a = m.M
	yA = m.ExcPending
	if yA != 0 {
		goto a
	}
	qB = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if qB != 0 {
		goto bY
	}
bZ:
	Fn22335(m, b)
	a = m.M
	yC = m.ExcPending
	if yC != 0 {
		goto a
	}
	yD = *(*int32)(unsafe.Add(a, uint32(b)+488))
	qC = 1
	qD = yD + qC
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = qD
	yE = *(*int32)(unsafe.Add(a, uint32(b)+484))
	if uint32(yE-qC) < uint32(qD) {
		goto b0
	}
b1:
	qG = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if qG == 0 {
		goto j
	}
	yJ = *(*int32)(unsafe.Add(a, uint32(b)+384))
	yK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+437)))
	m.T0[qG].(func(*base.Module, int32, int32, int32))(m, b, yJ, yK)
	a = m.M
	yL = m.ExcPending
	if yL != 0 {
		goto a
	}
	goto j
aA:
	at = i + 4
	h = *(*int32)(unsafe.Add(a, uint32(at)))
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(at)+11)))
	switch hf - 1 {
	case 0:
		goto b2
	case 1:
		goto b3
	default:
	case 3:
		goto b4
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[72]))))
	if uint32(h) <= uint32(aZ) {
		N = aZ
		goto m
	}
	a0 = int32(uint32(hf) >> 3)
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[73]))))
	bQ = g + a0*aZ
	bR = g
	hU = aZ
b5:
	if bQ == bR {
		goto T
	}
	if a0 == 0 {
		goto T
	}
	base.MemoryCopy(m, bR, bQ, a0)
T:
	hV = hT + hU
	if uint32(hV) < uint32(h) {
		bQ = bQ + a0*hT
		bR = a0 + bR
		hU = hV
		goto b5
	}
	N = aZ
m:
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[73]))))
	rY = *(*int32)(unsafe.Add(a, uint32(at)))
	dv = base.I32_div_u_s(hW+rY+(N^-1), hW)
	*(*int32)(unsafe.Add(a, uint32(at))) = dv
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(at)+11)))
	if 8 <= uint32(dw) {
		goto b6
	}
	hX = int32(uint32(dw*dv+7) >> 3)
b7:
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = hX
	goto aB
h:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(s)
	N = r
	goto m
b4:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[72]))))
	if uint32(h) <= uint32(aw) {
		N = aw
		goto m
	}
	hO = 2
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[73]))))
	bO = aw << (uint(hO) % 32)
	dt = aw
	bP = g
b8:
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(dt)>>1)))))
	hP = 4
	hQ = int32(uint32(rV)>>(uint((bO^-1)&hP)%32)) << (uint(hP) % 32)
	du = dt + bN
	if uint32(h) <= uint32(du) {
		r = aw
		s = hQ
		t = bP
		goto h
	}
	hR = 1
	rW = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(du)>>(uint(hR)%32))))))
	rX = int32(uint32(rW)>>(uint((bO+bN<<(uint(hO)%32)^-1)&4)%32))&15 | hQ
	*(*uint8)(unsafe.Add(a, uint32(bP))) = uint8(rX)
	hS = du + bN
	if uint32(hS) < uint32(h) {
		bO = bO + bN<<3
		dt = hS
		bP = bP + hR
		goto b8
	}
	N = aw
	goto m
b3:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[72]))))
	if uint32(h) <= uint32(S) {
		N = S
		goto m
	}
	hD = 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[73]))))
	hE = L << (uint(hD) % 32)
	hF = 3
	au = S << (uint(hD) % 32)
	aY = S
	av = g
b9:
	rQ = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(aY)>>2)))))
	hG = 6
	hH = int32(uint32(rQ)>>(uint((au^-1)&hG)%32)) << (uint(hG) % 32) & 192
	ds = aY + L
	if uint32(h) <= uint32(ds) {
		r = S
		s = hH
		t = av
		goto h
	}
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(ds)>>2)))))
	hI = int32(uint32(rR)>>(uint((au+hE^-1)&6)%32))<<4&48 | hH
	hJ = aY + hE
	if uint32(h) <= uint32(hJ) {
		r = S
		s = hI
		t = av
		goto h
	}
	hK = 2
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(hJ)>>(uint(hK)%32))))))
	hL = int32(uint32(rS)>>(uint((au+L<<2^-1)&6)%32))<<(uint(hK)%32)&12 | hI
	hM = aY + L*hF
	if uint32(h) <= uint32(hM) {
		r = S
		s = hL
		t = av
		goto h
	}
	rT = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(hM)>>2)))))
	rU = int32(uint32(rT)>>(uint((au+L*6^-1)&6)%32))&3 | hL
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(rU)
	hN = ds + L + L + L
	if uint32(hN) < uint32(h) {
		au = au + L<<(uint(hF)%32)
		aY = hN
		av = av + 1
		goto b9
	}
	N = S
	goto m
b2:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[72]))))
	if uint32(h) <= uint32(q) {
		N = q
		goto m
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[73]))))
	F = q
	G = g
ca:
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(F)>>3)))))
	hg = 7
	hh = int32(uint32(rH)>>(uint((F^-1)&hg)%32)) << (uint(hg) % 32) & 128
	bM = F + l
	if uint32(h) <= uint32(bM) {
		r = q
		s = hh
		t = G
		goto h
	}
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(bM)>>3)))))
	hi = int32(uint32(rI)>>(uint((bM^-1)&7)%32))<<6&64 | hh
	hj = l + bM
	if uint32(h) <= uint32(hj) {
		r = q
		s = hi
		t = G
		goto h
	}
	hk = F + l<<1
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(hk)>>3)))))
	hl = int32(uint32(rJ)>>(uint((hk^-1)&7)%32))<<5&32 | hi
	hm = l + hj
	if uint32(h) <= uint32(hm) {
		r = q
		s = hl
		t = G
		goto h
	}
	hn = F + l*3
	rK = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(hn)>>3)))))
	ho = int32(uint32(rK)>>(uint((hn^-1)&7)%32))<<4&16 | hl
	hp = l + hm
	if uint32(h) <= uint32(hp) {
		r = q
		s = ho
		t = G
		goto h
	}
	hq = F + l<<2
	hr = 3
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(hq)>>(uint(hr)%32))))))
	hs = int32(uint32(rL)>>(uint((hq^-1)&7)%32))<<(uint(hr)%32)&8 | ho
	ht = l + hp
	if uint32(h) <= uint32(ht) {
		r = q
		s = hs
		t = G
		goto h
	}
	hu = F + l*5
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(hu)>>3)))))
	hv = int32(uint32(rM)>>(uint((hu^-1)&7)%32))<<2&4 | hs
	hw = l + ht
	if uint32(h) <= uint32(hw) {
		r = q
		s = hv
		t = G
		goto h
	}
	hx = F + l*6
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(hx)>>3)))))
	hy = int32(uint32(rN)>>(uint((hx^-1)&7)%32))<<1&2 | hv
	hz = l + hw
	if uint32(h) <= uint32(hz) {
		r = q
		s = hy
		t = G
		goto h
	}
	hA = F + l*7
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(hA)>>3)))))
	hB = 1
	rP = int32(uint32(rO)>>(uint((hA^-1)&7)%32))&hB | hy
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(rP)
	hC = l + hz
	if uint32(hC) < uint32(h) {
		F = hC
		G = G + hB
		goto ca
	}
	N = q
	goto m
b6:
	hX = int32(uint32(dw)>>3) * dv
	goto b7
aI:
	c = i + 4
	a1 = 0
	r2 = m.G0
	j = r2 - 32
	m.G0 = j
	if b == a1 {
		goto f
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if dx&1048576 == 0 {
		bS = dx
		goto U
	}
	hY = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if hY == 0 {
		bS = dx
		goto U
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(b)+396))
	m.T0[hY].(func(*base.Module, int32, int32, int32))(m, b, c, r3+1)
	a = m.M
	r4 = m.ExcPending
	if r4 != 0 {
		goto a
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	bS = r5
U:
	if bS&32768 != 0 {
		goto cb
	}
	dH = bS
cc:
	if dH&65536 != 0 {
		goto cd
	}
	a7 = dH
ce:
	if a7&4 == 0 {
		a9 = a7
		goto w
	}
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if sw != 8 {
		a9 = a7
		goto w
	}
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if sx != 1 {
		a9 = a7
		goto w
	}
	sy = *(*int32)(unsafe.Add(a, uint32(b)+396))
	iu = 1
	ay = sy + iu
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+440)))
	switch dJ - iu {
	case 0:
		goto cf
	case 1:
		goto cg
	default:
	case 3:
		goto ch
	}
n:
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(dJ)
	sQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	iT = sQ * dJ
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(iT)
	iU = *(*int32)(unsafe.Add(a, uint32(c)))
	dO = iT & 255
	if 8 <= uint32(dO) {
		goto ci
	}
	iV = int32(uint32(dO*iU+7) >> 3)
cj:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = iV
	sR = *(*int32)(unsafe.Add(a, uint32(b)+224))
	a9 = sR
w:
	if a9&16 != 0 {
		goto ck
	}
	b3 = a9
cl:
	if b3&8 == 0 {
		d6 = b3
		goto V
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if dP == 3 {
		d6 = b3
		goto V
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if dP&2 != 0 {
		goto cm
	}
	jh = 4
	s8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+576)))
	ji = j | jh
	dQ = 1
	jj = j + 16 | jh
	jk = s8
cn:
	s9 = *(*int32)(unsafe.Add(a, uint32(b)+396))
	aA = jk & 255
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = x - aA
	if dP&4 != 0 {
		goto co
	}
	b4 = dQ
cp:
	dR = s9 + 1
	if uint32(x) <= 7 {
		goto cq
	}
	ta = *(*int32)(unsafe.Add(a, uint32(c)))
	b6 = ta * b4
	if x == 8 {
		goto cr
	}
	if b6 == 0 {
		goto p
	}
	jQ = 0
	jR = jQ
	bb = dR
	d0 = jQ
cs:
	d1 = 0
	jS = d0 << 2
	d2 = *(*int32)(unsafe.Add(a, uint32(jS+(j+16))))
	d3 = *(*int32)(unsafe.Add(a, uint32(jS+j)))
	if d1-d3 < d2 {
		goto ct
	}
	d5 = d1
cu:
	jX = 8
	tf = d5<<(uint(jX)%32) | int32(uint32(d5&65280)>>(uint(jX)%32))
	*(*uint16)(unsafe.Add(a, uint32(bb))) = uint16(tf)
	jY = d0 + 1
	if jY != b4 {
		goto cv
	}
	jZ = 0
cw:
	j0 = jR + 1
	if j0 != b6 {
		jR = j0
		bb = bb + 2
		d0 = jZ
		goto cs
	}
p:
	tg = *(*int32)(unsafe.Add(a, uint32(b)+224))
	d6 = tg
V:
	if d6&131072 == 0 {
		goto g
	}
	th = *(*int32)(unsafe.Add(a, uint32(b)+396))
	ai = th + 1
	ti = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch ti - 4 {
	case 0:
		goto cx
	default:
	case 2:
		goto cy
	}
g:
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+226)))
	if tM&8 == 0 {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+396))
	b8 = be + 1
	tN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch tN - 4 {
	case 0:
		goto cz
	default:
	case 2:
		goto cA
	}
e:
	lu = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if lu&1 != 0 {
		goto cB
	}
	me = lu
cC:
	if me&32 == 0 {
		goto f
	}
	vn = *(*int32)(unsafe.Add(a, uint32(b)+396))
	aE = vn + 1
	vo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch vo {
	case 0:
		goto cD
	default:
	case 4:
		goto cE
	}
f:
	m.G0 = j + 32
	goto aJ
cb:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+396))
	hZ = 1
	T = a2 + hZ
	r6 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	U = int32(uint32(r6^-1)>>7) & hZ
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = T + dy
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	switch r7 - 2 {
	case 0:
		goto cF
	default:
	case 2:
		goto cG
	}
x:
	sr = *(*int32)(unsafe.Add(a, uint32(b)+224))
	dH = sr
	goto cc
r:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bW - T
	goto x
cG:
	se = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	switch se - 8 {
	case 0:
		goto cH
	default:
		goto x
	case 8:
		goto cI
	}
cF:
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	switch h0 - 8 {
	case 0:
		goto cJ
	default:
		goto x
	case 8:
		goto cK
	}
s:
	sb = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(sb)
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(h0)
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if sc != 4 {
		bW = a3
		goto r
	}
	sd = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(sd)
	bW = a3
	goto r
cK:
	h4 = a2 + 3
	if U != 0 {
		goto cL
	}
	dD = h4
cM:
	if U != 0 {
		goto cN
	}
	dE = a2 + 5
cO:
	if uint32(ax) <= uint32(dE) {
		a3 = dD
		goto s
	}
	bT = dE
	bU = dD
cP:
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	*(*uint8)(unsafe.Add(a, uint32(bU))) = uint8(r9)
	h5 = 1
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(bT+h5))))
	*(*uint8)(unsafe.Add(a, uint32(bU+h5))) = uint8(sa)
	h6 = bU + 2
	h7 = bT + 4
	if uint32(h7) < uint32(ax) {
		bT = h7
		bU = h6
		goto cP
	}
	a3 = h6
	goto s
cJ:
	h1 = a2 + 2
	if U != 0 {
		goto cQ
	}
	dz = h1
cR:
	if U != 0 {
		goto cS
	}
	dA = a2 + 3
cT:
	if uint32(ax) <= uint32(dA) {
		a3 = dz
		goto s
	}
	dB = dA
	dC = dz
cU:
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	*(*uint8)(unsafe.Add(a, uint32(dC))) = uint8(r8)
	h2 = dC + 1
	h3 = dB + 2
	if uint32(h3) < uint32(ax) {
		dB = h3
		dC = h2
		goto cU
	}
	a3 = h2
	goto s
cQ:
	dz = T
	goto cR
cS:
	dA = h1
	goto cT
cL:
	dD = T
	goto cM
cN:
	dE = h4
	goto cO
t:
	so = 3
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(so)
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(bV)
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if sp != 6 {
		bW = a6
		goto r
	}
	sq = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(sq)
	bW = a6
	goto r
cI:
	if U != 0 {
		goto cV
	}
	ig = 6
cW:
	ih = T + ig
	ii = 48
	if U != 0 {
		goto cX
	}
	dG = 8
cY:
	if uint32(dy) <= uint32(dG) {
		a6 = ih
		bV = ii
		goto t
	}
	V = T + dG
	W = ih
cZ:
	si = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(si)
	ij = 1
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(V+ij))))
	*(*uint8)(unsafe.Add(a, uint32(W+ij))) = uint8(sj)
	ik = 2
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(V+ik))))
	*(*uint8)(unsafe.Add(a, uint32(W+ik))) = uint8(sk)
	il = 3
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(V+il))))
	*(*uint8)(unsafe.Add(a, uint32(W+il))) = uint8(sl)
	im = 4
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(V+im))))
	*(*uint8)(unsafe.Add(a, uint32(W+im))) = uint8(sm)
	in = 5
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(V+in))))
	*(*uint8)(unsafe.Add(a, uint32(W+in))) = uint8(sn)
	io = W + 6
	ip = V + 8
	if uint32(ip) < uint32(ax) {
		V = ip
		W = io
		goto cZ
	}
	a6 = io
	bV = ii
	goto t
cH:
	if U != 0 {
		goto c0
	}
	h8 = 3
c1:
	h9 = T + h8
	ia = 24
	if U != 0 {
		goto c2
	}
	dF = 4
c3:
	if uint32(dy) <= uint32(dF) {
		a6 = h9
		bV = ia
		goto t
	}
	a4 = T + dF
	a5 = h9
c4:
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(sf)
	ib = 1
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(a4+ib))))
	*(*uint8)(unsafe.Add(a, uint32(a5+ib))) = uint8(sg)
	ic = 2
	sh = int32(*(*uint8)(unsafe.Add(a, uint32(a4+ic))))
	*(*uint8)(unsafe.Add(a, uint32(a5+ic))) = uint8(sh)
	id = a5 + 3
	ie = a4 + 4
	if uint32(ie) < uint32(ax) {
		a4 = ie
		a5 = id
		goto c4
	}
	a6 = id
	bV = ia
	goto t
c0:
	h8 = 0
	goto c1
c2:
	dF = 1
	goto c3
cV:
	ig = 0
	goto cW
cX:
	dG = 2
	goto cY
cd:
	ss = *(*int32)(unsafe.Add(a, uint32(b)+396))
	iq = ss + 1
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if 7 < uint32(ir) {
		goto y
	}
	is = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch ir - 1 {
	case 0:
		dI = 23811904
		goto z
	case 1:
		goto c5
	default:
	case 3:
		goto c6
	}
y:
	sv = *(*int32)(unsafe.Add(a, uint32(b)+224))
	a7 = sv
	goto ce
z:
	if is == 0 {
		goto y
	}
	bX = iq
c7:
	st = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	su = int32(*(*uint8)(unsafe.Add(a, uint32(dI+st))))
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(su)
	it = bX + 1
	if uint32(it) < uint32(iq+is) {
		bX = it
		goto c7
	}
	goto y
c6:
	dI = 23812416
	goto z
c5:
	dI = 23812160
	goto z
i:
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(u)
	goto n
ch:
	iO = *(*int32)(unsafe.Add(a, uint32(c)))
	if iO == 0 {
		goto n
	}
	b0 = ay
	b1 = ay
	dN = iO
c8:
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	iP = sN << 4
	if dN == 1 {
		goto c9
	}
	iQ = 1
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(b1+iQ))))
	sP = sO&15 | iP
	*(*uint8)(unsafe.Add(a, uint32(b0))) = uint8(sP)
	iR = 2
	iS = dN - iR
	if iS != 0 {
		b0 = b0 + iQ
		b1 = b1 + iR
		dN = iS
		goto c8
	}
	goto n
cg:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a8 == 0 {
		goto n
	}
	az = a1
	dM = a1
da:
	bY = ay + dM
	bZ = ay + az
	sI = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	iI = sI << 6
	if az == a8-1 {
		u = iI
		v = bY
		goto i
	}
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+1))))
	iJ = iI | sJ<<4&48
	if az == a8-2 {
		u = iJ
		v = bY
		goto i
	}
	iK = 2
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+iK))))
	iL = iJ | sK<<(uint(iK)%32)&12
	if az == a8-3 {
		u = iL
		v = bY
		goto i
	}
	iM = 3
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+iM))))
	sM = sL&iM | iL
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(sM)
	iN = az + 4
	if a8 != iN {
		az = iN
		dM = dM + 1
		goto da
	}
	goto n
cf:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O == 0 {
		goto n
	}
	H = a1
	dK = a1
db:
	X = ay + H
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if sz != 0 {
		goto dc
	}
	dL = 0
dd:
	Y = ay + dK
	if H == O-1 {
		u = dL
		v = Y
		goto i
	}
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(X+1))))
	if sA != 0 {
		goto de
	}
	iv = 0
df:
	iw = iv | dL
	if H == O-2 {
		u = iw
		v = Y
		goto i
	}
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(X+2))))
	if sB != 0 {
		goto dg
	}
	ix = 0
dh:
	iy = ix | iw
	if H == O-3 {
		u = iy
		v = Y
		goto i
	}
	sC = int32(*(*uint8)(unsafe.Add(a, uint32(X+3))))
	if sC != 0 {
		goto di
	}
	iz = 0
dj:
	iA = iz | iy
	if H == O-4 {
		u = iA
		v = Y
		goto i
	}
	sD = int32(*(*uint8)(unsafe.Add(a, uint32(X+4))))
	if sD != 0 {
		goto dk
	}
	iB = 0
dl:
	iC = iB | iA
	if H == O-5 {
		u = iC
		v = Y
		goto i
	}
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(X+5))))
	if sE != 0 {
		goto dm
	}
	iD = 0
dn:
	iE = iD | iC
	if H == O-6 {
		u = iE
		v = Y
		goto i
	}
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(X+6))))
	if sF != 0 {
		goto do
	}
	iF = 0
dp:
	iG = iF | iE
	if H == O-7 {
		u = iG
		v = Y
		goto i
	}
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(X+7))))
	sH = iG | base.B2i32(sG != 0)
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(sH)
	iH = H + 8
	if O != iH {
		H = iH
		dK = dK + 1
		goto db
	}
	goto n
dc:
	dL = 128
	goto dd
de:
	iv = 64
	goto df
dg:
	ix = 32
	goto dh
di:
	iz = 16
	goto dj
dk:
	iB = 8
	goto dl
dm:
	iD = 4
	goto dn
do:
	iF = 2
	goto dp
c9:
	u = iP
	v = b0
	goto i
ci:
	iV = int32(uint32(dO)>>3) * iU
	goto cj
ck:
	sS = *(*int32)(unsafe.Add(a, uint32(b)+396))
	iW = sS + 1
	sT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if sT != 16 {
		goto A
	}
	sU = *(*int32)(unsafe.Add(a, uint32(c)))
	sV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	b2 = sU * sV
	if b2 == 0 {
		goto A
	}
	iX = b2 & 3
	if 4 <= uint32(b2) {
		goto dq
	}
	i9 = iW
dr:
	ja = iX
	ba = i9
ds:
	jb = 1
	jc = ba + jb
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(jc))))
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	*(*uint8)(unsafe.Add(a, uint32(jc))) = uint8(s5)
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(s4)
	jd = ja - jb
	if jd != 0 {
		ja = jd
		ba = ba + 2
		goto ds
	}
A:
	s6 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	b3 = s6
	goto cl
dq:
	w = iW
	iY = b2 & -4
dt:
	iZ = w + 1
	sW = int32(*(*uint8)(unsafe.Add(a, uint32(iZ))))
	sX = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(iZ))) = uint8(sX)
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(sW)
	i0 = w + 2
	sY = int32(*(*uint8)(unsafe.Add(a, uint32(i0))))
	i1 = w + 3
	sZ = int32(*(*uint8)(unsafe.Add(a, uint32(i1))))
	*(*uint8)(unsafe.Add(a, uint32(i0))) = uint8(sZ)
	*(*uint8)(unsafe.Add(a, uint32(i1))) = uint8(sY)
	i2 = 4
	i3 = w + i2
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(i3))))
	i4 = w + 5
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(i4))))
	*(*uint8)(unsafe.Add(a, uint32(i3))) = uint8(s1)
	*(*uint8)(unsafe.Add(a, uint32(i4))) = uint8(s0)
	i5 = w + 6
	s2 = int32(*(*uint8)(unsafe.Add(a, uint32(i5))))
	i6 = w + 7
	s3 = int32(*(*uint8)(unsafe.Add(a, uint32(i6))))
	*(*uint8)(unsafe.Add(a, uint32(i5))) = uint8(s3)
	*(*uint8)(unsafe.Add(a, uint32(i6))) = uint8(s2)
	i7 = w + 8
	i8 = iY - i2
	if i8 != 0 {
		w = i7
		iY = i8
		goto dt
	}
	if iX == 0 {
		goto A
	}
	i9 = i7
	goto dr
cm:
	je = 12
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+574)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = jf
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+575)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = jg
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = x - jf
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = x - jg
	s7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+573)))
	ji = j | je
	dQ = 3
	jj = j + 16 | je
	jk = s7
	goto cn
co:
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+577)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jl
	*(*int32)(unsafe.Add(a, uint32(jj))) = x - jl
	b4 = dQ + 1
	goto cp
cq:
	jm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if jm == 0 {
		goto p
	}
	jn = 255
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+576)))
	if jo == 3 {
		goto du
	}
	jp = jn
dv:
	if x != 4 {
		goto dw
	}
	dS = jp
dx:
	if jo == 1 {
		goto dy
	}
	jq = dS
dz:
	if x == 2 {
		goto dA
	}
	jr = dS
dB:
	js = 0
	b5 = dR
	jt = js
dC:
	ju = 0
	if x != 0 {
		goto dD
	}
	jB = ju
dE:
	*(*uint8)(unsafe.Add(a, uint32(b5))) = uint8(jB)
	jC = 1
	jD = jt + jC
	if jD != jm {
		b5 = b5 + jC
		jt = jD
		goto dC
	}
	goto p
du:
	jp = 17
	goto dv
dw:
	dS = jn
	goto dx
dy:
	jq = 85
	goto dz
dA:
	jr = jq
	goto dB
dD:
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	dT = x
	dU = aA - x
	jw = ju
dF:
	jx = dT + (js - aA)
	if 0 < jx {
		goto dG
	}
	jy = int32(uint32(jv)>>(uint(dU)%32)) & jr
dH:
	jz = jy | jw
	jA = dT - aA
	if 0 < jA {
		dT = jA
		dU = dU + aA
		jw = jz
		goto dF
	}
	jB = jz
	goto dE
dG:
	jy = jv << (uint(jx) % 32)
	goto dH
cr:
	if b6 == 0 {
		goto p
	}
	jE = 0
	jF = jE
	b7 = dR
	dV = jE
dI:
	dW = 0
	jG = dV << 2
	dX = *(*int32)(unsafe.Add(a, uint32(jG+(j+16))))
	dY = *(*int32)(unsafe.Add(a, uint32(jG+j)))
	if dW-dY < dX {
		goto dJ
	}
	jL = dW
dK:
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(jL)
	jM = dV + 1
	if jM != b4 {
		goto dL
	}
	jN = 0
dM:
	jO = 1
	jP = jF + jO
	if jP != b6 {
		jF = jP
		b7 = b7 + jO
		dV = jN
		goto dI
	}
	goto p
dJ:
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	aB = dX
	dZ = 0 - dX
	jI = dW
dN:
	tb = base.B2i32(0 < aB)
	if 0 < aB {
		goto dO
	}
	jJ = int32(uint32(jH) >> (uint(dZ) % 32))
dP:
	jK = jJ | jI
	if 0 < aB {
		aB = aB - dY
		dZ = dZ + dY
		jI = jK
		goto dN
	}
	jL = jK
	goto dK
dO:
	jJ = jH << (uint(aB) % 32)
	goto dP
dL:
	jN = jM
	goto dM
ct:
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+1)))
	td = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	jT = tc | td<<8
	aC = d2
	d4 = 0 - d2
	jU = d1
dQ:
	te = base.B2i32(0 < aC)
	if 0 < aC {
		goto dR
	}
	jV = int32(uint32(jT) >> (uint(d4) % 32))
dS:
	jW = jV | jU
	if 0 < aC {
		aC = aC - d3
		d4 = d4 + d3
		jU = jW
		goto dQ
	}
	d5 = jW
	goto cu
dR:
	jV = jT << (uint(aC) % 32)
	goto dS
cv:
	jZ = jY
	goto cw
cx:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if ty == 8 {
		goto dT
	}
	if Z == 0 {
		goto g
	}
	if Z != 1 {
		goto dU
	}
	d7 = ai
dV:
	tL = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = base.I32_rotl(tL, int32(16))
	goto g
cy:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if tj == 8 {
		goto dW
	}
	if aD == 0 {
		goto g
	}
	I = ai
	j8 = aD
dX:
	tt = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(I+2))))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(tu)
	j9 = I + 3
	tv = int32(*(*uint16)(unsafe.Add(a, uint32(j9))))
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(I+5))))
	*(*uint8)(unsafe.Add(a, uint32(j9))) = uint8(tw)
	ka = 1
	*(*uint16)(unsafe.Add(a, uint32(I+ka))) = uint16(tv)
	kb = I + 6
	tx = int32(*(*uint16)(unsafe.Add(a, uint32(kb))))
	*(*uint16)(unsafe.Add(a, uint32(I+4))) = uint16(tx)
	*(*uint16)(unsafe.Add(a, uint32(kb))) = uint16(tt)
	kc = j8 - ka
	if kc != 0 {
		I = I + 8
		j8 = kc
		goto dX
	}
	goto g
dW:
	if aD == 0 {
		goto g
	}
	if aD != 1 {
		goto dY
	}
	aj = ai
dZ:
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+1)))
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(tr)
	ts = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+2)))
	*(*uint16)(unsafe.Add(a, uint32(aj)+1)) = uint16(ts)
	*(*uint8)(unsafe.Add(a, uint32(aj)+3)) = uint8(tq)
	goto g
dY:
	y = ai
	j1 = aD & -2
d0:
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	j2 = y + 1
	tl = int32(*(*uint8)(unsafe.Add(a, uint32(j2))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(tl)
	j3 = 2
	tm = int32(*(*uint16)(unsafe.Add(a, uint32(y+j3))))
	*(*uint16)(unsafe.Add(a, uint32(j2))) = uint16(tm)
	*(*uint8)(unsafe.Add(a, uint32(y+3))) = uint8(tk)
	j4 = y + 4
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(j4))))
	j5 = y + 5
	to = int32(*(*uint8)(unsafe.Add(a, uint32(j5))))
	*(*uint8)(unsafe.Add(a, uint32(j4))) = uint8(to)
	tp = int32(*(*uint16)(unsafe.Add(a, uint32(y+6))))
	*(*uint16)(unsafe.Add(a, uint32(j5))) = uint16(tp)
	*(*uint8)(unsafe.Add(a, uint32(y+7))) = uint8(tn)
	j6 = y + 8
	j7 = j1 - j3
	if j7 != 0 {
		y = j6
		j1 = j7
		goto d0
	}
	if aD&1 == 0 {
		goto g
	}
	aj = j6
	goto dZ
dT:
	if Z == 0 {
		goto g
	}
	kd = Z & 3
	if 4 <= uint32(Z) {
		goto d1
	}
	kp = ai
d2:
	bc = kp
	kq = kd
d3:
	kr = 1
	ks = bc + kr
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(ks))))
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	*(*uint8)(unsafe.Add(a, uint32(ks))) = uint8(tI)
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(tH)
	kt = kq - kr
	if kt != 0 {
		bc = bc + 2
		kq = kt
		goto d3
	}
	goto g
d1:
	z = ai
	ke = Z & -4
d4:
	kf = z + 1
	tz = int32(*(*uint8)(unsafe.Add(a, uint32(kf))))
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(kf))) = uint8(tA)
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(tz)
	kg = z + 2
	tB = int32(*(*uint8)(unsafe.Add(a, uint32(kg))))
	kh = z + 3
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(kh))))
	*(*uint8)(unsafe.Add(a, uint32(kg))) = uint8(tC)
	*(*uint8)(unsafe.Add(a, uint32(kh))) = uint8(tB)
	ki = 4
	kj = z + ki
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(kj))))
	kk = z + 5
	tE = int32(*(*uint8)(unsafe.Add(a, uint32(kk))))
	*(*uint8)(unsafe.Add(a, uint32(kj))) = uint8(tE)
	*(*uint8)(unsafe.Add(a, uint32(kk))) = uint8(tD)
	kl = z + 6
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(kl))))
	km = z + 7
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(km))))
	*(*uint8)(unsafe.Add(a, uint32(kl))) = uint8(tG)
	*(*uint8)(unsafe.Add(a, uint32(km))) = uint8(tF)
	kn = z + 8
	ko = ke - ki
	if ko != 0 {
		z = kn
		ke = ko
		goto d4
	}
	if kd == 0 {
		goto g
	}
	kp = kn
	goto d2
dU:
	bd = ai
	ku = Z & -2
d5:
	tJ = *(*int32)(unsafe.Add(a, uint32(bd)))
	kv = 16
	*(*int32)(unsafe.Add(a, uint32(bd))) = base.I32_rotl(tJ, kv)
	kw = bd + 4
	tK = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = base.I32_rotl(tK, kv)
	kx = bd + 8
	ky = ku - 2
	if ky != 0 {
		bd = kx
		ku = ky
		goto d5
	}
	if Z&1 == 0 {
		goto g
	}
	d7 = kx
	goto dV
cz:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	uj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if uj == 8 {
		goto d6
	}
	if ac == 0 {
		goto e
	}
	lc = ac & 3
	if 4 <= uint32(ac) {
		goto d7
	}
	lo = b8
d8:
	bg = lo + 3
	lp = lc
d9:
	uK = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	lq = -1
	uL = uK ^ lq
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(uL)
	lr = 1
	ls = bg - lr
	uM = int32(*(*uint8)(unsafe.Add(a, uint32(ls))))
	uN = uM ^ lq
	*(*uint8)(unsafe.Add(a, uint32(ls))) = uint8(uN)
	lt = lp - lr
	if lt != 0 {
		bg = bg + 4
		lp = lt
		goto d9
	}
	goto e
cA:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if tO == 8 {
		goto ea
	}
	if aa == 0 {
		goto e
	}
	kJ = aa & 3
	if 4 <= uint32(aa) {
		goto eb
	}
	kU = b8
ec:
	bf = kU + 7
	kV = kJ
ed:
	uf = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	kW = -1
	ug = uf ^ kW
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(ug)
	kX = 1
	kY = bf - kX
	uh = int32(*(*uint8)(unsafe.Add(a, uint32(kY))))
	ui = uh ^ kW
	*(*uint8)(unsafe.Add(a, uint32(kY))) = uint8(ui)
	kZ = kV - kX
	if kZ != 0 {
		bf = bf + 8
		kV = kZ
		goto ed
	}
	goto e
ea:
	if aa == 0 {
		goto e
	}
	kz = aa & 3
	if 4 <= uint32(aa) {
		goto ee
	}
	kG = b8
ef:
	ca = kG + 3
	kH = kz
eg:
	tX = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	tY = tX ^ -1
	*(*uint8)(unsafe.Add(a, uint32(ca))) = uint8(tY)
	kI = kH - 1
	if kI != 0 {
		ca = ca + 4
		kH = kI
		goto eg
	}
	goto e
ee:
	ak = be + 8
	kA = aa & -4
eh:
	tP = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	b9 = -1
	tQ = tP ^ b9
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(tQ)
	d8 = 4
	kB = ak - d8
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(kB))))
	tS = tR ^ b9
	*(*uint8)(unsafe.Add(a, uint32(kB))) = uint8(tS)
	kC = ak + d8
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(kC))))
	tU = tT ^ b9
	*(*uint8)(unsafe.Add(a, uint32(kC))) = uint8(tU)
	kD = ak + 8
	tV = int32(*(*uint8)(unsafe.Add(a, uint32(kD))))
	tW = tV ^ b9
	*(*uint8)(unsafe.Add(a, uint32(kD))) = uint8(tW)
	kE = ak + 16
	kF = kA - d8
	if kF != 0 {
		ak = kE
		kA = kF
		goto eh
	}
	if kz == 0 {
		goto e
	}
	kG = kE - 7
	goto ef
eb:
	A = be + 32
	kK = aa & -4
ei:
	tZ = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	ab = -1
	t0 = tZ ^ ab
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(t0)
	kL = A - 25
	t1 = int32(*(*uint8)(unsafe.Add(a, uint32(kL))))
	t2 = t1 ^ ab
	*(*uint8)(unsafe.Add(a, uint32(kL))) = uint8(t2)
	kM = A - 24
	t3 = int32(*(*uint8)(unsafe.Add(a, uint32(kM))))
	t4 = t3 ^ ab
	*(*uint8)(unsafe.Add(a, uint32(kM))) = uint8(t4)
	kN = A - 17
	t5 = int32(*(*uint8)(unsafe.Add(a, uint32(kN))))
	t6 = t5 ^ ab
	*(*uint8)(unsafe.Add(a, uint32(kN))) = uint8(t6)
	kO = A - 16
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(kO))))
	t8 = t7 ^ ab
	*(*uint8)(unsafe.Add(a, uint32(kO))) = uint8(t8)
	kP = A - 9
	t9 = int32(*(*uint8)(unsafe.Add(a, uint32(kP))))
	ua = t9 ^ ab
	*(*uint8)(unsafe.Add(a, uint32(kP))) = uint8(ua)
	kQ = A - 8
	ub = int32(*(*uint8)(unsafe.Add(a, uint32(kQ))))
	uc = ub ^ ab
	*(*uint8)(unsafe.Add(a, uint32(kQ))) = uint8(uc)
	kR = A - 1
	ud = int32(*(*uint8)(unsafe.Add(a, uint32(kR))))
	ue = ud ^ ab
	*(*uint8)(unsafe.Add(a, uint32(kR))) = uint8(ue)
	kS = A + 32
	kT = kK - 4
	if kT != 0 {
		A = kS
		kK = kT
		goto ei
	}
	if kJ == 0 {
		goto e
	}
	kU = kS - 31
	goto ec
d6:
	if ac == 0 {
		goto e
	}
	k0 = ac & 3
	if 4 <= uint32(ac) {
		goto ej
	}
	k9 = b8
ek:
	cc = k9 + 1
	la = k0
el:
	us = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	ut = us ^ -1
	*(*uint8)(unsafe.Add(a, uint32(cc))) = uint8(ut)
	lb = la - 1
	if lb != 0 {
		cc = cc + 2
		la = lb
		goto el
	}
	goto e
ej:
	al = be + 4
	k1 = ac & -4
em:
	uk = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	cb = -1
	ul = uk ^ cb
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(ul)
	k2 = 2
	k3 = al - k2
	um = int32(*(*uint8)(unsafe.Add(a, uint32(k3))))
	un = um ^ cb
	*(*uint8)(unsafe.Add(a, uint32(k3))) = uint8(un)
	k4 = al + k2
	uo = int32(*(*uint8)(unsafe.Add(a, uint32(k4))))
	up = uo ^ cb
	*(*uint8)(unsafe.Add(a, uint32(k4))) = uint8(up)
	k5 = 4
	k6 = al + k5
	uq = int32(*(*uint8)(unsafe.Add(a, uint32(k6))))
	ur = uq ^ cb
	*(*uint8)(unsafe.Add(a, uint32(k6))) = uint8(ur)
	k7 = al + 8
	k8 = k1 - k5
	if k8 != 0 {
		al = k7
		k1 = k8
		goto em
	}
	if k0 == 0 {
		goto e
	}
	k9 = k7 - 3
	goto ek
d7:
	B = be + 16
	ld = ac & -4
en:
	uu = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ad = -1
	uv = uu ^ ad
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(uv)
	le = B - 13
	uw = int32(*(*uint8)(unsafe.Add(a, uint32(le))))
	ux = uw ^ ad
	*(*uint8)(unsafe.Add(a, uint32(le))) = uint8(ux)
	lf = B - 12
	uy = int32(*(*uint8)(unsafe.Add(a, uint32(lf))))
	uz = uy ^ ad
	*(*uint8)(unsafe.Add(a, uint32(lf))) = uint8(uz)
	lg = B - 9
	uA = int32(*(*uint8)(unsafe.Add(a, uint32(lg))))
	uB = uA ^ ad
	*(*uint8)(unsafe.Add(a, uint32(lg))) = uint8(uB)
	lh = B - 8
	uC = int32(*(*uint8)(unsafe.Add(a, uint32(lh))))
	uD = uC ^ ad
	*(*uint8)(unsafe.Add(a, uint32(lh))) = uint8(uD)
	li = B - 5
	uE = int32(*(*uint8)(unsafe.Add(a, uint32(li))))
	uF = uE ^ ad
	*(*uint8)(unsafe.Add(a, uint32(li))) = uint8(uF)
	lj = 4
	lk = B - lj
	uG = int32(*(*uint8)(unsafe.Add(a, uint32(lk))))
	uH = uG ^ ad
	*(*uint8)(unsafe.Add(a, uint32(lk))) = uint8(uH)
	ll = B - 1
	uI = int32(*(*uint8)(unsafe.Add(a, uint32(ll))))
	uJ = uI ^ ad
	*(*uint8)(unsafe.Add(a, uint32(ll))) = uint8(uJ)
	lm = B + 16
	ln = ld - lj
	if ln != 0 {
		B = lm
		ld = ln
		goto en
	}
	if lc == 0 {
		goto e
	}
	lo = lm - 15
	goto d8
cB:
	uO = *(*int32)(unsafe.Add(a, uint32(b)+396))
	ae = uO + 1
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if d9&2 == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	uP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	switch uP - 8 {
	case 0:
		goto eo
	default:
	case 8:
		goto ep
	}
c:
	vm = *(*int32)(unsafe.Add(a, uint32(b)+224))
	me = vm
	goto cC
ep:
	switch d9 - 2 {
	case 0:
		goto eq
	default:
		goto c
	case 4:
		goto er
	}
eo:
	switch d9 - 2 {
	case 0:
	default:
		goto c
	case 4:
		goto es
	}
	if k == 0 {
		goto c
	}
	lL = k & 3
	if 4 <= uint32(k) {
		goto et
	}
	lW = ae
eu:
	lX = lL
	bi = lW
ev:
	lY = bi + 2
	u8 = int32(*(*uint8)(unsafe.Add(a, uint32(lY))))
	u9 = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	*(*uint8)(unsafe.Add(a, uint32(lY))) = uint8(u9)
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(u8)
	lZ = lX - 1
	if lZ != 0 {
		lX = lZ
		bi = bi + 3
		goto ev
	}
	goto c
es:
	if k == 0 {
		goto c
	}
	lv = k & 3
	if 4 <= uint32(k) {
		goto ew
	}
	lH = ae
ex:
	lI = lv
	bh = lH
ey:
	lJ = bh + 2
	uY = int32(*(*uint8)(unsafe.Add(a, uint32(lJ))))
	uZ = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	*(*uint8)(unsafe.Add(a, uint32(lJ))) = uint8(uZ)
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(uY)
	lK = lI - 1
	if lK != 0 {
		lI = lK
		bh = bh + 4
		goto ey
	}
	goto c
ew:
	C = ae
	lw = k & -4
ez:
	lx = C + 2
	uQ = int32(*(*uint8)(unsafe.Add(a, uint32(lx))))
	uR = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(lx))) = uint8(uR)
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(uQ)
	ly = 4
	lz = C + ly
	uS = int32(*(*uint8)(unsafe.Add(a, uint32(lz))))
	lA = C + 6
	uT = int32(*(*uint8)(unsafe.Add(a, uint32(lA))))
	*(*uint8)(unsafe.Add(a, uint32(lz))) = uint8(uT)
	*(*uint8)(unsafe.Add(a, uint32(lA))) = uint8(uS)
	lB = C + 8
	uU = int32(*(*uint8)(unsafe.Add(a, uint32(lB))))
	lC = C + 10
	uV = int32(*(*uint8)(unsafe.Add(a, uint32(lC))))
	*(*uint8)(unsafe.Add(a, uint32(lB))) = uint8(uV)
	*(*uint8)(unsafe.Add(a, uint32(lC))) = uint8(uU)
	lD = C + 12
	uW = int32(*(*uint8)(unsafe.Add(a, uint32(lD))))
	lE = C + 14
	uX = int32(*(*uint8)(unsafe.Add(a, uint32(lE))))
	*(*uint8)(unsafe.Add(a, uint32(lD))) = uint8(uX)
	*(*uint8)(unsafe.Add(a, uint32(lE))) = uint8(uW)
	lF = C + 16
	lG = lw - ly
	if lG != 0 {
		C = lF
		lw = lG
		goto ez
	}
	if lv == 0 {
		goto c
	}
	lH = lF
	goto ex
et:
	D = ae
	lM = k & -4
eA:
	lN = D + 2
	u0 = int32(*(*uint8)(unsafe.Add(a, uint32(lN))))
	u1 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(lN))) = uint8(u1)
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(u0)
	lO = D + 3
	u2 = int32(*(*uint8)(unsafe.Add(a, uint32(lO))))
	lP = D + 5
	u3 = int32(*(*uint8)(unsafe.Add(a, uint32(lP))))
	*(*uint8)(unsafe.Add(a, uint32(lO))) = uint8(u3)
	*(*uint8)(unsafe.Add(a, uint32(lP))) = uint8(u2)
	lQ = D + 6
	u4 = int32(*(*uint8)(unsafe.Add(a, uint32(lQ))))
	lR = D + 8
	u5 = int32(*(*uint8)(unsafe.Add(a, uint32(lR))))
	*(*uint8)(unsafe.Add(a, uint32(lQ))) = uint8(u5)
	*(*uint8)(unsafe.Add(a, uint32(lR))) = uint8(u4)
	lS = D + 9
	u6 = int32(*(*uint8)(unsafe.Add(a, uint32(lS))))
	lT = D + 11
	u7 = int32(*(*uint8)(unsafe.Add(a, uint32(lT))))
	*(*uint8)(unsafe.Add(a, uint32(lS))) = uint8(u7)
	*(*uint8)(unsafe.Add(a, uint32(lT))) = uint8(u6)
	lU = D + 12
	lV = lM - 4
	if lV != 0 {
		D = lU
		lM = lV
		goto eA
	}
	if lL == 0 {
		goto c
	}
	lW = lU
	goto eu
eq:
	if k == 0 {
		goto c
	}
	if k != 1 {
		goto eB
	}
	bk = ae
eC:
	vk = int32(*(*uint16)(unsafe.Add(a, uint32(bk))))
	vl = int32(*(*uint16)(unsafe.Add(a, uint32(bk)+4)))
	*(*uint16)(unsafe.Add(a, uint32(bk))) = uint16(vl)
	*(*uint16)(unsafe.Add(a, uint32(bk)+4)) = uint16(vk)
	goto c
er:
	if k == 0 {
		goto c
	}
	if k != 1 {
		goto eD
	}
	bj = ae
eE:
	ve = int32(*(*uint16)(unsafe.Add(a, uint32(bj))))
	vf = int32(*(*uint16)(unsafe.Add(a, uint32(bj)+4)))
	*(*uint16)(unsafe.Add(a, uint32(bj))) = uint16(vf)
	*(*uint16)(unsafe.Add(a, uint32(bj)+4)) = uint16(ve)
	goto c
eD:
	l2 = k & -2
	am = ae
eF:
	va = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	l3 = am + 4
	vb = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	*(*uint16)(unsafe.Add(a, uint32(am))) = uint16(vb)
	*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(va)
	l4 = am + 8
	vc = int32(*(*uint16)(unsafe.Add(a, uint32(l4))))
	l5 = am + 12
	vd = int32(*(*uint16)(unsafe.Add(a, uint32(l5))))
	*(*uint16)(unsafe.Add(a, uint32(l4))) = uint16(vd)
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(vc)
	l6 = am + 16
	l7 = l2 - 2
	if l7 != 0 {
		l2 = l7
		am = l6
		goto eF
	}
	if k&1 == 0 {
		goto c
	}
	bj = l6
	goto eE
eB:
	l8 = k & -2
	an = ae
eG:
	vg = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	l9 = an + 4
	vh = int32(*(*uint16)(unsafe.Add(a, uint32(l9))))
	*(*uint16)(unsafe.Add(a, uint32(an))) = uint16(vh)
	*(*uint16)(unsafe.Add(a, uint32(l9))) = uint16(vg)
	ma = an + 6
	vi = int32(*(*uint16)(unsafe.Add(a, uint32(ma))))
	mb = an + 10
	vj = int32(*(*uint16)(unsafe.Add(a, uint32(mb))))
	*(*uint16)(unsafe.Add(a, uint32(ma))) = uint16(vj)
	*(*uint16)(unsafe.Add(a, uint32(mb))) = uint16(vi)
	mc = an + 12
	md = l8 - 2
	if md != 0 {
		l8 = md
		an = mc
		goto eG
	}
	if k&1 == 0 {
		goto c
	}
	bk = mc
	goto eC
cE:
	vz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	switch vz - 8 {
	case 0:
		goto eH
	default:
		goto f
	case 8:
		goto eI
	}
cD:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cd == 0 {
		goto f
	}
	mf = cd & 3
	if 4 <= uint32(cd) {
		goto eJ
	}
	mn = aE
eK:
	mo = mf
	cf = mn
eL:
	vx = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	vy = vx ^ -1
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(vy)
	mp = 1
	mq = mo - mp
	if mq != 0 {
		mo = mq
		cf = cf + mp
		goto eL
	}
	goto f
eJ:
	ao = aE
	mg = cd & -4
eM:
	vp = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	ce = -1
	vq = vp ^ ce
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(vq)
	mh = ao + 1
	vr = int32(*(*uint8)(unsafe.Add(a, uint32(mh))))
	vs = vr ^ ce
	*(*uint8)(unsafe.Add(a, uint32(mh))) = uint8(vs)
	mi = ao + 2
	vt = int32(*(*uint8)(unsafe.Add(a, uint32(mi))))
	vu = vt ^ ce
	*(*uint8)(unsafe.Add(a, uint32(mi))) = uint8(vu)
	mj = ao + 3
	vv = int32(*(*uint8)(unsafe.Add(a, uint32(mj))))
	vw = vv ^ ce
	*(*uint8)(unsafe.Add(a, uint32(mj))) = uint8(vw)
	mk = 4
	ml = ao + mk
	mm = mg - mk
	if mm != 0 {
		ao = ml
		mg = mm
		goto eM
	}
	if mf == 0 {
		goto f
	}
	mn = ml
	goto eK
eI:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ec == 0 {
		goto f
	}
	mD = 1
	mE = int32(uint32(ec-mD)>>2) + mD
	mF = mE & 3
	if 13 <= uint32(ec) {
		goto eN
	}
	mR = aE
eO:
	mS = mF
	bl = mR
eP:
	v0 = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	mT = -1
	v1 = v0 ^ mT
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(v1)
	mU = 1
	mV = bl + mU
	v2 = int32(*(*uint8)(unsafe.Add(a, uint32(mV))))
	v3 = v2 ^ mT
	*(*uint8)(unsafe.Add(a, uint32(mV))) = uint8(v3)
	mW = mS - mU
	if mW != 0 {
		mS = mW
		bl = bl + 4
		goto eP
	}
	goto f
eH:
	ea = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ea == 0 {
		goto f
	}
	eb = 1
	mr = int32(uint32(ea-eb)>>(uint(eb)%32)) + eb
	ms = mr & 3
	if 7 <= uint32(ea) {
		goto eQ
	}
	mA = aE
eR:
	mB = ms
	ch = mA
eS:
	vI = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	vJ = vI ^ -1
	*(*uint8)(unsafe.Add(a, uint32(ch))) = uint8(vJ)
	mC = mB - 1
	if mC != 0 {
		mB = mC
		ch = ch + 2
		goto eS
	}
	goto f
eQ:
	ap = aE
	mt = mr & -4
eT:
	vA = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	cg = -1
	vB = vA ^ cg
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(vB)
	mu = ap + 2
	vC = int32(*(*uint8)(unsafe.Add(a, uint32(mu))))
	vD = vC ^ cg
	*(*uint8)(unsafe.Add(a, uint32(mu))) = uint8(vD)
	mv = 4
	mw = ap + mv
	vE = int32(*(*uint8)(unsafe.Add(a, uint32(mw))))
	vF = vE ^ cg
	*(*uint8)(unsafe.Add(a, uint32(mw))) = uint8(vF)
	mx = ap + 6
	vG = int32(*(*uint8)(unsafe.Add(a, uint32(mx))))
	vH = vG ^ cg
	*(*uint8)(unsafe.Add(a, uint32(mx))) = uint8(vH)
	my = ap + 8
	mz = mt - mv
	if mz != 0 {
		ap = my
		mt = mz
		goto eT
	}
	if ms == 0 {
		goto f
	}
	mA = my
	goto eR
eN:
	E = aE
	mG = mE & 2147483644
eU:
	vK = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	af = -1
	vL = vK ^ af
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(vL)
	mH = E + 1
	vM = int32(*(*uint8)(unsafe.Add(a, uint32(mH))))
	vN = vM ^ af
	*(*uint8)(unsafe.Add(a, uint32(mH))) = uint8(vN)
	mI = 4
	mJ = E + mI
	vO = int32(*(*uint8)(unsafe.Add(a, uint32(mJ))))
	vP = vO ^ af
	*(*uint8)(unsafe.Add(a, uint32(mJ))) = uint8(vP)
	mK = E + 5
	vQ = int32(*(*uint8)(unsafe.Add(a, uint32(mK))))
	vR = vQ ^ af
	*(*uint8)(unsafe.Add(a, uint32(mK))) = uint8(vR)
	mL = E + 8
	vS = int32(*(*uint8)(unsafe.Add(a, uint32(mL))))
	vT = vS ^ af
	*(*uint8)(unsafe.Add(a, uint32(mL))) = uint8(vT)
	mM = E + 9
	vU = int32(*(*uint8)(unsafe.Add(a, uint32(mM))))
	vV = vU ^ af
	*(*uint8)(unsafe.Add(a, uint32(mM))) = uint8(vV)
	mN = E + 12
	vW = int32(*(*uint8)(unsafe.Add(a, uint32(mN))))
	vX = vW ^ af
	*(*uint8)(unsafe.Add(a, uint32(mN))) = uint8(vX)
	mO = E + 13
	vY = int32(*(*uint8)(unsafe.Add(a, uint32(mO))))
	vZ = vY ^ af
	*(*uint8)(unsafe.Add(a, uint32(mO))) = uint8(vZ)
	mP = E + 16
	mQ = mG - mI
	if mQ != 0 {
		E = mP
		mG = mQ
		goto eU
	}
	if mF == 0 {
		goto f
	}
	mR = mP
	goto eO
aM:
	switch ci - 2 {
	case 0:
		na = 6
		goto W
	default:
		goto l
	case 4:
		goto eV
	}
aL:
	switch ci - 2 {
	case 0:
		ed = 3
	default:
		goto l
	case 4:
		goto eW
	}
eX:
	if aF == 0 {
		goto l
	}
	mZ = 1
	m0 = mY + mZ
	if aF != mZ {
		goto eY
	}
	aH = m0
eZ:
	wh = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+1)))
	wi = wh - m9
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(wi)
	wj = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+2)))
	wk = wj - m9
	*(*uint8)(unsafe.Add(a, uint32(aH)+2)) = uint8(wk)
	goto l
eW:
	ed = 4
	goto eX
eY:
	m1 = aF & -2
	aG = m0
e0:
	ee = 2
	m2 = aG + ee
	v9 = int32(*(*uint8)(unsafe.Add(a, uint32(m2))))
	m3 = 1
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(aG+m3))))
	wa = v9 - m4
	*(*uint8)(unsafe.Add(a, uint32(m2))) = uint8(wa)
	wb = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	wc = wb - m4
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(wc)
	bm = aG + ed
	wd = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(bm+m3))))
	we = wd - m5
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(we)
	m6 = bm + ee
	wf = int32(*(*uint8)(unsafe.Add(a, uint32(m6))))
	wg = wf - m5
	*(*uint8)(unsafe.Add(a, uint32(m6))) = uint8(wg)
	m7 = bm + ed
	m8 = m1 - ee
	if m8 != 0 {
		m1 = m8
		aG = m7
		goto e0
	}
	if aF&1 == 0 {
		goto l
	}
	aH = m7
	goto eZ
W:
	if aF == 0 {
		goto l
	}
	nb = aF
	ag = mY + 3
e1:
	nc = ag + 3
	wl = int32(*(*uint8)(unsafe.Add(a, uint32(nc))))
	nd = 2
	ne = ag + nd
	wm = int32(*(*uint8)(unsafe.Add(a, uint32(ne))))
	bn = 8
	ef = 1
	wn = int32(*(*uint8)(unsafe.Add(a, uint32(ag+ef))))
	wo = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	nf = wn | wo<<(uint(bn)%32)
	ng = wl | wm<<(uint(bn)%32) - nf
	*(*uint8)(unsafe.Add(a, uint32(nc))) = uint8(ng)
	nh = ag - ef
	wp = int32(*(*uint8)(unsafe.Add(a, uint32(nh))))
	ni = ag - nd
	wq = int32(*(*uint8)(unsafe.Add(a, uint32(ni))))
	nj = wp | wq<<(uint(bn)%32) - nf
	*(*uint8)(unsafe.Add(a, uint32(nh))) = uint8(nj)
	wr = int32(uint32(ng) >> (uint(bn) % 32))
	*(*uint8)(unsafe.Add(a, uint32(ne))) = uint8(wr)
	ws = int32(uint32(nj) >> (uint(bn) % 32))
	*(*uint8)(unsafe.Add(a, uint32(ni))) = uint8(ws)
	nk = nb - ef
	if nk != 0 {
		nb = nk
		ag = ag + na
		goto e1
	}
	goto l
eV:
	na = 8
	goto W
aN:
	if ah == 0 {
		goto b
	}
	wI = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if int32(uint32(wI)>>(uint(eh)%32)) != 0 {
		goto e2
	}
e3:
	if ah < 2 {
		goto b
	}
	eA = aq - 1
e4:
	wJ = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	if wJ != 0 {
		goto e5
	}
e6:
	nv = eA - 1
	if uint32(bo) < uint32(nv) {
		eA = nv
		goto e4
	}
	goto b
aO:
	if ah == 0 {
		goto b
	}
	wB = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	cn = int32(uint32(wB) >> (uint(eh) % 32))
	et = int32(uint32(cn) >> 6)
	eu = 3
	co = int32(uint32(cn)>>4) & eu
	cp = int32(uint32(cn)>>2) & eu
	cq = cn & eu
	cr = *(*int32)(unsafe.Add(a, uint32(b)+428))
	wC = base.B2i32(cr < cq)
	if cr < cq {
		goto e7
	}
	bp = cr
e8:
	wD = base.B2i32(uint32(bp) < uint32(cp))
	if uint32(bp) < uint32(cp) {
		goto e9
	}
	bq = bp
fa:
	wE = base.B2i32(uint32(bq) < uint32(co))
	if uint32(bq) < uint32(co) {
		goto fb
	}
	cs = bq
fc:
	if uint32(cs) < uint32(et) {
		goto fd
	}
	ev = cs
fe:
	if cr < cq {
		goto B
	}
	if uint32(bp) < uint32(cp) {
		goto B
	}
	if uint32(bq) < uint32(co) {
		goto B
	}
	if uint32(et) <= uint32(cs) {
		goto ff
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ev
ff:
	if ah < 2 {
		goto b
	}
	br = ev
	ew = aq - 1
fg:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	ex = int32(uint32(ct) >> 6)
	ey = 3
	cu = int32(uint32(ct)>>4) & ey
	cv = int32(uint32(ct)>>2) & ey
	cw = ct & ey
	wF = base.B2i32(br < cw)
	if br < cw {
		goto fh
	}
	bs = br
fi:
	wG = base.B2i32(uint32(bs) < uint32(cv))
	if uint32(bs) < uint32(cv) {
		goto fj
	}
	bt = bs
fk:
	wH = base.B2i32(uint32(bt) < uint32(cu))
	if uint32(bt) < uint32(cu) {
		goto fl
	}
	cx = bt
fm:
	if uint32(cx) < uint32(ex) {
		goto fn
	}
	ez = cx
fo:
	if br < cw {
		goto C
	}
	if uint32(bs) < uint32(cv) {
		goto C
	}
	if uint32(bt) < uint32(cu) {
		goto C
	}
	if uint32(ex) <= uint32(cx) {
		goto fp
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ez
fp:
	nu = ew - 1
	if uint32(bo) < uint32(nu) {
		br = ez
		ew = nu
		goto fg
	}
	goto b
aP:
	if ah == 0 {
		goto b
	}
	wy = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	np = int32(uint32(wy) >> (uint(eh) % 32))
	el = int32(uint32(np) >> 4)
	em = np & 15
	en = *(*int32)(unsafe.Add(a, uint32(b)+428))
	wz = base.B2i32(en < em)
	if en < em {
		goto fq
	}
	ck = en
fr:
	if uint32(ck) < uint32(el) {
		goto fs
	}
	eo = ck
ft:
	nq = 0
	if base.B2i32(wz == nq)&base.B2i32(uint32(el) <= uint32(ck)) == nq {
		goto fu
	}
fv:
	if ah < 2 {
		goto b
	}
	cl = eo
	ep = aq - 1
fw:
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	eq = int32(uint32(nr) >> 4)
	er = nr & 15
	wA = base.B2i32(cl < er)
	if cl < er {
		goto fx
	}
	cm = cl
fy:
	if uint32(cm) < uint32(eq) {
		goto fz
	}
	es = cm
fA:
	ns = 0
	if base.B2i32(wA == ns)&base.B2i32(uint32(eq) <= uint32(cm)) == ns {
		goto fB
	}
fC:
	nt = ep - 1
	if uint32(bo) < uint32(nt) {
		cl = es
		ep = nt
		goto fw
	}
	goto b
aQ:
	if ah == 0 {
		goto b
	}
	wx = *(*int32)(unsafe.Add(a, uint32(b)+428))
	ei = aq
	ej = wx
fD:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	if ej < ek {
		goto fE
	}
	nn = ej
fF:
	no = ei - 1
	if uint32(bo) < uint32(no) {
		ei = no
		ej = nn
		goto fD
	}
	goto b
fE:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ek
	nn = ek
	goto fF
fq:
	ck = em
	goto fr
fs:
	eo = el
	goto ft
fu:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = eo
	goto fv
fx:
	cm = er
	goto fy
fz:
	es = eq
	goto fA
fB:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = es
	goto fC
e7:
	bp = cq
	goto e8
e9:
	bq = cp
	goto fa
fb:
	cs = co
	goto fc
fd:
	ev = et
	goto fe
fh:
	bs = cw
	goto fi
fj:
	bt = cv
	goto fk
fl:
	cx = cu
	goto fm
fn:
	ez = ex
	goto fo
e2:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = 1
	goto e3
e5:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = 1
	goto e6
aR:
	Q = -257
	o = P & (0 - P)
	goto o
aS:
	Q = 0
	o = P
	goto o
aT:
	nz = e & 33554428
	bu = f
	nA = ny
fG:
	eD = bu + 4
	nB = int32(*(*int8)(unsafe.Add(a, uint32(eD))))
	nC = nB & 255
	if nB < 0 {
		goto fH
	}
	nD = nC
fI:
	nE = int32(*(*int8)(unsafe.Add(a, uint32(bu+3))))
	nF = nE & 255
	if nE < 0 {
		goto fJ
	}
	nG = nF
fK:
	nH = int32(*(*int8)(unsafe.Add(a, uint32(bu+2))))
	nI = nH & 255
	if nH < 0 {
		goto fL
	}
	nJ = nI
fM:
	nK = int32(*(*int8)(unsafe.Add(a, uint32(bu+1))))
	nL = nK & 255
	if nK < 0 {
		goto fN
	}
	nM = nL
fO:
	eE = nD + (nG + (nJ + (nM + nA)))
	nN = nz - 4
	if nN != 0 {
		nz = nN
		bu = eD
		nA = eE
		goto fG
	}
	if nx == 0 {
		Q = eE
		o = P
		goto o
	}
	nO = eD
	nP = eE
	goto aU
fH:
	nD = 256 - nC
	goto fI
fJ:
	nG = 256 - nF
	goto fK
fL:
	nJ = 256 - nI
	goto fM
fN:
	nM = 256 - nL
	goto fO
aW:
	nU = 256 - nT
	goto aX
aY:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+400))
	eG = 1
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(eG)
	eH = f + eG
	eI = bv + eG
	if d == 0 {
		cy = eH
		cz = eI
		goto X
	}
	nY = 7
	nZ = d & nY
	if uint32(nY) <= uint32(d-1) {
		goto fP
	}
	n9 = eH
	oa = eI
fQ:
	eM = n9
	eN = oa
	ob = nZ
fR:
	wT = int32(*(*uint8)(unsafe.Add(a, uint32(eM))))
	*(*uint8)(unsafe.Add(a, uint32(eN))) = uint8(wT)
	eO = 1
	oc = eM + eO
	od = eN + eO
	oe = ob - eO
	if oe != 0 {
		eM = oc
		eN = od
		ob = oe
		goto fR
	}
	cy = oc
	cz = od
X:
	if uint32(e) <= uint32(d) {
		n = bv
		goto d
	}
	eP = (e - d) & 3
	if eP == 0 {
		goto fS
	}
	eQ = cy
	eR = cz
	of = eP
	og = f
fT:
	wU = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	cA = 1
	eS = og + cA
	wV = int32(*(*uint8)(unsafe.Add(a, uint32(eS))))
	wW = wU - wV
	*(*uint8)(unsafe.Add(a, uint32(eR))) = uint8(wW)
	oh = eR + cA
	oi = eQ + cA
	oj = of - cA
	if oj != 0 {
		eQ = oi
		eR = oh
		of = oj
		og = eS
		goto fT
	}
	ok = d + eP
	ol = oi
	om = oh
	on = eS
fU:
	if 4294967292 < uint32(d-e) {
		n = bv
		goto d
	}
	oo = e - ok
	aI = ol
	aJ = om
	aK = on + 4
fV:
	wX = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	eT = 3
	wY = int32(*(*uint8)(unsafe.Add(a, uint32(aK-eT))))
	wZ = wX - wY
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(wZ)
	eU = 1
	w0 = int32(*(*uint8)(unsafe.Add(a, uint32(aI+eU))))
	eV = 2
	w1 = int32(*(*uint8)(unsafe.Add(a, uint32(aK-eV))))
	w2 = w0 - w1
	*(*uint8)(unsafe.Add(a, uint32(aJ+eU))) = uint8(w2)
	w3 = int32(*(*uint8)(unsafe.Add(a, uint32(aI+eV))))
	w4 = int32(*(*uint8)(unsafe.Add(a, uint32(aK-eU))))
	w5 = w3 - w4
	*(*uint8)(unsafe.Add(a, uint32(aJ+eV))) = uint8(w5)
	w6 = int32(*(*uint8)(unsafe.Add(a, uint32(aI+eT))))
	w7 = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	w8 = w6 - w7
	*(*uint8)(unsafe.Add(a, uint32(aJ+eT))) = uint8(w8)
	cB = 4
	op = oo - cB
	if op != 0 {
		oo = op
		aI = aI + cB
		aJ = aJ + cB
		aK = aK + cB
		goto fV
	}
	n = bv
	goto d
fP:
	n0 = d & 56
	J = eH
	K = eI
fW:
	wL = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(wL)
	n1 = 1
	wM = int32(*(*uint8)(unsafe.Add(a, uint32(J+n1))))
	*(*uint8)(unsafe.Add(a, uint32(K+n1))) = uint8(wM)
	n2 = 2
	wN = int32(*(*uint8)(unsafe.Add(a, uint32(J+n2))))
	*(*uint8)(unsafe.Add(a, uint32(K+n2))) = uint8(wN)
	n3 = 3
	wO = int32(*(*uint8)(unsafe.Add(a, uint32(J+n3))))
	*(*uint8)(unsafe.Add(a, uint32(K+n3))) = uint8(wO)
	n4 = 4
	wP = int32(*(*uint8)(unsafe.Add(a, uint32(J+n4))))
	*(*uint8)(unsafe.Add(a, uint32(K+n4))) = uint8(wP)
	n5 = 5
	wQ = int32(*(*uint8)(unsafe.Add(a, uint32(J+n5))))
	*(*uint8)(unsafe.Add(a, uint32(K+n5))) = uint8(wQ)
	n6 = 6
	wR = int32(*(*uint8)(unsafe.Add(a, uint32(J+n6))))
	*(*uint8)(unsafe.Add(a, uint32(K+n6))) = uint8(wR)
	n7 = 7
	wS = int32(*(*uint8)(unsafe.Add(a, uint32(J+n7))))
	*(*uint8)(unsafe.Add(a, uint32(K+n7))) = uint8(wS)
	eJ = 8
	eK = J + eJ
	eL = K + eJ
	n8 = n0 - eJ
	if n8 != 0 {
		n0 = n8
		J = eK
		K = eL
		goto fW
	}
	if nZ == 0 {
		cy = eK
		cz = eL
		goto X
	}
	n9 = eK
	oa = eL
	goto fQ
fS:
	ok = d
	ol = cy
	om = cz
	on = f
	goto fU
aZ:
	cD = 0
	fb = eX
	fc = eY
	goto K
a0:
	oG = 0
	oH = eX
	oI = eY
	goto ba
a2:
	oy = 256 - ox
	goto a3
a4:
	oA = 256 - oz
	goto a5
a6:
	oC = 256 - oB
	goto a7
a8:
	oE = 256 - oD
	goto a9
bc:
	oM = 256 - oL
	goto bd
bf:
	oU = 256 - oT
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = oV
	goto bi
bj:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+400))
	xb = 2
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(xb)
	if e == 0 {
		n = ar
		goto d
	}
	oW = 3
	oX = e & oW
	fi = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if uint32(e-1) < uint32(oW) {
		goto fX
	}
	bw = 0
fY:
	cI = bw + ar
	fj = 1
	cJ = bw + f
	xc = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+fj))))
	cK = bw + fi
	xd = int32(*(*uint8)(unsafe.Add(a, uint32(cK+fj))))
	xe = xc - xd
	*(*uint8)(unsafe.Add(a, uint32(cI+fj))) = uint8(xe)
	fk = 2
	xf = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+fk))))
	xg = int32(*(*uint8)(unsafe.Add(a, uint32(cK+fk))))
	xh = xf - xg
	*(*uint8)(unsafe.Add(a, uint32(cI+fk))) = uint8(xh)
	fl = 3
	xi = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+fl))))
	xj = int32(*(*uint8)(unsafe.Add(a, uint32(cK+fl))))
	xk = xi - xj
	*(*uint8)(unsafe.Add(a, uint32(cI+fl))) = uint8(xk)
	cL = 4
	xl = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+cL))))
	xm = int32(*(*uint8)(unsafe.Add(a, uint32(cK+cL))))
	xn = xl - xm
	*(*uint8)(unsafe.Add(a, uint32(cI+cL))) = uint8(xn)
	bx = bw + cL
	if e&-4 != bx {
		bw = bx
		goto fY
	}
	if oX == 0 {
		n = ar
		goto d
	}
	oY = bx + fi
	oZ = bx + f
	o0 = bx + ar
fZ:
	fm = 1
	fn = oZ + fm
	fo = o0 + fm
	fp = oY + fm
	o1 = oX
f0:
	xo = int32(*(*uint8)(unsafe.Add(a, uint32(fn))))
	xp = int32(*(*uint8)(unsafe.Add(a, uint32(fp))))
	xq = xo - xp
	*(*uint8)(unsafe.Add(a, uint32(fo))) = uint8(xq)
	cM = 1
	o2 = o1 - cM
	if o2 != 0 {
		fn = fn + cM
		fo = fo + cM
		fp = fp + cM
		o1 = o2
		goto f0
	}
	n = ar
	goto d
fX:
	oY = fi
	oZ = f
	o0 = ar
	goto fZ
bk:
	cR = 0
	goto N
bm:
	o5 = 256 - o4
	goto bn
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = o6
	goto bp
bq:
	by = *(*int32)(unsafe.Add(a, uint32(b)+400))
	xv = 3
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(xv)
	fv = 1
	fw = f + fv
	fx = by + fv
	xw = *(*int32)(unsafe.Add(a, uint32(b)+392))
	fy = xw + fv
	if d == 0 {
		bA = fw
		bB = fx
		bC = fy
		goto Y
	}
	o7 = 3
	o8 = d & o7
	if uint32(o7) <= uint32(d-1) {
		goto f1
	}
	pb = fw
	pc = fx
	pd = fy
f2:
	pe = o8
	fE = pb
	fF = pc
	fG = pd
f3:
	xJ = int32(*(*uint8)(unsafe.Add(a, uint32(fE))))
	xK = int32(*(*uint8)(unsafe.Add(a, uint32(fG))))
	bz = 1
	xL = xJ - int32(uint32(xK)>>(uint(bz)%32))
	*(*uint8)(unsafe.Add(a, uint32(fF))) = uint8(xL)
	pf = fE + bz
	pg = fF + bz
	ph = fG + bz
	pi = pe - bz
	if pi != 0 {
		pe = pi
		fE = pf
		fF = pg
		fG = ph
		goto f3
	}
	bA = pf
	bB = pg
	bC = ph
Y:
	if uint32(e) <= uint32(d) {
		n = by
		goto d
	}
	pj = 1
	pk = d + pj
	if (e-d)&pj != 0 {
		goto f4
	}
	pl = bA
	pm = bB
	pn = d
	po = bC
	pp = f
f5:
	if pk == e {
		n = by
		goto d
	}
	cU = pp + 2
	cV = pl
	cW = pm
	cX = po
	pq = e - pn
f6:
	xQ = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	aS = 1
	xR = int32(*(*uint8)(unsafe.Add(a, uint32(cU-aS))))
	xS = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	xT = xQ - int32(uint32(xR+xS)>>(uint(aS)%32))
	*(*uint8)(unsafe.Add(a, uint32(cW))) = uint8(xT)
	xU = int32(*(*uint8)(unsafe.Add(a, uint32(cV+aS))))
	xV = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	xW = int32(*(*uint8)(unsafe.Add(a, uint32(cX+aS))))
	xX = xU - int32(uint32(xV+xW)>>(uint(aS)%32))
	*(*uint8)(unsafe.Add(a, uint32(cW+aS))) = uint8(xX)
	bE = 2
	pr = pq - bE
	if pr != 0 {
		cU = cU + bE
		cV = cV + bE
		cW = cW + bE
		cX = cX + bE
		pq = pr
		goto f6
	}
	n = by
	goto d
f1:
	aP = fw
	aQ = fx
	aR = fy
	o9 = d & 60
f7:
	xx = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	xy = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	as = 1
	xz = xx - int32(uint32(xy)>>(uint(as)%32))
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(xz)
	xA = int32(*(*uint8)(unsafe.Add(a, uint32(aP+as))))
	xB = int32(*(*uint8)(unsafe.Add(a, uint32(aR+as))))
	xC = xA - int32(uint32(xB)>>(uint(as)%32))
	*(*uint8)(unsafe.Add(a, uint32(aQ+as))) = uint8(xC)
	fz = 2
	xD = int32(*(*uint8)(unsafe.Add(a, uint32(aP+fz))))
	xE = int32(*(*uint8)(unsafe.Add(a, uint32(aR+fz))))
	xF = xD - int32(uint32(xE)>>(uint(as)%32))
	*(*uint8)(unsafe.Add(a, uint32(aQ+fz))) = uint8(xF)
	fA = 3
	xG = int32(*(*uint8)(unsafe.Add(a, uint32(aP+fA))))
	xH = int32(*(*uint8)(unsafe.Add(a, uint32(aR+fA))))
	xI = xG - int32(uint32(xH)>>(uint(as)%32))
	*(*uint8)(unsafe.Add(a, uint32(aQ+fA))) = uint8(xI)
	cT = 4
	fB = aP + cT
	fC = aQ + cT
	fD = aR + cT
	pa = o9 - cT
	if pa != 0 {
		aP = fB
		aQ = fC
		aR = fD
		o9 = pa
		goto f7
	}
	if o8 == 0 {
		bA = fB
		bB = fC
		bC = fD
		goto Y
	}
	pb = fB
	pc = fC
	pd = fD
	goto f2
f4:
	xM = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	xN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	xO = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	bD = 1
	xP = xM - int32(uint32(xN+xO)>>(uint(bD)%32))
	*(*uint8)(unsafe.Add(a, uint32(bB))) = uint8(xP)
	pl = bA + bD
	pm = bB + bD
	pn = pk
	po = bC + bD
	pp = f + bD
	goto f5
bt:
	pw = 256 - pv
	goto bu
bv:
	py = 256 - px
	goto bw
bx:
	pC = 256 - pB
	goto by
bA:
	pG = 256 - pF
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = pH
	goto bD
D:
	if uint32(e) <= uint32(d) {
		n = c8
		goto d
	}
	gR = c9
	gS = gO
	gT = gP
	gU = gQ
	gV = pI + 1
	qn = e - d
f8:
	yx = int32(*(*uint8)(unsafe.Add(a, uint32(gU))))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(gV))))
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(gS))))
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(gR))))
	gX = qp - gW
	qq = 31
	qr = gX >> (uint(qq) % 32)
	qs = gX ^ qr - qr
	gY = qo - gW
	qt = gX + gY
	qu = qt >> (uint(qq) % 32)
	qv = qt ^ qu - qu
	if uint32(qv) < uint32(qs) {
		goto f9
	}
	gZ = qo
ga:
	qw = gY >> 31
	qx = gY ^ qw - qw
	if uint32(qv) < uint32(qx) {
		goto gb
	}
	qy = qp
gc:
	if uint32(qs) < uint32(qx) {
		goto gd
	}
	qz = qy
ge:
	yy = yx - qz
	*(*uint8)(unsafe.Add(a, uint32(gT))) = uint8(yy)
	aX = 1
	qA = qn - aX
	if qA != 0 {
		gR = gR + aX
		gS = gS + aX
		gT = gT + aX
		gU = gU + aX
		gV = gV + aX
		qn = qA
		goto f8
	}
	n = c8
	goto d
Z:
	gL = qf
	gM = qg
	gN = qh
	qi = pK
gf:
	yu = int32(*(*uint8)(unsafe.Add(a, uint32(gN))))
	yv = int32(*(*uint8)(unsafe.Add(a, uint32(gL))))
	yw = yu - yv
	*(*uint8)(unsafe.Add(a, uint32(gM))) = uint8(yw)
	di = 1
	qj = gL + di
	qk = gM + di
	ql = gN + di
	qm = qi - di
	if qm != 0 {
		gL = qj
		gM = qk
		gN = ql
		qi = qm
		goto gf
	}
	gO = qj
	gP = qk
	gQ = ql
	goto D
gg:
	if pK == 0 {
		gO = gb
		gP = gc
		gQ = gd
		goto D
	}
	qf = gb
	qg = gc
	qh = gd
	goto Z
bE:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+400))
	x9 = 4
	*(*uint8)(unsafe.Add(a, uint32(c8))) = uint8(x9)
	f5 = 1
	c9 = f + f5
	pI = *(*int32)(unsafe.Add(a, uint32(b)+392))
	f6 = pI + f5
	f7 = c8 + f5
	if d == 0 {
		goto gh
	}
	pJ = 3
	pK = d & pJ
	if uint32(d-1) < uint32(pJ) {
		goto gi
	}
	aT = f6
	aU = f7
	aV = c9
	pL = d & 60
gj:
	ya = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	yb = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	yc = ya - yb
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(yc)
	f8 = 1
	yd = int32(*(*uint8)(unsafe.Add(a, uint32(aV+f8))))
	ye = int32(*(*uint8)(unsafe.Add(a, uint32(aT+f8))))
	yf = yd - ye
	*(*uint8)(unsafe.Add(a, uint32(aU+f8))) = uint8(yf)
	f9 = 2
	yg = int32(*(*uint8)(unsafe.Add(a, uint32(aV+f9))))
	yh = int32(*(*uint8)(unsafe.Add(a, uint32(aT+f9))))
	yi = yg - yh
	*(*uint8)(unsafe.Add(a, uint32(aU+f9))) = uint8(yi)
	ga = 3
	yj = int32(*(*uint8)(unsafe.Add(a, uint32(aV+ga))))
	yk = int32(*(*uint8)(unsafe.Add(a, uint32(aT+ga))))
	yl = yj - yk
	*(*uint8)(unsafe.Add(a, uint32(aU+ga))) = uint8(yl)
	da = 4
	gb = aT + da
	gc = aU + da
	gd = aV + da
	pM = pL - da
	if pM != 0 {
		aT = gb
		aU = gc
		aV = gd
		pL = pM
		goto gj
	}
	goto gg
gh:
	gO = f6
	gP = f7
	gQ = c9
	goto D
gi:
	qf = f6
	qg = f7
	qh = c9
	goto Z
bH:
	pS = 256 - pR
	goto bI
bJ:
	pU = 256 - pT
	goto bK
bL:
	pY = 256 - pX
	goto bM
bO:
	gI = gF
	goto bP
bQ:
	qa = gI
	goto bR
bS:
	qb = gI
	goto bT
bU:
	qd = 256 - qc
	goto bV
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = qe
	goto bX
f9:
	gZ = gW
	goto ga
gb:
	qy = gZ
	goto gc
gd:
	qz = gZ
	goto ge
bY:
	yB = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = qB
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = yB
	goto bZ
b0:
	if b == 0 {
		goto u
	}
	yF = *(*int32)(unsafe.Add(a, uint32(b)+384))
	yG = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if uint32(yG) <= uint32(yF) {
		goto u
	}
	qE = 0
	Fn22326(m, b, qE, qE, 2)
	a = m.M
	yH = m.ExcPending
	if yH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	qF = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if qF != 0 {
		goto gk
	}
u:
	goto b1
gk:
	m.T0[qF].(func(*base.Module, int32))(m, b)
	a = m.M
	yI = m.ExcPending
	if yI != 0 {
		goto a
	}
	goto u
	goto u
}
func Fn27118(m *base.Module, l0 int32) int32 {
	a := m.M
	var bA, g, H, f2, bB, lr, ls, dh, lt, bC, di, lu, f3, bD, f4, dj int32
	var lv, f5, lw, lx, ly, lz, lA, lB, d, j, lC, h, f6, f7, dk, an int32
	var dl, aR, f8, dm, f9, ga, bE, bF, gb, gc, lD, gd, ge, dn, ao, do int32
	var aS, gf, dp, gg, gh, bG, bH, gi, gj, lE, w, o, p, lF, gk, gl int32
	var lG, gm, lH, lI, gn, gp, gq, lJ, aT, gr, lK, gs, bI, gt, dq, lL int32
	var gu, bJ, gv, dr, lM, gw, lN, lO, lP, lQ, ds, s, gx, lR, gy, gz int32
	var dt, ap, du, aU, gA, dv, gB, gC, bK, bL, gD, gE, lS, gF, gG, dw int32
	var aq, dx, aV, gH, dy, gI, gJ, bM, bN, gK, gL, lT, lU, dz, aW, dA int32
	var gM, U, gN, gO, lV, lW, lX, lY, gP, aX, lZ, gQ, l1, l2, l3, dB int32
	var dC, I, gR, gS, aY, gT, gU, gV, l4, l5, dD, bO, gW, gX, bP, bQ int32
	var gY, gZ, g0, g1, l6, l7, l8, aZ, ar, a0, l9, as, bR, ma, mb, mc int32
	var md, g2, me, mf, dE, a1, dF, g3, g4, mg, at, bS, mh, mi, mj, mk int32
	var g5, ml, mm, a2, a3, au, mn, mo, mp, mq, mr, g6, ms, mt, av, mu int32
	var mv, mw, mx, my, g7, mz, mA, mB, mC, g8, mD, mE, mF, g9, mG, mH int32
	var mI, ha, dG, aw, bT, hb, mJ, mK, mL, bU, bV, mM, J, hc, hd, a4 int32
	var he, bW, K, dH, dI, mN, dJ, mO, mP, mQ, dK, mR, hf, mS, V, mT int32
	var hg, hh, a5, mU, hi, mV, mW, W, ax, bX, mX, mY, mZ, hj, hk, dL int32
	var hl, bY, hm, m0, hn, m1, dM, bZ, m2, m3, m4, dN, ho, m5, hp, L int32
	var dO, hq, dP, hr, m6, m7, m8, b0, m9, na, hs, nb, u, q, r, nc int32
	var ht, hu, nd, hv, ne, nf, hw, hx, hy, ng, a6, hz, nh, hA, ni, dQ int32
	var X, N, b1, dR, dS, b2, nj, b3, b4, hB, hC, nk, dT, hD, nl, nm int32
	var b5, nn, no, np, O, dU, dV, b6, ay, hE, hF, hG, hH, hI, nq, nr int32
	var hJ, ns, az, b7, b8, hK, nt, nu, b9, nv, nw, hL, hM, hN, hO, nx int32
	var hP, ny, nz, nA, ca, nB, nC, nD, nE, nF, cb, nG, nH, nI, nJ, cc int32
	var nK, nL, nM, x, dW, hQ, dX, hR, nN, cd, nO, nP, y, ce, hS, hT int32
	var hU, cf, nQ, hV, dY, hW, nR, nS, dZ, cg, hX, nT, ch, nU, nV, nW int32
	var nX, ci, nY, nZ, d0, d1, n0, i, d2, hY, hZ, d3, h0, cj, h1, h2 int32
	var n1, d4, d5, h3, d6, h4, ck, h5, h6, n2, Y, h7, h8, h9, ia, a7 int32
	var a8, n3, d7, n4, n5, d8, d9, Z, ib, ea, cl, n6, ic, n7, n8, n9 int32
	var id, ie, oa, eb, ob, ec, oc, ed, ee, aa, ig, cm, cn, od, ih, oe int32
	var of, og, ef, co, eg, ii, oh, eh, cp, ij, oi, ik, ei, il, ej, im int32
	var oj, a9, in, ok, io, cq, ol, om, ip, on, ek, cr, iq, ir, is, el int32
	var em, oo, cs, en, ab, it, aA, ct, op, iu, oq, or, os, eo, ba, ot int32
	var ou, cu, iv, iw, ix, ov, ep, eq, ow, iy, ox, iz, oy, er, iA, oz int32
	var es, cv, iB, oA, iC, et, oB, iD, oC, eu, oD, iE, oE, ev, cw, iF int32
	var oF, iG, oG, oH, oI, oJ, ew, oK, oL, iH, oM, oN, oO, ex, ac, n int32
	var iI, iJ, oP, ey, ez, oQ, oR, ad, C, cx, cy, oS, oT, eA, eB, iK int32
	var oU, iL, aB, oV, eC, f, oW, oX, oY, oZ, iM, cz, iN, o0, o1, o2 int32
	var o3, iO, o4, o5, o6, o7, o8, o9, pa, pb, cA, iP, eD, pc, iQ, pd int32
	var pe, pf, iR, eE, pg, ph, pi, iS, eF, A, eG, eH, iT, iU, iV, iW int32
	var iX, cB, pj, iY, eI, iZ, i0, i1, i2, i3, i4, cC, i5, pk, pl, pm int32
	var pn, eJ, i6, po, eK, pp, pq, pr, ps, i7, eL, pt, E, pu, i8, eM int32
	var bb, i9, pv, pw, ja, jb, jc, eN, px, jd, eO, eP, eQ, py, cD, je int32
	var jf, jg, P, eR, pz, jh, eS, eT, eU, pA, cE, ji, jj, jk, Q, eV int32
	var pB, jl, eW, eX, eY, pC, cF, jm, jn, jo, R, eZ, pD, jp, e0, e1 int32
	var e2, pE, cG, jq, jr, js, bc, pF, e3, aC, pG, pH, pI, jt, e4, ju int32
	var aD, cH, cI, jv, pJ, e5, jw, jx, jy, jz, jA, pK, pL, pM, jB, e6 int32
	var pN, pO, pP, jC, e7, jD, D, pQ, jE, pR, b, c, e8, pS, jF, jG int32
	var cJ, e9, jH, fa, ae, jI, fb, B, jJ, cK, cL, pT, pU, pV, F, pW int32
	var pX, pY, pZ, p0, p1, p2, jK, jL, jM, jN, p3, aE, fc, p4, jO, jP int32
	var jQ, jR, p5, af, fd, jS, p6, p7, p8, p9, jT, bd, qa, qb, qc, qd int32
	var jU, qe, fe, cM, z, qf, qg, qh, qi, qj, qk, ql, jV, qm, ff, be int32
	var S, bf, qn, qo, qp, qq, qr, qs, jW, qt, fg, cN, jX, qu, jY, qv int32
	var qw, aF, bg, qx, qy, qz, qA, qB, aG, qC, qD, aH, bh, qE, qF, qG int32
	var qH, qI, aI, qJ, qK, cO, bi, cP, qL, qM, fh, fi, bj, cQ, cR, fj int32
	var jZ, j0, j1, fk, fl, bk, cS, cT, fm, j2, j3, j4, fn, fo, bl, cU int32
	var cV, fp, j5, j6, j7, aJ, j8, j9, qN, bm, qO, qP, qQ, qR, ka, qS int32
	var fq, cW, ag, qT, qU, qV, qW, qX, qY, kb, qZ, fr, cX, fs, T, q0 int32
	var q1, q2, q3, q4, q5, ah, kc, q6, aK, ai, ft, kd, cY, ke, fu, bn int32
	var bo, aj, bp, aL, aM, cZ, kf, kg, kh, fv, ki, kj, c0, fw, fx, fy int32
	var fz, kk, fA, c1, fB, c2, fC, kl, km, bq, kn, c3, q7, ko, kp, q8 int32
	var br, kq, kr, fD, fE, fF, ks, kt, ku, c4, kv, q9, ra, kw, rb, aN int32
	var ak, fG, kx, c5, ky, fH, bs, bt, al, bu, aO, aP, c6, kz, kA, kB int32
	var fI, kC, kD, c7, fJ, fK, fL, fM, kE, fN, c8, fO, c9, fP, kF, kG int32
	var bv, kH, da, rc, kI, kJ, rd, bw, kK, kL, fQ, fR, fS, kM, kN, kO int32
	var db, kP, re, rf, dc, rg, rh, ri, rj, kQ, G, am, rk, rl, rm, bx int32
	var rn, ro, rp, dd, de, kR, kS, aQ, fT, rq, rr, rs, fU, kT, kU, rt int32
	var ru, kV, rv, rw, rx, ry, kW, kX, kY, kZ, rz, fV, rA, k0, rB, rC int32
	var fW, rD, fX, df, k1, t, v, k2, rE, rF, rG, k, e, l, rH, fY int32
	var rI, rJ, rK, rL, rM, rN, by int32
	var rO, rP, rQ, rR, rS, rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2, fZ int64
	var r3, r4, r5, r6, r7, r8, r9, sa, sb, sc, sd, se, sf, sg, sh, f0 int64
	var k3, k4, si, k5, sj, sk, k6, k7, k8, sl, sm, k9, la, lb, lc, ld int64
	var le, lf, lg, lh, li, lj, lk, bz, sn, so, dg, ll, f1, lm, ln, lo int64
	var lp, sp, sq, sr, ss, lq, st int64
	_, _, _, _, _, _, _, _, _, _ = ot, oK, o2, o4, o6, o8, pa, pG, pN, rn
	bA = 0
	g = Fn28044(m, 752)
	a = m.M
	if g == bA {
		d = bA
		goto ae
	}
	H = 0
	base.MemoryFill(m, g, H, int32(752))
	*(*int32)(unsafe.Add(a, uint32(g)+276)) = H
	*(*int64)(unsafe.Add(a, uint32(g)+256)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+236)) = 18292
	*(*int32)(unsafe.Add(a, uint32(g)+228)) = 18293
	*(*int32)(unsafe.Add(a, uint32(g)+700)) = 4096
	*(*int64)(unsafe.Add(a, uint32(g)+592)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+588)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(g)+584)) = H
	*(*uint16)(unsafe.Add(a, uint32(g)+274)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(g)+264)) = H
	*(*int64)(unsafe.Add(a, uint32(g)+600)) = 4294967297
	f2 = -1
	*(*int32)(unsafe.Add(a, uint32(g)+512)) = f2
	*(*int32)(unsafe.Add(a, uint32(g)+332)) = f2
	bB = 16384
	*(*int32)(unsafe.Add(a, uint32(g)+636)) = bB
	*(*int32)(unsafe.Add(a, uint32(g)+220)) = H
	lr = Fn28044(m, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+656)) = bB
	*(*int32)(unsafe.Add(a, uint32(g)+632)) = lr
	ls = Fn28044(m, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+676)) = 32
	*(*int32)(unsafe.Add(a, uint32(g)+652)) = ls
	dh = 256
	lt = Fn28044(m, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+672)) = lt
	bC = g + 724
	di = Fn28044(m, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC))) = di
	if di == H {
		goto bA
	}
	lu = 0
	*(*uint8)(unsafe.Add(a, uint32(di))) = uint8(lu)
	f3 = dh
bB:
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = f3
	bD = g + 740
	f4 = 256
	dj = Fn28044(m, f4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bD))) = dj
	if dj == 0 {
		goto bC
	}
	lv = 0
	*(*uint8)(unsafe.Add(a, uint32(dj))) = uint8(lv)
	f5 = f4
bD:
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = f5
	lw = *(*int32)(unsafe.Add(a, uint32(g)+632))
	if lw == 0 {
		goto q
	}
	lx = *(*int32)(unsafe.Add(a, uint32(g)+652))
	if lx == 0 {
		goto q
	}
	ly = *(*int32)(unsafe.Add(a, uint32(g)+672))
	if ly == 0 {
		goto q
	}
	lz = *(*int32)(unsafe.Add(a, uint32(g)+732))
	if lz == 0 {
		goto q
	}
	lA = *(*int32)(unsafe.Add(a, uint32(g)+748))
	if lA == 0 {
		goto q
	}
	d = g
ae:
	if d == 0 {
		by = d
		goto r
	}
	j = d + 724
	lC = m.G0
	h = lC - 96
	m.G0 = h
	f6 = 24331964
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if f7 == 0 {
		goto bE
	}
	dk = l0 + 1
	an = f6
	dl = 12
	aR = f7
bF:
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if aR != f8 {
		bE = an
		bF = aR
		goto L
	}
	if f8 == 0 {
		bE = an
		bF = aR
		goto L
	}
	if dl == 0 {
		bE = an
		bF = aR
		goto L
	}
	dm = 1
	f9 = an + dm
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	if ga != 0 {
		dk = dk + dm
		an = f9
		dl = dl - dm
		aR = ga
		goto bF
	}
	bE = f9
	bF = 0
L:
	gb = bE
	gc = bF
bG:
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(gb))))
	if gc-lD != 0 {
		goto bH
	}
bI:
	w = Fn28044(m, 1428)
	a = m.M
	if w != 0 {
		goto bJ
	}
	hs = 0
	Fn27233(m, j, 8397351, hs)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	y = hs
s:
	m.G0 = h + 96
	if y != 0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = 1
	d0 = 0
af:
	if d0 == 0 {
		by = d
		goto r
	}
	d1 = 0
	n0 = m.G0
	i = n0 - 1440
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(d)+308)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if d2 == d1 {
		goto ag
	}
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	if hY == 0 {
		goto ag
	}
	hZ = 1
	d3 = d2 + hZ
	h0 = hY
	cj = hZ
bL:
	h1 = h0 & 255
	if h1 != 44 {
		goto bM
	}
	h2 = cj + 1
bN:
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	d3 = d3 + 1
	h0 = n1
	cj = h2
	goto bL
r:
	return by
bA:
	*(*int32)(unsafe.Add(a, uint32(bC))) = 24332176
	f3 = 0
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(bD))) = 24332176
	f5 = 0
	goto bD
q:
	Fn27115(m, g)
	a = m.M
	lB = m.ExcPending
	if lB == 0 {
		d = 0
		goto ae
	}
a:
	return 0
M:
	y = 0
	goto s
C:
	Fn28045(m, w)
	a = m.M
	goto M
d:
	dW = h + 84
	hQ = *(*int32)(unsafe.Add(a, uint32(dW)))
	if hQ != 24332176 {
		goto bO
	}
bP:
	*(*int64)(unsafe.Add(a, uint32(dW)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(dW))) = 24332176
	dX = h + 72
	hR = *(*int32)(unsafe.Add(a, uint32(dX)))
	if hR != 24332176 {
		goto bQ
	}
bR:
	*(*int64)(unsafe.Add(a, uint32(dX)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(dX))) = 24332176
	Fn28045(m, x)
	a = m.M
	nN = *(*int32)(unsafe.Add(a, uint32(w)))
	if nN == 0 {
		goto C
	}
	cd = w + 28
bS:
	nO = *(*int32)(unsafe.Add(a, uint32(cd-16)))
	Fn28045(m, nO)
	a = m.M
	nP = *(*int32)(unsafe.Add(a, uint32(cd)))
	if nP != 0 {
		cd = cd + 28
		goto bS
	}
	goto C
bT:
	u = Fn28044(m, 1428)
	a = m.M
	if u != 0 {
		goto bU
	}
	Fn27233(m, j, 8397351, 0)
	a = m.M
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	y = bA
	goto s
bE:
	gb = f6
	gc = 0
	goto bG
bH:
	gd = 24331978
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ge == 0 {
		goto bV
	}
	dn = l0 + 1
	ao = gd
	do = 10
	aS = ge
bW:
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if aS != gf {
		bG = ao
		bH = aS
		goto N
	}
	if gf == 0 {
		bG = ao
		bH = aS
		goto N
	}
	if do == 0 {
		bG = ao
		bH = aS
		goto N
	}
	dp = 1
	gg = ao + dp
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	if gh != 0 {
		dn = dn + dp
		ao = gg
		do = do - dp
		aS = gh
		goto bW
	}
	bG = gg
	bH = 0
N:
	gi = bG
	gj = bH
bX:
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	if gj-lE != 0 {
		goto bT
	}
	goto bI
bV:
	gi = gd
	gj = 0
	goto bX
bJ:
	o = w
	p = 25521504
bY:
	lF = *(*int32)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = lF
	rO = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(o))) = rQ
	rR = *(*int64)(unsafe.Add(a, uint32(p+40)))
	*(*int64)(unsafe.Add(a, uint32(o+28))) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(p+48)))
	*(*int64)(unsafe.Add(a, uint32(o+36))) = rS
	gk = 56
	rT = *(*int64)(unsafe.Add(a, uint32(p+gk)))
	*(*int64)(unsafe.Add(a, uint32(o+44))) = rT
	gl = -64
	lG = *(*int32)(unsafe.Add(a, uint32(p-gl)))
	*(*int32)(unsafe.Add(a, uint32(o+52))) = lG
	gm = 80
	rU = *(*int64)(unsafe.Add(a, uint32(p+gm)))
	*(*int64)(unsafe.Add(a, uint32(o+gk))) = rU
	rV = *(*int64)(unsafe.Add(a, uint32(p+88)))
	*(*int64)(unsafe.Add(a, uint32(o-gl))) = rV
	rW = *(*int64)(unsafe.Add(a, uint32(p+96)))
	*(*int64)(unsafe.Add(a, uint32(o+72))) = rW
	lH = *(*int32)(unsafe.Add(a, uint32(p+104)))
	*(*int32)(unsafe.Add(a, uint32(o+gm))) = lH
	lI = *(*int32)(unsafe.Add(a, uint32(p+144)))
	*(*int32)(unsafe.Add(a, uint32(o+108))) = lI
	gn = 136
	rX = *(*int64)(unsafe.Add(a, uint32(p+gn)))
	*(*int64)(unsafe.Add(a, uint32(o+100))) = rX
	gp = 128
	rY = *(*int64)(unsafe.Add(a, uint32(p+gp)))
	*(*int64)(unsafe.Add(a, uint32(o+92))) = rY
	gq = 120
	rZ = *(*int64)(unsafe.Add(a, uint32(p+gq)))
	*(*int64)(unsafe.Add(a, uint32(o+84))) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(p+160)))
	*(*int64)(unsafe.Add(a, uint32(o+112))) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(p+168)))
	*(*int64)(unsafe.Add(a, uint32(o+gq))) = r1
	r2 = *(*int64)(unsafe.Add(a, uint32(p+176)))
	*(*int64)(unsafe.Add(a, uint32(o+gp))) = r2
	lJ = *(*int32)(unsafe.Add(a, uint32(p+184)))
	*(*int32)(unsafe.Add(a, uint32(o+gn))) = lJ
	aT = o + 140
	gr = p + 200
	lK = *(*int32)(unsafe.Add(a, uint32(gr)))
	if lK != 0 {
		o = aT
		p = gr
		goto bY
	}
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(aT)+24)) = gs
	fZ = 0
	*(*int64)(unsafe.Add(a, uint32(aT)+16)) = fZ
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = fZ
	*(*int64)(unsafe.Add(a, uint32(aT))) = fZ
	bI = h + 84
	gt = 256
	dq = Fn28044(m, gt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI))) = dq
	if dq == gs {
		goto bZ
	}
	lL = 0
	*(*uint8)(unsafe.Add(a, uint32(dq))) = uint8(lL)
	gu = gt
b0:
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = gu
	bJ = h + 72
	gv = 256
	dr = Fn28044(m, gv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dr
	if dr == 0 {
		goto b1
	}
	lM = 0
	*(*uint8)(unsafe.Add(a, uint32(dr))) = uint8(lM)
	gw = gv
b2:
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = gw
	lN = *(*int32)(unsafe.Add(a, uint32(h)+92))
	if lN != 0 {
		goto b3
	}
b4:
	Fn27233(m, j, 8397351, 0)
	a = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	x = bA
	goto d
bZ:
	*(*int32)(unsafe.Add(a, uint32(bI))) = 24332176
	gu = 0
	goto b0
b1:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 24332176
	gw = 0
	goto b2
b5:
	lQ = Fn28022(m, l0)
	a = m.M
	ds = lQ + 1
	s = Fn28044(m, ds)
	a = m.M
	if s == 0 {
		goto ah
	}
	if ds == 0 {
		goto ah
	}
	base.MemoryCopy(m, s, l0, ds)
ah:
	if s == 0 {
		goto b6
	}
	gy = 24331964
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if gz == 0 {
		goto b7
	}
	dt = l0 + 1
	ap = gy
	du = 12
	aU = gz
b8:
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if aU != gA {
		bK = ap
		bL = aU
		goto O
	}
	if gA == 0 {
		bK = ap
		bL = aU
		goto O
	}
	if du == 0 {
		bK = ap
		bL = aU
		goto O
	}
	dv = 1
	gB = ap + dv
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	if gC != 0 {
		dt = dt + dv
		ap = gB
		du = du - dv
		aU = gC
		goto b8
	}
	bK = gB
	bL = 0
O:
	gD = bK
	gE = bL
b9:
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(gD))))
	if gE-lS == 0 {
		dz = 13
		goto ai
	}
	gF = 24331978
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if gG == 0 {
		goto ca
	}
	dw = l0 + 1
	aq = gF
	dx = 10
	aV = gG
cb:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if aV != gH {
		bM = aq
		bN = aV
		goto P
	}
	if gH == 0 {
		bM = aq
		bN = aV
		goto P
	}
	if dx == 0 {
		bM = aq
		bN = aV
		goto P
	}
	dy = 1
	gI = aq + dy
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	if gJ != 0 {
		dw = dw + dy
		aq = gI
		dx = dx - dy
		aV = gJ
		goto cb
	}
	bM = gI
	bN = 0
P:
	gK = bM
	gL = bN
cc:
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(gK))))
	if gL-lT == 0 {
		dz = 11
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = l0
	Fn27233(m, j, 9283245, h+48)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	x = s
	goto d
b3:
	lO = *(*int32)(unsafe.Add(a, uint32(h)+80))
	if lO != 0 {
		goto b5
	}
	goto b4
b6:
	gx = 0
	Fn27233(m, j, 8397351, gx)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	x = gx
	goto d
ai:
	aW = dz + s
	dA = aW
cd:
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	switch gM - 47 {
	case 0:
		dC = aW
		goto aj
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
		goto ak
	case 17:
		goto ce
	default:
	}
	if gM != 0 {
		goto ak
	}
	dC = aW
aj:
	I = dC
cf:
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if gR == 91 {
		goto cg
	}
	bP = I
	bQ = gR
ch:
	gY = bQ & 255
	gZ = gY - 44
	if int32(1)<<(uint(gZ)%32)&540681 != 0 {
		goto ci
	}
	g0 = 0
cj:
	if g0 != 0 {
		aZ = I
		ar = bP
		a0 = bQ
		goto D
	}
	if gY == 0 {
		aZ = I
		ar = bP
		a0 = bQ
		goto D
	}
	g1 = bP + 1
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(g1))))
	bP = g1
	bQ = l6
	goto ch
b7:
	gD = gy
	gE = 0
	goto b9
ca:
	gK = gF
	gL = 0
	goto cc
ak:
	dA = dA + 1
	goto cd
ce:
	U = dz + s + 1
ck:
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(U-1))))
	switch gN - 58 {
	case 0, 6:
		goto cl
	default:
	}
	U = U + 1
	goto ck
cl:
	gO = U - 1
	lV = 0
	*(*uint8)(unsafe.Add(a, uint32(gO))) = uint8(lV)
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if lW != 0 {
		goto cm
	}
cn:
	if gN != 58 {
		dB = gO
		goto al
	}
	gP = U - 2
co:
	aX = gP + 1
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if lZ != 64 {
		gP = aX
		goto co
	}
	gQ = 0
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(gQ)
	l1 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if l1 == gQ {
		dB = aX
		goto al
	}
	l2 = Fn27130(m, w, 8878296, U, j, 1)
	a = m.M
	l3 = m.ExcPending
	if l3 != 0 {
		goto a
	}
	if l2 == 0 {
		x = s
		goto d
	}
	dB = aX
al:
	dC = dB + 1
	goto aj
cm:
	lX = Fn27130(m, w, 8602770, aW, j, 1)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	if lX == 0 {
		x = s
		goto d
	}
	goto cn
cp:
	mB = *(*int32)(unsafe.Add(a, uint32(h)+92))
	if mB == 0 {
		x = s
		goto d
	}
	mC = *(*int32)(unsafe.Add(a, uint32(h)+80))
	if mC == 0 {
		x = s
		goto d
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(h)+84))
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(g8))))
	if mD != 0 {
		goto cq
	}
cr:
	g9 = *(*int32)(unsafe.Add(a, uint32(h)+72))
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(g9))))
	if mG != 0 {
		goto cs
	}
ct:
	ha = a3 & 255
	if ha == 0 {
		bU = a2
		bV = a3
		goto E
	}
	if ha == 63 {
		bU = a2
		bV = a3
		goto E
	}
	dG = a2 + 1
	aw = dG
cu:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if bT == 0 {
		goto am
	}
	if bT == 63 {
		goto am
	}
	aw = aw + 1
	goto cu
D:
	l9 = 0
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(l9)
	as = h + 84
	bR = Fn28022(m, aZ)
	a = m.M
	ma = Fn27257(m, as, bR)
	a = m.M
	if ma != 0 {
		goto cv
	}
cw:
	if a0&255 == 58 {
		goto cx
	}
	a2 = ar
	a3 = a0
cy:
	if a3&255 == 44 {
		goto cz
	}
	goto cp
an:
	if gW == 0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = l0
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = bO
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = I - s + aY + 3
	Fn27233(m, j, 9283435, h+32)
	a = m.M
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	x = s
	goto d
cB:
	*(*int32)(unsafe.Add(a, uint32(h))) = l0
	Fn27233(m, j, 9283349, h)
	a = m.M
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	x = s
	goto d
cg:
	gS = I + 1
	aY = 0
cC:
	gT = aY + I
	gU = gT + 1
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(gU))))
	if gV == 0 {
		goto cB
	}
	if gV != 93 {
		goto cD
	}
	if aY == 0 {
		goto cE
	}
	l5 = 0
	*(*uint8)(unsafe.Add(a, uint32(gU))) = uint8(l5)
	dD = gT + 2
	bO = int32(*(*int8)(unsafe.Add(a, uint32(dD))))
	gW = bO & 255
	gX = gW - 44
	if 19 < uint32(gX) {
		goto an
	}
	if int32(1)<<(uint(gX)%32)&540681 == 0 {
		goto an
	}
	aZ = gS
	ar = dD
	a0 = bO
	goto D
cD:
	aY = aY + 1
	goto cC
cE:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = l0
	Fn27233(m, j, 9283301, h+16)
	a = m.M
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	x = s
	goto d
ci:
	g0 = base.B2i32(uint32(gZ) <= 19)
	goto cj
cA:
	aZ = gS
	ar = dD
	a0 = bO
	goto D
cv:
	if bR != 0 {
		goto cF
	}
cG:
	md = *(*int32)(unsafe.Add(a, uint32(as)+4))
	g2 = md + bR
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = g2
	me = *(*int32)(unsafe.Add(a, uint32(as)))
	mf = 0
	*(*uint8)(unsafe.Add(a, uint32(me+g2))) = uint8(mf)
	goto cw
cF:
	mb = *(*int32)(unsafe.Add(a, uint32(as)))
	mc = *(*int32)(unsafe.Add(a, uint32(as)+4))
	base.MemoryCopy(m, mb+mc, aZ, bR)
	goto cG
cx:
	dE = ar + 1
	a1 = dE
cH:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	g3 = dF - 44
	if int32(1)<<(uint(g3)%32)&524297 != 0 {
		goto cI
	}
	g4 = 0
cJ:
	if g4 != 0 {
		goto ao
	}
	if dF == 0 {
		goto ao
	}
	a1 = a1 + 1
	goto cH
cK:
	mg = 0
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(mg)
	at = h + 72
	bS = Fn28022(m, dE)
	a = m.M
	mh = Fn27257(m, at, bS)
	a = m.M
	if mh != 0 {
		goto cL
	}
cM:
	a2 = a1
	a3 = dF
	goto cy
ao:
	goto cK
cI:
	g4 = base.B2i32(uint32(g3) <= 19)
	goto cJ
cL:
	if bS != 0 {
		goto cN
	}
cO:
	mk = *(*int32)(unsafe.Add(a, uint32(at)+4))
	g5 = mk + bS
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = g5
	ml = *(*int32)(unsafe.Add(a, uint32(at)))
	mm = 0
	*(*uint8)(unsafe.Add(a, uint32(ml+g5))) = uint8(mm)
	goto cM
cN:
	mi = *(*int32)(unsafe.Add(a, uint32(at)))
	mj = *(*int32)(unsafe.Add(a, uint32(at)+4))
	base.MemoryCopy(m, mi+mj, dE, bS)
	goto cO
cz:
	au = h + 84
	mn = 44
	mo = Fn27257(m, au, 1)
	a = m.M
	if mo != 0 {
		goto cP
	}
cQ:
	av = h + 72
	mu = 44
	mv = Fn27257(m, av, 1)
	a = m.M
	if mv != 0 {
		goto cR
	}
cS:
	I = a2 + 1
	goto cf
cP:
	mp = *(*int32)(unsafe.Add(a, uint32(au)))
	mq = *(*int32)(unsafe.Add(a, uint32(au)+4))
	*(*uint8)(unsafe.Add(a, uint32(mp+mq))) = uint8(mn)
	mr = *(*int32)(unsafe.Add(a, uint32(au)+4))
	g6 = mr + 1
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = g6
	ms = *(*int32)(unsafe.Add(a, uint32(au)))
	mt = 0
	*(*uint8)(unsafe.Add(a, uint32(ms+g6))) = uint8(mt)
	goto cQ
cR:
	mw = *(*int32)(unsafe.Add(a, uint32(av)))
	mx = *(*int32)(unsafe.Add(a, uint32(av)+4))
	*(*uint8)(unsafe.Add(a, uint32(mw+mx))) = uint8(mu)
	my = *(*int32)(unsafe.Add(a, uint32(av)+4))
	g7 = my + 1
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = g7
	mz = *(*int32)(unsafe.Add(a, uint32(av)))
	mA = 0
	*(*uint8)(unsafe.Add(a, uint32(mz+g7))) = uint8(mA)
	goto cS
cq:
	mE = Fn27130(m, w, 8439155, g8, j, 1)
	a = m.M
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	if mE == 0 {
		x = s
		goto d
	}
	goto cr
cs:
	mH = Fn27130(m, w, 8448339, g9, j, 1)
	a = m.M
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	if mH == 0 {
		x = s
		goto d
	}
	goto ct
E:
	if bV&255 != 0 {
		goto cT
	}
cU:
	dO = h + 84
	hq = *(*int32)(unsafe.Add(a, uint32(dO)))
	if hq != 24332176 {
		goto cV
	}
cW:
	*(*int64)(unsafe.Add(a, uint32(dO)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(dO))) = 24332176
	dP = h + 72
	hr = *(*int32)(unsafe.Add(a, uint32(dP)))
	if hr != 24332176 {
		goto cX
	}
cY:
	*(*int64)(unsafe.Add(a, uint32(dP)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(dP))) = 24332176
	Fn28045(m, s)
	a = m.M
	m6 = Fn27111(m, w, j)
	a = m.M
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	if m6 != 0 {
		y = w
		goto s
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if m8 == 0 {
		goto C
	}
	b0 = w + 28
cZ:
	m9 = *(*int32)(unsafe.Add(a, uint32(b0-16)))
	Fn28045(m, m9)
	a = m.M
	na = *(*int32)(unsafe.Add(a, uint32(b0)))
	if na != 0 {
		b0 = b0 + 28
		goto cZ
	}
	goto C
c0:
	hb = 0
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(hb)
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	if mJ == hb {
		bU = aw
		bV = bT
		goto E
	}
	mK = Fn27130(m, w, 8824562, dG, j, 1)
	a = m.M
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	if mK == 0 {
		x = s
		goto d
	}
	bU = aw
	bV = bT
	goto E
am:
	goto c0
cT:
	mM = m.G0
	J = mM - 48
	m.G0 = J
	hc = bU + 1
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(hc))))
	if hd == 0 {
		goto c1
	}
	a4 = hc
	he = hd
c2:
	bW = 0
	K = a4
	dH = he
ap:
	dI = dH & 255
	if dI != 61 {
		goto c3
	}
	if bW != 0 {
		goto c4
	}
	mQ = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(mQ)
	dK = K + 1
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	bW = dK
	K = dK
	dH = mR
	goto ap
h:
	m.G0 = J + 48
	if L == 0 {
		x = s
		goto d
	}
	goto cU
c1:
	L = 1
	goto h
c5:
	L = hh
	goto h
c6:
	V = Fn27131(m, a4, j)
	a = m.M
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	hg = 0
	hh = base.B2i32(V != hg)
	if V == hg {
		L = hh
		goto h
	}
	a5 = Fn27131(m, bW, j)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	if a5 == 0 {
		goto c7
	}
	hi = 1
	mV = Fn28015(m, V, 8703260)
	a = m.M
	if mV != 0 {
		W = V
		ax = a5
		bX = hi
		goto aq
	}
	mW = Fn28015(m, a5, 8780740)
	a = m.M
	if mW != 0 {
		W = V
		ax = a5
		bX = hi
		goto aq
	}
	Fn28045(m, V)
	a = m.M
	Fn28045(m, a5)
	a = m.M
	W = 8852528
	ax = 8807194
	bX = 0
aq:
	mX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	mY = Fn28015(m, W, 8703221)
	a = m.M
	if mY == 0 {
		goto c8
	}
	hk = W
	dL = ax
c9:
	hl = *(*int32)(unsafe.Add(a, uint32(w)))
	if hl == 0 {
		goto ar
	}
	bY = w + 28
	hm = hl
da:
	m0 = Fn28015(m, hm, hk)
	a = m.M
	if m0 != 0 {
		goto db
	}
	m1 = Fn28022(m, dL)
	a = m.M
	dM = m1 + 1
	bZ = Fn28044(m, dM)
	a = m.M
	if bZ == 0 {
		goto as
	}
	if dM == 0 {
		goto as
	}
	base.MemoryCopy(m, bZ, dL, dM)
as:
	if bZ != 0 {
		goto dc
	}
	Fn27233(m, j, 8397351, 0)
	a = m.M
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if m3 != mX {
		goto dd
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = W
	Fn27233(m, j, 9282975, J+32)
	a = m.M
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
dd:
	dN = 0
	if bX == dN {
		L = dN
		goto h
	}
	Fn28045(m, W)
	a = m.M
	Fn28045(m, ax)
	a = m.M
	L = dN
	goto h
de:
	hf = K + 1
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(hf))))
	K = hf
	dH = mS
	goto ap
c3:
	if dI != 0 {
		goto df
	}
	dJ = K
dg:
	if bW != 0 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = a4
	Fn27233(m, j, 9282855, J+16)
	a = m.M
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	L = 0
	goto h
df:
	if dI != 38 {
		goto de
	}
	mN = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(mN)
	dJ = K + 1
	goto dg
c4:
	*(*int32)(unsafe.Add(a, uint32(J))) = a4
	Fn27233(m, j, 9282916, J)
	a = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	L = 0
	goto h
c7:
	Fn28045(m, V)
	a = m.M
	L = 0
	goto h
c8:
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if mZ == 49 {
		goto dh
	}
	hj = 8610294
di:
	hk = 8852528
	dL = hj
	goto c9
dh:
	hj = 8807194
	goto di
dc:
	ho = bY - 16
	m5 = *(*int32)(unsafe.Add(a, uint32(ho)))
	Fn28045(m, m5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ho))) = bZ
	if bX != 0 {
		goto dj
	}
dk:
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(dJ))))
	if hp != 0 {
		a4 = dJ
		he = hp
		goto c2
	}
	goto c5
db:
	hn = *(*int32)(unsafe.Add(a, uint32(bY)))
	if hn != 0 {
		bY = bY + 28
		hm = hn
		goto da
	}
	goto ar
dj:
	Fn28045(m, W)
	a = m.M
	Fn28045(m, ax)
	a = m.M
	goto dk
cV:
	Fn28045(m, hq)
	a = m.M
	goto cW
cX:
	Fn28045(m, hr)
	a = m.M
	goto cY
bU:
	q = u
	r = 25521504
dl:
	nc = *(*int32)(unsafe.Add(a, uint32(r)+24))
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = nc
	r3 = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = r3
	r4 = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = r4
	r5 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(q))) = r5
	r6 = *(*int64)(unsafe.Add(a, uint32(r+40)))
	*(*int64)(unsafe.Add(a, uint32(q+28))) = r6
	r7 = *(*int64)(unsafe.Add(a, uint32(r+48)))
	*(*int64)(unsafe.Add(a, uint32(q+36))) = r7
	ht = 56
	r8 = *(*int64)(unsafe.Add(a, uint32(r+ht)))
	*(*int64)(unsafe.Add(a, uint32(q+44))) = r8
	hu = -64
	nd = *(*int32)(unsafe.Add(a, uint32(r-hu)))
	*(*int32)(unsafe.Add(a, uint32(q+52))) = nd
	hv = 80
	r9 = *(*int64)(unsafe.Add(a, uint32(r+hv)))
	*(*int64)(unsafe.Add(a, uint32(q+ht))) = r9
	sa = *(*int64)(unsafe.Add(a, uint32(r+88)))
	*(*int64)(unsafe.Add(a, uint32(q-hu))) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(r+96)))
	*(*int64)(unsafe.Add(a, uint32(q+72))) = sb
	ne = *(*int32)(unsafe.Add(a, uint32(r+104)))
	*(*int32)(unsafe.Add(a, uint32(q+hv))) = ne
	nf = *(*int32)(unsafe.Add(a, uint32(r+144)))
	*(*int32)(unsafe.Add(a, uint32(q+108))) = nf
	hw = 136
	sc = *(*int64)(unsafe.Add(a, uint32(r+hw)))
	*(*int64)(unsafe.Add(a, uint32(q+100))) = sc
	hx = 128
	sd = *(*int64)(unsafe.Add(a, uint32(r+hx)))
	*(*int64)(unsafe.Add(a, uint32(q+92))) = sd
	hy = 120
	se = *(*int64)(unsafe.Add(a, uint32(r+hy)))
	*(*int64)(unsafe.Add(a, uint32(q+84))) = se
	sf = *(*int64)(unsafe.Add(a, uint32(r+160)))
	*(*int64)(unsafe.Add(a, uint32(q+112))) = sf
	sg = *(*int64)(unsafe.Add(a, uint32(r+168)))
	*(*int64)(unsafe.Add(a, uint32(q+hy))) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(r+176)))
	*(*int64)(unsafe.Add(a, uint32(q+hx))) = sh
	ng = *(*int32)(unsafe.Add(a, uint32(r+184)))
	*(*int32)(unsafe.Add(a, uint32(q+hw))) = ng
	a6 = q + 140
	hz = r + 200
	nh = *(*int32)(unsafe.Add(a, uint32(hz)))
	if nh != 0 {
		q = a6
		r = hz
		goto dl
	}
	hA = 0
	*(*int32)(unsafe.Add(a, uint32(a6)+24)) = hA
	f0 = 0
	*(*int64)(unsafe.Add(a, uint32(a6)+16)) = f0
	*(*int64)(unsafe.Add(a, uint32(a6)+8)) = f0
	*(*int64)(unsafe.Add(a, uint32(a6))) = f0
	ni = Fn28022(m, l0)
	a = m.M
	dQ = ni + 1
	X = Fn28044(m, dQ)
	a = m.M
	if X == hA {
		goto at
	}
	if dQ == 0 {
		goto at
	}
	base.MemoryCopy(m, X, l0, dQ)
at:
	if X != 0 {
		goto dm
	}
	Fn27233(m, j, 8397351, 0)
	a = m.M
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if nJ == 0 {
		goto Q
	}
	cc = u + 28
dn:
	nK = *(*int32)(unsafe.Add(a, uint32(cc-16)))
	Fn28045(m, nK)
	a = m.M
	nL = *(*int32)(unsafe.Add(a, uint32(cc)))
	if nL != 0 {
		cc = cc + 28
		goto dn
	}
Q:
	Fn28045(m, u)
	a = m.M
	goto M
dm:
	N = X
au:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if base.B2i32(5 <= uint32(b1-9))&base.B2i32(b1 != 32) == 0 {
		goto do
	}
	if b1 == 0 {
		goto dp
	}
	dR = N + 1
	dS = b1
	b2 = N
dq:
	switch dS & 255 {
	case 0, 61:
		goto dr
	default:
	case 9, 10, 11, 12, 13, 32:
		goto ds
	}
	hB = 1
	hC = b2 + hB
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(hC))))
	dR = dR + hB
	dS = nk
	b2 = hC
	goto dq
F:
	Fn28045(m, u)
	a = m.M
	Fn28045(m, X)
	a = m.M
	goto M
dp:
	Fn28045(m, X)
	a = m.M
	nD = Fn27111(m, u, j)
	a = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	if nD != 0 {
		goto dt
	}
	nF = *(*int32)(unsafe.Add(a, uint32(u)))
	if nF == 0 {
		goto Q
	}
	cb = u + 28
du:
	nG = *(*int32)(unsafe.Add(a, uint32(cb-16)))
	Fn28045(m, nG)
	a = m.M
	nH = *(*int32)(unsafe.Add(a, uint32(cb)))
	if nH != 0 {
		cb = cb + 28
		goto du
	}
	goto Q
dv:
	nA = *(*int32)(unsafe.Add(a, uint32(u)))
	if nA == 0 {
		goto F
	}
	ca = u + 28
dw:
	nB = *(*int32)(unsafe.Add(a, uint32(ca-16)))
	Fn28045(m, nB)
	a = m.M
	nC = *(*int32)(unsafe.Add(a, uint32(ca)))
	if nC != 0 {
		ca = ca + 28
		goto dw
	}
	goto F
do:
	N = N + 1
	goto au
dx:
	np = 0
	*(*uint8)(unsafe.Add(a, uint32(dT))) = uint8(np)
	O = dT + 1
dy:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if uint32(dU-9) < 5 {
		goto av
	}
	switch dU - 32 {
	case 0:
		goto av
	default:
	case 7:
		goto dz
	}
	dV = dU
	b6 = O
	ay = O
dA:
	hE = dV & 255
	if hE != 92 {
		goto dB
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+1)))
	if hF == 0 {
		goto aw
	}
	hG = hF
	hH = 2
dC:
	*(*uint8)(unsafe.Add(a, uint32(b6))) = uint8(hG)
	hI = ay + hH
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(hI))))
	dV = nq
	b6 = b6 + 1
	ay = hI
	goto dA
ax:
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = N
	Fn27233(m, j, 8756541, h - -64)
	a = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	nm = *(*int32)(unsafe.Add(a, uint32(u)))
	if nm == 0 {
		goto F
	}
	b5 = u + 28
dD:
	nn = *(*int32)(unsafe.Add(a, uint32(b5-16)))
	Fn28045(m, nn)
	a = m.M
	no = *(*int32)(unsafe.Add(a, uint32(b5)))
	if no != 0 {
		b5 = b5 + 28
		goto dD
	}
	goto F
ay:
	if hD&255 == 61 {
		goto dx
	}
	goto ax
dr:
	dT = b2
	hD = dS
	goto ay
ds:
	nj = 0
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(nj)
	b3 = dR
dE:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if uint32(b4-9) < 5 {
		goto az
	}
	if b4 == 32 {
		goto az
	}
	if b4 != 0 {
		dT = b3
		hD = b4
		goto ay
	}
	goto ax
az:
	b3 = b3 + 1
	goto dE
aA:
	ny = Fn27130(m, u, N, O, j, 0)
	a = m.M
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	if ny != 0 {
		N = hP
		goto au
	}
	goto dv
dz:
	az = O + 1
	b7 = O
aB:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if b8 != 92 {
		goto dF
	}
	hL = az + 1
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(hL))))
	if hM == 0 {
		az = hL
		goto aB
	}
	hN = hM
	hO = 2
dG:
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(hN)
	az = az + hO
	b7 = b7 + 1
	goto aB
av:
	O = O + 1
	goto dy
aC:
	ns = 0
	*(*uint8)(unsafe.Add(a, uint32(b6))) = uint8(ns)
	hP = hJ
	goto aA
aw:
	hJ = ay + 1
	goto aC
dH:
	nr = 0
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(nr)
	goto aw
dB:
	switch hE {
	case 0:
		hJ = ay
		goto aC
	default:
		hG = dV
		hH = 1
		goto dC
	case 9, 10, 11, 12, 13, 32:
		goto dH
	}
dI:
	nx = 0
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(nx)
	hP = az + 1
	goto aA
dF:
	if b8 == 39 {
		goto dI
	}
	if b8 != 0 {
		hN = b8
		hO = 1
		goto dG
	}
	hK = 0
	Fn27233(m, j, 8756488, hK)
	a = m.M
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	nu = *(*int32)(unsafe.Add(a, uint32(u)))
	if nu != 0 {
		goto dJ
	}
dK:
	Fn28045(m, u)
	a = m.M
	Fn28045(m, X)
	a = m.M
	y = hK
	goto s
dJ:
	b9 = u + 28
dL:
	nv = *(*int32)(unsafe.Add(a, uint32(b9-16)))
	Fn28045(m, nv)
	a = m.M
	nw = *(*int32)(unsafe.Add(a, uint32(b9)))
	if nw != 0 {
		b9 = b9 + 28
		goto dL
	}
	goto dK
dt:
	y = u
	goto s
bO:
	Fn28045(m, hQ)
	a = m.M
	goto bP
bQ:
	Fn28045(m, hR)
	a = m.M
	goto bR
bK:
	ce = 25521504
	hS = 8873435
dM:
	k3 = *(*int64)(unsafe.Add(a, uint32(ce)+32))
	if k3 < 0 {
		goto G
	}
	hT = *(*int32)(unsafe.Add(a, uint32(y)))
	if hT == 0 {
		goto G
	}
	hU = hT
	cf = y + 28
dN:
	nQ = Fn28015(m, hU, hS)
	a = m.M
	if nQ != 0 {
		goto dO
	}
	dY = *(*int32)(unsafe.Add(a, uint32(cf-16)))
	if dY == 0 {
		goto G
	}
	hW = d + base.I32_wrap_i64(k3)
	nR = *(*int32)(unsafe.Add(a, uint32(hW)))
	Fn28045(m, nR)
	a = m.M
	nS = Fn28022(m, dY)
	a = m.M
	dZ = nS + 1
	cg = Fn28044(m, dZ)
	a = m.M
	if cg == 0 {
		goto aD
	}
	if dZ == 0 {
		goto aD
	}
	base.MemoryCopy(m, cg, dY, dZ)
aD:
	*(*int32)(unsafe.Add(a, uint32(hW))) = cg
	if cg == 0 {
		goto dP
	}
G:
	hX = *(*int32)(unsafe.Add(a, uint32(ce)+40))
	if hX != 0 {
		ce = ce + 40
		hS = hX
		goto dM
	}
	nT = *(*int32)(unsafe.Add(a, uint32(y)))
	if nT != 0 {
		goto dQ
	}
dR:
	Fn28045(m, y)
	a = m.M
	d0 = 1
	goto af
dP:
	Fn27228(m, d, 8397351, 0)
	a = m.M
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = 1
	nX = *(*int32)(unsafe.Add(a, uint32(y)))
	if nX != 0 {
		goto dS
	}
dT:
	Fn28045(m, y)
	a = m.M
	d0 = 0
	goto af
dO:
	hV = *(*int32)(unsafe.Add(a, uint32(cf)))
	if hV != 0 {
		hU = hV
		cf = cf + 28
		goto dN
	}
	goto G
dQ:
	ch = y + 28
dU:
	nU = *(*int32)(unsafe.Add(a, uint32(ch-16)))
	Fn28045(m, nU)
	a = m.M
	nV = *(*int32)(unsafe.Add(a, uint32(ch)))
	if nV != 0 {
		ch = ch + 28
		goto dU
	}
	goto dR
dS:
	ci = y + 28
dV:
	nY = *(*int32)(unsafe.Add(a, uint32(ci-16)))
	Fn28045(m, nY)
	a = m.M
	nZ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if nZ != 0 {
		ci = ci + 28
		goto dV
	}
	goto dT
H:
	*(*int32)(unsafe.Add(a, uint32(d)+304)) = Y
	h7 = 20
	h8 = 0
	if Y == h8 {
		a7 = h8
		goto aE
	}
	k4 = base.I64_extend_i32_u(Y) * base.I64_extend_i32_u(h7)
	h9 = base.I32_wrap_i64(k4)
	if uint32(Y|h7) < 65536 {
		a7 = h9
		goto aE
	}
	if base.I32_wrap_i64(int64(uint64(k4)>>32)) != 0 {
		goto dW
	}
	ia = h9
dX:
	a7 = ia
aE:
	a8 = Fn28044(m, a7)
	a = m.M
	if a8 == 0 {
		goto R
	}
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(a8-4))))
	if n3&3 == 0 {
		goto R
	}
	if a7 == 0 {
		goto R
	}
	base.MemoryFill(m, a8, int32(0), a7)
R:
	*(*int32)(unsafe.Add(a, uint32(d)+312)) = a8
	if a8 == 0 {
		t = d
		v = i
		goto c
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if d7 == 0 {
		goto t
	}
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	if n4 == 0 {
		goto t
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(d)+304))
	if n5 <= 0 {
		goto t
	}
	d8 = d1
	d9 = d7
dY:
	Z = 0
dZ:
	ib = Z + d9
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(ib))))
	if ea == 0 {
		goto aF
	}
	if ea == 44 {
		goto aF
	}
	Z = Z + 1
	goto dZ
ag:
	d4 = 1
	d5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d5 == 0 {
		Y = d4
		goto H
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	if h3 == 0 {
		Y = d4
		goto H
	}
	d6 = d5 + 1
	h4 = h3
	ck = d4
d0:
	h5 = h4 & 255
	if h5 != 44 {
		goto d1
	}
	h6 = ck + 1
d2:
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(d6))))
	d6 = d6 + 1
	h4 = n2
	ck = h6
	goto d0
bM:
	if h1 != 0 {
		h2 = cj
		goto bN
	}
	Y = cj
	goto H
d1:
	if h5 != 0 {
		h6 = ck
		goto d2
	}
	Y = ck
	goto H
dW:
	ia = -1
	goto dX
b:
	m.G0 = l + 1440
	if k == 0 {
		by = e
		goto r
	}
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+274)))
	if rH == 1 {
		goto d3
	}
d4:
	Fn27109(m, e, 1)
	a = m.M
	rN = m.ExcPending
	if rN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+256)) = 1
	by = e
	goto r
I:
	Fn28045(m, B)
	a = m.M
	k = 0
	e = b
	l = c
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = B
	Fn27228(m, b, 8870287, c+240)
	a = m.M
	rG = m.ExcPending
	if rG != 0 {
		goto a
	}
	goto I
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8514593
	Fn27228(m, b, 9283145, c - -64)
	a = m.M
	rF = m.ExcPending
	if rF != 0 {
		goto a
	}
	k = 0
	e = b
	l = c
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(t)+256)) = 1
	k2 = 0
	Fn27228(m, t, 8397351, k2)
	a = m.M
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
	k = k2
	e = t
	l = v
	goto b
t:
	eb = *(*int32)(unsafe.Add(a, uint32(d)))
	if eb == 0 {
		goto d6
	}
	ec = *(*int32)(unsafe.Add(a, uint32(d)+304))
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	if oc == 0 {
		ei = ec
		goto aG
	}
	if ec <= 0 {
		eg = ec
		goto S
	}
	ed = 0
	ee = eb
d7:
	aa = 0
d8:
	ig = aa + ee
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(ig))))
	if cm == 0 {
		goto aH
	}
	if cm == 44 {
		goto aH
	}
	aa = aa + 1
	goto d8
d9:
	cl = Fn28044(m, Z+1)
	a = m.M
	if cl != 0 {
		goto ea
	}
eb:
	ic = d8 * 20
	n7 = *(*int32)(unsafe.Add(a, uint32(d)+312))
	*(*int32)(unsafe.Add(a, uint32(ic+n7)+8)) = cl
	n8 = *(*int32)(unsafe.Add(a, uint32(d)+312))
	n9 = *(*int32)(unsafe.Add(a, uint32(n8+ic)+8))
	if n9 == 0 {
		t = d
		v = i
		goto c
	}
	if ea != 44 {
		goto t
	}
	id = 1
	ie = d8 + id
	oa = *(*int32)(unsafe.Add(a, uint32(d)+304))
	if ie < oa {
		d8 = ie
		d9 = ib + id
		goto dY
	}
	goto t
aF:
	goto d9
ea:
	if Z != 0 {
		goto ec
	}
ed:
	n6 = 0
	*(*uint8)(unsafe.Add(a, uint32(cl+Z))) = uint8(n6)
	goto eb
ec:
	base.MemoryCopy(m, cl, d9, Z)
	goto ed
aI:
	em = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if em == 0 {
		goto u
	}
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	if oo == 0 {
		goto u
	}
	if el <= 0 {
		er = el
		goto T
	}
	cs = 0
	en = em
ee:
	ab = 0
ef:
	it = ab + en
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(it))))
	if aA == 0 {
		goto aJ
	}
	if aA == 44 {
		goto aJ
	}
	ab = ab + 1
	goto ef
aK:
	il = 0
	ej = il
	im = il
eg:
	oj = *(*int32)(unsafe.Add(a, uint32(d)+312))
	a9 = oj + ej
	in = *(*int32)(unsafe.Add(a, uint32(a9+8)))
	if in == 0 {
		goto aL
	}
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(in))))
	if ok == 0 {
		goto aL
	}
	iq = 1
eh:
	*(*int32)(unsafe.Add(a, uint32(a9))) = iq
aM:
	ir = im + 1
	is = *(*int32)(unsafe.Add(a, uint32(d)+304))
	if ir < is {
		ej = ej + 20
		im = ir
		goto eg
	}
	el = is
	goto aI
aG:
	if ei <= 0 {
		el = ei
		goto aI
	}
	goto aK
d6:
	ob = *(*int32)(unsafe.Add(a, uint32(d)+304))
	ei = ob
	goto aG
S:
	ii = 1
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = ii
	oh = *(*int32)(unsafe.Add(a, uint32(d)))
	eh = oh
	cp = ii
ei:
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	if ij != 44 {
		goto ej
	}
	ik = cp + 1
ek:
	eh = eh + 1
	cp = ik
	goto ei
el:
	if cm == 44 {
		eg = co
		goto S
	}
	if ef == co {
		goto aK
	}
	eg = co
	goto S
em:
	cn = Fn28044(m, aa+1)
	a = m.M
	if cn != 0 {
		goto en
	}
eo:
	ih = ed * 20
	oe = *(*int32)(unsafe.Add(a, uint32(d)+312))
	*(*int32)(unsafe.Add(a, uint32(ih+oe)+4)) = cn
	of = *(*int32)(unsafe.Add(a, uint32(d)+312))
	og = *(*int32)(unsafe.Add(a, uint32(of+ih)+4))
	if og == 0 {
		t = d
		v = i
		goto c
	}
	ef = ed + 1
	co = *(*int32)(unsafe.Add(a, uint32(d)+304))
	if cm == 44 {
		goto ep
	}
eq:
	goto el
aH:
	goto em
en:
	if aa != 0 {
		goto er
	}
es:
	od = 0
	*(*uint8)(unsafe.Add(a, uint32(aa+cn))) = uint8(od)
	goto eo
er:
	base.MemoryCopy(m, cn, ee, aa)
	goto es
ep:
	if ef < co {
		ed = ef
		ee = ig + 1
		goto d7
	}
	goto eq
ej:
	if ij != 0 {
		ik = cp
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(i)+372)) = eg
	*(*int32)(unsafe.Add(a, uint32(i)+368)) = cp
	Fn27228(m, d, 8539123, i+368)
	a = m.M
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	k = 0
	e = d
	l = i
	goto b
aL:
	io = a9 + 4
	cq = *(*int32)(unsafe.Add(a, uint32(io)))
	if cq == 0 {
		goto aN
	}
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	if ol == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	om = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	switch om - 47 {
	case 0, 17:
		iq = 2
		goto eh
	default:
		goto aM
	}
aN:
	Fn28045(m, cq)
	a = m.M
	ip = 8627311
	on = Fn28022(m, ip)
	a = m.M
	ek = on + 1
	cr = Fn28044(m, ek)
	a = m.M
	if cr == 0 {
		goto aO
	}
	if ek == 0 {
		goto aO
	}
	base.MemoryCopy(m, cr, ip, ek)
aO:
	*(*int32)(unsafe.Add(a, uint32(a9))) = 2
	*(*int32)(unsafe.Add(a, uint32(io))) = cr
	if cr != 0 {
		goto aM
	}
	t = d
	v = i
	goto c
u:
	et = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if et != 0 {
		goto et
	}
eu:
	Fn28045(m, et)
	a = m.M
	iD = Fn27263(m, d+724)
	a = m.M
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = iD
	if iD != 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = 1
	k = 0
	e = d
	l = i
	goto b
T:
	iA = 1
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = iA
	oz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	es = oz
	cv = iA
ev:
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	if iB != 44 {
		goto ew
	}
	iC = cv + 1
ex:
	es = es + 1
	cv = iC
	goto ev
ey:
	ot = base.B2i32(aA == 44)
	if aA == 44 {
		goto aQ
	}
	if cs != 0 {
		goto aQ
	}
	if ba < 2 {
		goto u
	}
	ou = *(*int32)(unsafe.Add(a, uint32(d)+312))
	cu = 32
	iv = ou
	iw = 1
ez:
	ix = *(*int32)(unsafe.Add(a, uint32(iv)+12))
	ov = Fn28022(m, ix)
	a = m.M
	ep = ov + 1
	eq = Fn28044(m, ep)
	a = m.M
	if eq == 0 {
		goto aR
	}
	if ep == 0 {
		goto aR
	}
	base.MemoryCopy(m, eq, ix, ep)
aR:
	ow = *(*int32)(unsafe.Add(a, uint32(d)+312))
	*(*int32)(unsafe.Add(a, uint32(ow+cu))) = eq
	iy = *(*int32)(unsafe.Add(a, uint32(d)+312))
	ox = *(*int32)(unsafe.Add(a, uint32(iy+cu)))
	if ox == 0 {
		t = d
		v = i
		goto c
	}
	iz = iw + 1
	oy = *(*int32)(unsafe.Add(a, uint32(d)+304))
	if iz < oy {
		cu = cu + 20
		iv = iy
		iw = iz
		goto ez
	}
	goto u
eA:
	ct = Fn28044(m, ab+1)
	a = m.M
	if ct != 0 {
		goto eB
	}
eC:
	iu = cs * 20
	oq = *(*int32)(unsafe.Add(a, uint32(d)+312))
	*(*int32)(unsafe.Add(a, uint32(iu+oq)+12)) = ct
	or = *(*int32)(unsafe.Add(a, uint32(d)+312))
	os = *(*int32)(unsafe.Add(a, uint32(or+iu)+12))
	if os == 0 {
		t = d
		v = i
		goto c
	}
	eo = cs + 1
	ba = *(*int32)(unsafe.Add(a, uint32(d)+304))
	if aA == 44 {
		goto eD
	}
eE:
	goto ey
aJ:
	goto eA
eB:
	if ab != 0 {
		goto eF
	}
eG:
	op = 0
	*(*uint8)(unsafe.Add(a, uint32(ab+ct))) = uint8(op)
	goto eC
eF:
	base.MemoryCopy(m, ct, en, ab)
	goto eG
eD:
	if eo < ba {
		cs = eo
		en = it + 1
		goto ee
	}
	goto eE
aQ:
	if aA == 44 {
		er = ba
		goto T
	}
	if eo == ba {
		goto u
	}
	er = ba
	goto T
ew:
	if iB != 0 {
		iC = cv
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(i)+356)) = er
	*(*int32)(unsafe.Add(a, uint32(i)+352)) = cv
	Fn27228(m, d, 8499702, i+352)
	a = m.M
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
	k = 0
	e = d
	l = i
	goto b
aP:
	eu = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if eu != 0 {
		goto eH
	}
eI:
	Fn28045(m, eu)
	a = m.M
	iE = *(*int32)(unsafe.Add(a, uint32(d)+48))
	oE = Fn28022(m, iE)
	a = m.M
	ev = oE + 1
	cw = Fn28044(m, ev)
	a = m.M
	if cw == 0 {
		goto aS
	}
	if ev == 0 {
		goto aS
	}
	base.MemoryCopy(m, cw, iE, ev)
aS:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = cw
	if cw == 0 {
		t = d
		v = i
		goto c
	}
eJ:
	iF = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if iF != 0 {
		goto eK
	}
eL:
	iG = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if iG != 0 {
		goto eM
	}
eN:
	oH = Fn27121(m, i+400)
	a = m.M
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	if oH != 0 {
		goto eO
	}
eP:
	iH = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if iH == 0 {
		b = d
		c = i
		goto v
	}
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(iH))))
	if oM == 0 {
		b = d
		c = i
		goto v
	}
eQ:
	oN = *(*int32)(unsafe.Add(a, uint32(d)+304))
	if oN <= 0 {
		b = d
		c = i
		goto v
	}
	oO = *(*int32)(unsafe.Add(a, _consts[74]))
	ex = 0
	ac = d
	n = i
	iI = oO
eR:
	iJ = ex * 20
	oP = *(*int32)(unsafe.Add(a, uint32(ac)+312))
	ey = iJ + oP
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	if ez != 0 {
		goto eS
	}
eT:
	oR = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	ad = oR
eU:
	C = 0
	cx = *(*int32)(unsafe.Add(a, uint32(ac)+36))
	if cx == C {
		D = C
		goto e
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ac)+48))
	if cy == 0 {
		D = C
		goto e
	}
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	if oS == 0 {
		D = C
		goto e
	}
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if oT == 0 {
		D = C
		goto e
	}
	eA = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	eB = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	if ad == 0 {
		goto eV
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	switch iK - 47 {
	case 0, 17:
		goto eW
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
		aB = ad
		goto J
	default:
	}
	if iK != 0 {
		aB = ad
		goto J
	}
	aB = 8438768
J:
	if eB != 0 {
		goto eX
	}
eY:
	eC = 9193371
eZ:
	f = Fn27962(m, eA, 8623239)
	a = m.M
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	if f == 0 {
		D = C
		goto e
	}
	oX = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if oX < 0 {
		goto e0
	}
	oZ = Fn27949(m, f)
	a = m.M
	iM = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if oZ == 0 {
		cz = iM
		goto aT
	}
	Fn27950(m, f)
	a = m.M
	cz = iM
aT:
	if cz < 0 {
		goto e1
	}
	iN = cz
e2:
	o0 = Fn12044(m, iN, n+400)
	a = m.M
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	if o0 != 0 {
		goto e3
	}
	iO = *(*int32)(unsafe.Add(a, uint32(n)+424))
	if iO&61440 != 32768 {
		goto e4
	}
	if iO&63 != 0 {
		goto e5
	}
	cA = n + 1428
	iP = 256
	eD = Fn28044(m, iP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cA))) = eD
	if eD == 0 {
		goto e6
	}
	pc = 0
	*(*uint8)(unsafe.Add(a, uint32(eD))) = uint8(pc)
	iQ = iP
e7:
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(cA)+8)) = iQ
	pd = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if pd < 0 {
		goto e8
	}
	pf = Fn27949(m, f)
	a = m.M
	iR = *(*int32)(unsafe.Add(a, uint32(f)))
	if pf == 0 {
		eE = iR
		goto aU
	}
	Fn27950(m, f)
	a = m.M
	eE = iR
aU:
	if int32(uint32(eE)>>4)&1 != 0 {
		goto w
	}
e9:
	pg = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if pg < 0 {
		goto fa
	}
	pi = Fn27949(m, f)
	a = m.M
	iS = *(*int32)(unsafe.Add(a, uint32(f)))
	if pi == 0 {
		eF = iS
		goto aV
	}
	Fn27950(m, f)
	a = m.M
	eF = iS
aV:
	if int32(uint32(eF)>>5)&1 != 0 {
		goto w
	}
	A = n + 1428
	eG = 0
	if A == eG {
		cC = eG
		goto U
	}
	eH = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if eH == 0 {
		cC = eG
		goto U
	}
	iT = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if uint32(iT^2147483647) <= 128 {
		goto fb
	}
	iW = iT + 129
	if uint32(iW) <= uint32(eH) {
		cC = 1
		goto U
	}
	iX = eH
fc:
	cB = iX << 1
	if uint32(cB) < uint32(iW) {
		iX = cB
		goto fc
	}
	pj = *(*int32)(unsafe.Add(a, uint32(A)))
	iY = 2147483647
	if uint32(iY) <= uint32(cB) {
		goto fd
	}
	eI = cB
fe:
	iZ = Fn28047(m, pj, eI)
	a = m.M
	if iZ != 0 {
		goto ff
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if i0 != 24332176 {
		goto fg
	}
fh:
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = i1
	*(*int32)(unsafe.Add(a, uint32(A))) = 24332176
	i2 = i1
fi:
	i3 = i2
	i4 = 0
fj:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = i3
	cC = i4
U:
	if cC == 0 {
		goto w
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(n)+1432))
	pk = *(*int32)(unsafe.Add(a, uint32(n)+1428))
	pl = *(*int32)(unsafe.Add(a, uint32(n)+1436))
	pm = Fn27960(m, i5+pk, pl-i5, f)
	a = m.M
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	if pm == 0 {
		goto w
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(n)+1428))
	i6 = *(*int32)(unsafe.Add(a, uint32(n)+1432))
	po = Fn28022(m, eJ+i6)
	a = m.M
	eK = po + i6
	*(*int32)(unsafe.Add(a, uint32(n)+1432)) = eK
	if eK != 0 {
		goto fk
	}
fl:
	pq = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if pq < 0 {
		goto fm
	}
	ps = Fn27949(m, f)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if ps == 0 {
		eL = i7
		goto aW
	}
	Fn27950(m, f)
	a = m.M
	eL = i7
aW:
	if int32(uint32(eL)>>4)&1 == 0 {
		goto aX
	}
	pt = *(*int32)(unsafe.Add(a, uint32(n)+1428))
	E = pt
fn:
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if pu == 35 {
		goto j
	}
	i8 = 0
	eM = Fn28022(m, E)
	a = m.M
	if eM <= i8 {
		jb = eM
		goto fo
	}
	bb = eM
fp:
	i9 = E - 1 + bb
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(i9))))
	switch pv - 10 {
	case 0, 3:
		goto fq
	default:
		jb = bb
	}
fo:
	jc = jb
fr:
	if jc <= 0 {
		goto j
	}
	if E == 0 {
		goto k
	}
	if aB == 0 {
		goto k
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if eN == 0 {
		goto k
	}
	if eN != 42 {
		goto aY
	}
	px = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if px != 58 {
		goto aY
	}
	P = E + 2
aZ:
	if P == 0 {
		goto j
	}
	if P == 0 {
		goto l
	}
	if eC == 0 {
		goto l
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if eR == 0 {
		goto l
	}
	if eR != 42 {
		goto a0
	}
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	if pz != 58 {
		goto a0
	}
	Q = P + 2
a1:
	if Q == 0 {
		goto j
	}
	if Q == 0 {
		goto m
	}
	if cx == 0 {
		goto m
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if eV == 0 {
		goto m
	}
	if eV != 42 {
		goto a2
	}
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if pB != 58 {
		goto a2
	}
	R = Q + 2
a3:
	if R == 0 {
		goto j
	}
	if R == 0 {
		goto n
	}
	if cy == 0 {
		goto n
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if eZ == 0 {
		goto n
	}
	if eZ != 42 {
		goto a4
	}
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if pD != 58 {
		goto a4
	}
	bc = R + 2
a5:
	if bc == 0 {
		goto j
	}
	pF = Fn28022(m, bc)
	a = m.M
	e3 = pF + 1
	aC = Fn28044(m, e3)
	a = m.M
	if aC == 0 {
		goto a6
	}
	if e3 == 0 {
		goto a6
	}
	base.MemoryCopy(m, aC, bc, e3)
a6:
	pG = Fn27952(m, f)
	a = m.M
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
	pI = *(*int32)(unsafe.Add(a, uint32(n)+1428))
	jt = *(*int32)(unsafe.Add(a, uint32(n)+1436))
	if jt != 0 {
		goto fs
	}
ft:
	e4 = n + 1428
	ju = *(*int32)(unsafe.Add(a, uint32(e4)))
	if ju != 24332176 {
		goto fu
	}
fv:
	*(*int64)(unsafe.Add(a, uint32(e4)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e4))) = 24332176
	if aC == 0 {
		D = C
		goto e
	}
	aD = aC
	cH = aC
fw:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if cI != 92 {
		goto fx
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+1)))
	if e5 != 0 {
		goto fy
	}
	jw = aD
fz:
	if e5 != 0 {
		goto fA
	}
	jx = 92
fB:
	jy = jw
	jz = jx
fC:
	*(*uint8)(unsafe.Add(a, uint32(cH))) = uint8(jz)
	jA = 1
	aD = jy + jA
	cH = cH + jA
	goto fw
et:
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	if oB != 0 {
		goto aP
	}
	goto eu
eH:
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(eu))))
	if oD != 0 {
		goto eJ
	}
	goto eI
v:
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if e8 == 0 {
		goto x
	}
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(e8))))
	if pS == 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+492)) = 0
	jF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = jF
	jG = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+484)) = uint8(jG)
	cJ = b + 492
	si = *(*int64)(unsafe.Add(a, _consts[75]))
	e9 = e8
	jH = jG
	fa = jF
fD:
	ae = 0
fE:
	jI = ae + e9
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(jI))))
	if fb == 0 {
		goto a7
	}
	if fb == 44 {
		goto a7
	}
	ae = ae + 1
	goto fE
eK:
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(iF))))
	if oF != 0 {
		b = d
		c = i
		goto v
	}
	goto eL
eM:
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(iG))))
	if oG != 0 {
		goto eQ
	}
	goto eN
eO:
	oJ = *(*int32)(unsafe.Add(a, uint32(d)+56))
	Fn28045(m, oJ)
	a = m.M
	ew = Fn28044(m, 1024)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ew
	if ew == 0 {
		t = d
		v = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+340)) = 8512485
	*(*int32)(unsafe.Add(a, uint32(i)+336)) = i + 400
	oK = Fn27381(m, ew, 1024, 8562068, i+336)
	a = m.M
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	goto eP
fF:
	b = ac
	c = n
	goto v
eS:
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	if oQ != 0 {
		ad = ez
		goto eU
	}
	goto eT
e:
	pQ = *(*int32)(unsafe.Add(a, uint32(ac)+312))
	*(*int32)(unsafe.Add(a, uint32(pQ+iJ)+16)) = D
	jE = ex + 1
	pR = *(*int32)(unsafe.Add(a, uint32(ac)+304))
	if jE < pR {
		ex = jE
		goto eR
	}
	goto fF
eV:
	aB = 8438768
	goto J
eW:
	oU = Fn28015(m, ad, 8627311)
	a = m.M
	if oU != 0 {
		goto fG
	}
	iL = 8438768
fH:
	aB = iL
	goto J
fG:
	iL = ad
	goto fH
eX:
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(eB))))
	if oV != 0 {
		eC = eB
		goto eZ
	}
	goto eY
e0:
	oY = *(*int32)(unsafe.Add(a, uint32(f)+56))
	cz = oY
	goto aT
e1:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8
	iN = -1
	goto e2
e3:
	o2 = Fn27952(m, f)
	a = m.M
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	D = C
	goto e
e4:
	*(*int32)(unsafe.Add(a, uint32(n)+320)) = eA
	o4 = Fn27383(m, iI, 9322648, n+320)
	a = m.M
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	o6 = Fn27952(m, f)
	a = m.M
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	D = C
	goto e
e5:
	*(*int32)(unsafe.Add(a, uint32(n)+304)) = eA
	o8 = Fn27383(m, iI, 9307694, n+304)
	a = m.M
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	pa = Fn27952(m, f)
	a = m.M
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	D = C
	goto e
e6:
	*(*int32)(unsafe.Add(a, uint32(cA))) = 24332176
	iQ = 0
	goto e7
w:
	pN = Fn27952(m, f)
	a = m.M
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	pP = *(*int32)(unsafe.Add(a, uint32(n)+1428))
	jC = *(*int32)(unsafe.Add(a, uint32(n)+1436))
	if jC != 0 {
		goto fI
	}
fJ:
	e7 = n + 1428
	jD = *(*int32)(unsafe.Add(a, uint32(e7)))
	if jD != 24332176 {
		goto fK
	}
fL:
	*(*int64)(unsafe.Add(a, uint32(e7)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e7))) = 24332176
	D = C
	goto e
e8:
	pe = *(*int32)(unsafe.Add(a, uint32(f)))
	eE = pe
	goto aU
fa:
	ph = *(*int32)(unsafe.Add(a, uint32(f)))
	eF = ph
	goto aV
fb:
	iU = *(*int32)(unsafe.Add(a, uint32(A)))
	if iU != 24332176 {
		goto fM
	}
fN:
	iV = 0
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = iV
	*(*int32)(unsafe.Add(a, uint32(A))) = 24332176
	i2 = iV
	goto fi
fM:
	Fn28045(m, iU)
	a = m.M
	goto fN
fd:
	eI = iY
	goto fe
ff:
	*(*int32)(unsafe.Add(a, uint32(A))) = iZ
	i3 = eI
	i4 = 1
	goto fj
fg:
	Fn28045(m, i0)
	a = m.M
	goto fh
aX:
	pK = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if pK < 0 {
		goto fO
	}
	pM = Fn27949(m, f)
	a = m.M
	jB = *(*int32)(unsafe.Add(a, uint32(f)))
	if pM == 0 {
		e6 = jB
		goto a8
	}
	Fn27950(m, f)
	a = m.M
	e6 = jB
a8:
	if int32(uint32(e6)>>4)&1 == 0 {
		goto e9
	}
	goto w
fk:
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(eK+eJ-1))))
	if pp == 10 {
		E = eJ
		goto fn
	}
	goto fl
fm:
	pr = *(*int32)(unsafe.Add(a, uint32(f)))
	eL = pr
	goto aW
j:
	*(*int32)(unsafe.Add(a, uint32(n)+1432)) = 0
	goto aX
fP:
	jc = i8
	goto fr
fq:
	pw = 0
	*(*uint8)(unsafe.Add(a, uint32(i9))) = uint8(pw)
	ja = 1
	if ja < bb {
		bb = bb - ja
		goto fp
	}
	goto fP
k:
	P = 0
	goto aZ
aY:
	jd = E
	eO = aB
	eP = eN
fQ:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	py = base.B2i32(eP&255 == 92)
	cD = jd + py
	je = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	if je != 58 {
		goto a9
	}
	if eP&255 == 92 {
		goto a9
	}
	if eQ == 0 {
		P = cD + 1
		goto aZ
	}
a9:
	if eQ == 0 {
		goto k
	}
	if je != eQ {
		goto k
	}
	jf = 1
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+1)))
	if jg != 0 {
		jd = cD + jf
		eO = eO + jf
		eP = jg
		goto fQ
	}
	goto k
l:
	Q = 0
	goto a1
a0:
	jh = P
	eS = eC
	eT = eR
fR:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(eS))))
	pA = base.B2i32(eT&255 == 92)
	cE = jh + pA
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if ji != 58 {
		goto ba
	}
	if eT&255 == 92 {
		goto ba
	}
	if eU == 0 {
		Q = cE + 1
		goto a1
	}
ba:
	if eU == 0 {
		goto l
	}
	if ji != eU {
		goto l
	}
	jj = 1
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+1)))
	if jk != 0 {
		jh = cE + jj
		eS = eS + jj
		eT = jk
		goto fR
	}
	goto l
m:
	R = 0
	goto a3
a2:
	jl = Q
	eW = cx
	eX = eV
fS:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	pC = base.B2i32(eX&255 == 92)
	cF = jl + pC
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	if jm != 58 {
		goto bb
	}
	if eX&255 == 92 {
		goto bb
	}
	if eY == 0 {
		R = cF + 1
		goto a3
	}
bb:
	if eY == 0 {
		goto m
	}
	if jm != eY {
		goto m
	}
	jn = 1
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+1)))
	if jo != 0 {
		jl = cF + jn
		eW = eW + jn
		eX = jo
		goto fS
	}
	goto m
n:
	bc = 0
	goto a5
a4:
	jp = R
	e0 = cy
	e1 = eZ
fT:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(e0))))
	pE = base.B2i32(e1&255 == 92)
	cG = jp + pE
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	if jq != 58 {
		goto bc
	}
	if e1&255 == 92 {
		goto bc
	}
	if e2 == 0 {
		bc = cG + 1
		goto a5
	}
bc:
	if e2 == 0 {
		goto n
	}
	if jq != e2 {
		goto n
	}
	jr = 1
	js = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+1)))
	if js != 0 {
		jp = cG + jr
		e0 = e0 + jr
		e1 = js
		goto fT
	}
	goto n
fs:
	base.MemoryFill(m, pI, int32(0), jt)
	goto ft
fu:
	Fn28045(m, ju)
	a = m.M
	goto fv
fx:
	if cI != 58 {
		goto fU
	}
	jv = 0
fV:
	if jv != 0 {
		jy = aD
		jz = cI
		goto fC
	}
	pJ = 0
	*(*uint8)(unsafe.Add(a, uint32(cH))) = uint8(pJ)
	D = aC
	goto e
fU:
	jv = cI
	goto fV
fy:
	jw = aD + 1
	goto fz
fA:
	jx = e5
	goto fB
fO:
	pL = *(*int32)(unsafe.Add(a, uint32(f)))
	e6 = pL
	goto a8
fI:
	base.MemoryFill(m, pP, int32(0), jC)
	goto fJ
fK:
	Fn28045(m, jD)
	a = m.M
	goto fL
x:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bd != 0 {
		goto fW
	}
	jU = 8610294
	qe = Fn28022(m, jU)
	a = m.M
	fe = qe + 1
	cM = Fn28044(m, fe)
	a = m.M
	if cM == 0 {
		goto bd
	}
	if fe == 0 {
		goto bd
	}
	base.MemoryCopy(m, cM, jU, fe)
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cM
	if cM == 0 {
		t = b
		v = c
		goto c
	}
V:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z != 0 {
		goto fX
	}
	jV = 8610294
	qm = Fn28022(m, jV)
	a = m.M
	ff = qm + 1
	be = Fn28044(m, ff)
	a = m.M
	if be == 0 {
		goto be
	}
	if ff == 0 {
		goto be
	}
	base.MemoryCopy(m, be, jV, ff)
be:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = be
	if be == 0 {
		t = b
		v = c
		goto c
	}
	S = be
o:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bf != 0 {
		goto fY
	}
	jW = 8544772
	qt = Fn28022(m, jW)
	a = m.M
	fg = qt + 1
	cN = Fn28044(m, fg)
	a = m.M
	if cN == 0 {
		goto bf
	}
	if fg == 0 {
		goto bf
	}
	base.MemoryCopy(m, cN, jW, fg)
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cN
	if cN == 0 {
		t = b
		v = c
		goto c
	}
bg:
	jX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if jX == 0 {
		goto W
	}
	qu = Fn28015(m, jX, 8698946)
	a = m.M
	if qu != 0 {
		goto W
	}
	jY = *(*int32)(unsafe.Add(a, uint32(b)+80))
	qv = Fn28015(m, jY, 8710998)
	a = m.M
	if qv == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = jY
	Fn27228(m, b, 9260032, c+160)
	a = m.M
	qw = m.ExcPending
	if qw != 0 {
		goto a
	}
	k = 0
	e = b
	l = c
	goto b
fZ:
	p6 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if p6 != 0 {
		goto bh
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(b)+496))
	if p7 != 0 {
		goto bh
	}
	if cK != 33 {
		goto x
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(b)+488))
	jT = p8 & -7169
f0:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = jT
	goto x
f1:
	B = Fn28044(m, ae+1)
	a = m.M
	if B == 0 {
		t = b
		v = c
		goto c
	}
	if ae != 0 {
		goto f2
	}
f3:
	jJ = 0
	*(*uint8)(unsafe.Add(a, uint32(ae+B))) = uint8(jJ)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	cL = base.B2i32(cK != 33)
	if cL == jJ {
		goto f4
	}
	if fa&1 == 0 {
		F = B
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = B
	Fn27228(m, b, 8553521, c+288)
	a = m.M
	pV = m.ExcPending
	if pV != 0 {
		goto a
	}
	goto I
a7:
	goto f1
f2:
	base.MemoryCopy(m, B, e9, ae)
	goto f3
y:
	Fn28045(m, B)
	a = m.M
	if fb == 44 {
		e9 = jI + 1
		jH = 0
		fa = base.B2i32(cK == 33)
		goto fD
	}
	goto fZ
K:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+488))
	jS = fd & af
	if cL == 0 {
		goto f5
	}
	if af == jS {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = af | fd
	goto y
bi:
	pW = Fn28015(m, F, 8878296)
	a = m.M
	if pW == 0 {
		goto f6
	}
	pX = Fn28015(m, F, 9176333)
	a = m.M
	if pX == 0 {
		goto f7
	}
	pY = Fn28015(m, F, 8509752)
	a = m.M
	if pY == 0 {
		goto f8
	}
	pZ = Fn28015(m, F, 8727849)
	a = m.M
	if pZ == 0 {
		goto f9
	}
	p0 = Fn28015(m, F, 9172979)
	a = m.M
	if p0 == 0 {
		aE = 25521452
		goto bj
	}
	p1 = Fn28015(m, F, 8734384)
	a = m.M
	if p1 == 0 {
		aE = 25523820
		goto bj
	}
	p2 = Fn28015(m, F, 8818017)
	a = m.M
	if p2 == 0 {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 8734409
	Fn27228(m, b, 9283145, c+256)
	a = m.M
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	goto I
bk:
	F = B + 1
	goto bi
f4:
	if jH&1 != 0 {
		goto gb
	}
	if fa&1 != 0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = B
	Fn27228(m, b, 8553445, c+272)
	a = m.M
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	goto I
gb:
	*(*int64)(unsafe.Add(a, uint32(b)+492)) = si
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = -1
	pT = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+484)) = uint8(pT)
	goto bk
f6:
	af = 8
	goto K
f7:
	af = 32
	goto K
f8:
	af = 384
	goto K
f9:
	af = 768
	goto K
bj:
	fc = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if cL == 0 {
		goto gc
	}
	if fc == aE {
		goto i
	}
	jP = *(*int32)(unsafe.Add(a, uint32(b)+496))
	if jP == aE {
		goto i
	}
	if fc != 0 {
		goto gd
	}
	jQ = 0
ge:
	*(*int32)(unsafe.Add(a, uint32(cJ+jQ<<2))) = aE
	goto y
ga:
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+484)))
	if cL == 0 {
		goto gf
	}
	jM = 0
	if jK&1 == jM {
		goto i
	}
	jN = jM
gg:
	*(*uint8)(unsafe.Add(a, uint32(b)+484)) = uint8(jN)
	goto y
gf:
	jL = 1
	if jK&jL == 0 {
		jN = jL
		goto gg
	}
	goto i
gc:
	if fc == aE {
		goto gh
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(b)+496))
	if p4 != aE {
		goto i
	}
	jO = 1
gi:
	*(*int32)(unsafe.Add(a, uint32(cJ+jO<<2))) = 0
	goto y
gh:
	jO = 0
	goto gi
gj:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 1
	jR = 0
	Fn27228(m, b, 8535329, jR)
	a = m.M
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	Fn28045(m, B)
	a = m.M
	k = jR
	e = b
	l = c
	goto b
gd:
	if jP != 0 {
		goto gj
	}
	jQ = 1
	goto ge
f5:
	if jS == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = fd & (af ^ -1)
	goto y
bh:
	if cK == 33 {
		goto x
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(b)+488))
	jT = p9 | 7168
	goto f0
fW:
	qa = Fn28015(m, bd, 8838858)
	a = m.M
	if qa == 0 {
		goto V
	}
	qb = Fn28015(m, bd, 8610294)
	a = m.M
	if qb == 0 {
		goto V
	}
	qc = Fn28015(m, bd, 8807194)
	a = m.M
	if qc == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = bd
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 8764161
	Fn27228(m, b, 9283145, c+224)
	a = m.M
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	k = 0
	e = b
	l = c
	goto b
fX:
	qf = Fn28015(m, z, 8838858)
	a = m.M
	if qf == 0 {
		S = z
		goto o
	}
	qg = Fn28015(m, z, 8424125)
	a = m.M
	if qg == 0 {
		S = z
		goto o
	}
	qh = Fn28015(m, z, 8610294)
	a = m.M
	if qh == 0 {
		S = z
		goto o
	}
	qi = Fn28015(m, z, 8807194)
	a = m.M
	if qi == 0 {
		S = z
		goto o
	}
	qj = Fn28015(m, z, 9005671)
	a = m.M
	if qj == 0 {
		S = z
		goto o
	}
	qk = Fn28015(m, z, 8710998)
	a = m.M
	if qk == 0 {
		S = z
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 8852528
	Fn27228(m, b, 9283145, c+208)
	a = m.M
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	k = 0
	e = b
	l = c
	goto b
fY:
	qn = Fn28015(m, bf, 8544772)
	a = m.M
	if qn == 0 {
		goto bl
	}
	qo = Fn28015(m, bf, 8488938)
	a = m.M
	if qo == 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = bf
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 8662951
	Fn27228(m, b, 9283145, c+192)
	a = m.M
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	k = 0
	e = b
	l = c
	goto b
bl:
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if qq != 100 {
		goto bg
	}
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	switch qr - 114 {
	case 0, 4:
		goto bg
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = S
	Fn27228(m, b, 9259924, c+176)
	a = m.M
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	k = 0
	e = b
	l = c
	goto b
W:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bg = 1
	if aF == 0 {
		aG = bg
		goto z
	}
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if qx == 0 {
		aG = bg
		goto z
	}
	qy = Fn27373(m, aF, 9197393)
	a = m.M
	if qy == 0 {
		aG = bg
		goto z
	}
	qz = Fn27373(m, aF, 9206613)
	a = m.M
	if qz == 0 {
		aG = bg
		goto z
	}
	qA = Fn27373(m, aF, 9196652)
	a = m.M
	if qA == 0 {
		aG = bg
		goto z
	}
	qB = Fn27373(m, aF, 9189185)
	a = m.M
	aG = base.B2i32(qB == 0)
z:
	if aG == 0 {
		goto gk
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bh = 1
	if aH == 0 {
		aI = bh
		goto A
	}
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if qE == 0 {
		aI = bh
		goto A
	}
	qF = Fn27373(m, aH, 9197393)
	a = m.M
	if qF == 0 {
		aI = bh
		goto A
	}
	qG = Fn27373(m, aH, 9206613)
	a = m.M
	if qG == 0 {
		aI = bh
		goto A
	}
	qH = Fn27373(m, aH, 9196652)
	a = m.M
	if qH == 0 {
		aI = bh
		goto A
	}
	qI = Fn27373(m, aH, 9189185)
	a = m.M
	aI = base.B2i32(qI == 0)
A:
	if aI == 0 {
		goto gl
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bi = 1
	cP = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cP == 0 {
		aJ = bi
		goto B
	}
	if cO == 0 {
		aJ = bi
		goto B
	}
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	if qL == 0 {
		aJ = bi
		goto B
	}
	qM = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	if qM == 0 {
		aJ = bi
		goto B
	}
	fh = cP
	fi = 9197393
gm:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(fh))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(fi))))
	if bj == cQ {
		jZ = bj
		goto bm
	}
	if uint32((bj-65)&255) < 26 {
		goto gn
	}
	cR = bj
gp:
	if uint32((cQ-65)&255) < 26 {
		goto gq
	}
	fj = cQ
gr:
	if cR == fj {
		jZ = cR
		goto bm
	}
	j1 = cR - fj
gs:
	if j1 == 0 {
		aJ = bi
		goto B
	}
	fk = cO
	fl = 9197393
gt:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(fk))))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	if bk == cS {
		j2 = bk
		goto bn
	}
	if uint32((bk-65)&255) < 26 {
		goto gu
	}
	cT = bk
gv:
	if uint32((cS-65)&255) < 26 {
		goto gw
	}
	fm = cS
gx:
	if cT == fm {
		j2 = cT
		goto bn
	}
	j4 = cT - fm
gy:
	if j4 == 0 {
		j8 = 0
		goto gz
	}
	fn = cP
	fo = cO
gA:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(fn))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(fo))))
	if bl == cU {
		j5 = bl
		goto bo
	}
	if uint32((bl-65)&255) < 26 {
		goto gB
	}
	cV = bl
gC:
	if uint32((cU-65)&255) < 26 {
		goto gD
	}
	fp = cU
gE:
	if cV == fp {
		j5 = cV
		goto bo
	}
	j7 = cV - fp
gF:
	aJ = base.B2i32(j7 <= 0)
B:
	j8 = aJ
gz:
	if j8 == 0 {
		goto gG
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bm != 0 {
		goto gH
	}
	ka = 8424125
	qS = Fn28022(m, ka)
	a = m.M
	fq = qS + 1
	cW = Fn28044(m, fq)
	a = m.M
	if cW == 0 {
		goto bp
	}
	if fq == 0 {
		goto bp
	}
	base.MemoryCopy(m, cW, ka, fq)
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cW
	if cW == 0 {
		t = b
		v = c
		goto c
	}
X:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ag != 0 {
		goto gI
	}
	kb = 8838858
	qZ = Fn28022(m, kb)
	a = m.M
	fr = qZ + 1
	cX = Fn28044(m, fr)
	a = m.M
	if cX == 0 {
		goto bq
	}
	if fr == 0 {
		goto bq
	}
	base.MemoryCopy(m, cX, kb, fr)
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cX
	if cX == 0 {
		t = b
		v = c
		goto c
	}
gJ:
	fs = 0
	T = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if T == fs {
		ah = fs
		goto p
	}
	q0 = Fn28015(m, T, 8400895)
	a = m.M
	if q0 == 0 {
		ah = fs
		goto p
	}
	q1 = Fn28015(m, T, 8787973)
	a = m.M
	if q1 == 0 {
		goto gK
	}
	q2 = Fn28015(m, T, 8402524)
	a = m.M
	if q2 == 0 {
		goto gL
	}
	q3 = Fn28015(m, T, 8400200)
	a = m.M
	if q3 == 0 {
		goto gM
	}
	q4 = Fn28015(m, T, 8413089)
	a = m.M
	if q4 == 0 {
		goto gN
	}
	q5 = Fn28015(m, T, 8413082)
	a = m.M
	if q5 != 0 {
		goto d5
	}
	ah = 5
p:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = ah
	kc = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if kc != 0 {
		goto gO
	}
gP:
	kw = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if kw != 0 {
		goto gQ
	}
gR:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if dc == 0 {
		goto br
	}
	rg = Fn28015(m, dc, 8838858)
	a = m.M
	if rg == 0 {
		goto br
	}
	rh = Fn28015(m, dc, 8695354)
	a = m.M
	if rh != 0 {
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 1
	rj = m.G0
	kQ = 16
	G = rj - kQ
	m.G0 = G
	k5 = 0
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = k5
	*(*int64)(unsafe.Add(a, uint32(G))) = k5
	am = b + 616
	rk = Fn27372(m, am, kQ)
	a = m.M
	rl = m.ExcPending
	if rl != 0 {
		goto a
	}
	if rk != 0 {
		goto gT
	}
	rm = m.G0
	bx = rm - 16
	m.G0 = bx
	if G != 0 {
		goto gU
	}
gV:
	m.G0 = bx + 16
	sl = *(*int64)(unsafe.Add(a, uint32(G)))
	sm = *(*int64)(unsafe.Add(a, uint32(G)+8))
	k9 = sl ^ (sm ^ (base.I64_extend_i32_u(b) ^ 42))
	la = k9 + 4354685564936845354
	lb = 30
	lc = -4658895280553007687
	ld = (int64(uint64(la)>>(uint(lb)%64)) ^ la) * lc
	le = 27
	lf = -7723592293110705685
	lg = (int64(uint64(ld)>>(uint(le)%64)) ^ ld) * lf
	lh = 31
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = int64(uint64(lg)>>(uint(lh)%64)) ^ lg
	li = k9 - 7046029254386353131
	lj = (int64(uint64(li)>>(uint(lb)%64)) ^ li) * lc
	lk = (int64(uint64(lj)>>(uint(le)%64)) ^ lj) * lf
	*(*int64)(unsafe.Add(a, uint32(am))) = int64(uint64(lk)>>(uint(lh)%64)) ^ lk
Y:
	m.G0 = G + 16
	rp = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if rp < 2 {
		goto bs
	}
	dd = b + 616
	de = 20
	bz = 1
gW:
	if bz == 0 {
		goto gX
	}
	sn = *(*int64)(unsafe.Add(a, uint32(dd)+8))
	so = *(*int64)(unsafe.Add(a, uint32(dd)))
	dg = so
	ll = sn
gY:
	f1 = dg ^ ll
	lm = base.I64_rotl(f1, int64(37))
	ln = f1 ^ (f1<<16 ^ base.I64_rotl(dg, int64(24)))
	lo = int64(uint64(base.I64_rotl(dg*5, int64(7))*9) >> (uint(base.I64_clz(bz)) % 64))
	if uint64(bz) < uint64(lo) {
		dg = ln
		ll = lm
		goto gY
	}
	*(*int64)(unsafe.Add(a, uint32(dd)+8)) = lm
	*(*int64)(unsafe.Add(a, uint32(dd))) = ln
	lp = lo
gZ:
	kR = *(*int32)(unsafe.Add(a, uint32(b)+312))
	kS = 20
	aQ = kR + base.I32_wrap_i64(lp)*kS
	sp = *(*int64)(unsafe.Add(a, uint32(aQ)))
	fT = de + kR
	sq = *(*int64)(unsafe.Add(a, uint32(fT)))
	*(*int64)(unsafe.Add(a, uint32(aQ))) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
	ss = *(*int64)(unsafe.Add(a, uint32(fT)+8))
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = ss
	rq = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	rr = *(*int32)(unsafe.Add(a, uint32(fT)+16))
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = rr
	rs = *(*int32)(unsafe.Add(a, uint32(b)+312))
	fU = rs + de
	*(*int32)(unsafe.Add(a, uint32(fU)+16)) = rq
	*(*int64)(unsafe.Add(a, uint32(fU)+8)) = sr
	*(*int64)(unsafe.Add(a, uint32(fU))) = sp
	lq = bz + 1
	st = int64(*(*int32)(unsafe.Add(a, uint32(b)+304)))
	if lq < st {
		de = de + kS
		bz = lq
		goto gW
	}
bs:
	kT = b + 560
	kU = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if kU != 0 {
		goto g0
	}
	*(*int32)(unsafe.Add(a, uint32(kT))) = 196608
g1:
	kV = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if kV != 0 {
		goto g2
	}
	kW = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if uint32(kW) < 196609 {
		goto g3
	}
	kX = 196610
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = kX
	kY = kW
	kZ = kX
g4:
	if uint32(kY) <= uint32(kZ) {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8669271
	*(*int32)(unsafe.Add(a, uint32(c))) = 8669296
	Fn27228(m, b, 9280062, c)
	a = m.M
	rz = m.ExcPending
	if rz != 0 {
		goto a
	}
	k = 0
	e = b
	l = c
	goto b
gk:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 1
	qC = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = qC
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 8669292
	Fn27228(m, b, 9283220, c+144)
	a = m.M
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	k = 0
	e = b
	l = c
	goto b
gl:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 1
	qJ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = qJ
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 8669267
	Fn27228(m, b, 9283220, c+128)
	a = m.M
	qK = m.ExcPending
	if qK != 0 {
		goto a
	}
	k = 0
	e = b
	l = c
	goto b
g5:
	j1 = 0
	goto gs
bm:
	j0 = 1
	if jZ != 0 {
		fh = fh + j0
		fi = fi + j0
		goto gm
	}
	goto g5
gn:
	cR = bj | 32
	goto gp
gq:
	fj = cQ | 32
	goto gr
g6:
	j4 = 0
	goto gy
bn:
	j3 = 1
	if j2 != 0 {
		fk = fk + j3
		fl = fl + j3
		goto gt
	}
	goto g6
gu:
	cT = bk | 32
	goto gv
gw:
	fm = cS | 32
	goto gx
g7:
	j7 = 0
	goto gF
bo:
	j6 = 1
	if j5 != 0 {
		fn = fn + j6
		fo = fo + j6
		goto gA
	}
	goto g7
gB:
	cV = bl | 32
	goto gC
gD:
	fp = cU | 32
	goto gE
gG:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 1
	j9 = 0
	Fn27228(m, b, 8845739, j9)
	a = m.M
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	k = j9
	e = b
	l = c
	goto b
gH:
	qO = Fn28015(m, bm, 8838858)
	a = m.M
	if qO == 0 {
		goto X
	}
	qP = Fn28015(m, bm, 8424125)
	a = m.M
	if qP == 0 {
		goto X
	}
	qQ = Fn28015(m, bm, 8807194)
	a = m.M
	if qQ == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = bm
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 8852508
	Fn27228(m, b, 9283145, c+112)
	a = m.M
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	k = 0
	e = b
	l = c
	goto b
gI:
	qT = Fn28015(m, ag, 8838858)
	a = m.M
	if qT == 0 {
		goto Z
	}
	qU = Fn28015(m, ag, 8610294)
	a = m.M
	if qU == 0 {
		goto Z
	}
	qV = Fn28015(m, ag, 8807194)
	a = m.M
	if qV == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 8852561
	Fn27228(m, b, 9283145, c+96)
	a = m.M
	qW = m.ExcPending
	if qW != 0 {
		goto a
	}
	k = 0
	e = b
	l = c
	goto b
Z:
	qX = Fn28015(m, ag, 8807194)
	a = m.M
	if qX != 0 {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ag
	Fn27228(m, b, 8676978, c+80)
	a = m.M
	qY = m.ExcPending
	if qY != 0 {
		goto a
	}
	k = 0
	e = b
	l = c
	goto b
gK:
	ah = 1
	goto p
gL:
	ah = 2
	goto p
gM:
	ah = 3
	goto p
gN:
	ah = 4
	goto p
gO:
	q6 = Fn28022(m, kc)
	a = m.M
	aK = q6 * 3 >> 2
	ai = Fn28044(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = ai
	if ai == 0 {
		t = b
		v = c
		goto c
	}
	ft = *(*int32)(unsafe.Add(a, uint32(b)+172))
	kd = Fn28022(m, ft)
	a = m.M
	cY = 0
	if cY < kd {
		goto g8
	}
	ku = ai
g9:
	c4 = ku - ai
ha:
	if c4 < 0 {
		goto hb
	}
	if c4 != 32 {
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = 32
	goto gP
f:
	if aK != 0 {
		goto hd
	}
he:
	c4 = -1
	goto ha
g8:
	ke = ft + kd
	fu = 1 - ai
	bn = ft
	bo = cY
	aj = ai
	bp = cY
	aL = cY
hf:
	aM = bn + 1
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if cZ != 61 {
		goto hg
	}
	kg = 0
	if bp != 0 {
		fA = bo
		c1 = bp
		fB = aL
		c2 = aM
		fC = kg
		goto aa
	}
	switch bo - 2 {
	case 0:
		goto hh
	case 1:
		goto hi
	default:
		goto f
	}
hj:
	if fE != 0 {
		goto f
	}
	ku = fF
	goto g9
bu:
	if uint32(fD) < uint32(ke) {
		bn = fD
		bo = fE
		aj = fF
		bp = ks
		aL = kt
		goto hf
	}
	goto hj
bv:
	if aK < aj+fu {
		goto f
	}
	q7 = int32(uint32(c3) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(q7)
	ko = aj + 1
	if uint32(bq) < 2 {
		goto hk
	}
	kp = 0
hl:
	if kp == 0 {
		goto hm
	}
	br = ko
hn:
	if bq != 0 {
		goto ho
	}
	if aK < br+fu {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(c3)
	kq = br + 1
	kr = 0
hp:
	fD = kn
	fE = 0
	fF = kq
	ks = kr
	kt = 0
	goto bu
hi:
	bq = 2
	kn = aM
	c3 = aL << 6
	goto bv
aa:
	kl = fC + fB<<6
	km = fA + 1
	if km == 4 {
		bq = c1
		kn = c2
		c3 = kl
		goto bv
	}
	fD = c2
	fE = km
	fF = aj
	ks = c1
	kt = kl
	goto bu
hq:
	fA = 3
	c1 = 1
	fB = kh
	c2 = bn + 2
	fC = kg
	goto aa
ab:
	if 125 < uint32((c0-1)&255) {
		goto f
	}
	kk = int32(*(*int8)(unsafe.Add(a, uint32(c0)+uint32(_consts[76]))))
	if kk < 0 {
		goto f
	}
	fA = fw
	c1 = fx
	fB = fy
	c2 = fz
	fC = kk
	goto aa
hg:
	kf = cZ - 9
	if 23 < uint32(kf) {
		c0 = cZ
		fw = bo
		fx = bp
		fy = aL
		fz = aM
		goto ab
	}
	if int32(1)<<(uint(kf)%32)&8388627 == 0 {
		c0 = cZ
		fw = bo
		fx = bp
		fy = aL
		fz = aM
		goto ab
	}
	goto f
hh:
	if uint32(ke) <= uint32(aM) {
		goto f
	}
	kh = aL << 6
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if fv == 61 {
		goto hq
	}
	ki = fv - 9
	if int32(1)<<(uint(ki)%32)&8388627 != 0 {
		goto hr
	}
	kj = 0
hs:
	if kj != 0 {
		goto f
	}
	c0 = fv
	fw = 3
	fx = 1
	fy = kh
	fz = bn + 2
	goto ab
hr:
	kj = base.B2i32(uint32(ki) <= 23)
	goto hs
hk:
	kp = bq
	goto hl
hm:
	if aK < ko+fu {
		goto f
	}
	q8 = int32(uint32(c3) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aj)+1)) = uint8(q8)
	br = aj + 2
	goto hn
ho:
	kq = br
	kr = bq
	goto hp
hd:
	base.MemoryFill(m, ai, int32(0), aK)
	goto he
hb:
	kv = 0
	Fn27228(m, b, 8407840, kv)
	a = m.M
	q9 = m.ExcPending
	if q9 != 0 {
		goto a
	}
	k = kv
	e = b
	l = c
	goto b
hc:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c4
	Fn27228(m, b, 8962170, c+48)
	a = m.M
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	k = 0
	e = b
	l = c
	goto b
gQ:
	rb = Fn28022(m, kw)
	a = m.M
	aN = rb * 3 >> 2
	ak = Fn28044(m, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ak
	if ak == 0 {
		t = b
		v = c
		goto c
	}
	fG = *(*int32)(unsafe.Add(a, uint32(b)+176))
	kx = Fn28022(m, fG)
	a = m.M
	c5 = 0
	if c5 < kx {
		goto ht
	}
	kO = ak
hu:
	db = kO - ak
hv:
	if db < 0 {
		goto hw
	}
	if db != 32 {
		goto hx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = 32
	goto gR
g:
	if aN != 0 {
		goto hy
	}
hz:
	db = -1
	goto hv
ht:
	ky = fG + kx
	fH = 1 - ak
	bs = fG
	bt = c5
	al = ak
	bu = c5
	aO = c5
hA:
	aP = bs + 1
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if c6 != 61 {
		goto hB
	}
	kA = 0
	if bu != 0 {
		fN = bt
		c8 = bu
		fO = aO
		c9 = aP
		fP = kA
		goto ac
	}
	switch bt - 2 {
	case 0:
		goto hC
	case 1:
		goto hD
	default:
		goto g
	}
hE:
	if fR != 0 {
		goto g
	}
	kO = fS
	goto hu
bw:
	if uint32(fQ) < uint32(ky) {
		bs = fQ
		bt = fR
		al = fS
		bu = kM
		aO = kN
		goto hA
	}
	goto hE
bx:
	if aN < al+fH {
		goto g
	}
	rc = int32(uint32(da) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(rc)
	kI = al + 1
	if uint32(bv) < 2 {
		goto hF
	}
	kJ = 0
hG:
	if kJ == 0 {
		goto hH
	}
	bw = kI
hI:
	if bv != 0 {
		goto hJ
	}
	if aN < bw+fH {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(da)
	kK = bw + 1
	kL = 0
hK:
	fQ = kH
	fR = 0
	fS = kK
	kM = kL
	kN = 0
	goto bw
hD:
	bv = 2
	kH = aP
	da = aO << 6
	goto bx
ac:
	kF = fP + fO<<6
	kG = fN + 1
	if kG == 4 {
		bv = c8
		kH = c9
		da = kF
		goto bx
	}
	fQ = c9
	fR = kG
	fS = al
	kM = c8
	kN = kF
	goto bw
hL:
	fN = 3
	c8 = 1
	fO = kB
	c9 = bs + 2
	fP = kA
	goto ac
ad:
	if 125 < uint32((c7-1)&255) {
		goto g
	}
	kE = int32(*(*int8)(unsafe.Add(a, uint32(c7)+uint32(_consts[76]))))
	if kE < 0 {
		goto g
	}
	fN = fJ
	c8 = fK
	fO = fL
	c9 = fM
	fP = kE
	goto ac
hB:
	kz = c6 - 9
	if 23 < uint32(kz) {
		c7 = c6
		fJ = bt
		fK = bu
		fL = aO
		fM = aP
		goto ad
	}
	if int32(1)<<(uint(kz)%32)&8388627 == 0 {
		c7 = c6
		fJ = bt
		fK = bu
		fL = aO
		fM = aP
		goto ad
	}
	goto g
hC:
	if uint32(ky) <= uint32(aP) {
		goto g
	}
	kB = aO << 6
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if fI == 61 {
		goto hL
	}
	kC = fI - 9
	if int32(1)<<(uint(kC)%32)&8388627 != 0 {
		goto hM
	}
	kD = 0
hN:
	if kD != 0 {
		goto g
	}
	c7 = fI
	fJ = 3
	fK = 1
	fL = kB
	fM = bs + 2
	goto ad
hM:
	kD = base.B2i32(uint32(kC) <= 23)
	goto hN
hF:
	kJ = bv
	goto hG
hH:
	if aN < kI+fH {
		goto g
	}
	rd = int32(uint32(da) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(al)+1)) = uint8(rd)
	bw = al + 2
	goto hI
hJ:
	kK = bw
	kL = bv
	goto hK
hy:
	base.MemoryFill(m, ak, int32(0), aN)
	goto hz
hw:
	kP = 0
	Fn27228(m, b, 8408025, kP)
	a = m.M
	re = m.ExcPending
	if re != 0 {
		goto a
	}
	k = kP
	e = b
	l = c
	goto b
hx:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = db
	Fn27228(m, b, 8962206, c+32)
	a = m.M
	rf = m.ExcPending
	if rf != 0 {
		goto a
	}
	k = 0
	e = b
	l = c
	goto b
br:
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 0
	goto bs
gS:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dc
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8499621
	Fn27228(m, b, 9283145, c+16)
	a = m.M
	ri = m.ExcPending
	if ri != 0 {
		goto a
	}
	k = 0
	e = b
	l = c
	goto b
gT:
	sj = *(*int64)(unsafe.Add(a, uint32(am)))
	if sj != 0 {
		goto Y
	}
	sk = *(*int64)(unsafe.Add(a, uint32(am)+8))
	if sk != 0 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = 1442695040888963407
	*(*int64)(unsafe.Add(a, uint32(am))) = 6364136223846793005
	goto Y
gU:
	*(*int64)(unsafe.Add(a, uint32(bx)+8)) = 0
	rn = Fn27780(m, 0, 1000, bx+8)
	a = m.M
	k6 = *(*int64)(unsafe.Add(a, uint32(bx)+8))
	k7 = 1000000000
	k8 = base.I64_div_u_s(k6, k7)
	*(*int64)(unsafe.Add(a, uint32(G))) = k8
	ro = base.I32_div_u_s(base.I32_wrap_i64(k6-k8*k7), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = base.I64_extend_i32_u(ro)
	goto gV
gX:
	lp = 0
	goto gZ
g0:
	rt = Fn27124(m, kU, kT, b, 8669296)
	a = m.M
	ru = m.ExcPending
	if ru != 0 {
		goto a
	}
	if rt != 0 {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 1
	k = 0
	e = b
	l = c
	goto b
bt:
	fV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if fV == 0 {
		goto by
	}
	rA = Fn28015(m, fV, 8632298)
	a = m.M
	if rA != 0 {
		goto by
	}
	Fn28045(m, fV)
	a = m.M
	k0 = Fn27370(m)
	a = m.M
	rB = m.ExcPending
	if rB != 0 {
		goto a
	}
	if 41 < uint32(k0) {
		goto hO
	}
	rC = *(*int32)(unsafe.Add(a, uint32(k0<<3)+uint32(_consts[77])))
	fW = rC
hP:
	rD = Fn28022(m, fW)
	a = m.M
	fX = rD + 1
	df = Fn28044(m, fX)
	a = m.M
	if df == 0 {
		goto bz
	}
	if fX == 0 {
		goto bz
	}
	base.MemoryCopy(m, df, fW, fX)
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = df
	if df == 0 {
		t = b
		v = c
		goto c
	}
by:
	k1 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+274)) = uint8(k1)
	k = k1
	e = b
	l = c
	goto b
g3:
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = 196608
	goto bt
g2:
	rv = Fn27124(m, kV, b+564, b, 8669271)
	a = m.M
	rw = m.ExcPending
	if rw != 0 {
		goto a
	}
	if rv == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+256)) = 1
		k = 0
		e = b
		l = c
		goto b
	}
	rx = *(*int32)(unsafe.Add(a, uint32(b)+560))
	ry = *(*int32)(unsafe.Add(a, uint32(b)+564))
	kY = rx
	kZ = ry
	goto g4
hO:
	fW = 9357320
	goto hP
d3:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(e)+648)) = fY
	*(*int32)(unsafe.Add(a, uint32(e)+660)) = fY
	*(*int64)(unsafe.Add(a, uint32(e)+640)) = 0
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+184)))
	if rI == fY {
		goto hQ
	}
hR:
	*(*int32)(unsafe.Add(a, uint32(e)+256)) = 8
	rK = *(*int32)(unsafe.Add(a, uint32(e)+516))
	if rK == 6 {
		goto hS
	}
hT:
	rL = Fn27112(m, e)
	a = m.M
	rM = m.ExcPending
	if rM != 0 {
		goto a
	}
	if rL == 2 {
		by = e
		goto r
	}
	goto d4
hQ:
	*(*int32)(unsafe.Add(a, uint32(e)+308)) = -1
	rJ = 256
	*(*uint16)(unsafe.Add(a, uint32(e)+524)) = uint16(rJ)
	goto hR
hS:
	*(*int32)(unsafe.Add(a, uint32(e)+516)) = 5
	goto hT
}
