//go:build !arm64 && !amd64

package p30

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p29"
	"unsafe"
)

func Fn2267(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn2269(m *base.Module, l0 int32) {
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
func Fn4318(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11252(m, 25544576, 266, aM, 1)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	aK = aM
aA:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 13
	aN = aK + 22756272
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	dZ = Fn11290(m, 25544576, aN, 5, k)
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
	Fn11252(m, 25544168, aP, aP, 1)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	aQ = 0
	Fn11252(m, 25544212, aQ, aQ, 1)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = Fn11510(m, 0, 3235, 8801134, l1)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = d3
	d5 = *(*int32)(unsafe.Add(a, _consts[5]))
	base.MemoryFill(m, e+68, int32(0), int32(332))
	d6 = *(*int32)(unsafe.Add(a, _consts[6]))
	d7 = m.T0[d6].(func(*base.Module, int32, int32, int32) int32)(m, 8648108, 12, 1)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(e)+388)) = aR
	*(*int32)(unsafe.Add(a, uint32(e)+308)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = d7
	aL = Fn9617(m, e+68, d5, aR)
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
	ec = Fn9629(m, aL, eb, e+48, 2, aS, e+8)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 1
	f = Fn9436(m, 32)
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
	eg = Fn9629(m, aL, f, e+24, 1, aT, e)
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
	Fn27978(m, f)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, _consts[10])) = aL
	ek = m.G0
	b = ek - 2704
	m.G0 = b
	base.MemoryFill(m, b+2372, int32(0), int32(332))
	el = *(*int32)(unsafe.Add(a, _consts[6]))
	em = m.T0[el].(func(*base.Module, int32, int32, int32) int32)(m, 9067671, 3, 1)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = 22753776
	*(*int32)(unsafe.Add(a, uint32(b)+2612)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = em
	c = Fn9617(m, b+2372, 0, 536870912)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2360)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2352)) = 0
	ep = *(*int32)(unsafe.Add(a, _consts[6]))
	l = m.T0[ep].(func(*base.Module, int32, int32, int32) int32)(m, 9080563, 10, 1)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	cH = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cH
	er = Fn9642(m, c, l, b+2352, 1, 0, b+584)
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
	Fn27978(m, l)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(b)+2336)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2328)) = 5
	ev = *(*int32)(unsafe.Add(a, _consts[6]))
	n = m.T0[ev].(func(*base.Module, int32, int32, int32) int32)(m, 9079504, 10, 1)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	cI = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = cI
	ex = Fn9642(m, c, n, b+2328, 1, 0, b+576)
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
	Fn27978(m, n)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b)+2312)) = 4
	aX = 1
	*(*int32)(unsafe.Add(a, uint32(b)+2304)) = aX
	eB = *(*int32)(unsafe.Add(a, _consts[6]))
	o = m.T0[eB].(func(*base.Module, int32, int32, int32) int32)(m, 9022719, 9, aX)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	cJ = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = cJ
	eD = Fn9642(m, c, o, b+2304, 1, 0, b+568)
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
	Fn27978(m, o)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(b)+2288)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = 2
	eH = *(*int32)(unsafe.Add(a, _consts[6]))
	p = m.T0[eH].(func(*base.Module, int32, int32, int32) int32)(m, 9052434, 9, 1)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	cK = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = cK
	eJ = Fn9642(m, c, p, b+2280, 1, 0, b+560)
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
	Fn27978(m, p)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = 3
	eN = *(*int32)(unsafe.Add(a, _consts[6]))
	q = m.T0[eN].(func(*base.Module, int32, int32, int32) int32)(m, 9129547, 9, 1)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	cL = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cL
	eP = Fn9642(m, c, q, b+2256, 1, 0, b+552)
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
	Fn27978(m, q)
	a = m.M
g:
	a1 = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2240)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = a1
	eT = *(*int32)(unsafe.Add(a, _consts[6]))
	r = m.T0[eT].(func(*base.Module, int32, int32, int32) int32)(m, 9024688, 10, 1)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	cM = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = cM
	eV = Fn9642(m, c, r, b+2232, 1, 0, b+544)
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
	Fn27978(m, r)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(b)+2216)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2208)) = -2147483648
	eZ = *(*int32)(unsafe.Add(a, _consts[6]))
	s = m.T0[eZ].(func(*base.Module, int32, int32, int32) int32)(m, 9018186, 18, 1)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	cN = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cN
	e1 = Fn9642(m, c, s, b+2208, 1, 0, b+536)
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
	Fn27978(m, s)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = 1073741824
	e5 = *(*int32)(unsafe.Add(a, _consts[6]))
	t = m.T0[e5].(func(*base.Module, int32, int32, int32) int32)(m, 9078259, 14, 1)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	cO = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = cO
	e7 = Fn9642(m, c, t, b+2184, 1, 0, b+528)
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
	Fn27978(m, t)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2160)) = 536870912
	fb = *(*int32)(unsafe.Add(a, _consts[6]))
	u = m.T0[fb].(func(*base.Module, int32, int32, int32) int32)(m, 9062035, 14, 1)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	cP = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = cP
	fd = Fn9642(m, c, u, b+2160, 1, 0, b+520)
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
	Fn27978(m, u)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2136)) = 0
	fh = *(*int32)(unsafe.Add(a, _consts[6]))
	v = m.T0[fh].(func(*base.Module, int32, int32, int32) int32)(m, 9126195, 15, 1)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	cQ = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = cQ
	fj = Fn9642(m, c, v, b+2136, 1, 0, b+512)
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
	Fn27978(m, v)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = 4
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = a7
	fn = *(*int32)(unsafe.Add(a, _consts[6]))
	w = m.T0[fn].(func(*base.Module, int32, int32, int32) int32)(m, 9114776, 14, a7)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	cR = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = cR
	fp = Fn9642(m, c, w, b+2112, 1, 0, b+504)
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
	Fn27978(m, w)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = 2
	ft = *(*int32)(unsafe.Add(a, _consts[6]))
	x = m.T0[ft].(func(*base.Module, int32, int32, int32) int32)(m, 9106586, 18, 1)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	cS = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = cS
	fv = Fn9642(m, c, x, b+2088, 1, 0, b+496)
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
	Fn27978(m, x)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = 3
	fz = *(*int32)(unsafe.Add(a, _consts[6]))
	y = m.T0[fz].(func(*base.Module, int32, int32, int32) int32)(m, 9018936, 19, 1)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	cT = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cT
	fB = Fn9642(m, c, y, b+2064, 1, 0, b+488)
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
	Fn27978(m, y)
	a = m.M
o:
	bb = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2048)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+2040)) = bb
	fF = *(*int32)(unsafe.Add(a, _consts[6]))
	z = m.T0[fF].(func(*base.Module, int32, int32, int32) int32)(m, 9106566, 19, 1)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	cU = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cU
	fH = Fn9642(m, c, z, b+2040, 1, 0, b+480)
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
	Fn27978(m, z)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+2024)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2016)) = 5
	fL = *(*int32)(unsafe.Add(a, _consts[6]))
	A = m.T0[fL].(func(*base.Module, int32, int32, int32) int32)(m, 9018915, 20, 1)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	cV = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cV
	fN = Fn9642(m, c, A, b+2016, 1, 0, b+472)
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
	Fn27978(m, A)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+2000)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1992)) = 6
	fR = *(*int32)(unsafe.Add(a, _consts[6]))
	B = m.T0[fR].(func(*base.Module, int32, int32, int32) int32)(m, 9101284, 19, 1)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	cW = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = cW
	fT = Fn9642(m, c, B, b+1992, 1, 0, b+464)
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
	Fn27978(m, B)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+1976)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1968)) = 0
	fX = *(*int32)(unsafe.Add(a, _consts[6]))
	C = m.T0[fX].(func(*base.Module, int32, int32, int32) int32)(m, 9025545, 13, 1)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	cX = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cX
	fZ = Fn9642(m, c, C, b+1968, 1, 0, b+456)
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
	Fn27978(m, C)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+1952)) = 4
	bg = 1
	*(*int32)(unsafe.Add(a, uint32(b)+1944)) = bg
	f3 = *(*int32)(unsafe.Add(a, _consts[6]))
	D = m.T0[f3].(func(*base.Module, int32, int32, int32) int32)(m, 9006774, 10, bg)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	cY = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cY
	f5 = Fn9642(m, c, D, b+1944, 1, 0, b+448)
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
	Fn27978(m, D)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+1928)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = 2
	f9 = *(*int32)(unsafe.Add(a, _consts[6]))
	E = m.T0[f9].(func(*base.Module, int32, int32, int32) int32)(m, 9126150, 11, 1)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	cZ = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cZ
	gb = Fn9642(m, c, E, b+1920, 1, 0, b+440)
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
	Fn27978(m, E)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = 3
	gf = *(*int32)(unsafe.Add(a, _consts[6]))
	F = m.T0[gf].(func(*base.Module, int32, int32, int32) int32)(m, 9075549, 9, 1)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	c0 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = c0
	gh = Fn9642(m, c, F, b+1896, 1, 0, b+432)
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
	Fn27978(m, F)
	a = m.M
