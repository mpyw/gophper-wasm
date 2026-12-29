//go:build !arm64 && !amd64

package p32

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p31"
	"unsafe"
)

func Fn4281(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, g0, cV, cW, g1, cX, b, by, l, bz, bA, w, X, Y, bB, s int32
	var g2, g3, at, bC, g4, g5, au, av, g6, cY, g7, bD, g8, g9, ha, cZ int32
	var hb, hc, c0, c1, c2, n, o, p, q, r, c3, hd, aw, he, c4, hf int32
	var hg, hh, hi, bE, c5, hj, hk, c6, c7, ax, hl, hm, ay, Z, hn, ho int32
	var c8, hp, hq, hr, az, x, hs, ht, hu, hv, hw, hx, P, c9, hy, hz int32
	var bF, bG, hA, da, bH, db, aA, aB, hB, dc, hC, hD, dd, bI, de, bJ int32
	var bK, hE, hF, Q, df, hG, hH, bL, bM, hI, dg, bN, dh, aC, aD, hJ int32
	var di, hK, hL, dj, bO, dk, bP, bQ, hM, hN, R, dl, hO, hP, bR, bS int32
	var hQ, dm, bT, dn, aE, aF, hR, do, hS, hT, dp, bU, dq, bV, bW, dr int32
	var bX, ds, H, hU, dt, du, dv, aG, hV, hW, hX, dw, dx, hY, hZ, dy int32
	var h0, h1, h2, h3, h4, h5, h6, h7, dz, h8, h9, dA, ia, ib, ic, dB int32
	var dC, dD, d, e, h, i, j, k, f, g, id, dE, dF, bY, bZ, dG int32
	var dH, ie, dI, aH, dJ, ig, ih, ii, dK, dL, dM, dN, I, ij, ik, il int32
	var im, in, io, ip, iq, ir, is, it, iu, dO, dP, dQ, dR, aI, af, iv int32
	var aJ, iw, dS, dT, S, b0, ix, iy, dU, iz, iA, dV, aK, b1, aL, dW int32
	var iB, iC, iD, y, iE, dX, dY, iF, iG, b2, b3, iH, dZ, b4, d0, aM int32
	var aN, iI, d1, iJ, iK, d2, b5, d3, b6, aO, iL, b7, d4, iM, d5, iN int32
	var iO, d6, iP, aa, d7, d8, d9, ea, aP, iQ, eb, ec, ed, z, iR, iS int32
	var iT, ee, iU, ef, aQ, b8, aR, eg, iV, iW, iX, v, iY, eh, ei, iZ int32
	var i0, b9, ca, i1, ej, cb, ek, aS, aT, i2, el, i3, i4, em, cc, en int32
	var cd, aU, i5, i6, i7, eo, i8, ab, i9, ep, ja, eq, jb, ce, jc, jd int32
	var er, je, es, jf, et, eu, c, jg, ac, jh, ji, jj, jk, ev, jl, jm int32
	var ew, jn, aV, cf, ex, jo, ey, jp, jq, O, ez, jr, eA, js, eB, eC int32
	var jt, eD, ju, jv, jw, jx, jy, cg, T, eE, jz, jA, jB, ch, jC, eF int32
	var ci, aW, ag, eG, aX, jD, cj, jE, t, eH, eI, jF, jG, ck, cl, jH int32
	var eJ, cm, eK, aY, aZ, jI, eL, jJ, jK, eM, cn, eN, co, cp, a0, eO int32
	var jL, a1, cq, jM, jN, jO, cr, eP, J, eQ, jP, ah, jQ, jR, jS, jT int32
	var jU, jV, jW, eR, jX, eS, jY, jZ, j0, eT, j1, U, j2, eU, eV, j3 int32
	var eW, eX, eY, V, eZ, e0, e1, j4, j5, j6, e2, e3, e4, e5, e6, A int32
	var ad, a2, j7, e7, j8, e8, K, e9, j9, ai, ka, kb, kc, kd, ke, kf int32
	var kg, kh, fa, ki, fb, kj, kk, kl, km, u, fc, fd, kn, ko, cs, ct int32
	var kp, fe, cu, ff, a3, a4, kq, fg, kr, ks, fh, cv, fi, cw, cx, a5 int32
	var fj, kt, a6, cy, ku, kv, kw, cz, fk, L, fl, kx, aj, ky, kz, kA int32
	var kB, kC, kD, kE, kF, fm, kG, fn, kH, kI, kJ, fo, kK, W, kL, cA int32
	var cB, kM, fp, fq, fr, fs, kN, kO, ft, fu, a7, kP, fv, kQ, kR, fw int32
	var fx, fy, fz, a8, kS, fA, fB, fC, a9, kT, fD, kU, kV, fE, fF, kW int32
	var kX, kY, fG, fH, fI, fJ, fK, cC, ak, kZ, k0, cD, al, cE, fL, k1 int32
	var k2, fM, k3, fN, fO, fP, fQ, fR, ba, k4, am, fS, k5, bb, fT, k6 int32
	var F, k7, k8, k9, la, fU, fV, lb, fW, lc, bc, fX, ld, fY, bd, B int32
	var le, lf, lg, lh, li, cF, C, lj, lk, ll, lm, fZ, f0, f1, f2, f3 int32
	var f4, be, ln, f5, f6, f7, bf, lo, an, f8, lp, bg, f9, lq, G, lr int32
	var ls, lt, lu, ga, gb, lv, gc, lw, bh, gd, lx, ge, bi, D, ly, lz int32
	var lA, lB, lC, cG, E, lD, lE, lF, lG, gf, gg, gh, gi, lH, gj, gk int32
	var gl, bj, lI, ao, lJ, lK, lL, gm, gn, gp, gq, gr, cH, ap, lM, lN int32
	var cI, aq, cJ, gs, lO, lP, gt, lQ, gu, gv, gw, gx, lR, lS, lT, lU int32
	var lV, lW, lX, lY, lZ, l2, l3, l4, l5, l6, l7, l8, gy, l9, gz, gA int32
	var gB, gC, gD, bk, bl, gE, ma, cK, mb, gF, mc, md, me, gG, mf, cL int32
	var cM, gH, mg, gI, gJ, bm, ar, bn, gK, gL, gM, bo, gN, bp, bq, mh int32
	var mi, cN, mj, mk, gO, ml, mm, gP, mn, mo, cO, gQ, gR, cP, cQ, gS int32
	var mp, mq, gT, gU, mr, gV, ms, mt, mu, cR, br, bs, bt, bu, bv, as int32
	var bw, bx, mv, mw, mx, my, mz, gW, gX, cS, gY, gZ, mA, cT, mB, mC int32
	var mD, mE, mF, mG, mH, mI, mJ int32
	var ae, mK, cU, mL, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV, mW, mX int64
	var mY, mZ, m0, m1, m2, m3, m4, m5, m6 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = g3, g4, ha, hb, hf, hp, hw, hy, hE, hG, hM, hO, hW, h0, ib, iF
	_, _, _, _ = iZ, jx, jF, kn
	N = 0
	g0 = m.G0
	cV = g0 - 480
	m.G0 = cV
	if l1 != 0 {
		goto aq
	}
	cW = 41060
ar:
	g1 = l0
	cX = -1
	b = cV
	by = N
	l = N
	bz = N
	bA = N
	w = N
	X = N
	Y = N
	bB = N
	s = N
	g2 = cW
as:
	switch cX - 1 {
	case 0:
		dD = by
		d = l
		e = bz
		h = bA
		i = w
		j = X
		k = Y
		f = bB
		g = s
		goto at
	case 1:
		c2 = by
		n = bz
		o = bA
		p = X
		q = Y
		r = bB
		goto au
	default:
	}
	g3 = 25635528
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	bC = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = bC
	g4 = 25546068
	g5 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = 3200
	*(*int32)(unsafe.Add(a, _consts[2])) = g5
	*(*uint8)(unsafe.Add(a, _consts[3])) = uint8(bC)
	*(*uint8)(unsafe.Add(a, _consts[4])) = uint8(bC)
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = Y
	au = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = au
	av = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = at
	Fn11763(m, b+408, g1)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = at
	cY = Fn9467(m)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = at
	bD = 0
	Fn11260(m, cY, bD, bD, bD)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	g9 = 1
	*(*uint8)(unsafe.Add(a, _consts[8])) = uint8(g9)
	ha = 25637712
	cZ = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = g2 | cZ
	hb = 25638312
	hc = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = b + 240
	c0 = b + 240
	c1 = b + 12
	if c1 == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(c0))) = c1
	c2 = 0
	n = av
	o = at
	p = hc
	q = cZ
	r = au
au:
	c3 = -1
	if c2 != 0 {
		az = c3
		x = w
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = o
	hd = *(*int32)(unsafe.Add(a, _consts[11]))
	aw = m.T0[hd].(func(*base.Module, int32, int32) int32)(m, b+408, 8)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if c4 != 0 {
		goto aw
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = o
	Fn11770(m, b+408)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	if aw != 0 {
		goto ay
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[12]))
	if c8 != 0 {
		goto az
	}
aA:
	hr = 1
	*(*uint8)(unsafe.Add(a, _consts[13])) = uint8(hr)
	az = c3
	x = w
D:
	*(*int32)(unsafe.Add(a, _consts[10])) = p
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	hs = 1
	*(*uint8)(unsafe.Add(a, _consts[4])) = uint8(hs)
	ht = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[1])) = ht
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = o
	Fn11770(m, b+408)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	if az != 0 {
		goto aB
	}
	hv = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if hv == 1 {
		goto aC
	}
	H = 0
aD:
	hU = *(*int32)(unsafe.Add(a, _consts[15]))
	if hU == 0 {
		goto E
	}
	dt = *(*int32)(unsafe.Add(a, _consts[7]))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+20))
	if du == 0 {
		goto E
	}
	dv = *(*int32)(unsafe.Add(a, uint32(dt)+16))
	aG = dv
aE:
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+8)))
	if hV != 0 {
		goto aF
	}
aG:
	dy = aG + 24
	if dy != dv+du*24 {
		aG = dy
		goto aE
	}
E:
	h0 = 25638833
	h1 = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	h2 = h1 | 1
	*(*uint8)(unsafe.Add(a, _consts[16])) = uint8(h2)
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = o
	Fn7318(m)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = o
	Fn11863(m)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = o
	Fn8996(m)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = o
	Fn7320(m)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = o
	Fn10016(m, 0)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = o
	dz = 0
	Fn11260(m, 25638224, dz, 1104, dz)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = n
	h9 = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if h9 == 1 {
		goto aH
	}
	ib = 25638312
	ic = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = b + 16
	dB = b + 16
	dC = b + 12
	if dC == 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(dB)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(dB))) = dC
	dD = 0
	d = ic
	e = n
	h = o
	i = x
	j = p
	k = q
	f = r
	g = H
at:
	if dD != 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	Fn4283(m)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = d
	dE = *(*int32)(unsafe.Add(a, _consts[7]))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+20))
	if dF == 0 {
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(dE)+16))
	bZ = 24
	dG = dF * bZ
	dH = dG - bZ
	ie = base.I32_div_u_s(dH, bZ)
	dI = (ie + 1) & 3
	if dI != 0 {
		goto aK
	}
	dN = bY
aL:
	if uint32(dH) < 72 {
		goto l
	}
	I = dN
aM:
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(I+8))))
	if ij != 0 {
		goto aN
	}
aO:
	im = int32(*(*uint8)(unsafe.Add(a, uint32(I+32))))
	if im != 0 {
		goto aP
	}
aQ:
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(I+56))))
	if ip != 0 {
		goto aR
	}
aS:
	is = int32(*(*uint8)(unsafe.Add(a, uint32(I+80))))
	if is != 0 {
		goto aT
	}
aU:
	dO = I + 96
	if dO != bY+dG {
		I = dO
		goto aM
	}
l:
	dP = *(*int32)(unsafe.Add(a, _consts[7]))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+20))
	if dQ == 0 {
		goto m
	}
	dR = *(*int32)(unsafe.Add(a, uint32(dP)+16))
	aI = dR
	af = 0
aV:
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+8)))
	if iv == 0 {
		aa = af
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+266)))
	if iw != 1 {
		aa = af
		goto f
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aJ)+68))
	if dS == 0 {
		aa = af
		goto f
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	S = dT
aW:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+24)))
	switch b0 - 62 {
	case 0:
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10:
		goto c
	case 11:
		goto aX
	default:
	}
	if b0 == 0 {
		goto g
	}
	if b0 == 149 {
		goto g
	}
c:
	iP = 0
	*(*uint8)(unsafe.Add(a, uint32(aJ)+266)) = uint8(iP)
	aa = 1
f:
	d7 = aI + 24
	if d7 != dR+dQ*24 {
		aI = d7
		af = aa
		goto aV
	}
	if aa&1 != 0 {
		goto l
	}
	d8 = *(*int32)(unsafe.Add(a, _consts[7]))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+20))
	if d9 == 0 {
		goto m
	}
	ea = *(*int32)(unsafe.Add(a, uint32(d8)+16))
	aP = ea
aY:
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+8)))
	if iQ == 0 {
		goto n
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aP)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+68))
	if ec == 0 {
		goto n
	}
	ed = *(*int32)(unsafe.Add(a, uint32(eb)+72))
	z = ed
aZ:
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(z)+24)))
	if iR != 73 {
		goto b
	}
	iS = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if iS == 1 {
		goto b
	}
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(z)+25)))
	if iT != 1 {
		goto b
	}
	ee = *(*int32)(unsafe.Add(a, uint32(z)+4))
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+8)))
	if iU != 6 {
		goto b
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	aQ = 0
a0:
	b8 = aQ + ef
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b8+16))))
	if uint32((aR-48)&255) < 10 {
		goto F
	}
	if uint32((aR&223-65)&255) < 26 {
		goto F
	}
	eg = aR - 43
	if 3 < uint32(eg) {
		goto G
	}
	if eg == 1 {
		goto G
	}
F:
	aQ = aQ + 1
	goto a0
aq:
	cW = 172132
	goto ar
a1:
	*(*int32)(unsafe.Add(a, _consts[7])) = 0
	m.G0 = b + 480
	return cR
a:
	mz = int32(m.ExcTag)
	m6 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if mz == 0 {
		goto a2
	}
	m.ExcPending = 1
a3:
	return 0
o:
	*(*int32)(unsafe.Add(a, _consts[9])) = as
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = bt
	mv = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn11320(m, mv)
	a = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = bt
	mx = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn9443(m, mx)
	a = m.M
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	goto a1
aB:
	*(*int32)(unsafe.Add(a, _consts[6])) = n
	cR = az
	br = l
	bs = n
	bt = o
	bu = x
	bv = p
	as = q
	bw = r
	bx = s
	goto o
av:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = o
	hf = Fn11305(m, 25638268, c4)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = o
	Fn10128(m, aw, 0)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	bE = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[12]))
	if c5 == bE {
		ay = bE
		Z = w
		goto p
	}
	hj = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if hj != 0 {
		goto a4
	}
	c7 = c5
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = o
	ax = Fn9983(m, c7, 1)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	if ax != -1 {
		goto a6
	}
	hm = 1
	*(*uint8)(unsafe.Add(a, _consts[13])) = uint8(hm)
	ay = -1
	Z = ax
p:
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = o
	Fn11621(m, aw)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = o
	Fn9488(m, aw)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	az = ay
	x = Z
	goto D
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = o
	Fn11883(m)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[12]))
	if c6 == 0 {
		ay = bE
		Z = w
		goto p
	}
	c7 = c6
	goto a5
a6:
	ay = ax
	Z = ax
	goto p
az:
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = o
	hp = Fn9983(m, c8, 1)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	goto aA
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = o
	hw = 25638224
	hx = *(*int32)(unsafe.Add(a, _consts[19]))
	P = *(*int32)(unsafe.Add(a, uint32(hx)+292))
	c9 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if c9 == 0 {
		goto a7
	}
	bF = c9
a8:
	bG = *(*int32)(unsafe.Add(a, _consts[20]))
	hA = *(*int32)(unsafe.Add(a, _consts[21]))
	da = *(*int32)(unsafe.Add(a, uint32(bG+(hA|bF)<<2)))
	if da == -1 {
		goto a9
	}
	bH = da + bG
	db = *(*int32)(unsafe.Add(a, uint32(bH)+20))
	if db == P {
		bJ = bH
		goto H
	}
	aA = bH
	aB = db
ba:
	hB = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	if hB != bF {
		goto q
	}
	if aB == 0 {
		goto q
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	hC = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if dc != hC {
		goto q
	}
	hD = Fn28009(m, aB+16, P+16, dc)
	a = m.M
	if hD == 0 {
		bJ = aA
		goto H
	}
q:
	dd = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if dd == -1 {
		goto bb
	}
	bI = dd + bG
	de = *(*int32)(unsafe.Add(a, uint32(bI)+20))
	if de != P {
		aA = bI
		aB = de
		goto ba
	}
	bJ = bI
H:
	bK = bJ
I:
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = o
	hE = 25638224
	hF = *(*int32)(unsafe.Add(a, _consts[19]))
	Q = *(*int32)(unsafe.Add(a, uint32(hF)+296))
	df = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if df == 0 {
		goto bc
	}
	bL = df
bd:
	bM = *(*int32)(unsafe.Add(a, _consts[20]))
	hI = *(*int32)(unsafe.Add(a, _consts[21]))
	dg = *(*int32)(unsafe.Add(a, uint32(bM+(hI|bL)<<2)))
	if dg == -1 {
		goto be
	}
	bN = dg + bM
	dh = *(*int32)(unsafe.Add(a, uint32(bN)+20))
	if dh == Q {
		bP = bN
		goto J
	}
	aC = bN
	aD = dh
bf:
	hJ = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	if hJ != bL {
		goto r
	}
	if aD == 0 {
		goto r
	}
	di = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	hK = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if di != hK {
		goto r
	}
	hL = Fn28009(m, aD+16, Q+16, di)
	a = m.M
	if hL == 0 {
		bP = aC
		goto J
	}
r:
	dj = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if dj == -1 {
		goto bg
	}
	bO = dj + bM
	dk = *(*int32)(unsafe.Add(a, uint32(bO)+20))
	if dk != Q {
		aC = bO
		aD = dk
		goto bf
	}
	bP = bO
J:
	bQ = bP
K:
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = o
	hM = 25638224
	hN = *(*int32)(unsafe.Add(a, _consts[19]))
	R = *(*int32)(unsafe.Add(a, uint32(hN)+300))
	dl = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if dl == 0 {
		goto bh
	}
	bR = dl
bi:
	bS = *(*int32)(unsafe.Add(a, _consts[20]))
	hQ = *(*int32)(unsafe.Add(a, _consts[21]))
	dm = *(*int32)(unsafe.Add(a, uint32(bS+(hQ|bR)<<2)))
	if dm == -1 {
		goto bj
	}
	bT = dm + bS
	dn = *(*int32)(unsafe.Add(a, uint32(bT)+20))
	if dn == R {
		bV = bT
		goto L
	}
	aE = bT
	aF = dn
bk:
	hR = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	if hR != bR {
		goto s
	}
	if aF == 0 {
		goto s
	}
	do = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	hS = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if do != hS {
		goto s
	}
	hT = Fn28009(m, aF+16, R+16, do)
	a = m.M
	if hT == 0 {
		bV = aE
		goto L
	}
s:
	dp = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if dp == -1 {
		goto bl
	}
	bU = dp + bS
	dq = *(*int32)(unsafe.Add(a, uint32(bU)+20))
	if dq != R {
		aE = bU
		aF = dq
		goto bk
	}
	bV = bU
L:
	bW = bV
M:
	dr = base.B2i32(bK != 0)
	if bQ != 0 {
		goto bm
	}
	bX = dr
bn:
	if bW != 0 {
		goto bo
	}
	ds = bX
bp:
	H = ds
	goto aD
a7:
	hy = Fn11774(m, P)
	a = m.M
	hz = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bF = hz
	goto a8
a9:
	bK = 0
	goto I
bb:
	bK = 0
	goto I
bc:
	hG = Fn11774(m, Q)
	a = m.M
	hH = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bL = hH
	goto bd
be:
	bQ = 0
	goto K
bg:
	bQ = 0
	goto K
bh:
	hO = Fn11774(m, R)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bR = hP
	goto bi
bj:
	bW = 0
	goto M
bl:
	bW = 0
	goto M
bm:
	bX = dr | 2
	goto bn
bo:
	ds = bX | 4
	goto bp
aF:
	hW = 25638376
	hX = *(*int32)(unsafe.Add(a, _consts[22]))
	dw = *(*int32)(unsafe.Add(a, uint32(aG)))
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = r
	*(*int32)(unsafe.Add(a, _consts[22])) = b + 192
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dw + 4
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = o
	dx = Fn9960(m, 9006436, 24)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	if dx != 0 {
		goto bq
	}
br:
	*(*int32)(unsafe.Add(a, _consts[22])) = hX
	goto aG
bq:
	hZ = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw)+248)) = hZ
	goto br
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = o
	dA = 0
	Fn4146(m, dA, 9219224, dA)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	*(*int32)(unsafe.Add(a, _consts[6])) = e
	*(*int32)(unsafe.Add(a, _consts[10])) = d
	cR = -1
	br = d
	bs = e
	bt = h
	bu = i
	bv = j
	as = k
	bw = f
	bx = g
	goto o
aK:
	aH = bY
	dJ = dI * 24
bs:
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(aH+8))))
	if ig != 0 {
		goto bt
	}
bu:
	dK = 24
	dL = aH + dK
	dM = dJ - dK
	if dM != 0 {
		aH = dL
		dJ = dM
		goto bs
	}
	dN = dL
	goto aL
bt:
	ih = *(*int32)(unsafe.Add(a, uint32(aH)))
	ii = 1
	*(*uint8)(unsafe.Add(a, uint32(ih)+266)) = uint8(ii)
	goto bu
aN:
	ik = *(*int32)(unsafe.Add(a, uint32(I)))
	il = 1
	*(*uint8)(unsafe.Add(a, uint32(ik)+266)) = uint8(il)
	goto aO
aP:
	in = *(*int32)(unsafe.Add(a, uint32(I+24)))
	io = 1
	*(*uint8)(unsafe.Add(a, uint32(in)+266)) = uint8(io)
	goto aQ
aR:
	iq = *(*int32)(unsafe.Add(a, uint32(I+48)))
	ir = 1
	*(*uint8)(unsafe.Add(a, uint32(iq)+266)) = uint8(ir)
	goto aS
aT:
	it = *(*int32)(unsafe.Add(a, uint32(I+72)))
	iu = 1
	*(*uint8)(unsafe.Add(a, uint32(it)+266)) = uint8(iu)
	goto aU
m:
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	c = Fn4172(m)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	ac = Fn9465(m)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 38654705664
	*(*int64)(unsafe.Add(a, uint32(ac))) = 94489280513
	ji = 0
	*(*uint8)(unsafe.Add(a, uint32(ac)+25)) = uint8(ji)
	*(*int32)(unsafe.Add(a, _consts[23])) = ac
	mK = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(ac)+16)) = mK
	jj = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	*(*uint8)(unsafe.Add(a, uint32(ac)+24)) = uint8(jj)
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	Fn11618(m, c+4, 2, 1)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	ev = 1
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ev
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ev
	jl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = jl | 33554432
	jm = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = base.B2i32(jm != -1)
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	ew = Fn9463(m)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = ew
	*(*int32)(unsafe.Add(a, uint32(ew)+8)) = 1
	aV = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(aV)+24)) = cf
	cU = 0
	*(*int64)(unsafe.Add(a, uint32(aV)+16)) = cU
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = cU
	*(*int64)(unsafe.Add(a, uint32(aV))) = cU
	ex = *(*int32)(unsafe.Add(a, uint32(c)+72))
	jo = 318
	*(*uint16)(unsafe.Add(a, uint32(ex)+24)) = uint16(jo)
	*(*int32)(unsafe.Add(a, uint32(ex)+4)) = cf
	ey = *(*int32)(unsafe.Add(a, uint32(c)+72))
	jp = *(*int32)(unsafe.Add(a, uint32(c)+128))
	jq = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	*(*int32)(unsafe.Add(a, uint32(ey)+4)) = jp + jq<<4
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	O = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(O)+24)))
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+uint32(_consts[27]))))
	eA = *(*int32)(unsafe.Add(a, _consts[28]))
	js = int32(*(*uint8)(unsafe.Add(a, uint32(eA+ez<<2)+2)))
	if js&128 == cf {
		goto N
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(O)+25)))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(O)+26)))
	if uint32(eC) <= uint32(eB) {
		goto N
	}
	*(*uint8)(unsafe.Add(a, uint32(O)+25)) = uint8(eC)
	*(*uint8)(unsafe.Add(a, uint32(O)+26)) = uint8(eB)
	mL = *(*int64)(unsafe.Add(a, uint32(O)+4))
	*(*int64)(unsafe.Add(a, uint32(O)+4)) = base.I64_rotl(mL, int64(32))
N:
	jt = *(*int32)(unsafe.Add(a, _consts[29]))
	eD = 2
	ju = *(*int32)(unsafe.Add(a, uint32(eA+jr<<(uint(eD)%32))))
	jv = Fn10913(m, ju, O)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, uint32(jt+jv<<(uint(eD)%32))))
	*(*int32)(unsafe.Add(a, uint32(O))) = jw
	jx = 25637636
	jy = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(c))) = jy
	cg = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = cg
	T = *(*int32)(unsafe.Add(a, _consts[30]))
	eE = *(*int32)(unsafe.Add(a, uint32(T)+40))
	*(*int32)(unsafe.Add(a, uint32(T)+40)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	jz = *(*int32)(unsafe.Add(a, uint32(T)+20))
	jA = *(*int32)(unsafe.Add(a, uint32(c)+180))
	Fn11277(m, c+160, jz+jA, cg)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if ch == 0 {
		goto O
	}
	jC = *(*int32)(unsafe.Add(a, uint32(T)+16))
	eF = 0
	ci = eF
	aW = jC + ch*24
	ag = eF
	eG = ch
bv:
	aX = aW - 24
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(aW-16))))
	if jD != 0 {
		goto bw
	}
	eW = ci
	eX = ag
bx:
	eY = eG - 1
	if eY != 0 {
		ci = eW
		aW = aX
		ag = eX
		eG = eY
		goto bv
	}
O:
	*(*int32)(unsafe.Add(a, uint32(T)+40)) = eE
	V = *(*int32)(unsafe.Add(a, _consts[31]))
	eZ = *(*int32)(unsafe.Add(a, uint32(V)+40))
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(V)+40)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	e1 = c + 204
	j4 = *(*int32)(unsafe.Add(a, uint32(V)+20))
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+224))
	Fn11277(m, e1, j4+j5, e0)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, _consts[32]))
	e3 = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if e2 != e3 {
		goto by
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(V)+40)) = eZ
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	fs = 0
	Fn11346(m, e1, 3201, fs, fs)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	Fn4235(m)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if ft != 0 {
		goto bA
	}
bB:
	fx = *(*int32)(unsafe.Add(a, _consts[7]))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+20))
	if fy != 0 {
		goto bC
	}
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	kW = *(*int32)(unsafe.Add(a, _consts[33]))
	kX = *(*int32)(unsafe.Add(a, _consts[34]))
	Fn9420(m, c, kW, kX)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	fG = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if fG == 0 {
		goto h
	}
	fH = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if fH == 0 {
		goto h
	}
	fI = *(*int32)(unsafe.Add(a, uint32(c)+280))
	fJ = fI + fG<<4
	fK = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cC = fI
	ak = fK
bE:
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+24)))
	if kZ == 145 {
		goto bF
	}
	fO = cC
bG:
	fP = ak + 28
	if uint32(fP) < uint32(fK+fH*28) {
		cC = fO
		ak = fP
		goto bE
	}
h:
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if fQ != 0 {
		goto bH
	}
bI:
	f2 = *(*int32)(unsafe.Add(a, _consts[7]))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+20))
	if f3 != 0 {
		goto bJ
	}
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	Fn11320(m, 25545976)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, _consts[7]))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+20))
	if gk != 0 {
		goto bL
	}
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	Fn4235(m)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	lS = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if lS == 1 {
		goto bN
	}
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	lT = Fn4287(m, c)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	lV = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(lV)+92)) = lT
	lW = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if lW == 1 {
		goto bP
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	Fn4273(m, f)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	lY = *(*int32)(unsafe.Add(a, _consts[37]))
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+20))
	*(*int32)(unsafe.Add(a, _consts[38])) = lZ
	l2 = *(*int32)(unsafe.Add(a, _consts[39]))
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, _consts[32])) = l3
	l4 = *(*int32)(unsafe.Add(a, _consts[15]))
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	*(*int32)(unsafe.Add(a, _consts[40])) = l5
	l6 = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if l6 == 1 {
		goto bR
	}
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	l7 = *(*int32)(unsafe.Add(a, _consts[7]))
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+24))
	gy = Fn4227(m, l8<<2+4)
	a = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	gz = 0
	gA = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(gA)+96)) = gy
	gB = *(*int32)(unsafe.Add(a, _consts[7]))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+20))
	if gC != 0 {
		goto bT
	}
	gI = gy
	gJ = gz
bU:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(gI+gJ<<2))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	ar = *(*int32)(unsafe.Add(a, _consts[41]))
	bn = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if bn <= bm {
		goto P
	}
	gK = bn & 3
	gL = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	gM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 4 <= uint32(bn) {
		goto bV
	}
	gQ = bm
bW:
	gR = gQ << 2
	cP = gM + gR
	cQ = gR + gL
	gS = gK
bX:
	mp = *(*int32)(unsafe.Add(a, uint32(cP)))
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+8))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = mq
	gT = 4
	gU = gS - 1
	if gU != 0 {
		cP = cP + gT
		cQ = cQ + gT
		gS = gU
		goto bX
	}
P:
	mr = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	*(*int32)(unsafe.Add(a, uint32(ar)+24)) = mr
	gV = *(*int32)(unsafe.Add(a, _consts[36]))
	ms = *(*int32)(unsafe.Add(a, uint32(gV)+132))
	*(*int32)(unsafe.Add(a, uint32(gV)+140)) = ms
	mt = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if mt == 1 {
		goto bY
	}
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	Fn11320(m, 25545976)
	a = m.M
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	cR = 0
	br = d
	bs = e
	bt = h
	bu = i
	bv = j
	as = k
	bw = f
	bx = g
	goto o
g:
	d6 = S + 28
	if uint32(d6) < uint32(dT+dS*28) {
		S = d6
		goto aW
	}
	aa = af
	goto f
aX:
	ix = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if ix == 1 {
		goto c
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(S)+25)))
	if iy != 1 {
		goto c
	}
	dU = *(*int32)(unsafe.Add(a, uint32(S)+4))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+8)))
	if iz != 6 {
		goto c
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(S)+27)))
	if iA != 0 {
		goto c
	}
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	aK = 0
b0:
	b1 = aK + dV
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b1+16))))
	if uint32((aL-48)&255) < 10 {
		goto Q
	}
	if uint32((aL&223-65)&255) < 26 {
		goto Q
	}
	dW = aL - 43
	if 3 < uint32(dW) {
		goto R
	}
	if dW == 1 {
		goto R
	}
Q:
	aK = aK + 1
	goto b0
b1:
	if aK == 0 {
		goto t
	}
	if aL != 58 {
		goto t
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(b1+17))))
	if iB != 47 {
		goto t
	}
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(b1+18))))
	if iC == 47 {
		goto c
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	iD = *(*int32)(unsafe.Add(a, _consts[42]))
	y = m.T0[iD].(func(*base.Module, int32) int32)(m, dV)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	dX = *(*int32)(unsafe.Add(a, _consts[7]))
	dY = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if dY == 0 {
		goto b2
	}
	b2 = dY
b3:
	b3 = *(*int32)(unsafe.Add(a, uint32(dX)+16))
	iH = *(*int32)(unsafe.Add(a, uint32(dX)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(b3+(iH|b2)<<2)))
	if dZ == -1 {
		goto b4
	}
	b4 = dZ + b3
	d0 = *(*int32)(unsafe.Add(a, uint32(b4)+20))
	if d0 == y {
		b6 = b4
		goto S
	}
	aM = b4
	aN = d0
b5:
	iI = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	if iI != b2 {
		goto u
	}
	if aN == 0 {
		goto u
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	iJ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if d1 != iJ {
		goto u
	}
	iK = Fn28009(m, aN+16, y+16, d1)
	a = m.M
	if iK == 0 {
		b6 = aM
		goto S
	}
u:
	d2 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if d2 == -1 {
		goto b6
	}
	b5 = d2 + b3
	d3 = *(*int32)(unsafe.Add(a, uint32(b5)+20))
	if d3 != y {
		aM = b5
		aN = d3
		goto b5
	}
	b6 = b5
S:
	aO = b6
T:
	if aO != 0 {
		goto b7
	}
	b7 = 0
b8:
	d4 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if d4&64 != 0 {
		goto v
	}
	iM = *(*int32)(unsafe.Add(a, uint32(y)))
	d5 = iM - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = d5
	if d5 != 0 {
		goto v
	}
	if d4&128 != 0 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	Fn9443(m, y)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
v:
	if b7 == 0 {
		goto c
	}
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+266)))
	if iO != 1 {
		goto c
	}
	goto g
R:
	goto b1
b2:
	iF = Fn11774(m, y)
	a = m.M
	iG = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b2 = iG
	goto b3
b4:
	aO = 0
	goto T
b6:
	aO = 0
	goto T
b7:
	iL = *(*int32)(unsafe.Add(a, uint32(aO)))
	b7 = iL
	goto b8
b9:
	Fn28045(m, y)
	a = m.M
	goto v
n:
	eu = aP + 24
	if eu != ea+d9*24 {
		aP = eu
		goto aY
	}
	goto m
b:
	et = z + 28
	if uint32(et) < uint32(ed+ec*28) {
		z = et
		goto aZ
	}
	goto n
ca:
	if aQ == 0 {
		goto w
	}
	if aR != 58 {
		goto w
	}
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(b8+17))))
	if iV != 47 {
		goto w
	}
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(b8+18))))
	if iW == 47 {
		goto b
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	iX = *(*int32)(unsafe.Add(a, _consts[42]))
	v = m.T0[iX].(func(*base.Module, int32) int32)(m, ef)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	if v == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	eh = *(*int32)(unsafe.Add(a, _consts[7]))
	ei = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if ei == 0 {
		goto cb
	}
	b9 = ei
cc:
	ca = *(*int32)(unsafe.Add(a, uint32(eh)+16))
	i1 = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(ca+(i1|b9)<<2)))
	if ej == -1 {
		goto cd
	}
	cb = ej + ca
	ek = *(*int32)(unsafe.Add(a, uint32(cb)+20))
	if ek == v {
		cd = cb
		goto U
	}
	aS = cb
	aT = ek
ce:
	i2 = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	if i2 != b9 {
		goto x
	}
	if aT == 0 {
		goto x
	}
	el = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	i3 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if el != i3 {
		goto x
	}
	i4 = Fn28009(m, aT+16, v+16, el)
	a = m.M
	if i4 == 0 {
		cd = aS
		goto U
	}
x:
	em = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	if em == -1 {
		goto cf
	}
	cc = em + ca
	en = *(*int32)(unsafe.Add(a, uint32(cc)+20))
	if en != v {
		aS = cc
		aT = en
		goto ce
	}
	cd = cc
U:
	aU = cd
V:
	if aU == 0 {
		goto y
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(aU)))
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(i5)+266)))
	if i6 != 1 {
		goto y
	}
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+27)))
	if i7 != 0 {
		goto y
	}
	eo = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+26)) = uint8(eo)
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = -1
	*(*uint16)(unsafe.Add(a, uint32(z)+24)) = uint16(eo)
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = -1
z:
	er = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if er&64 != 0 {
		goto b
	}
	je = *(*int32)(unsafe.Add(a, uint32(v)))
	es = je - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = es
	if es != 0 {
		goto b
	}
	if er&128 != 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	Fn9443(m, v)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	goto b
G:
	goto ca
y:
	i8 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(i8)))
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+16)))
	if i9 == 47 {
		goto z
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if ep&64 != 0 {
		goto A
	}
	ja = *(*int32)(unsafe.Add(a, uint32(ab)))
	eq = ja - 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eq
	if eq != 0 {
		goto A
	}
	if ep&128 != 0 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	Fn9443(m, ab)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
A:
	ce = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(ce))) = v
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if jc&64 != 0 {
		goto ci
	}
	jd = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = jd + 1
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = 262
	goto z
cb:
	iZ = Fn11774(m, v)
	a = m.M
	i0 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b9 = i0
	goto cc
cd:
	aU = 0
	goto V
cf:
	aU = 0
	goto V
ch:
	Fn28045(m, ab)
	a = m.M
	goto A
ci:
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = 6
	goto z
cg:
	Fn28045(m, v)
	a = m.M
	goto b
bw:
	cj = *(*int32)(unsafe.Add(a, uint32(aX)))
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if jE != 2 {
		goto O
	}
	t = *(*int32)(unsafe.Add(a, uint32(cj)+104))
	if ag != t {
		goto cj
	}
	if ci&1 == 0 {
		U = ag
		goto d
	}
	cr = ag
W:
	eP = *(*int32)(unsafe.Add(a, uint32(c)+180))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = eP + 1
	J = *(*int32)(unsafe.Add(a, uint32(aW-4)))
	eQ = eP * 24
	jP = *(*int32)(unsafe.Add(a, uint32(c)+176))
	ah = eQ + jP
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(ah))) = cj
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if jQ&64 != 0 {
		goto ck
	}
	jR = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = jR & -17
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if jS&64 == 0 {
		goto cl
	}
cm:
	jU = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if jU == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
		jV = *(*int32)(unsafe.Add(a, uint32(J)+12))
		jW = Fn11775(m, J+16, jV)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(J)+8)) = jW
	}
ck:
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = J
	eR = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = eR
	jX = *(*int32)(unsafe.Add(a, uint32(c)+172))
	eS = (eR | jX) << 2
	jY = *(*int32)(unsafe.Add(a, uint32(c)+176))
	jZ = *(*int32)(unsafe.Add(a, uint32(eS+jY)))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+176))
	*(*int32)(unsafe.Add(a, uint32(j0+eS))) = eQ
	eT = 1
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = j1 + eT
	eU = eT
	eV = cr
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	Fn11315(m, T, aX)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	eW = eU
	eX = eV
	goto bx
d:
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	m.T0[eE].(func(*base.Module, int32))(m, aX)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	eU = 0
	eV = U
	goto cn
cj:
	if t == 0 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	eH = *(*int32)(unsafe.Add(a, _consts[7]))
	eI = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if eI == 0 {
		goto cp
	}
	ck = eI
cq:
	cl = *(*int32)(unsafe.Add(a, uint32(eH)+16))
	jH = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(cl+(jH|ck)<<2)))
	if eJ == -1 {
		goto cr
	}
	cm = eJ + cl
	eK = *(*int32)(unsafe.Add(a, uint32(cm)+20))
	if eK == t {
		co = cm
		goto X
	}
	aY = cm
	aZ = eK
cs:
	jI = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	if jI != ck {
		goto B
	}
	if aZ == 0 {
		goto B
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	jJ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if eL != jJ {
		goto B
	}
	jK = Fn28009(m, aZ+16, t+16, eL)
	a = m.M
	if jK == 0 {
		co = aY
		goto X
	}
B:
	eM = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if eM == -1 {
		goto ct
	}
	cn = eM + cl
	eN = *(*int32)(unsafe.Add(a, uint32(cn)+20))
	if eN != t {
		aY = cn
		aZ = eN
		goto cs
	}
	co = cn
X:
	cp = co
Y:
	if cp != 0 {
		goto cu
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if uint32(a0) < 16 {
		goto cv
	}
	if a0 == 16 {
		goto cw
	}
	eO = t + 16
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(eO+a0-15))))
	if jL != 58 {
		goto cx
	}
	a1 = a0 - 1
cy:
	cq = a1 - 1
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(a1+t))))
	if jM == 40 {
		goto cz
	}
	if a1 != 16 {
		a1 = cq
		goto cy
	}
cz:
	if cq == 15 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	jN = *(*int32)(unsafe.Add(a, _consts[7]))
	jO = Fn11258(m, jN, eO, cq-15)
	a = m.M
	if jO != 0 {
		cr = t
		goto W
	}
	U = t
	goto d
co:
	U = 0
	goto d
cp:
	jF = Fn11774(m, t)
	a = m.M
	jG = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ck = jG
	goto cq
cr:
	cp = 0
	goto Y
ct:
	cp = 0
	goto Y
cu:
	cr = t
	goto W
cv:
	U = t
	goto d
cw:
	U = t
	goto d
cx:
	U = t
	goto d
cA:
	U = t
	goto d
cl:
	jT = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = jT + 1
	goto cm
by:
	e4 = *(*int32)(unsafe.Add(a, uint32(V)+16))
	e5 = 24
	e6 = 0
	A = e4 + e2*e5
	ad = e6
	a2 = e6
cB:
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if j7 != 0 {
		goto cC
	}
	fp = ad
	fq = a2
cD:
	fr = A + 24
	if fr != e4+e3*e5 {
		A = fr
		ad = fp
		a2 = fq
		goto cB
	}
	goto bz
cC:
	e7 = *(*int32)(unsafe.Add(a, uint32(A)))
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(e7))))
	if j8 == 1 {
		goto cE
	}
	u = *(*int32)(unsafe.Add(a, uint32(e7)+320))
	if ad != u {
		goto cF
	}
	if a2&1 == 0 {
		W = ad
		goto e
	}
	cz = ad
Z:
	fk = *(*int32)(unsafe.Add(a, uint32(c)+224))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = fk + 1
	L = *(*int32)(unsafe.Add(a, uint32(A)+20))
	mN = *(*int64)(unsafe.Add(a, uint32(A)))
	fl = fk * 24
	kx = *(*int32)(unsafe.Add(a, uint32(c)+220))
	aj = fl + kx
	ky = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ky
	*(*int64)(unsafe.Add(a, uint32(aj))) = mN
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if kz&64 != 0 {
		goto cG
	}
	kA = *(*int32)(unsafe.Add(a, uint32(c)+212))
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = kA & -17
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if kB&64 == 0 {
		goto cH
	}
cI:
	kD = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if kD == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
		kE = *(*int32)(unsafe.Add(a, uint32(L)+12))
		kF = Fn11775(m, L+16, kE)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(L)+8)) = kF
	}
cG:
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = L
	fm = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = fm
	kG = *(*int32)(unsafe.Add(a, uint32(c)+216))
	fn = (fm | kG) << 2
	kH = *(*int32)(unsafe.Add(a, uint32(c)+220))
	kI = *(*int32)(unsafe.Add(a, uint32(fn+kH)))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+220))
	*(*int32)(unsafe.Add(a, uint32(kJ+fn))) = fl
	fo = 1
	kK = *(*int32)(unsafe.Add(a, uint32(c)+228))
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = kK + fo
	cA = cz
	cB = fo
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	Fn11315(m, V, A)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	fp = cA
	fq = cB
	goto cD
cE:
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+224))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = e8 + 1
	K = *(*int32)(unsafe.Add(a, uint32(A)+20))
	mM = *(*int64)(unsafe.Add(a, uint32(A)))
	e9 = e8 * 24
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+220))
	ai = e9 + j9
	ka = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ka
	*(*int64)(unsafe.Add(a, uint32(ai))) = mM
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if kb&64 != 0 {
		goto cJ
	}
	kc = *(*int32)(unsafe.Add(a, uint32(c)+212))
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = kc & -17
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if kd&64 == 0 {
		goto cK
	}
cL:
	kf = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if kf == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
		kg = *(*int32)(unsafe.Add(a, uint32(K)+12))
		kh = Fn11775(m, K+16, kg)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(K)+8)) = kh
	}
cJ:
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = K
	fa = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = fa
	ki = *(*int32)(unsafe.Add(a, uint32(c)+216))
	fb = (fa | ki) << 2
	kj = *(*int32)(unsafe.Add(a, uint32(c)+220))
	kk = *(*int32)(unsafe.Add(a, uint32(fb+kj)))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(c)+220))
	*(*int32)(unsafe.Add(a, uint32(kl+fb))) = e9
	km = *(*int32)(unsafe.Add(a, uint32(c)+228))
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = km + 1
	cA = ad
	cB = a2
	goto aa
cK:
	ke = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ke + 1
	goto cL
e:
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	m.T0[eZ].(func(*base.Module, int32))(m, A)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	cA = W
	cB = 0
	goto aa
cF:
	if u == 0 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	fc = *(*int32)(unsafe.Add(a, _consts[7]))
	fd = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if fd == 0 {
		goto cN
	}
	cs = fd
cO:
	ct = *(*int32)(unsafe.Add(a, uint32(fc)+16))
	kp = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	fe = *(*int32)(unsafe.Add(a, uint32(ct+(kp|cs)<<2)))
	if fe == -1 {
		goto cP
	}
	cu = fe + ct
	ff = *(*int32)(unsafe.Add(a, uint32(cu)+20))
	if ff == u {
		cw = cu
		goto ab
	}
	a3 = cu
	a4 = ff
cQ:
	kq = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	if kq != cs {
		goto C
	}
	if a4 == 0 {
		goto C
	}
	fg = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	kr = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if fg != kr {
		goto C
	}
	ks = Fn28009(m, a4+16, u+16, fg)
	a = m.M
	if ks == 0 {
		cw = a3
		goto ab
	}
C:
	fh = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	if fh == -1 {
		goto cR
	}
	cv = fh + ct
	fi = *(*int32)(unsafe.Add(a, uint32(cv)+20))
	if fi != u {
		a3 = cv
		a4 = fi
		goto cQ
	}
	cw = cv
ab:
	cx = cw
ac:
	if cx != 0 {
		goto cS
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if uint32(a5) < 16 {
		goto cT
	}
	if a5 == 16 {
		goto cU
	}
	fj = u + 16
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(fj+a5-15))))
	if kt != 58 {
		goto cV
	}
	a6 = a5 - 1
cW:
	cy = a6 - 1
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(a6+u))))
	if ku == 40 {
		goto cX
	}
	if a6 != 16 {
		a6 = cy
		goto cW
	}
cX:
	if cy == 15 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	kv = *(*int32)(unsafe.Add(a, _consts[7]))
	kw = Fn11258(m, kv, fj, cy-15)
	a = m.M
	if kw != 0 {
		cz = u
		goto Z
	}
	W = u
	goto e
cM:
	W = 0
	goto e
cN:
	kn = Fn11774(m, u)
	a = m.M
	ko = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cs = ko
	goto cO
cP:
	cx = 0
	goto ac
cR:
	cx = 0
	goto ac
cS:
	cz = u
	goto Z
cT:
	W = u
	goto e
cU:
	W = u
	goto e
cV:
	W = u
	goto e
cY:
	W = u
	goto e
cH:
	kC = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = kC + 1
	goto cI
bA:
	fu = *(*int32)(unsafe.Add(a, uint32(c)+220))
	a7 = fu
cZ:
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+8)))
	if kP == 0 {
		goto ad
	}
	fv = *(*int32)(unsafe.Add(a, uint32(a7)))
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(fv)+16)))
	if kQ&2 == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	Fn4285(m, fv)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
ad:
	fw = a7 + 24
	if fw != fu+ft*24 {
		a7 = fw
		goto cZ
	}
	goto bB
bC:
	fz = *(*int32)(unsafe.Add(a, uint32(fx)+16))
	a8 = fz
c0:
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+8)))
	if kS == 0 {
		goto ae
	}
	fA = *(*int32)(unsafe.Add(a, uint32(a8)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+224))
	if fB == 0 {
		goto ae
	}
	fC = *(*int32)(unsafe.Add(a, uint32(fA)+220))
	a9 = fC
c1:
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+8)))
	if kT == 0 {
		goto af
	}
	fD = *(*int32)(unsafe.Add(a, uint32(a9)))
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(fD)+16)))
	if kU&2 == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	Fn4285(m, fD)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
af:
	fE = a9 + 24
	if fE != fC+fB*24 {
		a9 = fE
		goto c1
	}
ae:
	fF = a8 + 24
	if fF != fz+fy*24 {
		a8 = fF
		goto c0
	}
	goto bD
bF:
	k0 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(k0)+16))
	al = cC
c2:
	cE = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if cE == cD {
		goto ag
	}
	fL = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	k1 = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	if fL == k1 {
		goto c3
	}
c4:
	fM = al + 16
	if uint32(fM) < uint32(fJ) {
		al = fM
		goto c2
	}
	goto h
c5:
	k3 = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	*(*int32)(unsafe.Add(a, uint32(al+12))) = k3
	fN = al + 16
	if uint32(fJ) <= uint32(fN) {
		goto h
	}
	fO = fN
	goto bG
ag:
	goto c5
c3:
	k2 = Fn28009(m, cE+16, cD+16, fL)
	a = m.M
	if k2 == 0 {
		goto ag
	}
	goto c4
bH:
	fR = *(*int32)(unsafe.Add(a, uint32(c)+220))
	ba = fR
c6:
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+8)))
	if k4 != 0 {
		goto c7
	}
c8:
	f1 = ba + 24
	if f1 != fR+fQ*24 {
		ba = f1
		goto c6
	}
	goto bI
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	am = *(*int32)(unsafe.Add(a, uint32(ba)))
	fS = *(*int32)(unsafe.Add(a, uint32(am)+64))
	if fS != 0 {
		goto c9
	}
da:
	lb = *(*int32)(unsafe.Add(a, uint32(am)+280))
	if lb == 0 {
		goto ah
	}
	fW = *(*int32)(unsafe.Add(a, uint32(am)+108))
	if fW == 0 {
		goto ah
	}
	lc = *(*int32)(unsafe.Add(a, uint32(am)+104))
	bc = lc
	fX = fW * 24
db:
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(bc+8))))
	if ld == 0 {
		goto i
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(fY)+36))
	if bd == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(bd)))
	if B == 0 {
		cF = bd
		goto ai
	}
	le = int32(*(*uint8)(unsafe.Add(a, uint32(B)+6)))
	if le&16 == 0 {
		cF = bd
		goto ai
	}
	lf = *(*int32)(unsafe.Add(a, uint32(B)+84))
	lg = Fn4237(m, lf)
	a = m.M
	mR = *(*int64)(unsafe.Add(a, uint32(B)+48))
	mS = *(*int64)(unsafe.Add(a, uint32(B)+12))
	lh = *(*int32)(unsafe.Add(a, uint32(B)+76))
	mT = *(*int64)(unsafe.Add(a, uint32(B)+4))
	base.MemoryCopy(m, B, lg, int32(156))
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = mT
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = lh
	*(*int64)(unsafe.Add(a, uint32(B)+12)) = mS
	*(*int64)(unsafe.Add(a, uint32(B)+48)) = mR
	li = *(*int32)(unsafe.Add(a, uint32(fY)+36))
	cF = li
ai:
	C = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	if C == 0 {
		goto i
	}
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(C)+6)))
	if lj&16 == 0 {
		goto i
	}
	lk = *(*int32)(unsafe.Add(a, uint32(C)+84))
	ll = Fn4237(m, lk)
	a = m.M
	mU = *(*int64)(unsafe.Add(a, uint32(C)+48))
	mV = *(*int64)(unsafe.Add(a, uint32(C)+12))
	lm = *(*int32)(unsafe.Add(a, uint32(C)+76))
	mW = *(*int64)(unsafe.Add(a, uint32(C)+4))
	base.MemoryCopy(m, C, ll, int32(156))
	*(*int64)(unsafe.Add(a, uint32(C)+4)) = mW
	*(*int32)(unsafe.Add(a, uint32(C)+76)) = lm
	*(*int64)(unsafe.Add(a, uint32(C)+12)) = mV
	*(*int64)(unsafe.Add(a, uint32(C)+48)) = mU
i:
	fZ = 24
	f0 = fX - fZ
	if f0 != 0 {
		bc = bc + fZ
		fX = f0
		goto db
	}
ah:
	goto c8
c9:
	k5 = *(*int32)(unsafe.Add(a, uint32(am)+60))
	bb = k5
	fT = fS * 24
dc:
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(bb+8))))
	if k6 == 0 {
		goto aj
	}
	F = *(*int32)(unsafe.Add(a, uint32(bb)))
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+6)))
	if k7&16 == 0 {
		goto aj
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(F)+84))
	k9 = Fn4237(m, k8)
	a = m.M
	mO = *(*int64)(unsafe.Add(a, uint32(F)+48))
	mP = *(*int64)(unsafe.Add(a, uint32(F)+12))
	la = *(*int32)(unsafe.Add(a, uint32(F)+76))
	mQ = *(*int64)(unsafe.Add(a, uint32(F)+4))
	base.MemoryCopy(m, F, k9, int32(156))
	*(*int64)(unsafe.Add(a, uint32(F)+4)) = mQ
	*(*int32)(unsafe.Add(a, uint32(F)+76)) = la
	*(*int64)(unsafe.Add(a, uint32(F)+12)) = mP
	*(*int64)(unsafe.Add(a, uint32(F)+48)) = mO
aj:
	fU = 24
	fV = fT - fU
	if fV != 0 {
		bb = bb + fU
		fT = fV
		goto dc
	}
	goto da
bJ:
	f4 = *(*int32)(unsafe.Add(a, uint32(f2)+16))
	be = f4
dd:
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(be)+8)))
	if ln == 0 {
		goto ak
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(be)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+224))
	if f6 == 0 {
		goto ak
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(f5)+220))
	bf = f7
de:
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+8)))
	if lo != 0 {
		goto df
	}
dg:
	gh = bf + 24
	if gh != f7+f6*24 {
		bf = gh
		goto de
	}
ak:
	gi = be + 24
	if gi != f4+f3*24 {
		be = gi
		goto dd
	}
	goto bK
df:
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	an = *(*int32)(unsafe.Add(a, uint32(bf)))
	f8 = *(*int32)(unsafe.Add(a, uint32(an)+64))
	if f8 != 0 {
		goto dh
	}
di:
	lv = *(*int32)(unsafe.Add(a, uint32(an)+280))
	if lv == 0 {
		goto al
	}
	gc = *(*int32)(unsafe.Add(a, uint32(an)+108))
	if gc == 0 {
		goto al
	}
	lw = *(*int32)(unsafe.Add(a, uint32(an)+104))
	bh = lw
	gd = gc * 24
dj:
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(bh+8))))
	if lx == 0 {
		goto j
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(ge)+36))
	if bi == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(bi)))
	if D == 0 {
		cG = bi
		goto am
	}
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(D)+6)))
	if ly&16 == 0 {
		cG = bi
		goto am
	}
	lz = *(*int32)(unsafe.Add(a, uint32(D)+84))
	lA = Fn4237(m, lz)
	a = m.M
	m0 = *(*int64)(unsafe.Add(a, uint32(D)+48))
	m1 = *(*int64)(unsafe.Add(a, uint32(D)+12))
	lB = *(*int32)(unsafe.Add(a, uint32(D)+76))
	m2 = *(*int64)(unsafe.Add(a, uint32(D)+4))
	base.MemoryCopy(m, D, lA, int32(156))
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = m2
	*(*int32)(unsafe.Add(a, uint32(D)+76)) = lB
	*(*int64)(unsafe.Add(a, uint32(D)+12)) = m1
	*(*int64)(unsafe.Add(a, uint32(D)+48)) = m0
	lC = *(*int32)(unsafe.Add(a, uint32(ge)+36))
	cG = lC
am:
	E = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	if E == 0 {
		goto j
	}
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(E)+6)))
	if lD&16 == 0 {
		goto j
	}
	lE = *(*int32)(unsafe.Add(a, uint32(E)+84))
	lF = Fn4237(m, lE)
	a = m.M
	m3 = *(*int64)(unsafe.Add(a, uint32(E)+48))
	m4 = *(*int64)(unsafe.Add(a, uint32(E)+12))
	lG = *(*int32)(unsafe.Add(a, uint32(E)+76))
	m5 = *(*int64)(unsafe.Add(a, uint32(E)+4))
	base.MemoryCopy(m, E, lF, int32(156))
	*(*int64)(unsafe.Add(a, uint32(E)+4)) = m5
	*(*int32)(unsafe.Add(a, uint32(E)+76)) = lG
	*(*int64)(unsafe.Add(a, uint32(E)+12)) = m4
	*(*int64)(unsafe.Add(a, uint32(E)+48)) = m3
j:
	gf = 24
	gg = gd - gf
	if gg != 0 {
		bh = bh + gf
		gd = gg
		goto dj
	}
al:
	goto dg
dh:
	lp = *(*int32)(unsafe.Add(a, uint32(an)+60))
	bg = lp
	f9 = f8 * 24
dk:
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(bg+8))))
	if lq == 0 {
		goto an
	}
	G = *(*int32)(unsafe.Add(a, uint32(bg)))
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(G)+6)))
	if lr&16 == 0 {
		goto an
	}
	ls = *(*int32)(unsafe.Add(a, uint32(G)+84))
	lt = Fn4237(m, ls)
	a = m.M
	mX = *(*int64)(unsafe.Add(a, uint32(G)+48))
	mY = *(*int64)(unsafe.Add(a, uint32(G)+12))
	lu = *(*int32)(unsafe.Add(a, uint32(G)+76))
	mZ = *(*int64)(unsafe.Add(a, uint32(G)+4))
	base.MemoryCopy(m, G, lt, int32(156))
	*(*int64)(unsafe.Add(a, uint32(G)+4)) = mZ
	*(*int32)(unsafe.Add(a, uint32(G)+76)) = lu
	*(*int64)(unsafe.Add(a, uint32(G)+12)) = mY
	*(*int64)(unsafe.Add(a, uint32(G)+48)) = mX
an:
	ga = 24
	gb = f9 - ga
	if gb != 0 {
		bg = bg + ga
		f9 = gb
		goto dk
	}
	goto di
bL:
	gl = *(*int32)(unsafe.Add(a, uint32(gj)+16))
	bj = gl
dl:
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+8)))
	if lI != 0 {
		goto dm
	}
dn:
	gx = bj + 24
	if gx != gl+gk*24 {
		bj = gx
		goto dl
	}
	goto bM
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	ao = *(*int32)(unsafe.Add(a, uint32(bj)))
	lJ = *(*int32)(unsafe.Add(a, _consts[33]))
	lK = *(*int32)(unsafe.Add(a, _consts[34]))
	Fn9420(m, ao, lJ, lK)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	gm = *(*int32)(unsafe.Add(a, uint32(ao)+272))
	if gm == 0 {
		goto k
	}
	gn = *(*int32)(unsafe.Add(a, uint32(ao)+68))
	if gn == 0 {
		goto k
	}
	gp = *(*int32)(unsafe.Add(a, uint32(ao)+280))
	gq = gp + gm<<4
	gr = *(*int32)(unsafe.Add(a, uint32(ao)+72))
	cH = gp
	ap = gr
do:
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+24)))
	if lM == 145 {
		goto dp
	}
	gv = cH
dq:
	gw = ap + 28
	if uint32(gw) < uint32(gr+gn*28) {
		cH = gv
		ap = gw
		goto do
	}
k:
	goto dn
dp:
	lN = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(lN)+16))
	aq = cH
dr:
	cJ = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	if cJ == cI {
		goto ao
	}
	gs = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	lO = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	if gs == lO {
		goto ds
	}
dt:
	gt = aq + 16
	if uint32(gt) < uint32(gq) {
		aq = gt
		goto dr
	}
	goto k
du:
	lQ = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	*(*int32)(unsafe.Add(a, uint32(aq+12))) = lQ
	gu = aq + 16
	if uint32(gq) <= uint32(gu) {
		goto k
	}
	gv = gu
	goto dq
ao:
	goto du
ds:
	lP = Fn28009(m, cJ+16, cI+16, gs)
	a = m.M
	if lP == 0 {
		goto ao
	}
	goto dt
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	goto bO
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	goto bS
bT:
	gD = *(*int32)(unsafe.Add(a, uint32(gB)+16))
	bk = gD
	bl = gz
	gE = gA
dv:
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+8)))
	if ma != 0 {
		goto dw
	}
	cL = bl
	cM = gE
dx:
	gH = bk + 24
	if gH != gD+gC*24 {
		bk = gH
		bl = cL
		gE = cM
		goto dv
	}
	mg = *(*int32)(unsafe.Add(a, uint32(cM)+96))
	gI = mg
	gJ = cL
	goto bU
dw:
	cK = *(*int32)(unsafe.Add(a, uint32(bk)))
	mb = *(*int32)(unsafe.Add(a, uint32(cK)+228))
	if 2 <= uint32(mb) {
		goto dy
	}
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	md = Fn4287(m, cK)
	a = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, _consts[36]))
	mf = *(*int32)(unsafe.Add(a, uint32(gG)+96))
	*(*int32)(unsafe.Add(a, uint32(mf+bl<<2))) = md
	cL = bl + 1
	cM = gG
	goto dx
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	gF = 0
	Fn11346(m, cK+204, 3201, gF, gF)
	a = m.M
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	goto dz
bV:
	bo = 0
	gN = bm
dA:
	bp = bo + gL
	bq = bo + gM
	mh = *(*int32)(unsafe.Add(a, uint32(bq)))
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+8))
	*(*int32)(unsafe.Add(a, uint32(bp))) = mi
	cN = 4
	mj = *(*int32)(unsafe.Add(a, uint32(bq+cN)))
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+8))
	*(*int32)(unsafe.Add(a, uint32(bp+cN))) = mk
	gO = 8
	ml = *(*int32)(unsafe.Add(a, uint32(bq+gO)))
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+8))
	*(*int32)(unsafe.Add(a, uint32(bp+gO))) = mm
	gP = 12
	mn = *(*int32)(unsafe.Add(a, uint32(bq+gP)))
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+8))
	*(*int32)(unsafe.Add(a, uint32(bp+gP))) = mo
	cO = gN + cN
	if bn&2147483644 != cO {
		bo = bo + 16
		gN = cO
		goto dA
	}
	if gK == 0 {
		goto P
	}
	gQ = cO
	goto bW
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = h
	goto bZ
a2:
	gW = int32(m6)
	m.G0 = b
	gX = *(*int32)(unsafe.Add(a, uint32(gW+4)))
	cS = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = b + 12
	gZ = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	if gZ == 0 {
		goto ap
	}
	if gY == 0 {
		goto ap
	}
	mA = *(*int32)(unsafe.Add(a, uint32(cS)))
	if mA == gY {
		goto dB
	}
	cT = 0
dC:
	if cT != 0 {
		goto dD
	}
	Fn12165(m, cS, gX)
	a = m.M
	mJ = m.ExcPending
	if mJ != 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	base.Wasm_trap_unreachable()
	for {
	}
dB:
	cT = gZ
	goto dC
dD:
	mB = *(*int32)(unsafe.Add(a, uint32(b)+476))
	mC = *(*int32)(unsafe.Add(a, uint32(b)+472))
	mD = *(*int32)(unsafe.Add(a, uint32(b)+468))
	mE = *(*int32)(unsafe.Add(a, uint32(b)+464))
	mF = *(*int32)(unsafe.Add(a, uint32(b)+460))
	mG = *(*int32)(unsafe.Add(a, uint32(b)+456))
	mH = *(*int32)(unsafe.Add(a, uint32(b)+452))
	mI = *(*int32)(unsafe.Add(a, uint32(b)+448))
	cX = cT
	by = gX
	l = mI
	bz = mC
	bA = mB
	w = mG
	X = mF
	Y = mE
	bB = mD
	s = mH
	goto as
}
func Fn16974(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, nh, ni, gW, nj, nk, gX, nl, nm, nn, no, gY, np, bl, nq, nr int32
	var ns, gZ, nt, nu, em, g0, g1, nv, nw, nx, en, g2, eo, cq, ny, nz int32
	var nA, ep, g3, nB, nC, nD, g4, g5, nE, g6, ac, bm, nF, nG, nH, eq int32
	var nI, nJ, nK, nL, nM, nN, g7, nO, nP, g8, nQ, g9, er, cr, nR, nS int32
	var nT, es, ha, hb, nU, nV, nW, nX, nY, nZ, n0, n1, n2, hc, n3, n4 int32
	var hd, n5, he, et, cs, n6, n7, n8, eu, hf, hg, n9, oa, ob, hh, ev int32
	var ct, oc, od, oe, ew, hi, of, og, oh, D, oi, hj, E, U, oj, n int32
	var p, hk, ok, hl, ol, hm, hn, ho, hp, om, hq, ex, cu, ey, o, on int32
	var oo, op, hr, oq, hs, or, ht, hu, os, ot, ou, ov, hv, ow, ox, oy int32
	var oz, oA, oB, hw, oC, hx, hy, hz, hA, bI, oD, aV, F, u, hB, hC int32
	var oE, aW, cv, ez, hD, hE, eA, cw, oF, oG, oH, ar, oI, oJ, hF, oK int32
	var oL, oM, oN, oO, hG, oP, oQ, oR, oS, hH, oT, oU, cx, hI, bn, eB int32
	var eC, hJ, oV, oW, oX, eD, oY, hK, hL, oZ, hM, o0, o1, o2, o3, hN int32
	var o4, hO, o5, o6, bJ, bK, o7, o8, o9, pa, cy, pb, pc, pd, hP, pe int32
	var pf, pg, ph, pi, hQ, pj, pk, pl, pm, pn, po, pp, pq, pr, ps, pt int32
	var pu, pv, pw, eE, hR, hS, px, hT, py, hU, hV, ad, as, hW, cz, G int32
	var ae, hX, pz, bL, pA, eF, eG, cA, pB, pC, pD, aX, pE, pF, pG, pH int32
	var hY, pI, pJ, pK, pL, eH, pM, hZ, h0, h1, bM, pN, bN, cB, cC, pO int32
	var h2, h3, h4, pP, h5, h6, pQ, pR, pS, pT, aY, bO, h7, pU, eI, cD int32
	var pV, pW, pX, bP, h8, pY, h9, ia, at, au, aI, V, pZ, bQ, ib, p0 int32
	var W, p1, bR, bo, eJ, p2, cE, p3, p4, p5, cF, ic, id, p6, eK, bS int32
	var eL, cG, p7, p8, p9, aJ, qa, qb, qc, qd, qe, qf, qg, qh, eM, ie int32
	var ig, qi, eN, qj, ih, bp, eO, eP, ii, qk, ql, qm, eQ, qn, ij, qo int32
	var ik, cH, cI, qp, qq, qr, cJ, cK, eR, qs, qt, qu, qv, il, qw, im int32
	var qx, qy, qz, qA, eS, bT, cL, qB, qC, qD, cM, qE, qF, in, qG, qH int32
	var qI, io, qJ, qK, qL, qM, av, qN, qO, ip, qP, iq, ir, is, it, iu int32
	var iv, iw, ix, qQ, b, X, af, ag, ah, ai, aj, e, iy, qR, bq, qS int32
	var iz, qT, qU, cN, cO, ak, eT, cP, qV, qW, qX, al, qY, qZ, q0, iA int32
	var q1, q2, q3, q4, iB, q5, q6, q7, q8, q9, ra, rb, eU, eV, cQ, rc int32
	var rd, re, eW, iC, rf, rg, rh, iD, iE, d, i, eX, cR, bU, eY, ri int32
	var rj, rk, rl, eZ, cS, rm, rn, ro, cT, iF, iG, rp, rq, rr, rs, e0 int32
	var cU, rt, ru, rv, cV, iH, iI, rw, rx, ry, rz, rA, rB, rC, iJ, rD int32
	var rE, rF, rG, iK, rH, rI, rJ, iL, iM, rK, rL, rM, rN, iN, rO, rP int32
	var rQ, iO, rR, iP, iQ, iR, iS, iT, rS, rT, rU, rV, rW, rX, iU, rY int32
	var iV, iW, iX, iY, iZ, rZ, r0, r1, e1, r2, i0, i1, r3, r4, r5, i2 int32
	var i3, r6, r7, i4, i5, i6, i7, r8, e2, i8, r9, sa, sb, sc, sd, se int32
	var i9, ja, sf, sg, sh, jb, cW, si, sj, sk, jc, sl, sm, sn, e3, so int32
	var jd, sp, je, sq, sr, ss, st, su, jf, sv, sw, sx, jg, sy, jh, ji int32
	var sz, sA, sB, sC, jj, sD, sE, sF, sG, sH, sI, sJ, sK, e4, cX, sL int32
	var sM, sN, cY, jk, jl, sO, sP, sQ, jm, jn, sR, sS, sT, sU, jo, jp int32
	var e5, e6, jq, sV, sW, sX, sY, e7, e8, am, cZ, sZ, s0, s1, Y, s2 int32
	var s3, s4, jr, s5, s6, s7, s8, js, s9, ta, tb, tc, td, e9, c0, te int32
	var tf, tg, c1, jt, ju, th, ti, tj, fa, aw, c2, tk, tl, tm, Z, tn int32
	var to, tp, jv, tq, tr, ts, tt, jw, tu, tv, tw, fb, tx, ty, tz, fc int32
	var c3, tA, tB, tC, c4, jx, jy, tD, tE, tF, jz, jA, tG, c5, tH, tI int32
	var w, fd, c6, tJ, tK, tL, ax, jB, tM, tN, fe, jC, jD, tO, tP, tQ int32
	var ff, c7, tR, tS, tT, c8, jE, jF, tU, tV, tW, tX, fg, fh, tY, tZ int32
	var t0, jG, jH, t1, fi, c9, t2, t3, t4, da, jI, jJ, t5, t6, t7, jK int32
	var t8, t9, ua, ub, uc, ud, jL, ue, jM, uf, ug, uh, jN, ui, fj, fk int32
	var db, uj, uk, ul, dc, um, un, uo, jO, up, uq, ur, us, fl, jP, ut int32
	var fm, x, br, bs, fn, aK, dd, uu, uv, uw, aL, jQ, jR, fo, de, aa int32
	var ux, jS, jT, jU, df, uy, jV, jW, jX, jY, uz, jZ, j0, j1, j2, q int32
	var fp, uA, uB, uC, uD, fq, j3, uE, fr, fs, uF, uG, uH, uI, ft, j4 int32
	var uJ, aZ, uK, uL, uM, j5, uN, dg, j6, uO, j7, t, dh, di, uP, fu int32
	var uQ, j8, j9, ka, kb, uR, aM, uS, dj, fv, dk, uT, uU, uV, dl, uW int32
	var uX, kc, dm, uY, uZ, u0, dn, u1, bV, do, u2, u3, u4, bW, u5, kd int32
	var ke, bt, dp, u6, kf, u7, u8, u9, va, kg, kh, vb, vc, dq, ki, vd int32
	var ve, vf, kj, vg, fw, an, kk, fx, kl, aN, fy, fz, bX, dr, vh, vi int32
	var vj, ds, a0, vk, aO, ay, vl, km, kn, ko, fA, fB, kp, vm, fC, kq int32
	var fD, fE, fF, fG, kr, vn, fH, ks, vo, fI, kt, fJ, fK, fL, ku, vp int32
	var vq, kv, kw, kx, ky, kz, vr, kA, bY, vs, fM, vt, vu, vv, vw, fN int32
	var fO, vx, fP, vy, kB, vz, kC, vA, kD, bZ, fQ, dt, vB, vC, vD, du int32
	var kE, vE, kF, kG, kH, vF, kI, ao, vG, kJ, ap, vH, vI, kK, b0, dv int32
	var vJ, vK, vL, dw, vM, kL, vN, kM, vO, vP, vQ, H, b1, kN, kO, vR int32
	var b2, fR, vS, vT, vU, vV, fS, fT, vW, kP, fU, vX, fV, az, dx, vY int32
	var kQ, aq, kR, vZ, fW, fX, kS, kT, bu, kU, b3, kV, kW, v0, kX, kY int32
	var v1, v2, kZ, v3, v4, k0, v5, b4, fY, k1, v6, v7, v8, dy, fZ, f0 int32
	var dz, c, I, z, f1, v9, k2, wa, k3, A, wb, k4, k5, wc, dA, wd int32
	var we, wf, bv, b5, wg, wh, wi, wj, wk, wl, k6, k7, wm, k8, wn, f2 int32
	var f3, wo, wp, dB, dC, f4, wq, wr, dD, dE, f5, ws, k9, a1, a2, aA int32
	var ab, dF, aB, dG, wt, wu, wv, r, la, f6, lb, lc, ld, ww, le, wx int32
	var wy, wz, wA, wB, wC, wD, f7, f8, lf, wE, f9, wF, ga, gb, lg, wG int32
	var lh, wH, li, wI, lj, a3, a4, aP, y, bw, wJ, b6, gc, gd, wK, ge int32
	var gf, dH, wL, lk, ll, wM, wN, lm, ln, wO, dI, dJ, wP, lo, lp, wQ int32
	var wR, lq, lr, wS, ls, wT, lt, lu, wU, lv, wV, aQ, lw, wW, lx, ly int32
	var wX, gg, b7, b8, gh, lz, lA, wY, gi, wZ, gj, w0, gk, lB, lC, lD int32
	var w1, lE, w2, w3, w4, lF, a5, aR, aS, aT, a6, J, w5, b9, gl, gm int32
	var w6, gn, gp, dK, w7, lG, lH, w8, w9, lI, lJ, xa, dL, dM, xb, lK int32
	var lL, xc, xd, lM, lN, xe, lO, xf, lP, lQ, xg, lR, xh, aU, xi, xj int32
	var lS, xk, lT, gq, xl, lU, xm, bx, by, bz, a7, bA, gr, xn, lV, lW int32
	var gs, dN, ca, dO, lX, xo, lY, lZ, xp, l1, xq, xr, gt, dP, l2, l3 int32
	var gu, xs, xt, xu, B, v, gv, gw, xv, l4, xw, aC, xx, l5, l6, xy int32
	var dQ, xz, xA, xB, cb, a8, xC, l7, xD, xE, xF, xG, l8, xH, xI, dR int32
	var xJ, xK, xL, l9, xM, xN, xO, gx, xP, ma, j, k, cc, aD, K, dS int32
	var xQ, xR, xS, C, xT, xU, xV, mb, xW, xX, xY, cd, xZ, mc, dT, ce int32
	var dU, x0, x1, x2, cf, x3, x4, x5, x6, md, x7, me, x8, x9, ya, mf int32
	var yb, yc, yd, ye, yf, mg, bB, dV, yg, yh, yi, a9, yj, gy, yk, gz int32
	var dW, yl, ym, yn, ba, yo, yp, yq, mh, yr, ys, yt, mi, mj, yu, yv int32
	var yw, mk, yx, ml, yy, aE, aF, gA, yz, yA, mm, mn, mo, s, gB, bb int32
	var bc, gC, yB, mp, gD, cg, dX, yC, yD, yE, aG, bC, bd, yF, ch, dY int32
	var mq, yG, mr, yH, ms, mt, yI, yJ, yK, dZ, mu, d0, d1, mv, yL, yM int32
	var yN, ci, d2, mw, yO, mx, yP, my, mz, yQ, yR, yS, d3, mA, yT, d4 int32
	var d5, mB, yU, yV, gE, gF, mC, mD, yW, yX, yY, cj, mE, be, yZ, mF int32
	var bD, d6, y0, y1, y2, aH, bE, d7, bf, y3, ck, d8, mG, y4, mH, y5 int32
	var mI, mJ, y6, y7, y8, d9, mK, ea, eb, mL, y9, za, zb, cl, ec, mM int32
	var zc, mN, zd, mO, mP, ze, zf, zg, ed, mQ, zh, ee, ef, mR, zi, zj int32
	var gG, gH, mS, mT, zk, zl, zm, cm, mU, bg, gI, gJ, gK, mV, mW, mX int32
	var gL, mY, gM, eg, gN, gO, mZ, m0, m1, gP, m2, gQ, m3, m4, zn, m5 int32
	var m6, zo, m7, bF, zp, zq, zr, m8, zs, zt, zu, m9, zv, na, gR, zw int32
	var nb, L, bh, cn, nc, bG, gS, zx, nd, gT, co, gU, eh, zy, zz, zA int32
	var bH, zB, zC, zD, zE, zF, zG, zH, zI, zJ, zK, ne, nf, zL, ng, N int32
	var O, P, Q, zM, zN, R, S, T, bi, ei, ej, zO, zP, zQ, zR, zS int32
	var f, g, h, gV, cp, bj, bk, zT, ek, el, zU int32
	_, _ = pv, zp
	l = 0
	nh = m.G0
	m.G0 = nh - 32
	ni = m.G0
	if ni < l {
		goto b7
	}
	gW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if gW == 0 {
		goto b8
	}
	nm = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if nm != 0 {
		goto b9
	}
	bl = l0 + 84
	nq = Fn16896(m, bl, gW, 1)
	a = m.M
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	if nq == 0 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 1
	ns = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gZ = Fn16901(m, ns)
	a = m.M
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	nu = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	em = *(*int32)(unsafe.Add(a, uint32(nu)+36))
	if em <= 0 {
		goto aQ
	}
	if gZ != 0 {
		goto cb
	}
cc:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = en
	g2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g2 == en {
		goto cd
	}
	g3 = g2
ce:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 66
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = g3
	nB = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	nC = m.T0[nB].(func(*base.Module, int32, int32) int32)(m, 0, l0)
	a = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	if nC == 0 {
		ek = en
		goto O
	}
aQ:
	g4 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if g4 == 0 {
		goto B
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+4))
	if g5 == 0 {
		goto cf
	}
	nE = *(*int32)(unsafe.Add(a, uint32(g5)))
	g6 = nE
cg:
	if g6 <= 0 {
		goto B
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	nF = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	Fn17095(m, nF)
	a = m.M
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bm)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(bm)+12)) = 0
	nH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eq = Fn16975(m, l0, nH, 0)
	a = m.M
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	if eq == 0 {
		goto ch
	}
ci:
	nL = *(*int32)(unsafe.Add(a, uint32(bl)))
	nM = Fn16976(m, nL)
	a = m.M
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	if nM == 0 {
		goto cj
	}
	if 0 < eq {
		goto ck
	}
	if eq < 0 {
		goto cl
	}
	hc = 0
	n3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+20))
	hd = Fn16904(m, hc, ac, hc, n4)
	a = m.M
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	if hd != 0 {
		goto cm
	}
cn:
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = hh
	if ac == hh {
		goto co
	}
	hi = ac
cp:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 65
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = hi
	of = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	og = m.T0[of].(func(*base.Module, int32, int32) int32)(m, 0, l0)
	a = m.M
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	gV = l0
	cp = og
aR:
	if 0 < cp {
		ek = cp
		goto O
	}
	bj = gV
	bk = cp
t:
	zT = *(*int32)(unsafe.Add(a, uint32(bj)+100))
	if zT != 0 {
		ek = bk
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(bj)+100)) = 1
	ek = bk
O:
	el = ek
P:
	zU = m.G0
	m.G0 = zU + 32
	return el
b7:
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	Fn15026(m)
	a = m.M
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	Fn15027(m, 8974116, 353, 9160776)
	a = m.M
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	gX = 0
	Fn15028(m, 11, 105, gX, gX)
	a = m.M
	nl = m.ExcPending
	if nl == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 69
		el = -1
		goto P
	}
a:
	return 0
b9:
	Fn15026(m)
	a = m.M
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	Fn15027(m, 8974116, 363, 9160776)
	a = m.M
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	gY = 0
	Fn15028(m, 11, 786689, gY, gY)
	a = m.M
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 69
	el = -1
	goto P
ca:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 17
	el = -1
	goto P
cb:
	g0 = 5
	if uint32(g0) <= uint32(em) {
		goto cq
	}
	g1 = em
cr:
	nv = *(*int32)(unsafe.Add(a, uint32(g1<<2)+uint32(_consts[43])))
	nw = Fn15653(m, gZ)
	a = m.M
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	if nv <= nw {
		goto aQ
	}
	goto cc
cq:
	g1 = g0
	goto cr
cd:
	eo = *(*int32)(unsafe.Add(a, uint32(bl)))
	cq = 0
	if eo == cq {
		ep = cq
		goto aS
	}
	ny = *(*int32)(unsafe.Add(a, uint32(eo)))
	if ny <= cq {
		ep = cq
		goto aS
	}
	nz = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	nA = *(*int32)(unsafe.Add(a, uint32(nz+0)))
	ep = nA
aS:
	g3 = ep
	goto ce
B:
	D = 0
	oi = m.G0
	hj = 16
	E = oi - hj
	m.G0 = E
	U = 1
	oj = m.G0
	n = oj - hj
	m.G0 = n
	p = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	hk = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if hk == D {
		goto cs
	}
	ok = *(*int32)(unsafe.Add(a, uint32(hk)))
	hl = ok
ct:
	if hl != 1 {
		av = l
		goto h
	}
	ol = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if ol != 1 {
		av = l
		goto h
	}
	hm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	hn = 0
	ho = base.B2i32(hm != hn)
	if p == hn {
		goto Q
	}
	hp = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if hp&3 != 0 {
		goto Q
	}
	if hp&12 == 0 {
		goto Q
	}
	ex = 1
	cu = ho
	ey = 1
aT:
	o = Fn16511(m)
	a = m.M
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	if o != 0 {
		goto cu
	}
cv:
	if o == 0 {
		goto cw
	}
	if p == 0 {
		goto C
	}
	hs = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if hs == 0 {
		goto cx
	}
	or = *(*int32)(unsafe.Add(a, uint32(hs)))
	ht = or
cy:
	if ht <= 0 {
		goto C
	}
	hu = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if hu == 0 {
		goto C
	}
	os = Fn16898(m, o, hu)
	a = m.M
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	if os != 0 {
		goto C
	}
	Fn15026(m)
	a = m.M
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	Fn15027(m, 8974116, 3781, 8676408)
	a = m.M
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	hv = 0
	Fn15028(m, 11, 524299, hv, hv)
	a = m.M
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 17
	iq = l0
	ir = D
	is = U
	it = l
	iu = l
	iv = n
	iw = o
	ix = E
cz:
	Fn16515(m, iw)
	a = m.M
	qQ = m.ExcPending
	if qQ != 0 {
		goto a
	}
	b = iq
	X = -1
	af = ir
	ag = is
	ah = it
	ai = iu
	aj = iv
	e = ix
i:
	m.G0 = aj + 16
	if X <= 0 {
		f = b
		g = X
		h = e
		goto b
	}
	iy = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if iy == 0 {
		goto cA
	}
	qR = *(*int32)(unsafe.Add(a, uint32(iy)))
	bq = qR
cB:
	qS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if qS == 0 {
		goto cC
	}
	cN = 6
	cO = ag
cD:
	ak = b + 96
	if bq <= 0 {
		goto S
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cP = 0
	if eT == cP {
		al = cP
		goto aU
	}
	qV = *(*int32)(unsafe.Add(a, uint32(eT)))
	if qV <= cP {
		al = cP
		goto aU
	}
	qW = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	qX = *(*int32)(unsafe.Add(a, uint32(qW+0)))
	al = qX
aU:
	qY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(qY)+20)))
	if qZ&16 != 0 {
		goto aV
	}
	q0 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+133)))
	if q0&2 == 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 146028888064
	iA = 0
	q1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	q2 = m.T0[q1].(func(*base.Module, int32, int32) int32)(m, iA, b)
	a = m.M
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	if q2 == 0 {
		f = b
		g = iA
		h = e
		goto b
	}
aV:
	if cO == 0 {
		goto aW
	}
	q4 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+133)))
	if q4&4 == 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 171798691840
	iB = 0
	q5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	q6 = m.T0[q5].(func(*base.Module, int32, int32) int32)(m, iB, b)
	a = m.M
	q7 = m.ExcPending
	if q7 != 0 {
		goto a
	}
	if q6 == 0 {
		f = b
		g = iB
		h = e
		goto b
	}
aW:
	q8 = Fn16794(m, al)
	a = m.M
	q9 = m.ExcPending
	if q9 != 0 {
		goto a
	}
	ra = *(*int32)(unsafe.Add(a, uint32(b)+20))
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(ra)+20)))
	if rb&32 == 0 {
		goto aX
	}
	if uint32(q8) < 2 {
		goto aX
	}
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(ak))) = eU
	if al == eU {
		goto cE
	}
	iC = al
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 79
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = iC
	rf = *(*int32)(unsafe.Add(a, uint32(b)+32))
	rg = m.T0[rf].(func(*base.Module, int32, int32) int32)(m, 0, b)
	a = m.M
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	if rg == 0 {
		f = b
		g = eU
		h = e
		goto b
	}
aX:
	iD = 1
	iE = bq - iD
	d = al
	i = 0
	eX = af
	cR = ah
	bU = ai
aY:
	if bq == iD {
		goto l
	}
	eY = Fn16901(m, d)
	a = m.M
	ri = m.ExcPending
	if ri != 0 {
		goto a
	}
	if eY != 0 {
		goto cG
	}
cH:
	*(*int32)(unsafe.Add(a, uint32(ak))) = i
	if d == 0 {
		goto cI
	}
	iF = d
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = iF
	iG = 0
	rp = *(*int32)(unsafe.Add(a, uint32(b)+32))
	rq = m.T0[rp].(func(*base.Module, int32, int32) int32)(m, iG, b)
	a = m.M
	rr = m.ExcPending
	if rr != 0 {
		goto a
	}
	if rq != 0 {
		goto D
	}
	f = b
	g = iG
	h = e
b:
	m.G0 = h + 16
	gV = f
	cp = g
	goto aR
cf:
	g6 = -1
	goto cg
ch:
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+20)))
	if nJ&5 != 0 {
		goto B
	}
	nK = *(*int32)(unsafe.Add(a, uint32(bm)+24))
	if 0 <= nK {
		goto B
	}
	goto ci
cj:
	bj = l0
	bk = -1
	goto t
ck:
	g7 = 0
	nO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+20))
	g8 = Fn16904(m, g7, ac, g7, nP)
	a = m.M
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	if g8 != 0 {
		goto cK
	}
cL:
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+32)))
	if nX&1 != 0 {
		goto aZ
	}
	nY = Fn16977(m, l0)
	a = m.M
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	if nY != 0 {
		goto aZ
	}
	bj = l0
	bk = 0
	goto t
cK:
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = g9
	if ac == g9 {
		goto cM
	}
	ha = ac
cN:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = g8
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ha
	hb = 0
	nU = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	nV = m.T0[nU].(func(*base.Module, int32, int32) int32)(m, hb, l0)
	a = m.M
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	if nV == 0 {
		bj = l0
		bk = hb
		goto t
	}
	goto cL
cM:
	er = *(*int32)(unsafe.Add(a, uint32(bl)))
	cr = 0
	if er == cr {
		es = cr
		goto a0
	}
	nR = *(*int32)(unsafe.Add(a, uint32(er)))
	if nR <= cr {
		es = cr
		goto a0
	}
	nS = *(*int32)(unsafe.Add(a, uint32(er)+4))
	nT = *(*int32)(unsafe.Add(a, uint32(nS+0)))
	es = nT
a0:
	ha = es
	goto cN
aZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	n0 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n1 = m.T0[n0].(func(*base.Module, int32, int32) int32)(m, 1, l0)
	a = m.M
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	gV = l0
	cp = n1
	goto aR
cl:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = 73014444032
	bj = l0
	bk = -1
	goto t
cm:
	he = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = he
	if ac == he {
		goto cO
	}
	hf = ac
cP:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = hd
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = hf
	hg = 0
	n9 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	oa = m.T0[n9].(func(*base.Module, int32, int32) int32)(m, hg, l0)
	a = m.M
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	if oa == 0 {
		bj = l0
		bk = hg
		goto t
	}
	goto cn
cO:
	et = *(*int32)(unsafe.Add(a, uint32(bl)))
	cs = 0
	if et == cs {
		eu = cs
		goto a1
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(et)))
	if n6 <= cs {
		eu = cs
		goto a1
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(et)+4))
	n8 = *(*int32)(unsafe.Add(a, uint32(n7+0)))
	eu = n8
a1:
	hf = eu
	goto cP
co:
	ev = *(*int32)(unsafe.Add(a, uint32(bl)))
	ct = 0
	if ev == ct {
		ew = ct
		goto a2
	}
	oc = *(*int32)(unsafe.Add(a, uint32(ev)))
	if oc <= ct {
		ew = ct
		goto a2
	}
	od = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	oe = *(*int32)(unsafe.Add(a, uint32(od+0)))
	ew = oe
a2:
	hi = ew
	goto cp
h:
	Fn15026(m)
	a = m.M
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	Fn15027(m, 8974116, 4063, 8676408)
	a = m.M
	qO = m.ExcPending
	if qO != 0 {
		goto a
	}
	ip = 0
	Fn15028(m, 11, 786691, ip, ip)
	a = m.M
	qP = m.ExcPending
	if qP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 1
	iq = l0
	ir = D
	is = U
	it = l
	iu = l
	iv = n
	iw = av
	ix = E
	goto cz
cs:
	hl = -1
	goto ct
Q:
	if hm != 0 {
		goto cQ
	}
cR:
	ex = 0
	cu = ho | 2
	ey = 1
	goto aT
cS:
	ex = 0
	cu = 1
	ey = int32(uint32(hq&1048576) >> 20)
	goto aT
cQ:
	om = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	hq = *(*int32)(unsafe.Add(a, uint32(om)+20))
	if hq&32768 == 0 {
		goto cS
	}
	goto cR
cu:
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 10741
	goto cv
cw:
	Fn15026(m)
	a = m.M
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	Fn15027(m, 8974116, 3771, 8676408)
	a = m.M
	op = m.ExcPending
	if op != 0 {
		goto a
	}
	hr = 0
	Fn15028(m, 11, 524303, hr, hr)
	a = m.M
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
	goto R
C:
	ox = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	oy = Fn16898(m, o, ox)
	a = m.M
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	if oy == 0 {
		goto cT
	}
	hx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+32))
	if 1073741824 <= hy {
		goto cU
	}
	hA = hy
cV:
	bI = hA + 1
	if cu == 0 {
		goto cW
	}
	aV = 3
	F = cu
	u = 0
T:
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if hC == hB {
		goto cX
	}
	oE = *(*int32)(unsafe.Add(a, uint32(hC)))
	aW = oE
cY:
	cv = aW - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = cv
	if F&2 == 0 {
		cz = aV
		G = F
		ae = u
		goto a3
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	hD = F & 4
	if hD != 0 {
		goto cZ
	}
	hE = aW
c0:
	eA = hE - 1
	cw = 0
	if ez == cw {
		ar = cw
		goto U
	}
	if eA < 0 {
		ar = cw
		goto U
	}
	oF = *(*int32)(unsafe.Add(a, uint32(ez)))
	if oF <= eA {
		ar = cw
		goto U
	}
	oG = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	oH = *(*int32)(unsafe.Add(a, uint32(oG+eA<<2)))
	ar = oH
U:
	if bI < aW {
		ad = aV
		as = F
		goto V
	}
	oI = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	oJ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	hF = m.T0[oJ].(func(*base.Module, int32, int32, int32) int32)(m, n+12, l0, ar)
	a = m.M
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = oI
	if hF < 0 {
		goto c1
	}
	if hF == 0 {
		ad = aV
		as = F
		goto V
	}
	oL = Fn16901(m, ar)
	a = m.M
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	if oL == 0 {
		goto c2
	}
	oQ = Fn16788(m, ar)
	a = m.M
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	if oQ == 0 {
		goto a4
	}
	oS = *(*int32)(unsafe.Add(a, uint32(ar)+132))
	hH = int32(uint32(oS)>>13) & 1
	if hD != 0 {
		goto c3
	}
	if hH != 0 {
		goto c4
	}
	bJ = F
	bK = aW
E:
	o7 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	o8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o9 = Fn16524(m, o7, o8)
	a = m.M
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if o9 == 0 {
		goto c5
	}
	pf = Fn16901(m, cy)
	a = m.M
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	if pf == 0 {
		goto c6
	}
	pk = Fn16788(m, cy)
	a = m.M
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	if pk == 0 {
		av = o
		goto h
	}
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+133)))
	eE = bK
	hR = bJ
	hS = int32(uint32(pm&32) >> 5)
c7:
	px = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if eE < px {
		av = o
		goto h
	}
	hT = Fn17004(m, l0, eE)
	a = m.M
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	if hT != 3 {
		V = hT
		goto j
	}
	hU = hR & -2
	hV = 3
	if hS == 0 {
		at = hV
		au = hU
		aI = u
		goto m
	}
	ad = hV
	as = hU
V:
	if as&1 != 0 {
		cz = ad
		G = as
		ae = u
		goto a3
	}
	if as&4 != 0 {
		goto c8
	}
	if ey != 0 {
		V = ad
		goto j
	}
	hW = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if hW < 2 {
		V = ad
		goto j
	}
	cz = ad
	G = as | 4
	ae = hW - 1
a3:
	if G&1 == 0 {
		at = cz
		au = G
		aI = ae
		goto m
	}
	hX = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if hX == 0 {
		goto c9
	}
	pz = *(*int32)(unsafe.Add(a, uint32(hX)))
	bL = pz
da:
	pA = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if bL != pA {
		av = o
		goto h
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	eG = bL - 1
	cA = 0
	if eF == cA {
		aX = cA
		goto W
	}
	if eG < 0 {
		aX = cA
		goto W
	}
	pB = *(*int32)(unsafe.Add(a, uint32(eF)))
	if pB <= eG {
		aX = cA
		goto W
	}
	pC = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	pD = *(*int32)(unsafe.Add(a, uint32(pC+eG<<2)))
	aX = pD
W:
	pE = Fn16901(m, aX)
	a = m.M
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	if pE == 0 {
		goto db
	}
	pJ = Fn16788(m, aX)
	a = m.M
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
	if pJ == 0 {
		goto a5
	}
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+133)))
	if pL&32 != 0 {
		goto X
	}
	if bI < bL {
		goto X
	}
dc:
	eH = Fn16981(m, l0, 1, o, aX)
	a = m.M
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = eH
	if eH != 0 {
		goto dd
	}
X:
	hZ = G & -2
	if ex != 0 {
		goto de
	}
	h0 = hZ | 2
df:
	at = cz
	au = h0
	aI = ae
m:
	if au != 0 {
		aV = at
		F = au
		u = aI
		goto T
	}
	V = at
j:
	Fn16515(m, o)
	a = m.M
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
	if V < 0 {
		b = l0
		X = V
		af = D
		ag = U
		ah = l
		ai = l
		aj = n
		e = E
		goto i
	}
	bQ = V
dg:
	ib = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if ib == 0 {
		goto dh
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(ib)))
	W = p0
di:
	if bI < W {
		cJ = bQ
		goto a6
	}
	if p == 0 {
		cI = bQ
		goto a7
	}
	if bQ != 3 {
		cI = bQ
		goto a7
	}
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+20)))
	if p1&4 == 0 {
		goto dj
	}
	bR = 0
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	p2 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cE = p2 - 1
	if eJ == bR {
		cF = bR
		goto Y
	}
	if cE < 0 {
		cF = bR
		goto Y
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if p3 <= cE {
		cF = bR
		goto Y
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	p5 = *(*int32)(unsafe.Add(a, uint32(p4+cE<<2)))
	cF = p5
Y:
	ic = 3
	id = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if id == 0 {
		goto dk
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(id)))
	eK = p6
dl:
	if eK <= 0 {
		cH = ic
		goto Z
	}
	bS = bR
dm:
	eL = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	cG = 0
	if eL == cG {
		aJ = cG
		goto aa
	}
	if bS < 0 {
		aJ = cG
		goto aa
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(eL)))
	if p7 <= bS {
		aJ = cG
		goto aa
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	p9 = *(*int32)(unsafe.Add(a, uint32(p8+bS<<2)))
	aJ = p9
aa:
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if qa != 2 {
		goto F
	}
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+1)))
	if qb != 1 {
		goto F
	}
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+2)))
	if qc != 0 {
		goto F
	}
	qd = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	qe = Fn17025(m, cF, qd)
	a = m.M
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
	if qe <= 0 {
		goto F
	}
	qg = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	Fn17095(m, qg)
	a = m.M
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
	eM = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = eM
	ie = 0
	*(*int32)(unsafe.Add(a, uint32(bo)+16)) = ie
	*(*int32)(unsafe.Add(a, uint32(bo)+24)) = cE
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = aJ
	ig = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if ig == ie {
		goto dn
	}
	qi = *(*int32)(unsafe.Add(a, uint32(ig)))
	eN = qi
do:
	qj = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if eN <= qj {
		cH = eM
		goto Z
	}
	ih = eN
dp:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	eO = 0
	if bp == eO {
		eQ = eO
		goto a8
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bp)))
	if eP == 0 {
		eQ = eO
		goto a8
	}
	ii = eP - 1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ii
	qk = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = base.B2i32(qk != 0) | base.B2i32(eP < 3)
	ql = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	qm = *(*int32)(unsafe.Add(a, uint32(ql+ii<<2)))
	eQ = qm
a8:
	Fn17095(m, eQ)
	a = m.M
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	ij = ih - 1
	qo = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if qo < ij {
		ih = ij
		goto dp
	}
	cH = eM
Z:
	cI = cH
a7:
	if cI != 3 {
		cJ = cI
		goto a6
	}
dj:
	qp = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if W != qp {
		goto dq
	}
	qq = Fn17004(m, l0, W)
	a = m.M
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	cJ = qq
a6:
	switch cJ - 1 {
	case 0:
		b = l0
		X = cJ
		af = D
		ag = U
		ah = l
		ai = l
		aj = n
		e = E
		goto i
	case 1:
		goto dr
	default:
	}
dq:
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(cK) <= 14 {
		goto ds
	}
dt:
	qs = Fn16984(m, l0, W-1, cK)
	a = m.M
	qt = m.ExcPending
	if qt != 0 {
		goto a
	}
	b = l0
	X = qs
	af = D
	ag = U
	ah = l
	ai = l
	aj = n
	e = E
	goto i
cx:
	ht = -1
	goto cy
cT:
	Fn15026(m)
	a = m.M
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
	Fn15027(m, 8974116, 3791, 8676408)
	a = m.M
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	hw = 0
	Fn15028(m, 11, 524299, hw, hw)
	a = m.M
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	goto R
cU:
	hz = 1073741823
	*(*int32)(unsafe.Add(a, uint32(hx)+32)) = hz
	hA = hz
	goto cV
a4:
	qL = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn17095(m, qL)
	a = m.M
	qM = m.ExcPending
	if qM != 0 {
		goto a
	}
	av = o
	goto h
cW:
	Fn16515(m, o)
	a = m.M
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	bQ = 3
	goto dg
cX:
	aW = -1
	goto cY
cZ:
	hE = u
	goto c0
c1:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 70
	V = -1
	goto j
c2:
	Fn15026(m)
	a = m.M
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	Fn15027(m, 8974116, 107, 8922841)
	a = m.M
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	hG = 0
	Fn15028(m, 11, 108, hG, hG)
	a = m.M
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
	goto a4
c4:
	pn = *(*int32)(unsafe.Add(a, uint32(n)+12))
	po = Fn16895(m, ar, pn)
	a = m.M
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	if po != 0 {
		goto du
	}
	Fn17095(m, ar)
	a = m.M
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = cv
	pt = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	pu = *(*int32)(unsafe.Add(a, uint32(n)+12))
	pv = Fn16530(m, pt, cv, pu)
	a = m.M
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	eE = cv
	hR = F
	hS = 1
	goto c7
c3:
	if u <= 0 {
		goto a9
	}
	if aW <= u {
		goto a9
	}
	if hH == 0 {
		goto dv
	}
a9:
	oT = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn17095(m, oT)
	a = m.M
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	av = o
	goto h
dv:
	cx = F & -5
	hI = aW
dw:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	eB = 0
	if bn == eB {
		eD = eB
		goto ba
	}
	eC = *(*int32)(unsafe.Add(a, uint32(bn)))
	if eC == 0 {
		eD = eB
		goto ba
	}
	hJ = eC - 1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hJ
	oV = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = base.B2i32(oV != 0) | base.B2i32(eC < 3)
	oW = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	oX = *(*int32)(unsafe.Add(a, uint32(oW+hJ<<2)))
	eD = oX
ba:
	Fn17095(m, eD)
	a = m.M
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	hK = hI - 1
	if uint32(u) < uint32(hK) {
		hI = hK
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = u
	if p == 0 {
		bJ = cx
		bK = u
		goto E
	}
	hL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if hL == 0 {
		goto dx
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(hL)))
	hM = oZ
dy:
	if hM <= 0 {
		goto bb
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	o1 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if o0 < o1 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = -1
	o2 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	Fn17095(m, o2)
	a = m.M
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 0
bb:
	hN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if hN == 0 {
		goto dz
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(hN)))
	hO = o4
dA:
	if hO <= 0 {
		bJ = cx
		bK = u
		goto E
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(p)+28))
	o6 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if o5 < o6 {
		bJ = cx
		bK = u
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = -1
	bJ = cx
	bK = u
	goto E
dx:
	hM = -1
	goto dy
dz:
	hO = -1
	goto dA
c5:
	Fn17095(m, cy)
	a = m.M
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
	Fn15027(m, 8974116, 3903, 8676408)
	a = m.M
	pd = m.ExcPending
	if pd != 0 {
		goto a
	}
	hP = 0
	Fn15028(m, 11, 524303, hP, hP)
	a = m.M
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	goto R
c6:
	Fn15026(m)
	a = m.M
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	Fn15027(m, 8974116, 107, 8922841)
	a = m.M
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
	hQ = 0
	Fn15028(m, 11, 108, hQ, hQ)
	a = m.M
	pj = m.ExcPending
	if pj != 0 {
		goto a
	}
	av = o
	goto h
du:
	pq = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn17095(m, pq)
	a = m.M
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
	ad = aV
	as = F
	goto V
c8:
	if u <= 1 {
		V = ad
		goto j
	}
	if as != 0 {
		aV = ad
		F = as
		u = u - 1
		goto T
	}
	V = ad
	goto j
c9:
	bL = -1
	goto da
dd:
	h1 = 0
	if o == h1 {
		goto ab
	}
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	if bM <= 0 {
		goto ab
	}
	pN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bN = pN
	cB = bM<<2 - 4
	cC = h1
dB:
	pO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if eH == pO {
		goto dC
	}
	h5 = 4
	h6 = cC + 1
	if bM != h6 {
		bN = bN + h5
		cB = cB - h5
		cC = h6
		goto dB
	}
ab:
	pQ = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	pR = *(*int32)(unsafe.Add(a, uint32(n)+12))
	pS = Fn16897(m, pQ, pR, 1)
	a = m.M
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
	if pS == 0 {
		av = o
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = aY + 1
	bO = 3
	h7 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if h7 == 0 {
		at = bO
		au = G
		aI = ae
		goto m
	}
	if aY == 0 {
		at = bO
		au = G
		aI = ae
		goto m
	}
	pU = *(*int32)(unsafe.Add(a, uint32(h7)+20))
	if pU&5 == 0 {
		at = bO
		au = G
		aI = ae
		goto m
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cD = 0
	if eI == cD {
		bP = cD
		goto ac
	}
	if aY < 0 {
		bP = cD
		goto ac
	}
	pV = *(*int32)(unsafe.Add(a, uint32(eI)))
	if pV <= aY {
		bP = cD
		goto ac
	}
	pW = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	pX = *(*int32)(unsafe.Add(a, uint32(pW+aY<<2)))
	bP = pX
ac:
	if bP == 0 {
		at = bO
		au = G
		aI = ae
		goto m
	}
	h8 = Fn16975(m, l0, bP, aY)
	a = m.M
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	if h8 < 0 {
		goto dD
	}
	if h8 == 0 {
		at = bO
		au = G
		aI = ae
		goto m
	}
	ia = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = aY - ia
	V = ia
	goto j
a5:
	if bI < bL {
		goto X
	}
	goto dc
db:
	Fn15026(m)
	a = m.M
	pG = m.ExcPending
	if pG != 0 {
		goto a
	}
	Fn15027(m, 8974116, 107, 8922841)
	a = m.M
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
	hY = 0
	Fn15028(m, 11, 108, hY, hY)
	a = m.M
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	goto a5
de:
	h0 = hZ
	goto df
dC:
	if cC != bM-1 {
		goto dE
	}
	h3 = bM
	h4 = cC
dF:
	*(*int32)(unsafe.Add(a, uint32(o))) = h4
	pP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = base.B2i32(pP != 0) | base.B2i32(h3 < 3)
	goto ab
dE:
	if cB != 0 {
		goto dG
	}
dH:
	h2 = *(*int32)(unsafe.Add(a, uint32(o)))
	h3 = h2
	h4 = h2 - 1
	goto dF
dG:
	base.MemoryCopy(m, bN, bN+4, cB)
	goto dH
dD:
	h9 = -1
	if G != 0 {
		aV = h9
		F = G
		u = ae
		goto T
	}
	V = h9
	goto j
dh:
	W = -1
	goto di
dk:
	eK = -1
	goto dl
dI:
	cH = ic
	goto Z
F:
	ik = bS + 1
	if eK != ik {
		bS = ik
		goto dm
	}
	goto dI
dn:
	eN = -1
	goto do
dr:
	b = l0
	X = 0
	af = D
	ag = U
	ah = l
	ai = l
	aj = n
	e = E
	goto i
dJ:
	if bI < W {
		goto dK
	}
dL:
	if p == 0 {
		goto ad
	}
	il = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if il == 0 {
		goto dM
	}
	qw = *(*int32)(unsafe.Add(a, uint32(il)))
	im = qw
dN:
	if im <= 0 {
		goto ad
	}
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(p)+20)))
	if qx&3 != 0 {
		goto dO
	}
dP:
	qz = Fn16984(m, l0, W-1, 65)
	a = m.M
	qA = m.ExcPending
	if qA != 0 {
		goto a
	}
	if qz == 0 {
		b = l0
		X = eR
		af = D
		ag = U
		ah = l
		ai = l
		aj = n
		e = E
		goto i
	}
ad:
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bT = W - 1
	cL = 0
	if eS == cL {
		cM = cL
		goto ae
	}
	if bT < 0 {
		cM = cL
		goto ae
	}
	qB = *(*int32)(unsafe.Add(a, uint32(eS)))
	if qB <= bT {
		cM = cL
		goto ae
	}
	qC = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	qD = *(*int32)(unsafe.Add(a, uint32(qC+bT<<2)))
	cM = qD
ae:
	qE = Fn16972(m, cM)
	a = m.M
	qF = m.ExcPending
	if qF != 0 {
		goto a
	}
	if 0 < qE {
		goto dQ
	}
	qI = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if qI < W {
		goto dR
	}
	io = 20
dS:
	qJ = Fn16984(m, l0, bT, io)
	a = m.M
	qK = m.ExcPending
	if qK != 0 {
		goto a
	}
	b = l0
	X = qJ
	af = D
	ag = U
	ah = l
	ai = l
	aj = n
	e = E
	goto i
ds:
	eR = 0
	if int32(1)<<(uint(cK)%32)&26112 != 0 {
		b = l0
		X = eR
		af = D
		ag = U
		ah = l
		ai = l
		aj = n
		e = E
		goto i
	}
	if cK == 0 {
		goto dJ
	}
	goto dt
dK:
	qu = Fn16984(m, l0, W-1, 22)
	a = m.M
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	if qu == 0 {
		b = l0
		X = eR
		af = D
		ag = U
		ah = l
		ai = l
		aj = n
		e = E
		goto i
	}
	goto dL
dM:
	im = -1
	goto dN
dO:
	qy = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if qy < 0 {
		goto ad
	}
	goto dP
dQ:
	if W == 1 {
		goto dT
	}
	in = 19
dU:
	qG = Fn16984(m, l0, bT, in)
	a = m.M
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	b = l0
	X = qG
	af = D
	ag = U
	ah = l
	ai = l
	aj = n
	e = E
	goto i
dT:
	in = 18
	goto dU
dR:
	io = 2
	goto dS
cA:
	bq = -1
	goto cB
cC:
	iz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(iz)+20)))
	qU = *(*int32)(unsafe.Add(a, uint32(iz)+24))
	cN = qU
	cO = base.B2i32(qT&64 == 0)
	goto cD
S:
	jA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if jA == 0 {
		goto dV
	}
	tG = *(*int32)(unsafe.Add(a, uint32(jA)))
	c5 = tG
dW:
	tH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	tI = *(*int32)(unsafe.Add(a, uint32(tH)+36))
	if tI <= 0 {
		goto bc
	}
	if c5 <= 0 {
		goto bc
	}
	w = 0
dX:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c6 = 0
	if fd == c6 {
		ax = c6
		goto af
	}
	if w < 0 {
		ax = c6
		goto af
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(fd)))
	if tJ <= w {
		ax = c6
		goto af
	}
	tK = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	tL = *(*int32)(unsafe.Add(a, uint32(tK+w<<2)))
	ax = tL
af:
	if w == 0 {
		goto ag
	}
	jB = Fn16901(m, ax)
	a = m.M
	tM = m.ExcPending
	if tM != 0 {
		goto a
	}
	tN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fe = *(*int32)(unsafe.Add(a, uint32(tN)+36))
	if fe <= 0 {
		goto ag
	}
	if jB != 0 {
		goto dY
	}
dZ:
	*(*int32)(unsafe.Add(a, uint32(ak))) = w
	if ax == 0 {
		goto d0
	}
	jE = ax
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 67
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jE
	jF = 0
	tU = *(*int32)(unsafe.Add(a, uint32(b)+32))
	tV = m.T0[tU].(func(*base.Module, int32, int32) int32)(m, jF, b)
	a = m.M
	tW = m.ExcPending
	if tW != 0 {
		goto a
	}
	if tV == 0 {
		f = b
		g = jF
		h = e
		goto b
	}
ag:
	if c5-1 <= w {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = -1
	tX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fg = *(*int32)(unsafe.Add(a, uint32(tX)+36))
	if fg <= 0 {
		goto ah
	}
	fh = 0
	tY = Fn16946(m, ax, fh, fh, e+12, fh)
	a = m.M
	tZ = m.ExcPending
	if tZ != 0 {
		goto a
	}
	if tY != 0 {
		goto d2
	}
d3:
	*(*int32)(unsafe.Add(a, uint32(ak))) = w
	if ax == 0 {
		goto d4
	}
	jI = ax
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 68
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jI
	jJ = 0
	t5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	t6 = m.T0[t5].(func(*base.Module, int32, int32) int32)(m, jJ, b)
	a = m.M
	t7 = m.ExcPending
	if t7 != 0 {
		goto a
	}
	if t6 == 0 {
		f = b
		g = jJ
		h = e
		goto b
	}
ah:
	jK = w + 1
	if c5 != jK {
		w = jK
		goto dX
	}
bc:
	t8 = Fn16977(m, b)
	a = m.M
	t9 = m.ExcPending
	if t9 != 0 {
		goto a
	}
	if t8 == 0 {
		goto d6
	}
	ua = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ub = Fn16976(m, ua)
	a = m.M
	uc = m.ExcPending
	if uc != 0 {
		goto a
	}
	if ub == 0 {
		goto d7
	}
	ud = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jL = m.T0[ud].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	ue = m.ExcPending
	if ue != 0 {
		goto a
	}
	if jL <= 0 {
		f = b
		g = jL
		h = e
		goto b
	}
	jM = 0
	uf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ug = *(*int32)(unsafe.Add(a, uint32(b)+20))
	uh = *(*int32)(unsafe.Add(a, uint32(ug)+20))
	jN = Fn16904(m, ak, jM, uf, uh)
	a = m.M
	ui = m.ExcPending
	if ui != 0 {
		goto a
	}
	if jN != 0 {
		goto d8
	}
d9:
	jO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if jO != 0 {
		goto ea
	}
	ur = Fn17000(m, b)
	a = m.M
	us = m.ExcPending
	if us != 0 {
		goto a
	}
	fl = ur
eb:
	if fl <= 0 {
		f = b
		g = fl
		h = e
		goto b
	}
	jP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if jP == 0 {
		goto ec
	}
	ut = *(*int32)(unsafe.Add(a, uint32(jP)))
	fm = ut
ed:
	if 0 < fm {
		goto ee
	}
	c = b
	I = e
ef:
	z = 0
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if f1 == z {
		goto bd
	}
	if f1 == 0 {
		goto eg
	}
	v9 = *(*int32)(unsafe.Add(a, uint32(f1)))
	k2 = v9
eh:
	if k2 == 0 {
		goto bd
	}
	wa = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if wa != 0 {
		goto ei
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 1
	gv = 0
ej:
	if gv <= 0 {
		f = c
		g = gv
		h = I
		goto b
	}
	gw = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if gw == 0 {
		goto be
	}
	if gw == 0 {
		goto ek
	}
	xv = *(*int32)(unsafe.Add(a, uint32(gw)))
	l4 = xv
el:
	if l4 == 0 {
		goto be
	}
	xw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if xw != 0 {
		goto em
	}
be:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 1
	bi = c
	ei = I
	ej = 0
en:
	if ej <= 0 {
		f = bi
		g = ej
		h = ei
		goto b
	}
	zO = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	zP = int32(*(*uint8)(unsafe.Add(a, uint32(zO)+20)))
	if zP&128 == 0 {
		f = bi
		g = ej
		h = ei
		goto b
	}
	zQ = *(*int32)(unsafe.Add(a, uint32(bi)+60))
	zR = m.T0[zQ].(func(*base.Module, int32) int32)(m, bi)
	a = m.M
	zS = m.ExcPending
	if zS != 0 {
		goto a
	}
	f = bi
	g = zR
	h = ei
	goto b
cE:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cQ = 0
	if eV == cQ {
		eW = cQ
		goto bf
	}
	rc = *(*int32)(unsafe.Add(a, uint32(eV)))
	if rc <= cQ {
		eW = cQ
		goto bf
	}
	rd = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	re = *(*int32)(unsafe.Add(a, uint32(rd+0)))
	eW = re
bf:
	iC = eW
	goto cF
l:
	if cN <= 0 {
		goto G
	}
	sC = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i < sC {
		goto bg
	}
	jj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	sD = *(*int32)(unsafe.Add(a, uint32(jj)+24))
	if cN != sD {
		goto bg
	}
	sE = *(*int32)(unsafe.Add(a, uint32(jj)+28))
	sF = Fn16953(m, d, sE, 4)
	a = m.M
	sG = m.ExcPending
	if sG != 0 {
		goto a
	}
	switch sF - 1 {
	case 0:
		goto G
	case 1:
		goto bh
	default:
	}
bg:
	sH = Fn16787(m, d, cN, eX)
	a = m.M
	sI = m.ExcPending
	if sI != 0 {
		goto a
	}
	switch sH {
	case 0:
		goto bh
	case 1:
		goto G
	default:
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(sJ)+20)))
	if sK&32 == 0 {
		goto G
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(ak))) = i
	if d == 0 {
		goto eo
	}
	jk = d
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 26
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jk
	jl = 0
	sO = *(*int32)(unsafe.Add(a, uint32(b)+32))
	sP = m.T0[sO].(func(*base.Module, int32, int32) int32)(m, jl, b)
	a = m.M
	sQ = m.ExcPending
	if sQ != 0 {
		goto a
	}
	if sP == 0 {
		f = b
		g = jl
		h = e
		goto b
	}
G:
	if 2 <= uint32(i) {
		goto eq
	}
	if i != 0 {
		goto H
	}
	sU = *(*int32)(unsafe.Add(a, uint32(d)+132))
	jp = sU
	e5 = bU
er:
	if jp&1024 != 0 {
		goto es
	}
	if i == iE {
		goto S
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aw = i + 1
	c2 = 0
	if fa == c2 {
		Z = c2
		goto ai
	}
	if aw < 0 {
		Z = c2
		goto ai
	}
	tk = *(*int32)(unsafe.Add(a, uint32(fa)))
	if tk <= aw {
		Z = c2
		goto ai
	}
	tl = *(*int32)(unsafe.Add(a, uint32(fa)+4))
	tm = *(*int32)(unsafe.Add(a, uint32(tl+aw<<2)))
	Z = tm
ai:
	tn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	to = int32(*(*uint8)(unsafe.Add(a, uint32(tn)+20)))
	if to&16 != 0 {
		goto bi
	}
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+133)))
	if tp&2 == 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 34
	jv = 0
	tq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	tr = m.T0[tq].(func(*base.Module, int32, int32) int32)(m, jv, b)
	a = m.M
	ts = m.ExcPending
	if ts != 0 {
		goto a
	}
	if tr == 0 {
		f = b
		g = jv
		h = e
		goto b
	}
bi:
	if cO == 0 {
		goto bj
	}
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+133)))
	if tt&4 == 0 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 40
	jw = 0
	tu = *(*int32)(unsafe.Add(a, uint32(b)+32))
	tv = m.T0[tu].(func(*base.Module, int32, int32) int32)(m, jw, b)
	a = m.M
	tw = m.ExcPending
	if tw != 0 {
		goto a
	}
	if tv == 0 {
		f = b
		g = jw
		h = e
		goto b
	}
bj:
	fb = Fn16794(m, Z)
	a = m.M
	tx = m.ExcPending
	if tx != 0 {
		goto a
	}
	if fb == 0 {
		goto bk
	}
	if bq <= i+2 {
		goto et
	}
	if fb == 1 {
		goto aj
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(ak))) = aw
	if Z == 0 {
		goto eu
	}
	jx = Z
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 79
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jx
	jy = 0
	tD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	tE = m.T0[tD].(func(*base.Module, int32, int32) int32)(m, jy, b)
	a = m.M
	tF = m.ExcPending
	if tF != 0 {
		goto a
	}
	if tE == 0 {
		f = b
		g = jy
		h = e
		goto b
	}
aj:
	jz = 1
	d = Z
	i = i + jz
	eX = jz
	bU = e5
	goto aY
D:
	rz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(rz)+20)))
	if rA&32 == 0 {
		goto l
	}
	rB = *(*int32)(unsafe.Add(a, uint32(d)+124))
	if rB == -1 {
		goto bl
	}
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+132)))
	if rC&16 == 0 {
		goto ew
	}
ex:
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+136)))
	if rG&4 != 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 81
	iK = 0
	rH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	rI = m.T0[rH].(func(*base.Module, int32, int32) int32)(m, iK, b)
	a = m.M
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	if rI == 0 {
		f = b
		g = iK
		h = e
		goto b
	}
bl:
	iL = *(*int32)(unsafe.Add(a, uint32(d)+132))
	if iL&16 != 0 {
		goto ey
	}
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+136)))
	if rN&4 == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 82
	iN = 0
	rO = *(*int32)(unsafe.Add(a, uint32(b)+32))
	rP = m.T0[rO].(func(*base.Module, int32, int32) int32)(m, iN, b)
	a = m.M
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
	if rP == 0 {
		f = b
		g = iN
		h = e
		goto b
	}
ak:
	iO = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if iO == 0 {
		goto ez
	}
	rR = *(*int32)(unsafe.Add(a, uint32(iO)))
	iP = Fn16528(m, rR)
	a = m.M
	iQ = 0
	if iQ < iP {
		goto eA
	}
	iR = iQ
eB:
	iS = iR
eC:
	if iS == 0 {
		goto eD
	}
eE:
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+132)))
	if rV&16 != 0 {
		goto bm
	}
	rW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+136)))
	if rW&2 != 0 {
		goto bm
	}
	rX = *(*int32)(unsafe.Add(a, uint32(d)+164))
	if rX != 0 {
		goto bn
	}
bm:
	iU = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if iU == 0 {
		goto eF
	}
	rY = *(*int32)(unsafe.Add(a, uint32(iU)))
	iV = Fn16528(m, rY)
	a = m.M
	iW = 0
	if iW < iV {
		goto eG
	}
	iX = iW
eH:
	iY = iX
eI:
	if iY != 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 84
	iZ = 0
	rZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	r0 = m.T0[rZ].(func(*base.Module, int32, int32) int32)(m, iZ, b)
	a = m.M
	r1 = m.ExcPending
	if r1 != 0 {
		goto a
	}
	if r0 == 0 {
		f = b
		g = iZ
		h = e
		goto b
	}
bn:
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+164))
	if e1 == 0 {
		goto bo
	}
	if e1 == 0 {
		goto eJ
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	i0 = r2
eK:
	if 0 < i0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 87
	i1 = 0
	r3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	r4 = m.T0[r3].(func(*base.Module, int32, int32) int32)(m, i1, b)
	a = m.M
	r5 = m.ExcPending
	if r5 != 0 {
		goto a
	}
	if r4 == 0 {
		f = b
		g = i1
		h = e
		goto b
	}
bo:
	i2 = d + 72
	i3 = d + 20
	r6 = *(*int32)(unsafe.Add(a, uint32(i2)))
	r7 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i4 = Fn16152(m, r6, r7)
	a = m.M
	if i4 != 0 {
		e2 = i4
		goto bp
	}
	i5 = 0
	i6 = *(*int32)(unsafe.Add(a, uint32(i2)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(i3)+4))
	if i6|i7 == i5 {
		e2 = i5
		goto bp
	}
	r8 = Fn14137(m, i6, i7)
	a = m.M
	e2 = r8
bp:
	if e2 != 0 {
		goto eL
	}
eM:
	sc = Fn16944(m, d)
	a = m.M
	sd = m.ExcPending
	if sd != 0 {
		goto a
	}
	if 2 <= sc {
		goto eN
	}
	jg = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if jg == 0 {
		goto eO
	}
	sy = *(*int32)(unsafe.Add(a, uint32(jg)))
	jh = sy
eP:
	if jh <= 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 93
	ji = 0
	sz = *(*int32)(unsafe.Add(a, uint32(b)+32))
	sA = m.T0[sz].(func(*base.Module, int32, int32) int32)(m, ji, b)
	a = m.M
	sB = m.ExcPending
	if sB != 0 {
		goto a
	}
	if sA == 0 {
		f = b
		g = ji
		h = e
		goto b
	}
	goto l
eQ:
	rs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if rs == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = i
	if d == 0 {
		goto eR
	}
	iH = d
eS:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 94
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = iH
	iI = 0
	rw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	rx = m.T0[rw].(func(*base.Module, int32, int32) int32)(m, iI, b)
	a = m.M
	ry = m.ExcPending
	if ry != 0 {
		goto a
	}
	if rx == 0 {
		f = b
		g = iI
		h = e
		goto b
	}
	goto D
cG:
	rj = *(*int32)(unsafe.Add(a, uint32(eY)))
	if rj != 408 {
		goto D
	}
	rk = Fn15692(m, eY, 8476381, e+8)
	a = m.M
	rl = m.ExcPending
	if rl != 0 {
		goto a
	}
	if rk == 1 {
		goto eQ
	}
	goto cH
cI:
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cS = 0
	if eZ == cS {
		cT = cS
		goto al
	}
	if i < 0 {
		cT = cS
		goto al
	}
	rm = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if rm <= i {
		cT = cS
		goto al
	}
	rn = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	ro = *(*int32)(unsafe.Add(a, uint32(rn+i<<2)))
	cT = ro
al:
	iF = cT
	goto cJ
eR:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cU = 0
	if e0 == cU {
		cV = cU
		goto am
	}
	if i < 0 {
		cV = cU
		goto am
	}
	rt = *(*int32)(unsafe.Add(a, uint32(e0)))
	if rt <= i {
		cV = cU
		goto am
	}
	ru = *(*int32)(unsafe.Add(a, uint32(e0)+4))
	rv = *(*int32)(unsafe.Add(a, uint32(ru+i<<2)))
	cV = rv
am:
	iH = cV
	goto eS
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 80
	iJ = 0
	rD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	rE = m.T0[rD].(func(*base.Module, int32, int32) int32)(m, iJ, b)
	a = m.M
	rF = m.ExcPending
	if rF != 0 {
		goto a
	}
	if rE == 0 {
		f = b
		g = iJ
		h = e
		goto b
	}
	goto ex
ey:
	if iL&2 != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 92
	iM = 0
	rK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	rL = m.T0[rK].(func(*base.Module, int32, int32) int32)(m, iM, b)
	a = m.M
	rM = m.ExcPending
	if rM != 0 {
		goto a
	}
	if rL != 0 {
		goto ak
	}
	f = b
	g = iM
	h = e
	goto b
ez:
	iS = 0
	goto eC
eA:
	iR = iP
	goto eB
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 83
	iT = 0
	rS = *(*int32)(unsafe.Add(a, uint32(b)+32))
	rT = m.T0[rS].(func(*base.Module, int32, int32) int32)(m, iT, b)
	a = m.M
	rU = m.ExcPending
	if rU != 0 {
		goto a
	}
	if rT == 0 {
		f = b
		g = iT
		h = e
		goto b
	}
	goto eE
eF:
	iY = 0
	goto eI
eG:
	iX = iV
	goto eH
eJ:
	i0 = -1
	goto eK
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 78
	i8 = 0
	r9 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	sa = m.T0[r9].(func(*base.Module, int32, int32) int32)(m, i8, b)
	a = m.M
	sb = m.ExcPending
	if sb != 0 {
		goto a
	}
	if sa == 0 {
		f = b
		g = i8
		h = e
		goto b
	}
	goto eM
eN:
	if bq <= i+1 {
		goto p
	}
	se = int32(*(*uint8)(unsafe.Add(a, uint32(d)+133)))
	if se&32 != 0 {
		goto p
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(d)+152))
	if i9 == 0 {
		goto eT
	}
	cW = i9
eU:
	si = *(*int32)(unsafe.Add(a, uint32(cW)))
	if si != 0 {
		goto p
	}
	sj = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	if sj != 0 {
		goto p
	}
	sk = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	if sk != 0 {
		goto p
	}
	if 0 <= i {
		goto eV
	}
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 102
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	jc = 0
	sl = *(*int32)(unsafe.Add(a, uint32(b)+32))
	sm = m.T0[sl].(func(*base.Module, int32, int32) int32)(m, jc, b)
	a = m.M
	sn = m.ExcPending
	if sn != 0 {
		goto a
	}
	if sm == 0 {
		f = b
		g = jc
		h = e
		goto b
	}
p:
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+152))
	if e3 == 0 {
		goto bq
	}
	so = *(*int32)(unsafe.Add(a, uint32(e3)+4))
	jd = 0
	sp = *(*int32)(unsafe.Add(a, uint32(e3)+8))
	if base.B2i32(so == jd)^base.B2i32(sp != jd) != 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 103
	je = 0
	sq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	sr = m.T0[sq].(func(*base.Module, int32, int32) int32)(m, je, b)
	a = m.M
	ss = m.ExcPending
	if ss != 0 {
		goto a
	}
	if sr == 0 {
		f = b
		g = je
		h = e
		goto b
	}
bq:
	st = int32(*(*uint8)(unsafe.Add(a, uint32(d)+132)))
	if st&16 == 0 {
		goto l
	}
	su = *(*int32)(unsafe.Add(a, uint32(d)+148))
	if su != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 86
	jf = 0
	sv = *(*int32)(unsafe.Add(a, uint32(b)+32))
	sw = m.T0[sv].(func(*base.Module, int32, int32) int32)(m, jf, b)
	a = m.M
	sx = m.ExcPending
	if sx != 0 {
		goto a
	}
	if sw != 0 {
		goto l
	}
	f = b
	g = jf
	h = e
	goto b
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 85
	ja = 0
	sf = *(*int32)(unsafe.Add(a, uint32(b)+32))
	sg = m.T0[sf].(func(*base.Module, int32, int32) int32)(m, ja, b)
	a = m.M
	sh = m.ExcPending
	if sh != 0 {
		goto a
	}
	if sg == 0 {
		f = b
		g = ja
		h = e
		goto b
	}
	jb = *(*int32)(unsafe.Add(a, uint32(d)+152))
	if jb == 0 {
		goto p
	}
	cW = jb
	goto eU
eV:
	*(*int32)(unsafe.Add(a, uint32(ak))) = i
	goto eW
eO:
	jh = -1
	goto eP
eo:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cX = 0
	if e4 == cX {
		cY = cX
		goto an
	}
	if i < 0 {
		cY = cX
		goto an
	}
	sL = *(*int32)(unsafe.Add(a, uint32(e4)))
	if sL <= i {
		cY = cX
		goto an
	}
	sM = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	sN = *(*int32)(unsafe.Add(a, uint32(sM+i<<2)))
	cY = sN
an:
	jk = cY
	goto ep
H:
	jo = *(*int32)(unsafe.Add(a, uint32(d)+132))
	jp = jo
	e5 = int32(uint32(jo^-1)>>5)&1 + bU
	goto er
eq:
	jm = *(*int32)(unsafe.Add(a, uint32(d)+124))
	if jm == -1 {
		goto H
	}
	if bU <= jm+cR {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 25
	jn = 0
	sR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	sS = m.T0[sR].(func(*base.Module, int32, int32) int32)(m, jn, b)
	a = m.M
	sT = m.ExcPending
	if sT != 0 {
		goto a
	}
	if sS == 0 {
		f = b
		g = jn
		h = e
		goto b
	}
	goto H
es:
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if e6 == -1 {
		goto eX
	}
	if cR <= e6 {
		e7 = e6
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 38
	jq = 0
	sV = *(*int32)(unsafe.Add(a, uint32(b)+32))
	sW = m.T0[sV].(func(*base.Module, int32, int32) int32)(m, jq, b)
	a = m.M
	sX = m.ExcPending
	if sX != 0 {
		goto a
	}
	if sW == 0 {
		f = b
		g = jq
		h = e
		goto b
	}
	sY = *(*int32)(unsafe.Add(a, uint32(d)+128))
	e7 = sY
br:
	if i == iE {
		goto S
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	am = i + 1
	cZ = 0
	if e8 == cZ {
		Y = cZ
		goto ao
	}
	if am < 0 {
		Y = cZ
		goto ao
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(e8)))
	if sZ <= am {
		Y = cZ
		goto ao
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	s1 = *(*int32)(unsafe.Add(a, uint32(s0+am<<2)))
	Y = s1
ao:
	s2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s3 = int32(*(*uint8)(unsafe.Add(a, uint32(s2)+20)))
	if s3&16 != 0 {
		goto bs
	}
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+133)))
	if s4&2 == 0 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 34
	jr = 0
	s5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	s6 = m.T0[s5].(func(*base.Module, int32, int32) int32)(m, jr, b)
	a = m.M
	s7 = m.ExcPending
	if s7 != 0 {
		goto a
	}
	if s6 == 0 {
		f = b
		g = jr
		h = e
		goto b
	}
bs:
	if cO == 0 {
		goto bt
	}
	s8 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+133)))
	if s8&4 == 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 40
	js = 0
	s9 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ta = m.T0[s9].(func(*base.Module, int32, int32) int32)(m, js, b)
	a = m.M
	tb = m.ExcPending
	if tb != 0 {
		goto a
	}
	if ta == 0 {
		f = b
		g = js
		h = e
		goto b
	}
bt:
	tc = Fn16794(m, Y)
	a = m.M
	td = m.ExcPending
	if td != 0 {
		goto a
	}
	if tc != 0 {
		goto eY
	}
eZ:
	d = Y
	i = am
	eX = 0
	cR = e7 + 1
	bU = e5
	goto aY
eX:
	e7 = cR
	goto br
eY:
	*(*int32)(unsafe.Add(a, uint32(ak))) = am
	if Y == 0 {
		goto e0
	}
	jt = Y
e1:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 37
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jt
	ju = 0
	th = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ti = m.T0[th].(func(*base.Module, int32, int32) int32)(m, ju, b)
	a = m.M
	tj = m.ExcPending
	if tj != 0 {
		goto a
	}
	if ti == 0 {
		f = b
		g = ju
		h = e
		goto b
	}
	goto eZ
e0:
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c0 = 0
	if e9 == c0 {
		c1 = c0
		goto ap
	}
	if am < 0 {
		c1 = c0
		goto ap
	}
	te = *(*int32)(unsafe.Add(a, uint32(e9)))
	if te <= am {
		c1 = c0
		goto ap
	}
	tf = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	tg = *(*int32)(unsafe.Add(a, uint32(tf+am<<2)))
	c1 = tg
ap:
	jt = c1
	goto e1
et:
	if fb == 1 {
		goto aj
	}
	ty = *(*int32)(unsafe.Add(a, uint32(b)+20))
	tz = *(*int32)(unsafe.Add(a, uint32(ty)+20))
	if tz&32 != 0 {
		goto bk
	}
	goto aj
eu:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c3 = 0
	if fc == c3 {
		c4 = c3
		goto aq
	}
	if aw < 0 {
		c4 = c3
		goto aq
	}
	tA = *(*int32)(unsafe.Add(a, uint32(fc)))
	if tA <= aw {
		c4 = c3
		goto aq
	}
	tB = *(*int32)(unsafe.Add(a, uint32(fc)+4))
	tC = *(*int32)(unsafe.Add(a, uint32(tB+aw<<2)))
	c4 = tC
aq:
	jx = c4
	goto ev
dV:
	c5 = -1
	goto dW
dY:
	jC = 5
	if uint32(jC) <= uint32(fe) {
		goto e2
	}
	jD = fe
e3:
	tO = *(*int32)(unsafe.Add(a, uint32(jD<<2)+uint32(_consts[43])))
	tP = Fn15653(m, jB)
	a = m.M
	tQ = m.ExcPending
	if tQ != 0 {
		goto a
	}
	if tO <= tP {
		goto ag
	}
	goto dZ
e2:
	jD = jC
	goto e3
d0:
	ff = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c7 = 0
	if ff == c7 {
		c8 = c7
		goto ar
	}
	if w < 0 {
		c8 = c7
		goto ar
	}
	tR = *(*int32)(unsafe.Add(a, uint32(ff)))
	if tR <= w {
		c8 = c7
		goto ar
	}
	tS = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	tT = *(*int32)(unsafe.Add(a, uint32(tS+w<<2)))
	c8 = tT
ar:
	jE = c8
	goto d1
d2:
	t0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	jG = 5
	if uint32(jG) <= uint32(fg) {
		goto e4
	}
	jH = fg
e5:
	t1 = *(*int32)(unsafe.Add(a, uint32(jH<<2)+uint32(_consts[43])))
	if t1 <= t0 {
		goto ah
	}
	goto d3
e4:
	jH = jG
	goto e5
d4:
	fi = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c9 = 0
	if fi == c9 {
		da = c9
		goto as
	}
	if w < 0 {
		da = c9
		goto as
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(fi)))
	if t2 <= w {
		da = c9
		goto as
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	t4 = *(*int32)(unsafe.Add(a, uint32(t3+w<<2)))
	da = t4
as:
	jI = da
	goto d5
d6:
	f = b
	g = 0
	h = e
	goto b
d7:
	f = b
	g = -1
	h = e
	goto b
d8:
	fj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fk = *(*int32)(unsafe.Add(a, uint32(b)+96))
	db = 0
	if fj == db {
		dc = db
		goto at
	}
	if fk < 0 {
		dc = db
		goto at
	}
	uj = *(*int32)(unsafe.Add(a, uint32(fj)))
	if uj <= fk {
		dc = db
		goto at
	}
	uk = *(*int32)(unsafe.Add(a, uint32(fj)+4))
	ul = *(*int32)(unsafe.Add(a, uint32(uk+fk<<2)))
	dc = ul
at:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jN
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dc
	um = *(*int32)(unsafe.Add(a, uint32(b)+32))
	un = m.T0[um].(func(*base.Module, int32, int32) int32)(m, 0, b)
	a = m.M
	uo = m.ExcPending
	if uo != 0 {
		goto a
	}
	if un == 0 {
		f = b
		g = jM
		h = e
		goto b
	}
	goto d9
ea:
	up = m.T0[jO].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	uq = m.ExcPending
	if uq != 0 {
		goto a
	}
	fl = up
	goto eb
ec:
	fm = -1
	goto ed
ee:
	x = b
	br = fm
	bs = e
e6:
	fn = *(*int32)(unsafe.Add(a, uint32(x)+84))
	aK = br - 1
	dd = 0
	if fn == dd {
		aL = dd
		goto au
	}
	if aK < 0 {
		aL = dd
		goto au
	}
	uu = *(*int32)(unsafe.Add(a, uint32(fn)))
	if uu <= aK {
		aL = dd
		goto au
	}
	uv = *(*int32)(unsafe.Add(a, uint32(fn)+4))
	uw = *(*int32)(unsafe.Add(a, uint32(uv+aK<<2)))
	aL = uw
au:
	jQ = *(*int32)(unsafe.Add(a, uint32(aL)+132))
	if jQ&32 != 0 {
		goto e7
	}
	jR = 0
e8:
	if jR != 0 {
		dy = x
		fZ = aK
		f0 = br
		dz = bs
		goto bu
	}
	if jQ&1024 == 0 {
		goto bv
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aL)+28))
	de = 72
	aa = *(*int32)(unsafe.Add(a, uint32(aL)+40))
	if aa == 0 {
		goto e9
	}
	ux = *(*int32)(unsafe.Add(a, uint32(aa)))
	jS = Fn16528(m, ux)
	a = m.M
	jT = 0
	if jT < jS {
		goto fa
	}
	jU = jT
fb:
	df = jU
fc:
	if df < 2 {
		dq = de
		goto av
	}
	if aa == 0 {
		goto fd
	}
	uy = *(*int32)(unsafe.Add(a, uint32(aa)))
	jV = Fn16528(m, uy)
	a = m.M
	jW = 0
	if jW < jV {
		goto fe
	}
	jX = jW
ff:
	jY = jX
fg:
	if fo == 0 {
		goto fh
	}
	uz = *(*int32)(unsafe.Add(a, uint32(fo)))
	jZ = Fn16528(m, uz)
	a = m.M
	j0 = 0
	if j0 < jZ {
		goto fi
	}
	j1 = j0
fj:
	j2 = j1
fk:
	if jY != j2+1 {
		dq = de
		goto av
	}
	q = df - 1
	fp = 0
	if aa == fp {
		goto fl
	}
	uA = *(*int32)(unsafe.Add(a, uint32(aa)))
	uB = Fn16528(m, uA)
	a = m.M
	if q < 0 {
		fq = fp
		goto bw
	}
	if uB <= q {
		fq = fp
		goto bw
	}
	uC = *(*int32)(unsafe.Add(a, uint32(aa)))
	uD = Fn16529(m, uC, q)
	a = m.M
	fq = uD
bw:
	j3 = fq
fm:
	uE = *(*int32)(unsafe.Add(a, uint32(j3)+8))
	fr = df - 2
	fs = 0
	if aa == fs {
		goto fn
	}
	uF = *(*int32)(unsafe.Add(a, uint32(aa)))
	uG = Fn16528(m, uF)
	a = m.M
	if fr < 0 {
		ft = fs
		goto bx
	}
	if uG <= fr {
		ft = fs
		goto bx
	}
	uH = *(*int32)(unsafe.Add(a, uint32(aa)))
	uI = Fn16529(m, uH, fr)
	a = m.M
	ft = uI
bx:
	j4 = ft
fo:
	uJ = *(*int32)(unsafe.Add(a, uint32(j4)+8))
	if uE == uJ {
		dq = de
		goto av
	}
	aZ = Fn17055(m, aa)
	a = m.M
	uK = m.ExcPending
	if uK != 0 {
		goto a
	}
	if aZ == 0 {
		goto fp
	}
	dg = 0
	if aZ == dg {
		dp = dg
		goto fq
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if j6 == 0 {
		goto fr
	}
	uO = *(*int32)(unsafe.Add(a, uint32(j6)))
	j7 = uO
fs:
	if q < 0 {
		bt = dg
		goto u
	}
	if j7 <= q {
		bt = dg
		goto u
	}
	t = *(*int32)(unsafe.Add(a, uint32(aZ)))
	dh = 0
	if t == dh {
		aM = dh
		goto aw
	}
	if q < 0 {
		aM = dh
		goto aw
	}
	di = *(*int32)(unsafe.Add(a, uint32(t)))
	if di <= q {
		aM = dh
		goto aw
	}
	uP = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fu = uP + q<<2
	uQ = *(*int32)(unsafe.Add(a, uint32(fu)))
	if di-1 != q {
		goto ft
	}
	ka = di
	kb = q
fu:
	*(*int32)(unsafe.Add(a, uint32(t))) = kb
	uR = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = base.B2i32(uR != 0) | base.B2i32(ka < 3)
	aM = uQ
aw:
	if t == 0 {
		goto fv
	}
	uS = *(*int32)(unsafe.Add(a, uint32(t)))
	dj = uS
fw:
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = 1
	if dj == q {
		bt = aM
		goto u
	}
	if q != 0 {
		goto fx
	}
	uX = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	kc = uX
fy:
	dm = 0
	if t == dm {
		dn = dm
		goto ax
	}
	if q < 0 {
		dn = dm
		goto ax
	}
	uY = *(*int32)(unsafe.Add(a, uint32(t)))
	if uY <= q {
		dn = dm
		goto ax
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ+q<<2)))
	dn = u0
ax:
	u1 = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	if u1 <= kc {
		bt = aM
		goto u
	}
	if dj <= q {
		bt = aM
		goto u
	}
	bV = q
fz:
	do = 0
	if t == do {
		bW = do
		goto ay
	}
	if bV < 0 {
		bW = do
		goto ay
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if u2 <= bV {
		bW = do
		goto ay
	}
	u3 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u4 = *(*int32)(unsafe.Add(a, uint32(u3+bV<<2)))
	bW = u4
ay:
	u5 = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	kd = 1
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = u5 - kd
	ke = bV + kd
	if dj != ke {
		bV = ke
		goto fz
	}
	bt = aM
u:
	dp = bt
fq:
	if dp == 0 {
		goto fA
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(dp)))
	kf = u6
fB:
	u7 = Fn16144(m, kf)
	a = m.M
	u8 = m.ExcPending
	if u8 != 0 {
		goto a
	}
	if u7 != 13 {
		goto by
	}
	u9 = Fn16890(m, aZ, fo)
	a = m.M
	va = m.ExcPending
	if va != 0 {
		goto a
	}
	if u9 != 0 {
		goto by
	}
	kg = 0
	kh = 1
fC:
	Fn17050(m, dp)
	a = m.M
	vb = m.ExcPending
	if vb != 0 {
		goto a
	}
	Fn17054(m, aZ)
	a = m.M
	vc = m.ExcPending
	if vc != 0 {
		goto a
	}
	if kh != 0 {
		goto bv
	}
	dq = kg
av:
	*(*int32)(unsafe.Add(a, uint32(x)+104)) = aL
	*(*int32)(unsafe.Add(a, uint32(x)+96)) = aK
	*(*int32)(unsafe.Add(a, uint32(x)+100)) = dq
	ki = 0
	vd = *(*int32)(unsafe.Add(a, uint32(x)+32))
	ve = m.T0[vd].(func(*base.Module, int32, int32) int32)(m, ki, x)
	a = m.M
	vf = m.ExcPending
	if vf != 0 {
		goto a
	}
	if ve == 0 {
		f = x
		g = ki
		h = bs
		goto b
	}
bv:
	kj = *(*int32)(unsafe.Add(a, uint32(x)+84))
	if kj == 0 {
		goto fD
	}
	vg = *(*int32)(unsafe.Add(a, uint32(kj)))
	fw = vg
fE:
	if fw <= br {
		dy = x
		fZ = aK
		f0 = br
		dz = bs
		goto bu
	}
	an = x
	kk = fw
	fx = aK
	kl = br
	aN = aL
	fy = bs
fF:
	fz = *(*int32)(unsafe.Add(a, uint32(an)+84))
	bX = kk - 1
	dr = 0
	if fz == dr {
		ds = dr
		goto az
	}
	if bX < 0 {
		ds = dr
		goto az
	}
	vh = *(*int32)(unsafe.Add(a, uint32(fz)))
	if vh <= bX {
		ds = dr
		goto az
	}
	vi = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	vj = *(*int32)(unsafe.Add(a, uint32(vi+bX<<2)))
	ds = vj
az:
	a0 = *(*int32)(unsafe.Add(a, uint32(ds)+168))
	if a0 == 0 {
		goto I
	}
	vk = m.G0
	aO = vk - 16
	m.G0 = aO
	ay = *(*int32)(unsafe.Add(a, uint32(aN)+40))
	if ay == 0 {
		goto fG
	}
	vl = *(*int32)(unsafe.Add(a, uint32(ay)))
	km = Fn16528(m, vl)
	a = m.M
	kn = 0
	if kn < km {
		goto fH
	}
	ko = kn
fI:
	fA = ko
fJ:
	fB = 1
	kp = *(*int32)(unsafe.Add(a, uint32(aN)+164))
	if kp == 0 {
		goto fK
	}
	vm = *(*int32)(unsafe.Add(a, uint32(kp)))
	fC = vm
fL:
	kq = 0
	if kq < fC {
		goto fM
	}
	fD = kq
fN:
	fE = 0
	if fE < fA {
		goto fO
	}
	fF = fE
fP:
	fG = fF + fD
	if base.B2i32(fD < fE)^base.B2i32(fG < fF) != 0 {
		ao = fB
		goto k
	}
	kr = *(*int32)(unsafe.Add(a, uint32(a0)))
	if kr == 0 {
		goto fQ
	}
	vn = *(*int32)(unsafe.Add(a, uint32(kr)))
	fH = vn
fR:
	ks = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if ks == 0 {
		goto fS
	}
	vo = *(*int32)(unsafe.Add(a, uint32(ks)))
	fI = vo
fT:
	kt = 0
	if kt < fI {
		goto fU
	}
	fJ = kt
fV:
	fK = 0
	if fK < fH {
		goto fW
	}
	fL = fK
fX:
	ku = fL + fJ
	if base.B2i32(fJ < fK)^base.B2i32(ku < fL) != 0 {
		ao = fB
		goto k
	}
	if 0 < fG {
		goto fY
	}
fZ:
	if ay == 0 {
		goto f0
	}
	vq = *(*int32)(unsafe.Add(a, uint32(ay)))
	kv = Fn16528(m, vq)
	a = m.M
	kw = 0
	if kw < kv {
		goto f1
	}
	kx = kw
f2:
	ky = kx
f3:
	if ky <= 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = 4
	kz = Fn16764(m, aO+8, a0)
	a = m.M
	vr = m.ExcPending
	if vr != 0 {
		goto a
	}
	if kz != 0 {
		ao = kz
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = 1
	kA = -1
f4:
	bY = Fn17020(m, ay, 48, kA)
	a = m.M
	vs = m.ExcPending
	if vs != 0 {
		goto a
	}
	if bY == -1 {
		goto bz
	}
	fM = 0
	if ay == fM {
		goto f5
	}
	vt = *(*int32)(unsafe.Add(a, uint32(ay)))
	vu = Fn16528(m, vt)
	a = m.M
	if bY < 0 {
		fN = fM
		goto bA
	}
	if vu <= bY {
		fN = fM
		goto bA
	}
	vv = *(*int32)(unsafe.Add(a, uint32(ay)))
	vw = Fn16529(m, vv, bY)
	a = m.M
	fN = vw
bA:
	fO = fN
f6:
	if fO == 0 {
		goto f7
	}
	vx = *(*int32)(unsafe.Add(a, uint32(fO)+4))
	fP = vx
f8:
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = fP
	vy = *(*int32)(unsafe.Add(a, uint32(fP)+4))
	if vy != 22 {
		goto f9
	}
	kB = Fn16764(m, aO+8, a0)
	a = m.M
	vz = m.ExcPending
	if vz != 0 {
		goto a
	}
	if kB == 0 {
		kA = bY
		goto f4
	}
	ao = kB
k:
	m.G0 = aO + 16
	if ao|fx == 0 {
		goto ga
	}
	fY = ao
gb:
	switch fY {
	case 0:
		goto I
	default:
	case 17:
		f = an
		g = -1
		h = fy
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(an)+104)) = aN
	*(*int32)(unsafe.Add(a, uint32(an)+96)) = fx
	*(*int32)(unsafe.Add(a, uint32(an)+100)) = fY
	k1 = 0
	v6 = *(*int32)(unsafe.Add(a, uint32(an)+32))
	v7 = m.T0[v6].(func(*base.Module, int32, int32) int32)(m, k1, an)
	a = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		goto a
	}
	if v7 == 0 {
		f = an
		g = k1
		h = fy
		goto b
	}
I:
	if kl < bX {
		kk = bX
		goto fF
	}
	dy = an
	fZ = fx
	f0 = kl
	dz = fy
bu:
	if 1 < f0 {
		x = dy
		br = fZ
		bs = dz
		goto e6
	}
	c = dy
	I = dz
	goto ef
e7:
	jR = aK
	goto e8
e9:
	df = 0
	goto fc
fa:
	jU = jS
	goto fb
fd:
	jY = 0
	goto fg
fe:
	jX = jV
	goto ff
fh:
	j2 = 0
	goto fk
fi:
	j1 = jZ
	goto fj
fl:
	j3 = 0
	goto fm
fn:
	j4 = 0
	goto fo
fp:
	Fn15026(m)
	a = m.M
	uL = m.ExcPending
	if uL != 0 {
		goto a
	}
	Fn15027(m, 8974116, 861, 8502370)
	a = m.M
	uM = m.ExcPending
	if uM != 0 {
		goto a
	}
	j5 = 0
	Fn15028(m, 11, 524301, j5, j5)
	a = m.M
	uN = m.ExcPending
	if uN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x)+100)) = 17
	f = x
	g = -1
	h = bs
	goto b
by:
	kg = de
	kh = 0
	goto fC
fr:
	j7 = -1
	goto fs
ft:
	j8 = (di + (q ^ -1)) << 2
	if j8 != 0 {
		goto gc
	}
gd:
	j9 = *(*int32)(unsafe.Add(a, uint32(t)))
	ka = j9
	kb = j9 - 1
	goto fu
gc:
	base.MemoryCopy(m, fu, fu+4, j8)
	goto gd
fv:
	dj = -1
	goto fw
fx:
	fv = q - 1
	dk = 0
	if t == dk {
		dl = dk
		goto aA
	}
	if fv < 0 {
		dl = dk
		goto aA
	}
	uT = *(*int32)(unsafe.Add(a, uint32(t)))
	if uT <= fv {
		dl = dk
		goto aA
	}
	uU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	uV = *(*int32)(unsafe.Add(a, uint32(uU+fv<<2)))
	dl = uV
aA:
	uW = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	kc = uW + 1
	goto fy
fA:
	kf = 0
	goto fB
fD:
	fw = -1
	goto fE
fG:
	fA = 0
	goto fJ
fH:
	ko = km
	goto fI
fK:
	fC = -1
	goto fL
fM:
	fD = fC
	goto fN
fO:
	fF = fA
	goto fP
fQ:
	fH = -1
	goto fR
fS:
	fI = -1
	goto fT
fU:
	fJ = fI
	goto fV
fW:
	fL = fH
	goto fX
fY:
	vp = base.I32_div_u_s(int32(1048576), fG)
	if vp < ku {
		ao = fB
		goto k
	}
	goto fZ
bz:
	kC = *(*int32)(unsafe.Add(a, uint32(aN)+164))
	if kC == 0 {
		goto ge
	}
	vA = *(*int32)(unsafe.Add(a, uint32(kC)))
	kD = vA
gf:
	if kD <= 0 {
		goto gg
	}
	bZ = 0
gh:
	fQ = *(*int32)(unsafe.Add(a, uint32(aN)+164))
	dt = 0
	if fQ == dt {
		du = dt
		goto aB
	}
	if bZ < 0 {
		du = dt
		goto aB
	}
	vB = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if vB <= bZ {
		du = dt
		goto aB
	}
	vC = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	vD = *(*int32)(unsafe.Add(a, uint32(vC+bZ<<2)))
	du = vD
aB:
	kE = Fn16764(m, du, a0)
	a = m.M
	vE = m.ExcPending
	if vE != 0 {
		goto a
	}
	if kE != 0 {
		ao = kE
		goto k
	}
	kF = 0
	kG = bZ + 1
	kH = *(*int32)(unsafe.Add(a, uint32(aN)+164))
	if kH == kF {
		goto gi
	}
	vF = *(*int32)(unsafe.Add(a, uint32(kH)))
	kI = vF
gj:
	if kG < kI {
		bZ = kG
		goto gh
	}
	ao = kF
	goto k
f0:
	ky = 0
	goto f3
f1:
	kx = kv
	goto f2
f5:
	fO = 0
	goto f6
f7:
	fP = 0
	goto f8
f9:
	ao = 53
	goto k
ge:
	kD = -1
	goto gf
gg:
	ao = 0
	goto k
gi:
	kI = -1
	goto gj
ga:
	vG = *(*int32)(unsafe.Add(a, uint32(an)+20))
	kJ = *(*int32)(unsafe.Add(a, uint32(vG)+76))
	if kJ&32 != 0 {
		goto I
	}
	if kJ&1 != 0 {
		goto aC
	}
	ap = Fn16915(m, aN, 85, 0)
	a = m.M
	vH = m.ExcPending
	if vH != 0 {
		goto a
	}
	if ap == 0 {
		goto aC
	}
	if ap == 0 {
		goto gk
	}
	vI = *(*int32)(unsafe.Add(a, uint32(ap)))
	kK = vI
gl:
	if kK <= 0 {
		goto bB
	}
	b0 = 0
gm:
	dv = 0
	if ap == dv {
		dw = dv
		goto aD
	}
	if b0 < 0 {
		dw = dv
		goto aD
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if vJ <= b0 {
		dw = dv
		goto aD
	}
	vK = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	vL = *(*int32)(unsafe.Add(a, uint32(vK+b0<<2)))
	dw = vL
aD:
	vM = *(*int32)(unsafe.Add(a, uint32(dw)))
	if vM != 2 {
		goto gn
	}
	Fn16624(m, ap)
	a = m.M
	vO = m.ExcPending
	if vO != 0 {
		goto a
	}
	goto I
aC:
	vQ = m.G0
	H = vQ - 32
	m.G0 = H
	b1 = *(*int32)(unsafe.Add(a, uint32(aN)+40))
	kN = 0
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = kN
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 22
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = H + 12
	kO = Fn17020(m, b1, 13, -1)
	a = m.M
	vR = m.ExcPending
	if vR != 0 {
		goto a
	}
	if kO == -1 {
		b4 = kN
		goto J
	}
	b2 = kO
gp:
	fR = 0
	if b1 == fR {
		goto gq
	}
	vS = *(*int32)(unsafe.Add(a, uint32(b1)))
	vT = Fn16528(m, vS)
	a = m.M
	if b2 < 0 {
		fS = fR
		goto bC
	}
	if vT <= b2 {
		fS = fR
		goto bC
	}
	vU = *(*int32)(unsafe.Add(a, uint32(b1)))
	vV = Fn16529(m, vU, b2)
	a = m.M
	fS = vV
bC:
	fT = fS
gr:
	if fT == 0 {
		goto gs
	}
	vW = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	kP = vW
gt:
	fU = Fn14128(m, H+28, kP)
	a = m.M
	vX = m.ExcPending
	if vX != 0 {
		goto a
	}
	if fU < 0 {
		goto gu
	}
	fV = 0
	az = *(*int32)(unsafe.Add(a, uint32(H)+28))
	if fU == fV {
		aq = fV
		goto bD
	}
	dx = fU
gv:
	vY = int32(*(*uint8)(unsafe.Add(a, uint32(dx+(az-1)))))
	if vY != 0 {
		goto gw
	}
	kQ = dx - 1
	if kQ != 0 {
		dx = kQ
		goto gv
	}
	aq = fV
bD:
	kR = 0
	vZ = Fn28008(m, az, kR, aq)
	a = m.M
	if vZ == kR {
		goto gx
	}
	Fn15908(m, az, 8978623, 384)
	a = m.M
	v2 = m.ExcPending
	if v2 != 0 {
		goto a
	}
	b4 = 53
J:
	m.G0 = H + 32
	fY = b4
	goto gb
bB:
	Fn16624(m, ap)
	a = m.M
	vP = m.ExcPending
	if vP != 0 {
		goto a
	}
	goto aC
gk:
	kK = -1
	goto gl
gn:
	kL = b0 + 1
	if ap == 0 {
		goto gy
	}
	vN = *(*int32)(unsafe.Add(a, uint32(ap)))
	kM = vN
gz:
	if kL < kM {
		b0 = kL
		goto gm
	}
	goto bB
gy:
	kM = -1
	goto gz
gA:
	b4 = 0
	goto J
gq:
	fT = 0
	goto gr
gs:
	kP = 0
	goto gt
gu:
	b4 = 17
	goto J
gw:
	aq = dx
	goto bD
bE:
	k0 = Fn17020(m, b1, 13, b2)
	a = m.M
	v5 = m.ExcPending
	if v5 != 0 {
		goto a
	}
	if k0 != -1 {
		b2 = k0
		goto gp
	}
	goto gA
bF:
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aq
	kZ = Fn16764(m, H+4, a0)
	a = m.M
	v3 = m.ExcPending
	if v3 != 0 {
		goto a
	}
	Fn15908(m, az, 8978623, 474)
	a = m.M
	v4 = m.ExcPending
	if v4 != 0 {
		goto a
	}
	if kZ != 0 {
		b4 = kZ
		goto J
	}
	goto bE
gx:
	if aq <= 0 {
		goto g
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if 26 <= uint32((fW&223-65)&255) {
		goto gB
	}
	if aq == 1 {
		goto g
	}
gC:
	fX = 1
	kS = fX
	kT = fX
gD:
	bu = kS + 1
gE:
	kU = bu - 1
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(kU+az))))
	if uint32((b3&223-65)&255) < 26 {
		goto K
	}
	if b3 == 95 {
		goto K
	}
	if uint32((b3-48)&255) < 10 {
		goto K
	}
	if aq-fX <= kU {
		goto g
	}
	if b3 == 45 {
		goto K
	}
	if b3 != 46 {
		goto g
	}
	kV = bu + az
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(kV))))
	if kW == 46 {
		goto g
	}
	if kW == 45 {
		goto g
	}
	v0 = int32(*(*uint8)(unsafe.Add(a, uint32(kV-2))))
	if v0 == 45 {
		goto g
	}
	if bu != aq {
		kS = bu
		kT = 0
		goto gD
	}
	goto bF
g:
	Fn15908(m, az, 8978623, 432)
	a = m.M
	v1 = m.ExcPending
	if v1 != 0 {
		goto a
	}
	goto bE
gB:
	if aq == 1 {
		goto g
	}
	if base.B2i32(fW != 95)&base.B2i32(uint32((fW-58)&255) < 246) == 0 {
		goto gC
	}
	goto g
gF:
	if kT == 0 {
		goto bF
	}
	goto g
K:
	kX = 1
	kY = bu + kX
	if 0-aq+kY != kX {
		bu = kY
		goto gE
	}
	goto gF
ei:
	k3 = 0
	A = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if A == k3 {
		goto bG
	}
	if A == 0 {
		goto gG
	}
	wb = *(*int32)(unsafe.Add(a, uint32(A)))
	k4 = wb
gH:
	if k4 <= 0 {
		goto bG
	}
	k5 = 0
	if c == k5 {
		v = k5
		goto c
	}
	if c == 0 {
		goto bH
	}
	wc = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if wc != 0 {
		goto bH
	}
gI:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 1
	v = 0
c:
	gv = v
	goto ej
eg:
	k2 = -1
	goto eh
bH:
	dA = 0
	if A == dA {
		bv = dA
		goto bI
	}
	wd = *(*int32)(unsafe.Add(a, uint32(A)))
	if wd <= dA {
		bv = dA
		goto bI
	}
	we = *(*int32)(unsafe.Add(a, uint32(A)+4))
	wf = *(*int32)(unsafe.Add(a, uint32(we+0)))
	bv = wf
bI:
	b5 = *(*int32)(unsafe.Add(a, uint32(bv)+176))
	if b5 == 0 {
		v = 1
		goto c
	}
	wg = *(*int32)(unsafe.Add(a, uint32(b5)))
	wh = Fn16695(m, wg)
	a = m.M
	wi = m.ExcPending
	if wi != 0 {
		goto a
	}
	if wh != 0 {
		goto gJ
	}
gK:
	k6 = 0
	if c == k6 {
		v = k6
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bv
	k7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = k7
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 41
	wm = *(*int32)(unsafe.Add(a, uint32(c)+32))
	k8 = m.T0[wm].(func(*base.Module, int32, int32) int32)(m, k7, c)
	a = m.M
	wn = m.ExcPending
	if wn != 0 {
		goto a
	}
	if k8 == 0 {
		B = k3
		goto d
	}
	f2 = k8
gL:
	f3 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if f3 == 0 {
		dB = z
		dC = z
		goto aE
	}
	wo = *(*int32)(unsafe.Add(a, uint32(f3)))
	switch wo {
	case 0:
		goto gM
	case 1:
		goto gN
	default:
		dB = z
		dC = z
	}
aE:
	f4 = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	if f4 == 0 {
		dD = z
		dE = z
		goto aF
	}
	wq = *(*int32)(unsafe.Add(a, uint32(f4)))
	switch wq {
	case 0:
		goto gO
	case 1:
		goto gP
	default:
		dD = z
		dE = z
	}
aF:
	f5 = 1
	if A == 0 {
		goto gQ
	}
	ws = *(*int32)(unsafe.Add(a, uint32(A)))
	k9 = ws
gR:
	if f5 < k9 {
		goto gS
	}
	if bv != 0 {
		gs = f5
		dN = f2
		ca = bv
		goto bJ
	}
	lW = 0
	if c == lW {
		B = lW
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 1
	v = 0
	goto c
bG:
	if c != 0 {
		goto gI
	}
	v = 0
	goto c
gG:
	k4 = -1
	goto gH
d:
	v = B
	goto c
gJ:
	wj = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	wk = Fn16695(m, wj)
	a = m.M
	wl = m.ExcPending
	if wl != 0 {
		goto a
	}
	if wk != 0 {
		f2 = 1
		goto gL
	}
	goto gK
gN:
	wp = *(*int32)(unsafe.Add(a, uint32(f3)+4))
	dB = z
	dC = wp
	goto aE
gM:
	dB = 1
	dC = z
	goto aE
gP:
	wr = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	dD = z
	dE = wr
	goto aF
gO:
	dD = 1
	dE = z
	goto aF
bJ:
	dO = *(*int32)(unsafe.Add(a, uint32(ca)+176))
	if dO == 0 {
		v = dN
		goto c
	}
	lX = *(*int32)(unsafe.Add(a, uint32(dO)))
	if lX == 0 {
		gt = dO
		dP = dN
		goto bK
	}
	xo = *(*int32)(unsafe.Add(a, uint32(lX)))
	if xo != 0 {
		gt = dO
		dP = dN
		goto bK
	}
	lY = 0
	if c == lY {
		v = lY
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ca
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = gs
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 46
	lZ = 0
	xp = *(*int32)(unsafe.Add(a, uint32(c)+32))
	l1 = m.T0[xp].(func(*base.Module, int32, int32) int32)(m, lZ, c)
	a = m.M
	xq = m.ExcPending
	if xq != 0 {
		goto a
	}
	if l1 == 0 {
		B = lZ
		goto d
	}
	xr = *(*int32)(unsafe.Add(a, uint32(ca)+176))
	gt = xr
	dP = l1
bK:
	l2 = *(*int32)(unsafe.Add(a, uint32(gt)+4))
	if l2 == 0 {
		v = dP
		goto c
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l3 != 0 {
		goto gT
	}
	gu = 0
gU:
	if c == 0 {
		B = gu
		goto d
	}
	if l3 != 0 {
		B = gu
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ca
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = gs
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 46
	xs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	xt = m.T0[xs].(func(*base.Module, int32, int32) int32)(m, 0, c)
	a = m.M
	xu = m.ExcPending
	if xu != 0 {
		goto a
	}
	B = xt
	goto d
gQ:
	k9 = -1
	goto gR
gS:
	a1 = dD
	a2 = dB
	aA = dC
	ab = f5
	dF = f2
	aB = dE
gV:
	dG = 0
	if A == dG {
		r = dG
		goto aG
	}
	if ab < 0 {
		r = dG
		goto aG
	}
	wt = *(*int32)(unsafe.Add(a, uint32(A)))
	if wt <= ab {
		r = dG
		goto aG
	}
	wu = *(*int32)(unsafe.Add(a, uint32(A)+4))
	wv = *(*int32)(unsafe.Add(a, uint32(wu+ab<<2)))
	r = wv
aG:
	if r == 0 {
		goto gW
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(r)+176))
	if f6 == 0 {
		goto gX
	}
	wy = *(*int32)(unsafe.Add(a, uint32(f6)))
	wz = Fn16695(m, wy)
	a = m.M
	wA = m.ExcPending
	if wA != 0 {
		goto a
	}
	if wz != 0 {
		goto gY
	}
gZ:
	if c != 0 {
		goto g0
	}
	v = 0
	goto c
gW:
	la = 0
	if c == la {
		B = la
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 1
	v = 0
	goto c
q:
	gr = ab + 1
	if A == 0 {
		goto g1
	}
	xn = *(*int32)(unsafe.Add(a, uint32(A)))
	lV = xn
g2:
	if gr < lV {
		a1 = bx
		a2 = by
		aA = bz
		ab = gr
		dF = a7
		aB = bA
		goto gV
	}
	gs = gr
	dN = a7
	ca = r
	goto bJ
gX:
	if aA|aB == 0 {
		goto g3
	}
	lc = 0
	if c == lc {
		v = lc
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 46
	ld = 0
	ww = *(*int32)(unsafe.Add(a, uint32(c)+32))
	le = m.T0[ww].(func(*base.Module, int32, int32) int32)(m, ld, c)
	a = m.M
	wx = m.ExcPending
	if wx != 0 {
		goto a
	}
	if le != 0 {
		bx = a1
		by = a2
		bz = aA
		a7 = le
		bA = aB
		goto q
	}
	B = ld
	goto d
g3:
	lb = 0
	bx = a1
	by = a2
	bz = lb
	a7 = dF
	bA = lb
	goto q
v:
	if aP == 0 {
		gg = a3
		b7 = a4
		b8 = y
		goto bL
	}
	wJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if wJ != 1 {
		gg = a3
		b7 = a4
		b8 = y
		goto bL
	}
	if a4 != 0 {
		goto g4
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	gc = 0
	gd = 1
	if y == gc {
		aQ = gd
		goto n
	}
	if b6 == y {
		aQ = gd
		goto n
	}
	if b6 == 0 {
		goto w
	}
	wK = Fn16528(m, y)
	a = m.M
	if wK <= 0 {
		aQ = gd
		goto n
	}
	ge = gc
	gf = gc
g5:
	dH = Fn16529(m, y, gf)
	a = m.M
	if dH == 0 {
		goto w
	}
	wL = *(*int32)(unsafe.Add(a, uint32(dH)))
	switch wL {
	case 0:
		goto g6
	case 1:
		goto g7
	default:
		aQ = 0
	}
n:
	if aQ == 0 {
		goto g8
	}
	lw = *(*int32)(unsafe.Add(a, uint32(r)+176))
	wW = *(*int32)(unsafe.Add(a, uint32(lw)))
	lx = lw
	ly = wW
g9:
	wX = *(*int32)(unsafe.Add(a, uint32(ly)+4))
	gg = lx
	b7 = 0
	b8 = wX
bL:
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+4))
	if gh != 0 {
		a5 = a1
		aR = b7
		aS = gh
		aT = b8
		a6 = bw
		J = aB
		goto x
	}
	if aB == 0 {
		a5 = a1
		aR = b7
		aS = gh
		aT = b8
		a6 = bw
		J = aB
		goto x
	}
	if c != 0 {
		lB = b7
		lC = b8
		goto bM
	}
	v = 0
	goto c
bN:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 46
	lg = 0
	wG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	lh = m.T0[wG].(func(*base.Module, int32, int32) int32)(m, lg, c)
	a = m.M
	wH = m.ExcPending
	if wH != 0 {
		goto a
	}
	if lh == 0 {
		B = lg
		goto d
	}
	li = *(*int32)(unsafe.Add(a, uint32(r)+176))
	wI = *(*int32)(unsafe.Add(a, uint32(li)))
	lj = 0
	a3 = li
	a4 = lj
	aP = wI
	y = lj
	bw = lh
	goto v
g0:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 41
	lf = 0
	wE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f9 = m.T0[wE].(func(*base.Module, int32, int32) int32)(m, lf, c)
	a = m.M
	wF = m.ExcPending
	if wF != 0 {
		goto a
	}
	if f9 == 0 {
		B = lf
		goto d
	}
	ga = *(*int32)(unsafe.Add(a, uint32(r)+176))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	if gb != 0 {
		a3 = ga
		a4 = a2
		aP = gb
		y = aA
		bw = f9
		goto v
	}
	if aA == 0 {
		a3 = ga
		a4 = a2
		aP = gb
		y = aA
		bw = f9
		goto v
	}
	goto bN
ha:
	f7 = *(*int32)(unsafe.Add(a, uint32(r)+176))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	if f8 != 0 {
		a3 = f7
		a4 = a2
		aP = f8
		y = aA
		bw = dF
		goto v
	}
	if aA == 0 {
		a3 = f7
		a4 = a2
		aP = f8
		y = aA
		bw = dF
		goto v
	}
	if c != 0 {
		goto bN
	}
	v = 0
	goto c
gY:
	wB = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	wC = Fn16695(m, wB)
	a = m.M
	wD = m.ExcPending
	if wD != 0 {
		goto a
	}
	if wC != 0 {
		goto ha
	}
	goto gZ
x:
	if aS == 0 {
		bx = a5
		by = aR
		bz = aT
		a7 = a6
		bA = J
		goto q
	}
	w5 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if w5 != 1 {
		bx = a5
		by = aR
		bz = aT
		a7 = a6
		bA = J
		goto q
	}
	if a5 != 0 {
		goto hb
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	gl = 0
	gm = 1
	if J == gl {
		aU = gm
		goto o
	}
	if b9 == J {
		aU = gm
		goto o
	}
	if b9 == 0 {
		goto y
	}
	w6 = Fn16528(m, J)
	a = m.M
	if w6 <= 0 {
		aU = gm
		goto o
	}
	gn = gl
	gp = gl
hc:
	dK = Fn16529(m, J, gp)
	a = m.M
	if dK == 0 {
		goto y
	}
	w7 = *(*int32)(unsafe.Add(a, uint32(dK)))
	switch w7 {
	case 0:
		goto hd
	case 1:
		goto he
	default:
		aU = 0
	}
o:
	if aU == 0 {
		goto hf
	}
	xi = *(*int32)(unsafe.Add(a, uint32(r)+176))
	xj = *(*int32)(unsafe.Add(a, uint32(xi)+4))
	lS = xj
hg:
	xk = *(*int32)(unsafe.Add(a, uint32(lS)+4))
	bx = 0
	by = aR
	bz = aT
	a7 = a6
	bA = xk
	goto q
bM:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 46
	lD = 0
	w1 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	lE = m.T0[w1].(func(*base.Module, int32, int32) int32)(m, lD, c)
	a = m.M
	w2 = m.ExcPending
	if w2 != 0 {
		goto a
	}
	if lE == 0 {
		B = lD
		goto d
	}
	w3 = *(*int32)(unsafe.Add(a, uint32(r)+176))
	w4 = *(*int32)(unsafe.Add(a, uint32(w3)+4))
	lF = 0
	a5 = lF
	aR = lB
	aS = w4
	aT = lC
	a6 = lE
	J = lF
	goto x
g8:
	lz = 0
	if c == lz {
		v = lz
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 46
	lA = 0
	wY = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gi = m.T0[wY].(func(*base.Module, int32, int32) int32)(m, lA, c)
	a = m.M
	wZ = m.ExcPending
	if wZ != 0 {
		goto a
	}
	if gi == 0 {
		B = lA
		goto d
	}
	gj = 0
	w0 = *(*int32)(unsafe.Add(a, uint32(r)+176))
	gk = *(*int32)(unsafe.Add(a, uint32(w0)+4))
	if gk != 0 {
		a5 = a1
		aR = gj
		aS = gk
		aT = y
		a6 = gi
		J = aB
		goto x
	}
	if aB == 0 {
		a5 = a1
		aR = gj
		aS = gk
		aT = y
		a6 = gi
		J = aB
		goto x
	}
	lB = gj
	lC = y
	goto bM
g4:
	lx = a3
	ly = aP
	goto g9
w:
	aQ = 0
	goto n
bO:
	wO = Fn16528(m, b6)
	a = m.M
	if wO <= ge {
		goto w
	}
	dI = ge
hh:
	dJ = Fn16529(m, b6, dI)
	a = m.M
	if dJ == 0 {
		goto w
	}
	wP = *(*int32)(unsafe.Add(a, uint32(dJ)))
	switch wP {
	case 0:
		goto hi
	case 1:
		goto hj
	default:
		aQ = 0
		goto n
	}
g7:
	ll = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	wM = *(*int32)(unsafe.Add(a, uint32(ll)+4))
	wN = *(*int32)(unsafe.Add(a, uint32(ll)))
	lm = wN
	ln = wM
	goto bO
g6:
	lk = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	lm = lk
	ln = lk
	goto bO
bP:
	wS = Fn14094(m, lq, ln)
	a = m.M
	if 0 <= wS {
		goto hk
	}
	lv = dI + 1
	wV = Fn16528(m, b6)
	a = m.M
	if lv < wV {
		dI = lv
		goto hh
	}
	goto w
hj:
	lp = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	wQ = *(*int32)(unsafe.Add(a, uint32(lp)+4))
	wR = *(*int32)(unsafe.Add(a, uint32(lp)))
	lq = wQ
	lr = wR
	goto bP
hi:
	lo = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	lq = lo
	lr = lo
	goto bP
hk:
	ls = 0
	wT = Fn14094(m, lr, lm)
	a = m.M
	if ls < wT {
		aQ = ls
		goto n
	}
	lt = 1
	lu = gf + lt
	wU = Fn16528(m, y)
	a = m.M
	if wU <= lu {
		aQ = lt
		goto n
	}
	ge = dI
	gf = lu
	goto g5
hf:
	lT = 0
	if c == lT {
		v = lT
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 46
	gq = 0
	xl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	lU = m.T0[xl].(func(*base.Module, int32, int32) int32)(m, gq, c)
	a = m.M
	xm = m.ExcPending
	if xm != 0 {
		goto a
	}
	if lU == 0 {
		B = gq
		goto d
	}
	bx = gq
	by = aR
	bz = aT
	a7 = lU
	bA = J
	goto q
hb:
	lS = aS
	goto hg
y:
	aU = 0
	goto o
bQ:
	xa = Fn16528(m, b9)
	a = m.M
	if xa <= gn {
		goto y
	}
	dL = gn
hl:
	dM = Fn16529(m, b9, dL)
	a = m.M
	if dM == 0 {
		goto y
	}
	xb = *(*int32)(unsafe.Add(a, uint32(dM)))
	switch xb {
	case 0:
		goto hm
	case 1:
		goto hn
	default:
		aU = 0
		goto o
	}
he:
	lH = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	w8 = *(*int32)(unsafe.Add(a, uint32(lH)+4))
	w9 = *(*int32)(unsafe.Add(a, uint32(lH)))
	lI = w9
	lJ = w8
	goto bQ
hd:
	lG = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	lI = lG
	lJ = lG
	goto bQ
bR:
	xe = Fn14094(m, lM, lJ)
	a = m.M
	if 0 <= xe {
		goto ho
	}
	lR = dL + 1
	xh = Fn16528(m, b9)
	a = m.M
	if lR < xh {
		dL = lR
		goto hl
	}
	goto y
hn:
	lL = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	xc = *(*int32)(unsafe.Add(a, uint32(lL)+4))
	xd = *(*int32)(unsafe.Add(a, uint32(lL)))
	lM = xc
	lN = xd
	goto bR
hm:
	lK = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	lM = lK
	lN = lK
	goto bR
ho:
	lO = 0
	xf = Fn14094(m, lN, lI)
	a = m.M
	if lO < xf {
		aU = lO
		goto o
	}
	lP = 1
	lQ = gp + lP
	xg = Fn16528(m, J)
	a = m.M
	if xg <= lQ {
		aU = lP
		goto o
	}
	gn = dL
	gp = lQ
	goto hc
g1:
	lV = -1
	goto g2
gT:
	gu = dP
	goto gU
em:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if aC == 0 {
		goto bS
	}
	if aC == 0 {
		goto hp
	}
	xx = *(*int32)(unsafe.Add(a, uint32(aC)))
	l5 = xx
hq:
	if l5 <= 0 {
		goto bS
	}
	l6 = 0
	if c == l6 {
		R = c
		S = I
		T = l6
		goto e
	}
	if c == 0 {
		goto bT
	}
	xy = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if xy != 0 {
		goto bT
	}
hr:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 1
	R = c
	S = I
	T = 0
e:
	bi = R
	ei = S
	ej = T
	goto en
ek:
	l4 = -1
	goto el
bT:
	dQ = 0
	if aC == dQ {
		cb = dQ
		goto bU
	}
	xz = *(*int32)(unsafe.Add(a, uint32(aC)))
	if xz <= dQ {
		cb = dQ
		goto bU
	}
	xA = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	xB = *(*int32)(unsafe.Add(a, uint32(xA+0)))
	cb = xB
bU:
	a8 = *(*int32)(unsafe.Add(a, uint32(cb)+172))
	if a8 == 0 {
		R = c
		S = I
		T = 1
		goto e
	}
	xC = Fn16682(m, a8)
	a = m.M
	if xC != 0 {
		goto bV
	}
	if c == 0 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = cb
	l7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = l7
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 41
	xD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	xE = m.T0[xD].(func(*base.Module, int32, int32) int32)(m, l7, c)
	a = m.M
	xF = m.ExcPending
	if xF != 0 {
		goto a
	}
	if xE != 0 {
		goto bV
	}
	Fn16515(m, 0)
	a = m.M
	xG = m.ExcPending
	if xG != 0 {
		goto a
	}
	R = c
	S = I
	T = 0
	goto e
bS:
	if c != 0 {
		goto hr
	}
	R = c
	S = I
	T = 0
	goto e
hp:
	l5 = -1
	goto hq
bW:
	Fn16515(m, 0)
	a = m.M
	zN = m.ExcPending
	if zN != 0 {
		goto a
	}
	R = c
	S = I
	T = 0
	goto e
bV:
	l8 = 10525
	xH = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	if xH == l8 {
		goto bX
	}
	xI = *(*int32)(unsafe.Add(a, uint32(a8)))
	if xI < 2 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = 0
bX:
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = l8
	dR = Fn16510(m, a8)
	a = m.M
	xJ = m.ExcPending
	if xJ != 0 {
		goto a
	}
	if dR == 0 {
		goto hs
	}
	Fn16531(m, dR)
	a = m.M
	xO = m.ExcPending
	if xO != 0 {
		goto a
	}
	gx = 1
	if aC == 0 {
		goto ht
	}
	xP = *(*int32)(unsafe.Add(a, uint32(aC)))
	ma = xP
hu:
	if gx < ma {
		goto hv
	}
	L = c
	bh = dR
	cn = cb
	nc = gx
	bG = I
hw:
	gS = *(*int32)(unsafe.Add(a, uint32(cn)+172))
	if gS != 0 {
		goto hx
	}
hy:
	N = L
	O = bh
	P = 1
	Q = bG
f:
	Fn16515(m, O)
	a = m.M
	zM = m.ExcPending
	if zM != 0 {
		goto a
	}
	R = N
	S = Q
	T = P
	goto e
hs:
	Fn15026(m)
	a = m.M
	xK = m.ExcPending
	if xK != 0 {
		goto a
	}
	Fn15027(m, 8979854, 1246, 8717510)
	a = m.M
	xL = m.ExcPending
	if xL != 0 {
		goto a
	}
	l9 = 0
	Fn15028(m, 34, 524303, l9, l9)
	a = m.M
	xM = m.ExcPending
	if xM != 0 {
		goto a
	}
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+100)) = 17
		goto bW
	}
	Fn16515(m, 0)
	a = m.M
	xN = m.ExcPending
	if xN != 0 {
		goto a
	}
	R = c
	S = I
	T = 0
	goto e
ht:
	ma = -1
	goto hu
hv:
	j = c
	k = dR
	cc = aC
	aD = gx
	K = I
hz:
	dS = 0
	if cc == dS {
		C = dS
		goto aH
	}
	if aD < 0 {
		C = dS
		goto aH
	}
	xQ = *(*int32)(unsafe.Add(a, uint32(cc)))
	if xQ <= aD {
		C = dS
		goto aH
	}
	xR = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	xS = *(*int32)(unsafe.Add(a, uint32(xR+aD<<2)))
	C = xS
aH:
	xT = *(*int32)(unsafe.Add(a, uint32(C)+172))
	xU = Fn16682(m, xT)
	a = m.M
	if xU == 0 {
		goto hA
	}
hB:
	cd = *(*int32)(unsafe.Add(a, uint32(C)+172))
	if cd == 0 {
		goto hC
	}
	mf = 10525
	yb = *(*int32)(unsafe.Add(a, uint32(cd)+16))
	if yb == mf {
		goto bY
	}
	yc = *(*int32)(unsafe.Add(a, uint32(cd)))
	if yc < 2 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = 0
bY:
	*(*int32)(unsafe.Add(a, uint32(cd)+16)) = mf
	yd = *(*int32)(unsafe.Add(a, uint32(C)+172))
	Fn16531(m, yd)
	a = m.M
	ye = m.ExcPending
	if ye != 0 {
		goto a
	}
	if k == 0 {
		goto hD
	}
	yf = *(*int32)(unsafe.Add(a, uint32(k)))
	mg = yf
hE:
	if mg <= 0 {
		goto z
	}
	bB = 0
hF:
	dV = 0
	if k == dV {
		a9 = dV
		goto aI
	}
	if bB < 0 {
		a9 = dV
		goto aI
	}
	yg = *(*int32)(unsafe.Add(a, uint32(k)))
	if yg <= bB {
		a9 = dV
		goto aI
	}
	yh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	yi = *(*int32)(unsafe.Add(a, uint32(yh+bB<<2)))
	a9 = yi
aI:
	yj = *(*int32)(unsafe.Add(a, uint32(C)+172))
	gy = Fn16522(m, yj, a9)
	a = m.M
	yk = m.ExcPending
	if yk != 0 {
		goto a
	}
	gz = *(*int32)(unsafe.Add(a, uint32(C)+172))
	dW = 0
	if gz == dW {
		ba = dW
		goto aJ
	}
	if gy < 0 {
		ba = dW
		goto aJ
	}
	yl = *(*int32)(unsafe.Add(a, uint32(gz)))
	if yl <= gy {
		ba = dW
		goto aJ
	}
	ym = *(*int32)(unsafe.Add(a, uint32(gz)+4))
	yn = *(*int32)(unsafe.Add(a, uint32(ym+gy<<2)))
	ba = yn
aJ:
	if ba == 0 {
		goto hG
	}
	mi = 0
	mj = *(*int32)(unsafe.Add(a, uint32(a9)))
	yu = *(*int32)(unsafe.Add(a, uint32(mj)))
	if yu&-2 != 2 {
		N = j
		O = k
		P = mi
		Q = K
		goto f
	}
	yv = *(*int32)(unsafe.Add(a, uint32(ba)))
	yw = *(*int32)(unsafe.Add(a, uint32(yv)))
	if yw&-2 != 2 {
		N = j
		O = k
		P = mi
		Q = K
		goto f
	}
	mk = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	yx = *(*int32)(unsafe.Add(a, uint32(mk)))
	if yx != 1 {
		goto aK
	}
	ml = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	yy = *(*int32)(unsafe.Add(a, uint32(ml)))
	if yy != 0 {
		goto hH
	}
hI:
	zp = Fn16530(m, k, bB, ba)
	a = m.M
	zq = m.ExcPending
	if zq != 0 {
		goto a
	}
aK:
	m9 = bB + 1
	if k == 0 {
		goto hJ
	}
	zv = *(*int32)(unsafe.Add(a, uint32(k)))
	na = zv
hK:
	if m9 < na {
		bB = m9
		goto hF
	}
z:
	gR = aD + 1
	if cc == 0 {
		goto hL
	}
	zw = *(*int32)(unsafe.Add(a, uint32(cc)))
	nb = zw
hM:
	if gR < nb {
		aD = gR
		goto hz
	}
	L = j
	bh = k
	cn = C
	nc = gR
	bG = K
	goto hw
hA:
	if j == 0 {
		goto hN
	}
	*(*int32)(unsafe.Add(a, uint32(j)+104)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+96)) = aD
	*(*int32)(unsafe.Add(a, uint32(j)+100)) = 41
	mb = 0
	xW = *(*int32)(unsafe.Add(a, uint32(j)+32))
	xX = m.T0[xW].(func(*base.Module, int32, int32) int32)(m, mb, j)
	a = m.M
	xY = m.ExcPending
	if xY != 0 {
		goto a
	}
	if xX == 0 {
		N = j
		O = k
		P = mb
		Q = K
		goto f
	}
	goto hB
hN:
	Fn16515(m, k)
	a = m.M
	xV = m.ExcPending
	if xV != 0 {
		goto a
	}
	R = j
	S = K
	T = 0
	goto e
hC:
	if k == 0 {
		goto hO
	}
	xZ = *(*int32)(unsafe.Add(a, uint32(k)))
	mc = xZ
hP:
	if mc <= 0 {
		goto z
	}
	dT = 0
	ce = dT
hQ:
	dU = 0
	if k == dU {
		cf = dU
		goto aL
	}
	if ce < 0 {
		cf = dU
		goto aL
	}
	x0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if x0 <= ce {
		cf = dU
		goto aL
	}
	x1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	x2 = *(*int32)(unsafe.Add(a, uint32(x1+ce<<2)))
	cf = x2
aL:
	x3 = *(*int32)(unsafe.Add(a, uint32(cf)))
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)))
	if x4&-2 != 2 {
		N = j
		O = k
		P = dT
		Q = K
		goto f
	}
	x5 = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	x6 = *(*int32)(unsafe.Add(a, uint32(x5)))
	if x6 == 0 {
		goto hR
	}
	if j == 0 {
		N = j
		O = k
		P = dT
		Q = K
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j)+104)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+96)) = aD
	*(*int32)(unsafe.Add(a, uint32(j)+100)) = 46
	x8 = *(*int32)(unsafe.Add(a, uint32(j)+32))
	x9 = m.T0[x8].(func(*base.Module, int32, int32) int32)(m, 0, j)
	a = m.M
	ya = m.ExcPending
	if ya != 0 {
		goto a
	}
	if x9 != 0 {
		goto z
	}
	N = j
	O = k
	P = dT
	Q = K
	goto f
hO:
	mc = -1
	goto hP
hR:
	md = ce + 1
	if k == 0 {
		goto hS
	}
	x7 = *(*int32)(unsafe.Add(a, uint32(k)))
	me = x7
hT:
	if me <= md {
		goto z
	}
	ce = md
	goto hQ
hS:
	me = -1
	goto hT
hD:
	mg = -1
	goto hE
hG:
	yo = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	yp = *(*int32)(unsafe.Add(a, uint32(yo)))
	if yp != 1 {
		goto aK
	}
	if j == 0 {
		goto hU
	}
	*(*int32)(unsafe.Add(a, uint32(j)+104)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+96)) = aD
	*(*int32)(unsafe.Add(a, uint32(j)+100)) = 46
	mh = 0
	yr = *(*int32)(unsafe.Add(a, uint32(j)+32))
	ys = m.T0[yr].(func(*base.Module, int32, int32) int32)(m, mh, j)
	a = m.M
	yt = m.ExcPending
	if yt != 0 {
		goto a
	}
	if ys != 0 {
		goto z
	}
	N = j
	O = k
	P = mh
	Q = K
	goto f
hU:
	Fn16515(m, k)
	a = m.M
	yq = m.ExcPending
	if yq != 0 {
		goto a
	}
	R = j
	S = K
	T = 0
	goto e
hV:
	if j == 0 {
		goto hW
	}
	*(*int32)(unsafe.Add(a, uint32(j)+104)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+96)) = aD
	*(*int32)(unsafe.Add(a, uint32(j)+100)) = 46
	m8 = 0
	zs = *(*int32)(unsafe.Add(a, uint32(j)+32))
	zt = m.T0[zs].(func(*base.Module, int32, int32) int32)(m, m8, j)
	a = m.M
	zu = m.ExcPending
	if zu != 0 {
		goto a
	}
	if zt == 0 {
		N = j
		O = k
		P = m8
		Q = K
		goto f
	}
	goto aK
hH:
	aE = *(*int32)(unsafe.Add(a, uint32(mk)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ml)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(mj)+8))
	if gA != 0 {
		goto hX
	}
	s = 0
hY:
	gB = 0
	bb = m.G0
	bc = bb + -64
	m.G0 = bc
	gC = 1
	if aF == gB {
		bF = gC
		goto A
	}
	if aE == aF {
		bF = gC
		goto A
	}
	if aE == 0 {
		goto L
	}
	if aF == 0 {
		goto hZ
	}
	yB = *(*int32)(unsafe.Add(a, uint32(aF)))
	mp = yB
h0:
	if mp <= 0 {
		bF = gC
		goto A
	}
	gD = gB
	cg = gB
h1:
	dX = 0
	if aF == dX {
		aG = dX
		goto aM
	}
	if cg < 0 {
		aG = dX
		goto aM
	}
	yC = *(*int32)(unsafe.Add(a, uint32(aF)))
	if yC <= cg {
		aG = dX
		goto aM
	}
	yD = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	yE = *(*int32)(unsafe.Add(a, uint32(yD+cg<<2)))
	aG = yE
aM:
	bC = bb + -48
	bd = 0
	if aG == bd {
		be = bd
		goto r
	}
	yF = *(*int32)(unsafe.Add(a, uint32(aG)))
	switch yF {
	case 0:
		goto h2
	case 1:
		goto h3
	default:
		be = bd
	}
r:
	if be == 0 {
		goto L
	}
	if aE == 0 {
		goto h4
	}
	yZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	mF = yZ
h5:
	if mF <= gD {
		goto L
	}
	bD = gD
h6:
	d6 = 0
	if aE == d6 {
		aH = d6
		goto aN
	}
	if bD < 0 {
		aH = d6
		goto aN
	}
	y0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if y0 <= bD {
		aH = d6
		goto aN
	}
	y1 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	y2 = *(*int32)(unsafe.Add(a, uint32(y1+bD<<2)))
	aH = y2
aN:
	bE = bb + -16
	d7 = bb + -32
	bf = 0
	if aH == bf {
		bg = bf
		goto s
	}
	y3 = *(*int32)(unsafe.Add(a, uint32(aH)))
	switch y3 {
	case 0:
		goto h7
	case 1:
		goto h8
	default:
		bg = bf
	}
s:
	if bg == 0 {
		goto L
	}
	gI = 0
	if s == gI {
		gM = gI
		goto bZ
	}
	gJ = bb + -32
	gK = bc
	mV = s
h9:
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(gJ))))
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(gK))))
	if mW == mX {
		goto ia
	}
	gM = mW - mX
bZ:
	if 0 <= gM {
		goto ib
	}
	m6 = bD + 1
	if aE == 0 {
		goto ic
	}
	zo = *(*int32)(unsafe.Add(a, uint32(aE)))
	m7 = zo
id:
	if m6 < m7 {
		bD = m6
		goto h6
	}
L:
	bF = 0
A:
	m.G0 = bc - -64
	if bF == 0 {
		goto hV
	}
	goto hI
hX:
	yz = int32(*(*uint8)(unsafe.Add(a, uint32(gA)+1)))
	yA = int32(*(*uint8)(unsafe.Add(a, uint32(gA))))
	mm = yz | yA<<8
	if mm == 2 {
		goto ie
	}
	mn = 0
ig:
	if mm == 1 {
		goto ih
	}
	mo = mn
ii:
	s = mo
	goto hY
ie:
	mn = 16
	goto ig
ih:
	mo = 4
	goto ii
hZ:
	mp = -1
	goto h0
M:
	mE = s - cj
	if mE != 0 {
		goto ij
	}
ik:
	be = 1
	goto r
b0:
	mC = *(*int32)(unsafe.Add(a, uint32(gE)))
	if gF == 0 {
		cj = mC
		goto M
	}
	mD = bc + mC - 1
	yW = int32(*(*uint8)(unsafe.Add(a, uint32(mD))))
	yX = yW | int32(base.Ui32(int32(255))>>(uint(8-gF)%32))
	*(*uint8)(unsafe.Add(a, uint32(mD))) = uint8(yX)
	yY = *(*int32)(unsafe.Add(a, uint32(gE)))
	cj = yY
	goto M
h3:
	yN = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(yN)))
	d2 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if uint32(s) < uint32(d2) {
		be = bd
		goto r
	}
	mw = 0
	if d2 == mw {
		d3 = mw
		goto b1
	}
	if d2 != 0 {
		goto il
	}
im:
	mx = *(*int32)(unsafe.Add(a, uint32(ci)))
	yP = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	my = yP & 7
	if my == 0 {
		d3 = mx
		goto b1
	}
	mz = bC + mx - 1
	yQ = int32(*(*uint8)(unsafe.Add(a, uint32(mz))))
	yR = yQ & (int32(-1) << (uint(my) % 32))
	*(*uint8)(unsafe.Add(a, uint32(mz))) = uint8(yR)
	yS = *(*int32)(unsafe.Add(a, uint32(ci)))
	d3 = yS
b1:
	mA = s - d3
	if mA != 0 {
		goto in
	}
io:
	yT = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(yT)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if uint32(s) < uint32(d5) {
		be = bd
		goto r
	}
	mB = 0
	if d5 == mB {
		cj = mB
		goto M
	}
	if d5 != 0 {
		goto ip
	}
iq:
	yV = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	gE = d4
	gF = yV & 7
	goto b0
h2:
	ch = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(ch)))
	if uint32(s) < uint32(dY) {
		be = bd
		goto r
	}
	mq = 0
	if dY == mq {
		dZ = mq
		goto b2
	}
	if dY != 0 {
		goto ir
	}
is:
	mr = *(*int32)(unsafe.Add(a, uint32(ch)))
	yH = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	ms = yH & 7
	if ms == 0 {
		dZ = mr
		goto b2
	}
	mt = bC + mr - 1
	yI = int32(*(*uint8)(unsafe.Add(a, uint32(mt))))
	yJ = yI & (int32(-1) << (uint(ms) % 32))
	*(*uint8)(unsafe.Add(a, uint32(mt))) = uint8(yJ)
	yK = *(*int32)(unsafe.Add(a, uint32(ch)))
	dZ = yK
b2:
	mu = s - dZ
	if mu != 0 {
		goto it
	}
iu:
	d0 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if uint32(s) < uint32(d1) {
		be = bd
		goto r
	}
	mv = 0
	if d1 == mv {
		cj = mv
		goto M
	}
	if d1 != 0 {
		goto iv
	}
iw:
	yM = *(*int32)(unsafe.Add(a, uint32(d0)+12))
	gE = d0
	gF = yM & 7
	goto b0
ir:
	yG = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	base.MemoryCopy(m, bC, yG, dY)
	goto is
it:
	base.MemoryFill(m, bC+dZ, int32(0), mu)
	goto iu
iv:
	yL = *(*int32)(unsafe.Add(a, uint32(d0)+8))
	base.MemoryCopy(m, bc, yL, d1)
	goto iw
il:
	yO = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	base.MemoryCopy(m, bC, yO, d2)
	goto im
in:
	base.MemoryFill(m, bC+d3, int32(0), mA)
	goto io
ip:
	yU = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	base.MemoryCopy(m, bc, yU, d5)
	goto iq
ij:
	base.MemoryFill(m, bc+cj, int32(255), mE)
	goto ik
h4:
	mF = -1
	goto h5
N:
	mU = s - cm
	if mU != 0 {
		goto ix
	}
iy:
	bg = 1
	goto s
b3:
	mS = *(*int32)(unsafe.Add(a, uint32(gG)))
	if gH == 0 {
		cm = mS
		goto N
	}
	mT = d7 + mS - 1
	zk = int32(*(*uint8)(unsafe.Add(a, uint32(mT))))
	zl = zk | int32(base.Ui32(int32(255))>>(uint(8-gH)%32))
	*(*uint8)(unsafe.Add(a, uint32(mT))) = uint8(zl)
	zm = *(*int32)(unsafe.Add(a, uint32(gG)))
	cm = zm
	goto N
h8:
	zb = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(zb)))
	ec = *(*int32)(unsafe.Add(a, uint32(cl)))
	if uint32(s) < uint32(ec) {
		bg = bf
		goto s
	}
	mM = 0
	if ec == mM {
		ed = mM
		goto b4
	}
	if ec != 0 {
		goto iz
	}
iA:
	mN = *(*int32)(unsafe.Add(a, uint32(cl)))
	zd = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	mO = zd & 7
	if mO == 0 {
		ed = mN
		goto b4
	}
	mP = bE + mN - 1
	ze = int32(*(*uint8)(unsafe.Add(a, uint32(mP))))
	zf = ze & (int32(-1) << (uint(mO) % 32))
	*(*uint8)(unsafe.Add(a, uint32(mP))) = uint8(zf)
	zg = *(*int32)(unsafe.Add(a, uint32(cl)))
	ed = zg
b4:
	mQ = s - ed
	if mQ != 0 {
		goto iB
	}
iC:
	zh = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(zh)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	if uint32(s) < uint32(ef) {
		bg = bf
		goto s
	}
	mR = 0
	if ef == mR {
		cm = mR
		goto N
	}
	if ef != 0 {
		goto iD
	}
iE:
	zj = *(*int32)(unsafe.Add(a, uint32(ee)+12))
	gG = ee
	gH = zj & 7
	goto b3
h7:
	ck = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if uint32(s) < uint32(d8) {
		bg = bf
		goto s
	}
	mG = 0
	if d8 == mG {
		d9 = mG
		goto b5
	}
	if d8 != 0 {
		goto iF
	}
iG:
	mH = *(*int32)(unsafe.Add(a, uint32(ck)))
	y5 = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	mI = y5 & 7
	if mI == 0 {
		d9 = mH
		goto b5
	}
	mJ = bE + mH - 1
	y6 = int32(*(*uint8)(unsafe.Add(a, uint32(mJ))))
	y7 = y6 & (int32(-1) << (uint(mI) % 32))
	*(*uint8)(unsafe.Add(a, uint32(mJ))) = uint8(y7)
	y8 = *(*int32)(unsafe.Add(a, uint32(ck)))
	d9 = y8
b5:
	mK = s - d9
	if mK != 0 {
		goto iH
	}
iI:
	ea = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	if uint32(s) < uint32(eb) {
		bg = bf
		goto s
	}
	mL = 0
	if eb == mL {
		cm = mL
		goto N
	}
	if eb != 0 {
		goto iJ
	}
iK:
	za = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	gG = ea
	gH = za & 7
	goto b3
iF:
	y4 = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	base.MemoryCopy(m, bE, y4, d8)
	goto iG
iH:
	base.MemoryFill(m, bE+d9, int32(0), mK)
	goto iI
iJ:
	y9 = *(*int32)(unsafe.Add(a, uint32(ea)+8))
	base.MemoryCopy(m, d7, y9, eb)
	goto iK
iz:
	zc = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	base.MemoryCopy(m, bE, zc, ec)
	goto iA
iB:
	base.MemoryFill(m, bE+ed, int32(0), mQ)
	goto iC
iD:
	zi = *(*int32)(unsafe.Add(a, uint32(ee)+8))
	base.MemoryCopy(m, d7, zi, ef)
	goto iE
ix:
	base.MemoryFill(m, d7+cm, int32(255), mU)
	goto iy
ia:
	gL = 1
	mY = mV - gL
	if mY != 0 {
		gJ = gJ + gL
		gK = gK + gL
		mV = mY
		goto h9
	}
	gM = gI
	goto bZ
ib:
	eg = 0
	if s == eg {
		gQ = eg
		goto b6
	}
	gN = bb + -16
	gO = bb + -48
	mZ = s
iL:
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(gN))))
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(gO))))
	if m0 == m1 {
		goto iM
	}
	gQ = m0 - m1
b6:
	if 0 < gQ {
		bF = eg
		goto A
	}
	m3 = 1
	m4 = cg + m3
	if aF == 0 {
		goto iN
	}
	zn = *(*int32)(unsafe.Add(a, uint32(aF)))
	m5 = zn
iO:
	if m5 <= m4 {
		bF = m3
		goto A
	}
	gD = bD
	cg = m4
	goto h1
iM:
	gP = 1
	m2 = mZ - gP
	if m2 != 0 {
		gN = gN + gP
		gO = gO + gP
		mZ = m2
		goto iL
	}
	gQ = eg
	goto b6
iN:
	m5 = -1
	goto iO
ic:
	m7 = -1
	goto id
hW:
	Fn16515(m, k)
	a = m.M
	zr = m.ExcPending
	if zr != 0 {
		goto a
	}
	R = j
	S = K
	T = 0
	goto e
hJ:
	na = -1
	goto hK
hL:
	nb = -1
	goto hM
hx:
	if gS == 0 {
		goto iP
	}
	zx = *(*int32)(unsafe.Add(a, uint32(gS)))
	nd = zx
iQ:
	if nd <= 0 {
		N = L
		O = bh
		P = 1
		Q = bG
		goto f
	}
	gT = 0
	co = gT
iR:
	gU = *(*int32)(unsafe.Add(a, uint32(cn)+172))
	eh = 0
	if gU == eh {
		bH = eh
		goto aO
	}
	if co < 0 {
		bH = eh
		goto aO
	}
	zy = *(*int32)(unsafe.Add(a, uint32(gU)))
	if zy <= co {
		bH = eh
		goto aO
	}
	zz = *(*int32)(unsafe.Add(a, uint32(gU)+4))
	zA = *(*int32)(unsafe.Add(a, uint32(zz+co<<2)))
	bH = zA
aO:
	zB = *(*int32)(unsafe.Add(a, uint32(bH)))
	zC = *(*int32)(unsafe.Add(a, uint32(zB)))
	if zC&-2 != 2 {
		N = L
		O = bh
		P = gT
		Q = bG
		goto f
	}
	zD = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	zE = *(*int32)(unsafe.Add(a, uint32(zD)))
	if zE != 0 {
		goto aP
	}
	zF = Fn16522(m, bh, bH)
	a = m.M
	zG = m.ExcPending
	if zG != 0 {
		goto a
	}
	if zF < 0 {
		goto aP
	}
	if L == 0 {
		N = L
		O = bh
		P = gT
		Q = bG
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(L)+104)) = cn
	*(*int32)(unsafe.Add(a, uint32(L)+96)) = nc
	*(*int32)(unsafe.Add(a, uint32(L)+100)) = 46
	zH = *(*int32)(unsafe.Add(a, uint32(L)+32))
	zI = m.T0[zH].(func(*base.Module, int32, int32) int32)(m, 0, L)
	a = m.M
	zJ = m.ExcPending
	if zJ != 0 {
		goto a
	}
	if zI != 0 {
		goto aP
	}
	Fn16515(m, bh)
	a = m.M
	zK = m.ExcPending
	if zK != 0 {
		goto a
	}
	R = L
	S = bG
	T = 0
	goto e
iP:
	nd = -1
	goto iQ
aP:
	ne = co + 1
	nf = *(*int32)(unsafe.Add(a, uint32(cn)+172))
	if nf == 0 {
		goto iS
	}
	zL = *(*int32)(unsafe.Add(a, uint32(nf)))
	ng = zL
iT:
	if ne < ng {
		co = ne
		goto iR
	}
	goto hy
iS:
	ng = -1
	goto iT
}
func Fn20515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, kw, k, o, kx, ky, kz, kA, kB, kC, fC, i, r, kD, kE, fD int32
	var fE, fF, dk, fG, kF, fH, fI, aO, kG, kH, d, kI, cd, fJ, kJ, kK int32
	var fK, kL, kM, kN, kO, kP, fL, fM, ce, kQ, dl, dm, dn, fN, kR, kS int32
	var fO, fP, kT, kU, kV, fQ, fR, fS, do, fT, kW, t, dp, fU, kX, kY int32
	var fV, kZ, k0, k1, k2, dq, k3, fW, fX, k4, Q, k5, k6, k7, fY, k8 int32
	var k9, fZ, la, lb, L, O, lc, ld, le, lf, lg, f0, lh, li, lj, lk int32
	var ll, f1, lm, N, ln, lo, lp, f2, aH, f3, dr, lq, lr, ls, lt, lu int32
	var u, lv, lw, lx, ly, f4, cf, cg, lz, lA, lB, lC, lD, lE, lF, lG int32
	var f5, lH, lI, lJ, aE, ds, lK, lL, lM, f6, f7, f8, dt, f9, lN, ga int32
	var gb, lO, v, lP, lQ, lR, lS, lT, gc, gd, lU, ge, lV, lW, lX, gf int32
	var gg, bq, gh, lY, aP, gi, gj, lZ, gk, gl, l6, aQ, l7, a4, du, l8 int32
	var gm, dv, l9, ma, br, dw, mb, dx, mc, md, bs, me, mf, gn, mg, mh int32
	var gp, gq, dy, gr, gs, mi, gt, dz, gu, dA, gv, gw, mj, gx, ch, gy int32
	var dB, dC, dD, gz, mk, ml, gA, gB, gC, dE, mm, mn, mo, bt, dF, mp int32
	var dG, mq, mr, aI, dH, ms, dI, mt, gD, gE, mu, mv, mw, gF, mx, gG int32
	var bu, gH, gI, gJ, my, dJ, ci, mz, mA, gK, mB, mC, mD, mE, gL, mF int32
	var mG, gM, gN, gO, mH, mI, mJ, mK, mL, gP, mM, dK, gQ, gR, mN, bv int32
	var g, mO, mP, P, mQ, mR, gS, mS, gT, gU, mT, aR, R, mU, mV, gV int32
	var mW, gW, gX, mX, aB, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, m8 int32
	var m9, gY, cj, na, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, nl, nm int32
	var nn, no, gZ, np, nq, nr, ns, nt, nu, nv, dL, nw, nx, ny, g0, nz int32
	var nA, nB, nC, nD, nE, g1, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO int32
	var nP, nQ, nR, dM, g2, a5, g3, g4, ck, nS, nT, g5, a6, nU, nV, nW int32
	var nX, nY, nZ, n0, n1, g6, n2, n3, g7, n4, n5, dN, n6, bw, g8, cl int32
	var dO, g9, ha, n7, n8, n9, oa, hb, dP, ob, oc, od, oe, dQ, of, og int32
	var hc, oh, oi, hd, oj, ok, ol, om, on, oo, op, he, oq, or, os, ot int32
	var hf, ou, ov, ow, ox, hg, dR, oy, dS, oz, oA, oB, hh, oC, oD, oE int32
	var oF, oG, oH, hi, oI, oJ, Y, Z, aa, ab, aj, ac, ak, al, am, an int32
	var ad, ao, ap, ae, af, aq, ar, as, ag, at, au, av, aw, ax, ay, c int32
	var K, w, p, bx, H, by, cm, l, y, cn, e, z, a7, co, I, cp int32
	var a8, bz, a9, bA, hj, oK, hk, hl, ba, hm, hn, oL, bb, ho, dT, oM int32
	var hp, dU, dV, aS, oN, hq, hr, aT, hs, ht, hu, aF, cq, hv, hw, hx int32
	var dW, oO, hy, hz, cr, oP, hA, hB, hC, hD, oQ, oR, dX, dY, dZ, hE int32
	var oS, oT, hF, hG, hH, hI, cs, hJ, oU, oV, d0, d1, d2, hK, oW, oX int32
	var hL, hM, aU, ct, d3, hN, oY, oZ, cu, d4, hO, o0, o1, cv, d5, hP int32
	var o2, o3, hQ, o4, o5, o6, hR, o7, o8, hS, o9, hT, pa, pb, hU, d6 int32
	var d7, d8, hV, pc, pd, cw, V, cx, bB, cy, pe, pf, pg, d9, ph, bC int32
	var pi, pj, cz, pk, pl, hW, hX, pm, pn, hY, cA, ea, hZ, po, pp, pq int32
	var h0, pr, ps, pt, pu, pv, pw, px, py, pz, pA, h1, pB, pC, aV, aW int32
	var aX, aG, aJ, h2, pD, pE, pF, pG, pH, pI, pJ, cB, h3, pK, h4, h5 int32
	var pL, cC, pM, h6, cD, pN, pO, eb, pP, bD, h7, pQ, h8, pR, pS, h9 int32
	var ec, pT, ia, ib, cE, aY, ed, pU, ic, id, ie, ig, ih, pV, ii, ij int32
	var ik, il, im, pW, bE, bF, pX, pY, pZ, in, p0, p1, p2, p3, p4, p5 int32
	var p6, p7, p8, p9, qa, qb, io, ee, qc, ef, qd, qe, qf, qg, ip, iq int32
	var ir, is, it, iu, iv, bG, bH, bI, bJ, aC, bK, bL, bM, iw, aK, qh int32
	var eg, ix, iy, qi, iz, iA, iB, cF, bc, iC, iD, bd, iE, iF, qj, cG int32
	var cH, qk, ql, qm, eh, ei, iG, iH, ej, iI, iJ, qn, iK, iL, cI, iM int32
	var qo, iN, qp, cJ, be, qq, qr, qs, qt, qu, ek, qv, qw, bf, iO, aZ int32
	var qx, bN, qy, el, iP, iQ, cK, iR, iS, iT, iU, iV, qz, iW, qA, iX int32
	var qB, iY, qC, cL, iZ, em, i0, i1, i2, i3, qD, qE, qF, i4, en, eo int32
	var i5, bg, qG, qH, qI, qJ, ep, cM, qK, cN, i6, cO, i7, qL, i8, i9 int32
	var ja, jb, qM, cP, jc, qN, bh, aL, cQ, cR, eq, bO, aM, cS, er, es int32
	var cT, et, eu, cU, cV, cW, cX, ev, cY, ew, ex, ey, ez, eA, eB, cZ int32
	var eC, eD, eE, eF, eG, qO, jd, qP, n, je, az, c0, jf, eH, qQ, qR int32
	var qS, qT, qU, eI, c1, jg, qV, qW, jh, qX, qY, ji, qZ, q0, jj, aA int32
	var q1, jk, q2, jl, jm, q3, q4, q5, c2, bP, q6, q7, q8, jn, q9, eJ int32
	var ra, eK, eL, jo, rb, rc, rd, jp, jq, bQ, re, rf, jr, rg, js, rh int32
	var ri, rj, jt, rk, rl, rm, ju, c3, eM, eN, eO, eP, eQ, eR, jv, eS int32
	var eT, eU, eV, eW, eX, eY, jw, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int32
	var e8, e9, fa, fb, fc, fd, jx, h, c4, aN, bi, bj, bR, j, a0, bk int32
	var f, aD, bS, S, bl, bT, c5, T, c6, bm, jy, bn, jz, a1, c7, bo int32
	var jA, fe, jB, rn, ro, rp, rq, jC, rr, rs, rt, c8, c9, jD, jE, jF int32
	var jG, jH, s, da, ff, fg, a2, ru, rv, rw, rx, db, fh, bU, ry, rz int32
	var bV, fi, rA, fj, rB, rC, bW, rD, fk, jI, bX, fl, rE, fm, rF, rG int32
	var bY, rH, bZ, fn, rI, fo, rJ, rK, b0, rL, bp, dc, rM, rN, rO, rP int32
	var jJ, jK, rQ, rR, jL, rS, rT, ah, ai, jM, jN, jO, jP, jQ, rU, b1 int32
	var jR, b2, jS, rV, jT, jU, rW, jV, jW, jX, U, rX, rY, rZ, r0, r1 int32
	var r2, r3, r4, r5, r6, r7, r8, r9, sa, jY, sb, sc, fp, fq, sd, se int32
	var sf, sg, sh, si, sj, sk, fr, fs, sl, sm, sn, so, sp, sq, sr, jZ int32
	var ss, j0, st, su, sv, sw, sx, sy, sz, sA, sB, sC, sD, sE, sF, sG int32
	var sH, j1, sI, sJ, sK, sL, sM, j2, sN, j3, sO, sP, sQ, sR, sS, dd int32
	var sT, sU, sV, sW, ft, j4, de, sX, j5, fu, sY, sZ, s0, s1, j6, s2 int32
	var j7, j8, fv, s3, s4, fw, j9, ka, s5, s6, fx, s7, s8, s9, kb, ta int32
	var tb, tc, kc, td, te, tf, tg, th, ti, tj, tk, tl, kd, tm, tn, to int32
	var tp, tq, tr, ts, ke, a3, b3, b4, b5, b6, b7, df, b8, b9, ca, cb int32
	var cc, tt, tu, tv, tw, tx, ty, kf, kg, kh, ki, kj, kk, kl, km, J int32
	var A, B, C, D, E, F, x, G, tz, kn, ko, kp, kq, kr, ks, fy int32
	var kt, tA, dg, dh, di, W, X, fz, q, tB, tC, tD, tE, tF, tG, tH int32
	var tI, tJ, tK, tL, tM, tN, tO, tP, tQ, tR, tS, tT, tU, tV, tW, tX int32
	var tY, tZ, t0, t1, t2, t3, t4, t5, t6, t7, t8, t9, ua, ub int32
	var fA, ku, kv, dj, fB int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lq, mU, nx, nz, nB, nG, nI, nK, nV, nZ, ob, od, of, oh, ok, oq
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = os, oC, oI, po, pX, p1, p3, p5, qv, rk, rs, rv, ry, rM, rO, rS
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = rX, rZ, r5, sb, se, so, sq, sv, sC, sJ, sL, sO, sR, s0, tb, tg
	_, _, _, _, _ = tm, tP, tR, t6, t8
	b = 0
	kw = m.G0
	k = kw - 192
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+188)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+184)) = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	kx = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if kx != 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(k)+160)) = 0
	if l2 != 0 {
		goto aN
	}
	fC = b
aO:
	i = 0
	r = fC
S:
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	if kD&1 != 0 {
		goto aP
	}
	fI = l1 + 52
aQ:
	aO = 0
	kG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	kH = *(*int32)(unsafe.Add(a, uint32(fI)))
	d = Fn20112(m, l0, aO, kG, kH)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cd == 0 {
		goto T
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	kJ = *(*int32)(unsafe.Add(a, uint32(fJ)+528))
	if kJ == 0 {
		goto aR
	}
aS:
	Fn19920(m, fJ, cd)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
T:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = d
	kM = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+21)))
	kN = kM | 1024
	*(*uint16)(unsafe.Add(a, uint32(l1)+21)) = uint16(kN)
	if d == 0 {
		goto aT
	}
	kO = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = kO + 1
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+21)))
	if kP&2 == 0 {
		goto U
	}
	fL = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	fM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fM != 0 {
		goto aU
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(k)+100)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+96)) = fL
	Fn19984(m, l0, 8569922, k+96)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	kU = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	kV = kU | 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(kV)
	J = l1
	A = i
	B = l3
	C = l5
	D = aO
	E = 0
	F = k
	x = o
	G = r
c:
	Fn20386(m, x, J)
	a = m.M
	tz = m.ExcPending
	if tz != 0 {
		goto a
	}
	if G == 0 {
		dg = A
		dh = B
		di = C
		W = D
		X = E
		fz = F
		q = x
		goto V
	}
	kn = A
	ko = B
	kp = C
	kq = D
	kr = E
	ks = F
	fy = x
	kt = G
aW:
	Fn20133(m, fy, kt)
	a = m.M
	tA = m.ExcPending
	if tA != 0 {
		goto a
	}
	dg = kn
	dh = ko
	di = kp
	W = kq
	X = kr
	fz = ks
	q = fy
V:
	if di != 0 {
		goto aX
	}
aY:
	if dg != 0 {
		goto aZ
	}
a0:
	if dh == 0 {
		goto f
	}
	Fn19925(m, q, dh)
	a = m.M
	tD = m.ExcPending
	if tD != 0 {
		goto a
	}
	if X == 0 {
		goto f
	}
	if q == 0 {
		goto W
	}
	tE = *(*int32)(unsafe.Add(a, uint32(q)+356))
	if uint32(tE) <= uint32(X) {
		goto X
	}
	tF = *(*int32)(unsafe.Add(a, uint32(q)+348))
	if uint32(tF) <= uint32(X) {
		goto a1
	}
	tH = *(*int32)(unsafe.Add(a, uint32(q)+352))
	if uint32(X) < uint32(tH) {
		goto X
	}
	tI = *(*int32)(unsafe.Add(a, uint32(q)+336))
	*(*int32)(unsafe.Add(a, uint32(X))) = tI
	*(*int32)(unsafe.Add(a, uint32(q)+336)) = X
f:
	if W == 0 {
		goto j
	}
	tV = *(*int32)(unsafe.Add(a, uint32(q)+356))
	if uint32(tV) <= uint32(W) {
		goto Y
	}
	tW = *(*int32)(unsafe.Add(a, uint32(q)+348))
	if uint32(tW) <= uint32(W) {
		goto a2
	}
	tY = *(*int32)(unsafe.Add(a, uint32(q)+352))
	if uint32(W) < uint32(tY) {
		goto Y
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(q)+336))
	*(*int32)(unsafe.Add(a, uint32(W))) = tZ
	*(*int32)(unsafe.Add(a, uint32(q)+336)) = W
j:
	m.G0 = fz + 192
	return
aM:
	Fn20386(m, o, l1)
	a = m.M
	ky = m.ExcPending
	if ky == 0 {
		dg = l2
		dh = l3
		di = l5
		W = b
		X = b
		fz = k
		q = o
		goto V
	}
a:
	return
aN:
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+5)))
	if kz&2 == 0 {
		i = l2
		r = b
		goto S
	}
	kA = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if kA != 0 {
		i = l2
		r = b
		goto S
	}
	kB = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = 0
	Fn20387(m, o, l2, 1)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	fC = kB
	goto aO
aP:
	kE = *(*int32)(unsafe.Add(a, uint32(l0)))
	fD = *(*int32)(unsafe.Add(a, uint32(kE)+16))
	fE = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if fE == 0 {
		goto a3
	}
	fF = -1
	dk = fD + 12
a4:
	fG = fF + 1
	kF = *(*int32)(unsafe.Add(a, uint32(dk)))
	if kF != fE {
		fF = fG
		dk = dk + 16
		goto a4
	}
	fH = fG
a5:
	fI = fD + fH<<4
	goto aQ
a3:
	fH = -32768
	goto a5
aR:
	kK = *(*int32)(unsafe.Add(a, uint32(cd)+24))
	fK = kK - 1
	*(*int32)(unsafe.Add(a, uint32(cd)+24)) = fK
	if fK != 0 {
		goto T
	}
	goto aS
aT:
	J = l1
	A = i
	B = l3
	C = l5
	D = aO
	E = 0
	F = k
	x = o
	G = r
	goto c
U:
	fQ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	fR = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if fR == 0 {
		goto a6
	}
	fS = -1
	do = fQ + 12
a7:
	fT = fS + 1
	kW = *(*int32)(unsafe.Add(a, uint32(do)))
	if kW != fR {
		fS = fT
		do = do + 16
		goto a7
	}
	t = fT
a8:
	dp = *(*int32)(unsafe.Add(a, uint32(l0)))
	fU = *(*int32)(unsafe.Add(a, uint32(dp)+364))
	if fU == 0 {
		goto k
	}
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+181)))
	if kX != 0 {
		goto k
	}
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if kY != 0 {
		goto k
	}
	fV = 0
	kZ = *(*int32)(unsafe.Add(a, uint32(dp)+368))
	k0 = *(*int32)(unsafe.Add(a, uint32(d)))
	k1 = *(*int32)(unsafe.Add(a, uint32(fQ+t<<4)))
	k2 = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	dq = m.T0[fU].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, kZ, 18, k0, fV, k1, k2)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	if dq == 1 {
		goto a9
	}
	if dq&-3 == 0 {
		goto ba
	}
	fW = 1
	fX = 8652067
bb:
	Fn19984(m, l0, fX, 0)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = fW
	J = l1
	A = i
	B = l3
	C = l5
	D = aO
	E = fV
	F = k
	x = o
	G = r
	goto c
aU:
	ce = fM
bc:
	kQ = *(*int32)(unsafe.Add(a, uint32(ce)))
	dl = fL
	dm = kQ
bd:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	if dn == fN {
		goto be
	}
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+uint32(_consts[44]))))
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(fN)+uint32(_consts[44]))))
	if kR != kS {
		goto bf
	}
bg:
	fO = 1
	dl = dl + fO
	dm = dm + fO
	goto bd
bf:
	fP = *(*int32)(unsafe.Add(a, uint32(ce)+20))
	if fP != 0 {
		ce = fP
		goto bc
	}
	goto aV
be:
	if dn != 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = ce
	goto U
a6:
	t = -32768
	goto a8
Z:
	km = 0
	J = kf
	A = kg
	B = kh
	C = ki
	D = km
	E = km
	F = kj
	x = kk
	G = kl
	goto c
k:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+28))
	k5 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if k5 == 0 {
		goto bh
	}
bi:
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if k9&1 == 0 {
		goto bj
	}
aa:
	fZ = 0
	*(*int32)(unsafe.Add(a, uint32(k)+152)) = fZ
	L = fZ
bk:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	if O != 1 {
		goto bl
	}
bm:
	ld = Fn20577(m, l0, d)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	if ld == 0 {
		goto ab
	}
	J = l1
	A = i
	B = l3
	C = l5
	D = aO
	E = 0
	F = k
	x = o
	G = r
	goto c
ba:
	if dq != 0 {
		kf = l1
		kg = i
		kh = l3
		ki = l5
		kj = k
		kk = o
		kl = r
		goto Z
	}
	goto k
a9:
	fW = 23
	fX = 8894810
	goto bb
bj:
	la = Fn20640(m, l0, d, 128, 0, k+152)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	L = la
	goto bk
bh:
	k6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+16))
	fY = *(*int32)(unsafe.Add(a, uint32(k7)+28))
	if fY == 0 {
		goto aa
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(fY)+48))
	if k8 == 0 {
		goto aa
	}
	goto bi
ab:
	lf = Fn20642(m, l0, d, L)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	if lf != 0 {
		goto bn
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f0 == 0 {
		goto bo
	}
	N = f0
bp:
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if ln == 0 {
		goto bq
	}
br:
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if f2 != 0 {
		goto bs
	}
	aH = l0
bt:
	f3 = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	dr = int32(1) << (uint(t) % 32)
	if f3&dr != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+92)) = int32(int64(dr) | int64(f3))
	if t != 1 {
		goto ac
	}
	lq = Fn20002(m, aH)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
ac:
	ls = *(*int32)(unsafe.Add(a, uint32(aH)+88))
	*(*int32)(unsafe.Add(a, uint32(aH)+88)) = int32(int64(ls) | int64(dr))
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+20)))
	lu = lt | base.B2i32(i|L != 0)
	*(*uint8)(unsafe.Add(a, uint32(aH)+20)) = uint8(lu)
	if l3 != 0 {
		c = l0
		K = l1
		w = i
		p = l3
		bx = l4
		H = l5
		by = t
		cm = Q
		l = d
		y = N
		cn = b
		e = k
		z = o
		a7 = L
		co = b
		I = r
		cp = b
		a8 = b
		bz = b
		a9 = O
		bA = b
		goto u
	}
	if i == 0 {
		c = l0
		K = l1
		w = i
		p = l3
		bx = l4
		H = l5
		by = t
		cm = Q
		l = d
		y = N
		cn = b
		e = k
		z = o
		a7 = L
		co = b
		I = r
		cp = b
		a8 = b
		bz = b
		a9 = O
		bA = b
		goto u
	}
	if L != 0 {
		c = l0
		K = l1
		w = i
		p = l3
		bx = l4
		H = l5
		by = t
		cm = Q
		l = d
		y = N
		cn = b
		e = k
		z = o
		a7 = L
		co = b
		I = r
		cp = b
		a8 = b
		bz = b
		a9 = O
		bA = b
		goto u
	}
	u = 0
	lv = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if lv != 0 {
		goto b
	}
	lw = *(*int32)(unsafe.Add(a, uint32(i)+56))
	if lw != 0 {
		goto b
	}
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	if lx == 1 {
		goto b
	}
	if l4 != 11 {
		cf = l4
		goto ad
	}
	ly = int32(*(*int16)(unsafe.Add(a, uint32(d)+32)))
	if 0 <= ly {
		goto bu
	}
bv:
	cf = 2
ad:
	cg = *(*int32)(unsafe.Add(a, uint32(i)+24))
	lz = *(*int32)(unsafe.Add(a, uint32(cg)))
	if lz != 1 {
		goto b
	}
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+21)))
	if lA&4 != 0 {
		goto b
	}
	lB = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if lB != 0 {
		goto b
	}
	lC = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if lC != 0 {
		goto b
	}
	lD = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if lD != 0 {
		goto b
	}
	lE = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if lE != 0 {
		goto b
	}
	lF = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if lF != 0 {
		goto b
	}
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if lG&1 != 0 {
		goto b
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	lH = *(*int32)(unsafe.Add(a, uint32(f5)))
	if lH != 1 {
		goto b
	}
	lI = *(*int32)(unsafe.Add(a, uint32(f5)+8))
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(lI))))
	if lJ != 180 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	ds = cg + 8
	lK = *(*int32)(unsafe.Add(a, uint32(ds)))
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(ds)+15)))
	if lL&1 != 0 {
		goto bw
	}
	gb = cg + 52
bx:
	lO = *(*int32)(unsafe.Add(a, uint32(gb)))
	v = Fn20112(m, l0, 0, lK, lO)
	a = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	if v == 0 {
		goto b
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(v)+20))
	lR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if lQ == lR {
		goto by
	}
bz:
	gc = *(*int32)(unsafe.Add(a, uint32(v)+28))
	gd = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if (gc^gd)&128 != 0 {
		goto b
	}
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(v)+43)))
	if lU != 0 {
		goto b
	}
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(d)+34)))
	lV = int32(*(*uint16)(unsafe.Add(a, uint32(v)+34)))
	if ge != lV {
		goto b
	}
	lW = int32(*(*uint16)(unsafe.Add(a, uint32(d)+32)))
	lX = int32(*(*uint16)(unsafe.Add(a, uint32(v)+32)))
	if lW != lX {
		goto b
	}
	gf = 65536
	if gc&gf != 0 {
		goto bA
	}
	gg = gd & gf
bB:
	if gg != 0 {
		goto b
	}
	if 0 < base.I32_extend16_s(ge) {
		goto bC
	}
bD:
	gG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gG == 0 {
		goto bE
	}
	bu = gG
	gH = 0
bF:
	gI = 0
	gJ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if gJ == gI {
		Y = l0
		Z = l1
		aa = i
		ab = l3
		aj = l4
		ac = l5
		ak = t
		al = Q
		am = d
		an = u
		ad = N
		ao = b
		ap = u
		ae = k
		af = o
		aq = L
		ar = b
		as = b
		ag = r
		at = b
		au = b
		av = b
		aw = O
		ax = b
		ay = gI
		goto e
	}
	my = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+54)))
	if my != 0 {
		goto bG
	}
	dJ = gH
bH:
	ci = gJ
bI:
	mz = Fn20849(m, bu, ci)
	a = m.M
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	if mz != 0 {
		goto bJ
	}
	gK = *(*int32)(unsafe.Add(a, uint32(ci)+20))
	if gK != 0 {
		ci = gK
		goto bI
	}
	Y = l0
	Z = l1
	aa = i
	ab = l3
	aj = l4
	ac = l5
	ak = t
	al = Q
	am = d
	an = u
	ad = N
	ao = b
	ap = u
	ae = k
	af = o
	aq = L
	ar = b
	as = b
	ag = r
	at = b
	au = b
	av = b
	aw = O
	ax = b
	ay = 0
e:
	if ay != 0 {
		a3 = Y
		b3 = Z
		b4 = aa
		b5 = ab
		b6 = ac
		b7 = an
		df = ad
		b8 = ap
		b9 = ae
		ca = af
		cb = ar
		cc = ag
		goto l
	}
	c = Y
	K = Z
	w = aa
	p = ab
	bx = aj
	H = ac
	by = ak
	cm = al
	l = am
	y = ad
	cn = ao
	e = ae
	z = af
	a7 = aq
	co = as
	I = ag
	cp = at
	a8 = au
	bz = av
	a9 = aw
	bA = ax
u:
	hj = Fn20665(m, c, by, l)
	a = m.M
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	hk = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hl = 1
	ba = hk + hl
	hm = int32(*(*int16)(unsafe.Add(a, uint32(l)+34)))
	hn = ba + hm
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hn
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(l)+43)))
	if oL == hl {
		goto bK
	}
	bb = ba
bL:
	ho = K + 8
	dT = cm & 128
	oM = int32(*(*uint16)(unsafe.Add(a, uint32(l)+28)))
	hp = 0
	dU = base.B2i32(oM&1088 == hp)
	dV = -1
	if p == hp {
		goto bM
	}
	ku = base.I64_extend_i32_s(hm) << 2
	aS = Fn19943(m, z, ku&4294967292)
	a = m.M
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	if aS == 0 {
		kf = K
		kg = w
		kh = p
		ki = H
		kj = e
		kk = z
		kl = I
		goto Z
	}
	hq = base.I32_wrap_i64(ku)
	if hq != 0 {
		goto bN
	}
bO:
	hr = *(*int32)(unsafe.Add(a, uint32(p)))
	if hr <= 0 {
		cw = dV
		V = aS
		cx = dU
		goto v
	}
	aT = cn
	hs = dV
	ht = dU
	hu = hr
bP:
	aF = *(*int32)(unsafe.Add(a, uint32(p+4+aT<<2)))
	cq = 0
	if aF == cq {
		cr = cq
		goto ae
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if hv == 0 {
		cr = cq
		goto ae
	}
	hw = hv
	hx = cq
	dW = aF + 1
bQ:
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(hw&255)+uint32(_consts[44]))))
	hy = oO + hx
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	if hz != 0 {
		hw = hz
		hx = hy
		dW = dW + 1
		goto bQ
	}
	cr = hy
ae:
	oP = int32(*(*uint16)(unsafe.Add(a, uint32(l)+34)))
	hA = cr & 255
	hB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(l+cr&15)+64)))
	hD = hB + hC*12
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(hD)+7)))
	if hA != oQ {
		goto af
	}
	oR = *(*int32)(unsafe.Add(a, uint32(hD)))
	dX = oR
	dY = aF
bR:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	if dZ == hE {
		goto bS
	}
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(dZ)+uint32(_consts[44]))))
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(hE)+uint32(_consts[44]))))
	if oS != oT {
		goto af
	}
bT:
	hF = 1
	dX = dX + hF
	dY = dY + hF
	goto bR
bl:
	lc = int32(*(*int16)(unsafe.Add(a, uint32(d)+34)))
	if 0 < lc {
		goto ab
	}
	goto bm
bn:
	J = l1
	A = i
	B = l3
	C = l5
	D = aO
	E = 0
	F = k
	x = o
	G = r
	goto c
bo:
	lh = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if lh != 0 {
		goto ag
	}
	li = *(*int32)(unsafe.Add(a, uint32(l0)))
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(li)+80)))
	if lj&8 != 0 {
		goto ag
	}
	lk = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	ll = lk | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(ll)
ag:
	f1 = Fn20115(m, l0)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	if f1 == 0 {
		J = l1
		A = i
		B = l3
		C = l5
		D = aO
		E = 0
		F = k
		x = o
		G = r
		goto c
	}
	N = f1
	goto bp
bq:
	lo = int32(*(*uint16)(unsafe.Add(a, uint32(N)+152)))
	lp = lo | 16
	*(*uint16)(unsafe.Add(a, uint32(N)+152)) = uint16(lp)
	goto br
bs:
	aH = f2
	goto bt
bU:
	Fn20386(m, z, K)
	a = m.M
	ty = m.ExcPending
	if ty != 0 {
		goto a
	}
	kn = w
	ko = p
	kp = H
	kq = 0
	kr = V
	ks = e
	fy = z
	kt = I
	goto aW
l:
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+18)))
	if tt != 0 {
		goto w
	}
	tu = *(*int32)(unsafe.Add(a, uint32(a3)+124))
	if tu != 0 {
		goto w
	}
	tv = *(*int32)(unsafe.Add(a, uint32(a3)+116))
	if tv == 0 {
		goto w
	}
	Fn20650(m, a3)
	a = m.M
	tw = m.ExcPending
	if tw != 0 {
		goto a
	}
w:
	if cb == 0 {
		J = b3
		A = b4
		B = b5
		C = b6
		D = b7
		E = b8
		F = b9
		x = ca
		G = cc
		goto c
	}
	Fn20651(m, df, cb, 8904020)
	a = m.M
	tx = m.ExcPending
	if tx != 0 {
		goto a
	}
	J = b3
	A = b4
	B = b5
	C = b6
	D = b7
	E = b8
	F = b9
	x = ca
	G = cc
	goto c
b:
	Y = l0
	Z = l1
	aa = i
	ab = l3
	aj = l4
	ac = l5
	ak = t
	al = Q
	am = d
	an = u
	ad = N
	ao = b
	ap = u
	ae = k
	af = o
	aq = L
	ar = b
	as = b
	ag = r
	at = b
	au = b
	av = b
	aw = O
	ax = b
	ay = 0
	goto e
bu:
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+42)))
	if f4 != 11 {
		cf = f4
		goto ad
	}
	goto bv
bw:
	lM = *(*int32)(unsafe.Add(a, uint32(l0)))
	f6 = *(*int32)(unsafe.Add(a, uint32(lM)+16))
	f7 = *(*int32)(unsafe.Add(a, uint32(ds)+44))
	if f7 == 0 {
		goto bV
	}
	f8 = -1
	dt = f6 + 12
bW:
	f9 = f8 + 1
	lN = *(*int32)(unsafe.Add(a, uint32(dt)))
	if lN != f7 {
		f8 = f9
		dt = dt + 16
		goto bW
	}
	ga = f9
bX:
	gb = f6 + ga<<4
	goto bx
bV:
	ga = -32768
	goto bX
by:
	lS = *(*int32)(unsafe.Add(a, uint32(v)+60))
	lT = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if lS == lT {
		goto b
	}
	goto bz
bA:
	gg = 0
	goto bB
bC:
	bq = 0
	gh = b
bY:
	lY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aP = lY + bq
	gi = 10
	gj = aP + gi
	lZ = int32(*(*uint16)(unsafe.Add(a, uint32(gj))))
	gk = 96
	gl = lZ & gk
	l6 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aQ = l6 + bq
	l7 = int32(*(*uint16)(unsafe.Add(a, uint32(aQ+gi))))
	if gl != l7&gk {
		Y = l0
		Z = l1
		aa = i
		ab = l3
		aj = l4
		ac = l5
		ak = t
		al = Q
		am = d
		an = u
		ad = N
		ao = b
		ap = u
		ae = k
		af = o
		aq = L
		ar = b
		as = b
		ag = r
		at = b
		au = b
		av = b
		aw = O
		ax = b
		ay = 0
		goto e
	}
	if gl != 0 {
		goto bZ
	}
b0:
	gn = 5
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(aP+gn))))
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+gn))))
	if mg != mh {
		Y = l0
		Z = l1
		aa = i
		ab = l3
		aj = l4
		ac = l5
		ak = t
		al = Q
		am = d
		an = u
		ad = N
		ao = b
		ap = u
		ae = k
		af = o
		aq = L
		ar = b
		as = b
		ag = r
		at = b
		au = b
		av = b
		aw = O
		ax = b
		ay = 0
		goto e
	}
	gp = 0
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(aP)+10)))
	if gq&512 != 0 {
		goto b1
	}
	dz = gp
b2:
	gu = int32(*(*uint16)(unsafe.Add(a, uint32(aQ)+10)))
	if gu&512 != 0 {
		goto b3
	}
	ch = 0
b4:
	if dz == 0 {
		goto b5
	}
	if ch == 0 {
		goto b6
	}
	dB = dz
	dC = ch
b7:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	if dD == gz {
		goto b8
	}
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(dD)+uint32(_consts[44]))))
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(gz)+uint32(_consts[44]))))
	gA = mk - ml
	if gA != 0 {
		gC = gA
		goto ah
	}
b9:
	gB = 1
	dB = dB + gB
	dC = dC + gB
	goto b7
bZ:
	a4 = 0
	du = int32(*(*uint16)(unsafe.Add(a, uint32(aQ+8))))
	if du == a4 {
		br = a4
		goto m
	}
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+43)))
	if l8 != 0 {
		br = 0
		goto m
	}
	gm = 0
	dv = *(*int32)(unsafe.Add(a, uint32(v)+52))
	if dv == gm {
		br = gm
		goto m
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(dv)))
	if l9 < du {
		br = 0
		goto m
	}
	ma = *(*int32)(unsafe.Add(a, uint32(dv+du<<4-8)))
	br = ma
m:
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(aP+8))))
	if dw == 0 {
		bs = a4
		goto n
	}
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	if mb != 0 {
		bs = a4
		goto n
	}
	dx = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if dx == 0 {
		bs = a4
		goto n
	}
	mc = *(*int32)(unsafe.Add(a, uint32(dx)))
	if mc < dw {
		bs = a4
		goto n
	}
	md = *(*int32)(unsafe.Add(a, uint32(dx+dw<<4-8)))
	bs = md
n:
	me = Fn20718(m, 0, br, bs, -1)
	a = m.M
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	if me != 0 {
		goto b
	}
	goto b0
b1:
	dy = *(*int32)(unsafe.Add(a, uint32(aP)))
	gr = Fn28022(m, dy)
	a = m.M
	if gq&4 != 0 {
		goto ca
	}
	gt = dy + gr
cb:
	dz = gt + 1
	goto b2
ca:
	gs = dy + gr + 1
	mi = Fn28022(m, gs)
	a = m.M
	gt = mi + gs
	goto cb
b3:
	dA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	gv = Fn28022(m, dA)
	a = m.M
	if gu&4 != 0 {
		goto cc
	}
	gx = dA + gv
cd:
	ch = gx + 1
	goto b4
cc:
	gw = dA + gv + 1
	mj = Fn28022(m, gw)
	a = m.M
	gx = mj + gw
	goto cd
x:
	if dE != 0 {
		Y = l0
		Z = l1
		aa = i
		ab = l3
		aj = l4
		ac = l5
		ak = t
		al = Q
		am = d
		an = u
		ad = N
		ao = b
		ap = u
		ae = k
		af = o
		aq = L
		ar = b
		as = b
		ag = r
		at = b
		au = b
		av = b
		aw = O
		ax = b
		ay = gp
		goto e
	}
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(aP+4))))
	if mm&15 == 0 {
		goto ai
	}
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+4))))
	if mn&15 != 0 {
		goto ai
	}
	Y = l0
	Z = l1
	aa = i
	ab = l3
	aj = l4
	ac = l5
	ak = t
	al = Q
	am = d
	an = u
	ad = N
	ao = b
	ap = u
	ae = k
	af = o
	aq = L
	ar = b
	as = b
	ag = r
	at = b
	au = b
	av = b
	aw = O
	ax = b
	ay = 0
	goto e
ah:
	dE = gC
	goto x
b5:
	if ch != 0 {
		goto ce
	}
	gy = 0
cf:
	gC = gy
	goto ah
ce:
	gy = -1
	goto cf
b6:
	dE = 1
	goto x
b8:
	if dD != 0 {
		goto b9
	}
	dE = 0
	goto x
ai:
	if bq == 0 {
		goto o
	}
	mo = int32(*(*uint16)(unsafe.Add(a, uint32(gj))))
	if mo&96 != 0 {
		goto o
	}
	bt = 0
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(aP+8))))
	if dF == bt {
		aI = bt
		goto p
	}
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	if mp != 0 {
		aI = bt
		goto p
	}
	dG = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if dG == 0 {
		aI = bt
		goto p
	}
	mq = *(*int32)(unsafe.Add(a, uint32(dG)))
	if mq < dF {
		aI = bt
		goto p
	}
	mr = *(*int32)(unsafe.Add(a, uint32(dG+dF<<4-8)))
	aI = mr
p:
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(aQ+8))))
	if dH == 0 {
		goto y
	}
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(v)+43)))
	if ms != 0 {
		goto y
	}
	dI = *(*int32)(unsafe.Add(a, uint32(v)+52))
	if dI == 0 {
		goto y
	}
	mt = *(*int32)(unsafe.Add(a, uint32(dI)))
	if dH <= mt {
		goto cg
	}
y:
	if aI != 0 {
		Y = l0
		Z = l1
		aa = i
		ab = l3
		aj = l4
		ac = l5
		ak = t
		al = Q
		am = d
		an = u
		ad = N
		ao = b
		ap = u
		ae = k
		af = o
		aq = L
		ar = b
		as = b
		ag = r
		at = b
		au = b
		av = b
		aw = O
		ax = b
		ay = 0
		goto e
	}
o:
	gF = gh + 1
	mx = int32(*(*int16)(unsafe.Add(a, uint32(d)+34)))
	if gF < mx {
		bq = bq + 12
		gh = gF
		goto bY
	}
	goto bD
cg:
	gD = 0
	gE = *(*int32)(unsafe.Add(a, uint32(dI+dH<<4-8)))
	if base.B2i32(aI == gD) == base.B2i32(gE != gD) {
		goto b
	}
	if aI == 0 {
		goto o
	}
	mu = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	mv = *(*int32)(unsafe.Add(a, uint32(gE)+8))
	mw = Fn28015(m, mu, mv)
	a = m.M
	if mw != 0 {
		goto b
	}
	goto o
aj:
	gO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if gO == 0 {
		goto z
	}
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+24)))
	if mH&4 != 0 {
		goto z
	}
	mI = *(*int32)(unsafe.Add(a, uint32(v)+16))
	mJ = Fn20590(m, mI, gO, -1)
	a = m.M
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	if mJ == 0 {
		goto z
	}
	Y = l0
	Z = l1
	aa = i
	ab = l3
	aj = l4
	ac = l5
	ak = t
	al = Q
	am = d
	an = u
	ad = N
	ao = b
	ap = u
	ae = k
	af = o
	aq = L
	ar = b
	as = b
	ag = r
	at = b
	au = b
	av = b
	aw = O
	ax = b
	ay = 0
	goto e
bE:
	gN = 0
	goto aj
ch:
	gN = dJ
	goto aj
bG:
	dJ = 1
	goto bH
bJ:
	mB = *(*int32)(unsafe.Add(a, uint32(ci)+44))
	mC = *(*int32)(unsafe.Add(a, uint32(bu)+44))
	if mB != mC {
		goto ak
	}
	mD = *(*int32)(unsafe.Add(a, uint32(v)+60))
	mE = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if mD != mE {
		goto ak
	}
	gL = *(*int32)(unsafe.Add(a, _consts[45]))
	if gL == 0 {
		goto b
	}
	mF = m.T0[gL].(func(*base.Module, int32) int32)(m, 411)
	a = m.M
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	if mF == 0 {
		goto b
	}
ak:
	gM = *(*int32)(unsafe.Add(a, uint32(bu)+20))
	if gM != 0 {
		bu = gM
		gH = dJ
		goto bF
	}
	goto ch
z:
	fA = *(*int64)(unsafe.Add(a, uint32(aE)+32))
	if fA&16384 != 0 {
		goto ci
	}
	if fA&4294967296 != 0 {
		Y = l0
		Z = l1
		aa = i
		ab = l3
		aj = l4
		ac = l5
		ak = t
		al = Q
		am = d
		an = u
		ad = N
		ao = b
		ap = u
		ae = k
		af = o
		aq = L
		ar = b
		as = b
		ag = r
		at = b
		au = b
		av = b
		aw = O
		ax = b
		ay = 0
		goto e
	}
cj:
	gP = *(*int32)(unsafe.Add(a, uint32(v)+60))
	if gP == 0 {
		goto ck
	}
	mM = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	dK = mM + 12
	gQ = -1
cl:
	gR = gQ + 1
	mN = *(*int32)(unsafe.Add(a, uint32(dK)))
	if gP != mN {
		dK = dK + 16
		gQ = gR
		goto cl
	}
	bv = gR
cm:
	g = Fn20543(m, l0)
	a = m.M
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	Fn20549(m, l0, bv)
	a = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = P + 2
	mQ = Fn20665(m, l0, t, d)
	a = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if gS == 0 {
		goto cn
	}
	gU = gS - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(gU)
	mT = *(*int32)(unsafe.Add(a, uint32(l0+gU&255<<2)+136))
	aR = mT
co:
	R = P + 1
	mU = Fn20420(m, g, 77, 0, aR)
	a = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if gV == 0 {
		goto cp
	}
	gX = gV - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(gX)
	mX = *(*int32)(unsafe.Add(a, uint32(l0+gX&255<<2)+136))
	aB = mX
cq:
	Fn20545(m, l0, R, t, d, 116)
	a = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+24)))
	if mZ&4 != 0 {
		cj = b
		goto al
	}
	m0 = int32(*(*int16)(unsafe.Add(a, uint32(d)+32)))
	if m0 < 0 {
		goto cr
	}
cs:
	if gN != 0 {
		goto am
	}
	if 4294967293 < uint32(cf-3) {
		cj = b
		goto al
	}
am:
	m2 = Fn20420(m, g, 36, R, 0)
	a = m.M
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	m4 = Fn20552(m, g, 9)
	a = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(g)+108))
	m7 = *(*int32)(unsafe.Add(a, uint32(g)))
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(m7)+87)))
	if m8 != 0 {
		goto ct
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(g)+104))
	gY = m9 + m2*20
cu:
	*(*int32)(unsafe.Add(a, uint32(gY)+8)) = m6
	cj = m4
al:
	na = int32(*(*uint8)(unsafe.Add(a, uint32(v)+28)))
	if na&128 == 0 {
		goto cv
	}
	nM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	nN = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn20624(m, l0, t, nM, 1, nN)
	a = m.M
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	nP = *(*int32)(unsafe.Add(a, uint32(v)+20))
	nQ = *(*int32)(unsafe.Add(a, uint32(v)))
	Fn20624(m, l0, bv, nP, 0, nQ)
	a = m.M
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	dM = b
cw:
	g2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g2 != 0 {
		goto cx
	}
cy:
	if dM != 0 {
		goto cz
	}
cA:
	if aB == 0 {
		goto an
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(dR) {
		goto an
	}
	oy = dR + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(oy)
	*(*int32)(unsafe.Add(a, uint32(l0+dR<<2)+136)) = aB
an:
	if aR == 0 {
		goto ao
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(dS) {
		goto ao
	}
	oz = dS + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(oz)
	*(*int32)(unsafe.Add(a, uint32(l0+dS<<2)+136)) = aR
ao:
	if cj == 0 {
		Y = l0
		Z = l1
		aa = i
		ab = l3
		aj = l4
		ac = l5
		ak = t
		al = Q
		am = d
		an = u
		ad = N
		ao = b
		ap = u
		ae = k
		af = o
		aq = L
		ar = b
		as = b
		ag = r
		at = b
		au = b
		av = b
		aw = O
		ax = b
		ay = 1
		goto e
	}
	oA = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if oA != 0 {
		goto cB
	}
cC:
	hh = 0
	oC = Fn20420(m, g, 72, hh, hh)
	a = m.M
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	oE = *(*int32)(unsafe.Add(a, uint32(g)+108))
	oF = *(*int32)(unsafe.Add(a, uint32(g)))
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(oF)+87)))
	if oG != 0 {
		goto cD
	}
	oH = *(*int32)(unsafe.Add(a, uint32(g)+104))
	hi = oH + cj*20
cE:
	*(*int32)(unsafe.Add(a, uint32(hi)+8)) = oE
	oI = Fn20420(m, g, 124, R, 0)
	a = m.M
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	goto b
ci:
	if fA&4294967296 != 0 {
		goto b
	}
	mL = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if mL != 0 {
		goto b
	}
	goto cj
ck:
	bv = -32768
	goto cm
cn:
	mS = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	gT = mS + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = gT
	aR = gT
	goto co
cp:
	mW = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	gW = mW + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = gW
	aB = gW
	goto cq
cr:
	m1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if m1 != 0 {
		goto am
	}
	goto cs
ct:
	gY = 25704920
	goto cu
cv:
	Fn20545(m, l0, P, bv, v, 114)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	nc = Fn20420(m, g, 36, P, 0)
	a = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	ne = int32(*(*int16)(unsafe.Add(a, uint32(d)+32)))
	if 0 <= ne {
		goto cF
	}
	nq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if nq != 0 {
		goto ap
	}
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+24)))
	if nr&8 != 0 {
		goto ap
	}
	ns = Fn20420(m, g, 129, R, aB)
	a = m.M
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	dL = ns
aq:
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+24)))
	if nw&4 != 0 {
		goto cG
	}
	g0 = 169
cH:
	nz = Fn20421(m, g, 131, R, P, aB)
	a = m.M
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	nB = Fn20421(m, g, 130, R, aR, aB)
	a = m.M
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+24)))
	if nD&4 == 0 {
		goto cI
	}
cJ:
	g1 = *(*int32)(unsafe.Add(a, uint32(g)+108))
	if 0 < g1 {
		goto cK
	}
cL:
	nG = Fn20420(m, g, 40, P, dL)
	a = m.M
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	nI = Fn20420(m, g, 124, P, 0)
	a = m.M
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	nK = Fn20420(m, g, 124, R, 0)
	a = m.M
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	dM = nc
	goto cw
cF:
	nf = Fn20420(m, g, 137, P, aB)
	a = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+24)))
	if nh&4 == 0 {
		goto cM
	}
cN:
	Fn20668(m, l0, mQ, aB)
	a = m.M
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	dL = nf
	goto aq
cM:
	ni = Fn20421(m, g, 31, R, 0, aB)
	a = m.M
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	Fn20847(m, l0, cf, d)
	a = m.M
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	nl = *(*int32)(unsafe.Add(a, uint32(g)+108))
	nm = *(*int32)(unsafe.Add(a, uint32(g)))
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(nm)+87)))
	if nn != 0 {
		goto cO
	}
	no = *(*int32)(unsafe.Add(a, uint32(g)+104))
	gZ = no + ni*20
cP:
	*(*int32)(unsafe.Add(a, uint32(gZ)+8)) = nl
	goto cN
cO:
	gZ = 25704920
	goto cP
ap:
	nu = Fn20420(m, g, 137, P, aB)
	a = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	dL = nu
	goto aq
cG:
	nx = Fn20553(m, g, 139, R)
	a = m.M
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	g0 = 152
	goto cH
cI:
	Fn20130(m, g, d, -5)
	a = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	goto cJ
cK:
	nF = *(*int32)(unsafe.Add(a, uint32(g)+104))
	*(*uint16)(unsafe.Add(a, uint32(nF+g1*20-18))) = uint16(g0)
	goto cL
cx:
	a5 = g2
cQ:
	g3 = 0
	g4 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if g4 == g3 {
		a6 = g3
		goto ar
	}
	ck = g4
cR:
	nS = Fn20849(m, a5, ck)
	a = m.M
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	if nS != 0 {
		a6 = ck
		goto ar
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(ck)+20))
	if g5 != 0 {
		ck = g5
		goto cR
	}
	a6 = 0
ar:
	nU = *(*int32)(unsafe.Add(a, uint32(a6)+44))
	nV = Fn20421(m, g, 114, P, nU, bv)
	a = m.M
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	Fn20644(m, l0, a6)
	a = m.M
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	nY = *(*int32)(unsafe.Add(a, uint32(a5)+44))
	nZ = Fn20421(m, g, 116, R, nY, t)
	a = m.M
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	Fn20644(m, l0, a5)
	a = m.M
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(g)+108))
	if 0 < g6 {
		goto cS
	}
cT:
	g7 = Fn20420(m, g, 36, P, 0)
	a = m.M
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+24)))
	if n5&4 != 0 {
		goto cU
	}
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+28)))
	if n9&128 == 0 {
		goto cV
	}
	oa = int32(*(*uint16)(unsafe.Add(a, uint32(a5)+55)))
	if oa&3 == 2 {
		goto cW
	}
	hb = 8
cX:
	dQ = hb
as:
	of = Fn20421(m, g, 136, P, aR, 1)
	a = m.M
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	hc = dQ
cY:
	oh = Fn20420(m, g, 140, R, aR)
	a = m.M
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	hd = *(*int32)(unsafe.Add(a, uint32(g)+108))
	if 0 < hd {
		goto cZ
	}
c0:
	ok = Fn20420(m, g, 40, P, g7+1)
	a = m.M
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	om = *(*int32)(unsafe.Add(a, uint32(g)+108))
	on = *(*int32)(unsafe.Add(a, uint32(g)))
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(on)+87)))
	if oo != 0 {
		goto c1
	}
	op = *(*int32)(unsafe.Add(a, uint32(g)+104))
	he = op + g7*20
c2:
	*(*int32)(unsafe.Add(a, uint32(he)+8)) = om
	oq = Fn20420(m, g, 124, P, 0)
	a = m.M
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	os = Fn20420(m, g, 124, R, 0)
	a = m.M
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	hf = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	if hf != 0 {
		a5 = hf
		goto cQ
	}
	goto cy
cS:
	n2 = *(*int32)(unsafe.Add(a, uint32(g)+104))
	n3 = 1
	*(*uint16)(unsafe.Add(a, uint32(n2+g6*20-18))) = uint16(n3)
	goto cT
at:
	ob = Fn20553(m, g, 139, R)
	a = m.M
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	od = Fn20420(m, g, 131, R, P)
	a = m.M
	oe = m.ExcPending
	if oe != 0 {
		goto a
	}
	hc = 152
	goto cY
A:
	if dP == dN {
		goto at
	}
	dQ = 8
	goto as
cU:
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(a6)+52)))
	if dN == 0 {
		goto c3
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(a6)+32))
	bw = 0
c4:
	g8 = *(*int32)(unsafe.Add(a, uint32(n6+bw<<2)))
	if g8 == 0 {
		dP = bw
		goto A
	}
	cl = 0
c5:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+uint32(_consts[46]))))
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(cl+g8))))
	if dO == g9 {
		goto c6
	}
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+uint32(_consts[44]))))
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(g9)+uint32(_consts[44]))))
	if n7 != n8 {
		dP = bw
		goto A
	}
c7:
	cl = cl + 1
	goto c5
c3:
	dP = 0
	goto A
c6:
	if dO != 0 {
		goto c7
	}
	ha = bw + 1
	if ha != dN {
		bw = ha
		goto c4
	}
	goto at
cV:
	dQ = 8
	goto as
cW:
	hb = 9
	goto cX
cZ:
	oj = *(*int32)(unsafe.Add(a, uint32(g)+104))
	*(*uint16)(unsafe.Add(a, uint32(oj+hd*20-18))) = uint16(hc)
	goto c0
c1:
	he = 25704920
	goto c2
cz:
	ou = *(*int32)(unsafe.Add(a, uint32(g)+108))
	ov = *(*int32)(unsafe.Add(a, uint32(g)))
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(ov)+87)))
	if ow != 0 {
		goto c8
	}
	ox = *(*int32)(unsafe.Add(a, uint32(g)+104))
	hg = ox + dM*20
c9:
	*(*int32)(unsafe.Add(a, uint32(hg)+8)) = ou
	goto cA
c8:
	hg = 25704920
	goto c9
cB:
	Fn20650(m, l0)
	a = m.M
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	goto cC
cD:
	hi = 25704920
	goto cE
bK:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hn + 1
	bb = hk + 2
	goto bL
v:
	bB = bb + 1
	if w != 0 {
		goto da
	}
	dj = 0
	*(*int64)(unsafe.Add(a, uint32(e)+144)) = dj
	*(*int64)(unsafe.Add(a, uint32(e)+136)) = dj
	*(*int64)(unsafe.Add(a, uint32(e)+128)) = dj
	*(*int64)(unsafe.Add(a, uint32(e)+120)) = dj
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = c
	if I != 0 {
		goto db
	}
	ip = co
dc:
	iq = bB
	ir = bb
	is = ba
	it = ip
	iu = cp
	iv = -1
dd:
	bG = iv
	bH = iq
	bI = ir
	bJ = is
	aC = it
	bK = iu
	bL = 1
B:
	if p != 0 {
		goto au
	}
	if aC <= 0 {
		goto au
	}
	bM = 0
	iw = *(*int32)(unsafe.Add(a, uint32(l)+28))
	aK = int32(*(*int16)(unsafe.Add(a, uint32(l)+32)))
	if aK < bM {
		cF = aK
		goto C
	}
	if aK == 0 {
		cF = aK
		goto C
	}
	if iw&96 == 0 {
		cF = aK
		goto C
	}
	qh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eg = qh + aK*12 - 2
	ix = aK + 1
	iy = aK
de:
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(eg))))
	iz = iy - base.B2i32(qi&96 != 0)
	iA = 1
	iB = ix - iA
	if uint32(iA) < uint32(iB) {
		eg = eg - 12
		ix = iB
		iy = iz
		goto de
	}
	cF = iz
C:
	bc = int32(*(*int16)(unsafe.Add(a, uint32(l)+34)))
	if iw&98 == 0 {
		cI = bM
		goto D
	}
	if bc <= 0 {
		cI = bM
		goto D
	}
	iC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	iD = 0
	if 4 <= uint32(bc) {
		goto df
	}
	iG = bM
	iH = iD
dg:
	ej = iH*12 + iC + 10
	iI = iG
	iJ = bc & 3
dh:
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	iK = iI + base.B2i32(qn&98 != 0)
	iL = iJ - 1
	if iL != 0 {
		ej = ej + 12
		iI = iK
		iJ = iL
		goto dh
	}
	cI = iK
D:
	iM = bc - cI
	if aC == iM {
		cJ = cF
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aC
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = iM
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ho
	Fn19984(m, c, 8931275, e+16)
	a = m.M
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	J = K
	A = w
	B = p
	C = H
	D = 0
	E = V
	F = e
	x = z
	G = I
	goto c
bM:
	cw = dV
	V = 0
	cx = dU
	goto v
bN:
	base.MemoryFill(m, aS, int32(0), hq)
	goto bO
di:
	pc = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = pc
	Fn19984(m, c, 9279923, e - -64)
	a = m.M
	pd = m.ExcPending
	if pd != 0 {
		goto a
	}
	J = K
	A = w
	B = p
	C = H
	D = 0
	E = aS
	F = e
	x = z
	G = I
	goto c
av:
	hV = aT + 1
	if hV < d7 {
		aT = hV
		hs = d8
		ht = d6
		hu = d7
		goto bP
	}
	cw = d8
	V = aS
	cx = d6
	goto v
dj:
	if aU < 0 {
		goto dk
	}
	hR = aS + aU<<2
	o7 = *(*int32)(unsafe.Add(a, uint32(hR)))
	if o7 == 0 {
		goto dl
	}
dm:
	o8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hS = o8 + aU*12
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(hS)+10)))
	if o9&96 != 0 {
		goto di
	}
	if aU == aT {
		goto dn
	}
	hT = 0
do:
	pa = *(*int32)(unsafe.Add(a, uint32(p)))
	pb = int32(*(*int16)(unsafe.Add(a, uint32(l)+32)))
	if aU == pb {
		goto dp
	}
	hU = hs
dq:
	d6 = hT
	d7 = pa
	d8 = hU
	goto av
F:
	goto dj
af:
	hG = 1
	hH = base.I32_extend16_s(oP)
	if hH <= hG {
		goto dr
	}
	hI = hH
ds:
	cs = 0
dt:
	hJ = hB + cs*12
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(hJ)+7)))
	if oU != hA {
		goto aw
	}
	oV = *(*int32)(unsafe.Add(a, uint32(hJ)))
	d0 = oV
	d1 = aF
du:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	if d2 == hK {
		goto dv
	}
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+uint32(_consts[44]))))
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(hK)+uint32(_consts[44]))))
	if oW != oX {
		goto aw
	}
dw:
	hL = 1
	d0 = d0 + hL
	d1 = d1 + hL
	goto du
bS:
	if dZ != 0 {
		goto bT
	}
	aU = hC
	goto F
dr:
	hI = hG
	goto ds
dx:
	aU = -1
	goto F
aw:
	hM = cs + 1
	if hM != hI {
		cs = hM
		goto dt
	}
	goto dx
dv:
	if d2 != 0 {
		goto dw
	}
	aU = cs
	goto F
dk:
	ct = 0
dy:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(ct+aF))))
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+uint32(_consts[47]))))
	if d3 == hN {
		goto dz
	}
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(d3)+uint32(_consts[44]))))
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(hN)+uint32(_consts[44]))))
	if oY == oZ {
		goto ax
	}
	cu = 0
dA:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(cu+aF))))
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+uint32(_consts[48]))))
	if d4 == hO {
		goto dB
	}
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(d4)+uint32(_consts[44]))))
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(hO)+uint32(_consts[44]))))
	if o0 == o1 {
		goto ay
	}
	cv = 0
dC:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(cv+aF))))
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+uint32(_consts[49]))))
	if d5 == hP {
		goto dD
	}
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(d5)+uint32(_consts[44]))))
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(hP)+uint32(_consts[44]))))
	if o2 != o3 {
		goto az
	}
dE:
	cv = cv + 1
	goto dC
ax:
	ct = ct + 1
	goto dy
az:
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = aF
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = ho
	Fn19984(m, c, 8568823, e+80)
	a = m.M
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	o5 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	o6 = o5 | 256
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(o6)
	J = K
	A = w
	B = p
	C = H
	D = 0
	E = aS
	F = e
	x = z
	G = I
	goto c
G:
	hQ = 0
	if dT == hQ {
		d6 = hQ
		d7 = hu
		d8 = aT
		goto av
	}
	goto az
dz:
	if d3 == 0 {
		goto G
	}
	goto ax
ay:
	cu = cu + 1
	goto dA
dB:
	if d4 == 0 {
		goto G
	}
	goto ay
dD:
	if d5 != 0 {
		goto dE
	}
	goto G
dl:
	*(*int32)(unsafe.Add(a, uint32(hR))) = aT + 1
	goto dm
dn:
	hT = ht
	goto do
dp:
	hU = aT
	goto dq
da:
	cy = *(*int32)(unsafe.Add(a, uint32(w)+24))
	pe = *(*int32)(unsafe.Add(a, uint32(cy)))
	if pe != 1 {
		goto H
	}
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+21)))
	if pf&64 == 0 {
		goto H
	}
	pg = *(*int32)(unsafe.Add(a, uint32(w)+44))
	if pg != 0 {
		goto H
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(cy)+52))
	ph = *(*int32)(unsafe.Add(a, uint32(d9)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = ph
	bC = *(*int32)(unsafe.Add(a, uint32(d9)+12))
	pi = *(*int32)(unsafe.Add(a, uint32(d9)))
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(pj)))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = cy + 8
	Fn20603(m, c, 0, 9053188, e+48)
	a = m.M
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	if cx&255 == 0 {
		aV = bB
		aW = bb
		aX = ba
		aG = cz
		aJ = bC
		goto I
	}
	pl = int32(*(*int16)(unsafe.Add(a, uint32(l)+34)))
	if cz != pl {
		aV = bB
		aW = bb
		aX = ba
		aG = cz
		aJ = bC
		goto I
	}
	hW = 1
	hX = bC - hW
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(l)+43)))
	aV = bC
	aW = hX
	aX = hX - base.B2i32(pm == hW)
	aG = cz
	aJ = bC
I:
	if a7 != 0 {
		goto aA
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h2 == 0 {
		goto dF
	}
	cB = h2
dG:
	h3 = *(*int32)(unsafe.Add(a, uint32(cB)+108))
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(l)+43)))
	if pK != 1 {
		cD = 0
		goto J
	}
	h4 = 0
	h5 = *(*int32)(unsafe.Add(a, uint32(l)+52))
	if h5 == h4 {
		cD = h4
		goto J
	}
	pL = *(*int32)(unsafe.Add(a, uint32(c)))
	cC = h5
dH:
	pM = *(*int32)(unsafe.Add(a, uint32(cC)))
	if pL == pM {
		cD = cC
		goto J
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(cC)+24))
	if h6 != 0 {
		cC = h6
		goto dH
	}
	cD = 0
J:
	if 2 <= h3 {
		goto dI
	}
dJ:
	cE = 0
K:
	if cE != 0 {
		goto aA
	}
	iq = aV
	ir = aW
	is = aX
	it = aG
	iu = aJ
	iv = 0
	goto dd
H:
	pn = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hY = 1
	cA = pn + hY
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cA
	ea = 0
	hZ = *(*int32)(unsafe.Add(a, uint32(y)+108))
	po = Fn20421(m, y, 11, cA, ea, hZ+hY)
	a = m.M
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	kv = 0
	*(*int64)(unsafe.Add(a, uint32(e)+164)) = kv
	*(*int64)(unsafe.Add(a, uint32(e)+172)) = kv
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = cA
	pq = 11
	*(*uint8)(unsafe.Add(a, uint32(e)+156)) = uint8(pq)
	if cx&255 != 0 {
		goto dK
	}
	h0 = 0
dL:
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = h0
	pr = int32(*(*int16)(unsafe.Add(a, uint32(l)+34)))
	*(*int32)(unsafe.Add(a, uint32(e)+172)) = pr
	ps = Fn20496(m, c, w, e+156)
	a = m.M
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	if ps != 0 {
		J = K
		A = w
		B = p
		C = H
		D = ea
		E = V
		F = e
		x = z
		G = I
		goto c
	}
	pu = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if pu != 0 {
		J = K
		A = w
		B = p
		C = H
		D = ea
		E = V
		F = e
		x = z
		G = I
		goto c
	}
	pv = *(*int32)(unsafe.Add(a, uint32(e)+168))
	Fn20559(m, y, cA)
	a = m.M
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	px = *(*int32)(unsafe.Add(a, uint32(y)+108))
	py = *(*int32)(unsafe.Add(a, uint32(y)))
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(py)+87)))
	if pz != 0 {
		goto dM
	}
	pA = *(*int32)(unsafe.Add(a, uint32(y)+104))
	h1 = pA + hZ*20
dN:
	*(*int32)(unsafe.Add(a, uint32(h1)+8)) = px
	pB = *(*int32)(unsafe.Add(a, uint32(w)+20))
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	aV = bB
	aW = bb
	aX = ba
	aG = pC
	aJ = pv
	goto I
dK:
	h0 = bB
	goto dL
dM:
	h1 = 25704920
	goto dN
aA:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aY + 1
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if ed == 0 {
		goto dO
	}
	id = ed - 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(id)
	ie = c + 136
	ig = id & 255
	ih = *(*int32)(unsafe.Add(a, uint32(ie+ig<<2)))
	if ig != 0 {
		goto dP
	}
	pV = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ii = ih
	ij = pV
dQ:
	ik = ij + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ik
	bE = ii
	bF = ik
dR:
	pX = Fn20420(m, y, 120, aY, aG)
	a = m.M
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(e)+160))
	in = Fn20553(m, y, 12, pZ)
	a = m.M
	p0 = m.ExcPending
	if p0 != 0 {
		goto a
	}
	p1 = Fn20421(m, y, 99, aJ, aG, bE)
	a = m.M
	p2 = m.ExcPending
	if p2 != 0 {
		goto a
	}
	p3 = Fn20420(m, y, 129, aY, bF)
	a = m.M
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	p5 = Fn20421(m, y, 130, aY, bE, bF)
	a = m.M
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	Fn20561(m, y, in)
	a = m.M
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(y)+108))
	p9 = *(*int32)(unsafe.Add(a, uint32(y)))
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(p9)+87)))
	if qa != 0 {
		goto dS
	}
	qb = *(*int32)(unsafe.Add(a, uint32(y)+104))
	io = qb + in*20
dT:
	*(*int32)(unsafe.Add(a, uint32(io)+8)) = p8
	if bE == 0 {
		goto aB
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if 7 < uint32(ee) {
		goto aB
	}
	qc = ee + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(qc)
	*(*int32)(unsafe.Add(a, uint32(c+ee<<2)+136)) = bE
aB:
	if bF == 0 {
		bG = aY
		bH = aV
		bI = aW
		bJ = aX
		aC = aG
		bK = aJ
		bL = a8
		goto B
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if 7 < uint32(ef) {
		bG = aY
		bH = aV
		bI = aW
		bJ = aX
		aC = aG
		bK = aJ
		bL = a8
		goto B
	}
	qd = ef + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(qd)
	*(*int32)(unsafe.Add(a, uint32(c+ef<<2)+136)) = bF
	bG = aY
	bH = aV
	bI = aW
	bJ = aX
	aC = aG
	bK = aJ
	bL = a8
	goto B
dF:
	pD = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if pD != 0 {
		goto aC
	}
	pE = *(*int32)(unsafe.Add(a, uint32(c)))
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(pE)+80)))
	if pF&8 != 0 {
		goto aC
	}
	pG = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	pH = pG | 128
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(pH)
aC:
	pI = Fn20115(m, c)
	a = m.M
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	cB = pI
	goto dG
dI:
	pN = *(*int32)(unsafe.Add(a, uint32(cB)))
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(pN)+87)))
	eb = 1
dU:
	if pO == 0 {
		goto dV
	}
	bD = 25704920
dW:
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if h7 != 175 {
		goto dX
	}
	pS = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	if pS != cD {
		goto g
	}
	cE = 1
	goto K
dV:
	pP = *(*int32)(unsafe.Add(a, uint32(cB)+104))
	bD = pP + eb*20
	goto dW
g:
	ib = eb + 1
	if ib != h3 {
		eb = ib
		goto dU
	}
	goto dJ
dY:
	h9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if h9 == 0 {
		goto g
	}
	ec = h9
dZ:
	pT = *(*int32)(unsafe.Add(a, uint32(ec)+44))
	if pT != h8 {
		goto d0
	}
	cE = 1
	goto K
dX:
	if h7 != 114 {
		goto g
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	if pQ != by {
		goto g
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	pR = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if h8 != pR {
		goto dY
	}
	cE = 1
	goto K
d0:
	ia = *(*int32)(unsafe.Add(a, uint32(ec)+20))
	if ia != 0 {
		ec = ia
		goto dZ
	}
	goto g
dP:
	il = 2
	im = ed - il
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(im)
	pW = *(*int32)(unsafe.Add(a, uint32(ie+im&255<<(uint(il)%32))))
	bE = ih
	bF = pW
	goto dR
dO:
	pU = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ic = pU + 1
	ii = ic
	ij = ic
	goto dQ
dS:
	io = 25704920
	goto dT
db:
	qe = *(*int32)(unsafe.Add(a, uint32(I)))
	qf = Fn20555(m, e+116, I)
	a = m.M
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
	if qf != 0 {
		goto bU
	}
	ip = qe
	goto dc
E:
	be = 0
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(z)+36)))
	if qq&1 == be {
		bf = be
		goto q
	}
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if qr != 0 {
		bf = be
		goto q
	}
	qs = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if qs != 0 {
		bf = be
		goto q
	}
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if qt&8 != 0 {
		bf = be
		goto q
	}
	qu = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ek = qu + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ek
	qv = Fn20420(m, y, 73, 0, ek)
	a = m.M
	qw = m.ExcPending
	if qw != 0 {
		goto a
	}
	bf = ek
q:
	if a9 != 2 {
		goto d1
	}
	bg = be
d2:
	if H != 0 {
		goto d3
	}
	h = c
	c4 = K
	aN = w
	bi = p
	bj = bx
	bR = H
	j = l
	a0 = bG
	bk = bg
	f = y
	aD = cJ
	bS = V
	S = e
	bl = z
	bT = hj
	c5 = bH
	T = bI
	c6 = a7
	bm = bJ
	jy = dT
	bn = bf
	jz = aC
	a1 = I
	c7 = bK
	bo = bL
	jA = bz
	fe = a9
	jB = bA
d4:
	if bo == 0 {
		goto d5
	}
	if aN == 0 {
		c8 = jA
		c9 = jB
		goto aD
	}
	rq = *(*int32)(unsafe.Add(a, uint32(S)+160))
	jC = Fn20553(m, f, 12, rq)
	a = m.M
	rr = m.ExcPending
	if rr != 0 {
		goto a
	}
	if 0 <= aD {
		goto d6
	}
d7:
	c8 = jC
	c9 = jC
aD:
	jD = 0
	jE = *(*int32)(unsafe.Add(a, uint32(S)+152))
	jF = int32(*(*int16)(unsafe.Add(a, uint32(j)+34)))
	if jF <= jD {
		goto d8
	}
	jG = 8
	jH = jE & 1
	s = c5
	da = jD
	ff = bS
	fg = jG
	a2 = 0
d9:
	ru = int32(*(*int16)(unsafe.Add(a, uint32(j)+32)))
	if ru == da {
		goto ea
	}
	rx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	db = rx + fg
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(db+2))))
	if fh&98 != 0 {
		goto eb
	}
	if bi == 0 {
		goto ec
	}
	fk = a2
ed:
	jI = *(*int32)(unsafe.Add(a, uint32(ff)))
	if jI == 0 {
		goto ee
	}
	bp = fk
	dc = jI - 1
ef:
	if bo == 0 {
		goto eg
	}
	if aN != 0 {
		goto eh
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(a1+jG+dc<<4)))
	jK = Fn20667(m, h, jJ, s)
	a = m.M
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
	if jK == s {
		ah = s
		ai = bp
		goto d
	}
	rR = *(*int32)(unsafe.Add(a, uint32(jJ)+4))
	if rR&4194304 != 0 {
		goto ei
	}
	jL = 83
ej:
	rS = Fn20420(m, f, jL, jK, s)
	a = m.M
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
	ah = s
	ai = bp
d:
	jM = 1
	jN = da + jM
	jO = int32(*(*int16)(unsafe.Add(a, uint32(j)+34)))
	if jN < jO {
		s = ah + jM
		da = jN
		ff = ff + 4
		fg = fg + 12
		a2 = ai
		goto d9
	}
	jP = jH
	jQ = jO
ek:
	rU = *(*int32)(unsafe.Add(a, uint32(h)+64))
	b1 = rU - 1
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = b1
	if jP == 0 {
		goto h
	}
	jR = 1
	b2 = jQ + jR
	if b2 == jR {
		goto el
	}
	jV = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if b2 <= jV {
		goto em
	}
	jX = *(*int32)(unsafe.Add(a, uint32(h)+48))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = jX + b2
	U = jX + 1
L:
	if aD < 0 {
		goto en
	}
	if bo == 0 {
		goto eo
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(a1+aD<<4)+8))
	Fn20546(m, h, r1, U)
	a = m.M
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
ep:
	r3 = Fn20553(m, f, 52, U)
	a = m.M
	r4 = m.ExcPending
	if r4 != 0 {
		goto a
	}
	r5 = Fn20420(m, f, 73, -1, U)
	a = m.M
	r6 = m.ExcPending
	if r6 != 0 {
		goto a
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	r8 = *(*int32)(unsafe.Add(a, uint32(f)))
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(r8)+87)))
	if r9 != 0 {
		goto eq
	}
	sa = *(*int32)(unsafe.Add(a, uint32(f)+104))
	jY = sa + r3*20
er:
	*(*int32)(unsafe.Add(a, uint32(jY)+8)) = r7
	sb = Fn20553(m, f, 13, U)
	a = m.M
	sc = m.ExcPending
	if sc != 0 {
		goto a
	}
es:
	fp = 1
	fq = U + fp
	sd = int32(*(*int16)(unsafe.Add(a, uint32(j)+36)))
	se = Fn20421(m, f, 82, T+fp, fq, sd-fp)
	a = m.M
	sf = m.ExcPending
	if sf != 0 {
		goto a
	}
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(j)+28)))
	if sg&96 != 0 {
		goto et
	}
eu:
	if fe != 2 {
		goto ev
	}
ew:
	sj = int32(*(*int16)(unsafe.Add(a, uint32(j)+34)))
	Fn20659(m, h, c6, 128, 0, 1, j, U+(sj^-1), bj, b1)
	a = m.M
	sk = m.ExcPending
	if sk != 0 {
		goto a
	}
	fr = int32(*(*int16)(unsafe.Add(a, uint32(j)+34)))
	if fr == 0 {
		goto ex
	}
	sm = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if fr < sm {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = fr + 1
h:
	if fe == 2 {
		goto aE
	}
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(j)+43)))
	if sn == 1 {
		goto ey
	}
ez:
	if 0 <= aD {
		goto eA
	}
	j2 = 0
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(j)+43)))
	if base.B2i32(jy == j2)&base.B2i32(sN != 1) == j2 {
		goto eB
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(S)+188))
	sR = Fn20421(m, f, 129, sQ, T, bT)
	a = m.M
	sS = m.ExcPending
	if sS != 0 {
		goto a
	}
	dd = 1
M:
	Fn20668(m, h, bT, T)
	a = m.M
	sT = m.ExcPending
	if sT != 0 {
		goto a
	}
	sU = int32(*(*uint8)(unsafe.Add(a, uint32(j)+28)))
	if sU&96 != 0 {
		goto eC
	}
eD:
	sW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+43)))
	if sW == 1 {
		goto eE
	}
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(S)+116)) = fw
	j9 = *(*int32)(unsafe.Add(a, uint32(S)+188))
	ka = *(*int32)(unsafe.Add(a, uint32(S)+184))
	Fn20660(m, h, j, bk, j9, ka, bm, fw, int32(uint32(aD^-1)>>31), bj&255, b1, S+116, fw, bR)
	a = m.M
	s5 = m.ExcPending
	if s5 != 0 {
		goto a
	}
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+33)))
	if s6&64 != 0 {
		goto eF
	}
eG:
	s8 = *(*int32)(unsafe.Add(a, uint32(S)+116))
	if s8 != 0 {
		goto eH
	}
	kb = 0
eI:
	Fn20663(m, h, j, j9, ka, bm, bk, 0, dd, base.B2i32(kb == 0))
	a = m.M
	ta = m.ExcPending
	if ta != 0 {
		goto a
	}
aE:
	if bn != 0 {
		goto eJ
	}
eK:
	if c6 != 0 {
		goto eL
	}
eM:
	Fn20608(m, f, b1)
	a = m.M
	tf = m.ExcPending
	if tf != 0 {
		goto a
	}
	if bo == 0 {
		goto eN
	}
	if aN == 0 {
		a3 = h
		b3 = c4
		b4 = aN
		b5 = bi
		b6 = bR
		b7 = bk
		df = f
		b8 = bS
		b9 = S
		ca = bl
		cb = bn
		cc = a1
		goto l
	}
	Fn20561(m, f, c8)
	a = m.M
	to = m.ExcPending
	if to != 0 {
		goto a
	}
	tp = *(*int32)(unsafe.Add(a, uint32(f)+108))
	tq = *(*int32)(unsafe.Add(a, uint32(f)))
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(tq)+87)))
	if tr != 0 {
		goto eO
	}
	ts = *(*int32)(unsafe.Add(a, uint32(f)+104))
	ke = ts + c9*20
eP:
	*(*int32)(unsafe.Add(a, uint32(ke)+8)) = tp
	a3 = h
	b3 = c4
	b4 = aN
	b5 = bi
	b6 = bR
	b7 = bk
	df = f
	b8 = bS
	b9 = S
	ca = bl
	cb = bn
	cc = a1
	goto l
au:
	if p == 0 {
		cJ = cw
		goto E
	}
	iN = *(*int32)(unsafe.Add(a, uint32(p)))
	if aC == iN {
		cJ = cw
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = iN
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aC
	Fn19984(m, c, 8527588, e+32)
	a = m.M
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	J = K
	A = w
	B = p
	C = H
	D = 0
	E = V
	F = e
	x = z
	G = I
	goto c
df:
	bd = iC + 46
	iE = bM
	iF = iD
eQ:
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(bd-36))))
	cG = 98
	cH = 0
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(bd-24))))
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(bd-12))))
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	eh = iE + base.B2i32(qj&cG != cH) + base.B2i32(qk&cG != cH) + base.B2i32(ql&cG != cH) + base.B2i32(qm&cG != cH)
	ei = iF + 4
	if bc&32764 != ei {
		bd = bd + 48
		iE = eh
		iF = ei
		goto eQ
	}
	if bc&3 == 0 {
		cI = eh
		goto D
	}
	iG = eh
	iH = ei
	goto dg
d1:
	iO = 0
	aZ = Fn20646(m, c, l, 116, iO, -1, iO, e+188, e+184)
	a = m.M
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	bN = Fn19943(m, z, base.I64_extend_i32_u(aZ<<2+8))
	a = m.M
	qy = m.ExcPending
	if qy != 0 {
		goto a
	}
	if bN == 0 {
		goto eR
	}
	el = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if aZ <= 0 {
		goto eS
	}
	iP = l + 8
	iQ = 0
	if aZ != 1 {
		goto eT
	}
	i0 = el
	i1 = iP
	i2 = iQ
eU:
	i3 = i0 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i3
	*(*int32)(unsafe.Add(a, uint32(bN+i2<<2))) = i3
	qD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	qE = *(*int32)(unsafe.Add(a, uint32(i1)))
	qF = int32(*(*uint16)(unsafe.Add(a, uint32(qE)+52)))
	i4 = qD + qF
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i4
	en = i4
	eo = aZ
aF:
	i5 = en + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i5
	*(*int32)(unsafe.Add(a, uint32(bN+eo<<2))) = i5
	bg = bN
	goto d2
eR:
	J = K
	A = w
	B = p
	C = H
	D = 0
	E = V
	F = e
	x = z
	G = I
	goto c
eS:
	en = el
	eo = 0
	goto aF
eT:
	cK = bN
	iR = el
	iS = iP
	iT = iQ
eV:
	iU = 1
	iV = iR + iU
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = iV
	*(*int32)(unsafe.Add(a, uint32(cK))) = iV
	qz = *(*int32)(unsafe.Add(a, uint32(c)+48))
	iW = *(*int32)(unsafe.Add(a, uint32(iS)))
	qA = int32(*(*uint16)(unsafe.Add(a, uint32(iW)+52)))
	iX = qz + qA + iU
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = iX
	*(*int32)(unsafe.Add(a, uint32(cK+4))) = iX
	qB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	iY = *(*int32)(unsafe.Add(a, uint32(iW)+20))
	qC = int32(*(*uint16)(unsafe.Add(a, uint32(iY)+52)))
	cL = qB + qC
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cL
	iZ = iY + 20
	em = iT + 2
	if aZ&2147483646 != em {
		cK = cK + 8
		iR = cL
		iS = iZ
		iT = em
		goto eV
	}
	if aZ&1 == 0 {
		en = cL
		eo = aZ
		goto aF
	}
	i0 = cL
	i1 = iZ
	i2 = em
	goto eU
d3:
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(l)+43)))
	switch qG - 1 {
	case 0:
		goto eW
	case 1:
		goto eX
	default:
	}
	ep = *(*int32)(unsafe.Add(a, uint32(H)))
	cM = 0
	qK = m.G0
	cN = qK - 16
	m.G0 = cN
	if ep == cM {
		cP = cM
		goto N
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if i6 <= 0 {
		cP = cM
		goto N
	}
	cO = ep + 16
	i7 = i6
eY:
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(cO+1))))
	if qL&32 == 0 {
		goto eZ
	}
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	if i9 == 3 {
		goto e0
	}
	ja = 9021567
e1:
	if i9 != 0 {
		goto e2
	}
	jb = 9020437
e3:
	*(*int32)(unsafe.Add(a, uint32(cN))) = jb
	Fn19984(m, c, 8569352, cN)
	a = m.M
	qM = m.ExcPending
	if qM != 0 {
		goto a
	}
	cP = 1
N:
	m.G0 = cN + 16
	if cP != 0 {
		J = K
		A = w
		B = p
		C = H
		D = bg
		E = V
		F = e
		x = z
		G = I
		goto c
	}
	jc = *(*int32)(unsafe.Add(a, uint32(e)+188))
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = jc
	qN = *(*int32)(unsafe.Add(a, uint32(e)+184))
	bh = c
	aL = K
	cQ = w
	cR = p
	eq = bx
	bO = H
	aM = H
	cS = jc
	er = l
	es = bG
	cT = bg
	et = y
	eu = cJ
	cU = V
	cV = e
	cW = qN
	cX = z
	ev = hj
	cY = bH
	ew = bI
	ex = a7
	ey = bJ
	ez = dT
	eA = bf
	eB = aC
	cZ = I
	eC = bK
	eD = bL
	eE = bz
	eF = a9
	eG = bA
e4:
	*(*int32)(unsafe.Add(a, uint32(aM)+44)) = cW
	*(*int32)(unsafe.Add(a, uint32(aM)+40)) = cS
	*(*int32)(unsafe.Add(a, uint32(aM)+36)) = cY
	*(*int32)(unsafe.Add(a, uint32(aM)+32)) = aL
	qO = *(*int32)(unsafe.Add(a, uint32(aM)))
	if qO != 0 {
		goto e5
	}
	eM = bh
	eN = aL
	eO = cQ
	eP = cR
	eQ = eq
	eR = bO
	jv = cS
	eS = er
	eT = es
	eU = cT
	eV = et
	eW = eu
	eX = cU
	eY = cV
	jw = cW
	eZ = cX
	e0 = ev
	e1 = cY
	e2 = ew
	e3 = ex
	e4 = ey
	e5 = ez
	e6 = eA
	e7 = eB
	e8 = cZ
	e9 = eC
	fa = eD
	fb = eE
	fc = eF
	fd = eG
e6:
	jx = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	if jx != 0 {
		bh = eM
		aL = eN
		cQ = eO
		cR = eP
		eq = eQ
		bO = eR
		aM = jx
		cS = jv
		er = eS
		es = eT
		cT = eU
		et = eV
		eu = eW
		cU = eX
		cV = eY
		cW = jw
		cX = eZ
		ev = e0
		cY = e1
		ew = e2
		ex = e3
		ey = e4
		ez = e5
		eA = e6
		eB = e7
		cZ = e8
		eC = e9
		eD = fa
		eE = fb
		eF = fc
		eG = fd
		goto e4
	}
	h = eM
	c4 = eN
	aN = eO
	bi = eP
	bj = eQ
	bR = eR
	j = eS
	a0 = eT
	bk = eU
	f = eV
	aD = eW
	bS = eX
	S = eY
	bl = eZ
	bT = e0
	c5 = e1
	T = e2
	c6 = e3
	bm = e4
	jy = e5
	bn = e6
	jz = e7
	a1 = e8
	c7 = e9
	bo = fa
	jA = fb
	fe = fc
	jB = fd
	goto d4
eX:
	Fn19984(m, c, 8425537, 0)
	a = m.M
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	J = K
	A = w
	B = p
	C = H
	D = bg
	E = V
	F = e
	x = z
	G = I
	goto c
eW:
	qH = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(e))) = qH
	Fn19984(m, c, 9282280, e)
	a = m.M
	qI = m.ExcPending
	if qI != 0 {
		goto a
	}
	J = K
	A = w
	B = p
	C = H
	D = bg
	E = V
	F = e
	x = z
	G = I
	goto c
eZ:
	i8 = i7 - 1
	if i8 != 0 {
		cO = cO + 16
		i7 = i8
		goto eY
	}
	cP = cM
	goto N
e0:
	ja = 9020437
	goto e1
e2:
	jb = ja
	goto e3
e5:
	jd = 0
	qP = m.G0
	n = qP - 192
	m.G0 = n
	fB = 0
	*(*int64)(unsafe.Add(a, uint32(n)+164)) = fB
	*(*int64)(unsafe.Add(a, uint32(n)+172)) = fB
	*(*int64)(unsafe.Add(a, uint32(n)+180)) = fB
	*(*int32)(unsafe.Add(a, uint32(n)+188)) = jd
	*(*int32)(unsafe.Add(a, uint32(n)+160)) = aL
	*(*int32)(unsafe.Add(a, uint32(n)+156)) = bh
	je = n + 100
	az = aM
	c0 = jd
e7:
	jf = *(*int32)(unsafe.Add(a, uint32(az)))
	if jf != 0 {
		goto e8
	}
e9:
	c3 = 0
O:
	m.G0 = n + 192
	if c3 != 0 {
		J = aL
		A = cQ
		B = cR
		C = bO
		D = cT
		E = cU
		F = cV
		x = cX
		G = cZ
		goto c
	}
	eM = bh
	eN = aL
	eO = cQ
	eP = cR
	eQ = eq
	eR = bO
	jv = cS
	eS = er
	eT = es
	eU = cT
	eV = et
	eW = eu
	eX = cU
	eY = cV
	jw = cW
	eZ = cX
	e0 = ev
	e1 = cY
	e2 = ew
	e3 = ex
	e4 = ey
	e5 = ez
	e6 = eA
	e7 = eB
	e8 = cZ
	e9 = eC
	fa = eD
	fb = eE
	fc = eF
	fd = eG
	goto e6
e8:
	eH = 1
	qQ = Fn20555(m, n+156, jf)
	a = m.M
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	if qQ != 0 {
		c3 = eH
		goto O
	}
	qS = *(*int32)(unsafe.Add(a, uint32(az)+4))
	qT = Fn20556(m, n+156, qS)
	a = m.M
	qU = m.ExcPending
	if qU != 0 {
		goto a
	}
	if qT != 0 {
		c3 = eH
		goto O
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aL)+24))
	c1 = *(*int32)(unsafe.Add(a, uint32(az)))
	jg = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(jg)+28)))
	if qV&128 != 0 {
		goto P
	}
	qW = *(*int32)(unsafe.Add(a, uint32(c1)))
	if qW != 1 {
		goto P
	}
	jh = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(jh))))
	if qX != 168 {
		goto P
	}
	qY = int32(*(*uint16)(unsafe.Add(a, uint32(jh)+32)))
	if qY == 65535 {
		goto aG
	}
P:
	ji = 0
	base.MemoryFill(m, n+48, ji, int32(104))
	*(*int32)(unsafe.Add(a, uint32(n)+128)) = eI
	qZ = 168
	*(*uint8)(unsafe.Add(a, uint32(n)+100)) = uint8(qZ)
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = je
	q0 = 114
	*(*uint8)(unsafe.Add(a, uint32(n)+48)) = uint8(q0)
	jj = *(*int32)(unsafe.Add(a, uint32(jg)+8))
	if jj == ji {
		goto Q
	}
	aA = jj
fa:
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+54)))
	if q1 == 0 {
		goto i
	}
	jk = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+50)))
	q2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if jk != q2 {
		goto i
	}
	jl = *(*int32)(unsafe.Add(a, uint32(aA)+36))
	if jl != 0 {
		goto fb
	}
	c2 = jk
fc:
	if c2 != 0 {
		goto fd
	}
fe:
	*(*int32)(unsafe.Add(a, uint32(az)+28)) = aA
	bQ = bO
ff:
	re = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if re == 0 {
		goto aH
	}
	rf = *(*int32)(unsafe.Add(a, uint32(bQ)+28))
	if rf == aA {
		goto aH
	}
	jr = *(*int32)(unsafe.Add(a, uint32(bQ)+16))
	if jr != 0 {
		bQ = jr
		goto ff
	}
fg:
	rg = 1
	*(*uint8)(unsafe.Add(a, uint32(az)+21)) = uint8(rg)
Q:
	rh = *(*int32)(unsafe.Add(a, uint32(az)+28))
	if rh != 0 {
		goto aG
	}
	if c0 != 0 {
		goto aI
	}
	ri = *(*int32)(unsafe.Add(a, uint32(az)+16))
	if ri != 0 {
		goto aI
	}
	rj = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+32)) = uint8(rj)
fh:
	*(*int32)(unsafe.Add(a, uint32(n))) = n + 32
	Fn19984(m, bh, 8458796, n)
	a = m.M
	rm = m.ExcPending
	if rm != 0 {
		goto a
	}
	c3 = eH
	goto O
aG:
	ju = *(*int32)(unsafe.Add(a, uint32(az)+16))
	if ju != 0 {
		az = ju
		c0 = c0 + 1
		goto e7
	}
	goto e9
i:
	js = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if js != 0 {
		aA = js
		goto fa
	}
	goto Q
fb:
	jm = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if jm == 0 {
		goto i
	}
	q3 = Fn20718(m, bh, jm, jl, eI)
	a = m.M
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	if q3 != 0 {
		goto i
	}
	q5 = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+50)))
	c2 = q5
	goto fc
fd:
	bP = 0
fi:
	q6 = *(*int32)(unsafe.Add(a, uint32(aA)+32))
	q7 = *(*int32)(unsafe.Add(a, uint32(q6+bP<<2)))
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = q7
	q8 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	jn = int32(*(*uint16)(unsafe.Add(a, uint32(q8+bP<<1))))
	if jn == 65534 {
		goto fj
	}
	*(*uint16)(unsafe.Add(a, uint32(n)+132)) = uint16(jn)
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = je
	eK = n + 48
aJ:
	eL = c1 + 8
	jo = c2
fk:
	rb = *(*int32)(unsafe.Add(a, uint32(eL)))
	rc = Fn20718(m, 0, rb, eK, eI)
	a = m.M
	rd = m.ExcPending
	if rd != 0 {
		goto a
	}
	if 1 < uint32(rc) {
		goto fl
	}
	jq = bP + 1
	if jq != c2 {
		bP = jq
		goto fi
	}
	goto fe
fj:
	q9 = *(*int32)(unsafe.Add(a, uint32(aA)+40))
	eJ = *(*int32)(unsafe.Add(a, uint32(q9+bP<<4)+8))
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	if ra == 114 {
		eK = eJ
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = eJ
	eK = n + 48
	goto aJ
fl:
	jp = jo - 1
	if jp != 0 {
		eL = eL + 16
		jo = jp
		goto fk
	}
	goto i
fm:
	if bQ == az {
		goto Q
	}
	goto fg
aH:
	goto fm
aI:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = c0 + 1
	jt = 16
	rk = Fn19949(m, jt, n+32, 9293137, n+jt)
	a = m.M
	rl = m.ExcPending
	if rl != 0 {
		goto a
	}
	goto fh
d5:
	rn = Fn20553(m, f, 36, a0)
	a = m.M
	ro = m.ExcPending
	if ro != 0 {
		goto a
	}
	rp = *(*int32)(unsafe.Add(a, uint32(f)+108))
	c8 = rp
	c9 = rn
	goto aD
d6:
	rs = Fn20420(m, f, 82, aD+c7, T)
	a = m.M
	rt = m.ExcPending
	if rt != 0 {
		goto a
	}
	goto d7
d8:
	jP = jE & 1
	jQ = jF
	goto ek
ea:
	rv = Fn20553(m, f, 78, s)
	a = m.M
	rw = m.ExcPending
	if rw != 0 {
		goto a
	}
	ah = s
	ai = a2
	goto d
ec:
	if jz == 0 {
		goto fn
	}
	bp = a2
	dc = da - a2
	goto ef
eb:
	bU = a2 + 1
	if fh&32 != 0 {
		goto fo
	}
	if fh&64 != 0 {
		goto fp
	}
	if bi != 0 {
		fk = bU
		goto ed
	}
	bV = 0
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(db))))
	if fi == bV {
		bW = bV
		goto r
	}
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(j)+43)))
	if rA != 0 {
		bW = bV
		goto r
	}
	fj = *(*int32)(unsafe.Add(a, uint32(j)+52))
	if fj == 0 {
		bW = bV
		goto r
	}
	rB = *(*int32)(unsafe.Add(a, uint32(fj)))
	if rB < fi {
		bW = bV
		goto r
	}
	rC = *(*int32)(unsafe.Add(a, uint32(fj+fi<<4-8)))
	bW = rC
r:
	Fn20666(m, h, bW, s)
	a = m.M
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
	ah = s
	ai = bU
	goto d
fo:
	ah = s - 1
	ai = bU
	goto d
fp:
	if jH == 0 {
		ah = s
		ai = bU
		goto d
	}
	ry = Fn20553(m, f, 78, s)
	a = m.M
	rz = m.ExcPending
	if rz != 0 {
		goto a
	}
	ah = s
	ai = bU
	goto d
ee:
	bX = 0
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(db))))
	if fl == bX {
		bY = bX
		goto s
	}
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(j)+43)))
	if rE != 0 {
		bY = bX
		goto s
	}
	fm = *(*int32)(unsafe.Add(a, uint32(j)+52))
	if fm == 0 {
		bY = bX
		goto s
	}
	rF = *(*int32)(unsafe.Add(a, uint32(fm)))
	if rF < fl {
		bY = bX
		goto s
	}
	rG = *(*int32)(unsafe.Add(a, uint32(fm+fl<<4-8)))
	bY = rG
s:
	Fn20666(m, h, bY, s)
	a = m.M
	rH = m.ExcPending
	if rH != 0 {
		goto a
	}
	ah = s
	ai = fk
	goto d
fn:
	bZ = 0
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(db))))
	if fn == bZ {
		b0 = bZ
		goto t
	}
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(j)+43)))
	if rI != 0 {
		b0 = bZ
		goto t
	}
	fo = *(*int32)(unsafe.Add(a, uint32(j)+52))
	if fo == 0 {
		b0 = bZ
		goto t
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(fo)))
	if rJ < fn {
		b0 = bZ
		goto t
	}
	rK = *(*int32)(unsafe.Add(a, uint32(fo+fn<<4-8)))
	b0 = rK
t:
	Fn20666(m, h, b0, s)
	a = m.M
	rL = m.ExcPending
	if rL != 0 {
		goto a
	}
	ah = s
	ai = a2
	goto d
eg:
	rM = Fn20421(m, f, 96, a0, dc, s)
	a = m.M
	rN = m.ExcPending
	if rN != 0 {
		goto a
	}
	ah = s
	ai = bp
	goto d
eh:
	if c5 == c7 {
		ah = s
		ai = bp
		goto d
	}
	rO = Fn20420(m, f, 83, dc+c7, s)
	a = m.M
	rP = m.ExcPending
	if rP != 0 {
		goto a
	}
	ah = s
	ai = bp
	goto d
ei:
	jL = 82
	goto ej
el:
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+19)))
	if jS != 0 {
		jU = jS - 1
		*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(jU)
		rW = *(*int32)(unsafe.Add(a, uint32(h+jU&255<<2)+136))
		U = rW
		goto L
	}
	rV = *(*int32)(unsafe.Add(a, uint32(h)+48))
	jT = rV + 1
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = jT
	U = jT
	goto L
em:
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = jV - b2
	jW = *(*int32)(unsafe.Add(a, uint32(h)+36))
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = jW + b2
	U = jW
	goto L
en:
	rX = Fn20420(m, f, 73, -1, U)
	a = m.M
	rY = m.ExcPending
	if rY != 0 {
		goto a
	}
	goto es
eo:
	rZ = Fn20421(m, f, 96, a0, aD, U)
	a = m.M
	r0 = m.ExcPending
	if r0 != 0 {
		goto a
	}
	goto ep
eq:
	jY = 25704920
	goto er
et:
	Fn20658(m, h, fq, j)
	a = m.M
	sh = m.ExcPending
	if sh != 0 {
		goto a
	}
	goto eu
ev:
	Fn20560(m, f, j, fq)
	a = m.M
	si = m.ExcPending
	if si != 0 {
		goto a
	}
	goto ew
ex:
	if U == 0 {
		goto h
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(h)+19)))
	if 7 < uint32(fs) {
		goto h
	}
	sl = fs + 1
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(sl)
	*(*int32)(unsafe.Add(a, uint32(h+fs<<2)+136)) = U
	goto h
ey:
	so = Fn20420(m, f, 77, 0, bm)
	a = m.M
	sp = m.ExcPending
	if sp != 0 {
		goto a
	}
	goto ez
eA:
	if bo == 0 {
		goto fq
	}
	if aN != 0 {
		goto R
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(a1+aD<<4)+8))
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(jZ))))
	if ss != 122 {
		goto aK
	}
	j0 = 1
	st = int32(*(*uint8)(unsafe.Add(a, uint32(j)+43)))
	if st == j0 {
		goto aK
	}
	su = *(*int32)(unsafe.Add(a, uint32(S)+188))
	sv = Fn20421(m, f, 129, su, T, bT)
	a = m.M
	sw = m.ExcPending
	if sw != 0 {
		goto a
	}
	dd = j0
	goto M
R:
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(j)+43)))
	if sy != 1 {
		goto fr
	}
	sI = *(*int32)(unsafe.Add(a, uint32(f)+108))
	sJ = Fn20420(m, f, 51, T, sI+2)
	a = m.M
	sK = m.ExcPending
	if sK != 0 {
		goto a
	}
fs:
	sL = Fn20553(m, f, 13, T)
	a = m.M
	sM = m.ExcPending
	if sM != 0 {
		goto a
	}
	dd = 0
	goto M
fq:
	sq = Fn20421(m, f, 96, a0, aD, T)
	a = m.M
	sr = m.ExcPending
	if sr != 0 {
		goto a
	}
	goto R
aK:
	Fn20546(m, h, jZ, T)
	a = m.M
	sx = m.ExcPending
	if sx != 0 {
		goto a
	}
	goto R
fr:
	sz = Fn20553(m, f, 52, T)
	a = m.M
	sA = m.ExcPending
	if sA != 0 {
		goto a
	}
	sB = *(*int32)(unsafe.Add(a, uint32(S)+188))
	sC = Fn20421(m, f, 129, sB, T, bT)
	a = m.M
	sD = m.ExcPending
	if sD != 0 {
		goto a
	}
	sE = *(*int32)(unsafe.Add(a, uint32(f)+108))
	sF = *(*int32)(unsafe.Add(a, uint32(f)))
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(sF)+87)))
	if sG != 0 {
		goto ft
	}
	sH = *(*int32)(unsafe.Add(a, uint32(f)+104))
	j1 = sH + sz*20
fu:
	*(*int32)(unsafe.Add(a, uint32(j1)+8)) = sE
	goto fs
ft:
	j1 = 25704920
	goto fu
eB:
	j3 = 0
	sO = Fn20420(m, f, 77, j3, T)
	a = m.M
	sP = m.ExcPending
	if sP != 0 {
		goto a
	}
	dd = j3
	goto M
eC:
	Fn20658(m, h, T+1, j)
	a = m.M
	sV = m.ExcPending
	if sV != 0 {
		goto a
	}
	goto eD
eE:
	ft = 0
	j4 = *(*int32)(unsafe.Add(a, uint32(j)+52))
	if j4 == ft {
		fu = ft
		goto aL
	}
	de = j4
fv:
	sX = *(*int32)(unsafe.Add(a, uint32(de)))
	if bl == sX {
		goto fw
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(de)+24))
	if j5 != 0 {
		de = j5
		goto fv
	}
	fu = ft
aL:
	Fn20648(m, h, j)
	a = m.M
	sY = m.ExcPending
	if sY != 0 {
		goto a
	}
	sZ = int32(*(*int16)(unsafe.Add(a, uint32(j)+34)))
	s0 = Fn20544(m, f, 7, 1, sZ+2, bm, fu, -12)
	a = m.M
	s1 = m.ExcPending
	if s1 != 0 {
		goto a
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if 0 < j6 {
		goto fx
	}
fy:
	j8 = *(*int32)(unsafe.Add(a, uint32(h)+120))
	if j8 != 0 {
		goto fz
	}
	fv = h
fA:
	s3 = int32(*(*uint16)(unsafe.Add(a, uint32(fv)+27)))
	s4 = s3 | 2
	*(*uint16)(unsafe.Add(a, uint32(fv)+27)) = uint16(s4)
	goto aE
fw:
	fu = de
	goto aL
fx:
	s2 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if bj == 11 {
		goto fB
	}
	j7 = bj
fC:
	*(*uint16)(unsafe.Add(a, uint32(s2+j6*20-18))) = uint16(j7)
	goto fy
fB:
	j7 = 2
	goto fC
fz:
	fv = j8
	goto fA
eF:
	fx = 0
	Fn20661(m, h, j, fx, bm, fx, fx)
	a = m.M
	s7 = m.ExcPending
	if s7 != 0 {
		goto a
	}
	goto eG
eH:
	s9 = *(*int32)(unsafe.Add(a, uint32(f)+224))
	kb = s9
	goto eI
eJ:
	tb = Fn20420(m, f, 88, bn, 1)
	a = m.M
	tc = m.ExcPending
	if tc != 0 {
		goto a
	}
	goto eK
eL:
	kc = 2
	td = int32(*(*int16)(unsafe.Add(a, uint32(j)+34)))
	Fn20659(m, h, c6, 128, 0, kc, j, c5-td-kc, bj, b1)
	a = m.M
	te = m.ExcPending
	if te != 0 {
		goto a
	}
	goto eM
eN:
	tg = Fn20420(m, f, 40, a0, c8)
	a = m.M
	th = m.ExcPending
	if th != 0 {
		goto a
	}
	ti = *(*int32)(unsafe.Add(a, uint32(f)+108))
	tj = *(*int32)(unsafe.Add(a, uint32(f)))
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(tj)+87)))
	if tk != 0 {
		goto fD
	}
	tl = *(*int32)(unsafe.Add(a, uint32(f)+104))
	kd = tl + c9*20
fE:
	*(*int32)(unsafe.Add(a, uint32(kd)+8)) = ti
	tm = Fn20553(m, f, 124, a0)
	a = m.M
	tn = m.ExcPending
	if tn != 0 {
		goto a
	}
	a3 = h
	b3 = c4
	b4 = aN
	b5 = bi
	b6 = bR
	b7 = bk
	df = f
	b8 = bS
	b9 = S
	ca = bl
	cb = bn
	cc = a1
	goto l
fD:
	kd = 25704920
	goto fE
eO:
	ke = 25704920
	goto eP
aX:
	Fn20479(m, q, di)
	a = m.M
	tB = m.ExcPending
	if tB != 0 {
		goto a
	}
	goto aY
aZ:
	Fn20387(m, q, dg, 1)
	a = m.M
	tC = m.ExcPending
	if tC != 0 {
		goto a
	}
	goto a0
W:
	tL = *(*int32)(unsafe.Add(a, _consts[50]))
	if tL != 0 {
		goto fF
	}
fG:
	tT = *(*int32)(unsafe.Add(a, _consts[51]))
	m.T0[tT].(func(*base.Module, int32))(m, X)
	a = m.M
	tU = m.ExcPending
	if tU != 0 {
		goto a
	}
	goto f
X:
	tJ = *(*int32)(unsafe.Add(a, uint32(q)+528))
	if tJ == 0 {
		goto W
	}
	Fn19923(m, q, X)
	a = m.M
	tK = m.ExcPending
	if tK != 0 {
		goto a
	}
	goto f
a1:
	tG = *(*int32)(unsafe.Add(a, uint32(q)+344))
	*(*int32)(unsafe.Add(a, uint32(X))) = tG
	*(*int32)(unsafe.Add(a, uint32(q)+344)) = X
	goto f
fF:
	tM = *(*int32)(unsafe.Add(a, _consts[52]))
	tN = m.T0[tM].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	tO = m.ExcPending
	if tO != 0 {
		goto a
	}
	tP = 25704416
	tQ = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = tQ - tN
	tR = 25704452
	tS = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = tS - 1
	goto fG
Y:
	t0 = *(*int32)(unsafe.Add(a, uint32(q)+528))
	if t0 != 0 {
		goto fH
	}
	t2 = *(*int32)(unsafe.Add(a, _consts[50]))
	if t2 != 0 {
		goto fI
	}
fJ:
	ua = *(*int32)(unsafe.Add(a, _consts[51]))
	m.T0[ua].(func(*base.Module, int32))(m, W)
	a = m.M
	ub = m.ExcPending
	if ub != 0 {
		goto a
	}
	goto j
a2:
	tX = *(*int32)(unsafe.Add(a, uint32(q)+344))
	*(*int32)(unsafe.Add(a, uint32(W))) = tX
	*(*int32)(unsafe.Add(a, uint32(q)+344)) = W
	goto j
fH:
	Fn19923(m, q, W)
	a = m.M
	t1 = m.ExcPending
	if t1 != 0 {
		goto a
	}
	goto j
fI:
	t3 = *(*int32)(unsafe.Add(a, _consts[52]))
	t4 = m.T0[t3].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	t5 = m.ExcPending
	if t5 != 0 {
		goto a
	}
	t6 = 25704416
	t7 = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = t7 - t4
	t8 = 25704452
	t9 = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = t9 - 1
	goto fJ
}
func Fn21604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var t, tN, b, tO, df, ix, tP, dg, tQ, tR, tS, iy, bc, iz, A, tT int32
	var tU, tV, iA, tW, tX, dh, iB, tY, tZ, aD, bd, t0, iC, Z, t1, iD int32
	var be, t2, iE, di, iF, t3, iG, t4, t5, t6, t7, t8, iH, t9, dj, ua int32
	var iI, ub, uc, dk, ud, j, ue, B, uf, ug, u, uh, ui, iJ, uj, uk int32
	var ul, um, af, ag, un, uo, up, iK, uq, aE, iL, ur, aF, dl, iM, dm int32
	var iN, us, ut, uu, iO, uv, uw, iP, ux, uy, iQ, uz, uA, uB, iR, dn int32
	var uC, J, iS, uD, C, uE, iT, uF, uG, iU, uH, do, uI, uJ, uK, dp int32
	var iV, uL, uM, uN, iW, uO, uP, uQ, bf, uR, uS, uT, iX, uU, uV, uW int32
	var uX, iY, uY, uZ, iZ, u0, u1, i0, u2, u3, u4, u5, u6, i1, u7, u8 int32
	var u9, va, s, i2, vb, i3, vc, i4, i5, i6, vd, ve, vf, vg, ah, i7 int32
	var vh, vi, vj, i8, vk, v, i9, vl, vm, vn, dq, ja, jb, jc, vo, vp int32
	var vq, vr, vs, vt, jd, vu, vv, vw, vx, vy, vz, K, aG, vA, vB, vC int32
	var vD, vE, vF, vG, vH, vI, je, vJ, vK, vL, k, vM, vN, vO, vP, vQ int32
	var vR, jf, bg, vS, jg, jh, ji, bh, vT, jj, dr, vU, vV, vW, jk, vX int32
	var vY, vZ, jl, v0, v1, v2, v3, v4, v5, v6, v7, v8, v9, wa, wb, jm int32
	var wc, jn, jo, jp, wd, we, jq, bi, wf, jr, ds, js, wg, jt, wh, ju int32
	var wi, wj, wk, wl, wm, wn, jv, wo, dt, wp, wq, wr, ws, jw, wt, wu int32
	var wv, ww, bj, du, n, wx, wy, wz, wA, wB, wC, wD, wE, wF, jx, wG int32
	var wH, jy, wI, wJ, jz, wK, wL, wM, wN, wO, wP, wQ, wR, wS, wT, wU int32
	var wV, wW, wX, wY, wZ, w0, w1, jA, w2, w3, w4, w5, w6, w7, aH, dv int32
	var jB, jC, w8, w9, jD, xa, xb, xc, xd, xe, xf, bk, xg, xh, xi, xj int32
	var xk, xl, jE, xm, xn, xo, jF, xp, dw, jG, jH, i, jI, jJ, dx, ai int32
	var dy, aI, jK, dz, jL, jM, bl, bm, jN, jO, xq, jP, aj, xr, jQ, jR int32
	var jS, jT, xs, jU, jV, xt, jW, jX, jY, dA, xu, jZ, j0, xv, j1, j2 int32
	var dB, j3, j4, dC, aJ, j5, ak, bn, dD, dE, dF, j6, xw, xx, xy, j7 int32
	var dG, dH, bo, j8, bp, bq, br, xz, xA, xB, j9, bs, ka, xC, bt, xD int32
	var al, bu, dI, dJ, dK, kb, xE, xF, xG, kc, dL, dM, bv, kd, bw, bx int32
	var by, xH, xI, xJ, ke, bz, kf, dN, dO, kg, xK, aK, kh, ki, kj, kk int32
	var xL, kl, km, kn, ko, xM, kp, kq, kr, ks, kt, ku, kv, kw, bA, kx int32
	var ky, dP, kz, am, kA, xN, bB, dQ, kB, kC, kD, kE, xO, bC, kF, kG int32
	var kH, kI, xP, kJ, xQ, xR, kK, kL, xS, kM, dR, xT, xU, aa, xV, dS int32
	var an, kN, kO, kP, xW, bD, aL, F, dT, kQ, xX, xY, kR, kS, xZ, x0 int32
	var x1, x2, x3, kT, x4, x5, x6, x7, x8, x9, ya, bE, kU, kV, kW, yb int32
	var kX, yc, yd, ye, kY, yf, bF, kZ, yg, yh, yi, k0, yj, yk, yl, ym int32
	var k1, yn, k2, dU, dV, dW, dX, k3, yo, yp, yq, k4, dY, dZ, bG, k5 int32
	var d0, d1, d2, yr, ys, yt, bH, d3, aM, k6, k7, bI, c, f, d4, k8 int32
	var bJ, d5, bK, k9, ao, la, yu, bL, d6, lb, lc, ld, le, yv, bM, lf int32
	var lg, lh, li, lj, yw, yx, yy, lk, yz, yA, w, bN, d7, d8, yB, aN int32
	var ll, lm, ln, lo, yC, lp, lq, ap, lr, yD, bO, d9, ls, lt, lu, lv int32
	var yE, bP, lw, lx, bQ, yF, yG, yH, yI, ab, ly, lz, yJ, lA, lB, lC int32
	var yK, lD, lE, lF, yL, lG, lH, lI, yM, lJ, ea, eb, yN, aO, lK, lL int32
	var lM, lN, yO, lO, lP, yP, lQ, lR, yQ, ec, ed, yR, aP, lS, lT, lU int32
	var lV, yS, lW, lX, lY, lZ, yT, l6, yU, l7, l8, yV, l9, ma, yW, mb int32
	var mc, md, yX, me, mf, mg, mh, mi, mj, mk, bR, ml, mm, ee, mn, yY int32
	var mo, mp, yZ, aq, y0, mq, mr, y1, ms, mt, y2, ef, mu, mv, mw, mx int32
	var y3, my, eg, eh, y4, aQ, mz, mA, mB, mC, y5, mD, mE, G, mF, mG int32
	var y6, mH, ar, mI, y7, bS, ei, mJ, mK, mL, mM, y8, bT, mN, mO, mP int32
	var y9, ej, mQ, mR, za, zb, ek, el, mS, mT, zc, as, aR, mU, em, zd int32
	var mV, mW, en, eo, mX, mY, ze, ep, eq, mZ, bU, er, bV, m0, at, m1 int32
	var zf, bW, es, m2, m3, m4, m5, zg, bX, m6, m7, m8, m9, na, zh, zi int32
	var zj, bY, nb, nc, nd, zk, zl, zm, ne, nf, zn, ng, nh, ni, nj, nk int32
	var nl, nm, bZ, nn, no, et, np, zo, nq, nr, b0, ns, zp, eu, nt, nu int32
	var nv, nw, zq, nx, ev, ew, zr, aS, ny, nz, nA, nB, zs, nC, nD, L int32
	var zt, zu, b1, b2, au, aT, zv, zw, ex, ac, zx, av, ey, zy, x, zz int32
	var ez, nE, nF, zA, aU, zB, zC, zD, zE, nG, zF, zG, zH, zI, zJ, b3 int32
	var z, nH, b4, eA, nI, zK, nJ, zL, zM, nK, zN, nL, zO, nM, zP, zQ int32
	var zR, aV, nN, nO, zS, nP, zT, zU, nQ, g, b5, zV, zW, nR, eB, eC int32
	var eD, eE, nS, zX, zY, zZ, nT, eF, eG, b6, nU, eH, eI, eJ, z0, z1 int32
	var z2, b7, z3, b8, b9, nV, nW, nX, z4, nY, nZ, n0, z5, z6, eK, n1 int32
	var n2, z7, eL, eM, n3, z8, n4, eN, n5, z9, n6, eO, eP, eQ, eR, n7 int32
	var Aa, Ab, Ac, n8, eS, eT, ca, n9, eU, eV, eW, Ad, Ae, Af, cb, Ag int32
	var Ah, eX, oa, Ai, aW, ob, oc, od, oe, of, og, cc, oh, oi, eY, eZ int32
	var Aj, Ak, Al, Am, An, cd, Ao, oj, Ap, Aq, ok, Ar, e0, ol, om, on int32
	var oo, As, op, oq, or, At, os, Au, Av, ot, e1, e2, e3, e4, ou, Aw int32
	var Ax, Ay, ov, e5, e6, ce, ow, e7, e8, e9, Az, AA, AB, cf, fa, fb int32
	var AC, aX, ox, oy, oz, oA, AD, oB, oC, oD, oE, AE, oF, fc, fd, AF int32
	var aY, oG, oH, oI, oJ, AG, aw, oK, AH, cg, fe, oL, oM, oN, oO, AI int32
	var ch, oP, oQ, AJ, AK, ci, AL, ff, oR, AM, AN, AO, AP, AQ, AR, AS int32
	var oS, fg, fh, fi, fj, oT, AT, AU, AV, oU, fk, fl, cj, oV, fm, fn int32
	var fo, AW, AX, AY, ck, oW, cl, N, AZ, o, A0, A1, oX, oY, fp, cm int32
	var A2, A3, A4, A5, oZ, A6, o0, o1, o2, O, A7, A8, A9, Ba, Bb, Bc int32
	var o3, fq, fr, fs, ft, o4, Bd, Be, Bf, o5, fu, fv, cn, o6, fw, fx int32
	var fy, Bg, Bh, Bi, co, o7, cp, P, Bj, p, Bk, Bl, o8, o9, fz, cq int32
	var Bm, Bn, Bo, Bp, pa, Bq, pb, pc, pd, Q, aZ, Br, Bs, Bt, Bu, Bv int32
	var pe, Bw, Bx, R, By, Bz, pf, fA, fB, fC, fD, pg, BA, BB, BC, ph int32
	var fE, fF, cr, pi, fG, fH, fI, BD, BE, BF, cs, pj, fJ, fK, pk, pl int32
	var BG, pm, pn, po, pp, pq, pr, ps, ct, pt, pu, fL, pv, BH, BI, BJ int32
	var BK, BL, BM, BN, pw, fM, fN, fO, fP, px, BO, BP, BQ, py, fQ, fR int32
	var cu, pz, fS, fT, fU, BR, BS, BT, cv, pA, BU, BV, BW, BX, pB, fV int32
	var fW, fX, fY, pC, BY, BZ, B0, pD, fZ, f0, cw, pE, f1, f2, f3, B1 int32
	var B2, B3, cx, l, pF, B4, B5, pG, f4, f5, f6, f7, pH, B6, B7, B8 int32
	var pI, f8, f9, cy, pJ, ga, gb, gc, B9, Ca, Cb, cz, pK, cA, S, Cc int32
	var q, Cd, Ce, pL, pM, gd, cB, Cf, Cg, Ch, Ci, pN, Cj, pO, pP, pQ int32
	var T, pR, Ck, Cl, Cm, Cn, Co, pS, Cp, Cq, Cr, pT, Cs, Ct, pU, ge int32
	var gf, gg, gh, pV, Cu, Cv, Cw, pW, gi, gj, cC, pX, gk, gl, gm, Cx int32
	var Cy, Cz, cD, pY, cE, U, CA, r, CB, CC, pZ, p0, gn, cF, CD, CE int32
	var CF, CG, p1, CH, p2, p3, p4, V, CI, CJ, CK, CL, CM, p5, CN, CO int32
	var CP, CQ, p6, gp, gq, gr, gs, p7, CR, CS, CT, p8, gt, gu, cG, p9 int32
	var gv, gw, gx, CU, CV, CW, cH, gy, gz, CX, a0, qa, qb, qc, qd, CY int32
	var qe, qf, qg, qh, CZ, qi, gA, gB, C0, a1, qj, qk, ql, qm, C1, ax int32
	var qn, C2, cI, gC, qo, qp, qq, qr, C3, cJ, qs, qt, C4, C5, gD, C6 int32
	var C7, C8, C9, Da, Db, qu, gE, gF, gG, gH, qv, Dc, Dd, De, qw, gI int32
	var gJ, cK, qx, gK, gL, gM, Df, Dg, Dh, cL, qy, Di, gN, qz, qA, Dj int32
	var Dk, Dl, Dm, a2, Dn, qB, qC, qD, qE, qF, qG, cM, qH, qI, Do, Dp int32
	var Dq, qJ, gO, gP, gQ, gR, qK, Dr, Ds, Dt, qL, gS, gT, cN, qM, gU int32
	var gV, gW, Du, Dv, Dw, cO, qN, Dx, Dy, W, gX, qO, Dz, DA, DB, DC int32
	var qP, DD, qQ, gY, gZ, qR, DE, DF, DG, qS, qT, qU, qV, DH, g0, DI int32
	var DJ, cP, DK, DL, DM, qW, DN, DO, DP, DQ, qX, DR, DS, DT, DU, qY int32
	var DV, qZ, g1, g2, g3, g4, q0, DW, DX, DY, q1, g5, g6, cQ, q2, g7 int32
	var g8, g9, DZ, D0, D1, cR, ha, D2, a3, cS, D3, d, D4, a4, D5, hb int32
	var D6, q3, hc, D7, cT, cU, hd, q4, D8, he, q5, q6, q7, D9, q8, q9 int32
	var Ea, hf, ra, rb, rc, Eb, rd, cV, hg, cW, re, rf, Ec, hh, rg, rh int32
	var ri, rj, Ed, rk, rl, Ee, hi, rm, rn, Ef, Eg, hj, hk, ro, rp, Eh int32
	var ay, a5, rq, hl, Ei, rr, rs, hm, hn, rt, ru, Ej, ho, hp, rv, cX int32
	var hq, cY, rw, rx, ry, rz, Ek, El, Em, rA, En, rB, rC, rD, rE, rF int32
	var rG, rH, cZ, rI, rJ, hr, rK, rL, rM, rN, Eo, Ep, Eq, rO, hs, rP int32
	var Er, Es, Et, Eu, c0, ht, hu, Ev, Ew, Ex, Ey, rQ, c1, Ez, EA, EB int32
	var EC, ED, H, EE, rR, EF, EG, EH, EI, EJ, X, EK, rS, hv, hw, hx int32
	var hy, rT, EL, EM, EN, rU, hz, hA, c2, rV, hB, hC, hD, EO, EP, EQ int32
	var c3, rW, ER, ES, rX, rY, ET, EU, EV, EW, EX, EY, EZ, E0, E1, rZ int32
	var hE, hF, hG, hH, r0, E2, E3, E4, r1, hI, hJ, c4, r2, hK, hL, hM int32
	var E5, E6, E7, c5, r3, E8, E9, Fa, Fb, r4, hN, hO, hP, hQ, r5, Fc int32
	var Fd, Fe, r6, hR, hS, c6, r7, hT, hU, hV, Ff, Fg, Fh, c7, hW, hX int32
	var Fi, a6, r8, r9, sa, sb, Fj, sc, sd, se, sf, Fk, sg, hY, hZ, Fl int32
	var a7, sh, si, sj, sk, Fm, az, sl, Fn, c8, h0, sm, sn, so, sp, Fo int32
	var c9, sq, sr, Fp, Fq, h1, Fr, Fs, Ft, Fu, Fv, e, Fw, ss, h2, h3 int32
	var h4, h5, st, Fx, Fy, Fz, su, h6, h7, da, sv, h8, h9, ia, FA, FB int32
	var FC, db, ib, ic, FD, a8, sw, sx, sy, sz, FE, sA, sB, sC, sD, FF int32
	var sE, id, ie, FG, a9, sF, sG, sH, sI, FH, aA, sJ, FI, dc, ig, sK int32
	var sL, sM, sN, FJ, dd, sO, sP, sQ, FK, FL, ad, FM, FN, sR, FO, FP int32
	var FQ, FR, FS, FT, FU, FV, FW, sS, FX, FY, FZ, F0, F1, F2, sT, F3 int32
	var F4, sU, sV, sW, F5, F6, F7, ae, y, D, E, ih, F8, sX, sY, ii int32
	var sZ, F9, Ga, ij, ik, Gb, Gc, h int32
	var s0, s1, aB, aC, s2, Gd, Ge, Gf, s3, Gg, Gh, s4, ba, s5, Gi, bb int64
	var Gj, Gk, s6, s7, il, s8, Gl, s9, Gm, ta, Gn, tb, im, tc, Go, td int64
	var Gp, Y, te, in, tf, Gq, tg, th, ti, de, I, tj, Gr, tk, io, tl int64
	var ip, tm, Gs, tn, Gt, to, tp, Gu, tq, tr, ts, iq, tt, Gv, tu, Gw int64
	var Gx, Gy, tv, tw, ir, tx, Gz, ty, tz, tA, is, tB, GA, tC, GB, it int64
	var tD, tE, tF, tG, GC, tH, tI, iu, tJ, GD, tK, iv, iw, tL, tM int64
	_, _, _, _, _, _ = v8, xD, zB, AQ, Dn, D5
	t = 0
	tN = m.G0
	b = tN - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l5))) = t
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch tO - 10 {
	case 0, 3:
		goto ct
	default:
	}
	jE = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = jE + 1
	if jE != 0 {
		bF = 4
		goto V
	}
	xm = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+197)) = uint8(xm)
	xn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	xo = *(*int32)(unsafe.Add(a, uint32(xn)+36))
	s6 = *(*int64)(unsafe.Add(a, uint32(xo)+8))
	if s6&3221225475 != 0 {
		goto cu
	}
	if s6&262144 == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l1
	dN = b + 92
	dO = b - -64
	kg = 32
	xK = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int64)(unsafe.Add(a, uint32(dO))) = 0
	aK = 0
cv:
	kh = aK + xK
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(kh))))
	if ki == 0 {
		goto a0
	}
	if ki == kg {
		goto a0
	}
	kj = 1
	kk = aK + kj
	if uint32(kk) <= uint32(kg) {
		aK = kk
		goto cv
	}
	kl = kj
cw:
	km = kl
cx:
	if km != 0 {
		goto I
	}
	kn = b + 92
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	xM = int32(*(*uint8)(unsafe.Add(a, uint32(ko))))
	if xM == 32 {
		goto cy
	}
	kp = 5
cz:
	if kp != 0 {
		goto I
	}
	kq = b + 92
	kr = b + 80
	s7 = 0
	*(*int64)(unsafe.Add(a, uint32(kr))) = s7
	ks = 8
	kt = *(*int32)(unsafe.Add(a, uint32(kq)))
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(kt))))
	if uint32((ku-58)&255) < 246 {
		dP = ks
		goto a1
	}
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(ku)+uint32(_consts[55]))))
	if kv == 0 {
		dP = ks
		goto a1
	}
	kw = kv
	bA = kt + 1
	il = s7
cA:
	s8 = base.I64_extend_i32_u(kw) & 15
	Gl = base.I64_div_s(999-s8, int64(10))
	if Gl < il {
		goto cB
	}
	s9 = il*10 + s8
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if uint32((kx-58)&255) < 246 {
		goto cC
	}
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(kx)+uint32(_consts[55]))))
	if ky != 0 {
		kw = ky
		bA = bA + 1
		il = s9
		goto cA
	}
cC:
	*(*int32)(unsafe.Add(a, uint32(kq))) = bA
	*(*int64)(unsafe.Add(a, uint32(kr))) = s9
	dP = 0
a1:
	kz = dP
cD:
	if kz != 0 {
		goto I
	}
	am = b - -64
	kA = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if kA == 0 {
		goto X
	}
	xN = *(*int32)(unsafe.Add(a, uint32(am)))
	bB = kA - 1
	dQ = xN
cE:
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	if base.B2i32(kB != 32)&base.B2i32(kB != 9) == 0 {
		goto cF
	}
	xO = *(*int32)(unsafe.Add(a, uint32(am)))
	bC = bB
cG:
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(bC+xO))))
	if base.B2i32(kF != 32)&base.B2i32(kF != 9) != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = bC
	kG = bC - 1
	if kG != -1 {
		bC = kG
		goto cG
	}
X:
	kH = b - -64
	kI = 9212084
	xP = *(*int32)(unsafe.Add(a, uint32(kH)+4))
	kJ = Fn28022(m, kI)
	a = m.M
	if xP != kJ {
		goto cH
	}
	xQ = *(*int32)(unsafe.Add(a, uint32(kH)))
	xR = Fn28025(m, xQ, kI, kJ)
	a = m.M
	kK = base.B2i32(xR == 0)
cI:
	if kK == 0 {
		goto I
	}
	kL = 11
	*(*uint8)(unsafe.Add(a, uint32(l0)+197)) = uint8(kL)
	xS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	kM = kL
	dR = xS
cJ:
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = dR
	bD = dR
	aL = kM
cK:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	if dT == 0 {
		goto a2
	}
	kQ = 10
	if uint32((dT-kQ)&255) < uint32(kQ) {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	xX = base.I32_div_u_s(dT, int32(10))
	*(*int32)(unsafe.Add(a, uint32(b))) = xX
	Fn21514(m, l0, 9242132, b)
	a = m.M
	xY = m.ExcPending
	if xY != 0 {
		goto a
	}
	h = 8
d:
	m.G0 = b + 96
	return h
Y:
	Gb = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = Gb + ik
	Fn21972(m, b - -64)
	a = m.M
	Gc = m.ExcPending
	if Gc != 0 {
		goto a
	}
	h = ij
	goto d
h:
	if bd != 0 {
		goto cL
	}
	ii = y
cM:
	if E == 0 {
		ij = ii
		ik = D
		goto Y
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F9 = int32(*(*uint16)(unsafe.Add(a, uint32(sZ)+488)))
	Ga = F9 | 4
	*(*uint16)(unsafe.Add(a, uint32(sZ)+488)) = uint16(Ga)
	ij = ii
	ik = D
	goto Y
k:
	y = 0
	D = t
	E = ae
	goto h
a3:
	y = 22
	D = t
	E = K
	goto h
ct:
	df = b - -64
	*(*int32)(unsafe.Add(a, uint32(df)+12)) = l2 + 1
	*(*int32)(unsafe.Add(a, uint32(df)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(df))) = 0
	ix = Fn22169(m, b - -64, l1, l2)
	a = m.M
	tP = m.ExcPending
	if tP != 0 {
		goto a
	}
	if ix != 0 {
		h = ix
		goto d
	}
	dg = l0 + 1560
	tQ = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	if tQ != 0 {
		goto cN
	}
cO:
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = 0
	iy = b - -64
	bc = *(*int32)(unsafe.Add(a, uint32(iy)))
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+198)))
	if tT != 3 {
		goto J
	}
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+197)))
	if tU == 20 {
		goto J
	}
	tV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if tV&8 == 0 {
		goto J
	}
	iA = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if iA != 0 {
		goto cP
	}
cQ:
	Fn21517(m, l0, 9196255, 0)
	a = m.M
	tX = m.ExcPending
	if tX != 0 {
		goto a
	}
J:
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if bc == 0 {
		aD = dh
		bd = bc
		goto a4
	}
	if 199 < dh {
		aD = dh
		bd = bc
		goto a4
	}
	iB = Fn21597(m, l0, bc, iz)
	a = m.M
	tY = m.ExcPending
	if tY != 0 {
		goto a
	}
	if iB != 0 {
		ij = iB
		ik = t
		goto Y
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	aD = tZ
	bd = 0
a4:
	if aD <= 99 {
		goto cR
	}
	iC = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	if uint32(aD) <= 199 {
		goto cS
	}
	vn = iC & 65534
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(vn)
	dq = *(*int32)(unsafe.Add(a, uint32(A)+440))
	ja = dq & 8192
	if ja != 0 {
		goto cT
	}
	jc = dq
cU:
	Gd = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	if Gd != -1 {
		goto f
	}
	if jc&4 != 0 {
		goto f
	}
	vo = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	if vo&4096 != 0 {
		goto f
	}
	vp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+197)))
	if vp != 11 {
		goto f
	}
	vq = *(*int32)(unsafe.Add(a, uint32(A)+36))
	vr = int32(*(*uint8)(unsafe.Add(a, uint32(vq)+10)))
	if vr&4 != 0 {
		goto f
	}
	vs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2075)))
	if vs == 5 {
		goto f
	}
	vt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if vt&8 == 0 {
		goto a5
	}
	jd = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if jd != 0 {
		goto cV
	}
cW:
	Fn21517(m, l0, 8885135, 0)
	a = m.M
	vv = m.ExcPending
	if vv != 0 {
		goto a
	}
a5:
	if A == 0 {
		goto f
	}
	switch int32(2) {
	case 0:
		goto cX
	case 1:
		goto cY
	case 2:
		goto cZ
	default:
	}
f:
	K = int32(uint32(ja) >> 13)
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	vA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+198)))
	if vA == 1 {
		goto c0
	}
	if aG < 400 {
		goto K
	}
	vC = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	if vC&524288 == 0 {
		goto K
	}
	Ge = *(*int64)(unsafe.Add(a, uint32(l0)+1880))
	if Ge == 0 {
		goto a6
	}
	if aG != 416 {
		goto a6
	}
	vD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2075)))
	if vD == 0 {
		goto K
	}
a6:
	switch aG - 401 {
	case 0:
		goto c1
	default:
	case 6:
		goto c2
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aG
	Fn21514(m, l0, 8962024, b+48)
	a = m.M
	vI = m.ExcPending
	if vI == 0 {
		goto a3
	}
a:
	return 0
cN:
	tR = *(*int32)(unsafe.Add(a, uint32(dg)))
	tS = 0
	*(*uint8)(unsafe.Add(a, uint32(tR))) = uint8(tS)
	goto cO
cP:
	tW = *(*int32)(unsafe.Add(a, uint32(iA)+4))
	if tW <= 0 {
		goto J
	}
	goto cQ
cR:
	Fn21514(m, l0, 8799962, 0)
	a = m.M
	t0 = m.ExcPending
	if t0 != 0 {
		goto a
	}
	y = 1
	D = t
	E = 0
	goto h
cS:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = Z
	t1 = iC | 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(t1)
	switch aD - 100 {
	case 0:
		goto c3
	case 1:
	default:
		y = Z
		D = t
		E = Z
		goto h
	}
	t5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	if t5 != 11 {
		goto c4
	}
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+198)))
	t8 = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+198)) = uint8(t8)
	iH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t9 = *(*int32)(unsafe.Add(a, uint32(iH)+440))
	*(*int32)(unsafe.Add(a, uint32(iH)+440)) = t9 & -8193
	dj = 1
	if t7 == dj {
		goto c5
	}
	vl = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	vm = vl & 65534
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(vm)
	ae = dj
	goto k
c3:
	iD = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if iD != 0 {
		goto c6
	}
c7:
	di = 0
c8:
	if di == 0 {
		ae = Z
		goto k
	}
	iF = *(*int32)(unsafe.Add(a, uint32(di)+8))
	t3 = *(*int32)(unsafe.Add(a, uint32(iF)+32))
	if t3 == 0 {
		ae = Z
		goto k
	}
	iG = 0
	*(*int32)(unsafe.Add(a, uint32(iF)+32)) = iG
	Fn21725(m, l0, iG)
	a = m.M
	t4 = m.ExcPending
	if t4 != 0 {
		goto a
	}
	ae = Z
	goto k
c6:
	be = iD
c9:
	t2 = *(*int32)(unsafe.Add(a, uint32(be)))
	if t2 == 23804708 {
		goto da
	}
	iE = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if iE != 0 {
		be = iE
		goto c9
	}
	goto c7
da:
	di = be
	goto c8
c4:
	Fn21514(m, l0, 9206630, 0)
	a = m.M
	t6 = m.ExcPending
	if t6 != 0 {
		goto a
	}
	y = 8
	D = t
	E = Z
	goto h
c5:
	ua = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ua&8 == 0 {
		goto a7
	}
	iI = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if iI != 0 {
		goto db
	}
dc:
	Fn21517(m, l0, 8484734, 0)
	a = m.M
	uc = m.ExcPending
	if uc != 0 {
		goto a
	}
a7:
	dk = 0
	ud = m.G0
	j = ud - 48
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = dk
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = dk
	ue = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = Fn22008(m, ue, 8673841)
	a = m.M
	uf = m.ExcPending
	if uf != 0 {
		goto a
	}
	if B == 0 {
		goto dd
	}
	aE = B + 96
	iL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if iL != 0 {
		goto de
	}
df:
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = 0
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = aC
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = aC
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(B)+44)) = aC
	*(*int64)(unsafe.Add(a, uint32(B)+52)) = aC
	*(*int32)(unsafe.Add(a, uint32(B)+80)) = 0
	*(*int64)(unsafe.Add(a, uint32(B)+72)) = aC
	us = int32(*(*uint8)(unsafe.Add(a, uint32(B)+89)))
	ut = us & 254
	*(*uint8)(unsafe.Add(a, uint32(B)+89)) = uint8(ut)
dg:
	uu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if uu&8 == 0 {
		goto a8
	}
	iO = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if iO != 0 {
		goto dh
	}
di:
	Fn21517(m, l0, 8484695, 0)
	a = m.M
	uw = m.ExcPending
	if uw != 0 {
		goto a
	}
a8:
	iP = Fn21888(m, j+44, l0, 23809384, 4)
	a = m.M
	ux = m.ExcPending
	if ux != 0 {
		goto a
	}
	if iP != 0 {
		s = iP
		goto l
	}
	uy = *(*int32)(unsafe.Add(a, uint32(j)+44))
	iQ = Fn21891(m, l0, uy)
	a = m.M
	uz = m.ExcPending
	if uz != 0 {
		goto a
	}
	if iQ != 0 {
		s = iQ
		goto l
	}
	uA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	uB = uA & 65534
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(uB)
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = 0
	iR = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	if iR&1 != 0 {
		goto dj
	}
	uT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1024)))
	if uT == 4 {
		goto dk
	}
dl:
	if l4 == 0 {
		goto a9
	}
	i1 = Fn21886(m, l0, 1, l3, l4)
	a = m.M
	u7 = m.ExcPending
	if u7 != 0 {
		goto a
	}
	if i1 != 0 {
		s = i1
		goto l
	}
a9:
	u8 = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+198)) = uint8(u8)
	u9 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	va = u9 & 65534
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(va)
	s = 0
l:
	i2 = *(*int32)(unsafe.Add(a, uint32(j)+44))
	if i2 != 0 {
		goto dm
	}
dn:
	i3 = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if i3 != 0 {
		goto do
	}
dp:
	i4 = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	i5 = i4 & 134217728
	if s != 0 {
		goto dq
	}
	ah = 0
	if i5 == ah {
		v = ah
		goto g
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if i7 != 0 {
		goto dr
	}
	vj = *(*int32)(unsafe.Add(a, _consts[56]))
	if vj <= 0 {
		v = ah
		goto g
	}
ds:
	if i4&1 != 0 {
		goto dt
	}
	i8 = 8726179
du:
	*(*int32)(unsafe.Add(a, uint32(j))) = i8
	Fn21528(m, l0, 8854043, j)
	a = m.M
	vk = m.ExcPending
	if vk != 0 {
		goto a
	}
	v = ah
g:
	m.G0 = j + 48
	if v != 0 {
		goto dv
	}
	i9 = l4
dw:
	y = v
	D = i9
	E = dj
	goto h
db:
	ub = *(*int32)(unsafe.Add(a, uint32(iI)+4))
	if ub <= 0 {
		goto a7
	}
	goto dc
dd:
	ug = *(*int32)(unsafe.Add(a, _consts[57]))
	u = m.T0[ug].(func(*base.Module, int32, int32) int32)(m, 1, 336)
	a = m.M
	uh = m.ExcPending
	if uh != 0 {
		goto a
	}
	if u == 0 {
		goto dx
	}
	ui = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ui&8 == 0 {
		goto L
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if iJ != 0 {
		goto dy
	}
	ul = *(*int32)(unsafe.Add(a, _consts[56]))
	if ul <= 0 {
		goto L
	}
dz:
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 65535
	Fn21528(m, l0, 8428220, j+32)
	a = m.M
	um = m.ExcPending
	if um != 0 {
		goto a
	}
L:
	af = u + 96
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = 0
	s0 = 0
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = s0
	*(*int64)(unsafe.Add(a, uint32(af))) = s0
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = 65535
	*(*int32)(unsafe.Add(a, uint32(af)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = 2
	ag = u + 128
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = 0
	s1 = 0
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = s1
	*(*int64)(unsafe.Add(a, uint32(ag))) = s1
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = 65535
	*(*int32)(unsafe.Add(a, uint32(ag)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = 2
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = aB
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = aB
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(u)+44)) = aB
	*(*int64)(unsafe.Add(a, uint32(u)+52)) = aB
	un = int32(*(*uint8)(unsafe.Add(a, uint32(u)+89)))
	uo = un & 254
	*(*uint8)(unsafe.Add(a, uint32(u)+89)) = uint8(uo)
	*(*int32)(unsafe.Add(a, uint32(u)+80)) = 0
	*(*int64)(unsafe.Add(a, uint32(u)+72)) = aB
	up = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iK = Fn22006(m, up, 8673841, u, 14794)
	a = m.M
	uq = m.ExcPending
	if uq != 0 {
		goto a
	}
	if iK == 0 {
		goto dg
	}
	v = iK
	goto g
dx:
	v = 27
	goto g
dy:
	uj = *(*int32)(unsafe.Add(a, uint32(iJ)+4))
	if uj <= 0 {
		goto L
	}
	uk = *(*int32)(unsafe.Add(a, _consts[56]))
	if 0 < uk {
		goto dz
	}
	goto L
de:
	ur = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	dl = iL
	dm = ur
	aF = dl
	iM = dm
dA:
	iN = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = iM
	if iN != 0 {
		dl = iN
		dm = aF
		aF = dl
		iM = dm
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	goto df
dh:
	uv = *(*int32)(unsafe.Add(a, uint32(iO)+4))
	if uv <= 0 {
		goto a8
	}
	goto di
dj:
	if l4 != 0 {
		goto dB
	}
dC:
	uR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+199)))
	uS = uR & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+199)) = uint8(uS)
	goto a9
dB:
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	uC = m.G0
	J = uC - 16
	m.G0 = J
	iS = 0
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = iS
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = iS
	uD = *(*int32)(unsafe.Add(a, _consts[57]))
	C = m.T0[uD].(func(*base.Module, int32, int32) int32)(m, 1, 32)
	a = m.M
	uE = m.ExcPending
	if uE != 0 {
		goto a
	}
	if C == 0 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 0
	s2 = 0
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = s2
	*(*int64)(unsafe.Add(a, uint32(C))) = s2
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = 16384
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = 3
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = int32(uint32(l4)>>14) + 1
	iT = Fn21344(m, C, l3, l4, J+8)
	a = m.M
	uF = m.ExcPending
	if uF != 0 {
		goto a
	}
	if iT != 0 {
		do = iT
		goto ba
	}
	uG = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uG != l4 {
		do = 2
		goto ba
	}
	iU = Fn21369(m, J+12, 25520680, C)
	a = m.M
	uH = m.ExcPending
	if uH != 0 {
		goto a
	}
	if iU == 0 {
		goto dE
	}
	do = iU
ba:
	Fn21339(m, C)
	a = m.M
	uI = m.ExcPending
	if uI != 0 {
		goto a
	}
	uJ = *(*int32)(unsafe.Add(a, _consts[58]))
	m.T0[uJ].(func(*base.Module, int32))(m, C)
	a = m.M
	uK = m.ExcPending
	if uK != 0 {
		goto a
	}
	bf = do
bb:
	m.G0 = J + 16
	if bf != 0 {
		s = bf
		goto l
	}
	goto dC
dD:
	bf = 27
	goto bb
dE:
	dp = *(*int32)(unsafe.Add(a, uint32(J)+12))
	iV = *(*int32)(unsafe.Add(a, uint32(dn+0)+192))
	if iV != 0 {
		goto dF
	}
	uM = *(*int32)(unsafe.Add(a, uint32(dn)+36))
	uN = int32(*(*uint8)(unsafe.Add(a, uint32(uM)+24)))
	iW = int32(uint32(uN&16) >> 4)
dG:
	uO = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+17)))
	uP = iW | uO&254
	*(*uint8)(unsafe.Add(a, uint32(dp)+17)) = uint8(uP)
	Fn21370(m, l0, dn, 0, dp)
	a = m.M
	uQ = m.ExcPending
	if uQ != 0 {
		goto a
	}
	bf = 0
	goto bb
dF:
	uL = int32(*(*uint8)(unsafe.Add(a, uint32(iV)+17)))
	iW = uL & 1
	goto dG
dk:
	if iR&134217728 == 0 {
		goto M
	}
	iX = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if iX != 0 {
		goto dH
	}
	uW = *(*int32)(unsafe.Add(a, _consts[56]))
	if uW <= 0 {
		goto M
	}
dI:
	Fn21528(m, l0, 8616167, 0)
	a = m.M
	uX = m.ExcPending
	if uX != 0 {
		goto a
	}
M:
	iY = Fn21899(m, l0, -1)
	a = m.M
	uY = m.ExcPending
	if uY != 0 {
		goto a
	}
	if iY != 0 {
		s = iY
		goto l
	}
	uZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1035)))
	if uZ&16 == 0 {
		goto dJ
	}
dK:
	u3 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	u4 = u3 & 65247
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(u4)
	u5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+199)))
	u6 = u5 | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+199)) = uint8(u6)
	goto dl
dH:
	uU = *(*int32)(unsafe.Add(a, uint32(iX)+4))
	if uU <= 0 {
		goto M
	}
	uV = *(*int32)(unsafe.Add(a, _consts[56]))
	if 0 < uV {
		goto dI
	}
	goto M
dJ:
	iZ = Fn21897(m, j+40, l0, 23809272, 3)
	a = m.M
	u0 = m.ExcPending
	if u0 != 0 {
		goto a
	}
	if iZ != 0 {
		s = iZ
		goto l
	}
	u1 = *(*int32)(unsafe.Add(a, uint32(j)+40))
	i0 = Fn21901(m, l0, u1)
	a = m.M
	u2 = m.ExcPending
	if u2 != 0 {
		goto a
	}
	if i0 != 0 {
		s = i0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = 0
	goto dK
dm:
	Fn21889(m, l0, i2)
	a = m.M
	vb = m.ExcPending
	if vb != 0 {
		goto a
	}
	goto dn
do:
	Fn21898(m, l0, i3)
	a = m.M
	vc = m.ExcPending
	if vc != 0 {
		goto a
	}
	goto dp
dq:
	if i5 == 0 {
		v = s
		goto g
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if i6 != 0 {
		goto dL
	}
	vf = *(*int32)(unsafe.Add(a, _consts[56]))
	if vf <= 0 {
		v = s
		goto g
	}
dM:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = s
	Fn21528(m, l0, 8961102, j+16)
	a = m.M
	vg = m.ExcPending
	if vg != 0 {
		goto a
	}
	v = s
	goto g
dL:
	vd = *(*int32)(unsafe.Add(a, uint32(i6)+4))
	if vd <= 0 {
		v = s
		goto g
	}
	ve = *(*int32)(unsafe.Add(a, _consts[56]))
	if 0 < ve {
		goto dM
	}
	v = s
	goto g
dr:
	vh = *(*int32)(unsafe.Add(a, uint32(i7)+4))
	if vh <= 0 {
		v = ah
		goto g
	}
	vi = *(*int32)(unsafe.Add(a, _consts[56]))
	if 0 < vi {
		goto ds
	}
	v = ah
	goto g
dt:
	i8 = 8402113
	goto du
dv:
	i9 = dk
	goto dw
cT:
	jb = dq & -8193
	*(*int32)(unsafe.Add(a, uint32(A)+440)) = jb
	jc = jb
	goto cU
cV:
	vu = *(*int32)(unsafe.Add(a, uint32(jd)+4))
	if vu <= 0 {
		goto a5
	}
	goto cW
cZ:
	vy = Fn21384(m, A)
	a = m.M
	if vy != 0 {
		goto f
	}
	vz = *(*int32)(unsafe.Add(a, uint32(A)+440))
	*(*int32)(unsafe.Add(a, uint32(A)+440)) = vz | 4
	goto f
cY:
	vx = *(*int32)(unsafe.Add(a, uint32(A)+440))
	*(*int32)(unsafe.Add(a, uint32(A)+440)) = vx | 4
	goto f
cX:
	vw = *(*int32)(unsafe.Add(a, uint32(A)+440))
	*(*int32)(unsafe.Add(a, uint32(A)+440)) = vw & -5
	goto f
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aG
	Fn21514(m, l0, 8962707, b+32)
	a = m.M
	vB = m.ExcPending
	if vB != 0 {
		goto a
	}
	goto a3
K:
	je = Fn21587(m, l0)
	a = m.M
	vJ = m.ExcPending
	if vJ != 0 {
		goto a
	}
	if je != 0 {
		y = je
		D = t
		E = K
		goto h
	}
	vK = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if 300 <= vK {
		goto dN
	}
dO:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	wx = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if wx == 0 {
		goto aa
	}
	wy = int32(*(*uint8)(unsafe.Add(a, uint32(n)+440)))
	if wy&4 != 0 {
		goto dP
	}
	wD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	wE = wD | 1024
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(wE)
	wF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if wF&8 == 0 {
		goto aa
	}
	jx = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if jx != 0 {
		goto dQ
	}
dR:
	Fn21517(m, l0, 8411617, 0)
	a = m.M
	wH = m.ExcPending
	if wH != 0 {
		goto a
	}
aa:
	s3 = *(*int64)(unsafe.Add(a, uint32(l0)+1880))
	if s3 == 0 {
		goto N
	}
	jy = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	if jy&4 != 0 {
		goto N
	}
	if jy&1024 != 0 {
		goto N
	}
	wI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2075)))
	if wI != 0 {
		goto N
	}
	Gg = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	if s3 == Gg {
		goto dS
	}
	Fn21514(m, l0, 9223440, 0)
	a = m.M
	wU = m.ExcPending
	if wU != 0 {
		goto a
	}
	aH = 33
ab:
	if aH != 0 {
		y = aH
		D = t
		E = K
		goto h
	}
	dv = l0 + 120
	jB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	if jB&20480 != 0 {
		goto dT
	}
	ba = *(*int64)(unsafe.Add(a, uint32(dv)))
	if ba != -1 {
		goto dU
	}
dV:
	bk = 0
bc:
	if bk != 0 {
		y = bk
		D = t
		E = K
		goto h
	}
	xg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if xg&1 != 0 {
		goto dW
	}
dX:
	Gk = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	if Gk != 0 {
		ae = K
		goto k
	}
	xj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	if 19 < uint32(xj) {
		ae = K
		goto k
	}
	xk = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	xl = xk | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(xl)
	ae = K
	goto k
bd:
	vH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2076)))
	if vH&64 == 0 {
		goto K
	}
	goto Z
c2:
	vF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	vG = *(*int32)(unsafe.Add(a, uint32(vF)+184))
	if vG == 0 {
		goto Z
	}
	goto bd
c1:
	vE = *(*int32)(unsafe.Add(a, uint32(l0)+2052))
	if vE != 0 {
		goto bd
	}
	goto Z
dN:
	vL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if vL&2 != 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	vM = int32(*(*uint8)(unsafe.Add(a, uint32(k)+440)))
	if vM&4 != 0 {
		goto i
	}
	vN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+277)))
	if int32(uint32(vN)>>7) != 0 {
		goto i
	}
	vO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2075)))
	if 3 < uint32((vO-1)&255) {
		goto i
	}
	vP = Fn21853(m, l0)
	a = m.M
	vQ = m.ExcPending
	if vQ != 0 {
		goto a
	}
	if vP != 0 {
		goto i
	}
	vR = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if vR != 417 {
		goto be
	}
	jf = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if jf != 0 {
		goto dY
	}
dZ:
	jh = 0
d0:
	if jh == 0 {
		goto be
	}
	Gf = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	if Gf != 0 {
		goto ac
	}
	ji = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if ji != 0 {
		goto d1
	}
d2:
	dr = 0
d3:
	if dr == 0 {
		goto ac
	}
	vU = *(*int32)(unsafe.Add(a, uint32(dr)+8))
	vV = *(*int32)(unsafe.Add(a, uint32(vU)+32))
	if vV != 1 {
		goto ac
	}
	vW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if vW&8 == 0 {
		goto ad
	}
	jk = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if jk != 0 {
		goto d4
	}
d5:
	Fn21517(m, l0, 9210752, 0)
	a = m.M
	vY = m.ExcPending
	if vY != 0 {
		goto a
	}
ad:
	v7 = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = v7 | 256
	v8 = Fn21854(m, l0)
	a = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		goto a
	}
	wa = *(*int32)(unsafe.Add(a, uint32(l0+1920)+4))
	wb = *(*int32)(unsafe.Add(a, _consts[59]))
	jm = m.T0[wb].(func(*base.Module, int32) int32)(m, wa)
	a = m.M
	wc = m.ExcPending
	if wc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = jm
	if jm != 0 {
		goto i
	}
	du = 27
d6:
	if du != 0 {
		y = du
		D = t
		E = K
		goto h
	}
	goto dO
O:
	du = bj
	goto d6
i:
	dt = 0
	wp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+277)))
	if int32(uint32(wp)>>7) == 0 {
		bj = dt
		goto O
	}
	wq = Fn21853(m, l0)
	a = m.M
	wr = m.ExcPending
	if wr != 0 {
		goto a
	}
	if wq != 0 {
		bj = dt
		goto O
	}
	ws = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ws&8 == 0 {
		goto bf
	}
	jw = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if jw != 0 {
		goto d7
	}
d8:
	Fn21517(m, l0, 8413329, 0)
	a = m.M
	wu = m.ExcPending
	if wu != 0 {
		goto a
	}
bf:
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+199)))
	ww = wv | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+199)) = uint8(ww)
	bj = dt
	goto O
be:
	jn = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	jo = jn & 134217728
	if jn&1048576 != 0 {
		goto d9
	}
	if jo == 0 {
		goto bg
	}
	ju = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if ju != 0 {
		goto ea
	}
eb:
	Fn21517(m, l0, 8764621, 0)
	a = m.M
	wj = m.ExcPending
	if wj != 0 {
		goto a
	}
bg:
	if k == 0 {
		goto u
	}
	switch int32(2) {
	case 0:
		goto ec
	case 1:
		goto ed
	case 2:
		goto ee
	default:
	}
u:
	jv = Fn21854(m, l0)
	a = m.M
	wo = m.ExcPending
	if wo != 0 {
		goto a
	}
	if jv != 0 {
		bj = jv
		goto O
	}
	goto i
dY:
	bg = jf
ef:
	vS = *(*int32)(unsafe.Add(a, uint32(bg)))
	if vS == 23804708 {
		goto eg
	}
	jg = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if jg != 0 {
		bg = jg
		goto ef
	}
	goto dZ
eg:
	jh = bg
	goto d0
ac:
	vZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if vZ&8 == 0 {
		goto bh
	}
	jl = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if jl != 0 {
		goto eh
	}
ei:
	Fn21517(m, l0, 8998653, 0)
	a = m.M
	v1 = m.ExcPending
	if v1 != 0 {
		goto a
	}
bh:
	if k == 0 {
		goto v
	}
	switch int32(2) {
	case 0:
		goto ej
	case 1:
		goto ek
	case 2:
		goto el
	default:
	}
v:
	Fn21588(m, l0, k)
	a = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		goto a
	}
	goto ad
d1:
	bh = ji
em:
	vT = *(*int32)(unsafe.Add(a, uint32(bh)))
	if vT == 23804708 {
		goto en
	}
	jj = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if jj != 0 {
		bh = jj
		goto em
	}
	goto d2
en:
	dr = bh
	goto d3
d4:
	vX = *(*int32)(unsafe.Add(a, uint32(jk)+4))
	if vX <= 0 {
		goto ad
	}
	goto d5
eh:
	v0 = *(*int32)(unsafe.Add(a, uint32(jl)+4))
	if v0 <= 0 {
		goto bh
	}
	goto ei
el:
	v4 = Fn21384(m, k)
	a = m.M
	if v4 != 0 {
		goto v
	}
	v5 = *(*int32)(unsafe.Add(a, uint32(k)+440))
	*(*int32)(unsafe.Add(a, uint32(k)+440)) = v5 | 4
	goto v
ek:
	v3 = *(*int32)(unsafe.Add(a, uint32(k)+440))
	*(*int32)(unsafe.Add(a, uint32(k)+440)) = v3 | 4
	goto v
ej:
	v2 = *(*int32)(unsafe.Add(a, uint32(k)+440))
	*(*int32)(unsafe.Add(a, uint32(k)+440)) = v2 & -5
	goto v
d9:
	if jo == 0 {
		goto bi
	}
	jp = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if jp != 0 {
		goto eo
	}
ep:
	Fn21517(m, l0, 8764665, 0)
	a = m.M
	we = m.ExcPending
	if we != 0 {
		goto a
	}
bi:
	jq = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if jq != 0 {
		goto eq
	}
er:
	ds = 0
es:
	if ds == 0 {
		goto bj
	}
	js = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	wg = *(*int32)(unsafe.Add(a, uint32(js)+32))
	if wg == 0 {
		goto bj
	}
	jt = 0
	*(*int32)(unsafe.Add(a, uint32(js)+32)) = jt
	Fn21725(m, l0, jt)
	a = m.M
	wh = m.ExcPending
	if wh != 0 {
		goto a
	}
bj:
	goto i
eo:
	wd = *(*int32)(unsafe.Add(a, uint32(jp)+4))
	if wd <= 0 {
		goto bi
	}
	goto ep
eq:
	bi = jq
et:
	wf = *(*int32)(unsafe.Add(a, uint32(bi)))
	if wf == 23804708 {
		goto eu
	}
	jr = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if jr != 0 {
		bi = jr
		goto et
	}
	goto er
eu:
	ds = bi
	goto es
ea:
	wi = *(*int32)(unsafe.Add(a, uint32(ju)+4))
	if wi <= 0 {
		goto bg
	}
	goto eb
ee:
	wm = Fn21384(m, k)
	a = m.M
	if wm != 0 {
		goto u
	}
	wn = *(*int32)(unsafe.Add(a, uint32(k)+440))
	*(*int32)(unsafe.Add(a, uint32(k)+440)) = wn | 4
	goto u
ed:
	wl = *(*int32)(unsafe.Add(a, uint32(k)+440))
	*(*int32)(unsafe.Add(a, uint32(k)+440)) = wl | 4
	goto u
ec:
	wk = *(*int32)(unsafe.Add(a, uint32(k)+440))
	*(*int32)(unsafe.Add(a, uint32(k)+440)) = wk & -5
	goto u
d7:
	wt = *(*int32)(unsafe.Add(a, uint32(jw)+4))
	if wt <= 0 {
		goto bf
	}
	goto d8
dP:
	wz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+199)))
	wA = wz & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+199)) = uint8(wA)
	wB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	wC = wB | 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(wC)
	aH = 0
	goto ab
dQ:
	wG = *(*int32)(unsafe.Add(a, uint32(jx)+4))
	if wG <= 0 {
		goto aa
	}
	goto dR
N:
	wV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1023)))
	if wV == 0 {
		goto j
	}
	wW = *(*int32)(unsafe.Add(a, uint32(l0)+1876))
	if wW != 0 {
		goto j
	}
	Gh = *(*int64)(unsafe.Add(a, uint32(l0)+248))
	wX = Fn21959(m, l0, Gh)
	a = m.M
	wY = m.ExcPending
	if wY != 0 {
		goto a
	}
	if wX != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2244)) = 304
	wZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	w0 = wZ | 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(w0)
	w1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if w1&8 == 0 {
		goto bk
	}
	jA = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if jA != 0 {
		goto ev
	}
ew:
	Fn21517(m, l0, 8800183, 0)
	a = m.M
	w3 = m.ExcPending
	if w3 != 0 {
		goto a
	}
bk:
	if n == 0 {
		goto j
	}
	switch int32(2) {
	case 0:
		goto ex
	case 1:
		goto ey
	case 2:
		goto ez
	default:
	}
j:
	aH = 0
	goto ab
dS:
	wJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if wJ&8 == 0 {
		goto bl
	}
	jz = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if jz != 0 {
		goto eA
	}
eB:
	Fn21517(m, l0, 8936893, 0)
	a = m.M
	wL = m.ExcPending
	if wL != 0 {
		goto a
	}
bl:
	if n == 0 {
		goto w
	}
	switch int32(2) {
	case 0:
		goto eC
	case 1:
		goto eD
	case 2:
		goto eE
	default:
	}
w:
	wQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+199)))
	wR = wQ & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+199)) = uint8(wR)
	wS = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	wT = wS | 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(wT)
	aH = 0
	goto ab
eA:
	wK = *(*int32)(unsafe.Add(a, uint32(jz)+4))
	if wK <= 0 {
		goto bl
	}
	goto eB
eE:
	wO = Fn21384(m, n)
	a = m.M
	if wO != 0 {
		goto w
	}
	wP = *(*int32)(unsafe.Add(a, uint32(n)+440))
	*(*int32)(unsafe.Add(a, uint32(n)+440)) = wP | 4
	goto w
eD:
	wN = *(*int32)(unsafe.Add(a, uint32(n)+440))
	*(*int32)(unsafe.Add(a, uint32(n)+440)) = wN | 4
	goto w
eC:
	wM = *(*int32)(unsafe.Add(a, uint32(n)+440))
	*(*int32)(unsafe.Add(a, uint32(n)+440)) = wM & -5
	goto w
ev:
	w2 = *(*int32)(unsafe.Add(a, uint32(jA)+4))
	if w2 <= 0 {
		goto bk
	}
	goto ew
ez:
	w6 = Fn21384(m, n)
	a = m.M
	if w6 != 0 {
		goto j
	}
	w7 = *(*int32)(unsafe.Add(a, uint32(n)+440))
	*(*int32)(unsafe.Add(a, uint32(n)+440)) = w7 | 4
	goto j
ey:
	w5 = *(*int32)(unsafe.Add(a, uint32(n)+440))
	*(*int32)(unsafe.Add(a, uint32(n)+440)) = w5 | 4
	goto j
ex:
	w4 = *(*int32)(unsafe.Add(a, uint32(n)+440))
	*(*int32)(unsafe.Add(a, uint32(n)+440)) = w4 & -5
	goto j
dT:
	s4 = -1
	*(*int64)(unsafe.Add(a, uint32(dv)+8)) = s4
	*(*int64)(unsafe.Add(a, uint32(dv))) = s4
	bk = 0
	goto bc
dU:
	jC = jB & 1024
	s5 = *(*int64)(unsafe.Add(a, uint32(l0)+752))
	if s5 == 0 {
		goto ae
	}
	if ba <= s5 {
		goto ae
	}
	if jC != 0 {
		goto ae
	}
	Fn21514(m, l0, 8936648, 0)
	a = m.M
	w8 = m.ExcPending
	if w8 != 0 {
		goto a
	}
	bk = 63
	goto bc
ae:
	if jC == 0 {
		bb = ba
		goto af
	}
	w9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if w9&8 == 0 {
		bb = ba
		goto af
	}
	jD = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if jD != 0 {
		goto eF
	}
eG:
	Fn21517(m, l0, 8759162, 0)
	a = m.M
	xb = m.ExcPending
	if xb != 0 {
		goto a
	}
	Gi = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	bb = Gi
af:
	if 0 <= bb {
		goto eH
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+1192)) = 0
	xe = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	xf = xe & -5
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(xf)
eI:
	Gj = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = Gj
	goto dV
eF:
	xa = *(*int32)(unsafe.Add(a, uint32(jD)+4))
	if xa <= 0 {
		bb = ba
		goto af
	}
	goto eG
eH:
	*(*int64)(unsafe.Add(a, uint32(l0)+1192)) = bb
	xc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	xd = xc | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(xd)
	goto eI
dW:
	xh = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	xi = xh | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(xi)
	goto dX
V:
	kZ = Fn21601(m, l0, l1, l2)
	a = m.M
	yg = m.ExcPending
	if yg != 0 {
		goto a
	}
	if kZ != 0 {
		h = kZ
		goto d
	}
	yh = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch yh - 65 {
	case 0, 32:
		goto eJ
	default:
	case 2, 34:
		goto eK
	case 11, 43:
		goto eL
	case 15, 47:
		goto eM
	case 17, 49:
		goto eN
	case 18, 50:
		goto eO
	case 19, 51:
		goto eP
	case 22, 54:
		goto eQ
	}
b:
	F0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F1 = *(*int32)(unsafe.Add(a, uint32(F0)+36))
	F2 = int32(*(*uint16)(unsafe.Add(a, uint32(F1)+10)))
	sT = F2 & 4
	if sT != 0 {
		h = sT
		goto d
	}
	Fn21513(m, l0, 1, l1, l2)
	a = m.M
	F3 = m.ExcPending
	if F3 != 0 {
		goto a
	}
	F4 = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	sU = 100
	if uint32(F4-sU) < uint32(sU) {
		goto eR
	}
	sV = bF
eS:
	sW = Fn21886(m, l0, sV, l1, l2)
	a = m.M
	F5 = m.ExcPending
	if F5 != 0 {
		goto a
	}
	if sW != 0 {
		h = sW
		goto d
	}
	F6 = Fn21602(m, l0, l2, 0)
	a = m.M
	F7 = m.ExcPending
	if F7 != 0 {
		goto a
	}
	h = F6
	goto d
ag:
	if an&254 == 10 {
		bD = dS
		aL = an
		goto cK
	}
	kN = 255
	kO = 10
	kP = base.I32_div_u_s(an&kN, kO)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = kP
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = (an - kP*kO) & kN
	Fn21514(m, l0, 8799581, b+16)
	a = m.M
	xW = m.ExcPending
	if xW != 0 {
		goto a
	}
	h = 1
	goto d
I:
	h = 8
	goto d
m:
	Fn21514(m, l0, aa, 0)
	a = m.M
	xV = m.ExcPending
	if xV != 0 {
		goto a
	}
	h = 1
	goto d
W:
	xT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	xU = xT & 65534
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(xU)
	h = 8
	goto d
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1
	jF = b - -64
	xp = *(*int32)(unsafe.Add(a, uint32(jF)))
	dw = xp
eT:
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	if base.B2i32(jG != 32)&base.B2i32(jG != 9) == 0 {
		goto eU
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	jI = 9214188
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if jJ == 0 {
		goto eV
	}
	dx = i + 1
	ai = jI
	dy = 4
	aI = jJ
eW:
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if aI != jK {
		bl = ai
		bm = aI
		goto ah
	}
	if jK == 0 {
		bl = ai
		bm = aI
		goto ah
	}
	if dy == 0 {
		bl = ai
		bm = aI
		goto ah
	}
	dz = 1
	jL = ai + dz
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	if jM != 0 {
		dx = dx + dz
		ai = jL
		dy = dy - dz
		aI = jM
		goto eW
	}
	bl = jL
	bm = 0
ah:
	jN = bl
	jO = bm
eX:
	xq = int32(*(*uint8)(unsafe.Add(a, uint32(jN))))
	if jO-xq != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i + 5
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	switch jP - 49 {
	case 0:
		goto eY
	case 1, 2:
		goto eZ
	default:
		aa = 8799544
		goto m
	}
eU:
	jH = dw + 1
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH
	dw = jH
	goto eT
s:
	j4 = *(*int32)(unsafe.Add(a, uint32(l0)+748))
	if j4 == 0 {
		goto bm
	}
	dC = j4
e0:
	aJ = *(*int32)(unsafe.Add(a, uint32(dC)))
	j5 = Fn28022(m, aJ)
	a = m.M
	if uint32(j5) < uint32(l2) {
		goto e1
	}
	ak = l2
e2:
	if aJ == 0 {
		goto bn
	}
	if l1 == 0 {
		goto bn
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if ak == 0 {
		goto e3
	}
	if bn == 0 {
		goto e4
	}
	dD = aJ + 1
	dE = l1
	dF = ak
	j6 = bn
e5:
	xw = int32(*(*uint8)(unsafe.Add(a, uint32(j6)+uint32(_consts[60]))))
	xx = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	xy = int32(*(*uint8)(unsafe.Add(a, uint32(xx)+uint32(_consts[60]))))
	if xw != xy {
		goto e6
	}
	j7 = 1
	dG = dE + j7
	dH = dF - j7
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	if bo == 0 {
		bp = dG
		bq = bo
		br = dH
		goto ai
	}
	j8 = 1
	if dF != j8 {
		dD = dD + j8
		dE = dG
		dF = dH
		j6 = bo
		goto e5
	}
	bp = dG
	bq = bo
	br = dH
ai:
	if br == 0 {
		goto e7
	}
	xz = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[60]))))
	xA = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	xB = int32(*(*uint8)(unsafe.Add(a, uint32(xA)+uint32(_consts[60]))))
	bs = base.B2i32(xz == xB)
aj:
	if bs == 0 {
		goto e8
	}
	if 4 < uint32(l2) {
		goto e9
	}
bm:
	xC = 9214188
	bt = 5
	xD = base.B2i32(uint32(l2) < uint32(bt))
	if uint32(l2) < uint32(bt) {
		goto fa
	}
	al = bt
fb:
	if l1 == 0 {
		goto fc
	}
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if al == 0 {
		goto fd
	}
	if bu == 0 {
		goto fe
	}
	dI = 9214189
	dJ = l1
	dK = al
	kb = bu
ff:
	xE = int32(*(*uint8)(unsafe.Add(a, uint32(kb)+uint32(_consts[60]))))
	xF = int32(*(*uint8)(unsafe.Add(a, uint32(dJ))))
	xG = int32(*(*uint8)(unsafe.Add(a, uint32(xF)+uint32(_consts[60]))))
	if xE != xG {
		goto fg
	}
	kc = 1
	dL = dJ + kc
	dM = dK - kc
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	if bv == 0 {
		bw = dL
		bx = bv
		by = dM
		goto ak
	}
	kd = 1
	if dK != kd {
		dI = dI + kd
		dJ = dL
		dK = dM
		kb = bv
		goto ff
	}
	bw = dL
	bx = bv
	by = dM
ak:
	if by == 0 {
		goto fh
	}
	xH = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[60]))))
	xI = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	xJ = int32(*(*uint8)(unsafe.Add(a, uint32(xI)+uint32(_consts[60]))))
	bz = base.B2i32(xH == xJ)
al:
	if uint32(l2) < uint32(bt) {
		goto W
	}
	if bz == 0 {
		goto W
	}
e9:
	kf = 10
	*(*uint8)(unsafe.Add(a, uint32(l0)+197)) = uint8(kf)
	kM = kf
	dR = 200
	goto cJ
eV:
	jN = jI
	jO = 0
	goto eX
eZ:
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	if base.B2i32(jY != 32)&base.B2i32(jY != 9) != 0 {
		goto s
	}
	dA = jP*10 + 32
	*(*uint8)(unsafe.Add(a, uint32(l0)+197)) = uint8(dA)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i + 7
	xu = int32(*(*uint8)(unsafe.Add(a, uint32(i)+7)))
	jZ = xu - 48
	if 9 < uint32(jZ&255) {
		goto s
	}
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if 9 < uint32((j0-48)&255) {
		goto s
	}
	xv = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	j1 = (xv - 48) & 255
	if 9 < uint32(j1) {
		goto s
	}
	j2 = 10
	dB = jZ&255*100 + (j0*j2+32)&254 + j1
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i + j2
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+10)))
	if j3 == 9 {
		dS = dB
		an = dA
		goto ag
	}
	if j3 == 32 {
		dS = dB
		an = dA
		goto ag
	}
	goto s
eY:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i + 6
	aj = 8799502
	xr = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	if xr != 46 {
		aa = aj
		goto m
	}
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+7)))
	if jQ&254 != 48 {
		aa = aj
		goto m
	}
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if base.B2i32(jR != 32)&base.B2i32(jR != 9) != 0 {
		aa = aj
		goto m
	}
	jS = jQ - 38
	*(*uint8)(unsafe.Add(a, uint32(l0)+197)) = uint8(jS)
	jT = 9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i + jT
	xs = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	jU = xs - 48
	if uint32(jT) < uint32(jU&255) {
		aa = aj
		goto m
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(i)+10)))
	if 9 < uint32((jV-48)&255) {
		aa = aj
		goto m
	}
	xt = int32(*(*uint8)(unsafe.Add(a, uint32(i)+11)))
	jW = (xt - 48) & 255
	if 9 < uint32(jW) {
		aa = aj
		goto m
	}
	jX = jU&255*100 + (jV*10+32)&254 + jW
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = jX
	dS = jX
	an = jS
	goto ag
e1:
	ak = j5
	goto e2
bn:
	j9 = 0
	bs = base.B2i32(aJ|l1 == j9) & base.B2i32(ak != j9)
	goto aj
e3:
	bp = l1
	bq = bn
	br = ak
	goto ai
e4:
	bp = l1
	bq = bn
	br = ak
	goto ai
e6:
	bs = 0
	goto aj
e7:
	bs = 1
	goto aj
e8:
	ka = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	if ka != 0 {
		dC = ka
		goto e0
	}
	goto bm
fa:
	al = l2
	goto fb
fc:
	ke = 0
	bz = base.B2i32(xC|l1 == ke) & base.B2i32(al != ke)
	goto al
fd:
	bw = l1
	bx = bu
	by = al
	goto ak
fe:
	bw = l1
	bx = bu
	by = al
	goto ak
fg:
	bz = 0
	goto al
fh:
	bz = 1
	goto al
fi:
	if aK == 0 {
		goto fj
	}
	xL = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = xL
	*(*int32)(unsafe.Add(a, uint32(dO)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(dN))) = kh
	kl = 0
	goto cw
a0:
	goto fi
fj:
	km = 2
	goto cx
cy:
	*(*int32)(unsafe.Add(a, uint32(kn))) = ko + 1
	kp = 0
	goto cz
cB:
	kz = 7
	goto cD
cF:
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = bB
	kC = 1
	kD = dQ + kC
	*(*int32)(unsafe.Add(a, uint32(am))) = kD
	kE = bB - kC
	if kE != -1 {
		bB = kE
		dQ = kD
		goto cE
	}
	goto X
cH:
	kK = 0
	goto cI
a2:
	*(*int32)(unsafe.Add(a, uint32(l0)+2244)) = bD
	*(*uint8)(unsafe.Add(a, uint32(F)+456)) = uint8(aL)
	kR = 255
	kS = aL & kR
	*(*int32)(unsafe.Add(a, uint32(l0)+2252)) = kS
	xZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2064)))
	if uint32(kS) <= uint32((xZ-1)&kR) {
		goto fk
	}
fl:
	Gm = *(*int64)(unsafe.Add(a, uint32(l0)+1880))
	if Gm == 0 {
		goto am
	}
	x0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2075)))
	if x0 != 0 {
		goto am
	}
	if bD != 416 {
		goto am
	}
	x1 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	x2 = x1 | 1024
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(x2)
am:
	if aL&255 == 10 {
		goto fm
	}
	bE = bD
fn:
	kU = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	kV = 100
	if uint32(bE-kV) < uint32(kV) {
		goto fo
	}
	kW = 0
fp:
	yb = kU&63487 | kW
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(yb)
	kX = 12
	if bE == 204 {
		goto bo
	}
	if bE != 304 {
		bF = kX
		goto V
	}
	yc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1023)))
	if yc == 0 {
		goto bo
	}
	yd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2281)))
	ye = yd | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+2281)) = uint8(ye)
bo:
	kY = l0 + 120
	ta = 0
	*(*int64)(unsafe.Add(a, uint32(kY)+8)) = ta
	*(*int64)(unsafe.Add(a, uint32(kY))) = ta
	yf = kU | 2048
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(yf)
	bF = kX
	goto V
fk:
	*(*uint8)(unsafe.Add(a, uint32(l0)+2064)) = uint8(aL)
	goto fl
fm:
	x3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if x3&8 == 0 {
		goto bp
	}
	kT = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if kT != 0 {
		goto fq
	}
fr:
	Fn21517(m, l0, 8411673, 0)
	a = m.M
	x5 = m.ExcPending
	if x5 != 0 {
		goto a
	}
bp:
	if F == 0 {
		goto x
	}
	switch int32(1) {
	case 0:
		goto fs
	case 1:
		goto ft
	case 2:
		goto fu
	default:
	}
x:
	ya = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	bE = ya
	goto fn
fq:
	x4 = *(*int32)(unsafe.Add(a, uint32(kT)+4))
	if x4 <= 0 {
		goto bp
	}
	goto fr
fu:
	x8 = Fn21384(m, F)
	a = m.M
	if x8 != 0 {
		goto x
	}
	x9 = *(*int32)(unsafe.Add(a, uint32(F)+440))
	*(*int32)(unsafe.Add(a, uint32(F)+440)) = x9 | 4
	goto x
ft:
	x7 = *(*int32)(unsafe.Add(a, uint32(F)+440))
	*(*int32)(unsafe.Add(a, uint32(F)+440)) = x7 | 4
	goto x
fs:
	x6 = *(*int32)(unsafe.Add(a, uint32(F)+440))
	*(*int32)(unsafe.Add(a, uint32(F)+440)) = x6 & -5
	goto x
fo:
	kW = 2048
	goto fp
bq:
	Fw = 9158876
	ss = 9
	if l1 == 0 {
		goto fv
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if h2 == 0 {
		goto fw
	}
	h3 = 9158877
	h4 = l1
	h5 = ss
	st = h2
fx:
	Fx = int32(*(*uint8)(unsafe.Add(a, uint32(st)+uint32(_consts[60]))))
	Fy = int32(*(*uint8)(unsafe.Add(a, uint32(h4))))
	Fz = int32(*(*uint8)(unsafe.Add(a, uint32(Fy)+uint32(_consts[60]))))
	if Fx != Fz {
		goto fy
	}
	su = 1
	h6 = h4 + su
	h7 = h5 - su
	da = int32(*(*uint8)(unsafe.Add(a, uint32(h3))))
	if da == 0 {
		h8 = h6
		h9 = da
		ia = h7
		goto br
	}
	sv = 1
	if h5 != sv {
		h3 = h3 + sv
		h4 = h6
		h5 = h7
		st = da
		goto fx
	}
	h8 = h6
	h9 = da
	ia = h7
br:
	if ia == 0 {
		goto fz
	}
	FA = int32(*(*uint8)(unsafe.Add(a, uint32(h9)+uint32(_consts[60]))))
	FB = int32(*(*uint8)(unsafe.Add(a, uint32(h8))))
	FC = int32(*(*uint8)(unsafe.Add(a, uint32(FB)+uint32(_consts[60]))))
	db = base.B2i32(FA == FC)
an:
	if db == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l1
	ib = b + 80
	ic = b - -64
	FD = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int64)(unsafe.Add(a, uint32(ic))) = 0
	a8 = 0
fA:
	sw = a8 + FD
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(sw))))
	if sx == 0 {
		goto bs
	}
	if sx == 58 {
		goto bs
	}
	sy = 1
	sz = a8 + sy
	if uint32(sz) <= 307200 {
		a8 = sz
		goto fA
	}
	sA = sy
fB:
	sB = sA
fC:
	if sB == 0 {
		goto fD
	}
fE:
	h = 27
	goto d
P:
	if uint32(l2) < 9 {
		goto b
	}
	goto bq
c:
	if e != 0 {
		h = e
		goto d
	}
	goto b
eQ:
	if uint32(l2) < 17 {
		goto b
	}
	Fa = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if Fa != 401 {
		goto b
	}
	Fb = 9159140
	r4 = 17
	if l1 == 0 {
		goto fF
	}
	hN = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if hN == 0 {
		goto fG
	}
	hO = 9159141
	hP = l1
	hQ = r4
	r5 = hN
fH:
	Fc = int32(*(*uint8)(unsafe.Add(a, uint32(r5)+uint32(_consts[60]))))
	Fd = int32(*(*uint8)(unsafe.Add(a, uint32(hP))))
	Fe = int32(*(*uint8)(unsafe.Add(a, uint32(Fd)+uint32(_consts[60]))))
	if Fc != Fe {
		goto fI
	}
	r6 = 1
	hR = hP + r6
	hS = hQ - r6
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(hO))))
	if c6 == 0 {
		hT = hR
		hU = c6
		hV = hS
		goto bt
	}
	r7 = 1
	if hQ != r7 {
		hO = hO + r7
		hP = hR
		hQ = hS
		r5 = c6
		goto fH
	}
	hT = hR
	hU = c6
	hV = hS
bt:
	if hV == 0 {
		goto fJ
	}
	Ff = int32(*(*uint8)(unsafe.Add(a, uint32(hU)+uint32(_consts[60]))))
	Fg = int32(*(*uint8)(unsafe.Add(a, uint32(hT))))
	Fh = int32(*(*uint8)(unsafe.Add(a, uint32(Fg)+uint32(_consts[60]))))
	c7 = base.B2i32(Ff == Fh)
ao:
	if c7 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l1
	hW = b + 80
	hX = b - -64
	Fi = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int64)(unsafe.Add(a, uint32(hX))) = 0
	a6 = 0
fK:
	r8 = a6 + Fi
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(r8))))
	if r9 == 0 {
		goto bu
	}
	if r9 == 58 {
		goto bu
	}
	sa = 1
	sb = a6 + sa
	if uint32(sb) <= 307200 {
		a6 = sb
		goto fK
	}
	sc = sa
fL:
	sd = sc
fM:
	if sd == 0 {
		goto fN
	}
fO:
	h = 27
	goto d
eP:
	EH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+278)))
	if EH&8 != 0 {
		goto Q
	}
	EI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2075)))
	if EI == 5 {
		goto Q
	}
	if uint32(l2) < 18 {
		goto Q
	}
	EJ = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if EJ == 304 {
		goto Q
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	EK = 9159072
	rS = 18
	if l1 == 0 {
		goto fP
	}
	hv = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if hv == 0 {
		goto fQ
	}
	hw = 9159073
	hx = l1
	hy = rS
	rT = hv
fR:
	EL = int32(*(*uint8)(unsafe.Add(a, uint32(rT)+uint32(_consts[60]))))
	EM = int32(*(*uint8)(unsafe.Add(a, uint32(hx))))
	EN = int32(*(*uint8)(unsafe.Add(a, uint32(EM)+uint32(_consts[60]))))
	if EL != EN {
		goto fS
	}
	rU = 1
	hz = hx + rU
	hA = hy - rU
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(hw))))
	if c2 == 0 {
		hB = hz
		hC = c2
		hD = hA
		goto bv
	}
	rV = 1
	if hy != rV {
		hw = hw + rV
		hx = hz
		hy = hA
		rT = c2
		goto fR
	}
	hB = hz
	hC = c2
	hD = hA
bv:
	if hD == 0 {
		goto fT
	}
	EO = int32(*(*uint8)(unsafe.Add(a, uint32(hC)+uint32(_consts[60]))))
	EP = int32(*(*uint8)(unsafe.Add(a, uint32(hB))))
	EQ = int32(*(*uint8)(unsafe.Add(a, uint32(EP)+uint32(_consts[60]))))
	c3 = base.B2i32(EO == EQ)
ap:
	if c3 == 0 {
		goto bw
	}
	rW = Fn21568(m, l0, l1+18, 1)
	a = m.M
	ER = m.ExcPending
	if ER != 0 {
		goto a
	}
	if rW != 0 {
		h = rW
		goto d
	}
	ES = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+278)))
	if ES&16 != 0 {
		goto b
	}
	rX = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	if rX&2097152 == 0 {
		goto b
	}
	if rX&134217728 == 0 {
		goto R
	}
	rY = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if rY != 0 {
		goto fU
	}
	EV = *(*int32)(unsafe.Add(a, _consts[65]))
	if EV <= 0 {
		goto R
	}
fV:
	Fn21522(m, l0, 8533675, 0)
	a = m.M
	EW = m.ExcPending
	if EW != 0 {
		goto a
	}
R:
	if X == 0 {
		goto y
	}
	switch int32(1) {
	case 0:
		goto fW
	case 1:
		goto fX
	case 2:
		goto fY
	default:
	}
y:
	r3 = 16384
fZ:
	E8 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	E9 = E8 | r3
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(E9)
	goto b
eO:
	Do = *(*int32)(unsafe.Add(a, uint32(l0)+1040))
	if Do == 0 {
		goto S
	}
	if uint32(l2) < 11 {
		goto S
	}
	Dp = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	if Dp&4096 == 0 {
		goto S
	}
	Dq = 9159333
	qJ = 11
	if l1 == 0 {
		goto f0
	}
	gO = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if gO == 0 {
		goto f1
	}
	gP = 9159334
	gQ = l1
	gR = qJ
	qK = gO
f2:
	Dr = int32(*(*uint8)(unsafe.Add(a, uint32(qK)+uint32(_consts[60]))))
	Ds = int32(*(*uint8)(unsafe.Add(a, uint32(gQ))))
	Dt = int32(*(*uint8)(unsafe.Add(a, uint32(Ds)+uint32(_consts[60]))))
	if Dr != Dt {
		goto f3
	}
	qL = 1
	gS = gQ + qL
	gT = gR - qL
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(gP))))
	if cN == 0 {
		gU = gS
		gV = cN
		gW = gT
		goto bx
	}
	qM = 1
	if gR != qM {
		gP = gP + qM
		gQ = gS
		gR = gT
		qK = cN
		goto f2
	}
	gU = gS
	gV = cN
	gW = gT
bx:
	if gW == 0 {
		goto f4
	}
	Du = int32(*(*uint8)(unsafe.Add(a, uint32(gV)+uint32(_consts[60]))))
	Dv = int32(*(*uint8)(unsafe.Add(a, uint32(gU))))
	Dw = int32(*(*uint8)(unsafe.Add(a, uint32(Dv)+uint32(_consts[60]))))
	cO = base.B2i32(Du == Dw)
aq:
	if cO == 0 {
		goto S
	}
	qN = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if qN == 0 {
		goto f5
	}
	W = qN
f6:
	gX = 1
	qO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if qO != 0 {
		goto f7
	}
f8:
	DA = *(*int32)(unsafe.Add(a, uint32(l0)+1540))
	DB = *(*int32)(unsafe.Add(a, uint32(DA)))
	DC = *(*int32)(unsafe.Add(a, uint32(DB)+24))
	qP = DC
f9:
	if qP&1 != 0 {
		cP = gX
		goto ar
	}
	DD = 8438768
	if W == 0 {
		goto ga
	}
	qQ = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if qQ != 0 {
		goto gb
	}
	qV = W
gc:
	DH = int32(*(*uint8)(unsafe.Add(a, uint32(qV))))
	g0 = base.B2i32(DH == 0)
by:
	if g0 != 0 {
		cP = gX
		goto ar
	}
	DI = Fn28015(m, W, 9206823)
	a = m.M
	if DI == 0 {
		cP = gX
		goto ar
	}
	DJ = Fn28015(m, W, 9204177)
	a = m.M
	cP = base.B2i32(DJ == 0)
ar:
	Fn21498(m, l0, 2)
	a = m.M
	DK = m.ExcPending
	if DK != 0 {
		goto a
	}
	DL = *(*int32)(unsafe.Add(a, uint32(l0)+1040))
	DM = *(*int32)(unsafe.Add(a, uint32(l0)+1912))
	if cP != 0 {
		goto gd
	}
	qW = 1
ge:
	DN = Fn21483(m, l0, DL, l1+11, W, DM, qW)
	a = m.M
	DO = m.ExcPending
	if DO != 0 {
		goto a
	}
	Fn21500(m, l0, 2)
	a = m.M
	DP = m.ExcPending
	if DP != 0 {
		goto a
	}
	e = DN
	goto c
eN:
	if uint32(l2) < 12 {
		goto b
	}
	Db = 9158637
	qu = 12
	if l1 == 0 {
		goto gf
	}
	gE = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if gE == 0 {
		goto gg
	}
	gF = 9158638
	gG = l1
	gH = qu
	qv = gE
gh:
	Dc = int32(*(*uint8)(unsafe.Add(a, uint32(qv)+uint32(_consts[60]))))
	Dd = int32(*(*uint8)(unsafe.Add(a, uint32(gG))))
	De = int32(*(*uint8)(unsafe.Add(a, uint32(Dd)+uint32(_consts[60]))))
	if Dc != De {
		goto gi
	}
	qw = 1
	gI = gG + qw
	gJ = gH - qw
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(gF))))
	if cK == 0 {
		gK = gI
		gL = cK
		gM = gJ
		goto bz
	}
	qx = 1
	if gH != qx {
		gF = gF + qx
		gG = gI
		gH = gJ
		qv = cK
		goto gh
	}
	gK = gI
	gL = cK
	gM = gJ
bz:
	if gM == 0 {
		goto gj
	}
	Df = int32(*(*uint8)(unsafe.Add(a, uint32(gL)+uint32(_consts[60]))))
	Dg = int32(*(*uint8)(unsafe.Add(a, uint32(gK))))
	Dh = int32(*(*uint8)(unsafe.Add(a, uint32(Dg)+uint32(_consts[60]))))
	cL = base.B2i32(Df == Dh)
as:
	if cL == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l1 + 12
	ir = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ir
	qy = b + 92
	Di = *(*int32)(unsafe.Add(a, uint32(qy)))
	gN = Di
gk:
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(gN))))
	if base.B2i32(qz != 32)&base.B2i32(qz != 9) == 0 {
		goto gl
	}
	Dj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Dk = Fn21750(m, Dj, b+80)
	a = m.M
	Dl = m.ExcPending
	if Dl != 0 {
		goto a
	}
	if Dk == 0 {
		goto gm
	}
	qB = b + 92
	qC = b - -64
	tA = 0
	*(*int64)(unsafe.Add(a, uint32(qC))) = tA
	qD = *(*int32)(unsafe.Add(a, uint32(qB)))
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(qD))))
	if uint32((qE-58)&255) < 246 {
		goto at
	}
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(qE)+uint32(_consts[55]))))
	if qF == 0 {
		goto at
	}
	qG = qF
	cM = qD + 1
	is = tA
gn:
	tB = base.I64_extend_i32_u(qG) & 15
	GA = base.I64_div_s(9223372036854775807-tB, int64(10))
	if GA < is {
		goto at
	}
	tC = is*10 + tB
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	if uint32((qH-58)&255) < 246 {
		goto gp
	}
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(qH)+uint32(_consts[55]))))
	if qI != 0 {
		qG = qI
		cM = cM + 1
		is = tC
		goto gn
	}
gp:
	*(*int32)(unsafe.Add(a, uint32(qB))) = cM
	*(*int64)(unsafe.Add(a, uint32(qC))) = tC
at:
	GB = *(*int64)(unsafe.Add(a, uint32(b)+64))
	it = GB
gq:
	if 21600 <= it {
		goto gr
	}
	tD = it
gs:
	tE = tD
gt:
	*(*int64)(unsafe.Add(a, uint32(l0)+2232)) = tE
	goto b
eM:
	if uint32(l2) < 17 {
		goto b
	}
	BX = 9158816
	pB = 17
	if l1 == 0 {
		goto gu
	}
	fV = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if fV == 0 {
		goto gv
	}
	fW = 9158817
	fX = l1
	fY = pB
	pC = fV
gw:
	BY = int32(*(*uint8)(unsafe.Add(a, uint32(pC)+uint32(_consts[60]))))
	BZ = int32(*(*uint8)(unsafe.Add(a, uint32(fX))))
	B0 = int32(*(*uint8)(unsafe.Add(a, uint32(BZ)+uint32(_consts[60]))))
	if BY != B0 {
		goto gx
	}
	pD = 1
	fZ = fX + pD
	f0 = fY - pD
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(fW))))
	if cw == 0 {
		f1 = fZ
		f2 = cw
		f3 = f0
		goto bA
	}
	pE = 1
	if fY != pE {
		fW = fW + pE
		fX = fZ
		fY = f0
		pC = cw
		goto gw
	}
	f1 = fZ
	f2 = cw
	f3 = f0
bA:
	if f3 == 0 {
		goto gy
	}
	B1 = int32(*(*uint8)(unsafe.Add(a, uint32(f2)+uint32(_consts[60]))))
	B2 = int32(*(*uint8)(unsafe.Add(a, uint32(f1))))
	B3 = int32(*(*uint8)(unsafe.Add(a, uint32(B2)+uint32(_consts[60]))))
	cx = base.B2i32(B1 == B3)
au:
	if cx != 0 {
		goto gz
	}
	if uint32(l2) < 19 {
		goto b
	}
	CP = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if CP != 407 {
		goto b
	}
	CQ = 9159120
	p6 = 19
	if l1 == 0 {
		goto gA
	}
	gp = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if gp == 0 {
		goto gB
	}
	gq = 9159121
	gr = l1
	gs = p6
	p7 = gp
gC:
	CR = int32(*(*uint8)(unsafe.Add(a, uint32(p7)+uint32(_consts[60]))))
	CS = int32(*(*uint8)(unsafe.Add(a, uint32(gr))))
	CT = int32(*(*uint8)(unsafe.Add(a, uint32(CS)+uint32(_consts[60]))))
	if CR != CT {
		goto gD
	}
	p8 = 1
	gt = gr + p8
	gu = gs - p8
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(gq))))
	if cG == 0 {
		gv = gt
		gw = cG
		gx = gu
		goto bB
	}
	p9 = 1
	if gs != p9 {
		gq = gq + p9
		gr = gt
		gs = gu
		p7 = cG
		goto gC
	}
	gv = gt
	gw = cG
	gx = gu
bB:
	if gx == 0 {
		goto gE
	}
	CU = int32(*(*uint8)(unsafe.Add(a, uint32(gw)+uint32(_consts[60]))))
	CV = int32(*(*uint8)(unsafe.Add(a, uint32(gv))))
	CW = int32(*(*uint8)(unsafe.Add(a, uint32(CV)+uint32(_consts[60]))))
	cH = base.B2i32(CU == CW)
av:
	if cH == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l1
	gy = b + 80
	gz = b - -64
	CX = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int64)(unsafe.Add(a, uint32(gz))) = 0
	a0 = 0
gF:
	qa = a0 + CX
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(qa))))
	if qb == 0 {
		goto bC
	}
	if qb == 58 {
		goto bC
	}
	qc = 1
	qd = a0 + qc
	if uint32(qd) <= 307200 {
		a0 = qd
		goto gF
	}
	qe = qc
gG:
	qf = qe
gH:
	if qf == 0 {
		goto gI
	}
gJ:
	h = 27
	goto d
eL:
	BJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	BK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+278)))
	if BK&8 != 0 {
		goto P
	}
	BL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1023)))
	if BL == 0 {
		goto gK
	}
	if uint32(l2) < 14 {
		goto P
	}
gL:
	BN = 9159374
	pw = 14
	if l1 == 0 {
		goto gM
	}
	fM = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if fM == 0 {
		goto gN
	}
	fN = 9159375
	fO = l1
	fP = pw
	px = fM
gO:
	BO = int32(*(*uint8)(unsafe.Add(a, uint32(px)+uint32(_consts[60]))))
	BP = int32(*(*uint8)(unsafe.Add(a, uint32(fO))))
	BQ = int32(*(*uint8)(unsafe.Add(a, uint32(BP)+uint32(_consts[60]))))
	if BO != BQ {
		goto gP
	}
	py = 1
	fQ = fO + py
	fR = fP - py
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(fN))))
	if cu == 0 {
		fS = fQ
		fT = cu
		fU = fR
		goto bD
	}
	pz = 1
	if fP != pz {
		fN = fN + pz
		fO = fQ
		fP = fR
		px = cu
		goto gO
	}
	fS = fQ
	fT = cu
	fU = fR
bD:
	if fU == 0 {
		goto gQ
	}
	BR = int32(*(*uint8)(unsafe.Add(a, uint32(fT)+uint32(_consts[60]))))
	BS = int32(*(*uint8)(unsafe.Add(a, uint32(fS))))
	BT = int32(*(*uint8)(unsafe.Add(a, uint32(BS)+uint32(_consts[60]))))
	cv = base.B2i32(BR == BT)
aw:
	if cv == 0 {
		goto bq
	}
	pA = l0 + 248
	BU = Fn21750(m, l1+14, pA)
	a = m.M
	BV = m.ExcPending
	if BV != 0 {
		goto a
	}
	if BU != 0 {
		goto gR
	}
gS:
	BW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1030)))
	if BW&1 == 0 {
		goto b
	}
	Gy = *(*int64)(unsafe.Add(a, uint32(l0)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+2200)) = Gy
	goto b
eK:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	if b5&2048 != 0 {
		b8 = b5
		goto ax
	}
	if uint32(l2) < 15 {
		b8 = b5
		goto ax
	}
	zV = *(*int32)(unsafe.Add(a, uint32(l0)+1033))
	if zV&1 != 0 {
		b8 = b5
		goto ax
	}
	zW = 9159038
	nR = 15
	if l1 == 0 {
		goto gT
	}
	eB = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if eB == 0 {
		goto gU
	}
	eC = 9159039
	eD = l1
	eE = nR
	nS = eB
gV:
	zX = int32(*(*uint8)(unsafe.Add(a, uint32(nS)+uint32(_consts[60]))))
	zY = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	zZ = int32(*(*uint8)(unsafe.Add(a, uint32(zY)+uint32(_consts[60]))))
	if zX != zZ {
		goto gW
	}
	nT = 1
	eF = eD + nT
	eG = eE - nT
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(eC))))
	if b6 == 0 {
		eH = eF
		eI = b6
		eJ = eG
		goto bE
	}
	nU = 1
	if eE != nU {
		eC = eC + nU
		eD = eF
		eE = eG
		nS = b6
		goto gV
	}
	eH = eF
	eI = b6
	eJ = eG
bE:
	if eJ == 0 {
		goto gX
	}
	z0 = int32(*(*uint8)(unsafe.Add(a, uint32(eI)+uint32(_consts[60]))))
	z1 = int32(*(*uint8)(unsafe.Add(a, uint32(eH))))
	z2 = int32(*(*uint8)(unsafe.Add(a, uint32(z1)+uint32(_consts[60]))))
	b7 = base.B2i32(z0 == z2)
ay:
	if b7 != 0 {
		goto gY
	}
	z3 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	b8 = z3
ax:
	if b8&2048 != 0 {
		goto az
	}
	b9 = l0 + 780
	nV = 33
	nW = 0
	nX = *(*int32)(unsafe.Add(a, uint32(b9)))
	z4 = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+62)))
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(z4)+uint32(_consts[73]))))
	nZ = nY & nV
	n0 = *(*int32)(unsafe.Add(a, uint32(nX+nZ<<2)))
	if n0 == nW {
		goto gZ
	}
	z5 = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	z6 = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	eK = nZ
	n1 = n0
	n2 = nW
g0:
	z7 = int32(*(*uint8)(unsafe.Add(a, uint32(eK+z5))))
	if z7 == nV {
		eN = n1
		goto bF
	}
	eL = 0
	eM = (eK + 1) & nY
	n3 = *(*int32)(unsafe.Add(a, uint32(nX+eM<<2)))
	if n3 == eL {
		eN = eL
		goto bF
	}
	z8 = int32(*(*uint8)(unsafe.Add(a, uint32(eM+z6))))
	n4 = n2 + 1
	if uint32(n4&255) <= uint32(z8) {
		eK = eM
		n1 = n3
		n2 = n4
		goto g0
	}
	eN = eL
bF:
	n5 = eN
g1:
	if uint32(l2) < 17 {
		goto az
	}
	if n5 == 0 {
		goto az
	}
	z9 = 9159054
	n6 = 17
	if l1 == 0 {
		goto g2
	}
	eO = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if eO == 0 {
		goto g3
	}
	eP = 9159055
	eQ = l1
	eR = n6
	n7 = eO
g4:
	Aa = int32(*(*uint8)(unsafe.Add(a, uint32(n7)+uint32(_consts[60]))))
	Ab = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	Ac = int32(*(*uint8)(unsafe.Add(a, uint32(Ab)+uint32(_consts[60]))))
	if Aa != Ac {
		goto g5
	}
	n8 = 1
	eS = eQ + n8
	eT = eR - n8
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(eP))))
	if ca == 0 {
		eU = eS
		eV = ca
		eW = eT
		goto bG
	}
	n9 = 1
	if eR != n9 {
		eP = eP + n9
		eQ = eS
		eR = eT
		n7 = ca
		goto g4
	}
	eU = eS
	eV = ca
	eW = eT
bG:
	if eW == 0 {
		goto g6
	}
	Ad = int32(*(*uint8)(unsafe.Add(a, uint32(eV)+uint32(_consts[60]))))
	Ae = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	Af = int32(*(*uint8)(unsafe.Add(a, uint32(Ae)+uint32(_consts[60]))))
	cb = base.B2i32(Ad == Af)
aA:
	if cb == 0 {
		goto bH
	}
	Ag = Fn21568(m, l0, l1+17, 0)
	a = m.M
	Ah = m.ExcPending
	if Ah != 0 {
		goto a
	}
	e = Ag
	goto c
eJ:
	yi = *(*int32)(unsafe.Add(a, uint32(l0)+1048))
	if yi == 0 {
		goto b
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k0 != 0 {
		goto g7
	}
g8:
	yk = *(*int32)(unsafe.Add(a, uint32(l0)+1540))
	yl = *(*int32)(unsafe.Add(a, uint32(yk)))
	ym = *(*int32)(unsafe.Add(a, uint32(yl)+24))
	k1 = ym
g9:
	if uint32(l2) < 8 {
		goto b
	}
	if k1&1 == 0 {
		goto b
	}
	yn = 9159466
	k2 = 8
	if l1 == 0 {
		goto ha
	}
	dU = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if dU == 0 {
		goto hb
	}
	dV = 9159467
	dW = l1
	dX = k2
	k3 = dU
hc:
	yo = int32(*(*uint8)(unsafe.Add(a, uint32(k3)+uint32(_consts[60]))))
	yp = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	yq = int32(*(*uint8)(unsafe.Add(a, uint32(yp)+uint32(_consts[60]))))
	if yo != yq {
		goto hd
	}
	k4 = 1
	dY = dW + k4
	dZ = dX - k4
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	if bG == 0 {
		d0 = dY
		d1 = bG
		d2 = dZ
		goto bI
	}
	k5 = 1
	if dX != k5 {
		dV = dV + k5
		dW = dY
		dX = dZ
		k3 = bG
		goto hc
	}
	d0 = dY
	d1 = bG
	d2 = dZ
bI:
	if d2 == 0 {
		goto he
	}
	yr = int32(*(*uint8)(unsafe.Add(a, uint32(d1)+uint32(_consts[60]))))
	ys = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	yt = int32(*(*uint8)(unsafe.Add(a, uint32(ys)+uint32(_consts[60]))))
	bH = base.B2i32(yr == yt)
aB:
	if bH == 0 {
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+1048))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+1540))
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+197)))
	if k6 == 20 {
		goto hf
	}
	k7 = 8
hg:
	if k6 == 30 {
		goto hh
	}
	bI = k7
hi:
	c = m.G0
	f = c + -64
	m.G0 = f
	d4 = l1 + 8
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = d4
	k8 = c + -40
	bJ = c + -36
	d5 = *(*int32)(unsafe.Add(a, uint32(k8)))
	bK = Fn28017(m, d5, 9300123)
	a = m.M
	if bK != 0 {
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = bK
	k9 = 2
hk:
	if k9 != 0 {
		goto bJ
	}
	ao = c + -36
	la = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if la == 0 {
		goto aC
	}
	yu = *(*int32)(unsafe.Add(a, uint32(ao)))
	bL = la - 1
	d6 = yu
hl:
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(d6))))
	if base.B2i32(lb != 32)&base.B2i32(lb != 9) == 0 {
		goto hm
	}
	yv = *(*int32)(unsafe.Add(a, uint32(ao)))
	bM = bL
hn:
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(bM+yv))))
	if base.B2i32(lf != 32)&base.B2i32(lf != 9) != 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bM
	lg = bM - 1
	if lg != -1 {
		bM = lg
		goto hn
	}
aC:
	lh = c + -36
	li = 8621936
	lj = Fn28022(m, li)
	a = m.M
	yw = *(*int32)(unsafe.Add(a, uint32(lh)+4))
	if lj == yw {
		goto ho
	}
	lk = 0
hp:
	if lk == 0 {
		goto bJ
	}
	Fn21535(m, d3, aM, bI)
	a = m.M
	yz = m.ExcPending
	if yz != 0 {
		goto a
	}
e:
	nQ = 0
hq:
	m.G0 = f - -64
	e = nQ
	goto c
g7:
	yj = int32(*(*uint8)(unsafe.Add(a, uint32(k0)+440)))
	if yj&2 != 0 {
		k1 = 0
		goto g9
	}
	goto g8
ha:
	bH = base.B2i32(yn|l1 == 0) & 1
	goto aB
hb:
	d0 = l1
	d1 = dU
	d2 = k2
	goto bI
hd:
	bH = 0
	goto aB
he:
	bH = 1
	goto aB
hf:
	k7 = 16
	goto hg
hh:
	bI = 32
	goto hi
bJ:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = d4
	yA = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	if yA == 0 {
		goto e
	}
	w = d3 + 4
	bN = t
hr:
	d7 = c + -40
	d8 = c + -36
	yB = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int64)(unsafe.Add(a, uint32(d8))) = 0
	aN = 0
hs:
	ll = aN + yB
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(ll))))
	if lm == 0 {
		goto bK
	}
	if lm == 61 {
		goto bK
	}
	ln = 1
	lo = aN + ln
	if uint32(lo) <= 4095 {
		aN = lo
		goto hs
	}
	lp = ln
ht:
	lq = lp
hu:
	if lq != 0 {
		goto e
	}
	ap = c + -36
	lr = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if lr == 0 {
		goto aD
	}
	yD = *(*int32)(unsafe.Add(a, uint32(ap)))
	bO = lr - 1
	d9 = yD
hv:
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	if base.B2i32(ls != 32)&base.B2i32(ls != 9) == 0 {
		goto hw
	}
	yE = *(*int32)(unsafe.Add(a, uint32(ap)))
	bP = bO
hx:
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(bP+yE))))
	if base.B2i32(lw != 32)&base.B2i32(lw != 9) != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = bP
	lx = bP - 1
	if lx != -1 {
		bP = lx
		goto hx
	}
aD:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	yF = *(*int32)(unsafe.Add(a, uint32(f)+32))
	switch yF - 2 {
	case 0:
		goto hy
	default:
	case 6:
		goto hz
	}
bL:
	ab = 0
T:
	ly = c + -40
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	yJ = int32(*(*uint8)(unsafe.Add(a, uint32(lz))))
	if yJ == 61 {
		goto hA
	}
	lA = 5
hB:
	if lA != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = 0
	lB = c + -40
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	yK = int32(*(*uint8)(unsafe.Add(a, uint32(lC))))
	if yK == 34 {
		goto hC
	}
	lD = 5
hD:
	if lD != 0 {
		goto e
	}
	lE = c + -40
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	yL = int32(*(*uint8)(unsafe.Add(a, uint32(lF))))
	if yL == 58 {
		goto hE
	}
	lG = 5
hF:
	if lG != 0 {
		goto hG
	}
	mc = c + -48
	md = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	yX = Fn28022(m, md)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mc)+4)) = yX
	*(*int32)(unsafe.Add(a, uint32(mc))) = md
hH:
	me = c + -40
	mf = c + -8
	tb = 0
	*(*int64)(unsafe.Add(a, uint32(mf))) = tb
	mg = 8
	mh = *(*int32)(unsafe.Add(a, uint32(me)))
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(mh))))
	if uint32((mi-58)&255) < 246 {
		ee = mg
		goto bM
	}
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(mi)+uint32(_consts[55]))))
	if mj == 0 {
		ee = mg
		goto bM
	}
	mk = mj
	bR = mh + 1
	im = tb
hI:
	tc = base.I64_extend_i32_u(mk) & 15
	Go = base.I64_div_s(65535-tc, int64(10))
	if Go < im {
		goto hJ
	}
	td = im*10 + tc
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if uint32((ml-58)&255) < 246 {
		goto hK
	}
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(ml)+uint32(_consts[55]))))
	if mm != 0 {
		mk = mm
		bR = bR + 1
		im = td
		goto hI
	}
hK:
	*(*int32)(unsafe.Add(a, uint32(me))) = bR
	*(*int64)(unsafe.Add(a, uint32(mf))) = td
	ee = 0
bM:
	mn = ee
hL:
	if mn == 0 {
		goto hM
	}
	if l0 == 0 {
		goto e
	}
	yY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if yY&8 == 0 {
		goto e
	}
	mo = 9221488
	mp = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if mp == 0 {
		aq = mo
		goto z
	}
	yZ = *(*int32)(unsafe.Add(a, uint32(mp)+4))
	if yZ <= 0 {
		goto e
	}
	aq = mo
z:
	Fn21517(m, l0, aq, 0)
	a = m.M
	y0 = m.ExcPending
	if y0 != 0 {
		goto a
	}
	goto e
hj:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = d5
	*(*int32)(unsafe.Add(a, uint32(k8))) = bK + d5
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = bK
	k9 = 0
	goto hk
hm:
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bL
	lc = 1
	ld = d6 + lc
	*(*int32)(unsafe.Add(a, uint32(ao))) = ld
	le = bL - lc
	if le != -1 {
		bL = le
		d6 = ld
		goto hl
	}
	goto aC
ho:
	yx = *(*int32)(unsafe.Add(a, uint32(lh)))
	yy = Fn21954(m, yx, li, lj)
	a = m.M
	lk = base.B2i32(yy != 0)
	goto hp
hN:
	if aN == 0 {
		goto hO
	}
	yC = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = yC
	*(*int32)(unsafe.Add(a, uint32(d8)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(d7))) = ll
	lp = 0
	goto ht
bK:
	goto hN
hO:
	lq = 2
	goto hu
hw:
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = bO
	lt = 1
	lu = d9 + lt
	*(*int32)(unsafe.Add(a, uint32(ap))) = lu
	lv = bO - lt
	if lv != -1 {
		bO = lv
		d9 = lu
		goto hv
	}
	goto aD
hz:
	Gn = *(*int64)(unsafe.Add(a, uint32(bQ)))
	if Gn != 3543824036607063144 {
		goto bL
	}
	ab = 8
	goto T
hy:
	yG = int32(*(*uint16)(unsafe.Add(a, uint32(bQ))))
	if yG == 12648 {
		goto hP
	}
	yH = int32(*(*uint16)(unsafe.Add(a, uint32(bQ))))
	if yH == 12904 {
		goto hQ
	}
	yI = int32(*(*uint16)(unsafe.Add(a, uint32(bQ))))
	if yI != 13160 {
		goto bL
	}
	ab = 32
	goto T
hP:
	ab = 8
	goto T
hQ:
	ab = 16
	goto T
hA:
	*(*int32)(unsafe.Add(a, uint32(ly))) = lz + 1
	lA = 0
	goto hB
hC:
	*(*int32)(unsafe.Add(a, uint32(lB))) = lC + 1
	lD = 0
	goto hD
hM:
	Gp = *(*int64)(unsafe.Add(a, uint32(f)+56))
	mq = c + -40
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	y1 = int32(*(*uint8)(unsafe.Add(a, uint32(mr))))
	if y1 == 34 {
		goto hR
	}
	ms = 5
hS:
	if ms != 0 {
		goto e
	}
	mt = c + -40
	y2 = *(*int32)(unsafe.Add(a, uint32(mt)))
	ef = y2
hT:
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	if base.B2i32(mu != 32)&base.B2i32(mu != 9) == 0 {
		goto hU
	}
	mw = c + -40
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	y3 = int32(*(*uint8)(unsafe.Add(a, uint32(mx))))
	if y3 == 59 {
		goto hV
	}
	my = 5
hW:
	if my != 0 {
		goto bN
	}
	eg = c + -40
	eh = c + -8
	y4 = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int64)(unsafe.Add(a, uint32(eh))) = 0
	aQ = 0
hX:
	mz = aQ + y4
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(mz))))
	if mA == 0 {
		goto bO
	}
	if mA == 61 {
		goto bO
	}
	mB = 1
	mC = aQ + mB
	if uint32(mC) <= 4095 {
		aQ = mC
		goto hX
	}
	mD = mB
hY:
	mE = mD
hZ:
	if mE != 0 {
		goto bN
	}
	Y = 86400
	G = 0
h0:
	mF = c + -40
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	y6 = int32(*(*uint8)(unsafe.Add(a, uint32(mG))))
	if y6 == 61 {
		goto h1
	}
	mH = 5
h2:
	if mH != 0 {
		I = Y
		L = G
		goto n
	}
	ar = c + -8
	mI = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if mI == 0 {
		goto aE
	}
	y7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	bS = mI - 1
	ei = y7
h3:
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	if base.B2i32(mJ != 32)&base.B2i32(mJ != 9) == 0 {
		goto h4
	}
	y8 = *(*int32)(unsafe.Add(a, uint32(ar)))
	bT = bS
h5:
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(bT+y8))))
	if base.B2i32(mN != 32)&base.B2i32(mN != 9) != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = bT
	mO = bT - 1
	if mO != -1 {
		bT = mO
		goto h5
	}
aE:
	mP = c + -40
	y9 = *(*int32)(unsafe.Add(a, uint32(mP)))
	ej = y9
h6:
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	if base.B2i32(mQ != 32)&base.B2i32(mQ != 9) == 0 {
		goto h7
	}
	za = *(*int32)(unsafe.Add(a, uint32(f)+24))
	zb = int32(*(*uint8)(unsafe.Add(a, uint32(za))))
	if zb == 34 {
		goto h8
	}
	mZ = c + -40
	bU = c + -16
	er = *(*int32)(unsafe.Add(a, uint32(mZ)))
	bV = Fn28017(m, er, 9352188)
	a = m.M
	if bV != 0 {
		goto h9
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = bV
	m0 = 2
ia:
	if m0 != 0 {
		I = Y
		L = G
		goto n
	}
ib:
	at = c + -16
	m1 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if m1 == 0 {
		goto aF
	}
	zf = *(*int32)(unsafe.Add(a, uint32(at)))
	bW = m1 - 1
	es = zf
ic:
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	if base.B2i32(m2 != 32)&base.B2i32(m2 != 9) == 0 {
		goto id
	}
	zg = *(*int32)(unsafe.Add(a, uint32(at)))
	bX = bW
ie:
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(bX+zg))))
	if base.B2i32(m6 != 32)&base.B2i32(m6 != 9) != 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bX
	m7 = bX - 1
	if m7 != -1 {
		bX = m7
		goto ie
	}
aF:
	m8 = c + -8
	m9 = 9003520
	na = Fn28022(m, m9)
	a = m.M
	zh = *(*int32)(unsafe.Add(a, uint32(m8)+4))
	if na == zh {
		goto ig
	}
	bY = 0
ih:
	if bY == 0 {
		goto ii
	}
ij:
	nf = *(*int32)(unsafe.Add(a, uint32(f)+48))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = nf
	zn = *(*int32)(unsafe.Add(a, uint32(f)+52))
	ng = c + -28
	nh = c + -24
	te = 0
	*(*int64)(unsafe.Add(a, uint32(nh))) = te
	ni = 8
	nj = *(*int32)(unsafe.Add(a, uint32(ng)))
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(nj))))
	if uint32((nk-58)&255) < 246 {
		et = ni
		goto bP
	}
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(nk)+uint32(_consts[55]))))
	if nl == 0 {
		et = ni
		goto bP
	}
	nm = nl
	bZ = nj + 1
	in = te
ik:
	tf = base.I64_extend_i32_u(nm) & 15
	Gq = base.I64_div_s(9223372036854775807-tf, int64(10))
	if Gq < in {
		goto il
	}
	tg = in*10 + tf
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if uint32((nn-58)&255) < 246 {
		goto im
	}
	no = int32(*(*uint8)(unsafe.Add(a, uint32(nn)+uint32(_consts[55]))))
	if no != 0 {
		nm = no
		bZ = bZ + 1
		in = tg
		goto ik
	}
im:
	*(*int32)(unsafe.Add(a, uint32(ng))) = bZ
	*(*int64)(unsafe.Add(a, uint32(nh))) = tg
	et = 0
bP:
	np = et
in:
	if np != 0 {
		I = Y
		L = G
		goto n
	}
	zo = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if zo != nf+zn {
		I = Y
		L = G
		goto n
	}
	th = *(*int64)(unsafe.Add(a, uint32(f)+40))
	if bY != 0 {
		goto io
	}
	ti = Y
ip:
	if th == 1 {
		goto iq
	}
	nq = G
ir:
	if bY != 0 {
		goto is
	}
	nr = nq
it:
	de = ti
	b0 = nr
iu:
	ns = c + -40
	zp = *(*int32)(unsafe.Add(a, uint32(ns)))
	eu = zp
iv:
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(eu))))
	if base.B2i32(nt != 32)&base.B2i32(nt != 9) == 0 {
		goto iw
	}
	nv = c + -40
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	zq = int32(*(*uint8)(unsafe.Add(a, uint32(nw))))
	if zq == 59 {
		goto ix
	}
	nx = 5
iy:
	if nx != 0 {
		I = de
		L = b0
		goto n
	}
	ev = c + -40
	ew = c + -8
	zr = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int64)(unsafe.Add(a, uint32(ew))) = 0
	aS = 0
iz:
	ny = aS + zr
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(ny))))
	if nz == 0 {
		goto bQ
	}
	if nz == 61 {
		goto bQ
	}
	nA = 1
	nB = aS + nA
	if uint32(nB) <= 4095 {
		aS = nB
		goto iz
	}
	nC = nA
iA:
	nD = nC
iB:
	if nD == 0 {
		Y = de
		G = b0
		goto h0
	}
	I = de
	L = b0
n:
	if ab == 0 {
		aV = bN
		goto A
	}
	if bN == 0 {
		goto iC
	}
iD:
	zu = int32(*(*uint16)(unsafe.Add(a, uint32(aM)+20)))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	au = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	aT = Fn28022(m, au)
	a = m.M
	if 3 <= uint32(aT) {
		goto iE
	}
	if aT != 0 {
		goto bR
	}
	ex = au
	ac = 0
bS:
	if uint32(b1) < 3 {
		av = b1
		ey = b2
		goto bT
	}
	zx = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if zx != 91 {
		av = b1
		ey = b2
		goto bT
	}
	av = b1 - 2
	ey = b2 + 1
bT:
	if ac == 0 {
		goto bU
	}
	if av == 0 {
		goto bU
	}
	zy = *(*int32)(unsafe.Add(a, _consts[57]))
	x = m.T0[zy].(func(*base.Module, int32, int32) int32)(m, 1, av+ac+58)
	a = m.M
	zz = m.ExcPending
	if zz != 0 {
		goto a
	}
	if x != 0 {
		goto iF
	}
bU:
	nQ = 27
	goto hq
hE:
	*(*int32)(unsafe.Add(a, uint32(lE))) = lF + 1
	lG = 0
	goto hF
hG:
	lH = c + -40
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	yM = int32(*(*uint8)(unsafe.Add(a, uint32(lI))))
	if yM == 91 {
		goto iG
	}
	lJ = 5
iH:
	if lJ != 0 {
		goto iI
	}
	ec = c + -40
	ed = c + -48
	yR = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int64)(unsafe.Add(a, uint32(ed))) = 0
	aP = 0
iJ:
	lS = aP + yR
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(lS))))
	if lT == 0 {
		goto bV
	}
	if lT == 93 {
		goto bV
	}
	lU = 1
	lV = aP + lU
	if uint32(lV) <= 46 {
		aP = lV
		goto iJ
	}
	lW = lU
iK:
	lX = lW
iL:
	if lX == 0 {
		goto iM
	}
iN:
	if l0 == 0 {
		goto e
	}
	yU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if yU&8 == 0 {
		goto e
	}
	l7 = 9221681
	l8 = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if l8 == 0 {
		aq = l7
		goto z
	}
	yV = *(*int32)(unsafe.Add(a, uint32(l8)+4))
	if 0 < yV {
		aq = l7
		goto z
	}
	goto e
bW:
	l9 = c + -40
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	yW = int32(*(*uint8)(unsafe.Add(a, uint32(ma))))
	if yW == 58 {
		goto iO
	}
	mb = 5
iP:
	if mb == 0 {
		goto hH
	}
	goto e
iG:
	*(*int32)(unsafe.Add(a, uint32(lH))) = lI + 1
	lJ = 0
	goto iH
iI:
	ea = c + -40
	eb = c + -48
	yN = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int64)(unsafe.Add(a, uint32(eb))) = 0
	aO = 0
iQ:
	lK = aO + yN
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(lK))))
	if lL == 0 {
		goto bX
	}
	if lL == 58 {
		goto bX
	}
	lM = 1
	lN = aO + lM
	if uint32(lN) <= 2048 {
		aO = lN
		goto iQ
	}
	lO = lM
iR:
	lP = lO
iS:
	if lP == 0 {
		goto bW
	}
	if l0 == 0 {
		goto e
	}
	yP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if yP&8 == 0 {
		goto e
	}
	lQ = 9221649
	lR = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if lR == 0 {
		aq = lQ
		goto z
	}
	yQ = *(*int32)(unsafe.Add(a, uint32(lR)+4))
	if 0 < yQ {
		aq = lQ
		goto z
	}
	goto e
iT:
	if aO == 0 {
		goto iU
	}
	yO = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = yO
	*(*int32)(unsafe.Add(a, uint32(eb)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(ea))) = lK
	lO = 0
	goto iR
bX:
	goto iT
iU:
	lP = 2
	goto iS
iV:
	if aP == 0 {
		goto iW
	}
	yS = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = yS
	*(*int32)(unsafe.Add(a, uint32(ed)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(ec))) = lS
	lW = 0
	goto iK
bV:
	goto iV
iW:
	lX = 2
	goto iL
iM:
	lY = c + -40
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	yT = int32(*(*uint8)(unsafe.Add(a, uint32(lZ))))
	if yT == 93 {
		goto iX
	}
	l6 = 5
iY:
	if l6 == 0 {
		goto bW
	}
	goto iN
iX:
	*(*int32)(unsafe.Add(a, uint32(lY))) = lZ + 1
	l6 = 0
	goto iY
iO:
	*(*int32)(unsafe.Add(a, uint32(l9))) = ma + 1
	mb = 0
	goto iP
hJ:
	mn = 7
	goto hL
hR:
	*(*int32)(unsafe.Add(a, uint32(mq))) = mr + 1
	ms = 0
	goto hS
hU:
	mv = ef + 1
	*(*int32)(unsafe.Add(a, uint32(mt))) = mv
	ef = mv
	goto hT
bN:
	I = 86400
	L = 0
	goto n
hV:
	*(*int32)(unsafe.Add(a, uint32(mw))) = mx + 1
	my = 0
	goto hW
iZ:
	if aQ == 0 {
		goto i0
	}
	y5 = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = y5
	*(*int32)(unsafe.Add(a, uint32(eh)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(eg))) = mz
	mD = 0
	goto hY
bO:
	goto iZ
i0:
	mE = 2
	goto hZ
h1:
	*(*int32)(unsafe.Add(a, uint32(mF))) = mG + 1
	mH = 0
	goto h2
h4:
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = bS
	mK = 1
	mL = ei + mK
	*(*int32)(unsafe.Add(a, uint32(ar))) = mL
	mM = bS - mK
	if mM != -1 {
		bS = mM
		ei = mL
		goto h3
	}
	goto aE
h7:
	mR = ej + 1
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR
	ej = mR
	goto h6
h8:
	ek = c + -40
	el = c + -16
	mS = 4095
	mT = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int64)(unsafe.Add(a, uint32(el))) = 0
	zc = int32(*(*uint8)(unsafe.Add(a, uint32(mT))))
	if zc != 34 {
		goto i1
	}
	as = mT
	aR = 0
i2:
	mU = as + 1
	em = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	if em != 92 {
		goto i3
	}
	zd = int32(*(*uint8)(unsafe.Add(a, uint32(as)+2)))
	if zd == 0 {
		en = aR
		eo = mU
		goto bY
	}
	mV = 1
	mW = aR + mV
	if uint32(mS) < uint32(mW) {
		ep = mV
		goto bZ
	}
	en = mW
	eo = as + 2
bY:
	mX = 1
	mY = en + mX
	if uint32(mY) <= uint32(mS) {
		as = eo
		aR = mY
		goto i2
	}
	ep = mX
bZ:
	eq = ep
b0:
	if eq == 0 {
		goto ib
	}
	I = Y
	L = G
	goto n
i1:
	eq = 3
	goto b0
i4:
	ze = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = ze + 1
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(ek))) = as + 2
	ep = 0
	goto bZ
i3:
	if em == 0 {
		goto i5
	}
	if em == 34 {
		goto i4
	}
	en = aR
	eo = mU
	goto bY
i5:
	eq = 4
	goto b0
h9:
	*(*int32)(unsafe.Add(a, uint32(bU))) = er
	*(*int32)(unsafe.Add(a, uint32(mZ))) = bV + er
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = bV
	m0 = 0
	goto ia
id:
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bW
	m3 = 1
	m4 = es + m3
	*(*int32)(unsafe.Add(a, uint32(at))) = m4
	m5 = bW - m3
	if m5 != -1 {
		bW = m5
		es = m4
		goto ic
	}
	goto aF
ig:
	zi = *(*int32)(unsafe.Add(a, uint32(m8)))
	zj = Fn21954(m, zi, m9, na)
	a = m.M
	bY = base.B2i32(zj != 0)
	goto ih
ii:
	nb = c + -8
	nc = 8441121
	nd = Fn28022(m, nc)
	a = m.M
	zk = *(*int32)(unsafe.Add(a, uint32(nb)+4))
	if nd == zk {
		goto i6
	}
	ne = 0
i7:
	if ne == 0 {
		de = Y
		b0 = G
		goto iu
	}
	goto ij
i6:
	zl = *(*int32)(unsafe.Add(a, uint32(nb)))
	zm = Fn21954(m, zl, nc, nd)
	a = m.M
	ne = base.B2i32(zm != 0)
	goto i7
il:
	np = 7
	goto in
io:
	ti = th
	goto ip
iq:
	nq = 1
	goto ir
is:
	nr = G
	goto it
iw:
	nu = eu + 1
	*(*int32)(unsafe.Add(a, uint32(ns))) = nu
	eu = nu
	goto iv
ix:
	*(*int32)(unsafe.Add(a, uint32(nv))) = nw + 1
	nx = 0
	goto iy
i8:
	if aS == 0 {
		goto i9
	}
	zs = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = zs
	*(*int32)(unsafe.Add(a, uint32(ew)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(ev))) = ny
	nC = 0
	goto iA
bQ:
	goto i8
i9:
	nD = 2
	goto iB
A:
	nN = c + -40
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	zS = int32(*(*uint8)(unsafe.Add(a, uint32(nO))))
	if zS == 44 {
		goto ja
	}
	nP = 5
jb:
	if nP != 0 {
		goto e
	}
	zT = *(*int32)(unsafe.Add(a, uint32(f)+24))
	zU = int32(*(*uint8)(unsafe.Add(a, uint32(zT))))
	if zU != 0 {
		bN = aV
		goto hr
	}
	goto e
iC:
	Fn21535(m, d3, aM, bI)
	a = m.M
	zt = m.ExcPending
	if zt != 0 {
		goto a
	}
	goto iD
bR:
	zw = int32(*(*uint8)(unsafe.Add(a, uint32(aT+au-1))))
	ex = au
	ac = aT - base.B2i32(zw == 46)
	goto bS
iE:
	zv = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if zv != 91 {
		goto bR
	}
	ex = au + 1
	ac = aT - 2
	goto bS
iF:
	ez = x + 56
	*(*int32)(unsafe.Add(a, uint32(x))) = ez
	if ac != 0 {
		goto jc
	}
jd:
	nE = base.I32_wrap_i64(Gp)
	nF = ac + ez + 1
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = nF
	if av != 0 {
		goto je
	}
jf:
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bI
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(nE)
	*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(zu)
	zA = m.G0
	aU = zA - 16
	m.G0 = aU
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = 0
	tj = 1000000000
	zB = Fn27780(m, 0, tj, aU+8)
	a = m.M
	Gr = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	tk = base.I64_div_u_s(Gr, tj)
	m.G0 = aU + 16
	zC = int32(*(*uint8)(unsafe.Add(a, uint32(x)+48)))
	zD = zC&254 | L
	*(*uint8)(unsafe.Add(a, uint32(x)+48)) = uint8(zD)
	io = I + tk
	if base.B2i32(I < 0)^base.B2i32(io < tk) != 0 {
		goto jg
	}
	tl = io
jh:
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = tl
	zE = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if 5000 <= uint32(zE) {
		goto b1
	}
ji:
	b3 = bN + 1
	z = x + 32
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(z))) = w
	nH = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if nH == 0 {
		goto jj
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eA = b4 + 12
	if b4 != 0 {
		goto jk
	}
	nI = w
jl:
	zK = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = b4
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = zK
	if b4 != 0 {
		goto jm
	}
	zL = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(zL)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(w))) = z
b2:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = nH + 1
	if l0 == 0 {
		aV = b3
		goto A
	}
	zM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if zM&8 == 0 {
		aV = b3
		goto A
	}
	nK = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if nK != 0 {
		goto jn
	}
jo:
	nL = ab - 8
	if uint32(nL) <= 24 {
		goto jp
	}
	nM = 9357320
jq:
	zP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	zQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = nM
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = nE & 65535
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = zP
	*(*int32)(unsafe.Add(a, uint32(f))) = zQ
	Fn21517(m, l0, 8565364, f)
	a = m.M
	zR = m.ExcPending
	if zR != 0 {
		goto a
	}
	aV = b3
	goto A
jc:
	base.MemoryCopy(m, ez, ex, ac)
	goto jd
je:
	base.MemoryCopy(m, nF, ey, av)
	goto jf
jg:
	tl = io>>63 ^ int64(-9223372036854775807-1)
	goto jh
b1:
	nG = *(*int32)(unsafe.Add(a, uint32(w)))
	zF = *(*int32)(unsafe.Add(a, uint32(nG)+4))
	Fn21636(m, nG)
	a = m.M
	zG = m.ExcPending
	if zG != 0 {
		goto a
	}
	zH = *(*int32)(unsafe.Add(a, _consts[58]))
	m.T0[zH].(func(*base.Module, int32))(m, zF)
	a = m.M
	zI = m.ExcPending
	if zI != 0 {
		goto a
	}
	zJ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if 4999 < uint32(zJ) {
		goto b1
	}
	goto ji
jj:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = z
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = z
	goto b2
jk:
	nI = eA
	goto jl
b3:
	*(*int32)(unsafe.Add(a, uint32(eA))) = z
	goto b2
jr:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = z
	goto b3
jm:
	nJ = *(*int32)(unsafe.Add(a, uint32(eA)))
	if nJ == 0 {
		goto jr
	}
	*(*int32)(unsafe.Add(a, uint32(nJ)+8)) = z
	goto b3
jn:
	zN = *(*int32)(unsafe.Add(a, uint32(nK)+4))
	if zN <= 0 {
		aV = b3
		goto A
	}
	goto jo
jp:
	zO = *(*int32)(unsafe.Add(a, uint32(nL<<2)+uint32(_consts[76])))
	nM = zO
	goto jq
ja:
	*(*int32)(unsafe.Add(a, uint32(nN))) = nO + 1
	nP = 0
	goto jb
b4:
	AQ = base.B2i32(uint32(l2) < 11)
	if uint32(l2) < 11 {
		goto B
	}
	AR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+197)))
	if 19 < uint32(AR) {
		goto B
	}
	AS = 9158822
	oS = 11
	if l1 == 0 {
		goto js
	}
	fg = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if fg == 0 {
		goto jt
	}
	fh = 9158823
	fi = l1
	fj = oS
	oT = fg
ju:
	AT = int32(*(*uint8)(unsafe.Add(a, uint32(oT)+uint32(_consts[60]))))
	AU = int32(*(*uint8)(unsafe.Add(a, uint32(fi))))
	AV = int32(*(*uint8)(unsafe.Add(a, uint32(AU)+uint32(_consts[60]))))
	if AT != AV {
		goto jv
	}
	oU = 1
	fk = fi + oU
	fl = fj - oU
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(fh))))
	if cj == 0 {
		fm = fk
		fn = cj
		fo = fl
		goto b5
	}
	oV = 1
	if fj != oV {
		fh = fh + oV
		fi = fk
		fj = fl
		oT = cj
		goto ju
	}
	fm = fk
	fn = cj
	fo = fl
b5:
	if fo == 0 {
		goto jw
	}
	AW = int32(*(*uint8)(unsafe.Add(a, uint32(fn)+uint32(_consts[60]))))
	AX = int32(*(*uint8)(unsafe.Add(a, uint32(fm))))
	AY = int32(*(*uint8)(unsafe.Add(a, uint32(AX)+uint32(_consts[60]))))
	ck = base.B2i32(AW == AY)
aG:
	if uint32(l2) < 17 {
		goto B
	}
	if ck == 0 {
		goto B
	}
	oW = 11
	cl = 5
	N = 0
	AZ = m.G0
	o = AZ - 32
	m.G0 = o
	A0 = Fn21954(m, l1, 9158822, oW)
	a = m.M
	if A0 == N {
		O = N
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = l1 + oW
	A1 = Fn22198(m, o+28, o+20, 9352412)
	a = m.M
	if A1 != 0 {
		O = N
		goto o
	}
	Fn22199(m, o+20)
	a = m.M
	oX = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if uint32(oX) < uint32(cl) {
		O = N
		goto o
	}
	oY = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = oY
	fp = oY
	cm = oX
jx:
	A2 = Fn21954(m, fp, 8799028, cl)
	a = m.M
	if A2 == 0 {
		goto aH
	}
	A3 = *(*int32)(unsafe.Add(a, uint32(o)+28))
	tq = int64(*(*uint8)(unsafe.Add(a, uint32(A3+cl))))
	if 44 < uint64(tq) {
		goto aH
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(17596481021441))>>(uint(tq)%64)))&1 == 0 {
		goto aH
	}
	O = 1
o:
	m.G0 = o + 32
	if O == 0 {
		goto B
	}
	if g == 0 {
		goto C
	}
	switch int32(1) {
	case 0:
		goto jy
	case 1:
		goto jz
	case 2:
		goto jA
	default:
	}
C:
	e = 0
	goto c
bH:
	Av = 9159217
	ot = 13
	if l1 == 0 {
		goto jB
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if e1 == 0 {
		goto jC
	}
	e2 = 9159218
	e3 = l1
	e4 = ot
	ou = e1
jD:
	Aw = int32(*(*uint8)(unsafe.Add(a, uint32(ou)+uint32(_consts[60]))))
	Ax = int32(*(*uint8)(unsafe.Add(a, uint32(e3))))
	Ay = int32(*(*uint8)(unsafe.Add(a, uint32(Ax)+uint32(_consts[60]))))
	if Aw != Ay {
		goto jE
	}
	ov = 1
	e5 = e3 + ov
	e6 = e4 - ov
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(e2))))
	if ce == 0 {
		e7 = e5
		e8 = ce
		e9 = e6
		goto b6
	}
	ow = 1
	if e4 != ow {
		e2 = e2 + ow
		e3 = e5
		e4 = e6
		ou = ce
		goto jD
	}
	e7 = e5
	e8 = ce
	e9 = e6
b6:
	if e9 == 0 {
		goto jF
	}
	Az = int32(*(*uint8)(unsafe.Add(a, uint32(e8)+uint32(_consts[60]))))
	AA = int32(*(*uint8)(unsafe.Add(a, uint32(e7))))
	AB = int32(*(*uint8)(unsafe.Add(a, uint32(AA)+uint32(_consts[60]))))
	cf = base.B2i32(Az == AB)
aI:
	if cf == 0 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l1
	fa = b + 80
	fb = b - -64
	AC = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int64)(unsafe.Add(a, uint32(fb))) = 0
	aX = 0
jG:
	ox = aX + AC
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(ox))))
	if oy == 0 {
		goto b7
	}
	if oy == 58 {
		goto b7
	}
	oz = 1
	oA = aX + oz
	if uint32(oA) <= 307200 {
		aX = oA
		goto jG
	}
	oB = oz
jH:
	oC = oB
jI:
	if oC == 0 {
		goto jJ
	}
jK:
	e = 27
	goto c
az:
	if uint32(l2) < 13 {
		goto b4
	}
	goto bH
gY:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l1 + 15
jL:
	eX = b + 80
	oa = b - -64
	Ai = *(*int32)(unsafe.Add(a, uint32(eX)))
	aW = Ai
jM:
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if base.B2i32(ob != 32)&base.B2i32(ob != 9) == 0 {
		goto jN
	}
	*(*int64)(unsafe.Add(a, uint32(oa))) = 0
	od = 8
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if uint32((oe-58)&255) < 246 {
		eY = od
		goto b8
	}
	of = int32(*(*uint8)(unsafe.Add(a, uint32(oe)+uint32(_consts[55]))))
	if of == 0 {
		eY = od
		goto b8
	}
	og = of
	cc = aW + 1
	ip = 0
jO:
	tm = base.I64_extend_i32_u(og) & 15
	Gs = base.I64_div_u_s(tm^9223372036854775806, int64(10))
	if Gs < ip {
		goto jP
	}
	tn = ip*10 + tm
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if 246 <= uint32((oh-58)&255) {
		goto jQ
	}
jR:
	*(*int32)(unsafe.Add(a, uint32(eX))) = cc
	*(*int64)(unsafe.Add(a, uint32(oa))) = tn
	eY = 0
b8:
	eZ = eY
jS:
	if eZ != 0 {
		goto jT
	}
	to = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	tp = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if base.B2i32(to != -1)&base.B2i32(to != tp) != 0 {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = tp
	ok = b + 80
	Ar = *(*int32)(unsafe.Add(a, uint32(ok)))
	e0 = Ar
jU:
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(e0))))
	if base.B2i32(ol != 32)&base.B2i32(ol != 9) == 0 {
		goto jV
	}
	on = b + 80
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	As = int32(*(*uint8)(unsafe.Add(a, uint32(oo))))
	if As == 44 {
		goto jW
	}
	op = 5
jX:
	if op == 0 {
		goto jL
	}
	oq = b + 80
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	At = int32(*(*uint8)(unsafe.Add(a, uint32(or))))
	switch At - 10 {
	case 0, 3:
		goto jY
	default:
		os = 6
	}
jZ:
	if os != 0 {
		goto aJ
	}
	Gu = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = Gu
	e = 0
	goto c
gT:
	b7 = base.B2i32(zW|l1 == 0) & 1
	goto ay
gU:
	eH = l1
	eI = eB
	eJ = nR
	goto bE
gW:
	b7 = 0
	goto ay
gX:
	b7 = 1
	goto ay
gZ:
	n5 = 0
	goto g1
g2:
	cb = base.B2i32(z9|l1 == 0) & 1
	goto aA
g3:
	eU = l1
	eV = eO
	eW = n6
	goto bG
g5:
	cb = 0
	goto aA
g6:
	cb = 1
	goto aA
aJ:
	Fn21514(m, l0, 8784477, 0)
	a = m.M
	Au = m.ExcPending
	if Au != 0 {
		goto a
	}
	e = 8
	goto c
jN:
	oc = aW + 1
	*(*int32)(unsafe.Add(a, uint32(eX))) = oc
	aW = oc
	goto jM
jP:
	eZ = 7
	goto jS
jQ:
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(oh)+uint32(_consts[55]))))
	if oi != 0 {
		og = oi
		cc = cc + 1
		ip = tn
		goto jO
	}
	goto jR
jT:
	if eZ != 7 {
		goto aJ
	}
	Gt = *(*int64)(unsafe.Add(a, uint32(l0)+752))
	if Gt != 0 {
		goto j0
	}
	if g == 0 {
		goto D
	}
	switch int32(2) {
	case 0:
		goto j1
	case 1:
		goto j2
	case 2:
		goto j3
	default:
	}
D:
	cd = 0
	Ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if Ao&8 == cd {
		e = cd
		goto c
	}
	oj = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if oj != 0 {
		goto j4
	}
j5:
	Fn21517(m, l0, 8784446, 0)
	a = m.M
	Aq = m.ExcPending
	if Aq != 0 {
		goto a
	}
	e = cd
	goto c
j0:
	Fn21514(m, l0, 8936648, 0)
	a = m.M
	Aj = m.ExcPending
	if Aj != 0 {
		goto a
	}
	e = 63
	goto c
j3:
	Am = Fn21384(m, g)
	a = m.M
	if Am != 0 {
		goto D
	}
	An = *(*int32)(unsafe.Add(a, uint32(g)+440))
	*(*int32)(unsafe.Add(a, uint32(g)+440)) = An | 4
	goto D
j2:
	Al = *(*int32)(unsafe.Add(a, uint32(g)+440))
	*(*int32)(unsafe.Add(a, uint32(g)+440)) = Al | 4
	goto D
j1:
	Ak = *(*int32)(unsafe.Add(a, uint32(g)+440))
	*(*int32)(unsafe.Add(a, uint32(g)+440)) = Ak & -5
	goto D
j4:
	Ap = *(*int32)(unsafe.Add(a, uint32(oj)+4))
	if Ap <= 0 {
		e = cd
		goto c
	}
	goto j5
jV:
	om = e0 + 1
	*(*int32)(unsafe.Add(a, uint32(ok))) = om
	e0 = om
	goto jU
jW:
	*(*int32)(unsafe.Add(a, uint32(on))) = oo + 1
	op = 0
	goto jX
jY:
	*(*int32)(unsafe.Add(a, uint32(oq))) = or + 1
	os = 0
	goto jZ
jB:
	cf = base.B2i32(Av|l1 == 0) & 1
	goto aI
jC:
	e7 = l1
	e8 = e1
	e9 = ot
	goto b6
jE:
	cf = 0
	goto aI
jF:
	cf = 1
	goto aI
j6:
	fc = b + 80
	fd = b - -64
	AF = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int64)(unsafe.Add(a, uint32(fd))) = 0
	aY = 0
j7:
	oG = aY + AF
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(oG))))
	if int32(1)<<(uint(oH)%32)&9217 != 0 {
		goto j8
	}
	oI = 0
j9:
	if oI == 0 {
		goto ka
	}
	if aY == 0 {
		goto b9
	}
	AG = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = AG
	*(*int32)(unsafe.Add(a, uint32(fd)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(fc))) = oG
b9:
	aw = b - -64
	oK = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if oK == 0 {
		goto aK
	}
	AH = *(*int32)(unsafe.Add(a, uint32(aw)))
	cg = oK - 1
	fe = AH
kb:
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(fe))))
	if base.B2i32(oL != 32)&base.B2i32(oL != 9) == 0 {
		goto kc
	}
	AI = *(*int32)(unsafe.Add(a, uint32(aw)))
	ch = cg
kd:
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(ch+AI))))
	if base.B2i32(oP != 32)&base.B2i32(oP != 9) != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = ch
	oQ = ch - 1
	if oQ != -1 {
		ch = oQ
		goto kd
	}
aK:
	AJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	AK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ci = Fn22180(m, AJ, AK)
	a = m.M
	AL = m.ExcPending
	if AL != 0 {
		goto a
	}
	if ci == 0 {
		goto ke
	}
	ff = 0
	oR = *(*int32)(unsafe.Add(a, _consts[58]))
	AM = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if AM == ff {
		goto kf
	}
	AO = *(*int32)(unsafe.Add(a, uint32(l0)+2224))
	m.T0[oR].(func(*base.Module, int32))(m, AO)
	a = m.M
	AP = m.ExcPending
	if AP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2224)) = ci
	e = ff
	goto c
kg:
	if aX == 0 {
		goto kh
	}
	AD = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = AD
	*(*int32)(unsafe.Add(a, uint32(fb)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(fa))) = ox
	oB = 0
	goto jH
b7:
	goto kg
kh:
	oC = 2
	goto jI
jJ:
	oD = b + 80
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	AE = int32(*(*uint8)(unsafe.Add(a, uint32(oE))))
	if AE == 58 {
		goto ki
	}
	oF = 5
kj:
	if oF == 0 {
		goto j6
	}
	goto jK
ki:
	*(*int32)(unsafe.Add(a, uint32(oD))) = oE + 1
	oF = 0
	goto kj
j8:
	oI = base.B2i32(uint32(oH) <= 13)
	goto j9
ka:
	oJ = aY + 1
	if uint32(oJ) <= 307200 {
		aY = oJ
		goto j7
	}
	goto b9
kc:
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = cg
	oM = 1
	oN = fe + oM
	*(*int32)(unsafe.Add(a, uint32(aw))) = oN
	oO = cg - oM
	if oO != -1 {
		cg = oO
		fe = oN
		goto kb
	}
	goto aK
ke:
	e = 27
	goto c
kf:
	m.T0[oR].(func(*base.Module, int32))(m, ci)
	a = m.M
	AN = m.ExcPending
	if AN != 0 {
		goto a
	}
	e = ff
	goto c
B:
	if uint32(l2) < 11 {
		goto E
	}
	Bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+197)))
	if Bb != 10 {
		goto E
	}
	Bc = 9158822
	o3 = 11
	if l1 == 0 {
		goto kk
	}
	fq = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if fq == 0 {
		goto kl
	}
	fr = 9158823
	fs = l1
	ft = o3
	o4 = fq
km:
	Bd = int32(*(*uint8)(unsafe.Add(a, uint32(o4)+uint32(_consts[60]))))
	Be = int32(*(*uint8)(unsafe.Add(a, uint32(fs))))
	Bf = int32(*(*uint8)(unsafe.Add(a, uint32(Be)+uint32(_consts[60]))))
	if Bd != Bf {
		goto kn
	}
	o5 = 1
	fu = fs + o5
	fv = ft - o5
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(fr))))
	if cn == 0 {
		fw = fu
		fx = cn
		fy = fv
		goto ca
	}
	o6 = 1
	if ft != o6 {
		fr = fr + o6
		fs = fu
		ft = fv
		o4 = cn
		goto km
	}
	fw = fu
	fx = cn
	fy = fv
ca:
	if fy == 0 {
		goto ko
	}
	Bg = int32(*(*uint8)(unsafe.Add(a, uint32(fx)+uint32(_consts[60]))))
	Bh = int32(*(*uint8)(unsafe.Add(a, uint32(fw))))
	Bi = int32(*(*uint8)(unsafe.Add(a, uint32(Bh)+uint32(_consts[60]))))
	co = base.B2i32(Bg == Bi)
aL:
	if uint32(l2) < 22 {
		goto E
	}
	if co == 0 {
		goto E
	}
	o7 = 11
	cp = 10
	P = 0
	Bj = m.G0
	p = Bj - 32
	m.G0 = p
	Bk = Fn21954(m, l1, 9158822, o7)
	a = m.M
	if Bk == P {
		Q = P
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = l1 + o7
	Bl = Fn22198(m, p+28, p+20, 9352412)
	a = m.M
	if Bl != 0 {
		Q = P
		goto p
	}
	Fn22199(m, p+20)
	a = m.M
	o8 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if uint32(o8) < uint32(cp) {
		Q = P
		goto p
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = o9
	fz = o9
	cq = o8
kp:
	Bm = Fn21954(m, fz, 8779103, cp)
	a = m.M
	if Bm == 0 {
		goto aM
	}
	Bn = *(*int32)(unsafe.Add(a, uint32(p)+28))
	tr = int64(*(*uint8)(unsafe.Add(a, uint32(Bn+cp))))
	if 44 < uint64(tr) {
		goto aM
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(17596481021441))>>(uint(tr)%64)))&1 == 0 {
		goto aM
	}
	Q = 1
p:
	m.G0 = p + 32
	if Q == 0 {
		goto E
	}
	aZ = 0
	if g == aZ {
		goto F
	}
	switch aZ {
	case 0:
		goto kq
	case 1:
		goto kr
	case 2:
		goto ks
	default:
	}
F:
	Bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if Bv&8 == 0 {
		e = aZ
		goto c
	}
	pe = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if pe != 0 {
		goto kt
	}
ku:
	Fn21517(m, l0, 8779194, 0)
	a = m.M
	Bx = m.ExcPending
	if Bx != 0 {
		goto a
	}
	e = aZ
	goto c
js:
	ck = base.B2i32(AS|l1 == 0) & 1
	goto aG
jt:
	fm = l1
	fn = fg
	fo = oS
	goto b5
jv:
	ck = 0
	goto aG
jw:
	ck = 1
	goto aG
kv:
	O = N
	goto o
aH:
	A4 = Fn22184(m, o+28, o+12, cm, 44)
	a = m.M
	if A4 != 0 {
		O = N
		goto o
	}
	A5 = Fn22188(m, o+28, 44)
	a = m.M
	if A5 != 0 {
		O = N
		goto o
	}
kw:
	oZ = o + 28
	Fn22194(m, oZ)
	a = m.M
	A6 = Fn22188(m, oZ, 44)
	a = m.M
	if A6 == 0 {
		goto kw
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(o)+28))
	o1 = o0 - fp
	if uint32(cm) < uint32(o1) {
		O = N
		goto o
	}
	o2 = cm - o1
	if uint32(cl) <= uint32(o2) {
		fp = o0
		cm = o2
		goto jx
	}
	goto kv
jA:
	A9 = Fn21384(m, g)
	a = m.M
	if A9 != 0 {
		goto C
	}
	Ba = *(*int32)(unsafe.Add(a, uint32(g)+440))
	*(*int32)(unsafe.Add(a, uint32(g)+440)) = Ba | 4
	goto C
jz:
	A8 = *(*int32)(unsafe.Add(a, uint32(g)+440))
	*(*int32)(unsafe.Add(a, uint32(g)+440)) = A8 | 4
	goto C
jy:
	A7 = *(*int32)(unsafe.Add(a, uint32(g)+440))
	*(*int32)(unsafe.Add(a, uint32(g)+440)) = A7 & -5
	goto C
E:
	R = 0
	if uint32(l2) < 14 {
		e = R
		goto c
	}
	By = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	if By&2048 != 0 {
		e = R
		goto c
	}
	Bz = 9159345
	pf = 14
	if l1 == 0 {
		goto kx
	}
	fA = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if fA == 0 {
		goto ky
	}
	fB = 9159346
	fC = l1
	fD = pf
	pg = fA
kz:
	BA = int32(*(*uint8)(unsafe.Add(a, uint32(pg)+uint32(_consts[60]))))
	BB = int32(*(*uint8)(unsafe.Add(a, uint32(fC))))
	BC = int32(*(*uint8)(unsafe.Add(a, uint32(BB)+uint32(_consts[60]))))
	if BA != BC {
		goto kA
	}
	ph = 1
	fE = fC + ph
	fF = fD - ph
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(fB))))
	if cr == 0 {
		fG = fE
		fH = cr
		fI = fF
		goto cb
	}
	pi = 1
	if fD != pi {
		fB = fB + pi
		fC = fE
		fD = fF
		pg = cr
		goto kz
	}
	fG = fE
	fH = cr
	fI = fF
cb:
	if fI == 0 {
		goto kB
	}
	BD = int32(*(*uint8)(unsafe.Add(a, uint32(fH)+uint32(_consts[60]))))
	BE = int32(*(*uint8)(unsafe.Add(a, uint32(fG))))
	BF = int32(*(*uint8)(unsafe.Add(a, uint32(BE)+uint32(_consts[60]))))
	cs = base.B2i32(BD == BF)
aN:
	if cs == 0 {
		e = R
		goto c
	}
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	if pj == 0 {
		goto cc
	}
	fJ = l1 + 14
	fK = pj
kC:
	if uint32((fK-48)&255) < 10 {
		goto kD
	}
	if fK&255 == 42 {
		goto cc
	}
	pk = fJ + 1
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(pk))))
	if pl != 0 {
		fJ = pk
		fK = pl
		goto kC
	}
cc:
	BG = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if 299 < BG {
		e = R
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+1880)) = 0
	e = R
	goto c
kk:
	co = base.B2i32(Bc|l1 == 0) & 1
	goto aL
kl:
	fw = l1
	fx = fq
	fy = o3
	goto ca
kn:
	co = 0
	goto aL
ko:
	co = 1
	goto aL
kE:
	Q = P
	goto p
aM:
	Bo = Fn22184(m, p+28, p+12, cq, 44)
	a = m.M
	if Bo != 0 {
		Q = P
		goto p
	}
	Bp = Fn22188(m, p+28, 44)
	a = m.M
	if Bp != 0 {
		Q = P
		goto p
	}
kF:
	pa = p + 28
	Fn22194(m, pa)
	a = m.M
	Bq = Fn22188(m, pa, 44)
	a = m.M
	if Bq == 0 {
		goto kF
	}
	pb = *(*int32)(unsafe.Add(a, uint32(p)+28))
	pc = pb - fz
	if uint32(cq) < uint32(pc) {
		Q = P
		goto p
	}
	pd = cq - pc
	if uint32(cp) <= uint32(pd) {
		fz = pb
		cq = pd
		goto kp
	}
	goto kE
ks:
	Bt = Fn21384(m, g)
	a = m.M
	if Bt != 0 {
		goto F
	}
	Bu = *(*int32)(unsafe.Add(a, uint32(g)+440))
	*(*int32)(unsafe.Add(a, uint32(g)+440)) = Bu | 4
	goto F
kr:
	Bs = *(*int32)(unsafe.Add(a, uint32(g)+440))
	*(*int32)(unsafe.Add(a, uint32(g)+440)) = Bs | 4
	goto F
kq:
	Br = *(*int32)(unsafe.Add(a, uint32(g)+440))
	*(*int32)(unsafe.Add(a, uint32(g)+440)) = Br & -5
	goto F
kt:
	Bw = *(*int32)(unsafe.Add(a, uint32(pe)+4))
	if Bw <= 0 {
		e = aZ
		goto c
	}
	goto ku
kx:
	cs = base.B2i32(Bz|l1 == 0) & 1
	goto aN
ky:
	fG = l1
	fH = fA
	fI = pf
	goto cb
kA:
	cs = 0
	goto aN
kB:
	cs = 1
	goto aN
kD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fJ
	pm = b - -64
	pn = l0 + 152
	ts = 0
	*(*int64)(unsafe.Add(a, uint32(pn))) = ts
	po = 8
	pp = *(*int32)(unsafe.Add(a, uint32(pm)))
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(pp))))
	if uint32((pq-58)&255) < 246 {
		fL = po
		goto cd
	}
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(pq)+uint32(_consts[55]))))
	if pr == 0 {
		fL = po
		goto cd
	}
	ps = pr
	ct = pp + 1
	iq = ts
kG:
	tt = base.I64_extend_i32_u(ps) & 15
	Gv = base.I64_div_s(9223372036854775807-tt, int64(10))
	if Gv < iq {
		goto kH
	}
	tu = iq*10 + tt
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	if uint32((pt-58)&255) < 246 {
		goto kI
	}
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(pt)+uint32(_consts[55]))))
	if pu != 0 {
		ps = pu
		ct = ct + 1
		iq = tu
		goto kG
	}
kI:
	*(*int32)(unsafe.Add(a, uint32(pm))) = ct
	*(*int64)(unsafe.Add(a, uint32(pn))) = tu
	fL = 0
cd:
	pv = fL
kJ:
	if pv != 0 {
		e = R
		goto c
	}
	Gw = *(*int64)(unsafe.Add(a, uint32(l0)+1880))
	Gx = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	if Gw != Gx {
		e = R
		goto c
	}
	BH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	BI = BH | 4
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(BI)
	e = R
	goto c
kH:
	pv = 7
	goto kJ
gK:
	if uint32(l2) < 14 {
		goto P
	}
	BM = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	if BM&256 != 0 {
		goto gL
	}
	goto P
gM:
	cv = base.B2i32(BN|l1 == 0) & 1
	goto aw
gN:
	fS = l1
	fT = fM
	fU = pw
	goto bD
gP:
	cv = 0
	goto aw
gQ:
	cv = 1
	goto aw
gR:
	*(*int64)(unsafe.Add(a, uint32(pA))) = 0
	goto gS
gu:
	cx = base.B2i32(BX|l1 == 0) & 1
	goto au
gv:
	f1 = l1
	f2 = fV
	f3 = pB
	goto bA
gx:
	cx = 0
	goto au
gy:
	cx = 1
	goto au
gz:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+197)))
	if pF == 10 {
		goto kK
	}
	pT = pF
kL:
	if pT&255 != 11 {
		goto b
	}
	Cs = *(*int32)(unsafe.Add(a, uint32(l)+180))
	if Cs == 0 {
		goto b
	}
	Ct = 9158816
	pU = 17
	if l1 == 0 {
		goto kM
	}
	ge = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if ge == 0 {
		goto kN
	}
	gf = 9158817
	gg = l1
	gh = pU
	pV = ge
kO:
	Cu = int32(*(*uint8)(unsafe.Add(a, uint32(pV)+uint32(_consts[60]))))
	Cv = int32(*(*uint8)(unsafe.Add(a, uint32(gg))))
	Cw = int32(*(*uint8)(unsafe.Add(a, uint32(Cv)+uint32(_consts[60]))))
	if Cu != Cw {
		goto kP
	}
	pW = 1
	gi = gg + pW
	gj = gh - pW
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(gf))))
	if cC == 0 {
		gk = gi
		gl = cC
		gm = gj
		goto ce
	}
	pX = 1
	if gh != pX {
		gf = gf + pX
		gg = gi
		gh = gj
		pV = cC
		goto kO
	}
	gk = gi
	gl = cC
	gm = gj
ce:
	if gm == 0 {
		goto kQ
	}
	Cx = int32(*(*uint8)(unsafe.Add(a, uint32(gl)+uint32(_consts[60]))))
	Cy = int32(*(*uint8)(unsafe.Add(a, uint32(gk))))
	Cz = int32(*(*uint8)(unsafe.Add(a, uint32(Cy)+uint32(_consts[60]))))
	cD = base.B2i32(Cx == Cz)
aO:
	if uint32(l2) < 23 {
		goto b
	}
	if cD == 0 {
		goto b
	}
	pY = 17
	cE = 5
	U = 0
	CA = m.G0
	r = CA - 32
	m.G0 = r
	CB = Fn21954(m, l1, 9158816, pY)
	a = m.M
	if CB == U {
		V = U
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = l1 + pY
	CC = Fn22198(m, r+28, r+20, 9352412)
	a = m.M
	if CC != 0 {
		V = U
		goto q
	}
	Fn22199(m, r+20)
	a = m.M
	pZ = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if uint32(pZ) < uint32(cE) {
		V = U
		goto q
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = p0
	gn = p0
	cF = pZ
kR:
	CD = Fn21954(m, gn, 8799028, cE)
	a = m.M
	if CD == 0 {
		goto aP
	}
	CE = *(*int32)(unsafe.Add(a, uint32(r)+28))
	tw = int64(*(*uint8)(unsafe.Add(a, uint32(CE+cE))))
	if 44 < uint64(tw) {
		goto aP
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(17596481021441))>>(uint(tw)%64)))&1 == 0 {
		goto aP
	}
	V = 1
q:
	m.G0 = r + 32
	if V == 0 {
		goto b
	}
	if l == 0 {
		goto G
	}
	switch int32(1) {
	case 0:
		goto kS
	case 1:
		goto kT
	case 2:
		goto kU
	default:
	}
G:
	CM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if CM&8 == 0 {
		goto b
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if p5 != 0 {
		goto kV
	}
kW:
	Fn21517(m, l0, 8798906, 0)
	a = m.M
	CO = m.ExcPending
	if CO != 0 {
		goto a
	}
	goto b
kK:
	B4 = *(*int32)(unsafe.Add(a, uint32(l)+180))
	if B4 == 0 {
		goto U
	}
	B5 = 9158816
	pG = 17
	if l1 == 0 {
		goto kX
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if f4 == 0 {
		goto kY
	}
	f5 = 9158817
	f6 = l1
	f7 = pG
	pH = f4
kZ:
	B6 = int32(*(*uint8)(unsafe.Add(a, uint32(pH)+uint32(_consts[60]))))
	B7 = int32(*(*uint8)(unsafe.Add(a, uint32(f6))))
	B8 = int32(*(*uint8)(unsafe.Add(a, uint32(B7)+uint32(_consts[60]))))
	if B6 != B8 {
		goto k0
	}
	pI = 1
	f8 = f6 + pI
	f9 = f7 - pI
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(f5))))
	if cy == 0 {
		ga = f8
		gb = cy
		gc = f9
		goto cf
	}
	pJ = 1
	if f7 != pJ {
		f5 = f5 + pJ
		f6 = f8
		f7 = f9
		pH = cy
		goto kZ
	}
	ga = f8
	gb = cy
	gc = f9
cf:
	if gc == 0 {
		goto k1
	}
	B9 = int32(*(*uint8)(unsafe.Add(a, uint32(gb)+uint32(_consts[60]))))
	Ca = int32(*(*uint8)(unsafe.Add(a, uint32(ga))))
	Cb = int32(*(*uint8)(unsafe.Add(a, uint32(Ca)+uint32(_consts[60]))))
	cz = base.B2i32(B9 == Cb)
aQ:
	if uint32(l2) < 28 {
		goto U
	}
	if cz == 0 {
		goto U
	}
	pK = 17
	cA = 10
	S = 0
	Cc = m.G0
	q = Cc - 32
	m.G0 = q
	Cd = Fn21954(m, l1, 9158816, pK)
	a = m.M
	if Cd == S {
		T = S
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = l1 + pK
	Ce = Fn22198(m, q+28, q+20, 9352412)
	a = m.M
	if Ce != 0 {
		T = S
		goto r
	}
	Fn22199(m, q+20)
	a = m.M
	pL = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if uint32(pL) < uint32(cA) {
		T = S
		goto r
	}
	pM = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = pM
	gd = pM
	cB = pL
k2:
	Cf = Fn21954(m, gd, 8779103, cA)
	a = m.M
	if Cf == 0 {
		goto aR
	}
	Cg = *(*int32)(unsafe.Add(a, uint32(q)+28))
	tv = int64(*(*uint8)(unsafe.Add(a, uint32(Cg+cA))))
	if 44 < uint64(tv) {
		goto aR
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(17596481021441))>>(uint(tv)%64)))&1 == 0 {
		goto aR
	}
	T = 1
r:
	m.G0 = q + 32
	if T == 0 {
		goto U
	}
	pR = 0
	if l == pR {
		goto H
	}
	switch pR {
	case 0:
		goto k3
	case 1:
		goto k4
	case 2:
		goto k5
	default:
	}
H:
	Co = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if Co&8 == 0 {
		goto b
	}
	pS = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if pS != 0 {
		goto k6
	}
k7:
	Fn21517(m, l0, 8779150, 0)
	a = m.M
	Cq = m.ExcPending
	if Cq != 0 {
		goto a
	}
	goto b
U:
	Cr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+197)))
	pT = Cr
	goto kL
kX:
	cz = base.B2i32(B5|l1 == 0) & 1
	goto aQ
kY:
	ga = l1
	gb = f4
	gc = pG
	goto cf
k0:
	cz = 0
	goto aQ
k1:
	cz = 1
	goto aQ
k8:
	T = S
	goto r
aR:
	Ch = Fn22184(m, q+28, q+12, cB, 44)
	a = m.M
	if Ch != 0 {
		T = S
		goto r
	}
	Ci = Fn22188(m, q+28, 44)
	a = m.M
	if Ci != 0 {
		T = S
		goto r
	}
k9:
	pN = q + 28
	Fn22194(m, pN)
	a = m.M
	Cj = Fn22188(m, pN, 44)
	a = m.M
	if Cj == 0 {
		goto k9
	}
	pO = *(*int32)(unsafe.Add(a, uint32(q)+28))
	pP = pO - gd
	if uint32(cB) < uint32(pP) {
		T = S
		goto r
	}
	pQ = cB - pP
	if uint32(cA) <= uint32(pQ) {
		gd = pO
		cB = pQ
		goto k2
	}
	goto k8
k5:
	Cm = Fn21384(m, l)
	a = m.M
	if Cm != 0 {
		goto H
	}
	Cn = *(*int32)(unsafe.Add(a, uint32(l)+440))
	*(*int32)(unsafe.Add(a, uint32(l)+440)) = Cn | 4
	goto H
k4:
	Cl = *(*int32)(unsafe.Add(a, uint32(l)+440))
	*(*int32)(unsafe.Add(a, uint32(l)+440)) = Cl | 4
	goto H
k3:
	Ck = *(*int32)(unsafe.Add(a, uint32(l)+440))
	*(*int32)(unsafe.Add(a, uint32(l)+440)) = Ck & -5
	goto H
k6:
	Cp = *(*int32)(unsafe.Add(a, uint32(pS)+4))
	if Cp <= 0 {
		goto b
	}
	goto k7
kM:
	cD = base.B2i32(Ct|l1 == 0) & 1
	goto aO
kN:
	gk = l1
	gl = ge
	gm = pU
	goto ce
kP:
	cD = 0
	goto aO
kQ:
	cD = 1
	goto aO
la:
	V = U
	goto q
aP:
	CF = Fn22184(m, r+28, r+12, cF, 44)
	a = m.M
	if CF != 0 {
		V = U
		goto q
	}
	CG = Fn22188(m, r+28, 44)
	a = m.M
	if CG != 0 {
		V = U
		goto q
	}
lb:
	p1 = r + 28
	Fn22194(m, p1)
	a = m.M
	CH = Fn22188(m, p1, 44)
	a = m.M
	if CH == 0 {
		goto lb
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(r)+28))
	p3 = p2 - gn
	if uint32(cF) < uint32(p3) {
		V = U
		goto q
	}
	p4 = cF - p3
	if uint32(cE) <= uint32(p4) {
		gn = p2
		cF = p4
		goto kR
	}
	goto la
kU:
	CK = Fn21384(m, l)
	a = m.M
	if CK != 0 {
		goto G
	}
	CL = *(*int32)(unsafe.Add(a, uint32(l)+440))
	*(*int32)(unsafe.Add(a, uint32(l)+440)) = CL | 4
	goto G
kT:
	CJ = *(*int32)(unsafe.Add(a, uint32(l)+440))
	*(*int32)(unsafe.Add(a, uint32(l)+440)) = CJ | 4
	goto G
kS:
	CI = *(*int32)(unsafe.Add(a, uint32(l)+440))
	*(*int32)(unsafe.Add(a, uint32(l)+440)) = CI & -5
	goto G
kV:
	CN = *(*int32)(unsafe.Add(a, uint32(p5)+4))
	if CN <= 0 {
		goto b
	}
	goto kW
gA:
	cH = base.B2i32(CQ|l1 == 0) & 1
	goto av
gB:
	gv = l1
	gw = gp
	gx = p6
	goto bB
gD:
	cH = 0
	goto av
gE:
	cH = 1
	goto av
lc:
	gA = b + 80
	gB = b - -64
	C0 = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int64)(unsafe.Add(a, uint32(gB))) = 0
	a1 = 0
ld:
	qj = a1 + C0
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(qj))))
	if int32(1)<<(uint(qk)%32)&9217 != 0 {
		goto le
	}
	ql = 0
lf:
	if ql == 0 {
		goto lg
	}
	if a1 == 0 {
		goto cg
	}
	C1 = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = C1
	*(*int32)(unsafe.Add(a, uint32(gB)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(gA))) = qj
cg:
	ax = b - -64
	qn = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if qn == 0 {
		goto aS
	}
	C2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	cI = qn - 1
	gC = C2
lh:
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(gC))))
	if base.B2i32(qo != 32)&base.B2i32(qo != 9) == 0 {
		goto li
	}
	C3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	cJ = cI
lj:
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+C3))))
	if base.B2i32(qs != 32)&base.B2i32(qs != 9) != 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = cJ
	qt = cJ - 1
	if qt != -1 {
		cJ = qt
		goto lj
	}
aS:
	C4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	C5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	gD = Fn22180(m, C4, C5)
	a = m.M
	C6 = m.ExcPending
	if C6 != 0 {
		goto a
	}
	if gD == 0 {
		goto lk
	}
	C7 = Fn21591(m, l0, 1, gD)
	a = m.M
	C8 = m.ExcPending
	if C8 != 0 {
		goto a
	}
	C9 = *(*int32)(unsafe.Add(a, _consts[58]))
	m.T0[C9].(func(*base.Module, int32))(m, gD)
	a = m.M
	Da = m.ExcPending
	if Da != 0 {
		goto a
	}
	e = C7
	goto c
ll:
	if a0 == 0 {
		goto lm
	}
	CY = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = CY
	*(*int32)(unsafe.Add(a, uint32(gz)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(gy))) = qa
	qe = 0
	goto gG
bC:
	goto ll
lm:
	qf = 2
	goto gH
gI:
	qg = b + 80
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	CZ = int32(*(*uint8)(unsafe.Add(a, uint32(qh))))
	if CZ == 58 {
		goto ln
	}
	qi = 5
lo:
	if qi == 0 {
		goto lc
	}
	goto gJ
ln:
	*(*int32)(unsafe.Add(a, uint32(qg))) = qh + 1
	qi = 0
	goto lo
le:
	ql = base.B2i32(uint32(qk) <= 13)
	goto lf
lg:
	qm = a1 + 1
	if uint32(qm) <= 307200 {
		a1 = qm
		goto ld
	}
	goto cg
li:
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = cI
	qp = 1
	qq = gC + qp
	*(*int32)(unsafe.Add(a, uint32(ax))) = qq
	qr = cI - qp
	if qr != -1 {
		cI = qr
		gC = qq
		goto lh
	}
	goto aS
lk:
	h = 27
	goto d
gf:
	cL = base.B2i32(Db|l1 == 0) & 1
	goto as
gg:
	gK = l1
	gL = gE
	gM = qu
	goto bz
gi:
	cL = 0
	goto as
gj:
	cL = 1
	goto as
gl:
	qA = gN + 1
	*(*int32)(unsafe.Add(a, uint32(qy))) = qA
	gN = qA
	goto gk
gm:
	Dm = m.G0
	a2 = Dm - 16
	m.G0 = a2
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = 0
	tx = 1000000000
	Dn = Fn27780(m, 0, tx, a2+8)
	a = m.M
	Gz = *(*int64)(unsafe.Add(a, uint32(a2)+8))
	ty = base.I64_div_u_s(Gz, tx)
	m.G0 = a2 + 16
	tz = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if tz < ty {
		tE = ir
		goto gt
	}
	it = tz - ty
	goto gq
gr:
	tD = 21600
	goto gs
S:
	DQ = *(*int32)(unsafe.Add(a, uint32(l0)+1044))
	if DQ == 0 {
		goto b
	}
	qX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if qX != 0 {
		goto lp
	}
lq:
	DS = *(*int32)(unsafe.Add(a, uint32(l0)+1540))
	DT = *(*int32)(unsafe.Add(a, uint32(DS)))
	DU = *(*int32)(unsafe.Add(a, uint32(DT)+24))
	qY = DU
lr:
	if uint32(l2) < 26 {
		goto b
	}
	if qY&1 == 0 {
		goto b
	}
	DV = 9158228
	qZ = 26
	if l1 == 0 {
		goto ls
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if g1 == 0 {
		goto lt
	}
	g2 = 9158229
	g3 = l1
	g4 = qZ
	q0 = g1
lu:
	DW = int32(*(*uint8)(unsafe.Add(a, uint32(q0)+uint32(_consts[60]))))
	DX = int32(*(*uint8)(unsafe.Add(a, uint32(g3))))
	DY = int32(*(*uint8)(unsafe.Add(a, uint32(DX)+uint32(_consts[60]))))
	if DW != DY {
		goto lv
	}
	q1 = 1
	g5 = g3 + q1
	g6 = g4 - q1
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(g2))))
	if cQ == 0 {
		g7 = g5
		g8 = cQ
		g9 = g6
		goto ch
	}
	q2 = 1
	if g4 != q2 {
		g2 = g2 + q2
		g3 = g5
		g4 = g6
		q0 = cQ
		goto lu
	}
	g7 = g5
	g8 = cQ
	g9 = g6
ch:
	if g9 == 0 {
		goto lw
	}
	DZ = int32(*(*uint8)(unsafe.Add(a, uint32(g8)+uint32(_consts[60]))))
	D0 = int32(*(*uint8)(unsafe.Add(a, uint32(g7))))
	D1 = int32(*(*uint8)(unsafe.Add(a, uint32(D0)+uint32(_consts[60]))))
	cR = base.B2i32(DZ == D1)
aT:
	if cR == 0 {
		goto b
	}
	ha = *(*int32)(unsafe.Add(a, uint32(l0)+1044))
	D2 = *(*int32)(unsafe.Add(a, uint32(l0)+1540))
	a3 = *(*int32)(unsafe.Add(a, uint32(D2)+4))
	cS = 0
	D3 = m.G0
	d = D3 - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = l1 + 26
	tF = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = tF
	D4 = m.G0
	a4 = D4 - 16
	m.G0 = a4
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = tF
	tG = 1000000000
	D5 = Fn27780(m, cS, tG, a4+8)
	a = m.M
	GC = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	tH = base.I64_div_u_s(GC, tG)
	m.G0 = a4 + 16
	hb = Fn28022(m, a3)
	a = m.M
	D6 = m.G0
	q3 = 16
	hc = D6 - q3
	m.G0 = hc
	D7 = Fn22176(m, 1, a3, hc+12)
	a = m.M
	m.G0 = hc + q3
	if 0 < D7 {
		H = cS
		goto t
	}
	cT = cS
	cU = cS
	hd = t
ci:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	q4 = d + 44
	D8 = *(*int32)(unsafe.Add(a, uint32(q4)))
	he = D8
lx:
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(he))))
	if base.B2i32(q5 != 32)&base.B2i32(q5 != 9) == 0 {
		goto ly
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	D9 = int32(*(*uint8)(unsafe.Add(a, uint32(q7))))
	if D9 == 59 {
		goto lz
	}
lA:
	rd = d + 44
	cV = d + 24
	hg = *(*int32)(unsafe.Add(a, uint32(rd)))
	cW = Fn28017(m, hg, 9357253)
	a = m.M
	if cW != 0 {
		goto lB
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = cW
	re = 2
lC:
	if re != 0 {
		goto aU
	}
	rf = d + 44
	Ec = *(*int32)(unsafe.Add(a, uint32(rf)))
	hh = Ec
lD:
	rg = int32(*(*uint8)(unsafe.Add(a, uint32(hh))))
	if base.B2i32(rg != 32)&base.B2i32(rg != 9) == 0 {
		goto lE
	}
	ri = d + 44
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	Ed = int32(*(*uint8)(unsafe.Add(a, uint32(rj))))
	if Ed == 61 {
		goto lF
	}
	rk = 5
lG:
	if rk != 0 {
		goto cj
	}
	rl = d + 44
	Ee = *(*int32)(unsafe.Add(a, uint32(rl)))
	hi = Ee
lH:
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(hi))))
	if base.B2i32(rm != 32)&base.B2i32(rm != 9) == 0 {
		goto lI
	}
	Ef = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Eg = int32(*(*uint8)(unsafe.Add(a, uint32(Ef))))
	if Eg == 34 {
		goto lJ
	}
	rv = d + 44
	cX = d + 16
	hq = *(*int32)(unsafe.Add(a, uint32(rv)))
	cY = Fn28017(m, hq, 9352193)
	a = m.M
	if cY != 0 {
		goto lK
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = 0
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = cY
	rw = 2
lL:
	if rw != 0 {
		goto aU
	}
lM:
	rx = d + 24
	ry = 8850815
	rz = Fn28022(m, ry)
	a = m.M
	Ek = *(*int32)(unsafe.Add(a, uint32(rx)+4))
	if rz == Ek {
		goto lN
	}
	rA = 0
lO:
	if rA == 0 {
		goto cj
	}
	En = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = En
	if cT&1 != 0 {
		goto aV
	}
	rB = d + 12
	rC = d + 32
	tI = 0
	*(*int64)(unsafe.Add(a, uint32(rC))) = tI
	rD = 8
	rE = *(*int32)(unsafe.Add(a, uint32(rB)))
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(rE))))
	if uint32((rF-58)&255) < 246 {
		hr = rD
		goto ck
	}
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(rF)+uint32(_consts[55]))))
	if rG == 0 {
		hr = rD
		goto ck
	}
	rH = rG
	cZ = rE + 1
	iu = tI
lP:
	tJ = base.I64_extend_i32_u(rH) & 15
	GD = base.I64_div_s(9223372036854775807-tJ, int64(10))
	if GD < iu {
		goto lQ
	}
	tK = iu*10 + tJ
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	if uint32((rI-58)&255) < 246 {
		goto lR
	}
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(rI)+uint32(_consts[55]))))
	if rJ != 0 {
		rH = rJ
		cZ = cZ + 1
		iu = tK
		goto lP
	}
lR:
	*(*int32)(unsafe.Add(a, uint32(rB))) = cZ
	*(*int64)(unsafe.Add(a, uint32(rC))) = tK
	hr = 0
ck:
	rK = hr
lS:
	switch rK {
	case 0:
		goto cl
	default:
	case 7:
		goto lT
	}
aV:
	H = 43
t:
	m.G0 = d + 48
	if H == 0 {
		goto b
	}
	if H == 27 {
		h = H
		goto d
	}
	EE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if EE&8 == 0 {
		goto b
	}
	rR = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if rR != 0 {
		goto lU
	}
lV:
	Fn21517(m, l0, 8920442, 0)
	a = m.M
	EG = m.ExcPending
	if EG != 0 {
		goto a
	}
	goto b
f0:
	cO = base.B2i32(Dq|l1 == 0) & 1
	goto aq
f1:
	gU = l1
	gV = gO
	gW = qJ
	goto bx
f3:
	cO = 0
	goto aq
f4:
	cO = 1
	goto aq
f5:
	Dx = *(*int32)(unsafe.Add(a, uint32(l0)+1540))
	Dy = *(*int32)(unsafe.Add(a, uint32(Dx)+4))
	W = Dy
	goto f6
f7:
	Dz = int32(*(*uint8)(unsafe.Add(a, uint32(qO)+440)))
	if Dz&2 != 0 {
		qP = 0
		goto f9
	}
	goto f8
ga:
	g0 = base.B2i32(DD|W == 0)
	goto by
gb:
	gY = 8438769
	gZ = W
	qR = qQ
lW:
	DE = int32(*(*uint8)(unsafe.Add(a, uint32(qR)+uint32(_consts[60]))))
	DF = int32(*(*uint8)(unsafe.Add(a, uint32(gZ))))
	DG = int32(*(*uint8)(unsafe.Add(a, uint32(DF)+uint32(_consts[60]))))
	if DE != DG {
		goto lX
	}
	qS = 1
	qT = gZ + qS
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(gY))))
	if qU != 0 {
		gY = gY + qS
		gZ = qT
		qR = qU
		goto lW
	}
	qV = qT
	goto gc
lX:
	g0 = 0
	goto by
gd:
	qW = 5
	goto ge
lp:
	DR = int32(*(*uint8)(unsafe.Add(a, uint32(qX)+440)))
	if DR&2 != 0 {
		qY = 0
		goto lr
	}
	goto lq
ls:
	cR = base.B2i32(DV|l1 == 0) & 1
	goto aT
lt:
	g7 = l1
	g8 = g1
	g9 = qZ
	goto ch
lv:
	cR = 0
	goto aT
lw:
	cR = 1
	goto aT
aW:
	iv = *(*int64)(unsafe.Add(a, uint32(d)+32))
	if iv == 0 {
		goto lY
	}
	iw = tH + iv
	if base.B2i32(iv < 0)^base.B2i32(iw < tH) != 0 {
		goto lZ
	}
	tL = iw
l0:
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = tL
	rQ = 0
	c1 = Fn21561(m, ha, a3, hb, rQ)
	a = m.M
	Ez = m.ExcPending
	if Ez != 0 {
		goto a
	}
	tM = *(*int64)(unsafe.Add(a, uint32(d)+32))
	if c1 != 0 {
		goto l1
	}
	EC = Fn21560(m, ha, a3, hb, c0&1, tM)
	a = m.M
	ED = m.ExcPending
	if ED != 0 {
		goto a
	}
	H = EC
	goto t
l2:
	if cT&1 != 0 {
		c0 = cU
		goto aW
	}
	goto aV
ly:
	q6 = he + 1
	*(*int32)(unsafe.Add(a, uint32(q4))) = q6
	he = q6
	goto lx
lz:
	q8 = q7
l3:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = q8 + 1
	q9 = d + 44
	Ea = *(*int32)(unsafe.Add(a, uint32(q9)))
	hf = Ea
l4:
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(hf))))
	if base.B2i32(ra != 32)&base.B2i32(ra != 9) == 0 {
		goto l5
	}
	rc = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Eb = int32(*(*uint8)(unsafe.Add(a, uint32(rc))))
	if Eb == 59 {
		q8 = rc
		goto l3
	}
	goto lA
l5:
	rb = hf + 1
	*(*int32)(unsafe.Add(a, uint32(q9))) = rb
	hf = rb
	goto l4
aU:
	goto l2
lB:
	*(*int32)(unsafe.Add(a, uint32(cV))) = hg
	*(*int32)(unsafe.Add(a, uint32(rd))) = cW + hg
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = cW
	re = 0
	goto lC
lE:
	rh = hh + 1
	*(*int32)(unsafe.Add(a, uint32(rf))) = rh
	hh = rh
	goto lD
cl:
	Et = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Eu = int32(*(*uint8)(unsafe.Add(a, uint32(Et))))
	if Eu != 0 {
		cT = 1
		goto ci
	}
	c0 = cU
	goto aW
lT:
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 9223372036854775807
	goto cl
cj:
	rL = d + 24
	rM = 8527708
	rN = Fn28022(m, rM)
	a = m.M
	Eo = *(*int32)(unsafe.Add(a, uint32(rL)+4))
	if rN == Eo {
		goto l6
	}
	rO = 0
l7:
	hs = base.B2i32(rO != 0)
	if hs&hd != 0 {
		goto aV
	}
	rP = hs | cU
	Er = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Es = int32(*(*uint8)(unsafe.Add(a, uint32(Er))))
	if Es != 0 {
		cU = rP
		hd = hs | hd
		goto ci
	}
	if cT&1 != 0 {
		c0 = rP
		goto aW
	}
	H = 43
	goto t
lF:
	*(*int32)(unsafe.Add(a, uint32(ri))) = rj + 1
	rk = 0
	goto lG
lI:
	rn = hi + 1
	*(*int32)(unsafe.Add(a, uint32(rl))) = rn
	hi = rn
	goto lH
lJ:
	hj = d + 44
	hk = d + 16
	ro = 4095
	rp = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int64)(unsafe.Add(a, uint32(hk))) = 0
	Eh = int32(*(*uint8)(unsafe.Add(a, uint32(rp))))
	if Eh != 34 {
		goto l8
	}
	ay = rp
	a5 = 0
l9:
	rq = ay + 1
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+1)))
	if hl != 92 {
		goto ma
	}
	Ei = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+2)))
	if Ei == 0 {
		hm = a5
		hn = rq
		goto cm
	}
	rr = 1
	rs = a5 + rr
	if uint32(ro) < uint32(rs) {
		ho = rr
		goto cn
	}
	hm = rs
	hn = ay + 2
cm:
	rt = 1
	ru = hm + rt
	if uint32(ru) <= uint32(ro) {
		ay = hn
		a5 = ru
		goto l9
	}
	ho = rt
cn:
	hp = ho
co:
	if hp == 0 {
		goto lM
	}
	goto aU
l8:
	hp = 3
	goto co
mb:
	Ej = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = Ej + 1
	*(*int32)(unsafe.Add(a, uint32(hk)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(hj))) = ay + 2
	ho = 0
	goto cn
ma:
	if hl == 0 {
		goto mc
	}
	if hl == 34 {
		goto mb
	}
	hm = a5
	hn = rq
	goto cm
mc:
	hp = 4
	goto co
lK:
	*(*int32)(unsafe.Add(a, uint32(cX))) = hq
	*(*int32)(unsafe.Add(a, uint32(rv))) = cY + hq
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = cY
	rw = 0
	goto lL
lN:
	El = *(*int32)(unsafe.Add(a, uint32(rx)))
	Em = Fn21954(m, El, ry, rz)
	a = m.M
	rA = base.B2i32(Em != 0)
	goto lO
lQ:
	rK = 7
	goto lS
l6:
	Ep = *(*int32)(unsafe.Add(a, uint32(rL)))
	Eq = Fn21954(m, Ep, rM, rN)
	a = m.M
	rO = base.B2i32(Eq != 0)
	goto l7
lY:
	ht = 0
	hu = Fn21561(m, ha, a3, hb, ht)
	a = m.M
	Ev = m.ExcPending
	if Ev != 0 {
		goto a
	}
	if hu == 0 {
		H = ht
		goto t
	}
	Fn21636(m, hu)
	a = m.M
	Ew = m.ExcPending
	if Ew != 0 {
		goto a
	}
	Ex = *(*int32)(unsafe.Add(a, _consts[58]))
	m.T0[Ex].(func(*base.Module, int32))(m, hu)
	a = m.M
	Ey = m.ExcPending
	if Ey != 0 {
		goto a
	}
	H = ht
	goto t
lZ:
	tL = iw>>63 ^ int64(-9223372036854775807-1)
	goto l0
l1:
	*(*int64)(unsafe.Add(a, uint32(c1)+16)) = tM
	EA = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+24)))
	EB = EA&254 | c0&1
	*(*uint8)(unsafe.Add(a, uint32(c1)+24)) = uint8(EB)
	H = rQ
	goto t
lU:
	EF = *(*int32)(unsafe.Add(a, uint32(rR)+4))
	if EF <= 0 {
		goto b
	}
	goto lV
bw:
	E1 = 9158650
	rZ = 8
	if l1 == 0 {
		goto md
	}
	hE = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if hE == 0 {
		goto me
	}
	hF = 9158651
	hG = l1
	hH = rZ
	r0 = hE
mf:
	E2 = int32(*(*uint8)(unsafe.Add(a, uint32(r0)+uint32(_consts[60]))))
	E3 = int32(*(*uint8)(unsafe.Add(a, uint32(hG))))
	E4 = int32(*(*uint8)(unsafe.Add(a, uint32(E3)+uint32(_consts[60]))))
	if E2 != E4 {
		goto mg
	}
	r1 = 1
	hI = hG + r1
	hJ = hH - r1
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(hF))))
	if c4 == 0 {
		hK = hI
		hL = c4
		hM = hJ
		goto cp
	}
	r2 = 1
	if hH != r2 {
		hF = hF + r2
		hG = hI
		hH = hJ
		r0 = c4
		goto mf
	}
	hK = hI
	hL = c4
	hM = hJ
cp:
	if hM == 0 {
		goto mh
	}
	E5 = int32(*(*uint8)(unsafe.Add(a, uint32(hL)+uint32(_consts[60]))))
	E6 = int32(*(*uint8)(unsafe.Add(a, uint32(hK))))
	E7 = int32(*(*uint8)(unsafe.Add(a, uint32(E6)+uint32(_consts[60]))))
	c5 = base.B2i32(E5 == E7)
aX:
	if c5 == 0 {
		goto b
	}
	r3 = 8192
	goto fZ
Q:
	if uint32(l2) < 8 {
		goto b
	}
	goto bw
fP:
	c3 = base.B2i32(EK|l1 == 0) & 1
	goto ap
fQ:
	hB = l1
	hC = hv
	hD = rS
	goto bv
fS:
	c3 = 0
	goto ap
fT:
	c3 = 1
	goto ap
fU:
	ET = *(*int32)(unsafe.Add(a, uint32(rY)+4))
	if ET <= 0 {
		goto R
	}
	EU = *(*int32)(unsafe.Add(a, _consts[65]))
	if 0 < EU {
		goto fV
	}
	goto R
fY:
	EZ = Fn21384(m, X)
	a = m.M
	if EZ != 0 {
		goto y
	}
	E0 = *(*int32)(unsafe.Add(a, uint32(X)+440))
	*(*int32)(unsafe.Add(a, uint32(X)+440)) = E0 | 4
	goto y
fX:
	EY = *(*int32)(unsafe.Add(a, uint32(X)+440))
	*(*int32)(unsafe.Add(a, uint32(X)+440)) = EY | 4
	goto y
fW:
	EX = *(*int32)(unsafe.Add(a, uint32(X)+440))
	*(*int32)(unsafe.Add(a, uint32(X)+440)) = EX & -5
	goto y
md:
	c5 = base.B2i32(E1|l1 == 0) & 1
	goto aX
me:
	hK = l1
	hL = hE
	hM = rZ
	goto cp
mg:
	c5 = 0
	goto aX
mh:
	c5 = 1
	goto aX
fF:
	c7 = base.B2i32(Fb|l1 == 0) & 1
	goto ao
fG:
	hT = l1
	hU = hN
	hV = r4
	goto bt
fI:
	c7 = 0
	goto ao
fJ:
	c7 = 1
	goto ao
mi:
	hY = b + 80
	hZ = b - -64
	Fl = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int64)(unsafe.Add(a, uint32(hZ))) = 0
	a7 = 0
mj:
	sh = a7 + Fl
	si = int32(*(*uint8)(unsafe.Add(a, uint32(sh))))
	if int32(1)<<(uint(si)%32)&9217 != 0 {
		goto mk
	}
	sj = 0
ml:
	if sj == 0 {
		goto mm
	}
	if a7 == 0 {
		goto cq
	}
	Fm = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = Fm
	*(*int32)(unsafe.Add(a, uint32(hZ)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(hY))) = sh
cq:
	az = b - -64
	sl = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if sl == 0 {
		goto aY
	}
	Fn = *(*int32)(unsafe.Add(a, uint32(az)))
	c8 = sl - 1
	h0 = Fn
mn:
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(h0))))
	if base.B2i32(sm != 32)&base.B2i32(sm != 9) == 0 {
		goto mo
	}
	Fo = *(*int32)(unsafe.Add(a, uint32(az)))
	c9 = c8
mp:
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(c9+Fo))))
	if base.B2i32(sq != 32)&base.B2i32(sq != 9) != 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = c9
	sr = c9 - 1
	if sr != -1 {
		c9 = sr
		goto mp
	}
aY:
	Fp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	h1 = Fn22180(m, Fp, Fq)
	a = m.M
	Fr = m.ExcPending
	if Fr != 0 {
		goto a
	}
	if h1 == 0 {
		goto mq
	}
	Fs = Fn21591(m, l0, 0, h1)
	a = m.M
	Ft = m.ExcPending
	if Ft != 0 {
		goto a
	}
	Fu = *(*int32)(unsafe.Add(a, _consts[58]))
	m.T0[Fu].(func(*base.Module, int32))(m, h1)
	a = m.M
	Fv = m.ExcPending
	if Fv != 0 {
		goto a
	}
	e = Fs
	goto c
mr:
	if a6 == 0 {
		goto ms
	}
	Fj = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = Fj
	*(*int32)(unsafe.Add(a, uint32(hX)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(hW))) = r8
	sc = 0
	goto fL
bu:
	goto mr
ms:
	sd = 2
	goto fM
fN:
	se = b + 80
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	Fk = int32(*(*uint8)(unsafe.Add(a, uint32(sf))))
	if Fk == 58 {
		goto mt
	}
	sg = 5
mu:
	if sg == 0 {
		goto mi
	}
	goto fO
mt:
	*(*int32)(unsafe.Add(a, uint32(se))) = sf + 1
	sg = 0
	goto mu
mk:
	sj = base.B2i32(uint32(si) <= 13)
	goto ml
mm:
	sk = a7 + 1
	if uint32(sk) <= 307200 {
		a7 = sk
		goto mj
	}
	goto cq
mo:
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = c8
	sn = 1
	so = h0 + sn
	*(*int32)(unsafe.Add(a, uint32(az))) = so
	sp = c8 - sn
	if sp != -1 {
		c8 = sp
		h0 = so
		goto mn
	}
	goto aY
mq:
	h = 27
	goto d
fv:
	db = base.B2i32(Fw|l1 == 0) & 1
	goto an
fw:
	h8 = l1
	h9 = h2
	ia = ss
	goto br
fy:
	db = 0
	goto an
fz:
	db = 1
	goto an
mv:
	id = b + 80
	ie = b - -64
	FG = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int64)(unsafe.Add(a, uint32(ie))) = 0
	a9 = 0
mw:
	sF = a9 + FG
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(sF))))
	if int32(1)<<(uint(sG)%32)&9217 != 0 {
		goto mx
	}
	sH = 0
my:
	if sH == 0 {
		goto mz
	}
	if a9 == 0 {
		goto cr
	}
	FH = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = FH
	*(*int32)(unsafe.Add(a, uint32(ie)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(id))) = sF
cr:
	aA = b - -64
	sJ = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if sJ == 0 {
		goto aZ
	}
	FI = *(*int32)(unsafe.Add(a, uint32(aA)))
	dc = sJ - 1
	ig = FI
mA:
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(ig))))
	if base.B2i32(sK != 32)&base.B2i32(sK != 9) == 0 {
		goto mB
	}
	FJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	dd = dc
mC:
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(dd+FJ))))
	if base.B2i32(sO != 32)&base.B2i32(sO != 9) != 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = dd
	sP = dd - 1
	if sP != -1 {
		dd = sP
		goto mC
	}
aZ:
	sQ = 27
	FK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	FL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ad = Fn22180(m, FK, FL)
	a = m.M
	FM = m.ExcPending
	if FM != 0 {
		goto a
	}
	if ad == 0 {
		h = sQ
		goto d
	}
	FN = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if FN != 0 {
		goto mD
	}
mE:
	FP = *(*int32)(unsafe.Add(a, _consts[58]))
	m.T0[FP].(func(*base.Module, int32))(m, ad)
	a = m.M
	FQ = m.ExcPending
	if FQ != 0 {
		goto a
	}
	goto b
mF:
	if a8 == 0 {
		goto mG
	}
	FE = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = FE
	*(*int32)(unsafe.Add(a, uint32(ic)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(ib))) = sw
	sA = 0
	goto fB
bs:
	goto mF
mG:
	sB = 2
	goto fC
fD:
	sC = b + 80
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	FF = int32(*(*uint8)(unsafe.Add(a, uint32(sD))))
	if FF == 58 {
		goto mH
	}
	sE = 5
mI:
	if sE == 0 {
		goto mv
	}
	goto fE
mH:
	*(*int32)(unsafe.Add(a, uint32(sC))) = sD + 1
	sE = 0
	goto mI
mx:
	sH = base.B2i32(uint32(sG) <= 13)
	goto my
mz:
	sI = a9 + 1
	if uint32(sI) <= 307200 {
		a9 = sI
		goto mw
	}
	goto cr
mB:
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = dc
	sL = 1
	sM = ig + sL
	*(*int32)(unsafe.Add(a, uint32(aA))) = sM
	sN = dc - sL
	if sN != -1 {
		dc = sN
		ig = sM
		goto mA
	}
	goto aZ
mJ:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = ad
	FU = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if 99 < uint32(FU-300) {
		goto b
	}
	FV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1028)))
	if FV == 0 {
		goto b
	}
	FW = *(*int32)(unsafe.Add(a, _consts[59]))
	sS = m.T0[FW].(func(*base.Module, int32) int32)(m, ad)
	a = m.M
	FX = m.ExcPending
	if FX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = sS
	if sS == 0 {
		h = sQ
		goto d
	}
	Fn21588(m, l0, BJ)
	a = m.M
	FY = m.ExcPending
	if FY != 0 {
		goto a
	}
	FZ = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = FZ | 4
	goto b
mK:
	Fn21514(m, l0, 8521012, 0)
	a = m.M
	FR = m.ExcPending
	if FR != 0 {
		goto a
	}
	FS = *(*int32)(unsafe.Add(a, _consts[58]))
	m.T0[FS].(func(*base.Module, int32))(m, ad)
	a = m.M
	FT = m.ExcPending
	if FT != 0 {
		goto a
	}
	h = 8
	goto d
mD:
	sR = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if sR == 0 {
		goto mJ
	}
	FO = Fn28015(m, sR, ad)
	a = m.M
	if FO != 0 {
		goto mK
	}
	goto mE
eR:
	sV = bF | 32
	goto eS
cL:
	ih = Fn21597(m, l0, bd, iz)
	a = m.M
	F8 = m.ExcPending
	if F8 != 0 {
		goto a
	}
	if y != 0 {
		goto mL
	}
	sX = 0
mM:
	if sX != 0 {
		goto cs
	}
	if ih == 81 {
		goto cs
	}
	if ih != 0 {
		sY = ih
		goto mN
	}
cs:
	sY = y
mN:
	ii = sY
	goto cM
mL:
	sX = base.B2i32(y != 81)
	goto mM
}
func Fn23911(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var kC, Y, kD, kE, kF, kG, kH, kI, kJ, fF, kK, t, kL, B, aC, kM int32
	var fG, kN, kO, br, kP, fH, bs, kQ, fI, aD, kR, kS, kT, kU, ao, cY int32
	var kV, fJ, fK, cZ, kW, kX, ap, d, aE, c, aq, E, aF, b, ar, as int32
	var kY, kZ, C, c0, k0, c1, a2, fL, fM, fN, k1, fO, k2, k3, c2, fP int32
	var f, a3, k4, l, k5, fQ, bt, k6, c3, fR, k7, fS, k8, fT, k9, la int32
	var lb, fU, lc, r, ld, le, bu, lf, fV, bv, lg, c4, fW, lh, fX, li int32
	var fY, c5, lj, lk, D, ll, lm, ln, fZ, bw, lo, c6, f0, lp, f1, lq int32
	var f2, lr, ls, bx, lt, f3, by, lu, c7, f4, lv, f5, lw, f6, c8, lx int32
	var ly, at, lz, lA, f7, f8, lB, lC, lD, f9, ga, lE, gb, lF, T, lG int32
	var lH, lI, gc, bz, lJ, c9, gd, lK, ge, lL, da, lM, lN, a4, lO, gf int32
	var bA, lP, db, gg, lQ, gh, lR, gi, lS, lT, dc, lU, gj, bB, lV, dd int32
	var gk, lW, gl, lX, gm, gn, lY, gp, bC, lZ, de, gq, l3, gr, l4, gs int32
	var gt, l5, l6, gu, bD, gv, l7, l8, df, l9, gw, bE, ma, dg, gx, mb int32
	var gy, mc, gz, dh, md, me, di, gA, gB, gC, bF, gD, mf, gE, mg, mh int32
	var mi, mj, a5, gF, mk, gG, bG, ml, dj, gH, mm, gI, mn, gJ, mo, mp int32
	var a6, mq, mr, dk, ms, mt, mu, gK, gL, mv, gM, dl, gN, au, bH, dm int32
	var bI, mw, mx, my, mz, mA, mB, v, mC, mD, U, mE, mF, mG, Z, mH int32
	var mI, mJ, gO, gP, mK, mL, mM, mN, gQ, mO, mP, mQ, mR, mS, gR, mT int32
	var mU, mV, mW, mX, w, mY, gS, mZ, m0, gT, m1, m2, m3, gU, m4, a7 int32
	var bJ, gV, m5, m6, gW, m7, m8, m9, na, nb, bK, dn, gX, nc, gY, nd int32
	var ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, gZ, g0, g1, no, np, nq int32
	var nr, ns, nt, nu, g2, nv, nw, nx, ny, nz, g3, nA, nB, nC, nD, nE int32
	var nF, nG, nH, g4, g5, nI, n, nJ, nK, aG, do, nL, g6, bL, nM, dp int32
	var g7, nN, g8, nO, g9, nP, nQ, Q, aa, nR, nS, nT, ha, bM, nU, dq int32
	var hb, nV, hc, nW, hd, nX, nY, dr, bN, nZ, he, bO, n0, ds, hf, n1 int32
	var hg, n2, hh, hi, hj, dt, n3, n4, aH, bP, n5, n6, hk, hl, n7, n8 int32
	var ah, n9, oa, hm, hn, g, ob, V, oc, u, od, x, oe, of, ho, og int32
	var aI, du, hp, oh, dv, hq, oi, oj, ok, hr, ol, dw, om, on, hs, oo int32
	var op, oq, or, os, ot, ou, ov, dx, ht, ow, ox, hu, oy, oz, oA, oB int32
	var oC, oD, oE, oF, i, bQ, oG, aJ, dy, hv, oH, dz, hw, oI, oJ, oK int32
	var hx, oL, dA, J, oM, oN, bR, oO, dB, oP, oQ, oR, oS, a8, dC, hy int32
	var oT, oU, oV, oW, oX, oY, oZ, dD, o0, o1, o2, o3, o4, o5, o6, hz int32
	var o7, o8, o9, pa, o, bS, pb, aK, dE, hA, pc, dF, hB, pd, pe, pf int32
	var hC, pg, dG, K, ph, pi, bT, pj, dH, pk, pl, pm, pn, a9, dI, hD int32
	var po, pp, pq, pr, ps, pt, pu, dJ, pv, pw, hE, av, hF, px, hG, F int32
	var py, pz, L, W, hH, hI, hJ, dK, dL, bU, hK, dM, hL, dN, dO, bV int32
	var hM, dP, hN, bW, dQ, bX, hO, dR, hP, dS, hQ, ab, ac, ai, aL, pA int32
	var dT, bY, bZ, dU, hR, dV, hS, hT, dW, b0, b1, dX, hU, hV, hW, dY int32
	var b2, dZ, hX, d0, hY, hZ, d1, aj, aw, pB, h0, pC, pD, pE, pF, pG int32
	var X, d2, pH, h1, b3, pI, d3, h2, pJ, h3, pK, h4, ba, bb, b4, d4 int32
	var pL, pM, pN, h5, b5, pO, d5, h6, pP, h7, pQ, h8, d6, bc, pR, pS int32
	var b6, h9, pT, ia, b7, pU, d7, ib, pV, ic, pW, id, ie, d8, ig, pX int32
	var pY, d9, ea, ad, b8, b9, pZ, p0, p1, p2, ca, ih, p3, ii, cb, p4 int32
	var eb, ij, p5, ik, p6, il, ec, im, p7, p8, cc, ak, p9, qa, aM, ed int32
	var qb, qc, qd, ee, qe, qf, aN, cd, qg, qh, ef, qi, qj, qk, ql, qm int32
	var p, ce, in, qn, aO, eg, io, qo, eh, ip, qp, qq, qr, iq, qs, ei int32
	var N, qt, qu, cf, qv, ej, qw, qx, qy, qz, bd, ek, ir, qA, qB, qC int32
	var qD, qE, qF, qG, el, qH, is, qI, qJ, qK, it, qL, qM, qN, qO, k int32
	var cg, qP, aP, em, iu, qQ, en, iv, qR, qS, qT, iw, qU, eo, O, qV int32
	var qW, ch, qX, ep, qY, qZ, q0, q1, be, eq, ix, q2, q3, q4, q5, q6 int32
	var q7, q8, er, G, q9, ra, es, bf, rb, rc, rd, re, rf, rg, rh, ri int32
	var rj, rk, rl, iy, iz, rm, rn, ro, rp, rq, rr, iA, rs, bg, iB, rt int32
	var iC, ci, ru, et, iD, rv, iE, rw, iF, rx, ry, aQ, eu, rz, iG, cj int32
	var rA, ev, iH, rB, iI, rC, iJ, rD, rE, ck, ew, rF, rG, iK, cl, iL int32
	var rH, ex, rI, cm, rJ, s, ey, rK, aR, ez, iM, rL, eA, iN, rM, rN int32
	var rO, iO, rP, eB, y, rQ, rR, eC, iP, rS, iQ, iR, iS, rT, iT, iU int32
	var iV, rU, ax, R, cn, al, iW, iX, co, eD, cp, eE, iY, rV, iZ, eF int32
	var i0, eG, eH, i1, i2, eI, i3, eJ, i4, eK, cq, eL, i5, rW, eM, i6 int32
	var i7, i8, i9, eN, eO, eP, eQ, eR, eS, bh, aS, bi, ja, eT, S, ae int32
	var rX, eU, eV, jb, eW, H, jc, rY, cr, rZ, r0, r1, eX, eY, eZ, jd int32
	var aT, bj, je, jf, jg, I, r2, jh, cs, ji, r3, r4, r5, e0, e1, jj int32
	var jk, jl, jm, r6, jn, aU, jo, r7, jp, jq, jr, ay, js, r8, jt, ju int32
	var r9, sa, jv, jw, e2, e3, jx, jy, af, az, sb, sc, sd, aA, ct, e4 int32
	var cu, se, sf, sg, sh, si, sj, aV, jz, jA, sk, e5, sl, sm, jB, sn int32
	var so, e, jC, sp, jD, cv, sq, e6, jE, sr, jF, ss, jG, st, su, cw int32
	var sv, jH, cx, sw, e7, jI, sx, jJ, sy, jK, e8, sz, sA, z, sB, sC int32
	var sD, jL, cy, sE, e9, jM, sF, jN, sG, jO, sH, sI, cz, sJ, jP, cA int32
	var sK, fa, jQ, sL, jR, sM, jS, fb, sN, sO, P, q, sP, sQ, sR, sS int32
	var sT, sU, sV, sW, sX, sY, jT, sZ, s0, s1, jU, s2, s3, s4, s5, am int32
	var s6, jV, jW, s7, s8, s9, ta, jX, tb, fc, tc, td, te, tf, bk, jY int32
	var tg, th, ti, cB, tj, an, fd, jZ, tk, fe, j0, A, tl, cC, tm, ff int32
	var tn, to, tp, tq, bl, fg, j1, tr, j2, ts, j3, j4, tt, j5, fh, tu int32
	var fi, j6, tv, j7, tw, tx, j8, ty, cD, tz, tA, tB, tC, bm, cE, tD int32
	var j9, tE, ag, fj, ka, cF, kb, fk, fl, aB, kc, fm, kd, fn, ke, tF int32
	var kf, kg, tG, tH, cG, aW, cH, kh, cI, cJ, aX, fo, cK, ki, cL, fp int32
	var kj, tI, cM, cN, fq, fr, cO, cP, cQ, bn, cR, fs, tJ, tK, ft, cS int32
	var fu, fv, fw, fx, fy, kk, kl, km, kn, ko, kp, kq, tL, h, fz, j int32
	var cT, fA, tM, tN, tO, tP, tQ, tR, aY, kr, aZ, tS, ks, fB, kt, ku int32
	var tT, tU, tV, tW, tX, tY, tZ, t0, t1, t2, t3, t4, t5, t6, t7, t8 int32
	var t9, ua, ub, uc, ud, ue, uf, fC, cU, ug, cV, uh, kv, a0, ui, uj int32
	var uk, ul, fD, cW, um, cX, un, kw, a1, uo, up, uq, ur, us, ut, uu int32
	var uv, uw, ux, uy, uz, uA, uB, kx int32
	var fE, bo, uC, uD, uE, uF, uG, uH, uI, uJ, uK, uL, uM, uN, ky, kz int64
	var kA, uO, uP, uQ, uR, uS, uT, uU, uV, uW, kB, uX, uY, uZ, u0, u1 int64
	var u2, u3, u4, u5, u6, u7, u8, u9, va, vb, vc, vd, ve, vf, vg, vh int64
	var vi, vj, vk, vl, vm, vn, vo, vp, vq, vr, vs, vt, vu, vv, vw, vx int64
	var vy, vz, vA, vB, vC, vD, vE, vF, vG, vH, vI, vJ, vK, vL, vM, vN int64
	var vO, bp, bq int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kN, kT, k2, ms, mL, mU, m4, m7, oj, om, or, ot, oz, oB, oD, oJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = oT, oV, oY, o4, pe, po, pq, pt, qb, qe, qi, qj, qq, qA, qC, qF
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = qS, q2, q4, q7, rN, sc, sl, tz, tB, tM, tO, tW, tY, t6, uc, ue
	_, _, _, _, _ = uk, uq, us, uy, uA
	kC = m.G0
	Y = kC - 480
	m.G0 = Y
	kD = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < kD {
		goto r
	}
	kE = *(*int32)(unsafe.Add(a, _consts[82]))
	if kE == 2 {
		goto I
	}
	kF = Fn26563(m, 25706480)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	if kF == 0 {
		goto I
	}
	Fn23912(m, l2)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	kI = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, _consts[83])) = kI
	Fn26564(m, 25706480)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
aY:
	kK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < kK {
		goto r
	}
	t = Y + 248
	kL = m.G0
	B = kL - 128
	m.G0 = B
	aC = Fn26707(m, B - -64, l1)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	fG = 32
	*(*uint16)(unsafe.Add(a, uint32(B)+32)) = uint16(fG)
	kN = Fn26695(m, aC, B+fG, 0, 1)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	fE = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = fE
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 2
	*(*int64)(unsafe.Add(a, uint32(B)+54)) = fE
	*(*int64)(unsafe.Add(a, uint32(B)+48)) = fE
	br = Y + 264
	kP = 17
	*(*uint8)(unsafe.Add(a, uint32(br)+10)) = uint8(kP)
	fH = 0
	*(*uint16)(unsafe.Add(a, uint32(br)+8)) = uint16(fH)
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = fH
	*(*int32)(unsafe.Add(a, uint32(br))) = 23905156
	bs = Y + 276
	kQ = 17
	*(*uint8)(unsafe.Add(a, uint32(bs)+10)) = uint8(kQ)
	fI = 0
	*(*uint16)(unsafe.Add(a, uint32(bs)+8)) = uint16(fI)
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = fI
	*(*int32)(unsafe.Add(a, uint32(bs))) = 23905156
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+108)) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = -2
	kR = 65533
	*(*uint16)(unsafe.Add(a, uint32(t)+76)) = uint16(kR)
	*(*int32)(unsafe.Add(a, uint32(t)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = aD
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = aD
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(t)+168)) = bo
	*(*uint16)(unsafe.Add(a, uint32(t)+164)) = uint16(aD)
	*(*int64)(unsafe.Add(a, uint32(t)+156)) = bo
	*(*int32)(unsafe.Add(a, uint32(t)+132)) = 2
	*(*uint8)(unsafe.Add(a, uint32(t)+128)) = uint8(aD)
	*(*int64)(unsafe.Add(a, uint32(t)+120)) = 38654705671
	*(*int64)(unsafe.Add(a, uint32(t)+112)) = bo
	kS = 65535
	*(*uint16)(unsafe.Add(a, uint32(t)+100)) = uint16(kS)
	*(*int64)(unsafe.Add(a, uint32(t)+136)) = bo
	*(*int64)(unsafe.Add(a, uint32(t)+144)) = bo
	*(*uint16)(unsafe.Add(a, uint32(t)+152)) = uint16(aD)
	*(*int64)(unsafe.Add(a, uint32(t)+176)) = 12884901888
	kT = Fn25592(m, Y+432)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	ao = B + 32
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(ao))) = aC
	kV = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	fJ = int32(*(*int16)(unsafe.Add(a, uint32(aC)+4)))
	*(*uint8)(unsafe.Add(a, uint32(ao)+12)) = uint8(cY)
	if fJ < cY {
		goto aZ
	}
	fK = fJ >> 5
a0:
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = fK
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = -1
	cZ = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = cZ
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = cZ
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = cZ
	kW = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	kX = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if kW-kX <= 0 {
		h = l0
		fz = l2
		j = Y
		cT = B
		fA = aC
		goto J
	}
	ap = l0
	d = l2
	aE = 0
	c = t
	aq = Y
	E = B
	aF = 0
	b = ao
	ar = aC
	as = Y + 476
a1:
	kY = *(*int32)(unsafe.Add(a, uint32(b)))
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = Fn26731(m, kY, kZ+aF)
	a = m.M
	c0 = 0
	if C < c0 {
		c1 = c0
		goto K
	}
	if uint32(C) <= 255 {
		goto a2
	}
	if 27 < uint32(C-8206) {
		c1 = c0
		goto K
	}
	c1 = base.B2i32(uint32(C-8232) < 4294967272)
K:
	a2 = c1
a3:
	if C == 47 {
		goto L
	}
	if a2 != 0 {
		goto L
	}
	if uint32(C) < 65536 {
		goto a4
	}
	fL = 2
a5:
	fM = fL + aF
	if aE != 0 {
		cM = ap
		cN = d
		fq = aE
		fr = c
		cO = aq
		cP = E
		cQ = fM
		bn = b
		cR = ar
		fs = as
		goto M
	}
	fN = E + 16
	if 65536 <= C {
		goto a6
	}
	fO = C
a7:
	k2 = Fn26132(m, fN, fO)
	a = m.M
a8:
	cM = ap
	cN = d
	fq = 0
	fr = c
	cO = aq
	cP = E
	cQ = fM
	bn = b
	cR = ar
	fs = as
M:
	tJ = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	tK = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if cQ < tJ-tK {
		ap = cM
		d = cN
		aE = fq
		c = fr
		aq = cO
		E = cP
		aF = cQ
		b = bn
		ar = cR
		as = fs
		goto a1
	}
	h = cM
	fz = cN
	j = cO
	cT = cP
	fA = cR
J:
	tM = Fn23438(m, cT+16)
	a = m.M
	tN = m.ExcPending
	if tN != 0 {
		goto a
	}
	tO = Fn26714(m, fA)
	a = m.M
	tP = m.ExcPending
	if tP != 0 {
		goto a
	}
	m.G0 = cT + 128
	tQ = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 0 < tQ {
		goto a9
	}
	Fn23646(m, j+16)
	a = m.M
	tR = m.ExcPending
	if tR != 0 {
		goto a
	}
	aY = j + 248
	kr = 16
	aZ = j + kr
	tS = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = tS
	vH = *(*int64)(unsafe.Add(a, uint32(aZ)+4))
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = vH
	Fn23497(m, h+kr, j+32)
	a = m.M
	Fn23497(m, h+28, j+44)
	a = m.M
	base.MemoryCopy(m, h+40, j+56, int32(69))
	ks = h + 112
	fB = j + 128
	kt = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = kt
	ku = 1
	if uint32(kt-ku) <= uint32(ku) {
		goto ba
	}
bb:
	vI = *(*int64)(unsafe.Add(a, uint32(aZ)+128))
	*(*int64)(unsafe.Add(a, uint32(h)+128)) = vI
	vJ = *(*int64)(unsafe.Add(a, uint32(aZ)+120))
	*(*int64)(unsafe.Add(a, uint32(h)+120)) = vJ
	Fn23809(m, h+136, j+152)
	a = m.M
	Fn23926(m, h+148, j+164)
	a = m.M
	Fn23926(m, h+160, j+176)
	a = m.M
	tU = *(*int32)(unsafe.Add(a, uint32(aZ)+180))
	*(*int32)(unsafe.Add(a, uint32(h)+180)) = tU
	vK = *(*int64)(unsafe.Add(a, uint32(aZ)+172))
	*(*int64)(unsafe.Add(a, uint32(h)+172)) = vK
	Fn25596(m, h+184, j+200)
	a = m.M
	tV = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = tV
	vL = *(*int64)(unsafe.Add(a, uint32(aY)+4))
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = vL
	tW = Fn23494(m, h+16, j+264)
	a = m.M
	tX = m.ExcPending
	if tX != 0 {
		goto a
	}
	tY = Fn23494(m, h+28, j+276)
	a = m.M
	tZ = m.ExcPending
	if tZ != 0 {
		goto a
	}
	base.MemoryCopy(m, h+40, j+288, int32(69))
	Fn23919(m, h+112, j+360)
	a = m.M
	t0 = m.ExcPending
	if t0 != 0 {
		goto a
	}
	vM = *(*int64)(unsafe.Add(a, uint32(aY)+128))
	*(*int64)(unsafe.Add(a, uint32(h)+128)) = vM
	vN = *(*int64)(unsafe.Add(a, uint32(aY)+120))
	*(*int64)(unsafe.Add(a, uint32(h)+120)) = vN
	Fn23808(m, h+136, j+384)
	a = m.M
	t1 = m.ExcPending
	if t1 != 0 {
		goto a
	}
	Fn23925(m, h+148, j+396)
	a = m.M
	t2 = m.ExcPending
	if t2 != 0 {
		goto a
	}
	Fn23925(m, h+160, j+408)
	a = m.M
	t3 = m.ExcPending
	if t3 != 0 {
		goto a
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(aY)+180))
	*(*int32)(unsafe.Add(a, uint32(h)+180)) = t4
	vO = *(*int64)(unsafe.Add(a, uint32(aY)+172))
	*(*int64)(unsafe.Add(a, uint32(h)+172)) = vO
	Fn25597(m, h+184, j+432)
	a = m.M
	t5 = m.ExcPending
	if t5 != 0 {
		goto a
	}
	t6 = Fn25590(m, j+200)
	a = m.M
	t7 = m.ExcPending
	if t7 != 0 {
		goto a
	}
	Fn23928(m, j+176)
	a = m.M
	t8 = m.ExcPending
	if t8 != 0 {
		goto a
	}
	Fn23928(m, j+164)
	a = m.M
	t9 = m.ExcPending
	if t9 != 0 {
		goto a
	}
	Fn23811(m, j+152)
	a = m.M
	ua = m.ExcPending
	if ua != 0 {
		goto a
	}
	Fn23921(m, j+128)
	a = m.M
	ub = m.ExcPending
	if ub != 0 {
		goto a
	}
	uc = Fn23502(m, j+44)
	a = m.M
	ud = m.ExcPending
	if ud != 0 {
		goto a
	}
	ue = Fn23502(m, j+32)
	a = m.M
	uf = m.ExcPending
	if uf != 0 {
		goto a
	}
bc:
	us = Fn25590(m, j+432)
	a = m.M
	ut = m.ExcPending
	if ut != 0 {
		goto a
	}
	Fn23928(m, j+408)
	a = m.M
	uu = m.ExcPending
	if uu != 0 {
		goto a
	}
	Fn23928(m, j+396)
	a = m.M
	uv = m.ExcPending
	if uv != 0 {
		goto a
	}
	Fn23811(m, j+384)
	a = m.M
	uw = m.ExcPending
	if uw != 0 {
		goto a
	}
	Fn23921(m, j+360)
	a = m.M
	ux = m.ExcPending
	if ux != 0 {
		goto a
	}
	uy = Fn23502(m, j+276)
	a = m.M
	uz = m.ExcPending
	if uz != 0 {
		goto a
	}
	uA = Fn23502(m, j+264)
	a = m.M
	uB = m.ExcPending
	if uB != 0 {
		goto a
	}
	kx = j
bd:
	m.G0 = kx + 480
	return
a9:
	fD = 0
	base.MemoryFill(m, h, fD, int32(232))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 2
	cW = h + 16
	um = 17
	*(*uint8)(unsafe.Add(a, uint32(cW)+10)) = uint8(um)
	*(*uint16)(unsafe.Add(a, uint32(cW)+8)) = uint16(fD)
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = fD
	*(*int32)(unsafe.Add(a, uint32(cW))) = 23905156
	cX = h + 28
	un = 17
	*(*uint8)(unsafe.Add(a, uint32(cX)+10)) = uint8(un)
	kw = 0
	*(*uint16)(unsafe.Add(a, uint32(cX)+8)) = uint16(kw)
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = kw
	*(*int32)(unsafe.Add(a, uint32(cX))) = 23905156
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+108)) = uint8(a1)
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = -2
	uo = 65533
	*(*uint16)(unsafe.Add(a, uint32(h)+76)) = uint16(uo)
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = a1
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = a1
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(h)+168)) = bq
	*(*uint16)(unsafe.Add(a, uint32(h)+164)) = uint16(a1)
	*(*int64)(unsafe.Add(a, uint32(h)+156)) = bq
	*(*int32)(unsafe.Add(a, uint32(h)+132)) = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+128)) = uint8(a1)
	*(*int64)(unsafe.Add(a, uint32(h)+120)) = 38654705671
	*(*int64)(unsafe.Add(a, uint32(h)+112)) = bq
	up = 65535
	*(*uint16)(unsafe.Add(a, uint32(h)+100)) = uint16(up)
	*(*int64)(unsafe.Add(a, uint32(h)+136)) = bq
	*(*int64)(unsafe.Add(a, uint32(h)+144)) = bq
	*(*uint16)(unsafe.Add(a, uint32(h)+152)) = uint16(a1)
	*(*int64)(unsafe.Add(a, uint32(h)+176)) = 12884901888
	uq = Fn25592(m, h+184)
	a = m.M
	ur = m.ExcPending
	if ur != 0 {
		goto a
	}
	goto bc
r:
	fC = 0
	base.MemoryFill(m, l0, fC, int32(232))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2
	cU = l0 + 16
	ug = 17
	*(*uint8)(unsafe.Add(a, uint32(cU)+10)) = uint8(ug)
	*(*uint16)(unsafe.Add(a, uint32(cU)+8)) = uint16(fC)
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = fC
	*(*int32)(unsafe.Add(a, uint32(cU))) = 23905156
	cV = l0 + 28
	uh = 17
	*(*uint8)(unsafe.Add(a, uint32(cV)+10)) = uint8(uh)
	kv = 0
	*(*uint16)(unsafe.Add(a, uint32(cV)+8)) = uint16(kv)
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = kv
	*(*int32)(unsafe.Add(a, uint32(cV))) = 23905156
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+108)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = -2
	ui = 65533
	*(*uint16)(unsafe.Add(a, uint32(l0)+76)) = uint16(ui)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = a0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = a0
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = bp
	*(*uint16)(unsafe.Add(a, uint32(l0)+164)) = uint16(a0)
	*(*int64)(unsafe.Add(a, uint32(l0)+156)) = bp
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+128)) = uint8(a0)
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = 38654705671
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = bp
	uj = 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+100)) = uint16(uj)
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = bp
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = bp
	*(*uint16)(unsafe.Add(a, uint32(l0)+152)) = uint16(a0)
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = 12884901888
	uk = Fn25592(m, l0+184)
	a = m.M
	ul = m.ExcPending
	if ul != 0 {
		goto a
	}
	kx = Y
	goto bd
I:
	fF = *(*int32)(unsafe.Add(a, _consts[83]))
	if fF <= 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fF
	goto r
a:
	return
aZ:
	fK = kV
	goto a0
N:
	tL = *(*int32)(unsafe.Add(a, uint32(ko)+4))
	*(*int32)(unsafe.Add(a, uint32(kq))) = tL
	h = kk
	fz = kl
	j = km
	cT = kn
	fA = kp
	goto J
be:
	*(*int32)(unsafe.Add(a, uint32(cS))) = 65811
	kk = ft
	kl = cS
	km = fu
	kn = fv
	ko = fw
	kp = fx
	kq = fy
	goto N
s:
	goto be
a2:
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[85]))))
	a2 = int32(uint32(k0)>>2) & 1
	goto a3
L:
	if aF != 0 {
		goto bf
	}
	if aE != 0 {
		ft = ap
		cS = d
		fu = aq
		fv = E
		fw = b
		fx = ar
		fy = as
		goto s
	}
	cG = ap
	aW = 0
	cH = d
	kh = c
	cI = aq
	cJ = E
	aX = b
	fo = C
	cK = ar
	ki = a2
	cL = as
bg:
	if base.B2i32(aW == 0)&base.B2i32(fo == 47) != 0 {
		ft = cG
		cS = cH
		fu = cI
		fv = cJ
		fw = aX
		fx = cK
		fy = cL
		goto s
	}
	if ki == 0 {
		goto bh
	}
	if aW == 0 {
		goto bi
	}
	if uint32(aW-4) < 9 {
		ft = cG
		cS = cH
		fu = cI
		fv = cJ
		fw = aX
		fx = cK
		fy = cL
		goto s
	}
	fp = 0
O:
	if uint32(fo) < 65536 {
		goto bj
	}
	kj = 2
bk:
	tI = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = tI + kj
	cM = cG
	cN = cH
	fq = fp
	fr = kh
	cO = cI
	cP = cJ
	cQ = 0
	bn = aX
	cR = cK
	fs = cL
	goto M
a4:
	fL = 1
	goto a5
a6:
	k1 = Fn26132(m, fN, (int32(uint32(C)>>10)+55232)&65535)
	a = m.M
	if k1&1 == 0 {
		goto a8
	}
	fO = C&1023 | 56320
	goto a7
bf:
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k3 + aF
	if aE == 0 {
		goto bl
	}
	V = 0
	oc = m.G0
	u = oc - 80
	m.G0 = u
	switch aE - 1 {
	case 0:
		goto bm
	case 1:
		goto bn
	case 2:
		goto P
	case 3:
		goto bo
	case 4:
		goto bp
	case 5:
		goto bq
	case 6:
		goto br
	case 7:
		goto bs
	case 8:
		goto bt
	case 9:
		goto bu
	case 10:
		goto bv
	case 11:
		goto bw
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65811
c:
	ag = 0
e:
	m.G0 = u + 80
	fj = ap
	ka = ag
	cF = d
	kb = c
	fk = aq
	fl = E
	aB = b
	kc = C
	fm = ar
	kd = a2
	fn = as
bx:
	ke = *(*int32)(unsafe.Add(a, uint32(aB)))
	tF = *(*int32)(unsafe.Add(a, uint32(ke)+8))
	kf = int32(*(*int16)(unsafe.Add(a, uint32(ke)+4)))
	if kf < 0 {
		goto by
	}
	kg = kf >> 5
bz:
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = kg
	tG = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 0 < tG {
		kk = fj
		kl = cF
		km = fk
		kn = fl
		ko = aB
		kp = fm
		kq = fn
		goto N
	}
	tH = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = tH + aF
	cG = fj
	aW = ka
	cH = cF
	kh = kb
	cI = fk
	cJ = fl
	aX = aB
	fo = kc
	cK = fm
	ki = kd
	cL = fn
	goto bg
bl:
	c2 = E + 16
	fP = 48
	f = E + fP
	a3 = 0
	k4 = m.G0
	l = k4 - fP
	m.G0 = l
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fQ = k5 + a3
	bt = *(*int32)(unsafe.Add(a, uint32(b)))
	k6 = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	c3 = int32(*(*int16)(unsafe.Add(a, uint32(bt)+4)))
	if c3 < a3 {
		goto bA
	}
	fR = c3 >> 5
bB:
	if uint32(fQ) < uint32(fR) {
		goto bC
	}
	fT = 65535
bD:
	switch fT - 46 {
	case 0:
		goto bE
	default:
	case 2:
		goto bF
	case 18:
		goto bG
	case 23:
		goto bH
	}
	gK = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	if gK != 0 {
		goto bI
	}
	gN = 0
bJ:
	if uint32(gN-4) <= 4294967293 {
		goto bK
	}
	au = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	bH = int32(*(*int16)(unsafe.Add(a, uint32(au))))
	dm = bH & 65535
	if bH < 0 {
		goto bL
	}
	if uint32(bH) <= 16447 {
		goto bM
	}
	if uint32(bH) <= 32703 {
		goto bN
	}
	mA = int32(*(*uint16)(unsafe.Add(a, uint32(au)+4)))
	mB = int32(*(*uint16)(unsafe.Add(a, uint32(au)+2)))
	v = mA | mB<<16
i:
	switch v {
	case 0, 1, 2, 3, 4:
		goto bO
	case 5, 6, 7:
		goto bP
	case 8:
		goto bQ
	case 9, 10, 11, 12:
		goto bR
	case 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23:
		goto bS
	case 24:
		goto bT
	case 25, 26, 27, 28, 29:
		goto bU
	case 30:
		goto bV
	case 31, 32, 33, 34, 35, 36, 37:
		goto bW
	case 38, 39, 40, 41, 42, 43, 44, 45, 46:
		goto bX
	case 47, 48:
		goto bY
	case 49:
		goto bZ
	case 50:
		goto b0
	case 51:
		goto b1
	case 52:
		goto b2
	case 53:
		goto b3
	case 54:
		goto b4
	case 55:
		goto b5
	case 56:
		goto b6
	case 57:
		goto b7
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = l + 48
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = -1
	ob = *(*int32)(unsafe.Add(a, uint32(E)+20))
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = ob
	fj = ap
	ka = g
	cF = d
	kb = c
	fk = aq
	fl = E
	aB = b
	kc = C
	fm = ar
	kd = a2
	fn = as
	goto bx
b8:
	g4 = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(g4)
	g5 = 0
	nI = m.G0
	n = nI - 32
	m.G0 = n
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	nK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if nJ-nK < 2 {
		Q = g5
		aa = g4
		goto R
	}
	aG = g5
b9:
	do = aG + 1
	nL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g6 = nL + do
	bL = *(*int32)(unsafe.Add(a, uint32(b)))
	nM = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	dp = int32(*(*int16)(unsafe.Add(a, uint32(bL)+4)))
	if dp < 0 {
		goto ca
	}
	g7 = dp >> 5
cb:
	if uint32(g6) < uint32(g7) {
		goto cc
	}
	g9 = 65535
cd:
	if g9 != 48 {
		goto ce
	}
	nP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aG+2 < nP-nQ {
		aG = do
		goto b9
	}
	Q = do
	aa = aG + 2
R:
	nR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	nS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if nR-nS <= aa {
		goto cf
	}
	nT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ha = nT + aa
	bM = *(*int32)(unsafe.Add(a, uint32(b)))
	nU = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	dq = int32(*(*int16)(unsafe.Add(a, uint32(bM)+4)))
	if dq < 0 {
		goto cg
	}
	hb = dq >> 5
ch:
	if uint32(ha) < uint32(hb) {
		goto ci
	}
	hd = 65535
cj:
	if hd&65534 == 42 {
		goto ck
	}
	nX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	nY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if nX-nY <= aa {
		goto cl
	}
	dr = Q
	bN = aa
cm:
	nZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	he = nZ + bN
	bO = *(*int32)(unsafe.Add(a, uint32(b)))
	n0 = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	ds = int32(*(*int16)(unsafe.Add(a, uint32(bO)+4)))
	if ds < 0 {
		goto cn
	}
	hf = ds >> 5
co:
	if uint32(he) < uint32(hf) {
		goto cp
	}
	hh = 65535
cq:
	if hh != 35 {
		aH = dr
		bP = bN
		goto t
	}
	hi = 1
	hj = dr + hi
	dt = bN + hi
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dt < n3-n4 {
		dr = hj
		bN = dt
		goto cm
	}
	aH = hj
	bP = dt
t:
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bP < n5-n6 {
		goto S
	}
	if aH < Q {
		goto u
	}
	if Q < 0 {
		goto u
	}
	if 999 < aH {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = -1
	*(*uint16)(unsafe.Add(a, uint32(n)+10)) = uint16(aH)
	*(*uint16)(unsafe.Add(a, uint32(n)+8)) = uint16(Q)
	hk = 2
cr:
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = hl
	*(*int32)(unsafe.Add(a, uint32(n))) = hk
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = hl
	uU = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = uU
	uV = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = uV
	uW = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = uW
v:
	m.G0 = n + 32
	g = 2
	goto b
bF:
	gE = 1
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if mg == gE {
		goto cs
	}
	mh = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(mh)
	mi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	mj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if mi-mj < 2 {
		a6 = gE
		goto T
	}
	a5 = 0
ct:
	gF = a5 + 1
	mk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gG = mk + gF
	bG = *(*int32)(unsafe.Add(a, uint32(b)))
	ml = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	dj = int32(*(*int16)(unsafe.Add(a, uint32(bG)+4)))
	if dj < 0 {
		goto cu
	}
	gH = dj >> 5
cv:
	if uint32(gG) < uint32(gH) {
		goto cw
	}
	gJ = 65535
cx:
	if gJ != 48 {
		a6 = a5
		goto T
	}
	mo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	mp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if a5+2 < mo-mp {
		a5 = gF
		goto ct
	}
	a6 = a5 + 2
T:
	mq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	mr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if a6 < mq-mr {
		goto cy
	}
	dk = l + 16
	if uint32(a6) <= 999 {
		goto cz
	}
	mt = 1
	*(*uint8)(unsafe.Add(a, uint32(dk)+8)) = uint8(mt)
	*(*int32)(unsafe.Add(a, uint32(dk))) = 65810
cA:
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	*(*uint8)(unsafe.Add(a, uint32(c)+108)) = uint8(mu)
	uM = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = uM
	g = 0
	goto b
bH:
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if lE == 1 {
		goto cB
	}
	gb = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(gb)
	lF = m.G0
	T = lF - 48
	m.G0 = T
	lG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	lH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if lG-lH == 1 {
		goto f
	}
	lI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gc = lI + 1
	bz = *(*int32)(unsafe.Add(a, uint32(b)))
	lJ = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	c9 = int32(*(*int16)(unsafe.Add(a, uint32(bz)+4)))
	if c9 < 0 {
		goto cC
	}
	gd = c9 >> 5
cD:
	if uint32(gc) < uint32(gd) {
		goto cE
	}
	da = 65535
cF:
	if da == 69 {
		goto cG
	}
	a4 = gb
cH:
	lO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gf = lO + a4
	bA = *(*int32)(unsafe.Add(a, uint32(b)))
	lP = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	db = int32(*(*int16)(unsafe.Add(a, uint32(bA)+4)))
	if db < 0 {
		goto cI
	}
	gg = db >> 5
cJ:
	if uint32(gf) < uint32(gg) {
		goto cK
	}
	gi = 65535
cL:
	if gi == 43 {
		goto cM
	}
	bD = a4
	gv = a3
cN:
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bD < l7-l8 {
		goto cO
	}
	di = a3
cP:
	if da == 69 {
		goto cQ
	}
	gB = T + 12
	*(*int64)(unsafe.Add(a, uint32(gB)+4)) = 65537
	*(*int32)(unsafe.Add(a, uint32(gB))) = 0
cR:
	gC = T + 24
	*(*int32)(unsafe.Add(a, uint32(gC))) = 0
	uI = int64(*(*uint32)(unsafe.Add(a, uint32(T+12)+4)))
	*(*int64)(unsafe.Add(a, uint32(gC)+4)) = uI | base.I64_extend_i32_u(gv)<<32
	bF = T + 36
	gD = T + 24
	if uint32(di-1) <= 998 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = 65810
	*(*int32)(unsafe.Add(a, uint32(bF))) = 3
cT:
	mf = *(*int32)(unsafe.Add(a, uint32(T)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = mf
	uL = *(*int64)(unsafe.Add(a, uint32(T)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = uL
cU:
	m.G0 = T + 48
	g = 0
	goto b
bG:
	la = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if la == 1 {
		goto cV
	}
	lb = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(lb)
	fU = 0
	lc = m.G0
	r = lc - 32
	m.G0 = r
	ld = *(*int32)(unsafe.Add(a, uint32(b)+8))
	le = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ld-le <= 0 {
		D = fU
		goto U
	}
	bu = fU
cW:
	lf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fV = lf + bu
	bv = *(*int32)(unsafe.Add(a, uint32(b)))
	lg = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	c4 = int32(*(*int16)(unsafe.Add(a, uint32(bv)+4)))
	if c4 < 0 {
		goto cX
	}
	fW = c4 >> 5
cY:
	if uint32(fV) < uint32(fW) {
		goto cZ
	}
	fY = 65535
c0:
	if fY != 64 {
		D = bu
		goto U
	}
	c5 = bu + 1
	lj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	lk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c5 < lj-lk {
		bu = c5
		goto cW
	}
	D = c5
U:
	ll = *(*int32)(unsafe.Add(a, uint32(b)+8))
	lm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ll-lm <= D {
		at = D
		goto w
	}
	ln = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fZ = ln + D
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	lo = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	c6 = int32(*(*int16)(unsafe.Add(a, uint32(bw)+4)))
	if c6 < 0 {
		goto c1
	}
	f0 = c6 >> 5
c2:
	if uint32(fZ) < uint32(f0) {
		goto c3
	}
	f2 = 65535
c4:
	if f2&65534 == 42 {
		goto c5
	}
	lr = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ls = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if lr-ls <= D {
		at = D
		goto w
	}
	bx = D
c6:
	lt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f3 = lt + bx
	by = *(*int32)(unsafe.Add(a, uint32(b)))
	lu = *(*int32)(unsafe.Add(a, uint32(by)+8))
	c7 = int32(*(*int16)(unsafe.Add(a, uint32(by)+4)))
	if c7 < 0 {
		goto c7
	}
	f4 = c7 >> 5
c8:
	if uint32(f3) < uint32(f4) {
		goto c9
	}
	f6 = 65535
da:
	if f6 != 35 {
		at = bx
		goto w
	}
	c8 = bx + 1
	lx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ly = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c8 < lx-ly {
		bx = c8
		goto c6
	}
	at = c8
w:
	lz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	lA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if at < lz-lA {
		goto V
	}
	if at < D {
		goto x
	}
	if D <= 0 {
		goto x
	}
	if 999 < at {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint32(r)+14)) = uint16(at)
	*(*uint16)(unsafe.Add(a, uint32(r)+12)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = -1
	f7 = 3
db:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = f8
	*(*int32)(unsafe.Add(a, uint32(r))) = f7
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = f8
	uC = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = uC
	uD = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = uD
	uE = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = uE
W:
	m.G0 = r + 32
	g = 3
	goto b
bE:
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if k9 != 1 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 65811
	g = 0
	goto b
bA:
	fR = k6
	goto bB
bC:
	k7 = *(*int32)(unsafe.Add(a, uint32(bt)+16))
	if c3&2 != 0 {
		goto dc
	}
	fS = k7
dd:
	k8 = int32(*(*uint16)(unsafe.Add(a, uint32(fQ<<1+fS))))
	fT = k8
	goto bD
dc:
	fS = bt + 6
	goto dd
cV:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65811
	g = 0
	goto b
cX:
	fW = lg
	goto cY
cZ:
	lh = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	if c4&2 != 0 {
		goto de
	}
	fX = lh
df:
	li = int32(*(*uint16)(unsafe.Add(a, uint32(fV<<1+fX))))
	fY = li
	goto c0
de:
	fX = bv + 6
	goto df
dg:
	if uint32(D-1) <= 998 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 65810
	f9 = 9
di:
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = ga
	*(*int32)(unsafe.Add(a, uint32(r))) = f9
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ga
	uF = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = uF
	uG = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = uG
	uH = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = uH
	goto W
V:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65811
	goto W
c5:
	lB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	lC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if lB-lC <= D+1 {
		goto dg
	}
	goto V
c1:
	f0 = lo
	goto c2
c3:
	lp = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	if c6&2 != 0 {
		goto dj
	}
	f1 = lp
dk:
	lq = int32(*(*uint16)(unsafe.Add(a, uint32(fZ<<1+f1))))
	f2 = lq
	goto c4
dj:
	f1 = bw + 6
	goto dk
c7:
	f4 = lu
	goto c8
c9:
	lv = *(*int32)(unsafe.Add(a, uint32(by)+16))
	if c7&2 != 0 {
		goto dl
	}
	f5 = lv
dm:
	lw = int32(*(*uint16)(unsafe.Add(a, uint32(f3<<1+f5))))
	f6 = lw
	goto da
dl:
	f5 = by + 6
	goto dm
x:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 65810
	f7 = 9
	goto db
dh:
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = 0
	lD = 65535
	*(*uint16)(unsafe.Add(a, uint32(r)+14)) = uint16(lD)
	*(*uint16)(unsafe.Add(a, uint32(r)+12)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = -1
	f9 = 3
	goto di
cB:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65811
	g = 0
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65811
	goto cU
cC:
	gd = lJ
	goto cD
cE:
	lK = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	if c9&2 != 0 {
		goto dn
	}
	ge = lK
do:
	lL = int32(*(*uint16)(unsafe.Add(a, uint32(gc<<1+ge))))
	da = lL
	goto cF
dn:
	ge = bz + 6
	goto do
cG:
	lM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	lN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if lM-lN == 2 {
		goto f
	}
	a4 = 2
	goto cH
cI:
	gg = lP
	goto cJ
cK:
	lQ = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	if db&2 != 0 {
		goto dp
	}
	gh = lQ
dq:
	lR = int32(*(*uint16)(unsafe.Add(a, uint32(gf<<1+gh))))
	gi = lR
	goto cL
dp:
	gh = bA + 6
	goto dq
cM:
	lS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	lT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dc = a4 + 1
	if lS-lT == dc {
		goto f
	}
	lU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gj = lU + dc
	bB = *(*int32)(unsafe.Add(a, uint32(b)))
	lV = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	dd = int32(*(*int16)(unsafe.Add(a, uint32(bB)+4)))
	if dd < 0 {
		goto dr
	}
	gk = dd >> 5
ds:
	if uint32(gj) < uint32(gk) {
		goto dt
	}
	gm = 65535
du:
	if gm != 33 {
		goto dv
	}
	gt = 1
dw:
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gu = a4 + 2
	if l5-l6 == gu {
		goto f
	}
	bD = gu
	gv = gt
	goto cN
dr:
	gk = lV
	goto ds
dt:
	lW = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	if dd&2 != 0 {
		goto dx
	}
	gl = lW
dy:
	lX = int32(*(*uint16)(unsafe.Add(a, uint32(gj<<1+gl))))
	gm = lX
	goto du
dx:
	gl = bB + 6
	goto dy
dv:
	gn = 5
	lY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gp = lY + dc
	bC = *(*int32)(unsafe.Add(a, uint32(b)))
	lZ = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	de = int32(*(*int16)(unsafe.Add(a, uint32(bC)+4)))
	if de < 0 {
		goto dz
	}
	gq = de >> (uint(gn) % 32)
dA:
	if uint32(gp) < uint32(gq) {
		goto dB
	}
	gs = 65535
dC:
	if gs != 63 {
		goto f
	}
	gt = gn
	goto dw
dz:
	gq = lZ
	goto dA
dB:
	l3 = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	if de&2 != 0 {
		goto dD
	}
	gr = l3
dE:
	l4 = int32(*(*uint16)(unsafe.Add(a, uint32(gp<<1+gr))))
	gs = l4
	goto dC
dD:
	gr = bC + 6
	goto dE
cO:
	df = a3
dF:
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gw = l9 + (bD + df)
	bE = *(*int32)(unsafe.Add(a, uint32(b)))
	ma = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	dg = int32(*(*int16)(unsafe.Add(a, uint32(bE)+4)))
	if dg < 0 {
		goto dG
	}
	gx = dg >> 5
dH:
	if uint32(gw) < uint32(gx) {
		goto dI
	}
	gz = 65535
dJ:
	if gz != 48 {
		goto f
	}
	dh = df + 1
	md = *(*int32)(unsafe.Add(a, uint32(b)+8))
	me = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bD+dh < md-me {
		df = dh
		goto dF
	}
	di = dh
	goto cP
dG:
	gx = ma
	goto dH
dI:
	mb = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	if dg&2 != 0 {
		goto dK
	}
	gy = mb
dL:
	mc = int32(*(*uint16)(unsafe.Add(a, uint32(gw<<1+gy))))
	gz = mc
	goto dJ
dK:
	gy = bE + 6
	goto dL
cQ:
	gA = T + 12
	*(*int64)(unsafe.Add(a, uint32(gA)+4)) = 65539
	*(*int32)(unsafe.Add(a, uint32(gA))) = 0
	goto cR
cS:
	uJ = int64(*(*uint16)(unsafe.Add(a, uint32(gD)+4)))
	uK = int64(*(*uint32)(unsafe.Add(a, uint32(gD)+8)))
	*(*int64)(unsafe.Add(a, uint32(bF)+4)) = uJ | (base.I64_extend_i32_u(di<<16) | uK<<32)
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	goto cT
cs:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65811
	g = 0
	goto b
cu:
	gH = ml
	goto cv
cw:
	mm = *(*int32)(unsafe.Add(a, uint32(bG)+16))
	if dj&2 != 0 {
		goto dM
	}
	gI = mm
dN:
	mn = int32(*(*uint16)(unsafe.Add(a, uint32(gG<<1+gI))))
	gJ = mn
	goto cx
dM:
	gI = bG + 6
	goto dN
cy:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65811
	g = 0
	goto b
cz:
	ms = Fn23706(m, dk, a6, -1, 0)
	a = m.M
	goto cA
bI:
	gL = 1
	mv = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	if 0 <= mv {
		dl = gL
		goto X
	}
	gM = int32(*(*uint16)(unsafe.Add(a, uint32(gK))))
	if uint32(gM) < 64 {
		dl = gL
		goto X
	}
	dl = int32(uint32(gM)>>15) ^ 3
X:
	gN = dl
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65811
	g = 0
	goto b
bL:
	bI = dm & 32767
	if uint32(bI) < 16384 {
		v = bI
		goto i
	}
	if bI == 32767 {
		mx = int32(*(*uint16)(unsafe.Add(a, uint32(au)+4)))
		my = int32(*(*uint16)(unsafe.Add(a, uint32(au)+2)))
		v = mx | my<<16
		goto i
	}
	mw = int32(*(*uint16)(unsafe.Add(a, uint32(au)+2)))
	v = mw | bI<<16 - 1073741824
	goto i
bM:
	v = int32(uint32(dm)>>6) - 1
	goto i
bN:
	mz = int32(*(*uint16)(unsafe.Add(a, uint32(au)+2)))
	v = mz | dm<<10&33488896 - 16842752
	goto i
b7:
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	if nG == 1 {
		goto dO
	}
	nH = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+13)) = uint8(nH)
	g = 12
	goto b
b6:
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if nE == 1 {
		goto dP
	}
	nF = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+9)) = uint8(nF)
	g = 11
	goto b
b5:
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if nC == 1 {
		goto dQ
	}
	nD = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(nD)
	g = 10
	goto b
b4:
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if nz == 1 {
		goto dR
	}
	g3 = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(g3)
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if nA == g3 {
		goto dS
	}
	nB = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(nB)
	g = 9
	goto b
b3:
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if nx == 1 {
		goto dT
	}
	ny = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(ny)
	g = 8
	goto b
b2:
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if nu == 1 {
		goto dU
	}
	g2 = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(g2)
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if nv == g2 {
		goto dV
	}
	nw = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(nw)
	g = 7
	goto b
b1:
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if ns == 1 {
		goto dW
	}
	nt = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(nt)
	g = 6
	goto b
b0:
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if nq == 1 {
		goto dX
	}
	nr = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(nr)
	g = 5
	goto b
bZ:
	no = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if no == 1 {
		goto dY
	}
	np = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(np)
	g = 4
	goto b
bY:
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if nn == 1 {
		goto dZ
	}
	gZ = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(gZ)
	if v == 48 {
		goto d0
	}
	g0 = 2
d1:
	if v != 47 {
		goto d2
	}
	g1 = 0
d3:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = g1
	g = 0
	goto b
bX:
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+11)))
	if nl == 1 {
		goto d4
	}
	nm = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+11)) = uint8(nm)
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = v - 38
	g = 0
	goto b
bW:
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if nj == 1 {
		goto d5
	}
	nk = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+10)) = uint8(nk)
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = v - 31
	g = 0
	goto b
bV:
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if ne == 1 {
		goto d6
	}
	nf = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+9)) = uint8(nf)
	ng = Fn24111(m, 8642100, d)
	a = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	Fn23922(m, c+112, ng)
	a = m.M
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	g = 0
	goto b
bU:
	na = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	if na == 1 {
		goto d7
	}
	nb = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+6)) = uint8(nb)
	bK = l + 16
	dn = v - 25
	if 5 <= uint32(dn) {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = dn
	gX = dn << 1
	nc = int32(*(*uint16)(unsafe.Add(a, uint32(gX)+uint32(_consts[86]))))
	*(*uint16)(unsafe.Add(a, uint32(bK)+4)) = uint16(nc)
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(gX)+uint32(_consts[87]))))
	*(*uint16)(unsafe.Add(a, uint32(bK)+2)) = uint16(gY)
	*(*uint16)(unsafe.Add(a, uint32(bK))) = uint16(gY)
	nd = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = nd
	uT = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = uT
	g = 0
	goto b
bT:
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if m2 == 1 {
		goto d9
	}
	m3 = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(m3)
	gU = 0
	m4 = Fn23706(m, l+4, gU, -1, 0)
	a = m.M
	a7 = l + 16
	bJ = l + 4
	gV = 0
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+8)))
	if m5 == 1 {
		goto ea
	}
	gW = int32(*(*int16)(unsafe.Add(a, uint32(bJ))))
	if gV < gW {
		goto eb
	}
	m7 = Fn23706(m, a7, gW, gV, 0)
	a = m.M
Y:
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	*(*uint8)(unsafe.Add(a, uint32(c)+108)) = uint8(m9)
	uS = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = uS
	g = gU
	goto b
bS:
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if mZ == 1 {
		goto ec
	}
	m0 = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+5)) = uint8(m0)
	gT = v - 13
	if 11 <= uint32(gT) {
		goto ed
	}
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(gT)+uint32(_consts[88]))))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = m1
	g = 0
	goto b
bR:
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if mW == 1 {
		goto ee
	}
	mX = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(mX)
	w = l + 16
	switch v - 9 {
	case 0:
		goto ef
	case 1:
		goto eg
	case 2:
		goto eh
	case 3:
		goto ei
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	if mN == 1 {
		goto ej
	}
	gQ = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+13)) = uint8(gQ)
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if mO == gQ {
		goto ek
	}
	mP = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(mP)
	Fn23813(m, l+16, 2)
	a = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	Fn23810(m, c+136, l+16)
	a = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	Fn23811(m, l+16)
	a = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	Fn23492(m, l+16, 3, 10)
	a = m.M
	gR = 16
	Fn23496(m, c+gR, l+gR)
	a = m.M
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	mU = Fn23502(m, l+16)
	a = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	g = 0
	goto b
bP:
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if mF == 1 {
		goto el
	}
	mG = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(mG)
	Z = l + 16
	switch v - 5 {
	case 0:
		goto em
	case 1:
		goto en
	case 2:
		goto eo
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if mC == 1 {
		goto ep
	}
	mD = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(mD)
	U = l + 16
	switch v {
	case 0:
		goto eq
	case 1:
		goto er
	case 2:
		goto es
	case 3:
		goto et
	case 4:
		goto eu
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
ep:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65811
	g = 0
	goto b
j:
	mE = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = mE
	uN = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = uN
	g = base.B2i32(v&-2 == 2)
	goto b
eq:
	*(*int64)(unsafe.Add(a, uint32(U)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(U))) = 1
	goto j
eu:
	*(*int64)(unsafe.Add(a, uint32(U)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(U))) = 2
	goto j
et:
	*(*int64)(unsafe.Add(a, uint32(U)+4)) = 65539
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	goto j
es:
	*(*int64)(unsafe.Add(a, uint32(U)+4)) = 65537
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	goto j
er:
	*(*int64)(unsafe.Add(a, uint32(U)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(U))) = 1
	goto j
el:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65811
	g = 0
	goto b
y:
	gP = 16
	Fn23496(m, c+gP, l+gP)
	a = m.M
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	mL = Fn23502(m, l+16)
	a = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	g = 0
	goto b
em:
	mJ = 17
	*(*uint8)(unsafe.Add(a, uint32(Z)+10)) = uint8(mJ)
	gO = 0
	*(*uint16)(unsafe.Add(a, uint32(Z)+8)) = uint16(gO)
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = gO
	*(*int32)(unsafe.Add(a, uint32(Z))) = 23905156
	goto y
eo:
	mH = 3
	mI = 11
	*(*uint8)(unsafe.Add(a, uint32(Z)+10)) = uint8(mH)
	*(*uint16)(unsafe.Add(a, uint32(Z)+8)) = uint16(mI)
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = 23905156
	goto y
en:
	Fn23492(m, Z, 3, 10)
	a = m.M
	goto y
ej:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65811
	g = 0
	goto b
ek:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65811
	g = 0
	goto b
ee:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65811
	g = 0
	goto b
n:
	mY = *(*int32)(unsafe.Add(a, uint32(l)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = mY
	uO = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = uO
	uP = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = uP
	uQ = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = uQ
	if v == 9 {
		goto ev
	}
	gS = 3
ew:
	g = gS
	goto b
ef:
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(w))) = 2
	goto n
ei:
	kA = 0
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = kA
	*(*int64)(unsafe.Add(a, uint32(w)+20)) = kA
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = 8
	goto n
eh:
	kz = 0
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = kz
	*(*int64)(unsafe.Add(a, uint32(w)+20)) = kz
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = 8
	goto n
eg:
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	ky = 0
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = ky
	*(*int64)(unsafe.Add(a, uint32(w)+13)) = ky
	goto n
ev:
	gS = 2
	goto ew
ec:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65811
	g = 0
	goto b
ed:
	base.Wasm_trap_unreachable()
	for {
	}
d9:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65811
	g = 0
	goto b
ea:
	m6 = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = m6
	uR = *(*int64)(unsafe.Add(a, uint32(bJ)))
	*(*int64)(unsafe.Add(a, uint32(a7))) = uR
	goto Y
eb:
	m8 = 1
	*(*uint8)(unsafe.Add(a, uint32(a7)+8)) = uint8(m8)
	*(*int32)(unsafe.Add(a, uint32(a7))) = 65810
	goto Y
d7:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65811
	g = 0
	goto b
d8:
	base.Wasm_trap_unreachable()
	for {
	}
d6:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65811
	g = 0
	goto b
d5:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65811
	g = 0
	goto b
d4:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65811
	g = 0
	goto b
dZ:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65811
	g = 0
	goto b
d0:
	g0 = gZ
	goto d1
d2:
	g1 = g0
	goto d3
dY:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65811
	g = 0
	goto b
dX:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65811
	g = 0
	goto b
dW:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65811
	g = 0
	goto b
dU:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65811
	g = 0
	goto b
dV:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65811
	g = 0
	goto b
dT:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65811
	g = 0
	goto b
dR:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65811
	g = 0
	goto b
dS:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65811
	g = 0
	goto b
dQ:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65811
	g = 0
	goto b
dP:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65811
	g = 0
	goto b
dO:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65811
	g = 0
	goto b
ce:
	Q = aG
	aa = aG + 1
	goto R
ca:
	g7 = nM
	goto cb
cc:
	nN = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	if dp&2 != 0 {
		goto ex
	}
	g8 = nN
ey:
	nO = int32(*(*uint16)(unsafe.Add(a, uint32(g6<<1+g8))))
	g9 = nO
	goto cd
ex:
	g8 = bL + 6
	goto ey
ez:
	ah = c + 40
	if Q == 0 {
		goto eA
	}
	if uint32(Q) <= 999 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 65810
	hm = 9
eC:
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = hn
	*(*int32)(unsafe.Add(a, uint32(n))) = hm
	*(*int32)(unsafe.Add(a, uint32(ah)+24)) = hn
	u0 = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = u0
	u1 = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = u1
	u2 = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(ah))) = u2
	goto v
S:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65811
	goto v
ck:
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n7-n8 <= aa+1 {
		goto ez
	}
	goto S
cf:
	aH = Q
	bP = aa
	goto t
cg:
	hb = nU
	goto ch
ci:
	nV = *(*int32)(unsafe.Add(a, uint32(bM)+16))
	if dq&2 != 0 {
		goto eD
	}
	hc = nV
eE:
	nW = int32(*(*uint16)(unsafe.Add(a, uint32(ha<<1+hc))))
	hd = nW
	goto cj
eD:
	hc = bM + 6
	goto eE
cl:
	aH = Q
	bP = aa
	goto t
cn:
	hf = n0
	goto co
cp:
	n1 = *(*int32)(unsafe.Add(a, uint32(bO)+16))
	if ds&2 != 0 {
		goto eF
	}
	hg = n1
eG:
	n2 = int32(*(*uint16)(unsafe.Add(a, uint32(he<<1+hg))))
	hh = n2
	goto cq
eF:
	hg = bO + 6
	goto eG
u:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 65810
	hk = 9
	goto cr
eA:
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	kB = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = kB
	*(*int64)(unsafe.Add(a, uint32(n)+13)) = kB
	n9 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(ah)+24)) = n9
	uX = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = uX
	uY = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = uY
	uZ = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(ah))) = uZ
	goto v
eB:
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 0
	oa = 65535
	*(*uint16)(unsafe.Add(a, uint32(n)+14)) = uint16(oa)
	*(*int32)(unsafe.Add(a, uint32(n)+10)) = -1
	*(*uint16)(unsafe.Add(a, uint32(n)+8)) = uint16(Q)
	hm = 2
	goto eC
P:
	*(*int32)(unsafe.Add(a, uint32(u)+76)) = 1
	*(*int32)(unsafe.Add(a, uint32(u)+72)) = 23916060
	th = 2
	*(*uint16)(unsafe.Add(a, uint32(u)+12)) = uint16(th)
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 24309316
	vz = *(*int64)(unsafe.Add(a, uint32(u)+72))
	*(*int64)(unsafe.Add(a, uint32(u))) = vz
	Fn26754(m, u+8, u)
	a = m.M
	ti = m.ExcPending
	if ti != 0 {
		goto a
	}
	cB = u + 8
	tj = m.G0
	an = tj - 80
	m.G0 = an
	fd = *(*int32)(unsafe.Add(a, uint32(b)))
	jZ = int32(*(*uint16)(unsafe.Add(a, uint32(fd)+4)))
	if jZ&17 != 0 {
		fe = 0
		goto Z
	}
	if jZ&2 != 0 {
		fe = fd + 6
		goto Z
	}
	tk = *(*int32)(unsafe.Add(a, uint32(fd)+16))
	fe = tk
Z:
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(an)+76)) = fe + j0<<1
	A = an + 12
	tl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cC = tl - j0
	tm = 8
	*(*uint16)(unsafe.Add(a, uint32(A)+4)) = uint16(tm)
	*(*int32)(unsafe.Add(a, uint32(A))) = 24309316
	ff = *(*int32)(unsafe.Add(a, uint32(an+76)))
	if ff == 0 {
		goto eH
	}
	if cC < -1 {
		goto aa
	}
	if 1&base.B2i32(cC == -1) != 0 {
		goto aa
	}
	if cC != -1 {
		bl = cC
		fg = 8
		goto eI
	}
	tp = Fn26959(m, ff)
	a = m.M
	tq = int32(*(*uint16)(unsafe.Add(a, uint32(A)+4)))
	bl = tp
	fg = tq
eI:
	if bl <= 1023 {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bl
	j1 = fg | -32
eK:
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = ff
	*(*uint16)(unsafe.Add(a, uint32(A)+4)) = uint16(j1)
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bl + 0
ab:
	tr = *(*int32)(unsafe.Add(a, uint32(an)+76))
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = tr
	j2 = int32(*(*uint16)(unsafe.Add(a, uint32(A)+4)))
	if j2&1 != 0 {
		goto eL
	}
	j3 = 0
	j4 = int32(*(*uint16)(unsafe.Add(a, uint32(cB)+4)))
	if j4&1 != 0 {
		cD = j3
		goto z
	}
	tt = *(*int32)(unsafe.Add(a, uint32(A)+8))
	j5 = base.I32_extend16_s(j2)
	if j5 < 0 {
		goto eM
	}
	fh = j5 >> 5
eN:
	tu = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	fi = base.I32_extend16_s(j4)
	if fi < 0 {
		goto eO
	}
	j6 = fi >> 5
eP:
	if fh != j6 {
		cD = j3
		goto z
	}
	tv = *(*int32)(unsafe.Add(a, uint32(cB)+16))
	if fi&2 != 0 {
		goto eQ
	}
	j7 = tv
eR:
	tw = *(*int32)(unsafe.Add(a, uint32(A)+16))
	tx = int32(*(*uint16)(unsafe.Add(a, uint32(A)+4)))
	if tx&2 != 0 {
		goto eS
	}
	j8 = tw
eT:
	ty = Fn28009(m, j8, j7, fh<<1)
	a = m.M
	cD = base.B2i32(base.B2i32(ty == 0) != 0)
z:
	tz = Fn26714(m, A)
	a = m.M
	tA = m.ExcPending
	if tA != 0 {
		goto a
	}
	m.G0 = an + 80
	tB = Fn26714(m, u+8)
	a = m.M
	tC = m.ExcPending
	if tC != 0 {
		goto a
	}
	if cD&1 != 0 {
		goto eU
	}
	j9 = 0
	tE = *(*int32)(unsafe.Add(a, uint32(d)))
	if j9 < tE {
		ag = j9
		goto e
	}
	goto Q
bn:
	so = m.G0
	e = so - 32
	m.G0 = e
	jC = 0
	sp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jD = sp + jC
	cv = *(*int32)(unsafe.Add(a, uint32(b)))
	sq = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	e6 = int32(*(*int16)(unsafe.Add(a, uint32(cv)+4)))
	if e6 < jC {
		goto eV
	}
	jE = e6 >> 5
eW:
	if uint32(jD) < uint32(jE) {
		goto eX
	}
	jG = 65535
eY:
	if jG != 64 {
		bk = V
		goto o
	}
	st = *(*int32)(unsafe.Add(a, uint32(b)+8))
	su = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if st-su <= 0 {
		z = V
		goto ac
	}
	cw = V
eZ:
	sv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jH = sv + cw
	cx = *(*int32)(unsafe.Add(a, uint32(b)))
	sw = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	e7 = int32(*(*int16)(unsafe.Add(a, uint32(cx)+4)))
	if e7 < 0 {
		goto e0
	}
	jI = e7 >> 5
e1:
	if uint32(jH) < uint32(jI) {
		goto e2
	}
	jK = 65535
e3:
	if jK != 64 {
		z = cw
		goto ac
	}
	e8 = cw + 1
	sz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	sA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e8 < sz-sA {
		cw = e8
		goto eZ
	}
	z = e8
ac:
	sB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	sC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if sB-sC <= z {
		P = z
		goto A
	}
	sD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jL = sD + z
	cy = *(*int32)(unsafe.Add(a, uint32(b)))
	sE = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	e9 = int32(*(*int16)(unsafe.Add(a, uint32(cy)+4)))
	if e9 < 0 {
		goto e4
	}
	jM = e9 >> 5
e5:
	if uint32(jL) < uint32(jM) {
		goto e6
	}
	jO = 65535
e7:
	if jO&65534 == 42 {
		goto e8
	}
	sH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	sI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if sH-sI <= z {
		P = z
		goto A
	}
	cz = z
e9:
	sJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jP = sJ + cz
	cA = *(*int32)(unsafe.Add(a, uint32(b)))
	sK = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	fa = int32(*(*int16)(unsafe.Add(a, uint32(cA)+4)))
	if fa < 0 {
		goto fa
	}
	jQ = fa >> 5
fb:
	if uint32(jP) < uint32(jQ) {
		goto fc
	}
	jS = 65535
fd:
	if jS != 35 {
		P = cz
		goto A
	}
	fb = cz + 1
	sN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	sO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if fb < sN-sO {
		cz = fb
		goto e9
	}
	P = fb
A:
	q = c + 40
	sP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	sQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if sP-sQ <= P {
		goto fe
	}
	sR = *(*int32)(unsafe.Add(a, uint32(b)))
	sS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sT = Fn26731(m, sR, sS+P)
	a = m.M
	if sT != 114 {
		goto ff
	}
	jT = 0
fg:
	sZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if P+1 < sZ-s0 {
		goto fh
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if s1 == 9 {
		goto fi
	}
	if z <= 0 {
		goto B
	}
	if P < z {
		goto B
	}
	if 999 < P {
		goto B
	}
	jU = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = jU
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(jU)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = jT
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(P)
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(e))) = 4
	s2 = int32(*(*uint16)(unsafe.Add(a, uint32(q)+21)))
	*(*uint16)(unsafe.Add(a, uint32(e)+21)) = uint16(s2)
	s3 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+23)))
	*(*uint8)(unsafe.Add(a, uint32(e)+23)) = uint8(s3)
	s4 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s4
ad:
	s5 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = s5
	vi = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = vi
	vj = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = vj
	vk = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(q))) = vk
	bk = 1
o:
	m.G0 = e + 32
	if bk != 0 {
		ag = 3
		goto e
	}
	jY = 0
	tg = *(*int32)(unsafe.Add(a, uint32(d)))
	if jY < tg {
		ag = jY
		goto e
	}
	goto P
bm:
	iA = 1
	rs = m.G0
	bg = rs - 16
	m.G0 = bg
	iB = 0
	rt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iC = rt + iB
	ci = *(*int32)(unsafe.Add(a, uint32(b)))
	ru = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	et = int32(*(*int16)(unsafe.Add(a, uint32(ci)+4)))
	if et < iB {
		goto fj
	}
	iD = et >> 5
fk:
	if uint32(iC) < uint32(iD) {
		goto fl
	}
	iF = 65535
fm:
	if iF&65534 != 42 {
		ex = V
		goto ae
	}
	rx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ry = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if rx-ry < 2 {
		ck = V
		ew = 1
		goto af
	}
	aQ = V
fn:
	eu = aQ + 1
	rz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iG = rz + eu
	cj = *(*int32)(unsafe.Add(a, uint32(b)))
	rA = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	ev = int32(*(*int16)(unsafe.Add(a, uint32(cj)+4)))
	if ev < 0 {
		goto fo
	}
	iH = ev >> 5
fp:
	if uint32(iG) < uint32(iH) {
		goto fq
	}
	iJ = 65535
fr:
	if iJ != 101 {
		goto fs
	}
	rD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	rE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aQ+2 < rD-rE {
		aQ = eu
		goto fn
	}
	ck = eu
	ew = aQ + 2
af:
	rF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	rG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ew < rF-rG {
		ex = V
		goto ae
	}
	iK = 4
	cl = bg + iK
	iL = c + iK
	if uint32(ck-1) <= 998 {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = 65810
	*(*int32)(unsafe.Add(a, uint32(cl))) = 3
fu:
	rH = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = rH
	vb = *(*int64)(unsafe.Add(a, uint32(bg)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = vb
	ex = 1
ae:
	m.G0 = bg + 16
	if ex != 0 {
		ag = iA
		goto e
	}
	rI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < rI {
		goto c
	}
	cm = 0
	rJ = m.G0
	s = rJ - 96
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+92)) = -1
	*(*int32)(unsafe.Add(a, uint32(s)+80)) = cm
	ey = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = ey
	*(*int32)(unsafe.Add(a, uint32(s)+84)) = ey
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ey
	rK = m.G0
	aR = rK - 16
	m.G0 = aR
	ez = *(*int32)(unsafe.Add(a, uint32(b)))
	iM = int32(*(*uint16)(unsafe.Add(a, uint32(ez)+4)))
	if iM&17 != 0 {
		eA = cm
		goto ag
	}
	if iM&2 != 0 {
		eA = ez + 6
		goto ag
	}
	rL = *(*int32)(unsafe.Add(a, uint32(ez)+16))
	eA = rL
ag:
	iN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = eA + iN<<1
	rM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	rN = Fn26703(m, s+12, 0, aR+12, rM-iN)
	a = m.M
	rO = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = rO
	m.G0 = aR + 16
	iO = int32(*(*uint16)(unsafe.Add(a, uint32(s)+16)))
	if iO&17 != 0 {
		eB = 0
		goto ah
	}
	if iO&2 != 0 {
		eB = s + 18
		goto ah
	}
	rP = *(*int32)(unsafe.Add(a, uint32(s)+28))
	eB = rP
ah:
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = eB
	y = s + 80
	rQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	rR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eC = rQ - rR
	iP = *(*int32)(unsafe.Add(a, uint32(s+76)))
	if eC < 0 {
		goto fv
	}
	if eC != 0 {
		goto ai
	}
fw:
	iQ = 0
	iR = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if iR == iQ {
		az = iQ
		goto g
	}
	iS = 1
	rT = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if 0 <= rT {
		af = iS
		goto d
	}
	iT = int32(*(*uint16)(unsafe.Add(a, uint32(iR))))
	if uint32(iT) < 64 {
		af = iS
		goto d
	}
	az = int32(uint32(iT)>>15) ^ 3
g:
	sb = *(*int32)(unsafe.Add(a, uint32(s)+76))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = sb
	sc = Fn26714(m, s+12)
	a = m.M
	sd = m.ExcPending
	if sd != 0 {
		goto a
	}
	if uint32(az-4) < 4294967294 {
		e5 = cm
		goto aj
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)+88))
	ct = int32(*(*int16)(unsafe.Add(a, uint32(aA))))
	e4 = ct & 65535
	if ct < 0 {
		goto fx
	}
	if uint32(ct) <= 16447 {
		goto fy
	}
	if uint32(ct) <= 32703 {
		goto fz
	}
	si = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+4)))
	sj = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+2)))
	aV = si | sj<<16
k:
	jz = aV - 38
	if 8 < uint32(jz) {
		e5 = cm
		goto aj
	}
	jA = s + 12
	*(*int32)(unsafe.Add(a, uint32(jA))) = 0
	vc = int64(*(*uint32)(unsafe.Add(a, uint32(c+4)+4)))
	*(*int64)(unsafe.Add(a, uint32(jA)+4)) = vc | base.I64_extend_i32_u(jz)<<32
	sk = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = sk
	vd = *(*int64)(unsafe.Add(a, uint32(s)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = vd
	e5 = 1
aj:
	sl = Fn23438(m, s+80)
	a = m.M
	sm = m.ExcPending
	if sm != 0 {
		goto a
	}
	m.G0 = s + 96
	if e5 != 0 {
		ag = iA
		goto e
	}
	jB = 0
	sn = *(*int32)(unsafe.Add(a, uint32(d)))
	if sn <= jB {
		goto Q
	}
	ag = jB
	goto e
bw:
	qO = m.G0
	k = qO - 224
	m.G0 = k
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(k)+220)) = cg
	*(*int32)(unsafe.Add(a, uint32(k)+172)) = 40
	*(*uint16)(unsafe.Add(a, uint32(k)+176)) = uint16(cg)
	*(*int32)(unsafe.Add(a, uint32(k)+168)) = k + 177
	*(*int32)(unsafe.Add(a, uint32(k)+164)) = cg
	qP = m.G0
	aP = qP - 16
	m.G0 = aP
	em = *(*int32)(unsafe.Add(a, uint32(b)))
	iu = int32(*(*uint16)(unsafe.Add(a, uint32(em)+4)))
	if iu&17 != 0 {
		en = cg
		goto ak
	}
	if iu&2 != 0 {
		en = em + 6
		goto ak
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(em)+16))
	en = qQ
ak:
	iv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = en + iv<<1
	qR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	qS = Fn26703(m, k+32, 0, aP+12, qR-iv)
	a = m.M
	qT = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = qT
	m.G0 = aP + 16
	iw = int32(*(*uint16)(unsafe.Add(a, uint32(k)+36)))
	if iw&17 != 0 {
		eo = 0
		goto al
	}
	if iw&2 != 0 {
		eo = k + 38
		goto al
	}
	qU = *(*int32)(unsafe.Add(a, uint32(k)+48))
	eo = qU
al:
	*(*int32)(unsafe.Add(a, uint32(k)+96)) = eo
	O = k + 100
	qV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	qW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ch = qV - qW
	qX = 8
	*(*uint16)(unsafe.Add(a, uint32(O)+4)) = uint16(qX)
	*(*int32)(unsafe.Add(a, uint32(O))) = 24309316
	ep = *(*int32)(unsafe.Add(a, uint32(k+96)))
	if ep == 0 {
		goto fA
	}
	if ch < -1 {
		goto am
	}
	if 1&base.B2i32(ch == -1) != 0 {
		goto am
	}
	if ch != -1 {
		be = ch
		eq = 8
		goto fB
	}
	q0 = Fn26959(m, ep)
	a = m.M
	q1 = int32(*(*uint16)(unsafe.Add(a, uint32(O)+4)))
	be = q0
	eq = q1
fB:
	if be <= 1023 {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = be
	ix = eq | -32
fD:
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = ep
	*(*uint16)(unsafe.Add(a, uint32(O)+4)) = uint16(ix)
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = be + 0
an:
	q2 = Fn25470(m, k+168, O, k+164)
	a = m.M
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	q4 = Fn26714(m, O)
	a = m.M
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(k)+96))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = q6
	q7 = Fn26714(m, k+32)
	a = m.M
	q8 = m.ExcPending
	if q8 != 0 {
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(k)+164))
	if er == 26 {
		iy = 65811
		goto ao
	}
	if 0 < er {
		iy = er
		goto ao
	}
	G = Fn25472(m, 88)
	a = m.M
	q9 = m.ExcPending
	if q9 != 0 {
		goto a
	}
	if G == 0 {
		goto fE
	}
	es = 0
	*(*uint8)(unsafe.Add(a, uint32(G)+8)) = uint8(es)
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(G))) = G + 12
	bf = G + 60
	*(*uint8)(unsafe.Add(a, uint32(bf)+24)) = uint8(es)
	*(*int64)(unsafe.Add(a, uint32(bf)+16)) = 8927
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = 11884901889
	*(*int64)(unsafe.Add(a, uint32(bf))) = 4294967291705032713
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(G)+76)) = es
	rb = *(*int32)(unsafe.Add(a, uint32(d)))
	if rb <= 0 {
		goto fF
	}
fG:
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if ri != 0 {
		goto fH
	}
fI:
	Fn24939(m, G)
	a = m.M
	rl = m.ExcPending
	if rl != 0 {
		goto a
	}
p:
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(k)+176)))
	if rp != 0 {
		goto fJ
	}
fK:
	m.G0 = k + 224
	goto c
bv:
	qm = m.G0
	p = qm - 208
	m.G0 = p
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(p)+204)) = ce
	*(*int32)(unsafe.Add(a, uint32(p)+156)) = 40
	*(*uint16)(unsafe.Add(a, uint32(p)+160)) = uint16(ce)
	*(*int32)(unsafe.Add(a, uint32(p)+152)) = p + 161
	*(*int32)(unsafe.Add(a, uint32(p)+148)) = ce
	in = 16
	qn = m.G0
	aO = qn - in
	m.G0 = aO
	eg = *(*int32)(unsafe.Add(a, uint32(b)))
	io = int32(*(*uint16)(unsafe.Add(a, uint32(eg)+4)))
	if io&17 != 0 {
		eh = ce
		goto ap
	}
	if io&2 != 0 {
		eh = eg + 6
		goto ap
	}
	qo = *(*int32)(unsafe.Add(a, uint32(eg)+16))
	eh = qo
ap:
	ip = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = eh + ip<<1
	qp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	qq = Fn26703(m, p+in, 0, aO+12, qp-ip)
	a = m.M
	qr = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = qr
	m.G0 = aO + 16
	iq = int32(*(*uint16)(unsafe.Add(a, uint32(p)+20)))
	if iq&17 != 0 {
		ei = 0
		goto aq
	}
	if iq&2 != 0 {
		ei = p + 22
		goto aq
	}
	qs = *(*int32)(unsafe.Add(a, uint32(p)+32))
	ei = qs
aq:
	*(*int32)(unsafe.Add(a, uint32(p)+80)) = ei
	N = p + 84
	qt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	qu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cf = qt - qu
	qv = 8
	*(*uint16)(unsafe.Add(a, uint32(N)+4)) = uint16(qv)
	*(*int32)(unsafe.Add(a, uint32(N))) = 24309316
	ej = *(*int32)(unsafe.Add(a, uint32(p+80)))
	if ej == 0 {
		goto fL
	}
	if cf < -1 {
		goto ar
	}
	if 1&base.B2i32(cf == -1) != 0 {
		goto ar
	}
	if cf != -1 {
		bd = cf
		ek = 8
		goto fM
	}
	qy = Fn26959(m, ej)
	a = m.M
	qz = int32(*(*uint16)(unsafe.Add(a, uint32(N)+4)))
	bd = qy
	ek = qz
fM:
	if bd <= 1023 {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = bd
	ir = ek | -32
fO:
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = ej
	*(*uint16)(unsafe.Add(a, uint32(N)+4)) = uint16(ir)
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bd + 0
as:
	qA = Fn25470(m, p+152, N, p+148)
	a = m.M
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	qC = Fn26714(m, N)
	a = m.M
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	qE = *(*int32)(unsafe.Add(a, uint32(p)+80))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = qE
	qF = Fn26714(m, p+16)
	a = m.M
	qG = m.ExcPending
	if qG != 0 {
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(p)+148))
	if el == 26 {
		it = 65811
		goto at
	}
	if 0 < el {
		it = el
		goto at
	}
	qH = *(*int32)(unsafe.Add(a, uint32(p)+152))
	is = Fn24111(m, qH, d)
	a = m.M
	qI = m.ExcPending
	if qI != 0 {
		goto a
	}
	if is != 0 {
		goto fP
	}
fQ:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65811
au:
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(p)+160)))
	if qL != 0 {
		goto fR
	}
fS:
	m.G0 = p + 208
	goto c
bu:
	pG = m.G0
	X = pG - 32
	m.G0 = X
	d2 = 0
	pH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h1 = pH + d2
	b3 = *(*int32)(unsafe.Add(a, uint32(b)))
	pI = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	d3 = int32(*(*int16)(unsafe.Add(a, uint32(b3)+4)))
	if d3 < d2 {
		goto fT
	}
	h2 = d3 >> 5
fU:
	if uint32(h1) < uint32(h2) {
		goto fV
	}
	h4 = 65535
fW:
	ba = h4 & 65534
	bb = base.B2i32(ba == 42)
	if ba == 42 {
		goto fX
	}
	b4 = d2
fY:
	d4 = base.B2i32(ba != 42)
	pL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	pM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if pL-pM <= bb {
		ad = bb
		b8 = b4
		b9 = d4
		goto C
	}
	if ba == 42 {
		ad = bb
		b8 = b4
		b9 = d4
		goto C
	}
	pN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h5 = pN + bb
	b5 = *(*int32)(unsafe.Add(a, uint32(b)))
	pO = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	d5 = int32(*(*int16)(unsafe.Add(a, uint32(b5)+4)))
	if d5 < 0 {
		goto fZ
	}
	h6 = d5 >> 5
f0:
	if uint32(h5) < uint32(h6) {
		goto f1
	}
	h8 = 65535
f2:
	if h8 != 35 {
		ad = bb
		b8 = b4
		b9 = d4
		goto C
	}
	d6 = 1
	if ba == 42 {
		goto f3
	}
	bc = d6
f4:
	pR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	pS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if pR-pS <= bc {
		d9 = bc
		ea = d6
		goto av
	}
	b6 = d6
f5:
	h9 = bc + b6
	pT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ia = pT + (h9 - 1)
	b7 = *(*int32)(unsafe.Add(a, uint32(b)))
	pU = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	d7 = int32(*(*int16)(unsafe.Add(a, uint32(b7)+4)))
	if d7 < 0 {
		goto f6
	}
	ib = d7 >> 5
f7:
	if uint32(ia) < uint32(ib) {
		goto f8
	}
	id = 65535
f9:
	if id != 35 {
		goto ga
	}
	ie = 1
	d8 = b6 + ie
	ig = bc + d8
	pX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	pY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ig-ie < pX-pY {
		b6 = d8
		goto f5
	}
	d9 = ig - 1
	ea = d8
av:
	ad = d9
	b8 = ea
	b9 = 1
C:
	pZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if pZ-p0 <= ad {
		goto gb
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if p1-p2 <= ad {
		goto gc
	}
	ca = V
gd:
	ih = ad + ca
	p3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ii = p3 + ih
	cb = *(*int32)(unsafe.Add(a, uint32(b)))
	p4 = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	eb = int32(*(*int16)(unsafe.Add(a, uint32(cb)+4)))
	if eb < 0 {
		goto ge
	}
	ij = eb >> 5
gf:
	if uint32(ii) < uint32(ij) {
		goto gg
	}
	il = 65535
gh:
	if il != 48 {
		cc = ih
		ak = ca
		goto D
	}
	ec = ca + 1
	im = ad + ec
	p7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if im < p7-p8 {
		ca = ec
		goto gd
	}
	cc = im
	ak = ec
D:
	p9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	qa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cc < p9-qa {
		goto gi
	}
	if b9 != 0 {
		goto gj
	}
	aM = -1
gk:
	if aM == -1 {
		goto gl
	}
	ee = X + 8
	if uint32(ak) <= 999 {
		goto gm
	}
	qf = 1
	*(*uint8)(unsafe.Add(a, uint32(ee)+8)) = uint8(qf)
	*(*int32)(unsafe.Add(a, uint32(ee))) = 65810
gn:
	aN = X + 20
	cd = X + 8
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+8)))
	if qg == 1 {
		goto gp
	}
	ef = int32(*(*int16)(unsafe.Add(a, uint32(cd))))
	if 999 < uint32(aM) {
		goto aw
	}
	if aM < ef {
		goto aw
	}
	qi = Fn23706(m, aN, ef, aM, 0)
	a = m.M
E:
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(X)+28)))
	*(*uint8)(unsafe.Add(a, uint32(c)+108)) = uint8(ql)
	u7 = *(*int64)(unsafe.Add(a, uint32(X)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = u7
ax:
	m.G0 = X + 32
	goto c
bo:
	Fn23890(m, b, c+40, d)
	a = m.M
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	ag = 3
	goto e
bs:
	pa = m.G0
	o = pa - 224
	m.G0 = o
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(o)+220)) = bS
	*(*int32)(unsafe.Add(a, uint32(o)+172)) = 40
	*(*uint16)(unsafe.Add(a, uint32(o)+176)) = uint16(bS)
	*(*int32)(unsafe.Add(a, uint32(o)+168)) = o + 177
	*(*int32)(unsafe.Add(a, uint32(o)+164)) = bS
	pb = m.G0
	aK = pb - 16
	m.G0 = aK
	dE = *(*int32)(unsafe.Add(a, uint32(b)))
	hA = int32(*(*uint16)(unsafe.Add(a, uint32(dE)+4)))
	if hA&17 != 0 {
		dF = bS
		goto ay
	}
	if hA&2 != 0 {
		dF = dE + 6
		goto ay
	}
	pc = *(*int32)(unsafe.Add(a, uint32(dE)+16))
	dF = pc
ay:
	hB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = dF + hB<<1
	pd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	pe = Fn26703(m, o+32, 0, aK+12, pd-hB)
	a = m.M
	pf = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = pf
	m.G0 = aK + 16
	hC = int32(*(*uint16)(unsafe.Add(a, uint32(o)+36)))
	if hC&17 != 0 {
		dG = 0
		goto az
	}
	if hC&2 != 0 {
		dG = o + 38
		goto az
	}
	pg = *(*int32)(unsafe.Add(a, uint32(o)+48))
	dG = pg
az:
	*(*int32)(unsafe.Add(a, uint32(o)+96)) = dG
	K = o + 100
	ph = *(*int32)(unsafe.Add(a, uint32(b)+8))
	pi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bT = ph - pi
	pj = 8
	*(*uint16)(unsafe.Add(a, uint32(K)+4)) = uint16(pj)
	*(*int32)(unsafe.Add(a, uint32(K))) = 24309316
	dH = *(*int32)(unsafe.Add(a, uint32(o+96)))
	if dH == 0 {
		goto gq
	}
	if bT < -1 {
		goto aA
	}
	if 1&base.B2i32(bT == -1) != 0 {
		goto aA
	}
	if bT != -1 {
		a9 = bT
		dI = 8
		goto gr
	}
	pm = Fn26959(m, dH)
	a = m.M
	pn = int32(*(*uint16)(unsafe.Add(a, uint32(K)+4)))
	a9 = pm
	dI = pn
gr:
	if a9 <= 1023 {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = a9
	hD = dI | -32
gt:
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = dH
	*(*uint16)(unsafe.Add(a, uint32(K)+4)) = uint16(hD)
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = a9 + 0
aB:
	po = Fn25470(m, o+168, K, o+164)
	a = m.M
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	pq = Fn26714(m, K)
	a = m.M
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
	ps = *(*int32)(unsafe.Add(a, uint32(o)+96))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ps
	pt = Fn26714(m, o+32)
	a = m.M
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(o)+164))
	if dJ == 26 {
		h0 = 65811
		goto aC
	}
	if 0 < dJ {
		h0 = dJ
		goto aC
	}
	pv = *(*int32)(unsafe.Add(a, uint32(o)+220))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = pv
	pw = *(*int32)(unsafe.Add(a, uint32(o)+168))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = pw
	u4 = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = u4
	hE = o + 8
	av = c + 148
	hF = *(*int32)(unsafe.Add(a, uint32(av)))
	if hF != 0 {
		goto gu
	}
gv:
	hG = *(*int32)(unsafe.Add(a, uint32(hE)+4))
	*(*uint16)(unsafe.Add(a, uint32(av)+4)) = uint16(hG)
	F = Fn25472(m, base.I32_extend16_s(hG)+1)
	a = m.M
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = F
	if F == 0 {
		goto gw
	}
	L = int32(*(*int16)(unsafe.Add(a, uint32(av)+4)))
	if 0 < L {
		goto gx
	}
gy:
	pB = 0
	*(*uint8)(unsafe.Add(a, uint32(L+F))) = uint8(pB)
aD:
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(o)+176)))
	if pC != 0 {
		goto gz
	}
gA:
	m.G0 = o + 224
	goto c
br:
	oF = m.G0
	i = oF - 224
	m.G0 = i
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(i)+220)) = bQ
	*(*int32)(unsafe.Add(a, uint32(i)+172)) = 40
	*(*uint16)(unsafe.Add(a, uint32(i)+176)) = uint16(bQ)
	*(*int32)(unsafe.Add(a, uint32(i)+168)) = i + 177
	*(*int32)(unsafe.Add(a, uint32(i)+164)) = bQ
	oG = m.G0
	aJ = oG - 16
	m.G0 = aJ
	dy = *(*int32)(unsafe.Add(a, uint32(b)))
	hv = int32(*(*uint16)(unsafe.Add(a, uint32(dy)+4)))
	if hv&17 != 0 {
		dz = bQ
		goto aE
	}
	if hv&2 != 0 {
		dz = dy + 6
		goto aE
	}
	oH = *(*int32)(unsafe.Add(a, uint32(dy)+16))
	dz = oH
aE:
	hw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = dz + hw<<1
	oI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	oJ = Fn26703(m, i+32, 0, aJ+12, oI-hw)
	a = m.M
	oK = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = oK
	m.G0 = aJ + 16
	hx = int32(*(*uint16)(unsafe.Add(a, uint32(i)+36)))
	if hx&17 != 0 {
		dA = 0
		goto aF
	}
	if hx&2 != 0 {
		dA = i + 38
		goto aF
	}
	oL = *(*int32)(unsafe.Add(a, uint32(i)+48))
	dA = oL
aF:
	*(*int32)(unsafe.Add(a, uint32(i)+96)) = dA
	J = i + 100
	oM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	oN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bR = oM - oN
	oO = 8
	*(*uint16)(unsafe.Add(a, uint32(J)+4)) = uint16(oO)
	*(*int32)(unsafe.Add(a, uint32(J))) = 24309316
	dB = *(*int32)(unsafe.Add(a, uint32(i+96)))
	if dB == 0 {
		goto gB
	}
	if bR < -1 {
		goto aG
	}
	if 1&base.B2i32(bR == -1) != 0 {
		goto aG
	}
	if bR != -1 {
		a8 = bR
		dC = 8
		goto gC
	}
	oR = Fn26959(m, dB)
	a = m.M
	oS = int32(*(*uint16)(unsafe.Add(a, uint32(J)+4)))
	a8 = oR
	dC = oS
gC:
	if a8 <= 1023 {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = a8
	hy = dC | -32
gE:
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = dB
	*(*uint16)(unsafe.Add(a, uint32(J)+4)) = uint16(hy)
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = a8 + 0
aH:
	oT = Fn25470(m, i+168, J, i+164)
	a = m.M
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	oV = Fn26714(m, J)
	a = m.M
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	oX = *(*int32)(unsafe.Add(a, uint32(i)+96))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = oX
	oY = Fn26714(m, i+32)
	a = m.M
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(i)+164))
	if dD == 26 {
		hz = 65811
		goto aI
	}
	if 0 < dD {
		hz = dD
		goto aI
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(i)+220))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = o0
	o1 = *(*int32)(unsafe.Add(a, uint32(i)+168))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = o1
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 23951088
	u3 = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = u3
	Fn23681(m, i+100, i+8, i+36)
	a = m.M
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	Fn23496(m, c+16, i+100)
	a = m.M
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	o4 = Fn23502(m, i+100)
	a = m.M
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if 0 < o6 {
		goto gF
	}
aJ:
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+176)))
	if o7 != 0 {
		goto gG
	}
gH:
	m.G0 = i + 224
	goto c
bq:
	dx = c + 16
	ht = Fn23493(m, u+8, dx)
	a = m.M
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	Fn23915(m, b, c, d)
	a = m.M
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	hu = 0
	oy = *(*int32)(unsafe.Add(a, uint32(d)))
	if oy <= hu {
		goto gI
	}
gJ:
	oD = Fn23502(m, ht)
	a = m.M
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	ag = hu
	goto e
bp:
	Fn23915(m, b, c, d)
	a = m.M
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	goto c
bt:
	od = m.G0
	x = od - 80
	m.G0 = x
	oe = *(*int32)(unsafe.Add(a, uint32(b)+8))
	of = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if oe-of != 3 {
		goto gK
	}
	ho = 16
	og = m.G0
	aI = og - ho
	m.G0 = aI
	du = *(*int32)(unsafe.Add(a, uint32(b)))
	hp = int32(*(*uint16)(unsafe.Add(a, uint32(du)+4)))
	if hp&17 != 0 {
		dv = 0
		goto aK
	}
	if hp&2 != 0 {
		dv = du + 6
		goto aK
	}
	oh = *(*int32)(unsafe.Add(a, uint32(du)+16))
	dv = oh
aK:
	hq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = dv + hq<<1
	oi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	oj = Fn26703(m, x+ho, 0, aI+12, oi-hq)
	a = m.M
	ok = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = ok
	m.G0 = aI + 16
	hr = int32(*(*uint16)(unsafe.Add(a, uint32(x)+20)))
	if hr&17 != 0 {
		dw = 0
		goto aL
	}
	if hr&2 != 0 {
		dw = x + 22
		goto aL
	}
	ol = *(*int32)(unsafe.Add(a, uint32(x)+32))
	dw = ol
aL:
	om = Fn26714(m, x+16)
	a = m.M
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = dw
	hs = Fn23032(m, x+16, x+8, x+12)
	a = m.M
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	op = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = op
	oq = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if 0 < oq {
		goto gL
	}
	or = Fn23494(m, c+16, hs)
	a = m.M
	os = m.ExcPending
	if os != 0 {
		goto a
	}
gM:
	ot = Fn23502(m, hs)
	a = m.M
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
gN:
	m.G0 = x + 80
	goto c
gK:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65811
	goto gN
gL:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65811
	goto gM
gI:
	oz = Fn23494(m, c+28, dx)
	a = m.M
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
	oB = Fn23494(m, dx, ht)
	a = m.M
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	goto gJ
gB:
	oP = 2
	*(*uint16)(unsafe.Add(a, uint32(J)+4)) = uint16(oP)
	goto aH
aG:
	oQ = 1
	*(*uint16)(unsafe.Add(a, uint32(J)+4)) = uint16(oQ)
	*(*int64)(unsafe.Add(a, uint32(J)+12)) = 0
	goto aH
gD:
	hy = dC&31 | a8<<5
	goto gE
aI:
	*(*int32)(unsafe.Add(a, uint32(d))) = hz
	goto aJ
gF:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65811
	goto aJ
gG:
	o8 = *(*int32)(unsafe.Add(a, uint32(i)+168))
	Fn25474(m, o8)
	a = m.M
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	goto gH
gq:
	pk = 2
	*(*uint16)(unsafe.Add(a, uint32(K)+4)) = uint16(pk)
	goto aB
aA:
	pl = 1
	*(*uint16)(unsafe.Add(a, uint32(K)+4)) = uint16(pl)
	*(*int64)(unsafe.Add(a, uint32(K)+12)) = 0
	goto aB
gs:
	hD = dI&31 | a9<<5
	goto gt
aC:
	*(*int32)(unsafe.Add(a, uint32(d))) = h0
	goto aD
gu:
	Fn25474(m, hF)
	a = m.M
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	goto gv
gw:
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = 7
	pz = 0
	*(*uint16)(unsafe.Add(a, uint32(av)+4)) = uint16(pz)
	goto aD
gx:
	W = *(*int32)(unsafe.Add(a, uint32(hE)))
	if (F^W)&3 != 0 {
		goto gO
	}
	hH = 0
	hI = base.B2i32(L != hH)
	if W&3 == hH {
		goto gP
	}
	if L == 0 {
		goto gQ
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(hJ)
	if hJ == 0 {
		goto gR
	}
	dK = 1
	dL = F + dK
	bU = L - dK
	hK = 0
	dM = W + dK
	if dM&3 == hK {
		goto aM
	}
	if bU == 0 {
		goto aM
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	*(*uint8)(unsafe.Add(a, uint32(dL))) = uint8(hL)
	if hL == 0 {
		aj = bU
		aw = dL
		goto h
	}
	dN = 2
	dO = F + dN
	bV = L - dN
	hM = 0
	dP = W + dN
	if dP&3 == hM {
		goto aN
	}
	if bV == 0 {
		goto aN
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	*(*uint8)(unsafe.Add(a, uint32(dO))) = uint8(hN)
	if hN == 0 {
		aj = bV
		aw = dO
		goto h
	}
	bW = 3
	dQ = F + bW
	bX = L - bW
	hO = 0
	dR = W + bW
	if dR&bW == hO {
		goto aO
	}
	if bX == 0 {
		goto aO
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	*(*uint8)(unsafe.Add(a, uint32(dQ))) = uint8(hP)
	if hP == 0 {
		aj = bX
		aw = dQ
		goto h
	}
	dS = 4
	hQ = L - dS
	ab = hQ
	ac = F + dS
	ai = W + dS
	aL = base.B2i32(hQ != 0)
l:
	if aL == 0 {
		d1 = ac
		goto aP
	}
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if pA == 0 {
		goto gS
	}
	if uint32(ab) < 4 {
		b0 = ab
		b1 = ac
		dX = ai
		goto aQ
	}
	dT = ab
	bY = ac
	bZ = ai
gT:
	dU = *(*int32)(unsafe.Add(a, uint32(bZ)))
	hR = -2139062144
	if (16843008-dU|dU)&hR != hR {
		hU = dT
		hV = bY
		hW = bZ
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = dU
	dV = 4
	hS = bY + dV
	hT = bZ + dV
	dW = dT - dV
	if 3 < uint32(dW) {
		dT = dW
		bY = hS
		bZ = hT
		goto gT
	}
	b0 = dW
	b1 = hS
	dX = hT
aQ:
	if b0 == 0 {
		d1 = b1
		goto aP
	}
	hU = b0
	hV = b1
	hW = dX
gU:
	dY = hU
	b2 = hV
	dZ = hW
gV:
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(hX)
	if hX == 0 {
		goto gW
	}
	d0 = 1
	hY = b2 + d0
	hZ = dY - d0
	if hZ != 0 {
		dY = hZ
		b2 = hY
		dZ = dZ + d0
		goto gV
	}
	d1 = hY
aP:
	aj = 0
	aw = d1
h:
	if aj != 0 {
		goto gX
	}
gY:
	goto gy
gO:
	b0 = L
	b1 = F
	dX = W
	goto aQ
gP:
	ab = L
	ac = F
	ai = W
	aL = hI
	goto l
gQ:
	ab = L
	ac = F
	ai = W
	aL = hI
	goto l
gR:
	aj = L
	aw = F
	goto h
aM:
	ab = bU
	ac = dL
	ai = dM
	aL = base.B2i32(bU != hK)
	goto l
aN:
	ab = bV
	ac = dO
	ai = dP
	aL = base.B2i32(bV != hM)
	goto l
aO:
	ab = bX
	ac = dQ
	ai = dR
	aL = base.B2i32(bX != hO)
	goto l
gS:
	aj = ab
	aw = ac
	goto h
gW:
	aj = dY
	aw = b2
	goto h
gX:
	base.MemoryFill(m, aw, int32(0), aj)
	goto gY
gz:
	pD = *(*int32)(unsafe.Add(a, uint32(o)+168))
	Fn25474(m, pD)
	a = m.M
	pE = m.ExcPending
	if pE != 0 {
		goto a
	}
	goto gA
fT:
	h2 = pI
	goto fU
fV:
	pJ = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	if d3&2 != 0 {
		goto gZ
	}
	h3 = pJ
g0:
	pK = int32(*(*uint16)(unsafe.Add(a, uint32(h1<<1+h3))))
	h4 = pK
	goto fW
gZ:
	h3 = b3 + 6
	goto g0
fX:
	b4 = -1
	goto fY
fZ:
	h6 = pO
	goto f0
f1:
	pP = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	if d5&2 != 0 {
		goto g1
	}
	h7 = pP
g2:
	pQ = int32(*(*uint16)(unsafe.Add(a, uint32(h5<<1+h7))))
	h8 = pQ
	goto f2
g1:
	h7 = b5 + 6
	goto g2
f3:
	bc = 2
	goto f4
ga:
	d9 = h9 - 1
	ea = b6
	goto av
f6:
	ib = pU
	goto f7
f8:
	pV = *(*int32)(unsafe.Add(a, uint32(b7)+16))
	if d7&2 != 0 {
		goto g3
	}
	ic = pV
g4:
	pW = int32(*(*uint16)(unsafe.Add(a, uint32(ia<<1+ic))))
	id = pW
	goto f9
g3:
	ic = b7 + 6
	goto g4
gb:
	cc = ad
	ak = V
	goto D
gc:
	cc = ad
	ak = V
	goto D
ge:
	ij = p4
	goto gf
gg:
	p5 = *(*int32)(unsafe.Add(a, uint32(cb)+16))
	if eb&2 != 0 {
		goto g5
	}
	ik = p5
g6:
	p6 = int32(*(*uint16)(unsafe.Add(a, uint32(ii<<1+ik))))
	il = p6
	goto gh
g5:
	ik = cb + 6
	goto g6
gi:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65811
	goto ax
gj:
	aM = b8 + ak
	goto gk
gl:
	ed = X + 20
	if uint32(ak) <= 999 {
		goto g7
	}
	qc = 1
	*(*uint8)(unsafe.Add(a, uint32(ed)+8)) = uint8(qc)
	*(*int32)(unsafe.Add(a, uint32(ed))) = 65810
g8:
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(X)+28)))
	*(*uint8)(unsafe.Add(a, uint32(c)+108)) = uint8(qd)
	u5 = *(*int64)(unsafe.Add(a, uint32(X)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = u5
	goto ax
g7:
	qb = Fn23706(m, ed, ak, -1, 0)
	a = m.M
	goto g8
gm:
	qe = Fn23706(m, ee, ak, -1, 0)
	a = m.M
	goto gn
gp:
	qh = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = qh
	u6 = *(*int64)(unsafe.Add(a, uint32(cd)))
	*(*int64)(unsafe.Add(a, uint32(aN))) = u6
	goto E
aw:
	if aM != -1 {
		qk = 1
		*(*uint8)(unsafe.Add(a, uint32(aN)+8)) = uint8(qk)
		*(*int32)(unsafe.Add(a, uint32(aN))) = 65810
		goto E
	}
	qj = Fn23706(m, aN, ef, -1, 0)
	a = m.M
	goto E
fL:
	qw = 2
	*(*uint16)(unsafe.Add(a, uint32(N)+4)) = uint16(qw)
	goto as
ar:
	qx = 1
	*(*uint16)(unsafe.Add(a, uint32(N)+4)) = uint16(qx)
	*(*int64)(unsafe.Add(a, uint32(N)+12)) = 0
	goto as
fN:
	ir = ek&31 | bd<<5
	goto fO
at:
	*(*int32)(unsafe.Add(a, uint32(d))) = it
	goto au
g9:
	Fn23922(m, c+112, is)
	a = m.M
	qK = m.ExcPending
	if qK != 0 {
		goto a
	}
	goto au
fP:
	qJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if qJ <= 0 {
		goto g9
	}
	goto fQ
fR:
	qM = *(*int32)(unsafe.Add(a, uint32(p)+152))
	Fn25474(m, qM)
	a = m.M
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	goto fS
fA:
	qY = 2
	*(*uint16)(unsafe.Add(a, uint32(O)+4)) = uint16(qY)
	goto an
am:
	qZ = 1
	*(*uint16)(unsafe.Add(a, uint32(O)+4)) = uint16(qZ)
	*(*int64)(unsafe.Add(a, uint32(O)+12)) = 0
	goto an
fC:
	ix = eq&31 | be<<5
	goto fD
ha:
	iz = Fn23806(m, k+100, 0, G)
	a = m.M
	rm = m.ExcPending
	if rm != 0 {
		goto a
	}
	Fn23810(m, c+136, iz)
	a = m.M
	rn = m.ExcPending
	if rn != 0 {
		goto a
	}
	Fn23811(m, iz)
	a = m.M
	ro = m.ExcPending
	if ro != 0 {
		goto a
	}
	goto p
ao:
	*(*int32)(unsafe.Add(a, uint32(d))) = iy
	goto p
fE:
	ra = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < ra {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	goto p
fF:
	rc = *(*int32)(unsafe.Add(a, uint32(k)+220))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = rc
	rd = *(*int32)(unsafe.Add(a, uint32(k)+168))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = rd
	u8 = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = u8
	Fn23955(m, G, k+8, d)
	a = m.M
	re = m.ExcPending
	if re != 0 {
		goto a
	}
	rf = *(*int32)(unsafe.Add(a, uint32(d)))
	if rf <= 0 {
		goto hb
	}
hc:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65811
	goto fG
hb:
	rg = *(*int32)(unsafe.Add(a, uint32(G)))
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(rg)+8)))
	if rh&112 == 0 {
		goto ha
	}
	goto hc
fH:
	rj = *(*int32)(unsafe.Add(a, uint32(G)))
	Fn25474(m, rj)
	a = m.M
	rk = m.ExcPending
	if rk != 0 {
		goto a
	}
	goto fI
fJ:
	rq = *(*int32)(unsafe.Add(a, uint32(k)+168))
	Fn25474(m, rq)
	a = m.M
	rr = m.ExcPending
	if rr != 0 {
		goto a
	}
	goto fK
fj:
	iD = ru
	goto fk
fl:
	rv = *(*int32)(unsafe.Add(a, uint32(ci)+16))
	if et&2 != 0 {
		goto hd
	}
	iE = rv
he:
	rw = int32(*(*uint16)(unsafe.Add(a, uint32(iC<<1+iE))))
	iF = rw
	goto fm
hd:
	iE = ci + 6
	goto he
fs:
	ck = aQ
	ew = aQ + 1
	goto af
fo:
	iH = rA
	goto fp
fq:
	rB = *(*int32)(unsafe.Add(a, uint32(cj)+16))
	if ev&2 != 0 {
		goto hf
	}
	iI = rB
hg:
	rC = int32(*(*uint16)(unsafe.Add(a, uint32(iG<<1+iI))))
	iJ = rC
	goto fr
hf:
	iI = cj + 6
	goto hg
ft:
	u9 = int64(*(*uint16)(unsafe.Add(a, uint32(iL)+4)))
	va = int64(*(*uint32)(unsafe.Add(a, uint32(iL)+8)))
	*(*int64)(unsafe.Add(a, uint32(cl)+4)) = u9 | (base.I64_extend_i32_u(ck<<16) | va<<32)
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	goto fu
d:
	az = af
	goto g
ai:
	iU = 0
	iV = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if iV == iU {
		az = iU
		goto g
	}
	rU = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ax = iV
	R = rU
	cn = iP
	al = eC
hh:
	if 0 <= al {
		goto hi
	}
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(cn))))
	if eI == 0 {
		e2 = ax
		e3 = R
		goto aR
	}
	i3 = -1
	if i3 <= R {
		goto hj
	}
	eJ = R
hk:
	i4 = cn + 2
	if R < 0 {
		goto hl
	}
	eK = R + 1
	cq = ax
	eL = i4
	i5 = eI
hm:
	rW = int32(*(*uint16)(unsafe.Add(a, uint32(cq))))
	if i5 != rW {
		goto m
	}
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(eL))))
	if eM == 0 {
		goto hn
	}
	i6 = 2
	i7 = cq + i6
	i8 = eL + i6
	i9 = eK - 1
	if 0 < i9 {
		eK = i9
		cq = i7
		eL = i8
		i5 = eM
		goto hm
	}
	eN = i7
	eO = i8
	eP = al
	eQ = eM
	eR = eJ
aS:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = eR
	eS = eN
	bh = eO
	aS = eP
	bi = eQ
ho:
	ja = int32(*(*uint16)(unsafe.Add(a, uint32(eS))))
	eT = ja & 63
	S = ja
	ae = eS + 2
F:
	if uint32(S) <= 47 {
		goto hp
	}
	if uint32(S) <= 63 {
		goto hq
	}
	if 32768 <= uint32(S) {
		goto m
	}
	if uint32(S) < 16448 {
		S = eT
		goto F
	}
	if uint32(S) <= 32703 {
		goto hr
	}
	S = eT
	ae = ae + 4
	goto F
fv:
	rS = int32(*(*uint16)(unsafe.Add(a, uint32(iP))))
	if rS == 0 {
		goto fw
	}
	goto ai
aR:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = e2
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = e3
	jx = 1
	if 0 <= e3 {
		af = jx
		goto d
	}
	jy = int32(*(*uint16)(unsafe.Add(a, uint32(e2))))
	if uint32(jy) < 64 {
		af = jx
		goto d
	}
	az = int32(uint32(jy)>>15) ^ 3
	goto g
hn:
	jw = 2
	e2 = cq + jw
	e3 = eK - jw
	goto aR
hs:
	jv = 0
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = jv
	af = jv
	goto d
m:
	goto hs
ht:
	eN = co
	eO = cp + 2
	eP = 0 - eE
	eQ = iY
	eR = iX
	goto aS
hi:
	if al != 0 {
		goto hu
	}
	eG = ax
	eH = R
hv:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = eG
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = eH
	i1 = 1
	if 0 <= eH {
		af = i1
		goto d
	}
	i2 = int32(*(*uint16)(unsafe.Add(a, uint32(eG))))
	if uint32(i2) < 64 {
		af = i1
		goto d
	}
	az = int32(uint32(i2)>>15) ^ 3
	goto g
hu:
	iW = -1
	if iW <= R {
		goto hw
	}
	iX = R
hx:
	co = ax
	eD = R
	cp = cn
	eE = 1 - al
hy:
	iY = int32(*(*uint16)(unsafe.Add(a, uint32(cp))))
	if eD < 0 {
		goto ht
	}
	rV = int32(*(*uint16)(unsafe.Add(a, uint32(co))))
	if iY != rV {
		goto m
	}
	iZ = 2
	eF = 1
	i0 = eE + eF
	if i0 != eF {
		co = co + iZ
		eD = eD - eF
		cp = cp + iZ
		eE = i0
		goto hy
	}
	eG = ax + al<<1
	eH = R - al
	goto hv
hw:
	iX = iW
	goto hx
hj:
	eJ = i3
	goto hk
hl:
	eN = ax
	eO = i4
	eP = al
	eQ = eI
	eR = eJ
	goto aS
hp:
	if S != 0 {
		goto hz
	}
	rX = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	eU = rX
	eV = ae + 2
hA:
	jb = eU + 1
	if 5 <= eU {
		goto hB
	}
	je = jb
	jf = eV
hC:
	jg = je + 1
	I = jf
hD:
	r2 = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if r2 == bi {
		goto hE
	}
	r6 = int32(*(*uint16)(unsafe.Add(a, uint32(I)+2)))
	jn = r6 & 32767
	if uint32(jn) < 16384 {
		aU = I + 4
		goto aT
	}
	if jn != 32767 {
		aU = I + 6
		goto aT
	}
	aU = I + 8
aT:
	jo = jg - 1
	if 2 < jo {
		jg = jo
		I = aU
		goto hD
	}
	r7 = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	if r7 == bi {
		goto hF
	}
	jq = 0
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = jq
	jr = jq
hG:
	ay = jr
G:
	if ay == 0 {
		az = 0
		goto g
	}
	if aS < 0 {
		goto hH
	}
	if aS == 0 {
		af = ay
		goto d
	}
	r8 = int32(*(*uint16)(unsafe.Add(a, uint32(bh))))
	jt = aS - 1
	ju = r8
hI:
	if ay == 2 {
		goto m
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eS = r9
	bh = bh + 2
	aS = jt
	bi = ju
	goto ho
hz:
	eU = S
	eV = ae
	goto hA
hB:
	eW = jb
	H = eV
hJ:
	jc = int32(uint32(eW) >> 1)
	rY = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if bi < rY {
		goto hK
	}
	eZ = eW - jc
	jd = int32(*(*uint16)(unsafe.Add(a, uint32(H)+2)))
	if uint32(jd) < 64512 {
		goto hL
	}
	if jd == 65535 {
		goto hM
	}
	aT = eZ
	bj = H + 6
H:
	if 5 < aT {
		eW = aT
		H = bj
		goto hJ
	}
	je = aT
	jf = bj
	goto hC
hK:
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(H)+2)))
	if uint32(cr) < 64512 {
		eX = cr
		eY = H + 4
		goto aU
	}
	if cr == 65535 {
		goto hN
	}
	r1 = int32(*(*uint16)(unsafe.Add(a, uint32(H)+4)))
	eX = r1 | cr<<16 + 67108864
	eY = H + 6
aU:
	aT = jc
	bj = eY + eX<<1
	goto H
hN:
	rZ = int32(*(*uint16)(unsafe.Add(a, uint32(H)+6)))
	r0 = int32(*(*uint16)(unsafe.Add(a, uint32(H)+4)))
	eX = rZ | r0<<16
	eY = H + 8
	goto aU
hL:
	aT = eZ
	bj = H + 4
	goto H
hM:
	aT = eZ
	bj = H + 8
	goto H
hE:
	jh = I + 2
	cs = int32(*(*int16)(unsafe.Add(a, uint32(jh))))
	if cs < 0 {
		goto hO
	}
	ji = cs & 65535
	if uint32(cs) < 16384 {
		e0 = ji
		e1 = I + 4
		goto aV
	}
	if cs != 32767 {
		goto hP
	}
	r4 = int32(*(*uint16)(unsafe.Add(a, uint32(I)+6)))
	r5 = int32(*(*uint16)(unsafe.Add(a, uint32(I)+4)))
	e0 = r4 | r5<<16
	e1 = I + 8
aV:
	jj = 1
	jk = e1 + e0<<(uint(jj)%32)
	jl = int32(*(*uint16)(unsafe.Add(a, uint32(jk))))
	if 64 <= uint32(jl) {
		goto hQ
	}
	jm = jj
hR:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = jk
	ay = jm
	goto G
hO:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = jh
	ay = 2
	goto G
hP:
	r3 = int32(*(*uint16)(unsafe.Add(a, uint32(I)+4)))
	e0 = r3 | ji<<16 - 1073741824
	e1 = I + 6
	goto aV
hQ:
	jm = int32(uint32(jl)>>15) ^ 3
	goto hR
hF:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aU + 2
	jp = int32(*(*uint16)(unsafe.Add(a, uint32(aU)+2)))
	if uint32(jp) < 64 {
		jr = 1
		goto hG
	}
	ay = int32(uint32(jp)>>15) ^ 3
	goto G
hH:
	js = int32(*(*uint16)(unsafe.Add(a, uint32(bh))))
	if js == 0 {
		af = ay
		goto d
	}
	jt = aS
	ju = js
	goto hI
hq:
	sa = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if bi != sa {
		goto m
	}
	ax = ae + 2
	R = S - 49
	cn = bh
	al = aS
	goto hh
hr:
	S = eT
	ae = ae + 2
	goto F
fx:
	cu = e4 & 32767
	if uint32(cu) < 16384 {
		aV = cu
		goto k
	}
	if cu == 32767 {
		sf = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+4)))
		sg = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+2)))
		aV = sf | sg<<16
		goto k
	}
	se = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+2)))
	aV = se | cu<<16 - 1073741824
	goto k
fy:
	aV = int32(uint32(e4)>>6) - 1
	goto k
fz:
	sh = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+2)))
	aV = sh | e4<<10&33488896 - 16842752
	goto k
eV:
	jE = sq
	goto eW
eX:
	sr = *(*int32)(unsafe.Add(a, uint32(cv)+16))
	if e6&2 != 0 {
		goto hS
	}
	jF = sr
hT:
	ss = int32(*(*uint16)(unsafe.Add(a, uint32(jD<<1+jF))))
	jG = ss
	goto eY
hS:
	jF = cv + 6
	goto hT
e0:
	jI = sw
	goto e1
e2:
	sx = *(*int32)(unsafe.Add(a, uint32(cx)+16))
	if e7&2 != 0 {
		goto hU
	}
	jJ = sx
hV:
	sy = int32(*(*uint16)(unsafe.Add(a, uint32(jH<<1+jJ))))
	jK = sy
	goto e3
hU:
	jJ = cx + 6
	goto hV
q:
	bk = 0
	goto o
hW:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65811
	goto q
fe:
	jX = 1
	if z == jX {
		goto hX
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 65811
	goto q
hY:
	am = c + 40
	s6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if s6 == 9 {
		goto hZ
	}
	if uint32(z-1) <= 998 {
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 9
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 65810
aW:
	ta = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ta
	vp = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = vp
	vq = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = vq
	vr = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = vr
	bk = 1
	goto o
ff:
	sW = *(*int32)(unsafe.Add(a, uint32(b)))
	sX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sY = Fn26731(m, sW, sX+P)
	a = m.M
	if sY != 115 {
		goto hW
	}
	jT = 1
	goto fg
e8:
	sU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	sV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if sU-sV <= z+1 {
		goto hY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 65811
	goto q
e4:
	jM = sE
	goto e5
e6:
	sF = *(*int32)(unsafe.Add(a, uint32(cy)+16))
	if e9&2 != 0 {
		goto h1
	}
	jN = sF
h2:
	sG = int32(*(*uint16)(unsafe.Add(a, uint32(jL<<1+jN))))
	jO = sG
	goto e7
h1:
	jN = cy + 6
	goto h2
fa:
	jQ = sK
	goto fb
fc:
	sL = *(*int32)(unsafe.Add(a, uint32(cA)+16))
	if fa&2 != 0 {
		goto h3
	}
	jR = sL
h4:
	sM = int32(*(*uint16)(unsafe.Add(a, uint32(jP<<1+jR))))
	jS = sM
	goto fd
h3:
	jR = cA + 6
	goto h4
fh:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65811
	goto q
fi:
	ve = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ve
	vf = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = vf
	vg = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = vg
	vh = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(e))) = vh
	goto ad
B:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 9
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 65810
	goto ad
hZ:
	vl = *(*int64)(unsafe.Add(a, uint32(am)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = vl
	vm = *(*int64)(unsafe.Add(a, uint32(am)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = vm
	vn = *(*int64)(unsafe.Add(a, uint32(am)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = vn
	vo = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(e))) = vo
	goto aW
h0:
	jV = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = jV
	jW = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(jW)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = jV
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(z)
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(jW)
	*(*int32)(unsafe.Add(a, uint32(e))) = 4
	s7 = int32(*(*uint16)(unsafe.Add(a, uint32(am)+21)))
	*(*uint16)(unsafe.Add(a, uint32(e)+21)) = uint16(s7)
	s8 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+23)))
	*(*uint8)(unsafe.Add(a, uint32(e)+23)) = uint8(s8)
	s9 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s9
	goto aW
hX:
	tb = *(*int32)(unsafe.Add(a, uint32(q)))
	if tb == 9 {
		goto h5
	}
	if uint32(P-1) <= 998 {
		goto h6
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 9
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 65810
aX:
	tf = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = tf
	vw = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = vw
	vx = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = vx
	vy = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(q))) = vy
	bk = jX
	goto o
h5:
	vs = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = vs
	vt = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = vt
	vu = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = vu
	vv = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(e))) = vv
	goto aX
h6:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	fc = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(fc)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = fc
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(P)
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(fc)
	*(*int32)(unsafe.Add(a, uint32(e))) = 4
	tc = int32(*(*uint16)(unsafe.Add(a, uint32(q)+21)))
	*(*uint16)(unsafe.Add(a, uint32(e)+21)) = uint16(tc)
	td = int32(*(*uint8)(unsafe.Add(a, uint32(q)+23)))
	*(*uint8)(unsafe.Add(a, uint32(e)+23)) = uint8(td)
	te = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = te
	goto aX
eH:
	tn = 2
	*(*uint16)(unsafe.Add(a, uint32(A)+4)) = uint16(tn)
	goto ab
aa:
	to = 1
	*(*uint16)(unsafe.Add(a, uint32(A)+4)) = uint16(to)
	*(*int64)(unsafe.Add(a, uint32(A)+12)) = 0
	goto ab
eJ:
	j1 = fg&31 | bl<<5
	goto eK
eL:
	ts = int32(*(*uint16)(unsafe.Add(a, uint32(cB)+4)))
	cD = ts
	goto z
eM:
	fh = tt
	goto eN
eO:
	j6 = tu
	goto eP
eQ:
	j7 = u + 14
	goto eR
eS:
	j8 = an + 18
	goto eT
eU:
	bm = u + 8
	cE = c + 40
	vA = *(*int64)(unsafe.Add(a, uint32(cE)+24))
	*(*int64)(unsafe.Add(a, uint32(bm)+24)) = vA
	vB = *(*int64)(unsafe.Add(a, uint32(cE)+16))
	*(*int64)(unsafe.Add(a, uint32(bm)+16)) = vB
	vC = *(*int64)(unsafe.Add(a, uint32(cE)+8))
	*(*int64)(unsafe.Add(a, uint32(bm)+8)) = vC
	vD = *(*int64)(unsafe.Add(a, uint32(cE)))
	*(*int64)(unsafe.Add(a, uint32(bm))) = vD
	*(*int32)(unsafe.Add(a, uint32(bm)+24)) = 1
	tD = *(*int32)(unsafe.Add(a, uint32(u)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = tD
	vE = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = vE
	vF = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = vF
	vG = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = vG
	goto c
by:
	kg = tF
	goto bz
bh:
	fp = aW
	goto O
bi:
	fp = aW
	goto O
bj:
	kj = 1
	goto bk
ba:
	tT = *(*int32)(unsafe.Add(a, uint32(fB)+4))
	*(*int32)(unsafe.Add(a, uint32(ks)+4)) = tT
	*(*int32)(unsafe.Add(a, uint32(fB)+4)) = 0
	goto bb
}
func Fn25666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var gM, cQ, gN, oQ, oR, gO, C, D, oS, cR, oT, gP, gQ, cS, cT, gR int32
	var gS, oU, oV, oW, oX, oY, oZ, gT, gU, cU, bA, o0, aV, b, i, E int32
	var aW, c, e, gV, bB, gW, gX, o1, cV, ad, x, o2, cW, aF, ae, F int32
	var o3, cX, o4, gY, gZ, cY, cZ, g0, g1, o5, o6, o7, o8, o9, c0, g2 int32
	var pa, c1, g3, af, G, pb, c2, pc, g4, g5, c3, c4, g6, g7, pd, pe int32
	var pf, pg, ph, c5, g8, g9, pi, c6, bC, pj, ag, H, pk, c7, pl, ha int32
	var hb, c8, c9, hc, hd, pm, pn, po, pp, pq, da, he, pr, db, hf, ah int32
	var I, ps, dc, pt, hg, hh, dd, de, hi, hj, pu, pv, pw, px, py, df int32
	var hk, pz, hl, dg, dh, pA, aG, pB, n, J, pC, di, pD, hm, hn, dj int32
	var dk, ho, hp, pE, pF, pG, pH, pI, pJ, hq, hr, dl, hs, bD, pK, aX int32
	var ht, dm, pL, bE, hu, hv, dn, pM, hw, do, hx, aH, hy, bF, pN, hz int32
	var hA, aY, p, pO, bG, dp, dq, d, aZ, dr, pP, hB, hC, pQ, hD, bH int32
	var ds, hE, hF, dt, hG, hH, pR, du, dv, hI, pS, hJ, pT, hK, a0, hL int32
	var bI, pU, hM, hN, pV, hO, bJ, dw, hP, hQ, hR, hS, dx, hT, pW, pX int32
	var bK, dy, dz, hU, bL, hV, K, pY, pZ, p0, dA, hW, hX, dB, hY, ai int32
	var p1, dC, dD, dE, p2, hZ, h0, dF, h1, dG, dH, aI, dI, dJ, h2, h3 int32
	var p3, dK, dL, h4, bM, h5, dM, h6, p4, p5, aj, L, p6, dN, p7, h7 int32
	var h8, dO, dP, h9, ia, p8, p9, qa, qb, qc, dQ, ib, qd, a1, qe, bN int32
	var ic, id, qf, dR, ie, ig, qg, ih, qh, ii, a2, ij, ik, dS, il, qi int32
	var dT, dU, im, in, io, qj, ip, qk, iq, bO, dV, ql, ir, qm, qn, qo int32
	var bP, is, it, qp, dW, iu, iv, qq, iw, qr, ix, a3, iy, iz, dX, iA int32
	var qs, dY, dZ, iB, iC, iD, qt, iE, qu, iF, bQ, d0, qv, qw, bR, iG int32
	var iH, qx, d1, iI, iJ, qy, iK, qz, iL, a4, iM, iN, d2, iO, qA, d3 int32
	var d4, iP, iQ, iR, qB, iS, qC, iT, bS, d5, qD, iU, d6, qE, bT, d7 int32
	var qF, iV, d8, iW, aJ, iX, bU, qG, iY, iZ, a5, i0, bV, qH, d9, ea int32
	var a6, eb, qI, i1, i2, qJ, i3, bW, ec, i4, i5, ed, i6, i7, qK, ee int32
	var ef, i8, qL, i9, qM, ja, a7, jb, bX, qN, jc, jd, qO, je, bY, eg int32
	var jf, jg, jh, ji, eh, jj, qP, ei, qQ, jk, jl, qR, bZ, jm, jn, qS int32
	var ej, jo, jp, qT, jq, qU, jr, a8, js, jt, ek, ju, qV, el, em, jv int32
	var jw, jx, qW, jy, qX, jz, b0, en, qY, jA, jB, eo, qZ, b1, q0, jC int32
	var q1, f, q2, ep, aK, q3, jD, eq, er, q4, es, aL, jE, et, q5, b2 int32
	var q6, jF, q7, y, q8, eu, ev, a9, q9, b3, jG, jH, ew, ex, ra, ey int32
	var ez, jI, jJ, rb, jK, rc, jL, b4, eA, rd, re, jM, aM, rf, b5, jN int32
	var jO, rg, eB, jP, jQ, rh, jR, ri, jS, ba, jT, jU, eC, jV, rj, eD int32
	var eE, jW, jX, jY, rk, jZ, rl, j0, b6, eF, rm, eG, rn, b7, j1, j2 int32
	var ro, eH, j3, j4, rp, j5, rq, j6, bb, j7, j8, eI, j9, rr, eJ, eK int32
	var ka, kb, kc, rs, kd, rt, ke, b8, eL, ru, q, rv, eM, ak, rw, al int32
	var rx, kf, ry, kg, rz, kh, rA, ki, rB, kj, rC, r, s, rD, eN, am int32
	var rE, an, rF, kk, rG, kl, rH, km, rI, kn, rJ, ko, rK, t, eO, rL int32
	var rM, u, rN, eP, ao, rO, ap, rP, kp, rQ, kq, rR, kr, rS, ks, rT int32
	var kt, rU, o, ku, v, rV, eQ, aq, rW, ar, rX, kv, rY, kw, rZ, kx int32
	var r0, ky, r1, kz, r2, w, r3, r4, r5, kA, j, r6, eR, N, kB, r7 int32
	var O, r8, kC, r9, kD, sa, kE, sb, kF, sc, kG, sd, kH, se, h, sf int32
	var sg, kI, kJ, kK, sh, si, kL, sj, sk, z, kM, sl, b9, sm, kN, eS int32
	var sn, ca, eT, so, kO, eU, kP, aN, kQ, cb, sp, kR, kS, bc, kT, cc int32
	var sq, cd, bd, sr, kU, ss, ce, kV, k, cf, st, kW, be, eV, aO, kX int32
	var eW, P, su, cg, kY, kZ, sv, eX, k0, k1, sw, k2, sx, k3, bf, k4 int32
	var k5, eY, k6, sy, eZ, e0, k7, k8, k9, sz, la, sA, lb, ch, e1, sB int32
	var sC, lc, sD, ld, e2, sE, ci, e3, sF, le, e4, lf, aP, lg, cj, sG int32
	var lh, li, bg, lj, ck, sH, e5, e6, sI, lk, e7, sJ, as, Q, sK, e8 int32
	var sL, ll, lm, e9, fa, ln, lo, sM, sN, sO, sP, sQ, fb, lp, sR, fc int32
	var lq, at, sS, sT, sU, fd, fe, sV, lr, sW, sX, sY, sZ, ls, lt, ff int32
	var s0, cl, s1, lu, s2, fg, s3, fh, cm, s4, cn, lv, lw, s5, fi, lx int32
	var ly, s6, lz, s7, lA, bh, lB, lC, fj, lD, s8, fk, fl, lE, lF, lG int32
	var lH, s9, lI, ta, lJ, co, fm, tb, lK, bi, lL, aQ, fn, tc, lM, lN int32
	var td, lO, cp, fo, lP, lQ, fp, lR, lS, te, fq, fr, lT, tf, lU, tg int32
	var lV, bj, lW, cq, th, lX, lY, ti, lZ, cr, fs, l7, l8, l9, ma, ft int32
	var mb, tj, cs, au, tk, ct, mc, md, tl, fu, me, mf, tm, mg, tn, mh int32
	var bk, mi, mj, fv, mk, to, fw, fx, ml, mm, mn, tp, mo, tq, mp, cu int32
	var fy, tr, fz, ts, tt, tu, mq, g, fA, tv, cv, tw, A, mr, cw, ms int32
	var tx, fB, B, av, mt, R, mu, mv, aw, aR, ty, mw, mx, my, bl, mz int32
	var fC, tz, mA, fD, tA, mB, cx, mC, mD, fE, mE, tB, fF, mF, mG, mH int32
	var fG, mI, cy, tC, mJ, mK, cz, fH, tD, cA, mL, mM, tE, fI, mN, mO int32
	var tF, mP, tG, mQ, bm, mR, mS, fJ, mT, tH, fK, fL, mU, mV, mW, mX int32
	var tI, mY, tJ, mZ, cB, fM, tK, m0, tL, cC, m1, m2, tM, fN, m3, m4 int32
	var tN, m5, tO, m6, bn, m7, m8, fO, m9, tP, fP, fQ, na, nb, nc, nd int32
	var tQ, ne, tR, nf, cD, fR, tS, tT, ax, S, tU, fS, tV, ng, nh, fT int32
	var fU, ni, nj, tW, tX, tY, tZ, t0, fV, nk, t1, bo, nl, t2, t3, ay int32
	var az, aS, aA, fW, nm, t4, fX, bp, fY, t5, nn, no, t6, np, cE, fZ int32
	var nq, nr, f0, ns, nt, t7, f1, f2, nu, t8, nv, t9, nw, bq, nx, cF int32
	var ua, ny, nz, ub, nA, cG, f3, nB, nC, nD, nE, f4, nF, uc, br, aT int32
	var bs, T, nG, U, ud, ue, f5, uf, nH, nI, f6, f7, nJ, nK, ug, uh int32
	var ui, uj, uk, ul, nL, f8, nM, bt, l, nN, V, nO, W, um, f9, un int32
	var nP, nQ, ga, gb, nR, nS, uo, up, uq, ur, us, ut, gc, nT, nU, bu int32
	var uu, uv, uw, nV, ux, nW, nX, uy, cH, uz, cI, nY, nZ, gd, ge, uA int32
	var gf, gg, n0, n1, uB, n2, uC, n3, cJ, gh, uD, n4, bv, gi, cK, n5 int32
	var uE, n6, n7, n8, gj, n9, oa, ob, bw, oc, gk, uF, od, gl, uG, oe int32
	var cL, of, og, gm, oh, uH, gn, oi, oj, ok, gp, ol, cM, uI, om, on int32
	var cN, cO, aB, uJ, gq, oo, uK, op, uL, uM, aC, X, uN, gr, uO, oq int32
	var or, gs, gt, os, ot, uP, uQ, uR, uS, uT, gu, ou, uU, gv, ov, uV int32
	var aD, Y, uW, gw, uX, ow, ox, gx, gy, oy, oz, uY, uZ, u0, u1, u2 int32
	var gz, oA, u3, gA, u4, oB, cP, u5, aE, Z, u6, gB, u7, oC, oD, gC int32
	var gD, oE, oF, u8, u9, va, vb, vc, gE, oG, vd, gF, ve, vf, gG, aa int32
	var gH, ab, vg, gI, vh, oH, oI, gJ, gK, oJ, oK, vi, vj, vk, vl, vm int32
	var vn, gL, oL, oM, bx, oN, by, oO, vo, aU, oP, vp, bz, ac, vq int32
	_ = p3
	gM = l2
	cQ = l3
	gN = 0
	oQ = m.G0
	m.G0 = oQ - 32
	oR = m.G0
	if oR < gN {
		goto a7
	}
	gO = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < gO {
		bz = gN
		goto m
	}
	if 1024 <= cQ {
		goto a8
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	oS = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if C < oS {
		goto a9
	}
	if C <= 0 {
		goto L
	}
	cR = Fn25472(m, C<<5)
	a = m.M
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	if cR == 0 {
		goto L
	}
	gP = *(*int32)(unsafe.Add(a, uint32(D)))
	gQ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if C < gQ {
		goto ba
	}
	cS = gQ
bb:
	cT = C << 1
	if cS < cT {
		goto bc
	}
	gR = cT
bd:
	gS = gR << 4
	if gS != 0 {
		goto be
	}
bf:
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if oU != 0 {
		goto bg
	}
bh:
	oW = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+8)) = uint8(oW)
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(D))) = cR
	oX = *(*int32)(unsafe.Add(a, uint32(l6)))
	oY = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	oZ = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	gT = oX
	gU = oY
	cU = oZ
bi:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = cU + 1
	bA = 0
	o0 = *(*int32)(unsafe.Add(a, uint32(gU)))
	aV = o0 + cU<<4
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = bA
	*(*uint16)(unsafe.Add(a, uint32(aV)+10)) = uint16(cQ)
	*(*uint16)(unsafe.Add(a, uint32(aV)+8)) = uint16(gM)
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(aV))) = bA
	if bA < gT {
		bz = bA
		goto m
	}
	b = l0
	i = l1 + gM
	E = cQ
	aW = l4
	c = l5
	e = l6
	gV = l0 + 14
	bB = l0 + 8
	gW = C
	gX = base.B2i32(l4 == 3) | base.B2i32(l4 == 5)
bj:
	o1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cV = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if cV < 0 {
		goto bk
	}
	ad = cV >> 5
bl:
	if i < ad {
		goto bm
	}
	if E <= 0 {
		goto bn
	}
	if E != 1 {
		goto M
	}
	if aW != 2 {
		goto M
	}
	nW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	uy = *(*int32)(unsafe.Add(a, uint32(nX)))
	if uy != 0 {
		aa = nW
		gH = nX
		goto N
	}
M:
	cH = 0
	uz = m.G0
	cI = uz - 16
	m.G0 = cI
	if c != 0 {
		goto bo
	}
bp:
	m.G0 = cI + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = 65801
	ac = 0
i:
	vq = m.G0
	m.G0 = vq + 32
	return ac
a7:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	ac = 0
	goto i
m:
	ac = bz
	goto i
a8:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 8
	ac = 0
	goto i
a9:
	gT = gO
	gU = D
	cU = C
	goto bi
a:
	return 0
ba:
	cS = C
	goto bb
bc:
	gR = cS
	goto bd
be:
	base.MemoryCopy(m, cR, gP, gS)
	goto bf
bg:
	Fn25474(m, gP)
	a = m.M
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	goto bh
bq:
	bz = oP
	goto m
j:
	oP = 0
	vp = *(*int32)(unsafe.Add(a, uint32(e)))
	if vp <= oP {
		i = aU
		goto bj
	}
	goto bq
O:
	vo = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+98)) = uint8(vo)
	aU = ad
	goto j
P:
	if aW == 2 {
		goto br
	}
	oO = x
bs:
	ac = oO
	goto i
n:
	aU = by
	goto j
N:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(gH+gW<<4)+12)) = ab
	vg = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if vg <= ab {
		goto bt
	}
	gL = ab
	oL = gH
bu:
	oM = 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gL + oM
	bx = oL + gL<<4
	oN = 0
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = oN
	*(*uint16)(unsafe.Add(a, uint32(bx)+10)) = uint16(E)
	*(*uint16)(unsafe.Add(a, uint32(bx)+8)) = uint16(oN)
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(bx))) = oM
bv:
	bz = i
	goto m
Q:
	bv = x
	gi = n4
R:
	if gi == 0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	gG = bv
S:
	bv = gG
	gi = 0
	goto R
T:
	n4 = 1
	goto Q
U:
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	goto P
V:
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	ac = 0
	goto i
W:
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	ac = 0
	goto i
X:
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	goto O
bk:
	ad = o1
	goto bl
bm:
	x = i + 1
	if uint32(ad) <= uint32(i) {
		by = x
		goto n
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cV&2 != 0 {
		goto bx
	}
	cW = o2
by:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(cW+i<<1))))
	if aF == 39 {
		goto bz
	}
	hf = 0
	if base.B2i32(gX == hf)|base.B2i32(aF != 35) == hf {
		goto bA
	}
	if aF == 123 {
		goto bB
	}
	nN = 0
	if base.B2i32(aF == 125)&base.B2i32(nN < E) == nN {
		goto bC
	}
bD:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	nO = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(nO+gW<<4)+12)) = W
	um = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if um <= W {
		goto bE
	}
	gc = W
	nT = nO
bF:
	nU = 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gc + nU
	bu = nT + gc<<4
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = 0
	*(*uint16)(unsafe.Add(a, uint32(bu)+10)) = uint16(E)
	uu = base.B2i32(aW != 2) | base.B2i32(aF != 125)
	*(*uint16)(unsafe.Add(a, uint32(bu)+8)) = uint16(uu)
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(bu))) = nU
	goto P
bG:
	Fn25671(m, b, 3, x, 0, 39, e)
	a = m.M
	uv = m.ExcPending
	if uv != 0 {
		goto a
	}
	uw = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+98)) = uint8(uw)
	by = x
	goto n
bx:
	cW = gV
	goto by
bz:
	if x == ad {
		goto bH
	}
	if uint32(ad) <= uint32(x) {
		bC = 65535
		goto Y
	}
	g3 = int32(*(*uint16)(unsafe.Add(a, uint32(cW+x<<1))))
	if g3 != 39 {
		bC = g3
		goto Y
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+80))
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	pb = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if pb <= af {
		goto bI
	}
	c5 = af
	g8 = G
bJ:
	g9 = 2
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c5 + 1
	pi = *(*int32)(unsafe.Add(a, uint32(g8)))
	c6 = pi + c5<<4
	*(*int64)(unsafe.Add(a, uint32(c6)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(c6))) = g9
	aU = i + g9
	goto j
bH:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	o3 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if o3 <= ae {
		goto bK
	}
	c0 = ae
	g2 = F
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c0 + 1
	pa = *(*int32)(unsafe.Add(a, uint32(g2)))
	c1 = pa + c0<<4
	*(*int64)(unsafe.Add(a, uint32(c1)+8)) = 2555904
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(c1))) = 3
	goto O
bK:
	if ae <= 0 {
		goto X
	}
	cX = Fn25472(m, ae<<5)
	a = m.M
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	if cX == 0 {
		goto X
	}
	gY = *(*int32)(unsafe.Add(a, uint32(F)))
	gZ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if ae < gZ {
		goto bM
	}
	cY = gZ
bN:
	cZ = ae << 1
	if cY < cZ {
		goto bO
	}
	g0 = cZ
bP:
	g1 = g0 << 4
	if g1 != 0 {
		goto bQ
	}
bR:
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if o5 != 0 {
		goto bS
	}
bT:
	o7 = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+8)) = uint8(o7)
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(F))) = cX
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	o9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c0 = o9
	g2 = o8
	goto bL
bM:
	cY = ae
	goto bN
bO:
	g0 = cY
	goto bP
bQ:
	base.MemoryCopy(m, cX, gY, g1)
	goto bR
bS:
	Fn25474(m, gY)
	a = m.M
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
	goto bT
Y:
	pj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if pj == 1 {
		goto x
	}
	switch bC - 123 {
	case 0, 2:
		goto x
	default:
	}
	if base.B2i32(aW == 2)&base.B2i32(bC == 124) != 0 {
		goto x
	}
	if gX&base.B2i32(bC == 35) == 0 {
		goto bG
	}
x:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+80))
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	pk = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if pk <= ag {
		goto bU
	}
	da = ag
	he = H
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = da + 1
	pr = *(*int32)(unsafe.Add(a, uint32(he)))
	db = pr + da<<4
	*(*int64)(unsafe.Add(a, uint32(db)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(db))) = 2
	n4 = 0
	goto Q
bI:
	if af <= 0 {
		goto W
	}
	c2 = Fn25472(m, af<<5)
	a = m.M
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
	if c2 == 0 {
		goto W
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(G)))
	g5 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if af < g5 {
		goto bW
	}
	c3 = g5
bX:
	c4 = af << 1
	if c3 < c4 {
		goto bY
	}
	g6 = c4
bZ:
	g7 = g6 << 4
	if g7 != 0 {
		goto b0
	}
b1:
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if pd != 0 {
		goto b2
	}
b3:
	pf = 1
	*(*uint8)(unsafe.Add(a, uint32(G)+8)) = uint8(pf)
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = c4
	*(*int32)(unsafe.Add(a, uint32(G))) = c2
	pg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ph = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c5 = ph
	g8 = pg
	goto bJ
bW:
	c3 = af
	goto bX
bY:
	g6 = c3
	goto bZ
b0:
	base.MemoryCopy(m, c2, g4, g7)
	goto b1
b2:
	Fn25474(m, g4)
	a = m.M
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	goto b3
bU:
	if ag <= 0 {
		goto T
	}
	c7 = Fn25472(m, ag<<5)
	a = m.M
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	if c7 == 0 {
		goto T
	}
	ha = *(*int32)(unsafe.Add(a, uint32(H)))
	hb = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if ag < hb {
		goto b4
	}
	c8 = hb
b5:
	c9 = ag << 1
	if c8 < c9 {
		goto b6
	}
	hc = c9
b7:
	hd = hc << 4
	if hd != 0 {
		goto b8
	}
b9:
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if pm != 0 {
		goto ca
	}
cb:
	po = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+8)) = uint8(po)
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = c9
	*(*int32)(unsafe.Add(a, uint32(H))) = c7
	pp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	pq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	da = pq
	he = pp
	goto bV
b4:
	c8 = ag
	goto b5
b6:
	hc = c8
	goto b7
b8:
	base.MemoryCopy(m, c7, ha, hd)
	goto b9
ca:
	Fn25474(m, ha)
	a = m.M
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	goto cb
bA:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+80))
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ps = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if ps <= ah {
		goto cc
	}
	df = ah
	hk = I
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = df + 1
	pz = *(*int32)(unsafe.Add(a, uint32(hk)))
	hl = 4
	dg = pz + df<<(uint(hl)%32)
	*(*int64)(unsafe.Add(a, uint32(dg)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(dg))) = hl
	by = x
	goto n
cc:
	if ah <= 0 {
		goto V
	}
	dc = Fn25472(m, ah<<5)
	a = m.M
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	if dc == 0 {
		goto V
	}
	hg = *(*int32)(unsafe.Add(a, uint32(I)))
	hh = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if ah < hh {
		goto ce
	}
	dd = hh
cf:
	de = ah << 1
	if dd < de {
		goto cg
	}
	hi = de
ch:
	hj = hi << 4
	if hj != 0 {
		goto ci
	}
cj:
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if pu != 0 {
		goto ck
	}
cl:
	pw = 1
	*(*uint8)(unsafe.Add(a, uint32(I)+8)) = uint8(pw)
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(I))) = dc
	px = *(*int32)(unsafe.Add(a, uint32(b)+72))
	py = *(*int32)(unsafe.Add(a, uint32(b)+80))
	df = py
	hk = px
	goto cd
ce:
	dd = ah
	goto cf
cg:
	hi = dd
	goto ch
ci:
	base.MemoryCopy(m, dc, hg, hj)
	goto cj
ck:
	Fn25474(m, hg)
	a = m.M
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	goto cl
bB:
	dh = 0
	pA = m.G0
	aG = pA - 16
	m.G0 = aG
	pB = *(*int32)(unsafe.Add(a, uint32(e)))
	if dh < pB {
		l = dh
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	pC = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if n < pC {
		goto cm
	}
	if n <= 0 {
		goto Z
	}
	di = Fn25472(m, n<<5)
	a = m.M
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	if di == 0 {
		goto Z
	}
	hm = *(*int32)(unsafe.Add(a, uint32(J)))
	hn = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if n < hn {
		goto cn
	}
	dj = hn
co:
	dk = n << 1
	if dj < dk {
		goto cp
	}
	ho = dk
cq:
	hp = ho << 4
	if hp != 0 {
		goto cr
	}
cs:
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if pE != 0 {
		goto ct
	}
cu:
	pG = 1
	*(*uint8)(unsafe.Add(a, uint32(J)+8)) = uint8(pG)
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(J))) = di
	pH = *(*int32)(unsafe.Add(a, uint32(e)))
	pI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	pJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	hq = pI
	hr = base.B2i32(pH <= 0)
	dl = pJ
cv:
	hs = 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dl + hs
	bD = 0
	pK = *(*int32)(unsafe.Add(a, uint32(hq)))
	aX = pK + dl<<4
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = bD
	*(*uint16)(unsafe.Add(a, uint32(aX)+10)) = uint16(bD)
	*(*uint16)(unsafe.Add(a, uint32(aX)+8)) = uint16(hs)
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(aX))) = 5
	if hr == bD {
		l = bD
		goto b
	}
	ht = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	dm = base.I32_extend16_s(ht)
	if ht&17 != 0 {
		bE = 0
		goto aa
	}
	if dm&2 != 0 {
		bE = b + 14
		goto aa
	}
	pL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bE = pL
aa:
	hu = 1
	hv = i + hu
	dn = bE + hv<<(uint(hu)%32)
	pM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if dm < 0 {
		goto cw
	}
	hw = dm >> 5
cx:
	do = hw - hv
	if do <= 0 {
		aY = dn
		goto p
	}
	hx = 1
	aH = dn
	hy = do + hx
cy:
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	if 256 <= uint32(bF) {
		goto cz
	}
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+uint32(_consts[85]))))
	if pN&4 == 0 {
		aY = aH
		goto p
	}
cA:
	hz = 1
	hA = hy - hz
	if hz < hA {
		aH = aH + 2
		hy = hA
		goto cy
	}
	aY = dn + do<<(uint(hx)%32)
p:
	p = b + 8
	pO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bG = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if bG < 0 {
		goto cB
	}
	dp = bG >> 5
cC:
	dq = aY - bE
	d = dq >> 1
	if dp == d {
		goto cD
	}
	if bG&17 != 0 {
		bK = 0
		goto ab
	}
	if bG&2 != 0 {
		bK = b + 14
		goto ab
	}
	pX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bK = pX
ab:
	dy = dq + bK
	dz = dp - d
	if dz <= 0 {
		dB = dy
		goto ac
	}
	hU = 1
	bL = dy
	hV = dz + hU
cE:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(bL))))
	if uint32(K) <= 255 {
		goto cF
	}
	if uint32(K) < 8206 {
		goto ad
	}
	if uint32(K) <= 12336 {
		goto cG
	}
	if 264 < uint32((K+706)&65535) {
		goto ad
	}
	dA = base.B2i32(uint32((K+443)&65535) < 65275)
ae:
	if dA != 0 {
		dB = bL
		goto ac
	}
ad:
	hW = 1
	hX = hV - hW
	if hW < hX {
		bL = bL + 2
		hV = hX
		goto cE
	}
	dB = dy + dz<<(uint(hU)%32)
ac:
	hY = dB - bK
	ai = hY >> 1
	if ai <= d {
		goto y
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dC = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if dC < 0 {
		goto cH
	}
	dD = dC >> 5
cI:
	if uint32(dD) <= uint32(d) {
		goto o
	}
	dE = d + 1
	p2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dC&2 != 0 {
		goto cJ
	}
	hZ = p2
cK:
	h0 = hZ + dq
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(h0))))
	if dF == 48 {
		goto cL
	}
	if 8 < uint32((dF-49)&65535) {
		goto o
	}
	dG = 0
	dH = dF - 48
cM:
	if dE < ai {
		goto cN
	}
	bM = dH
	h5 = dG
cO:
	if h5&255 != 0 {
		goto y
	}
	if bM < 0 {
		goto cP
	}
	dM = bM
cQ:
	h6 = ai - d
	if 65535 < h6 {
		goto af
	}
	if 32767 < uint32(dM) {
		goto af
	}
	p4 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+97)) = uint8(p4)
	p5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < p5 {
		goto z
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	p6 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if p6 <= aj {
		goto cR
	}
	dQ = aj
	ib = L
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dQ + 1
	qd = *(*int32)(unsafe.Add(a, uint32(ib)))
	a1 = qd + dQ<<4
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = 0
	*(*uint16)(unsafe.Add(a, uint32(a1)+10)) = uint16(dM)
	*(*uint16)(unsafe.Add(a, uint32(a1)+8)) = uint16(h6)
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(a1))) = 7
z:
	iU = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	d6 = base.I32_extend16_s(iU)
	if iU&17 != 0 {
		bT = 0
		goto ag
	}
	if d6&2 != 0 {
		bT = b + 14
		goto ag
	}
	qE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bT = qE
ag:
	d7 = hY + bT
	qF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d6 < 0 {
		goto cT
	}
	iV = d6 >> 5
cU:
	d8 = iV - ai
	if d8 <= 0 {
		a5 = d7
		goto q
	}
	iW = 1
	aJ = d7
	iX = d8 + iW
cV:
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	if 256 <= uint32(bU) {
		goto cW
	}
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+uint32(_consts[85]))))
	if qG&4 == 0 {
		a5 = aJ
		goto q
	}
cX:
	iY = 1
	iZ = iX - iY
	if iY < iZ {
		aJ = aJ + 2
		iX = iZ
		goto cV
	}
	a5 = d7 + d8<<(uint(iW)%32)
q:
	i0 = a5 - bT
	bV = i0 >> 1
	qH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d9 = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if d9 < 0 {
		goto cY
	}
	ea = d9 >> 5
cZ:
	if bV == ea {
		goto c0
	}
	if uint32(ea) <= uint32(bV) {
		goto ah
	}
	ei = b + 14
	qQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d9&2 != 0 {
		goto c1
	}
	jk = qQ
c2:
	jl = int32(*(*uint16)(unsafe.Add(a, uint32(jk+i0))))
	if jl == 44 {
		goto c3
	}
	if jl != 125 {
		goto ah
	}
	aT = bV
	bs = 0
r:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	nG = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(nG+n<<4)+12)) = U
	ud = *(*int32)(unsafe.Add(a, uint32(e)))
	if ud <= 0 {
		goto c4
	}
ai:
	l = aT + 1
b:
	m.G0 = aG + 16
	aU = l
	goto j
A:
	Fn25671(m, b, 9, f, eG, 0, e)
	a = m.M
	tu = m.ExcPending
	if tu != 0 {
		goto a
	}
	if aM == 125 {
		goto c5
	}
	mq = 1
	g = y + mq
	fA = 0
	tv = m.G0
	cv = tv - 16
	m.G0 = cv
	tw = *(*int32)(unsafe.Add(a, uint32(e)))
	if fA < tw {
		br = fA
		goto s
	}
	A = b + 8
	mr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cw = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	ms = cw >> 5
	tx = base.B2i32(cw < 0)
	if cw < 0 {
		goto c6
	}
	fB = ms
c7:
	if g < fB {
		goto c8
	}
c9:
	if c != 0 {
		goto da
	}
db:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65801
aj:
	br = 0
s:
	m.G0 = cv + 16
	aT = br
	bs = mq
	goto r
ak:
	ts = Fn25675(m, b, fz, y+1, E, c, e)
	a = m.M
	tt = m.ExcPending
	if tt != 0 {
		goto a
	}
	aT = ts
	bs = fz
	goto r
B:
	tk = m.G0
	ct = tk - 16
	m.G0 = ct
	if c != 0 {
		goto dc
	}
dd:
	m.G0 = ct + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = 65799
	l = 0
	goto b
Z:
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	l = dh
	goto b
cm:
	hq = J
	hr = 1
	dl = n
	goto cv
cn:
	dj = n
	goto co
cp:
	ho = dj
	goto cq
cr:
	base.MemoryCopy(m, di, hm, hp)
	goto cs
ct:
	Fn25474(m, hm)
	a = m.M
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	goto cu
cw:
	hw = pM
	goto cx
cz:
	if uint32((bF-8234)&65535) < 65508 {
		aY = aH
		goto p
	}
	if 24 <= uint32((bF-8208)&65535) {
		goto cA
	}
	aY = aH
	goto p
cB:
	dp = pO
	goto cC
cD:
	if c != 0 {
		goto de
	}
df:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65801
	l = 0
	goto b
de:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aZ
	dr = c + 8
	pP = *(*int32)(unsafe.Add(a, uint32(p)+16))
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	if hB&2 != 0 {
		goto dg
	}
	hC = pP
dh:
	pQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	hD = base.I32_extend16_s(hB)
	if hD < 0 {
		goto di
	}
	bH = hD >> 5
dj:
	if aZ < bH {
		goto dk
	}
	ds = bH
dl:
	hE = hC + ds<<1
	if dr == hE {
		goto C
	}
	hF = bH - ds
	if aZ < hF {
		goto dm
	}
	dt = hF
dn:
	if dt <= 0 {
		goto C
	}
	hG = dt << 1
	if hG == 0 {
		goto C
	}
	base.MemoryCopy(m, dr, hE, hG)
C:
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = dr
	hH = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(hH)
	pR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	du = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if du < hH {
		goto do
	}
	dv = du >> 5
dp:
	if 16 <= dv {
		goto dq
	}
	a0 = dv
dr:
	hL = 0
	bI = c + 40
	pU = *(*int32)(unsafe.Add(a, uint32(p)+16))
	hM = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	if hM&2 != 0 {
		goto ds
	}
	hN = pU
dt:
	pV = *(*int32)(unsafe.Add(a, uint32(p)+8))
	hO = base.I32_extend16_s(hM)
	if hO < 0 {
		goto du
	}
	bJ = hO >> 5
dv:
	if hL < bJ {
		goto dw
	}
	dw = bJ
dx:
	hP = hN + dw<<1
	if bI == hP {
		goto D
	}
	hQ = bJ - dw
	if a0 < hQ {
		goto dy
	}
	hR = hQ
dz:
	hS = 0
	if hS <= a0 {
		goto dA
	}
	dx = hS
dB:
	if dx <= 0 {
		goto D
	}
	hT = dx << 1
	if hT == 0 {
		goto D
	}
	base.MemoryCopy(m, bI, hP, hT)
D:
	*(*int32)(unsafe.Add(a, uint32(aG))) = bI
	pW = 0
	*(*uint16)(unsafe.Add(a, uint32(bI+a0<<1))) = uint16(pW)
	goto df
dg:
	hC = b + 14
	goto dh
di:
	bH = pQ
	goto dj
dk:
	ds = aZ
	goto dl
dm:
	dt = aZ
	goto dn
do:
	dv = pR
	goto dp
dq:
	hI = 14
	pS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if du&2 != 0 {
		goto dC
	}
	hJ = pS
dD:
	pT = int32(*(*uint16)(unsafe.Add(a, uint32(hJ)+28)))
	if pT&64512 == 55296 {
		goto dE
	}
	hK = 15
dF:
	a0 = hK
	goto dr
dC:
	hJ = b + hI
	goto dD
dE:
	hK = hI
	goto dF
ds:
	hN = b + 14
	goto dt
du:
	bJ = pV
	goto dv
dw:
	dw = hL
	goto dx
dy:
	hR = a0
	goto dz
dA:
	dx = hR
	goto dB
al:
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	goto z
y:
	qw = m.G0
	bR = qw - 16
	m.G0 = bR
	if c != 0 {
		goto dG
	}
dH:
	m.G0 = bR + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = 65799
	l = 0
	goto b
cF:
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[85]))))
	dA = pY & 1
	goto ae
cG:
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+-8192)>>5))+uint32(_consts[89]))))
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ<<2)+uint32(_consts[90])))
	dA = int32(uint32(p0)>>(uint(K)%32)) & 1
	goto ae
o:
	ir = ai - d
	if ir <= 65535 {
		goto dI
	}
	qo = m.G0
	bP = qo - 16
	m.G0 = bP
	if c != 0 {
		goto dJ
	}
dK:
	m.G0 = bP + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = 8
	l = 0
	goto b
cH:
	dD = p1
	goto cI
cP:
	if bM != -1 {
		goto y
	}
	goto o
cJ:
	hZ = b + 14
	goto cK
cL:
	h1 = 0
	if ai != dE {
		dG = 1
		dH = h1
		goto cM
	}
	dM = h1
	goto cQ
cN:
	aI = dH
	dI = dE
	dJ = h0 + 2
	h2 = dG
dL:
	if uint32(dD) <= uint32(dI) {
		goto o
	}
	h3 = int32(*(*uint16)(unsafe.Add(a, uint32(dJ))))
	if 9 < uint32((h3-48)&65535) {
		goto o
	}
	p3 = base.B2i32(214748363 < aI)
	if 214748363 < aI {
		goto dM
	}
	dK = aI*10 + h3 - 48
dN:
	if 214748363 < aI {
		goto dO
	}
	dL = h2
dP:
	h4 = dI + 1
	if ai != h4 {
		aI = dK
		dI = h4
		dJ = dJ + 2
		h2 = dL
		goto dL
	}
	bM = dK
	h5 = dL
	goto cO
dM:
	dK = aI
	goto dN
dO:
	dL = 1
	goto dP
af:
	qe = m.G0
	bN = qe - 16
	m.G0 = bN
	if c != 0 {
		goto dQ
	}
dR:
	m.G0 = bN + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = 8
	l = 0
	goto b
cR:
	if aj <= 0 {
		goto al
	}
	dN = Fn25472(m, aj<<5)
	a = m.M
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
	if dN == 0 {
		goto al
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(L)))
	h8 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if aj < h8 {
		goto dS
	}
	dO = h8
dT:
	dP = aj << 1
	if dO < dP {
		goto dU
	}
	h9 = dP
dV:
	ia = h9 << 4
	if ia != 0 {
		goto dW
	}
dX:
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if p8 != 0 {
		goto dY
	}
dZ:
	qa = 1
	*(*uint8)(unsafe.Add(a, uint32(L)+8)) = uint8(qa)
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = dP
	*(*int32)(unsafe.Add(a, uint32(L))) = dN
	qb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	qc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dQ = qb
	ib = qc
	goto cS
dS:
	dO = aj
	goto dT
dU:
	h9 = dO
	goto dV
dW:
	base.MemoryCopy(m, dN, h7, ia)
	goto dX
dY:
	Fn25474(m, h7)
	a = m.M
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	goto dZ
dQ:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	if d < 16 {
		a2 = d
		goto am
	}
	ic = 15
	id = d - ic
	qf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dR = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if dR < 0 {
		goto d0
	}
	ie = dR >> 5
d1:
	if uint32(ie) <= uint32(id) {
		a2 = ic
		goto am
	}
	ig = 14
	qg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dR&2 != 0 {
		goto d2
	}
	ih = qg
d3:
	qh = int32(*(*uint16)(unsafe.Add(a, uint32(id<<1+ih))))
	if qh&64512 == 56320 {
		goto d4
	}
	ii = 15
d5:
	a2 = ii
am:
	ij = 8
	ik = b + ij
	dS = c + ij
	Fn26735(m, ik, d-a2, a2, dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = dS
	il = 0
	*(*uint16)(unsafe.Add(a, uint32(dS+a2<<1))) = uint16(il)
	qi = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dT = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if dT < il {
		goto d6
	}
	dU = dT >> 5
d7:
	im = dU - d
	if im < 16 {
		bO = im
		goto an
	}
	in = d + 14
	if uint32(dU) <= uint32(in) {
		bO = 15
		goto an
	}
	io = 14
	qj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dT&2 != 0 {
		goto d8
	}
	ip = qj
d9:
	qk = int32(*(*uint16)(unsafe.Add(a, uint32(in<<1+ip))))
	if qk&64512 == 55296 {
		goto ea
	}
	iq = 15
eb:
	bO = iq
an:
	dV = c + 40
	Fn26735(m, ik, d, bO, dV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = dV
	ql = 0
	*(*uint16)(unsafe.Add(a, uint32(dV+bO<<1))) = uint16(ql)
	goto dR
d0:
	ie = qf
	goto d1
d2:
	ih = b + ig
	goto d3
d4:
	ii = ig
	goto d5
d6:
	dU = qi
	goto d7
d8:
	ip = b + io
	goto d9
ea:
	iq = io
	goto eb
dI:
	qm = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(qm)
	Fn25671(m, b, 8, d, ir, 0, e)
	a = m.M
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	goto z
dJ:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	if d < 16 {
		a3 = d
		goto ao
	}
	is = 15
	it = d - is
	qp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dW = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if dW < 0 {
		goto ec
	}
	iu = dW >> 5
ed:
	if uint32(iu) <= uint32(it) {
		a3 = is
		goto ao
	}
	iv = 14
	qq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dW&2 != 0 {
		goto ee
	}
	iw = qq
ef:
	qr = int32(*(*uint16)(unsafe.Add(a, uint32(it<<1+iw))))
	if qr&64512 == 56320 {
		goto eg
	}
	ix = 15
eh:
	a3 = ix
ao:
	iy = 8
	iz = b + iy
	dX = c + iy
	Fn26735(m, iz, d-a3, a3, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = dX
	iA = 0
	*(*uint16)(unsafe.Add(a, uint32(dX+a3<<1))) = uint16(iA)
	qs = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dY = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if dY < iA {
		goto ei
	}
	dZ = dY >> 5
ej:
	iB = dZ - d
	if iB < 16 {
		bQ = iB
		goto ap
	}
	iC = d + 14
	if uint32(dZ) <= uint32(iC) {
		bQ = 15
		goto ap
	}
	iD = 14
	qt = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dY&2 != 0 {
		goto ek
	}
	iE = qt
el:
	qu = int32(*(*uint16)(unsafe.Add(a, uint32(iC<<1+iE))))
	if qu&64512 == 55296 {
		goto em
	}
	iF = 15
en:
	bQ = iF
ap:
	d0 = c + 40
	Fn26735(m, iz, d, bQ, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+8)) = d0
	qv = 0
	*(*uint16)(unsafe.Add(a, uint32(d0+bQ<<1))) = uint16(qv)
	goto dK
ec:
	iu = qp
	goto ed
ee:
	iw = b + iv
	goto ef
eg:
	ix = iv
	goto eh
ei:
	dZ = qs
	goto ej
ek:
	iE = b + iD
	goto el
em:
	iF = iD
	goto en
dG:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	if d < 16 {
		a4 = d
		goto aq
	}
	iG = 15
	iH = d - iG
	qx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d1 = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if d1 < 0 {
		goto eo
	}
	iI = d1 >> 5
ep:
	if uint32(iI) <= uint32(iH) {
		a4 = iG
		goto aq
	}
	iJ = 14
	qy = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d1&2 != 0 {
		goto eq
	}
	iK = qy
er:
	qz = int32(*(*uint16)(unsafe.Add(a, uint32(iH<<1+iK))))
	if qz&64512 == 56320 {
		goto es
	}
	iL = 15
et:
	a4 = iL
aq:
	iM = 8
	iN = b + iM
	d2 = c + iM
	Fn26735(m, iN, d-a4, a4, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = d2
	iO = 0
	*(*uint16)(unsafe.Add(a, uint32(d2+a4<<1))) = uint16(iO)
	qA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d3 = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if d3 < iO {
		goto eu
	}
	d4 = d3 >> 5
ev:
	iP = d4 - d
	if iP < 16 {
		bS = iP
		goto ar
	}
	iQ = d + 14
	if uint32(d4) <= uint32(iQ) {
		bS = 15
		goto ar
	}
	iR = 14
	qB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d3&2 != 0 {
		goto ew
	}
	iS = qB
ex:
	qC = int32(*(*uint16)(unsafe.Add(a, uint32(iQ<<1+iS))))
	if qC&64512 == 55296 {
		goto ey
	}
	iT = 15
ez:
	bS = iT
ar:
	d5 = c + 40
	Fn26735(m, iN, d, bS, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = d5
	qD = 0
	*(*uint16)(unsafe.Add(a, uint32(d5+bS<<1))) = uint16(qD)
	goto dH
eo:
	iI = qx
	goto ep
eq:
	iK = b + iJ
	goto er
es:
	iL = iJ
	goto et
eu:
	d4 = qA
	goto ev
ew:
	iS = b + iR
	goto ex
ey:
	iT = iR
	goto ez
cT:
	iV = qF
	goto cU
cW:
	if uint32((bU-8234)&65535) < 65508 {
		a5 = aJ
		goto q
	}
	if 24 <= uint32((bU-8208)&65535) {
		goto cX
	}
	a5 = aJ
	goto q
cY:
	ea = qH
	goto cZ
c0:
	if c != 0 {
		goto eA
	}
eB:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65801
	l = 0
	goto b
eA:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a6
	eb = c + 8
	qI = *(*int32)(unsafe.Add(a, uint32(p)+16))
	i1 = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	if i1&2 != 0 {
		goto eC
	}
	i2 = qI
eD:
	qJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	i3 = base.I32_extend16_s(i1)
	if i3 < 0 {
		goto eE
	}
	bW = i3 >> 5
eF:
	if a6 < bW {
		goto eG
	}
	ec = bW
eH:
	i4 = i2 + ec<<1
	if eb == i4 {
		goto E
	}
	i5 = bW - ec
	if a6 < i5 {
		goto eI
	}
	ed = i5
eJ:
	if ed <= 0 {
		goto E
	}
	i6 = ed << 1
	if i6 == 0 {
		goto E
	}
	base.MemoryCopy(m, eb, i4, i6)
E:
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = eb
	i7 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(i7)
	qK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ee = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if ee < i7 {
		goto eK
	}
	ef = ee >> 5
eL:
	if 16 <= ef {
		goto eM
	}
	a7 = ef
eN:
	jb = 0
	bX = c + 40
	qN = *(*int32)(unsafe.Add(a, uint32(p)+16))
	jc = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	if jc&2 != 0 {
		goto eO
	}
	jd = qN
eP:
	qO = *(*int32)(unsafe.Add(a, uint32(p)+8))
	je = base.I32_extend16_s(jc)
	if je < 0 {
		goto eQ
	}
	bY = je >> 5
eR:
	if jb < bY {
		goto eS
	}
	eg = bY
eT:
	jf = jd + eg<<1
	if bX == jf {
		goto F
	}
	jg = bY - eg
	if a7 < jg {
		goto eU
	}
	jh = jg
eV:
	ji = 0
	if ji <= a7 {
		goto eW
	}
	eh = ji
eX:
	if eh <= 0 {
		goto F
	}
	jj = eh << 1
	if jj == 0 {
		goto F
	}
	base.MemoryCopy(m, bX, jf, jj)
F:
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = bX
	qP = 0
	*(*uint16)(unsafe.Add(a, uint32(bX+a7<<1))) = uint16(qP)
	goto eB
eC:
	i2 = b + 14
	goto eD
eE:
	bW = qJ
	goto eF
eG:
	ec = a6
	goto eH
eI:
	ed = a6
	goto eJ
eK:
	ef = qK
	goto eL
eM:
	i8 = 14
	qL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ee&2 != 0 {
		goto eY
	}
	i9 = qL
eZ:
	qM = int32(*(*uint16)(unsafe.Add(a, uint32(i9)+28)))
	if qM&64512 == 55296 {
		goto e0
	}
	ja = 15
e1:
	a7 = ja
	goto eN
eY:
	i9 = b + i8
	goto eZ
e0:
	ja = i8
	goto e1
eO:
	jd = b + 14
	goto eP
eQ:
	bY = qO
	goto eR
eS:
	eg = jb
	goto eT
eU:
	jh = a7
	goto eV
eW:
	eh = jh
	goto eX
c3:
	jA = bV + 1
	jB = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	eo = base.I32_extend16_s(jB)
	if jB&17 != 0 {
		b1 = 0
		goto as
	}
	if eo&2 != 0 {
		b1 = b + 14
		goto as
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b1 = qZ
as:
	q0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if eo < 0 {
		goto e2
	}
	jC = eo >> 5
e3:
	q1 = Fn25774(m, b1+jA<<1, jC-jA)
	a = m.M
	f = (q1 - b1) >> 1
	q2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ep = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if ep < 0 {
		goto e4
	}
	aK = ep >> 5
e5:
	if base.B2i32(aK <= f)|base.B2i32(uint32(aK) <= uint32(f)) != 0 {
		aL = f
		goto at
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ep&2 != 0 {
		goto e6
	}
	jD = q3
e7:
	eq = f<<1 + jD
	er = f
e8:
	q4 = int32(*(*uint16)(unsafe.Add(a, uint32(eq))))
	if uint32((q4&65503-91)&65535) < 65510 {
		aL = er
		goto at
	}
	es = er + 1
	if base.B2i32(es < aK)&base.B2i32(uint32(es) < uint32(aK)) != 0 {
		eq = eq + 2
		er = es
		goto e8
	}
	aL = aK
at:
	jE = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	et = base.I32_extend16_s(jE)
	if jE&17 != 0 {
		b2 = 0
		goto au
	}
	if et&2 != 0 {
		b2 = b + 14
		goto au
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b2 = q5
au:
	q6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if et < 0 {
		goto e9
	}
	jF = et >> 5
fa:
	q7 = Fn25774(m, b2+aL<<1, jF-aL)
	a = m.M
	y = (q7 - b2) >> 1
	q8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eu = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if eu < 0 {
		goto fb
	}
	ev = eu >> 5
fc:
	if y == ev {
		goto fd
	}
	if aL == f {
		goto av
	}
	if uint32(ev) <= uint32(y) {
		goto av
	}
	re = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eu&2 != 0 {
		goto fe
	}
	jM = re
ff:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1+jM))))
	if aM == 44 {
		goto aw
	}
	if aM == 125 {
		goto aw
	}
av:
	rf = m.G0
	b5 = rf - 16
	m.G0 = b5
	if c != 0 {
		goto fg
	}
fh:
	m.G0 = b5 + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = 65799
	l = 0
	goto b
ah:
	qR = m.G0
	bZ = qR - 16
	m.G0 = bZ
	if c != 0 {
		goto fi
	}
fj:
	m.G0 = bZ + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = 65799
	l = 0
	goto b
c1:
	jk = ei
	goto c2
fi:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	if d < 16 {
		a8 = d
		goto ax
	}
	jm = 15
	jn = d - jm
	qS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ej = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if ej < 0 {
		goto fk
	}
	jo = ej >> 5
fl:
	if uint32(jo) <= uint32(jn) {
		a8 = jm
		goto ax
	}
	jp = 14
	qT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ej&2 != 0 {
		goto fm
	}
	jq = qT
fn:
	qU = int32(*(*uint16)(unsafe.Add(a, uint32(jn<<1+jq))))
	if qU&64512 == 56320 {
		goto fo
	}
	jr = 15
fp:
	a8 = jr
ax:
	js = 8
	jt = b + js
	ek = c + js
	Fn26735(m, jt, d-a8, a8, ek)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = ek
	ju = 0
	*(*uint16)(unsafe.Add(a, uint32(ek+a8<<1))) = uint16(ju)
	qV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	el = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if el < ju {
		goto fq
	}
	em = el >> 5
fr:
	jv = em - d
	if jv < 16 {
		b0 = jv
		goto ay
	}
	jw = d + 14
	if uint32(em) <= uint32(jw) {
		b0 = 15
		goto ay
	}
	jx = 14
	qW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if el&2 != 0 {
		goto fs
	}
	jy = qW
ft:
	qX = int32(*(*uint16)(unsafe.Add(a, uint32(jw<<1+jy))))
	if qX&64512 == 55296 {
		goto fu
	}
	jz = 15
fv:
	b0 = jz
ay:
	en = c + 40
	Fn26735(m, jt, d, b0, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = en
	qY = 0
	*(*uint16)(unsafe.Add(a, uint32(en+b0<<1))) = uint16(qY)
	goto fj
fk:
	jo = qS
	goto fl
fm:
	jq = b + jp
	goto fn
fo:
	jr = jp
	goto fp
fq:
	em = qV
	goto fr
fs:
	jy = b + jx
	goto ft
fu:
	jz = jx
	goto fv
e2:
	jC = q0
	goto e3
e4:
	aK = q2
	goto e5
e6:
	jD = ei
	goto e7
e9:
	jF = q6
	goto fa
fb:
	ev = q8
	goto fc
fd:
	a9 = 0
	q9 = m.G0
	b3 = q9 - 16
	m.G0 = b3
	if c != 0 {
		goto fw
	}
fx:
	m.G0 = b3 + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = 65801
	l = a9
	goto b
fw:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a9
	jG = 8
	jH = b + jG
	ew = 0
	ex = c + jG
	Fn26735(m, jH, ew, a9, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = ex
	*(*uint16)(unsafe.Add(a, uint32(ex))) = uint16(ew)
	ra = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ey = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if ey < ew {
		goto fy
	}
	ez = ey >> 5
fz:
	jI = ez - a9
	if jI < 16 {
		b4 = jI
		goto az
	}
	if uint32(ez) <= 14 {
		b4 = 15
		goto az
	}
	jJ = 14
	rb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ey&2 != 0 {
		goto fA
	}
	jK = rb
fB:
	rc = int32(*(*uint16)(unsafe.Add(a, uint32(28+jK))))
	if rc&64512 == 55296 {
		goto fC
	}
	jL = 15
fD:
	b4 = jL
az:
	eA = c + 40
	Fn26735(m, jH, a9, b4, eA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = eA
	rd = 0
	*(*uint16)(unsafe.Add(a, uint32(eA+b4<<1))) = uint16(rd)
	goto fx
fy:
	ez = ra
	goto fz
fA:
	jK = b + jJ
	goto fB
fC:
	jL = jJ
	goto fD
aw:
	eG = aL - f
	if 65536 <= eG {
		goto fE
	}
	switch eG - 6 {
	case 0:
		goto fF
	default:
	case 7:
		goto fG
	}
fH:
	r3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	r5 = 1
	*(*uint16)(unsafe.Add(a, uint32(r4+n<<4)+10)) = uint16(r5)
	goto A
fe:
	jM = ei
	goto ff
fg:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	if d < 16 {
		ba = d
		goto aA
	}
	jN = 15
	jO = d - jN
	rg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eB = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if eB < 0 {
		goto fI
	}
	jP = eB >> 5
fJ:
	if uint32(jP) <= uint32(jO) {
		ba = jN
		goto aA
	}
	jQ = 14
	rh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eB&2 != 0 {
		goto fK
	}
	jR = rh
fL:
	ri = int32(*(*uint16)(unsafe.Add(a, uint32(jO<<1+jR))))
	if ri&64512 == 56320 {
		goto fM
	}
	jS = 15
fN:
	ba = jS
aA:
	jT = 8
	jU = b + jT
	eC = c + jT
	Fn26735(m, jU, d-ba, ba, eC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = eC
	jV = 0
	*(*uint16)(unsafe.Add(a, uint32(eC+ba<<1))) = uint16(jV)
	rj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eD = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if eD < jV {
		goto fO
	}
	eE = eD >> 5
fP:
	jW = eE - d
	if jW < 16 {
		b6 = jW
		goto aB
	}
	jX = d + 14
	if uint32(eE) <= uint32(jX) {
		b6 = 15
		goto aB
	}
	jY = 14
	rk = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eD&2 != 0 {
		goto fQ
	}
	jZ = rk
fR:
	rl = int32(*(*uint16)(unsafe.Add(a, uint32(jX<<1+jZ))))
	if rl&64512 == 55296 {
		goto fS
	}
	j0 = 15
fT:
	b6 = j0
aB:
	eF = c + 40
	Fn26735(m, jU, d, b6, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = eF
	rm = 0
	*(*uint16)(unsafe.Add(a, uint32(eF+b6<<1))) = uint16(rm)
	goto fh
fI:
	jP = rg
	goto fJ
fK:
	jR = b + jQ
	goto fL
fM:
	jS = jQ
	goto fN
fO:
	eE = rj
	goto fP
fQ:
	jZ = b + jY
	goto fR
fS:
	j0 = jY
	goto fT
fE:
	rn = m.G0
	b7 = rn - 16
	m.G0 = b7
	if c != 0 {
		goto fU
	}
fV:
	m.G0 = b7 + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = 8
	l = 0
	goto b
fU:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	if d < 16 {
		bb = d
		goto aC
	}
	j1 = 15
	j2 = d - j1
	ro = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eH = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if eH < 0 {
		goto fW
	}
	j3 = eH >> 5
fX:
	if uint32(j3) <= uint32(j2) {
		bb = j1
		goto aC
	}
	j4 = 14
	rp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eH&2 != 0 {
		goto fY
	}
	j5 = rp
fZ:
	rq = int32(*(*uint16)(unsafe.Add(a, uint32(j2<<1+j5))))
	if rq&64512 == 56320 {
		goto f0
	}
	j6 = 15
f1:
	bb = j6
aC:
	j7 = 8
	j8 = b + j7
	eI = c + j7
	Fn26735(m, j8, d-bb, bb, eI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b7)+12)) = eI
	j9 = 0
	*(*uint16)(unsafe.Add(a, uint32(eI+bb<<1))) = uint16(j9)
	rr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eJ = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if eJ < j9 {
		goto f2
	}
	eK = eJ >> 5
f3:
	ka = eK - d
	if ka < 16 {
		b8 = ka
		goto aD
	}
	kb = d + 14
	if uint32(eK) <= uint32(kb) {
		b8 = 15
		goto aD
	}
	kc = 14
	rs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eJ&2 != 0 {
		goto f4
	}
	kd = rs
f5:
	rt = int32(*(*uint16)(unsafe.Add(a, uint32(kb<<1+kd))))
	if rt&64512 == 55296 {
		goto f6
	}
	ke = 15
f7:
	b8 = ke
aD:
	eL = c + 40
	Fn26735(m, j8, d, b8, eL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = eL
	ru = 0
	*(*uint16)(unsafe.Add(a, uint32(eL+b8<<1))) = uint16(ru)
	goto fV
fW:
	j3 = ro
	goto fX
fY:
	j5 = b + j4
	goto fZ
f0:
	j6 = j4
	goto f1
f2:
	eK = rr
	goto f3
f4:
	kd = b + kc
	goto f5
f6:
	ke = kc
	goto f7
f8:
	kL = 2
	sj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	*(*uint16)(unsafe.Add(a, uint32(sk+n<<4)+10)) = uint16(kL)
	if aM == 125 {
		goto B
	}
	z = y + 1
	kM = 0
	sl = m.G0
	b9 = sl - 16
	m.G0 = b9
	sm = *(*int32)(unsafe.Add(a, uint32(e)))
	if kM < sm {
		au = kM
		goto k
	}
	kN = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	eS = base.I32_extend16_s(kN)
	if kN&17 != 0 {
		ca = 0
		goto aE
	}
	if eS&2 != 0 {
		ca = b + 14
		goto aE
	}
	sn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ca = sn
aE:
	eT = ca + z<<1
	so = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if eS < 0 {
		goto f9
	}
	kO = eS >> 5
ga:
	eU = kO - z
	if eU <= 0 {
		bc = eT
		goto t
	}
	kP = 1
	aN = eT
	kQ = eU + kP
gb:
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	if 256 <= uint32(cb) {
		goto gc
	}
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+uint32(_consts[85]))))
	if sp&4 == 0 {
		bc = aN
		goto t
	}
gd:
	kR = 1
	kS = kQ - kR
	if kR < kS {
		aN = aN + 2
		kQ = kS
		goto gb
	}
	bc = eT + eU<<(uint(kP)%32)
t:
	kT = bc - ca
	cc = kT >> 1
	sq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cd = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if cd < 0 {
		goto ge
	}
	bd = cd >> 5
gf:
	if cc == bd {
		goto aF
	}
	if uint32(bd) <= uint32(cc) {
		goto h
	}
	sr = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cd&2 != 0 {
		goto gg
	}
	kU = sr
gh:
	ss = int32(*(*uint16)(unsafe.Add(a, uint32(kU+kT))))
	if ss == 125 {
		goto aF
	}
	if bd <= cc {
		goto h
	}
	ce = b + 14
	kV = cd
	k = cc
	cf = bd
gi:
	st = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if kV&2 != 0 {
		goto gj
	}
	kW = st
gk:
	be = k
	eV = k<<1 + kW
gl:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(eV))))
	if uint32(aO) <= 47 {
		goto gm
	}
	if uint32(aO) < 58 {
		goto u
	}
	if aO == 69 {
		goto u
	}
	if aO == 8734 {
		goto u
	}
	if aO != 101 {
		P = be
		goto G
	}
u:
	eW = be + 1
	if base.B2i32(eW < cf)&base.B2i32(uint32(eW) < uint32(cf)) != 0 {
		be = eW
		eV = eV + 2
		goto gl
	}
	P = cf
G:
	if P == k {
		goto h
	}
	if 65536 <= P-k {
		goto gn
	}
	Fn25673(m, b, k, P, 1, c, e)
	a = m.M
	sC = m.ExcPending
	if sC != 0 {
		goto a
	}
	lc = 0
	sD = *(*int32)(unsafe.Add(a, uint32(e)))
	if lc < sD {
		au = lc
		goto k
	}
	ld = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	e2 = base.I32_extend16_s(ld)
	if ld&17 != 0 {
		ci = 0
		goto aG
	}
	if e2&2 != 0 {
		ci = ce
		goto aG
	}
	sE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ci = sE
aG:
	e3 = ci + P<<1
	sF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e2 < 0 {
		goto gp
	}
	le = e2 >> 5
gq:
	e4 = le - P
	if e4 <= 0 {
		bg = e3
		goto v
	}
	lf = 1
	aP = e3
	lg = e4 + lf
gr:
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	if 256 <= uint32(cj) {
		goto gs
	}
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+uint32(_consts[85]))))
	if sG&4 == 0 {
		bg = aP
		goto v
	}
gt:
	lh = 1
	li = lg - lh
	if lh < li {
		aP = aP + 2
		lg = li
		goto gr
	}
	bg = e3 + e4<<(uint(lf)%32)
v:
	lj = bg - ci
	ck = lj >> 1
	sH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e5 = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if e5 < 0 {
		goto gu
	}
	e6 = e5 >> 5
gv:
	if ck == e6 {
		goto h
	}
	if uint32(e6) <= uint32(ck) {
		goto h
	}
	sI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if e5&2 != 0 {
		goto gw
	}
	lk = sI
gx:
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(lk+lj))))
	if e7 == 35 {
		goto aH
	}
	if e7 == 60 {
		goto aH
	}
	if e7 != 8804 {
		goto h
	}
aH:
	sJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < sJ {
		goto aI
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	sK = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if sK <= as {
		goto gy
	}
	fb = as
	lp = Q
gz:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fb + 1
	sR = *(*int32)(unsafe.Add(a, uint32(lp)))
	fc = sR + fb<<4
	*(*int64)(unsafe.Add(a, uint32(fc)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(fc)+4)) = ck
	*(*int32)(unsafe.Add(a, uint32(fc))) = 11
aI:
	lq = 0
	at = Fn25666(m, b, ck+1, lq, E+1, 2, c, e)
	a = m.M
	sS = m.ExcPending
	if sS != 0 {
		goto a
	}
	sT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < sT {
		au = lq
		goto k
	}
	sU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fd = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if fd < 0 {
		goto gA
	}
	fe = fd >> 5
gB:
	if fe == at {
		goto gC
	}
	if uint32(fe) <= uint32(at) {
		goto aJ
	}
	sV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fd&2 != 0 {
		goto gD
	}
	lr = sV
gE:
	sW = int32(*(*uint16)(unsafe.Add(a, uint32(at<<1+lr))))
	if sW != 125 {
		goto aJ
	}
	if 0 < E {
		goto gF
	}
	sX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	sY = *(*int32)(unsafe.Add(a, uint32(sX)))
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	if sZ != 0 {
		goto h
	}
	au = at
k:
	m.G0 = b9 + 16
	aT = au
	bs = kL
	goto r
gG:
	kK = 3
	sh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	*(*uint16)(unsafe.Add(a, uint32(si+n<<4)+10)) = uint16(kK)
	if aM != 125 {
		fz = kK
		goto ak
	}
	goto B
aK:
	if aM == 125 {
		goto B
	}
	fz = kJ
	goto ak
gH:
	kA = 5
	j = 0
	r6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eR = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if eR < j {
		goto gI
	}
	N = eR >> (uint(kA) % 32)
gJ:
	kB = f + 6
	if uint32(N) <= uint32(kB) {
		h = j
		goto c
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eR&2 != 0 {
		goto gK
	}
	O = r7
gL:
	r8 = int32(*(*uint16)(unsafe.Add(a, uint32(O+kB<<1))))
	if r8&65503 != 79 {
		h = j
		goto c
	}
	kC = f + 7
	if uint32(N) <= uint32(kC) {
		h = j
		goto c
	}
	r9 = int32(*(*uint16)(unsafe.Add(a, uint32(O+kC<<1))))
	if r9&65503 != 82 {
		h = j
		goto c
	}
	kD = f + 8
	if uint32(N) <= uint32(kD) {
		h = j
		goto c
	}
	sa = int32(*(*uint16)(unsafe.Add(a, uint32(O+kD<<1))))
	if sa&65503 != 68 {
		h = j
		goto c
	}
	kE = f + 9
	if uint32(N) <= uint32(kE) {
		h = j
		goto c
	}
	sb = int32(*(*uint16)(unsafe.Add(a, uint32(O+kE<<1))))
	if sb&65503 != 73 {
		h = j
		goto c
	}
	kF = f + 10
	if uint32(N) <= uint32(kF) {
		h = j
		goto c
	}
	sc = int32(*(*uint16)(unsafe.Add(a, uint32(O+kF<<1))))
	if sc&65503 != 78 {
		h = j
		goto c
	}
	kG = f + 11
	if uint32(N) <= uint32(kG) {
		h = j
		goto c
	}
	sd = int32(*(*uint16)(unsafe.Add(a, uint32(O+kG<<1))))
	if sd&65503 != 65 {
		h = j
		goto c
	}
	kH = f + 12
	if uint32(N) <= uint32(kH) {
		h = j
		goto c
	}
	se = int32(*(*uint16)(unsafe.Add(a, uint32(O+kH<<1))))
	h = base.B2i32(se&65503 == 76)
c:
	sf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	if h != 0 {
		goto gM
	}
	kI = 1
gN:
	*(*uint16)(unsafe.Add(a, uint32(sg+n<<4)+10)) = uint16(kI)
	if h == 0 {
		goto A
	}
	kJ = kA
	goto aK
fG:
	v = 0
	rV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eQ = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if eQ < v {
		goto gO
	}
	aq = eQ >> 5
gP:
	if uint32(aq) <= uint32(f) {
		w = v
		goto d
	}
	rW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eQ&2 != 0 {
		goto gQ
	}
	ar = rW
gR:
	rX = int32(*(*uint16)(unsafe.Add(a, uint32(ar+f<<1))))
	if rX&65503 != 83 {
		w = v
		goto d
	}
	kv = f + 1
	if uint32(aq) <= uint32(kv) {
		w = v
		goto d
	}
	rY = int32(*(*uint16)(unsafe.Add(a, uint32(ar+kv<<1))))
	if rY&65503 != 69 {
		w = v
		goto d
	}
	kw = f + 2
	if uint32(aq) <= uint32(kw) {
		w = v
		goto d
	}
	rZ = int32(*(*uint16)(unsafe.Add(a, uint32(ar+kw<<1))))
	if rZ&65503 != 76 {
		w = v
		goto d
	}
	kx = f + 3
	if uint32(aq) <= uint32(kx) {
		w = v
		goto d
	}
	r0 = int32(*(*uint16)(unsafe.Add(a, uint32(ar+kx<<1))))
	if r0&65503 != 69 {
		w = v
		goto d
	}
	ky = f + 4
	if uint32(aq) <= uint32(ky) {
		w = v
		goto d
	}
	r1 = int32(*(*uint16)(unsafe.Add(a, uint32(ar+ky<<1))))
	if r1&65503 != 67 {
		w = v
		goto d
	}
	kz = f + 5
	if uint32(aq) <= uint32(kz) {
		w = v
		goto d
	}
	r2 = int32(*(*uint16)(unsafe.Add(a, uint32(ar+kz<<1))))
	w = base.B2i32(r2&65503 == 84)
d:
	if w != 0 {
		goto gH
	}
	goto fH
fF:
	q = 0
	rv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eM = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if eM < q {
		goto gS
	}
	ak = eM >> 5
gT:
	if uint32(ak) <= uint32(f) {
		r = q
		goto e
	}
	rw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eM&2 != 0 {
		goto gU
	}
	al = rw
gV:
	rx = int32(*(*uint16)(unsafe.Add(a, uint32(al+f<<1))))
	if rx&65503 != 67 {
		r = q
		goto e
	}
	kf = f + 1
	if uint32(ak) <= uint32(kf) {
		r = q
		goto e
	}
	ry = int32(*(*uint16)(unsafe.Add(a, uint32(al+kf<<1))))
	if ry&65503 != 72 {
		r = q
		goto e
	}
	kg = f + 2
	if uint32(ak) <= uint32(kg) {
		r = q
		goto e
	}
	rz = int32(*(*uint16)(unsafe.Add(a, uint32(al+kg<<1))))
	if rz&65503 != 79 {
		r = q
		goto e
	}
	kh = f + 3
	if uint32(ak) <= uint32(kh) {
		r = q
		goto e
	}
	rA = int32(*(*uint16)(unsafe.Add(a, uint32(al+kh<<1))))
	if rA&65503 != 73 {
		r = q
		goto e
	}
	ki = f + 4
	if uint32(ak) <= uint32(ki) {
		r = q
		goto e
	}
	rB = int32(*(*uint16)(unsafe.Add(a, uint32(al+ki<<1))))
	if rB&65503 != 67 {
		r = q
		goto e
	}
	kj = f + 5
	if uint32(ak) <= uint32(kj) {
		r = q
		goto e
	}
	rC = int32(*(*uint16)(unsafe.Add(a, uint32(al+kj<<1))))
	r = base.B2i32(rC&65503 == 69)
e:
	if r != 0 {
		goto f8
	}
	s = 0
	rD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eN = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if eN < s {
		goto gW
	}
	am = eN >> 5
gX:
	if uint32(am) <= uint32(f) {
		t = s
		goto f
	}
	rE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eN&2 != 0 {
		goto gY
	}
	an = rE
gZ:
	rF = int32(*(*uint16)(unsafe.Add(a, uint32(an+f<<1))))
	if rF&65503 != 80 {
		t = s
		goto f
	}
	kk = f + 1
	if uint32(am) <= uint32(kk) {
		t = s
		goto f
	}
	rG = int32(*(*uint16)(unsafe.Add(a, uint32(an+kk<<1))))
	if rG&65503 != 76 {
		t = s
		goto f
	}
	kl = f + 2
	if uint32(am) <= uint32(kl) {
		t = s
		goto f
	}
	rH = int32(*(*uint16)(unsafe.Add(a, uint32(an+kl<<1))))
	if rH&65503 != 85 {
		t = s
		goto f
	}
	km = f + 3
	if uint32(am) <= uint32(km) {
		t = s
		goto f
	}
	rI = int32(*(*uint16)(unsafe.Add(a, uint32(an+km<<1))))
	if rI&65503 != 82 {
		t = s
		goto f
	}
	kn = f + 4
	if uint32(am) <= uint32(kn) {
		t = s
		goto f
	}
	rJ = int32(*(*uint16)(unsafe.Add(a, uint32(an+kn<<1))))
	if rJ&65503 != 65 {
		t = s
		goto f
	}
	ko = f + 5
	if uint32(am) <= uint32(ko) {
		t = s
		goto f
	}
	rK = int32(*(*uint16)(unsafe.Add(a, uint32(an+ko<<1))))
	t = base.B2i32(rK&65503 == 76)
f:
	if t != 0 {
		goto gG
	}
	eO = 4
	rL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	u = 0
	rN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eP = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if eP < u {
		goto g0
	}
	ao = eP >> 5
g1:
	if uint32(ao) <= uint32(f) {
		o = u
		goto g
	}
	rO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eP&2 != 0 {
		goto g2
	}
	ap = rO
g3:
	rP = int32(*(*uint16)(unsafe.Add(a, uint32(ap+f<<1))))
	if rP&65503 != 83 {
		o = u
		goto g
	}
	kp = f + 1
	if uint32(ao) <= uint32(kp) {
		o = u
		goto g
	}
	rQ = int32(*(*uint16)(unsafe.Add(a, uint32(ap+kp<<1))))
	if rQ&65503 != 69 {
		o = u
		goto g
	}
	kq = f + 2
	if uint32(ao) <= uint32(kq) {
		o = u
		goto g
	}
	rR = int32(*(*uint16)(unsafe.Add(a, uint32(ap+kq<<1))))
	if rR&65503 != 76 {
		o = u
		goto g
	}
	kr = f + 3
	if uint32(ao) <= uint32(kr) {
		o = u
		goto g
	}
	rS = int32(*(*uint16)(unsafe.Add(a, uint32(ap+kr<<1))))
	if rS&65503 != 69 {
		o = u
		goto g
	}
	ks = f + 4
	if uint32(ao) <= uint32(ks) {
		o = u
		goto g
	}
	rT = int32(*(*uint16)(unsafe.Add(a, uint32(ap+ks<<1))))
	if rT&65503 != 67 {
		o = u
		goto g
	}
	kt = f + 5
	if uint32(ao) <= uint32(kt) {
		o = u
		goto g
	}
	rU = int32(*(*uint16)(unsafe.Add(a, uint32(ap+kt<<1))))
	o = base.B2i32(rU&65503 == 84)
g:
	if o != 0 {
		goto g4
	}
	ku = 1
g5:
	*(*uint16)(unsafe.Add(a, uint32(rM+n<<(uint(eO)%32))+10)) = uint16(ku)
	if o != 0 {
		kJ = eO
		goto aK
	}
	goto A
gS:
	ak = rv
	goto gT
gU:
	al = b + 14
	goto gV
gW:
	am = rD
	goto gX
gY:
	an = b + 14
	goto gZ
g0:
	ao = rN
	goto g1
g2:
	ap = b + 14
	goto g3
g4:
	ku = eO
	goto g5
gO:
	aq = rV
	goto gP
gQ:
	ar = b + 14
	goto gR
gI:
	N = r6
	goto gJ
gK:
	O = b + 14
	goto gL
gM:
	kI = 5
	goto gN
w:
	*(*int32)(unsafe.Add(a, uint32(e))) = cs
	au = 0
	goto k
aF:
	lK = 65799
	if c == 0 {
		cs = lK
		goto w
	}
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bi
	lL = 8
	aQ = b + lL
	fn = c + lL
	tc = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	lM = int32(*(*uint16)(unsafe.Add(a, uint32(aQ)+4)))
	if lM&2 != 0 {
		goto g6
	}
	lN = tc
g7:
	td = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	lO = base.I32_extend16_s(lM)
	if lO < 0 {
		goto g8
	}
	cp = lO >> 5
g9:
	if bi < cp {
		goto ha
	}
	fo = cp
hb:
	lP = lN + fo<<1
	if fn == lP {
		goto H
	}
	lQ = cp - fo
	if bi < lQ {
		goto hc
	}
	fp = lQ
hd:
	if fp <= 0 {
		goto H
	}
	lR = fp << 1
	if lR == 0 {
		goto H
	}
	base.MemoryCopy(m, fn, lP, lR)
H:
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = fn
	lS = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(lS)
	te = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fq = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if fq < lS {
		goto he
	}
	fr = fq >> 5
hf:
	if 16 <= fr {
		goto hg
	}
	bj = fr
hh:
	lW = 0
	cq = c + 40
	th = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	lX = int32(*(*uint16)(unsafe.Add(a, uint32(aQ)+4)))
	if lX&2 != 0 {
		goto hi
	}
	lY = th
hj:
	ti = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	lZ = base.I32_extend16_s(lX)
	if lZ < 0 {
		goto hk
	}
	cr = lZ >> 5
hl:
	if lW < cr {
		goto hm
	}
	fs = cr
hn:
	l7 = lY + fs<<1
	if cq == l7 {
		goto I
	}
	l8 = cr - fs
	if bj < l8 {
		goto ho
	}
	l9 = l8
hp:
	ma = 0
	if ma <= bj {
		goto hq
	}
	ft = ma
hr:
	if ft <= 0 {
		goto I
	}
	mb = ft << 1
	if mb == 0 {
		goto I
	}
	base.MemoryCopy(m, cq, l7, mb)
I:
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = cq
	tj = 0
	*(*uint16)(unsafe.Add(a, uint32(cq+bj<<1))) = uint16(tj)
	cs = lK
	goto w
f9:
	kO = so
	goto ga
gc:
	if uint32((cb-8234)&65535) < 65508 {
		bc = aN
		goto t
	}
	if 24 <= uint32((cb-8208)&65535) {
		goto gd
	}
	bc = aN
	goto t
ge:
	bd = sq
	goto gf
h:
	s4 = m.G0
	cn = s4 - 16
	m.G0 = cn
	if c != 0 {
		goto hs
	}
ht:
	m.G0 = cn + 16
	cs = 65799
	goto w
gg:
	kU = b + 14
	goto gh
gj:
	kW = ce
	goto gk
gm:
	kX = aO - 43
	if 3 < uint32(kX) {
		P = be
		goto G
	}
	if kX != 1 {
		goto u
	}
	P = be
	goto G
gn:
	su = m.G0
	cg = su - 16
	m.G0 = cg
	if c != 0 {
		goto hu
	}
hv:
	m.G0 = cg + 16
	cs = 8
	goto w
hu:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	if k < 16 {
		bf = k
		goto aL
	}
	kY = 15
	kZ = k - kY
	sv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eX = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if eX < 0 {
		goto hw
	}
	k0 = eX >> 5
hx:
	if uint32(k0) <= uint32(kZ) {
		bf = kY
		goto aL
	}
	k1 = 14
	sw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eX&2 != 0 {
		goto hy
	}
	k2 = sw
hz:
	sx = int32(*(*uint16)(unsafe.Add(a, uint32(kZ<<1+k2))))
	if sx&64512 == 56320 {
		goto hA
	}
	k3 = 15
hB:
	bf = k3
aL:
	k4 = 8
	k5 = b + k4
	eY = c + k4
	Fn26735(m, k5, k-bf, bf, eY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = eY
	k6 = 0
	*(*uint16)(unsafe.Add(a, uint32(eY+bf<<1))) = uint16(k6)
	sy = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eZ = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if eZ < k6 {
		goto hC
	}
	e0 = eZ >> 5
hD:
	k7 = e0 - k
	if k7 < 16 {
		ch = k7
		goto aM
	}
	k8 = k + 14
	if uint32(e0) <= uint32(k8) {
		ch = 15
		goto aM
	}
	k9 = 14
	sz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eZ&2 != 0 {
		goto hE
	}
	la = sz
hF:
	sA = int32(*(*uint16)(unsafe.Add(a, uint32(k8<<1+la))))
	if sA&64512 == 55296 {
		goto hG
	}
	lb = 15
hH:
	ch = lb
aM:
	e1 = c + 40
	Fn26735(m, k5, k, ch, e1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+8)) = e1
	sB = 0
	*(*uint16)(unsafe.Add(a, uint32(e1+ch<<1))) = uint16(sB)
	goto hv
hw:
	k0 = sv
	goto hx
hy:
	k2 = b + k1
	goto hz
hA:
	k3 = k1
	goto hB
hC:
	e0 = sy
	goto hD
hE:
	la = b + k9
	goto hF
hG:
	lb = k9
	goto hH
gp:
	le = sF
	goto gq
gs:
	if uint32((cj-8234)&65535) < 65508 {
		bg = aP
		goto v
	}
	if 24 <= uint32((cj-8208)&65535) {
		goto gt
	}
	bg = aP
	goto v
gu:
	e6 = sH
	goto gv
gw:
	lk = ce
	goto gx
aN:
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	goto aI
gy:
	if as <= 0 {
		goto aN
	}
	e8 = Fn25472(m, as<<5)
	a = m.M
	sL = m.ExcPending
	if sL != 0 {
		goto a
	}
	if e8 == 0 {
		goto aN
	}
	ll = *(*int32)(unsafe.Add(a, uint32(Q)))
	lm = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if as < lm {
		goto hI
	}
	e9 = lm
hJ:
	fa = as << 1
	if e9 < fa {
		goto hK
	}
	ln = fa
hL:
	lo = ln << 4
	if lo != 0 {
		goto hM
	}
hN:
	sM = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if sM != 0 {
		goto hO
	}
hP:
	sO = 1
	*(*uint8)(unsafe.Add(a, uint32(Q)+8)) = uint8(sO)
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = fa
	*(*int32)(unsafe.Add(a, uint32(Q))) = e8
	sP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	sQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fb = sQ
	lp = sP
	goto gz
hI:
	e9 = as
	goto hJ
hK:
	ln = e9
	goto hL
hM:
	base.MemoryCopy(m, e8, ll, lo)
	goto hN
hO:
	Fn25474(m, ll)
	a = m.M
	sN = m.ExcPending
	if sN != 0 {
		goto a
	}
	goto hP
gA:
	fe = sU
	goto gB
gC:
	au = at
	goto k
aJ:
	ls = at + 1
	lt = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	ff = base.I32_extend16_s(lt)
	if lt&17 != 0 {
		cl = 0
		goto aO
	}
	if ff&2 != 0 {
		cl = b + 14
		goto aO
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cl = s0
aO:
	s1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ff < 0 {
		goto hQ
	}
	lu = ff >> 5
hR:
	s2 = Fn25774(m, cl+ls<<1, lu-ls)
	a = m.M
	fg = (s2 - cl) >> 1
	s3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fh = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if fh < 0 {
		goto hS
	}
	cm = fh >> 5
hT:
	if base.B2i32(fg < cm)&base.B2i32(uint32(fg) < uint32(cm)) != 0 {
		kV = fh
		k = fg
		cf = cm
		goto gi
	}
	goto h
gD:
	lr = ce
	goto gE
gF:
	au = at
	goto k
hQ:
	lu = s1
	goto hR
hS:
	cm = s3
	goto hT
hs:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	if z < 16 {
		bh = z
		goto aP
	}
	lv = 15
	lw = z - lv
	s5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fi = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if fi < 0 {
		goto hU
	}
	lx = fi >> 5
hV:
	if uint32(lx) <= uint32(lw) {
		bh = lv
		goto aP
	}
	ly = 14
	s6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fi&2 != 0 {
		goto hW
	}
	lz = s6
hX:
	s7 = int32(*(*uint16)(unsafe.Add(a, uint32(lw<<1+lz))))
	if s7&64512 == 56320 {
		goto hY
	}
	lA = 15
hZ:
	bh = lA
aP:
	lB = 8
	lC = b + lB
	fj = c + lB
	Fn26735(m, lC, z-bh, bh, fj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn)+12)) = fj
	lD = 0
	*(*uint16)(unsafe.Add(a, uint32(fj+bh<<1))) = uint16(lD)
	s8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fk = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if fk < lD {
		goto h0
	}
	fl = fk >> 5
h1:
	lE = fl - z
	if lE < 16 {
		co = lE
		goto aQ
	}
	lF = 15
	lG = y + lF
	if uint32(fl) <= uint32(lG) {
		co = lF
		goto aQ
	}
	lH = 14
	s9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fk&2 != 0 {
		goto h2
	}
	lI = s9
h3:
	ta = int32(*(*uint16)(unsafe.Add(a, uint32(lG<<1+lI))))
	if ta&64512 == 55296 {
		goto h4
	}
	lJ = 15
h5:
	co = lJ
aQ:
	fm = c + 40
	Fn26735(m, lC, z, co, fm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn)+8)) = fm
	tb = 0
	*(*uint16)(unsafe.Add(a, uint32(fm+co<<1))) = uint16(tb)
	goto ht
hU:
	lx = s5
	goto hV
hW:
	lz = b + ly
	goto hX
hY:
	lA = ly
	goto hZ
h0:
	fl = s8
	goto h1
h2:
	lI = b + lH
	goto h3
h4:
	lJ = lH
	goto h5
g6:
	lN = b + 14
	goto g7
g8:
	cp = td
	goto g9
ha:
	fo = bi
	goto hb
hc:
	fp = bi
	goto hd
he:
	fr = te
	goto hf
hg:
	lT = 14
	tf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fq&2 != 0 {
		goto h6
	}
	lU = tf
h7:
	tg = int32(*(*uint16)(unsafe.Add(a, uint32(lU)+28)))
	if tg&64512 == 55296 {
		goto h8
	}
	lV = 15
h9:
	bj = lV
	goto hh
h6:
	lU = b + lT
	goto h7
h8:
	lV = lT
	goto h9
hi:
	lY = b + 14
	goto hj
hk:
	cr = ti
	goto hl
hm:
	fs = lW
	goto hn
ho:
	l9 = bj
	goto hp
hq:
	ft = l9
	goto hr
dc:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	if d < 16 {
		bk = d
		goto aR
	}
	mc = 15
	md = d - mc
	tl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fu = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if fu < 0 {
		goto ia
	}
	me = fu >> 5
ib:
	if uint32(me) <= uint32(md) {
		bk = mc
		goto aR
	}
	mf = 14
	tm = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fu&2 != 0 {
		goto ic
	}
	mg = tm
id:
	tn = int32(*(*uint16)(unsafe.Add(a, uint32(md<<1+mg))))
	if tn&64512 == 56320 {
		goto ie
	}
	mh = 15
ig:
	bk = mh
aR:
	mi = 8
	mj = b + mi
	fv = c + mi
	Fn26735(m, mj, d-bk, bk, fv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = fv
	mk = 0
	*(*uint16)(unsafe.Add(a, uint32(fv+bk<<1))) = uint16(mk)
	to = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fw = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if fw < mk {
		goto ih
	}
	fx = fw >> 5
ii:
	ml = fx - d
	if ml < 16 {
		cu = ml
		goto aS
	}
	mm = d + 14
	if uint32(fx) <= uint32(mm) {
		cu = 15
		goto aS
	}
	mn = 14
	tp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fw&2 != 0 {
		goto ij
	}
	mo = tp
ik:
	tq = int32(*(*uint16)(unsafe.Add(a, uint32(mm<<1+mo))))
	if tq&64512 == 55296 {
		goto il
	}
	mp = 15
im:
	cu = mp
aS:
	fy = c + 40
	Fn26735(m, mj, d, cu, fy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ct)+8)) = fy
	tr = 0
	*(*uint16)(unsafe.Add(a, uint32(fy+cu<<1))) = uint16(tr)
	goto dd
ia:
	me = tl
	goto ib
ic:
	mg = b + mf
	goto id
ie:
	mh = mf
	goto ig
ih:
	fx = to
	goto ii
ij:
	mo = b + mn
	goto ik
il:
	mp = mn
	goto im
c5:
	aT = y
	bs = 1
	goto r
aT:
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	br = B
	goto s
c6:
	fB = mr
	goto c7
c8:
	B = g
	av = mr
	mt = tx
	R = fA
	mu = ms
	mv = fB
	aw = cw
in:
	aR = B + 1
	if uint32(mv) <= uint32(B) {
		ay = aR
		az = av
		aS = R
		aA = aw
		goto l
	}
	ty = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aw&2 != 0 {
		goto io
	}
	mw = ty
ip:
	mx = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1+mw))))
	switch mx - 123 {
	case 0:
		goto iq
	case 1:
		ay = aR
		az = av
		aS = R
		aA = aw
		goto l
	case 2:
		goto ir
	default:
	}
	if mx != 39 {
		ay = aR
		az = av
		aS = R
		aA = aw
		goto l
	}
	my = 39
	if -1 <= B {
		goto is
	}
	bl = 0
it:
	if mt&1 != 0 {
		goto iu
	}
	mz = mu
iv:
	fC = mz - bl
	tz = *(*int32)(unsafe.Add(a, uint32(A)+16))
	mA = int32(*(*uint16)(unsafe.Add(a, uint32(A)+4)))
	if mA&2 != 0 {
		goto iw
	}
	fD = tz
ix:
	tA = *(*int32)(unsafe.Add(a, uint32(A)+8))
	mB = base.I32_extend16_s(mA)
	if mB < 0 {
		goto iy
	}
	cx = mB >> 5
iz:
	if bl < cx {
		goto iA
	}
	mC = cx
iB:
	mD = 0
	if mD <= bl {
		goto iC
	}
	fE = mD
iD:
	mE = 0
	tB = m.G0
	fF = tB - 16
	m.G0 = fF
	*(*uint16)(unsafe.Add(a, uint32(fF)+14)) = uint16(my)
	mF = cx - fE
	if fC < mF {
		goto iE
	}
	mG = mF
iF:
	mH = 0
	if mH <= fC {
		goto iG
	}
	fG = mH
iH:
	if fG <= 0 {
		cz = mE
		goto aU
	}
	mI = fG << 1
	cy = fD + fE<<1
iI:
	tC = int32(*(*uint16)(unsafe.Add(a, uint32(cy))))
	if my == tC {
		goto iJ
	}
	mJ = 2
	mK = mI - mJ
	if mK != 0 {
		mI = mK
		cy = cy + mJ
		goto iI
	}
	cz = mE
aU:
	m.G0 = fF + 16
	if cz != 0 {
		goto iK
	}
	fH = -1
iL:
	if 0 <= fH {
		goto iM
	}
	tD = m.G0
	cA = tD - 16
	m.G0 = cA
	if c != 0 {
		goto iN
	}
iO:
	m.G0 = cA + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = 65799
	goto aj
l:
	fW = base.I32_extend16_s(aA)
	nm = fW >> 5
	t4 = base.B2i32(fW < 0)
	if fW < 0 {
		goto iP
	}
	fX = nm
iQ:
	if ay < fX {
		B = ay
		av = az
		mt = t4
		R = aS
		mu = nm
		mv = fX
		aw = aA
		goto in
	}
	goto c9
iM:
	t2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t3 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	ay = fH + 1
	az = t2
	aS = R
	aA = t3
	goto l
ir:
	if 0 < R {
		goto iR
	}
	m0 = B - g
	if 65536 <= m0 {
		goto iS
	}
	tT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < tT {
		br = B
		goto s
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+80))
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	tU = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if tU <= ax {
		goto iT
	}
	fV = ax
	nk = S
iU:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fV + 1
	t1 = *(*int32)(unsafe.Add(a, uint32(nk)))
	bo = t1 + fV<<4
	nl = 0
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = nl
	*(*uint16)(unsafe.Add(a, uint32(bo)+10)) = uint16(nl)
	*(*uint16)(unsafe.Add(a, uint32(bo)+8)) = uint16(m0)
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(bo))) = 10
	br = B
	goto s
iq:
	ay = aR
	az = av
	aS = R + 1
	aA = aw
	goto l
io:
	mw = b + 14
	goto ip
is:
	bl = aR
	goto it
iu:
	mz = av
	goto iv
iw:
	fD = b + 14
	goto ix
iy:
	cx = tA
	goto iz
iA:
	mC = bl
	goto iB
iC:
	fE = mC
	goto iD
iE:
	mG = fC
	goto iF
iG:
	fG = mG
	goto iH
iJ:
	cz = cy
	goto aU
iK:
	fH = (cz - fD) >> 1
	goto iL
iN:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	if g < 16 {
		bm = g
		goto aV
	}
	mL = 15
	mM = g - mL
	tE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fI = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if fI < 0 {
		goto iV
	}
	mN = fI >> 5
iW:
	if uint32(mN) <= uint32(mM) {
		bm = mL
		goto aV
	}
	mO = 14
	tF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fI&2 != 0 {
		goto iX
	}
	mP = tF
iY:
	tG = int32(*(*uint16)(unsafe.Add(a, uint32(mM<<1+mP))))
	if tG&64512 == 56320 {
		goto iZ
	}
	mQ = 15
i0:
	bm = mQ
aV:
	mR = 8
	mS = b + mR
	fJ = c + mR
	Fn26735(m, mS, g-bm, bm, fJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = fJ
	mT = 0
	*(*uint16)(unsafe.Add(a, uint32(fJ+bm<<1))) = uint16(mT)
	tH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fK = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if fK < mT {
		goto i1
	}
	fL = fK >> 5
i2:
	mU = fL - g
	if mU < 16 {
		cB = mU
		goto aW
	}
	mV = 15
	mW = y + mV
	if uint32(fL) <= uint32(mW) {
		cB = mV
		goto aW
	}
	mX = 14
	tI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fK&2 != 0 {
		goto i3
	}
	mY = tI
i4:
	tJ = int32(*(*uint16)(unsafe.Add(a, uint32(mW<<1+mY))))
	if tJ&64512 == 55296 {
		goto i5
	}
	mZ = 15
i6:
	cB = mZ
aW:
	fM = c + 40
	Fn26735(m, mS, g, cB, fM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cA)+8)) = fM
	tK = 0
	*(*uint16)(unsafe.Add(a, uint32(fM+cB<<1))) = uint16(tK)
	goto iO
iV:
	mN = tE
	goto iW
iX:
	mP = b + mO
	goto iY
iZ:
	mQ = mO
	goto i0
i1:
	fL = tH
	goto i2
i3:
	mY = b + mX
	goto i4
i5:
	mZ = mX
	goto i6
iR:
	ay = aR
	az = av
	aS = R - 1
	aA = aw
	goto l
iS:
	tL = m.G0
	cC = tL - 16
	m.G0 = cC
	if c != 0 {
		goto i7
	}
i8:
	m.G0 = cC + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = 8
	goto aj
i7:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	if g < 16 {
		bn = g
		goto aX
	}
	m1 = 15
	m2 = g - m1
	tM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fN = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if fN < 0 {
		goto i9
	}
	m3 = fN >> 5
ja:
	if uint32(m3) <= uint32(m2) {
		bn = m1
		goto aX
	}
	m4 = 14
	tN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fN&2 != 0 {
		goto jb
	}
	m5 = tN
jc:
	tO = int32(*(*uint16)(unsafe.Add(a, uint32(m2<<1+m5))))
	if tO&64512 == 56320 {
		goto jd
	}
	m6 = 15
je:
	bn = m6
aX:
	m7 = 8
	m8 = b + m7
	fO = c + m7
	Fn26735(m, m8, g-bn, bn, fO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+12)) = fO
	m9 = 0
	*(*uint16)(unsafe.Add(a, uint32(fO+bn<<1))) = uint16(m9)
	tP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fP = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if fP < m9 {
		goto jf
	}
	fQ = fP >> 5
jg:
	na = fQ - g
	if na < 16 {
		cD = na
		goto aY
	}
	nb = 15
	nc = y + nb
	if uint32(fQ) <= uint32(nc) {
		cD = nb
		goto aY
	}
	nd = 14
	tQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fP&2 != 0 {
		goto jh
	}
	ne = tQ
ji:
	tR = int32(*(*uint16)(unsafe.Add(a, uint32(nc<<1+ne))))
	if tR&64512 == 55296 {
		goto jj
	}
	nf = 15
jk:
	cD = nf
aY:
	fR = c + 40
	Fn26735(m, m8, g, cD, fR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+8)) = fR
	tS = 0
	*(*uint16)(unsafe.Add(a, uint32(fR+cD<<1))) = uint16(tS)
	goto i8
i9:
	m3 = tM
	goto ja
jb:
	m5 = b + m4
	goto jc
jd:
	m6 = m4
	goto je
jf:
	fQ = tP
	goto jg
jh:
	ne = b + nd
	goto ji
jj:
	nf = nd
	goto jk
iT:
	if ax <= 0 {
		goto aT
	}
	fS = Fn25472(m, ax<<5)
	a = m.M
	tV = m.ExcPending
	if tV != 0 {
		goto a
	}
	if fS == 0 {
		goto aT
	}
	ng = *(*int32)(unsafe.Add(a, uint32(S)))
	nh = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if ax < nh {
		goto jl
	}
	fT = nh
jm:
	fU = ax << 1
	if fT < fU {
		goto jn
	}
	ni = fU
jo:
	nj = ni << 4
	if nj != 0 {
		goto jp
	}
jq:
	tW = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if tW != 0 {
		goto jr
	}
js:
	tY = 1
	*(*uint8)(unsafe.Add(a, uint32(S)+8)) = uint8(tY)
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = fU
	*(*int32)(unsafe.Add(a, uint32(S))) = fS
	tZ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	t0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fV = tZ
	nk = t0
	goto iU
jl:
	fT = ax
	goto jm
jn:
	ni = fT
	goto jo
jp:
	base.MemoryCopy(m, fS, ng, nj)
	goto jq
jr:
	Fn25474(m, ng)
	a = m.M
	tX = m.ExcPending
	if tX != 0 {
		goto a
	}
	goto js
iP:
	fX = az
	goto iQ
da:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bp
	fY = c + 8
	t5 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	nn = int32(*(*uint16)(unsafe.Add(a, uint32(A)+4)))
	if nn&2 != 0 {
		goto jt
	}
	no = t5
ju:
	t6 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	np = base.I32_extend16_s(nn)
	if np < 0 {
		goto jv
	}
	cE = np >> 5
jw:
	if bp < cE {
		goto jx
	}
	fZ = cE
jy:
	nq = no + fZ<<1
	if fY == nq {
		goto J
	}
	nr = cE - fZ
	if bp < nr {
		goto jz
	}
	f0 = nr
jA:
	if f0 <= 0 {
		goto J
	}
	ns = f0 << 1
	if ns == 0 {
		goto J
	}
	base.MemoryCopy(m, fY, nq, ns)
J:
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = fY
	nt = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(nt)
	t7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f1 = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if f1 < nt {
		goto jB
	}
	f2 = f1 >> 5
jC:
	if 16 <= f2 {
		goto jD
	}
	bq = f2
jE:
	nx = 0
	cF = c + 40
	ua = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ny = int32(*(*uint16)(unsafe.Add(a, uint32(A)+4)))
	if ny&2 != 0 {
		goto jF
	}
	nz = ua
jG:
	ub = *(*int32)(unsafe.Add(a, uint32(A)+8))
	nA = base.I32_extend16_s(ny)
	if nA < 0 {
		goto jH
	}
	cG = nA >> 5
jI:
	if nx < cG {
		goto jJ
	}
	f3 = cG
jK:
	nB = nz + f3<<1
	if cF == nB {
		goto K
	}
	nC = cG - f3
	if bq < nC {
		goto jL
	}
	nD = nC
jM:
	nE = 0
	if nE <= bq {
		goto jN
	}
	f4 = nE
jO:
	if f4 <= 0 {
		goto K
	}
	nF = f4 << 1
	if nF == 0 {
		goto K
	}
	base.MemoryCopy(m, cF, nB, nF)
K:
	*(*int32)(unsafe.Add(a, uint32(cv)+8)) = cF
	uc = 0
	*(*uint16)(unsafe.Add(a, uint32(cF+bq<<1))) = uint16(uc)
	goto db
jt:
	no = b + 14
	goto ju
jv:
	cE = t6
	goto jw
jx:
	fZ = bp
	goto jy
jz:
	f0 = bp
	goto jA
jB:
	f2 = t7
	goto jC
jD:
	nu = 14
	t8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if f1&2 != 0 {
		goto jP
	}
	nv = t8
jQ:
	t9 = int32(*(*uint16)(unsafe.Add(a, uint32(nv)+28)))
	if t9&64512 == 55296 {
		goto jR
	}
	nw = 15
jS:
	bq = nw
	goto jE
jP:
	nv = b + nu
	goto jQ
jR:
	nw = nu
	goto jS
jF:
	nz = b + 14
	goto jG
jH:
	cG = ub
	goto jI
jJ:
	f3 = nx
	goto jK
jL:
	nD = bq
	goto jM
jN:
	f4 = nD
	goto jO
aZ:
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	goto ai
c4:
	ue = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if ue <= U {
		goto jT
	}
	nL = nG
	f8 = U
jU:
	nM = 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f8 + nM
	bt = nL + f8<<4
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = 0
	*(*uint16)(unsafe.Add(a, uint32(bt)+10)) = uint16(bs)
	*(*uint16)(unsafe.Add(a, uint32(bt)+8)) = uint16(nM)
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(bt))) = 6
	goto ai
jT:
	if U <= 0 {
		goto aZ
	}
	f5 = Fn25472(m, U<<5)
	a = m.M
	uf = m.ExcPending
	if uf != 0 {
		goto a
	}
	if f5 == 0 {
		goto aZ
	}
	nH = *(*int32)(unsafe.Add(a, uint32(T)))
	nI = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if U < nI {
		goto jV
	}
	f6 = nI
jW:
	f7 = U << 1
	if f6 < f7 {
		goto jX
	}
	nJ = f7
jY:
	nK = nJ << 4
	if nK != 0 {
		goto jZ
	}
j0:
	ug = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if ug != 0 {
		goto j1
	}
j2:
	*(*int32)(unsafe.Add(a, uint32(T))) = f5
	ui = 1
	*(*uint8)(unsafe.Add(a, uint32(T)+8)) = uint8(ui)
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = f7
	uj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	uk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ul = *(*int32)(unsafe.Add(a, uint32(uk)))
	nL = ul
	f8 = uj
	goto jU
jV:
	f6 = U
	goto jW
jX:
	nJ = f6
	goto jY
jZ:
	base.MemoryCopy(m, f5, nH, nK)
	goto j0
j1:
	Fn25474(m, nH)
	a = m.M
	uh = m.ExcPending
	if uh != 0 {
		goto a
	}
	goto j2
bC:
	if base.B2i32(aW == 2)&base.B2i32(aF == 124) == 0 {
		by = x
		goto n
	}
	goto bD
bE:
	if W <= 0 {
		goto U
	}
	f9 = Fn25472(m, W<<5)
	a = m.M
	un = m.ExcPending
	if un != 0 {
		goto a
	}
	if f9 == 0 {
		goto U
	}
	nP = *(*int32)(unsafe.Add(a, uint32(V)))
	nQ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if W < nQ {
		goto j3
	}
	ga = nQ
j4:
	gb = W << 1
	if ga < gb {
		goto j5
	}
	nR = gb
j6:
	nS = nR << 4
	if nS != 0 {
		goto j7
	}
j8:
	uo = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if uo != 0 {
		goto j9
	}
ka:
	*(*int32)(unsafe.Add(a, uint32(V))) = f9
	uq = 1
	*(*uint8)(unsafe.Add(a, uint32(V)+8)) = uint8(uq)
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = gb
	ur = *(*int32)(unsafe.Add(a, uint32(b)+72))
	us = *(*int32)(unsafe.Add(a, uint32(ur)))
	ut = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gc = ut
	nT = us
	goto bF
j3:
	ga = W
	goto j4
j5:
	nR = ga
	goto j6
j7:
	base.MemoryCopy(m, f9, nP, nS)
	goto j8
j9:
	Fn25474(m, nP)
	a = m.M
	up = m.ExcPending
	if up != 0 {
		goto a
	}
	goto ka
bn:
	nV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ux = *(*int32)(unsafe.Add(a, uint32(nV)))
	aa = nV
	gH = ux
	goto N
bo:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cH
	nY = 8
	nZ = b + nY
	gd = 0
	ge = c + nY
	Fn26735(m, nZ, gd, cH, ge)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cI)+12)) = ge
	*(*uint16)(unsafe.Add(a, uint32(ge))) = uint16(gd)
	uA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gf = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if gf < gd {
		goto kb
	}
	gg = gf >> 5
kc:
	n0 = gg - cH
	if n0 < 16 {
		cJ = n0
		goto a0
	}
	if uint32(gg) <= 14 {
		cJ = 15
		goto a0
	}
	n1 = 14
	uB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gf&2 != 0 {
		goto kd
	}
	n2 = uB
ke:
	uC = int32(*(*uint16)(unsafe.Add(a, uint32(28+n2))))
	if uC&64512 == 55296 {
		goto kf
	}
	n3 = 15
kg:
	cJ = n3
a0:
	gh = c + 40
	Fn26735(m, nZ, cH, cJ, gh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cI)+8)) = gh
	uD = 0
	*(*uint16)(unsafe.Add(a, uint32(gh+cJ<<1))) = uint16(uD)
	goto bp
kb:
	gg = uA
	goto kc
kd:
	n2 = b + n1
	goto ke
kf:
	n3 = n1
	goto kg
a1:
	bv = aB
	gi = 1
	goto R
a2:
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	vf = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+98)) = uint8(vf)
	aU = cP
	goto j
a3:
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	ac = 0
	goto i
bw:
	cK = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	n5 = 39
	if bv <= -2 {
		goto kh
	}
	n6 = bv + 1
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n8 = cK >> 5
	if cK < 0 {
		goto ki
	}
	gj = n8
kj:
	if n6 < gj {
		goto kk
	}
	n9 = gj
kl:
	oa = n8
	ob = n7
	bw = n9
km:
	if cK < 0 {
		goto kn
	}
	oc = oa
ko:
	gk = oc - bw
	uF = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	od = int32(*(*uint16)(unsafe.Add(a, uint32(bB)+4)))
	if od&2 != 0 {
		goto kp
	}
	gl = uF
kq:
	uG = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	oe = base.I32_extend16_s(od)
	if oe < 0 {
		goto kr
	}
	cL = oe >> 5
ks:
	if bw < cL {
		goto kt
	}
	of = cL
ku:
	og = 0
	if og <= bw {
		goto kv
	}
	gm = og
kw:
	oh = 0
	uH = m.G0
	gn = uH - 16
	m.G0 = gn
	*(*uint16)(unsafe.Add(a, uint32(gn)+14)) = uint16(n5)
	oi = cL - gm
	if gk < oi {
		goto kx
	}
	oj = oi
ky:
	ok = 0
	if ok <= gk {
		goto kz
	}
	gp = ok
kA:
	if gp <= 0 {
		cN = oh
		goto a4
	}
	ol = gp << 1
	cM = gl + gm<<1
kB:
	uI = int32(*(*uint16)(unsafe.Add(a, uint32(cM))))
	if n5 == uI {
		goto kC
	}
	om = 2
	on = ol - om
	if on != 0 {
		ol = on
		cM = cM + om
		goto kB
	}
	cN = oh
a4:
	m.G0 = gn + 16
	if cN != 0 {
		goto kD
	}
	cO = -1
kE:
	if 0 <= cO {
		goto kF
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	oB = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if oB < 0 {
		goto kG
	}
	cP = oB >> 5
kH:
	u5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if u5 <= 0 {
		goto kI
	}
kJ:
	ve = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+98)) = uint8(ve)
	aU = cP
	goto j
kh:
	uE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	oa = cK >> 5
	ob = uE
	bw = 0
	goto km
ki:
	gj = n7
	goto kj
kk:
	n9 = n6
	goto kl
kn:
	oc = ob
	goto ko
kp:
	gl = bB + 6
	goto kq
kr:
	cL = uG
	goto ks
kt:
	of = bw
	goto ku
kv:
	gm = of
	goto kw
kx:
	oj = gk
	goto ky
kz:
	gp = oj
	goto kA
kC:
	cN = cM
	goto a4
kD:
	cO = (cN - gl) >> 1
	goto kE
kF:
	aB = cO + 1
	uJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gq = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if gq < 0 {
		goto kK
	}
	oo = gq >> 5
kL:
	if uint32(oo) <= uint32(aB) {
		goto a5
	}
	uK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gq&2 != 0 {
		goto kM
	}
	op = uK
kN:
	uL = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<1+op))))
	if uL != 39 {
		goto a5
	}
	uM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < uM {
		gG = aB
		goto S
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+80))
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	uN = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if uN <= aC {
		goto kO
	}
	gu = aC
	ou = X
kP:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gu + 1
	uU = *(*int32)(unsafe.Add(a, uint32(ou)))
	gv = uU + gu<<4
	*(*int64)(unsafe.Add(a, uint32(gv)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(gv)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(gv))) = 2
	gG = aB
	goto S
a5:
	ov = 0
	uV = *(*int32)(unsafe.Add(a, uint32(e)))
	if ov < uV {
		bz = ov
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	uW = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if uW <= aD {
		goto kQ
	}
	gz = aD
	oA = Y
kR:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gz + 1
	u3 = *(*int32)(unsafe.Add(a, uint32(oA)))
	gA = u3 + gz<<4
	*(*int64)(unsafe.Add(a, uint32(gA)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(gA)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(gA))) = 2
	by = aB
	goto n
kK:
	oo = uJ
	goto kL
kM:
	op = gV
	goto kN
kO:
	if aC <= 0 {
		goto a1
	}
	gr = Fn25472(m, aC<<5)
	a = m.M
	uO = m.ExcPending
	if uO != 0 {
		goto a
	}
	if gr == 0 {
		goto a1
	}
	oq = *(*int32)(unsafe.Add(a, uint32(X)))
	or = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aC < or {
		goto kS
	}
	gs = or
kT:
	gt = aC << 1
	if gs < gt {
		goto kU
	}
	os = gt
kV:
	ot = os << 4
	if ot != 0 {
		goto kW
	}
kX:
	uP = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	if uP != 0 {
		goto kY
	}
kZ:
	uR = 1
	*(*uint8)(unsafe.Add(a, uint32(X)+8)) = uint8(uR)
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = gt
	*(*int32)(unsafe.Add(a, uint32(X))) = gr
	uS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	uT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gu = uT
	ou = uS
	goto kP
kS:
	gs = aC
	goto kT
kU:
	os = gs
	goto kV
kW:
	base.MemoryCopy(m, gr, oq, ot)
	goto kX
kY:
	Fn25474(m, oq)
	a = m.M
	uQ = m.ExcPending
	if uQ != 0 {
		goto a
	}
	goto kZ
kQ:
	if aD <= 0 {
		goto a3
	}
	gw = Fn25472(m, aD<<5)
	a = m.M
	uX = m.ExcPending
	if uX != 0 {
		goto a
	}
	if gw == 0 {
		goto a3
	}
	ow = *(*int32)(unsafe.Add(a, uint32(Y)))
	ox = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if aD < ox {
		goto k0
	}
	gx = ox
k1:
	gy = aD << 1
	if gx < gy {
		goto k2
	}
	oy = gy
k3:
	oz = oy << 4
	if oz != 0 {
		goto k4
	}
k5:
	uY = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if uY != 0 {
		goto k6
	}
k7:
	u0 = 1
	*(*uint8)(unsafe.Add(a, uint32(Y)+8)) = uint8(u0)
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = gy
	*(*int32)(unsafe.Add(a, uint32(Y))) = gw
	u1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	u2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gz = u2
	oA = u1
	goto kR
k0:
	gx = aD
	goto k1
k2:
	oy = gx
	goto k3
k4:
	base.MemoryCopy(m, gw, ow, oz)
	goto k5
k6:
	Fn25474(m, ow)
	a = m.M
	uZ = m.ExcPending
	if uZ != 0 {
		goto a
	}
	goto k7
kG:
	cP = u4
	goto kH
kI:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	u6 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if u6 <= aE {
		goto k8
	}
	gE = aE
	oG = Z
k9:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gE + 1
	vd = *(*int32)(unsafe.Add(a, uint32(oG)))
	gF = vd + gE<<4
	*(*int64)(unsafe.Add(a, uint32(gF)+8)) = 2555904
	*(*int32)(unsafe.Add(a, uint32(gF)+4)) = cP
	*(*int32)(unsafe.Add(a, uint32(gF))) = 3
	goto kJ
k8:
	if aE <= 0 {
		goto a2
	}
	gB = Fn25472(m, aE<<5)
	a = m.M
	u7 = m.ExcPending
	if u7 != 0 {
		goto a
	}
	if gB == 0 {
		goto a2
	}
	oC = *(*int32)(unsafe.Add(a, uint32(Z)))
	oD = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aE < oD {
		goto la
	}
	gC = oD
lb:
	gD = aE << 1
	if gC < gD {
		goto lc
	}
	oE = gD
ld:
	oF = oE << 4
	if oF != 0 {
		goto le
	}
lf:
	u8 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if u8 != 0 {
		goto lg
	}
lh:
	va = 1
	*(*uint8)(unsafe.Add(a, uint32(Z)+8)) = uint8(va)
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = gD
	*(*int32)(unsafe.Add(a, uint32(Z))) = gB
	vb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	vc = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gE = vc
	oG = vb
	goto k9
la:
	gC = aE
	goto lb
lc:
	oE = gC
	goto ld
le:
	base.MemoryCopy(m, gB, oC, oF)
	goto lf
lg:
	Fn25474(m, oC)
	a = m.M
	u9 = m.ExcPending
	if u9 != 0 {
		goto a
	}
	goto lh
a6:
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	goto bv
bt:
	if ab <= 0 {
		goto a6
	}
	gI = Fn25472(m, ab<<5)
	a = m.M
	vh = m.ExcPending
	if vh != 0 {
		goto a
	}
	if gI == 0 {
		goto a6
	}
	oH = *(*int32)(unsafe.Add(a, uint32(aa)))
	oI = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if ab < oI {
		goto li
	}
	gJ = oI
lj:
	gK = ab << 1
	if gJ < gK {
		goto lk
	}
	oJ = gK
ll:
	oK = oJ << 4
	if oK != 0 {
		goto lm
	}
ln:
	vi = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if vi != 0 {
		goto lo
	}
lp:
	*(*int32)(unsafe.Add(a, uint32(aa))) = gI
	vk = 1
	*(*uint8)(unsafe.Add(a, uint32(aa)+8)) = uint8(vk)
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = gK
	vl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	vm = *(*int32)(unsafe.Add(a, uint32(vl)))
	vn = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gL = vn
	oL = vm
	goto bu
li:
	gJ = ab
	goto lj
lk:
	oJ = gJ
	goto ll
lm:
	base.MemoryCopy(m, gI, oH, oK)
	goto ln
lo:
	Fn25474(m, oH)
	a = m.M
	vj = m.ExcPending
	if vj != 0 {
		goto a
	}
	goto lp
br:
	oO = i
	goto bs
}
func Fn25675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var U, eb, V, ec, bC, d, f, W, av, z, bD, aw, ed, X, ax, ee int32
	var bE, ay, bF, o, bG, Y, ef, bH, bI, A, eg, p, e, Z, b, bJ int32
	var eh, ei, bK, ej, ek, el, em, en, bL, bM, eo, q, az, B, r, bN int32
	var aA, g, aB, ep, k, h, eq, aC, er, bO, bP, aD, aE, bQ, bR, es int32
	var et, eu, ev, ew, aF, bS, ex, C, bT, ey, ez, aa, aG, aH, bU, ab int32
	var bV, i, eA, eB, eC, aI, bW, bX, aJ, D, s, eD, bY, bZ, t, b0 int32
	var eE, aK, ac, b1, b2, aL, b3, E, eF, b4, eG, aM, aN, b5, b6, aO int32
	var b7, aP, b8, b9, ca, cb, cc, F, cd, ce, aQ, eH, ad, aR, eI, cf int32
	var aS, cg, u, ch, ae, eJ, ci, cj, G, ck, c, eK, aT, v, eL, cl int32
	var aU, H, w, cm, aV, l, eM, af, cn, co, eN, aW, cp, cq, eO, cr int32
	var eP, cs, I, ct, cu, aX, cv, eQ, aY, aZ, cw, cx, cy, eR, cz, eS int32
	var cA, ag, a0, eT, cB, eU, eV, eW, n, j, eX, a1, eY, cC, cD, a2 int32
	var a3, cE, cF, eZ, e0, e1, e2, e3, a4, cG, e4, J, cH, e5, cI, ah int32
	var cJ, e6, a5, ai, cK, cL, a6, cM, cN, cO, K, e7, cP, e8, a7, a8 int32
	var cQ, cR, a9, cS, ba, cT, cU, cV, cW, cX, L, cY, aj, bb, cZ, e9 int32
	var c0, bc, fa, ak, bd, fb, c1, be, c2, x, c3, al, fc, c4, c5, N int32
	var c6, c7, fd, bf, c8, fe, c9, ff, fg, am, da, db, fh, bg, dc, dd int32
	var fi, de, fj, df, O, dg, dh, bh, di, fk, bi, bj, dj, dk, dl, fl int32
	var dm, fm, dn, an, bk, fn, do, fo, fp, dp, fq, fr, ao, dq, dr, fs int32
	var bl, ds, dt, ft, du, fu, dv, P, dw, dx, bm, dy, fv, bn, bo, dz int32
	var dA, dB, fw, dC, fx, dD, ap, bp, fy, fz, aq, dE, dF, fA, bq, dG int32
	var dH, fB, dI, fC, dJ, Q, dK, dL, br, dM, fD, bs, bt, dN, dO, dP int32
	var fE, dQ, fF, dR, ar, bu, fG, dS, R, bv, fH, dT, dU, fI, dV, as int32
	var bw, dW, dX, bx, dY, dZ, fJ, by, bz, fK, d0, fL, d1, S, d2, at int32
	var fM, d3, d4, fN, d5, au, bA, d6, d7, d8, d9, bB, ea, fO, T, y int32
	_ = eh
	U = 0
	eb = m.G0
	V = eb - 16
	m.G0 = V
	ec = *(*int32)(unsafe.Add(a, uint32(l5)))
	if U < ec {
		y = U
		goto c
	}
	bC = 3
	d = l0 + 8
	f = l0 + 14
	W = l2
	av = U
	z = U
p:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	aw = base.I32_extend16_s(bD)
	if bD&17 != 0 {
		X = 0
		goto q
	}
	if aw&2 != 0 {
		X = f
		goto q
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	X = ed
q:
	ax = X + W<<1
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aw < 0 {
		goto O
	}
	bE = aw >> 5
P:
	ay = bE - W
	if ay <= 0 {
		A = ax
		goto d
	}
	bF = 1
	o = ax
	bG = ay + bF
Q:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if 256 <= uint32(Y) {
		goto R
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[85]))))
	if ef&4 == 0 {
		A = o
		goto d
	}
S:
	bH = 1
	bI = bG - bH
	if bH < bI {
		o = o + 2
		bG = bI
		goto Q
	}
	A = ax + ay<<(uint(bF)%32)
d:
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if p < 0 {
		goto T
	}
	e = p >> 5
U:
	Z = A - X
	b = Z >> 1
	bJ = base.B2i32(e == b)
	if bJ == 0 {
		goto V
	}
W:
	if 0 < l3 {
		goto X
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	if bJ^base.B2i32(em == 0) != 0 {
		goto r
	}
b:
	fz = m.G0
	aq = fz - 16
	m.G0 = aq
	if l4 != 0 {
		goto Y
	}
Z:
	m.G0 = aq + 16
aa:
	T = 65799
e:
	*(*int32)(unsafe.Add(a, uint32(l5))) = T
	y = 0
c:
	m.G0 = V + 16
	return y
r:
	if z&255 != 0 {
		y = b
		goto c
	}
	dS = 65807
	if l4 == 0 {
		T = dS
		goto e
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = R
	bv = l4 + 8
	fH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if dT&2 != 0 {
		goto ab
	}
	dU = fH
ac:
	fI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dV = base.I32_extend16_s(dT)
	if dV < 0 {
		goto ad
	}
	as = dV >> 5
ae:
	if R < as {
		goto af
	}
	bw = as
ag:
	dW = dU + bw<<1
	if bv == dW {
		goto m
	}
	dX = as - bw
	if R < dX {
		goto ah
	}
	bx = dX
ai:
	if bx <= 0 {
		goto m
	}
	dY = bx << 1
	if dY == 0 {
		goto m
	}
	base.MemoryCopy(m, bv, dW, dY)
m:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bv
	dZ = 0
	*(*uint16)(unsafe.Add(a, uint32(l4)+8)) = uint16(dZ)
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	by = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if by < dZ {
		goto aj
	}
	bz = by >> 5
ak:
	if 16 <= bz {
		goto al
	}
	S = bz
am:
	d2 = 0
	at = l4 + 40
	fM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if d3&2 != 0 {
		goto an
	}
	d4 = fM
ao:
	fN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d5 = base.I32_extend16_s(d3)
	if d5 < 0 {
		goto ap
	}
	au = d5 >> 5
aq:
	if d2 < au {
		goto ar
	}
	bA = au
as:
	d6 = d4 + bA<<1
	if at == d6 {
		goto n
	}
	d7 = au - bA
	if S < d7 {
		goto at
	}
	d8 = d7
au:
	d9 = 0
	if d9 <= S {
		goto av
	}
	bB = d9
aw:
	if bB <= 0 {
		goto n
	}
	ea = bB << 1
	if ea == 0 {
		goto n
	}
	base.MemoryCopy(m, at, d6, ea)
n:
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = at
	fO = 0
	*(*uint16)(unsafe.Add(a, uint32(at+S<<1))) = uint16(fO)
	T = dS
	goto e
ax:
	fr = m.G0
	ao = fr - 16
	m.G0 = ao
	if l4 != 0 {
		goto ay
	}
az:
	m.G0 = ao + 16
	T = 8
	goto e
O:
	bE = ee
	goto P
R:
	if uint32((Y-8234)&65535) < 65508 {
		A = o
		goto d
	}
	if 24 <= uint32((Y-8208)&65535) {
		goto S
	}
	A = o
	goto d
s:
	switch l1 - bC {
	case 0, 2:
		goto aA
	default:
	}
t:
	if p&17 != 0 {
		aa = 0
		goto u
	}
	if p&2 != 0 {
		aa = f
		goto u
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aa = ez
u:
	aG = Z + aa
	aH = e - b
	if aH <= 0 {
		aJ = aG
		goto v
	}
	bU = 1
	ab = aG
	bV = aH + bU
aB:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if uint32(i) <= 255 {
		goto aC
	}
	if uint32(i) < 8206 {
		goto w
	}
	if uint32(i) <= 12336 {
		goto aD
	}
	if 264 < uint32((i+706)&65535) {
		goto w
	}
	aI = base.B2i32(uint32((i+443)&65535) < 65275)
x:
	if aI != 0 {
		aJ = ab
		goto v
	}
w:
	bW = 1
	bX = bV - bW
	if bW < bX {
		ab = ab + 2
		bV = bX
		goto aB
	}
	aJ = aG + aH<<(uint(bU)%32)
v:
	D = (aJ - aa) >> 1
	if D == b {
		goto b
	}
	s = D - b
	if base.B2i32(s == 6)&(base.B2i32(l1 == bC)|base.B2i32(l1 == 5)) != 0 {
		goto aE
	}
	if 65536 <= s {
		goto y
	}
z:
	eW = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < eW {
		goto A
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	eX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if eX <= n {
		goto aF
	}
	a4 = n
	cG = j
aG:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = a4 + 1
	e4 = *(*int32)(unsafe.Add(a, uint32(cG)))
	J = e4 + a4<<4
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = cH
	*(*uint16)(unsafe.Add(a, uint32(J)+10)) = uint16(cH)
	*(*uint16)(unsafe.Add(a, uint32(J)+8)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(J))) = 11
A:
	cI = 1
	ah = 5
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if cJ&cI != 0 {
		L = 255
		goto f
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a5 = base.I32_extend16_s(cJ)
	if a5 < 0 {
		goto aH
	}
	ai = a5 >> 5
aI:
	if b < ai {
		goto aJ
	}
	cK = ai
aK:
	cL = 0
	if cL <= b {
		goto aL
	}
	a6 = cL
aM:
	cM = ai - a6
	if s < cM {
		goto aN
	}
	cN = cM
aO:
	cO = 0
	if cO <= s {
		goto aP
	}
	K = cO
aQ:
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cP = 23953818
	e8 = base.B2i32(K < ah)
	a7 = base.B2i32(ah < K) - e8
	if K < ah {
		goto aR
	}
	a8 = ah
aS:
	if a8 <= 0 {
		L = a7
		goto f
	}
	if a5&2 != 0 {
		goto aT
	}
	cQ = e7
aU:
	cR = a6<<1 + cQ
	if cR == cP {
		L = a7
		goto f
	}
	a9 = cR
	cS = a8 + 1
	ba = cP
aV:
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(ba))))
	if cT == cU {
		goto aW
	}
	L = int32(uint32(cT-cU)>>15) | 1
f:
	if base.I32_extend8_s(L) != 0 {
		goto aX
	}
	cY = cI
aY:
	aj = D
	bb = cY
B:
	cZ = 0
	e9 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if cZ < e9 {
		y = cZ
		goto c
	}
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	bc = base.I32_extend16_s(c0)
	if c0&17 != 0 {
		ak = 0
		goto C
	}
	if bc&2 != 0 {
		ak = f
		goto C
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ak = fa
C:
	bd = ak + aj<<1
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bc < 0 {
		goto aZ
	}
	c1 = bc >> 5
a0:
	be = c1 - aj
	if be <= 0 {
		N = bd
		goto g
	}
	c2 = 1
	x = bd
	c3 = be + c2
a1:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if 256 <= uint32(al) {
		goto a2
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[85]))))
	if fc&4 == 0 {
		N = x
		goto g
	}
a3:
	c4 = 1
	c5 = c3 - c4
	if c4 < c5 {
		x = x + 2
		c3 = c5
		goto a1
	}
	N = bd + be<<(uint(c2)%32)
g:
	c6 = N - ak
	c7 = c6 >> 1
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bf = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if bf < 0 {
		goto a4
	}
	c8 = bf >> 5
a5:
	if uint32(c7) < uint32(c8) {
		goto a6
	}
a7:
	fg = m.G0
	am = fg - 16
	m.G0 = am
	if l4 != 0 {
		goto a8
	}
a9:
	m.G0 = am + 16
	goto aa
T:
	e = eg
	goto U
V:
	eh = base.B2i32(uint32(e) <= uint32(b))
	if uint32(e) <= uint32(b) {
		goto s
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if p&2 != 0 {
		goto ba
	}
	bK = ei
bb:
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(bK+Z))))
	if ej != 125 {
		goto s
	}
	goto W
ba:
	bK = f
	goto bb
X:
	if e == b {
		goto b
	}
	goto r
y:
	goto ax
D:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	goto A
E:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	Fn25673(m, l0, q, g, 0, l4, l5)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	aj = g
	bb = z
	goto B
aA:
	if uint32(e) <= uint32(b) {
		goto t
	}
	en = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if p&2 != 0 {
		goto bc
	}
	bL = en
bd:
	bM = bL + Z
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(bM))))
	if eo != 61 {
		goto t
	}
	q = b + 1
	if base.B2i32(e <= q)|base.B2i32(uint32(e) <= uint32(q)) != 0 {
		g = q
		goto h
	}
	az = bM + 2
	B = q
be:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	if uint32(r) <= 47 {
		goto bf
	}
	if uint32(r) < 58 {
		goto i
	}
	if r == 69 {
		goto i
	}
	if r == 8734 {
		goto i
	}
	if r != 101 {
		g = B
		goto h
	}
i:
	aA = B + 1
	if base.B2i32(aA < e)&base.B2i32(uint32(aA) < uint32(e)) != 0 {
		az = az + 2
		B = aA
		goto be
	}
	g = e
h:
	aB = g - b
	if aB == 1 {
		goto b
	}
	if 65536 <= aB {
		goto y
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l5)))
	if ep <= 0 {
		goto bg
	}
bh:
	Fn25673(m, l0, q, g, 0, l4, l5)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	aj = g
	bb = z
	goto B
bc:
	bL = f
	goto bd
bf:
	bN = r - 43
	if 3 < uint32(bN) {
		g = B
		goto h
	}
	if bN != 1 {
		goto i
	}
	g = B
	goto h
bg:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	eq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if eq <= k {
		goto bi
	}
	aF = k
	bS = h
bj:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = aF + 1
	ex = *(*int32)(unsafe.Add(a, uint32(bS)))
	C = ex + aF<<4
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bT
	*(*uint16)(unsafe.Add(a, uint32(C)+10)) = uint16(bT)
	*(*uint16)(unsafe.Add(a, uint32(C)+8)) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(C))) = 11
	goto bh
bi:
	if k <= 0 {
		goto E
	}
	aC = Fn25472(m, k<<5)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if aC == 0 {
		goto E
	}
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	bP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if k < bP {
		goto bk
	}
	aD = bP
bl:
	aE = k << 1
	if aD < aE {
		goto bm
	}
	bQ = aE
bn:
	bR = bQ << 4
	if bR != 0 {
		goto bo
	}
bp:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if es != 0 {
		goto bq
	}
br:
	eu = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(eu)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aF = ew
	bS = ev
	goto bj
a:
	return 0
bk:
	aD = k
	goto bl
bm:
	bQ = aD
	goto bn
bo:
	base.MemoryCopy(m, aC, bO, bR)
	goto bp
bq:
	Fn25474(m, bO)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto br
aC:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[85]))))
	aI = eA & 1
	goto x
aD:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+-8192)>>5))+uint32(_consts[89]))))
	eC = *(*int32)(unsafe.Add(a, uint32(eB<<2)+uint32(_consts[90])))
	aI = int32(uint32(eC)>>(uint(i)%32)) & 1
	goto x
aE:
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bY = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if bY < 0 {
		goto bs
	}
	bZ = bY >> 5
bt:
	if bZ <= D {
		goto z
	}
	t = 7
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if b0&1 != 0 {
		F = 255
		goto j
	}
	eE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aK = base.I32_extend16_s(b0)
	if aK < 0 {
		goto bu
	}
	ac = aK >> 5
bv:
	if b < ac {
		goto bw
	}
	b1 = ac
bx:
	b2 = 0
	if b2 <= b {
		goto by
	}
	aL = b2
bz:
	b3 = ac - aL
	if t < b3 {
		goto bA
	}
	E = b3
bB:
	eF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b4 = 23953804
	eG = base.B2i32(E < t)
	aM = base.B2i32(t < E) - eG
	if E < t {
		goto bC
	}
	aN = t
bD:
	if aN <= 0 {
		F = aM
		goto j
	}
	if aK&2 != 0 {
		goto bE
	}
	b5 = eF
bF:
	b6 = aL<<1 + b5
	if b6 == b4 {
		F = aM
		goto j
	}
	aO = b6
	b7 = aN + 1
	aP = b4
bG:
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	if b8 == b9 {
		goto bH
	}
	F = int32(uint32(b8-b9)>>15) | 1
j:
	if base.I32_extend8_s(F) != 0 {
		goto z
	}
	if av&1 != 0 {
		goto b
	}
	cd = D + 1
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	aQ = base.I32_extend16_s(ce)
	if ce&17 != 0 {
		ad = 0
		goto F
	}
	if aQ&2 != 0 {
		ad = f
		goto F
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ad = eH
F:
	aR = ad + cd<<1
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aQ < 0 {
		goto bI
	}
	cf = aQ >> 5
bJ:
	aS = cf - cd
	if aS <= 0 {
		G = aR
		goto k
	}
	cg = 1
	u = aR
	ch = aS + cg
bK:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if 256 <= uint32(ae) {
		goto bL
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[85]))))
	if eJ&4 == 0 {
		G = u
		goto k
	}
bM:
	ci = 1
	cj = ch - ci
	if ci < cj {
		u = u + 2
		ch = cj
		goto bK
	}
	G = aR + aS<<(uint(cg)%32)
k:
	ck = G - ad
	c = ck >> 1
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aT = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if aT < 0 {
		goto bN
	}
	v = aT >> 5
bO:
	if base.B2i32(v <= c)|base.B2i32(uint32(v) <= uint32(c)) != 0 {
		goto b
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aT&2 != 0 {
		goto bP
	}
	cl = eL
bQ:
	aU = cl + ck
	H = c
bR:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	if uint32(w) <= 47 {
		goto bS
	}
	if uint32(w) < 58 {
		goto l
	}
	if w == 69 {
		goto l
	}
	if w == 8734 {
		goto l
	}
	if w != 101 {
		l = H
		goto o
	}
l:
	aV = H + 1
	if base.B2i32(aV < v)&base.B2i32(uint32(aV) < uint32(v)) != 0 {
		aU = aU + 2
		H = aV
		goto bR
	}
	l = v
o:
	if c == l {
		goto b
	}
	if 65536 <= l-c {
		goto bT
	}
	cB = 0
	Fn25673(m, l0, c, l, cB, l4, l5)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l5)))
	if eV <= 0 {
		W = l
		av = 1
		goto p
	}
	y = cB
	goto c
bs:
	bZ = eD
	goto bt
bu:
	ac = eE
	goto bv
bw:
	b1 = b
	goto bx
by:
	aL = b1
	goto bz
bA:
	E = t
	goto bB
bC:
	aN = E
	goto bD
bE:
	b5 = l0 + 14
	goto bF
bH:
	ca = 2
	cb = 1
	cc = b7 - cb
	if cb < cc {
		aO = aO + ca
		b7 = cc
		aP = aP + ca
		goto bG
	}
	F = aM
	goto j
bI:
	cf = eI
	goto bJ
bL:
	if uint32((ae-8234)&65535) < 65508 {
		G = u
		goto k
	}
	if 24 <= uint32((ae-8208)&65535) {
		goto bM
	}
	G = u
	goto k
bN:
	v = eK
	goto bO
bP:
	cl = f
	goto bQ
bS:
	cm = w - 43
	if 3 < uint32(cm) {
		l = H
		goto o
	}
	if cm != 1 {
		goto l
	}
	l = H
	goto o
bT:
	eM = m.G0
	af = eM - 16
	m.G0 = af
	if l4 != 0 {
		goto bU
	}
bV:
	m.G0 = af + 16
	T = 8
	goto e
bU:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = c
	if c < 16 {
		I = c
		goto G
	}
	cn = 15
	co = c - cn
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aW = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if aW < 0 {
		goto bW
	}
	cp = aW >> 5
bX:
	if uint32(cp) <= uint32(co) {
		I = cn
		goto G
	}
	cq = 14
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aW&2 != 0 {
		goto bY
	}
	cr = eO
bZ:
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(co<<1+cr))))
	if eP&64512 == 56320 {
		goto b0
	}
	cs = 15
b1:
	I = cs
G:
	ct = 8
	cu = l0 + ct
	aX = l4 + ct
	Fn26735(m, cu, c-I, I, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aX
	cv = 0
	*(*uint16)(unsafe.Add(a, uint32(aX+I<<1))) = uint16(cv)
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aY = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if aY < cv {
		goto b2
	}
	aZ = aY >> 5
b3:
	cw = aZ - c
	if cw < 16 {
		ag = cw
		goto H
	}
	cx = c + 14
	if uint32(aZ) <= uint32(cx) {
		ag = 15
		goto H
	}
	cy = 14
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aY&2 != 0 {
		goto b4
	}
	cz = eR
b5:
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(cx<<1+cz))))
	if eS&64512 == 55296 {
		goto b6
	}
	cA = 15
b7:
	ag = cA
H:
	a0 = l4 + 40
	Fn26735(m, cu, c, ag, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = a0
	eT = 0
	*(*uint16)(unsafe.Add(a, uint32(a0+ag<<1))) = uint16(eT)
	goto bV
bW:
	cp = eN
	goto bX
bY:
	cr = l0 + cq
	goto bZ
b0:
	cs = cq
	goto b1
b2:
	aZ = eQ
	goto b3
b4:
	cz = l0 + cy
	goto b5
b6:
	cA = cy
	goto b7
aF:
	if n <= 0 {
		goto D
	}
	a1 = Fn25472(m, n<<5)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	if a1 == 0 {
		goto D
	}
	cC = *(*int32)(unsafe.Add(a, uint32(j)))
	cD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if n < cD {
		goto b8
	}
	a2 = cD
b9:
	a3 = n << 1
	if a2 < a3 {
		goto ca
	}
	cE = a3
cb:
	cF = cE << 4
	if cF != 0 {
		goto cc
	}
cd:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if eZ != 0 {
		goto ce
	}
cf:
	e1 = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(e1)
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	a4 = e3
	cG = e2
	goto aG
b8:
	a2 = n
	goto b9
ca:
	cE = a2
	goto cb
cc:
	base.MemoryCopy(m, a1, cC, cF)
	goto cd
ce:
	Fn25474(m, cC)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	goto cf
aH:
	ai = e6
	goto aI
aJ:
	cK = b
	goto aK
aL:
	a6 = cK
	goto aM
aN:
	cN = s
	goto aO
aP:
	K = cN
	goto aQ
aR:
	a8 = K
	goto aS
aT:
	cQ = l0 + 14
	goto aU
aW:
	cV = 2
	cW = 1
	cX = cS - cW
	if cW < cX {
		a9 = a9 + cV
		cS = cX
		ba = ba + cV
		goto aV
	}
	L = a7
	goto f
aX:
	cY = z
	goto aY
cg:
	do = 1
	fo = Fn25666(m, l0, c7, do, l3+1, l1, l4, l5)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	dp = 0
	fq = *(*int32)(unsafe.Add(a, uint32(l5)))
	if fq <= dp {
		W = fo
		av = do
		z = bb
		goto p
	}
	y = dp
	goto c
aZ:
	c1 = fb
	goto a0
a2:
	if uint32((al-8234)&65535) < 65508 {
		N = x
		goto g
	}
	if 24 <= uint32((al-8208)&65535) {
		goto a3
	}
	N = x
	goto g
a4:
	c8 = fd
	goto a5
a6:
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bf&2 != 0 {
		goto ch
	}
	c9 = fe
ci:
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(c9+c6))))
	if ff == 123 {
		goto cg
	}
	goto a7
ch:
	c9 = f
	goto ci
a8:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = b
	if b < 16 {
		O = b
		goto I
	}
	da = 15
	db = b - da
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bg = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if bg < 0 {
		goto cj
	}
	dc = bg >> 5
ck:
	if uint32(dc) <= uint32(db) {
		O = da
		goto I
	}
	dd = 14
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bg&2 != 0 {
		goto cl
	}
	de = fi
cm:
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(db<<1+de))))
	if fj&64512 == 56320 {
		goto cn
	}
	df = 15
co:
	O = df
I:
	dg = 8
	dh = l0 + dg
	bh = l4 + dg
	Fn26735(m, dh, b-O, O, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = bh
	di = 0
	*(*uint16)(unsafe.Add(a, uint32(bh+O<<1))) = uint16(di)
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bi = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if bi < di {
		goto cp
	}
	bj = bi >> 5
cq:
	dj = bj - b
	if dj < 16 {
		an = dj
		goto J
	}
	dk = b + 14
	if uint32(bj) <= uint32(dk) {
		an = 15
		goto J
	}
	dl = 14
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bi&2 != 0 {
		goto cr
	}
	dm = fl
cs:
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(dk<<1+dm))))
	if fm&64512 == 55296 {
		goto ct
	}
	dn = 15
cu:
	an = dn
J:
	bk = l4 + 40
	Fn26735(m, dh, b, an, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = bk
	fn = 0
	*(*uint16)(unsafe.Add(a, uint32(bk+an<<1))) = uint16(fn)
	goto a9
cj:
	dc = fh
	goto ck
cl:
	de = l0 + dd
	goto cm
cn:
	df = dd
	goto co
cp:
	bj = fk
	goto cq
cr:
	dm = l0 + dl
	goto cs
ct:
	dn = dl
	goto cu
ay:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = b
	if b < 16 {
		P = b
		goto K
	}
	dq = 15
	dr = b - dq
	fs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bl = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if bl < 0 {
		goto cv
	}
	ds = bl >> 5
cw:
	if uint32(ds) <= uint32(dr) {
		P = dq
		goto K
	}
	dt = 14
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bl&2 != 0 {
		goto cx
	}
	du = ft
cy:
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(dr<<1+du))))
	if fu&64512 == 56320 {
		goto cz
	}
	dv = 15
cA:
	P = dv
K:
	dw = 8
	dx = l0 + dw
	bm = l4 + dw
	Fn26735(m, dx, b-P, P, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bm
	dy = 0
	*(*uint16)(unsafe.Add(a, uint32(bm+P<<1))) = uint16(dy)
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bn = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if bn < dy {
		goto cB
	}
	bo = bn >> 5
cC:
	dz = bo - b
	if dz < 16 {
		ap = dz
		goto L
	}
	dA = b + 14
	if uint32(bo) <= uint32(dA) {
		ap = 15
		goto L
	}
	dB = 14
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bn&2 != 0 {
		goto cD
	}
	dC = fw
cE:
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(dA<<1+dC))))
	if fx&64512 == 55296 {
		goto cF
	}
	dD = 15
cG:
	ap = dD
L:
	bp = l4 + 40
	Fn26735(m, dx, b, ap, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bp
	fy = 0
	*(*uint16)(unsafe.Add(a, uint32(bp+ap<<1))) = uint16(fy)
	goto az
cv:
	ds = fs
	goto cw
cx:
	du = l0 + dt
	goto cy
cz:
	dv = dt
	goto cA
cB:
	bo = fv
	goto cC
cD:
	dC = l0 + dB
	goto cE
cF:
	dD = dB
	goto cG
Y:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = l2
	if l2 < 16 {
		Q = l2
		goto M
	}
	dE = 15
	dF = l2 - dE
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bq = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if bq < 0 {
		goto cH
	}
	dG = bq >> 5
cI:
	if uint32(dG) <= uint32(dF) {
		Q = dE
		goto M
	}
	dH = 14
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bq&2 != 0 {
		goto cJ
	}
	dI = fB
cK:
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(dF<<1+dI))))
	if fC&64512 == 56320 {
		goto cL
	}
	dJ = 15
cM:
	Q = dJ
M:
	dK = 8
	dL = l0 + dK
	br = l4 + dK
	Fn26735(m, dL, l2-Q, Q, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = br
	dM = 0
	*(*uint16)(unsafe.Add(a, uint32(br+Q<<1))) = uint16(dM)
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bs = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if bs < dM {
		goto cN
	}
	bt = bs >> 5
cO:
	dN = bt - l2
	if dN < 16 {
		ar = dN
		goto N
	}
	dO = l2 + 14
	if uint32(bt) <= uint32(dO) {
		ar = 15
		goto N
	}
	dP = 14
	fE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bs&2 != 0 {
		goto cP
	}
	dQ = fE
cQ:
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(dO<<1+dQ))))
	if fF&64512 == 55296 {
		goto cR
	}
	dR = 15
cS:
	ar = dR
N:
	bu = l4 + 40
	Fn26735(m, dL, l2, ar, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = bu
	fG = 0
	*(*uint16)(unsafe.Add(a, uint32(bu+ar<<1))) = uint16(fG)
	goto Z
cH:
	dG = fA
	goto cI
cJ:
	dI = l0 + dH
	goto cK
cL:
	dJ = dH
	goto cM
cN:
	bt = fD
	goto cO
cP:
	dQ = l0 + dP
	goto cQ
cR:
	dR = dP
	goto cS
ab:
	dU = l0 + 14
	goto ac
ad:
	as = fI
	goto ae
af:
	bw = R
	goto ag
ah:
	bx = R
	goto ai
aj:
	bz = fJ
	goto ak
al:
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if by&2 != 0 {
		goto cT
	}
	d0 = fK
cU:
	fL = int32(*(*uint16)(unsafe.Add(a, uint32(d0)+28)))
	if fL&64512 == 55296 {
		goto cV
	}
	d1 = 15
cW:
	S = d1
	goto am
cT:
	d0 = f
	goto cU
cV:
	d1 = 14
	goto cW
an:
	d4 = l0 + 14
	goto ao
ap:
	au = fN
	goto aq
ar:
	bA = d2
	goto as
at:
	d8 = S
	goto au
av:
	bB = d8
	goto aw
}
func Fn27971(m *base.Module, l0 int32, l1 int32) int32 {
	var a, c, d, b int32
	a = Fn28022(m, l0)
	c = Fn27978(m, l0, 1, a, l1)
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if c != a {
		b = -1
	} else {
		b = 0
	}
	return b
}
func Fn28044(m *base.Module, l0 int32) int32 {
	a := m.M
	var aL, eT, at, bR, bS, bT, bU, bV, bW, bX, aM, k, bY, bZ, b0, b1 int32
	var b2, eU, b3, A, P, o, b4, au, av, b5, b6, ac, b7, aw, aN, b8 int32
	var eV, B, b9, ca, ad, cb, ae, aO, cc, aP, aQ, cd, aR, ce, ax, cf int32
	var eW, aS, aT, aU, eX, aV, u, g, cg, ch, ay, eY, az, eZ, ci, cj int32
	var af, aA, ck, cl, cm, cn, co, C, ag, aW, ah, cp, cq, cr, p, D int32
	var cs, ct, cu, ai, cv, cw, cx, E, aX, aY, aZ, cy, e0, a0, a1, a2 int32
	var a3, a4, cz, a5, a6, a7, a8, a9, cA, cB, e1, ba, bb, cC, cD, cE int32
	var aj, ak, cF, e2, aB, e3, bc, bd, cG, e4, be, j, h, e5, al, aC int32
	var cH, cI, cJ, cK, cL, F, am, bf, an, cM, cN, d, ao, Q, aD, cO int32
	var cP, e6, cQ, cR, cS, bg, cT, cU, cV, e7, e8, bh, cW, bi, cX, cY int32
	var z, cZ, c0, c1, e9, R, c2, fa, c3, S, c4, c5, x, c6, c7, c8 int32
	var c9, da, db, aE, G, dc, dd, de, T, fb, fc, U, H, df, V, dg int32
	var dh, di, bj, dj, aF, dk, dl, fd, fe, ff, dm, dn, do, W, bk, dp int32
	var f, l, fg, fh, bl, fi, c, X, dq, dr, ds, dt, du, fj, n, dv int32
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, fk, fl, dF, dG, fm, fn, dH int32
	var dI, fo, fp, I, bm, dJ, fq, aG, dK, fr, aH, fs, dL, dM, dN, dO int32
	var dP, dQ, dR, v, ft, fu, fv, bn, dS, fw, y, bo, dT, dU, dV, fx int32
	var bp, dW, dX, Y, bq, dY, dZ, d0, fy, br, J, fz, d1, d2, d3, bs int32
	var bt, bu, bv, d4, fA, bw, d5, d6, fB, d7, d8, bx, i, b, aI, fC int32
	var fD, fE, d9, fF, fG, fH, aJ, ap, ea, K, by, fI, fJ, aq, eb, ec int32
	var ed, ee, ef, bz, ar, L, as, eg, eh, q, ei, ej, fK, fL, fM, fN int32
	var bA, bB, ek, fO, r, el, em, bC, en, eo, ep, fP, bD, eq, er, Z int32
	var bE, es, et, eu, fQ, N, bF, fR, ev, ew, ex, s, ey, ez, fS, eA int32
	var fT, bG, bH, aa, eB, eC, fU, e, bI, eD, eE, eF, fV, bJ, eG, eH int32
	var ab, bK, eI, eJ, fW, O, bL, fX, eK, eL, eM, t, eN, eO, fY, fZ int32
	var bM, bN, eP, eQ, f0, bO, bP, eR, aK, eS, f1, bQ, w int32
	var f2, f3 int64
	_, _, _, _, _, _, _, _, _, _, _, _ = eZ, e3, fe, fg, fm, fu, fv, fA, fD, fG, fI, fL
	aL = 0
	eT = m.G0
	at = eT - 16
	m.G0 = at
	bR = *(*int32)(unsafe.Add(a, _consts[91]))
	if bR == aL {
		goto J
	}
	A = bR
K:
	if uint32(l0) <= 236 {
		goto L
	}
	if 4294967231 < uint32(l0) {
		d = -1
		goto c
	}
	cr = l0 + 19
	p = cr & -16
	D = *(*int32)(unsafe.Add(a, _consts[92]))
	if D == 0 {
		d = p
		goto c
	}
	cs = 0 - p
	if uint32(l0) <= 16777196 {
		goto M
	}
	ai = 31
N:
	cv = *(*int32)(unsafe.Add(a, uint32(ai<<2)+uint32(_consts[93])))
	if cv == 0 {
		goto O
	}
	cw = 0
	if ai != 31 {
		goto P
	}
	cx = cw
Q:
	E = cv
	aX = cw
	aY = cs
	aZ = p << (uint(cx) % 32)
	cy = aL
R:
	e0 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	a0 = e0&-8 - p
	if uint32(aY) <= uint32(a0) {
		a1 = aY
		a2 = cy
		goto n
	}
	if a0 != 0 {
		a1 = a0
		a2 = E
		goto n
	}
	cC = E
	cD = 0
	cE = E
S:
	aj = cC
	ak = cD
	cF = cE
T:
	e2 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	aB = e2&-8 - p
	e3 = base.B2i32(uint32(aB) < uint32(ak))
	if uint32(aB) < uint32(ak) {
		goto U
	}
	bc = ak
V:
	if uint32(aB) < uint32(ak) {
		goto W
	}
	bd = cF
X:
	cG = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if cG != 0 {
		goto Y
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	be = e4
Z:
	if be != 0 {
		aj = be
		ak = bc
		cF = bd
		goto T
	}
	j = bc
	h = bd
aa:
	if h == 0 {
		d = p
		goto c
	}
	e5 = *(*int32)(unsafe.Add(a, _consts[94]))
	if uint32(e5-p) <= uint32(j) {
		d = p
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if h != aC {
		goto ab
	}
	cI = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if cI != 0 {
		goto ac
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if cJ == 0 {
		goto ad
	}
	cK = cJ
	cL = h + 16
ae:
	am = cK
	an = cL
	F = am
	bf = an
o:
	cM = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if cM != 0 {
		am = cM
		an = F + 20
		F = am
		bf = an
		goto o
	}
	cN = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if cN != 0 {
		am = cN
		an = F + 16
		F = am
		bf = an
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	s = F
p:
	if al == 0 {
		aa = D
		goto h
	}
	ey = *(*int32)(unsafe.Add(a, uint32(h)+28))
	ez = ey << 2
	fS = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[93])))
	if fS == h {
		goto af
	}
	fT = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if h == fT {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = s
ah:
	if s == 0 {
		aa = D
		goto h
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = al
	bG = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bG != 0 {
		goto aj
	}
ak:
	bH = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if bH == 0 {
		aa = D
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = bH
	*(*int32)(unsafe.Add(a, uint32(bH)+24)) = s
	aa = D
h:
	if uint32(j) <= 15 {
		goto al
	}
	e = p + h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j | 1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p | 3
	*(*int32)(unsafe.Add(a, uint32(j+e))) = j
	if uint32(j) <= 255 {
		goto am
	}
	if uint32(j) <= 16777215 {
		goto an
	}
	ab = 31
ao:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ab
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	bK = ab << 2
	eI = int32(1) << (uint(ab) % 32)
	if aa&eI == 0 {
		goto ap
	}
	if ab != 31 {
		goto aq
	}
	eJ = 0
ar:
	fW = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[93])))
	O = fW
	bL = j << (uint(eJ) % 32)
as:
	fX = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if fX&-8 == j {
		goto at
	}
	eK = O + int32(uint32(bL)>>29)&4
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+16))
	if eL != 0 {
		O = eL
		bL = bL << 1
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(eK+16))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e
i:
	w = h + 8
a:
	m.G0 = at + 16
	return w
J:
	bS = *(*int32)(unsafe.Add(a, _consts[95]))
	if bS == 0 {
		goto au
	}
	bW = bS
av:
	bX = 25714960
	*(*int32)(unsafe.Add(a, _consts[96])) = bX
	*(*int32)(unsafe.Add(a, _consts[97])) = bX
	*(*int32)(unsafe.Add(a, _consts[98])) = bW
	*(*int32)(unsafe.Add(a, _consts[99])) = -1
	aM = 40688
	*(*int32)(unsafe.Add(a, _consts[100])) = aM
	*(*int32)(unsafe.Add(a, _consts[101])) = aM
	*(*int32)(unsafe.Add(a, _consts[102])) = aM
	k = -256
aw:
	bY = k + 25714764
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[103]))) = bY
	bZ = k + 25714756
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[93]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[104]))) = bZ
	b0 = k + 25714772
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[105]))) = b0
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[106]))) = bY
	b1 = k + 25714780
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[107]))) = b1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[108]))) = b0
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[109]))) = b1
	b2 = k + 32
	if b2 != 0 {
		k = b2
		goto aw
	}
	*(*int32)(unsafe.Add(a, _consts[110])) = 56
	eU = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, _consts[112])) = eU
	b3 = 25714968
	*(*int32)(unsafe.Add(a, _consts[91])) = b3
	*(*int32)(unsafe.Add(a, _consts[113])) = 40624
	*(*int32)(unsafe.Add(a, _consts[114])) = 40625
	A = b3
	goto K
au:
	bT = 65536
	*(*int32)(unsafe.Add(a, _consts[115])) = bT
	*(*int64)(unsafe.Add(a, _consts[116])) = -1
	*(*int32)(unsafe.Add(a, _consts[117])) = bT
	bU = (at+8)&-16 ^ 1431655768
	*(*int32)(unsafe.Add(a, _consts[95])) = bU
	bV = 0
	*(*int32)(unsafe.Add(a, _consts[118])) = bV
	*(*int32)(unsafe.Add(a, _consts[119])) = bV
	bW = bU
	goto av
l:
	if af == 0 {
		goto j
	}
	eN = *(*int32)(unsafe.Add(a, uint32(g)+28))
	eO = eN << 2
	fY = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[93])))
	if fY == g {
		goto ax
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if g == fZ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = t
az:
	if t == 0 {
		goto j
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = af
	bM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bM != 0 {
		goto aB
	}
aC:
	bN = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bN == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = bN
	*(*int32)(unsafe.Add(a, uint32(bN)+24)) = t
j:
	if uint32(u) <= 15 {
		goto aD
	}
	bO = g + o
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = u | 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o | 3
	*(*int32)(unsafe.Add(a, uint32(bO+u))) = u
	if B != 0 {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, _consts[120])) = bO
	*(*int32)(unsafe.Add(a, _consts[94])) = u
aG:
	w = g + 8
	goto a
aH:
	*(*int32)(unsafe.Add(a, uint32(I))) = f
	fB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = fB + l
	d7 = -8
	d8 = 15
	bx = f + (d7-f)&d8
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = d | 3
	i = bm + (d7-bm)&d8
	b = d + bx
	aI = i - b
	fC = *(*int32)(unsafe.Add(a, _consts[91]))
	if fC == i {
		goto aI
	}
	fF = *(*int32)(unsafe.Add(a, _consts[120]))
	if fF == i {
		goto aJ
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ap&3 == 1 {
		goto aK
	}
	r = aI
	el = ap
	em = i
aL:
	*(*int32)(unsafe.Add(a, uint32(em)+4)) = el & -2
	*(*int32)(unsafe.Add(a, uint32(b+r))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r | 1
	if uint32(r) <= 255 {
		goto aM
	}
	if uint32(r) <= 16777215 {
		goto aN
	}
	Z = 31
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	bE = Z << 2
	es = *(*int32)(unsafe.Add(a, _consts[92]))
	et = int32(1) << (uint(Z) % 32)
	if es&et == 0 {
		goto aP
	}
	if Z != 31 {
		goto aQ
	}
	eu = 0
aR:
	fQ = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[93])))
	N = fQ
	bF = r << (uint(eu) % 32)
aS:
	fR = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if fR&-8 == r {
		goto aT
	}
	ev = N + int32(uint32(bF)>>29)&4
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+16))
	if ew != 0 {
		N = ew
		bF = bF << 1
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ev+16))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
g:
	w = bx + 8
	goto a
d:
	*(*int32)(unsafe.Add(a, _consts[121])) = 48
	w = 0
	goto a
e:
	fg = 25714892
	fh = *(*int32)(unsafe.Add(a, _consts[102]))
	bl = fh + l
	*(*int32)(unsafe.Add(a, _consts[102])) = bl
	fi = *(*int32)(unsafe.Add(a, _consts[101]))
	if uint32(fi) < uint32(bl) {
		goto aU
	}
aV:
	c = *(*int32)(unsafe.Add(a, _consts[91]))
	if c != 0 {
		goto aW
	}
	dt = *(*int32)(unsafe.Add(a, _consts[97]))
	if uint32(dt) <= uint32(f) {
		goto aX
	}
	du = 0
aY:
	if du == 0 {
		goto aZ
	}
a0:
	*(*int32)(unsafe.Add(a, _consts[100])) = l
	*(*int32)(unsafe.Add(a, _consts[96])) = f
	*(*int32)(unsafe.Add(a, _consts[99])) = -1
	fj = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[98])) = fj
	*(*int32)(unsafe.Add(a, _consts[122])) = 0
	n = -256
a1:
	dv = n + 25714764
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[103]))) = dv
	dw = n + 25714756
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[93]))) = dw
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[104]))) = dw
	dx = n + 25714772
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[105]))) = dx
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[106]))) = dv
	dy = n + 25714780
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[107]))) = dy
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[108]))) = dx
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[109]))) = dy
	dz = n + 32
	if dz != 0 {
		n = dz
		goto a1
	}
	dA = (-8 - f) & 15
	dB = f + dA
	dC = 56
	dD = l - dC
	dE = dD - dA
	*(*int32)(unsafe.Add(a, uint32(dB)+4)) = dE | 1
	fk = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, _consts[112])) = fk
	*(*int32)(unsafe.Add(a, _consts[113])) = dE
	*(*int32)(unsafe.Add(a, _consts[91])) = dB
	*(*int32)(unsafe.Add(a, uint32(dD+f)+4)) = dC
m:
	d4 = *(*int32)(unsafe.Add(a, _consts[113]))
	if uint32(d4) <= uint32(d) {
		goto d
	}
	fA = 25714484
	bw = *(*int32)(unsafe.Add(a, _consts[91]))
	d5 = bw + d
	d6 = d4 - d
	*(*int32)(unsafe.Add(a, uint32(d5)+4)) = d6 | 1
	*(*int32)(unsafe.Add(a, _consts[113])) = d6
	*(*int32)(unsafe.Add(a, _consts[91])) = d5
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = d | 3
	w = bw + 8
	goto a
q:
	if 2147483646 < uint32(z) {
		goto d
	}
	if z == 0 {
		goto a2
	}
	dm = 16
	dn = int32(uint32(z) >> (uint(dm) % 32))
	if z-dn<<(uint(dm)%32) != 0 {
		goto r
	}
	if z < 0 {
		goto r
	}
	do = base.MemoryGrow(m, dn)
	a = m.M
	if do == -1 {
		goto a3
	}
	W = do << 16
s:
	bk = base.MemorySize(m) << 16
	if W == -1 {
		goto d
	}
	if bk == -1 {
		goto d
	}
	if uint32(bk) <= uint32(W) {
		goto d
	}
	dp = bk - W
	if uint32(dp) <= uint32(d+56) {
		goto d
	}
	f = W
	l = dp
	goto e
b:
	fe = 25714904
	ff = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[119])) = ff | 4
	goto q
a4:
	if T != -1 {
		f = T
		l = G
		goto e
	}
	goto b
ad:
	s = 0
	goto p
a5:
	t = 0
	goto l
c:
	ao = *(*int32)(unsafe.Add(a, _consts[94]))
	if uint32(d) <= uint32(ao) {
		goto a6
	}
	bg = *(*int32)(unsafe.Add(a, _consts[113]))
	if uint32(d) < uint32(bg) {
		goto a7
	}
	cV = d + 71
	e7 = *(*int32)(unsafe.Add(a, _consts[95]))
	if e7 != 0 {
		goto a8
	}
	bh = 65536
	*(*int32)(unsafe.Add(a, _consts[115])) = bh
	*(*int64)(unsafe.Add(a, _consts[116])) = -1
	*(*int32)(unsafe.Add(a, _consts[117])) = bh
	*(*int32)(unsafe.Add(a, _consts[95])) = (at+12)&-16 ^ 1431655768
	cW = 0
	*(*int32)(unsafe.Add(a, _consts[118])) = cW
	*(*int32)(unsafe.Add(a, _consts[119])) = cW
	bi = bh
a9:
	cX = cV + bi
	cY = 0 - bi
	z = cX & cY
	if uint32(z) <= uint32(d) {
		goto ba
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[123]))
	if cZ == 0 {
		goto t
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[102]))
	c1 = c0 + z
	if base.B2i32(uint32(c0) < uint32(c1))&base.B2i32(uint32(c1) <= uint32(cZ)) != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = 48
	w = 0
	goto a
L:
	P = *(*int32)(unsafe.Add(a, _consts[124]))
	if uint32(l0) < 11 {
		goto bb
	}
	o = (l0 + 19) & 496
bc:
	b4 = 3
	au = int32(uint32(o) >> (uint(b4) % 32))
	av = int32(uint32(P) >> (uint(au) % 32))
	if av&b4 != 0 {
		goto bd
	}
	B = *(*int32)(unsafe.Add(a, _consts[94]))
	if uint32(o) <= uint32(B) {
		d = o
		goto c
	}
	if av != 0 {
		goto be
	}
	aT = *(*int32)(unsafe.Add(a, _consts[92]))
	if aT == 0 {
		d = o
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(base.I32_ctz(aT)<<2)+uint32(_consts[93])))
	eX = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	aV = aU
	u = eX&-8 - o
	g = aU
bf:
	cg = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	if cg == 0 {
		goto bg
	}
	ay = cg
bh:
	eY = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	az = eY&-8 - o
	eZ = base.B2i32(uint32(az) < uint32(u))
	if uint32(az) < uint32(u) {
		goto bi
	}
	ci = u
bj:
	if uint32(az) < uint32(u) {
		goto bk
	}
	cj = g
bl:
	aV = ay
	u = ci
	g = cj
	goto bf
bb:
	o = 16
	goto bc
bd:
	b5 = 1
	b6 = av&b5 | au ^ b5
	ac = b6 << 3
	b7 = ac + 25714500
	aw = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[125])))
	aN = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if b7 == aN {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[125]))) = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = b7
bn:
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = ac | 3
	b8 = ac + aw
	eV = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = eV | 1
	w = aw + 8
	goto a
bm:
	*(*int32)(unsafe.Add(a, _consts[124])) = P & base.I32_rotl(int32(-2), b6)
	goto bn
be:
	b9 = int32(2) << (uint(au) % 32)
	ca = base.I32_ctz(av << (uint(au) % 32) & int32(int64(b9)|int64(0-b9)))
	ad = ca << 3
	cb = ad + 25714500
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[125])))
	aO = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if cb == aO {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[125]))) = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = cb
	aP = P
bp:
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = o | 3
	aQ = ad - o
	*(*int32)(unsafe.Add(a, uint32(ae+ad))) = aQ
	cd = ae + o
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = aQ | 1
	if B != 0 {
		goto bq
	}
br:
	*(*int32)(unsafe.Add(a, _consts[120])) = cd
	*(*int32)(unsafe.Add(a, _consts[94])) = aQ
	w = ae + 8
	goto a
bo:
	cc = P & base.I32_rotl(int32(-2), ca)
	*(*int32)(unsafe.Add(a, _consts[124])) = cc
	aP = cc
	goto bp
bq:
	aR = B & -8
	ce = aR + 25714500
	ax = *(*int32)(unsafe.Add(a, _consts[120]))
	cf = int32(1) << (uint(int32(uint32(B)>>3)) % 32)
	if aP&cf == 0 {
		goto bs
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[125])))
	aS = eW
bt:
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[125]))) = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = aS
	goto br
bs:
	*(*int32)(unsafe.Add(a, _consts[124])) = int32(int64(cf) | int64(aP))
	aS = ce
	goto bt
bu:
	af = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if g != aA {
		goto bv
	}
	cl = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if cl != 0 {
		goto bw
	}
	cm = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if cm == 0 {
		goto a5
	}
	cn = cm
	co = g + 16
bx:
	ag = cn
	ah = co
	C = ag
	aW = ah
u:
	cp = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if cp != 0 {
		ag = cp
		ah = C + 20
		C = ag
		aW = ah
		goto u
	}
	cq = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if cq != 0 {
		ag = cq
		ah = C + 16
		C = ag
		aW = ah
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	t = C
	goto l
bg:
	ch = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	if ch == 0 {
		goto bu
	}
	ay = ch
	goto bh
bi:
	ci = az
	goto bj
bk:
	cj = ay
	goto bl
bv:
	ck = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(ck)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = ck
	t = aA
	goto l
bw:
	cn = cl
	co = g + 20
	goto bx
M:
	ct = base.I32_clz(int32(uint32(cr) >> 8))
	cu = 1
	ai = int32(uint32(p)>>(uint(38-ct)%32))&cu - ct<<(uint(cu)%32) + 62
	goto N
v:
	if a6|a8 == 0 {
		goto by
	}
	ba = a6
	bb = a8
bz:
	if ba == 0 {
		j = a7
		h = bb
		goto aa
	}
	cC = ba
	cD = a7
	cE = bb
	goto S
O:
	a6 = 0
	a7 = cs
	a8 = aL
	goto v
P:
	cx = 25 - int32(uint32(ai)>>1)
	goto Q
bA:
	a6 = a5
	a7 = a1
	a8 = a2
	goto v
n:
	a3 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(E+int32(uint32(aZ)>>29)&4)+16))
	if a3 == a4 {
		goto bB
	}
	cz = a3
bC:
	if a3 != 0 {
		goto bD
	}
	a5 = aX
bE:
	if a4 != 0 {
		E = a4
		aX = a5
		aY = a1
		aZ = aZ << 1
		cy = a2
		goto R
	}
	goto bA
bB:
	cz = aX
	goto bC
bD:
	a5 = cz
	goto bE
by:
	a9 = 0
	cA = int32(2) << (uint(ai) % 32)
	cB = int32(int64(cA)|int64(a9-cA)) & D
	if cB == a9 {
		d = p
		goto c
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(base.I32_ctz(cB)<<2)+uint32(_consts[93])))
	ba = e1
	bb = a9
	goto bz
U:
	bc = aB
	goto V
W:
	bd = aj
	goto X
Y:
	be = cG
	goto Z
ab:
	cH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = cH
	s = aC
	goto p
ac:
	cK = cI
	cL = h + 20
	goto ae
a6:
	Q = *(*int32)(unsafe.Add(a, _consts[120]))
	aD = ao - d
	if 16 <= uint32(aD) {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ao | 3
	cP = ao + Q
	e6 = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = e6 | 1
	cQ = 0
	cR = cQ
	cS = cQ
bG:
	*(*int32)(unsafe.Add(a, _consts[94])) = cR
	*(*int32)(unsafe.Add(a, _consts[120])) = cS
	w = Q + 8
	goto a
bF:
	cO = Q + d
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = aD | 1
	*(*int32)(unsafe.Add(a, uint32(ao+Q))) = aD
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = d | 3
	cR = aD
	cS = cO
	goto bG
a7:
	cT = d + A
	cU = bg - d
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = cU | 1
	*(*int32)(unsafe.Add(a, _consts[91])) = cT
	*(*int32)(unsafe.Add(a, _consts[113])) = cU
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = d | 3
	w = A + 8
	goto a
a8:
	e8 = *(*int32)(unsafe.Add(a, _consts[115]))
	bi = e8
	goto a9
ba:
	*(*int32)(unsafe.Add(a, _consts[121])) = 48
	w = 0
	goto a
t:
	e9 = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if e9&4 != 0 {
		goto q
	}
	if A != 0 {
		goto bH
	}
bI:
	S = base.MemorySize(m) << 16
	if S == -1 {
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[117]))
	c5 = c4 - 1
	if c5&S != 0 {
		goto bJ
	}
	x = z
bK:
	if uint32(x) <= uint32(d) {
		goto b
	}
	if 2147483646 < uint32(x) {
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[123]))
	if c6 != 0 {
		goto bL
	}
bM:
	if x == 0 {
		goto bN
	}
	c9 = 16
	da = int32(uint32(x) >> (uint(c9) % 32))
	if x-da<<(uint(c9)%32) != 0 {
		goto w
	}
	if x < 0 {
		goto w
	}
	db = base.MemoryGrow(m, da)
	a = m.M
	if db == -1 {
		goto bO
	}
	aE = db << 16
x:
	if aE != S {
		U = aE
		H = x
		goto y
	}
	f = S
	l = x
	goto e
y:
	if uint32(d+72) <= uint32(H) {
		goto z
	}
	if U == -1 {
		goto z
	}
	df = *(*int32)(unsafe.Add(a, _consts[115]))
	V = (df + (cV - H)) & (0 - df)
	if 2147483646 < uint32(V) {
		goto bP
	}
	if V == 0 {
		goto bQ
	}
	dg = 16
	dh = int32(uint32(V) >> (uint(dg) % 32))
	if V-dh<<(uint(dg)%32) != 0 {
		goto A
	}
	if V < 0 {
		goto A
	}
	di = base.MemoryGrow(m, dh)
	a = m.M
	if di == -1 {
		goto bR
	}
	bj = di << 16
B:
	if bj != -1 {
		goto bS
	}
	dj = 0
	aF = dj - H
	if aF == dj {
		goto C
	}
	dk = 16
	dl = int32(uint32(aF) >> (uint(dk) % 32))
	if aF-dl<<(uint(dk)%32) != 0 {
		goto D
	}
	if aF < 0 {
		goto D
	}
	fd = base.MemoryGrow(m, dl)
	a = m.M
	if fd == -1 {
		goto bT
	}
C:
	goto b
bU:
	G = (cX - bg) & cY
	if 2147483646 < uint32(G) {
		goto b
	}
	if G == 0 {
		goto bV
	}
	dc = 16
	dd = int32(uint32(G) >> (uint(dc) % 32))
	if G-dd<<(uint(dc)%32) != 0 {
		goto E
	}
	if G < 0 {
		goto E
	}
	de = base.MemoryGrow(m, dd)
	a = m.M
	if de == -1 {
		goto bW
	}
	T = de << 16
F:
	fb = *(*int32)(unsafe.Add(a, uint32(R)))
	fc = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if T == fb+fc {
		goto a4
	}
	U = T
	H = G
	goto y
bH:
	R = 25714908
bX:
	c2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(c2) <= uint32(A) {
		goto bY
	}
bZ:
	c3 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if c3 != 0 {
		R = c3
		goto bX
	}
	goto bI
bY:
	fa = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if uint32(A) < uint32(c2+fa) {
		goto bU
	}
	goto bZ
bJ:
	x = z - S + (c5+S)&(0-c4)
	goto bK
bL:
	c7 = *(*int32)(unsafe.Add(a, _consts[102]))
	c8 = c7 + x
	if uint32(c8) <= uint32(c7) {
		goto b
	}
	if uint32(c6) < uint32(c8) {
		goto b
	}
	goto bM
bN:
	aE = base.MemorySize(m) << 16
	goto x
w:
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	*(*int32)(unsafe.Add(a, _consts[121])) = 48
	aE = -1
	goto x
bV:
	T = base.MemorySize(m) << 16
	goto F
E:
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	*(*int32)(unsafe.Add(a, _consts[121])) = 48
	T = -1
	goto F
z:
	if U != -1 {
		f = U
		l = H
		goto e
	}
	goto b
bP:
	f = U
	l = H
	goto e
bQ:
	bj = base.MemorySize(m) << 16
	goto B
A:
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	*(*int32)(unsafe.Add(a, _consts[121])) = 48
	bj = -1
	goto B
bS:
	f = U
	l = V + H
	goto e
D:
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	*(*int32)(unsafe.Add(a, _consts[121])) = 48
	goto C
a2:
	W = base.MemorySize(m) << 16
	goto s
r:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	*(*int32)(unsafe.Add(a, _consts[121])) = 48
	W = -1
	goto s
aU:
	*(*int32)(unsafe.Add(a, _consts[101])) = bl
	goto aV
k:
	fp = *(*int32)(unsafe.Add(a, _consts[97]))
	if uint32(f) < uint32(fp) {
		goto b0
	}
b1:
	I = 25714908
b2:
	bm = *(*int32)(unsafe.Add(a, uint32(I)))
	if f+l != bm {
		goto b3
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(I)+12)))
	if fq&8 == 0 {
		goto aH
	}
b4:
	aG = 25714908
b5:
	dK = *(*int32)(unsafe.Add(a, uint32(aG)))
	if uint32(dK) <= uint32(c) {
		goto b6
	}
b7:
	fs = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	aG = fs
	goto b5
b8:
	if uint32(f) <= uint32(c) {
		goto k
	}
	if uint32(c) < uint32(dq) {
		goto k
	}
	fl = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if fl&8 != 0 {
		goto k
	}
	dF = (-8 - c) & 15
	dG = c + dF
	fm = 25714472
	fn = *(*int32)(unsafe.Add(a, _consts[113]))
	dH = fn + l
	dI = dH - dF
	*(*int32)(unsafe.Add(a, uint32(dG)+4)) = dI | 1
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = dr + l
	fo = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, _consts[112])) = fo
	*(*int32)(unsafe.Add(a, _consts[113])) = dI
	*(*int32)(unsafe.Add(a, _consts[91])) = dG
	*(*int32)(unsafe.Add(a, uint32(c+dH)+4)) = 56
	goto m
aW:
	X = 25714908
b9:
	dq = *(*int32)(unsafe.Add(a, uint32(X)))
	dr = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if f == dq+dr {
		goto b8
	}
	ds = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if ds != 0 {
		X = ds
		goto b9
	}
	goto k
aX:
	du = dt
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, _consts[97])) = f
	goto a0
b0:
	*(*int32)(unsafe.Add(a, _consts[97])) = f
	goto b1
b3:
	dJ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if dJ != 0 {
		I = dJ
		goto b2
	}
	goto b4
ca:
	dL = 15
	dM = (-8 - f) & dL
	dN = f + dM
	dO = 56
	dP = l - dO
	dQ = dP - dM
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = dQ | 1
	*(*int32)(unsafe.Add(a, uint32(f+dP)+4)) = dO
	dR = aH + (55-aH)&dL - 63
	if uint32(dR) < uint32(c+16) {
		goto cb
	}
	v = dR
cc:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 35
	ft = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, _consts[112])) = ft
	*(*int32)(unsafe.Add(a, _consts[113])) = dQ
	*(*int32)(unsafe.Add(a, _consts[91])) = dN
	fu = 25714916
	f2 = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = f2
	fv = 25714908
	f3 = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = f3
	*(*int32)(unsafe.Add(a, _consts[126])) = v + 8
	*(*int32)(unsafe.Add(a, _consts[100])) = l
	*(*int32)(unsafe.Add(a, _consts[96])) = f
	*(*int32)(unsafe.Add(a, _consts[122])) = 0
	bn = v + 36
cd:
	*(*int32)(unsafe.Add(a, uint32(bn))) = 7
	dS = bn + 4
	if uint32(dS) < uint32(aH) {
		bn = dS
		goto cd
	}
	if c == v {
		goto m
	}
	fw = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = fw & -2
	y = v - c
	*(*int32)(unsafe.Add(a, uint32(v))) = y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y | 1
	if uint32(y) <= 255 {
		goto ce
	}
	if uint32(y) <= 16777215 {
		goto cf
	}
	Y = 31
cg:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Y
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	bq = Y << 2
	dY = *(*int32)(unsafe.Add(a, _consts[92]))
	dZ = int32(1) << (uint(Y) % 32)
	if dY&dZ == 0 {
		goto ch
	}
	if Y != 31 {
		goto ci
	}
	d0 = 0
cj:
	fy = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[93])))
	br = y << (uint(d0) % 32)
	J = fy
ck:
	fz = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if fz&-8 == y {
		goto cl
	}
	d1 = J + int32(uint32(br)>>29)&4
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+16))
	if d2 != 0 {
		br = br << 1
		J = d2
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(d1+16))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = J
cm:
	bs = c
	bt = c
	bu = 8
	bv = 12
G:
	*(*int32)(unsafe.Add(a, uint32(bv+c))) = bs
	*(*int32)(unsafe.Add(a, uint32(c+bu))) = bt
	goto m
b6:
	fr = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	aH = dK + fr
	if uint32(c) < uint32(aH) {
		goto ca
	}
	goto b7
cb:
	v = c
	goto cc
ce:
	bo = y & 248
	dT = bo + 25714500
	dU = *(*int32)(unsafe.Add(a, _consts[124]))
	dV = int32(1) << (uint(int32(uint32(y)>>3)) % 32)
	if dU&dV == 0 {
		goto cn
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[125])))
	bp = fx
co:
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[125]))) = c
	bs = bp
	bt = dT
	bu = 12
	bv = 8
	goto G
cn:
	*(*int32)(unsafe.Add(a, _consts[124])) = int32(int64(dU) | int64(dV))
	bp = dT
	goto co
cf:
	dW = base.I32_clz(int32(uint32(y) >> 8))
	dX = 1
	Y = int32(uint32(y)>>(uint(38-dW)%32))&dX | dW<<(uint(dX)%32) ^ 62
	goto cg
cl:
	d3 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(d3)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d3
	bs = J
	bt = 0
	bu = 24
	bv = 12
	goto G
ch:
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[93]))) = c
	*(*int32)(unsafe.Add(a, _consts[92])) = int32(int64(dY) | int64(dZ))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bq + 25714764
	goto cm
ci:
	d0 = 25 - int32(uint32(Y)>>1)
	goto cj
aI:
	*(*int32)(unsafe.Add(a, _consts[91])) = b
	fD = 25714472
	fE = *(*int32)(unsafe.Add(a, _consts[113]))
	d9 = fE + aI
	*(*int32)(unsafe.Add(a, _consts[113])) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d9 | 1
	goto g
aJ:
	*(*int32)(unsafe.Add(a, _consts[120])) = b
	fG = 25714468
	fH = *(*int32)(unsafe.Add(a, _consts[94]))
	aJ = fH + aI
	*(*int32)(unsafe.Add(a, _consts[94])) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ | 1
	*(*int32)(unsafe.Add(a, uint32(b+aJ))) = aJ
	goto g
aK:
	ea = ap & -8
	K = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(ap) <= 255 {
		goto cp
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if K != i {
		goto cq
	}
	ec = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if ec != 0 {
		goto cr
	}
	ed = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ed == 0 {
		goto cs
	}
	ee = ed
	ef = i + 16
ct:
	ar = ef
	as = ee
	bz = ar
	L = as
H:
	eg = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if eg != 0 {
		ar = L + 20
		as = eg
		bz = ar
		L = as
		goto H
	}
	eh = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if eh != 0 {
		ar = L + 16
		as = eh
		bz = ar
		L = as
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	q = L
I:
	if aq == 0 {
		goto f
	}
	ei = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ej = ei << 2
	fK = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[93])))
	if fK == i {
		goto cu
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if i == fN {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = q
cw:
	if q == 0 {
		goto f
	}
cx:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = aq
	bA = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bA != 0 {
		goto cy
	}
cz:
	bB = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if bB == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = bB
	*(*int32)(unsafe.Add(a, uint32(bB)+24)) = q
f:
	ek = i + ea
	fO = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	r = aI + ea
	el = fO
	em = ek
	goto aL
cp:
	by = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if by != K {
		*(*int32)(unsafe.Add(a, uint32(K)+8)) = by
		*(*int32)(unsafe.Add(a, uint32(by)+12)) = K
		goto f
	}
	fI = 25714460
	fJ = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, _consts[124])) = fJ & base.I32_rotl(int32(-2), int32(uint32(ap)>>3))
	goto f
cq:
	eb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(eb)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = eb
	q = K
	goto I
cs:
	q = 0
	goto I
cr:
	ee = ec
	ef = i + 20
	goto ct
cu:
	*(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[93]))) = q
	if q != 0 {
		goto cx
	}
	fL = 25714464
	fM = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, _consts[92])) = fM & base.I32_rotl(int32(-2), ei)
	goto f
cv:
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = q
	goto cw
cy:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bA
	*(*int32)(unsafe.Add(a, uint32(bA)+24)) = q
	goto cz
aM:
	bC = r & 248
	en = bC + 25714500
	eo = *(*int32)(unsafe.Add(a, _consts[124]))
	ep = int32(1) << (uint(int32(uint32(r)>>3)) % 32)
	if eo&ep == 0 {
		goto cA
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[125])))
	bD = fP
cB:
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[125]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bD
	goto g
cA:
	*(*int32)(unsafe.Add(a, _consts[124])) = int32(int64(ep) | int64(eo))
	bD = en
	goto cB
aN:
	eq = base.I32_clz(int32(uint32(r) >> 8))
	er = 1
	Z = int32(uint32(r)>>(uint(38-eq)%32))&er | eq<<(uint(er)%32) ^ 62
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[93]))) = b
	*(*int32)(unsafe.Add(a, _consts[92])) = int32(int64(es) | int64(et))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bE + 25714764
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	goto g
aQ:
	eu = 25 - int32(uint32(Z)>>1)
	goto aR
aT:
	ex = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(ex)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ex
	goto g
af:
	*(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[93]))) = s
	if s != 0 {
		goto ai
	}
	eA = D & base.I32_rotl(int32(-2), ey)
	*(*int32)(unsafe.Add(a, _consts[92])) = eA
	aa = eA
	goto h
ag:
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = s
	goto ah
aj:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = bG
	*(*int32)(unsafe.Add(a, uint32(bG)+24)) = s
	goto ak
al:
	eB = j | p
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = eB | 3
	eC = eB + h
	fU = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	*(*int32)(unsafe.Add(a, uint32(eC)+4)) = fU | 1
	goto i
am:
	bI = j & 248
	eD = bI + 25714500
	eE = *(*int32)(unsafe.Add(a, _consts[124]))
	eF = int32(1) << (uint(int32(uint32(j)>>3)) % 32)
	if eE&eF == 0 {
		goto cC
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[125])))
	bJ = fV
cD:
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[125]))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = eD
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bJ
	goto i
cC:
	*(*int32)(unsafe.Add(a, _consts[124])) = int32(int64(eF) | int64(eE))
	bJ = eD
	goto cD
an:
	eG = base.I32_clz(int32(uint32(j) >> 8))
	eH = 1
	ab = int32(uint32(j)>>(uint(38-eG)%32))&eH | eG<<(uint(eH)%32) ^ 62
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[93]))) = e
	*(*int32)(unsafe.Add(a, _consts[92])) = int32(int64(eI) | int64(aa))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bK + 25714764
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e
	goto i
aq:
	eJ = 25 - int32(uint32(ab)>>1)
	goto ar
at:
	eM = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(eM)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = eM
	goto i
ax:
	*(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[93]))) = t
	if t != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, _consts[92])) = aT & base.I32_rotl(int32(-2), eN)
	goto j
ay:
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = t
	goto az
aB:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bM
	*(*int32)(unsafe.Add(a, uint32(bM)+24)) = t
	goto aC
aD:
	eP = u | o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = eP | 3
	eQ = eP + g
	f0 = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	*(*int32)(unsafe.Add(a, uint32(eQ)+4)) = f0 | 1
	goto aG
aE:
	bP = B & -8
	eR = bP + 25714500
	aK = *(*int32)(unsafe.Add(a, _consts[120]))
	eS = int32(1) << (uint(int32(uint32(B)>>3)) % 32)
	if eS&P == 0 {
		goto cE
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[125])))
	bQ = f1
cF:
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[125]))) = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = eR
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = bQ
	goto aF
cE:
	*(*int32)(unsafe.Add(a, _consts[124])) = int32(int64(eS) | int64(P))
	bQ = eR
	goto cF
}
