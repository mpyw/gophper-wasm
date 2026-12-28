//go:build !arm64 && !amd64

package p32

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p31"
	"unsafe"
)

func Fn1795(m *base.Module, l0 int32) int32 {
	var a int32
	a = 8
	return (l0<<(uint(a)%32) | int32(uint32(l0)>>(uint(a)%32))) & 65535
}
func Fn4276(m *base.Module, l0 int32, l1 int32) int32 {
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
	g3 = 25633496
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	bC = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = bC
	g4 = 25544036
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
	Fn11754(m, b+408, g1)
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
	cY = Fn9462(m)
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
	Fn11252(m, cY, bD, bD, bD)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	g9 = 1
	*(*uint8)(unsafe.Add(a, _consts[8])) = uint8(g9)
	ha = 25635680
	cZ = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = g2 | cZ
	hb = 25636280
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
	Fn11761(m, b+408)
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
	Fn11761(m, b+408)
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
	h0 = 25636801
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
	Fn7313(m)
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
	Fn11854(m)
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
	Fn8991(m)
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
	Fn7315(m)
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
	Fn10009(m, 0)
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
	Fn11252(m, 25636192, dz, 1104, dz)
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
	ib = 25636280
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
	Fn4278(m)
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
	Fn11312(m, mv)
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
	Fn9438(m, mx)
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
	hf = Fn11297(m, 25636236, c4)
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
	Fn10120(m, aw, 0)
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
	ax = Fn9976(m, c7, 1)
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
	Fn11612(m, aw)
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
	Fn9483(m, aw)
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
	Fn11874(m)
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
	hp = Fn9976(m, c8, 1)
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
	hw = 25636192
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
	hD = Fn27942(m, aB+16, P+16, dc)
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
	hE = 25636192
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
	hL = Fn27942(m, aD+16, Q+16, di)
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
	hM = 25636192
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
	hT = Fn27942(m, aF+16, R+16, do)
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
	hy = Fn11765(m, P)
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
	hG = Fn11765(m, Q)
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
	hO = Fn11765(m, R)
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
	hW = 25636344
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
	dx = Fn9954(m, 9004884, 24)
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
	Fn4141(m, dA, 9217672, dA)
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
	c = Fn4167(m)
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
	ac = Fn9460(m)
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
	Fn11609(m, c+4, 2, 1)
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
	ew = Fn9458(m)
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
	jv = Fn10905(m, ju, O)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, uint32(jt+jv<<(uint(eD)%32))))
	*(*int32)(unsafe.Add(a, uint32(O))) = jw
	jx = 25635604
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
	Fn11269(m, c+160, jz+jA, cg)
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
	Fn11269(m, e1, j4+j5, e0)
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
	Fn11338(m, e1, 3201, fs, fs)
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
	Fn4230(m)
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
	Fn9415(m, c, kW, kX)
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
	Fn11312(m, 25543944)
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
	Fn4230(m)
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
	lT = Fn4282(m, c)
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
	Fn4268(m, f)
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
	gy = Fn4222(m, l8<<2+4)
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
	Fn11312(m, 25543944)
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
	iK = Fn27942(m, aN+16, y+16, d1)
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
	Fn9438(m, y)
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
	iF = Fn11765(m, y)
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
	Fn27978(m, y)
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
	i4 = Fn27942(m, aT+16, v+16, el)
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
	Fn9438(m, v)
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
	Fn9438(m, ab)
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
	iZ = Fn11765(m, v)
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
	Fn27978(m, ab)
	a = m.M
	goto A
ci:
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = 6
	goto z
cg:
	Fn27978(m, v)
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
		jW = Fn11766(m, J+16, jV)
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
	Fn11307(m, T, aX)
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
	jK = Fn27942(m, aZ+16, t+16, eL)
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
	jO = Fn11250(m, jN, eO, cq-15)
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
	jF = Fn11765(m, t)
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
		kF = Fn11766(m, L+16, kE)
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
	Fn11307(m, V, A)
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
		kh = Fn11766(m, K+16, kg)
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
	ks = Fn27942(m, a4+16, u+16, fg)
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
	kw = Fn11250(m, kv, fj, cy-15)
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
	kn = Fn11765(m, u)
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
	Fn4280(m, fv)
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
	Fn4280(m, fD)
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
	k2 = Fn27942(m, cE+16, cD+16, fL)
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
	lg = Fn4232(m, lf)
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
	ll = Fn4232(m, lk)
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
	k9 = Fn4232(m, k8)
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
	lA = Fn4232(m, lz)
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
	lF = Fn4232(m, lE)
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
	lt = Fn4232(m, ls)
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
	Fn9415(m, ao, lJ, lK)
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
	lP = Fn27942(m, cJ+16, cI+16, gs)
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
	md = Fn4282(m, cK)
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
	Fn11338(m, cK+204, 3201, gF, gF)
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
	Fn12098(m, cS, gX)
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
func Fn20424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) {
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
	ck = 9020015
ai:
	if cj != 0 {
		goto aj
	}
	cl = 9018885
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cl
	Fn19917(m, l0, 8569016, b+208)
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
	Fn20319(m, f, v)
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
	Fn20259(m, V, c)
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
	jE = Fn20100(m, jC+24, jD, c)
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
	cc = Fn20054(m, d, cb, ca, cb)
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
	ce = Fn20054(m, d, aX-2, ca, 0)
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
	K = bb + 23762144
	L = 9004821
e:
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	D = L
	E = f3
d:
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(f4)+uint32(_consts[43]))))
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
	Fn19917(m, l0, 8894950, b+160)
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
	ck = 9018885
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
	cn = Fn20501(m, l0, l3)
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
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 8418649
	a0 = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(a0)
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 14086
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 14087
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 14088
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
	fL = Fn20504(m, b+220, cq)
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
	y = Fn20045(m, l0, a2, fQ, fR)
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
	Fn19917(m, l0, 9280741, b+176)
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
	cm = Fn20480(m, aZ, l1)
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
	Fn19917(m, l0, 9029876, b+192)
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
	Fn19917(m, l0, 8801117, 0)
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
	Q = Fn20047(m, d, 8949606, b+112)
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
	dd = 8598279
bb:
	de = *(*int32)(unsafe.Add(a, uint32(bc)))
	gF = Fn20505(m, l0, 18, dd, 0, de)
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
	gI = Fn20505(m, l0, df, R, gH, de)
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
	g1 = Fn27955(m, s)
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
	g5 = Fn19863(m, b4)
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
	Fn20506(m, l0, e, 32, hm)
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
	aD = 23765584
bO:
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+181)))
	if hM != 0 {
		goto I
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+84)))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+181)))
	ad = Fn20113(m, bA, dW, aD, dX)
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
	hP = Fn20413(m, l0, dW, ad, aD)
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
	D = 9004815
	E = C
	goto d
aE:
	K = a5 + 23762144
	L = 9004815
	goto e
aF:
	D = 9004816
	E = C
	goto d
aG:
	K = a6 + 23762144
	L = 9004816
	goto e
aH:
	D = 9004817
	E = C
	goto d
aI:
	K = a7 + 23762144
	L = 9004817
	goto e
aJ:
	D = 9004818
	E = C
	goto d
aK:
	K = a8 + 23762144
	L = 9004818
	goto e
aL:
	D = 9004819
	E = C
	goto d
aM:
	K = a9 + 23762144
	L = 9004819
	goto e
aN:
	D = 9004820
	E = C
	goto d
aO:
	K = ba + 23762144
	L = 9004820
	goto e
aP:
	D = 9004821
	E = C
	goto d
a3:
	cF = 0
	Fn19917(m, l0, 8894916, cF)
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
	Fn19917(m, l0, 8894891, cE)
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
	r = Fn20440(m, d, J)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	if r == 0 {
		goto bS
	}
	gc = *(*int32)(unsafe.Add(a, uint32(e)))
	gd = Fn20481(m, l0, r, 8418649, gc)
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
	gh = Fn20055(m, d, r, at)
	a = m.M
	if gh == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = r
	Fn19917(m, l0, 8568519, b+144)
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
	Fn20482(m, l0, p)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	Fn20483(m, l0)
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
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[43]))))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+uint32(_consts[43]))))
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
	cW = 25702500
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
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[43]))))
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+uint32(_consts[43]))))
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
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[44]))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(av+at))))
	if bg == cM {
		goto cc
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+uint32(_consts[43]))))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+uint32(_consts[43]))))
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
	Fn19917(m, l0, 8499978, b+128)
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
	dd = 8598260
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
	gP = Fn20451(m, d, 60, b+268, 0)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	gR = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = Fn20442(m, gR, gP)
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
	gO = Fn27955(m, bn)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 8418649
	Fn19917(m, l0, 8566447, b+96)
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
	g0 = Fn27955(m, do)
	a = m.M
	dp = g0&1073741823 + 1
	goto co
bk:
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(q)+50)))
	dt = g2
	goto bl
bm:
	g3 = Fn19876(m, d, b4)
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
	Fn20506(m, l0, e, 2, l7)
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
	*(*int32)(unsafe.Add(a, uint32(ik+aE<<2))) = 23765584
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
	Fn19917(m, l0, 8502253, dH)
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
	hJ = Fn27955(m, by)
	a = m.M
	aB = hJ&1073741823 + 1
	goto bK
bL:
	base.MemoryCopy(m, H, by, aB)
	goto bM
cU:
	bz = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = Fn27955(m, bz)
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
	hL = Fn27955(m, dS)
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
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+uint32(_consts[43]))))
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+uint32(_consts[43]))))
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
	base.MemoryCopy(m, aG+2, int32(23766640), ej)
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
	iw = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(b8)&7<<1)+uint32(_consts[45]))))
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
	I = Fn20476(m, l0)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	if I == 0 {
		goto z
	}
	Fn20484(m, l0, 1, p)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	jb = Fn20485(m, I, 189)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = jb
	jd = Fn20354(m, I, 149, p, aP, 2)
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
	Fn20495(m, l0, 9155742, b+16)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	Fn19878(m, d, b0)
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
	Fn19917(m, l0, 8930469, b+80)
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
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[43]))))
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(eS)+uint32(_consts[43]))))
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
	Fn19917(m, l0, 8848706, e0)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 130938
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8645452
	Fn19851(m, 11, 9005116, b - -64)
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
	e4 = 9355702
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e2 + (e1 - e3) - base.B2i32(jf == 59)
	jg = Fn20047(m, d, 8557789, b+48)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	b0 = jg
	goto dx
dN:
	e4 = 9102925
	goto dO
dy:
	Fn20507(m, l0, c, aP)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	Fn20496(m, l0, p)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	jq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = jq
	jr = Fn20047(m, d, 9259118, b)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	Fn20497(m, I, p, jr, 0)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	ju = Fn20353(m, I, 168, 0, 1)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	goto dz
dA:
	e5 = 25702520
	goto dB
av:
	Fn20007(m, d)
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
	Fn19857(m, f, u)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	goto am
an:
	Fn20066(m, f, t)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	goto ao
w:
	j0 = *(*int32)(unsafe.Add(a, _consts[46]))
	if j0 != 0 {
		goto dP
	}
dQ:
	j8 = *(*int32)(unsafe.Add(a, _consts[47]))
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
	Fn19856(m, f, g)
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
	j1 = *(*int32)(unsafe.Add(a, _consts[48]))
	j2 = m.T0[j1].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	j4 = 25702016
	j5 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = j5 - j2
	j6 = 25702052
	j7 = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = j7 - 1
	goto dQ
}
func Fn20448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	d = Fn20045(m, l0, aO, kG, kH)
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
	Fn19853(m, fJ, cd)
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
	Fn19917(m, l0, 8569586, k+96)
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
	Fn20319(m, x, J)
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
	Fn20066(m, fy, kt)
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
	Fn19858(m, q, dh)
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
	Fn20319(m, o, l1)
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
	Fn20320(m, o, l2, 1)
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
	fX = 8651362
bb:
	Fn19917(m, l0, fX, 0)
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
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+uint32(_consts[43]))))
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(fN)+uint32(_consts[43]))))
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
	ld = Fn20510(m, l0, d)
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
	fX = 8893576
	goto bb
bj:
	la = Fn20573(m, l0, d, 128, 0, k+152)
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
	lf = Fn20575(m, l0, d, L)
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
	lq = Fn19935(m, aH)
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
	v = Fn20045(m, l0, 0, lK, lO)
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
	mz = Fn20782(m, bu, ci)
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
	hj = Fn20598(m, c, by, l)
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
	aS = Fn19876(m, z, ku&4294967292)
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
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(hw&255)+uint32(_consts[43]))))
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
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(dZ)+uint32(_consts[43]))))
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(hE)+uint32(_consts[43]))))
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
	f1 = Fn20048(m, l0)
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
	Fn20319(m, z, K)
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
	Fn20583(m, a3)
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
	Fn20584(m, df, cb, 8902786)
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
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(dD)+uint32(_consts[43]))))
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(gz)+uint32(_consts[43]))))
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
	me = Fn20651(m, 0, br, bs, -1)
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
	gr = Fn27955(m, dy)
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
	mi = Fn27955(m, gs)
	a = m.M
	gt = mi + gs
	goto cb
b3:
	dA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	gv = Fn27955(m, dA)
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
	mj = Fn27955(m, gw)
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
	mw = Fn27948(m, mu, mv)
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
	mJ = Fn20523(m, mI, gO, -1)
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
	gL = *(*int32)(unsafe.Add(a, _consts[51]))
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
	g = Fn20476(m, l0)
	a = m.M
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	Fn20482(m, l0, bv)
	a = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = P + 2
	mQ = Fn20598(m, l0, t, d)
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
	mU = Fn20353(m, g, 77, 0, aR)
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
	Fn20478(m, l0, R, t, d, 116)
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
	m2 = Fn20353(m, g, 36, R, 0)
	a = m.M
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	m4 = Fn20485(m, g, 9)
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
	Fn20557(m, l0, t, nM, 1, nN)
	a = m.M
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	nP = *(*int32)(unsafe.Add(a, uint32(v)+20))
	nQ = *(*int32)(unsafe.Add(a, uint32(v)))
	Fn20557(m, l0, bv, nP, 0, nQ)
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
	oC = Fn20353(m, g, 72, hh, hh)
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
	oI = Fn20353(m, g, 124, R, 0)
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
	gY = 25702520
	goto cu
cv:
	Fn20478(m, l0, P, bv, v, 114)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	nc = Fn20353(m, g, 36, P, 0)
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
	ns = Fn20353(m, g, 129, R, aB)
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
	nz = Fn20354(m, g, 131, R, P, aB)
	a = m.M
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	nB = Fn20354(m, g, 130, R, aR, aB)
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
	nG = Fn20353(m, g, 40, P, dL)
	a = m.M
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	nI = Fn20353(m, g, 124, P, 0)
	a = m.M
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	nK = Fn20353(m, g, 124, R, 0)
	a = m.M
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	dM = nc
	goto cw
cF:
	nf = Fn20353(m, g, 137, P, aB)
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
	Fn20601(m, l0, mQ, aB)
	a = m.M
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	dL = nf
	goto aq
cM:
	ni = Fn20354(m, g, 31, R, 0, aB)
	a = m.M
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	Fn20780(m, l0, cf, d)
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
	gZ = 25702520
	goto cP
ap:
	nu = Fn20353(m, g, 137, P, aB)
	a = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	dL = nu
	goto aq
cG:
	nx = Fn20486(m, g, 139, R)
	a = m.M
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	g0 = 152
	goto cH
cI:
	Fn20063(m, g, d, -5)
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
	nS = Fn20782(m, a5, ck)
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
	nV = Fn20354(m, g, 114, P, nU, bv)
	a = m.M
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	Fn20577(m, l0, a6)
	a = m.M
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	nY = *(*int32)(unsafe.Add(a, uint32(a5)+44))
	nZ = Fn20354(m, g, 116, R, nY, t)
	a = m.M
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	Fn20577(m, l0, a5)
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
	g7 = Fn20353(m, g, 36, P, 0)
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
	of = Fn20354(m, g, 136, P, aR, 1)
	a = m.M
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	hc = dQ
cY:
	oh = Fn20353(m, g, 140, R, aR)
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
	ok = Fn20353(m, g, 40, P, g7+1)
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
	oq = Fn20353(m, g, 124, P, 0)
	a = m.M
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	os = Fn20353(m, g, 124, R, 0)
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
	ob = Fn20486(m, g, 139, R)
	a = m.M
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	od = Fn20353(m, g, 131, R, P)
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
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+uint32(_consts[52]))))
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(cl+g8))))
	if dO == g9 {
		goto c6
	}
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+uint32(_consts[43]))))
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(g9)+uint32(_consts[43]))))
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
	he = 25702520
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
	hg = 25702520
	goto c9
cB:
	Fn20583(m, l0)
	a = m.M
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	goto cC
cD:
	hi = 25702520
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
	Fn19917(m, c, 8929790, e+16)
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
	Fn19917(m, c, 9278305, e - -64)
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
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+uint32(_consts[43]))))
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(hK)+uint32(_consts[43]))))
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
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+uint32(_consts[53]))))
	if d3 == hN {
		goto dz
	}
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(d3)+uint32(_consts[43]))))
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(hN)+uint32(_consts[43]))))
	if oY == oZ {
		goto ax
	}
	cu = 0
dA:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(cu+aF))))
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+uint32(_consts[54]))))
	if d4 == hO {
		goto dB
	}
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(d4)+uint32(_consts[43]))))
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(hO)+uint32(_consts[43]))))
	if o0 == o1 {
		goto ay
	}
	cv = 0
dC:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(cv+aF))))
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+uint32(_consts[55]))))
	if d5 == hP {
		goto dD
	}
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(d5)+uint32(_consts[43]))))
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(hP)+uint32(_consts[43]))))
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
	Fn19917(m, c, 8568487, e+80)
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
	Fn20536(m, c, 0, 9051636, e+48)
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
	po = Fn20354(m, y, 11, cA, ea, hZ+hY)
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
	ps = Fn20429(m, c, w, e+156)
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
	Fn20492(m, y, cA)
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
	h1 = 25702520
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
	pX = Fn20353(m, y, 120, aY, aG)
	a = m.M
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(e)+160))
	in = Fn20486(m, y, 12, pZ)
	a = m.M
	p0 = m.ExcPending
	if p0 != 0 {
		goto a
	}
	p1 = Fn20354(m, y, 99, aJ, aG, bE)
	a = m.M
	p2 = m.ExcPending
	if p2 != 0 {
		goto a
	}
	p3 = Fn20353(m, y, 129, aY, bF)
	a = m.M
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	p5 = Fn20354(m, y, 130, aY, bE, bF)
	a = m.M
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	Fn20494(m, y, in)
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
	pI = Fn20048(m, c)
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
	bD = 25702520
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
	io = 25702520
	goto dT
db:
	qe = *(*int32)(unsafe.Add(a, uint32(I)))
	qf = Fn20488(m, e+116, I)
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
	qv = Fn20353(m, y, 73, 0, ek)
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
	jC = Fn20486(m, f, 12, rq)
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
	jK = Fn20600(m, h, jJ, s)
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
	rS = Fn20353(m, f, jL, jK, s)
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
	Fn20479(m, h, r1, U)
	a = m.M
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
ep:
	r3 = Fn20486(m, f, 52, U)
	a = m.M
	r4 = m.ExcPending
	if r4 != 0 {
		goto a
	}
	r5 = Fn20353(m, f, 73, -1, U)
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
	sb = Fn20486(m, f, 13, U)
	a = m.M
	sc = m.ExcPending
	if sc != 0 {
		goto a
	}
es:
	fp = 1
	fq = U + fp
	sd = int32(*(*int16)(unsafe.Add(a, uint32(j)+36)))
	se = Fn20354(m, f, 82, T+fp, fq, sd-fp)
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
	Fn20592(m, h, c6, 128, 0, 1, j, U+(sj^-1), bj, b1)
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
	sR = Fn20354(m, f, 129, sQ, T, bT)
	a = m.M
	sS = m.ExcPending
	if sS != 0 {
		goto a
	}
	dd = 1
M:
	Fn20601(m, h, bT, T)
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
	Fn20593(m, h, j, bk, j9, ka, bm, fw, int32(uint32(aD^-1)>>31), bj&255, b1, S+116, fw, bR)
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
	Fn20596(m, h, j, j9, ka, bm, bk, 0, dd, base.B2i32(kb == 0))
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
	Fn20541(m, f, b1)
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
	Fn20494(m, f, c8)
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
	Fn19917(m, c, 8527392, e+32)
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
	aZ = Fn20579(m, c, l, 116, iO, -1, iO, e+188, e+184)
	a = m.M
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	bN = Fn19876(m, z, base.I64_extend_i32_u(aZ<<2+8))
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
	ja = 9020015
e1:
	if i9 != 0 {
		goto e2
	}
	jb = 9018885
e3:
	*(*int32)(unsafe.Add(a, uint32(cN))) = jb
	Fn19917(m, c, 8569016, cN)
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
	Fn19917(m, c, 8425429, 0)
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
	Fn19917(m, c, 9280662, e)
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
	ja = 9018885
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
	qQ = Fn20488(m, n+156, jf)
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
	qT = Fn20489(m, n+156, qS)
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
	Fn19917(m, bh, 8458638, n)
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
	q3 = Fn20651(m, bh, jm, jl, eI)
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
	rc = Fn20651(m, 0, rb, eK, eI)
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
	rk = Fn19882(m, jt, n+32, 9291519, n+jt)
	a = m.M
	rl = m.ExcPending
	if rl != 0 {
		goto a
	}
	goto fh
d5:
	rn = Fn20486(m, f, 36, a0)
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
	rs = Fn20353(m, f, 82, aD+c7, T)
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
	rv = Fn20486(m, f, 78, s)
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
	Fn20599(m, h, bW, s)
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
	ry = Fn20486(m, f, 78, s)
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
	Fn20599(m, h, bY, s)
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
	Fn20599(m, h, b0, s)
	a = m.M
	rL = m.ExcPending
	if rL != 0 {
		goto a
	}
	ah = s
	ai = a2
	goto d
eg:
	rM = Fn20354(m, f, 96, a0, dc, s)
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
	rO = Fn20353(m, f, 83, dc+c7, s)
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
	rX = Fn20353(m, f, 73, -1, U)
	a = m.M
	rY = m.ExcPending
	if rY != 0 {
		goto a
	}
	goto es
eo:
	rZ = Fn20354(m, f, 96, a0, aD, U)
	a = m.M
	r0 = m.ExcPending
	if r0 != 0 {
		goto a
	}
	goto ep
eq:
	jY = 25702520
	goto er
et:
	Fn20591(m, h, fq, j)
	a = m.M
	sh = m.ExcPending
	if sh != 0 {
		goto a
	}
	goto eu
ev:
	Fn20493(m, f, j, fq)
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
	so = Fn20353(m, f, 77, 0, bm)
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
	sv = Fn20354(m, f, 129, su, T, bT)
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
	sJ = Fn20353(m, f, 51, T, sI+2)
	a = m.M
	sK = m.ExcPending
	if sK != 0 {
		goto a
	}
fs:
	sL = Fn20486(m, f, 13, T)
	a = m.M
	sM = m.ExcPending
	if sM != 0 {
		goto a
	}
	dd = 0
	goto M
fq:
	sq = Fn20354(m, f, 96, a0, aD, T)
	a = m.M
	sr = m.ExcPending
	if sr != 0 {
		goto a
	}
	goto R
aK:
	Fn20479(m, h, jZ, T)
	a = m.M
	sx = m.ExcPending
	if sx != 0 {
		goto a
	}
	goto R
fr:
	sz = Fn20486(m, f, 52, T)
	a = m.M
	sA = m.ExcPending
	if sA != 0 {
		goto a
	}
	sB = *(*int32)(unsafe.Add(a, uint32(S)+188))
	sC = Fn20354(m, f, 129, sB, T, bT)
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
	j1 = 25702520
	goto fu
eB:
	j3 = 0
	sO = Fn20353(m, f, 77, j3, T)
	a = m.M
	sP = m.ExcPending
	if sP != 0 {
		goto a
	}
	dd = j3
	goto M
eC:
	Fn20591(m, h, T+1, j)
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
	Fn20581(m, h, j)
	a = m.M
	sY = m.ExcPending
	if sY != 0 {
		goto a
	}
	sZ = int32(*(*int16)(unsafe.Add(a, uint32(j)+34)))
	s0 = Fn20477(m, f, 7, 1, sZ+2, bm, fu, -12)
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
	Fn20594(m, h, j, fx, bm, fx, fx)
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
	tb = Fn20353(m, f, 88, bn, 1)
	a = m.M
	tc = m.ExcPending
	if tc != 0 {
		goto a
	}
	goto eK
eL:
	kc = 2
	td = int32(*(*int16)(unsafe.Add(a, uint32(j)+34)))
	Fn20592(m, h, c6, 128, 0, kc, j, c5-td-kc, bj, b1)
	a = m.M
	te = m.ExcPending
	if te != 0 {
		goto a
	}
	goto eM
eN:
	tg = Fn20353(m, f, 40, a0, c8)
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
	tm = Fn20486(m, f, 124, a0)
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
	kd = 25702520
	goto fE
eO:
	ke = 25702520
	goto eP
aX:
	Fn20412(m, q, di)
	a = m.M
	tB = m.ExcPending
	if tB != 0 {
		goto a
	}
	goto aY
aZ:
	Fn20320(m, q, dg, 1)
	a = m.M
	tC = m.ExcPending
	if tC != 0 {
		goto a
	}
	goto a0
W:
	tL = *(*int32)(unsafe.Add(a, _consts[46]))
	if tL != 0 {
		goto fF
	}
fG:
	tT = *(*int32)(unsafe.Add(a, _consts[47]))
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
	Fn19856(m, q, X)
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
	tM = *(*int32)(unsafe.Add(a, _consts[48]))
	tN = m.T0[tM].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	tO = m.ExcPending
	if tO != 0 {
		goto a
	}
	tP = 25702016
	tQ = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = tQ - tN
	tR = 25702052
	tS = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = tS - 1
	goto fG
Y:
	t0 = *(*int32)(unsafe.Add(a, uint32(q)+528))
	if t0 != 0 {
		goto fH
	}
	t2 = *(*int32)(unsafe.Add(a, _consts[46]))
	if t2 != 0 {
		goto fI
	}
fJ:
	ua = *(*int32)(unsafe.Add(a, _consts[47]))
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
	Fn19856(m, q, W)
	a = m.M
	t1 = m.ExcPending
	if t1 != 0 {
		goto a
	}
	goto j
