//go:build !arm64 && !amd64

package p21

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p20"
	"math"
	"unsafe"
)

func Fn7289(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aJ, fC, j, a8, I, fD, a9, fE, fF, fG, ba, fH, fI, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, bb int32
	var f1, f2, f3, f4, bc, bd, f5, f6, f7, f8, f9, ga, gb, be, gc, gd int32
	var ge, gf, bf, gg, gh, gi, gj, bg, gk, gl, gm, gn, bh, gp, bi, gq int32
	var bj, gr, bk, gs, bl, bm, gt, bn, gu, gv, gw, gx, gy, gz, bo, gA int32
	var gB, gC, gD, gE, gF, bp, gG, gH, gI, gJ, bq, gK, gL, gM, gN, gO int32
	var gP, br, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3 int32
	var bs, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi int32
	var hj, hk, hl, hm, hn, ho, hp, hq, bt, hr, hs, ht, hu, hv, hw, hx int32
	var hy, hz, hA, bu, hB, hC, bv, hD, hE, bw, hF, hG, bx, hH, hI, by int32
	var hJ, hK, bz, hL, hM, bA, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW int32
	var hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic int32
	var id, ie, ig, ih, ii, ij, bB, ik, il, im, in, io, ip, iq, ir, is int32
	var it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, bC, iG, iH int32
	var iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX int32
	var iY, iZ, i0, i1, i2, i3, bD, i4, i5, i6, i7, i8, i9, ja, jb, jc int32
	var jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, bE, jq, jr int32
	var js, jt, ju, jv, jw, jx, bF, jy, jz, jA, jB, jC, jD, jE, jF, bG int32
	var jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV int32
	var jW, jX, bH, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka int32
	var kb, kc, kd, bI, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp int32
	var kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF int32
	var kG, kH, kI, kJ, kK, kL, kM, kN, bJ, kO, kP, kQ, kR, kS, kT, kU int32
	var kV, kW, kX, kY, kZ, k0, k1, bK, k2, k3, k4, k5, bL, k6, k7, k8 int32
	var k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, bM, lk, ll, lm, ln int32
	var lo, lp, lq, lr, bN, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC int32
	var lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS int32
	var lT, lU, lV, lW, lX, lY, lZ, l2, l3, l4, l5, l6, l7, l8, l9, ma int32
	var mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq int32
	var mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB, mC, mD, mE, mF, mG int32
	var mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV, mW int32
	var mX, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, m8, m9, na, nb, nc int32
	var nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np, bO, nq, nr int32
	var bP, ns, nt, nu, nv, nw, bQ, nx, ny, bR, nz, bS, J, nA, bT, bU int32
	var nB, bV, nC, ai, nD, aK, nE, nF, nG, nH, nI, bW, nJ, nK, bX, nL int32
	var K, nM, bY, bZ, nN, b0, nO, o, nP, aL, nQ, nR, nS, nT, nU, b1 int32
	var nV, nW, nX, aM, nY, b2, b3, nZ, b4, n0, n1, n2, b5, n3, n4, b6 int32
	var n5, b7, L, n6, B, n7, n8, b8, aN, n9, b9, oa, ca, ob, oc, od int32
	var cb, oe, of, cc, og, cd, N, oh, ce, cf, oi, cg, oj, h, ok, aO int32
	var ol, om, on, oo, op, ch, oq, or, ci, os, O, ot, aP, cj, ou, ck int32
	var ov, ow, ox, cl, oy, oz, oA, cm, oB, oC, cn, oD, oE, oF, oG, oH int32
	var co, oI, oJ, cp, oK, oL, oM, oN, oO, cq, oP, oQ, cr, oR, cs, P int32
	var oS, ct, cu, oT, cv, oU, C, oV, aQ, oW, oX, oY, oZ, o0, cw, o1 int32
	var o2, cx, o3, Q, o4, F, o5, o6, cy, aR, o7, cz, o8, cA, o9, pa int32
	var pb, cB, pc, pd, cC, pe, cD, R, pf, l, pg, ph, pi, cE, aS, pj int32
	var cF, pk, cG, pl, pm, pn, cH, po, pp, cI, pq, cJ, S, pr, ps, pt int32
	var cK, aT, pu, cL, pv, cM, pw, px, py, cN, pz, pA, cO, pB, cP, T int32
	var pC, G, pD, pE, cQ, az, pF, cR, pG, cS, pH, pI, pJ, cT, U, pK int32
	var n, pL, pM, pN, pO, pP, V, pQ, aU, pR, pS, cU, pT, pU, pV, W int32
	var pW, cV, cW, pX, cX, pY, f, pZ, aV, p0, cY, p1, p2, p3, X, p4 int32
	var aA, cZ, p5, c0, p6, p7, p8, c1, p9, qa, qb, c2, Y, qc, aB, c3 int32
	var qd, c4, qe, qf, qg, c5, qh, qi, qj, c6, Z, qk, aC, c7, ql, c8 int32
	var qm, qn, qo, c9, qp, qq, qr, da, aa, qs, aW, db, qt, dc, qu, qv int32
	var qw, dd, qx, qy, qz, qA, de, aX, qB, qC, aj, qD, aY, qE, qF, qG int32
	var qH, qI, df, qJ, qK, qL, qM, qN, qO, dg, qP, qQ, dh, z, qR, qS int32
	var qT, qU, qV, qW, qX, qY, qZ, di, aZ, q0, q1, q2, q3, q4, q5, q6 int32
	var q7, q8, dj, q9, ra, rb, rc, dk, rd, re, rf, rg, rh, ri, rj, rk int32
	var rl, rm, rn, ro, rp, rq, rr, rs, rt, ru, rv, rw, rx, ry, rz, rA int32
	var rB, rC, dl, rD, rE, rF, rG, dm, rH, rI, rJ, rK, dn, rL, rM, rN int32
	var rO, rP, rQ, do, rR, rS, rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2 int32
	var r3, r4, r5, r6, r7, r8, r9, sa, sb, sc, sd, se, sf, sg, sh, si int32
	var sj, sk, sl, sm, sn, so, sp, sq, sr, ss, st, su, sv, sw, sx, sy int32
	var sz, sA, sB, sC, sD, sE, sF, sG, sH, sI, dp, sJ, sK, sL, sM, sN int32
	var sO, dq, sP, sQ, sR, sS, dr, sT, sU, sV, sW, sX, sY, sZ, s0, s1 int32
	var s2, s3, s4, ds, s5, s6, s7, s8, s9, ta, tb, tc, td, te, dt, tf int32
	var tg, th, ti, tj, tk, du, tl, tm, tn, to, tp, tq, tr, ts, tt, tu int32
	var dv, tv, dw, tw, tx, ty, dx, tz, tA, tB, tC, tD, tE, tF, tG, tH int32
	var dy, ab, tI, dz, dA, tJ, dB, tK, k, tL, a0, dC, tM, tN, tO, ac int32
	var tP, a1, dD, tQ, dE, tR, tS, tT, dF, tU, tV, dG, tW, dH, tX, dI int32
	var a2, aD, tY, tZ, t0, dJ, ak, t1, t2, t3, t4, t5, t6, t7, t8, t9 int32
	var ua, ub, uc, dK, ad, ud, d, ue, uf, ug, dL, aE, uh, ui, p, uj int32
	var dM, uk, ul, um, un, uo, dN, up, q, uq, dO, ur, us, ut, uu, uv int32
	var uw, dP, r, ux, dQ, uy, uz, uA, uB, uC, uD, dR, uE, uF, uG, dS int32
	var al, uH, s, uI, dT, uJ, uK, uL, uM, uN, uO, dU, A, uP, dV, uQ int32
	var uR, uS, uT, dW, t, uU, dX, uV, uW, uX, uY, uZ, u0, dY, u, u1 int32
	var dZ, u2, u3, u4, u5, u6, d0, d1, u7, u8, u9, va, d2, vb, vc, vd int32
	var d3, ve, vf, d4, vg, vh, vi, vj, d5, vk, vl, vm, vn, d6, vo, b int32
	var H, vp, vq, vr, vs, vt, vu, vv, d7, D, vw, vx, vy, vz, vA, vB int32
	var vC, vD, vE, vF, vG, a3, vH, vI, vJ, vK, aF, vL, vM, d8, d9, vN int32
	var vO, vP, a4, vQ, ea, eb, vR, vS, vT, a5, vU, ec, ed, vV, vW, vX int32
	var vY, ee, ef, vZ, v0, v1, v2, eg, eh, v3, v4, v5, v6, i, v7, v8 int32
	var am, v9, wa, wb, wc, wd, ei, ej, we, an, wf, wg, wh, wi, wj, ek int32
	var wk, ao, wl, wm, wn, wo, wp, el, wq, ap, wr, ws, wt, wu, wv, em int32
	var en, ww, aq, wx, wy, wz, wA, wB, eo, wC, ar, wD, wE, wF, wG, wH int32
	var ep, wI, as, wJ, wK, wL, wM, wN, eq, wO, at, wP, wQ, wR, wS, wT int32
	var er, wU, au, wV, wW, wX, wY, wZ, es, w0, av, w1, w2, w3, w4, w5 int32
	var et, w6, aw, w7, w8, w9, xa, xb, eu, xc, ax, xd, xe, xf, xg, xh int32
	var ev, xi, xj, xk, ew, xl, xm, xn, xo, xp, xq, ex, xr, xs, xt, xu int32
	var xv, xw, ey, xx, xy, xz, xA, xB, xC, ez, xD, xE, xF, xG, xH, xI int32
	var eA, xJ, xK, xL, xM, xN, xO, eB, xP, xQ, xR, xS, xT, xU, eC, xV int32
	var xW, xX, xY, xZ, x0, eD, x1, x2, x3, a6, eE, x4, ay, x5, x6, x7 int32
	var x8, x9, ya, yb, yc, yd, ye, yf, yg, eF, yh, yi, g, yj, yk, yl int32
	var ym, yn, yo, yp, yq, yr, ys, yt, yu, yv, yw, yx, yy, yz, yA, yB int32
	var yC, yD, yE, yF, yG, yH, eG, yI, yJ, yK, yL, yM, yN, yO, aG, yP int32
	var eH, yQ, yR, yS, yT, v, yU, eI, yV, yW, yX, yY, yZ, y0, eJ, eK int32
	var a7, y1, y2, y3, y4, aH, eL, E, eM, y5, e, eN, c, y6, y7, y8 int32
	var y9, za, zb, zc, zd, ze, zf, zg, zh, zi, zj, zk, zl, zm, zn, zo int32
	var zp, zq, zr, zs, zt, zu, zv, zw, zx, zy, zz, zA, zB, zC, zD, zE int32
	var zF, zG, zH, zI, zJ, zK, zL, zM, zN, zO, zP, zQ, zR, zS, zT, zU int32
	var zV, zW, zX, zY, zZ, z0, z1, z2, z3, z4, z5, z6, z7, z8, z9, Aa int32
	var Ab, Ac, Ad, Ae, Af, Ag, Ah, Ai, Aj, Ak, Al, Am, eO, aI, An, Ao int32
	var Ap, Aq, eP, ae, Ar, As, At, Au, Av, Aw, Ax, Ay, Az, eQ, af, AA int32
	var ag, AB, eR, AC, AD, AE, AF, eS, AG, AH, AI, AJ, w, AK, eT, AL int32
	var AM, AN, AO, AP, eU, eV, AQ, AR, AS, AT, x, AU, eW, AV, AW, AX int32
	var AY, AZ, eX, A0, A1, A2, A3, eY, A4, y, A5, eZ, A6, A7, A8, A9 int32
	var Ba, Bb, e0, e1, e2, Bc, e3, Bd, Be, Bf, Bg, Bh, Bi, e4, Bj, Bk int32
	var e5, Bl, Bm, Bn, Bo, e6, Bp, Bq, e7, Br, Bs, e8, Bt, Bu, Bv, Bw int32
	var Bx, By, Bz, BA, BB, BC, e9, BD, BE, BF, BG, BH, BI, BJ, BK, fa int32
	var BL, BM, BN, BO, BP, BQ, BR, BS, BT, BU, BV, BW, fb, BX, BY, BZ int32
	var B0, B1, B2, B3, B4, B5, B6, B7, B8, ah int32
	var B9, Ca, Cb, Cc, Cd, Ce, Cf, Cg, Ch, Ci, Cj, Ck, Cl, Cm, Cn, Co int64
	var Cp, Cq, Cr, Cs, Ct, Cu, Cv, Cw, Cx, Cy, Cz, CA, CB, CC, CD, CE int64
	var CF, CG, CH, CI, CJ, CK, CL, CM, CN, CO, CP, CQ, fc, fd, fe, ff int64
	var fg, fh, CR, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu int64
	var fv, fw, CS, CT, CU, fx, CV, fy, fz, CW, fA, fB int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fF, fH, fJ, fL, fN, fP, fR, fT, fV, fX, fZ, f1, f3, f6, f8, ga
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gc, ge, gg, gi, gk, gm, gu, gw, gy, gA, gC, gE, gG, gI, gK, gM
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gO, gQ, gS, gU, gW, gY, g0, g2, g4, g6, hr, ht, hv, hx, hz, hB
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hD, hF, hH, hJ, hL, hN, hP, hR, hT, hV, hX, hZ, h1, h3, h5, h7
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = h9, ib, id, ig, ii, ik, im, io, iq, is, iu, iw, iy, iA, iC, iE
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iG, iI, iK, iM, iO, iQ, iS, iU, iW, iY, i0, i2, i4, i6, i8, ja
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jc, je, jg, ji, jk, jm, jo, jq, js, ju, jw, jy, jA, jC, jE, jG
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jI, jK, jM, jO, jQ, jS, jU, jW, jY, j0, j2, j4, j6, j8, ka, kc
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ke, kg, ki, kk, km, ko, kq, ks, ku, kw, ky, kA, kC, kE, kG, kI
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kK, kM, kO, kQ, kS, kU, kW, kY, k0, k2, k4, k6, k8, la, lc, le
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lg, li, lk, lm, lo, lq, ls, lu, lw, ly, lA, lC, lE, lG, lI, lK
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lM, lO, lQ, lS, lU, lW, lY, l2, l4, l6, l8, ma, mc, me, mg, mi
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mk, mm, mo, mq, ms, mu, mw, my, mA, mC, mE, mG, mI, mK, mM, mO
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mQ, mS, mU, mW, mY, m0, m2, m4, m6, m8, na, nc, ne, ng, ni, nk
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nm, nt, nE, nQ, ol, oE, oL, oW, qF, qJ, q7, q9, rb, rd, rf, rh
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = rj, rl, rn, rp, rr, rt, rv, rx, rz, rB, rD, rF, rH, rJ, rL, rN
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = rP, rR, rT, rV, rX, rZ, r1, r3, r5, r7, r9, sb, sd, sf, sh, sj
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sl, sn, sp, sr, st, sv, sx, sz, sB, sD, sF, sH, sJ, sL, sN, sP
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sR, sT, sV, sX, sZ, s1, s3, s5, s7, s9, tb, td, tf, th, tj, tl
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = tn, tp, tr, tt, tx, tz, tB, tD, ul, ut, uA, uL, uQ, uX, u3, vc
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ve, vg, vi, vk, vm, wa, wg, wm, ws, wy, wE, wK, wQ, wW, w2, w8
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = xe, x6, x8, ya, ym, yo, yq, ys, yu, yw, yy, yA, yC, yE, yG, yI
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = yK, yS, yX, AE, AI, AM, AS, AW, A8, Bd, Bf, Bh, Bj, Bl, Bn, Bp
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Br, Bt, Bv, Bx, Bz, BB, BD, BF, BH, BJ, BL, BN, BP, BR, BT, BV
	_, _, _, _, _, _ = BX, BZ, B1, B3, B5, B7
	aJ = 0
	fC = m.G0
	j = fC - 336
	m.G0 = j
	base.MemoryFill(m, int32(25553928), aJ, int32(1064))
	a8 = 1
	*(*int32)(unsafe.Add(a, _consts[0])) = a8
	I = -1
	*(*int32)(unsafe.Add(a, _consts[1])) = I
	Fn11260(m, 25554796, aJ, aJ, a8)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	a9 = 0
	Fn11260(m, 25554932, a9, a9, 1)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[2])) = -1
	fF = Fn9955(m, 9105564, 14, 0, 1, l1)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	ba = 1
	fH = Fn9955(m, 9066490, 9, ba, ba, l1)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	fJ = Fn9955(m, 9111200, 16, 2, 1, l1)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	fL = Fn9955(m, 9082885, 15, 3, 1, l1)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	fN = Fn9955(m, 9122360, 19, 4, 1, l1)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	fP = Fn9955(m, 9038938, 21, 5, 1, l1)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	fR = Fn9955(m, 9038960, 14, 6, 1, l1)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	fT = Fn9955(m, 9046836, 9, 256, 1, l1)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	fV = Fn9955(m, 9127440, 8, 4, 1, l1)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	fX = Fn9955(m, 9127361, 9, 3, 1, l1)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	fZ = Fn9955(m, 9063486, 12, 0, 1, l1)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	bb = 1
	f1 = Fn9955(m, 9128437, 12, bb, bb, l1)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	f3 = Fn9955(m, 9096085, 11, 2, 1, l1)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	bc = 5
	bd = Fn9955(m, 9097086, 18, bc, bc, l1)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	f6 = Fn9955(m, 9084806, 12, 6, 1, l1)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	f8 = Fn9955(m, 9107752, 14, 8, 1, l1)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	ga = Fn9955(m, 9059106, 10, 0, 1, l1)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	be = 1
	gc = Fn9955(m, 9060721, 10, be, be, l1)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	ge = Fn9955(m, 9085391, 12, 0, 1, l1)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	bf = 1
	gg = Fn9955(m, 9104126, 15, bf, bf, l1)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	gi = Fn9955(m, 9104680, 22, 0, 1, l1)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	bg = 1
	gk = Fn9955(m, 9091167, 21, bg, bg, l1)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	gm = Fn9955(m, 9011073, 20, 2, 1, l1)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	bh = Fn9955(m, 9103608, 13, 1, 5, l1)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	bi = Fn9955(m, 9088195, 15, 2, 5, l1)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	bj = Fn9955(m, 9083882, 11, 3, 5, l1)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	bk = Fn9955(m, 9097825, 14, 4, 5, l1)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	bl = 5
	bm = Fn9955(m, 9070562, 16, bl, bl, l1)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	bn = 1
	gu = Fn9955(m, 9123335, 18, bn, bn, l1)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	gw = Fn9955(m, 9085441, 17, 0, 1, l1)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	gy = Fn9955(m, 9020010, 18, 2, 1, l1)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	bo = 1
	gA = Fn9955(m, 9060445, 8, bo, bo, l1)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	gC = Fn9955(m, 9058804, 10, 2, 1, l1)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	gE = Fn9955(m, 9078323, 10, 4, 1, l1)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	bp = 7
	gG = Fn9955(m, 9083071, bp, bp, 1, l1)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	gI = Fn9955(m, 9085422, 18, 0, 1, l1)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	bq = 1
	gK = Fn9955(m, 9017770, 15, bq, bq, l1)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	gM = Fn9955(m, 9124803, 17, 2, 1, l1)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	gO = Fn9955(m, 9111185, 14, 0, 1, l1)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	br = 1
	gQ = Fn9955(m, 9020560, 12, br, br, l1)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	gS = Fn9955(m, 9021802, 12, 2, 1, l1)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	gU = Fn9955(m, 9060424, 12, 3, 1, l1)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	gW = Fn9955(m, 9040670, 12, 4, 1, l1)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	gY = Fn9955(m, 9091916, 12, 5, 1, l1)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	g0 = Fn9955(m, 9009494, 13, 6, 1, l1)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	g2 = Fn9955(m, 9024897, 16, 7, 1, l1)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	bs = 1
	g4 = Fn9955(m, 9163979, 17, bs, bs, l1)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	g6 = Fn9955(m, 9168261, 17, 2, 1, l1)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	Fn9956(m, 9102167, 3, float64(2.718281828459045), l1)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	Fn9956(m, 9119121, 7, float64(1.4426950408889634), l1)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	Fn9956(m, 9119132, 8, float64(0.4342944819032518), l1)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	Fn9956(m, 9191688, 5, float64(0.6931471805599453), l1)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	Fn9956(m, 9210001, 6, float64(2.302585092994046), l1)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	Fn9956(m, 9089492, 4, float64(3.141592653589793), l1)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	Fn9956(m, 9191262, 6, float64(1.5707963267948966), l1)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	Fn9956(m, 9179004, 6, float64(0.7853981633974483), l1)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	Fn9956(m, 9089550, 6, float64(0.3183098861837907), l1)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	Fn9956(m, 9089543, 6, float64(0.6366197723675814), l1)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	Fn9956(m, 9089557, 8, float64(1.772453850905516), l1)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	Fn9956(m, 9089566, 10, float64(1.1283791670955126), l1)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	Fn9956(m, 9089614, 6, float64(1.1447298858494002), l1)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	Fn9956(m, 9061022, 7, float64(0.5772156649015329), l1)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	Fn9956(m, 9191601, 7, float64(1.4142135623730951), l1)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	Fn9956(m, 9191381, 9, float64(0.7071067811865476), l1)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	Fn9956(m, 9187510, 7, float64(1.7320508075688772), l1)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	Fn9956(m, 9100823, 3, math.Float64frombits(uint64(0x7ff0000000000000)), l1)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	Fn9956(m, 9076268, 3, math.Float64frombits(uint64(0x7ff8000000000000)), l1)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	bt = 1
	hr = Fn9955(m, 9064681, 17, bt, bt, l1)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	ht = Fn9955(m, 9069523, 19, 2, 1, l1)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	hv = Fn9955(m, 9075105, 19, 3, 1, l1)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	hx = Fn9955(m, 9126190, 18, 4, 1, l1)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	hz = Fn9955(m, 9091621, 17, 123, 1, l1)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	bu = 1
	hB = Fn9955(m, 9051775, 13, bu, bu, l1)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	bv = 1
	hD = Fn9955(m, 9051742, 13, bv, bv, l1)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	bw = 1
	hF = Fn9955(m, 9176535, 9, bw, bw, l1)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	bx = 1
	hH = Fn9955(m, 9092482, 14, bx, bx, l1)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	by = 1
	hJ = Fn9955(m, 9169496, 12, by, by, l1)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	bz = 1
	hL = Fn9955(m, 9194388, 12, bz, bz, l1)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	bA = 1
	hN = Fn9955(m, 9133033, 5, bA, bA, l1)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	hP = Fn9955(m, 9043076, 6, 2, 1, l1)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	hR = Fn9955(m, 9112958, 9, 16, 1, l1)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	hT = Fn9955(m, 9134538, 7, 32, 1, l1)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	hV = Fn9955(m, 9054032, 7, 2048, 1, l1)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	hX = Fn9955(m, 9068820, 9, 4096, 1, l1)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	hZ = Fn9955(m, 9137587, 7, 8192, 1, l1)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	h1 = Fn9955(m, 9014335, 6, 16384, 1, l1)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	h3 = Fn9955(m, 9019417, 7, 32768, 1, l1)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	h5 = Fn9955(m, 9018056, 7, 33554432, 1, l1)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	h7 = Fn9955(m, 9054040, 9, 67108864, 1, l1)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	h9 = Fn9955(m, 9137595, 8, 134217728, 1, l1)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	ib = Fn9955(m, 9168132, 6, 16777216, 1, l1)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	id = Fn9955(m, 9009997, 7, 268435456, 1, l1)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	ig = Fn9955(m, 9082988, 7, 251721779, 1, l1)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	ii = Fn9955(m, 9042380, 17, 0, 1, l1)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	bB = 1
	ik = Fn9955(m, 9051509, 13, bB, bB, l1)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	im = Fn9955(m, 9030900, 10, 2, 1, l1)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	io = Fn9955(m, 9050706, 10, 3, 1, l1)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	iq = Fn9955(m, 9050746, 12, 0, 1, l1)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	is = Fn9955(m, 9108271, 10, 4, 1, l1)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	iu = Fn9955(m, 9105048, 14, 8, 1, l1)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	iw = Fn9955(m, 9123114, 14, 128, 1, l1)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	iy = Fn9955(m, 9205487, 11, 0, 1, l1)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	iA = Fn9955(m, 9202883, 8, 16, 1, l1)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	iC = Fn9955(m, 9081877, 9, 32, 1, l1)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	iE = Fn9955(m, 9176456, 9, 48, 1, l1)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	bC = 1
	iG = Fn9955(m, 9101023, 13, bC, bC, l1)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	iI = Fn9955(m, 9099507, 14, 2, 1, l1)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	iK = Fn9955(m, 9095381, 13, 3, 1, l1)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	iM = Fn9955(m, 9100312, 13, 4, 1, l1)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	iO = Fn9955(m, 9119787, 13, 5, 1, l1)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	iQ = Fn9955(m, 9065855, 13, 6, 1, l1)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	iS = Fn9955(m, 9090077, 17, 7, 1, l1)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	iU = Fn9955(m, 9077960, 17, 8, 1, l1)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	iW = Fn9955(m, 9127621, 13, 9, 1, l1)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	iY = Fn9955(m, 9191665, 13, 10, 1, l1)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	i0 = Fn9955(m, 9014241, 13, 11, 1, l1)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	i2 = Fn9955(m, 9191941, 13, 12, 1, l1)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	bD = 13
	i4 = Fn9955(m, 9127204, bD, bD, 1, l1)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	i6 = Fn9955(m, 9101099, 13, 14, 1, l1)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	i8 = Fn9955(m, 9065878, 14, 15, 1, l1)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	ja = Fn9955(m, 9210889, 18, 9, 1, l1)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	jc = Fn9955(m, 9079286, 13, 16, 1, l1)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	je = Fn9955(m, 9069231, 13, 17, 1, l1)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	jg = Fn9955(m, 9067435, 14, 18, 1, l1)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	ji = Fn9955(m, 9101000, 14, 19, 1, l1)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	jk = Fn9955(m, 9101046, 14, 20, 1, l1)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	jm = Fn9955(m, 9069473, 17, 0, 1, l1)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	jo = Fn9955(m, 9023913, 15, 21, 1, l1)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	bE = 1
	jq = Fn9955(m, 9085013, 12, bE, bE, l1)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	js = Fn9955(m, 9039762, 12, 2, 1, l1)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	ju = Fn9955(m, 9072432, 18, 4, 1, l1)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	jw = Fn9955(m, 9051261, 12, 8, 1, l1)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	bF = 16
	jy = Fn9955(m, 9024790, bF, bF, 1, l1)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	jA = Fn9955(m, 9051456, 14, 32, 1, l1)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	jC = Fn9955(m, 9107427, 12, 64, 1, l1)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	jE = Fn9955(m, 9083032, 8, -1, 1, l1)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	bG = 1
	jG = Fn9955(m, 9064790, 13, bG, bG, l1)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	jI = Fn9955(m, 9084997, 15, 2, 1, l1)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	jK = Fn9955(m, 9089633, 12, 4, 1, l1)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	jM = Fn9955(m, 9051245, 15, 8, 1, l1)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	jO = Fn9955(m, 9052469, 12, 16, 1, l1)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	jQ = Fn9955(m, 9116160, 16, 32, 1, l1)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	jS = Fn9955(m, 9134496, 10, 64, 1, l1)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	jU = Fn9955(m, 9082976, 11, -1, 1, l1)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	jW = Fn9955(m, 9094882, 9, 0, 1, l1)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	bH = 1
	jY = Fn9955(m, 9022470, 9, bH, bH, l1)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	j0 = Fn9955(m, 9027462, 8, 2, 1, l1)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	j2 = Fn9955(m, 9054568, 7, 3, 1, l1)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	j4 = Fn9955(m, 9097980, 11, 4, 1, l1)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	j6 = Fn9955(m, 9118041, 10, 5, 1, l1)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	j8 = Fn9955(m, 9068710, 8, 6, 1, l1)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	ka = Fn9955(m, 9094780, 9, 7, 1, l1)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	kc = Fn9955(m, 9070124, 8, 0, 1, l1)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	bI = 8
	ke = Fn9955(m, 9060468, bI, bI, 1, l1)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	kg = Fn9955(m, 9083768, 8, 16, 1, l1)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	ki = Fn9955(m, 9070397, 10, 24, 1, l1)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	kk = Fn9955(m, 9090712, 8, 32, 1, l1)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	km = Fn9955(m, 9095172, 10, 40, 1, l1)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	ko = Fn9955(m, 9055028, 7, 48, 1, l1)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	kq = Fn9955(m, 9038444, 8, 56, 1, l1)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	ks = Fn9955(m, 9067348, 8, 64, 1, l1)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	ku = Fn9955(m, 9070361, 8, 72, 1, l1)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	kw = Fn9955(m, 9018525, 12, 80, 1, l1)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	ky = Fn9955(m, 9208106, 10, 128, 1, l1)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	kA = Fn9955(m, 9202892, 10, 136, 1, l1)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	kC = Fn9955(m, 9191710, 10, 144, 1, l1)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	kE = Fn9955(m, 9187641, 10, 152, 1, l1)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	kG = Fn9955(m, 9179215, 10, 160, 1, l1)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	kI = Fn9955(m, 9176466, 10, 168, 1, l1)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	kK = Fn9955(m, 9168106, 10, 176, 1, l1)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	kM = Fn9955(m, 9166296, 10, 184, 1, l1)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	bJ = 1
	kO = Fn9955(m, 9122022, 7, bJ, bJ, l1)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	kQ = Fn9955(m, 9043593, 8, 2, 1, l1)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	kS = Fn9955(m, 9013576, 10, 4, 1, l1)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	kU = Fn9955(m, 9013607, 10, 8, 1, l1)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	kW = Fn9955(m, 9028394, 10, 16, 1, l1)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	kY = Fn9955(m, 9058232, 10, 32, 1, l1)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	k0 = Fn9955(m, 9028699, 12, 0, 1, l1)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	bK = 1
	k2 = Fn9955(m, 9028590, 13, bK, bK, l1)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	k4 = Fn9955(m, 9091229, 12, 2, 1, l1)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	bL = 1
	k6 = Fn9955(m, 9112645, 16, bL, bL, l1)
	a = m.M
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	k8 = Fn9955(m, 9112854, 17, 2, 1, l1)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	la = Fn9955(m, 9073934, 18, 4, 1, l1)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	lc = Fn9955(m, 9112940, 17, 8, 1, l1)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	le = Fn9955(m, 9083028, 12, 15, 1, l1)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	lg = Fn9955(m, 9015838, 8, 127, 1, l1)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	li = Fn9955(m, 9109478, 8, 0, 1, l1)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	bM = 1
	lk = Fn9955(m, 9128529, 10, bM, bM, l1)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	lm = Fn9955(m, 9110916, 7, 2, 1, l1)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	lo = Fn9955(m, 9106180, 10, 3, 1, l1)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	lq = Fn9955(m, 9009632, 11, 4, 1, l1)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	bN = 6
	ls = Fn9955(m, 9083303, bN, bN, 1, l1)
	a = m.M
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	lu = Fn9955(m, 9051687, 11, 5, 1, l1)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	lw = Fn9955(m, 9202602, 7, 131072, 1, l1)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	ly = Fn9955(m, 9191184, 7, 131073, 1, l1)
	a = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	lA = Fn9955(m, 9187281, 7, 131074, 1, l1)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	lC = Fn9955(m, 9178980, 7, 131075, 1, l1)
	a = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	lE = Fn9955(m, 9176362, 7, 131076, 1, l1)
	a = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	lG = Fn9955(m, 9167963, 7, 131077, 1, l1)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	lI = Fn9955(m, 9166246, 7, 131078, 1, l1)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	lK = Fn9955(m, 9202604, 5, 131079, 1, l1)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	lM = Fn9955(m, 9191186, 5, 131080, 1, l1)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	lO = Fn9955(m, 9187283, 5, 131081, 1, l1)
	a = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	lQ = Fn9955(m, 9178982, 5, 131082, 1, l1)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	lS = Fn9955(m, 9176364, 5, 131083, 1, l1)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	lU = Fn9955(m, 9167965, 5, 131084, 1, l1)
	a = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	lW = Fn9955(m, 9166248, 5, 131085, 1, l1)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	lY = Fn9955(m, 9202618, 7, 131086, 1, l1)
	a = m.M
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	l2 = Fn9955(m, 9191211, 7, 131087, 1, l1)
	a = m.M
	l3 = m.ExcPending
	if l3 != 0 {
		goto a
	}
	l4 = Fn9955(m, 9187297, 7, 131088, 1, l1)
	a = m.M
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	l6 = Fn9955(m, 9178996, 7, 131089, 1, l1)
	a = m.M
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	l8 = Fn9955(m, 9176378, 7, 131090, 1, l1)
	a = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	ma = Fn9955(m, 9167979, 7, 131091, 1, l1)
	a = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	mc = Fn9955(m, 9166254, 7, 131092, 1, l1)
	a = m.M
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	me = Fn9955(m, 9162456, 7, 131093, 1, l1)
	a = m.M
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	mg = Fn9955(m, 9159943, 7, 131094, 1, l1)
	a = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	mi = Fn9955(m, 9209992, 8, 131095, 1, l1)
	a = m.M
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	mk = Fn9955(m, 9204837, 8, 131096, 1, l1)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	mm = Fn9955(m, 9193683, 8, 131097, 1, l1)
	a = m.M
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	mo = Fn9955(m, 9202620, 5, 131098, 1, l1)
	a = m.M
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	mq = Fn9955(m, 9191213, 5, 131099, 1, l1)
	a = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	ms = Fn9955(m, 9187299, 5, 131100, 1, l1)
	a = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	mu = Fn9955(m, 9178998, 5, 131101, 1, l1)
	a = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	mw = Fn9955(m, 9176380, 5, 131102, 1, l1)
	a = m.M
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	my = Fn9955(m, 9167981, 5, 131103, 1, l1)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	mA = Fn9955(m, 9166256, 5, 131104, 1, l1)
	a = m.M
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	mC = Fn9955(m, 9162458, 5, 131105, 1, l1)
	a = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	mE = Fn9955(m, 9159945, 5, 131106, 1, l1)
	a = m.M
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	mG = Fn9955(m, 9209994, 6, 131107, 1, l1)
	a = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	mI = Fn9955(m, 9204839, 6, 131108, 1, l1)
	a = m.M
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	mK = Fn9955(m, 9193685, 6, 131109, 1, l1)
	a = m.M
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	mM = Fn9955(m, 9053989, 6, 131110, 1, l1)
	a = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	mO = Fn9955(m, 9053974, 6, 131111, 1, l1)
	a = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	mQ = Fn9955(m, 9026576, 7, 131112, 1, l1)
	a = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	mS = Fn9955(m, 9026660, 5, 131113, 1, l1)
	a = m.M
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	mU = Fn9955(m, 9026588, 5, 131114, 1, l1)
	a = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	mW = Fn9955(m, 9077765, 10, 131115, 1, l1)
	a = m.M
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	mY = Fn9955(m, 9134484, 3, 131116, 1, l1)
	a = m.M
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	m0 = Fn9955(m, 9026572, 11, 131120, 1, l1)
	a = m.M
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	m2 = Fn9955(m, 9026656, 9, 131118, 1, l1)
	a = m.M
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	m4 = Fn9955(m, 9026584, 9, 131121, 1, l1)
	a = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	m6 = Fn9955(m, 9039673, 10, 131119, 1, l1)
	a = m.M
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	m8 = Fn9955(m, 9053996, 8, 262159, 1, l1)
	a = m.M
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	na = Fn9955(m, 9063721, 9, 65536, 1, l1)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	nc = Fn9955(m, 9067262, 7, 65537, 1, l1)
	a = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	ne = Fn9955(m, 9055009, 7, 327680, 1, l1)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	ng = Fn9955(m, 9055017, 6, 327681, 1, l1)
	a = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	ni = Fn9955(m, 9054012, 6, 327682, 1, l1)
	a = m.M
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	nk = Fn9955(m, 9054019, 5, 327683, 1, l1)
	a = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	nm = Fn9955(m, 9029245, 7, 14, 1, l1)
	a = m.M
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	no = *(*int32)(unsafe.Add(a, _consts[3]))
	np = Fn11258(m, no, 8452847, 5)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(np)))
	nq = *(*int32)(unsafe.Add(a, _consts[4]))
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+328))
	bP = 0
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	nt = Fn9728(m, bO+32, nr, bP, base.B2i32(ns != 2), 1, bP)
	a = m.M
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	nv = *(*int32)(unsafe.Add(a, _consts[3]))
	nw = Fn11258(m, nv, 8820146, 8)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(nw)))
	nx = *(*int32)(unsafe.Add(a, _consts[4]))
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+336))
	bR = 2
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	bS = 0
	J = Fn9728(m, bQ+32, ny, bR, base.B2i32(nz != bR), bS, bS)
	a = m.M
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, _consts[4]))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+364))
	*(*int32)(unsafe.Add(a, uint32(J)+40)) = bU
	nB = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	if nB&64 != 0 {
		goto D
	}
	bV = 262
E:
	*(*int32)(unsafe.Add(a, uint32(J)+48)) = bV
	nC = *(*int32)(unsafe.Add(a, uint32(bT)+340))
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = nC
	ai = Fn9441(m, 152)
	a = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 562640715776
	*(*int64)(unsafe.Add(a, uint32(ai))) = 644245094401
	base.MemoryCopy(m, ai+16, int32(8944175), int32(131))
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(ai)+147)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(J)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(J)+64)) = ai
	nE = 25643208
	nF = *(*int32)(unsafe.Add(a, _consts[4]))
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+112))
	*(*int32)(unsafe.Add(a, uint32(J)+56)) = nG
	nH = *(*int32)(unsafe.Add(a, _consts[3]))
	nI = Fn11258(m, nH, 8818104, 9)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(nI)))
	nJ = *(*int32)(unsafe.Add(a, _consts[4]))
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+336))
	bX = 2
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	K = Fn9728(m, bW+32, nK, bX, base.B2i32(nL != bX), aK, aK)
	a = m.M
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, _consts[4]))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+380))
	*(*int32)(unsafe.Add(a, uint32(K)+40)) = bZ
	nN = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	if nN&64 != 0 {
		goto F
	}
	b0 = 262
G:
	*(*int32)(unsafe.Add(a, uint32(K)+48)) = b0
	nO = *(*int32)(unsafe.Add(a, uint32(bY)+340))
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = nO
	o = Fn9441(m, 72)
	a = m.M
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 206158430208
	*(*int64)(unsafe.Add(a, uint32(o))) = 644245094401
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+64)) = uint8(aL)
	B9 = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(o)+56)) = B9
	Ca = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(o)+48)) = Ca
	Cb = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = Cb
	Cc = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = Cc
	Cd = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = Cd
	Ce = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = Ce
	*(*int32)(unsafe.Add(a, uint32(K)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(K)+64)) = o
	nQ = 25643208
	nR = *(*int32)(unsafe.Add(a, _consts[4]))
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+112))
	*(*int32)(unsafe.Add(a, uint32(K)+56)) = nS
	nT = *(*int32)(unsafe.Add(a, _consts[3]))
	nU = Fn11258(m, nT, 8524105, 14)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(nU)))
	nV = *(*int32)(unsafe.Add(a, _consts[4]))
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+336))
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	aM = Fn9728(m, b1+32, nW, 1, base.B2i32(nX != 2), aL, aL)
	a = m.M
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[4]))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+368))
	*(*int32)(unsafe.Add(a, uint32(aM)+40)) = b3
	nZ = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if nZ&64 != 0 {
		goto H
	}
	b4 = 262
I:
	*(*int32)(unsafe.Add(a, uint32(aM)+48)) = b4
	n0 = *(*int32)(unsafe.Add(a, uint32(b2)+340))
	*(*int32)(unsafe.Add(a, uint32(aM)+32)) = n0
	n1 = *(*int32)(unsafe.Add(a, _consts[3]))
	n2 = Fn11258(m, n1, 8711359, 7)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(n2)))
	n3 = *(*int32)(unsafe.Add(a, _consts[4]))
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+336))
	b6 = 2
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	b7 = 0
	L = Fn9728(m, b5+32, n4, b6, base.B2i32(n5 != b6), b7, b7)
	a = m.M
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	B = Fn9441(m, 48)
	a = m.M
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 133143986176
	*(*int64)(unsafe.Add(a, uint32(B))) = 644245094401
	n8 = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+47)) = uint8(n8)
	Cf = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = Cf
	Cg = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = Cg
	Ch = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = Ch
	Ci = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(B)+39)) = Ci
	*(*int32)(unsafe.Add(a, uint32(L)+40)) = B
	b8 = 262
	*(*int32)(unsafe.Add(a, uint32(L)+48)) = b8
	aN = *(*int32)(unsafe.Add(a, _consts[4]))
	n9 = *(*int32)(unsafe.Add(a, uint32(aN)+112))
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = n9
	b9 = *(*int32)(unsafe.Add(a, uint32(aN)+380))
	*(*int32)(unsafe.Add(a, uint32(L)+64)) = b9
	oa = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	if oa&64 != 0 {
		goto J
	}
	ca = b8
K:
	*(*int32)(unsafe.Add(a, uint32(L)+72)) = ca
	ob = *(*int32)(unsafe.Add(a, uint32(aN)+340))
	*(*int32)(unsafe.Add(a, uint32(L)+56)) = ob
	oc = *(*int32)(unsafe.Add(a, _consts[3]))
	od = Fn11258(m, oc, 8865679, 11)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(od)))
	oe = *(*int32)(unsafe.Add(a, _consts[4]))
	of = *(*int32)(unsafe.Add(a, uint32(oe)+336))
	cc = 2
	og = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	cd = 0
	N = Fn9728(m, cb+32, of, cc, base.B2i32(og != cc), cd, cd)
	a = m.M
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, _consts[4]))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+364))
	*(*int32)(unsafe.Add(a, uint32(N)+40)) = cf
	oi = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if oi&64 != 0 {
		goto L
	}
	cg = 262
M:
	*(*int32)(unsafe.Add(a, uint32(N)+48)) = cg
	oj = *(*int32)(unsafe.Add(a, uint32(ce)+340))
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = oj
	h = Fn9441(m, 80)
	a = m.M
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 240518168576
	*(*int64)(unsafe.Add(a, uint32(h))) = 644245094401
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+72)) = uint8(aO)
	Cj = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(h)+64)) = Cj
	Ck = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = Ck
	Cl = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = Cl
	Cm = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = Cm
	Cn = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = Cn
	Co = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = Co
	Cp = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = Cp
	*(*int32)(unsafe.Add(a, uint32(N)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(N)+64)) = h
	ol = 25643208
	om = *(*int32)(unsafe.Add(a, _consts[4]))
	on = *(*int32)(unsafe.Add(a, uint32(om)+112))
	*(*int32)(unsafe.Add(a, uint32(N)+56)) = on
	oo = *(*int32)(unsafe.Add(a, _consts[3]))
	op = Fn11258(m, oo, 8866286, 11)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(op)))
	oq = *(*int32)(unsafe.Add(a, _consts[4]))
	or = *(*int32)(unsafe.Add(a, uint32(oq)+336))
	ci = 2
	os = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	O = Fn9728(m, ch+32, or, ci, base.B2i32(os != ci), aO, aO)
	a = m.M
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, _consts[4]))
	cj = *(*int32)(unsafe.Add(a, uint32(aP)+364))
	*(*int32)(unsafe.Add(a, uint32(O)+40)) = cj
	ou = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	if ou&64 != 0 {
		goto N
	}
	ck = 262
O:
	*(*int32)(unsafe.Add(a, uint32(O)+48)) = ck
	ov = *(*int32)(unsafe.Add(a, uint32(aP)+340))
	*(*int32)(unsafe.Add(a, uint32(O)+32)) = ov
	*(*int32)(unsafe.Add(a, uint32(O)+64)) = h
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ow&64 != 0 {
		goto P
	}
	ox = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ox + 1
	cl = 262
Q:
	*(*int32)(unsafe.Add(a, uint32(O)+72)) = cl
	oy = *(*int32)(unsafe.Add(a, uint32(aP)+112))
	*(*int32)(unsafe.Add(a, uint32(O)+56)) = oy
	oz = *(*int32)(unsafe.Add(a, _consts[3]))
	oA = Fn11258(m, oz, 8740836, 13)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(oA)))
	oB = *(*int32)(unsafe.Add(a, _consts[4]))
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+328))
	cn = 0
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	oE = Fn9728(m, cm+32, oC, cn, base.B2i32(oD != 2), 1, cn)
	a = m.M
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	oG = *(*int32)(unsafe.Add(a, _consts[3]))
	oH = Fn11258(m, oG, 8404712, 15)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(oH)))
	oI = *(*int32)(unsafe.Add(a, _consts[4]))
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+328))
	cp = 0
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	oL = Fn9728(m, co+32, oJ, cp, base.B2i32(oK != 2), 1, cp)
	a = m.M
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	oN = *(*int32)(unsafe.Add(a, _consts[3]))
	oO = Fn11258(m, oN, 8437260, 18)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(oO)))
	oP = *(*int32)(unsafe.Add(a, _consts[4]))
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+336))
	cr = 2
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	cs = 0
	P = Fn9728(m, cq+32, oQ, cr, base.B2i32(oR != cr), cs, cs)
	a = m.M
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, _consts[4]))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+376))
	*(*int32)(unsafe.Add(a, uint32(P)+40)) = cu
	oT = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	if oT&64 != 0 {
		goto R
	}
	cv = 262
S:
	*(*int32)(unsafe.Add(a, uint32(P)+48)) = cv
	oU = *(*int32)(unsafe.Add(a, uint32(ct)+340))
	*(*int32)(unsafe.Add(a, uint32(P)+32)) = oU
	C = Fn9441(m, 56)
	a = m.M
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(C))) = 644245094401
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+48)) = uint8(aQ)
	Cq = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = Cq
	Cr = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = Cr
	Cs = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = Cs
	Ct = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(C)+40)) = Ct
	*(*int32)(unsafe.Add(a, uint32(P)+64)) = C
	*(*int32)(unsafe.Add(a, uint32(P)+72)) = 262
	oW = 25643208
	oX = *(*int32)(unsafe.Add(a, _consts[4]))
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+112))
	*(*int32)(unsafe.Add(a, uint32(P)+56)) = oY
	oZ = *(*int32)(unsafe.Add(a, _consts[3]))
	o0 = Fn11258(m, oZ, 8716229, 9)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(o0)))
	o1 = *(*int32)(unsafe.Add(a, _consts[4]))
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)+336))
	cx = 2
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	Q = Fn9728(m, cw+32, o2, cx, base.B2i32(o3 != cx), aQ, aQ)
	a = m.M
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	F = Fn9441(m, 40)
	a = m.M
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 94489280512
	*(*int64)(unsafe.Add(a, uint32(F))) = 644245094401
	o6 = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+38)) = uint8(o6)
	Cu = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = Cu
	Cv = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = Cv
	Cw = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(F)+30)) = Cw
	*(*int32)(unsafe.Add(a, uint32(Q)+40)) = F
	cy = 262
	*(*int32)(unsafe.Add(a, uint32(Q)+48)) = cy
	aR = *(*int32)(unsafe.Add(a, _consts[4]))
	o7 = *(*int32)(unsafe.Add(a, uint32(aR)+112))
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = o7
	cz = *(*int32)(unsafe.Add(a, uint32(aR)+380))
	*(*int32)(unsafe.Add(a, uint32(Q)+64)) = cz
	o8 = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	if o8&64 != 0 {
		goto T
	}
	cA = cy
U:
	*(*int32)(unsafe.Add(a, uint32(Q)+72)) = cA
	o9 = *(*int32)(unsafe.Add(a, uint32(aR)+340))
	*(*int32)(unsafe.Add(a, uint32(Q)+56)) = o9
	pa = *(*int32)(unsafe.Add(a, _consts[3]))
	pb = Fn11258(m, pa, 8608535, 10)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(pb)))
	pc = *(*int32)(unsafe.Add(a, _consts[4]))
	pd = *(*int32)(unsafe.Add(a, uint32(pc)+336))
	cC = 2
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	cD = 0
	R = Fn9728(m, cB+32, pd, cC, base.B2i32(pe != cC), cD, cD)
	a = m.M
	pf = m.ExcPending
	if pf != 0 {
		goto a
	}
	l = Fn9441(m, 40)
	a = m.M
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 85899345920
	*(*int64)(unsafe.Add(a, uint32(l))) = 644245094401
	ph = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+36)) = uint8(ph)
	Cx = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = Cx
	Cy = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = Cy
	pi = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = pi
	*(*int32)(unsafe.Add(a, uint32(R)+40)) = l
	cE = 262
	*(*int32)(unsafe.Add(a, uint32(R)+48)) = cE
	aS = *(*int32)(unsafe.Add(a, _consts[4]))
	pj = *(*int32)(unsafe.Add(a, uint32(aS)+112))
	*(*int32)(unsafe.Add(a, uint32(R)+32)) = pj
	cF = *(*int32)(unsafe.Add(a, uint32(aS)+380))
	*(*int32)(unsafe.Add(a, uint32(R)+64)) = cF
	pk = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	if pk&64 != 0 {
		goto V
	}
	cG = cE
W:
	*(*int32)(unsafe.Add(a, uint32(R)+72)) = cG
	pl = *(*int32)(unsafe.Add(a, uint32(aS)+340))
	*(*int32)(unsafe.Add(a, uint32(R)+56)) = pl
	pm = *(*int32)(unsafe.Add(a, _consts[3]))
	pn = Fn11258(m, pm, 8746962, 7)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(pn)))
	po = *(*int32)(unsafe.Add(a, _consts[4]))
	pp = *(*int32)(unsafe.Add(a, uint32(po)+336))
	cI = 2
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	cJ = 0
	S = Fn9728(m, cH+32, pp, cI, base.B2i32(pq != cI), cJ, cJ)
	a = m.M
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(S)+40)) = l
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if ps&64 != 0 {
		goto X
	}
	pt = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = pt + 1
	cK = 262
Y:
	*(*int32)(unsafe.Add(a, uint32(S)+48)) = cK
	aT = *(*int32)(unsafe.Add(a, _consts[4]))
	pu = *(*int32)(unsafe.Add(a, uint32(aT)+112))
	*(*int32)(unsafe.Add(a, uint32(S)+32)) = pu
	cL = *(*int32)(unsafe.Add(a, uint32(aT)+380))
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = cL
	pv = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	if pv&64 != 0 {
		goto Z
	}
	cM = 262
aa:
	*(*int32)(unsafe.Add(a, uint32(S)+72)) = cM
	pw = *(*int32)(unsafe.Add(a, uint32(aT)+340))
	*(*int32)(unsafe.Add(a, uint32(S)+56)) = pw
	px = *(*int32)(unsafe.Add(a, _consts[3]))
	py = Fn11258(m, px, 8836380, 9)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(py)))
	pz = *(*int32)(unsafe.Add(a, _consts[4]))
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+336))
	cO = 2
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	cP = 0
	T = Fn9728(m, cN+32, pA, cO, base.B2i32(pB != cO), cP, cP)
	a = m.M
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	G = Fn9441(m, 40)
	a = m.M
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 94489280512
	*(*int64)(unsafe.Add(a, uint32(G))) = 644245094401
	pE = 0
	*(*uint8)(unsafe.Add(a, uint32(G)+38)) = uint8(pE)
	Cz = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = Cz
	CA = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = CA
	CB = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(G)+30)) = CB
	*(*int32)(unsafe.Add(a, uint32(T)+40)) = G
	cQ = 262
	*(*int32)(unsafe.Add(a, uint32(T)+48)) = cQ
	az = *(*int32)(unsafe.Add(a, _consts[4]))
	pF = *(*int32)(unsafe.Add(a, uint32(az)+112))
	*(*int32)(unsafe.Add(a, uint32(T)+32)) = pF
	cR = *(*int32)(unsafe.Add(a, uint32(az)+380))
	*(*int32)(unsafe.Add(a, uint32(T)+64)) = cR
	pG = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	if pG&64 != 0 {
		goto ab
	}
	cS = cQ
ac:
	*(*int32)(unsafe.Add(a, uint32(T)+72)) = cS
	pH = *(*int32)(unsafe.Add(a, uint32(az)+340))
	*(*int32)(unsafe.Add(a, uint32(T)+56)) = pH
	pI = *(*int32)(unsafe.Add(a, uint32(az)+336))
	pJ = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	cT = 0
	U = Fn9728(m, bd+24, pI, 2, base.B2i32(pJ&-256 != 2147483392), cT, cT)
	a = m.M
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
	n = Fn9441(m, 72)
	a = m.M
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 210453397504
	*(*int64)(unsafe.Add(a, uint32(n))) = 644245094401
	pM = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+65)) = uint8(pM)
	pN = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	*(*uint8)(unsafe.Add(a, uint32(n)+64)) = uint8(pN)
	CC = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(n)+56)) = CC
	CD = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = CD
	CE = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = CE
	CF = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = CF
	CG = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = CG
	CH = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = CH
	*(*int32)(unsafe.Add(a, uint32(U)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(U)+40)) = n
	pO = *(*int32)(unsafe.Add(a, _consts[4]))
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+112))
	*(*int32)(unsafe.Add(a, uint32(U)+32)) = pP
	V = Fn9441(m, 24)
	a = m.M
	pQ = m.ExcPending
	if pQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 12884901888
	*(*int64)(unsafe.Add(a, uint32(V))) = 644245094401
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(V)+19)) = uint8(aU)
	pR = int32(*(*uint16)(unsafe.Add(a, _consts[42])))
	*(*uint16)(unsafe.Add(a, uint32(V)+16)) = uint16(pR)
	pS = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	*(*uint8)(unsafe.Add(a, uint32(V)+18)) = uint8(pS)
	*(*int32)(unsafe.Add(a, uint32(U)+64)) = V
	*(*int32)(unsafe.Add(a, uint32(U)+72)) = 262
	cU = *(*int32)(unsafe.Add(a, _consts[4]))
	pT = *(*int32)(unsafe.Add(a, uint32(cU)+340))
	*(*int32)(unsafe.Add(a, uint32(U)+56)) = pT
	pU = *(*int32)(unsafe.Add(a, uint32(cU)+336))
	pV = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	W = Fn9728(m, bh+24, pU, 2, base.B2i32(pV&-256 != 2147483392), aU, aU)
	a = m.M
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, _consts[4]))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+368))
	*(*int32)(unsafe.Add(a, uint32(W)+40)) = cW
	pX = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	if pX&64 != 0 {
		goto ad
	}
	cX = 262
ae:
	*(*int32)(unsafe.Add(a, uint32(W)+48)) = cX
	pY = *(*int32)(unsafe.Add(a, uint32(cV)+340))
	*(*int32)(unsafe.Add(a, uint32(W)+32)) = pY
	f = Fn9441(m, 56)
	a = m.M
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 141733920768
	*(*int64)(unsafe.Add(a, uint32(f))) = 644245094401
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+49)) = uint8(aV)
	CI = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = CI
	CJ = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = CJ
	CK = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = CK
	CL = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = CL
	p0 = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(p0)
	*(*int32)(unsafe.Add(a, uint32(W)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(W)+72)) = 262
	cY = *(*int32)(unsafe.Add(a, _consts[4]))
	p1 = *(*int32)(unsafe.Add(a, uint32(cY)+112))
	*(*int32)(unsafe.Add(a, uint32(W)+56)) = p1
	p2 = *(*int32)(unsafe.Add(a, uint32(cY)+336))
	p3 = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	X = Fn9728(m, bi+24, p2, 2, base.B2i32(p3&-256 != 2147483392), aV, aV)
	a = m.M
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[4]))
	cZ = *(*int32)(unsafe.Add(a, uint32(aA)+368))
	*(*int32)(unsafe.Add(a, uint32(X)+40)) = cZ
	p5 = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	if p5&64 != 0 {
		goto af
	}
	c0 = 262
ag:
	*(*int32)(unsafe.Add(a, uint32(X)+48)) = c0
	p6 = *(*int32)(unsafe.Add(a, uint32(aA)+340))
	*(*int32)(unsafe.Add(a, uint32(X)+32)) = p6
	*(*int32)(unsafe.Add(a, uint32(X)+64)) = f
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if p7&64 != 0 {
		goto ah
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = p8 + 1
	c1 = 262
ai:
	*(*int32)(unsafe.Add(a, uint32(X)+72)) = c1
	p9 = *(*int32)(unsafe.Add(a, uint32(aA)+112))
	*(*int32)(unsafe.Add(a, uint32(X)+56)) = p9
	qa = *(*int32)(unsafe.Add(a, uint32(aA)+336))
	qb = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	c2 = 0
	Y = Fn9728(m, bj+24, qa, 2, base.B2i32(qb&-256 != 2147483392), c2, c2)
	a = m.M
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, _consts[4]))
	c3 = *(*int32)(unsafe.Add(a, uint32(aB)+368))
	*(*int32)(unsafe.Add(a, uint32(Y)+40)) = c3
	qd = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	if qd&64 != 0 {
		goto aj
	}
	c4 = 262
ak:
	*(*int32)(unsafe.Add(a, uint32(Y)+48)) = c4
	qe = *(*int32)(unsafe.Add(a, uint32(aB)+340))
	*(*int32)(unsafe.Add(a, uint32(Y)+32)) = qe
	*(*int32)(unsafe.Add(a, uint32(Y)+64)) = f
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if qf&64 != 0 {
		goto al
	}
	qg = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = qg + 1
	c5 = 262
am:
	*(*int32)(unsafe.Add(a, uint32(Y)+72)) = c5
	qh = *(*int32)(unsafe.Add(a, uint32(aB)+112))
	*(*int32)(unsafe.Add(a, uint32(Y)+56)) = qh
	qi = *(*int32)(unsafe.Add(a, uint32(aB)+336))
	qj = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	c6 = 0
	Z = Fn9728(m, bk+24, qi, 2, base.B2i32(qj&-256 != 2147483392), c6, c6)
	a = m.M
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, _consts[4]))
	c7 = *(*int32)(unsafe.Add(a, uint32(aC)+368))
	*(*int32)(unsafe.Add(a, uint32(Z)+40)) = c7
	ql = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if ql&64 != 0 {
		goto an
	}
	c8 = 262
ao:
	*(*int32)(unsafe.Add(a, uint32(Z)+48)) = c8
	qm = *(*int32)(unsafe.Add(a, uint32(aC)+340))
	*(*int32)(unsafe.Add(a, uint32(Z)+32)) = qm
	*(*int32)(unsafe.Add(a, uint32(Z)+64)) = f
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if qn&64 != 0 {
		goto ap
	}
	qo = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = qo + 1
	c9 = 262
aq:
	*(*int32)(unsafe.Add(a, uint32(Z)+72)) = c9
	qp = *(*int32)(unsafe.Add(a, uint32(aC)+112))
	*(*int32)(unsafe.Add(a, uint32(Z)+56)) = qp
	qq = *(*int32)(unsafe.Add(a, uint32(aC)+336))
	qr = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	da = 0
	aa = Fn9728(m, bm+24, qq, 2, base.B2i32(qr&-256 != 2147483392), da, da)
	a = m.M
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, _consts[4]))
	db = *(*int32)(unsafe.Add(a, uint32(aW)+368))
	*(*int32)(unsafe.Add(a, uint32(aa)+40)) = db
	qt = *(*int32)(unsafe.Add(a, uint32(db)+4))
	if qt&64 != 0 {
		goto ar
	}
	dc = 262
as:
	*(*int32)(unsafe.Add(a, uint32(aa)+48)) = dc
	qu = *(*int32)(unsafe.Add(a, uint32(aW)+340))
	*(*int32)(unsafe.Add(a, uint32(aa)+32)) = qu
	*(*int32)(unsafe.Add(a, uint32(aa)+64)) = f
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if qv&64 != 0 {
		goto at
	}
	qw = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = qw + 1
	dd = 262
au:
	*(*int32)(unsafe.Add(a, uint32(aa)+72)) = dd
	qx = *(*int32)(unsafe.Add(a, uint32(aW)+112))
	*(*int32)(unsafe.Add(a, uint32(aa)+56)) = qx
	base.MemoryFill(m, j+4, int32(0), int32(332))
	qy = *(*int32)(unsafe.Add(a, _consts[49]))
	qz = m.T0[qy].(func(*base.Module, int32, int32, int32) int32)(m, 8514414, 22, 1)
	a = m.M
	qA = m.ExcPending
	if qA != 0 {
		goto a
	}
	de = 0
	*(*int32)(unsafe.Add(a, uint32(j)+324)) = de
	*(*int32)(unsafe.Add(a, uint32(j)+244)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = qz
	aX = Fn9623(m, j+4, de, 32800)
	a = m.M
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	qC = *(*int32)(unsafe.Add(a, _consts[49]))
	aj = m.T0[qC].(func(*base.Module, int32, int32, int32) int32)(m, 8549708, 22, 1)
	a = m.M
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	aY = 0
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	qF = Fn9728(m, aX+304, aj, aY, base.B2i32(qE != 2), aY, aY)
	a = m.M
	qG = m.ExcPending
	if qG != 0 {
		goto a
	}
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+4)))
	if qH&64 != 0 {
		goto e
	}
	qI = *(*int32)(unsafe.Add(a, uint32(aj)))
	df = qI - 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = df
	if df != 0 {
		goto e
	}
	Fn28045(m, aj)
	a = m.M
e:
	qJ = 25563660
	*(*int32)(unsafe.Add(a, _consts[50])) = aX
	base.MemoryCopy(m, int32(25563556), int32(23223184), int32(104))
	*(*int32)(unsafe.Add(a, _consts[51])) = 6278
	*(*int32)(unsafe.Add(a, _consts[52])) = 6279
	*(*int32)(unsafe.Add(a, _consts[53])) = 6280
	*(*int32)(unsafe.Add(a, _consts[54])) = 6281
	*(*int32)(unsafe.Add(a, _consts[55])) = 6282
	*(*int32)(unsafe.Add(a, _consts[56])) = 6283
	qK = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(qK)+252)) = 6284
	qL = *(*int32)(unsafe.Add(a, _consts[57]))
	base.MemoryFill(m, j+4, int32(0), int32(332))
	qM = *(*int32)(unsafe.Add(a, _consts[49]))
	qN = m.T0[qM].(func(*base.Module, int32, int32, int32) int32)(m, 8593073, 14, 1)
	a = m.M
	qO = m.ExcPending
	if qO != 0 {
		goto a
	}
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(j)+324)) = dg
	*(*int32)(unsafe.Add(a, uint32(j)+244)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = qN
	qP = Fn9623(m, j+4, qL, dg)
	a = m.M
	qQ = m.ExcPending
	if qQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = qP
	dh = 0
	z = Fn9974(m, 8868045, dh, dh)
	a = m.M
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	Fn9976(m, z, 8633771, 0)
	a = m.M
	qS = m.ExcPending
	if qS != 0 {
		goto a
	}
	Fn9976(m, z, 8633728, 0)
	a = m.M
	qT = m.ExcPending
	if qT != 0 {
		goto a
	}
	Fn9976(m, z, 8684818, 0)
	a = m.M
	qU = m.ExcPending
	if qU != 0 {
		goto a
	}
	Fn9976(m, z, 8937836, 0)
	a = m.M
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	Fn9976(m, z, 8633732, 0)
	a = m.M
	qW = m.ExcPending
	if qW != 0 {
		goto a
	}
	Fn9976(m, z, 8633775, 0)
	a = m.M
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	Fn9976(m, z, 8393342, 0)
	a = m.M
	qY = m.ExcPending
	if qY != 0 {
		goto a
	}
	Fn9976(m, z, 8393325, 0)
	a = m.M
	qZ = m.ExcPending
	if qZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = z
	di = 0
	aZ = Fn9974(m, 8654379, di, di)
	a = m.M
	q0 = m.ExcPending
	if q0 != 0 {
		goto a
	}
	Fn9976(m, aZ, 8764881, 0)
	a = m.M
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
	Fn9976(m, aZ, 8764870, 0)
	a = m.M
	q2 = m.ExcPending
	if q2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = aZ
	Fn11412(m, 23084320, l1, l0)
	a = m.M
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	q4 = Fn11518(m, 6230, 0, 8433699, l1)
	a = m.M
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = q4
	base.MemoryFill(m, int32(25563336), int32(0), int32(176))
	*(*int32)(unsafe.Add(a, _consts[62])) = 8192
	Fn11412(m, 22921456, l1, l0)
	a = m.M
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
	q7 = Fn9955(m, 9028793, 8, 0, 1, l1)
	a = m.M
	q8 = m.ExcPending
	if q8 != 0 {
		goto a
	}
	dj = 1
	q9 = Fn9955(m, 9053816, 8, dj, dj, l1)
	a = m.M
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	rb = Fn9955(m, 9120803, 8, 2, 1, l1)
	a = m.M
	rc = m.ExcPending
	if rc != 0 {
		goto a
	}
	dk = 1
	rd = Fn9955(m, 9092125, 7, dk, dk, l1)
	a = m.M
	re = m.ExcPending
	if re != 0 {
		goto a
	}
	rf = Fn9955(m, 9014776, 7, 2, 1, l1)
	a = m.M
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
	rh = Fn9955(m, 9069665, 7, 3, 1, l1)
	a = m.M
	ri = m.ExcPending
	if ri != 0 {
		goto a
	}
	rj = Fn9955(m, 9131560, 7, 4, 1, l1)
	a = m.M
	rk = m.ExcPending
	if rk != 0 {
		goto a
	}
	rl = Fn9955(m, 9030193, 21, 2, 1, l1)
	a = m.M
	rm = m.ExcPending
	if rm != 0 {
		goto a
	}
	rn = Fn9955(m, 9124562, 27, 3, 1, l1)
	a = m.M
	ro = m.ExcPending
	if ro != 0 {
		goto a
	}
	rp = Fn9955(m, 9026693, 25, 10, 1, l1)
	a = m.M
	rq = m.ExcPending
	if rq != 0 {
		goto a
	}
	rr = Fn9955(m, 9045957, 26, 4, 1, l1)
	a = m.M
	rs = m.ExcPending
	if rs != 0 {
		goto a
	}
	rt = Fn9955(m, 9045930, 26, 5, 1, l1)
	a = m.M
	ru = m.ExcPending
	if ru != 0 {
		goto a
	}
	rv = Fn9955(m, 9123620, 24, 6, 1, l1)
	a = m.M
	rw = m.ExcPending
	if rw != 0 {
		goto a
	}
	rx = Fn9955(m, 9040425, 22, 7, 1, l1)
	a = m.M
	ry = m.ExcPending
	if ry != 0 {
		goto a
	}
	rz = Fn9955(m, 9107970, 21, 9, 1, l1)
	a = m.M
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	rB = Fn9955(m, 9123534, 23, 8, 1, l1)
	a = m.M
	rC = m.ExcPending
	if rC != 0 {
		goto a
	}
	dl = 1
	rD = Fn9955(m, 9102995, 21, dl, dl, l1)
	a = m.M
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
	rF = Fn9955(m, 9068452, 27, 0, 1, l1)
	a = m.M
	rG = m.ExcPending
	if rG != 0 {
		goto a
	}
	dm = 1
	rH = Fn9955(m, 9070137, 27, dm, dm, l1)
	a = m.M
	rI = m.ExcPending
	if rI != 0 {
		goto a
	}
	rJ = Fn9955(m, 9054230, 26, 2, 1, l1)
	a = m.M
	rK = m.ExcPending
	if rK != 0 {
		goto a
	}
	dn = 1
	rL = Fn9955(m, 9126614, 18, dn, dn, l1)
	a = m.M
	rM = m.ExcPending
	if rM != 0 {
		goto a
	}
	rN = Fn9955(m, 9105489, 19, 2, 1, l1)
	a = m.M
	rO = m.ExcPending
	if rO != 0 {
		goto a
	}
	rP = Fn9955(m, 9082996, 17, 3, 1, l1)
	a = m.M
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
	do = 1
	rR = Fn9955(m, 9024532, 24, do, do, l1)
	a = m.M
	rS = m.ExcPending
	if rS != 0 {
		goto a
	}
	rT = Fn9955(m, 9030344, 27, 2, 1, l1)
	a = m.M
	rU = m.ExcPending
	if rU != 0 {
		goto a
	}
	rV = Fn9955(m, 9030235, 21, 4, 1, l1)
	a = m.M
	rW = m.ExcPending
	if rW != 0 {
		goto a
	}
	rX = Fn9955(m, 9025649, 31, 127, 1, l1)
	a = m.M
	rY = m.ExcPending
	if rY != 0 {
		goto a
	}
	rZ = Fn9955(m, 9025842, 33, 3, 1, l1)
	a = m.M
	r0 = m.ExcPending
	if r0 != 0 {
		goto a
	}
	r1 = Fn9955(m, 9025737, 33, 5, 1, l1)
	a = m.M
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	r3 = Fn9955(m, 9025807, 34, 57, 1, l1)
	a = m.M
	r4 = m.ExcPending
	if r4 != 0 {
		goto a
	}
	r5 = Fn9955(m, 9025681, 31, 121, 1, l1)
	a = m.M
	r6 = m.ExcPending
	if r6 != 0 {
		goto a
	}
	r7 = Fn9955(m, 9025948, 35, 9, 1, l1)
	a = m.M
	r8 = m.ExcPending
	if r8 != 0 {
		goto a
	}
	r9 = Fn9955(m, 9025912, 35, 17, 1, l1)
	a = m.M
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	sb = Fn9955(m, 9025876, 35, 33, 1, l1)
	a = m.M
	sc = m.ExcPending
	if sc != 0 {
		goto a
	}
	sd = Fn9955(m, 9025771, 35, 65, 1, l1)
	a = m.M
	se = m.ExcPending
	if se != 0 {
		goto a
	}
	sf = Fn9955(m, 9059126, 31, 126, 1, l1)
	a = m.M
	sg = m.ExcPending
	if sg != 0 {
		goto a
	}
	sh = Fn9955(m, 9059359, 33, 2, 1, l1)
	a = m.M
	si = m.ExcPending
	if si != 0 {
		goto a
	}
	sj = Fn9955(m, 9059254, 33, 4, 1, l1)
	a = m.M
	sk = m.ExcPending
	if sk != 0 {
		goto a
	}
	sl = Fn9955(m, 9059324, 34, 120, 1, l1)
	a = m.M
	sm = m.ExcPending
	if sm != 0 {
		goto a
	}
	sn = Fn9955(m, 9059171, 31, 120, 1, l1)
	a = m.M
	so = m.ExcPending
	if so != 0 {
		goto a
	}
	sp = Fn9955(m, 9059465, 35, 8, 1, l1)
	a = m.M
	sq = m.ExcPending
	if sq != 0 {
		goto a
	}
	sr = Fn9955(m, 9059429, 35, 16, 1, l1)
	a = m.M
	ss = m.ExcPending
	if ss != 0 {
		goto a
	}
	st = Fn9955(m, 9059393, 35, 32, 1, l1)
	a = m.M
	su = m.ExcPending
	if su != 0 {
		goto a
	}
	sv = Fn9955(m, 9059288, 35, 64, 1, l1)
	a = m.M
	sw = m.ExcPending
	if sw != 0 {
		goto a
	}
	sx = Fn9955(m, 9184928, 25, 4, 1, l1)
	a = m.M
	sy = m.ExcPending
	if sy != 0 {
		goto a
	}
	sz = Fn9955(m, 9207904, 27, 8, 1, l1)
	a = m.M
	sA = m.ExcPending
	if sA != 0 {
		goto a
	}
	sB = Fn9955(m, 9202697, 27, 16, 1, l1)
	a = m.M
	sC = m.ExcPending
	if sC != 0 {
		goto a
	}
	sD = Fn9955(m, 9191319, 27, 32, 1, l1)
	a = m.M
	sE = m.ExcPending
	if sE != 0 {
		goto a
	}
	sF = Fn9955(m, 9187388, 27, 64, 1, l1)
	a = m.M
	sG = m.ExcPending
	if sG != 0 {
		goto a
	}
	sH = Fn9955(m, 9109898, 25, 0, 1, l1)
	a = m.M
	sI = m.ExcPending
	if sI != 0 {
		goto a
	}
	dp = 1
	sJ = Fn9955(m, 9126563, 30, dp, dp, l1)
	a = m.M
	sK = m.ExcPending
	if sK != 0 {
		goto a
	}
	sL = Fn9955(m, 9105414, 31, 2, 1, l1)
	a = m.M
	sM = m.ExcPending
	if sM != 0 {
		goto a
	}
	sN = Fn9955(m, 9119809, 14, 0, 1, l1)
	a = m.M
	sO = m.ExcPending
	if sO != 0 {
		goto a
	}
	dq = 1
	sP = Fn9955(m, 9053593, 14, dq, dq, l1)
	a = m.M
	sQ = m.ExcPending
	if sQ != 0 {
		goto a
	}
	sR = Fn9955(m, 9053669, 16, 2, 1, l1)
	a = m.M
	sS = m.ExcPending
	if sS != 0 {
		goto a
	}
	dr = 1
	sT = Fn9955(m, 9029472, 14, dr, dr, l1)
	a = m.M
	sU = m.ExcPending
	if sU != 0 {
		goto a
	}
	sV = Fn9955(m, 9168056, 15, 2, 1, l1)
	a = m.M
	sW = m.ExcPending
	if sW != 0 {
		goto a
	}
	sX = Fn9955(m, 9014377, 14, 3, 1, l1)
	a = m.M
	sY = m.ExcPending
	if sY != 0 {
		goto a
	}
	sZ = Fn9955(m, 9066113, 17, 0, 1, l1)
	a = m.M
	s0 = m.ExcPending
	if s0 != 0 {
		goto a
	}
	s1 = Fn9955(m, 9067357, 18, 6, 1, l1)
	a = m.M
	s2 = m.ExcPending
	if s2 != 0 {
		goto a
	}
	s3 = Fn9955(m, 9067304, 18, 17, 1, l1)
	a = m.M
	s4 = m.ExcPending
	if s4 != 0 {
		goto a
	}
	ds = 1
	s5 = Fn9955(m, 9065827, 19, ds, ds, l1)
	a = m.M
	s6 = m.ExcPending
	if s6 != 0 {
		goto a
	}
	s7 = Fn9955(m, 9017786, 18, 255, 1, l1)
	a = m.M
	s8 = m.ExcPending
	if s8 != 0 {
		goto a
	}
	s9 = Fn9955(m, 9079550, 18, 6, 1, l1)
	a = m.M
	ta = m.ExcPending
	if ta != 0 {
		goto a
	}
	tb = Fn9955(m, 9079323, 17, 5, 1, l1)
	a = m.M
	tc = m.ExcPending
	if tc != 0 {
		goto a
	}
	td = Fn9955(m, 9087637, 11, 2, 1, l1)
	a = m.M
	te = m.ExcPending
	if te != 0 {
		goto a
	}
	dt = 1
	tf = Fn9955(m, 9131088, 10, dt, dt, l1)
	a = m.M
	tg = m.ExcPending
	if tg != 0 {
		goto a
	}
	th = Fn9955(m, 9120640, 18, 4, 1, l1)
	a = m.M
	ti = m.ExcPending
	if ti != 0 {
		goto a
	}
	tj = Fn9955(m, 9075179, 20, 8, 1, l1)
	a = m.M
	tk = m.ExcPending
	if tk != 0 {
		goto a
	}
	du = 1
	tl = Fn9955(m, 9091987, 21, du, du, l1)
	a = m.M
	tm = m.ExcPending
	if tm != 0 {
		goto a
	}
	tn = Fn9955(m, 9051100, 21, 2, 1, l1)
	a = m.M
	to = m.ExcPending
	if to != 0 {
		goto a
	}
	tp = Fn9955(m, 9051078, 21, 4, 1, l1)
	a = m.M
	tq = m.ExcPending
	if tq != 0 {
		goto a
	}
	tr = Fn9955(m, 9120912, 11, 8, 1, l1)
	a = m.M
	ts = m.ExcPending
	if ts != 0 {
		goto a
	}
	tt = Fn9955(m, 9019563, 23, 16, 1, l1)
	a = m.M
	tu = m.ExcPending
	if tu != 0 {
		goto a
	}
	dv = Fn9955(m, 9019477, 9, 0, 5, l1)
	a = m.M
	tv = m.ExcPending
	if tv != 0 {
		goto a
	}
	dw = Fn9955(m, 9009714, 11, 0, 5, l1)
	a = m.M
	tw = m.ExcPending
	if tw != 0 {
		goto a
	}
	tx = Fn9955(m, 9109676, 12, 2, 1, l1)
	a = m.M
	ty = m.ExcPending
	if ty != 0 {
		goto a
	}
	dx = 1
	tz = Fn9955(m, 9112841, 12, dx, dx, l1)
	a = m.M
	tA = m.ExcPending
	if tA != 0 {
		goto a
	}
	tB = Fn9955(m, 9120220, 10, 4, 1, l1)
	a = m.M
	tC = m.ExcPending
	if tC != 0 {
		goto a
	}
	tD = Fn9955(m, 9121265, 12, 16, 1, l1)
	a = m.M
	tE = m.ExcPending
	if tE != 0 {
		goto a
	}
	tF = *(*int32)(unsafe.Add(a, _consts[4]))
	tG = *(*int32)(unsafe.Add(a, uint32(tF)+336))
	tH = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	dy = 0
	ab = Fn9728(m, dv+24, tG, 2, base.B2i32(tH&-256 != 2147483392), dy, dy)
	a = m.M
	tI = m.ExcPending
	if tI != 0 {
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, _consts[4]))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+360))
	*(*int32)(unsafe.Add(a, uint32(ab)+40)) = dA
	tJ = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	if tJ&64 != 0 {
		goto av
	}
	dB = 262
aw:
	*(*int32)(unsafe.Add(a, uint32(ab)+48)) = dB
	tK = *(*int32)(unsafe.Add(a, uint32(dz)+340))
	*(*int32)(unsafe.Add(a, uint32(ab)+32)) = tK
	k = Fn9441(m, 48)
	a = m.M
	tL = m.ExcPending
	if tL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 124554051584
	*(*int64)(unsafe.Add(a, uint32(k))) = 644245094401
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+45)) = uint8(a0)
	CM = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = CM
	CN = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = CN
	CO = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = CO
	CP = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(k)+37)) = CP
	*(*int32)(unsafe.Add(a, uint32(ab)+64)) = k
	*(*int32)(unsafe.Add(a, uint32(ab)+72)) = 262
	dC = *(*int32)(unsafe.Add(a, _consts[4]))
	tM = *(*int32)(unsafe.Add(a, uint32(dC)+112))
	*(*int32)(unsafe.Add(a, uint32(ab)+56)) = tM
	tN = *(*int32)(unsafe.Add(a, uint32(dC)+336))
	tO = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	ac = Fn9728(m, dw+24, tN, 2, base.B2i32(tO&-256 != 2147483392), a0, a0)
	a = m.M
	tP = m.ExcPending
	if tP != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[4]))
	dD = *(*int32)(unsafe.Add(a, uint32(a1)+360))
	*(*int32)(unsafe.Add(a, uint32(ac)+40)) = dD
	tQ = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	if tQ&64 != 0 {
		goto ax
	}
	dE = 262
ay:
	*(*int32)(unsafe.Add(a, uint32(ac)+48)) = dE
	tR = *(*int32)(unsafe.Add(a, uint32(a1)+340))
	*(*int32)(unsafe.Add(a, uint32(ac)+32)) = tR
	*(*int32)(unsafe.Add(a, uint32(ac)+64)) = k
	tS = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if tS&64 != 0 {
		goto az
	}
	tT = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = tT + 1
	dF = 262
aA:
	*(*int32)(unsafe.Add(a, uint32(ac)+72)) = dF
	tU = *(*int32)(unsafe.Add(a, uint32(a1)+112))
	*(*int32)(unsafe.Add(a, uint32(ac)+56)) = tU
	tV = *(*int32)(unsafe.Add(a, _consts[67]))
	dG = Fn11258(m, tV, 8631437, 8)
	a = m.M
	if dG != 0 {
		goto aB
	}
	a2 = 0
aC:
	if a2 != 0 {
		goto aD
	}
	aD = 0
aE:
	if aD == 0 {
		goto f
	}
	tY = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if tY == 0 {
		goto f
	}
	tZ = Fn7359(m, aD, 25559104, 1)
	a = m.M
	t0 = m.ExcPending
	if t0 != 0 {
		goto a
	}
	if tZ == -1 {
		dJ = -1
		goto aF
	}
f:
	dJ = 0
aF:
	if dJ != 0 {
		ah = I
		goto c
	}
	ak = -1
	t1 = Fn9147(m, 9188279, 22921736)
	a = m.M
	t2 = m.ExcPending
	if t2 != 0 {
		goto a
	}
	if t1 == -1 {
		ad = ak
		goto d
	}
	t3 = Fn9147(m, 8603003, 22921756)
	a = m.M
	t4 = m.ExcPending
	if t4 != 0 {
		goto a
	}
	if t3 == -1 {
		ad = ak
		goto d
	}
	t5 = Fn9147(m, 8596379, 22921776)
	a = m.M
	t6 = m.ExcPending
	if t6 != 0 {
		goto a
	}
	if t5 == -1 {
		ad = ak
		goto d
	}
	t7 = Fn9147(m, 9227750, 22921796)
	a = m.M
	t8 = m.ExcPending
	if t8 != 0 {
		goto a
	}
	if t7 == -1 {
		ad = ak
		goto d
	}
	t9 = Fn9147(m, 8923055, 22921816)
	a = m.M
	ua = m.ExcPending
	if ua != 0 {
		goto a
	}
	if t9 == -1 {
		ad = ak
		goto d
	}
	ub = Fn9147(m, 8721589, 22921836)
	a = m.M
	uc = m.ExcPending
	if uc != 0 {
		goto a
	}
	if ub == -1 {
		goto aG
	}
	dK = 0
aH:
	ad = dK
d:
	if ad != 0 {
		ah = I
		goto c
	}
	ud = m.G0
	d = ud - 496
	m.G0 = d
	base.MemoryFill(m, d+164, int32(0), int32(332))
	ue = *(*int32)(unsafe.Add(a, _consts[49]))
	uf = m.T0[ue].(func(*base.Module, int32, int32, int32) int32)(m, 8599823, 15, 1)
	a = m.M
	ug = m.ExcPending
	if ug != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+484)) = 23083952
	*(*int32)(unsafe.Add(a, uint32(d)+404)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = uf
	dL = 0
	aE = Fn9623(m, d+164, dL, dL)
	a = m.M
	uh = m.ExcPending
	if uh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = 6
	ui = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = ui
	p = Fn9441(m, 32)
	a = m.M
	uj = m.ExcPending
	if uj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(p))) = 644245094401
	dM = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+26)) = uint8(dM)
	uk = int32(*(*uint16)(unsafe.Add(a, _consts[69])))
	*(*uint16)(unsafe.Add(a, uint32(p)+24)) = uint16(uk)
	CQ = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = CQ
	fc = 274877906944
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = fc
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = fc
	ul = Fn9635(m, aE, p, d+144, 1, dM, d+56)
	a = m.M
	um = m.ExcPending
	if um != 0 {
		goto a
	}
	un = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if un&64 != 0 {
		goto g
	}
	uo = *(*int32)(unsafe.Add(a, uint32(p)))
	dN = uo - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = dN
	if dN != 0 {
		goto g
	}
	Fn28045(m, p)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = 6
	up = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = up
	q = Fn9441(m, 24)
	a = m.M
	uq = m.ExcPending
	if uq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(q))) = 644245094401
	dO = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+22)) = uint8(dO)
	ur = int32(*(*uint16)(unsafe.Add(a, _consts[71])))
	*(*uint16)(unsafe.Add(a, uint32(q)+20)) = uint16(ur)
	us = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = us
	fd = 4389456576512
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = fd
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = fd
	ut = Fn9635(m, aE, q, d+120, 1, dO, d+48)
	a = m.M
	uu = m.ExcPending
	if uu != 0 {
		goto a
	}
	uv = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if uv&64 != 0 {
		goto h
	}
	uw = *(*int32)(unsafe.Add(a, uint32(q)))
	dP = uw - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = dP
	if dP != 0 {
		goto h
	}
	Fn28045(m, q)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 1
	r = Fn9441(m, 24)
	a = m.M
	ux = m.ExcPending
	if ux != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(r))) = 644245094401
	dQ = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+22)) = uint8(dQ)
	uy = int32(*(*uint16)(unsafe.Add(a, _consts[73])))
	*(*uint16)(unsafe.Add(a, uint32(r)+20)) = uint16(uy)
	uz = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = uz
	fe = 0
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = fe
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = fe
	uA = Fn9635(m, aE, r, d+96, 1, dQ, d+40)
	a = m.M
	uB = m.ExcPending
	if uB != 0 {
		goto a
	}
	uC = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if uC&64 != 0 {
		goto i
	}
	uD = *(*int32)(unsafe.Add(a, uint32(r)))
	dR = uD - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = dR
	if dR != 0 {
		goto i
	}
	Fn28045(m, r)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, _consts[75])) = aE
	base.MemoryFill(m, d+164, int32(0), int32(332))
	uE = *(*int32)(unsafe.Add(a, _consts[49]))
	uF = m.T0[uE].(func(*base.Module, int32, int32, int32) int32)(m, 8484017, 12, 1)
	a = m.M
	uG = m.ExcPending
	if uG != 0 {
		goto a
	}
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(d)+484)) = dS
	*(*int32)(unsafe.Add(a, uint32(d)+404)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = uF
	al = Fn9623(m, d+164, dS, 32)
	a = m.M
	uH = m.ExcPending
	if uH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = 1
	s = Fn9441(m, 24)
	a = m.M
	uI = m.ExcPending
	if uI != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(s))) = 644245094401
	dT = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+22)) = uint8(dT)
	uJ = int32(*(*uint16)(unsafe.Add(a, _consts[76])))
	*(*uint16)(unsafe.Add(a, uint32(s)+20)) = uint16(uJ)
	uK = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = uK
	ff = 0
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = ff
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ff
	uL = Fn9635(m, al, s, d+144, 1, dT, d+32)
	a = m.M
	uM = m.ExcPending
	if uM != 0 {
		goto a
	}
	uN = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if uN&64 != 0 {
		goto j
	}
	uO = *(*int32)(unsafe.Add(a, uint32(s)))
	dU = uO - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = dU
	if dU != 0 {
		goto j
	}
	Fn28045(m, s)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = 0
	A = Fn9441(m, 24)
	a = m.M
	uP = m.ExcPending
	if uP != 0 {
		goto a
	}
	dV = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+20)) = uint8(dV)
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 1635017060
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(A))) = 644245094401
	fg = 274877906944
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = fg
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fg
	uQ = Fn9635(m, al, A, d+120, 1, dV, d+24)
	a = m.M
	uR = m.ExcPending
	if uR != 0 {
		goto a
	}
	uS = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if uS&64 != 0 {
		goto k
	}
	uT = *(*int32)(unsafe.Add(a, uint32(A)))
	dW = uT - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = dW
	if dW != 0 {
		goto k
	}
	Fn28045(m, A)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 0
	t = Fn9441(m, 24)
	a = m.M
	uU = m.ExcPending
	if uU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(t))) = 644245094401
	dX = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+23)) = uint8(dX)
	uV = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(t)+19)) = uV
	uW = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = uW
	fh = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = fh
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fh
	uX = Fn9635(m, al, t, d+96, 1, dX, d+16)
	a = m.M
	uY = m.ExcPending
	if uY != 0 {
		goto a
	}
	uZ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if uZ&64 != 0 {
		goto l
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(t)))
	dY = u0 - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = dY
	if dY != 0 {
		goto l
	}
	Fn28045(m, t)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 0
	u = Fn9441(m, 32)
	a = m.M
	u1 = m.ExcPending
	if u1 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(u))) = 644245094401
	dZ = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+26)) = uint8(dZ)
	u2 = int32(*(*uint16)(unsafe.Add(a, _consts[80])))
	*(*uint16)(unsafe.Add(a, uint32(u)+24)) = uint16(u2)
	CR = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = CR
	fi = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = fi
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fi
	u3 = Fn9635(m, al, u, d+72, 1, dZ, d+8)
	a = m.M
	u4 = m.ExcPending
	if u4 != 0 {
		goto a
	}
	u5 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if u5&64 != 0 {
		goto m
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(u)))
	d0 = u6 - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = d0
	if d0 != 0 {
		goto m
	}
	Fn28045(m, u)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, _consts[82])) = al
	d1 = 0
	u7 = Fn11518(m, d1, d1, 8869006, l1)
	a = m.M
	u8 = m.ExcPending
	if u8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = u7
	u9 = Fn11518(m, 6346, 0, 8483919, l1)
	a = m.M
	va = m.ExcPending
	if va != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = u9
	d2 = -1
	vb = *(*int32)(unsafe.Add(a, _consts[83]))
	if vb != d2 {
		goto aI
	}
	d6 = d2
aJ:
	m.G0 = d + 496
	if d6 != 0 {
		ah = I
		goto c
	}
	vo = m.G0
	b = vo - 736
	m.G0 = b
	H = Fn9974(m, 8884889, 0, 23079808)
	a = m.M
	vp = m.ExcPending
	if vp != 0 {
		goto a
	}
	Fn9976(m, H, 8632354, 0)
	a = m.M
	vq = m.ExcPending
	if vq != 0 {
		goto a
	}
	Fn9976(m, H, 8711395, 0)
	a = m.M
	vr = m.ExcPending
	if vr != 0 {
		goto a
	}
	Fn9976(m, H, 8711282, 0)
	a = m.M
	vs = m.ExcPending
	if vs != 0 {
		goto a
	}
	Fn9976(m, H, 8785221, 0)
	a = m.M
	vt = m.ExcPending
	if vt != 0 {
		goto a
	}
	Fn9976(m, H, 8501540, 0)
	a = m.M
	vu = m.ExcPending
	if vu != 0 {
		goto a
	}
	Fn9976(m, H, 8711392, 0)
	a = m.M
	vv = m.ExcPending
	if vv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = H
	d7 = 0
	D = Fn9974(m, 8459889, d7, d7)
	a = m.M
	vw = m.ExcPending
	if vw != 0 {
		goto a
	}
	Fn9976(m, D, 8949888, 0)
	a = m.M
	vx = m.ExcPending
	if vx != 0 {
		goto a
	}
	Fn9976(m, D, 8788065, 0)
	a = m.M
	vy = m.ExcPending
	if vy != 0 {
		goto a
	}
	Fn9976(m, D, 8593832, 0)
	a = m.M
	vz = m.ExcPending
	if vz != 0 {
		goto a
	}
	Fn9976(m, D, 8631923, 0)
	a = m.M
	vA = m.ExcPending
	if vA != 0 {
		goto a
	}
	Fn9976(m, D, 8631919, 0)
	a = m.M
	vB = m.ExcPending
	if vB != 0 {
		goto a
	}
	Fn9976(m, D, 8455037, 0)
	a = m.M
	vC = m.ExcPending
	if vC != 0 {
		goto a
	}
	Fn9976(m, D, 8919653, 0)
	a = m.M
	vD = m.ExcPending
	if vD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = D
	base.MemoryFill(m, b+404, int32(0), int32(332))
	vE = *(*int32)(unsafe.Add(a, _consts[49]))
	vF = m.T0[vE].(func(*base.Module, int32, int32, int32) int32)(m, 8835926, 14, 1)
	a = m.M
	vG = m.ExcPending
	if vG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = vF
	a3 = Fn9625(m, b+404)
	a = m.M
	vH = m.ExcPending
	if vH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = a3
	*(*int32)(unsafe.Add(a, uint32(a3)+252)) = 6286
	base.MemoryFill(m, b+404, int32(0), int32(332))
	vI = *(*int32)(unsafe.Add(a, _consts[49]))
	vJ = m.T0[vI].(func(*base.Module, int32, int32, int32) int32)(m, 8835877, 16, 1)
	a = m.M
	vK = m.ExcPending
	if vK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = 23079968
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = vJ
	aF = Fn9623(m, b+404, 0, 536879136)
	a = m.M
	vL = m.ExcPending
	if vL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a3
	Fn9624(m, aF, 1, b+96)
	a = m.M
	vM = m.ExcPending
	if vM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+252)) = 6287
	d8 = 25563712
	base.MemoryCopy(m, d8, int32(23223184), int32(104))
	*(*int32)(unsafe.Add(a, _consts[89])) = 6288
	*(*int32)(unsafe.Add(a, _consts[90])) = 8
	*(*int32)(unsafe.Add(a, uint32(aF)+240)) = d8
	d9 = 0
	*(*int32)(unsafe.Add(a, _consts[91])) = d9
	base.MemoryFill(m, b+404, d9, int32(332))
	vN = *(*int32)(unsafe.Add(a, _consts[49]))
	vO = m.T0[vN].(func(*base.Module, int32, int32, int32) int32)(m, 8608245, 15, 1)
	a = m.M
	vP = m.ExcPending
	if vP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = 23080144
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = vO
	a4 = Fn9623(m, b+404, 0, 536879136)
	a = m.M
	vQ = m.ExcPending
	if vQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[92])) = a4
	*(*int32)(unsafe.Add(a, uint32(a4)+252)) = 6289
	ea = 25563816
	base.MemoryCopy(m, ea, int32(23223184), int32(104))
	*(*int32)(unsafe.Add(a, _consts[93])) = 6290
	*(*int32)(unsafe.Add(a, _consts[94])) = 6291
	*(*int32)(unsafe.Add(a, _consts[95])) = 56
	*(*int32)(unsafe.Add(a, uint32(a4)+240)) = ea
	eb = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = eb
	base.MemoryFill(m, b+404, eb, int32(332))
	vR = *(*int32)(unsafe.Add(a, _consts[49]))
	vS = m.T0[vR].(func(*base.Module, int32, int32, int32) int32)(m, 8435380, 15, 1)
	a = m.M
	vT = m.ExcPending
	if vT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = 23080720
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = vS
	a5 = Fn9623(m, b+404, 0, 536879136)
	a = m.M
	vU = m.ExcPending
	if vU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = a5
	*(*int32)(unsafe.Add(a, uint32(a5)+252)) = 6292
	ec = 25563924
	base.MemoryCopy(m, ec, int32(23223184), int32(104))
	*(*int32)(unsafe.Add(a, _consts[98])) = 6293
	*(*int32)(unsafe.Add(a, _consts[99])) = 6294
	*(*int32)(unsafe.Add(a, _consts[100])) = 16
	*(*int32)(unsafe.Add(a, uint32(a5)+240)) = ec
	ed = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = ed
	vV = *(*int32)(unsafe.Add(a, _consts[102]))
	base.MemoryFill(m, b+404, ed, int32(332))
	vW = *(*int32)(unsafe.Add(a, _consts[49]))
	vX = m.T0[vW].(func(*base.Module, int32, int32, int32) int32)(m, 8647934, 14, 1)
	a = m.M
	vY = m.ExcPending
	if vY != 0 {
		goto a
	}
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = vX
	ef = Fn9623(m, b+404, vV, ee)
	a = m.M
	vZ = m.ExcPending
	if vZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = ef
	base.MemoryFill(m, b+404, int32(0), int32(332))
	v0 = *(*int32)(unsafe.Add(a, _consts[49]))
	v1 = m.T0[v0].(func(*base.Module, int32, int32, int32) int32)(m, 8648279, 21, 1)
	a = m.M
	v2 = m.ExcPending
	if v2 != 0 {
		goto a
	}
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = v1
	eh = Fn9623(m, b+404, ef, eg)
	a = m.M
	v3 = m.ExcPending
	if v3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = eh
	base.MemoryFill(m, b+404, int32(0), int32(332))
	v4 = *(*int32)(unsafe.Add(a, _consts[49]))
	v5 = m.T0[v4].(func(*base.Module, int32, int32, int32) int32)(m, 8648028, 36, 1)
	a = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = v5
	i = Fn9623(m, b+404, eh, 64)
	a = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	v8 = *(*int32)(unsafe.Add(a, _consts[49]))
	am = m.T0[v8].(func(*base.Module, int32, int32, int32) int32)(m, 9109975, 10, 1)
	a = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		goto a
	}
	fj = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fj
	wa = Fn9648(m, i, am, b+384, 1, 0, b+88)
	a = m.M
	wb = m.ExcPending
	if wb != 0 {
		goto a
	}
	wc = int32(*(*uint8)(unsafe.Add(a, uint32(am)+4)))
	if wc&64 != 0 {
		goto n
	}
	wd = *(*int32)(unsafe.Add(a, uint32(am)))
	ei = wd - 1
	*(*int32)(unsafe.Add(a, uint32(am))) = ei
	if ei != 0 {
		goto n
	}
	Fn28045(m, am)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 4
	ej = 1
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ej
	we = *(*int32)(unsafe.Add(a, _consts[49]))
	an = m.T0[we].(func(*base.Module, int32, int32, int32) int32)(m, 9078310, 12, ej)
	a = m.M
	wf = m.ExcPending
	if wf != 0 {
		goto a
	}
	fk = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fk
	wg = Fn9648(m, i, an, b+360, 1, 0, b+80)
	a = m.M
	wh = m.ExcPending
	if wh != 0 {
		goto a
	}
	wi = int32(*(*uint8)(unsafe.Add(a, uint32(an)+4)))
	if wi&64 != 0 {
		goto o
	}
	wj = *(*int32)(unsafe.Add(a, uint32(an)))
	ek = wj - 1
	*(*int32)(unsafe.Add(a, uint32(an))) = ek
	if ek != 0 {
		goto o
	}
	Fn28045(m, an)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 2
	wk = *(*int32)(unsafe.Add(a, _consts[49]))
	ao = m.T0[wk].(func(*base.Module, int32, int32, int32) int32)(m, 9078494, 11, 1)
	a = m.M
	wl = m.ExcPending
	if wl != 0 {
		goto a
	}
	fl = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fl
	wm = Fn9648(m, i, ao, b+336, 1, 0, b+72)
	a = m.M
	wn = m.ExcPending
	if wn != 0 {
		goto a
	}
	wo = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+4)))
	if wo&64 != 0 {
		goto p
	}
	wp = *(*int32)(unsafe.Add(a, uint32(ao)))
	el = wp - 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = el
	if el != 0 {
		goto p
	}
	Fn28045(m, ao)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 3
	wq = *(*int32)(unsafe.Add(a, _consts[49]))
	ap = m.T0[wq].(func(*base.Module, int32, int32, int32) int32)(m, 9122380, 13, 1)
	a = m.M
	wr = m.ExcPending
	if wr != 0 {
		goto a
	}
	fm = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fm
	ws = Fn9648(m, i, ap, b+312, 1, 0, b - -64)
	a = m.M
	wt = m.ExcPending
	if wt != 0 {
		goto a
	}
	wu = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+4)))
	if wu&64 != 0 {
		goto q
	}
	wv = *(*int32)(unsafe.Add(a, uint32(ap)))
	em = wv - 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = em
	if em != 0 {
		goto q
	}
	Fn28045(m, ap)
	a = m.M
q:
	en = 4
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = en
	ww = *(*int32)(unsafe.Add(a, _consts[49]))
	aq = m.T0[ww].(func(*base.Module, int32, int32, int32) int32)(m, 9038915, 12, 1)
	a = m.M
	wx = m.ExcPending
	if wx != 0 {
		goto a
	}
	fn = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fn
	wy = Fn9648(m, i, aq, b+288, 1, 0, b+56)
	a = m.M
	wz = m.ExcPending
	if wz != 0 {
		goto a
	}
	wA = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+4)))
	if wA&64 != 0 {
		goto r
	}
	wB = *(*int32)(unsafe.Add(a, uint32(aq)))
	eo = wB - 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eo
	if eo != 0 {
		goto r
	}
	Fn28045(m, aq)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 5
	wC = *(*int32)(unsafe.Add(a, _consts[49]))
	ar = m.T0[wC].(func(*base.Module, int32, int32, int32) int32)(m, 9120507, 14, 1)
	a = m.M
	wD = m.ExcPending
	if wD != 0 {
		goto a
	}
	fo = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fo
	wE = Fn9648(m, i, ar, b+264, 1, 0, b+48)
	a = m.M
	wF = m.ExcPending
	if wF != 0 {
		goto a
	}
	wG = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+4)))
	if wG&64 != 0 {
		goto s
	}
	wH = *(*int32)(unsafe.Add(a, uint32(ar)))
	ep = wH - 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ep
	if ep != 0 {
		goto s
	}
	Fn28045(m, ar)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 6
	wI = *(*int32)(unsafe.Add(a, _consts[49]))
	as = m.T0[wI].(func(*base.Module, int32, int32, int32) int32)(m, 9019979, 13, 1)
	a = m.M
	wJ = m.ExcPending
	if wJ != 0 {
		goto a
	}
	fp = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fp
	wK = Fn9648(m, i, as, b+240, 1, 0, b+40)
	a = m.M
	wL = m.ExcPending
	if wL != 0 {
		goto a
	}
	wM = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	if wM&64 != 0 {
		goto t
	}
	wN = *(*int32)(unsafe.Add(a, uint32(as)))
	eq = wN - 1
	*(*int32)(unsafe.Add(a, uint32(as))) = eq
	if eq != 0 {
		goto t
	}
	Fn28045(m, as)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 7
	wO = *(*int32)(unsafe.Add(a, _consts[49]))
	at = m.T0[wO].(func(*base.Module, int32, int32, int32) int32)(m, 9123460, 17, 1)
	a = m.M
	wP = m.ExcPending
	if wP != 0 {
		goto a
	}
	fq = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fq
	wQ = Fn9648(m, i, at, b+216, 1, 0, b+32)
	a = m.M
	wR = m.ExcPending
	if wR != 0 {
		goto a
	}
	wS = int32(*(*uint8)(unsafe.Add(a, uint32(at)+4)))
	if wS&64 != 0 {
		goto u
	}
	wT = *(*int32)(unsafe.Add(a, uint32(at)))
	er = wT - 1
	*(*int32)(unsafe.Add(a, uint32(at))) = er
	if er != 0 {
		goto u
	}
	Fn28045(m, at)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 8
	wU = *(*int32)(unsafe.Add(a, _consts[49]))
	au = m.T0[wU].(func(*base.Module, int32, int32, int32) int32)(m, 9072832, 16, 1)
	a = m.M
	wV = m.ExcPending
	if wV != 0 {
		goto a
	}
	fr = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fr
	wW = Fn9648(m, i, au, b+192, 1, 0, b+24)
	a = m.M
	wX = m.ExcPending
	if wX != 0 {
		goto a
	}
	wY = int32(*(*uint8)(unsafe.Add(a, uint32(au)+4)))
	if wY&64 != 0 {
		goto v
	}
	wZ = *(*int32)(unsafe.Add(a, uint32(au)))
	es = wZ - 1
	*(*int32)(unsafe.Add(a, uint32(au))) = es
	if es != 0 {
		goto v
	}
	Fn28045(m, au)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 9
	w0 = *(*int32)(unsafe.Add(a, _consts[49]))
	av = m.T0[w0].(func(*base.Module, int32, int32, int32) int32)(m, 9099446, 12, 1)
	a = m.M
	w1 = m.ExcPending
	if w1 != 0 {
		goto a
	}
	fs = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fs
	w2 = Fn9648(m, i, av, b+168, 1, 0, b+16)
	a = m.M
	w3 = m.ExcPending
	if w3 != 0 {
		goto a
	}
	w4 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+4)))
	if w4&64 != 0 {
		goto w
	}
	w5 = *(*int32)(unsafe.Add(a, uint32(av)))
	et = w5 - 1
	*(*int32)(unsafe.Add(a, uint32(av))) = et
	if et != 0 {
		goto w
	}
	Fn28045(m, av)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 10
	w6 = *(*int32)(unsafe.Add(a, _consts[49]))
	aw = m.T0[w6].(func(*base.Module, int32, int32, int32) int32)(m, 9074930, 11, 1)
	a = m.M
	w7 = m.ExcPending
	if w7 != 0 {
		goto a
	}
	ft = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ft
	w8 = Fn9648(m, i, aw, b+144, 1, 0, b+8)
	a = m.M
	w9 = m.ExcPending
	if w9 != 0 {
		goto a
	}
	xa = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+4)))
	if xa&64 != 0 {
		goto x
	}
	xb = *(*int32)(unsafe.Add(a, uint32(aw)))
	eu = xb - 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eu
	if eu != 0 {
		goto x
	}
	Fn28045(m, aw)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 11
	xc = *(*int32)(unsafe.Add(a, _consts[49]))
	ax = m.T0[xc].(func(*base.Module, int32, int32, int32) int32)(m, 9021905, 15, 1)
	a = m.M
	xd = m.ExcPending
	if xd != 0 {
		goto a
	}
	fu = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b))) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fu
	xe = Fn9648(m, i, ax, b+120, 1, 0, b)
	a = m.M
	xf = m.ExcPending
	if xf != 0 {
		goto a
	}
	xg = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+4)))
	if xg&64 != 0 {
		goto y
	}
	xh = *(*int32)(unsafe.Add(a, uint32(ax)))
	ev = xh - 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ev
	if ev != 0 {
		goto y
	}
	Fn28045(m, ax)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, _consts[105])) = i
	base.MemoryFill(m, b+404, int32(0), int32(332))
	xi = *(*int32)(unsafe.Add(a, _consts[49]))
	xj = m.T0[xi].(func(*base.Module, int32, int32, int32) int32)(m, 8647983, 44, 1)
	a = m.M
	xk = m.ExcPending
	if xk != 0 {
		goto a
	}
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = xj
	xl = Fn9623(m, b+404, i, ew)
	a = m.M
	xm = m.ExcPending
	if xm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = xl
	xn = *(*int32)(unsafe.Add(a, _consts[105]))
	base.MemoryFill(m, b+404, int32(0), int32(332))
	xo = *(*int32)(unsafe.Add(a, _consts[49]))
	xp = m.T0[xo].(func(*base.Module, int32, int32, int32) int32)(m, 8648765, 32, 1)
	a = m.M
	xq = m.ExcPending
	if xq != 0 {
		goto a
	}
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = xp
	xr = Fn9623(m, b+404, xn, ex)
	a = m.M
	xs = m.ExcPending
	if xs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[107])) = xr
	xt = *(*int32)(unsafe.Add(a, _consts[105]))
	base.MemoryFill(m, b+404, int32(0), int32(332))
	xu = *(*int32)(unsafe.Add(a, _consts[49]))
	xv = m.T0[xu].(func(*base.Module, int32, int32, int32) int32)(m, 8648095, 42, 1)
	a = m.M
	xw = m.ExcPending
	if xw != 0 {
		goto a
	}
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = xv
	xx = Fn9623(m, b+404, xt, ey)
	a = m.M
	xy = m.ExcPending
	if xy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = xx
	xz = *(*int32)(unsafe.Add(a, _consts[105]))
	base.MemoryFill(m, b+404, int32(0), int32(332))
	xA = *(*int32)(unsafe.Add(a, _consts[49]))
	xB = m.T0[xA].(func(*base.Module, int32, int32, int32) int32)(m, 8647734, 31, 1)
	a = m.M
	xC = m.ExcPending
	if xC != 0 {
		goto a
	}
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = xB
	xD = Fn9623(m, b+404, xz, ez)
	a = m.M
	xE = m.ExcPending
	if xE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = xD
	xF = *(*int32)(unsafe.Add(a, _consts[104]))
	base.MemoryFill(m, b+404, int32(0), int32(332))
	xG = *(*int32)(unsafe.Add(a, _consts[49]))
	xH = m.T0[xG].(func(*base.Module, int32, int32, int32) int32)(m, 8648642, 35, 1)
	a = m.M
	xI = m.ExcPending
	if xI != 0 {
		goto a
	}
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = xH
	xJ = Fn9623(m, b+404, xF, eA)
	a = m.M
	xK = m.ExcPending
	if xK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[110])) = xJ
	xL = *(*int32)(unsafe.Add(a, _consts[104]))
	base.MemoryFill(m, b+404, int32(0), int32(332))
	xM = *(*int32)(unsafe.Add(a, _consts[49]))
	xN = m.T0[xM].(func(*base.Module, int32, int32, int32) int32)(m, 8647887, 32, 1)
	a = m.M
	xO = m.ExcPending
	if xO != 0 {
		goto a
	}
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = xN
	xP = Fn9623(m, b+404, xL, eB)
	a = m.M
	xQ = m.ExcPending
	if xQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = xP
	xR = *(*int32)(unsafe.Add(a, _consts[104]))
	base.MemoryFill(m, b+404, int32(0), int32(332))
	xS = *(*int32)(unsafe.Add(a, _consts[49]))
	xT = m.T0[xS].(func(*base.Module, int32, int32, int32) int32)(m, 8648727, 37, 1)
	a = m.M
	xU = m.ExcPending
	if xU != 0 {
		goto a
	}
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = xT
	xV = Fn9623(m, b+404, xR, eC)
	a = m.M
	xW = m.ExcPending
	if xW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = xV
	xX = *(*int32)(unsafe.Add(a, _consts[104]))
	base.MemoryFill(m, b+404, int32(0), int32(332))
	xY = *(*int32)(unsafe.Add(a, _consts[49]))
	xZ = m.T0[xY].(func(*base.Module, int32, int32, int32) int32)(m, 8648611, 30, 1)
	a = m.M
	x0 = m.ExcPending
	if x0 != 0 {
		goto a
	}
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = xZ
	x1 = Fn9623(m, b+404, xX, eD)
	a = m.M
	x2 = m.ExcPending
	if x2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = x1
	*(*int32)(unsafe.Add(a, _consts[114])) = 23127268
	x3 = 1
	*(*uint8)(unsafe.Add(a, _consts[115])) = uint8(x3)
	a6 = *(*int32)(unsafe.Add(a, _consts[116]))
	if a6 != 16 {
		goto aK
	}
aL:
	m.G0 = b + 736
	x4 = m.G0
	ay = x4 - 16
	m.G0 = ay
	Fn11260(m, 25564048, 4, 1104, 1)
	a = m.M
	x5 = m.ExcPending
	if x5 != 0 {
		goto a
	}
	x6 = Fn9958(m, 9027254, 16, 8415641, 1, l1)
	a = m.M
	x7 = m.ExcPending
	if x7 != 0 {
		goto a
	}
	x8 = Fn9958(m, 9023418, 15, 8415641, 1, l1)
	a = m.M
	x9 = m.ExcPending
	if x9 != 0 {
		goto a
	}
	ya = Fn9955(m, 9020793, 28, 12, 1, l1)
	a = m.M
	yb = m.ExcPending
	if yb != 0 {
		goto a
	}
	yc = *(*int32)(unsafe.Add(a, _consts[49]))
	yd = m.T0[yc].(func(*base.Module, int32, int32, int32) int32)(m, 8415641, 2, 1)
	a = m.M
	ye = m.ExcPending
	if ye != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(ay))) = 23081420
	yf = Fn11291(m, 25564048, yd, ay)
	a = m.M
	yg = m.ExcPending
	if yg != 0 {
		goto a
	}
	m.G0 = ay + 16
	if yf != 0 {
		goto aM
	}
	eF = -1
aN:
	if eF != 0 {
		ah = I
		goto c
	}
	Fn11260(m, 25563512, 4, 0, 1)
	a = m.M
	yh = m.ExcPending
	if yh != 0 {
		goto a
	}
	yi = m.G0
	g = yi - 400
	m.G0 = g
	yj = 58
	*(*uint16)(unsafe.Add(a, _consts[117])) = uint16(yj)
	yk = 25563220
	yl = 47
	*(*uint16)(unsafe.Add(a, _consts[118])) = uint16(yl)
	ym = Fn9958(m, 9055512, 19, yk, 1, l1)
	a = m.M
	yn = m.ExcPending
	if yn != 0 {
		goto a
	}
	yo = Fn9958(m, 9055691, 14, 25563222, 1, l1)
	a = m.M
	yp = m.ExcPending
	if yp != 0 {
		goto a
	}
	yq = Fn9955(m, 9118127, 10, 128, 1, l1)
	a = m.M
	yr = m.ExcPending
	if yr != 0 {
		goto a
	}
	ys = Fn9955(m, 9054981, 8, 4, 1, l1)
	a = m.M
	yt = m.ExcPending
	if yt != 0 {
		goto a
	}
	yu = Fn9955(m, 9086729, 9, 8, 1, l1)
	a = m.M
	yv = m.ExcPending
	if yv != 0 {
		goto a
	}
	yw = Fn9955(m, 9087991, 12, 16, 1, l1)
	a = m.M
	yx = m.ExcPending
	if yx != 0 {
		goto a
	}
	yy = Fn9955(m, 9109689, 13, 4096, 1, l1)
	a = m.M
	yz = m.ExcPending
	if yz != 0 {
		goto a
	}
	yA = Fn9955(m, 9021743, 11, 32, 1, l1)
	a = m.M
	yB = m.ExcPending
	if yB != 0 {
		goto a
	}
	yC = Fn9955(m, 9058755, 12, 1073741824, 1, l1)
	a = m.M
	yD = m.ExcPending
	if yD != 0 {
		goto a
	}
	yE = Fn9955(m, 9046691, 20, 1073746108, 1, l1)
	a = m.M
	yF = m.ExcPending
	if yF != 0 {
		goto a
	}
	yG = Fn9955(m, 9098830, 22, 0, 1, l1)
	a = m.M
	yH = m.ExcPending
	if yH != 0 {
		goto a
	}
	eG = 1
	yI = Fn9955(m, 9098806, 23, eG, eG, l1)
	a = m.M
	yJ = m.ExcPending
	if yJ != 0 {
		goto a
	}
	yK = Fn9955(m, 9109840, 17, 2, 1, l1)
	a = m.M
	yL = m.ExcPending
	if yL != 0 {
		goto a
	}
	base.MemoryFill(m, g+68, int32(0), int32(332))
	yM = *(*int32)(unsafe.Add(a, _consts[49]))
	yN = m.T0[yM].(func(*base.Module, int32, int32, int32) int32)(m, 8396885, 9, 1)
	a = m.M
	yO = m.ExcPending
	if yO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+388)) = 22921264
	*(*int32)(unsafe.Add(a, uint32(g)+308)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = yN
	aG = Fn9623(m, g+68, 0, 536879136)
	a = m.M
	yP = m.ExcPending
	if yP != 0 {
		goto a
	}
	fv = 274877906944
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = fv
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = eH
	yQ = *(*int32)(unsafe.Add(a, _consts[4]))
	yR = *(*int32)(unsafe.Add(a, uint32(yQ)+156))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = fv
	yS = Fn9635(m, aG, yR, g+48, 129, eH, g+8)
	a = m.M
	yT = m.ExcPending
	if yT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	v = Fn9441(m, 24)
	a = m.M
	yU = m.ExcPending
	if yU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(v))) = 644245094401
	eI = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+22)) = uint8(eI)
	yV = int32(*(*uint16)(unsafe.Add(a, _consts[119])))
	*(*uint16)(unsafe.Add(a, uint32(v)+20)) = uint16(yV)
	yW = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = yW
	fw = 4389456576512
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = fw
	*(*int64)(unsafe.Add(a, uint32(g))) = fw
	yX = Fn9635(m, aG, v, g+24, 129, eI, g)
	a = m.M
	yY = m.ExcPending
	if yY != 0 {
		goto a
	}
	yZ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if yZ&64 != 0 {
		goto z
	}
	y0 = *(*int32)(unsafe.Add(a, uint32(v)))
	eJ = y0 - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = eJ
	if eJ != 0 {
		goto z
	}
	Fn28045(m, v)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, _consts[121])) = aG
	eK = 25563228
	*(*int32)(unsafe.Add(a, uint32(aG)+240)) = eK
	base.MemoryCopy(m, eK, int32(23223184), int32(104))
	*(*int32)(unsafe.Add(a, _consts[122])) = 207
	*(*int32)(unsafe.Add(a, _consts[123])) = 6224
	a7 = 0
	*(*int32)(unsafe.Add(a, _consts[124])) = a7
	m.G0 = g + 400
	*(*int64)(unsafe.Add(a, _consts[125])) = 0
	*(*int32)(unsafe.Add(a, _consts[126])) = a7
	*(*int32)(unsafe.Add(a, _consts[127])) = a7
	Fn11412(m, 22885328, l1, l0)
	a = m.M
	y1 = m.ExcPending
	if y1 != 0 {
		goto a
	}
	Fn11412(m, 23083728, l1, l0)
	a = m.M
	y2 = m.ExcPending
	if y2 != 0 {
		goto a
	}
	y3 = Fn11518(m, 6334, 0, 8511909, l1)
	a = m.M
	y4 = m.ExcPending
	if y4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[128])) = y3
	aH = int32(*(*int16)(unsafe.Add(a, _consts[129])))
	if aH != 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = 28
	E = -1
b:
	if E == -1 {
		goto aP
	}
	eM = E
aQ:
	*(*int32)(unsafe.Add(a, _consts[131])) = eM
	y5 = m.G0
	e = y5 - 512
	m.G0 = e
	eN = 0
	c = Fn9974(m, 8868283, eN, eN)
	a = m.M
	y6 = m.ExcPending
	if y6 != 0 {
		goto a
	}
	Fn9976(m, c, 8818615, 0)
	a = m.M
	y7 = m.ExcPending
	if y7 != 0 {
		goto a
	}
	Fn9976(m, c, 8969948, 0)
	a = m.M
	y8 = m.ExcPending
	if y8 != 0 {
		goto a
	}
	Fn9976(m, c, 8929048, 0)
	a = m.M
	y9 = m.ExcPending
	if y9 != 0 {
		goto a
	}
	Fn9976(m, c, 8928915, 0)
	a = m.M
	za = m.ExcPending
	if za != 0 {
		goto a
	}
	Fn9976(m, c, 8928812, 0)
	a = m.M
	zb = m.ExcPending
	if zb != 0 {
		goto a
	}
	Fn9976(m, c, 8903655, 0)
	a = m.M
	zc = m.ExcPending
	if zc != 0 {
		goto a
	}
	Fn9976(m, c, 8928845, 0)
	a = m.M
	zd = m.ExcPending
	if zd != 0 {
		goto a
	}
	Fn9976(m, c, 8928940, 0)
	a = m.M
	ze = m.ExcPending
	if ze != 0 {
		goto a
	}
	Fn9976(m, c, 8928558, 0)
	a = m.M
	zf = m.ExcPending
	if zf != 0 {
		goto a
	}
	Fn9976(m, c, 8929019, 0)
	a = m.M
	zg = m.ExcPending
	if zg != 0 {
		goto a
	}
	Fn9976(m, c, 8928755, 0)
	a = m.M
	zh = m.ExcPending
	if zh != 0 {
		goto a
	}
	Fn9976(m, c, 8928545, 0)
	a = m.M
	zi = m.ExcPending
	if zi != 0 {
		goto a
	}
	Fn9976(m, c, 8837741, 0)
	a = m.M
	zj = m.ExcPending
	if zj != 0 {
		goto a
	}
	Fn9976(m, c, 8841812, 0)
	a = m.M
	zk = m.ExcPending
	if zk != 0 {
		goto a
	}
	Fn9976(m, c, 8929614, 0)
	a = m.M
	zl = m.ExcPending
	if zl != 0 {
		goto a
	}
	Fn9976(m, c, 8883991, 0)
	a = m.M
	zm = m.ExcPending
	if zm != 0 {
		goto a
	}
	Fn9976(m, c, 8931146, 0)
	a = m.M
	zn = m.ExcPending
	if zn != 0 {
		goto a
	}
	Fn9976(m, c, 8501274, 0)
	a = m.M
	zo = m.ExcPending
	if zo != 0 {
		goto a
	}
	Fn9976(m, c, 8739537, 0)
	a = m.M
	zp = m.ExcPending
	if zp != 0 {
		goto a
	}
	Fn9976(m, c, 8751978, 0)
	a = m.M
	zq = m.ExcPending
	if zq != 0 {
		goto a
	}
	Fn9976(m, c, 8928768, 0)
	a = m.M
	zr = m.ExcPending
	if zr != 0 {
		goto a
	}
	Fn9976(m, c, 8928927, 0)
	a = m.M
	zs = m.ExcPending
	if zs != 0 {
		goto a
	}
	Fn9976(m, c, 8928620, 0)
	a = m.M
	zt = m.ExcPending
	if zt != 0 {
		goto a
	}
	Fn9976(m, c, 8928799, 0)
	a = m.M
	zu = m.ExcPending
	if zu != 0 {
		goto a
	}
	Fn9976(m, c, 8928955, 0)
	a = m.M
	zv = m.ExcPending
	if zv != 0 {
		goto a
	}
	Fn9976(m, c, 8928595, 0)
	a = m.M
	zw = m.ExcPending
	if zw != 0 {
		goto a
	}
	Fn9976(m, c, 8928583, 0)
	a = m.M
	zx = m.ExcPending
	if zx != 0 {
		goto a
	}
	Fn9976(m, c, 8928572, 0)
	a = m.M
	zy = m.ExcPending
	if zy != 0 {
		goto a
	}
	Fn9976(m, c, 8929059, 0)
	a = m.M
	zz = m.ExcPending
	if zz != 0 {
		goto a
	}
	Fn9976(m, c, 8929007, 0)
	a = m.M
	zA = m.ExcPending
	if zA != 0 {
		goto a
	}
	Fn9976(m, c, 8928630, 0)
	a = m.M
	zB = m.ExcPending
	if zB != 0 {
		goto a
	}
	Fn9976(m, c, 8928505, 0)
	a = m.M
	zC = m.ExcPending
	if zC != 0 {
		goto a
	}
	Fn9976(m, c, 8928857, 0)
	a = m.M
	zD = m.ExcPending
	if zD != 0 {
		goto a
	}
	Fn9976(m, c, 8868156, 0)
	a = m.M
	zE = m.ExcPending
	if zE != 0 {
		goto a
	}
	Fn9976(m, c, 8995685, 0)
	a = m.M
	zF = m.ExcPending
	if zF != 0 {
		goto a
	}
	Fn9976(m, c, 8903689, 0)
	a = m.M
	zG = m.ExcPending
	if zG != 0 {
		goto a
	}
	Fn9976(m, c, 8401889, 0)
	a = m.M
	zH = m.ExcPending
	if zH != 0 {
		goto a
	}
	Fn9976(m, c, 8907390, 0)
	a = m.M
	zI = m.ExcPending
	if zI != 0 {
		goto a
	}
	Fn9976(m, c, 8905399, 0)
	a = m.M
	zJ = m.ExcPending
	if zJ != 0 {
		goto a
	}
	Fn9976(m, c, 8603971, 0)
	a = m.M
	zK = m.ExcPending
	if zK != 0 {
		goto a
	}
	Fn9976(m, c, 8903616, 0)
	a = m.M
	zL = m.ExcPending
	if zL != 0 {
		goto a
	}
	Fn9976(m, c, 8883984, 0)
	a = m.M
	zM = m.ExcPending
	if zM != 0 {
		goto a
	}
	Fn9976(m, c, 8929607, 0)
	a = m.M
	zN = m.ExcPending
	if zN != 0 {
		goto a
	}
	Fn9976(m, c, 8900064, 0)
	a = m.M
	zO = m.ExcPending
	if zO != 0 {
		goto a
	}
	Fn9976(m, c, 8928687, 0)
	a = m.M
	zP = m.ExcPending
	if zP != 0 {
		goto a
	}
	Fn9976(m, c, 8928659, 0)
	a = m.M
	zQ = m.ExcPending
	if zQ != 0 {
		goto a
	}
	Fn9976(m, c, 8928713, 0)
	a = m.M
	zR = m.ExcPending
	if zR != 0 {
		goto a
	}
	Fn9976(m, c, 8883969, 0)
	a = m.M
	zS = m.ExcPending
	if zS != 0 {
		goto a
	}
	Fn9976(m, c, 8928607, 0)
	a = m.M
	zT = m.ExcPending
	if zT != 0 {
		goto a
	}
	Fn9976(m, c, 8928534, 0)
	a = m.M
	zU = m.ExcPending
	if zU != 0 {
		goto a
	}
	Fn9976(m, c, 8903599, 0)
	a = m.M
	zV = m.ExcPending
	if zV != 0 {
		goto a
	}
	Fn9976(m, c, 8928988, 0)
	a = m.M
	zW = m.ExcPending
	if zW != 0 {
		goto a
	}
	Fn9976(m, c, 8439340, 0)
	a = m.M
	zX = m.ExcPending
	if zX != 0 {
		goto a
	}
	Fn9976(m, c, 8929030, 0)
	a = m.M
	zY = m.ExcPending
	if zY != 0 {
		goto a
	}
	Fn9976(m, c, 8928516, 0)
	a = m.M
	zZ = m.ExcPending
	if zZ != 0 {
		goto a
	}
	Fn9976(m, c, 8903639, 0)
	a = m.M
	z0 = m.ExcPending
	if z0 != 0 {
		goto a
	}
	Fn9976(m, c, 8928642, 0)
	a = m.M
	z1 = m.ExcPending
	if z1 != 0 {
		goto a
	}
	Fn9976(m, c, 8751972, 0)
	a = m.M
	z2 = m.ExcPending
	if z2 != 0 {
		goto a
	}
	Fn9976(m, c, 8903706, 0)
	a = m.M
	z3 = m.ExcPending
	if z3 != 0 {
		goto a
	}
	Fn9976(m, c, 8593149, 0)
	a = m.M
	z4 = m.ExcPending
	if z4 != 0 {
		goto a
	}
	Fn9976(m, c, 8704164, 0)
	a = m.M
	z5 = m.ExcPending
	if z5 != 0 {
		goto a
	}
	Fn9976(m, c, 8800343, 0)
	a = m.M
	z6 = m.ExcPending
	if z6 != 0 {
		goto a
	}
	Fn9976(m, c, 8617478, 0)
	a = m.M
	z7 = m.ExcPending
	if z7 != 0 {
		goto a
	}
	Fn9976(m, c, 8700643, 0)
	a = m.M
	z8 = m.ExcPending
	if z8 != 0 {
		goto a
	}
	Fn9976(m, c, 8476006, 0)
	a = m.M
	z9 = m.ExcPending
	if z9 != 0 {
		goto a
	}
	Fn9976(m, c, 8928834, 0)
	a = m.M
	Aa = m.ExcPending
	if Aa != 0 {
		goto a
	}
	Fn9976(m, c, 8438111, 0)
	a = m.M
	Ab = m.ExcPending
	if Ab != 0 {
		goto a
	}
	Fn9976(m, c, 8928869, 0)
	a = m.M
	Ac = m.ExcPending
	if Ac != 0 {
		goto a
	}
	Fn9976(m, c, 8928885, 0)
	a = m.M
	Ad = m.ExcPending
	if Ad != 0 {
		goto a
	}
	Fn9976(m, c, 8928900, 0)
	a = m.M
	Ae = m.ExcPending
	if Ae != 0 {
		goto a
	}
	Fn9976(m, c, 8495641, 0)
	a = m.M
	Af = m.ExcPending
	if Af != 0 {
		goto a
	}
	Fn9976(m, c, 8928738, 0)
	a = m.M
	Ag = m.ExcPending
	if Ag != 0 {
		goto a
	}
	Fn9976(m, c, 8928968, 0)
	a = m.M
	Ah = m.ExcPending
	if Ah != 0 {
		goto a
	}
	Fn9976(m, c, 8928823, 0)
	a = m.M
	Ai = m.ExcPending
	if Ai != 0 {
		goto a
	}
	Fn9976(m, c, 8903672, 0)
	a = m.M
	Aj = m.ExcPending
	if Aj != 0 {
		goto a
	}
	Fn9976(m, c, 8905390, 0)
	a = m.M
	Ak = m.ExcPending
	if Ak != 0 {
		goto a
	}
	Fn9976(m, c, 8642327, 0)
	a = m.M
	Al = m.ExcPending
	if Al != 0 {
		goto a
	}
	Fn9976(m, c, 8928779, 0)
	a = m.M
	Am = m.ExcPending
	if Am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[132])) = c
	eO = 0
	aI = Fn9974(m, 8867771, eO, eO)
	a = m.M
	An = m.ExcPending
	if An != 0 {
		goto a
	}
	Fn9976(m, aI, 8593832, 0)
	a = m.M
	Ao = m.ExcPending
	if Ao != 0 {
		goto a
	}
	Fn9976(m, aI, 8648850, 0)
	a = m.M
	Ap = m.ExcPending
	if Ap != 0 {
		goto a
	}
	Fn9976(m, aI, 8469390, 0)
	a = m.M
	Aq = m.ExcPending
	if Aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = aI
	eP = 0
	ae = Fn9974(m, 8806705, eP, eP)
	a = m.M
	Ar = m.ExcPending
	if Ar != 0 {
		goto a
	}
	Fn9976(m, ae, 8632354, 0)
	a = m.M
	As = m.ExcPending
	if As != 0 {
		goto a
	}
	Fn9976(m, ae, 8818615, 0)
	a = m.M
	At = m.ExcPending
	if At != 0 {
		goto a
	}
	Fn9976(m, ae, 8753467, 0)
	a = m.M
	Au = m.ExcPending
	if Au != 0 {
		goto a
	}
	Fn9976(m, ae, 8753470, 0)
	a = m.M
	Av = m.ExcPending
	if Av != 0 {
		goto a
	}
	Fn9976(m, ae, 8713315, 0)
	a = m.M
	Aw = m.ExcPending
	if Aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[134])) = ae
	base.MemoryFill(m, e+180, int32(0), int32(332))
	Ax = *(*int32)(unsafe.Add(a, _consts[49]))
	Ay = m.T0[Ax].(func(*base.Module, int32, int32, int32) int32)(m, 8593137, 11, 1)
	a = m.M
	Az = m.ExcPending
	if Az != 0 {
		goto a
	}
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(e)+500)) = eQ
	*(*int32)(unsafe.Add(a, uint32(e)+420)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = Ay
	af = Fn9623(m, e+180, eQ, 65568)
	a = m.M
	AA = m.ExcPending
	if AA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = 0
	ag = Fn9441(m, 32)
	a = m.M
	AB = m.ExcPending
	if AB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(ag))) = 644245094401
	eR = 0
	*(*uint8)(unsafe.Add(a, uint32(ag)+31)) = uint8(eR)
	CS = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = CS
	CT = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(ag)+23)) = CT
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 64424509440
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = 16777216
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = ag
	AC = *(*int32)(unsafe.Add(a, _consts[4]))
	AD = *(*int32)(unsafe.Add(a, uint32(AC)+108))
	CU = *(*int64)(unsafe.Add(a, uint32(e)+152))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = CU
	AE = Fn9635(m, af, AD, e+160, 129, eR, e+48)
	a = m.M
	AF = m.ExcPending
	if AF != 0 {
		goto a
	}
	fx = 274877906944
	*(*int64)(unsafe.Add(a, uint32(e)+128)) = fx
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = eS
	AG = *(*int32)(unsafe.Add(a, _consts[4]))
	AH = *(*int32)(unsafe.Add(a, uint32(AG)+112))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = fx
	AI = Fn9635(m, af, AH, e+136, 129, eS, e+40)
	a = m.M
	AJ = m.ExcPending
	if AJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = 0
	w = Fn9441(m, 32)
	a = m.M
	AK = m.ExcPending
	if AK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(w))) = 644245094401
	eT = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+27)) = uint8(eT)
	AL = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, uint32(w)+23)) = AL
	CV = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = CV
	fy = 274877906944
	*(*int64)(unsafe.Add(a, uint32(e)+104)) = fy
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = fy
	AM = Fn9635(m, af, w, e+112, 129, eT, e+32)
	a = m.M
	AN = m.ExcPending
	if AN != 0 {
		goto a
	}
	AO = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if AO&64 != 0 {
		goto A
	}
	AP = *(*int32)(unsafe.Add(a, uint32(w)))
	eU = AP - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = eU
	if eU != 0 {
		goto A
	}
	Fn28045(m, w)
	a = m.M
A:
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = eV
	fz = 68719476736
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = fz
	AQ = *(*int32)(unsafe.Add(a, _consts[4]))
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)+116))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = fz
	AS = Fn9635(m, af, AR, e+88, 129, eV, e+24)
	a = m.M
	AT = m.ExcPending
	if AT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = 0
	x = Fn9441(m, 32)
	a = m.M
	AU = m.ExcPending
	if AU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(x))) = 644245094401
	eW = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+27)) = uint8(eW)
	AV = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(x)+23)) = AV
	CW = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = CW
	fA = 51539607552
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = fA
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = fA
	AW = Fn9635(m, af, x, e - -64, 129, eW, e+16)
	a = m.M
	AX = m.ExcPending
	if AX != 0 {
		goto a
	}
	AY = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if AY&64 != 0 {
		goto B
	}
	AZ = *(*int32)(unsafe.Add(a, uint32(x)))
	eX = AZ - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = eX
	if eX != 0 {
		goto B
	}
	Fn28045(m, x)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, _consts[141])) = af
	A0 = *(*int32)(unsafe.Add(a, _consts[102]))
	base.MemoryFill(m, e+180, int32(0), int32(332))
	A1 = *(*int32)(unsafe.Add(a, _consts[49]))
	A2 = m.T0[A1].(func(*base.Module, int32, int32, int32) int32)(m, 8648193, 15, 1)
	a = m.M
	A3 = m.ExcPending
	if A3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+500)) = 23128096
	*(*int32)(unsafe.Add(a, uint32(e)+420)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = A2
	eY = Fn9623(m, e+180, A0, 0)
	a = m.M
	A4 = m.ExcPending
	if A4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = 7
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = 23161624
	y = Fn9441(m, 24)
	a = m.M
	A5 = m.ExcPending
	if A5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(y))) = 644245094401
	eZ = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+22)) = uint8(eZ)
	A6 = int32(*(*uint16)(unsafe.Add(a, _consts[142])))
	*(*uint16)(unsafe.Add(a, uint32(y)+20)) = uint16(A6)
	A7 = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = A7
	fB = 549755813888
	*(*int64)(unsafe.Add(a, uint32(e)+136)) = fB
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = fB
	A8 = Fn9635(m, eY, y, e+160, 4, eZ, e+8)
	a = m.M
	A9 = m.ExcPending
	if A9 != 0 {
		goto a
	}
	Ba = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if Ba&64 != 0 {
		goto C
	}
	Bb = *(*int32)(unsafe.Add(a, uint32(y)))
	e0 = Bb - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = e0
	if e0 != 0 {
		goto C
	}
	Fn28045(m, y)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, _consts[144])) = eY
	m.G0 = e + 512
	e1 = 0
	e2 = Fn11518(m, 7245, e1, 8396924, e1)
	a = m.M
	Bc = m.ExcPending
	if Bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = e2
	if e2 != -1 {
		goto aR
	}
	fb = -1
aS:
	if fb != 0 {
		ah = I
		goto c
	}
	BX = Fn9260(m, 8629974, 23081488)
	a = m.M
	BY = m.ExcPending
	if BY != 0 {
		goto a
	}
	BZ = Fn9260(m, 8834400, 25493460)
	a = m.M
	B0 = m.ExcPending
	if B0 != 0 {
		goto a
	}
	B1 = Fn9260(m, 8992264, 23127520)
	a = m.M
	B2 = m.ExcPending
	if B2 != 0 {
		goto a
	}
	B3 = Fn9260(m, 8999763, 23127684)
	a = m.M
	B4 = m.ExcPending
	if B4 != 0 {
		goto a
	}
	B5 = Fn9260(m, 8625734, 23079596)
	a = m.M
	B6 = m.ExcPending
	if B6 != 0 {
		goto a
	}
	B7 = Fn9260(m, 8625881, 22923440)
	a = m.M
	B8 = m.ExcPending
	if B8 != 0 {
		goto a
	}
	ah = 0
c:
	m.G0 = j + 336
	return ah
a:
	return 0
D:
	bV = 6
	goto E
F:
	b0 = 6
	goto G
H:
	b4 = 6
	goto I
J:
	ca = 6
	goto K
L:
	cg = 6
	goto M
N:
	ck = 6
	goto O
P:
	cl = 6
	goto Q
R:
	cv = 6
	goto S
T:
	cA = 6
	goto U
V:
	cG = 6
	goto W
X:
	cK = 6
	goto Y
Z:
	cM = 6
	goto aa
ab:
	cS = 6
	goto ac
ad:
	cX = 6
	goto ae
af:
	c0 = 6
	goto ag
ah:
	c1 = 6
	goto ai
aj:
	c4 = 6
	goto ak
al:
	c5 = 6
	goto am
an:
	c8 = 6
	goto ao
ap:
	c9 = 6
	goto aq
ar:
	dc = 6
	goto as
at:
	dd = 6
	goto au
av:
	dB = 6
	goto aw
ax:
	dE = 6
	goto ay
az:
	dF = 6
	goto aA
aB:
	tW = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(tW+20)))
	tX = *(*int32)(unsafe.Add(a, _consts[68]))
	if dH != 0 {
		goto aT
	}
	dI = tX
aU:
	a2 = dI
	goto aC
aT:
	dI = dH
	goto aU
aD:
	aD = a2 + 16
	goto aE
aG:
	dK = -1
	goto aH
aI:
	vc = Fn9955(m, 9070290, 12, 2, 1, l1)
	a = m.M
	vd = m.ExcPending
	if vd != 0 {
		goto a
	}
	d3 = 1
	ve = Fn9955(m, 9110599, 12, d3, d3, l1)
	a = m.M
	vf = m.ExcPending
	if vf != 0 {
		goto a
	}
	d4 = 0
	vg = Fn9955(m, 9084774, 14, d4, 1, l1)
	a = m.M
	vh = m.ExcPending
	if vh != 0 {
		goto a
	}
	vi = Fn9955(m, 9085459, 16, 0, 1, l1)
	a = m.M
	vj = m.ExcPending
	if vj != 0 {
		goto a
	}
	d5 = 1
	vk = Fn9955(m, 9127977, 19, d5, d5, l1)
	a = m.M
	vl = m.ExcPending
	if vl != 0 {
		goto a
	}
	vm = Fn9955(m, 9107291, 21, 2, 1, l1)
	a = m.M
	vn = m.ExcPending
	if vn != 0 {
		goto a
	}
	d6 = d4
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, _consts[116])) = a6 + 1
	eE = a6 << 3
	*(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[146]))) = 23079796
	*(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[147]))) = 25491148
	goto aL
aM:
	eF = 0
	goto aN
aO:
	if -2 < aH {
		goto aV
	}
	switch aH&255 - 1 {
	case 0:
		eL = 200809
		goto aW
	case 1:
		goto aX
	default:
	case 3:
		goto aY
	case 5, 6:
		goto aZ
	case 9:
		goto a0
	case 10:
		goto a1
	}
aV:
	eL = aH
aW:
	E = eL
	goto b
a0:
	E = 0
	goto b
aZ:
	E = 1
	goto b
a1:
	E = 2147483647
	goto b
aY:
	E = 65536
	goto b
aX:
	E = 131072
	goto b
aP:
	eM = 4096
	goto aQ
aR:
	e3 = 1
	Bd = Fn9955(m, 9091929, 15, e3, e3, l1)
	a = m.M
	Be = m.ExcPending
	if Be != 0 {
		goto a
	}
	Bf = Fn9955(m, 9080356, 17, 2, 1, l1)
	a = m.M
	Bg = m.ExcPending
	if Bg != 0 {
		goto a
	}
	Bh = Fn9955(m, 9041413, 20, 8, 1, l1)
	a = m.M
	Bi = m.ExcPending
	if Bi != 0 {
		goto a
	}
	e4 = 16
	Bj = Fn9955(m, 9087479, e4, e4, 1, l1)
	a = m.M
	Bk = m.ExcPending
	if Bk != 0 {
		goto a
	}
	e5 = 1
	Bl = Fn9955(m, 9087099, 20, e5, e5, l1)
	a = m.M
	Bm = m.ExcPending
	if Bm != 0 {
		goto a
	}
	Bn = Fn9955(m, 9029673, 21, 2, 1, l1)
	a = m.M
	Bo = m.ExcPending
	if Bo != 0 {
		goto a
	}
	e6 = 1
	Bp = Fn9955(m, 9104142, 22, e6, e6, l1)
	a = m.M
	Bq = m.ExcPending
	if Bq != 0 {
		goto a
	}
	e7 = 1
	Br = Fn9955(m, 9080230, 13, e7, e7, l1)
	a = m.M
	Bs = m.ExcPending
	if Bs != 0 {
		goto a
	}
	e8 = 1
	Bt = Fn9955(m, 9098368, 22, e8, e8, l1)
	a = m.M
	Bu = m.ExcPending
	if Bu != 0 {
		goto a
	}
	Bv = Fn9955(m, 9020165, 26, 4, 1, l1)
	a = m.M
	Bw = m.ExcPending
	if Bw != 0 {
		goto a
	}
	Bx = Fn9955(m, 9061660, 25, 2, 1, l1)
	a = m.M
	By = m.ExcPending
	if By != 0 {
		goto a
	}
	Bz = Fn9955(m, 9061633, 26, 3, 1, l1)
	a = m.M
	BA = m.ExcPending
	if BA != 0 {
		goto a
	}
	BB = Fn9955(m, 9110056, 18, 0, 1, l1)
	a = m.M
	BC = m.ExcPending
	if BC != 0 {
		goto a
	}
	e9 = 1
	BD = Fn9955(m, 9110442, 18, e9, e9, l1)
	a = m.M
	BE = m.ExcPending
	if BE != 0 {
		goto a
	}
	BF = Fn9955(m, 9082596, 18, 2, 1, l1)
	a = m.M
	BG = m.ExcPending
	if BG != 0 {
		goto a
	}
	BH = Fn9955(m, 9079528, 21, 0, 1, l1)
	a = m.M
	BI = m.ExcPending
	if BI != 0 {
		goto a
	}
	BJ = Fn9955(m, 9030507, 22, 3, 1, l1)
	a = m.M
	BK = m.ExcPending
	if BK != 0 {
		goto a
	}
	fa = 1
	BL = Fn9955(m, 9093930, 17, fa, fa, l1)
	a = m.M
	BM = m.ExcPending
	if BM != 0 {
		goto a
	}
	BN = Fn9955(m, 9060766, 17, 3, 1, l1)
	a = m.M
	BO = m.ExcPending
	if BO != 0 {
		goto a
	}
	BP = Fn9955(m, 9112142, 22, 2, 1, l1)
	a = m.M
	BQ = m.ExcPending
	if BQ != 0 {
		goto a
	}
	BR = Fn9955(m, 9064859, 17, 5, 1, l1)
	a = m.M
	BS = m.ExcPending
	if BS != 0 {
		goto a
	}
	BT = Fn9955(m, 9112268, 22, 4, 1, l1)
	a = m.M
	BU = m.ExcPending
	if BU != 0 {
		goto a
	}
	BV = Fn9955(m, 9040638, 18, 6, 1, l1)
	a = m.M
	BW = m.ExcPending
	if BW != 0 {
		goto a
	}
	fb = 0
	goto aS
}
func Fn9888(m *base.Module, l0 int32) {
	a := m.M
	var i, tS, g, tT, tU, D, aK, dk, dl, tV, tW, iA, tX, iB, bG, tY int32
	var tZ, O, aj, t0, dm, iC, t1, t2, iD, t3, t4, o, t5, t6, bH, iE int32
	var t7, t8, t9, ua, ub, uc, dn, ud, ue, do, uf, dp, dq, ug, iF, dr int32
	var ds, dt, iG, iH, iI, du, iJ, dv, uh, ui, uj, uk, iK, iL, ul, um int32
	var un, dw, uo, up, uq, ur, us, ut, uu, uv, uw, ux, uy, uz, uA, uB int32
	var V, uC, s, uD, dx, dy, uE, iM, dz, dA, dB, iN, iO, iP, dC, iQ int32
	var dD, iR, iS, dE, uF, iT, uG, uH, dF, iU, uI, uJ, dG, dH, uK, iV int32
	var dI, iW, bI, bJ, uL, iX, uM, uN, iY, dJ, iZ, dK, dL, uO, aL, uP int32
	var bK, uQ, i0, uR, uS, uT, uU, uV, uW, ar, uX, uY, dM, i1, dN, uZ int32
	var u0, i2, u1, i3, i4, as, u2, u3, u4, u5, u6, u7, u8, i5, dO, u9 int32
	var va, vb, vc, i6, vd, i7, ve, i8, vf, vg, vh, vi, vj, E, K, vk int32
	var vl, i9, vm, dP, vn, vo, dQ, vp, vq, vr, dR, vs, vt, vu, vv, vw int32
	var vx, vy, ja, vz, vA, dS, vB, vC, dT, vD, dU, dV, vE, jb, dW, dX int32
	var dY, jc, jd, je, dZ, jf, d0, vF, vG, jg, vH, vI, jh, vJ, vK, vL int32
	var vM, ji, vN, vO, vP, vQ, vR, vS, vT, vU, vV, vW, vX, d1, vY, vZ int32
	var v0, v1, v2, v3, v4, n, v5, jj, bL, F, jk, bM, jl, jm, jn, jo int32
	var v6, v7, v8, v9, jp, wa, wb, wc, wd, we, jq, wf, wg, wh, d2, jr int32
	var js, jt, d3, d4, ju, wi, jv, wj, jw, d5, jx, d6, wk, jy, wl, jz int32
	var jA, jB, jC, d7, d8, jD, wm, jE, wn, jF, d9, jG, ea, wo, wp, wq int32
	var wr, ws, wt, wu, jH, wv, ww, jI, wx, wy, bN, jJ, eb, bO, jK, jL int32
	var jM, jN, wz, wA, jO, wB, wC, bP, wD, jP, wE, wF, wG, ec, wH, wI int32
	var wJ, jQ, wK, wL, jR, wM, wN, ed, wO, wP, jS, wQ, wR, jT, jU, wS int32
	var bQ, jV, jW, jX, jY, wT, wU, at, wV, wW, wX, jZ, wY, wZ, j0, w0 int32
	var w1, bR, w2, w3, j1, t, w4, w5, w6, j2, G, ee, j3, j4, j5, j6 int32
	var j7, j8, j9, ka, kb, ef, kc, kd, W, w7, w8, w9, xa, xb, xc, xd int32
	var ke, kf, kg, kh, xe, xf, xg, ki, xh, xi, xj, kj, xk, xl, aM, eg int32
	var xm, eh, xn, xo, kk, xp, kl, X, km, kn, xq, xr, xs, au, xt, xu int32
	var xv, ko, xw, xx, xy, xz, xA, xB, xC, kp, kq, xD, xE, xF, xG, xH int32
	var ak, xI, kr, ks, kt, xJ, xK, xL, ei, xM, xN, xO, ku, xP, xQ, xR int32
	var xS, xT, xU, xV, bS, xW, y, xX, kv, aN, ej, ek, xY, xZ, kw, x0 int32
	var kx, ky, aO, x1, kz, x2, x3, x4, kA, kB, x5, x6, kC, x7, x8, kD int32
	var el, kE, kF, x9, ya, yb, yc, yd, kG, ye, kH, yf, kI, kJ, yg, yh int32
	var yi, yj, yk, kK, kL, yl, em, kM, ym, yn, yo, kN, kO, kP, en, yp int32
	var kQ, yq, yr, ys, yt, yu, eo, yv, yw, yx, yy, yz, yA, yB, z, yC int32
	var yD, yE, kR, kS, kT, yF, yG, yH, kU, yI, yJ, kV, ep, kW, kX, yK int32
	var yL, yM, yN, yO, yP, yQ, yR, yS, yT, yU, yV, kY, kZ, yW, eq, k0 int32
	var yX, yY, yZ, k1, k2, k3, er, y0, k4, y1, y2, y3, y4, y5, es, y6 int32
	var y7, y8, y9, za, zb, k5, zc, e, zd, bT, bU, bV, ze, zf, et, k6 int32
	var bW, zg, zh, zi, k7, zj, zk, zl, zm, k8, zn, zo, aP, eu, ev, zp int32
	var zq, k9, zr, la, lb, aQ, zs, lc, zt, zu, zv, ld, le, zw, zx, lf int32
	var zy, zz, lg, ew, lh, zA, zB, zC, zD, zE, zF, zG, zH, zI, ex, li int32
	var bX, zJ, zK, zL, lj, zM, zN, zO, zP, lk, zQ, zR, ll, zS, lm, zT int32
	var ln, zU, zV, zW, ey, lo, bY, zX, zY, zZ, lp, z0, z1, z2, z3, lq int32
	var z4, z5, aR, ez, eA, z6, z7, lr, z8, ls, bZ, z9, Aa, lt, lu, Ab int32
	var eB, lv, Ac, Ad, Ae, lw, lx, ly, eC, Af, lz, Ag, Ah, Ai, Aj, Ak int32
	var eD, Al, Am, An, Ao, Ap, Aq, Ar, d, eE, b0, av, al, b1, eF, b2 int32
	var eG, b3, lA, lB, lC, lD, As, lE, lF, At, aS, b4, Au, lG, Av, Aw int32
	var lH, Ax, A, lI, b5, Ay, Az, lJ, eH, eI, eJ, lK, b6, lL, AA, AB int32
	var lM, AC, lN, lO, eK, eL, lP, lQ, AD, aT, lR, AE, lS, AF, AG, AH int32
	var AI, lT, AJ, eM, AK, lU, eN, AL, AM, AN, AO, AP, AQ, AR, AS, AT int32
	var AU, AV, AW, lV, eO, lW, lX, AX, AY, AZ, lY, lZ, A0, A1, l1, A2 int32
	var A3, l2, eP, l3, A4, A5, A6, l4, l5, A7, A8, A9, b7, l6, aU, Ba int32
	var Bb, eQ, Bc, Bd, eR, Be, eS, eT, Bf, l7, eU, eV, eW, l8, l9, ma int32
	var eX, mb, eY, Bg, Bh, mc, aV, aW, eZ, md, me, mf, e0, Bi, mg, Bj int32
	var Bk, mh, e1, e2, Bl, mi, Bm, Bn, Bo, Bp, Bq, Br, Bs, Bt, Bu, mj int32
	var Bv, Bw, Bx, By, Bz, BA, BB, BC, BD, mk, ml, BE, BF, b8, BG, BH int32
	var BI, e3, e4, e5, e6, BJ, mm, mn, BK, BL, mo, BM, BN, BO, BP, BQ int32
	var BR, BS, BT, aX, e7, e8, BU, BV, mp, BW, mq, e9, aY, BX, BY, mr int32
	var BZ, B0, ms, B1, mt, B2, B3, B4, fa, B5, B6, B7, mu, B8, B9, Ca int32
	var Cb, Y, fb, Cc, Cd, Ce, b9, mv, ca, cb, fc, mw, cc, Cf, Cg, aZ int32
	var fd, fe, Ch, Ci, mx, Cj, my, cd, Ck, Cl, Cm, Cn, Co, mz, ff, Cp int32
	var Cq, fg, mA, Cr, Cs, Ct, mB, mC, mD, fh, Cu, mE, Cv, Cw, Cx, Cy int32
	var Cz, a0, ce, fi, CA, CB, mF, CC, mG, a1, CD, mH, CE, mI, CF, mJ int32
	var CG, CH, mK, mL, fj, mM, mN, CI, CJ, mO, CK, mP, CL, mQ, mR, CM int32
	var CN, CO, CP, c, CQ, H, CR, mS, CS, CT, CU, CV, CW, mT, mU, CX int32
	var CY, mV, CZ, C0, fk, C1, P, mW, C2, C3, C4, mX, mY, C5, C6, mZ int32
	var m0, C7, C8, m1, fl, cf, m2, m3, C9, m4, Da, fm, Db, cg, m5, ch int32
	var fn, Dc, Dd, a2, De, Df, Z, m6, m7, Dg, ci, Dh, m8, fo, Di, Dj int32
	var m9, Dk, Dl, na, fp, Dm, nb, Dn, Do, Dp, nc, Dq, nd, Dr, Ds, Dt int32
	var w, L, Du, fq, Dv, Dw, fr, fs, ne, nf, cj, ft, Dx, Dy, Dz, DA int32
	var DB, DC, DD, DE, DF, ng, DG, nh, fu, DH, DI, fv, ni, DJ, DK, DL int32
	var nj, nk, nl, fw, DM, nm, DN, DO, nn, fx, DP, DQ, fy, no, DR, DS int32
	var DT, np, nq, nr, fz, DU, ns, DV, DW, nt, a3, DX, fA, a4, a5, fB int32
	var nu, nv, nw, fC, DY, nx, DZ, ny, D0, nz, nA, D1, D2, ck, D3, D4 int32
	var D5, cl, fD, nB, fE, D6, D7, D8, nC, D9, nD, Ea, fF, Eb, fG, nE int32
	var Ec, Ed, nF, nG, nH, fH, Ee, nI, Ef, Eg, fI, fJ, fK, nJ, Eh, nK int32
	var a6, cm, fL, Ei, Ej, nL, Ek, nM, nN, a7, El, nO, Em, fM, fN, nP int32
	var nQ, En, cn, nR, Eo, Ep, nS, Eq, nT, Er, Es, Et, nU, Eu, Ev, Ew int32
	var Ex, Ey, Ez, EA, nV, EB, nW, EC, nX, ED, nY, EE, EF, EG, nZ, n0 int32
	var EH, fO, EI, n1, EJ, n2, EK, co, EL, EM, fP, EN, EO, EP, fQ, n3 int32
	var EQ, ER, ES, n4, n5, ET, EU, EV, n6, EW, n7, EX, EY, EZ, E0, E1 int32
	var Q, a8, E2, aa, E3, cp, E4, n8, E5, E6, fR, fS, E7, n9, cq, oa int32
	var E8, ob, E9, cr, a9, Fa, fT, Fb, Fc, oc, Fd, od, cs, Fe, ba, am int32
	var oe, Ff, Fg, of, Fh, fU, ct, og, fV, Fi, Fj, Fk, Fl, Fm, bb, cu int32
	var fW, Fn, Fo, oh, Fp, oi, bc, Fq, oj, Fr, cv, cw, Fs, bd, cx, Ft int32
	var Fu, cy, Fv, Fw, Fx, an, ok, Fy, fX, Fz, FA, be, ol, fY, fZ, f0 int32
	var f1, aw, FB, FC, ax, om, on, oo, f2, op, FD, FE, FF, bf, f3, oq int32
	var FG, or, FH, FI, FJ, cz, os, ot, FK, ou, FL, ov, cA, FM, ay, az int32
	var FN, f4, FO, FP, ow, FQ, ox, oy, I, FR, FS, FT, FU, FV, FW, FX int32
	var FY, oz, oA, FZ, f5, f6, F0, f7, f8, f9, oB, oC, oD, ga, oE, gb int32
	var F1, F2, F3, F4, oF, cB, F5, bg, cC, gc, F6, F7, oG, F8, oH, bh int32
	var F9, oI, Ga, Gb, oJ, gd, Gc, Gd, oK, ge, oL, oM, Ge, Gf, oN, Gg int32
	var oO, Gh, oP, oQ, Gi, oR, Gj, Gk, bi, cD, gf, Gl, Gm, oS, Gn, oT int32
	var oU, bj, Go, oV, Gp, Gq, oW, Gr, gg, oX, oY, Gs, Gt, oZ, Gu, o0 int32
	var Gv, o1, Gw, Gx, o2, Gy, Gz, GA, GB, GC, GD, GE, bk, gh, gi, GF int32
	var GG, o3, GH, o4, ao, GI, GJ, bl, gj, gk, GK, GL, o5, GM, o6, cE int32
	var GN, GO, GP, GQ, GR, aA, GS, o7, cF, gl, GT, GU, o8, GV, o9, pa int32
	var aB, GW, GX, pb, GY, pc, GZ, pd, G1, G2, G3, G4, G5, q, G6, pe int32
	var gm, G7, gn, gp, G8, ab, G9, Ha, pf, pg, ph, pi, gq, gr, pj, Hb int32
	var pk, Hc, pl, gs, pm, gt, Hd, He, Hf, Hg, Hh, pn, Hi, po, Hj, pp int32
	var Hk, Hl, Hm, gu, pq, pr, gv, gw, ps, Hn, pt, Ho, pu, gx, pv, gy int32
	var Hp, pw, px, py, gz, gA, pz, Hq, pA, Hr, pB, gB, pC, gC, gD, pD int32
	var pE, cG, gE, gF, Hs, pF, Ht, Hu, Hv, pG, pH, Hw, Hx, Hy, Hz, HA int32
	var pI, pJ, gG, gH, gI, HB, HC, pK, HD, HE, HF, pL, HG, HH, HI, j int32
	var R, HJ, gJ, HK, HL, S, HM, HN, HO, aC, HP, HQ, pM, HR, HS, pN int32
	var gK, HT, gL, gM, HU, cH, pO, HV, pP, HW, pQ, HX, HY, HZ, gN, H0 int32
	var H1, H2, H3, pR, H4, H5, gO, pS, pT, pU, pV, H6, H7, pW, H8, pX int32
	var bm, H9, Ia, gP, ac, Ib, Ic, Id, Ie, pY, pZ, p0, If, gQ, p1, p2 int32
	var Ig, cI, p3, Ih, gR, Ii, p4, Ij, Ik, p5, p6, p7, Il, gS, p8, p9 int32
	var Im, cJ, qa, In, gT, Io, qb, Ip, Iq, qc, qd, qe, Ir, Is, It, Iu int32
	var Iv, qf, gU, aD, qg, Iw, b, x, qh, qi, qj, qk, ql, T, gV, cK int32
	var ap, qm, gW, Ix, Iy, l, Iz, IA, IB, IC, ID, gX, qn, gY, gZ, qo int32
	var g0, qp, IE, qq, qr, g1, g2, qs, IF, qt, IG, qu, g3, qv, g4, IH int32
	var II, IJ, qw, IK, qx, qy, IL, IM, IN, IO, IP, IQ, IR, g5, IS, IT int32
	var cL, g6, cM, IU, qz, IV, qA, ad, bn, IW, IX, g7, qB, IY, IZ, g8 int32
	var g9, I0, qC, ha, qD, cN, cO, I1, qE, I2, I3, qF, hb, qG, hc, hd int32
	var qH, I4, I5, he, I6, qI, I7, I8, hf, qJ, qK, I9, qL, qM, Ja, Jb int32
	var Jc, qN, u, Jd, Je, qO, Jf, qP, hg, bo, Jg, Jh, qQ, Ji, hh, qR int32
	var qS, Jj, cP, qT, Jk, hi, Jl, qU, Jm, Jn, qV, qW, qX, Jo, qY, Jp int32
	var Jq, Jr, Js, Jt, Ju, Jv, Jw, Jx, Jy, Jz, JA, JB, JC, JD, JE, JF int32
	var JG, JH, qZ, q0, q1, q2, JI, f, q3, ae, q4, hj, q5, hk, q6, hl int32
	var JJ, JK, aE, JL, JM, JN, hm, bp, JO, JP, hn, JQ, q7, cQ, JR, ho int32
	var JS, aF, JT, q8, q9, JU, hp, ra, rb, JV, cR, rc, JW, hq, JX, rd int32
	var JY, JZ, re, rf, rg, J0, J1, hr, rh, ri, J2, cS, rj, J3, hs, J4 int32
	var rk, J5, J6, rl, rm, rn, J7, J8, ro, J9, Ka, Kb, Kc, Kd, Ke, Kf int32
	var Kg, ht, rp, rq, Kh, rr, rs, Ki, Kj, Kk, rt, B, Kl, Km, Kn, p int32
	var cT, N, Ko, cU, Kp, Kq, Kr, Ks, Kt, hu, ru, hv, U, Ku, Kv, rv int32
	var rw, rx, hw, ry, Kw, Kx, Ky, bq, hx, rz, Kz, rA, KA, KB, KC, cV int32
	var rB, rC, KD, rD, KE, rE, cW, KF, rF, rG, KG, KH, KI, KJ, KK, rH int32
	var rI, KL, rJ, KM, KN, hy, cX, aG, cY, KO, KP, br, KQ, cZ, KR, c0 int32
	var KS, KT, af, KU, rK, rL, rM, hz, rN, KV, KW, KX, bs, hA, rO, KY int32
	var rP, KZ, K0, K1, c1, rQ, rR, K2, rS, K3, rT, c2, K4, rU, K5, K6 int32
	var rV, rW, rX, hB, hC, rY, hD, ag, K7, rZ, r0, r1, hE, r2, K8, K9 int32
	var La, bt, hF, r3, Lb, r4, Lc, Ld, Le, c3, r5, r6, Lf, r7, Lg, r8 int32
	var c4, Lh, r9, Li, Lj, sa, sb, Lk, sc, hG, hH, sd, se, Ll, sf, sg int32
	var sh, Lm, si, hI, bu, Ln, c5, Lo, c6, Lp, Lq, sj, ah, Lr, sk, sl int32
	var sm, hJ, sn, Ls, Lt, Lu, bv, hK, so, Lv, sp, Lw, Lx, Ly, c7, sq int32
	var sr, Lz, ss, LA, st, c8, LB, su, LC, LD, sv, bw, LE, LF, hL, sw int32
	var hM, hN, sx, sy, LG, sz, sA, sB, LH, sC, sD, LI, LJ, LK, LL, LM int32
	var LN, LO, LP, LQ, sE, LR, hO, LS, LT, sF, hP, sG, LU, hQ, hR, aH int32
	var LV, sH, LW, LX, LY, sI, LZ, L0, sJ, sK, L6, sL, L9, sM, Ma, sN int32
	var Mb, Mc, Md, h, sO, sP, sQ, sR, sS, hS, c9, Me, Mf, r, sT, Mg int32
	var C, sU, hT, bx, Mh, Mi, Mj, Mk, Ml, Mm, Mn, Mo, by, Mp, Mq, Mr int32
	var Ms, Mt, J, hU, hV, Mu, Mv, Mw, Mx, My, Mz, hW, MA, v, MB, hX int32
	var sV, MC, MD, hY, hZ, ME, sW, h0, sX, da, db, MF, sY, MG, MH, sZ int32
	var h1, s0, h2, dc, h3, h4, MI, s1, h5, h6, h7, s2, s3, s4, h8, s5 int32
	var h9, MJ, MK, s6, ML, MM, MN, s7, MO, MP, ia, ib, MQ, s8, ic, s9 int32
	var dd, de, MR, ta, MS, MT, tb, id, tc, ie, bz, MU, td, MV, MW, MX int32
	var ig, df, ih, te, ii, MY, MZ, M0, M1, M2, tf, M3, M4, tg, M5, M6 int32
	var M7, M8, M9, dg, bA, th, Na, aq, Nb, Nc, Nd, Ne, ti, ij, tj, tk int32
	var ik, dh, il, Nf, tl, Ng, Nh, tm, Ni, ai, Nj, tn, to, im, in, tp int32
	var Nk, tq, Nl, tr, io, ts, ip, Nm, Nn, iq, No, Np, Nq, Nr, Ns, Nt int32
	var bB, Nu, Nv, tt, Nw, Nx, Ny, Nz, NA, NB, NC, ND, tu, tv, tw, k int32
	var NE, tx, NF, ty, tz, tA, NG, NH, ir, is, NI, tB, it, tC, di, dj int32
	var NJ, tD, NK, NL, tE, iu, tF, iv, iw, NM, tG, NN, NO, NP, NQ, tH int32
	var NR, NS, NT, NU, NV, NW, tI, NX, NY, NZ, N0, aI, aJ, bC, N1, N2 int32
	var ix, N3, N4, tJ, N5, tK, bD, N6, N7, tL, N8, tM, N9, tN, Oa, tO int32
	var tP, Ob int32
	var Oc, Od, bE, iy, Oe, tQ, tR, bF, iz, Of, Og, Oh, Oi int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = uI, vH, vN, vT, wa, ww, wz, wB, wK, wM, xB, x2, x4, x5, x9, yt
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = yy, yC, yE, yG, yK, y4, y9, zt, zv, zw, zA, Aj, Ao, AF, AQ, AX
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = AZ, A0, A7, BY, B3, B6, B8, CU, CW, CX, C5, Dh, Ew, Ez, EO, ER
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Fj, Gy, GC, GN, G2, HG, IM, IP, IS, IY, MC, MN, MO, MV, M3, NG
	_ = NN
	i = 0
	tS = m.G0
	g = tS - 128
	m.G0 = g
	if l0 == i {
		goto e
	}
	tT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, _consts[148])) = tT
	tU = int32(*(*uint8)(unsafe.Add(a, _consts[149])))
	if tU&1 != 0 {
		goto b7
	}
b8:
	tZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	O = tZ
k:
	aj = O & 65535
	if uint32(aj) <= 517 {
		goto b9
	}
	switch aj - 518 {
	case 0:
		goto ca
	case 1:
		goto cb
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 17, 19, 22, 23, 25, 26:
		goto l
	case 14:
		goto cc
	case 15:
		goto cd
	case 16:
		goto ce
	case 18:
		goto cf
	case 20:
		goto cg
	case 21:
		goto ch
	case 24:
		goto ci
	case 27:
		goto cj
	default:
	}
	switch aj - 772 {
	case 0:
		goto ck
	case 1, 3:
		goto l
	case 2:
		goto cl
	case 4:
		goto cm
	default:
	}
	switch aj - 1024 {
	case 0:
		goto cn
	case 1:
		goto co
	case 2:
		goto cp
	default:
	}
l:
	Fn9894(m, g+104, l0)
	a = m.M
	NY = m.ExcPending
	if NY != 0 {
		goto a
	}
	Fn9897(m, g+104)
	a = m.M
	NZ = m.ExcPending
	if NZ != 0 {
		goto a
	}
b:
	N0 = *(*int32)(unsafe.Add(a, _consts[150]))
	if N0 == 0 {
		goto e
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if uint32(aI) <= 278 {
		goto cq
	}
	if aI == 279 {
		goto e
	}
	if aI == 539 {
		goto e
	}
	if aI == 776 {
		goto e
	}
am:
	aJ = *(*int32)(unsafe.Add(a, _consts[151]))
	bC = *(*int32)(unsafe.Add(a, uint32(aJ)+64))
	if bC != 0 {
		goto cr
	}
cs:
	*(*int32)(unsafe.Add(a, uint32(aJ)+64)) = bC + 1
	ix = *(*int32)(unsafe.Add(a, _consts[152]))
	if uint32(bC) < uint32(ix) {
		goto ct
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = ix << 2
	N4 = *(*int32)(unsafe.Add(a, uint32(aJ)+68))
	tJ = Fn9491(m, N4, ix*112)
	a = m.M
	N5 = m.ExcPending
	if N5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+68)) = tJ
	tK = tJ
cu:
	bD = tK + bC*28
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(bD)+24)) = 105
	*(*int64)(unsafe.Add(a, uint32(bD)+8)) = -1
	N6 = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, uint32(bD)+20)) = N6
	N7 = *(*int32)(unsafe.Add(a, _consts[150]))
	*(*int32)(unsafe.Add(a, uint32(bD)+16)) = N7
e:
	m.G0 = g + 128
	return
cv:
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = t
	if t == 1 {
		goto cw
	}
	tO = 8580701
cx:
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = tO
	if j2&65535 == 285 {
		goto cy
	}
	tP = 8781030
cz:
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = tP
	Fn11874(m, 64, 8559708, g - -64)
	a = m.M
	Ob = m.ExcPending
	if Ob != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	if O&65535 == 285 {
		goto cB
	}
	tN = 8781030
cC:
	*(*int32)(unsafe.Add(a, uint32(g))) = tN
	Fn11874(m, 64, 8435199, g)
	a = m.M
	Oa = m.ExcPending
	if Oa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	if O&65535 == 285 {
		goto cD
	}
	tM = 8781030
cE:
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = tM
	Fn11874(m, 64, 8520335, g+80)
	a = m.M
	N9 = m.ExcPending
	if N9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	if O&65535 == 285 {
		goto cG
	}
	tL = 8781030
cH:
	*(*int32)(unsafe.Add(a, uint32(g)+96)) = tL
	Fn11874(m, 64, 8903433, g+96)
	a = m.M
	N8 = m.ExcPending
	if N8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if uint32(D) <= 278 {
		goto cI
	}
	if D == 279 {
		O = D
		goto k
	}
	if D == 539 {
		O = D
		goto k
	}
	if D == 776 {
		O = D
		goto k
	}
ao:
	aK = *(*int32)(unsafe.Add(a, _consts[151]))
	dk = *(*int32)(unsafe.Add(a, uint32(aK)+64))
	*(*int32)(unsafe.Add(a, uint32(aK)+64)) = dk + 1
	dl = *(*int32)(unsafe.Add(a, _consts[152]))
	if uint32(dk) < uint32(dl) {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = dl << 2
	tW = *(*int32)(unsafe.Add(a, uint32(aK)+68))
	iA = Fn9491(m, tW, dl*112)
	a = m.M
	tX = m.ExcPending
	if tX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+68)) = iA
	iB = iA
cK:
	bG = iB + dk*28
	*(*int32)(unsafe.Add(a, uint32(bG)+24)) = 101
	*(*int64)(unsafe.Add(a, uint32(bG)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(bG)+12)) = 4294967295
	tY = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, uint32(bG)+20)) = tY
	goto b8
cI:
	switch D - 132 {
	case 0, 6:
		O = D
		goto k
	case 1, 2, 3, 4, 5:
		goto ao
	default:
	}
	if D != 70 {
		goto ao
	}
	O = D
	goto k
cJ:
	tV = *(*int32)(unsafe.Add(a, uint32(aK)+68))
	iB = tV
	goto cK
a:
	return
cb:
	tI = 0
	Fn9898(m, tI, l0, tI)
	a = m.M
	NX = m.ExcPending
	if NX != 0 {
		goto a
	}
	goto e
ca:
	Fn9896(m, g+104, l0, 1, 0)
	a = m.M
	NV = m.ExcPending
	if NV != 0 {
		goto a
	}
	Fn9897(m, g+104)
	a = m.M
	NW = m.ExcPending
	if NW != 0 {
		goto a
	}
	goto e
cL:
	Fn9895(m, l0)
	a = m.M
	NU = m.ExcPending
	if NU != 0 {
		goto a
	}
	goto b
cM:
	Fn9894(m, 0, l0)
	a = m.M
	NT = m.ExcPending
	if NT != 0 {
		goto a
	}
	goto b
cN:
	NA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	NB = *(*int32)(unsafe.Add(a, uint32(NA)+8))
	NC = int32(*(*uint8)(unsafe.Add(a, _consts[153])))
	if NC == 1 {
		goto cO
	}
cP:
	tu = *(*int32)(unsafe.Add(a, _consts[154]))
	tv = *(*int32)(unsafe.Add(a, uint32(tu)+12))
	tw = tv + 26
	k = Fn9490(m, tw&-8+24)
	a = m.M
	NE = m.ExcPending
	if NE != 0 {
		goto a
	}
	tx = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(tx)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = tw
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = tx
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	Og = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(k)+17)) = Og
	Oh = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(k)+25)) = Oh
	Oi = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(k)+33)) = Oi
	NF = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	*(*uint8)(unsafe.Add(a, uint32(k)+41)) = uint8(NF)
	ty = tv + 1
	if ty != 0 {
		goto cQ
	}
cR:
	tz = *(*int32)(unsafe.Add(a, _consts[159]))
	tA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if tA == 0 {
		goto cS
	}
	ir = tA
cT:
	is = *(*int32)(unsafe.Add(a, uint32(tz)+16))
	NI = *(*int32)(unsafe.Add(a, uint32(tz)+12))
	tB = *(*int32)(unsafe.Add(a, uint32(is+(NI|ir)<<2)))
	if tB == -1 {
		goto cU
	}
	it = tB + is
	tC = *(*int32)(unsafe.Add(a, uint32(it)+20))
	if tC == k {
		iv = it
		goto ap
	}
	di = it
	dj = tC
cV:
	NJ = *(*int32)(unsafe.Add(a, uint32(di)+16))
	if NJ != ir {
		goto N
	}
	if dj == 0 {
		goto N
	}
	tD = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	NK = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if tD != NK {
		goto N
	}
	NL = Fn28009(m, dj+16, k+16, tD)
	a = m.M
	if NL == 0 {
		iv = di
		goto ap
	}
N:
	tE = *(*int32)(unsafe.Add(a, uint32(di)+12))
	if tE == -1 {
		goto cW
	}
	iu = tE + is
	tF = *(*int32)(unsafe.Add(a, uint32(iu)+20))
	if tF != k {
		di = iu
		dj = tF
		goto cV
	}
	iv = iu
ap:
	iw = iv
aq:
	if iw == 0 {
		goto cX
	}
cY:
	NP = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if NP&64 != 0 {
		goto ar
	}
	NQ = *(*int32)(unsafe.Add(a, uint32(k)))
	tH = NQ - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = tH
	if tH != 0 {
		goto ar
	}
	Fn9443(m, k)
	a = m.M
	NR = m.ExcPending
	if NR != 0 {
		goto a
	}
ar:
	goto b
ci:
	M9 = m.G0
	dg = M9 - 16
	m.G0 = dg
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	th = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Na = int32(*(*uint8)(unsafe.Add(a, _consts[153])))
	if Na == 0 {
		goto cZ
	}
	if bA == 0 {
		goto c0
	}
	Nc = *(*int32)(unsafe.Add(a, _consts[160]))
	if Nc == 0 {
		goto c1
	}
c2:
	Fn11874(m, 64, 8899707, 0)
	a = m.M
	Ne = m.ExcPending
	if Ne != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	Md = m.G0
	h = Md - 96
	m.G0 = h
	sO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if sO == 0 {
		goto as
	}
	sP = i
	sQ = sO
	sR = i
	sS = i
	hS = l0 + 12
c4:
	c9 = *(*int32)(unsafe.Add(a, uint32(hS)))
	Me = int32(*(*uint16)(unsafe.Add(a, uint32(c9))))
	if Me == 146 {
		goto c5
	}
	Mf = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	r = *(*int32)(unsafe.Add(a, uint32(Mf)+8))
	sT = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+32)) = uint8(sT)
	Fn9871(m, h+40, c9+12, sT)
	a = m.M
	Mg = m.ExcPending
	if Mg != 0 {
		goto a
	}
	C = r + 16
	sU = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if sU&-2 == 4 {
		goto c6
	}
c7:
	hV = *(*int32)(unsafe.Add(a, _consts[160]))
	if hV != 0 {
		goto c8
	}
	My = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if My&64 != 0 {
		hW = r
		goto at
	}
	Mz = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = Mz + 1
	hW = r
at:
	MA = *(*int32)(unsafe.Add(a, _consts[161]))
	v = m.T0[MA].(func(*base.Module, int32) int32)(m, hW)
	a = m.M
	MB = m.ExcPending
	if MB != 0 {
		goto a
	}
	hX = *(*int32)(unsafe.Add(a, _consts[162]))
	if hX == 0 {
		goto O
	}
	sV = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if sV == 0 {
		goto c9
	}
	hY = sV
da:
	hZ = *(*int32)(unsafe.Add(a, uint32(hX)+16))
	ME = *(*int32)(unsafe.Add(a, uint32(hX)+12))
	sW = *(*int32)(unsafe.Add(a, uint32(hZ+(ME|hY)<<2)))
	if sW == -1 {
		goto db
	}
	h0 = sW + hZ
	sX = *(*int32)(unsafe.Add(a, uint32(h0)+20))
	if sX == r {
		h2 = h0
		goto au
	}
	da = h0
	db = sX
dc:
	MF = *(*int32)(unsafe.Add(a, uint32(da)+16))
	if MF != hY {
		goto P
	}
	if db == 0 {
		goto P
	}
	sY = *(*int32)(unsafe.Add(a, uint32(db)+12))
	MG = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if sY != MG {
		goto P
	}
	MH = Fn28009(m, db+16, r+16, sY)
	a = m.M
	if MH == 0 {
		h2 = da
		goto au
	}
P:
	sZ = *(*int32)(unsafe.Add(a, uint32(da)+12))
	if sZ == -1 {
		goto dd
	}
	h1 = sZ + hZ
	s0 = *(*int32)(unsafe.Add(a, uint32(h1)+20))
	if s0 != r {
		da = h1
		db = s0
		goto dc
	}
	h2 = h1
au:
	dc = h2
av:
	if dc == 0 {
		goto O
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if h3 == v {
		goto O
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+12))
	MI = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if h4 != MI {
		goto aw
	}
	s1 = 16
	h5 = 0
	if h4 == h5 {
		h9 = h5
		goto ax
	}
	h6 = h3 + s1
	h7 = v + s1
	s2 = h4
de:
	s3 = int32(*(*uint8)(unsafe.Add(a, uint32(h6))))
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(h7))))
	if s3 == s4 {
		goto df
	}
	h9 = s3 - s4
ax:
	if h9 != 0 {
		goto aw
	}
O:
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = v
	MJ = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+56)) = uint8(MJ)
	MK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if MK&64 != 0 {
		goto dg
	}
	s6 = 262
dh:
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = s6
	ML = Fn9866(m, 0, 143, h+56, h+32)
	a = m.M
	MM = m.ExcPending
	if MM != 0 {
		goto a
	}
	MN = 25637796
	s7 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if s7 == 0 {
		goto di
	}
	ia = s7
dj:
	ib = *(*int32)(unsafe.Add(a, _consts[163]))
	MQ = *(*int32)(unsafe.Add(a, _consts[164]))
	s8 = *(*int32)(unsafe.Add(a, uint32(ib+(MQ|ia)<<2)))
	if s8 == -1 {
		goto dk
	}
	ic = s8 + ib
	s9 = *(*int32)(unsafe.Add(a, uint32(ic)+20))
	if s9 == v {
		ie = ic
		goto ay
	}
	dd = ic
	de = s9
dl:
	MR = *(*int32)(unsafe.Add(a, uint32(dd)+16))
	if MR != ia {
		goto Q
	}
	if de == 0 {
		goto Q
	}
	ta = *(*int32)(unsafe.Add(a, uint32(de)+12))
	MS = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ta != MS {
		goto Q
	}
	MT = Fn28009(m, de+16, v+16, ta)
	a = m.M
	if MT == 0 {
		ie = dd
		goto ay
	}
Q:
	tb = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	if tb == -1 {
		goto dm
	}
	id = tb + ib
	tc = *(*int32)(unsafe.Add(a, uint32(id)+20))
	if tc != v {
		dd = id
		de = tc
		goto dl
	}
	ie = id
ay:
	bz = ie
az:
	if bz != 0 {
		goto dn
	}
	td = 4
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = td
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = td
	MV = Fn11292(m, 25637796, v, h+80)
	a = m.M
	MW = m.ExcPending
	if MW != 0 {
		goto a
	}
do:
	MX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ig = sP
	df = MX
	ih = ML
dp:
	te = sS + 1
	if uint32(te) < uint32(df) {
		sP = ig
		sQ = df
		sR = ih
		sS = te
		hS = hS + 4
		goto c4
	}
	if ig == 0 {
		goto as
	}
	if 3 <= uint32(df) {
		goto dq
	}
	ii = 0
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = ii
	MY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn9889(m, h+32, MY, ii, 64, ii)
	a = m.M
	MZ = m.ExcPending
	if MZ != 0 {
		goto a
	}
	M0 = 210
	*(*uint8)(unsafe.Add(a, uint32(ih)+24)) = uint8(M0)
	M1 = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+56)) = uint8(M1)
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = 13
	M2 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = M2
	tf = 0
	M3 = Fn9866(m, tf, 137, h+56, tf)
	a = m.M
	M4 = m.ExcPending
	if M4 != 0 {
		goto a
	}
	tg = *(*int32)(unsafe.Add(a, _consts[151]))
	M5 = *(*int32)(unsafe.Add(a, uint32(tg)+4))
	*(*int32)(unsafe.Add(a, uint32(tg)+4)) = M5 | 268435456
as:
	m.G0 = h + 96
	goto b
dr:
	Fn9893(m, l0)
	a = m.M
	Mc = m.ExcPending
	if Mc != 0 {
		goto a
	}
	goto b
cj:
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	LS = *(*int32)(unsafe.Add(a, uint32(hO)+8))
	if LS != 0 {
		goto ds
	}
dt:
	goto b
du:
	sE = 0
	Fn9887(m, sE, l0, sE)
	a = m.M
	LR = m.ExcPending
	if LR != 0 {
		goto a
	}
	goto b
ch:
	Kn = m.G0
	p = Kn - 80
	m.G0 = p
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = *(*int32)(unsafe.Add(a, _consts[165]))
	Ko = *(*int32)(unsafe.Add(a, uint32(N)+292))
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Kp = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	Kq = *(*int32)(unsafe.Add(a, uint32(N)+276))
	Kr = Fn9491(m, Ko, (Kp+Kq)<<3)
	a = m.M
	Ks = m.ExcPending
	if Ks != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(N)+292)) = Kr
	Kt = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	if Kt != 0 {
		goto dv
	}
dw:
	if cT == 0 {
		goto aA
	}
	KN = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	if KN == 0 {
		goto aA
	}
	hy = i
dx:
	cX = *(*int32)(unsafe.Add(a, uint32(cT+12+hy<<2)))
	aG = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	KO = int32(*(*uint16)(unsafe.Add(a, uint32(cX))))
	if KO == 540 {
		goto dy
	}
	hI = int32(*(*uint16)(unsafe.Add(a, uint32(cX)+2)))
	if hI&16 != 0 {
		goto dz
	}
	if hI&64 != 0 {
		goto dA
	}
	bu = Fn9463(m)
	a = m.M
	Ln = m.ExcPending
	if Ln != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	Lo = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(Lo)+8))
	Lp = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+4)))
	if Lp&64 == 0 {
		goto dB
	}
dC:
	*(*int32)(unsafe.Add(a, uint32(bu))) = c6
	sj = 0
	if c5 != 0 {
		goto dD
	}
	sv = sj
dE:
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = hI
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = sv
	if aG == 0 {
		hL = sj
		goto aB
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	LE = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+4)))
	if LE&64 != 0 {
		hL = bw
		goto aB
	}
	LF = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = LF + 1
	hL = bw
aB:
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = hL
	sw = *(*int32)(unsafe.Add(a, _consts[165]))
	hM = *(*int32)(unsafe.Add(a, uint32(sw)+296))
	if hM == 0 {
		goto dF
	}
	hN = hM
	sx = -1
dG:
	sy = sx + 1
	LG = *(*int32)(unsafe.Add(a, uint32(hN)))
	if LG != 0 {
		hN = hN + 4
		sx = sy
		goto dG
	}
	sz = sy
dH:
	sA = sz << 2
	sB = Fn9491(m, hM, sA+8)
	a = m.M
	LH = m.ExcPending
	if LH != 0 {
		goto a
	}
	sC = sB + sA
	*(*int32)(unsafe.Add(a, uint32(sC))) = bu
	*(*int32)(unsafe.Add(a, uint32(sC+4))) = 0
	*(*int32)(unsafe.Add(a, uint32(sw)+296)) = sB
dI:
	sD = hy + 1
	LI = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	if uint32(sD) < uint32(LI) {
		hy = sD
		goto dx
	}
aA:
	m.G0 = p + 80
	goto b
cm:
	qZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	q1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	JI = m.G0
	f = JI - 112
	m.G0 = f
	q3 = *(*int32)(unsafe.Add(a, uint32(qZ)+8))
	if q3 != 0 {
		goto dJ
	}
dK:
	m.G0 = f + 112
	goto b
cl:
	qf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	qg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Iw = m.G0
	b = Iw - 192
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, _consts[165]))
	qh = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if qh&268435456 == 0 {
		goto dL
	}
	JG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = JG
	Fn11874(m, 64, 8549304, b+144)
	a = m.M
	JH = m.ExcPending
	if JH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	HI = m.G0
	j = HI - 96
	m.G0 = j
	R = *(*int32)(unsafe.Add(a, _consts[165]))
	HJ = int32(*(*uint8)(unsafe.Add(a, uint32(R)+19)))
	if HJ&16 != 0 {
		goto dM
	}
	Fn11874(m, 64, 8528165, 0)
	a = m.M
	It = m.ExcPending
	if It != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dN:
	pL = 0
	HG = Fn9883(m, pL, l0, 1, pL, -1)
	a = m.M
	HH = m.ExcPending
	if HH != 0 {
		goto a
	}
	goto b
cg:
	G5 = m.G0
	q = G5 - 48
	m.G0 = q
	G6 = *(*int32)(unsafe.Add(a, _consts[150]))
	pe = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G7 = *(*int32)(unsafe.Add(a, uint32(gm)+8))
	if G7 != 0 {
		goto dO
	}
dP:
	if pe != 0 {
		goto dQ
	}
dR:
	m.G0 = q + 48
	goto b
ck:
	E1 = m.G0
	Q = E1 - 16
	m.G0 = Q
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E3 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cp = Fn9493(m, 4, E3, 0)
	a = m.M
	E4 = m.ExcPending
	if E4 != 0 {
		goto a
	}
	n8 = *(*int32)(unsafe.Add(a, _consts[166]))
	E5 = *(*int32)(unsafe.Add(a, _consts[167]))
	E6 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if E6|a8 != 0 {
		goto dS
	}
	Fn11874(m, 64, 8403026, 0)
	a = m.M
	Gr = m.ExcPending
	if Gr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	CP = m.G0
	c = CP - 80
	m.G0 = c
	CQ = *(*int32)(unsafe.Add(a, _consts[168]))
	if uint32(c) <= uint32(CQ) {
		goto aC
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	CR = *(*int32)(unsafe.Add(a, _consts[169]))
	mS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn9910(m, c+56, mS)
	a = m.M
	CS = m.ExcPending
	if CS != 0 {
		goto a
	}
	Fn9911(m, CR, c+56, mS)
	a = m.M
	CT = m.ExcPending
	if CT != 0 {
		goto a
	}
	CU = 25637744
	CV = *(*int32)(unsafe.Add(a, _consts[170]))
	CW = 25637748
	mT = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, _consts[170])) = mT
	mU = mT + 1
	*(*int32)(unsafe.Add(a, _consts[171])) = mU
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	CX = 25637752
	CY = *(*int32)(unsafe.Add(a, _consts[172]))
	mV = Fn9491(m, CY, mU*20)
	a = m.M
	CZ = m.ExcPending
	if CZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[172])) = mV
	C0 = *(*int32)(unsafe.Add(a, _consts[171]))
	fk = mV + C0*20
	C1 = 1
	*(*uint8)(unsafe.Add(a, uint32(fk-4))) = uint8(C1)
	*(*int32)(unsafe.Add(a, uint32(fk-8))) = CV
	P = -1
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if mW&6 != 0 {
		goto dT
	}
	mX = 0
	mY = P
dU:
	*(*int32)(unsafe.Add(a, uint32(fk-20))) = mY
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(mX)
	C5 = Fn11755(m, 25637616, c+32)
	a = m.M
	C6 = m.ExcPending
	if C6 != 0 {
		goto a
	}
	mZ = *(*int32)(unsafe.Add(a, _consts[151]))
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+44))
	*(*int32)(unsafe.Add(a, uint32(mZ)+44)) = m0 + 1
	C7 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(C7)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = m0
	C8 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if C8 == 0 {
		w = i
		L = P
		goto g
	}
	m1 = 0
	fl = H + 12
	cf = m1
	m2 = m1
dV:
	m3 = *(*int32)(unsafe.Add(a, uint32(fl)))
	C9 = *(*int32)(unsafe.Add(a, uint32(m3)+8))
	if C9 == 0 {
		Z = cf
		goto A
	}
	m4 = m3 + 8
	Fn9872(m, m4)
	a = m.M
	Da = m.ExcPending
	if Da != 0 {
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(m4)))
	Db = int32(*(*uint16)(unsafe.Add(a, uint32(fm))))
	if Db != 64 {
		w = i
		L = P
		goto g
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(fm)+16)))
	switch cg - 4 {
	case 0, 2:
		goto dW
	default:
		w = i
		L = P
	}
g:
	Du = *(*int32)(unsafe.Add(a, uint32(H)+8))
	fq = Fn9493(m, 4, Du, 0)
	a = m.M
	Dv = m.ExcPending
	if Dv != 0 {
		goto a
	}
	Dw = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if Dw != 0 {
		goto dX
	}
	nK = i
dY:
	a6 = *(*int32)(unsafe.Add(a, _consts[151]))
	cm = *(*int32)(unsafe.Add(a, uint32(a6)+64))
	*(*int32)(unsafe.Add(a, uint32(a6)+64)) = cm + 1
	fL = *(*int32)(unsafe.Add(a, _consts[152]))
	if uint32(cm) < uint32(fL) {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = fL << 2
	Ej = *(*int32)(unsafe.Add(a, uint32(a6)+68))
	nL = Fn9491(m, Ej, fL*112)
	a = m.M
	Ek = m.ExcPending
	if Ek != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+68)) = nL
	nM = nL
d0:
	nN = cm * 28
	a7 = nM + nN
	*(*int32)(unsafe.Add(a, uint32(a7)+24)) = 42
	*(*int64)(unsafe.Add(a, uint32(a7)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(a7)+12)) = 4294967295
	El = *(*int32)(unsafe.Add(a, _consts[148]))
	nO = 0
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = nO
	*(*int32)(unsafe.Add(a, uint32(a7)+20)) = El
	Em = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if Em != 0 {
		goto d1
	}
d2:
	fO = *(*int32)(unsafe.Add(a, _consts[151]))
	if nK != 0 {
		fP = fO
		goto aD
	}
	EI = *(*int32)(unsafe.Add(a, uint32(fO)+68))
	n1 = EI + cm*28
	EJ = int32(*(*uint8)(unsafe.Add(a, uint32(n1)+24)))
	if EJ == 42 {
		goto d3
	}
	n2 = 8
d4:
	EK = *(*int32)(unsafe.Add(a, uint32(fO)+64))
	*(*int32)(unsafe.Add(a, uint32(n1+n2))) = EK
	co = *(*int32)(unsafe.Add(a, _consts[151]))
	if w == 0 {
		fP = co
		goto aD
	}
	EL = *(*int32)(unsafe.Add(a, uint32(co)+68))
	EM = *(*int32)(unsafe.Add(a, uint32(co)+64))
	*(*int32)(unsafe.Add(a, uint32(EL+L*28)+16)) = EM
	fP = co
aD:
	EN = *(*int32)(unsafe.Add(a, _consts[172]))
	EO = 25637744
	EP = *(*int32)(unsafe.Add(a, _consts[170]))
	fQ = EN + EP*20
	n3 = *(*int32)(unsafe.Add(a, uint32(fP)+64))
	*(*int32)(unsafe.Add(a, uint32(fQ)+8)) = n3
	*(*int32)(unsafe.Add(a, uint32(fQ)+4)) = n3
	EQ = *(*int32)(unsafe.Add(a, uint32(fQ)+12))
	*(*int32)(unsafe.Add(a, _consts[170])) = EQ
	ER = 25637616
	ES = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int32)(unsafe.Add(a, _consts[173])) = ES - 1
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if n4&6 != 0 {
		goto d5
	}
	if n4 != 1 {
		goto B
	}
	EV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if EV == 0 {
		goto B
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	EW = *(*int32)(unsafe.Add(a, uint32(n6)))
	n7 = EW - 1
	*(*int32)(unsafe.Add(a, uint32(n6))) = n7
	if n7 != 0 {
		goto B
	}
	EX = *(*int32)(unsafe.Add(a, uint32(c)+64))
	Fn11804(m, EX)
	a = m.M
	EY = m.ExcPending
	if EY != 0 {
		goto a
	}
B:
	Fn9443(m, fq)
	a = m.M
	EZ = m.ExcPending
	if EZ != 0 {
		goto a
	}
	m.G0 = c + 80
	goto b
d6:
	Cb = m.G0
	Y = Cb - 32
	m.G0 = Y
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 2 <= uint32(fb) {
		goto d7
	}
	b9 = i
	mv = fb
d8:
	if mv == 0 {
		goto aE
	}
	ca = 0
	cb = i
d9:
	fc = *(*int32)(unsafe.Add(a, uint32(ca+(l0+12))))
	mw = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(fc)+8))
	if cc != 0 {
		goto ea
	}
	Fn9888(m, mw)
	a = m.M
	CH = m.ExcPending
	if CH != 0 {
		goto a
	}
eb:
	mK = cb + 1
	mL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(mK) < uint32(mL) {
		ca = ca + 4
		cb = mK
		goto d9
	}
	if uint32(mL) < 2 {
		goto aE
	}
	fj = b9
	mM = 0
ec:
	mN = *(*int32)(unsafe.Add(a, _consts[151]))
	CI = *(*int32)(unsafe.Add(a, uint32(mN)+68))
	CJ = *(*int32)(unsafe.Add(a, uint32(fj)))
	mO = CI + CJ*28
	CK = int32(*(*uint8)(unsafe.Add(a, uint32(mO)+24)))
	if CK == 42 {
		goto ed
	}
	mP = 8
ee:
	CL = *(*int32)(unsafe.Add(a, uint32(mN)+64))
	*(*int32)(unsafe.Add(a, uint32(mO+mP))) = CL
	mQ = 1
	mR = mM + mQ
	CM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(mR) < uint32(CM-mQ) {
		fj = fj + 4
		mM = mR
		goto ec
	}
	Fn9443(m, b9)
	a = m.M
	CN = m.ExcPending
	if CN != 0 {
		goto a
	}
aE:
	m.G0 = Y + 32
	goto b
co:
	Ar = m.G0
	d = Ar - 128
	m.G0 = d
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	switch al - 512 {
	case 0, 1, 2, 3:
		goto ef
	case 4, 38:
		aS = 1
		goto m
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		goto R
	default:
	}
	if uint32(al-768) < 3 {
		goto n
	}
	if al != 256 {
		goto R
	}
ef:
	b1 = al
	eF = av
	b2 = i
eg:
	eG = b1 & 65535
	if 2 <= uint32(eG-512) {
		goto eh
	}
	lF = *(*int32)(unsafe.Add(a, uint32(eF)+8))
	At = int32(*(*uint16)(unsafe.Add(a, uint32(lF))))
	b1 = At
	eF = lF
	b2 = b2 | base.B2i32(eG == 513)
	goto eg
cn:
	k5 = 0
	zc = m.G0
	e = zc - 48
	m.G0 = e
	zd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 3
	ze = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(ze)
	if bV == k5 {
		goto aF
	}
	zf = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	if zf == 0 {
		goto aF
	}
	et = bV + 12
	k6 = k5
ei:
	bW = *(*int32)(unsafe.Add(a, uint32(et)))
	Fn9897(m, e+8)
	a = m.M
	zg = m.ExcPending
	if zg != 0 {
		goto a
	}
	zh = int32(*(*uint16)(unsafe.Add(a, uint32(bW))))
	if zh == 262 {
		goto ej
	}
	zj = *(*int32)(unsafe.Add(a, _consts[168]))
	if uint32(e) <= uint32(zj) {
		goto S
	}
	zk = *(*int32)(unsafe.Add(a, _consts[169]))
	Fn9910(m, e+8, bW)
	a = m.M
	zl = m.ExcPending
	if zl != 0 {
		goto a
	}
	Fn9911(m, zk, e+8, bW)
	a = m.M
	zm = m.ExcPending
	if zm != 0 {
		goto a
	}
ek:
	k8 = k6 + 1
	zn = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	if uint32(k8) < uint32(zn) {
		et = et + 4
		k6 = k8
		goto ei
	}
aF:
	Fn9897(m, e+8)
	a = m.M
	zo = m.ExcPending
	if zo != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, _consts[151]))
	eu = *(*int32)(unsafe.Add(a, uint32(aP)+64))
	*(*int32)(unsafe.Add(a, uint32(aP)+64)) = eu + 1
	ev = *(*int32)(unsafe.Add(a, _consts[152]))
	if uint32(eu) < uint32(ev) {
		goto el
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = ev << 2
	zq = *(*int32)(unsafe.Add(a, uint32(aP)+68))
	k9 = Fn9491(m, zq, ev*112)
	a = m.M
	zr = m.ExcPending
	if zr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+68)) = k9
	la = k9
em:
	lb = eu * 28
	aQ = la + lb
	*(*int32)(unsafe.Add(a, uint32(aQ)+24)) = 42
	*(*int64)(unsafe.Add(a, uint32(aQ)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(aQ)+12)) = 4294967295
	zs = *(*int32)(unsafe.Add(a, _consts[148]))
	lc = 0
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = lc
	*(*int32)(unsafe.Add(a, uint32(aQ)+20)) = zs
	zt = 25637744
	zu = *(*int32)(unsafe.Add(a, _consts[170]))
	zv = 25637748
	ld = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, _consts[170])) = ld
	le = ld + 1
	*(*int32)(unsafe.Add(a, _consts[171])) = le
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = lc
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 0
	zw = 25637752
	zx = *(*int32)(unsafe.Add(a, _consts[172]))
	lf = Fn9491(m, zx, le*20)
	a = m.M
	zy = m.ExcPending
	if zy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[172])) = lf
	zz = *(*int32)(unsafe.Add(a, _consts[171]))
	lg = 20
	ew = lf + zz*lg
	lh = 0
	*(*uint8)(unsafe.Add(a, uint32(ew-4))) = uint8(lh)
	*(*int32)(unsafe.Add(a, uint32(ew-8))) = zu
	*(*int32)(unsafe.Add(a, uint32(ew-lg))) = -1
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(lh)
	zA = Fn11755(m, 25637616, e+32)
	a = m.M
	zB = m.ExcPending
	if zB != 0 {
		goto a
	}
	zC = *(*int32)(unsafe.Add(a, _consts[151]))
	zD = *(*int32)(unsafe.Add(a, uint32(zC)+64))
	Fn9888(m, zd)
	a = m.M
	zE = m.ExcPending
	if zE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 3
	zF = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(zF)
	zG = *(*int32)(unsafe.Add(a, _consts[151]))
	zH = *(*int32)(unsafe.Add(a, uint32(zG)+64))
	if bT == 0 {
		goto aG
	}
	zI = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	if zI == 0 {
		goto aG
	}
	ex = bT + 12
	li = 0
en:
	bX = *(*int32)(unsafe.Add(a, uint32(ex)))
	Fn9897(m, e+8)
	a = m.M
	zJ = m.ExcPending
	if zJ != 0 {
		goto a
	}
	zK = int32(*(*uint16)(unsafe.Add(a, uint32(bX))))
	if zK == 262 {
		goto eo
	}
	zM = *(*int32)(unsafe.Add(a, _consts[168]))
	if uint32(e) <= uint32(zM) {
		goto S
	}
	zN = *(*int32)(unsafe.Add(a, _consts[169]))
	Fn9910(m, e+8, bX)
	a = m.M
	zO = m.ExcPending
	if zO != 0 {
		goto a
	}
	Fn9911(m, zN, e+8, bX)
	a = m.M
	zP = m.ExcPending
	if zP != 0 {
		goto a
	}
ep:
	lk = li + 1
	zQ = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	if uint32(lk) < uint32(zQ) {
		ex = ex + 4
		li = lk
		goto en
	}
aG:
	Fn9897(m, e+8)
	a = m.M
	zR = m.ExcPending
	if zR != 0 {
		goto a
	}
	ll = *(*int32)(unsafe.Add(a, _consts[151]))
	zS = *(*int32)(unsafe.Add(a, uint32(ll)+68))
	lm = zS + lb
	zT = int32(*(*uint8)(unsafe.Add(a, uint32(lm)+24)))
	if zT == 42 {
		goto eq
	}
	ln = 8
er:
	zU = *(*int32)(unsafe.Add(a, uint32(ll)+64))
	*(*int32)(unsafe.Add(a, uint32(lm+ln))) = zU
	zV = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(zV)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 3
	if bU == 0 {
		goto aH
	}
	zW = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	if zW == 0 {
		goto aH
	}
	ey = bU + 12
	lo = 0
es:
	bY = *(*int32)(unsafe.Add(a, uint32(ey)))
	Fn9897(m, e+8)
	a = m.M
	zX = m.ExcPending
	if zX != 0 {
		goto a
	}
	zY = int32(*(*uint16)(unsafe.Add(a, uint32(bY))))
	if zY == 262 {
		goto et
	}
	z0 = *(*int32)(unsafe.Add(a, _consts[168]))
	if uint32(e) <= uint32(z0) {
		goto S
	}
	z1 = *(*int32)(unsafe.Add(a, _consts[169]))
	Fn9910(m, e+8, bY)
	a = m.M
	z2 = m.ExcPending
	if z2 != 0 {
		goto a
	}
	Fn9911(m, z1, e+8, bY)
	a = m.M
	z3 = m.ExcPending
	if z3 != 0 {
		goto a
	}
eu:
	lq = lo + 1
	z4 = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	if uint32(lq) < uint32(z4) {
		ey = ey + 4
		lo = lq
		goto es
	}
aH:
	z5 = int32(*(*uint8)(unsafe.Add(a, _consts[149])))
	if z5&1 != 0 {
		goto ev
	}
ew:
	Aa = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if Aa != 2 {
		goto o
	}
	lt = *(*int32)(unsafe.Add(a, _consts[151]))
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+64))
	if lu == 0 {
		goto o
	}
	Ab = *(*int32)(unsafe.Add(a, uint32(lt)+68))
	eB = Ab + lu*28
	lv = eB - 1
	Ac = int32(*(*uint8)(unsafe.Add(a, uint32(lv))))
	if Ac != 2 {
		goto o
	}
	Ad = *(*int32)(unsafe.Add(a, uint32(eB-16)))
	Ae = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if Ad != Ae {
		goto o
	}
	lw = 1
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(eB-28)+24)))
	switch lx - 16 {
	case 0, 1, 2, 3, 4, 5, 32, 98, 99, 106, 107, 122, 132, 138:
		eC = lw
		goto aI
	case 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 100, 101, 102, 103, 104, 105, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 123, 124, 125, 126, 127, 128, 129, 130, 131, 133, 134, 135, 136, 137:
		goto aJ
	default:
	}
	ly = lx - 180
	if 16 < uint32(ly) {
		goto aJ
	}
	if int32(1)<<(uint(ly)%32)&82433 != 0 {
		eC = lw
		goto aI
	}
aJ:
	eC = 0
aI:
	if eC == 0 {
		goto o
	}
	Af = 34
	*(*uint8)(unsafe.Add(a, uint32(lv))) = uint8(Af)
o:
	lz = 0
	Ag = Fn9866(m, lz, 44, e+8, lz)
	a = m.M
	Ah = m.ExcPending
	if Ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Ag)+8)) = zD
	Ai = *(*int32)(unsafe.Add(a, _consts[172]))
	Aj = 25637744
	Ak = *(*int32)(unsafe.Add(a, _consts[170]))
	eD = Ai + Ak*20
	Al = *(*int32)(unsafe.Add(a, _consts[151]))
	Am = *(*int32)(unsafe.Add(a, uint32(Al)+64))
	*(*int32)(unsafe.Add(a, uint32(eD)+8)) = Am
	*(*int32)(unsafe.Add(a, uint32(eD)+4)) = zH
	An = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	*(*int32)(unsafe.Add(a, _consts[170])) = An
	Ao = 25637616
	Ap = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int32)(unsafe.Add(a, _consts[173])) = Ap - 1
	m.G0 = e + 48
	goto b
ce:
	yB = m.G0
	z = yB - 32
	m.G0 = z
	yC = 25637744
	yD = *(*int32)(unsafe.Add(a, _consts[170]))
	yE = 25637748
	kR = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, _consts[170])) = kR
	kS = kR + 1
	*(*int32)(unsafe.Add(a, _consts[171])) = kS
	kT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	yF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 0
	yG = 25637752
	yH = *(*int32)(unsafe.Add(a, _consts[172]))
	kU = Fn9491(m, yH, kS*20)
	a = m.M
	yI = m.ExcPending
	if yI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[172])) = kU
	yJ = *(*int32)(unsafe.Add(a, _consts[171]))
	kV = 20
	ep = kU + yJ*kV
	kW = 0
	*(*uint8)(unsafe.Add(a, uint32(ep-4))) = uint8(kW)
	kX = 8
	*(*int32)(unsafe.Add(a, uint32(ep-kX))) = yD
	*(*int32)(unsafe.Add(a, uint32(ep-kV))) = -1
	*(*uint8)(unsafe.Add(a, uint32(z)+8)) = uint8(kW)
	yK = Fn11755(m, 25637616, z+kX)
	a = m.M
	yL = m.ExcPending
	if yL != 0 {
		goto a
	}
	yM = *(*int32)(unsafe.Add(a, _consts[151]))
	yN = *(*int32)(unsafe.Add(a, uint32(yM)+64))
	Fn9888(m, yF)
	a = m.M
	yO = m.ExcPending
	if yO != 0 {
		goto a
	}
	yP = *(*int32)(unsafe.Add(a, _consts[168]))
	if uint32(yP) < uint32(z) {
		goto ex
	}
	Fn9882(m)
	a = m.M
	zb = m.ExcPending
	if zb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	xW = m.G0
	y = xW - 32
	m.G0 = y
	xX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	kv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aN = *(*int32)(unsafe.Add(a, _consts[151]))
	ej = *(*int32)(unsafe.Add(a, uint32(aN)+64))
	*(*int32)(unsafe.Add(a, uint32(aN)+64)) = ej + 1
	ek = *(*int32)(unsafe.Add(a, _consts[152]))
	if uint32(ej) < uint32(ek) {
		goto ey
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = ek << 2
	xZ = *(*int32)(unsafe.Add(a, uint32(aN)+68))
	kw = Fn9491(m, xZ, ek*112)
	a = m.M
	x0 = m.ExcPending
	if x0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+68)) = kw
	kx = kw
ez:
	ky = ej * 28
	aO = kx + ky
	*(*int32)(unsafe.Add(a, uint32(aO)+24)) = 42
	*(*int64)(unsafe.Add(a, uint32(aO)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(aO)+12)) = 4294967295
	x1 = *(*int32)(unsafe.Add(a, _consts[148]))
	kz = 0
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = kz
	*(*int32)(unsafe.Add(a, uint32(aO)+20)) = x1
	x2 = 25637744
	x3 = *(*int32)(unsafe.Add(a, _consts[170]))
	x4 = 25637748
	kA = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, _consts[170])) = kA
	kB = kA + 1
	*(*int32)(unsafe.Add(a, _consts[171])) = kB
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = kz
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 0
	x5 = 25637752
	x6 = *(*int32)(unsafe.Add(a, _consts[172]))
	kC = Fn9491(m, x6, kB*20)
	a = m.M
	x7 = m.ExcPending
	if x7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[172])) = kC
	x8 = *(*int32)(unsafe.Add(a, _consts[171]))
	kD = 20
	el = kC + x8*kD
	kE = 0
	*(*uint8)(unsafe.Add(a, uint32(el-4))) = uint8(kE)
	kF = 8
	*(*int32)(unsafe.Add(a, uint32(el-kF))) = x3
	*(*int32)(unsafe.Add(a, uint32(el-kD))) = -1
	*(*uint8)(unsafe.Add(a, uint32(y)+8)) = uint8(kE)
	x9 = Fn11755(m, 25637616, y+kF)
	a = m.M
	ya = m.ExcPending
	if ya != 0 {
		goto a
	}
	yb = *(*int32)(unsafe.Add(a, _consts[151]))
	yc = *(*int32)(unsafe.Add(a, uint32(yb)+64))
	Fn9888(m, xX)
	a = m.M
	yd = m.ExcPending
	if yd != 0 {
		goto a
	}
	kG = *(*int32)(unsafe.Add(a, _consts[151]))
	ye = *(*int32)(unsafe.Add(a, uint32(kG)+68))
	kH = ye + ky
	yf = int32(*(*uint8)(unsafe.Add(a, uint32(kH)+24)))
	if yf == 42 {
		goto eA
	}
	kI = 8
eB:
	kJ = *(*int32)(unsafe.Add(a, uint32(kG)+64))
	*(*int32)(unsafe.Add(a, uint32(kH+kI))) = kJ
	yg = *(*int32)(unsafe.Add(a, _consts[168]))
	if uint32(yg) < uint32(y) {
		goto eC
	}
	Fn9882(m)
	a = m.M
	yA = m.ExcPending
	if yA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eD:
	xH = m.G0
	ak = xH - 32
	m.G0 = ak
	xI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	kr = *(*int32)(unsafe.Add(a, uint32(xI)+8))
	ks = *(*int32)(unsafe.Add(a, _consts[174]))
	if ks == 0 {
		goto eE
	}
	ei = ks
eF:
	xM = *(*int32)(unsafe.Add(a, _consts[170]))
	xN = *(*int32)(unsafe.Add(a, _consts[151]))
	xO = *(*int32)(unsafe.Add(a, uint32(xN)+64))
	*(*int32)(unsafe.Add(a, uint32(ak)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = 0
	ku = Fn11291(m, ei, kr, ak+16)
	a = m.M
	xP = m.ExcPending
	if xP != 0 {
		goto a
	}
	if ku != 0 {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = kr
	Fn11874(m, 64, 8922158, ak)
	a = m.M
	xT = m.ExcPending
	if xT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eH:
	xs = m.G0
	au = xs - 32
	m.G0 = au
	xt = *(*int32)(unsafe.Add(a, _consts[168]))
	if uint32(au) <= uint32(xt) {
		goto eI
	}
	xv = *(*int32)(unsafe.Add(a, _consts[169]))
	ko = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn9910(m, au+8, ko)
	a = m.M
	xw = m.ExcPending
	if xw != 0 {
		goto a
	}
	Fn9911(m, xv, au+8, ko)
	a = m.M
	xx = m.ExcPending
	if xx != 0 {
		goto a
	}
	xy = *(*int32)(unsafe.Add(a, _consts[151]))
	xz = *(*int32)(unsafe.Add(a, uint32(xy)+64))
	xA = *(*int32)(unsafe.Add(a, _consts[173]))
	xB = Fn9892(m, xA+1, 0)
	a = m.M
	xC = m.ExcPending
	if xC != 0 {
		goto a
	}
	kp = 0
	kq = Fn9866(m, kp, 253, kp, au+8)
	a = m.M
	xD = m.ExcPending
	if xD != 0 {
		goto a
	}
	xE = *(*int32)(unsafe.Add(a, _consts[151]))
	xF = *(*int32)(unsafe.Add(a, uint32(xE)+64))
	*(*int32)(unsafe.Add(a, uint32(kq)+4)) = xF + (xz ^ -1)
	xG = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, uint32(kq)+16)) = xG
	m.G0 = au + 32
	goto b
eJ:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bR == 0 {
		goto eK
	}
	w2 = int32(*(*uint16)(unsafe.Add(a, uint32(bR))))
	if w2 != 64 {
		goto cF
	}
	w3 = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+16)))
	if w3 != 4 {
		goto an
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	if j1 <= 0 {
		goto an
	}
	t = j1
eL:
	w4 = *(*int32)(unsafe.Add(a, _consts[170]))
	if w4 == -1 {
		goto cA
	}
	w5 = Fn9892(m, t, 0)
	a = m.M
	w6 = m.ExcPending
	if w6 != 0 {
		goto a
	}
	j2 = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if w5 == 0 {
		goto cv
	}
	if j2&65535 != 286 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, _consts[172]))
	ee = *(*int32)(unsafe.Add(a, _consts[170]))
	if 2 <= uint32(t) {
		goto eM
	}
	ki = G + ee*20
	xh = int32(*(*uint8)(unsafe.Add(a, uint32(ki)+16)))
	if xh == 0 {
		goto j
	}
	xi = *(*int32)(unsafe.Add(a, uint32(ki)+12))
	if xi == -1 {
		goto eN
	}
	kj = 2
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = kj
	Fn11872(m, kj, 9139550, g+48)
	a = m.M
	xk = m.ExcPending
	if xk != 0 {
		goto a
	}
j:
	aM = *(*int32)(unsafe.Add(a, _consts[151]))
	eg = *(*int32)(unsafe.Add(a, uint32(aM)+64))
	*(*int32)(unsafe.Add(a, uint32(aM)+64)) = eg + 1
	xm = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	eh = *(*int32)(unsafe.Add(a, _consts[152]))
	if uint32(eg) < uint32(eh) {
		goto eO
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = eh << 2
	xo = *(*int32)(unsafe.Add(a, uint32(aM)+68))
	kk = Fn9491(m, xo, eh*112)
	a = m.M
	xp = m.ExcPending
	if xp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+68)) = kk
	kl = kk
eP:
	X = kl + eg*28
	km = 0
	*(*uint16)(unsafe.Add(a, uint32(X)+25)) = uint16(km)
	*(*int64)(unsafe.Add(a, uint32(X)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(X)+12)) = 4294967295
	*(*uint8)(unsafe.Add(a, uint32(X)+27)) = uint8(km)
	if xm&65535 == 285 {
		goto eQ
	}
	kn = -1
eR:
	*(*uint8)(unsafe.Add(a, uint32(X)+24)) = uint8(kn)
	xq = *(*int32)(unsafe.Add(a, _consts[148]))
	xr = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = xr
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = xq
	goto b
eS:
	wU = m.G0
	at = wU - 32
	m.G0 = at
	wV = *(*int32)(unsafe.Add(a, _consts[168]))
	if uint32(at) <= uint32(wV) {
		goto eT
	}
	wX = *(*int32)(unsafe.Add(a, _consts[169]))
	jZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn9910(m, at+8, jZ)
	a = m.M
	wY = m.ExcPending
	if wY != 0 {
		goto a
	}
	Fn9911(m, wX, at+8, jZ)
	a = m.M
	wZ = m.ExcPending
	if wZ != 0 {
		goto a
	}
	j0 = 0
	w0 = Fn9866(m, j0, 136, at+8, j0)
	a = m.M
	w1 = m.ExcPending
	if w1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w0)+16)) = 0
	m.G0 = at + 32
	goto b
eU:
	v4 = m.G0
	n = v4 - 32
	m.G0 = n
	v5 = *(*int32)(unsafe.Add(a, _consts[151]))
	jj = *(*int32)(unsafe.Add(a, uint32(v5)+4))
	bL = jj & 16781312
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if F == 0 {
		goto eV
	}
	if bL != 4096 {
		goto T
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	switch bM - 512 {
	case 0, 1, 2, 3, 4, 38:
		goto aK
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		goto T
	default:
	}
	if uint32(bM-768) < 3 {
		goto aK
	}
	if bM != 256 {
		goto T
	}
aK:
	jl = bM
	jm = F
eW:
	jn = jl & 65535
	switch jn - 512 {
	case 0, 1, 3:
		goto aL
	case 2:
		goto aM
	default:
	}
	switch jn - 768 {
	case 0, 2:
		goto aL
	case 1:
		goto aM
	default:
	}
	v8 = *(*int32)(unsafe.Add(a, _consts[168]))
	if uint32(n) <= uint32(v8) {
		goto aN
	}
	v9 = *(*int32)(unsafe.Add(a, _consts[169]))
	jp = 1
	wa = Fn9919(m, n+8, F, jp, jp)
	a = m.M
	wb = m.ExcPending
	if wb != 0 {
		goto a
	}
	jq = v9
eX:
	Fn9911(m, jq, n+8, F)
	a = m.M
	wf = m.ExcPending
	if wf != 0 {
		goto a
	}
	wg = *(*int32)(unsafe.Add(a, _consts[165]))
	if wg == 0 {
		goto p
	}
	wh = *(*int32)(unsafe.Add(a, _consts[151]))
	d2 = *(*int32)(unsafe.Add(a, uint32(wh)+8))
	jr = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	if jr == 11 {
		goto eY
	}
	jz = d2
	jA = jr
eZ:
	if jA != 10 {
		goto p
	}
	jB = jz + 16
	jC = 8487998
	if jB == jC {
		goto e0
	}
	d7 = jB
	d8 = jC
	jD = 10
e1:
	wm = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(wm)+uint32(_consts[175]))))
	wn = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(wn)+uint32(_consts[175]))))
	if jE == jF {
		goto e2
	}
	ea = jE - jF
aO:
	if ea != 0 {
		goto p
	}
	Fn11872(m, 8192, 8911372, 0)
	a = m.M
	wo = m.ExcPending
	if wo != 0 {
		goto a
	}
p:
	wr = int32(*(*uint8)(unsafe.Add(a, _consts[176])))
	if wr == 1 {
		goto e3
	}
e4:
	wt = *(*int32)(unsafe.Add(a, _consts[151]))
	wu = int32(*(*uint8)(unsafe.Add(a, uint32(wt)+5)))
	if wu&128 == 0 {
		goto h
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if jH != 8 {
		goto e5
	}
e6:
	wv = *(*int32)(unsafe.Add(a, _consts[173]))
	ww = 25637616
	jI = *(*int32)(unsafe.Add(a, _consts[173]))
	if jI <= 0 {
		goto e7
	}
	wx = *(*int32)(unsafe.Add(a, _consts[177]))
	wy = *(*int32)(unsafe.Add(a, _consts[178]))
	bN = wx + wy*(jI-1)
e8:
	if bN == 0 {
		goto h
	}
	jJ = *(*int32)(unsafe.Add(a, _consts[177]))
	if uint32(bN) < uint32(jJ) {
		goto h
	}
	eb = bN
	bO = wv + 1
e9:
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	switch jK - 159 {
	case 0:
		jL = bO
		goto fa
	case 1, 2:
		goto fb
	case 3:
		goto fc
	default:
	}
	if jK == 62 {
		goto h
	}
fb:
	if bO < 2 {
		goto h
	}
	jL = bO - 1
fa:
	jM = eb - 12
	if uint32(jJ) <= uint32(jM) {
		eb = jM
		bO = jL
		goto e9
	}
h:
	bP = *(*int32)(unsafe.Add(a, _consts[151]))
	if jj&16777216 != 0 {
		ec = bP
		goto aP
	}
	wD = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+5)))
	if wD&32 == 0 {
		ec = bP
		goto aP
	}
	if F != 0 {
		goto fd
	}
	jP = 0
fe:
	wE = *(*int32)(unsafe.Add(a, uint32(bP)+28))
	Fn9867(m, jP, wE-20)
	a = m.M
	wF = m.ExcPending
	if wF != 0 {
		goto a
	}
	wG = *(*int32)(unsafe.Add(a, _consts[151]))
	ec = wG
aP:
	wH = *(*int32)(unsafe.Add(a, uint32(ec)+64))
	wI = *(*int32)(unsafe.Add(a, _consts[173]))
	wJ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if wJ&6 != 0 {
		goto ff
	}
	jQ = 0
fg:
	wK = Fn9892(m, wI+1, jQ)
	a = m.M
	wL = m.ExcPending
	if wL != 0 {
		goto a
	}
	if bL != 4096 {
		goto fh
	}
	ed = *(*int32)(unsafe.Add(a, _consts[151]))
	wO = *(*int32)(unsafe.Add(a, uint32(ed)+64))
	if wH == wO {
		goto aQ
	}
	wP = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+5)))
	if wP&32 == 0 {
		goto aQ
	}
	if F != 0 {
		goto fi
	}
	jS = 0
fj:
	wQ = *(*int32)(unsafe.Add(a, uint32(ed)+28))
	Fn9867(m, jS, wQ-20)
	a = m.M
	wR = m.ExcPending
	if wR != 0 {
		goto a
	}
aQ:
	jT = 0
	jU = Fn9866(m, jT, 111, n+8, jT)
	a = m.M
	wS = m.ExcPending
	if wS != 0 {
		goto a
	}
	if F == 0 {
		goto C
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	switch bQ - 512 {
	case 0, 1, 2, 3:
		goto fk
	case 4, 38:
		goto aR
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		goto D
	default:
	}
	if uint32(bQ-768) < 3 {
		goto aR
	}
	if bQ != 256 {
		goto D
	}
fk:
	jV = bQ
	jW = F
fl:
	jX = jV & 65535
	switch jX - 512 {
	case 0, 1, 3:
		goto aS
	case 2:
		goto D
	default:
	}
	switch jX - 768 {
	case 0, 2:
		goto aS
	case 1:
		goto D
	default:
	}
C:
	m.G0 = n + 32
	goto b
fm:
	vj = m.G0
	E = vj - 32
	m.G0 = E
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn9913(m, K)
	a = m.M
	vk = m.ExcPending
	if vk != 0 {
		goto a
	}
	vl = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	switch vl - 512 {
	case 0:
		goto fn
	case 1, 2:
		goto fo
	case 3:
		goto fp
	default:
	}
	dS = *(*int32)(unsafe.Add(a, uint32(K)+8))
	vB = int32(*(*uint16)(unsafe.Add(a, uint32(dS))))
	if vB != 64 {
		goto U
	}
	vC = int32(*(*uint8)(unsafe.Add(a, uint32(dS)+16)))
	if vC != 6 {
		goto U
	}
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+8))
	vD = *(*int32)(unsafe.Add(a, _consts[4]))
	dU = *(*int32)(unsafe.Add(a, uint32(vD)+88))
	if dT == dU {
		goto aT
	}
	dV = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	vE = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	if dV != vE {
		goto U
	}
	jb = 16
	dW = 0
	if dV == dW {
		d0 = dW
		goto aU
	}
	dX = dT + jb
	dY = dU + jb
	jc = dV
fq:
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	je = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	if jd == je {
		goto fr
	}
	d0 = jd - je
aU:
	if d0 == 0 {
		goto aT
	}
U:
	vF = Fn9912(m, E+8, K, 5)
	a = m.M
	vG = m.ExcPending
	if vG != 0 {
		goto a
	}
	if vF == 0 {
		goto fs
	}
	jh = 0
	vJ = Fn9914(m, jh, K, 5, jh)
	a = m.M
	vK = m.ExcPending
	if vK != 0 {
		goto a
	}
	vL = 74
	*(*uint8)(unsafe.Add(a, uint32(vJ)+24)) = uint8(vL)
q:
	m.G0 = E + 32
	goto b
cc:
	uB = m.G0
	V = uB - 32
	m.G0 = V
	uC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(uC)+8))
	uD = *(*int32)(unsafe.Add(a, _consts[4]))
	dx = *(*int32)(unsafe.Add(a, uint32(uD)+88))
	if s == dx {
		goto aV
	}
	dy = *(*int32)(unsafe.Add(a, uint32(s)+12))
	uE = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	if dy == uE {
		goto ft
	}
fu:
	iR = *(*int32)(unsafe.Add(a, _consts[151]))
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+76))
	if iS == 0 {
		goto fv
	}
	dF = iS
fw:
	iU = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if iU == 0 {
		goto fx
	}
	dG = iU
fy:
	dH = *(*int32)(unsafe.Add(a, uint32(dF)+16))
	uK = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	iV = *(*int32)(unsafe.Add(a, uint32(dH+(uK|dG)<<2)))
	if iV == -1 {
		goto fz
	}
	dI = iV + dH
	iW = *(*int32)(unsafe.Add(a, uint32(dI)+20))
	if iW == s {
		dK = dI
		goto aW
	}
	bI = dI
	bJ = iW
fA:
	uL = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	if uL != dG {
		goto V
	}
	if bJ == 0 {
		goto V
	}
	iX = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	uM = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if iX != uM {
		goto V
	}
	uN = Fn28009(m, bJ+16, s+16, iX)
	a = m.M
	if uN == 0 {
		dK = bI
		goto aW
	}
V:
	iY = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	if iY == -1 {
		goto fB
	}
	dJ = iY + dH
	iZ = *(*int32)(unsafe.Add(a, uint32(dJ)+20))
	if iZ != s {
		bI = dJ
		bJ = iZ
		goto fA
	}
	dK = dJ
aW:
	dL = dK
aX:
	if dL != 0 {
		goto fC
	}
	Fn9872(m, l0+12)
	a = m.M
	uO = m.ExcPending
	if uO != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aL != 0 {
		goto fD
	}
	bK = 25638056
fE:
	uQ = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+9)))
	if uQ != 0 {
		goto fF
	}
fG:
	Fn9905(m, s, bK, 1)
	a = m.M
	uS = m.ExcPending
	if uS != 0 {
		goto a
	}
fH:
	m.G0 = V + 32
	goto b
fI:
	t4 = m.G0
	o = t4 - 48
	m.G0 = o
	t5 = *(*int32)(unsafe.Add(a, _consts[168]))
	if uint32(t5) < uint32(o) {
		goto fJ
	}
	Fn9882(m)
	a = m.M
	uz = m.ExcPending
	if uz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fK:
	t0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t0 == 0 {
		goto b
	}
	dm = l0 + 12
	iC = 0
fL:
	t1 = *(*int32)(unsafe.Add(a, uint32(dm)))
	Fn9888(m, t1)
	a = m.M
	t2 = m.ExcPending
	if t2 != 0 {
		goto a
	}
	iD = iC + 1
	t3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(iD) < uint32(t3) {
		dm = dm + 4
		iC = iD
		goto fL
	}
	goto b
b9:
	switch aj - 262 {
	case 0:
		goto cL
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 18:
		goto l
	case 14:
		goto fI
	case 15:
		goto fm
	case 16:
		goto eU
	case 17:
		goto eD
	case 19:
		goto cN
	case 20:
		goto eS
	case 21:
		goto cM
	case 22:
		goto eH
	case 23, 24:
		goto eJ
	default:
	}
	switch aj - 132 {
	case 0:
		goto fK
	case 1:
		goto d6
	case 2, 3, 4, 5, 6, 8, 9, 10:
		goto l
	case 7:
		goto c3
	case 11:
		goto dr
	default:
	}
	switch aj - 68 {
	case 0, 2:
		goto dN
	default:
		goto l
	case 3:
		goto du
	}
fM:
	goto b
aY:
	Fn11874(m, 64, 8841112, 0)
	a = m.M
	uA = m.ExcPending
	if uA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fJ:
	t6 = *(*int32)(unsafe.Add(a, _consts[169]))
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	iE = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	Fn9910(m, o+24, iE)
	a = m.M
	t7 = m.ExcPending
	if t7 != 0 {
		goto a
	}
	Fn9911(m, t6, o+24, iE)
	a = m.M
	t8 = m.ExcPending
	if t8 != 0 {
		goto a
	}
	t9 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+24)))
	if t9 != 1 {
		goto aZ
	}
	ua = int32(*(*uint8)(unsafe.Add(a, uint32(o)+40)))
	if ua == 6 {
		goto aZ
	}
	Fn11647(m, o+32)
	a = m.M
	ub = m.ExcPending
	if ub != 0 {
		goto a
	}
aZ:
	uc = int32(*(*uint16)(unsafe.Add(a, uint32(bH))))
	if uc != 256 {
		goto E
	}
	dn = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	ud = int32(*(*uint16)(unsafe.Add(a, uint32(dn))))
	if ud != 64 {
		goto E
	}
	ue = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+16)))
	if ue != 6 {
		goto E
	}
	do = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	uf = *(*int32)(unsafe.Add(a, _consts[4]))
	dp = *(*int32)(unsafe.Add(a, uint32(uf)+88))
	if do == dp {
		goto aY
	}
	dq = *(*int32)(unsafe.Add(a, uint32(do)+12))
	ug = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	if dq != ug {
		goto E
	}
	iF = 16
	dr = 0
	if dq == dr {
		dv = dr
		goto a0
	}
	ds = do + iF
	dt = dp + iF
	iG = dq
fN:
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	if iH == iI {
		goto fO
	}
	dv = iH - iI
a0:
	if dv == 0 {
		goto aY
	}
E:
	uh = Fn9912(m, o, bH, 0)
	a = m.M
	ui = m.ExcPending
	if ui != 0 {
		goto a
	}
	if uh == 0 {
		goto fP
	}
	ul = Fn9866(m, o, 83, o+24, 0)
	a = m.M
	um = m.ExcPending
	if um != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ul)+16)) = 8
	un = int32(*(*uint8)(unsafe.Add(a, uint32(o)+24)))
	if un != 1 {
		goto a1
	}
	dw = *(*int32)(unsafe.Add(a, uint32(o)+32))
	uo = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+4)))
	if uo&64 != 0 {
		goto a1
	}
	up = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = up + 1
a1:
	uq = Fn9667(m, o+24)
	a = m.M
	ur = m.ExcPending
	if ur != 0 {
		goto a
	}
	us = Fn9672(m, 256, uq)
	a = m.M
	ut = m.ExcPending
	if ut != 0 {
		goto a
	}
	uu = Fn9667(m, o)
	a = m.M
	uv = m.ExcPending
	if uv != 0 {
		goto a
	}
	uw = Fn9673(m, 519, us, uu)
	a = m.M
	ux = m.ExcPending
	if ux != 0 {
		goto a
	}
	Fn9888(m, uw)
	a = m.M
	uy = m.ExcPending
	if uy != 0 {
		goto a
	}
fQ:
	m.G0 = o + 48
	goto fM
fO:
	du = 1
	iJ = iG - du
	if iJ != 0 {
		ds = ds + du
		dt = dt + du
		iG = iJ
		goto fN
	}
	dv = dr
	goto a0
fP:
	uj = Fn9866(m, 0, 168, o, o+24)
	a = m.M
	uk = m.ExcPending
	if uk != 0 {
		goto a
	}
	iK = *(*int32)(unsafe.Add(a, _consts[151]))
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+56))
	*(*int32)(unsafe.Add(a, uint32(uj)+16)) = iL
	*(*int32)(unsafe.Add(a, uint32(iK)+56)) = iL + 4
	goto fQ
fR:
	Fn9882(m)
	a = m.M
	vi = m.ExcPending
	if vi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fC:
	*(*int32)(unsafe.Add(a, uint32(V))) = s
	Fn11874(m, 64, 9053143, V)
	a = m.M
	vh = m.ExcPending
	if vh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	Fn11874(m, 64, 8841195, 0)
	a = m.M
	vg = m.ExcPending
	if vg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ft:
	iM = 16
	dz = 0
	if dy == dz {
		dD = dz
		goto a2
	}
	dA = s + iM
	dB = dx + iM
	iN = dy
fS:
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	if iO == iP {
		goto fT
	}
	dD = iO - iP
a2:
	if dD == 0 {
		goto aV
	}
	goto fu
fT:
	dC = 1
	iQ = iN - dC
	if iQ != 0 {
		dA = dA + dC
		dB = dB + dC
		iN = iQ
		goto fS
	}
	dD = dz
	goto a2
fv:
	dE = *(*int32)(unsafe.Add(a, uint32(iR)+12))
	if dE != 0 {
		goto fU
	}
fV:
	iT = Fn11261(m)
	a = m.M
	uG = m.ExcPending
	if uG != 0 {
		goto a
	}
	uH = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, uint32(uH)+76)) = iT
	dF = iT
	goto fw
fU:
	uF = *(*int32)(unsafe.Add(a, uint32(dE)+16))
	*(*int32)(unsafe.Add(a, uint32(dE)+16)) = uF | 16384
	goto fV
fx:
	uI = Fn11774(m, s)
	a = m.M
	uJ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dG = uJ
	goto fy
fz:
	dL = 0
	goto aX
fB:
	dL = 0
	goto aX
fW:
	uT = *(*int32)(unsafe.Add(a, _consts[151]))
	uU = *(*int32)(unsafe.Add(a, uint32(uT)+76))
	uV = Fn11293(m, uU, s, 25638056)
	a = m.M
	uW = m.ExcPending
	if uW != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, _consts[151]))
	uX = *(*int32)(unsafe.Add(a, uint32(ar)+76))
	uY = *(*int32)(unsafe.Add(a, uint32(uX)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(ar)+64))
	*(*int32)(unsafe.Add(a, uint32(ar)+64)) = dM + 1
	i1 = uV - uY
	dN = *(*int32)(unsafe.Add(a, _consts[152]))
	if uint32(dM) < uint32(dN) {
		goto fX
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = dN << 2
	u0 = *(*int32)(unsafe.Add(a, uint32(ar)+68))
	i2 = Fn9491(m, u0, dN*112)
	a = m.M
	u1 = m.ExcPending
	if u1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+68)) = i2
	i3 = i2
fY:
	i4 = dM * 28
	as = i3 + i4
	*(*int64)(unsafe.Add(a, uint32(as)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(as)+12)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(as)+24)) = 2251
	u2 = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = u2
	u3 = Fn9901(m, s)
	a = m.M
	u4 = m.ExcPending
	if u4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = u3
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = i1
	u5 = *(*int32)(unsafe.Add(a, _consts[168]))
	if uint32(V) <= uint32(u5) {
		goto fR
	}
	u6 = *(*int32)(unsafe.Add(a, _consts[169]))
	Fn9910(m, V+8, aL)
	a = m.M
	u7 = m.ExcPending
	if u7 != 0 {
		goto a
	}
	Fn9911(m, u6, V+8, aL)
	a = m.M
	u8 = m.ExcPending
	if u8 != 0 {
		goto a
	}
	i5 = 0
	dO = Fn9866(m, i5, 183, i5, V+8)
	a = m.M
	u9 = m.ExcPending
	if u9 != 0 {
		goto a
	}
	va = 8
	*(*uint8)(unsafe.Add(a, uint32(dO)+25)) = uint8(va)
	vb = Fn9901(m, s)
	a = m.M
	vc = m.ExcPending
	if vc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dO)+4)) = vb
	*(*int32)(unsafe.Add(a, uint32(dO)+16)) = i1 | 1
	i6 = *(*int32)(unsafe.Add(a, _consts[151]))
	vd = *(*int32)(unsafe.Add(a, uint32(i6)+68))
	i7 = vd + i4
	ve = int32(*(*uint8)(unsafe.Add(a, uint32(i7)+24)))
	if ve == 42 {
		goto fZ
	}
	i8 = 8
f0:
	vf = *(*int32)(unsafe.Add(a, uint32(i6)+64))
	*(*int32)(unsafe.Add(a, uint32(i7+i8))) = vf
	goto fH
fD:
	uP = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	if uP != 64 {
		goto fW
	}
	bK = aL + 8
	goto fE
fF:
	i0 = *(*int32)(unsafe.Add(a, uint32(bK)))
	uR = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = uR + 1
	goto fG
fX:
	uZ = *(*int32)(unsafe.Add(a, uint32(ar)+68))
	i3 = uZ
	goto fY
fZ:
	i8 = 4
	goto f0
aT:
	Fn11874(m, 64, 8534807, 0)
	a = m.M
	v3 = m.ExcPending
	if v3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f1:
	Fn9882(m)
	a = m.M
	v2 = m.ExcPending
	if v2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f2:
	Fn11874(m, 64, 8752279, 0)
	a = m.M
	v1 = m.ExcPending
	if v1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fp:
	d1 = 0
	vY = Fn9918(m, d1, K, 5, d1, d1)
	a = m.M
	vZ = m.ExcPending
	if vZ != 0 {
		goto a
	}
	v0 = 179
	*(*uint8)(unsafe.Add(a, uint32(vY)+24)) = uint8(v0)
	goto q
fo:
	vS = *(*int32)(unsafe.Add(a, _consts[179]))
	vT = Fn9917(m, 0, K, 5)
	a = m.M
	vU = m.ExcPending
	if vU != 0 {
		goto a
	}
	vV = Fn9916(m, vS)
	a = m.M
	vW = m.ExcPending
	if vW != 0 {
		goto a
	}
	vX = 76
	*(*uint8)(unsafe.Add(a, uint32(vV)+24)) = uint8(vX)
	goto q
r:
	vM = *(*int32)(unsafe.Add(a, _consts[179]))
	ji = 0
	vN = Fn9915(m, ji, K, 5, ji)
	a = m.M
	vO = m.ExcPending
	if vO != 0 {
		goto a
	}
	vP = Fn9916(m, vM)
	a = m.M
	vQ = m.ExcPending
	if vQ != 0 {
		goto a
	}
	vR = 75
	*(*uint8)(unsafe.Add(a, uint32(vP)+24)) = uint8(vR)
	goto q
fn:
	i9 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	vm = int32(*(*uint16)(unsafe.Add(a, uint32(i9))))
	if vm != 256 {
		goto r
	}
	dP = *(*int32)(unsafe.Add(a, uint32(i9)+8))
	vn = int32(*(*uint16)(unsafe.Add(a, uint32(dP))))
	if vn != 64 {
		goto r
	}
	vo = int32(*(*uint8)(unsafe.Add(a, uint32(dP)+16)))
	if vo != 6 {
		goto r
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+8))
	vp = *(*int32)(unsafe.Add(a, uint32(dQ)+12))
	if vp != 7 {
		goto r
	}
	vq = *(*int32)(unsafe.Add(a, uint32(dQ)+16))
	vr = *(*int32)(unsafe.Add(a, uint32(dQ+19)))
	if vq^1112493127|(vr^1397506370) != 0 {
		goto r
	}
	dR = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if dR == 0 {
		goto f2
	}
	vs = *(*int32)(unsafe.Add(a, _consts[168]))
	if uint32(E) <= uint32(vs) {
		goto f1
	}
	vt = *(*int32)(unsafe.Add(a, _consts[169]))
	Fn9910(m, E+8, dR)
	a = m.M
	vu = m.ExcPending
	if vu != 0 {
		goto a
	}
	Fn9911(m, vt, E+8, dR)
	a = m.M
	vv = m.ExcPending
	if vv != 0 {
		goto a
	}
	vw = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if vw != 1 {
		goto a3
	}
	vx = int32(*(*uint8)(unsafe.Add(a, uint32(E)+24)))
	if vx == 6 {
		goto a3
	}
	Fn11647(m, E+16)
	a = m.M
	vy = m.ExcPending
	if vy != 0 {
		goto a
	}
a3:
	ja = 0
	vz = Fn9866(m, ja, 74, E+8, ja)
	a = m.M
	vA = m.ExcPending
	if vA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(vz)+16)) = 2
	goto q
fr:
	dZ = 1
	jf = jc - dZ
	if jf != 0 {
		dX = dX + dZ
		dY = dY + dZ
		jc = jf
		goto fq
	}
	d0 = dW
	goto aU
fs:
	jg = 0
	vH = Fn9866(m, jg, 153, E+8, jg)
	a = m.M
	vI = m.ExcPending
	if vI != 0 {
		goto a
	}
	goto q
eV:
	jk = 1
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = jk
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(jk)
	goto p
f3:
	Fn11872(m, 8192, 8911321, 0)
	a = m.M
	wq = m.ExcPending
	if wq != 0 {
		goto a
	}
	goto p
aN:
	Fn9882(m)
	a = m.M
	wp = m.ExcPending
	if wp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	wc = *(*int32)(unsafe.Add(a, _consts[168]))
	if uint32(n) <= uint32(wc) {
		goto aN
	}
	wd = *(*int32)(unsafe.Add(a, _consts[169]))
	Fn9910(m, n+8, F)
	a = m.M
	we = m.ExcPending
	if we != 0 {
		goto a
	}
	jq = wd
	goto eX
f4:
	Fn11874(m, 64, 8676652, 0)
	a = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	goto f4
aL:
	jo = *(*int32)(unsafe.Add(a, uint32(jm)+8))
	v6 = int32(*(*uint16)(unsafe.Add(a, uint32(jo))))
	jl = v6
	jm = jo
	goto eW
eY:
	js = d2 + 16
	jt = 8487986
	if js == jt {
		goto f5
	}
	d3 = js
	d4 = jt
	ju = 11
f6:
	wi = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(wi)+uint32(_consts[175]))))
	wj = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(wj)+uint32(_consts[175]))))
	if jv == jw {
		goto f7
	}
	d6 = jv - jw
a4:
	if d6 == 0 {
		goto f3
	}
	wk = *(*int32)(unsafe.Add(a, _consts[151]))
	jy = *(*int32)(unsafe.Add(a, uint32(wk)+8))
	wl = *(*int32)(unsafe.Add(a, uint32(jy)+12))
	jz = jy
	jA = wl
	goto eZ
f5:
	d6 = 0
	goto a4
f8:
	d6 = 0
	goto a4
f7:
	d5 = 1
	jx = ju - d5
	if jx != 0 {
		d3 = d3 + d5
		d4 = d4 + d5
		ju = jx
		goto f6
	}
	goto f8
e0:
	ea = 0
	goto aO
f9:
	ea = 0
	goto aO
e2:
	d9 = 1
	jG = jD - d9
	if jG != 0 {
		d7 = d7 + d9
		d8 = d8 + d9
		jD = jG
		goto e1
	}
	goto f9
e3:
	Fn11872(m, 8192, 8911924, 0)
	a = m.M
	ws = m.ExcPending
	if ws != 0 {
		goto a
	}
	goto e4
e5:
	if base.B2i32(bL == 4096)&base.B2i32(jH == 4) == 0 {
		goto h
	}
	goto e6
e7:
	bN = 0
	goto e8
fc:
	if bL == 4096 {
		goto ga
	}
	jO = n + 8
	wB = Fn9906(m, jO, 31, jO, 0)
	a = m.M
	wC = m.ExcPending
	if wC != 0 {
		goto a
	}
	goto h
ga:
	jN = n + 8
	wz = Fn9866(m, jN, 140, jN, 0)
	a = m.M
	wA = m.ExcPending
	if wA != 0 {
		goto a
	}
	goto h
fd:
	jP = n + 8
	goto fe
ff:
	jQ = n + 8
	goto fg
fh:
	jR = 0
	wM = Fn9866(m, jR, 62, n+8, jR)
	a = m.M
	wN = m.ExcPending
	if wN != 0 {
		goto a
	}
	goto C
fi:
	jS = n + 8
	goto fj
aR:
	*(*int32)(unsafe.Add(a, uint32(jU)+16)) = 1
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(jU)+16)) = 2
	goto C
aS:
	jY = *(*int32)(unsafe.Add(a, uint32(jW)+8))
	wT = int32(*(*uint16)(unsafe.Add(a, uint32(jY))))
	jV = wT
	jW = jY
	goto fl
eT:
	Fn9882(m)
	a = m.M
	wW = m.ExcPending
	if wW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eK:
	t = 1
	goto eL
gb:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = t + 1
	Fn11872(m, 2, 9139639, g+32)
	a = m.M
	xl = m.ExcPending
	if xl != 0 {
		goto a
	}
	goto j
eM:
	j3 = (t - 1) & 7
	if j3 == 0 {
		goto gc
	}
	j4 = t
	j5 = ee
	j6 = j3
gd:
	j7 = 1
	j8 = j4 - j7
	j9 = *(*int32)(unsafe.Add(a, uint32(G+j5*20)+12))
	ka = j6 - j7
	if ka != 0 {
		j4 = j8
		j5 = j9
		j6 = ka
		goto gd
	}
	kb = j8
	ef = j9
ge:
	if 7 <= uint32(t-2) {
		goto gf
	}
	kg = ef
gg:
	kh = G + kg*20
	xe = int32(*(*uint8)(unsafe.Add(a, uint32(kh)+16)))
	if xe == 0 {
		goto j
	}
	xf = *(*int32)(unsafe.Add(a, uint32(kh)+12))
	if xf != -1 {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = t
	Fn11872(m, 2, 9284101, g+16)
	a = m.M
	xg = m.ExcPending
	if xg != 0 {
		goto a
	}
	goto j
gc:
	kb = t
	ef = ee
	goto ge
gf:
	kc = kb + 8
	kd = ef
gh:
	W = 20
	w7 = *(*int32)(unsafe.Add(a, uint32(G+kd*W)+12))
	w8 = *(*int32)(unsafe.Add(a, uint32(G+w7*W)+12))
	w9 = *(*int32)(unsafe.Add(a, uint32(G+w8*W)+12))
	xa = *(*int32)(unsafe.Add(a, uint32(G+w9*W)+12))
	xb = *(*int32)(unsafe.Add(a, uint32(G+xa*W)+12))
	xc = *(*int32)(unsafe.Add(a, uint32(G+xb*W)+12))
	xd = *(*int32)(unsafe.Add(a, uint32(G+xc*W)+12))
	ke = *(*int32)(unsafe.Add(a, uint32(G+xd*W)+12))
	kf = kc - 8
	if 9 < kf {
		kc = kf
		kd = ke
		goto gh
	}
	kg = ke
	goto gg
eN:
	Fn11872(m, 2, 9283796, 0)
	a = m.M
	xj = m.ExcPending
	if xj != 0 {
		goto a
	}
	goto j
eO:
	xn = *(*int32)(unsafe.Add(a, uint32(aM)+68))
	kl = xn
	goto eP
eQ:
	kn = -2
	goto eR
eI:
	Fn9882(m)
	a = m.M
	xu = m.ExcPending
	if xu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eE:
	kt = Fn9467(m)
	a = m.M
	xJ = m.ExcPending
	if xJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[174])) = kt
	Fn11260(m, kt, 8, 7410, 0)
	a = m.M
	xK = m.ExcPending
	if xK != 0 {
		goto a
	}
	xL = *(*int32)(unsafe.Add(a, _consts[174]))
	ei = xL
	goto eF
a5:
	*(*int32)(unsafe.Add(a, uint32(ku))) = bS
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = xO
	*(*int32)(unsafe.Add(a, uint32(bS))) = xM
	m.G0 = ak + 32
	goto b
gi:
	xU = Fn9462(m)
	a = m.M
	xV = m.ExcPending
	if xV != 0 {
		goto a
	}
	bS = xU
	goto a5
eG:
	xQ = int32(*(*uint8)(unsafe.Add(a, uint32(ei)+4)))
	if xQ&128 == 0 {
		goto gi
	}
	xR = Fn9441(m, 8)
	a = m.M
	xS = m.ExcPending
	if xS != 0 {
		goto a
	}
	bS = xR
	goto a5
ey:
	xY = *(*int32)(unsafe.Add(a, uint32(aN)+68))
	kx = xY
	goto ez
eA:
	kI = 4
	goto eB
eC:
	yh = *(*int32)(unsafe.Add(a, _consts[169]))
	Fn9910(m, y+8, kv)
	a = m.M
	yi = m.ExcPending
	if yi != 0 {
		goto a
	}
	Fn9911(m, yh, y+8, kv)
	a = m.M
	yj = m.ExcPending
	if yj != 0 {
		goto a
	}
	yk = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if yk != 2 {
		goto s
	}
	kK = *(*int32)(unsafe.Add(a, _consts[151]))
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+64))
	if kL == 0 {
		goto s
	}
	yl = *(*int32)(unsafe.Add(a, uint32(kK)+68))
	em = yl + kL*28
	kM = em - 1
	ym = int32(*(*uint8)(unsafe.Add(a, uint32(kM))))
	if ym != 2 {
		goto s
	}
	yn = *(*int32)(unsafe.Add(a, uint32(em-16)))
	yo = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if yn != yo {
		goto s
	}
	kN = 1
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(em-28)+24)))
	switch kO - 16 {
	case 0, 1, 2, 3, 4, 5, 32, 98, 99, 106, 107, 122, 132, 138:
		en = kN
		goto a6
	case 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 100, 101, 102, 103, 104, 105, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 123, 124, 125, 126, 127, 128, 129, 130, 131, 133, 134, 135, 136, 137:
		goto a7
	default:
	}
	kP = kO - 180
	if 16 < uint32(kP) {
		goto a7
	}
	if int32(1)<<(uint(kP)%32)&82433 != 0 {
		en = kN
		goto a6
	}
a7:
	en = 0
a6:
	if en == 0 {
		goto s
	}
	yp = 34
	*(*uint8)(unsafe.Add(a, uint32(kM))) = uint8(yp)
s:
	kQ = 0
	yq = Fn9866(m, kQ, 44, y+8, kQ)
	a = m.M
	yr = m.ExcPending
	if yr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(yq)+8)) = yc
	ys = *(*int32)(unsafe.Add(a, _consts[172]))
	yt = 25637744
	yu = *(*int32)(unsafe.Add(a, _consts[170]))
	eo = ys + yu*20
	yv = *(*int32)(unsafe.Add(a, _consts[151]))
	yw = *(*int32)(unsafe.Add(a, uint32(yv)+64))
	*(*int32)(unsafe.Add(a, uint32(eo)+8)) = yw
	*(*int32)(unsafe.Add(a, uint32(eo)+4)) = kJ
	yx = *(*int32)(unsafe.Add(a, uint32(eo)+12))
	*(*int32)(unsafe.Add(a, _consts[170])) = yx
	yy = 25637616
	yz = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int32)(unsafe.Add(a, _consts[173])) = yz - 1
	m.G0 = y + 32
	goto b
ex:
	yQ = *(*int32)(unsafe.Add(a, _consts[151]))
	yR = *(*int32)(unsafe.Add(a, uint32(yQ)+64))
	yS = *(*int32)(unsafe.Add(a, _consts[169]))
	Fn9910(m, z+8, kT)
	a = m.M
	yT = m.ExcPending
	if yT != 0 {
		goto a
	}
	Fn9911(m, yS, z+8, kT)
	a = m.M
	yU = m.ExcPending
	if yU != 0 {
		goto a
	}
	yV = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if yV != 2 {
		goto t
	}
	kY = *(*int32)(unsafe.Add(a, _consts[151]))
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+64))
	if kZ == 0 {
		goto t
	}
	yW = *(*int32)(unsafe.Add(a, uint32(kY)+68))
	eq = yW + kZ*28
	k0 = eq - 1
	yX = int32(*(*uint8)(unsafe.Add(a, uint32(k0))))
	if yX != 2 {
		goto t
	}
	yY = *(*int32)(unsafe.Add(a, uint32(eq-16)))
	yZ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if yY != yZ {
		goto t
	}
	k1 = 1
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(eq-28)+24)))
	switch k2 - 16 {
	case 0, 1, 2, 3, 4, 5, 32, 98, 99, 106, 107, 122, 132, 138:
		er = k1
		goto a8
	case 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 100, 101, 102, 103, 104, 105, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 123, 124, 125, 126, 127, 128, 129, 130, 131, 133, 134, 135, 136, 137:
		goto a9
	default:
	}
	k3 = k2 - 180
	if 16 < uint32(k3) {
		goto a9
	}
	if int32(1)<<(uint(k3)%32)&82433 != 0 {
		er = k1
		goto a8
	}
a9:
	er = 0
a8:
	if er == 0 {
		goto t
	}
	y0 = 34
	*(*uint8)(unsafe.Add(a, uint32(k0))) = uint8(y0)
t:
	k4 = 0
	y1 = Fn9866(m, k4, 44, z+8, k4)
	a = m.M
	y2 = m.ExcPending
	if y2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y1)+8)) = yN
	y3 = *(*int32)(unsafe.Add(a, _consts[172]))
	y4 = 25637744
	y5 = *(*int32)(unsafe.Add(a, _consts[170]))
	es = y3 + y5*20
	y6 = *(*int32)(unsafe.Add(a, _consts[151]))
	y7 = *(*int32)(unsafe.Add(a, uint32(y6)+64))
	*(*int32)(unsafe.Add(a, uint32(es)+8)) = y7
	*(*int32)(unsafe.Add(a, uint32(es)+4)) = yR
	y8 = *(*int32)(unsafe.Add(a, uint32(es)+12))
	*(*int32)(unsafe.Add(a, _consts[170])) = y8
	y9 = 25637616
	za = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int32)(unsafe.Add(a, _consts[173])) = za - 1
	m.G0 = z + 32
	goto b
S:
	Fn9882(m)
	a = m.M
	Aq = m.ExcPending
	if Aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ej:
	Fn9895(m, bW)
	a = m.M
	zi = m.ExcPending
	if zi != 0 {
		goto a
	}
	k7 = 1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = k7
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(k7)
	goto ek
el:
	zp = *(*int32)(unsafe.Add(a, uint32(aP)+68))
	la = zp
	goto em
eo:
	Fn9895(m, bX)
	a = m.M
	zL = m.ExcPending
	if zL != 0 {
		goto a
	}
	lj = 1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = lj
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(lj)
	goto ep
eq:
	ln = 4
	goto er
et:
	Fn9895(m, bY)
	a = m.M
	zZ = m.ExcPending
	if zZ != 0 {
		goto a
	}
	lp = 1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = lp
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(lp)
	goto eu
ev:
	aR = *(*int32)(unsafe.Add(a, _consts[151]))
	ez = *(*int32)(unsafe.Add(a, uint32(aR)+64))
	*(*int32)(unsafe.Add(a, uint32(aR)+64)) = ez + 1
	eA = *(*int32)(unsafe.Add(a, _consts[152]))
	if uint32(ez) < uint32(eA) {
		goto gj
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = eA << 2
	z7 = *(*int32)(unsafe.Add(a, uint32(aR)+68))
	lr = Fn9491(m, z7, eA*112)
	a = m.M
	z8 = m.ExcPending
	if z8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+68)) = lr
	ls = lr
gk:
	bZ = ls + ez*28
	*(*int32)(unsafe.Add(a, uint32(bZ)+24)) = 101
	*(*int64)(unsafe.Add(a, uint32(bZ)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(bZ)+12)) = 4294967295
	z9 = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, uint32(bZ)+20)) = z9
	goto ew
gj:
	z6 = *(*int32)(unsafe.Add(a, uint32(aR)+68))
	ls = z6
	goto gk
m:
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(eE))))
	Au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b0 == 0 {
		goto ba
	}
	lG = int32(*(*uint16)(unsafe.Add(a, uint32(b0))))
	if lG != 129 {
		goto gl
	}
	Fn11874(m, 64, 8468576, 0)
	a = m.M
	Aw = m.ExcPending
	if Aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	aS = 0
	goto m
n:
	aS = 1
	goto m
eh:
	if eG != 257 {
		goto gm
	}
	lE = 1
	if b2&lE != 0 {
		aS = lE
		goto m
	}
F:
	if uint32(al-768) < 3 {
		goto n
	}
	if al == 516 {
		goto n
	}
	if al == 550 {
		aS = 1
		goto m
	}
	goto R
gm:
	b3 = b1 & 65535
	if base.B2i32(b3 == 517)&b2 != 0 {
		goto n
	}
	switch b3 - 514 {
	case 0, 1, 2, 36:
		goto bb
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35:
		goto F
	default:
	}
	if uint32(b3-768) < 3 {
		goto bb
	}
	if b3 != 256 {
		goto F
	}
bb:
	lA = b1
	lB = eF
gn:
	lC = lA & 65535
	switch lC - 512 {
	case 0, 1, 3:
		goto gp
	case 2:
		goto F
	default:
	}
	switch lC - 768 {
	case 0, 2:
	case 1:
		goto F
	default:
		goto n
	}
gp:
	lD = *(*int32)(unsafe.Add(a, uint32(lB)+8))
	As = int32(*(*uint16)(unsafe.Add(a, uint32(lD))))
	lA = As
	lB = lD
	goto gn
ba:
	if b4 != 280 {
		goto gq
	}
	lH = *(*int32)(unsafe.Add(a, uint32(eE)+8))
	Ax = int32(*(*uint16)(unsafe.Add(a, uint32(lH))))
	A = lH
	lI = Ax
gr:
	if lI&65535 != 129 {
		goto gs
	}
	b5 = 0
	Ay = m.G0
	m.G0 = Ay - 32
	Az = m.G0
	if Az < b5 {
		goto gt
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if lJ == 0 {
		goto gu
	}
	eH = b5
	eI = A + 12
	eJ = lJ
	lK = b5
gv:
	b6 = *(*int32)(unsafe.Add(a, uint32(eI)))
	if b6 != 0 {
		goto gw
	}
	eK = eH
	eL = eJ
gx:
	lP = lK + 1
	if uint32(lP) < uint32(eL) {
		eH = eK
		eI = eI + 4
		eJ = eL
		lK = lP
		goto gv
	}
	lQ = eK
gy:
	AD = m.G0
	m.G0 = AD + 32
	aT = lQ | base.B2i32(b4&65535 == 280)
gz:
	lR = *(*int32)(unsafe.Add(a, _consts[168]))
	if aT&aS == 1 {
		goto gA
	}
	if uint32(d) <= uint32(lR) {
		goto G
	}
	AH = *(*int32)(unsafe.Add(a, _consts[169]))
	Fn9910(m, d+80, av)
	a = m.M
	AI = m.ExcPending
	if AI != 0 {
		goto a
	}
	lT = AH
gB:
	Fn9911(m, lT, d+80, av)
	a = m.M
	AJ = m.ExcPending
	if AJ != 0 {
		goto a
	}
	if aT != 0 {
		goto gC
	}
	AT = *(*int32)(unsafe.Add(a, _consts[151]))
	AU = *(*int32)(unsafe.Add(a, uint32(AT)+64))
	AV = Fn9866(m, d+56, 77, d+80, 0)
	a = m.M
	AW = m.ExcPending
	if AW != 0 {
		goto a
	}
	lV = 2
	*(*uint8)(unsafe.Add(a, uint32(AV)+27)) = uint8(lV)
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(lV)
	eO = 2
	lW = AU
	lX = 78
gD:
	AX = 25637744
	AY = *(*int32)(unsafe.Add(a, _consts[170]))
	AZ = 25637748
	lY = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, _consts[170])) = lY
	lZ = lY + 1
	*(*int32)(unsafe.Add(a, _consts[171])) = lZ
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = 0
	A0 = 25637752
	A1 = *(*int32)(unsafe.Add(a, _consts[172]))
	l1 = Fn9491(m, A1, lZ*20)
	a = m.M
	A2 = m.ExcPending
	if A2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[172])) = l1
	A3 = *(*int32)(unsafe.Add(a, _consts[171]))
	l2 = 20
	eP = l1 + A3*l2
	l3 = 0
	*(*uint8)(unsafe.Add(a, uint32(eP-4))) = uint8(l3)
	*(*int32)(unsafe.Add(a, uint32(eP-8))) = AY
	if eO&6 == l3 {
		goto gE
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+105)) = uint8(eO)
	A4 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = A4
	A5 = *(*int32)(unsafe.Add(a, _consts[151]))
	A6 = *(*int32)(unsafe.Add(a, uint32(A5)+64))
	l4 = 127
	l5 = A6
gF:
	*(*int32)(unsafe.Add(a, uint32(eP-l2))) = l5
	*(*uint8)(unsafe.Add(a, uint32(d)+104)) = uint8(l4)
	A7 = Fn11755(m, 25637616, d+104)
	a = m.M
	A8 = m.ExcPending
	if A8 != 0 {
		goto a
	}
	A9 = *(*int32)(unsafe.Add(a, _consts[151]))
	b7 = *(*int32)(unsafe.Add(a, uint32(A9)+64))
	l6 = 0
	aU = Fn9866(m, l6, lX, d+56, l6)
	a = m.M
	Ba = m.ExcPending
	if Ba != 0 {
		goto a
	}
	Bb = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if Bb != 256 {
		goto bc
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	Bc = int32(*(*uint16)(unsafe.Add(a, uint32(eQ))))
	if Bc != 64 {
		goto W
	}
	Bd = int32(*(*uint8)(unsafe.Add(a, uint32(eQ)+16)))
	if Bd != 6 {
		goto W
	}
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+8))
	Be = *(*int32)(unsafe.Add(a, _consts[4]))
	eS = *(*int32)(unsafe.Add(a, uint32(Be)+88))
	if eR == eS {
		goto bd
	}
	eT = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	Bf = *(*int32)(unsafe.Add(a, uint32(eS)+12))
	if eT != Bf {
		goto W
	}
	l7 = 16
	eU = 0
	if eT == eU {
		eY = eU
		goto be
	}
	eV = eR + l7
	eW = eS + l7
	l8 = eT
gG:
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(eV))))
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	if l9 == ma {
		goto gH
	}
	eY = l9 - ma
be:
	if eY == 0 {
		goto bd
	}
W:
	Bg = Fn9912(m, d+32, A, 0)
	a = m.M
	Bh = m.ExcPending
	if Bh != 0 {
		goto a
	}
	if Bg != 0 {
		goto bc
	}
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*uint8)(unsafe.Add(a, uint32(aU)+26)) = uint8(mc)
	if mc == 1 {
		goto gI
	}
	Bk = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = Bk
H:
	if b0 != 0 {
		goto gJ
	}
gK:
	Fn9888(m, Au)
	a = m.M
	BS = m.ExcPending
	if BS != 0 {
		goto a
	}
	BT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, _consts[148])) = BT
	aX = *(*int32)(unsafe.Add(a, _consts[151]))
	e7 = *(*int32)(unsafe.Add(a, uint32(aX)+64))
	*(*int32)(unsafe.Add(a, uint32(aX)+64)) = e7 + 1
	e8 = *(*int32)(unsafe.Add(a, _consts[152]))
	if uint32(e7) < uint32(e8) {
		goto gL
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = e8 << 2
	BV = *(*int32)(unsafe.Add(a, uint32(aX)+68))
	mp = Fn9491(m, BV, e8*112)
	a = m.M
	BW = m.ExcPending
	if BW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+68)) = mp
	mq = mp
gM:
	e9 = 28
	aY = mq + e7*e9
	*(*int32)(unsafe.Add(a, uint32(aY)+24)) = 42
	*(*int64)(unsafe.Add(a, uint32(aY)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(aY)+12)) = 4294967295
	BX = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(aY)+20)) = BX
	BY = 25637644
	mr = *(*int32)(unsafe.Add(a, _consts[151]))
	BZ = *(*int32)(unsafe.Add(a, uint32(mr)+68))
	B0 = *(*int32)(unsafe.Add(a, uint32(mr)+64))
	*(*int32)(unsafe.Add(a, uint32(BZ+lW*e9)+8)) = B0
	ms = *(*int32)(unsafe.Add(a, _consts[151]))
	B1 = *(*int32)(unsafe.Add(a, uint32(ms)+68))
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+64))
	*(*int32)(unsafe.Add(a, uint32(B1+b7*e9)+16)) = mt
	B2 = *(*int32)(unsafe.Add(a, _consts[172]))
	B3 = 25637744
	B4 = *(*int32)(unsafe.Add(a, _consts[170]))
	fa = B2 + B4*20
	*(*int32)(unsafe.Add(a, uint32(fa)+8)) = mt
	*(*int32)(unsafe.Add(a, uint32(fa)+4)) = b7
	B5 = *(*int32)(unsafe.Add(a, uint32(fa)+12))
	*(*int32)(unsafe.Add(a, _consts[170])) = B5
	B6 = 25637616
	B7 = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int32)(unsafe.Add(a, _consts[173])) = B7 - 1
	mu = 0
	B8 = Fn9866(m, mu, 127, d+56, mu)
	a = m.M
	B9 = m.ExcPending
	if B9 != 0 {
		goto a
	}
	m.G0 = d + 128
	goto b
gl:
	if lG != 280 {
		goto ba
	}
	Fn11874(m, 64, 8872134, 0)
	a = m.M
	Av = m.ExcPending
	if Av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gq:
	A = eE
	lI = b4
	goto gr
gs:
	aT = base.B2i32(b4 == 280)
	goto gz
gt:
	base.Wasm_trap_unreachable()
	for {
	}
gu:
	lQ = b5
	goto gy
gw:
	lL = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	AA = int32(*(*uint16)(unsafe.Add(a, uint32(lL))))
	if AA != 129 {
		goto gN
	}
	lM = Fn9921(m, lL)
	a = m.M
	*(*uint16)(unsafe.Add(a, uint32(b6)+2)) = uint16(lM)
	AC = *(*int32)(unsafe.Add(a, uint32(A)+8))
	lN = lM
	lO = AC
gO:
	eK = base.B2i32((eH|lN)&65535 != 0)
	eL = lO
	goto gx
gN:
	AB = int32(*(*uint16)(unsafe.Add(a, uint32(b6)+2)))
	lN = AB
	lO = eJ
	goto gO
G:
	Fn9882(m)
	a = m.M
	Ca = m.ExcPending
	if Ca != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gA:
	if uint32(d) <= uint32(lR) {
		goto G
	}
	AE = *(*int32)(unsafe.Add(a, _consts[169]))
	lS = 1
	AF = Fn9919(m, d+80, av, lS, lS)
	a = m.M
	AG = m.ExcPending
	if AG != 0 {
		goto a
	}
	lT = AE
	goto gB
bf:
	ml = *(*int32)(unsafe.Add(a, uint32(d)+40))
	BE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	if BE != 6 {
		e3 = ml
		goto bg
	}
	BF = *(*int32)(unsafe.Add(a, _consts[161]))
	b8 = m.T0[BF].(func(*base.Module, int32) int32)(m, ml)
	a = m.M
	BG = m.ExcPending
	if BG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = b8
	BH = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+4)))
	if BH&64 == 0 {
		e3 = b8
		goto bg
	}
	BI = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+49)) = uint8(BI)
	e3 = b8
bg:
	Oc = *(*int64)(unsafe.Add(a, uint32(d)+44))
	e4 = mk + aW<<4
	*(*int32)(unsafe.Add(a, uint32(e4)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(e4)+4)) = Oc
	*(*int32)(unsafe.Add(a, uint32(e4))) = e3
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = aW
	goto H
gP:
	BD = *(*int32)(unsafe.Add(a, uint32(aV)+124))
	mk = BD
	goto bf
bd:
	Fn11874(m, 64, 8534826, 0)
	a = m.M
	BC = m.ExcPending
	if BC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gQ:
	Fn11874(m, 64, 8434760, 0)
	a = m.M
	BB = m.ExcPending
	if BB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gC:
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	if uint32(eM-768) < 3 {
		goto bh
	}
	if eM == 550 {
		goto bh
	}
	if eM != 516 {
		goto gR
	}
bh:
	AK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	if AK != 4 {
		goto gQ
	}
	lU = 0
	eN = Fn9866(m, lU, 156, d+80, lU)
	a = m.M
	AL = m.ExcPending
	if AL != 0 {
		goto a
	}
	AM = 4
	*(*uint8)(unsafe.Add(a, uint32(eN)+27)) = uint8(AM)
	AN = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	*(*int32)(unsafe.Add(a, uint32(eN)+12)) = AN
gR:
	AO = *(*int32)(unsafe.Add(a, _consts[151]))
	AP = *(*int32)(unsafe.Add(a, uint32(AO)+64))
	AQ = Fn9866(m, d+56, 125, d+80, 0)
	a = m.M
	AR = m.ExcPending
	if AR != 0 {
		goto a
	}
	AS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	eO = AS
	lW = AP
	lX = 126
	goto gD
gE:
	l4 = 0
	l5 = -1
	goto gF
bc:
	mh = *(*int32)(unsafe.Add(a, _consts[151]))
	e1 = *(*int32)(unsafe.Add(a, uint32(mh)+44))
	*(*int32)(unsafe.Add(a, uint32(mh)+44)) = e1 + 1
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = e1
	if aT != 0 {
		goto gS
	}
	e2 = 2
gT:
	*(*uint8)(unsafe.Add(a, uint32(aU)+26)) = uint8(e2)
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = e1
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(e2)
	Bl = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if Bl == 129 {
		goto gU
	}
	if aT != 0 {
		goto gV
	}
	Bt = Fn9667(m, d+32)
	a = m.M
	Bu = m.ExcPending
	if Bu != 0 {
		goto a
	}
	mj = Fn9673(m, 518, A, Bt)
	a = m.M
	Bv = m.ExcPending
	if Bv != 0 {
		goto a
	}
	Bw = *(*int32)(unsafe.Add(a, _consts[168]))
	if uint32(d) <= uint32(Bw) {
		goto G
	}
	Bx = *(*int32)(unsafe.Add(a, _consts[169]))
	Fn9910(m, d+104, mj)
	a = m.M
	By = m.ExcPending
	if By != 0 {
		goto a
	}
	Fn9911(m, Bx, d+104, mj)
	a = m.M
	Bz = m.ExcPending
	if Bz != 0 {
		goto a
	}
	Fn9897(m, d+104)
	a = m.M
	BA = m.ExcPending
	if BA != 0 {
		goto a
	}
	goto H
gH:
	eX = 1
	mb = l8 - eX
	if mb != 0 {
		eV = eV + eX
		eW = eW + eX
		l8 = mb
		goto gG
	}
	eY = eU
	goto be
gI:
	aV = *(*int32)(unsafe.Add(a, _consts[151]))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+116))
	*(*int32)(unsafe.Add(a, uint32(aV)+116)) = aW + 1
	eZ = *(*int32)(unsafe.Add(a, _consts[180]))
	if uint32(aW) < uint32(eZ) {
		goto gP
	}
	md = eZ
	me = eZ << 4
gW:
	mf = me + 256
	e0 = md + 16
	if uint32(e0) <= uint32(aW) {
		md = e0
		me = mf
		goto gW
	}
	*(*int32)(unsafe.Add(a, _consts[180])) = e0
	Bi = *(*int32)(unsafe.Add(a, uint32(aV)+124))
	mg = Fn9491(m, Bi, mf)
	a = m.M
	Bj = m.ExcPending
	if Bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+124)) = mg
	mk = mg
	goto bf
gS:
	e2 = 4
	goto gT
gU:
	mi = 0
	Bm = int32(*(*uint16)(unsafe.Add(a, uint32(A)+2)))
	Fn9922(m, mi, A, d+32, Bm, mi)
	a = m.M
	Bn = m.ExcPending
	if Bn != 0 {
		goto a
	}
	goto H
gV:
	Bo = Fn9667(m, d+32)
	a = m.M
	Bp = m.ExcPending
	if Bp != 0 {
		goto a
	}
	Bq = Fn9673(m, 519, A, Bo)
	a = m.M
	Br = m.ExcPending
	if Br != 0 {
		goto a
	}
	Fn9888(m, Bq)
	a = m.M
	Bs = m.ExcPending
	if Bs != 0 {
		goto a
	}
	goto H
gJ:
	e5 = *(*int32)(unsafe.Add(a, _consts[151]))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+44))
	*(*int32)(unsafe.Add(a, uint32(e5)+44)) = e6 + 1
	BJ = *(*int32)(unsafe.Add(a, uint32(e5)+68))
	mm = BJ + b7*28
	*(*int32)(unsafe.Add(a, uint32(mm)+12)) = e6
	mn = 2
	*(*uint8)(unsafe.Add(a, uint32(mm)+27)) = uint8(mn)
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(mn)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e6
	BK = Fn9667(m, d+8)
	a = m.M
	BL = m.ExcPending
	if BL != 0 {
		goto a
	}
	mo = Fn9673(m, 518, b0, BK)
	a = m.M
	BM = m.ExcPending
	if BM != 0 {
		goto a
	}
	BN = *(*int32)(unsafe.Add(a, _consts[168]))
	if uint32(d) <= uint32(BN) {
		goto G
	}
	BO = *(*int32)(unsafe.Add(a, _consts[169]))
	Fn9910(m, d+104, mo)
	a = m.M
	BP = m.ExcPending
	if BP != 0 {
		goto a
	}
	Fn9911(m, BO, d+104, mo)
	a = m.M
	BQ = m.ExcPending
	if BQ != 0 {
		goto a
	}
	Fn9897(m, d+104)
	a = m.M
	BR = m.ExcPending
	if BR != 0 {
		goto a
	}
	goto gK
gL:
	BU = *(*int32)(unsafe.Add(a, uint32(aX)+68))
	mq = BU
	goto gM
gX:
	Fn9882(m)
	a = m.M
	CO = m.ExcPending
	if CO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d7:
	Cc = Fn9493(m, 4, fb-1, 0)
	a = m.M
	Cd = m.ExcPending
	if Cd != 0 {
		goto a
	}
	Ce = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b9 = Cc
	mv = Ce
	goto d8
ea:
	if cb == 0 {
		goto bi
	}
	Cf = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	*(*int32)(unsafe.Add(a, _consts[148])) = Cf
	Cg = int32(*(*uint8)(unsafe.Add(a, _consts[149])))
	if Cg&1 == 0 {
		goto bi
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[151]))
	fd = *(*int32)(unsafe.Add(a, uint32(aZ)+64))
	*(*int32)(unsafe.Add(a, uint32(aZ)+64)) = fd + 1
	fe = *(*int32)(unsafe.Add(a, _consts[152]))
	if uint32(fd) < uint32(fe) {
		goto gY
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = fe << 2
	Ci = *(*int32)(unsafe.Add(a, uint32(aZ)+68))
	mx = Fn9491(m, Ci, fe*112)
	a = m.M
	Cj = m.ExcPending
	if Cj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+68)) = mx
	my = mx
gZ:
	cd = my + fd*28
	*(*int32)(unsafe.Add(a, uint32(cd)+24)) = 101
	*(*int64)(unsafe.Add(a, uint32(cd)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(cd)+12)) = 4294967295
	Ck = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, uint32(cd)+20)) = Ck
bi:
	Cl = *(*int32)(unsafe.Add(a, _consts[168]))
	if uint32(Y) <= uint32(Cl) {
		goto gX
	}
	Cm = *(*int32)(unsafe.Add(a, _consts[169]))
	Fn9910(m, Y+8, cc)
	a = m.M
	Cn = m.ExcPending
	if Cn != 0 {
		goto a
	}
	Fn9911(m, Cm, Y+8, cc)
	a = m.M
	Co = m.ExcPending
	if Co != 0 {
		goto a
	}
	mz = *(*int32)(unsafe.Add(a, _consts[151]))
	ff = *(*int32)(unsafe.Add(a, uint32(mz)+64))
	Cp = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if Cp != 2 {
		goto u
	}
	if ff == 0 {
		goto u
	}
	Cq = *(*int32)(unsafe.Add(a, uint32(mz)+68))
	fg = Cq + ff*28
	mA = fg - 1
	Cr = int32(*(*uint8)(unsafe.Add(a, uint32(mA))))
	if Cr != 2 {
		goto u
	}
	Cs = *(*int32)(unsafe.Add(a, uint32(fg-16)))
	Ct = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if Cs != Ct {
		goto u
	}
	mB = 1
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(fg-28)+24)))
	switch mC - 16 {
	case 0, 1, 2, 3, 4, 5, 32, 98, 99, 106, 107, 122, 132, 138:
		fh = mB
		goto bj
	case 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 100, 101, 102, 103, 104, 105, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 123, 124, 125, 126, 127, 128, 129, 130, 131, 133, 134, 135, 136, 137:
		goto bk
	default:
	}
	mD = mC - 180
	if 16 < uint32(mD) {
		goto bk
	}
	if int32(1)<<(uint(mD)%32)&82433 != 0 {
		fh = mB
		goto bj
	}
bk:
	fh = 0
bj:
	if fh == 0 {
		goto u
	}
	Cu = 18
	*(*uint8)(unsafe.Add(a, uint32(mA))) = uint8(Cu)
u:
	mE = 0
	Cv = Fn9866(m, mE, 43, Y+8, mE)
	a = m.M
	Cw = m.ExcPending
	if Cw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Cv)+8)) = 0
	Fn9888(m, mw)
	a = m.M
	Cx = m.ExcPending
	if Cx != 0 {
		goto a
	}
	Cy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Cy-1 != cb {
		goto g0
	}
g1:
	mH = *(*int32)(unsafe.Add(a, _consts[151]))
	CE = *(*int32)(unsafe.Add(a, uint32(mH)+68))
	mI = CE + ff*28
	CF = int32(*(*uint8)(unsafe.Add(a, uint32(mI)+24)))
	if CF == 42 {
		goto g2
	}
	mJ = 8
g3:
	CG = *(*int32)(unsafe.Add(a, uint32(mH)+64))
	*(*int32)(unsafe.Add(a, uint32(mI+mJ))) = CG
	goto eb
gY:
	Ch = *(*int32)(unsafe.Add(a, uint32(aZ)+68))
	my = Ch
	goto gZ
g0:
	Cz = *(*int32)(unsafe.Add(a, uint32(fc)+4))
	*(*int32)(unsafe.Add(a, _consts[148])) = Cz
	a0 = *(*int32)(unsafe.Add(a, _consts[151]))
	ce = *(*int32)(unsafe.Add(a, uint32(a0)+64))
	*(*int32)(unsafe.Add(a, uint32(a0)+64)) = ce + 1
	fi = *(*int32)(unsafe.Add(a, _consts[152]))
	if uint32(ce) < uint32(fi) {
		goto g4
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = fi << 2
	CB = *(*int32)(unsafe.Add(a, uint32(a0)+68))
	mF = Fn9491(m, CB, fi*112)
	a = m.M
	CC = m.ExcPending
	if CC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+68)) = mF
	mG = mF
g5:
	a1 = mG + ce*28
	*(*int32)(unsafe.Add(a, uint32(a1)+24)) = 42
	*(*int64)(unsafe.Add(a, uint32(a1)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(a1)+12)) = 4294967295
	CD = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(a1)+20)) = CD
	*(*int32)(unsafe.Add(a, uint32(ca+b9))) = ce
	goto g1
g4:
	CA = *(*int32)(unsafe.Add(a, uint32(a0)+68))
	mG = CA
	goto g5
g2:
	mJ = 4
	goto g3
ed:
	mP = 4
	goto ee
aC:
	Fn9882(m)
	a = m.M
	E0 = m.ExcPending
	if E0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	*(*uint8)(unsafe.Add(a, uint32(c)+33)) = uint8(mW)
	C2 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = C2
	C3 = *(*int32)(unsafe.Add(a, _consts[151]))
	C4 = *(*int32)(unsafe.Add(a, uint32(C3)+64))
	mX = 70
	mY = C4
	goto dU
g6:
	if Z&255 == 0 {
		w = i
		L = P
		goto g
	}
	Dg = int32(*(*uint8)(unsafe.Add(a, _consts[181])))
	if Dg&1 != 0 {
		w = i
		L = P
		goto g
	}
	ci = 4
	Dh = base.B2i32(Z&255 == ci)
	if Z&255 == ci {
		goto g7
	}
	m8 = 1
g8:
	if uint32(m7) <= uint32(m8) {
		w = i
		L = P
		goto g
	}
	fo = Fn9467(m)
	a = m.M
	Di = m.ExcPending
	if Di != 0 {
		goto a
	}
	Dj = *(*int32)(unsafe.Add(a, uint32(H)+8))
	m9 = 0
	Fn11260(m, fo, Dj, m9, m9)
	a = m.M
	Dk = m.ExcPending
	if Dk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fo
	Dl = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(Dl)
	if Z&255 == ci {
		goto g9
	}
	na = 188
ha:
	fp = Fn9866(m, 0, na, c+56, c+8)
	a = m.M
	Dm = m.ExcPending
	if Dm != 0 {
		goto a
	}
	nb = *(*int32)(unsafe.Add(a, _consts[151]))
	Dn = int32(*(*uint8)(unsafe.Add(a, uint32(fp)+25)))
	if Dn != 1 {
		goto bl
	}
	Do = *(*int32)(unsafe.Add(a, uint32(nb)+124))
	Dp = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	nc = Do + Dp<<4
	Dq = int32(*(*uint8)(unsafe.Add(a, uint32(nc)+9)))
	if Dq == 0 {
		goto bl
	}
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	Dr = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = Dr + 1
bl:
	Ds = *(*int32)(unsafe.Add(a, uint32(nb)+68))
	Dt = base.I32_div_s(fp-Ds, int32(28))
	w = fo
	L = Dt
	goto g
A:
	m6 = m2 + 1
	m7 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(m6) < uint32(m7) {
		fl = fl + 4
		cf = Z
		m2 = m6
		goto dV
	}
	goto g6
dW:
	m5 = cf & 255
	if m5 != 0 {
		goto hb
	}
	ch = cg
hc:
	if cg != 6 {
		goto hd
	}
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+8))
	Dc = int32(*(*int8)(unsafe.Add(a, uint32(fn)+16)))
	if 57 < Dc {
		goto he
	}
	Dd = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	a2 = 0
	De = Fn11638(m, fn+16, Dd, a2, a2, a2, a2, a2)
	a = m.M
	Df = m.ExcPending
	if Df != 0 {
		goto a
	}
	if De != 0 {
		w = i
		L = P
		goto g
	}
	Z = ch
	goto A
hb:
	if cg != m5 {
		w = i
		L = P
		goto g
	}
	ch = cf
	goto hc
hd:
	Z = ch
	goto A
he:
	Z = ch
	goto A
g7:
	m8 = ci
	goto g8
g9:
	na = 187
	goto ha
dX:
	fr = 0
	fs = i
hf:
	ne = 2
	nf = fr << (uint(ne) % 32)
	cj = *(*int32)(unsafe.Add(a, uint32(H+12+nf)))
	ft = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	Dx = int32(*(*uint16)(unsafe.Add(a, uint32(cj)+2)))
	if Dx == ne {
		goto hg
	}
hh:
	if ft == 0 {
		goto hi
	}
	DC = *(*int32)(unsafe.Add(a, _consts[168]))
	if uint32(c) <= uint32(DC) {
		goto aC
	}
	DD = *(*int32)(unsafe.Add(a, _consts[169]))
	Fn9910(m, c+8, ft)
	a = m.M
	DE = m.ExcPending
	if DE != 0 {
		goto a
	}
	Fn9911(m, DD, c+8, ft)
	a = m.M
	DF = m.ExcPending
	if DF != 0 {
		goto a
	}
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if ng != 1 {
		goto hj
	}
	DG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	switch DG - 2 {
	case 0:
		goto hk
	case 1:
		goto hl
	default:
	}
hj:
	if ng&6 != 0 {
		goto hm
	}
	nt = 18
hn:
	a3 = Fn9866(m, 0, nt, c+56, c+8)
	a = m.M
	DX = m.ExcPending
	if DX != 0 {
		goto a
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*uint8)(unsafe.Add(a, uint32(a3)+27)) = uint8(fA)
	if fA == 1 {
		goto ho
	}
	ny = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = ny
	nB = ny
hp:
	fE = *(*int32)(unsafe.Add(a, _consts[151]))
	D6 = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+25)))
	if D6 != 1 {
		goto bm
	}
	D7 = *(*int32)(unsafe.Add(a, uint32(fE)+124))
	D8 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	nC = D7 + D8<<4
	D9 = int32(*(*uint8)(unsafe.Add(a, uint32(nC)+9)))
	if D9 == 0 {
		goto bm
	}
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	Ea = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nD))) = Ea + 1
bm:
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+64))
	if fA != 2 {
		goto v
	}
	if fF == 0 {
		goto v
	}
	Eb = *(*int32)(unsafe.Add(a, uint32(fE)+68))
	fG = Eb + fF*28
	nE = fG - 1
	Ec = int32(*(*uint8)(unsafe.Add(a, uint32(nE))))
	if Ec != 2 {
		goto v
	}
	Ed = *(*int32)(unsafe.Add(a, uint32(fG-16)))
	if Ed != nB {
		goto v
	}
	nF = 1
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(fG-28)+24)))
	switch nG - 16 {
	case 0, 1, 2, 3, 4, 5, 32, 98, 99, 106, 107, 122, 132, 138:
		fH = nF
		goto bn
	case 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 100, 101, 102, 103, 104, 105, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 123, 124, 125, 126, 127, 128, 129, 130, 131, 133, 134, 135, 136, 137:
		goto bo
	default:
	}
	nH = nG - 180
	if 16 < uint32(nH) {
		goto bo
	}
	if int32(1)<<(uint(nH)%32)&82433 != 0 {
		fH = nF
		goto bn
	}
bo:
	fH = 0
bn:
	if fH == 0 {
		goto v
	}
	Ee = 34
	*(*uint8)(unsafe.Add(a, uint32(nE))) = uint8(Ee)
v:
	nI = 0
	Ef = Fn9866(m, nI, 44, c+32, nI)
	a = m.M
	Eg = m.ExcPending
	if Eg != 0 {
		goto a
	}
	fI = fF
	fJ = Ef
bp:
	*(*int32)(unsafe.Add(a, uint32(fJ)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(nf+fq))) = fI
	fK = fs
hq:
	nJ = fr + 1
	Eh = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(nJ) < uint32(Eh) {
		fr = nJ
		fs = fK
		goto hf
	}
	nK = fK
	goto dY
hg:
	Dy = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	*(*int32)(unsafe.Add(a, _consts[148])) = Dy
	Fn11872(m, 8192, 8944392, 0)
	a = m.M
	Dz = m.ExcPending
	if Dz != 0 {
		goto a
	}
	goto hh
hi:
	if fs == 0 {
		fK = 1
		goto hq
	}
	DA = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	*(*int32)(unsafe.Add(a, _consts[148])) = DA
	Fn11874(m, 64, 8797041, 0)
	a = m.M
	DB = m.ExcPending
	if DB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
hl:
	nn = *(*int32)(unsafe.Add(a, _consts[151]))
	fx = *(*int32)(unsafe.Add(a, uint32(nn)+64))
	DP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if DP != 2 {
		goto w
	}
	if fx == 0 {
		goto w
	}
	DQ = *(*int32)(unsafe.Add(a, uint32(nn)+68))
	fy = DQ + fx*28
	no = fy - 1
	DR = int32(*(*uint8)(unsafe.Add(a, uint32(no))))
	if DR != 2 {
		goto w
	}
	DS = *(*int32)(unsafe.Add(a, uint32(fy-16)))
	DT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if DS != DT {
		goto w
	}
	np = 1
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(fy-28)+24)))
	switch nq - 16 {
	case 0, 1, 2, 3, 4, 5, 32, 98, 99, 106, 107, 122, 132, 138:
		fz = np
		goto bq
	case 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 100, 101, 102, 103, 104, 105, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 123, 124, 125, 126, 127, 128, 129, 130, 131, 133, 134, 135, 136, 137:
		goto br
	default:
	}
	nr = nq - 180
	if 16 < uint32(nr) {
		goto br
	}
	if int32(1)<<(uint(nr)%32)&82433 != 0 {
		fz = np
		goto bq
	}
br:
	fz = 0
bq:
	if fz == 0 {
		goto w
	}
	DU = 34
	*(*uint8)(unsafe.Add(a, uint32(no))) = uint8(DU)
w:
	ns = 0
	DV = Fn9866(m, ns, 44, c+8, ns)
	a = m.M
	DW = m.ExcPending
	if DW != 0 {
		goto a
	}
	fI = fx
	fJ = DV
	goto bp
hk:
	nh = *(*int32)(unsafe.Add(a, _consts[151]))
	fu = *(*int32)(unsafe.Add(a, uint32(nh)+64))
	DH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if DH != 2 {
		goto x
	}
	if fu == 0 {
		goto x
	}
	DI = *(*int32)(unsafe.Add(a, uint32(nh)+68))
	fv = DI + fu*28
	ni = fv - 1
	DJ = int32(*(*uint8)(unsafe.Add(a, uint32(ni))))
	if DJ != 2 {
		goto x
	}
	DK = *(*int32)(unsafe.Add(a, uint32(fv-16)))
	DL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if DK != DL {
		goto x
	}
	nj = 1
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(fv-28)+24)))
	switch nk - 16 {
	case 0, 1, 2, 3, 4, 5, 32, 98, 99, 106, 107, 122, 132, 138:
		fw = nj
		goto bs
	case 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 100, 101, 102, 103, 104, 105, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 123, 124, 125, 126, 127, 128, 129, 130, 131, 133, 134, 135, 136, 137:
		goto bt
	default:
	}
	nl = nk - 180
	if 16 < uint32(nl) {
		goto bt
	}
	if int32(1)<<(uint(nl)%32)&82433 != 0 {
		fw = nj
		goto bs
	}
bt:
	fw = 0
bs:
	if fw == 0 {
		goto x
	}
	DM = 18
	*(*uint8)(unsafe.Add(a, uint32(ni))) = uint8(DM)
x:
	nm = 0
	DN = Fn9866(m, nm, 43, c+8, nm)
	a = m.M
	DO = m.ExcPending
	if DO != 0 {
		goto a
	}
	fI = fu
	fJ = DN
	goto bp
hm:
	nt = 48
	goto hn
bu:
	nA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	D1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if D1 != 6 {
		cl = nA
		goto bv
	}
	D2 = *(*int32)(unsafe.Add(a, _consts[161]))
	ck = m.T0[D2].(func(*base.Module, int32) int32)(m, nA)
	a = m.M
	D3 = m.ExcPending
	if D3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ck
	D4 = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+4)))
	if D4&64 == 0 {
		cl = ck
		goto bv
	}
	D5 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+49)) = uint8(D5)
	cl = ck
bv:
	fD = nz + a5<<4
	*(*int32)(unsafe.Add(a, uint32(fD)+12)) = 0
	Od = *(*int64)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(fD)+4)) = Od
	*(*int32)(unsafe.Add(a, uint32(fD))) = cl
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = a5
	nB = cl
	goto hp
hr:
	D0 = *(*int32)(unsafe.Add(a, uint32(a4)+124))
	nz = D0
	goto bu
ho:
	a4 = *(*int32)(unsafe.Add(a, _consts[151]))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+116))
	*(*int32)(unsafe.Add(a, uint32(a4)+116)) = a5 + 1
	fB = *(*int32)(unsafe.Add(a, _consts[180]))
	if uint32(a5) < uint32(fB) {
		goto hr
	}
	nu = fB
	nv = fB << 4
hs:
	nw = nv + 256
	fC = nu + 16
	if uint32(fC) <= uint32(a5) {
		nu = fC
		nv = nw
		goto hs
	}
	*(*int32)(unsafe.Add(a, _consts[180])) = fC
	DY = *(*int32)(unsafe.Add(a, uint32(a4)+124))
	nx = Fn9491(m, DY, nw)
	a = m.M
	DZ = m.ExcPending
	if DZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+124)) = nx
	nz = nx
	goto bu
dZ:
	Ei = *(*int32)(unsafe.Add(a, uint32(a6)+68))
	nM = Ei
	goto d0
d1:
	fM = H + 12
	fN = fq
	nP = nO
ht:
	nQ = *(*int32)(unsafe.Add(a, uint32(fM)))
	En = *(*int32)(unsafe.Add(a, uint32(nQ)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(nQ)+8))
	if cn != 0 {
		goto hu
	}
	nV = *(*int32)(unsafe.Add(a, _consts[151]))
	EB = *(*int32)(unsafe.Add(a, uint32(nV)+68))
	nW = EB + nN
	EC = int32(*(*uint8)(unsafe.Add(a, uint32(nW)+24)))
	if EC == 42 {
		goto hv
	}
	nX = 8
hw:
	ED = *(*int32)(unsafe.Add(a, uint32(nV)+64))
	*(*int32)(unsafe.Add(a, uint32(nW+nX))) = ED
	if w == 0 {
		goto I
	}
	nY = *(*int32)(unsafe.Add(a, _consts[151]))
	EE = *(*int32)(unsafe.Add(a, uint32(nY)+68))
	EF = *(*int32)(unsafe.Add(a, uint32(nY)+64))
	*(*int32)(unsafe.Add(a, uint32(EE+L*28)+16)) = EF
I:
	Fn9888(m, En)
	a = m.M
	EG = m.ExcPending
	if EG != 0 {
		goto a
	}
	nZ = 4
	n0 = nP + 1
	EH = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(n0) < uint32(EH) {
		fM = fM + nZ
		fN = fN + nZ
		nP = n0
		goto ht
	}
	goto d2
hu:
	nR = *(*int32)(unsafe.Add(a, _consts[151]))
	Eo = *(*int32)(unsafe.Add(a, uint32(nR)+68))
	Ep = *(*int32)(unsafe.Add(a, uint32(fN)))
	nS = Eo + Ep*28
	Eq = int32(*(*uint8)(unsafe.Add(a, uint32(nS)+24)))
	if Eq == 42 {
		goto hx
	}
	nT = 8
hy:
	Er = *(*int32)(unsafe.Add(a, uint32(nR)+64))
	*(*int32)(unsafe.Add(a, uint32(nS+nT))) = Er
	if w == 0 {
		goto I
	}
	Es = *(*int32)(unsafe.Add(a, _consts[151]))
	Et = *(*int32)(unsafe.Add(a, uint32(Es)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Et
	nU = 4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = nU
	Eu = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+16)))
	if Eu == nU {
		goto hz
	}
	Ey = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	Ez = Fn11291(m, w, Ey, c+8)
	a = m.M
	EA = m.ExcPending
	if EA != 0 {
		goto a
	}
	goto I
hx:
	nT = 4
	goto hy
hz:
	Ev = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	Ew = Fn11304(m, w, Ev, c+8)
	a = m.M
	Ex = m.ExcPending
	if Ex != 0 {
		goto a
	}
	goto I
hv:
	nX = 4
	goto hw
d3:
	n2 = 4
	goto d4
d5:
	n5 = 0
	ET = Fn9866(m, n5, 70, c+56, n5)
	a = m.M
	EU = m.ExcPending
	if EU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ET)+16)) = 2
	goto B
J:
	if a8 != 0 {
		goto hA
	}
hB:
	*(*int32)(unsafe.Add(a, _consts[166])) = n8
	Fn9443(m, cp)
	a = m.M
	G4 = m.ExcPending
	if G4 != 0 {
		goto a
	}
	m.G0 = Q + 16
	goto b
hC:
	if oW == 0 {
		goto J
	}
	gg = cp
	oX = 0
hD:
	oY = *(*int32)(unsafe.Add(a, _consts[151]))
	Gs = *(*int32)(unsafe.Add(a, uint32(oY)+68))
	Gt = *(*int32)(unsafe.Add(a, uint32(gg)))
	oZ = Gs + Gt*28
	Gu = int32(*(*uint8)(unsafe.Add(a, uint32(oZ)+24)))
	if Gu == 42 {
		goto hE
	}
	o0 = 8
hF:
	Gv = *(*int32)(unsafe.Add(a, uint32(oY)+64))
	*(*int32)(unsafe.Add(a, uint32(oZ+o0))) = Gv
	o1 = oX + 1
	Gw = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if uint32(o1) < uint32(Gw) {
		gg = gg + 4
		oX = o1
		goto hD
	}
	goto J
dS:
	fR = *(*int32)(unsafe.Add(a, _consts[174]))
	if fR == 0 {
		goto K
	}
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+20))
	if fS == 0 {
		goto K
	}
	E7 = *(*int32)(unsafe.Add(a, uint32(fR)+16))
	n9 = 24
	cq = E7 + fS*n9 - n9
	oa = fS
hG:
	E8 = int32(*(*uint8)(unsafe.Add(a, uint32(cq+8))))
	if E8 == 0 {
		goto hH
	}
	E9 = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(E9)+4))
	a9 = *(*int32)(unsafe.Add(a, _consts[151]))
	Fa = *(*int32)(unsafe.Add(a, uint32(a9)+64))
	if cr != Fa {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+64)) = cr + 1
	fT = *(*int32)(unsafe.Add(a, _consts[152]))
	if uint32(cr) < uint32(fT) {
		goto hI
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = fT << 2
	Fc = *(*int32)(unsafe.Add(a, uint32(a9)+68))
	oc = Fn9491(m, Fc, fT*112)
	a = m.M
	Fd = m.ExcPending
	if Fd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+68)) = oc
	od = oc
hJ:
	cs = od + cr*28
	*(*int32)(unsafe.Add(a, uint32(cs)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(cs)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(cs)+12)) = 4294967295
	Fe = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, uint32(cs)+20)) = Fe
K:
	ba = *(*int32)(unsafe.Add(a, _consts[151]))
	am = *(*int32)(unsafe.Add(a, uint32(ba)+92))
	oe = am + 1
	*(*int32)(unsafe.Add(a, uint32(ba)+92)) = oe
	Ff = *(*int32)(unsafe.Add(a, uint32(ba)+64))
	Fg = *(*int32)(unsafe.Add(a, uint32(ba)+100))
	of = Fn9495(m, Fg, 16, oe, 0)
	a = m.M
	Fh = m.ExcPending
	if Fh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ba)+100)) = of
	fU = of + am<<4
	*(*int32)(unsafe.Add(a, uint32(fU)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(fU)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(fU))) = Ff
	if a8 != 0 {
		goto hK
	}
hL:
	*(*int32)(unsafe.Add(a, _consts[166])) = am
	Fn9888(m, E2)
	a = m.M
	Fl = m.ExcPending
	if Fl != 0 {
		goto a
	}
	Fm = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if Fm == 0 {
		goto J
	}
	bb = *(*int32)(unsafe.Add(a, _consts[151]))
	cu = *(*int32)(unsafe.Add(a, uint32(bb)+64))
	*(*int32)(unsafe.Add(a, uint32(bb)+64)) = cu + 1
	fW = *(*int32)(unsafe.Add(a, _consts[152]))
	if uint32(cu) < uint32(fW) {
		goto hM
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = fW << 2
	Fo = *(*int32)(unsafe.Add(a, uint32(bb)+68))
	oh = Fn9491(m, Fo, fW*112)
	a = m.M
	Fp = m.ExcPending
	if Fp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+68)) = oh
	oi = oh
hN:
	bc = oi + cu*28
	*(*int32)(unsafe.Add(a, uint32(bc)+24)) = 42
	*(*int64)(unsafe.Add(a, uint32(bc)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(bc)+12)) = 4294967295
	Fq = *(*int32)(unsafe.Add(a, _consts[148]))
	oj = 0
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = oj
	*(*int32)(unsafe.Add(a, uint32(bc)+20)) = Fq
	*(*int32)(unsafe.Add(a, uint32(cp))) = cu
	Fr = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if Fr == oj {
		goto J
	}
	cv = i
hO:
	cw = *(*int32)(unsafe.Add(a, uint32(aa+12+cv<<2)))
	Fs = *(*int32)(unsafe.Add(a, uint32(cw)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	if cx == 0 {
		goto hP
	}
	Ft = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	Fu = *(*int32)(unsafe.Add(a, _consts[161]))
	cy = m.T0[Fu].(func(*base.Module, int32) int32)(m, Ft)
	a = m.M
	Fv = m.ExcPending
	if Fv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = cy
	Fw = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+4)))
	if Fw&64 == 0 {
		an = cy
		goto bw
	}
	Fx = 0
	*(*uint8)(unsafe.Add(a, uint32(cx)+17)) = uint8(Fx)
	an = cy
bw:
	ok = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	Fy = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	fX = Fn9493(m, 4, Fy-1, 0)
	a = m.M
	Fz = m.ExcPending
	if Fz != 0 {
		goto a
	}
	FA = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	*(*int32)(unsafe.Add(a, _consts[148])) = FA
	be = cv + 1
	ol = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if ol != 0 {
		goto hQ
	}
	oK = -1
hR:
	ge = fX
	oL = 0
hS:
	oM = *(*int32)(unsafe.Add(a, _consts[151]))
	Ge = *(*int32)(unsafe.Add(a, uint32(oM)+68))
	Gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	oN = Ge + Gf*28
	Gg = int32(*(*uint8)(unsafe.Add(a, uint32(oN)+24)))
	if Gg == 42 {
		goto hT
	}
	oO = 8
hU:
	Gh = *(*int32)(unsafe.Add(a, uint32(oM)+64))
	*(*int32)(unsafe.Add(a, uint32(oN+oO))) = Gh
	oP = 1
	oQ = oL + oP
	Gi = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if uint32(oQ) < uint32(Gi-oP) {
		ge = ge + 4
		oL = oQ
		goto hS
	}
	oR = oK
hV:
	Fn9443(m, fX)
	a = m.M
	Gj = m.ExcPending
	if Gj != 0 {
		goto a
	}
	Fn9888(m, Fs)
	a = m.M
	Gk = m.ExcPending
	if Gk != 0 {
		goto a
	}
	if be != ok {
		goto hW
	}
hX:
	oW = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if uint32(be) < uint32(oW) {
		cv = be
		goto hO
	}
	goto hC
hH:
	ob = oa - 1
	if ob != 0 {
		cq = cq - 24
		oa = ob
		goto hG
	}
	goto K
hI:
	Fb = *(*int32)(unsafe.Add(a, uint32(a9)+68))
	od = Fb
	goto hJ
hK:
	ct = *(*int32)(unsafe.Add(a, _consts[151]))
	og = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if og&32768 == 0 {
		goto hY
	}
hZ:
	fV = *(*int32)(unsafe.Add(a, uint32(ct)+44))
	*(*int32)(unsafe.Add(a, _consts[167])) = fV
	*(*int32)(unsafe.Add(a, uint32(ct)+44)) = fV + 1
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = am
	Fi = 674
	*(*uint16)(unsafe.Add(a, uint32(Q)+4)) = uint16(Fi)
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = fV
	Fj = Fn11755(m, 25637616, Q+4)
	a = m.M
	Fk = m.ExcPending
	if Fk != 0 {
		goto a
	}
	goto hL
hY:
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = og | 32768
	goto hZ
hM:
	Fn = *(*int32)(unsafe.Add(a, uint32(bb)+68))
	oi = Fn
	goto hN
hP:
	an = 0
	goto bw
hQ:
	fY = fX
	fZ = 0
	f0 = ol
	f1 = bd + 12
h0:
	aw = *(*int32)(unsafe.Add(a, uint32(f1)))
	FB = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	if FB == 64 {
		goto h1
	}
h2:
	Fn11874(m, 64, 8467413, 0)
	a = m.M
	FM = m.ExcPending
	if FM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h3:
	if gd == 1 {
		oR = az
		goto hV
	}
	oK = az
	goto hR
bx:
	Fn11874(m, 64, 8534826, 0)
	a = m.M
	Gd = m.ExcPending
	if Gd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h4:
	Fn11874(m, 64, 8826403, 0)
	a = m.M
	Gc = m.ExcPending
	if Gc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
by:
	ay = *(*int32)(unsafe.Add(a, _consts[151]))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+64))
	if cv|fZ == 0 {
		goto h5
	}
h6:
	*(*int32)(unsafe.Add(a, uint32(ay)+64)) = az + 1
	f4 = *(*int32)(unsafe.Add(a, _consts[152]))
	if uint32(az) < uint32(f4) {
		goto h7
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = f4 << 2
	FP = *(*int32)(unsafe.Add(a, uint32(ay)+68))
	ow = Fn9491(m, FP, f4*112)
	a = m.M
	FQ = m.ExcPending
	if FQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+68)) = ow
	ox = ow
h8:
	oy = az * 28
	I = ox + oy
	*(*int64)(unsafe.Add(a, uint32(I)+12)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = 363
	*(*int64)(unsafe.Add(a, uint32(I)+4)) = -1
	FR = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = FR
	FS = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+16)))
	if FS == 6 {
		goto h9
	}
	goto h4
h1:
	FC = int32(*(*uint16)(unsafe.Add(a, uint32(aw)+2)))
	if FC == 0 {
		goto by
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	om = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	on = *(*int32)(unsafe.Add(a, _consts[4]))
	oo = *(*int32)(unsafe.Add(a, uint32(on)+260))
	f2 = *(*int32)(unsafe.Add(a, uint32(oo)+12))
	if om == f2 {
		goto ia
	}
	bf = om
	f3 = on
ib:
	oq = *(*int32)(unsafe.Add(a, uint32(f3)+264))
	FG = *(*int32)(unsafe.Add(a, uint32(oq)+12))
	if FG == bf {
		goto ic
	}
	cz = bf
	os = f3
id:
	ot = *(*int32)(unsafe.Add(a, uint32(os)+84))
	FK = *(*int32)(unsafe.Add(a, uint32(ot)+12))
	if FK != cz {
		goto ie
	}
	ou = 16
	FL = Fn11678(m, ax+ou, cz, ot+ou, cz)
	a = m.M
	if FL != 0 {
		goto ig
	}
	ov = 3
ih:
	cA = ov
X:
	if cA == 0 {
		goto by
	}
	goto h2
ia:
	op = 16
	FD = Fn11678(m, ax+op, f2, oo+op, f2)
	a = m.M
	if FD != 0 {
		FE = *(*int32)(unsafe.Add(a, _consts[4]))
		FF = *(*int32)(unsafe.Add(a, uint32(ax)+12))
		bf = FF
		f3 = FE
		goto ib
	}
	cA = 1
	goto X
ic:
	or = 16
	FH = Fn11678(m, ax+or, bf, oq+or, bf)
	a = m.M
	if FH != 0 {
		FI = *(*int32)(unsafe.Add(a, _consts[4]))
		FJ = *(*int32)(unsafe.Add(a, uint32(ax)+12))
		cz = FJ
		os = FI
		goto id
	}
	cA = 2
	goto X
ie:
	cA = 0
	goto X
ig:
	ov = 0
	goto ih
h5:
	FN = *(*int32)(unsafe.Add(a, uint32(ay)+100))
	*(*int32)(unsafe.Add(a, uint32(FN+am<<4)+4)) = az
	goto h6
h7:
	FO = *(*int32)(unsafe.Add(a, uint32(ay)+68))
	ox = FO
	goto h8
h9:
	FT = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	FU = int32(*(*uint16)(unsafe.Add(a, uint32(aw)+2)))
	FV = Fn9884(m, FT, FU)
	a = m.M
	FW = m.ExcPending
	if FW != 0 {
		goto a
	}
	FX = Fn9923(m, FV)
	a = m.M
	FY = m.ExcPending
	if FY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = FX
	oz = *(*int32)(unsafe.Add(a, _consts[151]))
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+56))
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = oA
	*(*int32)(unsafe.Add(a, uint32(oz)+56)) = oA + 4
	if an != 0 {
		goto ii
	}
	F4 = 0
	*(*uint8)(unsafe.Add(a, uint32(I)+27)) = uint8(F4)
	oF = -1
ij:
	cB = fZ + 1
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = oF
	if be != ok {
		goto bz
	}
	if cB != f0 {
		goto bz
	}
	F5 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = F5 | 1
bz:
	if cB != f0 {
		goto ik
	}
il:
	oJ = 4
	gd = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if uint32(gd) <= uint32(cB) {
		goto h3
	}
	fY = fY + oJ
	fZ = cB
	f0 = gd
	f1 = f1 + oJ
	goto h0
ii:
	FZ = *(*int32)(unsafe.Add(a, _consts[4]))
	f5 = *(*int32)(unsafe.Add(a, uint32(FZ)+88))
	if an == f5 {
		goto bx
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	F0 = *(*int32)(unsafe.Add(a, uint32(f5)+12))
	if f6 == F0 {
		goto im
	}
in:
	F1 = 8
	*(*uint8)(unsafe.Add(a, uint32(I)+27)) = uint8(F1)
	F2 = Fn9901(m, an)
	a = m.M
	F3 = m.ExcPending
	if F3 != 0 {
		goto a
	}
	oF = F2
	goto ij
im:
	f7 = 0
	if f6 == f7 {
		gb = f7
		goto bA
	}
	f8 = an + 16
	f9 = f5 + 16
	oB = f6
io:
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(f8))))
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(f9))))
	if oC == oD {
		goto ip
	}
	gb = oC - oD
bA:
	if gb == 0 {
		goto bx
	}
	goto in
ip:
	ga = 1
	oE = oB - ga
	if oE != 0 {
		f8 = f8 + ga
		f9 = f9 + ga
		oB = oE
		goto io
	}
	gb = f7
	goto bA
ik:
	bg = *(*int32)(unsafe.Add(a, _consts[151]))
	cC = *(*int32)(unsafe.Add(a, uint32(bg)+64))
	*(*int32)(unsafe.Add(a, uint32(bg)+64)) = cC + 1
	gc = *(*int32)(unsafe.Add(a, _consts[152]))
	if uint32(cC) < uint32(gc) {
		goto iq
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = gc << 2
	F7 = *(*int32)(unsafe.Add(a, uint32(bg)+68))
	oG = Fn9491(m, F7, gc*112)
	a = m.M
	F8 = m.ExcPending
	if F8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bg)+68)) = oG
	oH = oG
ir:
	bh = oH + cC*28
	*(*int32)(unsafe.Add(a, uint32(bh)+24)) = 42
	*(*int64)(unsafe.Add(a, uint32(bh)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(bh)+12)) = 4294967295
	F9 = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bh)+20)) = F9
	*(*int32)(unsafe.Add(a, uint32(fY))) = cC
	oI = *(*int32)(unsafe.Add(a, _consts[151]))
	Ga = *(*int32)(unsafe.Add(a, uint32(oI)+68))
	Gb = *(*int32)(unsafe.Add(a, uint32(oI)+64))
	*(*int32)(unsafe.Add(a, uint32(Ga+oy)+8)) = Gb
	goto il
iq:
	F6 = *(*int32)(unsafe.Add(a, uint32(bg)+68))
	oH = F6
	goto ir
hT:
	oO = 4
	goto hU
hW:
	bi = *(*int32)(unsafe.Add(a, _consts[151]))
	cD = *(*int32)(unsafe.Add(a, uint32(bi)+64))
	*(*int32)(unsafe.Add(a, uint32(bi)+64)) = cD + 1
	gf = *(*int32)(unsafe.Add(a, _consts[152]))
	if uint32(cD) < uint32(gf) {
		goto is
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = gf << 2
	Gm = *(*int32)(unsafe.Add(a, uint32(bi)+68))
	oS = Fn9491(m, Gm, gf*112)
	a = m.M
	Gn = m.ExcPending
	if Gn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bi)+68)) = oS
	oT = oS
it:
	oU = 28
	bj = oT + cD*oU
	*(*int32)(unsafe.Add(a, uint32(bj)+24)) = 42
	*(*int64)(unsafe.Add(a, uint32(bj)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(bj)+12)) = 4294967295
	Go = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bj)+20)) = Go
	*(*int32)(unsafe.Add(a, uint32(cp+be<<2))) = cD
	oV = *(*int32)(unsafe.Add(a, _consts[151]))
	Gp = *(*int32)(unsafe.Add(a, uint32(oV)+68))
	Gq = *(*int32)(unsafe.Add(a, uint32(oV)+64))
	*(*int32)(unsafe.Add(a, uint32(Gp+oR*oU)+8)) = Gq
	goto hX
is:
	Gl = *(*int32)(unsafe.Add(a, uint32(bi)+68))
	oT = Gl
	goto it
hE:
	o0 = 4
	goto hF
hA:
	Gx = *(*int32)(unsafe.Add(a, _consts[151]))
	o2 = *(*int32)(unsafe.Add(a, uint32(Gx)+64))
	Gy = 25637616
	Gz = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int32)(unsafe.Add(a, _consts[173])) = Gz - 1
	GA = 671
	*(*uint16)(unsafe.Add(a, uint32(Q)+4)) = uint16(GA)
	GB = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = GB
	GC = Fn11755(m, 25637616, Q+4)
	a = m.M
	GD = m.ExcPending
	if GD != 0 {
		goto a
	}
	GE = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	*(*int32)(unsafe.Add(a, _consts[148])) = GE
	bk = *(*int32)(unsafe.Add(a, _consts[151]))
	gh = *(*int32)(unsafe.Add(a, uint32(bk)+64))
	*(*int32)(unsafe.Add(a, uint32(bk)+64)) = gh + 1
	gi = *(*int32)(unsafe.Add(a, _consts[152]))
	if uint32(gh) < uint32(gi) {
		goto iu
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = gi << 2
	GG = *(*int32)(unsafe.Add(a, uint32(bk)+68))
	o3 = Fn9491(m, GG, gi*112)
	a = m.M
	GH = m.ExcPending
	if GH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+68)) = o3
	o4 = o3
iv:
	ao = o4 + gh*28
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(ao)+24)) = 33554594
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = -1
	GI = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = am
	GJ = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = GJ
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = GI
	bl = *(*int32)(unsafe.Add(a, _consts[151]))
	gj = *(*int32)(unsafe.Add(a, uint32(bl)+64))
	*(*int32)(unsafe.Add(a, uint32(bl)+64)) = gj + 1
	gk = *(*int32)(unsafe.Add(a, _consts[152]))
	if uint32(gj) < uint32(gk) {
		goto iw
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = gk << 2
	GL = *(*int32)(unsafe.Add(a, uint32(bl)+68))
	o5 = Fn9491(m, GL, gk*112)
	a = m.M
	GM = m.ExcPending
	if GM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+68)) = o5
	o6 = o5
ix:
	cE = o6 + gj*28
	*(*int32)(unsafe.Add(a, uint32(cE)+24)) = 42
	*(*int64)(unsafe.Add(a, uint32(cE)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(cE)+12)) = 4294967295
	GN = 25637769
	GO = int32(*(*uint8)(unsafe.Add(a, _consts[176])))
	GP = 1
	*(*uint8)(unsafe.Add(a, _consts[176])) = uint8(GP)
	GQ = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, uint32(cE)+20)) = GQ
	Fn9888(m, a8)
	a = m.M
	GR = m.ExcPending
	if GR != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, _consts[176])) = uint8(GO)
	aA = *(*int32)(unsafe.Add(a, _consts[151]))
	GS = *(*int32)(unsafe.Add(a, uint32(aA)+100))
	o7 = GS + am<<4
	*(*int32)(unsafe.Add(a, uint32(o7)+8)) = o2 + 2
	cF = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	*(*int32)(unsafe.Add(a, uint32(aA)+64)) = cF + 1
	*(*int32)(unsafe.Add(a, uint32(o7)+12)) = cF
	gl = *(*int32)(unsafe.Add(a, _consts[152]))
	if uint32(cF) < uint32(gl) {
		goto iy
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = gl << 2
	GU = *(*int32)(unsafe.Add(a, uint32(aA)+68))
	o8 = Fn9491(m, GU, gl*112)
	a = m.M
	GV = m.ExcPending
	if GV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+68)) = o8
	o9 = o8
iz:
	pa = 28
	aB = o9 + cF*pa
	*(*int64)(unsafe.Add(a, uint32(aB)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(aB)+12)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(aB)+24)) = 675
	GW = *(*int32)(unsafe.Add(a, _consts[148]))
	GX = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = GX
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = n8
	*(*int32)(unsafe.Add(a, uint32(aB)+20)) = GW
	pb = *(*int32)(unsafe.Add(a, _consts[151]))
	GY = *(*int32)(unsafe.Add(a, uint32(pb)+68))
	pc = GY + o2*pa
	GZ = int32(*(*uint8)(unsafe.Add(a, uint32(pc+52))))
	if GZ == 42 {
		goto iA
	}
	pd = 36
iB:
	G1 = *(*int32)(unsafe.Add(a, uint32(pb)+64))
	*(*int32)(unsafe.Add(a, uint32(pc+pd))) = G1
	*(*int32)(unsafe.Add(a, _consts[167])) = E5
	G2 = 25637616
	G3 = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int32)(unsafe.Add(a, _consts[173])) = G3 - 1
	goto hB
iu:
	GF = *(*int32)(unsafe.Add(a, uint32(bk)+68))
	o4 = GF
	goto iv
iw:
	GK = *(*int32)(unsafe.Add(a, uint32(bl)+68))
	o6 = GK
	goto ix
iy:
	GT = *(*int32)(unsafe.Add(a, uint32(aA)+68))
	o9 = GT
	goto iz
iA:
	pd = 32
	goto iB
L:
	Fn11874(m, 64, 8453545, 0)
	a = m.M
	HF = m.ExcPending
	if HF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dO:
	gn = i
iC:
	gp = *(*int32)(unsafe.Add(a, uint32(gm+12+gn<<2)))
	G8 = *(*int32)(unsafe.Add(a, uint32(gp)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(G8)+8))
	G9 = *(*int32)(unsafe.Add(a, uint32(gp)+12))
	Ha = int32(*(*uint16)(unsafe.Add(a, uint32(G9))))
	if Ha == 64 {
		goto iD
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ab
	Fn11874(m, 64, 8716988, q+16)
	a = m.M
	Hy = m.ExcPending
	if Hy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
iE:
	goto dP
i:
	pK = gn + 1
	HD = *(*int32)(unsafe.Add(a, uint32(gm)+8))
	if uint32(pK) < uint32(HD) {
		gn = pK
		goto iC
	}
	goto iE
iF:
	pI = *(*int32)(unsafe.Add(a, _consts[182]))
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)+8))
	if pJ == 0 {
		goto Y
	}
	gG = pJ - 1
	gH = pI + 12
iG:
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	if gI == l0 {
		goto i
	}
	if gI == 0 {
		goto Y
	}
	HB = int32(*(*uint16)(unsafe.Add(a, uint32(gI))))
	if HB != 538 {
		goto Y
	}
	if gG != 0 {
		gG = gG - 1
		gH = gH + 4
		goto iG
	}
Y:
	Fn11874(m, 64, 8453617, 0)
	a = m.M
	HC = m.ExcPending
	if HC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	Fn11874(m, 64, 8782050, 0)
	a = m.M
	HA = m.ExcPending
	if HA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
iH:
	Fn11874(m, 64, 8854223, 0)
	a = m.M
	Hz = m.ExcPending
	if Hz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
iD:
	pf = gp + 12
	pg = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if pg == 5 {
		goto iI
	}
	gu = pg
iJ:
	if gu == 8 {
		goto iK
	}
	pw = gu
iL:
	if pw != 12 {
		goto bC
	}
	px = ab + 16
	py = 8544909
	if px == py {
		goto iM
	}
	gz = px
	gA = py
	pz = 12
iN:
	Hq = int32(*(*uint8)(unsafe.Add(a, uint32(gz))))
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(Hq)+uint32(_consts[175]))))
	Hr = int32(*(*uint8)(unsafe.Add(a, uint32(gA))))
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(Hr)+uint32(_consts[175]))))
	if pA == pB {
		goto iO
	}
	gC = pA - pB
bD:
	if gC != 0 {
		goto bC
	}
	gD = *(*int32)(unsafe.Add(a, _consts[182]))
	pD = *(*int32)(unsafe.Add(a, uint32(gD)+8))
	if pD == 0 {
		goto L
	}
	pE = *(*int32)(unsafe.Add(a, uint32(gD)+12))
	if l0 != pE {
		goto iP
	}
iQ:
	Ht = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if Ht != 0 {
		goto iH
	}
	Fn9871(m, q+32, pf, 0)
	a = m.M
	Hu = m.ExcPending
	if Hu != 0 {
		goto a
	}
	Hv = int32(*(*uint8)(unsafe.Add(a, uint32(q)+40)))
	if Hv != 4 {
		goto bB
	}
	pG = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if 2 <= uint32(pG) {
		goto bB
	}
	if pG != 1 {
		goto i
	}
	pH = *(*int32)(unsafe.Add(a, _consts[151]))
	Hw = *(*int32)(unsafe.Add(a, uint32(pH)+4))
	*(*int32)(unsafe.Add(a, uint32(pH)+4)) = Hw | -2147483648
	goto i
iI:
	ph = ab + 16
	pi = 8534046
	if ph == pi {
		goto iR
	}
	gq = ph
	gr = pi
	pj = 5
iS:
	Hb = int32(*(*uint8)(unsafe.Add(a, uint32(gq))))
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(Hb)+uint32(_consts[175]))))
	Hc = int32(*(*uint8)(unsafe.Add(a, uint32(gr))))
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(Hc)+uint32(_consts[175]))))
	if pk == pl {
		goto iT
	}
	gt = pk - pl
bE:
	if gt == 0 {
		goto iU
	}
	Hm = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	gu = Hm
	goto iJ
iR:
	gt = 0
	goto bE
iV:
	gt = 0
	goto bE
iT:
	gs = 1
	pm = pj - gs
	if pm != 0 {
		gq = gq + gs
		gr = gr + gs
		pj = pm
		goto iS
	}
	goto iV
iU:
	Fn9871(m, q+32, pf, 0)
	a = m.M
	Hd = m.ExcPending
	if Hd != 0 {
		goto a
	}
	He = int32(*(*uint8)(unsafe.Add(a, uint32(q)+40)))
	if He == 4 {
		goto iW
	}
	Hg = Fn11642(m, q+32, 0)
	a = m.M
	Hh = m.ExcPending
	if Hh != 0 {
		goto a
	}
	pn = Hg
iX:
	*(*int32)(unsafe.Add(a, _consts[150])) = pn
	Hi = int32(*(*uint8)(unsafe.Add(a, uint32(q)+41)))
	if Hi == 0 {
		goto i
	}
	po = *(*int32)(unsafe.Add(a, uint32(q)+32))
	Hj = *(*int32)(unsafe.Add(a, uint32(po)))
	pp = Hj - 1
	*(*int32)(unsafe.Add(a, uint32(po))) = pp
	if pp != 0 {
		goto i
	}
	Hk = *(*int32)(unsafe.Add(a, uint32(q)+32))
	Fn11804(m, Hk)
	a = m.M
	Hl = m.ExcPending
	if Hl != 0 {
		goto a
	}
	goto i
iW:
	Hf = *(*int32)(unsafe.Add(a, uint32(q)+32))
	pn = Hf
	goto iX
bC:
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	Fn11872(m, 128, 9269930, q)
	a = m.M
	Hx = m.ExcPending
	if Hx != 0 {
		goto a
	}
	goto i
iK:
	pq = ab + 16
	pr = 8763725
	if pq == pr {
		goto iY
	}
	gv = pq
	gw = pr
	ps = 8
iZ:
	Hn = int32(*(*uint8)(unsafe.Add(a, uint32(gv))))
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(Hn)+uint32(_consts[175]))))
	Ho = int32(*(*uint8)(unsafe.Add(a, uint32(gw))))
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(Ho)+uint32(_consts[175]))))
	if pt == pu {
		goto i0
	}
	gy = pt - pu
bF:
	if gy == 0 {
		goto iF
	}
	Hp = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	pw = Hp
	goto iL
iY:
	gy = 0
	goto bF
i1:
	gy = 0
	goto bF
i0:
	gx = 1
	pv = ps - gx
	if pv != 0 {
		gv = gv + gx
		gw = gw + gx
		ps = pv
		goto iZ
	}
	goto i1
iM:
	gC = 0
	goto bD
i2:
	gC = 0
	goto bD
iO:
	gB = 1
	pC = pz - gB
	if pC != 0 {
		gz = gz + gB
		gA = gA + gB
		pz = pC
		goto iN
	}
	goto i2
iP:
	cG = pD - 1
	gE = pE
	gF = gD + 16
i3:
	if gE != 0 {
		goto i4
	}
	if cG == 0 {
		goto L
	}
i5:
	pF = *(*int32)(unsafe.Add(a, uint32(gF)))
	if l0 != pF {
		cG = cG - 1
		gE = pF
		gF = gF + 4
		goto i3
	}
	goto iQ
i4:
	Hs = int32(*(*uint16)(unsafe.Add(a, uint32(gE))))
	if Hs != 538 {
		goto L
	}
	if cG != 0 {
		goto i5
	}
	goto L
dQ:
	Fn9888(m, pe)
	a = m.M
	HE = m.ExcPending
	if HE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[150])) = G6
	goto dR
i6:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = S
	Fn11874(m, 64, 8784372, j+16)
	a = m.M
	Iv = m.ExcPending
	if Iv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i7:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	Fn11874(m, 64, 8784326, j)
	a = m.M
	Iu = m.ExcPending
	if Iu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dM:
	gJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	HK = *(*int32)(unsafe.Add(a, uint32(gJ)+8))
	HL = *(*int32)(unsafe.Add(a, _consts[161]))
	S = m.T0[HL].(func(*base.Module, int32) int32)(m, HK)
	a = m.M
	HM = m.ExcPending
	if HM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(gJ)+8)) = S
	HN = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if HN&64 != 0 {
		goto i8
	}
i9:
	aC = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+80)) = aC
	HP = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+4)))
	if HP&64 != 0 {
		goto ja
	}
	HQ = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = HQ + 1
	pM = 262
jb:
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = pM
	HR = Fn9668(m, j+80)
	a = m.M
	HS = m.ExcPending
	if HS != 0 {
		goto a
	}
	pN = 1
	gK = *(*int32)(unsafe.Add(a, uint32(R)+152))
	if gK == 0 {
		gN = pN
		goto bG
	}
	HT = *(*int32)(unsafe.Add(a, uint32(R)+140))
	gL = HT << 1 & 8
	gM = 24
	HU = *(*int32)(unsafe.Add(a, uint32(R)+148))
	cH = HU + ((gM-gL)*gK + gL) - gM
	pO = gK
jc:
	HV = int32(*(*uint8)(unsafe.Add(a, uint32(cH+8))))
	if HV != 0 {
		goto jd
	}
je:
	pQ = pO - 1
	if pQ != 0 {
		cH = cH + (gL - gM)
		pO = pQ
		goto jc
	}
	gN = pN
bG:
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = gN
	H0 = Fn9668(m, j - -64)
	a = m.M
	H1 = m.ExcPending
	if H1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = S
	H2 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if H2&64 != 0 {
		goto jf
	}
	H3 = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = H3 + 1
	pR = 262
jg:
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = pR
	H4 = Fn9668(m, j+48)
	a = m.M
	H5 = m.ExcPending
	if H5 != 0 {
		goto a
	}
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	pS = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = pS
	pT = *(*int32)(unsafe.Add(a, uint32(R)+308))
	if gO != 0 {
		goto jh
	}
	pU = pT
ji:
	if pU != 0 {
		goto i7
	}
	if gO != 0 {
		goto jj
	}
	pV = 1
jk:
	if pV == 0 {
		goto i6
	}
	H6 = Fn9677(m, 1028, HR, H0, H4, gO)
	a = m.M
	H7 = m.ExcPending
	if H7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = H6
	pW = 0
	Fn9871(m, j+24, j+44, pW)
	a = m.M
	H8 = m.ExcPending
	if H8 != 0 {
		goto a
	}
	pX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if pX == 0 {
		gP = pW
		goto bH
	}
	bm = *(*int32)(unsafe.Add(a, uint32(pX)+8))
	H9 = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+4)))
	if H9&64 != 0 {
		gP = bm
		goto bH
	}
	Ia = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = Ia + 1
	gP = bm
bH:
	ac = Fn9649(m, R, S, j+24, 1, gP)
	a = m.M
	Ib = m.ExcPending
	if Ib != 0 {
		goto a
	}
	Ic = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = Ic | 64
	Id = *(*int32)(unsafe.Add(a, uint32(j)+44))
	Fn9690(m, Id)
	a = m.M
	Ie = m.ExcPending
	if Ie != 0 {
		goto a
	}
	pY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if pY == 0 {
		goto bI
	}
	pZ = ac + 20
	p0 = 0
	Fn9889(m, pZ, pY, p0, 16, p0)
	a = m.M
	If = m.ExcPending
	if If != 0 {
		goto a
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	p1 = 10
	if gQ == 0 {
		goto bJ
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(gQ)+20))
	if p2 == 0 {
		goto bJ
	}
	Ig = *(*int32)(unsafe.Add(a, uint32(gQ)+16))
	cI = Ig
	p3 = p2 << 4
jl:
	Ih = int32(*(*uint8)(unsafe.Add(a, uint32(cI+8))))
	if Ih == 0 {
		goto Z
	}
	gR = *(*int32)(unsafe.Add(a, uint32(cI)))
	Ii = *(*int32)(unsafe.Add(a, uint32(gR)+20))
	if Ii != 0 {
		goto Z
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(gR)+4))
	Ij = *(*int32)(unsafe.Add(a, uint32(p4)+12))
	if Ij != p1 {
		goto Z
	}
	Ik = Fn28009(m, p4+16, 8914330, p1)
	a = m.M
	if Ik == 0 {
		p7 = gR
		goto jm
	}
Z:
	p5 = 16
	p6 = p3 - p5
	if p6 != 0 {
		cI = cI + p5
		p3 = p6
		goto jl
	}
bJ:
	p7 = 0
jm:
	if p7 != 0 {
		goto jn
	}
jo:
	gS = *(*int32)(unsafe.Add(a, uint32(pZ)))
	p8 = 8
	if gS == 0 {
		goto bK
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(gS)+20))
	if p9 == 0 {
		goto bK
	}
	Im = *(*int32)(unsafe.Add(a, uint32(gS)+16))
	cJ = Im
	qa = p9 << 4
jp:
	In = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+8))))
	if In == 0 {
		goto aa
	}
	gT = *(*int32)(unsafe.Add(a, uint32(cJ)))
	Io = *(*int32)(unsafe.Add(a, uint32(gT)+20))
	if Io != 0 {
		goto aa
	}
	qb = *(*int32)(unsafe.Add(a, uint32(gT)+4))
	Ip = *(*int32)(unsafe.Add(a, uint32(qb)+12))
	if Ip != p8 {
		goto aa
	}
	Iq = Fn28009(m, qb+16, 8868765, p8)
	a = m.M
	if Iq == 0 {
		qe = gT
		goto jq
	}
aa:
	qc = 16
	qd = qa - qc
	if qd != 0 {
		cJ = cJ + qc
		qa = qd
		goto jp
	}
bK:
	qe = 0
jq:
	if qe == 0 {
		goto bI
	}
	Ir = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = Ir | 268435456
	Is = *(*int32)(unsafe.Add(a, uint32(R)+16))
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = Is&-16781313 | 16777216
bI:
	m.G0 = j + 96
	goto b
i8:
	HO = 0
	*(*uint8)(unsafe.Add(a, uint32(gJ)+17)) = uint8(HO)
	goto i9
ja:
	pM = 6
	goto jb
jr:
	HX = *(*int32)(unsafe.Add(a, uint32(pP)))
	HY = *(*int32)(unsafe.Add(a, uint32(HX)+20))
	HZ = *(*int32)(unsafe.Add(a, uint32(HY)+8))
	gN = HZ + 1
	goto bG
jd:
	pP = *(*int32)(unsafe.Add(a, uint32(cH)))
	HW = int32(*(*uint8)(unsafe.Add(a, uint32(pP)+12)))
	if HW&64 != 0 {
		goto jr
	}
	goto je
jf:
	pR = 6
	goto jg
jh:
	pU = pS
	goto ji
jj:
	pV = pT
	goto jk
jn:
	Il = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = Il | 2048
	goto jo
dL:
	qi = 36
	if aD&qi != qi {
		goto js
	}
	Fn11874(m, 64, 8788991, 0)
	a = m.M
	JF = m.ExcPending
	if JF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
js:
	qj = *(*int32)(unsafe.Add(a, uint32(qf)+8))
	if qh&1 != 0 {
		goto jt
	}
	qk = aD
ju:
	if qj != 0 {
		goto jv
	}
jw:
	m.G0 = b + 192
	goto b
jx:
	Fn11874(m, 64, 8718418, 0)
	a = m.M
	JE = m.ExcPending
	if JE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
jy:
	Fn11874(m, 64, 8788693, 0)
	a = m.M
	JD = m.ExcPending
	if JD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
jz:
	Fn11874(m, 64, 8493248, 0)
	a = m.M
	JC = m.ExcPending
	if JC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
jt:
	if aD&32 != 0 {
		goto jx
	}
	if aD&6 != 0 {
		goto jy
	}
	if aD&64 != 0 {
		goto jz
	}
	qk = aD | 64
	goto ju
jA:
	JA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = JA
	Fn11874(m, 64, 8401820, b+32)
	a = m.M
	JB = m.ExcPending
	if JB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
jB:
	Jy = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Jy
	Fn11874(m, 64, 8812833, b+16)
	a = m.M
	Jz = m.ExcPending
	if Jz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
jC:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ad | 2
	tQ = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = tQ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = tQ
	Jv = Fn9853(m, b+56, 0)
	a = m.M
	Jw = m.ExcPending
	if Jw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qI
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Jv
	Fn11874(m, 64, 8781642, b+48)
	a = m.M
	Jx = m.ExcPending
	if Jx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
jD:
	Jt = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Jt
	Fn11874(m, 64, 9033656, b+96)
	a = m.M
	Ju = m.ExcPending
	if Ju != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
jE:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bE
	Jp = Fn9853(m, b+136, 0)
	a = m.M
	Jq = m.ExcPending
	if Jq != 0 {
		goto a
	}
	Jr = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Jp
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Jr
	Fn11874(m, 64, 9037316, b+112)
	a = m.M
	Js = m.ExcPending
	if Js != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
jv:
	ql = x + 88
	T = qk
	gV = i
jF:
	cK = *(*int32)(unsafe.Add(a, uint32(qf+12+gV<<2)))
	ap = *(*int32)(unsafe.Add(a, uint32(cK)+20))
	qm = *(*int32)(unsafe.Add(a, uint32(cK)+16))
	gW = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	Ix = *(*int32)(unsafe.Add(a, uint32(gW)+8))
	Iy = *(*int32)(unsafe.Add(a, _consts[161]))
	l = m.T0[Iy].(func(*base.Module, int32) int32)(m, Ix)
	a = m.M
	Iz = m.ExcPending
	if Iz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(gW)+8)) = l
	IA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if IA&64 != 0 {
		goto jG
	}
jH:
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	IC = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if IC&1 == 0 {
		goto jI
	}
	IM = 25637760
	IN = *(*int32)(unsafe.Add(a, _consts[183]))
	*(*int32)(unsafe.Add(a, _consts[183])) = l
	if ap != 0 {
		goto jJ
	}
	Fn11874(m, 64, 8549444, 0)
	a = m.M
	IO = m.ExcPending
	if IO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
jK:
	goto jw
jG:
	IB = 0
	*(*uint8)(unsafe.Add(a, uint32(gW)+17)) = uint8(IB)
	goto jH
ab:
	if T&64 != 0 {
		goto jL
	}
jM:
	qz = 0
	if gU == qz {
		goto jN
	}
	Fn9890(m, b+168, gU, 0, b+184)
	a = m.M
	IV = m.ExcPending
	if IV != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bE
	qA = base.I32_wrap_i64(int64(uint64(bE) >> 32))
	if qA&151552 != 0 {
		goto jE
	}
	ad = qA
	iy = bE
jO:
	if qm == 0 {
		g7 = qz
		goto bL
	}
	bn = *(*int32)(unsafe.Add(a, uint32(qm)+8))
	IW = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+4)))
	if IW&64 != 0 {
		g7 = bn
		goto bL
	}
	IX = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = IX + 1
	g7 = bn
bL:
	qB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if qB == 0 {
		goto jP
	}
	g8 = qB
jQ:
	g9 = *(*int32)(unsafe.Add(a, uint32(ql)+16))
	I0 = *(*int32)(unsafe.Add(a, uint32(ql)+12))
	qC = *(*int32)(unsafe.Add(a, uint32(g9+(I0|g8)<<2)))
	if qC == -1 {
		goto jR
	}
	ha = qC + g9
	qD = *(*int32)(unsafe.Add(a, uint32(ha)+20))
	if qD == l {
		hc = ha
		goto bM
	}
	cN = ha
	cO = qD
jS:
	I1 = *(*int32)(unsafe.Add(a, uint32(cN)+16))
	if I1 != g8 {
		goto ac
	}
	if cO == 0 {
		goto ac
	}
	qE = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	I2 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if qE != I2 {
		goto ac
	}
	I3 = Fn28009(m, cO+16, l+16, qE)
	a = m.M
	if I3 == 0 {
		hc = cN
		goto bM
	}
ac:
	qF = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	if qF == -1 {
		goto jT
	}
	hb = qF + g9
	qG = *(*int32)(unsafe.Add(a, uint32(hb)+20))
	if qG != l {
		cN = hb
		cO = qG
		goto jS
	}
	hc = hb
bM:
	hd = hc
bN:
	if hd != 0 {
		goto jD
	}
	qH = cK + 12
	I4 = *(*int32)(unsafe.Add(a, uint32(qH)))
	if I4 != 0 {
		goto jU
	}
	qO = 0
	if cM|base.B2i32(ad&33554431 != qO) == qO {
		goto jV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
y:
	Jf = *(*int32)(unsafe.Add(a, uint32(x)+16))
	qP = 128
	hg = int32(uint32(Jf)>>9)&qP | cL
	if hg&qP != 0 {
		goto jW
	}
jX:
	Oe = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Oe
	bo = Fn9635(m, x, l, b+168, hg, g7, b+8)
	a = m.M
	Jg = m.ExcPending
	if Jg != 0 {
		goto a
	}
	if cM != 0 {
		goto jY
	}
jZ:
	if qg == 0 {
		goto bO
	}
	qQ = 0
	Fn9889(m, bo+16, qg, qQ, 8, qQ)
	a = m.M
	Ji = m.ExcPending
	if Ji != 0 {
		goto a
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	qR = 8
	if hh == 0 {
		goto bP
	}
	qS = *(*int32)(unsafe.Add(a, uint32(hh)+20))
	if qS == 0 {
		goto bP
	}
	Jj = *(*int32)(unsafe.Add(a, uint32(hh)+16))
	cP = Jj
	qT = qS << 4
j0:
	Jk = int32(*(*uint8)(unsafe.Add(a, uint32(cP+8))))
	if Jk == 0 {
		goto ad
	}
	hi = *(*int32)(unsafe.Add(a, uint32(cP)))
	Jl = *(*int32)(unsafe.Add(a, uint32(hi)+20))
	if Jl != 0 {
		goto ad
	}
	qU = *(*int32)(unsafe.Add(a, uint32(hi)+4))
	Jm = *(*int32)(unsafe.Add(a, uint32(qU)+12))
	if Jm != qR {
		goto ad
	}
	Jn = Fn28009(m, qU+16, 8868765, qR)
	a = m.M
	if Jn == 0 {
		qX = hi
		goto j1
	}
ad:
	qV = 16
	qW = qT - qV
	if qW != 0 {
		cP = cP + qV
		qT = qW
		goto j0
	}
bP:
	qX = 0
j1:
	if qX == 0 {
		goto bO
	}
	Jo = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = Jo | 268435456
bO:
	*(*int32)(unsafe.Add(a, _consts[183])) = g6
	qY = gV + 1
	if qY != qj {
		T = hg
		gV = qY
		goto jF
	}
	goto jK
ae:
	IS = 25637760
	IT = *(*int32)(unsafe.Add(a, _consts[183]))
	*(*int32)(unsafe.Add(a, _consts[183])) = l
	cL = g5
	g6 = IT
	cM = 1
	goto ab
j2:
	IP = 25637760
	IQ = *(*int32)(unsafe.Add(a, _consts[183]))
	*(*int32)(unsafe.Add(a, _consts[183])) = l
	if T&64 == 0 {
		goto j3
	}
	Fn11874(m, 64, 8493551, 0)
	a = m.M
	IR = m.ExcPending
	if IR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
jI:
	if ap == 0 {
		goto j2
	}
	ID = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if ID == 0 {
		goto j4
	}
	gX = 0
	qn = 1
j5:
	gY = ap + 12 + gX<<2
	gZ = gX
j6:
	qo = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = *(*int32)(unsafe.Add(a, uint32(qo)+32))
	if g0 != 0 {
		goto j7
	}
j8:
	qw = gZ + 1
	IK = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if uint32(qw) < uint32(IK) {
		gY = gY + 4
		gZ = qw
		goto j6
	}
	if qn&1 != 0 {
		goto j9
	}
	qx = T
ka:
	g5 = qx
	goto ae
j4:
	g5 = T | 512
	goto ae
kb:
	g5 = T
	goto ae
bQ:
	qy = gZ + 1
	IL = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if uint32(qy) < uint32(IL) {
		gX = qy
		qn = 0
		goto j5
	}
	goto kb
j7:
	qp = *(*int32)(unsafe.Add(a, uint32(qo)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g0
	IE = *(*int32)(unsafe.Add(a, uint32(qp)+12))
	if IE != 3 {
		goto bR
	}
	qq = qp + 16
	qr = 8483396
	if qq == qr {
		goto kc
	}
	g1 = qq
	g2 = qr
	qs = 3
kd:
	IF = int32(*(*uint8)(unsafe.Add(a, uint32(g1))))
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(IF)+uint32(_consts[175]))))
	IG = int32(*(*uint8)(unsafe.Add(a, uint32(g2))))
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(IG)+uint32(_consts[175]))))
	if qt == qu {
		goto ke
	}
	g4 = qt - qu
bS:
	if g4 != 0 {
		goto bR
	}
	IH = int32(*(*uint16)(unsafe.Add(a, uint32(g0))))
	if IH == 287 {
		goto bQ
	}
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = l
	Fn9902(m, b+184, b+168)
	a = m.M
	II = m.ExcPending
	if II != 0 {
		goto a
	}
	IJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	if IJ != 0 {
		goto bQ
	}
	goto j8
kc:
	g4 = 0
	goto bS
kf:
	g4 = 0
	goto bS
ke:
	g3 = 1
	qv = qs - g3
	if qv != 0 {
		g1 = g1 + g3
		g2 = g2 + g3
		qs = qv
		goto kd
	}
	goto kf
j9:
	qx = T | 512
	goto ka
jJ:
	cL = T | 512
	g6 = IN
	cM = 1
	goto ab
j3:
	cL = T
	g6 = IQ
	cM = 0
	goto ab
jL:
	IU = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = IU | 16
	goto jM
jN:
	ad = 0
	iy = 0
	goto jO
jP:
	IY = Fn11774(m, l)
	a = m.M
	IZ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	g8 = IZ
	goto jQ
jR:
	hd = 0
	goto bN
jT:
	hd = 0
	goto bN
jU:
	Fn9871(m, b+168, qH, 0)
	a = m.M
	I5 = m.ExcPending
	if I5 != 0 {
		goto a
	}
	if ad&33554431 == 0 {
		goto y
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	if he == 11 {
		goto y
	}
	if int32(uint32(ad)>>(uint(he)%32))&1 != 0 {
		goto y
	}
	if ad&32 == 0 {
		goto bT
	}
	if he != 4 {
		goto bT
	}
	Fn11643(m, b+168)
	a = m.M
	I6 = m.ExcPending
	if I6 != 0 {
		goto a
	}
	goto y
bT:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iy
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iy
	qI = Fn9853(m, b+88, 0)
	a = m.M
	I7 = m.ExcPending
	if I7 != 0 {
		goto a
	}
	if ad&524288 == 0 {
		goto kg
	}
kh:
	hf = b + 168
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(hf)+8)))
	if qJ == 10 {
		goto ki
	}
	qL = hf
	qM = qJ
kj:
	switch qM&255 - 2 {
	case 0:
		goto kk
	case 1:
		goto kl
	case 2:
		goto km
	case 3:
		goto kn
	case 4:
		goto ko
	case 5:
		goto kp
	case 6:
		goto kq
	case 7:
		goto kr
	case 8, 9, 13, 15:
		goto ks
	case 10:
		goto kt
	case 11:
		goto ku
	case 12:
		goto kv
	case 14:
		goto kw
	case 16:
		goto kx
	case 17:
		goto ky
	default:
		qN = 8710982
	}
kz:
	u = qN
c:
	Jd = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = qI
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Jd
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	Fn11874(m, 64, 9037143, b - -64)
	a = m.M
	Je = m.ExcPending
	if Je != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
kg:
	I8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	if I8 == 1 {
		goto jC
	}
	goto kh
kx:
	qN = 8705109
	goto kz
kl:
	u = 8780740
	goto c
kk:
	u = 8800673
	goto c
ks:
	base.Wasm_trap_unreachable()
	for {
	}
ky:
	u = 8493992
	goto c
kw:
	u = 8896023
	goto c
kv:
	u = 8891287
	goto c
kp:
	u = 8414685
	goto c
ku:
	u = 8839066
	goto c
kt:
	u = 8839331
	goto c
kr:
	u = 8869551
	goto c
ko:
	u = 8758555
	goto c
kn:
	u = 8494133
	goto c
km:
	u = 8459864
	goto c
kq:
	Ja = *(*int32)(unsafe.Add(a, uint32(qL)))
	Jb = *(*int32)(unsafe.Add(a, uint32(Ja)+16))
	Jc = *(*int32)(unsafe.Add(a, uint32(Jb)+4))
	u = Jc + 16
	goto c
ki:
	qK = *(*int32)(unsafe.Add(a, uint32(hf)))
	I9 = int32(*(*uint8)(unsafe.Add(a, uint32(qK)+16)))
	qL = qK + 8
	qM = I9
	goto kj
jV:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 1
	goto y
jW:
	if ad&33554431 == 0 {
		goto jB
	}
	if cL&16 != 0 {
		goto jA
	}
	goto jX
jY:
	Fn9903(m, bo, l, gU, ap)
	a = m.M
	Jh = m.ExcPending
	if Jh != 0 {
		goto a
	}
	goto jZ
bU:
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = iz
	*(*int64)(unsafe.Add(a, uint32(f)+104)) = iz
	Kf = Fn9853(m, f+40, 0)
	a = m.M
	Kg = m.ExcPending
	if Kg != 0 {
		goto a
	}
	ht = f + 88
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(ht)+8)))
	if rp == 10 {
		goto kA
	}
	rr = ht
	rs = rp
kB:
	switch rs&255 - 2 {
	case 0, 1, 16:
		goto kC
	case 2:
		goto kD
	case 3:
		goto kE
	case 4:
		goto kF
	case 5:
		goto kG
	case 6:
		goto kH
	case 7:
		goto kI
	case 8, 9, 13, 15:
		goto kJ
	case 10:
		goto kK
	case 11:
		goto kL
	case 12:
		goto kM
	case 14:
		goto kN
	case 17:
		goto kO
	default:
		rt = 8710982
	}
kP:
	B = rt
d:
	Kl = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = Kf
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aE
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = Kl
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = B
	Fn11874(m, 64, 9036962, f+16)
	a = m.M
	Km = m.ExcPending
	if Km != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
kQ:
	Kd = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(f))) = Kd
	Fn11874(m, 64, 8544108, f)
	a = m.M
	Ke = m.ExcPending
	if Ke != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
kR:
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = bF
	*(*int64)(unsafe.Add(a, uint32(f)+88)) = bF
	J9 = Fn9853(m, f+72, 0)
	a = m.M
	Ka = m.ExcPending
	if Ka != 0 {
		goto a
	}
	Kb = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = J9
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = aE
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = Kb
	Fn11874(m, 64, 9037271, f+48)
	a = m.M
	Kc = m.ExcPending
	if Kc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dJ:
	ae = *(*int32)(unsafe.Add(a, _consts[165]))
	q4 = 36
	hj = qZ + 12
	q5 = q3
kS:
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	q6 = *(*int32)(unsafe.Add(a, uint32(hk)+16))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+8))
	JJ = *(*int32)(unsafe.Add(a, uint32(hl)+8))
	JK = *(*int32)(unsafe.Add(a, _consts[161]))
	aE = m.T0[JK].(func(*base.Module, int32) int32)(m, JJ)
	a = m.M
	JL = m.ExcPending
	if JL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(hl)+8)) = aE
	JM = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+4)))
	if JM&64 != 0 {
		goto kT
	}
kU:
	hm = 0
	if q6 == hm {
		hn = hm
		goto bV
	}
	bp = *(*int32)(unsafe.Add(a, uint32(q6)+8))
	JO = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+4)))
	if JO&64 != 0 {
		hn = bp
		goto bV
	}
	JP = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = JP + 1
	hn = bp
bV:
	tR = 0
	*(*int64)(unsafe.Add(a, uint32(f)+80)) = tR
	if q2 != 0 {
		goto kV
	}
	cQ = hm
	iz = tR
kW:
	if base.B2i32(q0&q4 != q4) == 0 {
		goto kQ
	}
	Fn9871(m, f+88, hk+12, 0)
	a = m.M
	JR = m.ExcPending
	if JR != 0 {
		goto a
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(f)+96)))
	if ho == 11 {
		goto af
	}
	if cQ&33554431 == 0 {
		goto af
	}
	if int32(uint32(cQ)>>(uint(ho)%32))&1 != 0 {
		goto af
	}
	if ho != 4 {
		goto bU
	}
	if cQ&32 == 0 {
		goto bU
	}
	Fn11643(m, f+88)
	a = m.M
	JS = m.ExcPending
	if JS != 0 {
		goto a
	}
af:
	Of = *(*int64)(unsafe.Add(a, uint32(f)+80))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = Of
	aF = Fn9648(m, ae, aE, f+88, q0, hn, f+8)
	a = m.M
	JT = m.ExcPending
	if JT != 0 {
		goto a
	}
	if q1 == 0 {
		goto bW
	}
	q8 = aF + 20
	q9 = 0
	Fn9889(m, q8, q1, q9, 16, q9)
	a = m.M
	JU = m.ExcPending
	if JU != 0 {
		goto a
	}
	hp = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	ra = 10
	if hp == 0 {
		goto bX
	}
	rb = *(*int32)(unsafe.Add(a, uint32(hp)+20))
	if rb == 0 {
		goto bX
	}
	JV = *(*int32)(unsafe.Add(a, uint32(hp)+16))
	cR = JV
	rc = rb << 4
kX:
	JW = int32(*(*uint8)(unsafe.Add(a, uint32(cR+8))))
	if JW == 0 {
		goto ag
	}
	hq = *(*int32)(unsafe.Add(a, uint32(cR)))
	JX = *(*int32)(unsafe.Add(a, uint32(hq)+20))
	if JX != 0 {
		goto ag
	}
	rd = *(*int32)(unsafe.Add(a, uint32(hq)+4))
	JY = *(*int32)(unsafe.Add(a, uint32(rd)+12))
	if JY != ra {
		goto ag
	}
	JZ = Fn28009(m, rd+16, 8914330, ra)
	a = m.M
	if JZ == 0 {
		rg = hq
		goto kY
	}
ag:
	re = 16
	rf = rc - re
	if rf != 0 {
		cR = cR + re
		rc = rf
		goto kX
	}
bX:
	rg = 0
kY:
	if rg != 0 {
		goto kZ
	}
k0:
	hr = *(*int32)(unsafe.Add(a, uint32(q8)))
	rh = 8
	if hr == 0 {
		goto bY
	}
	ri = *(*int32)(unsafe.Add(a, uint32(hr)+20))
	if ri == 0 {
		goto bY
	}
	J2 = *(*int32)(unsafe.Add(a, uint32(hr)+16))
	cS = J2
	rj = ri << 4
k1:
	J3 = int32(*(*uint8)(unsafe.Add(a, uint32(cS+8))))
	if J3 == 0 {
		goto ah
	}
	hs = *(*int32)(unsafe.Add(a, uint32(cS)))
	J4 = *(*int32)(unsafe.Add(a, uint32(hs)+20))
	if J4 != 0 {
		goto ah
	}
	rk = *(*int32)(unsafe.Add(a, uint32(hs)+4))
	J5 = *(*int32)(unsafe.Add(a, uint32(rk)+12))
	if J5 != rh {
		goto ah
	}
	J6 = Fn28009(m, rk+16, 8868765, rh)
	a = m.M
	if J6 == 0 {
		rn = hs
		goto k2
	}
ah:
	rl = 16
	rm = rj - rl
	if rm != 0 {
		cS = cS + rl
		rj = rm
		goto k1
	}
bY:
	rn = 0
k2:
	if rn == 0 {
		goto bW
	}
	J7 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = J7 | 268435456
	J8 = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = J8&-16781313 | 16777216
bW:
	ro = q5 - 1
	if ro != 0 {
		hj = hj + 4
		q5 = ro
		goto kS
	}
	goto dK
kT:
	JN = 0
	*(*uint8)(unsafe.Add(a, uint32(hl)+17)) = uint8(JN)
	goto kU
kV:
	Fn9890(m, f+88, q2, 0, f+104)
	a = m.M
	JQ = m.ExcPending
	if JQ != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(f)+88))
	*(*int64)(unsafe.Add(a, uint32(f)+80)) = bF
	q7 = base.I32_wrap_i64(int64(uint64(bF) >> 32))
	if q7&151552 != 0 {
		goto kR
	}
	cQ = q7
	iz = bF
	goto kW
kZ:
	J0 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = J0 | 2048
	J1 = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = J1&-16781313 | 16777216
	goto k0
kC:
	rt = 8705109
	goto kP
kJ:
	base.Wasm_trap_unreachable()
	for {
	}
kO:
	B = 8493992
	goto d
kN:
	B = 8896023
	goto d
kM:
	B = 8891287
	goto d
kG:
	B = 8414685
	goto d
kL:
	B = 8839066
	goto d
kK:
	B = 8839331
	goto d
kI:
	B = 8869551
	goto d
kF:
	B = 8758555
	goto d
kE:
	B = 8494133
	goto d
kD:
	B = 8459864
	goto d
kH:
	Ki = *(*int32)(unsafe.Add(a, uint32(rr)))
	Kj = *(*int32)(unsafe.Add(a, uint32(Ki)+16))
	Kk = *(*int32)(unsafe.Add(a, uint32(Kj)+4))
	B = Kk + 16
	goto d
kA:
	rq = *(*int32)(unsafe.Add(a, uint32(ht)))
	Kh = int32(*(*uint8)(unsafe.Add(a, uint32(rq)+16)))
	rr = rq + 8
	rs = Kh
	goto kB
k3:
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = 8826284
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = ah
	Fn11874(m, 64, 8898271, p+32)
	a = m.M
	LQ = m.ExcPending
	if LQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dA:
	Fn11874(m, 64, 8556245, 0)
	a = m.M
	LP = m.ExcPending
	if LP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dz:
	Fn11874(m, 64, 8556301, 0)
	a = m.M
	LO = m.ExcPending
	if LO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k4:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 8826284
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	Fn11874(m, 64, 8898271, p)
	a = m.M
	LN = m.ExcPending
	if LN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k5:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = 8826284
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = af
	Fn11874(m, 64, 8898271, p+16)
	a = m.M
	LM = m.ExcPending
	if LM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k6:
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = 8826284
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = U
	Fn11874(m, 64, 8898271, p+48)
	a = m.M
	LL = m.ExcPending
	if LL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k7:
	LJ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = LJ
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = U
	Fn11874(m, 64, 9035666, p - -64)
	a = m.M
	LK = m.ExcPending
	if LK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	hu = cU + 12
	ru = 0
k8:
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	U = *(*int32)(unsafe.Add(a, uint32(hv)+8))
	Ku = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	if Ku&1 != 0 {
		goto k7
	}
	Kv = int32(*(*uint16)(unsafe.Add(a, uint32(hv)+2)))
	if Kv != 0 {
		goto k9
	}
	rF = 0
la:
	rG = Fn9884(m, U, rF)
	a = m.M
	KG = m.ExcPending
	if KG != 0 {
		goto a
	}
	KH = *(*int32)(unsafe.Add(a, uint32(N)+292))
	KI = *(*int32)(unsafe.Add(a, uint32(N)+276))
	*(*int32)(unsafe.Add(a, uint32(KH+KI<<3))) = rG
	KJ = Fn11712(m, rG, 0)
	a = m.M
	KK = m.ExcPending
	if KK != 0 {
		goto a
	}
	rH = *(*int32)(unsafe.Add(a, uint32(N)+276))
	rI = 1
	*(*int32)(unsafe.Add(a, uint32(N)+276)) = rH + rI
	KL = *(*int32)(unsafe.Add(a, uint32(N)+292))
	*(*int32)(unsafe.Add(a, uint32(KL+rH<<3)+4)) = KJ
	rJ = ru + rI
	KM = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	if uint32(rJ) < uint32(KM) {
		hu = hu + 4
		ru = rJ
		goto k8
	}
	goto dw
k9:
	rv = *(*int32)(unsafe.Add(a, uint32(U)+12))
	rw = *(*int32)(unsafe.Add(a, _consts[4]))
	rx = *(*int32)(unsafe.Add(a, uint32(rw)+260))
	hw = *(*int32)(unsafe.Add(a, uint32(rx)+12))
	if rv == hw {
		goto lb
	}
	bq = rv
	hx = rw
lc:
	rz = *(*int32)(unsafe.Add(a, uint32(hx)+264))
	Kz = *(*int32)(unsafe.Add(a, uint32(rz)+12))
	if Kz == bq {
		goto ld
	}
	cV = bq
	rB = hx
le:
	rC = *(*int32)(unsafe.Add(a, uint32(rB)+84))
	KD = *(*int32)(unsafe.Add(a, uint32(rC)+12))
	if KD != cV {
		goto lf
	}
	rD = 16
	KE = Fn11678(m, U+rD, cV, rC+rD, cV)
	a = m.M
	if KE != 0 {
		goto lg
	}
	rE = 3
lh:
	cW = rE
ai:
	if cW != 0 {
		goto k6
	}
	KF = int32(*(*uint16)(unsafe.Add(a, uint32(hv)+2)))
	rF = KF
	goto la
lb:
	ry = 16
	Kw = Fn11678(m, U+ry, hw, rx+ry, hw)
	a = m.M
	if Kw != 0 {
		Kx = *(*int32)(unsafe.Add(a, _consts[4]))
		Ky = *(*int32)(unsafe.Add(a, uint32(U)+12))
		bq = Ky
		hx = Kx
		goto lc
	}
	cW = 1
	goto ai
ld:
	rA = 16
	KA = Fn11678(m, U+rA, bq, rz+rA, bq)
	a = m.M
	if KA != 0 {
		KB = *(*int32)(unsafe.Add(a, _consts[4]))
		KC = *(*int32)(unsafe.Add(a, uint32(U)+12))
		cV = KC
		rB = KB
		goto le
	}
	cW = 2
	goto ai
lf:
	cW = 0
	goto ai
lg:
	rE = 0
	goto lh
dy:
	KP = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	br = Fn9490(m, KP<<2+12)
	a = m.M
	KQ = m.ExcPending
	if KQ != 0 {
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	KR = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(KR)+8))
	KS = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+4)))
	if KS&64 == 0 {
		goto li
	}
lj:
	*(*int32)(unsafe.Add(a, uint32(br))) = c0
	if cZ != 0 {
		goto lk
	}
	rV = 0
ll:
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = rV
	rW = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = rW
	if rW != 0 {
		goto lm
	}
ln:
	sc = *(*int32)(unsafe.Add(a, _consts[165]))
	hG = *(*int32)(unsafe.Add(a, uint32(sc)+300))
	if hG == 0 {
		goto lo
	}
	hH = hG
	sd = -1
lp:
	se = sd + 1
	Ll = *(*int32)(unsafe.Add(a, uint32(hH)))
	if Ll != 0 {
		hH = hH + 4
		sd = se
		goto lp
	}
	sf = se
lq:
	sg = sf << 2
	sh = Fn9491(m, hG, sg+8)
	a = m.M
	Lm = m.ExcPending
	if Lm != 0 {
		goto a
	}
	si = sh + sg
	*(*int32)(unsafe.Add(a, uint32(si))) = br
	*(*int32)(unsafe.Add(a, uint32(si+4))) = 0
	*(*int32)(unsafe.Add(a, uint32(sc)+300)) = sh
	goto dI
li:
	KT = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = KT + 1
	goto lj
lk:
	af = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	KU = int32(*(*uint16)(unsafe.Add(a, uint32(cZ)+2)))
	if KU != 0 {
		goto lr
	}
	rU = 0
ls:
	K5 = Fn9884(m, af, rU)
	a = m.M
	K6 = m.ExcPending
	if K6 != 0 {
		goto a
	}
	rV = K5
	goto ll
lr:
	rK = *(*int32)(unsafe.Add(a, uint32(af)+12))
	rL = *(*int32)(unsafe.Add(a, _consts[4]))
	rM = *(*int32)(unsafe.Add(a, uint32(rL)+260))
	hz = *(*int32)(unsafe.Add(a, uint32(rM)+12))
	if rK == hz {
		goto lt
	}
	bs = rK
	hA = rL
lu:
	rO = *(*int32)(unsafe.Add(a, uint32(hA)+264))
	KY = *(*int32)(unsafe.Add(a, uint32(rO)+12))
	if KY == bs {
		goto lv
	}
	c1 = bs
	rQ = hA
lw:
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+84))
	K2 = *(*int32)(unsafe.Add(a, uint32(rR)+12))
	if K2 != c1 {
		goto lx
	}
	rS = 16
	K3 = Fn11678(m, af+rS, c1, rR+rS, c1)
	a = m.M
	if K3 != 0 {
		goto ly
	}
	rT = 3
lz:
	c2 = rT
aj:
	if c2 != 0 {
		goto k5
	}
	K4 = int32(*(*uint16)(unsafe.Add(a, uint32(cZ)+2)))
	rU = K4
	goto ls
lt:
	rN = 16
	KV = Fn11678(m, af+rN, hz, rM+rN, hz)
	a = m.M
	if KV != 0 {
		KW = *(*int32)(unsafe.Add(a, _consts[4]))
		KX = *(*int32)(unsafe.Add(a, uint32(af)+12))
		bs = KX
		hA = KW
		goto lu
	}
	c2 = 1
	goto aj
lv:
	rP = 16
	KZ = Fn11678(m, af+rP, bs, rO+rP, bs)
	a = m.M
	if KZ != 0 {
		K0 = *(*int32)(unsafe.Add(a, _consts[4]))
		K1 = *(*int32)(unsafe.Add(a, uint32(af)+12))
		c1 = K1
		rQ = K0
		goto lw
	}
	c2 = 2
	goto aj
lx:
	c2 = 0
	goto aj
ly:
	rT = 0
	goto lz
lm:
	rX = 12
	hB = aG + rX
	hC = br + rX
	rY = 0
lA:
	hD = *(*int32)(unsafe.Add(a, uint32(hB)))
	ag = *(*int32)(unsafe.Add(a, uint32(hD)+8))
	K7 = int32(*(*uint16)(unsafe.Add(a, uint32(hD)+2)))
	if K7 != 0 {
		goto lB
	}
	r9 = 0
lC:
	Li = Fn9884(m, ag, r9)
	a = m.M
	Lj = m.ExcPending
	if Lj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(hC))) = Li
	sa = 4
	sb = rY + 1
	Lk = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if uint32(sb) < uint32(Lk) {
		hB = hB + sa
		hC = hC + sa
		rY = sb
		goto lA
	}
	goto ln
lB:
	rZ = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	r0 = *(*int32)(unsafe.Add(a, _consts[4]))
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)+260))
	hE = *(*int32)(unsafe.Add(a, uint32(r1)+12))
	if rZ == hE {
		goto lD
	}
	bt = rZ
	hF = r0
lE:
	r3 = *(*int32)(unsafe.Add(a, uint32(hF)+264))
	Lb = *(*int32)(unsafe.Add(a, uint32(r3)+12))
	if Lb == bt {
		goto lF
	}
	c3 = bt
	r5 = hF
lG:
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)+84))
	Lf = *(*int32)(unsafe.Add(a, uint32(r6)+12))
	if Lf != c3 {
		goto lH
	}
	r7 = 16
	Lg = Fn11678(m, ag+r7, c3, r6+r7, c3)
	a = m.M
	if Lg != 0 {
		goto lI
	}
	r8 = 3
lJ:
	c4 = r8
ak:
	if c4 != 0 {
		goto k4
	}
	Lh = int32(*(*uint16)(unsafe.Add(a, uint32(hD)+2)))
	r9 = Lh
	goto lC
lD:
	r2 = 16
	K8 = Fn11678(m, ag+r2, hE, r1+r2, hE)
	a = m.M
	if K8 != 0 {
		K9 = *(*int32)(unsafe.Add(a, _consts[4]))
		La = *(*int32)(unsafe.Add(a, uint32(ag)+12))
		bt = La
		hF = K9
		goto lE
	}
	c4 = 1
	goto ak
lF:
	r4 = 16
	Lc = Fn11678(m, ag+r4, bt, r3+r4, bt)
	a = m.M
	if Lc != 0 {
		Ld = *(*int32)(unsafe.Add(a, _consts[4]))
		Le = *(*int32)(unsafe.Add(a, uint32(ag)+12))
		c3 = Le
		r5 = Ld
		goto lG
	}
	c4 = 2
	goto ak
lH:
	c4 = 0
	goto ak
lI:
	r8 = 0
	goto lJ
lo:
	sf = 0
	goto lq
dB:
	Lq = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = Lq + 1
	goto dC
dD:
	ah = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	Lr = int32(*(*uint16)(unsafe.Add(a, uint32(c5)+2)))
	if Lr != 0 {
		goto lK
	}
	su = 0
lL:
	LC = Fn9884(m, ah, su)
	a = m.M
	LD = m.ExcPending
	if LD != 0 {
		goto a
	}
	sv = LC
	goto dE
lK:
	sk = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	sl = *(*int32)(unsafe.Add(a, _consts[4]))
	sm = *(*int32)(unsafe.Add(a, uint32(sl)+260))
	hJ = *(*int32)(unsafe.Add(a, uint32(sm)+12))
	if sk == hJ {
		goto lM
	}
	bv = sk
	hK = sl
lN:
	so = *(*int32)(unsafe.Add(a, uint32(hK)+264))
	Lv = *(*int32)(unsafe.Add(a, uint32(so)+12))
	if Lv == bv {
		goto lO
	}
	c7 = bv
	sq = hK
lP:
	sr = *(*int32)(unsafe.Add(a, uint32(sq)+84))
	Lz = *(*int32)(unsafe.Add(a, uint32(sr)+12))
	if Lz != c7 {
		goto lQ
	}
	ss = 16
	LA = Fn11678(m, ah+ss, c7, sr+ss, c7)
	a = m.M
	if LA != 0 {
		goto lR
	}
	st = 3
lS:
	c8 = st
al:
	if c8 != 0 {
		goto k3
	}
	LB = int32(*(*uint16)(unsafe.Add(a, uint32(c5)+2)))
	su = LB
	goto lL
lM:
	sn = 16
	Ls = Fn11678(m, ah+sn, hJ, sm+sn, hJ)
	a = m.M
	if Ls != 0 {
		Lt = *(*int32)(unsafe.Add(a, _consts[4]))
		Lu = *(*int32)(unsafe.Add(a, uint32(ah)+12))
		bv = Lu
		hK = Lt
		goto lN
	}
	c8 = 1
	goto al
lO:
	sp = 16
	Lw = Fn11678(m, ah+sp, bv, so+sp, bv)
	a = m.M
	if Lw != 0 {
		Lx = *(*int32)(unsafe.Add(a, _consts[4]))
		Ly = *(*int32)(unsafe.Add(a, uint32(ah)+12))
		c7 = Ly
		sq = Lx
		goto lP
	}
	c8 = 2
	goto al
lQ:
	c8 = 0
	goto al
lR:
	st = 0
	goto lS
dF:
	sz = 0
	goto dH
ds:
	LT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	sF = *(*int32)(unsafe.Add(a, uint32(LT)+8))
	hP = hO + 12
	sG = i
lT:
	LU = *(*int32)(unsafe.Add(a, uint32(sF)+12))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(hR)+8))
	LV = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	sH = Fn11788(m, sF+16, LU, 9007777, 1, aH+16, LV)
	a = m.M
	LW = m.ExcPending
	if LW != 0 {
		goto a
	}
	LX = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+4)))
	if LX&64 != 0 {
		goto bZ
	}
	LY = *(*int32)(unsafe.Add(a, uint32(aH)))
	sI = LY - 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = sI
	if sI != 0 {
		goto bZ
	}
	Fn9443(m, aH)
	a = m.M
	LZ = m.ExcPending
	if LZ != 0 {
		goto a
	}
bZ:
	*(*int32)(unsafe.Add(a, uint32(hR)+8)) = sH
	L0 = *(*int32)(unsafe.Add(a, uint32(sH)+4))
	if L0&64 != 0 {
		goto lU
	}
	sJ = 262
lV:
	*(*int32)(unsafe.Add(a, uint32(hR)+16)) = sJ
	sK = Fn9681(m, 143, hQ)
	a = m.M
	L6 = m.ExcPending
	if L6 != 0 {
		goto a
	}
	sL = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	if sL != 0 {
		goto lW
	}
	L9 = int32(*(*uint16)(unsafe.Add(a, uint32(hQ)+2)))
	sM = L9
lX:
	*(*uint16)(unsafe.Add(a, uint32(sK)+2)) = uint16(sM)
	Fn9893(m, sK)
	a = m.M
	Ma = m.ExcPending
	if Ma != 0 {
		goto a
	}
	sN = sG + 1
	Mb = *(*int32)(unsafe.Add(a, uint32(hO)+8))
	if uint32(sN) < uint32(Mb) {
		hP = hP + 4
		sG = sN
		goto lT
	}
	goto dt
lU:
	sJ = 6
	goto lV
lW:
	sM = sL
	goto lX
dq:
	Fn11874(m, 64, 8870191, 0)
	a = m.M
	M8 = m.ExcPending
	if M8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	Fn11874(m, 64, 8797622, h)
	a = m.M
	M7 = m.ExcPending
	if M7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
lY:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = r
	Fn11874(m, 64, 9269796, h+16)
	a = m.M
	M6 = m.ExcPending
	if M6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	ig = c9
	df = sQ
	ih = sR
	goto dp
c6:
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if sU == 4 {
		goto lZ
	}
	by = 0
	if hT|32 != 102 {
		J = by
		goto f
	}
	Mp = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if Mp|32 != 97 {
		J = by
		goto f
	}
	Mq = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	if Mq|32 != 108 {
		J = by
		goto f
	}
	Mr = int32(*(*uint8)(unsafe.Add(a, uint32(C)+3)))
	if Mr|32 != 115 {
		J = by
		goto f
	}
	Ms = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if Ms|32 != 101 {
		J = by
		goto f
	}
	Mt = *(*int32)(unsafe.Add(a, _consts[184]))
	J = Mt
f:
	hU = J
b0:
	if hU != 0 {
		goto lY
	}
	goto c7
lZ:
	bx = 0
	switch hT - 78 {
	case 0, 32:
		goto l0
	default:
		J = bx
		goto f
	case 6, 38:
	}
l1:
	Ml = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if Ml|32 != 114 {
		J = bx
		goto f
	}
	Mm = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	if Mm|32 != 117 {
		J = bx
		goto f
	}
	Mn = int32(*(*uint8)(unsafe.Add(a, uint32(C)+3)))
	if Mn|32 != 101 {
		J = bx
		goto f
	}
	Mo = *(*int32)(unsafe.Add(a, _consts[185]))
	hU = Mo
	goto b0
l0:
	Mh = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if Mh|32 != 117 {
		goto b1
	}
	Mi = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	if Mi|32 != 108 {
		goto b1
	}
	Mj = int32(*(*uint8)(unsafe.Add(a, uint32(C)+3)))
	if Mj|32 == 108 {
		Mk = *(*int32)(unsafe.Add(a, _consts[186]))
		hU = Mk
		goto b0
	}
b1:
	if hT != 84 {
		J = bx
		goto f
	}
	goto l1
c8:
	Mu = *(*int32)(unsafe.Add(a, uint32(hV)+12))
	Mv = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Mw = Fn11788(m, hV+16, Mu, 9007777, 1, C, Mv)
	a = m.M
	Mx = m.ExcPending
	if Mx != 0 {
		goto a
	}
	hW = Mw
	goto at
c9:
	MC = Fn11774(m, r)
	a = m.M
	MD = *(*int32)(unsafe.Add(a, uint32(r)+8))
	hY = MD
	goto da
db:
	dc = 0
	goto av
dd:
	dc = 0
	goto av
df:
	h8 = 1
	s5 = s2 - h8
	if s5 != 0 {
		h6 = h6 + h8
		h7 = h7 + h8
		s2 = s5
		goto de
	}
	h9 = h5
	goto ax
dg:
	s6 = 6
	goto dh
di:
	MO = Fn11774(m, v)
	a = m.M
	MP = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ia = MP
	goto dj
dk:
	bz = 0
	goto az
dm:
	bz = 0
	goto az
dn:
	MU = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = MU | 4
	goto do
M:
	Fn11874(m, 64, 8453692, 0)
	a = m.M
	Nz = m.ExcPending
	if Nz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l2:
	*(*int32)(unsafe.Add(a, uint32(dg))) = ai
	Fn11874(m, 64, 8827525, dg)
	a = m.M
	Ny = m.ExcPending
	if Ny != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	Fn11874(m, 64, 8526192, 0)
	a = m.M
	Nx = m.ExcPending
	if Nx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if th == 0 {
		goto l3
	}
	ai = *(*int32)(unsafe.Add(a, uint32(th)+8))
	Nj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if Nj == 9 {
		goto l4
	}
l5:
	Nm = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	if Nm&64 != 0 {
		iq = ai
		goto b2
	}
	Nn = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = Nn + 1
	iq = ai
b2:
	*(*int32)(unsafe.Add(a, _consts[160])) = iq
	Fn9840(m)
	a = m.M
	No = m.ExcPending
	if No != 0 {
		goto a
	}
	Np = 1
	*(*uint8)(unsafe.Add(a, _consts[187])) = uint8(Np)
	if bA == 0 {
		goto b3
	}
	Nq = 1
	*(*uint8)(unsafe.Add(a, _consts[153])) = uint8(Nq)
	Fn9886(m, bA)
	a = m.M
	Nr = m.ExcPending
	if Nr != 0 {
		goto a
	}
	Ns = 0
	*(*uint8)(unsafe.Add(a, _consts[187])) = uint8(Ns)
	Fn9840(m)
	a = m.M
	Nt = m.ExcPending
	if Nt != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, _consts[160]))
	if bB == 0 {
		goto b3
	}
	Nu = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+4)))
	if Nu&64 != 0 {
		goto b4
	}
	Nv = *(*int32)(unsafe.Add(a, uint32(bB)))
	tt = Nv - 1
	*(*int32)(unsafe.Add(a, uint32(bB))) = tt
	if tt != 0 {
		goto b4
	}
	Fn9443(m, bB)
	a = m.M
	Nw = m.ExcPending
	if Nw != 0 {
		goto a
	}
b4:
	*(*int32)(unsafe.Add(a, _consts[160])) = 0
b3:
	m.G0 = dg + 16
	goto b
b5:
	if aq != 0 {
		goto l6
	}
	ti = 1
l7:
	if ti != 0 {
		goto l8
	}
l9:
	Ng = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+4)))
	if Ng&64 != 0 {
		goto z
	}
	Nh = *(*int32)(unsafe.Add(a, uint32(aq)))
	tm = Nh - 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = tm
	if tm != 0 {
		goto z
	}
	Fn9443(m, aq)
	a = m.M
	Ni = m.ExcPending
	if Ni != 0 {
		goto a
	}
	goto z
cZ:
	aq = *(*int32)(unsafe.Add(a, _consts[160]))
	if aq == 0 {
		goto b5
	}
	if bA == 0 {
		goto b5
	}
	Fn11874(m, 64, 8526192, 0)
	a = m.M
	Nb = m.ExcPending
	if Nb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	Nd = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
	if Nd&1 == 0 {
		goto z
	}
	goto c2
l6:
	ti = bA
	goto l7
l8:
	ij = *(*int32)(unsafe.Add(a, _consts[182]))
	tj = *(*int32)(unsafe.Add(a, uint32(ij)+8))
	if tj == 0 {
		goto M
	}
	tk = *(*int32)(unsafe.Add(a, uint32(ij)+12))
	if l0 != tk {
		goto ma
	}
mb:
	if aq == 0 {
		goto z
	}
	goto l9
ma:
	ik = tk
	dh = tj - 1
	il = ij + 16
mc:
	if ik != 0 {
		goto md
	}
	if dh == 0 {
		goto M
	}
me:
	tl = *(*int32)(unsafe.Add(a, uint32(il)))
	if l0 != tl {
		ik = tl
		dh = dh - 1
		il = il + 4
		goto mc
	}
	goto mb
md:
	Nf = int32(*(*uint16)(unsafe.Add(a, uint32(ik))))
	if Nf != 538 {
		goto M
	}
	if dh != 0 {
		goto me
	}
	goto M
l3:
	iq = 0
	goto b2
l4:
	tn = ai + 16
	to = 8875131
	if tn == to {
		goto mf
	}
	im = tn
	in = to
	tp = 9
mg:
	Nk = int32(*(*uint8)(unsafe.Add(a, uint32(im))))
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(Nk)+uint32(_consts[175]))))
	Nl = int32(*(*uint8)(unsafe.Add(a, uint32(in))))
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(Nl)+uint32(_consts[175]))))
	if tq == tr {
		goto mh
	}
	ip = tq - tr
b6:
	if ip == 0 {
		goto l2
	}
	goto l5
mf:
	ip = 0
	goto b6
mi:
	ip = 0
	goto b6
mh:
	io = 1
	ts = tp - io
	if ts != 0 {
		im = im + io
		in = in + io
		tp = ts
		goto mg
	}
	goto mi
mj:
	Fn11874(m, 64, 8816571, 0)
	a = m.M
	NS = m.ExcPending
	if NS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	ND = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
	if ND&1 != 0 {
		goto mj
	}
	goto cP
cQ:
	base.MemoryCopy(m, k+42, tu+16, ty)
	goto cR
cS:
	NG = Fn11774(m, k)
	a = m.M
	NH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ir = NH
	goto cT
cU:
	iw = 0
	goto aq
cW:
	iw = 0
	goto aq
cX:
	NM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	tG = 0
	NN = Fn9955(m, k+16, NM, NB, tG, tG)
	a = m.M
	NO = m.ExcPending
	if NO != 0 {
		goto a
	}
	goto cY
cq:
	switch aI - 132 {
	case 0, 6:
		goto e
	case 1, 2, 3, 4, 5:
		goto am
	default:
	}
	if aI != 70 {
		goto am
	}
	goto e
cr:
	N1 = *(*int32)(unsafe.Add(a, uint32(aJ)+68))
	N2 = int32(*(*uint8)(unsafe.Add(a, uint32(N1+bC*28-4))))
	if N2 == 105 {
		goto e
	}
	goto cs
ct:
	N3 = *(*int32)(unsafe.Add(a, uint32(aJ)+68))
	tK = N3
	goto cu
cG:
	tL = 8726612
	goto cH
cD:
	tM = 8726612
	goto cE
cB:
	tN = 8726612
	goto cC
cw:
	tO = 9357320
	goto cx
cy:
	tP = 8726612
	goto cz
}
func Fn11497(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, f, p, q, r, g, s, h, t, i, j, c, u, v int32
	var k, d, e, w, x, l int32
	_ = o
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if n&64 != 0 {
		goto e
	}
	l = l0
f:
	return l
e:
	o = 25638692
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = 0
	p = int32(*(*uint8)(unsafe.Add(a, _consts[188])))
	if p&4 != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, _consts[189]))
	t = *(*int32)(unsafe.Add(a, _consts[190]))
	i = *(*int32)(unsafe.Add(a, uint32(h+(t|b)<<2)))
	if i == -1 {
		d = f
		goto a
	}
	j = i
h:
	c = j + h
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if u != b {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if v != 0 {
		goto b
	}
	e = c
c:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	l = x
	goto f
a:
	e = d
	goto c
g:
	q = *(*int32)(unsafe.Add(a, _consts[191]))
	if uint32(b) < uint32(q) {
		goto i
	}
j:
	e = 0
	goto c
i:
	r = *(*int32)(unsafe.Add(a, _consts[189]))
	g = r + b<<4
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if s != 0 {
		d = g
		goto a
	}
	goto j
d:
	d = f
	goto a
b:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k != -1 {
		j = k
		goto h
	}
	goto d
	goto d
}
func Fn20617(m *base.Module, l0 int32) {
	a := m.M
	var V, ei, ej, f, aI, b, bP, bQ, aJ, bR, n, W, aK, bS, c, X int32
	var ek, bT, Y, el, em, en, eo, ep, bU, z, eq, bV, bW, bX, er, es int32
	var et, bY, eu, A, Z, v, ev, ew, ex, ey, bZ, ez, w, eA, eB, eC int32
	var B, aL, eD, b0, aa, eE, eF, eG, eH, b1, C, b2, aM, D, b3, b4 int32
	var aN, eI, eJ, eK, eL, E, b5, eM, eN, aO, b6, ab, eO, eP, eQ, eR int32
	var q, b7, eS, aP, b8, aQ, eT, eU, eV, eW, ac, b9, eX, eY, eZ, e0 int32
	var ca, e1, i, e2, e3, cb, aR, e4, cc, e5, e6, e7, ad, cd, e8, ce int32
	var ae, e9, fa, fb, fc, fd, aS, cf, cg, ch, aT, fe, ff, fg, fh, r int32
	var aU, aV, fi, fj, fk, fl, ci, af, fm, fn, fo, fp, fq, cj, ck, aW int32
	var fr, fs, ft, fu, F, cl, fv, fw, fx, cm, fy, cn, fz, fA, fB, co int32
	var ag, fC, fD, fE, fF, fG, aX, fH, cp, fI, fJ, fK, s, j, cq, cr int32
	var fL, fM, cs, ct, cu, fN, cv, fO, fP, cw, fQ, cx, cy, fR, fS, fT int32
	var fU, G, cz, H, cA, cB, cC, cD, fV, fW, fX, fY, I, cE, fZ, f0 int32
	var f1, f2, cF, cG, J, cH, cI, cJ, f3, f4, f5, f6, t, ah, cK, f7 int32
	var cL, f8, f9, cM, cN, cO, cP, ga, cQ, ai, gb, gc, gd, ge, gf, cR int32
	var cS, aY, gg, gh, gi, gj, aj, aZ, a0, gk, cT, gl, gm, gn, ak, cU int32
	var a1, gp, gq, gr, gs, cV, cW, a2, gt, cX, a3, gu, gv, gw, gx, K int32
	var cY, a4, a5, al, gy, cZ, gz, gA, gB, am, c0, gC, a6, gD, gE, a7 int32
	var gF, gG, c1, a8, gH, gI, gJ, gK, an, c2, a9, gL, c3, gM, gN, gO int32
	var ao, c4, gP, ba, c5, gQ, bb, c6, c7, gR, bc, c8, c9, bd, gS, gT int32
	var gU, gV, L, gW, da, be, gX, db, gY, gZ, g0, ap, g1, dc, dd, bf int32
	var g2, g3, g4, g5, N, de, df, bg, g6, dg, g7, g8, g9, aq, dh, ha int32
	var hb, hc, hd, di, he, e, ar, hf, bh, dj, h, hg, as, g, d, hh int32
	var hi, dk, hj, hk, hl, o, dl, x, hm, hn, ho, dm, hp, dn, bi, hq int32
	var hr, hs, do, bj, ht, hu, hv, hw, at, dp, bk, hx, dq, hy, hz, hA int32
	var au, bl, bm, hB, dr, hC, hD, hE, av, ds, hF, dt, bn, du, bo, O int32
	var hG, aw, hH, hI, dv, hJ, hK, dw, hL, hM, hN, hO, hP, ax, ay, dx int32
	var y, bp, bq, hQ, dy, hR, hS, hT, az, hU, hV, P, br, hW, dz, p int32
	var bs, dA, bt, hX, bu, hY, hZ, h0, dB, h1, Q, dC, dD, aA, h2, aB int32
	var bv, bw, h3, h4, h5, dE, u, dF, aC, h6, h7, h8, h9, R, dG, dH int32
	var bx, ia, ib, ic, id, S, aD, ie, ig, ih, dI, dJ, dK, ii, ij, ik int32
	var il, T, dL, im, in, io, dM, dN, ip, iq, ir, dO, is, dP, it, iu int32
	var iv, by, iw, bz, bA, ix, iy, iz, dQ, iA, iB, dR, iC, iD, iE, l int32
	var dS, bB, iF, dT, iG, dU, dV, iH, dW, iI, iJ, dX, bC, aE, dY, dZ int32
	var U, iK, iL, iM, iN, iO, bD, iP, d0, iQ, aF, iR, d1, iS, d2, iT int32
	var iU, iV, bE, k, iW, iX, bF, bG, d3, d4, bH, iY, iZ, i0, bI, i1 int32
	var bJ, d5, d6, i2, d7, d8, bK, aG, d9, i3, bL, bM, i4, ea, bN, i5 int32
	var i6, i7, i8, i9, ja, jb, jc, eb, ec, jd, bO, je, ed, aH, jf, jg int32
	var jh, ji, jj, jk, jl, jm, jn, jo int32
	var ee, ef, jp, eg, eh, jq, jr, js, jt, ju, jv, jw, jx int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = es, eJ, eU, e5, ff, fs, fS, fW, f4, gh, gl, gv, gI, gM, gT, gY
	_, _, _, _, _, _, _, _, _ = g3, g7, hu, hy, hC, hR, hZ, ib, ij
	V = 0
	ei = m.G0
	m.G0 = ei - 32
	ej = m.G0
	if ej < V {
		goto D
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	b = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if bP == 0 {
		bO = V
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bR = aJ + 8
	n = V
	W = bP
	aK = V
E:
	bS = W - 1
	c = l0 + 760 + bS*96
	X = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if X != 0 {
		goto F
	}
	Z = aK
G:
	v = *(*int32)(unsafe.Add(a, uint32(c)+84))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if ev == 189 {
		i = n
		goto b
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+47)))
	if ew != 2 {
		i = n
		goto b
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if W != ex {
		i = n
		goto b
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(v)+41)))
	if ey&2 == 0 {
		i = n
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(v)+32))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+55)))
	if ez&128 == 0 {
		i = n
		goto b
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v)+30)))
	if w == 0 {
		i = n
		goto b
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	eB = int32(*(*int16)(unsafe.Add(a, uint32(eA+w<<1))))
	if eB < 36 {
		i = n
		goto b
	}
	eC = *(*int32)(unsafe.Add(a, uint32(f)+48))
	B = eC + 1
	aL = 0
	eD = *(*int32)(unsafe.Add(a, uint32(c)))
	if eD == aL {
		aM = aL
		goto m
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eE <= aa {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa + 1
	eH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b1 = 20
	C = eH + aa*b1
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = b2
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = b2
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(C))) = b1
	aM = aa
m:
	D = aL
I:
	b3 = D + B
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eI <= aN {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN + 1
	eL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	E = eL + aN*20
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = b3
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(E))) = 96
K:
	b5 = D + 1
	if w != b5 {
		D = b5
		goto I
	}
	eM = *(*int32)(unsafe.Add(a, uint32(f)+48))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = w + eM + 1
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if eN == 39 {
		goto L
	}
	aO = 24
M:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eO <= ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab + 1
	eR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	q = eR + ab*20
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = B
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = b6
	*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(b7)
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aO)
	eS = 253
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(eS)
	aP = ab
O:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eT <= aQ {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ + 1
	eW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ac = eW + aQ*20
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = b9
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = b9
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = b8
	*(*int64)(unsafe.Add(a, uint32(ac))) = 4294967305
Q:
	eX = *(*int32)(unsafe.Add(a, uint32(c)))
	if eX == 0 {
		i = aP
		goto b
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b)))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(eY)+87)))
	if eZ != 0 {
		goto R
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ca = e0 + aM*20
S:
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = e1
	i = aP
b:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(bR+e2*48)+15)))
	if e3&4 == 0 {
		goto n
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if e4 <= aR {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR + 1
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ad = e7 + aR*20
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = cd
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = cd
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = cb
	*(*int64)(unsafe.Add(a, uint32(ad))) = 9
n:
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ce = e8 ^ -1
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(ae)+64))
	fa = *(*int32)(unsafe.Add(a, uint32(ae)+68))
	if e9+fa < 0 {
		goto U
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ae)+72))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(fc+ce<<2))) = fd
V:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if aS != 189 {
		goto W
	}
	cn = i
X:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(v)+41)))
	if fz&8 == 0 {
		goto e
	}
	fA = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if fA <= 0 {
		goto e
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	co = fB ^ -1
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(ag)+64))
	fD = *(*int32)(unsafe.Add(a, uint32(ag)+68))
	if fC+fD < 0 {
		goto Y
	}
	fF = *(*int32)(unsafe.Add(a, uint32(ag)+72))
	fG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(fF+co<<2))) = fG
Z:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aX <= 0 {
		goto e
	}
	fH = *(*int32)(unsafe.Add(a, uint32(c)+80))
	cp = 20
	fI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fJ = *(*int32)(unsafe.Add(a, uint32(b)))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(fJ)+87)))
	s = fI
	j = fH + aX*cp - cp
	cq = aX + 1
	cr = fK
aa:
	if cr&255 != 0 {
		goto ab
	}
	fL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fM = *(*int32)(unsafe.Add(a, uint32(j+4)))
	cs = 20
	ct = fL + fM*cs + cs
ac:
	*(*int32)(unsafe.Add(a, uint32(ct)+8)) = s
	cu = j + 16
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	if fN == 189 {
		goto o
	}
	cv = j + 12
	fO = *(*int32)(unsafe.Add(a, uint32(cv)))
	if fO == 0 {
		J = s
		goto p
	}
	fP = *(*int32)(unsafe.Add(a, uint32(v)+40))
	cw = fP & 263168
	fQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if fQ == 0 {
		goto q
	}
	cx = s + base.B2i32(cw == 262144) + 2
	cy = *(*int32)(unsafe.Add(a, uint32(j)))
	fR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fR <= s {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s + 1
	fU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	G = fU + s*20
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = cz
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = cz
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = cx
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(G))) = 25
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cw != 262144 {
		J = H
		goto p
	}
	cA = H + 2
	cB = *(*int32)(unsafe.Add(a, uint32(cv)))
	cC = *(*int32)(unsafe.Add(a, uint32(j+8)))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fV <= H {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H + 1
	fY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	I = fY + H*20
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = cB
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = cC
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = cA
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(I))) = 64794
af:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fZ = *(*int32)(unsafe.Add(a, uint32(b)))
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(fZ)+87)))
	if f0 != 0 {
		goto ag
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	f2 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	cF = 20
	cG = f1 + f2*cF + cF
ah:
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = cE
	J = cE
p:
	cH = *(*int32)(unsafe.Add(a, uint32(j+4)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	cJ = *(*int32)(unsafe.Add(a, uint32(j)))
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if f3 <= J {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J + 1
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	t = f6 + J*20
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = cH
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = cJ
	*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(ah)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(cI)
	*(*uint8)(unsafe.Add(a, uint32(t)+1)) = uint8(ah)
o:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	f7 = *(*int32)(unsafe.Add(a, uint32(b)))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(f7)+87)))
	if cL != 0 {
		goto aj
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	f9 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	cM = 20
	cN = f8 + f9*cM - cM
ak:
	*(*int32)(unsafe.Add(a, uint32(cN)+8)) = cK
	cO = 1
	cP = cq - cO
	if cO < cP {
		s = cK
		j = j - 20
		cq = cP
		cr = cL
		goto aa
	}
e:
	ga = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cQ = ga ^ -1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gb = *(*int32)(unsafe.Add(a, uint32(ai)+64))
	gc = *(*int32)(unsafe.Add(a, uint32(ai)+68))
	if gb+gc < 0 {
		goto al
	}
	ge = *(*int32)(unsafe.Add(a, uint32(ai)+72))
	gf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(ge+cQ<<2))) = gf
am:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if cR == 0 {
		goto r
	}
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if gg <= aY {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY + 1
	gj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aj = gj + aY*20
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(aj))) = 69
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aZ != 0 {
		goto ao
	}
ap:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if a2 == 0 {
		goto s
	}
	gt = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cX = int32(uint32(gt) >> 1)
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gu = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if gu <= a3 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3 + 1
	gx = *(*int32)(unsafe.Add(a, uint32(b)+104))
	K = gx + a3*20
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = cY
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = cY
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = cX
	*(*int32)(unsafe.Add(a, uint32(K))) = 63
s:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a4 != 0 {
		goto ar
	}
as:
	if 1 < W {
		n = cn
		W = bS
		aK = Z
		goto E
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if he == 0 {
		bO = Z
		goto l
	}
	e = l0 + 760
	ar = 0
at:
	hf = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if hf != 0 {
		goto au
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	by = aJ + 8 + iv*48
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(by)+13)))
	if iw&64 != 0 {
		goto av
	}
	bC = *(*int32)(unsafe.Add(a, uint32(by)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+84))
	dY = *(*int32)(unsafe.Add(a, uint32(aE)+40))
	if dY&576 != 0 {
		goto aw
	}
	if dY&8192 == 0 {
		goto c
	}
	dZ = e + 76
ax:
	U = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if U == 0 {
		goto c
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+87)))
	if iK != 0 {
		goto c
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+46)))
	if iL == 0 {
		bD = bQ
		goto t
	}
	iM = *(*int32)(unsafe.Add(a, uint32(U)+12))
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(iM)+28)))
	if iN&128 != 0 {
		bD = bQ
		goto t
	}
	iO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bD = iO
t:
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(U)+56)))
	if iP&8 == 0 {
		goto u
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(f)+80))
	if d0 == 0 {
		goto u
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aF = d0
ay:
	iR = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if iQ == iR {
		goto az
	}
aA:
	d1 = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	if d1 != 0 {
		aF = d1
		goto ay
	}
u:
	iS = *(*int32)(unsafe.Add(a, uint32(e)+36))
	d2 = iS + 1
	iT = *(*int32)(unsafe.Add(a, uint32(b)))
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(iT)+87)))
	if iU == 0 {
		goto aB
	}
	bE = 25704920
aC:
	k = bE
aD:
	iW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if iW != iX {
		goto d
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bF != 20 {
		goto aE
	}
	jb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = jb
d:
	eb = k + 20
	if uint32(eb) < uint32((bD-d2)*20+bE) {
		k = eb
		goto aD
	}
c:
	ec = ar + 1
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if uint32(ec) < uint32(jd) {
		e = e + 96
		ar = ec
		goto at
	}
	bO = Z
l:
	je = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ed = je ^ -1
	aH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	jf = *(*int32)(unsafe.Add(a, uint32(aH)+64))
	jg = *(*int32)(unsafe.Add(a, uint32(aH)+68))
	if jf+jg < 0 {
		goto aF
	}
	ji = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	jj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(ji+ed<<2))) = jj
v:
	jk = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(jk)
	Fn20783(m, aI, l0)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+23)))
	jn = jm - bO
	*(*uint8)(unsafe.Add(a, uint32(f)+23)) = uint8(jn)
	jo = m.G0
	m.G0 = jo + 32
	return
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ek = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bT = ek ^ -1
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	el = *(*int32)(unsafe.Add(a, uint32(Y)+64))
	em = *(*int32)(unsafe.Add(a, uint32(Y)+68))
	if el+em < 0 {
		goto aG
	}
	ep = *(*int32)(unsafe.Add(a, uint32(Y)+72))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(ep+bT<<2))) = bU
	z = bU
aH:
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = z
	eq = *(*int32)(unsafe.Add(a, uint32(f)+64))
	bV = eq - 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bV
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(X)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(X)+8))
	er = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if er <= z {
		goto aI
	}
	bY = 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z + bY
	eu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	A = eu + z*20
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bY
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(A))) = 69
aJ:
	Z = aK + 1
	goto G
aG:
	Fn20684(m, Y, b, bT)
	a = m.M
	en = m.ExcPending
	if en == 0 {
		eo = *(*int32)(unsafe.Add(a, uint32(b)+108))
		z = eo
		goto aH
	}
a:
	return
aI:
	es = Fn20127(m, b, 69, bX, bW, 1)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto aJ
H:
	eF = Fn20127(m, b, 20, b0, B, 0)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	aM = eF
	goto m
J:
	eJ = Fn20127(m, b, 96, b4, D, b3)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto K
L:
	aO = 21
	goto M
N:
	eP = Fn20116(m, b, aO, b6, 0, B, w)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	aP = eP
	goto O
P:
	eU = Fn20127(m, b, 9, 1, b8, 0)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	goto Q
R:
	ca = 25704920
	goto S
T:
	cc = 0
	e5 = Fn20127(m, b, 9, cc, cb, cc)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	goto n
U:
	Fn20684(m, ae, b, ce)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	goto V
W:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+66)))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fe <= aT {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aT + 1
	fh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	r = fh + aT*20
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = cf
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ch
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(aU)
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aS)
	*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(aU)
aL:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < aV {
		goto aM
	}
aN:
	fk = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if fk == 0 {
		goto w
	}
	fl = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ci = fl ^ -1
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(af)+64))
	fn = *(*int32)(unsafe.Add(a, uint32(af)+68))
	if fm+fn < 0 {
		goto aO
	}
	fp = *(*int32)(unsafe.Add(a, uint32(af)+72))
	*(*int32)(unsafe.Add(a, uint32(fp+ci<<2))) = aV
aP:
	fq = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cj = fq - 1
	ck = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fr = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fr <= aW {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW + 1
	fu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	F = fu + aW*20
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = cl
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = cl
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = cj
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ck
	*(*int32)(unsafe.Add(a, uint32(F))) = 63
w:
	if i != 0 {
		goto aR
	}
aS:
	cn = 0
	goto X
aK:
	ff = Fn20127(m, b, aS, ch, cg, cf)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	goto aL
aM:
	fi = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+67)))
	*(*uint16)(unsafe.Add(a, uint32(fi+aV*20-18))) = uint16(fj)
	goto aN
aO:
	Fn20684(m, af, b, ci)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	goto aP
aQ:
	fs = Fn20127(m, b, 63, ck, cj, 0)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	goto w
aR:
	fv = *(*int32)(unsafe.Add(a, uint32(b)))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(fv)+87)))
	if fw != 0 {
		goto aT
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cm = fx + i*20
aU:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(cm)+8)) = fy
	goto aS
aT:
	cm = 25704920
	goto aU
Y:
	Fn20684(m, ag, b, co)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	goto Z
ab:
	ct = 25704920
	goto ac
ad:
	fS = Fn20127(m, b, 25, cy, cx, 0)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	goto q
ae:
	fW = Fn20116(m, b, 26, cD, cA, cC, cB)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	goto af
ag:
	cG = 25704920
	goto ah
ai:
	f4 = Fn20127(m, b, cI, cJ, cH, 0)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	goto o
aj:
	cN = 25704920
	goto ak
al:
	Fn20684(m, ai, b, cQ)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	goto am
an:
	gh = Fn20127(m, b, 69, cS, 0, 1)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	goto r
ao:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gk = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if gk <= a0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0 + 1
	gn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ak = gn + a0*20
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = cU
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = cU
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(ak))) = 9
aW:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gp = *(*int32)(unsafe.Add(a, uint32(b)))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(gp)+87)))
	if gq != 0 {
		goto aX
	}
	gr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cV = gr + gs*20
	*(*int32)(unsafe.Add(a, uint32(cV)+8)) = a1
	cW = cV - 40
aY:
	*(*int32)(unsafe.Add(a, uint32(cW)+8)) = a1
	goto ap
aV:
	cT = 0
	gl = Fn20127(m, b, 9, cT, aZ, cT)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	goto aW
aX:
	*(*int32)(unsafe.Add(a, _consts[192])) = a1
	cW = 25704920
	goto aY
aq:
	gv = Fn20127(m, b, 63, cX, a2, 0)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	goto s
ar:
	a5 = *(*int32)(unsafe.Add(a, uint32(v)+40))
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gy = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if gy <= al {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al + 1
	gB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	am = gB + al*20
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(am))) = 61
	c0 = al
a0:
	if a5&64 != 0 {
		goto x
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	a6 = bR + gC*48
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+13)))
	if gD&64 == 0 {
		goto y
	}
	gE = *(*int32)(unsafe.Add(a, uint32(a6)+44))
	a7 = *(*int32)(unsafe.Add(a, uint32(gE)+12))
	gF = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	gG = int32(*(*int16)(unsafe.Add(a, uint32(gF)+34)))
	c1 = a7 + gG - 1
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if gH <= a8 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8 + 1
	gK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	an = gK + a8*20
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = c1
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = a7
	*(*int64)(unsafe.Add(a, uint32(an))) = 77
y:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if gL <= a9 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a9 + 1
	gO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ao = gO + a9*20
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = c2
	*(*int32)(unsafe.Add(a, uint32(ao))) = 138
x:
	c4 = a5 & 8192
	if a5&512 == 0 {
		goto a3
	}
	if c4 == 0 {
		goto a4
	}
a5:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+76))
	c5 = *(*int32)(unsafe.Add(a, uint32(ba)+24))
	if c5 == 0 {
		goto a6
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	bb = gQ + 12
	c6 = -1
a7:
	c7 = c6 + 1
	gR = *(*int32)(unsafe.Add(a, uint32(bb)))
	if gR != c5 {
		bb = bb + 16
		c6 = c7
		goto a7
	}
	bc = c7
a8:
	c8 = *(*int32)(unsafe.Add(a, uint32(ba)+44))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if gS <= bd {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bd + 1
	gV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	L = gV + bd*20
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = c8
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = c9
	*(*int32)(unsafe.Add(a, uint32(L))) = 113
ba:
	Fn20644(m, f, ba)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
a4:
	da = *(*int32)(unsafe.Add(a, uint32(c)+8))
	be = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if gX <= be {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be + 1
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ap = g0 + be*20
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = da
	*(*int32)(unsafe.Add(a, uint32(ap))) = 138
f:
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if g1 == 69 {
		goto bc
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+108))
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if g6 <= bg {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bg + 1
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aq = g9 + bg*20
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = dh
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = dh
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = df
	*(*int64)(unsafe.Add(a, uint32(aq))) = 9
g:
	ha = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hb = *(*int32)(unsafe.Add(a, uint32(b)))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(hb)+87)))
	if hc != 0 {
		goto be
	}
	hd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	di = hd + c0*20
bf:
	*(*int32)(unsafe.Add(a, uint32(di)+8)) = ha
	goto as
aZ:
	cZ = 0
	gz = Fn20127(m, b, 61, a4, cZ, cZ)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	c0 = gz
	goto a0
a1:
	gI = Fn20127(m, b, 77, 0, a7, c1)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	goto y
a2:
	c3 = 0
	gM = Fn20127(m, b, 138, c2, c3, c3)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	goto x
a3:
	if c4 == 0 {
		goto f
	}
	gP = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if gP != 0 {
		goto a5
	}
	goto f
a6:
	bc = -32768
	goto a8
a9:
	gT = Fn20127(m, b, 113, c9, c8, bc)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	goto ba
bb:
	db = 0
	gY = Fn20127(m, b, 138, da, db, db)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	goto f
bc:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if !(g2 <= bf) {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = bf + 1
		g5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
		N = g5 + bf*20
		de = 0
		*(*int32)(unsafe.Add(a, uint32(N)+16)) = de
		*(*int32)(unsafe.Add(a, uint32(N)+12)) = de
		*(*int32)(unsafe.Add(a, uint32(N)+8)) = dc
		*(*int32)(unsafe.Add(a, uint32(N)+4)) = dd
		*(*int32)(unsafe.Add(a, uint32(N))) = 10
		goto g
	}
	g3 = Fn20127(m, b, 10, dd, dc, 0)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	goto g
bd:
	dg = 0
	g7 = Fn20127(m, b, 9, dg, df, dg)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	goto g
be:
	di = 25704920
	goto bf
au:
	ee = 0
	bh = 0
	dj = m.G0
	h = dj + -64
	m.G0 = h
	hg = *(*int32)(unsafe.Add(a, uint32(e)+84))
	as = *(*int32)(unsafe.Add(a, uint32(e)+60))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(g)+8))
	hh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	dk = hh + hi*48
	hj = *(*int32)(unsafe.Add(a, uint32(dk)+16))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(h))) = hk
	Fn20603(m, g, 1, 8569522, h)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	o = dk + 8
	if 0 < ar {
		goto bg
	}
	eh = ee
bh:
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(o)+12)))
	if hF&64 != 0 {
		y = bh
		goto h
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if dt <= 0 {
		y = bh
		goto h
	}
	jq = *(*int64)(unsafe.Add(a, uint32(hg)+8))
	bn = dt
	du = 0
	bo = 40
	O = bh
bi:
	hG = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aw = hG + bo
	hH = int32(*(*uint16)(unsafe.Add(a, uint32(aw-30))))
	if hH&32770 != 0 {
		goto bj
	}
bk:
	jr = *(*int64)(unsafe.Add(a, uint32(aw)))
	if jr&(jq|eh^-1) != 0 {
		ax = bn
		ay = O
		goto z
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aw-40)))
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(dv)+4)))
	if hJ&3 != 0 {
		ax = bn
		ay = O
		goto z
	}
	hK = *(*int32)(unsafe.Add(a, uint32(g)))
	dw = 0
	hL = Fn20565(m, hK, dv, dw, dw)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	hN = Fn20522(m, g, O, hL)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	hP = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	ax = hP
	ay = hN
z:
	dx = du + 1
	if dx < ax {
		bn = ax
		du = dx
		bo = bo + 48
		O = ay
		goto bi
	}
	y = ay
h:
	bp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bp == 0 {
		goto A
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+108))
	hQ = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if hQ <= bq {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bq + 1
	hT = *(*int32)(unsafe.Add(a, uint32(d)+104))
	az = hT + bq*20
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(az))) = 138
A:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 4294967297
	js = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(o)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(o)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(o)))
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+23)))
	hV = hU + 1
	*(*uint8)(unsafe.Add(a, uint32(g)+23)) = uint8(hV)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = jx
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+28)) = uint8(P)
	br = Fn20606(m, g, dj+-56, y, P, P, P, 4096, P)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	if br != 0 {
		goto bm
	}
bn:
	if y != 0 {
		goto bo
	}
bp:
	dM = *(*int32)(unsafe.Add(a, uint32(g)+232))
	if dM != 0 {
		goto bq
	}
	dP = 0
br:
	*(*int32)(unsafe.Add(a, uint32(g)+232)) = dP
	it = int32(*(*uint8)(unsafe.Add(a, uint32(g)+23)))
	iu = it - 1
	*(*uint8)(unsafe.Add(a, uint32(g)+23)) = uint8(iu)
	m.G0 = h - -64
	goto c
bg:
	dl = ar
	x = l0 + 844
	ef = ee
bs:
	hm = *(*int32)(unsafe.Add(a, uint32(x)))
	jp = *(*int64)(unsafe.Add(a, uint32(hm)+8))
	hn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(x-20))))
	dm = hn + ho*48
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+21)))
	if hp&64 == 0 {
		goto B
	}
	dn = *(*int32)(unsafe.Add(a, uint32(dm+8)+44))
	bi = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	hq = *(*int32)(unsafe.Add(a, uint32(dn)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+20))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	do = bi + hs - 1
	bj = *(*int32)(unsafe.Add(a, uint32(d)+108))
	ht = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if ht <= bj {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bj + 1
	hw = *(*int32)(unsafe.Add(a, uint32(d)+104))
	at = hw + bj*20
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = do
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bi
	*(*int64)(unsafe.Add(a, uint32(at))) = 77
B:
	dp = *(*int32)(unsafe.Add(a, uint32(x-80)))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+108))
	hx = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if hx <= bk {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bk + 1
	hA = *(*int32)(unsafe.Add(a, uint32(d)+104))
	au = hA + bk*20
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = dp
	*(*int32)(unsafe.Add(a, uint32(au))) = 138
bv:
	bl = *(*int32)(unsafe.Add(a, uint32(x-76)))
	if bl == 0 {
		goto C
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+108))
	hB = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if hB <= bm {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bm + 1
	hE = *(*int32)(unsafe.Add(a, uint32(d)+104))
	av = hE + bm*20
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(av))) = 138
C:
	eg = ef | jp
	ds = dl - 1
	if ds != 0 {
		dl = ds
		x = x + 96
		ef = eg
		goto bs
	}
	eh = eg
	goto bh
bt:
	hu = Fn20127(m, d, 77, 0, bi, do)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	goto B
bu:
	dq = 0
	hy = Fn20127(m, d, 138, dp, dq, dq)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	goto bv
bw:
	dr = 0
	hC = Fn20127(m, d, 138, bl, dr, dr)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	goto C
bj:
	hI = int32(*(*uint16)(unsafe.Add(a, uint32(aw-28))))
	if hI != 8192 {
		y = O
		goto h
	}
	goto bk
bl:
	dy = 0
	hR = Fn20127(m, d, 138, bp, dy, dy)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	goto A
bm:
	dz = *(*int32)(unsafe.Add(a, uint32(g)+48))
	p = dz + 1
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = p
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(br)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(o)+8))
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+28)))
	if hX&128 == 0 {
		goto bx
	}
	dD = bt + 8
by:
	aA = *(*int32)(unsafe.Add(a, uint32(dD)))
	h2 = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+55)))
	if h2&3 != 2 {
		dD = aA + 20
		goto by
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+50)))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dz + aB
	if aB == 0 {
		goto bz
	}
	bv = 0
	bw = p
bA:
	h3 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	h4 = int32(*(*int16)(unsafe.Add(a, uint32(h3+bv))))
	Fn20645(m, d, bt, bs, h4, bw)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	dE = bv + 2
	if aB<<1 != dE {
		bv = dE
		bw = bw + 1
		goto bA
	}
	u = aB
i:
	dF = *(*int32)(unsafe.Add(a, uint32(as)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+108))
	h6 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if h6 <= aC {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = aC + 1
	h9 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	R = h9 + aC*20
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = dF
	*(*int32)(unsafe.Add(a, uint32(R))) = 64834
	dG = aC
bC:
	dH = *(*int32)(unsafe.Add(a, uint32(as)))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+108))
	ia = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if ia <= bx {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bx + 1
	id = *(*int32)(unsafe.Add(a, uint32(d)+104))
	S = id + bx*20
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = dA
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = dH
	*(*int32)(unsafe.Add(a, uint32(S))) = 64797
bE:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+108))
	ie = *(*int32)(unsafe.Add(a, uint32(d)))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(ie)+87)))
	if ig != 0 {
		goto bF
	}
	ih = *(*int32)(unsafe.Add(a, uint32(d)+104))
	dI = ih + dG*20
bG:
	*(*int32)(unsafe.Add(a, uint32(dI)+8)) = aD
	dJ = *(*int32)(unsafe.Add(a, uint32(as)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(as)+8))
	ii = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if ii <= aD {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = aD + 1
	il = *(*int32)(unsafe.Add(a, uint32(d)+104))
	T = il + aD*20
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = dL
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = dL
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = dJ
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = dK
	*(*int32)(unsafe.Add(a, uint32(T))) = 10
bI:
	Fn20617(m, br)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	goto bn
bx:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+108))
	hY = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if !(hY <= bu) {
		dB = 1
		*(*int32)(unsafe.Add(a, uint32(d)+108)) = bu + dB
		h1 = *(*int32)(unsafe.Add(a, uint32(d)+104))
		Q = h1 + bu*20
		dC = 0
		*(*int32)(unsafe.Add(a, uint32(Q)+16)) = dC
		*(*int32)(unsafe.Add(a, uint32(Q)+12)) = dC
		*(*int32)(unsafe.Add(a, uint32(Q)+8)) = p
		*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bs
		*(*int32)(unsafe.Add(a, uint32(Q))) = 137
		u = dB
		goto i
	}
	hZ = Fn20127(m, d, 137, bs, p, 0)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	u = 1
	goto i
bz:
	u = 0
	goto i
bB:
	h7 = Fn20116(m, d, 66, dF, 0, p, u)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	dG = h7
	goto bC
bD:
	ib = Fn20116(m, d, 29, dH, dA, p, u)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	goto bE
bF:
	dI = 25704920
	goto bG
bH:
	ij = Fn20127(m, d, 10, dK, dJ, 0)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	goto bI
bo:
	in = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn19924(m, in, y)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	goto bp
bq:
	dN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ip = *(*int32)(unsafe.Add(a, uint32(dN)))
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(ip)+87)))
	if iq != 0 {
		goto bJ
	}
	ir = *(*int32)(unsafe.Add(a, uint32(dN)+104))
	dO = ir + dM*20
bK:
	is = *(*int32)(unsafe.Add(a, uint32(dO)+8))
	dP = is
	goto br
bJ:
	dO = 25704920
	goto bK
av:
	bz = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ix = *(*int32)(unsafe.Add(a, uint32(bA)))
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(ix)+87)))
	if iy == 0 {
		goto bL
	}
	dQ = 25704920
bM:
	iA = *(*int32)(unsafe.Add(a, uint32(f)))
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(iA)+87)))
	if iB != 0 {
		goto c
	}
	dR = *(*int32)(unsafe.Add(a, uint32(bA)+108))
	if dR <= bz {
		goto c
	}
	iC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(by)+44))
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+12))
	l = dQ
	dS = dR - bz
bN:
	bB = l + 4
	iF = *(*int32)(unsafe.Add(a, uint32(bB)))
	if iF != iC {
		goto j
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if dT != 137 {
		goto bO
	}
	iJ = 128
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(iJ)
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
j:
	dX = dS - 1
	if dX != 0 {
		l = l + 20
		dS = dX
		goto bN
	}
	goto c
bL:
	iz = *(*int32)(unsafe.Add(a, uint32(bA)+104))
	dQ = iz + bz*20
	goto bM
bO:
	if dT != 96 {
		goto j
	}
	iG = 82
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(iG)
	dU = 2
	*(*uint16)(unsafe.Add(a, uint32(l+dU))) = uint16(dU)
	dV = l + 8
	iH = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = l + 12
	iI = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = iI
	*(*int32)(unsafe.Add(a, uint32(dW))) = 0
	*(*int32)(unsafe.Add(a, uint32(bB))) = iE + iH
	goto j
aw:
	dZ = aE + 32
	goto ax
az:
	*(*int64)(unsafe.Add(a, uint32(aF)+4)) = -1
	goto aA
aB:
	iV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bE = iV + d2*20
	goto aC
bP:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bM
	jc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = jc
	goto d
aE:
	if bF == 137 {
		i9 = 144
		*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(i9)
		ja = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(k)+4)) = ja
		goto d
	}
	if bF != 96 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(k)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(bC)+28))
	if d3&128 != 0 {
		goto bQ
	}
	bI = base.I32_extend16_s(bG)
	if bI < 0 {
		aG = bI
		goto k
	}
	if d3&32 == 0 {
		aG = bI
		goto k
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	bJ = i1 + 10
	d5 = -1
	d6 = bG
bR:
	i2 = int32(*(*uint16)(unsafe.Add(a, uint32(bJ))))
	d7 = 1
	d8 = d5 + d7
	bK = int32(uint32(i2)>>5)&d7 + d6
	if d8 < base.I32_extend16_s(bK) {
		bJ = bJ + 12
		d5 = d8
		d6 = bK
		goto bR
	}
	aG = bK
k:
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(U)+52)))
	if d9 != 0 {
		goto bS
	}
bT:
	bN = *(*int32)(unsafe.Add(a, uint32(aE)+40))
	if bN&67108928 == 0 {
		goto d
	}
	if bN&64 != 0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+40)) = bN & -67108929
	i6 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	i7 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+40)))
	Fn20793(m, f, i6-1, aJ, e, i7)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	goto d
bQ:
	d4 = bC + 8
bV:
	bH = *(*int32)(unsafe.Add(a, uint32(d4)))
	iY = int32(*(*uint16)(unsafe.Add(a, uint32(bH)+55)))
	if iY&3 != 2 {
		d4 = bH + 20
		goto bV
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	i0 = int32(*(*uint16)(unsafe.Add(a, uint32(iZ+bG<<1))))
	aG = i0
	goto k
bS:
	i3 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bL = i3
	bM = 0
bW:
	i4 = int32(*(*uint16)(unsafe.Add(a, uint32(bL))))
	if aG&65535 == i4 {
		goto bP
	}
	ea = bM + 1
	if d9 != ea {
		bL = bL + 2
		bM = ea
		goto bW
	}
	goto bT
bU:
	Fn19984(m, f, 8589753, 0)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 2
	goto d
aF:
	Fn20684(m, aH, b, ed)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	goto v
	goto v
}
func Fn26620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, bE, an, j, ao, L, aQ, aR, ap, aS, aT, h, k, N, d, O int32
	var aU, i, l, P, aV, aW, aX, e, b, bF, bG, bH, aY, aZ, a0, a1 int32
	var t, bI, o, bJ, a2, a3, a4, Q, aq, bK, R, S, a5, y, ar, a6 int32
	var as, bL, at, bM, a7, T, a8, au, bN, U, V, a9, z, p, av, bO int32
	var aw, bP, ba, W, bb, ax, bQ, X, Y, bc, A, u, ay, f, c, bR int32
	var bS, bT, bd, be, bf, bg, v, bU, q, bV, bh, bi, bj, Z, az, bW int32
	var aa, ab, bk, B, aA, bl, aB, bX, aC, bY, bm, ac, bn, aD, bZ, ad int32
	var ae, bo, C, r, aE, b0, aF, b1, bp, af, bq, aG, b2, ag, ah, br int32
	var D, w, aH, g, aI, bs, b3, bt, E, bu, b4, b5, aJ, b6, bv, ai int32
	var b7, b8, b9, ca, F, bw, G, H, bx, n, x, by, aj, aK, bz, aL int32
	var cb, cc, cd, ce, aM, cf, aN, I, cg, bA, ak, bB, bC, aO, ch, al int32
	var am, bD, J, aP, ci, cj, ck, cl, s int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bK, bL, bN, bO, bQ, bW, bX, bZ, b0, b2, b9, ch, ck
	K = 0
	bE = m.G0
	an = bE - 320
	m.G0 = an
	if K < l2 {
		goto r
	}
	if 0 <= l2 {
		s = K
		goto b
	}
	aI = 0
s:
	bs = aI + 2
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(l1+aI))))
	if b3 != 0 {
		aI = bs
		goto s
	}
	bt = (bs - 2) >> 1
	if bt == 0 {
		s = K
		goto b
	}
	E = bt
t:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if bu != 0 {
		goto u
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aJ == 0 {
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if b6 == 0 {
		goto n
	}
	if l3 != 0 {
		goto v
	}
	bv = 41
w:
	ai = Fn26686(m, an, l0, aJ, bv)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto e
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ai)+180))
	if b8 != 0 {
		goto x
	}
	b9 = Fn26687(m, ai)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto e
	}
n:
	F = K
y:
	bw = 1
	G = F + bw
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l1+F<<(uint(bw)%32)))))
	if H&64512 != 55296 {
		n = H
		x = G
		goto m
	}
	if E == G {
		n = H
		x = G
		goto m
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(l1+G<<1))))
	if bx&64512 != 56320 {
		n = H
		x = G
		goto m
	}
	n = H<<10 + bx - 56613888
	x = F + 2
m:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if by == 0 {
		goto z
	}
	aL = by
A:
	cb = *(*int32)(unsafe.Add(a, uint32(aL)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	cd = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, aL, n)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto e
	}
	aP = cd
o:
	if aP != base.B2i32(l3 != 0) {
		s = F
		goto b
	}
	if x < E {
		F = x
		goto y
	}
	s = x
b:
	m.G0 = an + 320
	return s
r:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j == 0 {
		E = l2
		goto t
	}
	ao = 1
	L = l1 + l2<<(uint(ao)%32)
	aQ = j + 776
	aR = j + 520
	ap = 4
	aS = j + ap
	aT = j + 264
	h = *(*int32)(unsafe.Add(a, uint32(j)+832))
	k = *(*int32)(unsafe.Add(a, uint32(j)+828))
	N = (h + k) >> (uint(ao) % 32)
	d = *(*int32)(unsafe.Add(a, uint32(j)+848))
	O = 2
	aU = d + k<<(uint(O)%32)
	i = *(*int32)(unsafe.Add(a, uint32(j)+844))
	l = *(*int32)(unsafe.Add(a, uint32(j)+840))
	P = (i + l) >> (uint(ao) % 32)
	aV = d + l<<(uint(O)%32)
	aW = d + h<<(uint(O)%32) - ap
	aX = d + i<<(uint(O)%32) - ap
	if l3 == 0 {
		goto B
	}
	f = l1
C:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if uint32(c) <= 255 {
		goto D
	}
	if uint32(c) <= 2047 {
		goto E
	}
	if uint32((c - -8192)&65535) <= 63487 {
		goto F
	}
	if 56319 < uint32(c) {
		goto p
	}
	aA = f + 2
	if aA == L {
		goto p
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	if 64511 < uint32((bl - -8192)&65535) {
		goto G
	}
p:
	aB = *(*int32)(unsafe.Add(a, uint32(aU)))
	bX = base.B2i32(c < aB)
	if c < aB {
		goto H
	}
	aC = h
I:
	if c < aB {
		C = aC
		goto f
	}
	if h <= k {
		C = aC
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aW)))
	if bY <= c {
		C = h
		goto f
	}
	if k == N {
		C = h
		goto f
	}
	bm = h
	ac = N
	bn = k
J:
	aD = *(*int32)(unsafe.Add(a, uint32(d+ac<<2)))
	bZ = base.B2i32(c < aD)
	if c < aD {
		goto K
	}
	ad = ac
L:
	if c < aD {
		goto M
	}
	ae = bm
N:
	bo = (ad + ae) >> 1
	if ad != bo {
		bm = ae
		ac = bo
		bn = ad
		goto J
	}
	C = ae
f:
	if C&1 != 0 {
		w = f
		goto c
	}
	g = f
a:
	s = (g - l1) >> 1
	goto b
B:
	e = l1
O:
	b = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if uint32(b) <= 255 {
		goto P
	}
	if uint32(b) <= 2047 {
		goto Q
	}
	if uint32((b - -8192)&65535) <= 63487 {
		goto R
	}
	if 56319 < uint32(b) {
		goto q
	}
	ar = e + 2
	if ar == L {
		goto q
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	if 64511 < uint32((a6 - -8192)&65535) {
		goto S
	}
q:
	as = *(*int32)(unsafe.Add(a, uint32(aU)))
	bL = base.B2i32(b < as)
	if b < as {
		goto T
	}
	at = h
U:
	if b < as {
		z = at
		goto g
	}
	if h <= k {
		z = at
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aW)))
	if bM <= b {
		z = h
		goto g
	}
	if k == N {
		z = h
		goto g
	}
	a7 = h
	T = N
	a8 = k
V:
	au = *(*int32)(unsafe.Add(a, uint32(d+T<<2)))
	bN = base.B2i32(b < au)
	if b < au {
		goto W
	}
	U = T
X:
	if b < au {
		goto Y
	}
	V = a7
Z:
	a9 = (U + V) >> 1
	if U != a9 {
		a7 = V
		T = a9
		a8 = U
		goto V
	}
	z = V
g:
	if z&1 == 0 {
		u = e
		goto d
	}
	g = e
	goto a
d:
	ay = u + 2
	if uint32(ay) < uint32(L) {
		e = ay
		goto O
	}
	g = ay
	goto a
P:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(b+aS))))
	if bF == 0 {
		u = e
		goto d
	}
	g = e
	goto a
Q:
	bG = *(*int32)(unsafe.Add(a, uint32(aT+b&63<<2)))
	if int32(uint32(bG)>>(uint(int32(uint32(b)>>6))%32))&1 == 0 {
		u = e
		goto d
	}
	g = e
	goto a
R:
	bH = *(*int32)(unsafe.Add(a, uint32(aR+int32(uint32(b)>>4)&252)))
	aY = int32(uint32(b) >> 12)
	aZ = int32(uint32(bH)>>(uint(aY)%32)) & 65537
	if uint32(aZ) <= 1 {
		goto aa
	}
	a0 = 2
	a1 = aQ + aY<<(uint(a0)%32)
	t = *(*int32)(unsafe.Add(a, uint32(a1)))
	bI = *(*int32)(unsafe.Add(a, uint32(d+t<<(uint(a0)%32))))
	if b < bI {
		goto ab
	}
	o = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if o <= t {
		y = o
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d+o<<2-4)))
	if bJ <= b {
		y = o
		goto h
	}
	a2 = (o + t) >> 1
	if a2 == t {
		y = o
		goto h
	}
	a3 = o
	a4 = t
	Q = a2
ac:
	aq = *(*int32)(unsafe.Add(a, uint32(d+Q<<2)))
	bK = base.B2i32(b < aq)
	if b < aq {
		goto ad
	}
	R = Q
ae:
	if b < aq {
		goto af
	}
	S = a3
ag:
	a5 = (R + S) >> 1
	if R != a5 {
		a3 = S
		a4 = R
		Q = a5
		goto ac
	}
	y = S
h:
	if y&1 == 0 {
		u = e
		goto d
	}
	g = e
	goto a
aa:
	if aZ == 0 {
		u = e
		goto d
	}
	g = e
	goto a
ab:
	y = t
	goto h
ad:
	R = a4
	goto ae
af:
	S = Q
	goto ag
S:
	p = b<<10 + a6 - 56613888
	av = *(*int32)(unsafe.Add(a, uint32(aV)))
	bO = base.B2i32(p < av)
	if p < av {
		goto ah
	}
	aw = i
ai:
	if p < av {
		A = aw
		goto i
	}
	if i <= l {
		A = aw
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aX)))
	if bP <= p {
		A = i
		goto i
	}
	if l == P {
		A = i
		goto i
	}
	ba = i
	W = P
	bb = l
aj:
	ax = *(*int32)(unsafe.Add(a, uint32(d+W<<2)))
	bQ = base.B2i32(p < ax)
	if p < ax {
		goto ak
	}
	X = W
al:
	if p < ax {
		goto am
	}
	Y = ba
an:
	bc = (X + Y) >> 1
	if X != bc {
		ba = Y
		W = bc
		bb = X
		goto aj
	}
	A = Y
i:
	if A&1 != 0 {
		g = e
		goto a
	}
	u = ar
	goto d
T:
	at = k
	goto U
W:
	U = a8
	goto X
Y:
	V = T
	goto Z
ah:
	aw = l
	goto ai
ak:
	X = bb
	goto al
am:
	Y = W
	goto an
ao:
	g = aH
	goto a
c:
	aH = w + 2
	if uint32(aH) < uint32(L) {
		f = aH
		goto C
	}
	goto ao
D:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c+aS))))
	if bR != 0 {
		w = f
		goto c
	}
	g = f
	goto a
E:
	bS = *(*int32)(unsafe.Add(a, uint32(aT+c&63<<2)))
	if int32(uint32(bS)>>(uint(int32(uint32(c)>>6))%32))&1 != 0 {
		w = f
		goto c
	}
	g = f
	goto a
F:
	bT = *(*int32)(unsafe.Add(a, uint32(aR+int32(uint32(c)>>4)&252)))
	bd = int32(uint32(c) >> 12)
	be = int32(uint32(bT)>>(uint(bd)%32)) & 65537
	if uint32(be) <= 1 {
		goto ap
	}
	bf = 2
	bg = aQ + bd<<(uint(bf)%32)
	v = *(*int32)(unsafe.Add(a, uint32(bg)))
	bU = *(*int32)(unsafe.Add(a, uint32(d+v<<(uint(bf)%32))))
	if c < bU {
		goto aq
	}
	q = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if q <= v {
		B = q
		goto j
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d+q<<2-4)))
	if bV <= c {
		B = q
		goto j
	}
	bh = (q + v) >> 1
	if bh == v {
		B = q
		goto j
	}
	bi = q
	bj = v
	Z = bh
ar:
	az = *(*int32)(unsafe.Add(a, uint32(d+Z<<2)))
	bW = base.B2i32(c < az)
	if c < az {
		goto as
	}
	aa = Z
at:
	if c < az {
		goto au
	}
	ab = bi
av:
	bk = (aa + ab) >> 1
	if aa != bk {
		bi = ab
		bj = aa
		Z = bk
		goto ar
	}
	B = ab
j:
	if B&1 != 0 {
		w = f
		goto c
	}
	g = f
	goto a
ap:
	if be != 0 {
		w = f
		goto c
	}
	g = f
	goto a
aq:
	B = v
	goto j
as:
	aa = bj
	goto at
au:
	ab = Z
	goto av
G:
	r = c<<10 + bl - 56613888
	aE = *(*int32)(unsafe.Add(a, uint32(aV)))
	b0 = base.B2i32(r < aE)
	if r < aE {
		goto aw
	}
	aF = i
ax:
	if r < aE {
		D = aF
		goto k
	}
	if i <= l {
		D = aF
		goto k
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if b1 <= r {
		D = i
		goto k
	}
	if l == P {
		D = i
		goto k
	}
	bp = i
	af = P
	bq = l
ay:
	aG = *(*int32)(unsafe.Add(a, uint32(d+af<<2)))
	b2 = base.B2i32(r < aG)
	if r < aG {
		goto az
	}
	ag = af
aA:
	if r < aG {
		goto aB
	}
	ah = bp
aC:
	br = (ag + ah) >> 1
	if ag != br {
		bp = ah
		af = br
		bq = ag
		goto ay
	}
	D = ah
k:
	if D&1 == 0 {
		g = f
		goto a
	}
	w = aA
	goto c
H:
	aC = k
	goto I
K:
	ad = bn
	goto L
M:
	ae = ac
	goto N
aw:
	aF = l
	goto ax
az:
	ag = bq
	goto aA
aB:
	ah = af
	goto aC
u:
	b4 = Fn26688(m, bu, l1, E, l3)
	a = m.M
	b5 = m.ExcPending
	if b5 == 0 {
		s = b4
		goto b
	}
e:
	return 0
x:
	ci = Fn26688(m, ai, l1, E, l3)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto e
	}
	ck = Fn26687(m, ai)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto e
	}
	s = ci
	goto b
v:
	bv = 42
	goto w
aD:
	if 1114111 < n {
		aP = 0
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(aM)))
	if n < cf {
		J = 0
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	I = aN - 1
	if aN < 2 {
		J = I
		goto l
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aM+aN<<2-8)))
	if cg <= n {
		J = I
		goto l
	}
	bA = int32(uint32(I) >> 1)
	if bA == 0 {
		J = I
		goto l
	}
	ak = bA
	bB = 0
	bC = I
aE:
	aO = *(*int32)(unsafe.Add(a, uint32(aM+ak<<2)))
	ch = base.B2i32(n < aO)
	if n < aO {
		goto aF
	}
	al = ak
aG:
	if n < aO {
		goto aH
	}
	am = bC
aI:
	bD = int32(uint32(al+am) >> 1)
	if al != bD {
		ak = bD
		bB = al
		bC = am
		goto aE
	}
	J = am
l:
	aP = J & 1
	goto o
z:
	aj = l0
aJ:
	aK = *(*int32)(unsafe.Add(a, uint32(aj)+48))
	if aK == 0 {
		goto aD
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aK)+28))
	if bz == 0 {
		aj = aK + 4
		goto aJ
	}
	aL = bz
	goto A
aF:
	al = bB
	goto aG
aH:
	am = ak
	goto aI
}
func Fn26648(m *base.Module, l0 int32) int32 {
	a := m.M
	var bj, dy, dz, dA, c, dB, bk, dC, bl, dD, dE, dF, bm, dG, bn, dH int32
	var dI, dJ, aG, dK, dL, dM, dN, dO, dP, b, dQ, i, aH, bo, dR, u int32
	var dS, bp, T, bq, br, aI, dT, U, V, bs, D, W, E, bt, bu, v int32
	var dU, dV, l, dW, bv, bw, bx, X, aJ, dX, Y, Z, by, F, bz, dY int32
	var w, dZ, n, d0, bA, bB, bC, aa, aK, d1, ab, ac, bD, G, d2, ad int32
	var aL, H, aM, bE, bF, d3, ae, bG, bH, bI, bJ, bK, bL, bM, d4, d5 int32
	var bN, bO, af, ag, bP, bQ, aN, aO, bR, aP, aQ, k, I, J, x, bS int32
	var o, d, bT, ah, e, bU, d6, K, y, aR, ai, bV, d7, bW, aS, p int32
	var bX, d8, bY, bZ, d9, b0, ea, b1, eb, b2, aT, aj, b3, ec, b4, b5 int32
	var aU, L, ed, b6, ee, b7, ef, b8, eg, b9, aV, ak, ca, al, aW, N int32
	var eh, cb, ei, cc, ej, cd, ek, ce, z, cf, cg, q, ch, el, ci, cj int32
	var em, ck, en, cl, eo, aX, cm, am, cn, ep, co, cp, aY, aZ, eq, cq int32
	var er, a0, a1, cr, cs, a2, ct, cu, cv, j, O, a3, an, a4, r, cw int32
	var f, cx, es, cy, cz, a5, ao, cA, a6, P, A, g, cB, ap, h, cC int32
	var et, Q, B, a7, aq, cD, eu, cE, a8, s, cF, ev, cG, cH, ew, cI int32
	var ex, cJ, ey, cK, a9, ar, cL, ez, cM, cN, ba, R, eA, cO, eB, cP int32
	var eC, cQ, eD, cR, bb, as, cS, at, bc, S, eE, cT, eF, cU, eG, cV int32
	var eH, cW, C, cX, cY, t, cZ, eI, c0, c1, eJ, c2, eK, c3, eL, bd int32
	var c4, au, c5, eM, c6, c7, eN, c8, av, aw, c9, da, be, eO, db, eP int32
	var dc, dd, eQ, bf, ax, de, eR, ay, df, eS, dg, eT, dh, eU, di, bg int32
	var az, dj, eV, aA, dk, eW, dl, eX, dm, eY, dn, bh, aB, do, eZ, aC int32
	var aD, dp, e0, dq, e1, dr, e2, ds, bi, aE, dt, e3, aF, du, e4, dv int32
	var e5, dw, e6, dx, e7 int32
	_, _, _ = dT, dX, d1
	bj = 0
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if dy|dz != 0 {
		goto d
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if dA&1 != 0 {
		goto d
	}
	c = Fn26642(m, l0)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if bk == 0 {
		goto i
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if dC == 0 {
		goto i
	}
	bl = Fn25472(m, 320)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if bl == 0 {
		goto m
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aG = Fn26686(m, bl, c, dJ, 63)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aG
	dL = *(*int32)(unsafe.Add(a, uint32(aG)+180))
	if dL != 0 {
		goto d
	}
	dM = Fn26687(m, aG)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	Fn24939(m, dM)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
n:
	b = Fn25472(m, 856)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if b != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	Fn26605(m, c)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
d:
	return l0
i:
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if dP != 0 {
		goto d
	}
	goto n
a:
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if dE != 0 {
		goto j
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(dF))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	bm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bm != 0 {
		goto p
	}
q:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if bn == 0 {
		goto j
	}
	Fn27068(m, bn)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
j:
	dI = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(dI)
	return l0
p:
	Fn25474(m, bm)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	goto q
o:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+852)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = 24308980
	bo = 0
	base.MemoryFill(m, b+4, bo, int32(256))
	base.MemoryFill(m, b+264, bo, int32(512))
	dR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 2048 < dR {
		D = bj
		goto e
	}
	u = aH - 1
	if aH < 2 {
		D = u
		goto e
	}
	dS = *(*int32)(unsafe.Add(a, uint32(i+u<<2-4)))
	if dS < 2049 {
		D = u
		goto e
	}
	bp = int32(uint32(u) >> 1)
	if bp == 0 {
		D = u
		goto e
	}
	T = bp
	bq = u
	br = bj
r:
	aI = *(*int32)(unsafe.Add(a, uint32(i+T<<2)))
	dT = base.B2i32(2048 < aI)
	if 2048 < aI {
		goto s
	}
	U = T
t:
	if 2048 < aI {
		goto u
	}
	V = bq
v:
	bs = (U + V) >> 1
	if U != bs {
		T = bs
		bq = V
		br = U
		goto r
	}
	D = V
e:
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = D
	W = 1
w:
	E = W << 12
	bt = 2
	bu = b + 776 + W<<(uint(bt)%32)
	v = *(*int32)(unsafe.Add(a, uint32(bu-4)))
	dU = *(*int32)(unsafe.Add(a, uint32(i+v<<(uint(bt)%32))))
	if E < dU {
		goto x
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+852))
	l = dV - 1
	if l <= v {
		F = l
		goto f
	}
	dW = *(*int32)(unsafe.Add(a, uint32(i+l<<2-4)))
	if dW <= E {
		F = l
		goto f
	}
	bv = (v + l) >> 1
	if bv == v {
		F = l
		goto f
	}
	bw = v
	bx = l
	X = bv
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(i+X<<2)))
	dX = base.B2i32(E < aJ)
	if E < aJ {
		goto z
	}
	Y = X
A:
	if E < aJ {
		goto B
	}
	Z = bx
C:
	by = (Y + Z) >> 1
	if Y != by {
		bw = Y
		bx = Z
		X = by
		goto y
	}
	F = Z
f:
	*(*int32)(unsafe.Add(a, uint32(bu))) = F
	bz = W + 1
	if bz != 17 {
		W = bz
		goto w
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)+852))
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = dY - 1
	w = *(*int32)(unsafe.Add(a, uint32(b)+836))
	dZ = *(*int32)(unsafe.Add(a, uint32(i+w<<2)))
	if 65533 < dZ {
		goto D
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if n <= w {
		G = n
		goto g
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(i+n<<2-4)))
	if d0 < 65534 {
		G = n
		goto g
	}
	bA = (w + n) >> 1
	if bA == w {
		G = n
		goto g
	}
	bB = w
	bC = n
	aa = bA
E:
	aK = *(*int32)(unsafe.Add(a, uint32(i+aa<<2)))
	d1 = base.B2i32(65533 < aK)
	if 65533 < aK {
		goto F
	}
	ab = aa
G:
	if 65533 < aK {
		goto H
	}
	ac = bC
I:
	bD = (ab + ac) >> 1
	if ab != bD {
		bB = ab
		bC = ac
		aa = bD
		goto E
	}
	G = ac
g:
	d2 = G & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+260)) = uint8(d2)
	ad = 0
J:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+848))
	H = *(*int32)(unsafe.Add(a, uint32(aL+ad<<2)))
	aM = ad + 1
	bE = *(*int32)(unsafe.Add(a, uint32(b)+852))
	if bE <= aM {
		goto K
	}
	bF = 2
	d3 = *(*int32)(unsafe.Add(a, uint32(aL+aM<<(uint(bF)%32))))
	ae = d3
	bG = ad + bF
L:
	if 255 < H {
		bN = aL
		bO = bE
		goto M
	}
	bH = H + 1
	if bH < ae {
		goto N
	}
	bI = bH
O:
	bJ = H ^ -1 + bI
	bK = 255 - H
	if uint32(bJ) < uint32(bK) {
		goto P
	}
	bL = bK
Q:
	bM = bL + 1
	if bM != 0 {
		goto R
	}
S:
	if ae < 257 {
		ad = bG
		goto J
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+852))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+848))
	bN = d5
	bO = d4
M:
	af = 1
	ag = bN
T:
	if bO <= af {
		goto U
	}
	bP = af + 2
	bQ = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if bQ < 129 {
		af = bP
		ag = ag + 8
		goto T
	}
	aN = bQ
	aO = bP - 1
V:
	bR = 128
	aP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if aP <= bR {
		goto W
	}
	aQ = aP
X:
	if aP <= 2047 {
		goto Y
	}
	cr = aN
	cs = aO
	a2 = aQ
Z:
	if 65535 < uint32(a2) {
		goto k
	}
	ct = cr
	cu = cs
	cv = a2
aa:
	j = b + 520
	O = 2048
	a3 = ct
	an = cu
	a4 = cv
ab:
	if O < a4 {
		goto ac
	}
	r = O
ad:
	cw = 65536
	if cw <= a3 {
		goto ae
	}
	f = a3
af:
	if f <= r {
		av = O
		aw = f
		goto h
	}
	if r&63 != 0 {
		goto ag
	}
	a5 = O
	ao = r
ah:
	if f <= ao {
		av = a5
		aw = f
		goto h
	}
	cA = f & -64
	if ao < cA {
		goto ai
	}
aj:
	if f&63 == 0 {
		av = a5
		aw = f
		goto h
	}
	c7 = j + int32(uint32(f)>>4)&252
	eN = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = int32(int64(eN) | int64(int32(65537)<<(uint(int32(uint32(f)>>12))%32)))
	c8 = cA - -64
	av = c8
	aw = c8
h:
	if aw == 65536 {
		goto k
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+848))
	da = *(*int32)(unsafe.Add(a, uint32(c9+an<<2)))
	be = an + 1
	eO = *(*int32)(unsafe.Add(a, uint32(b)+852))
	if eO <= be {
		goto ak
	}
	db = 2
	eP = *(*int32)(unsafe.Add(a, uint32(c9+be<<(uint(db)%32))))
	dc = eP
	dd = an + db
al:
	if da < 65536 {
		O = av
		a3 = dc
		an = dd
		a4 = da
		goto ab
	}
k:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+260)))
	if eQ != 0 {
		goto am
	}
	bi = 0
an:
	aE = bi + b
	dt = aE + 648
	e3 = *(*int32)(unsafe.Add(a, uint32(dt)))
	aF = -536879105
	*(*int32)(unsafe.Add(a, uint32(dt))) = e3 & aF
	du = aE + 652
	e4 = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(du))) = e4 & aF
	dv = aE + 656
	e5 = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = e5 & aF
	dw = aE + 660
	e6 = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = e6 & aF
	dx = bi + 16
	if dx != 128 {
		bi = dx
		goto an
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
	return l0
s:
	U = br
	goto t
u:
	V = T
	goto v
x:
	F = v
	goto f
z:
	Y = bw
	goto A
B:
	Z = X
	goto C
D:
	G = w
	goto g
F:
	ab = bB
	goto G
H:
	ac = aa
	goto I
K:
	ae = 1114112
	bG = aM
	goto L
N:
	bI = ae
	goto O
P:
	bL = bJ
	goto Q
R:
	base.MemoryFill(m, H+(b+4), int32(1), bM)
	goto S
U:
	aN = 1114112
	aO = af
	goto V
W:
	aQ = bR
	goto X
Y:
	k = b + 264
	I = aN
	J = aO
	x = aQ
ao:
	bS = 2048
	if bS <= I {
		goto ap
	}
	o = I
aq:
	d = x & 63
	bT = 1
	ah = x >> 6
	e = bT << (uint(ah) % 32)
	if o == x+bT {
		goto ar
	}
	K = o & 63
	y = o >> 6
	if y == ah {
		goto as
	}
	if d != 0 {
		goto at
	}
	aV = ah
au:
	if aV < y {
		goto av
	}
aw:
	if K == 0 {
		goto b
	}
	if y == 32 {
		goto ax
	}
	z = int32(1) << (uint(y) % 32)
ay:
	cf = o & 3
	cg = 0
	if 4 <= uint32(K) {
		goto az
	}
	cm = cg
aA:
	am = k + cm<<2
	cn = cf
aB:
	ep = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ep | z
	co = cn - 1
	if co != 0 {
		am = am + 4
		cn = co
		goto aB
	}
b:
	if 2048 < I {
		goto aC
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+848))
	aY = *(*int32)(unsafe.Add(a, uint32(cp+J<<2)))
	aZ = J + 1
	eq = *(*int32)(unsafe.Add(a, uint32(b)+852))
	if eq <= aZ {
		goto aD
	}
	cq = 2
	er = *(*int32)(unsafe.Add(a, uint32(cp+aZ<<(uint(cq)%32))))
	a0 = er
	a1 = J + cq
aE:
	if aY < 2048 {
		I = a0
		J = a1
		x = aY
		goto ao
	}
	cr = a0
	cs = a1
	a2 = aY
	goto Z
ap:
	o = bS
	goto aq
ar:
	bU = k + d<<2
	d6 = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = int32(int64(d6) | int64(e))
	goto b
as:
	if uint32(K) <= uint32(d) {
		goto b
	}
	aR = (o - x) & 3
	if aR != 0 {
		goto aF
	}
	aS = d
aG:
	if 4294967292 < uint32(d-K) {
		goto b
	}
	p = k + aS<<2
	bX = K - aS
aH:
	d8 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = int32(int64(d8) | int64(e))
	bY = 4
	bZ = p + bY
	d9 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = int32(int64(d9) | int64(e))
	b0 = p + 8
	ea = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = int32(int64(ea) | int64(e))
	b1 = p + 12
	eb = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = int32(int64(eb) | int64(e))
	b2 = bX - bY
	if b2 != 0 {
		p = p + 16
		bX = b2
		goto aH
	}
	goto b
aF:
	ai = k + d<<2
	bV = aR
aI:
	d7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = int32(int64(d7) | int64(e))
	bW = bV - 1
	if bW != 0 {
		ai = ai + 4
		bV = bW
		goto aI
	}
	aS = d + aR
	goto aG
at:
	aT = (0 - x) & 3
	if aT != 0 {
		goto aJ
	}
	b5 = d
aK:
	if 3 <= uint32(d^63) {
		goto aL
	}
aM:
	aV = ah + 1
	goto au
aJ:
	aj = k + d<<2
	b3 = aT
aN:
	ec = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = int32(int64(ec) | int64(e))
	b4 = b3 - 1
	if b4 != 0 {
		aj = aj + 4
		b3 = b4
		goto aN
	}
	b5 = d + aT
	goto aK
aL:
	aU = b5 << 2
aO:
	L = k + aU
	ed = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = int32(int64(ed) | int64(e))
	b6 = L + 4
	ee = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = int32(int64(ee) | int64(e))
	b7 = L + 8
	ef = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = int32(int64(ef) | int64(e))
	b8 = L + 12
	eg = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = int32(int64(eg) | int64(e))
	b9 = aU + 16
	if b9 != 256 {
		aU = b9
		goto aO
	}
	goto aM
av:
	ak = -1
	if 32 <= y {
		goto aP
	}
	ca = int32(int64(ak<<(uint(y)%32)) ^ int64(ak))
aQ:
	al = ak << (uint(aV) % 32) & ca
	aW = 0
aR:
	N = k + aW
	eh = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = eh | al
	cb = N + 4
	ei = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = ei | al
	cc = N + 8
	ej = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ej | al
	cd = N + 12
	ek = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ek | al
	ce = aW + 16
	if ce != 256 {
		aW = ce
		goto aR
	}
	goto aw
aP:
	ca = ak
	goto aQ
ax:
	z = -2147483648
	goto ay
az:
	q = k
	ch = cg
aS:
	el = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = el | z
	ci = 4
	cj = q + ci
	em = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = em | z
	ck = q + 8
	en = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = en | z
	cl = q + 12
	eo = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = eo | z
	aX = ch + ci
	if o&60 != aX {
		q = q + 16
		ch = aX
		goto aS
	}
	if cf == 0 {
		goto b
	}
	cm = aX
	goto aA
aC:
	ct = I
	cu = J
	cv = 2048
	goto aa
aD:
	a0 = 1114112
	a1 = aZ
	goto aE
ac:
	r = a4
	goto ad
ae:
	f = cw
	goto af
ag:
	cx = j + int32(uint32(r)>>4)&252
	es = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = int32(int64(es) | int64(int32(65537)<<(uint(int32(uint32(r)>>12))%32)))
	cy = -64
	cz = r&cy - cy
	a5 = cz
	ao = cz
	goto ah
ai:
	a6 = 6
	P = int32(uint32(ao) >> (uint(a6) % 32))
	A = int32(uint32(f) >> (uint(a6) % 32))
	g = P & 63
	cB = 1
	ap = P >> (uint(a6) % 32)
	h = cB << (uint(ap) % 32)
	if A == P+cB {
		goto aT
	}
	Q = A & 63
	B = A >> 6
	if B == ap {
		goto aU
	}
	if g != 0 {
		goto aV
	}
	bb = ap
aW:
	if bb < B {
		goto aX
	}
aY:
	if Q == 0 {
		goto c
	}
	if B == 32 {
		goto aZ
	}
	C = int32(1) << (uint(B) % 32)
a0:
	cX = A & 3
	cY = 0
	if 4 <= uint32(Q) {
		goto a1
	}
	c4 = cY
a2:
	au = j + c4<<2
	c5 = cX
a3:
	eM = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = eM | C
	c6 = c5 - 1
	if c6 != 0 {
		au = au + 4
		c5 = c6
		goto a3
	}
c:
	goto aj
aT:
	cC = j + g<<2
	et = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = int32(int64(et) | int64(h))
	goto c
aU:
	if uint32(Q) <= uint32(g) {
		goto c
	}
	a7 = (A - P) & 3
	if a7 != 0 {
		goto a4
	}
	a8 = g
a5:
	if 4294967292 < uint32(g-Q) {
		goto c
	}
	s = j + a8<<2
	cF = Q - a8
a6:
	ev = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = int32(int64(ev) | int64(h))
	cG = 4
	cH = s + cG
	ew = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = int32(int64(ew) | int64(h))
	cI = s + 8
	ex = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = int32(int64(ex) | int64(h))
	cJ = s + 12
	ey = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = int32(int64(ey) | int64(h))
	cK = cF - cG
	if cK != 0 {
		s = s + 16
		cF = cK
		goto a6
	}
	goto c
a4:
	aq = j + g<<2
	cD = a7
a7:
	eu = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = int32(int64(eu) | int64(h))
	cE = cD - 1
	if cE != 0 {
		aq = aq + 4
		cD = cE
		goto a7
	}
	a8 = g + a7
	goto a5
aV:
	a9 = (0 - P) & 3
	if a9 != 0 {
		goto a8
	}
	cN = g
a9:
	if 3 <= uint32(g^63) {
		goto ba
	}
bb:
	bb = ap + 1
	goto aW
a8:
	ar = j + g<<2
	cL = a9
bc:
	ez = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = int32(int64(ez) | int64(h))
	cM = cL - 1
	if cM != 0 {
		ar = ar + 4
		cL = cM
		goto bc
	}
	cN = g + a9
	goto a9
ba:
	ba = cN << 2
bd:
	R = j + ba
	eA = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = int32(int64(eA) | int64(h))
	cO = R + 4
	eB = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = int32(int64(eB) | int64(h))
	cP = R + 8
	eC = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = int32(int64(eC) | int64(h))
	cQ = R + 12
	eD = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = int32(int64(eD) | int64(h))
	cR = ba + 16
	if cR != 256 {
		ba = cR
		goto bd
	}
	goto bb
aX:
	as = -1
	if 32 <= B {
		goto be
	}
	cS = int32(int64(as<<(uint(B)%32)) ^ int64(as))
bf:
	at = as << (uint(bb) % 32) & cS
	bc = 0
bg:
	S = j + bc
	eE = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = eE | at
	cT = S + 4
	eF = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = eF | at
	cU = S + 8
	eG = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = eG | at
	cV = S + 12
	eH = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = eH | at
	cW = bc + 16
	if cW != 256 {
		bc = cW
		goto bg
	}
	goto aY
be:
	cS = as
	goto bf
aZ:
	C = -2147483648
	goto a0
a1:
	t = j
	cZ = cY
bh:
	eI = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = eI | C
	c0 = 4
	c1 = t + c0
	eJ = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = eJ | C
	c2 = t + 8
	eK = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = eK | C
	c3 = t + 12
	eL = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = eL | C
	bd = cZ + c0
	if A&60 != bd {
		t = t + 16
		cZ = bd
		goto bh
	}
	if cX == 0 {
		goto c
	}
	c4 = bd
	goto a2
ak:
	dc = 1114112
	dd = be
	goto al
am:
	bf = 0
bi:
	ax = bf + b
	de = ax + 264
	eR = *(*int32)(unsafe.Add(a, uint32(de)))
	ay = 3
	*(*int32)(unsafe.Add(a, uint32(de))) = eR | ay
	df = ax + 268
	eS = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(df))) = eS | ay
	dg = ax + 272
	eT = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = eT | ay
	dh = ax + 276
	eU = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = eU | ay
	di = bf + 16
	if di != 256 {
		bf = di
		goto bi
	}
	bg = 0
bj:
	az = bg + b
	dj = az + 520
	eV = *(*int32)(unsafe.Add(a, uint32(dj)))
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(dj))) = eV | aA
	dk = az + 524
	eW = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = eW | aA
	dl = az + 528
	eX = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = eX | aA
	dm = az + 532
	eY = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = eY | aA
	dn = bg + 16
	if dn != 128 {
		bg = dn
		goto bj
	}
	bh = 0
bk:
	aB = bh + b
	do = aB + 648
	eZ = *(*int32)(unsafe.Add(a, uint32(do)))
	aC = -536879105
	aD = 8192
	*(*int32)(unsafe.Add(a, uint32(do))) = eZ&aC | aD
	dp = aB + 652
	e0 = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = e0&aC | aD
	dq = aB + 656
	e1 = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = e1&aC | aD
	dr = aB + 660
	e2 = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = e2&aC | aD
	ds = bh + 16
	if ds != 128 {
		bh = ds
		goto bk
	}
	goto l
	goto l
}
func Fn26649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, bE, ao, h, ap, aN, aq, aO, aP, aQ, aR, f, i, K, d, L int32
	var aS, g, j, N, aT, aU, aV, l, o, b, bF, bG, bH, aW, aX, aY int32
	var aZ, x, bI, p, bJ, a0, a1, a2, O, ar, bK, P, Q, a3, B, a4 int32
	var a5, as, bL, at, bM, a6, R, a7, au, bN, S, T, a8, C, q, av int32
	var bO, aw, bP, U, a9, ba, ax, bQ, V, W, bb, D, r, n, s, c int32
	var bR, bS, bT, bc, bd, be, bf, y, bU, t, bV, bg, bh, bi, X, ay int32
	var bW, Y, Z, bj, E, bk, bl, az, bX, aA, bY, bm, aa, bn, aB, bZ int32
	var ab, ac, bo, F, u, aC, b0, aD, b1, ad, bp, bq, aE, b2, ae, af int32
	var br, G, v, e, aF, bs, b3, bt, ag, bu, b4, b5, aG, b6, bv, ah int32
	var b7, b8, b9, ca, z, bw, ai, H, bx, A, k, by, aj, aH, bz, aI int32
	var cb, cc, cd, ce, aJ, cf, aK, I, cg, bA, ak, bB, bC, aL, ch, al int32
	var am, bD, J, aM, ci, cj, ck, cl, w int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bK, bL, bN, bO, bQ, bW, bX, bZ, b0, b2, b9, ch, ck
	an = 0
	bE = m.G0
	ao = bE - 320
	m.G0 = ao
	if an < l2 {
		goto s
	}
	if 0 <= l2 {
		w = an
		goto b
	}
	aF = 0
t:
	bs = aF + 2
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(l1+aF))))
	if b3 != 0 {
		aF = bs
		goto t
	}
	bt = (bs - 2) >> 1
	if bt == 0 {
		w = an
		goto b
	}
	ag = bt
u:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if bu != 0 {
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aG == 0 {
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if b6 == 0 {
		goto n
	}
	if l3 != 0 {
		goto w
	}
	bv = 25
x:
	ah = Fn26686(m, ao, l0, aG, bv)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto e
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ah)+180))
	if b8 != 0 {
		goto y
	}
	b9 = Fn26687(m, ah)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto e
	}
n:
	z = ag
z:
	bw = 1
	ai = z - bw
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l1+ai<<(uint(bw)%32)))))
	if z < 2 {
		A = ai
		k = H
		goto m
	}
	if H&64512 != 56320 {
		A = ai
		k = H
		goto m
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(l1+z<<1-4))))
	if bx&64512 != 55296 {
		A = ai
		k = H
		goto m
	}
	A = z - 2
	k = H + bx<<10 - 56613888
m:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if by == 0 {
		goto A
	}
	aI = by
B:
	cb = *(*int32)(unsafe.Add(a, uint32(aI)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	cd = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, aI, k)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto e
	}
	aM = cd
o:
	if aM != base.B2i32(l3 != 0) {
		w = z
		goto b
	}
	if 0 < A {
		z = A
		goto z
	}
	w = A
b:
	m.G0 = ao + 320
	return w
s:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == 0 {
		ag = l2
		goto u
	}
	ap = 1
	aN = l1 + l2<<(uint(ap)%32)
	aq = 4
	aO = h + aq
	aP = h + 264
	aQ = h + 776
	aR = h + 520
	f = *(*int32)(unsafe.Add(a, uint32(h)+832))
	i = *(*int32)(unsafe.Add(a, uint32(h)+828))
	K = (f + i) >> (uint(ap) % 32)
	d = *(*int32)(unsafe.Add(a, uint32(h)+848))
	L = 2
	aS = d + i<<(uint(L)%32)
	g = *(*int32)(unsafe.Add(a, uint32(h)+844))
	j = *(*int32)(unsafe.Add(a, uint32(h)+840))
	N = (g + j) >> (uint(ap) % 32)
	aT = d + j<<(uint(L)%32)
	aU = d + f<<(uint(L)%32) - aq
	aV = d + g<<(uint(L)%32) - aq
	if l3 == 0 {
		goto C
	}
	n = aN
D:
	s = n - 2
	c = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if uint32(c) <= 255 {
		goto E
	}
	if uint32(c) <= 2047 {
		goto F
	}
	if uint32((c - -8192)&65535) <= 63487 {
		goto G
	}
	if uint32(c) < 56320 {
		goto p
	}
	if s == l1 {
		goto p
	}
	bk = n - 4
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(bk))))
	if 64511 < uint32((bl+9216)&65535) {
		goto H
	}
p:
	az = *(*int32)(unsafe.Add(a, uint32(aS)))
	bX = base.B2i32(c < az)
	if c < az {
		goto I
	}
	aA = f
J:
	if c < az {
		F = aA
		goto f
	}
	if f <= i {
		F = aA
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aU)))
	if bY <= c {
		F = f
		goto f
	}
	if i == K {
		F = f
		goto f
	}
	bm = f
	aa = K
	bn = i
K:
	aB = *(*int32)(unsafe.Add(a, uint32(d+aa<<2)))
	bZ = base.B2i32(c < aB)
	if c < aB {
		goto L
	}
	ab = aa
M:
	if c < aB {
		goto N
	}
	ac = bm
O:
	bo = (ab + ac) >> 1
	if ab != bo {
		bm = ac
		aa = bo
		bn = ab
		goto K
	}
	F = ac
f:
	if F&1 != 0 {
		v = s
		goto c
	}
	e = n
a:
	w = (e - l1) >> 1
	goto b
q:
	e = l1
	goto a
C:
	l = aN
P:
	o = l - 2
	b = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if uint32(b) <= 255 {
		goto Q
	}
	if uint32(b) <= 2047 {
		goto R
	}
	if uint32((b - -8192)&65535) <= 63487 {
		goto S
	}
	if uint32(b) < 56320 {
		goto r
	}
	if o == l1 {
		goto r
	}
	a4 = l - 4
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(a4))))
	if 64511 < uint32((a5+9216)&65535) {
		goto T
	}
r:
	as = *(*int32)(unsafe.Add(a, uint32(aS)))
	bL = base.B2i32(b < as)
	if b < as {
		goto U
	}
	at = f
V:
	if b < as {
		C = at
		goto g
	}
	if f <= i {
		C = at
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aU)))
	if bM <= b {
		C = f
		goto g
	}
	if i == K {
		C = f
		goto g
	}
	a6 = f
	R = K
	a7 = i
W:
	au = *(*int32)(unsafe.Add(a, uint32(d+R<<2)))
	bN = base.B2i32(b < au)
	if b < au {
		goto X
	}
	S = R
Y:
	if b < au {
		goto Z
	}
	T = a6
aa:
	a8 = (S + T) >> 1
	if S != a8 {
		a6 = T
		R = a8
		a7 = S
		goto W
	}
	C = T
g:
	if C&1 == 0 {
		r = o
		goto d
	}
	e = l
	goto a
d:
	if r != l1 {
		l = r
		goto P
	}
	goto q
Q:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(b+aO))))
	if bF == 0 {
		r = o
		goto d
	}
	e = l
	goto a
R:
	bG = *(*int32)(unsafe.Add(a, uint32(aP+b&63<<2)))
	if int32(uint32(bG)>>(uint(int32(uint32(b)>>6))%32))&1 == 0 {
		r = o
		goto d
	}
	e = l
	goto a
S:
	bH = *(*int32)(unsafe.Add(a, uint32(aR+int32(uint32(b)>>4)&252)))
	aW = int32(uint32(b) >> 12)
	aX = int32(uint32(bH)>>(uint(aW)%32)) & 65537
	if uint32(aX) <= 1 {
		goto ab
	}
	aY = 2
	aZ = aQ + aW<<(uint(aY)%32)
	x = *(*int32)(unsafe.Add(a, uint32(aZ)))
	bI = *(*int32)(unsafe.Add(a, uint32(d+x<<(uint(aY)%32))))
	if b < bI {
		goto ac
	}
	p = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if p <= x {
		B = p
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d+p<<2-4)))
	if bJ <= b {
		B = p
		goto h
	}
	a0 = (p + x) >> 1
	if a0 == x {
		B = p
		goto h
	}
	a1 = p
	a2 = x
	O = a0
ad:
	ar = *(*int32)(unsafe.Add(a, uint32(d+O<<2)))
	bK = base.B2i32(b < ar)
	if b < ar {
		goto ae
	}
	P = O
af:
	if b < ar {
		goto ag
	}
	Q = a1
ah:
	a3 = (P + Q) >> 1
	if P != a3 {
		a1 = Q
		a2 = P
		O = a3
		goto ad
	}
	B = Q
h:
	if B&1 == 0 {
		r = o
		goto d
	}
	e = l
	goto a
ab:
	if aX == 0 {
		r = o
		goto d
	}
	e = l
	goto a
ac:
	B = x
	goto h
ae:
	P = a2
	goto af
ag:
	Q = O
	goto ah
T:
	q = b + a5<<10 - 56613888
	av = *(*int32)(unsafe.Add(a, uint32(aT)))
	bO = base.B2i32(q < av)
	if q < av {
		goto ai
	}
	aw = g
aj:
	if q < av {
		D = aw
		goto i
	}
	if g <= j {
		D = aw
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aV)))
	if bP <= q {
		D = g
		goto i
	}
	if j == N {
		D = g
		goto i
	}
	U = N
	a9 = g
	ba = j
ak:
	ax = *(*int32)(unsafe.Add(a, uint32(d+U<<2)))
	bQ = base.B2i32(q < ax)
	if q < ax {
		goto al
	}
	V = U
am:
	if q < ax {
		goto an
	}
	W = a9
ao:
	bb = (V + W) >> 1
	if V != bb {
		U = bb
		a9 = W
		ba = V
		goto ak
	}
	D = W
i:
	if D&1 != 0 {
		e = l
		goto a
	}
	r = a4
	goto d
U:
	at = i
	goto V
X:
	S = a7
	goto Y
Z:
	T = R
	goto aa
ai:
	aw = j
	goto aj
al:
	V = ba
	goto am
an:
	W = U
	goto ao
c:
	if v != l1 {
		n = v
		goto D
	}
	goto q
E:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c+aO))))
	if bR != 0 {
		v = s
		goto c
	}
	e = n
	goto a
F:
	bS = *(*int32)(unsafe.Add(a, uint32(aP+c&63<<2)))
	if int32(uint32(bS)>>(uint(int32(uint32(c)>>6))%32))&1 != 0 {
		v = s
		goto c
	}
	e = n
	goto a
G:
	bT = *(*int32)(unsafe.Add(a, uint32(aR+int32(uint32(c)>>4)&252)))
	bc = int32(uint32(c) >> 12)
	bd = int32(uint32(bT)>>(uint(bc)%32)) & 65537
	if uint32(bd) <= 1 {
		goto ap
	}
	be = 2
	bf = aQ + bc<<(uint(be)%32)
	y = *(*int32)(unsafe.Add(a, uint32(bf)))
	bU = *(*int32)(unsafe.Add(a, uint32(d+y<<(uint(be)%32))))
	if c < bU {
		goto aq
	}
	t = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if t <= y {
		E = t
		goto j
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d+t<<2-4)))
	if bV <= c {
		E = t
		goto j
	}
	bg = (t + y) >> 1
	if bg == y {
		E = t
		goto j
	}
	bh = t
	bi = y
	X = bg
ar:
	ay = *(*int32)(unsafe.Add(a, uint32(d+X<<2)))
	bW = base.B2i32(c < ay)
	if c < ay {
		goto as
	}
	Y = X
at:
	if c < ay {
		goto au
	}
	Z = bh
av:
	bj = (Y + Z) >> 1
	if Y != bj {
		bh = Z
		bi = Y
		X = bj
		goto ar
	}
	E = Z
j:
	if E&1 != 0 {
		v = s
		goto c
	}
	e = n
	goto a
ap:
	if bd != 0 {
		v = s
		goto c
	}
	e = n
	goto a
aq:
	E = y
	goto j
as:
	Y = bi
	goto at
au:
	Z = X
	goto av
H:
	u = c + bl<<10 - 56613888
	aC = *(*int32)(unsafe.Add(a, uint32(aT)))
	b0 = base.B2i32(u < aC)
	if u < aC {
		goto aw
	}
	aD = g
ax:
	if u < aC {
		G = aD
		goto k
	}
	if g <= j {
		G = aD
		goto k
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if b1 <= u {
		G = g
		goto k
	}
	if j == N {
		G = g
		goto k
	}
	ad = N
	bp = g
	bq = j
ay:
	aE = *(*int32)(unsafe.Add(a, uint32(d+ad<<2)))
	b2 = base.B2i32(u < aE)
	if u < aE {
		goto az
	}
	ae = ad
aA:
	if u < aE {
		goto aB
	}
	af = bp
aC:
	br = (ae + af) >> 1
	if ae != br {
		ad = br
		bp = af
		bq = ae
		goto ay
	}
	G = af
k:
	if G&1 == 0 {
		e = n
		goto a
	}
	v = bk
	goto c
I:
	aA = i
	goto J
L:
	ab = bn
	goto M
N:
	ac = aa
	goto O
aw:
	aD = j
	goto ax
az:
	ae = bq
	goto aA
aB:
	af = ad
	goto aC
v:
	b4 = Fn26689(m, bu, l1, ag, l3)
	a = m.M
	b5 = m.ExcPending
	if b5 == 0 {
		w = b4
		goto b
	}
e:
	return 0
y:
	ci = Fn26689(m, ah, l1, ag, l3)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto e
	}
	ck = Fn26687(m, ah)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto e
	}
	w = ci
	goto b
w:
	bv = 26
	goto x
aD:
	if 1114111 < k {
		aM = 0
		goto o
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if k < cf {
		J = 0
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	I = aK - 1
	if aK < 2 {
		J = I
		goto l
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aJ+aK<<2-8)))
	if cg <= k {
		J = I
		goto l
	}
	bA = int32(uint32(I) >> 1)
	if bA == 0 {
		J = I
		goto l
	}
	ak = bA
	bB = 0
	bC = I
aE:
	aL = *(*int32)(unsafe.Add(a, uint32(aJ+ak<<2)))
	ch = base.B2i32(k < aL)
	if k < aL {
		goto aF
	}
	al = ak
aG:
	if k < aL {
		goto aH
	}
	am = bC
aI:
	bD = int32(uint32(al+am) >> 1)
	if al != bD {
		ak = bD
		bB = al
		bC = am
		goto aE
	}
	J = am
l:
	aM = J & 1
	goto o
A:
	aj = l0
aJ:
	aH = *(*int32)(unsafe.Add(a, uint32(aj)+48))
	if aH == 0 {
		goto aD
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aH)+28))
	if bz == 0 {
		aj = aH + 4
		goto aJ
	}
	aI = bz
	goto B
aF:
	al = bB
	goto aG
aH:
	am = ak
	goto aI
}
func Fn26650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, bu, Z, e, b, aa, az, ab, ac, aA, bv, aB, ad, aC, ae, af int32
	var aD, bw, aE, ag, aF, ah, ai, aj, aG, H, aH, aI, aJ, aK, aL, bx int32
	var I, by, aM, i, j, aN, u, J, v, aO, bz, ak, aP, w, aQ, bA int32
	var al, aR, l, d, aS, am, bB, x, bC, aT, bD, an, aU, y, ao, aV int32
	var aW, q, bE, n, bF, aX, aY, aZ, K, ap, bG, L, N, a0, z, bH int32
	var a1, bI, a2, a3, o, A, aq, r, bJ, bK, a4, a5, a6, O, ar, bL int32
	var P, Q, a7, B, bM, a8, bN, a9, bO, bP, s, C, g, ba, k, bb int32
	var bQ, bR, as, bS, bc, R, bT, bU, bV, bW, D, h, t, S, bd, bX int32
	var be, bf, bY, bg, T, bZ, bh, bi, bj, bk, bl, U, bm, b0, bn, f int32
	var c, bo, V, at, bp, au, b1, b2, b3, b4, av, b5, aw, E, b6, bq int32
	var W, br, bs, ax, b7, X, Y, bt, F, ay, b8, b9, ca, cb, p int32
	_, _, _, _, _ = bG, bL, bV, b7, ca
	G = 0
	bu = m.G0
	Z = bu - 320
	m.G0 = Z
	if G < l2 {
		goto q
	}
	if 0 <= l2 {
		p = G
		goto d
	}
	ba = Fn28022(m, l1)
	a = m.M
	if ba == 0 {
		p = G
		goto d
	}
	k = ba
r:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if bb != 0 {
		goto s
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if as == 0 {
		goto n
	}
	bS = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if bS == 0 {
		goto n
	}
	if l3 != 0 {
		goto t
	}
	bc = 37
u:
	R = Fn26686(m, Z, l0, as, bc)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(R)+184))
	if bU != 0 {
		goto v
	}
	bV = Fn26687(m, R)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto f
	}
n:
	D = G
w:
	h = D + 1
	t = int32(*(*int8)(unsafe.Add(a, uint32(l1+D))))
	S = t & 255
	if 0 <= t {
		f = h
		c = S
		goto b
	}
	if k == h {
		goto k
	}
	if 4294967264 <= uint32(t) {
		goto x
	}
	if uint32(t) < 4294967234 {
		goto y
	}
	U = h
	bm = S & 31
z:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+U))))
	bn = (b0 ^ -128) & 255
	if 63 < uint32(bn) {
		goto A
	}
	f = U + 1
	c = bm<<6 | bn
b:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bo == 0 {
		goto B
	}
	au = bo
C:
	b1 = *(*int32)(unsafe.Add(a, uint32(au)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	b3 = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, au, c)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto f
	}
	ay = b3
o:
	if ay != base.B2i32(l3 != 0) {
		p = D
		goto d
	}
	if f < k {
		D = f
		goto w
	}
	p = f
d:
	m.G0 = Z + 320
	return p
q:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		k = l2
		goto r
	}
	b = l1 + l2
	aa = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 0 <= aa {
		goto D
	}
	ai = l1
	aj = l2
E:
	aG = 0
	H = base.B2i32(l3 != aG)
	aH = b - 1
	aI = int32(*(*int8)(unsafe.Add(a, uint32(aH))))
	if aG <= aI {
		goto F
	}
	if 4294967231 < uint32(aI) {
		I = aH
		goto l
	}
	if aj < 2 {
		goto G
	}
	aJ = b - 2
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if 223 < uint32(aK) {
		I = aJ
		goto l
	}
	if -65 < base.I32_extend8_s(aK) {
		goto H
	}
	if aj == 2 {
		goto I
	}
	aL = b - 3
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if 240 <= uint32(bx) {
		I = aL
		goto l
	}
	i = b
	j = b
g:
	if uint32(i) <= uint32(ai) {
		g = j
		goto a
	}
	aN = e + 4
	u = ai
J:
	J = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if J < 0 {
		l = J
		d = u
		goto p
	}
	if l3 == 0 {
		goto K
	}
	v = u + 1
	aO = J
L:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aN+aO&255))))
	if bz == 0 {
		goto M
	}
	if i == v {
		g = j
		goto a
	}
	ak = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	aP = v + 1
	if 0 <= ak {
		v = aP
		aO = ak
		goto L
	}
	l = ak
	d = aP - 1
p:
	aS = l & 255
	am = d + 1
	if 4294967264 <= uint32(l) {
		goto N
	}
	if uint32(l) < 4294967232 {
		goto c
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	a9 = (bN ^ -128) & 255
	if 63 < uint32(a9) {
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e+264+a9<<2)))
	if (int32(uint32(bO)>>(uint(aS)%32))^base.B2i32(l3 != 0))&1 != 0 {
		s = d
		goto e
	}
	C = d + 2
m:
	if uint32(C) < uint32(i) {
		u = C
		goto J
	}
	g = j
a:
	p = g - l1
	goto d
D:
	az = e + 4
	if l3 != 0 {
		goto O
	}
	ae = l2 - 1
	af = l1
	aD = aa
P:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(az+aD&255))))
	if bw != 0 {
		g = af
		goto a
	}
	if ae == 0 {
		g = b
		goto a
	}
	aE = 1
	ag = af + aE
	aF = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	if 0 <= aF {
		ae = ae - aE
		af = ag
		aD = aF
		goto P
	}
	ah = ag
Q:
	ai = ah
	aj = b - ah
	goto E
O:
	ab = l2 - 1
	ac = l1
	aA = aa
R:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(az+aA&255))))
	if bv == 0 {
		g = ac
		goto a
	}
	if ab == 0 {
		g = b
		goto a
	}
	aB = 1
	ad = ac + aB
	aC = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	if 0 <= aC {
		ab = ab - aB
		ac = ad
		aA = aC
		goto R
	}
	ah = ad
	goto Q
F:
	i = b
	j = b
	goto g
l:
	by = int32(*(*int8)(unsafe.Add(a, uint32(e)+260)))
	if by == H {
		goto S
	}
	aM = I
T:
	i = I
	j = aM
	goto g
G:
	i = b
	j = b
	goto g
H:
	i = b
	j = b
	goto g
I:
	i = b
	j = b
	goto g
S:
	aM = b
	goto T
e:
	g = s
	goto a
U:
	s = w - 1
	goto e
K:
	w = u + 1
	aQ = J
V:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aN+aQ&255))))
	if bA != 0 {
		goto U
	}
	if i != w {
		goto W
	}
	g = j
	goto a
M:
	g = v - 1
	goto a
X:
	l = al
	d = aR - 1
	goto p
W:
	al = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	aR = w + 1
	if al < 0 {
		goto X
	}
	w = aR
	aQ = al
	goto V
c:
	bP = int32(*(*int8)(unsafe.Add(a, uint32(e)+260)))
	if bP == H {
		C = am
		goto m
	}
	s = d
	goto e
N:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	x = bB ^ 128
	if uint32(l) <= 4294967279 {
		goto Y
	}
	if 63 < uint32(x) {
		goto c
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	a1 = bH ^ 128
	if 63 < uint32(a1) {
		goto c
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	a2 = (bI ^ -128) & 255
	if 63 < uint32(a2) {
		goto c
	}
	a3 = aS<<18 + x<<12
	if uint32(a3-62980096) <= 1048575 {
		goto Z
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+260)))
	a8 = bM
aa:
	if base.I32_extend8_s(a8) != H {
		s = d
		goto e
	}
	C = d + 4
	goto m
Y:
	if 63 < uint32(x) {
		goto c
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	aT = bC ^ 128
	if 63 < uint32(aT) {
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e+520+x<<2)))
	an = l & 15
	aU = int32(uint32(bD)>>(uint(an)%32)) & 65537
	if uint32(aU) <= 1 {
		goto ab
	}
	y = x<<6 | an<<12 | aT
	ao = *(*int32)(unsafe.Add(a, uint32(e)+848))
	aV = 2
	aW = e + 776 + an<<(uint(aV)%32)
	q = *(*int32)(unsafe.Add(a, uint32(aW)))
	bE = *(*int32)(unsafe.Add(a, uint32(ao+q<<(uint(aV)%32))))
	if y < bE {
		goto ac
	}
	n = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if n <= q {
		z = n
		goto h
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ao+n<<2-4)))
	if bF <= y {
		z = n
		goto h
	}
	aX = (n + q) >> 1
	if aX == q {
		z = n
		goto h
	}
	aY = n
	aZ = q
	K = aX
ad:
	ap = *(*int32)(unsafe.Add(a, uint32(ao+K<<2)))
	bG = base.B2i32(y < ap)
	if y < ap {
		goto ae
	}
	L = K
af:
	if y < ap {
		goto ag
	}
	N = aY
ah:
	a0 = (L + N) >> 1
	if L != a0 {
		aY = N
		aZ = L
		K = a0
		goto ad
	}
	z = N
h:
	if (base.B2i32(l3 != 0)^z)&1 != 0 {
		s = d
		goto e
	}
ai:
	C = d + 3
	goto m
ab:
	if aU == H {
		goto ai
	}
	s = d
	goto e
ac:
	z = q
	goto h
ae:
	L = aZ
	goto af
ag:
	N = K
	goto ah
Z:
	o = *(*int32)(unsafe.Add(a, uint32(e)+844))
	A = a3 - 62914560 | (a1<<6 | a2)
	aq = *(*int32)(unsafe.Add(a, uint32(e)+848))
	r = *(*int32)(unsafe.Add(a, uint32(e)+840))
	bJ = *(*int32)(unsafe.Add(a, uint32(aq+r<<2)))
	if A < bJ {
		goto aj
	}
	if o <= r {
		B = o
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aq+o<<2-4)))
	if bK <= A {
		B = o
		goto i
	}
	a4 = (o + r) >> 1
	if a4 == r {
		B = o
		goto i
	}
	a5 = o
	a6 = r
	O = a4
ak:
	ar = *(*int32)(unsafe.Add(a, uint32(aq+O<<2)))
	bL = base.B2i32(A < ar)
	if A < ar {
		goto al
	}
	P = O
am:
	if A < ar {
		goto an
	}
	Q = a5
ao:
	a7 = (P + Q) >> 1
	if P != a7 {
		a5 = Q
		a6 = P
		O = a7
		goto ak
	}
	B = Q
i:
	a8 = B & 1
	goto aa
aj:
	B = r
	goto i
al:
	P = a6
	goto am
an:
	Q = O
	goto ao
s:
	bQ = Fn26690(m, bb, l1, k, l3)
	a = m.M
	bR = m.ExcPending
	if bR == 0 {
		p = bQ
		goto d
	}
f:
	return 0
v:
	b8 = Fn26690(m, R, l1, k, l3)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto f
	}
	ca = Fn26687(m, R)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto f
	}
	p = b8
	goto d
t:
	bc = 38
	goto u
k:
	f = k
	c = 65533
	goto b
x:
	if uint32(t) <= 4294967279 {
		goto ap
	}
	if 4294967284 < uint32(t) {
		goto aq
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l1+h))))
	bY = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(bf)>>4))+uint32(_consts[193]))))
	bg = S - 240
	if int32(uint32(bY)>>(uint(bg)%32))&1 == 0 {
		goto ar
	}
	T = D + 2
	if T == k {
		goto k
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+T))))
	bh = bZ ^ -128
	if 63 < uint32(bh&255) {
		goto as
	}
	bi = bh
	bj = T
	bk = bf&63 | bg<<6
at:
	bl = bj + 1
	if bl == k {
		goto k
	}
	U = bl
	bm = bi&255 | bk<<6
	goto z
ap:
	bd = S & 15
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+uint32(_consts[194]))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l1+h))))
	if int32(uint32(bX)>>(uint(int32(uint32(be)>>5))%32))&1 != 0 {
		bi = be & 63
		bj = h
		bk = bd
		goto at
	}
	f = h
	c = 65533
	goto b
aq:
	f = h
	c = 65533
	goto b
ar:
	f = h
	c = 65533
	goto b
as:
	f = T
	c = 65533
	goto b
y:
	f = h
	c = 65533
	goto b
A:
	f = U
	c = 65533
	goto b
au:
	if 1114111 < c {
		ay = 0
		goto o
	}
	av = *(*int32)(unsafe.Add(a, uint32(V)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if c < b5 {
		F = 0
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(V)+16))
	E = aw - 1
	if aw < 2 {
		F = E
		goto j
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(av+aw<<2-8)))
	if b6 <= c {
		F = E
		goto j
	}
	bq = int32(uint32(E) >> 1)
	if bq == 0 {
		F = E
		goto j
	}
	W = bq
	br = E
	bs = 0
av:
	ax = *(*int32)(unsafe.Add(a, uint32(av+W<<2)))
	b7 = base.B2i32(c < ax)
	if c < ax {
		goto aw
	}
	X = W
ax:
	if c < ax {
		goto ay
	}
	Y = br
az:
	bt = int32(uint32(X+Y) >> 1)
	if X != bt {
		W = bt
		br = Y
		bs = X
		goto av
	}
	F = Y
j:
	ay = F & 1
	goto o
B:
	V = l0
aA:
	at = *(*int32)(unsafe.Add(a, uint32(V)+48))
	if at == 0 {
		goto au
	}
	bp = *(*int32)(unsafe.Add(a, uint32(at)+28))
	if bp == 0 {
		V = at + 4
		goto aA
	}
	au = bp
	goto C
aw:
	X = bs
	goto ax
ay:
	Y = W
	goto az
}
func Fn26651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, bf, o, e, bg, p, as, at, D, u, au, E, av, v, bh, aw int32
	var aa, ax, w, bi, ay, ab, ac, az, x, aA, q, y, F, G, c, aB int32
	var aC, aD, bj, aE, H, h, aF, bk, bl, aG, aH, bm, aI, ad, b, bn int32
	var aJ, aK, ae, aL, aM, r, bo, i, bp, aN, aO, aP, I, af, bq, J int32
	var K, aQ, z, ag, s, br, j, bs, aR, aS, aT, L, ah, bt, N, O int32
	var aU, A, bu, aV, aW, f, aX, P, aY, bv, bw, ai, bx, aZ, Q, by int32
	var bz, bA, bB, aj, a0, k, t, R, S, d, a1, a2, a3, bC, a4, T int32
	var l, a5, bD, bE, a6, a7, bF, a8, ak, U, g, a9, V, al, ba, am int32
	var bG, bH, bI, bJ, an, bK, ao, B, bL, bb, W, bc, bd, ap, bM, X int32
	var Y, be, C, aq, ar, bN, bO, bP, bQ, n int32
	_, _, _, _, _ = bq, bt, bA, bM, bP
	Z = 0
	bf = m.G0
	o = bf - 336
	m.G0 = o
	if Z < l2 {
		goto r
	}
	if 0 <= l2 {
		n = Z
		goto d
	}
	aX = Fn28022(m, l1)
	a = m.M
	if aX == 0 {
		n = Z
		goto d
	}
	P = aX
s:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aY != 0 {
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ai == 0 {
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if bx == 0 {
		goto l
	}
	if l3 != 0 {
		goto u
	}
	aZ = 21
v:
	Q = Fn26686(m, o+12, l0, ai, aZ)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(Q)+184))
	if bz != 0 {
		goto w
	}
	bA = Fn26687(m, Q)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto e
	}
l:
	aj = P
x:
	a0 = aj - 1
	*(*int32)(unsafe.Add(a, uint32(o)+332)) = a0
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1+a0))))
	if base.I32_extend8_s(k) < 0 {
		goto y
	}
	g = k
z:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if a9 == 0 {
		goto A
	}
	am = a9
B:
	bG = *(*int32)(unsafe.Add(a, uint32(am)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	bI = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, am, g)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto e
	}
	aq = bI
m:
	if aq != base.B2i32(l3 != 0) {
		n = aj
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o)+332))
	if 0 < ar {
		aj = ar
		goto x
	}
	n = ar
d:
	m.G0 = o + 336
	return n
r:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		P = l2
		goto s
	}
	bg = m.G0
	p = bg - 16
	m.G0 = p
	as = l1 - 2
	at = e + 4
	D = base.B2i32(l3 != 0)
	u = l2
C:
	au = u - 1
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = au
	E = int32(*(*int8)(unsafe.Add(a, uint32(au+l1))))
	if E < 0 {
		goto D
	}
	if l3 != 0 {
		goto E
	}
	ax = E
	w = u
F:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(at+ax&255))))
	if bi != 0 {
		goto G
	}
	if w != 1 {
		goto H
	}
	f = 0
c:
	m.G0 = p + 16
	n = f
	goto d
n:
	q = p + 12
	y = aA & 255
	if y&192 != 128 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if F <= 0 {
		goto a
	}
	G = F - 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1+G))))
	if uint32((c+62)&255) <= 50 {
		goto I
	}
	if G <= 0 {
		goto a
	}
	if -65 < base.I32_extend8_s(c) {
		goto a
	}
	aE = y & 63
	H = F - 2
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1+H))))
	if uint32((h+32)&255) <= 20 {
		goto J
	}
	if H <= 0 {
		goto a
	}
	if -65 < base.I32_extend8_s(h) {
		goto a
	}
	aG = F - 3
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aG))))
	if 4 < uint32((aH+16)&255) {
		goto a
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>4))+uint32(_consts[195]))))
	aI = aH & 7
	if int32(uint32(bm)>>(uint(aI)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	ad = h<<12&258048 | aI<<18 | (c<<6&4032 | aE)
o:
	b = ad
i:
	if 2048 <= b {
		goto K
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e+264+b&63<<2)))
	if (D^int32(uint32(bu)>>(uint(b>>6)%32)))&1 != 0 {
		f = x
		goto c
	}
j:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aV < aW {
		u = aW
		goto C
	}
	f = aV
	goto c
D:
	x = u
	aA = E
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ac - 1
	x = ac
	aA = az
	goto n
E:
	av = E
	v = u
L:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(at+av&255))))
	if bh == 0 {
		goto M
	}
	if v == 1 {
		goto N
	}
	aw = v - 1
	aa = int32(*(*int8)(unsafe.Add(a, uint32(v+as))))
	if 0 <= aa {
		av = aa
		v = aw
		goto L
	}
	ac = aw
	az = aa
	goto p
M:
	f = v
	goto c
N:
	f = 0
	goto c
G:
	f = w
	goto c
H:
	ay = w - 1
	ab = int32(*(*int8)(unsafe.Add(a, uint32(w+as))))
	if ab < 0 {
		ac = ay
		az = ab
		goto p
	}
	ax = ab
	w = ay
	goto F
O:
	ad = 65533
	goto o
a:
	goto O
I:
	if uint32(c) <= 223 {
		goto P
	}
	if uint32(c) <= 239 {
		goto Q
	}
	aC = c & 7
	aD = int32(uint32(y)>>4)&11 + 24330649
R:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if int32(uint32(bj)>>(uint(aC)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = G
	b = 65533
	goto i
P:
	*(*int32)(unsafe.Add(a, uint32(q))) = G
	b = y&63 | c<<6 - 12288
	goto i
Q:
	aB = 5
	aC = int32(uint32(y)>>(uint(aB)%32)) & aB
	aD = c&15 + 9211293
	goto R
J:
	if uint32(h) <= 239 {
		goto S
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>4))+uint32(_consts[195]))))
	if int32(uint32(bl)>>(uint(h&7)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = H
	b = 65533
	goto i
S:
	aF = h & 15
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[194]))))
	if int32(uint32(bk)>>(uint(int32(uint32(c)>>5))%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = H
	ad = c<<6&4032 | aF<<12 | aE
	goto o
K:
	if uint32(b) <= 65535 {
		goto T
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+848))
	s = *(*int32)(unsafe.Add(a, uint32(e)+840))
	br = *(*int32)(unsafe.Add(a, uint32(ag+s<<2)))
	if b < br {
		goto U
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+844))
	if j <= s {
		A = j
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ag+j<<2-4)))
	if bs <= b {
		A = j
		goto f
	}
	aR = (s + j) >> 1
	if aR == s {
		A = j
		goto f
	}
	aS = s
	aT = j
	L = aR
V:
	ah = *(*int32)(unsafe.Add(a, uint32(ag+L<<2)))
	bt = base.B2i32(b < ah)
	if b < ah {
		goto W
	}
	N = L
X:
	if b < ah {
		goto Y
	}
	O = aT
Z:
	aU = (N + O) >> 1
	if N != aU {
		aS = N
		aT = O
		L = aU
		goto V
	}
	A = O
f:
	if (A^D)&1 == 0 {
		goto j
	}
	f = x
	goto c
T:
	bn = *(*int32)(unsafe.Add(a, uint32(e+520+int32(uint32(b)>>4)&252)))
	aJ = int32(uint32(b) >> 12)
	aK = int32(uint32(bn)>>(uint(aJ)%32)) & 65537
	if uint32(aK) <= 1 {
		goto aa
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+848))
	aL = 2
	aM = e + 776 + aJ<<(uint(aL)%32)
	r = *(*int32)(unsafe.Add(a, uint32(aM)))
	bo = *(*int32)(unsafe.Add(a, uint32(ae+r<<(uint(aL)%32))))
	if b < bo {
		goto ab
	}
	i = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if i <= r {
		z = i
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ae+i<<2-4)))
	if bp <= b {
		z = i
		goto g
	}
	aN = (r + i) >> 1
	if aN == r {
		z = i
		goto g
	}
	aO = r
	aP = i
	I = aN
ac:
	af = *(*int32)(unsafe.Add(a, uint32(ae+I<<2)))
	bq = base.B2i32(b < af)
	if b < af {
		goto ad
	}
	J = I
ae:
	if b < af {
		goto af
	}
	K = aP
ag:
	aQ = (J + K) >> 1
	if J != aQ {
		aO = J
		aP = K
		I = aQ
		goto ac
	}
	z = K
g:
	if (z^D)&1 == 0 {
		goto j
	}
	f = x
	goto c
aa:
	if aK == D {
		goto j
	}
	f = x
	goto c
ab:
	z = r
	goto g
ad:
	J = aO
	goto ae
af:
	K = I
	goto ag
U:
	A = s
	goto f
W:
	N = aS
	goto X
Y:
	O = L
	goto Z
t:
	bv = Fn26692(m, aY, l1, P, l3)
	a = m.M
	bw = m.ExcPending
	if bw == 0 {
		n = bv
		goto d
	}
e:
	return 0
w:
	bN = Fn26692(m, Q, l1, P, l3)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto e
	}
	bP = Fn26687(m, Q)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto e
	}
	n = bN
	goto d
u:
	aZ = 22
	goto v
y:
	t = o + 332
	if k&192 != 128 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	if R <= 0 {
		goto b
	}
	S = R - 1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1+S))))
	if uint32((d+62)&255) <= 50 {
		goto ah
	}
	if S <= 0 {
		goto b
	}
	if -65 < base.I32_extend8_s(d) {
		goto b
	}
	a4 = k & 63
	T = R - 2
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1+T))))
	if uint32((l+32)&255) <= 20 {
		goto ai
	}
	if T <= 0 {
		goto b
	}
	if -65 < base.I32_extend8_s(l) {
		goto b
	}
	a6 = R - 3
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+a6))))
	if 4 < uint32((a7+16)&255) {
		goto b
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>4))+uint32(_consts[195]))))
	a8 = a7 & 7
	if int32(uint32(bF)>>(uint(a8)%32))&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a6
	ak = l<<12&258048 | a8<<18 | (d<<6&4032 | a4)
q:
	U = ak
k:
	g = U
	goto z
aj:
	ak = 65533
	goto q
b:
	goto aj
ah:
	if uint32(d) <= 223 {
		goto ak
	}
	if uint32(d) <= 239 {
		goto al
	}
	a2 = d & 7
	a3 = int32(uint32(k)>>4)&11 + 24330649
am:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if int32(uint32(bC)>>(uint(a2)%32))&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = S
	U = 65533
	goto k
ak:
	*(*int32)(unsafe.Add(a, uint32(t))) = S
	U = k&63 | d<<6 - 12288
	goto k
al:
	a1 = 5
	a2 = int32(uint32(k)>>(uint(a1)%32)) & a1
	a3 = d&15 + 9211293
	goto am
ai:
	if uint32(l) <= 239 {
		goto an
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>4))+uint32(_consts[195]))))
	if int32(uint32(bE)>>(uint(l&7)%32))&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = T
	U = 65533
	goto k
an:
	a5 = l & 15
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[194]))))
	if int32(uint32(bD)>>(uint(int32(uint32(d)>>5))%32))&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = T
	ak = d<<6&4032 | a5<<12 | a4
	goto q
ao:
	if 1114111 < g {
		aq = 0
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(V)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(an)))
	if g < bK {
		C = 0
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(V)+16))
	B = ao - 1
	if ao < 2 {
		C = B
		goto h
	}
	bL = *(*int32)(unsafe.Add(a, uint32(an+ao<<2-8)))
	if bL <= g {
		C = B
		goto h
	}
	bb = int32(uint32(B) >> 1)
	if bb == 0 {
		C = B
		goto h
	}
	W = bb
	bc = 0
	bd = B
ap:
	ap = *(*int32)(unsafe.Add(a, uint32(an+W<<2)))
	bM = base.B2i32(g < ap)
	if g < ap {
		goto aq
	}
	X = W
ar:
	if g < ap {
		goto as
	}
	Y = bd
at:
	be = int32(uint32(X+Y) >> 1)
	if X != be {
		W = be
		bc = X
		bd = Y
		goto ap
	}
	C = Y
h:
	aq = C & 1
	goto m
A:
	V = l0
au:
	al = *(*int32)(unsafe.Add(a, uint32(V)+48))
	if al == 0 {
		goto ao
	}
	ba = *(*int32)(unsafe.Add(a, uint32(al)+28))
	if ba == 0 {
		V = al + 4
		goto au
	}
	am = ba
	goto B
aq:
	X = bc
	goto ar
as:
	Y = W
	goto at
}
func Fn26686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, a3, b, d, a4, a5, ae, a6, e, af, ag, q, I, ah, J, a7 int32
	var a8, a9, n, ai, K, ba, z, bb, i, aj, bc, bd, be, r, A, ak int32
	var al, am, B, bf, bg, o, an, bh, bi, bj, ao, bk, L, bl, N, C int32
	var ap, O, bm, bn, aq, D, ar, as, at, au, av, s, t, E, F, P int32
	var Q, R, aw, S, c, g, u, ax, T, bo, bp, bq, p, ay, U, br int32
	var h, bs, f, V, bt, bu, az, aA, bv, bw, aB, aC, aD, bx, aE, aF int32
	var by, bz, aG, W, bA, bB, aH, bC, j, aI, aJ, aK, bD, aL, bE, bF int32
	var aM, aN, aO, aP, aQ, aR, k, v, aS, w, X, aT, bG, bH, Y, bI int32
	var aU, bJ, bK, aV, aW, x, aX, y, Z, aY, bL, bM, aa, bN, aZ, bO int32
	var bP, bQ, bR, a0, bS, bT, a1, bU, ab, bV, G, bW, H, bX, bY, bZ int32
	var l, a2, b0, b1, b2, b3 int32
	var ac int64
	_, _, _, _ = bi, bJ, bO, b2
	ad = 0
	a3 = m.G0
	b = a3 - 16
	m.G0 = b
	d = Fn26596(m, l0+4, ad, 1114111)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+164)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+172)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0)+180)) = ac
	*(*uint8)(unsafe.Add(a, uint32(l0)+188)) = uint8(base.B2i32(l3 == 63))
	Fn26636(m, d, l1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ae = l3 & 1
	if ae != 0 {
		goto s
	}
t:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	e = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if 0 < e {
		goto u
	}
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+180)) = 0
d:
	m.G0 = b + 16
	return l0
a:
	return 0
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = d
	goto t
w:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+188)))
	if bh == 0 {
		goto h
	}
	bi = Fn26648(m, d)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+188)))
	if ao == 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	N = ao
	C = bk + e<<3
i:
	if C <= 128 {
		goto x
	}
	O = Fn25472(m, C)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = O
	if O == 0 {
		goto y
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+188)))
	aq = bn
	D = O
z:
	if aq&255 != 0 {
		goto A
	}
	if l3&4 != 0 {
		goto B
	}
	s = D
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = s
	t = s
	E = s
	F = s
D:
	P = l3 & 16
	Q = l3 & 32
	R = l3 & 2
	aw = l3 & 4
	S = 0
	c = S
	g = S
	u = S
E:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	T = 0
	if c < T {
		p = T
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if bo <= c {
		p = T
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+c<<2)))
	p = bq
j:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	U = base.I32_extend16_s(ay)
	if ay&17 != 0 {
		h = 0
		goto k
	}
	if U&2 != 0 {
		h = p + 6
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(p)+16))
	h = br
k:
	bs = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if U < 0 {
		goto F
	}
	f = U >> 5
G:
	V = Fn26620(m, d, h, f, 1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if f <= V {
		goto l
	}
	if f <= 0 {
		goto l
	}
	if l3&8 == 0 {
		goto m
	}
	if R != 0 {
		goto H
	}
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(c+E))) = uint8(aD)
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	aE = aD
	aF = bx
I:
	*(*uint8)(unsafe.Add(a, uint32(aF+c))) = uint8(aE)
m:
	if aw == 0 {
		k = g
		goto n
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aG
	W = by + g
	Fn26979(m, W, bz-g, b+8, h, f, -1, b+12)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aH = 0
	bC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bC <= aH {
		goto J
	}
	j = aH
K:
	*(*int32)(unsafe.Add(a, uint32(bA+u))) = j
	aI = j + g
	if j == 0 {
		goto L
	}
	if R != 0 {
		goto M
	}
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(c+t))) = uint8(aO)
	aP = aO
N:
	aQ = aP
	aR = F
O:
	*(*uint8)(unsafe.Add(a, uint32(aR+c))) = uint8(aQ)
	k = aI
n:
	if ae == 0 {
		l = k
		goto b
	}
	if Q == 0 {
		goto e
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if f == 1 {
		w = v
		goto f
	}
	if v&64512 != 55296 {
		w = v
		goto f
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	if aS&64512 != 56320 {
		w = v
		goto f
	}
	w = v<<10 + aS - 56613888
f:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if X != d {
		goto P
	}
	aT = 0
Q:
	if aT == 0 {
		goto R
	}
	aU = X
S:
	bJ = Fn26600(m, aU, w)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
e:
	if P == 0 {
		l = k
		goto b
	}
	aV = h + f<<1
	aW = 2
	x = int32(*(*uint16)(unsafe.Add(a, uint32(aV-aW))))
	if uint32(f) < uint32(aW) {
		y = x
		goto g
	}
	if x&64512 != 56320 {
		y = x
		goto g
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aV-4))))
	if aX&64512 != 55296 {
		y = x
		goto g
	}
	y = x + aX<<10 - 56613888
g:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if Z != d {
		goto T
	}
	aY = 0
U:
	if aY == 0 {
		goto V
	}
	aZ = Z
W:
	bO = Fn26600(m, aZ, y)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	l = k
b:
	a2 = c + 1
	if e != a2 {
		c = a2
		g = l
		u = u + 4
		goto E
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+188)))
	if b0 == 0 {
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	b2 = Fn26648(m, b1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto d
u:
	af = l0 + 164
	ag = 0
	q = ag
	I = ad
X:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	J = 0
	if q < J {
		n = J
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if a7 <= q {
		n = J
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+q<<2)))
	n = a9
o:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	K = base.I32_extend16_s(ai)
	if ai&17 != 0 {
		z = 0
		goto p
	}
	if K&2 != 0 {
		z = n + 6
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(n)+16))
	z = ba
p:
	bb = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if K < 0 {
		goto Y
	}
	i = K >> 5
Z:
	if i == 0 {
		o = I
		goto c
	}
	aj = Fn26620(m, d, z, i, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = base.B2i32(i <= aj)
	if l3&8 == 0 {
		goto q
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if i <= be {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = i
q:
	if i <= aj {
		goto aa
	}
	r = 1
ab:
	if l3&4 == 0 {
		o = r
		goto c
	}
	if bd&base.B2i32(l3&2 == ag) != 0 {
		o = r
		goto c
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	Fn26979(m, A, A, b+8, z, i, -1, b+12)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if al == 15 {
		goto ac
	}
	am = 0
ad:
	if al <= 0 {
		goto ae
	}
	B = am
af:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = B + bf
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if B <= bg {
		o = r
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = B
	o = r
c:
	an = q + 1
	if e != an {
		q = an
		I = o
		goto X
	}
	if o&255 != 0 {
		goto w
	}
	goto v
Y:
	i = bb
	goto Z
aa:
	r = I
	goto ab
ac:
	am = ak
	goto ad
ae:
	B = ak
	goto af
y:
	*(*int64)(unsafe.Add(a, uint32(l0)+180)) = 0
	goto d
h:
	L = 0
	if l3&4 == L {
		N = L
		C = e
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	N = L
	C = bl + e*5
	goto i
x:
	ap = l0 + 192
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = ap
	aq = N
	D = ap
	goto z
A:
	ar = D + e<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = ar
	as = ar + e
	at = as + e
	au = at + e
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = au + e
	t = au
	E = as
	F = at
	goto D
B:
	av = D + e<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = av + e
	s = av
	goto C
l:
	if aw == 0 {
		G = g
		goto r
	}
	if R != 0 {
		goto ag
	}
	bV = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(bV+u))) = 0
	G = g
r:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+188)))
	if bW != 0 {
		goto ah
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	bZ = 255
	*(*uint8)(unsafe.Add(a, uint32(bY+c))) = uint8(bZ)
	l = G
	goto b
F:
	f = bs
	goto G
H:
	if Q != 0 {
		goto ai
	}
aj:
	if P == 0 {
		goto m
	}
	bv = Fn26649(m, d, h, f, 1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aB = f - bv
	if 254 <= aB {
		goto ak
	}
	aC = aB
al:
	aE = aC
	aF = E
	goto I
ai:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	az = 254
	if az <= V {
		goto am
	}
	aA = V
an:
	*(*uint8)(unsafe.Add(a, uint32(bu+c))) = uint8(aA)
	goto aj
am:
	aA = az
	goto an
ak:
	aC = 254
	goto al
J:
	j = bB
	goto K
L:
	aJ = 255
	*(*uint8)(unsafe.Add(a, uint32(c+t))) = uint8(aJ)
	aP = aJ
	goto N
M:
	if Q != 0 {
		goto ao
	}
ap:
	if P == 0 {
		k = aI
		goto n
	}
	bE = Fn26651(m, d, W, j, 1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aM = j - bE
	if 254 <= aM {
		goto aq
	}
	aN = aM
ar:
	aQ = aN
	aR = t
	goto O
ao:
	aK = Fn26650(m, d, W, j, 1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if 254 <= aK {
		goto as
	}
	aL = aK
at:
	*(*uint8)(unsafe.Add(a, uint32(c+F))) = uint8(aL)
	goto ap
as:
	aL = 254
	goto at
aq:
	aN = 254
	goto ar
P:
	aT = X
	goto Q
R:
	bG = Fn26618(m, d, w)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG != 0 {
		goto e
	}
	Y = Fn26612(m, d)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if Y == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = Y
	aU = Y
	goto S
T:
	aY = Z
	goto U
V:
	bL = Fn26618(m, d, y)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL != 0 {
		l = k
		goto b
	}
	aa = Fn26612(m, d)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if aa == 0 {
		l = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = aa
	aZ = aa
	goto W
ag:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a0
	Fn26979(m, bQ+g, bR-g, b+8, h, f, -1, b+12)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a1 = 0
	bU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bU <= a1 {
		goto au
	}
	ab = a1
av:
	*(*int32)(unsafe.Add(a, uint32(bS+u))) = ab
	G = ab + g
	goto r
au:
	ab = bT
	goto av
ah:
	H = 255
	*(*uint8)(unsafe.Add(a, uint32(c+t))) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(c+F))) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(c+E))) = uint8(H)
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	*(*uint8)(unsafe.Add(a, uint32(bX+c))) = uint8(H)
	l = G
	goto b
}
func Fn26688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, bL, d, aK, bM, aL, J, Z, bN, aa, bO, f, o, ab, ac, aM int32
	var bP, bQ, bR, bS, ad, p, bT, bU, aN, ae, bV, bW, bX, q, aO, af int32
	var bY, ag, bZ, A, ah, ai, aP, b0, b1, aQ, aR, aS, b2, b3, aT, b4 int32
	var b5, aU, aV, r, aW, K, b6, aj, L, aX, ak, b7, b8, b9, N, al int32
	var ca, cb, O, am, B, b, c, e, i, cc, P, an, cd, aY, s, ce int32
	var ao, aZ, ap, cf, cg, ch, t, a0, aq, ci, C, cj, g, Q, ck, cl int32
	var a1, D, ar, a2, cm, E, R, u, cn, a3, a4, a5, a6, co, as, S int32
	var at, au, a7, cp, cq, a8, a9, ba, cr, cs, bb, ct, cu, bc, cv, cw int32
	var F, bd, be, av, j, h, v, cx, bf, bg, aw, cy, cz, cA, w, bh int32
	var ax, cB, ay, cC, k, az, T, bi, G, x, cD, aA, U, aB, aC, bj int32
	var cE, cF, bk, bl, bm, cG, cH, bn, cI, cJ, bo, l, n, bp, V, bq int32
	var br, bs, bt, bu, aD, y, cK, bv, bw, bx, by, aE, bz, cL, cM, cN int32
	var cO, H, cP, bA, bB, bC, bD, cQ, bE, cR, cS, cT, aF, bF, bG, aG int32
	var I, bH, cU, bI, cV, cW, cX, aH, bJ, W, cY, cZ, c0, aI, z, bK int32
	var c1, X, Y int32
	aJ = 0
	bL = m.G0
	d = bL - 32
	m.G0 = d
	if l3 == aJ {
		goto E
	}
	aW = l0 + 4
	K = Fn26620(m, aW, l1, l2, 1)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if l2 == K {
		X = l2
		Y = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	aj = d + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if l3 != 1 {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if L <= 16 {
		goto F
	}
	ak = Fn25472(m, L)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if ak == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	N = L
	al = ak
r:
	if N == 0 {
		goto q
	}
	base.MemoryFill(m, al, int32(0), N)
q:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	O = l0
	am = l1
	B = l2
	b = d
	c = l2 - K
	e = K
	i = K
	cc = aj
	P = cb
	an = aW
	cd = base.B2i32(l3 == 1)
h:
	if cd == 0 {
		goto H
	}
	if P <= 0 {
		goto s
	}
	s = 0
I:
	ce = *(*int32)(unsafe.Add(a, uint32(O)+168))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(ce+s))))
	if ao == 255 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(O)+160))
	ap = 0
	if s < ap {
		t = ap
		goto t
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if cf <= s {
		t = ap
		goto t
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+s<<2)))
	t = ch
t:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	aq = base.I32_extend16_s(a0)
	if a0&17 != 0 {
		C = 0
		goto u
	}
	if aq&2 != 0 {
		C = t + 6
		goto u
	}
	ci = *(*int32)(unsafe.Add(a, uint32(t)+16))
	C = ci
u:
	cj = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if aq < 0 {
		goto J
	}
	g = aq >> 5
K:
	if ao != 254 {
		D = ao
		goto j
	}
	Q = g - 1
	if g < 2 {
		D = Q
		goto j
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(C+Q<<1))))
	if ck&-1024 != 56320 {
		D = Q
		goto j
	}
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(C+g<<1-4))))
	if cl&64512 == 55296 {
		goto L
	}
	a1 = Q
M:
	D = a1
j:
	if D < i {
		goto N
	}
	ar = i
O:
	a2 = g - ar
	if c < a2 {
		goto i
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)))
	E = a2
	R = ar
	u = cm
P:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a3 = cn + E
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if a4 <= a3 {
		goto Q
	}
	a5 = 0
R:
	a6 = u + (a3 - a5)
	co = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if co != 0 {
		F = u
		goto f
	}
	as = e - R
	S = am + as<<1
	at = S
	au = C
	a7 = g + 1
S:
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	if cp != cq {
		F = u
		goto f
	}
	a8 = 2
	a9 = 1
	ba = a7 - a9
	if a9 < ba {
		at = at + a8
		au = au + a8
		a7 = ba
		goto S
	}
	if as <= 0 {
		goto v
	}
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(S-2))))
	if cr&64512 != 55296 {
		goto v
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if cs&64512 == 56320 {
		F = u
		goto f
	}
v:
	if B-as <= g {
		goto w
	}
	bb = S + g<<1
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(bb-2))))
	if ct&64512 != 55296 {
		goto w
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(bb))))
	if cu&64512 == 56320 {
		F = u
		goto f
	}
w:
	if E == c {
		z = B
		goto b
	}
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(bc)
	cv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cv + bc
	cw = *(*int32)(unsafe.Add(a, uint32(b)))
	F = cw
f:
	if R == 0 {
		goto i
	}
	bd = 1
	if E != c {
		E = E + bd
		R = R - bd
		u = F
		goto P
	}
i:
	be = s + 1
	if be != P {
		s = be
		goto I
	}
s:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e != 0 {
		goto T
	}
	bu = 1
U:
	if bu != 0 {
		goto V
	}
	aD = am + e<<1
	if bt != 0 {
		goto W
	}
	y = Fn26620(m, an, aD, c, 1)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if y != 0 {
		goto X
	}
	bv = 0
Y:
	if bv == 0 {
		goto Z
	}
	bw = y
	bx = c - y
	by = y
aa:
	c = bx
	e = bw + e
	i = by
	goto h
e:
	m.G0 = Y + 32
	return X
E:
	aK = l0 + 4
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aL = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	J = l2
	Z = aJ
ab:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	aa = Fn26620(m, bN, l1+Z<<1, J, 0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if aa != J {
		goto ac
	}
ad:
	r = l2
c:
	X = r
	Y = d
	goto e
a:
	return 0
ac:
	f = Z + aa
	o = l1 + f<<1
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	ac = J - aa
	if ac < 2 {
		goto k
	}
	if ab&64512 != 55296 {
		goto k
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
	if aM&64512 != 56320 {
		goto k
	}
	bP = Fn26618(m, aK, ab<<10+aM-56613888)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP != 0 {
		r = f
		goto c
	}
	ad = -2
ae:
	if 0 < aL {
		goto af
	}
ag:
	aV = ac + ad
	if aV != 0 {
		J = aV
		Z = f - ad
		goto ab
	}
	goto ad
k:
	bR = Fn26618(m, aK, ab)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		r = f
		goto c
	}
	ad = -1
	goto ae
af:
	p = 0
ah:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT+p))))
	if bU == 255 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	ae = 0
	if p < ae {
		q = ae
		goto x
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if bV <= p {
		q = ae
		goto x
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+p<<2)))
	q = bX
x:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	af = base.I32_extend16_s(aO)
	if aO&17 != 0 {
		ag = 0
		goto y
	}
	if af&2 != 0 {
		ag = q + 6
		goto y
	}
	bY = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ag = bY
y:
	bZ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if af < 0 {
		goto ai
	}
	A = af >> 5
aj:
	if ac < A {
		goto g
	}
	ah = ag
	ai = o
	aP = A + 1
ak:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	if b0 != b1 {
		goto g
	}
	aQ = 2
	aR = 1
	aS = aP - aR
	if aR < aS {
		ah = ah + aQ
		ai = ai + aQ
		aP = aS
		goto ak
	}
	if f <= 0 {
		goto z
	}
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(o-2))))
	if b2&64512 != 55296 {
		goto z
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if b3&64512 == 56320 {
		goto g
	}
z:
	if l2-f <= A {
		r = f
		goto c
	}
	aT = o + A<<1
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(aT-2))))
	if b4&64512 != 55296 {
		r = f
		goto c
	}
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	if b5&64512 != 56320 {
		r = f
		goto c
	}
g:
	aU = p + 1
	if aU != aL {
		p = aU
		goto ah
	}
	goto ag
ai:
	A = bZ
	goto aj
F:
	aX = 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aX
	N = aX
	al = aj
	goto r
G:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = b9
	al = b8
	goto r
al:
	bK = *(*int32)(unsafe.Add(a, uint32(b)))
	if bK == cc {
		X = z
		Y = b
		goto e
	}
	Fn25474(m, bK)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	X = z
	Y = b
	goto e
b:
	goto al
l:
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bG = bF + 1
	aG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aG <= bG {
		goto m
	}
	I = bG
am:
	bH = I + aF
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if cU == 0 {
		goto an
	}
	cV = 0
	*(*uint8)(unsafe.Add(a, uint32(bH))) = uint8(cV)
	cW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	cX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cX - 1
	aI = I - cW
ao:
	c = c - aI
	e = aI + e
	i = 0
	goto h
W:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	if c < 2 {
		goto n
	}
	if aE&64512 != 55296 {
		goto n
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(aD)+2)))
	if bz&64512 != 56320 {
		goto n
	}
	cL = Fn26618(m, an, aE<<10+bz-56613888)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL == 0 {
		goto l
	}
	H = 2
ap:
	if c == H {
		z = B
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bA = cP + H
	bB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bB <= bA {
		goto aq
	}
	bC = 0
ar:
	bD = bA - bC
	cQ = *(*int32)(unsafe.Add(a, uint32(b)))
	bE = bD + cQ
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if cR != 0 {
		goto as
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bD
	c = c - H
	e = H + e
	i = 0
	goto h
A:
	if bq|V == 0 {
		goto s
	}
	br = 0
	bs = c - V
	if bs == br {
		z = B
		goto b
	}
	bw = V
	bx = bs
	by = br
	goto aa
au:
	av = 0
	j = av
	h = av
	v = av
av:
	cx = *(*int32)(unsafe.Add(a, uint32(O)+168))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(cx+v))))
	bg = *(*int32)(unsafe.Add(a, uint32(O)+160))
	aw = 0
	if v < aw {
		w = aw
		goto B
	}
	cy = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if cy <= v {
		w = aw
		goto B
	}
	cz = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+v<<2)))
	w = cA
B:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(w)+4)))
	ax = base.I32_extend16_s(bh)
	if bh&17 != 0 {
		ay = 0
		goto C
	}
	if ax&2 != 0 {
		ay = w + 6
		goto C
	}
	cB = *(*int32)(unsafe.Add(a, uint32(w)+16))
	ay = cB
C:
	cC = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if ax < 0 {
		goto aw
	}
	k = ax >> 5
ax:
	if k == 0 {
		l = j
		n = h
		goto d
	}
	if 253 < uint32(bf) {
		goto ay
	}
	az = bf
az:
	if az < i {
		goto aA
	}
	T = i
aB:
	bi = k - T
	if c < bi {
		l = j
		n = h
		goto d
	}
	if T < h {
		l = j
		n = h
		goto d
	}
	G = bi
	x = T
aC:
	cD = base.B2i32(h < x)
	if base.B2i32(cD == 0)&base.B2i32(G <= j) != 0 {
		goto o
	}
	aA = e - x
	U = am + aA<<1
	aB = U
	aC = ay
	bj = k + 1
aD:
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	if cE != cF {
		goto o
	}
	bk = 2
	bl = 1
	bm = bj - bl
	if bl < bm {
		aB = aB + bk
		aC = aC + bk
		bj = bm
		goto aD
	}
	if aA <= 0 {
		goto D
	}
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(U-2))))
	if cG&64512 != 55296 {
		goto D
	}
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if cH&64512 == 56320 {
		goto o
	}
D:
	if B-aA <= k {
		goto p
	}
	bn = U + k<<1
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(bn-2))))
	if cI&64512 != 55296 {
		goto p
	}
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(bn))))
	if cJ&64512 != 56320 {
		goto p
	}
o:
	if c <= G {
		l = j
		n = h
		goto d
	}
	bo = 1
	if h < x {
		G = G + bo
		x = x - bo
		goto aC
	}
	l = j
	n = h
d:
	bp = v + 1
	if bp != P {
		j = l
		h = n
		v = bp
		goto av
	}
	V = l
	bq = base.B2i32(n != 0)
	goto A
H:
	if 0 < P {
		goto au
	}
	aY = 0
	V = aY
	bq = aY
	goto A
J:
	g = cj
	goto K
L:
	a1 = g - 2
	goto M
N:
	ar = D
	goto O
Q:
	a5 = a4
	goto R
aw:
	k = cC
	goto ax
ay:
	az = k
	goto az
aA:
	T = az
	goto aB
aE:
	l = G
	n = x
	goto d
p:
	goto aE
T:
	bu = i
	goto U
V:
	if bt != 0 {
		goto l
	}
	z = e
	goto b
X:
	bv = base.B2i32(y != c)
	goto Y
Z:
	z = y + e
	goto b
n:
	cN = Fn26618(m, an, aE)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN == 0 {
		goto l
	}
	H = 1
	goto ap
aq:
	bC = bB
	goto ar
as:
	cS = 0
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(cS)
	cT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cT - 1
	goto at
m:
	aH = -1
aF:
	bJ = 1
	W = aH + bJ
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aH+aF+bJ))))
	if cY == 0 {
		aH = W
		goto aF
	}
	cZ = 0
	*(*uint8)(unsafe.Add(a, uint32(W+aF))) = uint8(cZ)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c0 - 1
	aI = aG - bF + W
	goto ao
an:
	bI = I + 1
	if bI < aG {
		I = bI
		goto am
	}
	goto m
	goto m
}
func Fn26689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bI, b, aC, bJ, aD, aE, bK, d, bL, P, aF, aG, Q, aH, bM, bN int32
	var bO, bP, aI, n, bQ, bR, aJ, R, bS, bT, bU, o, aK, S, bV, T int32
	var bW, w, aL, U, V, W, X, aM, bX, bY, aN, aO, aP, bZ, b0, b1 int32
	var b2, aQ, aR, p, E, Y, b3, Z, F, aS, aa, b4, b5, b6, G, ab int32
	var b7, b8, x, b9, aT, aU, c, e, aV, q, ac, aW, ad, ca, cb, cc int32
	var r, aX, ae, cd, y, ce, g, aY, cf, cg, aZ, af, ag, ah, a0, ch int32
	var s, ai, h, ci, a1, a2, a3, a4, cj, aj, H, ak, al, a5, ck, cl int32
	var a6, a7, a8, cm, cn, a9, co, cp, ba, cq, cr, z, bb, bc, am, i int32
	var f, t, bd, be, an, cs, ct, cu, u, bf, ao, cv, ap, cw, j, aq int32
	var I, bg, v, A, cx, ar, J, as, at, bh, cy, cz, bi, bj, bk, cA int32
	var cB, bl, cC, cD, bm, k, l, bn, au, bo, bp, bq, br, bs, B, cE int32
	var bt, bu, bv, av, bw, cF, cG, cH, cI, K, cJ, bx, by, bz, bA, cK int32
	var bB, cL, cM, cN, aw, bC, bD, ax, C, bE, cO, bF, cP, cQ, cR, ay int32
	var bG, L, cS, cT, cU, bH, D, cV, az, aA, aB, cW, N, O int32
	bI = m.G0
	b = bI - 32
	m.G0 = b
	if l3 == 0 {
		goto F
	}
	E = l0 + 4
	Y = Fn26649(m, E, l1, l2, 1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if Y == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	Z = b + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if l3 != 1 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if F <= 16 {
		goto H
	}
	aa = Fn25472(m, F)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if aa == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	G = F
	ab = aa
q:
	if G == 0 {
		goto p
	}
	base.MemoryFill(m, ab, int32(0), G)
p:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	x = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+188)))
	if b9 != 0 {
		goto J
	}
	aT = 0
K:
	aU = b7 + aT
	c = Y
	e = l2 - Y
e:
	if base.B2i32(l3 == 1) == 0 {
		goto L
	}
	if x <= 0 {
		goto r
	}
	q = 0
M:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(q+aU))))
	if ac == 255 {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	ad = 0
	if q < ad {
		r = ad
		goto s
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if ca <= q {
		r = ad
		goto s
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(cb+q<<2)))
	r = cc
s:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	ae = base.I32_extend16_s(aX)
	if aX&17 != 0 {
		y = 0
		goto t
	}
	if ae&2 != 0 {
		y = r + 6
		goto t
	}
	cd = *(*int32)(unsafe.Add(a, uint32(r)+16))
	y = cd
t:
	ce = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if ae < 0 {
		goto N
	}
	g = ae >> 5
O:
	if ac == 254 {
		goto P
	}
	ag = ac
Q:
	if ag < e {
		goto R
	}
	ah = e
S:
	a0 = g - ah
	if c < a0 {
		goto i
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)))
	s = a0
	ai = ah
	h = ch
T:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a1 = ci + s
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if a2 <= a1 {
		goto U
	}
	a3 = 0
V:
	a4 = h + (a1 - a3)
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if cj != 0 {
		z = h
		goto f
	}
	aj = c - s
	H = l1 + aj<<1
	ak = H
	al = y
	a5 = g + 1
W:
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	if ck != cl {
		z = h
		goto f
	}
	a6 = 2
	a7 = 1
	a8 = a5 - a7
	if a7 < a8 {
		ak = ak + a6
		al = al + a6
		a5 = a8
		goto W
	}
	if aj <= 0 {
		goto u
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(H-2))))
	if cm&64512 != 55296 {
		goto u
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if cn&64512 == 56320 {
		z = h
		goto f
	}
u:
	if l2-aj <= g {
		goto v
	}
	a9 = H + g<<1
	co = int32(*(*uint16)(unsafe.Add(a, uint32(a9-2))))
	if co&64512 != 55296 {
		goto v
	}
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	if cp&64512 == 56320 {
		z = h
		goto f
	}
v:
	if c == s {
		goto X
	}
	ba = 1
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(ba)
	cq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cq + ba
	cr = *(*int32)(unsafe.Add(a, uint32(b)))
	z = cr
f:
	if ai == 0 {
		goto i
	}
	bb = 1
	if c != s {
		s = s + bb
		ai = ai - bb
		h = z
		goto T
	}
i:
	bc = q + 1
	if bc != x {
		q = bc
		goto M
	}
r:
	br = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bs = 0
	if base.B2i32(e == bs)&base.B2i32(l2 != c) == bs {
		goto Y
	}
	if br == 0 {
		goto Z
	}
	bu = l1 + c<<1
	bv = 2
	av = int32(*(*uint16)(unsafe.Add(a, uint32(bu-bv))))
	if c < bv {
		goto j
	}
	if av&64512 != 56320 {
		goto j
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(bu-4))))
	if bw&64512 != 55296 {
		goto j
	}
	cF = Fn26618(m, E, av+bw<<10-56613888)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF == 0 {
		goto k
	}
	K = 2
aa:
	if c == K {
		goto ab
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bx = cJ + K
	by = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if by <= bx {
		goto ac
	}
	bz = 0
ad:
	bA = bx - bz
	cK = *(*int32)(unsafe.Add(a, uint32(b)))
	bB = bA + cK
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if cL != 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bA
	c = c - K
	e = 0
	goto e
g:
	m.G0 = O + 32
	return N
F:
	aC = l0 + 4
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aD = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	aE = l2
ag:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	d = Fn26649(m, bK, l1, aE, 0)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if d != 0 {
		goto ah
	}
ai:
	p = 0
b:
	N = p
	O = b
	goto g
a:
	return 0
ah:
	P = l1 + d<<1
	aF = 2
	aG = P - aF
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	if d < aF {
		goto l
	}
	if Q&64512 != 56320 {
		goto l
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(P-4))))
	if aH&64512 != 55296 {
		goto l
	}
	bM = Fn26618(m, aC, Q+aH<<10-56613888)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM != 0 {
		p = d
		goto b
	}
	aI = -2
aj:
	if 0 < aD {
		goto ak
	}
al:
	aR = d + aI
	if aR != 0 {
		aE = aR
		goto ag
	}
	goto ai
l:
	bO = Fn26618(m, aC, Q)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO != 0 {
		p = d
		goto b
	}
	aI = -1
	goto aj
ak:
	n = 0
am:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+n))))
	if bR == 255 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	R = 0
	if n < R {
		o = R
		goto w
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if bS <= n {
		o = R
		goto w
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(bT+n<<2)))
	o = bU
w:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	S = base.I32_extend16_s(aK)
	if aK&17 != 0 {
		T = 0
		goto x
	}
	if S&2 != 0 {
		T = o + 6
		goto x
	}
	bV = *(*int32)(unsafe.Add(a, uint32(o)+16))
	T = bV
x:
	bW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if S < 0 {
		goto an
	}
	w = S >> 5
ao:
	if d < w {
		goto h
	}
	aL = 1
	U = d - w
	V = l1 + U<<(uint(aL)%32)
	W = T
	X = V
	aM = w + aL
ap:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	if bX != bY {
		goto h
	}
	aN = 2
	aO = 1
	aP = aM - aO
	if aO < aP {
		W = W + aN
		X = X + aN
		aM = aP
		goto ap
	}
	if U <= 0 {
		goto y
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(V-2))))
	if bZ&64512 != 55296 {
		goto y
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if b0&64512 == 56320 {
		goto h
	}
y:
	if l2-U <= w {
		p = d
		goto b
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	if b1&64512 != 55296 {
		p = d
		goto b
	}
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if b2&64512 != 56320 {
		p = d
		goto b
	}
h:
	aQ = n + 1
	if aQ != aD {
		n = aQ
		goto am
	}
	goto al
an:
	w = bW
	goto ao
G:
	N = 0
	O = b
	goto g
H:
	aS = 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	G = aS
	ab = Z
	goto q
I:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = b6
	ab = b5
	goto q
J:
	aT = x
	goto K
z:
	if aB == Z {
		N = az
		O = aA
		goto g
	}
	Fn25474(m, aB)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	N = az
	O = aA
	goto g
aq:
	cV = *(*int32)(unsafe.Add(a, uint32(b)))
	az = D
	aA = b
	aB = cV
	goto z
c:
	goto aq
A:
	if bo|au == 0 {
		goto r
	}
	bp = 0
	bq = c - au
	if bq != 0 {
		c = bq
		e = bp
		goto e
	}
	D = bp
	goto c
ar:
	am = 0
	i = am
	f = am
	t = am
as:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(t+aU))))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	an = 0
	if t < an {
		u = an
		goto B
	}
	cs = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if cs <= t {
		u = an
		goto B
	}
	ct = *(*int32)(unsafe.Add(a, uint32(be)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(ct+t<<2)))
	u = cu
B:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	ao = base.I32_extend16_s(bf)
	if bf&17 != 0 {
		ap = 0
		goto C
	}
	if ao&2 != 0 {
		ap = u + 6
		goto C
	}
	cv = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ap = cv
C:
	cw = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if ao < 0 {
		goto at
	}
	j = ao >> 5
au:
	if j == 0 {
		k = i
		l = f
		goto d
	}
	if 253 < uint32(bd) {
		goto av
	}
	aq = bd
aw:
	if aq < e {
		goto ax
	}
	I = e
ay:
	bg = j - I
	if c < bg {
		k = i
		l = f
		goto d
	}
	if I < f {
		k = i
		l = f
		goto d
	}
	v = bg
	A = I
az:
	cx = base.B2i32(f < A)
	if base.B2i32(cx == 0)&base.B2i32(v <= i) != 0 {
		goto m
	}
	ar = c - v
	J = l1 + ar<<1
	as = J
	at = ap
	bh = j + 1
aA:
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	if cy != cz {
		goto m
	}
	bi = 2
	bj = 1
	bk = bh - bj
	if bj < bk {
		as = as + bi
		at = at + bi
		bh = bk
		goto aA
	}
	if ar <= 0 {
		goto D
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(J-2))))
	if cA&64512 != 55296 {
		goto D
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if cB&64512 == 56320 {
		goto m
	}
D:
	if l2-ar <= j {
		goto n
	}
	bl = J + j<<1
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(bl-2))))
	if cC&64512 != 55296 {
		goto n
	}
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	if cD&64512 != 56320 {
		goto n
	}
m:
	if c <= v {
		k = i
		l = f
		goto d
	}
	bm = 1
	if f < A {
		v = v + bm
		A = A - bm
		goto az
	}
	k = i
	l = f
d:
	bn = t + 1
	if bn != x {
		i = k
		f = l
		t = bn
		goto as
	}
	au = k
	bo = base.B2i32(l != 0)
	goto A
L:
	if 0 < x {
		goto ar
	}
	aV = 0
	au = aV
	bo = aV
	goto A
N:
	g = ce
	goto O
P:
	aY = -1
	if g == 1 {
		af = aY
		goto E
	}
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if cf&-1024 != 55296 {
		af = aY
		goto E
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(y)+2)))
	if cg&64512 == 56320 {
		goto aB
	}
	aZ = -1
aC:
	af = aZ
E:
	ag = af + g
	goto Q
aB:
	aZ = -2
	goto aC
R:
	ah = ag
	goto S
U:
	a3 = a2
	goto V
X:
	az = 0
	aA = b
	aB = h
	goto z
at:
	j = cw
	goto au
av:
	aq = j
	goto aw
ax:
	I = aq
	goto ay
aD:
	k = v
	l = A
	goto d
n:
	goto aD
k:
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bD = bC + 1
	ax = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ax <= bD {
		goto o
	}
	C = bD
aE:
	bE = C + aw
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if cO == 0 {
		goto aF
	}
	cP = 0
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(cP)
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	cR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cR - 1
	bH = C - cQ
aG:
	c = c - bH
	e = 0
	goto e
Y:
	if br != 0 {
		goto k
	}
	D = c
	goto c
Z:
	B = Fn26649(m, E, l1, c, 1)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if B == 0 {
		D = B
		goto c
	}
	bt = c - B
	if bt != 0 {
		c = B
		e = bt
		goto e
	}
	D = B
	goto c
j:
	cH = Fn26618(m, E, av)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if cH == 0 {
		goto k
	}
	K = 1
	goto aa
ab:
	D = 0
	goto c
ac:
	bz = by
	goto ad
ae:
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(bB))) = uint8(cM)
	cN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cN - 1
	goto af
o:
	ay = -1
aH:
	bG = 1
	L = ay + bG
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(ay+aw+bG))))
	if cS == 0 {
		ay = L
		goto aH
	}
	cT = 0
	*(*uint8)(unsafe.Add(a, uint32(aw+L))) = uint8(cT)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	cU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cU - 1
	bH = ax - bC + L
	goto aG
aF:
	bF = C + 1
	if bF < ax {
		C = bF
		goto aE
	}
	goto o
	goto o
}
func Fn26690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, bP, e, bQ, bR, ag, bS, aJ, J, ah, bT, ai, bU, K, aK, aj int32
	var ak, bV, bW, bX, al, L, N, bY, am, an, aL, bZ, b0, O, aM, aN int32
	var aO, ao, aP, P, b1, ap, Q, aQ, aq, b2, b3, b4, R, ar, b5, b6 int32
	var aR, b7, aS, s, j, t, S, b, f, n, d, k, o, x, y, aT int32
	var h, T, b8, z, as, c, b9, at, U, l, aU, aV, ca, au, u, aW int32
	var aX, cb, aY, aZ, cc, V, g, W, av, a0, A, B, cd, ce, cf, a1 int32
	var a2, a3, a4, cg, aw, ax, a5, ch, ci, X, a6, a7, cj, a8, a9, ba int32
	var ck, ay, Y, p, i, Z, C, bb, az, aa, bc, q, D, cl, aA, aB int32
	var bd, cm, cn, ab, be, bf, E, F, bg, aC, aD, bh, bi, ac, bj, bk int32
	var bl, bm, bn, bo, v, co, bp, G, cp, cq, bq, br, bs, bt, cr, bu int32
	var cs, ct, cu, aE, bv, bw, aF, H, bx, cv, by, cw, cx, cy, aG, bz int32
	var ad, cz, cA, cB, aH, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, w, r, I, bO, cC, ae, af int32
	aI = 0
	bP = m.G0
	e = bP - 32
	m.G0 = e
	if l3 == aI {
		goto u
	}
	aP = l0 + 4
	P = Fn26650(m, aP, l1, l2, 1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
	if l2 == P {
		ae = l2
		af = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 0
	ap = e + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if l3 != 1 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if Q <= 16 {
		goto v
	}
	aq = Fn25472(m, Q)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	if aq == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	R = Q
	ar = aq
m:
	if R == 0 {
		goto l
	}
	base.MemoryFill(m, ar, int32(0), R)
l:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aR = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+188)))
	if b7 != 0 {
		goto x
	}
	aS = 0
y:
	s = l0
	j = l1
	t = l2
	S = l3
	b = e
	f = P
	n = P
	d = l2 - P
	k = ap
	o = aR
	x = aP
	y = b5 + aS
n:
	aT = *(*int32)(unsafe.Add(a, uint32(s)+172))
	if S != 1 {
		goto z
	}
	if o <= 0 {
		goto o
	}
	h = aT
	T = 0
A:
	b8 = *(*int32)(unsafe.Add(a, uint32(s)+164))
	z = *(*int32)(unsafe.Add(a, uint32(b8+T<<2)))
	if z != 0 {
		goto B
	}
	a9 = h
C:
	ba = T + 1
	if ba != o {
		h = a9
		T = ba
		goto A
	}
o:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 0 {
		goto D
	}
	bn = 1
E:
	if bn != 0 {
		goto F
	}
	bo = j + f
	if bm == 0 {
		goto G
	}
	G = Fn26691(m, x, bo, d)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	if G <= 0 {
		goto p
	}
	if d == G {
		w = t
		r = b
		I = k
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bq = cq + G
	br = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if br <= bq {
		goto H
	}
	bs = 0
I:
	bt = bq - bs
	cr = *(*int32)(unsafe.Add(a, uint32(b)))
	bu = bt + cr
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if cs != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bt
	bA = G
	bB = d - G
L:
	bC = s
	bD = j
	bE = t
	bF = S
	bG = b
	bH = 0
	bI = bB
	bJ = bA
	bK = k
	bL = o
	bM = x
	bN = y
M:
	s = bC
	j = bD
	t = bE
	S = bF
	b = bG
	f = f + bJ
	n = bH
	d = bI
	k = bK
	o = bL
	x = bM
	y = bN
	goto n
d:
	m.G0 = af + 32
	return ae
u:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	ag = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+188)))
	if bS != 0 {
		goto N
	}
	aJ = 0
O:
	J = l2
	ah = aI
P:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	ai = Fn26650(m, bT, l1+ah, J, 0)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	if ai != J {
		goto Q
	}
R:
	ao = l2
q:
	ae = ao
	af = e
	goto d
N:
	aJ = ag << 1
	goto O
b:
	return 0
Q:
	K = ah + ai
	aK = l1 + K
	aj = J - ai
	ak = Fn26691(m, l0+4, aK, aj)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	if 0 < ak {
		goto S
	}
	if 0 < ag {
		goto T
	}
U:
	aO = aj + ak
	if aO != 0 {
		J = aO
		ah = K - ak
		goto P
	}
	goto R
S:
	ao = K
	goto q
T:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	al = bX
	L = 0
V:
	N = *(*int32)(unsafe.Add(a, uint32(bW+L<<2)))
	if N == 0 {
		goto e
	}
	if aj < N {
		goto e
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(L+(bQ+aJ)))))
	if bY == 255 {
		goto e
	}
	am = aK
	an = al
	aL = N + 1
W:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bZ != b0 {
		goto e
	}
	O = 1
	aM = aL - O
	if O < aM {
		am = am + O
		an = an + O
		aL = aM
		goto W
	}
	ao = K
	goto q
e:
	aN = L + 1
	if aN != ag {
		al = al + N
		L = aN
		goto V
	}
	goto U
v:
	aQ = 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aQ
	R = aQ
	ar = ap
	goto m
w:
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = b4
	ar = b3
	goto m
x:
	aS = aR << 1
	goto y
X:
	bO = *(*int32)(unsafe.Add(a, uint32(r)))
	if bO == I {
		ae = w
		af = r
		goto d
	}
	Fn25474(m, bO)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto b
	}
	ae = w
	af = r
	goto d
c:
	goto X
r:
	if bi != 0 {
		goto Y
	}
	bj = 1
Z:
	if bj == 0 {
		goto o
	}
	bk = 0
	bl = d - ac
	if bl == bk {
		w = t
		r = b
		I = k
		goto c
	}
	bC = s
	bD = j
	bE = t
	bF = S
	bG = b
	bH = bk
	bI = bl
	bJ = ac
	bK = k
	bL = o
	bM = x
	bN = y
	goto M
aa:
	ck = *(*int32)(unsafe.Add(a, uint32(s)+164))
	ay = 0
	Y = aT
	p = ay
	i = ay
	Z = ay
ab:
	C = *(*int32)(unsafe.Add(a, uint32(ck+Z<<2)))
	if C != 0 {
		goto ac
	}
	bg = Y
	aC = p
	aD = i
ad:
	bh = Z + 1
	if bh != o {
		Y = bg
		p = aC
		i = aD
		Z = bh
		goto ab
	}
	bi = base.B2i32(aD == 0)
	ac = aC
	goto r
z:
	if 0 < o {
		goto aa
	}
	bi = 1
	ac = 0
	goto r
B:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(T+y))))
	if as == 255 {
		goto h
	}
	if as != 254 {
		W = as
		goto s
	}
	c = z - 1
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(h+c))))
	if -65 < b9 {
		W = c
		goto s
	}
	if c <= 0 {
		g = c
		goto a
	}
	at = int32(*(*int8)(unsafe.Add(a, uint32(h+c))))
	if -65 < at {
		g = c
		goto a
	}
	U = c - 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h+U))))
	if uint32((l+62)&255) <= 50 {
		goto ae
	}
	if U <= 0 {
		g = c
		goto a
	}
	if -65 < base.I32_extend8_s(l) {
		g = c
		goto a
	}
	au = c - 2
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h+au))))
	if uint32((u+32)&255) <= 20 {
		goto af
	}
	if au <= 0 {
		g = c
		goto a
	}
	if -65 < base.I32_extend8_s(u) {
		g = c
		goto a
	}
	aW = c - 3
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(h+aW))))
	if 4 < uint32((aX+16)&255) {
		g = c
		goto a
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>4))+uint32(_consts[195]))))
	if int32(uint32(cb)>>(uint(aX&7)%32))&1 != 0 {
		V = aW
		goto f
	}
	g = c
a:
	W = g
s:
	if W < n {
		goto ag
	}
	av = n
ah:
	a0 = z - av
	if d < a0 {
		goto h
	}
	A = av
	B = a0
ai:
	cd = int32(*(*int8)(unsafe.Add(a, uint32(j+(f-A)))))
	if cd < -64 {
		goto i
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a1 = cf + B
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if a2 <= a1 {
		goto aj
	}
	a3 = 0
ak:
	a4 = ce + (a1 - a3)
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if cg != 0 {
		goto i
	}
	aw = j + f - A
	ax = h
	a5 = z + 1
al:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if ch != ci {
		goto i
	}
	X = 1
	a6 = a5 - X
	if X < a6 {
		aw = aw + X
		ax = ax + X
		a5 = a6
		goto al
	}
	if B == d {
		w = t
		r = b
		I = k
		goto c
	}
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(a7)
	cj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cj + a7
i:
	if A == 0 {
		goto h
	}
	a8 = 1
	if B != d {
		A = A - a8
		B = B + a8
		goto ai
	}
h:
	a9 = h + z
	goto C
f:
	g = V
	goto a
ae:
	if uint32(l) < 224 {
		V = U
		goto f
	}
	if uint32(l) <= 239 {
		goto am
	}
	aU = int32(uint32(at&240)>>4) + 24330649
	aV = l & 7
an:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if int32(uint32(ca)>>(uint(aV)%32))&1 != 0 {
		V = U
		goto f
	}
	g = c
	goto a
am:
	aU = l&15 + 9211293
	aV = int32(uint32(at&224) >> 5)
	goto an
t:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if int32(uint32(cc)>>(uint(aZ)%32))&1 == 0 {
		g = c
		goto a
	}
	V = au
	goto f
ao:
	aY = int32(uint32(l)>>4) + 24330649
	aZ = u & 7
	goto t
af:
	if 239 < uint32(u) {
		goto ao
	}
	aY = u&15 + 9211293
	aZ = int32(uint32(l) >> 5)
	goto t
ag:
	av = W
	goto ah
aj:
	a3 = a2
	goto ak
ac:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(Z+y))))
	if 253 < uint32(bb) {
		goto ap
	}
	az = bb
aq:
	if az < n {
		goto ar
	}
	aa = n
as:
	bc = C - aa
	if d < bc {
		E = p
		F = i
		goto g
	}
	if aa < i {
		E = p
		F = i
		goto g
	}
	q = aa
	D = bc
at:
	cl = int32(*(*int8)(unsafe.Add(a, uint32(j+(f-q)))))
	if cl < -64 {
		goto j
	}
	if base.B2i32(q <= i)&base.B2i32(D <= p) != 0 {
		goto j
	}
	aA = j + f - q
	aB = Y
	bd = C + 1
au:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if cm != cn {
		goto j
	}
	ab = 1
	be = bd - ab
	if ab < be {
		aA = aA + ab
		aB = aB + ab
		bd = be
		goto au
	}
	E = D
	F = q
g:
	bg = Y + C
	aC = E
	aD = F
	goto ad
ap:
	az = C
	goto aq
ar:
	aa = az
	goto as
av:
	E = p
	F = i
	goto g
j:
	if d <= D {
		E = p
		F = i
		goto g
	}
	bf = 1
	if i < q {
		q = q - bf
		D = D + bf
		goto at
	}
	goto av
Y:
	bj = ac
	goto Z
p:
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bw = bv + 1
	aF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aF <= bw {
		goto k
	}
	H = bw
aw:
	bx = H + aE
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if cv == 0 {
		goto ax
	}
	cw = 0
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(cw)
	cx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	cy = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cy - 1
	aH = H - cx
ay:
	bA = aH
	bB = d - aH
	goto L
D:
	bn = n
	goto E
F:
	if bm != 0 {
		goto p
	}
	w = f
	r = b
	I = k
	goto c
G:
	v = Fn26650(m, x, bo, d, 1)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	if v != 0 {
		goto az
	}
	bp = 0
aA:
	if bp == 0 {
		goto aB
	}
	f = v + f
	n = v
	d = d - v
	goto n
az:
	bp = base.B2i32(v != d)
	goto aA
aB:
	w = v + f
	r = b
	I = k
	goto c
H:
	bs = br
	goto I
J:
	ct = 0
	*(*uint8)(unsafe.Add(a, uint32(bu))) = uint8(ct)
	cu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cu - 1
	goto K
k:
	aG = -1
aC:
	bz = 1
	ad = aG + bz
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aG+aE+bz))))
	if cz == 0 {
		aG = ad
		goto aC
	}
	cA = 0
	*(*uint8)(unsafe.Add(a, uint32(ad+aE))) = uint8(cA)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad
	cB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cB - 1
	aH = aF - bv + ad
	goto ay
ax:
	by = H + 1
	if by < aF {
		H = by
		goto aw
	}
	goto k
	goto k
}
func Fn26692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ca, d, ak, cb, z, aS, cc, cd, al, ce, aT, aU, cf, h, cg, aV int32
	var aW, t, ch, ci, u, L, N, e, aX, aY, aZ, cj, a0, O, o, a1 int32
	var ck, cl, a2, a3, cm, a4, am, P, cn, a5, co, cp, an, a6, cq, cr int32
	var ao, Q, A, cs, ap, aq, a7, ct, cu, R, a8, a9, ba, B, bb, ar int32
	var cv, as, S, bc, at, cw, cx, cy, T, au, cz, cA, bd, cB, be, av int32
	var i, cC, b, c, j, bf, cD, v, U, aw, bg, k, V, cE, l, ax int32
	var W, C, bh, bi, cF, cG, bj, bk, cH, bl, cI, cJ, bm, f, ay, az int32
	var bn, p, aA, cK, bo, cL, bp, bq, br, bs, cM, aB, aC, bt, cN, cO int32
	var X, bu, bv, cP, bw, bx, by, cQ, aD, Y, n, q, Z, D, bz, aE int32
	var aa, bA, r, E, cR, aF, aG, bB, cS, cT, ab, bC, bD, F, G, bE int32
	var aH, aI, bF, bG, aJ, bH, bI, bJ, bK, bL, H, cU, bM, bN, bO, w int32
	var cV, cW, x, ac, ad, g, bP, bQ, bR, cX, bS, ae, s, bT, cY, cZ int32
	var bU, bV, c0, bW, aK, af, c1, bX, c2, c3, aL, ag, c4, bY, bZ, b0 int32
	var b1, c5, b2, c6, c7, c8, aM, b3, b4, aN, I, b5, c9, b6, da, db int32
	var dc, aO, b7, ah, dd, de, df, b8, J, y, K, dg, aP, aQ, aR, b9 int32
	var dh, ai, aj int32
	ca = m.G0
	d = ca - 48
	m.G0 = d
	if l3 == 0 {
		goto z
	}
	bb = l0 + 4
	ar = Fn26651(m, bb, l1, l2, 1)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto d
	}
	if ar == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	as = d + 28
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = as
	if l3 != 1 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if S <= 16 {
		goto B
	}
	at = Fn25472(m, S)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto d
	}
	if at == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = at
	T = S
	au = at
s:
	if T == 0 {
		goto r
	}
	base.MemoryFill(m, au, int32(0), T)
r:
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bd = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+188)))
	if cB != 0 {
		goto D
	}
	be = 0
E:
	av = l0
	i = l1
	cC = l2
	b = d
	c = ar
	j = l2 - ar
	bf = cz + be
	cD = base.B2i32(l3 == 1)
	v = as
	U = bd
	aw = bb
f:
	bg = *(*int32)(unsafe.Add(a, uint32(av)+172))
	if cD == 0 {
		goto F
	}
	if U <= 0 {
		goto t
	}
	k = bg
	V = 0
G:
	cE = *(*int32)(unsafe.Add(a, uint32(av)+164))
	l = *(*int32)(unsafe.Add(a, uint32(cE+V<<2)))
	if l != 0 {
		goto H
	}
	bx = k
I:
	by = V + 1
	if by != U {
		k = bx
		V = by
		goto G
	}
t:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bL = 0
	if base.B2i32(j == bL)&base.B2i32(cC != c) == bL {
		goto J
	}
	if bK == 0 {
		goto K
	}
	bN = c - 1
	bO = int32(*(*int8)(unsafe.Add(a, uint32(i+bN))))
	w = bO & 255
	if 0 <= bO {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bN
	x = b + 44
	if w&192 != 128 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	if ac <= 0 {
		goto a
	}
	ad = ac - 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(i+ad))))
	if uint32((g+62)&255) <= 50 {
		goto M
	}
	if ad <= 0 {
		goto a
	}
	if -65 < base.I32_extend8_s(g) {
		goto a
	}
	bS = w & 63
	ae = ac - 2
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i+ae))))
	if uint32((s+32)&255) <= 20 {
		goto N
	}
	if ae <= 0 {
		goto a
	}
	if -65 < base.I32_extend8_s(s) {
		goto a
	}
	bU = ac - 3
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(i+bU))))
	if 4 < uint32((bV+16)&255) {
		goto a
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s)>>4))+uint32(_consts[195]))))
	bW = bV & 7
	if int32(uint32(c0)>>(uint(bW)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bU
	aK = s<<12&258048 | bW<<18 | (g<<6&4032 | bS)
u:
	af = aK
k:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bX = c - c1
	c2 = Fn26618(m, aw, af)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto d
	}
	if c2 != 0 {
		goto O
	}
	aL = 0 - bX
P:
	if aL <= 0 {
		goto l
	}
	ag = aL
Q:
	if ag == c {
		goto R
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bY = c4 + ag
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bZ <= bY {
		goto S
	}
	b0 = 0
T:
	b1 = bY - b0
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b2 = b1 + c5
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if c6 != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b1
	c = c - ag
	j = 0
	goto f
g:
	m.G0 = aj + 48
	return ai
z:
	ak = 0
	cb = m.G0
	z = cb - 16
	m.G0 = z
	aS = l0 + 4
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	al = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+188)))
	if ce != 0 {
		goto W
	}
	aT = ak
X:
	aU = l2
Y:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	h = Fn26651(m, cf, l1, aU, 0)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto d
	}
	if h == 0 {
		B = ak
		goto h
	}
	aV = h - 1
	aW = int32(*(*int8)(unsafe.Add(a, uint32(l1+aV))))
	t = aW & 255
	if 0 <= aW {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aV
	u = z + 12
	if t&192 != 128 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if L <= 0 {
		goto b
	}
	N = L - 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1+N))))
	if uint32((e+62)&255) <= 50 {
		goto aa
	}
	if N <= 0 {
		goto b
	}
	if -65 < base.I32_extend8_s(e) {
		goto b
	}
	a0 = t & 63
	O = L - 2
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1+O))))
	if uint32((o+32)&255) <= 20 {
		goto ab
	}
	if O <= 0 {
		goto b
	}
	if -65 < base.I32_extend8_s(o) {
		goto b
	}
	a2 = L - 3
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+a2))))
	if 4 < uint32((a3+16)&255) {
		goto b
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o)>>4))+uint32(_consts[195]))))
	a4 = a3 & 7
	if int32(uint32(cm)>>(uint(a4)%32))&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a2
	am = o<<12&258048 | a4<<18 | (e<<6&4032 | a0)
v:
	P = am
m:
	cn = *(*int32)(unsafe.Add(a, uint32(z)+12))
	a5 = h - cn
	co = Fn26618(m, aS, P)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto d
	}
	if co != 0 {
		goto ac
	}
	an = 0 - a5
ad:
	if an <= 0 {
		a6 = an
		goto w
	}
	B = h
h:
	m.G0 = z + 16
	ai = B
	aj = d
	goto g
W:
	aT = al * 3
	goto X
d:
	return 0
w:
	if base.B2i32(al <= 0) == 0 {
		goto ae
	}
af:
	ba = h + a6
	if ba != 0 {
		aU = ba
		goto Y
	}
	B = ak
	goto h
Z:
	ch = Fn26618(m, aS, t)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto d
	}
	if ch == 0 {
		a6 = -1
		goto w
	}
	B = h
	goto h
ag:
	am = 65533
	goto v
b:
	goto ag
aa:
	if uint32(e) <= 223 {
		goto ah
	}
	if uint32(e) <= 239 {
		goto ai
	}
	aY = e & 7
	aZ = int32(uint32(t)>>4)&11 + 24330649
aj:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if int32(uint32(cj)>>(uint(aY)%32))&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N
	P = 65533
	goto m
ah:
	*(*int32)(unsafe.Add(a, uint32(u))) = N
	P = t&63 | e<<6 - 12288
	goto m
ai:
	aX = 5
	aY = int32(uint32(t)>>(uint(aX)%32)) & aX
	aZ = e&15 + 9211293
	goto aj
ab:
	if uint32(o) <= 239 {
		goto ak
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>4))+uint32(_consts[195]))))
	if int32(uint32(cl)>>(uint(o&7)%32))&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = O
	P = 65533
	goto m
ak:
	a1 = o & 15
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[194]))))
	if int32(uint32(ck)>>(uint(int32(uint32(e)>>5))%32))&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = O
	am = e<<6&4032 | a1<<12 | a0
	goto v
ac:
	an = a5
	goto ad
ae:
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	ao = cr
	Q = 0
al:
	A = *(*int32)(unsafe.Add(a, uint32(cq+Q<<2)))
	if A == 0 {
		goto i
	}
	if h < A {
		goto i
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(Q+(cc+aT)))))
	if cs == 255 {
		goto i
	}
	ap = h + l1 - A
	aq = ao
	a7 = A + 1
am:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if ct != cu {
		goto i
	}
	R = 1
	a8 = a7 - R
	if R < a8 {
		ap = ap + R
		aq = aq + R
		a7 = a8
		goto am
	}
	B = h
	goto h
i:
	a9 = Q + 1
	if a9 != al {
		ao = ao + A
		Q = a9
		goto al
	}
	goto af
A:
	ai = 0
	aj = d
	goto g
B:
	bc = 16
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bc
	T = bc
	au = as
	goto s
C:
	cx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+16))
	T = cy
	au = cx
	goto s
D:
	be = bd * 3
	goto E
x:
	if aR == b9 {
		ai = aP
		aj = aQ
		goto g
	}
	Fn25474(m, aR)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto d
	}
	ai = aP
	aj = aQ
	goto g
an:
	dg = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aP = J
	aQ = y
	aR = dg
	b9 = K
	goto x
e:
	goto an
y:
	if bG != 0 {
		goto ao
	}
	bH = 1
ap:
	if bH == 0 {
		goto t
	}
	bI = 0
	bJ = c - aJ
	if bJ != 0 {
		c = bJ
		j = bI
		goto f
	}
	J = bI
	y = b
	K = v
	goto e
aq:
	cQ = *(*int32)(unsafe.Add(a, uint32(av)+164))
	aD = 0
	Y = bg
	n = aD
	q = aD
	Z = aD
ar:
	D = *(*int32)(unsafe.Add(a, uint32(cQ+Z<<2)))
	if D != 0 {
		goto as
	}
	bE = Y
	aH = n
	aI = q
at:
	bF = Z + 1
	if bF != U {
		Y = bE
		n = aH
		q = aI
		Z = bF
		goto ar
	}
	bG = base.B2i32(aH == 0)
	aJ = aI
	goto y
F:
	if 0 < U {
		goto aq
	}
	bG = 1
	aJ = 0
	goto y
H:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(V+bf))))
	if ax == 255 {
		goto n
	}
	if ax == 254 {
		goto au
	}
	ay = ax
av:
	if ay < j {
		goto aw
	}
	az = j
ax:
	bn = l - az
	if c < bn {
		goto n
	}
	p = bn
	aA = az
ay:
	cK = int32(*(*int8)(unsafe.Add(a, uint32(i+(c-p)))))
	if cK < -64 {
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bp = cL + p
	bq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bq <= bp {
		goto az
	}
	br = 0
aA:
	bs = bo + (bp - br)
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if cM != 0 {
		goto o
	}
	aB = i + c - p
	aC = k
	bt = l + 1
aB:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if cN != cO {
		goto o
	}
	X = 1
	bu = bt - X
	if X < bu {
		aB = aB + X
		aC = aC + X
		bt = bu
		goto aB
	}
	if c == p {
		goto aC
	}
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(bv)
	cP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cP + bv
o:
	if aA == 0 {
		goto n
	}
	bw = 1
	if c != p {
		p = p + bw
		aA = aA - bw
		goto ay
	}
n:
	bx = k + l
	goto I
au:
	W = -1
	if l == 1 {
		f = W
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if uint32((C+11)&255) < 205 {
		f = W
		goto c
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	bi = base.I32_extend8_s(bh)
	if C&240 == 224 {
		goto aD
	}
	if uint32(C) <= 223 {
		goto aE
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bh)>>4))+uint32(_consts[196]))))
	if int32(uint32(cH)>>(uint(C&7)%32))&1 == 0 {
		f = W
		goto c
	}
	bl = -2
	if l == 2 {
		f = bl
		goto c
	}
	cI = int32(*(*int8)(unsafe.Add(a, uint32(k)+2)))
	if -65 < cI {
		f = bl
		goto c
	}
	if l == 3 {
		goto aF
	}
	cJ = int32(*(*int8)(unsafe.Add(a, uint32(k)+3)))
	if cJ < -64 {
		goto aG
	}
	bm = -3
aH:
	f = bm
c:
	ay = f + l
	goto av
aD:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(C&15)+uint32(_consts[194]))))
	if int32(uint32(cF)>>(uint(int32(uint32(bi&224)>>5))%32))&1 == 0 {
		f = W
		goto c
	}
	if l == 2 {
		goto aI
	}
	cG = int32(*(*int8)(unsafe.Add(a, uint32(k)+2)))
	if cG < -64 {
		goto aJ
	}
	bj = -2
aK:
	f = bj
	goto c
aI:
	f = -2
	goto c
aJ:
	bj = -3
	goto aK
aE:
	if bi < -64 {
		goto aL
	}
	bk = -1
aM:
	f = bk
	goto c
aL:
	bk = -2
	goto aM
aF:
	f = -3
	goto c
aG:
	bm = -4
	goto aH
aw:
	az = ay
	goto ax
az:
	br = bq
	goto aA
aC:
	aP = 0
	aQ = b
	aR = bo
	b9 = v
	goto x
as:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(Z+bf))))
	if 253 < uint32(bz) {
		goto aN
	}
	aE = bz
aO:
	if aE < j {
		goto aP
	}
	aa = j
aQ:
	bA = D - aa
	if c < bA {
		F = n
		G = q
		goto j
	}
	if aa < n {
		F = n
		G = q
		goto j
	}
	r = bA
	E = aa
aR:
	cR = int32(*(*int8)(unsafe.Add(a, uint32(i+(c-r)))))
	if cR < -64 {
		goto p
	}
	if base.B2i32(r <= q)&base.B2i32(E <= n) != 0 {
		goto p
	}
	aF = i + c - r
	aG = Y
	bB = D + 1
aS:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if cS != cT {
		goto p
	}
	ab = 1
	bC = bB - ab
	if ab < bC {
		aF = aF + ab
		aG = aG + ab
		bB = bC
		goto aS
	}
	F = E
	G = r
j:
	bE = Y + D
	aH = F
	aI = G
	goto at
aN:
	aE = D
	goto aO
aP:
	aa = aE
	goto aQ
aT:
	F = n
	G = q
	goto j
p:
	if c <= r {
		F = n
		G = q
		goto j
	}
	bD = 1
	if n < E {
		r = r + bD
		E = E - bD
		goto aR
	}
	goto aT
ao:
	bH = aJ
	goto ap
l:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b4 = b3 + 1
	aN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aN <= b4 {
		goto q
	}
	I = b4
aU:
	b5 = I + aM
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if c9 == 0 {
		goto aV
	}
	da = 0
	*(*uint8)(unsafe.Add(a, uint32(b5))) = uint8(da)
	db = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	dc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dc - 1
	b8 = I - db
aW:
	c = c - b8
	j = 0
	goto f
J:
	if bK != 0 {
		goto l
	}
	J = c
	y = b
	K = v
	goto e
K:
	H = Fn26651(m, aw, i, c, 1)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto d
	}
	if H == 0 {
		J = H
		y = b
		K = v
		goto e
	}
	bM = c - H
	if bM != 0 {
		c = H
		j = bM
		goto f
	}
	J = H
	y = b
	K = v
	goto e
L:
	cV = Fn26618(m, aw, w)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto d
	}
	if cV != 0 {
		ag = 1
		goto Q
	}
	goto l
aX:
	aK = 65533
	goto u
a:
	goto aX
M:
	if uint32(g) <= 223 {
		goto aY
	}
	if uint32(g) <= 239 {
		goto aZ
	}
	bQ = g & 7
	bR = int32(uint32(w)>>4)&11 + 24330649
a0:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if int32(uint32(cX)>>(uint(bQ)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ad
	af = 65533
	goto k
aY:
	*(*int32)(unsafe.Add(a, uint32(x))) = ad
	af = w&63 | g<<6 - 12288
	goto k
aZ:
	bP = 5
	bQ = int32(uint32(w)>>(uint(bP)%32)) & bP
	bR = g&15 + 9211293
	goto a0
N:
	if uint32(s) <= 239 {
		goto a1
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>4))+uint32(_consts[195]))))
	if int32(uint32(cZ)>>(uint(s&7)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ae
	af = 65533
	goto k
a1:
	bT = s & 15
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+uint32(_consts[194]))))
	if int32(uint32(cY)>>(uint(int32(uint32(g)>>5))%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ae
	aK = g<<6&4032 | bT<<12 | bS
	goto u
O:
	aL = bX
	goto P
R:
	J = 0
	y = b
	K = v
	goto e
S:
	b0 = bZ
	goto T
U:
	c7 = 0
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(c7)
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c8 - 1
	goto V
q:
	aO = -1
a2:
	b7 = 1
	ah = aO + b7
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(aO+aM+b7))))
	if dd == 0 {
		aO = ah
		goto a2
	}
	de = 0
	*(*uint8)(unsafe.Add(a, uint32(aM+ah))) = uint8(de)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ah
	df = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = df - 1
	b8 = aN - b3 + ah
	goto aW
aV:
	b6 = I + 1
	if b6 < aN {
		I = b6
		goto aU
	}
	goto q
	goto q
}