v:
	bk = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+1872)) = bk
	gl = *(*int32)(unsafe.Add(a, _consts[6]))
	G = m.T0[gl].(func(*base.Module, int32, int32, int32) int32)(m, 9089540, 10, 1)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	c1 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = c1
	gn = Fn9642(m, c, G, b+1872, 1, 0, b+424)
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
	Fn27978(m, G)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+1856)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1848)) = 5
	gs = *(*int32)(unsafe.Add(a, _consts[6]))
	H = m.T0[gs].(func(*base.Module, int32, int32, int32) int32)(m, 9087062, 9, 1)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	c2 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = c2
	gu = Fn9642(m, c, H, b+1848, 1, 0, b+416)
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
	Fn27978(m, H)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1824)) = 6
	gy = *(*int32)(unsafe.Add(a, _consts[6]))
	I = m.T0[gy].(func(*base.Module, int32, int32, int32) int32)(m, 9118996, 11, 1)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	c3 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c3
	gA = Fn9642(m, c, I, b+1824, 1, 0, b+408)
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
	Fn27978(m, I)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+1808)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1800)) = 7
	gE = *(*int32)(unsafe.Add(a, _consts[6]))
	J = m.T0[gE].(func(*base.Module, int32, int32, int32) int32)(m, 9072575, 12, 1)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	c4 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = c4
	gG = Fn9642(m, c, J, b+1800, 1, 0, b+400)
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
	Fn27978(m, J)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+1784)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1776)) = 8
	gK = *(*int32)(unsafe.Add(a, _consts[6]))
	K = m.T0[gK].(func(*base.Module, int32, int32, int32) int32)(m, 9039375, 11, 1)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	c5 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = c5
	gM = Fn9642(m, c, K, b+1776, 1, 0, b+392)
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
	Fn27978(m, K)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+1760)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1752)) = 9
	gQ = *(*int32)(unsafe.Add(a, _consts[6]))
	L = m.T0[gQ].(func(*base.Module, int32, int32, int32) int32)(m, 9066206, 10, 1)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	c6 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = c6
	gS = Fn9642(m, c, L, b+1752, 1, 0, b+384)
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
	Fn27978(m, L)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+1736)) = 4
	br = 10
	*(*int32)(unsafe.Add(a, uint32(b)+1728)) = br
	gW = *(*int32)(unsafe.Add(a, _consts[6]))
	N = m.T0[gW].(func(*base.Module, int32, int32, int32) int32)(m, 9126400, br, 1)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	c7 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = c7
	gY = Fn9642(m, c, N, b+1728, 1, 0, b+376)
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
	Fn27978(m, N)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+1712)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1704)) = 32
	g2 = *(*int32)(unsafe.Add(a, _consts[6]))
	O = m.T0[g2].(func(*base.Module, int32, int32, int32) int32)(m, 9063252, 11, 1)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	c8 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = c8
	g4 = Fn9642(m, c, O, b+1704, 1, 0, b+368)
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
	Fn27978(m, O)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+1688)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1680)) = 64
	g8 = *(*int32)(unsafe.Add(a, _consts[6]))
	P = m.T0[g8].(func(*base.Module, int32, int32, int32) int32)(m, 9102912, 12, 1)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	c9 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = c9
	ha = Fn9642(m, c, P, b+1680, 1, 0, b+360)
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
	Fn27978(m, P)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = 12
	he = *(*int32)(unsafe.Add(a, _consts[6]))
	Q = m.T0[he].(func(*base.Module, int32, int32, int32) int32)(m, 9057428, 14, 1)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	da = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = da
	hg = Fn9642(m, c, Q, b+1656, 1, 0, b+352)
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
	Fn27978(m, Q)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = 128
	hk = *(*int32)(unsafe.Add(a, _consts[6]))
	R = m.T0[hk].(func(*base.Module, int32, int32, int32) int32)(m, 9107866, 15, 1)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	db = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = db
	hm = Fn9642(m, c, R, b+1632, 1, 0, b+344)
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
	Fn27978(m, R)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = 512
	hq = *(*int32)(unsafe.Add(a, _consts[6]))
	S = m.T0[hq].(func(*base.Module, int32, int32, int32) int32)(m, 9101337, 15, 1)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	dc = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dc
	hs = Fn9642(m, c, S, b+1608, 1, 0, b+336)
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
	Fn27978(m, S)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+1592)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1584)) = 256
	hw = *(*int32)(unsafe.Add(a, _consts[6]))
	T = m.T0[hw].(func(*base.Module, int32, int32, int32) int32)(m, 9104441, 16, 1)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	dd = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dd
	hy = Fn9642(m, c, T, b+1584, 1, 0, b+328)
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
	Fn27978(m, T)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+1568)) = 4
	bz = 11
	*(*int32)(unsafe.Add(a, uint32(b)+1560)) = bz
	hC = *(*int32)(unsafe.Add(a, _consts[6]))
	U = m.T0[hC].(func(*base.Module, int32, int32, int32) int32)(m, 9123487, bz, 1)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	de = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = de
	hE = Fn9642(m, c, U, b+1560, 1, 0, b+320)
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
	Fn27978(m, U)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = 0
	hI = *(*int32)(unsafe.Add(a, _consts[6]))
	V = m.T0[hI].(func(*base.Module, int32, int32, int32) int32)(m, 9026109, 15, 1)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	df = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = df
	hK = Fn9642(m, c, V, b+1536, 1, 0, b+312)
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
	Fn27978(m, V)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = 4
	bC = 1
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = bC
	hO = *(*int32)(unsafe.Add(a, _consts[6]))
	W = m.T0[hO].(func(*base.Module, int32, int32, int32) int32)(m, 9092428, 13, bC)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	dg = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dg
	hQ = Fn9642(m, c, W, b+1512, 1, 0, b+304)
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
	Fn27978(m, W)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+1496)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1488)) = 2
	hU = *(*int32)(unsafe.Add(a, _consts[6]))
	X = m.T0[hU].(func(*base.Module, int32, int32, int32) int32)(m, 9018414, 12, 1)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	dh = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dh
	hW = Fn9642(m, c, X, b+1488, 1, 0, b+296)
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
	Fn27978(m, X)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+1472)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = 3
	h0 = *(*int32)(unsafe.Add(a, _consts[6]))
	Y = m.T0[h0].(func(*base.Module, int32, int32, int32) int32)(m, 9115493, 12, 1)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	di = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = di
	h2 = Fn9642(m, c, Y, b+1464, 1, 0, b+288)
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
	Fn27978(m, Y)
	a = m.M