fI:
	t3 = *(*int32)(unsafe.Add(a, _consts[48]))
	t4 = m.T0[t3].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	t5 = m.ExcPending
	if t5 != 0 {
		goto a
	}
	t6 = 25702016
	t7 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = t7 - t4
	t8 = 25702052
	t9 = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = t9 - 1
	goto fJ
}
func Fn21531(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a3, oK, b, oL, cw, cx, oM, oN, oO, oP, a4, oQ, fr, oR, aB, X int32
	var fs, oS, ft, oT, oU, oV, oW, oX, oY, oZ, o0, o1, fu, Y, fv, cy int32
	var o2, fw, fx, o3, cz, fy, o4, o5, o6, aC, o7, fz, o8, o9, fA, pa int32
	var cA, pb, pc, fB, fC, A, K, fD, fE, fF, pd, fG, fH, fI, pe, pf int32
	var cB, fJ, fK, pg, cC, cD, fL, ph, fM, cE, fN, fO, fP, fQ, pi, fR int32
	var fS, fT, pj, pk, cF, fU, fV, pl, cG, cH, fW, pm, fX, cI, fY, pn int32
	var fZ, po, aD, pp, pq, pr, ps, pt, pu, pv, a5, a6, a7, pw, px, py int32
	var a8, f0, f1, f2, a9, pz, pA, f3, pB, f4, L, f5, pC, N, f6, pD int32
	var pE, pF, f7, f8, f9, pG, cJ, ga, gb, pH, cK, gc, pI, pJ, gd, cL int32
	var cM, ge, pK, pL, pM, gf, gg, gh, gi, pN, cN, gj, pO, pP, pQ, cO int32
	var gk, cP, pR, pS, pT, ba, pU, pV, cQ, pW, pX, pY, bb, gl, gm, gn int32
	var pZ, p0, gp, p1, cR, p2, bc, p3, p4, p5, p6, gq, p7, p8, gr, p9 int32
	var qa, qb, qc, qd, qe, qf, qg, cS, qh, qi, gs, qj, cT, qk, aE, ql int32
	var gt, qm, qn, j, qo, bd, qp, cU, gu, qq, qr, cV, qs, qt, qu, qv int32
	var qw, cW, cX, qx, qy, qz, gv, cY, gw, aF, u, qA, qB, gx, qC, gy int32
	var gz, qD, qE, cZ, gA, qF, qG, c0, qH, qI, qJ, qK, qL, c1, be, c2 int32
	var qM, qN, qO, qP, qQ, qR, c3, qS, qT, qU, qV, gB, gC, qW, qX, gD int32
	var qY, qZ, q0, q1, gE, q2, q3, aG, c4, gF, q4, q5, q6, q7, Z, gG int32
	var gH, B, q8, c5, q9, ra, rb, rc, c6, gI, gJ, gK, bf, rd, re, gL int32
	var rf, gM, c7, bg, rg, gN, c8, rh, ri, gO, gP, rj, rk, rl, rm, gQ int32
	var rn, ro, rp, rq, s, rr, ah, gR, rs, gS, c9, rt, gT, ru, gU, rv int32
	var rw, rx, ry, gV, rz, rA, gW, rB, ai, rC, rD, gX, aH, rE, rF, rG int32
	var rH, rI, rJ, gY, da, rK, rL, rM, rN, rO, gZ, rP, rQ, rR, rS, rT int32
	var rU, bh, bi, rV, rW, g0, rX, rY, db, g1, g2, g3, bj, rZ, r0, aI int32
	var r1, y, r2, r3, r4, g4, aJ, r5, r6, r7, r8, r9, sa, g5, sb, sc int32
	var sd, se, sf, g6, sg, sh, si, g7, O, sj, g8, sk, sl, sm, sn, aj int32
	var g9, ha, bk, so, sp, hb, sq, hc, bl, hd, bm, P, sr, n, ss, st int32
	var he, hf, dc, bn, su, sv, sw, sx, hg, sy, hh, hi, hj, Q, sz, sA int32
	var sB, sC, ak, sD, hk, hl, aK, sE, hm, sF, sG, sH, sI, bo, sJ, sK int32
	var hn, ho, bp, sL, sM, hp, sN, hq, hr, sO, sP, sQ, sR, hs, sS, ht int32
	var hu, bq, sT, sU, hv, sV, hw, hx, sW, sX, sY, sZ, s0, s1, s2, s3 int32
	var s4, s5, s6, s7, s8, br, s9, hy, ta, tb, hz, hA, tc, td, hB, o int32
	var te, hC, hD, d, dd, aa, hE, tf, tg, th, ti, hF, hG, hH, tj, hI int32
	var hJ, hK, tk, tl, de, hL, hM, tm, df, dg, hN, tn, hO, dh, hP, di int32
	var hQ, hR, to, hS, hT, hU, tp, tq, dj, hV, hW, tr, dk, dl, hX, ts int32
	var hY, dm, hZ, dn, bs, tt, al, tu, r, tv, do, tw, h0, tx, ty, tz int32
	var h1, tA, tB, tC, tD, tE, h2, tF, tG, tH, h3, tI, tJ, tK, dp, tL int32
	var tM, h4, tN, tO, tP, h5, tQ, h6, tR, h7, h8, tS, h9, tT, tU, tV int32
	var ia, ib, ic, tW, id, ie, ig, tX, tY, dq, ih, ii, tZ, dr, ds, ij int32
	var t0, ik, dt, il, im, in, io, t1, ip, iq, ir, t2, t3, du, is, it int32
	var t4, dv, dw, iu, t5, iv, dx, iw, t6, ix, iy, t7, t8, t9, ua, ub int32
	var uc, ud, iz, iA, iB, ue, uf, ug, uh, iC, ui, iD, iE, uj, iF, uk int32
	var ul, um, z, iG, un, iH, uo, up, iI, iJ, uq, ur, us, iK, ut, uu int32
	var iL, uv, uw, ux, iM, uy, uz, iN, iO, iP, uA, iQ, iR, iS, uB, uC int32
	var dy, iT, iU, uD, dz, dA, iV, uE, iW, dB, bt, uF, iX, iY, bu, uG int32
	var uH, iZ, uI, i0, i1, uJ, uK, i2, i3, bv, uL, uM, i4, uN, i5, i6 int32
	var uO, uP, i7, i8, bw, uQ, uR, i9, uS, ja, jb, uT, uU, uV, uW, jc int32
	var jd, je, uX, jf, jg, jh, uY, uZ, dC, ji, jj, u0, dD, dE, jk, u1 int32
	var jl, dF, dG, jm, jn, bx, u2, u3, jo, u4, jp, jq, u5, u6, u7, jr int32
	var js, by, u8, u9, jt, va, ju, jv, vb, vc, vd, ve, jw, jx, bz, vf int32
	var vg, jy, vh, jz, jA, vi, jB, vj, vk, jC, jD, bA, vl, vm, jE, vn int32
	var jF, jG, vo, vp, jH, jI, bB, vq, vr, jJ, vs, jK, bC, jL, bD, R int32
	var vt, p, vu, vv, jM, jN, dH, bE, vw, vx, vy, vz, jO, vA, jP, jQ int32
	var jR, I, vB, dI, jS, vC, vD, jT, vE, vF, vG, dJ, vH, vI, vJ, vK int32
	var vL, vM, vN, vO, vP, vQ, jU, jV, bF, vR, vS, jW, vT, jX, jY, jZ int32
	var vU, vV, vW, vX, dK, j0, j1, dL, vY, dM, dN, j2, aL, vZ, j3, v0 int32
	var v1, v2, v3, k, j4, v4, j5, v5, aM, v6, v7, v8, dO, v9, wa, wb int32
	var wc, wd, we, bG, dP, dQ, j6, j7, bH, wf, wg, j8, wh, j9, ka, wi int32
	var wj, wk, dR, wl, wm, kb, wn, bI, aN, kc, kd, wo, ke, kf, kg, wp int32
	var wq, dS, kh, ki, wr, dT, dU, kj, ws, kk, dV, kl, km, kn, bJ, wt int32
	var wu, ko, wv, kp, kq, ww, wx, wy, wz, kr, ks, kt, ku, wA, kv, kw int32
	var kx, wB, wC, dW, ky, kz, wD, dX, dY, kA, wE, kB, dZ, kC, am, kD int32
	var d0, C, wF, kE, wG, wH, i, wI, kF, g, aO, wJ, d1, bK, bL, wK int32
	var d2, wL, kG, aP, wM, bM, kH, kI, kJ, bN, bO, d3, d4, kK, wN, wO int32
	var kL, kM, wP, d5, kN, kO, wQ, wR, wS, wT, kP, wU, kQ, d6, d7, kR int32
	var wV, wW, wX, kS, kT, kU, kV, wY, d8, wZ, w0, bP, d9, kW, ea, kX int32
	var w1, w2, kY, eb, S, ab, kZ, k0, an, k1, T, ec, ao, bQ, ed, ee int32
	var ef, k2, w3, w4, w5, k3, eg, eh, bR, k4, bS, bT, bU, w6, w7, w8 int32
	var k5, bV, w9, xa, k6, k7, bW, k8, ei, ej, k9, xb, xc, xd, la, lb int32
	var lc, ld, xe, ek, bX, ap, xf, aQ, le, lf, lg, el, aq, em, aR, lh int32
	var en, li, lj, bY, bZ, lk, ll, xg, lm, xh, v, ln, b0, eo, lo, xi int32
	var lp, xj, ac, xk, lq, xl, xm, J, lr, ad, xn, aS, xo, ls, ep, eq int32
	var xp, lt, xq, xr, er, lu, lv, w, lw, b1, es, lx, xs, ly, xt, lz int32
	var xu, xv, xw, xx, ar, xy, lA, et, D, b2, eu, lB, lC, xz, lD, xA int32
	var ev, ew, xB, xC, lE, b3, ex, xD, lF, xE, xF, lG, lH, xG, lI, ey int32
	var lJ, lK, lL, lM, as, at, au, xH, ez, eA, eB, xI, av, eC, ae, lN int32
	var xJ, lO, xK, xL, aw, b4, xM, xN, lP, xO, l, xP, xQ, lQ, b5, xR int32
	var eD, xS, xT, eE, lR, lS, lT, b6, xU, xV, lU, xW, lV, lW, xX, xY int32
	var xZ, x0, x1, lX, lY, x2, x3, x4, x5, x6, aT, eF, lZ, x7, c, x8 int32
	var l2, x9, ya, yb, yc, eG, eH, l3, eI, b7, eJ, eK, eL, yd, aU, l4 int32
	var l5, l6, l7, ye, l8, l9, ma, mb, yf, mc, md, me, yg, mf, yh, yi int32
	var yj, eM, eN, yk, aV, mg, mh, mi, mj, yl, mk, ml, mm, mn, ym, mo int32
	var eO, eP, yn, aW, mp, mq, mr, ms, yo, ax, mt, yp, b8, eQ, mu, mv int32
	var mw, mx, yq, b9, my, mz, yr, mA, ay, mB, ys, ca, eR, mC, mD, mE int32
	var mF, yt, cb, mG, mH, yu, mI, mJ, mK, yv, yw, yx, mL, mM, mN, mO int32
	var mP, yy, yz, yA, mQ, yB, mR, mS, mT, mU, yC, yD, yE, mV, yF, mW int32
	var mX, mY, yG, yH, yI, mZ, m0, m1, m2, yJ, yK, yL, m3, m4, m5, m6 int32
	var yM, yN, yO, m7, m8, m9, na, yP, yQ, yR, nb, nc, nd, ne, yS, yT int32
	var yU, nf, yV, yW, yX, yY, ng, yZ, y0, nh, y1, y2, y3, y4, y5, eS int32
	var ni, nj, eT, y6, y7, az, nk, y8, y9, za, zb, cc, nl, zc, zd, ze int32
	var zf, zg, zh, zi, zj, nm, nn, cd, zk, zl, no, zm, np, nq, nr, zn int32
	var ns, nt, eU, zo, nu, zp, nv, nw, nx, ce, zq, zr, ny, zs, nz, nA int32
	var nB, zt, zu, nC, nD, cf, zv, zw, nE, zx, nF, cg, zy, nG, aX, zz int32
	var nH, zA, zB, zC, nI, zD, zE, zF, zG, zH, zI, zJ, zK, zL, nJ, ch int32
	var U, zM, q, zN, zO, nK, nL, eV, ci, zP, zQ, zR, zS, nM, zT, nN int32
	var nO, nP, V, zU, zV, zW, zX, nQ, zY, zZ, nR, z0, z1, z2, eW, nS int32
	var z3, z4, nT, nU, aY, cj, eX, nV, eY, eZ, e0, e1, nW, z5, z6, z7 int32
	var nX, e2, e3, ck, nY, e4, e5, e6, z8, z9, Aa, cl, nZ, Ab, Ac, E int32
	var n0, Ad, Ae, Af, n1, Ag, Ah, e7, Ai, n2, Aj, n3, n4, Ak, Al, Am int32
	var n5, cm, n6, n7, An, Ao, e8, e9, n8, Ap, Aq, n9, oa, ob, Ar, As int32
	var oc, At, od, aZ, a0, cn, fa, oe, fb, fc, fd, fe, of, Au, Av, Aw int32
	var og, ff, fg, co, oh, fh, fi, fj, Ax, Ay, Az, cp, oi, AA, AB, F int32
	var oj, AC, AD, AE, ok, AF, AG, cq, AH, ol, AI, cr, om, AJ, AK, h int32
	var on, oo, AL, op, AM, aA, oq, AN, cs, af, ag, fk, AO, AP, or, AQ int32
	var AR, AS, AT, os, AU, ot, ou, AV, AW, ct, fl, ov, AX, AY, AZ, A0 int32
	var cu, fm, A1, ow, ox, A2, A3, a1, fn, A4, oy, A5, oz, G, oA, A6 int32
	var e, f, A7, x, t, A8 int32
	var oB, A9, Ba, W, Bb, Bc, a2, oC, Bd, Be, Bf, Bg, oD, oE, oF, fo int64
	var Bh, cv, Bi, oG, Bj, fp, oH, Bk, Bl, Bm, Bn, Bo, Bp, H, oI, Bq int64
	var fq, oJ, Br int64
	_, _, _, _, _, _ = rk, rp, te, x3, Ag, AF
	a3 = 0
	oK = m.G0
	b = oK - 464
	m.G0 = b
	oL = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(oL)
	cw = b + 428
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = 1048576
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = a3
	*(*int64)(unsafe.Add(a, uint32(cw))) = 0
	cx = l0 + 1560
	oM = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	if oM != 0 {
		goto bp
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = 0
	oP = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = oP & -4194305
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+440)))
	if oQ&8 != 0 {
		goto s
	}
	fr = 8421995
	oR = m.G0
	aB = oR - 16
	m.G0 = aB
	X = *(*int32)(unsafe.Add(a, uint32(a4)+192))
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = fs
	if l0 == fs {
		goto t
	}
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if oS&8 == 0 {
		goto t
	}
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if ft != 0 {
		goto br
	}
	if X != 0 {
		goto aq
	}
	Y = a3
ar:
	m.G0 = aB + 16
	if Y == 0 {
		aC = fr
		goto n
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if fv == 104 {
		goto bs
	}
	cz = 104 - fv
as:
	if cz != 0 {
		aC = fr
		goto n
	}
	fy = 9194729
	o4 = Fn21321(m, l0, a4)
	a = m.M
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	if o4 == 20 {
		aC = fy
		goto n
	}
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+440)))
	if o6&2 == 0 {
		aC = fy
		goto n
	}
	x = 1
	t = b
e:
	Fn21905(m, t+428)
	a = m.M
	A8 = m.ExcPending
	if A8 != 0 {
		goto a
	}
	m.G0 = t + 464
	return x
bp:
	oN = *(*int32)(unsafe.Add(a, uint32(cx)))
	oO = 0
	*(*uint8)(unsafe.Add(a, uint32(oN))) = uint8(oO)
	goto bq
s:
	fA = Fn21498(m, l0)
	a = m.M
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	if fA != 0 {
		e = fA
		f = b
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = cA & -3670017
	pb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	pc = *(*int32)(unsafe.Add(a, uint32(pb)+36))
	oB = *(*int64)(unsafe.Add(a, uint32(pc)+8))
	if oB&3221225472 != 0 {
		A = 0
		goto at
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2075)))
	if oB&7 == 0 {
		A = fB
		goto at
	}
	if cA&65536 != 0 {
		goto bt
	}
	fC = fB
bu:
	A = fC
at:
	if cA&262144 != 0 {
		goto au
	}
	K = l0 + 780
	fD = 28
	fE = 0
	fF = *(*int32)(unsafe.Add(a, uint32(K)))
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(K)+62)))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(pd)+uint32(_consts[56]))))
	fH = fG & fD
	fI = *(*int32)(unsafe.Add(a, uint32(fF+fH<<2)))
	if fI == fE {
		goto bv
	}
	pe = *(*int32)(unsafe.Add(a, uint32(K)+4))
	pf = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cB = fH
	fJ = fI
	fK = fE
bw:
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(cB+pe))))
	if pg == fD {
		cE = fJ
		goto av
	}
	cC = 0
	cD = (cB + 1) & fG
	fL = *(*int32)(unsafe.Add(a, uint32(fF+cD<<2)))
	if fL == cC {
		cE = cC
		goto av
	}
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(cD+pf))))
	fM = fK + 1
	if uint32(fM&255) <= uint32(ph) {
		cB = cD
		fJ = fL
		fK = fM
		goto bw
	}
	cE = cC
av:
	fN = cE
bx:
	if fN == 0 {
		goto au
	}
	fO = 28
	fP = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(K)))
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(K)+62)))
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(pi)+uint32(_consts[56]))))
	fS = fR & fO
	fT = *(*int32)(unsafe.Add(a, uint32(fQ+fS<<2)))
	if fT == fP {
		goto by
	}
	pj = *(*int32)(unsafe.Add(a, uint32(K)+4))
	pk = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cF = fS
	fU = fT
	fV = fP
bz:
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(cF+pj))))
	if pl == fO {
		cI = fU
		goto aw
	}
	cG = 0
	cH = (cF + 1) & fR
	fW = *(*int32)(unsafe.Add(a, uint32(fQ+cH<<2)))
	if fW == cG {
		cI = cG
		goto aw
	}
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(cH+pk))))
	fX = fV + 1
	if uint32(fX&255) <= uint32(pm) {
		cF = cH
		fU = fW
		fV = fX
		goto bz
	}
	cI = cG
aw:
	fY = cI
bA:
	aD = fY
I:
	pp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	pq = *(*int32)(unsafe.Add(a, uint32(l0)+2060))
	pr = *(*int32)(unsafe.Add(a, _consts[57]))
	m.T0[pr].(func(*base.Module, int32))(m, pq)
	a = m.M
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2060)) = 0
	pt = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	pu = *(*int32)(unsafe.Add(a, _consts[57]))
	m.T0[pu].(func(*base.Module, int32))(m, pt)
	a = m.M
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+1536))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+1540))
	if a6 == a7 {
		goto bB
	}
	if a6 == 0 {
		a8 = a5
		goto J
	}
	if a7 == 0 {
		a8 = a5
		goto J
	}
	pw = *(*int32)(unsafe.Add(a, uint32(a6)))
	px = *(*int32)(unsafe.Add(a, uint32(a7)))
	if pw != px {
		a8 = a5
		goto J
	}
	py = Fn21690(m, a6, a7)
	a = m.M
	a8 = py
J:
	f0 = a8
bC:
	if f0 == 0 {
		goto ax
	}
	f1 = 4
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if f2 != 0 {
		goto bD
	}
bE:
	L = 0
bF:
	if L == 0 {
		goto ax
	}
	f5 = Fn21532(m, L, b+448)
	a = m.M
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	if f5 != 0 {
		x = f5
		t = b
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+448))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if f6 != 91 {
		goto bG
	}
	pF = Fn27955(m, N)
	a = m.M
	f7 = pF - 1
	if f7 != 0 {
		goto bH
	}
bI:
	f8 = 93
	f9 = Fn27947(m, N, f8)
	a = m.M
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(f9))))
	if pG == f8 {
		goto bJ
	}
	cJ = 0
bK:
	if cJ != 0 {
		gc = cJ
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = N
bL:
	pJ = 9156798
	if L == 0 {
		goto bM
	}
	gd = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if gd != 0 {
		goto bN
	}
	gi = L
bO:
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	cN = base.B2i32(pN == 0)
aA:
	if cN != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = L + 5
	gj = Fn21620(m, 8560461, b+400)
	a = m.M
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2060)) = gj
	if gj != 0 {
		goto K
	}
	x = 27
	t = b
	goto e
L:
	oX = *(*int32)(unsafe.Add(a, uint32(X)))
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+52))
	oZ = m.T0[oY].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, X, l0, 15, 0, aB+12)
	a = m.M
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if oZ != 0 {
		goto bP
	}
	fu = o1
bQ:
	Y = fu
	goto ar
aq:
	oU = *(*int32)(unsafe.Add(a, uint32(X)))
	oV = *(*int32)(unsafe.Add(a, uint32(oU)+8))
	if oV <= 0 {
		goto L
	}
	Fn21452(m, l0, X, 9068681, 0)
	a = m.M
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	goto L
t:
	if X == 0 {
		Y = a3
		goto ar
	}
	goto L
br:
	if X == 0 {
		goto t
	}
	oT = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	if oT <= 0 {
		goto t
	}
	goto aq
a:
	return 0
bP:
	fu = 0
	goto bQ
n:
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if o7&8 == 0 {
		goto s
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if fz != 0 {
		goto bR
	}
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = aC
	Fn21450(m, l0, 8567147, b+416)
	a = m.M
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	goto s
bT:
	fx = 50
	if cy != fx {
		cz = fx - cy
		goto as
	}
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+2)))
	cz = o3
	goto as
bs:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	if cy != 51 {
		goto bT
	}
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+2)))
	if o2 != 0 {
		goto bU
	}
	fw = 9187229
bV:
	aC = fw
	goto n
bU:
	fw = 8421995
	goto bV
bR:
	o8 = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	if o8 <= 0 {
		goto s
	}
	goto bS
c:
	if e != 100 {
		x = e
		t = f
		goto e
	}
	Fn21447(m, l0, 8843335, 0)
	a = m.M
	A7 = m.ExcPending
	if A7 != 0 {
		goto a
	}
	x = 100
	t = f
	goto e
bt:
	fC = 4
	goto bu
au:
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if pn&1 != 0 {
		aD = 9125114
		goto I
	}
	fZ = (A - 1) & 255
	if 4 < uint32(fZ) {
		aD = 9028331
		goto I
	}
	po = *(*int32)(unsafe.Add(a, uint32(fZ<<2)+uint32(_consts[59])))
	aD = po
	goto I
bv:
	fN = 0
	goto bx
by:
	fY = 0
	goto bA
K:
	p6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gq = A & 255
	p7 = *(*int32)(unsafe.Add(a, uint32(l0)+1912))
	p8 = *(*int32)(unsafe.Add(a, uint32(l0)+1916))
	gr = Fn21522(m, l0, p6, aD, gq, p7, p8, 0)
	a = m.M
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	if gr != 0 {
		e = gr
		f = b
		goto c
	}
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if qa&2 != 0 {
		goto u
	}
	W = *(*int64)(unsafe.Add(a, uint32(l0)+1888))
	switch A&255 - 1 {
	case 0:
		goto bW
	case 1:
		goto bX
	case 2:
		goto bY
	case 3:
		goto bZ
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+1888)) = 0
u:
	sB = Fn21836(m, l0)
	a = m.M
	sC = m.ExcPending
	if sC != 0 {
		goto a
	}
	ak = sB
v:
	if ak != 0 {
		e = ak
		f = b
		goto c
	}
	switch A&255 - 1 {
	case 0, 3:
		goto b0
	default:
	}
w:
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2077)))
	if sK&2 == 0 {
		goto o
	}
	switch A & 255 {
	case 0, 5:
		goto b1
	case 1, 4:
		goto aB
	default:
	}
o:
	s9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hy = Fn21321(m, l0, s9)
	a = m.M
	ta = m.ExcPending
	if ta != 0 {
		goto a
	}
	if hy != 0 {
		o = hy
		goto x
	}
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2064)))
	if tb == 10 {
		goto y
	}
	hz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if hz != 0 {
		goto b2
	}
	td = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2068)))
	if td&8 != 0 {
		goto y
	}
	o = 11
x:
	te = base.B2i32(19 < uint32(o))
	if 19 < uint32(o) {
		goto b3
	}
	hC = -32768
b4:
	hD = l0 + 1932
	d = l0 + 780
	dd = 0
b5:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch dd - 1 {
	case 0:
		goto b6
	case 1:
		goto b7
	case 2:
		goto b8
	case 3:
		goto b9
	case 4:
		goto ca
	case 5:
		goto cb
	case 6:
		goto cc
	case 7:
		goto cd
	case 8:
		goto ce
	case 9:
		goto cf
	case 10:
		goto cg
	case 11:
		goto ch
	case 12:
		goto ci
	case 13:
		goto cj
	case 14:
		goto ck
	case 15:
		goto cl
	case 16:
		goto cm
	case 17:
		goto cn
	case 18:
		goto co
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD
	hE = Fn22104(m, b+428, 9291219, b+48)
	a = m.M
	tf = m.ExcPending
	if tf != 0 {
		goto a
	}
	if hE != 0 {
		e = hE
		f = b
		goto c
	}
	tg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	th = *(*int32)(unsafe.Add(a, uint32(l0)+1916))
	ti = *(*int32)(unsafe.Add(a, uint32(l0)+1912))
	hF = 53
	hG = 0
	hH = *(*int32)(unsafe.Add(a, uint32(d)))
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+62)))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(tj)+uint32(_consts[56]))))
	hJ = hI & hF
	hK = *(*int32)(unsafe.Add(a, uint32(hH+hJ<<2)))
	if hK == hG {
		goto cp
	}
	tk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	tl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	de = hJ
	hL = hK
	hM = hG
cq:
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(de+tk))))
	if tm == hF {
		dh = hL
		goto aC
	}
	df = 0
	dg = (de + 1) & hI
	hN = *(*int32)(unsafe.Add(a, uint32(hH+dg<<2)))
	if hN == df {
		dh = df
		goto aC
	}
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(dg+tl))))
	hO = hM + 1
	if uint32(hO&255) <= uint32(tn) {
		de = dg
		hL = hN
		hM = hO
		goto cq
	}
	dh = df
aC:
	hP = dh
cr:
	if hP != 0 {
		goto cs
	}
	dn = th
	bs = ti
ct:
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(tg)+440)))
	if tt&2 != 0 {
		goto cu
	}
	iF = Fn22103(m, b+428, bs)
	a = m.M
	uk = m.ExcPending
	if uk != 0 {
		goto a
	}
	if iF != 0 {
		e = iF
		f = b
		goto c
	}
	if dn == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dn
	ul = Fn22104(m, b+428, 8559828, b+16)
	a = m.M
	um = m.ExcPending
	if um != 0 {
		goto a
	}
	z = ul
h:
	if z != 0 {
		e = z
		f = b
		goto c
	}
p:
	iG = (o - 11) & 255
	if uint32(iG) <= 19 {
		goto cv
	}
	iH = 9210684
cw:
	*(*int32)(unsafe.Add(a, uint32(b))) = iH
	uo = Fn22104(m, b+428, 9349609, b)
	a = m.M
	up = m.ExcPending
	if up != 0 {
		goto a
	}
	h = uo
d:
	if h != 0 {
		e = h
		f = b
		goto c
	}
