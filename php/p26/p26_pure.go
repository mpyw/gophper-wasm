//go:build !arm64 && !amd64

package p26

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p25"
	"unsafe"
)

func Fn83(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bu, eO, b, eP, eQ, eR, eS, e, eT, C, eU, eV, eW, ah, eX, eY int32
	var eZ, e0, e1, bv, D, e2, e3, e4, ai, e5, e6, e7, e8, e9, bw, E int32
	var fa, fb, fc, aj, fd, fe, ff, fg, fh, bx, F, fi, fj, fk, ak, fl int32
	var fm, fn, fo, fp, by, G, fq, fr, fs, al, ft, fu, fv, fw, fx, bz int32
	var H, fy, fz, fA, am, fB, fC, fD, fE, fF, bA, I, fG, fH, fI, an int32
	var fJ, fK, fL, fM, fN, bB, J, fO, fP, fQ, ao, fR, fS, fT, fU, fV int32
	var bC, y, fW, fX, fY, ap, fZ, f0, f1, f2, f3, bD, K, f4, f5, f6 int32
	var aq, f7, f8, f9, ga, gb, bE, L, gc, gd, ge, ar, gf, gg, gh, gi int32
	var gj, bF, N, gk, gl, gm, as, gn, gp, gq, gr, gs, bG, O, gt, gu int32
	var gv, at, gw, gx, gy, gz, gA, bH, P, gB, gC, gD, au, gE, gF, gG int32
	var gH, gI, bI, gJ, gK, bJ, gL, bK, Q, gM, bL, bM, gN, bN, gO, av int32
	var gP, a4, gQ, gR, gS, gT, bO, gU, gV, bP, gW, R, gX, bQ, bR, gY int32
	var bS, gZ, aw, g0, bT, g1, g2, bU, g3, g4, g5, bV, ax, g6, g7, g8 int32
	var bW, g9, ha, bX, hb, bY, S, hc, bZ, b0, hd, b1, he, ay, hf, b2 int32
	var hg, hh, b3, hi, hj, hk, hl, b4, az, hm, hn, o, ho, b5, hp, hq int32
	var b6, hr, b7, T, hs, b8, b9, ht, ca, hu, aA, hv, a5, hw, hx, hy int32
	var hz, cb, hA, hB, hC, a6, hD, i, hE, a7, hF, hG, hH, hI, cc, hJ int32
	var hK, hL, a8, hM, j, hN, a9, hO, hP, hQ, hR, cd, hS, hT, hU, ba int32
	var hV, k, hW, bb, hX, hY, hZ, h0, ce, h1, h2, h3, bc, h4, aB, h5 int32
	var bd, h6, h7, h8, h9, cf, ia, ib, ic, be, id, aC, ie, bf, ig, ih int32
	var ii, ij, cg, ik, il, im, bg, in, aD, io, bh, ip, iq, ir, is, ch int32
	var it, iu, iv, bi, iw, aE, ix, bj, iy, iz, iA, iB, ci, iC, iD, iE int32
	var bk, iF, aF, iG, bl, iH, iI, iJ, iK, cj, iL, iM, iN, bm, iO, aG int32
	var iP, ck, iQ, iR, iS, iT, iU, cl, f, iV, cm, iW, aH, iX, iY, iZ int32
	var i0, i1, cn, i2, aI, i3, i4, i5, i6, i7, co, cp, i8, aJ, i9, ja int32
	var jb, jc, jd, cq, je, aK, jf, jg, jh, ji, jj, cr, cs, jk, aL, jl int32
	var jm, jn, jo, jp, ct, jq, aM, jr, js, jt, ju, jv, cu, jw, aN, jx int32
	var jy, jz, jA, jB, cv, jC, aO, jD, jE, jF, jG, jH, cw, jI, aP, jJ int32
	var jK, jL, jM, jN, cx, jO, aQ, jP, jQ, jR, jS, jT, cy, jU, aR, jV int32
	var jW, jX, jY, jZ, cz, j0, aS, j1, j2, j3, j4, j5, cA, j6, aT, j7 int32
	var j8, j9, ka, kb, cB, kc, aU, kd, ke, kf, kg, kh, cC, ki, cD, kj int32
	var kk, cE, kl, cF, U, km, cG, cH, kn, cI, ko, aV, kp, cJ, kq, kr int32
	var cK, cL, ks, kt, ku, cM, a1, kv, kw, cN, kx, ky, cO, kz, cP, V int32
	var kA, cQ, cR, kB, cS, kC, aW, kD, bn, cT, kE, kF, cU, kG, kH, kI int32
	var kJ, cV, g, kK, kL, cW, kM, aX, kN, kO, kP, kQ, kR, cX, kS, aY int32
	var kT, kU, kV, kW, kX, cY, p, kY, kZ, k0, k1, z, k2, cZ, c0, k3 int32
	var k4, k5, k6, c1, q, k7, k8, k9, la, A, lb, c2, lc, ld, le, lf int32
	var c3, r, lg, lh, li, lj, B, lk, c4, ll, lm, ln, lo, lp, c5, w int32
	var lq, lr, W, ls, c6, lt, lu, lv, lw, lx, c7, s, ly, c8, lz, lA int32
	var lB, lC, lD, c9, n, lE, da, lF, lG, lH, lI, lJ, db, t, lK, dc int32
	var lL, lM, lN, lO, dd, lP, de, lQ, lR, df, lS, dg, X, lT, dh, di int32
	var lU, dj, lV, aZ, lW, dk, lX, lY, dl, dm, lZ, l2, l3, l4, dn, l5 int32
	var l6, l7, l8, l9, ma, mb, mc, md, me, mf, mg, mh, mi, mj, mk, do int32
	var ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA int32
	var mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ int32
	var mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4, dp, m5 int32
	var m6, m7, m8, m9, na, nb, nc, nd, ne, nf, dq, ng, dr, nh, ds, ni int32
	var nj, nk, dt, nl, nm, du, nn, dv, Y, no, dw, dx, np, dy, nq, h int32
	var nr, bo, ns, nt, nu, nv, nw, dz, nx, ny, dA, nz, Z, nA, bp, dB int32
	var nB, dC, nC, nD, nE, dD, nF, nG, nH, dE, nI, nJ, dF, nK, dG, aa int32
	var nL, dH, dI, nM, dJ, nN, l, nO, bq, nP, nQ, nR, nS, nT, nU, dK int32
	var nV, nW, dL, nX, ab, nY, a2, dM, nZ, dN, n0, n1, n2, dO, n3, n4 int32
	var n5, dP, ac, n6, dQ, dR, n7, dS, n8, a0, n9, br, dT, oa, ob, oc int32
	var ad, od, dU, dV, oe, dW, of, d, og, oh, bs, dX, oi, oj, ok, ae int32
	var ol, a3, dY, om, dZ, on, oo, op, d0, oq, or, os, d1, af, ot, bt int32
	var d2, ou, d3, ov, ow, ox, d4, oy, oz, c, oA, oB, oC, oD, oE, oF int32
	var oG, oH, oI, oJ, ag, oK, u, oL, d5, oM, oN, oO, oP, oQ, oR, d6 int32
	var v, oS, d7, oT, oU, oV, oW, oX, d8, x, oY, d9, oZ, o0, o1, o2 int32
	var ea, eb int32
	var o3, o4, ec, o5, o6, ed, o7, o8, ee, o9, pa, ef, pb, pc, eg, pd int64
	var pe, eh, pf, pg, ei, ph, pi, ej, pj, pk, pl, ek, pm, pn, el, po int64
	var pp, em, pq, pr, en, ps, pt, eo, pu, pv, ep, pw, px, py, pz, pA int64
	var pB, pC, pD, pE, pF, pG, pH, pI, pJ, pK, pL, pM, pN, pO, pP, pQ int64
	var pR, pS, pT, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC int64
	var eD, eE, eF, eG, eH, pU, pV, pW, pX, pY, pZ, p0, p1, eI, p2, p3 int64
	var eJ, p4, p5, eK, p6, p7, p8, p9, qa, qb, qc, qd, qe, qf, qg, qh int64
	var qi, qj, qk, eL, ql, eM, eN int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eY, e6, fe, fm, fu, fC, fK, fS, f8, gg, gp, gx, gF, gQ, hw, hF
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hO, hX, h6, ig, ip, iy, iH, iY, i4, ja, jg, jm, js, jy, jE, jK
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jQ, jW, j2, j8, ke, kO, kU, k3, lc, lm, lu, lA, lG, lL, mP, mR
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mT, mV, mX, mZ, m1, m3, m6, m8, na, nc, ne, ns, nQ, oO, oU, oZ
	bu = 0
	eO = m.G0
	b = eO - 1024
	m.G0 = b
	*(*int32)(unsafe.Add(a, _consts[0])) = bu
	*(*int32)(unsafe.Add(a, _consts[1])) = bu
	Fn11412(m, 9360992, l1, l0)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	base.MemoryFill(m, b+692, int32(0), int32(332))
	eQ = *(*int32)(unsafe.Add(a, _consts[2]))
	eR = m.T0[eQ].(func(*base.Module, int32, int32, int32) int32)(m, 8876285, 17, 1)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1012)) = 9361328
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = eR
	e = Fn9625(m, b+692)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	C = Fn9441(m, 32)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 55834574848
	*(*int64)(unsafe.Add(a, uint32(C))) = 644245094401
	eV = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+29)) = uint8(eV)
	o3 = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = o3
	o4 = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(C)+21)) = o4
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = C
	eW = *(*int32)(unsafe.Add(a, _consts[2]))
	ah = m.T0[eW].(func(*base.Module, int32, int32, int32) int32)(m, 9077797, 4, 1)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	ec = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ec
	eY = Fn9648(m, e, ah, b+672, 1, 0, b+344)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	if e0&64 != 0 {
		goto b
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	bv = e1 - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bv
	if bv != 0 {
		goto b
	}
	Fn28045(m, ah)
	a = m.M
b:
	D = Fn9441(m, 40)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(D))) = 644245094401
	e3 = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+32)) = uint8(e3)
	o5 = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = o5
	o6 = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = o6
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = D
	e4 = *(*int32)(unsafe.Add(a, _consts[2]))
	ai = m.T0[e4].(func(*base.Module, int32, int32, int32) int32)(m, 9115068, 6, 1)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	ed = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ed
	e6 = Fn9648(m, e, ai, b+656, 1, 0, b+336)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	if e8&64 != 0 {
		goto c
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	bw = e9 - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bw
	if bw != 0 {
		goto c
	}
	Fn28045(m, ai)
	a = m.M
c:
	E = Fn9441(m, 32)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 55834574848
	*(*int64)(unsafe.Add(a, uint32(E))) = 644245094401
	fb = 0
	*(*uint8)(unsafe.Add(a, uint32(E)+29)) = uint8(fb)
	o7 = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = o7
	o8 = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(E)+21)) = o8
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = E
	fc = *(*int32)(unsafe.Add(a, _consts[2]))
	aj = m.T0[fc].(func(*base.Module, int32, int32, int32) int32)(m, 9205412, 7, 1)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	ee = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ee
	fe = Fn9648(m, e, aj, b+640, 1, 0, b+328)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+4)))
	if fg&64 != 0 {
		goto d
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aj)))
	bx = fh - 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bx
	if bx != 0 {
		goto d
	}
	Fn28045(m, aj)
	a = m.M
d:
	F = Fn9441(m, 32)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 55834574848
	*(*int64)(unsafe.Add(a, uint32(F))) = 644245094401
	fj = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+29)) = uint8(fj)
	o9 = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = o9
	pa = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(F)+21)) = pa
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = F
	fk = *(*int32)(unsafe.Add(a, _consts[2]))
	ak = m.T0[fk].(func(*base.Module, int32, int32, int32) int32)(m, 9126048, 16, 1)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	ef = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ef
	fm = Fn9648(m, e, ak, b+624, 1, 0, b+320)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+4)))
	if fo&64 != 0 {
		goto e
	}
	fp = *(*int32)(unsafe.Add(a, uint32(ak)))
	by = fp - 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = by
	if by != 0 {
		goto e
	}
	Fn28045(m, ak)
	a = m.M
e:
	G = Fn9441(m, 40)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(G))) = 644245094401
	fr = 0
	*(*uint8)(unsafe.Add(a, uint32(G)+32)) = uint8(fr)
	pb = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = pb
	pc = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = pc
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = G
	fs = *(*int32)(unsafe.Add(a, _consts[2]))
	al = m.T0[fs].(func(*base.Module, int32, int32, int32) int32)(m, 9193410, 6, 1)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	eg = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eg
	fu = Fn9648(m, e, al, b+608, 1, 0, b+312)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	if fw&64 != 0 {
		goto f
	}
	fx = *(*int32)(unsafe.Add(a, uint32(al)))
	bz = fx - 1
	*(*int32)(unsafe.Add(a, uint32(al))) = bz
	if bz != 0 {
		goto f
	}
	Fn28045(m, al)
	a = m.M
f:
	H = Fn9441(m, 40)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(H))) = 644245094401
	fz = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+32)) = uint8(fz)
	pd = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = pd
	pe = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = pe
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = H
	fA = *(*int32)(unsafe.Add(a, _consts[2]))
	am = m.T0[fA].(func(*base.Module, int32, int32, int32) int32)(m, 9209262, 6, 1)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	eh = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eh
	fC = Fn9648(m, e, am, b+592, 1, 0, b+304)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(am)+4)))
	if fE&64 != 0 {
		goto g
	}
	fF = *(*int32)(unsafe.Add(a, uint32(am)))
	bA = fF - 1
	*(*int32)(unsafe.Add(a, uint32(am))) = bA
	if bA != 0 {
		goto g
	}
	Fn28045(m, am)
	a = m.M
g:
	I = Fn9441(m, 40)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(I))) = 644245094401
	fH = 0
	*(*uint8)(unsafe.Add(a, uint32(I)+32)) = uint8(fH)
	pf = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = pf
	pg = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = pg
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = I
	fI = *(*int32)(unsafe.Add(a, _consts[2]))
	an = m.T0[fI].(func(*base.Module, int32, int32, int32) int32)(m, 9173855, 7, 1)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	ei = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ei
	fK = Fn9648(m, e, an, b+568, 1, 0, b+296)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(an)+4)))
	if fM&64 != 0 {
		goto h
	}
	fN = *(*int32)(unsafe.Add(a, uint32(an)))
	bB = fN - 1
	*(*int32)(unsafe.Add(a, uint32(an))) = bB
	if bB != 0 {
		goto h
	}
	Fn28045(m, an)
	a = m.M
h:
	J = Fn9441(m, 40)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(J))) = 644245094401
	fP = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+32)) = uint8(fP)
	ph = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = ph
	pi = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = pi
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = J
	fQ = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = m.T0[fQ].(func(*base.Module, int32, int32, int32) int32)(m, 9188118, 7, 1)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	ej = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ej
	fS = Fn9648(m, e, ao, b+544, 1, 0, b+288)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+4)))
	if fU&64 != 0 {
		goto i
	}
	fV = *(*int32)(unsafe.Add(a, uint32(ao)))
	bC = fV - 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bC
	if bC != 0 {
		goto i
	}
	Fn28045(m, ao)
	a = m.M
i:
	y = Fn9441(m, 40)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 90194313216
	*(*int64)(unsafe.Add(a, uint32(y))) = 644245094401
	fX = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+37)) = uint8(fX)
	pj = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = pj
	pk = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = pk
	pl = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(y)+29)) = pl
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = y
	fY = *(*int32)(unsafe.Add(a, _consts[2]))
	ap = m.T0[fY].(func(*base.Module, int32, int32, int32) int32)(m, 9204542, 7, 1)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	ek = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ek
	f0 = Fn9648(m, e, ap, b+520, 2049, 0, b+280)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+4)))
	if f2&64 != 0 {
		goto j
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	bD = f3 - 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bD
	if bD != 0 {
		goto j
	}
	Fn28045(m, ap)
	a = m.M
j:
	K = Fn9441(m, 40)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(K))) = 644245094401
	f5 = 0
	*(*uint8)(unsafe.Add(a, uint32(K)+32)) = uint8(f5)
	pm = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = pm
	pn = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = pn
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = K
	f6 = *(*int32)(unsafe.Add(a, _consts[2]))
	aq = m.T0[f6].(func(*base.Module, int32, int32, int32) int32)(m, 9193422, 7, 1)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	el = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = el
	f8 = Fn9648(m, e, aq, b+456, 1, 0, b+272)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+4)))
	if ga&64 != 0 {
		goto k
	}
	gb = *(*int32)(unsafe.Add(a, uint32(aq)))
	bE = gb - 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bE
	if bE != 0 {
		goto k
	}
	Fn28045(m, aq)
	a = m.M
k:
	L = Fn9441(m, 32)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 55834574848
	*(*int64)(unsafe.Add(a, uint32(L))) = 644245094401
	gd = 0
	*(*uint8)(unsafe.Add(a, uint32(L)+29)) = uint8(gd)
	po = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = po
	pp = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(L)+21)) = pp
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = L
	ge = *(*int32)(unsafe.Add(a, _consts[2]))
	ar = m.T0[ge].(func(*base.Module, int32, int32, int32) int32)(m, 9160271, 7, 1)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	em = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = em
	gg = Fn9648(m, e, ar, b+432, 1, 0, b+264)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+4)))
	if gi&64 != 0 {
		goto l
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ar)))
	bF = gj - 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bF
	if bF != 0 {
		goto l
	}
	Fn28045(m, ar)
	a = m.M
l:
	N = Fn9441(m, 32)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 64424509440
	*(*int64)(unsafe.Add(a, uint32(N))) = 644245094401
	gl = 0
	*(*uint8)(unsafe.Add(a, uint32(N)+31)) = uint8(gl)
	pq = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = pq
	pr = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(N)+23)) = pr
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = N
	gm = *(*int32)(unsafe.Add(a, _consts[2]))
	as = m.T0[gm].(func(*base.Module, int32, int32, int32) int32)(m, 9126026, 16, 1)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	en = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = en
	gp = Fn9648(m, e, as, b+408, 1, 0, b+256)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	if gr&64 != 0 {
		goto m
	}
	gs = *(*int32)(unsafe.Add(a, uint32(as)))
	bG = gs - 1
	*(*int32)(unsafe.Add(a, uint32(as))) = bG
	if bG != 0 {
		goto m
	}
	Fn28045(m, as)
	a = m.M
m:
	O = Fn9441(m, 40)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(O))) = 644245094401
	gu = 0
	*(*uint8)(unsafe.Add(a, uint32(O)+32)) = uint8(gu)
	ps = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = ps
	pt = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = pt
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = O
	gv = *(*int32)(unsafe.Add(a, _consts[2]))
	at = m.T0[gv].(func(*base.Module, int32, int32, int32) int32)(m, 9040139, 3, 1)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	eo = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eo
	gx = Fn9648(m, e, at, b+384, 1, 0, b+248)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(at)+4)))
	if gz&64 != 0 {
		goto n
	}
	gA = *(*int32)(unsafe.Add(a, uint32(at)))
	bH = gA - 1
	*(*int32)(unsafe.Add(a, uint32(at))) = bH
	if bH != 0 {
		goto n
	}
	Fn28045(m, at)
	a = m.M
n:
	P = Fn9441(m, 32)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 55834574848
	*(*int64)(unsafe.Add(a, uint32(P))) = 644245094401
	gC = 0
	*(*uint8)(unsafe.Add(a, uint32(P)+29)) = uint8(gC)
	pu = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = pu
	pv = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(P)+21)) = pv
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = P
	gD = *(*int32)(unsafe.Add(a, _consts[2]))
	au = m.T0[gD].(func(*base.Module, int32, int32, int32) int32)(m, 9130394, 3, 1)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	ep = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ep
	gF = Fn9648(m, e, au, b+360, 1, 0, b+240)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(au)+4)))
	if gH&64 != 0 {
		goto o
	}
	gI = *(*int32)(unsafe.Add(a, uint32(au)))
	bI = gI - 1
	*(*int32)(unsafe.Add(a, uint32(au))) = bI
	if bI != 0 {
		goto o
	}
	Fn28045(m, au)
	a = m.M
o:
	gJ = *(*int32)(unsafe.Add(a, _consts[22]))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+336))
	bJ = 2
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bK = 0
	Q = Fn9728(m, f0+20, gK, bJ, base.B2i32(gL != bJ), bK, bK)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, _consts[22]))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+376))
	*(*int32)(unsafe.Add(a, uint32(Q)+40)) = bM
	gN = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if gN&64 != 0 {
		goto P
	}
	bN = 262
Q:
	*(*int32)(unsafe.Add(a, uint32(Q)+48)) = bN
	gO = *(*int32)(unsafe.Add(a, uint32(bL)+340))
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = gO
	av = Fn9441(m, 88)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = 283467841536
	*(*int64)(unsafe.Add(a, uint32(av))) = 644245094401
	base.MemoryCopy(m, av+16, int32(9026301), int32(66))
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(av)+82)) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(Q)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(Q)+64)) = av
	gQ = 25643208
	gR = *(*int32)(unsafe.Add(a, _consts[22]))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+112))
	*(*int32)(unsafe.Add(a, uint32(Q)+56)) = gS
	gT = Fn11258(m, e+44, 8625296, 8)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(gT)))
	gU = *(*int32)(unsafe.Add(a, _consts[22]))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+336))
	bP = 2
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	R = Fn9728(m, bO+32, gV, bP, base.B2i32(gW != bP), a4, a4)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[22]))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+376))
	*(*int32)(unsafe.Add(a, uint32(R)+40)) = bR
	gY = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	if gY&64 != 0 {
		goto R
	}
	bS = 262
S:
	*(*int32)(unsafe.Add(a, uint32(R)+48)) = bS
	gZ = *(*int32)(unsafe.Add(a, uint32(bQ)+340))
	*(*int32)(unsafe.Add(a, uint32(R)+32)) = gZ
	aw = Fn9441(m, 120)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = 416611827712
	*(*int64)(unsafe.Add(a, uint32(aw))) = 644245094401
	base.MemoryCopy(m, aw+16, int32(9256258), int32(97))
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(aw)+113)) = uint8(bT)
	*(*int32)(unsafe.Add(a, uint32(R)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(R)+64)) = aw
	g1 = *(*int32)(unsafe.Add(a, _consts[22]))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+112))
	*(*int32)(unsafe.Add(a, uint32(R)+56)) = g2
	bU = 1
	*(*int32)(unsafe.Add(a, uint32(e)+252)) = bU
	*(*int32)(unsafe.Add(a, _consts[23])) = e
	base.MemoryFill(m, b+692, bT, int32(332))
	g3 = *(*int32)(unsafe.Add(a, _consts[2]))
	g4 = m.T0[g3].(func(*base.Module, int32, int32, int32) int32)(m, 8822084, 8, bU)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1012)) = 9361808
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = g4
	bV = 0
	ax = Fn9623(m, b+692, bV, bV)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = e
	Fn9624(m, ax, 1, b+224)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	g8 = Fn11258(m, ax+44, 8625296, 8)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(g8)))
	g9 = *(*int32)(unsafe.Add(a, _consts[22]))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+336))
	bX = 2
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	bY = 0
	S = Fn9728(m, bW+32, ha, bX, base.B2i32(hb != bX), bY, bY)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[22]))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+376))
	*(*int32)(unsafe.Add(a, uint32(S)+40)) = b0
	hd = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	if hd&64 != 0 {
		goto T
	}
	b1 = 262
U:
	*(*int32)(unsafe.Add(a, uint32(S)+48)) = b1
	he = *(*int32)(unsafe.Add(a, uint32(bZ)+340))
	*(*int32)(unsafe.Add(a, uint32(S)+32)) = he
	ay = Fn9441(m, 120)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = 416611827712
	*(*int64)(unsafe.Add(a, uint32(ay))) = 644245094401
	base.MemoryCopy(m, ay+16, int32(9256258), int32(97))
	b2 = 0
	*(*uint8)(unsafe.Add(a, uint32(ay)+113)) = uint8(b2)
	*(*int32)(unsafe.Add(a, uint32(S)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = ay
	hg = *(*int32)(unsafe.Add(a, _consts[22]))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+112))
	*(*int32)(unsafe.Add(a, uint32(S)+56)) = hh
	*(*int32)(unsafe.Add(a, _consts[24])) = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+252)) = 2
	b3 = 25527708
	*(*int32)(unsafe.Add(a, uint32(ax)+240)) = b3
	base.MemoryCopy(m, b3, int32(23223184), int32(96))
	*(*int32)(unsafe.Add(a, _consts[25])) = 3
	*(*int32)(unsafe.Add(a, _consts[26])) = 4
	*(*int32)(unsafe.Add(a, _consts[27])) = 5
	*(*int32)(unsafe.Add(a, _consts[28])) = 6
	*(*int32)(unsafe.Add(a, _consts[29])) = 8
	*(*int32)(unsafe.Add(a, _consts[30])) = 7
	hi = *(*int32)(unsafe.Add(a, _consts[23]))
	base.MemoryFill(m, b+692, b2, int32(332))
	hj = *(*int32)(unsafe.Add(a, _consts[2]))
	hk = m.T0[hj].(func(*base.Module, int32, int32, int32) int32)(m, 8837238, 17, 1)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1012)) = 9363264
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = hk
	b4 = 0
	az = Fn9623(m, b+692, b4, b4)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = hi
	Fn9624(m, az, 1, b+208)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	o = az + 44
	ho = Fn11258(m, o, 8625296, 8)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = *(*int32)(unsafe.Add(a, _consts[22]))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+336))
	b6 = 2
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	b7 = 0
	T = Fn9728(m, b5+32, hq, b6, base.B2i32(hr != b6), b7, b7)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[22]))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+376))
	*(*int32)(unsafe.Add(a, uint32(T)+40)) = b9
	ht = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	if ht&64 != 0 {
		goto V
	}
	ca = 262
W:
	*(*int32)(unsafe.Add(a, uint32(T)+48)) = ca
	hu = *(*int32)(unsafe.Add(a, uint32(b8)+340))
	*(*int32)(unsafe.Add(a, uint32(T)+32)) = hu
	aA = Fn9441(m, 120)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = 416611827712
	*(*int64)(unsafe.Add(a, uint32(aA))) = 644245094401
	base.MemoryCopy(m, aA+16, int32(9256258), int32(97))
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(aA)+113)) = uint8(a5)
	*(*int32)(unsafe.Add(a, uint32(T)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(T)+64)) = aA
	hw = 25643208
	hx = *(*int32)(unsafe.Add(a, _consts[22]))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+112))
	*(*int32)(unsafe.Add(a, uint32(T)+56)) = hy
	hz = Fn11258(m, o, 8405047, 6)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(hz)))
	hA = *(*int32)(unsafe.Add(a, _consts[22]))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+344))
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	a6 = Fn9728(m, cb+32, hB, 1, base.B2i32(hC != 2), a5, a5)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	i = Fn9441(m, 88)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 274877906944
	*(*int64)(unsafe.Add(a, uint32(i))) = 644245094401
	pw = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = pw
	px = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = px
	py = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = py
	pz = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = pz
	pA = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = pA
	pB = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = pB
	pC = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(i)+64)) = pC
	pD = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(i)+72)) = pD
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+80)) = uint8(a7)
	*(*int32)(unsafe.Add(a, uint32(a6)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(a6)+40)) = i
	hF = 25643208
	hG = *(*int32)(unsafe.Add(a, _consts[22]))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+112))
	*(*int32)(unsafe.Add(a, uint32(a6)+32)) = hH
	hI = Fn11258(m, o, 8937832, 3)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(hI)))
	hJ = *(*int32)(unsafe.Add(a, _consts[22]))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+344))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	a8 = Fn9728(m, cc+32, hK, 1, base.B2i32(hL != 2), a7, a7)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	j = Fn9441(m, 80)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 261993005056
	*(*int64)(unsafe.Add(a, uint32(j))) = 644245094401
	pE = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = pE
	pF = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = pF
	pG = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = pG
	pH = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = pH
	pI = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = pI
	pJ = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(j)+56)) = pJ
	pK = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(j)+64)) = pK
	pL = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(j)+69)) = pL
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+77)) = uint8(a9)
	*(*int32)(unsafe.Add(a, uint32(a8)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(a8)+40)) = j
	hO = 25643208
	hP = *(*int32)(unsafe.Add(a, _consts[22]))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+112))
	*(*int32)(unsafe.Add(a, uint32(a8)+32)) = hQ
	hR = Fn11258(m, o, 8991367, 3)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(hR)))
	hS = *(*int32)(unsafe.Add(a, _consts[22]))
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+344))
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	ba = Fn9728(m, cd+32, hT, 1, base.B2i32(hU != 2), a9, a9)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	k = Fn9441(m, 80)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 261993005056
	*(*int64)(unsafe.Add(a, uint32(k))) = 644245094401
	pM = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = pM
	pN = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = pN
	pO = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = pO
	pP = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = pP
	pQ = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = pQ
	pR = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(k)+56)) = pR
	pS = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(k)+64)) = pS
	pT = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(k)+69)) = pT
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+77)) = uint8(bb)
	*(*int32)(unsafe.Add(a, uint32(ba)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(ba)+40)) = k
	hX = 25643208
	hY = *(*int32)(unsafe.Add(a, _consts[22]))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+112))
	*(*int32)(unsafe.Add(a, uint32(ba)+32)) = hZ
	h0 = Fn11258(m, o, 8817467, 11)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(h0)))
	h1 = *(*int32)(unsafe.Add(a, _consts[22]))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+344))
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	bc = Fn9728(m, ce+32, h2, 1, base.B2i32(h3 != 2), bb, bb)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	aB = Fn9441(m, 88)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 296352743424
	*(*int64)(unsafe.Add(a, uint32(aB))) = 644245094401
	base.MemoryCopy(m, aB+16, int32(8770482), int32(69))
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(aB)+85)) = uint8(bd)
	*(*int32)(unsafe.Add(a, uint32(bc)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(bc)+40)) = aB
	h6 = 25643208
	h7 = *(*int32)(unsafe.Add(a, _consts[22]))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+112))
	*(*int32)(unsafe.Add(a, uint32(bc)+32)) = h8
	h9 = Fn11258(m, o, 8820117, 7)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(h9)))
	ia = *(*int32)(unsafe.Add(a, _consts[22]))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+344))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	be = Fn9728(m, cf+32, ib, 1, base.B2i32(ic != 2), bd, bd)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	aC = Fn9441(m, 88)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = 279172874240
	*(*int64)(unsafe.Add(a, uint32(aC))) = 644245094401
	base.MemoryCopy(m, aC+16, int32(8770552), int32(65))
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(aC)+81)) = uint8(bf)
	*(*int32)(unsafe.Add(a, uint32(be)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(be)+40)) = aC
	ig = 25643208
	ih = *(*int32)(unsafe.Add(a, _consts[22]))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+112))
	*(*int32)(unsafe.Add(a, uint32(be)+32)) = ii
	ij = Fn11258(m, o, 8792605, 7)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(ij)))
	ik = *(*int32)(unsafe.Add(a, _consts[22]))
	il = *(*int32)(unsafe.Add(a, uint32(ik)+344))
	im = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	bg = Fn9728(m, cg+32, il, 1, base.B2i32(im != 2), bf, bf)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	aD = Fn9441(m, 88)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 279172874240
	*(*int64)(unsafe.Add(a, uint32(aD))) = 644245094401
	base.MemoryCopy(m, aD+16, int32(8770347), int32(65))
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(aD)+81)) = uint8(bh)
	*(*int32)(unsafe.Add(a, uint32(bg)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(bg)+40)) = aD
	ip = 25643208
	iq = *(*int32)(unsafe.Add(a, _consts[22]))
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+112))
	*(*int32)(unsafe.Add(a, uint32(bg)+32)) = ir
	is = Fn11258(m, o, 8793416, 10)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(is)))
	it = *(*int32)(unsafe.Add(a, _consts[22]))
	iu = *(*int32)(unsafe.Add(a, uint32(it)+344))
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	bi = Fn9728(m, ch+32, iu, 1, base.B2i32(iv != 2), bh, bh)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	aE = Fn9441(m, 88)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 292057776128
	*(*int64)(unsafe.Add(a, uint32(aE))) = 644245094401
	base.MemoryCopy(m, aE+16, int32(8770413), int32(68))
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(aE)+84)) = uint8(bj)
	*(*int32)(unsafe.Add(a, uint32(bi)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(bi)+40)) = aE
	iy = 25643208
	iz = *(*int32)(unsafe.Add(a, _consts[22]))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+112))
	*(*int32)(unsafe.Add(a, uint32(bi)+32)) = iA
	iB = Fn11258(m, o, 8627804, 12)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(iB)))
	iC = *(*int32)(unsafe.Add(a, _consts[22]))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+344))
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	bk = Fn9728(m, ci+32, iD, 1, base.B2i32(iE != 2), bj, bj)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	aF = Fn9441(m, 88)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 300647710720
	*(*int64)(unsafe.Add(a, uint32(aF))) = 644245094401
	base.MemoryCopy(m, aF+16, int32(8770276), int32(70))
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(aF)+86)) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(bk)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(bk)+40)) = aF
	iH = 25643208
	iI = *(*int32)(unsafe.Add(a, _consts[22]))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+112))
	*(*int32)(unsafe.Add(a, uint32(bk)+32)) = iJ
	iK = Fn11258(m, o, 8884083, 14)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(iK)))
	iL = *(*int32)(unsafe.Add(a, _consts[22]))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+344))
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	bm = Fn9728(m, cj+32, iM, 1, base.B2i32(iN != 2), bl, bl)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	aG = Fn9441(m, 96)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 309237645312
	*(*int64)(unsafe.Add(a, uint32(aG))) = 644245094401
	base.MemoryCopy(m, aG+16, int32(8770618), int32(72))
	ck = 0
	*(*uint8)(unsafe.Add(a, uint32(aG)+88)) = uint8(ck)
	*(*int32)(unsafe.Add(a, uint32(bm)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(bm)+40)) = aG
	iQ = *(*int32)(unsafe.Add(a, _consts[22]))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+112))
	*(*int32)(unsafe.Add(a, uint32(bm)+32)) = iR
	*(*int32)(unsafe.Add(a, _consts[55])) = az
	*(*int32)(unsafe.Add(a, uint32(az)+252)) = 2
	*(*int32)(unsafe.Add(a, uint32(az)+240)) = 25527708
	base.MemoryFill(m, b+692, ck, int32(332))
	iS = *(*int32)(unsafe.Add(a, _consts[2]))
	iT = m.T0[iS].(func(*base.Module, int32, int32, int32) int32)(m, 8818530, 12, 1)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1012)) = 9364560
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = iT
	cl = 0
	f = Fn9623(m, b+692, cl, cl)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = 4
	cm = 1
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = cm
	iW = *(*int32)(unsafe.Add(a, _consts[2]))
	aH = m.T0[iW].(func(*base.Module, int32, int32, int32) int32)(m, 9137473, 6, cm)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	eq = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eq
	iY = Fn9648(m, f, aH, b+672, 1, 0, b+200)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+4)))
	if i0&64 != 0 {
		goto p
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(aH)))
	cn = i1 - 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = cn
	if cn != 0 {
		goto p
	}
	Fn28045(m, aH)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = 2
	i2 = *(*int32)(unsafe.Add(a, _consts[2]))
	aI = m.T0[i2].(func(*base.Module, int32, int32, int32) int32)(m, 9137480, 7, 1)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	er = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = er
	i4 = Fn9648(m, f, aI, b+656, 1, 0, b+192)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+4)))
	if i6&64 != 0 {
		goto q
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	co = i7 - 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = co
	if co != 0 {
		goto q
	}
	Fn28045(m, aI)
	a = m.M
q:
	cp = 4
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = cp
	i8 = *(*int32)(unsafe.Add(a, _consts[2]))
	aJ = m.T0[i8].(func(*base.Module, int32, int32, int32) int32)(m, 9137462, 10, 1)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	es = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = es
	ja = Fn9648(m, f, aJ, b+640, 1, 0, b+184)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+4)))
	if jc&64 != 0 {
		goto r
	}
	jd = *(*int32)(unsafe.Add(a, uint32(aJ)))
	cq = jd - 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cq
	if cq != 0 {
		goto r
	}
	Fn28045(m, aJ)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = 8
	je = *(*int32)(unsafe.Add(a, _consts[2]))
	aK = m.T0[je].(func(*base.Module, int32, int32, int32) int32)(m, 9128268, 6, 1)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	et = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = et
	jg = Fn9648(m, f, aK, b+624, 1, 0, b+176)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+4)))
	if ji&64 != 0 {
		goto s
	}
	jj = *(*int32)(unsafe.Add(a, uint32(aK)))
	cr = jj - 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cr
	if cr != 0 {
		goto s
	}
	Fn28045(m, aK)
	a = m.M
s:
	cs = 4
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = 16
	jk = *(*int32)(unsafe.Add(a, _consts[2]))
	aL = m.T0[jk].(func(*base.Module, int32, int32, int32) int32)(m, 9134763, cs, 1)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	eu = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eu
	jm = Fn9648(m, f, aL, b+608, 1, 0, b+168)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+4)))
	if jo&64 != 0 {
		goto t
	}
	jp = *(*int32)(unsafe.Add(a, uint32(aL)))
	ct = jp - 1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ct
	if ct != 0 {
		goto t
	}
	Fn28045(m, aL)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = 32
	jq = *(*int32)(unsafe.Add(a, _consts[2]))
	aM = m.T0[jq].(func(*base.Module, int32, int32, int32) int32)(m, 9128148, 8, 1)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	ev = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ev
	js = Fn9648(m, f, aM, b+592, 1, 0, b+160)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+4)))
	if ju&64 != 0 {
		goto u
	}
	jv = *(*int32)(unsafe.Add(a, uint32(aM)))
	cu = jv - 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cu
	if cu != 0 {
		goto u
	}
	Fn28045(m, aM)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = 64
	jw = *(*int32)(unsafe.Add(a, _consts[2]))
	aN = m.T0[jw].(func(*base.Module, int32, int32, int32) int32)(m, 9134782, 9, 1)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	ew = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ew
	jy = Fn9648(m, f, aN, b+568, 1, 0, b+152)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+4)))
	if jA&64 != 0 {
		goto v
	}
	jB = *(*int32)(unsafe.Add(a, uint32(aN)))
	cv = jB - 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = cv
	if cv != 0 {
		goto v
	}
	Fn28045(m, aN)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = 128
	jC = *(*int32)(unsafe.Add(a, _consts[2]))
	aO = m.T0[jC].(func(*base.Module, int32, int32, int32) int32)(m, 9109524, 6, 1)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	ex = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ex
	jE = Fn9648(m, f, aO, b+544, 1, 0, b+144)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+4)))
	if jG&64 != 0 {
		goto w
	}
	jH = *(*int32)(unsafe.Add(a, uint32(aO)))
	cw = jH - 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = cw
	if cw != 0 {
		goto w
	}
	Fn28045(m, aO)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 256
	jI = *(*int32)(unsafe.Add(a, _consts[2]))
	aP = m.T0[jI].(func(*base.Module, int32, int32, int32) int32)(m, 9076652, 6, 1)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	ey = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ey
	jK = Fn9648(m, f, aP, b+520, 1, 0, b+136)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+4)))
	if jM&64 != 0 {
		goto x
	}
	jN = *(*int32)(unsafe.Add(a, uint32(aP)))
	cx = jN - 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cx
	if cx != 0 {
		goto x
	}
	Fn28045(m, aP)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = 512
	jO = *(*int32)(unsafe.Add(a, _consts[2]))
	aQ = m.T0[jO].(func(*base.Module, int32, int32, int32) int32)(m, 9128864, 7, 1)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	ez = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ez
	jQ = Fn9648(m, f, aQ, b+456, 1, 0, b+128)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+4)))
	if jS&64 != 0 {
		goto y
	}
	jT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cy = jT - 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cy
	if cy != 0 {
		goto y
	}
	Fn28045(m, aQ)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 1024
	jU = *(*int32)(unsafe.Add(a, _consts[2]))
	aR = m.T0[jU].(func(*base.Module, int32, int32, int32) int32)(m, 9127308, 3, 1)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	eA = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eA
	jW = Fn9648(m, f, aR, b+432, 1, 0, b+120)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+4)))
	if jY&64 != 0 {
		goto z
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(aR)))
	cz = jZ - 1
	*(*int32)(unsafe.Add(a, uint32(aR))) = cz
	if cz != 0 {
		goto z
	}
	Fn28045(m, aR)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = 2047
	j0 = *(*int32)(unsafe.Add(a, _consts[2]))
	aS = m.T0[j0].(func(*base.Module, int32, int32, int32) int32)(m, 9083615, 3, 1)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	eB = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eB
	j2 = Fn9648(m, f, aS, b+408, 1, 0, b+112)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+4)))
	if j4&64 != 0 {
		goto A
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(aS)))
	cA = j5 - 1
	*(*int32)(unsafe.Add(a, uint32(aS))) = cA
	if cA != 0 {
		goto A
	}
	Fn28045(m, aS)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 4095
	j6 = *(*int32)(unsafe.Add(a, _consts[2]))
	aT = m.T0[j6].(func(*base.Module, int32, int32, int32) int32)(m, 9129233, 11, 1)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	eC = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eC
	j8 = Fn9648(m, f, aT, b+384, 1, 0, b+104)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+4)))
	if ka&64 != 0 {
		goto B
	}
	kb = *(*int32)(unsafe.Add(a, uint32(aT)))
	cB = kb - 1
	*(*int32)(unsafe.Add(a, uint32(aT))) = cB
	if cB != 0 {
		goto B
	}
	Fn28045(m, aT)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 4096
	kc = *(*int32)(unsafe.Add(a, _consts[2]))
	aU = m.T0[kc].(func(*base.Module, int32, int32, int32) int32)(m, 9009028, 11, 1)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	eD = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eD
	ke = Fn9648(m, f, aU, b+360, 1, 0, b+96)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+4)))
	if kg&64 != 0 {
		goto C
	}
	kh = *(*int32)(unsafe.Add(a, uint32(aU)))
	cC = kh - 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = cC
	if cC != 0 {
		goto C
	}
	Fn28045(m, aU)
	a = m.M
C:
	ki = Fn11258(m, f+44, 8625296, 8)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(ki)))
	kj = *(*int32)(unsafe.Add(a, _consts[22]))
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+336))
	cE = 2
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	cF = 0
	U = Fn9728(m, cD+32, kk, cE, base.B2i32(kl != cE), cF, cF)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, _consts[22]))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+376))
	*(*int32)(unsafe.Add(a, uint32(U)+40)) = cH
	kn = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	if kn&64 != 0 {
		goto X
	}
	cI = 262
Y:
	*(*int32)(unsafe.Add(a, uint32(U)+48)) = cI
	ko = *(*int32)(unsafe.Add(a, uint32(cG)+340))
	*(*int32)(unsafe.Add(a, uint32(U)+32)) = ko
	aV = Fn9441(m, 120)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = 416611827712
	*(*int64)(unsafe.Add(a, uint32(aV))) = 644245094401
	base.MemoryCopy(m, aV+16, int32(9256258), int32(97))
	cJ = 0
	*(*uint8)(unsafe.Add(a, uint32(aV)+113)) = uint8(cJ)
	*(*int32)(unsafe.Add(a, uint32(U)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(U)+64)) = aV
	kq = *(*int32)(unsafe.Add(a, _consts[22]))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+112))
	*(*int32)(unsafe.Add(a, uint32(U)+56)) = kr
	*(*int32)(unsafe.Add(a, uint32(f)+252)) = 8
	*(*int32)(unsafe.Add(a, _consts[56])) = f
	cK = 25527812
	*(*int32)(unsafe.Add(a, uint32(f)+240)) = cK
	base.MemoryCopy(m, cK, int32(23223184), int32(96))
	*(*int32)(unsafe.Add(a, _consts[57])) = 9
	*(*int32)(unsafe.Add(a, _consts[58])) = 10
	*(*int32)(unsafe.Add(a, _consts[59])) = 11
	*(*int32)(unsafe.Add(a, _consts[60])) = 24
	cL = 12
	*(*int32)(unsafe.Add(a, _consts[61])) = cL
	*(*int32)(unsafe.Add(a, _consts[62])) = 13
	*(*int32)(unsafe.Add(a, _consts[63])) = 14
	base.MemoryFill(m, b+692, cJ, int32(332))
	ks = *(*int32)(unsafe.Add(a, _consts[2]))
	kt = m.T0[ks].(func(*base.Module, int32, int32, int32) int32)(m, 8716151, cL, 1)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1012)) = 9365136
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = kt
	cM = 0
	a1 = Fn9623(m, b+692, cM, cM)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	kw = Fn11258(m, a1+44, 8625296, 8)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(kw)))
	kx = *(*int32)(unsafe.Add(a, _consts[22]))
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+336))
	cO = 2
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	cP = 0
	V = Fn9728(m, cN+32, ky, cO, base.B2i32(kz != cO), cP, cP)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[22]))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+376))
	*(*int32)(unsafe.Add(a, uint32(V)+40)) = cR
	kB = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	if kB&64 != 0 {
		goto Z
	}
	cS = 262
aa:
	*(*int32)(unsafe.Add(a, uint32(V)+48)) = cS
	kC = *(*int32)(unsafe.Add(a, uint32(cQ)+340))
	*(*int32)(unsafe.Add(a, uint32(V)+32)) = kC
	aW = Fn9441(m, 120)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = 416611827712
	*(*int64)(unsafe.Add(a, uint32(aW))) = 644245094401
	bn = 16
	base.MemoryCopy(m, aW+bn, int32(9256258), int32(97))
	cT = 0
	*(*uint8)(unsafe.Add(a, uint32(aW)+113)) = uint8(cT)
	*(*int32)(unsafe.Add(a, uint32(V)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(V)+64)) = aW
	kE = *(*int32)(unsafe.Add(a, _consts[22]))
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+112))
	*(*int32)(unsafe.Add(a, uint32(V)+56)) = kF
	*(*int32)(unsafe.Add(a, _consts[64])) = a1
	*(*int32)(unsafe.Add(a, uint32(a1)+252)) = 15
	cU = 25527916
	*(*int32)(unsafe.Add(a, uint32(a1)+240)) = cU
	base.MemoryCopy(m, cU, int32(23223184), int32(104))
	*(*int32)(unsafe.Add(a, _consts[65])) = bn
	*(*int32)(unsafe.Add(a, _consts[66])) = 17
	*(*int32)(unsafe.Add(a, _consts[67])) = 18
	*(*int32)(unsafe.Add(a, _consts[68])) = bn
	*(*int32)(unsafe.Add(a, _consts[69])) = 19
	*(*int32)(unsafe.Add(a, _consts[70])) = 20
	*(*int32)(unsafe.Add(a, _consts[71])) = 21
	*(*int32)(unsafe.Add(a, _consts[72])) = 22
	*(*int32)(unsafe.Add(a, _consts[73])) = 23
	*(*int32)(unsafe.Add(a, _consts[74])) = 24
	kG = *(*int32)(unsafe.Add(a, _consts[75]))
	base.MemoryFill(m, b+692, cT, int32(332))
	kH = *(*int32)(unsafe.Add(a, _consts[2]))
	kI = m.T0[kH].(func(*base.Module, int32, int32, int32) int32)(m, 8879812, 10, 1)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1012)) = 9365456
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = kI
	cV = 0
	g = Fn9623(m, b+692, cV, cV)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kG
	Fn9624(m, g, 1, b+80)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = 4
	cW = 1
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = cW
	kM = *(*int32)(unsafe.Add(a, _consts[2]))
	aX = m.T0[kM].(func(*base.Module, int32, int32, int32) int32)(m, 9106581, 18, cW)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	eE = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eE
	kO = Fn9648(m, g, aX, b+672, 1, 0, b+72)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+4)))
	if kQ&64 != 0 {
		goto D
	}
	kR = *(*int32)(unsafe.Add(a, uint32(aX)))
	cX = kR - 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = cX
	if cX != 0 {
		goto D
	}
	Fn28045(m, aX)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = 2
	kS = *(*int32)(unsafe.Add(a, _consts[2]))
	aY = m.T0[kS].(func(*base.Module, int32, int32, int32) int32)(m, 9106617, 16, 1)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	eF = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eF
	kU = Fn9648(m, g, aY, b+656, 1, 0, b - -64)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+4)))
	if kW&64 != 0 {
		goto E
	}
	kX = *(*int32)(unsafe.Add(a, uint32(aY)))
	cY = kX - 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = cY
	if cY != 0 {
		goto E
	}
	Fn28045(m, aY)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = 0
	p = Fn9441(m, 24)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(p))) = 644245094401
	kZ = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+21)) = uint8(kZ)
	k0 = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = k0
	k1 = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	*(*uint8)(unsafe.Add(a, uint32(p)+20)) = uint8(k1)
	z = Fn9441(m, 40)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 73014444032
	*(*int64)(unsafe.Add(a, uint32(z))) = 644245094401
	cZ = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+33)) = uint8(cZ)
	c0 = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	*(*uint8)(unsafe.Add(a, uint32(z)+32)) = uint8(c0)
	eG = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = eG
	eH = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = 16777218
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = z
	pU = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = pU
	k3 = Fn9635(m, g, p, b+640, 513, cZ, b+56)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if k5&64 != 0 {
		goto F
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(p)))
	c1 = k6 - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = c1
	if c1 != 0 {
		goto F
	}
	Fn28045(m, p)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = 0
	q = Fn9441(m, 24)
	a = m.M
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(q))) = 644245094401
	k8 = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+23)) = uint8(k8)
	k9 = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = k9
	la = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(q)+19)) = la
	A = Fn9441(m, 40)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 73014444032
	*(*int64)(unsafe.Add(a, uint32(A))) = 644245094401
	c2 = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+33)) = uint8(c2)
	*(*uint8)(unsafe.Add(a, uint32(A)+32)) = uint8(c0)
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = eG
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 16777218
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = A
	pV = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = pV
	lc = Fn9635(m, g, q, b+624, 513, c2, b+48)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	le = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if le&64 != 0 {
		goto G
	}
	lf = *(*int32)(unsafe.Add(a, uint32(q)))
	c3 = lf - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = c3
	if c3 != 0 {
		goto G
	}
	Fn28045(m, q)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = 0
	r = Fn9441(m, 24)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 12884901888
	*(*int64)(unsafe.Add(a, uint32(r))) = 644245094401
	lh = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+19)) = uint8(lh)
	li = int32(*(*uint16)(unsafe.Add(a, _consts[83])))
	*(*uint16)(unsafe.Add(a, uint32(r)+16)) = uint16(li)
	lj = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	*(*uint8)(unsafe.Add(a, uint32(r)+18)) = uint8(lj)
	B = Fn9441(m, 40)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 73014444032
	*(*int64)(unsafe.Add(a, uint32(B))) = 644245094401
	c4 = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+33)) = uint8(c4)
	ll = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	*(*uint8)(unsafe.Add(a, uint32(B)+32)) = uint8(ll)
	pW = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = pW
	pX = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = pX
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 16777218
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = B
	pY = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = pY
	lm = Fn9635(m, g, r, b+608, 513, c4, b+40)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if lo&64 != 0 {
		goto H
	}
	lp = *(*int32)(unsafe.Add(a, uint32(r)))
	c5 = lp - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = c5
	if c5 != 0 {
		goto H
	}
	Fn28045(m, r)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = 0
	w = Fn9441(m, 32)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	lr = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+24)) = uint8(lr)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = 7809653462537629289
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(w))) = 644245094401
	W = Fn9441(m, 32)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(W))) = 644245094401
	c6 = 0
	*(*uint8)(unsafe.Add(a, uint32(W)+28)) = uint8(c6)
	lt = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = lt
	pZ = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = pZ
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = 16777218
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = W
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p0
	lu = Fn9635(m, g, w, b+592, 513, c6, b+32)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if lw&64 != 0 {
		goto I
	}
	lx = *(*int32)(unsafe.Add(a, uint32(w)))
	c7 = lx - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = c7
	if c7 != 0 {
		goto I
	}
	Fn28045(m, w)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = 0
	s = Fn9441(m, 32)
	a = m.M
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(s))) = 644245094401
	c8 = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+27)) = uint8(c8)
	lz = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(s)+23)) = lz
	p1 = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = p1
	eI = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eI
	lA = Fn9635(m, g, s, b+568, 513, c8, b+24)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if lC&64 != 0 {
		goto J
	}
	lD = *(*int32)(unsafe.Add(a, uint32(s)))
	c9 = lD - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = c9
	if c9 != 0 {
		goto J
	}
	Fn28045(m, s)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = 0
	n = Fn9441(m, 40)
	a = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 77309411328
	*(*int64)(unsafe.Add(a, uint32(n))) = 644245094401
	da = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+34)) = uint8(da)
	lF = int32(*(*uint16)(unsafe.Add(a, _consts[89])))
	*(*uint16)(unsafe.Add(a, uint32(n)+32)) = uint16(lF)
	p2 = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = p2
	p3 = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = p3
	eJ = 51539607552
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eJ
	lG = Fn9635(m, g, n, b+544, 513, da, b+16)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if lI&64 != 0 {
		goto K
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(n)))
	db = lJ - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = db
	if db != 0 {
		goto K
	}
	Fn28045(m, n)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 0
	t = Fn9441(m, 40)
	a = m.M
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(t))) = 644245094401
	dc = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+32)) = uint8(dc)
	p4 = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = p4
	p5 = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = p5
	eK = 51539607552
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eK
	lL = Fn9635(m, g, t, b+520, 513, dc, b+8)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if lN&64 != 0 {
		goto L
	}
	lO = *(*int32)(unsafe.Add(a, uint32(t)))
	dd = lO - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = dd
	if dd != 0 {
		goto L
	}
	Fn28045(m, t)
	a = m.M
L:
	lP = Fn11258(m, g+44, 8625296, 8)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(lP)))
	lQ = *(*int32)(unsafe.Add(a, _consts[22]))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+336))
	df = 2
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	dg = 0
	X = Fn9728(m, de+32, lR, df, base.B2i32(lS != df), dg, dg)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, _consts[22]))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+376))
	*(*int32)(unsafe.Add(a, uint32(X)+40)) = di
	lU = *(*int32)(unsafe.Add(a, uint32(di)+4))
	if lU&64 != 0 {
		goto ab
	}
	dj = 262
ac:
	*(*int32)(unsafe.Add(a, uint32(X)+48)) = dj
	lV = *(*int32)(unsafe.Add(a, uint32(dh)+340))
	*(*int32)(unsafe.Add(a, uint32(X)+32)) = lV
	aZ = Fn9441(m, 120)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = 416611827712
	*(*int64)(unsafe.Add(a, uint32(aZ))) = 644245094401
	base.MemoryCopy(m, aZ+16, int32(9256258), int32(97))
	dk = 0
	*(*uint8)(unsafe.Add(a, uint32(aZ)+113)) = uint8(dk)
	*(*int32)(unsafe.Add(a, uint32(X)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(X)+64)) = aZ
	lX = *(*int32)(unsafe.Add(a, _consts[22]))
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+112))
	*(*int32)(unsafe.Add(a, uint32(X)+56)) = lY
	*(*int32)(unsafe.Add(a, uint32(g)+252)) = 25
	*(*int32)(unsafe.Add(a, _consts[94])) = g
	*(*int32)(unsafe.Add(a, uint32(g)+256)) = 26
	dl = 25528020
	*(*int32)(unsafe.Add(a, uint32(g)+240)) = dl
	base.MemoryCopy(m, dl, int32(23223184), int32(100))
	*(*int32)(unsafe.Add(a, _consts[95])) = 27
	*(*int32)(unsafe.Add(a, _consts[96])) = 28
	*(*int32)(unsafe.Add(a, _consts[97])) = 29
	dm = 32
	*(*int32)(unsafe.Add(a, _consts[98])) = dm
	*(*int32)(unsafe.Add(a, _consts[99])) = 30
	*(*int32)(unsafe.Add(a, _consts[100])) = 31
	*(*int32)(unsafe.Add(a, _consts[101])) = dm
	*(*int32)(unsafe.Add(a, _consts[102])) = 33
	*(*int32)(unsafe.Add(a, _consts[103])) = 34
	*(*int32)(unsafe.Add(a, _consts[104])) = 35
	lZ = *(*int32)(unsafe.Add(a, _consts[105]))
	base.MemoryFill(m, b+692, dk, int32(332))
	l2 = *(*int32)(unsafe.Add(a, _consts[2]))
	l3 = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, 8593207, 9, 1)
	a = m.M
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1012)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = l3
	dn = Fn9623(m, b+692, lZ, 8192)
	a = m.M
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = dn
	base.MemoryFill(m, b+692, int32(0), int32(332))
	l6 = *(*int32)(unsafe.Add(a, _consts[2]))
	l7 = m.T0[l6].(func(*base.Module, int32, int32, int32) int32)(m, 8593015, 15, 1)
	a = m.M
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1012)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = l7
	l9 = Fn9623(m, b+692, dn, 8192)
	a = m.M
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[107])) = l9
	mb = *(*int32)(unsafe.Add(a, _consts[106]))
	base.MemoryFill(m, b+692, int32(0), int32(332))
	mc = *(*int32)(unsafe.Add(a, _consts[2]))
	md = m.T0[mc].(func(*base.Module, int32, int32, int32) int32)(m, 8593282, 14, 1)
	a = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1012)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = md
	mf = Fn9623(m, b+692, mb, 8192)
	a = m.M
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = mf
	mh = *(*int32)(unsafe.Add(a, _consts[109]))
	base.MemoryFill(m, b+692, int32(0), int32(332))
	mi = *(*int32)(unsafe.Add(a, _consts[2]))
	mj = m.T0[mi].(func(*base.Module, int32, int32, int32) int32)(m, 8648532, 13, 1)
	a = m.M
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1012)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = mj
	do = Fn9623(m, b+692, mh, 8192)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[110])) = do
	base.MemoryFill(m, b+692, int32(0), int32(332))
	mm = *(*int32)(unsafe.Add(a, _consts[2]))
	mn = m.T0[mm].(func(*base.Module, int32, int32, int32) int32)(m, 8648546, 28, 1)
	a = m.M
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1012)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = mn
	mp = Fn9623(m, b+692, do, 8192)
	a = m.M
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = mp
	mr = *(*int32)(unsafe.Add(a, _consts[110]))
	base.MemoryFill(m, b+692, int32(0), int32(332))
	ms = *(*int32)(unsafe.Add(a, _consts[2]))
	mt = m.T0[ms].(func(*base.Module, int32, int32, int32) int32)(m, 8648065, 29, 1)
	a = m.M
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1012)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = mt
	mv = Fn9623(m, b+692, mr, 8192)
	a = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = mv
	mx = *(*int32)(unsafe.Add(a, _consts[110]))
	base.MemoryFill(m, b+692, int32(0), int32(332))
	my = *(*int32)(unsafe.Add(a, _consts[2]))
	mz = m.T0[my].(func(*base.Module, int32, int32, int32) int32)(m, 8648478, 28, 1)
	a = m.M
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1012)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = mz
	mB = Fn9623(m, b+692, mx, 8192)
	a = m.M
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = mB
	mD = *(*int32)(unsafe.Add(a, _consts[110]))
	base.MemoryFill(m, b+692, int32(0), int32(332))
	mE = *(*int32)(unsafe.Add(a, _consts[2]))
	mF = m.T0[mE].(func(*base.Module, int32, int32, int32) int32)(m, 8648406, 36, 1)
	a = m.M
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1012)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = mF
	mH = Fn9623(m, b+692, mD, 8192)
	a = m.M
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = mH
	mJ = *(*int32)(unsafe.Add(a, _consts[110]))
	base.MemoryFill(m, b+692, int32(0), int32(332))
	mK = *(*int32)(unsafe.Add(a, _consts[2]))
	mL = m.T0[mK].(func(*base.Module, int32, int32, int32) int32)(m, 8648443, 34, 1)
	a = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1012)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = mL
	mN = Fn9623(m, b+692, mJ, 8192)
	a = m.M
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = mN
	mP = Fn9958(m, 9077792, 9, 9064559, 1, l1)
	a = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	mR = Fn9958(m, 9115041, 11, 9031637, 1, l1)
	a = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	mT = Fn9958(m, 9205407, 12, 9067646, 1, l1)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	mV = Fn9958(m, 9126043, 21, 9064573, 1, l1)
	a = m.M
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	mX = Fn9958(m, 9193405, 11, 9069286, 1, l1)
	a = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	mZ = Fn9958(m, 9209257, 11, 9031620, 1, l1)
	a = m.M
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	m1 = Fn9958(m, 9173850, 12, 9069286, 1, l1)
	a = m.M
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	m3 = Fn9958(m, 9188113, 12, 9069303, 1, l1)
	a = m.M
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	dp = Fn9958(m, 9204537, 12, 9019387, 5, l1)
	a = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	m6 = Fn9958(m, 9193417, 12, 9069303, 1, l1)
	a = m.M
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	m8 = Fn9958(m, 9160266, 12, 9064559, 1, l1)
	a = m.M
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	na = Fn9958(m, 9126021, 21, 9064529, 1, l1)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	nc = Fn9958(m, 9040134, 8, 9069303, 1, l1)
	a = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	ne = Fn9958(m, 9130389, 8, 9064559, 1, l1)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	dq = Fn9955(m, 9065929, 22, 0, 5, l1)
	a = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	dr = Fn9955(m, 9096191, 19, 1, 5, l1)
	a = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	ds = Fn9955(m, 9114091, 19, 2, 5, l1)
	a = m.M
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	nj = *(*int32)(unsafe.Add(a, _consts[116]))
	nk = Fn11258(m, nj, 8820295, 8)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(nk)))
	nl = *(*int32)(unsafe.Add(a, _consts[22]))
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+336))
	du = 2
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	dv = 0
	Y = Fn9728(m, dt+32, nm, du, base.B2i32(nn != du), dv, dv)
	a = m.M
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, _consts[22]))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+360))
	*(*int32)(unsafe.Add(a, uint32(Y)+40)) = dx
	np = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	if np&64 != 0 {
		goto ad
	}
	dy = 262
ae:
	*(*int32)(unsafe.Add(a, uint32(Y)+48)) = dy
	nq = *(*int32)(unsafe.Add(a, uint32(dw)+340))
	*(*int32)(unsafe.Add(a, uint32(Y)+32)) = nq
	h = Fn9441(m, 56)
	a = m.M
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 167503724544
	*(*int64)(unsafe.Add(a, uint32(h))) = 644245094401
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+55)) = uint8(bo)
	p6 = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = p6
	p7 = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = p7
	p8 = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = p8
	p9 = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = p9
	qa = *(*int64)(unsafe.Add(a, _consts[121]))
	*(*int64)(unsafe.Add(a, uint32(h)+47)) = qa
	*(*int32)(unsafe.Add(a, uint32(Y)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(Y)+72)) = 262
	ns = 25643208
	nt = *(*int32)(unsafe.Add(a, _consts[22]))
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+112))
	*(*int32)(unsafe.Add(a, uint32(Y)+56)) = nu
	nv = *(*int32)(unsafe.Add(a, _consts[116]))
	nw = Fn11258(m, nv, 8820293, 10)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(nw)))
	nx = *(*int32)(unsafe.Add(a, _consts[22]))
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+336))
	dA = 2
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	Z = Fn9728(m, dz+32, ny, dA, base.B2i32(nz != dA), bo, bo)
	a = m.M
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, _consts[22]))
	dB = *(*int32)(unsafe.Add(a, uint32(bp)+360))
	*(*int32)(unsafe.Add(a, uint32(Z)+40)) = dB
	nB = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	if nB&64 != 0 {
		goto af
	}
	dC = 262
ag:
	*(*int32)(unsafe.Add(a, uint32(Z)+48)) = dC
	nC = *(*int32)(unsafe.Add(a, uint32(bp)+340))
	*(*int32)(unsafe.Add(a, uint32(Z)+32)) = nC
	*(*int32)(unsafe.Add(a, uint32(Z)+64)) = h
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if nD&64 != 0 {
		goto ah
	}
	nE = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = nE + 1
	dD = 262
ai:
	*(*int32)(unsafe.Add(a, uint32(Z)+72)) = dD
	nF = *(*int32)(unsafe.Add(a, uint32(bp)+112))
	*(*int32)(unsafe.Add(a, uint32(Z)+56)) = nF
	nG = *(*int32)(unsafe.Add(a, _consts[116]))
	nH = Fn11258(m, nG, 8800679, 12)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(nH)))
	nI = *(*int32)(unsafe.Add(a, _consts[22]))
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+336))
	dF = 2
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	dG = 0
	aa = Fn9728(m, dE+32, nJ, dF, base.B2i32(nK != dF), dG, dG)
	a = m.M
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, _consts[22]))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+360))
	*(*int32)(unsafe.Add(a, uint32(aa)+40)) = dI
	nM = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	if nM&64 != 0 {
		goto aj
	}
	dJ = 262
ak:
	*(*int32)(unsafe.Add(a, uint32(aa)+48)) = dJ
	nN = *(*int32)(unsafe.Add(a, uint32(dH)+340))
	*(*int32)(unsafe.Add(a, uint32(aa)+32)) = nN
	l = Fn9441(m, 48)
	a = m.M
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 115964116992
	*(*int64)(unsafe.Add(a, uint32(l))) = 644245094401
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+43)) = uint8(bq)
	qb = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = qb
	qc = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = qc
	qd = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = qd
	nP = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(l)+39)) = nP
	*(*int32)(unsafe.Add(a, uint32(aa)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(aa)+72)) = 262
	nQ = 25643208
	nR = *(*int32)(unsafe.Add(a, _consts[22]))
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+112))
	*(*int32)(unsafe.Add(a, uint32(aa)+56)) = nS
	nT = *(*int32)(unsafe.Add(a, _consts[116]))
	nU = Fn11258(m, nT, 8480178, 11)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(nU)))
	nV = *(*int32)(unsafe.Add(a, _consts[22]))
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+336))
	dL = 2
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	ab = Fn9728(m, dK+32, nW, dL, base.B2i32(nX != dL), bq, bq)
	a = m.M
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[22]))
	dM = *(*int32)(unsafe.Add(a, uint32(a2)+360))
	*(*int32)(unsafe.Add(a, uint32(ab)+40)) = dM
	nZ = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	if nZ&64 != 0 {
		goto al
	}
	dN = 262
am:
	*(*int32)(unsafe.Add(a, uint32(ab)+48)) = dN
	n0 = *(*int32)(unsafe.Add(a, uint32(a2)+340))
	*(*int32)(unsafe.Add(a, uint32(ab)+32)) = n0
	*(*int32)(unsafe.Add(a, uint32(ab)+64)) = l
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if n1&64 != 0 {
		goto an
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n2 + 1
	dO = 262
ao:
	*(*int32)(unsafe.Add(a, uint32(ab)+72)) = dO
	n3 = *(*int32)(unsafe.Add(a, uint32(a2)+112))
	*(*int32)(unsafe.Add(a, uint32(ab)+56)) = n3
	n4 = *(*int32)(unsafe.Add(a, uint32(a2)+336))
	n5 = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	dP = 0
	ac = Fn9728(m, dp+24, n4, 2, base.B2i32(n5&-256 != 2147483392), dP, dP)
	a = m.M
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[22]))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+376))
	*(*int32)(unsafe.Add(a, uint32(ac)+40)) = dR
	n7 = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	if n7&64 != 0 {
		goto ap
	}
	dS = 262
aq:
	*(*int32)(unsafe.Add(a, uint32(ac)+48)) = dS
	n8 = *(*int32)(unsafe.Add(a, uint32(dQ)+340))
	*(*int32)(unsafe.Add(a, uint32(ac)+32)) = n8
	a0 = Fn9441(m, 88)
	a = m.M
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(a0)+8)) = 283467841536
	*(*int64)(unsafe.Add(a, uint32(a0))) = 644245094401
	base.MemoryCopy(m, a0+16, int32(9026301), int32(66))
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(a0)+82)) = uint8(br)
	*(*int32)(unsafe.Add(a, uint32(ac)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(ac)+64)) = a0
	dT = *(*int32)(unsafe.Add(a, _consts[22]))
	oa = *(*int32)(unsafe.Add(a, uint32(dT)+112))
	*(*int32)(unsafe.Add(a, uint32(ac)+56)) = oa
	ob = *(*int32)(unsafe.Add(a, uint32(dT)+336))
	oc = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	ad = Fn9728(m, dq+24, ob, 2, base.B2i32(oc&-256 != 2147483392), br, br)
	a = m.M
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, _consts[22]))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+372))
	*(*int32)(unsafe.Add(a, uint32(ad)+40)) = dV
	oe = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	if oe&64 != 0 {
		goto ar
	}
	dW = 262
as:
	*(*int32)(unsafe.Add(a, uint32(ad)+48)) = dW
	of = *(*int32)(unsafe.Add(a, uint32(dU)+340))
	*(*int32)(unsafe.Add(a, uint32(ad)+32)) = of
	d = Fn9441(m, 80)
	a = m.M
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 249108103168
	*(*int64)(unsafe.Add(a, uint32(d))) = 644245094401
	qe = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = qe
	qf = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = qf
	qg = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = qg
	qh = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = qh
	qi = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = qi
	qj = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = qj
	qk = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = qk
	oh = int32(*(*uint16)(unsafe.Add(a, _consts[133])))
	*(*uint16)(unsafe.Add(a, uint32(d)+72)) = uint16(oh)
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+74)) = uint8(bs)
	*(*int32)(unsafe.Add(a, uint32(ad)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = d
	dX = *(*int32)(unsafe.Add(a, _consts[22]))
	oi = *(*int32)(unsafe.Add(a, uint32(dX)+112))
	*(*int32)(unsafe.Add(a, uint32(ad)+56)) = oi
	oj = *(*int32)(unsafe.Add(a, uint32(dX)+336))
	ok = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	ae = Fn9728(m, dr+24, oj, 2, base.B2i32(ok&-256 != 2147483392), bs, bs)
	a = m.M
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[22]))
	dY = *(*int32)(unsafe.Add(a, uint32(a3)+372))
	*(*int32)(unsafe.Add(a, uint32(ae)+40)) = dY
	om = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	if om&64 != 0 {
		goto at
	}
	dZ = 262
au:
	*(*int32)(unsafe.Add(a, uint32(ae)+48)) = dZ
	on = *(*int32)(unsafe.Add(a, uint32(a3)+340))
	*(*int32)(unsafe.Add(a, uint32(ae)+32)) = on
	*(*int32)(unsafe.Add(a, uint32(ae)+64)) = d
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if oo&64 != 0 {
		goto av
	}
	op = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = op + 1
	d0 = 262
aw:
	*(*int32)(unsafe.Add(a, uint32(ae)+72)) = d0
	oq = *(*int32)(unsafe.Add(a, uint32(a3)+112))
	*(*int32)(unsafe.Add(a, uint32(ae)+56)) = oq
	or = *(*int32)(unsafe.Add(a, uint32(a3)+336))
	os = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	d1 = 0
	af = Fn9728(m, ds+24, or, 2, base.B2i32(os&-256 != 2147483392), d1, d1)
	a = m.M
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, _consts[22]))
	d2 = *(*int32)(unsafe.Add(a, uint32(bt)+372))
	*(*int32)(unsafe.Add(a, uint32(af)+40)) = d2
	ou = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	if ou&64 != 0 {
		goto ax
	}
	d3 = 262
ay:
	*(*int32)(unsafe.Add(a, uint32(af)+48)) = d3
	ov = *(*int32)(unsafe.Add(a, uint32(bt)+340))
	*(*int32)(unsafe.Add(a, uint32(af)+32)) = ov
	*(*int32)(unsafe.Add(a, uint32(af)+64)) = d
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ow&64 != 0 {
		goto az
	}
	ox = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ox + 1
	d4 = 262
aA:
	*(*int32)(unsafe.Add(a, uint32(af)+72)) = d4
	oy = *(*int32)(unsafe.Add(a, uint32(bt)+112))
	*(*int32)(unsafe.Add(a, uint32(af)+56)) = oy
	oz = m.G0
	c = oz - 432
	m.G0 = c
	oA = *(*int32)(unsafe.Add(a, _consts[109]))
	base.MemoryFill(m, c+100, int32(0), int32(332))
	oB = *(*int32)(unsafe.Add(a, _consts[2]))
	oC = m.T0[oB].(func(*base.Module, int32, int32, int32) int32)(m, 8648592, 18, 1)
	a = m.M
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = oC
	oE = Fn9623(m, c+100, oA, 8192)
	a = m.M
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[134])) = oE
	oG = 25528144
	base.MemoryCopy(m, oG, int32(23223184), int32(104))
	*(*int32)(unsafe.Add(a, _consts[135])) = 152
	*(*int32)(unsafe.Add(a, _consts[136])) = 153
	*(*int32)(unsafe.Add(a, _consts[137])) = 16
	base.MemoryFill(m, c+100, int32(0), int32(332))
	oH = *(*int32)(unsafe.Add(a, _consts[2]))
	oI = m.T0[oH].(func(*base.Module, int32, int32, int32) int32)(m, 8660370, 13, 1)
	a = m.M
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = 9366096
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = oI
	ag = Fn9623(m, c+100, 0, 73760)
	a = m.M
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 0
	u = Fn9441(m, 24)
	a = m.M
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(u))) = 644245094401
	d5 = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+23)) = uint8(d5)
	oM = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32(u)+19)) = oM
	oN = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = oN
	eL = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = eL
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eL
	oO = Fn9635(m, ag, u, c+80, 129, d5, c+16)
	a = m.M
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if oQ&64 != 0 {
		goto M
	}
	oR = *(*int32)(unsafe.Add(a, uint32(u)))
	d6 = oR - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = d6
	if d6 != 0 {
		goto M
	}
	Fn28045(m, u)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	v = Fn9441(m, 32)
	a = m.M
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(v))) = 644245094401
	d7 = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+27)) = uint8(d7)
	oT = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, uint32(v)+23)) = oT
	ql = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = ql
	eM = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = eM
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eM
	oU = Fn9635(m, ag, v, c+56, 129, d7, c+8)
	a = m.M
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if oW&64 != 0 {
		goto N
	}
	oX = *(*int32)(unsafe.Add(a, uint32(v)))
	d8 = oX - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = d8
	if d8 != 0 {
		goto N
	}
	Fn28045(m, v)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	x = Fn9441(m, 32)
	a = m.M
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	d9 = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+24)) = uint8(d9)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = 7311146993653867886
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(x))) = 644245094401
	eN = 51539607552
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eN
	*(*int64)(unsafe.Add(a, uint32(c))) = eN
	oZ = Fn9635(m, ag, x, c+32, 129, d9, c)
	a = m.M
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if o1&64 != 0 {
		goto O
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(x)))
	ea = o2 - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = ea
	if ea != 0 {
		goto O
	}
	Fn28045(m, x)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, _consts[142])) = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+252)) = 154
	*(*int32)(unsafe.Add(a, uint32(ag)+240)) = 25528144
	m.G0 = c + 432
	eb = 0
	*(*int32)(unsafe.Add(a, _consts[143])) = eb
	m.G0 = b + 1024
	return eb
a:
	return 0
P:
	bN = 6
	goto Q
R:
	bS = 6
	goto S
T:
	b1 = 6
	goto U
V:
	ca = 6
	goto W
X:
	cI = 6
	goto Y
Z:
	cS = 6
	goto aa
ab:
	dj = 6
	goto ac
ad:
	dy = 6
	goto ae
af:
	dC = 6
	goto ag
ah:
	dD = 6
	goto ai
aj:
	dJ = 6
	goto ak
al:
	dN = 6
	goto am
an:
	dO = 6
	goto ao
ap:
	dS = 6
	goto aq
ar:
	dW = 6
	goto as
at:
	dZ = 6
	goto au
av:
	d0 = 6
	goto aw
ax:
	d3 = 6
	goto ay
az:
	d4 = 6
	goto aA
}
func Fn2919(m *base.Module, l0 int32) int32 {
	a := m.M
	var fV, q, j8, dz, z, j9, ka, b4, kb, kc, dA, kd, ke, kf, kg, kh int64
	var ki, kj, kk int64
	var kl, au, fW, fX, b, aa, b5, h, aj, j, U, aP, r, dB, fY, fZ int32
	var aQ, av, dC, dD, km, f0, dE, dF, f1, f2, l, n, o, s, t, u int32
	var y, f3, f4, ak, dG, dH, i, dI, dJ, ab, V, f5, kn, dK, f6, dL int32
	var dM, dN, dO, dP, f7, aR, dQ, f8, b6, f9, dR, ga, aw, dS, gb, gc int32
	var gd, ge, b7, dT, dU, dV, dW, aS, dX, dY, gf, ko, kp, aT, kq, ax int32
	var dZ, ac, d0, d1, gg, b8, gh, kr, gi, b9, ks, kt, gj, gk, d2, aU int32
	var gl, gm, d3, f, J, ca, aV, ku, kv, kw, kx, d4, cb, ky, kz, kA int32
	var d5, cc, kB, kC, kD, cd, kE, gn, kF, ce, kG, d6, kH, d7, kI, cf int32
	var kJ, d8, kK, cg, gp, kL, ch, aW, gq, kM, gr, c, K, aX, kN, gs int32
	var kO, gt, kP, kQ, kR, ay, kS, az, kT, d9, ci, gu, kU, gv, ea, kV int32
	var gw, L, R, eb, kW, aY, kX, cj, kY, ck, kZ, gx, k0, aZ, k1, cl int32
	var k2, cm, gy, k3, cn, al, co, aA, cp, cq, gz, k4, gA, k5, cr, a0 int32
	var gB, k6, cs, gC, ad, gD, gE, a1, ct, cu, cv, cw, cx, cy, gF, k7 int32
	var gG, k8, k9, la, ec, cz, cA, gH, lb, am, cB, ae, gI, gJ, gK, gL int32
	var ed, gM, gN, cC, ee, e, gO, af, gP, gQ, cD, lc, ld, le, S, an int32
	var cE, aB, cF, cG, gR, a2, gS, gT, a3, gU, gV, ef, a4, gW, gX, eg int32
	var lf, gY, gZ, cH, lg, eh, ei, lh, g0, ej, a5, g1, g2, ek, g3, a6 int32
	var g4, g5, el, g6, g7, cI, li, em, g8, lj, g9, lk, en, ll, cJ, aC int32
	var cK, cL, cM, cN, ha, a7, hb, lm, ln, lo, eo, cO, hc, ep, a8, hd int32
	var he, eq, hf, a9, hg, hh, er, hi, ba, hj, hk, es, hl, hm, cP, lp int32
	var et, eu, lq, hn, ho, hp, lr, hq, ls, ev, lt, cQ, aD, bb, hr, hs int32
	var ew, bc, ht, hu, ex, bd, hv, hw, ey, be, hx, hy, ez, hz, lu, cR int32
	var bf, hA, hB, eA, bg, hC, hD, eB, bh, hE, hF, eC, bi, hG, hH, eD int32
	var hI, hJ, hK, hL, cS, lv, eE, cT, lw, hM, eF, eG, lx, hN, ly, hO int32
	var lz, eH, lA, hP, cU, lB, lC, lD, hQ, cV, ao, hR, hS, lE, cW, lF int32
	var bj, d, O, P, eI, cX, lG, hT, hU, hV, cY, lH, lI, bk, lJ, eJ int32
	var lK, cZ, lL, T, ap, c0, c1, lM, c2, hW, lN, aE, c3, c4, hX, bl int32
	var hY, hZ, bm, h0, h1, eK, bn, h2, h3, eL, lO, h4, h5, c5, lP, eM int32
	var eN, lQ, h6, eO, bo, h7, h8, eP, h9, bp, ia, ib, eQ, ic, id, c6 int32
	var lR, eR, ie, lS, ig, lT, eS, lU, c7, bq, ih, lV, c8, ii, c9, aF int32
	var da, db, dc, dd, ij, br, ik, lW, lX, lY, eT, de, il, eU, bs, im int32
	var in, eV, io, bt, ip, iq, eW, ir, bu, is, it, eX, iu, iv, df, lZ int32
	var eY, eZ, l1, iw, ix, iy, l2, iz, l3, e0, l4, dg, aG, bv, iA, iB int32
	var e1, bw, iC, iD, e2, bx, iE, iF, e3, by, iG, iH, e4, iI, l5, dh int32
	var bz, iJ, iK, e5, bA, iL, iM, e6, bB, iN, iO, e7, bC, iP, iQ, e8 int32
	var iR, iS, iT, iU, di, l6, e9, dj, l7, iV, fa, fb, l8, iW, l9, iX int32
	var ma, fc, mb, dk, W, mc, iY, dl, md, me, mf, iZ, fd, mg, i0, mh int32
	var i1, mi, i2, i3, dm, mj, mk, ml, i4, dn, aq, i5, i6, mm, do, mn int32
	var bD, N, fe, ag, X, ah, i7, i8, i9, Q, aH, ff, mo, ja, jb, jc int32
	var jd, je, fg, aI, fh, bE, jf, fi, jg, jh, dp, dq, ji, jj, mp, jk int32
	var jl, mq, mr, ms, bF, bG, mt, jm, mu, mv, fj, fk, fl, fm, fn, fo int32
	var fp, fq, fr, fs, ft, fu, p, A, w, B, C, D, E, F, G, v int32
	var H, I, mw, mx, my, mz, mA, jn, mB, jo, mC, mD, aJ, ai, Y, Z int32
	var ar, fv, bH, bI, as, aK, aL, aM, jp, mE, bJ, dr, ds, mF, jq, bK int32
	var bL, bM, bN, bO, bP, fw, bQ, fx, fy, fz, mG, g, bR, x, k, dt int32
	var jr, bS, fA, fB, fC, du, aN, js, jt, ju, jv, mH, jw, mI, jx, jy int32
	var jz, jA, mJ, mK, mL, mM, jB, mN, mO, mP, jC, mQ, mR, mS, mT, mU int32
	var mV, mW, mX, mY, jD, mZ, m0, m1, m2, m3, m4, m5, jE, jF, jG, jH int32
	var m6, m7, m8, m9, jI, na, nb, jJ, nc, nd, ne, nf, ng, nh, ni, nj int32
	var jK, nk, nl, nm, nn, no, np, nq, jL, jM, nr, fD, fE, jN, fF, jO int32
	var jP, ns, fG, nt, nu, nv, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ int32
	var jQ, jR, nw, bT, bU, bV, aO, dv, at, jS, fR, jT, jU, nx, ny, jV int32
	var dw, nz, jW, jX, jY, jZ, j0, j1, bW, bX, bY, bZ, b0, b1, b2, dx int32
	var b3, j2, dy, j3, fS, j4, nA, j5, nB, j6, fT, fU, nC, nD, nE, j7 int32
	var nF, nG float64
	fV = 0
	kl = m.G0
	au = kl - 3440
	m.G0 = au
	*(*int64)(unsafe.Add(a, uint32(au)+3432)) = fV
	*(*int64)(unsafe.Add(a, uint32(au)+3424)) = fV
	fW = au + 16
	fX = au + 3216
	b = l0
	aa = -2
	b5 = fW
	h = au
	aj = fX
	j = 0
	U = fX
	aP = 200
	r = l0 + 40
	dB = fW
bR:
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(j)
	if uint32(U+aP-1) <= uint32(aj) {
		goto bS
	}
	l = b5
	n = aj
	o = U
	s = aP
	t = dB
bT:
	u = 0
	if j == 16 {
		jW = aa
		jX = l
		jY = h
		jZ = n
		j0 = u
		j1 = o
		goto aA
	}
	q = int64(1) << (uint(base.I64_extend_i32_u(j)) % 64)
	if q&771450936318 != 0 {
		bK = b
		bL = aa
		bM = l
		bN = h
		bO = n
		bP = j
		fw = u
		bQ = o
		dA = q
		fx = s
		fy = r
		fz = t
		goto O
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[144]))))
	if aa != -2 {
		aJ = b
		ai = aa
		Y = l
		Z = h
		ar = n
		fv = y
		bH = j
		bI = u
		as = o
		b4 = q
		aK = s
		aL = r
		aM = t
		goto P
	}
	f3 = 0
	f4 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f4
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	dG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dG <= f4 {
		goto bU
	}
	if dG != 2 {
		gL = ak
		goto aB
	}
	ed = ak
aC:
	gM = ed
	gN = 1
bV:
	cC = gM
	ee = gN
aD:
	if ee == 0 {
		goto bW
	}
	d = cC
k:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(O) <= 223 {
		goto bX
	}
	if uint32(O) <= 239 {
		goto bY
	}
	if O == 240 {
		goto bZ
	}
	if uint32(O) < 244 {
		goto b0
	}
	if O != 244 {
		goto aE
	}
	cX = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cX
	*(*int32)(unsafe.Add(a, uint32(b))) = cX
	lG = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -112 <= lG {
		W = cX
		goto l
	}
	c2 = cX
aF:
	hW = d + 2
	*(*int32)(unsafe.Add(a, uint32(b))) = hW
	lN = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if -64 <= lN {
		dk = c2
		goto Q
	}
	c7 = c2
	bq = hW
R:
	ih = bq + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ih
	lV = int32(*(*int8)(unsafe.Add(a, uint32(bq)+1)))
	if -64 <= lV {
		dk = c7
		goto Q
	}
	c8 = ih
S:
	ii = c8 + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ii
	d = ii
	goto k
aG:
	if dx != -2 {
		goto b1
	}
b2:
	j6 = j3 - fS
	if b3 != j6 {
		goto b3
	}
b4:
	if dy+3216 != b3 {
		goto b5
	}
b6:
	m.G0 = dy + 3440
	return j4
D:
	dx = bW
	b3 = b2
	j2 = bX
	dy = bY
	j3 = bZ
	fS = b0
	j4 = b1
	goto aG
aA:
	bW = jW
	bX = jX
	bY = jY
	bZ = jZ
	b0 = 0
	b1 = j0
	b2 = j1
	goto D
G:
	jS = 1
	if aO == at {
		goto b7
	}
	fR = bU
	jT = aO
	jU = dv
b8:
	nx = int32(*(*int8)(unsafe.Add(a, uint32(jU)+uint32(_consts[145]))))
	Fn2922(m, nx, fR)
	a = m.M
	ny = m.ExcPending
	if ny != 0 {
		goto d
	}
	jV = fR - 16
	dw = jT - 1
	nz = int32(*(*int8)(unsafe.Add(a, uint32(dw))))
	if dw != at {
		fR = jV
		jT = dw
		jU = nz
		goto b8
	}
	jW = bT
	jX = jV
	jY = bV
	jZ = dw
	j0 = jS
	j1 = at
	goto aA
h:
	jR = dt - aN
	nw = int32(*(*int8)(unsafe.Add(a, uint32(jR))))
	bT = bR
	bU = x - aN<<4
	bV = k
	aO = jR
	dv = nw
	at = bS
	goto G
aH:
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = jQ
	goto h
b9:
	jQ = 1
	goto aH
aI:
	goto b9
T:
	b = fH
	aa = fI
	b5 = fJ
	h = fK
	aj = fL + 1
	j = fM
	U = fN
	aP = fO
	r = fP
	dB = fQ
	goto bR
f:
	fE = x - aN<<4
	kj = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(fE)+24)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(fE)+16)) = kk
	jN = fE + 16
	fF = dt - aN
	jO = int32(*(*int8)(unsafe.Add(a, uint32(fF))))
	jP = int32(*(*int8)(unsafe.Add(a, uint32(du)+uint32(_consts[146]))))
	ns = int32(*(*int8)(unsafe.Add(a, uint32(jP)+uint32(_consts[147]))))
	fG = jO + ns
	if 26 < uint32(fG) {
		goto aJ
	}
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(fG)+uint32(_consts[148]))))
	if nt != jO&255 {
		goto aJ
	}
	nu = int32(*(*int8)(unsafe.Add(a, uint32(fG)+uint32(_consts[149]))))
	fH = g
	fI = bR
	fJ = jN
	fK = k
	fL = fF
	fM = nu
	fN = bS
	fO = fA
	fP = fB
	fQ = fC
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = fD
	goto f
aK:
	*(*int32)(unsafe.Add(a, uint32(k))) = 23161624
	fD = 7
	goto U
ca:
	dx = aa
	b3 = av
	j2 = f2
	dy = h
	j3 = f1
	fS = 0
	j4 = 1
	goto aG
aL:
	jL = 2
	jM = 0
	nr = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if nr != 0 {
		bW = aa
		bX = b5
		bY = h
		bZ = aj
		b0 = jM
		b1 = jL
		b2 = U
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 4
	bW = aa
	bX = b5
	bY = h
	bZ = aj
	b0 = jM
	b1 = jL
	b2 = U
	goto D
bS:
	if 9999 < aP {
		goto aL
	}
	fY = 10000
	fZ = aP << 1
	if fY <= fZ {
		goto cb
	}
	aQ = fZ
cc:
	av = Fn28044(m, aQ*17+15)
	a = m.M
	if av == 0 {
		goto aL
	}
	dC = aj - U
	dD = dC + 1
	if dD != 0 {
		goto cd
	}
ce:
	km = base.I32_div_s(aQ+15, int32(16))
	f0 = 4
	dE = av + km<<(uint(f0)%32)
	dF = dD << (uint(f0) % 32)
	if dF != 0 {
		goto cf
	}
cg:
	if h+3216 != U {
		goto ch
	}
ci:
	f1 = av + dC
	f2 = dF + dE - 16
	if aQ-1 <= dC {
		goto ca
	}
	l = f2
	n = f1
	o = av
	s = aQ
	t = dE
	goto bT
cb:
	aQ = fY
	goto cc
cd:
	base.MemoryCopy(m, av, U, dD)
	goto ce
cf:
	base.MemoryCopy(m, dE, dB, dF)
	goto cg
ch:
	Fn28045(m, U)
	a = m.M
	goto ci
cj:
	nq = *(*int32)(unsafe.Add(a, uint32(bK)+68))
	if nq != 0 {
		bT = bL
		bU = bM
		bV = bN
		aO = bO
		dv = bP
		at = bQ
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(bK)+68)) = 4
	bT = bL
	bU = bM
	bV = bN
	aO = bO
	dv = bP
	at = bQ
	goto G
aM:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(du)+uint32(_consts[150]))))
	js = (1-aN)<<4 + x
	kd = *(*int64)(unsafe.Add(a, uint32(js)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(js)))
	*(*int64)(unsafe.Add(a, uint32(k))) = ke
	jt = 2
	switch du - jt {
	case 0:
		goto ck
	case 1:
		goto cl
	case 2:
		goto cm
	default:
		goto f
	case 4, 12:
		jQ = jt
		goto aH
	case 5:
		goto cn
	case 7:
		goto co
	case 8:
		goto cp
	case 9:
		goto cq
	case 10:
		goto cr
	case 13:
		goto cs
	case 15:
		goto ct
	case 16:
		goto cu
	}
O:
	if dA&328041767937 != 0 {
		goto cj
	}
	mG = int32(*(*int8)(unsafe.Add(a, uint32(bP)+uint32(_consts[151]))))
	g = bK
	bR = bL
	x = bM
	k = bN
	dt = bO
	jr = fw
	bS = bQ
	fA = fx
	fB = fy
	fC = fz
	du = mG
	goto aM
P:
	if ai <= 0 {
		goto cv
	}
	if ai == 256 {
		goto cw
	}
	if 266 < uint32(ai) {
		bJ = ai
		dr = 2
		goto aN
	}
	mE = int32(*(*int8)(unsafe.Add(a, uint32(ai)+uint32(_consts[152]))))
	bJ = ai
	dr = mE
aN:
	ds = fv + dr
	if 26 < uint32(ds) {
		bK = aJ
		bL = bJ
		bM = Y
		bN = Z
		bO = ar
		bP = bH
		fw = bI
		bQ = as
		dA = b4
		fx = aK
		fy = aL
		fz = aM
		goto O
	}
	mF = int32(*(*int8)(unsafe.Add(a, uint32(ds)+uint32(_consts[148]))))
	if dr != mF {
		bK = aJ
		bL = bJ
		bM = Y
		bN = Z
		bO = ar
		bP = bH
		fw = bI
		bQ = as
		dA = b4
		fx = aK
		fy = aL
		fz = aM
		goto O
	}
	jq = int32(*(*int8)(unsafe.Add(a, uint32(ds)+uint32(_consts[149]))))
	if ds != 20 {
		goto cx
	}
	g = aJ
	bR = bJ
	x = Y
	k = Z
	dt = ar
	jr = bI
	bS = as
	fA = aK
	fB = aL
	fC = aM
	du = 0 - jq
	goto aM
e:
	mw = *(*int32)(unsafe.Add(a, uint32(p)+92))
	if mw != 2076 {
		goto H
	}
	mx = *(*int32)(unsafe.Add(a, uint32(p)+96))
	if mx != 2077 {
		goto H
	}
	my = *(*int32)(unsafe.Add(a, uint32(p)+108))
	if my != 2078 {
		goto H
	}
	mz = *(*int32)(unsafe.Add(a, uint32(p)+112))
	if mz != 2079 {
		goto H
	}
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(p)+49)))
	if mA == 0 {
		goto aO
	}
	jn = *(*int32)(unsafe.Add(a, uint32(v)))
	mB = *(*int32)(unsafe.Add(a, uint32(jn)))
	jo = mB - 1
	*(*int32)(unsafe.Add(a, uint32(jn))) = jo
	if jo != 0 {
		goto aO
	}
	mC = *(*int32)(unsafe.Add(a, uint32(v)))
	Fn9443(m, mC)
	a = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto d
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(w)+3432)) = 0
	aJ = p
	ai = I
	Y = A
	Z = w
	ar = B
	fv = C
	bH = D
	bI = E
	as = F
	b4 = z
	aK = G
	aL = v
	aM = H
	goto P
V:
	p = fj
	A = fk
	w = fl
	B = fm
	C = fn
	D = fo
	E = fp
	F = fq
	z = dz
	G = fr
	v = fs
	H = ft
	I = fu
	goto e
g:
	fj = b
	fk = l
	fl = h
	fm = n
	fn = y
	fo = j
	fp = u
	fq = o
	dz = q
	fr = s
	fs = r
	ft = t
	fu = 266
	goto V
E:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	mo = base.B2i32(ff == 45)
	if ff == 45 {
		goto cy
	}
	ja = 0
cz:
	jb = ja - Q + aH
	if uint32(jb) < 10 {
		goto aP
	}
	if jb != 10 {
		goto aQ
	}
	jc = Q + mo
	jd = 9163781
	je = int32(*(*uint8)(unsafe.Add(a, uint32(jc))))
	if je == 0 {
		goto cA
	}
	fg = jc + 1
	aI = jd
	fh = 9
	bE = je
cB:
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if bE != jf {
		dp = aI
		dq = bE
		goto W
	}
	if jf == 0 {
		dp = aI
		dq = bE
		goto W
	}
	if fh == 0 {
		dp = aI
		dq = bE
		goto W
	}
	fi = 1
	jg = aI + fi
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(fg))))
	if jh != 0 {
		fg = fg + fi
		aI = jg
		fh = fh - fi
		bE = jh
		goto cB
	}
	dp = jg
	dq = 0
W:
	ji = dp
	jj = dq
cC:
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(ji))))
	jk = jj - mp
	if jk < 0 {
		goto aP
	}
	jl = 0
	if base.B2i32(jk == jl)&base.B2i32(ff == 45) == jl {
		goto aQ
	}
aP:
	mq = Fn28007(m, Q, 0, 10)
	a = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mq
	p = b
	A = l
	w = h
	B = n
	C = y
	D = j
	E = u
	F = o
	z = q
	G = s
	v = r
	H = t
	I = 261
	goto e
p:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 4
	goto g
aR:
	if i9 == 0 {
		Q = i7
		aH = i8
		goto E
	}
	goto p
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	i7 = ag
	i8 = X
	i9 = ah
	goto aR
n:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 5
	goto g
X:
	*(*int32)(unsafe.Add(a, uint32(b))) = fe
	goto n
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 1
	goto p
aB:
	gM = gL
	gN = 0
	goto bV
aS:
	c = gr
q:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(K) <= 193 {
		goto cD
	}
	if uint32(K) <= 237 {
		goto cE
	}
	if 240 < uint32(K) {
		goto cF
	}
	if K == 240 {
		goto cG
	}
cH:
	aX = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	kN = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if -64 <= kN {
		ae = aX
		goto o
	}
	cr = aX
	a0 = aX
Y:
	gB = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = gB
	k6 = int32(*(*int8)(unsafe.Add(a, uint32(a0)+1)))
	if -64 <= k6 {
		cB = cr
		goto Z
	}
	cs = gB
aa:
	gC = cs + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = gC
	c = gC
	goto q
I:
	gq = aW + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = gq
	kM = int32(*(*int8)(unsafe.Add(a, uint32(aW)+1)))
	if -64 <= kM {
		fe = ch
		goto X
	}
	N = gq
	goto i
bU:
	if dG == 1 {
		gr = ak
		goto aS
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if uint32(dH) <= 93 {
		goto cI
	}
	f = ak
	J = dH
cJ:
	if uint32(J) <= 125 {
		goto cK
	}
	if uint32(J) <= 236 {
		goto cL
	}
	if uint32(J) <= 240 {
		goto cM
	}
	if uint32(J) < 244 {
		goto cN
	}
	if J == 244 {
		goto cO
	}
cP:
	fe = f + 1
	goto X
cI:
	i = ak
	dI = f3
	dJ = f3
	ab = dH
cQ:
	V = ab & 255
	if uint32(V) <= 34 {
		goto cR
	}
	dK = ab & 255
	if uint32(dK) <= 48 {
		goto cS
	}
	if uint32(dK) <= 90 {
		goto cT
	}
	switch ab&255 - 91 {
	case 0:
		goto cU
	default:
		N = i
		goto i
	case 2:
		goto cV
	}
cW:
	f = aU
	J = d3
	goto cJ
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if uint32(d3) < 94 {
		i = aU
		dI = gl
		dJ = gm
		ab = d3
		goto cQ
	}
	goto cW
aU:
	d2 = gj + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d2
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j8 + 1
	aU = d2
	gl = dI
	gm = gk
	goto aT
J:
	nF = Fn11789(m, i, 0)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 5
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = nF
	p = b
	A = l
	w = h
	B = n
	C = y
	D = j
	E = u
	F = o
	z = q
	G = s
	v = r
	H = t
	I = 262
	goto e
ab:
	gg = ac + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = gg
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	if uint32(b8) <= 44 {
		goto cX
	}
	if b8 == 45 {
		goto aV
	}
	if 10 <= uint32((b8-48)&255) {
		goto ac
	}
	gi = gg
cY:
	b9 = gi + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(b))) = b9
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if uint32((ks-48)&255) < 10 {
		b9 = b9 + 1
		goto cZ
	}
	goto J
aW:
	*(*int32)(unsafe.Add(a, uint32(b))) = aT + 1
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+1)))
	if 9 < uint32((kq-48)&255) {
		ag = i
		X = aT
		ah = 0
		goto m
	}
	ax = aT + 2
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if 68 < uint32(dZ) {
		goto c1
	}
	if uint32((dZ-48)&255) < 10 {
		ax = ax + 1
		goto c0
	}
	goto J
aX:
	dT = gb
	dV = gc
	aS = gd
	dY = ge
	b7 = dT
	dU = dV
	dW = aS
	dX = dY
aY:
	if dW == 0 {
		goto c2
	}
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(dX&255)+uint32(_consts[153]))))
	if kp&64 == 0 {
		aU = b7
		gl = b7
		gm = dX
		goto aT
	}
	dV = b7
	aS = 0
	dU = dV
	dW = aS
	goto aY
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 3
	goto g
cV:
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
	p = b
	A = l
	w = h
	B = n
	C = y
	D = j
	E = u
	F = o
	z = q
	G = s
	v = r
	H = t
	I = 93
	goto e
cU:
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
	p = b
	A = l
	w = h
	B = n
	C = y
	D = j
	E = u
	F = o
	z = q
	G = s
	v = r
	H = t
	I = 91
	goto e
c4:
	if dQ&223 != 69 {
		Q = i
		aH = b6
		goto E
	}
	ac = b6
	d0 = 1
	d1 = 0
	goto ab
aZ:
	ga = 1
	aw = dR + ga
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(dR)+1)))
	if uint32(dS) <= 68 {
		goto c5
	}
	if dS&223 != 69 {
		Q = i
		aH = aw
		goto E
	}
	ac = aw
	d0 = ga
	d1 = 0
	goto ab
a0:
	aR = f7 + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	f8 = aR + 1
	if 245 < uint32((dQ-58)&255) {
		aR = f8
		goto c6
	}
	b6 = f8 - 1
	f9 = dQ & 255
	if 68 < uint32(f9) {
		goto c4
	}
	if f9 != 46 {
		Q = i
		aH = b6
		goto E
	}
	aT = b6
	goto aW
c7:
	dO = i + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = dO
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if uint32(dP) < 48 {
		goto p
	}
	if dP == 48 {
		dR = dO
		goto aZ
	}
	if 57 < uint32(dP) {
		goto p
	}
	f7 = dO
	goto a0
c8:
	if V != 34 {
		N = i
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 4294967296
	dN = i + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dN
	*(*int32)(unsafe.Add(a, uint32(b))) = dN
	gr = dN
	goto aS
c9:
	dL = i + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = dL
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if dM == 10 {
		gj = dL
		gk = dM
		goto aU
	}
	gb = dL
	gc = dI
	gd = 1
	ge = dM
	goto aX
cR:
	if uint32(V) <= 12 {
		goto da
	}
	if 31 < uint32(V) {
		goto db
	}
	if V == 13 {
		goto c9
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 3
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
	goto g
a2:
	gb = i
	gc = i
	gd = 0
	ge = dJ
	goto aX
db:
	if V != 32 {
		goto c8
	}
	goto a2
da:
	if uint32(V) <= 8 {
		goto dc
	}
	if V == 9 {
		goto a2
	}
	if 11 <= uint32(V) {
		goto a1
	}
	gj = i
	gk = dJ
	goto aU
dc:
	if ab&255 != 0 {
		goto a1
	}
	f5 = i + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = f5
	kn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(f5) <= uint32(kn) {
		goto c3
	}
	p = b
	A = l
	w = h
	B = n
	C = y
	D = j
	E = u
	F = o
	z = q
	G = s
	v = r
	H = t
	I = 265
	goto e
cS:
	if uint32(dK) <= 44 {
		goto dd
	}
	switch ab&255 - 45 {
	case 0:
		goto c7
	default:
		N = i
		goto i
	case 3:
		dR = i
		goto aZ
	}
dd:
	if ab&255 != 44 {
		N = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
	p = b
	A = l
	w = h
	B = n
	C = y
	D = j
	E = u
	F = o
	z = q
	G = s
	v = r
	H = t
	I = 44
	goto e
cT:
	f6 = ab & 255
	if uint32(f6) < 58 {
		f7 = i
		goto a0
	}
	if f6 != 58 {
		N = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
	p = b
	A = l
	w = h
	B = n
	C = y
	D = j
	E = u
	F = o
	z = q
	G = s
	v = r
	H = t
	I = 58
	goto e
c5:
	if dS == 46 {
		aT = aw
		goto aW
	}
	Q = i
	aH = aw
	goto E
de:
	dT = gf
	aS = 1
	dY = ko
	b7 = dT
	dW = aS
	dX = dY
	goto aY
c2:
	gf = dU + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = gf
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+1)))
	goto de
c1:
	if dZ&223 != 69 {
		goto J
	}
	ac = ax
	d0 = 0
	d1 = 3
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	if d0 != 0 {
		i7 = i
		i8 = ac
		i9 = d1
		goto aR
	}
	goto J
aV:
	gh = ac + 2
	*(*int32)(unsafe.Add(a, uint32(b))) = gh
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+2)))
	if 246 <= uint32((kr-58)&255) {
		gi = gh
		goto cY
	}
	goto ac
cX:
	if b8 != 43 {
		goto ac
	}
	goto aV
d:
	return 0
df:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 4
	p = b
	A = l
	w = h
	B = n
	C = y
	D = j
	E = u
	F = o
	z = q
	G = s
	v = r
	H = t
	I = 258
	goto e
ad:
	gp = f + 2
	*(*int32)(unsafe.Add(a, uint32(b))) = gp
	kL = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	if -64 <= kL {
		fe = cg
		goto X
	}
	ch = cg
	aW = gp
	goto I
dg:
	d8 = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d8
	*(*int32)(unsafe.Add(a, uint32(b))) = d8
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if 48 <= uint32((kK+112)&255) {
		goto n
	}
	cg = d8
	goto ad
a3:
	cf = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cf
	*(*int32)(unsafe.Add(a, uint32(b))) = cf
	kJ = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if -64 <= kJ {
		goto n
	}
	ch = cf
	aW = cf
	goto I
cO:
	d7 = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d7
	*(*int32)(unsafe.Add(a, uint32(b))) = d7
	kI = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if kI < -112 {
		cg = d7
		goto ad
	}
	goto n
cN:
	d6 = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d6
	*(*int32)(unsafe.Add(a, uint32(b))) = d6
	kH = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if -64 <= kH {
		goto n
	}
	cg = d6
	goto ad
dh:
	ce = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(b))) = ce
	kG = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if -96 <= kG {
		goto n
	}
	ch = ce
	aW = ce
	goto I
di:
	gn = f + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = gn
	kF = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if kF < -64 {
		N = gn
		goto i
	}
	goto n
dj:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 1
	p = b
	A = l
	w = h
	B = n
	C = y
	D = j
	E = u
	F = o
	z = q
	G = s
	v = r
	H = t
	I = 125
	goto e
dk:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 1
	p = b
	A = l
	w = h
	B = n
	C = y
	D = j
	E = u
	F = o
	z = q
	G = s
	v = r
	H = t
	I = 123
	goto e
cK:
	if uint32(J) <= 115 {
		goto dl
	}
	if uint32(J) <= 122 {
		goto dm
	}
	switch J - 123 {
	case 0:
		goto dk
	default:
		N = f
		goto i
	case 2:
		goto dj
	}
dl:
	if uint32(J) <= 102 {
		goto dn
	}
	if J != 110 {
		N = f
		goto i
	}
	d4 = 1
	cb = f + d4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cb
	*(*int32)(unsafe.Add(a, uint32(b))) = cb
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if ky != 117 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 2
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if kz != 108 {
		ag = f
		X = cb
		ah = d4
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 3
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if kA == 108 {
		goto df
	}
	ag = f
	X = cb
	ah = d4
	goto m
dn:
	if J != 102 {
		N = f
		goto i
	}
	ca = 1
	aV = f + ca
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if ku != 97 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 2
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if kv != 108 {
		ag = f
		X = aV
		ah = ca
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 3
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if kw != 115 {
		ag = f
		X = aV
		ah = ca
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 4
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if kx != 101 {
		ag = f
		X = aV
		ah = ca
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 5
	p = b
	A = l
	w = h
	B = n
	C = y
	D = j
	E = u
	F = o
	z = q
	G = s
	v = r
	H = t
	I = 260
	goto e
dm:
	if J != 116 {
		N = f
		goto i
	}
	d5 = 1
	cc = f + d5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(b))) = cc
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if kB != 114 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 2
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if kC != 117 {
		ag = f
		X = cc
		ah = d5
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 3
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if kD != 101 {
		ag = f
		X = cc
		ah = d5
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 4
	p = b
	A = l
	w = h
	B = n
	C = y
	D = j
	E = u
	F = o
	z = q
	G = s
	v = r
	H = t
	I = 259
	goto e
cL:
	if uint32(J) <= 193 {
		goto do
	}
	if uint32(J) < 224 {
		goto di
	}
	if J != 224 {
		goto a3
	}
	cd = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cd
	*(*int32)(unsafe.Add(a, uint32(b))) = cd
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if kE&224 != 160 {
		goto n
	}
	ch = cd
	aW = cd
	goto I
do:
	if base.I32_extend8_s(J) < 0 {
		goto cP
	}
	N = f
	goto i
cM:
	switch J - 237 {
	case 0:
		goto dh
	default:
		goto a3
	case 3:
		goto dg
	}
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 5
	goto g
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 5
	goto g
o:
	gI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if gI&3145728 != 0 {
		goto dr
	}
	goto dq
Z:
	*(*int32)(unsafe.Add(a, uint32(b))) = cB
	ae = cB
	goto o
r:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 4
	goto g
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	goto r
c:
	am = c + 1
	goto s
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 10
	goto g
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 6
	goto a4
ae:
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 11
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if uint32(cA) <= 64 {
		goto ds
	}
	if uint32(cA) < 71 {
		goto a5
	}
	if uint32((cA-103)&255) < 250 {
		goto j
	}
a5:
	gH = c + 12
	*(*int32)(unsafe.Add(a, uint32(b))) = gH
	lb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lb + 8
	c = gH
	goto q
dt:
	if uint32(cz) < 71 {
		goto ae
	}
	if uint32((cz-103)&255) < 250 {
		goto j
	}
	goto ae
du:
	if uint32(cy) < 71 {
		goto j
	}
	if 6 <= uint32((cy-97)&255) {
		am = a1
		goto s
	}
	goto j
af:
	gG = c + 6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gG
	*(*int32)(unsafe.Add(a, uint32(b))) = gG
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if k8 != 92 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 7
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if k9 != 117 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 8
	la = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if la&223 != 68 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 9
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if uint32(ec) < 67 {
		goto j
	}
	if 71 <= uint32(ec) {
		goto dv
	}
dw:
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 10
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if 64 < uint32(cz) {
		goto dt
	}
	if uint32((cz-58)&255) < 246 {
		goto j
	}
	goto ae
dx:
	if uint32(cx) < 71 {
		goto af
	}
	if 6 <= uint32((cx-97)&255) {
		goto c
	}
	goto af
ag:
	gF = c + 6
	*(*int32)(unsafe.Add(a, uint32(b))) = gF
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k7 + 3
	c = gF
	goto q
dy:
	if uint32(cv) < 71 {
		goto ag
	}
	if 6 <= uint32((cv-97)&255) {
		goto c
	}
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 5
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if 64 < uint32(cy) {
		goto du
	}
	if 10 <= uint32((cy-48)&255) {
		am = a1
		goto s
	}
	goto j
dz:
	if uint32(ct) < 71 {
		goto ah
	}
	if 6 <= uint32((ct-97)&255) {
		am = a1
		goto s
	}
	goto ah
a6:
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 4
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if uint32(cw) <= 64 {
		goto dA
	}
	if uint32(cw) < 71 {
		goto a7
	}
	if 6 <= uint32((cw-97)&255) {
		goto c
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 5
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if 64 < uint32(cx) {
		goto dx
	}
	if 10 <= uint32((cx-48)&255) {
		goto c
	}
	goto af
dB:
	if uint32((ad-58)&255) < 7 {
		goto c
	}
	goto a6
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 4
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if uint32(cu) <= 64 {
		goto dC
	}
	if uint32(cu) < 71 {
		goto a8
	}
	if 6 <= uint32((cu-97)&255) {
		goto c
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 5
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if 64 < uint32(cv) {
		goto dy
	}
	if 10 <= uint32((cv-48)&255) {
		goto c
	}
	goto ag
a9:
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 3
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if uint32(ad) <= 66 {
		goto dD
	}
	if uint32(ad) <= 96 {
		goto dE
	}
	if uint32(ad) < 99 {
		goto a6
	}
	gE = c + 1
	if 103 <= uint32(ad) {
		am = gE
		goto s
	}
	a1 = gE
dF:
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 4
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if 64 < uint32(ct) {
		goto dz
	}
	if 10 <= uint32((ct-48)&255) {
		am = a1
		goto s
	}
	goto ah
dG:
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 3
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if uint32(al) <= 57 {
		goto dH
	}
	if 70 < uint32(al) {
		goto dI
	}
	if uint32(al) < 65 {
		goto c
	}
	goto t
K:
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 3
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if uint32(cn) <= 64 {
		goto dJ
	}
	if uint32(cn) < 71 {
		goto t
	}
	if 6 <= uint32((cn-97)&255) {
		goto c
	}
	goto t
dK:
	if R == 48 {
		goto dG
	}
	goto K
ai:
	gy = c + 2
	*(*int32)(unsafe.Add(a, uint32(b))) = gy
	k3 = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if -64 <= k3 {
		cB = cm
		goto Z
	}
	cr = cm
	a0 = gy
	goto Y
cG:
	cl = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cl
	*(*int32)(unsafe.Add(a, uint32(b))) = cl
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 48 <= uint32((k2+112)&255) {
		ae = cl
		goto o
	}
	cm = cl
	goto ai
dL:
	aZ = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if k1&224 != 160 {
		ae = aZ
		goto o
	}
	cr = aZ
	a0 = aZ
	goto Y
dM:
	if uint32(R) <= 99 {
		goto dN
	}
	if R == 100 {
		goto a9
	}
	if 103 <= uint32(R) {
		goto c
	}
	goto K
dO:
	if uint32(R) < 65 {
		goto c
	}
	if R != 68 {
		goto K
	}
	goto a9
w:
	gx = c + 2
	*(*int32)(unsafe.Add(a, uint32(b))) = gx
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k0 + 1
	c = gx
	goto q
dP:
	if L != 98 {
		goto r
	}
	goto w
dQ:
	ck = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ck
	*(*int32)(unsafe.Add(a, uint32(b))) = ck
	kZ = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if -112 <= kZ {
		ae = ck
		goto o
	}
	cm = ck
	goto ai
dR:
	cj = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cj
	*(*int32)(unsafe.Add(a, uint32(b))) = cj
	kY = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if -64 <= kY {
		ae = cj
		goto o
	}
	cm = cj
	goto ai
dS:
	aY = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	kX = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if -96 <= kX {
		ae = aY
		goto o
	}
	cr = aY
	a0 = aY
	goto Y
dT:
	eb = c + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = eb
	kW = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if kW < -64 {
		cs = eb
		goto aa
	}
	ae = eb
	goto o
dU:
	gw = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gw
	*(*int32)(unsafe.Add(a, uint32(b))) = gw
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(L) <= 101 {
		goto dV
	}
	if uint32(L) <= 113 {
		goto dW
	}
	if uint32(L) <= 115 {
		goto dX
	}
	if L == 116 {
		goto w
	}
	if 118 <= uint32(L) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 2
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if 68 < uint32(R) {
		goto dM
	}
	if 57 < uint32(R) {
		goto dO
	}
	if 48 <= uint32(R) {
		goto dK
	}
	goto c
dY:
	gt = c + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = gt
	kP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ay = kP + (kQ + kR ^ -1 + gt)
	if ay == 0 {
		goto dZ
	}
	az = Fn9502(m, ay&-8+24)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto d
	}
	if az == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = ay
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = d9
	*(*int64)(unsafe.Add(a, uint32(az))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = az
	ci = az + 16
	*(*uint8)(unsafe.Add(a, uint32(ci+ay))) = uint8(d9)
	gu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	kU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if kU == d9 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ci
	ea = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b))) = ea
	if gu == 0 {
		gL = ea
		goto aB
	}
	ed = ea
	goto aC
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 3
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	goto g
d2:
	gs = c + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = gs
	kO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(kO) < uint32(gs) {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 3
	goto g
ba:
	cB = c + 1
	goto Z
cD:
	if uint32(K) <= 34 {
		goto d4
	}
	if K == 92 {
		goto dU
	}
	if base.I32_extend8_s(K) < 0 {
		goto ba
	}
	cs = c
	goto aa
d4:
	if K == 0 {
		goto d2
	}
	if uint32(K) < 32 {
		goto d1
	}
	if K == 34 {
		goto dY
	}
	cs = c
	goto aa
cF:
	if uint32(K) < 244 {
		goto dR
	}
	if K == 244 {
		goto dQ
	}
	goto ba
cE:
	if uint32(K) < 224 {
		goto dT
	}
	switch K - 224 {
	case 0:
		goto dL
	default:
		goto cH
	case 13:
		goto dS
	}
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 4
	goto g
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 6
	kS = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kS
	p = b
	A = l
	w = h
	B = n
	C = y
	D = j
	E = u
	F = o
	z = q
	G = s
	v = r
	H = t
	I = 264
	goto e
d5:
	if ay != 0 {
		goto d6
	}
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	p = b
	A = l
	w = h
	B = n
	C = y
	D = j
	E = u
	F = o
	z = q
	G = s
	v = r
	H = t
	I = 263
	goto e
d0:
	if gu == 0 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ci
	gv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b))) = gv
	ed = gv
	goto aC
d6:
	kV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	base.MemoryCopy(m, ci, kV, ay)
	goto d7
dV:
	if uint32(L) <= 47 {
		goto d8
	}
	if 92 < uint32(L) {
		goto dP
	}
	if L != 92 {
		goto r
	}
	goto w
d8:
	switch L - 34 {
	case 0, 13:
		goto w
	default:
		goto r
	}
dW:
	if L&119 != 102 {
		goto r
	}
	goto w
dX:
	if L != 114 {
		goto r
	}
	goto w
dN:
	if 230 <= uint32((R-97)&255) {
		goto c
	}
	goto K
dJ:
	if 10 <= uint32((cn-48)&255) {
		goto c
	}
	goto t
aj:
	gA = c + 6
	*(*int32)(unsafe.Add(a, uint32(b))) = gA
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k5 + 4
	c = gA
	goto q
d9:
	if uint32(cp) < 71 {
		goto aj
	}
	if 6 <= uint32((cp-97)&255) {
		goto c
	}
	goto aj
ea:
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 5
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if uint32(cq) <= 64 {
		goto eb
	}
	if uint32(cq) < 71 {
		goto bb
	}
	if 6 <= uint32((cq-97)&255) {
		goto c
	}
bb:
	gz = c + 6
	*(*int32)(unsafe.Add(a, uint32(b))) = gz
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k4 + 5
	c = gz
	goto q
dI:
	if 6 <= uint32((al-97)&255) {
		goto c
	}
	goto t
x:
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 5
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if 64 < uint32(cp) {
		goto d9
	}
	if 10 <= uint32((cp-48)&255) {
		goto c
	}
	goto aj
ec:
	if uint32(co) < 71 {
		goto x
	}
	if 6 <= uint32((co-97)&255) {
		goto c
	}
	goto x
ed:
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 4
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if uint32(aA) <= 64 {
		goto ee
	}
	if uint32(aA) < 71 {
		goto x
	}
	if 6 <= uint32((aA-97)&255) {
		goto c
	}
	goto x
dH:
	if uint32(al) < 48 {
		goto c
	}
	if al == 48 {
		goto ed
	}
	if 56 <= uint32(al) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 4
	co = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if 64 < uint32(co) {
		goto ec
	}
	if 10 <= uint32((co-48)&255) {
		goto c
	}
	goto x
ee:
	if uint32(aA) < 48 {
		goto c
	}
	if uint32(aA) < 56 {
		goto ea
	}
	if 58 <= uint32(aA) {
		goto c
	}
	goto x
eb:
	if 10 <= uint32((cq-48)&255) {
		goto c
	}
	goto bb
dD:
	if 55 < uint32(ad) {
		goto dB
	}
	if uint32(ad) < 48 {
		goto c
	}
	goto t
dE:
	gD = c + 1
	if 71 <= uint32(ad) {
		am = gD
		goto s
	}
	a1 = gD
	goto dF
dC:
	if 10 <= uint32((cu-48)&255) {
		goto c
	}
	goto a8
dA:
	if 10 <= uint32((cw-48)&255) {
		goto c
	}
	goto a7
dv:
	if uint32((ec-103)&255) < 252 {
		goto j
	}
	goto dw
ds:
	if uint32((cA-58)&255) < 246 {
		goto j
	}
	goto a5
dr:
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if gI&2097152 != 0 {
		goto ef
	}
	gK = -1
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gJ + gK
	c = ae
	goto q
ef:
	if 2147483646 <= gJ {
		goto dp
	}
	gK = 2
	goto eg
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 4
	goto g
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 4
	goto g
bd:
	goto eh
bW:
	e = cC
y:
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	af = e + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	if gO != 92 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af
	le = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if le == 117 {
		goto ej
	}
ek:
	hP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cU = hP ^ -1 + af
	if cU != 0 {
		goto el
	}
	hQ = af
em:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(hQ))))
	switch cV - 47 {
	case 0, 45:
		goto en
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 46, 47, 48, 49, 50, 52, 53, 54, 56, 57, 58, 59, 60, 61, 62, 64, 65, 66, 68:
		goto bd
	case 51:
		ao = 8
		goto z
	case 55:
		goto eo
	case 63:
		goto ep
	case 67:
		goto eq
	case 69:
		goto er
	default:
	}
	if cV != 34 {
		goto bd
	}
	ao = cV
z:
	hR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hS = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hR + hS
	*(*uint8)(unsafe.Add(a, uint32(hR))) = uint8(ao)
	lE = *(*int32)(unsafe.Add(a, uint32(b)))
	cW = lE + hS
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cW
	*(*int32)(unsafe.Add(a, uint32(b))) = cW
	lF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if lF == 0 {
		e = cW
		goto y
	}
	bj = cW
L:
	cC = bj
	ee = 1
	goto aD
ei:
	if gO != 34 {
		e = af
		goto y
	}
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cD = gQ ^ -1 + af
	if cD == gP {
		fj = b
		fk = l
		fl = h
		fm = n
		fn = y
		fo = j
		fp = u
		fq = o
		dz = q
		fr = s
		fs = r
		ft = t
		fu = 263
		goto V
	}
	if cD != 0 {
		goto es
	}
et:
	ld = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ld + cD
	p = b
	A = l
	w = h
	B = n
	C = y
	D = j
	E = u
	F = o
	z = q
	G = s
	v = r
	H = t
	I = 263
	goto e
es:
	lc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, lc, gQ, cD)
	goto et
ej:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 2
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if uint32(S) <= 68 {
		goto eu
	}
	if uint32(S) <= 99 {
		goto ev
	}
	if S == 100 {
		goto be
	}
	if uint32(S) < 103 {
		goto M
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	goto ek
ak:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 11
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	if uint32(cQ) <= 64 {
		goto ew
	}
	if uint32(cQ) < 71 {
		goto bf
	}
	if uint32((cQ-103)&255) < 250 {
		goto b
	}
bf:
	aD = e + 12
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(aD-1))))
	hr = bb - 48
	if uint32(hr&255) <= 9 {
		ew = hr
		goto bg
	}
	if uint32((bb-65)&255) <= 5 {
		goto ex
	}
	if 6 <= uint32((bb-97)&255) {
		goto ey
	}
	hs = bb - 87
ez:
	ew = hs
bg:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(aD-2))))
	ht = bc - 48
	if uint32(ht&255) < 10 {
		ex = ht
		goto bh
	}
	if 6 <= uint32((bc-65)&255) {
		goto eA
	}
	ex = bc - 55
bh:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(aD-3))))
	hv = bd - 48
	if uint32(hv&255) < 10 {
		ey = hv
		goto bi
	}
	if 6 <= uint32((bd-65)&255) {
		goto eB
	}
	ey = bd - 55
bi:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(aD-4))))
	hx = be - 48
	if uint32(hx&255) < 10 {
		ez = hx
		goto bj
	}
	if 6 <= uint32((be-65)&255) {
		goto eC
	}
	ez = be - 55
bj:
	hz = ez<<12 | (ey<<8 | (ex<<4 | ew))
	lu = *(*int32)(unsafe.Add(a, uint32(b)))
	cR = lu - 7
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	hA = bf - 48
	if uint32(hA&255) <= 9 {
		eA = hA
		goto bk
	}
	if uint32((bf-65)&255) <= 5 {
		goto eD
	}
	if 6 <= uint32((bf-97)&255) {
		goto eE
	}
	hB = bf - 87
eF:
	eA = hB
bk:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(cR-1))))
	hC = bg - 48
	if uint32(hC&255) < 10 {
		eB = hC
		goto bl
	}
	if 6 <= uint32((bg-65)&255) {
		goto eG
	}
	eB = bg - 55
bl:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(cR-2))))
	hE = bh - 48
	if uint32(hE&255) < 10 {
		eC = hE
		goto bm
	}
	if 6 <= uint32((bh-65)&255) {
		goto eH
	}
	eC = bh - 55
bm:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(cR-3))))
	hG = bi - 48
	if uint32(hG&255) < 10 {
		eD = hG
		goto bn
	}
	if 6 <= uint32((bi-65)&255) {
		goto eI
	}
	eD = bi - 55
bn:
	hI = (eD<<12|(eC<<8|(eB<<4|eA)))<<10&1047552 | hz&1023
	hJ = hI + 65536
	hK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cS = aD - hL - 12
	if cS != 0 {
		goto eJ
	}
	eE = hK
eK:
	cT = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eE + cT
	lw = int32(uint32(hJ)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(eE))) = uint8(lw)
	hM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hM + cT
	eF = 63
	eG = 128
	lx = int32(uint32(hJ)>>12)&eF | eG
	*(*uint8)(unsafe.Add(a, uint32(hM))) = uint8(lx)
	hN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hN + cT
	ly = int32(uint32(hI)>>6)&eF | eG
	*(*uint8)(unsafe.Add(a, uint32(hN))) = uint8(ly)
	hO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hO + cT
	lz = hz&eF | eG
	*(*uint8)(unsafe.Add(a, uint32(hO))) = uint8(lz)
	eH = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eH
	lA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if lA == 0 {
		e = eH
		goto y
	}
	bj = eH
	goto L
eL:
	if uint32(cO) < 71 {
		goto ak
	}
	if uint32((cO-103)&255) < 250 {
		goto b
	}
	goto ak
al:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	hd = a8 - 48
	if uint32(hd&255) < 10 {
		eq = hd
		goto bo
	}
	if 6 <= uint32((a8-65)&255) {
		goto eM
	}
	eq = a8 - 55
bo:
	hf = eq<<4 | ep
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	hg = a9 - 48
	if uint32(hg&255) < 10 {
		er = hg
		goto bp
	}
	if 6 <= uint32((a9-65)&255) {
		goto eN
	}
	er = a9 - 55
bp:
	hi = er<<8 | hf
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	hj = ba - 48
	if uint32(hj&255) < 10 {
		es = hj
		goto bq
	}
	if 6 <= uint32((ba-65)&255) {
		goto eO
	}
	es = ba - 55
bq:
	hl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cP = ha - hm - 6
	if cP != 0 {
		goto eP
	}
	et = hl
eQ:
	eu = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = et + eu
	lq = int32(uint32(es<<12|hi)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(et))) = uint8(lq)
	hn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hn + eu
	ho = 63
	hp = 128
	lr = int32(uint32(hi)>>6)&ho | hp
	*(*uint8)(unsafe.Add(a, uint32(hn))) = uint8(lr)
	hq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hq + eu
	ls = hf&ho | hp
	*(*uint8)(unsafe.Add(a, uint32(hq))) = uint8(ls)
	ev = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ev
	lt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if lt == 0 {
		e = ev
		goto y
	}
	bj = ev
	goto L
eR:
	if 6 <= uint32((a7-97)&255) {
		goto eS
	}
	hc = a7 - 87
eT:
	ep = hc
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 6
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if lm != 92 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 7
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if ln != 117 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 8
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if lo&223 != 68 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 9
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if uint32(eo) < 67 {
		goto b
	}
	if 71 <= uint32(eo) {
		goto eU
	}
eV:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 10
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if 64 < uint32(cO) {
		goto eL
	}
	if uint32((cO-58)&255) < 246 {
		goto b
	}
	goto ak
eW:
	if uint32(cN) < 71 {
		goto am
	}
	if 6 <= uint32((cN-97)&255) {
		goto b
	}
	goto am
an:
	ha = e + 6
	*(*int32)(unsafe.Add(a, uint32(b))) = ha
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	hb = a7 - 48
	if uint32(hb&255) <= 9 {
		ep = hb
		goto al
	}
	if 5 < uint32((a7-65)&255) {
		goto eR
	}
	ep = a7 - 55
	goto al
eX:
	if uint32(cM) < 71 {
		goto an
	}
	if 6 <= uint32((cM-97)&255) {
		goto b
	}
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 5
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if 64 < uint32(cN) {
		goto eW
	}
	if 10 <= uint32((cN-48)&255) {
		goto b
	}
	goto am
eY:
	if uint32(cK) < 71 {
		goto ao
	}
	if 6 <= uint32((cK-97)&255) {
		goto b
	}
	goto ao
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 4
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if uint32(cL) <= 64 {
		goto eZ
	}
	if uint32(cL) < 71 {
		goto br
	}
	if 6 <= uint32((cL-97)&255) {
		goto b
	}
br:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 5
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if 64 < uint32(cM) {
		goto eX
	}
	if 10 <= uint32((cM-48)&255) {
		goto b
	}
	goto an
be:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 3
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if uint32(aC) <= 64 {
		goto e0
	}
	if uint32(aC) < 67 {
		goto bs
	}
	if 2 <= uint32((aC-97)&255) {
		goto b
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 4
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if 64 < uint32(cK) {
		goto eY
	}
	if 10 <= uint32((cK-48)&255) {
		goto b
	}
	goto ao
M:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 3
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if uint32(cJ) <= 64 {
		goto e1
	}
	if uint32(cJ) < 71 {
		goto u
	}
	if 6 <= uint32((cJ-97)&255) {
		goto b
	}
	goto u
ap:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	g1 = a5 - 48
	if uint32(g1&255) < 10 {
		ek = g1
		goto bt
	}
	if 6 <= uint32((a5-65)&255) {
		goto e2
	}
	ek = a5 - 55
bt:
	g3 = ek<<4 | ej
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	g4 = a6 - 48
	if uint32(g4&255) < 10 {
		el = g4
		goto bu
	}
	if 6 <= uint32((a6-65)&255) {
		goto e3
	}
	el = a6 - 55
bu:
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cI = gT - g7 - 6
	if cI != 0 {
		goto e4
	}
	em = g6
e5:
	g8 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = em + g8
	lj = int32(uint32(el<<8|g3)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(em))) = uint8(lj)
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g9 + g8
	lk = g3&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(g9))) = uint8(lk)
	en = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = en
	ll = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ll == 0 {
		e = en
		goto y
	}
	bj = en
	goto L
e6:
	if 6 <= uint32((a3-97)&255) {
		goto e7
	}
	g0 = a3 - 87
e8:
	ej = g0
	goto ap
aq:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	gW = a4 - 48
	if uint32(gW&255) < 10 {
		eg = gW
		goto bv
	}
	if 6 <= uint32((a4-65)&255) {
		goto e9
	}
	eg = a4 - 55
bv:
	lf = eg<<4 | ef
	gY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cH = gR - gZ - 6
	if cH != 0 {
		goto fa
	}
	eh = gY
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eh + 1
	*(*uint8)(unsafe.Add(a, uint32(eh))) = uint8(lf)
	ei = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ei
	lh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if lh == 0 {
		e = ei
		goto y
	}
	bj = ei
	goto L
fc:
	if 6 <= uint32((a2-97)&255) {
		goto fd
	}
	gV = a2 - 87
fe:
	ef = gV
	goto aq
ar:
	gT = e + 6
	*(*int32)(unsafe.Add(a, uint32(b))) = gT
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	gU = a3 - 48
	if uint32(gU&255) <= 9 {
		ej = gU
		goto ap
	}
	if 5 < uint32((a3-65)&255) {
		goto e6
	}
	ej = a3 - 55
	goto ap
ff:
	if uint32(cF) < 71 {
		goto ar
	}
	if 6 <= uint32((cF-97)&255) {
		goto b
	}
	goto ar
fg:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 5
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if uint32(cG) <= 64 {
		goto fh
	}
	if uint32(cG) < 71 {
		goto bw
	}
	if 6 <= uint32((cG-97)&255) {
		goto b
	}
bw:
	gR = e + 6
	*(*int32)(unsafe.Add(a, uint32(b))) = gR
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	gS = a2 - 48
	if uint32(gS&255) <= 9 {
		ef = gS
		goto aq
	}
	if 5 < uint32((a2-65)&255) {
		goto fc
	}
	ef = a2 - 55
	goto aq
fi:
	if 6 <= uint32((an-97)&255) {
		goto b
	}
	goto u
A:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 5
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if 64 < uint32(cF) {
		goto ff
	}
	if 10 <= uint32((cF-48)&255) {
		goto b
	}
	goto ar
fj:
	if uint32(cE) < 71 {
		goto A
	}
	if 6 <= uint32((cE-97)&255) {
		goto b
	}
	goto A
fk:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 4
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if uint32(aB) <= 64 {
		goto fl
	}
	if uint32(aB) < 71 {
		goto A
	}
	if 6 <= uint32((aB-97)&255) {
		goto b
	}
	goto A
fm:
	if 70 < uint32(an) {
		goto fi
	}
	if uint32(an) < 65 {
		goto b
	}
	goto u
eu:
	if uint32(S) <= 57 {
		goto fn
	}
	if uint32(S) < 65 {
		goto b
	}
	if S != 68 {
		goto M
	}
	goto be
fn:
	if uint32(S) < 48 {
		goto b
	}
	if S != 48 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 3
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if 57 < uint32(an) {
		goto fm
	}
	if uint32(an) < 48 {
		goto b
	}
	if an == 48 {
		goto fk
	}
	if 56 <= uint32(an) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 4
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if 64 < uint32(cE) {
		goto fj
	}
	if 10 <= uint32((cE-48)&255) {
		goto b
	}
	goto A
ev:
	if 230 <= uint32((S-97)&255) {
		goto b
	}
	goto M
fl:
	if uint32(aB) < 48 {
		goto b
	}
	if uint32(aB) < 56 {
		goto fg
	}
	if 58 <= uint32(aB) {
		goto b
	}
	goto A
fh:
	if 10 <= uint32((cG-48)&255) {
		goto b
	}
	goto bw
fd:
	gV = -1
	goto fe
e9:
	if 6 <= uint32((a4-97)&255) {
		goto fo
	}
	gX = a4 - 87
fp:
	eg = gX
	goto bv
fo:
	gX = -1
	goto fp
fa:
	if cH != 0 {
		goto fq
	}
fr:
	lg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eh = lg + cH
	goto fb
fq:
	base.MemoryCopy(m, gY, gZ, cH)
	goto fr
e7:
	g0 = -1
	goto e8
e2:
	if 6 <= uint32((a5-97)&255) {
		goto fs
	}
	g2 = a5 - 87
ft:
	ek = g2
	goto bt
fs:
	g2 = -1
	goto ft
e3:
	if 6 <= uint32((a6-97)&255) {
		goto fu
	}
	g5 = a6 - 87
fv:
	el = g5
	goto bu
fu:
	g5 = -1
	goto fv
e4:
	if cI != 0 {
		goto fw
	}
fx:
	li = *(*int32)(unsafe.Add(a, uint32(b)+24))
	em = li + cI
	goto e5
fw:
	base.MemoryCopy(m, g6, g7, cI)
	goto fx
e1:
	if 10 <= uint32((cJ-48)&255) {
		goto b
	}
	goto u
e0:
	if uint32(aC) < 48 {
		goto b
	}
	if uint32(aC) < 56 {
		goto u
	}
	if 58 <= uint32(aC) {
		goto b
	}
	goto bs
eZ:
	if 10 <= uint32((cL-48)&255) {
		goto b
	}
	goto br
eU:
	if uint32((eo-103)&255) < 252 {
		goto b
	}
	goto eV
eS:
	hc = -1
	goto eT
eM:
	if 6 <= uint32((a8-97)&255) {
		goto fy
	}
	he = a8 - 87
fz:
	eq = he
	goto bo
fy:
	he = -1
	goto fz
eN:
	if 6 <= uint32((a9-97)&255) {
		goto fA
	}
	hh = a9 - 87
fB:
	er = hh
	goto bp
fA:
	hh = -1
	goto fB
eO:
	if 6 <= uint32((ba-97)&255) {
		goto fC
	}
	hk = ba - 87
fD:
	es = hk
	goto bq
fC:
	hk = -1
	goto fD
eP:
	if cP != 0 {
		goto fE
	}
fF:
	lp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	et = lp + cP
	goto eQ
fE:
	base.MemoryCopy(m, hl, hm, cP)
	goto fF
ew:
	if uint32((cQ-58)&255) < 246 {
		goto b
	}
	goto bf
ex:
	ew = bb - 55
	goto bg
ey:
	hs = -1
	goto ez
eA:
	if 6 <= uint32((bc-97)&255) {
		goto fG
	}
	hu = bc - 87
fH:
	ex = hu
	goto bh
fG:
	hu = -1
	goto fH
eB:
	if 6 <= uint32((bd-97)&255) {
		goto fI
	}
	hw = bd - 87
fJ:
	ey = hw
	goto bi
fI:
	hw = -1
	goto fJ
eC:
	if 6 <= uint32((be-97)&255) {
		goto fK
	}
	hy = be - 87
fL:
	ez = hy
	goto bj
fK:
	hy = -1
	goto fL
eD:
	eA = bf - 55
	goto bk
eE:
	hB = -1
	goto eF
eG:
	if 6 <= uint32((bg-97)&255) {
		goto fM
	}
	hD = bg - 87
fN:
	eB = hD
	goto bl
fM:
	hD = -1
	goto fN
eH:
	if 6 <= uint32((bh-97)&255) {
		goto fO
	}
	hF = bh - 87
fP:
	eC = hF
	goto bm
fO:
	hF = -1
	goto fP
eI:
	if 6 <= uint32((bi-97)&255) {
		goto fQ
	}
	hH = bi - 87
fR:
	eD = hH
	goto bn
fQ:
	hH = -1
	goto fR
eJ:
	if cS != 0 {
		goto fS
	}
fT:
	lv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eE = lv + cS
	goto eK
fS:
	base.MemoryCopy(m, hK, hL, cS)
	goto fT
el:
	if cU != 0 {
		goto fU
	}
fV:
	lC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lC + cU
	lD = *(*int32)(unsafe.Add(a, uint32(b)))
	hQ = lD
	goto em
fU:
	lB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, lB, hP, cU)
	goto fV
en:
	ao = cV
	goto z
er:
	ao = 9
	goto z
eq:
	ao = 13
	goto z
ep:
	ao = 10
	goto z
eo:
	ao = 12
	goto z
fW:
	cC = bD
	ee = 0
	goto aD
F:
	goto fW
bx:
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dm = i3 ^ -1 + bk
	if dm != 0 {
		goto fX
	}
	i4 = bk
fY:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(i4))))
	switch dn - 47 {
	case 0, 45:
		goto fZ
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 46, 47, 48, 49, 50, 52, 53, 54, 56, 57, 58, 59, 60, 61, 62, 64, 65, 66, 68:
		goto bc
	case 51:
		aq = 8
		goto B
	case 55:
		goto f0
	case 63:
		goto f1
	case 67:
		goto f2
	case 69:
		goto f3
	default:
	}
	if dn != 34 {
		goto bc
	}
	aq = dn
B:
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	i6 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i5 + i6
	*(*uint8)(unsafe.Add(a, uint32(i5))) = uint8(aq)
	mm = *(*int32)(unsafe.Add(a, uint32(b)))
	do = mm + i6
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = do
	*(*int32)(unsafe.Add(a, uint32(b))) = do
	mn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if mn != 0 {
		d = do
		goto k
	}
	bD = do
	goto F
l:
	mc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if mc == 0 {
		d = W
		goto k
	}
	iY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dl = iY ^ -1 + W
	if dl != 0 {
		goto f4
	}
f5:
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+66)))
	if mf&32 != 0 {
		goto f6
	}
f7:
	i2 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i2
	d = i2
	goto k
Q:
	*(*int32)(unsafe.Add(a, uint32(b))) = dk
	W = dk
	goto l
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	goto bx
as:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 11
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	if uint32(dg) <= 64 {
		goto f8
	}
	if uint32(dg) < 71 {
		goto by
	}
	if uint32((dg-103)&255) < 250 {
		goto a
	}
by:
	aG = d + 12
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aG-1))))
	iA = bv - 48
	if uint32(iA&255) <= 9 {
		e1 = iA
		goto bz
	}
	if uint32((bv-65)&255) <= 5 {
		goto f9
	}
	if 6 <= uint32((bv-97)&255) {
		goto ga
	}
	iB = bv - 87
gb:
	e1 = iB
bz:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aG-2))))
	iC = bw - 48
	if uint32(iC&255) < 10 {
		e2 = iC
		goto bA
	}
	if 6 <= uint32((bw-65)&255) {
		goto gc
	}
	e2 = bw - 55
bA:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aG-3))))
	iE = bx - 48
	if uint32(iE&255) < 10 {
		e3 = iE
		goto bB
	}
	if 6 <= uint32((bx-65)&255) {
		goto gd
	}
	e3 = bx - 55
bB:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aG-4))))
	iG = by - 48
	if uint32(iG&255) < 10 {
		e4 = iG
		goto bC
	}
	if 6 <= uint32((by-65)&255) {
		goto ge
	}
	e4 = by - 55
bC:
	iI = e4<<12 | (e3<<8 | (e2<<4 | e1))
	l5 = *(*int32)(unsafe.Add(a, uint32(b)))
	dh = l5 - 7
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	iJ = bz - 48
	if uint32(iJ&255) <= 9 {
		e5 = iJ
		goto bD
	}
	if uint32((bz-65)&255) <= 5 {
		goto gf
	}
	if 6 <= uint32((bz-97)&255) {
		goto gg
	}
	iK = bz - 87
gh:
	e5 = iK
bD:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(dh-1))))
	iL = bA - 48
	if uint32(iL&255) < 10 {
		e6 = iL
		goto bE
	}
	if 6 <= uint32((bA-65)&255) {
		goto gi
	}
	e6 = bA - 55
bE:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(dh-2))))
	iN = bB - 48
	if uint32(iN&255) < 10 {
		e7 = iN
		goto bF
	}
	if 6 <= uint32((bB-65)&255) {
		goto gj
	}
	e7 = bB - 55
bF:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(dh-3))))
	iP = bC - 48
	if uint32(iP&255) < 10 {
		e8 = iP
		goto bG
	}
	if 6 <= uint32((bC-65)&255) {
		goto gk
	}
	e8 = bC - 55
bG:
	iR = (e8<<12|(e7<<8|(e6<<4|e5)))<<10&1047552 | iI&1023
	iS = iR + 65536
	iT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	iU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	di = aG - iU - 12
	if di != 0 {
		goto gl
	}
	e9 = iT
gm:
	dj = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e9 + dj
	l7 = int32(uint32(iS)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(e9))) = uint8(l7)
	iV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iV + dj
	fa = 63
	fb = 128
	l8 = int32(uint32(iS)>>12)&fa | fb
	*(*uint8)(unsafe.Add(a, uint32(iV))) = uint8(l8)
	iW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iW + dj
	l9 = int32(uint32(iR)>>6)&fa | fb
	*(*uint8)(unsafe.Add(a, uint32(iW))) = uint8(l9)
	iX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iX + dj
	ma = iI&fa | fb
	*(*uint8)(unsafe.Add(a, uint32(iX))) = uint8(ma)
	fc = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fc
	mb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if mb != 0 {
		d = fc
		goto k
	}
	bD = fc
	goto F
gn:
	if uint32(de) < 71 {
		goto as
	}
	if uint32((de-103)&255) < 250 {
		goto a
	}
	goto as
at:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	im = bs - 48
	if uint32(im&255) < 10 {
		eV = im
		goto bH
	}
	if 6 <= uint32((bs-65)&255) {
		goto gp
	}
	eV = bs - 55
bH:
	io = eV<<4 | eU
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	ip = bt - 48
	if uint32(ip&255) < 10 {
		eW = ip
		goto bI
	}
	if 6 <= uint32((bt-65)&255) {
		goto gq
	}
	eW = bt - 55
bI:
	ir = eW<<8 | io
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	is = bu - 48
	if uint32(is&255) < 10 {
		eX = is
		goto bJ
	}
	if 6 <= uint32((bu-65)&255) {
		goto gr
	}
	eX = bu - 55
bJ:
	iu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	iv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	df = ij - iv - 6
	if df != 0 {
		goto gs
	}
	eY = iu
gt:
	eZ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eY + eZ
	l1 = int32(uint32(eX<<12|ir)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(eY))) = uint8(l1)
	iw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iw + eZ
	ix = 63
	iy = 128
	l2 = int32(uint32(ir)>>6)&ix | iy
	*(*uint8)(unsafe.Add(a, uint32(iw))) = uint8(l2)
	iz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iz + eZ
	l3 = io&ix | iy
	*(*uint8)(unsafe.Add(a, uint32(iz))) = uint8(l3)
	e0 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e0
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l4 != 0 {
		d = e0
		goto k
	}
	bD = e0
	goto F
gu:
	if 6 <= uint32((br-97)&255) {
		goto gv
	}
	il = br - 87
gw:
	eU = il
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 6
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if lW != 92 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 7
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if lX != 117 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 8
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if lY&223 != 68 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 9
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if uint32(eT) < 67 {
		goto a
	}
	if 71 <= uint32(eT) {
		goto gx
	}
gy:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 10
	de = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if 64 < uint32(de) {
		goto gn
	}
	if uint32((de-58)&255) < 246 {
		goto a
	}
	goto as
gz:
	if uint32(dd) < 71 {
		goto au
	}
	if 6 <= uint32((dd-97)&255) {
		goto a
	}
	goto au
av:
	ij = d + 6
	*(*int32)(unsafe.Add(a, uint32(b))) = ij
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	ik = br - 48
	if uint32(ik&255) <= 9 {
		eU = ik
		goto at
	}
	if 5 < uint32((br-65)&255) {
		goto gu
	}
	eU = br - 55
	goto at
gA:
	if uint32(dc) < 71 {
		goto av
	}
	if 6 <= uint32((dc-97)&255) {
		goto a
	}
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 5
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if 64 < uint32(dd) {
		goto gz
	}
	if 10 <= uint32((dd-48)&255) {
		goto a
	}
	goto au
gB:
	if uint32(da) < 71 {
		goto aw
	}
	if 6 <= uint32((da-97)&255) {
		goto a
	}
	goto aw
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 4
	db = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if uint32(db) <= 64 {
		goto gC
	}
	if uint32(db) < 71 {
		goto bK
	}
	if 6 <= uint32((db-97)&255) {
		goto a
	}
bK:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 5
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if 64 < uint32(dc) {
		goto gA
	}
	if 10 <= uint32((dc-48)&255) {
		goto a
	}
	goto av
bL:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 3
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if uint32(aF) <= 64 {
		goto gD
	}
	if uint32(aF) < 67 {
		goto bM
	}
	if 2 <= uint32((aF-97)&255) {
		goto a
	}
bM:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 4
	da = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if 64 < uint32(da) {
		goto gB
	}
	if 10 <= uint32((da-48)&255) {
		goto a
	}
	goto aw
N:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 3
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if uint32(c9) <= 64 {
		goto gE
	}
	if uint32(c9) < 71 {
		goto v
	}
	if 6 <= uint32((c9-97)&255) {
		goto a
	}
	goto v
ax:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	h7 = bo - 48
	if uint32(h7&255) < 10 {
		eP = h7
		goto bN
	}
	if 6 <= uint32((bo-65)&255) {
		goto gF
	}
	eP = bo - 55
bN:
	h9 = eP<<4 | eO
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	ia = bp - 48
	if uint32(ia&255) < 10 {
		eQ = ia
		goto bO
	}
	if 6 <= uint32((bp-65)&255) {
		goto gG
	}
	eQ = bp - 55
bO:
	ic = *(*int32)(unsafe.Add(a, uint32(b)+24))
	id = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c6 = hZ - id - 6
	if c6 != 0 {
		goto gH
	}
	eR = ic
gI:
	ie = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eR + ie
	lS = int32(uint32(eQ<<8|h9)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(eR))) = uint8(lS)
	ig = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ig + ie
	lT = h9&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(ig))) = uint8(lT)
	eS = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eS
	lU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if lU != 0 {
		d = eS
		goto k
	}
	bD = eS
	goto F
gJ:
	if 6 <= uint32((bm-97)&255) {
		goto gK
	}
	h6 = bm - 87
gL:
	eO = h6
	goto ax
ay:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	h2 = bn - 48
	if uint32(h2&255) < 10 {
		eL = h2
		goto bP
	}
	if 6 <= uint32((bn-65)&255) {
		goto gM
	}
	eL = bn - 55
bP:
	lO = eL<<4 | eK
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c5 = hX - h5 - 6
	if c5 != 0 {
		goto gN
	}
	eM = h4
gO:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eM + 1
	*(*uint8)(unsafe.Add(a, uint32(eM))) = uint8(lO)
	eN = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eN
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if lQ != 0 {
		d = eN
		goto k
	}
	bD = eN
	goto F
gP:
	if 6 <= uint32((bl-97)&255) {
		goto gQ
	}
	h1 = bl - 87
gR:
	eK = h1
	goto ay
az:
	hZ = d + 6
	*(*int32)(unsafe.Add(a, uint32(b))) = hZ
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	h0 = bm - 48
	if uint32(h0&255) <= 9 {
		eO = h0
		goto ax
	}
	if 5 < uint32((bm-65)&255) {
		goto gJ
	}
	eO = bm - 55
	goto ax
gS:
	if uint32(c3) < 71 {
		goto az
	}
	if 6 <= uint32((c3-97)&255) {
		goto a
	}
	goto az
gT:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 5
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if uint32(c4) <= 64 {
		goto gU
	}
	if uint32(c4) < 71 {
		goto bQ
	}
	if 6 <= uint32((c4-97)&255) {
		goto a
	}
bQ:
	hX = d + 6
	*(*int32)(unsafe.Add(a, uint32(b))) = hX
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	hY = bl - 48
	if uint32(hY&255) <= 9 {
		eK = hY
		goto ay
	}
	if 5 < uint32((bl-65)&255) {
		goto gP
	}
	eK = bl - 55
	goto ay
gV:
	if 6 <= uint32((ap-97)&255) {
		goto a
	}
	goto v
C:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 5
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if 64 < uint32(c3) {
		goto gS
	}
	if 10 <= uint32((c3-48)&255) {
		goto a
	}
	goto az
gW:
	if uint32(c0) < 71 {
		goto C
	}
	if 6 <= uint32((c0-97)&255) {
		goto a
	}
	goto C
gX:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 4
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if uint32(aE) <= 64 {
		goto gY
	}
	if uint32(aE) < 71 {
		goto C
	}
	if 6 <= uint32((aE-97)&255) {
		goto a
	}
	goto C
gZ:
	if 70 < uint32(ap) {
		goto gV
	}
	if uint32(ap) < 65 {
		goto a
	}
	goto v
bZ:
	c1 = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c1
	*(*int32)(unsafe.Add(a, uint32(b))) = c1
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 48 <= uint32((lM+112)&255) {
		W = c1
		goto l
	}
	c2 = c1
	goto aF
g0:
	if eI&-32 != -96 {
		W = P
		goto l
	}
	c7 = P
	bq = P
	goto R
g1:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 2
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if uint32(T) <= 68 {
		goto g2
	}
	if uint32(T) <= 99 {
		goto g3
	}
	if T == 100 {
		goto bL
	}
	if uint32(T) < 103 {
		goto N
	}
	goto a
b0:
	cZ = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b))) = cZ
	lL = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -64 <= lL {
		W = cZ
		goto l
	}
	c2 = cZ
	goto aF
g4:
	if -96 <= eI {
		W = P
		goto l
	}
	c7 = P
	bq = P
	goto R
g5:
	if -64 <= eI {
		W = P
		goto l
	}
	c7 = P
	bq = P
	goto R
g6:
	eJ = d + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = eJ
	lK = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -64 <= lK {
		W = eJ
		goto l
	}
	c8 = eJ
	goto S
aE:
	dk = d + 1
	goto Q
g7:
	if 194 <= uint32(O) {
		goto g6
	}
	goto aE
g8:
	bk = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if lJ == 117 {
		goto g1
	}
	goto bx
g9:
	hT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hT
	hU = d + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cY = hV ^ -1 + hU
	if cY == hT {
		fj = b
		fk = l
		fl = h
		fm = n
		fn = y
		fo = j
		fp = u
		fq = o
		dz = q
		fr = s
		fs = r
		ft = t
		fu = 263
		goto V
	}
	if cY != 0 {
		goto ha
	}
hb:
	lI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lI + cY
	p = b
	A = l
	w = h
	B = n
	C = y
	D = j
	E = u
	F = o
	z = q
	G = s
	v = r
	H = t
	I = 263
	goto e
bX:
	if uint32(O) <= 91 {
		goto hc
	}
	if O == 92 {
		goto g8
	}
	if base.I32_extend8_s(O) < 0 {
		goto g7
	}
	c8 = d
	goto S
hc:
	if O == 34 {
		goto g9
	}
	c8 = d
	goto S
bY:
	P = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	eI = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	switch O - 224 {
	case 0:
		goto g0
	default:
		goto g5
	case 13:
		goto g4
	}
ha:
	lH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, lH, hV, cY)
	goto hb
g2:
	if uint32(T) <= 57 {
		goto hd
	}
	if uint32(T) < 65 {
		goto a
	}
	if T != 68 {
		goto N
	}
	goto bL
hd:
	if uint32(T) < 48 {
		goto a
	}
	if T != 48 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 3
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if 57 < uint32(ap) {
		goto gZ
	}
	if uint32(ap) < 48 {
		goto a
	}
	if ap == 48 {
		goto gX
	}
	if 56 <= uint32(ap) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 4
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if 64 < uint32(c0) {
		goto gW
	}
	if 10 <= uint32((c0-48)&255) {
		goto a
	}
	goto C
g3:
	if 230 <= uint32((T-97)&255) {
		goto a
	}
	goto N
gY:
	if uint32(aE) < 48 {
		goto a
	}
	if uint32(aE) < 56 {
		goto gT
	}
	if 58 <= uint32(aE) {
		goto a
	}
	goto C
gU:
	if 10 <= uint32((c4-48)&255) {
		goto a
	}
	goto bQ
gQ:
	h1 = -1
	goto gR
gM:
	if 6 <= uint32((bn-97)&255) {
		goto he
	}
	h3 = bn - 87
hf:
	eL = h3
	goto bP
he:
	h3 = -1
	goto hf
gN:
	if c5 != 0 {
		goto hg
	}
hh:
	lP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eM = lP + c5
	goto gO
hg:
	base.MemoryCopy(m, h4, h5, c5)
	goto hh
gK:
	h6 = -1
	goto gL
gF:
	if 6 <= uint32((bo-97)&255) {
		goto hi
	}
	h8 = bo - 87
hj:
	eP = h8
	goto bN
hi:
	h8 = -1
	goto hj
gG:
	if 6 <= uint32((bp-97)&255) {
		goto hk
	}
	ib = bp - 87
hl:
	eQ = ib
	goto bO
hk:
	ib = -1
	goto hl
gH:
	if c6 != 0 {
		goto hm
	}
hn:
	lR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eR = lR + c6
	goto gI
hm:
	base.MemoryCopy(m, ic, id, c6)
	goto hn
gE:
	if 10 <= uint32((c9-48)&255) {
		goto a
	}
	goto v
gD:
	if uint32(aF) < 48 {
		goto a
	}
	if uint32(aF) < 56 {
		goto v
	}
	if 58 <= uint32(aF) {
		goto a
	}
	goto bM
gC:
	if 10 <= uint32((db-48)&255) {
		goto a
	}
	goto bK
gx:
	if uint32((eT-103)&255) < 252 {
		goto a
	}
	goto gy
gv:
	il = -1
	goto gw
gp:
	if 6 <= uint32((bs-97)&255) {
		goto ho
	}
	in = bs - 87
hp:
	eV = in
	goto bH
ho:
	in = -1
	goto hp
gq:
	if 6 <= uint32((bt-97)&255) {
		goto hq
	}
	iq = bt - 87
hr:
	eW = iq
	goto bI
hq:
	iq = -1
	goto hr
gr:
	if 6 <= uint32((bu-97)&255) {
		goto hs
	}
	it = bu - 87
ht:
	eX = it
	goto bJ
hs:
	it = -1
	goto ht
gs:
	if df != 0 {
		goto hu
	}
hv:
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eY = lZ + df
	goto gt
hu:
	base.MemoryCopy(m, iu, iv, df)
	goto hv
f8:
	if uint32((dg-58)&255) < 246 {
		goto a
	}
	goto by
f9:
	e1 = bv - 55
	goto bz
ga:
	iB = -1
	goto gb
gc:
	if 6 <= uint32((bw-97)&255) {
		goto hw
	}
	iD = bw - 87
hx:
	e2 = iD
	goto bA
hw:
	iD = -1
	goto hx
gd:
	if 6 <= uint32((bx-97)&255) {
		goto hy
	}
	iF = bx - 87
hz:
	e3 = iF
	goto bB
hy:
	iF = -1
	goto hz
ge:
	if 6 <= uint32((by-97)&255) {
		goto hA
	}
	iH = by - 87
hB:
	e4 = iH
	goto bC
hA:
	iH = -1
	goto hB
gf:
	e5 = bz - 55
	goto bD
gg:
	iK = -1
	goto gh
gi:
	if 6 <= uint32((bA-97)&255) {
		goto hC
	}
	iM = bA - 87
hD:
	e6 = iM
	goto bE
hC:
	iM = -1
	goto hD
gj:
	if 6 <= uint32((bB-97)&255) {
		goto hE
	}
	iO = bB - 87
hF:
	e7 = iO
	goto bF
hE:
	iO = -1
	goto hF
gk:
	if 6 <= uint32((bC-97)&255) {
		goto hG
	}
	iQ = bC - 87
hH:
	e8 = iQ
	goto bG
hG:
	iQ = -1
	goto hH
gl:
	if di != 0 {
		goto hI
	}
hJ:
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e9 = l6 + di
	goto gm
hI:
	base.MemoryCopy(m, iT, iU, di)
	goto hJ
f4:
	if dl != 0 {
		goto hK
	}
hL:
	me = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = me + dl
	goto f5
hK:
	md = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, md, iY, dl)
	goto hL
f6:
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fd = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iZ + fd
	mg = 239
	*(*uint8)(unsafe.Add(a, uint32(iZ))) = uint8(mg)
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i0 + fd
	mh = 191
	*(*uint8)(unsafe.Add(a, uint32(i0))) = uint8(mh)
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i1 + fd
	mi = 189
	*(*uint8)(unsafe.Add(a, uint32(i1))) = uint8(mi)
	goto f7
fX:
	if dm != 0 {
		goto hM
	}
hN:
	mk = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = mk + dm
	ml = *(*int32)(unsafe.Add(a, uint32(b)))
	i4 = ml
	goto fY
hM:
	mj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, mj, i3, dm)
	goto hN
fZ:
	aq = dn
	goto B
f3:
	aq = 9
	goto B
f2:
	aq = 13
	goto B
f1:
	aq = 10
	goto B
f0:
	aq = 12
	goto B
aQ:
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if ms&2 != 0 {
		goto hO
	}
	nG = Fn11789(m, Q, 0)
	a = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 5
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = nG
	p = b
	A = l
	w = h
	B = n
	C = y
	D = j
	E = u
	F = o
	z = q
	G = s
	v = r
	H = t
	I = 262
	goto e
cy:
	ja = -1
	goto cz
cA:
	ji = jd
	jj = 0
	goto cC
hO:
	bF = aH - Q
	bG = Fn9490(m, bF&-8+24)
	a = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = bF
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bG))) = 94489280513
	jm = bG + 16
	if bF != 0 {
		goto hP
	}
hQ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bG
	mu = 0
	*(*uint8)(unsafe.Add(a, uint32(bF+jm))) = uint8(mu)
	p = b
	A = l
	w = h
	B = n
	C = y
	D = j
	E = u
	F = o
	z = q
	G = s
	v = r
	H = t
	I = 263
	goto e
hP:
	base.MemoryCopy(m, jm, Q, bF)
	goto hQ
H:
	j9 = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+3432)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(w)+3424)) = ka
	aJ = p
	ai = I
	Y = A
	Z = w
	ar = B
	fv = C
	bH = D
	bI = E
	as = F
	b4 = z
	aK = G
	aL = v
	aM = H
	goto P
cv:
	jp = 0
	bJ = jp
	dr = jp
	goto aN
cw:
	bT = 257
	bU = Y
	bV = Z
	aO = ar
	dv = bH
	at = as
	goto G
cx:
	kb = *(*int64)(unsafe.Add(a, uint32(Z)+3432))
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(Z)+3424))
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = kc
	fH = aJ
	fI = -2
	fJ = Y + 16
	fK = Z
	fL = ar
	fM = jq
	fN = as
	fO = aK
	fP = aL
	fQ = aM
	goto T
cu:
	jK = x - 32
	nk = *(*int32)(unsafe.Add(a, uint32(g)+96))
	nl = m.T0[nk].(func(*base.Module, int32, int32, int32) int32)(m, g, jK, x)
	a = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto d
	}
	if nl == -1 {
		goto h
	}
	nn = *(*int32)(unsafe.Add(a, uint32(x-24)))
	no = *(*int32)(unsafe.Add(a, uint32(jK)))
	np = *(*int32)(unsafe.Add(a, uint32(x-28)))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = np
	*(*int32)(unsafe.Add(a, uint32(k))) = no
	fD = nn
	goto U
ct:
	ne = *(*int32)(unsafe.Add(a, uint32(g)+92))
	nf = m.T0[ne].(func(*base.Module, int32, int32) int32)(m, g, k)
	a = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto d
	}
	if nf == -1 {
		goto h
	}
	nh = *(*int32)(unsafe.Add(a, uint32(g)+96))
	ni = m.T0[nh].(func(*base.Module, int32, int32, int32) int32)(m, g, k, x)
	a = m.M
	nj = m.ExcPending
	if nj != 0 {
		goto d
	}
	if ni != -1 {
		goto f
	}
	goto h
cs:
	jJ = *(*int32)(unsafe.Add(a, uint32(g)+92))
	if jJ == 2081 {
		goto aK
	}
	nc = m.T0[jJ].(func(*base.Module, int32, int32) int32)(m, g, k)
	a = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto d
	}
	if nc == -1 {
		goto h
	}
	goto f
cr:
	ki = *(*int64)(unsafe.Add(a, uint32(x-16)))
	m8 = *(*int32)(unsafe.Add(a, uint32(x-8)))
	m9 = *(*int32)(unsafe.Add(a, uint32(g)+84))
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = m9 - 1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = m8
	*(*int64)(unsafe.Add(a, uint32(k))) = ki
	jI = *(*int32)(unsafe.Add(a, uint32(g)+104))
	if jI == 0 {
		goto f
	}
	na = m.T0[jI].(func(*base.Module, int32, int32) int32)(m, g, k)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto d
	}
	if na == -1 {
		goto h
	}
	goto f
cq:
	jE = *(*int32)(unsafe.Add(a, uint32(g)+88))
	jF = *(*int32)(unsafe.Add(a, uint32(g)+84))
	if jE <= jF {
		goto hR
	}
	jG = 0
hS:
	if jG != 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = jF + 1
	jH = *(*int32)(unsafe.Add(a, uint32(g)+100))
	if jH == 0 {
		goto f
	}
	m6 = m.T0[jH].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	m7 = m.ExcPending
	if m7 != 0 {
		goto d
	}
	if m6 == -1 {
		goto h
	}
	goto f
cp:
	jD = x + -64
	mZ = *(*int32)(unsafe.Add(a, uint32(x-32)))
	m0 = *(*int32)(unsafe.Add(a, uint32(g)+112))
	m1 = m.T0[m0].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, jD, mZ, x)
	a = m.M
	m2 = m.ExcPending
	if m2 != 0 {
		goto d
	}
	if m1 == -1 {
		goto h
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(x-56)))
	m4 = *(*int32)(unsafe.Add(a, uint32(jD)))
	m5 = *(*int32)(unsafe.Add(a, uint32(x-60)))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = m5
	*(*int32)(unsafe.Add(a, uint32(k))) = m4
	fD = m3
	goto U
co:
	mS = *(*int32)(unsafe.Add(a, uint32(g)+108))
	mT = m.T0[mS].(func(*base.Module, int32, int32) int32)(m, g, k)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto d
	}
	if mT == -1 {
		goto h
	}
	mV = *(*int32)(unsafe.Add(a, uint32(x-32)))
	mW = *(*int32)(unsafe.Add(a, uint32(g)+112))
	mX = m.T0[mW].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, k, mV, x)
	a = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto d
	}
	if mX == -1 {
		goto h
	}
	goto f
cn:
	mP = *(*int32)(unsafe.Add(a, uint32(g)+64))
	jC = *(*int32)(unsafe.Add(a, uint32(g)+108))
	if mP&1&base.B2i32(jC == 2080) != 0 {
		goto aK
	}
	mQ = m.T0[jC].(func(*base.Module, int32, int32) int32)(m, g, k)
	a = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto d
	}
	if mQ == -1 {
		goto h
	}
	goto f
cm:
	kh = *(*int64)(unsafe.Add(a, uint32(x-16)))
	mL = *(*int32)(unsafe.Add(a, uint32(x-8)))
	mM = *(*int32)(unsafe.Add(a, uint32(g)+84))
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = mM - 1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = mL
	*(*int64)(unsafe.Add(a, uint32(k))) = kh
	jB = *(*int32)(unsafe.Add(a, uint32(g)+120))
	if jB == 0 {
		goto f
	}
	mN = m.T0[jB].(func(*base.Module, int32, int32) int32)(m, g, k)
	a = m.M
	mO = m.ExcPending
	if mO != 0 {
		goto d
	}
	if mN == -1 {
		goto h
	}
	goto f
cl:
	jx = *(*int32)(unsafe.Add(a, uint32(g)+88))
	jy = *(*int32)(unsafe.Add(a, uint32(g)+84))
	if jx <= jy {
		goto hT
	}
	jz = 0
hU:
	if jz != 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = jy + 1
	jA = *(*int32)(unsafe.Add(a, uint32(g)+116))
	if jA == 0 {
		goto f
	}
	mJ = m.T0[jA].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	mK = m.ExcPending
	if mK != 0 {
		goto d
	}
	if mJ == -1 {
		goto h
	}
	goto f
ck:
	ju = x - 16
	kf = *(*int64)(unsafe.Add(a, uint32(ju)))
	jv = x - 8
	mH = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = mH
	*(*int64)(unsafe.Add(a, uint32(k))) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(ju)))
	jw = *(*int32)(unsafe.Add(a, uint32(g)+80))
	mI = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(jw)+8)) = mI
	*(*int64)(unsafe.Add(a, uint32(jw))) = kg
	bW = bR
	bX = x
	bY = k
	bZ = dt
	b0 = aN
	b1 = jr
	b2 = bS
	goto D
hT:
	jz = jx
	goto hU
hR:
	jG = jE
	goto hS
aJ:
	nv = int32(*(*int8)(unsafe.Add(a, uint32(jP)+uint32(_consts[155]))))
	fH = g
	fI = bR
	fJ = jN
	fK = k
	fL = fF
	fM = nv
	fN = bS
	fO = fA
	fP = fB
	fQ = fC
	goto T
b7:
	bW = bT
	bX = bU
	bY = bV
	bZ = aO
	b0 = 0
	b1 = jS
	b2 = at
	goto D
b1:
	if uint32(dx) <= 266 {
		goto hV
	}
	j5 = 2
hW:
	Fn2922(m, j5, dy+3424)
	a = m.M
	nB = m.ExcPending
	if nB != 0 {
		goto d
	}
	goto b2
hV:
	nA = int32(*(*int8)(unsafe.Add(a, uint32(dx)+uint32(_consts[152]))))
	j5 = nA
	goto hW
b3:
	fT = j2 + (0-fS)<<4
	fU = j6
hX:
	nC = int32(*(*int8)(unsafe.Add(a, uint32(fU))))
	nD = int32(*(*int8)(unsafe.Add(a, uint32(nC)+uint32(_consts[145]))))
	Fn2922(m, nD, fT)
	a = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto d
	}
	j7 = fU - 1
	if j7 != b3 {
		fT = fT - 16
		fU = j7
		goto hX
	}
	goto b4
b5:
	Fn28045(m, b3)
	a = m.M
	goto b6
}
func Fn4228(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, o, b, p, c, q, r, s, h, t, i, u, j, k, d, v int32
	var w, l, f, g, x, y, n int32
	_ = x
	e = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	p = 25545976
	c = base.I32_rotl(l0, int32(29))
	q = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	if q&4 != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, _consts[157]))
	u = *(*int32)(unsafe.Add(a, _consts[158]))
	j = *(*int32)(unsafe.Add(a, uint32(i+(u|c)<<2)))
	if j == -1 {
		f = e
		goto a
	}
	k = j
e:
	d = k + i
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if v != c {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if w != 0 {
		goto b
	}
	g = d
c:
	if g == 0 {
		goto f
	}
	n = e
g:
	m.G0 = b + 16
	return n
a:
	g = f
	goto c
d:
	r = *(*int32)(unsafe.Add(a, _consts[159]))
	if uint32(c) < uint32(r) {
		goto h
	}
i:
	g = 0
	goto c
h:
	s = *(*int32)(unsafe.Add(a, _consts[157]))
	h = s + c<<4
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if t != 0 {
		f = h
		goto a
	}
	goto i
j:
	f = e
	goto a
b:
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l != -1 {
		k = l
		goto e
	}
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	x = Fn11307(m, p, c, b)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		n = (l1 + 7) & -8
		goto g
	}
	return 0
}
func Fn8024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z9 = Fn11789(m, e+2, 0)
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
	oN = 9100822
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
	oE = 23084304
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
	zG = Fn8026(m, dP)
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
	zC = *(*int32)(unsafe.Add(a, uint32(zB<<2)+uint32(_consts[160])))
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
	Fn8929(m, n6, 2, 8752495, g+128)
	a = m.M
	yW = m.ExcPending
	if yW != 0 {
		goto b
	}
	b = n6
	goto a
cf:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23161624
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
	yS = Fn11269(m, ar, 0, 1)
	a = m.M
	yT = m.ExcPending
	if yT != 0 {
		goto b
	}
	if yS != -1 {
		goto ce
	}
	Fn9443(m, ar)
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
	J = Fn9502(m, ai&-8+24)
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
	Fn8929(m, n3, 8192, 8910822, n3)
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
	fY = Fn28008(m, fX, 58, aq)
	a = m.M
	if fY == 0 {
		goto cq
	}
	ns = fY - e
	bu = ns - X - 4
	j = Fn9490(m, bu&-8+24)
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
	k = Fn9490(m, cT&-8+24)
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
	xM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(nw)>>3)&28)+uint32(_consts[161])))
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
	x4 = 25554684
	x5 = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, _consts[162])) = x5 + 1
	bv = Fn10044(m, j)
	a = m.M
	x6 = m.ExcPending
	if x6 != 0 {
		goto b
	}
	x7 = 25554684
	x8 = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, _consts[162])) = x8 - 1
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
	yb = *(*int32)(unsafe.Add(a, _consts[163]))
	nG = *(*int32)(unsafe.Add(a, uint32(yb+nF)))
	if nG != 0 {
		goto cC
	}
cD:
	yc = Fn9568(m, bv)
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
	yj = Fn28009(m, cW+16, k+16, nL)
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
	Fn8929(m, 0, 2, 8801804, g+112)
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
	Fn9443(m, j)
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
	Fn9443(m, k)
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
	d = Fn11784(m, dg+4, bY)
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
	qe = *(*int32)(unsafe.Add(a, _consts[164]))
	io = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(qe) <= uint32(int32(uint32(io-1)>>2)) {
		goto t
	}
	qf = *(*int32)(unsafe.Add(a, _consts[163]))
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
	Fn8929(m, j2, 2, 8845950, j2)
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
	Fn9443(m, d)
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
	Y = Fn9465(m)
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
	Fn10111(m, Y+24, bX)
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
	Fn8929(m, hR, 2, 8999113, hR)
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
	aP = Fn8026(m, e+2)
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
	ar = Fn11265(m, aP)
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
	bG = Fn9482(m, 4080)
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
	p7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ii)>>3)&28)+uint32(_consts[161])))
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
	qb = *(*int32)(unsafe.Add(a, _consts[165]))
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
	Fn9443(m, d)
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
	qF = Fn28009(m, b3+16, i+16, iG)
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
	qR = *(*int32)(unsafe.Add(a, _consts[164]))
	iR = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(qR) <= uint32(int32(uint32(iR-1)>>2)) {
		goto u
	}
	qS = *(*int32)(unsafe.Add(a, _consts[163]))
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
	Fn9443(m, i)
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
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(iq)+uint32(_consts[166]))))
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
	O = Fn9502(m, N&-8+24)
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
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(qk)+uint32(_consts[166]))))
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(ql)
	iv = 1
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(au+iv))))
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(qm)+uint32(_consts[166]))))
	*(*uint8)(unsafe.Add(a, uint32(at+iv))) = uint8(qn)
	iw = 2
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(au+iw))))
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(qo)+uint32(_consts[166]))))
	*(*uint8)(unsafe.Add(a, uint32(at+iw))) = uint8(qp)
	ix = 3
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(au+ix))))
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(qq)+uint32(_consts[166]))))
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
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(qi)+uint32(_consts[166]))))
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
	Fn9443(m, d)
	a = m.M
	qx = m.ExcPending
	if qx != 0 {
		goto b
	}
	b = dW
	goto a
dQ:
	qA = Fn11774(m, i)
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
	Fn9443(m, i)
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
	qJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(iL)>>3)&28)+uint32(_consts[161])))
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
	qN = *(*int32)(unsafe.Add(a, _consts[165]))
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
	Fn9443(m, d)
	a = m.M
	qM = m.ExcPending
	if qM != 0 {
		goto b
	}
	b = ea
	goto a
u:
	iT = *(*int32)(unsafe.Add(a, _consts[167]))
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
	q1 = Fn28009(m, b6+16, i+16, iX)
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
	Fn9443(m, i)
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
	q7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i2)>>3)&28)+uint32(_consts[161])))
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
	Fn9443(m, i)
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
	Fn9443(m, d)
	a = m.M
	rd = m.ExcPending
	if rd != 0 {
		goto b
	}
	b = ek
	goto a
d9:
	qW = Fn11774(m, i)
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
	re = 25554684
	rf = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, _consts[162])) = rf + 1
	i9 = Fn10043(m, d, i, 0)
	a = m.M
	rg = m.ExcPending
	if rg != 0 {
		goto b
	}
	rh = 25554684
	ri = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, _consts[162])) = ri - 1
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
	Fn9443(m, i)
	a = m.M
	rl = m.ExcPending
	if rl != 0 {
		goto b
	}
aP:
	rm = *(*int32)(unsafe.Add(a, _consts[168]))
	if rm != 0 {
		goto ei
	}
	if i9 != 0 {
		goto ej
	}
	aa = *(*int32)(unsafe.Add(a, _consts[169]))
	if aa == 0 {
		goto aQ
	}
	em = *(*int32)(unsafe.Add(a, _consts[154]))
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
	rr = *(*int32)(unsafe.Add(a, _consts[165]))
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
	Fn9443(m, d)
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
	aV = Fn9490(m, P&-8+24)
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
	ru = 25554684
	rv = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, uint32(g)+144)) = d
	rw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, _consts[162])) = rv + 1
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = jj
	if rw&64 != 0 {
		goto es
	}
	jm = 262
et:
	*(*int32)(unsafe.Add(a, uint32(g)+152)) = jm
	rx = Fn10036(m, 0, g+192, g+168, 1, g+144)
	a = m.M
	ry = m.ExcPending
	if ry != 0 {
		goto b
	}
	rz = 25554684
	rA = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, _consts[162])) = rA - 1
	Fn11805(m, g+168)
	a = m.M
	rB = m.ExcPending
	if rB != 0 {
		goto b
	}
	rC = *(*int32)(unsafe.Add(a, _consts[168]))
	if rC != 0 {
		goto eu
	}
	rH = 25554684
	rI = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, _consts[162])) = rI + 1
	es = Fn10044(m, d)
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
	rN = 25554684
	rO = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, _consts[162])) = rO - 1
	Fn11805(m, g+192)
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
	Fn9443(m, d)
	a = m.M
	rF = m.ExcPending
	if rF != 0 {
		goto b
	}
aT:
	Fn11805(m, g+192)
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
	Fn8929(m, 0, 2, 8594278, g+32)
	a = m.M
	rL = m.ExcPending
	if rL != 0 {
		goto b
	}
	rM = *(*int32)(unsafe.Add(a, _consts[165]))
	jo = rM
	goto ew
cS:
	rR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = rR
	aX = 0
	rS = Fn10008(m, aX, aX, 8896796, g+16)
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
	Fn9443(m, d)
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
	Fn8929(m, jD, 2, 8845950, jD)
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
	Fn11872(m, 2, 8595953, A)
	a = m.M
	si = m.ExcPending
	if si != 0 {
		goto b
	}
	sj = *(*int32)(unsafe.Add(a, _consts[165]))
	if l != sj {
		s = Q
		goto h
	}
	sk = Fn9574(m, l0, l)
	a = m.M
	sl = m.ExcPending
	if sl != 0 {
		goto b
	}
eK:
	sm = *(*int32)(unsafe.Add(a, _consts[170]))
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
	Fn9443(m, d)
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
	Fn11872(m, 2, 8461270, A+16)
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
	sp = *(*int32)(unsafe.Add(a, _consts[170]))
	if sn|sp != 0 {
		s = Q
		goto h
	}
	goto eL
eI:
	aw = Fn9504(m, t, 1, 24)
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
	r9 = Fn9574(m, l0, l)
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
	sf = Fn11300(m, sd, 8895853, 33, A+32)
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
	Fn7598(m, l0, d)
	a = m.M
	sr = m.ExcPending
	if sr != 0 {
		goto b
	}
	goto eN
cU:
	cd = 0
	Fn11872(m, 2, 8998831, cd)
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
	Fn9443(m, d)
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
	Fn11872(m, 2, 9269860, g)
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
	Fn9443(m, d)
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
	Fn9443(m, d)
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
	Fn9443(m, d)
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
	sV = Fn9574(m, l0, l)
	a = m.M
	sW = m.ExcPending
	if sW != 0 {
		goto b
	}
	if sV == -1 {
		goto e1
	}
	s0 = *(*int32)(unsafe.Add(a, _consts[170]))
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
	Fn9443(m, d)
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
	tZ = *(*int32)(unsafe.Add(a, _consts[165]))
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
	uu = Fn9502(m, k5)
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
	Fn9443(m, k8)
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
	lF = *(*int32)(unsafe.Add(a, _consts[171]))
	if lF == 0 {
		fo = w
		goto aY
	}
	bf = *(*int32)(unsafe.Add(a, _consts[172]))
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
	mk = *(*int32)(unsafe.Add(a, _consts[171]))
	if mk == 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, _consts[172]))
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
	Fn8929(m, 0, 2, 8752495, h+48)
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
	Fn9443(m, d)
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
	Fn9443(m, d)
	a = m.M
	s3 = m.ExcPending
	if s3 != 0 {
		goto b
	}
	b = eE
	goto a
e3:
	Fn7598(m, l0, d)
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
	ab = Fn11265(m, u)
	a = m.M
	s9 = m.ExcPending
	if s9 != 0 {
		goto b
	}
	if ab == 0 {
		z = R
		goto g
	}
	ta = Fn11269(m, ab, 0, 1)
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
	Fn8929(m, 0, 2, 8752495, h)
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
	a9 = Fn9482(m, 4088)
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
	Fn9443(m, ab)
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
	a8 = Fn9482(m, 4088)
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
	te = Fn8024(m, h+80, l1, l2, kd)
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
	Fn11805(m, h+80)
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
	Fn11805(m, h+80)
	a = m.M
	tg = m.ExcPending
	if tg != 0 {
		goto b
	}
	goto j
o:
	tD = Fn8024(m, a7, l1, l2, l3)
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
	tG = *(*int32)(unsafe.Add(a, _consts[170]))
	if tG == 0 {
		goto a5
	}
	goto j
v:
	tz = *(*int32)(unsafe.Add(a, uint32(h)+56))
	a6 = Fn11312(m, ab, tz)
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
	Fn8027(m, l3, a6)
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
	ay = Fn11297(m, ab, cl)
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
	Fn9443(m, ts)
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
	Fn9443(m, tw)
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
	Fn8027(m, l3, ay)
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
	tH = *(*int32)(unsafe.Add(a, _consts[170]))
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
	t0 = *(*int32)(unsafe.Add(a, _consts[22]))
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
	t6 = Fn28009(m, cu+16, ae+16, kT)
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
	t1 = Fn11774(m, ae)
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
	Fn9438(m, 1, 9229820, v+16)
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
	Fn9438(m, 1, 9229820, v)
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
	Fn9438(m, 1, 9229820, v+32)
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
	uf = Fn11269(m, f, kX, 1)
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
	um = Fn9506(m, k1+k2, cv<<(uint(k3)%32)|8, ul<<(uint(k3)%32)-k2)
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
	uj = Fn9497(m, k1+k0<<2, cv<<4|8)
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
	us = Fn9441(m, k5)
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
	Fn28045(m, k8)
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
	ld = *(*int32)(unsafe.Add(a, _consts[171]))
	if ld == 0 {
		goto e
	}
	fa = *(*int32)(unsafe.Add(a, _consts[172]))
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
	H = *(*int32)(unsafe.Add(a, _consts[172]))
	cz = 12
	bk = H + cz
	fp = *(*int32)(unsafe.Add(a, _consts[171]))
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
	bt = Fn9482(m, 4088)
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
	vE = Fn8024(m, h+56, l1, l2, mr)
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
	Fn11805(m, h+56)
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
	Fn11805(m, h+56)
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
	vS = Fn28009(m, cG+16, af+16, mv)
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
	mz = Fn8028(m, vX, h+56)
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
	bp = Fn11297(m, f, wn)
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
	Fn8027(m, l3, fN)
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
	Fn9443(m, wR)
	a = m.M
	wS = m.ExcPending
	if wS != 0 {
		goto b
	}
bl:
	wT = Fn8024(m, n, l1, l2, l3)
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
	w4 = Fn10110(m, D, n)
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
	xo = Fn11310(m, na, n, h+80)
	a = m.M
	xp = m.ExcPending
	if xp != 0 {
		goto b
	}
bm:
	if fC != 2 {
		goto h1
	}
	xr = *(*int32)(unsafe.Add(a, _consts[170]))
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
	Fn11805(m, h+56)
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
	Fn11647(m, h+56)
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
	vN = Fn11774(m, af)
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
	my = Fn8028(m, vU, h+56)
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
	Fn8027(m, l3, V)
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
	wb = Fn9858(m, wa, h+80, h+76, 0)
	a = m.M
	wc = m.ExcPending
	if wc != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = v9
	wd = *(*int32)(unsafe.Add(a, uint32(h)+76))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = wd
	Fn11872(m, 8192, 8911142, h+16)
	a = m.M
	we = m.ExcPending
	if we != 0 {
		goto b
	}
	wf = *(*int32)(unsafe.Add(a, _consts[168]))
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
	Fn9443(m, wi)
	a = m.M
	wj = m.ExcPending
	if wj != 0 {
		goto b
	}
	goto c
ia:
	vZ = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	v0 = *(*int32)(unsafe.Add(a, uint32(h)+56))
	v1 = Fn9858(m, v0, h+80, h+76, 0)
	a = m.M
	v2 = m.ExcPending
	if v2 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = vZ
	v3 = *(*int32)(unsafe.Add(a, uint32(h)+76))
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = v3
	Fn11878(m, 0, 8563256, h+32)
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
	Fn9443(m, v7)
	a = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		goto b
	}
	goto c
bp:
	wk = *(*int32)(unsafe.Add(a, uint32(h)+56))
	wl = Fn11292(m, f, wk, 25638056)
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
	wL = Fn11319(m, mW, y)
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
	wA = Fn11601(m, mN, y)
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
	wv = Fn11333(m, 25638692, wu)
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
	Fn10112(m, wI+24, br)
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
	Fn11809(m, n)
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
	Fn8027(m, l3, n)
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
	Fn11809(m, n)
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
	Fn8027(m, l3, n)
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
	Fn10111(m, xg+24, D)
	a = m.M
	xh = m.ExcPending
	if xh != 0 {
		goto b
	}
	goto bm
hZ:
	m8 = Fn9467(m)
	a = m.M
	xj = m.ExcPending
	if xj != 0 {
		goto b
	}
	xk = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(xk)+16)) = m8
	m9 = 0
	Fn11260(m, m8, 8, m9, m9)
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
	xs = *(*int32)(unsafe.Add(a, _consts[170]))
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
	Fn8929(m, nr, 2, 9236348, g+48)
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
	Fn9443(m, j)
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
	Fn9443(m, k)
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
	yA = 25554684
	yB = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, _consts[162])) = yB + 1
	yC = *(*int32)(unsafe.Add(a, uint32(ah)+24))
	yD = Fn10035(m, ah, yC)
	a = m.M
	yE = m.ExcPending
	if yE != 0 {
		goto b
	}
	yF = 25554684
	yG = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, _consts[162])) = yG - 1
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
	xP = *(*int32)(unsafe.Add(a, _consts[165]))
	xQ = Fn9574(m, l0, xP)
	a = m.M
	xR = m.ExcPending
	if xR != 0 {
		goto b
	}
	xS = *(*int32)(unsafe.Add(a, _consts[170]))
	if xS != 0 {
		goto n
	}
	Fn7598(m, l0, j)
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
	xZ = Fn11300(m, xX, 8802609, 26, g+192)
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
	Fn9443(m, j)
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
	Fn8929(m, 0, 2, 8881581, g - -64)
	a = m.M
	x9 = m.ExcPending
	if x9 != 0 {
		goto b
	}
	goto n
cB:
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = j
	Fn8929(m, 0, 2, 8691299, g+80)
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
	ye = Fn11774(m, k)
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
	Fn8929(m, 0, 2, 9032113, g+96)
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
	Fn9443(m, J)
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
	Fn9443(m, aj)
	a = m.M
	yN = m.ExcPending
	if yN != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bz
	b = c
	goto a
ck:
	Fn9443(m, aj)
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
	yX = Fn8024(m, g+192, l1, l2, n8)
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
	Fn11805(m, g+192)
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
	Fn11805(m, g+192)
	a = m.M
	yZ = m.ExcPending
	if yZ != 0 {
		goto b
	}
	goto p
q:
	zm = Fn8024(m, bB, l1, l2, l3)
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
	zp = *(*int32)(unsafe.Add(a, _consts[170]))
	if zp == 0 {
		goto bz
	}
	goto p
w:
	zi = *(*int32)(unsafe.Add(a, uint32(g)+168))
	bA = Fn11312(m, ar, zi)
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
	Fn8027(m, l3, bA)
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
	aJ = Fn11297(m, ar, c4)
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
	Fn9443(m, zb)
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
	Fn9443(m, zf)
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
	Fn8027(m, l3, aJ)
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
	zq = *(*int32)(unsafe.Add(a, _consts[170]))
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
	zw = Fn11784(m, ow, E)
	a = m.M
	zx = m.ExcPending
	if zx != 0 {
		goto b
	}
	c5 = zw
	goto al
cc:
	aK = Fn9504(m, E, 1, 24)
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
	zA = *(*int32)(unsafe.Add(a, _consts[154]))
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
func Fn20371(m *base.Module, l0 int32) int32 {
	a := m.M
	var ki, ao, kj, e, b, c, g, l, r, n, o, p, s, kk, kl, km int32
	var kn, fp, ko, kp, kq, fq, fr, kr, fs, aM, ks, kt, ku, ft, cY, cZ int32
	var ap, aN, kv, kw, kx, ky, kz, kA, fu, kB, kC, kD, kE, kF, kG, bq int32
	var kH, kI, kJ, W, kK, kL, kM, kN, kO, br, fv, aO, kP, bs, kQ, kR int32
	var kS, kT, fw, fx, kU, fy, fz, kV, kW, kX, fA, bt, aP, aq, kY, kZ int32
	var fB, c0, aQ, k0, k1, k2, k3, c1, k4, k5, c2, c3, fC, k6, k7, k8 int32
	var k9, c4, fD, fE, fF, la, c5, lb, lc, fG, ld, fH, fI, ar, d, as int32
	var aR, le, lf, lg, lh, li, lj, fJ, lk, ll, lm, ln, lo, lp, bu, lq int32
	var fK, lr, ls, lt, fL, lu, lv, lw, fM, lx, bv, fN, fO, ly, fP, lz int32
	var lA, lB, f, bw, aS, at, lC, lD, fQ, aT, au, lE, lF, fR, lG, lH int32
	var aU, lI, c6, fS, lJ, lK, fT, lL, lM, lN, bx, lO, aV, lP, by, lQ int32
	var lR, lS, lT, lU, lV, lW, lX, lY, lZ, l1, l2, l3, l4, l5, l6, l7 int32
	var fU, fV, l8, l9, fW, bz, fX, fY, fZ, ma, f0, bA, f1, f2, f3, f4 int32
	var f5, mb, mc, md, me, c7, mf, mg, c8, f6, aW, mh, bB, mi, mj, mk int32
	var ml, mm, av, mn, bC, mo, mp, f7, mq, mr, ms, mt, c9, mu, bD, mv int32
	var mw, mx, my, mz, mA, mB, da, mC, B, mD, db, bE, f8, f9, ga, dc int32
	var gb, dd, t, aX, gc, mE, mF, mG, gd, mH, mI, de, y, df, dg, dh int32
	var ge, gf, G, bF, di, gg, dj, gh, dk, mJ, dl, mK, bG, mL, dm, mM int32
	var gi, gj, gk, mN, dn, do, mO, mP, mQ, mR, gl, gm, mS, mT, mU, gn int32
	var gp, mV, mW, aw, dp, mX, aY, mY, gq, mZ, m0, m1, gr, m2, m3, m4 int32
	var m5, dq, gs, gt, m6, gu, dr, H, m7, aZ, gv, ad, gw, ds, bH, I int32
	var dt, a0, ae, a1, bI, z, af, m8, m9, na, gx, nb, nc, bJ, gy, nd int32
	var gz, bK, bL, a2, gA, ne, gB, gC, ax, bM, gD, nf, ng, du, gE, nh int32
	var gF, ni, dv, gG, bN, dw, gH, nj, nk, dx, a3, dy, gI, gJ, bO, gK int32
	var bP, bQ, nl, gL, nm, nn, no, dz, gM, gN, dA, gO, gP, dB, dC, gQ int32
	var np, gR, gS, dD, dE, bR, nq, nr, gT, bS, dF, gU, gV, ns, nt, dG int32
	var gW, ag, a4, gX, gY, dH, nu, gZ, nv, g0, dI, nw, dJ, nx, ny, g1 int32
	var g2, g3, nz, nA, dK, g4, dL, dM, nB, a5, g5, bT, bU, g6, g7, g8 int32
	var bV, bW, ah, nC, nD, dN, g9, ha, hb, nE, hc, hd, nF, he, nG, dO int32
	var hf, hg, nH, nI, nJ, nK, hh, hi, nL, hj, hk, J, Z, dP, bX, ay int32
	var dQ, nM, hl, hm, hn, ho, hp, dR, dS, dT, hq, nN, dU, bY, hr, bZ int32
	var hs, nO, nP, ht, hu, dV, hv, nQ, nR, hw, dW, nS, b0, dX, b1, hx int32
	var b2, hy, b3, hz, nT, nU, hA, hB, dY, a6, hC, nV, nW, hD, dZ, nX int32
	var nY, hE, hF, nZ, hG, v, a7, az, hH, hI, hJ, hK, n0, hL, hM, hN int32
	var hO, n1, hP, d0, hQ, n2, n3, n4, hR, b4, d1, b5, b6, b7, hS, hT int32
	var n5, n6, d2, hU, hV, d3, hW, hX, hY, hZ, n7, h0, h1, n8, n9, b8 int32
	var h2, h3, d4, h4, b9, ai, ca, d5, cb, h5, aA, a8, oa, ob, oc, od int32
	var oe, of, h6, og, oh, oi, oj, ok, ol, aa, om, on, h7, h8, oo, op int32
	var h9, d6, oq, u, cc, a9, aB, or, os, ia, ba, ib, ot, ou, ov, ow int32
	var d7, ox, oy, d8, ic, id, oz, oA, oB, oC, oD, oE, ie, d9, ig, ih int32
	var ii, cd, ij, ce, cf, oF, oG, ea, oH, oI, ik, oJ, oK, il, oL, oM int32
	var eb, im, in, ec, ed, io, oN, oO, ip, iq, ir, X, cg, aj, is, bb int32
	var oP, ch, oQ, it, iu, ee, iv, ef, ci, cj, bc, iw, oR, ck, oS, cl int32
	var oT, bd, oU, ix, iy, eg, iz, eh, ei, oV, cm, oW, iA, iB, oX, oY int32
	var oZ, o0, iC, o1, iD, o2, i, ej, cn, ek, iE, el, iF, o3, iG, o4 int32
	var o5, o6, o7, co, o8, o9, cp, cq, iH, Y, iI, em, cr, en, pa, eo int32
	var iJ, ep, iK, eq, pb, pc, iL, cs, be, iM, ct, pd, er, iN, ak, es int32
	var pe, pf, pg, ph, et, iO, pi, pj, pk, iP, pl, pm, iQ, pn, po, iR int32
	var pp, eu, ev, bf, iS, ew, iT, pq, iU, cu, ex, al, iV, iW, aC, iX int32
	var iY, ey, bg, pr, ps, pt, iZ, pu, pv, pw, C, i0, px, py, pz, bh int32
	var bi, ez, cv, pA, eA, eB, pB, pC, i1, i2, aD, eC, cw, i3, pD, i4 int32
	var i5, pE, pF, pG, i6, cx, i7, i8, eD, eE, i9, pH, eF, ja, eG, ab int32
	var pI, pJ, pK, pL, pM, pN, pO, pP, jb, jc, eH, pQ, pR, pS, eI, cy int32
	var aE, aF, cz, eJ, pT, jd, je, pU, jf, pV, jg, jh, pW, ji, jj, jk int32
	var aG, eK, pX, aH, jl, aI, jm, pY, jn, pZ, p0, jo, jp, p1, p2, jq int32
	var p3, jr, w, x, ac, js, h, p4, p5, eL, p6, bj, eM, p7, jt, ju int32
	var eN, cA, jv, eO, p8, p9, cB, bk, qa, qb, eP, qc, jw, cC, eQ, jx int32
	var qd, qe, eR, jy, aJ, eS, eT, jz, qf, cD, bl, qg, eU, jA, qh, qi int32
	var qj, qk, ql, qm, cE, cF, jB, cG, qn, qo, qp, qq, eV, qr, qs, qt int32
	var jC, qu, jD, qv, qw, qx, qy, qz, jE, jF, eW, jG, bm, cH, jH, qA int32
	var qB, qC, qD, qE, jI, qF, qG, qH, qI, qJ, jJ, jK, jL, qK, qL, qM int32
	var jM, qN, aK, qO, qP, qQ, qR, qS, jN, qT, qU, qV, qW, cI, qX, eX int32
	var jO, jP, qY, eY, jQ, qZ, q0, jR, q1, am, jS, eZ, e0, jT, e1, q2 int32
	var q3, q4, q5, e2, jU, jV, jW, q6, jX, e3, jY, e4, jZ, j, k, e5 int32
	var q7, q8, q9, ra, rb, rc, rd, re, rf, rg, cJ, cK, aL, cL, cM, cN int32
	var cO, cP, cQ, cR, cS, cT, cU, e6, j0, j1, bn, rh, cV, ri, rj, rk int32
	var j2, e7, j3, j4, bo, rl, cW, rm, rn, ro, j5, e8, e9, fa, fb, K int32
	var fc, fd, fe, ff, fg, fh, fi, rp, rq, rr, rs, rt, ru, j6, rv, rw int32
	var j7, rx, ry, rz, rA, rB, rC, rD, rE, rF, rG, rH, rI, rJ, rK, rL int32
	var rM, D, L, N, E, O, P, F, Q, R, S, T, rN, bp, rO, cX int32
	var rP, rQ, rR, rS, j8, rT, fj, fk, fl, fm, fn, j9, ka, kb, kc, kd int32
	var ke, U, V, q, rU, rV, rW, rX, rY, rZ, kf, r0, r1, kg, r2, r3 int32
	var r4, r5, r6, r7, r8, r9, sa, sb, sc, sd, se, sf, sg, sh int32
	var an, A, fo, kh int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = k4, mp, ms, mA, n3, ox, oQ, oT, oU, qi, rb, rd, rr, rt, rv, rB
	_, _, _, _, _, _, _, _ = rH, rJ, rW, rY, r0, r6, sc, se
	ki = m.G0
	ao = ki - 464
	m.G0 = ao
	kj = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	e = l0
	b = ao
	c = kj
	g = 0
	l = ao + 264
	r = l0 + 120
	n = ao + 404
	o = ao + 316
	p = ao + 240
	s = l0 + 72
aj:
	kk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 0 <= kk {
		goto q
	}
	kl = Fn20366(m, c)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	if kl == 0 {
		goto q
	}
	U = 0
	V = b
	q = g
c:
	if q == 0 {
		goto r
	}
	rU = *(*int32)(unsafe.Add(a, _consts[173]))
	if uint32(q) < uint32(rU) {
		goto s
	}
	rV = *(*int32)(unsafe.Add(a, _consts[174]))
	if uint32(rV) <= uint32(q) {
		goto s
	}
	rW = 25704872
	rX = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*int32)(unsafe.Add(a, uint32(q))) = rX
	*(*int32)(unsafe.Add(a, _consts[175])) = q
	rY = 25704420
	rZ = *(*int32)(unsafe.Add(a, _consts[176]))
	kf = 1
	*(*int32)(unsafe.Add(a, _consts[176])) = rZ - kf
	r0 = 25704876
	r1 = *(*int32)(unsafe.Add(a, _consts[177]))
	kg = r1 + kf
	*(*int32)(unsafe.Add(a, _consts[177])) = kg
	r2 = *(*int32)(unsafe.Add(a, _consts[178]))
	*(*int32)(unsafe.Add(a, _consts[179])) = base.B2i32(kg < r2)
r:
	m.G0 = V + 464
	return U
q:
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if kn == 0 {
		goto ak
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(e)+68)))
	if fr != 0 {
		c5 = fr
		goto t
	}
	kr = *(*int32)(unsafe.Add(a, uint32(e)+20))
	fs = *(*int32)(unsafe.Add(a, uint32(kr)+8))
	if fs != 0 {
		goto al
	}
am:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aN = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+28)))
	if kv&4 == cY {
		goto u
	}
	kw = *(*int32)(unsafe.Add(a, uint32(aN)+28))
	kx = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	if uint32(kw) < uint32(kx) {
		goto u
	}
	ky = *(*int32)(unsafe.Add(a, uint32(aN)+104))
	if ky == 0 {
		goto an
	}
	kz = Fn20013(m, ap)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	bq = kz
v:
	if bq != 0 {
		fE = bq
		goto w
	}
an:
	kH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kI = Fn20276(m, cZ, b+200, b+416, kH, 0)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = kI
	W = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn20393(m, c, W, b+224)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+17)))
	if kL != 0 {
		goto ao
	}
ap:
	br = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if br != 0 {
		goto aq
	}
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	fw = kT << 1
	if fw != 0 {
		goto ar
	}
as:
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	fy = kU << 2
	if fy != 0 {
		goto at
	}
au:
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	*(*uint8)(unsafe.Add(a, uint32(W)+12)) = uint8(kV)
	kW = *(*int32)(unsafe.Add(a, uint32(W)+56))
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(kW))))
	fA = kX & 247
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+24)))
	if kY&12 == 0 {
		goto x
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(aq)+40))
	fB = kZ - bt
	if fB == 0 {
		goto x
	}
	base.MemoryFill(m, bt+aP, int32(0), fB)
x:
	c0 = 0
	aQ = bt + aP
	*(*uint8)(unsafe.Add(a, uint32(aQ)+7)) = uint8(c0)
	*(*int32)(unsafe.Add(a, uint32(aQ)+1)) = c0
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(fA)
	k0 = *(*int32)(unsafe.Add(a, uint32(aq)+40))
	k1 = int32(uint32(k0) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aQ)+5)) = uint8(k1)
	k2 = *(*int32)(unsafe.Add(a, uint32(aq)+40))
	*(*uint8)(unsafe.Add(a, uint32(aQ)+6)) = uint8(k2)
	k3 = *(*int32)(unsafe.Add(a, uint32(aq)+40))
	c1 = bt + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = (k3 - c1) & 65535
	k4 = Fn20263(m, c, fA)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(c1)
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c1 + aP
	c2 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(c2)
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(c2)
	c3 = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(c3)
	fC = *(*int32)(unsafe.Add(a, uint32(aq)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aP + fC
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aP + k6
	k7 = fC - c3
	*(*uint16)(unsafe.Add(a, uint32(c)+26)) = uint16(k7)
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	fD = 8
	*(*int32)(unsafe.Add(a, uint32(k8+k9)+8)) = int32(uint32((c4^base.I32_rotr(c4, int32(16)))&-16711936)>>(uint(fD)%32)) ^ base.I32_rotr(c4, fD)
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+70)) = c2
	*(*uint8)(unsafe.Add(a, uint32(e)+68)) = uint8(c3)
	fj = e
	fk = W
	fl = c0
	fm = b
	fn = g
	j9 = l
	ka = r
	kb = n
	kc = o
	kd = p
	ke = s
av:
	*(*int32)(unsafe.Add(a, uint32(fj)+116)) = fk
	if fl == 0 {
		e = fj
		b = fm
		c = fk
		g = fn
		l = j9
		r = ka
		n = kb
		o = kc
		p = kd
		s = ke
		goto aj
	}
	U = fl
	V = fm
	q = fn
	goto c
a:
	return 0
t:
	lb = *(*int32)(unsafe.Add(a, uint32(c)+72))
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+32))
	if 2 <= lc {
		goto aw
	}
	fH = 1
	fI = base.I32_extend8_s(c5) - fH
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(s+fI<<(uint(fH)%32)))))
	d = *(*int32)(unsafe.Add(a, uint32(r+fI<<2)))
	as = *(*int32)(unsafe.Add(a, uint32(d)+72))
	aR = *(*int32)(unsafe.Add(a, uint32(as)+20))
	le = int32(*(*uint8)(unsafe.Add(a, uint32(as)+28)))
	if le&4 == 0 {
		goto y
	}
	lf = *(*int32)(unsafe.Add(a, uint32(aR)+28))
	lg = *(*int32)(unsafe.Add(a, uint32(as)+24))
	if uint32(lf) < uint32(lg) {
		goto y
	}
	lh = *(*int32)(unsafe.Add(a, uint32(aR)+104))
	if lh == 0 {
		goto ax
	}
	li = Fn20013(m, as)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	bu = li
z:
	if bu != 0 {
		D = e
		L = bu
		N = b
		E = c
		O = g
		P = l
		F = r
		Q = n
		R = o
		S = p
		T = s
		goto d
	}
ax:
	lq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if lq < 0 {
		goto ay
	}
az:
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if ls == 0 {
		goto e
	}
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if lt != 1 {
		goto e
	}
	fL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+28)))
	lu = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if fL != lu {
		goto e
	}
	lv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if lv == 1 {
		goto e
	}
	lw = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	if lw != ar {
		goto e
	}
	if fL == 0 {
		goto aA
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+52))
	fN = 0
	fO = Fn20276(m, bv, b+200, b+384, fN, fN)
	a = m.M
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	if fO != 0 {
		D = e
		L = fO
		N = b
		E = c
		O = g
		P = l
		F = r
		Q = n
		R = o
		S = p
		T = s
		goto d
	}
	fP = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fP
	lz = *(*int32)(unsafe.Add(a, uint32(c)+76))
	lA = m.T0[lz].(func(*base.Module, int32, int32) int32)(m, c, fP)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(lA)
	f = *(*int32)(unsafe.Add(a, uint32(b)+200))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+56))
	at = *(*int32)(unsafe.Add(a, uint32(f)+52))
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(at)+24)))
	if lC&12 == 0 {
		goto A
	}
	lD = *(*int32)(unsafe.Add(a, uint32(at)+40))
	fQ = lD - bw
	if fQ == 0 {
		goto A
	}
	base.MemoryFill(m, aS+bw, int32(0), fQ)
A:
	aT = aS + bw
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(aT)+7)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(aT)+1)) = au
	lE = 13
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(lE)
	lF = *(*int32)(unsafe.Add(a, uint32(at)+40))
	fR = 8
	lG = int32(uint32(lF) >> (uint(fR) % 32))
	*(*uint8)(unsafe.Add(a, uint32(aT)+5)) = uint8(lG)
	lH = *(*int32)(unsafe.Add(a, uint32(at)+40))
	*(*uint8)(unsafe.Add(a, uint32(aT)+6)) = uint8(lH)
	*(*uint8)(unsafe.Add(a, uint32(f)+10)) = uint8(au)
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = 14058
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = 14059
	lI = 257
	*(*uint16)(unsafe.Add(a, uint32(f)+1)) = uint16(lI)
	c6 = bw + fR
	*(*uint16)(unsafe.Add(a, uint32(f)+18)) = uint16(c6)
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = aS
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = aS + c6
	fS = *(*int32)(unsafe.Add(a, uint32(f)+52))
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(fS)+21)))
	*(*uint8)(unsafe.Add(a, uint32(f)+11)) = uint8(lJ)
	lK = *(*int32)(unsafe.Add(a, uint32(fS)+30))
	*(*int32)(unsafe.Add(a, uint32(f)+14)) = lK
	fT = *(*int32)(unsafe.Add(a, uint32(at)+36))
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = aS + fT
	lL = fT - aU
	*(*uint16)(unsafe.Add(a, uint32(f)+26)) = uint16(lL)
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(au)
	*(*uint16)(unsafe.Add(a, uint32(f)+24)) = uint16(au)
	lM = *(*int32)(unsafe.Add(a, uint32(at)+40))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = (lM - c6) & 65535
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 2147483647
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	lN = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = lN
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b + 352
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b + 320
	bx = Fn20394(m, b+224, au, aU, f)
	a = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = bx
	if bx != 0 {
		goto aB
	}
	lS = *(*int32)(unsafe.Add(a, uint32(bv)+40))
	lT = int32(*(*uint16)(unsafe.Add(a, uint32(f)+18)))
	lU = int32(*(*uint16)(unsafe.Add(a, uint32(b)+320)))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = lS - (lT + lU) - 2
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+17)))
	if lV == 0 {
		goto B
	}
	lW = *(*int32)(unsafe.Add(a, uint32(b)+384))
	lX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn20285(m, bv, lW, 5, lX, b+416)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	lZ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+320)))
	l1 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if uint32(lZ) <= uint32(l1) {
		goto B
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	Fn20287(m, f, f, l2, b+416)
	a = m.M
	l3 = m.ExcPending
	if l3 != 0 {
		goto a
	}
B:
	l4 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	l5 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	l6 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	l7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	fU = 1
	fV = l6 + l7<<(uint(fU)%32)
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(fV-2))))
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(fV-fU))))
	fW = l4 + l5&(l8<<8|l9)
	bz = 0
aC:
	fX = bz + fW
	fY = 1
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fX + fY
	fZ = bz + fY
	ma = int32(*(*int8)(unsafe.Add(a, uint32(fX))))
	if 0 <= ma {
		goto aD
	}
	if uint32(bz) < 8 {
		bz = fZ
		goto aC
	}
aD:
	f0 = fZ + fW
	bA = 4
aE:
	f1 = bA + f0
	f2 = f1 - 3
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = f2
	f3 = int32(*(*int8)(unsafe.Add(a, uint32(f1-4))))
	*(*uint8)(unsafe.Add(a, uint32(b+187+bA))) = uint8(f3)
	f4 = bA + 1
	if 0 <= f3 {
		goto aF
	}
	if uint32(f2) < uint32(f0+9) {
		bA = f4
		goto aE
	}
aF:
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if f5 == 0 {
		goto aG
	}
	c7 = f5
aH:
	mf = *(*int32)(unsafe.Add(a, uint32(d)+56))
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	f6 = 8
	*(*int32)(unsafe.Add(a, uint32(mf+mg)+8)) = int32(uint32((c8^base.I32_rotr(c8, int32(16)))&-16711936)>>(uint(f6)%32)) ^ base.I32_rotr(c8, f6)
	aW = *(*int32)(unsafe.Add(a, uint32(f)+72))
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+28)))
	if mh&32 != 0 {
		goto aI
	}
	Fn19977(m, aW)
	a = m.M
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	D = e
	L = c7
	N = b
	E = c
	O = g
	P = l
	F = r
	Q = n
	R = o
	S = p
	T = s
d:
	rN = 0
	*(*uint8)(unsafe.Add(a, uint32(E)+12)) = uint8(rN)
	bp = *(*int32)(unsafe.Add(a, uint32(E)+72))
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+28)))
	if rO&32 != 0 {
		goto aJ
	}
	Fn19977(m, bp)
	a = m.M
	rR = m.ExcPending
	if rR != 0 {
		goto a
	}
aK:
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(D)+68)))
	j8 = rS - 1
	*(*uint8)(unsafe.Add(a, uint32(D)+68)) = uint8(j8)
	rT = *(*int32)(unsafe.Add(a, uint32(F+base.I32_extend8_s(j8)<<2)))
	fj = D
	fk = rT
	fl = L
	fm = N
	fn = O
	j9 = P
	ka = F
	kb = Q
	kc = R
	kd = S
	ke = T
	goto av
ak:
	fp = 0
	ko = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kp = *(*int32)(unsafe.Add(a, uint32(e)+20))
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+40))
	if ko*3 <= kq<<1 {
		U = fp
		V = b
		q = g
		goto c
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+68)))
	if fq == 0 {
		U = fp
		V = b
		q = g
		goto c
	}
	c5 = fq
	goto t
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 82339
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 8646157
	fF = 11
	Fn19918(m, fF, 9006668, b+160)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	U = fF
	V = b
	q = g
	goto c
al:
	aM = fs
aM:
	if e == aM {
		goto C
	}
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if ks != 0 {
		goto C
	}
	kt = *(*int32)(unsafe.Add(a, uint32(aM)+116))
	ku = *(*int32)(unsafe.Add(a, uint32(e)+116))
	if kt == ku {
		goto aL
	}
C:
	ft = *(*int32)(unsafe.Add(a, uint32(aM)+24))
	if ft != 0 {
		aM = ft
		goto aM
	}
	goto am
w:
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = 0
	U = fE
	V = b
	q = g
	goto c
u:
	fu = *(*int32)(unsafe.Add(a, uint32(aN)+44))
	if fu != 0 {
		fE = fu
		goto w
	}
	kB = *(*int32)(unsafe.Add(a, uint32(aN)+156))
	kC = *(*int32)(unsafe.Add(a, uint32(aN)+168))
	if uint32(kC) < uint32(kB) {
		goto aN
	}
	kF = Fn20015(m, ap)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	bq = kF
	goto v
aN:
	kD = Fn20014(m, ap)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	bq = kD
	goto v
ao:
	kM = *(*int32)(unsafe.Add(a, uint32(b)+416))
	kN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn20285(m, cZ, kM, 5, kN, b+224)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	goto ap
aq:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = fv
	if W == fv {
		U = br
		V = b
		q = g
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(W)+72))
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+28)))
	if kP&32 != 0 {
		goto aO
	}
	Fn19977(m, aO)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	U = br
	V = b
	q = g
	goto c
aO:
	bs = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	kQ = *(*int32)(unsafe.Add(a, uint32(bs)+144))
	*(*int32)(unsafe.Add(a, uint32(bs)+144)) = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = kQ
	kR = *(*int32)(unsafe.Add(a, uint32(bs)+128))
	*(*int32)(unsafe.Add(a, uint32(bs)+128)) = kR - 1
	U = br
	V = b
	q = g
	goto c
ar:
	fx = 28
	base.MemoryCopy(m, W+fx, c+fx, fw)
	goto as
at:
	fz = 36
	base.MemoryCopy(m, W+fz, c+fz, fy)
	goto au
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 82399
	*(*int32)(unsafe.Add(a, uint32(b))) = 8646157
	fG = 11
	Fn19918(m, fG, 9006668, b)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	U = fG
	V = b
	q = g
	goto c
y:
	fJ = *(*int32)(unsafe.Add(a, uint32(aR)+44))
	if fJ != 0 {
		D = e
		L = fJ
		N = b
		E = c
		O = g
		P = l
		F = r
		Q = n
		R = o
		S = p
		T = s
		goto d
	}
	lk = *(*int32)(unsafe.Add(a, uint32(aR)+156))
	ll = *(*int32)(unsafe.Add(a, uint32(aR)+168))
	if uint32(ll) < uint32(lk) {
		goto aP
	}
	lo = Fn20015(m, as)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	bu = lo
	goto z
aP:
	lm = Fn20014(m, as)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	bu = lm
	goto z
ay:
	fK = Fn20366(m, d)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	if fK != 0 {
		D = e
		L = fK
		N = b
		E = c
		O = g
		P = l
		F = r
		Q = n
		R = o
		S = p
		T = s
		goto d
	}
	goto az
e:
	mm = *(*int32)(unsafe.Add(a, uint32(e)+20))
	av = *(*int32)(unsafe.Add(a, uint32(mm)+36))
	mn = *(*int32)(unsafe.Add(a, _consts[180]))
	if mn < av {
		goto D
	}
	bC = *(*int32)(unsafe.Add(a, _consts[175]))
	if bC == 0 {
		goto D
	}
	mo = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, _consts[175])) = mo
	mp = 25704876
	f7 = *(*int32)(unsafe.Add(a, _consts[177]))
	*(*int32)(unsafe.Add(a, _consts[177])) = f7 - 1
	mq = *(*int32)(unsafe.Add(a, _consts[178]))
	*(*int32)(unsafe.Add(a, _consts[179])) = base.B2i32(f7 <= mq)
	mr = *(*int32)(unsafe.Add(a, _consts[181]))
	if uint32(mr) < uint32(av) {
		goto aQ
	}
aR:
	ms = 25704420
	mt = *(*int32)(unsafe.Add(a, _consts[176]))
	c9 = mt + 1
	*(*int32)(unsafe.Add(a, _consts[176])) = c9
	mu = *(*int32)(unsafe.Add(a, _consts[182]))
	if uint32(c9) <= uint32(mu) {
		B = bC
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[182])) = c9
	B = bC
h:
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = db
	*(*uint8)(unsafe.Add(a, uint32(b)+312)) = uint8(db)
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 9223372032559808512
	if B == db {
		goto aS
	}
	bE = mD & 1
	f8 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	dc = f9 + ga
	if 2 <= uint32(dc) {
		goto aT
	}
	t = dc
	aX = 0
aU:
	gc = aX - ga + t
	if f9 == gc {
		goto aV
	}
	mF = int32(*(*uint16)(unsafe.Add(a, uint32(d)+26)))
	mG = *(*int32)(unsafe.Add(a, uint32(d)+64))
	gd = mG + gc<<1
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(gd))))
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(gd)+1)))
	de = f8 + mF&(mH<<8|mI)
aW:
	y = *(*int32)(unsafe.Add(a, uint32(d)+52))
	df = 1
	dg = t + df
	dh = *(*int32)(unsafe.Add(a, uint32(de)))
	ge = 8
	gf = aX - df
	G = t << 2
	bF = t
	di = (gf + t) << (uint(df) % 32)
	gg = 0
	dj = int32(uint32((dh^base.I32_rotr(dh, int32(16)))&-16711936)>>(uint(ge)%32)) ^ base.I32_rotr(dh, ge)
aX:
	gh = b + 448 + G
	dk = Fn20362(m, y, dj, gh, 0)
	a = m.M
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = dk
	if dk != 0 {
		e3 = dk
		jY = bF
		goto E
	}
	dl = *(*int32)(unsafe.Add(a, uint32(gh)))
	mK = *(*int32)(unsafe.Add(a, uint32(dl)+20))
	if 0 <= mK {
		goto F
	}
	bG = Fn20366(m, dl)
	a = m.M
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = bG
	if bG == 0 {
		goto F
	}
	dm = 0
	if G == dm {
		j = bG
		k = dm
		goto b
	}
	base.MemoryFill(m, b+448, int32(0), G)
	j = bG
	k = dm
b:
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if e5 == 0 {
		cJ = e
		cK = j
		aL = b
		cL = k
		cM = c
		cN = g
		cO = B
		cP = l
		cQ = r
		cR = n
		cS = o
		cT = p
		cU = s
		goto G
	}
	q7 = *(*int32)(unsafe.Add(a, _consts[183]))
	if q7 != 0 {
		goto aY
	}
aZ:
	rf = *(*int32)(unsafe.Add(a, _consts[184]))
	m.T0[rf].(func(*base.Module, int32))(m, e5)
	a = m.M
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
	cJ = e
	cK = j
	aL = b
	cL = k
	cM = c
	cN = g
	cO = B
	cP = l
	cQ = r
	cR = n
	cS = o
	cT = p
	cU = s
G:
	e6 = aL + 448
	j0 = t + 1
a0:
	j1 = *(*int32)(unsafe.Add(a, uint32(e6)))
	if j1 == 0 {
		goto H
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j1)+72))
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+28)))
	if rh&32 != 0 {
		goto a1
	}
	Fn19977(m, bn)
	a = m.M
	rk = m.ExcPending
	if rk != 0 {
		goto a
	}
H:
	j2 = j0 - 1
	if j2 != 0 {
		e6 = e6 + 4
		j0 = j2
		goto a0
	}
	if cL <= 0 {
		e8 = cJ
		e9 = cK
		fa = aL
		fb = cM
		K = cN
		fc = cO
		fd = cP
		fe = cQ
		ff = cR
		fg = cS
		fh = cT
		fi = cU
		goto I
	}
	e7 = aL + 416
	j3 = cL
a2:
	j4 = *(*int32)(unsafe.Add(a, uint32(e7)))
	if j4 == 0 {
		goto J
	}
	bo = *(*int32)(unsafe.Add(a, uint32(j4)+72))
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+28)))
	if rl&32 != 0 {
		goto a3
	}
	Fn19977(m, bo)
	a = m.M
	ro = m.ExcPending
	if ro != 0 {
		goto a
	}
J:
	j5 = j3 - 1
	if j5 != 0 {
		e7 = e7 + 4
		j3 = j5
		goto a2
	}
	e8 = cJ
	e9 = cK
	fa = aL
	fb = cM
	K = cN
	fc = cO
	fd = cP
	fe = cQ
	ff = cR
	fg = cS
	fh = cT
	fi = cU
I:
	if K == 0 {
		goto K
	}
	rp = *(*int32)(unsafe.Add(a, _consts[173]))
	if uint32(K) < uint32(rp) {
		goto L
	}
	rq = *(*int32)(unsafe.Add(a, _consts[174]))
	if uint32(rq) <= uint32(K) {
		goto L
	}
	rr = 25704872
	rs = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*int32)(unsafe.Add(a, uint32(K))) = rs
	*(*int32)(unsafe.Add(a, _consts[175])) = K
	rt = 25704420
	ru = *(*int32)(unsafe.Add(a, _consts[176]))
	j6 = 1
	*(*int32)(unsafe.Add(a, _consts[176])) = ru - j6
	rv = 25704876
	rw = *(*int32)(unsafe.Add(a, _consts[177]))
	j7 = rw + j6
	*(*int32)(unsafe.Add(a, _consts[177])) = j7
	rx = *(*int32)(unsafe.Add(a, _consts[178]))
	*(*int32)(unsafe.Add(a, _consts[179])) = base.B2i32(j7 < rx)
K:
	D = e8
	L = e9
	N = fa
	E = fb
	O = fc
	P = fd
	F = fe
	Q = ff
	R = fg
	S = fh
	T = fi
	goto d
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 81242
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 8646157
	fM = 11
	Fn19918(m, fM, 9006668, b+144)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	D = e
	L = fM
	N = b
	E = c
	O = g
	P = l
	F = r
	Q = n
	R = o
	S = p
	T = s
	goto d
a4:
	Fn19977(m, aV)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	D = e
	L = bx
	N = b
	E = c
	O = g
	P = l
	F = r
	Q = n
	R = o
	S = p
	T = s
	goto d
aB:
	aV = *(*int32)(unsafe.Add(a, uint32(f)+72))
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+28)))
	if lP&32 == 0 {
		goto a4
	}
	by = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	lQ = *(*int32)(unsafe.Add(a, uint32(by)+144))
	*(*int32)(unsafe.Add(a, uint32(by)+144)) = aV
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = lQ
	lR = *(*int32)(unsafe.Add(a, uint32(by)+128))
	*(*int32)(unsafe.Add(a, uint32(by)+128)) = lR - 1
	D = e
	L = bx
	N = b
	E = c
	O = g
	P = l
	F = r
	Q = n
	R = o
	S = p
	T = s
	goto d
aG:
	mb = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	mc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	md = Fn20372(m, d, mb, b+187, f4, 0, mc)
	a = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	c7 = md
	goto aH
aI:
	bB = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	mi = *(*int32)(unsafe.Add(a, uint32(bB)+144))
	*(*int32)(unsafe.Add(a, uint32(bB)+144)) = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+16)) = mi
	mj = *(*int32)(unsafe.Add(a, uint32(bB)+128))
	*(*int32)(unsafe.Add(a, uint32(bB)+128)) = mj - 1
	D = e
	L = c7
	N = b
	E = c
	O = g
	P = l
	F = r
	Q = n
	R = o
	S = p
	T = s
	goto d
D:
	bD = Fn19930(m, base.I64_extend_i32_s(av))
	a = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	if bD == 0 {
		goto a5
	}
	mw = *(*int32)(unsafe.Add(a, _consts[185]))
	mx = m.T0[mw].(func(*base.Module, int32) int32)(m, bD)
	a = m.M
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	mz = *(*int32)(unsafe.Add(a, _consts[181]))
	if uint32(mz) < uint32(av) {
		goto a6
	}
a7:
	mA = 25704424
	mB = *(*int32)(unsafe.Add(a, _consts[186]))
	da = mB + mx
	*(*int32)(unsafe.Add(a, _consts[186])) = da
	mC = *(*int32)(unsafe.Add(a, _consts[187]))
	if uint32(da) <= uint32(mC) {
		B = bD
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[187])) = da
	B = bD
	goto h
aQ:
	*(*int32)(unsafe.Add(a, _consts[181])) = av
	goto aR
a5:
	B = 0
	goto h
a6:
	*(*int32)(unsafe.Add(a, _consts[181])) = av
	goto a7
aS:
	e8 = e
	e9 = 7
	fa = b
	fb = c
	K = g
	fc = B
	fd = l
	fe = r
	ff = n
	fg = o
	fh = p
	fi = s
	goto I
aT:
	gb = 0
	if ar == gb {
		dd = gb
		goto M
	}
	if dc == ar {
		dd = ar + bE - 2
		goto M
	}
	dd = ar - 1
M:
	t = 2 - bE
	aX = dd
	goto aU
aV:
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	de = f8 + mE + 8
	goto aW
E:
	e4 = 0
	jZ = jY<<2 + 4
	if jZ == e4 {
		j = e3
		k = e4
		goto b
	}
	base.MemoryFill(m, b+448, int32(0), jZ)
	j = e3
	k = e4
	goto b
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = dj
	m6 = *(*int32)(unsafe.Add(a, uint32(y)+36))
	gu = gi + 7
	dr = gu & 2147483644
	H = Fn19930(m, base.I64_extend_i32_u(m6+dr*6))
	a = m.M
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = H
	if H == 0 {
		goto a9
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+448))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aZ
	gv = 2
	ad = H + dr<<(uint(gv)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ad
	gw = ad + dr<<1
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+8)))
	bH = ds << (uint(gv) % 32)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+2)))
	dt = 0
	a0 = dt
	ae = dt
	a1 = dt
ba:
	bI = a0 << 2
	z = *(*int32)(unsafe.Add(a, uint32(bI+(b+448))))
	af = *(*int32)(unsafe.Add(a, uint32(z)+56))
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	m9 = *(*int32)(unsafe.Add(a, uint32(aZ)+56))
	na = int32(*(*uint8)(unsafe.Add(a, uint32(m9))))
	if m8 != na {
		goto bb
	}
	nc = int32(*(*uint16)(unsafe.Add(a, uint32(z)+18)))
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(z)+26)))
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(z)+24)))
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(z)+12)))
	gz = (gy + nd) << 1
	if gz != 0 {
		goto bc
	}
bd:
	bK = nc + af
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(z)+12)))
	if bL == 0 {
		goto be
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(z)+28)))
	if uint32(a2) <= uint32(gy) {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 81690
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 8646157
	gA = 11
	Fn19918(m, gA, 9006668, b+112)
	a = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	j = gA
	k = 0
	goto b
F:
	mM = int32(*(*uint16)(unsafe.Add(a, uint32(dl)+24)))
	gi = gg + mM
	if G == 0 {
		goto a8
	}
	gj = bF + gf
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if gk == 0 {
		goto N
	}
	mN = int32(*(*uint16)(unsafe.Add(a, uint32(d)+28)))
	if gj != mN {
		goto N
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(G+n))) = dn
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	mO = *(*int32)(unsafe.Add(a, uint32(d)+76))
	mP = m.T0[mO].(func(*base.Module, int32, int32) int32)(m, d, dn)
	a = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	mR = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(mR)
	*(*int32)(unsafe.Add(a, uint32(G+o))) = mP
	gl = 8
	dq = 0
	gs = int32(uint32((do^base.I32_rotr(do, int32(16)))&-16711936)>>(uint(gl)%32)) ^ base.I32_rotr(do, gl)
bg:
	gt = bF - 1
	if dq == 0 {
		G = G - 4
		bF = gt
		di = di - 2
		gg = gi + 4
		dj = gs
		goto aX
	}
	e3 = dq
	jY = gt
	goto E
N:
	gm = G + n
	mS = *(*int32)(unsafe.Add(a, uint32(d)+56))
	mT = int32(*(*uint16)(unsafe.Add(a, uint32(d)+26)))
	mU = *(*int32)(unsafe.Add(a, uint32(d)+64))
	gn = 1
	gp = mU - gk<<(uint(gn)%32) + di
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(gp))))
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(gp+gn))))
	aw = mS + mT&(mV<<8|mW)
	*(*int32)(unsafe.Add(a, uint32(gm))) = aw
	dp = *(*int32)(unsafe.Add(a, uint32(aw)))
	mX = *(*int32)(unsafe.Add(a, uint32(d)+76))
	aY = m.T0[mX].(func(*base.Module, int32, int32) int32)(m, d, aw)
	a = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G+o))) = aY
	gq = 8
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+24)))
	if mZ&12 == 0 {
		goto O
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(y)+40))
	m1 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	gr = aw - m1
	if m0 < gr+aY {
		goto O
	}
	if aY != 0 {
		goto bh
	}
bi:
	m2 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(gm))) = B + (aw - m2)
O:
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	Fn20368(m, d, gj-m3, aY, b+460)
	a = m.M
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+460))
	dq = m5
	gs = base.I32_rotr(dp, gq) ^ int32(uint32((dp^base.I32_rotr(dp, int32(16)))&-16711936)>>(uint(gq)%32))
	goto bg
bh:
	base.MemoryCopy(m, gr+B, aw, aY)
	goto bi
a9:
	cJ = e
	cK = 7
	aL = b
	cL = 0
	cM = c
	cN = g
	cO = B
	cP = l
	cQ = r
	cR = n
	cS = o
	cT = p
	cU = s
	goto G
bj:
	nB = *(*int32)(unsafe.Add(a, uint32(y)+40))
	a5 = bH + nB - 12
	g5 = 0
	bT = g5
	bU = g5
bk:
	g6 = 2
	g7 = bT << (uint(g6) % 32)
	g8 = l + g7
	bV = bU << (uint(g6) % 32)
	bW = *(*int32)(unsafe.Add(a, uint32(bV+(b+352))))
	*(*int32)(unsafe.Add(a, uint32(g8))) = bW
	ah = *(*int32)(unsafe.Add(a, uint32(b+448+bV)))
	nC = *(*int32)(unsafe.Add(a, uint32(ah)+60))
	*(*int32)(unsafe.Add(a, uint32(g7+p))) = nC
	if bT != 0 {
		goto bl
	}
	dN = 0
bm:
	if I == 0 {
		goto bn
	}
	hc = dN
bo:
	hd = b + 320 + bV
	nF = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	he = a5 - nF
	*(*int32)(unsafe.Add(a, uint32(hd))) = he
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+12)))
	if nG != 0 {
		goto bp
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(b+384+bV))) = bW
	hj = 1
	if base.B2i32(bU == t) == 0 {
		bT = hc + hj
		bU = bU + hj
		goto bk
	}
	hk = H + gu<<2&-16
	J = *(*int32)(unsafe.Add(a, uint32(b)+224))
	Z = 0
	dP = dg
br:
	bX = Z << 2
	ay = bX + (b + 320)
	dQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if dQ <= a5 {
		goto bs
	}
	hl = 2
	hm = b + 384
	hn = hm + bX
	ho = Z + 1
	hp = ho << (uint(hl) % 32)
	dR = b + 320 + hp
	dS = dQ
	dT = dP
bt:
	if dT <= ho {
		goto bu
	}
	dU = dT
bv:
	bY = *(*int32)(unsafe.Add(a, uint32(hn)))
	hr = 1
	bZ = bY - hr
	hs = int32(*(*uint16)(unsafe.Add(a, uint32(ad+bZ<<(uint(hr)%32)))))
	if hs != 0 {
		goto bw
	}
	nO = Fn20395(m, b+224, bZ)
	a = m.M
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	ht = nO
bx:
	hu = ht + 2
	dV = dS - hu
	if I != 0 {
		dW = hu
		goto P
	}
	if J <= bY {
		dW = 0
		goto P
	}
	hv = int32(*(*uint16)(unsafe.Add(a, uint32(ad+bY<<1))))
	if hv != 0 {
		goto by
	}
	nQ = Fn20395(m, b+224, bY)
	a = m.M
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	hw = nQ
bz:
	dW = hw + 2
P:
	*(*int32)(unsafe.Add(a, uint32(hn))) = bZ
	nS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = nS + dW
	if a5 < dV {
		dS = dV
		dT = dU
		goto bt
	}
	b0 = bZ
	dX = dV
	b1 = dU
bA:
	*(*int32)(unsafe.Add(a, uint32(ay))) = dX
	if b0 < J {
		goto bB
	}
bC:
	v = Z + 1
bD:
	a7 = v - 1
	if v < 2 {
		goto Q
	}
	az = a7
bE:
	hH = 2
	hI = az << (uint(hH) % 32)
	hJ = b + 320
	hK = hI + hJ
	n0 = *(*int32)(unsafe.Add(a, uint32(hK)))
	hL = 1
	hM = az - hL
	hN = hM << (uint(hH) % 32)
	hO = hN + hJ
	n1 = *(*int32)(unsafe.Add(a, uint32(hO)))
	hP = b + 384 + hN
	d0 = *(*int32)(unsafe.Add(a, uint32(hP)))
	hQ = d0 - I
	n2 = int32(*(*uint16)(unsafe.Add(a, uint32(ad+hQ<<(uint(hL)%32)))))
	if n2 == 0 {
		goto bF
	}
bG:
	if az != a7 {
		goto bH
	}
	hR = 0
bI:
	b4 = d0
	d1 = hk + d0<<1
	b5 = n0
	b6 = n1
bJ:
	b7 = b4 - 1
	hS = d1 - 2
	hT = int32(*(*uint16)(unsafe.Add(a, uint32(hS))))
	if hT == 0 {
		goto bK
	}
	d2 = hT
bL:
	hU = int32(*(*uint16)(unsafe.Add(a, uint32(d1+(0-I<<1)))))
	if b5 == 0 {
		goto bM
	}
	if bE != 0 {
		goto R
	}
	hV = hU + b5 + 2
	if b6+hR-d2 < hV {
		goto R
	}
	d3 = hV
bN:
	*(*int32)(unsafe.Add(a, uint32(hP))) = b7
	hW = b6 - d2 - 2
	if 1 < b4 {
		b4 = b7
		d1 = hS
		b5 = d3
		b6 = hW
		goto bJ
	}
	hX = b7
	hY = hW
	hZ = d3
bO:
	*(*int32)(unsafe.Add(a, uint32(hO))) = hY
	*(*int32)(unsafe.Add(a, uint32(hK))) = hZ
	if az != 1 {
		goto bP
	}
	h0 = 0
bQ:
	if h0 < hX {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 81868
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8646157
	h1 = 11
	Fn19918(m, h1, 9006668, b - -64)
	a = m.M
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	j = h1
	k = 0
	goto b
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 81666
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 8646157
	gx = 11
	Fn19918(m, gx, 9006668, b+128)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	j = gx
	k = 0
	goto b
bc:
	base.MemoryFill(m, ad+ae<<1, int32(0), gz)
	goto bd
S:
	nq = int32(*(*uint16)(unsafe.Add(a, uint32(z)+18)))
	nr = int32(*(*uint16)(unsafe.Add(a, uint32(z)+24)))
	gT = af + nq + nr<<1
	if uint32(dE) < uint32(gT) {
		goto bS
	}
	ag = bR
bT:
	*(*int32)(unsafe.Add(a, uint32(b+352+bI))) = ag
	if uint32(t) <= uint32(a0) {
		goto bU
	}
	if I != 0 {
		goto bV
	}
	a4 = ad + ag<<1
	gX = *(*int32)(unsafe.Add(a, uint32(b+320+bI)))
	*(*uint16)(unsafe.Add(a, uint32(a4))) = uint16(gX)
	gY = a1 + gw
	dH = gX & 65535
	if dH != 0 {
		goto bW
	}
bX:
	gZ = gY + bH
	*(*int32)(unsafe.Add(a, uint32(H+ag<<2))) = gZ
	nv = int32(*(*uint16)(unsafe.Add(a, uint32(a4))))
	g0 = nv - bH
	*(*uint16)(unsafe.Add(a, uint32(a4))) = uint16(g0)
	dI = dH + a1
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if nw != 0 {
		goto bY
	}
	nz = *(*int32)(unsafe.Add(a, uint32(z)+56))
	nA = *(*int32)(unsafe.Add(a, uint32(nz)+8))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = nA
	dK = dI
T:
	g4 = ag + 1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = g4
	dL = g4
	dM = dK
U:
	if a0 != t {
		a0 = a0 + 1
		ae = dL
		a1 = dM
		goto ba
	}
	goto bj
be:
	dE = bK
	bR = ae
	goto S
j:
	dy = bL & 3
	if 4 <= uint32(bL) {
		goto bZ
	}
	dA = a3
	gO = 0
b0:
	gP = 2
	dB = H + dA<<(uint(gP)%32)
	dC = z + gO<<(uint(gP)%32) + 36
	gQ = dy
b1:
	np = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = np
	gR = 4
	gS = gQ - 1
	if gS != 0 {
		dB = dB + gR
		dC = dC + gR
		gQ = gS
		goto b1
	}
	dD = dA + dy
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dD
	dE = dx
	bR = dD
	goto S
V:
	gH = 2
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+1)))
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	*(*int32)(unsafe.Add(a, uint32(H+dw<<(uint(gH)%32)))) = af + (nj|nk<<8)&bJ
	dx = bN + gH
	a3 = dw + 1
	goto j
b3:
	gB = a2 & 65534
	gC = ae + gB
	ax = bK
	bM = H + ae<<2
	gD = gB
b4:
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(ax+1))))
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	du = 8
	*(*int32)(unsafe.Add(a, uint32(bM))) = af + (nf|ng<<(uint(du)%32))&bJ
	gE = 4
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(ax+3))))
	gF = 2
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(ax+gF))))
	*(*int32)(unsafe.Add(a, uint32(bM+gE))) = af + (nh|ni<<(uint(du)%32))&bJ
	dv = ax + gE
	gG = gD - gF
	if gG != 0 {
		ax = dv
		bM = bM + du
		gD = gG
		goto b4
	}
	if a2&1 == 0 {
		dx = dv
		a3 = gC
		goto j
	}
	bN = dv
	dw = gC
	goto V
bf:
	if a2 == 0 {
		goto b5
	}
	if a2 != 1 {
		goto b3
	}
	bN = bK
	dw = ae
	goto V
b5:
	dx = bK
	a3 = ae
	goto j
bZ:
	gI = 2
	gJ = 0
	bO = gJ
	gK = gJ
b6:
	bP = bO + (H + a3<<(uint(gI)%32))
	bQ = bO + z
	nl = *(*int32)(unsafe.Add(a, uint32(bQ+36)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = nl
	gL = 4
	nm = *(*int32)(unsafe.Add(a, uint32(bQ+40)))
	*(*int32)(unsafe.Add(a, uint32(bP+gL))) = nm
	nn = *(*int32)(unsafe.Add(a, uint32(bQ+44)))
	*(*int32)(unsafe.Add(a, uint32(bP+8))) = nn
	no = *(*int32)(unsafe.Add(a, uint32(bQ+48)))
	*(*int32)(unsafe.Add(a, uint32(bP+12))) = no
	dz = gK - gL
	gM = bO + 16
	if bL<<(uint(gI)%32)&1008 != gM {
		bO = gM
		gK = dz
		goto b6
	}
	gN = a3 - dz
	if dy == 0 {
		dD = gN
		goto b2
	}
	dA = gN
	gO = 0 - dz
	goto b0
bS:
	bS = dE
	dF = H + bR<<2
	gU = bR
b7:
	gV = 1
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(bS+gV))))
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	*(*int32)(unsafe.Add(a, uint32(dF))) = af + (ns|nt<<8)&bJ
	dG = gU + gV
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dG
	gW = bS + 2
	if uint32(gW) < uint32(gT) {
		bS = gW
		dF = dF + 4
		gU = dG
		goto b7
	}
	ag = dG
	goto bT
bU:
	dL = ag
	dM = a1
	goto U
bV:
	dL = ag
	dM = a1
	goto U
bW:
	nu = *(*int32)(unsafe.Add(a, uint32(b+408+bI)))
	base.MemoryCopy(m, gY, nu, dH)
	goto bX
bY:
	if 3 < uint32(g0&65535) {
		dK = dI
		goto T
	}
	dJ = dI
b8:
	nx = 0
	*(*uint8)(unsafe.Add(a, uint32(dJ+gw))) = uint8(nx)
	ny = int32(*(*uint16)(unsafe.Add(a, uint32(a4))))
	g1 = 1
	g2 = ny + g1
	*(*uint16)(unsafe.Add(a, uint32(a4))) = uint16(g2)
	g3 = dJ + g1
	if uint32(g2&65535) < 4 {
		dJ = g3
		goto b8
	}
	dK = g3
	goto T
bl:
	nD = *(*int32)(unsafe.Add(a, uint32(g8-4)))
	dN = bT - base.B2i32(bW == nD)
	goto bm
bn:
	g9 = 1
	ha = dN + g9
	hb = ha << 2
	nE = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(p+hb))) = nE
	*(*int32)(unsafe.Add(a, uint32(hb+l))) = bW + g9
	hc = ha
	goto bo
bp:
	dO = ah + 36
	hf = he
	hg = 0
b9:
	nH = *(*int32)(unsafe.Add(a, uint32(dO)))
	nI = *(*int32)(unsafe.Add(a, uint32(ah)+76))
	nJ = m.T0[nI].(func(*base.Module, int32, int32) int32)(m, ah, nH)
	a = m.M
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	hh = nJ + hf + 2
	*(*int32)(unsafe.Add(a, uint32(hd))) = hh
	hi = hg + 1
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+12)))
	if uint32(hi) < uint32(nL) {
		dO = dO + 4
		hf = hh
		hg = hi
		goto b9
	}
	goto bq
bs:
	nM = *(*int32)(unsafe.Add(a, uint32(b+384+bX)))
	b0 = nM
	dX = dQ
	b1 = dP
	goto bA
bu:
	if !(4 <= uint32(Z)) {
		*(*int32)(unsafe.Add(a, uint32(hp+hm))) = J
		*(*int32)(unsafe.Add(a, uint32(dR))) = 0
		dU = Z + hl
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 81791
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 8646157
	hq = 11
	Fn19918(m, hq, 9006668, b+96)
	a = m.M
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	j = hq
	k = 0
	goto b
bw:
	ht = hs
	goto bx
by:
	hw = hv
	goto bz
ca:
	if Z != 0 {
		goto cb
	}
	hE = 0
cc:
	if b2 <= hE {
		goto cd
	}
	hG = Z + 1
	if hG < b1 {
		Z = hG
		dP = b1
		goto br
	}
	v = b1
	goto bD
bB:
	hx = b + 384 + bX
	b2 = b0
	hy = dX
	b3 = hk + b0<<1
ce:
	hz = int32(*(*uint16)(unsafe.Add(a, uint32(b3))))
	if hz != 0 {
		goto cf
	}
	nT = Fn20395(m, b+224, b2)
	a = m.M
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	hA = nT
cg:
	hB = hA + 2
	dY = hB + hy
	if a5 < dY {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dY
	a6 = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(hx))) = a6
	if I != 0 {
		dZ = hB
		goto W
	}
	if J <= a6 {
		dZ = 0
		goto W
	}
	hC = int32(*(*uint16)(unsafe.Add(a, uint32(b3+2))))
	if hC != 0 {
		goto ch
	}
	nV = Fn20395(m, b+224, a6)
	a = m.M
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	hD = nV
ci:
	dZ = hD + 2
W:
	nX = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = nX - dZ
	if a6 != J {
		b2 = a6
		hy = dY
		b3 = b3 + 2
		goto ce
	}
	goto bC
cf:
	hA = hz
	goto cg
ch:
	hD = hC
	goto ci
cb:
	nY = *(*int32)(unsafe.Add(a, uint32(hx-4)))
	hE = nY
	goto cc
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 81824
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8646157
	hF = 11
	Fn19918(m, hF, 9006668, b+80)
	a = m.M
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	j = hF
	k = 0
	goto b
Q:
	n9 = *(*int32)(unsafe.Add(a, uint32(aZ)+56))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(n9))))
	if v <= 0 {
		goto cj
	}
	h3 = 8
	d4 = b8 & h3
	if d4 != 0 {
		goto ck
	}
	h4 = 12
cl:
	b9 = b + 448
	ai = 0
	ca = b + 416
	d5 = b + 352
cm:
	if uint32(ai) <= uint32(t) {
		goto cn
	}
	op = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if bE != 0 {
		goto co
	}
	h9 = op
cp:
	d6 = Fn20276(m, y, b+200, b+316, h9, 0)
	a = m.M
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = d6
	if d6 != 0 {
		j = d6
		k = ai
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+200))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	a9 = *(*int32)(unsafe.Add(a, uint32(u)+56))
	aB = *(*int32)(unsafe.Add(a, uint32(u)+52))
	or = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+24)))
	if or&12 == 0 {
		goto X
	}
	os = *(*int32)(unsafe.Add(a, uint32(aB)+40))
	ia = os - cc
	if ia == 0 {
		goto X
	}
	base.MemoryFill(m, a9+cc, int32(0), ia)
X:
	ba = a9 + cc
	ib = 0
	*(*uint8)(unsafe.Add(a, uint32(ba)+7)) = uint8(ib)
	*(*int32)(unsafe.Add(a, uint32(ba)+1)) = ib
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(b8)
	ot = *(*int32)(unsafe.Add(a, uint32(aB)+40))
	ou = int32(uint32(ot) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(ba)+5)) = uint8(ou)
	ov = *(*int32)(unsafe.Add(a, uint32(aB)+40))
	*(*uint8)(unsafe.Add(a, uint32(ba)+6)) = uint8(ov)
	ow = *(*int32)(unsafe.Add(a, uint32(aB)+40))
	d7 = cc + h4
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = (ow - d7) & 65535
	ox = Fn20263(m, u, b8)
	a = m.M
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(u)+18)) = uint16(d7)
	*(*int32)(unsafe.Add(a, uint32(u)+64)) = a9 + d7
	d8 = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+12)) = uint8(d8)
	*(*uint16)(unsafe.Add(a, uint32(u)+24)) = uint16(d8)
	ic = 1
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ic)
	*(*int32)(unsafe.Add(a, uint32(ca))) = u
	*(*int32)(unsafe.Add(a, uint32(d5))) = J
	id = *(*int32)(unsafe.Add(a, uint32(aB)+36))
	*(*int32)(unsafe.Add(a, uint32(u)+60)) = a9 + id
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(u)+10)))
	*(*int32)(unsafe.Add(a, uint32(u)+68)) = a9 + oz
	oA = id - ic
	*(*uint16)(unsafe.Add(a, uint32(u)+26)) = uint16(oA)
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	if oB == d8 {
		goto k
	}
	oC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	oD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn20285(m, y, oC, 5, oD, b+460)
	a = m.M
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	ie = *(*int32)(unsafe.Add(a, uint32(b)+460))
	if ie == 0 {
		goto k
	}
	jX = ie
cq:
	j = jX
	k = ai + 1
	goto b
bF:
	n3 = Fn20395(m, b+224, hQ)
	a = m.M
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	goto bG
bH:
	hR = -2
	goto bI
cr:
	hX = b4
	hY = b6
	hZ = b5
	goto bO
bK:
	n5 = Fn20395(m, b+224, b7)
	a = m.M
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	d2 = n5
	goto bL
R:
	goto cr
bM:
	d3 = hU + 2
	goto bN
bP:
	n7 = *(*int32)(unsafe.Add(a, uint32(b+hI+376)))
	h0 = n7
	goto bQ
bR:
	if az < 2 {
		goto Q
	}
	az = hM
	goto bE
l:
	iE = *(*int32)(unsafe.Add(a, uint32(b+416+cn<<2)))
	el = *(*int32)(unsafe.Add(a, uint32(iE)+4))
	iF = 8
	*(*int32)(unsafe.Add(a, uint32(de))) = int32(uint32((el^base.I32_rotr(el, int32(16)))&-16711936)>>(uint(iF)%32)) ^ base.I32_rotr(el, iF)
	if ek != 0 {
		goto Y
	}
	if i == dg {
		goto Y
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(iE)+56))
	if dg < i {
		goto cs
	}
	iG = b + 448
ct:
	o4 = *(*int32)(unsafe.Add(a, uint32(t<<2+iG)))
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+56))
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+8))
	*(*int32)(unsafe.Add(a, uint32(o3)+8)) = o6
Y:
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	if o7 == 0 {
		ew = J
		goto Z
	}
	if J <= 0 {
		ew = J
		goto Z
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+416))
	o8 = int32(*(*uint16)(unsafe.Add(a, uint32(co)+24)))
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(co)+12)))
	cp = 0
	cq = cp
	iH = co
	Y = cp
	iI = co
	em = o8 + o9
	cr = cp
	en = J
cu:
	pa = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if Y == em {
		goto cv
	}
	cs = cq
	be = iH
	iM = em
cw:
	ct = *(*int32)(unsafe.Add(a, uint32(pa+Y<<2)))
	pd = *(*int32)(unsafe.Add(a, uint32(b+384+cr<<2)))
	if pd == Y {
		goto cx
	}
	ak = iI
	es = cr
cy:
	if i <= cs {
		goto m
	}
	pe = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	pf = *(*int32)(unsafe.Add(a, uint32(b+288+cs<<2)))
	if pe != pf {
		goto m
	}
	pg = *(*int32)(unsafe.Add(a, uint32(be)+56))
	if uint32(ct) < uint32(pg) {
		goto m
	}
	ph = *(*int32)(unsafe.Add(a, uint32(be)+60))
	if uint32(ct) < uint32(ph) {
		eu = ak
		ev = es
		bf = en
		goto aa
	}
m:
	if ds == 0 {
		goto cz
	}
cA:
	pk = *(*int32)(unsafe.Add(a, uint32(b)+236))
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(pk+Y<<1))))
	if iP != 0 {
		goto cB
	}
	pl = Fn20395(m, b+224, Y)
	a = m.M
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	iQ = pl
cC:
	pn = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+16)))
	if uint32(pn) < uint32(iQ) {
		goto cD
	}
cE:
	iR = *(*int32)(unsafe.Add(a, uint32(b)+460))
	if iR != 0 {
		j = iR
		k = i
		goto b
	}
	pp = *(*int32)(unsafe.Add(a, uint32(b)+224))
	eu = ak
	ev = es
	bf = pp
aa:
	iS = Y + 1
	if iS < bf {
		cq = cs
		iH = be
		Y = iS
		iI = eu
		em = iM
		cr = ev
		en = bf
		goto cu
	}
	ew = bf
Z:
	if ej == 0 {
		goto ab
	}
	iT = 0
	pq = *(*int32)(unsafe.Add(a, uint32(b)+236))
	iU = *(*int32)(unsafe.Add(a, uint32(b)+232))
	cu = iT
	ex = iT
cF:
	al = ex + B
	iV = 2
	iW = cu << (uint(iV) % 32)
	aC = *(*int32)(unsafe.Add(a, uint32(iW+(b+384))))
	iX = int32(*(*uint16)(unsafe.Add(a, uint32(pq+aC<<1))))
	iY = iX + bH
	ey = *(*int32)(unsafe.Add(a, uint32(iU+aC<<(uint(iV)%32))))
	bg = *(*int32)(unsafe.Add(a, uint32(b+416+iW)))
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+8)))
	if pr == 0 {
		goto cG
	}
	if I != 0 {
		goto cH
	}
	jc = 4
	eH = ey - jc
	if iX != jc {
		cy = aC
		aE = eH
		aF = iY
		cz = al
		goto n
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(d)+76))
	pR = m.T0[pQ].(func(*base.Module, int32, int32) int32)(m, d, eH)
	a = m.M
	pS = m.ExcPending
	if pS != 0 {
		goto a
	}
	cy = aC
	aE = eH
	aF = pR
	cz = al
n:
	eJ = l
cI:
	pT = *(*int32)(unsafe.Add(a, uint32(eJ)))
	jd = eJ + 4
	if pT <= cy {
		eJ = jd
		goto cI
	}
	je = *(*int32)(unsafe.Add(a, uint32(jd-28)))
	if base.B2i32(uint32(aE) < uint32(je))&base.B2i32(uint32(je) < uint32(aE+aF)) == 0 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 82107
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8646157
	jh = 11
	Fn19918(m, jh, 9006668, b+16)
	a = m.M
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	j = jh
	k = i
	goto b
cj:
	h2 = 0
	i = h2
	ej = h2
	cn = -1
	ek = b8 & 8
	goto l
ck:
	h4 = h3
	goto cl
cK:
	ih = v & 3
	ii = 0
	if 4 <= uint32(v) {
		goto cL
	}
	im = ii
cM:
	in = im << 2
	ec = in + (b + 416)
	ed = b + 288 + in
	io = ih
cN:
	oN = *(*int32)(unsafe.Add(a, uint32(ec)))
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+4))
	*(*int32)(unsafe.Add(a, uint32(ed))) = oO
	ip = 4
	iq = io - 1
	if iq != 0 {
		ec = ec + ip
		ed = ed + ip
		io = iq
		goto cN
	}
cO:
	ir = 1
	if v == ir {
		goto cP
	}
	X = 0
cQ:
	cg = *(*int32)(unsafe.Add(a, uint32(b+416+X<<2)))
	aj = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	is = 1
	bb = X + is
	if (a7-X)&is != 0 {
		goto cR
	}
	ee = bb
	iv = aj
	ef = X
cS:
	if X != v-2 {
		goto cT
	}
	eh = ef
cU:
	if eh != X {
		goto cV
	}
cW:
	if bb != a7 {
		X = bb
		goto cQ
	}
	i = v
	ej = 1
	cn = a7
	ek = d4
	goto l
k:
	d9 = 4
	ig = ai + 1
	if v != ig {
		b9 = b9 + d9
		ai = ig
		ca = ca + d9
		d5 = d5 + d9
		goto cm
	}
	goto cK
ac:
	if aa != 0 {
		jX = aa
		goto cq
	}
	goto k
cn:
	cb = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb
	h5 = 0
	*(*int32)(unsafe.Add(a, uint32(b9))) = h5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cb
	aA = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	a8 = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+28)))
	if oa&4 == h5 {
		goto ad
	}
	ob = *(*int32)(unsafe.Add(a, uint32(a8)+28))
	oc = *(*int32)(unsafe.Add(a, uint32(aA)+24))
	if uint32(ob) < uint32(oc) {
		goto ad
	}
	od = *(*int32)(unsafe.Add(a, uint32(a8)+104))
	if od == 0 {
		goto cX
	}
	oe = Fn20013(m, aA)
	a = m.M
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	aa = oe
i:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = aa
	om = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	on = *(*int32)(unsafe.Add(a, uint32(om)+32))
	if ai == ar-aX {
		goto cY
	}
	h7 = 1
cZ:
	if on == h7 {
		goto ac
	}
	if aa != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 81901
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8646157
	h8 = 11
	Fn19918(m, h8, 9006668, b+48)
	a = m.M
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	j = h8
	k = ai + 1
	goto b
ad:
	h6 = *(*int32)(unsafe.Add(a, uint32(a8)+44))
	if h6 != 0 {
		aa = h6
		goto i
	}
	og = *(*int32)(unsafe.Add(a, uint32(a8)+156))
	oh = *(*int32)(unsafe.Add(a, uint32(a8)+168))
	if uint32(oh) < uint32(og) {
		goto c0
	}
	ok = Fn20015(m, aA)
	a = m.M
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	aa = ok
	goto i
cX:
	aa = 0
	goto i
c0:
	oi = Fn20014(m, aA)
	a = m.M
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	aa = oi
	goto i
cY:
	h7 = 2
	goto cZ
co:
	h9 = 1
	goto cp
cL:
	cd = 0
	ij = ii
c1:
	ce = b + 288 + cd
	cf = b + 416 + cd
	oF = *(*int32)(unsafe.Add(a, uint32(cf)))
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+4))
	*(*int32)(unsafe.Add(a, uint32(ce))) = oG
	ea = 4
	oH = *(*int32)(unsafe.Add(a, uint32(cf+ea)))
	oI = *(*int32)(unsafe.Add(a, uint32(oH)+4))
	*(*int32)(unsafe.Add(a, uint32(ce+ea))) = oI
	ik = 8
	oJ = *(*int32)(unsafe.Add(a, uint32(cf+ik)))
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)+4))
	*(*int32)(unsafe.Add(a, uint32(ce+ik))) = oK
	il = 12
	oL = *(*int32)(unsafe.Add(a, uint32(cf+il)))
	oM = *(*int32)(unsafe.Add(a, uint32(oL)+4))
	*(*int32)(unsafe.Add(a, uint32(ce+il))) = oM
	eb = ij + ea
	if v&2147483644 != eb {
		cd = cd + 16
		ij = eb
		goto c1
	}
	if ih == 0 {
		goto cO
	}
	im = eb
	goto cM
cP:
	i = ir
	ej = 0
	cn = 0
	ek = d4
	goto l
cR:
	oP = *(*int32)(unsafe.Add(a, uint32(b+416+bb<<2)))
	ch = *(*int32)(unsafe.Add(a, uint32(oP)+4))
	oQ = base.B2i32(uint32(ch) < uint32(aj))
	if uint32(ch) < uint32(aj) {
		goto c2
	}
	it = aj
c3:
	if uint32(ch) < uint32(aj) {
		goto c4
	}
	iu = X
c5:
	ee = X + 2
	iv = it
	ef = iu
	goto cS
c2:
	it = ch
	goto c3
c4:
	iu = bb
	goto c5
cT:
	ci = ee
	cj = b + 416 + ee<<2
	bc = iv
	iw = ef
c6:
	oR = *(*int32)(unsafe.Add(a, uint32(cj+4)))
	ck = *(*int32)(unsafe.Add(a, uint32(oR)+4))
	oS = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(oS)+4))
	oT = base.B2i32(uint32(cl) < uint32(bc))
	if uint32(cl) < uint32(bc) {
		goto c7
	}
	bd = bc
c8:
	oU = base.B2i32(uint32(ck) < uint32(bd))
	if uint32(ck) < uint32(bd) {
		goto c9
	}
	ix = bd
da:
	if uint32(cl) < uint32(bc) {
		goto db
	}
	iy = iw
dc:
	if uint32(ck) < uint32(bd) {
		goto dd
	}
	eg = iy
de:
	iz = ci + 2
	if iz != v {
		ci = iz
		cj = cj + 8
		bc = ix
		iw = eg
		goto c6
	}
	eh = eg
	goto cU
c7:
	bd = cl
	goto c8
c9:
	ix = ck
	goto da
db:
	iy = ci
	goto dc
dd:
	eg = ci + 1
	goto de
cV:
	ei = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	oV = int32(*(*uint16)(unsafe.Add(a, uint32(ei)+28)))
	cm = *(*int32)(unsafe.Add(a, uint32(b+416+eh<<2)))
	oW = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	iA = int32(*(*uint16)(unsafe.Add(a, uint32(oW)+28)))
	*(*uint16)(unsafe.Add(a, uint32(ei)+28)) = uint16(iA)
	iB = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	oX = *(*int32)(unsafe.Add(a, _consts[188]))
	oY = *(*int32)(unsafe.Add(a, uint32(y)+36))
	oZ = base.I32_div_u_s(oX, oY)
	Fn20283(m, ei, oZ+1)
	a = m.M
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	iC = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	*(*uint16)(unsafe.Add(a, uint32(iC)+28)) = uint16(oV)
	Fn20283(m, iC, aj)
	a = m.M
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	iD = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	*(*uint16)(unsafe.Add(a, uint32(iD)+28)) = uint16(iA)
	Fn20283(m, iD, iB)
	a = m.M
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = iB
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = aj
	goto cW
cs:
	iG = b + 416
	goto ct
cv:
	eo = cq<<2 + 4
	iJ = cq
df:
	ep = iJ + 1
	if ep < i {
		goto dg
	}
	iK = b + 448
dh:
	eq = *(*int32)(unsafe.Add(a, uint32(iK+eo)))
	pb = int32(*(*uint16)(unsafe.Add(a, uint32(eq)+24)))
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(eq)+12)))
	iL = Y + base.B2i32(I == cp) + pb + pc
	if Y == iL {
		eo = eo + 4
		iJ = ep
		goto df
	}
	cs = ep
	be = eq
	iM = iL
	goto cw
dg:
	iK = b + 416
	goto dh
cx:
	er = cr + 1
	iN = *(*int32)(unsafe.Add(a, uint32(b+416+er<<2)))
	if I == 0 {
		eu = iN
		ev = er
		bf = en
		goto aa
	}
	ak = iN
	es = er
	goto cy
cz:
	et = *(*int32)(unsafe.Add(a, uint32(ct)))
	iO = 8
	pi = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	Fn20285(m, y, int32(uint32((et^base.I32_rotr(et, int32(16)))&-16711936)>>(uint(iO)%32))^base.I32_rotr(et, iO), 5, pi, b+460)
	a = m.M
	pj = m.ExcPending
	if pj != 0 {
		goto a
	}
	goto cA
cB:
	iQ = iP
	goto cC
cD:
	Fn20287(m, ak, be, ct, b+460)
	a = m.M
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	goto cE
ab:
	ji = 1 - i
	if ji < i {
		goto di
	}
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 0
	if c5 != 1 {
		goto o
	}
	qN = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	if qN != 0 {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+416))
	qO = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if qO < qP {
		goto o
	}
	qQ = Fn20370(m, aK, -1)
	a = m.M
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = qQ
	Fn20393(m, aK, d, b+460)
	a = m.M
	qS = m.ExcPending
	if qS != 0 {
		goto a
	}
	jN = *(*int32)(unsafe.Add(a, uint32(b)+460))
	if jN != 0 {
		am = jN
		goto f
	}
	qT = *(*int32)(unsafe.Add(a, uint32(aK)+52))
	qU = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	qV = Fn20331(m, qT, aK, qU)
	a = m.M
	qW = m.ExcPending
	if qW != 0 {
		goto a
	}
	am = qV
f:
	if t < i {
		j = am
		k = i
		goto b
	}
	if t < v {
		goto dk
	}
	jS = t
dl:
	eZ = b + 448 + i<<2
	e0 = am
	jT = jS + 1
dm:
	if e0 == 0 {
		goto dn
	}
	e2 = e0
do:
	jU = jT - 1
	if i != jU {
		eZ = eZ + 4
		e0 = e2
		jT = jU
		goto dm
	}
	j = e2
	k = i
	goto b
cG:
	ps = *(*int32)(unsafe.Add(a, uint32(bg)+56))
	pt = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ps)+8)) = pt
	cy = aC
	aE = ey
	aF = iY
	cz = al
	goto n
p:
	cy = iZ
	aE = al
	aF = eI
	cz = 0
	goto n
cH:
	iZ = aC - 1
	pu = *(*int32)(unsafe.Add(a, uint32(iU+iZ<<2)))
	pv = *(*int32)(unsafe.Add(a, uint32(bg)+80))
	m.T0[pv].(func(*base.Module, int32, int32, int32))(m, bg, pu, b+200)
	a = m.M
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	C = al + 4
	A = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if uint64(A) <= 127 {
		goto dp
	}
	if uint64(A) <= 16383 {
		goto dq
	}
	if uint64(A) <= 72057594037927935 {
		goto dr
	}
	*(*uint8)(unsafe.Add(a, uint32(C)+8)) = uint8(A)
	eG = base.I32_wrap_i64(A)
	ab = 128
	pI = int32(uint32(eG)>>8) | ab
	*(*uint8)(unsafe.Add(a, uint32(C)+7)) = uint8(pI)
	pJ = int32(uint32(eG)>>15) | ab
	*(*uint8)(unsafe.Add(a, uint32(C)+6)) = uint8(pJ)
	pK = int32(uint32(eG)>>22) | ab
	*(*uint8)(unsafe.Add(a, uint32(C)+5)) = uint8(pK)
	pL = base.I32_wrap_i64(int64(uint64(A)>>29)) | ab
	*(*uint8)(unsafe.Add(a, uint32(C)+4)) = uint8(pL)
	pM = base.I32_wrap_i64(int64(uint64(A)>>36)) | ab
	*(*uint8)(unsafe.Add(a, uint32(C)+3)) = uint8(pM)
	pN = base.I32_wrap_i64(int64(uint64(A)>>43)) | ab
	*(*uint8)(unsafe.Add(a, uint32(C)+2)) = uint8(pN)
	pO = base.I32_wrap_i64(int64(uint64(A)>>50)) | ab
	*(*uint8)(unsafe.Add(a, uint32(C)+1)) = uint8(pO)
	pP = base.I32_wrap_i64(int64(uint64(A)>>57)) | ab
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(pP)
	jb = 9
ds:
	eI = jb + 4
	goto p
dp:
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(A)
	eI = 5
	goto p
dq:
	i0 = base.I32_wrap_i64(A)
	px = i0 & 127
	*(*uint8)(unsafe.Add(a, uint32(al)+5)) = uint8(px)
	py = int32(uint32(i0)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(al)+4)) = uint8(py)
	eI = 6
	goto p
dr:
	pz = m.G0
	bh = pz - 16
	fo = A
	bi = 1
	ez = bh + 3
	cv = 0
dt:
	pA = base.I32_wrap_i64(fo) | 128
	*(*uint8)(unsafe.Add(a, uint32(cv+(bh+6)))) = uint8(pA)
	eA = 1
	eB = cv + eA
	kh = int64(uint64(fo) >> 7)
	if kh != 0 {
		fo = kh
		bi = bi + eA
		ez = ez + eA
		cv = eB
		goto dt
	}
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+6)))
	pC = pB & 127
	*(*uint8)(unsafe.Add(a, uint32(bh)+6)) = uint8(pC)
	i1 = bi & 3
	i2 = 0
	if 4 <= uint32(bi) {
		goto du
	}
	i7 = cv
	i8 = i2
dv:
	eD = C + i8
	eE = bh + 6 + i7
	i9 = i1
dw:
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	*(*uint8)(unsafe.Add(a, uint32(eD))) = uint8(pH)
	eF = 1
	ja = i9 - eF
	if ja != 0 {
		eD = eD + eF
		eE = eE - eF
		i9 = ja
		goto dw
	}
dx:
	jb = eB
	goto ds
du:
	aD = ez
	eC = i2
dy:
	cw = C + eC
	i3 = 3
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(aD+i3))))
	*(*uint8)(unsafe.Add(a, uint32(cw))) = uint8(pD)
	i4 = 1
	i5 = 2
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(aD+i5))))
	*(*uint8)(unsafe.Add(a, uint32(cw+i4))) = uint8(pE)
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(aD+i4))))
	*(*uint8)(unsafe.Add(a, uint32(cw+i5))) = uint8(pF)
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	*(*uint8)(unsafe.Add(a, uint32(cw+i3))) = uint8(pG)
	i6 = 4
	cx = eC + i6
	if bi&-4 != cx {
		aD = aD - i6
		eC = cx
		goto dy
	}
	if i1 == 0 {
		goto dx
	}
	i7 = cx ^ -1 + eB
	i8 = cx
	goto dv
cJ:
	pU = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	jf = Fn20372(m, d, cu+aX, aE, aF, cz, pU)
	a = m.M
	pV = m.ExcPending
	if pV != 0 {
		goto a
	}
	if jf != 0 {
		j = jf
		k = i
		goto b
	}
	jg = cu + 1
	if jg == cn {
		goto ab
	}
	cu = jg
	ex = aF + ex
	goto cF
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jV
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8646157
	jW = 11
	Fn19918(m, jW, 9006668, b+32)
	a = m.M
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
	j = jW
	k = i
	goto b
di:
	jj = base.B2i32(I == 0)
	jk = *(*int32)(unsafe.Add(a, uint32(b)+232))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+228))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+236))
	pX = *(*int32)(unsafe.Add(a, uint32(b)+384))
	aH = ji
dz:
	jl = aH >> 31
	aI = aH ^ jl - jl
	jm = aI + (b + 308)
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(jm))))
	if pY != 0 {
		goto af
	}
	if aH < 0 {
		goto dA
	}
	if aH != 0 {
		goto ag
	}
	jo = 0
	w = pX
	x = jo
	ac = jo
dB:
	js = aI << 2
	h = *(*int32)(unsafe.Add(a, uint32(js+(b+416))))
	p4 = *(*int32)(unsafe.Add(a, uint32(h)+64))
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	eL = *(*int32)(unsafe.Add(a, uint32(h)+56))
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(h)+24)))
	if ac < x {
		goto dC
	}
	eN = bj
dD:
	cA = p4 + w<<1
	jv = ac + bj + p6
	eO = w + x
	if eO < jv {
		goto dE
	}
	cB = eN
dF:
	bk = p5 + eL
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+5)))
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+6)))
	eP = eL + qa<<8 + qb
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eP
	if uint32(eP) < uint32(cA) {
		goto g
	}
	qc = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if uint32(qc) < uint32(eP) {
		goto g
	}
	if x < ac {
		goto dG
	}
	eR = cB
dH:
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	if jy != 0 {
		goto dI
	}
	cG = eR
dJ:
	qn = *(*int32)(unsafe.Add(a, uint32(h)+64))
	qo = Fn20397(m, h, cA, b+200, qn+cG<<1, cG+x, w-cG, b+224)
	a = m.M
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	if qo != 0 {
		goto g
	}
	qq = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(qq)
	*(*uint16)(unsafe.Add(a, uint32(h)+24)) = uint16(w)
	eV = 8
	qr = int32(uint32(w) >> (uint(eV) % 32))
	*(*uint8)(unsafe.Add(a, uint32(bk)+3)) = uint8(qr)
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	*(*uint8)(unsafe.Add(a, uint32(bk)+4)) = uint8(qs)
	qt = *(*int32)(unsafe.Add(a, uint32(b)+200))
	jC = qt - eL
	qu = jC<<(uint(eV)%32) | int32(uint32(jC&65280)>>(uint(eV)%32))
	*(*uint16)(unsafe.Add(a, uint32(bk)+5)) = uint16(qu)
dK:
	qL = 1
	*(*uint8)(unsafe.Add(a, uint32(jm))) = uint8(qL)
	qM = *(*int32)(unsafe.Add(a, uint32(b+320+js)))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = a5 - qM
af:
	jM = aH + 1
	if jM != i {
		aH = jM
		goto dz
	}
	goto dj
ag:
	jp = b + 384 + aI<<2
	p1 = *(*int32)(unsafe.Add(a, uint32(jp)))
	p2 = *(*int32)(unsafe.Add(a, uint32(jp-4)))
	jq = p2 + jj
	if uint32(aI) <= uint32(t) {
		goto dL
	}
	jr = ew
dM:
	w = p1 - jq
	x = jq
	ac = jr
	goto dB
dA:
	jn = aI<<2 - 4
	pZ = *(*int32)(unsafe.Add(a, uint32(jn+(b+352))))
	p0 = *(*int32)(unsafe.Add(a, uint32(b+384+jn)))
	if pZ < p0 {
		goto af
	}
	goto ag
dL:
	p3 = *(*int32)(unsafe.Add(a, uint32(aI<<2+b+348)))
	jr = p3 + jj
	goto dM
dC:
	eM = Fn20396(m, h, ac, x-ac, b+224)
	a = m.M
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
	if bj < eM {
		goto dN
	}
	jt = bj << 1
	if jt != 0 {
		goto dO
	}
dP:
	eN = bj - eM
	goto dD
dN:
	jV = 81124
	goto ae
dO:
	ju = *(*int32)(unsafe.Add(a, uint32(h)+64))
	base.MemoryCopy(m, ju, ju+eM<<1, jt)
	goto dP
dE:
	p8 = Fn20396(m, h, eO, jv-eO, b+224)
	a = m.M
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	cB = eN - p8
	goto dF
g:
	if w <= 0 {
		goto dQ
	}
	if w&1 != 0 {
		goto dR
	}
	jF = w
	eW = x
dS:
	if w != 1 {
		goto dT
	}
dU:
	jL = Fn20394(m, b+224, x, w, h)
	a = m.M
	qK = m.ExcPending
	if qK != 0 {
		goto a
	}
	if jL != 0 {
		j = jL
		k = i
		goto b
	}
	goto dK
dG:
	jw = ac - x
	if w < jw {
		goto dV
	}
	cC = jw
dW:
	eQ = *(*int32)(unsafe.Add(a, uint32(h)+64))
	jx = cB << 1
	if jx != 0 {
		goto dX
	}
dY:
	qd = Fn20397(m, h, cA, b+200, eQ, x, cC, b+224)
	a = m.M
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	if qd != 0 {
		goto g
	}
	eR = cB + cC
	goto dH
dV:
	cC = w
	goto dW
dX:
	base.MemoryCopy(m, eQ+cC<<1, eQ, jx)
	goto dY
dI:
	aJ = eR
	eS = h + 28
	eT = jy
	jz = 0
dZ:
	qf = int32(*(*uint16)(unsafe.Add(a, uint32(eS))))
	cD = ac + qf
	bl = cD - x
	if bl < 0 {
		cE = aJ
		cF = eT
		goto ah
	}
	if w <= bl {
		cE = aJ
		cF = eT
		goto ah
	}
	qg = *(*int32)(unsafe.Add(a, uint32(h)+64))
	eU = qg + bl<<1
	if aJ <= bl {
		goto ai
	}
	jA = (aJ - bl) << 1
	if jA == 0 {
		goto ai
	}
	base.MemoryCopy(m, eU+2, eU, jA)
ai:
	qh = int32(*(*uint16)(unsafe.Add(a, uint32(eK+cD<<1))))
	if qh == 0 {
		goto d0
	}
d1:
	qk = Fn20397(m, h, cA, b+200, eU, cD, 1, b+224)
	a = m.M
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	if qk != 0 {
		goto g
	}
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	cE = aJ + 1
	cF = qm
ah:
	jB = jz + 1
	if uint32(jB) < uint32(cF&255) {
		aJ = cE
		eS = eS + 2
		eT = cF
		jz = jB
		goto dZ
	}
	cG = cE
	goto dJ
d0:
	qi = Fn20395(m, b+224, cD)
	a = m.M
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	goto d1
dQ:
	jV = 81202
	goto ae
dR:
	jD = eK + x<<1
	qv = int32(*(*uint16)(unsafe.Add(a, uint32(jD))))
	if qv == 0 {
		goto d2
	}
d3:
	jE = 1
	jF = w - jE
	eW = x + jE
	goto dS
d2:
	qw = *(*int32)(unsafe.Add(a, uint32(jk+x<<2)))
	qx = *(*int32)(unsafe.Add(a, uint32(aG)+76))
	qy = m.T0[qx].(func(*base.Module, int32, int32) int32)(m, aG, qw)
	a = m.M
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(jD))) = uint16(qy)
	goto d3
dT:
	jG = 2
	bm = eK + eW<<1
	cH = jk + eW<<(uint(jG)%32)
	jH = jF + jG
d4:
	qA = int32(*(*uint16)(unsafe.Add(a, uint32(bm))))
	if qA == 0 {
		goto d5
	}
d6:
	jI = bm + 2
	qF = int32(*(*uint16)(unsafe.Add(a, uint32(jI))))
	if qF == 0 {
		goto d7
	}
d8:
	jJ = 2
	jK = jH - jJ
	if jJ < jK {
		bm = bm + 4
		cH = cH + 8
		jH = jK
		goto d4
	}
	goto dU
d5:
	qB = *(*int32)(unsafe.Add(a, uint32(cH)))
	qC = *(*int32)(unsafe.Add(a, uint32(aG)+76))
	qD = m.T0[qC].(func(*base.Module, int32, int32) int32)(m, aG, qB)
	a = m.M
	qE = m.ExcPending
	if qE != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(bm))) = uint16(qD)
	goto d6
d7:
	qG = *(*int32)(unsafe.Add(a, uint32(cH+4)))
	qH = *(*int32)(unsafe.Add(a, uint32(aG)+76))
	qI = m.T0[qH].(func(*base.Module, int32, int32) int32)(m, aG, qG)
	a = m.M
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(jI))) = uint16(qI)
	goto d8
o:
	cI = 0
	if v <= cI {
		am = cI
		goto f
	}
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	if qX == 0 {
		am = cI
		goto f
	}
	if ds != 0 {
		am = cI
		goto f
	}
	eX = b + 416
	jO = i
d9:
	jP = *(*int32)(unsafe.Add(a, uint32(eX)))
	qY = *(*int32)(unsafe.Add(a, uint32(jP)+56))
	eY = *(*int32)(unsafe.Add(a, uint32(qY)+8))
	jQ = 8
	qZ = *(*int32)(unsafe.Add(a, uint32(jP)+4))
	Fn20285(m, y, int32(uint32((eY^base.I32_rotr(eY, int32(16)))&-16711936)>>(uint(jQ)%32))^base.I32_rotr(eY, jQ), 5, qZ, b+460)
	a = m.M
	q0 = m.ExcPending
	if q0 != 0 {
		goto a
	}
	jR = jO - 1
	if jR != 0 {
		eX = eX + 4
		jO = jR
		goto d9
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(b)+460))
	am = q1
	goto f
dk:
	jS = v
	goto dl
dn:
	e1 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	q2 = *(*int32)(unsafe.Add(a, uint32(e1)+52))
	q3 = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	q4 = Fn20331(m, q2, e1, q3)
	a = m.M
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	e2 = q4
	goto do
aY:
	q8 = *(*int32)(unsafe.Add(a, _consts[185]))
	q9 = m.T0[q8].(func(*base.Module, int32) int32)(m, e5)
	a = m.M
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	rb = 25704416
	rc = *(*int32)(unsafe.Add(a, _consts[189]))
	*(*int32)(unsafe.Add(a, _consts[189])) = rc - q9
	rd = 25704452
	re = *(*int32)(unsafe.Add(a, _consts[190]))
	*(*int32)(unsafe.Add(a, _consts[190])) = re - 1
	goto aZ
a1:
	cV = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	ri = *(*int32)(unsafe.Add(a, uint32(cV)+144))
	*(*int32)(unsafe.Add(a, uint32(cV)+144)) = bn
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = ri
	rj = *(*int32)(unsafe.Add(a, uint32(cV)+128))
	*(*int32)(unsafe.Add(a, uint32(cV)+128)) = rj - 1
	goto H
a3:
	cW = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	rm = *(*int32)(unsafe.Add(a, uint32(cW)+144))
	*(*int32)(unsafe.Add(a, uint32(cW)+144)) = bo
	*(*int32)(unsafe.Add(a, uint32(bo)+16)) = rm
	rn = *(*int32)(unsafe.Add(a, uint32(cW)+128))
	*(*int32)(unsafe.Add(a, uint32(cW)+128)) = rn - 1
	goto J
L:
	ry = *(*int32)(unsafe.Add(a, _consts[185]))
	rz = m.T0[ry].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	rB = 25704424
	rC = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, _consts[186])) = rC - rz
	rD = *(*int32)(unsafe.Add(a, _consts[183]))
	if rD != 0 {
		goto ea
	}
eb:
	rL = *(*int32)(unsafe.Add(a, _consts[184]))
	m.T0[rL].(func(*base.Module, int32))(m, K)
	a = m.M
	rM = m.ExcPending
	if rM != 0 {
		goto a
	}
	goto K
ea:
	rE = *(*int32)(unsafe.Add(a, _consts[185]))
	rF = m.T0[rE].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	rG = m.ExcPending
	if rG != 0 {
		goto a
	}
	rH = 25704416
	rI = *(*int32)(unsafe.Add(a, _consts[189]))
	*(*int32)(unsafe.Add(a, _consts[189])) = rI - rF
	rJ = 25704452
	rK = *(*int32)(unsafe.Add(a, _consts[190]))
	*(*int32)(unsafe.Add(a, _consts[190])) = rK - 1
	goto eb
aJ:
	cX = *(*int32)(unsafe.Add(a, uint32(bp)+20))
	rP = *(*int32)(unsafe.Add(a, uint32(cX)+144))
	*(*int32)(unsafe.Add(a, uint32(cX)+144)) = bp
	*(*int32)(unsafe.Add(a, uint32(bp)+16)) = rP
	rQ = *(*int32)(unsafe.Add(a, uint32(cX)+128))
	*(*int32)(unsafe.Add(a, uint32(cX)+128)) = rQ - 1
	goto aK
s:
	r3 = *(*int32)(unsafe.Add(a, _consts[185]))
	r4 = m.T0[r3].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	r5 = m.ExcPending
	if r5 != 0 {
		goto a
	}
	r6 = 25704424
	r7 = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, _consts[186])) = r7 - r4
	r8 = *(*int32)(unsafe.Add(a, _consts[183]))
	if r8 != 0 {
		goto ec
	}
ed:
	sg = *(*int32)(unsafe.Add(a, _consts[184]))
	m.T0[sg].(func(*base.Module, int32))(m, q)
	a = m.M
	sh = m.ExcPending
	if sh != 0 {
		goto a
	}
	goto r
ec:
	r9 = *(*int32)(unsafe.Add(a, _consts[185]))
	sa = m.T0[r9].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	sb = m.ExcPending
	if sb != 0 {
		goto a
	}
	sc = 25704416
	sd = *(*int32)(unsafe.Add(a, _consts[189]))
	*(*int32)(unsafe.Add(a, _consts[189])) = sd - sa
	se = 25704452
	sf = *(*int32)(unsafe.Add(a, _consts[190]))
	*(*int32)(unsafe.Add(a, _consts[190])) = sf - 1
	goto ed
}
func Fn27435(m *base.Module, l0 int32) {
	c := m.M
	var xw, lr, d, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE int32
	var lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ int32
	var lR, lS, lT, lU, lV, lW, b, lX, lY, lZ, l1, l2, l3, C, l4, e int64
	var bJ, l5, l6, l7, l8, l9, ma, mb, mc, md, me, mf, D, bK, a, mg int64
	var mh, mi, mj, mk, ml, E, f, bL, mm, F, g, bM, h, bN, bO, mn int64
	var G, i, bP, j, bQ, k, bR, mo, l, bS, n, bT, o, bU, mp, p int64
	var bV, q, bW, r, bX, mq, mr, s, bY, t, bZ, ms, u, b0, v, b1 int64
	var mt, w, b2, x, b3, mu, y, b4, z, b5, mv, A, b6, B, b7, mw int64
	var mx, H, my, b8, mz, mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ, I int64
	var b9, mK, mL, mM, mN, mO, mP, J, ca, mQ, cb, K, cc, L, cd, mR int64
	var ce, cf, cg, mS, ch, ci, cj, mT, ck, cl, cm, mU, mV, cn, co, mW int64
	var cp, cq, mX, cr, cs, mY, ct, cu, mZ, cv, cw, m0, m1, N, m2, cx int64
	var m3, m4, m5, m6, m7, m8, O, m9, cy, na, nb, nc, nd, ne, nf, ng int64
	var nh, ni, nj, P, cz, nk, cA, Q, cB, R, cC, nl, cD, cE, cF, nm int64
	var cG, cH, cI, nn, cJ, cK, cL, no, np, cM, cN, nq, cO, cP, nr, cQ int64
	var cR, ns, cS, cT, nt, cU, cV, nu, nv, S, nw, cW, nx, ny, nz, nA int64
	var nB, nC, nD, nE, nF, nG, nH, T, cX, nI, nJ, nK, nL, nM, nN, U int64
	var cY, nO, cZ, V, c0, W, c1, nP, c2, c3, c4, nQ, c5, c6, c7, nR int64
	var c8, c9, da, nS, nT, db, dc, nU, dd, de, nV, df, dg, nW, dh, di int64
	var nX, dj, dk, nY, nZ, X, n0, dl, n1, n2, n3, n4, n5, n6, n7, n8 int64
	var n9, oa, ob, Y, dm, oc, od, oe, of, og, oh, Z, dn, oi, aa, do int64
	var dp, ab, dq, oj, dr, ds, dt, ok, du, dv, dw, ol, dx, dy, dz, om int64
	var on, dA, dB, oo, dC, dD, op, dE, dF, oq, dG, dH, or, dI, dJ, os int64
	var ot, ac, ou, dK, ov, ow, ox, oy, oz, oA, oB, oC, oD, oE, oF, ad int64
	var dL, oG, oH, oI, oJ, oK, oL, ae, dM, oM, dN, af, dO, ag, dP, oN int64
	var dQ, dR, dS, oO, dT, dU, dV, oP, dW, dX, dY, oQ, oR, dZ, d0, oS int64
	var d1, d2, oT, d3, d4, oU, d5, d6, oV, d7, d8, oW, oX, ah, oY, oZ int64
	var d9, o0, o1, o2, o3, o4, o5, ai, o6, ea, o7, o8, o9, pa, pb, pc int64
	var pd, pe, pf, pg, aj, eb, ph, pi, ec, ak, ed, al, ee, pj, ef, eg int64
	var eh, pk, ei, ej, ek, pl, el, em, en, pm, pn, eo, ep, po, eq, er int64
	var pp, es, et, pq, eu, ev, pr, ew, ex, ps, pt, am, pu, ey, pv, pw int64
	var px, py, pz, pA, pB, pC, pD, pE, pF, an, ez, pG, pH, pI, pJ, pK int64
	var pL, ao, eA, pM, eB, ap, eC, aq, eD, pN, eE, eF, eG, pO, eH, eI int64
	var eJ, pP, eK, eL, eM, pQ, pR, eN, eO, pS, eP, eQ, pT, eR, eS, pU int64
	var eT, eU, pV, eV, eW, pW, pX, ar, pY, eX, pZ, p0, p1, p2, p3, p4 int64
	var p5, p6, p7, p8, p9, as, eY, qa, qb, qc, qd, qe, qf, at, eZ, qg int64
	var au, e0, e1, av, e2, qh, e3, e4, e5, qi, e6, e7, e8, qj, e9, fa int64
	var fb, qk, ql, fc, fd, qm, fe, ff, qn, fg, fh, qo, fi, fj, qp, fk int64
	var fl, qq, qr, aw, qs, fm, qt, qu, qv, qw, qx, qy, qz, qA, qB, qC int64
	var qD, ax, fn, qE, qF, qG, qH, qI, qJ, ay, fo, qK, fp, az, fq, aA int64
	var fr, qL, fs, ft, fu, qM, fv, fw, fx, qN, fy, fz, fA, qO, qP, fB int64
	var fC, qQ, fD, fE, qR, fF, fG, qS, fH, fI, qT, fJ, fK, qU, qV, aB int64
	var qW, fL, qX, qY, qZ, q0, q1, q2, aC, q3, fM, q4, q5, q6, q7, q8 int64
	var q9, ra, rb, rc, rd, aD, fN, re, fO, aE, fP, aF, fQ, rf, fR, fS int64
	var fT, rg, fU, fV, fW, rh, fX, fY, fZ, ri, rj, f0, f1, rk, f2, f3 int64
	var rl, f4, f5, rm, f6, f7, rn, f8, f9, ro, rp, aG, rq, ga, rr, rs int64
	var rt, ru, rv, rw, rx, ry, rz, rA, rB, aH, gb, rC, rD, rE, rF, rG int64
	var rH, aI, gc, rI, gd, aJ, ge, aK, gf, rJ, gg, gh, gi, rK, gj, gk int64
	var gl, rL, gm, gn, gp, rM, rN, gq, gr, rO, gs, gt, rP, gu, gv, rQ int64
	var gw, gx, rR, gy, gz, rS, rT, aL, rU, gA, rV, rW, rX, rY, rZ, r0 int64
	var r1, r2, r3, r4, r5, aM, gB, r6, r7, r8, r9, sa, sb, aN, gC, sc int64
	var aO, gD, gE, aP, gF, sd, gG, gH, gI, se, gJ, gK, gL, sf, gM, gN int64
	var gO, sg, sh, gP, gQ, si, gR, gS, sj, gT, gU, sk, gV, gW, sl, gX int64
	var gY, sm, sn, aQ, so, gZ, sp, sq, sr, ss, st, su, sv, sw, sx, sy int64
	var sz, aR, g0, sA, sB, sC, sD, sE, sF, aS, g1, sG, g2, aT, g3, aU int64
	var g4, sH, g5, g6, g7, sI, g8, g9, ha, sJ, hb, hc, hd, sK, sL, he int64
	var hf, sM, hg, hh, sN, hi, hj, sO, hk, hl, sP, hm, hn, sQ, sR, aV int64
	var sS, ho, sT, sU, sV, sW, sX, sY, aW, sZ, hp, s0, s1, s2, s3, s4 int64
	var s5, s6, s7, s8, s9, aX, hq, ta, hr, aY, hs, aZ, ht, tb, hu, hv int64
	var hw, tc, hx, hy, hz, td, hA, hB, hC, te, tf, hD, hE, tg, hF, hG int64
	var th, hH, hI, ti, hJ, hK, tj, hL, hM, tk, tl, a0, tm, hN, tn, to int64
	var tp, tq, tr, ts, tt, tu, tv, tw, tx, a1, hO, ty, tz, tA, tB, tC int64
	var tD, a2, hP, tE, hQ, a3, hR, a4, hS, tF, hT, hU, hV, tG, hW, hX int64
	var hY, tH, hZ, h0, h1, tI, tJ, h2, h3, tK, h4, h5, tL, h6, h7, tM int64
	var h8, h9, tN, ia, ib, tO, tP, a5, tQ, ic, tR, tS, tT, tU, tV, tW int64
	var tX, tY, tZ, t0, t1, a6, id, t2, t3, t4, t5, t6, t7, a7, ie, t8 int64
	var a8, ig, ih, a9, ii, t9, ij, ik, il, ua, im, in, io, ub, ip, iq int64
	var ir, uc, ud, is, it, ue, iu, iv, uf, iw, ix, ug, iy, iz, uh, iA int64
	var iB, ui, uj, ba, uk, iC, ul, um, un, uo, up, uq, ur, us, ut, uu int64
	var uv, bb, iD, uw, ux, uy, uz, uA, uB, bc, iE, uC, iF, bd, iG, be int64
	var iH, uD, iI, iJ, iK, uE, iL, iM, iN, uF, iO, iP, iQ, uG, uH, iR int64
	var iS, uI, iT, iU, uJ, iV, iW, uK, iX, iY, uL, iZ, i0, uM, uN, bf int64
	var uO, i1, uP, uQ, uR, uS, uT, uU, bg, uV, i2, uW, uX, uY, uZ, u0 int64
	var u1, u2, u3, u4, u5, bh, i3, u6, i4, bi, i5, bj, i6, u7, i7, i8 int64
	var i9, u8, ja, jb, jc, u9, jd, je, jf, va, vb, jg, jh, vc, ji, jj int64
	var vd, jk, jl, ve, jm, jn, vf, jo, jp, vg, vh, bk, vi, jq, vj, vk int64
	var vl, vm, vn, vo, vp, vq, vr, vs, vt, bl, jr, vu, vv, vw, vx, vy int64
	var vz, bm, js, vA, jt, bn, ju, bo, jv, vB, jw, jx, jy, vC, jz, jA int64
	var jB, vD, jC, jD, jE, vE, vF, jF, jG, vG, jH, jI, vH, jJ, jK, vI int64
	var jL, jM, vJ, jN, jO, vK, vL, bp, vM, jP, vN, vO, vP, vQ, vR, vS int64
	var vT, vU, vV, vW, vX, bq, jQ, vY, vZ, v0, v1, v2, v3, br, jR, v4 int64
	var bs, jS, jT, bt, jU, v5, jV, jW, jX, v6, jY, jZ, j0, v7, j1, j2 int64
	var j3, v8, v9, j4, j5, wa, j6, j7, wb, j8, j9, wc, ka, kb, wd, kc int64
	var kd, we, wf, bu, wg, ke, wh, wi, wj, wk, wl, wm, wn, wo, wp, wq int64
	var wr, bv, kf, ws, wt, wu, wv, ww, wx, bw, kg, wy, kh, bx, ki, by int64
	var kj, wz, kk, kl, km, wA, kn, ko, kp, wB, kq, kr, ks, wC, wD, kt int64
	var ku, wE, kv, kw, wF, kx, ky, wG, kz, kA, wH, kB, kC, wI, wJ, bz int64
	var wK, kD, wL, wM, wN, wO, wP, wQ, wR, wS, wT, wU, wV, bA, kE, wW int64
	var wX, wY, wZ, w0, w1, bB, kF, w2, bC, kG, kH, bD, kI, w3, kJ, kK int64
	var kL, w4, kM, kN, kO, w5, kP, kQ, kR, w6, w7, kS, kT, w8, kU, kV int64
	var w9, kW, kX, xa, kY, kZ, xb, k0, k1, xc, xd, bE, xe, k2, xf, xg int64
	var xh, xi, xj, xk, xl, xm, xn, xo, xp, bF, k3, xq, xr, xs, xt, xu int64
	var xv, bG, k4, bH, k5, bI, k6, k7, k8, k9, la, lb, lc, ld, le, lf int64
	var lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq int64
	xw = m.G0
	lr = 208
	d = xw - lr
	m.G0 = d
	ls = 200
	base.MemoryCopy(m, d, l0, ls)
	lt = d + 184
	lR = *(*int64)(unsafe.Add(c, uint32(lt)))
	lu = d + 144
	lS = *(*int64)(unsafe.Add(c, uint32(lu)))
	lv = d + 104
	lT = *(*int64)(unsafe.Add(c, uint32(lv)))
	lw = d - -64
	lU = *(*int64)(unsafe.Add(c, uint32(lw)))
	lx = d + 24
	lV = *(*int64)(unsafe.Add(c, uint32(lx)))
	lW = lR ^ (lS ^ (lT ^ (lU ^ lV)))
	b = 1
	ly = d + 168
	lX = *(*int64)(unsafe.Add(c, uint32(ly)))
	lz = d + 128
	lY = *(*int64)(unsafe.Add(c, uint32(lz)))
	lA = d + 88
	lZ = *(*int64)(unsafe.Add(c, uint32(lA)))
	lB = d + 48
	l1 = *(*int64)(unsafe.Add(c, uint32(lB)))
	lC = d + 8
	l2 = *(*int64)(unsafe.Add(c, uint32(lC)))
	l3 = lX ^ (lY ^ (lZ ^ (l1 ^ l2)))
	C = base.I64_rotl(lW, b) ^ l3
	lD = d + 56
	l4 = *(*int64)(unsafe.Add(c, uint32(lD)))
	e = 6
	bJ = base.I64_rotl(C^l4, e)
	lE = d + 160
	l5 = *(*int64)(unsafe.Add(c, uint32(lE)))
	lF = d + 120
	l6 = *(*int64)(unsafe.Add(c, uint32(lF)))
	lG = d + 80
	l7 = *(*int64)(unsafe.Add(c, uint32(lG)))
	lH = d + 40
	l8 = *(*int64)(unsafe.Add(c, uint32(lH)))
	l9 = *(*int64)(unsafe.Add(c, uint32(d)))
	ma = l5 ^ (l6 ^ (l7 ^ (l8 ^ l9)))
	lI = d + 176
	mb = *(*int64)(unsafe.Add(c, uint32(lI)))
	lJ = d + 136
	mc = *(*int64)(unsafe.Add(c, uint32(lJ)))
	lK = d + 96
	md = *(*int64)(unsafe.Add(c, uint32(lK)))
	lL = d + 16
	me = *(*int64)(unsafe.Add(c, uint32(lL)))
	mf = mb ^ (mc ^ (md ^ (l4 ^ me)))
	D = ma ^ base.I64_rotl(mf, b)
	bK = base.I64_rotl(D^l2, b)
	a = -1
	lM = d + 192
	mg = *(*int64)(unsafe.Add(c, uint32(lM)))
	lN = d + 152
	mh = *(*int64)(unsafe.Add(c, uint32(lN)))
	lO = d + 112
	mi = *(*int64)(unsafe.Add(c, uint32(lO)))
	lP = d + 72
	mj = *(*int64)(unsafe.Add(c, uint32(lP)))
	lQ = d + 32
	mk = *(*int64)(unsafe.Add(c, uint32(lQ)))
	ml = mg ^ (mh ^ (mi ^ (mj ^ mk)))
	E = ml ^ base.I64_rotl(l3, b)
	f = 18
	bL = base.I64_rotl(E^l5, f)
	mm = bJ&(bK^a) ^ bL
	F = lW ^ base.I64_rotl(ma, b)
	g = 14
	bM = base.I64_rotl(F^mg, g)
	h = 44
	bN = base.I64_rotl(l1^D, h)
	bO = E ^ l9
	mn = bM ^ bN&(bO^a)
	G = base.I64_rotl(ml, b) ^ mf
	i = 56
	bP = base.I64_rotl(G^lR, i)
	j = 36
	bQ = base.I64_rotl(E^l8, j)
	k = 27
	bR = base.I64_rotl(F^mk, k)
	mo = bP ^ bQ&(bR^a)
	l = 61
	bS = base.I64_rotl(C^mb, l)
	n = 20
	bT = base.I64_rotl(F^mj, n)
	o = 28
	bU = base.I64_rotl(G^lV, o)
	mp = bS ^ bT&(bU^a)
	p = 2
	bV = base.I64_rotl(D^lX, p)
	q = 55
	bW = base.I64_rotl(G^lU, q)
	r = 62
	bX = base.I64_rotl(C^me, r)
	mq = bV ^ bW&(bX^a)
	mr = mm ^ mn ^ mo ^ mp ^ mq
	s = 25
	bY = base.I64_rotl(G^lT, s)
	t = 8
	bZ = base.I64_rotl(F^mh, t)
	ms = bY ^ bL&(bZ^a)
	u = 3
	b0 = base.I64_rotl(E^l7, u)
	v = 45
	b1 = base.I64_rotl(D^lY, v)
	mt = b0 ^ bS&(b1^a)
	w = 39
	b2 = base.I64_rotl(F^mi, w)
	x = 41
	b3 = base.I64_rotl(E^l6, x)
	mu = b2 ^ bV&(b3^a)
	y = 21
	b4 = base.I64_rotl(G^lS, y)
	z = 43
	b5 = base.I64_rotl(C^md, z)
	mv = bM&(b4^a) ^ b5
	A = 10
	b6 = base.I64_rotl(D^lZ, A)
	B = 15
	b7 = base.I64_rotl(C^mc, B)
	mw = b6 ^ bP&(b7^a)
	mx = ms ^ mt ^ mu ^ mv ^ mw
	H = base.I64_rotl(mr, b) ^ mx
	my = bR&(bP^a) ^ b7
	b8 = base.I64_rotl(H^my, y)
	mz = bX&(bV^a) ^ b3
	mA = bK&(bL^a) ^ bZ
	mB = b4 ^ bO&(bM^a)
	mC = bU&(bS^a) ^ b1
	mD = mz ^ (mA ^ mB) ^ mC ^ my
	mE = bZ&(bY^a) ^ bJ
	mF = bW ^ b3&(b2^a)
	mG = b7&(b6^a) ^ bQ
	mH = b1&(b0^a) ^ bT
	mI = b4&(b5^a) ^ bN
	mJ = mE ^ (mF ^ (mG ^ mH) ^ mI)
	I = base.I64_rotl(mD, b) ^ mJ
	b9 = base.I64_rotl(I^ms, z)
	mK = b2&(bW^a) ^ bX
	mL = b6&(bQ^a) ^ bR
	mM = bO ^ b5&(bN^a) ^ b
	mN = bU ^ b0&(bT^a)
	mO = bY&(bJ^a) ^ bK
	mP = mK ^ (mL ^ (mM ^ mN) ^ mO)
	J = mP ^ base.I64_rotl(mx, b)
	ca = base.I64_rotl(J^mH, h)
	mQ = b8&(b9^a) ^ ca
	cb = base.I64_rotl(J^mG, v)
	K = base.I64_rotl(mJ, b) ^ mr
	cc = base.I64_rotl(K^mO, u)
	L = mD ^ base.I64_rotl(mP, b)
	cd = base.I64_rotl(L^mp, n)
	mR = cb&(cc^a) ^ cd
	ce = base.I64_rotl(I^mt, e)
	cf = base.I64_rotl(L^mo, t)
	cg = base.I64_rotl(H^mA, s)
	mS = ce ^ cf&(cg^a)
	ch = base.I64_rotl(K^mN, j)
	ci = base.I64_rotl(I^mw, B)
	cj = base.I64_rotl(J^mE, A)
	mT = ch ^ ci&(cj^a)
	ck = base.I64_rotl(H^mC, q)
	cl = base.I64_rotl(K^mL, x)
	cm = base.I64_rotl(L^mm, w)
	mU = ck ^ cl&(cm^a)
	mV = mQ ^ mR ^ mS ^ mT ^ mU
	cn = base.I64_rotl(L^mq, g)
	co = K ^ mM
	mW = cn ^ ca&(co^a)
	cp = base.I64_rotl(I^mu, l)
	cq = base.I64_rotl(H^mB, o)
	mX = cp ^ cd&(cq^a)
	cr = base.I64_rotl(K^mK, f)
	cs = base.I64_rotl(J^mI, b)
	mY = cr ^ ce&(cs^a)
	ct = base.I64_rotl(H^mz, i)
	cu = base.I64_rotl(L^mn, k)
	mZ = ct ^ ch&(cu^a)
	cv = base.I64_rotl(J^mF, p)
	cw = base.I64_rotl(I^mv, r)
	m0 = cv ^ ck&(cw^a)
	m1 = mW ^ mX ^ mY ^ mZ ^ m0
	N = base.I64_rotl(mV, b) ^ m1
	m2 = co ^ b9&(ca^a) ^ 32898
	cx = N ^ m2
	m3 = cw&(cv^a) ^ cl
	m4 = cu&(ct^a) ^ ci
	m5 = cs&(cr^a) ^ cf
	m6 = cq&(cp^a) ^ cb
	m7 = b8 ^ co&(cn^a)
	m8 = m3 ^ (m4 ^ (m5 ^ (m6 ^ m7)))
	O = base.I64_rotl(m8, b) ^ mV
	m9 = cr&(cf^a) ^ cg
	cy = base.I64_rotl(O^m9, z)
	na = cv&(cl^a) ^ cm
	nb = ct&(ci^a) ^ cj
	nc = cn&(b8^a) ^ b9
	nd = cp&(cb^a) ^ cc
	ne = na ^ (nb ^ (nc ^ nd ^ m9))
	nf = cg&(ce^a) ^ cs
	ng = cc&(cd^a) ^ cq
	nh = cj&(ch^a) ^ cu
	ni = cm&(ck^a) ^ cw
	nj = nf ^ (m2 ^ ng) ^ nh ^ ni
	P = base.I64_rotl(ne, b) ^ nj
	cz = base.I64_rotl(P^mR, h)
	nk = cx ^ cy&(cz^a) ^ -9223372036854742902
	cA = base.I64_rotl(nf^N, u)
	Q = base.I64_rotl(nj, b) ^ m8
	cB = base.I64_rotl(Q^mX, n)
	R = base.I64_rotl(m1, b) ^ ne
	cC = base.I64_rotl(R^m7, o)
	nl = cA&(cB^a) ^ cC
	cD = base.I64_rotl(P^mQ, b)
	cE = base.I64_rotl(R^m5, s)
	cF = base.I64_rotl(O^nd, e)
	nm = cD ^ cE&(cF^a)
	cG = base.I64_rotl(Q^mW, k)
	cH = base.I64_rotl(P^mS, A)
	cI = base.I64_rotl(N^ng, j)
	nn = cG ^ cH&(cI^a)
	cJ = base.I64_rotl(O^nc, r)
	cK = base.I64_rotl(Q^mY, w)
	cL = base.I64_rotl(R^m6, q)
	no = cJ ^ cK&(cL^a)
	np = nk ^ nl ^ nm ^ nn ^ no
	cM = base.I64_rotl(R^m4, y)
	cN = base.I64_rotl(Q^m0, g)
	nq = cM ^ cx&(cN^a)
	cO = base.I64_rotl(P^mT, v)
	cP = base.I64_rotl(O^na, l)
	nr = cO ^ cC&(cP^a)
	cQ = base.I64_rotl(Q^mZ, t)
	cR = base.I64_rotl(N^ni, f)
	ns = cQ ^ cD&(cR^a)
	cS = base.I64_rotl(O^nb, B)
	cT = base.I64_rotl(R^m3, i)
	nt = cS ^ cG&(cT^a)
	cU = base.I64_rotl(P^mU, p)
	cV = base.I64_rotl(N^nh, x)
	nu = cJ&(cU^a) ^ cV
	nv = nq ^ nr ^ ns ^ nt ^ nu
	S = base.I64_rotl(np, b) ^ nv
	nw = cL&(cJ^a) ^ cU
	cW = base.I64_rotl(S^nw, g)
	nx = cF&(cD^a) ^ cR
	ny = cz&(cx^a) ^ cN
	nz = cB&(cC^a) ^ cP
	nA = cI&(cG^a) ^ cT
	nB = nx ^ (ny ^ nz) ^ nA ^ nw
	nC = cR&(cQ^a) ^ cE
	nD = cN&(cM^a) ^ cy
	nE = cP&(cO^a) ^ cA
	nF = cT&(cS^a) ^ cH
	nG = cU&(cV^a) ^ cK
	nH = nC ^ (nD ^ nE) ^ nF ^ nG
	T = base.I64_rotl(nB, b) ^ nH
	cX = base.I64_rotl(T^nt, y)
	nI = cV&(cK^a) ^ cL
	nJ = cM&(cy^a) ^ cz
	nK = cO&(cA^a) ^ cB
	nL = cQ&(cE^a) ^ cF
	nM = cS&(cH^a) ^ cI
	nN = nI ^ (nJ ^ nK ^ nL ^ nM)
	U = nN ^ base.I64_rotl(nv, b)
	cY = base.I64_rotl(U^nC, z)
	nO = cW&(cX^a) ^ cY
	cZ = base.I64_rotl(nG^U, l)
	V = base.I64_rotl(nH, b) ^ np
	c0 = base.I64_rotl(V^nM, v)
	W = base.I64_rotl(nN, b) ^ nB
	c1 = base.I64_rotl(W^nm, u)
	nP = cZ&(c0^a) ^ c1
	c2 = base.I64_rotl(T^ns, s)
	c3 = base.I64_rotl(W^no, f)
	c4 = base.I64_rotl(S^nA, t)
	nQ = c2 ^ c3&(c4^a)
	c5 = base.I64_rotl(V^nL, A)
	c6 = base.I64_rotl(T^nu, i)
	c7 = base.I64_rotl(U^nF, B)
	nR = c5 ^ c6&(c7^a)
	c8 = base.I64_rotl(S^nx, w)
	c9 = base.I64_rotl(V^nI, p)
	da = base.I64_rotl(W^nn, x)
	nS = c8 ^ c9&(da^a)
	nT = nO ^ nP ^ nQ ^ nR ^ nS
	db = W ^ nk
	dc = base.I64_rotl(V^nK, h)
	nU = db ^ cY&(dc^a) ^ -9223372034707259392
	dd = base.I64_rotl(T^nq, o)
	de = base.I64_rotl(S^nz, n)
	nV = dd ^ c1&(de^a)
	df = base.I64_rotl(V^nJ, b)
	dg = base.I64_rotl(U^nE, e)
	nW = df ^ c2&(dg^a)
	dh = base.I64_rotl(S^ny, k)
	di = base.I64_rotl(W^nl, j)
	nX = dh ^ c5&(di^a)
	dj = base.I64_rotl(U^nD, r)
	dk = base.I64_rotl(T^nr, q)
	nY = dj ^ c8&(dk^a)
	nZ = nU ^ nV ^ nW ^ nX ^ nY
	X = base.I64_rotl(nT, b) ^ nZ
	n0 = c0&(c1^a) ^ de
	dl = base.I64_rotl(X^n0, h)
	n1 = da&(c8^a) ^ dk
	n2 = c7&(c5^a) ^ di
	n3 = cX&(cY^a) ^ dc
	n4 = c4&(c2^a) ^ dg
	n5 = n1 ^ (n2 ^ (n3 ^ n0 ^ n4))
	n6 = dg&(df^a) ^ c3
	n7 = dc&(db^a) ^ cW
	n8 = de&(dd^a) ^ cZ
	n9 = di&(dh^a) ^ c6
	oa = dk&(dj^a) ^ c9
	ob = n6 ^ (n7 ^ n8) ^ n9 ^ oa
	Y = base.I64_rotl(n5, b) ^ ob
	dm = Y ^ nU
	oc = dj&(c9^a) ^ da
	od = dh&(c6^a) ^ c7
	oe = df&(c3^a) ^ c4
	of = db&(cW^a) ^ cX
	og = dd&(cZ^a) ^ c0
	oh = oc ^ (od ^ (oe ^ (of ^ og)))
	Z = oh ^ base.I64_rotl(nZ, b)
	dn = base.I64_rotl(Z^oa, g)
	oi = dl&(dm^a) ^ dn
	aa = base.I64_rotl(oh, b) ^ n5
	do = base.I64_rotl(aa^nS, l)
	dp = base.I64_rotl(Z^n8, n)
	ab = base.I64_rotl(ob, b) ^ nT
	dq = base.I64_rotl(ab^of, o)
	oj = do ^ dp&(dq^a)
	dr = base.I64_rotl(Y^nY, f)
	ds = base.I64_rotl(aa^nP, e)
	dt = base.I64_rotl(X^n3, b)
	ok = dr ^ ds&(dt^a)
	du = base.I64_rotl(ab^oc, i)
	dv = base.I64_rotl(Y^nV, j)
	dw = base.I64_rotl(Z^n7, k)
	ol = du ^ dv&(dw^a)
	dx = base.I64_rotl(X^n1, p)
	dy = base.I64_rotl(ab^og, q)
	dz = base.I64_rotl(aa^nO, r)
	om = dx ^ dy&(dz^a)
	on = oi ^ oj ^ ok ^ ol ^ om
	dA = base.I64_rotl(aa^nQ, z)
	dB = base.I64_rotl(ab^od, y)
	oo = dA ^ dn&(dB^a)
	dC = base.I64_rotl(Y^nW, u)
	dD = base.I64_rotl(X^n2, v)
	op = dC ^ do&(dD^a)
	dE = base.I64_rotl(ab^oe, s)
	dF = base.I64_rotl(Z^n9, t)
	oq = dE ^ dr&(dF^a)
	dG = base.I64_rotl(X^n4, A)
	dH = base.I64_rotl(aa^nR, B)
	or = dG ^ du&(dH^a)
	dI = base.I64_rotl(Z^n6, w)
	dJ = base.I64_rotl(Y^nX, x)
	os = dI ^ dx&(dJ^a)
	ot = oo ^ op ^ oq ^ or ^ os
	ac = base.I64_rotl(on, b) ^ ot
	ou = dw&(du^a) ^ dH
	dK = base.I64_rotl(ac^ou, y)
	ov = dt&(dr^a) ^ dF
	ow = dm&(dn^a) ^ dB
	ox = dq&(do^a) ^ dD
	oy = dz&(dx^a) ^ dJ
	oz = ov ^ (ow ^ ox) ^ ou ^ oy
	oA = dJ&(dI^a) ^ dy
	oB = dH&(dG^a) ^ dv
	oC = dB&(dA^a) ^ dl
	oD = dD&(dC^a) ^ dp
	oE = dF&(dE^a) ^ ds
	oF = oA ^ (oB ^ (oC ^ oD ^ oE))
	ad = base.I64_rotl(oz, b) ^ oF
	dL = base.I64_rotl(ad^oq, z)
	oG = dG&(dv^a) ^ dw
	oH = dm ^ dA&(dl^a) ^ 32907
	oI = dC&(dp^a) ^ dq
	oJ = dE&(ds^a) ^ dt
	oK = dI&(dy^a) ^ dz
	oL = oG ^ (oH ^ oI ^ oJ) ^ oK
	ae = oL ^ base.I64_rotl(ot, b)
	dM = base.I64_rotl(ae^oD, h)
	oM = dK&(dL^a) ^ dM
	dN = base.I64_rotl(oB^ae, v)
	af = base.I64_rotl(oF, b) ^ on
	dO = base.I64_rotl(af^oJ, u)
	ag = base.I64_rotl(oL, b) ^ oz
	dP = base.I64_rotl(ag^oj, n)
	oN = dN&(dO^a) ^ dP
	dQ = base.I64_rotl(ad^op, e)
	dR = base.I64_rotl(ag^ol, t)
	dS = base.I64_rotl(ac^ov, s)
	oO = dQ ^ dR&(dS^a)
	dT = base.I64_rotl(af^oI, j)
	dU = base.I64_rotl(ad^or, B)
	dV = base.I64_rotl(ae^oE, A)
	oP = dT ^ dU&(dV^a)
	dW = base.I64_rotl(ac^ox, q)
	dX = base.I64_rotl(af^oG, x)
	dY = base.I64_rotl(ag^ok, w)
	oQ = dW ^ dX&(dY^a)
	oR = oM ^ oN ^ oO ^ oP ^ oQ
	dZ = af ^ oH
	d0 = base.I64_rotl(ag^om, g)
	oS = dM&(dZ^a) ^ d0
	d1 = base.I64_rotl(ad^os, l)
	d2 = base.I64_rotl(ac^ow, o)
	oT = d1 ^ dP&(d2^a)
	d3 = base.I64_rotl(af^oK, f)
	d4 = base.I64_rotl(ae^oC, b)
	oU = d3 ^ dQ&(d4^a)
	d5 = base.I64_rotl(ac^oy, i)
	d6 = base.I64_rotl(ag^oi, k)
	oV = d5 ^ dT&(d6^a)
	d7 = base.I64_rotl(ae^oA, p)
	d8 = base.I64_rotl(ad^oo, r)
	oW = d7 ^ dW&(d8^a)
	oX = oS ^ oT ^ oU ^ oV ^ oW
	ah = base.I64_rotl(oR, b) ^ oX
	oY = 2147483649
	oZ = dZ ^ dL&(dM^a) ^ oY
	d9 = ah ^ oZ
	o0 = d8&(d7^a) ^ dX
	o1 = d6&(d5^a) ^ dU
	o2 = d4&(d3^a) ^ dR
	o3 = dZ&(d0^a) ^ dK
	o4 = d2&(d1^a) ^ dN
	o5 = o0 ^ (o1 ^ (o2 ^ (o3 ^ o4)))
	ai = base.I64_rotl(o5, b) ^ oR
	o6 = d3&(dR^a) ^ dS
	ea = base.I64_rotl(ai^o6, z)
	o7 = d5&(dU^a) ^ dV
	o8 = d0&(dK^a) ^ dL
	o9 = d1&(dN^a) ^ dO
	pa = d7&(dX^a) ^ dY
	pb = o7 ^ (o8 ^ o9 ^ o6) ^ pa
	pc = dV&(dT^a) ^ d6
	pd = dS&(dQ^a) ^ d4
	pe = dO&(dP^a) ^ d2
	pf = dY&(dW^a) ^ d8
	pg = pc ^ (pd ^ (oZ ^ pe)) ^ pf
	aj = base.I64_rotl(pb, b) ^ pg
	eb = base.I64_rotl(aj^oN, h)
	ph = -9223372034707259263
	pi = d9 ^ ea&(eb^a) ^ ph
	ec = base.I64_rotl(pd^ah, u)
	ak = base.I64_rotl(pg, b) ^ o5
	ed = base.I64_rotl(ak^oT, n)
	al = base.I64_rotl(oX, b) ^ pb
	ee = base.I64_rotl(al^o3, o)
	pj = ec&(ed^a) ^ ee
	ef = base.I64_rotl(aj^oM, b)
	eg = base.I64_rotl(al^o2, s)
	eh = base.I64_rotl(ai^o9, e)
	pk = ef ^ eg&(eh^a)
	ei = base.I64_rotl(ak^oS, k)
	ej = base.I64_rotl(aj^oO, A)
	ek = base.I64_rotl(ah^pe, j)
	pl = ei ^ ej&(ek^a)
	el = base.I64_rotl(ai^o8, r)
	em = base.I64_rotl(ak^oU, w)
	en = base.I64_rotl(al^o4, q)
	pm = el ^ em&(en^a)
	pn = pi ^ pj ^ pk ^ pl ^ pm
	eo = base.I64_rotl(al^o1, y)
	ep = base.I64_rotl(ak^oW, g)
	po = eo ^ d9&(ep^a)
	eq = base.I64_rotl(ai^pa, l)
	er = base.I64_rotl(aj^oP, v)
	pp = ee&(eq^a) ^ er
	es = base.I64_rotl(ak^oV, t)
	et = base.I64_rotl(ah^pf, f)
	pq = es ^ ef&(et^a)
	eu = base.I64_rotl(ai^o7, B)
	ev = base.I64_rotl(al^o0, i)
	pr = eu ^ ei&(ev^a)
	ew = base.I64_rotl(aj^oQ, p)
	ex = base.I64_rotl(ah^pc, x)
	ps = el&(ew^a) ^ ex
	pt = po ^ pp ^ pq ^ pr ^ ps
	am = base.I64_rotl(pn, b) ^ pt
	pu = en&(el^a) ^ ew
	ey = base.I64_rotl(am^pu, g)
	pv = eh&(ef^a) ^ et
	pw = eb&(d9^a) ^ ep
	px = ed&(ee^a) ^ eq
	py = ek&(ei^a) ^ ev
	pz = pv ^ (pw ^ px) ^ py ^ pu
	pA = et&(es^a) ^ eg
	pB = ep&(eo^a) ^ ea
	pC = eq&(er^a) ^ ec
	pD = ev&(eu^a) ^ ej
	pE = ew&(ex^a) ^ em
	pF = pA ^ (pB ^ pC) ^ pD ^ pE
	an = base.I64_rotl(pz, b) ^ pF
	ez = base.I64_rotl(an^pr, y)
	pG = ex&(em^a) ^ en
	pH = eo&(ea^a) ^ eb
	pI = er&(ec^a) ^ ed
	pJ = es&(eg^a) ^ eh
	pK = eu&(ej^a) ^ ek
	pL = pG ^ (pH ^ pI ^ pJ ^ pK)
	ao = base.I64_rotl(pt, b) ^ pL
	eA = base.I64_rotl(ao^pA, z)
	pM = ey&(ez^a) ^ eA
	eB = base.I64_rotl(pE^ao, l)
	ap = base.I64_rotl(pF, b) ^ pn
	eC = base.I64_rotl(ap^pK, v)
	aq = base.I64_rotl(pL, b) ^ pz
	eD = base.I64_rotl(aq^pk, u)
	pN = eB&(eC^a) ^ eD
	eE = base.I64_rotl(an^pq, s)
	eF = base.I64_rotl(aq^pm, f)
	eG = base.I64_rotl(am^py, t)
	pO = eE ^ eF&(eG^a)
	eH = base.I64_rotl(ap^pJ, A)
	eI = base.I64_rotl(an^ps, i)
	eJ = base.I64_rotl(ao^pD, B)
	pP = eH ^ eI&(eJ^a)
	eK = base.I64_rotl(am^pv, w)
	eL = base.I64_rotl(ap^pG, p)
	eM = base.I64_rotl(aq^pl, x)
	pQ = eK ^ eL&(eM^a)
	pR = pM ^ pN ^ pO ^ pP ^ pQ
	eN = aq ^ pi
	eO = base.I64_rotl(ap^pI, h)
	pS = eN ^ eA&(eO^a) ^ -9223372036854743031
	eP = base.I64_rotl(an^po, o)
	eQ = base.I64_rotl(am^px, n)
	pT = eP ^ eD&(eQ^a)
	eR = base.I64_rotl(ap^pH, b)
	eS = base.I64_rotl(ao^pC, e)
	pU = eR ^ eE&(eS^a)
	eT = base.I64_rotl(am^pw, k)
	eU = base.I64_rotl(aq^pj, j)
	pV = eT ^ eH&(eU^a)
	eV = base.I64_rotl(ao^pB, r)
	eW = base.I64_rotl(an^pp, q)
	pW = eV ^ eK&(eW^a)
	pX = pS ^ pT ^ pU ^ pV ^ pW
	ar = base.I64_rotl(pR, b) ^ pX
	pY = eC&(eD^a) ^ eQ
	eX = base.I64_rotl(ar^pY, h)
	pZ = eM&(eK^a) ^ eW
	p0 = eJ&(eH^a) ^ eU
	p1 = ez&(eA^a) ^ eO
	p2 = eG&(eE^a) ^ eS
	p3 = pZ ^ (p0 ^ (p1 ^ pY ^ p2))
	p4 = eS&(eR^a) ^ eF
	p5 = eO&(eN^a) ^ ey
	p6 = eQ&(eP^a) ^ eB
	p7 = eU&(eT^a) ^ eI
	p8 = eW&(eV^a) ^ eL
	p9 = p4 ^ (p5 ^ p6) ^ p7 ^ p8
	as = base.I64_rotl(p3, b) ^ p9
	eY = as ^ pS
	qa = eV&(eL^a) ^ eM
	qb = eT&(eI^a) ^ eJ
	qc = eR&(eF^a) ^ eG
	qd = eN&(ey^a) ^ ez
	qe = eP&(eB^a) ^ eC
	qf = qa ^ (qb ^ (qc ^ (qd ^ qe)))
	at = qf ^ base.I64_rotl(pX, b)
	eZ = base.I64_rotl(at^p8, g)
	qg = eX&(eY^a) ^ eZ
	au = base.I64_rotl(qf, b) ^ p3
	e0 = base.I64_rotl(au^pQ, l)
	e1 = base.I64_rotl(at^p6, n)
	av = base.I64_rotl(p9, b) ^ pR
	e2 = base.I64_rotl(av^qd, o)
	qh = e0 ^ e1&(e2^a)
	e3 = base.I64_rotl(as^pW, f)
	e4 = base.I64_rotl(au^pN, e)
	e5 = base.I64_rotl(ar^p1, b)
	qi = e3 ^ e4&(e5^a)
	e6 = base.I64_rotl(av^qa, i)
	e7 = base.I64_rotl(as^pT, j)
	e8 = base.I64_rotl(at^p5, k)
	qj = e6 ^ e7&(e8^a)
	e9 = base.I64_rotl(ar^pZ, p)
	fa = base.I64_rotl(av^qe, q)
	fb = base.I64_rotl(au^pM, r)
	qk = e9 ^ fa&(fb^a)
	ql = qg ^ qh ^ qi ^ qj ^ qk
	fc = base.I64_rotl(au^pO, z)
	fd = base.I64_rotl(av^qb, y)
	qm = fc ^ eZ&(fd^a)
	fe = base.I64_rotl(as^pU, u)
	ff = base.I64_rotl(ar^p0, v)
	qn = fe ^ e0&(ff^a)
	fg = base.I64_rotl(av^qc, s)
	fh = base.I64_rotl(at^p7, t)
	qo = fg ^ e3&(fh^a)
	fi = base.I64_rotl(ar^p2, A)
	fj = base.I64_rotl(au^pP, B)
	qp = fi ^ e6&(fj^a)
	fk = base.I64_rotl(at^p4, w)
	fl = base.I64_rotl(as^pV, x)
	qq = fk ^ e9&(fl^a)
	qr = qm ^ qn ^ qo ^ qp ^ qq
	aw = base.I64_rotl(ql, b) ^ qr
	qs = e8&(e6^a) ^ fj
	fm = base.I64_rotl(aw^qs, y)
	qt = e5&(e3^a) ^ fh
	qu = eY&(eZ^a) ^ fd
	qv = e2&(e0^a) ^ ff
	qw = fb&(e9^a) ^ fl
	qx = qt ^ (qu ^ qv) ^ qs ^ qw
	qy = fl&(fk^a) ^ fa
	qz = fj&(fi^a) ^ e7
	qA = fd&(fc^a) ^ eX
	qB = ff&(fe^a) ^ e1
	qC = fh&(fg^a) ^ e4
	qD = qy ^ (qz ^ (qA ^ qB ^ qC))
	ax = base.I64_rotl(qx, b) ^ qD
	fn = base.I64_rotl(ax^qo, z)
	qE = fi&(e7^a) ^ e8
	qF = eY ^ fc&(eX^a) ^ 138
	qG = fe&(e1^a) ^ e2
	qH = fg&(e4^a) ^ e5
	qI = fk&(fa^a) ^ fb
	qJ = qE ^ (qF ^ qG ^ qH) ^ qI
	ay = qJ ^ base.I64_rotl(qr, b)
	fo = base.I64_rotl(ay^qB, h)
	qK = fm&(fn^a) ^ fo
	fp = base.I64_rotl(qz^ay, v)
	az = base.I64_rotl(qD, b) ^ ql
	fq = base.I64_rotl(az^qH, u)
	aA = base.I64_rotl(qJ, b) ^ qx
	fr = base.I64_rotl(aA^qh, n)
	qL = fp&(fq^a) ^ fr
	fs = base.I64_rotl(ax^qn, e)
	ft = base.I64_rotl(aA^qj, t)
	fu = base.I64_rotl(aw^qt, s)
	qM = fs ^ ft&(fu^a)
	fv = base.I64_rotl(az^qG, j)
	fw = base.I64_rotl(ax^qp, B)
	fx = base.I64_rotl(ay^qC, A)
	qN = fv ^ fw&(fx^a)
	fy = base.I64_rotl(aw^qv, q)
	fz = base.I64_rotl(az^qE, x)
	fA = base.I64_rotl(aA^qi, w)
	qO = fy ^ fz&(fA^a)
	qP = qK ^ qL ^ qM ^ qN ^ qO
	fB = az ^ qF
	fC = base.I64_rotl(aA^qk, g)
	qQ = fo&(fB^a) ^ fC
	fD = base.I64_rotl(ax^qq, l)
	fE = base.I64_rotl(aw^qu, o)
	qR = fD ^ fr&(fE^a)
	fF = base.I64_rotl(az^qI, f)
	fG = base.I64_rotl(ay^qA, b)
	qS = fF ^ fs&(fG^a)
	fH = base.I64_rotl(aw^qw, i)
	fI = base.I64_rotl(aA^qg, k)
	qT = fH ^ fv&(fI^a)
	fJ = base.I64_rotl(ay^qy, p)
	fK = base.I64_rotl(ax^qm, r)
	qU = fJ ^ fy&(fK^a)
	qV = qQ ^ qR ^ qS ^ qT ^ qU
	aB = base.I64_rotl(qP, b) ^ qV
	qW = fB ^ fn&(fo^a) ^ 136
	fL = aB ^ qW
	qX = fK&(fJ^a) ^ fz
	qY = fI&(fH^a) ^ fw
	qZ = fG&(fF^a) ^ ft
	q0 = fB&(fC^a) ^ fm
	q1 = fE&(fD^a) ^ fp
	q2 = qX ^ (qY ^ (qZ ^ (q0 ^ q1)))
	aC = base.I64_rotl(q2, b) ^ qP
	q3 = fF&(ft^a) ^ fu
	fM = base.I64_rotl(aC^q3, z)
	q4 = fH&(fw^a) ^ fx
	q5 = fC&(fm^a) ^ fn
	q6 = fD&(fp^a) ^ fq
	q7 = fJ&(fz^a) ^ fA
	q8 = q4 ^ (q5 ^ q6 ^ q3) ^ q7
	q9 = fx&(fv^a) ^ fI
	ra = fu&(fs^a) ^ fG
	rb = fq&(fr^a) ^ fE
	rc = fA&(fy^a) ^ fK
	rd = q9 ^ (ra ^ (qW ^ rb)) ^ rc
	aD = base.I64_rotl(q8, b) ^ rd
	fN = base.I64_rotl(aD^qL, h)
	re = fL ^ fM&(fN^a) ^ 2147516425
	fO = base.I64_rotl(ra^aB, u)
	aE = base.I64_rotl(rd, b) ^ q2
	fP = base.I64_rotl(aE^qR, n)
	aF = base.I64_rotl(qV, b) ^ q8
	fQ = base.I64_rotl(aF^q0, o)
	rf = fO&(fP^a) ^ fQ
	fR = base.I64_rotl(aD^qK, b)
	fS = base.I64_rotl(aF^qZ, s)
	fT = base.I64_rotl(aC^q6, e)
	rg = fR ^ fS&(fT^a)
	fU = base.I64_rotl(aE^qQ, k)
	fV = base.I64_rotl(aD^qM, A)
	fW = base.I64_rotl(aB^rb, j)
	rh = fU ^ fV&(fW^a)
	fX = base.I64_rotl(aC^q5, r)
	fY = base.I64_rotl(aE^qS, w)
	fZ = base.I64_rotl(aF^q1, q)
	ri = fX ^ fY&(fZ^a)
	rj = re ^ rf ^ rg ^ rh ^ ri
	f0 = base.I64_rotl(aF^qY, y)
	f1 = base.I64_rotl(aE^qU, g)
	rk = f0 ^ fL&(f1^a)
	f2 = base.I64_rotl(aC^q7, l)
	f3 = base.I64_rotl(aD^qN, v)
	rl = fQ&(f2^a) ^ f3
	f4 = base.I64_rotl(aE^qT, t)
	f5 = base.I64_rotl(aB^rc, f)
	rm = f4 ^ fR&(f5^a)
	f6 = base.I64_rotl(aC^q4, B)
	f7 = base.I64_rotl(aF^qX, i)
	rn = f6 ^ fU&(f7^a)
	f8 = base.I64_rotl(aD^qO, p)
	f9 = base.I64_rotl(aB^q9, x)
	ro = fX&(f8^a) ^ f9
	rp = rk ^ rl ^ rm ^ rn ^ ro
	aG = base.I64_rotl(rj, b) ^ rp
	rq = fZ&(fX^a) ^ f8
	ga = base.I64_rotl(aG^rq, g)
	rr = fT&(fR^a) ^ f5
	rs = fN&(fL^a) ^ f1
	rt = fP&(fQ^a) ^ f2
	ru = fW&(fU^a) ^ f7
	rv = rr ^ (rs ^ rt) ^ ru ^ rq
	rw = f5&(f4^a) ^ fS
	rx = f1&(f0^a) ^ fM
	ry = f2&(f3^a) ^ fO
	rz = f7&(f6^a) ^ fV
	rA = f8&(f9^a) ^ fY
	rB = rw ^ (rx ^ ry) ^ rz ^ rA
	aH = base.I64_rotl(rv, b) ^ rB
	gb = base.I64_rotl(aH^rn, y)
	rC = f9&(fY^a) ^ fZ
	rD = f0&(fM^a) ^ fN
	rE = f3&(fO^a) ^ fP
	rF = f4&(fS^a) ^ fT
	rG = f6&(fV^a) ^ fW
	rH = rC ^ (rD ^ rE ^ rF ^ rG)
	aI = base.I64_rotl(rp, b) ^ rH
	gc = base.I64_rotl(aI^rw, z)
	rI = ga&(gb^a) ^ gc
	gd = base.I64_rotl(rA^aI, l)
	aJ = base.I64_rotl(rB, b) ^ rj
	ge = base.I64_rotl(aJ^rG, v)
	aK = base.I64_rotl(rH, b) ^ rv
	gf = base.I64_rotl(aK^rg, u)
	rJ = gd&(ge^a) ^ gf
	gg = base.I64_rotl(aH^rm, s)
	gh = base.I64_rotl(aK^ri, f)
	gi = base.I64_rotl(aG^ru, t)
	rK = gg ^ gh&(gi^a)
	gj = base.I64_rotl(aJ^rF, A)
	gk = base.I64_rotl(aH^ro, i)
	gl = base.I64_rotl(aI^rz, B)
	rL = gj ^ gk&(gl^a)
	gm = base.I64_rotl(aG^rr, w)
	gn = base.I64_rotl(aJ^rC, p)
	gp = base.I64_rotl(aK^rh, x)
	rM = gm ^ gn&(gp^a)
	rN = rI ^ rJ ^ rK ^ rL ^ rM
	gq = aK ^ re
	gr = base.I64_rotl(aJ^rE, h)
	rO = gq ^ gc&(gr^a) ^ 2147483658
	gs = base.I64_rotl(aH^rk, o)
	gt = base.I64_rotl(aG^rt, n)
	rP = gs ^ gf&(gt^a)
	gu = base.I64_rotl(aJ^rD, b)
	gv = base.I64_rotl(aI^ry, e)
	rQ = gu ^ gg&(gv^a)
	gw = base.I64_rotl(aG^rs, k)
	gx = base.I64_rotl(aK^rf, j)
	rR = gw ^ gj&(gx^a)
	gy = base.I64_rotl(aI^rx, r)
	gz = base.I64_rotl(aH^rl, q)
	rS = gy ^ gm&(gz^a)
	rT = rO ^ rP ^ rQ ^ rR ^ rS
	aL = base.I64_rotl(rN, b) ^ rT
	rU = ge&(gf^a) ^ gt
	gA = base.I64_rotl(aL^rU, h)
	rV = gp&(gm^a) ^ gz
	rW = gl&(gj^a) ^ gx
	rX = gb&(gc^a) ^ gr
	rY = gi&(gg^a) ^ gv
	rZ = rV ^ (rW ^ (rX ^ rU ^ rY))
	r0 = gv&(gu^a) ^ gh
	r1 = gr&(gq^a) ^ ga
	r2 = gt&(gs^a) ^ gd
	r3 = gx&(gw^a) ^ gk
	r4 = gz&(gy^a) ^ gn
	r5 = r0 ^ (r1 ^ r2) ^ r3 ^ r4
	aM = base.I64_rotl(rZ, b) ^ r5
	gB = aM ^ rO
	r6 = gy&(gn^a) ^ gp
	r7 = gw&(gk^a) ^ gl
	r8 = gu&(gh^a) ^ gi
	r9 = gq&(ga^a) ^ gb
	sa = gs&(gd^a) ^ ge
	sb = r6 ^ (r7 ^ (r8 ^ (r9 ^ sa)))
	aN = sb ^ base.I64_rotl(rT, b)
	gC = base.I64_rotl(aN^r4, g)
	sc = gA&(gB^a) ^ gC
	aO = base.I64_rotl(sb, b) ^ rZ
	gD = base.I64_rotl(aO^rM, l)
	gE = base.I64_rotl(aN^r2, n)
	aP = base.I64_rotl(r5, b) ^ rN
	gF = base.I64_rotl(aP^r9, o)
	sd = gD ^ gE&(gF^a)
	gG = base.I64_rotl(aM^rS, f)
	gH = base.I64_rotl(aO^rJ, e)
	gI = base.I64_rotl(aL^rX, b)
	se = gG ^ gH&(gI^a)
	gJ = base.I64_rotl(aP^r6, i)
	gK = base.I64_rotl(aM^rP, j)
	gL = base.I64_rotl(aN^r1, k)
	sf = gJ ^ gK&(gL^a)
	gM = base.I64_rotl(aL^rV, p)
	gN = base.I64_rotl(aP^sa, q)
	gO = base.I64_rotl(aO^rI, r)
	sg = gM ^ gN&(gO^a)
	sh = sc ^ sd ^ se ^ sf ^ sg
	gP = base.I64_rotl(aO^rK, z)
	gQ = base.I64_rotl(aP^r7, y)
	si = gP ^ gC&(gQ^a)
	gR = base.I64_rotl(aM^rQ, u)
	gS = base.I64_rotl(aL^rW, v)
	sj = gR ^ gD&(gS^a)
	gT = base.I64_rotl(aP^r8, s)
	gU = base.I64_rotl(aN^r3, t)
	sk = gT ^ gG&(gU^a)
	gV = base.I64_rotl(aL^rY, A)
	gW = base.I64_rotl(aO^rL, B)
	sl = gV ^ gJ&(gW^a)
	gX = base.I64_rotl(aN^r0, w)
	gY = base.I64_rotl(aM^rR, x)
	sm = gX ^ gM&(gY^a)
	sn = si ^ sj ^ sk ^ sl ^ sm
	aQ = base.I64_rotl(sh, b) ^ sn
	so = gL&(gJ^a) ^ gW
	gZ = base.I64_rotl(aQ^so, y)
	sp = gI&(gG^a) ^ gU
	sq = gB&(gC^a) ^ gQ
	sr = gF&(gD^a) ^ gS
	ss = gO&(gM^a) ^ gY
	st = sp ^ (sq ^ sr) ^ so ^ ss
	su = gY&(gX^a) ^ gN
	sv = gW&(gV^a) ^ gK
	sw = gQ&(gP^a) ^ gA
	sx = gS&(gR^a) ^ gE
	sy = gU&(gT^a) ^ gH
	sz = su ^ (sv ^ (sw ^ sx ^ sy))
	aR = base.I64_rotl(st, b) ^ sz
	g0 = base.I64_rotl(aR^sk, z)
	sA = gV&(gK^a) ^ gL
	sB = gB ^ gP&(gA^a) ^ 2147516555
	sC = gR&(gE^a) ^ gF
	sD = gT&(gH^a) ^ gI
	sE = gX&(gN^a) ^ gO
	sF = sA ^ (sB ^ sC ^ sD) ^ sE
	aS = sF ^ base.I64_rotl(sn, b)
	g1 = base.I64_rotl(aS^sx, h)
	sG = gZ&(g0^a) ^ g1
	g2 = base.I64_rotl(sv^aS, v)
	aT = base.I64_rotl(sz, b) ^ sh
	g3 = base.I64_rotl(aT^sD, u)
	aU = base.I64_rotl(sF, b) ^ st
	g4 = base.I64_rotl(aU^sd, n)
	sH = g2&(g3^a) ^ g4
	g5 = base.I64_rotl(aR^sj, e)
	g6 = base.I64_rotl(aU^sf, t)
	g7 = base.I64_rotl(aQ^sp, s)
	sI = g5 ^ g6&(g7^a)
	g8 = base.I64_rotl(aT^sC, j)
	g9 = base.I64_rotl(aR^sl, B)
	ha = base.I64_rotl(aS^sy, A)
	sJ = g8 ^ g9&(ha^a)
	hb = base.I64_rotl(aQ^sr, q)
	hc = base.I64_rotl(aT^sA, x)
	hd = base.I64_rotl(aU^se, w)
	sK = hb ^ hc&(hd^a)
	sL = sG ^ sH ^ sI ^ sJ ^ sK
	he = aT ^ sB
	hf = base.I64_rotl(aU^sg, g)
	sM = g1&(he^a) ^ hf
	hg = base.I64_rotl(aR^sm, l)
	hh = base.I64_rotl(aQ^sq, o)
	sN = hg ^ g4&(hh^a)
	hi = base.I64_rotl(aT^sE, f)
	hj = base.I64_rotl(aS^sw, b)
	sO = hi ^ g5&(hj^a)
	hk = base.I64_rotl(aQ^ss, i)
	hl = base.I64_rotl(aU^sc, k)
	sP = hk ^ g8&(hl^a)
	hm = base.I64_rotl(aS^su, p)
	hn = base.I64_rotl(aR^si, r)
	sQ = hm ^ hb&(hn^a)
	sR = sM ^ sN ^ sO ^ sP ^ sQ
	aV = base.I64_rotl(sL, b) ^ sR
	sS = he ^ g0&(g1^a) ^ -9223372036854775669
	ho = aV ^ sS
	sT = hn&(hm^a) ^ hc
	sU = hl&(hk^a) ^ g9
	sV = hj&(hi^a) ^ g6
	sW = he&(hf^a) ^ gZ
	sX = hh&(hg^a) ^ g2
	sY = sT ^ (sU ^ (sV ^ (sW ^ sX)))
	aW = base.I64_rotl(sY, b) ^ sL
	sZ = hi&(g6^a) ^ g7
	hp = base.I64_rotl(aW^sZ, z)
	s0 = hk&(g9^a) ^ ha
	s1 = hf&(gZ^a) ^ g0
	s2 = hg&(g2^a) ^ g3
	s3 = hm&(hc^a) ^ hd
	s4 = s0 ^ (s1 ^ s2 ^ sZ) ^ s3
	s5 = ha&(g8^a) ^ hl
	s6 = g7&(g5^a) ^ hj
	s7 = g3&(g4^a) ^ hh
	s8 = hd&(hb^a) ^ hn
	s9 = s5 ^ (s6 ^ (sS ^ s7)) ^ s8
	aX = base.I64_rotl(s4, b) ^ s9
	hq = base.I64_rotl(aX^sH, h)
	ta = ho ^ hp&(hq^a) ^ -9223372036854742903
	hr = base.I64_rotl(s6^aV, u)
	aY = base.I64_rotl(s9, b) ^ sY
	hs = base.I64_rotl(aY^sN, n)
	aZ = base.I64_rotl(sR, b) ^ s4
	ht = base.I64_rotl(aZ^sW, o)
	tb = hr&(hs^a) ^ ht
	hu = base.I64_rotl(aX^sG, b)
	hv = base.I64_rotl(aZ^sV, s)
	hw = base.I64_rotl(aW^s2, e)
	tc = hu ^ hv&(hw^a)
	hx = base.I64_rotl(aY^sM, k)
	hy = base.I64_rotl(aX^sI, A)
	hz = base.I64_rotl(aV^s7, j)
	td = hx ^ hy&(hz^a)
	hA = base.I64_rotl(aW^s1, r)
	hB = base.I64_rotl(aY^sO, w)
	hC = base.I64_rotl(aZ^sX, q)
	te = hA ^ hB&(hC^a)
	tf = ta ^ tb ^ tc ^ td ^ te
	hD = base.I64_rotl(aZ^sU, y)
	hE = base.I64_rotl(aY^sQ, g)
	tg = hD ^ ho&(hE^a)
	hF = base.I64_rotl(aW^s3, l)
	hG = base.I64_rotl(aX^sJ, v)
	th = ht&(hF^a) ^ hG
	hH = base.I64_rotl(aY^sP, t)
	hI = base.I64_rotl(aV^s8, f)
	ti = hH ^ hu&(hI^a)
	hJ = base.I64_rotl(aW^s0, B)
	hK = base.I64_rotl(aZ^sT, i)
	tj = hJ ^ hx&(hK^a)
	hL = base.I64_rotl(aX^sK, p)
	hM = base.I64_rotl(aV^s5, x)
	tk = hA&(hL^a) ^ hM
	tl = tg ^ th ^ ti ^ tj ^ tk
	a0 = base.I64_rotl(tf, b) ^ tl
	tm = hC&(hA^a) ^ hL
	hN = base.I64_rotl(a0^tm, g)
	tn = hw&(hu^a) ^ hI
	to = hq&(ho^a) ^ hE
	tp = hs&(ht^a) ^ hF
	tq = hz&(hx^a) ^ hK
	tr = tn ^ (to ^ tp) ^ tq ^ tm
	ts = hI&(hH^a) ^ hv
	tt = hE&(hD^a) ^ hp
	tu = hF&(hG^a) ^ hr
	tv = hK&(hJ^a) ^ hy
	tw = hL&(hM^a) ^ hB
	tx = ts ^ (tt ^ tu) ^ tv ^ tw
	a1 = base.I64_rotl(tr, b) ^ tx
	hO = base.I64_rotl(a1^tj, y)
	ty = hM&(hB^a) ^ hC
	tz = hD&(hp^a) ^ hq
	tA = hG&(hr^a) ^ hs
	tB = hH&(hv^a) ^ hw
	tC = hJ&(hy^a) ^ hz
	tD = ty ^ (tz ^ tA ^ tB ^ tC)
	a2 = base.I64_rotl(tl, b) ^ tD
	hP = base.I64_rotl(a2^ts, z)
	tE = hN&(hO^a) ^ hP
	hQ = base.I64_rotl(tw^a2, l)
	a3 = base.I64_rotl(tx, b) ^ tf
	hR = base.I64_rotl(a3^tC, v)
	a4 = base.I64_rotl(tD, b) ^ tr
	hS = base.I64_rotl(a4^tc, u)
	tF = hQ&(hR^a) ^ hS
	hT = base.I64_rotl(a1^ti, s)
	hU = base.I64_rotl(a4^te, f)
	hV = base.I64_rotl(a0^tq, t)
	tG = hT ^ hU&(hV^a)
	hW = base.I64_rotl(a3^tB, A)
	hX = base.I64_rotl(a1^tk, i)
	hY = base.I64_rotl(a2^tv, B)
	tH = hW ^ hX&(hY^a)
	hZ = base.I64_rotl(a0^tn, w)
	h0 = base.I64_rotl(a3^ty, p)
	h1 = base.I64_rotl(a4^td, x)
	tI = hZ ^ h0&(h1^a)
	tJ = tE ^ tF ^ tG ^ tH ^ tI
	h2 = a4 ^ ta
	h3 = base.I64_rotl(a3^tA, h)
	tK = h2 ^ hP&(h3^a) ^ -9223372036854743037
	h4 = base.I64_rotl(a1^tg, o)
	h5 = base.I64_rotl(a0^tp, n)
	tL = h4 ^ hS&(h5^a)
	h6 = base.I64_rotl(a3^tz, b)
	h7 = base.I64_rotl(a2^tu, e)
	tM = h6 ^ hT&(h7^a)
	h8 = base.I64_rotl(a0^to, k)
	h9 = base.I64_rotl(a4^tb, j)
	tN = h8 ^ hW&(h9^a)
	ia = base.I64_rotl(a2^tt, r)
	ib = base.I64_rotl(a1^th, q)
	tO = ia ^ hZ&(ib^a)
	tP = tK ^ tL ^ tM ^ tN ^ tO
	a5 = base.I64_rotl(tJ, b) ^ tP
	tQ = hR&(hS^a) ^ h5
	ic = base.I64_rotl(a5^tQ, h)
	tR = h1&(hZ^a) ^ ib
	tS = hY&(hW^a) ^ h9
	tT = hO&(hP^a) ^ h3
	tU = hV&(hT^a) ^ h7
	tV = tR ^ (tS ^ (tT ^ tQ ^ tU))
	tW = h7&(h6^a) ^ hU
	tX = h3&(h2^a) ^ hN
	tY = h5&(h4^a) ^ hQ
	tZ = h9&(h8^a) ^ hX
	t0 = ib&(ia^a) ^ h0
	t1 = tW ^ (tX ^ tY) ^ tZ ^ t0
	a6 = base.I64_rotl(tV, b) ^ t1
	id = a6 ^ tK
	t2 = ia&(h0^a) ^ h1
	t3 = h8&(hX^a) ^ hY
	t4 = h6&(hU^a) ^ hV
	t5 = h2&(hN^a) ^ hO
	t6 = h4&(hQ^a) ^ hR
	t7 = t2 ^ (t3 ^ (t4 ^ (t5 ^ t6)))
	a7 = t7 ^ base.I64_rotl(tP, b)
	ie = base.I64_rotl(a7^t0, g)
	t8 = ic&(id^a) ^ ie
	a8 = base.I64_rotl(t7, b) ^ tV
	ig = base.I64_rotl(a8^tI, l)
	ih = base.I64_rotl(a7^tY, n)
	a9 = base.I64_rotl(t1, b) ^ tJ
	ii = base.I64_rotl(a9^t5, o)
	t9 = ig ^ ih&(ii^a)
	ij = base.I64_rotl(a6^tO, f)
	ik = base.I64_rotl(a8^tF, e)
	il = base.I64_rotl(a5^tT, b)
	ua = ij ^ ik&(il^a)
	im = base.I64_rotl(a9^t2, i)
	in = base.I64_rotl(a6^tL, j)
	io = base.I64_rotl(a7^tX, k)
	ub = im ^ in&(io^a)
	ip = base.I64_rotl(a5^tR, p)
	iq = base.I64_rotl(a9^t6, q)
	ir = base.I64_rotl(a8^tE, r)
	uc = ip ^ iq&(ir^a)
	ud = t8 ^ t9 ^ ua ^ ub ^ uc
	is = base.I64_rotl(a8^tG, z)
	it = base.I64_rotl(a9^t3, y)
	ue = is ^ ie&(it^a)
	iu = base.I64_rotl(a6^tM, u)
	iv = base.I64_rotl(a5^tS, v)
	uf = iu ^ ig&(iv^a)
	iw = base.I64_rotl(a9^t4, s)
	ix = base.I64_rotl(a7^tZ, t)
	ug = iw ^ ij&(ix^a)
	iy = base.I64_rotl(a5^tU, A)
	iz = base.I64_rotl(a8^tH, B)
	uh = iy ^ im&(iz^a)
	iA = base.I64_rotl(a7^tW, w)
	iB = base.I64_rotl(a6^tN, x)
	ui = iA ^ ip&(iB^a)
	uj = ue ^ uf ^ ug ^ uh ^ ui
	ba = base.I64_rotl(ud, b) ^ uj
	uk = io&(im^a) ^ iz
	iC = base.I64_rotl(ba^uk, y)
	ul = il&(ij^a) ^ ix
	um = id&(ie^a) ^ it
	un = ii&(ig^a) ^ iv
	uo = ir&(ip^a) ^ iB
	up = ul ^ (um ^ un) ^ uk ^ uo
	uq = iB&(iA^a) ^ iq
	ur = iz&(iy^a) ^ in
	us = it&(is^a) ^ ic
	ut = iv&(iu^a) ^ ih
	uu = ix&(iw^a) ^ ik
	uv = uq ^ (ur ^ (us ^ ut ^ uu))
	bb = base.I64_rotl(up, b) ^ uv
	iD = base.I64_rotl(bb^ug, z)
	uw = iy&(in^a) ^ io
	ux = id ^ is&(ic^a) ^ -9223372036854743038
	uy = iu&(ih^a) ^ ii
	uz = iw&(ik^a) ^ il
	uA = iA&(iq^a) ^ ir
	uB = uw ^ (ux ^ uy ^ uz) ^ uA
	bc = uB ^ base.I64_rotl(uj, b)
	iE = base.I64_rotl(bc^ut, h)
	uC = iC&(iD^a) ^ iE
	iF = base.I64_rotl(ur^bc, v)
	bd = base.I64_rotl(uv, b) ^ ud
	iG = base.I64_rotl(bd^uz, u)
	be = base.I64_rotl(uB, b) ^ up
	iH = base.I64_rotl(be^t9, n)
	uD = iF&(iG^a) ^ iH
	iI = base.I64_rotl(bb^uf, e)
	iJ = base.I64_rotl(be^ub, t)
	iK = base.I64_rotl(ba^ul, s)
	uE = iI ^ iJ&(iK^a)
	iL = base.I64_rotl(bd^uy, j)
	iM = base.I64_rotl(bb^uh, B)
	iN = base.I64_rotl(bc^uu, A)
	uF = iL ^ iM&(iN^a)
	iO = base.I64_rotl(ba^un, q)
	iP = base.I64_rotl(bd^uw, x)
	iQ = base.I64_rotl(be^ua, w)
	uG = iO ^ iP&(iQ^a)
	uH = uC ^ uD ^ uE ^ uF ^ uG
	iR = bd ^ ux
	iS = base.I64_rotl(be^uc, g)
	uI = iE&(iR^a) ^ iS
	iT = base.I64_rotl(bb^ui, l)
	iU = base.I64_rotl(ba^um, o)
	uJ = iT ^ iH&(iU^a)
	iV = base.I64_rotl(bd^uA, f)
	iW = base.I64_rotl(bc^us, b)
	uK = iV ^ iI&(iW^a)
	iX = base.I64_rotl(ba^uo, i)
	iY = base.I64_rotl(be^t8, k)
	uL = iX ^ iL&(iY^a)
	iZ = base.I64_rotl(bc^uq, p)
	i0 = base.I64_rotl(bb^ue, r)
	uM = iZ ^ iO&(i0^a)
	uN = uI ^ uJ ^ uK ^ uL ^ uM
	bf = base.I64_rotl(uH, b) ^ uN
	uO = iR ^ iD&(iE^a) ^ -9223372036854775680
	i1 = bf ^ uO
	uP = i0&(iZ^a) ^ iP
	uQ = iY&(iX^a) ^ iM
	uR = iW&(iV^a) ^ iJ
	uS = iR&(iS^a) ^ iC
	uT = iU&(iT^a) ^ iF
	uU = uP ^ (uQ ^ (uR ^ (uS ^ uT)))
	bg = base.I64_rotl(uU, b) ^ uH
	uV = iV&(iJ^a) ^ iK
	i2 = base.I64_rotl(bg^uV, z)
	uW = iX&(iM^a) ^ iN
	uX = iS&(iC^a) ^ iD
	uY = iT&(iF^a) ^ iG
	uZ = iZ&(iP^a) ^ iQ
	u0 = uW ^ (uX ^ uY ^ uV) ^ uZ
	u1 = iN&(iL^a) ^ iY
	u2 = iK&(iI^a) ^ iW
	u3 = iG&(iH^a) ^ iU
	u4 = iQ&(iO^a) ^ i0
	u5 = u1 ^ (u2 ^ (uO ^ u3)) ^ u4
	bh = base.I64_rotl(u0, b) ^ u5
	i3 = base.I64_rotl(bh^uD, h)
	u6 = i1 ^ i2&(i3^a) ^ 32778
	i4 = base.I64_rotl(u2^bf, u)
	bi = base.I64_rotl(u5, b) ^ uU
	i5 = base.I64_rotl(bi^uJ, n)
	bj = base.I64_rotl(uN, b) ^ u0
	i6 = base.I64_rotl(bj^uS, o)
	u7 = i4&(i5^a) ^ i6
	i7 = base.I64_rotl(bh^uC, b)
	i8 = base.I64_rotl(bj^uR, s)
	i9 = base.I64_rotl(bg^uY, e)
	u8 = i7 ^ i8&(i9^a)
	ja = base.I64_rotl(bi^uI, k)
	jb = base.I64_rotl(bh^uE, A)
	jc = base.I64_rotl(bf^u3, j)
	u9 = ja ^ jb&(jc^a)
	jd = base.I64_rotl(bg^uX, r)
	je = base.I64_rotl(bi^uK, w)
	jf = base.I64_rotl(bj^uT, q)
	va = jd ^ je&(jf^a)
	vb = u6 ^ u7 ^ u8 ^ u9 ^ va
	jg = base.I64_rotl(bj^uQ, y)
	jh = base.I64_rotl(bi^uM, g)
	vc = jg ^ i1&(jh^a)
	ji = base.I64_rotl(bg^uZ, l)
	jj = base.I64_rotl(bh^uF, v)
	vd = i6&(ji^a) ^ jj
	jk = base.I64_rotl(bi^uL, t)
	jl = base.I64_rotl(bf^u4, f)
	ve = jk ^ i7&(jl^a)
	jm = base.I64_rotl(bg^uW, B)
	jn = base.I64_rotl(bj^uP, i)
	vf = jm ^ ja&(jn^a)
	jo = base.I64_rotl(bh^uG, p)
	jp = base.I64_rotl(bf^u1, x)
	vg = jd&(jo^a) ^ jp
	vh = vc ^ vd ^ ve ^ vf ^ vg
	bk = base.I64_rotl(vb, b) ^ vh
	vi = jf&(jd^a) ^ jo
	jq = base.I64_rotl(bk^vi, g)
	vj = i9&(i7^a) ^ jl
	vk = i3&(i1^a) ^ jh
	vl = i5&(i6^a) ^ ji
	vm = jc&(ja^a) ^ jn
	vn = vj ^ (vk ^ vl) ^ vm ^ vi
	vo = jl&(jk^a) ^ i8
	vp = jh&(jg^a) ^ i2
	vq = ji&(jj^a) ^ i4
	vr = jn&(jm^a) ^ jb
	vs = jo&(jp^a) ^ je
	vt = vo ^ (vp ^ vq) ^ vr ^ vs
	bl = base.I64_rotl(vn, b) ^ vt
	jr = base.I64_rotl(bl^vf, y)
	vu = jp&(je^a) ^ jf
	vv = jg&(i2^a) ^ i3
	vw = jj&(i4^a) ^ i5
	vx = jk&(i8^a) ^ i9
	vy = jm&(jb^a) ^ jc
	vz = vu ^ (vv ^ vw ^ vx ^ vy)
	bm = base.I64_rotl(vh, b) ^ vz
	js = base.I64_rotl(bm^vo, z)
	vA = jq&(jr^a) ^ js
	jt = base.I64_rotl(vs^bm, l)
	bn = base.I64_rotl(vt, b) ^ vb
	ju = base.I64_rotl(bn^vy, v)
	bo = base.I64_rotl(vz, b) ^ vn
	jv = base.I64_rotl(bo^u8, u)
	vB = jt&(ju^a) ^ jv
	jw = base.I64_rotl(bl^ve, s)
	jx = base.I64_rotl(bo^va, f)
	jy = base.I64_rotl(bk^vm, t)
	vC = jw ^ jx&(jy^a)
	jz = base.I64_rotl(bn^vx, A)
	jA = base.I64_rotl(bl^vg, i)
	jB = base.I64_rotl(bm^vr, B)
	vD = jz ^ jA&(jB^a)
	jC = base.I64_rotl(bk^vj, w)
	jD = base.I64_rotl(bn^vu, p)
	jE = base.I64_rotl(bo^u9, x)
	vE = jC ^ jD&(jE^a)
	vF = vA ^ vB ^ vC ^ vD ^ vE
	jF = bo ^ u6
	jG = base.I64_rotl(bn^vw, h)
	vG = jF ^ js&(jG^a) ^ -9223372034707292150
	jH = base.I64_rotl(bl^vc, o)
	jI = base.I64_rotl(bk^vl, n)
	vH = jH ^ jv&(jI^a)
	jJ = base.I64_rotl(bn^vv, b)
	jK = base.I64_rotl(bm^vq, e)
	vI = jJ ^ jw&(jK^a)
	jL = base.I64_rotl(bk^vk, k)
	jM = base.I64_rotl(bo^u7, j)
	vJ = jL ^ jz&(jM^a)
	jN = base.I64_rotl(bm^vp, r)
	jO = base.I64_rotl(bl^vd, q)
	vK = jN ^ jC&(jO^a)
	vL = vG ^ vH ^ vI ^ vJ ^ vK
	bp = base.I64_rotl(vF, b) ^ vL
	vM = ju&(jv^a) ^ jI
	jP = base.I64_rotl(bp^vM, h)
	vN = jE&(jC^a) ^ jO
	vO = jB&(jz^a) ^ jM
	vP = jr&(js^a) ^ jG
	vQ = jy&(jw^a) ^ jK
	vR = vN ^ (vO ^ (vP ^ vM ^ vQ))
	vS = jK&(jJ^a) ^ jx
	vT = jG&(jF^a) ^ jq
	vU = jI&(jH^a) ^ jt
	vV = jM&(jL^a) ^ jA
	vW = jO&(jN^a) ^ jD
	vX = vS ^ (vT ^ vU) ^ vV ^ vW
	bq = base.I64_rotl(vR, b) ^ vX
	jQ = bq ^ vG
	vY = jN&(jD^a) ^ jE
	vZ = jL&(jA^a) ^ jB
	v0 = jJ&(jx^a) ^ jy
	v1 = jF&(jq^a) ^ jr
	v2 = jH&(jt^a) ^ ju
	v3 = vY ^ (vZ ^ (v0 ^ (v1 ^ v2)))
	br = v3 ^ base.I64_rotl(vL, b)
	jR = base.I64_rotl(br^vW, g)
	v4 = jP&(jQ^a) ^ jR
	bs = base.I64_rotl(v3, b) ^ vR
	jS = base.I64_rotl(bs^vE, l)
	jT = base.I64_rotl(br^vU, n)
	bt = base.I64_rotl(vX, b) ^ vF
	jU = base.I64_rotl(bt^v1, o)
	v5 = jS ^ jT&(jU^a)
	jV = base.I64_rotl(bq^vK, f)
	jW = base.I64_rotl(bs^vB, e)
	jX = base.I64_rotl(bp^vP, b)
	v6 = jV ^ jW&(jX^a)
	jY = base.I64_rotl(bt^vY, i)
	jZ = base.I64_rotl(bq^vH, j)
	j0 = base.I64_rotl(br^vT, k)
	v7 = jY ^ jZ&(j0^a)
	j1 = base.I64_rotl(bp^vN, p)
	j2 = base.I64_rotl(bt^v2, q)
	j3 = base.I64_rotl(bs^vA, r)
	v8 = j1 ^ j2&(j3^a)
	v9 = v4 ^ v5 ^ v6 ^ v7 ^ v8
	j4 = base.I64_rotl(bs^vC, z)
	j5 = base.I64_rotl(bt^vZ, y)
	wa = j4 ^ jR&(j5^a)
	j6 = base.I64_rotl(bq^vI, u)
	j7 = base.I64_rotl(bp^vO, v)
	wb = j6 ^ jS&(j7^a)
	j8 = base.I64_rotl(bt^v0, s)
	j9 = base.I64_rotl(br^vV, t)
	wc = j8 ^ jV&(j9^a)
	ka = base.I64_rotl(bp^vQ, A)
	kb = base.I64_rotl(bs^vD, B)
	wd = ka ^ jY&(kb^a)
	kc = base.I64_rotl(br^vS, w)
	kd = base.I64_rotl(bq^vJ, x)
	we = kc ^ j1&(kd^a)
	wf = wa ^ wb ^ wc ^ wd ^ we
	bu = base.I64_rotl(v9, b) ^ wf
	wg = j0&(jY^a) ^ kb
	ke = base.I64_rotl(bu^wg, y)
	wh = jX&(jV^a) ^ j9
	wi = jQ&(jR^a) ^ j5
	wj = jU&(jS^a) ^ j7
	wk = j3&(j1^a) ^ kd
	wl = wh ^ (wi ^ wj) ^ wg ^ wk
	wm = kd&(kc^a) ^ j2
	wn = kb&(ka^a) ^ jZ
	wo = j5&(j4^a) ^ jP
	wp = j7&(j6^a) ^ jT
	wq = j9&(j8^a) ^ jW
	wr = wm ^ (wn ^ (wo ^ wp ^ wq))
	bv = base.I64_rotl(wl, b) ^ wr
	kf = base.I64_rotl(bv^wc, z)
	ws = ka&(jZ^a) ^ j0
	wt = jQ ^ j4&(jP^a) ^ ph
	wu = j6&(jT^a) ^ jU
	wv = j8&(jW^a) ^ jX
	ww = kc&(j2^a) ^ j3
	wx = ws ^ (wt ^ wu ^ wv) ^ ww
	bw = wx ^ base.I64_rotl(wf, b)
	kg = base.I64_rotl(bw^wp, h)
	wy = ke&(kf^a) ^ kg
	kh = base.I64_rotl(wn^bw, v)
	bx = base.I64_rotl(wr, b) ^ v9
	ki = base.I64_rotl(bx^wv, u)
	by = base.I64_rotl(wx, b) ^ wl
	kj = base.I64_rotl(by^v5, n)
	wz = kh&(ki^a) ^ kj
	kk = base.I64_rotl(bv^wb, e)
	kl = base.I64_rotl(by^v7, t)
	km = base.I64_rotl(bu^wh, s)
	wA = kk ^ kl&(km^a)
	kn = base.I64_rotl(bx^wu, j)
	ko = base.I64_rotl(bv^wd, B)
	kp = base.I64_rotl(bw^wq, A)
	wB = kn ^ ko&(kp^a)
	kq = base.I64_rotl(bu^wj, q)
	kr = base.I64_rotl(bx^ws, x)
	ks = base.I64_rotl(by^v6, w)
	wC = kq ^ kr&(ks^a)
	wD = wy ^ wz ^ wA ^ wB ^ wC
	kt = bx ^ wt
	ku = base.I64_rotl(by^v8, g)
	wE = kg&(kt^a) ^ ku
	kv = base.I64_rotl(bv^we, l)
	kw = base.I64_rotl(bu^wi, o)
	wF = kv ^ kj&(kw^a)
	kx = base.I64_rotl(bx^ww, f)
	ky = base.I64_rotl(bw^wo, b)
	wG = kx ^ kk&(ky^a)
	kz = base.I64_rotl(bu^wk, i)
	kA = base.I64_rotl(by^v4, k)
	wH = kz ^ kn&(kA^a)
	kB = base.I64_rotl(bw^wm, p)
	kC = base.I64_rotl(bv^wa, r)
	wI = kB ^ kq&(kC^a)
	wJ = wE ^ wF ^ wG ^ wH ^ wI
	bz = base.I64_rotl(wD, b) ^ wJ
	wK = kt ^ kf&(kg^a) ^ -9223372036854742912
	kD = bz ^ wK
	wL = kp&(kn^a) ^ kA
	wM = ki&(kj^a) ^ kw
	wN = km&(kk^a) ^ ky
	wO = ks&(kq^a) ^ kC
	wP = wL ^ (wK ^ wM ^ wN) ^ wO
	wQ = kA&(kz^a) ^ ko
	wR = ky&(kx^a) ^ kl
	wS = kt&(ku^a) ^ ke
	wT = kw&(kv^a) ^ kh
	wU = kC&(kB^a) ^ kr
	wV = wQ ^ (wR ^ (wS ^ wT)) ^ wU
	bA = base.I64_rotl(wP, b) ^ wV
	kE = base.I64_rotl(bA^wI, g)
	wW = ku&(ke^a) ^ kf
	wX = kv&(kh^a) ^ ki
	wY = kx&(kl^a) ^ km
	wZ = kz&(ko^a) ^ kp
	w0 = kB&(kr^a) ^ ks
	w1 = wW ^ wX ^ wY ^ wZ ^ w0
	bB = w1 ^ base.I64_rotl(wJ, b)
	kF = base.I64_rotl(bB^wQ, y)
	w2 = kD&(kE^a) ^ kF
	bC = base.I64_rotl(w1, b) ^ wP
	kG = base.I64_rotl(bC^wB, v)
	kH = base.I64_rotl(bB^wS, o)
	bD = base.I64_rotl(wV, b) ^ wD
	kI = base.I64_rotl(bD^w0, l)
	w3 = kG ^ kH&(kI^a)
	kJ = base.I64_rotl(bA^wH, t)
	kK = base.I64_rotl(bC^wy, b)
	kL = base.I64_rotl(bz^wO, f)
	w4 = kJ ^ kK&(kL^a)
	kM = base.I64_rotl(bD^wZ, B)
	kN = base.I64_rotl(bA^wE, k)
	kO = base.I64_rotl(bB^wU, i)
	w5 = kM ^ kN&(kO^a)
	kP = base.I64_rotl(bz^wL, x)
	kQ = base.I64_rotl(bD^wW, r)
	kR = base.I64_rotl(bC^wC, p)
	w6 = kP ^ kQ&(kR^a)
	w7 = w2 ^ w3 ^ w4 ^ w5 ^ w6
	kS = base.I64_rotl(bC^wz, h)
	kT = base.I64_rotl(bD^wY, z)
	w8 = kS ^ kF&(kT^a)
	kU = base.I64_rotl(bA^wF, n)
	kV = base.I64_rotl(bz^wN, u)
	w9 = kU ^ kG&(kV^a)
	kW = base.I64_rotl(bD^wX, e)
	kX = base.I64_rotl(bB^wR, s)
	xa = kW ^ kJ&(kX^a)
	kY = base.I64_rotl(bz^wM, j)
	kZ = base.I64_rotl(bC^wA, A)
	xb = kY ^ kM&(kZ^a)
	k0 = base.I64_rotl(bB^wT, q)
	k1 = base.I64_rotl(bA^wG, w)
	xc = k0 ^ kP&(k1^a)
	xd = w8 ^ w9 ^ xa ^ xb ^ xc
	bE = base.I64_rotl(w7, b) ^ xd
	xe = kE&(kF^a) ^ kT
	k2 = base.I64_rotl(bE^xe, r)
	xf = kR&(kP^a) ^ k1
	xg = kI&(kG^a) ^ kV
	xh = kL&(kJ^a) ^ kX
	xi = kO&(kM^a) ^ kZ
	xj = xf ^ (xe ^ xg ^ xh ^ xi)
	xk = kZ&(kY^a) ^ kN
	xl = kX&(kW^a) ^ kK
	xm = kD ^ kT&(kS^a) ^ oY
	xn = kV&(kU^a) ^ kH
	xo = k1&(k0^a) ^ kQ
	xp = xk ^ (xl ^ (xm ^ xn)) ^ xo
	bF = base.I64_rotl(xj, b) ^ xp
	k3 = base.I64_rotl(bF^xc, p)
	xq = kS&(kD^a) ^ kE
	xr = kU&(kH^a) ^ kI
	xs = kW&(kK^a) ^ kL
	xt = kY&(kN^a) ^ kO
	xu = k0&(kQ^a) ^ kR
	xv = xq ^ xr ^ xs ^ xt ^ xu
	bG = xv ^ base.I64_rotl(xd, b)
	k4 = base.I64_rotl(bG^xk, x)
	*(*int64)(unsafe.Add(c, uint32(lt))) = k2&(k3^a) ^ k4
	bH = base.I64_rotl(xp, b) ^ w7
	k5 = base.I64_rotl(bH^xs, w)
	bI = base.I64_rotl(xv, b) ^ xj
	k6 = base.I64_rotl(bI^w3, q)
	*(*int64)(unsafe.Add(c, uint32(lE))) = k5&(k6^a) ^ k2
	k7 = base.I64_rotl(bE^xi, B)
	k8 = base.I64_rotl(bH^xq, k)
	k9 = base.I64_rotl(bI^w6, i)
	*(*int64)(unsafe.Add(c, uint32(lu))) = k7 ^ k8&(k9^a)
	la = base.I64_rotl(bG^xn, j)
	lb = base.I64_rotl(bF^xa, A)
	*(*int64)(unsafe.Add(c, uint32(lz))) = la ^ k7&(lb^a)
	lc = base.I64_rotl(bG^xo, f)
	ld = base.I64_rotl(bE^xg, e)
	le = base.I64_rotl(bF^w8, b)
	*(*int64)(unsafe.Add(c, uint32(lO))) = lc ^ ld&(le^a)
	lf = base.I64_rotl(bH^xt, t)
	lg = base.I64_rotl(bI^w4, s)
	*(*int64)(unsafe.Add(c, uint32(lA))) = lf&(lg^a) ^ ld
	lh = base.I64_rotl(bE^xf, l)
	li = base.I64_rotl(bH^xr, n)
	lj = base.I64_rotl(bI^w2, o)
	*(*int64)(unsafe.Add(c, uint32(lP))) = lh ^ li&(lj^a)
	lk = base.I64_rotl(bG^xl, u)
	ll = base.I64_rotl(bF^xb, v)
	*(*int64)(unsafe.Add(c, uint32(lD))) = lk ^ lh&(ll^a)
	lm = base.I64_rotl(bH^xu, g)
	ln = base.I64_rotl(bF^w9, h)
	lo = bG ^ xm
	*(*int64)(unsafe.Add(c, uint32(lQ))) = lm ^ ln&(lo^a)
	lp = base.I64_rotl(bE^xh, z)
	lq = base.I64_rotl(bI^w5, y)
	*(*int64)(unsafe.Add(c, uint32(lL))) = lp ^ lm&(lq^a)
	*(*int64)(unsafe.Add(c, uint32(lM))) = k6&(k2^a) ^ k3
	*(*int64)(unsafe.Add(c, uint32(lI))) = k3&(k4^a) ^ k5
	*(*int64)(unsafe.Add(c, uint32(ly))) = k4&(k5^a) ^ k6
	*(*int64)(unsafe.Add(c, uint32(lN))) = la&(k8^a) ^ k9
	*(*int64)(unsafe.Add(c, uint32(lJ))) = k9&(k7^a) ^ lb
	*(*int64)(unsafe.Add(c, uint32(lF))) = lb&(la^a) ^ k8
	*(*int64)(unsafe.Add(c, uint32(lv))) = le&(lc^a) ^ lf
	*(*int64)(unsafe.Add(c, uint32(lK))) = lc&(lf^a) ^ lg
	*(*int64)(unsafe.Add(c, uint32(lG))) = lg&(ld^a) ^ le
	*(*int64)(unsafe.Add(c, uint32(lw))) = lj&(lh^a) ^ ll
	*(*int64)(unsafe.Add(c, uint32(lB))) = ll&(lk^a) ^ li
	*(*int64)(unsafe.Add(c, uint32(lH))) = lk&(li^a) ^ lj
	*(*int64)(unsafe.Add(c, uint32(lx))) = lo&(lm^a) ^ lq
	*(*int64)(unsafe.Add(c, uint32(lC))) = lq&(lp^a) ^ ln
	*(*int64)(unsafe.Add(c, uint32(d))) = lo ^ lp&(ln^a) ^ -9223372034707259384
	base.MemoryCopy(m, l0, d, ls)
	m.G0 = d + lr
	return
}