N:
	bG = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = bG
	h6 = *(*int32)(unsafe.Add(a, _consts[6]))
	Z = m.T0[h6].(func(*base.Module, int32, int32, int32) int32)(m, 9071648, 19, 1)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	dj = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dj
	h8 = Fn9642(m, c, Z, b+1440, 1, 0, b+280)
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
	Fn27978(m, Z)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1416)) = 5
	ic = *(*int32)(unsafe.Add(a, _consts[6]))
	aa = m.T0[ic].(func(*base.Module, int32, int32, int32) int32)(m, 9071500, 19, 1)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	dk = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dk
	ie = Fn9642(m, c, aa, b+1416, 1, 0, b+272)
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
	Fn27978(m, aa)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = 6
	ij = *(*int32)(unsafe.Add(a, _consts[6]))
	ab = m.T0[ij].(func(*base.Module, int32, int32, int32) int32)(m, 9067008, 16, 1)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	dl = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dl
	il = Fn9642(m, c, ab, b+1392, 1, 0, b+264)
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
	Fn27978(m, ab)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1368)) = 7
	ip = *(*int32)(unsafe.Add(a, _consts[6]))
	ac = m.T0[ip].(func(*base.Module, int32, int32, int32) int32)(m, 9036953, 22, 1)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	dm = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dm
	ir = Fn9642(m, c, ac, b+1368, 1, 0, b+256)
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
	Fn27978(m, ac)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+1352)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = 8
	iv = *(*int32)(unsafe.Add(a, _consts[6]))
	ad = m.T0[iv].(func(*base.Module, int32, int32, int32) int32)(m, 9106190, 9, 1)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	dn = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dn
	ix = Fn9642(m, c, ad, b+1344, 1, 0, b+248)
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
	Fn27978(m, ad)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+1328)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1320)) = 9
	iB = *(*int32)(unsafe.Add(a, _consts[6]))
	ae = m.T0[iB].(func(*base.Module, int32, int32, int32) int32)(m, 9110529, 16, 1)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	do = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = do
	iD = Fn9642(m, c, ae, b+1320, 1, 0, b+240)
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
	Fn27978(m, ae)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+1304)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1296)) = 10
	iH = *(*int32)(unsafe.Add(a, _consts[6]))
	af = m.T0[iH].(func(*base.Module, int32, int32, int32) int32)(m, 9054356, 11, 1)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	dp = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dp
	iJ = Fn9642(m, c, af, b+1296, 1, 0, b+232)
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
	Fn27978(m, af)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+1280)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1272)) = 11
	iN = *(*int32)(unsafe.Add(a, _consts[6]))
	ag = m.T0[iN].(func(*base.Module, int32, int32, int32) int32)(m, 9043739, 17, 1)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	dq = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dq
	iP = Fn9642(m, c, ag, b+1272, 1, 0, b+224)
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
	Fn27978(m, ag)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+1256)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = 12
	iT = *(*int32)(unsafe.Add(a, _consts[6]))
	ah = m.T0[iT].(func(*base.Module, int32, int32, int32) int32)(m, 9023005, 15, 1)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	dr = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dr
	iV = Fn9642(m, c, ah, b+1248, 1, 0, b+216)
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
	Fn27978(m, ah)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1224)) = 13
	iZ = *(*int32)(unsafe.Add(a, _consts[6]))
	ai = m.T0[iZ].(func(*base.Module, int32, int32, int32) int32)(m, 9039139, 20, 1)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	ds = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ds
	i1 = Fn9642(m, c, ai, b+1224, 1, 0, b+208)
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
	Fn27978(m, ai)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+1208)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1200)) = 14
	i5 = *(*int32)(unsafe.Add(a, _consts[6]))
	aj = m.T0[i5].(func(*base.Module, int32, int32, int32) int32)(m, 9049650, 22, 1)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	dt = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dt
	i7 = Fn9642(m, c, aj, b+1200, 1, 0, b+200)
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
	Fn27978(m, aj)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+1184)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1176)) = 15
	jb = *(*int32)(unsafe.Add(a, _consts[6]))
	ak = m.T0[jb].(func(*base.Module, int32, int32, int32) int32)(m, 9049625, 24, 1)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	du = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = du
	jd = Fn9642(m, c, ak, b+1176, 1, 0, b+192)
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
	Fn27978(m, ak)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+1160)) = 4
	bT = 16
	*(*int32)(unsafe.Add(a, uint32(b)+1152)) = bT
	jh = *(*int32)(unsafe.Add(a, _consts[6]))
	al = m.T0[jh].(func(*base.Module, int32, int32, int32) int32)(m, 9110573, bT, 1)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	dv = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dv
	jj = Fn9642(m, c, al, b+1152, 1, 0, b+184)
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
	Fn27978(m, al)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = 17
	jn = *(*int32)(unsafe.Add(a, _consts[6]))
	am = m.T0[jn].(func(*base.Module, int32, int32, int32) int32)(m, 9050100, 22, 1)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	dw = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dw
	jp = Fn9642(m, c, am, b+1128, 1, 0, b+176)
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
	Fn27978(m, am)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = 18
	jt = *(*int32)(unsafe.Add(a, _consts[6]))
	an = m.T0[jt].(func(*base.Module, int32, int32, int32) int32)(m, 9073826, 19, 1)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	dx = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dx
	jv = Fn9642(m, c, an, b+1104, 1, 0, b+168)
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
	Fn27978(m, an)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+1088)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = 20
	jz = *(*int32)(unsafe.Add(a, _consts[6]))
	ao = m.T0[jz].(func(*base.Module, int32, int32, int32) int32)(m, 9049391, 21, 1)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	dy = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dy
	jB = Fn9642(m, c, ao, b+1080, 1, 0, b+160)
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
	Fn27978(m, ao)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = 19
	jF = *(*int32)(unsafe.Add(a, _consts[6]))
	ap = m.T0[jF].(func(*base.Module, int32, int32, int32) int32)(m, 9115441, 23, 1)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	dz = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dz
	jH = Fn9642(m, c, ap, b+1056, 1, 0, b+152)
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
	Fn27978(m, ap)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = 21
	jL = *(*int32)(unsafe.Add(a, _consts[6]))
	aq = m.T0[jL].(func(*base.Module, int32, int32, int32) int32)(m, 9077789, 22, 1)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	dA = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dA
	jN = Fn9642(m, c, aq, b+1032, 1, 0, b+144)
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
	Fn27978(m, aq)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+1016)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1008)) = 0
	jR = *(*int32)(unsafe.Add(a, _consts[6]))
	ar = m.T0[jR].(func(*base.Module, int32, int32, int32) int32)(m, 9024082, 14, 1)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	dB = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dB
	jT = Fn9642(m, c, ar, b+1008, 1, 0, b+136)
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
	Fn27978(m, ar)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+992)) = 4
	b1 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+984)) = b1
	jX = *(*int32)(unsafe.Add(a, _consts[6]))
	as = m.T0[jX].(func(*base.Module, int32, int32, int32) int32)(m, 9096473, 15, b1)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	dC = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dC
	jZ = Fn9642(m, c, as, b+984, 1, 0, b+128)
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
	Fn27978(m, as)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+968)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = 2
	j3 = *(*int32)(unsafe.Add(a, _consts[6]))
	at = m.T0[j3].(func(*base.Module, int32, int32, int32) int32)(m, 9069082, 17, 1)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	dD = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dD
	j5 = Fn9642(m, c, at, b+960, 1, 0, b+120)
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
	Fn27978(m, at)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = 0
	j9 = *(*int32)(unsafe.Add(a, _consts[6]))
	au = m.T0[j9].(func(*base.Module, int32, int32, int32) int32)(m, 9083280, 12, 1)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	dE = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dE
	kb = Fn9642(m, c, au, b+936, 1, 0, b+112)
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
	Fn27978(m, au)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+920)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+912)) = 2
	kf = *(*int32)(unsafe.Add(a, _consts[6]))
	av = m.T0[kf].(func(*base.Module, int32, int32, int32) int32)(m, 9057554, 10, 1)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	dF = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dF
	kh = Fn9642(m, c, av, b+912, 1, 0, b+104)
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
	Fn27978(m, av)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = 4
	b6 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = b6
	kl = *(*int32)(unsafe.Add(a, _consts[6]))
	aw = m.T0[kl].(func(*base.Module, int32, int32, int32) int32)(m, 9059169, 10, b6)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	dG = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dG
	kn = Fn9642(m, c, aw, b+888, 1, 0, b+96)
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
	Fn27978(m, aw)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = 0
	kr = *(*int32)(unsafe.Add(a, _consts[6]))
	ax = m.T0[kr].(func(*base.Module, int32, int32, int32) int32)(m, 9083267, 12, 1)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	dH = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dH
	kt = Fn9642(m, c, ax, b+864, 1, 0, b+88)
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
	Fn27978(m, ax)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = 4
	b9 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = b9
	kx = *(*int32)(unsafe.Add(a, _consts[6]))
	ay = m.T0[kx].(func(*base.Module, int32, int32, int32) int32)(m, 9094502, 17, b9)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	dI = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dI
	kz = Fn9642(m, c, ay, b+840, 1, 0, b+80)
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
	Fn27978(m, ay)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = 2
	kD = *(*int32)(unsafe.Add(a, _consts[6]))
	az = m.T0[kD].(func(*base.Module, int32, int32, int32) int32)(m, 9094801, 14, 1)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	dJ = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dJ
	kF = Fn9642(m, c, az, b+816, 1, 0, b+72)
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
	Fn27978(m, az)
	a = m.M