b:
	on = dd + 1
	if on != 20 {
		dd = on
		goto b5
	}
	oo = 0
	Fn21896(m, l0, oo, oo, -1)
	a = m.M
	AL = m.ExcPending
	if AL != 0 {
		goto a
	}
	op = b + 428
	AM = m.G0
	aA = AM - 16
	m.G0 = aA
	oq = 2
	if l0 == 0 {
		G = oq
		goto i
	}
	AN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if AN == 0 {
		G = oq
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(o)
	cs = *(*int32)(unsafe.Add(a, uint32(op)))
	af = *(*int32)(unsafe.Add(a, uint32(op)+4))
	ag = l0 + 212
	fk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if fk == 0 {
		goto cx
	}
	AO = *(*int32)(unsafe.Add(a, uint32(fk)+8))
	AP = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	or = base.B2i32(uint32(AP) <= uint32(AO))
cy:
	if or == 0 {
		goto aD
	}
	Br = Fn21837(m, l0)
	a = m.M
	AQ = m.ExcPending
	if AQ != 0 {
		goto a
	}
	if Br != 0 {
		goto aD
	}
	AR = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if uint32(AR) < uint32(af) {
		ct = af
		fl = cs
		goto M
	}
	AS = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	AT = AS | 32
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(AT)
	os = Fn21781(m, l0, cs, af, af, aA+4)
	a = m.M
	AU = m.ExcPending
	if AU != 0 {
		goto a
	}
	if os != 0 {
		G = os
		goto i
	}
	ot = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	ou = af - ot
	if ou != 0 {
		goto cz
	}
	AV = Fn21782(m, l0)
	a = m.M
	AW = m.ExcPending
	if AW != 0 {
		goto a
	}
	G = AV
i:
	m.G0 = aA + 16
	if uint32(o) < 20 {
		e = G
		f = b
		goto c
	}
	oA = int32(*(*int16)(unsafe.Add(a, uint32(l0)+277)))
	if 0 <= oA {
		e = G
		f = b
		goto c
	}
	A6 = oA & 32767
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(A6)
	e = G
	f = b
	goto c
ax:
	pP = *(*int32)(unsafe.Add(a, uint32(l0)+1540))
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(pP)+22)))
	cO = b + 448
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = 1048576
	*(*int32)(unsafe.Add(a, uint32(cO)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(cO))) = 0
	gk = pQ & 4
	cP = Fn22102(m, b+448, 9295422, 6)
	a = m.M
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	if cP != 0 {
		ba = cP
		goto aE
	}
	if gk == 0 {
		ba = cP
		goto aE
	}
	pS = Fn22102(m, b+448, 9006304, 1)
	a = m.M
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
	ba = pS
aE:
	if ba != 0 {
		cR = ba
		goto aF
	}
	pU = *(*int32)(unsafe.Add(a, uint32(l0)+1540))
	pV = *(*int32)(unsafe.Add(a, uint32(pU)+4))
	cQ = Fn22103(m, b+448, pV)
	a = m.M
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	if cQ != 0 {
		bb = cQ
		goto aG
	}
	if gk == 0 {
		bb = cQ
		goto aG
	}
	pX = Fn22102(m, b+448, 9006167, 1)
	a = m.M
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	bb = pX
aG:
	if bb != 0 {
		cR = bb
		goto aF
	}
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+1540))
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(gl)+20)))
	gn = *(*int32)(unsafe.Add(a, uint32(gl)))
	pZ = int32(*(*uint16)(unsafe.Add(a, uint32(gn)+28)))
	if gm == pZ {
		goto cA
	}
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = gm
	gp = Fn22104(m, b+448, 8431160, b+384)
	a = m.M
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	if gp == 0 {
		goto aH
	}
	cR = gp
aF:
	*(*int32)(unsafe.Add(a, uint32(l0)+2060)) = 0
	Fn21905(m, b+448)
	a = m.M
	p2 = m.ExcPending
	if p2 != 0 {
		goto a
	}
	e = cR
	f = b
	goto c
bB:
	f0 = 1
	goto bC
bD:
	a9 = f2
cC:
	pz = *(*int32)(unsafe.Add(a, uint32(a9)))
	pA = Fn21887(m, pz, 8439367, f1)
	a = m.M
	if pA != 0 {
		goto cD
	}
cE:
	f4 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if f4 != 0 {
		a9 = f4
		goto cC
	}
	goto bE
cD:
	f3 = *(*int32)(unsafe.Add(a, uint32(a9)))
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(f3+f1))))
	if pB&254 == 58 {
		L = f3
		goto bF
	}
	goto cE
ay:
	pI = 0
	*(*uint8)(unsafe.Add(a, uint32(gc))) = uint8(pI)
	goto az
cF:
	ga = 58
	gb = Fn27947(m, N, ga)
	a = m.M
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(gb))))
	if pH == ga {
		goto cG
	}
	cK = 0
cH:
	if cK == 0 {
		goto az
	}
	gc = cK
	goto ay
bG:
	if f6 != 0 {
		goto cF
	}
	pD = *(*int32)(unsafe.Add(a, _consts[57]))
	m.T0[pD].(func(*base.Module, int32))(m, N)
	a = m.M
	pE = m.ExcPending
	if pE != 0 {
		goto a
	}
	goto bL
bH:
	base.MemoryCopy(m, N, N+1, f7)
	goto bI
bJ:
	cJ = f9
	goto bK
cG:
	cK = gb
	goto cH
bM:
	cN = base.B2i32(pJ|L == 0)
	goto aA
bN:
	cL = 9156799
	cM = L
	ge = gd
cI:
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(ge)+uint32(_consts[60]))))
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(pL)+uint32(_consts[60]))))
	if pK != pM {
		goto cJ
	}
	gf = 1
	gg = cM + gf
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	if gh != 0 {
		cL = cL + gf
		cM = gg
		ge = gh
		goto cI
	}
	gi = gg
	goto bO
cJ:
	cN = 0
	goto aA
aH:
	bc = b + 448
	p3 = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	*(*int32)(unsafe.Add(a, uint32(b+444))) = p3
	p4 = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	*(*int64)(unsafe.Add(a, uint32(bc)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2060)) = p4
	Fn21905(m, b+448)
	a = m.M
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	goto K
cA:
	A9 = *(*int64)(unsafe.Add(a, uint32(gn)+16))
	p0 = *(*int32)(unsafe.Add(a, uint32(pp)+36))
	Ba = *(*int64)(unsafe.Add(a, uint32(p0)+16))
	if A9 == Ba {
		goto aH
	}
	goto cB
bW:
	if W == 0 {
		goto u
	}
	rY = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if rY != 0 {
		goto cK
	}
	g9 = 17
	ha = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if ha != 0 {
		goto cL
	}
cM:
	bl = 0
cN:
	if bl != 0 {
		goto cO
	}
	oF = W
cP:
	sz = Fn21832(m, l0, oF)
	a = m.M
	sA = m.ExcPending
	if sA != 0 {
		goto a
	}
	ak = sz
	goto v
aI:
	if gI != 0 {
		goto cQ
	}
	rV = Fn21836(m, l0)
	a = m.M
	rW = m.ExcPending
	if rW != 0 {
		goto a
	}
	g0 = rV
cR:
	Bf = Fn21837(m, l0)
	a = m.M
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+1888)) = Bf
	ak = g0
	goto v
aJ:
	*(*int32)(unsafe.Add(a, uint32(l0)+1948)) = c6
	gI = c6
	goto aI
bX:
	qe = *(*int32)(unsafe.Add(a, uint32(l0)+1952))
	if qe != 0 {
		goto cS
	}
	qg = *(*int32)(unsafe.Add(a, _consts[61]))
	cS = m.T0[qg].(func(*base.Module, int32, int32) int32)(m, 1, 368)
	a = m.M
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1952)) = cS
	if cS == 0 {
		goto cT
	}
	Fn21571(m, cS)
	a = m.M
	qi = m.ExcPending
	if qi != 0 {
		goto a
	}
	gs = *(*int32)(unsafe.Add(a, uint32(l0)+492))
	qj = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+1952))
	Fn21571(m, cT)
	a = m.M
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	if gs != 0 {
		goto cU
	}
cV:
	c5 = 0
cW:
	if c5 != 0 {
		goto cX
	}
	rc = *(*int32)(unsafe.Add(a, uint32(l0)+1952))
	c6 = rc
	goto aJ
bY:
	qd = *(*int32)(unsafe.Add(a, uint32(l0)+496))
	c6 = qd
	goto aJ
bZ:
	if W == 0 {
		goto u
	}
	qb = Fn21832(m, l0, W)
	a = m.M
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
	ak = qb
	goto v
cS:
	qf = *(*int32)(unsafe.Add(a, uint32(l0)+1948))
	gI = qf
	goto aI
cT:
	x = 27
	t = b
	goto e
f:
	Fn21571(m, cT)
	a = m.M
	q8 = m.ExcPending
	if q8 != 0 {
		goto a
	}
	c5 = B
	goto cW
z:
	B = 27
	goto f
cU:
	aE = Fn21586(m, l0)
	a = m.M
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	if aE == 0 {
		goto z
	}
	gt = Fn21587(m, cT, aE)
	a = m.M
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	if gt != 0 {
		B = gt
		goto f
	}
	qn = *(*int32)(unsafe.Add(a, _consts[62]))
	j = gs
cY:
	qo = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if qo != 0 {
		goto cZ
	}
	gw = aE
c0:
	aF = j
c1:
	u = Fn21588(m, gw)
	a = m.M
	qA = m.ExcPending
	if qA != 0 {
		goto a
	}
	if u == 0 {
		goto c2
	}
	qB = *(*int32)(unsafe.Add(a, uint32(aF)+32))
	gx = Fn21589(m, u, qB)
	a = m.M
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	if gx != 0 {
		B = gx
		goto f
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aF)+28))
	if gy != 0 {
		goto c3
	}
c4:
	qE = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if qE == 0 {
		goto c5
	}
c6:
	be = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if be&128 == 0 {
		goto c7
	}
	Bc = *(*int64)(unsafe.Add(a, uint32(j)+56))
	a2 = Bc
c8:
	if be&3 != 0 {
		goto c9
	}
	if be&16 != 0 {
		goto da
	}
	if be&64 != 0 {
		goto db
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if a2 == 0 {
		goto dc
	}
	gE = base.I32_wrap_i64(a2)
dd:
	q2 = Fn21576(m, u, q1, gE)
	a = m.M
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	aG = q2
N:
	if aG != 0 {
		B = aG
		goto f
	}
de:
	c4 = 0
	gF = *(*int32)(unsafe.Add(a, uint32(j)+44))
	if gF == c4 {
		Z = c4
		goto O
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if q4 == 0 {
		goto df
	}
dg:
	q6 = Fn21592(m, u, gF)
	a = m.M
	q7 = m.ExcPending
	if q7 != 0 {
		goto a
	}
	Z = q6
O:
	if Z == 0 {
		goto dh
	}
di:
	if Z == 0 {
		goto dj
	}
dk:
	if Z != 0 {
		B = Z
		goto f
	}
	goto cV
cZ:
	bd = Fn21588(m, aE)
	a = m.M
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	if bd != 0 {
		goto dl
	}
	gv = aE
	cY = 27
dm:
	if cY != 0 {
		B = cY
		goto f
	}
	gw = gv
	goto c0
dl:
	cU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if cU != 0 {
		goto dn
	}
do:
	qq = Fn21591(m, bd, cU)
	a = m.M
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	cW = qq
dp:
	if cW != 0 {
		B = cW
		goto f
	}
	cX = Fn21586(m, l0)
	a = m.M
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	if cX == 0 {
		goto z
	}
	qy = Fn21587(m, bd, cX)
	a = m.M
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	gv = cX
	cY = qy
	goto dm
dq:
	cV = Fn22113(m, cU, gu)
	a = m.M
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	if cV == 0 {
		goto z
	}
	qt = Fn21591(m, bd, cV)
	a = m.M
	qu = m.ExcPending
	if qu != 0 {
		goto a
	}
	qv = *(*int32)(unsafe.Add(a, _consts[57]))
	m.T0[qv].(func(*base.Module, int32))(m, cV)
	a = m.M
	qw = m.ExcPending
	if qw != 0 {
		goto a
	}
	cW = qt
	goto dp
dn:
	gu = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if gu != 0 {
		goto dq
	}
	goto do
c2:
	Z = 27
	goto O
c3:
	gz = Fn21590(m, u, gy)
	a = m.M
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	if gz != 0 {
		B = gz
		goto f
	}
	goto c4
c5:
	cZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if cZ != 0 {
		goto dr
	}
ds:
	qF = Fn21591(m, u, cZ)
	a = m.M
	qG = m.ExcPending
	if qG != 0 {
		goto a
	}
	c1 = qF
dt:
	if c1 != 0 {
		B = c1
		goto f
	}
	goto c6
du:
	c0 = Fn22113(m, cZ, gA)
	a = m.M
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	if c0 == 0 {
		goto z
	}
	qI = Fn21591(m, u, c0)
	a = m.M
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	qK = *(*int32)(unsafe.Add(a, _consts[57]))
	m.T0[qK].(func(*base.Module, int32))(m, c0)
	a = m.M
	qL = m.ExcPending
	if qL != 0 {
		goto a
	}
	c1 = qI
	goto dt
dr:
	gA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if gA != 0 {
		goto du
	}
	goto ds
c7:
	Bb = int64(*(*int32)(unsafe.Add(a, uint32(j)+16)))
	a2 = Bb
	goto c8
c9:
	c2 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	qM = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if qM != 45 {
		goto aK
	}
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+1)))
	if qN != 0 {
		goto aK
	}
	qO = Fn21585(m, u, -1, 14623, 14624, 0, qn)
	a = m.M
	qP = m.ExcPending
	if qP != 0 {
		goto a
	}
	c3 = qO
dv:
	if c3 != 0 {
		B = c3
		goto f
	}
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(j)+40)))
	if qS&2 == 0 {
		goto de
	}
	qT = Fn21592(m, u, 0)
	a = m.M
	qU = m.ExcPending
	if qU != 0 {
		goto a
	}
	aG = qT
	goto N
aK:
	qQ = Fn21577(m, u, c2)
	a = m.M
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	c3 = qQ
	goto dv
da:
	qV = *(*int32)(unsafe.Add(a, uint32(j)+20))
	gB = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if gB != 0 {
		goto dw
	}
	gC = -1
dx:
	qW = Fn21576(m, u, qV, gC)
	a = m.M
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	aG = qW
	goto N
dw:
	gC = gB
	goto dx
db:
	if a2 == 0 {
		goto dy
	}
	oC = a2
dz:
	gD = 0
	qY = *(*int32)(unsafe.Add(a, uint32(j)+48))
	qZ = Fn21585(m, u, oC, qj, gD, gD, qY)
	a = m.M
	q0 = m.ExcPending
	if q0 != 0 {
		goto a
	}
	aG = qZ
	goto N
dy:
	oC = -1
	goto dz
dc:
	gE = -1
	goto dd
df:
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+40)))
	if q5&81 == 0 {
		Z = c4
		goto O
	}
	goto dg
dh:
	gG = *(*int32)(unsafe.Add(a, uint32(aF)+36))
	if gG != 0 {
		aF = gG
		goto c1
	}
	goto di
dj:
	gH = *(*int32)(unsafe.Add(a, uint32(j)))
	if gH != 0 {
		j = gH
		goto cY
	}
	goto dk
cX:
	q9 = *(*int32)(unsafe.Add(a, uint32(l0)+1952))
	ra = *(*int32)(unsafe.Add(a, _consts[57]))
	m.T0[ra].(func(*base.Module, int32))(m, q9)
	a = m.M
	rb = m.ExcPending
	if rb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1952)) = 0
	e = c5
	f = b
	goto c
cQ:
	gJ = 12
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if gK != 0 {
		goto dA
	}
dB:
	c7 = 0
dC:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+1948))
	rg = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = rg | 2
	if c7 != 0 {
		goto dD
	}
	ri = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if ri == 4 {
		goto dE
	}
	gO = 0
dF:
	gP = gO
dG:
	rj = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	rk = Fn21589(m, bg, rj)
	a = m.M
	rl = m.ExcPending
	if rl != 0 {
		goto a
	}
	rm = *(*int32)(unsafe.Add(a, uint32(l0)+1948))
	gQ = Fn21599(m, l0, rm, gP, 0, 1)
	a = m.M
	rn = m.ExcPending
	if rn != 0 {
		goto a
	}
	if gQ != 0 {
		e = gQ
		f = b
		goto c
	}
	ro = *(*int32)(unsafe.Add(a, uint32(l0)+1948))
	rp = Fn21589(m, ro, 0)
	a = m.M
	rq = m.ExcPending
	if rq != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+1948))
	rr = m.G0
	ah = rr - 16
	m.G0 = ah
	gR = Fn21830(m, ah+12, l0, 23803072, 4)
	a = m.M
	rs = m.ExcPending
	if rs != 0 {
		goto a
	}
	if gR != 0 {
		bi = gR
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(s)+100)) = 0
	*(*int64)(unsafe.Add(a, uint32(s)+92)) = 0
	gS = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(gS)+8))
	*(*int32)(unsafe.Add(a, uint32(c9)+16)) = s
	rt = *(*int32)(unsafe.Add(a, uint32(s)+12))
	gT = rt << 1 & 4
	ru = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if uint32(gT) < uint32(ru) {
		goto dH
	}
	gW = s
dI:
	*(*int32)(unsafe.Add(a, uint32(s)+360)) = 1
	*(*int64)(unsafe.Add(a, uint32(s)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+72)) = gT
	Bd = Fn21602(m, gW)
	a = m.M
	rB = m.ExcPending
	if rB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c9)+24)) = Bd
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	rD = rC & 223
	*(*uint8)(unsafe.Add(a, uint32(l0)+279)) = uint8(rD)
	gX = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if gX != 0 {
		goto dJ
	}
dK:
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = ai
	da = 0
	rK = *(*int32)(unsafe.Add(a, uint32(ai)))
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+20))
	Be = m.T0[rL].(func(*base.Module, int32, int32) int64)(m, l0, ai)
	a = m.M
	rM = m.ExcPending
	if rM != 0 {
		goto a
	}
	if Be == 0 {
		bh = da
		goto P
	}
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1029)))
	if rN&64 == 0 {
		goto dL
	}
dM:
	gZ = Fn21833(m, l0)
	a = m.M
	rP = m.ExcPending
	if rP != 0 {
		goto a
	}
	if gZ == 0 {
		bh = da
		goto P
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+12))
	m.T0[rR].(func(*base.Module, int32, int32))(m, l0, ai)
	a = m.M
	rS = m.ExcPending
	if rS != 0 {
		goto a
	}
	rT = *(*int32)(unsafe.Add(a, _consts[57]))
	m.T0[rT].(func(*base.Module, int32))(m, ai)
	a = m.M
	rU = m.ExcPending
	if rU != 0 {
		goto a
	}
	bh = gZ
P:
	bi = bh
aL:
	m.G0 = ah + 16
	if bi == 0 {
		g0 = a3
		goto cR
	}
	e = bi
	f = b
	goto c
dA:
	bf = gK
dN:
	rd = *(*int32)(unsafe.Add(a, uint32(bf)))
	re = Fn21887(m, rd, 8815322, gJ)
	a = m.M
	if re != 0 {
		goto dO
	}
dP:
	gM = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if gM != 0 {
		bf = gM
		goto dN
	}
	goto dB
dO:
	gL = *(*int32)(unsafe.Add(a, uint32(bf)))
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(gL+gJ))))
	if rf&254 == 58 {
		c7 = gL
		goto dC
	}
	goto dP
dD:
	gN = c7 + 12
dQ:
	c8 = gN + 1
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	if rh == 32 {
		gN = c8
		goto dQ
	}
	gP = c8
	goto dG
dE:
	gO = 8995948
	goto dF
dH:
	gU = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if gU != 0 {
		goto dR
	}
	gV = gS
dS:
	*(*int32)(unsafe.Add(a, uint32(s)+360)) = 1
	Fn21831(m, l0, gV)
	a = m.M
	rz = m.ExcPending
	if rz != 0 {
		goto a
	}
	bi = 65
	goto aL
dT:
	rA = *(*int32)(unsafe.Add(a, uint32(c9)+16))
	gW = rA
	goto dI
dR:
	rv = *(*int32)(unsafe.Add(a, uint32(s)+32))
	rw = m.T0[gU].(func(*base.Module, int32, int64, int32) int32)(m, rv, 0, 0)
	a = m.M
	rx = m.ExcPending
	if rx != 0 {
		goto a
	}
	if rw == 0 {
		goto dT
	}
	ry = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	gV = ry
	goto dS
dJ:
	aH = gX
dU:
	rE = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = rE
	rF = *(*int32)(unsafe.Add(a, uint32(aH)))
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+12))
	m.T0[rG].(func(*base.Module, int32, int32))(m, l0, aH)
	a = m.M
	rH = m.ExcPending
	if rH != 0 {
		goto a
	}
	rI = *(*int32)(unsafe.Add(a, _consts[57]))
	m.T0[rI].(func(*base.Module, int32))(m, aH)
	a = m.M
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	gY = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if gY != 0 {
		aH = gY
		goto dU
	}
	goto dK
dL:
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2077)))
	if rO&32 == 0 {
		bh = da
		goto P
	}
	goto dM
cK:
	db = -1
	if 0 <= W {
		goto dV
	}
	g3 = 0
dW:
	bj = g3
dX:
	switch bj + 1 {
	case 0:
		x = 27
		t = b
		goto e
	case 1:
		goto u
	default:
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	r0 = m.G0
	aI = r0 - 16
	m.G0 = aI
	r1 = *(*int32)(unsafe.Add(a, _consts[61]))
	y = m.T0[r1].(func(*base.Module, int32, int32) int32)(m, 1, 28)
	a = m.M
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	if y != 0 {
		goto dY
	}
	sh = *(*int32)(unsafe.Add(a, _consts[57]))
	m.T0[sh].(func(*base.Module, int32))(m, 0)
	a = m.M
	si = m.ExcPending
	if si != 0 {
		goto a
	}
	g7 = 27
	if l0 == 0 {
		aj = g7
		goto q
	}
	O = g7
aM:
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if sj&8 == 0 {
		aj = O
		goto q
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if g8 != 0 {
		goto dZ
	}
	sm = *(*int32)(unsafe.Add(a, _consts[63]))
	if sm <= 0 {
		aj = O
		goto q
	}
d0:
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(aI))) = bj
	Fn21456(m, l0, 8958849, aI)
	a = m.M
	sn = m.ExcPending
	if sn != 0 {
		goto a
	}
	aj = O
q:
	m.G0 = aI + 16
	ak = aj
	goto v
dV:
	if 4294967295 < uint64(W) {
		goto d1
	}
	g1 = base.I32_wrap_i64(W)
	if uint32(g1) < uint32(db) {
		goto d2
	}
	g2 = db
d3:
	g3 = g2
	goto dW
d1:
	bj = db
	goto dX
d2:
	g2 = g1
	goto d3
dY:
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = bj
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = rZ
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(y))) = 23805800
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = y
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	r4 = r3 & 223
	*(*uint8)(unsafe.Add(a, uint32(l0)+279)) = uint8(r4)
	g4 = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if g4 != 0 {
		goto d4
	}
d5:
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = y
	sb = *(*int32)(unsafe.Add(a, uint32(y)))
	sc = *(*int32)(unsafe.Add(a, uint32(sb)+20))
	Bg = m.T0[sc].(func(*base.Module, int32, int32) int64)(m, l0, y)
	a = m.M
	sd = m.ExcPending
	if sd != 0 {
		goto a
	}
	if Bg == 0 {
		goto aN
	}
	se = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1029)))
	if se&64 == 0 {
		goto d6
	}
d7:
	g6 = Fn21833(m, l0)
	a = m.M
	sg = m.ExcPending
	if sg != 0 {
		goto a
	}
	if g6 != 0 {
		O = g6
		goto aM
	}
aN:
	O = 0
	goto aM
d4:
	aJ = g4
d8:
	r5 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = r5
	r6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)+12))
	m.T0[r7].(func(*base.Module, int32, int32))(m, l0, aJ)
	a = m.M
	r8 = m.ExcPending
	if r8 != 0 {
		goto a
	}
	r9 = *(*int32)(unsafe.Add(a, _consts[57]))
	m.T0[r9].(func(*base.Module, int32))(m, aJ)
	a = m.M
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if g5 != 0 {
		aJ = g5
		goto d8
	}
	goto d5
d6:
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2077)))
	if sf&32 == 0 {
		goto aN
	}
	goto d7
dZ:
	sk = *(*int32)(unsafe.Add(a, uint32(g8)+4))
	if sk <= 0 {
		aj = O
		goto q
	}
	sl = *(*int32)(unsafe.Add(a, _consts[63]))
	if 0 < sl {
		goto d0
	}
	aj = O
	goto q
cL:
	bk = ha
d9:
	so = *(*int32)(unsafe.Add(a, uint32(bk)))
	sp = Fn21887(m, so, 8763167, g9)
	a = m.M
	if sp != 0 {
		goto ea
	}
eb:
	hc = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if hc != 0 {
		bk = hc
		goto d9
	}
	goto cM
ea:
	hb = *(*int32)(unsafe.Add(a, uint32(bk)))
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(hb+g9))))
	if sq&254 == 58 {
		bl = hb
		goto cN
	}
	goto eb
cO:
	hd = 18
	bm = 7
	P = 0
	sr = m.G0
	n = sr - 32
	m.G0 = n
	ss = Fn21887(m, bl, 9157520, hd)
	a = m.M
	if ss == P {
		Q = P
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = bl + hd
	st = Fn22131(m, n+28, n+20, 9350794)
	a = m.M
	if st != 0 {
		Q = P
		goto j
	}
	Fn22132(m, n+20)
	a = m.M
	he = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if uint32(he) < uint32(bm) {
		Q = P
		goto j
	}
	hf = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = hf
	dc = hf
	bn = he
ec:
	su = Fn21887(m, dc, 8929032, bm)
	a = m.M
	if su == 0 {
		goto Q
	}
	sv = *(*int32)(unsafe.Add(a, uint32(n)+28))
	oD = int64(*(*uint8)(unsafe.Add(a, uint32(sv+bm))))
	if 44 < uint64(oD) {
		goto Q
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(17596481021441))>>(uint(oD)%64)))&1 == 0 {
		goto Q
	}
	Q = 1
j:
	m.G0 = n + 32
	if Q != 0 {
		goto ed
	}
	oE = W
ee:
	oF = oE
	goto cP
ef:
	Q = P
	goto j
Q:
	sw = Fn22117(m, n+28, n+12, bn, 44)
	a = m.M
	if sw != 0 {
		Q = P
		goto j
	}
	sx = Fn22121(m, n+28, 44)
	a = m.M
	if sx != 0 {
		Q = P
		goto j
	}
