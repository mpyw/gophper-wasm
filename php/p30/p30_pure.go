//go:build !arm64 && !amd64

package p30

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p29"
	"unsafe"
)

func Fn2272(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bf, dn, eL, do, cv, bh, l, f, n, d, b, o, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, bD, bE, eM, bF, C, p, D, j, h, E, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, bg, F, eN, bO, G, bP, q, g, r, e, c, s, bQ int32
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, cc, cd, H, t, I, k, i, J, ce, cf, cg int32
	var ch, ci, cj, ck, dp, dq, dr, ds int32
	var dt, du, dv, dw, dx, dy, af, eO, eP, u, eQ, v, eR, K, dz, dA int64
	var w, eS, x, eT, eU, eV, ag, eW, eX, eY, eZ, ah, e0, e1, e2, e3 int64
	var dB, e4, e5, e6, e7, e8, e9, fa, fb, ai, fc, fd, fe, ff, aj, fg int64
	var fh, fi, fj, dC, fk, fl, fm, fn, fo, fp, fq, fr, ak, fs, ft, fu int64
	var fv, al, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, cw, am int64
	var fI, fJ, fK, fL, dD, dE, cx, dF, L, cl, dG, cy, dH, cm, dI, cz int64
	var cA, an, fM, fN, fO, fP, N, cB, fQ, fR, fS, fT, fU, fV, fW, fX int64
	var ao, fY, fZ, f0, f1, cn, ap, f2, f3, f4, f5, cC, f6, f7, f8, f9 int64
	var ga, gb, gc, gd, aq, ge, gf, gg, gh, cD, ar, gi, gj, gk, gl, cE int64
	var gm, gn, gp, gq, gr, gs, gt, gu, as, gv, gw, gx, gy, cF, at, gz int64
	var gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, dJ, cG, au, gL, gM int64
	var gN, gO, dK, cH, dL, dM, cI, dN, dO, cJ, cK, av, gP, gQ, gR, gS int64
	var O, cL, gT, gU, gV, gW, gX, gY, gZ, g0, aw, g1, g2, g3, g4, co int64
	var ax, g5, g6, g7, g8, cM, g9, ha, hb, hc, hd, he, hf, hg, ay, hh int64
	var hi, hj, hk, cN, az, hl, hm, hn, ho, cO, hp, hq, hr, hs, ht, hu int64
	var hv, hw, aA, hx, hy, hz, hA, cP, aB, hB, hC, hD, hE, cQ, hF, hG int64
	var hH, hI, hJ, hK, hL, hM, ad, hN, hO, hP, hQ, dP, hR, hS, hT, hU int64
	var dQ, dR, cR, dS, cp, dT, dU, cS, dV, dW, dX, cT, dY, aC, hV, hW int64
	var P, hX, Q, hY, R, S, hZ, T, h0, h1, h2, dZ, aD, h3, h4, h5 int64
	var h6, cU, aE, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, d0 int64
	var aF, ik, il, im, in, d1, aG, io, ip, iq, ir, is, it, iu, iv, iw int64
	var ix, iy, iz, d2, aH, iA, iB, iC, iD, d3, aI, iE, iF, iG, iH, iI int64
	var iJ, iK, iL, iM, iN, iO, iP, aJ, iQ, iR, iS, iT, iU, iV, iW, iX int64
	var d4, d5, d6, iY, iZ, i0, i1, cV, cW, cX, i2, i3, i4, i5, i6, i7 int64
	var i8, i9, d7, d8, d9, ea, aK, ja, jb, y, jc, z, jd, U, eb, A int64
	var je, B, jf, jg, jh, aL, ji, jj, jk, jl, aM, jm, jn, jo, jp, ec int64
	var jq, jr, js, jt, ju, jv, jw, jx, aN, jy, jz, jA, jB, aO, jC, jD int64
	var jE, jF, ed, jG, jH, jI, jJ, jK, jL, jM, jN, aP, jO, jP, jQ, jR int64
	var aQ, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, cY, aR, j4 int64
	var j5, j6, j7, ee, ef, cZ, eg, V, cq, eh, c0, ei, cr, ej, c1, c2 int64
	var aS, j8, j9, ka, kb, W, c3, kc, kd, ke, kf, kg, kh, ki, kj, aT int64
	var kk, kl, km, kn, cs, aU, ko, kp, kq, kr, c4, ks, kt, ku, kv, kw int64
	var kx, ky, kz, aV, kA, kB, kC, kD, c5, aW, kE, kF, kG, kH, c6, kI int64
	var kJ, kK, kL, kM, kN, kO, kP, aX, kQ, kR, kS, kT, c7, aY, kU, kV int64
	var kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, ek, c8, aZ, k6, k7, k8 int64
	var k9, el, c9, em, en, da, eo, ep, db, dc, a0, la, lb, lc, ld, X int64
	var dd, le, lf, lg, lh, li, lj, lk, ll, a1, lm, ln, lo, lp, ct, a2 int64
	var lq, lr, ls, lt, de, lu, lv, lw, lx, ly, lz, lA, lB, a3, lC, lD int64
	var lE, lF, df, a4, lG, lH, lI, lJ, dg, lK, lL, lM, lN, lO, lP, lQ int64
	var lR, a5, lS, lT, lU, lV, dh, a6, lW, lX, lY, lZ, di, l3, l4, l5 int64
	var l6, l7, l8, l9, ma, ae, mb, mc, md, me, eq, mf, mg, mh, mi, er int64
	var es, dj, et, cu, eu, ev, dk, ew, ex, ey, dl, ez, a7, mj, mk, Y int64
	var ml, Z, mm, aa, ab, mn, ac, mo, mp, mq, eA, a8, mr, ms, mt, mu int64
	var dm, a9, mv, mw, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, eB, ba int64
	var mH, mI, mJ, mK, eC, bb, mL, mM, mN, mO, mP, mQ, mR, mS, mT, mU int64
	var mV, mW, eD, bc, mX, mY, mZ, m0, eE, bd, m1, m2, m3, m4, m5, m6 int64
	var m7, m8, m9, na, nb, nc, be, nd, ne, nf, ng, nh, ni, nj, nk, eF int64
	var eG, eH, eI, eJ, eK, nl int64
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	dn = bf + l2
	if uint32(dn) <= 63 {
		if l2 != 0 {
			base.MemoryCopy(m, l0+bf+32, l1, l2)
		} else {
		}
		eL = *(*int32)(unsafe.Add(a, uint32(l0)+96))
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = eL + l2
		return
	}
	if bf == 0 {
		bN = 0
	} else {
		do = l0 + 32
		cv = 64 - bf
		if cv != 0 {
			base.MemoryCopy(m, bf+do, l1, cv)
		} else {
		}
		dt = *(*int64)(unsafe.Add(a, uint32(l0)+80))
		du = *(*int64)(unsafe.Add(a, uint32(l0)+64))
		dv = *(*int64)(unsafe.Add(a, uint32(l0)+48))
		dw = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		dx = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		dy = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		af = dx ^ dy
		bh = base.I32_wrap_i64(af)
		l = 21
		f = 2040
		eO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(l)%32))&f)+uint32(_consts[0])))
		n = 5
		eP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(n)%32))&f)+uint32(_consts[1])))
		u = 40
		d = 255
		b = 3
		eQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		v = 56
		eR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		K = 5
		dz = *(*int64)(unsafe.Add(a, uint32(l0)+40))
		dA = *(*int64)(unsafe.Add(a, uint32(l0)))
		w = 48
		eS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		x = 32
		eT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		o = 13
		eU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(o)%32))&f)+uint32(_consts[2])))
		eV = *(*int64)(unsafe.Add(a, uint32(bh&d<<(uint(b)%32))+uint32(_consts[3])))
		ag = dz ^ (dA - (eS ^ (eT ^ (eU ^ eV))))
		bi = base.I32_wrap_i64(ag)
		eW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(o)%32))&f)+uint32(_consts[2])))
		eX = *(*int64)(unsafe.Add(a, uint32(bi&d<<(uint(b)%32))+uint32(_consts[3])))
		eY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		eZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		ah = dv ^ ((dw+(eO^eP^eQ^eR))*K - (eW ^ eX ^ eY ^ eZ))
		bj = base.I32_wrap_i64(ah)
		e0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(l)%32))&f)+uint32(_consts[0])))
		e1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(n)%32))&f)+uint32(_consts[1])))
		e2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		e3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		dB = *(*int64)(unsafe.Add(a, uint32(l0)+56))
		e4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		e5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		e6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(l)%32))&f)+uint32(_consts[0])))
		e7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(n)%32))&f)+uint32(_consts[1])))
		e8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		e9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		fa = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(o)%32))&f)+uint32(_consts[2])))
		fb = *(*int64)(unsafe.Add(a, uint32(bj&d<<(uint(b)%32))+uint32(_consts[3])))
		ai = dB ^ ((e4^(e5^(e6^e7))+af)*K - (e8 ^ (e9 ^ (fa ^ fb))))
		bk = base.I32_wrap_i64(ai)
		fc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(o)%32))&f)+uint32(_consts[2])))
		fd = *(*int64)(unsafe.Add(a, uint32(bk&d<<(uint(b)%32))+uint32(_consts[3])))
		fe = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		ff = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		aj = du ^ ((e0^e1^e2^e3+ag)*K - (fc ^ fd ^ fe ^ ff))
		bl = base.I32_wrap_i64(aj)
		fg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(l)%32))&f)+uint32(_consts[0])))
		fh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(n)%32))&f)+uint32(_consts[1])))
		fi = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		fj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		dC = *(*int64)(unsafe.Add(a, uint32(l0)+72))
		fk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		fl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		fm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(l)%32))&f)+uint32(_consts[0])))
		fn = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(n)%32))&f)+uint32(_consts[1])))
		fo = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		fp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		fq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(o)%32))&f)+uint32(_consts[2])))
		fr = *(*int64)(unsafe.Add(a, uint32(bl&d<<(uint(b)%32))+uint32(_consts[3])))
		ak = dC ^ ((fk^(fl^(fm^fn))+ah)*K - (fo ^ (fp ^ (fq ^ fr))))
		bm = base.I32_wrap_i64(ak)
		fs = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(o)%32))&f)+uint32(_consts[2])))
		ft = *(*int64)(unsafe.Add(a, uint32(bm&d<<(uint(b)%32))+uint32(_consts[3])))
		fu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		fv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		al = dt ^ ((fg^fh^fi^fj+ai)*K - (fs ^ ft ^ fu ^ fv))
		bn = base.I32_wrap_i64(al)
		fw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(l)%32))&f)+uint32(_consts[0])))
		fx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(n)%32))&f)+uint32(_consts[1])))
		fy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		fz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		fA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		fB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		fC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(l)%32))&f)+uint32(_consts[0])))
		fD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(n)%32))&f)+uint32(_consts[1])))
		fE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		fF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		fG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(o)%32))&f)+uint32(_consts[2])))
		fH = *(*int64)(unsafe.Add(a, uint32(bn&d<<(uint(b)%32))+uint32(_consts[3])))
		cw = *(*int64)(unsafe.Add(a, uint32(l0)+88))
		am = (fA^(fB^(fC^fD))+aj)*K - (fE ^ (fF ^ (fG ^ fH))) ^ cw
		bo = base.I32_wrap_i64(am)
		fI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(o)%32))&f)+uint32(_consts[2])))
		fJ = *(*int64)(unsafe.Add(a, uint32(bo&d<<(uint(b)%32))+uint32(_consts[3])))
		fK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		fL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		dD = -6510615555426900571
		dE = dx - (cw ^ dD)
		cx = dE ^ dz
		dF = cx + dv
		L = -1
		cl = 19
		dG = dB - (dF ^ (cx^L)<<(uint(cl)%64))
		cy = dG ^ du
		dH = cy + dC
		cm = 23
		dI = dt - (dH ^ int64(uint64(cy^L)>>(uint(cm)%64)))
		cz = dI ^ cw
		cA = cz + dE
		an = (fw^fx^fy^fz+ak)*K - (fI ^ fJ ^ fK ^ fL) ^ cA
		bp = base.I32_wrap_i64(an)
		fM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(l)%32))&f)+uint32(_consts[0])))
		fN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(n)%32))&f)+uint32(_consts[1])))
		fO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		fP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		N = 7
		cB = cx - (cA ^ (cz^L)<<(uint(cl)%64))
		fQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		fR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		fS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(l)%32))&f)+uint32(_consts[0])))
		fT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(n)%32))&f)+uint32(_consts[1])))
		fU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		fV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		fW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(o)%32))&f)+uint32(_consts[2])))
		fX = *(*int64)(unsafe.Add(a, uint32(bp&d<<(uint(b)%32))+uint32(_consts[3])))
		ao = cB ^ ((fQ^(fR^(fS^fT))+al)*K - (fU ^ (fV ^ (fW ^ fX))))
		bq = base.I32_wrap_i64(ao)
		fY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(o)%32))&f)+uint32(_consts[2])))
		fZ = *(*int64)(unsafe.Add(a, uint32(bq&d<<(uint(b)%32))+uint32(_consts[3])))
		f0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		f1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		cn = cB ^ dF
		ap = (fM^fN^fO^fP+am)*N - (fY ^ fZ ^ f0 ^ f1) ^ cn
		br = base.I32_wrap_i64(ap)
		f2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(l)%32))&f)+uint32(_consts[0])))
		f3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(n)%32))&f)+uint32(_consts[1])))
		f4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		f5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		cC = cn + dG
		f6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		f7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		f8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(l)%32))&f)+uint32(_consts[0])))
		f9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(n)%32))&f)+uint32(_consts[1])))
		ga = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		gb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		gc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(o)%32))&f)+uint32(_consts[2])))
		gd = *(*int64)(unsafe.Add(a, uint32(br&d<<(uint(b)%32))+uint32(_consts[3])))
		aq = cC ^ ((f6^(f7^(f8^f9))+an)*N - (ga ^ (gb ^ (gc ^ gd))))
		bs = base.I32_wrap_i64(aq)
		ge = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(o)%32))&f)+uint32(_consts[2])))
		gf = *(*int64)(unsafe.Add(a, uint32(bs&d<<(uint(b)%32))+uint32(_consts[3])))
		gg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		gh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		cD = cy - (cC ^ int64(uint64(cn^L)>>(uint(cm)%64)))
		ar = (f2^f3^f4^f5+ao)*N - (ge ^ gf ^ gg ^ gh) ^ cD
		bt = base.I32_wrap_i64(ar)
		gi = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(l)%32))&f)+uint32(_consts[0])))
		gj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(n)%32))&f)+uint32(_consts[1])))
		gk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		gl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		cE = cD ^ dH
		gm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		gn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		gp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(l)%32))&f)+uint32(_consts[0])))
		gq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(n)%32))&f)+uint32(_consts[1])))
		gr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		gs = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		gt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(o)%32))&f)+uint32(_consts[2])))
		gu = *(*int64)(unsafe.Add(a, uint32(bt&d<<(uint(b)%32))+uint32(_consts[3])))
		as = cE ^ ((gm^(gn^(gp^gq))+ap)*N - (gr ^ (gs ^ (gt ^ gu))))
		bu = base.I32_wrap_i64(as)
		gv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(o)%32))&f)+uint32(_consts[2])))
		gw = *(*int64)(unsafe.Add(a, uint32(bu&d<<(uint(b)%32))+uint32(_consts[3])))
		gx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		gy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		cF = cE + dI
		at = (gi^gj^gk^gl+aq)*N - (gv ^ gw ^ gx ^ gy) ^ cF
		bv = base.I32_wrap_i64(at)
		gz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(l)%32))&f)+uint32(_consts[0])))
		gA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(n)%32))&f)+uint32(_consts[1])))
		gB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		gC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		gD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		gE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		gF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(l)%32))&f)+uint32(_consts[0])))
		gG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(n)%32))&f)+uint32(_consts[1])))
		gH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		gI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		gJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(o)%32))&f)+uint32(_consts[2])))
		gK = *(*int64)(unsafe.Add(a, uint32(bv&d<<(uint(b)%32))+uint32(_consts[3])))
		dJ = 81985529216486895
		cG = cz - (cF ^ dJ)
		au = (gD^(gE^(gF^gG))+ar)*N - (gH ^ (gI ^ (gJ ^ gK))) ^ cG
		bw = base.I32_wrap_i64(au)
		gL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(o)%32))&f)+uint32(_consts[2])))
		gM = *(*int64)(unsafe.Add(a, uint32(bw&d<<(uint(b)%32))+uint32(_consts[3])))
		gN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		gO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		dK = cA - (cG ^ dD)
		cH = dK ^ cB
		dL = cH + cn
		dM = cC - (dL ^ (cH^L)<<(uint(cl)%64))
		cI = dM ^ cD
		dN = cI + cE
		dO = cF - (dN ^ int64(uint64(cI^L)>>(uint(cm)%64)))
		cJ = dO ^ cG
		cK = cJ + dK
		av = (gz^gA^gB^gC+as)*N - (gL ^ gM ^ gN ^ gO) ^ cK
		bx = base.I32_wrap_i64(av)
		gP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(l)%32))&f)+uint32(_consts[0])))
		gQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(n)%32))&f)+uint32(_consts[1])))
		gR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		gS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		O = 9
		cL = cH - (cK ^ (cJ^L)<<(uint(cl)%64))
		gT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		gU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		gV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(l)%32))&f)+uint32(_consts[0])))
		gW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(n)%32))&f)+uint32(_consts[1])))
		gX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		gY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		gZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(o)%32))&f)+uint32(_consts[2])))
		g0 = *(*int64)(unsafe.Add(a, uint32(bx&d<<(uint(b)%32))+uint32(_consts[3])))
		aw = cL ^ ((gT^(gU^(gV^gW))+at)*N - (gX ^ (gY ^ (gZ ^ g0))))
		by = base.I32_wrap_i64(aw)
		g1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(o)%32))&f)+uint32(_consts[2])))
		g2 = *(*int64)(unsafe.Add(a, uint32(by&d<<(uint(b)%32))+uint32(_consts[3])))
		g3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		g4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		co = dL ^ cL
		ax = (gP^gQ^gR^gS+au)*O - (g1 ^ g2 ^ g3 ^ g4) ^ co
		bz = base.I32_wrap_i64(ax)
		g5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(l)%32))&f)+uint32(_consts[0])))
		g6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(n)%32))&f)+uint32(_consts[1])))
		g7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		g8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		cM = co + dM
		g9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		ha = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		hb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(l)%32))&f)+uint32(_consts[0])))
		hc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(n)%32))&f)+uint32(_consts[1])))
		hd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		he = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		hf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(o)%32))&f)+uint32(_consts[2])))
		hg = *(*int64)(unsafe.Add(a, uint32(bz&d<<(uint(b)%32))+uint32(_consts[3])))
		ay = cM ^ ((g9^(ha^(hb^hc))+av)*O - (hd ^ (he ^ (hf ^ hg))))
		bA = base.I32_wrap_i64(ay)
		hh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(o)%32))&f)+uint32(_consts[2])))
		hi = *(*int64)(unsafe.Add(a, uint32(bA&d<<(uint(b)%32))+uint32(_consts[3])))
		hj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		hk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		cN = cI - (cM ^ int64(uint64(co^L)>>(uint(cm)%64)))
		az = (g5^g6^g7^g8+aw)*O - (hh ^ hi ^ hj ^ hk) ^ cN
		bB = base.I32_wrap_i64(az)
		hl = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(l)%32))&f)+uint32(_consts[0])))
		hm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(n)%32))&f)+uint32(_consts[1])))
		hn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		ho = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		cO = dN ^ cN
		hp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		hq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		hr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(l)%32))&f)+uint32(_consts[0])))
		hs = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(n)%32))&f)+uint32(_consts[1])))
		ht = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		hu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		hv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(o)%32))&f)+uint32(_consts[2])))
		hw = *(*int64)(unsafe.Add(a, uint32(bB&d<<(uint(b)%32))+uint32(_consts[3])))
		aA = cO ^ ((hp^(hq^(hr^hs))+ax)*O - (ht ^ (hu ^ (hv ^ hw))))
		bC = base.I32_wrap_i64(aA)
		hx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(o)%32))&f)+uint32(_consts[2])))
		hy = *(*int64)(unsafe.Add(a, uint32(bC&d<<(uint(b)%32))+uint32(_consts[3])))
		hz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		hA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		cP = cO + dO
		aB = (hl^hm^hn^ho+ay)*O - (hx ^ hy ^ hz ^ hA) ^ cP
		bD = base.I32_wrap_i64(aB)
		hB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(l)%32))&f)+uint32(_consts[0])))
		hC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(n)%32))&f)+uint32(_consts[1])))
		hD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		hE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		cQ = cJ - (cP ^ dJ)
		hF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		hG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		hH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(l)%32))&f)+uint32(_consts[0])))
		hI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(n)%32))&f)+uint32(_consts[1])))
		hJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		hK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		hL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(o)%32))&f)+uint32(_consts[2])))
		hM = *(*int64)(unsafe.Add(a, uint32(bD&d<<(uint(b)%32))+uint32(_consts[3])))
		ad = cQ ^ ((hF^(hG^(hH^hI))+az)*O - (hJ ^ (hK ^ (hL ^ hM))))
		bE = base.I32_wrap_i64(ad)
		hN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(o)%32))&f)+uint32(_consts[2])))
		hO = *(*int64)(unsafe.Add(a, uint32(bE&d<<(uint(b)%32))+uint32(_consts[3])))
		hP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		hQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		dP = (hB^hC^hD^hE+aA)*O - (hN ^ hO ^ hP ^ hQ)
		hR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		hS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		hT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(l)%32))&f)+uint32(_consts[0])))
		hU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(n)%32))&f)+uint32(_consts[1])))
		dQ = (hR ^ (hS ^ (hT ^ hU)) + aB) * O
		eM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
		if eM&1 != 0 {
			dR = cK - (cQ ^ -6510615555426900571)
			cR = dR ^ cL
			dS = cR + co
			cp = -1
			dT = 19
			dU = cM - (dS ^ (cR^cp)<<(uint(dT)%64))
			cS = dU ^ cN
			dV = cS + cO
			dW = 23
			dX = cP - (dV ^ int64(uint64(cS^cp)>>(uint(dW)%64)))
			cT = dX ^ cQ
			dY = cT + dR
			aC = dY ^ dP
			bF = base.I32_wrap_i64(aC)
			C = 21
			p = 2040
			hV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(C)%32))&p)+uint32(_consts[0])))
			D = 5
			hW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(D)%32))&p)+uint32(_consts[1])))
			P = 40
			j = 255
			h = 3
			hX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[2])))
			Q = 56
			hY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[3])))
			R = 9
			S = 48
			hZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(S)%64)))&j<<(uint(h)%32))+uint32(_consts[1])))
			T = 32
			h0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(T)%64)))&j<<(uint(h)%32))+uint32(_consts[0])))
			E = 13
			h1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(E)%32))&p)+uint32(_consts[2])))
			h2 = *(*int64)(unsafe.Add(a, uint32(bF&j<<(uint(h)%32))+uint32(_consts[3])))
			dZ = cR - (dY ^ (cT^cp)<<(uint(dT)%64))
			aD = dQ - (hZ ^ (h0 ^ (h1 ^ h2))) ^ dZ
			bG = base.I32_wrap_i64(aD)
			h3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(E)%32))&p)+uint32(_consts[2])))
			h4 = *(*int64)(unsafe.Add(a, uint32(bG&j<<(uint(h)%32))+uint32(_consts[3])))
			h5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(T)%64)))&j<<(uint(h)%32))+uint32(_consts[0])))
			h6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(S)%64)))&j<<(uint(h)%32))+uint32(_consts[1])))
			cU = dZ ^ dS
			aE = (hV^hW^hX^hY+ad)*R - (h3 ^ h4 ^ h5 ^ h6) ^ cU
			bH = base.I32_wrap_i64(aE)
			h7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(C)%32))&p)+uint32(_consts[0])))
			h8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(D)%32))&p)+uint32(_consts[1])))
			h9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[2])))
			ia = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[3])))
			ib = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[3])))
			ic = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[2])))
			id = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(C)%32))&p)+uint32(_consts[0])))
			ie = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(D)%32))&p)+uint32(_consts[1])))
			ig = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(S)%64)))&j<<(uint(h)%32))+uint32(_consts[1])))
			ih = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(T)%64)))&j<<(uint(h)%32))+uint32(_consts[0])))
			ii = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(E)%32))&p)+uint32(_consts[2])))
			ij = *(*int64)(unsafe.Add(a, uint32(bH&j<<(uint(h)%32))+uint32(_consts[3])))
			d0 = dU + cU
			aF = (ib^(ic^(id^ie))+aC)*R - (ig ^ (ih ^ (ii ^ ij))) ^ d0
			bI = base.I32_wrap_i64(aF)
			ik = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(E)%32))&p)+uint32(_consts[2])))
			il = *(*int64)(unsafe.Add(a, uint32(bI&j<<(uint(h)%32))+uint32(_consts[3])))
			im = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(T)%64)))&j<<(uint(h)%32))+uint32(_consts[0])))
			in = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(S)%64)))&j<<(uint(h)%32))+uint32(_consts[1])))
			d1 = cS - (d0 ^ int64(uint64(cU^cp)>>(uint(dW)%64)))
			aG = (h7^h8^h9^ia+aD)*R - (ik ^ il ^ im ^ in) ^ d1
			bJ = base.I32_wrap_i64(aG)
			io = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(C)%32))&p)+uint32(_consts[0])))
			ip = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(D)%32))&p)+uint32(_consts[1])))
			iq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[2])))
			ir = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[3])))
			is = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[3])))
			it = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[2])))
			iu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(C)%32))&p)+uint32(_consts[0])))
			iv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(D)%32))&p)+uint32(_consts[1])))
			iw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(S)%64)))&j<<(uint(h)%32))+uint32(_consts[1])))
			ix = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(T)%64)))&j<<(uint(h)%32))+uint32(_consts[0])))
			iy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(E)%32))&p)+uint32(_consts[2])))
			iz = *(*int64)(unsafe.Add(a, uint32(bJ&j<<(uint(h)%32))+uint32(_consts[3])))
			d2 = d1 ^ dV
			aH = (is^(it^(iu^iv))+aE)*R - (iw ^ (ix ^ (iy ^ iz))) ^ d2
			bK = base.I32_wrap_i64(aH)
			iA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(E)%32))&p)+uint32(_consts[2])))
			iB = *(*int64)(unsafe.Add(a, uint32(bK&j<<(uint(h)%32))+uint32(_consts[3])))
			iC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(T)%64)))&j<<(uint(h)%32))+uint32(_consts[0])))
			iD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(S)%64)))&j<<(uint(h)%32))+uint32(_consts[1])))
			d3 = d2 + dX
			aI = (io^ip^iq^ir+aF)*R - (iA ^ iB ^ iC ^ iD) ^ d3
			bL = base.I32_wrap_i64(aI)
			iE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(C)%32))&p)+uint32(_consts[0])))
			iF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(D)%32))&p)+uint32(_consts[1])))
			iG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[2])))
			iH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[3])))
			iI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[3])))
			iJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[2])))
			iK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(C)%32))&p)+uint32(_consts[0])))
			iL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(D)%32))&p)+uint32(_consts[1])))
			iM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(S)%64)))&j<<(uint(h)%32))+uint32(_consts[1])))
			iN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(T)%64)))&j<<(uint(h)%32))+uint32(_consts[0])))
			iO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(E)%32))&p)+uint32(_consts[2])))
			iP = *(*int64)(unsafe.Add(a, uint32(bL&j<<(uint(h)%32))+uint32(_consts[3])))
			aJ = (iI^(iJ^(iK^iL))+aG)*R - (iM ^ (iN ^ (iO ^ iP))) ^ (cT - (d3 ^ 81985529216486895))
			bM = base.I32_wrap_i64(aJ)
			iQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(E)%32))&p)+uint32(_consts[2])))
			iR = *(*int64)(unsafe.Add(a, uint32(bM&j<<(uint(h)%32))+uint32(_consts[3])))
			iS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(T)%64)))&j<<(uint(h)%32))+uint32(_consts[0])))
			iT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(S)%64)))&j<<(uint(h)%32))+uint32(_consts[1])))
			iU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[3])))
			iV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[2])))
			iW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(C)%32))&p)+uint32(_consts[0])))
			iX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(D)%32))&p)+uint32(_consts[1])))
			d4 = aJ
			d5 = (iE^iF^iG^iH+aH)*R - (iQ ^ iR ^ iS ^ iT)
			d6 = (iU ^ (iV ^ (iW ^ iX)) + aI) * R
		} else {
			d4 = ad
			d5 = dP
			d6 = dQ
		}
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d5 + dy
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d4 - dw
		*(*int64)(unsafe.Add(a, uint32(l0))) = d6 ^ dA
		base.MemoryFill(m, do, int32(0), int32(64))
		iY = *(*int64)(unsafe.Add(a, uint32(l0)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iY + 512
		bN = cv
	}
	bg = dn & 63
	if uint32(l2) < uint32(bN - -64) {
		dq = bN
	} else {
		F = l0 + 32
		eN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
		iZ = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		i0 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		i1 = *(*int64)(unsafe.Add(a, uint32(l0)))
		cV = i0
		cW = iZ
		cX = i1
		bO = bN
		for {
			G = l1 + bO
			i2 = *(*int64)(unsafe.Add(a, uint32(G)+56))
			*(*int64)(unsafe.Add(a, uint32(F)+56)) = i2
			i3 = *(*int64)(unsafe.Add(a, uint32(G)+48))
			*(*int64)(unsafe.Add(a, uint32(F)+48)) = i3
			i4 = *(*int64)(unsafe.Add(a, uint32(G)+40))
			*(*int64)(unsafe.Add(a, uint32(F)+40)) = i4
			i5 = *(*int64)(unsafe.Add(a, uint32(G)+32))
			*(*int64)(unsafe.Add(a, uint32(F)+32)) = i5
			i6 = *(*int64)(unsafe.Add(a, uint32(G)+24))
			*(*int64)(unsafe.Add(a, uint32(F)+24)) = i6
			i7 = *(*int64)(unsafe.Add(a, uint32(G)+16))
			*(*int64)(unsafe.Add(a, uint32(F)+16)) = i7
			i8 = *(*int64)(unsafe.Add(a, uint32(G)+8))
			*(*int64)(unsafe.Add(a, uint32(F)+8)) = i8
			i9 = *(*int64)(unsafe.Add(a, uint32(G)))
			*(*int64)(unsafe.Add(a, uint32(F))) = i9
			d7 = *(*int64)(unsafe.Add(a, uint32(l0)+80))
			d8 = *(*int64)(unsafe.Add(a, uint32(l0)+64))
			d9 = *(*int64)(unsafe.Add(a, uint32(l0)+48))
			ea = *(*int64)(unsafe.Add(a, uint32(l0)+32))
			aK = ea ^ cW
			bP = base.I32_wrap_i64(aK)
			q = 21
			g = 2040
			ja = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(q)%32))&g)+uint32(_consts[0])))
			r = 5
			jb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(r)%32))&g)+uint32(_consts[1])))
			y = 40
			e = 255
			c = 3
			jc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
			z = 56
			jd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
			U = 5
			eb = *(*int64)(unsafe.Add(a, uint32(l0)+40))
			A = 48
			je = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
			B = 32
			jf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
			s = 13
			jg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(s)%32))&g)+uint32(_consts[2])))
			jh = *(*int64)(unsafe.Add(a, uint32(bP&e<<(uint(c)%32))+uint32(_consts[3])))
			aL = eb ^ (cX - (je ^ (jf ^ (jg ^ jh))))
			bQ = base.I32_wrap_i64(aL)
			ji = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(s)%32))&g)+uint32(_consts[2])))
			jj = *(*int64)(unsafe.Add(a, uint32(bQ&e<<(uint(c)%32))+uint32(_consts[3])))
			jk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
			jl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
			aM = d9 ^ ((ja^jb^jc^jd+cV)*U - (ji ^ jj ^ jk ^ jl))
			bR = base.I32_wrap_i64(aM)
			jm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(q)%32))&g)+uint32(_consts[0])))
			jn = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(r)%32))&g)+uint32(_consts[1])))
			jo = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
			jp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
			ec = *(*int64)(unsafe.Add(a, uint32(l0)+56))
			jq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
			jr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
			js = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(q)%32))&g)+uint32(_consts[0])))
			jt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(r)%32))&g)+uint32(_consts[1])))
			ju = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
			jv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
			jw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(s)%32))&g)+uint32(_consts[2])))
			jx = *(*int64)(unsafe.Add(a, uint32(bR&e<<(uint(c)%32))+uint32(_consts[3])))
			aN = ec ^ ((jq^(jr^(js^jt))+aK)*U - (ju ^ (jv ^ (jw ^ jx))))
			bS = base.I32_wrap_i64(aN)
			jy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bS)>>(uint(s)%32))&g)+uint32(_consts[2])))
			jz = *(*int64)(unsafe.Add(a, uint32(bS&e<<(uint(c)%32))+uint32(_consts[3])))
			jA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
			jB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
			aO = d8 ^ ((jm^jn^jo^jp+aL)*U - (jy ^ jz ^ jA ^ jB))
			bT = base.I32_wrap_i64(aO)
			jC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(q)%32))&g)+uint32(_consts[0])))
			jD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(r)%32))&g)+uint32(_consts[1])))
			jE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
			jF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
			ed = *(*int64)(unsafe.Add(a, uint32(l0)+72))
			jG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
			jH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
			jI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bS)>>(uint(q)%32))&g)+uint32(_consts[0])))
			jJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bS)>>(uint(r)%32))&g)+uint32(_consts[1])))
			jK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
			jL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
			jM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(s)%32))&g)+uint32(_consts[2])))
			jN = *(*int64)(unsafe.Add(a, uint32(bT&e<<(uint(c)%32))+uint32(_consts[3])))
			aP = ed ^ ((jG^(jH^(jI^jJ))+aM)*U - (jK ^ (jL ^ (jM ^ jN))))
			bU = base.I32_wrap_i64(aP)
			jO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(s)%32))&g)+uint32(_consts[2])))
			jP = *(*int64)(unsafe.Add(a, uint32(bU&e<<(uint(c)%32))+uint32(_consts[3])))
			jQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
			jR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
			aQ = d7 ^ ((jC^jD^jE^jF+aN)*U - (jO ^ jP ^ jQ ^ jR))
			bV = base.I32_wrap_i64(aQ)
			jS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(q)%32))&g)+uint32(_consts[0])))
			jT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(r)%32))&g)+uint32(_consts[1])))
			jU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
			jV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
			jW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
			jX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
			jY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(q)%32))&g)+uint32(_consts[0])))
			jZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(r)%32))&g)+uint32(_consts[1])))
			j0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
			j1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
			j2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(s)%32))&g)+uint32(_consts[2])))
			j3 = *(*int64)(unsafe.Add(a, uint32(bV&e<<(uint(c)%32))+uint32(_consts[3])))
			cY = *(*int64)(unsafe.Add(a, uint32(l0)+88))
			aR = (jW^(jX^(jY^jZ))+aO)*U - (j0 ^ (j1 ^ (j2 ^ j3))) ^ cY
			bW = base.I32_wrap_i64(aR)
			j4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(s)%32))&g)+uint32(_consts[2])))
			j5 = *(*int64)(unsafe.Add(a, uint32(bW&e<<(uint(c)%32))+uint32(_consts[3])))
			j6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
			j7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
			ee = -6510615555426900571
			ef = ea - (cY ^ ee)
			cZ = ef ^ eb
			eg = cZ + d9
			V = -1
			cq = 19
			eh = ec - (eg ^ (cZ^V)<<(uint(cq)%64))
			c0 = eh ^ d8
			ei = c0 + ed
			cr = 23
			ej = d7 - (ei ^ int64(uint64(c0^V)>>(uint(cr)%64)))
			c1 = ej ^ cY
			c2 = c1 + ef
			aS = (jS^jT^jU^jV+aP)*U - (j4 ^ j5 ^ j6 ^ j7) ^ c2
			bX = base.I32_wrap_i64(aS)
			j8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(q)%32))&g)+uint32(_consts[0])))
			j9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(r)%32))&g)+uint32(_consts[1])))
			ka = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
			kb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
			W = 7
			c3 = cZ - (c2 ^ (c1^V)<<(uint(cq)%64))
			kc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
			kd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
			ke = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(q)%32))&g)+uint32(_consts[0])))
			kf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(r)%32))&g)+uint32(_consts[1])))
			kg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
			kh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
			ki = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(s)%32))&g)+uint32(_consts[2])))
			kj = *(*int64)(unsafe.Add(a, uint32(bX&e<<(uint(c)%32))+uint32(_consts[3])))
			aT = c3 ^ ((kc^(kd^(ke^kf))+aQ)*U - (kg ^ (kh ^ (ki ^ kj))))
			bY = base.I32_wrap_i64(aT)
			kk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(s)%32))&g)+uint32(_consts[2])))
			kl = *(*int64)(unsafe.Add(a, uint32(bY&e<<(uint(c)%32))+uint32(_consts[3])))
			km = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
			kn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
			cs = c3 ^ eg
			aU = (j8^j9^ka^kb+aR)*W - (kk ^ kl ^ km ^ kn) ^ cs
			bZ = base.I32_wrap_i64(aU)
			ko = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(q)%32))&g)+uint32(_consts[0])))
			kp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(r)%32))&g)+uint32(_consts[1])))
			kq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
			kr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
			c4 = cs + eh
			ks = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
			kt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
			ku = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(q)%32))&g)+uint32(_consts[0])))
			kv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(r)%32))&g)+uint32(_consts[1])))
			kw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
			kx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
			ky = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(s)%32))&g)+uint32(_consts[2])))
			kz = *(*int64)(unsafe.Add(a, uint32(bZ&e<<(uint(c)%32))+uint32(_consts[3])))
			aV = c4 ^ ((ks^(kt^(ku^kv))+aS)*W - (kw ^ (kx ^ (ky ^ kz))))
			b0 = base.I32_wrap_i64(aV)
			kA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(s)%32))&g)+uint32(_consts[2])))
			kB = *(*int64)(unsafe.Add(a, uint32(b0&e<<(uint(c)%32))+uint32(_consts[3])))
			kC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
			kD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
			c5 = c0 - (c4 ^ int64(uint64(cs^V)>>(uint(cr)%64)))
			aW = (ko^kp^kq^kr+aT)*W - (kA ^ kB ^ kC ^ kD) ^ c5
			b1 = base.I32_wrap_i64(aW)
			kE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(q)%32))&g)+uint32(_consts[0])))
			kF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(r)%32))&g)+uint32(_consts[1])))
			kG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
			kH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
			c6 = c5 ^ ei
			kI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
			kJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
			kK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(q)%32))&g)+uint32(_consts[0])))
			kL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(r)%32))&g)+uint32(_consts[1])))
			kM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
			kN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
			kO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(s)%32))&g)+uint32(_consts[2])))
			kP = *(*int64)(unsafe.Add(a, uint32(b1&e<<(uint(c)%32))+uint32(_consts[3])))
			aX = c6 ^ ((kI^(kJ^(kK^kL))+aU)*W - (kM ^ (kN ^ (kO ^ kP))))
			b2 = base.I32_wrap_i64(aX)
			kQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(s)%32))&g)+uint32(_consts[2])))
			kR = *(*int64)(unsafe.Add(a, uint32(b2&e<<(uint(c)%32))+uint32(_consts[3])))
			kS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
			kT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
			c7 = c6 + ej
			aY = (kE^kF^kG^kH+aV)*W - (kQ ^ kR ^ kS ^ kT) ^ c7
			b3 = base.I32_wrap_i64(aY)
			kU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(q)%32))&g)+uint32(_consts[0])))
			kV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(r)%32))&g)+uint32(_consts[1])))
			kW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
			kX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
			kY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
			kZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
			k0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(q)%32))&g)+uint32(_consts[0])))
			k1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(r)%32))&g)+uint32(_consts[1])))
			k2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
			k3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
			k4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(s)%32))&g)+uint32(_consts[2])))
			k5 = *(*int64)(unsafe.Add(a, uint32(b3&e<<(uint(c)%32))+uint32(_consts[3])))
			ek = 81985529216486895
			c8 = c1 - (c7 ^ ek)
			aZ = (kY^(kZ^(k0^k1))+aW)*W - (k2 ^ (k3 ^ (k4 ^ k5))) ^ c8
			b4 = base.I32_wrap_i64(aZ)
			k6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(s)%32))&g)+uint32(_consts[2])))
			k7 = *(*int64)(unsafe.Add(a, uint32(b4&e<<(uint(c)%32))+uint32(_consts[3])))
			k8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
			k9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
			el = c2 - (c8 ^ ee)
			c9 = el ^ c3
			em = c9 + cs
			en = c4 - (em ^ (c9^V)<<(uint(cq)%64))
			da = en ^ c5
			eo = da + c6
			ep = c7 - (eo ^ int64(uint64(da^V)>>(uint(cr)%64)))
			db = ep ^ c8
			dc = db + el
			a0 = (kU^kV^kW^kX+aX)*W - (k6 ^ k7 ^ k8 ^ k9) ^ dc
			b5 = base.I32_wrap_i64(a0)
			la = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(q)%32))&g)+uint32(_consts[0])))
			lb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(r)%32))&g)+uint32(_consts[1])))
			lc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
			ld = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
			X = 9
			dd = c9 - (dc ^ (db^V)<<(uint(cq)%64))
			le = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
			lf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
			lg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(q)%32))&g)+uint32(_consts[0])))
			lh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(r)%32))&g)+uint32(_consts[1])))
			li = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
			lj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
			lk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(s)%32))&g)+uint32(_consts[2])))
			ll = *(*int64)(unsafe.Add(a, uint32(b5&e<<(uint(c)%32))+uint32(_consts[3])))
			a1 = dd ^ ((le^(lf^(lg^lh))+aY)*W - (li ^ (lj ^ (lk ^ ll))))
			b6 = base.I32_wrap_i64(a1)
			lm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(s)%32))&g)+uint32(_consts[2])))
			ln = *(*int64)(unsafe.Add(a, uint32(b6&e<<(uint(c)%32))+uint32(_consts[3])))
			lo = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
			lp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
			ct = em ^ dd
			a2 = (la^lb^lc^ld+aZ)*X - (lm ^ ln ^ lo ^ lp) ^ ct
			b7 = base.I32_wrap_i64(a2)
			lq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(q)%32))&g)+uint32(_consts[0])))
			lr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(r)%32))&g)+uint32(_consts[1])))
			ls = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
			lt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
			de = ct + en
			lu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
			lv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
			lw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(q)%32))&g)+uint32(_consts[0])))
			lx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(r)%32))&g)+uint32(_consts[1])))
			ly = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
			lz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
			lA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(s)%32))&g)+uint32(_consts[2])))
			lB = *(*int64)(unsafe.Add(a, uint32(b7&e<<(uint(c)%32))+uint32(_consts[3])))
			a3 = de ^ ((lu^(lv^(lw^lx))+a0)*X - (ly ^ (lz ^ (lA ^ lB))))
			b8 = base.I32_wrap_i64(a3)
			lC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(s)%32))&g)+uint32(_consts[2])))
			lD = *(*int64)(unsafe.Add(a, uint32(b8&e<<(uint(c)%32))+uint32(_consts[3])))
			lE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
			lF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
			df = da - (de ^ int64(uint64(ct^V)>>(uint(cr)%64)))
			a4 = (lq^lr^ls^lt+a1)*X - (lC ^ lD ^ lE ^ lF) ^ df
			b9 = base.I32_wrap_i64(a4)
			lG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(q)%32))&g)+uint32(_consts[0])))
			lH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(r)%32))&g)+uint32(_consts[1])))
			lI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
			lJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
			dg = df ^ eo
			lK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
			lL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
			lM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(q)%32))&g)+uint32(_consts[0])))
			lN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(r)%32))&g)+uint32(_consts[1])))
			lO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
			lP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
			lQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(s)%32))&g)+uint32(_consts[2])))
			lR = *(*int64)(unsafe.Add(a, uint32(b9&e<<(uint(c)%32))+uint32(_consts[3])))
			a5 = dg ^ ((lK^(lL^(lM^lN))+a2)*X - (lO ^ (lP ^ (lQ ^ lR))))
			ca = base.I32_wrap_i64(a5)
			lS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ca)>>(uint(s)%32))&g)+uint32(_consts[2])))
			lT = *(*int64)(unsafe.Add(a, uint32(ca&e<<(uint(c)%32))+uint32(_consts[3])))
			lU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
			lV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
			dh = dg + ep
			a6 = (lG^lH^lI^lJ+a3)*X - (lS ^ lT ^ lU ^ lV) ^ dh
			cb = base.I32_wrap_i64(a6)
			lW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(q)%32))&g)+uint32(_consts[0])))
			lX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(r)%32))&g)+uint32(_consts[1])))
			lY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
			lZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
			di = db - (dh ^ ek)
			l3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
			l4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
			l5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ca)>>(uint(q)%32))&g)+uint32(_consts[0])))
			l6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ca)>>(uint(r)%32))&g)+uint32(_consts[1])))
			l7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
			l8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
			l9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(s)%32))&g)+uint32(_consts[2])))
			ma = *(*int64)(unsafe.Add(a, uint32(cb&e<<(uint(c)%32))+uint32(_consts[3])))
			ae = di ^ ((l3^(l4^(l5^l6))+a4)*X - (l7 ^ (l8 ^ (l9 ^ ma))))
			cc = base.I32_wrap_i64(ae)
			mb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cc)>>(uint(s)%32))&g)+uint32(_consts[2])))
			mc = *(*int64)(unsafe.Add(a, uint32(cc&e<<(uint(c)%32))+uint32(_consts[3])))
			md = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
			me = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
			eq = (lW^lX^lY^lZ+a5)*X - (mb ^ mc ^ md ^ me)
			mf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
			mg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
			mh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cc)>>(uint(q)%32))&g)+uint32(_consts[0])))
			mi = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cc)>>(uint(r)%32))&g)+uint32(_consts[1])))
			er = (mf ^ (mg ^ (mh ^ mi)) + a6) * X
			if eN&1 != 0 {
				es = dc - (di ^ -6510615555426900571)
				dj = es ^ dd
				et = dj + ct
				cu = -1
				eu = 19
				ev = de - (et ^ (dj^cu)<<(uint(eu)%64))
				dk = ev ^ df
				ew = dk + dg
				ex = 23
				ey = dh - (ew ^ int64(uint64(dk^cu)>>(uint(ex)%64)))
				dl = ey ^ di
				ez = dl + es
				a7 = ez ^ eq
				cd = base.I32_wrap_i64(a7)
				H = 21
				t = 2040
				mj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cd)>>(uint(H)%32))&t)+uint32(_consts[0])))
				I = 5
				mk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cd)>>(uint(I)%32))&t)+uint32(_consts[1])))
				Y = 40
				k = 255
				i = 3
				ml = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(Y)%64)))&k<<(uint(i)%32))+uint32(_consts[2])))
				Z = 56
				mm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(Z)%64)))<<(uint(i)%32))+uint32(_consts[3])))
				aa = 9
				ab = 48
				mn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(ab)%64)))&k<<(uint(i)%32))+uint32(_consts[1])))
				ac = 32
				mo = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(ac)%64)))&k<<(uint(i)%32))+uint32(_consts[0])))
				J = 13
				mp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cd)>>(uint(J)%32))&t)+uint32(_consts[2])))
				mq = *(*int64)(unsafe.Add(a, uint32(cd&k<<(uint(i)%32))+uint32(_consts[3])))
				eA = dj - (ez ^ (dl^cu)<<(uint(eu)%64))
				a8 = er - (mn ^ (mo ^ (mp ^ mq))) ^ eA
				ce = base.I32_wrap_i64(a8)
				mr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ce)>>(uint(J)%32))&t)+uint32(_consts[2])))
				ms = *(*int64)(unsafe.Add(a, uint32(ce&k<<(uint(i)%32))+uint32(_consts[3])))
				mt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(ac)%64)))&k<<(uint(i)%32))+uint32(_consts[0])))
				mu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(ab)%64)))&k<<(uint(i)%32))+uint32(_consts[1])))
				dm = eA ^ et
				a9 = (mj^mk^ml^mm+ae)*aa - (mr ^ ms ^ mt ^ mu) ^ dm
				cf = base.I32_wrap_i64(a9)
				mv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cf)>>(uint(H)%32))&t)+uint32(_consts[0])))
				mw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cf)>>(uint(I)%32))&t)+uint32(_consts[1])))
				mx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(Y)%64)))&k<<(uint(i)%32))+uint32(_consts[2])))
				my = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(Z)%64)))<<(uint(i)%32))+uint32(_consts[3])))
				mz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(Z)%64)))<<(uint(i)%32))+uint32(_consts[3])))
				mA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(Y)%64)))&k<<(uint(i)%32))+uint32(_consts[2])))
				mB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ce)>>(uint(H)%32))&t)+uint32(_consts[0])))
				mC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ce)>>(uint(I)%32))&t)+uint32(_consts[1])))
				mD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(ab)%64)))&k<<(uint(i)%32))+uint32(_consts[1])))
				mE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(ac)%64)))&k<<(uint(i)%32))+uint32(_consts[0])))
				mF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cf)>>(uint(J)%32))&t)+uint32(_consts[2])))
				mG = *(*int64)(unsafe.Add(a, uint32(cf&k<<(uint(i)%32))+uint32(_consts[3])))
				eB = dm + ev
				ba = (mz^(mA^(mB^mC))+a7)*aa - (mD ^ (mE ^ (mF ^ mG))) ^ eB
				cg = base.I32_wrap_i64(ba)
				mH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cg)>>(uint(J)%32))&t)+uint32(_consts[2])))
				mI = *(*int64)(unsafe.Add(a, uint32(cg&k<<(uint(i)%32))+uint32(_consts[3])))
				mJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(ac)%64)))&k<<(uint(i)%32))+uint32(_consts[0])))
				mK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(ab)%64)))&k<<(uint(i)%32))+uint32(_consts[1])))
				eC = dk - (eB ^ int64(uint64(dm^cu)>>(uint(ex)%64)))
				bb = (mv^mw^mx^my+a8)*aa - (mH ^ mI ^ mJ ^ mK) ^ eC
				ch = base.I32_wrap_i64(bb)
				mL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(H)%32))&t)+uint32(_consts[0])))
				mM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(I)%32))&t)+uint32(_consts[1])))
				mN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(Y)%64)))&k<<(uint(i)%32))+uint32(_consts[2])))
				mO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(Z)%64)))<<(uint(i)%32))+uint32(_consts[3])))
				mP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(Z)%64)))<<(uint(i)%32))+uint32(_consts[3])))
				mQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(Y)%64)))&k<<(uint(i)%32))+uint32(_consts[2])))
				mR = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cg)>>(uint(H)%32))&t)+uint32(_consts[0])))
				mS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cg)>>(uint(I)%32))&t)+uint32(_consts[1])))
				mT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(ab)%64)))&k<<(uint(i)%32))+uint32(_consts[1])))
				mU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(ac)%64)))&k<<(uint(i)%32))+uint32(_consts[0])))
				mV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(J)%32))&t)+uint32(_consts[2])))
				mW = *(*int64)(unsafe.Add(a, uint32(ch&k<<(uint(i)%32))+uint32(_consts[3])))
				eD = eC ^ ew
				bc = (mP^(mQ^(mR^mS))+a9)*aa - (mT ^ (mU ^ (mV ^ mW))) ^ eD
				ci = base.I32_wrap_i64(bc)
				mX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ci)>>(uint(J)%32))&t)+uint32(_consts[2])))
				mY = *(*int64)(unsafe.Add(a, uint32(ci&k<<(uint(i)%32))+uint32(_consts[3])))
				mZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(ac)%64)))&k<<(uint(i)%32))+uint32(_consts[0])))
				m0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(ab)%64)))&k<<(uint(i)%32))+uint32(_consts[1])))
				eE = eD + ey
				bd = (mL^mM^mN^mO+ba)*aa - (mX ^ mY ^ mZ ^ m0) ^ eE
				cj = base.I32_wrap_i64(bd)
				m1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cj)>>(uint(H)%32))&t)+uint32(_consts[0])))
				m2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cj)>>(uint(I)%32))&t)+uint32(_consts[1])))
				m3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(Y)%64)))&k<<(uint(i)%32))+uint32(_consts[2])))
				m4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(Z)%64)))<<(uint(i)%32))+uint32(_consts[3])))
				m5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(Z)%64)))<<(uint(i)%32))+uint32(_consts[3])))
				m6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(Y)%64)))&k<<(uint(i)%32))+uint32(_consts[2])))
				m7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ci)>>(uint(H)%32))&t)+uint32(_consts[0])))
				m8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ci)>>(uint(I)%32))&t)+uint32(_consts[1])))
				m9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(ab)%64)))&k<<(uint(i)%32))+uint32(_consts[1])))
				na = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(ac)%64)))&k<<(uint(i)%32))+uint32(_consts[0])))
				nb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cj)>>(uint(J)%32))&t)+uint32(_consts[2])))
				nc = *(*int64)(unsafe.Add(a, uint32(cj&k<<(uint(i)%32))+uint32(_consts[3])))
				be = (m5^(m6^(m7^m8))+bb)*aa - (m9 ^ (na ^ (nb ^ nc))) ^ (dl - (eE ^ 81985529216486895))
				ck = base.I32_wrap_i64(be)
				nd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ck)>>(uint(J)%32))&t)+uint32(_consts[2])))
				ne = *(*int64)(unsafe.Add(a, uint32(ck&k<<(uint(i)%32))+uint32(_consts[3])))
				nf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(ac)%64)))&k<<(uint(i)%32))+uint32(_consts[0])))
				ng = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(ab)%64)))&k<<(uint(i)%32))+uint32(_consts[1])))
				nh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(Z)%64)))<<(uint(i)%32))+uint32(_consts[3])))
				ni = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(Y)%64)))&k<<(uint(i)%32))+uint32(_consts[2])))
				nj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ck)>>(uint(H)%32))&t)+uint32(_consts[0])))
				nk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ck)>>(uint(I)%32))&t)+uint32(_consts[1])))
				eF = be
				eG = (m1^m2^m3^m4+bc)*aa - (nd ^ ne ^ nf ^ ng)
				eH = (nh ^ (ni ^ (nj ^ nk)) + bd) * aa
			} else {
				eF = ae
				eG = eq
				eH = er
			}
			eI = eG + cW
			*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eI
			eJ = eF - cV
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eJ
			eK = eH ^ cX
			*(*int64)(unsafe.Add(a, uint32(l0))) = eK
			nl = *(*int64)(unsafe.Add(a, uint32(l0)+24))
			*(*int64)(unsafe.Add(a, uint32(l0)+24)) = nl + 512
			dp = bO - -64
			if uint32(bO+128) <= uint32(l2) {
				cV = eJ
				cW = eI
				cX = eK
				bO = dp
				continue
			}
			break
			break
		}
		dq = dp
	}
	dr = l0 + 32
	ds = 64 - bg
	if ds != 0 {
		base.MemoryFill(m, dr+bg, int32(0), ds)
	} else {
	}
	if bg != 0 {
		base.MemoryCopy(m, dr, l1+dq, bg)
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = bg
	return
}
func Fn2274(m *base.Module, l0 int32) {
	a := m.M
	var ct, ds, D, cu, dt, du, eH, dv, bf, dw, dx, bh, l, f, n, d int32
	var b, o, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, eI, bF, E, p, F, j, h int32
	var G, bG, bH, bI, bJ, bK, bL, bM, dy, bN, q, g, r, e, c, s int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, eJ, cb, H, t, I, k, i, J, cc int32
	var cd, ce, cf, cg, ch, ci int32
	var eK, bg, dz, dA, dB, dC, dD, dE, af, eL, eM, u, eN, v, eO, K int64
	var dF, dG, w, eP, x, eQ, eR, eS, ag, eT, eU, eV, eW, ah, eX, eY int64
	var eZ, e0, dH, e1, e2, e3, e4, e5, e6, e7, e8, ai, e9, fa, fb, fc int64
	var aj, fd, fe, ff, fg, dI, fh, fi, fj, fk, fl, fm, fn, fo, ak, fp int64
	var fq, fr, fs, al, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE int64
	var cv, am, fF, fG, fH, fI, dJ, dK, cw, dL, L, cj, dM, cx, dN, ck int64
	var dO, cy, cz, an, fJ, fK, fL, fM, N, cA, fN, fO, fP, fQ, fR, fS int64
	var fT, fU, ao, fV, fW, fX, fY, cl, ap, fZ, f0, f1, f2, cB, f3, f4 int64
	var f5, f6, f7, f8, f9, ga, aq, gb, gc, gd, ge, cC, ar, gf, gg, gh int64
	var gi, cD, gj, gk, gl, gm, gn, gp, gq, gr, as, gs, gt, gu, gv, cE int64
	var at, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, dP, cF, au int64
	var gI, gJ, gK, gL, dQ, cG, dR, dS, cH, dT, dU, cI, cJ, av, gM, gN int64
	var gO, gP, O, cK, gQ, gR, gS, gT, gU, gV, gW, gX, aw, gY, gZ, g0 int64
	var g1, cm, ax, g2, g3, g4, g5, cL, g6, g7, g8, g9, ha, hb, hc, hd int64
	var ay, he, hf, hg, hh, cM, az, hi, hj, hk, hl, cN, hm, hn, ho, hp int64
	var hq, hr, hs, ht, aA, hu, hv, hw, hx, cO, aB, hy, hz, hA, hB, cP int64
	var hC, hD, hE, hF, hG, hH, hI, hJ, ad, hK, hL, hM, hN, dV, hO, hP int64
	var hQ, hR, dW, dX, cQ, dY, cn, dZ, d0, cR, d1, d2, d3, cS, d4, aC int64
	var hS, hT, P, hU, Q, hV, R, S, hW, T, hX, hY, hZ, d5, aD, h0 int64
	var h1, h2, h3, cT, aE, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie int64
	var ig, d6, aF, ih, ii, ij, ik, d7, aG, il, im, in, io, ip, iq, ir int64
	var is, it, iu, iv, iw, d8, aH, ix, iy, iz, iA, d9, aI, iB, iC, iD int64
	var iE, iF, iG, iH, iI, iJ, iK, iL, iM, aJ, iN, iO, iP, iQ, iR, iS int64
	var iT, iU, ea, eb, ec, C, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4 int64
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, aK, i5, i6, y, i7, z int64
	var i8, U, A, i9, B, ja, jb, jc, aL, jd, je, jf, jg, aM, jh, ji int64
	var jj, jk, jl, jm, jn, jo, jp, jq, jr, js, aN, jt, ju, jv, jw, aO int64
	var jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, aP, jJ, jK, jL int64
	var jM, aQ, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, aR, jZ int64
	var j0, j1, j2, ed, ee, c4, ef, V, co, eg, c5, eh, cp, ei, c6, c7 int64
	var aS, j3, j4, j5, j6, W, c8, j7, j8, j9, ka, kb, kc, kd, ke, aT int64
	var kf, kg, kh, ki, cq, aU, kj, kk, kl, km, c9, kn, ko, kp, kq, kr int64
	var ks, kt, ku, aV, kv, kw, kx, ky, da, aW, kz, kA, kB, kC, db, kD int64
	var kE, kF, kG, kH, kI, kJ, kK, aX, kL, kM, kN, kO, dc, aY, kP, kQ int64
	var kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, ej, dd, aZ, k1, k2, k3 int64
	var k4, ek, de, el, em, df, en, eo, dg, dh, a0, k5, k6, k7, k8, X int64
	var di, k9, la, lb, lc, ld, le, lf, lg, a1, lh, li, lj, lk, cr, a2 int64
	var ll, lm, ln, lo, dj, lp, lq, lr, ls, lt, lu, lv, lw, a3, lx, ly int64
	var lz, lA, dk, a4, lB, lC, lD, lE, dl, lF, lG, lH, lI, lJ, lK, lL int64
	var lM, a5, lN, lO, lP, lQ, dm, a6, lR, lS, lT, lU, dn, lV, lW, lX int64
	var lY, lZ, l1, l2, l3, ae, l4, l5, l6, l7, ep, l8, l9, ma, mb, eq int64
	var er, do, es, cs, et, eu, dp, ev, ew, ex, dq, ey, a7, mc, md, Y int64
	var me, Z, mf, aa, ab, mg, ac, mh, mi, mj, ez, a8, mk, ml, mm, mn int64
	var dr, a9, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my, mz, eA, ba int64
	var mA, mB, mC, mD, eB, bb, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN int64
	var mO, mP, eC, bc, mQ, mR, mS, mT, eD, bd, mU, mV, mW, mX, mY, mZ int64
	var m0, m1, m2, m3, m4, m5, be, m6, m7, m8, m9, na, nb, nc, nd, eE int64
	var eF, eG int64
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	ds = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = ct + ds
	D = l0 + 32
	*(*uint8)(unsafe.Add(a, uint32(ct+D))) = uint8(ds)
	eK = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	bg = eK + base.I64_extend_i32_u(ct)<<3
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bg
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	dt = cu & 7
	if dt != 0 {
		du = 8 - dt
		if du != 0 {
			base.MemoryFill(m, cu+D, int32(0), du)
		} else {
		}
		eH = *(*int32)(unsafe.Add(a, uint32(l0)+96))
		dv = eH&-8 + 8
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = dv
		bf = dv
	} else {
		bf = cu
	}
	dw = bf + D
	if 57 <= uint32(bf) {
		dx = 64 - bf
		if dx != 0 {
			base.MemoryFill(m, dw, int32(0), dx)
		} else {
		}
		dz = *(*int64)(unsafe.Add(a, uint32(l0)+80))
		dA = *(*int64)(unsafe.Add(a, uint32(l0)+64))
		dB = *(*int64)(unsafe.Add(a, uint32(l0)+48))
		dC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		dD = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		dE = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		af = dD ^ dE
		bh = base.I32_wrap_i64(af)
		l = 21
		f = 2040
		eL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(l)%32))&f)+uint32(_consts[0])))
		n = 5
		eM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(n)%32))&f)+uint32(_consts[1])))
		u = 40
		d = 255
		b = 3
		eN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		v = 56
		eO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		K = 5
		dF = *(*int64)(unsafe.Add(a, uint32(l0)+40))
		dG = *(*int64)(unsafe.Add(a, uint32(l0)))
		w = 48
		eP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		x = 32
		eQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		o = 13
		eR = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(o)%32))&f)+uint32(_consts[2])))
		eS = *(*int64)(unsafe.Add(a, uint32(bh&d<<(uint(b)%32))+uint32(_consts[3])))
		ag = dF ^ (dG - (eP ^ (eQ ^ (eR ^ eS))))
		bi = base.I32_wrap_i64(ag)
		eT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(o)%32))&f)+uint32(_consts[2])))
		eU = *(*int64)(unsafe.Add(a, uint32(bi&d<<(uint(b)%32))+uint32(_consts[3])))
		eV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		eW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		ah = dB ^ ((dC+(eL^eM^eN^eO))*K - (eT ^ eU ^ eV ^ eW))
		bj = base.I32_wrap_i64(ah)
		eX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(l)%32))&f)+uint32(_consts[0])))
		eY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(n)%32))&f)+uint32(_consts[1])))
		eZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		e0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		dH = *(*int64)(unsafe.Add(a, uint32(l0)+56))
		e1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		e2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		e3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(l)%32))&f)+uint32(_consts[0])))
		e4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(n)%32))&f)+uint32(_consts[1])))
		e5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		e6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		e7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(o)%32))&f)+uint32(_consts[2])))
		e8 = *(*int64)(unsafe.Add(a, uint32(bj&d<<(uint(b)%32))+uint32(_consts[3])))
		ai = dH ^ ((e1^(e2^(e3^e4))+af)*K - (e5 ^ (e6 ^ (e7 ^ e8))))
		bk = base.I32_wrap_i64(ai)
		e9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(o)%32))&f)+uint32(_consts[2])))
		fa = *(*int64)(unsafe.Add(a, uint32(bk&d<<(uint(b)%32))+uint32(_consts[3])))
		fb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		fc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		aj = dA ^ ((eX^eY^eZ^e0+ag)*K - (e9 ^ fa ^ fb ^ fc))
		bl = base.I32_wrap_i64(aj)
		fd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(l)%32))&f)+uint32(_consts[0])))
		fe = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(n)%32))&f)+uint32(_consts[1])))
		ff = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		fg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		dI = *(*int64)(unsafe.Add(a, uint32(l0)+72))
		fh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		fi = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		fj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(l)%32))&f)+uint32(_consts[0])))
		fk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(n)%32))&f)+uint32(_consts[1])))
		fl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		fm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		fn = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(o)%32))&f)+uint32(_consts[2])))
		fo = *(*int64)(unsafe.Add(a, uint32(bl&d<<(uint(b)%32))+uint32(_consts[3])))
		ak = dI ^ ((fh^(fi^(fj^fk))+ah)*K - (fl ^ (fm ^ (fn ^ fo))))
		bm = base.I32_wrap_i64(ak)
		fp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(o)%32))&f)+uint32(_consts[2])))
		fq = *(*int64)(unsafe.Add(a, uint32(bm&d<<(uint(b)%32))+uint32(_consts[3])))
		fr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		fs = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		al = dz ^ ((fd^fe^ff^fg+ai)*K - (fp ^ fq ^ fr ^ fs))
		bn = base.I32_wrap_i64(al)
		ft = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(l)%32))&f)+uint32(_consts[0])))
		fu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(n)%32))&f)+uint32(_consts[1])))
		fv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		fw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		fx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		fy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		fz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(l)%32))&f)+uint32(_consts[0])))
		fA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(n)%32))&f)+uint32(_consts[1])))
		fB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		fC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		fD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(o)%32))&f)+uint32(_consts[2])))
		fE = *(*int64)(unsafe.Add(a, uint32(bn&d<<(uint(b)%32))+uint32(_consts[3])))
		cv = *(*int64)(unsafe.Add(a, uint32(l0)+88))
		am = (fx^(fy^(fz^fA))+aj)*K - (fB ^ (fC ^ (fD ^ fE))) ^ cv
		bo = base.I32_wrap_i64(am)
		fF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(o)%32))&f)+uint32(_consts[2])))
		fG = *(*int64)(unsafe.Add(a, uint32(bo&d<<(uint(b)%32))+uint32(_consts[3])))
		fH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		fI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		dJ = -6510615555426900571
		dK = dD - (cv ^ dJ)
		cw = dK ^ dF
		dL = cw + dB
		L = -1
		cj = 19
		dM = dH - (dL ^ (cw^L)<<(uint(cj)%64))
		cx = dM ^ dA
		dN = dI + cx
		ck = 23
		dO = dz - (dN ^ int64(uint64(cx^L)>>(uint(ck)%64)))
		cy = dO ^ cv
		cz = cy + dK
		an = (ft^fu^fv^fw+ak)*K - (fF ^ fG ^ fH ^ fI) ^ cz
		bp = base.I32_wrap_i64(an)
		fJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(l)%32))&f)+uint32(_consts[0])))
		fK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(n)%32))&f)+uint32(_consts[1])))
		fL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		fM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		N = 7
		cA = cw - (cz ^ (cy^L)<<(uint(cj)%64))
		fN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		fO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		fP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(l)%32))&f)+uint32(_consts[0])))
		fQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(n)%32))&f)+uint32(_consts[1])))
		fR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		fS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		fT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(o)%32))&f)+uint32(_consts[2])))
		fU = *(*int64)(unsafe.Add(a, uint32(bp&d<<(uint(b)%32))+uint32(_consts[3])))
		ao = cA ^ ((fN^(fO^(fP^fQ))+al)*K - (fR ^ (fS ^ (fT ^ fU))))
		bq = base.I32_wrap_i64(ao)
		fV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(o)%32))&f)+uint32(_consts[2])))
		fW = *(*int64)(unsafe.Add(a, uint32(bq&d<<(uint(b)%32))+uint32(_consts[3])))
		fX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		fY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		cl = cA ^ dL
		ap = (fJ^fK^fL^fM+am)*N - (fV ^ fW ^ fX ^ fY) ^ cl
		br = base.I32_wrap_i64(ap)
		fZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(l)%32))&f)+uint32(_consts[0])))
		f0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(n)%32))&f)+uint32(_consts[1])))
		f1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		f2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		cB = cl + dM
		f3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		f4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		f5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(l)%32))&f)+uint32(_consts[0])))
		f6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(n)%32))&f)+uint32(_consts[1])))
		f7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		f8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		f9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(o)%32))&f)+uint32(_consts[2])))
		ga = *(*int64)(unsafe.Add(a, uint32(br&d<<(uint(b)%32))+uint32(_consts[3])))
		aq = cB ^ ((f3^(f4^(f5^f6))+an)*N - (f7 ^ (f8 ^ (f9 ^ ga))))
		bs = base.I32_wrap_i64(aq)
		gb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(o)%32))&f)+uint32(_consts[2])))
		gc = *(*int64)(unsafe.Add(a, uint32(bs&d<<(uint(b)%32))+uint32(_consts[3])))
		gd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		ge = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		cC = cx - (cB ^ int64(uint64(cl^L)>>(uint(ck)%64)))
		ar = (fZ^f0^f1^f2+ao)*N - (gb ^ gc ^ gd ^ ge) ^ cC
		bt = base.I32_wrap_i64(ar)
		gf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(l)%32))&f)+uint32(_consts[0])))
		gg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(n)%32))&f)+uint32(_consts[1])))
		gh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		gi = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		cD = dN ^ cC
		gj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		gk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		gl = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(l)%32))&f)+uint32(_consts[0])))
		gm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(n)%32))&f)+uint32(_consts[1])))
		gn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		gp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		gq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(o)%32))&f)+uint32(_consts[2])))
		gr = *(*int64)(unsafe.Add(a, uint32(bt&d<<(uint(b)%32))+uint32(_consts[3])))
		as = cD ^ ((gj^(gk^(gl^gm))+ap)*N - (gn ^ (gp ^ (gq ^ gr))))
		bu = base.I32_wrap_i64(as)
		gs = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(o)%32))&f)+uint32(_consts[2])))
		gt = *(*int64)(unsafe.Add(a, uint32(bu&d<<(uint(b)%32))+uint32(_consts[3])))
		gu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		gv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		cE = cD + dO
		at = (gf^gg^gh^gi+aq)*N - (gs ^ gt ^ gu ^ gv) ^ cE
		bv = base.I32_wrap_i64(at)
		gw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(l)%32))&f)+uint32(_consts[0])))
		gx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(n)%32))&f)+uint32(_consts[1])))
		gy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		gz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		gA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		gB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		gC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(l)%32))&f)+uint32(_consts[0])))
		gD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(n)%32))&f)+uint32(_consts[1])))
		gE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		gF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		gG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(o)%32))&f)+uint32(_consts[2])))
		gH = *(*int64)(unsafe.Add(a, uint32(bv&d<<(uint(b)%32))+uint32(_consts[3])))
		dP = 81985529216486895
		cF = cy - (cE ^ dP)
		au = (gA^(gB^(gC^gD))+ar)*N - (gE ^ (gF ^ (gG ^ gH))) ^ cF
		bw = base.I32_wrap_i64(au)
		gI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(o)%32))&f)+uint32(_consts[2])))
		gJ = *(*int64)(unsafe.Add(a, uint32(bw&d<<(uint(b)%32))+uint32(_consts[3])))
		gK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		gL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		dQ = cz - (cF ^ dJ)
		cG = dQ ^ cA
		dR = cG + cl
		dS = cB - (dR ^ (cG^L)<<(uint(cj)%64))
		cH = dS ^ cC
		dT = cH + cD
		dU = cE - (dT ^ int64(uint64(cH^L)>>(uint(ck)%64)))
		cI = dU ^ cF
		cJ = cI + dQ
		av = (gw^gx^gy^gz+as)*N - (gI ^ gJ ^ gK ^ gL) ^ cJ
		bx = base.I32_wrap_i64(av)
		gM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(l)%32))&f)+uint32(_consts[0])))
		gN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(n)%32))&f)+uint32(_consts[1])))
		gO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		gP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		O = 9
		cK = cG - (cJ ^ (cI^L)<<(uint(cj)%64))
		gQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		gR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		gS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(l)%32))&f)+uint32(_consts[0])))
		gT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(n)%32))&f)+uint32(_consts[1])))
		gU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		gV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		gW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(o)%32))&f)+uint32(_consts[2])))
		gX = *(*int64)(unsafe.Add(a, uint32(bx&d<<(uint(b)%32))+uint32(_consts[3])))
		aw = cK ^ ((gQ^(gR^(gS^gT))+at)*N - (gU ^ (gV ^ (gW ^ gX))))
		by = base.I32_wrap_i64(aw)
		gY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(o)%32))&f)+uint32(_consts[2])))
		gZ = *(*int64)(unsafe.Add(a, uint32(by&d<<(uint(b)%32))+uint32(_consts[3])))
		g0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		g1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		cm = dR ^ cK
		ax = (gM^gN^gO^gP+au)*O - (gY ^ gZ ^ g0 ^ g1) ^ cm
		bz = base.I32_wrap_i64(ax)
		g2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(l)%32))&f)+uint32(_consts[0])))
		g3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(n)%32))&f)+uint32(_consts[1])))
		g4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		g5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		cL = cm + dS
		g6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		g7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		g8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(l)%32))&f)+uint32(_consts[0])))
		g9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(n)%32))&f)+uint32(_consts[1])))
		ha = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		hb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		hc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(o)%32))&f)+uint32(_consts[2])))
		hd = *(*int64)(unsafe.Add(a, uint32(bz&d<<(uint(b)%32))+uint32(_consts[3])))
		ay = cL ^ ((g6^(g7^(g8^g9))+av)*O - (ha ^ (hb ^ (hc ^ hd))))
		bA = base.I32_wrap_i64(ay)
		he = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(o)%32))&f)+uint32(_consts[2])))
		hf = *(*int64)(unsafe.Add(a, uint32(bA&d<<(uint(b)%32))+uint32(_consts[3])))
		hg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		hh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		cM = cH - (cL ^ int64(uint64(cm^L)>>(uint(ck)%64)))
		az = (g2^g3^g4^g5+aw)*O - (he ^ hf ^ hg ^ hh) ^ cM
		bB = base.I32_wrap_i64(az)
		hi = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(l)%32))&f)+uint32(_consts[0])))
		hj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(n)%32))&f)+uint32(_consts[1])))
		hk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		hl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		cN = dT ^ cM
		hm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		hn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		ho = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(l)%32))&f)+uint32(_consts[0])))
		hp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(n)%32))&f)+uint32(_consts[1])))
		hq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		hr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		hs = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(o)%32))&f)+uint32(_consts[2])))
		ht = *(*int64)(unsafe.Add(a, uint32(bB&d<<(uint(b)%32))+uint32(_consts[3])))
		aA = cN ^ ((hm^(hn^(ho^hp))+ax)*O - (hq ^ (hr ^ (hs ^ ht))))
		bC = base.I32_wrap_i64(aA)
		hu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(o)%32))&f)+uint32(_consts[2])))
		hv = *(*int64)(unsafe.Add(a, uint32(bC&d<<(uint(b)%32))+uint32(_consts[3])))
		hw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		hx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		cO = dU + cN
		aB = (hi^hj^hk^hl+ay)*O - (hu ^ hv ^ hw ^ hx) ^ cO
		bD = base.I32_wrap_i64(aB)
		hy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(l)%32))&f)+uint32(_consts[0])))
		hz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(n)%32))&f)+uint32(_consts[1])))
		hA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		hB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		cP = cI - (cO ^ dP)
		hC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		hD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		hE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(l)%32))&f)+uint32(_consts[0])))
		hF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(n)%32))&f)+uint32(_consts[1])))
		hG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		hH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		hI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(o)%32))&f)+uint32(_consts[2])))
		hJ = *(*int64)(unsafe.Add(a, uint32(bD&d<<(uint(b)%32))+uint32(_consts[3])))
		ad = cP ^ ((hC^(hD^(hE^hF))+az)*O - (hG ^ (hH ^ (hI ^ hJ))))
		bE = base.I32_wrap_i64(ad)
		hK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(o)%32))&f)+uint32(_consts[2])))
		hL = *(*int64)(unsafe.Add(a, uint32(bE&d<<(uint(b)%32))+uint32(_consts[3])))
		hM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(x)%64)))&d<<(uint(b)%32))+uint32(_consts[0])))
		hN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[1])))
		dV = (hy^hz^hA^hB+aA)*O - (hK ^ hL ^ hM ^ hN)
		hO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(v)%64)))<<(uint(b)%32))+uint32(_consts[3])))
		hP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[2])))
		hQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(l)%32))&f)+uint32(_consts[0])))
		hR = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(n)%32))&f)+uint32(_consts[1])))
		dW = (hO ^ (hP ^ (hQ ^ hR)) + aB) * O
		eI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
		if eI&1 != 0 {
			dX = cJ - (cP ^ -6510615555426900571)
			cQ = dX ^ cK
			dY = cQ + cm
			cn = -1
			dZ = 19
			d0 = cL - (dY ^ (cQ^cn)<<(uint(dZ)%64))
			cR = d0 ^ cM
			d1 = cR + cN
			d2 = 23
			d3 = cO - (d1 ^ int64(uint64(cR^cn)>>(uint(d2)%64)))
			cS = d3 ^ cP
			d4 = cS + dX
			aC = d4 ^ dV
			bF = base.I32_wrap_i64(aC)
			E = 21
			p = 2040
			hS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(E)%32))&p)+uint32(_consts[0])))
			F = 5
			hT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(F)%32))&p)+uint32(_consts[1])))
			P = 40
			j = 255
			h = 3
			hU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[2])))
			Q = 56
			hV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[3])))
			R = 9
			S = 48
			hW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(S)%64)))&j<<(uint(h)%32))+uint32(_consts[1])))
			T = 32
			hX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(T)%64)))&j<<(uint(h)%32))+uint32(_consts[0])))
			G = 13
			hY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(G)%32))&p)+uint32(_consts[2])))
			hZ = *(*int64)(unsafe.Add(a, uint32(bF&j<<(uint(h)%32))+uint32(_consts[3])))
			d5 = cQ - (d4 ^ (cS^cn)<<(uint(dZ)%64))
			aD = dW - (hW ^ (hX ^ (hY ^ hZ))) ^ d5
			bG = base.I32_wrap_i64(aD)
			h0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(G)%32))&p)+uint32(_consts[2])))
			h1 = *(*int64)(unsafe.Add(a, uint32(bG&j<<(uint(h)%32))+uint32(_consts[3])))
			h2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(T)%64)))&j<<(uint(h)%32))+uint32(_consts[0])))
			h3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(S)%64)))&j<<(uint(h)%32))+uint32(_consts[1])))
			cT = d5 ^ dY
			aE = (hS^hT^hU^hV+ad)*R - (h0 ^ h1 ^ h2 ^ h3) ^ cT
			bH = base.I32_wrap_i64(aE)
			h4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(E)%32))&p)+uint32(_consts[0])))
			h5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(F)%32))&p)+uint32(_consts[1])))
			h6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[2])))
			h7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[3])))
			h8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[3])))
			h9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[2])))
			ia = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(E)%32))&p)+uint32(_consts[0])))
			ib = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(F)%32))&p)+uint32(_consts[1])))
			ic = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(S)%64)))&j<<(uint(h)%32))+uint32(_consts[1])))
			id = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(T)%64)))&j<<(uint(h)%32))+uint32(_consts[0])))
			ie = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(G)%32))&p)+uint32(_consts[2])))
			ig = *(*int64)(unsafe.Add(a, uint32(bH&j<<(uint(h)%32))+uint32(_consts[3])))
			d6 = d0 + cT
			aF = (h8^(h9^(ia^ib))+aC)*R - (ic ^ (id ^ (ie ^ ig))) ^ d6
			bI = base.I32_wrap_i64(aF)
			ih = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(G)%32))&p)+uint32(_consts[2])))
			ii = *(*int64)(unsafe.Add(a, uint32(bI&j<<(uint(h)%32))+uint32(_consts[3])))
			ij = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(T)%64)))&j<<(uint(h)%32))+uint32(_consts[0])))
			ik = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(S)%64)))&j<<(uint(h)%32))+uint32(_consts[1])))
			d7 = cR - (d6 ^ int64(uint64(cT^cn)>>(uint(d2)%64)))
			aG = (h4^h5^h6^h7+aD)*R - (ih ^ ii ^ ij ^ ik) ^ d7
			bJ = base.I32_wrap_i64(aG)
			il = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(E)%32))&p)+uint32(_consts[0])))
			im = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(F)%32))&p)+uint32(_consts[1])))
			in = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[2])))
			io = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[3])))
			ip = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[3])))
			iq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[2])))
			ir = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(E)%32))&p)+uint32(_consts[0])))
			is = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(F)%32))&p)+uint32(_consts[1])))
			it = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(S)%64)))&j<<(uint(h)%32))+uint32(_consts[1])))
			iu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(T)%64)))&j<<(uint(h)%32))+uint32(_consts[0])))
			iv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(G)%32))&p)+uint32(_consts[2])))
			iw = *(*int64)(unsafe.Add(a, uint32(bJ&j<<(uint(h)%32))+uint32(_consts[3])))
			d8 = d7 ^ d1
			aH = (ip^(iq^(ir^is))+aE)*R - (it ^ (iu ^ (iv ^ iw))) ^ d8
			bK = base.I32_wrap_i64(aH)
			ix = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(G)%32))&p)+uint32(_consts[2])))
			iy = *(*int64)(unsafe.Add(a, uint32(bK&j<<(uint(h)%32))+uint32(_consts[3])))
			iz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(T)%64)))&j<<(uint(h)%32))+uint32(_consts[0])))
			iA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(S)%64)))&j<<(uint(h)%32))+uint32(_consts[1])))
			d9 = d8 + d3
			aI = (il^im^in^io+aF)*R - (ix ^ iy ^ iz ^ iA) ^ d9
			bL = base.I32_wrap_i64(aI)
			iB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(E)%32))&p)+uint32(_consts[0])))
			iC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(F)%32))&p)+uint32(_consts[1])))
			iD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[2])))
			iE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[3])))
			iF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[3])))
			iG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[2])))
			iH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(E)%32))&p)+uint32(_consts[0])))
			iI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(F)%32))&p)+uint32(_consts[1])))
			iJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(S)%64)))&j<<(uint(h)%32))+uint32(_consts[1])))
			iK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(T)%64)))&j<<(uint(h)%32))+uint32(_consts[0])))
			iL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(G)%32))&p)+uint32(_consts[2])))
			iM = *(*int64)(unsafe.Add(a, uint32(bL&j<<(uint(h)%32))+uint32(_consts[3])))
			aJ = (iF^(iG^(iH^iI))+aG)*R - (iJ ^ (iK ^ (iL ^ iM))) ^ (cS - (d9 ^ 81985529216486895))
			bM = base.I32_wrap_i64(aJ)
			iN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(G)%32))&p)+uint32(_consts[2])))
			iO = *(*int64)(unsafe.Add(a, uint32(bM&j<<(uint(h)%32))+uint32(_consts[3])))
			iP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(T)%64)))&j<<(uint(h)%32))+uint32(_consts[0])))
			iQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(S)%64)))&j<<(uint(h)%32))+uint32(_consts[1])))
			iR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[3])))
			iS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[2])))
			iT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(E)%32))&p)+uint32(_consts[0])))
			iU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(F)%32))&p)+uint32(_consts[1])))
			ea = aJ
			eb = (iB^iC^iD^iE+aH)*R - (iN ^ iO ^ iP ^ iQ)
			ec = (iR ^ (iS ^ (iT ^ iU)) + aI) * R
		} else {
			ea = ad
			eb = dV
			ec = dW
		}
		C = 0
		*(*int64)(unsafe.Add(a, uint32(D)+48)) = C
		*(*int64)(unsafe.Add(a, uint32(D)+40)) = C
		*(*int64)(unsafe.Add(a, uint32(D)+32)) = C
		*(*int64)(unsafe.Add(a, uint32(D)+24)) = C
		*(*int64)(unsafe.Add(a, uint32(D)+16)) = C
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = C
		*(*int64)(unsafe.Add(a, uint32(D))) = C
		cU = C
		cV = C
		cW = C
		cX = C
		cY = ea - dC
		cZ = eb + dE
		c0 = C
		c1 = C
		c2 = ec ^ dG
		c3 = C
	} else {
		dy = 56 - bf
		if dy != 0 {
			base.MemoryFill(m, dw, int32(0), dy)
		} else {
		}
		iV = *(*int64)(unsafe.Add(a, uint32(l0)+72))
		iW = *(*int64)(unsafe.Add(a, uint32(l0)+64))
		iX = *(*int64)(unsafe.Add(a, uint32(l0)+56))
		iY = *(*int64)(unsafe.Add(a, uint32(l0)+48))
		iZ = *(*int64)(unsafe.Add(a, uint32(l0)+40))
		i0 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		i1 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		i2 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		i3 = *(*int64)(unsafe.Add(a, uint32(l0)))
		i4 = *(*int64)(unsafe.Add(a, uint32(l0)+80))
		cU = iW
		cV = iY
		cW = iX
		cX = iV
		cY = i2
		cZ = i1
		c0 = iZ
		c1 = i0
		c2 = i3
		c3 = i4
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = bg
	aK = cZ ^ c1
	bN = base.I32_wrap_i64(aK)
	q = 21
	g = 2040
	i5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(q)%32))&g)+uint32(_consts[0])))
	r = 5
	i6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(r)%32))&g)+uint32(_consts[1])))
	y = 40
	e = 255
	c = 3
	i7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	z = 56
	i8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
	U = 5
	A = 48
	i9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
	B = 32
	ja = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	s = 13
	jb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(s)%32))&g)+uint32(_consts[2])))
	jc = *(*int64)(unsafe.Add(a, uint32(bN&e<<(uint(c)%32))+uint32(_consts[3])))
	aL = c2 - (i9 ^ (ja ^ (jb ^ jc))) ^ c0
	bO = base.I32_wrap_i64(aL)
	jd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(s)%32))&g)+uint32(_consts[2])))
	je = *(*int64)(unsafe.Add(a, uint32(bO&e<<(uint(c)%32))+uint32(_consts[3])))
	jf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	jg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
	aM = (i5^i6^i7^i8+cY)*U - (jd ^ je ^ jf ^ jg) ^ cV
	bP = base.I32_wrap_i64(aM)
	jh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(q)%32))&g)+uint32(_consts[0])))
	ji = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(r)%32))&g)+uint32(_consts[1])))
	jj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	jk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
	jl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
	jm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	jn = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(q)%32))&g)+uint32(_consts[0])))
	jo = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(r)%32))&g)+uint32(_consts[1])))
	jp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
	jq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	jr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(s)%32))&g)+uint32(_consts[2])))
	js = *(*int64)(unsafe.Add(a, uint32(bP&e<<(uint(c)%32))+uint32(_consts[3])))
	aN = (jl^(jm^(jn^jo))+aK)*U - (jp ^ (jq ^ (jr ^ js))) ^ cW
	bQ = base.I32_wrap_i64(aN)
	jt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(s)%32))&g)+uint32(_consts[2])))
	ju = *(*int64)(unsafe.Add(a, uint32(bQ&e<<(uint(c)%32))+uint32(_consts[3])))
	jv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	jw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
	aO = (jh^ji^jj^jk+aL)*U - (jt ^ ju ^ jv ^ jw) ^ cU
	bR = base.I32_wrap_i64(aO)
	jx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(q)%32))&g)+uint32(_consts[0])))
	jy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(r)%32))&g)+uint32(_consts[1])))
	jz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	jA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
	jB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
	jC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	jD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(q)%32))&g)+uint32(_consts[0])))
	jE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(r)%32))&g)+uint32(_consts[1])))
	jF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
	jG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	jH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(s)%32))&g)+uint32(_consts[2])))
	jI = *(*int64)(unsafe.Add(a, uint32(bR&e<<(uint(c)%32))+uint32(_consts[3])))
	aP = (jB^(jC^(jD^jE))+aM)*U - (jF ^ (jG ^ (jH ^ jI))) ^ cX
	bS = base.I32_wrap_i64(aP)
	jJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bS)>>(uint(s)%32))&g)+uint32(_consts[2])))
	jK = *(*int64)(unsafe.Add(a, uint32(bS&e<<(uint(c)%32))+uint32(_consts[3])))
	jL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	jM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
	aQ = (jx^jy^jz^jA+aN)*U - (jJ ^ jK ^ jL ^ jM) ^ c3
	bT = base.I32_wrap_i64(aQ)
	jN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(q)%32))&g)+uint32(_consts[0])))
	jO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(r)%32))&g)+uint32(_consts[1])))
	jP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	jQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
	jR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
	jS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	jT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bS)>>(uint(q)%32))&g)+uint32(_consts[0])))
	jU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bS)>>(uint(r)%32))&g)+uint32(_consts[1])))
	jV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
	jW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	jX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(s)%32))&g)+uint32(_consts[2])))
	jY = *(*int64)(unsafe.Add(a, uint32(bT&e<<(uint(c)%32))+uint32(_consts[3])))
	aR = (jR^(jS^(jT^jU))+aO)*U - (jV ^ (jW ^ (jX ^ jY))) ^ bg
	bU = base.I32_wrap_i64(aR)
	jZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(s)%32))&g)+uint32(_consts[2])))
	j0 = *(*int64)(unsafe.Add(a, uint32(bU&e<<(uint(c)%32))+uint32(_consts[3])))
	j1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	j2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
	ed = -6510615555426900571
	ee = c1 - (bg ^ ed)
	c4 = c0 ^ ee
	ef = cV + c4
	V = -1
	co = 19
	eg = cW - (ef ^ (c4^V)<<(uint(co)%64))
	c5 = eg ^ cU
	eh = c5 + cX
	cp = 23
	ei = c3 - (eh ^ int64(uint64(c5^V)>>(uint(cp)%64)))
	c6 = ei ^ bg
	c7 = c6 + ee
	aS = (jN^jO^jP^jQ+aP)*U - (jZ ^ j0 ^ j1 ^ j2) ^ c7
	bV = base.I32_wrap_i64(aS)
	j3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(q)%32))&g)+uint32(_consts[0])))
	j4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(r)%32))&g)+uint32(_consts[1])))
	j5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	j6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
	W = 7
	c8 = c4 - (c7 ^ (c6^V)<<(uint(co)%64))
	j7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
	j8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	j9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(q)%32))&g)+uint32(_consts[0])))
	ka = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(r)%32))&g)+uint32(_consts[1])))
	kb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
	kc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	kd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(s)%32))&g)+uint32(_consts[2])))
	ke = *(*int64)(unsafe.Add(a, uint32(bV&e<<(uint(c)%32))+uint32(_consts[3])))
	aT = c8 ^ ((j7^(j8^(j9^ka))+aQ)*U - (kb ^ (kc ^ (kd ^ ke))))
	bW = base.I32_wrap_i64(aT)
	kf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(s)%32))&g)+uint32(_consts[2])))
	kg = *(*int64)(unsafe.Add(a, uint32(bW&e<<(uint(c)%32))+uint32(_consts[3])))
	kh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	ki = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
	cq = ef ^ c8
	aU = (j3^j4^j5^j6+aR)*W - (kf ^ kg ^ kh ^ ki) ^ cq
	bX = base.I32_wrap_i64(aU)
	kj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(q)%32))&g)+uint32(_consts[0])))
	kk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(r)%32))&g)+uint32(_consts[1])))
	kl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	km = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
	c9 = cq + eg
	kn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
	ko = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	kp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(q)%32))&g)+uint32(_consts[0])))
	kq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(r)%32))&g)+uint32(_consts[1])))
	kr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
	ks = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	kt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(s)%32))&g)+uint32(_consts[2])))
	ku = *(*int64)(unsafe.Add(a, uint32(bX&e<<(uint(c)%32))+uint32(_consts[3])))
	aV = c9 ^ ((kn^(ko^(kp^kq))+aS)*W - (kr ^ (ks ^ (kt ^ ku))))
	bY = base.I32_wrap_i64(aV)
	kv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(s)%32))&g)+uint32(_consts[2])))
	kw = *(*int64)(unsafe.Add(a, uint32(bY&e<<(uint(c)%32))+uint32(_consts[3])))
	kx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	ky = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
	da = c5 - (c9 ^ int64(uint64(cq^V)>>(uint(cp)%64)))
	aW = (kj^kk^kl^km+aT)*W - (kv ^ kw ^ kx ^ ky) ^ da
	bZ = base.I32_wrap_i64(aW)
	kz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(q)%32))&g)+uint32(_consts[0])))
	kA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(r)%32))&g)+uint32(_consts[1])))
	kB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	kC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
	db = da ^ eh
	kD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
	kE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	kF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(q)%32))&g)+uint32(_consts[0])))
	kG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(r)%32))&g)+uint32(_consts[1])))
	kH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
	kI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	kJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(s)%32))&g)+uint32(_consts[2])))
	kK = *(*int64)(unsafe.Add(a, uint32(bZ&e<<(uint(c)%32))+uint32(_consts[3])))
	aX = db ^ ((kD^(kE^(kF^kG))+aU)*W - (kH ^ (kI ^ (kJ ^ kK))))
	b0 = base.I32_wrap_i64(aX)
	kL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(s)%32))&g)+uint32(_consts[2])))
	kM = *(*int64)(unsafe.Add(a, uint32(b0&e<<(uint(c)%32))+uint32(_consts[3])))
	kN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	kO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
	dc = db + ei
	aY = (kz^kA^kB^kC+aV)*W - (kL ^ kM ^ kN ^ kO) ^ dc
	b1 = base.I32_wrap_i64(aY)
	kP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(q)%32))&g)+uint32(_consts[0])))
	kQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(r)%32))&g)+uint32(_consts[1])))
	kR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	kS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
	kT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
	kU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	kV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(q)%32))&g)+uint32(_consts[0])))
	kW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(r)%32))&g)+uint32(_consts[1])))
	kX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
	kY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	kZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(s)%32))&g)+uint32(_consts[2])))
	k0 = *(*int64)(unsafe.Add(a, uint32(b1&e<<(uint(c)%32))+uint32(_consts[3])))
	ej = 81985529216486895
	dd = c6 - (dc ^ ej)
	aZ = (kT^(kU^(kV^kW))+aW)*W - (kX ^ (kY ^ (kZ ^ k0))) ^ dd
	b2 = base.I32_wrap_i64(aZ)
	k1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(s)%32))&g)+uint32(_consts[2])))
	k2 = *(*int64)(unsafe.Add(a, uint32(b2&e<<(uint(c)%32))+uint32(_consts[3])))
	k3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	k4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
	ek = c7 - (dd ^ ed)
	de = ek ^ c8
	el = de + cq
	em = c9 - (el ^ (de^V)<<(uint(co)%64))
	df = em ^ da
	en = df + db
	eo = dc - (en ^ int64(uint64(df^V)>>(uint(cp)%64)))
	dg = eo ^ dd
	dh = dg + ek
	a0 = (kP^kQ^kR^kS+aX)*W - (k1 ^ k2 ^ k3 ^ k4) ^ dh
	b3 = base.I32_wrap_i64(a0)
	k5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(q)%32))&g)+uint32(_consts[0])))
	k6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(r)%32))&g)+uint32(_consts[1])))
	k7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	k8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
	X = 9
	di = de - (dh ^ (dg^V)<<(uint(co)%64))
	k9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
	la = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	lb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(q)%32))&g)+uint32(_consts[0])))
	lc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(r)%32))&g)+uint32(_consts[1])))
	ld = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
	le = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	lf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(s)%32))&g)+uint32(_consts[2])))
	lg = *(*int64)(unsafe.Add(a, uint32(b3&e<<(uint(c)%32))+uint32(_consts[3])))
	a1 = di ^ ((k9^(la^(lb^lc))+aY)*W - (ld ^ (le ^ (lf ^ lg))))
	b4 = base.I32_wrap_i64(a1)
	lh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(s)%32))&g)+uint32(_consts[2])))
	li = *(*int64)(unsafe.Add(a, uint32(b4&e<<(uint(c)%32))+uint32(_consts[3])))
	lj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	lk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
	cr = di ^ el
	a2 = (k5^k6^k7^k8+aZ)*X - (lh ^ li ^ lj ^ lk) ^ cr
	b5 = base.I32_wrap_i64(a2)
	ll = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(q)%32))&g)+uint32(_consts[0])))
	lm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(r)%32))&g)+uint32(_consts[1])))
	ln = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	lo = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
	dj = em + cr
	lp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
	lq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	lr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(q)%32))&g)+uint32(_consts[0])))
	ls = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(r)%32))&g)+uint32(_consts[1])))
	lt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
	lu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	lv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(s)%32))&g)+uint32(_consts[2])))
	lw = *(*int64)(unsafe.Add(a, uint32(b5&e<<(uint(c)%32))+uint32(_consts[3])))
	a3 = dj ^ ((lp^(lq^(lr^ls))+a0)*X - (lt ^ (lu ^ (lv ^ lw))))
	b6 = base.I32_wrap_i64(a3)
	lx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(s)%32))&g)+uint32(_consts[2])))
	ly = *(*int64)(unsafe.Add(a, uint32(b6&e<<(uint(c)%32))+uint32(_consts[3])))
	lz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	lA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
	dk = df - (dj ^ int64(uint64(cr^V)>>(uint(cp)%64)))
	a4 = (ll^lm^ln^lo+a1)*X - (lx ^ ly ^ lz ^ lA) ^ dk
	b7 = base.I32_wrap_i64(a4)
	lB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(q)%32))&g)+uint32(_consts[0])))
	lC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(r)%32))&g)+uint32(_consts[1])))
	lD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	lE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
	dl = dk ^ en
	lF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
	lG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	lH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(q)%32))&g)+uint32(_consts[0])))
	lI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(r)%32))&g)+uint32(_consts[1])))
	lJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
	lK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	lL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(s)%32))&g)+uint32(_consts[2])))
	lM = *(*int64)(unsafe.Add(a, uint32(b7&e<<(uint(c)%32))+uint32(_consts[3])))
	a5 = dl ^ ((lF^(lG^(lH^lI))+a2)*X - (lJ ^ (lK ^ (lL ^ lM))))
	b8 = base.I32_wrap_i64(a5)
	lN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(s)%32))&g)+uint32(_consts[2])))
	lO = *(*int64)(unsafe.Add(a, uint32(b8&e<<(uint(c)%32))+uint32(_consts[3])))
	lP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	lQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
	dm = dl + eo
	a6 = (lB^lC^lD^lE+a3)*X - (lN ^ lO ^ lP ^ lQ) ^ dm
	b9 = base.I32_wrap_i64(a6)
	lR = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(q)%32))&g)+uint32(_consts[0])))
	lS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(r)%32))&g)+uint32(_consts[1])))
	lT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	lU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
	dn = dg - (dm ^ ej)
	lV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
	lW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	lX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(q)%32))&g)+uint32(_consts[0])))
	lY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(r)%32))&g)+uint32(_consts[1])))
	lZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
	l1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	l2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(s)%32))&g)+uint32(_consts[2])))
	l3 = *(*int64)(unsafe.Add(a, uint32(b9&e<<(uint(c)%32))+uint32(_consts[3])))
	ae = dn ^ ((lV^(lW^(lX^lY))+a4)*X - (lZ ^ (l1 ^ (l2 ^ l3))))
	ca = base.I32_wrap_i64(ae)
	l4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ca)>>(uint(s)%32))&g)+uint32(_consts[2])))
	l5 = *(*int64)(unsafe.Add(a, uint32(ca&e<<(uint(c)%32))+uint32(_consts[3])))
	l6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(B)%64)))&e<<(uint(c)%32))+uint32(_consts[0])))
	l7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[1])))
	ep = (lR^lS^lT^lU+a5)*X - (l4 ^ l5 ^ l6 ^ l7)
	l8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(z)%64)))<<(uint(c)%32))+uint32(_consts[3])))
	l9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[2])))
	ma = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ca)>>(uint(q)%32))&g)+uint32(_consts[0])))
	mb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ca)>>(uint(r)%32))&g)+uint32(_consts[1])))
	eq = (l8 ^ (l9 ^ (ma ^ mb)) + a6) * X
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	if eJ&1 != 0 {
		er = dh - (dn ^ -6510615555426900571)
		do = er ^ di
		es = do + cr
		cs = -1
		et = 19
		eu = dj - (es ^ (do^cs)<<(uint(et)%64))
		dp = eu ^ dk
		ev = dp + dl
		ew = 23
		ex = dm - (ev ^ int64(uint64(dp^cs)>>(uint(ew)%64)))
		dq = ex ^ dn
		ey = dq + er
		a7 = ey ^ ep
		cb = base.I32_wrap_i64(a7)
		H = 21
		t = 2040
		mc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(H)%32))&t)+uint32(_consts[0])))
		I = 5
		md = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(I)%32))&t)+uint32(_consts[1])))
		Y = 40
		k = 255
		i = 3
		me = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(Y)%64)))&k<<(uint(i)%32))+uint32(_consts[2])))
		Z = 56
		mf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(Z)%64)))<<(uint(i)%32))+uint32(_consts[3])))
		aa = 9
		ab = 48
		mg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(ab)%64)))&k<<(uint(i)%32))+uint32(_consts[1])))
		ac = 32
		mh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(ac)%64)))&k<<(uint(i)%32))+uint32(_consts[0])))
		J = 13
		mi = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(J)%32))&t)+uint32(_consts[2])))
		mj = *(*int64)(unsafe.Add(a, uint32(cb&k<<(uint(i)%32))+uint32(_consts[3])))
		ez = do - (ey ^ (dq^cs)<<(uint(et)%64))
		a8 = eq - (mg ^ (mh ^ (mi ^ mj))) ^ ez
		cc = base.I32_wrap_i64(a8)
		mk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cc)>>(uint(J)%32))&t)+uint32(_consts[2])))
		ml = *(*int64)(unsafe.Add(a, uint32(cc&k<<(uint(i)%32))+uint32(_consts[3])))
		mm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(ac)%64)))&k<<(uint(i)%32))+uint32(_consts[0])))
		mn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(ab)%64)))&k<<(uint(i)%32))+uint32(_consts[1])))
		dr = ez ^ es
		a9 = (mc^md^me^mf+ae)*aa - (mk ^ ml ^ mm ^ mn) ^ dr
		cd = base.I32_wrap_i64(a9)
		mo = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cd)>>(uint(H)%32))&t)+uint32(_consts[0])))
		mp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cd)>>(uint(I)%32))&t)+uint32(_consts[1])))
		mq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(Y)%64)))&k<<(uint(i)%32))+uint32(_consts[2])))
		mr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(Z)%64)))<<(uint(i)%32))+uint32(_consts[3])))
		ms = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(Z)%64)))<<(uint(i)%32))+uint32(_consts[3])))
		mt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(Y)%64)))&k<<(uint(i)%32))+uint32(_consts[2])))
		mu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cc)>>(uint(H)%32))&t)+uint32(_consts[0])))
		mv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cc)>>(uint(I)%32))&t)+uint32(_consts[1])))
		mw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(ab)%64)))&k<<(uint(i)%32))+uint32(_consts[1])))
		mx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(ac)%64)))&k<<(uint(i)%32))+uint32(_consts[0])))
		my = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cd)>>(uint(J)%32))&t)+uint32(_consts[2])))
		mz = *(*int64)(unsafe.Add(a, uint32(cd&k<<(uint(i)%32))+uint32(_consts[3])))
		eA = dr + eu
		ba = (ms^(mt^(mu^mv))+a7)*aa - (mw ^ (mx ^ (my ^ mz))) ^ eA
		ce = base.I32_wrap_i64(ba)
		mA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ce)>>(uint(J)%32))&t)+uint32(_consts[2])))
		mB = *(*int64)(unsafe.Add(a, uint32(ce&k<<(uint(i)%32))+uint32(_consts[3])))
		mC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(ac)%64)))&k<<(uint(i)%32))+uint32(_consts[0])))
		mD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(ab)%64)))&k<<(uint(i)%32))+uint32(_consts[1])))
		eB = dp - (eA ^ int64(uint64(dr^cs)>>(uint(ew)%64)))
		bb = (mo^mp^mq^mr+a8)*aa - (mA ^ mB ^ mC ^ mD) ^ eB
		cf = base.I32_wrap_i64(bb)
		mE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cf)>>(uint(H)%32))&t)+uint32(_consts[0])))
		mF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cf)>>(uint(I)%32))&t)+uint32(_consts[1])))
		mG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(Y)%64)))&k<<(uint(i)%32))+uint32(_consts[2])))
		mH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(Z)%64)))<<(uint(i)%32))+uint32(_consts[3])))
		mI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(Z)%64)))<<(uint(i)%32))+uint32(_consts[3])))
		mJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(Y)%64)))&k<<(uint(i)%32))+uint32(_consts[2])))
		mK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ce)>>(uint(H)%32))&t)+uint32(_consts[0])))
		mL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ce)>>(uint(I)%32))&t)+uint32(_consts[1])))
		mM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(ab)%64)))&k<<(uint(i)%32))+uint32(_consts[1])))
		mN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(ac)%64)))&k<<(uint(i)%32))+uint32(_consts[0])))
		mO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cf)>>(uint(J)%32))&t)+uint32(_consts[2])))
		mP = *(*int64)(unsafe.Add(a, uint32(cf&k<<(uint(i)%32))+uint32(_consts[3])))
		eC = eB ^ ev
		bc = (mI^(mJ^(mK^mL))+a9)*aa - (mM ^ (mN ^ (mO ^ mP))) ^ eC
		cg = base.I32_wrap_i64(bc)
		mQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cg)>>(uint(J)%32))&t)+uint32(_consts[2])))
		mR = *(*int64)(unsafe.Add(a, uint32(cg&k<<(uint(i)%32))+uint32(_consts[3])))
		mS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(ac)%64)))&k<<(uint(i)%32))+uint32(_consts[0])))
		mT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(ab)%64)))&k<<(uint(i)%32))+uint32(_consts[1])))
		eD = eC + ex
		bd = (mE^mF^mG^mH+ba)*aa - (mQ ^ mR ^ mS ^ mT) ^ eD
		ch = base.I32_wrap_i64(bd)
		mU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(H)%32))&t)+uint32(_consts[0])))
		mV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(I)%32))&t)+uint32(_consts[1])))
		mW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(Y)%64)))&k<<(uint(i)%32))+uint32(_consts[2])))
		mX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(Z)%64)))<<(uint(i)%32))+uint32(_consts[3])))
		mY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(Z)%64)))<<(uint(i)%32))+uint32(_consts[3])))
		mZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(Y)%64)))&k<<(uint(i)%32))+uint32(_consts[2])))
		m0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cg)>>(uint(H)%32))&t)+uint32(_consts[0])))
		m1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cg)>>(uint(I)%32))&t)+uint32(_consts[1])))
		m2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(ab)%64)))&k<<(uint(i)%32))+uint32(_consts[1])))
		m3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(ac)%64)))&k<<(uint(i)%32))+uint32(_consts[0])))
		m4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(J)%32))&t)+uint32(_consts[2])))
		m5 = *(*int64)(unsafe.Add(a, uint32(ch&k<<(uint(i)%32))+uint32(_consts[3])))
		be = (mY^(mZ^(m0^m1))+bb)*aa - (m2 ^ (m3 ^ (m4 ^ m5))) ^ (dq - (eD ^ 81985529216486895))
		ci = base.I32_wrap_i64(be)
		m6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ci)>>(uint(J)%32))&t)+uint32(_consts[2])))
		m7 = *(*int64)(unsafe.Add(a, uint32(ci&k<<(uint(i)%32))+uint32(_consts[3])))
		m8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(ac)%64)))&k<<(uint(i)%32))+uint32(_consts[0])))
		m9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(ab)%64)))&k<<(uint(i)%32))+uint32(_consts[1])))
		na = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(Z)%64)))<<(uint(i)%32))+uint32(_consts[3])))
		nb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(Y)%64)))&k<<(uint(i)%32))+uint32(_consts[2])))
		nc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ci)>>(uint(H)%32))&t)+uint32(_consts[0])))
		nd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ci)>>(uint(I)%32))&t)+uint32(_consts[1])))
		eE = be
		eF = (mU^mV^mW^mX+bc)*aa - (m6 ^ m7 ^ m8 ^ m9)
		eG = (na ^ (nb ^ (nc ^ nd)) + bd) * aa
	} else {
		eE = ae
		eF = ep
		eG = eq
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eF + cZ
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eE - cY
	*(*int64)(unsafe.Add(a, uint32(l0))) = eG ^ c2
	return
}
func Fn4323(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aM, dW, e, dX, k, dY, aK, aN, dZ, d0, aO, aP, d1, aQ, d2, d3 int32
	var d4, d5, d6, d7, d8, aR, aL, d9, aS, ea, eb, ec, ed, f, ee, aT int32
	var ef, eg, eh, ei, ej, aU, ek, b, el, em, en, c, eo, ep, l, eq int32
	var er, es, et, eu, aV, ev, n, ew, ex, ey, ez, eA, aW, aX, eB, o int32
	var eC, eD, eE, eF, eG, aY, eH, p, eI, eJ, eK, eL, eM, aZ, eN, q int32
	var eO, eP, eQ, eR, eS, a0, a1, eT, r, eU, eV, eW, eX, eY, a2, eZ int32
	var s, e0, e1, e2, e3, e4, a3, e5, t, e6, e7, e8, e9, fa, a4, fb int32
	var u, fc, fd, fe, ff, fg, a5, fh, v, fi, fj, fk, fl, fm, a6, a7 int32
	var fn, w, fo, fp, fq, fr, fs, a8, ft, x, fu, fv, fw, fx, fy, a9 int32
	var fz, y, fA, fB, fC, fD, fE, ba, bb, fF, z, fG, fH, fI, fJ, fK int32
	var bc, fL, A, fM, fN, fO, fP, fQ, bd, fR, B, fS, fT, fU, fV, fW int32
	var be, fX, C, fY, fZ, f0, f1, f2, bf, bg, f3, D, f4, f5, f6, f7 int32
	var f8, bh, f9, E, ga, gb, gc, gd, ge, bi, gf, F, gg, gh, gi, gj int32
	var gk, bj, bk, gl, G, gm, gn, gp, gq, gr, bl, gs, H, gt, gu, gv int32
	var gw, gx, bm, gy, I, gz, gA, gB, gC, gD, bn, gE, J, gF, gG, gH int32
	var gI, gJ, bo, gK, K, gL, gM, gN, gO, gP, bp, gQ, L, gR, gS, gT int32
	var gU, gV, bq, br, gW, N, gX, gY, gZ, g0, g1, bs, g2, O, g3, g4 int32
	var g5, g6, g7, bt, g8, P, g9, ha, hb, hc, hd, bu, he, Q, hf, hg int32
	var hh, hi, hj, bv, hk, R, hl, hm, hn, ho, hp, bw, hq, S, hr, hs int32
	var ht, hu, hv, bx, hw, T, hx, hy, hz, hA, hB, by, bz, hC, U, hD int32
	var hE, hF, hG, hH, bA, hI, V, hJ, hK, hL, hM, hN, bB, bC, hO, W int32
	var hP, hQ, hR, hS, hT, bD, hU, X, hV, hW, hX, hY, hZ, bE, h0, Y int32
	var h1, h2, h3, h4, h5, bF, bG, h6, Z, h7, h8, h9, ia, ib, bH, ic int32
	var aa, id, ie, ig, ih, ii, bI, ij, ab, ik, il, im, in, io, bJ, ip int32
	var ac, iq, ir, is, it, iu, bK, iv, ad, iw, ix, iy, iz, iA, bL, iB int32
	var ae, iC, iD, iE, iF, iG, bM, iH, af, iI, iJ, iK, iL, iM, bN, iN int32
	var ag, iO, iP, iQ, iR, iS, bO, iT, ah, iU, iV, iW, iX, iY, bP, iZ int32
	var ai, i0, i1, i2, i3, i4, bQ, i5, aj, i6, i7, i8, i9, ja, bR, jb int32
	var ak, jc, jd, je, jf, jg, bS, bT, jh, al, ji, jj, jk, jl, jm, bU int32
	var jn, am, jo, jp, jq, jr, js, bV, jt, an, ju, jv, jw, jx, jy, bW int32
	var jz, ao, jA, jB, jC, jD, jE, bX, jF, ap, jG, jH, jI, jJ, jK, bY int32
	var jL, aq, jM, jN, jO, jP, jQ, bZ, jR, ar, jS, jT, jU, jV, jW, b0 int32
	var b1, jX, as, jY, jZ, j0, j1, j2, b2, j3, at, j4, j5, j6, j7, j8 int32
	var b3, j9, au, ka, kb, kc, kd, ke, b4, kf, av, kg, kh, ki, kj, kk int32
	var b5, b6, kl, aw, km, kn, ko, kp, kq, b7, kr, ax, ks, kt, ku, kv int32
	var kw, b8, b9, kx, ay, ky, kz, kA, kB, kC, ca, kD, az, kE, kF, kG int32
	var kH, kI, cb, i, kJ, kK, kL, kM, kN, aA, kO, kP, kQ, kR, kS, cc int32
	var kT, aB, kU, kV, kW, kX, kY, cd, ce, kZ, aC, k0, k1, k2, k3, k4 int32
	var cf, k5, aD, k6, k7, k8, k9, la, cg, lb, aE, lc, ld, le, lf, lg int32
	var ch, ci, lh, aF, li, lj, lk, ll, lm, cj, ln, aG, lo, lp, lq, lr int32
	var ls, ck, lt, aH, lu, lv, lw, lx, ly, cl, cm, lz, aI, lA, lB, lC int32
	var lD, lE, cn, co, lF, cp, lG, lH, cq, lI, lJ, lK, lL, cr, lM, lN int32
	var cs, lO, lP, lQ, ct, cu, lR, d, lS, lT, lU, lV, j, lW, lX, g int32
	var lY, cv, cw, lZ, l2, l3, l4, cx, cy, cz, l5, l6, l7, cA, aJ, l8 int32
	var h, l9, cB, ma, mb, mc, md, cC, cD, cE int32
	var cF, me, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT int64
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 int64
	var da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp int64
	var dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF int64
	var dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dZ, ec, eg, er, ex, eD, eJ, eP, eV, e1, e7, fd, fj, fp, fv, fB
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fH, fN, fT, fZ, f5, gb, gh, gn, gu, gA, gG, gM, gS, gY, g4, ha
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hg, hm, hs, hy, hE, hK, hQ, hW, h2, h8, ie, il, ir, ix, iD, iJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iP, iV, i1, i7, jd, jj, jp, jv, jB, jH, jN, jT, jZ, j5, kb, kh
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kn, kt, kz, kF, kP, kV, k1, k7, ld, lj, lp, lv, lB, lJ, lP, lZ
	_ = ma
	aM = 0
	dW = m.G0
	e = dW - 400
	m.G0 = e
	dX = m.G0
	k = dX - 16
	m.G0 = k
	Fn11260(m, 25546608, 266, aM, 1)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	aK = aM
aA:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 13
	aN = aK + 22757936
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	dZ = Fn11298(m, 25546608, aN, 5, k)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	aO = aK + 12
	if aO != 3192 {
		aK = aO
		goto aA
	}
	m.G0 = k + 16
	aP = 0
	Fn11260(m, 25546200, aP, aP, 1)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	aQ = 0
	Fn11260(m, 25546244, aQ, aQ, 1)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = Fn11518(m, 0, 3235, 8802055, l1)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = d3
	d5 = *(*int32)(unsafe.Add(a, _consts[5]))
	base.MemoryFill(m, e+68, int32(0), int32(332))
	d6 = *(*int32)(unsafe.Add(a, _consts[6]))
	d7 = m.T0[d6].(func(*base.Module, int32, int32, int32) int32)(m, 8648813, 12, 1)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(e)+388)) = aR
	*(*int32)(unsafe.Add(a, uint32(e)+308)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = d7
	aL = Fn9623(m, e+68, d5, aR)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	cF = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = cF
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 4
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aS
	ea = *(*int32)(unsafe.Add(a, _consts[7]))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+108))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cF
	ec = Fn9635(m, aL, eb, e+48, 2, aS, e+8)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 1
	f = Fn9441(m, 32)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 38654705664
	*(*int64)(unsafe.Add(a, uint32(f))) = 644245094401
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+25)) = uint8(aT)
	ef = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(ef)
	me = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = me
	cG = 558345748480
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cG
	*(*int64)(unsafe.Add(a, uint32(e))) = cG
	eg = Fn9635(m, aL, f, e+24, 1, aT, e)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ei&64 != 0 {
		goto b
	}
	ej = *(*int32)(unsafe.Add(a, uint32(f)))
	aU = ej - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto b
	}
	Fn28045(m, f)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, _consts[10])) = aL
	ek = m.G0
	b = ek - 2704
	m.G0 = b
	base.MemoryFill(m, b+2372, int32(0), int32(332))
	el = *(*int32)(unsafe.Add(a, _consts[6]))
	em = m.T0[el].(func(*base.Module, int32, int32, int32) int32)(m, 9069223, 3, 1)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = 22755440
	*(*int32)(unsafe.Add(a, uint32(b)+2612)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = em
	c = Fn9623(m, b+2372, 0, 536870912)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2360)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2352)) = 0
	ep = *(*int32)(unsafe.Add(a, _consts[6]))
	l = m.T0[ep].(func(*base.Module, int32, int32, int32) int32)(m, 9082115, 10, 1)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	cH = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cH
	er = Fn9648(m, c, l, b+2352, 1, 0, b+584)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if et&64 != 0 {
		goto c
	}
	eu = *(*int32)(unsafe.Add(a, uint32(l)))
	aV = eu - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = aV
	if aV != 0 {
		goto c
	}
	Fn28045(m, l)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(b)+2336)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2328)) = 5
	ev = *(*int32)(unsafe.Add(a, _consts[6]))
	n = m.T0[ev].(func(*base.Module, int32, int32, int32) int32)(m, 9081056, 10, 1)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	cI = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = cI
	ex = Fn9648(m, c, n, b+2328, 1, 0, b+576)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if ez&64 != 0 {
		goto d
	}
	eA = *(*int32)(unsafe.Add(a, uint32(n)))
	aW = eA - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aW
	if aW != 0 {
		goto d
	}
	Fn28045(m, n)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b)+2312)) = 4
	aX = 1
	*(*int32)(unsafe.Add(a, uint32(b)+2304)) = aX
	eB = *(*int32)(unsafe.Add(a, _consts[6]))
	o = m.T0[eB].(func(*base.Module, int32, int32, int32) int32)(m, 9024271, 9, aX)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	cJ = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = cJ
	eD = Fn9648(m, c, o, b+2304, 1, 0, b+568)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if eF&64 != 0 {
		goto e
	}
	eG = *(*int32)(unsafe.Add(a, uint32(o)))
	aY = eG - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = aY
	if aY != 0 {
		goto e
	}
	Fn28045(m, o)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(b)+2288)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = 2
	eH = *(*int32)(unsafe.Add(a, _consts[6]))
	p = m.T0[eH].(func(*base.Module, int32, int32, int32) int32)(m, 9053986, 9, 1)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	cK = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = cK
	eJ = Fn9648(m, c, p, b+2280, 1, 0, b+560)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if eL&64 != 0 {
		goto f
	}
	eM = *(*int32)(unsafe.Add(a, uint32(p)))
	aZ = eM - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aZ
	if aZ != 0 {
		goto f
	}
	Fn28045(m, p)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = 3
	eN = *(*int32)(unsafe.Add(a, _consts[6]))
	q = m.T0[eN].(func(*base.Module, int32, int32, int32) int32)(m, 9131099, 9, 1)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	cL = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cL
	eP = Fn9648(m, c, q, b+2256, 1, 0, b+552)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if eR&64 != 0 {
		goto g
	}
	eS = *(*int32)(unsafe.Add(a, uint32(q)))
	a0 = eS - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = a0
	if a0 != 0 {
		goto g
	}
	Fn28045(m, q)
	a = m.M
g:
	a1 = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2240)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = a1
	eT = *(*int32)(unsafe.Add(a, _consts[6]))
	r = m.T0[eT].(func(*base.Module, int32, int32, int32) int32)(m, 9026240, 10, 1)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	cM = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = cM
	eV = Fn9648(m, c, r, b+2232, 1, 0, b+544)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if eX&64 != 0 {
		goto h
	}
	eY = *(*int32)(unsafe.Add(a, uint32(r)))
	a2 = eY - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = a2
	if a2 != 0 {
		goto h
	}
	Fn28045(m, r)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(b)+2216)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2208)) = -2147483648
	eZ = *(*int32)(unsafe.Add(a, _consts[6]))
	s = m.T0[eZ].(func(*base.Module, int32, int32, int32) int32)(m, 9019738, 18, 1)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	cN = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cN
	e1 = Fn9648(m, c, s, b+2208, 1, 0, b+536)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if e3&64 != 0 {
		goto i
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(s)))
	a3 = e4 - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = a3
	if a3 != 0 {
		goto i
	}
	Fn28045(m, s)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = 1073741824
	e5 = *(*int32)(unsafe.Add(a, _consts[6]))
	t = m.T0[e5].(func(*base.Module, int32, int32, int32) int32)(m, 9079811, 14, 1)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	cO = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = cO
	e7 = Fn9648(m, c, t, b+2184, 1, 0, b+528)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if e9&64 != 0 {
		goto j
	}
	fa = *(*int32)(unsafe.Add(a, uint32(t)))
	a4 = fa - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = a4
	if a4 != 0 {
		goto j
	}
	Fn28045(m, t)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2160)) = 536870912
	fb = *(*int32)(unsafe.Add(a, _consts[6]))
	u = m.T0[fb].(func(*base.Module, int32, int32, int32) int32)(m, 9063587, 14, 1)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	cP = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = cP
	fd = Fn9648(m, c, u, b+2160, 1, 0, b+520)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if ff&64 != 0 {
		goto k
	}
	fg = *(*int32)(unsafe.Add(a, uint32(u)))
	a5 = fg - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = a5
	if a5 != 0 {
		goto k
	}
	Fn28045(m, u)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2136)) = 0
	fh = *(*int32)(unsafe.Add(a, _consts[6]))
	v = m.T0[fh].(func(*base.Module, int32, int32, int32) int32)(m, 9127747, 15, 1)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	cQ = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = cQ
	fj = Fn9648(m, c, v, b+2136, 1, 0, b+512)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if fl&64 != 0 {
		goto l
	}
	fm = *(*int32)(unsafe.Add(a, uint32(v)))
	a6 = fm - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = a6
	if a6 != 0 {
		goto l
	}
	Fn28045(m, v)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = 4
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = a7
	fn = *(*int32)(unsafe.Add(a, _consts[6]))
	w = m.T0[fn].(func(*base.Module, int32, int32, int32) int32)(m, 9116328, 14, a7)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	cR = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = cR
	fp = Fn9648(m, c, w, b+2112, 1, 0, b+504)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if fr&64 != 0 {
		goto m
	}
	fs = *(*int32)(unsafe.Add(a, uint32(w)))
	a8 = fs - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = a8
	if a8 != 0 {
		goto m
	}
	Fn28045(m, w)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = 2
	ft = *(*int32)(unsafe.Add(a, _consts[6]))
	x = m.T0[ft].(func(*base.Module, int32, int32, int32) int32)(m, 9108138, 18, 1)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	cS = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = cS
	fv = Fn9648(m, c, x, b+2088, 1, 0, b+496)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if fx&64 != 0 {
		goto n
	}
	fy = *(*int32)(unsafe.Add(a, uint32(x)))
	a9 = fy - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = a9
	if a9 != 0 {
		goto n
	}
	Fn28045(m, x)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = 3
	fz = *(*int32)(unsafe.Add(a, _consts[6]))
	y = m.T0[fz].(func(*base.Module, int32, int32, int32) int32)(m, 9020488, 19, 1)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	cT = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cT
	fB = Fn9648(m, c, y, b+2064, 1, 0, b+488)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if fD&64 != 0 {
		goto o
	}
	fE = *(*int32)(unsafe.Add(a, uint32(y)))
	ba = fE - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = ba
	if ba != 0 {
		goto o
	}
	Fn28045(m, y)
	a = m.M
o:
	bb = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2048)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+2040)) = bb
	fF = *(*int32)(unsafe.Add(a, _consts[6]))
	z = m.T0[fF].(func(*base.Module, int32, int32, int32) int32)(m, 9108118, 19, 1)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	cU = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cU
	fH = Fn9648(m, c, z, b+2040, 1, 0, b+480)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if fJ&64 != 0 {
		goto p
	}
	fK = *(*int32)(unsafe.Add(a, uint32(z)))
	bc = fK - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = bc
	if bc != 0 {
		goto p
	}
	Fn28045(m, z)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+2024)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2016)) = 5
	fL = *(*int32)(unsafe.Add(a, _consts[6]))
	A = m.T0[fL].(func(*base.Module, int32, int32, int32) int32)(m, 9020467, 20, 1)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	cV = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cV
	fN = Fn9648(m, c, A, b+2016, 1, 0, b+472)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if fP&64 != 0 {
		goto q
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(A)))
	bd = fQ - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = bd
	if bd != 0 {
		goto q
	}
	Fn28045(m, A)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+2000)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1992)) = 6
	fR = *(*int32)(unsafe.Add(a, _consts[6]))
	B = m.T0[fR].(func(*base.Module, int32, int32, int32) int32)(m, 9102836, 19, 1)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	cW = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = cW
	fT = Fn9648(m, c, B, b+1992, 1, 0, b+464)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if fV&64 != 0 {
		goto r
	}
	fW = *(*int32)(unsafe.Add(a, uint32(B)))
	be = fW - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = be
	if be != 0 {
		goto r
	}
	Fn28045(m, B)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+1976)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1968)) = 0
	fX = *(*int32)(unsafe.Add(a, _consts[6]))
	C = m.T0[fX].(func(*base.Module, int32, int32, int32) int32)(m, 9027097, 13, 1)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	cX = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cX
	fZ = Fn9648(m, c, C, b+1968, 1, 0, b+456)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if f1&64 != 0 {
		goto s
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(C)))
	bf = f2 - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = bf
	if bf != 0 {
		goto s
	}
	Fn28045(m, C)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+1952)) = 4
	bg = 1
	*(*int32)(unsafe.Add(a, uint32(b)+1944)) = bg
	f3 = *(*int32)(unsafe.Add(a, _consts[6]))
	D = m.T0[f3].(func(*base.Module, int32, int32, int32) int32)(m, 9008326, 10, bg)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	cY = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cY
	f5 = Fn9648(m, c, D, b+1944, 1, 0, b+448)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if f7&64 != 0 {
		goto t
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(D)))
	bh = f8 - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = bh
	if bh != 0 {
		goto t
	}
	Fn28045(m, D)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+1928)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = 2
	f9 = *(*int32)(unsafe.Add(a, _consts[6]))
	E = m.T0[f9].(func(*base.Module, int32, int32, int32) int32)(m, 9127702, 11, 1)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	cZ = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cZ
	gb = Fn9648(m, c, E, b+1920, 1, 0, b+440)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if gd&64 != 0 {
		goto u
	}
	ge = *(*int32)(unsafe.Add(a, uint32(E)))
	bi = ge - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = bi
	if bi != 0 {
		goto u
	}
	Fn28045(m, E)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = 3
	gf = *(*int32)(unsafe.Add(a, _consts[6]))
	F = m.T0[gf].(func(*base.Module, int32, int32, int32) int32)(m, 9077101, 9, 1)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	c0 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = c0
	gh = Fn9648(m, c, F, b+1896, 1, 0, b+432)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if gj&64 != 0 {
		goto v
	}
	gk = *(*int32)(unsafe.Add(a, uint32(F)))
	bj = gk - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = bj
	if bj != 0 {
		goto v
	}
	Fn28045(m, F)
	a = m.M
v:
	bk = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+1872)) = bk
	gl = *(*int32)(unsafe.Add(a, _consts[6]))
	G = m.T0[gl].(func(*base.Module, int32, int32, int32) int32)(m, 9091092, 10, 1)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	c1 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = c1
	gn = Fn9648(m, c, G, b+1872, 1, 0, b+424)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if gq&64 != 0 {
		goto w
	}
	gr = *(*int32)(unsafe.Add(a, uint32(G)))
	bl = gr - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = bl
	if bl != 0 {
		goto w
	}
	Fn28045(m, G)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+1856)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1848)) = 5
	gs = *(*int32)(unsafe.Add(a, _consts[6]))
	H = m.T0[gs].(func(*base.Module, int32, int32, int32) int32)(m, 9088614, 9, 1)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	c2 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = c2
	gu = Fn9648(m, c, H, b+1848, 1, 0, b+416)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if gw&64 != 0 {
		goto x
	}
	gx = *(*int32)(unsafe.Add(a, uint32(H)))
	bm = gx - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = bm
	if bm != 0 {
		goto x
	}
	Fn28045(m, H)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1824)) = 6
	gy = *(*int32)(unsafe.Add(a, _consts[6]))
	I = m.T0[gy].(func(*base.Module, int32, int32, int32) int32)(m, 9120548, 11, 1)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	c3 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c3
	gA = Fn9648(m, c, I, b+1824, 1, 0, b+408)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if gC&64 != 0 {
		goto y
	}
	gD = *(*int32)(unsafe.Add(a, uint32(I)))
	bn = gD - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = bn
	if bn != 0 {
		goto y
	}
	Fn28045(m, I)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+1808)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1800)) = 7
	gE = *(*int32)(unsafe.Add(a, _consts[6]))
	J = m.T0[gE].(func(*base.Module, int32, int32, int32) int32)(m, 9074127, 12, 1)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	c4 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = c4
	gG = Fn9648(m, c, J, b+1800, 1, 0, b+400)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if gI&64 != 0 {
		goto z
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(J)))
	bo = gJ - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = bo
	if bo != 0 {
		goto z
	}
	Fn28045(m, J)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+1784)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1776)) = 8
	gK = *(*int32)(unsafe.Add(a, _consts[6]))
	K = m.T0[gK].(func(*base.Module, int32, int32, int32) int32)(m, 9040927, 11, 1)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	c5 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = c5
	gM = Fn9648(m, c, K, b+1776, 1, 0, b+392)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if gO&64 != 0 {
		goto A
	}
	gP = *(*int32)(unsafe.Add(a, uint32(K)))
	bp = gP - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = bp
	if bp != 0 {
		goto A
	}
	Fn28045(m, K)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+1760)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1752)) = 9
	gQ = *(*int32)(unsafe.Add(a, _consts[6]))
	L = m.T0[gQ].(func(*base.Module, int32, int32, int32) int32)(m, 9067758, 10, 1)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	c6 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = c6
	gS = Fn9648(m, c, L, b+1752, 1, 0, b+384)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if gU&64 != 0 {
		goto B
	}
	gV = *(*int32)(unsafe.Add(a, uint32(L)))
	bq = gV - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = bq
	if bq != 0 {
		goto B
	}
	Fn28045(m, L)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+1736)) = 4
	br = 10
	*(*int32)(unsafe.Add(a, uint32(b)+1728)) = br
	gW = *(*int32)(unsafe.Add(a, _consts[6]))
	N = m.T0[gW].(func(*base.Module, int32, int32, int32) int32)(m, 9127952, br, 1)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	c7 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = c7
	gY = Fn9648(m, c, N, b+1728, 1, 0, b+376)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if g0&64 != 0 {
		goto C
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(N)))
	bs = g1 - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = bs
	if bs != 0 {
		goto C
	}
	Fn28045(m, N)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+1712)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1704)) = 32
	g2 = *(*int32)(unsafe.Add(a, _consts[6]))
	O = m.T0[g2].(func(*base.Module, int32, int32, int32) int32)(m, 9064804, 11, 1)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	c8 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = c8
	g4 = Fn9648(m, c, O, b+1704, 1, 0, b+368)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if g6&64 != 0 {
		goto D
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(O)))
	bt = g7 - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = bt
	if bt != 0 {
		goto D
	}
	Fn28045(m, O)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+1688)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1680)) = 64
	g8 = *(*int32)(unsafe.Add(a, _consts[6]))
	P = m.T0[g8].(func(*base.Module, int32, int32, int32) int32)(m, 9104464, 12, 1)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	c9 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = c9
	ha = Fn9648(m, c, P, b+1680, 1, 0, b+360)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if hc&64 != 0 {
		goto E
	}
	hd = *(*int32)(unsafe.Add(a, uint32(P)))
	bu = hd - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = bu
	if bu != 0 {
		goto E
	}
	Fn28045(m, P)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = 12
	he = *(*int32)(unsafe.Add(a, _consts[6]))
	Q = m.T0[he].(func(*base.Module, int32, int32, int32) int32)(m, 9058980, 14, 1)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	da = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = da
	hg = Fn9648(m, c, Q, b+1656, 1, 0, b+352)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if hi&64 != 0 {
		goto F
	}
	hj = *(*int32)(unsafe.Add(a, uint32(Q)))
	bv = hj - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bv
	if bv != 0 {
		goto F
	}
	Fn28045(m, Q)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = 128
	hk = *(*int32)(unsafe.Add(a, _consts[6]))
	R = m.T0[hk].(func(*base.Module, int32, int32, int32) int32)(m, 9109418, 15, 1)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	db = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = db
	hm = Fn9648(m, c, R, b+1632, 1, 0, b+344)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if ho&64 != 0 {
		goto G
	}
	hp = *(*int32)(unsafe.Add(a, uint32(R)))
	bw = hp - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = bw
	if bw != 0 {
		goto G
	}
	Fn28045(m, R)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = 512
	hq = *(*int32)(unsafe.Add(a, _consts[6]))
	S = m.T0[hq].(func(*base.Module, int32, int32, int32) int32)(m, 9102889, 15, 1)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	dc = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dc
	hs = Fn9648(m, c, S, b+1608, 1, 0, b+336)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if hu&64 != 0 {
		goto H
	}
	hv = *(*int32)(unsafe.Add(a, uint32(S)))
	bx = hv - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = bx
	if bx != 0 {
		goto H
	}
	Fn28045(m, S)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+1592)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1584)) = 256
	hw = *(*int32)(unsafe.Add(a, _consts[6]))
	T = m.T0[hw].(func(*base.Module, int32, int32, int32) int32)(m, 9105993, 16, 1)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	dd = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dd
	hy = Fn9648(m, c, T, b+1584, 1, 0, b+328)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if hA&64 != 0 {
		goto I
	}
	hB = *(*int32)(unsafe.Add(a, uint32(T)))
	by = hB - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = by
	if by != 0 {
		goto I
	}
	Fn28045(m, T)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+1568)) = 4
	bz = 11
	*(*int32)(unsafe.Add(a, uint32(b)+1560)) = bz
	hC = *(*int32)(unsafe.Add(a, _consts[6]))
	U = m.T0[hC].(func(*base.Module, int32, int32, int32) int32)(m, 9125039, bz, 1)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	de = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = de
	hE = Fn9648(m, c, U, b+1560, 1, 0, b+320)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if hG&64 != 0 {
		goto J
	}
	hH = *(*int32)(unsafe.Add(a, uint32(U)))
	bA = hH - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = bA
	if bA != 0 {
		goto J
	}
	Fn28045(m, U)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = 0
	hI = *(*int32)(unsafe.Add(a, _consts[6]))
	V = m.T0[hI].(func(*base.Module, int32, int32, int32) int32)(m, 9027661, 15, 1)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	df = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = df
	hK = Fn9648(m, c, V, b+1536, 1, 0, b+312)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if hM&64 != 0 {
		goto K
	}
	hN = *(*int32)(unsafe.Add(a, uint32(V)))
	bB = hN - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = bB
	if bB != 0 {
		goto K
	}
	Fn28045(m, V)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = 4
	bC = 1
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = bC
	hO = *(*int32)(unsafe.Add(a, _consts[6]))
	W = m.T0[hO].(func(*base.Module, int32, int32, int32) int32)(m, 9093980, 13, bC)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	dg = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dg
	hQ = Fn9648(m, c, W, b+1512, 1, 0, b+304)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if hS&64 != 0 {
		goto L
	}
	hT = *(*int32)(unsafe.Add(a, uint32(W)))
	bD = hT - 1
	*(*int32)(unsafe.Add(a, uint32(W))) = bD
	if bD != 0 {
		goto L
	}
	Fn28045(m, W)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+1496)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1488)) = 2
	hU = *(*int32)(unsafe.Add(a, _consts[6]))
	X = m.T0[hU].(func(*base.Module, int32, int32, int32) int32)(m, 9019966, 12, 1)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	dh = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dh
	hW = Fn9648(m, c, X, b+1488, 1, 0, b+296)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if hY&64 != 0 {
		goto M
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(X)))
	bE = hZ - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = bE
	if bE != 0 {
		goto M
	}
	Fn28045(m, X)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+1472)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = 3
	h0 = *(*int32)(unsafe.Add(a, _consts[6]))
	Y = m.T0[h0].(func(*base.Module, int32, int32, int32) int32)(m, 9117045, 12, 1)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	di = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = di
	h2 = Fn9648(m, c, Y, b+1464, 1, 0, b+288)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	if h4&64 != 0 {
		goto N
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	bF = h5 - 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bF
	if bF != 0 {
		goto N
	}
	Fn28045(m, Y)
	a = m.M
N:
	bG = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = bG
	h6 = *(*int32)(unsafe.Add(a, _consts[6]))
	Z = m.T0[h6].(func(*base.Module, int32, int32, int32) int32)(m, 9073200, 19, 1)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	dj = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dj
	h8 = Fn9648(m, c, Z, b+1440, 1, 0, b+280)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if ia&64 != 0 {
		goto O
	}
	ib = *(*int32)(unsafe.Add(a, uint32(Z)))
	bH = ib - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bH
	if bH != 0 {
		goto O
	}
	Fn28045(m, Z)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1416)) = 5
	ic = *(*int32)(unsafe.Add(a, _consts[6]))
	aa = m.T0[ic].(func(*base.Module, int32, int32, int32) int32)(m, 9073052, 19, 1)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	dk = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dk
	ie = Fn9648(m, c, aa, b+1416, 1, 0, b+272)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	if ih&64 != 0 {
		goto P
	}
	ii = *(*int32)(unsafe.Add(a, uint32(aa)))
	bI = ii - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bI
	if bI != 0 {
		goto P
	}
	Fn28045(m, aa)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = 6
	ij = *(*int32)(unsafe.Add(a, _consts[6]))
	ab = m.T0[ij].(func(*base.Module, int32, int32, int32) int32)(m, 9068560, 16, 1)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	dl = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dl
	il = Fn9648(m, c, ab, b+1392, 1, 0, b+264)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	in = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if in&64 != 0 {
		goto Q
	}
	io = *(*int32)(unsafe.Add(a, uint32(ab)))
	bJ = io - 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bJ
	if bJ != 0 {
		goto Q
	}
	Fn28045(m, ab)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1368)) = 7
	ip = *(*int32)(unsafe.Add(a, _consts[6]))
	ac = m.T0[ip].(func(*base.Module, int32, int32, int32) int32)(m, 9038505, 22, 1)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	dm = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dm
	ir = Fn9648(m, c, ac, b+1368, 1, 0, b+256)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	it = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+4)))
	if it&64 != 0 {
		goto R
	}
	iu = *(*int32)(unsafe.Add(a, uint32(ac)))
	bK = iu - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bK
	if bK != 0 {
		goto R
	}
	Fn28045(m, ac)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+1352)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = 8
	iv = *(*int32)(unsafe.Add(a, _consts[6]))
	ad = m.T0[iv].(func(*base.Module, int32, int32, int32) int32)(m, 9107742, 9, 1)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	dn = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dn
	ix = Fn9648(m, c, ad, b+1344, 1, 0, b+248)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	if iz&64 != 0 {
		goto S
	}
	iA = *(*int32)(unsafe.Add(a, uint32(ad)))
	bL = iA - 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bL
	if bL != 0 {
		goto S
	}
	Fn28045(m, ad)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+1328)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1320)) = 9
	iB = *(*int32)(unsafe.Add(a, _consts[6]))
	ae = m.T0[iB].(func(*base.Module, int32, int32, int32) int32)(m, 9112081, 16, 1)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	do = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = do
	iD = Fn9648(m, c, ae, b+1320, 1, 0, b+240)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	if iF&64 != 0 {
		goto T
	}
	iG = *(*int32)(unsafe.Add(a, uint32(ae)))
	bM = iG - 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bM
	if bM != 0 {
		goto T
	}
	Fn28045(m, ae)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+1304)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1296)) = 10
	iH = *(*int32)(unsafe.Add(a, _consts[6]))
	af = m.T0[iH].(func(*base.Module, int32, int32, int32) int32)(m, 9055908, 11, 1)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	dp = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dp
	iJ = Fn9648(m, c, af, b+1296, 1, 0, b+232)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(af)+4)))
	if iL&64 != 0 {
		goto U
	}
	iM = *(*int32)(unsafe.Add(a, uint32(af)))
	bN = iM - 1
	*(*int32)(unsafe.Add(a, uint32(af))) = bN
	if bN != 0 {
		goto U
	}
	Fn28045(m, af)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+1280)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1272)) = 11
	iN = *(*int32)(unsafe.Add(a, _consts[6]))
	ag = m.T0[iN].(func(*base.Module, int32, int32, int32) int32)(m, 9045291, 17, 1)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	dq = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dq
	iP = Fn9648(m, c, ag, b+1272, 1, 0, b+224)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+4)))
	if iR&64 != 0 {
		goto V
	}
	iS = *(*int32)(unsafe.Add(a, uint32(ag)))
	bO = iS - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bO
	if bO != 0 {
		goto V
	}
	Fn28045(m, ag)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+1256)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = 12
	iT = *(*int32)(unsafe.Add(a, _consts[6]))
	ah = m.T0[iT].(func(*base.Module, int32, int32, int32) int32)(m, 9024557, 15, 1)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	dr = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dr
	iV = Fn9648(m, c, ah, b+1248, 1, 0, b+216)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	if iX&64 != 0 {
		goto W
	}
	iY = *(*int32)(unsafe.Add(a, uint32(ah)))
	bP = iY - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bP
	if bP != 0 {
		goto W
	}
	Fn28045(m, ah)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1224)) = 13
	iZ = *(*int32)(unsafe.Add(a, _consts[6]))
	ai = m.T0[iZ].(func(*base.Module, int32, int32, int32) int32)(m, 9040691, 20, 1)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	ds = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ds
	i1 = Fn9648(m, c, ai, b+1224, 1, 0, b+208)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	if i3&64 != 0 {
		goto X
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	bQ = i4 - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bQ
	if bQ != 0 {
		goto X
	}
	Fn28045(m, ai)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+1208)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1200)) = 14
	i5 = *(*int32)(unsafe.Add(a, _consts[6]))
	aj = m.T0[i5].(func(*base.Module, int32, int32, int32) int32)(m, 9051202, 22, 1)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	dt = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dt
	i7 = Fn9648(m, c, aj, b+1200, 1, 0, b+200)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+4)))
	if i9&64 != 0 {
		goto Y
	}
	ja = *(*int32)(unsafe.Add(a, uint32(aj)))
	bR = ja - 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bR
	if bR != 0 {
		goto Y
	}
	Fn28045(m, aj)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+1184)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1176)) = 15
	jb = *(*int32)(unsafe.Add(a, _consts[6]))
	ak = m.T0[jb].(func(*base.Module, int32, int32, int32) int32)(m, 9051177, 24, 1)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	du = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = du
	jd = Fn9648(m, c, ak, b+1176, 1, 0, b+192)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+4)))
	if jf&64 != 0 {
		goto Z
	}
	jg = *(*int32)(unsafe.Add(a, uint32(ak)))
	bS = jg - 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bS
	if bS != 0 {
		goto Z
	}
	Fn28045(m, ak)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+1160)) = 4
	bT = 16
	*(*int32)(unsafe.Add(a, uint32(b)+1152)) = bT
	jh = *(*int32)(unsafe.Add(a, _consts[6]))
	al = m.T0[jh].(func(*base.Module, int32, int32, int32) int32)(m, 9112125, bT, 1)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	dv = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dv
	jj = Fn9648(m, c, al, b+1152, 1, 0, b+184)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	if jl&64 != 0 {
		goto aa
	}
	jm = *(*int32)(unsafe.Add(a, uint32(al)))
	bU = jm - 1
	*(*int32)(unsafe.Add(a, uint32(al))) = bU
	if bU != 0 {
		goto aa
	}
	Fn28045(m, al)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = 17
	jn = *(*int32)(unsafe.Add(a, _consts[6]))
	am = m.T0[jn].(func(*base.Module, int32, int32, int32) int32)(m, 9051652, 22, 1)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	dw = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dw
	jp = Fn9648(m, c, am, b+1128, 1, 0, b+176)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(am)+4)))
	if jr&64 != 0 {
		goto ab
	}
	js = *(*int32)(unsafe.Add(a, uint32(am)))
	bV = js - 1
	*(*int32)(unsafe.Add(a, uint32(am))) = bV
	if bV != 0 {
		goto ab
	}
	Fn28045(m, am)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = 18
	jt = *(*int32)(unsafe.Add(a, _consts[6]))
	an = m.T0[jt].(func(*base.Module, int32, int32, int32) int32)(m, 9075378, 19, 1)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	dx = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dx
	jv = Fn9648(m, c, an, b+1104, 1, 0, b+168)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(an)+4)))
	if jx&64 != 0 {
		goto ac
	}
	jy = *(*int32)(unsafe.Add(a, uint32(an)))
	bW = jy - 1
	*(*int32)(unsafe.Add(a, uint32(an))) = bW
	if bW != 0 {
		goto ac
	}
	Fn28045(m, an)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+1088)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = 20
	jz = *(*int32)(unsafe.Add(a, _consts[6]))
	ao = m.T0[jz].(func(*base.Module, int32, int32, int32) int32)(m, 9050943, 21, 1)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	dy = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dy
	jB = Fn9648(m, c, ao, b+1080, 1, 0, b+160)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+4)))
	if jD&64 != 0 {
		goto ad
	}
	jE = *(*int32)(unsafe.Add(a, uint32(ao)))
	bX = jE - 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bX
	if bX != 0 {
		goto ad
	}
	Fn28045(m, ao)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = 19
	jF = *(*int32)(unsafe.Add(a, _consts[6]))
	ap = m.T0[jF].(func(*base.Module, int32, int32, int32) int32)(m, 9116993, 23, 1)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	dz = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dz
	jH = Fn9648(m, c, ap, b+1056, 1, 0, b+152)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+4)))
	if jJ&64 != 0 {
		goto ae
	}
	jK = *(*int32)(unsafe.Add(a, uint32(ap)))
	bY = jK - 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bY
	if bY != 0 {
		goto ae
	}
	Fn28045(m, ap)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = 21
	jL = *(*int32)(unsafe.Add(a, _consts[6]))
	aq = m.T0[jL].(func(*base.Module, int32, int32, int32) int32)(m, 9079341, 22, 1)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	dA = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dA
	jN = Fn9648(m, c, aq, b+1032, 1, 0, b+144)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+4)))
	if jP&64 != 0 {
		goto af
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	bZ = jQ - 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bZ
	if bZ != 0 {
		goto af
	}
	Fn28045(m, aq)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+1016)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1008)) = 0
	jR = *(*int32)(unsafe.Add(a, _consts[6]))
	ar = m.T0[jR].(func(*base.Module, int32, int32, int32) int32)(m, 9025634, 14, 1)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	dB = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dB
	jT = Fn9648(m, c, ar, b+1008, 1, 0, b+136)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+4)))
	if jV&64 != 0 {
		goto ag
	}
	jW = *(*int32)(unsafe.Add(a, uint32(ar)))
	b0 = jW - 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = b0
	if b0 != 0 {
		goto ag
	}
	Fn28045(m, ar)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+992)) = 4
	b1 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+984)) = b1
	jX = *(*int32)(unsafe.Add(a, _consts[6]))
	as = m.T0[jX].(func(*base.Module, int32, int32, int32) int32)(m, 9098025, 15, b1)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	dC = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dC
	jZ = Fn9648(m, c, as, b+984, 1, 0, b+128)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	if j1&64 != 0 {
		goto ah
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(as)))
	b2 = j2 - 1
	*(*int32)(unsafe.Add(a, uint32(as))) = b2
	if b2 != 0 {
		goto ah
	}
	Fn28045(m, as)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+968)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = 2
	j3 = *(*int32)(unsafe.Add(a, _consts[6]))
	at = m.T0[j3].(func(*base.Module, int32, int32, int32) int32)(m, 9070634, 17, 1)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	dD = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dD
	j5 = Fn9648(m, c, at, b+960, 1, 0, b+120)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(at)+4)))
	if j7&64 != 0 {
		goto ai
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(at)))
	b3 = j8 - 1
	*(*int32)(unsafe.Add(a, uint32(at))) = b3
	if b3 != 0 {
		goto ai
	}
	Fn28045(m, at)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = 0
	j9 = *(*int32)(unsafe.Add(a, _consts[6]))
	au = m.T0[j9].(func(*base.Module, int32, int32, int32) int32)(m, 9084832, 12, 1)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	dE = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dE
	kb = Fn9648(m, c, au, b+936, 1, 0, b+112)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(au)+4)))
	if kd&64 != 0 {
		goto aj
	}
	ke = *(*int32)(unsafe.Add(a, uint32(au)))
	b4 = ke - 1
	*(*int32)(unsafe.Add(a, uint32(au))) = b4
	if b4 != 0 {
		goto aj
	}
	Fn28045(m, au)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+920)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+912)) = 2
	kf = *(*int32)(unsafe.Add(a, _consts[6]))
	av = m.T0[kf].(func(*base.Module, int32, int32, int32) int32)(m, 9059106, 10, 1)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	dF = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dF
	kh = Fn9648(m, c, av, b+912, 1, 0, b+104)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(av)+4)))
	if kj&64 != 0 {
		goto ak
	}
	kk = *(*int32)(unsafe.Add(a, uint32(av)))
	b5 = kk - 1
	*(*int32)(unsafe.Add(a, uint32(av))) = b5
	if b5 != 0 {
		goto ak
	}
	Fn28045(m, av)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = 4
	b6 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = b6
	kl = *(*int32)(unsafe.Add(a, _consts[6]))
	aw = m.T0[kl].(func(*base.Module, int32, int32, int32) int32)(m, 9060721, 10, b6)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	dG = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dG
	kn = Fn9648(m, c, aw, b+888, 1, 0, b+96)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+4)))
	if kp&64 != 0 {
		goto al
	}
	kq = *(*int32)(unsafe.Add(a, uint32(aw)))
	b7 = kq - 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = b7
	if b7 != 0 {
		goto al
	}
	Fn28045(m, aw)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = 0
	kr = *(*int32)(unsafe.Add(a, _consts[6]))
	ax = m.T0[kr].(func(*base.Module, int32, int32, int32) int32)(m, 9084819, 12, 1)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	dH = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dH
	kt = Fn9648(m, c, ax, b+864, 1, 0, b+88)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+4)))
	if kv&64 != 0 {
		goto am
	}
	kw = *(*int32)(unsafe.Add(a, uint32(ax)))
	b8 = kw - 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = b8
	if b8 != 0 {
		goto am
	}
	Fn28045(m, ax)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = 4
	b9 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = b9
	kx = *(*int32)(unsafe.Add(a, _consts[6]))
	ay = m.T0[kx].(func(*base.Module, int32, int32, int32) int32)(m, 9096054, 17, b9)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	dI = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dI
	kz = Fn9648(m, c, ay, b+840, 1, 0, b+80)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+4)))
	if kB&64 != 0 {
		goto an
	}
	kC = *(*int32)(unsafe.Add(a, uint32(ay)))
	ca = kC - 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ca
	if ca != 0 {
		goto an
	}
	Fn28045(m, ay)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = 2
	kD = *(*int32)(unsafe.Add(a, _consts[6]))
	az = m.T0[kD].(func(*base.Module, int32, int32, int32) int32)(m, 9096353, 14, 1)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	dJ = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dJ
	kF = Fn9648(m, c, az, b+816, 1, 0, b+72)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(az)+4)))
	if kH&64 != 0 {
		goto ao
	}
	kI = *(*int32)(unsafe.Add(a, uint32(az)))
	cb = kI - 1
	*(*int32)(unsafe.Add(a, uint32(az))) = cb
	if cb != 0 {
		goto ao
	}
	Fn28045(m, az)
	a = m.M
ao:
	i = Fn9441(m, 24)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(i))) = 644245094401
	kK = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+21)) = uint8(kK)
	kL = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = kL
	kM = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(kM)
	*(*int32)(unsafe.Add(a, uint32(b)+800)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+792)) = i
	kN = *(*int32)(unsafe.Add(a, _consts[6]))
	aA = m.T0[kN].(func(*base.Module, int32, int32, int32) int32)(m, 9109931, 8, 1)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	dK = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dK
	kP = Fn9648(m, c, aA, b+792, 1, 0, b - -64)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+4)))
	if kR&64 != 0 {
		goto ap
	}
	kS = *(*int32)(unsafe.Add(a, uint32(aA)))
	cc = kS - 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cc
	if cc != 0 {
		goto ap
	}
	Fn28045(m, aA)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = 0
	kT = *(*int32)(unsafe.Add(a, _consts[6]))
	aB = m.T0[kT].(func(*base.Module, int32, int32, int32) int32)(m, 9019685, 14, 1)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	dL = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dL
	kV = Fn9648(m, c, aB, b+768, 1, 0, b+56)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+4)))
	if kX&64 != 0 {
		goto aq
	}
	kY = *(*int32)(unsafe.Add(a, uint32(aB)))
	cd = kY - 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cd
	if cd != 0 {
		goto aq
	}
	Fn28045(m, aB)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = 4
	ce = 1
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = ce
	kZ = *(*int32)(unsafe.Add(a, _consts[6]))
	aC = m.T0[kZ].(func(*base.Module, int32, int32, int32) int32)(m, 9058358, 15, ce)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	dM = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dM
	k1 = Fn9648(m, c, aC, b+744, 1, 0, b+48)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+4)))
	if k3&64 != 0 {
		goto ar
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(aC)))
	cf = k4 - 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cf
	if cf != 0 {
		goto ar
	}
	Fn28045(m, aC)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = 2
	k5 = *(*int32)(unsafe.Add(a, _consts[6]))
	aD = m.T0[k5].(func(*base.Module, int32, int32, int32) int32)(m, 9020355, 15, 1)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	dN = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dN
	k7 = Fn9648(m, c, aD, b+720, 1, 0, b+40)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+4)))
	if k9&64 != 0 {
		goto as
	}
	la = *(*int32)(unsafe.Add(a, uint32(aD)))
	cg = la - 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cg
	if cg != 0 {
		goto as
	}
	Fn28045(m, aD)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = 3
	lb = *(*int32)(unsafe.Add(a, _consts[6]))
	aE = m.T0[lb].(func(*base.Module, int32, int32, int32) int32)(m, 9021415, 14, 1)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	dO = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dO
	ld = Fn9648(m, c, aE, b+696, 1, 0, b+32)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+4)))
	if lf&64 != 0 {
		goto at
	}
	lg = *(*int32)(unsafe.Add(a, uint32(aE)))
	ch = lg - 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ch
	if ch != 0 {
		goto at
	}
	Fn28045(m, aE)
	a = m.M
at:
	ci = 4
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ci
	lh = *(*int32)(unsafe.Add(a, _consts[6]))
	aF = m.T0[lh].(func(*base.Module, int32, int32, int32) int32)(m, 9053051, 13, 1)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	dP = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dP
	lj = Fn9648(m, c, aF, b+672, 1, 0, b+24)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+4)))
	if ll&64 != 0 {
		goto au
	}
	lm = *(*int32)(unsafe.Add(a, uint32(aF)))
	cj = lm - 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cj
	if cj != 0 {
		goto au
	}
	Fn28045(m, aF)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = 5
	ln = *(*int32)(unsafe.Add(a, _consts[6]))
	aG = m.T0[ln].(func(*base.Module, int32, int32, int32) int32)(m, 9084022, 13, 1)
	a = m.M
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	dQ = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dQ
	lp = Fn9648(m, c, aG, b+648, 1, 0, b+16)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+4)))
	if lr&64 != 0 {
		goto av
	}
	ls = *(*int32)(unsafe.Add(a, uint32(aG)))
	ck = ls - 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ck
	if ck != 0 {
		goto av
	}
	Fn28045(m, aG)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = 0
	lt = *(*int32)(unsafe.Add(a, _consts[6]))
	aH = m.T0[lt].(func(*base.Module, int32, int32, int32) int32)(m, 9010547, 14, 1)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	dR = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dR
	lv = Fn9648(m, c, aH, b+624, 1, 0, b+8)
	a = m.M
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+4)))
	if lx&64 != 0 {
		goto aw
	}
	ly = *(*int32)(unsafe.Add(a, uint32(aH)))
	cl = ly - 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = cl
	if cl != 0 {
		goto aw
	}
	Fn28045(m, aH)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = 4
	cm = 1
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = cm
	lz = *(*int32)(unsafe.Add(a, _consts[6]))
	aI = m.T0[lz].(func(*base.Module, int32, int32, int32) int32)(m, 9082750, 13, cm)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	dS = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b))) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dS
	lB = Fn9648(m, c, aI, b+600, 1, 0, b)
	a = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+4)))
	if lD&64 != 0 {
		goto ax
	}
	lE = *(*int32)(unsafe.Add(a, uint32(aI)))
	cn = lE - 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cn
	if cn != 0 {
		goto ax
	}
	Fn28045(m, aI)
	a = m.M
ax:
	co = c + 44
	lF = Fn11258(m, co, 8487986, 11)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(lF)))
	lG = *(*int32)(unsafe.Add(a, _consts[7]))
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+328))
	cq = 0
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	lJ = Fn9728(m, cp+32, lH, cq, base.B2i32(lI != 2), 3, cq)
	a = m.M
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	lL = Fn11258(m, co, 8489609, 7)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(lL)))
	lM = *(*int32)(unsafe.Add(a, _consts[7]))
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+328))
	cs = 0
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	lP = Fn9728(m, cr+32, lN, cs, base.B2i32(lO != 2), 3, cs)
	a = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = 3242
	*(*int32)(unsafe.Add(a, _consts[13])) = c
	ct = 25546296
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = ct
	base.MemoryCopy(m, ct, int32(23223184), int32(104))
	*(*int32)(unsafe.Add(a, _consts[14])) = 207
	*(*int32)(unsafe.Add(a, _consts[15])) = 3243
	*(*int32)(unsafe.Add(a, _consts[16])) = 3244
	*(*int32)(unsafe.Add(a, _consts[17])) = 8
	*(*int32)(unsafe.Add(a, _consts[18])) = 3245
	cu = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = cu
	m.G0 = b + 2704
	lR = m.G0
	d = lR - 384
	m.G0 = d
	lS = *(*int32)(unsafe.Add(a, _consts[20]))
	base.MemoryFill(m, d+52, cu, int32(332))
	lT = *(*int32)(unsafe.Add(a, _consts[6]))
	lU = m.T0[lT].(func(*base.Module, int32, int32, int32) int32)(m, 8468072, 12, 1)
	a = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+372)) = 22756528
	*(*int32)(unsafe.Add(a, uint32(d)+292)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = lU
	j = Fn9623(m, d+52, 0, 536870912)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = lS
	Fn9624(m, j, 1, d+16)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	g = Fn9441(m, 32)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(g))) = 644245094401
	cv = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+27)) = uint8(cv)
	cw = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(g)+23)) = cw
	dT = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = dT
	dU = 274877906944
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = dU
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dU
	lZ = Fn9635(m, j, g, d+32, 1, cv, d+8)
	a = m.M
	l2 = m.ExcPending
	if l2 != 0 {
		goto a
	}
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if l3&64 != 0 {
		goto ay
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(g)))
	cx = l4 - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cx
	if cx != 0 {
		goto ay
	}
	Fn28045(m, g)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, _consts[23])) = j
	*(*int32)(unsafe.Add(a, uint32(j)+256)) = 3263
	*(*int32)(unsafe.Add(a, uint32(j)+252)) = 3264
	cy = 25546400
	*(*int32)(unsafe.Add(a, uint32(j)+240)) = cy
	base.MemoryCopy(m, cy, int32(23223184), int32(104))
	*(*int32)(unsafe.Add(a, _consts[24])) = 207
	*(*int32)(unsafe.Add(a, _consts[25])) = 3265
	*(*int32)(unsafe.Add(a, _consts[26])) = 3266
	*(*int32)(unsafe.Add(a, _consts[27])) = 3267
	*(*int32)(unsafe.Add(a, _consts[28])) = 3268
	*(*int32)(unsafe.Add(a, _consts[29])) = 88
	*(*int32)(unsafe.Add(a, _consts[30])) = 3269
	cz = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = cz
	base.MemoryFill(m, d+52, cz, int32(332))
	l5 = *(*int32)(unsafe.Add(a, _consts[6]))
	l6 = m.T0[l5].(func(*base.Module, int32, int32, int32) int32)(m, 8424807, 6, 1)
	a = m.M
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(d)+372)) = cA
	*(*int32)(unsafe.Add(a, uint32(d)+292)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = l6
	aJ = Fn9623(m, d+52, cA, 536870944)
	a = m.M
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	h = Fn9441(m, 32)
	a = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(h))) = 644245094401
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+27)) = uint8(cB)
	*(*int32)(unsafe.Add(a, uint32(h)+23)) = cw
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = dT
	dV = 274877906944
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = dV
	*(*int64)(unsafe.Add(a, uint32(d))) = dV
	ma = Fn9635(m, aJ, h, d+32, 1, cB, d)
	a = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if mc&64 != 0 {
		goto az
	}
	md = *(*int32)(unsafe.Add(a, uint32(h)))
	cC = md - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cC
	if cC != 0 {
		goto az
	}
	Fn28045(m, h)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, _consts[32])) = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+252)) = 3270
	cD = 25546504
	*(*int32)(unsafe.Add(a, uint32(aJ)+240)) = cD
	base.MemoryCopy(m, cD, int32(23223184), int32(96))
	*(*int32)(unsafe.Add(a, _consts[33])) = 3271
	*(*int32)(unsafe.Add(a, _consts[34])) = 3272
	*(*int32)(unsafe.Add(a, _consts[35])) = 8
	*(*int32)(unsafe.Add(a, _consts[36])) = 3273
	*(*int32)(unsafe.Add(a, _consts[37])) = 3274
	*(*int32)(unsafe.Add(a, _consts[38])) = 3275
	*(*int32)(unsafe.Add(a, _consts[39])) = 3276
	*(*int32)(unsafe.Add(a, _consts[40])) = 3277
	*(*int32)(unsafe.Add(a, _consts[41])) = 3278
	*(*int32)(unsafe.Add(a, _consts[42])) = 3279
	*(*int32)(unsafe.Add(a, _consts[43])) = 3280
	*(*int32)(unsafe.Add(a, _consts[44])) = 3281
	*(*int32)(unsafe.Add(a, _consts[45])) = 207
	*(*int32)(unsafe.Add(a, _consts[46])) = 3282
	cE = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = cE
	m.G0 = d + 384
	m.G0 = e + 400
	return cE
a:
	return 0
}
func Fn21043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var ae, gJ, p, I, gK, gL, gM, gN, cQ, gO, gP, gQ, aw, gR, gS, gT int32
	var gU, gV, bv, gW, gX, gY, bw, gZ, g0, cR, g1, q, cS, g2, g3, g4 int32
	var g5, cT, g6, g7, g8, ax, g9, ha, hb, hc, hd, bx, he, hf, hg, by int32
	var hh, hi, cU, hj, j, cV, bz, hk, hl, bA, bB, hm, ay, cW, cX, az int32
	var hn, ho, aA, hp, hq, cY, aB, hr, hs, V, ht, cZ, hu, bC, aC, bD int32
	var c0, hv, hw, hx, hy, hz, aD, aE, aF, aG, af, aH, k, f, g, aI int32
	var bE, ag, ah, c1, bF, c2, hA, bG, bH, aJ, hB, hC, c3, c4, bI, c5 int32
	var c6, hD, hE, c7, bJ, bK, c8, c9, da, hF, hG, db, bL, dc, h, d int32
	var ai, e, L, W, dd, de, df, dg, dh, hH, N, O, hI, di, hJ, hK int32
	var hL, hM, dj, hN, hO, hP, aK, hQ, hR, hS, hT, hU, bM, hV, hW, hX int32
	var bN, hY, hZ, dk, h0, dl, dm, dn, do, dp, dq, dr, ds, dt, h1, D int32
	var E, h2, h3, h4, bO, h5, h6, P, h7, bP, du, h8, h9, bQ, bR, B int32
	var dv, dw, dx, bS, dy, bT, i, bU, aj, ia, dz, ib, bV, dA, ic, dB int32
	var id, ie, aL, aM, ig, ih, dC, ii, aN, dD, dE, dF, ak, ij, dG, ik int32
	var bW, il, bX, bY, aO, dH, dI, im, dJ, bZ, in, aP, dK, b0, al, b1 int32
	var b2, aQ, dL, aR, b3, b4, aS, dM, io, dN, b5, dO, dP, b6, ip, dQ int32
	var b7, dR, dS, dT, dU, dV, dW, dX, dY, iq, J, K, ir, F, is, dZ int32
	var d0, it, iu, iv, d1, d2, iw, ix, iy, iz, iA, iB, iC, iD, iE, d3 int32
	var d4, b8, b9, iF, iG, G, iH, d5, d6, iI, iJ, iK, d7, d8, iL, iM int32
	var ca, cb, iN, iO, d9, ea, cc, eb, ec, ed, ee, ef, eg, eh, ei, ej int32
	var ek, el, em, iP, v, w, iQ, iR, iS, iT, en, iU, aT, iV, iW, aU int32
	var iX, iY, eo, ep, eq, er, es, et, eu, ev, ew, ex, iZ, x, y, i0 int32
	var ey, ez, i1, i2, i3, eA, eB, eC, eD, eE, eF, i4, Q, R, i5, eG int32
	var i6, i7, i8, eH, eI, eJ, eK, eL, eM, i9, S, T, ja, eN, eO, eP int32
	var cd, ce, eQ, aV, eR, cf, eS, eT, jb, eU, aW, eV, jc, jd, eW, eX int32
	var je, cg, eY, eZ, ch, e0, e1, jf, jg, ci, aX, e2, e3, e4, jh, ji int32
	var aY, e5, e6, jj, jk, cj, e7, jl, jm, jn, e8, jo, jp, e9, jq, jr int32
	var js, fa, fb, jt, ju, jv, fc, fd, jw, jx, jy, jz, jA, jB, jC, jD int32
	var jE, jF, jG, jH, am, fe, ff, fg, fh, aZ, a0, fi, ck, fj, fk, cl int32
	var fl, jI, jJ, fm, cm, a1, an, fn, cn, fo, co, a2, jK, jL, fp, jM int32
	var jN, jO, fq, a3, ao, a4, cp, fr, jP, jQ, a5, cq, fs, jR, jS, jT int32
	var jU, ft, a6, cr, fu, fv, jV, jW, jX, jY, jZ, j0, cs, a7, fw, j1 int32
	var o, ct, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, a8, a9, ba, bb int32
	var cu, ap, bc, aq, X, ar, as, cv, bd, cw, kc, kd, ke, kf, kg, kh int32
	var ki, kj, kk, kl, fx, be, cx, fy, z, C, fz, b, c, l, km, cy int32
	var kn, ko, kp, kq, kr, ks, kt, ku, fA, fB, kv, kw, kx, ky, kz, fC int32
	var kA, fD, kB, cz, kC, kD, fE, fF, kE, kF, Y, kG, kH, kI, kJ, fG int32
	var fH, kK, fI, fJ, kL, fK, cA, bf, kM, kN, kO, kP, kQ, kR, kS, kT int32
	var fL, fM, kU, fN, fO, kV, bg, kW, kX, kY, kZ, fP, k0, k1, fQ, cB int32
	var cC, cD, cE, cF, k2, k3, k4, fR, bh, cG, fS, k5, k6, k7, fT, k8 int32
	var fU, k9, la, lb, lc, fV, ld, le, lf, bi, lg, lh, li, lj, lk, cH int32
	var ll, lm, ln, cI, lo, lp, fW, lq, A, lr, fX, ls, lt, fY, lu, bj int32
	var lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI, fZ, lJ int32
	var bk, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, f0, lX int32
	var lY, f1, lZ, bl, l7, f2, f3, f4, l8, l9, ma, cJ, H, mb, mc, md int32
	var u, me, mf, f5, f6, bm, mg, mh, mi, mj, mk, at, f7, ml, f8, bn int32
	var mm, mn, mo, mp, cK, f9, cL, ga, mq, gb, mr, ms, mt, mu, mv, au int32
	var mw, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, gc, mH, bo, mI, mJ int32
	var mK, mL, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY, mZ int32
	var m0, m1, m2, m3, m4, m5, m6, m7, gd, ge, m8, bp, m9, na, nb, nc int32
	var nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, gf, nn, bq, no, np, nq int32
	var nr, ns, nt, nu, nv, nw, nx, ny, nz, nA, gg, nB, U, nC, gh, br int32
	var cM, nD, nE, nF, nG, gi, nH, gj, cN, cO, gk, nI, nJ, nK, gl, nL int32
	var av, nM, bs, nN, nO, nP, nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ int32
	var n0, n1, cP, gm, n2, gn, n3, n4, gp, gq, n5, gr, n6, Z, r, s int32
	var t, n, n7, n8, n9, oa, ob, oc, od, oe, of, og, oh, oi, oj, ok int32
	var ol, om, aa, ab, ac, ad int32
	var gs, gt, gu, gv, bt, gw, gx, gy, gz, gA, gB, gC, gD, gE, bu, on int64
	var gF, gG, gH, gI, oo, op, oq, or, os int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gX, hf, hW, jC, jE, j6, j8, kg, ki, lm, lC, lE, lR, lT, mA, mC
	_, _, _, _, _, _, _, _, _, _, _, _ = mP, mR, mZ, m1, ng, ni, nv, nx, nW, nY, oh, oj
	ae = 0
	gJ = m.G0
	p = gJ - 576
	m.G0 = p
	I = 7
	gK = Fn19928(m)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	if gK != 0 {
		aa = l5
		ab = I
		ac = ae
		ad = p
		goto u
	}
	gM = *(*int32)(unsafe.Add(a, _consts[48]))
	if gM != 0 {
		goto aH
	}
	g0 = *(*int32)(unsafe.Add(a, _consts[49]))
	cR = m.T0[g0].(func(*base.Module, int32) int32)(m, 36)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	if cR == 0 {
		aa = l5
		ab = I
		ac = ae
		ad = p
		goto u
	}
	q = cR
Q:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = cS
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = bt
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = bt
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = bt
	*(*int64)(unsafe.Add(a, uint32(q))) = bt
	*(*int32)(unsafe.Add(a, uint32(p)+556)) = cS
	g2 = Fn19928(m)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	if g2 != 0 {
		r = l5
		s = I
		t = p
		n = q
		goto e
	}
	g4 = *(*int32)(unsafe.Add(a, _consts[48]))
	if g4 != 0 {
		goto aI
	}
	hi = *(*int32)(unsafe.Add(a, _consts[49]))
	cU = m.T0[hi].(func(*base.Module, int32) int32)(m, 164)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	if cU == 0 {
		r = l5
		s = I
		t = p
		n = q
		goto e
	}
	j = cU
R:
	cV = 0
	bz = j + 8
	base.MemoryFill(m, bz, cV, int32(156))
	*(*int32)(unsafe.Add(a, uint32(j)+116)) = -1
	*(*int32)(unsafe.Add(a, uint32(j))) = l1
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l2
	hk = Fn19928(m)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	if hk == 0 {
		goto aJ
	}
aK:
	if l3 == 0 {
		ay = cV
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = 0
T:
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
U:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = cZ
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cZ
	Fn21049(m, j)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	r = l5
	s = 7
	t = p
	n = q
e:
	n7 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	Fn21047(m, n7)
	a = m.M
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	Fn21048(m, n9)
	a = m.M
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	ob = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn21049(m, ob)
	a = m.M
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	od = *(*int32)(unsafe.Add(a, _consts[48]))
	if od != 0 {
		goto aL
	}
aM:
	ol = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[ol].(func(*base.Module, int32))(m, n)
	a = m.M
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	aa = r
	ab = s
	ac = 0
	ad = t
u:
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac
	m.G0 = ad + 576
	return ab
a:
	return 0
aH:
	gN = *(*int32)(unsafe.Add(a, _consts[51]))
	cQ = m.T0[gN].(func(*base.Module, int32) int32)(m, 36)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	gP = *(*int32)(unsafe.Add(a, _consts[52]))
	if uint32(gP) <= 35 {
		goto aN
	}
aO:
	gs = *(*int64)(unsafe.Add(a, _consts[53]))
	if gs <= 0 {
		goto x
	}
	gt = base.I64_extend_i32_s(cQ)
	gu = int64(*(*uint32)(unsafe.Add(a, _consts[54])))
	if gs-gt <= gu {
		goto aP
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = 0
x:
	gQ = *(*int32)(unsafe.Add(a, _consts[49]))
	aw = m.T0[gQ].(func(*base.Module, int32) int32)(m, cQ)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	if aw == 0 {
		aa = l5
		ab = I
		ac = ae
		ad = p
		goto u
	}
	gS = *(*int32)(unsafe.Add(a, _consts[56]))
	gT = m.T0[gS].(func(*base.Module, int32) int32)(m, aw)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	gV = *(*int32)(unsafe.Add(a, _consts[54]))
	bv = gT + gV
	*(*int32)(unsafe.Add(a, _consts[54])) = bv
	gW = *(*int32)(unsafe.Add(a, _consts[57]))
	if uint32(gW) < uint32(bv) {
		goto aQ
	}
aR:
	gX = 25704452
	gY = *(*int32)(unsafe.Add(a, _consts[58]))
	bw = gY + 1
	*(*int32)(unsafe.Add(a, _consts[58])) = bw
	gZ = *(*int32)(unsafe.Add(a, _consts[59]))
	if uint32(bw) <= uint32(gZ) {
		q = aw
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = bw
	q = aw
	goto Q
aN:
	*(*int32)(unsafe.Add(a, _consts[52])) = 36
	goto aO
aP:
	*(*int32)(unsafe.Add(a, _consts[55])) = 1
	gv = *(*int64)(unsafe.Add(a, _consts[60]))
	if gv == 0 {
		goto x
	}
	if gu < gv-gt {
		goto x
	}
	aa = l5
	ab = I
	ac = ae
	ad = p
	goto u
aQ:
	*(*int32)(unsafe.Add(a, _consts[57])) = bv
	goto aR
aI:
	g5 = *(*int32)(unsafe.Add(a, _consts[51]))
	cT = m.T0[g5].(func(*base.Module, int32) int32)(m, 164)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	g7 = *(*int32)(unsafe.Add(a, _consts[52]))
	if uint32(g7) <= 163 {
		goto aS
	}
aT:
	gw = *(*int64)(unsafe.Add(a, _consts[53]))
	if gw <= 0 {
		goto y
	}
	gx = base.I64_extend_i32_s(cT)
	gy = int64(*(*uint32)(unsafe.Add(a, _consts[54])))
	if gw-gx <= gy {
		goto aU
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = 0
y:
	g8 = *(*int32)(unsafe.Add(a, _consts[49]))
	ax = m.T0[g8].(func(*base.Module, int32) int32)(m, cT)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	if ax == 0 {
		r = l5
		s = I
		t = p
		n = q
		goto e
	}
	ha = *(*int32)(unsafe.Add(a, _consts[56]))
	hb = m.T0[ha].(func(*base.Module, int32) int32)(m, ax)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	hd = *(*int32)(unsafe.Add(a, _consts[54]))
	bx = hb + hd
	*(*int32)(unsafe.Add(a, _consts[54])) = bx
	he = *(*int32)(unsafe.Add(a, _consts[57]))
	if uint32(he) < uint32(bx) {
		goto aV
	}
aW:
	hf = 25704452
	hg = *(*int32)(unsafe.Add(a, _consts[58]))
	by = hg + 1
	*(*int32)(unsafe.Add(a, _consts[58])) = by
	hh = *(*int32)(unsafe.Add(a, _consts[59]))
	if uint32(by) <= uint32(hh) {
		j = ax
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = by
	j = ax
	goto R
aS:
	*(*int32)(unsafe.Add(a, _consts[52])) = 164
	goto aT
aU:
	*(*int32)(unsafe.Add(a, _consts[55])) = 1
	gz = *(*int64)(unsafe.Add(a, _consts[60]))
	if gz == 0 {
		goto y
	}
	if gy < gz-gx {
		goto y
	}
	r = l5
	s = I
	t = p
	n = q
	goto e
aV:
	*(*int32)(unsafe.Add(a, _consts[57])) = bx
	goto aW
aX:
	if aB != 0 {
		goto aY
	}
aZ:
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(aB+V))) = uint8(bC)
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = bC
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = V
	aC = bC
a0:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aC+V))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[61]))))
	if bD == c0 {
		goto a1
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+uint32(_consts[62]))))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+uint32(_consts[62]))))
	if hy != hz {
		goto a2
	}
a3:
	aC = aC + 1
	goto a0
a4:
	if az != 0 {
		goto a5
	}
a6:
	hq = 0
	*(*uint8)(unsafe.Add(a, uint32(az+aA))) = uint8(hq)
	*(*int32)(unsafe.Add(a, uint32(bz))) = aA
	cY = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	aB = Fn28022(m, cY)
	a = m.M
	hr = Fn19928(m)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	if hr != 0 {
		goto U
	}
	V = Fn19930(m, base.I64_extend_i32_s(aB)+1)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	if V != 0 {
		goto aX
	}
	goto U
S:
	if ay != 0 {
		goto a7
	}
	cW = 0
a8:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = cW
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ay
	cX = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	az = Fn28022(m, cX)
	a = m.M
	hn = Fn19928(m)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	if hn != 0 {
		goto T
	}
	aA = Fn19930(m, base.I64_extend_i32_s(az)+1)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	if aA != 0 {
		goto a4
	}
	goto T
a9:
	if bA != 0 {
		goto ba
	}
bb:
	ay = bB
	goto S
aJ:
	bA = l3 * 5
	bB = Fn19930(m, base.I64_extend_i32_u(bA))
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	if bB != 0 {
		goto a9
	}
	goto aK
ba:
	base.MemoryFill(m, bB, int32(0), bA)
	goto bb
a7:
	cW = ay + l3<<2
	goto a8
a5:
	base.MemoryCopy(m, aA, cX, az)
	goto a6
aY:
	base.MemoryCopy(m, V, cY, aB)
	goto aZ
a2:
	if 4 <= l3 {
		goto bc
	}
	be = l0
	cx = l1
	fy = l2
	z = l5
	C = l6
	fz = 1
	b = p
	c = j
	l = q
bd:
	km = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if km == 0 {
		goto V
	}
	cy = 1
	kn = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if kn != cy {
		goto be
	}
	kr = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if kr != 0 {
		goto V
	}
	ks = Fn19948(m, 9208563, 0)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ks
	Fn21049(m, c)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	r = z
	s = cy
	t = b
	n = l
	goto e
a1:
	if bD != 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	hv = Fn19948(m, 8574569, p)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = hv
	Fn21049(m, j)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	r = l5
	s = 1
	t = p
	n = q
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 0
	r = z
	s = Z
	t = b
	n = l
	goto e
v:
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = fU
	k9 = Fn19928(m)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	if k9 != 0 {
		goto z
	}
	lb = *(*int32)(unsafe.Add(a, _consts[48]))
	if lb != 0 {
		goto bf
	}
	lp = *(*int32)(unsafe.Add(a, _consts[49]))
	fW = m.T0[lp].(func(*base.Module, int32) int32)(m, 112)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	if fW != 0 {
		A = fW
		goto A
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = 7
	bl = fU
B:
	Fn21047(m, bl)
	a = m.M
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+572))
	if f3 != 0 {
		Z = f3
		goto o
	}
	f4 = f2
bg:
	l8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l9 = Fn19928(m)
	a = m.M
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	if l9 == 0 {
		goto bh
	}
	gh = 7
bi:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = 0
	Z = gh
	goto o
W:
	fT = Fn21089(m, c)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	if fT != 0 {
		Z = fT
		goto o
	}
	goto v
X:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	Fn21049(m, c)
	a = m.M
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	r = z
	s = 7
	t = b
	n = l
	goto e
bj:
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = fy
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = C
	if be != 0 {
		goto W
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if k3 <= 0 {
		goto v
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	fR = *(*int32)(unsafe.Add(a, uint32(k4)))
	if fR == 0 {
		goto v
	}
	bh = 0
bk:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(fR+bh))))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[63]))))
	if cG == fS {
		goto bl
	}
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[62]))))
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(fS)+uint32(_consts[62]))))
	if k5 != k6 {
		goto v
	}
bm:
	bh = bh + 1
	goto bk
C:
	Fn21049(m, cE)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	r = cB
	s = cC
	t = cD
	n = cF
	goto e
bc:
	aD = l0
	aE = l1
	aF = l2
	aG = l3
	af = l4
	aH = l5
	k = l6
	f = p
	g = j
	aI = q
	bE = 3
	ag = j + 68
	ah = ae
bn:
	c1 = *(*int32)(unsafe.Add(a, uint32(af+bE<<2)))
	*(*int32)(unsafe.Add(a, uint32(f)+552)) = 0
	bF = 1
	c2 = Fn21117(m, f+556, c1, f+572, f+548)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	if c2 == 0 {
		bJ = bF
		bK = bF
		goto Y
	}
	bG = c2
bo:
	bH = bG + 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if aJ == 32 {
		bG = bH
		goto bo
	}
	hB = base.B2i32(aJ != 61)
	if aJ != 61 {
		goto bp
	}
	hC = *(*int32)(unsafe.Add(a, uint32(f)+548))
	if hC != 0 {
		bJ = bF
		bK = 0
		goto Y
	}
	c3 = bH
bq:
	c4 = c3 - 1
br:
	bI = c4 + 1
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if c5 == 32 {
		c4 = bI
		goto br
	}
	if c5 == 0 {
		goto bs
	}
	c6 = Fn21117(m, f+556, bI, f+552, f+560)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	if c6 != 0 {
		goto bt
	}
	c7 = 1
bu:
	bJ = c7
	bK = hB
Y:
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+556))
	if c8 == 0 {
		goto bv
	}
	o = c8
b:
	ct = *(*int32)(unsafe.Add(a, uint32(f)+572))
	if ct == 0 {
		a8 = aD
		a9 = aE
		ba = aF
		bb = aG
		cu = af
		ap = aH
		bc = k
		aq = o
		X = f
		ar = g
		as = aI
		cv = ag
		bd = ah
		goto Z
	}
	j2 = *(*int32)(unsafe.Add(a, _consts[48]))
	if j2 != 0 {
		goto bw
	}
bx:
	ka = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[ka].(func(*base.Module, int32))(m, ct)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	a8 = aD
	a9 = aE
	ba = aF
	bb = aG
	cu = af
	ap = aH
	bc = k
	aq = o
	X = f
	ar = g
	as = aI
	cv = ag
	bd = ah
Z:
	cw = *(*int32)(unsafe.Add(a, uint32(X)+552))
	if cw != 0 {
		goto by
	}
bz:
	if aq == 0 {
		goto bA
	}
bB:
	if aq != 0 {
		cB = ap
		cC = aq
		cD = X
		cE = ar
		cF = as
		goto C
	}
	be = a8
	cx = a9
	fy = ba
	z = ap
	C = bc
	fz = base.B2i32(bd == 0)
	b = X
	c = ar
	l = as
	goto bd
aa:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+572))
	if ao == 0 {
		goto ab
	}
	a4 = 0
bC:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(a4+ao))))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[61]))))
	if cp == fr {
		goto bD
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+uint32(_consts[62]))))
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(fr)+uint32(_consts[62]))))
	if jP == jQ {
		goto ac
	}
	a5 = 0
bE:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(a5+ao))))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[64]))))
	if cq == fs {
		goto bF
	}
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+uint32(_consts[62]))))
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(fs)+uint32(_consts[62]))))
	if jR != jS {
		goto ab
	}
bG:
	a5 = a5 + 1
	goto bE
c:
	fq = 1
	*(*int32)(unsafe.Add(a, uint32(f)+556)) = fq
	o = fq
	goto b
ad:
	dc = *(*int32)(unsafe.Add(a, uint32(f)+572))
	*(*int32)(unsafe.Add(a, uint32(f)+560)) = 0
	if bL != 0 {
		goto bH
	}
	h = 9357320
bI:
	if dc != 0 {
		goto bJ
	}
	d = 9357320
bK:
	ai = Fn28022(m, d)
	a = m.M
	if ai <= 0 {
		goto j
	}
	e = ai - 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	W = L & 223
	if W != 80 {
		goto bL
	}
	if e == 0 {
		goto j
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dd&223 != 82 {
		N = dd
		O = 114
		goto p
	}
	if e == 1 {
		goto j
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if de&223 != 69 {
		N = de
		O = 101
		goto p
	}
	if e == 2 {
		goto j
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if df&223 != 70 {
		N = df
		O = 102
		goto p
	}
	if e == 3 {
		goto j
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if dg&223 != 73 {
		N = dg
		O = 105
		goto p
	}
	if e == 4 {
		goto j
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if dh&223 != 88 {
		N = dh
		O = 120
		goto p
	}
	if e == 5 {
		goto j
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	N = hH
	O = 0
p:
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(N&255)+uint32(_consts[62]))))
	if O == hI {
		goto j
	}
	if W == 84 {
		goto bM
	}
	D = L
	E = 116
k:
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(D&255)+uint32(_consts[62]))))
	if E == h2 {
		goto h
	}
	h3 = base.B2i32(W == 67)
	if W == 67 {
		goto bN
	}
	J = L
	K = 99
m:
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(J&255)+uint32(_consts[62]))))
	if K == ir {
		goto l
	}
	F = 0
bO:
	if F == 18 {
		goto bP
	}
	is = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[65]))))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(is)+uint32(_consts[62]))))
	d0 = d + F
	it = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(it)+uint32(_consts[62]))))
	if dZ != iu {
		b8 = d0
		b9 = dZ
		goto D
	}
	if e == F {
		goto ae
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[66]))))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(iv)+uint32(_consts[62]))))
	d2 = d + F + 1
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(iw)+uint32(_consts[62]))))
	if d1 != ix {
		b8 = d2
		b9 = d1
		goto D
	}
	if e != F+1 {
		F = F + 2
		goto bO
	}
ae:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if fb&254 == 48 {
		goto bQ
	}
bR:
	ju = Fn19948(m, 8776459, 0)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ju
	goto c
bv:
	if bJ != 0 {
		goto bS
	}
	db = *(*int32)(unsafe.Add(a, uint32(f)+552))
	if bK != 0 {
		a3 = db
		goto aa
	}
	bL = db
	goto ad
bs:
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+556))
	if c9 != 0 {
		o = c9
		goto b
	}
	da = 0
	if aJ == 61 {
		bL = da
		goto ad
	}
	a3 = da
	goto aa
bp:
	c3 = bH - 1
	goto bq
bt:
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	c7 = base.B2i32(hE != 0)
	goto bu
bS:
	*(*int32)(unsafe.Add(a, uint32(f)+448)) = c1
	hF = Fn19948(m, 9280042, f+448)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = hF
	goto c
bH:
	h = bL
	goto bI
af:
	ff = h
	fg = 0
bT:
	fh = ff - 1
bU:
	aZ = fh + 1
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if a0 == 32 {
		fh = aZ
		goto bU
	}
	if (fg^-1|base.B2i32(a0 != 44))&1 == 0 {
		goto bV
	}
	if a0 != 0 {
		cl = a0
		fl = aZ
		goto ag
	}
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(f)+556)) = fk
	o = fk
	goto b
E:
	base.MemoryFill(m, am, int32(0), int32(124))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = am
	fe = am
	goto af
ah:
	jw = Fn19948(m, fd, 0)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = jw
	jy = *(*int32)(unsafe.Add(a, _consts[48]))
	if jy != 0 {
		goto bW
	}
bX:
	jG = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[jG].(func(*base.Module, int32))(m, P)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	goto c
D:
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(iF)+uint32(_consts[62]))))
	if b9 == iG {
		goto ae
	}
	G = 0
bY:
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[67]))))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(iH)+uint32(_consts[62]))))
	d6 = d + G
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(d6))))
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(iI)+uint32(_consts[62]))))
	if d5 != iJ {
		goto bZ
	}
	if e == G {
		goto F
	}
	if G == 20 {
		goto b0
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[68]))))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(iK)+uint32(_consts[62]))))
	d8 = d + G + 1
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(iL)+uint32(_consts[62]))))
	if d7 == iM {
		goto b1
	}
	ca = d7
	cb = d8
ai:
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(iN)+uint32(_consts[62]))))
	if ca == iO {
		goto F
	}
	if h3 == 0 {
		goto b2
	}
	if e == 0 {
		goto d
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if d9&223 != 79 {
		x = d9
		y = 111
		goto g
	}
	if e == 1 {
		goto d
	}
	ea = 110
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	eb = cc & 223
	if eb != 78 {
		goto b3
	}
	if e == 2 {
		goto d
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if ec&223 != 84 {
		goto b4
	}
	if e == 3 {
		goto d
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ed&223 != 69 {
		goto b5
	}
	if e == 4 {
		goto d
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if ee&223 != 78 {
		v = ea
		w = ee
		goto f
	}
	if e == 5 {
		goto d
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	if ef&223 != 84 {
		v = 116
		w = ef
		goto f
	}
	if e == 6 {
		goto d
	}
	eg = 95
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	if eh != eg {
		v = eg
		w = eh
		goto f
	}
	if e == 7 {
		goto d
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if ei&223 != 82 {
		goto b6
	}
	if e == 8 {
		goto d
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if ej&223 != 79 {
		goto b7
	}
	if e == 9 {
		goto d
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if ek&223 != 87 {
		goto b8
	}
	if e == 10 {
		goto d
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	if el&223 != 73 {
		goto b9
	}
	if e == 11 {
		goto d
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if em&223 != 68 {
		goto ca
	}
	if e == 12 {
		goto d
	}
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(d+13))))
	v = 0
	w = iP
f:
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(w&255)+uint32(_consts[62]))))
	if v == iQ {
		goto d
	}
	if eb == 76 {
		goto cb
	}
	x = cc
	y = 108
g:
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(x&255)+uint32(_consts[62]))))
	if y == i0 {
		goto i
	}
	ey = 108
	if W == 76 {
		goto cc
	}
	Q = ey
	R = L
q:
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(R&255)+uint32(_consts[62]))))
	if Q == i5 {
		goto n
	}
	if W == 68 {
		goto cd
	}
	S = L
	T = 100
r:
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(S&255)+uint32(_consts[62]))))
	if T != ja {
		goto ce
	}
s:
	eN = 0
	eO = Fn28022(m, h)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, _consts[69]))
	if eP == eN {
		goto cf
	}
	cd = eN
	ce = -1
	eQ = eP
cg:
	if eO <= 0 {
		goto aj
	}
	aV = h
	eR = eO + 1
	cf = eQ
ch:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if eS != 0 {
		goto ci
	}
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(jc)+uint32(_consts[62]))))
	eW = 0
	eX = jd
cj:
	if eW != eX {
		cg = ce
		goto ck
	}
aj:
	if 0 <= ce {
		e0 = 1
		goto cl
	}
	je = *(*int32)(unsafe.Add(a, uint32(cd<<3)+uint32(_consts[70])))
	cg = je
ck:
	eY = cd + 1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY<<3)+uint32(_consts[69])))
	if eZ != 0 {
		cd = eY
		ce = cg
		eQ = eZ
		goto cg
	}
	ch = cg
cm:
	*(*int32)(unsafe.Add(a, uint32(ag))) = ch
	e0 = int32(uint32(ch) >> 31)
cl:
	if e0 == 0 {
		goto cn
	}
	jf = Fn19948(m, 8776393, 0)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = jf
	goto c
l:
	iy = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if iy != 0 {
		goto co
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if iB != 0 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = 1
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+556)) = d4
	o = d4
	goto b
bN:
	if e == 0 {
		goto l
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dS&223 != 79 {
		goto cq
	}
	if e == 1 {
		goto l
	}
	dT = 110
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if dU&223 != 78 {
		J = dU
		K = dT
		goto m
	}
	if e == 2 {
		goto l
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if dV&223 != 84 {
		goto cr
	}
	if e == 3 {
		goto l
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if dW&223 != 69 {
		goto cs
	}
	if e == 4 {
		goto l
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if dX&223 != 78 {
		J = dX
		K = dT
		goto m
	}
	if e == 5 {
		goto l
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	if dY&223 != 84 {
		J = dY
		K = 116
		goto m
	}
	if e == 6 {
		goto l
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	J = iq
	K = 0
	goto m
h:
	h4 = Fn28022(m, h)
	a = m.M
	bO = h4 + 1
	h5 = Fn19928(m)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	if h5 == 0 {
		goto ct
	}
cu:
	if bO != 0 {
		goto cv
	}
	bP = 0
cw:
	*(*int32)(unsafe.Add(a, uint32(f)+556)) = bP
	o = bP
	goto b
bM:
	if e == 0 {
		goto h
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dm&223 != 79 {
		goto cx
	}
	if e == 1 {
		goto h
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if dn&223 != 75 {
		goto cy
	}
	if e == 2 {
		goto h
	}
	do = 101
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if dp&223 != 69 {
		D = dp
		E = do
		goto k
	}
	if e == 3 {
		goto h
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if dq&223 != 78 {
		goto cz
	}
	if e == 4 {
		goto h
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if dr&223 != 73 {
		goto cA
	}
	if e == 5 {
		goto h
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	if ds&223 != 90 {
		goto cB
	}
	if e == 6 {
		goto h
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if dt&223 != 69 {
		D = dt
		E = do
		goto k
	}
	if e == 7 {
		goto h
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	D = h1
	E = 0
	goto k
j:
	di = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if di != 0 {
		fe = di
		goto af
	}
	hJ = Fn19928(m)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	if hJ != 0 {
		goto G
	}
	hL = *(*int32)(unsafe.Add(a, _consts[48]))
	if hL != 0 {
		goto cC
	}
	hZ = *(*int32)(unsafe.Add(a, _consts[49]))
	dk = m.T0[hZ].(func(*base.Module, int32) int32)(m, 124)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	if dk != 0 {
		am = dk
		goto E
	}
G:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	dl = 7
	*(*int32)(unsafe.Add(a, uint32(f)+556)) = dl
	o = dl
	goto b
bJ:
	d = dc
	goto bK
bL:
	N = L
	O = 112
	goto p
cC:
	hM = *(*int32)(unsafe.Add(a, _consts[51]))
	dj = m.T0[hM].(func(*base.Module, int32) int32)(m, 124)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	hO = *(*int32)(unsafe.Add(a, _consts[52]))
	if uint32(hO) <= 123 {
		goto cD
	}
cE:
	gA = *(*int64)(unsafe.Add(a, _consts[53]))
	if gA <= 0 {
		goto H
	}
	gB = base.I64_extend_i32_s(dj)
	gC = int64(*(*uint32)(unsafe.Add(a, _consts[54])))
	if gA-gB <= gC {
		goto cF
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = 0
H:
	hP = *(*int32)(unsafe.Add(a, _consts[49]))
	aK = m.T0[hP].(func(*base.Module, int32) int32)(m, dj)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	if aK == 0 {
		goto G
	}
	hR = *(*int32)(unsafe.Add(a, _consts[56]))
	hS = m.T0[hR].(func(*base.Module, int32) int32)(m, aK)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	hU = *(*int32)(unsafe.Add(a, _consts[54]))
	bM = hS + hU
	*(*int32)(unsafe.Add(a, _consts[54])) = bM
	hV = *(*int32)(unsafe.Add(a, _consts[57]))
	if uint32(hV) < uint32(bM) {
		goto cG
	}
cH:
	hW = 25704452
	hX = *(*int32)(unsafe.Add(a, _consts[58]))
	bN = hX + 1
	*(*int32)(unsafe.Add(a, _consts[58])) = bN
	hY = *(*int32)(unsafe.Add(a, _consts[59]))
	if uint32(bN) <= uint32(hY) {
		am = aK
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = bN
	am = aK
	goto E
cD:
	*(*int32)(unsafe.Add(a, _consts[52])) = 124
	goto cE
cF:
	*(*int32)(unsafe.Add(a, _consts[55])) = 1
	gD = *(*int64)(unsafe.Add(a, _consts[60]))
	if gD == 0 {
		goto H
	}
	if gC < gD-gB {
		goto H
	}
	goto G
cG:
	*(*int32)(unsafe.Add(a, _consts[57])) = bM
	goto cH
cx:
	D = dm
	E = 111
	goto k
cy:
	D = dn
	E = 107
	goto k
cz:
	D = dq
	E = 110
	goto k
cA:
	D = dr
	E = 105
	goto k
cB:
	D = ds
	E = 122
	goto k
cI:
	du = base.I32_wrap_i64(gE)
	if du != 0 {
		goto cJ
	}
cK:
	h8 = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if h8 != 0 {
		goto cL
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bQ = h9
	bR = h
	B = P + bO<<2
	bu = 0
cM:
	dv = bQ & 255
	if dv != 32 {
		goto cN
	}
	dx = bR
cO:
	bS = dx + 1
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if dy == 32 {
		dx = bS
		goto cO
	}
	bT = dy
	i = bS
cP:
	if bT&255 != 39 {
		goto cQ
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch bV - 39 {
	case 0:
		goto cR
	case 1, 2, 3, 5, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 40, 41, 42, 43, 44, 45, 46, 47, 48:
		bX = i
		goto ak
	case 4, 6:
		goto cS
	case 39:
		goto al
	case 49:
		goto am
	default:
	}
	switch bV - 110 {
	case 0:
		goto al
	default:
		bX = i
	case 10:
		goto am
	}
ak:
	bY = bX
cT:
	aO = bY + 1
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if 245 < uint32((dH-58)&255) {
		bY = aO
		goto cT
	}
	dI = aO - 1
	if dH&255 != 46 {
		aP = dI
		goto an
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if uint32((im-58)&255) < 246 {
		aP = dI
		goto an
	}
	dJ = aO
cU:
	bZ = dJ + 1
	in = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if 245 < uint32((in-58)&255) {
		dJ = bZ
		goto cU
	}
	aP = bZ
an:
	if i != aP {
		goto cV
	}
	dK = 0
cW:
	b0 = dK
ao:
	al = b0
I:
	if al != 0 {
		b1 = al
		goto ap
	}
cX:
	fd = 8776328
	goto ah
ct:
	gE = base.I64_extend_i32_u(bO) * 6
	P = Fn19930(m, gE)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	if P != 0 {
		goto cI
	}
	goto cu
cv:
	bP = 7
	goto cw
cJ:
	base.MemoryFill(m, P, int32(0), du)
	goto cK
cL:
	fd = 8538060
	goto ah
cN:
	if dv != 0 {
		bT = bQ
		i = bR
		goto cP
	}
	*(*uint32)(unsafe.Add(a, uint32(g)+92)) = uint32(bu)
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = P
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(f)+556)) = dw
	o = dw
	goto b
ap:
	b2 = b1 - i
	if b2 != 0 {
		goto cY
	}
cZ:
	*(*int32)(unsafe.Add(a, uint32(P+base.I32_wrap_i64(bu)<<2))) = B
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	switch aQ - 34 {
	case 0, 5:
		goto aq
	case 1, 2, 3, 4:
		goto ar
	default:
	}
	switch aQ - 91 {
	case 0, 5:
		goto aq
	default:
	}
ar:
	dQ = b1 - 1
c0:
	b7 = dQ + 1
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if dR == 32 {
		dQ = b7
		goto c0
	}
	bQ = dR
	bR = b7
	B = b2 + B + 1
	bu = bu + 1
	goto cM
cQ:
	bU = bT
	aj = 0
c1:
	if 0 <= base.I32_extend8_s(bU) {
		goto c2
	}
c3:
	dz = 1
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(i+aj+dz))))
	bU = ib
	aj = aj + dz
	goto c1
c4:
	if aj == 0 {
		goto cX
	}
	b1 = i + aj
	goto ap
c2:
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(bU&255)+uint32(_consts[71]))))
	if ia == 0 {
		goto c4
	}
	goto c3
cS:
	bX = i + 1
	goto ak
J:
	al = 0
	goto I
cR:
	ak = i + 1
c5:
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if ij != 39 {
		goto c6
	}
	dG = ak + 1
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+1)))
	if ik != 39 {
		b0 = dG
		goto ao
	}
	bW = dG
c7:
	il = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+1)))
	if il != 0 {
		ak = bW + 1
		goto c5
	}
	goto J
am:
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if ii != 39 {
		goto J
	}
	aN = 0
c8:
	dD = i + aN
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(dD+2))))
	if uint32((dE-48)&255) < 10 {
		goto as
	}
	switch dE&255 - 39 {
	case 0:
		goto c9
	default:
		goto J
	case 26, 27, 28, 29, 30, 31, 58, 59, 60, 61, 62, 63:
		goto as
	}
al:
	dA = i + 4
	if bV&223 != 78 {
		goto da
	}
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if ic&223 != 85 {
		goto db
	}
	dB = 108
	id = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if id&223 != 76 {
		goto dc
	}
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	if ie&223 == 76 {
		b0 = dA
		goto ao
	}
	aL = i + 3
	aM = dB
K:
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(ig)+uint32(_consts[62]))))
	if aM == ih {
		goto dd
	}
	dC = 0
de:
	al = dC
	goto I
da:
	aL = i
	aM = 110
	goto K
db:
	aL = i + 1
	aM = 117
	goto K
dc:
	aL = i + 2
	aM = dB
	goto K
dd:
	dC = dA
	goto de
c9:
	if (aN+2)&1 != 0 {
		goto df
	}
	dF = dD + 3
dg:
	al = dF
	goto I
as:
	aN = aN + 1
	goto c8
df:
	dF = 0
	goto dg
c6:
	bW = ak
	goto c7
cV:
	dK = aP
	goto cW
cY:
	base.MemoryCopy(m, B, i, b2)
	goto cZ
aq:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if dL == 0 {
		goto dh
	}
	if aQ == 91 {
		goto di
	}
	aR = aQ
dj:
	b3 = 1
	b4 = dL
	aS = 0
dk:
	dM = b3 + 1
	if aR != b4&255 {
		goto dl
	}
	io = int32(*(*uint8)(unsafe.Add(a, uint32(B+dM))))
	if io != aR {
		b6 = aS
		goto at
	}
	dN = aR
	b5 = b3 + 2
dm:
	*(*uint8)(unsafe.Add(a, uint32(aS+B))) = uint8(dN)
	dO = aS + 1
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(b5+B))))
	if dP != 0 {
		b3 = b5
		b4 = dP
		aS = dO
		goto dk
	}
	b6 = dO
at:
	ip = 0
	*(*uint8)(unsafe.Add(a, uint32(b6+B))) = uint8(ip)
	goto ar
dh:
	b6 = 0
	goto at
di:
	aR = 93
	goto dj
dl:
	dN = b4
	b5 = dM
	goto dm
cq:
	J = dS
	K = 111
	goto m
cr:
	J = dV
	K = 116
	goto m
cs:
	J = dW
	K = 101
	goto m
bP:
	b8 = d + 18
	b9 = 0
	goto D
co:
	iz = Fn19948(m, 8538028, 0)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = iz
	goto c
cp:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = 2
	iC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+516)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+512)) = iC
	iD = Fn21060(m, f+560, 9064235, f+512)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = iD
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+560))
	*(*int32)(unsafe.Add(a, uint32(f)+556)) = d3
	o = d3
	goto b
F:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if e9&254 == 48 {
		goto dn
	}
do:
	jr = Fn19948(m, 8776459, 0)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = jr
	goto c
bZ:
	ca = d5
	cb = d6
	goto ai
b0:
	ca = 0
	cb = d + 21
	goto ai
b1:
	if e != G+1 {
		G = G + 2
		goto bY
	}
	goto F
ce:
	if d == 0 {
		goto dp
	}
	if 0 < ai {
		goto dq
	}
dr:
	cj = 0
au:
	if cj == 0 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(f)+532)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+528)) = ai
	jo = Fn19948(m, 9275124, f+528)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = jo
	goto c
cd:
	if e == 0 {
		goto s
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if eI&223 != 69 {
		S = eI
		T = 101
		goto r
	}
	if e == 1 {
		goto s
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if eJ&223 != 84 {
		S = eJ
		T = 116
		goto r
	}
	if e == 2 {
		goto s
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if eK&223 != 65 {
		S = eK
		T = 97
		goto r
	}
	if e == 3 {
		goto s
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if eL&223 != 73 {
		S = eL
		T = 105
		goto r
	}
	if e == 4 {
		goto s
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if eM&223 != 76 {
		S = eM
		T = 108
		goto r
	}
	if e == 5 {
		goto s
	}
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	S = i9
	T = 0
	goto r
n:
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if eG&254 == 48 {
		goto dt
	}
du:
	i7 = Fn19948(m, 8776502, 0)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = i7
	goto c
cc:
	if e == 0 {
		goto n
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if eB&223 != 79 {
		goto dv
	}
	if e == 1 {
		goto n
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if eC&223 != 67 {
		goto dw
	}
	if e == 2 {
		goto n
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if eD&223 != 65 {
		goto dx
	}
	if e == 3 {
		goto n
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if eE&223 != 76 {
		Q = ey
		R = eE
		goto q
	}
	if e == 4 {
		goto n
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if eF&223 != 69 {
		goto dy
	}
	if e == 5 {
		goto n
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	Q = 0
	R = i4
	goto q
i:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ez&254 == 48 {
		goto dz
	}
dA:
	i2 = Fn19948(m, 8776424, 0)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = i2
	goto c
b2:
	x = L
	y = 99
	goto g
cb:
	if e == 2 {
		goto i
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if er&223 != 85 {
		x = er
		y = 117
		goto g
	}
	if e == 3 {
		goto i
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if es&223 != 77 {
		x = es
		y = 109
		goto g
	}
	if e == 4 {
		goto i
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if et&223 != 78 {
		x = et
		y = 110
		goto g
	}
	if e == 5 {
		goto i
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	if eu&223 != 83 {
		x = eu
		y = 115
		goto g
	}
	if e == 6 {
		goto i
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	if ev&223 != 73 {
		x = ev
		y = 105
		goto g
	}
	if e == 7 {
		goto i
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if ew&223 != 90 {
		x = ew
		y = 122
		goto g
	}
	if e == 8 {
		goto i
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if ex&223 != 69 {
		x = ex
		y = 101
		goto g
	}
	if e == 9 {
		goto i
	}
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(d+10))))
	x = iZ
	y = 0
	goto g
d:
	iR = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if iR != 0 {
		goto dB
	}
	en = f + 560
	iU = *(*int32)(unsafe.Add(a, uint32(en)))
	if iU != 0 {
		goto dC
	}
	aT = Fn28022(m, h)
	a = m.M
	iV = Fn19928(m)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	if iV != 0 {
		goto av
	}
	aU = Fn19930(m, base.I64_extend_i32_s(aT)+1)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	if aU == 0 {
		goto av
	}
	if aT != 0 {
		goto dD
	}
dE:
	iY = 0
	*(*uint8)(unsafe.Add(a, uint32(aT+aU))) = uint8(iY)
	eo = aU
dF:
	ep = eo
dG:
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(f)+560))
	*(*int32)(unsafe.Add(a, uint32(f)+556)) = eq
	o = eq
	goto b
b3:
	v = ea
	w = cc
	goto f
b4:
	v = 116
	w = ec
	goto f
b5:
	v = 101
	w = ed
	goto f
b6:
	v = 114
	w = ei
	goto f
b7:
	v = 111
	w = ej
	goto f
b8:
	v = 119
	w = ek
	goto f
b9:
	v = 105
	w = el
	goto f
ca:
	v = 100
	w = em
	goto f
dB:
	iS = Fn19948(m, 8538093, 0)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = iS
	goto c
dC:
	ep = 0
	goto dG
av:
	*(*int32)(unsafe.Add(a, uint32(en))) = 7
	eo = 0
	goto dF
dD:
	base.MemoryCopy(m, aU, h, aT)
	goto dE
dH:
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = base.B2i32(ez == 49)
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(f)+556)) = eA
	o = eA
	goto b
dz:
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if i1 == 0 {
		goto dH
	}
	goto dA
dv:
	Q = 111
	R = eB
	goto q
dw:
	Q = 99
	R = eC
	goto q
dx:
	Q = 97
	R = eD
	goto q
dy:
	Q = 101
	R = eF
	goto q
dI:
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = base.B2i32(eG == 49)
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(f)+556)) = eH
	o = eH
	goto b
dt:
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if i6 == 0 {
		goto dI
	}
	goto du
cf:
	ch = -1
	goto cm
ci:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(eS)+uint32(_consts[62]))))
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(jb)+uint32(_consts[62]))))
	if eT != eU {
		eW = eT
		eX = eU
		goto cj
	}
	aW = 1
	eV = eR - aW
	if uint32(aW) < uint32(eV) {
		aV = aV + aW
		eR = eV
		cf = cf + aW
		goto ch
	}
	goto aj
cn:
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+556)) = e1
	o = e1
	goto b
dp:
	cj = 1
	goto au
aw:
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(jj)+uint32(_consts[62]))))
	cj = e6 - jk
	goto au
dq:
	ci = 8995833
	aX = d
	e2 = ai + 1
dJ:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if e3 == 0 {
		goto dK
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(e3)+uint32(_consts[62]))))
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(jh)+uint32(_consts[62]))))
	if e4 != ji {
		e6 = e4
		goto aw
	}
	aY = 1
	e5 = e2 - aY
	if uint32(aY) < uint32(e5) {
		ci = ci + aY
		aX = aX + aY
		e2 = e5
		goto dJ
	}
	goto dr
dK:
	e6 = 0
	goto aw
ds:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if e7&254 == 48 {
		goto dL
	}
dM:
	jm = Fn19948(m, 8776533, 0)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = jm
	goto c
dN:
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = base.B2i32(e7 == 49)
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+556)) = e8
	o = e8
	goto b
dL:
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if jl == 0 {
		goto dN
	}
	goto dM
dO:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = base.B2i32(e9 == 49)
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(f)+556)) = fa
	o = fa
	goto b
dn:
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if jq == 0 {
		goto dO
	}
	goto do
dP:
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = base.B2i32(fb == 49)
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(f)+556)) = fc
	o = fc
	goto b
bQ:
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if jt == 0 {
		goto dP
	}
	goto bR
bW:
	jz = *(*int32)(unsafe.Add(a, _consts[56]))
	jA = m.T0[jz].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	jC = 25704416
	jD = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = jD - jA
	jE = 25704452
	jF = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = jF - 1
	goto bX
dQ:
	*(*int32)(unsafe.Add(a, uint32(f)+496)) = 31
	jN = Fn19948(m, 9243956, f+496)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = jN
	goto c
ag:
	if uint32((cl-58)&255) <= 245 {
		goto dR
	}
	fm = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if fm != 31 {
		goto dS
	}
	goto dQ
bV:
	fi = aZ
dT:
	ck = fi + 1
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if fj == 32 {
		fi = ck
		goto dT
	}
	cl = fj
	fl = ck
	goto ag
dR:
	jI = Fn19948(m, 8776362, 0)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = jI
	goto c
dS:
	cm = cl
	a1 = fl
	an = 0
dU:
	if 57 < uint32(cm&255) {
		co = a1
		a2 = an
		goto ax
	}
	if 999 < an {
		co = a1
		a2 = an
		goto ax
	}
	fn = an*10 + (cm-48)&255
	cn = a1 + 1
	fo = int32(*(*int8)(unsafe.Add(a, uint32(cn))))
	if 47 < fo {
		cm = fo
		a1 = cn
		an = fn
		goto dU
	}
	co = cn
	a2 = fn
ax:
	if !(uint32(a2-1000) <= 4294966296) {
		*(*int32)(unsafe.Add(a, uint32(fe+fm<<2))) = a2
		fp = 1
		jM = *(*int32)(unsafe.Add(a, uint32(g)+28))
		*(*int32)(unsafe.Add(a, uint32(g)+28)) = jM + fp
		ff = co
		fg = fp
		goto bT
	}
	jK = Fn19948(m, 9248629, 0)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = jK
	goto c
L:
	fw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = fw + 1
	j1 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(j1+fw<<2))) = ao
	*(*int32)(unsafe.Add(a, uint32(f)+556)) = a7
	a8 = aD
	a9 = aE
	ba = aF
	bb = aG
	cu = af
	ap = aH
	bc = k
	aq = a7
	X = f
	ar = g
	as = aI
	cv = ag
	bd = cs
	goto Z
ay:
	cs = ah
	a7 = 1
	goto L
ab:
	ft = 0
	if a3 == ft {
		cs = ah
		a7 = ft
		goto L
	}
	a6 = 0
dV:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(a6+a3))))
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[72]))))
	if cr == fu {
		goto dW
	}
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+uint32(_consts[62]))))
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(fu)+uint32(_consts[62]))))
	if jX != jY {
		goto dX
	}
dY:
	a6 = a6 + 1
	goto dV
ac:
	a4 = a4 + 1
	goto bC
az:
	*(*int32)(unsafe.Add(a, uint32(f)+480)) = ao
	jT = Fn19948(m, 8574509, f+480)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = jT
	goto ay
bD:
	if cp == 0 {
		goto az
	}
	goto ac
bF:
	if cq != 0 {
		goto bG
	}
	goto az
dX:
	*(*int32)(unsafe.Add(a, uint32(f)+464)) = a3
	jZ = Fn19948(m, 8572585, f+464)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = jZ
	goto ay
dW:
	if cr != 0 {
		goto dY
	}
	fv = 1
	jV = *(*int32)(unsafe.Add(a, uint32(g)+24))
	jW = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*uint8)(unsafe.Add(a, uint32(jV+jW))) = uint8(fv)
	cs = fv
	a7 = 0
	goto L
bw:
	j3 = *(*int32)(unsafe.Add(a, _consts[56]))
	j4 = m.T0[j3].(func(*base.Module, int32) int32)(m, ct)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	j6 = 25704416
	j7 = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = j7 - j4
	j8 = 25704452
	j9 = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = j9 - 1
	goto bx
by:
	kc = *(*int32)(unsafe.Add(a, _consts[48]))
	if kc != 0 {
		goto dZ
	}
d0:
	kk = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[kk].(func(*base.Module, int32))(m, cw)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	goto bz
dZ:
	kd = *(*int32)(unsafe.Add(a, _consts[56]))
	ke = m.T0[kd].(func(*base.Module, int32) int32)(m, cw)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	kg = 25704416
	kh = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = kh - ke
	ki = 25704452
	kj = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = kj - 1
	goto d0
bA:
	fx = bE + 1
	if fx < bb {
		aD = a8
		aE = a9
		aF = ba
		aG = bb
		af = cu
		aH = ap
		k = bc
		f = X
		g = ar
		aI = as
		bE = fx
		ag = cv
		ah = bd
		goto bn
	}
	goto bB
V:
	fA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if fA == 0 {
		goto aA
	}
	fB = 1
	kv = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if kv == fB {
		goto aA
	}
	kw = Fn19948(m, 8837959, 0)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = kw
	Fn21049(m, c)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	r = z
	s = fB
	t = b
	n = l
	goto e
be:
	ko = Fn19948(m, 8837909, 0)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ko
	Fn21049(m, c)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	r = z
	s = cy
	t = b
	n = l
	goto e
aA:
	kz = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if kz != 0 {
		goto aB
	}
	fC = 8460466
	kA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if kA == 0 {
		cz = fC
		goto aC
	}
	fD = 0
	if fz|base.B2i32(fA == fD) == fD {
		goto d1
	}
	kB = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if kB == 0 {
		goto aB
	}
	cz = 8773206
aC:
	on = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = on
	kC = Fn21060(m, b+556, 9262186, b+432)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kC
	fE = *(*int32)(unsafe.Add(a, uint32(b)+556))
	if fE != 0 {
		cB = z
		cC = fE
		cD = b
		cE = c
		cF = l
		goto C
	}
aB:
	fF = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if fF == 0 {
		goto d2
	}
	fG = fF
d3:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = fH
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fG
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = 0
	Fn21119(m, b+572, b+560, 9064216, b+416)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	fI = 1
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if fJ == fI {
		goto M
	}
	kL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 0 < kL {
		goto d4
	}
	fN = fI
	fO = fJ
d5:
	if fO != 0 {
		goto M
	}
	kV = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if fN|base.B2i32(kV == 0) != 0 {
		goto M
	}
	bg = 0
d6:
	kW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(kW+bg))))
	if kX == 0 {
		goto d7
	}
	Fn21119(m, b+572, b+560, 9082589, 0)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
d8:
	fP = bg + 1
	k0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if fP < k0 {
		bg = fP
		goto d6
	}
M:
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+560))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = k1
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+572))
	if fQ == 0 {
		goto bj
	}
	cB = z
	cC = fQ
	cD = b
	cE = c
	cF = l
	goto C
d1:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 3
	cz = fC
	goto aC
d2:
	kE = Fn19928(m)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	if kE != 0 {
		goto X
	}
	Y = Fn19930(m, 6)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	if Y == 0 {
		goto X
	}
	kH = 0
	*(*uint8)(unsafe.Add(a, uint32(Y)+5)) = uint8(kH)
	kI = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	*(*uint8)(unsafe.Add(a, uint32(Y)+4)) = uint8(kI)
	kJ = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(Y))) = kJ
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Y
	fG = Y
	goto d3
d4:
	fK = 0
	cA = fK
	bf = fK
d9:
	kM = *(*int32)(unsafe.Add(a, uint32(c)+36))
	switch kM {
	case 0:
		goto ea
	default:
	case 2:
		goto eb
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(kQ+bf))))
	if kR == 0 {
		goto ec
	}
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = bf
	Fn21119(m, b+572, b+560, 8951093, b+384)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
aD:
	fL = bf + 1
	fM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if fL < fM {
		cA = cA + 4
		bf = fL
		goto d9
	}
	kU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fN = base.B2i32(fM <= 0)
	fO = kU
	goto d5
ec:
	Fn21119(m, b+572, b+560, 9082589, 0)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	goto aD
eb:
	kN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kO = *(*int32)(unsafe.Add(a, uint32(kN+cA)))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = kO
	Fn21119(m, b+572, b+560, 9064214, b+400)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	goto aD
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bg
	Fn21119(m, b+572, b+560, 8951058, b+368)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	goto d8
bl:
	if cG != 0 {
		goto bm
	}
	goto W
A:
	base.MemoryFill(m, A+4, int32(0), int32(108))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 64
	*(*int32)(unsafe.Add(a, uint32(A))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = A
	lr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = lr
	fX = Fn21060(m, b+572, 8996983, b+352)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = fX
	if be == 0 {
		goto aE
	}
	if fX == 0 {
		goto aE
	}
	lt = *(*int32)(unsafe.Add(a, uint32(c)))
	oo = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b+336))) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = oo
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 8999763
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 9131446
	fY = Fn21051(m, lt, b+560, 8562665, b+320)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if bj != 0 {
		goto ed
	}
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = fY
	if fY != 0 {
		goto ef
	}
	lI = *(*int32)(unsafe.Add(a, uint32(c)))
	op = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b+288))) = 9121922
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = op
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 8420780
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 9237004
	fZ = Fn21051(m, lI, b+560, 8562665, b+272)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if bk != 0 {
		goto eg
	}
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = fZ
	if fZ != 0 {
		goto ei
	}
	f0 = Fn21120(m, A)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = f0
	f1 = f0
ej:
	if f1 != 0 {
		bl = A
		goto B
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	f4 = lZ
	goto bg
bf:
	lc = *(*int32)(unsafe.Add(a, _consts[51]))
	fV = m.T0[lc].(func(*base.Module, int32) int32)(m, 112)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	le = *(*int32)(unsafe.Add(a, _consts[52]))
	if uint32(le) <= 111 {
		goto ek
	}
el:
	gF = *(*int64)(unsafe.Add(a, _consts[53]))
	if gF <= 0 {
		goto N
	}
	gG = base.I64_extend_i32_s(fV)
	gH = int64(*(*uint32)(unsafe.Add(a, _consts[54])))
	if gF-gG <= gH {
		goto em
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = 0
N:
	lf = *(*int32)(unsafe.Add(a, _consts[49]))
	bi = m.T0[lf].(func(*base.Module, int32) int32)(m, fV)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	if bi == 0 {
		goto z
	}
	lh = *(*int32)(unsafe.Add(a, _consts[56]))
	li = m.T0[lh].(func(*base.Module, int32) int32)(m, bi)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	lk = *(*int32)(unsafe.Add(a, _consts[54]))
	cH = li + lk
	*(*int32)(unsafe.Add(a, _consts[54])) = cH
	ll = *(*int32)(unsafe.Add(a, _consts[57]))
	if uint32(ll) < uint32(cH) {
		goto en
	}
eo:
	lm = 25704452
	ln = *(*int32)(unsafe.Add(a, _consts[58]))
	cI = ln + 1
	*(*int32)(unsafe.Add(a, _consts[58])) = cI
	lo = *(*int32)(unsafe.Add(a, _consts[59]))
	if uint32(cI) <= uint32(lo) {
		A = bi
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = cI
	A = bi
	goto A
ek:
	*(*int32)(unsafe.Add(a, _consts[52])) = 112
	goto el
em:
	*(*int32)(unsafe.Add(a, _consts[55])) = 1
	gI = *(*int64)(unsafe.Add(a, _consts[60]))
	if gI == 0 {
		goto N
	}
	if gH < gI-gG {
		goto N
	}
	goto z
en:
	*(*int32)(unsafe.Add(a, _consts[57])) = cH
	goto eo
aE:
	lY = *(*int32)(unsafe.Add(a, uint32(b)+572))
	f1 = lY
	goto ej
ed:
	lv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8999763
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = lv
	lw = Fn19948(m, 8571351, b+304)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = lw
	ly = *(*int32)(unsafe.Add(a, _consts[48]))
	if ly != 0 {
		goto ep
	}
eq:
	lG = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[lG].(func(*base.Module, int32))(m, bj)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	goto ee
ep:
	lz = *(*int32)(unsafe.Add(a, _consts[56]))
	lA = m.T0[lz].(func(*base.Module, int32) int32)(m, bj)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	lC = 25704416
	lD = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = lD - lA
	lE = 25704452
	lF = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = lF - 1
	goto eq
ef:
	bl = A
	goto B
eg:
	lK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 8420780
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = lK
	lL = Fn19948(m, 8571351, b+256)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = lL
	lN = *(*int32)(unsafe.Add(a, _consts[48]))
	if lN != 0 {
		goto er
	}
es:
	lV = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[lV].(func(*base.Module, int32))(m, bk)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	goto eh
er:
	lO = *(*int32)(unsafe.Add(a, _consts[56]))
	lP = m.T0[lO].(func(*base.Module, int32) int32)(m, bk)
	a = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	lR = 25704416
	lS = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = lS - lP
	lT = 25704452
	lU = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = lU - 1
	goto es
ei:
	bl = A
	goto B
aF:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = br
	cM = Fn21060(m, b+560, 9260181, br)
	a = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	if cM == 0 {
		av = br
		goto w
	}
	nE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if nE <= 0 {
		goto et
	}
	nF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nG
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cM
	gi = Fn21060(m, b+560, 9064113, b - -64)
	a = m.M
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	if gi == 0 {
		av = br
		goto w
	}
	gj = 0
	cN = gi
	cO = 4
eu:
	gk = gj + 1
	nI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if nI <= gk {
		goto ev
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	nK = *(*int32)(unsafe.Add(a, uint32(nJ+cO)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nK
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9299655
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cN
	gl = Fn21060(m, b+560, 9064113, b+48)
	a = m.M
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	if gl != 0 {
		gj = gk
		cN = gl
		cO = cO + 4
		goto eu
	}
	av = 0
w:
	nM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 23788608
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = nM
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av
	bs = Fn21060(m, b+560, 9247380, b+32)
	a = m.M
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	if bs == 0 {
		goto ew
	}
	nP = *(*int32)(unsafe.Add(a, uint32(c)))
	nQ = Fn20147(m, nP, bs)
	a = m.M
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	nS = *(*int32)(unsafe.Add(a, _consts[48]))
	if nS != 0 {
		goto ex
	}
ey:
	n0 = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[n0].(func(*base.Module, int32))(m, bs)
	a = m.M
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	cP = nQ
ez:
	if cP != 0 {
		Z = cP
		goto o
	}
	gm = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n2 = *(*int32)(unsafe.Add(a, uint32(gm)+116))
	gn = Fn21077(m, gm, n2-1)
	a = m.M
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
	if gn != 0 {
		Z = gn
		goto o
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if n4 != 0 {
		goto aG
	}
	gp = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gp
	gq = Fn20151(m, cx, gp, b+16)
	a = m.M
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	if gq == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 0
	r = z
	s = gq
	t = b
	n = l
	goto e
bh:
	cJ = l8<<3 + 80
	H = Fn19930(m, base.I64_extend_i32_u(cJ))
	a = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = H
	if H == 0 {
		goto eA
	}
	if cJ != 0 {
		goto eB
	}
eC:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = f4
	*(*int32)(unsafe.Add(a, uint32(H))) = c
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = H + 80
	if be == 0 {
		goto aF
	}
	mc = *(*int32)(unsafe.Add(a, uint32(c)+36))
	switch mc {
	case 0, 3:
		goto eD
	default:
	}
eE:
	m5 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if m5 != 0 {
		goto eF
	}
eG:
	nm = *(*int32)(unsafe.Add(a, uint32(c)))
	os = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b+112))) = 9121922
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = os
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 8766550
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 8427314
	gf = Fn21051(m, nm, b+560, 8562665, b+96)
	a = m.M
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if bq != 0 {
		goto eH
	}
eI:
	if gf != 0 {
		U = gf
		goto t
	}
	gg = Fn21100(m, H, 8670880, 0, 4)
	a = m.M
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	if gg == 0 {
		goto aF
	}
	U = gg
t:
	Fn21048(m, H)
	a = m.M
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	gh = U
	goto bi
eA:
	Z = 7
	goto o
eB:
	base.MemoryFill(m, H, int32(0), cJ)
	goto eC
eD:
	md = *(*int32)(unsafe.Add(a, uint32(c)))
	u = Fn19947(m, md)
	a = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	Fn19939(m, u, 9011686, 0)
	a = m.M
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if f5 <= 0 {
		goto O
	}
	f6 = f5
	bm = 0
eJ:
	mg = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if mg != 0 {
		goto eK
	}
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bm
	Fn19939(m, u, 8951101, b+240)
	a = m.M
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	mk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	at = mk
eM:
	f7 = bm + 1
	if f7 < at {
		f6 = at
		bm = f7
		goto eJ
	}
	if at <= 0 {
		goto O
	}
	ml = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if ml == 0 {
		goto O
	}
	f8 = at
	bn = 0
eN:
	mm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(mm+bn))))
	if mn == 0 {
		goto eO
	}
	cK = f8
eP:
	f9 = bn + 1
	if f9 < cK {
		f8 = cK
		bn = f9
		goto eN
	}
O:
	cL = 7
	if u == 0 {
		U = cL
		goto t
	}
	if u == 25512496 {
		U = cL
		goto t
	}
	ga = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if ga == 0 {
		goto P
	}
	mq = *(*int32)(unsafe.Add(a, uint32(u)+16))
	gb = 0
	*(*uint8)(unsafe.Add(a, uint32(ga+mq))) = uint8(gb)
	mr = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if mr == gb {
		goto P
	}
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(u)+21)))
	if ms&4 != 0 {
		goto P
	}
	mt = Fn19946(m, u)
	a = m.M
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	au = mt
eQ:
	mw = *(*int32)(unsafe.Add(a, _consts[48]))
	if mw != 0 {
		goto eR
	}
eS:
	mE = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[mE].(func(*base.Module, int32))(m, u)
	a = m.M
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	if au == 0 {
		U = cL
		goto t
	}
	mG = *(*int32)(unsafe.Add(a, uint32(c)))
	oq = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b+208))) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = oq
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 8460466
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = au
	gc = Fn21051(m, mG, b+560, 8562665, b+192)
	a = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if bo != 0 {
		goto eT
	}
eU:
	mV = *(*int32)(unsafe.Add(a, _consts[48]))
	if mV != 0 {
		goto eV
	}
eW:
	m3 = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[m3].(func(*base.Module, int32))(m, au)
	a = m.M
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	if gc != 0 {
		U = gc
		goto t
	}
	goto eE
eK:
	mh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(mh+bm))))
	if mi == 0 {
		at = f6
		goto eM
	}
	goto eL
eO:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bn
	Fn19939(m, u, 8951066, b+224)
	a = m.M
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	mp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cK = mp
	goto eP
P:
	mv = *(*int32)(unsafe.Add(a, uint32(u)+4))
	au = mv
	goto eQ
eR:
	mx = *(*int32)(unsafe.Add(a, _consts[56]))
	my = m.T0[mx].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	mA = 25704416
	mB = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = mB - my
	mC = 25704452
	mD = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = mD - 1
	goto eS
eT:
	mI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 8460466
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = mI
	mJ = Fn19948(m, 8571351, b+176)
	a = m.M
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = mJ
	mL = *(*int32)(unsafe.Add(a, _consts[48]))
	if mL != 0 {
		goto eX
	}
eY:
	mT = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[mT].(func(*base.Module, int32))(m, bo)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	goto eU
eX:
	mM = *(*int32)(unsafe.Add(a, _consts[56]))
	mN = m.T0[mM].(func(*base.Module, int32) int32)(m, bo)
	a = m.M
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	mP = 25704416
	mQ = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = mQ - mN
	mR = 25704452
	mS = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = mS - 1
	goto eY
eV:
	mW = *(*int32)(unsafe.Add(a, _consts[56]))
	mX = m.T0[mW].(func(*base.Module, int32) int32)(m, au)
	a = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	mZ = 25704416
	m0 = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = m0 - mX
	m1 = 25704452
	m2 = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = m2 - 1
	goto eW
eF:
	m6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m7 = *(*int32)(unsafe.Add(a, uint32(c)))
	or = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b+160))) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = or
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 8773206
	if m6 != 0 {
		goto eZ
	}
	gd = 9131414
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gd
	ge = Fn21051(m, m7, b+560, 8562665, b+144)
	a = m.M
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if bp != 0 {
		goto e1
	}
e2:
	if ge != 0 {
		U = ge
		goto t
	}
	goto eG
eZ:
	gd = 9061473
	goto e0
e1:
	m9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 8773206
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = m9
	na = Fn19948(m, 8571351, b+128)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = na
	nc = *(*int32)(unsafe.Add(a, _consts[48]))
	if nc != 0 {
		goto e3
	}
e4:
	nk = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[nk].(func(*base.Module, int32))(m, bp)
	a = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	goto e2
e3:
	nd = *(*int32)(unsafe.Add(a, _consts[56]))
	ne = m.T0[nd].(func(*base.Module, int32) int32)(m, bp)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	ng = 25704416
	nh = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = nh - ne
	ni = 25704452
	nj = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = nj - 1
	goto e4
eH:
	no = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 8766550
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = no
	np = Fn19948(m, 8571351, b+80)
	a = m.M
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = np
	nr = *(*int32)(unsafe.Add(a, _consts[48]))
	if nr != 0 {
		goto e5
	}
e6:
	nz = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[nz].(func(*base.Module, int32))(m, bq)
	a = m.M
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	goto eI
e5:
	ns = *(*int32)(unsafe.Add(a, _consts[56]))
	nt = m.T0[ns].(func(*base.Module, int32) int32)(m, bq)
	a = m.M
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	nv = 25704416
	nw = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = nw - nt
	nx = 25704452
	ny = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = ny - 1
	goto e6
et:
	av = cM
	goto w
ev:
	av = cN
	goto w
ew:
	nO = *(*int32)(unsafe.Add(a, uint32(b)+560))
	cP = nO
	goto ez
ex:
	nT = *(*int32)(unsafe.Add(a, _consts[56]))
	nU = m.T0[nT].(func(*base.Module, int32) int32)(m, bs)
	a = m.M
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	nW = 25704416
	nX = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = nX - nU
	nY = 25704452
	nZ = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = nZ - 1
	goto ey
aG:
	gr = Fn20151(m, cx, 2, 0)
	a = m.M
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 0
	if gr != 0 {
		r = z
		s = gr
		t = b
		n = l
		goto e
	}
	aa = z
	ab = 0
	ac = l
	ad = b
	goto u
aL:
	oe = *(*int32)(unsafe.Add(a, _consts[56]))
	of = m.T0[oe].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	oh = 25704416
	oi = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = oi - of
	oj = 25704452
	ok = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = ok - 1
	goto aM
}
func Fn21804(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, jg, c, b, jh, o, ji, cP, cQ, jj, jk, jl, bc, jm, g, x int32
	var jn, p, jo, bd, cR, cS, be, jp, bf, bg, cT, ac, jq, jr, js, jt int32
	var bh, cU, cV, bi, ju, bj, bk, cW, ad, ar, jv, cX, cY, jw, jx, cZ int32
	var jy, c0, jz, c1, jA, jB, jC, jD, jE, jF, c2, jG, c3, c4, jH, jI int32
	var jJ, c5, jK, c6, jL, jM, jN, jO, jP, jQ, O, jR, bl, c7, c8, bm int32
	var jS, bn, bo, c9, ae, jT, jU, jV, da, jW, jX, jY, jZ, db, j0, j1 int32
	var dc, j2, j3, j4, j5, j6, j7, j8, q, j9, ka, dd, kb, de, df, kc int32
	var dg, kd, dh, ke, kf, kg, kh, ki, kj, kk, kl, as, di, dj, dk, km int32
	var dl, dm, dn, kn, ko, bp, do, dp, kp, bq, br, dq, kq, dr, bs, at int32
	var bt, ds, kr, dt, ks, du, kt, dv, ku, kv, kw, kx, ky, kz, au, dw int32
	var dx, dy, kA, dz, dA, dB, kB, kC, bu, dC, dD, kD, bv, bw, dE, kE int32
	var dF, bx, av, kF, by, dG, kG, dH, kH, kI, kJ, kK, kL, kM, z, kN int32
	var aw, kO, kP, kQ, dI, kR, dJ, dK, kS, kT, dL, kU, dM, kV, ax, kW int32
	var r, dN, dO, s, kX, kY, dP, kZ, k0, k1, k2, dQ, k3, k4, k5, ay int32
	var k6, k7, dR, dS, k8, dT, k9, la, af, lb, lc, dU, ld, bz, le, lf int32
	var dV, lg, E, ag, P, dW, dX, lh, dY, dZ, li, lj, lk, ll, az, d0 int32
	var d1, bA, aA, d2, aB, lm, F, bB, ah, d3, ln, aC, lo, I, lp, d4 int32
	var lq, bC, aD, d5, bD, lr, d6, d7, ls, lt, bE, d8, d9, ai, bF, ea int32
	var lu, eb, aj, aE, ec, lv, ed, aF, ee, lw, ef, lx, ly, eg, eh, bG int32
	var lz, lA, bH, bI, lB, lC, lD, lE, ei, lF, ej, Q, R, lG, lH, lI int32
	var aG, ek, lJ, aH, A, el, lK, em, bJ, bK, bL, en, lL, lM, bM, bN int32
	var S, eo, lN, lO, lP, lQ, lR, ep, G, lS, eq, lT, bO, lU, lV, lW int32
	var er, B, lX, es, lY, lZ, l2, j, l3, bP, aI, et, ak, aJ, l4, bQ int32
	var eu, l5, l6, l7, l8, l9, ev, ma, mb, mc, aK, md, me, ew, mf, mg int32
	var mh, mi, mj, mk, ex, ml, mm, mn, mo, mp, mq, mr, ey, ms, mt, mu int32
	var mv, ez, mw, eA, mx, my, mz, mA, mB, mC, bR, T, mD, eB, mE, mF int32
	var mG, mH, y, mI, bS, eC, bT, eD, aL, eE, mJ, H, mK, bU, eF, bV int32
	var bW, eG, mL, mM, mN, eH, eI, eJ, eK, mO, bX, eL, mP, eM, mQ, mR int32
	var mS, mT, mU, mV, mW, J, mX, mY, eN, mZ, m0, m1, m2, m3, m4, m5 int32
	var m6, K, m7, m8, eO, m9, na, nb, nc, nd, ne, nf, ng, nh, ni, eP int32
	var eQ, nj, nk, eR, nl, nm, nn, eS, no, np, nq, nr, ns, bY, nt, nu int32
	var nv, nw, nx, eT, ny, nz, nA, nB, nC, eU, nD, nE, nF, nG, eV, nH int32
	var nI, nJ, nK, nL, nM, h, u, eW, nN, eX, eY, eZ, e0, e1, e2, e3 int32
	var e4, e5, e6, nO, nP, nQ, nR, nS, nT, nU, nV, nW, nX, e7, e8, e9 int32
	var fa, nY, fb, nZ, bZ, fc, fd, fe, ff, n0, fg, n1, b0, fh, fi, fj int32
	var fk, fl, fm, fn, fo, aM, fp, n2, n3, n4, n5, k, n6, n7, fq, n8 int32
	var n9, fr, aN, oa, b1, ob, oc, od, oe, of, fs, ft, og, fu, oh, oi int32
	var fv, fw, oj, ok, ol, fx, om, on, oo, fy, op, oq, fz, or, fA, os int32
	var ot, ou, ov, fB, ow, fC, ox, oy, oz, oA, oB, oC, fD, oD, oE, oF int32
	var oG, fE, oH, fF, oI, oJ, oK, oL, oM, oN, fG, oO, oP, oQ, oR, oS int32
	var oT, fH, oU, oV, oW, oX, oY, fI, al, oZ, o0, o1, l, o2, fJ, aO int32
	var o3, b2, b3, o4, fK, b4, fL, o5, aP, fM, o6, fN, fO, fP, fQ, fR int32
	var fS, fT, aQ, fU, fV, b5, fW, o7, o8, o9, fX, fY, pa, pb, pc, pd int32
	var pe, pf, pg, ph, pi, pj, pk, pl, pm, pn, po, pp, U, b6, D, fZ int32
	var pq, f0, f1, pr, ps, pt, pu, pv, pw, f2, px, f3, py, f4, pz, pA int32
	var pB, pC, pD, pE, am, pF, pG, pH, pI, d, v, pJ, b7, b8, f5, f6 int32
	var pK, L, aR, pL, pM, pN, f7, f8, f9, ga, gb, gc, gd, aS, ge, gf int32
	var b9, gg, pO, pP, pQ, pR, V, gh, aT, ca, gi, cb, pS, pT, cc, gj int32
	var aU, pU, pV, pW, pX, pY, pZ, p0, p1, p2, p3, p4, cd, gk, p5, ce int32
	var p6, p7, p8, aV, gl, gm, gn, gp, gq, gr, gs, aW, gt, gu, cf, gv int32
	var gw, p9, gx, gy, gz, gA, gB, gC, gD, aX, gE, gF, cg, gG, gH, qa int32
	var gI, gJ, gK, gL, gM, gN, gO, aY, gP, gQ, ch, gR, gS, qb, gT, gU int32
	var gV, gW, gX, gY, gZ, aZ, g0, g1, ci, g2, g3, qc, g4, g5, g6, g7 int32
	var g8, g9, ha, a0, hb, hc, cj, hd, he, qd, hf, hg, hh, hi, hj, hk int32
	var hl, a1, hm, hn, ck, ho, hp, qe, qf, qg, qh, hq, hr, hs, ht, hu int32
	var hv, qi, qj, qk, ql, a2, cl, hw, cm, qm, qn, cn, hx, a3, qo, qp int32
	var qq, qr, qs, qt, qu, qv, qw, qx, qy, a4, co, qz, qA, qB, qC, hy int32
	var cp, cq, cr, qD, qE, hz, qF, qG, hA, qH, hB, qI, qJ, hC, qK, hD int32
	var qL, an, qM, qN, qO, qP, qQ, hE, qR, hF, qS, qT, qU, qV, hG, qW int32
	var hH, qX, qY, qZ, q0, q1, hI, N, q2, q3, q4, C, q5, ao, hJ, hK int32
	var q6, hL, q7, q8, q9, hM, ra, rb, hN, rc, rd, hO, re, hP, rf, rg int32
	var rh, ri, rj, rk, rl, rm, hQ, rn, ro, rp, hR, rq, rr, cs, rs, i int32
	var rt, ru, hS, hT, hU, ct, rv, hV, hW, hX, hY, hZ, h0, h1, a5, h2 int32
	var h3, cu, h4, h5, h6, rw, h7, h8, h9, ia, cv, W, cw, ap, ib, cx int32
	var ic, id, a6, a7, ie, ig, rx, ih, ry, cy, ii, rz, rA, rB, X, ij int32
	var rC, rD, rE, a8, ik, rF, rG, rH, il, rI, rJ, im, rK, in, rL, rM int32
	var rN, rO, rP, rQ, rR, rS, rT, rU, rV, rW, rX, rY, io, rZ, ip, r0 int32
	var r1, r2, r3, r4, iq, r5, ir, is, it, aq, r6, w, r7, iu, r8, iv int32
	var r9, sa, sb, sc, sd, se, iw, ix, iy, sf, sg, sh, si, sj, iz, iA int32
	var sk, sl, sm, iB, sn, so, sp, sq, sr, ss, st, su, sv, sw, a9, iC int32
	var sx, sy, iD, sz, sA, sB, sC, e, f int32
	var cz, sD, cA, iE, iF, t, cB, iG, iH, iI, iJ, iK, iL, sE, sF, cC int64
	var cD, iM, cE, iN, sG, iO, iP, sH, cF, iQ, sI, sJ, sK, sL, sM, iR int64
	var cG, iS, sN, iT, sO, iU, cH, iV, sP, iW, sQ, iX, cI, iY, sR, iZ int64
	var sS, i0, cJ, i1, sT, i2, sU, i3, cK, i4, sV, i5, sW, i6, cL, i7 int64
	var sX, i8, sY, i9, cM, ja, sZ, jb, s0, jc, cN, jd, s1, je, s2, jf int64
	var Y, s3, Z, s4, aa, s5, ab, ba, bb, cO, s6 int64
	_, _ = m5, n2
	n = 0
	jg = m.G0
	c = jg - 192
	m.G0 = c
	b = Fn22008(m, l1, 8673860)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	o = Fn21540(m, l0, 8394632)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = cP
	cQ = 2
	if b == cP {
		e = cQ
		f = c
		goto b
	}
	if o == 0 {
		e = cQ
		f = c
		goto b
	}
	jj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if jj != 0 {
		goto a9
	}
	bc = Fn21822(m, l0, b, b, c+188, c+184)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	if bc != 0 {
		e = bc
		f = c
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if g == 0 {
		e = bc
		f = c
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	switch x - 1 {
	case 0:
		goto ba
	case 1:
		goto bb
	case 2, 3:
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
		goto bi
	case 10:
		goto bj
	case 11, 12, 13, 14, 15:
		goto bk
	case 16:
		goto bl
	case 17:
		goto bm
	case 18:
		goto bn
	case 19, 20, 21, 22, 23:
		goto bo
	case 24, 25, 26:
		goto bp
	case 27, 28:
		goto bq
	case 29:
		goto br
	case 30:
		goto bs
	case 31:
		goto bt
	case 32, 33:
		goto bu
	case 34:
		goto bv
	default:
	}
	iC = 0
	Fn21812(m, l0, b, iC)
	a = m.M
	sx = m.ExcPending
	if sx != 0 {
		goto a
	}
	e = iC
	f = c
b:
	m.G0 = f + 192
	return e
a:
	return 0
a9:
	jk = Fn21787(m, l0, b)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	e = jk
	f = c
	goto b
af:
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1020)))
	if sy != 0 {
		goto bw
	}
	sB = Fn21824(m, l0, b)
	a = m.M
	sC = m.ExcPending
	if sC != 0 {
		goto a
	}
	e = sB
	f = c
	goto b
bv:
	r6 = m.G0
	w = r6 - 48
	m.G0 = w
	if 400 <= g {
		goto bx
	}
	iw = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	if iw&8192 != 0 {
		goto by
	}
bz:
	sv = Fn21799(m, l0, b)
	a = m.M
	sw = m.ExcPending
	if sw != 0 {
		goto a
	}
	a9 = sv
O:
	m.G0 = w + 48
	e = a9
	f = c
	goto b
bu:
	rs = m.G0
	i = rs - 96
	m.G0 = i
	if base.B2i32(g != 150)&base.B2i32(g != 125) == 0 {
		goto bA
	}
	if g != 450 {
		goto ag
	}
	if x != 33 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 2
	if l0 == 0 {
		goto l
	}
	io = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if io == 0 {
		goto l
	}
	rZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if rZ&8 == 0 {
		goto l
	}
	ip = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if ip != 0 {
		goto bB
	}
	r2 = *(*int32)(unsafe.Add(a, _consts[74]))
	if r2 <= 0 {
		goto l
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 9065370
	r3 = *(*int32)(unsafe.Add(a, uint32(io<<2)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(i))) = r3
	Fn21526(m, l0, 9006936, i)
	a = m.M
	r4 = m.ExcPending
	if r4 != 0 {
		goto a
	}
l:
	iq = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(iq)
	aq = iq
E:
	m.G0 = i + 96
	e = aq
	f = c
	goto b
br:
	q5 = m.G0
	ao = q5 - 16
	m.G0 = ao
	if 100 <= uint32(g-200) {
		goto bD
	}
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if rb&8 == 0 {
		goto ah
	}
	hN = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if hN != 0 {
		goto bE
	}
bF:
	Fn21517(m, l0, 8403538, 0)
	a = m.M
	rd = m.ExcPending
	if rd != 0 {
		goto a
	}
ah:
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if hO == 0 {
		goto r
	}
	re = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if re&8 == 0 {
		goto r
	}
	hP = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if hP != 0 {
		goto bG
	}
	rh = *(*int32)(unsafe.Add(a, _consts[74]))
	if rh <= 0 {
		goto r
	}
bH:
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = 9065370
	ri = *(*int32)(unsafe.Add(a, uint32(hO<<2)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ri
	Fn21526(m, l0, 9006936, ao)
	a = m.M
	rj = m.ExcPending
	if rj != 0 {
		goto a
	}
r:
	rk = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(rk)
	rl = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if rl != 0 {
		goto bI
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	rn = *(*int32)(unsafe.Add(a, uint32(hQ)+440))
	*(*int32)(unsafe.Add(a, uint32(hQ)+440)) = rn | 64
bJ:
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	rp = ro | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+155)) = uint8(rp)
	cs = 0
ai:
	m.G0 = ao + 16
	e = cs
	f = c
	goto b
bt:
	pI = m.G0
	d = pI - 208
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	pJ = *(*int32)(unsafe.Add(a, uint32(b+48)))
	b7 = pJ + 4
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if g != 229 {
		goto aj
	}
	if b8 != 0 {
		goto aj
	}
	f5 = 40
	f6 = Fn28014(m, b7, f5)
	a = m.M
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(f6))))
	if pK == f5 {
		goto bK
	}
	L = 0
bL:
	if L == 0 {
		goto s
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if aR == 0 {
		goto s
	}
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	if pL != aR {
		goto s
	}
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(L)+3)))
	if pM != aR {
		goto s
	}
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if 9 < uint32((pN-48)&255) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = L + 4
	f7 = d + 96
	f8 = d + 104
	iR = 0
	*(*int64)(unsafe.Add(a, uint32(f8))) = iR
	f9 = 8
	ga = *(*int32)(unsafe.Add(a, uint32(f7)))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(ga))))
	if uint32((gb-58)&255) < 246 {
		b9 = f9
		goto ak
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(gb)+uint32(_consts[76]))))
	if gc == 0 {
		b9 = f9
		goto ak
	}
	gd = gc
	aS = ga + 1
	cG = iR
bM:
	iS = base.I64_extend_i32_u(gd) & 15
	sN = base.I64_div_s(65535-iS, int64(10))
	if sN < cG {
		goto bN
	}
	iT = cG*10 + iS
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if uint32((ge-58)&255) < 246 {
		goto bO
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ge)+uint32(_consts[76]))))
	if gf != 0 {
		gd = gf
		aS = aS + 1
		cG = iT
		goto bM
	}
bO:
	*(*int32)(unsafe.Add(a, uint32(f7))) = aS
	*(*int64)(unsafe.Add(a, uint32(f8))) = iT
	b9 = 0
ak:
	gg = b9
bP:
	if gg == 0 {
		goto bQ
	}
bR:
	Fn21514(m, l0, 8401368, 0)
	a = m.M
	pQ = m.ExcPending
	if pQ != 0 {
		goto a
	}
	C = 13
h:
	m.G0 = d + 208
	e = C
	f = c
	goto b
bs:
	if g != 200 {
		goto bS
	}
	pG = Fn21821(m, l0, b, l1)
	a = m.M
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
	e = pG
	f = c
	goto b
bq:
	b6 = m.G0
	D = b6 + -64
	m.G0 = D
	if x != 29 {
		goto bT
	}
	if g != 350 {
		goto bU
	}
	pw = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = pw
	f2 = Fn21784(m, l0, b, 8569414, b6+-48)
	a = m.M
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	if f2 != 0 {
		am = f2
		goto F
	}
	if l0 == 0 {
		goto m
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if f3 == 34 {
		goto m
	}
	py = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if py&8 == 0 {
		goto m
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if f4 != 0 {
		goto bV
	}
	pB = *(*int32)(unsafe.Add(a, _consts[74]))
	if pB <= 0 {
		goto m
	}
bW:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 9054066
	pC = *(*int32)(unsafe.Add(a, uint32(f3<<2)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(D))) = pC
	Fn21526(m, l0, 9006936, D)
	a = m.M
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
m:
	pE = 34
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(pE)
	am = 0
F:
	m.G0 = D - -64
	e = am
	f = c
	goto b
bp:
	o1 = m.G0
	l = o1 - 160
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+152)) = -1
	o2 = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if g == 213 {
		goto bX
	}
	if g != 550 {
		goto G
	}
	if x == 27 {
		goto G
	}
	Fn21514(m, l0, 8440004, 0)
	a = m.M
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	U = 78
t:
	m.G0 = l + 160
	e = U
	f = c
	goto b
bo:
	oZ = Fn21817(m, l0, b, o, g, x)
	a = m.M
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	e = oZ
	f = c
	goto b
bn:
	nM = m.G0
	h = nM - 288
	m.G0 = h
	if g != 550 {
		goto bY
	}
	if l0 == 0 {
		goto d
	}
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if oo&8 == 0 {
		goto d
	}
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if fy != 0 {
		goto bZ
	}
b0:
	Fn21517(m, l0, 8752212, 0)
	a = m.M
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
d:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1023)))
	if fz == 0 {
		goto n
	}
	cC = *(*int64)(unsafe.Add(a, uint32(l0)+2200))
	if cC <= 0 {
		goto al
	}
	cD = *(*int64)(unsafe.Add(a, uint32(l0)+512))
	if cD <= 0 {
		goto al
	}
	if fz != 2 {
		goto b1
	}
	if uint64(cC) <= uint64(cD) {
		goto n
	}
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if oC&8 == 0 {
		goto am
	}
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if fD != 0 {
		goto b2
	}
b3:
	Fn21517(m, l0, 8741637, 0)
	a = m.M
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
am:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 2
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2281)))
	oG = oF | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+2281)) = uint8(oG)
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if fE == 0 {
		goto e
	}
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if oH&8 == 0 {
		goto e
	}
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if fF != 0 {
		goto b4
	}
	oK = *(*int32)(unsafe.Add(a, _consts[74]))
	if oK <= 0 {
		goto e
	}
b5:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 9065370
	oL = *(*int32)(unsafe.Add(a, uint32(fE<<2)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(h))) = oL
	Fn21526(m, l0, 9006936, h)
	a = m.M
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
e:
	fI = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(fI)
	al = fI
H:
	m.G0 = h + 288
	e = al
	f = c
	goto b
bm:
	if uint32(g-200) < 100 {
		goto an
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eU - 1
	if eU != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = g
	Fn21514(m, l0, 8950409, c+160)
	a = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	e = 9
	f = c
	goto b
bl:
	if 100 <= uint32(g-200) {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(b)+150)))
	nt = int32(*(*uint16)(unsafe.Add(a, uint32(b)+148)))
	if uint32(nt) <= uint32(bY) {
		goto b7
	}
	nw = bY + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+150)) = uint16(nw)
	nx = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eT = nx + bY<<3
	ny = *(*int32)(unsafe.Add(a, uint32(eT)))
	nz = *(*int32)(unsafe.Add(a, uint32(b)+104))
	nA = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = nA
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = ny + nz
	nB = Fn21784(m, l0, b, 8558005, c+112)
	a = m.M
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	e = nB
	f = c
	goto b
bk:
	if g < 400 {
		goto ao
	}
	nf = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if nf != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = g
	Fn21514(m, l0, 8950379, c+96)
	a = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	e = 21
	f = c
	goto b
bj:
	if g == 250 {
		goto b8
	}
	K = 0
	Fn21812(m, l0, b, K)
	a = m.M
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	if l0 == 0 {
		e = K
		f = c
		goto b
	}
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if m8&8 == 0 {
		e = K
		f = c
		goto b
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if eO != 0 {
		goto b9
	}
	nb = *(*int32)(unsafe.Add(a, _consts[74]))
	if nb <= 0 {
		e = K
		f = c
		goto b
	}
ca:
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	nd = *(*int32)(unsafe.Add(a, uint32(nc<<2)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = nd
	Fn21526(m, l0, 9110372, c+80)
	a = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	e = K
	f = c
	goto b
bi:
	if g == 215 {
		goto cb
	}
cc:
	J = 0
	Fn21812(m, l0, b, J)
	a = m.M
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	if l0 == 0 {
		e = J
		f = c
		goto b
	}
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if mY&8 == 0 {
		e = J
		f = c
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if eN != 0 {
		goto cd
	}
	m1 = *(*int32)(unsafe.Add(a, _consts[74]))
	if m1 <= 0 {
		e = J
		f = c
		goto b
	}
ce:
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	m3 = *(*int32)(unsafe.Add(a, uint32(m2<<2)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = m3
	Fn21526(m, l0, 9110372, c+48)
	a = m.M
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	e = J
	f = c
	goto b
bh:
	l2 = m.G0
	j = l2 - 80
	m.G0 = j
	if g != 257 {
		goto k
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(b+48)))
	bP = j - -64
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = 1000
	*(*int32)(unsafe.Add(a, uint32(bP)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bP))) = 0
	aI = l3 + 4
cf:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	switch et {
	case 0, 10:
		goto P
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto ap
	default:
	}
	if et != 34 {
		goto ap
	}
	ak = aI
cg:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+1)))
	if aJ != 34 {
		goto ch
	}
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+2)))
	if l4 != 34 {
		goto ci
	}
	bQ = ak + 2
cj:
	eu = Fn22169(m, j - -64, bQ, 1)
	a = m.M
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	if eu == 0 {
		ak = bQ
		goto cg
	}
	Fn21972(m, j - -64)
	a = m.M
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	y = eu
f:
	m.G0 = j + 80
	e = y
	f = c
	goto b
bg:
	if 499 < g {
		es = c
		goto aq
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1020)))
	ax = 0
	kW = m.G0
	r = kW - 32
	m.G0 = r
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dN == ax {
		B = ax
		goto j
	}
	dO = *(*int32)(unsafe.Add(a, uint32(dN+192)))
	if dO == 0 {
		B = ax
		goto j
	}
	s = dO
ck:
	kX = *(*int32)(unsafe.Add(a, uint32(s)))
	if kX == 25521180 {
		goto cl
	}
	er = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if er != 0 {
		s = er
		goto ck
	}
	B = ax
j:
	m.G0 = r + 32
	if B == 0 {
		es = c
		goto aq
	}
	Fn21514(m, l0, 9247786, 0)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	e = B
	f = c
	goto b
bf:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if uint32(g-200) <= 99 {
		goto cm
	}
	if uint32(dL&255) <= 2 {
		goto af
	}
	e = 64
	f = c
	goto b
be:
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if kR == 2 {
		goto cn
	}
	dJ = 80
co:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dJ
	dK = Fn21784(m, l0, b, 8990735, c+16)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	if dK != 0 {
		e = dK
		f = c
		goto b
	}
	Fn21812(m, l0, b, 7)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	e = 0
	f = c
	goto b
bd:
	kN = m.G0
	aw = kN - 16
	m.G0 = aw
	if g != 230 {
		goto cp
	}
	kP = Fn21825(m, l0, b)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	dI = kP
cq:
	m.G0 = aw + 16
	e = dI
	f = c
	goto b
bc:
	j8 = m.G0
	q = j8 - 96
	m.G0 = q
	if g == 331 {
		goto cr
	}
	if uint32(g-200) <= 99 {
		goto cs
	}
	if g != 332 {
		goto ar
	}
	as = l0 + 780
	di = 34
	dj = 0
	dk = *(*int32)(unsafe.Add(a, uint32(as)))
	km = int32(*(*uint8)(unsafe.Add(a, uint32(as)+62)))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(km)+uint32(_consts[77]))))
	dm = dl & di
	dn = *(*int32)(unsafe.Add(a, uint32(dk+dm<<2)))
	if dn == dj {
		goto ct
	}
	kn = *(*int32)(unsafe.Add(a, uint32(as)+4))
	ko = *(*int32)(unsafe.Add(a, uint32(as)+8))
	bp = dm
	do = dn
	dp = dj
cu:
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(bp+kn))))
	if kp == di {
		bs = do
		goto as
	}
	bq = 0
	br = (bp + 1) & dl
	dq = *(*int32)(unsafe.Add(a, uint32(dk+br<<2)))
	if dq == bq {
		bs = bq
		goto as
	}
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(br+ko))))
	dr = dp + 1
	if uint32(dr&255) <= uint32(kq) {
		bp = br
		do = dq
		dp = dr
		goto cu
	}
	bs = bq
as:
	at = bs
cv:
	if at == 0 {
		goto cw
	}
	bt = at
cx:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if 31 < uint32(ds) {
		bt = bt + 1
		goto cx
	}
	if ds != 0 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(q)+80)) = at
	dt = Fn21784(m, l0, b, 8569336, q+80)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	if dt != 0 {
		z = dt
		goto i
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if du == 5 {
		goto u
	}
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if kt&8 == 0 {
		goto u
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if dv != 0 {
		goto cz
	}
	kw = *(*int32)(unsafe.Add(a, _consts[74]))
	if kw <= 0 {
		goto u
	}
cA:
	*(*int32)(unsafe.Add(a, uint32(q)+68)) = 9030728
	kx = *(*int32)(unsafe.Add(a, uint32(du<<2)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(q)+64)) = kx
	Fn21526(m, l0, 9006936, q - -64)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
u:
	kz = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(kz)
	z = 0
i:
	m.G0 = q + 96
	e = z
	f = c
	goto b
bb:
	jR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if jR != 0 {
		goto cB
	}
	if base.B2i32(g != 334)&base.B2i32(g != 234) == 0 {
		goto cC
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if db <= 0 {
		goto cD
	}
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if 1 < uint32(j5) {
		goto cE
	}
	j6 = Fn21823(m, l0, b, l1)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	e = j6
	f = c
	goto b
ba:
	jn = m.G0
	p = jn - 96
	m.G0 = p
	switch g - 220 {
	case 0:
		goto at
	default:
	case 10:
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	Fn21514(m, l0, 8907515, p)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	O = 8
v:
	m.G0 = p + 96
	e = O
	f = c
	goto b
at:
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if jt == 0 {
		goto au
	}
	bh = 0
	if l1 == bh {
		ad = bh
		goto I
	}
	cU = 0
	cV = *(*int32)(unsafe.Add(a, uint32(l1+cU)+192))
	if cV == cU {
		ad = bh
		goto I
	}
	bi = cV
cG:
	ju = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(ju)+4))
	bk = base.B2i32(bj&10 == 2)
	if bj&10 == 2 {
		ad = bk
		goto I
	}
	if bj&1 != 0 {
		ad = bk
		goto I
	}
	cW = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if cW != 0 {
		bi = cW
		goto cG
	}
	ad = bk
I:
	if ad != 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1019)))
	if 3 <= uint32(ar) {
		goto cH
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[78]))))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cX
	cY = 2
	jw = *(*int32)(unsafe.Add(a, uint32(ar<<(uint(cY)%32))+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(cX<<(uint(cY)%32))+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = jx
	cZ = Fn21784(m, l0, b, 8569585, p - -64)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	if cZ != 0 {
		O = cZ
		goto v
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if c0 == 2 {
		goto w
	}
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if jz&8 == 0 {
		goto w
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if c1 != 0 {
		goto cI
	}
	jC = *(*int32)(unsafe.Add(a, _consts[74]))
	if jC <= 0 {
		goto w
	}
cJ:
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = 9090847
	jD = *(*int32)(unsafe.Add(a, uint32(c0<<2)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = jD
	Fn21526(m, l0, 9006936, p+48)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
w:
	jF = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(jF)
cK:
	O = 0
	goto v
cF:
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if 2 <= uint32(jo) {
		goto cL
	}
cM:
	jq = Fn21825(m, l0, b)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	O = jq
	goto v
cL:
	bd = 0
	if l1 == bd {
		ac = bd
		goto J
	}
	cR = 0
	cS = *(*int32)(unsafe.Add(a, uint32(l1+cR)+192))
	if cS == cR {
		ac = bd
		goto J
	}
	be = cS
cN:
	jp = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(jp)+4))
	bg = base.B2i32(bf&10 == 2)
	if bf&10 == 2 {
		ac = bg
		goto J
	}
	if bf&1 != 0 {
		ac = bg
		goto J
	}
	cT = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if cT != 0 {
		be = cT
		goto cN
	}
	ac = bg
J:
	if ac == 0 {
		goto at
	}
	goto cM
au:
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if c2 != 0 {
		goto cO
	}
	c3 = 9357320
cP:
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = c3
	c4 = Fn21784(m, l0, b, 8569500, p+32)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	if c4 != 0 {
		O = c4
		goto v
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	jJ = jI & 254
	*(*uint8)(unsafe.Add(a, uint32(b)+155)) = uint8(jJ)
	if l0 == 0 {
		goto o
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if c5 == 3 {
		goto o
	}
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if jK&8 == 0 {
		goto o
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if c6 != 0 {
		goto cQ
	}
	jN = *(*int32)(unsafe.Add(a, _consts[74]))
	if jN <= 0 {
		goto o
	}
cR:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = 9060547
	jO = *(*int32)(unsafe.Add(a, uint32(c5<<2)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = jO
	Fn21526(m, l0, 9006936, p+16)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
o:
	jQ = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(jQ)
	goto cK
cH:
	*(*int32)(unsafe.Add(a, uint32(p)+80)) = ar
	Fn21514(m, l0, 8962999, p+80)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	O = 48
	goto v
cI:
	jA = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	if jA <= 0 {
		goto w
	}
	jB = *(*int32)(unsafe.Add(a, _consts[74]))
	if 0 < jB {
		goto cJ
	}
	goto w
cO:
	jG = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = jG
	goto cP
cQ:
	jL = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	if jL <= 0 {
		goto o
	}
	jM = *(*int32)(unsafe.Add(a, _consts[74]))
	if 0 < jM {
		goto cR
	}
	goto o
cB:
	e = 8
	f = c
	goto b
cC:
	bl = 0
	if l1 == bl {
		ae = bl
		goto K
	}
	c7 = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(l1+c7)+192))
	if c8 == c7 {
		ae = bl
		goto K
	}
	bm = c8
cS:
	jS = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(jS)+4))
	bo = base.B2i32(bn&10 == 2)
	if bn&10 == 2 {
		ae = bo
		goto K
	}
	if bn&1 != 0 {
		ae = bo
		goto K
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if c9 != 0 {
		bm = c9
		goto cS
	}
	ae = bo
K:
	if ae == 0 {
		goto cT
	}
cU:
	da = Fn21457(m, l0, 0, 1, c+183)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	if da != 0 {
		e = da
		f = c
		goto b
	}
	jX = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	*(*int32)(unsafe.Add(a, uint32(l1)+440)) = jX & -2049
	jY = Fn21823(m, l0, b, l1)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	e = jY
	f = c
	goto b
cV:
	e = 64
	f = c
	goto b
cT:
	jT = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	jU = Fn22129(m, l0, jT, l1, 0)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	if jU != 0 {
		goto cV
	}
	goto cU
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = db + 1
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	dc = j0 + j1
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dc
	j2 = *(*int32)(unsafe.Add(a, uint32(dc<<2)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(c))) = j2
	j3 = Fn21784(m, l0, b, 8569585, c)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	e = j3
	f = c
	goto b
cE:
	e = 64
	f = c
	goto b
av:
	z = 67
	goto i
cw:
	Fn21514(m, l0, 8840128, 0)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	goto av
ar:
	au = l0 + 780
	dw = 35
	dx = 0
	dy = *(*int32)(unsafe.Add(a, uint32(au)))
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(au)+62)))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(kA)+uint32(_consts[77]))))
	dA = dz & dw
	dB = *(*int32)(unsafe.Add(a, uint32(dy+dA<<2)))
	if dB == dx {
		goto cW
	}
	kB = *(*int32)(unsafe.Add(a, uint32(au)+4))
	kC = *(*int32)(unsafe.Add(a, uint32(au)+8))
	bu = dA
	dC = dB
	dD = dx
cX:
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(bu+kB))))
	if kD == dw {
		bx = dC
		goto aw
	}
	bv = 0
	bw = (bu + 1) & dz
	dE = *(*int32)(unsafe.Add(a, uint32(dy+bw<<2)))
	if dE == bv {
		bx = bv
		goto aw
	}
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(bw+kC))))
	dF = dD + 1
	if uint32(dF&255) <= uint32(kE) {
		bu = bw
		dC = dE
		dD = dF
		goto cX
	}
	bx = bv
aw:
	av = bx
cY:
	if av == 0 {
		goto ax
	}
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	if kF&1 != 0 {
		goto ax
	}
	by = av
cZ:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if 31 < uint32(dG) {
		by = by + 1
		goto cZ
	}
	if dG != 0 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = av
	dH = Fn21784(m, l0, b, 8580673, q+48)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	if dH != 0 {
		z = dH
		goto i
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	kJ = kI | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+155)) = uint8(kJ)
	Fn21812(m, l0, b, 3)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	z = 0
	goto i
cr:
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if j9 != 3 {
		goto ar
	}
	ka = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(ka)+28))
	if dd != 0 {
		goto c1
	}
	de = 9357320
c2:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = de
	df = Fn21784(m, l0, b, 8569344, q+16)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	if df != 0 {
		z = df
		goto i
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if dg == 4 {
		goto x
	}
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if kd&8 == 0 {
		goto x
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if dh != 0 {
		goto c3
	}
	kg = *(*int32)(unsafe.Add(a, _consts[74]))
	if kg <= 0 {
		goto x
	}
c4:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 9040686
	kh = *(*int32)(unsafe.Add(a, uint32(dg<<2)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(q))) = kh
	Fn21526(m, l0, 9006936, q)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
x:
	kj = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(kj)
	z = 0
	goto i
c1:
	kb = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	de = kb
	goto c2
c3:
	ke = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	if ke <= 0 {
		goto x
	}
	kf = *(*int32)(unsafe.Add(a, _consts[74]))
	if 0 < kf {
		goto c4
	}
	goto x
cs:
	kk = Fn21825(m, l0, b)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	z = kk
	goto i
ct:
	at = 0
	goto cv
cy:
	Fn21514(m, l0, 8455811, 0)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	z = 43
	goto i
cz:
	ku = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	if ku <= 0 {
		goto u
	}
	kv = *(*int32)(unsafe.Add(a, _consts[74]))
	if 0 < kv {
		goto cA
	}
	goto u
ax:
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = g
	Fn21514(m, l0, 8950559, q+32)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	goto av
cW:
	av = 0
	goto cY
c0:
	Fn21514(m, l0, 8885562, 0)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	z = 43
	goto i
cp:
	*(*int32)(unsafe.Add(a, uint32(aw))) = g
	Fn21514(m, l0, 8950433, aw)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	dI = 11
	goto cq
cn:
	dJ = 67
	goto co
cm:
	kU = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	if dL&255 != 2 {
		goto c5
	}
	dM = 0
c6:
	*(*int32)(unsafe.Add(a, uint32(l1)+440)) = kU&-2049 | dM
	goto af
c5:
	dM = 2048
	goto c6
aq:
	lY = Fn21824(m, l0, b)
	a = m.M
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	e = lY
	f = es
	goto b
cl:
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = s
	if l0 == 0 {
		goto y
	}
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if kY&8 == 0 {
		goto y
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if dP != 0 {
		goto c7
	}
	k1 = *(*int32)(unsafe.Add(a, _consts[81]))
	if k1 <= 0 {
		goto y
	}
c8:
	Fn21519(m, l0, s, 8450504, 0)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
y:
	dQ = 0
	Fn21449(m, l0, dQ)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if k4&2 != 0 {
		goto c9
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)+8))
	k6 = *(*int32)(unsafe.Add(a, uint32(ay)+36))
	*(*int32)(unsafe.Add(a, uint32(ay)+36)) = l0
	k7 = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+27)) = uint8(k7)
	dR = -10
da:
	dS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	k8 = int32(*(*int8)(unsafe.Add(a, uint32(s)+16)))
	cz = 0
	dT = dS + k8<<4 + 224
	sD = *(*int64)(unsafe.Add(a, uint32(dT)))
	if sD == cz {
		t = cz
		goto ay
	}
	cA = *(*int64)(unsafe.Add(a, uint32(dS)+256))
	if cA <= 0 {
		t = cz
		goto ay
	}
	k9 = Fn21760(m, l0)
	a = m.M
	iE = Fn22201(m, k9, dT)
	a = m.M
	if iE == cA {
		goto db
	}
	iF = cA - iE
dc:
	t = iF
ay:
	if t < 0 {
		goto dd
	}
	af = 2
	lb = *(*int32)(unsafe.Add(a, uint32(ay)))
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+28))
	dU = m.T0[lc].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, l0, base.B2i32(kV == 2), r+27)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	if dU != 0 {
		Q = dU
		R = af
		goto z
	}
	bz = 0
	le = int32(*(*uint8)(unsafe.Add(a, uint32(r)+27)))
	if le != 0 {
		Q = bz
		R = af
		goto z
	}
	lf = *(*int32)(unsafe.Add(a, uint32(ay)+120))
	if lf != 0 {
		goto de
	}
df:
	ei = dR + 1
	if ei != 0 {
		dR = ei
		goto da
	}
	Q = bz
	R = 0
z:
	lG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(lG)+36)) = k6
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	lI = lH&253 | R
	*(*uint8)(unsafe.Add(a, uint32(s)+17)) = uint8(lI)
	aG = Q
dg:
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iL = 0
	*(*int64)(unsafe.Add(a, uint32(ek+232))) = iL
	*(*int64)(unsafe.Add(a, uint32(ek+224))) = iL
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+27)))
	aH = r + 28
	if aH == 0 {
		goto Q
	}
	A = *(*int32)(unsafe.Add(a, uint32(aH)))
	if A == 0 {
		goto Q
	}
	el = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if el == 0 {
		bN = A
		goto az
	}
	lK = int32(*(*int8)(unsafe.Add(a, uint32(A)+16)))
	em = el + lK<<2 + 192
	bJ = *(*int32)(unsafe.Add(a, uint32(em)))
	if bJ == 0 {
		bN = A
		goto az
	}
	if bJ != A {
		goto dh
	}
	en = em
di:
	lL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(en))) = lL
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 0
	lM = *(*int32)(unsafe.Add(a, uint32(aH)))
	bM = lM
dj:
	if bM == 0 {
		goto Q
	}
	bN = bM
az:
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	S = bN
dk:
	eo = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 0
	lN = *(*int32)(unsafe.Add(a, uint32(S)))
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+12))
	m.T0[lO].(func(*base.Module, int32, int32))(m, S, l0)
	a = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	lQ = *(*int32)(unsafe.Add(a, _consts[82]))
	m.T0[lQ].(func(*base.Module, int32))(m, S)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	if eo != 0 {
		S = eo
		goto dk
	}
Q:
	if lJ&1 != 0 {
		goto dl
	}
	ep = 80
dm:
	if aG != 0 {
		goto dn
	}
	G = ep
do:
	if l0 == 0 {
		B = G
		goto j
	}
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if lS&8 == 0 {
		B = G
		goto j
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if eq != 0 {
		goto dp
	}
dq:
	bO = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if bO == 0 {
		B = G
		goto j
	}
	lU = *(*int32)(unsafe.Add(a, uint32(bO)))
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+8))
	if lV <= 0 {
		B = G
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G
	Fn21519(m, l0, bO, 8960707, r)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	B = G
	goto j
c7:
	kZ = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	if kZ <= 0 {
		goto y
	}
	k0 = *(*int32)(unsafe.Add(a, _consts[81]))
	if 0 < k0 {
		goto c8
	}
	goto y
c9:
	k5 = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+27)) = uint8(k5)
	aG = dQ
	goto dg
aA:
	Q = 28
	R = ej
	goto z
dr:
	Fn21514(m, l0, 8437600, 0)
	a = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	ej = af
	goto aA
db:
	iF = -1
	goto dc
dd:
	Fn21514(m, l0, 8437600, 0)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	ej = 2
	goto aA
de:
	dV = 0
	lg = m.G0
	E = lg - 32
	m.G0 = E
	ag = E + 4
	*(*uint16)(unsafe.Add(a, uint32(ag)+24)) = uint16(dV)
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = E + 28
	*(*int32)(unsafe.Add(a, uint32(ag))) = E + 20
	if s != 0 {
		goto ds
	}
dt:
	bA = 0
	aA = E + 4
	d2 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if d2 == bA {
		goto du
	}
	lo = *(*int32)(unsafe.Add(a, _consts[83]))
	I = m.T0[lo].(func(*base.Module, int32, int32) int32)(m, d2, 8)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	if I == 0 {
		bH = -1
		goto aB
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if d4 != 0 {
		goto dv
	}
	ai = bA
dw:
	if I == 0 {
		goto R
	}
	if ai == 0 {
		goto R
	}
	bF = I
	ea = ai
dx:
	lu = *(*int32)(unsafe.Add(a, uint32(bF)))
	if lu == -1 {
		goto dy
	}
	iI = 2147483647
	if uint64(iI) <= uint64(t) {
		goto dz
	}
	iJ = t
dA:
	if 0 < t {
		goto dB
	}
	iK = t >> 63
dC:
	aj = Fn12032(m, I, ai, base.I32_wrap_i64(iK))
	a = m.M
	if aj <= 0 {
		goto dD
	}
	aE = I
	ec = ai
dE:
	lv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if lv == -1 {
		goto aC
	}
	ed = aE + 6
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(ed))))
	if aF&12288 == 0 {
		goto aC
	}
	if aF&4096 != 0 {
		goto dF
	}
	ee = int32(uint32(aF)>>13) & 1
dG:
	lw = aF | ee
	*(*uint16)(unsafe.Add(a, uint32(ed))) = uint16(lw)
aC:
	ef = ec - 1
	if ef != 0 {
		aE = aE + 8
		ec = ef
		goto dE
	}
	bG = aj
aD:
	lz = *(*int32)(unsafe.Add(a, _consts[82]))
	m.T0[lz].(func(*base.Module, int32))(m, I)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	bH = bG
aB:
	bI = bH
dH:
	Fn21864(m, E+4)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	m.G0 = E + 32
	if bI < 0 {
		goto dI
	}
	if bI == 0 {
		goto dr
	}
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(r)+27)))
	if lE != 0 {
		Q = bz
		R = af
		goto z
	}
	goto df
ds:
	P = s
dJ:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(P)+17)))
	if dW&2 != 0 {
		az = 1
		goto aE
	}
	dX = *(*int32)(unsafe.Add(a, uint32(P)))
	if dW&1 != 0 {
		goto S
	}
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(dX)+4)))
	if lh&64 != 0 {
		goto S
	}
	dY = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if dY == 0 {
		goto S
	}
	dZ = 1
	li = int32(*(*uint8)(unsafe.Add(a, uint32(dY)+17)))
	if li&dZ == 0 {
		az = dZ
		goto aE
	}
S:
	lj = *(*int32)(unsafe.Add(a, uint32(dX)+24))
	lk = m.T0[lj].(func(*base.Module, int32, int32, int32) int32)(m, P, l0, E+4)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	az = base.B2i32(lk == 0)
aE:
	d0 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if az != 0 {
		goto dK
	}
	d1 = 0
dL:
	if d1 != 0 {
		P = d0
		goto dJ
	}
	if az == 0 {
		bI = -1
		goto dH
	}
	goto dt
dK:
	d1 = d0
	goto dL
du:
	aB = 0
	lm = m.G0
	F = lm - 16
	m.G0 = F
	if t == 0 {
		aC = aB
		goto T
	}
	if t < 0 {
		goto dM
	}
	if F == 0 {
		bB = aB
		goto aF
	}
	if t < 0 {
		bB = aB
		goto aF
	}
	if t != 0 {
		goto dN
	}
	iH = 0
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = iH
	*(*int64)(unsafe.Add(a, uint32(F))) = iH
dO:
	bB = F
aF:
	ah = 0
	d3 = Fn12034(m, ah, ah, ah, ah, bB)
	a = m.M
	if d3 == ah {
		aC = aB
		goto T
	}
	ln = *(*int32)(unsafe.Add(a, _consts[84]))
	aC = 0 - (base.B2i32(d3 != -1) | base.B2i32(ln != 27))
T:
	m.G0 = F + 16
	bH = aC
	goto aB
dM:
	*(*int32)(unsafe.Add(a, _consts[84])) = 28
	aC = -1
	goto T
dN:
	cB = 1000
	iG = base.I64_div_u_s(t, cB)
	*(*int64)(unsafe.Add(a, uint32(F))) = iG
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = (t - iG*cB) * cB
	goto dO
dv:
	lq = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	bC = lq
	aD = bA
	d5 = d4
	bD = dV
dP:
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	d6 = lr & 3
	if d6 != 0 {
		goto dQ
	}
	bE = aD
dR:
	d8 = 1
	d9 = d5 - d8
	if d9 != 0 {
		bC = bC + d8
		aD = bE
		d5 = d9
		bD = bD + 4
		goto dP
	}
	ai = bE
	goto dw
dQ:
	d7 = I + aD<<3
	*(*uint16)(unsafe.Add(a, uint32(d7)+4)) = uint16(d6)
	ls = *(*int32)(unsafe.Add(a, uint32(aA)))
	lt = *(*int32)(unsafe.Add(a, uint32(ls+bD)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = lt
	bE = aD + 1
	goto dR
dD:
	ly = *(*int32)(unsafe.Add(a, _consts[84]))
	if ly != 27 {
		goto dS
	}
	eg = 0
dT:
	if aj == -1 {
		goto dU
	}
	eh = aj
dV:
	bG = eh
	goto aD
R:
	lx = Fn22204(m, t)
	a = m.M
	bG = lx
	goto aD
dy:
	eb = ea - 1
	if eb != 0 {
		bF = bF + 8
		ea = eb
		goto dx
	}
	goto R
dz:
	iJ = iI
	goto dA
dB:
	iK = iJ
	goto dC
dF:
	ee = 3
	goto dG
dS:
	eg = aj
	goto dT
dU:
	eh = eg
	goto dV
dI:
	lC = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = lC
	Fn21514(m, l0, 8962091, r+16)
	a = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	Q = 56
	R = af
	goto z
dh:
	bK = bJ
dW:
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if bL == 0 {
		bM = A
		goto dj
	}
	if bL != A {
		bK = bL
		goto dW
	}
	en = bK + 4
	goto di
dl:
	ep = aG
	goto dm
dn:
	G = aG
	goto do
dp:
	lT = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	if lT <= 0 {
		B = G
		goto j
	}
	goto dq
k:
	if l0 == 0 {
		goto aG
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if ez == 0 {
		goto aG
	}
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if mw&8 == 0 {
		goto L
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if eA != 0 {
		goto dX
	}
	mz = *(*int32)(unsafe.Add(a, _consts[74]))
	if mz <= 0 {
		goto L
	}
dY:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 9065370
	mA = *(*int32)(unsafe.Add(a, uint32(ez<<2)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = mA
	Fn21526(m, l0, 9006936, j+16)
	a = m.M
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
L:
	mC = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(mC)
dZ:
	T = 0
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if mD&8 == T {
		y = T
		goto f
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if eB != 0 {
		goto d0
	}
	mG = *(*int32)(unsafe.Add(a, _consts[74]))
	if mG <= 0 {
		y = T
		goto f
	}
d1:
	*(*int32)(unsafe.Add(a, uint32(j))) = 9065370
	Fn21526(m, l0, 9110372, j)
	a = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	y = T
	goto f
d2:
	aK = *(*int32)(unsafe.Add(a, uint32(j - -64)))
	md = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if md != 0 {
		goto U
	}
	me = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if me == 47 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = 9020322
	ew = Fn21784(m, l0, b, 8580673, j+48)
	a = m.M
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	if ew == 0 {
		goto U
	}
	Fn21972(m, j - -64)
	a = m.M
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	y = ew
	goto f
d3:
	Fn21972(m, j - -64)
	a = m.M
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	y = 8
	goto f
aH:
	goto d3
ap:
	aI = aI + 1
	goto cf
P:
	Fn21972(m, j - -64)
	a = m.M
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	if l0 == 0 {
		goto k
	}
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if l9&8 == 0 {
		goto k
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if ev != 0 {
		goto d4
	}
d5:
	Fn21517(m, l0, 8738997, 0)
	a = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	goto k
ci:
	l7 = *(*int32)(unsafe.Add(a, uint32(j - -64)+4))
	if l7 != 0 {
		goto d2
	}
	goto P
ch:
	if aJ == 0 {
		goto P
	}
	if uint32(aJ) < 32 {
		goto aH
	}
	if aJ == 127 {
		goto aH
	}
	bQ = ak + 1
	goto cj
d4:
	ma = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	if ma <= 0 {
		goto k
	}
	goto d5
U:
	mh = *(*int32)(unsafe.Add(a, uint32(b)+96))
	mi = *(*int32)(unsafe.Add(a, _consts[82]))
	m.T0[mi].(func(*base.Module, int32))(m, mh)
	a = m.M
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK
	if l0 == 0 {
		goto V
	}
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if mk&8 == 0 {
		goto V
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if ex != 0 {
		goto d6
	}
d7:
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = aK
	Fn21517(m, l0, 9263532, j+32)
	a = m.M
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
V:
	mn = *(*int32)(unsafe.Add(a, uint32(l0)+1872))
	mo = *(*int32)(unsafe.Add(a, _consts[82]))
	m.T0[mo].(func(*base.Module, int32))(m, mn)
	a = m.M
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	mq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	mr = *(*int32)(unsafe.Add(a, _consts[85]))
	ey = m.T0[mr].(func(*base.Module, int32) int32)(m, mq)
	a = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1872)) = ey
	if ey == 0 {
		goto d8
	}
	mt = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if mt != 0 {
		goto k
	}
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if mu == 47 {
		goto k
	}
	Fn21812(m, l0, b, 10)
	a = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	y = 0
	goto f
d6:
	ml = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	if ml <= 0 {
		goto V
	}
	goto d7
d8:
	y = 27
	goto f
aG:
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(bR)
	if l0 == bR {
		y = bR
		goto f
	}
	goto dZ
dX:
	mx = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	if mx <= 0 {
		goto L
	}
	my = *(*int32)(unsafe.Add(a, _consts[74]))
	if 0 < my {
		goto dY
	}
	goto L
d0:
	mE = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	if mE <= 0 {
		y = T
		goto f
	}
	mF = *(*int32)(unsafe.Add(a, _consts[74]))
	if 0 < mF {
		goto d1
	}
	y = T
	goto f
cb:
	mI = *(*int32)(unsafe.Add(a, uint32(b+48)))
	bS = mI + 4
d9:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	bT = bS + 1
	if eC == 32 {
		bS = bT
		goto d9
	}
	eD = eC
	aL = 0
ea:
	eE = 32
	if (eD|eE)&255 != eE {
		goto eb
	}
	H = Fn22180(m, bT-1, aL)
	a = m.M
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	if H == 0 {
		goto ec
	}
	bU = 9210579
	if H == 0 {
		goto ed
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if eF != 0 {
		goto ee
	}
	eK = bU
ef:
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	bX = base.B2i32(mO == 0)
aI:
	if bX != 0 {
		goto eg
	}
	mU = *(*int32)(unsafe.Add(a, uint32(b)+120))
	mV = *(*int32)(unsafe.Add(a, _consts[82]))
	m.T0[mV].(func(*base.Module, int32))(m, mU)
	a = m.M
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	goto cc
eb:
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(aL+bT))))
	eD = mJ
	aL = aL + 1
	goto ea
ec:
	e = 27
	f = c
	goto b
ed:
	bX = base.B2i32(H|bU == 0)
	goto aI
ee:
	bV = H + 1
	bW = bU
	eG = eF
eh:
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+uint32(_consts[86]))))
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(mM)+uint32(_consts[86]))))
	if mL != mN {
		goto ei
	}
	eH = 1
	eI = bW + eH
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if eJ != 0 {
		bV = bV + eH
		bW = eI
		eG = eJ
		goto eh
	}
	eK = eI
	goto ef
ei:
	bX = 0
	goto aI
eg:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 9207481
	eL = Fn21784(m, l0, b, 8580673, c - -64)
	a = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, _consts[82]))
	if eL != 0 {
		goto ej
	}
	mR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	m.T0[eM].(func(*base.Module, int32))(m, mR)
	a = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	Fn21812(m, l0, b, 11)
	a = m.M
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	e = 0
	f = c
	goto b
ej:
	m.T0[eM].(func(*base.Module, int32))(m, H)
	a = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	e = eL
	f = c
	goto b
cd:
	mZ = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	if mZ <= 0 {
		e = J
		f = c
		goto b
	}
	m0 = *(*int32)(unsafe.Add(a, _consts[74]))
	if 0 < m0 {
		goto ce
	}
	e = J
	f = c
	goto b
b8:
	m5 = Fn21824(m, l0, b)
	a = m.M
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	e = 0
	f = c
	goto b
b9:
	m9 = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	if m9 <= 0 {
		e = K
		f = c
		goto b
	}
	na = *(*int32)(unsafe.Add(a, _consts[74]))
	if 0 < na {
		goto ca
	}
	e = K
	f = c
	goto b
ao:
	nh = Fn21794(m, l0, b, o, 0, x)
	a = m.M
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	e = nh
	f = c
	goto b
b6:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1017)))
	if eP == 0 {
		goto W
	}
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+150)))
	if eQ == 0 {
		goto W
	}
	nj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if nj != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = base.B2i32(eP == 2)
	nk = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eR = nk + eQ<<3
	nl = *(*int32)(unsafe.Add(a, uint32(eR-8)))
	nm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	nn = *(*int32)(unsafe.Add(a, uint32(eR-4)))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = nn
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = nl + nm
	eS = Fn21784(m, l0, b, 8558014, c+128)
	a = m.M
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	if eS != 0 {
		e = eS
		f = c
		goto b
	}
	Fn21812(m, l0, b, 18)
	a = m.M
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	e = 0
	f = c
	goto b
W:
	Fn21514(m, l0, 8395861, 0)
	a = m.M
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	ns = nr | 16
	*(*uint8)(unsafe.Add(a, uint32(b)+155)) = uint8(ns)
	e = 9
	f = c
	goto b
b7:
	nu = Fn21811(m, l0, b, o)
	a = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	e = nu
	f = c
	goto b
an:
	Fn21812(m, l0, b, 17)
	a = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	nF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	nG = int32(*(*uint16)(unsafe.Add(a, uint32(b)+150)))
	eV = nF + nG<<3
	nH = *(*int32)(unsafe.Add(a, uint32(eV-8)))
	nI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	nJ = *(*int32)(unsafe.Add(a, uint32(eV-4)))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = nJ
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = nH + nI
	nK = Fn21784(m, l0, b, 8558005, c+144)
	a = m.M
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	e = nK
	f = c
	goto b
bY:
	if g == 213 {
		goto ek
	}
	if l0 == 0 {
		goto d
	}
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ol&8 == 0 {
		goto d
	}
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if fx != 0 {
		goto el
	}
em:
	Fn21517(m, l0, 8494442, 0)
	a = m.M
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	goto d
ek:
	u = *(*int32)(unsafe.Add(a, uint32(b+48)))
	eW = u + 4
	nN = Fn28022(m, eW)
	a = m.M
	if uint32(nN) < 14 {
		k = n
		goto c
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	if 9 < uint32((eX-48)&255) {
		k = n
		goto c
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(u)+5)))
	if 9 < uint32((eY-48)&255) {
		k = n
		goto c
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+6)))
	if 9 < uint32((eZ-48)&255) {
		k = n
		goto c
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+7)))
	if 9 < uint32((e0-48)&255) {
		k = n
		goto c
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if 9 < uint32((e1-48)&255) {
		k = n
		goto c
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if 9 < uint32((e2-48)&255) {
		k = n
		goto c
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+10)))
	if 9 < uint32((e3-48)&255) {
		k = n
		goto c
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+11)))
	if 9 < uint32((e4-48)&255) {
		k = n
		goto c
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+12)))
	if 9 < uint32((e5-48)&255) {
		k = n
		goto c
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+13)))
	if 9 < uint32((e6-48)&255) {
		k = n
		goto c
	}
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(eY)+uint32(_consts[76]))))
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(eX)+uint32(_consts[76]))))
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(e0)+uint32(_consts[76]))))
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(eZ)+uint32(_consts[76]))))
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(e2)+uint32(_consts[76]))))
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(e1)+uint32(_consts[76]))))
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(e4)+uint32(_consts[76]))))
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(e3)+uint32(_consts[76]))))
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(e6)+uint32(_consts[76]))))
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(e5)+uint32(_consts[76]))))
	e7 = u + 14
	e8 = 1
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(e7))))
	if 9 < uint32((e9-48)&255) {
		bZ = e8
		goto aJ
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e7)+1)))
	if 9 < uint32((fa-48)&255) {
		bZ = e8
		goto aJ
	}
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(e9)+uint32(_consts[76]))))
	fb = 15
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(fa)+uint32(_consts[76]))))
	*(*int32)(unsafe.Add(a, uint32(h+284))) = nY&fb*10 + nZ&fb
	bZ = 0
aJ:
	if bZ != 0 {
		k = n
		goto c
	}
	fc = u + 16
	fd = 1
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(fc))))
	if 9 < uint32((fe-48)&255) {
		b0 = fd
		goto aK
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(fc)+1)))
	if 9 < uint32((ff-48)&255) {
		b0 = fd
		goto aK
	}
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(fe)+uint32(_consts[76]))))
	fg = 15
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(ff)+uint32(_consts[76]))))
	*(*int32)(unsafe.Add(a, uint32(h+280))) = n0&fg*10 + n1&fg
	b0 = 0
aK:
	if b0 != 0 {
		k = n
		goto c
	}
	fh = 15
	fi = nT&fh*10 + nS&fh
	if 12 < uint32(fi) {
		k = n
		goto c
	}
	fj = 15
	fk = nV&fj*10 + nU&fj
	if 31 < uint32(fk) {
		k = n
		goto c
	}
	fl = 15
	fm = nX&fl*10 + nW&fl
	if 23 < uint32(fm) {
		k = n
		goto c
	}
	fn = *(*int32)(unsafe.Add(a, uint32(h)+284))
	if 59 < fn {
		k = n
		goto c
	}
	fo = *(*int32)(unsafe.Add(a, uint32(h)+280))
	if 60 < fo {
		k = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h+80))) = fn
	*(*int32)(unsafe.Add(a, uint32(h+84))) = fo
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = fi
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = fk
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = fm
	aM = 15
	fp = 10
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = (nP&aM*fp+nO&aM)*100 + nQ&aM + nR&aM*fp
	n2 = Fn21683(m, h+144, 24, 9026368, h - -64)
	a = m.M
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
	n4 = Fn21750(m, h+144, l0+2200)
	a = m.M
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	k = base.B2i32(n4 == 0)
c:
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if n6&1 == 0 {
		goto d
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n7 == 0 {
		goto d
	}
	fq = 0
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1030)))
	if base.B2i32(k == fq)|base.B2i32(n8&1 == fq) != 0 {
		goto d
	}
	sE = *(*int64)(unsafe.Add(a, uint32(l0)+2200))
	n9 = m.G0
	fr = 16
	aN = n9 - fr
	m.G0 = aN
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = sE
	oa = Fn27850(m, aN+8, h+96)
	a = m.M
	m.G0 = aN + fr
	if oa != 0 {
		goto en
	}
	b1 = 43
eo:
	if b1 != 0 {
		al = b1
		goto H
	}
	ob = *(*int32)(unsafe.Add(a, uint32(h)+104))
	*(*int32)(unsafe.Add(a, uint32(h+48))) = ob
	sF = *(*int64)(unsafe.Add(a, uint32(h)+96))
	*(*int64)(unsafe.Add(a, uint32(h+52))) = base.I64_rotl(sF, int64(32))
	oc = *(*int32)(unsafe.Add(a, uint32(h)+108))
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = oc
	od = *(*int32)(unsafe.Add(a, uint32(h)+116))
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = od + 1900
	oe = *(*int32)(unsafe.Add(a, uint32(h)+112))
	of = *(*int32)(unsafe.Add(a, uint32(oe<<2)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = of
	fs = *(*int32)(unsafe.Add(a, uint32(h)+120))
	if fs != 0 {
		goto ep
	}
	ft = 6
eq:
	og = *(*int32)(unsafe.Add(a, uint32(ft<<2)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = og
	fu = h + 144
	oh = Fn21683(m, fu, 128, 9351859, h+32)
	a = m.M
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = fv | 8388608
	fw = Fn21886(m, l0, 4, fu, oh)
	a = m.M
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	ok = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = ok&-8388609 | fv&8388608
	if fw == 0 {
		goto d
	}
	al = fw
	goto H
en:
	b1 = 0
	goto eo
ep:
	ft = fs - 1
	goto eq
el:
	om = *(*int32)(unsafe.Add(a, uint32(fx)+4))
	if om <= 0 {
		goto d
	}
	goto em
bZ:
	op = *(*int32)(unsafe.Add(a, uint32(fy)+4))
	if op <= 0 {
		goto d
	}
	goto b0
n:
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if oQ&1 == 0 {
		goto X
	}
	oR = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if oR == 0 {
		goto X
	}
	oS = int32(*(*int8)(unsafe.Add(a, uint32(b)+116)))
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2077)))
	if oT&32 != 0 {
		goto er
	}
	fH = 73
es:
	if oS == fH {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 1
	oU = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	oV = Fn21801(m, l0, b, o, int32(uint32(oU&8192)>>13), 20)
	a = m.M
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	al = oV
	goto H
al:
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if oN&8 == 0 {
		goto n
	}
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if fG != 0 {
		goto et
	}
eu:
	Fn21517(m, l0, 8644433, 0)
	a = m.M
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
	goto n
b1:
	if uint64(cD) < uint64(cC) {
		goto n
	}
	or = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if or&8 == 0 {
		goto aL
	}
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if fA != 0 {
		goto ev
	}
ew:
	Fn21517(m, l0, 8741596, 0)
	a = m.M
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 2
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2281)))
	ov = ou | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+2281)) = uint8(ov)
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if fB == 0 {
		goto e
	}
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ow&8 == 0 {
		goto e
	}
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if fC != 0 {
		goto ex
	}
	oz = *(*int32)(unsafe.Add(a, _consts[74]))
	if oz <= 0 {
		goto e
	}
ey:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 9065370
	oA = *(*int32)(unsafe.Add(a, uint32(fB<<2)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = oA
	Fn21526(m, l0, 9006936, h+16)
	a = m.M
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	goto e
ev:
	os = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	if os <= 0 {
		goto aL
	}
	goto ew
ex:
	ox = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	if ox <= 0 {
		goto e
	}
	oy = *(*int32)(unsafe.Add(a, _consts[74]))
	if 0 < oy {
		goto ey
	}
	goto e
b2:
	oD = *(*int32)(unsafe.Add(a, uint32(fD)+4))
	if oD <= 0 {
		goto am
	}
	goto b3
b4:
	oI = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	if oI <= 0 {
		goto e
	}
	oJ = *(*int32)(unsafe.Add(a, _consts[74]))
	if oJ <= 0 {
		goto e
	}
	goto b5
et:
	oO = *(*int32)(unsafe.Add(a, uint32(fG)+4))
	if oO <= 0 {
		goto n
	}
	goto eu
X:
	oX = Fn21816(m, l0, b, o)
	a = m.M
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	al = oX
	goto H
er:
	fH = 65
	goto es
G:
	switch x - 25 {
	case 0:
		goto ez
	case 1:
		goto eA
	case 2:
		goto eB
	default:
		U = 0
		goto t
	}
bX:
	fJ = 4
	aO = o2 + fJ
	o3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	b2 = Fn28008(m, aO, 13, o3-fJ)
	a = m.M
	if b2 != 0 {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aO
M:
	fN = l + 16
	fO = l + 152
	iM = 0
	*(*int64)(unsafe.Add(a, uint32(fO))) = iM
	fP = 8
	fQ = *(*int32)(unsafe.Add(a, uint32(fN)))
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(fQ))))
	if uint32((fR-58)&255) < 246 {
		b5 = fP
		goto aM
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(fR)+uint32(_consts[76]))))
	if fS == 0 {
		b5 = fP
		goto aM
	}
	fT = fS
	aQ = fQ + 1
	cE = iM
eD:
	iN = base.I64_extend_i32_u(fT) & 15
	sG = base.I64_div_s(9223372036854775807-iN, int64(10))
	if sG < cE {
		goto eE
	}
	iO = cE*10 + iN
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if uint32((fU-58)&255) < 246 {
		goto eF
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(fU)+uint32(_consts[76]))))
	if fV != 0 {
		fT = fV
		aQ = aQ + 1
		cE = iO
		goto eD
	}
eF:
	*(*int32)(unsafe.Add(a, uint32(fN))) = aQ
	*(*int64)(unsafe.Add(a, uint32(fO))) = iO
	b5 = 0
aM:
	fW = b5
eG:
	if fW == 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(l)+152)) = -1
	goto G
eC:
	b3 = b2 - 1
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = b3
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if o4 == 10 {
		goto eH
	}
	b4 = b3
eI:
	if uint32(b4) <= uint32(aO) {
		goto M
	}
	fL = b4 - 1
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(fL))))
	if 9 < uint32((o5-48)&255) {
		goto M
	}
	aP = fL
eJ:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aP
	if uint32(aP) <= uint32(aO) {
		goto M
	}
	fM = aP - 1
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(fM))))
	if uint32((o6-48)&255) < 10 {
		aP = fM
		goto eJ
	}
	goto M
eH:
	fK = b2 - 2
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = fK
	b4 = fK
	goto eI
eE:
	fW = 7
	goto eG
eB:
	sJ = *(*int64)(unsafe.Add(a, uint32(l)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+1880)) = sJ
	po = Fn21814(m, l0, b, o, 1)
	a = m.M
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	U = po
	goto t
eA:
	iQ = *(*int64)(unsafe.Add(a, uint32(l)+152))
	if 0 <= iQ {
		goto eK
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+1192)) = 0
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	pl = pk & -5
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(pl)
eL:
	sI = *(*int64)(unsafe.Add(a, uint32(l)+152))
	pm = Fn21813(m, l0, b, o, sI)
	a = m.M
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	U = pm
	goto t
ez:
	iP = *(*int64)(unsafe.Add(a, uint32(l)+152))
	if iP != -1 {
		goto eM
	}
	cF = -1
eN:
	if 0 <= cF {
		goto eO
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+1192)) = 0
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	pf = pe & -5
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(pf)
eP:
	pg = Fn21819(m, l0, b, o)
	a = m.M
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	U = pg
	goto t
eM:
	*(*int64)(unsafe.Add(a, uint32(l))) = iP
	o8 = Fn21683(m, l+16, 128, 9351626, l)
	a = m.M
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	fX = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = fX | 8388608
	fY = Fn21886(m, l0, 4, l+16, o8)
	a = m.M
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	pb = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = pb&-8388609 | fX&8388608
	if fY != 0 {
		U = fY
		goto t
	}
	sH = *(*int64)(unsafe.Add(a, uint32(l)+152))
	cF = sH
	goto eN
eO:
	*(*int64)(unsafe.Add(a, uint32(l0)+1192)) = cF
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	pd = pc | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(pd)
	goto eP
eK:
	*(*int64)(unsafe.Add(a, uint32(l0)+1192)) = iQ
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	pj = pi | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(pj)
	goto eL
bT:
	if g == 350 {
		goto eQ
	}
eR:
	pt = Fn21818(m, l0, b, o)
	a = m.M
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	am = pt
	goto F
eQ:
	sK = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(D)+48)) = sK
	sL = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(D)+40)) = sL
	sM = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(D)+32)) = sM
	fZ = b6 + -32
	pq = Fn28022(m, fZ)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = f0 | 8388608
	f1 = Fn21886(m, l0, 4, fZ, pq)
	a = m.M
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
	ps = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = ps&-8388609 | f0&8388608
	if f1 != 0 {
		am = f1
		goto F
	}
	goto eR
bU:
	Fn21514(m, l0, 9021256, 0)
	a = m.M
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	am = 31
	goto F
bV:
	pz = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	if pz <= 0 {
		goto m
	}
	pA = *(*int32)(unsafe.Add(a, _consts[74]))
	if 0 < pA {
		goto bW
	}
	goto m
bS:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = g
	Fn21514(m, l0, 8950527, c+176)
	a = m.M
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	e = 84
	f = c
	goto b
aN:
	Fn21514(m, l0, 8655155, 0)
	a = m.M
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	C = 15
	goto h
aO:
	cr = v + 20
	Fn21754(m, cr)
	a = m.M
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	qE = *(*int32)(unsafe.Add(a, uint32(v)+36))
	hz = Fn21751(m, l0, qE, cp, cq&65535, cr)
	a = m.M
	qF = m.ExcPending
	if qF != 0 {
		goto a
	}
	if hz != 0 {
		N = hz
		goto p
	}
	qG = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if qG != 0 {
		goto eS
	}
eT:
	hD = 1
	qL = *(*int32)(unsafe.Add(a, uint32(v)+440))
	an = Fn21454(m, l0, v, hD, int32(uint32(qL)>>11)&hD)
	a = m.M
	qM = m.ExcPending
	if qM != 0 {
		goto a
	}
	if an != 0 {
		goto eU
	}
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if qQ&8 == 0 {
		goto aP
	}
	hE = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if hE != 0 {
		goto eV
	}
eW:
	hF = *(*int32)(unsafe.Add(a, uint32(cr)))
	qS = *(*int32)(unsafe.Add(a, uint32(hF)+4))
	qT = int32(*(*uint16)(unsafe.Add(a, uint32(hF)+20)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = qT
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = qS
	Fn21517(m, l0, 8955008, d+16)
	a = m.M
	qU = m.ExcPending
	if qU != 0 {
		goto a
	}
aP:
	qV = *(*int32)(unsafe.Add(a, uint32(v)+440))
	*(*int32)(unsafe.Add(a, uint32(v)+440)) = qV | 64
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if hG == 0 {
		goto A
	}
	qW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if qW&8 == 0 {
		goto A
	}
	hH = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if hH != 0 {
		goto eX
	}
	qZ = *(*int32)(unsafe.Add(a, _consts[74]))
	if qZ <= 0 {
		goto A
	}
eY:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 9065370
	q0 = *(*int32)(unsafe.Add(a, uint32(hG<<2)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(d))) = q0
	Fn21526(m, l0, 9006936, d)
	a = m.M
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
A:
	hI = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(hI)
	N = hI
p:
	q2 = *(*int32)(unsafe.Add(a, _consts[82]))
	m.T0[q2].(func(*base.Module, int32))(m, cp)
	a = m.M
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	C = N
	goto h
aj:
	if g != 227 {
		goto aQ
	}
	if b8 != 1 {
		goto aQ
	}
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if p8 == 0 {
		goto aR
	}
	aV = b7
eZ:
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = aV
	gl = d + 100
	gm = d + 104
	iU = 0
	*(*int64)(unsafe.Add(a, uint32(gm))) = iU
	gn = 8
	gp = *(*int32)(unsafe.Add(a, uint32(gl)))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(gp))))
	if uint32((gq-58)&255) < 246 {
		cf = gn
		goto aS
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(gq)+uint32(_consts[76]))))
	if gr == 0 {
		cf = gn
		goto aS
	}
	gs = gr
	aW = gp + 1
	cH = iU
e0:
	iV = base.I64_extend_i32_u(gs) & 15
	sP = base.I64_div_s(255-iV, int64(10))
	if sP < cH {
		goto e1
	}
	iW = cH*10 + iV
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if uint32((gt-58)&255) < 246 {
		goto e2
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(gt)+uint32(_consts[76]))))
	if gu != 0 {
		gs = gu
		aW = aW + 1
		cH = iW
		goto e0
	}
e2:
	*(*int32)(unsafe.Add(a, uint32(gl))) = aW
	*(*int64)(unsafe.Add(a, uint32(gm))) = iW
	cf = 0
aS:
	gv = cf
e3:
	if gv != 0 {
		goto g
	}
	gw = *(*int32)(unsafe.Add(a, uint32(d)+100))
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(gw))))
	if p9 != 44 {
		goto g
	}
	sQ = *(*int64)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = gw + 1
	gx = d + 100
	gy = d + 104
	iX = 0
	*(*int64)(unsafe.Add(a, uint32(gy))) = iX
	gz = 8
	gA = *(*int32)(unsafe.Add(a, uint32(gx)))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(gA))))
	if uint32((gB-58)&255) < 246 {
		cg = gz
		goto aT
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(gB)+uint32(_consts[76]))))
	if gC == 0 {
		cg = gz
		goto aT
	}
	gD = gC
	aX = gA + 1
	cI = iX
e4:
	iY = base.I64_extend_i32_u(gD) & 15
	sR = base.I64_div_s(255-iY, int64(10))
	if sR < cI {
		goto e5
	}
	iZ = cI*10 + iY
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if uint32((gE-58)&255) < 246 {
		goto e6
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(gE)+uint32(_consts[76]))))
	if gF != 0 {
		gD = gF
		aX = aX + 1
		cI = iZ
		goto e4
	}
e6:
	*(*int32)(unsafe.Add(a, uint32(gx))) = aX
	*(*int64)(unsafe.Add(a, uint32(gy))) = iZ
	cg = 0
aT:
	gG = cg
e7:
	if gG != 0 {
		goto g
	}
	gH = *(*int32)(unsafe.Add(a, uint32(d)+100))
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(gH))))
	if qa != 44 {
		goto g
	}
	sS = *(*int64)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = gH + 1
	gI = d + 100
	gJ = d + 104
	i0 = 0
	*(*int64)(unsafe.Add(a, uint32(gJ))) = i0
	gK = 8
	gL = *(*int32)(unsafe.Add(a, uint32(gI)))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(gL))))
	if uint32((gM-58)&255) < 246 {
		ch = gK
		goto aU
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(gM)+uint32(_consts[76]))))
	if gN == 0 {
		ch = gK
		goto aU
	}
	gO = gN
	aY = gL + 1
	cJ = i0
e8:
	i1 = base.I64_extend_i32_u(gO) & 15
	sT = base.I64_div_s(255-i1, int64(10))
	if sT < cJ {
		goto e9
	}
	i2 = cJ*10 + i1
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if uint32((gP-58)&255) < 246 {
		goto fa
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(gP)+uint32(_consts[76]))))
	if gQ != 0 {
		gO = gQ
		aY = aY + 1
		cJ = i2
		goto e8
	}
fa:
	*(*int32)(unsafe.Add(a, uint32(gI))) = aY
	*(*int64)(unsafe.Add(a, uint32(gJ))) = i2
	ch = 0
aU:
	gR = ch
fb:
	if gR != 0 {
		goto g
	}
	gS = *(*int32)(unsafe.Add(a, uint32(d)+100))
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(gS))))
	if qb != 44 {
		goto g
	}
	sU = *(*int64)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = gS + 1
	gT = d + 100
	gU = d + 104
	i3 = 0
	*(*int64)(unsafe.Add(a, uint32(gU))) = i3
	gV = 8
	gW = *(*int32)(unsafe.Add(a, uint32(gT)))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(gW))))
	if uint32((gX-58)&255) < 246 {
		ci = gV
		goto aV
	}
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(gX)+uint32(_consts[76]))))
	if gY == 0 {
		ci = gV
		goto aV
	}
	gZ = gY
	aZ = gW + 1
	cK = i3
fc:
	i4 = base.I64_extend_i32_u(gZ) & 15
	sV = base.I64_div_s(255-i4, int64(10))
	if sV < cK {
		goto fd
	}
	i5 = cK*10 + i4
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if uint32((g0-58)&255) < 246 {
		goto fe
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(g0)+uint32(_consts[76]))))
	if g1 != 0 {
		gZ = g1
		aZ = aZ + 1
		cK = i5
		goto fc
	}
fe:
	*(*int32)(unsafe.Add(a, uint32(gT))) = aZ
	*(*int64)(unsafe.Add(a, uint32(gU))) = i5
	ci = 0
aV:
	g2 = ci
ff:
	if g2 != 0 {
		goto g
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(d)+100))
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(g3))))
	if qc != 44 {
		goto g
	}
	sW = *(*int64)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = g3 + 1
	g4 = d + 100
	g5 = d + 104
	i6 = 0
	*(*int64)(unsafe.Add(a, uint32(g5))) = i6
	g6 = 8
	g7 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(g7))))
	if uint32((g8-58)&255) < 246 {
		cj = g6
		goto aW
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(g8)+uint32(_consts[76]))))
	if g9 == 0 {
		cj = g6
		goto aW
	}
	ha = g9
	a0 = g7 + 1
	cL = i6
fg:
	i7 = base.I64_extend_i32_u(ha) & 15
	sX = base.I64_div_s(255-i7, int64(10))
	if sX < cL {
		goto fh
	}
	i8 = cL*10 + i7
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if uint32((hb-58)&255) < 246 {
		goto fi
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(hb)+uint32(_consts[76]))))
	if hc != 0 {
		ha = hc
		a0 = a0 + 1
		cL = i8
		goto fg
	}
fi:
	*(*int32)(unsafe.Add(a, uint32(g4))) = a0
	*(*int64)(unsafe.Add(a, uint32(g5))) = i8
	cj = 0
aW:
	hd = cj
fj:
	if hd != 0 {
		goto g
	}
	he = *(*int32)(unsafe.Add(a, uint32(d)+100))
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(he))))
	if qd != 44 {
		goto g
	}
	sY = *(*int64)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = he + 1
	hf = d + 100
	hg = d + 104
	i9 = 0
	*(*int64)(unsafe.Add(a, uint32(hg))) = i9
	hh = 8
	hi = *(*int32)(unsafe.Add(a, uint32(hf)))
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(hi))))
	if uint32((hj-58)&255) < 246 {
		ck = hh
		goto aX
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(hj)+uint32(_consts[76]))))
	if hk == 0 {
		ck = hh
		goto aX
	}
	hl = hk
	a1 = hi + 1
	cM = i9
fk:
	ja = base.I64_extend_i32_u(hl) & 15
	sZ = base.I64_div_s(255-ja, int64(10))
	if sZ < cM {
		goto fl
	}
	jb = cM*10 + ja
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if uint32((hm-58)&255) < 246 {
		goto fm
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(hm)+uint32(_consts[76]))))
	if hn != 0 {
		hl = hn
		a1 = a1 + 1
		cM = jb
		goto fk
	}
fm:
	*(*int32)(unsafe.Add(a, uint32(hf))) = a1
	*(*int64)(unsafe.Add(a, uint32(hg))) = jb
	ck = 0
aX:
	ho = ck
fn:
	if ho == 0 {
		goto fo
	}
g:
	hp = aV + 1
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(hp))))
	if qe != 0 {
		aV = hp
		goto eZ
	}
aR:
	Fn21514(m, l0, 8799332, 0)
	a = m.M
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
	C = 14
	goto h
s:
	Fn21514(m, l0, 8401402, 0)
	a = m.M
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
	C = 13
	goto h
bK:
	L = f6
	goto bL
fp:
	sO = *(*int64)(unsafe.Add(a, uint32(d)+104))
	pR = m.G0
	V = pR - 112
	m.G0 = V
	gh = d + 100
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ca = 0
	if aT == ca {
		aU = ca
		goto Y
	}
	gi = *(*int32)(unsafe.Add(a, uint32(aT)+192))
	if gi == 0 {
		aU = ca
		goto Y
	}
	cb = gi
fq:
	pS = *(*int32)(unsafe.Add(a, uint32(cb)))
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(pS)+4)))
	cc = int32(uint32(pT&8) >> 3)
	if cc != 0 {
		aU = cc
		goto Y
	}
	gj = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	if gj != 0 {
		cb = gj
		goto fq
	}
	aU = cc
Y:
	if aU != 0 {
		goto fr
	}
	pZ = Fn21382(m, l0, aT, V+13, V+14)
	a = m.M
	p0 = m.ExcPending
	if p0 != 0 {
		goto a
	}
	if pZ != 0 {
		goto aY
	}
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+14)))
	if p1 == 0 {
		goto aY
	}
	p2 = *(*int32)(unsafe.Add(a, _consts[85]))
	p3 = m.T0[p2].(func(*base.Module, int32) int32)(m, V+14)
	a = m.M
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	cd = p3
fs:
	*(*int32)(unsafe.Add(a, uint32(gh))) = cd
	if cd != 0 {
		goto ft
	}
	gk = 27
fu:
	ce = gk
fv:
	m.G0 = V + 112
	if ce != 0 {
		C = ce
		goto h
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(d)+100))
	cp = p6
	cq = base.I32_wrap_i64(sO)
	goto aO
bN:
	gg = 7
	goto bP
bQ:
	pO = *(*int32)(unsafe.Add(a, uint32(d)+96))
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(pO))))
	if pP == aR {
		goto fp
	}
	goto bR
aY:
	Fn21514(m, l0, 8655155, 0)
	a = m.M
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(gh))) = 0
	ce = 15
	goto fv
fr:
	pU = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	pV = *(*int32)(unsafe.Add(a, uint32(pU)+4))
	pW = *(*int32)(unsafe.Add(a, _consts[85]))
	pX = m.T0[pW].(func(*base.Module, int32) int32)(m, pV)
	a = m.M
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	cd = pX
	goto fs
ft:
	gk = 0
	goto fu
aZ:
	cp = hy
	cq = base.I32_wrap_i64(sY)<<8 + qh
	goto aO
aQ:
	if b8 == 0 {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = g
	Fn21514(m, l0, 8950463, d+80)
	a = m.M
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	C = 13
	goto h
fx:
	qh = int32(*(*uint16)(unsafe.Add(a, uint32(d)+104)))
	hq = base.I32_wrap_i64(sW)
	hr = base.I32_wrap_i64(sU)
	hs = base.I32_wrap_i64(sS)
	ht = base.I32_wrap_i64(sQ)
	hu = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	if hu&131072 != 0 {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = hq
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = hr
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = hs
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ht
	co = Fn21687(m, 8431332, d+32)
	a = m.M
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = co
	if co != 0 {
		hy = co
		goto aZ
	}
	C = 27
	goto h
fo:
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if qf != 0 {
		goto fx
	}
	goto aR
e1:
	gv = 7
	goto e3
e5:
	gG = 7
	goto e7
e9:
	gR = 7
	goto fb
fd:
	g2 = 7
	goto ff
fh:
	hd = 7
	goto fj
fl:
	ho = 7
	goto fn
fy:
	if hu&134217728 == 0 {
		goto a0
	}
	hv = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if hv != 0 {
		goto fz
	}
fA:
	qj = *(*int32)(unsafe.Add(a, uint32(v)+12))
	qk = *(*int32)(unsafe.Add(a, uint32(qj)+4))
	*(*int32)(unsafe.Add(a, uint32(d - -64))) = qk
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = hq
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = hr
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = hs
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ht
	Fn21517(m, l0, 8940778, d+48)
	a = m.M
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
a0:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cl = 0
	if a2 == cl {
		a3 = cl
		goto Z
	}
	hw = *(*int32)(unsafe.Add(a, uint32(a2)+192))
	if hw == 0 {
		a3 = cl
		goto Z
	}
	cm = hw
fB:
	qm = *(*int32)(unsafe.Add(a, uint32(cm)))
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(qm)+4)))
	cn = int32(uint32(qn&8) >> 3)
	if cn != 0 {
		a3 = cn
		goto Z
	}
	hx = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	if hx != 0 {
		cm = hx
		goto fB
	}
	a3 = cn
Z:
	if a3 != 0 {
		goto fC
	}
	qt = Fn21382(m, l0, a2, d+96, d+104)
	a = m.M
	qu = m.ExcPending
	if qu != 0 {
		goto a
	}
	if qt != 0 {
		goto aN
	}
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+104)))
	if qv == 0 {
		goto aN
	}
	qw = *(*int32)(unsafe.Add(a, _consts[85]))
	qx = m.T0[qw].(func(*base.Module, int32) int32)(m, d+104)
	a = m.M
	qy = m.ExcPending
	if qy != 0 {
		goto a
	}
	a4 = qx
fD:
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = a4
	if a4 != 0 {
		hy = a4
		goto aZ
	}
	C = 27
	goto h
fz:
	qi = *(*int32)(unsafe.Add(a, uint32(hv)+4))
	if qi <= 0 {
		goto a0
	}
	goto fA
fC:
	qo = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	qp = *(*int32)(unsafe.Add(a, uint32(qo)+4))
	qq = *(*int32)(unsafe.Add(a, _consts[85]))
	qr = m.T0[qq].(func(*base.Module, int32) int32)(m, qp)
	a = m.M
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	a4 = qr
	goto fD
fw:
	qA = Fn21798(m, l0, b, v)
	a = m.M
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	C = qA
	goto h
eS:
	hA = v + 24
	Fn21754(m, hA)
	a = m.M
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	hB = *(*int32)(unsafe.Add(a, uint32(v)+16))
	qI = *(*int32)(unsafe.Add(a, uint32(hB)))
	qJ = *(*int32)(unsafe.Add(a, uint32(hB)+4))
	hC = Fn21751(m, l0, qI, qJ, cq&65535, hA)
	a = m.M
	qK = m.ExcPending
	if qK != 0 {
		goto a
	}
	if hC != 0 {
		N = hC
		goto p
	}
	goto eT
eU:
	if an == 27 {
		N = an
		goto p
	}
	if g != 229 {
		N = an
		goto p
	}
	qN = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if qN != 0 {
		N = an
		goto p
	}
	qO = Fn21798(m, l0, b, v)
	a = m.M
	qP = m.ExcPending
	if qP != 0 {
		goto a
	}
	N = qO
	goto p
eV:
	qR = *(*int32)(unsafe.Add(a, uint32(hE)+4))
	if qR <= 0 {
		goto aP
	}
	goto eW
eX:
	qX = *(*int32)(unsafe.Add(a, uint32(hH)+4))
	if qX <= 0 {
		goto A
	}
	qY = *(*int32)(unsafe.Add(a, _consts[74]))
	if 0 < qY {
		goto eY
	}
	goto A
a1:
	rq = Fn21820(m, l0, b, hR)
	a = m.M
	rr = m.ExcPending
	if rr != 0 {
		goto a
	}
	cs = rq
	goto ai
bD:
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if hJ == 0 {
		goto fE
	}
	hM = hJ + 1
	if hM != 2 {
		hR = hM
		goto a1
	}
	Fn21514(m, l0, 9021998, 0)
	a = m.M
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	cs = 30
	goto ai
fE:
	hK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if q6&8 == 0 {
		goto a2
	}
	hL = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if hL != 0 {
		goto fF
	}
fG:
	Fn21517(m, l0, 8848280, 0)
	a = m.M
	q8 = m.ExcPending
	if q8 != 0 {
		goto a
	}
a2:
	q9 = *(*int32)(unsafe.Add(a, uint32(hK)+440))
	*(*int32)(unsafe.Add(a, uint32(hK)+440)) = q9 & -1025
	hR = 1
	goto a1
fF:
	q7 = *(*int32)(unsafe.Add(a, uint32(hL)+4))
	if q7 <= 0 {
		goto a2
	}
	goto fG
bE:
	rc = *(*int32)(unsafe.Add(a, uint32(hN)+4))
	if rc <= 0 {
		goto ah
	}
	goto bF
bG:
	rf = *(*int32)(unsafe.Add(a, uint32(hP)+4))
	if rf <= 0 {
		goto r
	}
	rg = *(*int32)(unsafe.Add(a, _consts[74]))
	if 0 < rg {
		goto bH
	}
	goto r
bI:
	Fn21962(m, l0)
	a = m.M
	rm = m.ExcPending
	if rm != 0 {
		goto a
	}
	goto bJ
bA:
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = -1
	if x == 33 {
		goto N
	}
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2077)))
	if rt&32 != 0 {
		goto N
	}
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1033)))
	if ru&1 != 0 {
		goto N
	}
	s0 = *(*int64)(unsafe.Add(a, uint32(o)+16))
	if 0 < s0 {
		goto N
	}
	hS = b + 48
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+4))
	if uint32(hT) < 7 {
		goto fH
	}
	hU = hT - 7
	if hU == 0 {
		goto fI
	}
	ct = 0
fJ:
	rv = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(i)+84)) = ct + rv
	hV = i + 84
	hW = i + 88
	jc = 0
	*(*int64)(unsafe.Add(a, uint32(hW))) = jc
	hX = 8
	hY = *(*int32)(unsafe.Add(a, uint32(hV)))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(hY))))
	if uint32((hZ-58)&255) < 246 {
		cu = hX
		goto a3
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(hZ)+uint32(_consts[76]))))
	if h0 == 0 {
		cu = hX
		goto a3
	}
	h1 = h0
	a5 = hY + 1
	cN = jc
fK:
	jd = base.I64_extend_i32_u(h1) & 15
	s1 = base.I64_div_s(9223372036854775807-jd, int64(10))
	if s1 < cN {
		goto fL
	}
	je = cN*10 + jd
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if uint32((h2-58)&255) < 246 {
		goto fM
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(h2)+uint32(_consts[76]))))
	if h3 != 0 {
		h1 = h3
		a5 = a5 + 1
		cN = je
		goto fK
	}
fM:
	*(*int32)(unsafe.Add(a, uint32(hV))) = a5
	*(*int64)(unsafe.Add(a, uint32(hW))) = je
	cu = 0
a3:
	h4 = cu
fN:
	if h4 != 0 {
		goto aa
	}
	h5 = i + 84
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	rw = int32(*(*uint8)(unsafe.Add(a, uint32(h6))))
	if rw == 32 {
		goto fO
	}
	h7 = 5
fP:
	if h7 != 0 {
		goto aa
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(i)+84))
	h9 = 8542089
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(h8))))
	if ia == 0 {
		goto fQ
	}
	cv = h8 + 1
	W = h9
	cw = 4
	ap = ia
fR:
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if ap != ib {
		a6 = W
		a7 = ap
		goto ab
	}
	if ib == 0 {
		a6 = W
		a7 = ap
		goto ab
	}
	if cw == 0 {
		a6 = W
		a7 = ap
		goto ab
	}
	cx = 1
	ic = W + cx
	id = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if id != 0 {
		cv = cv + cx
		W = ic
		cw = cw - cx
		ap = id
		goto fR
	}
	a6 = ic
	a7 = 0
ab:
	ie = a6
	ig = a7
fS:
	rx = int32(*(*uint8)(unsafe.Add(a, uint32(ie))))
	if ig-rx != 0 {
		goto aa
	}
	s2 = *(*int64)(unsafe.Add(a, uint32(i)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = s2
ac:
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	s3 = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	if s3 <= Y {
		goto a4
	}
	if Y <= 0 {
		goto a4
	}
	ba = Y
	bb = Y
ad:
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = bb
	cO = ba
a5:
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	if cy&134217728 == 0 {
		X = cy
		goto a6
	}
	ii = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if ii != 0 {
		goto fT
	}
fU:
	*(*int64)(unsafe.Add(a, uint32(i)+64)) = cO
	Fn21517(m, l0, 8887246, i - -64)
	a = m.M
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	rB = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	X = rB
a6:
	if x == 33 {
		a8 = X
		goto ae
	}
	if X&134217728 == 0 {
		a8 = X
		goto ae
	}
	ij = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if ij != 0 {
		goto fV
	}
fW:
	s6 = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = s6
	Fn21517(m, l0, 8887286, i+48)
	a = m.M
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
	rE = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	a8 = rE
ae:
	if a8&8192 != 0 {
		goto fX
	}
fY:
	rX = Fn21799(m, l0, b)
	a = m.M
	rY = m.ExcPending
	if rY != 0 {
		goto a
	}
	aq = rX
	goto E
B:
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2077)))
	if ry&32 == 0 {
		cO = ab
		goto a5
	}
	ba = ab
	bb = -1
	goto ad
a4:
	if x == 33 {
		cO = Y
		goto a5
	}
	ab = Y
	goto B
fH:
	aa = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	s5 = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	if s5 <= aa {
		ab = aa
		goto B
	}
	if aa <= 0 {
		ab = aa
		goto B
	}
	ba = aa
	bb = aa
	goto ad
fI:
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	s4 = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	if s4 <= Z {
		ab = Z
		goto B
	}
	if Z <= 0 {
		ab = Z
		goto B
	}
	ba = Z
	bb = Z
	goto ad
N:
	jf = *(*int64)(unsafe.Add(a, uint32(o)+16))
	if jf < 0 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = jf
	goto ac
aa:
	ih = ct + 1
	if hU != ih {
		ct = ih
		goto fJ
	}
	goto ac
fL:
	h4 = 7
	goto fN
fO:
	*(*int32)(unsafe.Add(a, uint32(h5))) = h6 + 1
	h7 = 0
	goto fP
fQ:
	ie = h9
	ig = 0
	goto fS
fT:
	rz = *(*int32)(unsafe.Add(a, uint32(ii)+4))
	if rz <= 0 {
		X = cy
		goto a6
	}
	goto fU
fV:
	rC = *(*int32)(unsafe.Add(a, uint32(ij)+4))
	if rC <= 0 {
		a8 = X
		goto ae
	}
	goto fW
fX:
	ik = Fn21457(m, l0, 1, 0, i+88)
	a = m.M
	rF = m.ExcPending
	if rF != 0 {
		goto a
	}
	if ik != 0 {
		aq = ik
		goto E
	}
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+88)))
	if rG != 0 {
		rV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
		rW = rV & 223
		*(*uint8)(unsafe.Add(a, uint32(b)+155)) = uint8(rW)
		goto fY
	}
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if rH&8 == 0 {
		goto a7
	}
	il = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if il != 0 {
		goto fZ
	}
f0:
	Fn21517(m, l0, 8403635, 0)
	a = m.M
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
a7:
	im = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if im == 0 {
		goto C
	}
	rK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if rK&8 == 0 {
		goto C
	}
	in = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if in != 0 {
		goto f1
	}
	rN = *(*int32)(unsafe.Add(a, _consts[74]))
	if rN <= 0 {
		goto C
	}
f2:
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = 9065370
	rO = *(*int32)(unsafe.Add(a, uint32(im<<2)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = rO
	Fn21526(m, l0, 9006936, i+32)
	a = m.M
	rP = m.ExcPending
	if rP != 0 {
		goto a
	}
C:
	rQ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(rQ)
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	rS = rR | 32
	*(*uint8)(unsafe.Add(a, uint32(b)+155)) = uint8(rS)
	rT = Fn21800(m, l0, b)
	a = m.M
	rU = m.ExcPending
	if rU != 0 {
		goto a
	}
	aq = rT
	goto E
fZ:
	rI = *(*int32)(unsafe.Add(a, uint32(il)+4))
	if rI <= 0 {
		goto a7
	}
	goto f0
f1:
	rL = *(*int32)(unsafe.Add(a, uint32(in)+4))
	if rL <= 0 {
		goto C
	}
	rM = *(*int32)(unsafe.Add(a, _consts[74]))
	if 0 < rM {
		goto f2
	}
	goto C
ag:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = g
	Fn21514(m, l0, 8950492, i+16)
	a = m.M
	r5 = m.ExcPending
	if r5 != 0 {
		goto a
	}
	ir = 19
	if x == 34 {
		goto f3
	}
	is = ir
f4:
	if g != 550 {
		goto f5
	}
	it = is
f6:
	aq = it
	goto E
bB:
	r0 = *(*int32)(unsafe.Add(a, uint32(ip)+4))
	if r0 <= 0 {
		goto l
	}
	r1 = *(*int32)(unsafe.Add(a, _consts[74]))
	if 0 < r1 {
		goto bC
	}
	goto l
f3:
	is = 78
	goto f4
f5:
	it = ir
	goto f6
bx:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = g
	Fn21514(m, l0, 8950968, w+16)
	a = m.M
	r7 = m.ExcPending
	if r7 != 0 {
		goto a
	}
	if l0 == 0 {
		goto q
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if iu == 0 {
		goto q
	}
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if r8&8 == 0 {
		goto q
	}
	iv = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if iv != 0 {
		goto f7
	}
	sb = *(*int32)(unsafe.Add(a, _consts[74]))
	if sb <= 0 {
		goto q
	}
f8:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 9065370
	sc = *(*int32)(unsafe.Add(a, uint32(iu<<2)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(w))) = sc
	Fn21526(m, l0, 9006936, w)
	a = m.M
	sd = m.ExcPending
	if sd != 0 {
		goto a
	}
q:
	se = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(se)
	a9 = 25
	goto O
f7:
	r9 = *(*int32)(unsafe.Add(a, uint32(iv)+4))
	if r9 <= 0 {
		goto q
	}
	sa = *(*int32)(unsafe.Add(a, _consts[74]))
	if 0 < sa {
		goto f8
	}
	goto q
by:
	if iw&134217728 == 0 {
		goto D
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if ix == 0 {
		goto D
	}
	iy = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if iy != 0 {
		goto f9
	}
	sh = *(*int32)(unsafe.Add(a, _consts[74]))
	if sh <= 0 {
		goto D
	}
ga:
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = 9065370
	si = *(*int32)(unsafe.Add(a, uint32(ix<<2)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = si
	Fn21526(m, l0, 9006936, w+32)
	a = m.M
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
D:
	iz = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(iz)
	iA = Fn21457(m, l0, 1, iz, w+47)
	a = m.M
	sk = m.ExcPending
	if sk != 0 {
		goto a
	}
	if iA != 0 {
		a9 = iA
		goto O
	}
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(w)+47)))
	if sl == 0 {
		goto gb
	}
	st = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	su = st & 223
	*(*uint8)(unsafe.Add(a, uint32(b)+155)) = uint8(su)
	goto bz
f9:
	sf = *(*int32)(unsafe.Add(a, uint32(iy)+4))
	if sf <= 0 {
		goto D
	}
	sg = *(*int32)(unsafe.Add(a, _consts[74]))
	if 0 < sg {
		goto ga
	}
	goto D
gb:
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if sm&8 == 0 {
		goto a8
	}
	iB = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if iB != 0 {
		goto gc
	}
gd:
	Fn21517(m, l0, 8403635, 0)
	a = m.M
	so = m.ExcPending
	if so != 0 {
		goto a
	}
a8:
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	sq = sp | 32
	*(*uint8)(unsafe.Add(a, uint32(b)+155)) = uint8(sq)
	sr = Fn21800(m, l0, b)
	a = m.M
	ss = m.ExcPending
	if ss != 0 {
		goto a
	}
	a9 = sr
	goto O
gc:
	sn = *(*int32)(unsafe.Add(a, uint32(iB)+4))
	if sn <= 0 {
		goto a8
	}
	goto gd
bw:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 9129229
	iD = Fn21784(m, l0, b, 8580673, c+32)
	a = m.M
	sz = m.ExcPending
	if sz != 0 {
		goto a
	}
	if iD != 0 {
		e = iD
		f = c
		goto b
	}
	Fn21812(m, l0, b, 8)
	a = m.M
	sA = m.ExcPending
	if sA != 0 {
		goto a
	}
	e = 0
	f = c
	goto b
}
func Fn26066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var S, T, lt, Z, lu, cW, fN, lv, n, lw, fO, lx, d, ly, cX, fP int32
	var lz, lA, cY, U, fQ, lB, bu, lC, aR, ar, lD, fR, lE, lF, lG, aS int32
	var fS, fT, lH, as, aT, lI, lJ, lK, lL, lM, cZ, bv, lN, lO, lP, lQ int32
	var aa, fU, aU, E, bw, at, bx, fV, au, c0, c1, c2, fW, fX, fY, fZ int32
	var f0, c3, f1, f2, I, J, f3, f4, c4, f5, f6, f7, f8, aV, f9, c5 int32
	var ga, gb, gc, c6, gd, ge, gf, c7, gg, gh, K, c8, V, c9, gi, gj int32
	var gk, gl, da, db, gm, lR, aW, by, gn, bz, gp, gq, gr, bA, gs, gt int32
	var dc, dd, gu, gv, gw, gx, de, gy, gz, lS, aX, df, dg, gA, gB, gC int32
	var gD, gE, bB, av, gF, lT, lU, aY, aw, bC, gG, dh, di, gH, lV, gI int32
	var gJ, bD, dj, gK, ax, ay, gL, gM, gN, lW, gO, lX, bE, lY, lZ, gP int32
	var gQ, gR, aZ, gS, gT, dk, gU, l5, gV, gW, W, dl, X, dm, az, gX int32
	var dn, bF, gY, do, dp, gZ, l6, g0, g1, bG, dq, g2, aA, aB, g3, g4 int32
	var l7, bH, l8, g5, l9, g6, ma, g7, g8, g9, ha, hb, mb, dr, ds, a0 int32
	var dt, hc, bI, hd, he, aC, hf, bJ, mc, md, me, mf, mg, mh, a1, bK int32
	var hg, du, hh, dv, hi, hj, hk, hl, hm, hn, mi, ho, dw, dx, dy, dz int32
	var hp, hq, mj, mk, dA, hr, aD, hs, ht, ml, mm, mn, hu, mo, hv, mp int32
	var hw, a2, a3, bL, bM, mq, hx, mr, ms, dB, r, aE, bN, hy, hz, mt int32
	var mu, hA, mv, dC, bO, hB, dD, hC, bP, bQ, dE, bR, dF, bS, hD, hE int32
	var hF, mw, mx, hG, dG, my, dH, hH, mz, hI, hJ, hK, hL, hM, mA, a4 int32
	var dI, hN, mB, hO, hP, hQ, hR, dJ, dK, mC, mD, mE, hS, dL, mF, mG int32
	var a5, mH, dM, hT, dN, mI, bT, mJ, hU, hV, hW, dO, dP, mK, mL, dQ int32
	var mM, hX, mN, mO, mP, bU, F, aF, a6, mQ, dR, hY, dS, ab, hZ, h0 int32
	var dT, h1, bV, dU, h2, a7, a8, h3, q, a9, h4, mR, h5, mS, mT, h6 int32
	var mU, mV, mW, bW, mX, dV, bX, mY, h7, bY, h8, mZ, m0, aG, ba, h9 int32
	var ia, ib, dW, bb, ac, bc, ad, u, f, ae, ic, bd, be, id, g, i int32
	var ie, m1, ig, m2, m3, ih, m4, m5, m6, bZ, m7, dX, dY, ii, dZ, af int32
	var ij, m8, j, L, d0, ik, m9, na, il, nb, nc, im, nd, ne, bf, bg int32
	var d1, in, io, ip, nf, iq, ir, d2, ng, is, it, iu, nh, d3, iv, d4 int32
	var iw, ni, ix, d5, d6, nj, nk, d7, nl, iy, d8, b0, d9, ea, nm, nn int32
	var eb, no, iz, iA, np, nq, nr, ns, nt, b1, b2, b3, ag, ah, ai, aj int32
	var aH, aI, aJ, b4, ak, iB, iC, ec, iD, ed, iE, nu, iF, aK, b5, b6 int32
	var b7, nv, nw, nx, ny, nz, nA, nB, nC, nD, b8, iG, iH, iI, iJ, iK int32
	var aL, nE, b9, ca, nF, nG, nH, nI, nJ, nK, nL, ee, ef, iL, iM, iN int32
	var iO, eg, nM, iP, nN, iQ, iR, cb, nO, N, cc, nP, nQ, nR, nS, al int32
	var nT, b, nU, eh, nV, nW, cd, ei, ej, nX, iS, ce, iT, iU, nY, cf int32
	var bh, cg, ek, O, iV, bi, nZ, iW, n0, iX, iY, el, n1, n2, em, en int32
	var iZ, eo, i0, n3, ep, i1, eq, i2, n4, n5, er, i3, G, ch, i4, es int32
	var n6, n7, ci, et, eu, n8, i5, cj, i6, i7, n9, i8, ev, oa, ob, ck int32
	var ew, ex, oc, i9, cl, ja, jb, od, jc, ey, jd, oe, of, je, jf, jg int32
	var og, jh, ji, bj, jj, oh, cm, jk, jl, ez, jm, eA, cn, aM, oi, oj int32
	var ok, ol, om, on, jn, oo, eB, jo, H, co, jp, eC, op, oq, cp, eD int32
	var eE, or, jq, cq, jr, js, os, jt, eF, ot, ou, cr, eG, eH, ov, ju int32
	var cs, jv, jw, ow, jx, eI, jy, ox, oy, jz, jA, jB, oz, oA, ct, jC int32
	var c, e, k, l, P, h, s, o, v, bk, bl, jD, jE, cu, eJ, jF int32
	var jG, oB, bm, cv, jH, oC, jI, jJ, oD, jK, jL, jM, jN, jO, cw, oE int32
	var jP, jQ, oF, oG, oH, oI, am, oJ, jR, eK, eL, jS, aN, jT, jU, oK int32
	var jV, Q, oL, cx, eM, eN, jW, oM, jX, oN, oO, oP, oQ, oR, an, oS int32
	var jY, jZ, eO, cy, oT, eP, j0, j1, oU, oV, j2, j3, oW, j4, oX, j5 int32
	var cz, eQ, eR, eS, eT, eU, j6, cA, oY, oZ, eV, o0, eW, o1, o2, eX int32
	var cB, eY, eZ, o3, j7, cC, j8, j9, o4, ka, cD, o5, o6, o7, e0, o8 int32
	var o9, e1, cE, e2, e3, pa, kb, cF, kc, kd, pb, aO, bn, e4, pc, ke int32
	var kf, kg, pd, pe, pf, pg, ao, ph, kh, e5, ki, pi, kj, pj, pk, pl int32
	var kk, kl, w, x, y, p, z, A, B, C, km, pm, pn, ap, po, kn int32
	var ko, e6, kp, t, pp, kq, kr, ks, pq, pr, ps, pt, kt, pu, pv, pw int32
	var e7, px, py, ku, kv, pz, pA, pB, kw, kx, ky, pC, pD, pE, e8, e9 int32
	var pF, cG, pG, fa, pH, pI, cH, fb, fc, pJ, kz, cI, kA, kB, pK, kC int32
	var kD, fd, kE, kF, D, bo, fe, pL, pM, ff, pN, pO, fg, cJ, fh, fi int32
	var pP, kG, cK, kH, kI, pQ, kJ, fj, fk, aP, kK, pR, kL, fl, fm, pS int32
	var fn, pT, pU, cL, cM, fo, fp, pV, kM, cN, kN, kO, pW, kP, cO, bp int32
	var cP, fq, kQ, kR, kS, fr, kT, kU, fs, kV, kW, pX, pY, kX, kY, kZ int32
	var ft, k0, aq, pZ, cQ, p0, k1, p1, p2, k2, p3, p4, k3, p5, p6, k4 int32
	var k5, p7, k6, p8, k7, fu, k8, k9, Y, la, fv, p9, lb, qa, fw, qb int32
	var qc, fx, cR, fy, fz, qd, lc, cS, ld, le, qe, fA, R, qf, fB, lf int32
	var qg, qh, lg, fC, qi, qj, fD, cT, fE, fF, qk, lh, cU, li, lj, ql int32
	var fG, lk, fH, bq, qm, qn, ll, cV, br, qo, fI, qp, fJ, qq, fK, fL int32
	var bs, lm, fM, ln, qr, lo, qs, qt, aQ, lp, qu, bt, qv, qw, qx, qy int32
	var lq, lr int32
	var qz, qA, qB, ls int64
	_ = mv
	S = l3
	T = 0
	lt = m.G0
	Z = lt - 1024
	m.G0 = Z
	if l4 == T {
		goto e
	}
	lu = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < lu {
		goto e
	}
	if l0 == 0 {
		goto t
	}
	if l1 == 0 {
		goto t
	}
	if l2 < -1 {
		goto t
	}
	if base.I32_extend8_s(S-126) < 0 {
		goto au
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
e:
	m.G0 = Z + 1024
	return
au:
	if l2 == -1 {
		goto av
	}
	n = l2
aw:
	lw = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if lw == 3 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = dM
	hT = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = hT
	*(*uint8)(unsafe.Add(a, uint32(l0)+93)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	ls = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+332)) = ls
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = dM
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = ls
	dN = S & hT
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = dN
	*(*uint8)(unsafe.Add(a, uint32(l0)+94)) = uint8(base.B2i32(253 < uint32(S)))
	if n == dM {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = -1
	hU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if hU != 0 {
		goto az
	}
	hV = l0 + 140
aA:
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = hV
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if dO == 0 {
		goto aB
	}
	mL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n <= mL {
		bU = l1
		F = n
		aF = S
		a6 = dO
		goto aC
	}
	if hW&255 == 0 {
		goto l
	}
	dQ = Fn25473(m, dO, n)
	a = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	if dQ == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = dQ
	hX = dQ
aD:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	mO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	mP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bU = mP
	F = mO
	aF = mN
	a6 = hX
aC:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = a6
	if 254 <= uint32(aF&255) {
		goto aE
	}
	dR = T
aF:
	hY = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if hY&4 != 0 {
		goto aG
	}
aH:
	dS = 1
	ab = aF & dS
	hZ = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	h0 = aF & 255
	if 254 <= uint32(h0) {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(hZ)+4)) = h0
	aG = 10
	ba = 0
m:
	if F <= 0 {
		goto aJ
	}
	ia = l0 + 140
	ib = -1
	dW = 0
	bb = dW
	ac = dW
	bc = ib
	ad = aG
	u = ba
	f = ib
	ae = dW
n:
	ic = 1
	bd = ac + ic
	be = int32(*(*uint16)(unsafe.Add(a, uint32(bU+ac<<(uint(ic)%32)))))
	if be&64512 != 55296 {
		g = be
		i = bd
		goto u
	}
	if F == bd {
		g = be
		i = bd
		goto u
	}
	id = int32(*(*uint16)(unsafe.Add(a, uint32(bU+bd<<1))))
	if id&64512 != 56320 {
		g = be
		i = bd
		goto u
	}
	g = be<<10 + id - 56613888
	i = ac + 2
u:
	ie = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if ie != 0 {
		goto aK
	}
aL:
	if uint32(g) <= 55295 {
		goto aM
	}
	if uint32(g) <= 65535 {
		goto aN
	}
	if 1114111 < uint32(g) {
		bZ = 3796
		goto v
	}
	m5 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>10)&4194302)+uint32(_consts[92]))))
	m6 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>4)&126+m5<<1)+uint32(_consts[93]))))
	bZ = g&31 + m6<<2
v:
	m7 = int32(*(*uint16)(unsafe.Add(a, uint32(bZ<<1)+uint32(_consts[93]))))
	dX = m7 & 31
aO:
	dY = i - 1
	ii = a6 + dY
	if 22 < dX {
		goto aP
	}
	dZ = dX
aQ:
	*(*uint8)(unsafe.Add(a, uint32(ii))) = uint8(dZ)
	af = dZ & 255
	ij = int32(int64(int32(1)<<(uint(af)%32)) | int64(bb))
	if 65536 <= uint32(g) {
		goto aR
	}
	j = ij
aS:
	if hY&2 == 0 {
		L = ae
		goto J
	}
	if g&-4 == 8204 {
		goto K
	}
	switch g - 8234 {
	case 0, 1, 2, 3, 4, 60, 61, 62, 63:
		goto K
	default:
		L = ae
	}
J:
	if af == 0 {
		goto aT
	}
	switch af - 1 {
	case 0, 12:
		goto aU
	default:
	}
	if uint32(af-19) <= 2 {
		goto aV
	}
	switch af - 7 {
	case 0:
		goto aW
	default:
	case 15:
		goto aX
	}
aY:
	if i < F {
		bb = j
		ac = i
		ae = L
		goto n
	}
	aH = j
	aI = bc
	aJ = ad
	b4 = u
	ak = f
w:
	if ak < 0 {
		aK = aH
		b5 = aI
		b6 = aJ
		b7 = L
		goto x
	}
	if 125 < uint32(ak) {
		goto aZ
	}
	iB = b4
a0:
	iC = 125
	if uint32(iC) <= uint32(ak) {
		goto a1
	}
	ec = ak
a2:
	iD = iB
	ed = Z + ec<<2
	iE = ec + 1
a3:
	if iD == 2 {
		goto a4
	}
	nu = *(*int32)(unsafe.Add(a, uint32(ed)))
	iF = iE - 1
	if 0 < iF {
		iD = nu
		ed = ed - 4
		iE = iF
		goto a3
	}
	aK = aH
	b5 = aI
	b6 = aJ
	b7 = L
x:
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if nv&4 != 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+348)) = b7
	ny = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	nz = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(ny+nz<<3-8))) = F
L:
	if base.B2i32(b6&255 == 1)&dR != 0 {
		goto a6
	}
a7:
	if 254 <= uint32(aF&255) {
		goto a8
	}
a9:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if b8 <= 0 {
		cb = aK
		goto M
	}
	iG = b8 & 3
	iH = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	iI = 0
	if 4 <= uint32(b8) {
		goto ba
	}
	iL = iI
	iM = aK
bb:
	iN = iG
	iO = iM
	eg = iL<<3 + iH + 4
bc:
	nM = *(*int32)(unsafe.Add(a, uint32(eg)))
	iP = 1
	nN = *(*int32)(unsafe.Add(a, uint32(nM&iP<<2)+uint32(_consts[94])))
	iQ = nN | iO
	iR = iN - iP
	if iR != 0 {
		iN = iR
		iO = iQ
		eg = eg + 8
		goto bc
	}
	cb = iQ
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = b5
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = cb | int32(uint32(cb&128)>>7)&base.B2i32(nO != 0)
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = N
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	nP = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	nQ = Fn26065(m, l0+48, l0+24, nP, N)
	a = m.M
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	if nQ != 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto e
av:
	cW = 0
be:
	fN = cW + 2
	lv = int32(*(*uint16)(unsafe.Add(a, uint32(l1+cW))))
	if lv != 0 {
		cW = fN
		goto be
	}
	n = (fN - 2) >> 1
	goto aw
ax:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = fO
	if n == fO {
		goto bf
	}
	d = Fn25472(m, n*7)
	a = m.M
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	if d == 0 {
		goto bg
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if cX&1 != 0 {
		goto bh
	}
bi:
	fP = S & 1
	Fn26066(m, l0, l1, n, fP, l4)
	a = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	lA = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < lA {
		a5 = d
		goto o
	}
	cY = d + n<<2
	U = cY + n<<1
	if l4 != 0 {
		goto bj
	}
bk:
	as = 0
h:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aT != 0 {
		goto bl
	}
bm:
	lI = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	lJ = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	lK = Fn26084(m, l0, cY, n, 2, l4)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	if l4 == 0 {
		goto d
	}
	lM = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < lM {
		goto d
	}
	if d == 0 {
		goto bn
	}
	cZ = 27
	if l0 == 0 {
		bJ = cZ
		goto p
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l0 != bv {
		goto bo
	}
bp:
	Fn26081(m, l0)
	a = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	lP = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < lP {
		goto d
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if lQ <= 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if 0 < fU {
		goto bq
	}
br:
	lR = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if 0 < lR {
		goto bs
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if l5 <= 0 {
		goto d
	}
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if gV <= 0 {
		goto d
	}
	gW = 0
	W = gW
	dl = T
	X = gW
bt:
	dm = aa + dl*12
	az = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(dm)+8))
	if gX == 0 {
		goto bu
	}
bv:
	dn = az - X
	if gX == 0 {
		goto bw
	}
	if dn <= 0 {
		goto bx
	}
	ha = *(*int32)(unsafe.Add(a, uint32(dm)))
	hb = ha & 2147483647
	mb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dr = dn
	ds = hb
	a0 = W
by:
	if ha < 0 {
		goto bz
	}
	dt = ds
bA:
	hc = int32(*(*uint16)(unsafe.Add(a, uint32(mb+dt<<1))))
	if hc&65532 == 8204 {
		bI = a0
		goto N
	}
	switch hc&65535 - 8234 {
	case 0, 1, 2, 3, 4, 60, 61, 62, 63:
		bI = a0
		goto N
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d+a0<<2))) = dt
	bI = a0 + 1
N:
	hd = 1
	he = dr - hd
	if he != 0 {
		dr = he
		ds = ds + hd
		a0 = bI
		goto by
	}
	aC = bI
i:
	hf = dl + 1
	if hf != gV {
		W = aC
		dl = hf
		X = az
		goto bt
	}
d:
	mc = *(*int32)(unsafe.Add(a, uint32(l4)))
	if mc <= 0 {
		goto bB
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = lI
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	hS = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aT < hS {
		goto bD
	}
	dL = hS
bE:
	if dL != 0 {
		goto bF
	}
bG:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = lJ
	mG = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if mG < 2 {
		a5 = d
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 2
	a5 = d
o:
	Fn25474(m, a5)
	a = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 3
	goto e
bf:
	Fn26066(m, l0, l1, 0, S, l4)
	a = m.M
	lx = m.ExcPending
	if lx == 0 {
		a5 = T
		goto o
	}
a:
	return
bg:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	a5 = 0
	goto o
bh:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = cX&-4 | 2
	goto bi
bj:
	fQ = 0
	lB = *(*int32)(unsafe.Add(a, uint32(l4)))
	if fQ < lB {
		as = fQ
		goto h
	}
	if l0 == 0 {
		goto O
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bu == l0 {
		goto P
	}
	if bu == 0 {
		goto O
	}
	lC = *(*int32)(unsafe.Add(a, uint32(bu)))
	if lC == bu {
		goto P
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 27
	as = 0
	goto h
P:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aR <= 0 {
		goto bH
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if ar == aR {
		goto bI
	}
	fR = l0 + 48
	lE = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	lF = Fn26065(m, fR, l0+24, lE, aR)
	a = m.M
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	if lF != 0 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto bk
bH:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	as = 0
	goto h
bI:
	lD = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	as = lD
	goto h
bJ:
	aS = *(*int32)(unsafe.Add(a, uint32(fR)))
	if ar <= 0 {
		goto y
	}
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if aS == fS {
		goto y
	}
	if ar == 0 {
		goto y
	}
	base.MemoryCopy(m, aS, fS, ar)
y:
	fT = aR - ar
	if fT != 0 {
		goto bK
	}
bL:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aS
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = aR
	as = aS
	goto h
bK:
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	base.MemoryFill(m, aS+ar, lH, fT)
	goto bL
bl:
	base.MemoryCopy(m, U, as, aT)
	goto bm
p:
	*(*int32)(unsafe.Add(a, uint32(l4))) = bJ
	goto d
bn:
	bJ = 1
	goto p
bo:
	if bv == 0 {
		bJ = cZ
		goto p
	}
	lN = *(*int32)(unsafe.Add(a, uint32(bv)))
	if lN != bv {
		bJ = cZ
		goto p
	}
	goto bp
bq:
	aU = d
	E = T
	bw = aa
bM:
	at = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 0 <= bx {
		goto bN
	}
	f7 = bx & 2147483647
	f8 = E + 1
	if f8 < at {
		goto bO
	}
	aV = f8
bP:
	f9 = (aV - E) & 7
	if f9 == 0 {
		goto bQ
	}
	c5 = aU
	ga = 0 - E
	gb = f9
bR:
	gc = 1
	c6 = ga - gc
	gd = c6 + (f7 + at)
	*(*int32)(unsafe.Add(a, uint32(c5))) = gd
	ge = c5 + 4
	gf = gb - gc
	if gf != 0 {
		c5 = ge
		ga = c6
		gb = gf
		goto bR
	}
	c7 = ge
	gg = gd
	gh = 0 - c6
bS:
	if uint32(E-aV) <= 4294967288 {
		goto bT
	}
	gl = c7
bU:
	da = gl
	db = aV
Q:
	gm = bw + 12
	if uint32(gm) < uint32(aa+fU*12) {
		aU = da
		E = db
		bw = gm
		goto bM
	}
	goto br
bN:
	fV = E + 1
	if fV < at {
		goto bV
	}
	au = fV
bW:
	c0 = (au - E) & 7
	if c0 == 0 {
		goto bX
	}
	c1 = aU
	c2 = bx
	fW = c0
bY:
	*(*int32)(unsafe.Add(a, uint32(c1))) = c2
	fX = c1 + 4
	fY = 1
	fZ = c2 + fY
	f0 = fW - fY
	if f0 != 0 {
		c1 = fX
		c2 = fZ
		fW = f0
		goto bY
	}
	c3 = fX
	f1 = fZ
	f2 = E + c0
bZ:
	if 4294967288 < uint32(E-au) {
		da = c3
		db = au
		goto Q
	}
	I = c3
	J = f1
	f3 = au - f2
b0:
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	*(*int32)(unsafe.Add(a, uint32(I+28))) = J + 7
	*(*int32)(unsafe.Add(a, uint32(I+24))) = J + 6
	*(*int32)(unsafe.Add(a, uint32(I+20))) = J + 5
	f4 = 4
	*(*int32)(unsafe.Add(a, uint32(I+16))) = J + f4
	*(*int32)(unsafe.Add(a, uint32(I+12))) = J + 3
	c4 = 8
	*(*int32)(unsafe.Add(a, uint32(I+c4))) = J + 2
	*(*int32)(unsafe.Add(a, uint32(I+f4))) = J + 1
	f5 = I + 32
	f6 = f3 - c4
	if f6 != 0 {
		I = f5
		J = J + c4
		f3 = f6
		goto b0
	}
	da = f5
	db = au
	goto Q
bV:
	au = at
	goto bW
bX:
	c3 = aU
	f1 = bx
	f2 = E
	goto bZ
bO:
	aV = at
	goto bP
bQ:
	c7 = aU
	gg = at - E + f7
	gh = E
	goto bS
bT:
	K = c7
	c8 = 0
b1:
	V = gg + c8
	c9 = 8
	*(*int32)(unsafe.Add(a, uint32(K+28))) = V - c9
	*(*int32)(unsafe.Add(a, uint32(K+24))) = V - 7
	*(*int32)(unsafe.Add(a, uint32(K+20))) = V - 6
	*(*int32)(unsafe.Add(a, uint32(K+16))) = V - 5
	gi = 4
	*(*int32)(unsafe.Add(a, uint32(K+12))) = V - gi
	*(*int32)(unsafe.Add(a, uint32(K+c9))) = V - 3
	*(*int32)(unsafe.Add(a, uint32(K+gi))) = V - 2
	*(*int32)(unsafe.Add(a, uint32(K))) = V - 1
	gj = K + 32
	gk = c8 - c9
	if gh-aV != gk {
		K = gj
		c8 = gk
		goto b1
	}
	gl = gj
	goto bU
bs:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if aW <= 0 {
		goto d
	}
	by = 0
	if aW != 1 {
		goto b2
	}
	gu = by
	gv = by
b3:
	gw = *(*int32)(unsafe.Add(a, uint32(aa+gv*12)+8))
	gx = 0
	de = gu + base.B2i32(gw&5 != gx) + base.B2i32(gw&10 != gx)
b4:
	if de <= 0 {
		goto d
	}
	gy = d - 16
	gz = d - 4
	lS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aX = aW
	df = de
	dg = lS
b5:
	gA = aX - 1
	gB = aa + gA*12
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+8))
	if gC&10 != 0 {
		goto b6
	}
	bB = df
	av = dg
b7:
	gF = 0
	lT = base.B2i32(uint32(aX) < 2)
	if lT == gF {
		goto b8
	}
	aY = gF
b9:
	aw = *(*int32)(unsafe.Add(a, uint32(gB)+4))
	if aw <= aY {
		aZ = av
		goto z
	}
	if bB == 0 {
		aZ = av
		goto z
	}
	bC = (aw - aY) & 3
	if bC == 0 {
		goto ca
	}
	gG = 2
	dh = gz + aw<<(uint(gG)%32)
	di = gz + av<<(uint(gG)%32)
	gH = bC
cb:
	lV = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = lV
	gI = 4
	gJ = gH - 1
	if gJ != 0 {
		dh = dh - gI
		di = di - gI
		gH = gJ
		goto cb
	}
	bD = av - bC
	dj = aw - bC
cc:
	if 4294967292 < uint32(aY-aw) {
		aZ = bD
		goto z
	}
	gK = 2
	ax = gy + bD<<(uint(gK)%32)
	ay = gy + dj<<(uint(gK)%32)
	gL = bD
	gM = dj
cd:
	gN = 12
	lW = *(*int32)(unsafe.Add(a, uint32(ay+gN)))
	*(*int32)(unsafe.Add(a, uint32(ax+gN))) = lW
	gO = 8
	lX = *(*int32)(unsafe.Add(a, uint32(ay+gO)))
	*(*int32)(unsafe.Add(a, uint32(ax+gO))) = lX
	bE = 4
	lY = *(*int32)(unsafe.Add(a, uint32(ay+bE)))
	*(*int32)(unsafe.Add(a, uint32(ax+bE))) = lY
	lZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = lZ
	gP = 16
	gQ = gL - bE
	gR = gM - bE
	if aY < gR {
		ax = ax - gP
		ay = ay - gP
		gL = gQ
		gM = gR
		goto cd
	}
	aZ = gQ
z:
	if gC&5 != 0 {
		goto ce
	}
	dk = bB
	gU = aZ
cf:
	if uint32(aX) < 2 {
		goto d
	}
	if 0 < dk {
		aX = gA
		df = dk
		dg = gU
		goto b5
	}
	goto d
b2:
	gn = by
	bz = aa + 20
	gp = by
cg:
	gq = *(*int32)(unsafe.Add(a, uint32(bz-12)))
	gr = 5
	bA = 0
	gs = 10
	gt = *(*int32)(unsafe.Add(a, uint32(bz)))
	dc = gn + base.B2i32(gq&gr != bA) + base.B2i32(gq&gs != bA) + base.B2i32(gt&gr != bA) + base.B2i32(gt&gs != bA)
	dd = gp + 2
	if aW&2147483646 != dd {
		gn = dc
		bz = bz + 24
		gp = dd
		goto cg
	}
	if aW&1 == 0 {
		de = dc
		goto b4
	}
	gu = dc
	gv = dd
	goto b3
b6:
	gD = 1
	gE = dg - gD
	*(*int32)(unsafe.Add(a, uint32(d+gE<<2))) = -1
	bB = df - gD
	av = gE
	goto b7
b8:
	lU = *(*int32)(unsafe.Add(a, uint32(aa+aX*12-20)))
	aY = lU
	goto b9
ca:
	bD = av
	dj = aw
	goto cc
ce:
	gS = 1
	gT = aZ - gS
	*(*int32)(unsafe.Add(a, uint32(d+gT<<2))) = -1
	dk = bB - gS
	gU = gT
	goto cf
bu:
	if W == X {
		aC = az
		goto i
	}
	goto bv
bw:
	if az <= X {
		goto ch
	}
	bF = dn & 3
	if bF == 0 {
		goto ci
	}
	gY = 2
	do = d + X<<(uint(gY)%32)
	dp = d + W<<(uint(gY)%32)
	gZ = bF
cj:
	l6 = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = l6
	g0 = 4
	g1 = gZ - 1
	if g1 != 0 {
		do = do + g0
		dp = dp + g0
		gZ = g1
		goto cj
	}
	bG = W + bF
	dq = X + bF
ck:
	if 4294967292 < uint32(X-az) {
		aC = bG
		goto i
	}
	g2 = 2
	aA = d + bG<<(uint(g2)%32)
	aB = d + dq<<(uint(g2)%32)
	g3 = az - dq
	g4 = bG
cl:
	l7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = l7
	bH = 4
	l8 = *(*int32)(unsafe.Add(a, uint32(aB+bH)))
	*(*int32)(unsafe.Add(a, uint32(aA+bH))) = l8
	g5 = 8
	l9 = *(*int32)(unsafe.Add(a, uint32(aB+g5)))
	*(*int32)(unsafe.Add(a, uint32(aA+g5))) = l9
	g6 = 12
	ma = *(*int32)(unsafe.Add(a, uint32(aB+g6)))
	*(*int32)(unsafe.Add(a, uint32(aA+g6))) = ma
	g7 = 16
	g8 = g4 + bH
	g9 = g3 - bH
	if g9 != 0 {
		aA = aA + g7
		aB = aB + g7
		g3 = g9
		g4 = g8
		goto cl
	}
	aC = g8
	goto i
ch:
	aC = W
	goto i
ci:
	bG = W
	dq = X
	goto ck
bx:
	aC = W
	goto i
bz:
	dt = dr + (hb - 1)
	goto bA
bB:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 5
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = cX
	md = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	me = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(me)
	Fn26066(m, l0, cY, lK, fP^1, l4)
	a = m.M
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(md)
	Fn26081(m, l0)
	a = m.M
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	mh = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < mh {
		goto A
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if a1 <= 0 {
		goto A
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	hg = 0
	du = hg
	hh = hg
	dv = T
cm:
	hi = bK + dv*12
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+4))
	hk = hj - hh
	if 2 <= hk {
		goto cn
	}
	aD = du
co:
	hs = dv + 1
	if hs != a1 {
		du = aD
		hh = hj
		dv = hs
		goto cm
	}
	if aD == 0 {
		goto cp
	}
	ht = l0 + 60
	ml = int32(*(*int8)(unsafe.Add(a, uint32(l0)+69)))
	mm = Fn26065(m, ht, l0+36, ml, (aD+a1)*12)
	a = m.M
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	if mm == 0 {
		goto A
	}
	if a1 == 1 {
		goto cq
	}
cr:
	hv = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = hv
	mp = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = mp + aD
	hw = aD
	a2 = hv
cs:
	a3 = hw
	bL = a1
ct:
	bM = bL - 1
	if bM == 0 {
		goto cu
	}
	hx = 12
	mr = *(*int32)(unsafe.Add(a, uint32(a2+bM*hx)+4))
	ms = *(*int32)(unsafe.Add(a, uint32(a2+bL*hx-20)))
	dB = mr - ms
cv:
	r = a2 + bM*12
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	bN = aE & 2147483647
	hy = int32(uint32(aE) >> 31)
	if dB <= 1 {
		goto cw
	}
	hA = bN + dB - 1
	mv = base.B2i32(0 <= aE)
	if 0 <= aE {
		goto cx
	}
	dC = hA
cy:
	if 0 <= aE {
		goto cz
	}
	bO = bN
cA:
	hB = bO << 2
	if 0 <= aE {
		goto cB
	}
	dD = 1
cC:
	hC = dD << 2
	bP = a3
	bQ = d
	dE = bO
	bR = bO
cD:
	dF = dE + dD
	bS = *(*int32)(unsafe.Add(a, uint32(bQ+hB)))
	hD = *(*int32)(unsafe.Add(a, uint32(bQ+(hB+hC))))
	hE = bS - hD
	hF = hE >> 31
	if hE^hF-hF == 1 {
		goto cE
	}
cF:
	hG = *(*int32)(unsafe.Add(a, uint32(d+bR<<2)))
	if hG < bS {
		goto cG
	}
	dG = bS
cH:
	my = int32(*(*uint8)(unsafe.Add(a, uint32(U+dG))))
	dH = r + bP*12
	hH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = hH
	mz = *(*int32)(unsafe.Add(a, uint32(r)+8))
	hI = mz & 10
	*(*int32)(unsafe.Add(a, uint32(dH)+8)) = hI
	hJ = dE - bR
	hK = 31
	hL = hJ >> (uint(hK) % 32)
	hM = -1
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = hH + (hJ ^ hL - hL ^ hM)
	*(*int32)(unsafe.Add(a, uint32(dH))) = (my^hy)<<(uint(hK)%32) | dG
	mA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = mA & (hI ^ hM)
	a4 = bP - 1
	dI = dF
cI:
	if dF != dC {
		bP = a4
		bQ = bQ + hC
		dE = dF
		bR = dI
		goto cD
	}
	if a4 != 0 {
		goto cJ
	}
cK:
	hO = 2
	hP = *(*int32)(unsafe.Add(a, uint32(d+dI<<(uint(hO)%32))))
	hQ = *(*int32)(unsafe.Add(a, uint32(d+dC<<(uint(hO)%32))))
	if hP < hQ {
		goto cL
	}
	hR = hQ
cM:
	dJ = a4
	dK = hR
cN:
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(dK+U))))
	*(*int32)(unsafe.Add(a, uint32(r+dJ*12))) = (hy^mC)<<31 | dK
	if 1 < bL {
		a3 = dJ
		bL = bM
		goto ct
	}
A:
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	mE = mD ^ 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+93)) = uint8(mE)
	goto bC
cn:
	hl = *(*int32)(unsafe.Add(a, uint32(hi)))
	hm = hl << 2
	hn = hl & 2147483647
	mi = *(*int32)(unsafe.Add(a, uint32(hm+d)))
	ho = hn + 1
	dw = du
	dx = mi
	dy = d + 4 + hm
cO:
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	hp = dz - dx
	hq = hp >> 31
	if hp^hq-hq == 1 {
		goto cP
	}
cQ:
	dA = dw + 1
cR:
	hr = ho + 1
	if hr < hn+hk {
		ho = hr
		dw = dA
		dx = dz
		dy = dy + 4
		goto cO
	}
	aD = dA
	goto co
cP:
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(U+dz))))
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(dx+U))))
	if mj == mk {
		dA = dw
		goto cR
	}
	goto cQ
cp:
	hw = 0
	a2 = bK
	goto cs
cq:
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	mo = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	*(*int32)(unsafe.Add(a, uint32(hu)+8)) = mo
	qz = *(*int64)(unsafe.Add(a, uint32(bK)))
	*(*int64)(unsafe.Add(a, uint32(hu))) = qz
	goto cr
cu:
	mq = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	dB = mq
	goto cv
cw:
	if a3 != 0 {
		goto cS
	}
cT:
	mu = *(*int32)(unsafe.Add(a, uint32(d+bN<<2)))
	dJ = a3
	dK = mu
	goto cN
cS:
	hz = r + a3*12
	mt = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(hz)+8)) = mt
	qA = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(hz))) = qA
	goto cT
cx:
	dC = bN
	goto cy
cz:
	bO = hA
	goto cA
cB:
	dD = -1
	goto cC
cE:
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(bS+U))))
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(hD+U))))
	if mw == mx {
		a4 = bP
		dI = bR
		goto cI
	}
	goto cF
cG:
	dG = hG
	goto cH
cJ:
	hN = r + a4*12
	mB = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(hN)+8)) = mB
	qB = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(hN))) = qB
	goto cK
cL:
	hR = hP
	goto cM
bD:
	dL = aT
	goto bE
bF:
	mF = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	base.MemoryCopy(m, mF, U, dL)
	goto bG
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto e
cU:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto e
R:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0
	goto e
ay:
	if 254 <= uint32(S) {
		goto cV
	}
cW:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = bT
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bT
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bT
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bT
	mJ = *(*int32)(unsafe.Add(a, uint32(dN<<2)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = mJ
	goto R
cV:
	mI = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+94)) = uint8(mI)
	*(*uint8)(unsafe.Add(a, uint32(l0)+93)) = uint8(dN)
	goto cW
az:
	hV = hU
	goto aA
aB:
	if hW&255 == 0 {
		goto l
	}
	dP = Fn25472(m, n)
	a = m.M
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = dP
	if dP != 0 {
		hX = dP
		goto aD
	}
	goto l
aE:
	mQ = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dR = base.B2i32(uint32(mQ-5) < 2)
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(hZ)+4)) = ab
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if dT <= 0 {
		aG = ab
		ba = dS
		goto m
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	bV = 0
	dU = 10
cX:
	h2 = 1
	a7 = bV + h2
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(h1+bV<<(uint(h2)%32)))))
	if a8&64512 != 55296 {
		q = a8
		a9 = a7
		goto B
	}
	if a7 == dT {
		q = a8
		a9 = a7
		goto B
	}
	h3 = int32(*(*uint16)(unsafe.Add(a, uint32(h1+a7<<1))))
	if h3&64512 != 56320 {
		q = a8
		a9 = a7
		goto B
	}
	q = a8<<10 + h3 - 56613888
	a9 = bV + 2
B:
	h4 = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if h4 != 0 {
		goto cY
	}
cZ:
	if uint32(q) <= 55295 {
		goto c0
	}
	if uint32(q) <= 65535 {
		goto c1
	}
	if 1114111 < uint32(q) {
		bW = 3796
		goto C
	}
	mV = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(q)>>10)&4194302)+uint32(_consts[92]))))
	mW = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(q)>>4)&126+mV<<1)+uint32(_consts[93]))))
	bW = q&31 + mW<<2
C:
	mX = int32(*(*uint16)(unsafe.Add(a, uint32(bW<<1)+uint32(_consts[93]))))
	dV = mX & 31
c2:
	if 22 < dV {
		goto c3
	}
	bX = dV
c4:
	if dU&255 == 10 {
		goto c5
	}
	if bX&255 == 7 {
		goto c6
	}
	h7 = dU
c7:
	bY = h7
S:
	if a9 < dT {
		bV = a9
		dU = bY
		goto cX
	}
	switch bY & 255 {
	case 0:
		goto c8
	default:
	case 10:
		aG = ab
		ba = dS
		goto m
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(m0)+4)) = 1
	aG = ab
	ba = 0
	goto m
cY:
	mR = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	h5 = m.T0[h4].(func(*base.Module, int32, int32) int32)(m, mR, q)
	a = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	if h5 != 23 {
		dV = h5
		goto c2
	}
	goto cZ
c0:
	mT = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(q)>>4)&268435454)+uint32(_consts[93]))))
	bW = q&31 + mT<<2
	goto C
c1:
	if uint32(q) < 56320 {
		goto c9
	}
	h6 = 0
da:
	mU = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(q)>>4)&268435454+h6)+uint32(_consts[93]))))
	bW = q&31 + mU<<2
	goto C
c9:
	h6 = 640
	goto da
c3:
	bX = 10
	goto c4
c5:
	if 14 <= uint32(bX&255) {
		bY = 10
		goto S
	}
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(bX&15)+uint32(_consts[95]))))
	bY = mY
	goto S
c6:
	h7 = 10
	goto c7
c8:
	h8 = 0
	mZ = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(mZ)+4)) = h8
	aG = ab
	ba = h8
	goto m
aJ:
	h9 = 0
	aK = h9
	b5 = -1
	b6 = aG
	b7 = h9
	goto x
aK:
	m1 = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	ig = m.T0[ie].(func(*base.Module, int32, int32) int32)(m, m1, g)
	a = m.M
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	if ig != 23 {
		dX = ig
		goto aO
	}
	goto aL
aM:
	m3 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>4)&268435454)+uint32(_consts[93]))))
	bZ = g&31 + m3<<2
	goto v
aN:
	if uint32(g) < 56320 {
		goto db
	}
	ih = 0
dc:
	m4 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>4)&268435454+ih)+uint32(_consts[93]))))
	bZ = g&31 + m4<<2
	goto v
db:
	ih = 640
	goto dc
aP:
	dZ = 10
	goto aQ
aR:
	m8 = 18
	*(*uint8)(unsafe.Add(a, uint32(i+a6-2))) = uint8(m8)
	j = ij | 262144
	goto aS
K:
	L = ae + 1
	goto J
g:
	if i < F {
		bb = ag
		ac = i
		ad = ah
		u = ai
		f = aj
		ae = L
		goto n
	}
	aH = ag
	aI = bc
	aJ = ah
	b4 = ai
	ak = aj
	goto w
aT:
	d0 = 0
	switch u - 1 {
	case 0:
		goto dd
	case 1:
	default:
		ag = j
		ah = d0
		ai = u
		aj = f
		goto g
	}
	if f < 126 {
		goto de
	}
	il = j
df:
	ag = il
	ah = d0
	ai = 3
	aj = f
	goto g
dd:
	ik = 0
	m9 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	na = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(m9+na<<3-4))) = ik
	ag = j
	ah = d0
	ai = ik
	aj = f
	goto g
de:
	il = j | 1048576
	goto df
aU:
	switch u - 1 {
	case 0:
		goto dg
	case 1:
		goto dh
	default:
		bf = j
		bg = u
	}
D:
	if af == 13 {
		goto di
	}
	d1 = bc
dj:
	in = 1
	if i < F {
		bb = bf
		ac = i
		bc = d1
		ad = in
		u = bg
		ae = L
		goto n
	}
	aH = bf
	aI = d1
	aJ = in
	b4 = bg
	ak = f
	goto w
dh:
	im = 3
	if 125 < f {
		bf = j
		bg = im
		goto D
	}
	nd = *(*int32)(unsafe.Add(a, uint32(Z+512+f<<2)))
	ne = 21
	*(*uint8)(unsafe.Add(a, uint32(a6+nd))) = uint8(ne)
	bf = j | 2097152
	bg = im
	goto D
dg:
	nb = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	nc = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(nb+nc<<3-4))) = 1
	bf = j
	bg = 0
	goto D
di:
	d1 = dY
	goto dj
E:
	if i < F {
		bb = b1
		ac = i
		u = b2
		f = b3
		ae = L
		goto n
	}
	aH = b1
	aI = bc
	aJ = ad
	b4 = b2
	ak = b3
	goto w
aV:
	io = f + 1
	if f <= 124 {
		goto dk
	}
dl:
	if af == 19 {
		goto dm
	}
	iq = 3
dn:
	b1 = j
	b2 = iq
	b3 = io
	goto E
dk:
	ip = io << 2
	*(*int32)(unsafe.Add(a, uint32(Z+ip))) = u
	*(*int32)(unsafe.Add(a, uint32(Z+512+ip))) = dY
	goto dl
dm:
	nf = 20
	*(*uint8)(unsafe.Add(a, uint32(ii))) = uint8(nf)
	iq = 2
	goto dn
F:
	iv = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	iw = iv + d4<<3
	*(*int32)(unsafe.Add(a, uint32(iw-8))) = i
	if base.B2i32(ad&255 == 1)&dR != 0 {
		goto do
	}
dp:
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ni&4 != 0 {
		goto dq
	}
dr:
	if d3 == 0 {
		ag = j
		ah = ad
		ai = u
		aj = f
		goto g
	}
	ix = d4 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = ix
	if ia == iv {
		goto ds
	}
	b0 = ix << 4
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if d9 == 0 {
		goto dt
	}
	nn = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if b0 <= nn {
		iA = d9
		goto du
	}
	eb = Fn25473(m, d9, b0)
	a = m.M
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	if eb == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = eb
	iz = eb
dv:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b0
	iA = iz
du:
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = iA
T:
	if 254 <= uint32(aF&255) {
		goto dw
	}
	nr = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	ns = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	*(*int32)(unsafe.Add(a, uint32(nr+ns<<3-4))) = nt
	ag = j
	ah = ad
	ai = 0
	aj = -1
	goto g
aW:
	it = base.B2i32(i < F)
	if g != 13 {
		d3 = it
		goto F
	}
	if F <= i {
		d3 = it
		goto F
	}
	iu = 1
	nh = int32(*(*uint16)(unsafe.Add(a, uint32(bU+i<<(uint(iu)%32)))))
	if nh != 10 {
		d3 = iu
		goto F
	}
	goto aY
aX:
	if f < 126 {
		goto dx
	}
	ir = j
dy:
	if u == 2 {
		goto dz
	}
	d2 = j
dA:
	if f < 0 {
		b1 = d2
		b2 = u
		b3 = f
		goto E
	}
	if f <= 125 {
		goto dB
	}
	is = u
dC:
	b1 = d2
	b2 = is
	b3 = f - 1
	goto E
dx:
	ir = j | 1048576
	goto dy
dz:
	d2 = ir
	goto dA
dB:
	ng = *(*int32)(unsafe.Add(a, uint32(Z+f<<2)))
	is = ng
	goto dC
do:
	*(*int32)(unsafe.Add(a, uint32(iw-4))) = 1
	goto dp
dq:
	*(*int32)(unsafe.Add(a, uint32(l0)+348)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	goto dr
q:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto e
ds:
	if d4 < 10 {
		goto T
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if d5 == 0 {
		goto dD
	}
	nk = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if 159 < nk {
		d8 = d5
		goto dE
	}
	d7 = Fn25473(m, d5, 160)
	a = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	if d7 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d7
	iy = d7
dF:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 160
	d8 = iy
dE:
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = d8
	base.MemoryCopy(m, d8, ia, int32(80))
	goto T
dD:
	d6 = Fn25472(m, 160)
	a = m.M
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d6
	if d6 != 0 {
		iy = d6
		goto dF
	}
	goto q
dt:
	ea = Fn25472(m, b0)
	a = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ea
	if ea != 0 {
		iz = ea
		goto dv
	}
	goto q
dw:
	np = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	nq = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(np+nq<<3-4))) = ab
	ag = j
	ah = ab
	ai = 1
	aj = -1
	goto g
aZ:
	iB = 2
	goto a0
a1:
	ec = iC
	goto a2
a4:
	aK = aH | 1048576
	b5 = aI
	b6 = aJ
	b7 = L
	goto x
a5:
	nw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F <= nw {
		goto L
	}
	nx = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = nx - 1
	goto L
a6:
	nA = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	nB = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(nA+nB<<3-4))) = 1
	goto a7
a8:
	nC = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+4))
	*(*uint8)(unsafe.Add(a, uint32(l0)+93)) = uint8(nD)
	goto a9
ba:
	iJ = iI
	iK = aK
	aL = iH + 28
dG:
	nE = *(*int32)(unsafe.Add(a, uint32(aL)))
	b9 = 1
	ca = 2
	nF = *(*int32)(unsafe.Add(a, uint32(nE&b9<<(uint(ca)%32))+uint32(_consts[94])))
	nG = *(*int32)(unsafe.Add(a, uint32(aL-8)))
	nH = *(*int32)(unsafe.Add(a, uint32(nG&b9<<(uint(ca)%32))+uint32(_consts[94])))
	nI = *(*int32)(unsafe.Add(a, uint32(aL-16)))
	nJ = *(*int32)(unsafe.Add(a, uint32(nI&b9<<(uint(ca)%32))+uint32(_consts[94])))
	nK = *(*int32)(unsafe.Add(a, uint32(aL-24)))
	nL = *(*int32)(unsafe.Add(a, uint32(nK&b9<<(uint(ca)%32))+uint32(_consts[94])))
	ee = nF | (nH | (nJ | (nL | iK)))
	ef = iJ + 4
	if b8&2147483644 != ef {
		iJ = ef
		iK = ee
		aL = aL + 32
		goto dG
	}
	if iG == 0 {
		cb = ee
		goto M
	}
	iL = ef
	iM = ee
	goto bb
dH:
	kq = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if kq <= 5 {
		goto dI
	}
	kr = l0 - -64
	ks = kq << 4
	pq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if pq < ks {
		goto dJ
	}
dK:
	pt = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = pt
dL:
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = kt
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = t
	switch t {
	case 0:
		goto dM
	case 1:
		goto dN
	default:
	}
	pu = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	switch pu {
	case 0:
		goto dO
	case 1:
		goto dP
	case 2:
		goto dQ
	default:
	case 4:
		goto dR
	case 5:
		goto dS
	case 6:
		goto dT
	}
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	nS = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = nS
	al = 0
	nT = m.G0
	b = nT - 2800
	m.G0 = b
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	if nU != 0 {
		goto dU
	}
dV:
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	cf = nW
dW:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	iV = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = bi
	nZ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bi < nZ {
		t = bi
		goto b
	}
	if bh&2154498 == 0 {
		goto dX
	}
dY:
	if bh&26220581 == 0 {
		goto dZ
	}
	iW = 2
	n0 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if iW <= n0 {
		goto d0
	}
	if bh&7985152 == 0 {
		goto d1
	}
	H = b + 268
	co = 0
	*(*int32)(unsafe.Add(a, uint32(H)+500)) = co
	*(*int32)(unsafe.Add(a, uint32(H)+492)) = co
	*(*int32)(unsafe.Add(a, uint32(H))) = l0
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	if jp != 0 {
		goto d2
	}
d3:
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	jt = oq
d4:
	*(*uint8)(unsafe.Add(a, uint32(H)+504)) = uint8(jt)
	if jp != 0 {
		goto d5
	}
d6:
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	jx = ou
d7:
	*(*int32)(unsafe.Add(a, uint32(H)+496)) = 0
	eI = jx & 1
	*(*int32)(unsafe.Add(a, uint32(H)+508)) = eI
	*(*uint8)(unsafe.Add(a, uint32(H)+505)) = uint8(eI)
	*(*uint8)(unsafe.Add(a, uint32(H)+506)) = uint8(eI)
	jy = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if jy != 0 {
		goto d8
	}
	jz = b + 272
	jA = 20
d9:
	*(*int32)(unsafe.Add(a, uint32(H)+488)) = jA
	*(*int32)(unsafe.Add(a, uint32(H)+484)) = jz
	jB = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	oz = base.B2i32(jB == 1) | base.B2i32(jB == 6)
	*(*uint8)(unsafe.Add(a, uint32(H)+2528)) = uint8(oz)
	oA = cf & 255
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(oA)
	if cg <= 0 {
		ap = al
		goto U
	}
	ct = b + 764
	jC = 0
	c = cf
	e = cf
	k = jC
	l = jC
	P = al
	h = T
	s = al
	o = al
	v = T
ea:
	bk = k + iV
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	switch bl - 7 {
	case 0:
		goto eb
	default:
	case 4, 5, 7, 8:
		goto ec
	case 9:
		goto ed
	case 11:
		goto ee
	case 13, 14:
		goto ef
	case 15:
		goto eg
	}
	ke = 127
	kf = c & ke
	kg = e & ke
	if kf != kg {
		goto eh
	}
	kj = P
ei:
	*(*uint8)(unsafe.Add(a, uint32(k+O))) = uint8(c)
	pj = Fn26070(m, b+268, k)
	a = m.M
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	if pj == 0 {
		goto ej
	}
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	kk = int32(int64(int32(1)<<(uint(pl)%32)) | int64(kj))
	kl = s
ek:
	w = c
	x = c
	y = l
	p = kk
	z = h
	A = kl
	B = o
	C = v
c:
	km = k + 1
	if km != cg {
		c = w
		e = x
		k = km
		l = y
		P = p
		h = z
		s = A
		o = B
		v = C
		goto ea
	}
	if p&8380376 == 0 {
		ap = p
		goto U
	}
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	pn = *(*int32)(unsafe.Add(a, uint32(pm&1<<2)+uint32(_consts[94])))
	ap = pn | p
U:
	po = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	kn = 0
	ko = ap | int32(uint32(ap&128)>>7)&base.B2i32(po != kn)
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = ko
	if ap&2154498 == kn {
		goto el
	}
em:
	if ko&26220581 != 0 {
		goto en
	}
	kp = 1
eo:
	t = kp
b:
	m.G0 = b + 2800
	pp = *(*int32)(unsafe.Add(a, uint32(l4)))
	if pp <= 0 {
		goto dH
	}
	goto e
ep:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if cd <= 0 {
		ce = al
		goto V
	}
	ei = al
	ej = eh
eq:
	nX = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 0 < nX {
		ce = ei
		goto V
	}
	iS = ei + 1
	if cd != iS {
		ei = iS
		ej = ej + 8
		goto eq
	}
	ce = cd
V:
	iT = cd - 1
	if ce < iT {
		goto er
	}
	iU = iT
es:
	nY = *(*int32)(unsafe.Add(a, uint32(eh+iU<<3)+4))
	cf = nY
	goto dW
dU:
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	nV = *(*int32)(unsafe.Add(a, uint32(eh)))
	if nV <= 0 {
		goto ep
	}
	goto dV
er:
	iU = ce
	goto es
dX:
	if bh&32 == 0 {
		t = bi
		goto b
	}
	if bh&6103000 == 0 {
		t = bi
		goto b
	}
	goto dY
dZ:
	t = 1
	goto b
d0:
	iX = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if iX <= 0 {
		t = iW
		goto b
	}
	iY = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	el = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 0 < el {
		goto et
	}
	em = iX
eu:
	en = 2
	if em < en {
		t = en
		goto b
	}
	iZ = 1
	eo = 12
	i0 = em
ev:
	n3 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	ep = n3 + eo
	i1 = *(*int32)(unsafe.Add(a, uint32(ep-4)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep-12)))
	if eq < i1 {
		goto ew
	}
	er = i0
ex:
	i3 = iZ + 1
	if i3 < er {
		iZ = i3
		eo = eo + 8
		i0 = er
		goto ev
	}
	t = en
	goto b
et:
	if el != 0 {
		goto ey
	}
ez:
	n2 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	em = n2
	goto eu
ey:
	n1 = *(*int32)(unsafe.Add(a, uint32(iY)+4))
	base.MemoryFill(m, O, n1, el)
	goto ez
ew:
	i2 = i1 - eq
	if i2 != 0 {
		goto eA
	}
eB:
	n5 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	er = n5
	goto ex
eA:
	n4 = *(*int32)(unsafe.Add(a, uint32(ep)))
	base.MemoryFill(m, O+eq, n4, i2)
	goto eB
d1:
	G = b + 268
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(G)+500)) = ch
	*(*int32)(unsafe.Add(a, uint32(G)+492)) = ch
	*(*int32)(unsafe.Add(a, uint32(G))) = l0
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	if i4 != 0 {
		goto eC
	}
eD:
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	i8 = n7
eE:
	*(*uint8)(unsafe.Add(a, uint32(G)+504)) = uint8(i8)
	if i4 != 0 {
		goto eF
	}
eG:
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	jc = ob
eH:
	*(*int32)(unsafe.Add(a, uint32(G)+496)) = 0
	ey = jc & 1
	*(*int32)(unsafe.Add(a, uint32(G)+508)) = ey
	*(*uint8)(unsafe.Add(a, uint32(G)+505)) = uint8(ey)
	*(*uint8)(unsafe.Add(a, uint32(G)+506)) = uint8(ey)
	jd = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if jd != 0 {
		goto eI
	}
	je = b + 272
	jf = 20
eJ:
	*(*int32)(unsafe.Add(a, uint32(G)+488)) = jf
	*(*int32)(unsafe.Add(a, uint32(G)+484)) = je
	jg = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	og = base.B2i32(jg == 1) | base.B2i32(jg == 6)
	*(*uint8)(unsafe.Add(a, uint32(G)+2528)) = uint8(og)
	jh = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if 0 < jh {
		goto eK
	}
eL:
	t = 2
	goto b
eM:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if ci <= 0 {
		goto eN
	}
	et = es
	eu = ch
eO:
	n8 = *(*int32)(unsafe.Add(a, uint32(et)))
	if 0 < n8 {
		cj = eu
		goto W
	}
	i5 = eu + 1
	if ci != i5 {
		et = et + 8
		eu = i5
		goto eO
	}
	cj = ci
W:
	i6 = ci - 1
	if cj < i6 {
		goto eP
	}
	i7 = i6
eQ:
	n9 = *(*int32)(unsafe.Add(a, uint32(es+i7<<3)+4))
	i8 = n9
	goto eE
eC:
	es = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	n6 = *(*int32)(unsafe.Add(a, uint32(es)))
	if n6 <= 0 {
		goto eM
	}
	goto eD
eN:
	cj = ch
	goto W
eP:
	i7 = cj
	goto eQ
eR:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if ck <= 0 {
		goto eS
	}
	ew = ev
	ex = 0
eT:
	oc = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 0 < oc {
		cl = ex
		goto X
	}
	i9 = ex + 1
	if ck != i9 {
		ew = ew + 8
		ex = i9
		goto eT
	}
	cl = ck
X:
	ja = ck - 1
	if cl < ja {
		goto eU
	}
	jb = ja
eV:
	od = *(*int32)(unsafe.Add(a, uint32(ev+jb<<3)+4))
	jc = od
	goto eH
eF:
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	oa = *(*int32)(unsafe.Add(a, uint32(ev)))
	if oa <= 0 {
		goto eR
	}
	goto eG
eS:
	cl = 0
	goto X
eU:
	jb = cl
	goto eV
eI:
	oe = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	of = base.I32_div_u_s(oe, int32(24))
	je = jd
	jf = of
	goto eJ
eK:
	ji = jh
	bj = al
eW:
	jj = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if bj != 0 {
		goto eX
	}
	cm = 0
eY:
	jk = jj + bj<<3
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	if cm < jl {
		goto eZ
	}
	eB = ji
e0:
	jo = bj + 1
	if jo < eB {
		ji = eB
		bj = jo
		goto eW
	}
	goto eL
eX:
	oh = *(*int32)(unsafe.Add(a, uint32(jj+bj<<3-8)))
	cm = oh
	goto eY
eZ:
	ez = *(*int32)(unsafe.Add(a, uint32(jk)+4))
	jm = 1
	eA = ez & jm
	cn = ek + cm<<(uint(jm)%32)
	aM = cm
e1:
	*(*uint8)(unsafe.Add(a, uint32(aM+O))) = uint8(ez)
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(aM+iV))))
	switch oi - 7 {
	case 0:
		goto e2
	default:
	case 11:
		goto j
	}
	om = Fn26070(m, b+268, aM)
	a = m.M
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	if om != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	t = 0
	goto b
e3:
	oo = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	eB = oo
	goto e0
j:
	jn = aM + 1
	if jl != jn {
		cn = cn + 2
		aM = jn
		goto e1
	}
	goto e3
e2:
	if cg <= aM+1 {
		goto j
	}
	oj = int32(*(*uint16)(unsafe.Add(a, uint32(cn))))
	if oj == 13 {
		goto e4
	}
e5:
	*(*uint8)(unsafe.Add(a, uint32(b)+774)) = uint8(eA)
	*(*uint8)(unsafe.Add(a, uint32(b)+772)) = uint8(ez)
	ol = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+770)) = uint16(ol)
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = eA
	*(*uint8)(unsafe.Add(a, uint32(b)+773)) = uint8(eA)
	goto j
e4:
	ok = int32(*(*uint16)(unsafe.Add(a, uint32(cn+2))))
	if ok == 10 {
		goto j
	}
	goto e5
e6:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if cp <= 0 {
		goto e7
	}
	eD = eC
	eE = co
e8:
	or = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 0 < or {
		cq = eE
		goto Y
	}
	jq = eE + 1
	if cp != jq {
		eD = eD + 8
		eE = jq
		goto e8
	}
	cq = cp
Y:
	jr = cp - 1
	if cq < jr {
		goto e9
	}
	js = jr
fa:
	os = *(*int32)(unsafe.Add(a, uint32(eC+js<<3)+4))
	jt = os
	goto d4
d2:
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	op = *(*int32)(unsafe.Add(a, uint32(eC)))
	if op <= 0 {
		goto e6
	}
	goto d3
e7:
	cq = co
	goto Y
e9:
	js = cq
	goto fa
fb:
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if cr <= 0 {
		goto fc
	}
	eG = eF
	eH = 0
fd:
	ov = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 0 < ov {
		cs = eH
		goto Z
	}
	ju = eH + 1
	if cr != ju {
		eG = eG + 8
		eH = ju
		goto fd
	}
	cs = cr
Z:
	jv = cr - 1
	if cs < jv {
		goto fe
	}
	jw = jv
ff:
	ow = *(*int32)(unsafe.Add(a, uint32(eF+jw<<3)+4))
	jx = ow
	goto d7
d5:
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	ot = *(*int32)(unsafe.Add(a, uint32(eF)))
	if ot <= 0 {
		goto fb
	}
	goto d6
fc:
	cs = 0
	goto Z
fe:
	jw = cs
	goto ff
d8:
	ox = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	oy = base.I32_div_u_s(ox, int32(24))
	jz = jy
	jA = oy
	goto d9
ee:
	*(*uint8)(unsafe.Add(a, uint32(k+O))) = uint8(e)
	w = c
	x = e
	y = l
	p = P | 262144
	z = h
	A = s
	B = o
	C = v
	goto c
eb:
	eV = P | 128
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	if o0 != 0 {
		goto fg
	}
fh:
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	ka = o2
fi:
	*(*uint8)(unsafe.Add(a, uint32(k+O))) = uint8(ka)
	cD = k + 1
	if cg <= cD {
		goto fj
	}
	o5 = int32(*(*uint16)(unsafe.Add(a, uint32(ek+k<<1))))
	if o5 != 13 {
		goto aa
	}
	o6 = int32(*(*uint16)(unsafe.Add(a, uint32(ek+cD<<1))))
	if o6 != 10 {
		goto aa
	}
	w = c
	x = e
	y = l
	p = eV
	z = h
	A = s
	B = o
	C = v
	goto c
eg:
	if (c^e)&127 != 0 {
		goto fk
	}
	cy = P
fl:
	if s != 0 {
		goto fm
	}
	if o != 0 {
		goto fn
	}
	oX = 9
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(oX)
	j5 = 0
	cz = l
	eQ = cy
	eR = h
	eS = j5
	eT = v
	eU = j5
ab:
	j6 = 1
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(b+cz<<(uint(j6)%32)))))
	oY = cA & 127
	*(*uint8)(unsafe.Add(a, uint32(k+O))) = uint8(oY)
	oZ = *(*int32)(unsafe.Add(a, uint32(cA&j6<<2)+uint32(_consts[94])))
	w = cA
	x = cA
	y = cz
	p = eQ | oZ | 1024
	z = eR
	A = eU
	B = eS
	C = eT
	goto c
ef:
	jO = 127
	cw = c & jO
	*(*uint8)(unsafe.Add(a, uint32(k+O))) = uint8(cw)
	oE = *(*int32)(unsafe.Add(a, uint32(c&1<<2)+uint32(_consts[94])))
	jP = P | oE
	jQ = e & jO
	if jQ == cw {
		goto fo
	}
	oF = *(*int32)(unsafe.Add(a, uint32(b)+268))
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+72))
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(oG+h))))
	if int32(1)<<(uint(oH)%32)&7864320 == 0 {
		goto fp
	}
fq:
	eL = jP | -2147482624
fr:
	jS = 1
	if bl == 20 {
		goto fs
	}
	aN = cw + jS | jS
ft:
	if 125 < uint32(aN) {
		goto G
	}
	if s != 0 {
		goto G
	}
	if v != 0 {
		goto G
	}
	jT = 1
	jU = o + jT
	oK = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if oK <= o {
		goto fu
	}
fv:
	jV = *(*int32)(unsafe.Add(a, uint32(b)+760))
	Q = ct + jV<<4
	oL = 10
	*(*uint8)(unsafe.Add(a, uint32(Q)+10)) = uint8(oL)
	cx = 1
	eM = aN & cx
	*(*uint8)(unsafe.Add(a, uint32(Q)+26)) = uint8(eM)
	*(*uint8)(unsafe.Add(a, uint32(Q)+24)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = eM
	*(*uint8)(unsafe.Add(a, uint32(Q)+25)) = uint8(eM)
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = eN
	jW = l + cx
	oM = aN | 256
	*(*uint16)(unsafe.Add(a, uint32(b+jW<<(uint(cx)%32)))) = uint16(oM)
	jX = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+6)))
	*(*uint16)(unsafe.Add(a, uint32(Q)+22)) = uint16(jX)
	*(*uint16)(unsafe.Add(a, uint32(Q)+20)) = uint16(jX)
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = jV + cx
	w = aN
	x = c
	y = jW
	p = int32(int64(jT<<(uint(bl)%32)) | int64(eL))
	z = k
	A = eN
	B = jU
	C = eN
	goto c
ac:
	w = jK
	x = e
	y = jL
	p = jM
	z = k
	A = jN
	B = o
	C = 0
	goto c
ed:
	*(*uint8)(unsafe.Add(a, uint32(k+O))) = uint8(e)
	bm = P | 262144
	if s != 0 {
		w = c
		x = e
		y = l
		p = bm
		z = h
		A = s
		B = o
		C = v
		goto c
	}
	if v != 0 {
		goto fw
	}
	cv = 0
	if l == cv {
		goto fx
	}
	oC = int32(*(*uint16)(unsafe.Add(a, uint32(b+l<<1))))
	if 255 < uint32(oC) {
		goto fy
	}
	jI = 1
	jJ = l - jI
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(b+jJ<<(uint(jI)%32)))))
	jK = oD
	jL = jJ
	jM = bm
	jN = cv
	goto ac
ec:
	*(*uint8)(unsafe.Add(a, uint32(k+O))) = uint8(e)
	jD = P | 262144
	if uint32(bl) <= 12 {
		goto fz
	}
	jE = 1
	cu = c&127 + jE | jE
fA:
	if 125 < uint32(cu) {
		goto H
	}
	if s != 0 {
		goto H
	}
	if v != 0 {
		goto H
	}
	switch bl - 12 {
	case 0, 3:
		goto fB
	default:
		eJ = cu
	}
fC:
	jF = 1
	jG = l + jF
	oB = eJ & 255
	*(*uint16)(unsafe.Add(a, uint32(b+jG<<(uint(jF)%32)))) = uint16(oB)
	jK = eJ
	jL = jG
	jM = jD
	jN = 0
	goto ac
H:
	w = c
	x = e
	y = l
	p = jD
	z = h
	A = s
	B = o
	C = v + base.B2i32(s == 0)
	goto c
fz:
	cu = (c + 2) & 126
	goto fA
fB:
	eJ = cu | -128
	goto fC
fw:
	w = c
	x = e
	y = l
	p = bm
	z = h
	A = 0
	B = o
	C = v - 1
	goto c
fx:
	jH = 0
	w = c
	x = e
	y = jH
	p = bm
	z = h
	A = cv
	B = o
	C = jH
	goto c
fy:
	w = c
	x = e
	y = l
	p = bm
	z = h
	A = cv
	B = o
	C = 0
	goto c
fo:
	eL = jP | 1024
	goto fr
fp:
	oI = *(*int32)(unsafe.Add(a, uint32(b)+760))
	am = ct + oI<<4
	*(*uint8)(unsafe.Add(a, uint32(am)+8)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(am))) = h
	oJ = int32(*(*uint16)(unsafe.Add(a, uint32(am)+4)))
	*(*uint16)(unsafe.Add(a, uint32(am)+6)) = uint16(oJ)
	if uint32(jQ) < uint32(cw) {
		goto fD
	}
	jR = e
fE:
	eK = jR & 1
	*(*uint8)(unsafe.Add(a, uint32(am)+10)) = uint8(eK)
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = eK
	*(*uint8)(unsafe.Add(a, uint32(am)+9)) = uint8(eK)
	goto fq
fD:
	jR = c
	goto fE
G:
	oN = 9
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(oN)
	kk = eL
	kl = s + 1
	goto ek
fs:
	aN = (c + 2) & 126
	goto ft
fu:
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = jU
	goto fv
fk:
	oO = *(*int32)(unsafe.Add(a, uint32(b)+268))
	oP = *(*int32)(unsafe.Add(a, uint32(oO)+72))
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(oP+h))))
	if int32(1)<<(uint(oQ)%32)&7864320 == 0 {
		goto fF
	}
fG:
	cy = P | -2147483648
	goto fl
fF:
	oR = *(*int32)(unsafe.Add(a, uint32(b)+760))
	an = ct + oR<<4
	*(*uint8)(unsafe.Add(a, uint32(an)+8)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(an))) = h
	oS = int32(*(*uint16)(unsafe.Add(a, uint32(an)+4)))
	*(*uint16)(unsafe.Add(a, uint32(an)+6)) = uint16(oS)
	jY = 127
	if uint32(e&jY) < uint32(c&jY) {
		goto fH
	}
	jZ = e
fI:
	eO = jZ & 1
	*(*uint8)(unsafe.Add(a, uint32(an)+10)) = uint8(eO)
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = eO
	*(*uint8)(unsafe.Add(a, uint32(an)+9)) = uint8(eO)
	goto fG
fH:
	jZ = c
	goto fI
fm:
	oT = 9
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(oT)
	cz = l
	eQ = cy
	eR = h
	eS = o
	eT = v
	eU = s - 1
	goto ab
fn:
	eP = b + l<<1
	j0 = l
fJ:
	j1 = j0 - 1
	oU = int32(*(*uint16)(unsafe.Add(a, uint32(eP))))
	if uint32(oU) < 256 {
		eP = eP - 2
		j0 = j1
		goto fJ
	}
	oV = *(*int32)(unsafe.Add(a, uint32(b)+760))
	j2 = 1
	j3 = oV - j2
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = j3
	oW = 10
	*(*uint8)(unsafe.Add(a, uint32(j3<<4+b+774))) = uint8(oW)
	j4 = 0
	cz = j1
	eQ = cy | 4194304
	eR = k
	eS = o - j2
	eT = j4
	eU = j4
	goto ab
fK:
	eX = 0
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if cB <= eX {
		cC = eX
		goto ad
	}
	eY = eW
	eZ = eX
fL:
	o3 = *(*int32)(unsafe.Add(a, uint32(eY)))
	if k < o3 {
		cC = eZ
		goto ad
	}
	j7 = eZ + 1
	if cB != j7 {
		eY = eY + 8
		eZ = j7
		goto fL
	}
	cC = cB
ad:
	j8 = cB - 1
	if cC < j8 {
		goto fM
	}
	j9 = j8
fN:
	o4 = *(*int32)(unsafe.Add(a, uint32(eW+j9<<3)+4))
	ka = o4
	goto fi
fg:
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	o1 = *(*int32)(unsafe.Add(a, uint32(eW)))
	if o1 <= k {
		goto fK
	}
	goto fh
fM:
	j9 = cC
	goto fN
fj:
	w = c
	x = e
	y = l
	p = eV
	z = h
	A = s
	B = o
	C = v
	goto c
aa:
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	if o7 != 0 {
		goto fO
	}
fP:
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	aO = o9
fQ:
	bn = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+770)) = uint16(bn)
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+772)) = uint8(aO)
	e4 = aO & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+774)) = uint8(e4)
	pc = aO & 255
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(pc)
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = e4
	*(*uint8)(unsafe.Add(a, uint32(b)+773)) = uint8(e4)
	w = aO
	x = aO
	y = bn
	p = eV
	z = h
	A = bn
	B = bn
	C = bn
	goto c
fR:
	e1 = 0
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if cE <= e1 {
		cF = e1
		goto ae
	}
	e2 = e0
	e3 = e1
fS:
	pa = *(*int32)(unsafe.Add(a, uint32(e2)))
	if cD < pa {
		cF = e3
		goto ae
	}
	kb = e3 + 1
	if cE != kb {
		e2 = e2 + 8
		e3 = kb
		goto fS
	}
	cF = cE
ae:
	kc = cE - 1
	if cF < kc {
		goto fT
	}
	kd = kc
fU:
	pb = *(*int32)(unsafe.Add(a, uint32(e0+kd<<3)+4))
	aO = pb
	goto fQ
fO:
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	o8 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if o8 <= cD {
		goto fR
	}
	goto fP
fT:
	kd = cF
	goto fU
eh:
	pd = *(*int32)(unsafe.Add(a, uint32(b)+268))
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+72))
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(pe+h))))
	if int32(1)<<(uint(pf)%32)&7864320 == 0 {
		goto fV
	}
fW:
	if 0 <= base.I32_extend8_s(c) {
		goto fX
	}
	ki = 24045260
fY:
	pi = *(*int32)(unsafe.Add(a, uint32(c&1<<2+ki)))
	kj = P | pi | -2147483648
	goto ei
fV:
	pg = *(*int32)(unsafe.Add(a, uint32(b)+760))
	ao = ct + pg<<4
	*(*uint8)(unsafe.Add(a, uint32(ao)+8)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(ao))) = h
	ph = int32(*(*uint16)(unsafe.Add(a, uint32(ao)+4)))
	*(*uint16)(unsafe.Add(a, uint32(ao)+6)) = uint16(ph)
	if uint32(kg) < uint32(kf) {
		goto fZ
	}
	kh = e
f0:
	e5 = kh & 1
	*(*uint8)(unsafe.Add(a, uint32(ao)+10)) = uint8(e5)
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = e5
	*(*uint8)(unsafe.Add(a, uint32(ao)+9)) = uint8(e5)
	goto fW
fZ:
	kh = c
	goto f0
fX:
	ki = 24045268
	goto fY
ej:
	t = -1
	goto b
el:
	e6 = 0
	if ap&32 == e6 {
		t = e6
		goto b
	}
	if ap&6103000 == 0 {
		t = e6
		goto b
	}
	goto em
en:
	kp = 2
	goto eo
dI:
	kt = l0 + 248
	goto dL
dJ:
	pr = Fn26065(m, kr, l0+40, 1, ks)
	a = m.M
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	if pr == 0 {
		goto cU
	}
	goto dK
I:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	if qm == 0 {
		bt = bq
		goto r
	}
	if bq&1 == 0 {
		bt = bq
		goto r
	}
	qn = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if 1 < uint32(qn-5) {
		bt = bq
		goto r
	}
	ll = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if ll <= 0 {
		bt = bq
		goto r
	}
	cV = 0
	br = ll
f1:
	qo = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	fI = qo + cV<<3
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(fI)+4)))
	if qp == 0 {
		aQ = br
		goto s
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	if cV != 0 {
		goto f2
	}
	fK = 0
f3:
	if fJ <= fK {
		aQ = br
		goto s
	}
	fL = fJ - 1
	bs = fL
f4:
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(bs+cc))))
	if lm == 0 {
		goto f5
	}
	if int32(1)<<(uint(lm)%32)&8194 != 0 {
		aQ = br
		goto s
	}
	if fK < bs {
		bs = bs - 1
		goto f4
	}
	aQ = br
s:
	lp = cV + 1
	if lp < aQ {
		cV = lp
		br = aQ
		goto f1
	}
	qu = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bt = qu
r:
	if bt&2 != 0 {
		goto f6
	}
	qx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qy = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	lq = qx + qy
f7:
	lr = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = lr
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = lr
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = lq
	goto R
dN:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	goto I
dM:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	goto I
f:
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if 1 < e7 {
		goto af
	}
	px = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if px < 0 {
		goto af
	}
	py = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	if py == 0 {
		goto f8
	}
	kv = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	pz = *(*int32)(unsafe.Add(a, uint32(kv)))
	if pz <= 0 {
		goto f9
	}
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	kw = pB
ga:
	kx = kw & 1
	ky = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	pC = *(*int32)(unsafe.Add(a, uint32(ky)))
	if N <= pC {
		goto gb
	}
	pE = *(*int32)(unsafe.Add(a, uint32(ky+e7<<3-4)))
	e8 = kx
	e9 = pE
ag:
	Fn26067(m, l0, 0, N, e8, e9&1)
	a = m.M
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
gc:
	k6 = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	if 0 < k6 {
		goto gd
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if p8&8248192 == 0 {
		goto k
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if k7 <= 0 {
		goto k
	}
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	k8 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	Y = k7
ah:
	la = 1
	fv = Y - la
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(k8+fv))))
	lb = la << (uint(p9) % 32)
	if lb&8248192 != 0 {
		goto ge
	}
	if Y < 2 {
		goto k
	}
	R = Y - 2
gf:
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(R+k8))))
	fB = int32(1) << (uint(qf) % 32)
	if fB&382976 != 0 {
		goto gg
	}
	if k9 == 0 {
		goto ai
	}
	if fB&128 == 0 {
		goto ai
	}
	fG = 0
aj:
	*(*uint8)(unsafe.Add(a, uint32(R+fu))) = uint8(fG)
	lk = 1
	if lk < R+lk {
		Y = R
		goto ah
	}
k:
	goto I
dO:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 24045132
	goto f
dT:
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if pw&1 != 0 {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 24045244
	goto f
dS:
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if pv&1 != 0 {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 24045212
	goto f
dR:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 24045180
	goto f
dQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 24045164
	goto f
dP:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 24045148
	goto f
gi:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 24045196
	goto f
gh:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 24045228
	goto f
af:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	if pG != 0 {
		goto gj
	}
gk:
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	kC = pI
gl:
	kD = kC & 255
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	if uint32(fd) < uint32(kD) {
		goto gm
	}
	kE = fd
gn:
	kF = 1
	D = 0
	bo = fd
	fe = kE & kF
gp:
	if D <= 0 {
		fj = fe
		goto ak
	}
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(D+cc-1))))
	if pL != 7 {
		fj = fe
		goto ak
	}
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	if pM != 0 {
		goto gq
	}
gr:
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	kJ = pO
gs:
	fj = kJ & 1
ak:
	fk = D + 1
	if N <= fk {
		goto gt
	}
	aP = fk
gu:
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(cG+aP))))
	if kK != bo&255 {
		goto gv
	}
gw:
	kL = aP + 1
	if N != kL {
		aP = kL
		goto gu
	}
	fl = N
	fm = N - kF
gx:
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	if pS != 0 {
		goto gy
	}
gz:
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	cO = fl
	bp = pU
	cP = fm
	fq = 0
al:
	kQ = 127
	if uint32(bo&kQ) < uint32(bp&kQ) {
		goto gA
	}
	kR = bo
gB:
	kS = kR & 1
	if base.I32_extend8_s(bo) < 0 {
		goto gC
	}
	Fn26067(m, l0, D, cO, fj&255, kS)
	a = m.M
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
am:
	if fq != 0 {
		D = cO
		bo = bp
		fe = kS
		goto gp
	}
	goto gc
f8:
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	e8 = ku & 1
	e9 = ku
	goto ag
f9:
	pA = *(*int32)(unsafe.Add(a, uint32(kv+e7<<3-4)))
	kw = pA
	goto ga
gb:
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	e8 = kx
	e9 = pD
	goto ag
gD:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if cH <= 0 {
		goto gE
	}
	fb = 0
	fc = fa
gF:
	pJ = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 0 < pJ {
		cI = fb
		goto an
	}
	kz = fb + 1
	if cH != kz {
		fb = kz
		fc = fc + 8
		goto gF
	}
	cI = cH
an:
	kA = cH - 1
	if cI < kA {
		goto gG
	}
	kB = kA
gH:
	pK = *(*int32)(unsafe.Add(a, uint32(fa+kB<<3)+4))
	kC = pK
	goto gl
gj:
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	pH = *(*int32)(unsafe.Add(a, uint32(fa)))
	if pH <= 0 {
		goto gD
	}
	goto gk
gE:
	cI = 0
	goto an
gG:
	kB = cI
	goto gH
gm:
	kE = kD
	goto gn
gI:
	fg = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if cJ <= fg {
		cK = fg
		goto ao
	}
	fh = ff
	fi = fg
gJ:
	pP = *(*int32)(unsafe.Add(a, uint32(fh)))
	if D < pP {
		cK = fi
		goto ao
	}
	kG = fi + 1
	if cJ != kG {
		fh = fh + 8
		fi = kG
		goto gJ
	}
	cK = cJ
ao:
	kH = cJ - 1
	if cK < kH {
		goto gK
	}
	kI = kH
gL:
	pQ = *(*int32)(unsafe.Add(a, uint32(ff+kI<<3)+4))
	kJ = pQ
	goto gs
gq:
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	pN = *(*int32)(unsafe.Add(a, uint32(ff)))
	if pN <= D {
		goto gI
	}
	goto gr
gK:
	kI = cK
	goto gL
gM:
	kP = 1
	cO = aP
	bp = kK
	cP = aP - kP
	fq = kP
	goto al
gt:
	fl = fk
	fm = D
	goto gx
gv:
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(aP+cc))))
	if int32(1)<<(uint(pR)%32)&382976 == 0 {
		goto gM
	}
	goto gw
gN:
	cL = 0
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if cM <= cL {
		cN = cL
		goto ap
	}
	fo = cL
	fp = fn
gO:
	pV = *(*int32)(unsafe.Add(a, uint32(fp)))
	if N <= pV {
		cN = fo
		goto ap
	}
	kM = fo + 1
	if cM != kM {
		fo = kM
		fp = fp + 8
		goto gO
	}
	cN = cM
ap:
	kN = cM - 1
	if cN < kN {
		goto gP
	}
	kO = kN
gQ:
	pW = *(*int32)(unsafe.Add(a, uint32(fn+kO<<3)+4))
	cO = fl
	bp = pW
	cP = fm
	fq = cL
	goto al
gy:
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	pT = *(*int32)(unsafe.Add(a, uint32(fn)))
	if pT < N {
		goto gN
	}
	goto gz
gP:
	kO = cN
	goto gQ
gA:
	kR = bp
	goto gB
gC:
	if D < cP {
		goto gR
	}
	fr = D
gS:
	kT = fr - D
	kU = (kT + 1) & 3
	if kU != 0 {
		goto gT
	}
	ft = D
gU:
	if uint32(kT) < 3 {
		goto am
	}
	k0 = fr - ft + 1
	aq = cG + ft
gV:
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	cQ = 127
	p0 = pZ & cQ
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(p0)
	k1 = aq + 1
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(k1))))
	p2 = p1 & cQ
	*(*uint8)(unsafe.Add(a, uint32(k1))) = uint8(p2)
	k2 = aq + 2
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(k2))))
	p4 = p3 & cQ
	*(*uint8)(unsafe.Add(a, uint32(k2))) = uint8(p4)
	k3 = aq + 3
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(k3))))
	p6 = p5 & cQ
	*(*uint8)(unsafe.Add(a, uint32(k3))) = uint8(p6)
	k4 = 4
	k5 = k0 - k4
	if k5 != 0 {
		k0 = k5
		aq = aq + k4
		goto gV
	}
	goto am
gR:
	fr = cP
	goto gS
gT:
	fs = D
	kV = kU
gW:
	kW = cG + fs
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(kW))))
	pY = pX & 127
	*(*uint8)(unsafe.Add(a, uint32(kW))) = uint8(pY)
	kX = 1
	kY = fs + kX
	kZ = kV - kX
	if kZ != 0 {
		fs = kY
		kV = kZ
		goto gW
	}
	ft = kY
	goto gU
gd:
	*(*int32)(unsafe.Add(a, uint32(l4))) = k6
	goto e
ge:
	if k9 != 0 {
		goto gX
	}
gY:
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	if qa != 0 {
		goto gZ
	}
g0:
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	fA = qc
aq:
	*(*uint8)(unsafe.Add(a, uint32(fv+fu))) = uint8(fA)
	if 1 < Y {
		Y = fv
		goto ah
	}
	goto k
gX:
	if lb&128 != 0 {
		fA = 0
		goto aq
	}
	goto gY
g1:
	fx = 0
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if cR <= fx {
		cS = fx
		goto ar
	}
	fy = fw
	fz = fx
g2:
	qd = *(*int32)(unsafe.Add(a, uint32(fy)))
	if Y <= qd {
		cS = fz
		goto ar
	}
	lc = fz + 1
	if cR != lc {
		fy = fy + 8
		fz = lc
		goto g2
	}
	cS = cR
ar:
	ld = cR - 1
	if cS < ld {
		goto g3
	}
	le = ld
g4:
	qe = *(*int32)(unsafe.Add(a, uint32(fw+le<<3)+4))
	fA = qe
	goto aq
gZ:
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	qb = *(*int32)(unsafe.Add(a, uint32(fw)))
	if qb < Y {
		goto g1
	}
	goto g0
g3:
	le = cS
	goto g4
as:
	fH = 1
	if uint32(fH) < uint32(R+fH) {
		R = R - fH
		goto gf
	}
	goto k
gg:
	lf = R + fu
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(lf+1))))
	*(*uint8)(unsafe.Add(a, uint32(lf))) = uint8(qg)
	goto as
ai:
	if fB&384 == 0 {
		goto as
	}
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	if qh != 0 {
		goto g5
	}
g6:
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	fG = qj
	goto aj
g7:
	fD = 0
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if cT <= fD {
		cU = fD
		goto at
	}
	fE = fC
	fF = fD
g8:
	qk = *(*int32)(unsafe.Add(a, uint32(fE)))
	if lg <= qk {
		cU = fF
		goto at
	}
	lh = fF + 1
	if cT != lh {
		fE = fE + 8
		fF = lh
		goto g8
	}
	cU = cT
at:
	li = cT - 1
	if cU < li {
		goto g9
	}
	lj = li
ha:
	ql = *(*int32)(unsafe.Add(a, uint32(fC+lj<<3)+4))
	fG = ql
	goto aj
g5:
	lg = R + 1
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	qi = *(*int32)(unsafe.Add(a, uint32(fC)))
	if qi < lg {
		goto g7
	}
	goto g6
g9:
	lj = cU
	goto ha
f2:
	qq = *(*int32)(unsafe.Add(a, uint32(fI-8)))
	fK = qq
	goto f3
f5:
	if bs < fL {
		goto hb
	}
	lo = fL
hc:
	Fn26068(m, l0, lo, 4)
	a = m.M
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	qt = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	aQ = qt
	goto s
hb:
	fM = fJ
hd:
	ln = fM - 1
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(fM+(cc-1)))))
	if qr == 7 {
		fM = ln
		goto hd
	}
	lo = ln
	goto hc
f6:
	qv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qw = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	lq = qv - qw
	goto f7
}
func Fn28042(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, b, c int32
	if l0 == 0 {
		goto b
	}
	a = 16
	b = int32(uint32(l0) >> (uint(a) % 32))
	if l0-b<<(uint(a)%32) != 0 {
		goto a
	}
	if l0 < 0 {
		goto a
	}
	c = base.MemoryGrow(m, b)
	d = m.M
	if c == -1 {
		goto c
	}
	return c << 16
b:
	return base.MemorySize(m) << 16
a:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(d, _consts[84])) = 48
	return -1
}