ao:
	i = Fn9436(m, 24)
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
	aA = m.T0[kN].(func(*base.Module, int32, int32, int32) int32)(m, 9108379, 8, 1)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	dK = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dK
	kP = Fn9642(m, c, aA, b+792, 1, 0, b - -64)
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
	Fn27978(m, aA)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = 0
	kT = *(*int32)(unsafe.Add(a, _consts[6]))
	aB = m.T0[kT].(func(*base.Module, int32, int32, int32) int32)(m, 9018133, 14, 1)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	dL = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dL
	kV = Fn9642(m, c, aB, b+768, 1, 0, b+56)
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
	Fn27978(m, aB)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = 4
	ce = 1
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = ce
	kZ = *(*int32)(unsafe.Add(a, _consts[6]))
	aC = m.T0[kZ].(func(*base.Module, int32, int32, int32) int32)(m, 9056806, 15, ce)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	dM = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dM
	k1 = Fn9642(m, c, aC, b+744, 1, 0, b+48)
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
	Fn27978(m, aC)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = 2
	k5 = *(*int32)(unsafe.Add(a, _consts[6]))
	aD = m.T0[k5].(func(*base.Module, int32, int32, int32) int32)(m, 9018803, 15, 1)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	dN = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dN
	k7 = Fn9642(m, c, aD, b+720, 1, 0, b+40)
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
	Fn27978(m, aD)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = 3
	lb = *(*int32)(unsafe.Add(a, _consts[6]))
	aE = m.T0[lb].(func(*base.Module, int32, int32, int32) int32)(m, 9019863, 14, 1)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	dO = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dO
	ld = Fn9642(m, c, aE, b+696, 1, 0, b+32)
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
	Fn27978(m, aE)
	a = m.M
at:
	ci = 4
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ci
	lh = *(*int32)(unsafe.Add(a, _consts[6]))
	aF = m.T0[lh].(func(*base.Module, int32, int32, int32) int32)(m, 9051499, 13, 1)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	dP = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dP
	lj = Fn9642(m, c, aF, b+672, 1, 0, b+24)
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
	Fn27978(m, aF)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = 5
	ln = *(*int32)(unsafe.Add(a, _consts[6]))
	aG = m.T0[ln].(func(*base.Module, int32, int32, int32) int32)(m, 9082470, 13, 1)
	a = m.M
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	dQ = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dQ
	lp = Fn9642(m, c, aG, b+648, 1, 0, b+16)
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
	Fn27978(m, aG)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = 0
	lt = *(*int32)(unsafe.Add(a, _consts[6]))
	aH = m.T0[lt].(func(*base.Module, int32, int32, int32) int32)(m, 9008995, 14, 1)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	dR = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dR
	lv = Fn9642(m, c, aH, b+624, 1, 0, b+8)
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
	Fn27978(m, aH)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = 4
	cm = 1
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = cm
	lz = *(*int32)(unsafe.Add(a, _consts[6]))
	aI = m.T0[lz].(func(*base.Module, int32, int32, int32) int32)(m, 9081198, 13, cm)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	dS = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b))) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dS
	lB = Fn9642(m, c, aI, b+600, 1, 0, b)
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
	Fn27978(m, aI)
	a = m.M
ax:
	co = c + 44
	lF = Fn11250(m, co, 8487828, 11)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(lF)))
	lG = *(*int32)(unsafe.Add(a, _consts[7]))
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+328))
	cq = 0
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	lJ = Fn9722(m, cp+32, lH, cq, base.B2i32(lI != 2), 3, cq)
	a = m.M
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	lL = Fn11250(m, co, 8489451, 7)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(lL)))
	lM = *(*int32)(unsafe.Add(a, _consts[7]))
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+328))
	cs = 0
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	lP = Fn9722(m, cr+32, lN, cs, base.B2i32(lO != 2), 3, cs)
	a = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = 3242
	*(*int32)(unsafe.Add(a, _consts[13])) = c
	ct = 25544264
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = ct
	base.MemoryCopy(m, ct, int32(23221520), int32(104))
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
	lU = m.T0[lT].(func(*base.Module, int32, int32, int32) int32)(m, 8467914, 12, 1)
	a = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+372)) = 22754864
	*(*int32)(unsafe.Add(a, uint32(d)+292)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = lU
	j = Fn9617(m, d+52, 0, 536870912)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = lS
	Fn9618(m, j, 1, d+16)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	g = Fn9436(m, 32)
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
	lZ = Fn9629(m, j, g, d+32, 1, cv, d+8)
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
	Fn27978(m, g)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, _consts[23])) = j
	*(*int32)(unsafe.Add(a, uint32(j)+256)) = 3263
	*(*int32)(unsafe.Add(a, uint32(j)+252)) = 3264
	cy = 25544368
	*(*int32)(unsafe.Add(a, uint32(j)+240)) = cy
	base.MemoryCopy(m, cy, int32(23221520), int32(104))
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
	l6 = m.T0[l5].(func(*base.Module, int32, int32, int32) int32)(m, 8424699, 6, 1)
	a = m.M
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(d)+372)) = cA
	*(*int32)(unsafe.Add(a, uint32(d)+292)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = l6
	aJ = Fn9617(m, d+52, cA, 536870944)
	a = m.M
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	h = Fn9436(m, 32)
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
	ma = Fn9629(m, aJ, h, d+32, 1, cB, d)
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
	Fn27978(m, h)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, _consts[32])) = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+252)) = 3270
	cD = 25544472
	*(*int32)(unsafe.Add(a, uint32(aJ)+240)) = cD
	base.MemoryCopy(m, cD, int32(23221520), int32(96))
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
func Fn10067(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, c, n, d, o, e, f, p, g, h, q, r, s, i, b, t int32
	var u, v, w, x, y, z, j, A, k, B int32
	var C int64
	_ = w
	l = m.G0
	c = l - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, _consts[48]))
	if n != 0 {
		goto b
	}
	C = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = C
	d = Fn9850(m, c+16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if e == 10 {
		goto d
	}
	g = l1
	h = e
e:
	switch h&255 - 2 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	case 8, 9, 13, 15:
		goto n
	case 10:
		goto o
	case 11:
		goto p
	case 12:
		goto q
	case 14:
		goto r
	case 16:
		goto s
	case 17:
		goto t
	default:
		i = 8710061
	}
u:
	b = i
a:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = Fn9852(m, v, c+28, c+24, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	Fn11871(m, 9035168, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j&64 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	k = A - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto b
	}
	if j&128 != 0 {
		goto v
	}
	Fn9438(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
b:
	m.G0 = c + 32
	return
c:
	return
s:
	i = 8704188
	goto u
g:
	b = 8779819
	goto a
f:
	b = 8799752
	goto a
n:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	b = 8493834
	goto a
r:
	b = 8894789
	goto a
q:
	b = 8890053
	goto a
k:
	b = 8414624
	goto a
p:
	b = 8837936
	goto a
o:
	b = 8838188
	goto a
m:
	b = 8868385
	goto a
j:
	b = 8757634
	goto a
i:
	b = 8493975
	goto a
h:
	b = 8459706
	goto a
l:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b = s + 16
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	g = f + 8
	h = p
	goto e
v:
	Fn27978(m, d)
	a = m.M
	goto b
}
func Fn20304(m *base.Module, l0 int32) int32 {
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
	kl = Fn20299(m, c)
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
	rU = *(*int32)(unsafe.Add(a, _consts[49]))
	if uint32(q) < uint32(rU) {
		goto s
	}
	rV = *(*int32)(unsafe.Add(a, _consts[50]))
	if uint32(rV) <= uint32(q) {
		goto s
	}
	rW = 25702472
	rX = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(q))) = rX
	*(*int32)(unsafe.Add(a, _consts[51])) = q
	rY = 25702020
	rZ = *(*int32)(unsafe.Add(a, _consts[52]))
	kf = 1
	*(*int32)(unsafe.Add(a, _consts[52])) = rZ - kf
	r0 = 25702476
	r1 = *(*int32)(unsafe.Add(a, _consts[53]))
	kg = r1 + kf
	*(*int32)(unsafe.Add(a, _consts[53])) = kg
	r2 = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[55])) = base.B2i32(kg < r2)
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
	kz = Fn19946(m, ap)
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
	kI = Fn20209(m, cZ, b+200, b+416, kH, 0)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = kI
	W = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn20326(m, c, W, b+224)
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
	k4 = Fn20196(m, c, fA)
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
	li = Fn19946(m, as)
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
	fO = Fn20209(m, bv, b+200, b+384, fN, fN)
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
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = 14035
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = 14036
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
	bx = Fn20327(m, b+224, au, aU, f)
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
	Fn20218(m, bv, lW, 5, lX, b+416)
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
	Fn20220(m, f, f, l2, b+416)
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
	Fn19910(m, aW)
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
	Fn19910(m, bp)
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
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 82339
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 8645452
	fF = 11
	Fn19851(m, fF, 9005116, b+160)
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
	kF = Fn19948(m, ap)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	bq = kF
	goto v
aN:
	kD = Fn19947(m, ap)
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
	Fn20218(m, cZ, kM, 5, kN, b+224)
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
	Fn19910(m, aO)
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 82399
	*(*int32)(unsafe.Add(a, uint32(b))) = 8645452
	fG = 11
	Fn19851(m, fG, 9005116, b)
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
	lo = Fn19948(m, as)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	bu = lo
	goto z
aP:
	lm = Fn19947(m, as)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	bu = lm
	goto z
ay:
	fK = Fn20299(m, d)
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
	mn = *(*int32)(unsafe.Add(a, _consts[56]))
	if mn < av {
		goto D
	}
	bC = *(*int32)(unsafe.Add(a, _consts[51]))
	if bC == 0 {
		goto D
	}
	mo = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, _consts[51])) = mo
	mp = 25702476
	f7 = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = f7 - 1
	mq = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[55])) = base.B2i32(f7 <= mq)
	mr = *(*int32)(unsafe.Add(a, _consts[57]))
	if uint32(mr) < uint32(av) {
		goto aQ
	}
aR:
	ms = 25702020
	mt = *(*int32)(unsafe.Add(a, _consts[52]))
	c9 = mt + 1
	*(*int32)(unsafe.Add(a, _consts[52])) = c9
	mu = *(*int32)(unsafe.Add(a, _consts[58]))
	if uint32(c9) <= uint32(mu) {
		B = bC
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = c9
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
	dk = Fn20295(m, y, dj, gh, 0)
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
	bG = Fn20299(m, dl)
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
	q7 = *(*int32)(unsafe.Add(a, _consts[59]))
	if q7 != 0 {
		goto aY
	}
aZ:
	rf = *(*int32)(unsafe.Add(a, _consts[60]))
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
	Fn19910(m, bn)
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
	Fn19910(m, bo)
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
	rp = *(*int32)(unsafe.Add(a, _consts[49]))
	if uint32(K) < uint32(rp) {
		goto L
	}
	rq = *(*int32)(unsafe.Add(a, _consts[50]))
	if uint32(rq) <= uint32(K) {
		goto L
	}
	rr = 25702472
	rs = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(K))) = rs
	*(*int32)(unsafe.Add(a, _consts[51])) = K
	rt = 25702020
	ru = *(*int32)(unsafe.Add(a, _consts[52]))
	j6 = 1
	*(*int32)(unsafe.Add(a, _consts[52])) = ru - j6
	rv = 25702476
	rw = *(*int32)(unsafe.Add(a, _consts[53]))
	j7 = rw + j6
	*(*int32)(unsafe.Add(a, _consts[53])) = j7
	rx = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[55])) = base.B2i32(j7 < rx)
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
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 81242
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 8645452
	fM = 11
	Fn19851(m, fM, 9005116, b+144)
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
	Fn19910(m, aV)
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
	md = Fn20305(m, d, mb, b+187, f4, 0, mc)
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
	bD = Fn19863(m, base.I64_extend_i32_s(av))
	a = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	if bD == 0 {
		goto a5
	}
	mw = *(*int32)(unsafe.Add(a, _consts[61]))
	mx = m.T0[mw].(func(*base.Module, int32) int32)(m, bD)
	a = m.M
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	mz = *(*int32)(unsafe.Add(a, _consts[57]))
	if uint32(mz) < uint32(av) {
		goto a6
	}