eg:
	hg = n + 28
	Fn22127(m, hg)
	a = m.M
	sy = Fn22121(m, hg, 44)
	a = m.M
	if sy == 0 {
		goto eg
	}
	hh = *(*int32)(unsafe.Add(a, uint32(n)+28))
	hi = hh - dc
	if uint32(bn) < uint32(hi) {
		Q = P
		goto j
	}
	hj = bn - hi
	if uint32(bm) <= uint32(hj) {
		dc = hh
		bn = hj
		goto ec
	}
	goto ef
ed:
	oE = -1
	goto ee
b0:
	fo = *(*int64)(unsafe.Add(a, uint32(l0)+1880))
	if fo == 0 {
		goto w
	}
	if fo < 0 {
		goto eh
	}
	sD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if sD&2 != 0 {
		goto w
	}
	hk = 26
	hl = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if hl == 0 {
		bo = hk
		goto aO
	}
	aK = hl
ei:
	sE = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	if sE != 4 {
		goto ej
	}
	sF = *(*int32)(unsafe.Add(a, uint32(aK)))
	sG = *(*int32)(unsafe.Add(a, uint32(sF)+24))
	sH = m.T0[sG].(func(*base.Module, int32, int32, int64) int32)(m, l0, aK, fo)
	a = m.M
	sI = m.ExcPending
	if sI != 0 {
		goto a
	}
	bo = sH
aO:
	if bo == 0 {
		goto w
	}
	Bh = *(*int64)(unsafe.Add(a, uint32(l0)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Bh
	Fn21447(m, l0, 8885698, b+368)
	a = m.M
	sJ = m.ExcPending
	if sJ != 0 {
		goto a
	}
	e = bo
	f = b
	goto c
eh:
	*(*int64)(unsafe.Add(a, uint32(l0)+1880)) = 0
	goto w
ej:
	hm = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if hm != 0 {
		aK = hm
		goto ei
	}
	bo = hk
	goto aO
aB:
	ht = 13
	hu = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if hu != 0 {
		goto ek
	}
el:
	hx = 0
em:
	if hx != 0 {
		goto o
	}
	cv = Fn21837(m, l0)
	a = m.M
	sW = m.ExcPending
	if sW != 0 {
		goto a
	}
	sX = *(*int32)(unsafe.Add(a, uint32(l0)+2056))
	sY = *(*int32)(unsafe.Add(a, _consts[57]))
	m.T0[sY].(func(*base.Module, int32))(m, sX)
	a = m.M
	sZ = m.ExcPending
	if sZ != 0 {
		goto a
	}
	Bi = *(*int64)(unsafe.Add(a, uint32(l0)+480))
	if Bi < 0 {
		goto en
	}
	oG = *(*int64)(unsafe.Add(a, uint32(l0)+1880))
	if oG != 0 {
		goto eo
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(l0)+1876))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = s6
	s7 = Fn21620(m, 9349907, b+320)
	a = m.M
	s8 = m.ExcPending
	if s8 != 0 {
		goto a
	}
	br = s7
aP:
	*(*int32)(unsafe.Add(a, uint32(l0)+2056)) = br
	if br != 0 {
		goto o
	}
	x = 27
	t = b
	goto e
b1:
	hn = 5
	ho = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if ho != 0 {
		goto ep
	}
eq:
	hr = 0
er:
	if hr == 0 {
		goto es
	}
	switch A&255 - 1 {
	case 0, 3:
		goto aB
	default:
		goto o
	}
ep:
	bp = ho
et:
	sL = *(*int32)(unsafe.Add(a, uint32(bp)))
	sM = Fn21887(m, sL, 8846528, hn)
	a = m.M
	if sM != 0 {
		goto eu
	}
ev:
	hq = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if hq != 0 {
		bp = hq
		goto et
	}
	goto eq
eu:
	hp = *(*int32)(unsafe.Add(a, uint32(bp)))
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(hp+hn))))
	if sN&254 == 58 {
		hr = hp
		goto er
	}
	goto ev
es:
	sO = *(*int32)(unsafe.Add(a, uint32(l0)+2056))
	sP = *(*int32)(unsafe.Add(a, _consts[57]))
	m.T0[sP].(func(*base.Module, int32))(m, sO)
	a = m.M
	sQ = m.ExcPending
	if sQ != 0 {
		goto a
	}
	sR = *(*int32)(unsafe.Add(a, uint32(l0)+1876))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = sR
	hs = Fn21620(m, 9349591, b+288)
	a = m.M
	sS = m.ExcPending
	if sS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2056)) = hs
	if hs != 0 {
		goto o
	}
	x = 27
	t = b
	goto e
ek:
	bq = hu
ew:
	sT = *(*int32)(unsafe.Add(a, uint32(bq)))
	sU = Fn21887(m, sT, 8846520, ht)
	a = m.M
	if sU != 0 {
		goto ex
	}
ey:
	hw = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if hw != 0 {
		bq = hw
		goto ew
	}
	goto el
ex:
	hv = *(*int32)(unsafe.Add(a, uint32(bq)))
	sV = int32(*(*uint8)(unsafe.Add(a, uint32(hv+ht))))
	if sV&254 == 58 {
		hx = hv
		goto em
	}
	goto ey
en:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cv - 1
	s0 = Fn21620(m, 9349973, b+304)
	a = m.M
	s1 = m.ExcPending
	if s1 != 0 {
		goto a
	}
	br = s0
	goto aP
eo:
	s2 = *(*int32)(unsafe.Add(a, uint32(l0)+1876))
	s3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if s3&2 != 0 {
		goto ez
	}
	fp = cv + oG
eA:
	*(*int64)(unsafe.Add(a, uint32(b+352))) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fp - 1
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = s2
	s4 = Fn21620(m, 9349938, b+336)
	a = m.M
	s5 = m.ExcPending
	if s5 != 0 {
		goto a
	}
	br = s4
	goto aP
ez:
	Bj = *(*int64)(unsafe.Add(a, uint32(l0)+1888))
	fp = Bj
	goto eA
y:
	o = 10
	goto x
eB:
	hB = 10
	if uint32(hB) < uint32(hA) {
		o = hB
		goto x
	}
	goto y
b2:
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(hz)+456)))
	if hA == 10 {
		goto y
	}
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2068)))
	if tc&8 != 0 {
		goto eB
	}
	o = 11
	goto x
b3:
	hC = 0
	goto b4
co:
	AJ = Fn22102(m, b+428, 9350794, 2)
	a = m.M
	AK = m.ExcPending
	if AK != 0 {
		goto a
	}
	h = AJ
	goto d
cn:
	z4 = *(*int32)(unsafe.Add(a, uint32(b+428)+4))
	nT = 9296227
	nU = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if nU == 0 {
		cm = nT
		goto R
	}
	aY = nU
eC:
	cj = *(*int32)(unsafe.Add(a, uint32(aY)))
	eX = 8654465
	nV = 10
	if cj == 0 {
		goto eD
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if eY == 0 {
		goto eE
	}
	eZ = cj + 1
	e0 = eX
	e1 = nV
	nW = eY
eF:
	z5 = int32(*(*uint8)(unsafe.Add(a, uint32(nW)+uint32(_consts[60]))))
	z6 = int32(*(*uint8)(unsafe.Add(a, uint32(e0))))
	z7 = int32(*(*uint8)(unsafe.Add(a, uint32(z6)+uint32(_consts[60]))))
	if z5 != z7 {
		goto eG
	}
	nX = 1
	e2 = e0 + nX
	e3 = e1 - nX
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(eZ))))
	if ck == 0 {
		e4 = e2
		e5 = ck
		e6 = e3
		goto aQ
	}
	nY = 1
	if e1 != nY {
		eZ = eZ + nY
		e0 = e2
		e1 = e3
		nW = ck
		goto eF
	}
	e4 = e2
	e5 = ck
	e6 = e3
aQ:
	if e6 == 0 {
		goto eH
	}
	z8 = int32(*(*uint8)(unsafe.Add(a, uint32(e5)+uint32(_consts[60]))))
	z9 = int32(*(*uint8)(unsafe.Add(a, uint32(e4))))
	Aa = int32(*(*uint8)(unsafe.Add(a, uint32(z9)+uint32(_consts[60]))))
	cl = base.B2i32(z8 == Aa)
S:
	if cl == 0 {
		goto T
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	Ab = int32(*(*uint8)(unsafe.Add(a, uint32(nZ)+10)))
	if Ab&254 != 58 {
		goto T
	}
	Ac = m.G0
	E = Ac - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = nZ
	n0 = 1
	Ad = Fn22131(m, E+12, E+4, 9158081)
	a = m.M
	if Ad != 0 {
		e7 = n0
		goto aR
	}
	Ae = Fn22121(m, E+12, 58)
	a = m.M
	if Ae != 0 {
		goto eI
	}
eJ:
	n1 = E + 4
	Ag = Fn22131(m, E+12, n1, 9350794)
	a = m.M
	Fn22132(m, n1)
	a = m.M
	Ah = *(*int32)(unsafe.Add(a, uint32(E)+8))
	e7 = base.B2i32(Ah == 0)
aR:
	m.G0 = E + 16
	if e7 != 0 {
		goto T
	}
	Ai = *(*int32)(unsafe.Add(a, uint32(aY)))
	n2 = Fn21532(m, Ai, b+448)
	a = m.M
	Aj = m.ExcPending
	if Aj != 0 {
		goto a
	}
	if n2 != 0 {
		x = n2
		t = b
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 9296227
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+448))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = n3
	n4 = Fn22104(m, b+428, 8559507, b+272)
	a = m.M
	Ak = m.ExcPending
	if Ak != 0 {
		goto a
	}
	Al = *(*int32)(unsafe.Add(a, _consts[57]))
	m.T0[Al].(func(*base.Module, int32))(m, n3)
	a = m.M
	Am = m.ExcPending
	if Am != 0 {
		goto a
	}
	if n4 == 0 {
		cm = 9298037
		goto R
	}
	e = n4
	f = b
	goto c
cm:
	y6 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+277)))
	if y6 < 0 {
		goto eK
	}
eL:
	H = Fn21837(m, l0)
	a = m.M
	zd = m.ExcPending
	if zd != 0 {
		goto a
	}
	if base.B2i32(uint32((A-1)&255) < 4) == 0 {
		goto eM
	}
	if H < 0 {
		goto U
	}
	zi = int32(*(*int16)(unsafe.Add(a, uint32(l0)+277)))
	if zi < 0 {
		goto U
	}
	zj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if zj&2 == 0 {
		goto eN
	}
eO:
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	nr = Fn22104(m, b+428, 9350008, b+192)
	a = m.M
	zn = m.ExcPending
	if zn != 0 {
		goto a
	}
	if nr != 0 {
		e = nr
		f = b
		goto c
	}
U:
	if gq&6 != 2 {
		goto aS
	}
	ns = *(*int32)(unsafe.Add(a, uint32(l0)+1948))
	if ns == 0 {
		goto aS
	}
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+40))
	if nt == 0 {
		goto V
	}
	eU = nt
eP:
	zo = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = zo
	nu = Fn22104(m, b+428, 9349817, b+176)
	a = m.M
	zp = m.ExcPending
	if zp != 0 {
		goto a
	}
	if nu != 0 {
		e = nu
		f = b
		goto c
	}
	nv = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	if nv != 0 {
		eU = nv
		goto eP
	}
aS:
	if A&255 != 1 {
		goto V
	}
	nw = 12
	nx = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if nx != 0 {
		goto eQ
	}
eR:
	nA = 0
eS:
	if nA != 0 {
		goto V
	}
	nB = Fn22102(m, b+428, 9350060, 49)
	a = m.M
	zt = m.ExcPending
	if zt != 0 {
		goto a
	}
	if nB != 0 {
		e = nB
		f = b
		goto c
	}
V:
	zu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+198)))
	if zu != 0 {
		goto A
	}
	nC = 6
	nD = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if nD != 0 {
		goto eT
	}
eU:
	cg = 0
eV:
	if cg != 0 {
		goto eW
	}
	if o != 11 {
		goto A
	}
	zy = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	if zy&256 != 0 {
		goto A
	}
	oI = -1
	nG = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if nG == 0 {
		fq = oI
		goto aT
	}
	aX = nG
eX:
	zz = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	if zz != 4 {
		goto eY
	}
	zA = *(*int32)(unsafe.Add(a, uint32(aX)))
	zB = *(*int32)(unsafe.Add(a, uint32(zA)+20))
	Bq = m.T0[zB].(func(*base.Module, int32, int32) int64)(m, l0, aX)
	a = m.M
	zC = m.ExcPending
	if zC != 0 {
		goto a
	}
	fq = Bq
aT:
	if uint64(fq) < 1048577 {
		goto A
	}
	nI = Fn22102(m, b+428, 9349864, 22)
	a = m.M
	zD = m.ExcPending
	if zD != 0 {
		goto a
	}
	if nI != 0 {
		e = nI
		f = b
		goto c
	}
	if 0 <= H {
		goto eZ
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+1088)) = 0
	zG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	zH = zG & -3
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(zH)
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = 0
	nQ = Fn21830(m, b+448, l0, 23802676, 2)
	a = m.M
	zY = m.ExcPending
	if zY != 0 {
		goto a
	}
	if nQ != 0 {
		eW = nQ
		goto aV
	}
	zZ = *(*int32)(unsafe.Add(a, uint32(b)+448))
	nR = Fn21834(m, l0, zZ)
	a = m.M
	z0 = m.ExcPending
	if z0 != 0 {
		goto a
	}
	if nR != 0 {
		eW = nR
		goto aV
	}
	z1 = *(*int32)(unsafe.Add(a, uint32(b)+448))
	z2 = *(*int32)(unsafe.Add(a, uint32(z1)+8))
	*(*int32)(unsafe.Add(a, uint32(z2)+32)) = 2
	h = 0
	goto d
cl:
	eF = b + 428
	lZ = 0
	x7 = m.G0
	c = x7 - 32
	m.G0 = c
	x8 = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = x8
	l2 = 1
	x9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ya = *(*int32)(unsafe.Add(a, uint32(x9)+440))
	if ya&2 == lZ {
		eG = l2
		goto aW
	}
	yb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1029)))
	if yb&16 == 0 {
		eG = l2
		goto aW
	}
	yc = *(*int32)(unsafe.Add(a, uint32(l0)+712))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = yc
	eG = 2
aW:
	eH = lZ
e0:
	l3 = *(*int32)(unsafe.Add(a, uint32(c+24+eH<<2)))
	if l3 != 0 {
		goto e1
	}
e2:
	nj = eH + 1
	if nj != eG {
		eH = nj
		goto e0
	}
	eT = 0
aX:
	m.G0 = c + 32
	h = eT
	goto d
ck:
	lP = 0
	xO = m.G0
	l = xO - 160
	m.G0 = l
	xP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1023)))
	if xP == lP {
		aT = lP
		goto B
	}
	Bo = *(*int64)(unsafe.Add(a, uint32(l0)+512))
	xQ = m.G0
	lQ = 16
	b5 = xQ - lQ
	m.G0 = b5
	*(*int64)(unsafe.Add(a, uint32(b5)+8)) = Bo
	xR = Fn27783(m, b5+8, l+112)
	a = m.M
	m.G0 = b5 + lQ
	if xR != 0 {
		goto e3
	}
	eD = 43
e4:
	if eD != 0 {
		goto e5
	}
	xT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1023)))
	eE = (xT - 1) & 255
	if 2 < uint32(eE) {
		aT = 43
		goto B
	}
	lR = *(*int32)(unsafe.Add(a, uint32(eE<<2)+uint32(_consts[64])))
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+uint32(_consts[65]))))
	lT = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if lT != 0 {
		goto e6
	}
e7:
	lW = 0
e8:
	if lW != 0 {
		aT = 0
		goto B
	}
	xX = *(*int32)(unsafe.Add(a, uint32(l)+132))
	*(*int32)(unsafe.Add(a, uint32(l+16))) = xX + 1900
	xY = *(*int32)(unsafe.Add(a, uint32(l)+120))
	*(*int32)(unsafe.Add(a, uint32(l+20))) = xY
	Bp = *(*int64)(unsafe.Add(a, uint32(l)+112))
	*(*int64)(unsafe.Add(a, uint32(l+24))) = base.I64_rotl(Bp, int64(32))
	*(*int32)(unsafe.Add(a, uint32(l))) = lR
	xZ = *(*int32)(unsafe.Add(a, uint32(l)+124))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = xZ
	x0 = *(*int32)(unsafe.Add(a, uint32(l)+128))
	x1 = *(*int32)(unsafe.Add(a, uint32(x0<<2)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = x1
	lX = *(*int32)(unsafe.Add(a, uint32(l)+136))
	if lX != 0 {
		goto e9
	}
	lY = 6
fa:
	x2 = *(*int32)(unsafe.Add(a, uint32(lY<<2)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = x2
	x3 = Fn21616(m, l+32, 80, 9350200, l)
	a = m.M
	x4 = m.ExcPending
	if x4 != 0 {
		goto a
	}
	x5 = Fn22103(m, b+428, l+32)
	a = m.M
	x6 = m.ExcPending
	if x6 != 0 {
		goto a
	}
	aT = x5
B:
	m.G0 = l + 160
	h = aT
	goto d
cj:
	aN = 0
	kc = 26
	kd = *(*int32)(unsafe.Add(a, uint32(d)))
	wo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+62)))
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(wo)+uint32(_consts[56]))))
	kf = ke & kc
	kg = *(*int32)(unsafe.Add(a, uint32(kd+kf<<2)))
	if kg == aN {
		goto fb
	}
	wp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	wq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dS = kf
	kh = kg
	ki = aN
fc:
	wr = int32(*(*uint8)(unsafe.Add(a, uint32(dS+wp))))
	if wr == kc {
		dV = kh
		goto aY
	}
	dT = 0
	dU = (dS + 1) & ke
	kj = *(*int32)(unsafe.Add(a, uint32(kd+dU<<2)))
	if kj == dT {
		dV = dT
		goto aY
	}
	ws = int32(*(*uint8)(unsafe.Add(a, uint32(dU+wq))))
	kk = ki + 1
	if uint32(kk&255) <= uint32(ws) {
		dS = dU
		kh = kj
		ki = kk
		goto fc
	}
	dV = dT
aY:
	kl = dV
fd:
	if kl == 0 {
		am = aN
		goto W
	}
	km = 6
	kn = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if kn != 0 {
		goto fe
	}
ff:
	kq = 0
fg:
	if kq != 0 {
		am = aN
		goto W
	}
	ww = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1031)))
	if ww&64 != 0 {
		goto fh
	}
	wx = *(*int32)(unsafe.Add(a, uint32(l0)+1536))
	wy = *(*int32)(unsafe.Add(a, uint32(l0)+1540))
	wz = Fn21689(m, wx, wy)
	a = m.M
	kr = wz
fi:
	if kr == 0 {
		am = aN
		goto W
	}
	ks = 26
	kt = 0
	ku = *(*int32)(unsafe.Add(a, uint32(d)))
	wA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+62)))
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(wA)+uint32(_consts[56]))))
	kw = kv & ks
	kx = *(*int32)(unsafe.Add(a, uint32(ku+kw<<2)))
	if kx == kt {
		goto fj
	}
	wB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	wC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dW = kw
	ky = kx
	kz = kt
fk:
	wD = int32(*(*uint8)(unsafe.Add(a, uint32(dW+wB))))
	if wD == ks {
		dZ = ky
		goto aZ
	}
	dX = 0
	dY = (dW + 1) & kv
	kA = *(*int32)(unsafe.Add(a, uint32(ku+dY<<2)))
	if kA == dX {
		dZ = dX
		goto aZ
	}
	wE = int32(*(*uint8)(unsafe.Add(a, uint32(dY+wC))))
	kB = kz + 1
	if uint32(kB&255) <= uint32(wE) {
		dW = dY
		ky = kA
		kz = kB
		goto fk
	}
	dZ = dX
aZ:
	kC = dZ
fl:
	am = kC
W:
	kD = *(*int32)(unsafe.Add(a, uint32(l0)+1040))
	if kD|am == 0 {
		goto b
	}
	if kD == 0 {
		goto fm
	}
	C = 0
	wF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2077)))
	if wF&16 == C {
		av = C
		eC = C
		ae = C
		goto a0
	}
	kE = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if kE == 0 {
		goto fn
	}
	i = kE
fo:
	Fn21431(m, l0, 2)
	a = m.M
	wI = m.ExcPending
	if wI != 0 {
		goto a
	}
	kF = b + 444
	g = b + 448
	aO = 0
	wJ = m.G0
	d1 = 16
	bK = wJ - d1
	m.G0 = bK
	bL = 1
	wK = m.G0
	d2 = wK - d1
	m.G0 = d2
	wL = Fn22109(m, bL, i, d2+12)
	a = m.M
	m.G0 = d2 + d1
	kG = base.B2i32(aO < wL)
	aP = 0
	if i == aP {
		d5 = aP
		goto a1
	}
	wM = Fn21362(m, i)
	a = m.M
	if wM != 0 {
		d5 = aP
		goto a1
	}
	bM = Fn27955(m, i)
	a = m.M
	kH = Fn21413(m, i, 46, bM)
	a = m.M
	if kH == 0 {
		bN = bM
		bO = aP
		goto a2
	}
	kI = Fn21413(m, i, 46, kH-i)
	a = m.M
	if kI == 0 {
		bN = bM
		bO = aP
		goto a2
	}
	kJ = kI + 1
	bN = i + bM - kJ
	bO = kJ
a2:
	if bN == 0 {
		goto fp
	}
	if bO != 0 {
		goto fq
	}
	d3 = i
fr:
	d4 = d3
	kK = 5381
fs:
	wN = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	wO = int32(*(*int8)(unsafe.Add(a, uint32(wN)+uint32(_consts[60]))))
	kL = wO ^ kK*33
	kM = d4 + 1
	if uint32(kM) < uint32(d3+bN) {
		d4 = kM
		kK = kL
		goto fs
	}
	wP = base.I32_rem_u_s(kL, int32(63))
	d5 = wP
a1:
	kN = d5
ft:
	kO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if kO != 0 {
		goto fu
	}
fv:
	wR = *(*int32)(unsafe.Add(a, uint32(l0)+1540))
	wS = *(*int32)(unsafe.Add(a, uint32(wR)))
	wT = *(*int32)(unsafe.Add(a, uint32(wS)+24))
	kP = wT
fw:
	if kP&1 != 0 {
		bP = bL
		goto X
	}
	wU = 8438660
	if i == 0 {
		goto fx
	}
	kQ = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if kQ != 0 {
		goto fy
	}
	kV = i
fz:
	wY = int32(*(*uint8)(unsafe.Add(a, uint32(kV))))
	d8 = base.B2i32(wY == 0)
a3:
	if d8 != 0 {
		bP = bL
		goto X
	}
	wZ = Fn27948(m, i, 9205271)
	a = m.M
	if wZ == 0 {
		bP = bL
		goto X
	}
	w0 = Fn27948(m, i, 9202625)
	a = m.M
	bP = base.B2i32(w0 == 0)
X:
	d9 = 0
	*(*uint8)(unsafe.Add(a, uint32(kF))) = uint8(d9)
	kW = *(*int32)(unsafe.Add(a, uint32(l0)+1912))
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+1040))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d9
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d9
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	if ea == 0 {
		ar = aO
		goto Y
	}
	kX = ea + kN<<4
	w1 = *(*int32)(unsafe.Add(a, uint32(kX)+12))
	if w1 == 0 {
		ar = aO
		goto Y
	}
	Fn21417(m, ea)
	a = m.M
	w2 = m.ExcPending
	if w2 != 0 {
		goto a
	}
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	if kY == 0 {
		goto a4
	}
	eb = kY
	S = aO
fA:
	ab = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+60)))
	k0 = 0
	if bP|base.B2i32(kZ&2 == k0) == k0 {
		J = S
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(ab)+44))
	if an == 0 {
		goto Z
	}
	k1 = 1
	if (base.B2i32(kZ&k1 == 0)|kG)&k1 != 0 {
		goto aa
	}
	T = Fn27955(m, an)
	a = m.M
	ec = Fn27955(m, i)
	a = m.M
	if uint32(ec) < uint32(T) {
		goto aa
	}
	ao = i + ec - T
	if an == 0 {
		goto a5
	}
	if ao == 0 {
		goto a5
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if T == 0 {
		goto fB
	}
	if bQ == 0 {
		goto fC
	}
	ed = an + 1
	ee = ao
	ef = T
	k2 = bQ
fD:
	w3 = int32(*(*uint8)(unsafe.Add(a, uint32(k2)+uint32(_consts[60]))))
	w4 = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	w5 = int32(*(*uint8)(unsafe.Add(a, uint32(w4)+uint32(_consts[60]))))
	if w3 != w5 {
		goto fE
	}
	k3 = 1
	eg = ee + k3
	eh = ef - k3
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	if bR == 0 {
		bS = eg
		bT = bR
		bU = eh
		goto ab
	}
	k4 = 1
	if ef != k4 {
		ed = ed + k4
		ee = eg
		ef = eh
		k2 = bR
		goto fD
	}
	bS = eg
	bT = bR
	bU = eh
ab:
	if bU == 0 {
		goto fF
	}
	w6 = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+uint32(_consts[60]))))
	w7 = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	w8 = int32(*(*uint8)(unsafe.Add(a, uint32(w7)+uint32(_consts[60]))))
	bV = base.B2i32(w6 == w8)
ac:
	if bV == 0 {
		goto aa
	}
	if T == ec {
		goto Z
	}
	w9 = int32(*(*uint8)(unsafe.Add(a, uint32(ao-1))))
	if w9 == 46 {
		goto Z
	}
aa:
	xa = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+60)))
	k6 = 1
	k7 = 0
	if (base.B2i32(xa&k6 == k7)|kG)&k6 == k7 {
		J = S
		goto k
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ab)+44))
	if i == 0 {
		goto a6
	}
	if bW == 0 {
		goto a6
	}
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if k8 != 0 {
		goto fG
	}
	ld = bW
fH:
	xe = int32(*(*uint8)(unsafe.Add(a, uint32(ld))))
	ek = base.B2i32(xe == 0)
a7:
	if ek == 0 {
		J = S
		goto k
	}
Z:
	bX = *(*int32)(unsafe.Add(a, uint32(ab)+40))
	if bX == 0 {
		goto ad
	}
	ap = Fn27955(m, bX)
	a = m.M
	if ap == 1 {
		goto ad
	}
	xf = int32(*(*uint8)(unsafe.Add(a, uint32(kW))))
	if xf != 47 {
		goto fI
	}
	aQ = kW
fJ:
	le = Fn27955(m, aQ)
	a = m.M
	if uint32(le) < uint32(ap) {
		J = S
		goto k
	}
	if ap == 0 {
		goto fK
	}
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if lf == 0 {
		goto fL
	}
	lg = 1
	el = bX + lg
	aq = aQ
	em = ap - lg
	aR = lf
fM:
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if aR != lh {
		bY = aq
		bZ = aR
		goto ae
	}
	if lh == 0 {
		bY = aq
		bZ = aR
		goto ae
	}
	if em == 0 {
		bY = aq
		bZ = aR
		goto ae
	}
	en = 1
	li = aq + en
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	if lj != 0 {
		el = el + en
		aq = li
		em = em - en
		aR = lj
		goto fM
	}
	bY = li
	bZ = 0