a7:
	mA = 25702024
	mB = *(*int32)(unsafe.Add(a, _consts[62]))
	da = mB + mx
	*(*int32)(unsafe.Add(a, _consts[62])) = da
	mC = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(da) <= uint32(mC) {
		B = bD
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = da
	B = bD
	goto h
aQ:
	*(*int32)(unsafe.Add(a, _consts[57])) = av
	goto aR
a5:
	B = 0
	goto h
a6:
	*(*int32)(unsafe.Add(a, _consts[57])) = av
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
	H = Fn19863(m, base.I64_extend_i32_u(m6+dr*6))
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
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 81690
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 8645452
	gA = 11
	Fn19851(m, gA, 9005116, b+112)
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
	Fn20301(m, d, gj-m3, aY, b+460)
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
	nO = Fn20328(m, b+224, bZ)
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
	nQ = Fn20328(m, b+224, bY)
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 81868
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8645452
	h1 = 11
	Fn19851(m, h1, 9005116, b - -64)
	a = m.M
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	j = h1
	k = 0
	goto b
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 81666
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 8645452
	gx = 11
	Fn19851(m, gx, 9005116, b+128)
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
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 81791
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 8645452
	hq = 11
	Fn19851(m, hq, 9005116, b+96)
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
	nT = Fn20328(m, b+224, b2)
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
	nV = Fn20328(m, b+224, a6)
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
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 81824
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8645452
	hF = 11
	Fn19851(m, hF, 9005116, b+80)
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
	d6 = Fn20209(m, y, b+200, b+316, h9, 0)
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
	ox = Fn20196(m, u, b8)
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
	Fn20218(m, y, oC, 5, oD, b+460)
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
	n3 = Fn20328(m, b+224, hQ)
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
	n5 = Fn20328(m, b+224, b7)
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
	pl = Fn20328(m, b+224, Y)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 82107
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8645452
	jh = 11
	Fn19851(m, jh, 9005116, b+16)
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
	oe = Fn19946(m, aA)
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
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 81901
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8645452
	h8 = 11
	Fn19851(m, h8, 9005116, b+48)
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
	ok = Fn19948(m, aA)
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
	oi = Fn19947(m, aA)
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
	oX = *(*int32)(unsafe.Add(a, _consts[64]))
	oY = *(*int32)(unsafe.Add(a, uint32(y)+36))
	oZ = base.I32_div_u_s(oX, oY)
	Fn20216(m, ei, oZ+1)
	a = m.M
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	iC = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	*(*uint16)(unsafe.Add(a, uint32(iC)+28)) = uint16(oV)
	Fn20216(m, iC, aj)
	a = m.M
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	iD = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	*(*uint16)(unsafe.Add(a, uint32(iD)+28)) = uint16(iA)
	Fn20216(m, iD, iB)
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
	Fn20218(m, y, int32(uint32((et^base.I32_rotr(et, int32(16)))&-16711936)>>(uint(iO)%32))^base.I32_rotr(et, iO), 5, pi, b+460)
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
	Fn20220(m, ak, be, ct, b+460)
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
	qQ = Fn20303(m, aK, -1)
	a = m.M
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = qQ
	Fn20326(m, aK, d, b+460)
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
	qV = Fn20264(m, qT, aK, qU)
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
	jf = Fn20305(m, d, cu+aX, aE, aF, cz, pU)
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
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jV
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8645452
	jW = 11
	Fn19851(m, jW, 9005116, b+32)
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
	qo = Fn20330(m, h, cA, b+200, qn+cG<<1, cG+x, w-cG, b+224)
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
	eM = Fn20329(m, h, ac, x-ac, b+224)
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
	p8 = Fn20329(m, h, eO, jv-eO, b+224)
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
	jL = Fn20327(m, b+224, x, w, h)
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
	qd = Fn20330(m, h, cA, b+200, eQ, x, cC, b+224)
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
	qk = Fn20330(m, h, cA, b+200, eU, cD, 1, b+224)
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
	qi = Fn20328(m, b+224, cD)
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
	Fn20218(m, y, int32(uint32((eY^base.I32_rotr(eY, int32(16)))&-16711936)>>(uint(jQ)%32))^base.I32_rotr(eY, jQ), 5, qZ, b+460)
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
	q4 = Fn20264(m, q2, e1, q3)
	a = m.M
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	e2 = q4
	goto do
aY:
	q8 = *(*int32)(unsafe.Add(a, _consts[61]))
	q9 = m.T0[q8].(func(*base.Module, int32) int32)(m, e5)
	a = m.M
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	rb = 25702016
	rc = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = rc - q9
	rd = 25702052
	re = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = re - 1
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
	ry = *(*int32)(unsafe.Add(a, _consts[61]))
	rz = m.T0[ry].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	rB = 25702024
	rC = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = rC - rz
	rD = *(*int32)(unsafe.Add(a, _consts[59]))
	if rD != 0 {
		goto ea
	}
eb:
	rL = *(*int32)(unsafe.Add(a, _consts[60]))
	m.T0[rL].(func(*base.Module, int32))(m, K)
	a = m.M
	rM = m.ExcPending
	if rM != 0 {
		goto a
	}
	goto K
ea:
	rE = *(*int32)(unsafe.Add(a, _consts[61]))
	rF = m.T0[rE].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	rG = m.ExcPending
	if rG != 0 {
		goto a
	}
	rH = 25702016
	rI = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = rI - rF
	rJ = 25702052
	rK = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = rK - 1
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
	r3 = *(*int32)(unsafe.Add(a, _consts[61]))
	r4 = m.T0[r3].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	r5 = m.ExcPending
	if r5 != 0 {
		goto a
	}
	r6 = 25702024
	r7 = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = r7 - r4
	r8 = *(*int32)(unsafe.Add(a, _consts[59]))
	if r8 != 0 {
		goto ec
	}
ed:
	sg = *(*int32)(unsafe.Add(a, _consts[60]))
	m.T0[sg].(func(*base.Module, int32))(m, q)
	a = m.M
	sh = m.ExcPending
	if sh != 0 {
		goto a
	}
	goto r
ec:
	r9 = *(*int32)(unsafe.Add(a, _consts[61]))
	sa = m.T0[r9].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	sb = m.ExcPending
	if sb != 0 {
		goto a
	}
	sc = 25702016
	sd = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = sd - sa
	se = 25702052
	sf = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = sf - 1
	goto ed
}
func Fn20446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	b = Fn20045(m, l0, 0, lc, lf)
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
	Fn19853(m, fS, b7)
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
	Fn19917(m, l0, 8569586, d+32)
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
	Fn20319(m, A, R)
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
	lF = Fn20510(m, l0, b)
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
	lH = Fn20575(m, l0, b, v)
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
	f = Fn19876(m, h, base.I64_extend_i32_u(au+(au+lN)<<2+6))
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
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(gg&255)+uint32(_consts[67]))))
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
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(dy)+uint32(_consts[67]))))
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(gp)+uint32(_consts[67]))))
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
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(di)+uint32(_consts[67]))))
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(fW)+uint32(_consts[67]))))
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
	lA = Fn20573(m, l0, b, 130, l2, d+56)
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
	tS = *(*int32)(unsafe.Add(a, _consts[59]))
	if tS != 0 {
		goto bG
	}
bH:
	t0 = *(*int32)(unsafe.Add(a, _consts[60]))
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
	gd = Fn20048(m, l0)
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
	hu = 25702500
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
	na = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+uint32(_consts[67]))))
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(hy)+uint32(_consts[67]))))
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
	lZ = Fn20489(m, d+60, lY)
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
	gH = 8651362
b8:
	Fn19917(m, l0, gH, 0)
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
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+uint32(_consts[68]))))
	if dC == gz {
		goto cc
	}
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+uint32(_consts[67]))))
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(gz)+uint32(_consts[67]))))
	if mm == mn {
		goto al
	}
	cj = 0
cd:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(cj+V))))
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+uint32(_consts[69]))))
	if dD == gA {
		goto ce
	}
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(dD)+uint32(_consts[67]))))
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(gA)+uint32(_consts[67]))))
	if mo == mp {
		goto am
	}
	ck = 0
cf:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(ck+V))))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+uint32(_consts[70]))))
	if dE == gB {
		goto cg
	}
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+uint32(_consts[67]))))
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(gB)+uint32(_consts[67]))))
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
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(dB)+uint32(_consts[67]))))
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(gv)+uint32(_consts[67]))))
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
	Fn19917(m, l0, 9278377, d)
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
	Fn19917(m, l0, 8572698, d+16)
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
	gD = 9120379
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
	gH = 8893576
	goto b8
bL:
	gO = *(*int32)(unsafe.Add(a, uint32(dS+dR<<4-8)))
	fH = 0
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = fH
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = fH
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = fH
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = 14105
	gP = 0
	if gO == gP {
		co = gP
		goto ag
	}
	mO = Fn20461(m, d+96, gO)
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
	Fn20484(m, l0, base.B2i32(v|w != h5), dk)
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
	Fn20576(m, l0, b, l3, ag)
	a = m.M
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	ex = ic
	ey = l0
cC:
	nJ = Fn20489(m, d+60, l3)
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
	qx = Fn20353(m, e, 73, 0, e1)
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
	qA = Fn20354(m, e, 77, jd, cz, k)
	a = m.M
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = e2 + 1
	qC = Fn20354(m, e, 120, e2, 0, cz)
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
	rg = Fn20579(m, l0, b, 116, 0, I, U, d+96, d+48)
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
	rI = Fn20353(m, e, 36, y, Y)
	a = m.M
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	rK = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	fi = rK - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = fi
	rL = Fn20353(m, e, 137, y, k)
	a = m.M
	rM = m.ExcPending
	if rM != 0 {
		goto a
	}
	rN = Fn20354(m, e, 31, i, fi, k)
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
	rW = Fn20590(m, l0, v, l2, 0, 3, b, l4)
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
	sb = Fn20353(m, e, 82, k, X)
	a = m.M
	sc = m.ExcPending
	if sc != 0 {
		goto a
	}
A:
	j7 = 1
	sd = Fn20590(m, l0, v, l2, j7, j7, b, l4)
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
	Fn20493(m, e, b, aZ)
	a = m.M
	sw = m.ExcPending
	if sw != 0 {
		goto a
	}
	Fn20592(m, l0, v, 130, l2, 1, b, k, l4, p)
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
	sA = Fn20354(m, e, 31, i, p, k)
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
	Fn20591(m, l0, aZ, b)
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
	Fn20593(m, l0, b, av, i, aS, X, k, aU&km, l4&km, p, d+52, f, 0)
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
	sN = Fn20354(m, e, 31, i, p, k)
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
	Fn20595(m, l0, b, i, aS, av, -1)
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
	Fn20596(m, l0, b, i, aS, X, av, k1, k2, k2)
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
	Fn20541(m, e, p)
	a = m.M
	tC = m.ExcPending
	if tC != 0 {
		goto a
	}
	tD = Fn20353(m, e, 40, y, aK)
	a = m.M
	tE = m.ExcPending
	if tE != 0 {
		goto a
	}
ay:
	Fn20541(m, e, Y)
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
	Fn20583(m, l0)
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
	Fn20584(m, e, Z, 8908389)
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
	g3 = 25702500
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
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(dY)+uint32(_consts[67]))))
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(g7)+uint32(_consts[67]))))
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
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+uint32(_consts[67]))))
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(hh)+uint32(_consts[67]))))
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
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(ej)+uint32(_consts[67]))))
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(hG)+uint32(_consts[67]))))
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
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = 14105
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
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = 14105
	nk = Fn20461(m, d+96, hP)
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
	ns = Fn20461(m, d+96, hW)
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
	by = Fn20539(m, l0, l1, l3, cE, cE, cE, 4, cE)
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
	Fn20581(m, l0, b)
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
	nP = Fn20060(m, c, 120, l, J, 0)
	a = m.M
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	in = nP
	goto ea
aH:
	Fn20581(m, l0, b)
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
	Fn20550(m, by)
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
	t = Fn19876(m, n6, 52)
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
	iz = Fn20442(m, od, ai)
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
	Fn20588(m, l0, l, aj, cD, l1, l3)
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
	Fn20066(m, bv, cD)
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
	s = Fn19876(m, nW, 52)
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
	Fn19917(m, l0, 9242617, ah+16)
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
	nU = Fn20498(m, bv, aT, io, io)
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
	n4 = Fn20498(m, bv, iv, iw, iw)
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
	Fn19917(m, l0, 9242617, ah+32)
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
	n = Fn19876(m, op, 52)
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
	og = Fn20498(m, bv, iB, iC, iC)
	a = m.M
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	cC = og
	goto fc
fd:
	oi = *(*int32)(unsafe.Add(a, uint32(l0)))
	oj = Fn20442(m, oi, cC)
	a = m.M
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	aE = oj
	goto m
fe:
	om = *(*int32)(unsafe.Add(a, uint32(l0)))
	on = Fn20508(m, om, o, cC)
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
	Fn19917(m, l0, 9242617, ah)
	a = m.M
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	goto fg
e9:
	ow = *(*int32)(unsafe.Add(a, uint32(l0)))
	ox = Fn20442(m, ow, n)
	a = m.M
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	aE = ox
	goto m
fa:
	oA = *(*int32)(unsafe.Add(a, uint32(l0)))
	oB = Fn20508(m, oA, o, n)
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
	Fn20479(m, l0, oI, a1+iH)
	a = m.M
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	goto aI
fj:
	oL = Fn20060(m, c, 178, K, a1, iJ)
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
	oT = Fn20060(m, c, 137, K, C, 0)
	a = m.M
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	goto fm
fn:
	Fn20479(m, l0, aT, eK)
	a = m.M
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	goto q
fo:
	oY = Fn20060(m, c, 137, K, eK, 0)
	a = m.M
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	goto q
eg:
	o4 = Fn20060(m, c, 178, K, eN, C)
	a = m.M
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	goto eh
ei:
	o8 = Fn20060(m, c, 83, iQ, iP, 0)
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
	pj = Fn20060(m, c, 124, K, iT, iT)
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
	Fn20064(m, iS, pe, pf)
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
	pn = Fn20060(m, c, 99, C, J, cG)
	a = m.M
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	goto en
eo:
	pr = Fn20060(m, c, 129, l, bx, 0)
	a = m.M
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	goto ep
eq:
	pv = Fn20060(m, c, 130, l, cG, bx)
	a = m.M
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	cH = by
	goto H
er:
	Fn20550(m, cH)
	a = m.M
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	goto es
et:
	iX = 0
	pB = Fn20060(m, c, 36, l, iX, iX)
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
	pF = Fn20060(m, c, 96, l, bH, iY)
	a = m.M
	pG = m.ExcPending
	if pG != 0 {
		goto a
	}
	goto ft
ex:
	pK = Fn20060(m, c, 7, 0, J, C)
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
	Fn20051(m, c, cM, x, -12)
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
	pZ = Fn20060(m, c, 40, l, i4, 0)
	a = m.M
	p0 = m.ExcPending
	if p0 != 0 {
		goto a
	}
	goto eH
eI:
	i6 = 25702520
	goto eJ
eK:
	i7 = 0
	p6 = Fn20060(m, c, 124, l, i7, i7)
	a = m.M
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
	goto G
eL:
	qc = Fn20060(m, c, 7, 0, J, C)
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
	Fn20051(m, c, cS, x, -12)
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
	q0 = Fn20353(m, e, 137, O, k)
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
	Fn20540(m, e, ad)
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
	ac = Fn20539(m, l0, l1, l3, e8, e8, e8, aG, aS)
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
	Fn20554(m, l0, l3, Y, 16)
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
	qI = Fn20354(m, e, 77, 0, bK, jf)
	a = m.M
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	ji = Fn20353(m, e, 120, aF, e5)
	a = m.M
	qK = m.ExcPending
	if qK != 0 {
		goto a
	}
	e6 = Fn20558(m, l0, j)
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
	Fn20587(m, e, e6, -9)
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
	Fn20588(m, l0, aF, j, l2, l1, l3)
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
	qG = Fn20353(m, e, 120, aF, e5)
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
	q7 = Fn20580(m, h, j)
	a = m.M
	q8 = m.ExcPending
	if q8 != 0 {
		goto a
	}
	jI = q7
fS:
	q9 = Fn20477(m, e, 99, u, aI, am, jI, aI)
	a = m.M
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	rb = Fn20061(m, e, 140, P, am, u, aI)
	a = m.M
	rc = m.ExcPending
	if rc != 0 {
		goto a
	}
	goto aM
fT:
	Fn20540(m, e, ad)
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
	Fn20578(m, e, b, O, qY, fd)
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
	q3 = Fn20354(m, e, 130, P, cz, k)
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
	Fn20550(m, bO)
	a = m.M
	rd = m.ExcPending
	if rd != 0 {
		goto a
	}
	goto cN
cS:
	cW = Fn20485(m, e, 15)
	a = m.M
	ri = m.ExcPending
	if ri != 0 {
		goto a
	}
	rj = Fn20579(m, l0, b, 116, 0, I, U, d+96, d+48)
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
	jM = 25702520
	goto fZ
cT:
	if i == a5 {
		goto aN
	}
	if i == aJ {
		goto aN
	}
	ro = Fn20061(m, e, 28, i, Y, af, a4)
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
	rr = Fn20353(m, e, 51, jP, Y)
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
	ru = Fn20353(m, e, 36, y, Y)
	a = m.M
	rv = m.ExcPending
	if rv != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if a6 != 0 {
		goto f4
	}
	rE = Fn20353(m, e, 136, y, af)
	a = m.M
	rF = m.ExcPending
	if rF != 0 {
		goto a
	}
	rG = Fn20061(m, e, 28, i, ar, af, 0)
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
	rA = Fn20353(m, e, 137, y, k)
	a = m.M
	rB = m.ExcPending
	if rB != 0 {
		goto a
	}
	rC = Fn20354(m, e, 31, i, ar, k)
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
	ry = Fn20061(m, e, 28, i, ar, bN, fh)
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
	rw = Fn20354(m, e, 96, y, cY, cY+bN)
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
	rQ = Fn20354(m, e, 96, y, gJ, X)
	a = m.M
	rR = m.ExcPending
	if rR != 0 {
		goto a
	}
ga:
	rS = Fn20486(m, e, 13, X)
	a = m.M
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
	goto cW
f9:
	Fn20479(m, l0, aT, X)
	a = m.M
	rP = m.ExcPending
	if rP != 0 {
		goto a
	}
	goto ga