ae:
	lk = bY
	ll = bZ
fN:
	xg = int32(*(*uint8)(unsafe.Add(a, uint32(lk))))
	lm = ll - xg
fO:
	if lm != 0 {
		J = S
		goto k
	}
	if ap == le {
		goto ad
	}
	xh = int32(*(*uint8)(unsafe.Add(a, uint32(ap+aQ))))
	if xh != 47 {
		J = S
		goto k
	}
ad:
	v = ab + 16
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	ln = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ln == 0 {
		goto fP
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eo = b0 + 12
	if b0 != 0 {
		goto fQ
	}
	lo = g
fR:
	xi = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = xi
	if b0 != 0 {
		goto fS
	}
	xj = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(xj)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(g))) = v
a8:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ln + 1
	ac = S + 1
	if uint32(ac) < 150 {
		J = ac
		goto k
	}
	if l0 == 0 {
		ad = ac
		goto C
	}
	xk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if xk&8 == 0 {
		ad = ac
		goto C
	}
	lq = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if lq != 0 {
		goto fT
	}
fU:
	*(*int32)(unsafe.Add(a, uint32(bK))) = ac
	Fn21450(m, l0, 9286455, bK)
	a = m.M
	xm = m.ExcPending
	if xm != 0 {
		goto a
	}
	ad = ac
C:
	xn = *(*int32)(unsafe.Add(a, _consts[69]))
	aS = m.T0[xn].(func(*base.Module, int32) int32)(m, ad<<2)
	a = m.M
	xo = m.ExcPending
	if xo != 0 {
		goto a
	}
	if aS == 0 {
		goto fV
	}
	ls = *(*int32)(unsafe.Add(a, uint32(g)))
	if ls != 0 {
		goto fW
	}
fX:
	Fn27931(m, aS, ad, 4, 14605)
	a = m.M
	xq = m.ExcPending
	if xq != 0 {
		goto a
	}
	Fn21570(m, g)
	a = m.M
	xr = m.ExcPending
	if xr != 0 {
		goto a
	}
	er = aS
	lu = ad
fY:
	lv = *(*int32)(unsafe.Add(a, uint32(er)))
	w = lv + 16
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = lv
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	lw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if lw == 0 {
		goto fZ
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	es = b1 + 12
	if b1 != 0 {
		goto f0
	}
	lx = g
f1:
	xs = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = xs
	if b1 != 0 {
		goto f2
	}
	xt = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(xt)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(g))) = w
a9:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = lw + 1
	lz = lu - 1
	if lz != 0 {
		er = er + 4
		lu = lz
		goto fY
	}
	xu = *(*int32)(unsafe.Add(a, _consts[57]))
	m.T0[xu].(func(*base.Module, int32))(m, aS)
	a = m.M
	xv = m.ExcPending
	if xv != 0 {
		goto a
	}
a4:
	xw = 1
	*(*uint8)(unsafe.Add(a, uint32(kF))) = uint8(xw)
	ar = aO
Y:
	m.G0 = bK + 16
	if ar != 0 {
		ez = ar
		eA = C
		eB = C
		goto ba
	}
	xy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+444)))
	if xy&1 == 0 {
		ez = ar
		eA = C
		eB = C
		goto ba
	}
	lA = *(*int32)(unsafe.Add(a, uint32(b+448)))
	if lA != 0 {
		goto f3
	}
	lL = C
	lM = 0
f4:
	as = 0
	at = lM
	au = lL
r:
	Fn21570(m, b+448)
	a = m.M
	xH = m.ExcPending
	if xH != 0 {
		goto a
	}
	ez = as
	eA = at
	eB = au
ba:
	Fn21433(m, l0, 2)
	a = m.M
	xI = m.ExcPending
	if xI != 0 {
		goto a
	}
	av = ez
	eC = eA
	ae = eB
a0:
	if eC != 0 {
		aw = av
		b4 = ae
		goto af
	}
	if am == 0 {
		aw = av
		b4 = ae
		goto af
	}
	if av != 0 {
		aw = av
		b4 = ae
		goto af
	}
	if ae != 0 {
		goto f5
	}
	lN = Fn22102(m, b+428, 9296839, 8)
	a = m.M
	xJ = m.ExcPending
	if xJ != 0 {
		goto a
	}
	if lN != 0 {
		h = lN
		goto d
	}
	lO = 9355702
f6:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = lO
	xK = Fn22104(m, b+428, 8559507, b+128)
	a = m.M
	xL = m.ExcPending
	if xL != 0 {
		goto a
	}
	aw = xK
	b4 = ae + 1
af:
	if b4 == 0 {
		h = aw
		goto d
	}
	if aw != 0 {
		h = aw
		goto d
	}
	xM = Fn22102(m, b+428, 9350794, 2)
	a = m.M
	xN = m.ExcPending
	if xN != 0 {
		goto a
	}
	h = xM
	goto d
ci:
	dK = 0
	if aa == dK {
		aL = dK
		goto D
	}
	j0 = 0
	j1 = *(*int32)(unsafe.Add(a, uint32(aa+j0)+192))
	if j1 == j0 {
		aL = dK
		goto D
	}
	dL = j1
f7:
	vY = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(vY)+4))
	dN = base.B2i32(dM&10 == 2)
	if dM&10 == 2 {
		aL = dN
		goto D
	}
	if dM&1 != 0 {
		aL = dN
		goto D
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	if j2 != 0 {
		dL = j2
		goto f7
	}
	aL = dN
D:
	if 19 < uint32(o) {
		goto ag
	}
	if aL != 0 {
		goto ag
	}
	vZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2065)))
	if vZ&2 == 0 {
		goto ag
	}
	j3 = 1
	v0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2068)))
	if v0&j3 != 0 {
		x = j3
		t = b
		goto e
	}
ag:
	v1 = *(*int32)(unsafe.Add(a, uint32(aa)+36))
	v2 = int32(*(*uint8)(unsafe.Add(a, uint32(v1)+11)))
	if v2&192 == 0 {
		goto b
	}
	v3 = m.G0
	k = v3 - 112
	m.G0 = k
	Bl = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = Bl
	Bm = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = Bm
	Bn = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = Bn
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = k + 48
	j4 = Fn21767(m, l0, k+96, 16)
	a = m.M
	v4 = m.ExcPending
	if v4 != 0 {
		goto a
	}
	if j4 != 0 {
		bI = j4
		goto ah
	}
	j5 = Fn22098(m, k+96, 16, k+92, k+88)
	a = m.M
	v5 = m.ExcPending
	if v5 != 0 {
		goto a
	}
	if j5 != 0 {
		bI = j5
		goto ah
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)+88))
	if 40 <= uint32(aM) {
		goto f8
	}
	dO = k + 48
	v9 = *(*int32)(unsafe.Add(a, uint32(k)+92))
	if uint32(aM) < 40 {
		goto f9
	}
	wb = 0
	*(*uint8)(unsafe.Add(a, uint32(dO))) = uint8(wb)
ga:
	wc = *(*int32)(unsafe.Add(a, uint32(k)+92))
	wd = *(*int32)(unsafe.Add(a, _consts[57]))
	m.T0[wd].(func(*base.Module, int32))(m, wc)
	a = m.M
	we = m.ExcPending
	if we != 0 {
		goto a
	}
	bG = k + 16
	dP = 0
gb:
	dQ = *(*int32)(unsafe.Add(a, uint32(bG)))
	j6 = Fn27955(m, dQ)
	a = m.M
	j7 = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if j7 != 0 {
		goto gc
	}
gd:
	ka = 0
ge:
	if ka == 0 {
		goto gf
	}
	dR = 0
gg:
	if dR == 0 {
		goto gh
	}
gi:
	wl = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+198)) = uint8(wl)
	wm = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = wm | 1048576
	kb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	wn = *(*int32)(unsafe.Add(a, uint32(kb)+440))
	*(*int32)(unsafe.Add(a, uint32(kb)+440)) = wn | 8192
	bI = dR
ah:
	m.G0 = k + 112
	h = bI
	goto d
ch:
	vP = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+440)))
	if vP&16 == 0 {
		goto b
	}
	vQ = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if vQ == 0 {
		goto b
	}
	jU = 8
	jV = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if jV != 0 {
		goto gj
	}
gk:
	jY = 0
gl:
	if jY != 0 {
		goto b
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	vU = *(*int32)(unsafe.Add(a, uint32(jZ)+4))
	vV = int32(*(*uint16)(unsafe.Add(a, uint32(jZ)+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = vV
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = vU
	vW = Fn22104(m, b+428, 9349526, b+112)
	a = m.M
	vX = m.ExcPending
	if vX != 0 {
		goto a
	}
	h = vW
	goto d
cg:
	jH = 17
	jI = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if jI != 0 {
		goto gm
	}
gn:
	bC = 0
gp:
	if bC != 0 {
		goto gq
	}
	Bk = Fn21837(m, l0)
	a = m.M
	vH = m.ExcPending
	if vH != 0 {
		goto a
	}
	if Bk < 0 {
		goto gr
	}
	vJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	vK = vJ & 32767
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(vK)
	goto b
cf:
	ve = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+440)))
	if ve&2 == 0 {
		goto b
	}
	jw = 16
	jx = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if jx != 0 {
		goto gs
	}
gt:
	jA = 0
gu:
	if jA != 0 {
		goto b
	}
	vi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jB = 16
	vj = *(*int32)(unsafe.Add(a, uint32(vi)+180))
	if vj != 0 {
		goto gv
	}
gw:
	jC = 488
gx:
	jD = *(*int32)(unsafe.Add(a, uint32(jC+l0)))
	if jD != 0 {
		goto gy
	}
gz:
	jG = 0
gA:
	if jG != 0 {
		goto b
	}
	vo = Fn22103(m, b+428, 9349833)
	a = m.M
	vp = m.ExcPending
	if vp != 0 {
		goto a
	}
	h = vo
	goto d
ce:
	u7 = *(*int32)(unsafe.Add(a, uint32(hD)+4))
	if u7 == 0 {
		goto b
	}
	jr = 7
	js = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if js != 0 {
		goto gB
	}
gC:
	jv = 0
gD:
	if jv != 0 {
		goto b
	}
	vb = *(*int32)(unsafe.Add(a, uint32(hD)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = vb
	vc = Fn22104(m, b+428, 9349786, b+96)
	a = m.M
	vd = m.ExcPending
	if vd != 0 {
		goto a
	}
	h = vc
	goto d
cd:
	jc = 33
	jd = 0
	je = *(*int32)(unsafe.Add(a, uint32(d)))
	uX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+62)))
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(uX)+uint32(_consts[56]))))
	jg = jf & jc
	jh = *(*int32)(unsafe.Add(a, uint32(je+jg<<2)))
	if jh == jd {
		goto gE
	}
	uY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	uZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dC = jg
	ji = jh
	jj = jd
gF:
	u0 = int32(*(*uint8)(unsafe.Add(a, uint32(dC+uY))))
	if u0 == jc {
		dF = ji
		goto bb
	}
	dD = 0
	dE = (dC + 1) & jf
	jk = *(*int32)(unsafe.Add(a, uint32(je+dE<<2)))
	if jk == dD {
		dF = dD
		goto bb
	}
	u1 = int32(*(*uint8)(unsafe.Add(a, uint32(dE+uZ))))
	jl = jj + 1
	if uint32(jl&255) <= uint32(u1) {
		dC = dE
		ji = jk
		jj = jl
		goto gF
	}
	dF = dD
bb:
	dG = dF
gG:
	if dG == 0 {
		goto b
	}
	jm = 15
	jn = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if jn != 0 {
		goto gH
	}
gI:
	jq = 0
gJ:
	if jq != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dG
	u5 = Fn22104(m, b+428, 9349800, b+80)
	a = m.M
	u6 = m.ExcPending
	if u6 != 0 {
		goto a
	}
	h = u5
	goto d
cc:
	i7 = 2
	i8 = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if i8 != 0 {
		goto gK
	}
gL:
	jb = 0
gM:
	if jb != 0 {
		goto b
	}
	uT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1031)))
	if uT&32 == 0 {
		goto b
	}
	uU = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = uU | 524288
	uV = Fn22103(m, b+428, 9349822)
	a = m.M
	uW = m.ExcPending
	if uW != 0 {
		goto a
	}
	h = uV
	goto d
cb:
	i2 = 6
	i3 = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if i3 != 0 {
		goto gN
	}
gO:
	i6 = 0
gP:
	if i6 != 0 {
		goto b
	}
	uO = Fn22103(m, b+428, 9350743)
	a = m.M
	uP = m.ExcPending
	if uP != 0 {
		goto a
	}
	h = uO
	goto d
ca:
	iN = 43
	iO = 0
	iP = *(*int32)(unsafe.Add(a, uint32(d)))
	uA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+62)))
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(uA)+uint32(_consts[56]))))
	iR = iQ & iN
	iS = *(*int32)(unsafe.Add(a, uint32(iP+iR<<2)))
	if iS == iO {
		goto gQ
	}
	uB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	uC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dy = iR
	iT = iS
	iU = iO
gR:
	uD = int32(*(*uint8)(unsafe.Add(a, uint32(dy+uB))))
	if uD == iN {
		dB = iT
		goto bc
	}
	dz = 0
	dA = (dy + 1) & iQ
	iV = *(*int32)(unsafe.Add(a, uint32(iP+dA<<2)))
	if iV == dz {
		dB = dz
		goto bc
	}
	uE = int32(*(*uint8)(unsafe.Add(a, uint32(dA+uC))))
	iW = iU + 1
	if uint32(iW&255) <= uint32(uE) {
		dy = dA
		iT = iV
		iU = iW
		goto gR
	}
	dB = dz
bc:
	bt = dB
gS:
	if bt == 0 {
		goto b
	}
	uF = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if uF == 0 {
		goto b
	}
	iX = 10
	iY = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if iY != 0 {
		goto gT
	}
gU:
	i1 = 0
gV:
	if i1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bt
	uJ = Fn22104(m, b+428, 9349760, b - -64)
	a = m.M
	uK = m.ExcPending
	if uK != 0 {
		goto a
	}
	h = uJ
	goto d
b9:
	ux = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2077)))
	if ux&2 == 0 {
		goto b
	}
	iM = *(*int32)(unsafe.Add(a, uint32(l0)+2056))
	if iM == 0 {
		goto b
	}
	uy = Fn22103(m, b+428, iM)
	a = m.M
	uz = m.ExcPending
	if uz != 0 {
		goto a
	}
	h = uy
	goto d
b8:
	iL = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	if iL == 0 {
		goto b
	}
	uv = Fn22103(m, b+428, iL)
	a = m.M
	uw = m.ExcPending
	if uw != 0 {
		goto a
	}
	h = uv
	goto d
b7:
	iK = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if iK == 0 {
		goto b
	}
	ut = Fn22103(m, b+428, iK)
	a = m.M
	uu = m.ExcPending
	if uu != 0 {
		goto a
	}
	h = ut
	goto d
b6:
	iI = *(*int32)(unsafe.Add(a, uint32(l0)+2060))
	if iI == 0 {
		goto b
	}
	iJ = Fn22103(m, b+428, iI)
	a = m.M
	uq = m.ExcPending
	if uq != 0 {
		goto a
	}
	if iJ != 0 {
		e = iJ
		f = b
		goto c
	}
	ur = Fn22102(m, b+428, 9350794, 2)
	a = m.M
	us = m.ExcPending
	if us != 0 {
		goto a
	}
	h = ur
	goto d
cp:
	hP = 0
	goto cr
cs:
	di = 0
	hQ = 53
	hR = *(*int32)(unsafe.Add(a, uint32(d)))
	to = int32(*(*uint8)(unsafe.Add(a, uint32(d)+62)))
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(to)+uint32(_consts[56]))))
	hT = hS & hQ
	hU = *(*int32)(unsafe.Add(a, uint32(hR+hT<<2)))
	if hU == di {
		goto gW
	}
	tp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	tq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dj = hT
	hV = hU
	hW = di
gX:
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(dj+tp))))
	if tr == hQ {
		dm = hV
		goto bd
	}
	dk = 0
	dl = (dj + 1) & hS
	hX = *(*int32)(unsafe.Add(a, uint32(hR+dl<<2)))
	if hX == dk {
		dm = dk
		goto bd
	}
	ts = int32(*(*uint8)(unsafe.Add(a, uint32(dl+tq))))
	hY = hW + 1
	if uint32(hY&255) <= uint32(ts) {
		dj = dl
		hV = hX
		hW = hY
		goto gX
	}
	dm = dk
bd:
	hZ = dm
gY:
	dn = di
	bs = hZ
	goto ct
gW:
	hZ = 0
	goto gY
cu:
	al = 27
	tu = *(*int32)(unsafe.Add(a, uint32(l0)+1904))
	r = Fn21949(m, tu)
	a = m.M
	tv = m.ExcPending
	if tv != 0 {
		goto a
	}
	if r == 0 {
		z = al
		goto h
	}
	do = *(*int32)(unsafe.Add(a, uint32(l0)+1540))
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(do)+22)))
	if tw&4 != 0 {
		goto ai
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(do)+4))
	if do+23 == h0 {
		goto ai
	}
	tx = Fn21952(m, r, 5, h0, 0)
	a = m.M
	ty = m.ExcPending
	if ty != 0 {
		goto a
	}
	if tx == 0 {
		goto ai
	}
	Fn21948(m, r)
	a = m.M
	tz = m.ExcPending
	if tz != 0 {
		goto a
	}
	z = al
	goto h
ai:
	h1 = 0
	tA = Fn21952(m, r, 9, h1, h1)
	a = m.M
	tB = m.ExcPending
	if tB != 0 {
		goto a
	}
	if tA != 0 {
		goto gZ
	}
	tD = *(*int32)(unsafe.Add(a, uint32(l0)+1540))
	tE = *(*int32)(unsafe.Add(a, uint32(tD)))
	if tE == 23804720 {
		goto g0
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+2052))
	if dp == 0 {
		goto E
	}
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+24)))
	if tL == 1 {
		goto E
	}
	tM = *(*int32)(unsafe.Add(a, uint32(dp)))
	h4 = Fn21952(m, r, 2, tM, 128)
	a = m.M
	tN = m.ExcPending
	if tN != 0 {
		goto a
	}
	if h4 == 0 {
		goto g1
	}
	h6 = h4
g2:
	Fn21948(m, r)
	a = m.M
	tR = m.ExcPending
	if tR != 0 {
		goto a
	}
	h7 = 3
	h8 = h6 - 5
	if uint32(h8) <= uint32(h7) {
		goto g3
	}
	h9 = h7
g4:
	z = h9
	goto h
gZ:
	Fn21948(m, r)
	a = m.M
	tC = m.ExcPending
	if tC != 0 {
		goto a
	}
	z = al
	goto h
E:
	tT = Fn21950(m, r, 0, b+448, 2)
	a = m.M
	tU = m.ExcPending
	if tU != 0 {
		goto a
	}
	Fn21948(m, r)
	a = m.M
	tV = m.ExcPending
	if tV != 0 {
		goto a
	}
	if tT != 0 {
		z = al
		goto h
	}
	ia = 53
	ib = 0
	ic = *(*int32)(unsafe.Add(a, uint32(d)))
	tW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+62)))
	id = int32(*(*uint8)(unsafe.Add(a, uint32(tW)+uint32(_consts[56]))))
	ie = id & ia
	ig = *(*int32)(unsafe.Add(a, uint32(ic+ie<<2)))
	if ig == ib {
		goto g5
	}
	tX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	tY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dq = ie
	ih = ig
	ii = ib
g6:
	tZ = int32(*(*uint8)(unsafe.Add(a, uint32(dq+tX))))
	if tZ == ia {
		dt = ih
		goto be
	}
	dr = 0
	ds = (dq + 1) & id
	ij = *(*int32)(unsafe.Add(a, uint32(ic+ds<<2)))
	if ij == dr {
		dt = dr
		goto be
	}
	t0 = int32(*(*uint8)(unsafe.Add(a, uint32(ds+tY))))
	ik = ii + 1
	if uint32(ik&255) <= uint32(t0) {
		dq = ds
		ih = ij
		ii = ik
		goto g6
	}
	dt = dr
be:
	il = dt
g7:
	if il != 0 {
		goto g8
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(b)+448))
	ix = t6
g9:
	iy = Fn22103(m, b+428, ix)
	a = m.M
	t7 = m.ExcPending
	if t7 != 0 {
		goto a
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(b)+448))
	t9 = *(*int32)(unsafe.Add(a, _consts[57]))
	m.T0[t9].(func(*base.Module, int32))(m, t8)
	a = m.M
	ua = m.ExcPending
	if ua != 0 {
		goto a
	}
	if iy != 0 {
		z = iy
		goto h
	}
	ub = *(*int32)(unsafe.Add(a, uint32(l0)+1540))
	uc = *(*int32)(unsafe.Add(a, uint32(ub)))
	if uc != 23804592 {
		goto p
	}
	ud = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1033)))
	if ud&8 == 0 {
		goto p
	}
	iz = Fn27955(m, bs)
	a = m.M
	if uint32(iz) < 7 {
		goto aj
	}
	iA = iz + bs
	iB = iA - 7
	ue = *(*int32)(unsafe.Add(a, uint32(iB)))
	uf = int32(*(*uint16)(unsafe.Add(a, uint32(iB+4))))
	if ue^1887007803|(uf^15717) != 0 {
		goto aj
	}
	ug = int32(*(*uint8)(unsafe.Add(a, uint32(iA-1))))
	uh = int32(*(*uint8)(unsafe.Add(a, uint32(ug)+uint32(_consts[60]))))
	iC = uh - 65
	if 8 < uint32(iC) {
		goto aj
	}
	if int32(1)<<(uint(iC)%32)&265 != 0 {
		goto p
	}
aj:
	ui = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	if ui&8192 != 0 {
		goto ha
	}
	iD = 105
hb:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iD
	iE = Fn22104(m, b+428, 8989019, b+32)
	a = m.M
	uj = m.ExcPending
	if uj != 0 {
		goto a
	}
	if iE != 0 {
		z = iE
		goto h
	}
	goto p
g0:
	h2 = 0
	tF = Fn21952(m, r, 2, h2, h2)
	a = m.M
	tG = m.ExcPending
	if tG != 0 {
		goto a
	}
	if tF != 0 {
		goto hc
	}
	h3 = 0
	tI = Fn21952(m, r, 3, h3, h3)
	a = m.M
	tJ = m.ExcPending
	if tJ != 0 {
		goto a
	}
	if tI == 0 {
		goto E
	}
	Fn21948(m, r)
	a = m.M
	tK = m.ExcPending
	if tK != 0 {
		goto a
	}
	z = al
	goto h
hc:
	Fn21948(m, r)
	a = m.M
	tH = m.ExcPending
	if tH != 0 {
		goto a
	}
	z = al
	goto h
g1:
	tO = *(*int32)(unsafe.Add(a, uint32(l0)+2052))
	tP = *(*int32)(unsafe.Add(a, uint32(tO)+4))
	h5 = Fn21952(m, r, 3, tP, 128)
	a = m.M
	tQ = m.ExcPending
	if tQ != 0 {
		goto a
	}
	if h5 == 0 {
		goto E
	}
	h6 = h5
	goto g2
g3:
	tS = int32(*(*uint8)(unsafe.Add(a, uint32(h8)+uint32(_consts[73]))))
	h9 = tS
	goto g4
g5:
	il = 0
	goto g7
g8:
	im = 53
	in = 0
	io = *(*int32)(unsafe.Add(a, uint32(d)))
	t1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+62)))
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(t1)+uint32(_consts[56]))))
	iq = ip & im
	ir = *(*int32)(unsafe.Add(a, uint32(io+iq<<2)))
	if ir == in {
		goto hd
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	du = iq
	is = ir
	it = in
he:
	t4 = int32(*(*uint8)(unsafe.Add(a, uint32(du+t2))))
	if t4 == im {
		dx = is
		goto bf
	}
	dv = 0
	dw = (du + 1) & ip
	iu = *(*int32)(unsafe.Add(a, uint32(io+dw<<2)))
	if iu == dv {
		dx = dv
		goto bf
	}
	t5 = int32(*(*uint8)(unsafe.Add(a, uint32(dw+t3))))
	iv = it + 1
	if uint32(iv&255) <= uint32(t5) {
		du = dw
		is = iu
		it = iv
		goto he
	}
	dx = dv
bf:
	iw = dx
hf:
	ix = iw
	goto g9
hd:
	iw = 0
	goto hf
ha:
	iD = 97
	goto hb
cv:
	un = *(*int32)(unsafe.Add(a, uint32(iG<<2)+uint32(_consts[74])))
	iH = un
	goto cw
gQ:
	bt = 0
	goto gS
gT:
	bu = iY
hg:
	uG = *(*int32)(unsafe.Add(a, uint32(bu)))
	uH = Fn21887(m, uG, 8469652, iX)
	a = m.M
	if uH != 0 {
		goto hh
	}
hi:
	i0 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if i0 != 0 {
		bu = i0
		goto hg
	}
	goto gU
hh:
	iZ = *(*int32)(unsafe.Add(a, uint32(bu)))
	uI = int32(*(*uint8)(unsafe.Add(a, uint32(iZ+iX))))
	if uI&254 == 58 {
		i1 = iZ
		goto gV
	}
	goto hi
gN:
	bv = i3
hj:
	uL = *(*int32)(unsafe.Add(a, uint32(bv)))
	uM = Fn21887(m, uL, 8453892, i2)
	a = m.M
	if uM != 0 {
		goto hk
	}
hl:
	i5 = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if i5 != 0 {
		bv = i5
		goto hj
	}
	goto gO
hk:
	i4 = *(*int32)(unsafe.Add(a, uint32(bv)))
	uN = int32(*(*uint8)(unsafe.Add(a, uint32(i4+i2))))
	if uN&254 == 58 {
		i6 = i4
		goto gP
	}
	goto hl
gK:
	bw = i8
hm:
	uQ = *(*int32)(unsafe.Add(a, uint32(bw)))
	uR = Fn21887(m, uQ, 9105212, i7)
	a = m.M
	if uR != 0 {
		goto hn
	}
ho:
	ja = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if ja != 0 {
		bw = ja
		goto hm
	}
	goto gL
hn:
	i9 = *(*int32)(unsafe.Add(a, uint32(bw)))
	uS = int32(*(*uint8)(unsafe.Add(a, uint32(i9+i7))))
	if uS&254 == 58 {
		jb = i9
		goto gM
	}
	goto ho
gE:
	dG = 0
	goto gG
gH:
	bx = jn
hp:
	u2 = *(*int32)(unsafe.Add(a, uint32(bx)))
	u3 = Fn21887(m, u2, 8763003, jm)
	a = m.M
	if u3 != 0 {
		goto hq
	}
hr:
	jp = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if jp != 0 {
		bx = jp
		goto hp
	}
	goto gI
hq:
	jo = *(*int32)(unsafe.Add(a, uint32(bx)))
	u4 = int32(*(*uint8)(unsafe.Add(a, uint32(jo+jm))))
	if u4&254 == 58 {
		jq = jo
		goto gJ
	}
	goto hr
gB:
	by = js
hs:
	u8 = *(*int32)(unsafe.Add(a, uint32(by)))
	u9 = Fn21887(m, u8, 8602379, jr)
	a = m.M
	if u9 != 0 {
		goto ht
	}
hu:
	ju = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if ju != 0 {
		by = ju
		goto hs
	}
	goto gC
ht:
	jt = *(*int32)(unsafe.Add(a, uint32(by)))
	va = int32(*(*uint8)(unsafe.Add(a, uint32(jt+jr))))
	if va&254 == 58 {
		jv = jt
		goto gD
	}
	goto hu
gs:
	bz = jx
hv:
	vf = *(*int32)(unsafe.Add(a, uint32(bz)))
	vg = Fn21887(m, vf, 8654459, jw)
	a = m.M
	if vg != 0 {
		goto hw
	}
hx:
	jz = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if jz != 0 {
		bz = jz
		goto hv
	}
	goto gt
hw:
	jy = *(*int32)(unsafe.Add(a, uint32(bz)))
	vh = int32(*(*uint8)(unsafe.Add(a, uint32(jy+jw))))
	if vh&254 == 58 {
		jA = jy
		goto gu
	}
	goto hx
gv:
	vk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1029)))
	if vk&16 != 0 {
		jC = 712
		goto gx
	}
	goto gw
gy:
	bA = jD
hy:
	vl = *(*int32)(unsafe.Add(a, uint32(bA)))
	vm = Fn21887(m, vl, 8654459, jB)
	a = m.M
	if vm != 0 {
		goto hz
	}
hA:
	jF = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if jF != 0 {
		bA = jF
		goto hy
	}
	goto gz
hz:
	jE = *(*int32)(unsafe.Add(a, uint32(bA)))
	vn = int32(*(*uint8)(unsafe.Add(a, uint32(jE+jB))))
	if vn&254 == 58 {
		jG = jE
		goto gA
	}
	goto hA
gm:
	bB = jI
hB:
	vq = *(*int32)(unsafe.Add(a, uint32(bB)))
	vr = Fn21887(m, vq, 8763167, jH)
	a = m.M
	if vr != 0 {
		goto hC
	}
hD:
	jK = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if jK != 0 {
		bB = jK
		goto hB
	}
	goto gn
hC:
	jJ = *(*int32)(unsafe.Add(a, uint32(bB)))
	vs = int32(*(*uint8)(unsafe.Add(a, uint32(jJ+jH))))
	if vs&254 == 58 {
		bC = jJ
		goto gp
	}
	goto hD
gq:
	jL = 18
	bD = 7
	R = 0
	vt = m.G0
	p = vt - 32
	m.G0 = p
	vu = Fn21887(m, bC, 9157520, jL)
	a = m.M
	if vu == R {
		I = R
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = bC + jL
	vv = Fn22131(m, p+28, p+20, 9350794)
	a = m.M
	if vv != 0 {
		I = R
		goto l
	}
	Fn22132(m, p+20)
	a = m.M
	jM = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if uint32(jM) < uint32(bD) {
		I = R
		goto l
	}
	jN = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = jN
	dH = jN
	bE = jM
hE:
	vw = Fn21887(m, dH, 8929032, bD)
	a = m.M
	if vw == 0 {
		goto ak
	}
	vx = *(*int32)(unsafe.Add(a, uint32(p)+28))
	oH = int64(*(*uint8)(unsafe.Add(a, uint32(vx+bD))))
	if 44 < uint64(oH) {
		goto ak
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(17596481021441))>>(uint(oH)%64)))&1 == 0 {
		goto ak
	}
	I = 1
l:
	m.G0 = p + 32
	vB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	dI = vB & 32767
	if I != 0 {
		goto hF
	}
	jS = 0
hG:
	vC = dI | jS
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(vC)
	if uint32(o) < 20 {
		goto b
	}
	if I == 0 {
		goto b
	}
	vD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if vD&8 == 0 {
		dJ = dI
		goto bg
	}
	jT = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if jT != 0 {
		goto hH
	}
hI:
	Fn21450(m, l0, 8607513, 0)
	a = m.M
	vF = m.ExcPending
	if vF != 0 {
		goto a
	}
	vG = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	dJ = vG & 32767
bg:
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(dJ)
	goto b
hJ:
	I = R
	goto l
ak:
	vy = Fn22117(m, p+28, p+12, bE, 44)
	a = m.M
	if vy != 0 {
		I = R
		goto l
	}
	vz = Fn22121(m, p+28, 44)
	a = m.M
	if vz != 0 {
		I = R
		goto l
	}
hK:
	jO = p + 28
	Fn22127(m, jO)
	a = m.M
	vA = Fn22121(m, jO, 44)
	a = m.M
	if vA == 0 {
		goto hK
	}
	jP = *(*int32)(unsafe.Add(a, uint32(p)+28))
	jQ = jP - dH
	if uint32(bE) < uint32(jQ) {
		I = R
		goto l
	}
	jR = bE - jQ
	if uint32(bD) <= uint32(jR) {
		dH = jP
		bE = jR
		goto hE
	}
	goto hJ
hF:
	jS = -32768
	goto hG
hH:
	vE = *(*int32)(unsafe.Add(a, uint32(jT)+4))
	if vE <= 0 {
		dJ = dI
		goto bg
	}
	goto hI
hL:
	vL = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	vM = vL&32767 | hC
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(vM)
	if 19 < uint32(o) {
		goto b
	}
	vN = Fn22103(m, b+428, 9350031)
	a = m.M
	vO = m.ExcPending
	if vO != 0 {
		goto a
	}
	h = vN
	goto d
gr:
	if 10 < uint32(o) {
		goto hL
	}
	Fn21447(m, l0, 9210627, 0)
	a = m.M
	vI = m.ExcPending
	if vI != 0 {
		goto a
	}
	x = 25
	t = b
	goto e
gj:
	bF = jV
hM:
	vR = *(*int32)(unsafe.Add(a, uint32(bF)))
	vS = Fn21887(m, vR, 8915821, jU)
	a = m.M
	if vS != 0 {
		goto hN
	}
hO:
	jX = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	if jX != 0 {
		bF = jX
		goto hM
	}
	goto gk
hN:
	jW = *(*int32)(unsafe.Add(a, uint32(bF)))
	vT = int32(*(*uint8)(unsafe.Add(a, uint32(jW+jU))))
	if vT&254 == 58 {
		jY = jW
		goto gl
	}
	goto hO
f8:
	v6 = *(*int32)(unsafe.Add(a, uint32(k)+92))
	v7 = *(*int32)(unsafe.Add(a, _consts[57]))
	m.T0[v7].(func(*base.Module, int32))(m, v6)
	a = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		goto a
	}
	bI = 2
	goto ah
f9:
	if aM != 0 {
		goto hP
	}
hQ:
	wa = 0
	*(*uint8)(unsafe.Add(a, uint32(dO+aM))) = uint8(wa)
	goto ga
hP:
	base.MemoryCopy(m, dO, v9, aM)
	goto hQ
gc:
	bH = j7
hR:
	wf = *(*int32)(unsafe.Add(a, uint32(bH)))
	wg = Fn21887(m, wf, dQ, j6)
	a = m.M
	if wg != 0 {
		goto hS
	}
hT:
	j9 = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	if j9 != 0 {
		bH = j9
		goto hR
	}
	goto gd
hS:
	j8 = *(*int32)(unsafe.Add(a, uint32(bH)))
	wh = int32(*(*uint8)(unsafe.Add(a, uint32(j8+j6))))
	if wh&254 == 58 {
		ka = j8
		goto ge
	}
	goto hT
gf:
	wi = *(*int32)(unsafe.Add(a, uint32(bG+4)))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = wi
	*(*int32)(unsafe.Add(a, uint32(k))) = dQ
	wj = Fn22104(m, b+428, 9349777, k)
	a = m.M
	wk = m.ExcPending
	if wk != 0 {
		goto a
	}
	dR = wj
	goto gg
gh:
	if uint32(dP) < 2 {
		bG = bG + 8
		dP = dP + 1
		goto gb
	}
	goto gi
fb:
	kl = 0
	goto fd
fe:
	bJ = kn
hU:
	wt = *(*int32)(unsafe.Add(a, uint32(bJ)))
	wu = Fn21887(m, wt, 8842163, km)
	a = m.M
	if wu != 0 {
		goto hV
	}
hW:
	kp = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	if kp != 0 {
		bJ = kp
		goto hU
	}
	goto ff
hV:
	ko = *(*int32)(unsafe.Add(a, uint32(bJ)))
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(ko+km))))
	if wv&254 == 58 {
		kq = ko
		goto fg
	}
	goto hW
fh:
	kr = 1
	goto fi
fj:
	kC = 0
	goto fl
fm:
	d0 = 0
	av = d0
	eC = d0
	ae = d0
	goto a0
fn:
	wG = *(*int32)(unsafe.Add(a, uint32(l0)+1540))
	wH = *(*int32)(unsafe.Add(a, uint32(wG)+4))
	i = wH
	goto fo
fp:
	kN = 26
	goto ft
fq:
	d3 = bO
	goto fr
fu:
	wQ = int32(*(*uint8)(unsafe.Add(a, uint32(kO)+440)))
	if wQ&2 != 0 {
		kP = 0
		goto fw
	}
	goto fv
fx:
	d8 = base.B2i32(wU|i == 0)
	goto a3
fy:
	d6 = 8438661
	d7 = i
	kR = kQ
hX:
	wV = int32(*(*uint8)(unsafe.Add(a, uint32(kR)+uint32(_consts[60]))))
	wW = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	wX = int32(*(*uint8)(unsafe.Add(a, uint32(wW)+uint32(_consts[60]))))
	if wV != wX {
		goto hY
	}
	kS = 1
	kT = d7 + kS
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(d6))))
	if kU != 0 {
		d6 = d6 + kS
		d7 = kT
		kR = kU
		goto hX
	}
	kV = kT
	goto fz
hY:
	d8 = 0
	goto a3
fV:
	Fn21570(m, g)
	a = m.M
	xx = m.ExcPending
	if xx != 0 {
		goto a
	}
	ar = 27
	goto Y
hZ:
	if J == 0 {
		goto a4
	}
	ad = J
	goto C
k:
	lr = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	if lr != 0 {
		eb = lr
		S = J
		goto fA
	}
	goto hZ
a5:
	k5 = 0
	bV = base.B2i32(an|ao == k5) & base.B2i32(T != k5)
	goto ac
fB:
	bS = ao
	bT = bQ
	bU = T
	goto ab
fC:
	bS = ao
	bT = bQ
	bU = T
	goto ab
fE:
	bV = 0
	goto ac
fF:
	bV = 1
	goto ac
a6:
	ek = base.B2i32(i|bW == 0)
	goto a7
fG:
	ei = i + 1
	ej = bW
	k9 = k8
h0:
	xb = int32(*(*uint8)(unsafe.Add(a, uint32(k9)+uint32(_consts[60]))))
	xc = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	xd = int32(*(*uint8)(unsafe.Add(a, uint32(xc)+uint32(_consts[60]))))
	if xb != xd {
		goto h1
	}
	la = 1
	lb = ej + la
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	if lc != 0 {
		ei = ei + la
		ej = lb
		k9 = lc
		goto h0
	}
	ld = lb
	goto fH
h1:
	ek = 0
	goto a7
fI:
	aQ = 9215187
	goto fJ
fK:
	lm = 0
	goto fO
fL:
	lk = aQ
	ll = 0
	goto fN
fP:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	goto a8
fQ:
	lo = eo
	goto fR
bh:
	*(*int32)(unsafe.Add(a, uint32(eo))) = v
	goto a8
h2:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	goto bh
fS:
	lp = *(*int32)(unsafe.Add(a, uint32(eo)))
	if lp == 0 {
		goto h2
	}
	*(*int32)(unsafe.Add(a, uint32(lp)+8)) = v
	goto bh
fT:
	xl = *(*int32)(unsafe.Add(a, uint32(lq)+4))
	if xl <= 0 {
		ad = ac
		goto C
	}
	goto fU
fW:
	ep = ls
	eq = aS
h3:
	xp = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	*(*int32)(unsafe.Add(a, uint32(eq))) = xp
	lt = *(*int32)(unsafe.Add(a, uint32(ep)+12))
	if lt != 0 {
		ep = lt
		eq = eq + 4
		goto h3
	}
	goto fX
fZ:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	goto a9
f0:
	lx = es
	goto f1
bi:
	*(*int32)(unsafe.Add(a, uint32(es))) = w
	goto a9
h4:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	goto bi
f2:
	ly = *(*int32)(unsafe.Add(a, uint32(es)))
	if ly == 0 {
		goto h4
	}
	*(*int32)(unsafe.Add(a, uint32(ly)+8)) = w
	goto bi
f3:
	et = lA
	D = C
	b2 = 8
h5:
	eu = *(*int32)(unsafe.Add(a, uint32(et)+4))
	lB = *(*int32)(unsafe.Add(a, uint32(eu)+36))
	if lB != 0 {
		goto h6
	}
	ey = D
	lJ = b2
h7:
	lK = *(*int32)(unsafe.Add(a, uint32(et)+12))
	if lK != 0 {
		et = lK
		D = ey
		b2 = lJ
		goto h5
	}
	lL = ey
	lM = 0
	goto f4
h6:
	if D == 0 {
		goto h8
	}
	ev = lB
h9:
	ew = *(*int32)(unsafe.Add(a, uint32(eu)+32))
	xB = Fn27955(m, ew)
	a = m.M
	xC = Fn27955(m, ev)
	a = m.M
	lE = xB + xC + 1
	if 8190 <= uint32(lE+b2) {
		goto ia
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ew
	if D != 0 {
		goto ib
	}
	lG = 9355702
ic:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = lG
	lH = Fn22104(m, b+428, 8560018, b+160)
	a = m.M
	xG = m.ExcPending
	if xG != 0 {
		goto a
	}
	if lH != 0 {
		goto id
	}
	if D != 0 {
		goto ie
	}
	lI = 0
ig:
	ey = D + 1
	lJ = lI + b2 + lE
	goto h7
h8:
	lC = Fn22102(m, b+428, 9296839, 8)
	a = m.M
	xz = m.ExcPending
	if xz != 0 {
		goto a
	}
	if lC == 0 {
		xA = *(*int32)(unsafe.Add(a, uint32(eu)+36))
		ev = xA
		goto h9
	}
	lD = 0
	as = lC
	at = lD
	au = lD
	goto r
ia:
	b3 = 0
	ex = 1
	xD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if xD&8 == b3 {
		as = b3
		at = ex
		au = D
		goto r
	}
	lF = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if lF == 0 {
		goto ih
	}
	xE = *(*int32)(unsafe.Add(a, uint32(lF)+4))
	if !(0 < xE) {
		as = b3
		at = ex
		au = D
		goto r
	}
ih:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ew
	Fn21450(m, l0, 8461556, b+144)
	a = m.M
	xF = m.ExcPending
	if xF != 0 {
		goto a
	}
	as = b3
	at = ex
	au = D
	goto r
ib:
	lG = 9295316
	goto ic
id:
	as = lH
	at = 0
	au = D
	goto r
ie:
	lI = 2
	goto ig
f5:
	lO = 9295316
	goto f6
e3:
	eD = 0
	goto e4
e5:
	Fn21447(m, l0, 9103288, 0)
	a = m.M
	xS = m.ExcPending
	if xS != 0 {
		goto a
	}
	aT = eD
	goto B
e6:
	b6 = lT
ii:
	xU = *(*int32)(unsafe.Add(a, uint32(b6)))
	xV = Fn21887(m, xU, lR, lS)
	a = m.M
	if xV != 0 {
		goto ij
	}
ik:
	lV = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if lV != 0 {
		b6 = lV
		goto ii
	}
	goto e7
ij:
	lU = *(*int32)(unsafe.Add(a, uint32(b6)))
	xW = int32(*(*uint8)(unsafe.Add(a, uint32(lU+lS))))
	if xW&254 == 58 {
		lW = lU
		goto e8
	}
	goto ik
e9:
	lY = lX - 1
	goto fa
e1:
	eI = l3
il:
	b7 = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b7
	eJ = c + 12
	eK = c + 16
	eL = Fn27955(m, b7)
	a = m.M
	yd = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int64)(unsafe.Add(a, uint32(eK))) = 0
	aU = 0
im:
	l4 = aU + yd
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if l5 == 0 {
		goto bj
	}
	if l5 == 59 {
		goto bj
	}
	l6 = 1
	l7 = aU + l6
	if uint32(l7) <= uint32(eL) {
		aU = l7
		goto im
	}
	l8 = l6
in:
	l9 = l8
io:
	if l9 != 0 {
		goto F
	}
	ma = c + 12
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	yf = int32(*(*uint8)(unsafe.Add(a, uint32(mb))))
	if yf == 59 {
		goto ip
	}
	mc = 5
iq:
	if mc != 0 {
		goto F
	}
	md = c + 12
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	yg = int32(*(*uint8)(unsafe.Add(a, uint32(me))))
	if yg == 0 {
		goto ir
	}
	mf = 5
is:
	if mf != 0 {
		goto F
	}
	yh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	yi = *(*int32)(unsafe.Add(a, uint32(c)+20))
	yj = Fn27941(m, yh, 58, yi)
	a = m.M
	if yj != 0 {
		goto F
	}
	mA = 1
it:
	ay = c + 16
	mB = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if mB == 0 {
		goto al
	}
	ys = *(*int32)(unsafe.Add(a, uint32(ay)))
	ca = mB - 1
	eR = ys
iu:
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(eR))))
	if base.B2i32(mC != 32)&base.B2i32(mC != 9) == 0 {
		goto iv
	}
	yt = *(*int32)(unsafe.Add(a, uint32(ay)))
	cb = ca
iw:
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(cb+yt))))
	if base.B2i32(mG != 32)&base.B2i32(mG != 9) != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = cb
	mH = cb - 1
	if mH != -1 {
		cb = mH
		goto iw
	}
al:
	yu = *(*int32)(unsafe.Add(a, uint32(l0)+2060))
	if yu != 0 {
		goto ix
	}
iy:
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2075)))
	if mM == 2 {
		goto iz
	}
	mR = mM
iA:
	if mR&255 == 3 {
		goto iB
	}
iC:
	yF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if yF&2 != 0 {
		goto iD
	}
iE:
	m0 = c + 16
	m1 = 8654465
	m2 = Fn27955(m, m1)
	a = m.M
	yJ = *(*int32)(unsafe.Add(a, uint32(m0)+4))
	if m2 == yJ {
		goto iF
	}
	m3 = 0
iG:
	if m3 != 0 {
		goto g
	}
	if base.B2i32(o < 20) == 0 {
		goto iH
	}
iI:
	m8 = c + 16
	m9 = 8655688
	na = Fn27955(m, m9)
	a = m.M
	yP = *(*int32)(unsafe.Add(a, uint32(m8)+4))
	if na == yP {
		goto iJ
	}
	nb = 0
iK:
	if nb == 0 {
		goto iL
	}
iM:
	yV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1031)))
	if yV&64 != 0 {
		goto iN
	}
	yW = *(*int32)(unsafe.Add(a, uint32(l0)+1536))
	yX = *(*int32)(unsafe.Add(a, uint32(l0)+1540))
	yY = Fn21689(m, yW, yX)
	a = m.M
	ng = yY
iO:
	if ng == 0 {
		goto g
	}
iP:
	if mA != 0 {
		goto iQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b7
	y4 = Fn22104(m, eF, 9349817, c)
	a = m.M
	y5 = m.ExcPending
	if y5 != 0 {
		goto a
	}
	eS = y4
iR:
	if eS != 0 {
		eT = eS
		goto aX
	}
g:
	ni = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	if ni != 0 {
		eI = ni
		goto il
	}
	goto e2
F:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b7
	eM = c + 12
	eN = c + 16
	yk = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int64)(unsafe.Add(a, uint32(eN))) = 0
	aV = 0
iS:
	mg = aV + yk
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(mg))))
	if mh == 0 {
		goto bk
	}
	if mh == 58 {
		goto bk
	}
	mi = 1
	mj = aV + mi
	if uint32(mj) <= uint32(eL) {
		aV = mj
		goto iS
	}
	mk = mi
iT:
	ml = mk
iU:
	if ml != 0 {
		goto g
	}
	mm = c + 12
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	ym = int32(*(*uint8)(unsafe.Add(a, uint32(mn))))
	if ym == 58 {
		goto iV
	}
	mo = 5
iW:
	if mo != 0 {
		goto g
	}
	eO = c + 12
	eP = c + 4
	yn = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int64)(unsafe.Add(a, uint32(eP))) = 0
	aW = 0
iX:
	mp = aW + yn
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(mp))))
	if int32(1)<<(uint(mq)%32)&9217 != 0 {
		goto iY
	}
	mr = 0
iZ:
	if mr == 0 {
		goto i0
	}
	if aW == 0 {
		goto bl
	}
	yo = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = yo
	*(*int32)(unsafe.Add(a, uint32(eP)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(eO))) = mp
bl:
	ax = c + 4
	mt = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if mt == 0 {
		goto am
	}
	yp = *(*int32)(unsafe.Add(a, uint32(ax)))
	b8 = mt - 1
	eQ = yp
i1:
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	if base.B2i32(mu != 32)&base.B2i32(mu != 9) == 0 {
		goto i2
	}
	yq = *(*int32)(unsafe.Add(a, uint32(ax)))
	b9 = b8
i3:
	my = int32(*(*uint8)(unsafe.Add(a, uint32(b9+yq))))
	if base.B2i32(my != 32)&base.B2i32(my != 9) != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = b9
	mz = b9 - 1
	if mz != -1 {
		b9 = mz
		goto i3
	}
am:
	yr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if yr == 0 {
		goto g
	}
	mA = 0
	goto it
i4:
	if aU == 0 {
		goto i5
	}
	ye = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = ye
	*(*int32)(unsafe.Add(a, uint32(eK)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(eJ))) = l4
	l8 = 0
	goto in
bj:
	goto i4
i5:
	l9 = 2
	goto io
ip:
	*(*int32)(unsafe.Add(a, uint32(ma))) = mb + 1
	mc = 0
	goto iq
ir:
	*(*int32)(unsafe.Add(a, uint32(md))) = me + 1
	mf = 0
	goto is
i6:
	if aV == 0 {
		goto i7
	}
	yl = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = yl
	*(*int32)(unsafe.Add(a, uint32(eN)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(eM))) = mg
	mk = 0
	goto iT
bk:
	goto i6
i7:
	ml = 2
	goto iU
iV:
	*(*int32)(unsafe.Add(a, uint32(mm))) = mn + 1
	mo = 0
	goto iW
iY:
	mr = base.B2i32(uint32(mq) <= 13)
	goto iZ
i0:
	ms = aW + 1
	if uint32(ms) <= uint32(eL) {
		aW = ms
		goto iX
	}
	goto bl
i2:
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = b8
	mv = 1
	mw = eQ + mv
	*(*int32)(unsafe.Add(a, uint32(ax))) = mw
	mx = b8 - mv
	if mx != -1 {
		b8 = mx
		eQ = mw
		goto i1
	}
	goto am
iv:
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = ca
	mD = 1
	mE = eR + mD
	*(*int32)(unsafe.Add(a, uint32(ay))) = mE
	mF = ca - mD
	if mF != -1 {
		ca = mF
		eR = mE
		goto iu
	}
	goto al
ix:
	mI = c + 16
	mJ = 8439367
	mK = Fn27955(m, mJ)
	a = m.M
	yv = *(*int32)(unsafe.Add(a, uint32(mI)+4))
	if mK == yv {
		goto i8
	}
	mL = 0
i9:
	if mL != 0 {
		goto g
	}
	goto iy
i8:
	yw = *(*int32)(unsafe.Add(a, uint32(mI)))
	yx = Fn21887(m, yw, mJ, mK)
	a = m.M
	mL = base.B2i32(yx != 0)
	goto i9
iz:
	mN = c + 16
	mO = 8815322
	mP = Fn27955(m, mO)
	a = m.M
	yy = *(*int32)(unsafe.Add(a, uint32(mN)+4))
	if mP == yy {
		goto ja
	}
	mQ = 0
jb:
	if mQ != 0 {
		goto g
	}
	yB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2075)))
	mR = yB
	goto iA
ja:
	yz = *(*int32)(unsafe.Add(a, uint32(mN)))
	yA = Fn21887(m, yz, mO, mP)
	a = m.M
	mQ = base.B2i32(yA != 0)
	goto jb
iB:
	mS = c + 16
	mT = 8815322
	mU = Fn27955(m, mT)
	a = m.M
	yC = *(*int32)(unsafe.Add(a, uint32(mS)+4))
	if mU == yC {
		goto jc
	}
	mV = 0
jd:
	if mV != 0 {
		goto g
	}
	goto iC
jc:
	yD = *(*int32)(unsafe.Add(a, uint32(mS)))
	yE = Fn21887(m, yD, mT, mU)
	a = m.M
	mV = base.B2i32(yE != 0)
	goto jd
iD:
	mW = c + 16
	mX = 8737307
	mY = Fn27955(m, mX)
	a = m.M
	yG = *(*int32)(unsafe.Add(a, uint32(mW)+4))
	if mY == yG {
		goto je
	}
	mZ = 0
jf:
	if mZ != 0 {
		goto g
	}
	goto iE
je:
	yH = *(*int32)(unsafe.Add(a, uint32(mW)))
	yI = Fn21887(m, yH, mX, mY)
	a = m.M
	mZ = base.B2i32(yI != 0)
	goto jf
iF:
	yK = *(*int32)(unsafe.Add(a, uint32(m0)))
	yL = Fn21887(m, yK, m1, m2)
	a = m.M
	m3 = base.B2i32(yL != 0)
	goto iG
iH:
	m4 = c + 16
	m5 = 8763167
	m6 = Fn27955(m, m5)
	a = m.M
	yM = *(*int32)(unsafe.Add(a, uint32(m4)+4))
	if m6 == yM {
		goto jg
	}
	m7 = 0
jh:
	if m7 != 0 {
		goto g
	}
	goto iI
jg:
	yN = *(*int32)(unsafe.Add(a, uint32(m4)))
	yO = Fn21887(m, yN, m5, m6)
	a = m.M
	m7 = base.B2i32(yO != 0)
	goto jh
iJ:
	yQ = *(*int32)(unsafe.Add(a, uint32(m8)))
	yR = Fn21887(m, yQ, m9, na)
	a = m.M
	nb = base.B2i32(yR != 0)
	goto iK
iL:
	nc = c + 16
	nd = 8842163
	ne = Fn27955(m, nd)
	a = m.M
	yS = *(*int32)(unsafe.Add(a, uint32(nc)+4))
	if ne == yS {
		goto ji
	}
	nf = 0
jj:
	if nf == 0 {
		goto iP
	}
	goto iM
ji:
	yT = *(*int32)(unsafe.Add(a, uint32(nc)))
	yU = Fn21887(m, yT, nd, ne)
	a = m.M
	nf = base.B2i32(yU != 0)
	goto jj