cX:
	rU = Fn20589(m, l0, b)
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
	Fn20578(m, e, b, i, z, j3)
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
	r8 = Fn20353(m, e, 77, 0, j3)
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
	Fn20578(m, e, b, i, a8, q)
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
	si = Fn20060(m, e, 77, ka, q, ka)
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
	Fn20479(m, l0, so, q)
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
	sm = Fn20354(m, e, 96, y, fq+kd, q)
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
	sr = Fn20353(m, e, 77, 0, q)
	a = m.M
	ss = m.ExcPending
	if ss != 0 {
		goto a
	}
	aM = q
	as = aL
	goto h
c3:
	Fn20591(m, l0, aZ, b)
	a = m.M
	su = m.ExcPending
	if su != 0 {
		goto a
	}
	goto c4
c5:
	sy = Fn20061(m, e, 28, i, p, af, a4)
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
	Fn20578(m, e, b, i, c8, a9)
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
	sL = Fn20061(m, e, 28, i, p, af, a4)
	a = m.M
	sM = m.ExcPending
	if sM != 0 {
		goto a
	}
	goto ax
da:
	Fn20594(m, l0, b, k, 0, f, aV)
	a = m.M
	sP = m.ExcPending
	if sP != 0 {
		goto a
	}
	goto db
dc:
	sR = Fn20486(m, e, 145, i)
	a = m.M
	sS = m.ExcPending
	if sS != 0 {
		goto a
	}
	goto dd
de:
	sT = Fn20353(m, e, 132, i, 0)
	a = m.M
	sU = m.ExcPending
	if sU != 0 {
		goto a
	}
	goto df
dg:
	Fn20594(m, l0, b, 0, X, f, aV)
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
	Fn20596(m, l0, b, i, aS, X, av, ko, kp, kp)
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
	kz = 25702500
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
	s3 = int32(*(*uint8)(unsafe.Add(a, uint32(fz)+uint32(_consts[67]))))
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(kD)+uint32(_consts[67]))))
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
	dd = Fn20772(m, l0, b, bS, l2)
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
	kU = Fn20769(m, l0, dd, b, 2)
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
	tt = Fn20477(m, de, 50, k, kX, kY, ts, -4)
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
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(fE)+uint32(_consts[67]))))
	ta = int32(*(*uint8)(unsafe.Add(a, uint32(kL)+uint32(_consts[67]))))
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
	ti = Fn20048(m, l0)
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
	tx = Fn20353(m, e, 88, Z, 1)
	a = m.M
	ty = m.ExcPending
	if ty != 0 {
		goto a
	}
	goto dk
dl:
	Fn20592(m, l0, v, 130, ba, 2, b, k, l4, p)
	a = m.M
	tz = m.ExcPending
	if tz != 0 {
		goto a
	}
	goto dm
dn:
	Fn20541(m, e, p)
	a = m.M
	tA = m.ExcPending
	if tA != 0 {
		goto a
	}
	Fn20550(m, bO)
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
	Fn19856(m, r, Q)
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
	tT = *(*int32)(unsafe.Add(a, _consts[61]))
	tU = m.T0[tT].(func(*base.Module, int32) int32)(m, fF)
	a = m.M
	tV = m.ExcPending
	if tV != 0 {
		goto a
	}
	tW = 25702016
	tX = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = tX - tU
	tY = 25702052
	tZ = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = tZ - 1
	goto bH
aZ:
	Fn20066(m, A, F)
	a = m.M
	t3 = m.ExcPending
	if t3 != 0 {
		goto a
	}
	goto a0
a1:
	Fn19857(m, A, G)
	a = m.M
	t4 = m.ExcPending
	if t4 != 0 {
		goto a
	}
	goto T
	goto T
}
func Fn25999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	dQ = Fn25406(m, dO, n)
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
	m5 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>10)&4194302)+uint32(_consts[71]))))
	m6 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>4)&126+m5<<1)+uint32(_consts[72]))))
	bZ = g&31 + m6<<2
v:
	m7 = int32(*(*uint16)(unsafe.Add(a, uint32(bZ<<1)+uint32(_consts[72]))))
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
	nN = *(*int32)(unsafe.Add(a, uint32(nM&iP<<2)+uint32(_consts[73])))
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
	nQ = Fn25998(m, l0+48, l0+24, nP, N)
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
	d = Fn25405(m, n*7)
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
	Fn25999(m, l0, l1, n, fP, l4)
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
	lK = Fn26017(m, l0, cY, n, 2, l4)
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
	Fn26014(m, l0)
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
	Fn25407(m, a5)
	a = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 3
	goto e
bf:
	Fn25999(m, l0, l1, 0, S, l4)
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
	lF = Fn25998(m, fR, l0+24, lE, aR)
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
	Fn25999(m, l0, cY, lK, fP^1, l4)
	a = m.M
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(md)
	Fn26014(m, l0)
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
	mm = Fn25998(m, ht, l0+36, ml, (aD+a1)*12)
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
	mJ = *(*int32)(unsafe.Add(a, uint32(dN<<2)+uint32(_consts[73])))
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
	dP = Fn25405(m, n)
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
	mV = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(q)>>10)&4194302)+uint32(_consts[71]))))
	mW = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(q)>>4)&126+mV<<1)+uint32(_consts[72]))))
	bW = q&31 + mW<<2
C:
	mX = int32(*(*uint16)(unsafe.Add(a, uint32(bW<<1)+uint32(_consts[72]))))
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
	mT = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(q)>>4)&268435454)+uint32(_consts[72]))))
	bW = q&31 + mT<<2
	goto C
c1:
	if uint32(q) < 56320 {
		goto c9
	}
	h6 = 0
da:
	mU = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(q)>>4)&268435454+h6)+uint32(_consts[72]))))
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
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(bX&15)+uint32(_consts[74]))))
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
	m3 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>4)&268435454)+uint32(_consts[72]))))
	bZ = g&31 + m3<<2
	goto v
aN:
	if uint32(g) < 56320 {
		goto db
	}
	ih = 0
dc:
	m4 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>4)&268435454+ih)+uint32(_consts[72]))))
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
	eb = Fn25406(m, d9, b0)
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
	d7 = Fn25406(m, d5, 160)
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
	d6 = Fn25405(m, 160)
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
	ea = Fn25405(m, b0)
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
	nF = *(*int32)(unsafe.Add(a, uint32(nE&b9<<(uint(ca)%32))+uint32(_consts[73])))
	nG = *(*int32)(unsafe.Add(a, uint32(aL-8)))
	nH = *(*int32)(unsafe.Add(a, uint32(nG&b9<<(uint(ca)%32))+uint32(_consts[73])))
	nI = *(*int32)(unsafe.Add(a, uint32(aL-16)))
	nJ = *(*int32)(unsafe.Add(a, uint32(nI&b9<<(uint(ca)%32))+uint32(_consts[73])))
	nK = *(*int32)(unsafe.Add(a, uint32(aL-24)))
	nL = *(*int32)(unsafe.Add(a, uint32(nK&b9<<(uint(ca)%32))+uint32(_consts[73])))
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
	pj = Fn26003(m, b+268, k)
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
	pn = *(*int32)(unsafe.Add(a, uint32(pm&1<<2)+uint32(_consts[73])))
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
	om = Fn26003(m, b+268, aM)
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
	oZ = *(*int32)(unsafe.Add(a, uint32(cA&j6<<2)+uint32(_consts[73])))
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
	oE = *(*int32)(unsafe.Add(a, uint32(c&1<<2)+uint32(_consts[73])))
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
	ki = 24043228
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
	ki = 24043236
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
	pr = Fn25998(m, kr, l0+40, 1, ks)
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
	Fn26000(m, l0, 0, N, e8, e9&1)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 24043100
	goto f
dT:
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if pw&1 != 0 {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 24043212
	goto f
dS:
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if pv&1 != 0 {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 24043180
	goto f
dR:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 24043148
	goto f
dQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 24043132
	goto f
dP:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 24043116
	goto f
gi:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 24043164
	goto f
gh:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 24043196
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
	Fn26000(m, l0, D, cO, fj&255, kS)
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
	Fn26001(m, l0, lo, 4)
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