iN:
	ng = 1
	goto iO
iQ:
	yZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	nh = Fn22102(m, eF, yZ, y0)
	a = m.M
	y1 = m.ExcPending
	if y1 != 0 {
		goto a
	}
	if nh != 0 {
		eT = nh
		goto aX
	}
	y2 = Fn22102(m, eF, 9350581, 3)
	a = m.M
	y3 = m.ExcPending
	if y3 != 0 {
		goto a
	}
	eS = y2
	goto iR
eK:
	y7 = m.G0
	az = y7 - 16
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = 0
	nk = Fn21830(m, az+12, l0, 23802872, 1)
	a = m.M
	y8 = m.ExcPending
	if y8 != 0 {
		goto a
	}
	if nk == 0 {
		goto jk
	}
	cc = nk
jl:
	if cc == 0 {
		goto bm
	}
	nl = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if nl == 0 {
		goto bm
	}
	Fn21831(m, l0, nl)
	a = m.M
	zc = m.ExcPending
	if zc != 0 {
		goto a
	}
bm:
	m.G0 = az + 16
	if cc != 0 {
		e = cc
		f = b
		goto c
	}
	goto eL
jk:
	y9 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	za = Fn21834(m, l0, y9)
	a = m.M
	zb = m.ExcPending
	if zb != 0 {
		goto a
	}
	cc = za
	goto jl
eM:
	if 0 <= H {
		goto jm
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+1088)) = 0
	zg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	zh = zg & -3
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(zh)
jn:
	goto b
jm:
	*(*int64)(unsafe.Add(a, uint32(l0)+1088)) = H
	ze = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	zf = ze | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(zf)
	goto jn
eN:
	nm = 14
	nn = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if nn != 0 {
		goto jo
	}
jp:
	nq = 0
jq:
	if nq != 0 {
		goto U
	}
	goto eO
jo:
	cd = nn
jr:
	zk = *(*int32)(unsafe.Add(a, uint32(cd)))
	zl = Fn21887(m, zk, 8737307, nm)
	a = m.M
	if zl != 0 {
		goto js
	}
jt:
	np = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	if np != 0 {
		cd = np
		goto jr
	}
	goto jp
js:
	no = *(*int32)(unsafe.Add(a, uint32(cd)))
	zm = int32(*(*uint8)(unsafe.Add(a, uint32(no+nm))))
	if zm&254 == 58 {
		nq = no
		goto jq
	}
	goto jt
eQ:
	ce = nx
ju:
	zq = *(*int32)(unsafe.Add(a, uint32(ce)))
	zr = Fn21887(m, zq, 8815322, nw)
	a = m.M
	if zr != 0 {
		goto jv
	}
jw:
	nz = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	if nz != 0 {
		ce = nz
		goto ju
	}
	goto eR
jv:
	ny = *(*int32)(unsafe.Add(a, uint32(ce)))
	zs = int32(*(*uint8)(unsafe.Add(a, uint32(ny+nw))))
	if zs&254 == 58 {
		nA = ny
		goto eS
	}
	goto jw
eW:
	nJ = 7
	ch = 12
	U = 0
	zM = m.G0
	q = zM - 32
	m.G0 = q
	zN = Fn21887(m, cg, 9156872, nJ)
	a = m.M
	if zN == U {
		V = U
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = cg + nJ
	zO = Fn22131(m, q+28, q+20, 9350794)
	a = m.M
	if zO != 0 {
		V = U
		goto m
	}
	Fn22132(m, q+20)
	a = m.M
	nK = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if uint32(nK) < uint32(ch) {
		V = U
		goto m
	}
	nL = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = nL
	eV = nL
	ci = nK
jx:
	zP = Fn21887(m, eV, 8779938, ch)
	a = m.M
	if zP == 0 {
		goto an
	}
	zQ = *(*int32)(unsafe.Add(a, uint32(q)+28))
	oJ = int64(*(*uint8)(unsafe.Add(a, uint32(zQ+ch))))
	if 44 < uint64(oJ) {
		goto an
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(17596481021441))>>(uint(oJ)%64)))&1 == 0 {
		goto an
	}
	V = 1
m:
	m.G0 = q + 32
	if 0 <= H {
		goto jy
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+1088)) = 0
	zW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	zX = zW & -3
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(zX)
jz:
	if V == 0 {
		goto b
	}
	goto aU
A:
	if 0 <= H {
		goto jA
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+1088)) = 0
	zK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	zL = zK & -3
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(zL)
jB:
	goto b
eT:
	cf = nD
jC:
	zv = *(*int32)(unsafe.Add(a, uint32(cf)))
	zw = Fn21887(m, zv, 8488794, nC)
	a = m.M
	if zw != 0 {
		goto jD
	}
jE:
	nF = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if nF != 0 {
		cf = nF
		goto jC
	}
	goto eU
jD:
	nE = *(*int32)(unsafe.Add(a, uint32(cf)))
	zx = int32(*(*uint8)(unsafe.Add(a, uint32(nE+nC))))
	if zx&254 == 58 {
		cg = nE
		goto eV
	}
	goto jE
eY:
	nH = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if nH != 0 {
		aX = nH
		goto eX
	}
	fq = oI
	goto aT
eZ:
	*(*int64)(unsafe.Add(a, uint32(l0)+1088)) = H
	zE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	zF = zE | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(zF)
	goto aU
jA:
	*(*int64)(unsafe.Add(a, uint32(l0)+1088)) = H
	zI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	zJ = zI | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(zJ)
	goto jB
jF:
	V = U
	goto m
an:
	zR = Fn22117(m, q+28, q+12, ci, 44)
	a = m.M
	if zR != 0 {
		V = U
		goto m
	}
	zS = Fn22121(m, q+28, 44)
	a = m.M
	if zS != 0 {
		V = U
		goto m
	}
jG:
	nM = q + 28
	Fn22127(m, nM)
	a = m.M
	zT = Fn22121(m, nM, 44)
	a = m.M
	if zT == 0 {
		goto jG
	}
	nN = *(*int32)(unsafe.Add(a, uint32(q)+28))
	nO = nN - eV
	if uint32(ci) < uint32(nO) {
		V = U
		goto m
	}
	nP = ci - nO
	if uint32(ch) <= uint32(nP) {
		eV = nN
		ci = nP
		goto jx
	}
	goto jF
jy:
	*(*int64)(unsafe.Add(a, uint32(l0)+1088)) = H
	zU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	zV = zU | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(zV)
	goto jz
aV:
	nS = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if nS == 0 {
		h = eW
		goto d
	}
	Fn21831(m, l0, nS)
	a = m.M
	z3 = m.ExcPending
	if z3 != 0 {
		goto a
	}
	h = eW
	goto d
R:
	n6 = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	if n6&524288 != 0 {
		goto jH
	}
	e8 = n6
	e9 = cm
jI:
	if e8&1048576 != 0 {
		goto jJ
	}
	n9 = e9
	oa = e8
jK:
	if oa&2097152 != 0 {
		goto jL
	}
jM:
	As = *(*int32)(unsafe.Add(a, uint32(b+428)+4))
	if uint32(z4) < uint32(As) {
		goto jN
	}
jO:
	od = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if od == 0 {
		goto b
	}
	aZ = od
	a0 = 1
jP:
	cn = *(*int32)(unsafe.Add(a, uint32(aZ)))
	fa = 8654465
	oe = 10
	if cn == 0 {
		goto jQ
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if fb == 0 {
		goto jR
	}
	fc = cn + 1
	fd = fa
	fe = oe
	of = fb
jS:
	Au = int32(*(*uint8)(unsafe.Add(a, uint32(of)+uint32(_consts[60]))))
	Av = int32(*(*uint8)(unsafe.Add(a, uint32(fd))))
	Aw = int32(*(*uint8)(unsafe.Add(a, uint32(Av)+uint32(_consts[60]))))
	if Au != Aw {
		goto jT
	}
	og = 1
	ff = fd + og
	fg = fe - og
	co = int32(*(*uint8)(unsafe.Add(a, uint32(fc))))
	if co == 0 {
		fh = ff
		fi = co
		fj = fg
		goto bn
	}
	oh = 1
	if fe != oh {
		fc = fc + oh
		fd = ff
		fe = fg
		of = co
		goto jS
	}
	fh = ff
	fi = co
	fj = fg
bn:
	if fj == 0 {
		goto jU
	}
	Ax = int32(*(*uint8)(unsafe.Add(a, uint32(fi)+uint32(_consts[60]))))
	Ay = int32(*(*uint8)(unsafe.Add(a, uint32(fh))))
	Az = int32(*(*uint8)(unsafe.Add(a, uint32(Ay)+uint32(_consts[60]))))
	cp = base.B2i32(Ax == Az)
ao:
	if cp == 0 {
		cr = a0
		goto ap
	}
	oi = *(*int32)(unsafe.Add(a, uint32(aZ)))
	AA = int32(*(*uint8)(unsafe.Add(a, uint32(oi)+10)))
	if AA&254 != 58 {
		cr = a0
		goto ap
	}
	AB = m.G0
	F = AB - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = oi
	oj = 1
	AC = Fn22131(m, F+12, F+4, 9158081)
	a = m.M
	if AC != 0 {
		cq = oj
		goto bo
	}
	AD = Fn22121(m, F+12, 58)
	a = m.M
	if AD != 0 {
		goto jV
	}
jW:
	ok = F + 4
	AF = Fn22131(m, F+12, ok, 9350794)
	a = m.M
	Fn22132(m, ok)
	a = m.M
	AG = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cq = base.B2i32(AG == 0)
bo:
	m.G0 = F + 16
	if (cq|a0)&1 != 0 {
		goto jX
	}
	AH = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = AH
	ol = Fn22104(m, b+428, 9349817, b+208)
	a = m.M
	AI = m.ExcPending
	if AI != 0 {
		goto a
	}
	if ol != 0 {
		e = ol
		f = b
		goto c
	}
	cr = 0
ap:
	om = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if om != 0 {
		aZ = om
		a0 = cr
		goto jP
	}
	goto b
jY:
	cm = nT
	goto R
T:
	n5 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if n5 != 0 {
		aY = n5
		goto eC
	}
	goto jY
eD:
	cl = base.B2i32(cj|eX == 0) & 1
	goto S
eE:
	e4 = eX
	e5 = eY
	e6 = nV
	goto aQ
eG:
	cl = 0
	goto S
eH:
	cl = 1
	goto S
eI:
	Af = Fn22121(m, E+12, 59)
	a = m.M
	if Af != 0 {
		e7 = n0
		goto aR
	}
	goto eJ
jH:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 9105212
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cm
	n7 = Fn22104(m, b+428, 8559507, b+256)
	a = m.M
	An = m.ExcPending
	if An != 0 {
		goto a
	}
	if n7 != 0 {
		e = n7
		f = b
		goto c
	}
	Ao = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	e8 = Ao
	e9 = 9298037
	goto jI
jJ:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 8867725
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = e9
	n8 = Fn22104(m, b+428, 8559507, b+240)
	a = m.M
	Ap = m.ExcPending
	if Ap != 0 {
		goto a
	}
	if n8 != 0 {
		e = n8
		f = b
		goto c
	}
	Aq = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	n9 = 9298037
	oa = Aq
	goto jK
jL:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 8535753
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = n9
	ob = Fn22104(m, b+428, 8559507, b+224)
	a = m.M
	Ar = m.ExcPending
	if Ar != 0 {
		goto a
	}
	if ob != 0 {
		e = ob
		f = b
		goto c
	}
	goto jM
jN:
	oc = Fn22102(m, b+428, 9350794, 2)
	a = m.M
	At = m.ExcPending
	if At != 0 {
		goto a
	}
	if oc != 0 {
		e = oc
		f = b
		goto c
	}
	goto jO
jQ:
	cp = base.B2i32(cn|fa == 0) & 1
	goto ao
jR:
	fh = fa
	fi = fb
	fj = oe
	goto bn
jT:
	cp = 0
	goto ao
jU:
	cp = 1
	goto ao
jV:
	AE = Fn22121(m, F+12, 59)
	a = m.M
	if AE != 0 {
		cq = oj
		goto bo
	}
	goto jW
jX:
	cr = cq & a0
	goto ap
M:
	ov = Fn21277(m, ag, fl, ct, aA+8)
	a = m.M
	AX = m.ExcPending
	if AX != 0 {
		goto a
	}
	if ov != 0 {
		G = ov
		goto i
	}
	AY = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = AY + ct
	AZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	if AZ&544 != 0 {
		goto G
	}
	A0 = Fn21772(m, l0+1112)
	a = m.M
	if A0 != 0 {
		goto G
	}
	cu = 0
	fm = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if fm == cu {
		a1 = cu
		goto H
	}
	A1 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if A1 != 0 {
		a1 = cu
		goto H
	}
	ow = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	ox = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	if uint32(ow) < uint32(ox) {
		a1 = cu
		goto H
	}
	if uint32(ox) < uint32(ow) {
		a1 = 1
		goto H
	}
	A2 = *(*int32)(unsafe.Add(a, uint32(fm)+12))
	A3 = *(*int32)(unsafe.Add(a, uint32(fm)+4))
	a1 = base.B2i32(uint32(A3) <= uint32(A2))
H:
	if a1 != 0 {
		goto G
	}
	fn = Fn21284(m, ag, 0, 14728, l0, aA+12)
	a = m.M
	A4 = m.ExcPending
	if A4 != 0 {
		goto a
	}
	if fn == 81 {
		goto G
	}
	if fn != 0 {
		G = fn
		goto i
	}
G:
	oy = Fn21780(m, l0)
	a = m.M
	A5 = m.ExcPending
	if A5 != 0 {
		goto a
	}
	if oy != 81 {
		goto jZ
	}
	oz = 0
j0:
	G = oz
	goto i
aD:
	if af != 0 {
		ct = af
		fl = cs
		goto M
	}
	G = 0
	goto i
cx:
	or = 1
	goto cy
cz:
	ct = ou
	fl = ot + cs
	goto M
jZ:
	oz = oy
	goto j0
}
func Fn21537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(ku)+uint32(_consts[75]))))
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
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(kx)+uint32(_consts[75]))))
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
	kI = 9210532
	xP = *(*int32)(unsafe.Add(a, uint32(kH)+4))
	kJ = Fn27955(m, kI)
	a = m.M
	if xP != kJ {
		goto cH
	}
	xQ = *(*int32)(unsafe.Add(a, uint32(kH)))
	xR = Fn27958(m, xQ, kI, kJ)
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
	Fn21447(m, l0, 9240580, b)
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
	Fn21905(m, b - -64)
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
	ix = Fn22102(m, b - -64, l1, l2)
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
	Fn21450(m, l0, 9194703, 0)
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
	iB = Fn21530(m, l0, bc, iz)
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
	Fn21450(m, l0, 8883907, 0)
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
	Fn21447(m, l0, 8960498, b+48)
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
	Fn21447(m, l0, 8799041, 0)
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
	Fn21658(m, l0, iG)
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
	if t2 == 23802676 {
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
	Fn21447(m, l0, 9205078, 0)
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
	Fn21450(m, l0, 8484576, 0)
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
	B = Fn21941(m, ue, 8673060)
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
	Fn21450(m, l0, 8484537, 0)
	a = m.M
	uw = m.ExcPending
	if uw != 0 {
		goto a
	}
a8:
	iP = Fn21821(m, j+44, l0, 23807352, 4)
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
	iQ = Fn21824(m, l0, uy)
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
	i1 = Fn21819(m, l0, 1, l3, l4)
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
	vj = *(*int32)(unsafe.Add(a, _consts[76]))
	if vj <= 0 {
		v = ah
		goto g
	}
ds:
	if i4&1 != 0 {
		goto dt
	}
	i8 = 8725258
du:
	*(*int32)(unsafe.Add(a, uint32(j))) = i8
	Fn21461(m, l0, 8852877, j)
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
	ug = *(*int32)(unsafe.Add(a, _consts[61]))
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
	ul = *(*int32)(unsafe.Add(a, _consts[76]))
	if ul <= 0 {
		goto L
	}
dz:
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 65535
	Fn21461(m, l0, 8428112, j+32)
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
	iK = Fn21939(m, up, 8673060, u, 14771)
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
	uk = *(*int32)(unsafe.Add(a, _consts[76]))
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
	uD = *(*int32)(unsafe.Add(a, _consts[61]))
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
	iT = Fn21277(m, C, l3, l4, J+8)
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
	iU = Fn21302(m, J+12, 25518648, C)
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
	Fn21272(m, C)
	a = m.M
	uI = m.ExcPending
	if uI != 0 {
		goto a
	}
	uJ = *(*int32)(unsafe.Add(a, _consts[57]))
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
	Fn21303(m, l0, dn, 0, dp)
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
	uW = *(*int32)(unsafe.Add(a, _consts[76]))
	if uW <= 0 {
		goto M
	}
dI:
	Fn21461(m, l0, 8615580, 0)
	a = m.M
	uX = m.ExcPending
	if uX != 0 {
		goto a
	}
M:
	iY = Fn21832(m, l0, -1)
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
	uV = *(*int32)(unsafe.Add(a, _consts[76]))
	if 0 < uV {
		goto dI
	}
	goto M
dJ:
	iZ = Fn21830(m, j+40, l0, 23807240, 3)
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
	i0 = Fn21834(m, l0, u1)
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
	Fn21822(m, l0, i2)
	a = m.M
	vb = m.ExcPending
	if vb != 0 {
		goto a
	}
	goto dn
do:
	Fn21831(m, l0, i3)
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
	vf = *(*int32)(unsafe.Add(a, _consts[76]))
	if vf <= 0 {
		v = s
		goto g
	}
dM:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = s
	Fn21461(m, l0, 8959576, j+16)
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
	ve = *(*int32)(unsafe.Add(a, _consts[76]))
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
	vi = *(*int32)(unsafe.Add(a, _consts[76]))
	if 0 < vi {
		goto ds
	}
	v = ah
	goto g
dt:
	i8 = 8402103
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
	vy = Fn21317(m, A)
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
	Fn21447(m, l0, 8961181, b+32)
	a = m.M
	vB = m.ExcPending
	if vB != 0 {
		goto a
	}
	goto a3
K:
	je = Fn21520(m, l0)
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
	Fn21450(m, l0, 8411607, 0)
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
	Fn21447(m, l0, 9221888, 0)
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
	vP = Fn21786(m, l0)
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
	Fn21450(m, l0, 9209200, 0)
	a = m.M
	vY = m.ExcPending
	if vY != 0 {
		goto a
	}
ad:
	v7 = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = v7 | 256
	v8 = Fn21787(m, l0)
	a = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		goto a
	}
	wa = *(*int32)(unsafe.Add(a, uint32(l0+1920)+4))
	wb = *(*int32)(unsafe.Add(a, _consts[77]))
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
	wq = Fn21786(m, l0)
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
	Fn21450(m, l0, 8413268, 0)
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
	Fn21450(m, l0, 8763700, 0)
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
	jv = Fn21787(m, l0)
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
	if vS == 23802676 {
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
	Fn21450(m, l0, 8997101, 0)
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
	Fn21521(m, l0, k)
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
	if vT == 23802676 {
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
	v4 = Fn21317(m, k)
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
	Fn21450(m, l0, 8763744, 0)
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
	Fn21658(m, l0, jt)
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
	if wf == 23802676 {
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
	wm = Fn21317(m, k)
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
	wX = Fn21892(m, l0, Gh)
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
	Fn21450(m, l0, 8799262, 0)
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
	Fn21450(m, l0, 8935408, 0)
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
	wO = Fn21317(m, n)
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
	w6 = Fn21317(m, n)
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
	Fn21447(m, l0, 8935163, 0)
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
	Fn21450(m, l0, 8758241, 0)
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
	kZ = Fn21534(m, l0, l1, l2)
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
	Fn21446(m, l0, 1, l1, l2)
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
	sW = Fn21819(m, l0, sV, l1, l2)
	a = m.M
	F5 = m.ExcPending
	if F5 != 0 {
		goto a
	}
	if sW != 0 {
		h = sW
		goto d
	}
	F6 = Fn21535(m, l0, l2, 0)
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
	Fn21447(m, l0, 8798660, b+16)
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
	Fn21447(m, l0, aa, 0)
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
	jI = 9212636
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
		aa = 8798623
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
	j5 = Fn27955(m, aJ)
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
	xC = 9212636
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
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if al == 0 {
		goto fd
	}
	if bu == 0 {
		goto fe
	}
	dI = 9212637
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
	aj = 8798581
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
	Fn21450(m, l0, 8411663, 0)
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
	x8 = Fn21317(m, F)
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
	Fw = 9157324
	ss = 9
	if l1 == 0 {
		goto fv
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if h2 == 0 {
		goto fw
	}
	h3 = 9157325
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
	Fb = 9157588
	r4 = 17
	if l1 == 0 {
		goto fF
	}
	hN = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if hN == 0 {
		goto fG
	}
	hO = 9157589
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
	EK = 9157520
	rS = 18
	if l1 == 0 {
		goto fP
	}
	hv = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if hv == 0 {
		goto fQ
	}
	hw = 9157521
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
	rW = Fn21501(m, l0, l1+18, 1)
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
	EV = *(*int32)(unsafe.Add(a, _consts[82]))
	if EV <= 0 {
		goto R
	}
fV:
	Fn21455(m, l0, 8533479, 0)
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
	Dq = 9157781
	qJ = 11
	if l1 == 0 {
		goto f0
	}
	gO = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if gO == 0 {
		goto f1
	}
	gP = 9157782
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
	DD = 8438660
	if W == 0 {
		goto ga
	}
	qQ = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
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
	DI = Fn27948(m, W, 9205271)
	a = m.M
	if DI == 0 {
		cP = gX
		goto ar
	}
	DJ = Fn27948(m, W, 9202625)
	a = m.M
	cP = base.B2i32(DJ == 0)
ar:
	Fn21431(m, l0, 2)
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
	DN = Fn21416(m, l0, DL, l1+11, W, DM, qW)
	a = m.M
	DO = m.ExcPending
	if DO != 0 {
		goto a
	}
	Fn21433(m, l0, 2)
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
	Db = 9157085
	qu = 12
	if l1 == 0 {
		goto gf
	}
	gE = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if gE == 0 {
		goto gg
	}
	gF = 9157086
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
	Dk = Fn21683(m, Dj, b+80)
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
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(qE)+uint32(_consts[75]))))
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
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(qH)+uint32(_consts[75]))))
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
	BX = 9157264
	pB = 17
	if l1 == 0 {
		goto gu
	}
	fV = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if fV == 0 {
		goto gv
	}
	fW = 9157265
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
	CQ = 9157568
	p6 = 19
	if l1 == 0 {
		goto gA
	}
	gp = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if gp == 0 {
		goto gB
	}
	gq = 9157569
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
	BN = 9157822
	pw = 14
	if l1 == 0 {
		goto gM
	}
	fM = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if fM == 0 {
		goto gN
	}
	fN = 9157823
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
	BU = Fn21683(m, l1+14, pA)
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
	zW = 9157486
	nR = 15
	if l1 == 0 {
		goto gT
	}
	eB = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if eB == 0 {
		goto gU
	}
	eC = 9157487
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
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(z4)+uint32(_consts[56]))))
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
	z9 = 9157502
	n6 = 17
	if l1 == 0 {
		goto g2
	}
	eO = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if eO == 0 {
		goto g3
	}
	eP = 9157503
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
	Ag = Fn21501(m, l0, l1+17, 0)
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
	yn = 9157914
	k2 = 8
	if l1 == 0 {
		goto ha
	}
	dU = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	if dU == 0 {
		goto hb
	}
	dV = 9157915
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
	bK = Fn27950(m, d5, 9298505)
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
	li = 8621349
	lj = Fn27955(m, li)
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
	Fn21468(m, d3, aM, bI)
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
	yX = Fn27955(m, md)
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
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(mi)+uint32(_consts[75]))))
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
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(ml)+uint32(_consts[75]))))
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
	mo = 9219936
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
	Fn21450(m, l0, aq, 0)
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
	yy = Fn21887(m, yx, li, lj)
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
	bV = Fn27950(m, er, 9350570)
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
	m9 = 9001968
	na = Fn27955(m, m9)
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
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(nk)+uint32(_consts[75]))))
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
	no = int32(*(*uint8)(unsafe.Add(a, uint32(nn)+uint32(_consts[75]))))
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
	aT = Fn27955(m, au)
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
	zy = *(*int32)(unsafe.Add(a, _consts[61]))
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
	l7 = 9220129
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
	lQ = 9220097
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
	zj = Fn21887(m, zi, m9, na)
	a = m.M
	bY = base.B2i32(zj != 0)
	goto ih
ii:
	nb = c + -8
	nc = 8441013
	nd = Fn27955(m, nc)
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
	zm = Fn21887(m, zl, nc, nd)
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
	Fn21468(m, d3, aM, bI)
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
	zB = Fn27713(m, 0, tj, aU+8)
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
	nM = 9355702
jq:
	zP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	zQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = nM
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = nE & 65535
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = zP
	*(*int32)(unsafe.Add(a, uint32(f))) = zQ
	Fn21450(m, l0, 8565093, f)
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
	Fn21569(m, nG)
	a = m.M
	zG = m.ExcPending
	if zG != 0 {
		goto a
	}
	zH = *(*int32)(unsafe.Add(a, _consts[57]))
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
	zO = *(*int32)(unsafe.Add(a, uint32(nL<<2)+uint32(_consts[91])))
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
	AS = 9157270
	oS = 11
	if l1 == 0 {
		goto js
	}
	fg = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if fg == 0 {
		goto jt
	}
	fh = 9157271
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
	A0 = Fn21887(m, l1, 9157270, oW)
	a = m.M
	if A0 == N {
		O = N
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = l1 + oW
	A1 = Fn22131(m, o+28, o+20, 9350794)
	a = m.M
	if A1 != 0 {
		O = N
		goto o
	}
	Fn22132(m, o+20)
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
	A2 = Fn21887(m, fp, 8798107, cl)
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
	Av = 9157665
	ot = 13
	if l1 == 0 {
		goto jB
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if e1 == 0 {
		goto jC
	}
	e2 = 9157666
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
	of = int32(*(*uint8)(unsafe.Add(a, uint32(oe)+uint32(_consts[75]))))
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
	Fn21447(m, l0, 8783556, 0)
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
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(oh)+uint32(_consts[75]))))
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
	Fn21450(m, l0, 8783525, 0)
	a = m.M
	Aq = m.ExcPending
	if Aq != 0 {
		goto a
	}
	e = cd
	goto c
j0:
	Fn21447(m, l0, 8935163, 0)
	a = m.M
	Aj = m.ExcPending
	if Aj != 0 {
		goto a
	}
	e = 63
	goto c
j3:
	Am = Fn21317(m, g)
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
	ci = Fn22113(m, AJ, AK)
	a = m.M
	AL = m.ExcPending
	if AL != 0 {
		goto a
	}
	if ci == 0 {
		goto ke
	}
	ff = 0
	oR = *(*int32)(unsafe.Add(a, _consts[57]))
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
	Bc = 9157270
	o3 = 11
	if l1 == 0 {
		goto kk
	}
	fq = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if fq == 0 {
		goto kl
	}
	fr = 9157271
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
	Bk = Fn21887(m, l1, 9157270, o7)
	a = m.M
	if Bk == P {
		Q = P
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = l1 + o7
	Bl = Fn22131(m, p+28, p+20, 9350794)
	a = m.M
	if Bl != 0 {
		Q = P
		goto p
	}
	Fn22132(m, p+20)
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
	Bm = Fn21887(m, fz, 8778182, cp)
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
	Fn21450(m, l0, 8778273, 0)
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
	A4 = Fn22117(m, o+28, o+12, cm, 44)
	a = m.M
	if A4 != 0 {
		O = N
		goto o
	}
	A5 = Fn22121(m, o+28, 44)
	a = m.M
	if A5 != 0 {
		O = N
		goto o
	}
kw:
	oZ = o + 28
	Fn22127(m, oZ)
	a = m.M
	A6 = Fn22121(m, oZ, 44)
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
	A9 = Fn21317(m, g)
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
	Bz = 9157793
	pf = 14
	if l1 == 0 {
		goto kx
	}
	fA = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if fA == 0 {
		goto ky
	}
	fB = 9157794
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
	Bo = Fn22117(m, p+28, p+12, cq, 44)
	a = m.M
	if Bo != 0 {
		Q = P
		goto p
	}
	Bp = Fn22121(m, p+28, 44)
	a = m.M
	if Bp != 0 {
		Q = P
		goto p
	}
kF:
	pa = p + 28
	Fn22127(m, pa)
	a = m.M
	Bq = Fn22121(m, pa, 44)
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
	Bt = Fn21317(m, g)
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
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(pq)+uint32(_consts[75]))))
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
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(pt)+uint32(_consts[75]))))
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
	Ct = 9157264
	pU = 17
	if l1 == 0 {
		goto kM
	}
	ge = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if ge == 0 {
		goto kN
	}
	gf = 9157265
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
	CB = Fn21887(m, l1, 9157264, pY)
	a = m.M
	if CB == U {
		V = U
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = l1 + pY
	CC = Fn22131(m, r+28, r+20, 9350794)
	a = m.M
	if CC != 0 {
		V = U
		goto q
	}
	Fn22132(m, r+20)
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
	CD = Fn21887(m, gn, 8798107, cE)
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
	Fn21450(m, l0, 8797985, 0)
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
	B5 = 9157264
	pG = 17
	if l1 == 0 {
		goto kX
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if f4 == 0 {
		goto kY
	}
	f5 = 9157265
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
	Cd = Fn21887(m, l1, 9157264, pK)
	a = m.M
	if Cd == S {
		T = S
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = l1 + pK
	Ce = Fn22131(m, q+28, q+20, 9350794)
	a = m.M
	if Ce != 0 {
		T = S
		goto r
	}
	Fn22132(m, q+20)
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
	Cf = Fn21887(m, gd, 8778182, cA)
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
	Fn21450(m, l0, 8778229, 0)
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
	Ch = Fn22117(m, q+28, q+12, cB, 44)
	a = m.M
	if Ch != 0 {
		T = S
		goto r
	}
	Ci = Fn22121(m, q+28, 44)
	a = m.M
	if Ci != 0 {
		T = S
		goto r
	}
k9:
	pN = q + 28
	Fn22127(m, pN)
	a = m.M
	Cj = Fn22121(m, pN, 44)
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
	Cm = Fn21317(m, l)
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
	CF = Fn22117(m, r+28, r+12, cF, 44)
	a = m.M
	if CF != 0 {
		V = U
		goto q
	}
	CG = Fn22121(m, r+28, 44)
	a = m.M
	if CG != 0 {
		V = U
		goto q
	}
lb:
	p1 = r + 28
	Fn22127(m, p1)
	a = m.M
	CH = Fn22121(m, p1, 44)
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
	CK = Fn21317(m, l)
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
	gD = Fn22113(m, C4, C5)
	a = m.M
	C6 = m.ExcPending
	if C6 != 0 {
		goto a
	}
	if gD == 0 {
		goto lk
	}
	C7 = Fn21524(m, l0, 1, gD)
	a = m.M
	C8 = m.ExcPending
	if C8 != 0 {
		goto a
	}
	C9 = *(*int32)(unsafe.Add(a, _consts[57]))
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
	Dn = Fn27713(m, 0, tx, a2+8)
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
	DV = 9156676
	qZ = 26
	if l1 == 0 {
		goto ls
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if g1 == 0 {
		goto lt
	}
	g2 = 9156677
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
	D5 = Fn27713(m, cS, tG, a4+8)
	a = m.M
	GC = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	tH = base.I64_div_u_s(GC, tG)
	m.G0 = a4 + 16
	hb = Fn27955(m, a3)
	a = m.M
	D6 = m.G0
	q3 = 16
	hc = D6 - q3
	m.G0 = hc
	D7 = Fn22109(m, 1, a3, hc+12)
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
	cW = Fn27950(m, hg, 9355635)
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
	cY = Fn27950(m, hq, 9350575)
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
	ry = 8849649
	rz = Fn27955(m, ry)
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
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(rF)+uint32(_consts[75]))))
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
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(rI)+uint32(_consts[75]))))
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
	Fn21450(m, l0, 8919084, 0)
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
	gY = 8438661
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
	c1 = Fn21494(m, ha, a3, hb, rQ)
	a = m.M
	Ez = m.ExcPending
	if Ez != 0 {
		goto a
	}
	tM = *(*int64)(unsafe.Add(a, uint32(d)+32))
	if c1 != 0 {
		goto l1
	}
	EC = Fn21493(m, ha, a3, hb, c0&1, tM)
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
	rM = 8527512
	rN = Fn27955(m, rM)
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
	Em = Fn21887(m, El, ry, rz)
	a = m.M
	rA = base.B2i32(Em != 0)
	goto lO
lQ:
	rK = 7
	goto lS
l6:
	Ep = *(*int32)(unsafe.Add(a, uint32(rL)))
	Eq = Fn21887(m, Ep, rM, rN)
	a = m.M
	rO = base.B2i32(Eq != 0)
	goto l7
lY:
	ht = 0
	hu = Fn21494(m, ha, a3, hb, ht)
	a = m.M
	Ev = m.ExcPending
	if Ev != 0 {
		goto a
	}
	if hu == 0 {
		H = ht
		goto t
	}
	Fn21569(m, hu)
	a = m.M
	Ew = m.ExcPending
	if Ew != 0 {
		goto a
	}
	Ex = *(*int32)(unsafe.Add(a, _consts[57]))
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
	E1 = 9157098
	rZ = 8
	if l1 == 0 {
		goto md
	}
	hE = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if hE == 0 {
		goto me
	}
	hF = 9157099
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
	EU = *(*int32)(unsafe.Add(a, _consts[82]))
	if 0 < EU {
		goto fV
	}
	goto R
fY:
	EZ = Fn21317(m, X)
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
	h1 = Fn22113(m, Fp, Fq)
	a = m.M
	Fr = m.ExcPending
	if Fr != 0 {
		goto a
	}
	if h1 == 0 {
		goto mq
	}
	Fs = Fn21524(m, l0, 0, h1)
	a = m.M
	Ft = m.ExcPending
	if Ft != 0 {
		goto a
	}
	Fu = *(*int32)(unsafe.Add(a, _consts[57]))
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
	ad = Fn22113(m, FK, FL)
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
	FP = *(*int32)(unsafe.Add(a, _consts[57]))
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
	FW = *(*int32)(unsafe.Add(a, _consts[77]))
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
	Fn21521(m, l0, BJ)
	a = m.M
	FY = m.ExcPending
	if FY != 0 {
		goto a
	}
	FZ = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = FZ | 4
	goto b
mK:
	Fn21447(m, l0, 8520854, 0)
	a = m.M
	FR = m.ExcPending
	if FR != 0 {
		goto a
	}
	FS = *(*int32)(unsafe.Add(a, _consts[57]))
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
	FO = Fn27948(m, sR, ad)
	a = m.M
	if FO != 0 {
		goto mK
	}
	goto mE
eR:
	sV = bF | 32
	goto eS
cL:
	ih = Fn21530(m, l0, bd, iz)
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
func Fn23844(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	kE = *(*int32)(unsafe.Add(a, _consts[97]))
	if kE == 2 {
		goto I
	}
	kF = Fn26496(m, 25704080)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	if kF == 0 {
		goto I
	}
	Fn23845(m, l2)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	kI = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, _consts[98])) = kI
	Fn26497(m, 25704080)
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
	aC = Fn26640(m, B - -64, l1)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	fG = 32
	*(*uint16)(unsafe.Add(a, uint32(B)+32)) = uint16(fG)
	kN = Fn26628(m, aC, B+fG, 0, 1)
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
	*(*int32)(unsafe.Add(a, uint32(br))) = 23903124
	bs = Y + 276
	kQ = 17
	*(*uint8)(unsafe.Add(a, uint32(bs)+10)) = uint8(kQ)
	fI = 0
	*(*uint16)(unsafe.Add(a, uint32(bs)+8)) = uint16(fI)
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = fI
	*(*int32)(unsafe.Add(a, uint32(bs))) = 23903124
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
	kT = Fn25525(m, Y+432)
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
	cZ = *(*int32)(unsafe.Add(a, _consts[99]))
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
	C = Fn26664(m, kY, kZ+aF)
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
	k2 = Fn26065(m, fN, fO)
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
	tM = Fn23371(m, cT+16)
	a = m.M
	tN = m.ExcPending
	if tN != 0 {
		goto a
	}
	tO = Fn26647(m, fA)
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
	Fn23579(m, j+16)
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
	Fn23430(m, h+kr, j+32)
	a = m.M
	Fn23430(m, h+28, j+44)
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
	Fn23742(m, h+136, j+152)
	a = m.M
	Fn23859(m, h+148, j+164)
	a = m.M
	Fn23859(m, h+160, j+176)
	a = m.M
	tU = *(*int32)(unsafe.Add(a, uint32(aZ)+180))
	*(*int32)(unsafe.Add(a, uint32(h)+180)) = tU
	vK = *(*int64)(unsafe.Add(a, uint32(aZ)+172))
	*(*int64)(unsafe.Add(a, uint32(h)+172)) = vK
	Fn25529(m, h+184, j+200)
	a = m.M
	tV = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = tV
	vL = *(*int64)(unsafe.Add(a, uint32(aY)+4))
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = vL
	tW = Fn23427(m, h+16, j+264)
	a = m.M
	tX = m.ExcPending
	if tX != 0 {
		goto a
	}
	tY = Fn23427(m, h+28, j+276)
	a = m.M
	tZ = m.ExcPending
	if tZ != 0 {
		goto a
	}
	base.MemoryCopy(m, h+40, j+288, int32(69))
	Fn23852(m, h+112, j+360)
	a = m.M
	t0 = m.ExcPending
	if t0 != 0 {
		goto a
	}
	vM = *(*int64)(unsafe.Add(a, uint32(aY)+128))
	*(*int64)(unsafe.Add(a, uint32(h)+128)) = vM
	vN = *(*int64)(unsafe.Add(a, uint32(aY)+120))
	*(*int64)(unsafe.Add(a, uint32(h)+120)) = vN
	Fn23741(m, h+136, j+384)
	a = m.M
	t1 = m.ExcPending
	if t1 != 0 {
		goto a
	}
	Fn23858(m, h+148, j+396)
	a = m.M
	t2 = m.ExcPending
	if t2 != 0 {
		goto a
	}
	Fn23858(m, h+160, j+408)
	a = m.M
	t3 = m.ExcPending
	if t3 != 0 {
		goto a
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(aY)+180))
	*(*int32)(unsafe.Add(a, uint32(h)+180)) = t4
	vO = *(*int64)(unsafe.Add(a, uint32(aY)+172))
	*(*int64)(unsafe.Add(a, uint32(h)+172)) = vO
	Fn25530(m, h+184, j+432)
	a = m.M
	t5 = m.ExcPending
	if t5 != 0 {
		goto a
	}
	t6 = Fn25523(m, j+200)
	a = m.M
	t7 = m.ExcPending
	if t7 != 0 {
		goto a
	}
	Fn23861(m, j+176)
	a = m.M
	t8 = m.ExcPending
	if t8 != 0 {
		goto a
	}
	Fn23861(m, j+164)
	a = m.M
	t9 = m.ExcPending
	if t9 != 0 {
		goto a
	}
	Fn23744(m, j+152)
	a = m.M
	ua = m.ExcPending
	if ua != 0 {
		goto a
	}
	Fn23854(m, j+128)
	a = m.M
	ub = m.ExcPending
	if ub != 0 {
		goto a
	}
	uc = Fn23435(m, j+44)
	a = m.M
	ud = m.ExcPending
	if ud != 0 {
		goto a
	}
	ue = Fn23435(m, j+32)
	a = m.M
	uf = m.ExcPending
	if uf != 0 {
		goto a
	}
bc:
	us = Fn25523(m, j+432)
	a = m.M
	ut = m.ExcPending
	if ut != 0 {
		goto a
	}
	Fn23861(m, j+408)
	a = m.M
	uu = m.ExcPending
	if uu != 0 {
		goto a
	}
	Fn23861(m, j+396)
	a = m.M
	uv = m.ExcPending
	if uv != 0 {
		goto a
	}
	Fn23744(m, j+384)
	a = m.M
	uw = m.ExcPending
	if uw != 0 {
		goto a
	}
	Fn23854(m, j+360)
	a = m.M
	ux = m.ExcPending
	if ux != 0 {
		goto a
	}
	uy = Fn23435(m, j+276)
	a = m.M
	uz = m.ExcPending
	if uz != 0 {
		goto a
	}
	uA = Fn23435(m, j+264)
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
	*(*int32)(unsafe.Add(a, uint32(cW))) = 23903124
	cX = h + 28
	un = 17
	*(*uint8)(unsafe.Add(a, uint32(cX)+10)) = uint8(un)
	kw = 0
	*(*uint16)(unsafe.Add(a, uint32(cX)+8)) = uint16(kw)
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = kw
	*(*int32)(unsafe.Add(a, uint32(cX))) = 23903124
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
	uq = Fn25525(m, h+184)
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
	*(*int32)(unsafe.Add(a, uint32(cU))) = 23903124
	cV = l0 + 28
	uh = 17
	*(*uint8)(unsafe.Add(a, uint32(cV)+10)) = uint8(uh)
	kv = 0
	*(*uint16)(unsafe.Add(a, uint32(cV)+8)) = uint16(kv)
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = kv
	*(*int32)(unsafe.Add(a, uint32(cV))) = 23903124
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
	uk = Fn25525(m, l0+184)
	a = m.M
	ul = m.ExcPending
	if ul != 0 {
		goto a
	}
	kx = Y
	goto bd
I:
	fF = *(*int32)(unsafe.Add(a, _consts[98]))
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
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[100]))))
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
	k1 = Fn26065(m, fN, (int32(uint32(C)>>10)+55232)&65535)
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
	ms = Fn23639(m, dk, a6, -1, 0)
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
	ng = Fn24044(m, 8641395, d)
	a = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	Fn23855(m, c+112, ng)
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
	nc = int32(*(*uint16)(unsafe.Add(a, uint32(gX)+uint32(_consts[101]))))
	*(*uint16)(unsafe.Add(a, uint32(bK)+4)) = uint16(nc)
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(gX)+uint32(_consts[102]))))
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
	m4 = Fn23639(m, l+4, gU, -1, 0)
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
	m7 = Fn23639(m, a7, gW, gV, 0)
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
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(gT)+uint32(_consts[103]))))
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
	Fn23746(m, l+16, 2)
	a = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	Fn23743(m, c+136, l+16)
	a = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	Fn23744(m, l+16)
	a = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	Fn23425(m, l+16, 3, 10)
	a = m.M
	gR = 16
	Fn23429(m, c+gR, l+gR)
	a = m.M
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	mU = Fn23435(m, l+16)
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
	Fn23429(m, c+gP, l+gP)
	a = m.M
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	mL = Fn23435(m, l+16)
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
	*(*int32)(unsafe.Add(a, uint32(Z))) = 23903124
	goto y
eo:
	mH = 3
	mI = 11
	*(*uint8)(unsafe.Add(a, uint32(Z)+10)) = uint8(mH)
	*(*uint16)(unsafe.Add(a, uint32(Z)+8)) = uint16(mI)
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = 23903124
	goto y
en:
	Fn23425(m, Z, 3, 10)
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
	*(*int32)(unsafe.Add(a, uint32(u)+72)) = 23914028
	th = 2
	*(*uint16)(unsafe.Add(a, uint32(u)+12)) = uint16(th)
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 24307284
	vz = *(*int64)(unsafe.Add(a, uint32(u)+72))
	*(*int64)(unsafe.Add(a, uint32(u))) = vz
	Fn26687(m, u+8, u)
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
	*(*int32)(unsafe.Add(a, uint32(A))) = 24307284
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
	tp = Fn26892(m, ff)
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
	ty = Fn27942(m, j8, j7, fh<<1)
	a = m.M
	cD = base.B2i32(base.B2i32(ty == 0) != 0)
z:
	tz = Fn26647(m, A)
	a = m.M
	tA = m.ExcPending
	if tA != 0 {
		goto a
	}
	m.G0 = an + 80
	tB = Fn26647(m, u+8)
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
	sT = Fn26664(m, sR, sS+P)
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
	ey = *(*int32)(unsafe.Add(a, _consts[99]))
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
	rN = Fn26636(m, s+12, 0, aR+12, rM-iN)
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
	sc = Fn26647(m, s+12)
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
	sl = Fn23371(m, s+80)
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
	qS = Fn26636(m, k+32, 0, aP+12, qR-iv)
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
	*(*int32)(unsafe.Add(a, uint32(O))) = 24307284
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
	q0 = Fn26892(m, ep)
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
	q2 = Fn25403(m, k+168, O, k+164)
	a = m.M
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	q4 = Fn26647(m, O)
	a = m.M
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(k)+96))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = q6
	q7 = Fn26647(m, k+32)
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
	G = Fn25405(m, 88)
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
	Fn24872(m, G)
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
	qq = Fn26636(m, p+in, 0, aO+12, qp-ip)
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
	*(*int32)(unsafe.Add(a, uint32(N))) = 24307284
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
	qy = Fn26892(m, ej)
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
	qA = Fn25403(m, p+152, N, p+148)
	a = m.M
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	qC = Fn26647(m, N)
	a = m.M
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	qE = *(*int32)(unsafe.Add(a, uint32(p)+80))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = qE
	qF = Fn26647(m, p+16)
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
	is = Fn24044(m, qH, d)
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
	qi = Fn23639(m, aN, ef, aM, 0)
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
	Fn23823(m, b, c+40, d)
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
	pe = Fn26636(m, o+32, 0, aK+12, pd-hB)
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
	*(*int32)(unsafe.Add(a, uint32(K))) = 24307284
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
	pm = Fn26892(m, dH)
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
	po = Fn25403(m, o+168, K, o+164)
	a = m.M
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	pq = Fn26647(m, K)
	a = m.M
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
	ps = *(*int32)(unsafe.Add(a, uint32(o)+96))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ps
	pt = Fn26647(m, o+32)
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
	F = Fn25405(m, base.I32_extend16_s(hG)+1)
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
	oJ = Fn26636(m, i+32, 0, aJ+12, oI-hw)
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
	*(*int32)(unsafe.Add(a, uint32(J))) = 24307284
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
	oR = Fn26892(m, dB)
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
	oT = Fn25403(m, i+168, J, i+164)
	a = m.M
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	oV = Fn26647(m, J)
	a = m.M
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	oX = *(*int32)(unsafe.Add(a, uint32(i)+96))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = oX
	oY = Fn26647(m, i+32)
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
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 23949056
	u3 = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = u3
	Fn23614(m, i+100, i+8, i+36)
	a = m.M
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	Fn23429(m, c+16, i+100)
	a = m.M
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	o4 = Fn23435(m, i+100)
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
	ht = Fn23426(m, u+8, dx)
	a = m.M
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	Fn23848(m, b, c, d)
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
	oD = Fn23435(m, ht)
	a = m.M
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	ag = hu
	goto e
bp:
	Fn23848(m, b, c, d)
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
	oj = Fn26636(m, x+ho, 0, aI+12, oi-hq)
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
	om = Fn26647(m, x+16)
	a = m.M
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = dw
	hs = Fn22965(m, x+16, x+8, x+12)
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
	or = Fn23427(m, c+16, hs)
	a = m.M
	os = m.ExcPending
	if os != 0 {
		goto a
	}
gM:
	ot = Fn23435(m, hs)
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
	oz = Fn23427(m, c+28, dx)
	a = m.M
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
	oB = Fn23427(m, dx, ht)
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
	Fn25407(m, o8)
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
	Fn25407(m, hF)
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
	Fn25407(m, pD)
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
	qb = Fn23639(m, ed, ak, -1, 0)
	a = m.M
	goto g8
gm:
	qe = Fn23639(m, ee, ak, -1, 0)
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
	qj = Fn23639(m, aN, ef, -1, 0)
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
	Fn23855(m, c+112, is)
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
	Fn25407(m, qM)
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
	iz = Fn23739(m, k+100, 0, G)
	a = m.M
	rm = m.ExcPending
	if rm != 0 {
		goto a
	}
	Fn23743(m, c+136, iz)
	a = m.M
	rn = m.ExcPending
	if rn != 0 {
		goto a
	}
	Fn23744(m, iz)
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
	Fn23888(m, G, k+8, d)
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
	Fn25407(m, rj)
	a = m.M
	rk = m.ExcPending
	if rk != 0 {
		goto a
	}
	goto fI
fJ:
	rq = *(*int32)(unsafe.Add(a, uint32(k)+168))
	Fn25407(m, rq)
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
	sY = Fn26664(m, sW, sX+P)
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
func Fn25599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	cR = Fn25405(m, C<<5)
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
	Fn25407(m, gP)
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
	Fn25604(m, b, 3, x, 0, 39, e)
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
	cX = Fn25405(m, ae<<5)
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
	Fn25407(m, gY)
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
	c2 = Fn25405(m, af<<5)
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
	Fn25407(m, g4)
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
	c7 = Fn25405(m, ag<<5)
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
	Fn25407(m, ha)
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
	dc = Fn25405(m, ah<<5)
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
	Fn25407(m, hg)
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
	di = Fn25405(m, n<<5)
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
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+uint32(_consts[100]))))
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
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+uint32(_consts[100]))))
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
	Fn25604(m, b, 9, f, eG, 0, e)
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
	ts = Fn25608(m, b, fz, y+1, E, c, e)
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
	Fn25407(m, hm)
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
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[100]))))
	dA = pY & 1
	goto ae
cG:
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+-8192)>>5))+uint32(_consts[104]))))
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ<<2)+uint32(_consts[105])))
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
	dN = Fn25405(m, aj<<5)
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
	Fn25407(m, h7)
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
	Fn26668(m, ik, d-a2, a2, dS)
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
	Fn26668(m, ik, d, bO, dV)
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
	Fn25604(m, b, 8, d, ir, 0, e)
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
	Fn26668(m, iz, d-a3, a3, dX)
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
	Fn26668(m, iz, d, bQ, d0)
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
	Fn26668(m, iN, d-a4, a4, d2)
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
	Fn26668(m, iN, d, bS, d5)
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
	q1 = Fn25707(m, b1+jA<<1, jC-jA)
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
	q7 = Fn25707(m, b2+aL<<1, jF-aL)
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
	Fn26668(m, jt, d-a8, a8, ek)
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
	Fn26668(m, jt, d, b0, en)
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
	Fn26668(m, jH, ew, a9, ex)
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
	Fn26668(m, jH, a9, b4, eA)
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
	Fn26668(m, jU, d-ba, ba, eC)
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
	Fn26668(m, jU, d, b6, eF)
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
	Fn26668(m, j8, d-bb, bb, eI)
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
	Fn26668(m, j8, d, b8, eL)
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
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+uint32(_consts[100]))))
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
	Fn25606(m, b, k, P, 1, c, e)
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
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+uint32(_consts[100]))))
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
	at = Fn25599(m, b, ck+1, lq, E+1, 2, c, e)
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
	Fn26668(m, k5, k-bf, bf, eY)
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
	Fn26668(m, k5, k, ch, e1)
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
	e8 = Fn25405(m, as<<5)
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
	Fn25407(m, ll)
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
	s2 = Fn25707(m, cl+ls<<1, lu-ls)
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
	Fn26668(m, lC, z-bh, bh, fj)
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
	Fn26668(m, lC, z, co, fm)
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
	Fn26668(m, mj, d-bk, bk, fv)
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
	Fn26668(m, mj, d, cu, fy)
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
	Fn26668(m, mS, g-bm, bm, fJ)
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
	Fn26668(m, mS, g, cB, fM)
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
	Fn26668(m, m8, g-bn, bn, fO)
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
	Fn26668(m, m8, g, cD, fR)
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
	fS = Fn25405(m, ax<<5)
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
	Fn25407(m, ng)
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
	f5 = Fn25405(m, U<<5)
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
	Fn25407(m, nH)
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
	f9 = Fn25405(m, W<<5)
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
	Fn25407(m, nP)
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
	Fn26668(m, nZ, gd, cH, ge)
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
	Fn26668(m, nZ, cH, cJ, gh)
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
	gr = Fn25405(m, aC<<5)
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
	Fn25407(m, oq)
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
	gw = Fn25405(m, aD<<5)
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
	Fn25407(m, ow)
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
	gB = Fn25405(m, aE<<5)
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
	Fn25407(m, oC)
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
	gI = Fn25405(m, ab<<5)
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
	Fn25407(m, oH)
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
func Fn25608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[100]))))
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
	cP = 23951786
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
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[100]))))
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
	Fn25606(m, l0, q, g, 0, l4, l5)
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
	Fn25606(m, l0, q, g, 0, l4, l5)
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
	aC = Fn25405(m, k<<5)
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
	Fn25407(m, bO)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto br
aC:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[100]))))
	aI = eA & 1
	goto x
aD:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+-8192)>>5))+uint32(_consts[104]))))
	eC = *(*int32)(unsafe.Add(a, uint32(eB<<2)+uint32(_consts[105])))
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
	b4 = 23951772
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
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[100]))))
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
	Fn25606(m, l0, c, l, cB, l4, l5)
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
	Fn26668(m, cu, c-I, I, aX)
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
	Fn26668(m, cu, c, ag, a0)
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
	a1 = Fn25405(m, n<<5)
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
	Fn25407(m, cC)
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
	fo = Fn25599(m, l0, c7, do, l3+1, l1, l4, l5)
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
	Fn26668(m, dh, b-O, O, bh)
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
	Fn26668(m, dh, b, an, bk)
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
	Fn26668(m, dx, b-P, P, bm)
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
	Fn26668(m, dx, b, ap, bp)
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
	Fn26668(m, dL, l2-Q, Q, br)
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
	Fn26668(m, dL, l2, ar, bu)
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
